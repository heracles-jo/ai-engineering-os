<!-- 새 문맥의 Claude reviewer의 보고서를 그대로 옮긴 것이다. 저장소 밖의 경로만 지웠고 link는 글로 바꿨다. -->
# P1-004D independent review, round 2

Commit reviewed: `94e726067be8a6320bb78f391b261382ed4a0352`. I read `734a4f8..HEAD`, with the whole task `7d3a2c9..HEAD` as context. Paths below are relative to `<review worktree>`. I changed nothing; `git status --short` is empty.

The answer commit closes both medium findings of my first report and introduces no high or medium defect that I could find by reading. The TypeScript and the browser suite were not run (no `node_modules`), so every statement about them is from reading the code against react-query v5 semantics as I know them.

## A. First-round findings

- **MEDIUM-1 (another tab changes the session; this tab reads and writes in the new tenant under the old name): resolved, remainder recorded.**
  - The changing tab announces: `web/components/session.ts:15-20`, `web/lib/tabs.ts:40-53`.
  - The hearing tab drops its readings and asks about the session under the presence rule: `web/app/providers.tsx:81-97`.
  - A stream that begins again, or an event of another tenant, asks about the session, and the foreign event is not shown: `web/lib/live.ts:94-119`.
  - A list holding another tenant's Worker is refused and the session asked: `web/lib/api.ts:241-247`, `web/app/providers.tsx:34-36`.
  - Server ids use the same formatter for session, Worker and event (`internal/controlplane/auth.go:234`, `workers.go:129`, `internal/events/events.go:189`), so the comparison cannot fail for a session's own data.
  - What remains is an empty list of the new tenant passing the check, and writes made in the gap. Both are recorded (decision 4, limit 15, risk 54), except for the unattended-tab case in NEW-4.
