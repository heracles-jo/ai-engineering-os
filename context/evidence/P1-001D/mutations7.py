"""P1-001D 7차 변형 검사 (6차 리뷰의 처리).

mutations6.py와 같은 틀이고 같은 판정이다: 한 번에 변형 하나를 저장소의 임시
사본에 넣고 그 test를 돌린다. 저장소의 파일은 고치지 않는다. 쓰는 법(저장소
뿌리에서):

    python3 context/evidence/P1-001D/mutations7.py unit [id,id,...]
    AEOS_TEST_OWNER=<label> python3 context/evidence/P1-001D/mutations7.py integ [id,...]

integ는 사본의 scripts/test-integration.sh(일회용 PostgreSQL container, 끝나면
지운다)로 돈다. 결과는 이 디렉터리의 mutations7-<kind>.txt에 쓴다. 판정:
- KILLED: 0이 아닌 종료이고, `<이름>_test.go:<줄>: ` 꼴의 줄(t.Error·t.Fatal이 쓰는
  꼴. t.Log도 같은 꼴이어서 그 줄이 단언에서 났다는 증명은 아니다)이 있고,
  출력 어디에도 "panic:"이 없다.
- BUILD: go vet이 실패했다. 검출로 치지 않는다.
- OTHER: 0이 아닌 종료이지만 위가 아니다(panic, 시간 초과 등). 치지 않는다.
- PATTERN n: 바꿀 글이 한 번이 아니라 n번 있다. 돌리지 않는다.
- SURVIVED: test가 통과했다.
"""
import os
import re
import shutil
import subprocess
import sys
import tempfile

HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = subprocess.run(["git", "rev-parse", "--show-toplevel"], cwd=HERE,
                      capture_output=True, text=True, check=True).stdout.strip()

WK, ST = "internal/worker/client.go", "internal/worker/state.go"
EN = "internal/worker/enroll.go"
ID = "internal/gateway/identity.go"
GS = "internal/gateway/server.go"
CWC = "cmd/worker/config.go"
WP, GP, CWP = "./internal/worker/", "./internal/gateway/", "./cmd/worker/"
INTEG = "integ"

M = [
    # A-M17 (B): the Worker keeps a renewal and takes it up
    ("R1", "a kept renewal does not become the key in use", WK,
     [("\tnext.RetiredKeyID, next.KeyID, next.PendingKeyID = next.KeyID, next.PendingKeyID, \"\"\n\treturn true, nil\n",
       "\tnext.PendingKeyID = \"\"\n\treturn true, nil\n")],
     WP, "TestRenewedCertificateIsTakenUp$"),
    ("R2", "the replaced key goes when the renewal is kept, before the answer", WK,
     [("\tnext.RetiredKeyID, next.KeyID, next.PendingKeyID = next.KeyID, next.PendingKeyID, \"\"\n\treturn true, nil\n",
       "\told := next.KeyID\n\tnext.KeyID, next.PendingKeyID = next.PendingKeyID, \"\"\n\ts.discard(next, old)\n\treturn true, nil\n")],
     WP, "TestReplacedKeyGoesOnlyAfterTheAnswer$"),
    # Claude L4: the silence cuts a send that blocks
    ("B1", "the silence does not cut the stream", WK,
     [("\t\tstalled.Store(true)\n\t\tcancel()\n", "\t\tstalled.Store(true)\n")],
     WP, "TestABlockedSendEndsTheStream$"),
    # Claude L2: --replace removes the stale keys of a readable record
    ("Q4", "a readable record's stale keys are not removed", ST,
     [("append([]string{s.KeyID, s.PendingKeyID, s.RetiredKeyID}, s.StaleKeyIDs...)",
       "[]string{s.KeyID, s.PendingKeyID, s.RetiredKeyID}")],
     WP, "TestUndeletableKeysAreKept$"),
    # B-L20: two enrollments in one directory take turns
    ("E1", "enroll takes no lock of the state directory", EN,
     [("\tunlock, err := lockForCommand(ctx, o.StateDir)\n",
       "\tunlock, err := func() (func(), error) { return func() {}, nil }()\n")],
     WP, "TestAnEnrollmentRemovesOnlyTheKeyItWasAskedToReplace$"),
    # B-L18: the clock is read once the lock is held
    ("T2", "the clock is read before the lock", ID,
     [("\tidentitiesLocking()\n\tunlock, err := lockIdentities(dir)\n\tif err != nil {\n\t\treturn nil, time.Time{}, err\n\t}\n\treturn unlock, clock(), nil\n",
       "\tat := clock()\n\tidentitiesLocking()\n\tunlock, err := lockIdentities(dir)\n\tif err != nil {\n\t\treturn nil, time.Time{}, err\n\t}\n\treturn unlock, at, nil\n")],
     GP, "TestAnOperationThatWaitedChecksTheTimeItGotTheLock$"),
    # B-L17: config status reads the directory it was given
    ("D1", "config status reads the directory beside the one it was given", CWC,
     [("\t\t\t\tscopes, err := configsync.ReadStatus(*stateDir)\n",
       "\t\t\t\tscopes, err := configsync.ReadStatus(*stateDir + \"/../e\")\n")],
     CWP, "TestEveryCommandTakesTheStateDirectoryAsSpelled"),
    # B-L19: one announcement of the pins on a stream
    ("P1", "the gateway announces the pins twice", GS,
     [("\t\t\tif err := send(&workerv1.ControlEnvelope{Payload: &workerv1.ControlEnvelope_GatewayPins{\n\t\t\t\tGatewayPins: &workerv1.GatewayPins{Current: s.pin, Next: s.nextPin}}}); err != nil {\n\t\t\t\treturn end(\"send\", err)\n\t\t\t}\n",
       "\t\t\tfor range 2 {\n\t\t\t\tif err := send(&workerv1.ControlEnvelope{Payload: &workerv1.ControlEnvelope_GatewayPins{\n\t\t\t\t\tGatewayPins: &workerv1.GatewayPins{Current: s.pin, Next: s.nextPin}}}); err != nil {\n\t\t\t\t\treturn end(\"send\", err)\n\t\t\t\t}\n\t\t\t}\n")],
     INTEG, "TestUpdatesReplayOverTheStream$"),
    # Found in the seventh round's checks: no deadline after the handler returned
    ("L1", "the handler does not say it is done", GS,
     [("\t\t\tlive := newLiveController(w)\n\t\t\tdefer live.end()\n", "\t\t\tlive := newLiveController(w)\n")],
     GP, "TestNoDeadlineAfterTheHandlerReturned$|TestDeadlinesWhileTheHandlerRuns$"),
    ("L2", "a deadline is set after the end", GS,
     [("\tif l.done {\n\t\treturn\n\t}\n", "")],
     GP, "TestNoDeadlineAfterTheHandlerReturned$|TestDeadlinesWhileTheHandlerRuns$"),
    # The verdict does not count a panic (as W0 of the sixth round)
    ("W0", "a test that panics", "internal/worker/review4_test.go",
     [("\talternating(t, func(_ int, stream serverStream) error {\n\t\treturn stream.Send(ctlAck(99))\n\t}, 4)\n",
       "\tvar m map[string]int\n\tm[\"x\"] = 1\n\tt.Errorf(\"after\")\n")],
     WP, "TestAnAnswerToNothingSentIsNoProgress$"),
]

