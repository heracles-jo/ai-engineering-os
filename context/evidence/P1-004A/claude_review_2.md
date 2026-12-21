<!-- 새 문맥의 Claude reviewer의 보고서를 그대로 옮긴 것이다. 저장소 밖의 경로만 지웠고 link는 글로 바꿨다. commit 이름은 main 위로 옮기기 전의 것이다(README의 표). -->
# Second-round review — P1-004A, commit `b49fc84` (`5250f94..HEAD`)

No high or medium defects in the new commit; I found five new low items and four document mismatches. The integration tests were read but not run (no database), so the revoke/open fix, the first-report lock and the stream id in the database are judged from the SQL and the tests.

**Commands run (read-only):**
- `go build ./...`, `go vet ./...` and `go vet -tags integration ./internal/...` (this compiles the integration tests): clean.
- `go test ./internal/events/... ./internal/controlplane/ ./api/ -count=1`: all `ok`.
- `go test -race ./internal/events/ ./internal/controlplane/ -count=2`: `ok`, no race reported.
- `gofmt -l` on the changed Go files: nothing listed. The working tree was unchanged afterwards.

## A. First-round findings

| # | Finding | Status | Where |
|---|---|---|---|
| 1 | Count and timing of others' events visible | Recorded as a limit | `ADR-019.md:142`, `THREAT_MODEL.md:135` |
| 2 | Half-open connections hold slots; 429 is terminal | Recorded as a limit, but the stated timing is doubtful (see C1) | `ADR-019.md:143`, `THREAT_MODEL.md:75`, `CONTRACTS.md:147`, openapi description |
| 3 | 256 cap shared across tenants | Recorded as a limit | `ADR-019.md:144`, `THREAT_MODEL.md:75` |
| 4 | Go and database size limits differ | Resolved | `00010_events.sql:44` (4096), `events/events.go:52-55` |
| 5 | "Events are written last" | Partly resolved | `ADR-019.md:29` is reworded and accurate; the comment at `events/events.go:112-114` still says "after the other writes" |
| 6 | Cursor without a stream generation | Resolved | `controlplane/events.go:95-143`, `:190-204`, `:307-318`; `00010_events.sql:21`; `RECOVERY.md:108-114`; residual recorded at `ADR-019.md:147` |
| 7 | Shutdown could hit its own limit | Resolved in the handler | `controlplane/events.go:177-178`, `:213-245`, `:265-271`, `:364-383`; `events/hub.go` `Done`. `main.go` wiring is still untested |
| 8 | Two claims without a test | Partly resolved | Slow reader: `TestAReaderThatDoesNotReadIsCutOff` is effective. Owner policy on INSERT: a test was added but does not discriminate (see B3) |
| 9 | Evidence, traceability, status documents | Not resolved (deferred by the author) | `ADR-019.md:7` and `:150` link to a missing file; `TRACEABILITY.csv:24` |
| 10 | One Worker can flush the window; `reason` in events | Recorded as a limit; `reason` removed; certificate branch narrowed | `ADR-019.md:145`, `THREAT_MODEL.md:136`, `configrepo/worker.go:455-457`, `00010_events.sql:130`, `:136` |

On finding 4, one residual: the comment "what passes here passes there" is not strictly true for floats with large exponents. Go writes `1e+308` in 6 bytes and jsonb prints it as 309 digits. No emitter sends floats, so this is theoretical.

## B. Defects the new code introduces

### B1. LOW — A removed member gets a spurious `resync`, and a full replay if re-added
- **Where:** `internal/controlplane/events.go:307-318`.
- **What:** `renewed` treats "the stream row is not visible" the same as "the stream was made anew". For a non-member, `Store.Read` returns the zero `Position` because RLS hides `event_streams`.
- **Scenario:** A member is removed. Within the next keepalive a tenant event wakes the stream before the session check runs. The stream sends `event: resync`, id `<tenant>::0`, reason `gap`, and sets its cursor to zero-stream, 0. If the member is re-added before the next check, the next read replays every kept event from 1 (when the floor is 0).
- **Impact:** Duplicates after a resync and a misleading reason. Nothing is skipped and nothing of another audience is sent.

### B2. LOW — One interleaving of revoke and open returns Unavailable, not Unauthenticated
- **Where:** `internal/enrollment/session.go:84-86`; `internal/gateway/server.go:303-311`.
- **What:** The re-check at `session.go:93-102` handles a revocation that commits while the emit waits on the stream lock. A revocation that commits after the `worker_sessions` insert but before the emit statement starts is refused by the insert policy instead.
- **Scenario:** That 42501 comes back as a generic error. The gateway logs `open session` at Error level and answers `Unavailable`. The outcome is correct (no session, no event), but the Worker is told to retry and the log shows an error for a benign race.

### B3. LOW — The new INSERT-with-setting test passes whatever the policy's role is
- **Where:** `internal/events/events_integration_test.go:589-598`; `db/migrations/00010_events.sql:82`.
- **What:** The trigger sets `app.events_assign` to `off` before it returns, and the row's WITH CHECK runs after the trigger. So the insert is refused even if `events_assign` were `TO PUBLIC`.
- **Impact:** The property holds, by two mechanisms, but this test does not show the `TO CURRENT_USER` restriction. The SELECT case ("a stranger with the setting sees 0 rows") remains the only test that does.

