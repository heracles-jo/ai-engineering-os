#!/usr/bin/env bash
# What the runner has to bring itself. mise.toml pins Go, Node and the
# contract tools; git, make, a C compiler, python3, openssl and Docker come
# from the machine the job runs on. On a GitHub-hosted runner that was the
# image. On a self-hosted runner it is whatever its owner installed
# (docs/runbooks/CI_RUNNERS.md), so this says what is there and stops the job
# with the reason when something is missing or too old. It prints versions
# only: no environment variables.
#
#   scripts/ci-preflight.sh          tools of every job
#   scripts/ci-preflight.sh docker   and a Docker daemon (integration tests)
set -euo pipefail

# The configuration store has git refuse a file mode git would tidy
# (index-pack --strict=badFilemode=error, internal/configrepo). git before
# 2.38 does not see such a mode at all: it reads the tree's modes already
# tidied (release notes of 2.38.0; measured: 2.36.3 accepts, 2.39.5 refuses).
GIT_MIN_MAJOR=2
GIT_MIN_MINOR=38

failed=0
problem() { echo "preflight: $*" >&2; failed=1; }

echo "runner: ${RUNNER_NAME:-not a runner} (${RUNNER_OS:-$(uname -s)} ${RUNNER_ARCH:-$(uname -m)}), $(uname -srm)"

for tool in git make cc python3 openssl curl tar; do
  if ! command -v "$tool" >/dev/null 2>&1; then problem "$tool is not installed"; fi
done

if command -v git >/dev/null 2>&1; then
  version="$(git --version)"
  echo "$version"
  numbers="${version#git version }"
  major="${numbers%%.*}"
  rest="${numbers#*.}"
  minor="${rest%%.*}"
  case "$major$minor" in
    *[!0-9]* | "") problem "cannot read the git version from '$version'" ;;
    *)
      if [ "$major" -lt "$GIT_MIN_MAJOR" ] || { [ "$major" -eq "$GIT_MIN_MAJOR" ] && [ "$minor" -lt "$GIT_MIN_MINOR" ]; }; then
        problem "git $numbers is older than $GIT_MIN_MAJOR.$GIT_MIN_MINOR: it does not refuse a non-canonical file mode, and the tests of internal/configrepo fail"
      fi
      ;;
  esac
fi
if command -v make >/dev/null 2>&1; then make --version | head -n 1; fi
if command -v cc >/dev/null 2>&1; then cc --version 2>&1 | head -n 1; fi
if command -v python3 >/dev/null 2>&1; then python3 --version; fi
if command -v openssl >/dev/null 2>&1; then openssl version; fi

if [ "${1:-}" = docker ]; then
  if ! command -v docker >/dev/null 2>&1; then
    problem "docker is not installed"
  elif ! docker version --format 'docker: client {{.Client.Version}}, server {{.Server.Version}}'; then
    problem "the Docker daemon does not answer"
  fi
fi

if [ "$failed" -ne 0 ]; then
  echo "preflight: this runner cannot run the checks (docs/runbooks/CI_RUNNERS.md)" >&2
  exit 1
fi
