package controller

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-multierror"
	mariadbv1alpha1 "github.com/mariadb-operator/mariadb-operator/v27/api/v1alpha1"
	agentclient "github.com/mariadb-operator/mariadb-operator/v27/pkg/agent/client"
	"github.com/mariadb-operator/mariadb-operator/v27/pkg/hash"
	"github.com/mariadb-operator/mariadb-operator/v27/pkg/health"
	"github.com/mariadb-operator/mariadb-operator/v27/pkg/job"
	mdbpod "github.com/mariadb-operator/mariadb-operator/v27/pkg/pod"
	mariadbsql "github.com/mariadb-operator/mariadb-operator/v27/pkg/sql"
	"golang.org/x/sync/errgroup"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/util/wait"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"
)

// reconcileRootPassword will ensure the root password in the mariadb CR is up to date
// @NOTE: `root@localhost` and `root@%` are modified as both are created when MariaDB is first configured
func (r *MariaDBReconciler) reconcileRootPassword(ctx context.Context, mariadb *mariadbv1alpha1.MariaDB) (ctrl.Result, error) {
	if mariadb.IsRootPasswordEmpty() {
		return ctrl.Result{}, nil
	}

	changePasswordCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	return r.reconcileRootPasswordInMariaDB(changePasswordCtx, mariadb)
}

// reconcileRootPasswordInMariaDB will rotate the rootPassword if needed
// If not needed, it will ensure the root password is set to the desired one
func (r *MariaDBReconciler) reconcileRootPasswordInMariaDB(ctx context.Context, mariadb *mariadbv1alpha1.MariaDB) (ctrl.Result, error) {
	rootPassLogger := log.FromContext(ctx).WithName("root-password")

	newRootPassword, err := r.RefResolver.SecretKeyRef(ctx, mariadb.Spec.RootPasswordSecretKeyRef.SecretKeySelector, mariadb.Namespace)
	if err != nil {
		return ctrl.Result{}, fmt.Errorf("error getting root password secret: %v", err)
	}

	internalRootPasswordSecretKey := mariadb.InternalRootPasswordSecretKey()
	var internalRootPasswordSecret corev1.Secret
	err = r.Get(ctx, internalRootPasswordSecretKey, &internalRootPasswordSecret)
	if err != nil {
		if apierrors.IsNotFound(err) {
			rootPassLogger.V(1).Info("Internal root password secret not found, requeuing")
			return ctrl.Result{RequeueAfter: 1 * time.Second}, nil
		}
		return ctrl.Result{}, fmt.Errorf("error getting internal root password secret: %v", err)
	}
	internalRootPassword := internalRootPasswordSecret.Data[mariadb.Spec.RootPasswordSecretKeyRef.Key]

	newRootPasswordHash := hash.Hash(newRootPassword)
	if newRootPassword == string(internalRootPassword) {
		if mariadb.Status.RootPasswordHash == nil {
			return ctrl.Result{}, r.patchRootPasswordHash(ctx, mariadb, newRootPasswordHash)
		}
		if *mariadb.Status.RootPasswordHash == newRootPasswordHash {
			return ctrl.Result{}, nil
		}
		// The data-plane push must not be gated on readiness or StatefulSet health: after the
		// server password is changed, the agents still hold the old password, so their probes
		// fail and the Pod becomes unhealthy. Gating on health would deadlock the push that
		// restores the probes. Pushing the env value is idempotent and non-destructive.
		rootPassLogger.Info("Updating root password in data-plane...")

		if result, err := r.reconcileRootPasswordInDataPlane(ctx, mariadb); !result.IsZero() || err != nil {
			return result, err
		}

		return ctrl.Result{}, r.patchRootPasswordHash(ctx, mariadb, newRootPasswordHash)
	}

	// Changing the password on the server is destructive, so it stays gated on readiness
	// and health. We shouldn't be requeuing here, as it would hang the reconciliation i.e.
	// next phases won't be executed. If the root password Secret was changed, it will be
	// reconciled once the Pods become ready, and so the MariaDB resource will.
	if !mariadb.IsReady() {
		log.FromContext(ctx).V(1).Info("MariaDB not ready. Skipping root password reconciliation...")
		return ctrl.Result{}, nil
	}
	if result, err := r.shouldReconcileRootPassword(ctx, mariadb); !result.IsZero() || err != nil {
		return result, err
	}
	rootPassLogger.Info("Root password changed. Updating...")

	sqlClient, err := mariadbsql.NewClientWithMariaDB(
		ctx,
		mariadb,
		r.RefResolver,
		mariadbsql.WithPassword(string(internalRootPassword)), // Using the internal password
		mariadbsql.WithTimeout(5*time.Second),
	)
	if err != nil {
		return ctrl.Result{}, fmt.Errorf("error creating SQL client for root password update: %v", err)
	}
	defer sqlClient.Close()

	// only context cancel error may be returned
	restoreFunc := func(err error) error {
		rootPassLogger.Error(err, "attempting to restore the previous password")

		patchCtx, cancel := context.WithTimeout(ctx, time.Second*10)
		defer cancel()
		return wait.PollUntilContextCancel(patchCtx, time.Second, true, func(pollCtx context.Context) (done bool, err error) {
			if err := updateRootUserPassword(pollCtx, sqlClient.AlterUser, string(internalRootPassword)); err != nil {
				rootPassLogger.Error(err, "error while restoring root user password")
				return false, nil
			}
			return true, nil
		})
	}

	if err := updateRootUserPassword(ctx, sqlClient.AlterUser, newRootPassword); err != nil {
		return ctrl.Result{}, fmt.Errorf(
			"error updating root user password: %v",
			multierror.Append(err, restoreFunc(err)),
		)
	}

	patch := client.MergeFrom(internalRootPasswordSecret.DeepCopy())
	internalRootPasswordSecret.Data[mariadb.Spec.RootPasswordSecretKeyRef.Key] = []byte(newRootPassword)

	if err := r.Patch(ctx, &internalRootPasswordSecret, patch); err != nil {
		return ctrl.Result{}, fmt.Errorf(
			"error while patching internal root password secret: %v",
			multierror.Append(err, restoreFunc(err)),
		)
	}

	r.Recorder.Eventf(mariadb, nil, corev1.EventTypeNormal, mariadbv1alpha1.ReasonMariaDBRootPasswordChanged,
		mariadbv1alpha1.ReasonMariaDBRootPasswordChanged, "Root password successfully updated in server.")
	rootPassLogger.Info("Root password successfully updated in server. Requeuing...")

	return ctrl.Result{RequeueAfter: time.Second}, nil
}

