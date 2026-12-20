# OPS-002 증거 — 복구와 독립 리뷰

- Task: OPS-002 (개발 주체의 전환: Evolutionary Bootstrap과 Multi-AI 개발 정책, [ADR-020](../../../docs/adr/ADR-020.md))
- 이 문서가 적는 것: 닫힌 PR #19의 복구, 복구한 변경의 독립 리뷰, 찾은 것과 처리. 제품 code 변경 없음, 비용 0(리뷰는 사용자가 로그인해 둔 Codex CLI와 이 세션의 subagent).

## 복구

| 확인한 것 | 명령 | 결과 |
|---|---|---|
| PR #19의 상태 | `gh pr list --state all`, `gh api repos/<repo>/issues/19/timeline` | CLOSED, merge되지 않음. timeline: `base_ref_deleted`와 `closed`가 2026-12-20T10:03:58Z, PR #18의 `merged`(10:03:53Z)와 `head_ref_deleted`(10:03:58Z) 직후. base였던 `agent/OPS-001-1`이 지워져 GitHub가 닫았다 |
| 변경이 main에 있는가 | `git merge-base --is-ancestor ac5f9d1 origin/main`, `git cat-file -e origin/main:docs/adr/ADR-020.md` | 없다. `ac5f9d1`은 main의 조상이 아니고 새 문서 넷이 main에 없다 |
| OPS-001의 중복 | `git diff 4b91749 origin/main` | 비어 있다: main(`da0e3fc`)의 tree가 OPS-001 branch의 끝과 같다. 그래서 `ac5f9d1` 하나만 옮기면 OPS-001의 변경은 다시 들어가지 않는다 |
| 옮긴 결과 | `git cherry-pick ac5f9d1`(→ `e63b112`), `git diff ac5f9d1 e63b112` | 충돌 없음, tree가 같다 |
| 옛 branch와 commit | `git branch -r`, `git cat-file -e ac5f9d1` | `origin/agent/OPS-002-1`과 `ac5f9d1`이 그대로 있다 |

PR #19를 다시 쓰지 않은 이유: 그 head에는 squash 전의 OPS-001 commit 둘이 있어 main을 대상으로 하면 OPS-001의 변경이 PR에 다시 나온다. 빼려면 force push가 필요하다. 새 branch `agent/OPS-002-2`와 PR #20을 만들었다.

## 검증

| 명령 | 결과 |
|---|---|
| `mise exec -- make check` (commit마다) | exit 0. validator: 정책 30 / trace 30 / 사례 30, 22 NOT_RUN · 7 PARTIAL · 1 PASSED |
| 바뀐 markdown의 상대 link가 가리키는 파일 | 17개 파일, 없는 것 0. 글로 적힌 경로 가운데 `context/gates/P3_GATE.md`는 P3 gate에서 쓸 파일이다 |
| 건드리지 않은 것 | `git diff origin/main -- policies/ docs/PROJECT_CONSTITUTION.md docs/adr/ADR-002.md docs/adr/ADR-005.md docs/adr/ADR-018.md .github/ GEMINI.md docs/TRACEABILITY.csv evals/ scripts/` → 비어 있다 |
| `gitleaks git --log-opts="origin/main..HEAD"` | no leaks found |
| PR #20의 CI (`gh pr checks 20`) | `5fdc9e2`, `6fcd0c0`, `409866a`: linux amd64, macos arm64 모두 pass. 그 뒤 commit의 결과는 PR의 checks가 적는다: merge의 조건은 PR의 최신 commit에서 돈 CI다(AGENTS.md "운영 방식") |

## 독립 리뷰

reviewer 둘(ADR-018 결정 3). 둘 다 diff, 명세, ADR만 받았고 저장소를 고치지 않았다(읽기 전용).

