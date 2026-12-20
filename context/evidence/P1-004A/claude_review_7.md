<!-- 새 문맥의 Claude reviewer의 보고서를 그대로 옮긴 것이다. 저장소 밖의 경로만 지웠고 link는 글로 바꿨다. -->
# P1-004A review, round seven: closing confirmation of `d6d184d`

No high or medium defect, but the record is not accurate: this commit emptied `context/evidence/P1-004A/smoke_local.txt`, the main smoke output.

## (a) Commit read

`d6d184d52a07cdb14704ab2b9e99cb387154856c`, one commit on top of `9d8e276`. The worktree was clean at that HEAD when I started and when I finished, and I changed nothing in the repository. I judged a `git archive` export in the scratchpad; mutations ran only in scratchpad copies.

## (b) Product code and the contract

- **No product code changed.** `9d8e276..d6d184d` touches 16 files: `context/`, `docs/`, `api/CONTRACTS.md`, one test file (`internal/controlplane/events_test.go`) and `api/openapi/openapi.yaml`. No non-test Go, SQL, proto, `go.mod`, Makefile or script.
- **The OpenAPI change is one description sentence.** `api/openapi/openapi.yaml:1393` now says "comes about every 15 seconds … (later when a read or a look at the session is slow)". No path, parameter, schema, status or media type changed, so the shape is the same.
- **The meaning is weakened to match the code.** The contract no longer promises an exact cadence. No timeout value is stated in the contract, so nothing a client was told to rely on is withdrawn.
- **The binary is unaffected.** The file is not embedded in it (the only `go:embed` is the migrations). `go test ./api/` passes.

## (c) The record

**Finding, low: `context/evidence/P1-004A/smoke_local.txt` is empty at HEAD.**

- **What is wrong.** At HEAD the file is 0 bytes (blob `e69de29`). At `9d8e276` it was 5092 bytes and 121 lines (blob `c049674`). The diff is 0 added, 121 removed. The author's claim "trailing whitespace removed" is wrong: the old file had one trailing space, on line 79, and the commit removed the whole content.
- **What it breaks.**
  - `README.md:35` cites this file for "exit 0, `SMOKE PASSED`".
  - `README.md:41` cites it for steps 1–11.
  - Step 7 says "2 s in this run".
  - Step 10b says "15 s (this output)".
  - `smoke_local_shutdown_log.txt:1` says it is the log of that file's run.
  - Both sixth-round reports cite its lines.
- **Scenario.** A reader of the merged branch opens the linked smoke evidence and finds nothing. If the branch is squash-merged, the only copy of the passing run's output leaves main's history.
- **Why low.** The run did happen: I read its full output at `9d8e276` in round six, including `it listens again: after 2 s` (:87), `serve exit=1 after 15 s` (:110) and `SMOKE PASSED` (:120). This is evidence lost, not a verification claimed that never took place. It is not a wording matter, though, and I would restore the `9d8e276` content (without the trailing space on line 79) before merge.

**Everything else in the record checks out:**

- **Sixth-round row and paragraph (`README.md:77`, `:85-91`).** Both verdicts, "six moved patches identical" and "two places inaccurate (low)" match the closing lines of both archived reports. Each item is attributed to the right reviewer. The paragraph does not list one of the other reviewer's lows (the cadence test's loose lower bound); it is in the archived report and already in ADR-019:180, so this is an omission from a summary, not an error.
- **My C1.** `README.md:80` now reads "partly in rounds two and three, resolved in round four, the startup remainder in round five". Correct.
- **My C2 and step 10b.**
  - `smoke_local_shutdown_log.txt:4` and `:6` show GET `/v1/events` and POST `/v1/auth/logout` both ending 503 after 10484 and 10485 ms; lines 3 and 5 show `context canceled`; line 7 shows the `shutdown` error.
  - `smoke_local_2.txt:110` shows `serve exit=1 after 10 s`, and the run ends `SMOKE PASSED`.
  - `smoke_before_shutdown_fix.txt:111` shows the old binary still running 40 s after SIGTERM, and the run ends `SMOKE FAILED`.
  - The 15-second figure is only in the emptied file.
