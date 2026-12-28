# Toolchain versions are pinned in mise.toml (ADR-004). Run through mise:
#   mise exec -- make check
GO      ?= go
PNPM    ?= pnpm
PYTHON  ?= python3
BUF     ?= buf
VACUUM  ?= vacuum
GO_PKGS := ./cmd/... ./internal/... ./db/... ./api/...
GO_DIRS := cmd internal db api

MODULE  := github.com/heracles-jo/ai-engineering-os
VERSION ?= 0.0.0-dev
COMMIT  ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo unknown)
LDFLAGS := -X $(MODULE)/internal/version.Version=$(VERSION) -X $(MODULE)/internal/version.Commit=$(COMMIT)

export NEXT_TELEMETRY_DISABLED := 1

# One target at a time, in the order written: `check` builds the console
# before the binaries that embed it, and a parallel make would not.
.NOTPARALLEL:

.PHONY: fmt fmt-check vet test test-others test-configsync test-configsync-reviews one-filter test-integration build build-linux go-check \
	web-install web-lint web-test web-build web-dist web-check test-e2e docs-check \
	gen gen-check contract-check contract-breaking check clean

fmt:
	gofmt -w $(GO_DIRS)

fmt-check:
	@out="$$(gofmt -l $(GO_DIRS))"; if [ -n "$$out" ]; then echo "gofmt needed:"; echo "$$out"; exit 1; fi

vet:
	$(GO) vet $(GO_PKGS)

test:
	$(GO) test $(GO_PKGS)

# The three parts of `test` that run on a runner each in CI on macOS (ADR-032).
# Go gives the tests of a package ten minutes by the clock, whatever else runs
# beside them, and internal/worker/configsync takes about as long as all the
# others together. The others are every package go lists but that one. That one is
# in two parts itself: the tests that came of a review (TestR and its number), and
# every other. -run and -skip get the same pattern, so a test is in one of them.
# Such a flag in GOFLAGS would be lost to these, and the parts would run what the
# caller left out: one-filter refuses it. `make test` takes it.
CONFIGSYNC := internal/worker/configsync
REVIEWS := ^TestR[0-9]

test-others:
	pkgs="$$($(GO) list -json=false $(GO_PKGS))" && $(GO) test $$(echo "$$pkgs" | grep -vxF '$(MODULE)/$(CONFIGSYNC)')

one-filter:
	@if $(GO) env GOFLAGS | grep -Eq -e "(^|[[:space:]'\"])--?(test\.)?(run|skip)="; then \
	  echo "GOFLAGS has -run or -skip, by which the parts of these tests are chosen: use make test" >&2; exit 1; fi

test-configsync: one-filter
	$(GO) test -skip '$(REVIEWS)' ./$(CONFIGSYNC)

test-configsync-reviews: one-filter
	$(GO) test -run '$(REVIEWS)' ./$(CONFIGSYNC)

# Needs Docker: starts a digest-pinned PostgreSQL container (ADR-006).
test-integration:
	$(GO) vet -tags integration $(GO_PKGS)
	GO="$(GO)" scripts/test-integration.sh

build:
	$(GO) build -ldflags '$(LDFLAGS)' -o bin/ ./cmd/...

build-linux:
	GOOS=linux GOARCH=amd64 $(GO) build -ldflags '$(LDFLAGS)' -o bin/linux-amd64/ ./cmd/...

go-check: fmt-check vet test build build-linux

web-install:
	cd web && $(PNPM) install --frozen-lockfile

web-lint:
	cd web && $(PNPM) lint

web-test:
	cd web && $(PNPM) test

web-build:
	cd web && $(PNPM) build

# The console goes into the binary (D26, ADR-021): the static export
# (web/out) is copied to where internal/webui embeds it. The placeholder
# stays, so that a checkout without a build still compiles.
WEB_DIST := internal/webui/dist
web-dist: web-build
	find $(WEB_DIST) -mindepth 1 ! -name .placeholder -delete
	cp -R web/out/. $(WEB_DIST)/

web-check: web-install web-lint web-test web-dist

# Needs Docker and a browser of Playwright (cd web && pnpm exec playwright
# install chromium): the real binaries, with the console in them, against a
# throwaway PostgreSQL, driven by a browser.
test-e2e: web-install web-dist build
	PNPM="$(PNPM)" scripts/test-e2e.sh

docs-check:
	$(PYTHON) scripts/validate_bundle.py
	$(PYTHON) -B scripts/test_pr_audit.py

# Go code of the worker protocol (ADR-013), checked in under api/gen. The
# plugins are pinned in mise.toml.
gen:
	$(BUF) generate

# Fails when api/gen is not what the contract generates. The comparison copy
# goes to bin/, which is not checked in; the leading dot keeps it out of
# the Go package patterns.
gen-check:
	$(BUF) generate -o bin/.gen-check
	@diff -r bin/.gen-check/api/gen api/gen || { echo "api/gen is out of date: run 'make gen'"; exit 1; }

# Contracts (ADR-007): protobuf format/lint/compile, the generated code,
# OpenAPI lint, and the contract rules and event schema tests in api/.
contract-check: gen-check
	$(BUF) format --diff --exit-code
	$(BUF) lint
	$(BUF) build
	$(VACUUM) lint -b -q -r vacuum-ruleset.yaml -n warn api/openapi/openapi.yaml
	$(GO) test ./api/...

# Compatibility against a base ref: the worker protocol on the wire, and the
# implemented operations of the REST contract.
CONTRACT_BASE ?= origin/main
contract-breaking:
	$(BUF) breaking --against '.git#ref=$(CONTRACT_BASE)'
	GO="$(GO)" PYTHON="$(PYTHON)" scripts/rest-breaking.sh '$(CONTRACT_BASE)'

# The console is built first: the binaries that go-check builds hold it.
check: web-check go-check docs-check compose-check contract-check

clean:
	rm -rf bin web/.next web/out
	find $(WEB_DIST) -mindepth 1 ! -name .placeholder -delete

.PHONY: compose-check compose-build dev-up dev-down dev-code test-compose supply-chain
# Fails when deploy/compose/compose.yaml is not what the allowlist in
# scripts/compose.py says (ADR-025): the services, and for each the keys,
# mounts, ports, networks and user it may have. It reads the file and what
# `docker compose config` renders from it for each profile combination
# (ADR-009 S29). Starts nothing and needs no daemon, but it needs the Compose
# plugin and fails without it. On a machine without Docker, outside CI,
# `make compose-check COMPOSE_CHECK_FLAGS=--file-only` reads the file only and
# says so in its last line.
COMPOSE_CHECK_FLAGS ?=
compose-check:
	$(PYTHON) -I scripts/compose_test.py
	$(PYTHON) -I scripts/compose.py check $(COMPOSE_CHECK_FLAGS)

compose-build: web-install web-dist build
	CGO_ENABLED=0 GOOS=linux GOARCH="$$($(GO) env GOHOSTARCH)" $(GO) build -ldflags '$(LDFLAGS)' -o bin/compose/ ./cmd/...

dev-up: compose-build
	$(PYTHON) -I scripts/compose.py up

dev-code:
	$(PYTHON) -I scripts/compose.py code

dev-down:
	$(PYTHON) -I scripts/compose.py down

test-compose: compose-build
	$(PYTHON) -I scripts/compose.py smoke

supply-chain:
	bash scripts/supply-chain.sh

.PHONY: restore-test
restore-test:
	GO="$(GO)" scripts/test-integration.sh -v -run '^TestBackupRestore$$'