// updateRootUserPassword updates both root accounts without imposing a per-user connection cap.
func updateRootUserPassword(
	ctx context.Context,
	alterUser func(context.Context, string, ...mariadbsql.CreateUserOpt) error,
	password string,
) error {
	var errBundle *multierror.Error
	for _, account := range []string{"'root'@'localhost'", "'root'@'%'"} {
		errBundle = multierror.Append(
			errBundle,
			alterUser(
				ctx,
				account,
				mariadbsql.WithIdentifiedBy(password),
				mariadbsql.WithMaxUserConnections(0),
			),
		)
	}
	return errBundle.ErrorOrNil()
}

// reconcileRootPasswordInDataPlane updates the root password based on the current value of `RootPasswordSecretKeyRef`
// - Inside the agents for the probes
// - If galera is enabled, updates `wsrep_sst_auth`
func (r *MariaDBReconciler) reconcileRootPasswordInDataPlane(ctx context.Context, mariadb *mariadbv1alpha1.MariaDB) (ctrl.Result, error) {
	rootPassword, err := r.RefResolver.SecretKeyRef(ctx, mariadb.Spec.RootPasswordSecretKeyRef.SecretKeySelector, mariadb.Namespace)
	if err != nil {
		return ctrl.Result{}, fmt.Errorf("error getting root password secret: %v", err)
	}

	clientSet, err := agentclient.NewClientSet(ctx, mariadb, r.Environment, r.RefResolver)
	if err != nil {
		return ctrl.Result{}, fmt.Errorf("error creating agent client set: %v", err)
	}

	pods, err := mdbpod.ListMariaDBPods(ctx, r.Client, mariadb)
	if err != nil {
		return ctrl.Result{}, fmt.Errorf("error listing MariaDB pods: %v", err)
	}
	if len(pods) == 0 {
		// Nothing to push to yet; requeue instead of recording the hash as done.
		return ctrl.Result{RequeueAfter: time.Second}, nil
	}

	g := new(errgroup.Group)
	g.SetLimit(len(pods))
	for i := range pods {
		g.Go(func() error {
			agentClient, err := clientSet.ClientForIndex(i)
			if err != nil {
				return fmt.Errorf("error getting agent client for pod '%s': %v", pods[i].Name, err)
			}
			if err := agentClient.Environment.SetValue(ctx, "MARIADB_ROOT_PASSWORD", rootPassword); err != nil {
				return err
			}
			return nil
		})
	}

	if err := g.Wait(); err != nil {
		return ctrl.Result{}, fmt.Errorf("error setting root password in agent environment: %v", err)
	}

	if mariadb.IsGaleraEnabled() {
		sqlClient, err := mariadbsql.NewClientWithMariaDB(
			ctx,
			mariadb,
			r.RefResolver,
			mariadbsql.WithPassword(rootPassword),
			mariadbsql.WithTimeout(5*time.Second),
		)
		if err != nil {
			return ctrl.Result{}, fmt.Errorf("error creating SQL client for root password update: %v", err)
		}
		defer sqlClient.Close()

		if err := sqlClient.ChangeWsrepSSTAuth(ctx, "root", rootPassword); err != nil {
			return ctrl.Result{}, fmt.Errorf("error setting wsrep_sst_auth: %v", err)
		}
	}

	return ctrl.Result{}, nil
}

