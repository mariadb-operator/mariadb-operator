# AGENTS.md

Guidance for AI coding agents working in `mariadb-operator`. Read this before making changes.

## Project Overview

`mariadb-operator` is a Kubernetes operator that manages the full lifecycle of MariaDB: provisioning, high availability (MariaDB native replication and Galera), multi-cluster topologies, backups (logical and physical), point-in-time recovery, users/grants/databases as code, MaxScale proxying, TLS, metrics and updates.

- **Module**: `github.com/mariadb-operator/mariadb-operator/v26`.
- **API group**: `k8s.mariadb.com/v1alpha1`
- **Stack**: Go, controller-runtime, Kubebuilder markers + controller-gen, Ginkgo v2/Gomega, envtest, KIND, Helm
- **Docs**: `docs/*.md` (feature-oriented, one file per topic — see Feature Map)

## Simplicity

This project is **highly biased towards simplicity and against over-engineering** — every line merged is a line maintained:

- Prefer the simplest implementation that solves the actual problem; reuse existing patterns before introducing new abstractions, layers or dependencies.
- Complexity without a clear outcome is a red flag — speculative flexibility and unrealistic corner cases included.
- New config options, spec fields, flags and dependencies multiply the test matrix and maintenance burden — justify them with a concrete use case.

In scope decisions and reviews, treat unjustified complexity as a defect.

### CRDs

| Kind | Purpose |
|------|---------|
| `MariaDB` | Main resource: MariaDB servers with optional replication/Galera HA, multi-cluster, maintenance, TLS, metrics, storage |
| `MaxScale` | MaxScale database proxy connected to a MariaDB |
| `Backup` | Logical backups (mariadb-dump) with S3/Azure/PVC storage, scheduling and retention |
| `PhysicalBackup` | Physical backups via mariadb-backup CLI or Kubernetes `VolumeSnapshot` |
| `Restore` | Restores a MariaDB from a backup (`bootstrapFrom` also embeds this logic) |
| `PointInTimeRecovery` | PITR: continuous binlog archival (data-plane agent) + recovery to a target time. Short name: `pitr` |
| `Database`, `User`, `Grant` | SQL resources reconciled against a MariaDB/ExternalMariaDB |
| `SqlJob` | Runs arbitrary SQL scripts as Jobs/CronJobs |
| `Connection` | Generates connection string Secrets, with health checks |
| `ExternalMariaDB` | Represents a MariaDB outside the cluster; enables SQL resources against it and multi-cluster membership |

## Repository Structure

```
mariadb-operator/
├── .agents/skills/          # Agent skills (SKILL.md per dir); .claude/skills is a symlink to it so both
│                            #   OpenCode and Claude Code auto-discover them
├── api/v1alpha1/            # CRD types, kubebuilder markers, defaults, indexes (*_indexes.go), helpers
├── cmd/                     # Entrypoints (single binary, cobra subcommands)
│   ├── controller/          # Root cmd = operator; subcommands: webhook, cert-controller
│   ├── agent/               # Data-plane sidecar agent (replication, galera subcommands)
│   ├── init/                # Init container (replication, galera subcommands)
│   ├── backup/              # Backup CLI (nested `restore` subcommand)
│   └── pitr/                # PITR CLI (binlog archive/replay)
├── internal/
│   ├── controller/          # Reconcilers + integration tests (envtest, suite_test.go)
│   ├── webhook/v1alpha1/    # Validation webhooks (one per CRD)
│   └── helmtest/            # Helm chart unit tests (terratest)
├── pkg/                     # Reusable libraries
│   ├── builder/             # Builds all child K8s objects (StatefulSets, Jobs, Services...)
│   ├── controller/          # Sub-reconcilers: auth, batch, certificate, configmap, deployment,
│   │                        #   endpoints, galera, maintenance, pvc, rbac, replication, secret,
│   │                        #   service, servicemonitor, sql, statefulset
│   ├── sql/                 # MariaDB SQL client (users, grants, replication, Galera, binlogs, locks)
│   ├── condition/           # Status condition helpers (Ready / Complete)
│   ├── refresolver/         # Resolves refs to Secrets, ConfigMaps, MariaDB, MaxScale...
│   ├── watch/               # WatcherIndexer for indexed watches
│   ├── discovery/           # Runtime API discovery (cert-manager, ServiceMonitor, VolumeSnapshot, SCC)
│   ├── environment/         # Operator/pod env config (RELATED_IMAGE_*, MARIADB_OPERATOR_*)
│   ├── replication/, galera/# HA orchestration logic
│   ├── webhook/             # Immutability validation via struct tags
│   ├── embed/               # Embedded mariadb-docker entrypoint (generated — do not edit)
│   └── ...                  # backup, binlog, pki, health, metadata, pod, wait, etc.
├── config/                  # Kustomize sources (crd/, rbac/, webhook/, manager/, default/, samples/)
├── deploy/                  # Generated distributables
│   ├── charts/              # Helm charts: mariadb-operator, mariadb-operator-crds, mariadb-cluster
│   ├── crds/                # Rendered crds.yaml
│   └── manifests/           # Rendered install bundles
├── docs/                    # Feature docs + generated api_reference.md
├── examples/                # Example manifests (incl. multi-cluster/) and Flux GitOps setup
├── hack/                    # Dev/CI scripts (install_*.sh, config/, manifests/)
├── make/                    # Modular Makefiles: build, deploy, deps, dev, docs, gen, helm, mode, net, pki, azure, renovate
├── test/e2e/                # E2E tests (Ginkgo) + test/utils/ — do NOT add new E2E tests for now
└── csi-driver-host-path/    # Vendored submodule — ignore
```

