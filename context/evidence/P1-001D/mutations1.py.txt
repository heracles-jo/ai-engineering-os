import subprocess, sys, os
ROOT='/Users/heracles/project/ai-engineering-os/.claude/worktrees/P1-001D-2'
M=[
 ("G1 gateway accepts any ack seq", "internal/gateway/server.go",
  "if seq <= acked || seq > sent {", "if false {", "./internal/gateway/", "TestUpdatesFollowTheHello", False),
 ("G2 gateway resends updates already sent on the stream", "internal/gateway/server.go",
  "if u.Seq <= sent {\n\t\t\t\tcontinue\n\t\t\t}", "if false {\n\t\t\t\tcontinue\n\t\t\t}", "./internal/gateway/", "TestUpdatesFollowTheHello", False),
 ("G3 gateway sends updates without resume_updates", "internal/gateway/server.go",
  "resume = resume && hello.GetResumeUpdates()", "resume = resume", "./internal/gateway/", "TestNoUpdatesWithoutResume", False),
 ("G4 ErrCursor not mapped to OutOfRange", "internal/gateway/server.go",
  "return status.Error(codes.OutOfRange,", "return status.Error(codes.Unavailable,", "./internal/gateway/", "TestExchangeErrors", False),
 ("W1 Worker takes a renewed cert for another key", "internal/worker/client.go",
  "case !ok || !public.Equal(&key.PublicKey):", "case !ok || public == nil || key == nil:", "./internal/worker/", "TestRenewedCertificateThatDoesNotFitIsNotUsed", False),
 ("W2 Worker takes a renewed cert naming another Worker", "internal/worker/client.go",
  "case !sameIdentity(cert, s.cert):", "case false:", "./internal/worker/", "TestRenewedCertificateThatDoesNotFitIsNotUsed", False),
 ("W3 Worker takes a shorter renewed cert", "internal/worker/client.go",
  " || !cert.NotAfter.After(s.cert.NotAfter):", ":", "./internal/worker/", "TestRenewedCertificateThatDoesNotFitIsNotUsed", False),
 ("W4 Worker trusts pins of a certificate it is not connected to", "internal/worker/client.go",
  'if p.GetCurrent() == "" || p.GetCurrent() != s.peerPin() {', 'if p.GetCurrent() == "" {', "./internal/worker/", "TestPins", False),
 ("W5 system-roots Worker takes pins", "internal/worker/client.go",
  'func (s *session) pins(next *State, p *workerv1.GatewayPins) {\n\tif next.ServerPin == "" {', 'func (s *session) pins(next *State, p *workerv1.GatewayPins) {\n\tif false {', "./internal/worker/", "TestPins", False),
 ("W6 Worker TLS does not accept the next pin", "internal/worker/state.go",
  'if got != pin && (next == "" || got != next) {', 'if got != pin {', "./internal/worker/", "TestWorkerFollowsAnAnnouncedRotation", False),
 ("W7 Worker asks before the window", "internal/worker/client.go",
  "if workerproto.RenewalDue(s.cert.NotBefore, s.cert.NotAfter, s.now()) {", "if true {", "./internal/worker/", "TestRenewalWaitsForTheWindow", False),
 ("W8 Worker makes a new key at every request", "internal/worker/client.go",
  'if id := s.state.PendingKeyID; id != "" {', 'if id := s.state.PendingKeyID; false && id != "" {', "./internal/worker/", "TestRenewalWaitsForTheWindow", False),
 ("W9 Worker does not reset on OutOfRange", "internal/worker/client.go",
  "\t\t\tif err := w.resetUpdates(); err != nil {\n\t\t\t\treturn err\n\t\t\t}\n", "", "./internal/worker/", "TestOutOfRangeStartsFromZero", False),
 ("W10 Worker keeps an update it kept before", "internal/worker/client.go",
  "if u.GetSeq() <= s.state.ControlSeq {", "if false {", "./internal/worker/", "TestKeepIsOnce", False),
 ("W11 Worker does not remove the retired key", "internal/worker/client.go",
  "if err := store.Delete(retired); err != nil {", "if err := func() error { _ = store; return nil }(); err != nil {", "./internal/worker/", "TestRenewedCertificateIsTakenUp", False),
 ("W12 trust-server keeps the announced pin", "internal/worker/state.go",
  'state.ServerPin, state.NextServerPin = pin, ""', 'state.ServerPin = pin', "./internal/worker/", "TestStateOfUpdates", False),
 ("P1 RenewalDue always true", "internal/workerproto/workerproto.go",
  "return !now.Before(notAfter.Add(-notAfter.Sub(notBefore) / 3))", "return true", "./internal/workerproto/", "TestRenewalDue", False),
 ("R1 registry does not remove acknowledged updates", "internal/enrollment/update.go",
  "`DELETE FROM worker_control_updates WHERE tenant_id = $1 AND worker_id = $2 AND seq <= $3`", "`DELETE FROM worker_control_updates WHERE tenant_id = $1 AND worker_id = $2 AND seq <= $3 AND false`", "./internal/enrollment/", "TestRenewal$|TestUpdatesReplayAfterTheAck", True),
 ("R2 registry renews outside the window", "internal/enrollment/update.go",
  "if !workerproto.RenewalDue(notBefore, notAfter, now) {", "if !workerproto.RenewalDue(notBefore, notAfter, now) && false {", "./internal/enrollment/", "TestRenewal$", True),
 ("R3 first use does not retire the renewed certificate", "internal/enrollment/update.go",
  "if x.Opened {", "if false && x.Opened {", "./internal/enrollment/", "TestRenewal$", True),
 ("R4 a cursor ahead is accepted", "internal/enrollment/update.go",
  "if x.Acked > uint64(seq) {", "if false {", "./internal/enrollment/", "TestRenewal$|TestUpdatesReplayAfterTheAck", True),
 ("R5 a revoked Worker is not refused", "internal/enrollment/update.go",
  "AND w.status = 'active' AND c.revoked_at IS NULL AND c.not_after > now()", "AND c.not_after > now()", "./internal/enrollment/", "TestRenewalRefusals", True),
 ("R6 a lost renewal is not replaced", "internal/enrollment/update.go",
  "WHERE tenant_id = $1 AND worker_id = $2 AND renewed_from = $3 AND revoked_at IS NULL\n\t\t RETURNING fingerprint", "WHERE $3::bytea IS NULL AND tenant_id = $1 AND worker_id = $2\n\t\t RETURNING fingerprint", "./internal/enrollment/", "TestRenewalRefusals", True),
 ("R7 no backlog bound", "internal/enrollment/update.go",
  "if pending >= MaxPendingUpdates {", "if false {", "./internal/enrollment/", "TestRenewalRefusals", True),
 ("R8 older pins are not superseded", "internal/enrollment/update.go",
  "`DELETE FROM worker_control_updates WHERE tenant_id = $1 AND worker_id = $2 AND gateway_pin IS NOT NULL`", "`DELETE FROM worker_control_updates WHERE tenant_id = $1 AND worker_id = $2 AND false`", "./internal/enrollment/", "TestUpdatesReplayAfterTheAck", True),
 ("R9 the key in use counts as a pending renewal", "internal/enrollment/update.go",
  "AND renewed_from IS NOT DISTINCT FROM $4", "AND ($4::bytea IS NOT NULL)", "./internal/enrollment/", "TestRenewal$", True),
 ("R10 the stale epoch is not fenced", "internal/enrollment/update.go",
  "WHERE tenant_id = $1 AND worker_id = $2 AND epoch = $3 AND cert_fingerprint = $4 AND disconnected_at IS NULL", "WHERE tenant_id = $1 AND worker_id = $2 AND $3::bigint > 0 AND cert_fingerprint = $4", "./internal/enrollment/", "TestUpdatesReplayAfterTheAck", True),
 ("D1 RLS lets any certificate reach updates", "db/migrations/00012_worker_control_updates.sql",
  "CREATE POLICY worker_control_updates_worker ON worker_control_updates\n  USING (", "CREATE POLICY worker_control_updates_worker ON worker_control_updates\n  USING (true OR ", "./internal/enrollment/", "TestDatabaseGuardsControlUpdates", True),
 ("D2 updates of both kinds allowed", "db/migrations/00012_worker_control_updates.sql",
  " AND (gateway_pin IS NULL) <> (certificate IS NULL)", "", "./internal/enrollment/", "TestDatabaseGuardsControlUpdates", True),
]
only = sys.argv[1] if len(sys.argv) > 1 else ""
pick = sys.argv[2].split(",") if len(sys.argv) > 2 else None
results = []
for mid, f, old, new, pkg, run, integ in M:
    if only == "unit" and integ:
        continue
    if only == "integ" and not integ:
        continue
    if pick and mid.split()[0] not in pick:
        continue
    path = os.path.join(ROOT, f)
    orig = open(path).read()
    if orig.count(old) != 1:
        results.append((mid, "PATTERN %d" % orig.count(old), ""))
        print(mid, "PATTERN", orig.count(old), flush=True)
        continue
    open(path, 'w').write(orig.replace(old, new))
    try:
        cmd = ["mise", "exec", "--", "go", "test", "-count=1", "-run", run]
        if integ:
            cmd += ["-tags", "integration", "-p", "1"]
        cmd.append(pkg)
        p = subprocess.run(cmd, cwd=ROOT, capture_output=True, text=True, timeout=1200)
        out = p.stdout + p.stderr
        verdict = "KILLED" if p.returncode != 0 else "SURVIVED"
        lines = [l for l in out.splitlines() if ("_test.go:" in l or l.startswith("--- FAIL") or l.startswith("ok") or l.startswith("FAIL"))][:6]
        results.append((mid, verdict, "\n".join(lines)))
        print(mid, verdict, flush=True)
    finally:
        open(path, 'w').write(orig)
with open(os.path.join(os.path.dirname(os.path.abspath(__file__)), "results-%s%s.txt" % (only or "all", "-" + "-".join(pick) if pick else "")), "w") as fo:
    for mid, v, detail in results:
        fo.write("## %s: %s\n%s\n\n" % (mid, v, detail))
