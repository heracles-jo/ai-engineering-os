<!-- 새 문맥의 Claude reviewer의 보고서를 그대로 옮긴 것이다. 저장소 밖의 경로만 지웠고 link는 글로 바꿨다. -->
# P1-004D independent review, round 4

Commit reviewed: `3369dd7f2b092972fa481249c727a8a0a642bd9c`. I read `f17be08..HEAD`, with the whole task `7d3a2c9..HEAD` as context. Paths below are relative to `<review worktree>`. I changed nothing; `git status --short` is empty.

The commit removes the medium defect of round 3 (the stream being reopened on every change of doubt) and I found no new high or medium defect. Two record statements are stronger than the code. The TypeScript and the browser suite were not run (no `node_modules`), so everything about them is from reading, against react-query v5 and React 19 semantics as I know them.

## A. Round-3 findings

- **R3-1 (stream reopened on every change of doubt): resolved.** The state and its keeper are now two contexts (`web/app/providers.tsx:27-38`, `:143-144`). The stream effect depends on `[client, presence, tenantId, watch]`, all of which are created once (`web/components/events-provider.tsx:54`, `:146`). The tenant test has a second tab told when nothing changed and asserts no new `/v1/events` request (`web/e2e/console.spec.ts:494-520`). Its other effects go with the cause:
  - A present tab that is told no longer reconnects: resolved.
  - A refusal backoff is no longer skipped: resolved.
  - The read queue now lives as long as the stream: resolved.
  - No new stream, so no first `ready` reading everything with the new cookie; event readings are held by `watch.sure()`: resolved.
- **R3-2 (readings not held during doubt): partly resolved.**
  - The queue paths are held: events and the 30 s reading (`events-provider.tsx:105`) and the on-return reading (`:133`).
  - The end-of-doubt reading goes through the presence rule and the queue, and only if the cached session is still of this tenant (`:61-69`, `:112`).
  - Still not held: react-query's own reading when a hidden tab is shown again, and a mutation's own invalidation (R4-1).
  - The ordering item is resolved: the end of doubt is scheduled with the observers' update (`providers.tsx:112-116`), and the tenant check covers a split render.
- **R3-3 (`AbortSignal.any` missing reported as unreachable): resolved.** `either` combines by hand where it is absent and is computed outside the `try` (`web/lib/api.ts:123-133`, `:147`). Unit-tested with the function removed.
- **R3-4 (the disabled console): resolved.** `inert` stops links (`web/components/shell.tsx:134`; asserted at `console.spec.ts:565`), an open revoke dialog is closed (`web/app/(console)/workers/page.tsx:297`), and the fieldset has a name. Limit 16 says the dialog case and the retry button have no browser test.
- **R3-5, by bullet:**
  - Vacuous tail of the first-ready test: resolved. It now asserts the dropped request was cut (`console.spec.ts:444`).
  - Replay test's second window had to be present: resolved. An absent window now goes into doubt without touching its stream.
  - No test of the doubt wiring: mostly resolved. The no-change announcement and the unattended-window test cover it; an unattended tab that is told is recorded in limit 16 as untested.
- **Section C and RECORD line:**
  - The unrecorded, unmarked reconnection: moot. It no longer happens, and decision 4 now says the stream stays.
  - Limit 7, dropped requests cut for Workers only: resolved in code. The tenants reading takes the signal (`shell.tsx:74`, `api.ts:228`).
  - Limit 15 and risk 54, unattended tab called usable: resolved. Both were rewritten.

## B. New findings (all low)

**R4-1 (low, behaviour and record). Showing a hidden tab reads while its session is in doubt.**
- Where: `web/components/workers.ts:11`, `shell.tsx:74` (default `refetchOnWindowFocus`); the gate exists only at `events-provider.tsx:105` and `:133`.
- What is wrong: react-query refetches stale queries on `visibilitychange`. That path does not pass `watch.sure()`.
- Scenario: tab B is in the background on tenant X. Tab A switches to tenant Y. B is told and waits in doubt. The person clicks tab B: the session question goes out, and at the same moment `/v1/workers` and `/v1/tenants` are read with Y's cookie under X's key. An empty list of Y shows "no Workers" under X's name until the answer remounts the console; a non-empty one shows the "session moved" error.
- Bound: display only. The console is inert and the answer normally comes one round trip later.
- Same class: a revoke already sent invalidates the list when it succeeds (`workers/page.tsx:65`).
- This is the usual way a doubt is met, and no browser test covers it; the unattended-window test returns by a click in a visible window.

**R4-2 (low, behaviour and record). An answer from before the announcement can end the doubt just after it.**
- Where: `providers.tsx:112-116`, `web/lib/doubt.ts:81-83`.
- What is wrong: `answered()` is now deferred to the notify flush (a zero-delay timer). `told()` is not deferred. A success dispatched just before the announcement is applied just after it.
- Scenario: a session question asked before the change succeeds; before the flush timer runs, the BroadcastChannel message arrives. `told()` sets "asking" and asks anew; the timer then runs `answered()` and the doubt ends. The console is usable under the old name until the new answer arrives.
- Bound: needs a session answer landing within one timer tick of the announcement, which nothing correlates.
- Fix direction: have `told()` advance a counter, read it in the subscriber synchronously, and apply the deferred call only if it is unchanged.

