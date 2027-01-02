package controller

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/go-logr/logr"
	volumesnapshotv1 "github.com/kubernetes-csi/external-snapshotter/client/v8/apis/volumesnapshot/v1"
	mariadbv1alpha1 "github.com/mariadb-operator/mariadb-operator/v26/api/v1alpha1"
	"github.com/mariadb-operator/mariadb-operator/v26/pkg/builder"
	condition "github.com/mariadb-operator/mariadb-operator/v26/pkg/condition"
	"github.com/mariadb-operator/mariadb-operator/v26/pkg/controller/replication"
	jobpkg "github.com/mariadb-operator/mariadb-operator/v26/pkg/job"
	podpkg "github.com/mariadb-operator/mariadb-operator/v26/pkg/pod"
	"github.com/mariadb-operator/mariadb-operator/v26/pkg/pvc"
	stsobj "github.com/mariadb-operator/mariadb-operator/v26/pkg/statefulset"
	mdbsnapshot "github.com/mariadb-operator/mariadb-operator/v26/pkg/volumesnapshot"
	"github.com/mariadb-operator/mariadb-operator/v26/pkg/wait"
	appsv1 "k8s.io/api/apps/v1"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"
)

func (r *MariaDBReconciler) reconcileInit(ctx context.Context, mariadb *mariadbv1alpha1.MariaDB) (ctrl.Result, error) {
	logger := log.FromContext(ctx).WithName("init")

	if mariadb.Spec.BootstrapFrom != nil && mariadb.Spec.BootstrapFrom.PointInTimeRecoveryRef != nil {
		return r.reconcilePointInTimeRecoveryInit(ctx, mariadb, logger.WithName("pitr"))
	} else if mariadb.Spec.BootstrapFrom != nil && mariadb.Spec.BootstrapFrom.BackupContentType == mariadbv1alpha1.BackupContentTypePhysical {
		return r.reconcilePhysicalBackupInit(ctx, mariadb, mariadb.Spec.BootstrapFrom, logger.WithName("physicalbackup"))
	} else if mariadb.IsGaleraEnabled() {
		if result, err := r.GaleraReconciler.ReconcileInit(ctx, mariadb); !result.IsZero() || err != nil {
			return result, err
		}
	}
	return ctrl.Result{}, nil
}

func (r *MariaDBReconciler) reconcilePointInTimeRecoveryInit(ctx context.Context, mariadb *mariadbv1alpha1.MariaDB,
	logger logr.Logger) (ctrl.Result, error) {
	pitr, err := r.RefResolver.PointInTimeRecovery(ctx, mariadb.Spec.BootstrapFrom.PointInTimeRecoveryRef, mariadb.Namespace)
	if err != nil {
		return ctrl.Result{}, fmt.Errorf("error getting PointInTimeRecovery: %v", err)
	}

	if !mariadb.IsInitializing() || mariadb.InitError() != nil {
		if result, err := r.reconcilePITRInitError(ctx, mariadb, pitr, logger); !result.IsZero() || err != nil {
			return result, err
		}
	}

	pb, err := r.RefResolver.PhysicalBackup(ctx, &pitr.Spec.PhysicalBackupRef, pitr.Namespace)
	if err != nil {
		return ctrl.Result{}, fmt.Errorf("error getting PhysicalBackup: %v", err)
	}

	bootstrapFrom := mariadb.Spec.BootstrapFrom.DeepCopy()
	bootstrapFrom.PointInTimeRecoveryRef = nil
	bootstrapFrom.BackupRef = &mariadbv1alpha1.TypedLocalObjectReference{
		Name: pb.Name,
		Kind: mariadbv1alpha1.PhysicalBackupKind,
	}
	bootstrapFrom.BackupContentType = mariadbv1alpha1.BackupContentTypePhysical
	if err := bootstrapFrom.SetDefaultsWithPhysicalBackup(pb); err != nil {
		return ctrl.Result{}, fmt.Errorf("error defaulting bootstrapFrom: %v", err)
	}
	bootstrapFrom.SetDefaults(mariadb)

	return r.reconcilePhysicalBackupInit(ctx, mariadb, bootstrapFrom, logger)
}

