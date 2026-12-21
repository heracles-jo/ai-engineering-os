<!-- 새 문맥의 Claude reviewer의 보고서를 그대로 옮긴 것이다. 저장소 밖의 경로만 지웠고 link는 글로 바꿨다. commit 이름은 main 위로 옮기기 전의 것이다(README의 표). -->
**Third-round review of P1-004A, commit `4c06c91` (`b49fc84..4c06c91`) — independent, read-only**

One medium defect at `4c06c91`: the first batches of a stream are sent on the session look that admitted the request, which can be older than the documented 15 seconds. I reproduced it.

## Condition of the worktree

The worktree was clean when I started (`git status --short` empty) but did not stay that way. At about 21:20 local time four files changed, none by me (+56/−4, uncommitted):

- `internal/controlplane/auth.go`
- `internal/controlplane/events.go`
- `internal/controlplane/events_test.go`
- `internal/controlplane/router.go`

The change adds a `sessionLookTime` middleware and a test, `TestTheFirstEventsAreNotSentOnTheLookThatLetTheStreamIn`. It targets finding B-1 below. It is not part of the commit I was asked to review and this report does not approve it.

Because of this, everything below is from `git show`/`git diff` of the commits and from an export of `4c06c91` made with `git archive` into `<scratch>/p1004a-head-4c06c91`. I changed nothing in the repository. A hook refused one command that contained `rm -rf` of a scratchpad path; I reran it without the deletion and nothing was deleted.

Checks run on the export of `4c06c91`:

| Check | Result |
|---|---|
| `go build ./...` | clean |
| `go vet ./...` | clean |
| `go vet -tags integration ./...` | clean (integration tests compile) |
| `go test ./internal/events/... ./internal/controlplane/ ./api/ -count=1` | all `ok` |
| `go test -race ./internal/events/ ./internal/controlplane/ -count=2` | `ok`, no race |
| `gofmt -l cmd internal api` | nothing listed |

## A. Second-round findings

- **B1 (removed member got a spurious `resync`): resolved.**
  - The epoch now comes from `event_epoch`, so a hidden stream row reads as head 0 of the same epoch (`internal/events/events.go:242-248`, `:297-299`).
  - The renewal test is now `pos.Epoch != at.epoch || at.seq < pos.Floor` (`internal/controlplane/events.go:311`), so the cursor stays where it was.
  - `TestAStreamThatIsHiddenIsNotARunThatEnded` (`events_test.go:842`) covers the handler against the fake store.
  - Against the real store, `TestEventsOverHTTP` cannot tell: `feed.ended` (`events_integration_test.go:195-208`) drains any message, including a `resync`, before the close.
  - The store half rests on `TestWhoIsToldOfAnEvent` (`internal/events/events_integration_test.go:357-371`: a non-member reads head 0 without error). I read it but could not run it.
- **B2 (`Unavailable` instead of `Unauthenticated` in one revoke/open interleaving): recorded as a limit** (`docs/adr/ADR-019.md:57`, limit 2 at `:133`). Defensible at low: the session is not opened, the Worker's next attempt gets `Unauthenticated`, and the cost is one Error log line.
- **B3 (the INSERT-with-setting test passes whatever role the owner policy names): not addressed**, as the author says (`internal/events/events_integration_test.go:591-600`). The new `event_epoch` test has the same shape: the application's `UPDATE` is refused by the missing grant, so the test does not exercise `event_epoch_assign … TO CURRENT_USER` (`:678-689`). Still low; the grants are right by reading.
- **B4 (reconnect herd when the database is slow): recorded as a limit** (ADR limit 19 at `:150`, threat model risk 49 at `:138`), marked not measured. Defensible at low: at most 256 streams, each reconnect costs one session look and one read.
- **B5 (events after `worker.revoked`): recorded as a limit.** Limit 2 (`:133`) now also names `config.applied` after a revocation. Defensible at low: commit order is the true order.
- **C1 (the "2.5 minutes" figure): resolved.** ADR limit 14 (`:145`) and T-41 (`THREAT_MODEL.md:75`) now name the retransmission limit ("about 15 minutes on Linux defaults, not measured"). No "2.5" remains in the five documents.
- **C2 (`Emit` comment against the ADR rule): resolved.** `internal/events/events.go:116-119` now agrees with `ADR-019.md:30` and with the emit sites I read in earlier rounds.
- **C3 ("revoked while opening → `Unauthenticated`" true for one interleaving only): resolved.** `ADR-019.md:57` now describes both interleavings.
- **C4 (test columns; missing evidence README): half resolved.**
  - Every test named in T-16 and T-41 exists at `4c06c91`; I checked all 24 names.
  - Not resolved: `ADR-019.md:7` and `:153` still link `context/evidence/P1-004A/README.md`, which does not exist, and `:153` says the per-finding record is there.
  - `docs/TRACEABILITY.csv:24` is still `NOT_RUN`, and `context/PROJECT_STATUS.md:54` still says there is no code yet. This is my first-round finding 9, which the author deferred.

