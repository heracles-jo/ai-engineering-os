<!-- 새 문맥의 Claude reviewer의 보고서를 그대로 옮긴 것이다. 저장소 밖의 경로만 지웠고 link는 글로 바꿨다. -->
# P1-004D independent review, round 3

Commit reviewed: `f17be088b0c95a5e6c402d323681877a8f0a0cac`. I read `94e7260..HEAD`, with the whole task `7d3a2c9..HEAD` as context. Paths below are relative to `<review worktree>`. I changed nothing; `git status --short` is empty.

The commit closes every round-2 finding or records it, but it introduces one medium defect: every change of the doubt state closes the event stream and opens a new one that has no place and shows no "events may be missing" line. The TypeScript and the browser suite were not run (no `node_modules`), so everything about them is from reading, against react-query v5 and React semantics as I know them.

## A. Round-2 findings

- **NEW-1 (a reading cancelled in its first load was not restarted): resolved.** When the doubt ends with a session present, everything but the session is invalidated (`web/app/providers.tsx:110-119`). A failed switch invalidates what it cancelled (`web/components/shell.tsx:83`). Neither has a test; limit 16 says so for both.
- **NEW-2 (session questions cut each other short): resolved for the case reported.** Stream-driven reasons now take an answer already on its way (`web/lib/doubt.ts:53-56`, `web/app/providers.tsx:93`). The 401 and `session_moved` handler still restarts the question (`providers.tsx:50`), once per failed reading.
- **NEW-3 (an attempt that never answers was kept for ever): resolved.** The CONNECTING exemption is gone; an `error` during reconnection counts as a sign of life (`web/lib/events.ts:239-245`, `:283-288`). Unit test "replaces a source whose attempt to connect neither succeeds nor fails". The cost is that replay now needs each attempt to fail within 50 s; decision 5 and limit 2 record that.
- **NEW-4 (unattended tab's first click lands in the new tenant): resolved, remainder recorded.** A tab that is told, or whose stream gives a reason while nobody is there, is put in doubt and its controls disabled until the session answers (`doubt.ts:42-49`, `:58-62`, `shell.tsx:133`). The gap before a stream restart in a browser without the channel is in limit 15 and risk 54.
- **NEW-5 (stray `/v1/tenants` after sign-out): resolved.** `setSession` writes the session first, then removes the rest (`web/components/session.ts:17-19`). The session observers are notified before the mutation's own re-render, so the shell is taken down first. The sign-out test now fails on any 401 (`web/e2e/console.spec.ts:174-185`).
- **NEW-6, by bullet:**
  - No test of the announcement in an unattended tab: defensibly recorded. The rule is unit-tested (`web/lib/doubt.test.ts:33-47`); limit 16 says no browser test exists.
  - Cross-tab check separated only by 5 s: resolved. The second tab's `/v1/session` is held and the doubt banner and disabled controls asserted (`console.spec.ts:461-507`). Only the announcement produces that state for a present tab.
  - Held route could take the previous page's request: resolved (`about:blank` first, `:406`).
  - Held answer against the 30 s limit: moot. The first reading is now aborted at `ready`, and the test bounds itself at 25 s (`:435`).
  - Complaints from the main page only: partly resolved. `newWindow()` covers the second windows (`:46-54`, `:247`, `:457`); the unattended-window test still opens its own context (`:531`).
- **Smaller notes:**
  - English `session_moved` text: resolved (`web/components/error-note.tsx:10`, `web/lib/messages.ts:52`).
  - The 0 ms timer of a pending unobserved mutation: unchanged and harmless. Decision 4 now records that a pending request holds what it was given.
  - Two requests per page load: recorded in limit 7.
- **RECORD line (limit 15 and risk 54 understated the unattended tab): resolved.** The behaviour changed and both texts were rewritten.
- **Wording items:**
  - Replay only when the browser noticed the cut: resolved (decision 5).
  - Drop-and-read only while a person is there: resolved (decision 5).
  - T-42's parenthetical: resolved (removed, points to risk 54).
  - NEW-3 not recorded: moot.
  - Decision 7 omitting `tabs.test.ts`: resolved.

## B. New findings

**R3-1 (medium). Every change of the doubt state closes the event stream and opens a new one, with no place and no "may be missing" line.**
- Where: `web/app/providers.tsx:139`, `web/components/events-provider.tsx:54` and `:122`, `web/lib/live.ts:124` and `:141`.
- What is wrong: `sessionCheck` is memoised on `[doubt, watch]`, so `check` and `wonder` are new functions whenever `doubt` changes. `EventsProvider` lists `wonder` in its effect dependencies, so the effect is cleaned up and run again. The new EventSource cannot send `Last-Event-ID`, and the new receiver starts with `started = false`, so its first `ready` shows no gap line.
- Scenario: one person, one tab, `/overview` open and not touched for two minutes.
  1. The server restarts or the network drops for 20 s.
  2. The browser reconnects with its place; the server answers `ready {resumed:true}` and replays.
  3. Handling that `ready`, the console (nobody present) puts the session in doubt (`doubt.ts:58-62`).
  4. `doubt` changes, the effect re-runs, and the replaying source is closed.
  5. Replayed events not yet dispatched are dropped, anything before the new `ready` is missed, and the list says nothing.
  6. When the person touches the console the doubt ends, and the stream is closed and opened once more.
- Why medium: this is the replay path of AT-023 for anyone not clicking during the outage, and the loss is silent. State stays right, because the new stream's `ready` reads everything again.
- Confidence: the reconnection follows from the code with certainty. How many events are lost depends on timing; the server flushes `ready` separately from the replay (`internal/controlplane/events.go:323-329`). Not run.
- Other effects of the same cause:
  - A present tab that is told reconnects twice, at doubt and at answer.
  - The reconnection skips a refusal backoff in progress.
  - The read queue is replaced while a run of the old one may still be under way.
  - In a told tab the new stream's first `ready` reads everything at once with the new cookie under the old tenant's key.
- No test sees it: both windows of the replay test count as present, and the cross-tab test asserts nothing about the stream.
- Fix direction: make `check` and `wonder` stable (memoise them on `watch` alone, or hold them in a ref).

**R3-2 (low). Readings are not held while the session is in doubt.**
- Where: `events-provider.tsx:108-111`, `providers.tsx:110-119`.
- What is wrong: `told()` drops what is being read, but nothing stops new readings. The 30 s reading, events, and the on-return invalidation all read under the old tenant's key with the new cookie.
- Scenario: a person returns to a tab in doubt. The on-return handler reads `/v1/workers` before the session answers. An empty list of the new tenant is shown as "no Workers" under the old name until the answer remounts the console. A non-empty one is refused, and that restarts the question.
- Related, from reading the scheduling: the doubt-ends effect is likely to run before the session observers re-render, so it reads once under the old key (aborted on remount). For that tick the controls are enabled over the old tenant's name.

**R3-3 (low). `AbortSignal.any` where it does not exist is reported as "server unreachable".**
- Where: `web/lib/api.ts:143-146`.
- What is wrong: the call sits inside the `try`. In a browser without it (to my knowledge Safari before 17.4, Firefox before 124, Chrome before 116) the `TypeError` becomes `ApiError(0, "unreachable")`.
- Scenario: on such a browser the Workers list never loads and says the server cannot be reached. Every other call still works.
- Limit 1 says only Chromium was looked at; the failure text is what misleads.

**R3-4 (low). The disabled console.**
- Where: `shell.tsx:130-133`, `web/app/(console)/workers/page.tsx:80-106`.
- What is wrong: the retry button of the "failed" state stands outside the revoke dialog. A modal dialog makes everything outside it inert, and the dialog's own buttons are disabled by the fieldset.
- Scenario: the revoke dialog is open when the doubt arises and the question fails. Nothing can be clicked; only Esc closes the dialog and frees the retry button.
- Also: the fieldset has no accessible name, and the navigation links stay active (navigation only, but the page then reads as in R3-2).

**R3-5 (low, tests).**
- The tail of the first-ready test is now vacuous (`console.spec.ts:436-439`). The dropped reading's request is aborted, so the "older answer" can no longer arrive.
- The replay test's second window must still count as present when the stream returns. Its clock is moved 60 s and presence lasts 120 s, so less than 60 real seconds may pass from opening it to the reconnection. If it runs over, R3-1 fires and the place check at `:314` fails on an empty `Last-Event-ID`.
- Nothing tests the wiring of the doubt in `providers.tsx` (the cache subscription, the stable identity of what the context hands out). Only the present-and-told path is covered by the browser test.

## C. Records

I checked ADR-021 decisions 4, 5, 6 and 7, limits 2, 7, 15 and 16, both review tables, and THREAT_MODEL T-42, T-43 and risk 54.
- Every test name cited in T-42 and T-43 exists.
- The e2e count is still thirteen.
- The round-2 table matches my report: two mediums resolved, six lows, and the per-row severities attributed to me.
- I could not check the counts it attributes to the other reviewer.

What the records say that the code does not do:
- **Decision 5 and limit 2** list the reconnections that lose the place (after a refusal; after no sign of life) and say such a loss is written into "recent activity". **Decision 6** says events keep being shown while nobody is there. R3-1 is a third reconnection, unrecorded and unmarked, and it happens in exactly the unattended case.
- **Limit 7** says the dropped requests of the doubled page-load readings are cut. Only the Workers reading takes the signal; the tenants reading does not (`shell.tsx:73`).
- **Limit 15 and risk 54** say an unattended tab without the channel stays usable until somebody returns. Once its stream restarts it is put in doubt and locked (`doubt.ts:58-62`), as decision 4 says. This errs on the cautious side.

## Areas checked, nothing found

- **Doubt.**
  - An answer asked before the change cannot clear it: `told()` cancels the question before asking anew, and a cancelled answer is ignored. Every later answer is to the new cookie.
  - `wonder()` with a person present can accept an answer already on its way; that path sets no doubt, and limit 15 records it.
  - No stuck state: every way into "asking" either has a question under way or has deferred to a return that asks, and "failed" has the retry button.
  - No loop, and nothing is asked while nobody is there.
  - The subscription sees `fetch`, `success` (including `setQueryData`) and `error`; a cancellation arrives as a cancelled error or a state reset, and both are ignored.
- **Fieldset.** The select, buttons, inputs and the dialog's buttons are all DOM descendants and disabled. Enter cannot submit: the default button is disabled and the name field is excluded from the form data. A mutation already under way finishes; limit 15 covers that gap.
- **Doubt-ends invalidation.** Nothing is read for a signed-out session (the `getQueryData` guard).
- **Watchdog.** A live source hears keepalives, so it is not replaced. A source with no sign of life is replaced once per 50 s, which is not a hammer. A browser that does not fire `error` per attempt falls back to that, and limit 2 says other browsers were not seen.
- **`refreshing`.** No lost update; the widest scope wins. The trailing run is skipped for someone who left and after `stop()`. A run cannot hang, since cancels settle at once and requests are bounded.
- **Abort signal.** A dropped reading does not surface as an error, because the retryer is rejected before the request fails. Consuming the signal makes react-query abort on last unsubscribe, which is harmless here.
- **`setSession`.** A sign-in as another person removes the previous tenants and Workers before the console mounts. Mutations are dropped by `gcTime: 0` once unobserved.
- **Browser tests.** The 4 × (4 s + 15 s) loop has margin: without `heard()` on error the watchdog fires at 50 s of the 60 moved, and with it the last sign is at most about 38 s old. The 25 s bound and the held session answer both discriminate.

## What I ran and did not run

Ran, all at `f17be08`:
- `GOFLAGS=-buildvcs=false go build ./...`: exit 0.
- `go vet ./internal/webui/ ./internal/controlplane/ ./cmd/controlplane/`: no output.
- `go test -count=1 ./internal/webui/ ./internal/controlplane/`: both `ok`. The commit changes no Go.
- `git rev-parse HEAD`, `git status --short` (clean), `git diff`, `git log`.

Did not run: `tsc`, `eslint`, `vitest`, `next build`, Playwright, `make test-e2e`, `make check`, or anything in a real browser. R3-1 in particular is from reading and should be confirmed in a browser. I did not check the other reviewer's own report or the mutation run the author mentions.

RECORD: inaccurate (decision 5, decision 6 and limit 2 do not cover the placeless, unmarked reconnection that every change of doubt causes; limit 7 says dropped requests are cut, which holds for the Workers reading only; limit 15 and risk 54 call an unattended tab without the channel usable until return, while the code locks it once its stream restarts)
VERDICT: defects found (0 high, 1 medium)
