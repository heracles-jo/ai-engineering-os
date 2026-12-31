#!/bin/bash
# What only Linux, a small tmpfs, another user or a /tmp of one's own can show, in the image of the Compose stack,
# without a network. From the repository's root: bash context/evidence/P1-003J/scan_place/linux.sh
set -euo pipefail
IMAGE=ghcr.io/gitleaks/gitleaks:v8.30.1
WORK="$(mktemp -d)"; NAME="aeos-scan-evidence-$$"
trap 'docker rm -f "$NAME" >/dev/null 2>&1 || true; rm -rf "$WORK"' EXIT
export GOOS=linux CGO_ENABLED=0; GOARCH="$(docker info --format '{{.Architecture}}' | sed 's/aarch64/arm64/;s/x86_64/amd64/')"; export GOARCH
P=internal/configrepo/scanplace.go
# mutant <name> <python expression on the source s>
mutant() {
	python3 - "$P" "$WORK/$1.go" "$2" <<'PY'
import sys
s = before = open(sys.argv[1], encoding="utf-8").read()
s = eval(sys.argv[3])
if s == before:
    sys.exit("the mutant changes nothing")
open(sys.argv[2], "w", encoding="utf-8").write(s)
PY
	printf '{"Replace":{"%s":"%s"}}' "$PWD/$P" "$WORK/$1.go" > "$WORK/$1.json"
	go test -c -overlay "$WORK/$1.json" -o "$WORK/$1.test" ./internal/configrepo
}
go test -c -o "$WORK/product.test" ./internal/configrepo
mutant anyowner 's.replace(" || !isOwn(there)", "")'
NOTURN='s.replace("dirlock.Lock(wait, p.records, scanLockFile)", "func() {}, error(nil)").replace("dirlock.Lock(ctx, p.records, scanLockFile)", "func() {}, ctx.Err()")'
NOLOOK='.replace("func (l *layout) intact() error {\n", "func (l *layout) intact() error {\n\tif l != nil {\n\t\treturn nil\n\t}\n")'
mutant noturn "$NOTURN"
mutant neither "$NOTURN$NOLOOK"'.replace("if err = l.named(); err == nil {", "if err == nil {")'
mutant locksfirst 's.replace("if err = l.named(); err == nil {", "if err == nil {")'
mutant emptyowner 's.replace("if !there.IsDir() || !isOwn(there) {\n\t\treturn errNotHeld", "if !there.IsDir() {\n\t\treturn errNotHeld")'
mutant anylength 's.replace("if err := p.longestFits(); err != nil {", "if err := p.longestFits(); false {").replace("if _, err := os.Lstat(filepath.Join(l.dir, name)); err != nil {", "if _, err := os.Lstat(filepath.Join(l.dir, name)); false {")'
chmod -R a+rX "$WORK"
run() { docker run --rm --pull=never --network none --read-only --cap-drop ALL -w /big -e HOME=/big --tmpfs /big:mode=1777 -v "$WORK:/t:ro" "$@"; }
TMP=/tmp:mode=1777,nosuid,nodev
echo "== a full tmpfs of 2 MiB"
run -u 501:20 --tmpfs $TMP,size=2m -e AEOS_TEST_SMALL_TMP=1 -e AEOS_TEST_LARGE_TMP=/big --entrypoint /t/product.test $IMAGE -test.v -test.run TestAReallyFull
echo "== the package's tests of the scan's place, as the Compose user, /tmp a tmpfs"
run -u 501:20 --tmpfs $TMP,exec --entrypoint /t/product.test $IMAGE -test.run 'Scan|Place|Temporary|Sweep|AStart|Record|ALink|Open|Receive|Gitleaks|Layout|NoSecret|Waiting|Descriptor|TakenName|ItselfIsHeld|NothingIsWritten|TheRoot|TheLockIs|ToldSo|RemoveEmpty|AText|AFile|ARule|ASecret|TheLine|Pieces|TheEnd|Names|NoOrdinary|WhatIsFound|OutOfTime|FailedQuestion|ManySuch|WhatCannot|AWaiting|SameCommitSent|WhatWasChecked'
root() { run --cap-add CHOWN --cap-add DAC_OVERRIDE -u 0:0 --tmpfs $TMP --entrypoint "/t/$1.test" $IMAGE -test.v -test.run "TestAStartLeavesAnotherUsers|TestAnotherUsersDirectoryIsNotHeld"; }
echo "== root: another user's directory"; root product
echo "== the same when nothing looks at the owner: must fail"
if root anyowner; then echo SURVIVED; exit 1; else echo detected; fi
echo "== the same when a directory is locked before it is looked at: must fail"
if root locksfirst; then echo SURVIVED; exit 1; else echo detected; fi
echo "== the same when an empty directory is removed whoever has it: must fail"
if root emptyowner; then echo SURVIVED; exit 1; else echo detected; fi
long() { run -u 501:20 --tmpfs $TMP --entrypoint "/t/$1.test" $IMAGE -test.v -test.run TestAFileGitleaksCannotOpen; }
echo "== a file whose whole path is too long for gitleaks"; long product
echo "== the same when nothing looks at the length: must fail"
if long anylength; then echo SURVIVED; exit 1; else echo detected; fi
# Two users in one container: 502 takes the names, 501 is the server.
beside() {
	docker run -d --name "$NAME" --pull=never --network none --read-only --cap-drop ALL -w /big -e HOME=/big --tmpfs /big:mode=1777 --tmpfs $TMP -v "$WORK:/t:ro" \
		-u 502:502 -e AEOS_TEST_TAKER=1 --entrypoint /t/product.test $IMAGE -test.v -test.run TestHelperTaker >/dev/null
	local status=0
	docker exec -u 501:20 -e AEOS_TEST_BESIDE_TAKER=1 "$NAME" "/t/$1.test" -test.v -test.run TestAnotherUserNeverGetsAScan || status=$?
	# Only now: the container ends with the other user's process, and what still runs in it is killed.
	docker exec -u 501:20 "$NAME" touch /tmp/stop
	docker wait "$NAME" >/dev/null; docker logs "$NAME" | grep "the other user"; docker rm "$NAME" >/dev/null
	return $status
}
echo "== another user takes every name that becomes free, and a sweep runs without pause"; beside product
echo "== the same without the turn, the name still looked at"; beside noturn || true
# The race is rare (up to 9 of 370 uploads in a run, and none in one run): one run without a failure says nothing.
# What must hold whatever the timing is shown by the tests with a fixed order (mutations.py: the turn, the name).
echo "== the same with neither, as in the first version: must fail in one of five runs"
for i in 1 2 3 4 5 none; do
	[ $i != none ] || { echo SURVIVED; exit 1; }
	if beside neither; then echo "run $i: no failure"; else echo "run $i: detected"; break; fi
done
for shape in "1 .md alike" "15 .md alike" "15 .svg alike" "1 .md mixed" "15 .svg mixed"; do
	echo "== the memory of four scans: directories for each file, the ending of its name, and files alike or the worst mix: $shape"
	run -u 501:20 --tmpfs $TMP -e TMPDIR=/big -e AEOS_TEST_MEMORY_DEPTH="$shape" --entrypoint /t/product.test $IMAGE -test.v -test.run TestTheMemoryOfFourScans
done
echo "== the time of four checks"
run -u 501:20 --tmpfs $TMP -e AEOS_TEST_TIME=1 --entrypoint /t/product.test $IMAGE -test.v -test.run TestTheTimeOfFourChecks
echo "== 2,000 files and a gitleaks with 24 descriptors"
run -u 501:20 --tmpfs $TMP,exec -e AEOS_TEST_DESCRIPTOR_RUNS=20 --entrypoint /t/product.test $IMAGE -test.v -test.run TestManyFilesWithFewDescriptors