**Ignore `.gitignore`d paths.** Anything listed in `.gitignore` (vendored, generated or transient dirs) is **not** part of this repository — do not index, read for context, or modify it; changes there are never committed.

## Makefile Targets

The root `Makefile` includes `make/*.mk`. Run `make help` (or bare `make`) to list all targets. Most relevant:

| Target | Description |
|--------|-------------|
| `make build` | Build `bin/mariadb-operator` binary |
| `make docker-dev` | Build image and load it into the KIND cluster |
| `make run` | Run operator locally against current cluster (runs `lint` first) |
| `make webhook` | Run webhook server locally (generates dev certs via `cert-webhook`) |
| `make test` | Unit tests: `./api/...`, `./pkg/...`, `./internal/helmtest/...`, `./internal/webhook/...` |
| `make test-int` | Integration tests (`./internal/controller/...`, excludes `multi-cluster` label) |
| `make test-int-basic` | Integration tests labeled `basic` (what PR CI runs) |
| `make test-int-multi-cluster` | Multi-cluster labeled integration tests |
| `make lint` | golangci-lint |
| `make gen` | **All codegen** — manifests, deepcopy, embedded entrypoint, helm, bundles, docs, examples |
| `make manifests` | CRDs, RBAC, webhook configs via controller-gen |
| `make code` | DeepCopy methods via controller-gen |
| `make cluster` / `cluster-delete` | Create/delete KIND cluster |
| `make host-lease-release` / `cluster-init` / `run-in-cluster` / `test-int*-in-cluster` / `delete-in-cluster` / `cluster-info` | Running modes, see "Running modes" in `docs/development.md` |
| `make net` | Local networking: MetalLB + `/etc/hosts` entries (host ↔ cluster connectivity) |
| `make install` | CRDs + config + Prometheus CRDs + ServiceAccount + StorageClass + `docker-dev` |
| `make install-minio` / `install-cert-manager` / `install-prometheus` / `install-azurite` / `install-csi-hostpath` | Optional per-feature dependencies |
| `make crd-size` | Fail if generated CRDs exceed 900KB (K8s hard limit is 1MB) |
| `make dump` | Dump cluster state (CRs, pods, events, logs) for debugging |
| `make release` | Test release locally with goreleaser |
| `make renovate-validate` / `renovate-dry-run` | Validate the Renovate config / print the update branches it would create |

Pass extra Ginkgo args with `TEST_ARGS`, e.g. `make test-int TEST_ARGS="--focus='some spec'"` or `TEST_ARGS="--label-filter=basic"`.

## Development Guides

### Running modes

There are two mutually exclusive running modes. Their setup and targets are documented in "Running modes" in `docs/development.md`, read it before using a KIND cluster.

- **Host mode**: the operator (`make run`) and the integration tests (`make test-int*`) run on the host against the shared `mdb` cluster, reached through `make net`. Fastest feedback loop, no image builds. Only one checkout can use it at a time: host mode targets acquire a 4h lease on it.
- **In-cluster mode**: the checkout is bound to its own slot cluster (`make cluster-init SLOT=<issue|pr-N>`), named after the issue, ticket or PR, where the operator runs as it does for users (Helm chart, webhooks, cert-controller, cluster DNS) and the integration tests run as a Job. Isolated and parallel, but every code change requires rebuilding and reloading the image.

**You MUST use host mode whenever it is available.** It is the default for every task, including testing a PR, reproducing a reported issue, debugging the operator and running integration tests. Do not pick in-cluster mode because it looks safer, more isolated or more realistic: that is not a valid reason.

Always try host mode first. Fall back to in-cluster mode **only** when using the host cluster would conflict with other work or cannot exercise the change:

- **The host is leased by someone else**: a host mode target fails with a `GUARD:` error naming the holder. This is the main reason to fall back.
- **The task would outlive or break the shared cluster**: it recreates or deletes the KIND cluster, kills nodes, or needs to keep running beyond the 4h lease.
- **The change cannot run on the host**: it is in the Helm chart, RBAC, webhooks or cert-controller, which only in-cluster mode deploys.

If none of these applies, you are in host mode. If unsure, use host mode.

Rules:

- **Release the host lease when done**: run `make host-lease-release` when the task is finished or blocked, so other agents can use the host cluster. In in-cluster mode, run `make delete-in-cluster` instead.
- **Never mix modes, and never touch a KIND cluster that is not yours**: other slot clusters (`slot-*`) and `mdb` may belong to other agents. In in-cluster mode, always use the slot kubeconfig printed by `make cluster-info` (`KUBECONFIG=/tmp/mariadb-operator/slot-<name>/kubeconfig kubectl ...`), never `~/.kube/config` or `kubectl config use-context`: its current context is shared by every checkout.
- **A `GUARD:` error is not a bug: do not investigate it.** It means the target belongs to the other mode or another checkout holds the host lease. Do what the message says, or ask the user — never work around it (e.g. by deleting the lease).

Feature-specific extras before testing those areas: `make install-minio` (S3 backups), `make install-azurite` (Azure backups), `make install-cert-manager` (TLS via cert-manager), `make install-prometheus` (metrics), `make install-csi-hostpath` (VolumeSnapshots).

### Development workflows

