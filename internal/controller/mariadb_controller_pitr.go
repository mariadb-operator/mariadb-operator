package controller

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/go-logr/logr"
	volumesnapshotv1 "github.com/kubernetes-csi/external-snapshotter/client/v8/apis/volumesnapshot/v1"
	mariadbv1alpha1 "github.com/mariadb-operator/mariadb-operator/v27/api/v1alpha1"
	agentclient "github.com/mariadb-operator/mariadb-operator/v27/pkg/agent/client"
	"github.com/mariadb-operator/mariadb-operator/v27/pkg/azure"
	"github.com/mariadb-operator/mariadb-operator/v27/pkg/binlog"
	"github.com/mariadb-operator/mariadb-operator/v27/pkg/builder"
	condition "github.com/mariadb-operator/mariadb-operator/v27/pkg/condition"
	replicationctrl "github.com/mariadb-operator/mariadb-operator/v27/pkg/controller/replication"
	"github.com/mariadb-operator/mariadb-operator/v27/pkg/gtid"
	"github.com/mariadb-operator/mariadb-operator/v27/pkg/interfaces"
	jobpkg "github.com/mariadb-operator/mariadb-operator/v27/pkg/job"
	"github.com/mariadb-operator/mariadb-operator/v27/pkg/metadata"
	"github.com/mariadb-operator/mariadb-operator/v27/pkg/minio"
	"github.com/mariadb-operator/mariadb-operator/v27/pkg/sql"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/yaml"
)

var errSkipBinlogReplay = errors.New("skip binlog replay")

func (r *MariaDBReconciler) reconcilePITR(ctx context.Context, mdb *mariadbv1alpha1.MariaDB) (ctrl.Result, error) {
	logger := log.FromContext(ctx).WithName("pitr")
	shouldReconcile, err := r.shouldReconcilePITR(ctx, mdb, logger)
	if err != nil {
		return ctrl.Result{}, fmt.Errorf("error determining whether PITR should be reconciled: %v", err)
	}
	if !shouldReconcile {
		return ctrl.Result{}, nil
	}

	logger = logger.WithValues(
		"target-time", mdb.Spec.BootstrapFrom.TargetRecoveryTimeOrDefault().Format(time.RFC3339),
	)
	if !mdb.IsReplayingBinlogs() || mdb.ReplayBinlogsError() != nil {
		result, err := r.reconcileReplayBinlogsError(ctx, mdb, logger)

		if errors.Is(err, errSkipBinlogReplay) {
			if !mdb.HasSkippedBinlogReplay() {
				if err := r.patchStatus(ctx, mdb, func(status *mariadbv1alpha1.MariaDBStatus) error {
					condition.SetReplayBinlogsSkipped(status)
					return nil
				}); err != nil {
					return ctrl.Result{}, fmt.Errorf("error patching MariaDB status: %v", err)
				}
			}
			return ctrl.Result{}, nil
		}
		if !result.IsZero() || err != nil {
			return result, err
		}
	}

	if !mdb.IsReplayingBinlogs() {
		logger.Info("Replaying binlogs")
		if err := r.patchStatus(ctx, mdb, func(status *mariadbv1alpha1.MariaDBStatus) error {
			condition.SetReplayingBinlogs(status)
			return nil
		}); err != nil {
			return ctrl.Result{}, fmt.Errorf("error patching MariaDB status: %v", err)
		}
	}

	logger.V(1).Info("Pausing GTID mode")
	if err := r.pauseGtidMode(ctx, mdb, logger); err != nil {
		return ctrl.Result{}, fmt.Errorf("error preparing binlog replay: %v", err)
	}

	if err := r.reconcilePITRStagingPVC(ctx, mdb); err != nil {
		return ctrl.Result{}, err
	}
	if result, err := r.reconcileAndWaitForPITRJob(ctx, mdb, logger); !result.IsZero() || err != nil {
		return result, err
	}

	logger.V(1).Info("Resuming GTID mode")
	if err := r.resumeGtidMode(ctx, mdb, logger); err != nil {
		return ctrl.Result{}, fmt.Errorf("error finishing binlog replay: %v", err)
	}

	logger.Info("Binlogs replayed")
	if err := r.patchStatus(ctx, mdb, func(status *mariadbv1alpha1.MariaDBStatus) error {
		condition.SetReplayedBinlogs(status)
		return nil
	}); err != nil {
		return ctrl.Result{}, fmt.Errorf("error patching MariaDB status: %v", err)
	}
	if err := r.cleanupPITRJob(ctx, mdb); err != nil {
		return ctrl.Result{}, fmt.Errorf("error cleaning up PITR job: %v", err)
	}
	if err := r.cleanupPITRStagingPVC(ctx, mdb); err != nil {
		return ctrl.Result{}, fmt.Errorf("error cleaning up PITR stating PVC: %v", err)
	}
	return ctrl.Result{}, nil
}

