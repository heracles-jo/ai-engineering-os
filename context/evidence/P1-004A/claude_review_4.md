<!-- 새 문맥의 Claude reviewer의 보고서를 그대로 옮긴 것이다. 저장소 밖의 경로만 지웠고 link는 글로 바꿨다. commit 이름은 main 위로 옮기기 전의 것이다(README의 표). -->
**Fourth-round review of P1-004A, commit `c2221ee` (`4c06c91..c2221ee`) — independent, read-only**

No high or medium defect in this commit, and my one medium from round three (B-1) is closed. What remains is three lows and the deferred C-4.

## Conditions and checks

The worktree was clean at `c2221ee` when I started and when I finished. I changed nothing in the repository. I read the commit objects and ran the checks on a `git archive` export at `<scratch>/p1004a-head-c2221ee`.

| Check (on the export of `c2221ee`) | Result |
|---|---|
| `go build ./...` | clean |
| `go vet ./...` | clean |
| `go vet -tags integration ./...` | clean (integration tests compile) |
| `go test ./internal/events/... ./internal/controlplane/ ./api/ -count=1` | all `ok` |
| `go test -race ./internal/events/ ./internal/controlplane/ -count=3` | `ok`, no race |
| The four changed or new stream tests, `-race -count=30` | `ok` |
| `gofmt -l cmd internal api` | nothing listed |

I also ran the unit tests of `./cmd/controlplane/` in the export (`ok`). That package is outside the set you named.

## A. Third-round findings

- **B-1 (medium; first batches sent on the opening look, counted as younger than it is): resolved.**
  - `sessionLookTime` records the time before the session check (`internal/controlplane/events.go:143`, wired ahead of `requireSessionBy` at `internal/controlplane/router.go:124`).
  - The handler starts `checked` from that value (`events.go:287`); `sessionRequired` derives its context from the request's, so the value survives.
  - `TestTheFirstEventsAreNotSentOnTheLookThatLetTheStreamIn` (`events_test.go:945`) failed 3 of 3 on `4c06c91` last round and passes here, 30 of 30 under `-race`.
- **B-2 (low; `Close` does not end a request with an unread body): resolved by reading.**
  - Every browser-API request now derives from one context (`cmd/controlplane/main.go:500-505`), cancelled before `Close` when `Shutdown` times out (`:563`).
  - A small net/http probe in the scratchpad showed the GET and the POST with an unread body both cancelled after the cut. Without the base context, last round, the POST was not.
  - I could not run the author's smoke with the real binary and a locked sessions table.
- **B-3 (low; test gaps): partly resolved.**
  - The application role's `DELETE` and `INSERT` on `event_epoch` are now asserted refused, with the setting on and off (`internal/events/events_integration_test.go:689-703`). Read and compiled, not run.
  - The cut after a timed-out `Shutdown` still has no Go test; T-41 says so.
- **`feed.ended` note: partly resolved.** `endedQuietly` exists and is used (`internal/controlplane/events_integration_test.go:212`, `:505`), but it does not exercise the path where the defect lived (see B-2 in section B below).
- **Round-two B3 (owner policy role untested): not addressed, now recorded** (`docs/adr/ADR-019.md:163`). Acceptable at low; the grants and policies are right by reading.
- **C-1 (shutdown claim too wide): resolved.** ADR decision 8 (`:108`), T-41 (`THREAT_MODEL.md:75`) and the comment at `main.go:555-562` now describe the context cancellation, and the code does it.
- **C-2 (15-second bound): resolved for events.** ADR decision 7 (`:100`) and T-41 now count from the start of the opening look, as the code does. One residue for the `ready` frame is D-1 below.
- **C-3 ("five kinds"): resolved** (`api/CONTRACTS.md:140`, `api/openapi/openapi.yaml:1393` say four).
- **C-5 (nit): resolved** (`ADR-019.md:154`).
- **C-4 (evidence README, traceability, status): deferred.**
  - Still open at this commit: `ADR-019.md:7` and `:153` link `context/evidence/P1-004A/README.md`, which does not exist; `docs/TRACEABILITY.csv:24` is `NOT_RUN`.
  - Deferring is acceptable at low: the record of the review rounds cannot precede them.
  - Two conditions. It must land before the pull request is opened. And my verdicts cover named commits only: the commit that adds the record, and any integration-test results it reports, have not been seen by me. I ran no integration test in any round.

