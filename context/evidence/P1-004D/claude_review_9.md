<!-- 새 문맥의 Claude reviewer의 보고서를 그대로 옮긴 것이다. 저장소 밖의 경로만 지웠고 link는 글로 바꿨다. -->
# P1-004D independent review, round 9

**Commits reviewed.** `3379b90` (code, tests, ADR-021, threat model) and `efefe62` (records only), with the checkout detached at `efefe62eb220e8723b54f2a0811d7800d2ad780b`. Paths below are relative to the review worktree `<review worktree>`. Nothing TypeScript was executed (`web/node_modules` is absent), so statements about the console's behaviour are from reading.

## A. Round-8 findings

- **N8-1 (trusted-event gate may exclude assistive-technology clicks): resolved.** `web/lib/presence.ts:30-34` counts every `click`, trusted or not; pointer, key and the window's focus still need `isTrusted`. Decision 6 records that my statement about Chromium was from memory and unverified, and limit 16 says no screen reader or voice input was tried.
- **N8-2 (two enumerations and two comments named only a change of tenant): resolved.** Decision 6 exception (나) and limit 7 now name a change of person; the comments at `web/components/events-provider.tsx:47-51` and `:62-67` are corrected.
- **Section C, round-6 summary line and round-6 table last row: not changed, harmless.** ADR-021 lines 210 and 221 read as before; neither affects a severity or an action taken.
- **Section C, "the hidden-tab check catches the mutant": now recorded more carefully.** The round-6 table row says the check passing does not by itself show the event was handled, and that the mutant result is the author's measurement. `context/evidence/P1-004D/mutation_e2e.txt` shows that mutant failing the tenant test; I could not run it.
- **Round-8 RECORD line: resolved** (same change as N8-2).

## B. New findings in `5193e3b..3379b90`

### N9-1 (low, records) — the evidence README links two files that are not in the repository
`context/evidence/P1-004D/README.md` (environment line; the "Playwright clock" row; item 3 of the procedure list); `.gitignore:4`.

**What is wrong.** The README cites `versions.out` and `abort_clock.out` as files beside it. Neither was committed: `.gitignore` line 4 ignores `*.out`, and `git ls-files` shows 28 files in the directory without them.

**Scenario.** A reader following the link for the answer to round 5's question (does Playwright's clock move `AbortSignal.timeout`) finds nothing. The versions of Go, Node, Docker, gitleaks and Chrome Headless Shell in the environment line have no file behind them. The author's claim that every number in the README comes from a file in the directory does not hold for these.

### N9-2 (low, test; narrow) — the sign-in test answers the two superseded questions only with "no session", which is what the cache already holds
`web/e2e/console.spec.ts:268-273`.

**What is wrong.** The test would fail if a superseded answer ended the wait (the note would show, or the button would stop "signing in"). It would pass if a superseded answer were written to the session cache without ending the wait, because writing "no session" over "no session" changes nothing visible.

**Scenario.** A later change makes a given-up question's answer reach the cache. With the answer "none" the page stays at `/login` and the test passes; with the server's real answer (a session) `AuthFrame` would move the page and the test would catch it. Answering one of the two from the server and one with "none" would cover both. I do not know of a current code path that does this; the mark and react-query's cancellation both stand in the way.

### N9-3 (low, records) — the closing check is spoken of in the past tense, and the README does not say where its result is
`context/ACTIVE_TASKS.yaml` (`acceptance_result` of P1-004D); `context/HANDOFF.md`; `context/PROJECT_STATUS.md`; `context/evidence/P1-004D/README.md`.

**What is wrong.**
- The three status files say that eight rounds "and the last check" were done; `ACTIVE_TASKS.yaml` says the last check, written on the pull request, "looked at" the fixes and the records. These were written before this round existed.
- The README's review section stops at round 8. It says "written on the PR" only for CI, not for the result of the check of `3379b90` and `efefe62`. The claim that the README says both does not match the file.

**Scenario.** A reader of the repository alone cannot tell from the evidence index that the code of `3379b90` was reviewed after round 8, or where to find that result.

None of the three states an outcome for this round, so nothing false is claimed about its verdict.

## C. Records of `efefe62`

**Numbers in the README against the outputs beside it: all match.**

| README says | Output file | Found |
|---|---|---|
| `make check` exit 0, vitest 70 tests in 8 files | `make_check_local.txt` | 70 passed (8 files); my count of test cases in `web/lib/*.test.ts` is also 70 |
| Record check 30 / 30 / 30, 21 NOT_RUN · 8 PARTIAL · 1 PASSED | `make_check_local.txt` | same line; `evals/CASES.json` parses and counts the same |
| `make check` after the records, exit 0 | `make_check_records.txt` | differs from the first only in timings |
| Integration exit 0, 18 packages | `test_integration_local.txt` | 18 `ok` lines, PostgreSQL 18.7 |
| Contract-breaking exit 0 | `contract_breaking_local.txt` | "No breaking changes" |
| Race exit 0 | `race_local.txt` | both packages `ok` |
| e2e three times, 13 passed | `test_e2e_1.txt` to `_3.txt` | 13 passed, exit 0, each; test line numbers match the file at `3379b90` |
| Unit mutants 140 of 140 | `mutation_unit.txt` | 140 `KILLED` lines, 0 survived |
| Browser mutants 34 of 34 | `mutation_e2e.txt` | 34 `KILLED` lines, 0 survived |
| `3379b90` is the ninth commit on `7d3a2c9` | — | `git rev-list --count` gives 9 |

