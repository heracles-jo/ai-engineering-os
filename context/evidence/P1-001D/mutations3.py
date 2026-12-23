"""P1-001D 3차 변형 검사 (2차 리뷰의 처리).

한 번에 변형 하나를 저장소의 임시 사본에 넣고 그 test를 돌린다. 저장소의
파일은 고치지 않는다. 쓰는 법(저장소 뿌리에서):

    python3 context/evidence/P1-001D/mutations3.py unit  [id,id,...]
    AEOS_TEST_OWNER=p1-001d-2 python3 context/evidence/P1-001D/mutations3.py integ [id,...]

integ는 사본의 scripts/test-integration.sh(일회용 PostgreSQL container,
끝나면 지운다)로 돌린다. 결과는 이 디렉터리의 mutations3-<kind>.txt에 쓴다.

판정은 출력으로 한다. 0이 아닌 종료만으로 세지 않는다:
- KILLED: "--- FAIL"과 test 파일의 단언(`_test.go:`)이 있고 시간 초과가 아니다.
- BUILD: go vet이 실패했다(변형이 compile되지 않음). 검출로 치지 않는다.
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
GW, ID, UP = "internal/gateway/server.go", "internal/gateway/identity.go", "internal/enrollment/update.go"
WP, GP, EP = "./internal/worker/", "./internal/gateway/", "./internal/enrollment/"
U, I = False, True

M = [
    # B-H3: trust changes end the channel
    ("T1", "a promotion keeps the channel", WK,
     "\tif promoted {\n\t\ts.log.Info(\"the gateway presents the certificate it announced; trusting it alone\")\n\t\treturn errTrustChanged\n\t}",
     "\tif promoted {\n\t\ts.log.Info(\"the gateway presents the certificate it announced; trusting it alone\")\n\t}",
     WP, "TestTrustChangeEndsTheChannel", U),
    ("T2", "an announcement or withdrawal keeps the channel", WK,
     "\t\t\t\tif s.state.NextServerPin != trusted {\n\t\t\t\t\treturn connected, errTrustChanged\n\t\t\t\t}",
     "\t\t\t\t_ = trusted",
     WP, "TestTrustChangeEndsTheChannel", U),
    # B-M5, A-N2, Claude N2: one writer at a time
    ("L1", "the running Worker writes without the lock", WK,
     "func (s *session) change(fn func(next *State) error) error {\n\tunlock, err := lockState(s.stateDir)",
     "func (s *session) change(fn func(next *State) error) error {\n\tunlock, err := func() (func(), error) { return func() {}, nil }()",
     WP, "TestStateWritersTakeTurns", U),
    ("L2", "trust-server writes without the lock", ST,
     "\tunlock, err := lockState(dir)\n\tif err != nil {\n\t\treturn State{}, err\n\t}",
     "\tunlock, err := func() (func(), error) { return func() {}, nil }()\n\tif err != nil {\n\t\treturn State{}, err\n\t}",
     WP, "TestStateWritersTakeTurns", U),
    ("L3", "enroll writes without the lock", EN,
     "unlock, err := lockState(o.StateDir)",
     "unlock, err := func() (func(), error) { return func() {}, nil }()",
     WP, "TestStateWritersTakeTurns", U),
    # A-N1: a quiet stream notices worker.json
    ("H1", "the heartbeat does not read worker.json", WK,
     "\t\t\tif s.changedOutside() {", "\t\t\tif false && s.changedOutside() {",
     WP, "TestAQuietWorkerNoticesTrustServer", U),
    # B-M2: an answer for another key
    ("K1", "a certificate for another key drops the pending key", WK,
     'return ignore("an earlier request")', 'return drop("an earlier request")',
     WP, "TestRenewedCertificateThatDoesNotFitIsNotUsed", U),
    # B-M3, A-N3: spent
    ("S1", "the Worker does not listen to spent", WK,
     'if a.GetRenewalKeySpent() && a.GetSeq() == csrSeq && csrKey != "" {',
     'if a.GetRenewalKeySpent() && a.GetSeq() == csrSeq && csrKey == "-" {',
     WP, "TestASpentKeyIsDropped", U),
    ("S2", "spent in the answer to any message drops the key", WK,
     'if a.GetRenewalKeySpent() && a.GetSeq() == csrSeq && csrKey != "" {',
     'if a.GetRenewalKeySpent() && (a.GetSeq() == csrSeq || true) && csrKey != "" {',
     WP, "TestASpentKeyIsDropped", U),
    ("S3", "spent drops whatever key is pending", WK,
     "\t\tif next.PendingKeyID != id {\n\t\t\treturn nil\n\t\t}",
     "\t\tif next.PendingKeyID == \"\" {\n\t\t\treturn nil\n\t\t}",
     WP, "TestASpentKeyIsDropped|TestASpentWordForAnotherKeyKeepsThePendingKey", U),
    ("S4", "the gateway does not say spent", GW,
     "spent = renewal == enrollment.RenewalSpent", "spent = renewal == \"\"",
     GP, "TestTheAnswerSaysASpentKey", U),
    # B-M8: lost against temporary
    ("D1", "a damaged pending key is a temporary fault", WK,
     "return errors.Is(err, errKeyMissing) || errors.Is(err, errKeyDamaged)",
     "return errors.Is(err, errKeyMissing)",
     WP, "TestALostPendingKey", U),
    ("D2", "any key store error loses the pending key", WK,
     "return errors.Is(err, errKeyMissing) || errors.Is(err, errKeyDamaged)",
     "return err != nil",
     WP, "TestALostPendingKey", U),
    ("D3", "another key under the pending id is used", WK,
     "if err == nil && keyIDOf(&key.PublicKey) != old {",
     "if false && err == nil && keyIDOf(&key.PublicKey) != old {",
     WP, "TestALostPendingKey", U),
    # B-M6: keys that cannot be removed
    ("R1", "an undeletable key is forgotten", WK,
     "\t\tif !slices.Contains(next.StaleKeyIDs, id) {\n\t\t\tnext.StaleKeyIDs = append(next.StaleKeyIDs, id)\n\t\t}",
     "\t\t_ = slices.Contains(next.StaleKeyIDs, id)",
     WP, "TestUndeletableKeysAreKept", U),
    ("R2", "stale keys are not removed again", WK,
     "\t\tfor _, id := range stale {", "\t\tfor _, id := range stale[:0] {",
     WP, "TestUndeletableKeysAreKept", U),
    ("R3", "enroll --replace says nothing of keys left", EN,
     "\tif len(left) == 0 {\n\t\treturn state, nil\n\t}",
     "\tif true {\n\t\treturn state, nil\n\t}",
     WP, "TestUndeletableKeysAreKept", U),
    ("R4", "a damaged field drops every replaced key", ST,
     "\tif json.Unmarshal(record, &fields) != nil {",
     "\tvar whole struct {\n\t\tPending string `json:\"pendingKeyId\"`\n\t\tRetired string `json:\"retiredKeyId\"`\n\t\tStale []string `json:\"staleKeyIds\"`\n\t}\n\tif json.Unmarshal(record, &whole) != nil || json.Unmarshal(record, &fields) != nil {",
     WP, "TestUndeletableKeysAreKept", U),
    # B-M9: only the Hello's answer opens the stream
    ("O1", "any first Ack opens the stream", WK,
     "\t\t\t\t\tif a.GetSeq() != helloSeq {", "\t\t\t\t\tif false {",
     WP, "TestOnlyTheAnswerToTheHelloOpensTheStream", U),
    # B-M7, A-N6: the silence cuts a blocked send
    ("B1", "the silence does not cancel the stream", WK,
     "\t\tstalled.Store(true)\n\t\tcancel()\n", "\t\tstalled.Store(true)\n",
     WP, "TestABlockedSendEndsTheStream", U),
    # B-L5: rotate removes only what it read
    ("G1", "rotate removes whatever is prepared", ID,
     "\t\tcase bytes.Equal(now, content):", "\t\tcase len(now) > 0 || bytes.Equal(now, content):",
     GP, "TestRotationRemovesOnlyWhatItRead", U),
    # registry
    ("E1", "a key certified before is refused, not spent", UP,
     "\tcase err == nil:\n\t\treturn RenewalSpent, nil", "\tcase err == nil:\n\t\treturn RenewalRefused, nil",
     EP, "TestRenewal$|TestRenewalGivenAndNotUsed|TestRenewalRefusals|TestRenewalAcrossARollback", I),
    ("E2", "a key of another tenant is refused, not spent", UP,
     "\t\t// Certified in a tenant this scope does not see.\n\t\treturn RenewalSpent, nil",
     "\t\t// Certified in a tenant this scope does not see.\n\t\treturn RenewalRefused, nil",
     EP, "TestRenewalRefusals", I),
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
    with tempfile.TemporaryDirectory(prefix="p1-001d-mut3-") as tmp:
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
    name = "mutations3-%s%s.txt" % (kind, "-" + "-".join(pick) if pick else "")
    with open(os.path.join(HERE, name), "w", encoding="utf-8") as fo:
        for mid, what, v, detail in results:
            fo.write("## %s %s: %s\n%s\n\n" % (mid, what, v, detail.rstrip()))


if __name__ == "__main__":
    main()
