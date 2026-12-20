<!-- 새 문맥의 Claude reviewer의 보고서를 그대로 옮긴 것이다. 저장소 밖의 경로만 지웠고 link는 글로 바꿨다. commit 이름은 main 위로 옮기기 전의 것이다(README의 표). -->
# Independent review — P1-004A (POL-023 / AT-023), `ac5f9d1..HEAD` on `agent/P1-004A-1`

I found no high or medium defects; there are ten low findings. The integration tests were not run (no database), so everything about the database is from reading the SQL and the tests, not from execution.

**Commands run (read-only):**
- `go build ./...` and `go vet ./...`: clean.
- `go test ./internal/events/... ./internal/controlplane/ ./api/ -count=1`: all three packages `ok`.
- `gofmt -l` on the changed Go files: nothing listed.
- The working tree was unchanged afterwards.

## Findings

### 1. LOW — A member can read the count and timing of events addressed to others
- **Where:** `internal/controlplane/events.go:196`, `:245-247`, `:270`; the `sequence` field of the envelope.
- **What:** The `ready` and `keepalive` ids are the tenant's head, and delivered events carry tenant-wide sequence numbers. Every member therefore sees how many events exist, including `user` and `user_and_managers` events they cannot read.
- **Scenario:** In a two-member tenant, a non-manager reconnects repeatedly; each `ready` returns the head at once. The head moves when the owner publishes to their personal scope or their Worker connects, so the member learns when the owner was active. No content or addressee leaks.
- **Docs:** ADR-019 decision 6 notes the gaps in the numbers, but open risks 43–45 do not list this as an inference channel.

### 2. LOW — Half-open connections can use up a user's 8 slots, and 429 is terminal for a browser EventSource
- **Where:** `internal/controlplane/events.go:36`, `:43-44`, `:139-143`, `:178-186`.
- **What:** The 10-second write deadline only fires when the socket buffer is full. A client that vanishes without FIN/RST (sleep, network change) keeps accepting the ~80-byte keepalives into the kernel buffer, so the slot is held until TCP gives up.
- **Scenario:** Three tabs open and three network changes in a short span leave nine dead streams against a limit of eight. The next connect gets 429. Native EventSource does not retry on a non-200 response and ignores `Retry-After`, so live updates stop in that tab until reload.
- **Uncertain:** How long TCP takes to give up is OS-dependent (minutes on Linux by my reckoning); I did not measure it.
- **Docs:** The contract says "the client connects again", which a native EventSource does not do after 429 or 5xx. P1-004D has to handle this.

### 3. LOW — The 256-stream cap is process-wide across tenants
- **Where:** `internal/controlplane/events.go:43`, `:66-78`.
- **Scenario:** 32 signed-in users of one tenant with 8 tabs each hold all 256 slots. Every user of every other tenant then gets 429. This affects availability of live updates only, not data.

### 4. LOW — The Go and database size limits on `data` are not the same measure
- **Where:** `internal/events/events.go:52-54`, `:130` against `db/migrations/00010_events.sql:36`.
- **What:** Go measures compact JSON; the database measures `data::text`, which for jsonb adds a space after every `:` and `,`. The integration test's own expectation `{"n": 3}` shows this.
- **Scenario:** An event whose compact form is 2,040 bytes with ten keys passes `Emit` and fails the CHECK with 23514. That aborts the state-changing transaction it belongs to.
- **Reach:** No current emitter is near the limit. The comment "The database has the same bound" is inaccurate.

### 5. LOW — "Events are written last" does not hold on the idempotent paths
- **Where:** `internal/events/events.go:112-114` and ADR-019 decision 2 (line 29), against `internal/tenant/service.go:398` and `internal/enrollment/enrollment.go:443`.
- **What:** In `publish` and `Revoke`, the `INSERT INTO idempotency_keys` runs after the emit, with the stream row lock held. `Revoke` also does a `load()` read after the emit.
- **Assessment:** I could not construct a deadlock. The idempotency advisory lock serialises same-key writers before the emit, the foreign-key locks are KEY SHARE, and nothing takes `FOR UPDATE` on `users` or `tenants`. This is a document/code mismatch; the rule should state the exception or the insert should move.

### 6. LOW — The cursor carries no stream generation
- **Where:** `internal/controlplane/events.go:93-95`, `:158-171`; `docs/runbooks/RECOVERY.md:107`.
- **What:** After `goose down` then `up`, or a database restore, numbering restarts at 1. A stale cursor gets `resync unknown` only while the new head is still below it.
- **Scenario:** A browser that was offline through the maintenance holds `T:500`. It reconnects once the new head is 500 or more and resumes silently with `resumed: true`, with no resync. The runbook says such a browser receives `resync`. Rare.

### 7. LOW — Shutdown can hit its own 10-second limit
- **Where:** `cmd/controlplane/main.go:505`, `:546`.
- **What:** `hub.Close` only wakes a stream that is waiting in `select`. A stream blocked in `send` (up to 10 seconds) or in `Read`/`Check` on a stalled database (no timeout besides the request context) is not woken.
- **Scenario:** One such stream at SIGTERM makes `Shutdown` return `context deadline exceeded`, and `serve` reports an error.
- **Untested:** The wiring of `RegisterOnShutdown` and `Listen` in `main.go` has no test; only `Hub.Close` itself is tested.

