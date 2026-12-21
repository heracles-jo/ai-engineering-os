<!-- 새 문맥의 Claude reviewer의 보고서를 그대로 옮긴 것이다. 저장소 밖의 경로만 지웠고 link는 글로 바꿨다. -->
# P1-004D independent review, round 5

Commit reviewed: `9ea3223b910ffad82aae0688050eba0df1d9fc23`, in `<review worktree>`. Answer diff `3369dd7..HEAD` (14 files, +421/−111); whole task `7d3a2c9..HEAD`. Paths below are relative to that worktree. The TypeScript was reviewed by reading only; nothing in it was executed.

## A. Round-4 findings

- **R4-1** (a tab in doubt reads when a hidden tab is shown; a revoke already sent refetches on success; no browser test): **resolved.**
  - `refetchOnWindowFocus: () => sure()` is the client default (`web/app/providers.tsx:71`), and neither the Workers query (`web/components/workers.ts:11`) nor the tenants query (`web/components/shell.tsx:75`) overrides it.
  - Revoke success invalidates with `refetchType: "none"` while in doubt (`web/app/(console)/workers/page.tsx:74`). The same was done for a failed tenant switch (`web/components/shell.tsx:87`), for a reading asked of the queue, and for the queue's trailing run (`web/lib/live.ts:101-104`, `:118-121`; `web/components/events-provider.tsx:88`).
  - The browser test now has the hidden-tab return (`web/e2e/console.spec.ts:495-525`). It would have failed on the round-4 code.
  - Residue, not worth a finding: react-query resumes a paused retry of a page reading when the tab is shown, whatever the doubt. That needs a reading that failed just as the tab was hidden, and a doubt begun by the stream.
  - Back/forward is recorded as not prevented (decision 4, limit 15, T-42, risk 54).
- **R4-2** (a success dispatched before the announcement ends the doubt after it): **resolved.**
  - The count of reasons and `mark()` are in `web/lib/doubt.ts:31`, `:39-41`, `:95-110`.
  - The subscriber takes the mark synchronously and passes it to the scheduled call (`web/app/providers.tsx:123-128`).
  - The rule has a unit test (`web/lib/doubt.test.ts:94`). The wiring has none, as limit 16 says.
