#!/usr/bin/env bash
# Runs the integration tests against a throwaway PostgreSQL container.
# The image is pinned by digest (ADR-004, ADR-006). The superuser password is
# generated per run and never leaves this process.
set -euo pipefail

IMAGE="postgres:18.7@sha256:3eab16bcc9f03c3cda15c4195d98f241677556ca95ade20ead13fabb1c089ac9"
NAME="aeos-it-$$"
PASSWORD="$(openssl rand -hex 16)"

cleanup() { docker rm -f "$NAME" >/dev/null 2>&1 || true; }
trap cleanup EXIT

# The label says whose container this is, so that a CI runner can remove what
# a job that was killed left behind without touching anything else on its
# machine (.github/workflows/ci.yml).
docker run -d --name "$NAME" --label "aeos.owner=${AEOS_TEST_OWNER:-local}" \
  -e POSTGRES_PASSWORD="$PASSWORD" -p 127.0.0.1::5432 "$IMAGE" >/dev/null
PORT="$(docker port "$NAME" 5432/tcp | head -n 1 | sed 's/.*://')"

# The image runs a socket-only bootstrap server first; -h 127.0.0.1 waits for the real one.
ready=""
for _ in $(seq 1 60); do
  if docker exec "$NAME" pg_isready -q -h 127.0.0.1 -U postgres; then ready=1; break; fi
  sleep 1
done
if [ -z "$ready" ]; then
  echo "postgres did not become ready" >&2
  docker logs "$NAME" >&2 || true
  exit 1
fi
echo "postgres: $(docker exec "$NAME" postgres --version) on 127.0.0.1:$PORT"

export AEOS_TEST_DATABASE_URL="postgres://postgres:${PASSWORD}@127.0.0.1:${PORT}/postgres?sslmode=disable"
# -p 1: packages share the cluster-wide aeos_app role, so they must not race to create it.
${GO:-go} test -tags integration -count=1 -p 1 "$@" ./cmd/... ./internal/... ./db/...
