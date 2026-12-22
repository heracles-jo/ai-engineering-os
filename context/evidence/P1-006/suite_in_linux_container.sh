#!/bin/sh
# scripts/compose_test.py in a Linux container, as root (the NAS runner of the
# Linux CI job runs as root: ADR-022) and as uid 1000, on a copy of HEAD's
# scripts/compose.py, scripts/compose_test.py and deploy/compose/compose.yaml.
# Then as root on the same copy with the fix for the sixth reviews' H1/D1 taken
# out (Deploy no longer makes up a caller that is not root, as_the_owner):
# that run must end as a unittest run that failed (exit status 1 and a
# "FAILED (" line), not with any other status (the seventh review, L35).
# The container is python:3.12-alpine (the Python of the NAS runner), with no
# network, a read-only root and the copy mounted read-only. When the image
# docker:cli is here, its docker client and Compose plugin (static Linux
# binaries) are mounted read-only too, so the tests of the rendering run as
# well; no daemon is given or asked (docker compose config needs none).
# Without that image they are skipped, and the script says so. Containers
# carry the label aeos.owner=p1-006-fix and are removed; the copies are this
# script's own temporary directories and are removed at the end. Run from the
# repository root:
#     sh context/evidence/P1-006/suite_in_linux_container.sh
# Exits 1 unless both runs pass and the run without the fix fails as a suite.
set -u
COPY=$(mktemp -d) || exit 2
MUTANT=$(mktemp -d) || exit 2
TOOLS=$(mktemp -d) || exit 2
trap 'rm -rf "$COPY" "$MUTANT" "$TOOLS"' EXIT
git archive HEAD scripts/compose.py scripts/compose_test.py deploy/compose/compose.yaml | tar -x -C "$COPY" || exit 2
cp -R "$COPY/." "$MUTANT/"
python3 -I - "$MUTANT/scripts/compose_test.py" <<'PY' || exit 2
import sys
path = sys.argv[1]
text = open(path).read()
fix = "mock.patch.dict(os.environ, environment), as_the_owner(), "
assert text.count(fix) == 1, 'the fix for H1 is not in the suite as this script expects'
open(path, 'w').write(text.replace(fix, 'mock.patch.dict(os.environ, environment), '))
PY
IMAGE="python:3.12-alpine@$(docker image inspect python:3.12-alpine --format '{{index .RepoDigests 0}}' | cut -d@ -f2)"
echo "image: $IMAGE"
MOUNTS=""
if docker image inspect docker:cli > /dev/null 2>&1; then
  CLI="docker:cli@$(docker image inspect docker:cli --format '{{index .RepoDigests 0}}' | cut -d@ -f2)"
  made=$(docker create --label aeos.owner=p1-006-fix "$CLI") || exit 2
  docker cp -q "$made:/usr/local/bin/docker" "$TOOLS/docker" \
    && docker cp -q "$made:/usr/local/libexec/docker/cli-plugins/docker-compose" "$TOOLS/docker-compose"
  copied=$?
  docker rm "$made" > /dev/null || exit 2
  [ "$copied" = 0 ] || exit 2
  echo "docker client and Compose plugin from: $CLI"
  MOUNTS="-v $TOOLS/docker:/usr/local/bin/docker:ro -v $TOOLS/docker-compose:/usr/local/libexec/docker/cli-plugins/docker-compose:ro"
else
  echo "no image docker:cli here: the tests of the rendering are skipped in these runs"
fi
run() {
  # shellcheck disable=SC2086 # MOUNTS is a list of words
  docker run --rm --label aeos.owner=p1-006-fix --network none --read-only --tmpfs /tmp:exec --user "$2" $MOUNTS \
    -v "$1/scripts:/w/scripts:ro" -v "$1/deploy:/w/deploy:ro" -w /w -e PYTHONDONTWRITEBYTECODE=1 \
    -e HOME=/tmp -e DOCKER_CONFIG=/tmp/.docker "$IMAGE" \
    sh -c 'echo "uid $(id -u), $(python3 -V), $(docker compose version 2>/dev/null || echo no docker compose)"
           python3 -I scripts/compose_test.py > /tmp/out 2>&1; status=$?
           grep -E "^(Ran|OK|FAILED|FAIL:|ERROR:)" /tmp/out; echo "suite exit status: $status"; exit $status'
}
echo "## HEAD, as root"; run "$COPY" 0:0; root=$?
echo "## HEAD, as uid 1000"; run "$COPY" 1000:1000; user=$?
echo "## the fix for H1 taken out, as root (must fail as a suite)"
said=$(run "$MUTANT" 0:0); mutant=$?
printf '%s\n' "$said"
failed_as_a_suite=no
[ "$mutant" = 1 ] && printf '%s\n' "$said" | grep -q '^FAILED (' && failed_as_a_suite=yes
echo "the run without the fix failed as a suite: $failed_as_a_suite"
[ "$root" = 0 ] && [ "$user" = 0 ] && [ "$failed_as_a_suite" = yes ]
