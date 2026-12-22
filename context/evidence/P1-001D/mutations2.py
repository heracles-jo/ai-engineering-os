"""P1-001D 2차 변형 검사.

한 번에 변형 하나를 저장소의 복사본에 넣고 그 test를 돌린다. 저장소의
파일은 고치지 않는다. 쓰는 법(저장소 뿌리에서):

    python3 context/evidence/P1-001D/mutations2.py unit  [id,id,...]
    AEOS_TEST_DATABASE_URL=... python3 context/evidence/P1-001D/mutations2.py integ [id,...]

integ는 PostgreSQL이 있어야 한다(scripts/test-integration.sh와 같은 image의
일회용 container). 결과는 이 디렉터리의 mutations2-<kind>.txt에 쓴다.
build되지 않는 변형은 BUILD로 따로 세고 검출로 치지 않는다.
"""
import os
import shutil
import subprocess
import sys
import tempfile

HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = subprocess.run(["git", "rev-parse", "--show-toplevel"], cwd=HERE,
                      capture_output=True, text=True, check=True).stdout.strip()

GW, WK, EN, CM, ID = ("internal/gateway/server.go", "internal/worker/client.go",
                      "internal/enrollment/update.go", "cmd/controlplane/main.go",
                      "internal/gateway/identity.go")
MIG = "db/migrations/00012_worker_control_updates.sql"
U = False
I = True