// binlogReplayTargetPodIndex returns the Pod that binlog replay writes to: the single Pod
// in standalone topologies and the primary Pod in replication topologies. Binlog replay is
// not supported in Galera topologies.
func binlogReplayTargetPodIndex(mdb *mariadbv1alpha1.MariaDB) (int, error) {
	if mdb.IsGaleraEnabled() {
		return 0, errors.New("binlog replay is not supported in Galera topologies")
	}
	if !mdb.IsReplicationEnabled() {
		return 0, nil
	}
	if mdb.Status.CurrentPrimaryPodIndex == nil {
		return 0, errors.New("status.currentPrimaryPodIndex must be set")
	}
	return *mdb.Status.CurrentPrimaryPodIndex, nil
}

// newBinlogReplaySQLClient connects to the binlog replay target Pod directly through the
// internal headless Service. Unlike the primary Service, that Service keeps publishing the
// Pod's address while its readiness probe fails because binlog replay is pending.
func (r *MariaDBReconciler) newBinlogReplaySQLClient(ctx context.Context,
	mdb *mariadbv1alpha1.MariaDB) (*sql.Client, error) {
	podIndex, err := binlogReplayTargetPodIndex(mdb)
	if err != nil {
		return nil, err
	}
	return sql.NewInternalClientWithPodIndex(ctx, mdb, r.RefResolver, podIndex)
}

// pauseGtidMode temporarily relaxes server settings for binlog replay:
// - Replication: disables gtid_strict_mode on the primary.
// - Standalone: no changes required.
func (r *MariaDBReconciler) pauseGtidMode(ctx context.Context, mdb *mariadbv1alpha1.MariaDB, logger logr.Logger) error {
	if mdb.IsReplicationEnabled() {
		sqlClient, err := r.newBinlogReplaySQLClient(ctx, mdb)
		if err != nil {
			return fmt.Errorf("error getting SQL client: %v", err)
		}
		defer sqlClient.Close()
		return replicationctrl.PauseGtidStrictMode(ctx, mdb, sqlClient, r.Client, logger)
	}
	return nil
}

// resumeGtidMode reverts the changes made by pauseGtidMode once the replay Job has completed.
func (r *MariaDBReconciler) resumeGtidMode(ctx context.Context, mdb *mariadbv1alpha1.MariaDB, logger logr.Logger) error {
	if mdb.IsReplicationEnabled() {
		sqlClient, err := r.newBinlogReplaySQLClient(ctx, mdb)
		if err != nil {
			return fmt.Errorf("error getting SQL client: %v", err)
		}
		defer sqlClient.Close()
		return replicationctrl.ResumeGtidStrictMode(ctx, mdb, sqlClient, r.Client, logger)
	}
	return nil
}