- **MEDIUM-2 (watchdog discarded the browser's reconnecting EventSource): resolved.** `web/lib/events.ts:239-248` keeps a source whose `readyState` is CONNECTING and replaces only one that is open and silent. The unit test "leaves a source the browser is connecting again, however long it takes" and the second window in the replay test (`web/e2e/console.spec.ts:230-273`) would both fail under the old behaviour. A cut the browser does not notice still loses the place; limit 2 records that.
- **LOW-1 (`/404.html`, `/index.html` answered 200): resolved.** `internal/webui/webui.go:204-206`; five paths added at `internal/webui/webui_test.go:95`. The 404 page is still looked up directly, so the guard does not affect it.
- **LOW-2 (mutation cache kept the code and passphrases): resolved.** `gcTime: 0` at `web/app/providers.tsx:58`. The enrollment panel and the revoke dialog keep working because the observer holds the mutation while the component is mounted. No test; limit 16 says so.
- **LOW-3 (more than 2000 Workers showed none; failed first load showed "no Workers"): resolved.** `web/lib/api.ts:226-236`, `web/app/(console)/workers/page.tsx:274-289`, `overview/page.tsx:128-141`.
- **LOW-4 (same-tab switch races): partly resolved.** `setSession` cancels the session read before writing, and the switch cancels every query before the PUT (`web/components/shell.tsx:58-64`). Two very narrow windows remain: an old-cookie session read answered 401 before the PUT's answer is handled (the tab bounces through `/login` and back), and the stream's own probe, which is not a query. Both heal themselves. Limit 16 records only that `setSession` is untested.
- **LOW-5 (bursts, superseded reads, no timeout): resolved.** `coalesced` at `web/lib/live.ts:64-80`; 30 s limit at `web/lib/api.ts:141`. Dropped reads are still not aborted on the wire; limit 7 records it.
- **LOW-6 (weak tests): mostly resolved.**
  - Test 1 now rests on the script-driven redirect (`console.spec.ts:98-104`).
  - The refusal test presses a key (`:332`).
  - `web/e2e/link.ts:35-52` reads a header that arrives in pieces.
  - Event fields are held against the schema (`web/lib/contract.test.ts:26`).
  - Still open: the field lists are hand-kept (limit 16), and `TestTheBuiltConsole` skips without `dist` (it skipped in my run).
- **LOW-7 (`make -j`, stale `dist`): partly resolved, remainder recorded.** `.NOTPARALLEL` at `Makefile:20`. `make build` still embeds a stale `dist`; limit 5 now says so.
- **LOW-8 (encoded `/v1` and probe paths reached the console): resolved.** `internal/controlplane/router.go:121-122`; six encoded paths at `internal/controlplane/ui_test.go:78`.

## B. New findings (all low)

**NEW-1 (low). A reading cancelled during its first load is not started again.**
- Where: `web/app/providers.tsx:91-94`, `web/components/shell.tsx:61-62`.
- What is wrong: `cancelQueries` puts a query whose first fetch was in flight back to pending and idle, with no data. The tab listener then asks only about the session, and the switcher does nothing on failure. The page shows "loading" with nothing under way.
- Scenario 1: a present tab is loading `/workers`; another tab switches tenant away and back; the session answer names the same tenant, so nothing remounts. The page stays on "loading" until the 30 s tick.
- Scenario 2: the person picks a tenant while the list is first loading and the PUT fails (network, 403, 429). Same result.
- Scenario 3: in an unattended tab it stays so until somebody returns.
- Fix direction: invalidate the non-session queries after the session answer, and in the switcher's `onError`.

**NEW-2 (low). Questions about the session are not coalesced.**
- Where: `web/components/events-provider.tsx:73`, `web/app/providers.tsx:84`.
- What is wrong: each call is a plain `invalidateQueries`, which cancels a session refetch in flight and starts another. `web/lib/live.ts:113-118` calls it once per foreign-tenant event.
- Scenario: a tab without BroadcastChannel sits on tenant X after a switch to a busy tenant Y. Once its stream resumes, every Y event sends one `GET /v1/session` and discards the previous answer. The session is learned only after the burst pauses for one round trip.
- Bound: one call per event, and only while a person is present.

**NEW-3 (low). A connection attempt that never gets an answer is no longer retried by the console.**
- Where: `web/lib/events.ts:241-245`.
- What is wrong: the watchdog keeps any source in CONNECTING, including a new one that has never opened and so has no place to protect (after a refusal, after a watchdog replacement, or on first load).
- Scenario: the server or something in front accepts the TCP connection and sends no response head. The console shows "connecting" or "reconnecting" until the browser's own socket gives up, which can take minutes. Before this commit a fresh attempt was made every 50 s.
- Fix direction: keep a CONNECTING source only if it has been open.
- Not in the record.

**NEW-4 (low, behaviour and record). An unattended tab's first click after another tab changed the session.**
- Where: `web/app/providers.tsx:81-97`.
- What is wrong: a tab nobody is at hears the announcement and, by design, asks nothing until somebody is back. The first input is that return, and it can itself be the write.
- Scenario: window B has been idle for more than two minutes on tenant X with a Worker name typed in the enrollment form. The person switches to tenant Y in window A, then clicks "create code" in B. The pointerdown asks about the session; the click sends the POST with Y's cookie. The code is minted in Y, and the panel disappears when the session answer remounts the console.
- Bound: the server authorises per request, so nothing happens outside the person's rights. A revoke from an open dialog gets 404.
- Fix direction: have write actions wait for an owed session question, or blank the console on the announcement without calling the API.
- Record: see section C.

**NEW-5 (low, nit; from reading, not run). One stray call after sign-out.**
- Where: `web/components/shell.tsx:100-103` with `web/components/session.ts:17`.
- What is wrong: `client.clear()` removes queries under mounted observers. When the sign-out mutation settles, `Shell` re-renders, `TenantSwitcher`'s `useQuery(["tenants"])` builds a new query and fetches `/v1/tenants` without a session.
- Effect: a 401, which marks the session query invalid, so `/login` asks `/v1/session` once more (also 401). No loop, and no session is used.

**NEW-6 (low, tests).**
- No test exercises the announcement wiring in an unattended tab. T-43 claims a tab told of a change reads nothing; only the shared `reader` rule is tested, and the unattended-window test sends no announcement.
- The cross-tab check (`console.spec.ts:455-456`) separates the channel from the stream path only by the 5 s limit. That holds if the server's roughly 15 s check counts from when the second tab's stream opened. If it does not, a broken channel would pass some of the time.
- The held-route test takes the "first" `/v1/workers` request after `page.route` (`:382-389`). A 30 s tick of the page still loaded from the previous test, landing in the few milliseconds before `page.goto`, would be taken instead. The test would then pass without holding anything, or fail on fulfilling an aborted request.
- That test also holds the first answer across `connected(true)` (up to 20 s) against the 30 s request limit.
- `complaints` is collected from the main page only, so the new second windows are not watched.

Smaller notes, not findings:
- The `session_moved` text is English and reaches `ErrorNote` as written (`web/lib/api.ts:244`).
- A pending mutation with no observer re-arms a 0 ms timer until it settles (at most 30 s).
- Every page load now requests `/v1/workers` and `/v1/tenants` twice, because the first read is cancelled on `ready`.

## The second reviewer's disputed claim

Codex said the suite stops before the replay test because a signed-in person on `/login` is not sent on. From the code the author is right: `web/components/auth-frame.tsx:11-16` asks about the session on a fresh load and replaces to `/overview`, which is what `console.spec.ts:183-184` waits for. I could not run the suite.

## C. Records

I checked ADR-021 decisions 2, 4, 5, 6 and 7, limits 2, 5, 7 and 15–17, the first-round table, and THREAT_MODEL T-42, T-43 and risks 50–54 against the code. These matched:
- The values: 8 s, 5/10/20/30 s, 30 s, 50 s, 2000 remembered events, thirteen e2e tests in the stated order.
- Every test name cited in T-42 and T-43 exists.
- The table rows match what the commit does; my own counts in it (medium 2, low 8) are right.
- The row saying the Codex claim was not fixed is right on the code.

One statement is wrong for one case:
- **Limit 15 and risk 54** bound the gap as one message, or about 15 s without the channel. For a tab nobody is at, the code asks nothing until a person returns, so the old name and data stay for as long as the tab is idle. The first click on return can land in the new tenant (NEW-4). Decision 6 and T-43 state the unattended rule, but the limit the approver is asked to accept does not carry it.

Wording that could be tighter, not counted as inaccurate:
- Decision 5 says a network cut of minutes is replayed. That holds only when the browser noticed the cut; limit 2 does say an open, silent connection loses its place.
- Decision 5 says a reading in flight at `ready` is dropped and read again. That is only while a person is present.
- T-42 says another tenant's data is not left under the old name. Decision 4 itself admits an empty list cannot be told apart.
- NEW-3 is not recorded.
- Decision 7's unit list omits `tabs.test.ts`.

## Areas checked, nothing found

- **Tabs.** The posting tab does not hear itself and receiving never announces, so there is no loop between tabs. One listener per document; only the word "changed" is sent.
- **Unattended tab.** I found no new path by which it calls the API on its own. The announcement, a stream restart and a foreign event all go through `reader`. `networkMode: "always"` removes the paused call that used to fire when the network returned.
- **Remounts.** `EventsProvider` is keyed by tenant id with stable effect dependencies. A session answer naming the same tenant does not restart the stream, and a stream restart asking the session does not restart the stream.
- **`coalesced` and cancel-then-read.**
  - No lost update: a call during a run always yields one more full run.
  - A run cannot hang for ever: cancels settle at once, requests are bounded at 30 s, and a retry paused in a hidden tab resumes on return.
  - An active query cancelled in its first load is refetched by the `invalidateQueries` that follows.
  - The two coalescers can cut each other's Workers fetch, but the later one always refetches.
- **Stream client.** Late or duplicate probe answers are ignored, a closed generation does nothing, `drop()` clears the probe timer, and an open, silent source is still replaced.
- **`gcTime: 0` and `networkMode: "always"`.** The enrollment panel, the revoke dialog and its reset, and the sign-in and setup pages across `client.clear()` are unaffected.
- **Serving.** Odd forms (`/workers.html/`, `/index.html/`, `/_not-found/`, `//workers`, `/Workers.HTML`) all end at 404. The guard refuses nothing the console needs. I believe a static export's client router fetches `.txt` payloads and extension-less pages, never `.html`; that was not verified by running.
- **Forms.** All three carry `method="post"`. The no-script test would fail on a GET form.
- **Workers list.** `{items, more}`, `workersOf`, and the rendering on both pages.
- **The author's claims file.** Every claim matches the code.

## What I ran and did not run

Ran, all at `94e7260`:
- `GOFLAGS=-buildvcs=false go build ./...`: exit 0.
- `go vet ./internal/webui/ ./internal/controlplane/ ./cmd/controlplane/`: no output.
- `go test -count=1 ./internal/webui/ ./internal/controlplane/`: both `ok`.
- The same with `-v -run` on three tests: `TestWhatIsNotThereIsNotFound` and `TestTheConsoleTakesNothingOfTheAPI` pass; `TestTheBuiltConsole` skips (no `dist`), so its form check did not run here.
- `git rev-parse HEAD`, `git status --short` (clean), `git diff`, `git log`.

Did not run: `tsc`, `eslint`, `vitest`, `next build`, Playwright, `make test-e2e`, `make check`, or anything in a real browser. I did not verify the measured sizes and counts the ADR attributes to the evidence, nor the second reviewer's own report.

RECORD: inaccurate (ADR-021 limit 15 and THREAT_MODEL open risk 54 bound the cross-tab gap at one message or about 15 s; for a tab nobody is at, the code keeps the old tenant's name and data until a person returns, and the first click on return can be a write in the new tenant)
VERDICT: no high or medium defects
