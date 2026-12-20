<!-- 새 문맥의 Claude reviewer의 보고서를 그대로 옮긴 것이다. 저장소 밖의 경로만 지웠고 link는 글로 바꿨다. -->
# P1-004D independent review, round 7

**Commit reviewed.** `498011bbee58050585d5097f84507a31fb10a059` ("P1-004D: what the sixth independent review found"), detached in `<review worktree>`. The answer is `git diff d9d387e..HEAD` (14 files, +293/−78); paths below are relative to that worktree. I read every changed file, and re-read `web/lib/doubt.ts`, `web/app/(console)/layout.tsx`, `web/components/error-note.tsx`, `web/components/events-provider.tsx` and the overview page where the new code leans on them.

Two caveats apply throughout:
- Nothing TypeScript was executed (`web/node_modules` is absent), so every statement about the console's behaviour is from reading.
- Statements about react-query internals are from memory of the v5 source, not from the installed 5.108.9.

## A. Round-6 findings

**N6-1 (own change not written, router call still made)**
- **Sign-out: resolved.** `web/components/shell.tsx:145-148` routes to `/login` only when `setSession` returns `null`, so the bounce is gone. Discarding what was read no longer depends on this path: it happens on every session answer (`web/app/providers.tsx:130-133`). If the question fails, `signOut.error` is shown (`shell.tsx:199-201`) and the console stays out of use under the banner with its retry.
- **Sign-in and setup: resolved, remainder recorded.** `web/app/login/page.tsx:28` and `web/app/setup/page.tsx:29` wait for the session and route only on a session. A failed question becomes the mutation's error at the form. The case where the answer is "no session" (the person stays at the form with no message) is recorded in ADR-021 decision 4.
- **Tenant switch: resolved (there was no router call).** `shell.tsx:84` now returns `setSession`'s promise, so the select stays "switching" until the answer; a rejection shows under the select and runs `onError` (`shell.tsx:88`).
- The order Codex reported is corrected: `web/components/session.ts:33-40` cancels first, compares the mark, and writes with no await in between.

**N6-2 (activation without pointer or key events): resolved.**
- `click` is listened for (`web/app/providers.tsx:153`, capture on `window`) and `isInput` counts it (`web/lib/presence.ts`, unit test extended).
- The page code calls `.click()` nowhere (grep over `web/app`, `web/components`, `web/lib`), so the only clicks the browser makes itself are label activation and implicit form submission, both caused by a person.
- Decision 6 and T-43 say so, including that someone who only moves focus counts as absent after 2 minutes.
- Still not tried with a screen reader or voice control.

**N6-3 (`["tenants"]` survives a session learned by asking): resolved for what the query cache holds.**
- `web/lib/held.ts` with `providers.tsx:130-133` removes every query but the session whenever a session answer names another person or nobody, whoever caused it.
- Removal is synchronous in the cache listener, before React hears of the answer.
- The same person in another tenant removes nothing, which is right: Worker lists are keyed by tenant, and the tenant list is the person's.
- What is held outside the query cache is not covered: see N7-2.

**N6-4**
1. **Tenant test bounded by 8 s: defensibly recorded** (limit 13 now names the step and the bound; code unchanged).
2. **Late-failure note cleared unseen by the next send: resolved.** `web/app/(console)/workers/page.tsx:77` forgets only the key being sent; a note stays until its own close button (`:105-119`). No browser test confirms a second revocation while a note is up (the third dialog in the test is cancelled, `web/e2e/console.spec.ts:827-831`).
3. **Gap from `showing` being set in an effect: resolved.** The ref is gone; where a failure is written is decided at render from `failed` and `target` (`workers/page.tsx:102-105`).

**Round-6 section A, "not addressed"**
- **N5-1, the note's `role="alert"` inside the inert fieldset: defensibly recorded.** Limit 10 now says a new error inside the inert console is not announced. Code unchanged.

**Round-6 section C**
- **Two attributions in the round-5 table: resolved.** The row on the tenant test's 8 s now reads "the former Codex, the latter both". The round-5 summary now says one item (role locators inside `inert`, my R4-5 c) was left untouched.
- **N6-1 and N6-3 not in the records: resolved.** Both are in decision 4 and in the round-6 table.
- **Claims file said limit 15 changed when it had not:** nothing to resolve. Limit 15 is unchanged and still matches the code.

## B. New findings

### N7-1 (low) — `setSession` reports an error when the question it waits on is replaced by a newer one
`web/components/session.ts:41-45`, `web/app/providers.tsx:108-109`, `web/lib/doubt.ts` (`told`, `wonder`, `returned`), `web/components/events-provider.tsx:131-133`.