func (r *MariaDBReconciler) getStartGtid(ctx context.Context, mdb *mariadbv1alpha1.MariaDB,
	logger logr.Logger) (*gtid.Gtid, error) {
	var rawGtid string

	if mdb.Spec.BootstrapFrom != nil && mdb.Spec.BootstrapFrom.VolumeSnapshotRef != nil {
		key := types.NamespacedName{
			Name:      mdb.Spec.BootstrapFrom.VolumeSnapshotRef.Name,
			Namespace: mdb.Namespace,
		}
		var snapshot volumesnapshotv1.VolumeSnapshot

		if err := r.Get(ctx, key, &snapshot); err != nil {
			return nil, fmt.Errorf("error getting VolumeSnapshot: %v", err)
		}
		snapGtid, ok := snapshot.Annotations[metadata.GtidAnnotation]
		if !ok {
			return nil, fmt.Errorf("annotation %s not found in VolumeSnapshot %s", metadata.GtidAnnotation, snapshot.Name)
		}
		logger.V(1).Info("Got GTID from VolumeSnapshot", "gtid", snapGtid, "snapshot", snapshot.Name)
		rawGtid = snapGtid
	} else {
		if mdb.Status.CurrentPrimaryPodIndex == nil {
			return nil, errors.New("status.currentPrimaryPodIndex must be set")
		}
		agentClient, err := agentclient.NewClientWithMariaDB(ctx, mdb, r.Environment, r.RefResolver, *mdb.Status.CurrentPrimaryPodIndex)
		if err != nil {
			return nil, fmt.Errorf("error getting agent client: %v", err)
		}

		agentGtid, err := agentClient.Gtid.GetGtid(ctx)
		if err != nil {
			return nil, fmt.Errorf("error getting GTID from agent: %v", err)
		}
		logger.V(1).Info("Got GTID from agent", "gtid", agentGtid)
		rawGtid = agentGtid
	}
	if rawGtid == "" {
		return nil, errors.New("GTID not found")
	}

	client, err := r.newBinlogReplaySQLClient(ctx, mdb)
	if err != nil {
		return nil, fmt.Errorf("error getting SQL client: %v", err)
	}
	defer client.Close()

	domainId, err := client.GtidDomainId(ctx)
	if err != nil {
		return nil, fmt.Errorf("error getting gtid_domain_id: %v", err)
	}
	gtid, err := gtid.ParseGtidWithDomainId(rawGtid, *domainId, logger.WithName("gtid"))
	if err != nil {
		return nil, fmt.Errorf("error parsing GTID %s: %v", rawGtid, err)
	}
	return gtid, nil
}

func (r *MariaDBReconciler) reconcileReplayBinlogsError(ctx context.Context, mariadb *mariadbv1alpha1.MariaDB,
	binlogLogger logr.Logger) (ctrl.Result, error) {
	startGtid, err := r.getStartGtid(ctx, mariadb, binlogLogger)
	if err != nil {
		return ctrl.Result{}, fmt.Errorf("error getting start GTID: %v", err)
	}
	logger := binlogLogger.WithValues("start-gtid", startGtid)

	pitr, err := r.RefResolver.PointInTimeRecovery(ctx, mariadb.Spec.BootstrapFrom.PointInTimeRecoveryRef, mariadb.Namespace)
	if err != nil {
		return ctrl.Result{}, fmt.Errorf("error getting PointInTimeRecoveryRef: %v", err)
	}
	storageClient, err := r.getStorageClient(ctx, pitr)
	if err != nil {
		return ctrl.Result{}, fmt.Errorf("error getting S3 client: %v", err)
	}
	if !storageClient.IsAuthenticated(ctx) {
		logger.Info("Object storage credentials not found. Skipping binlog timeline validation...", "err", err)
		return ctrl.Result{}, nil
	}

	logger.Info("Validating binlog timeline")
	if err := r.validateBinlogTimeline(ctx, mariadb, startGtid, pitr.Spec.StrictMode, storageClient, logger); err != nil {
		if errors.Is(err, binlog.ErrNoBinlogs) && !pitr.Spec.StrictMode {
			logger.Info("No binlogs available and strict mode is disabled. Skipping binlog replay...", "err", err)
			return ctrl.Result{}, errSkipBinlogReplay
		}
		errMsg := fmt.Sprintf("Invalid binary log timeline: %v", err)
		logger.Error(err, errMsg)
		r.Recorder.Eventf(mariadb, pitr, corev1.EventTypeWarning, mariadbv1alpha1.ReasonBinlogTimelineInvalid,
			mariadbv1alpha1.ReasonBinlogTimelineInvalid, errMsg)

		if err := r.patchStatus(ctx, mariadb, func(status *mariadbv1alpha1.MariaDBStatus) error {
			condition.SetReplayBinlogsError(status, errMsg)
			return nil
		}); err != nil {
			return ctrl.Result{}, fmt.Errorf("error patching MariaDB status: %v", err)
		}
		return ctrl.Result{RequeueAfter: 30 * time.Second}, nil
	}
	return ctrl.Result{}, nil
}

