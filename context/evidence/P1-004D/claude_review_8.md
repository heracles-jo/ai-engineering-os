<!-- 새 문맥의 Claude reviewer의 보고서를 그대로 옮긴 것이다. 저장소 밖의 경로만 지웠고 link는 글로 바꿨다. -->
# P1-004D independent review, round 8

**Commit reviewed.** `5193e3b95b3bf0c94b07fcc06cbaa6f12a741aa2` ("P1-004D: what the seventh independent review found"), detached in `<review worktree>`. The answer is `git diff 498011b..HEAD` (15 files, +224/−70); paths below are relative to that worktree. I read every changed file, and re-read `web/components/events-provider.tsx`, `web/components/auth-frame.tsx`, `web/lib/api.ts` (`session`), `web/lib/presence.ts` (`input`) and the login, logout and tenant-switch handlers in `internal/controlplane/auth.go` and `internal/identity/identity.go`.

Two caveats apply throughout:
- Nothing TypeScript was executed (`web/node_modules` is absent), so every statement about the console's behaviour is from reading.
- Statements about react-query and browser internals are from memory, not from source I could open here.

## A. Round-7 findings

**N7-1 (`setSession` ended with an error when the awaited question was replaced): resolved.**
- `web/components/session.ts:40-44` no longer waits on one question. It awaits `watch.settled()` (`web/lib/doubt.ts:52-71`), which is told only when the doubt becomes "none" or "failed".
- A question given up for a later reason leaves the doubt "asking", so the wait neither rejects nor ends with what was known before.
- Three new unit tests in `web/lib/doubt.test.ts` cover a second reason before the first answer, a failure, and a tab nobody is at. The browser test now sends two announcements (`web/e2e/console.spec.ts:239-260`).
- Codex's reading of what the old code returned differs from mine: it says a reverted question resolves with the restored data, citing the installed source; I said it rejects, from memory. I could not check either. The new code depends on neither.

**N7-2 (state outside the query cache survived a change of person in the same tenant): resolved.**
- `web/app/(console)/layout.tsx:28` keys the console by person id and tenant id, so the pages, the activity list, a displayed enrollment code, the failure notes and the stream are rebuilt when the person changes.
- T-42 is reworded to say so, and to say that the out-of-use console still shows what it had until the answer arrives.
- No test covers this; limit 16 records that.

**N7-3 (what the browser tests did not show)**
- **A variant that writes and also asks would pass: resolved.** Every `GET /v1/session` is held, and the page is checked to stay at `/login` with the button "signing in" after the sign-in's answer and after a second announcement (`console.spec.ts:244-257`).
- **`toHaveURL(/overview$/)` could hold before `release()`: resolved** by the same hold; the question asked on the first announcement can no longer answer early.
- **Removal of the cached list not told apart (sign-out or sign-in): defensibly recorded** (limit 16 says the test does not tell them apart).
- **A second revocation while a note is up: resolved** (`console.spec.ts:858-866`: the real revocation is sent with the note showing, and the note stays until its close button).
- **A failure shown in the dialog when a doubt closes it: defensibly recorded** (limit 16).

**Round-7 section C**
- **Decision 4, "an error is written if no answer is received" omitted the replaced question: resolved.** That case no longer produces an error, and the paragraph now describes waiting for the doubt to end.
- **T-42 overstatement: resolved** (see N7-2).
- **Round-6 summary saying I judged every round-5 low "resolved or recorded": not changed.** Harmless; the sub-point is recorded in limit 10.
- **Round-6 table's last row describing my two items as "two findings attributed to one reviewer": not changed.** Harmless.
- **"The hidden-tab check catches the mutant":** still the author's measurement, which I cannot run.

**Round-7 RECORD line: both items resolved.**

## B. New findings

### N8-1 (low, not verified in a browser) — the trusted-event gate may exclude activation by assistive technology, which is what counting `click` was for
`web/lib/presence.ts:26-30`, `web/app/providers.tsx:151`; ADR-021 decision 6 (line 83).

