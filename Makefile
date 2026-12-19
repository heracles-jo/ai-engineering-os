# Toolchain versions are pinned in mise.toml (ADR-004). Run through mise:
#   mise exec -- make check
GO      ?= go
PNPM    ?= pnpm
PYTHON  ?= python3
GO_PKGS := ./cmd/... ./internal/... ./db/...
GO_DIRS := cmd internal db

MODULE  := github.com/heracles-jo/ai-engineering-os
VERSION ?= 0.0.0-dev
COMMIT  ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo unknown)
LDFLAGS := -X $(MODULE)/internal/version.Version=$(VERSION) -X $(MODULE)/internal/version.Commit=$(COMMIT)

export NEXT_TELEMETRY_DISABLED := 1

.PHONY: fmt fmt-check vet test test-integration build build-linux go-check \
	web-install web-lint web-build web-check docs-check check clean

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

check: go-check web-check docs-check

clean:
	rm -rf bin web/.next
