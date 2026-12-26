MARIADB_OPERATOR_NAME ?= mariadb-operator
MARIADB_OPERATOR_NAMESPACE ?= default
MARIADB_OPERATOR_SA_PATH ?= /tmp/mariadb-operator/token
WATCH_NAMESPACE ?= ""
KUBEBUILDER_ASSETS ?= "$(shell $(ENVTEST) use $(KUBERNETES_VERSION) -p path)"

ENV ?= \
	RELATED_IMAGE_MARIADB=$(RELATED_IMAGE_MARIADB) \
	RELATED_IMAGE_MARIADB_NAME=$(RELATED_IMAGE_MARIADB_NAME) \
	RELATED_IMAGE_MAXSCALE=$(RELATED_IMAGE_MAXSCALE) \
	RELATED_IMAGE_EXPORTER=$(RELATED_IMAGE_EXPORTER) \
	RELATED_IMAGE_EXPORTER_MAXSCALE=$(RELATED_IMAGE_EXPORTER_MAXSCALE) \
	MARIADB_GALERA_LIB_PATH=$(MARIADB_GALERA_LIB_PATH) \
	MARIADB_OPERATOR_IMAGE=$(IMG) \
	MARIADB_OPERATOR_NAME=$(MARIADB_OPERATOR_NAME) \
	MARIADB_OPERATOR_NAMESPACE=$(MARIADB_OPERATOR_NAMESPACE) \
	MARIADB_OPERATOR_SA_PATH=$(MARIADB_OPERATOR_SA_PATH) \
	MARIADB_DEFAULT_VERSION=$(MARIADB_DEFAULT_VERSION) \
	WATCH_NAMESPACE=$(WATCH_NAMESPACE) \
	KUBEBUILDER_ASSETS=$(KUBEBUILDER_ASSETS)

TEST_ARGS ?=
TEST_TIMEOUT ?= 1h10m
TEST ?= $(ENV) $(GINKGO) --coverprofile=cover.out --timeout $(TEST_TIMEOUT) $(TEST_ARGS)

GOCOVERDIR ?= .

PPROF_ADDR ?= ":6060"

.PHONY: test
test: envtest ginkgo ## Run unit tests.
	$(TEST) ./api/... ./pkg/... ./internal/helmtest/... ./internal/webhook/...

.PHONY: test-int-basic
test-int-basic: require-host-mode envtest ginkgo ## Run integration tests with label 'basic'
	$(MAKE) TEST_ARGS="--label-filter=basic" test-int

.PHONY: test-int
test-int: require-host-mode envtest ginkgo ## Run integration tests, excluding feature-specific tests.
	$(TEST) --label-filter="!multi-cluster" ./internal/controller/...

.PHONY: test-int-multi-cluster
test-int-multi-cluster: require-host-mode envtest ginkgo ## Run multi-cluster integration tests.
	$(TEST) --label-filter="multi-cluster" ./internal/controller/...

.PHONY: test-api
test-api: envtest ginkgo ## Run api unit tests.
	$(TEST) ./api/...

.PHONY: test-pkg
test-pkg: envtest ginkgo ## Run pkg unit tests.
	$(TEST) ./pkg/...

.PHONY: test-helm
test-helm: envtest ginkgo ## Run helm unit tests.
	$(TEST) ./internal/helmtest/...

.PHONY: test-webhook
test-webhook: envtest ginkgo ## Run webhook unit tests.
	$(TEST) ./internal/webhook/...

.PHONY: cover
cover: ## Generate and view coverage report.
	@$(GO) tool cover -html=cover.out -o=cover.html
	open cover.html

##@ Lint

.PHONY: lint
lint: golangci-lint ## Lint.
	$(GOLANGCI_LINT) run

##@ Release

.PHONY: release
release: goreleaser ## Test release locally.
	$(GORELEASER) release --snapshot --clean

##@ Run

RUN_FLAGS ?= --log-dev --log-level=info --log-time-encoder=iso8601
# RUN_FLAGS ?= --log-dev --log-level=info --log-time-encoder=iso8601 --pprof --pprof-addr=$(PPROF_ADDR)
# RUN_ENV ?= \
# 	MARIADB_OPERATOR_LOG_DEV=true \
# 	MARIADB_OPERATOR_LOG_LEVEL=DEBUG \
# 	MARIADB_OPERATOR_LOG_TIME_ENCODER=iso8601

