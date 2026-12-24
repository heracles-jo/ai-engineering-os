# OPS-012 증거 — Phase 전환의 사전 조건부 승인 (ADR-038, 소유자 지시 31)

- Task: OPS-012 · branch `agent/OPS-012-1` · base: main `cb37a8b` · 날짜: 2026-12-24
- 명세: 소유자 지시 31 ([원문](../../audits/2026-12-24_OWNER_INSTRUCTION_31.md)) · 결정: [ADR-038](../../../docs/adr/ADR-038.md)
- 문서 변경뿐이다. 제품 code, migration, workflow, 검증 script, `Makefile`, 정책 registry, 헌법은 바꾸지 않았다.
- **이 문서는 구현한 agent(Claude Code)의 기록이다. 독립 리뷰가 아니다.** 독립 리뷰 둘(Codex CLI, 새 문맥의 reviewer)과 PR의 CI는 아직 없다: 그 결과는 PR과 `context/ACTIVE_TASKS.yaml`의 OPS-012 `delivery`에 적는다.
- **P1 gate는 이 변경으로 통과되지 않는다.** P1-GATE는 `BLOCKED` 그대로이고 P2에 들어가지 않았다.

## 이 directory의 파일

| 파일 | 무엇인가 |
|---|---|
| [survey.md](survey.md) | 수동 Phase 전환을 말하거나 그것에 기대는 문장의 조사: 자리(main `cb37a8b`의 행), 문장, 한 일, 까닭 |
| `raw_search.sh`, [raw_matches_main_cb37a8b.txt](raw_matches_main_cb37a8b.txt) | 조사의 넓은 검색과 그 출력(248줄) |
| `named_docs_search.sh`, [named_docs_matches_main_cb37a8b.txt](named_docs_matches_main_cb37a8b.txt) | 지시 31 §7이 이름을 든 문서의 둘째 검색과 그 출력(136줄) |
| `check_survey.py`, [check_survey_output.txt](check_survey_output.txt) | 넓은 검색의 모든 줄이 survey.md의 표에 들어 있는지 |
| `check_phrases.py`, `phrases.json`, `allow.json`, `canonical.json`, [check_phrases_output.txt](check_phrases_output.txt) | 낡은 표현이 이력의 주나 기록 밖에 남았는지, 조건 목록이 한 곳에만 있는지 |

네 script는 읽기만 한다. gate가 아니다: CI가 돌리지 않고 `scripts/`에 두지 않았다(검증 script를 더하는 것은 gate 자체의 변경이다).

## 조사의 요약

[survey.md](survey.md)의 "수"와 같다.

| | 자리 |
|---|---|
| 넓은 검색이 낸 줄 (main `cb37a8b`) | 248 (파일 77개) |
| 읽어서 더 찾은 자리 | 3 (`docs/ROADMAP.md` 68행, `docs/DEVELOPMENT_TRANSITION.md` 74행, `prompts/phases/P4.md` 24행) |
| 고침 | 23 |
| 주 (문장은 그대로) | 주 21개가 덮는 71줄 |
| 둠 — 수동 전환을 말하지만 이력, 원문 기록, 여섯 전환 밖 | 25줄과 directory 둘(`context/audits/` 31줄, `context/evidence/` 19줄) |
| 둠 — 검색에 걸렸지만 수동 전환을 말하지 않는다 | 82 |

조건의 목록(전환의 열세 가지, P3→P4의 열두 가지)은 `docs/adr/ADR-038.md`의 결정 2와 결정 5에만 있다. AGENTS.md와 다른 문서는 그곳을 가리킨다. 소유자의 원문(`context/audits/2026-12-24_OWNER_INSTRUCTION_31.md`)에는 원문으로 한 번 있다.

## 점검 도구의 출력

`python3 context/evidence/OPS-012/check_survey.py` (exit 0):

