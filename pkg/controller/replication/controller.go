package replication

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/go-logr/logr"
	volumesnapshotv1 "github.com/kubernetes-csi/external-snapshotter/client/v8/apis/volumesnapshot/v1"
	mariadbv1alpha1 "github.com/mariadb-operator/mariadb-operator/v27/api/v1alpha1"
	agentclient "github.com/mariadb-operator/mariadb-operator/v27/pkg/agent/client"
	"github.com/mariadb-operator/mariadb-operator/v27/pkg/builder"
	conditions "github.com/mariadb-operator/mariadb-operator/v27/pkg/condition"
	"github.com/mariadb-operator/mariadb-operator/v27/pkg/controller/configmap"
	"github.com/mariadb-operator/mariadb-operator/v27/pkg/controller/secret"
	"github.com/mariadb-operator/mariadb-operator/v27/pkg/controller/service"
	"github.com/mariadb-operator/mariadb-operator/v27/pkg/environment"
	"github.com/mariadb-operator/mariadb-operator/v27/pkg/metadata"
	"github.com/mariadb-operator/mariadb-operator/v27/pkg/refresolver"
	"github.com/mariadb-operator/mariadb-operator/v27/pkg/sql"
	"github.com/mariadb-operator/mariadb-operator/v27/pkg/statefulset"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/tools/events"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"
)

type Option func(*ReplicationReconciler)

func WithRefResolver(rr *refresolver.RefResolver) Option {
	return func(r *ReplicationReconciler) {
		r.refResolver = rr
	}
}

func WithSecretReconciler(sr *secret.SecretReconciler) Option {
	return func(rr *ReplicationReconciler) {
		rr.secretReconciler = sr
	}
}

func WithServiceReconciler(sr *service.ServiceReconciler) Option {
	return func(rr *ReplicationReconciler) {
		rr.serviceReconciler = sr
	}
}

type ReplicationReconciler struct {
	client.Client
	recorder            events.EventRecorder
	builder             *builder.Builder
	env                 *environment.OperatorEnv
	topologyManager     *TopologyManager
	refResolver         *refresolver.RefResolver
	secretReconciler    *secret.SecretReconciler
	configMapreconciler *configmap.ConfigMapReconciler
	serviceReconciler   *service.ServiceReconciler
}

func NewReplicationReconciler(client client.Client, recorder events.EventRecorder, builder *builder.Builder, env *environment.OperatorEnv,
	topologyManager *TopologyManager, opts ...Option) (*ReplicationReconciler, error) {
	r := &ReplicationReconciler{
		Client:          client,
		recorder:        recorder,
		builder:         builder,
		env:             env,
		topologyManager: topologyManager,
	}
	for _, setOpt := range opts {
		setOpt(r)
	}
	if r.refResolver == nil {
		r.refResolver = refresolver.New(client)
	}
	if r.secretReconciler == nil {
		reconciler, err := secret.NewSecretReconciler(client, builder)
		if err != nil {
			return nil, err
		}
		r.secretReconciler = reconciler
	}
	if r.configMapreconciler == nil {
		r.configMapreconciler = configmap.NewConfigMapReconciler(client, builder)
	}
	if r.serviceReconciler == nil {
		r.serviceReconciler = service.NewServiceReconciler(client)
	}
	return r, nil
}

type ReconcileRequest struct {
	mariadb             *mariadbv1alpha1.MariaDB
	key                 types.NamespacedName
	replClientSet       *ReplicationClientSet
	agentClientSet      *agentclient.ClientSet
	currentPrimaryReady bool
	replicasSynced      bool
	currentPrimary      CurrentPrimary
}

func (r *ReconcileRequest) Close() error {
	if r.replClientSet != nil {
		r.replClientSet.close()
	}
	return nil
}

// CurrentPrimaryPodIndex returns the current primary Pod index, inferred using the MaxScale API, with fallback to
// MariaDB's 'status.currentPrimaryPodIndex'.
func (r *ReconcileRequest) CurrentPrimaryPodIndex() *int {
	return r.currentPrimary.podIndex
}

