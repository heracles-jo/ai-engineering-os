<!-- 새 문맥의 Claude reviewer의 보고서를 그대로 옮긴 것이다. 저장소 밖의 경로만 지웠고 link는 글로 바꿨다. -->
# P1-004D independent review, round 6

Commit reviewed: `d9d387e9fa0c748581384d1fa0b6b082c708d9df`, in `<review worktree>`. Answer diff `9ea3223..HEAD` (16 files, +248/−71); whole task `7d3a2c9..HEAD`. Paths below are relative to that worktree. The TypeScript was reviewed by reading only; nothing in it was executed.

## A. Round-5 findings

- **N5-1, lost with the console**: **defensibly recorded as a limit.** Decision 4 now says the note goes when the answer is another tenant or "no session" and the console is rebuilt.
- **N5-1, tested against whichever dialog is open**: **resolved.** `showing` holds the key of the revocation the dialog is open for (`web/app/(console)/workers/page.tsx:69`, `:88`). A failure is written on the page unless the open dialog is that revocation's (`:81`), and a success closes only its own dialog (`:78`), which also fixes the older case where a late success closed another Worker's dialog.
- **N5-1, no way to dismiss the note**: **resolved** (close button, `workers/page.tsx:105-107`; `m.common.close` exists).
- **N5-1, the note's `role="alert"` is inside the inert fieldset**: **not addressed**, not recorded. Trivial.
- **N5-2** (giving focus back counts as input; scroll jump): **resolved.**
  - Element focus no longer counts: `isInput` (`web/lib/presence.ts:18-20`, used at `web/app/providers.tsx:140-142`), with a unit test in `web/lib/presence.test.ts`.
  - `focus({ preventScroll: true })` at `web/components/shell.tsx:136`.
  - Decision 6 says so. See N6-2 for what it costs.