func (r *MariaDBReconciler) reconcilePhysicalBackupInit(ctx context.Context, mariadb *mariadbv1alpha1.MariaDB,
	bootstrap *mariadbv1alpha1.BootstrapFrom, logger logr.Logger) (ctrl.Result, error) {
	if mariadb.IsInitialized() {
		return ctrl.Result{}, nil
	}

	if !mariadb.IsInitializing() || mariadb.InitError() != nil {
		if result, err := r.reconcilePhysicalBackupInitError(ctx, mariadb, logger); !result.IsZero() || err != nil {
			return result, err
		}
	}

	if err := r.patchStatus(ctx, mariadb, func(status *mariadbv1alpha1.MariaDBStatus) error {
		condition.SetInitializing(status)
		return nil
	}); err != nil {
		return ctrl.Result{}, fmt.Errorf("error patching MariaDB status: %v", err)
	}

	bootstrapFrom := ptr.Deref(bootstrap, mariadbv1alpha1.BootstrapFrom{})
	fromIndex := 0 // init process reconciles all Pods

	var snapshotKey *types.NamespacedName
	if bootstrapFrom.VolumeSnapshotRef != nil {
		snapshotKey = &types.NamespacedName{
			Name:      bootstrapFrom.VolumeSnapshotRef.Name,
			Namespace: mariadb.Namespace,
		}
	}
	if result, err := r.reconcilePVCs(ctx, mariadb, fromIndex, snapshotKey, logger); !result.IsZero() || err != nil {
		return result, err
	}
	if err := r.reconcilePhysicalBackupStagingPVC(ctx, mariadb); err != nil {
		return ctrl.Result{}, err
	}

	if bootstrapFrom.VolumeSnapshotRef == nil {
		if result, err := r.reconcileRollingInitJobs(
			ctx,
			mariadb,
			fromIndex,
			logger.WithName("job"),
			builder.WithBootstrapFrom(&bootstrapFrom),
		); !result.IsZero() || err != nil {
			return result, err
		}
		if err := r.cleanupInitJobs(ctx, mariadb); err != nil {
			return ctrl.Result{}, err
		}
		if err := r.cleanupPhysicalBackupStagingPVC(ctx, mariadb); err != nil {
			return ctrl.Result{}, err
		}
	} else {
		logger.Info("Provisioning StatefulSet", "replicas", mariadb.Spec.Replicas)
		if err := r.upscaleStatefulSet(ctx, mariadb, mariadb.Spec.Replicas); err != nil {
			return ctrl.Result{}, err
		}
	}

	if err := r.ensureReplicationConfigured(ctx, fromIndex, mariadb, snapshotKey, logger); err != nil {
		return ctrl.Result{}, fmt.Errorf("error ensuring replication configured: %v", err)
	}

	if err := r.patchStatus(ctx, mariadb, func(status *mariadbv1alpha1.MariaDBStatus) error {
		condition.SetInitialized(status)
		condition.SetRestoredPhysicalBackup(status)
		return nil
	}); err != nil {
		return ctrl.Result{}, fmt.Errorf("error patching MariaDB status: %v", err)
	}

	// Requeue to track replication status
	if mariadb.IsReplicationEnabled() {
		return ctrl.Result{Requeue: true}, nil //nolint:staticcheck // Requeue gives exponential backoff, which RequeueAfter cannot express.
	}
	return ctrl.Result{}, nil
}