// IsMaxScaleInTransientState reports whether MaxScale could not tell the primary of an already configured replication, e.g. while
// failing over, so the current primary fell back to MariaDB's 'status.currentPrimaryPodIndex'. Before replication is configured,
// MaxScale cannot report a primary yet, and waiting for it would block the bootstrap.
func (r *ReconcileRequest) IsMaxScaleInTransientState() bool {
	return r.mariadb.IsMaxScaleEnabled() && r.mariadb.HasConfiguredReplication() && r.currentPrimary.source == primarySourceMariaDB
}

func (r *ReplicationReconciler) NewReconcileRequest(ctx context.Context, mdb *mariadbv1alpha1.MariaDB,
	primary CurrentPrimary) (*ReconcileRequest, error) {
	replClientSet, err := NewReplicationClientSet(mdb, r.refResolver)
	if err != nil {
		return nil, fmt.Errorf("error creating mariadb clientset: %v", err)
	}
	agentClientSet, err := agentclient.NewClientSet(ctx, mdb, r.env, r.refResolver)
	if err != nil {
		return nil, fmt.Errorf("error getting agent clientset: %v", err)
	}
	return &ReconcileRequest{
		mariadb:             mdb,
		key:                 client.ObjectKeyFromObject(mdb),
		replClientSet:       replClientSet,
		agentClientSet:      agentClientSet,
		currentPrimaryReady: false,
		replicasSynced:      false,
		currentPrimary:      primary,
	}, nil
}

func (r *ReplicationReconciler) Reconcile(ctx context.Context, mdb *mariadbv1alpha1.MariaDB) (ctrl.Result, error) {
	if !mdb.IsReplicationEnabled() {
		return ctrl.Result{}, nil
	}
	logger := log.FromContext(ctx).WithName("replication")
	switchoverLogger := log.FromContext(ctx).WithName("switchover")

	if mdb.IsReplayingBinlogs() {
		// Binlog replay writes to the current primary Pod. Reconfiguring replication or switching the primary mid-replay would move
		// the write target out from under the replay Job, so skip replication reconciliation until replay completes.
		// Return a zero Result, not a requeue: the MariaDB phase loop short-circuits on a non-zero Result, and the PITR phase
		// runs after this one, so a requeue here would prevent the replay from ever completing.
		logger.V(1).Info("Binlog replay in progress. Skipping replication reconciliation...")
		return ctrl.Result{}, nil
	}

	primary, err := r.resolveCurrentPrimary(ctx, mdb, logger)
	if err != nil {
		return ctrl.Result{}, fmt.Errorf("error resolving current primary: %w", err)
	}
	if primary.podIndex == nil {
		// r.resolveCurrentPrimary(...) falls back to MariaDB's status.currentPrimaryPodIndex.
		// If not set, it means that we are in early reconciliation stages, Pods still coming up.
		logger.V(1).Info("Primary Pod index not found. Requeuing...")
		return ctrl.Result{RequeueAfter: 1 * time.Second}, nil
	}

	req, err := r.NewReconcileRequest(ctx, mdb, primary)
	if err != nil {
		return ctrl.Result{}, fmt.Errorf("error creating reconcile request: %v", err)
	}
	defer req.Close()

	if mdb.IsReplicationSwitchoverRequired() {
		return ctrl.Result{}, r.reconcileSwitchover(ctx, req, switchoverLogger)
	}
	if result, err := r.reconcileReplication(ctx, req, logger); !result.IsZero() || err != nil {
		return result, err
	}
	return ctrl.Result{}, r.reconcileSwitchover(ctx, req, switchoverLogger)
}

