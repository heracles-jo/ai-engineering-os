# Independent review — P1-004A / OPS-003

**Commit** `ff9fba8` · Parents `7d3a2c9`, `a6b2c85` · Merge base `ffd1b29`

**Result** — No open high or medium defects. Three low-severity documentation findings remain on main. One inherited test defect surfaced during CI and was subsequently fixed.

Applicable policies include POL-023, POL-021, POL-019, POL-020, POL-016 and POL-030.

## 1. Open findings

### LOW-1 — Inaccurate description of the automatic merge

**File** `context/HANDOFF.md:4`

The handoff says the automatic merge result matched the working files. An independent reconstruction produces four conflict regions across three files.

| File | Conflicts |
|---|---:|
| `context/HANDOFF.md` | 1 |
| `context/PROJECT_STATUS.md` | 1 |
| `docs/security/THREAT_MODEL.md` | 2 |

The committed resolutions are substantively correct. The wording obscures the distinction between Git's automatic result and the resolved files. I could not verify the intermediate working directory at handoff.

**Reproduction**

```bash
git merge-tree --trivial-merge ffd1b29 7d3a2c9 a6b2c85
```

**Follow-up on main:** Describe the four conflict resolutions explicitly.

### LOW-2 — Contradictory OPS-003 approval status

**Files** `context/HANDOFF.md:9,45`, `context/ACTIVE_TASKS.yaml:394-408`

The current-status section still identifies OPS-003 as `IN_REVIEW` and says approval is outstanding. The same handoff later identifies it as `DONE`. The task record also retains prospective approval language.