```text
wide search: 248 lines in 77 files
survey.md: 201 places by line, 3 directories (context/audits/, context/evidence/, prompts/roles/) covering 50 lines
lines of the wide search that survey.md does not account for: 0
places in survey.md that the wide search did not find (found by reading): 3
  docs/DEVELOPMENT_TRANSITION.md:74
  docs/ROADMAP.md:68
  prompts/phases/P4.md:24
```

`python3 context/evidence/OPS-012/check_phrases.py -v` (exit 0. 전체 출력은 [check_phrases_output.txt](check_phrases_output.txt)):

```text
lines that match: 100
  same line names ADR-038 (history or dated note): 43
  covered by allow.json: 57
  REMAINS: 0
…
PASS: REMAINS 0, lists not in one place 0
```

- 낡은 표현 열두 가지(`phrases.json`)에 맞는 100줄 가운데 43줄은 같은 줄에 ADR-038을 적은 이력의 주이고, 57줄은 `allow.json`의 열아홉 항목이 까닭과 함께 덮는다(기준 문서 9줄, P1 gate 보고서 20줄, 날짜가 있는 기록, 원문 기록, P0, P7 뒤의 release 등). 남은 것은 0이다.
- `allow.json`의 항목 가운데 "주가 있어서 둔다"는 것은 그 주가 파일에 실제로 있을 때만 통한다(`file_must_contain`): P1 gate 보고서의 주, HANDOFF의 두 기록, PROJECT_STATUS의 OPS-012 줄, ROADMAP 명세의 운영 기준 줄.
- 점검이 실제로 잡는지: 작업 tree에 낡은 문장 하나와 조건 목록의 한 줄을 적은 임시 파일(`docs/zz_ops012_probe.md`)을 두고 돌렸다. 결과는 `docs/zz_ops012_probe.md:1 [human-gate,transition-is-human]`, `BAD  필수 PR이 실제로 merge되었다 -> docs/adr/ADR-038.md x1, docs/zz_ops012_probe.md x1`, `FAIL: REMAINS 1, lists not in one place 1`이었다. 파일을 지우고 다시 돌려 PASS를 확인했다. 그 파일은 commit에 없다.
- 이 점검이 보지 못하는 것: `phrases.json`에 없는 말로 쓴 수동 전환의 문장, 그리고 같은 줄에 ADR-038을 적었지만 내용이 틀린 주. 앞의 것은 survey.md의 조사가, 뒤의 것은 독립 리뷰가 본다.

## 실행한 명령과 결과

내용을 담은 commit `acd3655`의 깨끗한 worktree에서 실행했다(macOS, 개발 장비). 그 뒤의 commit은 이 절과 저장한 출력의 줄 끝 공백, OPS-012의 `delivery`만 바꾼다: 마지막 commit에서의 실행과 PR의 CI는 PR에 적는다.

