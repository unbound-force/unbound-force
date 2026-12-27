.PHONY: check build test lint install
.PHONY: coverage ensure-gaze crapload crapload-baseline crapload-check crap-gate
.PHONY: coverage-gate plugin-test

check: lint test build coverage-gate plugin-test

build:
	go build ./...

test:
	go test -race -count=1 ./...

lint:
	go vet ./...
	if command -v golangci-lint > /dev/null; then golangci-lint run; else echo "golangci-lint not installed, skipping"; fi

install:
	go build -o $(shell go env GOPATH)/bin/unbound-force ./cmd/unbound-force/
	ln -sf $(shell go env GOPATH)/bin/unbound-force $(shell go env GOPATH)/bin/uf

##@ Coverage Gate (scope-based)

COVERAGE_GATE_MANIFEST := coverage-gate.json

coverage-gate: coverage ## enforce scope-based coverage thresholds on changed packages
	go run ./cmd/coverage-gate -manifest $(COVERAGE_GATE_MANIFEST) -profile $(GAZE_COVERPROFILE)

##@ Plugin Tests (TypeScript)

# plugin-test installs through an exact-pinned npm 11: node 22's bundled
# npm 10.9.9 crashes in Arborist ("Cannot read properties of null
# (reading 'edgesOut')") building the lockless tree for the vitest 5
# peer graph. uf init avoids the crash by shipping no devDependencies.
# Twin of the npm pin in .github/workflows/ci_security.yml
# (osv_plugin_transitive job); keep the two in sync.
PLUGIN_TEST_NPM ?= npx -y npm@11.6.2

plugin-test: ## run TypeScript plugin unit, integration, smoke, and coverage checks
	cd .opencode && $(PLUGIN_TEST_NPM) install --ignore-scripts --no-package-lock --no-audit --no-fund && npx vitest run --coverage
	@test ! -e .opencode/package-lock.json || { echo 'package-lock.json must not exist after plugin-test'; exit 1; }

##@ Instruction Lint (agents, commands, skills, packs)

.PHONY: lint-instructions
lint-instructions: ## static checks on agent/command/skill/pack prose (add --strict to fail on warnings)
	.uf/scripts/instruction-lint $(ARGS)

##@ Shipped Speckit and OpenSpec files

.PHONY: ship-spec-files check-shipped
ship-spec-files: ## regenerate the shipped files from the installed specify and openspec (needs OpenCode and a model)
	go run ./cmd/spec-files generate

check-shipped: ## compare the shipped files with the stock files of the supported versions (no model)
	go run ./cmd/spec-files check

##@ Command Evals (not part of check; need ENMAAS_KEY)

EVAL_OUT ?= $(HOME)/.cache/uf-eval/out/local

.PHONY: eval eval-fast eval-deps
eval-deps: ## install the .opencode plugin dependencies evals link into each run
	cd .opencode && $(PLUGIN_TEST_NPM) install --ignore-scripts --no-package-lock --no-audit --no-fund

eval: eval-deps ## run every command eval fixture (council fixtures take up to 90 minutes each)
	.eval/run.sh --output $(EVAL_OUT) $(ARGS)

eval-fast: eval-deps ## run the argument-rejection eval fixtures (a few minutes)
	.eval/run.sh --only '^review-council-reject-' --output $(EVAL_OUT) $(ARGS)

.PHONY: eval-scenarios
eval-scenarios: ## build every council eval scenario and check its answer key, offline (no model calls)
	.eval/check-scenarios.sh

FIELD_DIRS ?=
FIELD_OWNER ?= unbound-force
FIELD_OUT ?= .uf/field

.PHONY: eval-field eval-field-test
eval-field: ## label council finding outcomes from fleet checkouts (FIELD_DIRS=dir...; needs gh; read-only)
	@test -n "$(FIELD_DIRS)" || { echo "set FIELD_DIRS to fleet checkouts or the folders holding them" >&2; exit 2; }
	go run ./cmd/field-outcomes collect -owner '$(FIELD_OWNER)' -out $(FIELD_OUT) $(FIELD_DIRS)

eval-field-test: ## offline tests of the council field-outcomes tool
	go test -race -count=1 ./internal/fieldoutcomes/ ./cmd/field-outcomes/

##@ CRAP Load Monitoring

GAZE_VERSION ?= latest
GAZE_BASELINE := .gaze/baseline.json
GAZE_COVERPROFILE := coverage.out
GAZE_NEW_FUNC_THRESHOLD ?= 30

coverage: ## run tests with coverage profile
	go test -race -count=1 -coverprofile=$(GAZE_COVERPROFILE) ./...

ensure-gaze: ## install gaze if not present
	@command -v gaze >/dev/null 2>&1 || \
		(echo "Installing gaze..." && go install github.com/unbound-force/gaze/cmd/gaze@$(GAZE_VERSION))

crapload: ensure-gaze coverage ## run CRAP and GazeCRAP analysis (human-readable)
	gaze crap --format=text --coverprofile=$(GAZE_COVERPROFILE) ./...