- **N5-3 (a)** (Worker start inside the 8 s of a held question): **resolved in substance.** The Worker is started while the tab is hidden, before any question (`web/e2e/console.spec.ts:521-527`). Only a stop and its event are waited for while the question is held (`:542-546`). The dependence on 8 s remains but is much smaller, and the comment at `:537-541` states it.
- **N5-3 (b)** (focus "given back" versus "never lost"): **resolved** by `not.toBeFocused()` during the doubt (`console.spec.ts:536`) before `toBeFocused()` after it (`:554`).
- **N5-3 (c)** (does the test's clock move `AbortSignal.timeout`): **settled against my doubt, on the author's measurement.**
  - The script creates a 30 s signal after `clock.install()`, moves the clock 31 s, waits 300 ms of real time and reads `aborted`. That is the right experiment.
  - The recorded output says `aborted = true`, which a native timer could not produce in 300 ms.
  - I could not run it here. If the output is what the script printed, my finding was wrong and the note in the ADR and the spec comment (`console.spec.ts:660-664`) stand.
- **Section C, decision 4 on the late revocation failure**: **resolved** (qualified).
- **Section C, the ADR note on the test race**: **settled**, as N5-3 (c).
- **Section C, decision 6 and T-43 on presence**: **resolved** (code changed; decision 6 has the sentence).
- **Section C, T-42 broader than decision 4**: **resolved.** T-42 now names the announcement and the restarted stream, and states the exception for another tenant's event and a 401.
- **Section C, a late "no session" leaves the console at sign-in with no stream**: **defensibly recorded** in decision 4. The claims file says limit 15 was changed too; it was not. Limit 15 still covers the 8 s only in general terms.
- **Section C, R4-5 (c) missing from the round-4 table**: **recorded.** The round-5 table lists it as unchanged.
- **Round-5 RECORD line**: all three statements are answered (qualified, measured, changed).
- **R4-5 (c)** (role locators inside the inert subtree): **defensibly recorded.** Unchanged at `console.spec.ts:601-609` and in the idle-window test; it can only fail loudly.

## B. New findings

### N6-1 (low, behaviour): when this tab's own change is not written, the router call still runs as if it had been
`web/components/session.ts:30-33`; `web/components/shell.tsx:145-148`; `web/app/login/page.tsx:25-28`; `web/app/setup/page.tsx:26-29`; `web/components/auth-frame.tsx:13-16`; `web/app/(console)/layout.tsx:18-21`.

- **Sign-out.**
  - A reading under way when the person clicks sign-out is answered 401 after the server ended the session. The handler calls `wonder(false)` and the count advances.
  - The sign-out answer arrives; `changed(at)` is false, so nothing is written and the session is asked.
  - `router.replace("/login")` runs while the session data is still the old session. `AuthFrame` sends the person back to `/overview`, and the console reappears, inert, under the banner.
  - When the question answers "no session", the console goes to `/login` again.
  - If the question gets no answer (the network dropped), the console stays on screen with the signed-out person's name and data and a retry button. The `fresh` removal of the cached readings is skipped as well.
  - Before this commit the same coincidence ended at `/login` at once.
- **Sign-in and setup.**
  - Another tab announces while the call is under way. The answer is not written, and `router.replace("/overview")` runs with the session data still null.
  - `ConsoleLayout` sends the person back to `/login`, to an emptied form.
  - The question's answer then sends them to `/overview`. If it fails, they sit at the form while signed in; signing in again works.
- **Tenant switch.** No router call follows, so it only shows the banner until the answer.
- It always converges once the session answers, and it needs a reason between sending and the answer, so it is rare. The records say the answer "is not written and the session is asked"; they do not say where the person is sent meanwhile.

### N6-2 (low, behaviour, not verified in a browser): input that reaches the page only as focus no longer counts
`web/lib/presence.ts:18-20`; `web/app/providers.tsx:140-143`.

- The listeners are `pointerdown`, `keydown`, window `focus` and `visibilitychange`. Element focus was the only one of them that fired for activation by assistive technology that sends neither a pointer nor a key event (a screen reader's browse-mode activation, voice control).
- Scenario: such a person works in the console for more than two minutes. The console takes them for gone, shows the "behind" line and stops reading on events and on the tick. What they do next does not bring it back until a key or pointer event reaches the page.
- Listening to `click` as well would cover it.

### N6-3 (low, behaviour, older than this commit): the tenants list of the previous session survives a session learned by asking
`web/components/shell.tsx:75`; `web/components/session.ts:36`; `web/app/(console)/layout.tsx:25`.

- The `["tenants"]` key carries neither user nor tenant, and only a written `setSession(..., fresh)` removes cached readings.
- Scenario: user X signs out in tab 1 and user Y signs in there. Tab 2, still X's console, is told, asks, and gets Y's session. The console is rebuilt and the tenant chooser shows X's tenant names from the cache until the reading on mount answers, or for as long as that reading fails.
- This commit adds one more way in: a sign-in that is not written (N6-1) skips the removal too.
- The data is the previous user's tenant names and roles, shown to the next user of the same browser profile.

### N6-4 (low, tests and smaller points)

- **The 8 s still bounds a test step.** `console.spec.ts:530-548`: the Worker's stop and its event must reach the tab within about 7 s of the tab being shown, or react-query sends the held question again and `toHaveLength(1)` fails. The comment at `:537-541` says so; limit 13 does not.
- **A note can be cleared unseen.** `workers/page.tsx:72`: a late failure note for W1 that appears behind W2's open dialog is cleared by `onMutate` when the person confirms W2.
- **A few-millisecond gap in `showing`.** `workers/page.tsx:88`: it is set in an effect. A failure arriving between the render that closes the dialog (doubt, or Esc) and that effect still finds its own key, is not written on the page, and is then hidden with the dialog.

## C. Records

- **Against the code**: decisions 4, 5 and 6, limits 7, 15 and 16, T-42, T-43 and risk 54 say nothing I found the code not to do. Compared in particular:
  - decision 4: readings dropped whenever a doubt begins; the first start asking nothing but putting a pending question again; a 401 treated as an event of another tenant; the two exceptions; the 8 s as the browser measures it; the "no session" case;
  - decision 6: element focus not counted;
  - limit 7: the condition for reading twice;
  - limit 16: what has no browser test;
  - the round-4 table's corrected row on the "behind" line.
- **Round-5 table against my report**: the count (no high or medium, 3 low) and the substance are right. Two attributions differ, neither about the code:
  - The row on the tenant test's 8 s is marked "low (Codex)"; it was also my N5-3 (a).
  - The summary line says I judged the rest of round 4 "resolved or recorded"; R4-5 (c) was "not addressed". The table's last row does list it as unchanged.
- **Not in the records**: N6-1 (where the person is sent when the answer is not written) and N6-3.
- **Test names**: every test name cited in T-42 and T-43 exists (checked by grep); the e2e count is 13.

## Areas checked, nothing found

- **`changed(at)` in ordinary use.**
  - Nothing this tab's own call does advances the count before its answer in the normal case: the tenant switch cancels every reading before it is sent (`shell.tsx:78-82`), a cancelled reading raises no error, and the tab's own announcement is not heard by itself.
  - A wrong passphrase is `invalid_credentials`, not `unauthenticated` (`internal/controlplane/auth.go:341`), so a failed sign-in does not advance it.
  - When something does advance it (a stream restarting during a slow call, a reading answered 401), the tab asks and converges on the server's answer.
- **Two tabs changing at once.** Each unwritten tab announces and asks; the other only asks. There is no ping-pong.
- **`began()` and `pending`.**
  - It asks only when a session question is fetching; a paused retry is not counted and sends a fresh request when resumed.
  - The console's own first load has no question pending, so a first start, including in a background tab, puts nobody in doubt.
  - The probe's question is over or given up before the stream connects; its retried request is the one put again.
  - Every path into doubt still has a question asked or deferred.
- **The 401 handler through `wonder(false)`.**
  - A burst joins one question.
  - A tab in "failed" goes back to asking.
  - A tab nobody is at goes into doubt and asks on return.
  - On the sign-in pages the doubt is invisible, blocks nothing, and ends with the next written sign-in or answer.
  - A reading cancelled by the drop raises no error, so there is no recursion.
- **Readings dropped by `wonder()` for an absent tab.** They are read at the end of the doubt or by the rebuilt console; the queue's `running` flag clears.
- **`RevokeDialog`.** The ordinary confirm-and-close path, the doubt closing the dialog, Esc, and a second dialog all behave as claimed.
- **Browser tests.**
  - The Worker is left stopped at the end of the hidden-tab part; `connected(false)` at `:558` expects that.
  - It is started again at `:630` and left running for the idle-window test, as before.
  - The route is unrouted and the CDP session detached.
  - The idle-window test now waits on request counts before each clock move (`:665`, `:670-672`); no `ticked` is left.
- **Unit tests.** The new ones (`web/lib/doubt.test.ts`, `web/lib/live.test.ts`, `web/lib/presence.test.ts`) read consistent with the code.
- **Go.** No Go file changed in this commit.

## What I ran and did not run

- **Ran, at `d9d387e`:**
  - `GOFLAGS=-buildvcs=false go build ./...`: exit 0.
  - `go vet ./internal/webui/ ./internal/controlplane/ ./cmd/controlplane/`: exit 0.
  - `go test -count=1 ./internal/webui/ ./internal/controlplane/`: both `ok` (0.484 s, 7.295 s).
  - `git rev-parse`, `git diff`, `git status --short` (empty before and after), and grep for the cited test names.
- **Read, not run:** the author's probe script and its output file.
- **Did not run:** `tsc`, `eslint`, `vitest`, `next build`, Playwright, `make test-e2e`, `make check` (no `node_modules`; e2e excluded).
- **Not verified:**
  - react-query 5.108.9 and Playwright 1.66.1 behaviour is from my knowledge of them, not from their source.
  - Nothing was seen in a browser.
  - The author's statement that the browser tests pass is not verified.
- I changed nothing in the repository. One temporary file of my own, a copy of the docs diff, is at `<scratch>/d6_docs.txt`.

RECORD: accurate
VERDICT: no high or medium defects