- **Codex CLI** 0.179.0, model `gpt-6.2-sol`, `codex exec -s read-only`, 사용자가 로그인한 상태 그대로. 보고서: [1차](codex_review_1.md), [2차](codex_review_2.md), [3차](codex_review_3.md), [4차](codex_review_4.md), [5차](codex_review_5.md), [6차](codex_review_6.md), [7차](codex_review_7.md), [8차](codex_review_8.md).
- **새 문맥의 Claude reviewer**: 이 세션의 문맥을 받지 않은 subagent. 받은 것은 review 지시문과 저장소뿐이다. 2차부터는 같은 reviewer가 이어서 보았다.

### 1차 — `origin/main..5fdc9e2`

| reviewer | 판정 | 찾은 것 |
|---|---|---|
| Codex | medium 6, low 3 | TG-10이 전환 보고서를 증거이자 결과로 요구 · P4 runbook에서 ADR-018의 reviewer 둘이 하나로 읽힐 수 있음 · C2의 사람이 지켜보는 실행에 대한 답이 둘 · P3 prompt의 "실제 대체 검증"과 C4의 "승인 전 대체 금지" · TG-07이 P5의 PR/CI 자동화를 당기는 것으로 읽힘 · TG-09에 sandbox와 외부 전송의 증거가 없음 · (low) P2-004의 Gemini 표기, P3-007의 산출물 차이, handoff의 옛 main SHA |
| Claude | medium 2, low 9 | 전환 뒤 독립 리뷰가 둘인지 하나인지, 한 provider 예외가 리뷰 면제로 읽힘 · EVOLUTION 명세에 더한 문장과 C3이 자체 개발의 통제 목록을 말없이 줄임 · (low) OPS-001 DONE과 ADR-018 승인 기록, RUNTIME 인용, TG-10의 순환, gate 증거를 만드는 곳, mock 규칙의 범위, high risk 목록, "최종 승인"의 폭, 그 밖의 표기 |

처리: 전부에 수정을 넣었다(`6fcd0c0`). 어느 것도 C1–C6을 정하지 않게, 두 가지로 읽히던 곳은 보수적인 쪽으로 적었다. 닫혔는지는 reviewer가 정한다: 2차에서 Codex는 자기 아홉 가운데 여섯을 해결, 셋(TG-07, TG-09, P3-007의 역할 prompt)을 부분 해결로 판정했고, Claude reviewer는 medium 둘 가운데 하나를 해결, 하나(C3)를 부분 해결로, low 가운데 OPS-001의 승인 기록을 부분 해결로 판정했다.

### 2차 — `5fdc9e2..6fcd0c0`

| reviewer | 판정 | 찾은 것 |
|---|---|---|
| Codex | medium 7, low 2 | TG-07의 PR을 사람이 열어도 되는지 · TG-09의 sandbox 항목이 거부를 실제로 보이지 않아도 통과 · Codex가 구현한 변경의 첫 reviewer를 문서가 바꿈(ADR-018과 다름) · C2의 한계가 필수가 아닌 provider로도 전환을 막음 · C3의 답 없이 P4-000이 시작될 수 있음 · **C3의 전제가 틀림(SBOM과 scan은 P1-006에 있다)** · TG-09의 보호 규칙 확인이 약해짐 · (low) gate에 역할 prompt가 없음, P1-004A의 상태 기록 |
| Claude | medium 1, low 6 | **C3과 EVOLUTION 문장이 "SBOM·scan은 task가 없다"고 적음(틀렸다: P1-006)** · (low) C3의 답이 없을 때의 기본값이 둘, "범위" 절의 세 가지, 대체를 한 번도 돌리지 않고 통과하는 TG-08, 통제를 만드는 task가 없는 TG-09 항목, C5의 통과 기준, runbook 단계 7의 "다른 provider" |

1차의 수정에 작성한 agent가 넣은 틀린 문장이 있었다: "SBOM과 dependency·license scan은 어느 task에도 없다". TASK_CATALOG와 P5 prompt만 찾아보고 P1 계획과 ADR-009를 보지 않았다. 두 reviewer가 모두 찾았다.