### B4. LOW (uncertain) — The 5-second store limit ends every stream when the database is slow
- **Where:** `internal/controlplane/events.go:42`, `:299-305`, `:373-377`.
- **Scenario:** The pool is saturated for more than 5 seconds. Each stream's read times out, the stream ends with a warning, and the browser reconnects after 3 seconds at the cost of a session check, a position read and an event read. With up to 256 streams that adds load exactly when the database is slow. I did not measure this.

### B5. LOW — `worker.disconnected` and config events can still follow `worker.revoked`
- **Where:** `internal/enrollment/session.go:128-150` (`touchSession`); `internal/configrepo/worker.go`.
- **What:** The same snapshot race that was fixed for `OpenSession` exists for `CloseSession` and `ReportWorker`. `ADR-019.md` limit 2 now records the disconnected case as accepted. The `config.applied` case is not mentioned.

## C. Documents that say something the code does not do

### C1. LOW (uncertain) — The 2.5-minute figure for vanished connections
- **Where:** `ADR-019.md:143`, `THREAT_MODEL.md:75`.
- **What:** The figure is the TCP keep-alive schedule for an idle connection. This stream writes a keepalive frame every 15 seconds, so a dead peer has unacknowledged data outstanding. On Linux, keep-alive probes are not sent in that state and the retransmission limit decides instead (about 15 minutes by default, as I understand it).
- **Impact:** A slot may be held several times longer than documented, which makes limit 14 easier to hit. I could not measure this here; it should be measured on the deployment OS or the figure removed.

### C2. LOW — `Emit`'s comment contradicts the reworded rule
- **Where:** `internal/events/events.go:112-114` against `ADR-019.md:29`.
- **What:** The comment says to call `Emit` after the other writes. The idempotency insert, `Revoke`'s read and now `OpenSession`'s re-check all follow it.

### C3. LOW — "Revoked while opening gives `ErrCertificateRejected` / `Unauthenticated`"
- **Where:** `ADR-019.md:56`, `THREAT_MODEL.md` T-16.
- **What:** True for one interleaving only; see B2.

### C4. LOW — New tests are not in the threat model's test columns
- **Where:** `THREAT_MODEL.md` rows T-16 and T-41.
- **What:** The control text now claims the busy-stream check, the 5-second limit, shutdown while waiting, the stream id and the revoke/open order. The tests that show them are not listed: `TestABusyStreamEndsWithItsSession`, `TestAReaderThatDoesNotReadIsCutOff`, `TestClosingTheHubEndsAStreamThatWaitsOnTheStore`, `…OnItsReader`, `TestAStreamLimitsItsLooksAtTheStore`, `TestAStreamHasAnID`, `TestASessionIsNotOpenedAcrossARevocation`.
- **Also:** `ADR-019.md:150` cites the evidence README, which does not exist yet (finding 9).

## Checked, nothing found

- **Cursor**
  - Parsing accepts only the exact spelling the server writes; signs, leading zeros, uppercase, a zero uuid, and two-part ids are all refused.
  - `follows` never resumes across a different stream id; `<tenant>::0` can only replay from the start or give `gap`, never skip.
  - The start-of-stream order is `unknown`, then `scope`, then stream/head, then floor. The mid-stream renewal and the zero-stream-to-first-event transition are correct.
  - Event ids always carry the stream id of the read that produced them.
- **Handler concurrency**
  - `ended` and `inWrite` are only touched under `writing`.
  - The immediate write deadline is set only while `send` is still running, so nothing uses the response after the handler returns.
  - A later `send` cannot override the immediate deadline.
  - `stop()` runs before the deferred `cancel()`, and the watcher goroutine exits on `ctx.Done`.
  - Every blocking point has a bound: 5 seconds for the store and the session, the write deadline, and the select.
- **Session check**
  - It runs at most one keepalive apart on both the idle and the busy path; the role is refreshed on both.
- **Locks**
  - The new advisory lock is taken before the state row and before the emit; no other transaction takes it, so there is no cycle with the membership, idempotency or scope locks.
  - The certificate re-check is a plain read with the stream lock held.
  - The reasoning for the revoke/open order holds under READ COMMITTED for both orders of taking the stream lock.
- **Migration**
  - The `id` default, the trigger (which leaves `id` alone), the grants, the wider CHECK, and the narrowed certificate branch against what `OpenSession` and `CloseSession` actually write (no trace id in the gateway path).
  - The runbook statement.
  - The migration was edited in place: a database that ran `5250f94` needs it taken down and up.
- **Tests**
  - The busy-stream, slow-reader, hub-close-while-writing, hub-close-while-reading, stream-renewal and cursor tests would each fail without the behaviour they name.
  - `TestTwoFirstReportsAreToldInOrder` and `TestASessionIsNotOpenedAcrossARevocation` would fail on the old code, by reading.

## Could not check

- All integration tests, including the three named in the request.
- PostgreSQL behaviour relied on: statement snapshots for the race fix, jsonb equality in the policy, the foreign-key error order in limit 17.
- TCP timings (C1), `main.go` shutdown wiring, a real browser EventSource, and more than one Control Plane instance.

VERDICT: PASS (no high or medium defects)
