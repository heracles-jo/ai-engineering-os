"""P1-001D 5차 변형 검사 (4차 리뷰의 처리).

mutations4.py와 같은 틀이다: 한 번에 변형 하나를 저장소의 임시 사본에 넣고
그 test를 돌린다. 저장소의 파일은 고치지 않는다. 변형 하나는 한 파일에서
바꿀 글의 짝 하나 이상이다(import를 함께 바꿀 때). 쓰는 법(저장소 뿌리에서):

    python3 context/evidence/P1-001D/mutations5.py unit [id,id,...]

결과는 이 디렉터리의 mutations5-<kind>.txt에 쓴다. 판정은 출력으로 한다(4차
리뷰 A-L3: 4차의 판정은 panic의 stack에 test 파일이 나오면 검출로 셌다):
- KILLED: 0이 아닌 종료이고, test의 단언 줄(`    <이름>_test.go:<줄>: `, t.Error와
  t.Fatal이 쓰는 꼴)이 있고, 출력 어디에도 "panic:"이 없다.
- BUILD: go vet이 실패했다. 검출로 치지 않는다.
- OTHER: 0이 아닌 종료이지만 위가 아니다(panic, 시간 초과 등). 치지 않는다.
- PATTERN n: 바꿀 글이 한 번이 아니라 n번 있다. 돌리지 않는다.
- SURVIVED: test가 통과했다.

그때의 설명이다(6차 리뷰 A-L3, 7차에 덧붙임. 동작은 바꾸지 않았다): 아래의
"단언 줄"은 정규식이 보는 꼴(`    <이름>_test.go:<줄>: `)이고, t.Log가 쓰는
진단 줄도 같은 꼴이어서 단언과 가르지 못한다.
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
    # Rule 1 (A-N14, A-N15, B-M5, B-M13–M15): one reading of a directory
    ("D1", "the lock opens the directory as spelled, not as cleaned", DL,
     [("l, err := open(Dir(dir), file)", "l, err := open(dir, file)")],
     DP, "TestLockIsOfTheDirectoryAsSpelled"),
    ("D2", "Dir resolves links, as the fourth round did", DL,
     [("func Dir(arg string) string { return filepath.Clean(arg) }",
       "func Dir(arg string) string {\n\tif r, err := filepath.EvalSymlinks(arg); err == nil {\n\t\treturn r\n\t}\n\treturn filepath.Clean(arg)\n}")],
     CWP, "TestEveryCommandTakesTheStateDirectoryAsSpelled"),
    ("D3", "aeos-worker takes the state directory as given", CW,
     [("\t\tstateDir = dirlock.Dir(stateDir)\n", "\t\t_ = dirlock.Dir\n")],
     CWP, "TestEveryCommandTakesTheStateDirectoryAsSpelled"),
    ("D4", "the gateway commands take the CA directory as given", CC,
     [("\t\tdir = dirlock.Dir(dir)\n\t\treturn nil\n\t}\n\tdescribe := func(cmd *cobra.Command, ca *enrollment.Authority)",
       "\t\treturn nil\n\t}\n\tdescribe := func(cmd *cobra.Command, ca *enrollment.Authority)")],
     CCP, "TestCAInitMakesTheDirectoryAsSpelled"),
    ("D5", "the configuration follower is given the state directory as the system finds it", CF,
     [("\tsyncer, err := configsync.New(configsync.Options{\n\t\tStateDir: stateDir,",
       "\tif r, err := filepath.EvalSymlinks(stateDir); err == nil {\n\t\tstateDir = r\n\t}\n\tsyncer, err := configsync.New(configsync.Options{\n\t\tStateDir: stateDir,"),
      ("import (\n", "import (\n\t\"path/filepath\"\n")],
     WP, "TestTheDirectoriesStayApart"),
    # B-L11, B-L12: what the lock opens, and an ended wait
    ("D6", "a free lock is taken after the context ended", DL,
     [("\t\t\tif ctx.Err() != nil {\n\t\t\t\tl.release()\n\t\t\t\treturn nil, ErrBusy\n\t\t\t}\n", "")],
     DP, "TestLockAfterTheContextEnded"),
    ("D7", "the directory is opened waiting for a writer", DU,
     [("os.OpenFile(dir, os.O_RDONLY|syscall.O_NONBLOCK, 0)", "os.OpenFile(dir, os.O_RDONLY, 0)")],
     DP, "TestLockRefusesAPipe"),
    ("D8", "a file is locked as a directory", DU,
     [("err != nil || !info.IsDir()", "err != nil || info == nil")],
     DP, "TestLockRefusesAFile"),
    # B-M16 and Claude's L1: the gateway's certificates under its lock
    ("G2", "a server reads the certificates without the lock", ID,
     [("\tunlock, err := lockIdentities(dir)\n\tif err != nil {\n\t\treturn nil, nil, err\n\t}\n",
       "\tunlock, err := func() {}, error(nil)\n\tif err != nil {\n\t\treturn nil, nil, err\n\t}\n")],
     GP, "TestAServerReadsTheCertificatesOfOneMoment"),
    ("G3", "prepare takes no lock", ID,
     [("\tunlock, err := lockIdentities(dir)\n\tif err != nil {\n\t\treturn nil, err\n\t}\n",
       "\tunlock, err := func() {}, error(nil)\n\tif err != nil {\n\t\treturn nil, err\n\t}\n")],
     GP, "TestTheCertificateCommandsTakeTheLock"),
    ("G4", "serve reads the certificate in use and the prepared one apart", CC,
     [("\tid, prepared, err := gateway.LoadIdentities(o.caDir, now)\n",
       "\tid, err = gateway.LoadIdentity(o.caDir, now)\n\tvar prepared *gateway.Identity\n\tif err == nil {\n\t\tprepared, err = gateway.LoadNextIdentity(o.caDir, now)\n\t}\n")],
     CCP, "TestServeWaitsForTheCertificateCommands|TestServeGatewayPins|TestEveryCommandTakesTheCADirectoryAsSpelled"),
    # B-M6: field names matched as the reader matches them
    ("K1", "a replacement matches field names by their case", ST,
     [("\tif json.Unmarshal(record, &fields) != nil {\n\t\treturn \"\", nil\n\t}\n",
       "\tif json.Unmarshal(record, &fields) != nil || !strings.Contains(string(record), `\"keyStorage\"`) {\n\t\treturn \"\", nil\n\t}\n")],
     WP, "TestReplacingAnEnrollmentThatCannotBeLoaded|TestUndeletableKeysAreKept"),
    # B-L10: only an answer to what was sent and not answered
    ("A1", "an answer said again keeps the stream alive", WK,
     [("if a.GetSeq() <= acked || a.GetSeq() > seq {", "if a.GetSeq() < acked || a.GetSeq() > seq {")],
     WP, "TestAnAnswerSaidAgainIsNoSignOfLife"),
    ("A2", "an answer to nothing sent is progress", WK,
     [("if a.GetSeq() <= acked || a.GetSeq() > seq {", "if a.GetSeq() <= acked {")],
     WP, "TestAnAnswerToNothingSentIsNoProgress"),
    ("A3", "an update kept already is progress", WK,
     [("\t\t\t\tif u.GetSeq() > s.state.ControlSeq {\n\t\t\t\t\ts.progressed = true\n",
       "\t\t\t\tif true {\n\t\t\t\t\ts.progressed = true\n")],
     WP, "TestAnUpdateSentAgainIsNoProgress"),
    # Claude's L1: an update is progress; hex of an odd length is damage
    ("Y3", "an update is no progress", WK,
     [("\t\t\t\tif u.GetSeq() > s.state.ControlSeq {\n\t\t\t\t\ts.progressed = true\n",
       "\t\t\t\tif false {\n\t\t\t\t\ts.progressed = true\n")],
     WP, "TestANewUpdateIsProgress"),
    ("Y9", "hex of an odd length is a passing fault", WK,
     [("|| errors.Is(err, hex.ErrLength)", "")],
     WP, "TestAKeychainThatCannotDecodeTheKey"),
    # B-L13: the cleanup warning survives a status that cannot be read
    ("E3", "the keys left are dropped when status fails", CW,
     [("\t\t\treturn errors.Join(err, left)\n", "\t\t\treturn err\n")],
     CWP, "TestKeysLeftAreSaidWhateverFollows"),
    # B-L9, B-L14: the events themselves
    ("L9", "the silence timer is not reset by an answer", WK,
     [("\t\t\t\tsilence.Reset(2 * s.interval)\n", "")],
     WP, "TestABlockedSendEndsTheStream"),
    ("R1", "the enrollment read without the lock", WK,
     [("\tunlock, err := lockState(ctx, stateDir)\n\tif err != nil {\n\t\treturn State{}, nil, nil, err\n\t}\n\tdefer unlock()\n", "")],
     WP, "TestReplacedWhileTheWorkerReads"),
    # A-L3 itself: a verdict that does not count a panic
    ("V5", "a test that panics", "internal/worker/review4_test.go",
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
    with tempfile.TemporaryDirectory(prefix="p1-001d-mut5-") as tmp:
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
    name = "mutations5-%s%s.txt" % (kind, "-" + "-".join(pick) if pick else "")
    with open(os.path.join(HERE, name), "w", encoding="utf-8") as fo:
        for mid, what, v, detail in results:
            fo.write("## %s %s: %s\n%s\n\n" % (mid, what, v, detail.rstrip()))


if __name__ == "__main__":
    main()
