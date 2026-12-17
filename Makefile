GO ?= go

# Test binaries run four packages at a time by default. Lower the limit on a
# machine short of memory, raise it for a faster run:
# make test TEST_P=8
TEST_P ?= 4

# Pin golangci-lint for local + CI reproducibility. Override:
# make lint GOLANGCI_LINT_VERSION=vX.Y.Z
# The v2 module path needs a Go at least as new as the module version
# (go 1.26), so the install uses the default toolchain resolution.
GOLANGCI_LINT_VERSION ?= v2.15.0

.PHONY: test
test:
	$(GO) test -p $(TEST_P) ./...

# Race detector on the library module.
.PHONY: test-race
test-race:
	$(GO) test -race -p 1 ./...

# Compare two `go test -bench` outputs against the shared class budgets. This
# gate is explicit: it is not part of `test` or `lint`.
#   make bench-gate BENCH_REF=bench/ref.txt BENCH_CAND=bench/cand.txt
# BENCH_MANIFEST is an optional JSON map from benchmark name to class.
BENCH_REF ?=
BENCH_CAND ?=
BENCH_MANIFEST ?=

.PHONY: bench-gate
bench-gate:
	@if [ -z "$(BENCH_REF)" ] || [ -z "$(BENCH_CAND)" ]; then \
		echo "usage: make bench-gate BENCH_REF=<reference.txt> BENCH_CAND=<candidate.txt> [BENCH_MANIFEST=<classes.json>]"; \
		exit 1; \
	fi
	@cd scripts && GOWORK=off $(GO) run ./cmd/benchscore -ref "$(abspath $(BENCH_REF))" -cand "$(abspath $(BENCH_CAND))" $(if $(BENCH_MANIFEST),-manifest "$(abspath $(BENCH_MANIFEST))")

# `go build ./...` links an executable for every command on each run and
# leaves the binaries in this directory. `go vet` compiles every package
# without linking. Raise the limit for
# a faster run: make build BUILD_P=4
BUILD_P ?= 1

.PHONY: build
build:
	$(GO) vet -p $(BUILD_P) ./...

# Use exactly the declared runner version, including when PATH has another version.
.PHONY: lint lint-version docs-check plans-check graphics-check tools-check repo-size-check ui-gen-check clean-local
lint-version:
	bash scripts/lint_test.sh
	bash scripts/lint.sh $(GOLANGCI_LINT_VERSION) --version

# VERBOSE=1 prints the complete output from successful tools as well.
VERBOSE ?= 0
lint:
	@python3 scripts/run-lint.py $(GOLANGCI_LINT_VERSION) $(if $(filter 1,$(VERBOSE)),--verbose)

tools-check:
	@python3 -m unittest discover -s scripts -p 'test_*.py'
	@cd scripts && GOWORK=off $(GO) test -p 1 ./...

docs-check:
	python3 scripts/check-doc-snippets.py

plans-check:
	python3 scripts/check-plans.py

graphics-check:
	bash scripts/check-graphics.sh

repo-size-check:
	python3 scripts/check-repo-size.py

ui-gen-check:
	python3 scripts/check-ui-generated.py

# Remove untracked local build, test, and profile leftovers without touching git history or temp/.
clean-local:
	rm -f *.test *.out *.prof
	rm -rf .doc-snippets-*
	@if [ -d temp ]; then echo "Note: temp/ is $$(du -sh temp | cut -f1); prune manually when ready."; fi

# Vulnerability scan via the pinned tool directive in scripts/go.mod
# (golang.org/x/vuln/cmd/govulncheck), so consumers of the library module
# never inherit x/vuln, x/tools, or x/telemetry. govulncheck has no workspace
# mode, so each module is scanned with -C. Usage: make vuln
.PHONY: vuln
vuln:
	@cd scripts && GOWORK=off $(GO) tool govulncheck -C .. ./...

.PHONY: module-check
module-check:
	@cd scripts && GOWORK=off $(GO) run ./cmd/module-check -root ..

.PHONY: site-check
site-check:
	@npm --prefix frontend test
	@python3 scripts/check-generated-site.py
	@npm --prefix frontend run check:site

.PHONY: release-check
release-check:
	@sh scripts/package_test.sh
	@sh scripts/package.sh login
	@python3 scripts/check-release-bundle.py dist

SOAK_SECONDS ?= 600
.PHONY: soak-check
soak-check:
	@OWNFRAME_SOAK_SECONDS=$(SOAK_SECONDS) OWNFRAME_SOAK_COMMIT="$$(git rev-parse HEAD 2>/dev/null || printf unknown)" $(GO) test -p 1 -count=1 -v -timeout=35m -run '^TestPageSoak$$' ./internal/page
