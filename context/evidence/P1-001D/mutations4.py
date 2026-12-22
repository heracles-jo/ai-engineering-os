"""P1-001D 4차 변형 검사 (3차 리뷰의 처리).

mutations3.py와 같은 틀이다: 한 번에 변형 하나를 저장소의 임시 사본에 넣고
그 test를 돌린다. 저장소의 파일은 고치지 않는다. 쓰는 법(저장소 뿌리에서):

    python3 context/evidence/P1-001D/mutations4.py unit  [id,id,...]
    AEOS_TEST_OWNER=p1-001d-2 python3 context/evidence/P1-001D/mutations4.py integ [id,...]

결과는 이 디렉터리의 mutations4-<kind>.txt에 쓴다. 판정은 출력으로 한다:
- KILLED: "--- FAIL"과 test 파일의 단언(`_test.go:`)이 있고 시간 초과가 아니다.
- BUILD: go vet이 실패했다. 검출로 치지 않는다.
- OTHER: 0이 아닌 종료이지만 단언 실패가 아니다(시간 초과, panic 등). 치지 않는다.
- PATTERN n: 바꿀 글이 한 번이 아니라 n번 있다. 돌리지 않는다.
- SURVIVED: test가 통과했다.

그때의 설명이다(6차 리뷰 A-L3, 7차에 덧붙임. 동작은 바꾸지 않았다): 이
script의 판정은 아래 글과 다르다. "--- FAIL"과 출력의 어느 줄에든
"_test.go:"가 있으면 KILLED로 셌고, 그 줄은 panic의 stack에서 올 수 있다:
보통의 panic도 KILLED가 될 수 있었다("panic: test timed out"만 OTHER).
5차부터의 판정은 mutations5.py를 본다.
"""
import os
import shutil
import subprocess
import sys
import tempfile

HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = subprocess.run(["git", "rev-parse", "--show-toplevel"], cwd=HERE,
                      capture_output=True, text=True, check=True).stdout.strip()

WK, ST, EN, KS = ("internal/worker/client.go", "internal/worker/state.go",
                  "internal/worker/enroll.go", "internal/worker/keystore.go")
DL = "internal/dirlock/dirlock.go"
LK = "internal/worker/lock.go"
GW, ID, UP = "internal/gateway/server.go", "internal/gateway/identity.go", "internal/enrollment/update.go"
WP, GP, EP = "./internal/worker/", "./internal/gateway/", "./internal/enrollment/"
U, I = False, True

