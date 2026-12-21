<!-- 새 문맥의 Claude reviewer의 보고서를 그대로 옮긴 것이다. 저장소 밖의 경로만 지웠고 link는 글로 바꿨다. commit 이름은 main 위로 옮기기 전의 것이다(README의 표). -->
**Fifth-round review of P1-004A, commit `2027ca0` (`c2221ee..2027ca0`) — independent, read-only**

No high or medium defect in this commit. It does introduce one low regression: a stream can go without `keepalive` frames while the tenant has a flow of events that are not for the caller.

## Conditions and checks

The worktree was clean at `2027ca0` when I started and when I finished. I changed nothing in the repository. I judged a `git archive` export at `<scratch>/p1004a-head-2027ca0`. Mutations and one probe test were made only in scratchpad copies (`…/scratchpad/mut-2027ca0`, `…/scratchpad/mut-c2221ee`).

| Check (on the export of `2027ca0`) | Result |
|---|---|
| `go build ./...`, `go vet ./...`, `go vet -tags integration ./...` | clean |
| `go test ./internal/events/... ./internal/controlplane/ ./api/ -count=1` | all `ok` |
| `go test -race ./internal/events/ ./internal/controlplane/ -count=3` | `ok`, no race |
| `gofmt -l cmd internal api` | nothing listed |
| The six timing tests, race binary, 30 copies at once × 5 runs on 10 CPUs | 30 of 30 copies passed |
| The four tightest timing tests, 120 copies at once × 3 runs | 120 of 120 copies passed |

I also checked the author's mutation claims in a scratchpad copy. Each mutation fails its test:

| Mutation | Failing test |
|---|---|
| Middleware taken off the route | `TestAStreamThatOpensQuicklyLooksAtItsSessionOnce` |
| No look before the first frame | `TestAStreamThatWasSlowToOpenIsNotOpenedOnAnOldLook` |
| Next look counted from the end of a look | `TestLooksAreAKeepaliveApartFromWhenTheyBegan` |
| First idle look counted from when the stream starts | `TestAnIdleStreamLooksAgainAKeepaliveAfterTheLookThatLetItIn` |
| `checked` taken inside the handler | `TestTheFirstEventsAreNotSentOnTheLookThatLetTheStreamIn` (the slow-look case) |

## A. Fourth-round findings

- **B-1 (first frame not gated on the age of the opening look): resolved.** A request that took a keepalive or more to open gets a fresh look before any header or frame (`internal/controlplane/events.go:255-268`). An ended session is answered 401, a failed look goes through `h.fail`. Test at `events_test.go:1001`.
- **B-2 (`endedQuietly` did not pass through the hidden-stream read): resolved by reading, not run.** A second stream on the server with a one-hour keepalive is woken by `pg_notify` after the removal and must stay quiet for 500 ms (`events_integration_test.go:507-526`). That does pass through the read of a row the caller cannot see. `endedQuietly` now fails on a read error (`:82`, `:223`); the error is set before the channel is closed.
- **B-3 (test passed without the middleware; untied 10 s literal): resolved and recorded.** The wiring is now tested (`events_test.go:1069`). The literal is recorded in `docs/adr/ADR-019.md:171`, which is acceptable.
- **D-1 ("every write" too wide by one frame): resolved.** The code now gates the first frame; ADR decision 7 (`:100`) and `api/CONTRACTS.md:146` say so.
- **D-2 (the ADR's claim about the integration test): resolved** (`ADR-019.md:163`, and the new test).
- **C-4 (evidence README, traceability, status): still deferred**, as agreed last round, on the same two conditions.

## B. New defects in `c2221ee..2027ca0`

No high or medium.

**B-1. Low — `events.go:217`, `:346-354`, `:398-406`: a look made after a read replaces the idle look and writes no `keepalive`.**

- **What is wrong.** `due` is reset by every good look, and the `keepalive` frame is written only when `due.C` is received in the `select`. If the stream is in a read, or has a wake pending, when the look falls due, the look is made after the read and the timer is reset. With an empty batch nothing is written for that interval.
- **Scenario.** A member's stream in a tenant with a steady flow of events for other people (manager-only Worker events, other members' own events) and a store that is not instant. Each interval in which a read is in progress at the due moment loses its `keepalive`; if reads run back to back, none is sent at all.
- **Reproduced.** A scratch probe: keepalive 100 ms, reads 30 ms, a hidden event every 35 ms, for 3 s.

  | Commit | Keepalives in 30 intervals | Longest silence | Session looks |
  |---|---|---|---|
  | `2027ca0` (timer) | 0 | 3.0 s | 28–29 |
  | `c2221ee` (ticker) | 26–28 | about 0.2 s | 38–41 |

