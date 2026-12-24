package replication

import (
	"context"
	"errors"
	"fmt"

	"github.com/go-logr/logr"
	mariadbv1alpha1 "github.com/mariadb-operator/mariadb-operator/v26/api/v1alpha1"
	builderpki "github.com/mariadb-operator/mariadb-operator/v26/pkg/builder/pki"
	"github.com/mariadb-operator/mariadb-operator/v26/pkg/refresolver"
	"github.com/mariadb-operator/mariadb-operator/v26/pkg/replication"
	"github.com/mariadb-operator/mariadb-operator/v26/pkg/sql"
	"github.com/mariadb-operator/mariadb-operator/v26/pkg/statefulset"
	"github.com/mariadb-operator/mariadb-operator/v26/pkg/version"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

var (
	MultiClusterReplicaConnectionName = "multi-cluster"
	errTopologyNotSupported           = errors.New("topology not supported")
)

type ConfigureReplicaOpts struct {
	GtidSlavePos      *string
	ResetGtidSlavePos bool
	// SkipGtidSlavePosIfAhead skips setting GtidSlavePos when the replica's current gtid_slave_pos is already ahead of it.
	SkipGtidSlavePosIfAhead bool
	ChangeMasterOpts        []sql.ChangeMasterOpt
}

type ConfigureReplicaOpt func(*ConfigureReplicaOpts)

func WithGtidSlavePos(gtid string) ConfigureReplicaOpt {
	return func(cro *ConfigureReplicaOpts) {
		cro.GtidSlavePos = &gtid
	}
}

// WithBootstrapGtidSlavePos sets the gtid_slave_pos of a replica bootstrapped from a backup, unless the replica is already
// ahead of it, e.g. because replication was started before the operator configured it: rewinding its
// position would replay already applied transactions, resulting in errors 1062 or 1950.
// Positions are compared by sequence number per domain, regardless of the server ID. A replica that replicated from a divergent
// source is not detected here: gtid_strict_mode surfaces it when it connects to the primary (error 1236).
func WithBootstrapGtidSlavePos(gtid string) ConfigureReplicaOpt {
	return func(cro *ConfigureReplicaOpts) {
		cro.GtidSlavePos = &gtid
		cro.SkipGtidSlavePosIfAhead = true
	}
}

func WithResetGtidSlavePos() ConfigureReplicaOpt {
	return func(cro *ConfigureReplicaOpts) {
		cro.ResetGtidSlavePos = true
	}
}

func WithChangeMasterOpts(opts ...sql.ChangeMasterOpt) ConfigureReplicaOpt {
	return func(cro *ConfigureReplicaOpts) {
		cro.ChangeMasterOpts = opts
	}
}

type Topology interface {
	ConfigurePrimary(ctx context.Context, client *sql.Client) error
	ConfigureReplica(ctx context.Context, client *sql.Client, primaryPodIndex int, replicaOpts ...ConfigureReplicaOpt) error
}

type TopologyManager struct {
	client.Client
	refResolver *refresolver.RefResolver
}

func NewTopologyManager(client client.Client) *TopologyManager {
	return &TopologyManager{
		Client:      client,
		refResolver: refresolver.New(client),
	}
}

func (t *TopologyManager) TopologyForMariaDB(mariadb *mariadbv1alpha1.MariaDB, logger logr.Logger) Topology {
	if mariadb.IsMultiClusterEnabled() {
		multiClusterLogger := logger.WithName("multi-cluster")
		multiClusterLogger.V(1).Info("Configuring multi-cluster topology")
		userSqlReconciler := newUserSqlReconciler(mariadb, t.refResolver, multiClusterLogger)

		return newMultiClusterTopology(
			mariadb,
			newSingleClusterTopology(
				mariadb,
				userSqlReconciler,
				t.Client,
				t.refResolver,
				multiClusterLogger,
			),
			userSqlReconciler,
			t.Client,
			t.refResolver,
			multiClusterLogger,
		)
	}

	singleClusterLogger := logger.WithName("single-cluster")
	singleClusterLogger.V(1).Info("Configuring single-cluster topology")

	return newSingleClusterTopology(
		mariadb,
		newUserSqlReconciler(mariadb, t.refResolver, singleClusterLogger),
		t.Client,
		t.refResolver,
		singleClusterLogger,
	)
}

type singleClusterTopology struct {
	client.Client
	mariadb           *mariadbv1alpha1.MariaDB
	refResolver       *refresolver.RefResolver
	userSqlReconciler *userSqlReconciler
	logger            logr.Logger
}

func newSingleClusterTopology(mariadb *mariadbv1alpha1.MariaDB, userSqlReconciler *userSqlReconciler, client client.Client,
	refResolver *refresolver.RefResolver, logger logr.Logger) *singleClusterTopology {
	return &singleClusterTopology{
		Client:            client,
		mariadb:           mariadb,
		refResolver:       refResolver,
		userSqlReconciler: userSqlReconciler,
		logger:            logger,
	}
}

func (r *singleClusterTopology) ConfigurePrimary(ctx context.Context, client *sql.Client) error {
	r.logger.Info("Configuring primary")

	isReplica, err := client.IsReplicationReplica(ctx)
	if err != nil {
		return fmt.Errorf("error checking replica: %v", err)
	}
	if isReplica {
		if err := client.StopSlave(ctx); err != nil {
			return fmt.Errorf("error stopping slaves: %v", err)
		}
		if err := client.ResetSlave(ctx); err != nil {
			return fmt.Errorf("error resetting slave: %v", err)
		}
		if err := client.ResetGtidSlavePos(ctx); err != nil {
			// This error could happen when log_slave_updates=0N (multi-cluster, PITR),
			// when the replica to be promoted already has binary logs.
			// If returned, this error will completely block switchover/failover operations.
			// Error 1948 (HY000): Specified value for @@gtid_slave_pos contains no value for
			// replication domain 0. This conflicts with the binary log which contains GTID
			// 0-11-1176. If MASTER_GTID_POS=CURRENT_POS is used, the binlog position will
			// override the new value of @@gtid_slave_pos'
			if !sql.IsGtidSlavePosNoValueForDomain(err) {
				return fmt.Errorf("error resetting slave position: %v", err)
			}
			// Not being able to reset gtid_slave_pos is harmless, gtid_current_pos falls back to gtid_binlog_pos,
			// but the primary must not be left half configured: read_only would stay enabled and, more importantly,
			// the replication user SQL below is the benign DDL write that advances gtid_binlog_pos past the leftover
			// binary logs. Skipping it leaves gtid_binlog_pos frozen at the previous primary term of this very node,
			// which is then handed to the demoted primary as its gtid_slave_pos, and rejected by the server:
			//
			//	Error 1947 (HY000): Specified GTID 0-10-3989949 conflicts with the binary log which contains a more
			//	recent GTID 0-11-6156191.
			r.logger.V(1).Info("Unable to reset gtid_slave_pos in the new primary", "err", err)
		}
	}
	// read_only is not disabled here. A promotion may make a node more restricted, never less: handing write traffic back belongs to
	// the Maintenance phase, the single owner of read_only, which runs right after this one. Doing it here would make the node
	// writable before 'reconcileSemiSync' has armed it, and every write landing in that window would commit with no replica
	// acknowledgement. 'reconcileSwitchover' is the one sequence that cannot wait for the Maintenance phase and disables it itself.
	//
	// The DDL below therefore runs against a read_only node, which works because the operator authenticates as root and read_only
	// does not apply to a connection holding READ ONLY ADMIN.
	if err := r.userSqlReconciler.reconcileReplUserSql(ctx, client); err != nil {
		return fmt.Errorf("error reconciling replication user SQL: %v", err)
	}
	return nil
}

func (r *singleClusterTopology) ConfigureReplica(ctx context.Context, client *sql.Client,
	primaryPodIndex int, replicaOpts ...ConfigureReplicaOpt) error {
	r.logger.Info("Configuring replica")

	opts := ConfigureReplicaOpts{}
	for _, setOpt := range replicaOpts {
		setOpt(&opts)
	}

	if err := client.StopSlave(ctx); err != nil {
		return fmt.Errorf("error stopping slaves: %v", err)
	}
	if err := setGtidSlavePos(ctx, client, &opts, r.logger); err != nil {
		return err
	}
	if err := client.EnableReadOnly(ctx); err != nil {
		return fmt.Errorf("error enabling read_only: %v", err)
	}
	if err := r.changeMaster(ctx, r.mariadb, client, primaryPodIndex, opts.ChangeMasterOpts...); err != nil {
		return fmt.Errorf("error changing master: %v", err)
	}
	if err := client.StartSlave(ctx); err != nil {
		return fmt.Errorf("error starting slave: %v", err)
	}
	return nil
}

// setGtidSlavePos sets or resets gtid_slave_pos according to the options. An empty GtidSlavePos is ignored.
// Replication must be stopped beforehand.
func setGtidSlavePos(ctx context.Context, client *sql.Client, opts *ConfigureReplicaOpts, logger logr.Logger) error {
	if opts.GtidSlavePos != nil && *opts.GtidSlavePos != "" {
		if opts.SkipGtidSlavePosIfAhead {
			currentPos, err := client.GtidSlavePos(ctx)
			if err != nil {
				return fmt.Errorf("error getting slave position: %v", err)
			}
			isAhead, err := replication.IsGtidPosAhead(currentPos, *opts.GtidSlavePos)
			if err != nil {
				return fmt.Errorf("error comparing slave position %s with %s: %v", currentPos, *opts.GtidSlavePos, err)
			}
			if isAhead {
				logger.Info("Replica already replicated beyond GTID. Preserving slave position",
					"gtid", *opts.GtidSlavePos, "gtid-slave-pos", currentPos)
				return nil
			}
		}
		if err := client.SetGtidSlavePos(ctx, *opts.GtidSlavePos); err != nil {
			return fmt.Errorf("error setting slave position %s: %v", *opts.GtidSlavePos, err)
		}
	} else if opts.ResetGtidSlavePos {
		if err := client.ResetGtidSlavePos(ctx); err != nil {
			return fmt.Errorf("error resetting slave position: %v", err)
		}
	}
	return nil
}

func (r *singleClusterTopology) changeMaster(ctx context.Context, mariadb *mariadbv1alpha1.MariaDB, client *sql.Client,
	primaryPodIndex int, opts ...sql.ChangeMasterOpt) error {
	r.logger.V(1).Info("Changing master")

	replication := ptr.Deref(mariadb.Spec.Replication, mariadbv1alpha1.Replication{})
	if replication.Replica.ReplPasswordSecretKeyRef == nil {
		return errors.New("'spec.replication.replica.replPasswordSecretKeyRef` must not be nil'")
	}

	password, err := r.refResolver.SecretKeyRef(ctx, replication.Replica.ReplPasswordSecretKeyRef.SecretKeySelector, mariadb.Namespace)
	if err != nil {
		return fmt.Errorf("error getting replication password: %v", err)
	}

	gtid := ptr.Deref(replication.Replica.Gtid, mariadbv1alpha1.GtidCurrentPos)
	gtidString, err := gtid.MariaDBFormat()
	if err != nil {
		return fmt.Errorf("error getting change master GTID: %v", err)
	}

	changeMasterOpts := []sql.ChangeMasterOpt{
		sql.WithChangeMasterHost(
			statefulset.PodFQDNWithService(
				mariadb.ObjectMeta,
				primaryPodIndex,
				mariadb.InternalServiceKey().Name,
			),
		),
		sql.WithChangeMasterPort(mariadb.Spec.Port),
		sql.WithChangeMasterCredentials(replUser, password),
		sql.WithChangeMasterGtid(gtidString),
	}
	if mariadb.IsTLSEnabled() {
		changeMasterOpts = append(changeMasterOpts, sql.WithChangeMasterSSL(
			builderpki.ClientCertPath,
			builderpki.ClientKeyPath,
			builderpki.CACertPath,
		))
	}

	if retries := ptr.Deref(replication.Replica.ConnectionRetrySeconds, -1); retries != -1 {
		changeMasterOpts = append(changeMasterOpts, sql.WithChangeMasterRetries(*replication.Replica.ConnectionRetrySeconds))
	}

	// A node that retained self-originated GTIDs from a previous primary term (a
	// non-empty gtid_binlog_pos) is being demoted to a replica, not freshly
	// configured. MASTER_USE_GTID cannot reconcile those self-owned GTIDs, so
	// emit MASTER_DEMOTE_TO_SLAVE=1, which merges gtid_binlog_pos in gtid_slave_pos.
	// MASTER_DEMOTE_TO_SLAVE requires Using_Gtid=Slave_Pos, and the connection may be on Current_Pos
	// (e.g. after a MaxScale switchover), so MASTER_USE_GTID=slave_pos is set in the same statement.
	// See: https://mariadb.com/docs/server/reference/sql-statements/administrative-sql-statements/replication-statements/change-master-to#master_demote_to_slave
	gtidBinlogPos, err := client.GtidBinlogPos(ctx)
	if err != nil {
		return fmt.Errorf("error getting gtid_binlog_pos: %v", err)
	}
	if gtidBinlogPos != "" {
		demote, derr := demoteToSlaveSupported(mariadb.Spec.Image)
		if derr != nil {
			r.logger.Info("Falling back to MASTER_USE_GTID: unable to infer MariaDB version from image",
				"image", mariadb.Spec.Image, "error", derr)
		} else if demote {
			changeMasterOpts = append(changeMasterOpts, sql.WithChangeMasterDemote(true))
		} else {
			r.logger.Info("Falling back to MASTER_USE_GTID: MASTER_DEMOTE_TO_SLAVE requires MariaDB 10.10 or later",
				"image", mariadb.Spec.Image)
		}
	}

	changeMasterOpts = append(changeMasterOpts, opts...)

	if err := client.ChangeMaster(ctx, changeMasterOpts...); err != nil {
		return fmt.Errorf("error changing master: %v", err)
	}
	return nil
}

// demoteToSlaveSupported reports whether the MariaDB version of the given image
// supports MASTER_DEMOTE_TO_SLAVE (available from MariaDB 10.10 onwards).
// See: https://mariadb.com/docs/server/reference/sql-statements/administrative-sql-statements/replication-statements/change-master-to#master_demote_to_slave
// The error is non-nil when the version cannot be inferred from the image (e.g. a
// sha256 digest), in which case the caller falls back to MASTER_USE_GTID.
func demoteToSlaveSupported(image string) (bool, error) {
	v, err := version.NewVersion(image)
	if err != nil {
		return false, err
	}
	return v.GreaterThanOrEqual("10.10.0")
}

type multiClusterTopology struct {
	client.Client
	mariadb           *mariadbv1alpha1.MariaDB
	singleCluster     *singleClusterTopology
	userSqlReconciler *userSqlReconciler
	refResolver       *refresolver.RefResolver
	logger            logr.Logger
}

func newMultiClusterTopology(mariadb *mariadbv1alpha1.MariaDB, singleCluster *singleClusterTopology,
	userSqlReconciler *userSqlReconciler, client client.Client, refResolver *refresolver.RefResolver,
	logger logr.Logger) *multiClusterTopology {
	return &multiClusterTopology{
		Client:            client,
		mariadb:           mariadb,
		singleCluster:     singleCluster,
		userSqlReconciler: userSqlReconciler,
		refResolver:       refResolver,
		logger:            logger,
	}
}

func (m *multiClusterTopology) ConfigurePrimary(ctx context.Context, client *sql.Client) error {
	if m.mariadb.IsMultiClusterPrimary() {
		if m.mariadb.IsReplicationEnabled() {
			return m.singleCluster.ConfigurePrimary(ctx, client)
		} else if m.mariadb.IsGaleraEnabled() {
			return nil // noop: clustering managed by Galera
		}
	} else if m.mariadb.IsMultiClusterReplica() {
		return m.configurePrimaryReplica(ctx, client)
	}

	err := fmt.Errorf("error configuring primary: %w", errTopologyNotSupported)
	m.logger.Error(
		err,
		err.Error(),
		"primary-cluster", m.mariadb.IsMultiClusterPrimary(),
		"replica-cluster", m.mariadb.IsMultiClusterReplica(),
		"replication", m.mariadb.IsReplicationEnabled(),
		"galera", m.mariadb.IsGaleraEnabled(),
	)
	return err
}

func (m *multiClusterTopology) ConfigureReplica(ctx context.Context, client *sql.Client, primaryPodIndex int,
	replicaOpts ...ConfigureReplicaOpt) error {
	if m.mariadb.IsMultiClusterPrimary() {
		if m.mariadb.IsReplicationEnabled() {
			return m.singleCluster.ConfigureReplica(ctx, client, primaryPodIndex, replicaOpts...)
		} else if m.mariadb.IsGaleraEnabled() {
			return nil // noop: clustering managed by Galera
		}
	} else if m.mariadb.IsMultiClusterReplica() {
		return m.configureSecondaryReplica(ctx, client, primaryPodIndex, replicaOpts...)
	}

	err := fmt.Errorf("error configuring replica: %w", errTopologyNotSupported)
	m.logger.Error(
		err,
		err.Error(),
		"primary-cluster", m.mariadb.IsMultiClusterPrimary(),
		"replica-cluster", m.mariadb.IsMultiClusterReplica(),
		"replication", m.mariadb.IsReplicationEnabled(),
		"galera", m.mariadb.IsGaleraEnabled(),
		"primary-pod", primaryPodIndex,
	)
	return err
}

func (m *multiClusterTopology) configurePrimaryReplica(ctx context.Context, client *sql.Client) error {
	m.logger.Info("Configuring primary replica")

	if err := client.StopAllSlaves(ctx); err != nil {
		return fmt.Errorf("error stopping all slaves: %v", err)
	}
	// reset local replica
	if err := client.ResetSlave(ctx); err != nil {
		return fmt.Errorf("error resetting local slave: %v", err)
	}

	if err := m.userSqlReconciler.reconcileReplUserSql(ctx, client); err != nil {
		return fmt.Errorf("error reconciling replication user SQL: %v", err)
	}
	if err := m.configurePrimaryReplicaConnection(ctx, client); err != nil {
		return fmt.Errorf("error changing master in primary replica: %v", err)
	}
	return nil
}

func (m *multiClusterTopology) configurePrimaryReplicaConnection(ctx context.Context, client *sql.Client) error {
	member := m.mariadb.GetMultiClusterPrimary()
	if member == nil {
		return errors.New("unable to find multi-cluster primary member")
	}

	externalMariaDBRef, err := m.mariadb.Spec.MultiCluster.GetExternalMariaDBRefForMember(*member)
	if err != nil {
		return fmt.Errorf("error getting ExternalMariaDB reference for member %s: %v", *member, err)
	}
	externalMariaDB, err := m.refResolver.ExternalMariaDB(ctx, externalMariaDBRef, m.mariadb.Namespace)
	if err != nil {
		return fmt.Errorf("error getting ExternalMariaDB: %v", err)
	}

	password, err := m.refResolver.SecretKeyRef(ctx, *externalMariaDB.Spec.PasswordSecretKeyRef, externalMariaDB.Namespace)
	if err != nil {
		return fmt.Errorf("error getting ExternalMariaDB password: %v", err)
	}

	gtidString, err := mariadbv1alpha1.GtidSlavePos.MariaDBFormat()
	if err != nil {
		return fmt.Errorf("error getting GTID position: %v", err)
	}

	opts := []sql.ChangeMasterOpt{
		sql.WithChangeMasterConnectionName(MultiClusterReplicaConnectionName),
		sql.WithChangeMasterHost(externalMariaDB.GetHost()),
		sql.WithChangeMasterPort(externalMariaDB.GetPort()),
		sql.WithChangeMasterCredentials(externalMariaDB.GetSUName(), password),
		sql.WithChangeMasterGtid(gtidString),
	}
	if externalMariaDB.IsTLSEnabled() {
		opts = append(opts, sql.WithChangeMasterSSL(
			builderpki.ClientCertPath,
			builderpki.ClientKeyPath,
			builderpki.CACertPath,
		))
	}
	if err := client.ChangeMaster(ctx, opts...); err != nil {
		return fmt.Errorf("error executing CHANGE MASTER in primary replica: %v", err)
	}
	if err := client.StartSlave(ctx, sql.WithConnectionName(MultiClusterReplicaConnectionName)); err != nil {
		return fmt.Errorf("error starting primary replica slave: %v", err)
	}
	return nil
}

func (m *multiClusterTopology) configureSecondaryReplica(ctx context.Context, client *sql.Client, primaryPodIndex int,
	replicaOpts ...ConfigureReplicaOpt) error {
	m.logger.Info("Configuring secondary replica")

	opts := ConfigureReplicaOpts{}
	for _, setOpt := range replicaOpts {
		setOpt(&opts)
	}

	if err := client.StopAllSlaves(ctx); err != nil {
		return fmt.Errorf("error stopping all replicas: %v", err)
	}
	if err := client.ResetSlave(
		ctx,
		sql.WithConnectionName(MultiClusterReplicaConnectionName),
	); err != nil && !sql.IsConnectionNotExists(err) {
		return fmt.Errorf("error resetting remote replica: %v", err)
	}
	if err := client.ResetSlave(ctx); err != nil {
		return fmt.Errorf("error resetting local replica: %v", err)
	}

	if err := setGtidSlavePos(ctx, client, &opts, m.logger); err != nil {
		return err
	}
	if err := client.EnableReadOnly(ctx); err != nil {
		return fmt.Errorf("error enabling read_only: %v", err)
	}
	if err := m.singleCluster.changeMaster(ctx, m.mariadb, client, primaryPodIndex, opts.ChangeMasterOpts...); err != nil {
		return fmt.Errorf("error changing master: %v", err)
	}
	if err := client.StartSlave(ctx); err != nil {
		return fmt.Errorf("error starting local replica: %v", err)
	}
	return nil
}