**What is wrong.**
- In the not-written path with somebody present, `changed()` calls `told()`, which puts the question (`refetchQueries`); `fetchQuery` at `session.ts:45` then joins that fetch.
- A joiner receives the retryer's own promise. If that question is given up for a newer one, the joiner rejects with `CancelledError`. Three things do this: a second announcement (`told` → `drop("question")`), a restarted stream or a return (`question(true)`), and the refused stream's probe (`cancelQueries`).
- `setSession` rejects, the mutation becomes an error, and `describe()` (`web/components/error-note.tsx:8`) shows the generic error text, although nothing failed and the session is being asked again.

**Scenario.**
1. Tab A changes tenant; before the answer, tab B changes tenant and announces.
2. A's answer is not written; A asks and waits.
3. While that question is in flight (up to 8 s on a slow connection), B announces again or A's stream restarts.
4. A shows a generic error under the tenant select while the new question is answered and the console follows it.
5. If the final tenant is the one A started in, the note stays until the next switch.

The same at `/login` needs two announcements during one question; there the page leaves when the session arrives.

**Why only low.** Where the person ends up is still decided by the later answer (`web/components/auth-frame.tsx`, `web/app/(console)/layout.tsx:19-21`). No caller stays pending and nothing is written wrongly. Decision 4's "if no answer is received, an error is written there" does not cover this case, where an answer does come.

### N7-2 (low, older than this commit; the new record overstates) — what the console holds outside the query cache survives a change of person in the same tenant
`web/app/(console)/layout.tsx:25`, `web/components/events-provider.tsx:56`, `web/app/(console)/workers/page.tsx:73`, `:272`, `:299`, `web/app/(console)/overview/page.tsx:83-107`.

**What is wrong.** `Held` empties the query cache, but the console is rebuilt only when the tenant id changes (`key={session.data.tenant.id}`). When the session becomes another person's in the same tenant, component state stays:
- the activity list of events received for the previous person (up to 100; a manager receives `user_and_managers` events a member does not);
- an enrollment code the previous person made and left displayed (`create.data`; valid 10 minutes; a Worker enrolled with it belongs to the person who made it);
- the failed-revocation notes with Worker names.

**Scenario.**
1. Person 1 (admin of team tenant T) leaves tab A in the background on `/workers` with a fresh code showing, and signs out in tab B.
2. Person 2 (member of T) signs in in tab B with T as the active tenant.
3. Tab A deferred its question because nobody was at it. Person 2 clicks it; the answer is person 2 in T.
4. The Worker list and tenant list are discarded and read again, but the code panel, the activity list and any failure notes remain and are usable.

**Why only low.** It needs a browser profile shared by two accounts of one tenant, and until the answer arrives the out-of-use console shows all of this anyway (recorded in decision 4).

**Suggested fix.** Key the console by person as well as tenant. I have not tried this.

**Record.** T-42 now says "the previous person's things are not shown to the next person" without this limit. Decision 4's bullet lists only the two query-held things and is correct for those.

### N7-3 (low) — browser tests: what the new assertions do not show
`web/e2e/console.spec.ts:200-252`, `:790-832`.

- **Sign-in overtaken (`:234-240`).**
  - The test shows that a session question is asked after the sign-in's answer. That is enough to fail the "write though overtaken" mutant.
  - It does not show that the sign-in's answer was not written; a variant that writes and also asks would pass.
  - `toHaveURL(/overview$/)` may already hold before `release()`. This happens if `route.fetch()` puts the cookie in the browser context when it fetches, which I believe it does but could not check here. The question asked on "told" is then answered with the session and `AuthFrame` routes. The line would then not show "goes by the answer".
- **List read for the ended session (`:246-249`).** Passes if removal happens at the sign-out or at the sign-in, since both occur. It does not tell the two apart, and limit 16 records that only the session-ending side was seen.
- **Revocations (`:790-832`).** In-dialog, after Esc, the close button and the Cancel-forgets case are covered. Two cases are not exercised and not listed in limit 16:
  - a second revocation sent while a note is up (the N6-4 point 2 regression);
  - a failure shown in the dialog when the doubt closes it (it then moves to the page).

## C. Records

