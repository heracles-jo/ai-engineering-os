<!-- 새 문맥의 Claude reviewer의 보고서를 그대로 옮긴 것이다. 저장소 밖의 경로만 지웠고 link는 글로 바꿨다. -->
**Sixth-round review of P1-004A, HEAD `9d8e276` — independent, read-only**

No high or medium defect in the product code or the record. The record has one misstatement about a reviewer's verdict and three smoke figures with no archived output behind them; I rate both low.

## Conditions and checks

The worktree was clean at `9d8e276` when I started and when I finished. I changed nothing in the repository. I judged a `git archive` export at `<scratch>/p1004a-head-9d8e276`; mutations and my probe ran only in scratchpad copies. `199bfac..9d8e276` touches no Go, SQL, contract or build file, so the checks below also cover `199bfac`.

| Check (on the export of `9d8e276`) | Result |
|---|---|
| `go build ./...`, `go vet ./...`, `go vet -tags integration ./...` | clean |
| `go test ./internal/events/... ./internal/controlplane/ ./api/ -count=1` | all `ok` |
| `go test -race ./internal/events/ ./internal/controlplane/ -count=3` | `ok`, no race |
| `gofmt -l cmd internal api` | nothing listed |
| `python3 scripts/validate_bundle.py` | PASS; 21 NOT_RUN, 8 PARTIAL, 1 PASSED |
| Six timing tests, race binary, 30 copies at once × 5 runs | 30 of 30 passed |
| Same, 120 copies at once × 3 runs | 120 of 120 passed |

## A. The rebase

- **The six patches are the same.**
  - `git range-diff` shows `=` six times.
  - `git patch-id --stable` is equal for each old/new pair.
  - Each new commit's parent is the previous new commit, starting from `ffd1b29`.
  - For every pair, the tree difference between old and new equals the difference between `ac5f9d1` and `ffd1b29`.
- **Nothing on main interacts.** `ffd1b29` differs from `ac5f9d1` in 22 files under `context/`, `docs/` and `prompts/`: no code, migration or contract. None of them is a file the six commits touch.
- **Not a force push, as far as local refs show.** The local reflog of `origin/agent/P1-004A-1` has one entry, a push at `199bfac`. `9d8e276` is one commit ahead of it.
- `3afd598` (now `199bfac`) is a commit I had not read before this round; section B covers it.

## B. `aa58f8d..199bfac`

- **B-1 (no keepalive when a look follows a read): resolved.**
  - A good look sets `owed` (`internal/controlplane/events.go:223`), a successful write clears it (`:313`), and a keepalive is written when the replay loop ends with it set (`:397-405`).
  - My probe (keepalive 100 ms, reads 30 ms, a hidden event every 35 ms, 3 s) now shows 27 keepalives in 30 intervals, longest silence about 117 ms. On `2027ca0` it showed 0.
  - `TestALookAfterAReadIsFollowedByAKeepalive` (`events_test.go:1100`) fails when the block is disabled.
- **B-2 (timing tests): resolved in practice.**
  - The two tests now measure when looks begin (`events_test.go:1027`, `:1065`). The first accepts the slower-still run that ends in 401.
  - `stream.next` has an overall bound (`:300`), and the look limit is pinned to 5 s (`:1261`).
  - One theoretical flake remains: the new keepalive test fails if opening the stream stalls for 300 ms or more. I saw none in 510 runs.