ASSERTION = re.compile(r"^\s+\S+_test\.go:\d+: ", re.M)


def copy_tree(dst):
    files = subprocess.run(["git", "ls-files", "-co", "--exclude-standard", "-z"], cwd=ROOT,
                           capture_output=True, check=True).stdout.split(b"\0")
    for f in files:
        if not f:
            continue
        rel = f.decode()
        src = os.path.join(ROOT, rel)
        if not os.path.isfile(src):
            continue
        out = os.path.join(dst, rel)
        os.makedirs(os.path.dirname(out), exist_ok=True)
        shutil.copy2(src, out)


def verdict(code, out):
    if code == 0:
        return "SURVIVED"
    if "panic:" in out:
        return "OTHER"
    if ASSERTION.search(out):
        return "KILLED"
    return "OTHER"


def main():
    kind = sys.argv[1] if len(sys.argv) > 1 else "unit"
    pick = sys.argv[2].split(",") if len(sys.argv) > 2 else None
    results = []
    with tempfile.TemporaryDirectory(prefix="p1-001d-mut7-") as tmp:
        copy_tree(tmp)
        for mid, what, f, pairs, pkg, run in M:
            if pick and mid not in pick:
                continue
            if (pkg == INTEG) != (kind == "integ"):
                continue
            path = os.path.join(tmp, f)
            orig = open(path, encoding="utf-8").read()
            changed, bad = orig, None
            for old, new in pairs:
                if changed.count(old) != 1:
                    bad = changed.count(old)
                    break
                changed = changed.replace(old, new)
            if bad is not None:
                results.append((mid, what, "PATTERN %d" % bad, ""))
                print(mid, "PATTERN", bad, flush=True)
                continue
            open(path, "w", encoding="utf-8").write(changed)
            try:
                vet = ["mise", "exec", "--", "go", "vet", "-tags", "integration", "./..."] if pkg == INTEG else ["mise", "exec", "--", "go", "vet", pkg]
                b = subprocess.run(vet, cwd=tmp,
                                   capture_output=True, text=True, timeout=600)
                if b.returncode != 0:
                    results.append((mid, what, "BUILD", (b.stdout + b.stderr)[-600:]))
                    print(mid, "BUILD", flush=True)
                    continue
                if pkg == INTEG:
                    cmd = ["mise", "exec", "--", "bash", "scripts/test-integration.sh", "-run", run]
                else:
                    cmd = ["mise", "exec", "--", "go", "test", "-count=1", "-timeout=10m", "-run", run, pkg]
                p = subprocess.run(cmd, cwd=tmp, capture_output=True, text=True, timeout=1800)
                out = p.stdout + p.stderr
                v = verdict(p.returncode, out)
                lines = [l for l in out.splitlines()
                         if "_test.go:" in l or l.startswith(("--- FAIL", "FAIL", "panic"))
                         or (l.startswith("ok") and "no tests to run" not in l)][:8]
                results.append((mid, what, v, "\n".join(lines)))
                print(mid, v, flush=True)
            finally:
                open(path, "w", encoding="utf-8").write(orig)
    name = "mutations7-%s%s.txt" % (kind, "-" + "-".join(pick) if pick else "")
    with open(os.path.join(HERE, name), "w", encoding="utf-8") as fo:
        for mid, what, v, detail in results:
            fo.write("## %s %s: %s\n%s\n\n" % (mid, what, v, detail.rstrip()))


if __name__ == "__main__":
    main()