- **Effect.**
  - The session is still looked at on time, so nothing is exposed.
  - Nothing is lost. The client's place does not move past the hidden events; a later reconnect replays nothing, or gets a `resync` once 1000 events have passed.
  - A proxy with an idle timeout may cut the connection, and the browser reconnects.
- **Why low.** No exposure, loss, session overrun or hang. It is a regression against the contract's keepalive cadence (D-1 below). With the defaults it needs a read in progress at the due instant; total silence needs near-continuous reads.
- **Possible fix.** Write the keepalive when a look after a read left nothing to send, or keep a separate deadline for the frame.

**B-2. Low — two timing tests can fail under load in principle.**
- `events_test.go:1042` allows 400 ms of slack. It would also fail if a stall of more than 200 ms before the first frame triggered the look before the first frame.
- `events_test.go:1050-1067` needs five looks begun within 1.9 s, with 300 ms of cumulative slack.
- I could not make either fail in 510 runs under heavy oversubscription with `-race`.

Checked, nothing found:

- **The look before the first frame.**
  - It does not refuse a good session: only an ended or replaced session gets 401.
  - A look that times out answers through `h.fail`, as a failed position read already did.
  - It leaks no slot and no subscription: both are released by deferred calls, and the test asserts no reader is left.
  - It cannot write a 401 after stream headers, because it runs before the first header is set.
  - It is not followed by a second look: the first read finds `checked` fresh.
- **The timer.**
  - It is armed at creation and re-armed by every good look, so it cannot fail to fire.
  - The module is on Go 1.27.5, where `Reset` leaves no stale value. Under pre-1.23 timer semantics the worst case would be one extra look.
  - It cannot spin with the defaults: a look takes at most 5 s and the next is due 15 s after it began.
  - The longest a stream stays open without a look is one keepalive plus one write (10 s) plus one read (5 s). That is what decision 7 documents.
  - The other reviewer's scenario (look at 0, revoked at 1, first frame at 14) now ends at the look due at 15.
- **The rest.** The overall bound in `TestABusyStreamEndsWithItsSession` (`:892`) and the hook in `auth_test.go`.

## C. Whole change `ac5f9d1..2027ca0`

No high or medium finding of mine from any round is open. My only medium (round three) was closed in `c2221ee`.

One correction to my own record. In round four I passed `c2221ee` without reporting that the first idle look came a full keepalive after the first frame, not after the opening look. By my reading of that commit the other reviewer's scenario was real: a stream with an ended session could stay open to about 29 s, with no events sent on it. Under your discipline that was a medium I missed. It is fixed here, and the mutation test confirms the fix is covered.

Open lows: B-1 and B-2 above, round-two B3 (recorded), no Go test for the shutdown cut (recorded in T-41), C-4 (deferred), and the accepted limits 1–19.

## D. Documents against code at `2027ca0`

1. **Keepalive cadence.** `api/openapi/openapi.yaml:1393` ("comes every 15 seconds while there is nothing else to send"), `api/CONTRACTS.md:140` and the ADR table (`ADR-019.md:77`) are not true when a look after a read replaces the idle look (B-1). Low.
2. **Round-four record.** `ADR-019.md:166` says I rated "the same place" low. I reported only the ungated first frame; I did not report the late first idle look. The record should say so.
3. **Nit.** ADR decision 8 (`:108`) lists what happens before the first message without the new look, which has the 5-second limit.
4. **Evidence link.** `ADR-019.md:7` and `:153` still cite a file that does not exist (C-4, deferred).

The rest agrees with the code: decision 7 on the first message, the idle look and the tenant switch; T-41; the restore sentence in the contract and the OpenAPI description; the notification fallback in decision 6 and the runbook.

## Could not be checked

- No integration test was run (no database). The new section of `TestEventsOverHTTP` is judged from reading and compiling, and it would pass without testing anything if the notification took longer than 500 ms to arrive.
- The author's shutdown smoke with the real binary.
- Whether B-1 shows at production rates. The probe used a 100 ms keepalive; the mechanism does not depend on the scale, but I did not measure it at 15 s.

VERDICT: PASS (no high or medium defects)