func (r *MariaDBReconciler) reconcilePITRInitError(ctx context.Context, mariadb *mariadbv1alpha1.MariaDB,
	pitr *mariadbv1alpha1.PointInTimeRecovery, logger logr.Logger) (ctrl.Result, error) {
	if !pitr.Spec.StrictMode {
		logger.V(1).Info("Strict mode not enabled, skipping target recovery time validation. Proceeding to bootstrap...")
		return ctrl.Result{}, nil
	}
	if pitr.Status.LastRecoverableTime == nil {
		logger.V(1).Info("Last recoverable time not tracked, skipping target recovery time validation. Proceeding to bootstrap...")
		return ctrl.Result{}, nil
	}
	lastRecoverableTime, err := time.Parse(time.RFC3339, *pitr.Status.LastRecoverableTime)
	if err != nil {
		return ctrl.Result{}, fmt.Errorf("error parsing last recoverable time %s: %v", *pitr.Status.LastRecoverableTime, err)
	}
	targetRecoveryTime := mariadb.Spec.BootstrapFrom.TargetRecoveryTimeOrDefault()

	if targetRecoveryTime.Before(lastRecoverableTime) || targetRecoveryTime.Equal(lastRecoverableTime) {
		logger.V(1).Info(
			"Target recovery time is equal or before last recoverable time. Proceeding to bootstrap...",
			"target-recovery-time", targetRecoveryTime.Format(time.RFC3339),
			"last-recoverable-time", lastRecoverableTime.Format(time.RFC3339),
		)
		return ctrl.Result{}, nil
	}

	errMsg := fmt.Sprintf(
		"target recovery time %s is after latest recoverable time %s",
		targetRecoveryTime,
		lastRecoverableTime,
	)
	r.Recorder.Eventf(mariadb, nil, corev1.EventTypeWarning, mariadbv1alpha1.ReasonMariaDBInitError,
		mariadbv1alpha1.ReasonMariaDBInitError, "Unable to init MariaDB: %s", errMsg)

	if err := r.patchStatus(ctx, mariadb, func(status *mariadbv1alpha1.MariaDBStatus) error {
		condition.SetInitError(status, errMsg)
		return nil
	}); err != nil {
		return ctrl.Result{}, fmt.Errorf("error patching MariaDB status: %v", err)
	}

	logger.Info(fmt.Sprintf("Unable to init MariaDB: %s. Requeuing...", errMsg))
	return ctrl.Result{RequeueAfter: 30 * time.Second}, nil
}

func (r *MariaDBReconciler) reconcilePhysicalBackupInitError(ctx context.Context, mariadb *mariadbv1alpha1.MariaDB,
	logger logr.Logger) (ctrl.Result, error) {
	pvcs, err := pvc.ListStoragePVCs(ctx, r.Client, mariadb)
	if err != nil {
		return ctrl.Result{}, fmt.Errorf("error listing PVCs: %v", err)
	}
	if len(pvcs) == 0 {
		return ctrl.Result{}, nil
	}
	r.Recorder.Eventf(mariadb, nil, corev1.EventTypeWarning, mariadbv1alpha1.ReasonMariaDBInitError,
		mariadbv1alpha1.ReasonMariaDBInitError, "Unable to init MariaDB: storage PVCs already exist")

	if err := r.patchStatus(ctx, mariadb, func(status *mariadbv1alpha1.MariaDBStatus) error {
		condition.SetInitError(status, "storage PVCs already exist")
		return nil
	}); err != nil {
		return ctrl.Result{}, fmt.Errorf("error patching MariaDB status: %v", err)
	}

	logger.Info("Unable to init MariaDB: storage PVCs already exist. Requeuing...")
	return ctrl.Result{RequeueAfter: 30 * time.Second}, nil
}

func (r *MariaDBReconciler) reconcilePVCs(ctx context.Context, mariadb *mariadbv1alpha1.MariaDB, fromIndex int,
	snapshotKey *types.NamespacedName, logger logr.Logger) (ctrl.Result, error) {
	var pvcOpts []builder.PVCOption
	if snapshotKey != nil {
		if result, err := r.waitForReadyVolumeSnapshot(ctx, *snapshotKey, logger); !result.IsZero() || err != nil {
			return result, err
		}
		logger.Info("Provisioning new PVCs from VolumeSnapshot", "snapshot", snapshotKey.Name)
		pvcOpts = append(
			pvcOpts,
			builder.WithVolumeSnapshotDataSource(snapshotKey.Name),
		)
	}

	for i := fromIndex; i < int(mariadb.Spec.Replicas); i++ {
		pvcKey := mariadb.PVCKey(builder.StorageVolume, i)
		if err := r.reconcilePVC(ctx, mariadb, pvcKey, pvcOpts...); err != nil {
			return ctrl.Result{}, err
		}
	}
	return ctrl.Result{}, nil
}