.PHONY: run
run: require-host-mode lint ## Run a controller from your host.
	$(ENV) $(RUN_ENV) $(GO) run cmd/controller/*.go $(RUN_FLAGS)

WEBHOOK_FLAGS ?= --log-dev --log-level=debug --log-time-encoder=iso8601 \
	--ca-cert-path=$(CA_CERT) --cert-dir=$(WEBHOOK_PKI_DIR) \
	--validate-cert=false
.PHONY: webhook
webhook: require-host-mode lint cert-webhook ## Run a webhook from your host.
	$(GO) run cmd/controller/*.go webhook $(WEBHOOK_FLAGS)

# CERT_CONTROLLER_FLAGS ?= --log-dev --log-level=debug --log-time-encoder=iso8601 \
# 	--ca-lifetime=26280h --cert-lifetime=2160h --renew-before-percentage=33 --requeue-duration=5m
CERT_CONTROLLER_FLAGS ?= --log-dev --log-level=debug --log-time-encoder=iso8601 \
	--ca-lifetime=1h --cert-lifetime=1m --renew-before-percentage=33 --requeue-duration=30s
.PHONY: cert-controller
cert-controller: require-host-mode lint ## Run a cert-controller from your host.
	$(GO) run cmd/controller/*.go cert-controller $(CERT_CONTROLLER_FLAGS)

BACKUP_ENV ?= AWS_ACCESS_KEY_ID=mariadb-operator AWS_SECRET_ACCESS_KEY=RustFS11!
BACKUP_COMMON_FLAGS ?= --path=backup --target-file-path=backup/0-backup-target.txt \
	--s3 --s3-bucket=backups --s3-endpoint=rustfs:9000 --s3-region=us-east-1 --s3-tls --s3-ca-cert-path=/tmp/pki/ca/tls.crt \
	--compression=gzip --log-dev --log-level=debug --log-time-encoder=iso8601

BACKUP_FLAGS ?= --max-retention=8h $(BACKUP_COMMON_FLAGS)
.PHONY: backup
backup: lint ## Run backup from your host.
	$(BACKUP_ENV) $(GO) run cmd/controller/*.go backup $(BACKUP_FLAGS)

RESTORE_FLAGS ?= --target-time=1970-01-01T00:00:00Z $(BACKUP_COMMON_FLAGS)
.PHONY: restore
restore: lint ## Run restore from your host.
	$(BACKUP_ENV) $(GO) run cmd/controller/*.go backup restore $(RESTORE_FLAGS)

.PHONY: local-dir
local-dir: ## Create config and state directories for local development.
	mkdir -p mariadb/config
	mkdir -p mariadb/state
	mkdir -p binlogs/

POD_ENV ?= \
	CLUSTER_NAME=cluster.local  \
	POD_NAME=mariadb-galera-0 \
	POD_NAMESPACE=default \
	POD_IP=10.244.0.36  \
	MARIADB_NAME=mariadb-galera \
	MARIADB_ROOT_PASSWORD=MariaDB11! \
	MYSQL_TCP_PORT=3306 \
	KUBECONFIG=$(HOME)/.kube/config

INIT_FLAGS ?= $(RUN_FLAGS) --config-dir=mariadb/config --state-dir=mariadb/state
.PHONY: init
init: local-dir ## Run init from your host.
	$(POD_ENV) $(GO) run cmd/controller/*.go init $(INIT_FLAGS)

# AGENT_AUTH_FLAGS ?= --kubernetes-auth=true --kubernetes-trusted-name=mariadb-galera --kubernetes-trusted-namespace=default
AGENT_AUTH_FLAGS ?=
AGENT_FLAGS ?= $(RUN_FLAGS) $(AGENT_AUTH_FLAGS) --config-dir=mariadb/config --state-dir=mariadb/state
.PHONY: agent
agent: local-dir ## Run agent from your host.
	$(POD_ENV) $(GO) run cmd/controller/*.go agent $(AGENT_FLAGS)

PITR_ENV ?= AWS_ACCESS_KEY_ID=mariadb-operator AWS_SECRET_ACCESS_KEY=RustFS11!
PITR_FLAGS ?= --path=binlogs --target-file-path=binlogs/0-binlog-target.txt \
	--start-gtid=0-10-1 --target-time=2027-01-20T10:00:00Z \
	--s3-bucket=binlogs --s3-prefix=mariadb --s3-endpoint=rustfs-svc.rustfs.svc.cluster.local:9000 --s3-region=us-east-1 \
	--s3-tls --s3-ca-cert-path=/tmp/pki/ca/rustfs.crt \
	--compression=gzip
.PHONY: pitr
pitr: local-dir ## Run PITR from your host.
	$(PITR_ENV) $(GO) run cmd/controller/*.go pitr $(PITR_FLAGS)

CLIENT_FLAGS ?= --host=mariadb-repl-primary.default.svc.cluster.local --port=3306 \
	--username=root --password=MariaDB11! --database=test --table=test --timeout=3s
# 	--ca-cert=ca.crt
.PHONY: client
client: ## Run sample client application in insert mode.
	$(GO) run hack/client/*.go $(CLIENT_FLAGS) --mode=insert --insert-interval=1s

.PHONY: client-validate
client-validate: ## Run sample client application in validate mode.
	$(GO) run hack/client/*.go $(CLIENT_FLAGS) --mode=validate --validate-threshold=1s

##@ Dump

DUMP_NAMESPACE ?= default
.PHONY: dump
dump:  ## Dump cluster state for debugging purposes
	@printf "\n========================================\n"
	@printf "                SERVICES\n"
	@printf "========================================\n\n"
	@$(KUBECTL) get svc -n $(DUMP_NAMESPACE)

	@printf "\n========================================\n"
	@printf "                  PODS\n"
	@printf "========================================\n\n"
	@$(KUBECTL) get pods -n $(DUMP_NAMESPACE) -o wide

	@printf "\n========================================\n"
	@printf "               CUSTOM RESOURCES\n"
	@printf "========================================\n\n"
	@$(KUBECTL) get mariadbs,maxscales,backups,physicalbackups -n $(DUMP_NAMESPACE) -o wide

	@printf "\n========================================\n"
	@printf "           DESCRIBING MARIADBS\n"
	@printf "========================================\n\n"
	@for mdb in $$($(KUBECTL) get mdb -n $(DUMP_NAMESPACE) -o jsonpath='{.items[*].metadata.name}'); do \
		printf "\n---- Describing MariaDB: $$mdb ----\n\n"; \
		$(KUBECTL) describe mdb $$mdb -n $(DUMP_NAMESPACE); \
	done

	@printf "\n========================================\n"
	@printf "           DESCRIBING MAXSCALES\n"
	@printf "========================================\n\n"
	@for maxscale in $$($(KUBECTL) get maxscale -n $(DUMP_NAMESPACE) -o jsonpath='{.items[*].metadata.name}'); do \
		printf "\n---- Describing MaxScale: $$maxscale ----\n\n"; \
		$(KUBECTL) describe maxscale $$maxscale -n $(DUMP_NAMESPACE); \
	done

	@printf "\n========================================\n"
	@printf "           DESCRIBING BACKUPS\n"
	@printf "========================================\n\n"
	@for backup in $$($(KUBECTL) get backups -n $(DUMP_NAMESPACE) -o jsonpath='{.items[*].metadata.name}'); do \
		printf "\n---- Describing Backup: $$backup ----\n\n"; \
		$(KUBECTL) describe backups $$backup -n $(DUMP_NAMESPACE); \
	done

	@printf "\n========================================\n"
	@printf "        DESCRIBING PHYSICAL BACKUPS\n"
	@printf "========================================\n\n"
	@for backup in $$($(KUBECTL) get physicalbackups -n $(DUMP_NAMESPACE) -o jsonpath='{.items[*].metadata.name}'); do \
		printf "\n---- Describing Physical Backup: $$backup ----\n\n"; \
		$(KUBECTL) describe physicalbackup $$backup -n $(DUMP_NAMESPACE); \
	done

	@printf "\n========================================\n"
	@printf "         DESCRIBING STATEFULSETS\n"
	@printf "========================================\n\n"
	@for sts in $$($(KUBECTL) get statefulset -n $(DUMP_NAMESPACE) -o jsonpath='{.items[*].metadata.name}'); do \
		if [[ "$$sts" == csi* ]]; then continue; fi; \
		printf "\n---- Describing StatefulSet: $$sts ----\n\n"; \
		$(KUBECTL) describe statefulset $$sts -n $(DUMP_NAMESPACE); \
	done

	@printf "\n========================================\n"
	@printf "           DESCRIBING PODS\n"
	@printf "========================================\n\n"
	@for pod in $$($(KUBECTL) get pods -n $(DUMP_NAMESPACE) -o jsonpath='{.items[*].metadata.name}'); do \
		if [[ "$$pod" == csi* ]]; then continue; fi; \
		printf "\n---- Describing Pod: $$pod ----\n\n"; \
		$(KUBECTL) describe pod $$pod -n $(DUMP_NAMESPACE); \
	done

	@printf "\n========================================\n"
	@printf "                 EVENTS\n"
	@printf "========================================\n\n"
	@$(KUBECTL) get events -n $(DUMP_NAMESPACE) --sort-by=.metadata.creationTimestamp

	@printf "\n========================================\n"
	@printf "                LOGS\n"
	@printf "========================================\n\n"
	@for pod in $$($(KUBECTL) get pods -n $(DUMP_NAMESPACE) -o jsonpath='{.items[*].metadata.name}'); do \
		if [[ "$$pod" == csi* ]]; then continue; fi; \
		printf "\n---- Logs for $$pod ----\n\n"; \
		$(KUBECTL) logs $$pod -n $(DUMP_NAMESPACE) --all-containers=true || true; \
	done

##@ Profile

PPROF_SAMPLE ?= heap
PPROF_FILE ?= pprof.out
PPROF_HTTP_ADDR ?= ":6061"

.PHONY: pprof-sample
pprof-sample: ## Get pprof sample.
	curl -s http://localhost$(PPROF_ADDR)/debug/pprof/$(PPROF_SAMPLE) > $(PPROF_FILE)

.PHONY: pprof
pprof: pprof-sample ## Start pprof HTTP server.
	$(GO) tool pprof -http=$(PPROF_HTTP_ADDR) $(PPROF_FILE)
