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

.PHONY: fmt fmt-check vet test test-integration build build-linux go-check \
	web-install web-lint web-build web-check docs-check \
	gen gen-check contract-check contract-breaking check clean

fmt:
	gofmt -w $(GO_DIRS)

fmt-check:
	@out="$$(gofmt -l $(GO_DIRS))"; if [ -n "$$out" ]; then echo "gofmt needed:"; echo "$$out"; exit 1; fi

vet:
	$(GO) vet $(GO_PKGS)

test:
	$(GO) test $(GO_PKGS)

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

web-build:
	cd web && $(PNPM) build

web-check: web-install web-lint web-build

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

check: go-check web-check docs-check contract-check

clean:
	rm -rf bin web/.next