- **D-1 (keepalive cadence in the contract): resolved by the code.** The contract text is unchanged and is true again.
- **D-2 (the ADR's fourth-round record): resolved** (`docs/adr/ADR-019.md:168`).
- **D-3 (decision 8 omitted the new look): resolved** (`ADR-019.md:108`, `:110`).
- **Other reviewer's lows.** The removal test waits 1 s (`events_integration_test.go:525`) and its remaining weakness is recorded (`ADR-019.md:180`).

New defects: none.

- **`owed` and unwanted keepalives.**
  - No keepalive between a `resync` and events: the `resync` write clears the flag.
  - Not twice in a row: the idle path's own keepalive clears it. With the clear removed, an existing test fails.
  - Not after the stream is told to stop: every write goes through `send`, which refuses once the stream has ended.
- **Missed keepalive.** Every good look is followed by a write or ends the stream.
- **Data race.** `owed` is read and written only by the handler goroutine. The stop goroutine touches only `ended` and `inWrite`, under the mutex. `-race` is clean.

## C. `199bfac..9d8e276` (the record)

**Supported by the reports and outputs:**

- **Round table.** All ten verdicts and the counts in `context/evidence/P1-004A/README.md:71-77` match the archived reports, mine and the other reviewer's.
- **My five reports are copied faithfully.** I compared each with what I wrote, taken from my own transcript. The only differences are the header comment, scratch paths replaced by `<scratch>` (three reports), and a final newline.
- **Numbers from outputs.**
  - Integration: 17 packages `ok`; with `-race`: 18.
  - `make contract-breaking`: "No breaking changes".
  - `make check`: 21/8/1, which I reproduced with the validator.
  - Mutations: 38 killed plus 2 rerun for 40, and 36 on the database side. The README says so honestly.
  - Smoke: the stream still open after 36 s; logout closed the stream in 8 s; the ninth stream got 429; `serve exit=1 after 15 s` with both waiting requests cut off; 1 warning, 2 errors; `SMOKE PASSED`.
- **AT-023 PARTIAL is fair.** `docs/P1_PLAN.md:62` already says P1 can only prove part of it. `evals/CASES.json` states the remainder (browser replay, task and approval events, the UI) and says `verified_by: self`.
- **No approval is claimed for P1-004A.** ADR-019 is "proposed", the task is IN_REVIEW, and the files say the agent does not merge.
- **Independence is stated correctly.** The README says only the two reviews are independent verification, and that neither reviewer ran integration tests or the smoke. It also records my fourth-round miss and the author's two process errors.
- **No secrets or local paths.** No `/Users/…` or temp path, no key block, no token-shaped string, no cookie or passphrase value in the new or changed files. UUIDs in the smoke output are masked. This is a pattern search; I did not run gitleaks.

**Not supported, or inaccurate (all low):**

1. **Misdated verdict — `README.md:80`.** It says the first-round high was judged resolved in round three. The archived round-three report says "Partly resolved — stale authorization during replay" (`codex_review_3.md:6`). "Resolved" comes in round four (`codex_review_4.md:6`, `:31`), and the startup remainder in round five. The final state is as the README says: no high or medium open at round five. Low, because it misdates a verdict that did happen, not claims one that never did. The sentence should read: partly in rounds two and three, resolved in round four.
2. **Three smoke figures without an archived output — `README.md:54`.** The requests cut "after 10.5 s with 503, `context canceled`", a second run ending at 10 s, and the `4c06c91` binary still running after 40 s are not in `smoke_local.txt` or any other file there. The file has only the 15-second run. I cannot say these runs did not happen; there is no output for them. Low.
3. **"Reviews finished" — `docs/P1_PLAN.md:119`.** This was written before the closing read of `199bfac`. `README.md:83` and `context/HANDOFF.md:13` state it precisely (five rounds, closing read pending). Low wording.
4. **Nits.**
   - `README.md:19` says "both tables" are FORCE; there are three.
   - `README.md:58` says I received only the repository and the instructions. My environment also loaded a short auto-memory index of process notes; it had no bearing on any verdict.
   - `context/HANDOFF.md:107` says the old stream closes "within 15 seconds" after a tenant switch; decision 7 allows a write and a read in progress on top.

## D. Whole change `origin/main..9d8e276`

No high or medium finding of mine from any round is open, and this range introduces none. My only reported medium (round three) was closed in `c2221ee`. The medium I missed in round four was closed in `2027ca0`; the record states that miss correctly.

Open lows: C items 1–4 above; round-two B3 (owner policy role untested, recorded); no Go test for the shutdown cut (recorded); the accepted limits 1–19.

## Could not be checked

- No integration test, smoke or full mutation run; those results are the author's only, as the README says.
- Anything on GitHub: that PR #21 exists, who merged PR #20, CI run 50625675193. The local commit `ffd1b29` has a GitHub committer time of 12:33 UTC, which agrees with the record.
- The gitleaks results and the other reviewer's model name.

READ: 9d8e276d8ec50b6d3ced7aeea14a94b7742cea38
RECORD: inaccurate (README.md:80 says the first-round high was judged resolved in round three, but the archived report says partly resolved then and resolved in round four; README.md:54 quotes three smoke figures that have no archived output; both low)
VERDICT: PASS (no high or medium defects)