The build lines in the outputs carry `Commit=3379b90`. The three gitleaks results have no output file; the README says so.

**My eight reports (`claude_review_1.md` to `_8.md`): faithful.** I diffed each against the report I delivered. The differences are:
- the added first line;
- the worktree path replaced by `<review worktree>`;
- my scratch path replaced by `<scratch>` (rounds 6, 7, 8);
- a final newline;
- one character more than the header announces: `claude_review_1.md:113` has `&gt;` where I wrote `>`.

**Round table and review paragraphs against what I reported: match.**
- Counts per round: 2 medium and 8 low; 6 low; 1 medium and 4 low; then 5, 3, 4, 3 and 2 low.
- Rounds with no high or medium: 2 and 4 to 8.
- The round-3 medium (the stream reopened on every change of doubt) is mine as described.
- I ran the Go build, vet and tests each round; neither reviewer ran TypeScript.
- I did not compare the Codex copies with their originals, and checked the statements about Codex's reports only where they touch mine.

**Status documents against the repository: consistent.**
- `ACTIVE_TASKS.yaml`, `HANDOFF.md` and `PROJECT_STATUS.md` agree with the outputs on every number, and 174 is 140 plus 34.
- The files and Makefile targets they name exist.
- The four new web dependencies are the ones in `web/package.json`.
- The five pages are the routes of the build output.
- "Sign-in does not end the session the browser held" matches the server code.
- I did not query GitHub, so the pull-request numbers and the CI state are unverified.

**`evals/CASES.json` AT-023:** `PARTIAL`, `verified_by: self`. The "remaining" text matches the replay test (`web/e2e/console.spec.ts:333-402`): three events in order after the cut, no gap or resync line.

**Secrets and local paths in the new files:** none found. I searched the whole `efefe62` diff for home, temp and scratch paths, for key/value patterns of passphrase, token, cookie and key, and for long opaque strings. Paths in the outputs are already replaced by `<worktree>`.

**Records of `3379b90`: match the code.**
- ADR-021 decisions 4 and 6, limits 7, 13 and 16, and the round-8 table. The round-8 table gives my two findings as low and notes that I marked N8-1 unverified.
- THREAT_MODEL T-42 and T-43. Every test they cite exists (e2e count still 13).

## Areas checked, nothing found

- **Giving up the revocation during render (`web/app/(console)/workers/page.tsx:319`).**
  - No loop: the condition is false after the state is cleared.
  - React restarts the render before any child sees the old target, so no render with stale props is committed.
  - A failure the dialog was showing moves to the page note, as before.
  - The dialog is still closed by its layout effect, and its late `close` event finds the target already cleared.
  - Where focus goes is as in round 8.
- **Emptying the input in `finally` (`web/app/login/page.tsx:32`, `web/app/setup/page.tsx:34-35`).**
  - The object is built fresh for each submit and is held only by the mutation's variables; nothing reads `variables`.
  - Mutations do not retry (`web/app/providers.tsx:84`), so no second attempt sends the emptied value. Enabling mutation retry later would.
  - A second submit while the first waits is blocked by the disabled button, and would make its own object anyway.
  - The form's password field still holds what was typed while the page is shown; that is the form, not the mutation.
- **Counting every click.**
  - Nothing in `web/app`, `web/components` or `web/lib` makes a click or dispatches an event.
  - The tests dispatch only `visibilitychange` from a script.
  - The new unit test matches the literal forms `.click(` and `dispatchEvent(` in `.ts` and `.tsx` files of those three directories.
  - It would miss:
    - `.click?.()`, bracket access, and `.call` or `.apply`;
    - a click made by a dependency;
    - code in a new directory or a `.js` file.
  - It is a guard on the obvious forms, and decision 6 describes it as that.
- **The changed browser test.** It fails if a superseded answer ends the wait (see N9-2 for the one form it cannot see). The steps hold each question for about a second against the 8 s limit, and limit 13 now says so. The session, sign-in and Worker routes are removed before the next test.

## What I ran and did not run

**Ran at `efefe62`:**
- `GOFLAGS=-buildvcs=false go build ./...` — exit 0.
- `go vet ./internal/webui/ ./internal/controlplane/ ./cmd/controlplane/` — exit 0.
- `go test -count=1 ./internal/webui/ ./internal/controlplane/` — both `ok` (0.621 s, 7.392 s).
- Greps for the cited test names, counts in the evidence outputs, a JSON parse of `evals/CASES.json`, and diffs of the eight copied reports against my own.
- `git status --short | wc -l` — 0 after everything.

**Did not run:**
- `tsc`, `eslint`, `vitest`, `next build`, Playwright, `make check`, `make test-e2e`, the mutants, gitleaks.
- Anything in a browser or with assistive technology.
- Any query to GitHub.

To compare the copies I extracted my earlier reports from my own session transcript into `<scratch>/orig/`, with two small scripts and two diff copies beside it; all of that is outside the repository.

RECORD: inaccurate (the evidence README cites `versions.out` and `abort_clock.out`, which are not in the repository because `.gitignore` excludes `*.out`; its review section does not say where the result of the closing check is, though the claims say it does)
VERDICT: no high or medium defects