func (r *ReplicationReconciler) reconcileReplication(ctx context.Context, req *ReconcileRequest, logger logr.Logger) (ctrl.Result, error) {
	primaryPodIndex := req.CurrentPrimaryPodIndex()
	if primaryPodIndex == nil {
		return ctrl.Result{}, errors.New("current primary Pod index must be set")
	}
	semiSyncLogger := logger.WithName("semi-sync")

	if err := r.reconcileSemiSyncWhenReplicasAvailable(ctx, req, semiSyncLogger); err != nil {
		return ctrl.Result{}, fmt.Errorf("error reconciling semi-sync when clients available: %w", err)
	}

	if result, err := r.shouldReconcileReplication(ctx, req, logger); !result.IsZero() || err != nil {
		return result, err
	}
	// On the first bootstrap, the primary must be configured before the replicas are pointed at it, as 'ConfigurePrimary' creates
	// the replication user, and before it is armed in 'reconcileSemiSync'. A primary without role is skipped by
	// 'ReconcileReplicationInPod', and carrying on would leave the replicas unable to authenticate and the armed primary waiting
	// for an ACK that can not come, which is forever with a high semiSyncAckTimeout. Wait for the Status phase to assign its role.
	if shouldWaitForPrimaryRole(req.mariadb, *primaryPodIndex) {
		logger.V(1).Info("Primary Pod role not yet assigned and replication not configured yet. Requeuing...")
		return ctrl.Result{RequeueAfter: 5 * time.Second}, nil
	}
	for _, i := range r.replicationPodIndexes(req, *primaryPodIndex) {
		if result, err := r.ReconcileReplicationInPod(
			ctx,
			req,
			i,
			logger,
			WithPrimaryPodIndex(*primaryPodIndex),
		); !result.IsZero() || err != nil {
			return result, err
		}
	}
	// After the Pods have been configured, so the primary is only armed once the replicas are able to acknowledge it. Exiting the
	// loop above early skips this, which is safe by construction: the same non-zero result short-circuits the MariaDB phase loop,
	// so the Maintenance phase does not hand write traffic back either. The node stays unarmed and read_only together.
	if err := r.reconcileSemiSync(ctx, req, *primaryPodIndex, semiSyncLogger); err != nil {
		return ctrl.Result{}, fmt.Errorf("error reconciling semi-sync: %w", err)
	}
	if !req.mariadb.HasConfiguredReplication() {
		if err := r.patchStatus(ctx, req.mariadb, func(status *mariadbv1alpha1.MariaDBStatus) {
			conditions.SetReplicationConfigured(status)
		}); err != nil {
			return ctrl.Result{}, err
		}
	}
	return ctrl.Result{}, nil
}

func (r *ReplicationReconciler) shouldReconcileReplication(ctx context.Context, req *ReconcileRequest,
	logger logr.Logger) (ctrl.Result, error) {
	if req.mariadb.IsSwitchingPrimary() {
		return ctrl.Result{}, nil
	}
	if req.mariadb.IsMaxScaleEnabled() {
		mxs, err := r.refResolver.MaxScale(ctx, req.mariadb.Spec.MaxScaleRef, req.mariadb.Namespace)
		if err != nil {
			// MaxScale is not present, so no conflict can occur. Safe to proceed with replication reconciliation.
			if apierrors.IsNotFound(err) {
				return ctrl.Result{}, nil
			}
			return ctrl.Result{}, fmt.Errorf("error getting MaxScale: %v", err)
		}
		if mxs.IsSwitchingPrimary() {
			logger.Info("MaxScale is switching primary. Requeuing..")
			return ctrl.Result{RequeueAfter: 5 * time.Second}, nil
		}
	}
	if req.mariadb.IsMultiClusterSwitchoverPending() {
		// The MariaDB controller reconciles the GTIDs of a cluster being demoted to replica cluster in the multi-cluster phase,
		// which is only reached when this phase doesn't requeue. Configuring the primary replica before that results in
		// replication being unable to start, as the primary replica has no replication position to resume from.
		logger.V(1).Info("Ongoing cluster switchover detected. Skipping Galera multi-cluster reconciliation...")
		return ctrl.Result{}, nil
	}
	return ctrl.Result{}, nil
}