func (r *MariaDBReconciler) validateBinlogTimeline(ctx context.Context, mdb *mariadbv1alpha1.MariaDB, startGtid *gtid.Gtid,
	strictMode bool, storageClient interfaces.BlobStorage, logger logr.Logger) error {
	indexReader, err := storageClient.GetObjectWithOptions(ctx, binlog.BinlogIndexName)
	if err != nil {
		return fmt.Errorf("error getting binlog index: %v", err)
	}
	defer indexReader.Close()
	indexBytes, err := io.ReadAll(indexReader)
	if err != nil {
		return fmt.Errorf("error reading binlog index: %v", err)
	}
	var index binlog.BinlogIndex
	if err := yaml.Unmarshal(indexBytes, &index); err != nil {
		return fmt.Errorf("error unmarshalling binlog index: %v", err)
	}

	targetTime := mdb.Spec.BootstrapFrom.TargetRecoveryTimeOrDefault()
	binlogMetas, err := index.BuildTimeline(startGtid, targetTime, strictMode, logger)
	if err != nil {
		return fmt.Errorf(
			"error getting binlog timeline between GTID %s and target time %s: %w",
			startGtid.String(),
			targetTime.Format(time.RFC3339),
			err,
		)
	}
	binlogPath := make([]string, len(binlogMetas))
	for i, meta := range binlogMetas {
		binlogPath[i] = meta.ObjectStoragePath()
	}
	logger.Info("Got binlog timeline", "timeline", binlogPath)

	return nil
}

