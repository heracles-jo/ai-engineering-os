#!/usr/bin/env bash
# Runs the integration tests against a throwaway PostgreSQL container.
# The image is pinned by digest (ADR-004, ADR-006). The superuser password is
# generated per run and never leaves this process.
set -euo pipefail

IMAGE="postgres:18.7@sha256:3eab16bcc9f03c3cda15c4195d98f241677556ca95ade20ead13fabb1c089ac9"
NAME="aeos-it-$$-$(openssl rand -hex 4)"
PASSWORD="$(openssl rand -hex 16)"

# The label marks the container for whoever runs this: the value of
# AEOS_TEST_OWNER, or "local". Nothing sweeps by the label any more: CI runs
# on a machine that is thrown away after the job (ADR-032). It stays so that
# several runs on one machine can be told apart
# (docker ps -a --filter label=aeos.owner=<value>). The label is a mark, not
# proof of who made the container.
#
# The container is removed by the id Docker returned for it, and only once it
# exists: if the name were taken, the container of that name is not this
# run's. -v removes the anonymous volume the image declares for its data,
# which would otherwise stay on the machine after every run. Created first
# and started after the trap is set: `docker run` can create a container and
# then fail to start it, and that container would stay.
CID="$(docker create --name "$NAME" --label "aeos.owner=${AEOS_TEST_OWNER:-local}" \
  -e POSTGRES_PASSWORD="$PASSWORD" -p 127.0.0.1::5432 "$IMAGE")"
cleanup() {
  docker rm -f -v "$CID" >/dev/null 2>&1 ||
    echo "test-integration: could not remove the container $CID and its volume" >&2
}
trap cleanup EXIT
docker start "$CID" >/dev/null
PORT="$(docker port "$CID" 5432/tcp | sed -n '1s/.*://p')"

# The image runs a socket-only bootstrap server first; -h 127.0.0.1 waits for the real one.
ready=""
for _ in $(seq 1 60); do
  if docker exec "$CID" pg_isready -q -h 127.0.0.1 -U postgres; then ready=1; break; fi
  sleep 1
done
if [ -z "$ready" ]; then
  echo "postgres did not become ready" >&2
  docker logs "$CID" >&2 || true
  exit 1
fi
echo "postgres: $(docker exec "$CID" postgres --version) on 127.0.0.1:$PORT"

# The restore drill starts two clusters of its own from the same image and
# labels them the same way (internal/configrepo/restore_integration_test.go).
export AEOS_TEST_POSTGRES_IMAGE="$IMAGE"
export AEOS_TEST_DATABASE_URL="postgres://postgres:${PASSWORD}@127.0.0.1:${PORT}/postgres?sslmode=disable"
# -p 1: packages share the cluster-wide aeos_app role, so they must not race to create it.
if [ $# -gt 0 ]; then # the caller's flags may pick tests: one command
  ${GO:-go} test -tags integration -count=1 -p 1 "$@" ./cmd/... ./internal/... ./db/...
else
  "$(dirname "$0")/go-test.sh" -tags=integration -count=1 -p=1 ./cmd/... ./internal/... ./db/...
fi