func (r *ReplicationReconciler) replicationPodIndexes(req *ReconcileRequest, primaryPodIndex int) []int {
	podIndexes := []int{
		primaryPodIndex,
	}
	for i := 0; i < int(req.mariadb.Spec.Replicas); i++ {
		if i != primaryPodIndex {
			podIndexes = append(podIndexes, i)
		}
	}
	return podIndexes
}

type ReconcilePodOpts struct {
	forceReplicaConfiguration bool
	volumeSnapshotKey         *types.NamespacedName
	primaryPodIndex           *int
}

type ReconcilePodOpt func(*ReconcilePodOpts)

func WithForceReplicaConfiguration(reconcile bool) ReconcilePodOpt {
	return func(rpo *ReconcilePodOpts) {
		rpo.forceReplicaConfiguration = reconcile
	}
}

func WithVolumeSnapshotKey(key *types.NamespacedName) ReconcilePodOpt {
	return func(rpo *ReconcilePodOpts) {
		rpo.volumeSnapshotKey = key
	}
}

// WithPrimaryPodIndex sets the index of the current primary Pod. It defaults to 'status.currentPrimaryPodIndex'.
func WithPrimaryPodIndex(index int) ReconcilePodOpt {
	return func(rpo *ReconcilePodOpts) {
		rpo.primaryPodIndex = &index
	}
}

func (r *ReplicationReconciler) ReconcileReplicationInPod(ctx context.Context, req *ReconcileRequest, podIndex int,
	logger logr.Logger, reconcilePodOpts ...ReconcilePodOpt) (ctrl.Result, error) {
	opts := ReconcilePodOpts{}
	for _, setOpt := range reconcilePodOpts {
		setOpt(&opts)
	}

	primaryPodIndexPtr := req.mariadb.Status.CurrentPrimaryPodIndex
	if opts.primaryPodIndex != nil {
		primaryPodIndexPtr = opts.primaryPodIndex
	}
	if primaryPodIndexPtr == nil {
		return ctrl.Result{}, errors.New("'status.currentPrimaryPodIndex' must be set")
	}
	primaryPodIndex := *primaryPodIndexPtr
	replStatus := ptr.Deref(req.mariadb.Status.Replication, mariadbv1alpha1.ReplicationStatus{})
	replRoles := replStatus.Roles
	pod := statefulset.PodName(req.mariadb.ObjectMeta, podIndex)
	topology := r.topologyManager.TopologyForMariaDB(req.mariadb, logger.WithValues("pod", pod))

	if primaryPodIndex == podIndex {
		return r.reconcilePrimaryPod(ctx, req, primaryPodIndex, replRoles, topology, logger)
	}
	return r.reconcileReplicaPod(ctx, req, podIndex, primaryPodIndex, replRoles, topology, logger, reconcilePodOpts...)
}