| 명령 | 결과 |
|---|---|
| `python3 scripts/validate_bundle.py` | exit 0(`make check` 안에서 `acd3655`로 실행되었고, commit 직전의 같은 내용에서 따로도 실행했다). `PASS: 30 policies / 30 trace rows / 30 acceptance cases, all specs present; 8 phases; structured document parse and API references. Acceptance status: 18 NOT_RUN, 11 PARTIAL, 1 PASSED.` |
| `mise exec -- make docs-check` | exit 0(같다: `make check` 안에서, 그리고 commit 직전에 따로). 위 검사와 `scripts/test_pr_audit.py`: `Ran 66 tests … OK`(출력의 `pr-audit: … nothing can be concluded` 줄들은 그 test가 일부러 만든 실패 입력이다) |
| `mise exec -- make check` | exit 0 (2026-12-24T02:46:55Z–02:49:28Z, Go test는 대부분 cache). web: lint, `Tests 77 passed (77)`, build. Go: fmt-check, vet, test(`ok` 23 package, 실패 없음), build, linux build. docs-check(위). compose-check: `Ran 67 tests … OK`. contract-check: `buf` generate·format·lint·build, `go test ./api/...` |
| `python3 -c 'import json;json.load(open("context/ACTIVE_TASKS.yaml"))'` | exit 0 |
| `python3 context/evidence/OPS-012/check_phrases.py -v` | exit 0, `PASS: REMAINS 0, lists not in one place 0` |
| `python3 context/evidence/OPS-012/check_survey.py` | exit 0, 넓은 검색 248줄 가운데 표에 없는 것 0 |
| `git diff --check origin/main..HEAD` | **`acd3655`에서는 exit 2였다**: 저장한 출력 셋(`raw_matches_main_cb37a8b.txt`, `named_docs_matches_main_cb37a8b.txt`, `check_phrases_output.txt`)의 열일곱 줄에 줄 끝 공백이 있었다(240자에서 자른 자리가 공백이거나, 끝이 공백인 정규식을 그대로 찍었다). 다음 commit에서 두 검색 script가 줄 끝 공백을 지우고 점검이 정규식을 `/…/` 사이에 찍게 고쳐 출력을 다시 만들었다. 문서와 정책 파일에는 없었다 |
| 추가된 줄의 비공개 정보 검사 (`git diff origin/main..HEAD`의 `+` 줄에서 IP 주소, home directory 경로, 임시 directory 경로, e-mail 주소, 계정 이름, 장비 이름, ssh 명령) | 걸린 줄 0 |
| `cmp`로 지시 28–31의 네 파일을 받은 파일과 비교 | 넷 다 byte가 같다 |
| AGENTS.md의 금지 문장(`- 금지 그대로: 자기 변경의 승인, … 이 지침을 바꿔 자기 권한을 넓히는 것.`)이 main과 HEAD에 한 번씩 있는가 | 있다(1, 1). main의 13–20행(자율 진행부터 전달 상태까지)은 HEAD에 그대로 있다. `git diff -U0 origin/main -- AGENTS.md`의 hunk는 3 |
| ACTIVE_TASKS에서 바뀐 기존 task 기록 | P1-GATE 하나, 바뀐 key는 `acceptance`와 `note`. `status`는 `BLOCKED`. 맨 위의 `phase`·`gate` 기록은 main과 같다. 새 기록은 OPS-012 하나 |
| `git diff origin/main..HEAD --name-only`에 `.github/`, `scripts/`, `Makefile`, `policies/`, `db/`, `internal/`, `cmd/`, `web/`, `api/`, 헌법, `evals/`, `docs/TRACEABILITY.csv`, GEMINI.md가 있는가 | 없다 |
| `git status --short` | 빈 출력 |

실행하지 않은 것: `make test-integration`, `make test-compose`, e2e(문서 변경이라 닿지 않는다. PR의 CI가 돌린다), 독립 리뷰.

### 열려 있는 PR #48과의 병합 (읽기만 했다)

`git merge-tree --write-tree --name-only HEAD origin/agent/OPS-009-1`(`acd3655`와 `880a61b`, 공통 조상 `cb37a8b`): 충돌은 AGENTS.md와 `context/PROJECT_STATUS.md` 둘이다. 나머지(CLAUDE.md, `prompts/MASTER_PROMPT.md`, `docs/ROADMAP.md`, `docs/SELF_DEVELOPMENT_RUNBOOK.md`, `docs/TASK_CATALOG.md`, `context/HANDOFF.md`, `context/ACTIVE_TASKS.yaml`)는 저절로 합쳐지고, 합쳐진 `context/ACTIVE_TASKS.yaml`은 JSON으로 읽힌다(task 60개).