- **Change API types** (`api/v1alpha1/`) → `make gen`, then commit the regenerated files (CI fails otherwise).
- **Change code** → `make build` compiles; `make run` to exercise against KIND (`make run-in-cluster` in in-cluster mode).
- **Lint** → `make lint`. Enabled linters (`.golangci.yml`, v2 config): bodyclose, errcheck, ginkgolinter, gocyclo (≤22), govet, ineffassign, lll (≤140), misspell, nestif (≤12), noctx, staticcheck, unused. Formatters: gofmt + goimports.
- **Test** → `make test` for unit; `make test-int-basic` for a fast integration signal. In in-cluster mode, run the `-in-cluster` equivalents (see `docs/development.md`). In host mode they need a KIND cluster with `make install`, `make install-minio`, `make net` (and `make install-azurite` for Azure specs).

### Adding a new feature

1. **API**: add fields/types in `api/v1alpha1/`. New fields must be optional (`omitempty`, `+optional`) with kubebuilder validation markers. Prefer CEL (`+kubebuilder:validation:XValidation`) for static rules; document constraints in the field comment.
2. **Generate**: `make gen` — regenerates deepcopy, CRDs, helm chart CRDs, bundles and API docs.
3. **Webhook**: extend the CRD's validator in `internal/webhook/v1alpha1/`. Mark immutable fields with the immutability struct tags (see below).
4. **Controller**: implement reconciliation. For MariaDB features, add a phase to the ordered `phases` slice in `internal/controller/mariadb_controller.go` (position matters — see Code Patterns) and/or a sub-reconciler under `pkg/controller/<feature>/`.
5. **Builder**: child Kubernetes objects are constructed in `pkg/builder/` so labels, metadata and owner references stay consistent.
6. **RBAC**: add `//+kubebuilder:rbac:` markers next to the reconciler and rerun `make manifests`. Then **manually promote** the new rules from `config/rbac/role.yaml` into the Helm chart's templated RBAC (see Gotchas).
7. **Tests**: unit tests alongside code; integration tests in `internal/controller/*_test.go` — label cheap smoke specs with `Label("basic")` so they run in PR CI.
8. **Docs + example**: update the relevant `docs/<feature>.md` and add an example under `examples/manifests/` when user-facing.

### Codegen and generated files

`make gen` is the single command; CI's **Artifacts** job runs it and fails the PR if the diff is not committed. Note: when `VERSION` contains `-dev`, `gen` runs a reduced set (no docs/bundles/examples).

**Never hand-edit** (regenerate instead):

- `api/v1alpha1/zz_generated.deepcopy.go` → `make code`
- `config/crd/bases/`, `config/rbac/role.yaml`, webhook configs → `make manifests`
- `deploy/crds/`, `deploy/manifests/`, `deploy/charts/mariadb-operator-crds/templates/crds.yaml` → `make manifests-bundle` / `make helm-crds`
- Helm chart `README.md` files → `make helm-docs` (edit `README.md.gotmpl` / `values.yaml` comments instead)
- `docs/api_reference.md` → `make docs-api` (edit Go type comments instead)
- `docs/docker.md` → `make docs-docker` (edit `docs/docker.md.gotmpl`)
- `pkg/embed/mariadb-docker/` → `make embed-entrypoint` (pinned to a mariadb-docker commit in the Makefile)
- `examples/manifests/` image versions → `make examples`

## Architecture and Code Patterns

### Phase-based reconciliation

The MariaDB controller iterates an **ordered** slice of `reconcilePhaseMariaDB` in `internal/controller/mariadb_controller.go`. Current order:

```
Spec → Status → Suspend → Secret → ConfigMap → TLS → RBAC → Init → Scale out →
Replica recovery → Storage → StatefulSet → PodDisruptionBudget → Service →
Replication → Labels → Galera → Root Password → Restore → PITR → MultiCluster →
Maintenance → SQL → Metrics → Connection
```

Each phase returns `(ctrl.Result, error)`; the loop short-circuits on a non-zero `Result`, patches status on errors, and supports skipping via `ErrSkipReconciliationPhase`. **Ordering matters**: infrastructure (Secrets, ConfigMaps, TLS, RBAC) before workloads (StatefulSet, Services), before data/topology operations (Replication, Galera, Restore, SQL). Insert new phases at the point where their dependencies are already reconciled.

### Sub-reconcilers

Child-resource reconciliation lives in `pkg/controller/<kind>/` (statefulset, service, secret, configmap, rbac, certificate, galera, replication, maintenance, batch, sql, ...). They are injected into controllers, build desired state via `pkg/builder`, and create-or-patch idempotently.

### Generic SQL reconciler

`pkg/controller/sql/` provides a generic reconciler shared by User, Grant and Database controllers. Interfaces live in `pkg/controller/sql/types.go`: `Resource` (the CRD), `WrappedReconciler` (resource-specific SQL + status patching), `Finalizer` (cleanup on deletion). It handles MariaDB ref resolution, health waiting, SQL client lifecycle and requeue with jitter — implement the interfaces rather than re-writing this flow.

### Status patching

Status is always patched separately from spec — never `Update` the whole object — with `client.MergeFrom` and a patcher function:

```go
patch := client.MergeFrom(mariadb.DeepCopy())
patcher(&mariadb.Status)
return r.Status().Patch(ctx, mariadb, patch)
```

Each controller exposes a `patchStatus(ctx, obj, patcher)` helper following this shape (e.g. `internal/controller/mariadb_controller.go`); reuse it rather than patching inline. The phase loop also patches status automatically when a phase errors.

