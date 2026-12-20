# Prometheus metrics

> [!NOTE]  
> This documentation applies to `mariadb-operator` version >= v0.0.24

`mariadb-operator` is able to provision MariaDB instances and automatically configure [Prometheus](https://github.com/prometheus/prometheus) to scrape their metrics so they can be used later on to build [Grafana dashboards](#grafana-dashboards) or trigger Alertmanager alerts.

## Table of contents
<!-- toc -->
- [Operator metrics](#operator-metrics)
- [Exporter](#exporter)
- [<code>ServiceMonitor</code>](#servicemonitor)
- [Configuration](#configuration)
- [Exporter TLS](#exporter-tls)
- [Prometheus reference installation](#prometheus-reference-installation)
- [Grafana dashboards](#grafana-dashboards)
- [Reference](#reference)
<!-- /toc -->

## Operator metrics

In order to expose the operator internal metrics, you may install the operator Helm chart passing the `metrics.enabled = true` value. Refer to the [Helm documentation](./helm.md) for further detail.

## Exporter

The operator configures a [prometheus/mysqld-exporter](https://github.com/prometheus/mysqld_exporter) exporter to query MariaDB and export the metrics in Prometheus format via an http endpoint.

It is important to note that, we run this exporter as an standalone `Deployment` and not as a sidecar alongside every MariaDB replica. This implies that the MariaDB lifecycle is not coupled to the exporter one, so we can upgrade them independently without affecting the availability of the other.

For being able to do this, we rely on the [multi-target](https://github.com/prometheus/mysqld_exporter?tab=readme-ov-file#multi-target-support) feature introduced in the [v0.15.0](https://github.com/prometheus/mysqld_exporter/releases/tag/v0.15.0) of [prometheus/mysqld-exporter](https://github.com/prometheus/mysqld_exporter), so make sure to specify at least v0.15.0 in the exporter image.


## `ServiceMonitor`

Once the exporter `Deployment` is ready, the operator creates a [ServiceMonitor](https://prometheus-operator.dev/docs/operator/api/#monitoring.coreos.com/v1.ServiceMonitor) object that will be eventually reconciled by the [Prometheus operator ](https://github.com/prometheus-operator/prometheus-operator), resulting in the Prometheus instance being configured to scrape the exporter endpoint.

As you scale your MariaDB with more or less replicas, the `ServiceMonitor` will be reconciled to add/remove targets related to the MariaDB instances. 

The `ServiceMonitor` CRD must be installed in the cluster for the operator to be able to create it. If you scrape metrics by other means (e.g. a Prometheus running in a different cluster, or a different monitoring stack such as VictoriaMetrics), you can still deploy the exporter while opting out of the `ServiceMonitor` by setting `spec.metrics.serviceMonitor.enabled = false`. In this case, the ServiceMonitor CRD is not required:

```yaml
apiVersion: k8s.mariadb.com/v1alpha1
kind: MariaDB
metadata:
  name: mariadb
spec:
...
  metrics:
    enabled: true
    serviceMonitor:
      enabled: false
```

The same field is available in `MaxScale` resources under `spec.metrics.serviceMonitor.enabled`.

The exporter is then reachable through the `<mariadb-name>-metrics` `Service`. Since it relies on the [multi-target](https://github.com/prometheus/mysqld_exporter?tab=readme-ov-file#multi-target-support) feature, each MariaDB Pod must be scraped via the `/probe` endpoint, passing the Pod address in the `target` query parameter (e.g. `/probe?target=mariadb-0.mariadb-internal.default.svc.cluster.local:3306`).

Disabling the `ServiceMonitor` after it has been created does not delete it, and the operator stops updating it, so its targets become stale when you scale or perform a primary switchover. You should delete it manually.

## Configuration

The easiest way to setup metrics in your MariaDB instance is just by setting `spec.metrics.enabled = true`, like in this [example](../examples/manifests/mariadb_metrics.yaml):

```yaml
apiVersion: k8s.mariadb.com/v1alpha1
kind: MariaDB
metadata:
  name: mariadb
spec:
...
  metrics:
    enabled: true
```

The rest of the fields are defaulted by the operator. If you need a more fine grained configuration, refer to the [API reference](./api_reference.md).

```yaml
apiVersion: k8s.mariadb.com/v1alpha1
kind: MariaDB
metadata:
  name: mariadb
spec:
...
  metrics:
    enabled: true
    exporter:
      image: prom/mysqld-exporter:v0.21.0
      resources:
        requests:
          cpu: 50m
          memory: 64Mi
        limits:
          cpu: 300m
          memory: 512Mi
      port: 9104
    serviceMonitor:
      enabled: true
      prometheusRelease: kube-prometheus-stack
      jobLabel: mariadb-monitoring
      interval: 10s
      scrapeTimeout: 10s
    username: monitoring
    passwordSecretKeyRef:
      name: mariadb
      key: password
```

## Exporter TLS

By default, the exporter endpoint scraped by Prometheus is served over plain HTTP. To serve it over TLS, provide a Secret containing the `tls.crt` and `tls.key` keys, for example issued by [cert-manager](https://cert-manager.io/):

```yaml
apiVersion: k8s.mariadb.com/v1alpha1
kind: MariaDB
metadata:
  name: mariadb
spec:
...
  metrics:
    enabled: true
    exporter:
      tls:
        serverCertSecretRef:
          name: mariadb-metrics-tls
        caSecretKeyRef:
          name: mariadb-metrics-tls
          key: ca.crt
        serverName: mariadb-metrics.default.svc
```

The operator configures the exporter via its [web configuration file](https://github.com/prometheus/exporter-toolkit/blob/master/docs/web-configuration.md), switches the exporter probes to HTTPS and sets `scheme: https` and the `tlsConfig` in the `ServiceMonitor`. As Prometheus scrapes the exporter Pod IPs, set `serverName` to a name present in the certificate. If `caSecretKeyRef` is not provided, Prometheus verifies the certificate using its system roots. The CA Secret must be in the same namespace as the `ServiceMonitor`.

The exporter reloads the certificate files on every TLS handshake, so rotated certificates are picked up without restarting the Pod. This feature is only available in `MariaDB`, not in `MaxScale`. See a full [example](../examples/manifests/mariadb_metrics_tls.yaml).

## Prometheus reference installation

The easiest way to spin up a Prometheus observability stack in Kubernetes is by installing the [kube-prometheus-stack](https://github.com/prometheus-community/helm-charts/tree/main/charts/kube-prometheus-stack) helm chart.

We leverage this chart in our local [development](./development.md) environment and we have [configured](../hack/config/kube-prometheus-stack.yaml) it to ensure quality interactions between `mariadb-operator` and Prometheus. Feel free to install it by running:

```bash
make cluster
make install-prometheus
```

## Grafana dashboards

To visualize MariaDB metrics, our [Prometheus reference installation](#prometheus-reference-installation) has some interesting Grafana dashboards [configured](../hack/config/kube-prometheus-stack.yaml) that make use of the metrics configured by `mariadb-operator`. They are all available on [grafana.com](https://grafana.com/grafana/dashboards/):


__[MySQL Overview](https://grafana.com/grafana/dashboards/7362-mysql-overview/)__

__[MySQL Exporter Quickstart and Dashboard](https://grafana.com/grafana/dashboards/14057-mysql/)__


__[MySQL Replication](https://grafana.com/grafana/dashboards/7371-mysql-replication/)__


__[Galera/MariaDB - Overview](https://grafana.com/grafana/dashboards/13106-galera-mariadb-overview/)__

## Reference
- [API reference](./api_reference.md)
- [Example suite](../examples/)