crapload-baseline: ensure-gaze coverage ## generate baseline in .gaze/baseline.json
	@mkdir -p .gaze
	@REPO_ROOT=$$(pwd); \
	gaze crap --format=json --coverprofile=$(GAZE_COVERPROFILE) ./... | \
		jq --arg root "$$REPO_ROOT/" '(.scores[],.summary.worst_crap[]?,.summary.worst_gaze_crap[]?) |= (.file |= ltrimstr($$root))' > $(GAZE_BASELINE)
	@echo "Baseline written to $(GAZE_BASELINE)"

crapload-check: ensure-gaze coverage ## check for CRAP regressions against baseline
	@if [ ! -f $(GAZE_BASELINE) ]; then \
		echo "ERROR: Baseline file $(GAZE_BASELINE) not found. Run 'make crapload-baseline' first."; \
		exit 1; \
	fi
	@REPO_ROOT=$$(pwd); \
	gaze crap --format=json --coverprofile=$(GAZE_COVERPROFILE) ./... | \
		jq --arg root "$$REPO_ROOT/" '(.scores[],.summary.worst_crap[]?,.summary.worst_gaze_crap[]?) |= (.file |= ltrimstr($$root))' > /tmp/crapload-current.json
	@echo "Comparing against baseline..."
	@jq -r '.scores[] | "\(.file):\(.function) \(.crap) \(.gaze_crap // 0)"' $(GAZE_BASELINE) | sort > /tmp/crapload-baseline.txt
	@jq -r '.scores[] | "\(.file):\(.function) \(.crap) \(.gaze_crap // 0)"' /tmp/crapload-current.json | sort > /tmp/crapload-current.txt
	@REGRESSIONS=0; \
	while IFS=' ' read -r func crap gaze_crap; do \
		baseline_crap=$$(grep -F "$$func " /tmp/crapload-baseline.txt | head -1 | awk '{print $$2}'); \
		baseline_gaze=$$(grep -F "$$func " /tmp/crapload-baseline.txt | head -1 | awk '{print $$3}'); \
		if [ -z "$$baseline_crap" ]; then \
			if [ "$$(echo "$$crap > $(GAZE_NEW_FUNC_THRESHOLD)" | bc -l)" = "1" ]; then \
				echo "NEW FUNCTION VIOLATION: $$func CRAP=$$crap (threshold=$(GAZE_NEW_FUNC_THRESHOLD))"; \
				REGRESSIONS=$$((REGRESSIONS + 1)); \
			fi; \
		else \
			if [ "$$(echo "$$crap > $$baseline_crap" | bc -l)" = "1" ]; then \
				echo "REGRESSION: $$func CRAP $$baseline_crap -> $$crap"; \
				REGRESSIONS=$$((REGRESSIONS + 1)); \
			fi; \
			if [ "$$(echo "$$gaze_crap > $$baseline_gaze" | bc -l)" = "1" ]; then \
				echo "REGRESSION: $$func GazeCRAP $$baseline_gaze -> $$gaze_crap"; \
				REGRESSIONS=$$((REGRESSIONS + 1)); \
			fi; \
		fi; \
	done < /tmp/crapload-current.txt; \
	if [ $$REGRESSIONS -gt 0 ]; then \
		echo "FAIL: $$REGRESSIONS regression(s) detected"; \
		exit 1; \
	else \
		echo "PASS: No regressions detected"; \
	fi

##@ CRAP Gate (required on code PRs through CI OK)

# The whole-repo limits CI OK enforces on every code PR (the CRAP Gate
# job in ci_local.yml) and the push-time Gaze AI Report repeats; keep
# that job's inputs equal to these. Never raise a limit to make a PR
# pass: bring the numbers back under it.
GAZE ?= gaze
CRAP_GATE_MAX_CRAPLOAD := 30
CRAP_GATE_MAX_GAZE_CRAPLOAD := 12
CRAP_GATE_MIN_CONTRACT_COVERAGE := 55
CRAP_GATE_REPORT ?= .gaze/report.json

crap-gate: ## enforce the CRAPload, GazeCRAPload and contract coverage limits on an existing coverage.out (no AI; needs gaze v2)
	@test -s $(GAZE_COVERPROFILE) || { echo "crap-gate: $(GAZE_COVERPROFILE) is missing or empty; run 'make coverage' first" >&2; exit 2; }
	@mkdir -p $(dir $(CRAP_GATE_REPORT))
	$(GAZE) report ./... --format=json --coverprofile=$(GAZE_COVERPROFILE) \
		--max-crapload=$(CRAP_GATE_MAX_CRAPLOAD) \
		--max-gaze-crapload=$(CRAP_GATE_MAX_GAZE_CRAPLOAD) \
		--min-contract-coverage=$(CRAP_GATE_MIN_CONTRACT_COVERAGE) \
		> $(CRAP_GATE_REPORT)