I verified the [explicit approval record on PR #22](https://github.com/heracles-jo/ai-engineering-os/pull/22#issuecomment-7898934021), covering ADR-022 decisions 7 and 8 and merge of `7e5f34f`. The PR was merged as `a6b2c85`.

**Reproduction**

```bash
git show ff9fba8:context/HANDOFF.md | grep -n OPS-003
git show ff9fba8:context/ACTIVE_TASKS.yaml | sed -n '392,409p'
```

**Follow-up on main:** Reconcile the current-status text with the recorded approval and completed merge.

### LOW-3 — Stale task and branch metadata

**Files** `context/ACTIVE_TASKS.yaml:3,435,444`, `context/HANDOFF.md:5,19,119`

The task register retains the update date `2026-12-20`, the original P1-004A base `ffd1b29`, and P1-004D as `TODO`. The new handoff correctly identifies the already-existing stacked PR #23, while the older instructions still describe starting it.

The original branch point is historically valid. It should be distinguished from the integrated main commit.

**Reproduction**

```bash
git merge-base ff9fba8 a6b2c85
git merge-base 7d3a2c9 c51b2dd
git show c51b2dd:context/ACTIVE_TASKS.yaml |
  grep -A4 '"id": "P1-004D"'
```

The results are `a6b2c85`, `7d3a2c9`, and `IN_REVIEW`, respectively.

**Follow-up on main:** Refresh the task metadata and distinguish historical branch information from current state.

## 2. CI defect subsequently closed

### MEDIUM — CLOSED — SSE test can panic before the first store read

**File** `internal/controlplane/events_test.go:731-737` at `ff9fba8`

The [Linux job for ff9fba8](https://github.com/heracles-jo/ai-engineering-os/actions/runs/50710019696/job/156478194286) failed with:

```text
--- FAIL: TestWhatARoleMayBeToldIsDecidedFromTheSession
panic: runtime error: index out of range [-1]
internal/controlplane/events_test.go:737
```

The handler flushes the initial `ready` frame before reading the store (`internal/controlplane/events.go:329-346`). Consequently, `st.next()` can return while `asked()` is still empty. The test immediately indexes `asked[len(asked)-1]`.

**Reproduction** at `ff9fba8`, timing-dependent:

```bash
go test ./internal/controlplane \
  -run '^TestWhatARoleMayBeToldIsDecidedFromTheSession$' \
  -count=1000
```

This defect was inherited unchanged from `7d3a2c9`. The self-hosted Linux execution exposed it.

I inspected the subsequent `bc0c72f` fix. It waits for an initial member read and then an administrator read, checking the slice length before indexing. Both subsequent PR CI and main CI passed. **No further fix is required on main for this finding.**

## 3. Independent merge reconstruction

I reconstructed the three-way merge in memory using Git blob IDs, `git merge-file --object-id -p`, and recursive tree hashing. I also computed a second baseline using `--union` to distinguish conflict preservation from additional edits.

| Comparison | Result |
|---|---|
| Reconstructed union tree | `563a313d50f76685329b1909aaf22b13a485d2be` |
| Actual merge tree | `ed230bd988f8b75dbea51fa8cd9a00ed9f991802` |
| Paths in each tree | 406 |
| Files differing from union | 4 |
| Unexpected code or mode differences | 0 |

The four additional changes are:

| File | Assessment |
|---|---|
| `context/ACTIVE_TASKS.yaml` | OPS-003 completion and CI record justified. Stale metadata remains. |
| `context/HANDOFF.md` | Handoff, approval status and main revision updates justified. LOW-1 through LOW-3 apply. |
| `context/PROJECT_STATUS.md` | Correctly preserves both histories and replaces an obsolete next-step instruction. |
| `docs/adr/ADR-022.md` | Approval status change is supported by PR #22's explicit approval record. |

The threat model exactly matches the reconstructed union. T-41, T-44 and risks 43–49 and 55–57 are preserved without duplication.

I found no lost or duplicated product code, tests, migrations, contracts, workflow steps or evidence files. All 25 P1-004A evidence files and 24 OPS-003 evidence files match their originating parent byte-for-byte.

The merge topology complies with ADR-018's instruction to update an already-pushed branch using a merge commit.

## 4. Workflow and verification

The workflow and scripts match `a6b2c85` exactly. The Makefile matches both parents.

- Linux retains `make check`, `make test-integration` and PR-only `make contract-breaking`.
- macOS retains PR-only `make go-check`.
- Runner labels, action SHA pins, permissions, concurrency, timeout settings, uncached Go tests, PostgreSQL lifecycle and cleanup remain intact.
- The Go package patterns include the new event packages. The REST compatibility filter includes `/v1/events` on both sides of the comparison.
- The failed Linux run correctly blocked subsequent checks and still executed cleanup.

### Commands executed locally

| Check | Result |
|---|---|
| `git diff --check` against both parents | PASS |
| Independent three-way reconstruction and tree comparison | PASS |
| `make docs-check` | PASS — 30 policies, 30 trace rows, 30 cases |
| `make fmt-check` and original SSE test formatting | PASS |
| `bash -n` on all three shell scripts | PASS |
| `scripts/ci-preflight.sh` | PASS |
| `buf format --diff --exit-code`, `buf lint`, `buf build` | PASS |
| `vacuum lint` with repository rules | PASS |
| Workflow validator mutations for hosted runners and ignored failures | Both rejected |
| Gitleaks on both parent-to-merge diffs | No leaks found |
| `make -n check test-integration contract-breaking` | Expected commands confirmed |

### GitHub Actions evidence independently verified

| Commit | Run | Result |
|---|---|---|
| `7e5f34f` | [50706914783](https://github.com/heracles-jo/ai-engineering-os/actions/runs/50706914783) | Both jobs passed |
| `a6b2c85` | [50709692992](https://github.com/heracles-jo/ai-engineering-os/actions/runs/50709692992) | Main passed |
| `ff9fba8` | [50710019696](https://github.com/heracles-jo/ai-engineering-os/actions/runs/50710019696) | Linux failed, macOS passed |
| `bc0c72f` | [50713729446](https://github.com/heracles-jo/ai-engineering-os/actions/runs/50713729446) | Both jobs passed |
| `e996a77` | [50736924527](https://github.com/heracles-jo/ai-engineering-os/actions/runs/50736924527) | Main passed |

I also confirmed that `bc0c72f` and `e996a77` have identical Git trees.

## 5. Limitations and next steps

The read-only sandbox prevented creation of a disposable clone, and escalation requests failed. I therefore could not independently rerun the complete Go suite, Docker integration tests or full web build locally. I inspected the corresponding GitHub Actions job logs directly.

I could not independently verify the intermediate handoff filesystem, provider quota exhaustion, or physical runner configuration. This review does not retroactively establish compliance with the two-reviewer requirement.

AT-023 appropriately remains `PARTIAL`. Browser replay acceptance belongs to P1-004D.

A small documentation follow-up on main should address LOW-1 through LOW-3. No product-code rollback or workflow change is warranted by this review.

The supplied worktree remains clean at `bc0c72f`. No files were modified.

**Verdict: PASS** — no high or medium defects remain open.