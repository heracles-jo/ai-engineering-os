"""P1-001D 6차 변형 검사 (5차 리뷰의 처리).

mutations5.py와 같은 틀이고 같은 판정이다: 한 번에 변형 하나를 저장소의 임시
사본에 넣고 그 test를 돌린다. 저장소의 파일은 고치지 않는다. 쓰는 법(저장소
뿌리에서):

    python3 context/evidence/P1-001D/mutations6.py unit [id,id,...]

결과는 이 디렉터리의 mutations6-<kind>.txt에 쓴다. 판정:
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

WK, ST, CF = "internal/worker/client.go", "internal/worker/state.go", "internal/worker/config.go"
DL, DU = "internal/dirlock/dirlock.go", "internal/dirlock/dirlock_unix.go"
ID = "internal/gateway/identity.go"
CW = "cmd/worker/main.go"
CC = "cmd/controlplane/main.go"
WP, GP, DP = "./internal/worker/", "./internal/gateway/", "./internal/dirlock/"
CWP, CCP = "./cmd/worker/", "./cmd/controlplane/"

M = [
    # B-M6: a record the Worker reads is read as the Worker reads it
    ("K2", "a replacement reads every record field by field, as the fifth round did", ST,
     [("\tif s, err := decodeState(record); err == nil {\n", "\tif s, err := decodeState(record); false && err == nil {\n")],
     WP, "TestReplacingAnEnrollmentThatCannotBeLoaded|TestUndeletableKeysAreKept"),
    ("K3", "a readable record's key names are not checked for the form of a key id", ST,
     [("\t\t\tif keyIDPattern.MatchString(id) && !slices.Contains(ids, id) {\n",
       "\t\t\tif id != \"\" && !slices.Contains(ids, id) {\n")],
     WP, "TestUndeletableKeysAreKept"),
    # B-L10: an answer to the Worker's own acknowledgement is no progress
    ("A4", "an answer to an update acknowledgement is progress", WK,
     [("if a.GetSeq() <= acked || a.GetSeq() > seq || ownAcks[a.GetSeq()] {",
       "if a.GetSeq() <= acked || a.GetSeq() > seq {")],
     WP, "TestAnAnswerToAnAcknowledgementIsNoProgress"),
    # B-L16: an update of the seq kept already is kept once
    ("S1", "an update of the seq kept already is kept again", WK,
     [("\tif u.GetSeq() <= s.state.ControlSeq {\n", "\tif u.GetSeq() < s.state.ControlSeq {\n")],
     WP, "TestKeepIsOnce"),
    # B-L18: validity is checked at the time the lock was taken
    ("T1", "a rotation checks the time it was asked at, not the time it got the lock", ID,
     [("\treturn unlock, now.Add(time.Since(start)), nil\n", "\treturn unlock, now.Add(0*time.Since(start)), nil\n")],
     GP, "TestARotationThatWaitedChecksTheTimeItGotTheLock"),
    # B-L17: serve itself decides the CA directory
    ("C1", "serve takes the CA directory as given", CC,
     [("\t\t\tif o.caDir != \"\" {\n\t\t\t\to.caDir = dirlock.Dir(o.caDir)\n\t\t\t}\n", "")],
     CCP, "TestEveryCommandTakesTheCADirectoryAsSpelled"),
    # The verdict does not count a panic (as V5 of the fifth round)
    ("W0", "a test that panics", "internal/worker/review4_test.go",
     [("\talternating(t, func(_ int, stream serverStream) error {\n\t\treturn stream.Send(ctlAck(99))\n\t}, 4)\n",
       "\tvar m map[string]int\n\tm[\"x\"] = 1\n\tt.Errorf(\"after\")\n")],
     WP, "TestAnAnswerToNothingSentIsNoProgress"),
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
    with tempfile.TemporaryDirectory(prefix="p1-001d-mut6-") as tmp:
        copy_tree(tmp)
        for mid, what, f, pairs, pkg, run in M:
            if pick and mid not in pick:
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
                b = subprocess.run(["mise", "exec", "--", "go", "vet", pkg], cwd=tmp,
                                   capture_output=True, text=True, timeout=600)
                if b.returncode != 0:
                    results.append((mid, what, "BUILD", (b.stdout + b.stderr)[-600:]))
                    print(mid, "BUILD", flush=True)
                    continue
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
    name = "mutations6-%s%s.txt" % (kind, "-" + "-".join(pick) if pick else "")
    with open(os.path.join(HERE, name), "w", encoding="utf-8") as fo:
        for mid, what, v, detail in results:
            fo.write("## %s %s: %s\n%s\n\n" % (mid, what, v, detail.rstrip()))


if __name__ == "__main__":
    main()