처리(다음 commit): C3과 EVOLUTION 문장을 사실대로 고쳤다(SBOM·scan은 P1-006, artifact 서명은 P5-003, P4-000은 C3의 답이 있어야 시작). TG-07은 Orchestrator의 task가 연 PR만 PASSED의 증거이고 실행은 시험용 저장소에서. TG-09의 sandbox는 거부의 기록을 요구하고 보호 규칙은 다시 "필수 CI와 독립 승인"이며 답이 없으면 BLOCKED. C2의 한계는 필수 provider에만. 그리고 **정하지 않고 사용자에게 넘긴 것 둘을 ADR-020에 더했다**: C7(Codex가 구현한 변경의 첫 reviewer: ADR-018은 Codex CLI라고 적었다), C8(경미한 작업을 한 provider로 한다는 지시와 ADR-018의 독립 리뷰 둘).

### 3차 — `6fcd0c0..409866a`

| reviewer | 판정 | 찾은 것 |
|---|---|---|
| Codex | medium 5, low 2 | 자기 2차의 아홉 가운데 여섯 해결, 셋 부분 해결. 새로: "구현한 provider는 자기 변경의 reviewer가 아니다"가 ADR-018이 허용하는 둘째 reviewer(작성자와 같은 model의 새 문맥)를 막는 것으로 읽힘 · P4-000의 시작 조건이 "답이 있다"만 보고 "답이 요구하는 것이 채워졌다"를 보지 않음 · P1-004A의 상태를 그 branch의 문서로 넘겼는데 그 문서는 옛 상태 · 열린 항목의 수가 여섯과 여덟으로 섞임 · 이 문서가 1차의 처리를 "전부 고쳤다"고 적음 · (low) 전환 보고서의 예가 첫 대체의 시점을 가정, 이 문서의 3차 자리가 자기를 가리킴 |
| Claude | medium 1, low 2 | 자기 2차의 것은 모두 해결. 새로: Codex의 첫째와 같은 것("구현한 provider는 자기 변경의 reviewer가 아니다"가 ADR-018과 runbook에 어긋남) · (low) P3-007이 P1-006의 산출물을 확인한다는 말이 task와 gate에 없음, 빠진 역할 prompt에 Orchestrator가 들어가는지 · (low, context) 열린 항목의 수, 이 문서의 3차 자리와 없는 "CI" 절, 1차 처리의 과장. reviewer가 읽는 동안 작성한 agent가 worktree를 고쳤다: reviewer는 commit의 내용만으로 판정했다고 적었다 |

처리(다음 commit): reviewer 문장을 ADR-018이 정한 것만 적도록 고쳤다(첫 reviewer는 구현한 provider와 다른 공급자의 model, 둘째는 ADR-018 그대로). P4-000의 시작 조건은 "답이 있고 그 답이 요구하는 것이 채워져 있다"이고, EVOLUTION 명세는 그 조건을 전환 gate로 넘긴다. P1-004A의 상태는 사실대로 적었다(local branch, 그 branch의 `context/`는 아직 고치지 않음). 열린 항목의 수를 여덟으로 맞췄다. 위 1차의 처리 문장을 고쳤다. P3-007의 산출물과 TG-10의 증거에 P1-006 산출물의 확인과 Orchestrator prompt를 더했다.

### 4차 — `409866a..eccf906`

| reviewer | 판정 | 찾은 것 |
|---|---|---|
| Codex | medium 3 | 자기 3차까지의 열셋은 모두 해결. 새로: TG-10이 P1-006 산출물을 "확인한 기록"만 요구해 부족이 적혀도 통과로 읽힘 · 대체 규칙("구현과 검토가 같은 provider가 되면 대체가 아니다")이 같은 model의 둘째 reviewer를 허용한 문장과 어긋남 · 이 문서가 마지막 확인의 결과를 PR 본문에만 적는다고 함(ADR-018 결정 3은 PR과 증거 문서 둘 다) |
| Claude | **high·medium 없음**, low 3 | 자기 3차의 것은 모두 해결. (low) Codex의 첫째·셋째와 같은 것 둘, 그리고 P1-004A의 local branch가 옛 OPS-002 commit 위에 있다는 것이 상태 문서에 없음 |

