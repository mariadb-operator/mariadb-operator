# Logical backups

## Table of contents
<!-- toc -->
  - [What is a logical backup?](#what-is-a-logical-backup)
  - [Storage types](#storage-types)
  - [`Backup` CR](#backup-cr)
  - [`Restore` CR](#restore-cr)
  - [Bootstrap new `MariaDB` instances](#bootstrap-new-mariadb-instances)
  - [Backup and restore specific databases](#backup-and-restore-specific-databases)
  - [Extra options](#extra-options)
  - [Staging area](#staging-area)
  - [Azure Blob Storage credentials](#azure-blob-storage-credentials)
  - [Important considerations and limitations](#important-considerations-and-limitations)
  - [Migrations using logical backups](#migrations-using-logical-backups)
  - [RustFS reference installation](#rustfs-reference-installation)
  - [Reference](#reference)
  - [Troubleshooting](#troubleshooting)
<!-- /toc -->

## What is a logical backup?

A logical backup is a backup that contains the logical structure of the database, such as tables, indexes, and data, rather than the physical storage format. It is created using [mariadb-dump](https://mariadb.com/docs/server/clients-and-utilities/backup-restore-and-import-clients/mariadb-dump), which generates SQL statements that can be used to recreate the database schema and populate it with data.

Logical backups serve not just as a source of restoration, but also enable data mobility between `MariaDB` instances. These backups are called "logical" because they are independent from the `MariaDB` topology, as they only contain DDLs and `INSERT` statements to populate data.

Although logical backups are a great fit for data mobility and migrations, they are not as efficient as [physical backups](./physical_backup.md) for large databases. For this reason, physical backups are the recommended method for backing up `MariaDB` databases, especially in production environments.

## Storage types

Currently, the following storage types are supported:
- **[S3](../examples/manifests/backup_s3.yaml) compatible storage**: Store backups in a S3 compatible storage, such as [AWS S3](https://aws.amazon.com/s3/) or [RustFS](https://rustfs.com). 
- **[Azure Blob Storage](../examples/manifests/backup_abs.yaml)**: Store backups in an [Azure Blob Storage](https://azure.microsoft.com/en-us/products/storage/blobs) container. See [Azure Blob Storage credentials](#azure-blob-storage-credentials).
- **[PVCs](../examples/manifests/backup.yaml)**: Use the available [StorageClasses](https://kubernetes.io/docs/concepts/storage/storage-classes/) in your Kubernetes cluster to provision a PVC dedicated to store the backup files.
- **[Kubernetes volumes](../examples/manifests/backup_nfs.yaml)**: Use any of the [volume types](https://kubernetes.io/docs/concepts/storage/volumes/#volume-types) supported natively by Kubernetes.

Our recommendation is to store the backups externally in a [S3](../examples/manifests/backup.yaml) compatible storage. [RustFS](https://rustfs.com) makes this incredibly easy, take a look at our [RustFS reference installation](#rustfs-reference-installation) to quickly spin up an instance.

## `Backup` CR

You can take a one-time backup of your `MariaDB` instance by declaring the following resource:

```yaml
apiVersion: k8s.mariadb.com/v1alpha1
kind: Backup
metadata:
  name: backup
spec:
  mariaDbRef:
    name: mariadb
  storage:
    persistentVolumeClaim:
      resources:
        requests:
          storage: 100Mi
      accessModes:
        - ReadWriteOnce
```
This will use the default `StorageClass` to provision a PVC that would hold the backup files, but ideally you should use a S3 compatible storage:

```yaml
apiVersion: k8s.mariadb.com/v1alpha1
kind: Backup
metadata:
  name: backup
spec:
  mariaDbRef:
    name: mariadb
  storage:
    s3:
      bucket: backups
      prefix: mariadb
      endpoint: rustfs-svc.rustfs.svc.cluster.local:9000
      region:  us-east-1
      accessKeyIdSecretKeyRef:
        name: rustfs
        key: access-key-id
      secretAccessKeySecretKeyRef:
        name: rustfs
        key: secret-access-key
      tls:
        enabled: true
        caSecretKeyRef:
          name: rustfs-ca
          key: tls.crt
```
By providing the authentication details and the TLS configuration via references to `Secret` keys, this example will store the backups in a local RustFS instance.

Alternatively you can use dynamic credentials from an EKS Service Account using EKS Pod Identity or IRSA:

```yaml
apiVersion: v1
kind: ServiceAccount
metadata:
  name: mariadb-backup
  annotations:
    eks.amazonaws.com/role-arn: arn:aws:iam::<<account_id>>:role/my-role-irsa
```

```yaml
apiVersion: k8s.mariadb.com/v1alpha1
kind: Backup
metadata:
  name: backup
spec:
  mariaDbRef:
    name: mariadb
  serviceAccountName: mariadb-backup
  storage:
    s3:
      bucket: backups
      prefix: mariadb
      endpoint: s3.us-east-1.amazonaws.com
      region:  us-east-1
      tls:
        enabled: true
```
By leaving out the `accessKeyIdSecretKeyRef` and `secretAccessKeySecretKeyRef` credentials and pointing to the correct `serviceAccountName`, the backup Job will use the dynamic credentials from EKS.

#### Scheduling

To minimize the Recovery Point Objective (RPO) and mitigate the risk of data loss, it is recommended to perform backups regularly. You can do so by providing a `spec.schedule` in your `Backup` resource:

```yaml
apiVersion: k8s.mariadb.com/v1alpha1
kind: Backup
metadata:
  name: backup
spec:
  mariaDbRef:
    name: mariadb
  schedule:
    cron: "*/1 * * * *"
    suspend: false
```

This resource gets reconciled into a `CronJob` that periodically takes the backups.

It is important to note that regularly scheduled `Backups` complement very well the [target recovery time](#target-recovery-time) feature detailed below.

#### Retention policy

Given that the backups can consume a substantial amount of storage, it is crucial to define your retention policy by providing the `spec.maxRetention` field in your `Backup` resource:

```yaml
apiVersion: k8s.mariadb.com/v1alpha1
kind: Backup
metadata:
  name: backup
spec:
  mariaDbRef:
    name: mariadb
  maxRetention: 720h # 30 days
```

#### Compression

You are able to compress backups by providing the compression algorithm you want to use in the  `spec.compression` field:

```yaml
apiVersion: k8s.mariadb.com/v1alpha1
kind: Backup
metadata:
  name: backup
spec:
  mariaDbRef:
    name: mariadb
  compression: gzip
```

Currently the following compression algorithms are supported:
- `bzip2`: Good compression ratio, but slower compression/decompression speed compared to gzip.
- `gzip`: Good compression/decompression speed, but worse compression ratio compared to bzip2.
- `none`: No compression.

`compression` is defaulted to `none` by the operator.

#### Server-Side Encryption with Customer-Provided Keys (SSE-C)

You can enable server-side encryption using your own encryption key (SSE-C) by providing a reference to a `Secret` containing a 32-byte (256-bit) key encoded in base64:

```yaml
apiVersion: v1
kind: Secret
type: Opaque
metadata:
  name: ssec-key
stringData:
  # 32-byte key encoded in base64 (use: openssl rand -base64 32)
  customer-key: YWJjZGVmZ2hpamtsbW5vcHFyc3R1dnd4eXoxMjM0NTY=
```

```yaml
apiVersion: k8s.mariadb.com/v1alpha1
kind: Backup
metadata:
  name: backup
spec:
  mariaDbRef:
    name: mariadb
  storage:
    s3:
      bucket: backups
      prefix: mariadb
      endpoint: rustfs-svc.rustfs.svc.cluster.local:9000
      region: us-east-1
      accessKeyIdSecretKeyRef:
        name: rustfs
        key: access-key-id
      secretAccessKeySecretKeyRef:
        name: rustfs
        key: secret-access-key
      tls:
        enabled: true
        caSecretKeyRef:
          name: rustfs-ca
          key: tls.crt
      ssec:
        customerKeySecretKeyRef:
          name: ssec-key
          key: customer-key
```

> [!IMPORTANT]
> When using SSE-C, you are responsible for managing and securely storing the encryption key. If you lose the key, you will not be able to decrypt your backups. Ensure you have proper key management procedures in place.

> [!NOTE]
> When restoring from SSE-C encrypted backups, the same key must be provided in the `Restore` CR or `bootstrapFrom` configuration.

## `Restore` CR

You can easily restore a `Backup` in your `MariaDB` instance by creating the following resource:

```yaml
apiVersion: k8s.mariadb.com/v1alpha1
kind: Restore
metadata:
  name: restore
spec:
  mariaDbRef:
    name: mariadb
  backupRef:
    name: backup
```

This will trigger a `Job` that will mount the same storage as the `Backup` and apply the dump to your `MariaDB` database.

Nevertheless, the `Restore` resource doesn't necessarily need to specify a `spec.backupRef`, you can point to other storage source that contains backup files, for example a S3 bucket or an [Azure Blob Storage container](../examples/manifests/restore_abs.yaml):

```yaml
apiVersion: k8s.mariadb.com/v1alpha1
kind: Restore
metadata:
  name: restore
spec:
  mariaDbRef:
    name: mariadb
  s3:
    bucket: backups
    prefix: mariadb
    endpoint: rustfs-svc.rustfs.svc.cluster.local:9000
    region:  us-east-1
    accessKeyIdSecretKeyRef:
      name: rustfs
      key: access-key-id
    secretAccessKeySecretKeyRef:
      name: rustfs
      key: secret-access-key
    tls:
      enabled: true
      caSecretKeyRef:
        name: rustfs-ca
        key: tls.crt
```

#### Target recovery time

If you have multiple backups available, specially after configuring a [scheduled Backup](#scheduling), the operator is able to infer which backup to restore based on the `spec.targetRecoveryTime` field.

```yaml
apiVersion: k8s.mariadb.com/v1alpha1
kind: Restore
metadata:
  name: restore
spec:
  mariaDbRef:
    name: mariadb
  backupRef:
    name: backup
  targetRecoveryTime: 2023-12-19T09:00:00Z
```

The operator will look for the closest backup available and utilize it to restore your `MariaDB` instance. Only backups strictly before or at `targetRecoveryTime` will be matched.

By default, `spec.targetRecoveryTime` will be set to the current time, which means that the latest available backup will be used.

## Bootstrap new `MariaDB` instances

To minimize your Recovery Time Objective (RTO) and to switfly spin up new clusters from existing `Backups`, you can provide a `Restore` source directly in the `MariaDB` object via the `spec.bootstrapFrom` field:

```yaml
apiVersion: k8s.mariadb.com/v1alpha1
kind: MariaDB
metadata:
  name: mariadb-from-backup
spec:
  storage:
    size: 1Gi
  bootstrapFrom:
    backupRef:
      name: backup
    targetRecoveryTime: 2023-12-19T09:00:00Z
```

As in the `Restore` resource, you don't strictly need to specify a reference to a `Backup`, you can provide other storage types that contain backup files:

```yaml
apiVersion: k8s.mariadb.com/v1alpha1
kind: MariaDB
metadata:
  name: mariadb-from-backup
spec:
  storage:
    size: 1Gi
  bootstrapFrom:
    s3:
      bucket: backups
      prefix: mariadb
      endpoint: rustfs-svc.rustfs.svc.cluster.local:9000
      accessKeyIdSecretKeyRef:
        name: rustfs
        key: access-key-id
      secretAccessKeySecretKeyRef:
        name: rustfs
        key: secret-access-key
      tls:
        enabled: true
        caSecretKeyRef:
          name: rustfs-ca
          key: tls.crt
    targetRecoveryTime: 2023-12-19T09:00:00Z
```

Under the hood, the operator creates a `Restore` object just after the `MariaDB` resource becomes ready. The advantage of using `spec.bootstrapFrom` over a standalone `Restore` is that the `MariaDB` is bootstrap-aware and this will allow the operator to hold primary switchover/failover operations until the restoration is finished.

## Backup and restore specific databases

By default, all the logical databases are backed up when a `Backup` is created, but you may also select specific databases by providing the `databases` field:

```yaml
apiVersion: k8s.mariadb.com/v1alpha1
kind: Backup
metadata:
  name: backup
spec:
  mariaDbRef:
    name: mariadb
  databases:
    - db1
    - db2
    - db3
```

When it comes to restore, all the databases available in the backup will be restored, but you may also choose a single database to be restored via the  `database` field available in the `Restore` resource:

```yaml
apiVersion: k8s.mariadb.com/v1alpha1
kind: Restore
metadata:
  name: restore
spec:
  mariaDbRef:
    name: mariadb
  backupRef:
    name: backup
  database: db1
```

There are a couple of points to consider here:
- The referred database (`db1` in the example) must previously exist for the `Restore` to succeed.
- The `mariadb` CLI invoked by the operator under the hood only supports selecting a single database to restore via the [`--one-database`](https://mariadb.com/kb/en/mariadb-command-line-client/#-o-one-database) option, restoration of multiple specific databases is not supported.

## Extra options

Not all the flags supported by `mariadb-dump` and `mariadb` have their counterpart field in the `Backup` and `Restore` CRs respectively, but you may pass extra options by using the `args` field. For example, setting the `--verbose` flag can be helpful to track the progress of backup and restore operations:

```yaml
apiVersion: k8s.mariadb.com/v1alpha1
kind: Backup
metadata:
  name: backup
spec:
  mariaDbRef:
    name: mariadb
  args:
    - --verbose
```
```yaml
apiVersion: k8s.mariadb.com/v1alpha1
kind: Restore
metadata:
  name: restore
spec:
  mariaDbRef:
    name: mariadb
  backupRef:
    name: backup
  args:
    - --verbose
```

Refer to the `mariadb-dump` and `mariadb` CLI options in the [reference](#reference) section.

## Staging area

> [!NOTE]  
> S3 and Azure Blob Storage are the only storage types that require a staging area.

When using S3 or Azure Blob Storage for backups, a staging area is used for keeping the external backups while they are being processed. By default, this staging area is an `emptyDir` volume, which means that the backups are temporarily stored in the node's local storage where the `Backup`/`Restore` `Job` is scheduled. In production environments, large backups may lead to issues if the node doesn't have sufficient space, potentially causing the backup/restore process to fail.

To overcome this limitation, you are able to define your own staging area by setting the `stagingStorage` field to both the `Backup` and `Restore` CRs:

```yaml
apiVersion: k8s.mariadb.com/v1alpha1
kind: Backup
metadata:
  name: backup
spec:
  storage:
    s3:
      ...
  stagingStorage:
    persistentVolumeClaim:
      resources:
        requests:
          storage: 10Gi
      accessModes:
        - ReadWriteOnce
```

```yaml
apiVersion: k8s.mariadb.com/v1alpha1
kind: Restore
metadata:
  name: restore
spec:
  s3:
    ...
  stagingStorage:
    persistentVolumeClaim:
      resources:
        requests:
          storage: 10Gi
      accessModes:
        - ReadWriteOnce
``` 

In the examples above, a PVC with the default `StorageClass` will be used as staging area. Refer to the [API reference](./api_reference.md) for more configuration options.

Similarly, you may also use a custom staging area when [bootstrapping from backup](#bootstrap-new-mariadb-instances):

```yaml
apiVersion: k8s.mariadb.com/v1alpha1
kind: MariaDB
metadata:
  name: mariadb
spec:
  bootstrapFrom:
    s3:
      ...
    stagingStorage:
      persistentVolumeClaim:
        resources:
          requests:
            storage: 10Gi
        accessModes:
          - ReadWriteOnce
```

## Azure Blob Storage credentials

Credentials for accessing Azure Blob Storage can be provided via the `azureBlob` field of the `Backup` storage, and of the `Restore` and `bootstrapFrom` sources. The storage account key is provided as a reference to a Kubernetes `Secret`:

```yaml
apiVersion: k8s.mariadb.com/v1alpha1
kind: Backup
metadata:
  name: backup
spec:
  mariaDbRef:
    name: mariadb
  storage:
    azureBlob:
      containerName: backup
      serviceURL: https://exampleaccount.blob.core.windows.net/
      prefix: mariadb
      storageAccountName: exampleaccount
      storageAccountKey:
        name: azure-storage
        key: storageAccountKey
```

Alternatively, you may omit `storageAccountName` and `storageAccountKey` to authenticate with the ambient identity of the `Job` Pod, such as [Microsoft Entra Workload ID](https://learn.microsoft.com/en-us/azure/aks/workload-identity-overview) or a [managed identity](https://learn.microsoft.com/en-us/entra/identity/managed-identities-azure-resources/overview). When using Workload ID, set `serviceAccountName` to a `ServiceAccount` federated with an identity that has the `Storage Blob Data Contributor` role on the container, and add the `azure.workload.identity/use: "true"` label to the `Job` Pods:

```yaml
apiVersion: k8s.mariadb.com/v1alpha1
kind: Backup
metadata:
  name: backup
spec:
  mariaDbRef:
    name: mariadb
  serviceAccountName: mariadb-backup
  podMetadata:
    labels:
      azure.workload.identity/use: "true"
  storage:
    azureBlob:
      containerName: backup
      serviceURL: https://exampleaccount.blob.core.windows.net/
      prefix: mariadb
```

The same applies to the `Restore` resource, which needs read access to the container.

When bootstrapping a `MariaDB` with `bootstrapFrom`, the restoration `Job` runs with the `MariaDB` `ServiceAccount` (`spec.serviceAccountName`), so it must be federated with an identity that has read access to the container. The Workload ID label is set via `bootstrapFrom.restoreJob.metadata`:

```yaml
apiVersion: k8s.mariadb.com/v1alpha1
kind: MariaDB
metadata:
  name: mariadb
spec:
  serviceAccountName: mariadb
  bootstrapFrom:
    azureBlob:
      containerName: backup
      serviceURL: https://exampleaccount.blob.core.windows.net/
      prefix: mariadb
    restoreJob:
      metadata:
        labels:
          azure.workload.identity/use: "true"
```

## Important considerations and limitations

### Root credentials

When restoring a backup, the root credentials specified through the `spec.rootPasswordSecretKeyRef` field in the `MariaDB` resource must match the ones in the backup. These credentials are utilized by the liveness and readiness probes, and if they are invalid, the probes will fail, causing your `MariaDB` `Pods` to restart after the backup restoration.

### Restore job

Restoring large backups can consume significant compute resources and may cause `Restore` `Jobs` to become stuck due to insufficient resources. To prevent this, you can define the compute resources allocated to the `Job`:

```yaml
apiVersion: k8s.mariadb.com/v1alpha1
kind: MariaDB
metadata:
  name: mariadb
spec:
  storage:
    size: 1Gi
  bootstrapFrom:
    restoreJob:
      args:
        - --verbose
      resources:
        requests:
          cpu: 100m
          memory: 128Mi
        limits:
          memory: 1Gi
``` 

### Galera backup limitations

#### `mysql.global_priv`

Galera only replicates the tables with InnoDB engine:
- https://galeracluster.com/library/kb/user-changes.html

Something that does not include `mysql.global_priv`, the table used to store users and grants, which uses the MyISAM engine. This basically means that a Galera instance with `mysql.global_priv` populated will not replicate this data to an empty Galera instance. However, DDL statements (`CREATE USER`, `ALTER USER` ...) will be replicated.

Taking this into account, if we think now about a restore scenario where:
- The backup file includes a `DROP TABLE` statement for the `mysql.global_priv` table.
- The backup has some `INSERT` statements for the `mysql.global_priv` table.
- The Galera cluster has 3 nodes: `galera-0`, `galera-1` and `galera-2`.
- The backup is restored in `galera-0`.

This is what will happen under the scenes while restoring the backup:
- The `DROP TABLE` statement is a DDL so it will be executed in `galera-0`, `galera-1` and `galera-2`.
- The `INSERT` statements are not DDLs, so they will only be applied to `galera-0`.
- This results in the `galera-1` and `galera-2` not having the `mysql.global_priv` table.

After the backup is fully restored, the liveness and readiness probes will kick in, they will succeed in `galera-0`, but they will fail in `galera-1` and `galera-2`, as they rely in the root credentials available in `mysql.global_priv`, resulting in the `galera-1` and `galera-2` getting restarted.

To address this issue, when backing up `MariaDB` instances with Galera enabled, the `mysql.global_priv` table will be excluded from backups by using the `--ignore-table` option with `mariadb-dump`. This prevents the replication of the `DROP TABLE` statement for the `mysql.global_priv` table. You can opt-out from this feature by setting `spec.ignoreGlobalPriv=false` in the `Backup` resource.

```yaml
apiVersion: k8s.mariadb.com/v1alpha1
kind: Backup
metadata:
  name: backup
spec:
  mariaDbRef:
    name: mariadb
  ignoreGlobalPriv: false
```

Also, to avoid situations where `mysql.global_priv` is unreplicated, all the entries in that table must be managed via DDLs. This is the recommended approach suggested in the [Galera docs](https://galeracluster.com/library/kb/user-changes.html). There are a couple of ways that we can guarantee this:
- Use the `rootPasswordSecretKeyRef`, `username` and `passwordSecretKeyRef` fields of the `MariaDB` CR to create the root and initial user respectively. This fields will be translated into DDLs by the image entrypoint.
- Rely on the [`User`](https://github.com/mariadb-operator/mariadb-operator/blob/main/examples/manifests/user.yaml) and [`Grant`](https://github.com/mariadb-operator/mariadb-operator/blob/main/examples/manifests/grant.yaml) CRs to create additional users and grants. Refer to the [SQL resource documentation](./sql_resources.md) for further detail.


#### `mysql.wsrep_*`

Galera manages its own set of system tables in the `mysql` database: `mysql.wsrep_cluster`, `mysql.wsrep_cluster_members`, `mysql.wsrep_streaming_log` and `mysql.wsrep_allowlist`. These tables hold Galera cluster runtime state and are recreated by Galera when a node bootstraps.

A logical dump taken with `--all-databases` includes these tables, so the backup file contains a `DROP TABLE IF EXISTS` statement for each of them. On restore, Galera denies `DROP` on the `wsrep_*` tables even to `root`, so the restore aborts:

```text
ERROR 1142 (42000) at line 2646: DROP command denied to user 'root'@'...' for table `mysql`.`wsrep_streaming_log`
```

This makes disaster recovery from a default logical backup of a Galera cluster impossible. To address this, when backing up `MariaDB` instances with Galera enabled, the operator automatically excludes these tables from the dump using the `--ignore-table` option with `mariadb-dump`. Since Galera recreates them on bootstrap, no cluster state is lost.

> [!IMPORTANT]
> Galera logical backups taken *before* this fix still contain the `mysql.wsrep_*` tables and remain unrestorable. Retake them once the operator includes this change.

#### `LOCK TABLES` 

Galera is not compatible with the `LOCK TABLES` statement:
- https://mariadb.com/kb/en/lock-tables/#limitations

For this reason, the operator automatically adds the `--skip-add-locks` option to the `Backup` to overcome this limitation.

## Migrations using logical backups

### Migrating an external MariaDB to a `MariaDB` running in Kubernetes

You can leverage logical backups to bring your external MariaDB data into a new `MariaDB` instance running in Kubernetes. Follow this runbook for doing so:

1. Take a logical backup of your external MariaDB using one of the commands below:
```bash
mariadb-dump --user=${MARIADB_USER} --password=${MARIADB_PASSWORD} --host=${MARIADB_HOST} --single-transaction --events --routines --all-databases > backup.2024-08-26T12:24:34Z.sql
```
> [!IMPORTANT]  
> If you are using Galera or planning to migrate to a Galera instance, make sure you understand the [Galera backup limitations](#galera-backup-limitations) and use the following command instead:

```bash
mariadb-dump --user=${MARIADB_USER} --password=${MARIADB_PASSWORD} --host=${MARIADB_HOST} --single-transaction --events --routines --all-databases --skip-add-locks --ignore-table=mysql.global_priv --ignore-table=mysql.wsrep_cluster --ignore-table=mysql.wsrep_cluster_members --ignore-table=mysql.wsrep_streaming_log --ignore-table=mysql.wsrep_allowlist > backup.2024-08-26T12:24:34Z.sql
```

2. Ensure that your backup file is named in the following format: `backup.2024-08-26T12:24:34Z.sql`. If the file name does not follow this format, it will be ignored by the operator.

3. Upload the backup file to one of the supported [storage types](#storage-types). We recommend using S3.

4. Create your `MariaDB` resource declaring that you want to [bootstrap from the previous backup](#bootstrap-new-mariadb-instances) and providing a [root password `Secret`](#root-credentials) that matches the backup:

```yaml
apiVersion: k8s.mariadb.com/v1alpha1
kind: MariaDB
metadata:
  name: mariadb-galera
spec:
  rootPasswordSecretKeyRef:
    name: mariadb
    key: root-password
  replicas: 3
  galera:
    enabled: true
  storage:
    size: 1Gi
  bootstrapFrom:
    s3:
      bucket: backups
      prefix: mariadb
      endpoint: rustfs-svc.rustfs.svc.cluster.local:9000
      accessKeyIdSecretKeyRef:
        name: rustfs
        key: access-key-id
      secretAccessKeySecretKeyRef:
        name: rustfs
        key: secret-access-key
      tls:
        enabled: true
        caSecretKeyRef:
          name: rustfs-ca
          key: tls.crt
    targetRecoveryTime: 2024-08-26T12:24:34Z
```
5. If you are using Galera in your new instance, migrate your previous users and grants to use the `User` and `Grant` CRs. Refer to the [SQL resource documentation](./sql_resources.md) for further detail.

### Migrating to a `MariaDB` with different topology

Databa mobility between `MariaDB` instances with different topologies is possible with logical backups. However, there are a couple of technical details that you need to be aware of in the following scenarios:

#### Migrating between standalone and replicated `MariaDBs`

This should be fully compatible, no issues have been detected.

#### Migrating from standalone/replicated to Galera `MariaDBs`

There are a couple of limitations regarding the backups in Galera, please make sure you read the [Galera backup limitations](#galera-backup-limitations) section before proceeding.

To overcome this limitations, the `Backup` in the standalone/replicated instance needs to be taken with `spec.ignoreGlobalPriv=true`. In the following example, we are backing up a standalone `MariaDB` (single instance):

```yaml
apiVersion: k8s.mariadb.com/v1alpha1
kind: Backup
metadata:
  name: backup-standalone
spec:
  mariaDbRef:
    name: mariadb-standalone
  ignoreGlobalPriv: true
```

Once the previous `Backup` is completed, we will be able bootstrap a new Galera instance from it:

```yaml
apiVersion: k8s.mariadb.com/v1alpha1
kind: MariaDB
metadata:
  name: mariadb-galera
spec:
  replicas: 3
  galera:
    enabled: true
  storage:
    size: 1Gi
  bootstrapFrom:
    backupRef:
      name: backup-standalone
```

## RustFS reference installation

The easiest way to get a S3 compatible storage is [RustFS](https://rustfs.com). You can install it by using their [helm chart](https://charts.rustfs.com/), or, if you are looking for a production-grade deployment, take a look at their [operator](https://operator.rustfs.com/).

In our case, we have [configured](../hack/config/rustfs.yaml) a RustFS instance for [development](./development.md) purposes, you can easily install it by running:

```bash
make cluster
make install-rustfs
make net # to access the console via a MetalLB LoadBalancer: https://rustfs:9001/rustfs/console/index.html
```

The installation provisions the buckets and the `mariadb-operator` user used by the examples with a Job (`hack/manifests/rustfs/provision.yaml`), since the RustFS chart does not declare them.

## Reference
- [API reference](./api_reference.md)
- [Example suite](../examples/)
- [`mariadb-dump` options](https://mariadb.com/kb/en/mariadb-dump/#options)
- [`mariadb` options](https://mariadb.com/kb/en/mariadb-command-line-client/#options)


## Troubleshooting

#### Galera `Pods` restarting after bootstrapping from a backup

Please make sure you understand the [Galera backup limitations](#galera-backup-limitations).

After doing so, ensure that your backup does not contain a `DROP TABLE mysql.global_priv;` statement, as it will make your liveness and readiness probes to fail after the backup restoration.

#### Invalid `mysql.user` view after restoring a backup in Galera

Please make sure you understand the [Galera backup limitations](#galera-backup-limitations).

In certain circumstances, such as an incomplete restoration, restoring a backup that contains the `mysql` database might leave the `mysql.user` view invalid. If this happens, the operator does not modify the existing users, and the `User` resources report an error until the view is recovered. You can check it by running:

```bash
kubectl get users.k8s.mariadb.com -o custom-columns='NAME:.metadata.name,MESSAGE:.status.conditions[?(@.type=="Ready")].message'
```

Any of the following errors indicates that the view is invalid:

- The restoration did not complete, and the view is a placeholder that only returns `NULL` values:

```
mysql.user view is invalid: it does not contain any user
```

- The `mariadb.sys@localhost` user, which the view depends on, is missing:

```
Error 1446 (HY000): The user specified as a definer ('mariadb.sys'@'localhost') does not exist
```

In both cases, follow these steps to recover:

1. Stop the operator by scaling its `Deployment` to 0 replicas:

```bash
kubectl scale deployment mariadb-operator --replicas=0
```

2. Drop the `mysql.user` view in one of the `Pods`. Galera drops it in the rest of the `Pods`, and `sql_log_bin=0` prevents it from being replicated to other clusters:

```bash
kubectl exec mariadb-galera-0 -c mariadb -- bash -c \
  'mariadb -u root -p"${MARIADB_ROOT_PASSWORD}" -e "SET SESSION sql_log_bin=0; DROP VIEW mysql.user;"'
```

3. Run `mariadb-upgrade` in **every** `Pod` to create the `mariadb.sys` user and the `mysql.user` view again. It is not replicated by Galera, so it only repairs the `Pod` where it runs:

```bash
for pod in mariadb-galera-0 mariadb-galera-1 mariadb-galera-2; do
  kubectl exec "${pod}" -c mariadb -- bash -c 'mariadb-upgrade -u root -p"${MARIADB_ROOT_PASSWORD}" --force'
done
```

4. Verify in every `Pod` that the view returns your users and that the `mariadb.sys` user has grants:

```sql
SELECT User, Host FROM mysql.user;
SHOW GRANTS FOR 'mariadb.sys'@'localhost';
```

5. Start the operator again and check that the `User` and `Grant` resources are ready:

```bash
kubectl scale deployment mariadb-operator --replicas=1
kubectl get users.k8s.mariadb.com,grants.k8s.mariadb.com
```