**What is wrong.**
- `pointerdown`, `keydown`, `click` and the window's `focus` now count as input only when `isTrusted` is true.
- Round 6's N6-2 added `click` for people who activate controls without pointer or key events (a screen reader's default action, voice control, switch access).
- As far as I remember the Chromium source, a click made through the accessibility API is created as a simulated click that is not marked trusted; only clicks the user agent itself derives from real input are. WebKit marks them trusted. I could not check either here.
- If that is right, in Chromium (the only browser this was tested in) those activations stop counting again.

**Scenario.**
1. A screen-reader user reads the Worker list with the virtual cursor and activates buttons through the accessibility API.
2. The page receives untrusted `click` events and no `keydown` or `pointerdown`.
3. Two minutes after their last trusted event the console takes them for absent. It stops reading on its own and marks the lists as old.
4. If another tab changes the session, the console goes out of use and waits for "somebody to be back", which only a trusted event (Tab, switching windows) brings.
5. An overtaken sign-out or tenant switch stays "in progress" for the same reason.

**Why only low.** No data is exposed and there are workarounds. The click the gate is meant to exclude does not exist in the code (the round-7 table says so itself).

**Record.** Decision 6 now says both "only trusted events count" and "click is counted because of screen readers and voice"; the two may not hold together in Chromium. Limit 10 already says no screen reader was used.

**Suggested fix.** Leave `click` out of the gate, or try it with a screen reader before keeping it. I have not tried either.

### N8-2 (low, records and comments) — two enumerations still name only a change of tenant as what rebuilds the console
ADR-021 decision 6, exception (나) (line 88); limit 7 (line 121); `web/components/events-provider.tsx:47-50` and `:62-65`.

**What is wrong.** The console is now rebuilt for a change of person as well (`layout.tsx:28`).
- Decision 6 (나) lists the reading outside the presence rule as the first reading of a console rebuilt because the answer was "another tenant". The same reading now goes out when the answer is another person in the same tenant.
- Limit 7 lists when the lists are asked for twice (address, reload, tenant change). A change of person is now a fourth case.
- The two code comments still say the provider is keyed by the tenant, and that the end-of-doubt reread is for "the pages of its tenant".

**Scenario.**
1. A tab hears "changed" while somebody is at it and asks about the session.
2. The tab is hidden before the answer comes; the answer is another person in the same tenant.
3. The console is rebuilt and reads the Worker and tenant lists with nobody there, and twice once its stream is ready.
4. Decision 6 and limit 7 do not list this case. T-43's own wording ("the first reading of a console rebuilt by a session answer") is general and still correct.

The code is correct here: the old provider's reread cannot run, because it is unmounted in the same render that ends the doubt.

## C. Records

**ADR-021**
- **Decision 4, what is held and the console's key:** matches `held.ts`, `providers.tsx:130-133` and `layout.tsx:28`.
- **Decision 4, "sign-out and tenant switch end the old session, sign-in does not":** matches the server. `login` in `internal/controlplane/auth.go` reads no cookie and revokes nothing; `logout` revokes the cookie's session; the tenant switch marks the old session revoked in `internal/identity/identity.go`.
- **Decision 4, own-change paragraph:** matches the code — waiting for the doubt to end, going by the session there is then, the request staying "in progress" in a tab nobody is at, the error when no answer comes, the note at the form, no note after an overtaken sign-out.
- **Decision 4, revocation bullet:** matches `workers/page.tsx:89-98` and `:126-131`.
- **Decision 5:** no stream code changed; still matches.
- **Decision 6:** the trusted rule matches `presence.ts:26-30`; see N8-1 for the screen-reader sentence and N8-2 for exception (나).
- **Limits 10 and 13:** unchanged and still match. The sign-in test now also holds session questions against the 8 s limit, but only for about a second, and it fails loudly if exceeded, so "one is not ample" still describes only the tenant test.
- **Limit 15:** matches, including the no-notification case after a second sign-in.
- **Limit 16:** what it lists as seen and not seen in a browser matches the tests.
- **Limit 7:** see N8-2.
- **Round-7 table against my report:** severities and attributions are right (N7-1 and N7-2 as "medium (Codex), low (Claude)", tests "low (both)", records "RECORD (both)"). The summary's "all round-6 lows resolved or recorded, 3 new lows" is what I reported.