func (r *MariaDBReconciler) reconcilePVC(ctx context.Context, mariadb *mariadbv1alpha1.MariaDB, key types.NamespacedName,
	opts ...builder.PVCOption) error {
	pvc, err := r.Builder.BuildStoragePVC(key, mariadb.Spec.Storage.VolumeClaimTemplate, mariadb, opts...)
	if err != nil {
		return err
	}
	return r.PVCReconciler.Reconcile(ctx, key, pvc)
}

func (r *MariaDBReconciler) reconcilePhysicalBackupStagingPVC(ctx context.Context, mariadb *mariadbv1alpha1.MariaDB) error {
	if shouldProvisionPhysicalBackupStagingPVC(mariadb) {
		key := mariadb.BootstrapFromStagingPVCKey()
		pvc, err := r.Builder.BuildStagingPVC(
			key,
			mariadb.Spec.BootstrapFrom.StagingStorage.PersistentVolumeClaim,
			mariadb.Spec.InheritMetadata,
			mariadb,
		)
		if err != nil {
			return err
		}
		if err := r.PVCReconciler.Reconcile(ctx, key, pvc); err != nil {
			return err
		}
	}
	return nil
}

func (r *MariaDBReconciler) waitForReadyVolumeSnapshot(ctx context.Context, key types.NamespacedName,
	logger logr.Logger) (ctrl.Result, error) {
	var snapshot volumesnapshotv1.VolumeSnapshot
	if err := r.Get(ctx, key, &snapshot); err != nil {
		return ctrl.Result{}, fmt.Errorf("error getting VolumeSnapshot: %v", err)
	}
	if !mdbsnapshot.IsVolumeSnapshotReady(&snapshot) {
		logger.Info("VolumeSnapshot not ready. Requeuing...", "snapshot", snapshot.Name)
		return ctrl.Result{RequeueAfter: 5 * time.Second}, nil
	}
	return ctrl.Result{}, nil
}

func (r *MariaDBReconciler) reconcileRollingInitJobs(ctx context.Context, mariadb *mariadbv1alpha1.MariaDB,
	fromIndex int, logger logr.Logger, restoreOpts ...builder.RestoreOpt) (ctrl.Result, error) {
	// The StatefulSet is only scaled past a Pod once its init Job has completed, which relies on the StatefulSet phase running after Init.
	// Pods up to the last restored index are already running and hold their volume, so their init Job is never created again.
	lastRestoredPodIndex, err := r.lastRestoredPodIndex(ctx, mariadb)
	if err != nil {
		return ctrl.Result{}, err
	}
	// Every Pod's restore runs at once; the StatefulSet below still grows one Pod at a time.
	if result, err := r.createInitJobs(
		ctx,
		mariadb,
		max(fromIndex, lastRestoredPodIndex+1),
		logger,
		restoreOpts...,
	); !result.IsZero() || err != nil {
		return result, err
	}

	return r.forEachMariaDBPod(mariadb, fromIndex, func(podIndex int) (ctrl.Result, error) {
		physicalBackupKey := mariadb.PhysicalBackupInitJobKey(podIndex)
		pod := stsobj.PodName(mariadb.ObjectMeta, podIndex)

		if podIndex > lastRestoredPodIndex {
			if result, err := r.reconcileAndWaitForInitJob(
				ctx,
				mariadb,
				physicalBackupKey,
				podIndex,
				logger,
				restoreOpts...,
			); !result.IsZero() || err != nil {
				return result, err
			}
		}

		newReplicas := int32(podIndex + 1)
		logger.Info("Upscaling StatefulSet", "replicas", newReplicas)
		if err := r.upscaleStatefulSet(ctx, mariadb, newReplicas); err != nil {
			return ctrl.Result{}, fmt.Errorf("error upscaling StatefulSet: %v", err)
		}
		if result, err := r.waitForPodScheduled(ctx, mariadb, podIndex, logger); !result.IsZero() || err != nil {
			return result, err
		}
		logger.Info("Pod successfully initialized", "pod", pod)

		return ctrl.Result{}, nil
	})
}