// shouldReconcileRootPassword checks if a root password reconciliation is safe to happen.
func (r *MariaDBReconciler) shouldReconcileRootPassword(ctx context.Context, mariadb *mariadbv1alpha1.MariaDB) (ctrl.Result, error) {
	if mariadb.IsInitializing() || mariadb.IsUpdating() || mariadb.IsRestoringBackup() ||
		mariadb.IsScalingOut() || mariadb.IsRecoveringReplicas() || mariadb.HasGaleraNotReadyCondition() ||
		mariadb.IsSwitchingPrimary() || mariadb.IsReplicationSwitchoverRequired() {
		return ctrl.Result{RequeueAfter: 5 * time.Second}, nil
	}

	healthy, err := health.IsStatefulSetHealthy(
		ctx,
		r.Client,
		client.ObjectKeyFromObject(mariadb),
		health.WithDesiredReplicas(mariadb.Spec.Replicas),
		health.WithPort(mariadb.Spec.Port),
		health.WithEndpointPolicy(health.EndpointPolicyAll),
	)
	if err != nil {
		return ctrl.Result{}, fmt.Errorf("error checking MariaDB health: %v", err)
	}
	if !healthy {
		return ctrl.Result{RequeueAfter: time.Second}, nil
	}

	jobList, err := job.ListJobsForMariaDB(ctx, r.Client, mariadb)

	if err != nil {
		return ctrl.Result{}, fmt.Errorf("error listing jobs: %v", err)
	}

	if job.HasRunningJobs(jobList) {
		return ctrl.Result{RequeueAfter: 5 * time.Second}, nil
	}

	return ctrl.Result{}, nil
}

func (r *MariaDBReconciler) patchRootPasswordHash(ctx context.Context, mariadb *mariadbv1alpha1.MariaDB, newRootPasswordHash string) error {
	if err := r.patchStatus(ctx, mariadb, func(md *mariadbv1alpha1.MariaDBStatus) error {
		md.RootPasswordHash = ptr.To(newRootPasswordHash)
		return nil
	}); err != nil {
		return fmt.Errorf("error patching MariaDB status with root password hash: %v", err)
	}

	return nil
}
