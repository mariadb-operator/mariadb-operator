##@ Renovate

# renovate: datasource=docker depName=renovate/renovate versioning=regex:^(?<major>\d+)$
RENOVATE_IMG ?= renovate/renovate:45
RENOVATE_CONFIG ?= .github/renovate.json
RENOVATE_LOG ?= $(LOCALBIN)/renovate-dry-run.log
RENOVATE_BRANCHES_JQ = select(.msg == "packageFiles with updates") | .config[][] | .packageFile as $$f | .deps[] | . as $$d | (.updates // [])[] | "\(.branchName)\t\($$d.depName) \($$d.currentValue) -> \(.newValue // .newDigest) [\(.updateType)]\t\($$f)"

.PHONY: renovate-validate
renovate-validate: ## Validate the Renovate configuration.
	$(DOCKER) run --rm -i --entrypoint sh $(RENOVATE_IMG) -c \
		'cat > /tmp/renovate.json && renovate-config-validator --strict /tmp/renovate.json' < $(RENOVATE_CONFIG)

.PHONY: renovate-dry-run
renovate-dry-run: jq $(LOCALBIN) ## Run Renovate in dry-run mode against the working tree and print the planned branches. Set GITHUB_COM_TOKEN to avoid GitHub rate limits.
	@git ls-files -z -co --exclude-standard | tar --null -T - -c | \
	$(DOCKER) run --rm -i -e GITHUB_COM_TOKEN -e LOG_LEVEL=debug -e LOG_FORMAT=json --entrypoint sh $(RENOVATE_IMG) -c \
		'mkdir -p /tmp/repo && cd /tmp/repo && tar -x && git init -q && git add --force -A && \
		git -c user.name=renovate -c user.email=renovate@localhost commit -qm local && \
		renovate --platform=local --dry-run=lookup' > $(RENOVATE_LOG) 2>&1 || \
		{ tail -n 20 $(RENOVATE_LOG); exit 1; }
	@$(JQ) -r 'select(.level >= 40) | "WARN: \(.msg)"' $(RENOVATE_LOG) | sort -u
	@$(JQ) -r '$(RENOVATE_BRANCHES_JQ)' $(RENOVATE_LOG) | sort -u
	@echo "Full log: $(RENOVATE_LOG)"