## B. New defects in `b49fc84..4c06c91`

**B-1. Medium — `internal/controlplane/events.go:275`: the first batches are sent on the look that let the request in, counted as younger than it is.**

- **What is wrong.** `checked := time.Now()` is taken after the middleware's session look, the `Position` read (up to 5 s) and the `ready` write. The M1 fix compares against `checked` (`:301`), so for the first interval "the last good look" is treated as newer than it is, by the time the open took. The middleware look has no time limit of its own (`internal/controlplane/auth.go:177` uses `r.Context()`).
- **Scenario.**
  1. An admin's browser reconnects with `Last-Event-ID` at T0; the middleware look passes.
  2. Just after that the admin is demoted, or the session ends.
  3. The database is slow: the look and `Position` together take d seconds.
  4. Manager-audience events are then written until T0 + d + 15 s with no new look. The same holds for an idle stream woken between T0 + 15 s and T0 + d + 15 s.
- **What it contradicts.** ADR decision 7 (`:100`), limit 5 (`:136`), `api/CONTRACTS.md:146`, T-41 and risk 43 all say no write starts more than 15 s after the last good look *began*.
- **Reproduced.** I added the uncommitted `TestTheFirstEventsAreNotSentOnTheLookThatLetTheStreamIn` to a scratchpad copy of `4c06c91`. It fails 3 of 3: event 1, a manager-only `worker.connected`, is sent to a caller who was a member when it was read.
- **Magnitude.** The excess is d: milliseconds with a healthy database, seconds with a slow one. What is carried is ids and counts of the caller's own tenant. I call it medium because it is a concrete case of a session outliving its documented bound, of the same class as M1 and inside the M1 fix. On impact alone it sits at the low edge of medium.
- **The uncommitted change.** With all four uncommitted files applied to the scratchpad copy, `go test ./internal/controlplane/` passes. I have not reviewed that change beyond this.

**B-2. Low — `cmd/controlplane/main.go:549-554`: `http.Server.Close` does not end a request whose body has not been read.**

- **What is wrong.** `Close` only closes the connections. net/http cancels the request context from its background read, which does not start until the body has been read. A POST or PUT with a body that is still in the session look therefore keeps its database query, and `pool.Close` waits as before.
- **Checked.** I read the Go 1.27.5 `server.go` and ran a 30-line probe at `<scratch>/closeprobe`: after `Close`, the GET's context is cancelled and the POST's is not. I did not run this against the real binary.
- **Scenario.** At shutdown the database does not answer, and a `POST /v1/…` with a JSON body is in `requireSession`. After 10 s `Shutdown` fails and `Close` runs. The process does not exit until the database answers or it is killed.
- **Why low.** `GET /v1/events`, the case M2 named, has no body and is cut. The remaining case is behaviour that predates this change, on other routes, which this commit neither adds nor worsens. If you count a hang that the commit says it removed for every request, this meets your "server hangs" wording and would be a second medium. The document side is C-1.

**B-3. Low — test gaps, no behaviour defect found.**

