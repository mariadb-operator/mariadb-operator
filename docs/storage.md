# Storage

> [!NOTE]  
> This documentation applies to `mariadb-operator` version >= v0.0.26

This operator gives you flexibility to define the storage that will back the `/var/lib/mysql` data directoty mounted by `MariaDB`.

## Table of contents
<!-- toc -->
- [Configuration](#configuration)
- [Volume attributes](#volume-attributes)
- [Volume resize](#volume-resize)
- [Ephemeral storage](#ephemeral-storage)
- [Reference](#reference)
<!-- /toc -->

## Configuration

The simplest way to configure storage for your `MariaDB` is:

```yaml
apiVersion: k8s.mariadb.com/v1alpha1
kind: MariaDB
metadata:
  name: mariadb-galera
spec:
  ...
  storage:
    size: 1Gi
```

This will make use of the default `StorageClass` available in your cluster, but you can also provide a different one:

```yaml
apiVersion: k8s.mariadb.com/v1alpha1
kind: MariaDB
metadata:
  name: mariadb-galera
spec:
  ...
  storage:
    size: 1Gi
    storageClassName: my-storage-class
```

Under the scenes, the operator is configuring the `StatefulSet`'s `volumeClaimTemplate` property, which you are also able to provide yourself:

```yaml
apiVersion: k8s.mariadb.com/v1alpha1
kind: MariaDB
metadata:
  name: mariadb-galera
spec:
  ...
  storage:
    size: 1Gi
    storageClassName: standard
    volumeClaimTemplate:
      accessModes:
      - ReadWriteOnce
      resources:
        requests:
          storage: 1Gi
      storageClassName: standard
```

## Volume attributes

Set `storage.volumeClaimTemplate.volumeAttributesClassName` to reference an existing `VolumeAttributesClass` when provisioning storage. Depending on your CSI driver, this can configure attributes such as IOPS and throughput:

```yaml
apiVersion: k8s.mariadb.com/v1alpha1
kind: MariaDB
metadata:
  name: mariadb
spec:
  ...
  storage:
    size: 10Gi
    storageClassName: my-storage-class
    volumeClaimTemplate:
      volumeAttributesClassName: high-performance
```

Your Kubernetes cluster must support `VolumeAttributesClass` (stable in Kubernetes 1.34), and your CSI driver must support volume attributes. Create the class with the driver-specific parameters before using it. See the [Kubernetes documentation](https://kubernetes.io/docs/concepts/storage/volume-attributes-classes/) for details.

The operator passes this field to newly created PVCs and preserves it when resizing storage. Changing this field on the MariaDB resource does not update existing PVCs.

## Volume resize

> [!WARNING]  
> The `StorageClass` used for volume resizing must define `allowVolumeExpansion = true`.

It is possible to resize your storage after having provisioned a `MariaDB`. We need to distinguish between:
- PVCs already in use.
- `StatefulSet` storage size, which will be used when provisioning new replicas.

It is important to note that, for the first case, your `StorageClass` must support volume expansion by declaring the `allowVolumeExpansion = true`. In such case, it will be safe to expand the storage by increasing the `size` and setting `resizeInUseVolumes = true`:

```yaml
apiVersion: k8s.mariadb.com/v1alpha1
kind: MariaDB
metadata:
  name: mariadb-galera
spec:
  ...
  storage:
    size: 2Gi
    resizeInUseVolumes: true
    waitForVolumeResize: true
```

Depending on your storage provider, this operation might take a while, and you can decide to wait for this operation before the `MariaDB` becomes ready by setting `waitForVolumeResize = true`. Operations such as [cluster recovery](./galera.md#galera-cluster-recovery) and [primary switchover](./high_availability.md) will not be performed if the `MariaDB` resource is not ready.

## Ephemeral storage

Provisioning standalone `MariaDB` instances is also possible by setting `ephemeral = true`:

```yaml
apiVersion: k8s.mariadb.com/v1alpha1
kind: MariaDB
metadata:
  name: mariadb-galera
spec:
  ...
  storage:
    ephemeral: true   
```

This may be useful more multiple use cases, like provisioning ephemeral `MariaDBs` for the integration tests of your CI.

The data is stored in an [`emptyDir`](https://kubernetes.io/docs/concepts/storage/volumes/#emptydir) volume. By default, it has no size limit and uses the default storage medium of the node. You can configure both by setting `emptyDir`:

```yaml
apiVersion: k8s.mariadb.com/v1alpha1
kind: MariaDB
metadata:
  name: mariadb
spec:
  ...
  storage:
    ephemeral: true
    emptyDir:
      medium: Memory
      sizeLimit: 1Gi
```

Take into account the following considerations:
- `emptyDir` is only accepted when `ephemeral = true`.
- When the volume grows beyond `sizeLimit`, Kubernetes evicts the `Pod` and the data is lost. With `medium: Memory`, the volume cannot grow beyond `sizeLimit` and writes fail instead.
- With `medium: Memory`, the data counts against the memory limit of the container. Size `resources.limits.memory` accordingly, otherwise the container may be OOM killed.
- Updating `emptyDir` [triggers an update](./updates.md#trigger-updates), which recreates the `Pod`, and therefore the data is lost.

## Reference
- [API reference](./api_reference.md)
- [Example suite](../examples/)