## B. New defects in `4c06c91..c2221ee`

No high or medium.

**B-1. Low — `internal/controlplane/events.go:249-258`: the `ready` (or first `resync`) frame is not gated on the age of the opening look.**
- The frame is written right after `Position`. Only what is read afterwards waits for a fresh look (`:313`).
- Scenario: the opening look waits 12 s on a busy pool (it has no limit, as decision 8 now says), `Position` takes 4 s, and `ready` goes out 16 s after the look began.
- The frame carries the tenant's head number and no event. The stream then looks at the session before sending anything else, and ends if the session is over.
- I rate it low because no event is exposed and the stream does not live on. The head number is what limit 1 already accepts members can see. The document side is D-1.

**B-2. Low — `internal/controlplane/events_integration_test.go:499-505`: `endedQuietly` would also pass on the code that had the round-two defect.**
- Removing a member emits no event, so nothing wakes the stream.
- Its next step is the tick, which looks at the session first and ends the stream before any read of the hidden row.
- The spurious `resync` needed a read between the removal and the next look, for example an event in the tenant right after the removal. That path is still covered only by the unit test against the fake store, plus `TestWhoIsToldOfAnEvent` for the store half.

**B-3. Low — nits in the new tests.**
- `TestTheFirstEventsAreNotSentOnTheLookThatLetTheStreamIn` also passes if the middleware is not wired, because the zero time forces a look. It proves the safe outcome, not the wiring; the wiring is right by reading.
- `events_test.go:1079` compares the look limit against a literal `10*time.Second`, which is not tied to the literal in `main.go`.

Checked, nothing found:

- **Middleware and zero-time default.**
  - A stream cannot be refused by it; it only adds a value to the context.
  - It cannot loop: after a good look `checked` is fresh, and `continue` fires only when the role flipped.
  - It does not look far more often than once per keepalive: at most one read-driven look per interval plus one per tick. With the zero default there is one extra look at the start.
- **Base-context cancellation.**
  - It is set on the browser-API server only. The gateway server, its gRPC streams, `gw.Drain`, the hub's listener and the pool have their own contexts.
  - It cannot fire before the 10 s are over. `Shutdown` returns non-nil early only for a listener-close error, and only once every connection is idle.
  - The deferred cut runs before `pool.Close` on every return path.
  - A request cut mid-transaction rolls back; a client could already cancel the same way by disconnecting.
- **The rest of the commit.** The bounded `TestABusyStreamEndsWithItsSession`, the migration comment (comment only) and the ADR table.

## C. Whole change `ac5f9d1..c2221ee`

No high or medium finding of mine from any round is open. I raised no high in any round, and my only medium (round three, B-1) is resolved. Open lows:

- B-1 to B-3 above.
- Round-two B3 (recorded).
- No Go test for the shutdown cut (recorded in T-41).
- C-4 (deferred).
- The limits accepted in rounds one and two (ADR limits 1–19).

## D. Documents against code at `c2221ee`

1. **"Every write" is too wide by one frame.** ADR decision 7 (`:100`, "a write starts only within 15 seconds of the start of a good look"), limit 5 (`:136`) and `api/CONTRACTS.md:146` do not hold for the `ready` or first `resync` frame when opening took longer than 15 s (B-1). Low. Either say "a write that carries events" or gate that frame.
2. **Claim about the new integration test.** `ADR-019.md:162` says a test shows against the real database that a removed member's stream closes without `resync`. It does show that, but not on the path where the defect was (B-2). Low.
3. **Evidence link.** `ADR-019.md:7` and `:153` cite a file that does not exist yet (C-4, deferred).

Everything else I compared agrees: decision 8, T-41, the runbook sentence on renewing while the server runs (`RECOVERY.md:115`), the tenant-switch sentence, the four message kinds, and the ADR's account of my third round.

## Could not be checked

- No integration test was run (no database). The new `event_epoch` assertions and the `endedQuietly` use are judged from reading and compiling.
- The author's smoke run of the shutdown with the real binary.
- Whether the PostgreSQL driver releases a connection promptly once its context is cancelled. This is the step between my probe and the smoke claim; I did not test it.

VERDICT: PASS (no high or medium defects)