- Nothing asserts that the application role cannot `INSERT` or `DELETE` on `event_epoch`. A delete would end every stream with `errNoEpoch`. By reading, the grant is `SELECT` only (`db/migrations/00010_events.sql:160`) and no migration sets default privileges.
- The cut after a timed-out `Shutdown` has no Go test. T-41 says so. The smoke evidence it refers to is not in the repository.

## C. Documents against code at `4c06c91`

1. **Shutdown claim too wide.** ADR decision 8 (`:108`, "applied to any request"), evidence item 6 (`:167`, "applies to every request") and the comment at `main.go:549-553` ("like any other") hold only for requests with no unread body (B-2). T-41's narrower sentence about a stream being opened is correct.
2. **15-second bound.** ADR decision 7 (`:100`), limit 5 (`:136`, "about 25 seconds"), `CONTRACTS.md:146`, T-41 and risk 43 (`THREAT_MODEL.md:75`, `:132`) are not true for the first look of a stream (B-1).
3. **"Five kinds" of message.** `api/CONTRACTS.md:140` and `api/openapi/openapi.yaml:1393` say five and list four: the event, `ready`, `resync`, `keepalive`. The code sends those four (`events.go:250`, `:252`, `:316`, `:358`). This has been there since `5250f94`; I missed it in earlier rounds. Low.
4. **Evidence link.** `ADR-019.md:7` and `:153` cite a file that does not exist (see C4 above).
5. **Nit.** `ADR-019.md:154` still says "the stream id of decision 6" in the summary of the first fix round; decision 6 now speaks of the epoch.

The cursor format `<tenant>:<epoch>:<seq>`, the refusal of `<tenant>::0`, the `resync` reasons, the 15-second notice of a renewal on an open stream and the `goose down` text agree with the code. The runbook statement (`RECOVERY.md:110-113`) is the one `eventstest.RenewEpoch` runs.

## Checked, nothing found

- **Tenant isolation of `event_epoch`.**
  - It holds one row with a random uuid, the same for every tenant; it says nothing of any tenant beyond the fact that a renewal happened.
  - RLS is enabled and forced (`00010_events.sql:100-101`).
  - The application role has `SELECT` only. The owner can change the row only under `app.events_assign`.
  - A second row is impossible (primary key plus `CHECK (single)`).
  - `TestRolesAndTablesAreHardened` covers enabled, forced, ownership and the table count for it (`internal/tenant/tenant_integration_test.go:191`), not grants or policies.
  - The joins in `Read` and `Position` leave the row filters of `event_streams` and `events` in place.
- **Ordering and loss.**
  - `parseCursor` rejects an empty or zero epoch; `follows` is a plain comparison.
  - The post-read `continue` rereads from the same cursor and nothing of the discarded batch was sent, so there is no skip and no repeat.
  - It cannot loop without end: it continues only when the role flipped. With the defaults (15 s keepalive, 5 s per look) the next iteration does not check again.
  - A mid-stream renewal sends one `resync gap` at the new head and goes on. A failed send ends the stream.
  - `out` is reset before every append.
- **Session handling apart from B-1.** The tick path and the busy path are right. `TestABusyStreamEndsWithItsSession` and `TestWhatWasReadForARoleThatWasLostIsNotSent` would fail on the round-two code.
- **Liveness.** A missing epoch row ends streams and answers 500 at open; only the owner can cause it. The `writing`/`ended`/`AfterFunc` code is unchanged.
- **Migration.** The epoch row is inserted before RLS is enabled. The trigger is unchanged. Down drops in a valid order, and down-then-up gives a new epoch.
- **Other reviewer's lows.** The revocation test releases its transaction through `t.Cleanup`, and the timeout test checks the limit itself.

## Could not be checked

- No integration test was run (no database). `TestTheRunOfNumbersHasAName`, `TestWithoutANameNoPlaceIsTold`, the renewal section of `TestEventsOverHTTP`, the hardening test and all RLS behaviour are judged from reading and from compiling.
- The M2 smoke with the real binary, and B-2 against the real binary.
- The 15-minute TCP figure (the documents say it was not measured either).

VERDICT: defects found (0 high, 1 medium)