**R4-3 (low). What an inert console leaves on screen.**
- Where: `shell.tsx:134`, `workers/page.tsx:256-257`.
- A shown enrollment code cannot be cleared or copied while the doubt lasts. In the "failed" state that is until a retry succeeds or the page is reloaded.
- Sign-out is also unavailable for as long.
- A person typing when the doubt arrives loses focus. The text stays if the tenant is unchanged, but focus is not restored.

**R4-4 (low). A revoke already sent when the doubt arrives fails silently.**
- Where: `workers/page.tsx:63-69`, `:297`.
- The dialog is closed and its stored target cleared (the `close` event calls `onClose`, which is correct). The mutation's error then has nowhere to show.
- Scenario: the person confirms a revoke, another tab switches tenant, the server answers 404. Nothing says so; the list read after the doubt shows the Worker still active.

**R4-5 (low, tests).**
- The "told when nothing changed" message is posted from a new channel in the first tab (`console.spec.ts:494`). That tab's own listener hears it too, so it also goes through a doubt. No assertion depends on it; the comment names the other tab only.
- `expect(lists).toEqual([])` (`:506`) holds trivially if the Worker's event reaches the tab later than the 1.5 s wait.
- The disabled and link checks use role locators inside an inert subtree (`:561-567`, `:633`). They rely on Playwright still finding such elements by role. The author reports them passing; I could not run them.

## C. Records

I checked ADR-021 decisions 4, 5, 6 and 7, limits 2, 7, 15 and 16, the three review tables, and THREAT_MODEL T-42, T-43 and risk 54.
- Every test name cited in T-42 and T-43 exists.
- The e2e count is still thirteen.
- The round-3 table matches my report (medium 1, low 4, and the per-row attributions) and matches the code. What it attributes to the other reviewer I could not check.

What the records say that the code does not do:
- **Decision 4 and T-42** say a tab in doubt does no reading of its own; decision 4 names "the reading for a person who is back" and T-42 says it "does not read either". The reading on showing a hidden tab is exactly that, and it is not held (R4-1).
- **Decision 4 and T-42** say the doubt ends only by an answer asked after the announcement. The deferred `answered()` allows the exception in R4-2.

Everything else I compared matches:
- the stream untouched by doubt;
- the refused stream's question going through the session query;
- limit 2's longer browser waits;
- limit 7's cut requests;
- limit 15's unattended tab;
- limit 16's list of what has a browser test and what has not.

## Areas checked, nothing found

- **Stream stability.** `client`, `presence` and `watch` are each created once. Apart from a tenant change, or the session becoming null, nothing closes and reopens the stream outside the stream client's own rules.
- **Probe through `fetchQuery`.**
  - It sets the query's own options (`staleTime: 0`, `gcTime: Infinity`, default retry), which changes nothing that matters: staleness and focus behaviour come from the observers.
  - It joins a question already under way.
  - When `told()` cancels it, the probe resolves "signed in" and the stream goes on trying after its wait.
  - A "no session" answer sets the session to null, which unmounts the provider, so a "signed-out" stream cannot stay behind a later sign-in.
- **Gating by `watch.sure()`.**
  - A reading asked during doubt is marked old and read when the doubt ends in the same tenant.
  - A tenant change remounts and reads; a null session reads nothing.
  - If nobody is there when the doubt ends, it is deferred with the "behind" line.
- **End-of-doubt effect.** The subscriber runs inside the cache's batch, so the scheduled call flushes after the observers' in the same task. If React still splits the renders, the tenant check prevents a reading under the old key.
- **Doubt states.** No stuck state and no loop. Nothing is asked while nobody is there. The 401 handler now joins a question under way.
- **`inert` and `disabled`.** The retry button and the banner stand outside. A click anywhere still counts as a return. The skip link is harmless.
- **Dialog.** `close()` fires `onClose`, which clears the stored target, so it does not reopen.
- **`either`.** An already aborted signal is handled. The fallback's listeners are `once` and die with per-request signals. The unit test restores `AbortSignal.any`.
- **`setSession`, the watchdog, `refreshing`.** Unchanged since round 3.
- **Browser tests.**
  - The no-change announcement test would fail if the stream were reopened.
  - The held-answer checks in both windows would fail without the gate.
  - The link check would fail without `inert`.
  - Leftovers are consistent: test 8 ends with the Worker stopped; the tenant test starts and stops it, then leaves it running as before; routes and listeners are removed or die with their page or context.

## What I ran and did not run

Ran, all at `3369dd7`:
- `GOFLAGS=-buildvcs=false go build ./...`: exit 0.
- `go vet ./internal/webui/ ./internal/controlplane/ ./cmd/controlplane/`: no output.
- `go test -count=1 ./internal/webui/ ./internal/controlplane/`: both `ok`. The commit changes no Go.
- `git rev-parse HEAD`, `git status --short` (clean), `git diff`, `git log`.

Did not run: `tsc`, `eslint`, `vitest`, `next build`, Playwright, `make test-e2e`, `make check`, or anything in a real browser. R4-1 and R4-2 are from reading react-query's focus and notify behaviour. I did not check the other reviewer's own report or the author's mutation runs.

RECORD: inaccurate (decision 4 and T-42 say a tab in doubt reads nothing, but showing a hidden tab reads Workers and tenants at once; they also say only an answer asked after the announcement ends the doubt, but the deferred end-of-doubt can apply an earlier answer just after it)
VERDICT: no high or medium defects