### Conditions

Conditions live in `pkg/condition` with the types defined in `api/v1alpha1/condition_types.go`: `Ready` for long-lived resources (MariaDB, MaxScale, SQL resources) and `Complete` for one-shot resources (Backup, Restore, SqlJob). Use the existing helpers (`SetReadyHealthy`, `SetReadyWithStatefulSet`, `SetReadyUnhealthyWithError`, `SetInitialized`, `SetUpdated`, ...) instead of setting conditions manually — they keep reasons and messages consistent across CRDs, and status consumers (e.g. `kubectl wait --for=condition=ready`) depend on them.

### Builder

All child Kubernetes objects come from `pkg/builder.Builder` (e.g. `BuildMariadbStatefulSet`, `BuildService`, `BuildBackupJob`, `BuildPITRJob`, `BuildVolumeSnapshot`). The builder applies consistent labels, metadata and owner references (`ctrl.SetControllerReference`) so children are garbage-collected with their parent.

### References, watches and discovery

- **`pkg/refresolver`** resolves cross-resource references (Secrets, ConfigMaps, MariaDB, MaxScale, ExternalMariaDB).
- **`pkg/watch.WatcherIndexer`** + `Index*` functions in `api/v1alpha1/*_indexes.go` set up indexed watches so changes to referenced objects (e.g. a password Secret) re-trigger reconciliation of dependents.
- **`pkg/discovery`** detects optional APIs at runtime (cert-manager `Certificate`, `ServiceMonitor`, `VolumeSnapshot`, OpenShift SCC). Gate optional-dependency logic behind these checks — never assume the CRDs exist.

### Webhooks and immutability

Validation-only admission webhooks (no defaulting webhooks — defaults are set in `setSpecDefaults`/API helpers) live in `internal/webhook/v1alpha1/`, one validator per CRD implementing a generic `admission.Validator[*T]`. Immutable fields are enforced by `pkg/webhook/inmutable_webhook.go` through struct tags. Call the immutability validator first in `ValidateUpdate`. Simple static rules increasingly use CEL markers directly on types.


### Kubernetes best practices

- **Owner references**: always set on child resources for GC; `pkg/builder` does this (see Builder) — another reason to build children there.
- **Finalizers**: use them for ordered cleanup on deletion (the generic SQL reconciler already implements this flow). Use `client.IgnoreNotFound()` when deleting resources in finalizers.
- **Reconcile idempotency**: every reconcile must converge without side effects on re-run. Read first (`Get`), then `Create`/`Patch` — never assume state.
- **Status subresource**: patch status separately from spec, never mutate spec during status updates (see Status patching).
- **Requeue with backoff**: return `ctrl.Result{RequeueAfter: ...}` for expected wait conditions. The SQL reconciler adds a random offset (`RequeueMaxOffset`) to spread requeues and avoid thundering herds — preserve that.
- **Concurrency limits**: controllers set `controller.Options{MaxConcurrentReconciles: n}`; the heavy ones (MariaDB, MaxScale, PhysicalBackup) expose per-controller `--*-max-concurrent-reconciles` flags (default 10) in `cmd/controller/main.go`.
- **Leader election**: only one instance reconciles at a time (single replica by default; enabling HA in the chart, `ha.enabled`, runs multiple replicas with `--leader-elect`, which guarantees a single leader), so don't guard against separate instances racing — but a controller still reconciles objects in parallel (`MaxConcurrentReconciles`), so keep reconcile logic idempotent and free of cross-object shared state.
- **RBAC markers**: declare permissions with `//+kubebuilder:rbac:` markers next to the reconciler that needs them, then `make manifests`. Remember the manual promotion into the Helm chart (see Gotchas).

### Error handling

- Wrap errors with `fmt.Errorf("...: %w", err)` so callers can inspect the chain; never swallow errors silently.
- Aggregate multiple errors with `github.com/hashicorp/go-multierror` (e.g. reconcile error + status patch error).
- Use `apierrors.IsNotFound(err)` for Kubernetes not-found checks, and `client.IgnoreNotFound(err)` for deletes/cleanup where absence is fine.
- In phase-based reconciliation, returning an error patches status with the failure; return `ErrSkipReconciliationPhase` to skip a phase intentionally instead of faking success.

### Logging

- Get loggers from context: `log.FromContext(ctx).WithName("component")` — never construct ad-hoc loggers.
- Reserve `Info` for state changes an operator of the system cares about; use `logger.V(1).Info(...)` for debug-level detail.
- Include CR identity (the logger from the reconcile context already carries name/namespace) rather than re-formatting it into the message.
- **Never log passwords, tokens, certificates or SQL statements containing credentials.**

### Events

Surface user-visible state transitions as Kubernetes Events (visible in `kubectl describe` / `kubectl get events`), in addition to conditions and logs — they are the primary way operators observe what the reconciler did.

