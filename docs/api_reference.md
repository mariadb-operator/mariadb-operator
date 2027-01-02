# API Reference

## Packages
- [k8s.mariadb.com/v1alpha1](#k8smariadbcomv1alpha1)


## k8s.mariadb.com/v1alpha1

Package v1alpha1 contains API Schema definitions for the v1alpha1 API group




### Resource Types
- [Backup](#backup)
- [Connection](#connection)
- [Database](#database)
- [ExternalMariaDB](#externalmariadb)
- [Grant](#grant)
- [MariaDB](#mariadb)
- [MaxScale](#maxscale)
- [PhysicalBackup](#physicalbackup)
- [PointInTimeRecovery](#pointintimerecovery)
- [Restore](#restore)
- [SqlJob](#sqljob)
- [User](#user)



#### Affinity



Refer to the Kubernetes docs: https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#affinity-v1-core.



_Appears in:_
- [AffinityConfig](#affinityconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `podAntiAffinity` _[PodAntiAffinity](#podantiaffinity)_ |  |  | Optional: \{\} <br /> |
| `nodeAffinity` _[NodeAffinity](#nodeaffinity)_ |  |  | Optional: \{\} <br /> |


#### AffinityConfig



AffinityConfig defines policies to schedule Pods in Nodes.



_Appears in:_
- [BackupSpec](#backupspec)
- [Exporter](#exporter)
- [Job](#job)
- [JobPodTemplate](#jobpodtemplate)
- [MariaDBPodTemplate](#mariadbpodtemplate)
- [MariaDBSpec](#mariadbspec)
- [MaxScalePodTemplate](#maxscalepodtemplate)
- [MaxScaleSpec](#maxscalespec)
- [RestoreSpec](#restorespec)
- [SqlJobSpec](#sqljobspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `podAntiAffinity` _[PodAntiAffinity](#podantiaffinity)_ |  |  | Optional: \{\} <br /> |
| `nodeAffinity` _[NodeAffinity](#nodeaffinity)_ |  |  | Optional: \{\} <br /> |
| `antiAffinityEnabled` _boolean_ | AntiAffinityEnabled configures PodAntiAffinity so each Pod is scheduled in a different Node, enabling HA.<br />Make sure you have at least as many Nodes available as the replicas to not end up with unscheduled Pods. |  | Optional: \{\} <br /> |


#### Agent



Agent is a sidecar agent that co-operates with mariadb-operator.



_Appears in:_
- [Galera](#galera)
- [GaleraSpec](#galeraspec)
- [MariaDBSpec](#mariadbspec)
- [Replication](#replication)
- [ReplicationSpec](#replicationspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `command` _string array_ | Command to be used in the Container. |  | Optional: \{\} <br /> |
| `args` _string array_ | Args to be used in the Container. |  | Optional: \{\} <br /> |
| `env` _[EnvVar](#envvar) array_ | Env represents the environment variables to be injected in a container. |  | Optional: \{\} <br /> |
| `envFrom` _[EnvFromSource](#envfromsource) array_ | EnvFrom represents the references (via ConfigMap and Secrets) to environment variables to be injected in the container. |  | Optional: \{\} <br /> |
| `volumeMounts` _[VolumeMount](#volumemount) array_ | VolumeMounts to be used in the Container. |  | Optional: \{\} <br /> |
| `livenessProbe` _[Probe](#probe)_ | LivenessProbe to be used in the Container. |  | Optional: \{\} <br /> |
| `readinessProbe` _[Probe](#probe)_ | ReadinessProbe to be used in the Container. |  | Optional: \{\} <br /> |
| `startupProbe` _[Probe](#probe)_ | StartupProbe to be used in the Container. |  | Optional: \{\} <br /> |
| `resources` _[ResourceRequirements](#resourcerequirements)_ | Resources describes the compute resource requirements. |  | Optional: \{\} <br /> |
| `securityContext` _[SecurityContext](#securitycontext)_ | SecurityContext holds security configuration that will be applied to a container. |  | Optional: \{\} <br /> |
| `lifecycle` _[Lifecycle](#lifecycle)_ | Lifecycle are actions that the management system should take in response to container lifecycle events. |  | Optional: \{\} <br /> |
| `image` _string_ | Image name to be used by the MariaDB instances. The supported format is `<image>:<tag>`. |  | Optional: \{\} <br /> |
| `imagePullPolicy` _[PullPolicy](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#pullpolicy-v1-core)_ | ImagePullPolicy is the image pull policy. One of `Always`, `Never` or `IfNotPresent`. If not defined, it defaults to `IfNotPresent`. |  | Enum: [Always Never IfNotPresent] <br />Optional: \{\} <br /> |
| `port` _integer_ | Port where the agent will be listening for API connections. |  | Optional: \{\} <br /> |
| `probePort` _integer_ | Port where the agent will be listening for probe connections. |  | Optional: \{\} <br /> |
| `kubernetesAuth` _[KubernetesAuth](#kubernetesauth)_ | KubernetesAuth to be used by the agent container |  | Optional: \{\} <br /> |
| `basicAuth` _[BasicAuth](#basicauth)_ | BasicAuth to be used by the agent container |  | Optional: \{\} <br /> |
| `gracefulShutdownTimeout` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#duration-v1-meta)_ | GracefulShutdownTimeout is the time we give to the agent container in order to gracefully terminate in-flight requests. |  | Optional: \{\} <br /> |


#### AzureBlob







_Appears in:_
- [BackupStorage](#backupstorage)
- [BootstrapFrom](#bootstrapfrom)
- [PhysicalBackupStorage](#physicalbackupstorage)
- [PointInTimeRecoveryStorage](#pointintimerecoverystorage)
- [RestoreSource](#restoresource)
- [RestoreSpec](#restorespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `containerName` _string_ | ContainerName is the name of the storage container. |  | Required: \{\} <br /> |
| `serviceURL` _string_ | ServiceURL is the full URL for connecting to Azure, usually in the form: http(s)://<account>.blob.core.windows.net/. |  | Required: \{\} <br /> |
| `prefix` _string_ | Prefix indicates a folder/subfolder in the container. For example: mariadb/ or mariadb/backups. A trailing slash '/' is added if not provided. |  | Optional: \{\} <br /> |
| `storageAccountName` _string_ | StorageAccountName is the name of the storage account. Pairs with StorageAccountKey for static credential authentication |  | Optional: \{\} <br /> |
| `storageAccountKey` _[SecretKeySelector](#secretkeyselector)_ | StorageAccountKey is a reference to a Secret key containing the Azure Blob Storage Storage account Key. Pairs with StorageAccountKey for static credential authentication |  | Optional: \{\} <br /> |
| `tls` _[TLSConfig](#tlsconfig)_ | TLS provides the configuration required to establish TLS connections with Azure Blob Storage. |  | Optional: \{\} <br /> |


#### Backup



Backup is the Schema for the backups API. It is used to define backup jobs and its storage.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `k8s.mariadb.com/v1alpha1` | | |
| `kind` _string_ | `Backup` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[BackupSpec](#backupspec)_ |  |  |  |


#### BackupContentType

_Underlying type:_ _string_

BackupContentType defines the backup content type.



_Appears in:_
- [BootstrapFrom](#bootstrapfrom)

| Field | Description |
| --- | --- |
| `Logical` | BackupContentTypeLogical represents a logical backup created using mariadb-dump.<br /> |
| `Physical` | BackupContentTypePhysical represents a physical backup created using mariadb-backup or a VolumeSnapshot.<br /> |


#### BackupSpec



BackupSpec defines the desired state of Backup



_Appears in:_
- [Backup](#backup)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `args` _string array_ | Args to be used in the Container. |  | Optional: \{\} <br /> |
| `resources` _[ResourceRequirements](#resourcerequirements)_ | Resources describes the compute resource requirements. |  | Optional: \{\} <br /> |
| `securityContext` _[SecurityContext](#securitycontext)_ | SecurityContext holds security configuration that will be applied to a container. |  | Optional: \{\} <br /> |
| `podMetadata` _[Metadata](#metadata)_ | PodMetadata defines extra metadata for the Pod. |  | Optional: \{\} <br /> |
| `imagePullSecrets` _[LocalObjectReference](#localobjectreference) array_ | ImagePullSecrets is the list of pull Secrets to be used to pull the image. |  | Optional: \{\} <br /> |
| `podSecurityContext` _[PodSecurityContext](#podsecuritycontext)_ | SecurityContext holds pod-level security attributes and common container settings. |  | Optional: \{\} <br /> |
| `serviceAccountName` _string_ | ServiceAccountName is the name of the ServiceAccount to be used by the Pods. |  | Optional: \{\} <br /> |
| `affinity` _[AffinityConfig](#affinityconfig)_ | Affinity to be used in the Pod. |  | Optional: \{\} <br /> |
| `nodeSelector` _object (keys:string, values:string)_ | NodeSelector to be used in the Pod. |  | Optional: \{\} <br /> |
| `tolerations` _[Toleration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#toleration-v1-core) array_ | Tolerations to be used in the Pod. |  | Optional: \{\} <br /> |
| `priorityClassName` _string_ | PriorityClassName to be used in the Pod. |  | Optional: \{\} <br /> |
| `successfulJobsHistoryLimit` _integer_ | SuccessfulJobsHistoryLimit defines the maximum number of successful Jobs to be displayed. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `failedJobsHistoryLimit` _integer_ | FailedJobsHistoryLimit defines the maximum number of failed Jobs to be displayed. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `timeZone` _string_ | TimeZone defines the timezone associated with the cron expression. |  | Optional: \{\} <br /> |
| `mariaDbRef` _[MariaDBRef](#mariadbref)_ | MariaDBRef is a reference to a MariaDB object. |  | Required: \{\} <br /> |
| `compression` _[CompressAlgorithm](#compressalgorithm)_ | Compression algorithm to be used in the Backup. |  | Enum: [none bzip2 gzip zstd] <br />Optional: \{\} <br /> |
| `compressionThreads` _integer_ | CompressionThreads defines the number of CPU threads to use for compression. It only has effect when compression is set to zstd.<br />Defaults to all available CPUs. |  | Minimum: 1 <br />Optional: \{\} <br /> |
| `stagingStorage` _[StagingStorage](#stagingstorage)_ | StagingStorage defines the temporary storage used to keep external backups (i.e. S3 or AzureBlob) while they are being processed.<br />It defaults to an emptyDir volume, meaning that the backups will be temporarily stored in the node where the Backup Job is scheduled.<br />The staging area gets cleaned up after each backup is completed, consider this for sizing it appropriately. |  | Optional: \{\} <br /> |
| `storage` _[BackupStorage](#backupstorage)_ | Storage defines the final storage for backups. |  | Required: \{\} <br /> |
| `schedule` _[Schedule](#schedule)_ | Schedule defines when the Backup will be taken. |  | Optional: \{\} <br /> |
| `maxRetention` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#duration-v1-meta)_ | MaxRetention defines the retention policy for backups. Old backups will be cleaned up by the Backup Job.<br />It defaults to 30 days. |  | Optional: \{\} <br /> |
| `databases` _string array_ | Databases defines the logical databases to be backed up. If not provided, all databases are backed up. |  | Optional: \{\} <br /> |
| `ignoreGlobalPriv` _boolean_ | IgnoreGlobalPriv indicates to ignore the mysql.global_priv in backups.<br />If not provided, it will default to true when the referred MariaDB instance has Galera enabled and otherwise to false.<br />See: https://github.com/mariadb-operator/mariadb-operator/issues/556 |  | Optional: \{\} <br /> |
| `logLevel` _string_ | LogLevel to be used in the Backup Job. It defaults to 'info'. | info | Enum: [debug info warn error dpanic panic fatal] <br />Optional: \{\} <br /> |
| `backoffLimit` _integer_ | BackoffLimit defines the maximum number of attempts to successfully take a Backup. |  | Optional: \{\} <br /> |
| `restartPolicy` _[RestartPolicy](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#restartpolicy-v1-core)_ | RestartPolicy to be added to the Backup Pod. | OnFailure | Enum: [Always OnFailure Never] <br />Optional: \{\} <br /> |
| `inheritMetadata` _[Metadata](#metadata)_ | InheritMetadata defines the metadata to be inherited by children resources. |  | Optional: \{\} <br /> |


#### BackupStorage



BackupStorage defines the final storage for backups.



_Appears in:_
- [BackupSpec](#backupspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `s3` _[S3](#s3)_ | S3 defines the configuration to store backups in a S3 compatible storage. |  | Optional: \{\} <br /> |
| `azureBlob` _[AzureBlob](#azureblob)_ | AzureBlob defines the configuration to store backups in a AzureBlob compatible storage. |  | Optional: \{\} <br /> |
| `persistentVolumeClaim` _[PersistentVolumeClaimSpec](#persistentvolumeclaimspec)_ | PersistentVolumeClaim is a Kubernetes PVC specification. |  | Optional: \{\} <br /> |
| `volume` _[StorageVolumeSource](#storagevolumesource)_ | Volume is a Kubernetes volume specification. |  | Optional: \{\} <br /> |


#### BasicAuth



BasicAuth refers to the basic authentication mechanism utilized for establishing a connection from the operator to the agent.



_Appears in:_
- [Agent](#agent)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | Enabled is a flag to enable BasicAuth |  | Optional: \{\} <br /> |
| `username` _string_ | Username to be used for basic authentication |  | Optional: \{\} <br /> |
| `passwordSecretKeyRef` _[GeneratedSecretKeyRef](#generatedsecretkeyref)_ | PasswordSecretKeyRef to be used for basic authentication |  | Optional: \{\} <br /> |


#### BootstrapFrom



BootstrapFrom defines a source to bootstrap MariaDB from.



_Appears in:_
- [MariaDBSpec](#mariadbspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `backupRef` _[TypedLocalObjectReference](#typedlocalobjectreference)_ | BackupRef is reference to a backup object. If the Kind is not specified, a logical Backup is assumed.<br />This field takes precedence over S3 and Volume sources. |  | Optional: \{\} <br /> |
| `volumeSnapshotRef` _[LocalObjectReference](#localobjectreference)_ | VolumeSnapshotRef is a reference to a VolumeSnapshot object.<br />This field takes precedence over S3 and Volume sources. |  | Optional: \{\} <br /> |
| `pointInTimeRecoveryRef` _[LocalObjectReference](#localobjectreference)_ | PointInTimeRecoveryRef is a reference to a PointInTimeRecovery object.<br />Providing this field implies restoring the PhysicalBackup referenced in the PointInTimeRecovery object and replaying the<br />archived binary logs up to the point-in-time restoration target, defined by the targetRecoveryTime field. |  | Optional: \{\} <br /> |
| `backupContentType` _[BackupContentType](#backupcontenttype)_ | BackupContentType is the backup content type available in the source to bootstrap from.<br />It is inferred based on the BackupRef and VolumeSnapshotRef fields. If inference is not possible, it defaults to Logical.<br />Set this field explicitly when using physical backups from S3 or Volume sources. |  | Enum: [Logical Physical] <br />Optional: \{\} <br /> |
| `s3` _[S3](#s3)_ | S3 defines the configuration to restore backups from a S3 compatible storage.<br />This field takes precedence over the Volume source. |  | Optional: \{\} <br /> |
| `azureBlob` _[AzureBlob](#azureblob)_ | AzureBlob defines the configuration to restore from Azure Blob compatible storage.<br />This field takes precedence over the Volume source. |  | Optional: \{\} <br /> |
| `volume` _[StorageVolumeSource](#storagevolumesource)_ | Volume is a Kubernetes Volume object that contains a backup. |  | Optional: \{\} <br /> |
| `targetRecoveryTime` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#time-v1-meta)_ | TargetRecoveryTime is a RFC3339 (1970-01-01T00:00:00Z) date and time that defines the point in time recovery objective.<br />It is used to determine the closest restoration source in time. |  | Optional: \{\} <br /> |
| `stagingStorage` _[StagingStorage](#stagingstorage)_ | StagingStorage defines the temporary storage used to keep external backups and binary logs (i.e. S3) while they are being processed.<br />It defaults to an emptyDir volume, meaning that the backups will be temporarily stored in the node where the Job is scheduled. |  | Optional: \{\} <br /> |
| `restoreJob` _[Job](#job)_ | RestoreJob defines additional properties for the restoration Job. |  | Optional: \{\} <br /> |
| `logLevel` _string_ | LogLevel to be used in the mariadb-operator container of the restoration Job. It defaults to 'info'. | info | Enum: [debug info warn error dpanic panic fatal] <br />Optional: \{\} <br /> |


#### CSIVolumeSource



Refer to the Kubernetes docs: https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#csivolumesource-v1-core.



_Appears in:_
- [MariaDBVolume](#mariadbvolume)
- [MariaDBVolumeSource](#mariadbvolumesource)
- [StorageVolumeSource](#storagevolumesource)
- [Volume](#volume)
- [VolumeSource](#volumesource)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `driver` _string_ |  |  |  |
| `readOnly` _boolean_ |  |  | Optional: \{\} <br /> |
| `fsType` _string_ |  |  | Optional: \{\} <br /> |
| `volumeAttributes` _object (keys:string, values:string)_ |  |  | Optional: \{\} <br /> |
| `nodePublishSecretRef` _[LocalObjectReference](#localobjectreference)_ |  |  | Optional: \{\} <br /> |


#### CleanupPolicy

_Underlying type:_ _string_

CleanupPolicy defines the behavior for cleaning up a resource.



_Appears in:_
- [DatabaseSpec](#databasespec)
- [GrantSpec](#grantspec)
- [MariaDBSpec](#mariadbspec)
- [SQLTemplate](#sqltemplate)
- [UserSpec](#userspec)

| Field | Description |
| --- | --- |
| `Skip` | CleanupPolicySkip indicates that the resource will NOT be deleted from the database after the CR is deleted.<br /> |
| `Delete` | CleanupPolicyDelete indicates that the resource will be deleted from the database after the CR is deleted.<br /> |


#### CompressAlgorithm

_Underlying type:_ _string_

CompressAlgorithm defines the compression algorithm for a Backup resource.



_Appears in:_
- [BackupSpec](#backupspec)
- [PhysicalBackupSpec](#physicalbackupspec)
- [PointInTimeRecoverySpec](#pointintimerecoveryspec)

| Field | Description |
| --- | --- |
| `none` | No compression<br /> |
| `bzip2` | Bzip2 compression. Good compression ratio, but slower compression/decompression speed compared to gzip.<br /> |
| `gzip` | Gzip compression. Good compression/decompression speed, but worse compression ratio compared to bzip2.<br /> |
| `zstd` | Zstd compression. Excellent compression/decompression speed with good compression ratio.<br /> |


#### ConfigMapKeySelector



Refer to the Kubernetes docs: https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#configmapkeyselector-v1-core.



_Appears in:_
- [EnvVarSource](#envvarsource)
- [MariaDBSpec](#mariadbspec)
- [SqlJobSpec](#sqljobspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ |  |  | Optional: \{\} <br /> |
| `key` _string_ |  |  |  |


#### ConfigMapVolumeSource



Refer to the Kubernetes docs: https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#configmapvolumesource-v1-core.



_Appears in:_
- [MariaDBVolume](#mariadbvolume)
- [MariaDBVolumeSource](#mariadbvolumesource)
- [Volume](#volume)
- [VolumeSource](#volumesource)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ |  |  | Optional: \{\} <br /> |
| `defaultMode` _integer_ |  |  | Optional: \{\} <br /> |


#### Connection



Connection is the Schema for the connections API. It is used to configure connection strings for the applications connecting to MariaDB.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `k8s.mariadb.com/v1alpha1` | | |
| `kind` _string_ | `Connection` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[ConnectionSpec](#connectionspec)_ |  |  |  |


#### ConnectionSpec



ConnectionSpec defines the desired state of Connection



_Appears in:_
- [Connection](#connection)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `secretName` _string_ | SecretName to be used in the Connection. |  | Optional: \{\} <br /> |
| `secretTemplate` _[SecretTemplate](#secrettemplate)_ | SecretTemplate to be used in the Connection. |  | Optional: \{\} <br /> |
| `healthCheck` _[HealthCheck](#healthcheck)_ | HealthCheck to be used in the Connection. |  | Optional: \{\} <br /> |
| `params` _object (keys:string, values:string)_ | Params to be used in the Connection. |  | Optional: \{\} <br /> |
| `serviceName` _string_ | ServiceName to be used in the Connection. |  | Optional: \{\} <br /> |
| `port` _integer_ | Port to connect to. If not provided, it defaults to the MariaDB port or to the first MaxScale listener. |  | Optional: \{\} <br /> |
| `mariaDbRef` _[MariaDBRef](#mariadbref)_ | MariaDBRef is a reference to the MariaDB to connect to. Either MariaDBRef or MaxScaleRef must be provided. |  | Optional: \{\} <br /> |
| `maxScaleRef` _[ObjectReference](#objectreference)_ | MaxScaleRef is a reference to the MaxScale to connect to. Either MariaDBRef or MaxScaleRef must be provided. |  | Optional: \{\} <br /> |
| `username` _string_ | Username to use for configuring the Connection. |  | Required: \{\} <br /> |
| `passwordSecretKeyRef` _[SecretKeySelector](#secretkeyselector)_ | PasswordSecretKeyRef is a reference to the password to use for configuring the Connection.<br />Either passwordSecretKeyRef or tlsClientCertSecretRef must be provided as client credentials.<br />If the referred Secret is labeled with "k8s.mariadb.com/watch", updates may be performed to the Secret in order to update the password. |  | Optional: \{\} <br /> |
| `tlsClientCertSecretRef` _[LocalObjectReference](#localobjectreference)_ | TLSClientCertSecretRef is a reference to a Kubernetes TLS Secret used as authentication when checking the connection health.<br />Either passwordSecretKeyRef or tlsClientCertSecretRef must be provided as client credentials.<br />If not provided, the client certificate provided by the referred MariaDB is used if TLS is enabled.<br />If the referred Secret is labeled with "k8s.mariadb.com/watch", updates may be performed to the Secret in order to update the client certificate. |  | Optional: \{\} <br /> |
| `host` _string_ | Host to connect to. If not provided, it defaults to the MariaDB host or to the MaxScale host. |  | Optional: \{\} <br /> |
| `database` _string_ | Database to use when configuring the Connection. |  | Optional: \{\} <br /> |


#### ConnectionTemplate



ConnectionTemplate defines a template to customize Connection objects.



_Appears in:_
- [ConnectionSpec](#connectionspec)
- [ExternalMariaDBSpec](#externalmariadbspec)
- [MariaDBSpec](#mariadbspec)
- [MaxScaleSpec](#maxscalespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `secretName` _string_ | SecretName to be used in the Connection. |  | Optional: \{\} <br /> |
| `secretTemplate` _[SecretTemplate](#secrettemplate)_ | SecretTemplate to be used in the Connection. |  | Optional: \{\} <br /> |
| `healthCheck` _[HealthCheck](#healthcheck)_ | HealthCheck to be used in the Connection. |  | Optional: \{\} <br /> |
| `params` _object (keys:string, values:string)_ | Params to be used in the Connection. |  | Optional: \{\} <br /> |
| `serviceName` _string_ | ServiceName to be used in the Connection. |  | Optional: \{\} <br /> |
| `port` _integer_ | Port to connect to. If not provided, it defaults to the MariaDB port or to the first MaxScale listener. |  | Optional: \{\} <br /> |


#### Container



Container object definition.



_Appears in:_
- [MariaDBPodTemplate](#mariadbpodtemplate)
- [MariaDBSpec](#mariadbspec)
- [MaxScalePodTemplate](#maxscalepodtemplate)
- [MaxScaleSpec](#maxscalespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name to be given to the container. |  | Optional: \{\} <br /> |
| `image` _string_ | Image name to be used by the container. The supported format is `<image>:<tag>`. |  | Required: \{\} <br /> |
| `imagePullPolicy` _[PullPolicy](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#pullpolicy-v1-core)_ | ImagePullPolicy is the image pull policy. One of `Always`, `Never` or `IfNotPresent`. If not defined, it defaults to `IfNotPresent`. |  | Enum: [Always Never IfNotPresent] <br />Optional: \{\} <br /> |
| `command` _string array_ | Command to be used in the Container. |  | Optional: \{\} <br /> |
| `args` _string array_ | Args to be used in the Container. |  | Optional: \{\} <br /> |
| `env` _[EnvVar](#envvar) array_ | Env represents the environment variables to be injected in a container. |  | Optional: \{\} <br /> |
| `volumeMounts` _[VolumeMount](#volumemount) array_ | VolumeMounts to be used in the Container. |  | Optional: \{\} <br /> |
| `resources` _[ResourceRequirements](#resourcerequirements)_ | Resources describes the compute resource requirements. |  | Optional: \{\} <br /> |


#### ContainerTemplate



ContainerTemplate defines a template to configure Container objects.



_Appears in:_
- [Agent](#agent)
- [InitContainer](#initcontainer)
- [MariaDBSpec](#mariadbspec)
- [MaxScaleSpec](#maxscalespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `command` _string array_ | Command to be used in the Container. |  | Optional: \{\} <br /> |
| `args` _string array_ | Args to be used in the Container. |  | Optional: \{\} <br /> |
| `env` _[EnvVar](#envvar) array_ | Env represents the environment variables to be injected in a container. |  | Optional: \{\} <br /> |
| `envFrom` _[EnvFromSource](#envfromsource) array_ | EnvFrom represents the references (via ConfigMap and Secrets) to environment variables to be injected in the container. |  | Optional: \{\} <br /> |
| `volumeMounts` _[VolumeMount](#volumemount) array_ | VolumeMounts to be used in the Container. |  | Optional: \{\} <br /> |
| `livenessProbe` _[Probe](#probe)_ | LivenessProbe to be used in the Container. |  | Optional: \{\} <br /> |
| `readinessProbe` _[Probe](#probe)_ | ReadinessProbe to be used in the Container. |  | Optional: \{\} <br /> |
| `startupProbe` _[Probe](#probe)_ | StartupProbe to be used in the Container. |  | Optional: \{\} <br /> |
| `resources` _[ResourceRequirements](#resourcerequirements)_ | Resources describes the compute resource requirements. |  | Optional: \{\} <br /> |
| `securityContext` _[SecurityContext](#securitycontext)_ | SecurityContext holds security configuration that will be applied to a container. |  | Optional: \{\} <br /> |
| `lifecycle` _[Lifecycle](#lifecycle)_ | Lifecycle are actions that the management system should take in response to container lifecycle events. |  | Optional: \{\} <br /> |


#### CooperativeMonitoring

_Underlying type:_ _string_

CooperativeMonitoring enables coordination between multiple MaxScale instances running monitors.
See: https://mariadb.com/docs/server/architecture/components/maxscale/monitors/mariadbmon/use-cooperative-locking-ha-maxscale-mariadb-monitor/



_Appears in:_
- [MaxScaleMonitor](#maxscalemonitor)

| Field | Description |
| --- | --- |
| `majority_of_all` | CooperativeMonitoringMajorityOfAll requires a lock from the majority of the MariaDB servers, even the ones that are down.<br /> |
| `majority_of_running` | CooperativeMonitoringMajorityOfRunning requires a lock from the majority of the MariaDB servers.<br /> |


#### Cordoning



Cordoning defines the parameters for cordoning a resource, resulting in the connections being blocked.



_Appears in:_
- [MariaDBMaintenance](#mariadbmaintenance)
- [MaxScaleMaintenance](#maxscalemaintenance)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `cordon` _boolean_ | Cordon blocks connections to the resource. |  | Optional: \{\} <br /> |


#### CronJobTemplate



CronJobTemplate defines parameters for configuring CronJob objects.



_Appears in:_
- [BackupSpec](#backupspec)
- [SqlJobSpec](#sqljobspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `successfulJobsHistoryLimit` _integer_ | SuccessfulJobsHistoryLimit defines the maximum number of successful Jobs to be displayed. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `failedJobsHistoryLimit` _integer_ | FailedJobsHistoryLimit defines the maximum number of failed Jobs to be displayed. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `timeZone` _string_ | TimeZone defines the timezone associated with the cron expression. |  | Optional: \{\} <br /> |


#### Database



Database is the Schema for the databases API. It is used to define a logical database as if you were running a 'CREATE DATABASE' statement.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `k8s.mariadb.com/v1alpha1` | | |
| `kind` _string_ | `Database` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[DatabaseSpec](#databasespec)_ |  |  |  |


#### DatabaseSpec



DatabaseSpec defines the desired state of Database



_Appears in:_
- [Database](#database)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `requeueInterval` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#duration-v1-meta)_ | RequeueInterval is used to perform requeue reconciliations. |  | Optional: \{\} <br /> |
| `retryInterval` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#duration-v1-meta)_ | RetryInterval is the interval used to perform retries. |  | Optional: \{\} <br /> |
| `cleanupPolicy` _[CleanupPolicy](#cleanuppolicy)_ | CleanupPolicy defines the behavior for cleaning up a SQL resource. |  | Enum: [Skip Delete] <br />Optional: \{\} <br /> |
| `mariaDbRef` _[MariaDBRef](#mariadbref)_ | MariaDBRef is a reference to a MariaDB object. |  | Required: \{\} <br /> |
| `characterSet` _string_ | CharacterSet to use in the Database. | utf8 | Optional: \{\} <br /> |
| `collate` _string_ | Collate to use in the Database. | utf8_general_ci | Optional: \{\} <br /> |
| `name` _string_ | Name overrides the default Database name provided by metadata.name. |  | MaxLength: 80 <br />Optional: \{\} <br /> |


#### EmptyDirVolumeSource



Refer to the Kubernetes docs: https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#emptydirvolumesource-v1-core.



_Appears in:_
- [MariaDBVolume](#mariadbvolume)
- [MariaDBVolumeSource](#mariadbvolumesource)
- [StorageVolumeSource](#storagevolumesource)
- [Volume](#volume)
- [VolumeSource](#volumesource)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `medium` _[StorageMedium](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#storagemedium-v1-core)_ |  |  | Optional: \{\} <br /> |
| `sizeLimit` _[Quantity](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#quantity-resource-api)_ |  |  | Optional: \{\} <br /> |


#### EnvFromSource



Refer to the Kubernetes docs: https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#envfromsource-v1-core.



_Appears in:_
- [Agent](#agent)
- [ContainerTemplate](#containertemplate)
- [InitContainer](#initcontainer)
- [MariaDBSpec](#mariadbspec)
- [MaxScaleSpec](#maxscalespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `prefix` _string_ |  |  | Optional: \{\} <br /> |
| `configMapRef` _[LocalObjectReference](#localobjectreference)_ |  |  | Optional: \{\} <br /> |
| `secretRef` _[LocalObjectReference](#localobjectreference)_ |  |  | Optional: \{\} <br /> |


#### EnvVar



Refer to the Kubernetes docs: https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#envvarsource-v1-core.



_Appears in:_
- [Agent](#agent)
- [Container](#container)
- [ContainerTemplate](#containertemplate)
- [InitContainer](#initcontainer)
- [MariaDBSpec](#mariadbspec)
- [MaxScaleSpec](#maxscalespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name of the environment variable. Must be a C_IDENTIFIER. |  |  |
| `value` _string_ |  |  | Optional: \{\} <br /> |
| `valueFrom` _[EnvVarSource](#envvarsource)_ |  |  | Optional: \{\} <br /> |


#### EnvVarSource



Refer to the Kubernetes docs: https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#envvarsource-v1-core.



_Appears in:_
- [EnvVar](#envvar)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `fieldRef` _[ObjectFieldSelector](#objectfieldselector)_ |  |  | Optional: \{\} <br /> |
| `configMapKeyRef` _[ConfigMapKeySelector](#configmapkeyselector)_ |  |  | Optional: \{\} <br /> |
| `secretKeyRef` _[SecretKeySelector](#secretkeyselector)_ |  |  | Optional: \{\} <br /> |


#### EphemeralVolumeSource



Refer to the Kubernetes docs: https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#ephemeralvolumesource-v1-core.



_Appears in:_
- [MariaDBVolume](#mariadbvolume)
- [MariaDBVolumeSource](#mariadbvolumesource)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `volumeClaimTemplate` _[VolumeClaimTemplate](#volumeclaimtemplate)_ |  |  |  |


#### ExecAction



Refer to the Kubernetes docs: https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#execaction-v1-core.



_Appears in:_
- [LifecycleHandler](#lifecyclehandler)
- [Probe](#probe)
- [ProbeHandler](#probehandler)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `command` _string array_ |  |  | Optional: \{\} <br /> |


#### Exporter



Exporter defines a metrics exporter container.



_Appears in:_
- [MariadbMetrics](#mariadbmetrics)
- [MaxScaleMetrics](#maxscalemetrics)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `image` _string_ | Image name to be used as metrics exporter. The supported format is `<image>:<tag>`.<br />Only mysqld-exporter >= v0.15.0 is supported: https://github.com/prometheus/mysqld_exporter |  | Optional: \{\} <br /> |
| `imagePullPolicy` _[PullPolicy](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#pullpolicy-v1-core)_ | ImagePullPolicy is the image pull policy. One of `Always`, `Never` or `IfNotPresent`. If not defined, it defaults to `IfNotPresent`. |  | Enum: [Always Never IfNotPresent] <br />Optional: \{\} <br /> |
| `imagePullSecrets` _[LocalObjectReference](#localobjectreference) array_ | ImagePullSecrets is the list of pull Secrets to be used to pull the image. |  | Optional: \{\} <br /> |
| `args` _string array_ | Args to be used in the Container. |  | Optional: \{\} <br /> |
| `port` _integer_ | Port where the exporter will be listening for connections. |  | Optional: \{\} <br /> |
| `resources` _[ResourceRequirements](#resourcerequirements)_ | Resources describes the compute resource requirements. |  | Optional: \{\} <br /> |
| `podMetadata` _[Metadata](#metadata)_ | PodMetadata defines extra metadata for the Pod. |  | Optional: \{\} <br /> |
| `securityContext` _[SecurityContext](#securitycontext)_ | SecurityContext holds container-level security attributes. |  | Optional: \{\} <br /> |
| `podSecurityContext` _[PodSecurityContext](#podsecuritycontext)_ | SecurityContext holds pod-level security attributes and common container settings. |  | Optional: \{\} <br /> |
| `affinity` _[AffinityConfig](#affinityconfig)_ | Affinity to be used in the Pod. |  | Optional: \{\} <br /> |
| `nodeSelector` _object (keys:string, values:string)_ | NodeSelector to be used in the Pod. |  | Optional: \{\} <br /> |
| `tolerations` _[Toleration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#toleration-v1-core) array_ | Tolerations to be used in the Pod. |  | Optional: \{\} <br /> |
| `priorityClassName` _string_ | PriorityClassName to be used in the Pod. |  | Optional: \{\} <br /> |


#### ExternalMariaDB



ExternalMariaDB is the Schema for the external MariaDBs API. It is used to define external MariaDB server.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `k8s.mariadb.com/v1alpha1` | | |
| `kind` _string_ | `ExternalMariaDB` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[ExternalMariaDBSpec](#externalmariadbspec)_ |  |  |  |


#### ExternalMariaDBSpec



ExternalMariaDBSpec defines the desired state of an External MariaDB



_Appears in:_
- [ExternalMariaDB](#externalmariadb)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `image` _string_ | Image name to be used to perform operations on the external MariaDB, for example, for taking backups.<br />The supported format is `<image>:<tag>`. Only MariaDB official images are supported.<br />If not provided, the MariaDB image version be inferred by the operator in runtime. The default MariaDB image will be used in this case, |  | Optional: \{\} <br /> |
| `imagePullPolicy` _[PullPolicy](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#pullpolicy-v1-core)_ | ImagePullPolicy is the image pull policy. One of `Always`, `Never` or `IfNotPresent`. If not defined, it defaults to `IfNotPresent`. |  | Enum: [Always Never IfNotPresent] <br />Optional: \{\} <br /> |
| `imagePullSecrets` _[LocalObjectReference](#localobjectreference) array_ | ImagePullSecrets is the list of pull Secrets to be used to pull the image. |  | Optional: \{\} <br /> |
| `inheritMetadata` _[Metadata](#metadata)_ | InheritMetadata defines the metadata to be inherited by children resources. |  | Optional: \{\} <br /> |
| `host` _string_ | Hostname of the external MariaDB. |  | Required: \{\} <br /> |
| `port` _integer_ | Port of the external MariaDB. | 3306 | Optional: \{\} <br /> |
| `username` _string_ | Username is the username to connect to the external MariaDB. |  | Required: \{\} <br /> |
| `passwordSecretKeyRef` _[SecretKeySelector](#secretkeyselector)_ | PasswordSecretKeyRef is a reference to the password to connect to the external MariaDB. |  | Optional: \{\} <br /> |
| `tls` _[ExternalTLS](#externaltls)_ | TLS defines the PKI to be used with the external MariaDB. |  | Optional: \{\} <br /> |
| `connection` _[ConnectionTemplate](#connectiontemplate)_ | Connection defines a template to configure a Connection for the external MariaDB. |  | Optional: \{\} <br /> |


#### ExternalTLS



ExternalTLS defines the TLS configuration for external MariaDB instances.



_Appears in:_
- [ExternalMariaDBSpec](#externalmariadbspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | Enabled indicates whether TLS is enabled, determining if certificates should be issued and mounted to the MariaDB instance.<br />It is enabled by default. |  | Optional: \{\} <br /> |
| `required` _boolean_ | Required specifies whether TLS must be enforced for all connections.<br />User TLS requirements take precedence over this.<br />It disabled by default. |  | Optional: \{\} <br /> |
| `serverCASecretRef` _[LocalObjectReference](#localobjectreference)_ | ServerCASecretRef is a reference to a Secret containing the server certificate authority keypair. It is used to establish trust and issue server certificates.<br />One of:<br />- Secret containing both the 'ca.crt' and 'ca.key' keys. This allows you to bring your own CA to Kubernetes to issue certificates.<br />- Secret containing only the 'ca.crt' in order to establish trust. In this case, either serverCertSecretRef or serverCertIssuerRef must be provided.<br />If not provided, a self-signed CA will be provisioned to issue the server certificate. |  | Optional: \{\} <br /> |
| `serverCertSecretRef` _[LocalObjectReference](#localobjectreference)_ | ServerCertSecretRef is a reference to a TLS Secret containing the server certificate.<br />It is mutually exclusive with serverCertIssuerRef. |  | Optional: \{\} <br /> |
| `serverCertIssuerRef` _[IssuerReference](#issuerreference)_ | ServerCertIssuerRef is a reference to a cert-manager issuer object used to issue the server certificate. cert-manager must be installed previously in the cluster.<br />It is mutually exclusive with serverCertSecretRef.<br />By default, the Secret field 'ca.crt' provisioned by cert-manager will be added to the trust chain. A custom trust bundle may be specified via serverCASecretRef. |  | Optional: \{\} <br /> |
| `clientCASecretRef` _[LocalObjectReference](#localobjectreference)_ | ClientCASecretRef is a reference to a Secret containing the client certificate authority keypair. It is used to establish trust and issue client certificates.<br />One of:<br />- Secret containing both the 'ca.crt' and 'ca.key' keys. This allows you to bring your own CA to Kubernetes to issue certificates.<br />- Secret containing only the 'ca.crt' in order to establish trust. In this case, either clientCertSecretRef or clientCertIssuerRef fields must be provided.<br />If not provided, a self-signed CA will be provisioned to issue the client certificate. |  | Optional: \{\} <br /> |
| `clientCertSecretRef` _[LocalObjectReference](#localobjectreference)_ | ClientCertSecretRef is a reference to a TLS Secret containing the client certificate.<br />It is mutually exclusive with clientCertIssuerRef. |  | Optional: \{\} <br /> |
| `clientCertIssuerRef` _[IssuerReference](#issuerreference)_ | ClientCertIssuerRef is a reference to a cert-manager issuer object used to issue the client certificate. cert-manager must be installed previously in the cluster.<br />It is mutually exclusive with clientCertSecretRef.<br />By default, the Secret field 'ca.crt' provisioned by cert-manager will be added to the trust chain. A custom trust bundle may be specified via clientCASecretRef. |  | Optional: \{\} <br /> |
| `galeraSSTEnabled` _boolean_ | GaleraSSTEnabled determines whether Galera SST connections should use TLS.<br />It disabled by default. |  | Optional: \{\} <br /> |
| `serverCertAdditionalNames` _string array_ | ServerCertAdditionalNames is a list of additional certificate common names |  | Optional: \{\} <br /> |
| `mutual` _boolean_ | Mutual specifies whether TLS must be mutual between server and client for external connections.<br />When set to false, the client certificate will not be sent during the TLS handshake.<br />It is enabled by default. |  | Optional: \{\} <br /> |


#### Galera



Galera allows you to enable multi-master HA via Galera in your MariaDB cluster.



_Appears in:_
- [MariaDBSpec](#mariadbspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `primary` _[PrimaryGalera](#primarygalera)_ | Primary is the Galera configuration for the primary node. |  | Optional: \{\} <br /> |
| `sst` _[SST](#sst)_ | SST is the Snapshot State Transfer used when new Pods join the cluster.<br />More info: https://galeracluster.com/library/documentation/sst.html. |  | Enum: [rsync mariabackup mysqldump] <br />Optional: \{\} <br /> |
| `availableWhenDonor` _boolean_ | AvailableWhenDonor indicates whether a donor node should be responding to queries. It defaults to false. |  | Optional: \{\} <br /> |
| `galeraLibPath` _string_ | GaleraLibPath is a path inside the MariaDB image to the wsrep provider plugin. It is defaulted if not provided.<br />More info: https://galeracluster.com/library/documentation/mysql-wsrep-options.html#wsrep-provider. |  | Optional: \{\} <br /> |
| `replicaThreads` _integer_ | ReplicaThreads is the number of replica threads used to apply Galera write sets in parallel.<br />More info: https://mariadb.com/kb/en/galera-cluster-system-variables/#wsrep_slave_threads. |  | Optional: \{\} <br /> |
| `providerOptions` _object (keys:string, values:string)_ | ProviderOptions is map of Galera configuration parameters.<br />More info: https://mariadb.com/kb/en/galera-cluster-system-variables/#wsrep_provider_options. |  | Optional: \{\} <br /> |
| `agent` _[Agent](#agent)_ | Agent is a sidecar agent that co-operates with mariadb-operator. |  | Optional: \{\} <br /> |
| `recovery` _[GaleraRecovery](#galerarecovery)_ | GaleraRecovery is the recovery process performed by the operator whenever the Galera cluster is not healthy.<br />More info: https://galeracluster.com/library/documentation/crash-recovery.html. |  | Optional: \{\} <br /> |
| `initContainer` _[InitContainer](#initcontainer)_ | InitContainer is an init container that runs in the MariaDB Pod and co-operates with mariadb-operator. |  | Optional: \{\} <br /> |
| `initJob` _[GaleraInitJob](#galerainitjob)_ | InitJob defines a Job that co-operates with mariadb-operator by performing initialization tasks. |  | Optional: \{\} <br /> |
| `config` _[GaleraConfig](#galeraconfig)_ | GaleraConfig defines storage options for the Galera configuration files. |  | Optional: \{\} <br /> |
| `gtidDomainId` _integer_ | GtidDomainID is the domain ID to be used in GTID mode, enabled when the multi-cluster topology is used.<br />For example: if you set this to `0`, the 'wsrep_gtid_domain_id' will be 0, while the replicas (if 3) will have 'gtid_domain_id' 1,2,3.<br />Make sure it has a different value on each the member of a multi-cluster topology.<br />See: https://mariadb.com/docs/galera-cluster/high-availability/using-mariadb-replication-with-mariadb-galera-cluster/configuring-mariadb-replication-between-two-mariadb-galera-clusters |  | Optional: \{\} <br /> |
| `serverId` _integer_ | ServerID is the server ID to be used in GTID mode, enabled when the multi-cluster topology is used.<br />Make sure it has a different value on each the member of a multi-cluster topology.<br />See: https://mariadb.com/docs/galera-cluster/high-availability/using-mariadb-replication-with-mariadb-galera-cluster/configuring-mariadb-replication-between-two-mariadb-galera-clusters |  | Optional: \{\} <br /> |
| `replPasswordSecretKeyRef` _[GeneratedSecretKeyRef](#generatedsecretkeyref)_ | ReplPasswordSecretKeyRef provides a reference to the Secret to use as password for the replication user.<br />This will be utilized as password of the replication user, when the multi-cluster topology is enabled.<br />By default, a random password will be generated. |  | Optional: \{\} <br /> |
| `enabled` _boolean_ | Enabled is a flag to enable Galera. |  | Optional: \{\} <br /> |


#### GaleraConfig



GaleraConfig defines storage options for the Galera configuration files.



_Appears in:_
- [Galera](#galera)
- [GaleraSpec](#galeraspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `reuseStorageVolume` _boolean_ | ReuseStorageVolume indicates that storage volume used by MariaDB should be reused to store the Galera configuration files.<br />It defaults to false, which implies that a dedicated volume for the Galera configuration files is provisioned. |  | Optional: \{\} <br /> |
| `volumeClaimTemplate` _[VolumeClaimTemplate](#volumeclaimtemplate)_ | VolumeClaimTemplate is a template for the PVC that will contain the Galera configuration files shared between the InitContainer, Agent and MariaDB. |  | Optional: \{\} <br /> |


#### GaleraInitJob



GaleraInitJob defines a Job used to be used to initialize the Galera cluster.



_Appears in:_
- [Galera](#galera)
- [GaleraSpec](#galeraspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `metadata` _[Metadata](#metadata)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `resources` _[ResourceRequirements](#resourcerequirements)_ | Resources describes the compute resource requirements. |  | Optional: \{\} <br /> |


#### GaleraRecovery



GaleraRecovery is the recovery process performed by the operator whenever the Galera cluster is not healthy.
More info: https://galeracluster.com/library/documentation/crash-recovery.html.



_Appears in:_
- [Galera](#galera)
- [GaleraSpec](#galeraspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | Enabled is a flag to enable GaleraRecovery. |  | Optional: \{\} <br /> |
| `minClusterSize` _[IntOrString](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#intorstring-intstr-util)_ | MinClusterSize is the minimum number of replicas to consider the cluster healthy. It can be either a number of replicas (1) or a percentage (50%).<br />If Galera consistently reports less replicas than this value for the given 'ClusterHealthyTimeout' interval, a cluster recovery is initiated.<br />It defaults to '1' replica, and it is highly recommended to keep this value at '1' in most cases.<br />If set to more than one replica, the cluster recovery process may restart the healthy replicas as well. |  | Optional: \{\} <br /> |
| `clusterMonitorInterval` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#duration-v1-meta)_ | ClusterMonitorInterval represents the interval used to monitor the Galera cluster health. |  | Optional: \{\} <br /> |
| `clusterHealthyTimeout` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#duration-v1-meta)_ | ClusterHealthyTimeout represents the duration at which a Galera cluster, that consistently failed health checks,<br />is considered unhealthy, and consequently the Galera recovery process will be initiated by the operator. |  | Optional: \{\} <br /> |
| `clusterBootstrapTimeout` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#duration-v1-meta)_ | ClusterBootstrapTimeout is the time limit for bootstrapping a cluster.<br />Once this timeout is reached, the Galera recovery state is reset and a new cluster bootstrap will be attempted. |  | Optional: \{\} <br /> |
| `clusterUpscaleTimeout` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#duration-v1-meta)_ | ClusterUpscaleTimeout represents the maximum duration for upscaling the cluster's StatefulSet during the recovery process. |  | Optional: \{\} <br /> |
| `clusterDownscaleTimeout` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#duration-v1-meta)_ | ClusterDownscaleTimeout represents the maximum duration for downscaling the cluster's StatefulSet during the recovery process. |  | Optional: \{\} <br /> |
| `podRecoveryTimeout` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#duration-v1-meta)_ | PodRecoveryTimeout is the time limit for recevorying the sequence of a Pod during the cluster recovery. |  | Optional: \{\} <br /> |
| `podSyncTimeout` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#duration-v1-meta)_ | PodSyncTimeout is the time limit for a Pod to join the cluster after having performed a cluster bootstrap during the cluster recovery. |  | Optional: \{\} <br /> |
| `forceClusterBootstrapInPod` _string_ | ForceClusterBootstrapInPod allows you to manually initiate the bootstrap process in a specific Pod.<br />IMPORTANT: Use this option only in exceptional circumstances. Not selecting the Pod with the highest sequence number may result in data loss.<br />IMPORTANT: Ensure you unset this field after completing the bootstrap to allow the operator to choose the appropriate Pod to bootstrap from in an event of cluster recovery. |  | Optional: \{\} <br /> |
| `job` _[GaleraRecoveryJob](#galerarecoveryjob)_ | Job defines a Job that co-operates with mariadb-operator by performing the Galera cluster recovery . |  | Optional: \{\} <br /> |


#### GaleraRecoveryJob



GaleraRecoveryJob defines a Job used to be used to recover the Galera cluster.



_Appears in:_
- [GaleraRecovery](#galerarecovery)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `metadata` _[Metadata](#metadata)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `resources` _[ResourceRequirements](#resourcerequirements)_ | Resources describes the compute resource requirements. |  | Optional: \{\} <br /> |
| `podAffinity` _boolean_ | PodAffinity indicates whether the recovery Jobs should run in the same Node as the MariaDB Pods. It defaults to true. |  | Optional: \{\} <br /> |


#### GaleraSpec



GaleraSpec is the Galera desired state specification.



_Appears in:_
- [Galera](#galera)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `primary` _[PrimaryGalera](#primarygalera)_ | Primary is the Galera configuration for the primary node. |  | Optional: \{\} <br /> |
| `sst` _[SST](#sst)_ | SST is the Snapshot State Transfer used when new Pods join the cluster.<br />More info: https://galeracluster.com/library/documentation/sst.html. |  | Enum: [rsync mariabackup mysqldump] <br />Optional: \{\} <br /> |
| `availableWhenDonor` _boolean_ | AvailableWhenDonor indicates whether a donor node should be responding to queries. It defaults to false. |  | Optional: \{\} <br /> |
| `galeraLibPath` _string_ | GaleraLibPath is a path inside the MariaDB image to the wsrep provider plugin. It is defaulted if not provided.<br />More info: https://galeracluster.com/library/documentation/mysql-wsrep-options.html#wsrep-provider. |  | Optional: \{\} <br /> |
| `replicaThreads` _integer_ | ReplicaThreads is the number of replica threads used to apply Galera write sets in parallel.<br />More info: https://mariadb.com/kb/en/galera-cluster-system-variables/#wsrep_slave_threads. |  | Optional: \{\} <br /> |
| `providerOptions` _object (keys:string, values:string)_ | ProviderOptions is map of Galera configuration parameters.<br />More info: https://mariadb.com/kb/en/galera-cluster-system-variables/#wsrep_provider_options. |  | Optional: \{\} <br /> |
| `agent` _[Agent](#agent)_ | Agent is a sidecar agent that co-operates with mariadb-operator. |  | Optional: \{\} <br /> |
| `recovery` _[GaleraRecovery](#galerarecovery)_ | GaleraRecovery is the recovery process performed by the operator whenever the Galera cluster is not healthy.<br />More info: https://galeracluster.com/library/documentation/crash-recovery.html. |  | Optional: \{\} <br /> |
| `initContainer` _[InitContainer](#initcontainer)_ | InitContainer is an init container that runs in the MariaDB Pod and co-operates with mariadb-operator. |  | Optional: \{\} <br /> |
| `initJob` _[GaleraInitJob](#galerainitjob)_ | InitJob defines a Job that co-operates with mariadb-operator by performing initialization tasks. |  | Optional: \{\} <br /> |
| `config` _[GaleraConfig](#galeraconfig)_ | GaleraConfig defines storage options for the Galera configuration files. |  | Optional: \{\} <br /> |
| `gtidDomainId` _integer_ | GtidDomainID is the domain ID to be used in GTID mode, enabled when the multi-cluster topology is used.<br />For example: if you set this to `0`, the 'wsrep_gtid_domain_id' will be 0, while the replicas (if 3) will have 'gtid_domain_id' 1,2,3.<br />Make sure it has a different value on each the member of a multi-cluster topology.<br />See: https://mariadb.com/docs/galera-cluster/high-availability/using-mariadb-replication-with-mariadb-galera-cluster/configuring-mariadb-replication-between-two-mariadb-galera-clusters |  | Optional: \{\} <br /> |
| `serverId` _integer_ | ServerID is the server ID to be used in GTID mode, enabled when the multi-cluster topology is used.<br />Make sure it has a different value on each the member of a multi-cluster topology.<br />See: https://mariadb.com/docs/galera-cluster/high-availability/using-mariadb-replication-with-mariadb-galera-cluster/configuring-mariadb-replication-between-two-mariadb-galera-clusters |  | Optional: \{\} <br /> |
| `replPasswordSecretKeyRef` _[GeneratedSecretKeyRef](#generatedsecretkeyref)_ | ReplPasswordSecretKeyRef provides a reference to the Secret to use as password for the replication user.<br />This will be utilized as password of the replication user, when the multi-cluster topology is enabled.<br />By default, a random password will be generated. |  | Optional: \{\} <br /> |


#### GeneratedSecretKeyRef



GeneratedSecretKeyRef defines a reference to a Secret that can be automatically generated by mariadb-operator if needed.



_Appears in:_
- [BasicAuth](#basicauth)
- [Galera](#galera)
- [GaleraSpec](#galeraspec)
- [MariaDBSpec](#mariadbspec)
- [MariadbMetrics](#mariadbmetrics)
- [MaxScaleAuth](#maxscaleauth)
- [ReplicaReplication](#replicareplication)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ |  |  | Optional: \{\} <br /> |
| `key` _string_ |  |  |  |
| `generate` _boolean_ | Generate indicates whether the Secret should be generated if the Secret referenced is not present. | false | Optional: \{\} <br /> |


#### Grant



Grant is the Schema for the grants API. It is used to define grants as if you were running a 'GRANT' statement.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `k8s.mariadb.com/v1alpha1` | | |
| `kind` _string_ | `Grant` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[GrantSpec](#grantspec)_ |  |  |  |


#### GrantSpec



GrantSpec defines the desired state of Grant



_Appears in:_
- [Grant](#grant)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `requeueInterval` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#duration-v1-meta)_ | RequeueInterval is used to perform requeue reconciliations. |  | Optional: \{\} <br /> |
| `retryInterval` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#duration-v1-meta)_ | RetryInterval is the interval used to perform retries. |  | Optional: \{\} <br /> |
| `cleanupPolicy` _[CleanupPolicy](#cleanuppolicy)_ | CleanupPolicy defines the behavior for cleaning up a SQL resource. |  | Enum: [Skip Delete] <br />Optional: \{\} <br /> |
| `mariaDbRef` _[MariaDBRef](#mariadbref)_ | MariaDBRef is a reference to a MariaDB object. |  | Required: \{\} <br /> |
| `privileges` _string array_ | Privileges to use in the Grant. |  | MinItems: 1 <br />Required: \{\} <br /> |
| `database` _string_ | Database to use in the Grant. | * | Optional: \{\} <br /> |
| `table` _string_ | Table to use in the Grant. | * | Optional: \{\} <br /> |
| `username` _string_ | Username to use in the Grant. |  | Required: \{\} <br /> |
| `host` _string_ | Host to use in the Grant. It can be localhost, an IP or '%'. |  | Optional: \{\} <br /> |
| `grantOption` _boolean_ | GrantOption to use in the Grant. | false | Optional: \{\} <br /> |


#### Gtid

_Underlying type:_ _string_

Gtid indicates which Global Transaction ID (GTID) position mode should be used when connecting a replica to the master.
See: https://mariadb.com/kb/en/gtid/#using-current_pos-vs-slave_pos.



_Appears in:_
- [ReplicaReplication](#replicareplication)

| Field | Description |
| --- | --- |
| `CurrentPos` | GtidCurrentPos indicates the union of gtid_binlog_pos and gtid_slave_pos will be used when replicating from master.<br /> |
| `SlavePos` | GtidSlavePos indicates that gtid_slave_pos will be used when replicating from master.<br /> |


#### HTTPGetAction



Refer to the Kubernetes docs: https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#httpgetaction-v1-core.



_Appears in:_
- [LifecycleHandler](#lifecyclehandler)
- [Probe](#probe)
- [ProbeHandler](#probehandler)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `path` _string_ |  |  | Optional: \{\} <br /> |
| `port` _[IntOrString](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#intorstring-intstr-util)_ |  |  |  |
| `host` _string_ |  |  | Optional: \{\} <br /> |
| `scheme` _[URIScheme](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#urischeme-v1-core)_ |  |  | Optional: \{\} <br /> |


#### HealthCheck



HealthCheck defines intervals for performing health checks.



_Appears in:_
- [ConnectionSpec](#connectionspec)
- [ConnectionTemplate](#connectiontemplate)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `interval` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#duration-v1-meta)_ | Interval used to perform health checks. |  | Optional: \{\} <br /> |
| `retryInterval` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#duration-v1-meta)_ | RetryInterval is the interval used to perform health check retries. |  | Optional: \{\} <br /> |


#### HostPathVolumeSource



Refer to the Kubernetes docs: https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#hostpathvolumesource-v1-core



_Appears in:_
- [MariaDBVolume](#mariadbvolume)
- [MariaDBVolumeSource](#mariadbvolumesource)
- [StorageVolumeSource](#storagevolumesource)
- [Volume](#volume)
- [VolumeSource](#volumesource)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `path` _string_ |  |  |  |
| `type` _string_ |  |  | Optional: \{\} <br /> |


#### InitContainer



InitContainer is an init container that runs in the MariaDB Pod and co-operates with mariadb-operator.



_Appears in:_
- [Galera](#galera)
- [GaleraSpec](#galeraspec)
- [Replication](#replication)
- [ReplicationSpec](#replicationspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `command` _string array_ | Command to be used in the Container. |  | Optional: \{\} <br /> |
| `args` _string array_ | Args to be used in the Container. |  | Optional: \{\} <br /> |
| `env` _[EnvVar](#envvar) array_ | Env represents the environment variables to be injected in a container. |  | Optional: \{\} <br /> |
| `envFrom` _[EnvFromSource](#envfromsource) array_ | EnvFrom represents the references (via ConfigMap and Secrets) to environment variables to be injected in the container. |  | Optional: \{\} <br /> |
| `volumeMounts` _[VolumeMount](#volumemount) array_ | VolumeMounts to be used in the Container. |  | Optional: \{\} <br /> |
| `livenessProbe` _[Probe](#probe)_ | LivenessProbe to be used in the Container. |  | Optional: \{\} <br /> |
| `readinessProbe` _[Probe](#probe)_ | ReadinessProbe to be used in the Container. |  | Optional: \{\} <br /> |
| `startupProbe` _[Probe](#probe)_ | StartupProbe to be used in the Container. |  | Optional: \{\} <br /> |
| `resources` _[ResourceRequirements](#resourcerequirements)_ | Resources describes the compute resource requirements. |  | Optional: \{\} <br /> |
| `securityContext` _[SecurityContext](#securitycontext)_ | SecurityContext holds security configuration that will be applied to a container. |  | Optional: \{\} <br /> |
| `lifecycle` _[Lifecycle](#lifecycle)_ | Lifecycle are actions that the management system should take in response to container lifecycle events. |  | Optional: \{\} <br /> |
| `image` _string_ | Image name to be used by the MariaDB instances. The supported format is `<image>:<tag>`. |  | Required: \{\} <br /> |
| `imagePullPolicy` _[PullPolicy](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#pullpolicy-v1-core)_ | ImagePullPolicy is the image pull policy. One of `Always`, `Never` or `IfNotPresent`. If not defined, it defaults to `IfNotPresent`. |  | Enum: [Always Never IfNotPresent] <br />Optional: \{\} <br /> |


#### Job



Job defines a Job used to be used with MariaDB.



_Appears in:_
- [BootstrapFrom](#bootstrapfrom)
- [ReplicaBootstrapFrom](#replicabootstrapfrom)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `metadata` _[Metadata](#metadata)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `affinity` _[AffinityConfig](#affinityconfig)_ | Affinity to be used in the Pod. |  | Optional: \{\} <br /> |
| `nodeSelector` _object (keys:string, values:string)_ | NodeSelector to be used in the Pod. |  | Optional: \{\} <br /> |
| `tolerations` _[Toleration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#toleration-v1-core) array_ | Tolerations to be used in the Pod. |  | Optional: \{\} <br /> |
| `resources` _[ResourceRequirements](#resourcerequirements)_ | Resources describes the compute resource requirements. |  | Optional: \{\} <br /> |
| `args` _string array_ | Args to be used in the Container. |  | Optional: \{\} <br /> |


#### JobContainerTemplate



JobContainerTemplate defines a template to configure Container objects that run in a Job.



_Appears in:_
- [BackupSpec](#backupspec)
- [PhysicalBackupSpec](#physicalbackupspec)
- [RestoreSpec](#restorespec)
- [SqlJobSpec](#sqljobspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `args` _string array_ | Args to be used in the Container. |  | Optional: \{\} <br /> |
| `resources` _[ResourceRequirements](#resourcerequirements)_ | Resources describes the compute resource requirements. |  | Optional: \{\} <br /> |
| `securityContext` _[SecurityContext](#securitycontext)_ | SecurityContext holds security configuration that will be applied to a container. |  | Optional: \{\} <br /> |


#### JobPodTemplate



JobPodTemplate defines a template to configure Container objects that run in a Job.



_Appears in:_
- [BackupSpec](#backupspec)
- [RestoreSpec](#restorespec)
- [SqlJobSpec](#sqljobspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `podMetadata` _[Metadata](#metadata)_ | PodMetadata defines extra metadata for the Pod. |  | Optional: \{\} <br /> |
| `imagePullSecrets` _[LocalObjectReference](#localobjectreference) array_ | ImagePullSecrets is the list of pull Secrets to be used to pull the image. |  | Optional: \{\} <br /> |
| `podSecurityContext` _[PodSecurityContext](#podsecuritycontext)_ | SecurityContext holds pod-level security attributes and common container settings. |  | Optional: \{\} <br /> |
| `serviceAccountName` _string_ | ServiceAccountName is the name of the ServiceAccount to be used by the Pods. |  | Optional: \{\} <br /> |
| `affinity` _[AffinityConfig](#affinityconfig)_ | Affinity to be used in the Pod. |  | Optional: \{\} <br /> |
| `nodeSelector` _object (keys:string, values:string)_ | NodeSelector to be used in the Pod. |  | Optional: \{\} <br /> |
| `tolerations` _[Toleration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#toleration-v1-core) array_ | Tolerations to be used in the Pod. |  | Optional: \{\} <br /> |
| `priorityClassName` _string_ | PriorityClassName to be used in the Pod. |  | Optional: \{\} <br /> |


#### KubernetesAuth



KubernetesAuth refers to the Kubernetes authentication mechanism utilized for establishing a connection from the operator to the agent.
The agent validates the legitimacy of the service account token provided as an Authorization header by creating a TokenReview resource.



_Appears in:_
- [Agent](#agent)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | Enabled is a flag to enable KubernetesAuth |  | Optional: \{\} <br /> |
| `authDelegatorRoleName` _string_ | AuthDelegatorRoleName is the name of the ClusterRoleBinding that is associated with the "system:auth-delegator" ClusterRole.<br />It is necessary for creating TokenReview objects in order for the agent to validate the service account token. |  | Optional: \{\} <br /> |


#### LabelSelector



Refer to the Kubernetes docs: https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#labelselector-v1-meta



_Appears in:_
- [PodAffinityTerm](#podaffinityterm)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `matchLabels` _object (keys:string, values:string)_ |  |  | Optional: \{\} <br /> |
| `matchExpressions` _[LabelSelectorRequirement](#labelselectorrequirement) array_ |  |  | Optional: \{\} <br /> |


#### LabelSelectorRequirement



Refer to the Kubernetes docs: https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#labelselectorrequirement-v1-meta



_Appears in:_
- [LabelSelector](#labelselector)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `key` _string_ |  |  |  |
| `operator` _[LabelSelectorOperator](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#labelselectoroperator-v1-meta)_ |  |  |  |
| `values` _string array_ |  |  | Optional: \{\} <br /> |


#### Lifecycle



Refer to the Kubernetes docs: https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#lifecycle-v1-core.



_Appears in:_
- [Agent](#agent)
- [ContainerTemplate](#containertemplate)
- [InitContainer](#initcontainer)
- [MariaDBSpec](#mariadbspec)
- [MaxScaleSpec](#maxscalespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `postStart` _[LifecycleHandler](#lifecyclehandler)_ |  |  | Optional: \{\} <br /> |
| `preStop` _[LifecycleHandler](#lifecyclehandler)_ |  |  | Optional: \{\} <br /> |


#### LifecycleHandler



Refer to the Kubernetes docs: https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#lifecyclehandler-v1-core.



_Appears in:_
- [Lifecycle](#lifecycle)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `exec` _[ExecAction](#execaction)_ |  |  | Optional: \{\} <br /> |
| `httpGet` _[HTTPGetAction](#httpgetaction)_ |  |  | Optional: \{\} <br /> |
| `sleep` _[SleepAction](#sleepaction)_ |  |  | Optional: \{\} <br /> |


#### LocalObjectReference



Refer to the Kubernetes docs: https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#localobjectreference-v1-core.



_Appears in:_
- [BackupSpec](#backupspec)
- [BootstrapFrom](#bootstrapfrom)
- [CSIVolumeSource](#csivolumesource)
- [ConfigMapKeySelector](#configmapkeyselector)
- [ConfigMapVolumeSource](#configmapvolumesource)
- [ConnectionSpec](#connectionspec)
- [EnvFromSource](#envfromsource)
- [Exporter](#exporter)
- [ExternalMariaDBSpec](#externalmariadbspec)
- [ExternalTLS](#externaltls)
- [GeneratedSecretKeyRef](#generatedsecretkeyref)
- [JobPodTemplate](#jobpodtemplate)
- [MariaDBPodTemplate](#mariadbpodtemplate)
- [MariaDBSpec](#mariadbspec)
- [MaxScalePodTemplate](#maxscalepodtemplate)
- [MaxScaleSpec](#maxscalespec)
- [MaxScaleTLS](#maxscaletls)
- [PhysicalBackupPodTemplate](#physicalbackuppodtemplate)
- [PhysicalBackupSpec](#physicalbackupspec)
- [PointInTimeRecoverySpec](#pointintimerecoveryspec)
- [ReplicaBootstrapFrom](#replicabootstrapfrom)
- [RestoreSource](#restoresource)
- [RestoreSpec](#restorespec)
- [SecretKeySelector](#secretkeyselector)
- [SqlJobSpec](#sqljobspec)
- [TLS](#tls)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ |  |  | Optional: \{\} <br /> |


#### MariaDB



MariaDB is the Schema for the mariadbs API. It is used to define MariaDB clusters.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `k8s.mariadb.com/v1alpha1` | | |
| `kind` _string_ | `MariaDB` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[MariaDBSpec](#mariadbspec)_ |  |  |  |


#### MariaDBMaintenance



MariaDBMaintenance defines different capabilities of the operator to allow for maintenance to be performed on MariaDB.



_Appears in:_
- [MariaDBSpec](#mariadbspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `cordon` _boolean_ | Cordon blocks connections to the resource. |  | Optional: \{\} <br /> |
| `enabled` _boolean_ | Enabled turns on maintenance mode |  | Optional: \{\} <br /> |
| `drainConnections` _boolean_ | DrainConnections determines whether all connections in MariaDB should be drained after `drainGracePeriodSeconds`. |  | Optional: \{\} <br /> |
| `drainGracePeriodSeconds` _integer_ | DrainGracePeriodSeconds defines the grace period in seconds before a connection in MariaDB is drained. | 30 | Optional: \{\} <br /> |
| `readOnly` _boolean_ | ReadOnly will allow only read statements to be performed on the resource. |  | Optional: \{\} <br /> |


#### MariaDBPodTemplate



MariaDBPodTemplate defines a template for MariaDB Pods. Refer to the Kubernetes dos: https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#pod-v1-core.



_Appears in:_
- [MariaDBSpec](#mariadbspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `podMetadata` _[Metadata](#metadata)_ | PodMetadata defines extra metadata for the Pod. |  | Optional: \{\} <br /> |
| `imagePullSecrets` _[LocalObjectReference](#localobjectreference) array_ | ImagePullSecrets is the list of pull Secrets to be used to pull the image. |  | Optional: \{\} <br /> |
| `initContainers` _[Container](#container) array_ | InitContainers to be used in the Pod. |  | Optional: \{\} <br /> |
| `sidecarContainers` _[Container](#container) array_ | SidecarContainers to be used in the Pod. |  | Optional: \{\} <br /> |
| `podSecurityContext` _[PodSecurityContext](#podsecuritycontext)_ | SecurityContext holds pod-level security attributes and common container settings. |  | Optional: \{\} <br /> |
| `serviceAccountName` _string_ | ServiceAccountName is the name of the ServiceAccount to be used by the Pods. |  | Optional: \{\} <br /> |
| `affinity` _[AffinityConfig](#affinityconfig)_ | Affinity to be used in the Pod. |  | Optional: \{\} <br /> |
| `nodeSelector` _object (keys:string, values:string)_ | NodeSelector to be used in the Pod. |  | Optional: \{\} <br /> |
| `tolerations` _[Toleration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#toleration-v1-core) array_ | Tolerations to be used in the Pod. |  | Optional: \{\} <br /> |
| `volumes` _[MariaDBVolume](#mariadbvolume) array_ | Volumes to be used in the Pod. |  | Optional: \{\} <br /> |
| `priorityClassName` _string_ | PriorityClassName to be used in the Pod. |  | Optional: \{\} <br /> |
| `topologySpreadConstraints` _[TopologySpreadConstraint](#topologyspreadconstraint) array_ | TopologySpreadConstraints to be used in the Pod. |  | Optional: \{\} <br /> |
| `enableServiceLinks` _boolean_ | EnableServiceLinks to be used in the Pod. |  | Optional: \{\} <br /> |
| `terminationGracePeriodSeconds` _integer_ | TerminationGracePeriodSeconds to be used in the Pod. |  | Optional: \{\} <br /> |


#### MariaDBRef



MariaDBRef is a reference to a MariaDB object.



_Appears in:_
- [BackupSpec](#backupspec)
- [ConnectionSpec](#connectionspec)
- [DatabaseSpec](#databasespec)
- [GrantSpec](#grantspec)
- [MaxScaleSpec](#maxscalespec)
- [PhysicalBackupSpec](#physicalbackupspec)
- [RestoreSpec](#restorespec)
- [SqlJobSpec](#sqljobspec)
- [UserSpec](#userspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ |  |  | Optional: \{\} <br /> |
| `namespace` _string_ |  |  | Optional: \{\} <br /> |
| `kind` _string_ | Kind of the referent. |  |  |
| `waitForIt` _boolean_ | WaitForIt indicates whether the controller using this reference should wait for MariaDB to be ready. | true | Optional: \{\} <br /> |


#### MariaDBSpec



MariaDBSpec defines the desired state of MariaDB



_Appears in:_
- [MariaDB](#mariadb)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `command` _string array_ | Command to be used in the Container. |  | Optional: \{\} <br /> |
| `args` _string array_ | Args to be used in the Container. |  | Optional: \{\} <br /> |
| `env` _[EnvVar](#envvar) array_ | Env represents the environment variables to be injected in a container. |  | Optional: \{\} <br /> |
| `envFrom` _[EnvFromSource](#envfromsource) array_ | EnvFrom represents the references (via ConfigMap and Secrets) to environment variables to be injected in the container. |  | Optional: \{\} <br /> |
| `volumeMounts` _[VolumeMount](#volumemount) array_ | VolumeMounts to be used in the Container. |  | Optional: \{\} <br /> |
| `livenessProbe` _[Probe](#probe)_ | LivenessProbe to be used in the Container. |  | Optional: \{\} <br /> |
| `readinessProbe` _[Probe](#probe)_ | ReadinessProbe to be used in the Container. |  | Optional: \{\} <br /> |
| `startupProbe` _[Probe](#probe)_ | StartupProbe to be used in the Container. |  | Optional: \{\} <br /> |
| `resources` _[ResourceRequirements](#resourcerequirements)_ | Resources describes the compute resource requirements. |  | Optional: \{\} <br /> |
| `securityContext` _[SecurityContext](#securitycontext)_ | SecurityContext holds security configuration that will be applied to a container. |  | Optional: \{\} <br /> |
| `lifecycle` _[Lifecycle](#lifecycle)_ | Lifecycle are actions that the management system should take in response to container lifecycle events. |  | Optional: \{\} <br /> |
| `podMetadata` _[Metadata](#metadata)_ | PodMetadata defines extra metadata for the Pod. |  | Optional: \{\} <br /> |
| `imagePullSecrets` _[LocalObjectReference](#localobjectreference) array_ | ImagePullSecrets is the list of pull Secrets to be used to pull the image. |  | Optional: \{\} <br /> |
| `initContainers` _[Container](#container) array_ | InitContainers to be used in the Pod. |  | Optional: \{\} <br /> |
| `sidecarContainers` _[Container](#container) array_ | SidecarContainers to be used in the Pod. |  | Optional: \{\} <br /> |
| `podSecurityContext` _[PodSecurityContext](#podsecuritycontext)_ | SecurityContext holds pod-level security attributes and common container settings. |  | Optional: \{\} <br /> |
| `serviceAccountName` _string_ | ServiceAccountName is the name of the ServiceAccount to be used by the Pods. |  | Optional: \{\} <br /> |
| `affinity` _[AffinityConfig](#affinityconfig)_ | Affinity to be used in the Pod. |  | Optional: \{\} <br /> |
| `nodeSelector` _object (keys:string, values:string)_ | NodeSelector to be used in the Pod. |  | Optional: \{\} <br /> |
| `tolerations` _[Toleration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#toleration-v1-core) array_ | Tolerations to be used in the Pod. |  | Optional: \{\} <br /> |
| `volumes` _[MariaDBVolume](#mariadbvolume) array_ | Volumes to be used in the Pod. |  | Optional: \{\} <br /> |
| `priorityClassName` _string_ | PriorityClassName to be used in the Pod. |  | Optional: \{\} <br /> |
| `topologySpreadConstraints` _[TopologySpreadConstraint](#topologyspreadconstraint) array_ | TopologySpreadConstraints to be used in the Pod. |  | Optional: \{\} <br /> |
| `enableServiceLinks` _boolean_ | EnableServiceLinks to be used in the Pod. |  | Optional: \{\} <br /> |
| `terminationGracePeriodSeconds` _integer_ | TerminationGracePeriodSeconds to be used in the Pod. |  | Optional: \{\} <br /> |
| `suspend` _boolean_ | Suspend indicates whether the current resource should be suspended or not.<br />This can be useful for maintenance, as disabling the reconciliation prevents the operator from interfering with user operations during maintenance activities. | false | Optional: \{\} <br /> |
| `image` _string_ | Image name to be used by the MariaDB instances. The supported format is `<image>:<tag>`.<br />Only MariaDB official images are supported. |  | Optional: \{\} <br /> |
| `imagePullPolicy` _[PullPolicy](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#pullpolicy-v1-core)_ | ImagePullPolicy is the image pull policy. One of `Always`, `Never` or `IfNotPresent`. If not defined, it defaults to `IfNotPresent`. |  | Enum: [Always Never IfNotPresent] <br />Optional: \{\} <br /> |
| `inheritMetadata` _[Metadata](#metadata)_ | InheritMetadata defines the metadata to be inherited by children resources. |  | Optional: \{\} <br /> |
| `rootPasswordSecretKeyRef` _[GeneratedSecretKeyRef](#generatedsecretkeyref)_ | RootPasswordSecretKeyRef is a reference to a Secret key containing the root password. |  | Optional: \{\} <br /> |
| `rootEmptyPassword` _boolean_ | RootEmptyPassword indicates if the root password should be empty. Don't use this feature in production, it is only intended for development and test environments. |  | Optional: \{\} <br /> |
| `database` _string_ | Database is the name of the initial Database. |  | Optional: \{\} <br /> |
| `username` _string_ | Username is the initial username to be created by the operator once MariaDB is ready.<br />The initial User will have ALL PRIVILEGES in the initial Database. |  | Optional: \{\} <br /> |
| `passwordSecretKeyRef` _[GeneratedSecretKeyRef](#generatedsecretkeyref)_ | PasswordSecretKeyRef is a reference to a Secret that contains the password to be used by the initial User.<br />If the referred Secret is labeled with "k8s.mariadb.com/watch", updates may be performed to the Secret in order to update the password. |  | Optional: \{\} <br /> |
| `passwordHashSecretKeyRef` _[SecretKeySelector](#secretkeyselector)_ | PasswordHashSecretKeyRef is a reference to the password hash to be used by the initial User.<br />If the referred Secret is labeled with "k8s.mariadb.com/watch", updates may be performed to the Secret in order to update the password hash. |  | Optional: \{\} <br /> |
| `passwordPlugin` _[PasswordPlugin](#passwordplugin)_ | PasswordPlugin is a reference to the password plugin and arguments to be used by the initial User. |  | Optional: \{\} <br /> |
| `cleanupPolicy` _[CleanupPolicy](#cleanuppolicy)_ | CleanupPolicy defines the behavior for cleaning up the initial User, Database, and Grant created by the operator. |  | Enum: [Skip Delete] <br />Optional: \{\} <br /> |
| `myCnf` _string_ | MyCnf allows to specify the my.cnf file mounted by Mariadb.<br />Updating this field will trigger an update to the Mariadb resource. |  | Optional: \{\} <br /> |
| `myCnfConfigMapKeyRef` _[ConfigMapKeySelector](#configmapkeyselector)_ | MyCnfConfigMapKeyRef is a reference to the my.cnf config file provided via a ConfigMap.<br />If not provided, it will be defaulted with a reference to a ConfigMap containing the MyCnf field.<br />If the referred ConfigMap is labeled with "k8s.mariadb.com/watch", an update to the Mariadb resource will be triggered when the ConfigMap is updated. |  | Optional: \{\} <br /> |
| `timeZone` _string_ | TimeZone sets the default timezone. If not provided, it defaults to SYSTEM and the timezone data is not loaded. |  | Optional: \{\} <br /> |
| `bootstrapFrom` _[BootstrapFrom](#bootstrapfrom)_ | BootstrapFrom defines a source to bootstrap from. |  | Optional: \{\} <br /> |
| `storage` _[Storage](#storage)_ | Storage defines the storage options to be used for provisioning the PVCs mounted by MariaDB. |  | Optional: \{\} <br /> |
| `metrics` _[MariadbMetrics](#mariadbmetrics)_ | Metrics configures metrics and how to scrape them. |  | Optional: \{\} <br /> |
| `tls` _[TLS](#tls)_ | TLS defines the PKI to be used with MariaDB. |  | Optional: \{\} <br /> |
| `replication` _[Replication](#replication)_ | Replication configures high availability via replication. This feature is still in alpha, use Galera if you are looking for a more production-ready HA. |  | Optional: \{\} <br /> |
| `galera` _[Galera](#galera)_ | Replication configures high availability via Galera. |  | Optional: \{\} <br /> |
| `agent` _[Agent](#agent)_ | Agent configures the data-plane sidecar agent in the standalone topology. It defaults automatically when neither Galera nor replication are enabled.<br />In the Galera and replication topologies, the agent is configured via 'galera.agent' and 'replication.agent' respectively. |  | Optional: \{\} <br /> |
| `multiCluster` _[MultiCluster](#multicluster)_ | MultiCluster configures the multi-cluster topology. |  | Optional: \{\} <br /> |
| `maxScaleRef` _[ObjectReference](#objectreference)_ | MaxScaleRef is a reference to a MaxScale resource to be used with the current MariaDB.<br />Providing this reference implies delegating high availability tasks such as primary failover to MaxScale. |  | Optional: \{\} <br /> |
| `pointInTimeRecoveryRef` _[LocalObjectReference](#localobjectreference)_ | PointInTimeRecoveryRef is a reference to a PointInTimeRecovery resource to be used with the current MariaDB.<br />Providing this reference implies configuring binary logs in the MariaDB instance and binary log archival in the sidecar agent. |  | Optional: \{\} <br /> |
| `replicas` _integer_ | Replicas indicates the number of desired instances. | 1 |  |
| `replicasAllowEvenNumber` _boolean_ | disables the validation check for an odd number of replicas. | false |  |
| `port` _integer_ | Port where the instances will be listening for connections. | 3306 | Optional: \{\} <br /> |
| `servicePorts` _[ServicePort](#serviceport) array_ | ServicePorts is the list of additional named ports to be added to the Services created by the operator. |  | Optional: \{\} <br /> |
| `podDisruptionBudget` _[PodDisruptionBudget](#poddisruptionbudget)_ | PodDisruptionBudget defines the budget for replica availability. |  | Optional: \{\} <br /> |
| `updateStrategy` _[UpdateStrategy](#updatestrategy)_ | UpdateStrategy defines how a MariaDB resource is updated. |  | Optional: \{\} <br /> |
| `service` _[ServiceTemplate](#servicetemplate)_ | Service defines a template to configure the general Service object.<br />The network traffic of this Service will be routed to all Pods. |  | Optional: \{\} <br /> |
| `connection` _[ConnectionTemplate](#connectiontemplate)_ | Connection defines a template to configure the general Connection object.<br />This Connection provides the initial User access to the initial Database.<br />It will make use of the Service to route network traffic to all Pods. |  | Optional: \{\} <br /> |
| `primaryService` _[ServiceTemplate](#servicetemplate)_ | PrimaryService defines a template to configure the primary Service object.<br />The network traffic of this Service will be routed to the primary Pod. |  | Optional: \{\} <br /> |
| `primaryConnection` _[ConnectionTemplate](#connectiontemplate)_ | PrimaryConnection defines a template to configure the primary Connection object.<br />This Connection provides the initial User access to the initial Database.<br />It will make use of the PrimaryService to route network traffic to the primary Pod. |  | Optional: \{\} <br /> |
| `secondaryService` _[ServiceTemplate](#servicetemplate)_ | SecondaryService defines a template to configure the secondary Service object.<br />The network traffic of this Service will be routed to the secondary Pods. |  | Optional: \{\} <br /> |
| `secondaryConnection` _[ConnectionTemplate](#connectiontemplate)_ | SecondaryConnection defines a template to configure the secondary Connection object.<br />This Connection provides the initial User access to the initial Database.<br />It will make use of the SecondaryService to route network traffic to the secondary Pods. |  | Optional: \{\} <br /> |
| `maintenance` _[MariaDBMaintenance](#mariadbmaintenance)_ | Maintenance defines different capabilities of the operator to allow for maintenance to be performed on the DB.<br />Not to be confused with `suspend`, maintenance does not interfere with the normal reconciliation of the operator. |  | Optional: \{\} <br /> |


#### MariaDBVolume



Refer to the Kubernetes docs: https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#volume-v1-core.



_Appears in:_
- [MariaDBPodTemplate](#mariadbpodtemplate)
- [MariaDBSpec](#mariadbspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `emptyDir` _[EmptyDirVolumeSource](#emptydirvolumesource)_ |  |  | Optional: \{\} <br /> |
| `nfs` _[NFSVolumeSource](#nfsvolumesource)_ |  |  | Optional: \{\} <br /> |
| `csi` _[CSIVolumeSource](#csivolumesource)_ |  |  | Optional: \{\} <br /> |
| `hostPath` _[HostPathVolumeSource](#hostpathvolumesource)_ |  |  | Optional: \{\} <br /> |
| `persistentVolumeClaim` _[PersistentVolumeClaimVolumeSource](#persistentvolumeclaimvolumesource)_ |  |  | Optional: \{\} <br /> |
| `secret` _[SecretVolumeSource](#secretvolumesource)_ |  |  | Optional: \{\} <br /> |
| `configMap` _[ConfigMapVolumeSource](#configmapvolumesource)_ |  |  | Optional: \{\} <br /> |
| `ephemeral` _[EphemeralVolumeSource](#ephemeralvolumesource)_ |  |  | Optional: \{\} <br /> |
| `name` _string_ |  |  |  |


#### MariaDBVolumeSource



Refer to the Kubernetes docs: https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#volume-v1-core.



_Appears in:_
- [MariaDBVolume](#mariadbvolume)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `emptyDir` _[EmptyDirVolumeSource](#emptydirvolumesource)_ |  |  | Optional: \{\} <br /> |
| `nfs` _[NFSVolumeSource](#nfsvolumesource)_ |  |  | Optional: \{\} <br /> |
| `csi` _[CSIVolumeSource](#csivolumesource)_ |  |  | Optional: \{\} <br /> |
| `hostPath` _[HostPathVolumeSource](#hostpathvolumesource)_ |  |  | Optional: \{\} <br /> |
| `persistentVolumeClaim` _[PersistentVolumeClaimVolumeSource](#persistentvolumeclaimvolumesource)_ |  |  | Optional: \{\} <br /> |
| `secret` _[SecretVolumeSource](#secretvolumesource)_ |  |  | Optional: \{\} <br /> |
| `configMap` _[ConfigMapVolumeSource](#configmapvolumesource)_ |  |  | Optional: \{\} <br /> |
| `ephemeral` _[EphemeralVolumeSource](#ephemeralvolumesource)_ |  |  | Optional: \{\} <br /> |


#### MariadbMetrics



MariadbMetrics defines the metrics for a MariaDB.



_Appears in:_
- [MariaDBSpec](#mariadbspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | Enabled is a flag to enable Metrics |  | Optional: \{\} <br /> |
| `exporter` _[Exporter](#exporter)_ | Exporter defines the metrics exporter container. |  | Optional: \{\} <br /> |
| `serviceMonitor` _[ServiceMonitor](#servicemonitor)_ | ServiceMonitor defines the ServiceMonior object. |  | Optional: \{\} <br /> |
| `username` _string_ | Username is the username of the monitoring user used by the exporter. |  | Optional: \{\} <br /> |
| `passwordSecretKeyRef` _[GeneratedSecretKeyRef](#generatedsecretkeyref)_ | PasswordSecretKeyRef is a reference to the password of the monitoring user used by the exporter.<br />If the referred Secret is labeled with "k8s.mariadb.com/watch", updates may be performed to the Secret in order to update the password. |  | Optional: \{\} <br /> |


#### MaxScale



MaxScale is the Schema for the maxscales API. It is used to define MaxScale clusters.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `k8s.mariadb.com/v1alpha1` | | |
| `kind` _string_ | `MaxScale` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[MaxScaleSpec](#maxscalespec)_ |  |  |  |


#### MaxScaleAdmin



MaxScaleAdmin configures the admin REST API and GUI.



_Appears in:_
- [MaxScaleSpec](#maxscalespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `port` _integer_ | Port where the admin REST API and GUI will be exposed. |  | Optional: \{\} <br /> |
| `guiEnabled` _boolean_ | GuiEnabled indicates whether the admin GUI should be enabled. |  | Optional: \{\} <br /> |


#### MaxScaleAuth



MaxScaleAuth defines the credentials required for MaxScale to connect to MariaDB.



_Appears in:_
- [MaxScaleSpec](#maxscalespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `generate` _boolean_ | Generate  defies whether the operator should generate users and grants for MaxScale to work.<br />It only supports MariaDBs specified via spec.mariaDbRef. |  | Optional: \{\} <br /> |
| `adminUsername` _string_ | AdminUsername is an admin username to call the admin REST API. It is defaulted if not provided. |  | Optional: \{\} <br /> |
| `adminPasswordSecretKeyRef` _[GeneratedSecretKeyRef](#generatedsecretkeyref)_ | AdminPasswordSecretKeyRef is Secret key reference to the admin password to call the admin REST API. It is defaulted if not provided. |  | Optional: \{\} <br /> |
| `deleteDefaultAdmin` _boolean_ | DeleteDefaultAdmin determines whether the default admin user should be deleted after the initial configuration. If not provided, it defaults to true. |  | Optional: \{\} <br /> |
| `metricsUsername` _string_ | MetricsUsername is an metrics username to call the REST API. It is defaulted if metrics are enabled. |  | Optional: \{\} <br /> |
| `metricsPasswordSecretKeyRef` _[GeneratedSecretKeyRef](#generatedsecretkeyref)_ | MetricsPasswordSecretKeyRef is Secret key reference to the metrics password to call the admib REST API. It is defaulted if metrics are enabled. |  | Optional: \{\} <br /> |
| `clientUsername` _string_ | ClientUsername is the user to connect to MaxScale. It is defaulted if not provided. |  | Optional: \{\} <br /> |
| `clientPasswordSecretKeyRef` _[GeneratedSecretKeyRef](#generatedsecretkeyref)_ | ClientPasswordSecretKeyRef is Secret key reference to the password to connect to MaxScale. It is defaulted if not provided.<br />If the referred Secret is labeled with "k8s.mariadb.com/watch", updates may be performed to the Secret in order to update the password. |  | Optional: \{\} <br /> |
| `clientMaxConnections` _integer_ | ClientMaxConnections defines the maximum number of connections that the client can establish.<br />If HA is enabled, make sure to increase this value, as more MaxScale replicas implies more connections.<br />It defaults to 30 times the number of MaxScale replicas. |  | Optional: \{\} <br /> |
| `serverUsername` _string_ | ServerUsername is the user used by MaxScale to connect to MariaDB server. It is defaulted if not provided. |  | Optional: \{\} <br /> |
| `serverPasswordSecretKeyRef` _[GeneratedSecretKeyRef](#generatedsecretkeyref)_ | ServerPasswordSecretKeyRef is Secret key reference to the password used by MaxScale to connect to MariaDB server. It is defaulted if not provided.<br />If the referred Secret is labeled with "k8s.mariadb.com/watch", updates may be performed to the Secret in order to update the password. |  | Optional: \{\} <br /> |
| `serverMaxConnections` _integer_ | ServerMaxConnections defines the maximum number of connections that the server can establish.<br />If HA is enabled, make sure to increase this value, as more MaxScale replicas implies more connections.<br />It defaults to 30 times the number of MaxScale replicas. |  | Optional: \{\} <br /> |
| `monitorUsername` _string_ | MonitorUsername is the user used by MaxScale monitor to connect to MariaDB server. It is defaulted if not provided. |  | Optional: \{\} <br /> |
| `monitorPasswordSecretKeyRef` _[GeneratedSecretKeyRef](#generatedsecretkeyref)_ | MonitorPasswordSecretKeyRef is Secret key reference to the password used by MaxScale monitor to connect to MariaDB server. It is defaulted if not provided.<br />If the referred Secret is labeled with "k8s.mariadb.com/watch", updates may be performed to the Secret in order to update the password. |  | Optional: \{\} <br /> |
| `monitorMaxConnections` _integer_ | MonitorMaxConnections defines the maximum number of connections that the monitor can establish.<br />If HA is enabled, make sure to increase this value, as more MaxScale replicas implies more connections.<br />It defaults to 30 times the number of MaxScale replicas. |  | Optional: \{\} <br /> |
| `syncUsername` _string_ | MonitoSyncUsernamerUsername is the user used by MaxScale config sync to connect to MariaDB server. It is defaulted when HA is enabled. |  | Optional: \{\} <br /> |
| `syncPasswordSecretKeyRef` _[GeneratedSecretKeyRef](#generatedsecretkeyref)_ | SyncPasswordSecretKeyRef is Secret key reference to the password used by MaxScale config to connect to MariaDB server. It is defaulted when HA is enabled.<br />If the referred Secret is labeled with "k8s.mariadb.com/watch", updates may be performed to the Secret in order to update the password. |  | Optional: \{\} <br /> |
| `syncMaxConnections` _integer_ | SyncMaxConnections defines the maximum number of connections that the sync can establish.<br />If HA is enabled, make sure to increase this value, as more MaxScale replicas implies more connections.<br />It defaults to 30 times the number of MaxScale replicas. |  | Optional: \{\} <br /> |


#### MaxScaleConfig



MaxScaleConfig defines the MaxScale configuration.



_Appears in:_
- [MaxScaleSpec](#maxscalespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `params` _object (keys:string, values:string)_ | Params is a key value pair of parameters to be used in the MaxScale static configuration file.<br />Any parameter supported by MaxScale may be specified here. See reference:<br />https://mariadb.com/kb/en/mariadb-maxscale-2308-mariadb-maxscale-configuration-guide/#global-settings. |  | Optional: \{\} <br /> |
| `volumeClaimTemplate` _[VolumeClaimTemplate](#volumeclaimtemplate)_ | VolumeClaimTemplate provides a template to define the PVCs for storing MaxScale runtime configuration files. It is defaulted if not provided. |  | Optional: \{\} <br /> |
| `sync` _[MaxScaleConfigSync](#maxscaleconfigsync)_ | Sync defines how to replicate configuration across MaxScale replicas. It is defaulted when HA is enabled. |  | Optional: \{\} <br /> |


#### MaxScaleConfigSync



MaxScaleConfigSync defines how the config changes are replicated across replicas.



_Appears in:_
- [MaxScaleConfig](#maxscaleconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `database` _string_ | Database is the MariaDB logical database where the 'maxscale_config' table will be created in order to persist and synchronize config changes. If not provided, it defaults to 'mysql'. |  | Optional: \{\} <br /> |
| `interval` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#duration-v1-meta)_ | Interval defines the config synchronization interval. It is defaulted if not provided. |  | Optional: \{\} <br /> |
| `timeout` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#duration-v1-meta)_ | Interval defines the config synchronization timeout. It is defaulted if not provided. |  | Optional: \{\} <br /> |


#### MaxScaleFilter



MaxScaleFilter defines a MaxScale filter to be applied to services.
Filters must be referenced explicitly from 'spec.services[].filters'.



_Appears in:_
- [MaxScaleSpec](#maxscalespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name is the identifier of the MaxScale filter. |  | Required: \{\} <br /> |
| `module` _string_ | Module is the filter module to load. |  | Required: \{\} <br /> |
| `params` _object (keys:string, values:string)_ | Params defines extra parameters to pass to the filter.<br />Any parameter supported by the filter module may be specified here. See reference:<br />https://mariadb.com/docs/maxscale/reference/maxscale-filters |  | Optional: \{\} <br /> |


#### MaxScaleListener



MaxScaleListener defines how the MaxScale server will listen for connections.



_Appears in:_
- [MaxScaleService](#maxscaleservice)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `suspend` _boolean_ | Suspend indicates whether the current resource should be suspended or not.<br />This can be useful for maintenance, as disabling the reconciliation prevents the operator from interfering with user operations during maintenance activities. | false | Optional: \{\} <br /> |
| `name` _string_ | Name is the identifier of the listener. It is defaulted if not provided |  | Optional: \{\} <br /> |
| `port` _integer_ | Port is the network port where the MaxScale server will listen. |  | Required: \{\} <br /> |
| `protocol` _string_ | Protocol is the MaxScale protocol to use when communicating with the client. If not provided, it defaults to MariaDBProtocol. |  | Optional: \{\} <br /> |
| `params` _object (keys:string, values:string)_ | Params defines extra parameters to pass to the listener.<br />Any parameter supported by MaxScale may be specified here. See reference:<br />https://mariadb.com/kb/en/mariadb-maxscale-2308-mariadb-maxscale-configuration-guide/#listener_1. |  | Optional: \{\} <br /> |


#### MaxScaleMaintenance



MaxScaleMaintenance defines different capabilities of the operator to allow for maintenance to be performed on MaxScale.



_Appears in:_
- [MaxScaleSpec](#maxscalespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `cordon` _boolean_ | Cordon blocks connections to the resource. |  | Optional: \{\} <br /> |
| `enabled` _boolean_ | Enabled turns on maintenance mode |  | Optional: \{\} <br /> |


#### MaxScaleMetrics



MaxScaleMetrics defines the metrics for a Maxscale.



_Appears in:_
- [MaxScaleSpec](#maxscalespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | Enabled is a flag to enable Metrics |  | Optional: \{\} <br /> |
| `exporter` _[Exporter](#exporter)_ | Exporter defines the metrics exporter container. |  | Optional: \{\} <br /> |
| `serviceMonitor` _[ServiceMonitor](#servicemonitor)_ | ServiceMonitor defines the ServiceMonior object. |  | Optional: \{\} <br /> |


#### MaxScaleMonitor



MaxScaleMonitor monitors MariaDB server instances



_Appears in:_
- [MaxScaleSpec](#maxscalespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `suspend` _boolean_ | Suspend indicates whether the current resource should be suspended or not.<br />This can be useful for maintenance, as disabling the reconciliation prevents the operator from interfering with user operations during maintenance activities. | false | Optional: \{\} <br /> |
| `name` _string_ | Name is the identifier of the monitor. It is defaulted if not provided. |  | Optional: \{\} <br /> |
| `module` _[MonitorModule](#monitormodule)_ | Module is the module to use to monitor MariaDB servers. It is mandatory when no MariaDB reference is provided. |  | Optional: \{\} <br /> |
| `interval` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#duration-v1-meta)_ | Interval used to monitor MariaDB servers. It is defaulted if not provided. |  | Optional: \{\} <br /> |
| `cooperativeMonitoring` _[CooperativeMonitoring](#cooperativemonitoring)_ | CooperativeMonitoring enables coordination between multiple MaxScale instances running monitors. It is defaulted when HA is enabled. |  | Enum: [majority_of_all majority_of_running] <br />Optional: \{\} <br /> |
| `params` _object (keys:string, values:string)_ | Params defines extra parameters to pass to the monitor.<br />Any parameter supported by MaxScale may be specified here. See reference:<br />https://mariadb.com/kb/en/mariadb-maxscale-2308-common-monitor-parameters/.<br />Monitor specific parameter are also supported:<br />https://mariadb.com/kb/en/mariadb-maxscale-2308-galera-monitor/#galera-monitor-optional-parameters.<br />https://mariadb.com/kb/en/mariadb-maxscale-2308-mariadb-monitor/#configuration. |  | Optional: \{\} <br /> |


#### MaxScalePodTemplate



MaxScalePodTemplate defines a template for MaxScale Pods.



_Appears in:_
- [MaxScaleSpec](#maxscalespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `podMetadata` _[Metadata](#metadata)_ | PodMetadata defines extra metadata for the Pod. |  | Optional: \{\} <br /> |
| `imagePullSecrets` _[LocalObjectReference](#localobjectreference) array_ | ImagePullSecrets is the list of pull Secrets to be used to pull the image. |  | Optional: \{\} <br /> |
| `sidecarContainers` _[Container](#container) array_ | SidecarContainers to be used in the Pod. |  | Optional: \{\} <br /> |
| `podSecurityContext` _[PodSecurityContext](#podsecuritycontext)_ | SecurityContext holds pod-level security attributes and common container settings. |  | Optional: \{\} <br /> |
| `serviceAccountName` _string_ | ServiceAccountName is the name of the ServiceAccount to be used by the Pods. |  | Optional: \{\} <br /> |
| `affinity` _[AffinityConfig](#affinityconfig)_ | Affinity to be used in the Pod. |  | Optional: \{\} <br /> |
| `nodeSelector` _object (keys:string, values:string)_ | NodeSelector to be used in the Pod. |  | Optional: \{\} <br /> |
| `tolerations` _[Toleration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#toleration-v1-core) array_ | Tolerations to be used in the Pod. |  | Optional: \{\} <br /> |
| `volumes` _[Volume](#volume) array_ | Volumes to be used in the Pod. |  | Optional: \{\} <br /> |
| `priorityClassName` _string_ | PriorityClassName to be used in the Pod. |  | Optional: \{\} <br /> |
| `topologySpreadConstraints` _[TopologySpreadConstraint](#topologyspreadconstraint) array_ | TopologySpreadConstraints to be used in the Pod. |  | Optional: \{\} <br /> |
| `enableServiceLinks` _boolean_ | EnableServiceLinks indicates whether information about services should be injected into pod's<br />environment variables, matching the syntax of Docker links. Defaults to true if not specified.<br />Set to false to disable injection of service link environment variables. |  | Optional: \{\} <br /> |


#### MaxScaleServer



MaxScaleServer defines a MariaDB server to forward traffic to.



_Appears in:_
- [MaxScaleSpec](#maxscalespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name is the identifier of the MariaDB server. |  | Required: \{\} <br /> |
| `address` _string_ | Address is the network address of the MariaDB server. |  | Required: \{\} <br /> |
| `port` _integer_ | Port is the network port of the MariaDB server. If not provided, it defaults to 3306. |  | Optional: \{\} <br /> |
| `protocol` _string_ | Protocol is the MaxScale protocol to use when communicating with this MariaDB server. If not provided, it defaults to MariaDBBackend. |  | Optional: \{\} <br /> |
| `maintenance` _boolean_ | Maintenance indicates whether the server is in maintenance mode. |  | Optional: \{\} <br /> |
| `params` _object (keys:string, values:string)_ | Params defines extra parameters to pass to the server.<br />Any parameter supported by MaxScale may be specified here. See reference:<br />https://mariadb.com/kb/en/mariadb-maxscale-2308-mariadb-maxscale-configuration-guide/#server_1. |  | Optional: \{\} <br /> |


#### MaxScaleService



Services define how the traffic is forwarded to the MariaDB servers.



_Appears in:_
- [MaxScaleSpec](#maxscalespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `suspend` _boolean_ | Suspend indicates whether the current resource should be suspended or not.<br />This can be useful for maintenance, as disabling the reconciliation prevents the operator from interfering with user operations during maintenance activities. | false | Optional: \{\} <br /> |
| `name` _string_ | Name is the identifier of the MaxScale service. |  | Required: \{\} <br /> |
| `router` _[ServiceRouter](#servicerouter)_ | Router is the type of router to use. |  | Enum: [readwritesplit readconnroute] <br />Required: \{\} <br /> |
| `listener` _[MaxScaleListener](#maxscalelistener)_ | MaxScaleListener defines how the MaxScale server will listen for connections. |  | Required: \{\} <br /> |
| `params` _object (keys:string, values:string)_ | Params defines extra parameters to pass to the service.<br />Any parameter supported by MaxScale may be specified here. See reference:<br />https://mariadb.com/kb/en/mariadb-maxscale-2308-mariadb-maxscale-configuration-guide/#service_1.<br />Router specific parameter are also supported:<br />https://mariadb.com/kb/en/mariadb-maxscale-2308-readwritesplit/#configuration.<br />https://mariadb.com/kb/en/mariadb-maxscale-2308-readconnroute/#configuration. |  | Optional: \{\} <br /> |
| `filters` _string array_ | Filters are the names of the filters defined in 'spec.filters' to apply to this service, in order. |  | Optional: \{\} <br /> |


#### MaxScaleSpec



MaxScaleSpec defines the desired state of MaxScale.



_Appears in:_
- [MaxScale](#maxscale)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `command` _string array_ | Command to be used in the Container. |  | Optional: \{\} <br /> |
| `args` _string array_ | Args to be used in the Container. |  | Optional: \{\} <br /> |
| `env` _[EnvVar](#envvar) array_ | Env represents the environment variables to be injected in a container. |  | Optional: \{\} <br /> |
| `envFrom` _[EnvFromSource](#envfromsource) array_ | EnvFrom represents the references (via ConfigMap and Secrets) to environment variables to be injected in the container. |  | Optional: \{\} <br /> |
| `volumeMounts` _[VolumeMount](#volumemount) array_ | VolumeMounts to be used in the Container. |  | Optional: \{\} <br /> |
| `livenessProbe` _[Probe](#probe)_ | LivenessProbe to be used in the Container. |  | Optional: \{\} <br /> |
| `readinessProbe` _[Probe](#probe)_ | ReadinessProbe to be used in the Container. |  | Optional: \{\} <br /> |
| `startupProbe` _[Probe](#probe)_ | StartupProbe to be used in the Container. |  | Optional: \{\} <br /> |
| `resources` _[ResourceRequirements](#resourcerequirements)_ | Resources describes the compute resource requirements. |  | Optional: \{\} <br /> |
| `securityContext` _[SecurityContext](#securitycontext)_ | SecurityContext holds security configuration that will be applied to a container. |  | Optional: \{\} <br /> |
| `lifecycle` _[Lifecycle](#lifecycle)_ | Lifecycle are actions that the management system should take in response to container lifecycle events. |  | Optional: \{\} <br /> |
| `podMetadata` _[Metadata](#metadata)_ | PodMetadata defines extra metadata for the Pod. |  | Optional: \{\} <br /> |
| `imagePullSecrets` _[LocalObjectReference](#localobjectreference) array_ | ImagePullSecrets is the list of pull Secrets to be used to pull the image. |  | Optional: \{\} <br /> |
| `sidecarContainers` _[Container](#container) array_ | SidecarContainers to be used in the Pod. |  | Optional: \{\} <br /> |
| `podSecurityContext` _[PodSecurityContext](#podsecuritycontext)_ | SecurityContext holds pod-level security attributes and common container settings. |  | Optional: \{\} <br /> |
| `serviceAccountName` _string_ | ServiceAccountName is the name of the ServiceAccount to be used by the Pods. |  | Optional: \{\} <br /> |
| `affinity` _[AffinityConfig](#affinityconfig)_ | Affinity to be used in the Pod. |  | Optional: \{\} <br /> |
| `nodeSelector` _object (keys:string, values:string)_ | NodeSelector to be used in the Pod. |  | Optional: \{\} <br /> |
| `tolerations` _[Toleration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#toleration-v1-core) array_ | Tolerations to be used in the Pod. |  | Optional: \{\} <br /> |
| `volumes` _[Volume](#volume) array_ | Volumes to be used in the Pod. |  | Optional: \{\} <br /> |
| `priorityClassName` _string_ | PriorityClassName to be used in the Pod. |  | Optional: \{\} <br /> |
| `topologySpreadConstraints` _[TopologySpreadConstraint](#topologyspreadconstraint) array_ | TopologySpreadConstraints to be used in the Pod. |  | Optional: \{\} <br /> |
| `enableServiceLinks` _boolean_ | EnableServiceLinks indicates whether information about services should be injected into pod's<br />environment variables, matching the syntax of Docker links. Defaults to true if not specified.<br />Set to false to disable injection of service link environment variables. |  | Optional: \{\} <br /> |
| `suspend` _boolean_ | Suspend indicates whether the current resource should be suspended or not.<br />This can be useful for maintenance, as disabling the reconciliation prevents the operator from interfering with user operations during maintenance activities. | false | Optional: \{\} <br /> |
| `mariaDbRef` _[MariaDBRef](#mariadbref)_ | MariaDBRef is a reference to the MariaDB that MaxScale points to. It is used to initialize the servers field. |  | Optional: \{\} <br /> |
| `primaryServer` _string_ | PrimaryServer specifies the desired primary server. Setting this field triggers a switchover operation in MaxScale to the desired server.<br />This option is only valid when using monitors that support switchover, currently limited to the MariaDB monitor. |  | Optional: \{\} <br /> |
| `servers` _[MaxScaleServer](#maxscaleserver) array_ | Servers are the MariaDB servers to forward traffic to. It is required if 'spec.mariaDbRef' is not provided. |  | Optional: \{\} <br /> |
| `filters` _[MaxScaleFilter](#maxscalefilter) array_ | Filters are the filters to load into MaxScale. They are not applied automatically, they must be<br />referenced explicitly from 'spec.services[].filters'. |  | Optional: \{\} <br /> |
| `image` _string_ | Image name to be used by the MaxScale instances. The supported format is `<image>:<tag>`.<br />Only MaxScale official images are supported. |  | Optional: \{\} <br /> |
| `imagePullPolicy` _[PullPolicy](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#pullpolicy-v1-core)_ | ImagePullPolicy is the image pull policy. One of `Always`, `Never` or `IfNotPresent`. If not defined, it defaults to `IfNotPresent`. |  | Enum: [Always Never IfNotPresent] <br />Optional: \{\} <br /> |
| `inheritMetadata` _[Metadata](#metadata)_ | InheritMetadata defines the metadata to be inherited by children resources. |  | Optional: \{\} <br /> |
| `services` _[MaxScaleService](#maxscaleservice) array_ | Services define how the traffic is forwarded to the MariaDB servers. It is defaulted if not provided. |  | Optional: \{\} <br /> |
| `monitor` _[MaxScaleMonitor](#maxscalemonitor)_ | Monitor monitors MariaDB server instances. It is required if 'spec.mariaDbRef' is not provided. |  | Optional: \{\} <br /> |
| `admin` _[MaxScaleAdmin](#maxscaleadmin)_ | Admin configures the admin REST API and GUI. |  | Optional: \{\} <br /> |
| `config` _[MaxScaleConfig](#maxscaleconfig)_ | Config defines the MaxScale configuration. |  | Optional: \{\} <br /> |
| `auth` _[MaxScaleAuth](#maxscaleauth)_ | Auth defines the credentials required for MaxScale to connect to MariaDB. |  | Optional: \{\} <br /> |
| `metrics` _[MaxScaleMetrics](#maxscalemetrics)_ | Metrics configures metrics and how to scrape them. |  | Optional: \{\} <br /> |
| `tls` _[MaxScaleTLS](#maxscaletls)_ | TLS defines the PKI to be used with MaxScale. |  | Optional: \{\} <br /> |
| `connection` _[ConnectionTemplate](#connectiontemplate)_ | Connection provides a template to define the Connection for MaxScale. |  | Optional: \{\} <br /> |
| `replicas` _integer_ | Replicas indicates the number of desired instances. | 1 |  |
| `podDisruptionBudget` _[PodDisruptionBudget](#poddisruptionbudget)_ | PodDisruptionBudget defines the budget for replica availability. |  | Optional: \{\} <br /> |
| `updateStrategy` _[StatefulSetUpdateStrategy](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#statefulsetupdatestrategy-v1-apps)_ | UpdateStrategy defines the update strategy for the StatefulSet object. |  | Optional: \{\} <br /> |
| `kubernetesService` _[ServiceTemplate](#servicetemplate)_ | KubernetesService defines a template for a Kubernetes Service object to connect to MaxScale. |  | Optional: \{\} <br /> |
| `guiKubernetesService` _[ServiceTemplate](#servicetemplate)_ | GuiKubernetesService defines a template for a Kubernetes Service object to connect to MaxScale's GUI. |  | Optional: \{\} <br /> |
| `requeueInterval` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#duration-v1-meta)_ | RequeueInterval is used to perform requeue reconciliations. If not defined, it defaults to 10s. |  | Optional: \{\} <br /> |
| `maintenance` _[MaxScaleMaintenance](#maxscalemaintenance)_ | Maintenance defines different capabilities of the operator to allow for maintenance to be performed on the DB.<br />Not to be confused with `suspend`, maintenance does not interfere with the normal reconciliation of the operator. |  | Optional: \{\} <br /> |


#### MaxScaleTLS



TLS defines the PKI to be used with MaxScale.



_Appears in:_
- [MaxScaleSpec](#maxscalespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | Enabled indicates whether TLS is enabled, determining if certificates should be issued and mounted to the MaxScale instance.<br />It is enabled by default when the referred MariaDB instance (via mariaDbRef) has TLS enabled and enforced. |  | Optional: \{\} <br /> |
| `adminCASecretRef` _[LocalObjectReference](#localobjectreference)_ | AdminCASecretRef is a reference to a Secret containing the admin certificate authority keypair. It is used to establish trust and issue certificates for the MaxScale's administrative REST API and GUI.<br />One of:<br />- Secret containing both the 'ca.crt' and 'ca.key' keys. This allows you to bring your own CA to Kubernetes to issue certificates.<br />- Secret containing only the 'ca.crt' in order to establish trust. In this case, either adminCertSecretRef or adminCertIssuerRef fields must be provided.<br />If not provided, a self-signed CA will be provisioned to issue the server certificate. |  | Optional: \{\} <br /> |
| `adminCertSecretRef` _[LocalObjectReference](#localobjectreference)_ | AdminCertSecretRef is a reference to a TLS Secret used by the MaxScale's administrative REST API and GUI. |  | Optional: \{\} <br /> |
| `adminCertIssuerRef` _[IssuerReference](#issuerreference)_ | AdminCertIssuerRef is a reference to a cert-manager issuer object used to issue the MaxScale's administrative REST API and GUI certificate. cert-manager must be installed previously in the cluster.<br />It is mutually exclusive with adminCertSecretRef.<br />By default, the Secret field 'ca.crt' provisioned by cert-manager will be added to the trust chain. A custom trust bundle may be specified via adminCASecretRef. |  | Optional: \{\} <br /> |
| `listenerCASecretRef` _[LocalObjectReference](#localobjectreference)_ | ListenerCASecretRef is a reference to a Secret containing the listener certificate authority keypair. It is used to establish trust and issue certificates for the MaxScale's listeners.<br />One of:<br />- Secret containing both the 'ca.crt' and 'ca.key' keys. This allows you to bring your own CA to Kubernetes to issue certificates.<br />- Secret containing only the 'ca.crt' in order to establish trust. In this case, either listenerCertSecretRef or listenerCertIssuerRef fields must be provided.<br />If not provided, a self-signed CA will be provisioned to issue the listener certificate. |  | Optional: \{\} <br /> |
| `listenerCertSecretRef` _[LocalObjectReference](#localobjectreference)_ | ListenerCertSecretRef is a reference to a TLS Secret used by the MaxScale's listeners. |  | Optional: \{\} <br /> |
| `listenerCertIssuerRef` _[IssuerReference](#issuerreference)_ | ListenerCertIssuerRef is a reference to a cert-manager issuer object used to issue the MaxScale's listeners certificate. cert-manager must be installed previously in the cluster.<br />It is mutually exclusive with listenerCertSecretRef.<br />By default, the Secret field 'ca.crt' provisioned by cert-manager will be added to the trust chain. A custom trust bundle may be specified via listenerCASecretRef. |  | Optional: \{\} <br /> |
| `serverCASecretRef` _[LocalObjectReference](#localobjectreference)_ | ServerCASecretRef is a reference to a Secret containing the MariaDB server CA certificates. It is used to establish trust with MariaDB servers.<br />The Secret should contain a 'ca.crt' key in order to establish trust.<br />If not provided, and the reference to a MariaDB resource is set (mariaDbRef), it will be defaulted to the referred MariaDB CA bundle. |  | Optional: \{\} <br /> |
| `serverCertSecretRef` _[LocalObjectReference](#localobjectreference)_ | ServerCertSecretRef is a reference to a TLS Secret used by MaxScale to connect to the MariaDB servers.<br />If not provided, and the reference to a MariaDB resource is set (mariaDbRef), it will be defaulted to the referred MariaDB client certificate (clientCertSecretRef). |  | Optional: \{\} <br /> |
| `verifyPeerCertificate` _boolean_ | VerifyPeerCertificate specifies whether the peer certificate's signature should be validated against the CA.<br />It is disabled by default. |  | Optional: \{\} <br /> |
| `verifyPeerHost` _boolean_ | VerifyPeerHost specifies whether the peer certificate's SANs should match the peer host.<br />It is disabled by default. |  | Optional: \{\} <br /> |
| `replicationSSLEnabled` _boolean_ | ReplicationSSLEnabled specifies whether the replication SSL is enabled. If enabled, the SSL options will be added to the server configuration.<br />It is enabled by default when the referred MariaDB instance (via mariaDbRef) has replication enabled.<br />If the MariaDB servers are manually provided by the user via the 'servers' field, this must be set by the user as well. |  | Optional: \{\} <br /> |


#### Metadata



Metadata defines the metadata to added to resources.



_Appears in:_
- [BackupSpec](#backupspec)
- [Exporter](#exporter)
- [ExternalMariaDBSpec](#externalmariadbspec)
- [GaleraInitJob](#galerainitjob)
- [GaleraRecoveryJob](#galerarecoveryjob)
- [Job](#job)
- [JobPodTemplate](#jobpodtemplate)
- [MariaDBPodTemplate](#mariadbpodtemplate)
- [MariaDBSpec](#mariadbspec)
- [MaxScalePodTemplate](#maxscalepodtemplate)
- [MaxScaleSpec](#maxscalespec)
- [PhysicalBackupPodTemplate](#physicalbackuppodtemplate)
- [PhysicalBackupSpec](#physicalbackupspec)
- [PhysicalBackupVolumeSnapshot](#physicalbackupvolumesnapshot)
- [RestoreSpec](#restorespec)
- [SecretTemplate](#secrettemplate)
- [ServiceTemplate](#servicetemplate)
- [SqlJobSpec](#sqljobspec)
- [VolumeClaimTemplate](#volumeclaimtemplate)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `labels` _object (keys:string, values:string)_ | Labels to be added to children resources. |  | Optional: \{\} <br /> |
| `annotations` _object (keys:string, values:string)_ | Annotations to be added to children resources. |  | Optional: \{\} <br /> |


#### MonitorModule

_Underlying type:_ _string_

MonitorModule defines the type of monitor module



_Appears in:_
- [MaxScaleMonitor](#maxscalemonitor)

| Field | Description |
| --- | --- |
| `mariadbmon` | MonitorModuleMariadb is a monitor to be used with MariaDB servers.<br /> |
| `galeramon` | MonitorModuleGalera is a monitor to be used with Galera servers.<br /> |


#### MultiCluster



MultiCluster is the multi-cluster topology configuration.



_Appears in:_
- [MariaDBSpec](#mariadbspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `primary` _string_ | Primary is the name of the primary cluster. It refers to a member in the 'members' field, containing its full specification. |  | Optional: \{\} <br /> |
| `members` _[MultiClusterMember](#multiclustermember) array_ | Members is the specification of each member of the multi-cluster topology. |  | Optional: \{\} <br /> |
| `enabled` _boolean_ | Enabled is a flag to enable the multi-cluster topology. |  | Optional: \{\} <br /> |


#### MultiClusterMember



MultiClusterMember defines the configuration for a multi-cluster topology member.



_Appears in:_
- [MultiCluster](#multicluster)
- [MultiClusterSpec](#multiclusterspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name is the identifier of the member. |  |  |
| `externalMariaDbRef` _[ObjectReference](#objectreference)_ | ExternalMariaDBRef holds a reference to an ExternalMariaDB with connection details to form the multi-cluster topology.<br />These connection details are utilized to setup remote replicas. |  |  |


#### MultiClusterSpec



MultiClusterSpec is the specification for the multi-cluster topology.



_Appears in:_
- [MultiCluster](#multicluster)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `primary` _string_ | Primary is the name of the primary cluster. It refers to a member in the 'members' field, containing its full specification. |  | Optional: \{\} <br /> |
| `members` _[MultiClusterMember](#multiclustermember) array_ | Members is the specification of each member of the multi-cluster topology. |  | Optional: \{\} <br /> |


#### NFSVolumeSource



Refer to the Kubernetes docs: https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#nfsvolumesource-v1-core.



_Appears in:_
- [MariaDBVolume](#mariadbvolume)
- [MariaDBVolumeSource](#mariadbvolumesource)
- [StorageVolumeSource](#storagevolumesource)
- [Volume](#volume)
- [VolumeSource](#volumesource)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `server` _string_ |  |  |  |
| `path` _string_ |  |  |  |
| `readOnly` _boolean_ |  |  | Optional: \{\} <br /> |


#### NodeAffinity



Refer to the Kubernetes docs: https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#nodeaffinity-v1-core



_Appears in:_
- [Affinity](#affinity)
- [AffinityConfig](#affinityconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `requiredDuringSchedulingIgnoredDuringExecution` _[NodeSelector](#nodeselector)_ |  |  | Optional: \{\} <br /> |
| `preferredDuringSchedulingIgnoredDuringExecution` _[PreferredSchedulingTerm](#preferredschedulingterm) array_ |  |  | Optional: \{\} <br /> |


#### NodeSelector



Refer to the Kubernetes docs: https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#nodeselector-v1-core



_Appears in:_
- [NodeAffinity](#nodeaffinity)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `nodeSelectorTerms` _[NodeSelectorTerm](#nodeselectorterm) array_ |  |  |  |


#### NodeSelectorRequirement



Refer to the Kubernetes docs: https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#nodeselectorrequirement-v1-core



_Appears in:_
- [NodeSelectorTerm](#nodeselectorterm)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `key` _string_ |  |  |  |
| `operator` _[NodeSelectorOperator](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#nodeselectoroperator-v1-core)_ |  |  |  |
| `values` _string array_ |  |  | Optional: \{\} <br /> |


#### NodeSelectorTerm



Refer to the Kubernetes docs: https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#nodeselectorterm-v1-core



_Appears in:_
- [NodeSelector](#nodeselector)
- [PreferredSchedulingTerm](#preferredschedulingterm)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `matchExpressions` _[NodeSelectorRequirement](#nodeselectorrequirement) array_ |  |  | Optional: \{\} <br /> |
| `matchFields` _[NodeSelectorRequirement](#nodeselectorrequirement) array_ |  |  | Optional: \{\} <br /> |


#### ObjectFieldSelector



Refer to the Kubernetes docs: https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#objectfieldselector-v1-core.



_Appears in:_
- [EnvVarSource](#envvarsource)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ |  |  | Optional: \{\} <br /> |
| `fieldPath` _string_ |  |  |  |


#### ObjectReference



Refer to the Kubernetes docs: https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#objectreference-v1-core.



_Appears in:_
- [ConnectionSpec](#connectionspec)
- [MariaDBRef](#mariadbref)
- [MariaDBSpec](#mariadbspec)
- [MultiClusterMember](#multiclustermember)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ |  |  | Optional: \{\} <br /> |
| `namespace` _string_ |  |  | Optional: \{\} <br /> |


#### PasswordPlugin



PasswordPlugin defines the password plugin and its arguments.



_Appears in:_
- [MariaDBSpec](#mariadbspec)
- [UserSpec](#userspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `pluginNameSecretKeyRef` _[SecretKeySelector](#secretkeyselector)_ | PluginNameSecretKeyRef is a reference to the authentication plugin to be used by the User.<br />If the referred Secret is labeled with "k8s.mariadb.com/watch", updates may be performed to the Secret in order to update the authentication plugin. |  | Optional: \{\} <br /> |
| `pluginArgSecretKeyRef` _[SecretKeySelector](#secretkeyselector)_ | PluginArgSecretKeyRef is a reference to the arguments to be provided to the authentication plugin for the User.<br />If the referred Secret is labeled with "k8s.mariadb.com/watch", updates may be performed to the Secret in order to update the authentication plugin arguments. |  | Optional: \{\} <br /> |


#### PersistentVolumeClaimRetentionPolicyType

_Underlying type:_ _string_

PersistentVolumeClaimRetentionPolicyType describes the lifecycle of persistent volume claims.
Refer to the Kubernetes docs: https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#statefulsetpersistentvolumeclaimretentionpolicy-v1-apps.



_Appears in:_
- [StatefulSetPersistentVolumeClaimRetentionPolicy](#statefulsetpersistentvolumeclaimretentionpolicy)

| Field | Description |
| --- | --- |
| `Delete` | PersistentVolumeClaimRetentionPolicyDelete deletes PVCs when their owning pods or StatefulSet are deleted.<br /> |
| `Retain` | PersistentVolumeClaimRetentionPolicyRetain retains PVCs when their owning pods or StatefulSet are deleted.<br /> |


#### PersistentVolumeClaimSpec



Refer to the Kubernetes docs: https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#persistentvolumeclaimspec-v1-core.



_Appears in:_
- [BackupStorage](#backupstorage)
- [PhysicalBackupStorage](#physicalbackupstorage)
- [StagingStorage](#stagingstorage)
- [VolumeClaimTemplate](#volumeclaimtemplate)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `accessModes` _[PersistentVolumeAccessMode](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#persistentvolumeaccessmode-v1-core) array_ |  |  | Optional: \{\} <br /> |
| `selector` _[LabelSelector](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#labelselector-v1-meta)_ |  |  | Optional: \{\} <br /> |
| `resources` _[VolumeResourceRequirements](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#volumeresourcerequirements-v1-core)_ |  |  | Optional: \{\} <br /> |
| `storageClassName` _string_ |  |  | Optional: \{\} <br /> |
| `volumeAttributesClassName` _string_ | VolumeAttributesClassName references a VolumeAttributesClass for the PVC. |  | Optional: \{\} <br /> |


#### PersistentVolumeClaimVolumeSource



Refer to the Kubernetes docs: https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#persistentvolumeclaimvolumesource-v1-core.



_Appears in:_
- [MariaDBVolume](#mariadbvolume)
- [MariaDBVolumeSource](#mariadbvolumesource)
- [StorageVolumeSource](#storagevolumesource)
- [Volume](#volume)
- [VolumeSource](#volumesource)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `claimName` _string_ |  |  |  |
| `readOnly` _boolean_ |  |  | Optional: \{\} <br /> |


#### PhysicalBackup



PhysicalBackup is the Schema for the physicalbackups API. It is used to define physical backup jobs and its storage.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `k8s.mariadb.com/v1alpha1` | | |
| `kind` _string_ | `PhysicalBackup` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[PhysicalBackupSpec](#physicalbackupspec)_ |  |  |  |


#### PhysicalBackupPodTemplate



PhysicalBackupPodTemplate defines a template to configure Container objects that run in a PhysicalBackup.



_Appears in:_
- [PhysicalBackupSpec](#physicalbackupspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `podMetadata` _[Metadata](#metadata)_ | PodMetadata defines extra metadata for the Pod. |  | Optional: \{\} <br /> |
| `imagePullSecrets` _[LocalObjectReference](#localobjectreference) array_ | ImagePullSecrets is the list of pull Secrets to be used to pull the image. |  | Optional: \{\} <br /> |
| `podSecurityContext` _[PodSecurityContext](#podsecuritycontext)_ | SecurityContext holds pod-level security attributes and common container settings. |  | Optional: \{\} <br /> |
| `serviceAccountName` _string_ | ServiceAccountName is the name of the ServiceAccount to be used by the Pods. |  | Optional: \{\} <br /> |
| `tolerations` _[Toleration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#toleration-v1-core) array_ | Tolerations to be used in the Pod. |  | Optional: \{\} <br /> |
| `priorityClassName` _string_ | PriorityClassName to be used in the Pod. |  | Optional: \{\} <br /> |


#### PhysicalBackupSchedule



PhysicalBackupSchedule defines when the PhysicalBackup will be taken.



_Appears in:_
- [PhysicalBackupSpec](#physicalbackupspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `cron` _string_ | Cron is a cron expression that defines the schedule. |  | Optional: \{\} <br /> |
| `suspend` _boolean_ | Suspend defines whether the schedule is active or not. | false | Optional: \{\} <br /> |
| `immediate` _boolean_ | Immediate indicates whether the first backup should be taken immediately after creating the PhysicalBackup. |  | Optional: \{\} <br /> |
| `onDemand` _string_ | OnDemand is an identifier used to trigger an on-demand backup.<br />If the identifier is different than the one tracked under status.lastScheduleOnDemand, a new physical backup will be triggered. |  | Optional: \{\} <br /> |


#### PhysicalBackupSpec



PhysicalBackupSpec defines the desired state of PhysicalBackup.



_Appears in:_
- [PhysicalBackup](#physicalbackup)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `args` _string array_ | Args to be used in the Container. |  | Optional: \{\} <br /> |
| `resources` _[ResourceRequirements](#resourcerequirements)_ | Resources describes the compute resource requirements. |  | Optional: \{\} <br /> |
| `securityContext` _[SecurityContext](#securitycontext)_ | SecurityContext holds security configuration that will be applied to a container. |  | Optional: \{\} <br /> |
| `podMetadata` _[Metadata](#metadata)_ | PodMetadata defines extra metadata for the Pod. |  | Optional: \{\} <br /> |
| `imagePullSecrets` _[LocalObjectReference](#localobjectreference) array_ | ImagePullSecrets is the list of pull Secrets to be used to pull the image. |  | Optional: \{\} <br /> |
| `podSecurityContext` _[PodSecurityContext](#podsecuritycontext)_ | SecurityContext holds pod-level security attributes and common container settings. |  | Optional: \{\} <br /> |
| `serviceAccountName` _string_ | ServiceAccountName is the name of the ServiceAccount to be used by the Pods. |  | Optional: \{\} <br /> |
| `tolerations` _[Toleration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#toleration-v1-core) array_ | Tolerations to be used in the Pod. |  | Optional: \{\} <br /> |
| `priorityClassName` _string_ | PriorityClassName to be used in the Pod. |  | Optional: \{\} <br /> |
| `mariaDbRef` _[MariaDBRef](#mariadbref)_ | MariaDBRef is a reference to a MariaDB object. |  | Required: \{\} <br /> |
| `target` _[PhysicalBackupTarget](#physicalbackuptarget)_ | Target defines in which Pod the physical backups will be taken. It defaults to "Replica", meaning that the physical backups will only be taken in ready replicas. |  | Enum: [Replica PreferReplica] <br />Optional: \{\} <br /> |
| `compression` _[CompressAlgorithm](#compressalgorithm)_ | Compression algorithm to be used in the Backup. |  | Enum: [none bzip2 gzip zstd] <br />Optional: \{\} <br /> |
| `compressionThreads` _integer_ | CompressionThreads defines the number of CPU threads to use for compression. It only has effect when compression is set to zstd.<br />Defaults to all available CPUs. |  | Minimum: 1 <br />Optional: \{\} <br /> |
| `stagingStorage` _[StagingStorage](#stagingstorage)_ | StagingStorage defines the temporary storage used to keep external backups (i.e. S3) while they are being processed.<br />It defaults to an emptyDir volume, meaning that the backups will be temporarily stored in the node where the PhysicalBackup Job is scheduled.<br />The staging area gets cleaned up after each backup is completed, consider this for sizing it appropriately. |  | Optional: \{\} <br /> |
| `storage` _[PhysicalBackupStorage](#physicalbackupstorage)_ | Storage defines the final storage for backups. |  | Required: \{\} <br /> |
| `schedule` _[PhysicalBackupSchedule](#physicalbackupschedule)_ | Schedule defines when the PhysicalBackup will be taken. |  | Optional: \{\} <br /> |
| `maxRetention` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#duration-v1-meta)_ | MaxRetention defines the retention policy for backups. Old backups will be cleaned up by the Backup Job.<br />It defaults to 30 days. |  | Optional: \{\} <br /> |
| `timeout` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#duration-v1-meta)_ | Timeout defines the maximum duration of a PhysicalBackup job or snapshot.<br />If this duration is exceeded, the job or snapshot is considered expired and is deleted by the operator.<br />A new job or snapshot will then be created according to the schedule.<br />It defaults to 1 hour. |  | Optional: \{\} <br /> |
| `podAffinity` _boolean_ | PodAffinity indicates whether the Jobs should run in the same Node as the MariaDB Pods to be able to attach the PVC.<br />It defaults to true. |  | Optional: \{\} <br /> |
| `backoffLimit` _integer_ | BackoffLimit defines the maximum number of attempts to successfully take a PhysicalBackup. |  | Optional: \{\} <br /> |
| `restartPolicy` _[RestartPolicy](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#restartpolicy-v1-core)_ | RestartPolicy to be added to the PhysicalBackup Pod. | OnFailure | Enum: [Always OnFailure Never] <br />Optional: \{\} <br /> |
| `inheritMetadata` _[Metadata](#metadata)_ | InheritMetadata defines the metadata to be inherited by children resources. |  | Optional: \{\} <br /> |
| `successfulJobsHistoryLimit` _integer_ | SuccessfulJobsHistoryLimit defines the maximum number of successful Jobs to be displayed. It defaults to 5. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `failedJobsHistoryLimit` _integer_ | FailedJobsHistoryLimit defines the maximum number of failed Jobs to be displayed. It defaults to 5. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `logLevel` _string_ | LogLevel to be used in the PhysicalBackup Job. It defaults to 'info'. | info | Enum: [debug info warn error dpanic panic fatal] <br />Optional: \{\} <br /> |


#### PhysicalBackupStorage



PhysicalBackupStorage defines the storage for physical backups.



_Appears in:_
- [PhysicalBackupSpec](#physicalbackupspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `s3` _[S3](#s3)_ | S3 defines the configuration to store backups in a S3 compatible storage. |  | Optional: \{\} <br /> |
| `azureBlob` _[AzureBlob](#azureblob)_ | AzureBlob defines the configuration to store backups in a AzureBlob compatible storage. |  | Optional: \{\} <br /> |
| `persistentVolumeClaim` _[PersistentVolumeClaimSpec](#persistentvolumeclaimspec)_ | PersistentVolumeClaim is a Kubernetes PVC specification. |  | Optional: \{\} <br /> |
| `volume` _[StorageVolumeSource](#storagevolumesource)_ | Volume is a Kubernetes volume specification. |  | Optional: \{\} <br /> |
| `volumeSnapshot` _[PhysicalBackupVolumeSnapshot](#physicalbackupvolumesnapshot)_ | VolumeSnapshot is a Kubernetes VolumeSnapshot specification. |  | Optional: \{\} <br /> |


#### PhysicalBackupTarget

_Underlying type:_ _string_

PhysicalBackupTarget defines in which Pod the physical backups will be taken.



_Appears in:_
- [PhysicalBackupSpec](#physicalbackupspec)

| Field | Description |
| --- | --- |
| `Replica` | PhysicalBackupTargetReplica indicates that the physical backup will be taken in a ready replica.<br /> |
| `PreferReplica` | PhysicalBackupTargetReplica indicates that the physical backup will preferably be taken in a ready replica.<br />If no ready replicas are available, physical backups will be taken in the primary.<br /> |


#### PhysicalBackupVolumeSnapshot



PhysicalBackupVolumeSnapshot defines parameters for the VolumeSnapshots used as physical backups.



_Appears in:_
- [PhysicalBackupStorage](#physicalbackupstorage)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `metadata` _[Metadata](#metadata)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `volumeSnapshotClassName` _string_ | VolumeSnapshotClassName is the VolumeSnapshot class to be used to take snapshots. |  | Required: \{\} <br /> |


#### PodAffinityTerm



Refer to the Kubernetes docs: https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#podaffinityterm-v1-core.



_Appears in:_
- [PodAntiAffinity](#podantiaffinity)
- [WeightedPodAffinityTerm](#weightedpodaffinityterm)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `labelSelector` _[LabelSelector](#labelselector)_ |  |  | Optional: \{\} <br /> |
| `topologyKey` _string_ |  |  |  |


#### PodAntiAffinity



Refer to the Kubernetes docs: https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#podantiaffinity-v1-core.



_Appears in:_
- [Affinity](#affinity)
- [AffinityConfig](#affinityconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `requiredDuringSchedulingIgnoredDuringExecution` _[PodAffinityTerm](#podaffinityterm) array_ |  |  | Optional: \{\} <br /> |
| `preferredDuringSchedulingIgnoredDuringExecution` _[WeightedPodAffinityTerm](#weightedpodaffinityterm) array_ |  |  | Optional: \{\} <br /> |


#### PodDisruptionBudget



PodDisruptionBudget is the Pod availability bundget for a MariaDB



_Appears in:_
- [MariaDBSpec](#mariadbspec)
- [MaxScaleSpec](#maxscalespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `minAvailable` _[IntOrString](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#intorstring-intstr-util)_ | MinAvailable defines the number of minimum available Pods. |  | Optional: \{\} <br /> |
| `maxUnavailable` _[IntOrString](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#intorstring-intstr-util)_ | MaxUnavailable defines the number of maximum unavailable Pods. |  | Optional: \{\} <br /> |


#### PodSecurityContext



Refer to the Kubernetes docs: https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#podsecuritycontext-v1-core



_Appears in:_
- [BackupSpec](#backupspec)
- [Exporter](#exporter)
- [JobPodTemplate](#jobpodtemplate)
- [MariaDBPodTemplate](#mariadbpodtemplate)
- [MariaDBSpec](#mariadbspec)
- [MaxScalePodTemplate](#maxscalepodtemplate)
- [MaxScaleSpec](#maxscalespec)
- [PhysicalBackupPodTemplate](#physicalbackuppodtemplate)
- [PhysicalBackupSpec](#physicalbackupspec)
- [RestoreSpec](#restorespec)
- [SqlJobSpec](#sqljobspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `seLinuxOptions` _[SELinuxOptions](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#selinuxoptions-v1-core)_ |  |  | Optional: \{\} <br /> |
| `runAsUser` _integer_ |  |  | Optional: \{\} <br /> |
| `runAsGroup` _integer_ |  |  | Optional: \{\} <br /> |
| `runAsNonRoot` _boolean_ |  |  | Optional: \{\} <br /> |
| `supplementalGroups` _integer array_ |  |  | Optional: \{\} <br /> |
| `fsGroup` _integer_ |  |  | Optional: \{\} <br /> |
| `fsGroupChangePolicy` _[PodFSGroupChangePolicy](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#podfsgroupchangepolicy-v1-core)_ |  |  | Optional: \{\} <br /> |
| `seccompProfile` _[SeccompProfile](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#seccompprofile-v1-core)_ |  |  | Optional: \{\} <br /> |
| `appArmorProfile` _[AppArmorProfile](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#apparmorprofile-v1-core)_ |  |  | Optional: \{\} <br /> |


#### PointInTimeRecovery



PointInTimeRecovery is the Schema for the pointintimerecoveries API. It contains binlog archival and point-in-time restoration settings.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `k8s.mariadb.com/v1alpha1` | | |
| `kind` _string_ | `PointInTimeRecovery` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[PointInTimeRecoverySpec](#pointintimerecoveryspec)_ |  |  |  |


#### PointInTimeRecoverySpec



PointInTimeRecoverySpec defines the desired state of PointInTimeRecovery. It contains binlog archive and point-in-time restoration settings.



_Appears in:_
- [PointInTimeRecovery](#pointintimerecovery)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `physicalBackupRef` _[LocalObjectReference](#localobjectreference)_ | PhysicalBackupRef is a reference to a PhysicalBackup object that will be used as base backup. |  | Required: \{\} <br /> |
| `storage` _[PointInTimeRecoveryStorage](#pointintimerecoverystorage)_ | PointInTimeRecoveryStorage is the storage where the point in time recovery data will be stored |  | Required: \{\} <br /> |
| `compression` _[CompressAlgorithm](#compressalgorithm)_ | Compression algorithm to be used for compressing the binary logs.<br />This field is immutable, it cannot be updated after creation. |  | Enum: [none bzip2 gzip zstd] <br />Optional: \{\} <br /> |
| `compressionThreads` _integer_ | CompressionThreads defines the number of CPU threads to use for compression. It only has effect when compression is set to zstd.<br />Defaults to all available CPUs. |  | Minimum: 1 <br />Optional: \{\} <br /> |
| `archiveTimeout` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#duration-v1-meta)_ | ArchiveTimeout defines the maximum duration for the binary log archival.<br />If this duration is exceeded, the sidecar agent will log an error and it will be retried in the next archive cycle.<br />It defaults to 1 hour. | 1h | Optional: \{\} <br /> |
| `strictMode` _boolean_ | StrictMode controls the behavior when a point-in-time restoration cannot reach the exact target time:<br />When enabled: Returns an error and avoids replaying binary logs if target time is not reached.<br />When disabled (default): Replays available binary logs until the last recoverable time. It logs logs an error if target time is not reached. |  | Optional: \{\} <br /> |


#### PointInTimeRecoveryStorage



PointInTimeRecoveryStorage stores the different storage options for PITR



_Appears in:_
- [PointInTimeRecoverySpec](#pointintimerecoveryspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `s3` _[S3](#s3)_ | S3 is the S3-compatible storage where the binary logs will be kept. |  | Optional: \{\} <br /> |
| `azureBlob` _[AzureBlob](#azureblob)_ | AzureBlob is the Azure Blob Storage where the binary logs will be kept. |  | Optional: \{\} <br /> |


#### PreferredSchedulingTerm



Refer to the Kubernetes docs: https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#preferredschedulingterm-v1-core



_Appears in:_
- [NodeAffinity](#nodeaffinity)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `weight` _integer_ |  |  |  |
| `preference` _[NodeSelectorTerm](#nodeselectorterm)_ |  |  |  |


#### PrimaryGalera



PrimaryGalera is the Galera configuration for the primary node.



_Appears in:_
- [Galera](#galera)
- [GaleraSpec](#galeraspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `podIndex` _integer_ | PodIndex is the StatefulSet index of the primary node. The user may change this field to perform a manual switchover. |  | Optional: \{\} <br /> |
| `autoFailover` _boolean_ | AutoFailover indicates whether the operator should automatically update PodIndex to perform an automatic primary failover. |  | Optional: \{\} <br /> |


#### PrimaryReplication



PrimaryReplication is the replication configuration and operation parameters for the primary.



_Appears in:_
- [Replication](#replication)
- [ReplicationSpec](#replicationspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `podIndex` _integer_ | PodIndex is the StatefulSet index of the primary node. The user may change this field to perform a manual switchover. |  | Optional: \{\} <br /> |
| `autoFailover` _boolean_ | AutoFailover indicates whether the operator should automatically update PodIndex to perform an automatic primary failover.<br />It is enabled by default. |  | Optional: \{\} <br /> |
| `autoFailoverDelay` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#duration-v1-meta)_ | AutoFailoverDelay indicates the duration before performing an automatic primary failover.<br />By default, no extra delay is added. |  | Optional: \{\} <br /> |


#### Probe



Refer to the Kubernetes docs: https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#probe-v1-core.



_Appears in:_
- [Agent](#agent)
- [ContainerTemplate](#containertemplate)
- [InitContainer](#initcontainer)
- [MariaDBSpec](#mariadbspec)
- [MaxScaleSpec](#maxscalespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `exec` _[ExecAction](#execaction)_ |  |  | Optional: \{\} <br /> |
| `httpGet` _[HTTPGetAction](#httpgetaction)_ |  |  | Optional: \{\} <br /> |
| `tcpSocket` _[TCPSocketAction](#tcpsocketaction)_ |  |  | Optional: \{\} <br /> |
| `initialDelaySeconds` _integer_ |  |  | Optional: \{\} <br /> |
| `timeoutSeconds` _integer_ |  |  | Optional: \{\} <br /> |
| `periodSeconds` _integer_ |  |  | Optional: \{\} <br /> |
| `successThreshold` _integer_ |  |  | Optional: \{\} <br /> |
| `failureThreshold` _integer_ |  |  | Optional: \{\} <br /> |


#### ProbeHandler



Refer to the Kubernetes docs: https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#probe-v1-core.



_Appears in:_
- [Probe](#probe)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `exec` _[ExecAction](#execaction)_ |  |  | Optional: \{\} <br /> |
| `httpGet` _[HTTPGetAction](#httpgetaction)_ |  |  | Optional: \{\} <br /> |
| `tcpSocket` _[TCPSocketAction](#tcpsocketaction)_ |  |  | Optional: \{\} <br /> |


#### ReplicaBootstrapFrom



ReplicaBootstrapFrom defines the sources for bootstrapping new relicas.



_Appears in:_
- [ReplicaReplication](#replicareplication)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `physicalBackupTemplateRef` _[LocalObjectReference](#localobjectreference)_ | PhysicalBackupTemplateRef is a reference to a PhysicalBackup object that will be used as template to create a new PhysicalBackup object<br />used synchronize the data from an up to date replica to the new replica to be bootstrapped. |  | Required: \{\} <br /> |
| `restoreJob` _[Job](#job)_ | RestoreJob defines additional properties for the Job used to perform the restoration. |  | Optional: \{\} <br /> |


#### ReplicaRecovery



ReplicaRecovery defines how the replicas should be recovered after they enter an error state.



_Appears in:_
- [ReplicaReplication](#replicareplication)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | Enabled is a flag to enable replica recovery. |  | Required: \{\} <br /> |
| `errorDurationThreshold` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#duration-v1-meta)_ | ErrorDurationThreshold defines the time duration after which, if a replica continues to report errors,<br />the operator will initiate the recovery process for that replica.<br />This threshold applies only to error codes not identified as recoverable by the operator.<br />Errors identified as recoverable will trigger the recovery process immediately.<br />It defaults to 5 minutes. |  | Optional: \{\} <br /> |


#### ReplicaReplication



ReplicaReplication is the replication configuration and operation parameters for the replicas.



_Appears in:_
- [Replication](#replication)
- [ReplicationSpec](#replicationspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `replPasswordSecretKeyRef` _[GeneratedSecretKeyRef](#generatedsecretkeyref)_ | ReplPasswordSecretKeyRef provides a reference to the Secret to use as password for the replication user.<br />By default, a random password will be generated. |  | Optional: \{\} <br /> |
| `gtid` _[Gtid](#gtid)_ | Gtid indicates which Global Transaction ID (GTID) position mode should be used when connecting a replica to the master.<br />By default, CurrentPos is used.<br />See: https://mariadb.com/docs/server/reference/sql-statements/administrative-sql-statements/replication-statements/change-master-to#master_use_gtid. |  | Enum: [CurrentPos SlavePos] <br />Optional: \{\} <br /> |
| `connectionRetrySeconds` _integer_ | ConnectionRetrySeconds is the number of seconds that the replica will wait between connection retries.<br />See: https://mariadb.com/docs/server/reference/sql-statements/administrative-sql-statements/replication-statements/change-master-to#master_connect_retry. |  | Optional: \{\} <br /> |
| `maxLagSeconds` _integer_ | MaxLagSeconds is the maximum number of seconds that replicas are allowed to lag behind the primary.<br />If a replica exceeds this threshold, it is marked as not ready and read queries will no longer be forwarded to it.<br />If not provided, it defaults to 0, which means that replicas are not allowed to lag behind the primary (recommended).<br />Lagged replicas will not be taken into account as candidates for the new primary during failover,<br />and they will block other operations, such as switchover and upgrade.<br />This field is not taken into account by MaxScale, you can define the maximum lag as router parameters.<br />See: https://mariadb.com/docs/maxscale/reference/maxscale-routers/maxscale-readwritesplit#max_replication_lag. |  | Optional: \{\} <br /> |
| `syncTimeout` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#duration-v1-meta)_ | SyncTimeout defines the timeout for the synchronization phase during switchover and failover operations.<br />During switchover, all replicas must be synced with the current primary before promoting the new primary.<br />During failover, the new primary must be synced before being promoted as primary. This implies processing all the events in the relay log.<br />When the timeout is reached, the operator restarts the operation from the beginning.<br />It defaults to 10s.<br />See: https://mariadb.com/docs/server/reference/sql-functions/secondary-functions/miscellaneous-functions/master_gtid_wait |  | Optional: \{\} <br /> |
| `bootstrapFrom` _[ReplicaBootstrapFrom](#replicabootstrapfrom)_ | ReplicaBootstrapFrom defines the data sources used to bootstrap new replicas.<br />This will be used as part of the scaling out and recovery operations, when new replicas are created.<br />If not provided, scale out and recovery operations will return an error. |  | Optional: \{\} <br /> |
| `recovery` _[ReplicaRecovery](#replicarecovery)_ | ReplicaRecovery defines how the replicas should be recovered after they enter an error state.<br />This process deletes data from faulty replicas and recreates them using the source defined in the bootstrapFrom field.<br />It is disabled by default, and it requires the bootstrapFrom field to be set. |  | Optional: \{\} <br /> |




#### Replication



Replication defines replication configuration for a MariaDB cluster.



_Appears in:_
- [MariaDBSpec](#mariadbspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `primary` _[PrimaryReplication](#primaryreplication)_ | Primary is the replication configuration for the primary node. |  | Optional: \{\} <br /> |
| `replica` _[ReplicaReplication](#replicareplication)_ | ReplicaReplication is the replication configuration for the replica nodes. |  | Optional: \{\} <br /> |
| `gtidStrictMode` _boolean_ | GtidStrictMode determines whether the GTID strict mode is enabled.<br />See: https://mariadb.com/docs/server/ha-and-performance/standard-replication/gtid#gtid_strict_mode.<br />It is enabled by default. |  | Optional: \{\} <br /> |
| `gtidDomainId` _integer_ | GtidDomainID is gtid_domain_id for all of the MariaDB nodes.<br />It is immutable.<br />See: https://mariadb.com/docs/server/ha-and-performance/standard-replication/gtid#gtid_domain_id |  | Optional: \{\} <br /> |
| `serverIdStartIndex` _integer_ | ServerIDStartIndex sets the start index of the MariaDB nodes. Each subsequent replica will increment this by 1.<br />It is immutable.<br />See: https://mariadb.com/docs/server/ha-and-performance/standard-replication/replication-and-binary-log-system-variables#server_id |  | Optional: \{\} <br /> |
| `semiSyncEnabled` _boolean_ | SemiSyncEnabled determines whether semi-synchronous replication is enabled.<br />Semi-synchronous replication requires that at least one replica should have sent an ACK to the primary node<br />before committing the transaction back to the client.<br />See: https://mariadb.com/docs/server/ha-and-performance/standard-replication/semisynchronous-replication<br />It is enabled by default |  | Optional: \{\} <br /> |
| `semiSyncAckTimeout` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#duration-v1-meta)_ | SemiSyncAckTimeout for the replica to acknowledge transactions to the primary.<br />It requires semi-synchronous replication to be enabled.<br />See: https://mariadb.com/docs/server/ha-and-performance/standard-replication/semisynchronous-replication#rpl_semi_sync_master_timeout |  | Optional: \{\} <br /> |
| `semiSyncWaitPoint` _[WaitPoint](#waitpoint)_ | SemiSyncWaitPoint determines whether the transaction should wait for an ACK after having synced the binlog (AfterSync)<br />or after having committed to the storage engine (AfterCommit, the default).<br />It requires semi-synchronous replication to be enabled.<br />See: https://mariadb.com/kb/en/semisynchronous-replication/#rpl_semi_sync_master_wait_point. |  | Enum: [AfterSync AfterCommit] <br />Optional: \{\} <br /> |
| `semiSyncWaitNoSlave` _boolean_ | SemiSyncWaitNoSlave determines whether the primary waits for the semi-synchronous ACK timeout to expire when it has<br />no semi-synchronous replicas connected. Disabling it makes it fall back to asynchronous commit immediately instead of<br />stalling for the whole semiSyncAckTimeout.<br />It requires semi-synchronous replication to be enabled.<br />It is enabled by default by the server.<br />See: https://mariadb.com/docs/server/ha-and-performance/standard-replication/semisynchronous-replication#rpl_semi_sync_master_wait_no_slave |  | Optional: \{\} <br /> |
| `semiSyncBootAsReplica` _boolean_ | SemiSyncBootAsReplica determines whether a node boots read-only and with primary-side semi-synchronous replication<br />disabled, so that it is never writable while it is unable to require a replica acknowledgement.<br />Both read_only and rpl_semi_sync_master_enabled are dynamic global variables that do not survive a restart, so setting<br />this to true renders them as ON and OFF respectively in the configuration file. The operator then enables<br />primary-side semi-synchronous replication in the current primary and hands write traffic back to it, in this order.<br />Setting it to false renders rpl_semi_sync_master_enabled=ON and omits read_only, so every node boots as a writable<br />semi-synchronous primary.<br />See: https://mariadb.com/docs/maxscale/mariadb-maxscale-tutorials/failure-tolerant-replication-and-failover#enable-semi-synchronous-replication<br />It requires semi-synchronous replication to be enabled.<br />It is disabled by default. |  | Optional: \{\} <br /> |
| `syncBinlog` _integer_ | SyncBinlog indicates after how many events the binary log is synchronized to the disk.<br />See: https://mariadb.com/docs/server/ha-and-performance/standard-replication/replication-and-binary-log-system-variables#sync_binlog |  | Optional: \{\} <br /> |
| `initContainer` _[InitContainer](#initcontainer)_ | InitContainer is an init container that runs in the MariaDB Pod and co-operates with mariadb-operator. |  | Optional: \{\} <br /> |
| `agent` _[Agent](#agent)_ | Agent is a sidecar agent that runs in the MariaDB Pod and co-operates with mariadb-operator. |  | Optional: \{\} <br /> |
| `standaloneProbes` _boolean_ | StandaloneProbes indicates whether to use the default non-HA startup and liveness probes.<br />It is disabled by default |  | Optional: \{\} <br /> |
| `enabled` _boolean_ | Enabled is a flag to enable replication. |  | Optional: \{\} <br /> |




#### ReplicationSpec



ReplicationSpec is the replication desired state.



_Appears in:_
- [Replication](#replication)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `primary` _[PrimaryReplication](#primaryreplication)_ | Primary is the replication configuration for the primary node. |  | Optional: \{\} <br /> |
| `replica` _[ReplicaReplication](#replicareplication)_ | ReplicaReplication is the replication configuration for the replica nodes. |  | Optional: \{\} <br /> |
| `gtidStrictMode` _boolean_ | GtidStrictMode determines whether the GTID strict mode is enabled.<br />See: https://mariadb.com/docs/server/ha-and-performance/standard-replication/gtid#gtid_strict_mode.<br />It is enabled by default. |  | Optional: \{\} <br /> |
| `gtidDomainId` _integer_ | GtidDomainID is gtid_domain_id for all of the MariaDB nodes.<br />It is immutable.<br />See: https://mariadb.com/docs/server/ha-and-performance/standard-replication/gtid#gtid_domain_id |  | Optional: \{\} <br /> |
| `serverIdStartIndex` _integer_ | ServerIDStartIndex sets the start index of the MariaDB nodes. Each subsequent replica will increment this by 1.<br />It is immutable.<br />See: https://mariadb.com/docs/server/ha-and-performance/standard-replication/replication-and-binary-log-system-variables#server_id |  | Optional: \{\} <br /> |
| `semiSyncEnabled` _boolean_ | SemiSyncEnabled determines whether semi-synchronous replication is enabled.<br />Semi-synchronous replication requires that at least one replica should have sent an ACK to the primary node<br />before committing the transaction back to the client.<br />See: https://mariadb.com/docs/server/ha-and-performance/standard-replication/semisynchronous-replication<br />It is enabled by default |  | Optional: \{\} <br /> |
| `semiSyncAckTimeout` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#duration-v1-meta)_ | SemiSyncAckTimeout for the replica to acknowledge transactions to the primary.<br />It requires semi-synchronous replication to be enabled.<br />See: https://mariadb.com/docs/server/ha-and-performance/standard-replication/semisynchronous-replication#rpl_semi_sync_master_timeout |  | Optional: \{\} <br /> |
| `semiSyncWaitPoint` _[WaitPoint](#waitpoint)_ | SemiSyncWaitPoint determines whether the transaction should wait for an ACK after having synced the binlog (AfterSync)<br />or after having committed to the storage engine (AfterCommit, the default).<br />It requires semi-synchronous replication to be enabled.<br />See: https://mariadb.com/kb/en/semisynchronous-replication/#rpl_semi_sync_master_wait_point. |  | Enum: [AfterSync AfterCommit] <br />Optional: \{\} <br /> |
| `semiSyncWaitNoSlave` _boolean_ | SemiSyncWaitNoSlave determines whether the primary waits for the semi-synchronous ACK timeout to expire when it has<br />no semi-synchronous replicas connected. Disabling it makes it fall back to asynchronous commit immediately instead of<br />stalling for the whole semiSyncAckTimeout.<br />It requires semi-synchronous replication to be enabled.<br />It is enabled by default by the server.<br />See: https://mariadb.com/docs/server/ha-and-performance/standard-replication/semisynchronous-replication#rpl_semi_sync_master_wait_no_slave |  | Optional: \{\} <br /> |
| `semiSyncBootAsReplica` _boolean_ | SemiSyncBootAsReplica determines whether a node boots read-only and with primary-side semi-synchronous replication<br />disabled, so that it is never writable while it is unable to require a replica acknowledgement.<br />Both read_only and rpl_semi_sync_master_enabled are dynamic global variables that do not survive a restart, so setting<br />this to true renders them as ON and OFF respectively in the configuration file. The operator then enables<br />primary-side semi-synchronous replication in the current primary and hands write traffic back to it, in this order.<br />Setting it to false renders rpl_semi_sync_master_enabled=ON and omits read_only, so every node boots as a writable<br />semi-synchronous primary.<br />See: https://mariadb.com/docs/maxscale/mariadb-maxscale-tutorials/failure-tolerant-replication-and-failover#enable-semi-synchronous-replication<br />It requires semi-synchronous replication to be enabled.<br />It is disabled by default. |  | Optional: \{\} <br /> |
| `syncBinlog` _integer_ | SyncBinlog indicates after how many events the binary log is synchronized to the disk.<br />See: https://mariadb.com/docs/server/ha-and-performance/standard-replication/replication-and-binary-log-system-variables#sync_binlog |  | Optional: \{\} <br /> |
| `initContainer` _[InitContainer](#initcontainer)_ | InitContainer is an init container that runs in the MariaDB Pod and co-operates with mariadb-operator. |  | Optional: \{\} <br /> |
| `agent` _[Agent](#agent)_ | Agent is a sidecar agent that runs in the MariaDB Pod and co-operates with mariadb-operator. |  | Optional: \{\} <br /> |
| `standaloneProbes` _boolean_ | StandaloneProbes indicates whether to use the default non-HA startup and liveness probes.<br />It is disabled by default |  | Optional: \{\} <br /> |


#### ResourceRequirements



Refer to the Kubernetes docs: https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#resourcerequirements-v1-core.



_Appears in:_
- [Agent](#agent)
- [BackupSpec](#backupspec)
- [Container](#container)
- [ContainerTemplate](#containertemplate)
- [Exporter](#exporter)
- [GaleraInitJob](#galerainitjob)
- [GaleraRecoveryJob](#galerarecoveryjob)
- [InitContainer](#initcontainer)
- [Job](#job)
- [JobContainerTemplate](#jobcontainertemplate)
- [MariaDBSpec](#mariadbspec)
- [MaxScaleSpec](#maxscalespec)
- [PhysicalBackupSpec](#physicalbackupspec)
- [RestoreSpec](#restorespec)
- [SqlJobSpec](#sqljobspec)



#### Restore



Restore is the Schema for the restores API. It is used to define restore jobs and its restoration source.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `k8s.mariadb.com/v1alpha1` | | |
| `kind` _string_ | `Restore` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[RestoreSpec](#restorespec)_ |  |  |  |


#### RestoreSource



RestoreSource defines a source for restoring a logical backup.



_Appears in:_
- [RestoreSpec](#restorespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `backupRef` _[LocalObjectReference](#localobjectreference)_ | BackupRef is a reference to a Backup object. It has priority over S3, AzureBlob and Volume. |  | Optional: \{\} <br /> |
| `s3` _[S3](#s3)_ | S3 defines the configuration to restore backups from a S3 compatible storage. It has priority over Volume. |  | Optional: \{\} <br /> |
| `azureBlob` _[AzureBlob](#azureblob)_ | AzureBlob defines the configuration to restore backups from a AzureBlob compatible storage. It has priority over Volume. |  | Optional: \{\} <br /> |
| `volume` _[StorageVolumeSource](#storagevolumesource)_ | Volume is a Kubernetes Volume object that contains a backup. |  | Optional: \{\} <br /> |
| `targetRecoveryTime` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#time-v1-meta)_ | TargetRecoveryTime is a RFC3339 (1970-01-01T00:00:00Z) date and time that defines the point in time recovery objective.<br />It is used to determine the closest restoration source in time. |  | Optional: \{\} <br /> |
| `stagingStorage` _[StagingStorage](#stagingstorage)_ | StagingStorage defines the temporary storage used to keep external backups (i.e. S3 or AzureBlob) while they are being processed.<br />It defaults to an emptyDir volume, meaning that the backups will be temporarily stored in the node where the Restore Job is scheduled. |  | Optional: \{\} <br /> |


#### RestoreSpec



RestoreSpec defines the desired state of restore



_Appears in:_
- [Restore](#restore)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `args` _string array_ | Args to be used in the Container. |  | Optional: \{\} <br /> |
| `resources` _[ResourceRequirements](#resourcerequirements)_ | Resources describes the compute resource requirements. |  | Optional: \{\} <br /> |
| `securityContext` _[SecurityContext](#securitycontext)_ | SecurityContext holds security configuration that will be applied to a container. |  | Optional: \{\} <br /> |
| `podMetadata` _[Metadata](#metadata)_ | PodMetadata defines extra metadata for the Pod. |  | Optional: \{\} <br /> |
| `imagePullSecrets` _[LocalObjectReference](#localobjectreference) array_ | ImagePullSecrets is the list of pull Secrets to be used to pull the image. |  | Optional: \{\} <br /> |
| `podSecurityContext` _[PodSecurityContext](#podsecuritycontext)_ | SecurityContext holds pod-level security attributes and common container settings. |  | Optional: \{\} <br /> |
| `serviceAccountName` _string_ | ServiceAccountName is the name of the ServiceAccount to be used by the Pods. |  | Optional: \{\} <br /> |
| `affinity` _[AffinityConfig](#affinityconfig)_ | Affinity to be used in the Pod. |  | Optional: \{\} <br /> |
| `nodeSelector` _object (keys:string, values:string)_ | NodeSelector to be used in the Pod. |  | Optional: \{\} <br /> |
| `tolerations` _[Toleration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#toleration-v1-core) array_ | Tolerations to be used in the Pod. |  | Optional: \{\} <br /> |
| `priorityClassName` _string_ | PriorityClassName to be used in the Pod. |  | Optional: \{\} <br /> |
| `backupRef` _[LocalObjectReference](#localobjectreference)_ | BackupRef is a reference to a Backup object. It has priority over S3, AzureBlob and Volume. |  | Optional: \{\} <br /> |
| `s3` _[S3](#s3)_ | S3 defines the configuration to restore backups from a S3 compatible storage. It has priority over Volume. |  | Optional: \{\} <br /> |
| `azureBlob` _[AzureBlob](#azureblob)_ | AzureBlob defines the configuration to restore backups from a AzureBlob compatible storage. It has priority over Volume. |  | Optional: \{\} <br /> |
| `volume` _[StorageVolumeSource](#storagevolumesource)_ | Volume is a Kubernetes Volume object that contains a backup. |  | Optional: \{\} <br /> |
| `targetRecoveryTime` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#time-v1-meta)_ | TargetRecoveryTime is a RFC3339 (1970-01-01T00:00:00Z) date and time that defines the point in time recovery objective.<br />It is used to determine the closest restoration source in time. |  | Optional: \{\} <br /> |
| `stagingStorage` _[StagingStorage](#stagingstorage)_ | StagingStorage defines the temporary storage used to keep external backups (i.e. S3 or AzureBlob) while they are being processed.<br />It defaults to an emptyDir volume, meaning that the backups will be temporarily stored in the node where the Restore Job is scheduled. |  | Optional: \{\} <br /> |
| `mariaDbRef` _[MariaDBRef](#mariadbref)_ | MariaDBRef is a reference to a MariaDB object. |  | Required: \{\} <br /> |
| `database` _string_ | Database defines the logical database to be restored. If not provided, all databases available in the backup are restored.<br />IMPORTANT: The database must previously exist. |  | Optional: \{\} <br /> |
| `logLevel` _string_ | LogLevel to be used n the Backup Job. It defaults to 'info'. | info | Enum: [debug info warn error dpanic panic fatal] <br />Optional: \{\} <br /> |
| `backoffLimit` _integer_ | BackoffLimit defines the maximum number of attempts to successfully perform a Backup. | 5 | Optional: \{\} <br /> |
| `restartPolicy` _[RestartPolicy](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#restartpolicy-v1-core)_ | RestartPolicy to be added to the Backup Job. | OnFailure | Enum: [Always OnFailure Never] <br />Optional: \{\} <br /> |
| `inheritMetadata` _[Metadata](#metadata)_ | InheritMetadata defines the metadata to be inherited by children resources. |  | Optional: \{\} <br /> |


#### S3







_Appears in:_
- [BackupStorage](#backupstorage)
- [BootstrapFrom](#bootstrapfrom)
- [PhysicalBackupStorage](#physicalbackupstorage)
- [PointInTimeRecoveryStorage](#pointintimerecoverystorage)
- [RestoreSource](#restoresource)
- [RestoreSpec](#restorespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `bucket` _string_ | Bucket is the name Name of the bucket to store backups. |  | Required: \{\} <br /> |
| `endpoint` _string_ | Endpoint is the S3 API endpoint without scheme. |  | Required: \{\} <br /> |
| `region` _string_ | Region is the S3 region name to use. |  | Optional: \{\} <br /> |
| `prefix` _string_ | Prefix indicates a folder/subfolder in the bucket. For example: mariadb/ or mariadb/backups. A trailing slash '/' is added if not provided. |  | Optional: \{\} <br /> |
| `accessKeyIdSecretKeyRef` _[SecretKeySelector](#secretkeyselector)_ | AccessKeyIdSecretKeyRef is a reference to a Secret key containing the S3 access key id. |  | Optional: \{\} <br /> |
| `secretAccessKeySecretKeyRef` _[SecretKeySelector](#secretkeyselector)_ | AccessKeyIdSecretKeyRef is a reference to a Secret key containing the S3 secret key. |  | Optional: \{\} <br /> |
| `sessionTokenSecretKeyRef` _[SecretKeySelector](#secretkeyselector)_ | SessionTokenSecretKeyRef is a reference to a Secret key containing the S3 session token. |  | Optional: \{\} <br /> |
| `tls` _[TLSConfig](#tlsconfig)_ | TLS provides the configuration required to establish TLS connections with S3. |  | Optional: \{\} <br /> |
| `ssec` _[SSECConfig](#ssecconfig)_ | SSEC is a reference to a Secret containing the SSE-C (Server-Side Encryption with Customer-Provided Keys) key.<br />The secret must contain a 32-byte key (256 bits) in the specified key.<br />This enables server-side encryption where you provide and manage the encryption key. |  | Optional: \{\} <br /> |
| `sse` _[SSEConfig](#sseconfig)_ | SSE requests S3 managed server-side encryption (SSE-S3 or SSE-KMS) when uploading objects.<br />It cannot be combined with SSEC. |  | Optional: \{\} <br /> |


#### SQLTemplate



SQLTemplate defines a template to customize SQL objects.



_Appears in:_
- [DatabaseSpec](#databasespec)
- [GrantSpec](#grantspec)
- [UserSpec](#userspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `requeueInterval` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#duration-v1-meta)_ | RequeueInterval is used to perform requeue reconciliations. |  | Optional: \{\} <br /> |
| `retryInterval` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#duration-v1-meta)_ | RetryInterval is the interval used to perform retries. |  | Optional: \{\} <br /> |
| `cleanupPolicy` _[CleanupPolicy](#cleanuppolicy)_ | CleanupPolicy defines the behavior for cleaning up a SQL resource. |  | Enum: [Skip Delete] <br />Optional: \{\} <br /> |


#### SSECConfig



SSECConfig defines the configuration for SSE-C (Server-Side Encryption with Customer-Provided Keys).



_Appears in:_
- [S3](#s3)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `customerKeySecretKeyRef` _[SecretKeySelector](#secretkeyselector)_ | CustomerKeySecretKeyRef is a reference to a Secret key containing the SSE-C customer-provided encryption key.<br />The key must be a 32-byte (256-bit) key encoded in base64. |  | Required: \{\} <br /> |


#### SSEConfig



SSEConfig defines the configuration for S3 managed server-side encryption.



_Appears in:_
- [S3](#s3)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `type` _[SSEType](#ssetype)_ | Type is the server-side encryption to request: AES256 (SSE-S3) or aws:kms (SSE-KMS). |  | Enum: [AES256 aws:kms] <br />Required: \{\} <br /> |
| `kmsKeyId` _string_ | KMSKeyID is the KMS key to use with aws:kms, as a key ID, key ARN, alias name or alias ARN.<br />When not set, S3 uses the AWS managed key (aws/s3). |  | Optional: \{\} <br /> |


#### SSEType

_Underlying type:_ _string_

SSEType is the type of S3 managed server-side encryption.

_Validation:_
- Enum: [AES256 aws:kms]

_Appears in:_
- [SSEConfig](#sseconfig)

| Field | Description |
| --- | --- |
| `AES256` | SSETypeS3 uses SSE-S3 (Server-Side Encryption with Amazon S3 managed keys).<br /> |
| `aws:kms` | SSETypeKMS uses SSE-KMS (Server-Side Encryption with AWS KMS keys).<br /> |


#### SST

_Underlying type:_ _string_

SST is the Snapshot State Transfer used when new Pods join the cluster.
More info: https://galeracluster.com/library/documentation/sst.html.



_Appears in:_
- [Galera](#galera)
- [GaleraSpec](#galeraspec)

| Field | Description |
| --- | --- |
| `rsync` | SSTRsync is an SST based on rsync.<br /> |
| `mariabackup` | SSTMariaBackup is an SST based on mariabackup. It is the recommended SST.<br /> |
| `mysqldump` | SSTMysqldump is an SST based on mysqldump.<br /> |


#### Schedule



Schedule contains parameters to define a schedule



_Appears in:_
- [BackupSpec](#backupspec)
- [SqlJobSpec](#sqljobspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `cron` _string_ | Cron is a cron expression that defines the schedule. |  | Required: \{\} <br /> |
| `suspend` _boolean_ | Suspend defines whether the schedule is active or not. | false | Optional: \{\} <br /> |


#### SecretKeySelector



Refer to the Kubernetes docs: https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#secretkeyselector-v1-core.



_Appears in:_
- [AzureBlob](#azureblob)
- [ConnectionSpec](#connectionspec)
- [EnvVarSource](#envvarsource)
- [ExternalMariaDBSpec](#externalmariadbspec)
- [GeneratedSecretKeyRef](#generatedsecretkeyref)
- [MariaDBSpec](#mariadbspec)
- [PasswordPlugin](#passwordplugin)
- [S3](#s3)
- [SSECConfig](#ssecconfig)
- [SqlJobSpec](#sqljobspec)
- [TLSConfig](#tlsconfig)
- [UserSpec](#userspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ |  |  | Optional: \{\} <br /> |
| `key` _string_ |  |  |  |


#### SecretTemplate



SecretTemplate defines a template to customize Secret objects.



_Appears in:_
- [ConnectionSpec](#connectionspec)
- [ConnectionTemplate](#connectiontemplate)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `metadata` _[Metadata](#metadata)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `key` _string_ | Key to be used in the Secret. |  | Optional: \{\} <br /> |
| `format` _string_ | Format to be used in the Secret. |  | Optional: \{\} <br /> |
| `usernameKey` _string_ | UsernameKey to be used in the Secret. |  | Optional: \{\} <br /> |
| `passwordKey` _string_ | PasswordKey to be used in the Secret. |  | Optional: \{\} <br /> |
| `hostKey` _string_ | HostKey to be used in the Secret. |  | Optional: \{\} <br /> |
| `portKey` _string_ | PortKey to be used in the Secret. |  | Optional: \{\} <br /> |
| `databaseKey` _string_ | DatabaseKey to be used in the Secret. |  | Optional: \{\} <br /> |


#### SecretVolumeSource



Refer to the Kubernetes docs: https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#secretvolumesource-v1-core.



_Appears in:_
- [MariaDBVolume](#mariadbvolume)
- [MariaDBVolumeSource](#mariadbvolumesource)
- [Volume](#volume)
- [VolumeSource](#volumesource)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `secretName` _string_ |  |  | Optional: \{\} <br /> |
| `defaultMode` _integer_ |  |  | Optional: \{\} <br /> |


#### SecurityContext



Refer to the Kubernetes docs: https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#securitycontext-v1-core.



_Appears in:_
- [Agent](#agent)
- [BackupSpec](#backupspec)
- [ContainerTemplate](#containertemplate)
- [Exporter](#exporter)
- [InitContainer](#initcontainer)
- [JobContainerTemplate](#jobcontainertemplate)
- [MariaDBSpec](#mariadbspec)
- [MaxScaleSpec](#maxscalespec)
- [PhysicalBackupSpec](#physicalbackupspec)
- [RestoreSpec](#restorespec)
- [SqlJobSpec](#sqljobspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `capabilities` _[Capabilities](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#capabilities-v1-core)_ |  |  | Optional: \{\} <br /> |
| `privileged` _boolean_ |  |  | Optional: \{\} <br /> |
| `runAsUser` _integer_ |  |  | Optional: \{\} <br /> |
| `runAsGroup` _integer_ |  |  | Optional: \{\} <br /> |
| `runAsNonRoot` _boolean_ |  |  | Optional: \{\} <br /> |
| `readOnlyRootFilesystem` _boolean_ |  |  | Optional: \{\} <br /> |
| `allowPrivilegeEscalation` _boolean_ |  |  | Optional: \{\} <br /> |


#### ServiceMonitor



ServiceMonitor defines a prometheus ServiceMonitor object.



_Appears in:_
- [MariadbMetrics](#mariadbmetrics)
- [MaxScaleMetrics](#maxscalemetrics)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | Enabled is a flag to enable the ServiceMonitor creation. It defaults to true when metrics are enabled.<br />When disabled, the exporter is still deployed, but no ServiceMonitor is created,<br />and the ServiceMonitor CRD is no longer required to be installed in the cluster. |  | Optional: \{\} <br /> |
| `prometheusRelease` _string_ | PrometheusRelease is the release label to add to the ServiceMonitor object. |  | Optional: \{\} <br /> |
| `jobLabel` _string_ | JobLabel to add to the ServiceMonitor object. |  | Optional: \{\} <br /> |
| `interval` _string_ | Interval for scraping metrics. |  | Optional: \{\} <br /> |
| `scrapeTimeout` _string_ | ScrapeTimeout defines the timeout for scraping metrics. |  | Optional: \{\} <br /> |


#### ServicePort



Refer to the Kubernetes docs: https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#serviceport-v1-core



_Appears in:_
- [MariaDBSpec](#mariadbspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ |  |  |  |
| `port` _integer_ |  |  |  |


#### ServiceRouter

_Underlying type:_ _string_

ServiceRouter defines the type of service router.



_Appears in:_
- [MaxScaleService](#maxscaleservice)

| Field | Description |
| --- | --- |
| `readwritesplit` | ServiceRouterReadWriteSplit splits the load based on the queries. Write queries are performed on master and read queries on the replicas.<br /> |
| `readconnroute` | ServiceRouterReadConnRoute splits the load based on the connections. Each connection is assigned to a server.<br /> |


#### ServiceTemplate



ServiceTemplate defines a template to customize Service objects.



_Appears in:_
- [MariaDBSpec](#mariadbspec)
- [MaxScaleSpec](#maxscalespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `type` _[ServiceType](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#servicetype-v1-core)_ | Type is the Service type. One of `ClusterIP`, `NodePort` or `LoadBalancer`. If not defined, it defaults to `ClusterIP`. | ClusterIP | Enum: [ClusterIP NodePort LoadBalancer] <br />Optional: \{\} <br /> |
| `metadata` _[Metadata](#metadata)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `loadBalancerIP` _string_ | LoadBalancerIP Service field. |  | Optional: \{\} <br /> |
| `loadBalancerSourceRanges` _string array_ | LoadBalancerSourceRanges Service field. |  | Optional: \{\} <br /> |
| `externalTrafficPolicy` _[ServiceExternalTrafficPolicy](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#serviceexternaltrafficpolicy-v1-core)_ | ExternalTrafficPolicy Service field. |  | Optional: \{\} <br /> |
| `sessionAffinity` _[ServiceAffinity](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#serviceaffinity-v1-core)_ | SessionAffinity Service field. |  | Optional: \{\} <br /> |
| `allocateLoadBalancerNodePorts` _boolean_ | AllocateLoadBalancerNodePorts Service field. |  | Optional: \{\} <br /> |
| `loadBalancerClass` _string_ | LoadBalancerClass Service field. |  | Optional: \{\} <br /> |


#### SleepAction



Refer to the Kubernetes docs: https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#sleepaction-v1-core



_Appears in:_
- [LifecycleHandler](#lifecyclehandler)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `seconds` _integer_ |  |  | Optional: \{\} <br /> |


#### SqlJob



SqlJob is the Schema for the sqljobs API. It is used to run sql scripts as jobs.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `k8s.mariadb.com/v1alpha1` | | |
| `kind` _string_ | `SqlJob` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[SqlJobSpec](#sqljobspec)_ |  |  |  |


#### SqlJobSpec



SqlJobSpec defines the desired state of SqlJob



_Appears in:_
- [SqlJob](#sqljob)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `args` _string array_ | Args to be used in the Container. |  | Optional: \{\} <br /> |
| `resources` _[ResourceRequirements](#resourcerequirements)_ | Resources describes the compute resource requirements. |  | Optional: \{\} <br /> |
| `securityContext` _[SecurityContext](#securitycontext)_ | SecurityContext holds security configuration that will be applied to a container. |  | Optional: \{\} <br /> |
| `podMetadata` _[Metadata](#metadata)_ | PodMetadata defines extra metadata for the Pod. |  | Optional: \{\} <br /> |
| `imagePullSecrets` _[LocalObjectReference](#localobjectreference) array_ | ImagePullSecrets is the list of pull Secrets to be used to pull the image. |  | Optional: \{\} <br /> |
| `podSecurityContext` _[PodSecurityContext](#podsecuritycontext)_ | SecurityContext holds pod-level security attributes and common container settings. |  | Optional: \{\} <br /> |
| `serviceAccountName` _string_ | ServiceAccountName is the name of the ServiceAccount to be used by the Pods. |  | Optional: \{\} <br /> |
| `affinity` _[AffinityConfig](#affinityconfig)_ | Affinity to be used in the Pod. |  | Optional: \{\} <br /> |
| `nodeSelector` _object (keys:string, values:string)_ | NodeSelector to be used in the Pod. |  | Optional: \{\} <br /> |
| `tolerations` _[Toleration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#toleration-v1-core) array_ | Tolerations to be used in the Pod. |  | Optional: \{\} <br /> |
| `priorityClassName` _string_ | PriorityClassName to be used in the Pod. |  | Optional: \{\} <br /> |
| `successfulJobsHistoryLimit` _integer_ | SuccessfulJobsHistoryLimit defines the maximum number of successful Jobs to be displayed. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `failedJobsHistoryLimit` _integer_ | FailedJobsHistoryLimit defines the maximum number of failed Jobs to be displayed. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `timeZone` _string_ | TimeZone defines the timezone associated with the cron expression. |  | Optional: \{\} <br /> |
| `mariaDbRef` _[MariaDBRef](#mariadbref)_ | MariaDBRef is a reference to a MariaDB object. |  | Required: \{\} <br /> |
| `schedule` _[Schedule](#schedule)_ | Schedule defines when the SqlJob will be executed. |  | Optional: \{\} <br /> |
| `username` _string_ | Username to be impersonated when executing the SqlJob. |  | Required: \{\} <br /> |
| `passwordSecretKeyRef` _[SecretKeySelector](#secretkeyselector)_ | UserPasswordSecretKeyRef is a reference to the impersonated user's password to be used when executing the SqlJob. |  | Required: \{\} <br /> |
| `tlsCASecretRef` _[LocalObjectReference](#localobjectreference)_ | TLSCACertSecretRef is a reference toa CA Secret used to establish trust when executing the SqlJob.<br />If not provided, the CA bundle provided by the referred MariaDB is used. |  | Optional: \{\} <br /> |
| `tlsClientCertSecretRef` _[LocalObjectReference](#localobjectreference)_ | TLSClientCertSecretRef is a reference to a Kubernetes TLS Secret used as authentication when executing the SqlJob.<br />If not provided, the client certificate provided by the referred MariaDB is used. |  | Optional: \{\} <br /> |
| `database` _string_ | Username to be used when executing the SqlJob. |  | Optional: \{\} <br /> |
| `dependsOn` _[LocalObjectReference](#localobjectreference) array_ | DependsOn defines dependencies with other SqlJob objectecs. |  | Optional: \{\} <br /> |
| `sql` _string_ | Sql is the script to be executed by the SqlJob. |  | Optional: \{\} <br /> |
| `sqlConfigMapKeyRef` _[ConfigMapKeySelector](#configmapkeyselector)_ | SqlConfigMapKeyRef is a reference to a ConfigMap containing the Sql script.<br />It is defaulted to a ConfigMap with the contents of the Sql field. |  | Optional: \{\} <br /> |
| `backoffLimit` _integer_ | BackoffLimit defines the maximum number of attempts to successfully execute a SqlJob. | 5 | Optional: \{\} <br /> |
| `restartPolicy` _[RestartPolicy](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#restartpolicy-v1-core)_ | RestartPolicy to be added to the SqlJob Pod. | OnFailure | Enum: [Always OnFailure Never] <br />Optional: \{\} <br /> |
| `inheritMetadata` _[Metadata](#metadata)_ | InheritMetadata defines the metadata to be inherited by children resources. |  | Optional: \{\} <br /> |


#### StagingStorage



StagingStorage defines the temporary storage used to keep external backups (i.e. S3) while they are being processed.



_Appears in:_
- [BackupSpec](#backupspec)
- [BootstrapFrom](#bootstrapfrom)
- [PhysicalBackupSpec](#physicalbackupspec)
- [RestoreSource](#restoresource)
- [RestoreSpec](#restorespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `persistentVolumeClaim` _[PersistentVolumeClaimSpec](#persistentvolumeclaimspec)_ | PersistentVolumeClaim is a Kubernetes PVC specification. |  | Optional: \{\} <br /> |
| `volume` _[StorageVolumeSource](#storagevolumesource)_ | Volume is a Kubernetes volume specification. |  | Optional: \{\} <br /> |


#### StatefulSetPersistentVolumeClaimRetentionPolicy



StatefulSetPersistentVolumeClaimRetentionPolicy describes the lifecycle of PVCs created from volumeClaimTemplates.
Refer to the Kubernetes docs: https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#statefulsetpersistentvolumeclaimretentionpolicy-v1-apps.



_Appears in:_
- [Storage](#storage)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `whenDeleted` _[PersistentVolumeClaimRetentionPolicyType](#persistentvolumeclaimretentionpolicytype)_ |  |  | Optional: \{\} <br /> |
| `whenScaled` _[PersistentVolumeClaimRetentionPolicyType](#persistentvolumeclaimretentionpolicytype)_ |  |  | Optional: \{\} <br /> |


#### Storage



Storage defines the storage options to be used for provisioning the PVCs mounted by MariaDB.



_Appears in:_
- [MariaDBSpec](#mariadbspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `ephemeral` _boolean_ | Ephemeral indicates whether to use ephemeral storage in the PVCs. It is only compatible with non HA MariaDBs. |  | Optional: \{\} <br /> |
| `size` _[Quantity](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#quantity-resource-api)_ | Size of the PVCs to be mounted by MariaDB. Required if not provided in 'VolumeClaimTemplate'. It supersedes the storage size specified in 'VolumeClaimTemplate'. |  | Optional: \{\} <br /> |
| `storageClassName` _string_ | StorageClassName to be used to provision the PVCS. It supersedes the 'StorageClassName' specified in 'VolumeClaimTemplate'.<br />If not provided, the default 'StorageClass' configured in the cluster is used. |  | Optional: \{\} <br /> |
| `resizeInUseVolumes` _boolean_ | ResizeInUseVolumes indicates whether the PVCs can be resized. The 'StorageClassName' used should have 'allowVolumeExpansion' set to 'true' to allow resizing.<br />It defaults to true. |  | Optional: \{\} <br /> |
| `waitForVolumeResize` _boolean_ | WaitForVolumeResize indicates whether to wait for the PVCs to be resized before marking the MariaDB object as ready. This will block other operations such as cluster recovery while the resize is in progress.<br />It defaults to true. |  | Optional: \{\} <br /> |
| `volumeClaimTemplate` _[VolumeClaimTemplate](#volumeclaimtemplate)_ | VolumeClaimTemplate provides a template to define the PVCs. |  | Optional: \{\} <br /> |
| `pvcRetentionPolicy` _[StatefulSetPersistentVolumeClaimRetentionPolicy](#statefulsetpersistentvolumeclaimretentionpolicy)_ | PersistentVolumeClaimRetentionPolicy describes the lifecycle of PVCs created from volumeClaimTemplates.<br />By default, all persistent volume claims are created as needed and retained until manually deleted.<br />This policy allows the lifecycle to be altered, for example by deleting PVCs when their statefulset is deleted,<br />or when their pod is scaled down. |  | Optional: \{\} <br /> |


#### StorageVolumeSource



Refer to the Kubernetes docs: https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#volume-v1-core.



_Appears in:_
- [BackupStorage](#backupstorage)
- [BootstrapFrom](#bootstrapfrom)
- [MariaDBVolume](#mariadbvolume)
- [MariaDBVolumeSource](#mariadbvolumesource)
- [PhysicalBackupStorage](#physicalbackupstorage)
- [RestoreSource](#restoresource)
- [RestoreSpec](#restorespec)
- [StagingStorage](#stagingstorage)
- [Volume](#volume)
- [VolumeSource](#volumesource)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `emptyDir` _[EmptyDirVolumeSource](#emptydirvolumesource)_ |  |  | Optional: \{\} <br /> |
| `nfs` _[NFSVolumeSource](#nfsvolumesource)_ |  |  | Optional: \{\} <br /> |
| `csi` _[CSIVolumeSource](#csivolumesource)_ |  |  | Optional: \{\} <br /> |
| `hostPath` _[HostPathVolumeSource](#hostpathvolumesource)_ |  |  | Optional: \{\} <br /> |
| `persistentVolumeClaim` _[PersistentVolumeClaimVolumeSource](#persistentvolumeclaimvolumesource)_ |  |  | Optional: \{\} <br /> |


#### SuspendTemplate



SuspendTemplate indicates whether the current resource should be suspended or not.



_Appears in:_
- [MariaDBSpec](#mariadbspec)
- [MaxScaleListener](#maxscalelistener)
- [MaxScaleMonitor](#maxscalemonitor)
- [MaxScaleService](#maxscaleservice)
- [MaxScaleSpec](#maxscalespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `suspend` _boolean_ | Suspend indicates whether the current resource should be suspended or not.<br />This can be useful for maintenance, as disabling the reconciliation prevents the operator from interfering with user operations during maintenance activities. | false | Optional: \{\} <br /> |


#### TCPSocketAction



Refer to the Kubernetes docs: https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#tcpsocketaction-v1-core.



_Appears in:_
- [Probe](#probe)
- [ProbeHandler](#probehandler)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `port` _[IntOrString](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#intorstring-intstr-util)_ |  |  |  |
| `host` _string_ |  |  | Optional: \{\} <br /> |


#### TLS



TLS defines the PKI to be used with MariaDB.



_Appears in:_
- [ExternalTLS](#externaltls)
- [MariaDBSpec](#mariadbspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | Enabled indicates whether TLS is enabled, determining if certificates should be issued and mounted to the MariaDB instance.<br />It is enabled by default. |  | Optional: \{\} <br /> |
| `required` _boolean_ | Required specifies whether TLS must be enforced for all connections.<br />User TLS requirements take precedence over this.<br />It disabled by default. |  | Optional: \{\} <br /> |
| `serverCASecretRef` _[LocalObjectReference](#localobjectreference)_ | ServerCASecretRef is a reference to a Secret containing the server certificate authority keypair. It is used to establish trust and issue server certificates.<br />One of:<br />- Secret containing both the 'ca.crt' and 'ca.key' keys. This allows you to bring your own CA to Kubernetes to issue certificates.<br />- Secret containing only the 'ca.crt' in order to establish trust. In this case, either serverCertSecretRef or serverCertIssuerRef must be provided.<br />If not provided, a self-signed CA will be provisioned to issue the server certificate. |  | Optional: \{\} <br /> |
| `serverCertSecretRef` _[LocalObjectReference](#localobjectreference)_ | ServerCertSecretRef is a reference to a TLS Secret containing the server certificate.<br />It is mutually exclusive with serverCertIssuerRef. |  | Optional: \{\} <br /> |
| `serverCertIssuerRef` _[IssuerReference](#issuerreference)_ | ServerCertIssuerRef is a reference to a cert-manager issuer object used to issue the server certificate. cert-manager must be installed previously in the cluster.<br />It is mutually exclusive with serverCertSecretRef.<br />By default, the Secret field 'ca.crt' provisioned by cert-manager will be added to the trust chain. A custom trust bundle may be specified via serverCASecretRef. |  | Optional: \{\} <br /> |
| `clientCASecretRef` _[LocalObjectReference](#localobjectreference)_ | ClientCASecretRef is a reference to a Secret containing the client certificate authority keypair. It is used to establish trust and issue client certificates.<br />One of:<br />- Secret containing both the 'ca.crt' and 'ca.key' keys. This allows you to bring your own CA to Kubernetes to issue certificates.<br />- Secret containing only the 'ca.crt' in order to establish trust. In this case, either clientCertSecretRef or clientCertIssuerRef fields must be provided.<br />If not provided, a self-signed CA will be provisioned to issue the client certificate. |  | Optional: \{\} <br /> |
| `clientCertSecretRef` _[LocalObjectReference](#localobjectreference)_ | ClientCertSecretRef is a reference to a TLS Secret containing the client certificate.<br />It is mutually exclusive with clientCertIssuerRef. |  | Optional: \{\} <br /> |
| `clientCertIssuerRef` _[IssuerReference](#issuerreference)_ | ClientCertIssuerRef is a reference to a cert-manager issuer object used to issue the client certificate. cert-manager must be installed previously in the cluster.<br />It is mutually exclusive with clientCertSecretRef.<br />By default, the Secret field 'ca.crt' provisioned by cert-manager will be added to the trust chain. A custom trust bundle may be specified via clientCASecretRef. |  | Optional: \{\} <br /> |
| `galeraSSTEnabled` _boolean_ | GaleraSSTEnabled determines whether Galera SST connections should use TLS.<br />It disabled by default. |  | Optional: \{\} <br /> |
| `serverCertAdditionalNames` _string array_ | ServerCertAdditionalNames is a list of additional certificate common names |  | Optional: \{\} <br /> |


#### TLSConfig







_Appears in:_
- [AzureBlob](#azureblob)
- [S3](#s3)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | Enabled is a flag to enable TLS. |  | Optional: \{\} <br /> |
| `caSecretKeyRef` _[SecretKeySelector](#secretkeyselector)_ | CASecretKeyRef is a reference to a Secret key containing a CA bundle in PEM format used to establish TLS connections with S3.<br />By default, the system trust chain will be used, but you can use this field to add more CAs to the bundle. |  | Optional: \{\} <br /> |


#### TLSRequirements



TLSRequirements specifies TLS requirements for the user to connect. See: https://mariadb.com/kb/en/securing-connections-for-client-and-server/#requiring-tls.



_Appears in:_
- [UserSpec](#userspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `ssl` _boolean_ | SSL indicates that the user must connect via TLS. |  | Optional: \{\} <br /> |
| `x509` _boolean_ | X509 indicates that the user must provide a valid x509 certificate to connect. |  | Optional: \{\} <br /> |
| `issuer` _string_ | Issuer indicates that the TLS certificate provided by the user must be issued by a specific issuer. |  | Optional: \{\} <br /> |
| `subject` _string_ | Subject indicates that the TLS certificate provided by the user must have a specific subject. |  | Optional: \{\} <br /> |




#### TopologySpreadConstraint



Refer to the Kubernetes docs: https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#topologyspreadconstraint-v1-core.



_Appears in:_
- [MariaDBPodTemplate](#mariadbpodtemplate)
- [MariaDBSpec](#mariadbspec)
- [MaxScalePodTemplate](#maxscalepodtemplate)
- [MaxScaleSpec](#maxscalespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `maxSkew` _integer_ |  |  |  |
| `topologyKey` _string_ |  |  |  |
| `whenUnsatisfiable` _[UnsatisfiableConstraintAction](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#unsatisfiableconstraintaction-v1-core)_ |  |  |  |
| `labelSelector` _[LabelSelector](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#labelselector-v1-meta)_ |  |  | Optional: \{\} <br /> |
| `minDomains` _integer_ |  |  | Optional: \{\} <br /> |
| `nodeAffinityPolicy` _[NodeInclusionPolicy](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#nodeinclusionpolicy-v1-core)_ |  |  | Optional: \{\} <br /> |
| `nodeTaintsPolicy` _[NodeInclusionPolicy](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#nodeinclusionpolicy-v1-core)_ |  |  | Optional: \{\} <br /> |
| `matchLabelKeys` _string array_ |  |  | Optional: \{\} <br /> |


#### TypedLocalObjectReference



TypedLocalObjectReference is a reference to a specific object type.



_Appears in:_
- [BootstrapFrom](#bootstrapfrom)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name of the referent. |  | Optional: \{\} <br /> |
| `kind` _string_ | Kind of the referent. |  | Optional: \{\} <br /> |


#### UpdateStrategy



UpdateStrategy defines how a MariaDB resource is updated.



_Appears in:_
- [MariaDBSpec](#mariadbspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `type` _[UpdateType](#updatetype)_ | Type defines the type of updates. One of `ReplicasFirstPrimaryLast`, `RollingUpdate` or `OnDelete`. If not defined, it defaults to `ReplicasFirstPrimaryLast`. | ReplicasFirstPrimaryLast | Enum: [ReplicasFirstPrimaryLast RollingUpdate OnDelete Never] <br />Optional: \{\} <br /> |
| `rollingUpdate` _[RollingUpdateStatefulSetStrategy](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#rollingupdatestatefulsetstrategy-v1-apps)_ | RollingUpdate defines parameters for the RollingUpdate type. |  | Optional: \{\} <br /> |
| `autoUpdateDataPlane` _boolean_ | AutoUpdateDataPlane indicates whether the Galera data-plane version (agent and init containers) should be automatically updated based on the operator version. It defaults to false.<br />Updating the operator will trigger updates on all the MariaDB instances that have this flag set to true. Thus, it is recommended to progressively set this flag after having updated the operator. |  | Optional: \{\} <br /> |
| `mariadbAutoUpgradeEnabled` _boolean_ | MariaDBAutoUpgradeEnabled indicates whether the official `mariadb` image entrypoint should run `mariadb-upgrade` on start, by setting `MARIADB_AUTO_UPGRADE=true` in the `mariadb` container env. It defaults to false.<br />Set this to true before bumping `spec.image` to a new major version, so that the server schema is migrated when the Pods roll. Leaving it set afterwards is safe: `mariadb-upgrade` is a no-op when there is nothing to migrate. |  | Optional: \{\} <br /> |


#### UpdateType

_Underlying type:_ _string_

UpdateType defines the type of update for a MariaDB resource.



_Appears in:_
- [UpdateStrategy](#updatestrategy)

| Field | Description |
| --- | --- |
| `ReplicasFirstPrimaryLast` | ReplicasFirstPrimaryLastUpdateType indicates that the update will be applied to all replica Pods first and later on to the primary Pod.<br />The updates are applied one by one waiting until each Pod passes the readiness probe<br />i.e. the Pod gets synced and it is ready to receive traffic.<br /> |
| `RollingUpdate` | RollingUpdateUpdateType indicates that the update will be applied by the StatefulSet controller using the RollingUpdate strategy.<br />This strategy is unaware of the roles that the Pod have (primary or replica) and it will<br />perform the update following the StatefulSet ordinal, from higher to lower.<br /> |
| `OnDelete` | OnDeleteUpdateType indicates that the update will be applied by the StatefulSet controller using the OnDelete strategy.<br />The update will be done when the Pods get manually deleted by the user.<br /> |
| `Never` | NeverUpdateType indicates that the StatefulSet will never be updated.<br />This can be used to roll out updates progressively to a fleet of instances.<br /> |


#### User



User is the Schema for the users API.  It is used to define grants as if you were running a 'CREATE USER' statement.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `k8s.mariadb.com/v1alpha1` | | |
| `kind` _string_ | `User` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[UserSpec](#userspec)_ |  |  |  |


#### UserClientCertificate



UserClientCertificate configures whether the operator issues a dedicated TLS client certificate for a User.



_Appears in:_
- [UserSpec](#userspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | Enabled determines whether the operator issues a TLS client certificate for this User, signed by the same<br />CA used by the referenced MariaDB (spec.tls.clientCASecretRef / spec.tls.clientCertIssuerRef, or the<br />operator-managed CA otherwise). It requires the referenced MariaDB to have TLS enabled (spec.tls.enabled: true).<br />It is disabled by default. |  | Optional: \{\} <br /> |


#### UserSpec



UserSpec defines the desired state of User



_Appears in:_
- [User](#user)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `requeueInterval` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#duration-v1-meta)_ | RequeueInterval is used to perform requeue reconciliations. |  | Optional: \{\} <br /> |
| `retryInterval` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#duration-v1-meta)_ | RetryInterval is the interval used to perform retries. |  | Optional: \{\} <br /> |
| `cleanupPolicy` _[CleanupPolicy](#cleanuppolicy)_ | CleanupPolicy defines the behavior for cleaning up a SQL resource. |  | Enum: [Skip Delete] <br />Optional: \{\} <br /> |
| `mariaDbRef` _[MariaDBRef](#mariadbref)_ | MariaDBRef is a reference to a MariaDB object. |  | Required: \{\} <br /> |
| `passwordSecretKeyRef` _[SecretKeySelector](#secretkeyselector)_ | PasswordSecretKeyRef is a reference to the password to be used by the User.<br />If not provided, the account will be locked and the password will expire.<br />If the referred Secret is labeled with "k8s.mariadb.com/watch", updates may be performed to the Secret in order to update the password. |  | Optional: \{\} <br /> |
| `passwordHashSecretKeyRef` _[SecretKeySelector](#secretkeyselector)_ | PasswordHashSecretKeyRef is a reference to the password hash to be used by the User.<br />If the referred Secret is labeled with "k8s.mariadb.com/watch", updates may be performed to the Secret in order to update the password hash. |  | Optional: \{\} <br /> |
| `passwordPlugin` _[PasswordPlugin](#passwordplugin)_ | PasswordPlugin is a reference to the password plugin and arguments to be used by the User. |  | Optional: \{\} <br /> |
| `require` _[TLSRequirements](#tlsrequirements)_ | Require specifies TLS requirements for the user to connect. See: https://mariadb.com/kb/en/securing-connections-for-client-and-server/#requiring-tls. |  | Optional: \{\} <br /> |
| `clientCertificate` _[UserClientCertificate](#userclientcertificate)_ | ClientCertificate configures whether the operator issues a dedicated TLS client certificate for this User. |  | Optional: \{\} <br /> |
| `maxUserConnections` _integer_ | MaxUserConnections defines the maximum number of simultaneous connections that the User can establish. | 10 | Optional: \{\} <br /> |
| `name` _string_ | Name overrides the default name provided by metadata.name. |  | MaxLength: 80 <br />Optional: \{\} <br /> |
| `host` _string_ | Host related to the User. |  | MaxLength: 255 <br />Optional: \{\} <br /> |


#### Volume



Refer to the Kubernetes docs: https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#volume-v1-core.



_Appears in:_
- [MaxScalePodTemplate](#maxscalepodtemplate)
- [MaxScaleSpec](#maxscalespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ |  |  |  |
| `emptyDir` _[EmptyDirVolumeSource](#emptydirvolumesource)_ |  |  | Optional: \{\} <br /> |
| `nfs` _[NFSVolumeSource](#nfsvolumesource)_ |  |  | Optional: \{\} <br /> |
| `csi` _[CSIVolumeSource](#csivolumesource)_ |  |  | Optional: \{\} <br /> |
| `hostPath` _[HostPathVolumeSource](#hostpathvolumesource)_ |  |  | Optional: \{\} <br /> |
| `persistentVolumeClaim` _[PersistentVolumeClaimVolumeSource](#persistentvolumeclaimvolumesource)_ |  |  | Optional: \{\} <br /> |
| `secret` _[SecretVolumeSource](#secretvolumesource)_ |  |  | Optional: \{\} <br /> |
| `configMap` _[ConfigMapVolumeSource](#configmapvolumesource)_ |  |  | Optional: \{\} <br /> |


#### VolumeClaimTemplate



VolumeClaimTemplate defines a template to customize PVC objects.



_Appears in:_
- [EphemeralVolumeSource](#ephemeralvolumesource)
- [GaleraConfig](#galeraconfig)
- [MaxScaleConfig](#maxscaleconfig)
- [Storage](#storage)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `accessModes` _[PersistentVolumeAccessMode](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#persistentvolumeaccessmode-v1-core) array_ |  |  | Optional: \{\} <br /> |
| `selector` _[LabelSelector](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#labelselector-v1-meta)_ |  |  | Optional: \{\} <br /> |
| `resources` _[VolumeResourceRequirements](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#volumeresourcerequirements-v1-core)_ |  |  | Optional: \{\} <br /> |
| `storageClassName` _string_ |  |  | Optional: \{\} <br /> |
| `volumeAttributesClassName` _string_ | VolumeAttributesClassName references a VolumeAttributesClass for the PVC. |  | Optional: \{\} <br /> |
| `metadata` _[Metadata](#metadata)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |


#### VolumeMount



Refer to the Kubernetes docs: https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#volumemount-v1-core.



_Appears in:_
- [Agent](#agent)
- [Container](#container)
- [ContainerTemplate](#containertemplate)
- [InitContainer](#initcontainer)
- [MariaDBSpec](#mariadbspec)
- [MaxScaleSpec](#maxscalespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | This must match the Name of a Volume. |  |  |
| `readOnly` _boolean_ |  |  | Optional: \{\} <br /> |
| `mountPath` _string_ |  |  |  |
| `subPath` _string_ |  |  | Optional: \{\} <br /> |


#### VolumeSource



Refer to the Kubernetes docs: https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#volume-v1-core.



_Appears in:_
- [MariaDBVolume](#mariadbvolume)
- [MariaDBVolumeSource](#mariadbvolumesource)
- [Volume](#volume)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `emptyDir` _[EmptyDirVolumeSource](#emptydirvolumesource)_ |  |  | Optional: \{\} <br /> |
| `nfs` _[NFSVolumeSource](#nfsvolumesource)_ |  |  | Optional: \{\} <br /> |
| `csi` _[CSIVolumeSource](#csivolumesource)_ |  |  | Optional: \{\} <br /> |
| `hostPath` _[HostPathVolumeSource](#hostpathvolumesource)_ |  |  | Optional: \{\} <br /> |
| `persistentVolumeClaim` _[PersistentVolumeClaimVolumeSource](#persistentvolumeclaimvolumesource)_ |  |  | Optional: \{\} <br /> |
| `secret` _[SecretVolumeSource](#secretvolumesource)_ |  |  | Optional: \{\} <br /> |
| `configMap` _[ConfigMapVolumeSource](#configmapvolumesource)_ |  |  | Optional: \{\} <br /> |


#### WaitPoint

_Underlying type:_ _string_

WaitPoint defines whether the transaction should wait for ACK before committing to the storage engine.
More info: https://mariadb.com/kb/en/semisynchronous-replication/#rpl_semi_sync_master_wait_point.



_Appears in:_
- [Replication](#replication)
- [ReplicationSpec](#replicationspec)

| Field | Description |
| --- | --- |
| `AfterSync` | WaitPointAfterSync indicates that the primary waits for the replica ACK before committing the transaction to the storage engine.<br />It trades off performance for consistency.<br /> |
| `AfterCommit` | WaitPointAfterCommit indicates that the primary commits the transaction to the storage engine and waits for the replica ACK afterwards.<br />It trades off consistency for performance.<br /> |


#### WeightedPodAffinityTerm



Refer to the Kubernetes docs: https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#weightedpodaffinityterm-v1-core.



_Appears in:_
- [PodAntiAffinity](#podantiaffinity)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `weight` _integer_ |  |  |  |
| `podAffinityTerm` _[PodAffinityTerm](#podaffinityterm)_ |  |  |  |