### 8. LOW — Two documented claims have no test
- **Slow reader:** "A reader that does not take what it is sent is cut off after 10 seconds" (ADR-019 decision 8, T-41) is not exercised. `TestAStreamOutlivesTheLimitsOfTheServer` proves the per-write deadline replaces the server's, not that a stalled reader is dropped.
- **Owner policy on writes:** In `TestTheDatabaseGuardsEvents`, the "with the setting, to remove/change/move" cases get 42501 from missing grants. They would pass even if the owner policies were `TO PUBLIC`. The `TO CURRENT_USER` restriction is really tested only by the SELECT case ("a stranger with the setting sees 0 rows"). There is no case for an application-role INSERT into another tenant with `app.events_assign` on.

### 9. LOW — Records are incomplete in this range
- **Where:** `docs/adr/ADR-019.md:7`; `docs/TRACEABILITY.csv:24`.
- **What:** The ADR links to `context/evidence/P1-004A/README.md`, which does not exist. The traceability row for AT-023 still says `NOT_RUN` while the ADR says PARTIAL. `context/PROJECT_STATUS.md` and `HANDOFF.md` are untouched, though AGENTS.md requires them to be updated with the task.

### 10. LOW — One Worker certificate can flush a tenant's replay window
- **Where:** `internal/enrollment/session.go:82`, `:124-127`; `internal/configrepo/worker.go:431-454`.
- **What:** `OpenSession`/`CloseSession` are not rate-limited in the gateway code I read, and each one writes an event.
- **Scenario:** A Worker reconnecting in a loop, or alternating applied/failed reports, writes an event each time. Each event wakes every stream of the tenant for a database read, and 1,000 of them evict everything else from the window. Browsers reconnecting after that get `resync`. The effect stays inside the tenant, by a member's own Worker.
- **Related:** The `reason` field is Worker-chosen text within `^[a-z][a-z0-9_.]{0,63}$` and now reaches managers through events as well as the audit log (already noted as risk 31).

## Checked, nothing found

- **Tenant isolation**
  - `Store.Read` and `Position` always run in the session's scope, and RLS (`events_select`, `event_streams_select`) requires tenant plus membership.
  - `user` events are withheld by RLS and again by the query; `user_and_managers` is filtered by the same `authz.WorkerManage` rule as the Worker list.
  - The tenant in `Last-Event-ID` never selects what is read. Another tenant's cursor always gets `resync scope`, whatever the number, so it is no oracle.
  - The Hub carries only a wake-up, keyed by the session's tenant.
  - A removed member reads nothing at once (RLS), and the stream closes at the next `Check`.
- **Writes**
  - The application role has column-limited INSERT only, with no UPDATE, DELETE or TRUNCATE and no write on `event_streams`.
  - The certificate branch of `events_insert` is bound to a non-revoked certificate, its own Worker, connected/disconnected only, `user_and_managers`, and the Worker's owner.
  - Its subquery is readable in the gateway context under the policies of migration 00004.
  - Setting `app.events_assign` as the application role gains nothing; the policies belong to the owner role only.
- **Ordering and loss**
  - The stream row lock is held to commit, so sequence order is commit order with no gap, including first-event races and savepoint rollbacks.
  - The head and the rows come from one statement, so the cursor's jump to the head is sound.
  - Subscription happens before the first read, and NOTIFY arrives only after commit.
  - Floor and retention arithmetic is consistent, including `cursor == floor`; falling behind mid-stream is handled.
  - No emitting transaction uses an isolation level above READ COMMITTED.
- **Sessions**
  - The route and each keepalive use `identity.Check`, which runs the same query as `Authenticate` minus the `last_seen_at` update.
  - Idle expiry, absolute expiry, logout, tenant switch and membership removal all end the stream within one keepalive.
- **Deadlocks**
  - Every emit site was traced: `Enroll`, `Revoke`, `OpenSession`, `touchSession`, `publish`, `ReportWorker`.
  - Nothing takes a conflicting lock after the stream lock, and all advisory locks are taken before it.
- **Migration**
  - Forced RLS with the owner policies, the trigger's fixed `search_path` with schema-qualified relations, and the reset of the setting on every path including error rollback.
  - The down migration's drop order.
  - Foreign-key checks under forced RLS, which rely on PostgreSQL's own exemption as earlier migrations already do.
- **Event content**
  - Ids, counts, `scopeKind`, a rule code and the trace id only.
  - The envelope is one line, so nothing can be injected into the SSE framing.
  - `/v1/events` is not reachable on the gateway listener.

## Could not check

- All `integration`-tagged tests (`internal/events`, `controlplane`, `enrollment`, `configrepo`, `identity`): read but not run.
- PostgreSQL 18 behaviour I relied on from reading and knowledge of the engine: `ON CONFLICT DO UPDATE` under RLS inside the definer trigger, the foreign-key exemption from forced RLS, and policy role resolution.
- A real browser EventSource (ADR limit 11), and behaviour behind a reverse proxy or over HTTP/2.
- More than one Control Plane instance.
- TCP dead-peer timing for finding 2.
- Behaviour under load: NOTIFY commit serialisation and pool contention with many streams.

VERDICT: PASS (no high or medium defects)
