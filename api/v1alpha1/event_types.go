package v1alpha1

const (
	// ReasonReplicationResetStaleSwitchover indicates a stale switchover has been reset.
	ReasonReplicationResetStaleSwitchover = "ResetStaleSwitchover"
	// ReasonReplicationSwitchoverPostponed indicates a switchover is waiting for its new primary to become a configured replica.
	ReasonReplicationSwitchoverPostponed = "SwitchoverPostponed"
	// ReasonReplicationSwitchoverAbandoned indicates an in-flight switchover was reset because its new primary can no longer be promoted.
	ReasonReplicationSwitchoverAbandoned = "SwitchoverAbandoned"
	// ReasonReplicationPrimaryLock indicates that primary tables have a read lock.
	ReasonReplicationPrimaryLock = "PrimaryLock"
	// ReasonReplicationPrimaryReadonly indicates that primary is being changed to readonly mode.
	ReasonReplicationPrimaryReadonly = "PrimaryReadonly"
	// ReasonReplicationReplicaSync indicates that replicas are being synced with primary.
	ReasonReplicationReplicaSync = "ReplicaSync"
	// ReasonReplicationReplicaSyncErr indicates that an error has happened while replicas were being synced with primary.
	ReasonReplicationReplicaSyncErr = "ReplicaSyncErr"
	// ReasonReplicationPrimaryNewSync indicates that the new primary is being synced.
	ReasonReplicationPrimaryNewSync = "PrimaryNewSync"
	// ReasonReplicationPrimaryNewSync indicates that an error has happened while the new primary was being synced.
	ReasonReplicationPrimaryNewSyncErr = "PrimaryNewSyncErr"
	// ReasonReplicationPrimaryNew indicates that a new primary is being configured.
	ReasonReplicationPrimaryNew = "PrimaryNew"
	// ReasonReplicationReplicaConn indicates that replicas are connecting to the new primary.
	ReasonReplicationReplicaConn = "ReplicaConn"
	// ReasonReplicationPrimaryToReplica indicates that current primary is being unlocked to become a replica.
	ReasonReplicationPrimaryToReplica = "PrimaryToReplica"
	// ReasonReplicationReplicaDiverged indicates that a replica is further behind the primary than the configured GTID delta.
	ReasonReplicationReplicaDiverged = "ReplicaDiverged"
	// ReasonReplicationReplicaCaughtUp indicates that a previously diverged replica has caught up with the primary.
	ReasonReplicationReplicaCaughtUp = "ReplicaCaughtUp"

	// ReasonGaleraClusterHealthy indicates that the cluster is healthy,
	ReasonGaleraClusterHealthy = "GaleraClusterHealthy"
	// ReasonGaleraClusterNotHealthy indicates that the cluster is not healthy.
	ReasonGaleraClusterNotHealthy = "GaleraClusterNotHealthy"
	// ReasonGaleraClusterBootstrap indicates that the cluster is being bootstrapped.
	ReasonGaleraClusterBootstrap = "GaleraClusterBootstrap"
	// ReasonGaleraClusterBootstrapTimeout indicates that the cluster bootstrap has timed out.
	ReasonGaleraClusterBootstrapTimeout = "GaleraClusterBootstrapTimeout"
	// ReasonGaleraPodStateFetched indicates that the Pod state has been fetched successfully.
	ReasonGaleraPodStateFetched = "GaleraPodStateFetched"
	// ReasonGaleraPodRecovered indicates that the Pod has successfully recovered the sequence.
	ReasonGaleraPodRecovered = "GaleraPodRecovered"
	// ReasonGaleraPodSyncTimeout indicates that the Pod has timed out reaching the Sync state.
	ReasonGaleraPodSyncTimeout = "GaleraPodSyncTimeout"
	// ReasonGaleraPVCNotBound indicates that a Galera PVC is not in Bound phase, therefore the init process cannot be started.
	ReasonGaleraPVCNotBound = "GaleraPVCNotBound"

	// ReasonPrimarySwitching indicates that primary is being switched.
	ReasonPrimarySwitching = "PrimarySwitching"
	// ReasonPrimarySwitched indicates that primary has been switched.
	ReasonPrimarySwitched = "PrimarySwitched"

	// ReasonMaxScalePrimaryServerChanged indicates that the primary server managed by MaxScale has changed.
	ReasonMaxScalePrimaryServerChanged = "MaxScalePrimaryServerChanged"
	// ReasonMaxScaleNoPrimaryServer indicates that no server in the MaxScale pool holds the Master state,
	// so the pool is unable to route writes.
	ReasonMaxScaleNoPrimaryServer = "MaxScaleNoPrimaryServer"
	// ReasonMaxScaleMonitorRestarted indicates that a MaxScale Pod has been restarted to discard a stale
	// monitor topology that prevented any server from being promoted to Master.
	ReasonMaxScaleMonitorRestarted = "MaxScaleMonitorRestarted"
	// ReasonMaxScalePodForceDeleted indicates that a MaxScale Pod on a node that is no longer Ready has been
	// force-deleted, so that its StatefulSet recreates it on another node.
	ReasonMaxScalePodForceDeleted = "MaxScalePodForceDeleted"

	// ReasonWebhookUpdateFailed indicates that the webhook configuration update failed.
	ReasonWebhookUpdateFailed = "WebhookUpdateFailed"

	// ReasonCRDNotFound indicates that a third party CRD is not present in the cluster.
	ReasonCRDNotFound = "CRDNotFound"

	// SecretKeyNotFound indicates that a required Secret key could not be found.
	SecretKeyNotFound = "SecretKeyNotFound"

	// ReasonJobScheduled indicates that a Job has been scheduled.
	ReasonJobScheduled = "JobScheduled"

	// ReasonVolumeSnapshotCreated indicates that a VolumeSnapshot has been scheduled.
	ReasonVolumeSnapshotCreated = "VolumeSnapshotCreated"

	// ReasonMariaDBNotReady indicates that the MariaDB resource is not ready.
	ReasonMariaDBNotReady = "MariaDBNotReady"

	// ReasonMariaDBInitError indicates that an error has occurred during the MariaDB instance initialization.
	ReasonMariaDBInitError = "MariaDBInitError"

	// ReasonMariaDBScaleOutError indicates that an error has occurred during the MariaDB instance scale out operation.
	ReasonMariaDBScaleOutError = "MariaDBScaleOutError"

	// ReasonMariaDBReplicaRecoveryError indicates that an error has occurred during the MariaDB instance replica recovery operation.
	ReasonMariaDBReplicaRecoveryError = "MariaDBReplicaRecoveryError"

	// ReasonMariaDBReplicaRecoveryDisabled indicates that a replica needs recovery but replica recovery is disabled.
	ReasonMariaDBReplicaRecoveryDisabled = "MariaDBReplicaRecoveryDisabled"
	// ReasonMariaDBReplicaRecoveryPreserved indicates that a replica storage snapshot was taken before recovering it.
	ReasonMariaDBReplicaRecoveryPreserved = "MariaDBReplicaRecoveryPreserved"
	// ReasonMariaDBReplicaRecoveryRefused indicates that a replica was not recovered because its data could not be preserved.
	ReasonMariaDBReplicaRecoveryRefused = "MariaDBReplicaRecoveryRefused"
	// ReasonMariaDBReplicaRecoveryStorageLeak indicates that the backups taken for a replica recovery could not be deleted.
	ReasonMariaDBReplicaRecoveryStorageLeak = "MariaDBReplicaRecoveryStorageLeak"

	// ReasonBinlogArchivalError indicates that an error has occurred when archiving binary logs.
	ReasonBinlogArchivalError = "BinlogArchivalError"

	// ReasonBinlogArchived indicates that a binary log has been archived.
	ReasonBinlogArchived = "BinlogArchived"

	// ReasonBinlogTimelineInvalid indicates that an error has occurred when validating the binlog timeline to be used for point-in-time recovery.
	ReasonBinlogTimelineInvalid = "BinlogTimelineInvalid"
)