**THREAT_MODEL**
- **T-42:** matches the code.
- **T-43:** matches the code.
- **Open risk 54:** matches the code and the server.
- **Cited tests:** every one exists. The 15 quoted vitest and e2e names and the 9 Go test names were each found once; the seven cited test files exist; e2e still has 13 tests.

## Areas checked, nothing found

- **`settled()`.**
  - No waiter can be left untold: every reason either puts a question or defers to a return, and every question ends in an answer or an error, by the 8 s limit at the latest.
  - `setSession` always calls it right after `told()` has set "asking", with nothing awaited in between, so it never starts in "failed".
  - Waiters exist only while the doubt is not "none", so `set` returning early cannot skip one.
  - Several waiters are all told; the list is swapped before telling.
  - An answer at an older mark is ignored, so a waiter is not told of the wrong ending.
- **`setSession`.**
  - On true the cache holds the answer the doubt ended with (the continuation runs before any later event).
  - On false it throws the session query's own error, which is never a 401 (`api.session` maps that to `null`), so the mutation cache's `onError` does not ask again in a loop.
- **Pending mutations.**
  - On the console the banner and its retry are there.
  - On the sign-in pages the button stays "signing in" until an answer (milliseconds), a failure (about 17 s at most) or, in a hidden tab, the return.
  - After a failure the person can submit again, and that sign-in is written.
- **Mutations doing everything in `mutationFn`.**
  - Call errors and wait errors both show at the same place.
  - The tenant switch's `onError` on a failed wait only marks readings old, because the session is not sure then.
  - A page that unmounts while its mutation waits still gets the option-level `onSuccess`.
  - `gcTime: 0` does not drop a pending or observed mutation, so the overtaken note has its data.
- **Console keyed by person and tenant.**
  - The old provider is unmounted in the render that ends the doubt.
  - The new stream starts without the old position.
  - `Held` and the key act on the same answer.
  - Nothing else compared the key to the tenant alone.
- **Dialog.**
  - Esc and Cancel each lead to one `close` event with the dialog closed, so the page's target is cleared.
  - A doubt closing the dialog clears it the same way.
  - The guard only skips when a dialog is open again by then.
- **Browser tests.**
  - The hidden-tab emulation dispatches only `visibilitychange`, which is exempt from the gate.
  - Every other input in the tests is a real click or key press through Playwright, which reaches the page as trusted input.
  - The session, sign-in and Worker routes of the sign-in test are removed before the next test.
  - The idle-window counter now needs a 200.

## What I ran and did not run

**Ran at `5193e3b`:**
- `git rev-parse HEAD`, `git log`, `git diff --stat`, and `git diff 498011b..HEAD` for code, e2e and docs.
- `GOFLAGS=-buildvcs=false go build ./...` — exit 0.
- `go vet ./internal/webui/ ./internal/controlplane/ ./cmd/controlplane/` — exit 0.
- `go test -count=1 ./internal/webui/ ./internal/controlplane/` — both `ok` (0.478 s, 7.306 s).
- Greps for every cited test name, the e2e test count, script-made events in the tests and in the page code, and the imports of the changed files.
- `git status --short | wc -l` — 0 after everything.

**Did not run:**
- `tsc`, `eslint`, `vitest`, `next build`, Playwright, `make test-e2e`, `make check`.
- The author's mutants.
- Anything in a browser or with assistive technology.
- `go test -v`, so whether `TestTheBuiltConsole` still skips was not re-checked (`dist` is absent, as before).

The only file I created is `<scratch>/d8_docs.txt`, a copy of the docs diff, outside the repository.

RECORD: inaccurate (ADR-021 decision 6 exception (나) and limit 7 still name only a change of tenant as what rebuilds the console; it is now rebuilt for a change of person too, with the same reading outside the presence rule and the same double reading)
VERDICT: no high or medium defects