func (r *MariaDBReconciler) lastRestoredPodIndex(ctx context.Context, mariadb *mariadbv1alpha1.MariaDB) (int, error) {
	var sts appsv1.StatefulSet
	if err := r.Get(ctx, client.ObjectKeyFromObject(mariadb), &sts); err != nil {
		if apierrors.IsNotFound(err) {
			return -1, nil
		}
		return -1, fmt.Errorf("error getting StatefulSet: %v", err)
	}
	return int(ptr.Deref(sts.Spec.Replicas, 0)) - 1, nil
}

func (r *MariaDBReconciler) createInitJobs(ctx context.Context, mariadb *mariadbv1alpha1.MariaDB, fromIndex int,
	logger logr.Logger, restoreOpts ...builder.RestoreOpt) (ctrl.Result, error) {
	opts := builder.RestoreOpts{}
	for _, setOpt := range restoreOpts {
		if err := setOpt(&opts); err != nil {
			return ctrl.Result{}, fmt.Errorf("error setting restore option: %v", err)
		}
	}
	// Jobs sharing a staging volume extract the backup into the same directory, so they keep running one at a time.
	if opts.Volume == nil || opts.Volume.EmptyDir == nil {
		return ctrl.Result{}, nil
	}

	created := false
	for podIndex := fromIndex; podIndex < int(mariadb.Spec.Replicas); podIndex++ {
		key := mariadb.PhysicalBackupInitJobKey(podIndex)
		var job batchv1.Job
		err := r.Get(ctx, key, &job)
		if err == nil {
			continue
		}
		if !apierrors.IsNotFound(err) {
			return ctrl.Result{}, fmt.Errorf("error getting PhysicalBackup init job: %v", err)
		}
		logger.Info("Creating PhysicalBackup init job", "name", key.Name)
		if err := r.createInitJob(ctx, mariadb, key, podIndex, restoreOpts...); err != nil {
			return ctrl.Result{}, err
		}
		created = true
	}
	if created {
		return ctrl.Result{RequeueAfter: 1 * time.Second}, nil
	}
	return ctrl.Result{}, nil
}

func (r *MariaDBReconciler) reconcileAndWaitForInitJob(ctx context.Context, mariadb *mariadbv1alpha1.MariaDB,
	key types.NamespacedName, podIndex int, logger logr.Logger, restoreOpts ...builder.RestoreOpt) (ctrl.Result, error) {
	var job batchv1.Job
	if err := r.Get(ctx, key, &job); err != nil {
		if apierrors.IsNotFound(err) {
			logger.Info("Creating PhysicalBackup init job", "name", key.Name)
			if err := r.createInitJob(ctx, mariadb, key, podIndex, restoreOpts...); err != nil {
				return ctrl.Result{}, err
			}
			return ctrl.Result{RequeueAfter: 1 * time.Second}, nil
		}
	}
	if !jobpkg.IsJobComplete(&job) {
		logger.V(1).Info("PhysicalBackup init job not completed. Requeuing...")
		return ctrl.Result{RequeueAfter: 1 * time.Second}, nil
	}
	return ctrl.Result{}, nil
}

func (r *MariaDBReconciler) createInitJob(ctx context.Context, mariadb *mariadbv1alpha1.MariaDB,
	key types.NamespacedName, podIndex int, restoreOpts ...builder.RestoreOpt) error {
	job, err := r.Builder.BuildPhysicalBackupRestoreJob(
		key,
		mariadb,
		&podIndex,
		restoreOpts...,
	)
	if err != nil {
		return fmt.Errorf("error building PhysicalBackup init Job: %v", err)
	}
	return r.Create(ctx, job)
}