처리(다음 commit): TG-10은 산출물이 요구를 채운다는 확인을 요구하고, 채우지 못하면 `PASSED`가 아니다. 대체 규칙은 첫 reviewer에만 걸린다(둘째는 ADR-018 그대로). P1-004A의 branch를 PR 전에 옮겨야 한다는 것을 적었다. 마지막 확인의 기록은 아래대로다.

### 5차 — `eccf906..37bb6e4`

| reviewer | 판정 | 찾은 것 |
|---|---|---|
| Codex | medium 1, low 1 | 자기 4차의 셋은 모두 해결. 새로: 이 문서가 "마지막 확인을 적는 commit은 다시 리뷰하지 않는다"고 적음. 그 commit이 리뷰가 끝났다는 근거인데 적힌 판정이 맞는지 아무도 보지 않는다 · (low) CI 줄이 CI를 적지 않는 절을 가리킴 |
| Claude | **high·medium 없음**, low 2 | 자기 4차의 셋은 모두 해결. (low) Codex의 둘과 같은 것: 기록만 담은 commit을 아무 reviewer도 읽지 않는다, CI 줄 |

처리(이 commit, 이 directory만 바꾼다): 리뷰하지 않는다는 문장을 뺐다. 아래 "기록의 대조"로 바꿨다. CI 줄은 PR의 checks를 가리킨다.

### 6차 — `37bb6e4..e30ccfe` (이 directory만 바꾼 commit)

| reviewer | 판정 | 찾은 것 |
|---|---|---|
| Codex | medium 1 | 자기 5차의 둘은 해결. 이 문서가 적은 자기 1–5차의 판정은 틀린 줄이 없다. 새로: 끝내는 규칙이 "기록이 맞다"는 답으로 끝난다고 적어, 열린 medium을 정확히 적은 기록도 리뷰 통과로 읽힐 수 있다. 받아들일 수 있는 모양을 적어 주었다(아래 3·4가 그것이다) |
| Claude | **high·medium 없음** | 자기 5차의 둘은 해결. 이 문서가 적은 자기 1–5차의 판정은 틀린 줄이 없다(빠진 것 둘: 2차의 context low 둘, 1차의 한 항목을 2차에서 "거의 해결"로 본 것). `37bb6e4..e30ccfe`는 이 directory만 바꾼다 |

처리(이 commit, 이 directory만 바꾼다): 아래 "기록의 대조" 3을 고치고 4를 더했다. 이 commit은 리뷰의 절차를 적은 글을 바꾸므로 보통의 리뷰 판정을 받는다.

### 7차 — `e30ccfe..e28c1ed` (이 directory만 바꾼 commit)

| reviewer | 판정 | 찾은 것 |
|---|---|---|
| Codex | medium 1 | 자기 6차의 medium은 해결, 6차의 기록은 맞다. 1–6차의 high·medium 가운데 열린 것은 없다. 새로: 아래 4의 마지막 문장이 "결함을 내면 고치고 다시 본다"고만 적어, ADR-018이 한계로 적어도 된다고 한 low까지 닫기를 막는 것으로 읽힐 수 있다 |
| Claude | **high·medium 없음** | 6차의 기록은 맞다. 전체 변경(`origin/main..e28c1ed`)에서 자기가 낸 medium 넷은 모두 닫혔다(high는 낸 적이 없다). `37bb6e4` 뒤로 이 directory 밖은 바뀌지 않았다 |