// reconcilePrimaryPod configures the primary Pod when it is not acting as primary yet, e.g. after being promoted.
func (r *ReplicationReconciler) reconcilePrimaryPod(ctx context.Context, req *ReconcileRequest, primaryPodIndex int,
	replRoles map[string]mariadbv1alpha1.ReplicationRole, topology Topology, logger logr.Logger) (ctrl.Result, error) {
	pod := statefulset.PodName(req.mariadb.ObjectMeta, primaryPodIndex)
	primaryLogger := logger.WithValues("pod", pod)

	role, ok := replRoles[pod]
	if !ok {
		primaryLogger.V(1).Info("Primary Pod role not yet assigned. Skipping reconciliation...")
		return ctrl.Result{}, nil
	}
	primaryLogger = primaryLogger.WithValues("role", role)

	isPrimary := hasPrimaryRole(req.mariadb, role)
	if isPrimary && !req.mariadb.IsMaxScaleEnabled() {
		// Operator failover does not currently check empty gtid_binlog_pos, therefore, it will not be blocked when empty.
		// TODO: if operator failover evantually matches MaxScale failover, we should unify branches.
		return ctrl.Result{}, nil
	}

	client, err := req.replClientSet.clientForIndex(ctx, primaryPodIndex)
	if err != nil {
		primaryLogger.V(1).Info("error getting current primary client", "err", err)
		return ctrl.Result{RequeueAfter: 5 * time.Second}, nil
	}

	if isPrimary ||
		// Avoid reconciling 'repl' user when no replicas are connected (Unknown state).
		// Since ALTER USER + GRANT statements for reconciling 'repl' user increase GTIDs,
		// it can lead to additional transactions which can later on cause conflicts when
		// an isolated old primary is promoted again. In this situation,
		// replicas may request to join starting from a position which conflicts with the new primary.
		role == mariadbv1alpha1.ReplicationRoleUnknown && req.mariadb.HasConfiguredReplication() {

		gtid, err := client.GtidBinlogPos(ctx)
		if err != nil {
			primaryLogger.V(1).Info("error getting GTID binlog pos", "err", err)
			return ctrl.Result{RequeueAfter: 5 * time.Second}, nil
		}
		if gtid != "" {
			primaryLogger.V(1).Info("Primary Pod already configured. Skipping reconciliation...")
			return ctrl.Result{}, nil
		}
		// The repl user SQL is not applied until the binlog replay is done, so there is nothing to populate the binlog with yet.
		if req.mariadb.HasPendingBinlogReplay() {
			primaryLogger.V(1).Info("Binlog replay is pending. Skipping reconciliation...")
			return ctrl.Result{}, nil
		}
		// In MaxScale topologies, a replica promoted to primary with log_slave_updates=OFF will have an empty gtid_binlog_pos until it receives a write.
		// MaxScale's mariadbmon strictly requires a non-empty gtid_binlog_pos on the demotion target to safely coordinate switchovers.
		// By forcing ConfigurePrimary to run, we ensure the replication user is reconciled (ALTER USER/GRANT), which acts as a benign DDL write, populating
		// the binlog and allowing future switchovers to proceed.
		primaryLogger.Info("Primary Pod has an empty gtid_binlog_pos. Forcing primary reconciliation to populate it.")
	}

	if err := topology.ConfigurePrimary(ctx, client); err != nil {
		return ctrl.Result{}, fmt.Errorf("error configuring primary: %v", err)
	}
	return ctrl.Result{}, nil
}

// reconcileReplicaPod configures a replica Pod when it is not acting as replica yet, or when forced.
func (r *ReplicationReconciler) reconcileReplicaPod(ctx context.Context, req *ReconcileRequest, podIndex, primaryPodIndex int,
	replRoles map[string]mariadbv1alpha1.ReplicationRole, topology Topology, logger logr.Logger,
	reconcilePodOpts ...ReconcilePodOpt) (ctrl.Result, error) {
	opts := ReconcilePodOpts{}
	for _, setOpt := range reconcilePodOpts {
		setOpt(&opts)
	}
	pod := statefulset.PodName(req.mariadb.ObjectMeta, podIndex)

	if !opts.forceReplicaConfiguration {
		role, ok := replRoles[pod]
		if ok && role == mariadbv1alpha1.ReplicationRoleReplica {
			return ctrl.Result{}, nil
		}
	}

	// MaxScale may have just promoted a new primary that the MaxScale API does not report yet.
	// Configuring replicas (CHANGE MASTER) at this point could potentially cause a conflict,
	// as the operator might be configuring as replica the primary that MaxScale just promoted,
	// but have not reported via its API yet.
	if !opts.forceReplicaConfiguration && req.IsMaxScaleInTransientState() {
		logger.Info("MaxScale is in transient state, holding replica reconciliation. Waiting for MaxScale to converge...", "pod", pod)
		return ctrl.Result{RequeueAfter: 5 * time.Second}, nil
	}

	client, err := req.replClientSet.clientForIndex(ctx, podIndex)
	if err != nil {
		logger.V(1).Info("error getting replica client", "err", err, "pod", pod)
		return ctrl.Result{RequeueAfter: 5 * time.Second}, nil
	}

	replicaOpts, err := r.getReplicaOpts(ctx, req, pod, podIndex, logger, reconcilePodOpts...)
	if err != nil {
		return ctrl.Result{}, fmt.Errorf("error getting replica opts: %v", err)
	}
	if err := topology.ConfigureReplica(ctx, client, primaryPodIndex, replicaOpts...); err != nil {
		return ctrl.Result{}, fmt.Errorf("error configuring replica: %v", err)
	}
	return ctrl.Result{}, nil
}

