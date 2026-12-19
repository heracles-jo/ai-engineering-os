#!/usr/bin/env bash
# Compares the implemented part of the REST contract with a base ref and
# fails on a change that breaks a client (ADR-009 C-5, ADR-012). Draft
# operations are left out: api/CONTRACTS.md lets them change.
#
# oasdiff is not in the mise registry, so it is pinned here and run with
# `go run`, which verifies the module against the Go checksum database.
set -euo pipefail

OASDIFF="github.com/oasdiff/oasdiff@v1.46.0"
BASE_REF="${1:-origin/main}"
SPEC="api/openapi/openapi.yaml"

work="$(mktemp -d)"
cleanup() { rm -r "$work"; }
trap cleanup EXIT

git show "${BASE_REF}:${SPEC}" > "$work/base-full.json"
for side in base head; do
  source="$SPEC"
  if [ "$side" = base ]; then source="$work/base-full.json"; fi
  "${PYTHON:-python3}" scripts/openapi_implemented.py \
    --tags-from "$work/base-full.json" --tags-from "$SPEC" "$source" > "$work/$side.json"
done

"${GO:-go}" run "$OASDIFF" breaking "$work/base.json" "$work/head.json" --fail-on ERR