처리(이 commit, 이 directory만 바꾼다): 아래 4의 마지막 문장을 ADR-018 결정 3의 기준 그대로 적었다(low는 고치거나 한계로 적는다).

### 8차 — `e28c1ed..3cac783` (이 directory만 바꾼 commit)

| reviewer | 판정 | 찾은 것 |
|---|---|---|
| Codex | **high·medium 없음** | 자기 7차의 medium은 해결, 7차의 기록은 맞다. 이 commit이 새로 만든 결함은 없다. 전체 변경(`origin/main..3cac783`)에서 자기 1–7차의 high·medium 가운데 열린 것은 없다 |
| Claude | **high·medium 없음** | 7차의 기록은 맞다. 이 commit이 새로 만든 결함은 없다. 전체 변경에서 자기가 낸 medium 넷은 모두 닫혀 있다. `37bb6e4` 뒤로 이 directory 밖은 바뀌지 않았다 |

두 reviewer가 같은 commit(`3cac783`)에서 high·medium 결함을 내지 않았다. 이 표를 더한 commit은 판정을 옮겨 적기만 한다: 아래 3의 마지막 확인을 받는다.

### 기록의 대조

reviewer가 읽는 commit 안에 그 reviewer의 판정을 적을 수는 없다. 그래서 이렇게 한다.

1. 어느 round의 판정은 다음 commit이 이 문서에 적는다(ADR-018 결정 3: PR과 증거 문서 둘 다). Codex의 보고서는 그대로 옮겨 둔다.
2. 그 commit도 **같은 reviewer 둘이 읽는다**: 변경이 있으면 그 변경을, 그리고 이 문서에 적힌 자기 판정이 자기가 낸 것과 같은지를. 리뷰하지 않는 commit은 없다.
3. **끝내는 조건.** 마지막 commit은 이 directory만 바꾸고 앞 round의 판정을 옮겨 적기만 한다. 그 commit에 대해 두 reviewer가 각각 셋을 확인해야 끝난다: (가) 자기가 본 마지막 commit의 SHA, (나) 그 diff가 앞선 판정을 틀림없이 옮겨 적기만 한다는 것, (다) **열려 있는 high·medium 결함이 없고 그 commit이 새로 만든 것도 없다는 것**. 이 마지막 확인만은 이 문서에 없고 [PR #20](https://github.com/heracles-jo/ai-engineering-os/pull/20)의 본문에 있다(그것까지 적으면 끝나지 않는다). PR 본문은 두 reviewer의 round별 판정과 그 마지막 확인을 적는다.
4. "기록이 맞다"는 답은 리뷰 통과가 아니다: 열린 medium을 정확히 적은 기록은 맞는 기록이지만 통과가 아니다. 리뷰의 절차를 적은 글을 바꾸거나 결함을 만드는 commit은 "옮겨 적기만 한" commit이 아니고 보통의 리뷰 판정을 받는다. 통과의 기준은 ADR-018 결정 3 그대로이고 이 문서는 거기에 더하거나 빼지 않는다: reviewer가 high·medium 결함을 내거나 기록이 틀렸다고 하면 그것을 적고 고친 뒤 **그 reviewer가 고친 diff를 다시 본다**. low는 고치거나 한계로 적는다.

사용자가 merge 전에 확인할 수 있는 것: `git diff 37bb6e4..HEAD --stat`이 `context/evidence/OPS-002/`만 보이는지(`37bb6e4`는 이 directory 밖을 바꾼 마지막 commit이다).

## 한계

- 리뷰한 것은 문서다. 이 문서들이 적는 조건(TG-01–TG-10)은 모두 NOT_RUN이고, 실제 provider로 검증한 것은 없다.
- 두 reviewer 모두 AI다. gate 자체를 바꾸는 PR이므로 사용자의 명시 승인으로만 merge한다(ADR-018 결정 5).
- PR의 timeline과 CI 결과는 GitHub에서 읽은 것이고 git만으로는 확인되지 않는다.