PR #48이 더하는 글에는 지시 31 전의 규칙을 적은 문장이 있다(`phrases.json`으로 그 PR의 더한 줄을 보았다): ADR-036의 두 곳("Phase 전환이 사람의 승인이라는 것은 그대로다(AGENTS.md)", 대조표의 AGENTS.md "다음 Phase 진입은 사람 gate 승인" 행), `context/BACKLOG.yaml`의 몇 항목("P4 진입 자체는 소유자의 Phase 승인이다", "P4 진입의 승인은 사람 gate다", 활성화 조건 "P1 gate 승인 때"), 2026-12-23 backlog 감사 기록과 그 PR의 증거. 이 변경의 범위 밖이다(main에 없는 파일). 두 PR이 다 들어간 뒤에 ADR-036에 날짜가 있는 주를 달고 BL-102와 그 항목들을 갱신해야 새 규칙과 어긋나는 문장이 남지 않는다(ADR-038 한계 9).

## ADR-035 결정 2의 자체 점검

리뷰를 요청하기 전에 구현한 agent가 본 것이다. 독립 리뷰를 대신하지 않는다.

### 1. 수용 기준

| 수용 기준 (ACTIVE_TASKS의 OPS-012, 지시 31의 절) | 어디서 채웠나 |
|---|---|
| §1 여섯 전환의 사전 조건부 승인, 보고 뒤 답을 기다리지 않는다, 지시 19 §8의 인정, BL-102의 결정 | ADR-038 결정 1, "앞선 지시와의 관계". AGENTS.md "Phase 전환". BL-102의 항목은 고치지 않았다: registry가 main에 없다(PR #48) |
| §2 열세 조건, 실제 검증 결과와 독립 검토로 판정, 문서·mock·agent 자신의 판단만으로 통과시키지 않는다 | ADR-038 결정 2(목록은 여기 한 곳), 적용 세부 1–3. AGENTS.md "Phase 전환"은 목록을 다시 적지 않고 가리킨다 |
| §3 채워지지 않았을 때의 자동 복구 | ADR-038 결정 3, 적용 세부 5. AGENTS.md "Phase 전환" |
| §4 backlog와 실장비 검증 | ADR-038 결정 4(지시 30의 1·6·7·8·9항), 적용 세부 4. platform별 검증 상태의 문서는 만들지 않았다(뒤의 task) |
| §5 P3→P4의 열두 조건, 추가 승인 요청 없이 P4-000, 정해지지 않은 정책·권한은 승인된 것이 아니다 | ADR-038 결정 5(목록은 여기 한 곳), 적용 세부 9. AGENTS.md "개발 주체의 전환", 전환 gate 문서 "승인과 그 뒤", ADR-020의 주(C1–C6·C8은 열린 채다) |
| §6 계속 사용자 승인인 아홉 가지 | ADR-038 결정 6(아홉 줄), AGENTS.md "Phase 전환"("계속 사용자의 승인인 것": 아홉) |
| §7 조사와 일관된 변경, 이력 보존 | [survey.md](survey.md), `check_phrases.py`의 PASS. 고친 23자리는 모두 그 전의 문장을 따옴표로 남겼다 |
| §8 통과 뒤의 순서와 이어 가기 | ADR-038 결정 8, 적용 세부 6·7 |
| 적용 시점 | ADR-038 "적용 시점", AGENTS.md "Phase 전환"의 마지막 문장 |
| 조건 목록이 한 곳 | `check_phrases.py`의 "condition lists in one place": 여섯 표지가 ADR-038에만, 원문의 네 표지가 원문에만 |
| P1-GATE의 상태를 건드리지 않는다 | `context/ACTIVE_TASKS.yaml`의 P1-GATE `status`는 `BLOCKED`("실행한 명령과 결과"의 확인). gate 보고서에는 날짜가 있는 주 하나 |
| 지시 28–31의 원문 기록 | `context/audits/2026-12-24_OWNER_INSTRUCTION_28.md`–`_31.md`: 받은 파일과 byte가 같다(`cmp`) |

### 2. 정상과 예외 처리

- 정상: 조건이 모두 채워지고 두 reviewer가 통과 → 적용 세부 6의 일곱 단계.
- 채워지지 않음 → 결정 3, 적용 세부 5(`BLOCKED`/`FAILED`로 적고 고쳐서 다시 판정).
- 두 reviewer가 갈림 → 통과가 아니다(한계 2). 고쳐서 닫을 수 없는 갈림은 그 reviewer에게 다시 묻고, 남으면 사용자에게 한 번에 묻는다.
- reviewer의 provider를 쓸 수 없음 → 독립 리뷰가 충족되지 않고 전환도 없다(한계 7, ADR-027 그대로).
- 전환에 사용자의 결정이 필요함 → 조건 13: 그 결정이 답을 받을 때까지 전환하지 않는다. 다음 Phase의 일부 task만 기대는 결정은 그 task만 막는다(적용 세부 3. 이 읽기가 맞는지는 한계 4에 열어 두었다).
- 전환한 뒤에 조건이 채워지지 않았던 것이 드러남 → 적용 세부 8(지시가 적지 않은 경우다).
- 보고에 결정 6에 드는 요청이 섞임 → 그 부분은 답을 기다린다(적용 세부 6, 한계 8).

### 3. 경계

- P0→P1: 여섯 전환에 없다. `prompts/phases/P0.md`를 그대로 두었다(이미 지났다).
- P7 뒤: 사전 승인이 없다(결정 6의 9). `prompts/phases/P7.md`와 `docs/ROADMAP.md` 56행을 그대로 두었다.
- 적용 전(이 변경이 main에 들어가 검증되기 전): 고치기 전의 문장이 규칙이다. P1→P2에는 지시 19 §8의 조건부 승인이 있다(ADR-038 "적용 시점").
- merge와 main CI 사이: main의 글은 이미 새 문장이지만 "검증된 뒤"가 아니다. ADR-038 "적용 시점"과 AGENTS.md "Phase 전환"의 마지막 문장이 그 사이를 적는다.
- "첫 실제 개발 task"와 그 뒤의 task: 적용 세부 3의 조건 13.
- 판정한 commit 뒤에 main이 움직임: 적용 세부 2(gate 기록 밖의 commit이면 닿는 조건을 다시 확인).

### 4. 동시성

- 두 세션이 같은 gate를 다룸: 적용 세부 7(gate task의 `branch`에서 이어 간다, worktree 하나에 쓰는 쪽 하나).
- 이 변경과 열려 있는 PR #48이 같은 파일을 고친다. scratch에서 파일마다 `git merge-file`로 세 갈래 병합을 해 보았다(base main `cb37a8b`, 저쪽 `origin/agent/OPS-009-1`): AGENTS.md(PR #48이 "금지 그대로" 바로 앞에 한 줄을 더하고 이 변경이 그 줄을 고친다)와 `context/PROJECT_STATUS.md`(둘 다 끝에 줄을 더한다)가 충돌하고, CLAUDE.md, `prompts/MASTER_PROMPT.md`, `docs/ROADMAP.md`, `docs/SELF_DEVELOPMENT_RUNBOOK.md`, `docs/TASK_CATALOG.md`, `context/HANDOFF.md`, `context/ACTIVE_TASKS.yaml`은 충돌하지 않는다. 두 충돌은 양쪽을 다 두면 풀린다. GEMINI.md는 그래서 고치지 않았다(survey.md).
- 진행 중인 P1-003J와 gate 보고서의 작업: 이 변경은 `context/gates/P1_GATE.md`에 두 줄(주 하나와 빈 줄)을 더하고 ACTIVE_TASKS의 P1-GATE에 주를 붙였다. 그 branch들이 같은 줄을 고치면 뒤에 들어가는 쪽이 맞춘다.

### 5. 유실과 중복

- 이력: 고친 자리마다 그 전의 문장이 남아 있다. 승인된 ADR의 문장과 gate 보고서의 문장은 지우지 않았다.
- 중복: 조건의 목록은 한 곳이다. 같은 규칙의 요약은 AGENTS.md "Phase 전환" 하나이고 나머지는 한두 문장으로 가리킨다. 아홉 가지 승인 유지 대상은 ADR-038 결정 6과 AGENTS.md 두 곳에 있다(AGENTS.md가 운영 규칙의 원본이라 그곳에도 적었다): 어긋나면 ADR-038과 원문이 맞다(ADR-038 머리).
- 원문: 지시 28–31의 네 파일은 받은 그대로다.

### 6. 실패 뒤의 복구

- 이 변경을 되돌리기: 문서뿐이고 상태나 data를 바꾸지 않는다. PR의 commit을 되돌리면 그 전의 문장으로 돌아간다. 되돌리는 것도 gate 문서의 변경이라 명시 승인이다.
- 세션이 끊긴 뒤: 적용 세부 7. 기록에 없는 통과는 없는 것이다.
- reviewer 둘이 같이 틀려 전환한 경우: 한계 1, 적용 세부 8.

### 7. 기존 규칙의 회귀 — 구속력이 바뀐 규칙의 목록

**풀린 것은 하나다: gate가 채워진 뒤의 Phase 전환에 그때의 사람 승인이 필요하다는 것.** 그것을 적은 자리 전부:

| 규칙이 적힌 곳 | 그 전 | 지금 |
|---|---|---|
| AGENTS.md 8행 | 다음 Phase 진입은 사람 gate 승인 | 필수 gate 조건이 모두 채워졌을 때만 진입(채워지면 보고하고 답을 기다리지 않는다) |
| AGENTS.md "금지 그대로"의 마지막 문장 | 정책 변경과 Phase 전환은 사람 승인 | 정책 변경은 사람 승인 그대로, Phase 전환은 "Phase 전환" 항목 |
| AGENTS.md "개발 주체의 전환", ADR-020 결정 2·3, 전환 gate 문서 "승인과 그 뒤"의 첫 항목, Multi-AI 개발 정책의 상태 줄, 자체 개발 runbook의 전제와 15단계, task catalog의 P4-000, `docs/ROADMAP.md`의 두 문장, EVOLUTION 명세의 한 구절, `prompts/MASTER_PROMPT.md` 7항, `prompts/phases/P3.md`·`P4.md` | P4 진입은 사용자의 승인 | ADR-038 결정 5의 조건이 모두 채워지면 추가 승인 요청 없이 P4-000 |
| ADR-018 결정 1의 한 문장, 결정 2의 "기존 승인 절차를 유지하는 것" 가운데 "Phase 전환" | 보고하고 사람의 승인을 받는다 | ADR-038(주) |
| `prompts/MASTER_PROMPT.md` 5항, `prompts/phases/P1.md`–`P6.md`의 운영 제한 | 다음 단계는 승인 후, 자동 진입 금지 | 조건이 모두 채워졌을 때만, 답을 기다리지 않고 |
| ROADMAP 명세의 "operator review" | (읽기에 따라) gate마다 사람의 검토와 승인 | gate 결과의 보고. 여섯 전환은 답을 기다리지 않는다(운영 기준 줄) |
| P1-GATE의 수용 기준 "사람 승인", P1 gate 보고서 "빠진 것" 5 | 소유자의 답 | 적용된 뒤에는 조건과 두 reviewer의 통과(주). gate의 판정은 그대로 |

**새로 생겼거나 단단해진 것** (소유자의 글이 정했다):

- gate의 판정은 gate 보고서를 본 독립 reviewer 둘의 통과다(결정 2, 적용 세부 1). 그 전에는 P1 gate 보고서가 스스로 그렇게 했을 뿐 규칙으로 적혀 있지 않았다.
- gate가 채워지지 않았을 때 보고하고 끝내지 않는다(결정 3).
- 필수 gate의 미충족이나 제품 결함을 backlog로 바꿔 통과시키지 않는다(결정 4).
- gate 조건의 완화나 삭제는 사용자의 승인이다(결정 6의 8).
- 통과 뒤의 순서와 이어 가기(결정 8).

**바뀌지 않은 것을 확인한 방법**: `git diff -U0 origin/main -- AGENTS.md`의 hunk는 셋이다(8행, "금지 그대로"의 줄과 그 바로 아래에 더한 한 줄, "개발 주체의 전환"의 한 줄). 자율 진행, 멈추고 확인하는 경우, 묻지 않고 하는 Git 작업, 독립 리뷰, 리뷰의 진행, 조건부 merge, 명시 승인이 필요한 변경, 전달 상태의 줄은 diff에 없다. "금지 그대로"의 금지 일곱("자기 변경의 승인, reviewer 판정의 변경·누락, 필수 리뷰·검증 우회, force push, 보호 규칙 변경, 검증 실패 상태의 merge, 이 지침을 바꿔 자기 권한을 넓히는 것.")은 글자 그대로 남아 있다("실행한 명령과 결과"의 확인). `policies/`, 헌법, `docs/TRACEABILITY.csv`, `evals/CASES.json`, `scripts/`, `.github/`, `Makefile`, code는 diff에 없다.

### 8. 빠진 test와 점검

- 이 규칙을 강제하는 장치는 없다(ADR-038 한계 6). 조건이 채워지지 않은 채로 다음 Phase의 task를 시작하는 것을 막는 검사를 만들지 않았다: 검증 script와 workflow의 추가는 gate 자체의 변경이고 지시가 요구하지 않았다.
- `scripts/validate_bundle.py`는 Phase 전환의 문장을 고정하지 않는다. 고친 문장을 고정하는 test는 없다(`cmd/controlplane/runbook_test.go` 51행이 고정하는 "사람의 승인"은 `docs/runbooks/RECOVERY.md`의 migration 되돌리기이고 건드리지 않았다).
- `check_phrases.py`와 `check_survey.py`는 증거이고 gate가 아니다. 뒤의 PR이 낡은 표현을 다시 들여와도 CI는 막지 않는다.

### 9. 기존 ADR과 계약

- ADR-018(결정 1·2의 Phase 문장만 주로 바뀜, 결정 3과 merge 조건은 그대로), ADR-020(결정 2·3의 P4 승인만 주로 바뀜, C1–C8은 그대로: C6에 "그 승인은 C6의 답이 아니다"를 적었다), ADR-027(그대로), ADR-029(결정 7에 보탬 주, 나머지 그대로), ADR-035(적용 세부의 한 구절에 주, 나머지 그대로).
- POL-029의 글 "Phase gate 미충족 시 다음 단계 착수 금지"와 어긋나지 않는다: 채워지지 않으면 가지 않는다.
- API, schema, protobuf, migration의 계약은 건드리지 않았다.

## 지시의 글로 정해지지 않아 열어 둔 것

ADR-038 "한계" 4·5와 "앞선 지시와의 관계"에 적었다. 요지:

1. 조건 13 "별도 승인이 필요한 선행 결정 완료"의 범위(전환의 전제와 첫 개발 task까지로 읽었다).
2. §5의 조건 12 "ADR-020에서 별도 결정이 필요한 사항 해결"과 전환 gate 문서의 "세 번째 provider의 C2가 열려 있는 것은 전환을 막지 않는다"(일곱 항목 모두의 답으로 읽었다. "쓰지 않는다"도 답이다).
3. 같은 날 앞선 지시 28 §0·§11, 29 §8, 30 9항의 "기존 Phase 전환 승인 정책을 유지한다"와 지시 31(뒤의 글인 지시 31이 Phase 전환의 승인에 관해서 맞다고 읽었다).
4. BL-102가 묶은 결정 가운데 지시 31이 정한 것은 조건부 승인의 인정 하나로 읽었다.

## 하지 않은 것

- push, PR, CI, 독립 리뷰, merge: 이 기록을 쓴 agent의 일이 아니다.
- backlog registry의 BL-102 갱신(registry가 main에 없다), platform별 검증 상태의 문서와 BL-035·BL-047의 재분류(지시 28–30을 반영하는 뒤의 task).
- GEMINI.md의 가리키는 줄(survey.md).
- P1 gate의 재판정.
