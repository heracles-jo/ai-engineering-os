#!/usr/bin/env bash
# What the runner has to bring itself. mise.toml pins Go, Node and the
# contract tools; git, make, a C compiler, python3, openssl and Docker come
# from the machine the job runs on. On a GitHub-hosted runner that is the
# image, which GitHub replaces about once a week and which this repository
# does not pin (docs/runbooks/CI_RUNNERS.md). On a developer's machine it is
# whatever is installed there. So this says what is there and stops the job
# with the reason when something is missing or too old. It checks that the
# tools are there, the version of git, and that the Docker daemon answers: the
# network and the published database port are found out by the job itself. It
# prints the runner's name, the operating system and the versions of those
# tools, and nothing else of the environment.
#
#   scripts/ci-preflight.sh          tools of every job
#   scripts/ci-preflight.sh docker   and a Docker daemon with the Compose plugin
#                                    (every Linux job asks for both, though only
#                                    make check and make test-compose use Compose)
set -euo pipefail

# The configuration store has git refuse a file mode git would tidy
# (index-pack --strict=badFilemode=error, internal/configrepo). git before
# 2.38 does not see such a mode at all: it reads the tree's modes already
# tidied (release notes of 2.38.0; measured: 2.36.6 accepts, 2.39.5 refuses).
GIT_MIN_MAJOR=2
GIT_MIN_MINOR=38

failed=0
problem() { echo "preflight: $*" >&2; failed=1; }

echo "runner: ${RUNNER_NAME:-not a runner} (${RUNNER_OS:-$(uname -s)} ${RUNNER_ARCH:-$(uname -m)}), $(uname -srm)"

for tool in git make cc python3 openssl curl tar; do
  if ! command -v "$tool" >/dev/null 2>&1; then problem "$tool is not installed"; fi
done

# The first line of what a command prints. Not `command | head -n 1`: with
# pipefail, a command that is still writing when head leaves fails the script.
# A tool that cannot say its version is a problem.
first_line() {
  local out
  if ! out="$("$@" 2>&1)"; then problem "'$*' failed"; fi
  printf '%s\n' "${out%%$'\n'*}"
}

if command -v git >/dev/null 2>&1; then
  if ! version="$(git --version 2>&1)"; then problem "'git --version' failed"; fi
  version="${version%%$'\n'*}"
  echo "$version"
  # "git version 2.54.0 (Apple Git-157)", "git version 2.38.0.rc0",
  # "git version 2.39.5.windows.1": three numbers, then nothing, or a part
  # that begins with a dot or a hyphen, or a note in brackets.
  version_form='^git version ([0-9]+)\.([0-9]+)\.([0-9]+)([.-][0-9A-Za-z.-]+)?( \(.*\))?$'
  if [[ "$version" =~ $version_form ]]; then
    major=$((10#${BASH_REMATCH[1]}))
    minor=$((10#${BASH_REMATCH[2]}))
    suffix="${BASH_REMATCH[4]:-}"
    if [ "$major" -lt "$GIT_MIN_MAJOR" ] || { [ "$major" -eq "$GIT_MIN_MAJOR" ] && [ "$minor" -lt "$GIT_MIN_MINOR" ]; }; then
      problem "git $major.$minor is older than $GIT_MIN_MAJOR.$GIT_MIN_MINOR: it does not refuse a non-canonical file mode, and the tests of internal/configrepo fail"
    elif [ "$major" -eq "$GIT_MIN_MAJOR" ] && [ "$minor" -eq "$GIT_MIN_MINOR" ] && [[ "$suffix" == *rc* ]]; then
      problem "git $major.$minor$suffix is a release candidate of $GIT_MIN_MAJOR.$GIT_MIN_MINOR: use a release"
    fi
  else
    problem "cannot read the git version from '$version'"
  fi
fi
if command -v make >/dev/null 2>&1; then first_line make --version; fi
if command -v cc >/dev/null 2>&1; then first_line cc --version; fi
if command -v python3 >/dev/null 2>&1; then first_line python3 --version; fi
if command -v openssl >/dev/null 2>&1; then first_line openssl version; fi

if [ "${1:-}" = docker ]; then
  if ! command -v docker >/dev/null 2>&1; then
    problem "docker is not installed"
  else
    if ! docker version --format 'docker: client {{.Client.Version}}, server {{.Server.Version}}'; then
      problem "the Docker daemon does not answer"
    fi
    # make compose-check renders deploy/compose/compose.yaml with the Compose
    # plugin and fails without it (ADR-025). Said here, before the long steps.
    if ! docker compose version; then
      problem "the Docker Compose plugin is not installed: make compose-check cannot render the Compose file"
    fi
  fi
fi

if [ "$failed" -ne 0 ]; then
  echo "preflight: this runner cannot run the checks (docs/runbooks/CI_RUNNERS.md)" >&2
  exit 1
fi