func (r *MariaDBReconciler) upscaleStatefulSet(ctx context.Context, mariadb *mariadbv1alpha1.MariaDB, replicas int32) error {
	key := client.ObjectKeyFromObject(mariadb)

	var sts appsv1.StatefulSet
	if err := r.Get(ctx, key, &sts); err != nil {
		if !apierrors.IsNotFound(err) {
			return fmt.Errorf("error getting StatefulSet: %v", err)
		}

		updateAnnotations, err := r.getUpdateAnnotations(ctx, mariadb)
		if err != nil {
			return fmt.Errorf("error getting Pod annotations: %v", err)
		}
		var pitr *mariadbv1alpha1.PointInTimeRecovery
		if mariadb.IsPointInTimeRecoveryEnabled() {
			pitr, err = r.RefResolver.PointInTimeRecovery(ctx, mariadb.Spec.PointInTimeRecoveryRef, mariadb.Namespace)
			if err != nil {
				return fmt.Errorf("error getting PointInTimeRecovery: %v", err)
			}
		}

		desiredSts, err := r.Builder.BuildMariadbStatefulSet(mariadb, key, updateAnnotations, pitr)
		if err != nil {
			return fmt.Errorf("error building StatefulSet: %v", err)
		}
		sts = *desiredSts
	}
	if sts.Status.Replicas >= replicas {
		return nil
	}
	sts.Spec.Replicas = &replicas

	if err := r.StatefulSetReconciler.Reconcile(ctx, &sts); err != nil {
		return fmt.Errorf("error reconciling StatefulSet with %d replicas : %v", replicas, err)
	}
	if err := r.reconcileInternalService(ctx, mariadb); err != nil {
		return fmt.Errorf("error reconciling internal Service: %v", err)
	}
	return nil
}

func (r *MariaDBReconciler) waitForPodScheduled(ctx context.Context, mariadb *mariadbv1alpha1.MariaDB, podIndex int,
	logger logr.Logger) (ctrl.Result, error) {
	podKey := types.NamespacedName{
		Name:      stsobj.PodName(mariadb.ObjectMeta, podIndex),
		Namespace: mariadb.Namespace,
	}
	var pod corev1.Pod
	if err := r.Get(ctx, podKey, &pod); err != nil {
		if apierrors.IsNotFound(err) {
			return ctrl.Result{RequeueAfter: 1 * time.Second}, nil
		}
		return ctrl.Result{}, fmt.Errorf("error getting Pod: %v", err)
	}

	if !podpkg.PodScheduled(&pod) {
		logger.V(1).Info("Pod has not been scheduled. Requeuing...", "pod", pod.Name)
		return ctrl.Result{RequeueAfter: 1 * time.Second}, nil
	}
	return ctrl.Result{}, nil
}

func (r *MariaDBReconciler) ensureReplicationConfigured(ctx context.Context, fromIndex int, mariadb *mariadbv1alpha1.MariaDB,
	snapshotKey *types.NamespacedName, logger logr.Logger) error {
	if !mariadb.IsReplicationEnabled() {
		return nil
	}

	_, err := r.forEachMariaDBPod(mariadb, fromIndex, func(podIndex int) (ctrl.Result, error) {
		pod := stsobj.PodName(mariadb.ObjectMeta, podIndex)

		if err := r.ensureReplicationConfiguredInPod(
			ctx,
			pod,
			mariadb,
			snapshotKey,
			logger,
		); err != nil {
			return ctrl.Result{}, fmt.Errorf("error configuring Pod %s: %v", pod, err)
		}
		return ctrl.Result{}, nil
	})
	return err
}