M = [
    # B-M3, A-N3: one renewal request out at a time, its answer taken once
    ("Q1", "a request with every heartbeat", WK,
     "if csrSeq == 0 && workerproto.RenewalDue(", "if workerproto.RenewalDue(",
     WP, "TestALateAnswerToTheRequestOut", U),
    ("Q2", "an answer is taken more than once", WK,
     "\t\t\t\t\tkey := csrKey\n\t\t\t\t\tcsrSeq, csrKey = 0, \"\"\n",
     "\t\t\t\t\tkey := csrKey\n\t\t\t\t\tif spent {\n\t\t\t\t\t\tcsrSeq, csrKey = 0, \"\"\n\t\t\t\t\t}\n",
     WP, "TestAnAnswerIsTakenOnce", U),
    # B-M5: the directory as the system finds it
    ("P1", "the state directory cleaned as spelled", ST,
     "func resolveDir(dir string) (string, error) {\n",
     "func resolveDir(dir string) (string, error) {\n\tif true {\n\t\treturn filepath.Abs(dir)\n\t}\n",
     WP, "TestAStateDirectorySpelledAnotherWay|TestResolveDir", U),
    # B-M11: waiting for the lock ends
    ("C1", "waiting for the lock does not end with the context", DL,
     "\t\tcase <-ctx.Done():\n\t\t\tl.close()\n\t\t\treturn nil, ErrBusy\n",
     "\t\tcase <-make(chan struct{}):\n\t\t\tl.close()\n\t\t\treturn nil, ErrBusy\n",
     WP, "TestWaitingForTheLockEnds", U),
    ("C2", "a command waits without bound", LK,
     "ctx, cancel := context.WithTimeout(ctx, commandLockWait)",
     "ctx, cancel := context.WithCancel(ctx)",
     WP, "TestWaitingForTheLockEnds", U),
    ("C3", "a configuration command waits without bound", "internal/worker/config.go",
     "lockCtx, cancel := context.WithTimeout(ctx, commandLockWait)",
     "lockCtx, cancel := context.WithCancel(ctx)",
     WP, "TestWaitingForTheLockEnds", U),
    ("C4", "stopped while starting again from zero is a failure", WK,
     "\t\t\t\tif ctx.Err() != nil {\n\t\t\t\t\t// Stopped while it waited for the state directory.\n\t\t\t\t\treturn nil\n\t\t\t\t}\n", "",
     WP, "TestStoppedWhileItStartsAgainFromZero", U),
    # B-M10: one enrollment read
    ("R1", "the enrollment read without the lock", WK,
     "\tunlock, err := lockState(ctx, stateDir)\n\tif err != nil {\n\t\treturn State{}, nil, nil, err\n\t}\n\tdefer unlock()\n",
     "",
     WP, "TestReplacedWhileTheWorkerReads", U),
    # B-M12: immediate reconnects are bounded
    ("B1", "every change reconnects at once", WK,
     "\t\t\tif quick <= maxQuick {", "\t\t\tif true {",
     WP, "TestAnnouncementsThatComeAndGo", U),
    ("B2", "the wait is not said", WK,
     "log.Warn(\"what this Worker trusts or reads keeps changing before the gateway answers a heartbeat; waiting before connecting again\")",
     "log.Warn(\"waiting\")",
     WP, "TestAnnouncementsThatComeAndGo", U),
    ("B3", "progress does not reset the count", WK,
     "\t\tif w.progressed {\n\t\t\tquick = 0\n\t\t}\n", "",
     WP, "TestAnnouncementsAfterProgress", U),
    # B-M8: a key store that cannot decode
    ("E1", "a decoding failure is temporary", WK,
     "\tif encodingBroken(err) {", "\tif false && encodingBroken(err) {",
     WP, "TestAKeychainThatCannotDecodeTheKey", U),
    ("E2", "hex is not a decoding failure", WK,
     "errors.As(err, &corrupt) || errors.As(err, &invalid)", "errors.As(err, &corrupt) || invalid != 0 && errors.As(err, &invalid)",
     WP, "TestAKeychainThatCannotDecodeTheKey", U),
    # B-M6, A-N8: every key name salvaged, one role each
    ("S1", "a damaged key in use keeps the others", ST,
     "\tif storage != StorageOS && storage != StorageFile {\n\t\treturn \"\", nil\n\t}\n",
     "\tif storage != StorageOS && storage != StorageFile || !keyIDPattern.MatchString(text(\"keyId\")) {\n\t\treturn \"\", nil\n\t}\n",
     WP, "TestUndeletableKeysAreKept", U),
    ("S2", "an unknown store is salvaged", ST,
     "\tif storage != StorageOS && storage != StorageFile {\n\t\treturn \"\", nil\n\t}\n", "",
     WP, "TestUndeletableKeysAreKept", U),
    ("V1", "a pending key may be retired", ST,
     " || s.RetiredKeyID == s.PendingKeyID)", ")",
     WP, "TestState$", U),
    ("V2", "a stale key may be retired", ST,
     " || id == s.RetiredKeyID || slices.Contains", " || slices.Contains",
     WP, "TestState$", U),
    ("V3", "a stale key may come twice", ST,
     " || slices.Contains(s.StaleKeyIDs[:i], id)", " || i < 0",
     WP, "TestState$", U),
    ("V4", "saveState writes what cannot be read back", ST,
     "\tif err := s.validate(); err != nil {\n\t\treturn err\n\t}\n\treturn writeState(dir, s)",
     "\treturn writeState(dir, s)",
     WP, "TestState$", U),
    # Claude L2: the key of an unused renewal that cannot be removed
    ("X10", "an unused renewal's key is forgotten", WK,
     "\t\tif !slices.Contains(next.StaleKeyIDs, id) {\n\t\t\tnext.StaleKeyIDs = append(next.StaleKeyIDs, id)\n\t\t}\n", "",
     WP, "TestAnUnusedRenewalWhoseKeyCannotBeRemoved", U),
    # A-N9, B-L5: the gateway's identity work, one at a time
    ("G1", "identity work not serialized", ID,
     "\tunlock, err := dirlock.Lock(ctx, resolved, \"gateway.lock\")\n",
     "\tunlock, err := func() (func(), error) { return func() {}, nil }()\n\t_ = ctx\n",
     GP, "TestRotationRemovesOnlyWhatItRead", U),
    # The third review's L8, L9: the tests see what they say
    ("L8", "the Worker stops trying after a trust change", WK,
     "\t\t\tlog.Info(\"trusted gateway certificates changed; connecting with them\")\n\t\t\tagain = true",
     "\t\t\t<-ctx.Done()\n\t\t\treturn nil",
     WP, "TestTrustChangeEndsTheChannel", U),
    ("L9", "the silence timer is not reset by an answer", WK,
     "\t\t\t\tsilence.Reset(2 * s.interval)\n", "",
     WP, "TestABlockedSendEndsTheStream", U),
    # A-N7: a rollback after the Worker moved
    ("RB1", "activation retires the parent without the link", UP,
     "AND parent.fingerprint = c.renewed_from", "AND parent.fingerprint <> c.fingerprint",
     EP, "TestRollbackAfterTheWorkerMoved", I),
]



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
    if "panic: test timed out" in out:
        return "OTHER"
    if "--- FAIL" in out and "_test.go:" in out:
        return "KILLED"
    return "OTHER"


def main():
    kind = sys.argv[1] if len(sys.argv) > 1 else "unit"
    pick = sys.argv[2].split(",") if len(sys.argv) > 2 else None
    want = I if kind == "integ" else U
    results = []
    with tempfile.TemporaryDirectory(prefix="p1-001d-mut4-") as tmp:
        copy_tree(tmp)
        for mid, what, f, old, new, pkg, run, integ in M:
            if integ != want or (pick and mid not in pick):
                continue
            path = os.path.join(tmp, f)
            orig = open(path, encoding="utf-8").read()
            if orig.count(old) != 1:
                results.append((mid, what, "PATTERN %d" % orig.count(old), ""))
                print(mid, "PATTERN", orig.count(old), flush=True)
                continue
            open(path, "w", encoding="utf-8").write(orig.replace(old, new))
            try:
                build = ["mise", "exec", "--", "go", "vet"] + (["-tags", "integration"] if integ else []) + [pkg]
                b = subprocess.run(build, cwd=tmp, capture_output=True, text=True, timeout=600)
                if b.returncode != 0:
                    results.append((mid, what, "BUILD", (b.stdout + b.stderr)[-600:]))
                    print(mid, "BUILD", flush=True)
                    continue
                if integ:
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
    name = "mutations4-%s%s.txt" % (kind, "-" + "-".join(pick) if pick else "")
    with open(os.path.join(HERE, name), "w", encoding="utf-8") as fo:
        for mid, what, v, detail in results:
            fo.write("## %s %s: %s\n%s\n\n" % (mid, what, v, detail.rstrip()))


if __name__ == "__main__":
    main()