- Controllers hold an `events.EventRecorder` (`k8s.io/client-go/tools/events`, not the legacy `record.EventRecorder`) in a `Recorder` field, obtained from the manager via `mgr.GetEventRecorder("<name>")` and wired per subsystem in `cmd/controller/main.go`. Sub-reconcilers (`pkg/controller/galera`, `replication`, `certificate`, `maintenance`) get one via constructor injection.
- **Reason strings are centralized**: reason constants (`Reason*`) live in `api/v1alpha1/event_types.go` — reuse an existing constant or add one there; never inline a string literal. (`api/v1alpha1/event_actions.go` also defines `Action*` constants, but in practice the codebase passes the `Reason*` constant for the `action` parameter too, not an `Action*` constant.)
- Emit with `Eventf(regarding, related, eventtype, reason, action, note, args...)`: pass `corev1.EventTypeNormal` / `corev1.EventTypeWarning` for the type, and the **same** `Reason*` constant for **both** `reason` and `action` (this is the established convention across the codebase). Never put secrets in the note (same rule as Logging). For example:

  ```go
  r.recorder.Eventf(
      req.mariadb,
      nil,
      corev1.EventTypeNormal,
      mariadbv1alpha1.ReasonReplicationPrimaryToReplica, // reason
      mariadbv1alpha1.ReasonReplicationPrimaryToReplica, // action (same constant)
      "Unlocking primary '%d' and configuring it to be a replica. New primary at '%d'",
      currentPrimary,
      newPrimary,
  )
  ```

## Feature Map

Where to look when working on a specific feature:

| Feature | Docs | Key code |
|---------|------|----------|
| Replication | `docs/replication.md` | `pkg/replication/`, `pkg/controller/replication/`, `api/v1alpha1/mariadb_replication_types.go` |
| Galera | `docs/galera.md` | `pkg/galera/`, `pkg/controller/galera/`, `cmd/agent`, `cmd/init` |
| Multi-cluster topology | `docs/multi-cluster.md` | `api/v1alpha1/mariadb_multi_cluster_types.go`, `internal/controller/mariadb_controller_multicluster*.go`, `examples/manifests/multi-cluster/` |
| ExternalMariaDB | `docs/external_mariadb.md` | `api/v1alpha1/external_mariadb_types.go` |
| Maintenance mode | `docs/maintenance.md` | `MariaDBMaintenance` in `api/v1alpha1/mariadb_types.go`, `pkg/controller/maintenance/` — cordon / drainConnections / readOnly; keeps reconciling (unlike suspend) |
| Suspend | `docs/suspend.md` | `SuspendTemplate` in specs; "Suspend" phase halts the whole reconcile loop |
| Root password rotation | — | `internal/controller/mariadb_controller_root_password.go` — reconciles root password from the Secret contents (the ref itself is immutable-init), propagates to data-plane and `wsrep_sst_auth`, tracks `status.rootPasswordHash` |
| Logical backup | `docs/logical_backup.md` | `internal/controller/backup_controller.go`, `cmd/backup`, `pkg/backup/` |
| Physical backup / VolumeSnapshot | `docs/physical_backup.md` | `internal/controller/physicalbackup_controller*.go`, `pkg/volumesnapshot/` |
| PITR | `docs/pitr.md` | `api/v1alpha1/pointintimerecovery_types.go`, `internal/controller/mariadb_controller_pitr.go`, `cmd/pitr`, `pkg/binlog/` |
| Data-plane (agent/init) | `docs/data_plane.md` | `cmd/agent`, `cmd/init`, `pkg/agent/` |
| MaxScale | `docs/maxscale.md` | `internal/controller/maxscale_controller*.go`, `pkg/maxscale/` |
| TLS | `docs/tls.md` | `pkg/pki/`, `pkg/controller/certificate/`, `cmd/controller/cert_controller.go` |
| Updates | `docs/updates.md` | `updateStrategy`: `ReplicasFirstPrimaryLast` (default), `RollingUpdate`, `OnDelete`, `Never` |
| Helm charts | `docs/helm.md` | `deploy/charts/` — `mariadb-operator`, `mariadb-operator-crds`, `mariadb-cluster`; published to GitHub Pages and OCI (`oci://ghcr.io/mariadb-operator/charts/<chart>`) via `.github/workflows/helm*.yml` |

## Testing

- **Unit** (`make test`): Ginkgo/Gomega over `api/`, `pkg/`, `internal/helmtest/` (chart rendering via terratest), `internal/webhook/` (envtest).
- **Integration** (`make test-int`): `internal/controller/*_test.go` against envtest, bootstrapped by `suite_test.go`. Ginkgo labels tier the suite: `basic` (PR smoke set), `multi-cluster` (separate target), `flaky`, `finalizer`. Requires a KIND cluster prepared with `make install`, `make install-minio`, `make net` (+ `make install-azurite` for Azure specs).

### Local cluster connectivity

This section applies to host mode only; in in-cluster mode the operator uses the cluster DNS and no connectivity setup is needed.

Whether you `make run` the operator or `make test-int`, the binary runs **on your host** while the KIND cluster (and its MariaDB pods) runs inside a container — and the SQL client (`pkg/sql`) connects to the pods over their internal Kubernetes FQDNs.

Because of that host-to-container split, connectivity to the pods has to be simulated. That is what `make net` (`install-metallb` + `host`) provides:

- **MetalLB** assigns each MariaDB test Service a `type: LoadBalancer` IP pinned via a `metallb.io/loadBalancerIPs` annotation, using an IP derived from the KIND Docker network CIDR (`pkg/docker`, `hack/get_kind_cidr_prefix`). Those IPs are routable from the host because KIND's Docker bridge is directly reachable.
- **`/etc/hosts`** entries (added by `make net` → `hack/add_host.sh`) map the in-cluster FQDNs to those MetalLB IPs, so the host-side `sql.Open` resolves them.

Implications when writing integration tests: `make net` is a hard prerequisite (connections fail without it); a new MariaDB in a spec needs a unique pinned LB IP.