M = [
    # gateway
    ("G1", "activation is skipped", GW,
     "retired, err := updater.Activate(ctx, worker, epoch)", "retired, err := false, error(nil)",
     "./internal/gateway/", "TestNoUpdatesWithoutResume|TestUpdatesFollowTheHello", U),
    ("G2", "an activation error is ignored", GW,
     "\t\tif err != nil {\n\t\t\treturn s.exchangeError(log, epoch, err)\n\t\t}\n\t\tif retired {",
     "\t\t_ = err\n\t\tif retired {",
     "./internal/gateway/", "TestActivationFailureEndsTheStream", U),
    ("G3", "any seq up to the last sent may be acknowledged", GW,
     "i := slices.Index(outstanding, seq)\n\t\t\tif i < 0 {",
     "i := slices.Index(outstanding, seq)\n\t\t\tif seq > sentUpTo || seq <= acked {\n\t\t\t\ti = 0\n\t\t\t\t_ = i\n\t\t\t}\n\t\t\tif i < 0 && seq > sentUpTo {",
     "./internal/gateway/", "TestUpdatesFollowTheHello", U),
    ("G4", "writes have no limit", GW,
     "_ = rc.SetWriteDeadline(time.Now().Add(d))", "_ = rc",
     "./internal/gateway/", "TestAWorkerThatTakesNothingLosesItsStream", U),
    ("G5", "pins are told by a gateway that pins nothing", GW,
     "\t\tif s.pin != \"\" {\n\t\t\tif err := send(", "\t\tif true {\n\t\t\tif err := send(",
     "./internal/gateway/", "TestNoPinsFromAnOperatorCertificate", U),
    ("G6", "pins are told to a Worker that keeps no updates", GW,
     "resume := updates && hello.GetResumeUpdates()", "resume := updates",
     "./internal/gateway/", "TestNoUpdatesWithoutResume", U),
    # worker
    ("W1", "pins of a certificate the Worker trusts but is not shown are taken", WK,
     'if p.GetCurrent() == "" || p.GetCurrent() != s.peerPin {',
     'if p.GetCurrent() == "" || (p.GetCurrent() != s.peerPin && p.GetCurrent() != next.NextServerPin) {',
     "./internal/worker/", "TestPinsFollowTheConnectionOfTheStream", U),
    ("W2", "the replaced key goes before the gateway answers", WK,
     "\tif err := send(&workerv1.WorkerEnvelope{Payload: &workerv1.WorkerEnvelope_Hello{Hello: hello}}); err != nil {",
     "\tif err := s.settle(); err != nil {\n\t\treturn false, err\n\t}\n\tif err := send(&workerv1.WorkerEnvelope{Payload: &workerv1.WorkerEnvelope_Hello{Hello: hello}}); err != nil {",
     "./internal/worker/", "TestReplacedKeyGoesOnlyAfterTheAnswer", U),
    ("W3", "settle ignores a state it cannot record", WK,
     "\t\ts.log.Error(\"could not record the state\", \"errorClass\", telemetry.Class(err))\n\t\treturn stateError(err)",
     "\t\ts.log.Error(\"could not record the state\", \"errorClass\", telemetry.Class(err))\n\t\treturn nil",
     "./internal/worker/", "TestSettleThatCannotBeRecordedEndsTheStream", U),
    ("W4", "a stream writes over what another command wrote", WK,
     "\tif now != s.state {\n\t\treturn errStateChanged\n\t}", "\t_ = now",
     "./internal/worker/", "TestRunningWorkerKeepsWhatAnotherCommandWrote", U),
    ("W5", "a renewal for a key that is gone is not acknowledged", WK,
     "\tif errors.Is(err, errKeyMissing) {\n\t\treturn drop(\"pending key gone\")\n\t}", "",
     "./internal/worker/", "TestRenewedCertificateThatDoesNotFitIsNotUsed/its_key_gone", U),
    ("W6", "a renewal not used keeps its key for the next request", WK,
     "\t\t\tnext.PendingKeyID = \"\"\n\t\t}\n\t\treturn false, nil", "\t\t}\n\t\treturn false, nil",
     "./internal/worker/", "TestRenewedCertificateThatDoesNotFitIsNotUsed", U),
    ("W7", "the Worker refuses a renewal not valid yet by its clock", WK,
     "\tcase !cert.NotAfter.After(s.cert.NotAfter):\n\t\treturn drop(\"ends no later\")",
     "\tcase !cert.NotAfter.After(s.cert.NotAfter):\n\t\treturn drop(\"ends no later\")\n\tcase s.now().Before(cert.NotBefore):\n\t\treturn drop(\"not valid yet\")",
     "./internal/worker/", "TestRenewalWithASkewedClock", U),
    ("W8", "an older update is kept again", WK,
     "if u.GetSeq() <= s.state.ControlSeq {", "if u.GetSeq() == s.state.ControlSeq {",
     "./internal/worker/", "TestKeepIsOnce", U),
    ("W9", "URI names are not compared", WK,
     "\t\tif a.URIs[i].String() != b.URIs[i].String() {", "\t\tif i < 0 {",
     "./internal/worker/", "TestSameIdentity", U),
    ("W10", "a renewal that ends no later is used", WK,
     "\tcase !cert.NotAfter.After(s.cert.NotAfter):\n\t\treturn drop(\"ends no later\")\n", "",
     "./internal/worker/", "TestRenewedCertificateThatDoesNotFitIsNotUsed/shorter", U),
    ("W11", "replace keeps the pending key", "internal/worker/state.go",
     "for _, id := range []string{s.PendingKeyID, s.RetiredKeyID} {",
     "for _, id := range []string{s.RetiredKeyID} {",
     "./internal/worker/", "TestReplaceRemovesTheKeysOfARenewal", U),
    # serve and gateway identity
    ("C1", "serve does not tell the prepared pin", CM,
     "\tif prepared != nil && prepared.Pin() != pin {\n\t\tnext = prepared.Pin()\n\t}", "\t_ = prepared",
     "./cmd/controlplane/", "TestServeGatewayPins", U),
    ("C2", "rotate takes an expired prepared certificate", ID,
     "\t\tif err := next.validAt(now); err != nil {\n\t\t\treturn nil, false, errors.New(\"gateway: the prepared certificate is not valid now; remove \" + NextIdentityFile + \" and prepare another\")\n\t\t}\n\t\tprepared = true",
     "\t\t_ = next\n\t\tprepared = true",
     "./internal/gateway/", "TestPreparedRotation", U),
    # registry
    ("R1", "an individually revoked certificate is not refused", EN,
     "AND w.status = 'active' AND c.revoked_at IS NULL AND c.not_after > now()",
     "AND w.status = 'active' AND c.not_after > now()",
     "./internal/enrollment/", "TestRenewalRefusals", I),
    ("R2", "an expired certificate is not refused", EN,
     "AND w.status = 'active' AND c.revoked_at IS NULL AND c.not_after > now()",
     "AND w.status = 'active' AND c.revoked_at IS NULL",
     "./internal/enrollment/", "TestRenewalRefusals", I),
    ("R3", "the stream's certificate is not compared", EN,
     "AND epoch = $3 AND cert_fingerprint = $4 AND disconnected_at IS NULL",
     "AND epoch = $3 AND $4::bytea IS NOT NULL AND disconnected_at IS NULL",
     "./internal/enrollment/", "TestRenewalRefusals", I),
    ("R4", "a closed stream is not refused", EN,
     "AND epoch = $3 AND cert_fingerprint = $4 AND disconnected_at IS NULL",
     "AND epoch = $3 AND cert_fingerprint = $4",
     "./internal/enrollment/", "TestRenewalRefusals", I),
    ("R5", "an owner who may not enroll is renewed", EN,
     "\tif !h.mayEnroll {\n\t\treturn RenewalRefused, nil\n\t}", "",
     "./internal/enrollment/", "TestRenewalRefusals", I),
    ("R6", "a renewal that ends first is issued", EN,
     "\tif !cert.NotAfter.After(h.notAfter) {\n\t\treturn RenewalRefused, nil\n\t}", "",
     "./internal/enrollment/", "TestRenewalRefusals", I),
    ("R7", "a renewal given and not used is pending for ever", EN,
     "\t\t   AND EXISTS (SELECT 1 FROM worker_control_updates u\n\t\t               WHERE u.tenant_id = $2 AND u.worker_id = $3 AND sha256(u.certificate) = c.fingerprint)\n",
     "\n",
     "./internal/enrollment/", "TestRenewalGivenAndNotUsed", I),
    ("R8", "activation does not revoke the parent", EN,
     "`UPDATE worker_certificates parent SET revoked_at = now()",
     "`UPDATE worker_certificates parent SET revoked_at = parent.revoked_at",
     "./internal/enrollment/", "TestRenewal$", I),
    ("R9", "the audit record does not carry the lineage", EN,
     "\" certificate:\"+fp(cert.Fingerprint[:])+\" renews:\"+fp(p.Fingerprint[:])",
     "\" certificate:\"+fp(cert.Fingerprint[:])",
     "./internal/enrollment/", "TestRenewal$", I),
    ("R10", "a cursor ahead is accepted", EN,
     "\t\tif x.Acked > uint64(h.seq) {\n\t\t\treturn ErrCursor\n\t\t}", "",
     "./internal/enrollment/", "TestRenewal$|TestUpdatesReplayAfterTheAck", I),
    ("R11", "no page limit", EN,
     "seq > $3 ORDER BY seq LIMIT $4`", "seq > $3 AND $4::int > 0 ORDER BY seq`",
     "./internal/enrollment/", "TestUpdatesReplayAfterTheAck", I),
    ("R12", "an earlier renewal is not replaced", EN,
     "\t\t`UPDATE worker_certificates SET revoked_at = now()\n\t\t WHERE tenant_id = $1 AND worker_id = $2 AND renewed_from = $3 AND revoked_at IS NULL",
     "\t\t`UPDATE worker_certificates SET revoked_at = now()\n\t\t WHERE false AND tenant_id = $1 AND worker_id = $2 AND renewed_from = $3 AND revoked_at IS NULL",
     "./internal/enrollment/", "TestRenewalRefusals", I),
    ("R13", "a stream of a replaced epoch activates", EN,
     "AND epoch = $3 AND cert_fingerprint = $4 AND disconnected_at IS NULL",
     "AND $3::bigint > 0 AND cert_fingerprint = $4 AND disconnected_at IS NULL",
     "./internal/enrollment/", "TestOldAndRenewedOpenTogether|TestUpdatesReplayAfterTheAck", I),
    # migration
    ("D1", "renewed_from may name another Worker's certificate", MIG,
     "    FOREIGN KEY (tenant_id, worker_id, renewed_from) REFERENCES worker_certificates (tenant_id, worker_id, fingerprint);",
     "    FOREIGN KEY (renewed_from) REFERENCES worker_certificates (fingerprint);",
     "./internal/enrollment/", "TestDatabaseGuardsControlUpdates", I),
    ("D2", "RLS lets any certificate reach updates", MIG,
     "CREATE POLICY worker_control_updates_worker ON worker_control_updates\n  USING (",
     "CREATE POLICY worker_control_updates_worker ON worker_control_updates\n  USING (true OR ",
     "./internal/enrollment/", "TestDatabaseGuardsControlUpdates", I),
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


def main():
    kind = sys.argv[1] if len(sys.argv) > 1 else "unit"
    pick = sys.argv[2].split(",") if len(sys.argv) > 2 else None
    want = I if kind == "integ" else U
    results = []
    with tempfile.TemporaryDirectory(prefix="p1-001d-mut-") as tmp:
        copy_tree(tmp)
        for mid, what, f, old, new, pkg, run, integ in M:
            if integ != want or (pick and mid not in pick):
                continue
            path = os.path.join(tmp, f)
            orig = open(path).read()
            if orig.count(old) != 1:
                results.append((mid, what, "PATTERN %d" % orig.count(old), ""))
                print(mid, "PATTERN", orig.count(old), flush=True)
                continue
            open(path, "w").write(orig.replace(old, new))
            try:
                build = ["mise", "exec", "--", "go", "vet"] + (["-tags", "integration"] if integ else []) + [pkg]
                b = subprocess.run(build, cwd=tmp, capture_output=True, text=True, timeout=600)
                if b.returncode != 0:
                    results.append((mid, what, "BUILD", (b.stdout + b.stderr)[-600:]))
                    print(mid, "BUILD", flush=True)
                    continue
                cmd = ["mise", "exec", "--", "go", "test", "-count=1", "-run", run]
                if integ:
                    cmd += ["-tags", "integration", "-p", "1"]
                cmd.append(pkg)
                p = subprocess.run(cmd, cwd=tmp, capture_output=True, text=True, timeout=1200)
                out = p.stdout + p.stderr
                verdict = "KILLED" if p.returncode != 0 else "SURVIVED"
                lines = [l for l in out.splitlines()
                         if "_test.go:" in l or l.startswith(("--- FAIL", "ok", "FAIL", "panic"))][:6]
                results.append((mid, what, verdict, "\n".join(lines)))
                print(mid, verdict, flush=True)
            finally:
                open(path, "w").write(orig)
    name = "mutations2-%s%s.txt" % (kind, "-" + "-".join(pick) if pick else "")
    with open(os.path.join(HERE, name), "w") as fo:
        for mid, what, v, detail in results:
            fo.write("## %s %s: %s\n%s\n\n" % (mid, what, v, detail.rstrip()))


if __name__ == "__main__":
    main()