**ADR-021**
- **Decision 4, new bullet on what is held:** matches `held.ts` and `providers.tsx:130-133` for the query cache; see N7-2 for what is outside it.
- **Decision 4, own-change paragraph:** matches the code — wait for the session, sign-in goes on a session only, sign-out on "no session" only, no await between comparing and writing, the "at the form with no message" remainder. One imprecision: the error is also written when the awaited question is replaced, not only when no answer comes (N7-1).
- **Decision 4, revocation bullet:** matches `workers/page.tsx:73-126`.
- **Decision 5:** no stream code changed; still matches.
- **Decision 6:** matches `presence.ts` and `providers.tsx:153`.
- **Limits 7 and 15:** unchanged, still match (the session question is not aborted when dropped; its answer is discarded).
- **Limit 10:** matches (alerts inside the inert fieldset).
- **Limit 13:** matches the test's own comment at `console.spec.ts:594`.
- **Limit 16:** the three things newly listed as seen in a browser are in the tests; the "not seen" list is accurate apart from the two revocation cases in N7-3.
- **Round-6 table against my report:** severities and attributions are right (N6-1 as two rows "medium (Codex), low (Claude)", N6-3 and N6-2 "low (Claude)", revocation and tests "low (both)"). Two imprecisions, neither changing a severity or an action taken:
  - The summary says I judged the round-5 lows "resolved or recorded"; one sub-point (the alert inside `inert`) I called not addressed and not recorded. It is recorded now.
  - The last row describes my two round-5-table items as "two findings attributed to one reviewer"; one was an attribution, the other the wording of my verdict. Both are corrected in the text.
- **Round-6 table, "the hidden-tab check catches the mutant that reads during doubt":** this is the author's measurement; I could not run it.

**THREAT_MODEL**
- **T-42:** the sentence "the previous person's things are not shown to the next person" is broader than the code (N7-2). The rest matches, including "8 s as the browser measures".
- **T-43 and open risk 54:** match.
- **Cited tests:** every one exists. The 15 quoted vitest and e2e names and the 9 Go test names were each found once; `web/lib/held.test.ts` exists with 4 tests; e2e still has 13 tests.

## Areas checked, nothing found

- **`setSession`, other outcomes.**
  - A joined question that answers or errors gives the caller the answer or the error (unreachable text at the control).
  - In a tab nobody is at, `fetchQuery` puts its own question. If that is reverted, the old data comes back, which never navigates: `null` at the form, a session at sign-out.
  - No caller stays pending for good; a paused retry in a hidden tab resumes when the tab is shown.
  - Setup's not-written path is practically unreachable, since only one setup can succeed.
- **Callers.** Every combination of own call and answer converges on where the session says, with `AuthFrame` and `ConsoleLayout` as second routes. Hook-level `onSuccess` still runs after the page unmounts.
- **`Held` wiring.**
  - The subscriber is filtered to the session query; `setQueryData` reaches it as a success.
  - The first answer removes nothing, and an answer cannot arrive before the subscriber's effect runs.
  - Nested `removed` events return early.
  - StrictMode is safe (`useState`).
  - Mounted observers of removed queries rebuild and read with the new session, because every page with a query also uses `useSession`.
  - On sign-out the console subtree unmounts in the same render.
  - The cast is safe for any answer that honours the contract.
- **Failed-revocation list.**
  - Keys are unique.
  - Esc during a pending request forgets nothing, and the failure lands on the page.
  - The native `close` event and the functional `setTarget` leave another Worker's dialog open on a late success.
  - A doubt closing the dialog clears the page's target through `close`.
  - The list grows only by undismissed failures.
- **`click`.** No click made by the page itself.
- **e2e hygiene.**
  - Routes and listeners added in the sign-in and revocation parts are removed.
  - The sign-out test still ends with `page.goto("/login")`, so later tests start from a loaded page as before.
  - The other window's check adds no new exposure to the complaints list.
  - The idle-window wait now requires a fully answered reading before the second clock move.

## What I ran and did not run

**Ran at `498011b`:**
- `git rev-parse HEAD`, `git log`, `git diff --stat`, and `git diff d9d387e..HEAD` for code, e2e and docs.
- `GOFLAGS=-buildvcs=false go build ./...` — exit 0.
- `go vet ./internal/webui/ ./internal/controlplane/ ./cmd/controlplane/` — exit 0.
- `go test -count=1 ./internal/webui/ ./internal/controlplane/` — both `ok` (0.498 s, 7.283 s).
- Greps for every cited test name, the e2e test count, `.click()` in page code, and removed identifiers (`revokeLate`, `showing`: none left).
- `git status --short | wc -l` — 0 after everything.

**Did not run:**
- `tsc`, `eslint`, `vitest`, `next build`, Playwright, `make test-e2e`, `make check`.
- The author's mutants.
- Anything in a browser or with assistive technology.
- `go test -v`, so whether `TestTheBuiltConsole` still skips was not re-checked this round (`dist` is absent, as before).

The only file I created is `<scratch>/d7_docs.txt`, a copy of the docs diff, outside the repository. To recover the wording of my earlier verdicts I also read my own session transcript, which lies outside the review worktree and outside the repository.

RECORD: inaccurate (THREAT_MODEL T-42 says the previous person's things are not shown to the next person, but only the query cache is emptied: the activity list, a displayed enrollment code and failed-revocation notes stay when the next person is in the same tenant; ADR-021 decision 4's "an error is written if no answer is received" omits that an error is also written when the awaited question is replaced by a newer one)
VERDICT: no high or medium defects