func (r *MariaDBReconciler) reconcilePITRStagingPVC(ctx context.Context, mariadb *mariadbv1alpha1.MariaDB) error {
	if shouldProvisionPITRStagingPVC(mariadb) {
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

func (r *MariaDBReconciler) reconcileAndWaitForPITRJob(ctx context.Context, mdb *mariadbv1alpha1.MariaDB,
	logger logr.Logger) (ctrl.Result, error) {
	key := mdb.PITRJobKey()
	var job batchv1.Job
	if err := r.Get(ctx, key, &job); err != nil {
		if apierrors.IsNotFound(err) {
			startGtid, err := r.getStartGtid(ctx, mdb, logger)
			if err != nil {
				return ctrl.Result{}, fmt.Errorf("error getting start GTID: %v", err)
			}
			logger.Info("Creating PointInTimeRecovery job", "name", key.Name, "start-gtid", startGtid)
			if err := r.createPITRJob(ctx, mdb, startGtid); err != nil {
				return ctrl.Result{}, err
			}
			return ctrl.Result{RequeueAfter: 1 * time.Second}, nil
		} else {
			return ctrl.Result{}, fmt.Errorf("error getting PointInTimeRecovery Job: %v", err)
		}
	}
	if !jobpkg.IsJobComplete(&job) {
		logger.V(1).Info("PointInTimeRecovery job not completed. Requeuing...")
		return ctrl.Result{RequeueAfter: 5 * time.Second}, nil
	}
	return ctrl.Result{}, nil
}

func (r *MariaDBReconciler) createPITRJob(ctx context.Context, mdb *mariadbv1alpha1.MariaDB, startGtid *gtid.Gtid) error {
	pitr, err := r.RefResolver.PointInTimeRecovery(ctx, mdb.Spec.BootstrapFrom.PointInTimeRecoveryRef, mdb.Namespace)
	if err != nil {
		return fmt.Errorf("error getting PointInTimeRecovery: %v", err)
	}
	pitrJob, err := r.Builder.BuildPITRJob(
		mdb.PITRJobKey(),
		pitr,
		mdb,
		builder.WithStartGtid(startGtid),
		builder.WithBootstrapFrom(mdb.Spec.BootstrapFrom),
	)
	if err != nil {
		return fmt.Errorf("error building PointInTimeRecovery Job: %v", err)
	}
	return r.Create(ctx, pitrJob)
}

func (r *MariaDBReconciler) cleanupPITRJob(ctx context.Context, mariadb *mariadbv1alpha1.MariaDB) error {
	var job batchv1.Job
	if err := r.Get(ctx, mariadb.PITRJobKey(), &job); err == nil {
		if err := r.Delete(ctx, &job, &client.DeleteOptions{PropagationPolicy: ptr.To(metav1.DeletePropagationBackground)}); err != nil {
			if !apierrors.IsNotFound(err) {
				return err
			}
		}
	}
	return nil
}

func (r *MariaDBReconciler) getStorageClient(ctx context.Context,
	pitr *mariadbv1alpha1.PointInTimeRecovery) (interfaces.BlobStorage, error) {
	storage := pitr.Spec.PointInTimeRecoveryStorage

	if storage.AzureBlob != nil {
		return r.getABSClient(ctx, pitr)
	}

	if storage.S3 != nil {
		return r.getS3Client(ctx, pitr)
	}

	return nil, fmt.Errorf("error getting a storage client, none configured. Either abs or s3 must be configure")

}

// getABSClient retrieves a configured Azure Blob Storage client
// This should not be used directly, see `getStorageClient`
func (r *MariaDBReconciler) getABSClient(ctx context.Context, pitr *mariadbv1alpha1.PointInTimeRecovery) (*azure.AzBlobClient, error) {
	abs := pitr.Spec.PointInTimeRecoveryStorage.AzureBlob
	if abs == nil {
		return nil, fmt.Errorf("error getting azure blob storage client. No abs config found")
	}

	opts := []azure.AzBlobOpt{
		azure.WithPrefix(abs.Prefix),
		azure.WithAccountName(abs.StorageAccountName),
	}

	// If `storageAccountKey` is not set, we rely on DefaultAzureCredential
	if abs.StorageAccountKey != nil {
		accountKey, err := r.RefResolver.SecretKeyRef(ctx, *abs.StorageAccountKey, pitr.Namespace)
		if err != nil {
			return nil, fmt.Errorf("error getting CA cert: %v", err)
		}
		opts = append(opts, azure.WithAccountKey(accountKey))
	}

	tls := ptr.Deref(abs.TLS, mariadbv1alpha1.TLSConfig{})
	if tls.Enabled {
		opts = append(opts, azure.WithTLSEnabled(true))
		// CASecretKeyRef is optional. Without it the system trust chain is used.
		if tls.CASecretKeyRef != nil {
			caCertBytes, err := r.RefResolver.SecretKeyRef(ctx, *tls.CASecretKeyRef, pitr.Namespace)
			if err != nil {
				return nil, fmt.Errorf("error getting CA cert: %v", err)
			}
			opts = append(opts, azure.WithTLSCACertBytes([]byte(caCertBytes)))
		}
	}

	return azure.NewAzBlobClient(
		"",
		abs.ContainerName,
		abs.ServiceURL,
		opts...,
	)
}

// getS3Client retrieves a configured S3 client
// @WARN: This should not be used directly, see `getStorageClient`
func (r *MariaDBReconciler) getS3Client(ctx context.Context, pitr *mariadbv1alpha1.PointInTimeRecovery) (*minio.Client, error) {
	s3 := pitr.Spec.PointInTimeRecoveryStorage.S3
	if s3 == nil {
		return nil, errors.New("error getting s3 client. No s3 config found")
	}

	return minio.NewMinioClientFromS3Config(
		ctx,
		*r.RefResolver,
		*s3,
		"",
		pitr.Namespace,
	)
}

func (r *MariaDBReconciler) shouldReconcilePITR(ctx context.Context, mdb *mariadbv1alpha1.MariaDB, logger logr.Logger) (bool, error) {
	if mdb.IsInitializing() || mdb.IsUpdating() || mdb.IsRestoringBackup() || mdb.IsResizingStorage() ||
		mdb.IsScalingOut() || mdb.IsRecoveringReplicas() || mdb.HasGaleraNotReadyCondition() ||
		mdb.IsSwitchingPrimary() || mdb.IsReplicationSwitchoverRequired() {
		logger.V(1).Info("Operation in progress. Skipping PITR reconciliation...")
		return false, nil
	}
	if !mdb.HasRestoredPhysicalBackup() {
		logger.V(1).Info("PhysicalBackup not restored. Skipping PITR reconciliation...")
		return false, nil
	}
	if mdb.HasReplayedBinlogs() || mdb.HasSkippedBinlogReplay() {
		logger.V(1).Info("Binlogs already replayed or skipped. Skipping PITR reconciliation...")
		return false, nil
	}
	if mdb.Spec.BootstrapFrom == nil || mdb.Spec.BootstrapFrom.PointInTimeRecoveryRef == nil {
		return false, nil
	}
	if mdb.IsGaleraEnabled() {
		// Surface this as a reconcile error (Ready condition + logs) instead of silently
		// skipping: the webhook rejects this combination, so reaching here means the
		// webhook was bypassed or the object predates the validation.
		return false, errors.New("binlog replay is not supported in Galera topologies")
	}

	// The Pods are deliberately not ready while binlog replay is pending: their readiness
	// probes fail to drain traffic from the server before replay. Gate on the replay target
	// accepting connections directly through the internal headless Service instead, which
	// keeps publishing the Pod's address while the Pod is not ready.
	podIndex, err := binlogReplayTargetPodIndex(mdb)
	if err != nil {
		logger.V(1).Info("Binlog replay target Pod not set. Skipping PITR reconciliation...", "error", err)
		return false, nil
	}
	sqlClient, err := sql.NewInternalClientWithPodIndex(ctx, mdb, r.RefResolver, podIndex)
	if err != nil {
		// Connecting pings the server, so this also covers the target not accepting connections yet.
		logger.V(1).Info("Binlog replay target Pod is not accepting connections. Skipping PITR reconciliation...",
			"error", err)
		return false, nil
	}
	defer sqlClient.Close()
	if err := sqlClient.Ping(ctx); err != nil {
		logger.V(1).Info("Binlog replay target Pod is not accepting connections. Skipping PITR reconciliation...")
		return false, nil
	}
	return true, nil
}

func (r *MariaDBReconciler) cleanupPITRStagingPVC(ctx context.Context, mariadb *mariadbv1alpha1.MariaDB) error {
	if !shouldProvisionPITRStagingPVC(mariadb) {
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

func shouldProvisionPITRStagingPVC(mariadb *mariadbv1alpha1.MariaDB) bool {
	b := mariadb.Spec.BootstrapFrom
	if b == nil {
		return false
	}
	return b.PointInTimeRecoveryRef != nil && b.StagingStorage != nil && b.StagingStorage.PersistentVolumeClaim != nil
}
