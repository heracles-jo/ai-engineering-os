#!/bin/bash
# What only Linux, a small tmpfs or root can show, in the image of the Compose stack, without a network.
# From the repository's root: bash context/evidence/P1-003J/scan_place/linux.sh
set -euo pipefail
IMAGE=ghcr.io/gitleaks/gitleaks:v8.30.1
WORK="$(mktemp -d)"; trap 'rm -rf "$WORK"' EXIT
export GOOS=linux CGO_ENABLED=0; GOARCH="$(docker info --format '{{.Architecture}}' | sed 's/aarch64/arm64/;s/x86_64/amd64/')"; export GOARCH
P=internal/configrepo/scanplace.go
go test -c -o "$WORK/configrepo.test" ./internal/configrepo
sed 's/case !there.IsDir() || !isOwn(there):/case !there.IsDir():/' $P > "$WORK/mutant.go"
if cmp -s $P "$WORK/mutant.go"; then echo "the mutant changes nothing"; exit 1; fi
printf '{"Replace":{"%s":"%s"}}' "$PWD/$P" "$WORK/mutant.go" > "$WORK/overlay.json"
go test -c -overlay "$WORK/overlay.json" -o "$WORK/mutant.test" ./internal/configrepo
chmod -R a+rX "$WORK"
run() { docker run --rm --pull=never --network none --read-only --cap-drop ALL -w /big -e HOME=/big --tmpfs /big:mode=1777 -v "$WORK:/t:ro" "$@"; }
echo "== a full tmpfs of 2 MiB"
run -u 501:20 --tmpfs /tmp:mode=1777,nosuid,nodev,size=2m -e AEOS_TEST_SMALL_TMP=1 -e AEOS_TEST_LARGE_TMP=/big --entrypoint /t/configrepo.test $IMAGE -test.v -test.run TestAReallyFull
echo "== the package's tests as they are, as the Compose user, /tmp a tmpfs"
run -u 501:20 --tmpfs /tmp:mode=1777,nosuid,nodev,exec --entrypoint /t/configrepo.test $IMAGE -test.run 'Scan|Place|Temporary|Sweep|AStart|Record|Link|Open|Receive|Gitleaks'
echo "== root: another user's directory"
run --cap-add CHOWN --cap-add DAC_OVERRIDE -u 0:0 --tmpfs /tmp:mode=1777,nosuid,nodev --entrypoint /t/configrepo.test $IMAGE -test.v -test.run TestAStartLeavesAnotherUsers
echo "== the same with a sweep that does not look at the owner: must fail"
if run --cap-add CHOWN --cap-add DAC_OVERRIDE -u 0:0 --tmpfs /tmp:mode=1777,nosuid,nodev --entrypoint /t/mutant.test $IMAGE -test.v -test.run TestAStartLeavesAnotherUsers; then echo SURVIVED; exit 1; else echo detected; fi
