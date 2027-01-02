#!/usr/bin/env bash
# usage: scripts/go-test.sh [flags of go test, each in one word] <packages>
#
# `go test` on the packages, with the tests of internal/worker/configsync in
# three commands of their own after the others (ADR-032, owner decision 45). Go
# gives the tests of a package ten minutes by the clock in each command. Beside
# the other packages, on a slow runner, those came to them: CI run 53060511062;
# the second of two commands came to 521 s: run 53200966114. What one runs (-run)
# those after it leave out (-skip), so each test is in one of them, whatever its
# name.
#
# As with one command, every test runs also after another failed, and the script
# fails when one did. Only after an interrupt nothing more is begun.
set -uo pipefail

GO="${GO:-go}"
APART=internal/worker/configsync
FIRST='^TestR'
SECOND='^Test[A-D]'

flags=() packages=() tags=()
for arg in "$@"; do
  case "$arg" in
    -tags=*) tags+=("$arg") flags+=("$arg") ;;
    -*) flags+=("$arg") ;;
    *) packages+=("$arg") ;;
  esac
done

interrupted=""
trap 'interrupted=1' INT TERM HUP
red=0
run() {
  [ -z "$interrupted" ] || exit 130
  echo "+ $GO test $*"
  $GO test "$@" || red=1
}

# GOFLAGS of the caller may pick tests (-run), which the flags below would put
# aside without a word, or name one file for what a command writes
# (-coverprofile). With a flag that is not known to stand beside them it is one
# command, as ever.
apart=1
for flag in $($GO env GOFLAGS); do
  case "$flag" in
    -count=* | -race | -tags=* | -v | -short | -p=* | -parallel=* | -timeout=* | -shuffle=* | -mod=* | -buildvcs=* | -trimpath) ;;
    *) apart="" ;;
  esac
done

all="$($GO list ${tags[@]+"${tags[@]}"} "${packages[@]}")" || exit 1
if [ -z "$apart" ] || ! grep -q "/$APART\$" <<<"$all"; then
  run ${flags[@]+"${flags[@]}"} "${packages[@]}"
else
  others="$(grep -v "/$APART\$" <<<"$all" || true)"
  # shellcheck disable=SC2086 # the paths of packages hold no space
  [ -z "$others" ] || run ${flags[@]+"${flags[@]}"} $others
  run ${flags[@]+"${flags[@]}"} -run "$FIRST" "./$APART"
  run ${flags[@]+"${flags[@]}"} -run "$SECOND" -skip "$FIRST" "./$APART"
  run ${flags[@]+"${flags[@]}"} -skip "$FIRST|$SECOND" "./$APART"
fi
[ -z "$interrupted" ] || exit 130
exit "$red"