The pinned IPs, per-Pod LoadBalancer Services (`hack/manifests/metallb/`) and `/etc/hosts` entries exist only for the names used by the test suites (e.g. `mariadb-repl` in the `default` namespace), so reuse those names when testing manually against a host-run operator.

### Local KIND troubleshooting

The integration suite runs the operator **in-process** against the existing cluster: `suite_test.go` sets `UseExistingCluster: true` (it does not bring up its own control plane) and starts the manager with `k8sManager.Start` (`internal/controller/suite_test.go:103,365`). So `make cluster`, `make install`, `make install-minio` and `make net` must all be in place before `make test-int`. A focused single-spec run still takes several minutes (BeforeSuite boots the initial fixtures and each switchover/failover spec has a 300s `Eventually` window) — don't call it hung early.

Before each run, clear the three setup failures that masquerade as test regressions:

- **A stray process holding `:8080` breaks BeforeSuite.** The in-process manager binds `:8080` (controller-runtime's default metrics address; the operator binary's `--metrics-addr` defaults to the same, `cmd/controller/main.go:118`). A leftover `make run`, `make webhook` or `cert-controller` — or another agent's task sharing the host — makes `k8sManager.Start` fail. Find it with `lsof -i:8080 -sTCP:LISTEN` and kill it before re-running.
- **Interrupted runs leave orphan fixtures → `already exists` (409) on the next run.** `testCreateInitialData` (`internal/controller/suite_test.go:372`) seeds shared CRs and Secrets; a run killed mid-flight can leave a `MariaDB` (e.g. `mdb-test`) plus the Secrets it generated (`password`, SSEC, cert) behind, which the next run cannot re-create. Delete the leftover CR and Secrets, or delete and recreate the test namespace. Nuclear reset: `make cluster-delete && make cluster && make install && make install-minio && make net`.
- **A missing operator SA token masquerades as a replication bug.** The in-process manager authenticates to the in-cluster agent over the token file at `MARIADB_OPERATOR_SA_PATH` (`make/dev.mk:3`, default `/tmp/mariadb-operator/token`). `make serviceaccount` (`hack/create_serviceaccount.sh`) creates it — it is part of `make install` but **not** a prerequisite of the `test-int*` targets. When it is missing or stale (e.g. after `make cluster`), every agent-client call fails at V(1) once a second, the 60s poll in `ensureReplicationConfiguredInPod` (`internal/controller/mariadb_controller_init.go:440`) burns its budget, and the replica-cluster spec dies with `context deadline exceeded` — nothing in the operator log points at the cause. Re-run `make serviceaccount` (it re-extracts the token from the current cluster's SA secret).

Other environment failures that look like operator bugs:

| Symptom | Cause | Fix |
|---|---|---|
| `lookup <pod>.<service>.default.svc.cluster.local ... no such host` | `/etc/hosts` lost the `make net` entries (e.g. after the host or dev container restarted) | `make host` |
| Backup Job fails with `The specified bucket does not exist` | MinIO installed before the bucket was added to `hack/config/minio.yaml` | `make install-minio` |
| Azure (ABS) specs time out | Azurite not installed | `make install-azurite` |
| `helmtest` fails with missing chart dependencies | Chart CRDs not generated | `make helm-crds` before `make test` |
| envtest fails to start (`etcd`/`kube-apiserver` not found) | Tests run with bare `go test` | Use `make test` / `make test-int`, which set up envtest |

kubectl gotchas that burn cycles:

- **Use the real CRD short names** — `mdb` (MariaDB), `emdb` (ExternalMariaDB), `mxs` (MaxScale), `pitr` (PointInTimeRecovery); also `umdb`, `gmdb`, `dmdb`, `bmdb`, `pbmdb`, `rmdb`, `smdb`, `cmdb`. `msx` and `ext` **do not exist**: `kubectl get mdb,msx,ext` errors on the bad name, and piping stderr to `/dev/null` hides it so it looks like "no CRs". Don't mask kubectl stderr while hunting for state.
- **`make dump`** dumps CRs, pods, events and operator logs in one shot — the first stop when a spec is stuck.
- **A wedged rejoin is not in the operator log.** `StartSlave` returns success while the replica SQL thread fails asynchronously, so a stuck switchover shows no operator-level error. The real signal is in the rejoining pod's `SHOW REPLICA STATUS` (`Last_Errno`/`Last_Error`), which the agent liveness probe reads (a failing probe restarts the pod and loops `Enabling readonly`). Compare `status.currentPrimary` against the expected ordinal to tell "switchover never happened" from "primary moved but the old primary won't rejoin".

When a spec appears stuck with no error in the log:

- **The suite logs at InfoLevel.** The controller's per-second poll failures are V(1) and invisible by default (`internal/controller/suite_test.go:76`). Temporarily bump that line to `zapcore.DebugLevel` to surface them, then revert before committing.
- **A green run prints a compact log.** Ginkgo only dumps each spec's writer buffer (the controller logs) on failure or with `--v`; a few KB of log for a 10-spec run is a pass, not truncation. Pass `TEST_ARGS="... --v"` to confirm a flow actually executed in a green run.
- **The multi-cluster describes are `Ordered`** (`internal/controller/mariadb_controller_multicluster_test.go:87`): each spec applies the fixtures the later ones consume, so an early failure blocks every later spec (including the switchover spec), and `--focus` must target the whole container, not a single later spec.
- **`kind load` may fail with containerd "content digest not found"** on some host Docker/containerd combinations. Workaround for data-plane images (`RELATED_IMAGE_*`): pull them into the node's containerd directly — `docker exec mdb-control-plane crictl pull <image>`.

## GitHub access

Reading PRs and issues, and pushing or posting when asked, goes through one of the following, tried in order and falling through only when the previous one is unavailable:

1. **Project-scoped GitHub MCP tools** (`mcp__github-mariadb-operator__*`). They may be deferred tools whose schema has to be loaded before calling them.
2. **`gh` CLI with the project-specific token**: `GH_TOKEN="$GITHUB_MARIADB_OPERATOR_TOKEN"`.
3. **Generic GitHub MCP tools** (`mcp__github__*`).
4. **`gh` CLI with default credentials** as the last resort.

Pass `--repo mariadb-operator/mariadb-operator` explicitly to `gh` when working from a fork, as the bare command can resolve to the fork instead.

## Dependency updates (Renovate)

Dependencies are updated by Renovate (Mend app) with `.github/renovate.json`; Dependabot is not used. **This section is the source of truth for the grouping and automerge policy**: change it together with `.github/renovate.json`.

- **Schedule**: weekdays 00:00–08:00 `Europe/Madrid`, with no hourly PR limit and up to 20 open PRs. Vulnerability fixes ignore the schedule and wait at least 1 day after release (`vulnerabilityAlerts.minimumReleaseAge`).
- **Automerge**: every update is merged by Renovate once all PR checks are green, except **major operand updates** and the **`docs` group**, which need a human. `platformAutomerge` is `false` because `main` has no required status checks, so Renovate checks CI itself before merging. The Renovate app must be allowed to bypass the `main` review requirement. Renovate commits are not semantic (`semanticCommits: disabled`).
- **Groups** (one PR each):

| Group | Members |
|-------|---------|
| `kubernetes` | `k8s.io/*` modules (except `utils`, `klog`, `kube-openapi`), controller-runtime, controller-tools (`CONTROLLER_GEN_VERSION`), kind, `kindest/node`, kubectl, envtest (`KUBERNETES_VERSION`) |
| `docs` | `KUBE_API_VERSION` in `make/gen.mk` only (major.minor of `kubernetes/kubernetes`). Never automerged: the bump only rewrites doc links, so Artifacts fails until a human runs `make gen` on the Renovate branch and pushes |
| `go` | `go` directive in `go.mod`, `golang` images in the Dockerfiles, devcontainer Go image |
| `ginkgo` | `github.com/onsi/ginkgo/v2` module and CLI (`GINKGO_VERSION`), `github.com/onsi/gomega` |
| `azure-sdk-for-go` | `github.com/Azure/azure-sdk-for-go/*` modules |
| `operands` | `RELATED_IMAGE_*` and `MARIADB_DEFAULT_VERSION` in the `Makefile`, together with their copies in the Helm chart `values.yaml`/`README.md`, `examples/manifests`, `config/samples`, `config/manager/manager.yaml`, `docs/*.md` and `.vscode/launch.json`. Major updates go to a separate `major-operands` PR |

The same dependency in several files (e.g. `golangci-lint` in `make/deps.mk` and `ci.yml`) is always updated in a single PR.

**Where versions are detected**: built-in managers cover `go.mod`, Dockerfiles, GitHub Actions, the devcontainer, Helm values, kustomizations and Kubernetes manifests in `examples/manifests`, `config/samples`, `hack/manifests` and `demos`. Everything else uses the `customManagers` in `.github/renovate.json`.

**Pinning a new version** in `make/*.mk`, `demos/**/Makefile`, `hack/*.sh` or a workflow `env`: add the annotation on the line right above the variable. The optional fields go in this order:

```makefile
# renovate: datasource=<datasource> depName=<name> [registryUrl=<url>] [versioning=<versioning>] [extractVersion=<regex>]
FOO_VERSION ?= v1.2.3
```

**Adding an operand image**: keep its `RELATED_IMAGE_<X>_NAME` line right above `RELATED_IMAGE_<X>_VERSION` in the `Makefile`, and add the image name to the `operands` package rules and to the docs regex in `.github/renovate.json`.

**Not managed by Renovate** (update by hand): `MARIADB_DOCKER_COMMIT_HASH` (needs `make embed-entrypoint`), the operator's own images, `examples/flux`, `hack/manifests/catalog` (local OLM catalog dev fixture with unpublished images) and `docs/releases` and the `hack/migrate_*.sh` scripts.

**Codegen**: updates to codegen tools (controller-gen, crd-ref-docs, helm-docs, kustomize) can change generated files. The Artifacts job then fails and the PR is not merged: check out the Renovate branch, run `make gen` and push.

**Validating changes** to `.github/renovate.json` or to any `# renovate:` annotation, before pushing (both need Docker only):

1. `make renovate-validate`: strict schema validation of `.github/renovate.json`. It must print `Config validated successfully`.
2. `make renovate-dry-run`: runs Renovate against the working tree, including uncommitted changes, without touching GitHub. It prints one line per planned update: `<branch>  <dep> <current> -> <new> [<updateType>]  <file>`. Set `GITHUB_COM_TOKEN` (e.g. `GITHUB_COM_TOKEN=$(gh auth token)`) or GitHub-hosted dependencies are skipped because of rate limits. The full debug log is written to `bin/renovate-dry-run.log`.

In the dry-run output, check that a new or changed dependency shows up, that it lands in the expected branch (`renovate/<group>` for groups) and that it is updated in every file that has a copy of it. A dependency that is missing from the output was either not detected or is already up to date: search the log for its `depName` to see which.

## CI — what a PR must pass

`.github/workflows/ci.yml` (docs/examples/markdown-only changes are skipped by a noop detector):

1. **Lint** — golangci-lint
2. **Typos** — `crate-ci/typos` over `api/ cmd/ internal/ pkg/`
3. **Build** — `make build` + `make docker-build`
4. **Unit tests** — `make helm-crds` + `make test`
5. **Integration tests** — `make test-int-basic` on regular PRs; full `test-int` + `test-int-multi-cluster` on `main` and `release*`/`feature*`/`fix*` branches
6. **Artifacts** — runs `make gen` and **fails if any generated file differs from what is committed**, plus `make crd-size` (900KB limit)

`.github/workflows/helm.yml` additionally lints/installs the three charts with chart-testing. Before pushing: `make gen && make lint && make test` at minimum.

## Gotchas and Non-obvious Rules

- **Phase order is load-bearing**: adding/moving phases in `mariadb_controller.go` changes bootstrap and recovery semantics. Understand a phase's dependencies before repositioning it.
- **Chart RBAC is NOT generated — promote it manually**: `//+kubebuilder:rbac:` markers only regenerate `config/rbac/role.yaml` (via `make manifests`/`make gen`). The Helm chart's RBAC under `deploy/charts/mariadb-operator/templates/` is templated (Helm conditionals like `currentNamespaceOnly`), so codegen cannot write it. When you add or change RBAC markers, manually replicate the new rules into the chart's templated RBAC files — `operator/rbac.yaml` (cluster-wide) **and** `operator/rbac-namespace.yaml` (namespace-scoped), plus the `cert-controller`/`webhook` variants if they are affected. The Artifacts CI job will not catch a missing promotion; a chart-deployed operator will fail at runtime with authorization errors.
- **CRD size budget**: the combined CRDs must stay under 900KB (`make crd-size`). Large inlined OpenAPI schemas (e.g. embedding full PodSpec-like structs) can blow the 1MB Kubernetes limit; the repo uses trimmed-down local copies of Kubernetes types in `api/v1alpha1/kubernetes_types.go` partly for this reason.
- **Single multi-command binary**: `cmd/controller` root command *is* the operator; `webhook` and `cert-controller` are subcommands, `backup` nests a `restore` subcommand, and `agent`/`init` have `replication`/`galera` subcommands.
- **Related images are external**: MariaDB, MaxScale and exporter images are not built here — they come from `RELATED_IMAGE_*` env vars set at deploy time (defaults in the root `Makefile`).
- **Suspend vs maintenance**: `spec.suspend` stops reconciliation entirely; `spec.maintenance` keeps reconciling while cordoning/draining/setting read-only. Don't conflate them.
- **Webhooks don't default**: defaulting happens in the controller's `Spec` phase (`setSpecDefaults`) and API helper methods, not in mutating webhooks (there are none).

## Safety Guardrails

**This operator manages production databases. Bugs can cause data loss, downtime or split-brain.**

### Secrets and credentials

- Never commit passwords, tokens, private keys or certificates. Credentials are always consumed via `SecretKeyRef`-style references; generated passwords come from `pkg/password`.
- Never write secret values into status, events, annotations or error messages (see Logging for what counts as a secret and the never-log rule).
- Test fixtures use obviously fake credentials (e.g. `MariaDB11!`); keep it that way.

### Backward compatibility

- Do not remove or rename existing spec/status fields, CRD kinds, or enum values. Deprecate instead, keeping old fields functional.
- New spec fields must be optional with safe defaults so existing CRs are unaffected on upgrade.
- Do not change defaults in ways that alter behavior of existing clusters, and do not tighten validation (webhook or CEL) so that previously-valid stored objects fail on update.
- Respect existing immutability contracts (the immutability struct tags): making a mutable field immutable, or vice versa, is a breaking change.
- Kubernetes object names, labels and selectors generated by `pkg/builder` are contracts — changing them orphans or recreates resources in running clusters (StatefulSet selectors are immutable).

### Database availability and data loss

- Be extremely careful in replica recovery, switchover and Galera recovery logic (`pkg/replication/`, `pkg/galera/`, `pkg/controller/galera/`): wrong sequencing risks split-brain or unrecoverable clusters. Quorum-affecting operations must check cluster state first.
- When changing primaries or writing to a primary, ensure replicas are in sync (`WaitForReplicaGtid`) before proceeding.
- Do not weaken backup/restore semantics: PITR depends on gapless binlog archival; restore flows coordinate multi-step sequences that must not be interrupted mid-way.
- Do not remove or reorder finalizer logic casually — it implements ordered cleanup of SQL resources, PVCs and snapshots (mechanism under Kubernetes best practices).

### Rolling restarts

- **Avoid touching the StatefulSet Pod template unless the feature requires it.** Any Pod template change triggers a rolling update of every MariaDB cluster managed by an upgraded operator (per `spec.updateStrategy`). Prefer changes that don't alter the template hash (e.g. lazily-read Secrets/ConfigMaps, agent API calls) over env/volume/container mutations.
- The same applies to Services and selector labels: churn there can drop client connections (cordon logic manipulates endpoint selectors deliberately — don't interfere with it accidentally).

### CI is the gate

- Every PR must pass all CI checks (see CI — what a PR must pass); run `make gen && make lint && make test` before pushing.
- Never merge with a red Artifacts job by hand-editing generated files — fix the source and regenerate.