func (r *MariaDBReconciler) ensureReplicationConfiguredInPod(ctx context.Context, pod string, mariadb *mariadbv1alpha1.MariaDB,
	snapshotKey *types.NamespacedName, logger logr.Logger) error {
	if !mariadb.IsReplicationEnabled() {
		return nil
	}
	podIndex, err := stsobj.PodIndex(pod)
	if err != nil {
		return fmt.Errorf("error getting replica pod index: %v", err)
	}
	// A nil current primary Pod index makes 'ReconcileReplicationInPod' fall back to MariaDB's 'status.currentPrimaryPodIndex'.
	// This is acceptable in the Init phase, as the cluster is still bootstrapping and no failover can have happened yet.
	// TODO: in the replica recovery phase, 'status.currentPrimaryPodIndex' could be stale with MaxScale, if a failover has just
	// happened. The risk is low, but the replica could be pointed to the old primary. Resolve the current primary from the
	// MaxScale API here as well, as done in the 'ReplicationReconciler'.
	req, err := r.ReplicationReconciler.NewReconcileRequest(ctx, mariadb, nil)
	if err != nil {
		return fmt.Errorf("error creating replication reconcile request: %v", err)
	}
	defer req.Close()

	pollCtx, cancel := context.WithTimeout(ctx, 1*time.Minute)
	defer cancel()

	return wait.PollUntilSuccessOrContextCancel(pollCtx, logger, func(ctx context.Context) error {
		if result, err := r.ReplicationReconciler.ReconcileReplicationInPod(
			ctx,
			req,
			*podIndex,
			logger,
			replication.WithForceReplicaConfiguration(true),
			replication.WithVolumeSnapshotKey(snapshotKey),
		); !result.IsZero() || err != nil {
			if err != nil {
				return err
			}
			return errors.New("replication not configured")
		}
		return nil
	})
}

func (r *MariaDBReconciler) cleanupInitJobs(ctx context.Context, mariadb *mariadbv1alpha1.MariaDB) error {
	_, err := r.forEachMariaDBPod(mariadb, 0, func(podIndex int) (ctrl.Result, error) {
		key := mariadb.PhysicalBackupInitJobKey(podIndex)
		var job batchv1.Job
		if err := r.Get(ctx, key, &job); err == nil {
			if err := r.Delete(ctx, &job, &client.DeleteOptions{PropagationPolicy: ptr.To(metav1.DeletePropagationBackground)}); err != nil {
				if !apierrors.IsNotFound(err) {
					return ctrl.Result{}, err
				}
			}
		}
		return ctrl.Result{}, nil
	})
	return err
}

func (r *MariaDBReconciler) cleanupPhysicalBackupStagingPVC(ctx context.Context, mariadb *mariadbv1alpha1.MariaDB) error {
	if !shouldProvisionPhysicalBackupStagingPVC(mariadb) {
		return nil
	}
	key := mariadb.BootstrapFromStagingPVCKey()
	var pvc corev1.PersistentVolumeClaim
	if err := r.Get(ctx, key, &pvc); err != nil {
		if apierrors.IsNotFound(err) {
			return nil
		}
		return err
	}
	return r.Delete(ctx, &pvc)
}

func (r *MariaDBReconciler) forEachMariaDBPod(mariadb *mariadbv1alpha1.MariaDB, fromIndex int,
	fn func(podIndex int) (ctrl.Result, error)) (ctrl.Result, error) {
	for i := fromIndex; i < int(mariadb.Spec.Replicas); i++ {
		if result, err := fn(i); !result.IsZero() || err != nil {
			return result, err
		}
	}
	return ctrl.Result{}, nil
}

func shouldProvisionPhysicalBackupStagingPVC(mariadb *mariadbv1alpha1.MariaDB) bool {
	// spec.bootstrapFrom.stagingStorage is shared between physical backups and PITR
	if shouldProvisionPITRStagingPVC(mariadb) {
		return true
	}
	b := mariadb.Spec.BootstrapFrom
	if b == nil {
		return false
	}
	return b.BackupContentType == mariadbv1alpha1.BackupContentTypePhysical &&
		(b.S3 != nil || b.AzureBlob != nil) && b.StagingStorage != nil && b.StagingStorage.PersistentVolumeClaim != nil
}