- **R4-3 (a)** (a shown enrollment code cannot be cleared while in doubt): **defensibly recorded as a limit** (decision 4).
- **R4-3 (b)** (sign-out unavailable while in doubt): **defensibly recorded as a limit** (decision 4, round-4 table).
- **R4-3 (c)** (focus lost and not given back): **resolved** (`web/components/shell.tsx:125-136`); see N5-2 for what it brings with it.
- **R4-4** (a revoke already sent fails silently once the dialog is closed): **partly resolved.** `late` shows the failure on the page while the same console stands (`workers/page.tsx:67`, `:77-79`, `:93-102`). It is lost in the cases of N5-1.
- **R4-5 (a)** (the first tab hears the test's message too): **recorded.** The comment now says so (`console.spec.ts:476-481`); behaviour is unchanged and harmless.
- **R4-5 (b)** (the no-read check can pass before the event reaches the tab): **resolved.** The test waits until the tab's own EventSource has been sent `worker.connected` (`console.spec.ts:468-471`, `:531`). The event body does carry `"type":"worker.connected"` (`internal/controlplane/events.go:381`).
- **R4-5 (c)** (role locators inside an inert subtree): **not addressed**, unchanged at `console.spec.ts:590-598` and `:677`. It can only fail loudly. The round-4 table does not list it.
- **Section C, "a tab in doubt does no reading of its own"**: **resolved**; the code now does what decision 4 and T-42 say, with back/forward recorded as the exception.
- **Section C, "the doubt ends only by an answer asked after the announcement"**: **resolved**, by the mark and by the reworded decision 4 and T-42.
- **Round-4 RECORD line**: both statements are now true of the code.

## B. New findings

### N5-1 (low, behaviour and record): the late revocation failure is still lost in the case the doubt itself causes
`web/app/(console)/workers/page.tsx:67`, `:70`, `:77-79`, `:86`, `:93-102`, `:320`; `web/app/(console)/layout.tsx:25`.

- **Lost with the console.** `late` is state of `RevokeDialog`, which lives under `EventsProvider key={tenant.id}`.
  - Scenario: tab A switches to tenant Y while tab B has just sent a revocation for a Worker of tenant X. B is told and its dialog closes. The revocation reaches the server under Y and gets 404. The note appears, then the session answers "tenant Y", the console is rebuilt, and the note is gone.
  - The person confirmed a revocation that did not happen and is left with no trace of it. The same happens when the answer is "no session".
  - Decision 4 says the failure "is written on the page" without this qualification.
- **Tested against whichever dialog is open now.** `onError` checks `!ref.current?.open`, not whether this revocation's dialog is open.
  - Scenario: revocation of W1 is slow; the doubt comes and goes (or Esc closes the dialog, which the disabled Cancel button does not prevent); the person opens the dialog for W2. `reset()` at `:86` detaches the observer from W1's mutation. W1 then fails: the dialog is open, so `late` is not set, and `revoke.error` no longer belongs to W1. The failure is shown nowhere.
  - Older than this commit, same sequence: if W1 succeeds instead, `onClose()` at `:75` closes W2's dialog.
- **Smaller points.**
  - While the doubt lasts the note sits inside the inert fieldset, so its `role="alert"` is not announced.
  - It stays until another revocation is sent (`:70`) or the page is left; there is no way to dismiss it.

### N5-2 (low, behaviour): giving focus back is taken for a person's input
`web/components/shell.tsx:135`; `web/app/providers.tsx:133-135`; `web/lib/presence.ts:53-60`.

- `was.focus()` fires `focus`, which the capture listener on `window` passes to `presence.input()`. That resets the two-minute clock and, if something was deferred, calls `returned()`: a new session question and a reading of everything.
- Scenario: last real input at 0:00; told at 1:55; the question is answered at 2:03, after presence has run out. The layout effect runs before `EventsProvider`'s passive effect, so the reading at the end of the doubt finds a person "there". The tab then reads on its own (30 s refresh) until 4:03 with nobody at it.
- It is bounded to once per doubt, and only happens when the document has focus. Decision 6 and T-43 define presence by what a person did; this is not that.
- Smaller: `focus()` without `preventScroll` scrolls the page back to the field if the person scrolled away meanwhile.
- Not verified in a browser: that `document.activeElement` is still the old element in the layout effect right after `inert` is applied. The HTML standard's focus fixup runs at rendering, so it should be.

### N5-3 (low, tests)

- **(a) The tenant test now depends on a Worker start fitting inside the 8 s session limit.** `web/e2e/console.spec.ts:522-543`; `web/lib/api.ts:124`.
  - The session question of the second tab is held from `show("visible")` until `find()`. In between are a 1 s wait, `startWorker()`, `connected(true)` (its own timeout is 20 s), the poll for the stream message, and 0.5 s.
  - If that exceeds 8 s, the request ends at its limit and react-query sends it again after 1 s. `expect(sessions).toHaveLength(1)` at `:534` or `:543` then fails.
  - In round 4 the same hold ran against a 30 s limit. The suite has `retries: 0` and is serial, so one slow Worker start on a loaded runner fails the whole run. Limit 13 does not mention this dependence.
- **(b) The focus assertion cannot tell "given back" from "never lost".** `console.spec.ts:542`. Nothing asserts during the doubt that the field does not have focus. If Chromium leaves an inert, disabled field as `activeElement`, the assertion passes without the effect in `shell.tsx`.
- **(c) The stated cause of the idle-window flake is doubtful.** `console.spec.ts:649-652` and the ADR note after the round-4 table.
  - Both say a reading under way when the clock jumps 31 s "is past its limit". The limit is `AbortSignal.timeout`, which is native; Playwright's clock replaces `Date`, `setTimeout` and similar, and as far as I know not that.
  - The likelier cause: the 30 s tick asks the queue while its `ready` reading is still running, the trailing run goes out after `ticked` resolves, and it lands in `reads` (`:684`).
  - The fix at `:653` is right for either cause. I could not run it to confirm.

## C. Records

- **Decision 4, late revocation failure**: unqualified; see N5-1.
- **ADR note on the test race, and the spec comment**: cause probably misstated; see N5-3 (c).
- **Decision 6 and T-43, presence**: do not mention N5-2.
- **T-42**, "an answer to a question that left before the reason cannot end the doubt": true for an announcement, a restarted stream and an absent tab. For an event of another tenant in a present tab already in doubt, the question on its way is taken, as decision 4 itself says. T-42 is broader than decision 4 there; this has no practical consequence I could construct.
- **Decision 5 and limit 15**, a stale answer lasts "until the stream begins again and asks anew": this does not cover a late "no session" from the retried probe question. The console goes to sign in, where there is no stream. The window is at most 8 s, and only in a browser without BroadcastChannel.
- **Round-4 table**: counts match my report (no medium, 5 low) and the severities are right. R4-5 (c) is not listed.
- **Everything else compared matches the code**:
  - decision 4: the list of readings not done, in-flight readings dropped or left to run, the mark, the 8 s;
  - decision 5: probe asked anew, request ends at 8 s, one retry after 1 s, the queue not cut by its own reading;
  - decision 6: both exceptions, the "behind" line;
  - limits 7, 15 and 16;
  - risk 54;
  - the e2e count (13).
- **Test names**: every test name cited in T-42 and T-43 exists (checked by grep in `web/lib`, `web/e2e`, `internal/webui`, `internal/controlplane`).

## Areas checked, nothing found

- **Stuck doubt.**
  - Every advance of the count is followed by a question or a deferral (`doubt.ts:57-85`).
  - A result is ignored only if a reason came between its dispatch and its delivery, and that reason asks anew. After a dispatched success the query is idle, so a joining question starts a new request.
  - `setSession` in this tab dispatches a success that carries the current mark.
  - One cosmetic residue: if a reason lands between a `fetch` action and its delivery, the banner can stay on "failed" with its button while a question is under way, until that question answers.
- **`signedIn`** (`events-provider.tsx:127-133`).
  - `fetchQuery` always follows the cancel, and `staleTime: 0` always fetches.
  - A question cancelled by `told()` resolves the probe with the old data, so the stream goes on.
  - A silently cancelled one follows the new request.
  - Repeated refusals are at least 13 s apart, so questions are not starved.
- **Restarted stream.** `question(true)` cancels only because the session data is defined in the console; a failed doubt goes back to asking.
- **8 s limit.** First load shows the error and retry button after about 17 s (`layout.tsx:32-37`). The sign-in pages stay usable (`auth-frame.tsx`).
- **`refreshing`.** `running` is cleared before the held check; nothing is left in `next`; `stop()` holds. What is held back is read at the end of the doubt or by the new console.
- **`refetchOnWindowFocus` as a function.** A function returning `true` behaves as the default. The session observers set `false` themselves (`session.ts:32`). Client and watch are one pair, including under StrictMode.
- **Failed tenant switch.** In doubt it marks the pages old and leaves the session question alone; when sure it reads everything.
- **`either`.** Listeners are removed when one signal fires, and at the latest when the limit fires.
- **e2e leftovers.**
  - The route is unrouted (`:544`) and the CDP session detached (`:545`).
  - `visibilityState` is left overridden to "visible", which is what the page is.
  - The Worker is left as round 4 left it (running for the idle test).
- **Go.** No Go file changed in this commit.

## What I ran and did not run

- **Ran, at `9ea3223`:**
  - `GOFLAGS=-buildvcs=false go build ./...`: exit 0.
  - `go vet ./internal/webui/ ./internal/controlplane/ ./cmd/controlplane/`: exit 0.
  - `go test -count=1 ./internal/webui/ ./internal/controlplane/`: both `ok` (0.512 s, 7.297 s).
  - `git rev-parse`, `git diff`, `git status --short` (empty before and after), and grep for the cited test names.
- **Did not run:** `tsc`, `eslint`, `vitest`, `next build`, Playwright, `make test-e2e`, `make check` (no `node_modules`; e2e excluded).
- **Not verified:**
  - react-query 5.108.9 and Playwright 1.66.1 behaviour is from my knowledge of them, not from their source.
  - Nothing was seen in a browser.
  - The author's statement that the browser tests pass is not verified.
- I changed nothing in the repository.

RECORD: inaccurate (decision 4 says a revocation that fails after its dialog was closed is written on the page, but the note is lost when the session's answer rebuilds the console for another tenant or sends it to sign in, and is not written while another revocation's dialog is open; the ADR note and the spec comment explain the idle-window flake by the 30 s request limit, which the test's clock probably does not move; decision 6 and T-43 do not say that giving focus back counts as input)
VERDICT: no high or medium defects
