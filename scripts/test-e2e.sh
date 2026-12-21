#!/usr/bin/env bash
# Runs the browser tests (web/e2e) against the real binaries: a Control
# Plane with the console in it, a throwaway PostgreSQL container (the image
# is pinned by digest, ADR-004, ADR-006), and real Workers that the tests
# start. Every password, the setup code and the passphrase of the test's
# account are made per run and are not printed.
#
# Before: make web-dist build, and a browser for Playwright
# (cd web && pnpm exec playwright install chromium). `make test-e2e` does
# the first two.
set -euo pipefail
# A host's sync directory is never part of a disposable Worker test.
unset AEOS_WORKER_SYNC_DIR AEOS_WORKER_STATE_DIR AEOS_ENROLLMENT_CODE

IMAGE="postgres:18.7@sha256:3eab16bcc9f03c3cda15c4195d98f241677556ca95ade20ead13fabb1c089ac9"
ROOT="$(cd "$(dirname "$0")/.." && pwd -P)"
CP="$ROOT/bin/controlplane"
WK="$ROOT/bin/worker"
[ -x "$CP" ] && [ -x "$WK" ] || { echo "binaries missing: run make build" >&2; exit 1; }

NAME="aeos-e2e-$$-$(openssl rand -hex 4)"
CID=""
WORK="$(mktemp -d)"
WORK="$(cd "$WORK" && pwd -P)"
SUPER="$(openssl rand -hex 16)"
OWNER="$(openssl rand -hex 16)"
APP="$(openssl rand -hex 16)"
SERVER=""

cleanup() {
  status=$?
  [ -n "$SERVER" ] && kill "$SERVER" 2>/dev/null || true
  if [ -n "$CID" ]; then
    docker rm -f -v "$CID" >/dev/null 2>&1 ||
      echo "test-e2e: could not remove the container $CID and its volume" >&2
  fi
  if [ "$status" -ne 0 ] && [ -f "$WORK/server.log" ]; then
    echo "--- the last lines of the Control Plane's log" >&2
    tail -n 40 "$WORK/server.log" >&2 || true
  fi
  rm -rf "$WORK"
}
trap cleanup EXIT

free_port() { python3 -I -c 'import socket; s = socket.socket(); s.bind(("127.0.0.1", 0)); print(s.getsockname()[1])'; }

# Clean up by ID even if startup fails. The CI job also sweeps its label.
CID="$(docker create --name "$NAME" --label "aeos.owner=${AEOS_TEST_OWNER:-local}" \
  -e POSTGRES_PASSWORD="$SUPER" -p 127.0.0.1::5432 "$IMAGE")"
docker start "$CID" >/dev/null
PGPORT="$(docker port "$CID" 5432/tcp | sed -n '1s/.*://p')"
ready=""
for _ in $(seq 1 60); do
  if docker exec "$CID" pg_isready -q -h 127.0.0.1 -U postgres; then ready=1; break; fi
  sleep 1
done
[ -n "$ready" ] || { echo "postgres did not become ready" >&2; docker logs "$CID" >&2 || true; exit 1; }
echo "postgres: $(docker exec "$CID" postgres --version) on 127.0.0.1:$PGPORT"

sql() { docker exec -e PGPASSWORD="$SUPER" "$CID" psql -q -h 127.0.0.1 -U postgres -v ON_ERROR_STOP=1 -c "$1" >/dev/null; }
sql "CREATE ROLE aeos_owner LOGIN CREATEROLE PASSWORD '$OWNER'"
sql "CREATE DATABASE aeos OWNER aeos_owner"
OWNER_URL="postgres://aeos_owner:${OWNER}@127.0.0.1:${PGPORT}/aeos?sslmode=disable"
AEOS_OWNER_DATABASE_URL="$OWNER_URL" "$CP" migrate >/dev/null
sql "CREATE ROLE aeos_login LOGIN PASSWORD '$APP' IN ROLE aeos_app"

mkdir -m 700 "$WORK/config" "$WORK/ca"
"$CP" ca init --ca-dir "$WORK/ca" >/dev/null 2>&1
"$CP" gateway init --ca-dir "$WORK/ca" >/dev/null 2>&1
"$CP" config init --config-dir "$WORK/config" >/dev/null 2>&1

PORT="$(free_port)"
GATEWAY="$(free_port)"
AEOS_DATABASE_URL="postgres://aeos_login:${APP}@127.0.0.1:${PGPORT}/aeos?sslmode=disable" \
  "$CP" serve --addr "127.0.0.1:$PORT" --ca-dir "$WORK/ca" --gateway-addr "127.0.0.1:$GATEWAY" --config-dir "$WORK/config" \
  2>>"$WORK/server.log" &
SERVER=$!
up=""
for _ in $(seq 1 100); do
  if curl -fs "http://127.0.0.1:$PORT/healthz" >/dev/null 2>&1; then up=1; break; fi
  kill -0 "$SERVER" 2>/dev/null || break
  sleep 0.1
done
[ -n "$up" ] || { echo "the Control Plane did not start" >&2; exit 1; }
grep -q '"msg":"console ready"' "$WORK/server.log" || { echo "the binary holds no console: run make web-dist build" >&2; exit 1; }

AEOS_E2E_SETUP_CODE="$(AEOS_OWNER_DATABASE_URL="$OWNER_URL" "$CP" setup-code | sed -n 's/^Setup code: //p')"
[ -n "$AEOS_E2E_SETUP_CODE" ] || { echo "no setup code" >&2; exit 1; }
export AEOS_E2E_SETUP_CODE
export AEOS_E2E_PASSPHRASE="e2e passphrase $(openssl rand -hex 8)"
export AEOS_E2E_PORT="$PORT"
export AEOS_E2E_GATEWAY="127.0.0.1:$GATEWAY"
export AEOS_E2E_WORKER="$WK"
export AEOS_E2E_WORK="$WORK"

cd "$ROOT/web"
${PNPM:-pnpm} exec playwright test "$@"
