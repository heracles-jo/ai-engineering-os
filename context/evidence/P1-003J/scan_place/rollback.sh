#!/bin/bash
# The runbook's way back to a build from before this change, with that build and what a killed server left.
# From the repository's root: bash context/evidence/P1-003J/scan_place/rollback.sh [<earlier commit>]
# The commands of the second way are taken out of docs/runbooks/RECOVERY.md as they are printed there.
set -euo pipefail
OLD=${1:-b329f7b}
WORK="$(cd "$(mktemp -d)" && pwd -P)"; trap 'rm -rf "$WORK"' EXIT
export TMPDIR="$WORK/tmp"; mkdir -m 700 "$TMPDIR" "$WORK/old" "$WORK/config"
git archive "$OLD" | tar -x -C "$WORK/old"
cat > "$WORK/zz_test.go" <<'GO'
package configrepo

import (
	"bytes"
	"context"
	"os"
	"testing"
)

func TestZZBundle(t *testing.T) {
	c := newClient(t)
	c.revision(basic)
	if err := os.WriteFile(os.Getenv("ZZ_BUNDLE"), c.bundle(""), 0o600); err != nil {
		t.Fatal(err)
	}
}

// A start with gitleaks, a check, and the end.
func TestZZStart(t *testing.T) {
	s, err := Open(context.Background(), os.Getenv("ZZ_ROOT"))
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(os.Getenv("ZZ_BUNDLE"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Receive(context.Background(), testKey, "", bytes.NewReader(raw)); err != nil {
		t.Fatal(err)
	}
}
GO
cp "$WORK/zz_test.go" "$WORK/old/internal/configrepo/zz_test.go"
printf '{"Replace":{"%s":"%s"}}' "$PWD/internal/configrepo/zz_test.go" "$WORK/zz_test.go" > "$WORK/overlay.json"
go test -c -overlay "$WORK/overlay.json" -o "$WORK/new.test" ./internal/configrepo
(cd "$WORK/old" && go test -c -o "$WORK/old.test" ./internal/configrepo)
sed -n '/^# aeos-scan-leftovers$/,/^```$/p' docs/runbooks/RECOVERY.md | sed '$d' > "$WORK/leftovers.sh"
grep -q 'rm -rf' "$WORK/leftovers.sh" || { echo "the runbook has no such commands"; exit 1; }
export ZZ_BUNDLE="$WORK/bundle" ZZ_ROOT="$WORK/config"
"$WORK/new.test" -test.run TestZZBundle >/dev/null
start() { "$WORK/$1.test" -test.run TestZZStart > "$WORK/out" 2>&1 || { cat "$WORK/out"; exit 1; }; echo "the $1 build started, checked an upload and stopped"; }
start new
state() {
	copies=$(find "$TMPDIR" -maxdepth 1 -name 'aeos-scan-*' | wc -l | tr -d ' ')
	records=$(find "$ZZ_ROOT/scanner" -name 'aeos-scan-*' | wc -l | tr -d ' ')
	echo "  copies: $copies, records: $records"
	[ "$copies $records" = "$1" ] || { echo "expected $1"; exit 1; }
}
killed() { # the new build, killed while it scans
	mkfifo "$WORK/said"
	AEOS_TEST_SCAN_ROOT="$ZZ_ROOT" AEOS_TEST_SCAN_BUNDLE="$ZZ_BUNDLE" "$WORK/new.test" -test.run '^TestHelperServerInAScan$' > "$WORK/said" &
	pid=$!; read -r _ < "$WORK/said"; kill -9 $pid; wait $pid 2>/dev/null || true; rm "$WORK/said"
	echo "the new build was killed in a scan"; state "1 1"
}
echo "== before going back: the new build once more, then the earlier one"
killed; start new; state "0 0"; start old; state "0 0"
echo "== the earlier build runs already"
killed; start old; state "1 1"
# What must stay: a directory no record tells of, and a link a record tells of.
mkdir "$TMPDIR/aeos-scan-other" "$WORK/precious"; touch "$WORK/precious/x"
L=aeos-scan-00000000000000000000000000000000; ln -s "$WORK/precious" "$TMPDIR/$L"; echo "$TMPDIR" > "$ZZ_ROOT/scanner/$L"
(cd "$ZZ_ROOT" && sh "$WORK/leftovers.sh") | sed "s|$WORK|<work>|"; state "2 1"
[ -f "$WORK/precious/x" ] && [ -d "$TMPDIR/aeos-scan-other" ]
echo "== a temporary directory that cannot be looked into"
rm "$TMPDIR/$L"; chmod 000 "$TMPDIR"; (cd "$ZZ_ROOT" && sh "$WORK/leftovers.sh") | sed "s|$WORK|<work>|"; chmod 700 "$TMPDIR"; state "1 1"
echo "== and once it can: the record goes, the copy no record tells of is named"
(cd "$ZZ_ROOT" && sh "$WORK/leftovers.sh") | sed "s|$WORK|<work>|"; state "1 0"
rm -r "$TMPDIR/aeos-scan-other"; (cd "$ZZ_ROOT" && sh "$WORK/leftovers.sh") | grep -v "^/private/tmp/\|^/tmp/"; state "0 0"
echo "== not in the directory of the store, and with records that cannot be read"
(cd "$WORK/precious" && sh "$WORK/leftovers.sh") | grep -v "^/private/tmp/\|^/tmp/" | tee "$WORK/said"; grep -q "^cannot look in: scanner/" "$WORK/said"
chmod 000 "$ZZ_ROOT/scanner"; (cd "$ZZ_ROOT" && sh "$WORK/leftovers.sh") | grep -v "^/private/tmp/\|^/tmp/" | tee "$WORK/said"; chmod 700 "$ZZ_ROOT/scanner"; grep -q "^cannot look in: scanner/" "$WORK/said"
if grep -q "nothing is left" "$WORK/said"; then exit 1; fi
start old
echo "done"
