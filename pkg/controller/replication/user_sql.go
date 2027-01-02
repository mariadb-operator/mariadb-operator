package replication

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/go-logr/logr"
	mariadbv1alpha1 "github.com/mariadb-operator/mariadb-operator/v27/api/v1alpha1"
	"github.com/mariadb-operator/mariadb-operator/v27/pkg/refresolver"
	"github.com/mariadb-operator/mariadb-operator/v27/pkg/sql"
	"k8s.io/utils/ptr"
)

var (
	replUser           = "repl"
	replUserHost       = "%"
	replUserPrivileges = []string{"REPLICATION REPLICA"}
)

type userSqlReconciler struct {
	mariadb     *mariadbv1alpha1.MariaDB
	refResolver *refresolver.RefResolver
	logger      logr.Logger
}

func newUserSqlReconciler(mariadb *mariadbv1alpha1.MariaDB, refResolver *refresolver.RefResolver, logger logr.Logger) *userSqlReconciler {
	return &userSqlReconciler{
		mariadb:     mariadb,
		refResolver: refResolver,
		logger:      logger,
	}
}

type userSqlOpts struct {
	username             string
	passwordSecretKeyRef mariadbv1alpha1.SecretKeySelector
	host                 string
	privileges           []string
}

func (r *userSqlReconciler) reconcileReplUserSql(ctx context.Context, client *sql.Client) error {
	// These statements are binlogged and take the next GTIDs. Before a PITR replay, those are the GTIDs of the transactions to be replayed,
	// which would end up duplicated in the binlog. 'ReconcileReplUser' applies them once the replay is done.
	if r.mariadb.HasPendingBinlogReplay() {
		r.logger.V(1).Info("Binlog replay is pending, skipping repl user reconciliation...")
		return nil
	}
	return r.applyReplUserSql(ctx, client)
}

// ReconcileReplUser reconciles the replication user, even if a PITR binlog replay has just been completed.
func ReconcileReplUser(ctx context.Context, mariadb *mariadbv1alpha1.MariaDB, client *sql.Client, refResolver *refresolver.RefResolver,
	logger logr.Logger) error {
	return newUserSqlReconciler(mariadb, refResolver, logger).applyReplUserSql(ctx, client)
}

func (r *userSqlReconciler) applyReplUserSql(ctx context.Context, client *sql.Client) error {
	r.logger.V(1).Info("Reconciling repl user")
	opts, err := r.newReplUserOpts()
	if err != nil {
		return fmt.Errorf("error getting repl user options: %v", err)
	}

	replPassword, err := r.refResolver.SecretKeyRef(ctx, opts.passwordSecretKeyRef, r.mariadb.Namespace)
	if err != nil {
		return fmt.Errorf("error getting repl password: %v", err)
	}
	accountName := formatAccountName(opts.username, opts.host)

	// These statements are binlogged, so on a semi-sync primary with no replica able to ACK them, they block until semiSyncAckTimeout.
	// database/sql applies only the deadline carried by ctx, without a default timeout,
	// so without one this call can block MariaDB reconciliation indefinitely.
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	exists, err := client.UserExists(ctx, opts.username, opts.host)
	if err != nil {
		return fmt.Errorf("error checking if replication user exists: %v", err)
	}
	if exists {
		if err := client.AlterUser(ctx, accountName, sql.WithIdentifiedBy(replPassword)); err != nil {
			return fmt.Errorf("error altering replication user: %v", err)
		}
	} else {
		if err := client.CreateUser(ctx, accountName, sql.WithIdentifiedBy(replPassword)); err != nil {
			return fmt.Errorf("error creating replication user: %v", err)
		}
	}
	if err := client.Grant(
		ctx,
		opts.privileges,
		"*",
		"*",
		accountName,
	); err != nil {
		return fmt.Errorf("error creating grant: %v", err)
	}
	return nil
}

func (r *userSqlReconciler) newReplUserOpts() (*userSqlOpts, error) {
	opts := userSqlOpts{
		username:   replUser,
		host:       replUserHost,
		privileges: replUserPrivileges,
	}
	if r.mariadb.IsReplicationEnabled() {
		replication := ptr.Deref(r.mariadb.Spec.Replication, mariadbv1alpha1.Replication{})
		if replication.Replica.ReplPasswordSecretKeyRef == nil {
			return nil, errors.New("'spec.replication.replica.replPasswordSecretKeyRef' must not be nil")
		}
		opts.passwordSecretKeyRef = replication.Replica.ReplPasswordSecretKeyRef.SecretKeySelector
	} else if r.mariadb.IsGaleraEnabled() {
		galera := ptr.Deref(r.mariadb.Spec.Galera, mariadbv1alpha1.Galera{})
		if galera.ReplPasswordSecretKeyRef == nil {
			return nil, errors.New("'spec.galera.replPasswordSecretKeyRef' must not be nil")
		}
		opts.passwordSecretKeyRef = galera.ReplPasswordSecretKeyRef.SecretKeySelector
	}
	return &opts, nil
}