- **Step 7.** "Retries every second" matches `internal/events/hub.go:129`. The "2 s in this run" is only in the emptied file; the second run shows 1 s (`smoke_local_2.txt:87`), which is consistent with the reworded sentence.
- **My C3.** `docs/P1_PLAN.md:119` now says "after independent review, awaiting approval". Fine.
- **My C4.** "Three tables" (`README.md:19`), the description of what I received (`README.md:58`) and `context/HANDOFF.md:107` ("about 15 seconds, plus a write and a read in progress") are all corrected.
- **My sixth-round report is copied faithfully.** Compared with the text from my own transcript, `claude_review_6.md` differs only in the header comment, one scratch path replaced by `<scratch>`, and a final newline.
- **`make_check_local.txt`.** It shows the two test packages run fresh, not cached, and a build stamped `9d8e276`, which fits a run on the tree before this commit existed. The README's "re-run at the last commit" is slightly loose. The validator gives 21 NOT_RUN, 8 PARTIAL, 1 PASSED, as before.
- **No approval is claimed.** ADR-019 is still "proposed", the task is IN_REVIEW, and the status files say six rounds with no high or medium in rounds five and six, which is true. The README says this closing read is to be recorded on the PR, not in the file.
- **ADR-019.** Decision 8 now says "first message". The sixth-round paragraph (:182-185) lists what was fixed and the two lows left open; both match the reports.
- **Secrets and paths.** A pattern search of the six new or regenerated files found no local path, key block, token-shaped string or cookie value. I did not run gitleaks. `git diff --check` is clean.

## (d) The rewritten test

`TestALookAfterAReadIsFollowedByAKeepalive` (`internal/controlplane/events_test.go:1100-1136`) is sound.

- **How it works.** When the first read starts, it records the number of looks so far plus two as the look to hold. The handler does its looks on its own goroutine in sequence, so that number is fixed whether or not a look happened before the first message.
- **Slow-open path.** I forced it in a scratch copy by making the position read take 350 ms. The test passed with look 4 held and 3 looks counted. This is the case that would have failed before.
- **Load and `-race`.**

  | Run (race binary) | Result |
  |---|---|
  | This test, 30 parallel copies × 5 | 30/30 |
  | This test, 120 parallel copies × 5 | 120/120 |
  | The six timing tests, 120 parallel copies × 3 | 120/120 |
- **It still catches the defect.** With `if owed {` changed to `if owed && false {`, the test fails ("no message within 5s") on both the fast-open and the forced slow-open path. It is the only test in the package that fails under that mutation.
- **Other checks on the export.** `go build ./...`, `go vet ./...` and `go vet -tags integration ./...` are clean; `gofmt -l` lists nothing; `go test ./internal/events/... ./internal/controlplane/ ./api/ -count=1` and `-race -count=3` on the two unit packages pass.

## (e) Whole change `origin/main..d6d184d`

No high or medium finding from any round is open, and this commit introduces none. Product code is byte-identical to `199bfac`, so my earlier conclusions stand. The other reviewer's sixth report also says its earlier blocking findings remain closed.

Open lows:

- The emptied `smoke_local.txt` (new in this commit).
- Round-two B3: the owner policy's role is untested (recorded).
- No Go test for the shutdown cut (recorded).
- The two sixth-round lows recorded in ADR-019:185.
- The accepted limits 1–19.

## Could not be checked

- Integration tests, the smoke and the full mutation runs. The three new outputs are the author's; I can only say they agree with the README.
- That the shutdown log comes from the same run as the emptied file. Its two error lines agree with the "errors: 2" I read in that output in round six.
- Anything on GitHub, gitleaks, and the other reviewer's model name.

READ: d6d184d52a07cdb14704ab2b9e99cb387154856c
RECORD: inaccurate (context/evidence/P1-004A/smoke_local.txt is empty at HEAD: the commit removed its 121 lines, not just trailing whitespace, so README.md:35 and :41, the 2 s of step 7 and the 15 s of step 10b point at an output that is no longer archived; low, the run did happen and its output is in 9d8e276; all other sixth-round record items are corrected)
VERDICT: PASS (no high or medium defects)