func (r *ReplicationReconciler) getReplicaOpts(ctx context.Context, req *ReconcileRequest, pod string, index int,
	logger logr.Logger, reconcilePodOpts ...ReconcilePodOpt) ([]ConfigureReplicaOpt, error) {
	opts := ReconcilePodOpts{}
	for _, setOpt := range reconcilePodOpts {
		setOpt(&opts)
	}
	if !opts.forceReplicaConfiguration {
		return nil, nil
	}

	var gtid string
	if opts.volumeSnapshotKey != nil {
		var snapshot volumesnapshotv1.VolumeSnapshot
		if err := r.Get(ctx, *opts.volumeSnapshotKey, &snapshot); err != nil {
			return nil, fmt.Errorf("error getting %s VolumeSnapshot: %v", (*opts.volumeSnapshotKey).Name, err)
		}
		snapshotGtid, ok := snapshot.Annotations[metadata.GtidAnnotation]
		if !ok {
			return nil, fmt.Errorf("could not find GTID annotation %s in VolumeSnapshot", metadata.GtidAnnotation)
		}

		gtid = snapshotGtid
		logger.Info("Got replica GTID from VolumeSnapshot", "pod", pod, "gtid", gtid, "snapshot", snapshot.Name)
	} else {
		agentClient, err := req.agentClientSet.ClientForIndex(index)
		if err != nil {
			return nil, fmt.Errorf("error getting agent client: %v", err)
		}
		agentGtid, err := agentClient.Replication.GetGtid(ctx)
		if err != nil {
			return nil, fmt.Errorf("error requesting GTID to agent: %v", err)
		}

		gtid = agentGtid
		logger.Info("Got replica GTID from agent", "pod", pod, "gtid", gtid)
	}

	changeMasterGtid, err := mariadbv1alpha1.GtidSlavePos.MariaDBFormat()
	if err != nil {
		return nil, fmt.Errorf("error getting change master GTID: %v", err)
	}
	replicaOpts := []ConfigureReplicaOpt{
		WithBootstrapGtidSlavePos(gtid),
		WithChangeMasterOpts(
			sql.WithChangeMasterGtid(changeMasterGtid),
		),
	}
	return replicaOpts, nil
}

func (r *ReplicationReconciler) patchStatus(ctx context.Context, mariadb *mariadbv1alpha1.MariaDB,
	patcher func(*mariadbv1alpha1.MariaDBStatus)) error {
	patch := client.MergeFrom(mariadb.DeepCopy())
	patcher(&mariadb.Status)
	return r.Status().Patch(ctx, mariadb, patch)
}

// shouldWaitForPrimaryRole indicates whether replication has never been configured and the primary Pod has no role assigned yet.
// Once replication has been configured, a primary without role does not stop the reconciliation.
func shouldWaitForPrimaryRole(mariadb *mariadbv1alpha1.MariaDB, primaryPodIndex int) bool {
	if mariadb.HasConfiguredReplication() {
		return false
	}
	replStatus := ptr.Deref(mariadb.Status.Replication, mariadbv1alpha1.ReplicationStatus{})
	_, ok := replStatus.Roles[statefulset.PodName(mariadb.ObjectMeta, primaryPodIndex)]
	return !ok
}

func hasPrimaryRole(mariadb *mariadbv1alpha1.MariaDB, role mariadbv1alpha1.ReplicationRole) bool {
	if mariadb.IsMultiClusterReplica() {
		return role == mariadbv1alpha1.ReplicationRolePrimaryReplica
	}
	return role == mariadbv1alpha1.ReplicationRolePrimary
}
