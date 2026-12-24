# OPS-012 증거 — Phase 전환의 사전 조건부 승인 (ADR-038, 소유자 지시 31)

- Task: OPS-012 · branch `agent/OPS-012-1` · base: main `cb37a8b` · 날짜: 2026-12-24
- 명세: 소유자 지시 31 ([원문](../../audits/2026-12-24_OWNER_INSTRUCTION_31.md)) · 결정: [ADR-038](../../../docs/adr/ADR-038.md)
- 문서 변경뿐이다. 제품 code, migration, workflow, 검증 script, `Makefile`, 정책 registry, 헌법은 바꾸지 않았다.
- **이 문서는 구현한 agent(Claude Code)의 기록이다. 독립 리뷰가 아니다.** PR은 #51이다. 독립 리뷰 1차(둘 다 `d7b2a9f`)는 통과가 아니다: Codex CLI FAIL, 새 문맥의 Claude reviewer FAIL(아래 "독립 리뷰"). 2차(둘 다 `7f7089f`)도 통과가 아니다: Codex CLI FAIL(새 medium 1), 새 문맥의 Claude reviewer PASS(low 3). 그 뒤에 고친 commit의 재리뷰는 아직 없다. (2026-12-24, merge 뒤에 PR #48이 단 주: 앞 문장은 PR #51이 열려 있던 때의 기록이다. 그 뒤 3차(둘 다 `0658bf6`)에서 두 reviewer가 모두 PASS했고 PR #51은 main `05edcbb`로 merge되었다: 아래 "독립 리뷰"의 표, task의 `delivery`, [delivery_check.txt](delivery_check.txt).) 판정은 PR과 `context/ACTIVE_TASKS.yaml`의 OPS-012 `delivery`에도 적는다.
- **P1 gate는 이 변경으로 통과되지 않는다.** P1-GATE는 `BLOCKED` 그대로이고 P2에 들어가지 않았다.

## 이 directory의 파일

| 파일 | 무엇인가 |
|---|---|
| [survey.md](survey.md) | 수동 Phase 전환을 말하거나 그것에 기대는 문장의 조사: 자리(main `cb37a8b`의 행), 문장, 한 일, 까닭 |
| `raw_search.sh`, [raw_matches_main_cb37a8b.txt](raw_matches_main_cb37a8b.txt) | 조사의 넓은 검색과 그 출력(248줄) |
| `named_docs_search.sh`, [named_docs_matches_main_cb37a8b.txt](named_docs_matches_main_cb37a8b.txt) | 지시 31 §7이 이름을 든 문서의 둘째 검색과 그 출력(136줄) |
| `check_survey.py`, [check_survey_output.txt](check_survey_output.txt) | 넓은 검색의 모든 줄이 survey.md의 표에 들어 있는지 |
| `check_phrases.py`, `phrases.json`, `allow.json`, `canonical.json`, [check_phrases_output.txt](check_phrases_output.txt) | 낡은 표현이 이력의 주나 기록 밖에 남았는지, 조건 목록이 한 곳에만 있는지 |
| [delivery_check.txt](delivery_check.txt) | merge 뒤의 기록(2026-12-24, PR #48이 더했다): task의 `delivery`의 `ci`와 `main_verified`가 기대는 것 — PR의 마지막 commit의 CI run, merge 뒤 main의 CI run, 감사 도구(`scripts/pr-audit.py`)의 `MERGED_INTO_MAIN`, 그 뒤에 되돌려지지 않았다는 확인 — 을 다시 돌리고 조회한 명령과 출력. 감사 도구의 출력은 네 줄만 보관했다 |

네 script는 읽기만 한다. gate가 아니다: CI가 돌리지 않고 `scripts/`에 두지 않았다(검증 script를 더하는 것은 gate 자체의 변경이다).

## 조사의 요약

[survey.md](survey.md)의 "수"와 같다.

| | 자리 |
|---|---|
| 넓은 검색이 낸 줄 (main `cb37a8b`) | 248 (파일 77개) |
| 읽어서 더 찾은 자리 | 6. 처음 조사에서 3(`docs/ROADMAP.md` 68행, `docs/DEVELOPMENT_TRANSITION.md` 74행, `prompts/phases/P4.md` 24행), 독립 리뷰 1차에서 3(`docs/DEVELOPMENT_TRANSITION.md` 29행, `prompts/phases/P5.md` 23행, `docs/adr/ADR-020.md` 21행) |
| 고침 | 24 |
| 주 (문장은 그대로) | 주 24개가 덮는 74줄 |
| 둠 — 수동 전환을 말하지만 이력, 원문 기록, 여섯 전환 밖 | 25줄과 directory 둘(`context/audits/` 31줄, `context/evidence/` 19줄) |
| 둠 — 검색에 걸렸지만 수동 전환을 말하지 않는다 | 81 (`docs/adr/ADR-020.md` 76행을 "주"로 옮겼다: 리뷰 1차) |

조건의 목록(전환의 열세 가지, P3→P4의 열두 가지)은 `docs/adr/ADR-038.md`의 결정 2와 결정 5에만 있다. AGENTS.md와 다른 문서는 그곳을 가리킨다. 소유자의 원문(`context/audits/2026-12-24_OWNER_INSTRUCTION_31.md`)에는 원문으로 한 번 있다.

## 점검 도구의 출력

`python3 context/evidence/OPS-012/check_survey.py` (exit 0):

```text
wide search: 248 lines in 77 files
survey.md: 204 places by line, 3 directories (context/audits/, context/evidence/, prompts/roles/) covering 50 lines
lines of the wide search that survey.md does not account for: 0
places in survey.md that the wide search did not find (found by reading): 6
  docs/DEVELOPMENT_TRANSITION.md:29
  docs/DEVELOPMENT_TRANSITION.md:74
  docs/ROADMAP.md:68
  docs/adr/ADR-020.md:21
  prompts/phases/P4.md:24
  prompts/phases/P5.md:23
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
- 이 점검이 보지 못하는 것: `phrases.json`에 없는 말로 쓴 수동 전환의 문장, 그리고 같은 줄에 ADR-038을 적었지만 내용이 틀린 주. 앞의 것은 survey.md의 조사가, 뒤의 것은 독립 리뷰가 본다. 수동 전환의 문장은 아니지만 새 규칙과 어긋나는 문장도 보지 못한다: 독립 리뷰 1차가 찾은 "세 번째 provider의 C2가 열려 있는 것은 전환을 막지 않는다"와 "P4-000부터"가 그런 것이었다.
- 리뷰 1차를 고친 뒤에 다시 돌렸다: 맞는 줄 100, 주 43, `allow.json` 57, 남은 것 0으로 수는 같다. 고치는 도중에 한 번 FAIL이 났다: 새로 단 주 둘이 조건의 글을 그대로 옮겨 적어 "조건 목록이 한 곳"에 걸렸다(`docs/adr/ADR-029.md`와 `docs/DEVELOPMENT_TRANSITION.md`). 주가 조건의 번호만 가리키게 고쳐 PASS다.

## 실행한 명령과 결과

commit마다 깨끗한 worktree에서 실행했다(macOS, 개발 장비). 아래 표는 내용을 담은 첫 commit `acd3655`의 것이고, `d7b2a9f`와 리뷰 1차를 고친 commit의 것은 표 아래에 따로 적는다. 마지막 commit에서의 실행과 PR의 CI는 PR에 적는다.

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

실행하지 않은 것: `make test-integration`, `make test-compose`, e2e(문서 변경이라 닿지 않는다. PR의 CI가 돌린다).

### `d7b2a9f`에서 (PR #51의 첫 head)

| 명령 | 결과 |
|---|---|
| `python3 scripts/validate_bundle.py` | exit 0, `PASS: 30 policies / 30 trace rows / 30 acceptance cases, …` |
| `mise exec -- make check` | exit 0. web `Tests 77 passed (77)`, Go 실패 없음, docs-check `Ran 66 tests … OK`, compose-check `Ran 67 tests … OK`, contract-check |
| `git diff --check origin/main..HEAD` | exit 0 |
| `python3 context/evidence/OPS-012/check_phrases.py -v`, `check_survey.py` | 둘 다 exit 0 (`PASS: REMAINS 0, lists not in one place 0`, 표에 없는 줄 0) |
| 추가된 줄의 비공개 정보 검사 | 걸린 줄 1, 잘못 걸린 것이다: 이 문서에서 그 검사를 설명한 행("ssh 명령"이라는 말) |
| `git status --short` | 빈 출력 |
| PR #51의 CI (`d7b2a9f`, 총괄 agent가 전한 결과) | job 다섯 모두 성공: linux amd64 go/web/docs 3m46s, integration 12m35s, e2e 2m37s, compose 1m12s, macos arm64 go 7m29s |

### 리뷰 1차를 고친 commit `b85af0e`에서

그 commit의 깨끗한 worktree에서 실행했다. 이 절을 적은 다음 commit은 이 절과 OPS-012의 `delivery`만 바꾼다.

| 명령 | 결과 |
|---|---|
| `python3 scripts/validate_bundle.py` | exit 0, `PASS: 30 policies / 30 trace rows / 30 acceptance cases, …` (`make check`와 `make docs-check` 안에서) |
| `mise exec -- make docs-check` | exit 0. `Ran 66 tests … OK` |
| `mise exec -- make check` | exit 0 (2026-12-24T03:53:24Z–03:55:21Z, Go test는 대부분 cache). web `Tests 77 passed (77)`, Go 실패 없음, docs-check `Ran 66 tests … OK`, compose-check `Ran 67 tests … OK`, contract-check |
| `python3 -c 'import json;json.load(open("context/ACTIVE_TASKS.yaml"))'` | exit 0 |
| `git diff --check origin/main..HEAD` | exit 0 |
| `python3 context/evidence/OPS-012/check_phrases.py -v` | exit 0, `PASS: REMAINS 0, lists not in one place 0` |
| `python3 context/evidence/OPS-012/check_survey.py` | exit 0, 넓은 검색 248줄 가운데 표에 없는 것 0 |
| 추가된 줄의 비공개 정보 검사 (`git diff origin/main..HEAD`의 `+` 줄) | 걸린 줄 2, 둘 다 잘못 걸린 것이다: 이 문서에서 그 검사를 설명한 두 행("ssh 명령"이라는 말) |
| AGENTS.md와 CLAUDE.md가 `d7b2a9f` 뒤에 바뀌었는가 (`git diff d7b2a9f..HEAD --stat -- AGENTS.md CLAUDE.md`) | 바뀌지 않았다. AGENTS.md의 금지 문장은 한 번 그대로 있다 |
| `git diff origin/main..HEAD --name-only`에 `.github/`, `scripts/`, `Makefile`, `policies/`, `db/`, `internal/`, `cmd/`, `web/`, `api/`, 헌법, `evals/`, `docs/TRACEABILITY.csv`, GEMINI.md가 있는가 | 없다 |
| ACTIVE_TASKS의 P1-GATE `status`, 맨 위의 `phase` | `BLOCKED`, `P1`. `d7b2a9f` 뒤에 바뀐 기록은 OPS-012와 P1-GATE의 `note`다 |
| `git status --short` | 빈 출력 |
| `git merge-tree --write-tree --name-only HEAD origin/agent/OPS-009-1` (PR #48, 그 head는 `e6614b6`) | 충돌은 전과 같이 AGENTS.md와 `context/PROJECT_STATUS.md` 둘이다. 나머지는 저절로 합쳐진다 |
| `git merge-file`로 `prompts/phases/P5.md`의 끝에 한 줄을 더한 것과의 병합 (base는 main) | 충돌 없음: 고친 23행과 파일 끝 사이에 바뀌지 않은 두 줄이 있다 |

실행하지 않은 것: `make test-integration`, `make test-compose`, e2e(PR의 CI가 돌린다). 다른 열린 branch(OPS-013)와의 병합은 그 branch를 읽지 않아 해 보지 않았다: 이 commit이 `d7b2a9f`에서 바뀌지 않았던 줄 가운데 새로 건드린 것은 `prompts/phases/P5.md` 23행, `docs/DEVELOPMENT_TRANSITION.md` 29행, `docs/adr/ADR-020.md` 21·76행이고, 나머지는 `d7b2a9f`가 이미 고친 줄이나 이 task의 기록이다.

### 열려 있는 PR #48과의 병합 (읽기만 했다)

`git merge-tree --write-tree --name-only HEAD origin/agent/OPS-009-1`(`acd3655`와 `880a61b`, 공통 조상 `cb37a8b`): 충돌은 AGENTS.md와 `context/PROJECT_STATUS.md` 둘이다. 나머지(CLAUDE.md, `prompts/MASTER_PROMPT.md`, `docs/ROADMAP.md`, `docs/SELF_DEVELOPMENT_RUNBOOK.md`, `docs/TASK_CATALOG.md`, `context/HANDOFF.md`, `context/ACTIVE_TASKS.yaml`)는 저절로 합쳐지고, 합쳐진 `context/ACTIVE_TASKS.yaml`은 JSON으로 읽힌다(task 60개).

PR #48이 더하는 글에는 지시 31 전의 규칙을 적은 문장이 있다(`phrases.json`으로 그 PR의 더한 줄을 보았다): ADR-036의 두 곳("Phase 전환이 사람의 승인이라는 것은 그대로다(AGENTS.md)", 대조표의 AGENTS.md "다음 Phase 진입은 사람 gate 승인" 행), `context/BACKLOG.yaml`의 몇 항목("P4 진입 자체는 소유자의 Phase 승인이다", "P4 진입의 승인은 사람 gate다", 활성화 조건 "P1 gate 승인 때"), 2026-12-23 backlog 감사 기록과 그 PR의 증거. 이 변경의 범위 밖이다(main에 없는 파일). 두 PR이 다 들어간 뒤에 ADR-036에 날짜가 있는 주를 달고 BL-102와 그 항목들을 갱신해야 새 규칙과 어긋나는 문장이 남지 않는다(ADR-038 한계 9).

## 독립 리뷰

구현한 agent가 옮겨 적은 기록이다. 판정과 심각도는 reviewer가 낸 그대로다. 결함을 닫는 것은 그 reviewer의 재리뷰다: 아래 "고친 곳"은 구현한 agent가 한 일이고, 닫혔다는 판정이 아니다.

| 회차 | reviewer | 읽은 commit | 판정 |
|---|---|---|---|
| 1 | Codex CLI | `d7b2a9f` | FAIL (high 1, medium 6, low 1) |
| 1 | 새 문맥의 Claude reviewer | `d7b2a9f` | FAIL (medium 2, low 8) |
| 2 | Codex CLI | `7f7089f` | FAIL (1차의 여덟은 닫힘, 새 medium 1) |
| 2 | 새 문맥의 Claude reviewer | `7f7089f` | PASS (1차의 열은 닫힘, 새 low 3) |
| 3 | Codex CLI | `0658bf6` | PASS (앞의 지적 아홉이 모두 닫힘, 새 지적 없음) |
| 3 | 새 문맥의 Claude reviewer | `0658bf6` | PASS (2차의 N1–N3 닫힘, 새 low 2: R1, R2. 둘 다 backlog) |

**1차는 통과가 아니다.** 두 보고서를 다 받은 뒤에 한 번에 고쳤다(ADR-035 결정 3·4). 2차는 아래 "2차"에 있고, 3차(둘 다 `0658bf6`)에서 두 reviewer가 모두 통과했다. PR #51은 그 뒤에 merge되었다(main `05edcbb`: 그 tree는 `0658bf6`의 tree와 같다). 위 표의 2차·3차 줄과 이 문단은 2026-12-24에 PR #48(OPS-009)이 고쳤다: 3차의 새 문맥 Claude reviewer가 낸 low R2다(이 표가 1차만 적고 이 문단이 "2차(고친 commit을 그 두 reviewer가 다시 보는 것)는 아직 없다"고 적고 있었다). 같은 회차의 low R1(유효한 전환 뒤에 commit에 매이지 않은 까닭으로 깨진 조건이 ADR-038 적용 세부 8에서 먼저 무효인 전환의 길로 간다)은 `context/BACKLOG.yaml`의 BL-234로 등록했다. 이 파일의 다른 곳은 PR #51이 열려 있던 때의 기록 그대로다(머리의 "그 뒤에 고친 commit의 재리뷰는 아직 없다"에는 같은 PR이 날짜가 있는 주를 달았고, 파일의 표에 `delivery_check.txt`의 줄을 더했다): 뒤의 상태는 `context/ACTIVE_TASKS.yaml`의 OPS-012 `delivery`에 있다.

### 1차의 결함과 고친 곳

두 reviewer가 낸 결함 열여덟 개 전부다(Codex CLI 여덟, Claude 열). 결함은 모두 ADR-038의 "적용 세부"(agent가 정한 것)와 기록, 그리고 조사가 놓친 다른 문서의 문장에 있었다. 소유자의 결정을 옮긴 "결정" 1–8은 고치지 않았다.

| 결함 (reviewer의 번호와 심각도) | 무엇이었나 | 고친 곳 |
|---|---|---|
| Codex H1 (high), Claude M2 (medium) | 전환한 뒤에 조건이 채워지지 않았던 것이 드러나도 "기대지 않는" 다음 Phase의 작업을 잇게 했다. 무엇이 기대는지는 일하던 agent가 혼자 정했다. 이 점이 "한계"와 아래 "열어 둔 것"에 없었다 | ADR-038 적용 세부 8을 다시 썼다: 판정할 때 이미 채워지지 않았던 조건(가)과 유효한 전환 뒤에 생긴 실패(나)를 가르고, (가)는 다음 Phase의 개발을 멈추고 앞 Phase의 일로 풀어 두 reviewer가 다시 판정한 뒤에만 잇는다. 어느 경우인지는 두 reviewer가 판정하고 그때까지 (가)로 다룬다. 한계 11, "대안"의 한 행, 아래 "열어 둔 것" 5 |
| Codex M1 (medium) | 조건 7을 필수 task와 gate 보고서의 리뷰가 낸 결함, 그리고 필수 범위 안의 알려진 결함으로만 읽어, 다른 곳에서 찾은 high·medium 결함이 남아도 통과할 수 있었다 | ADR-038 적용 세부 3의 조건 7 행(어디서 찾았고 어디에 적혔는지를 가리지 않는다, 예외는 소유자가 글로 승인한 것뿐, backlog의 우선순위는 심각도가 아니다), 적용 세부 4의 한 문장, 한계 13 |
| Codex M2 (medium) | 조건 2와 3을 한 증거로 묶어, 내용이 main에 있다는 것이 필수 PR이 merge되었다는 증거를 대신할 수 있었다 | ADR-038 적용 세부 3의 조건 2 행과 조건 3 행(따로 본다: PR마다 실제 merge, 대체 PR의 기록, merge된 PR 없이 들어간 내용은 처리가 기록될 때까지 채우지 못한다), 한계 14. ADR-029 결정 7의 주 |
| Codex M3 (medium), Claude M1 (medium) | 조건 6을 "필수 task의 PR마다 독립 리뷰 둘"로 읽어, 독립 리뷰 규칙 전에 merge된 PR(P1은 PR #8–#17)의 소급 리뷰가 적히지 않은 채 P1의 조건이 되었다. 같은 PR이 고친 P1 gate 보고서의 주, P1-GATE의 note, P1 계획은 다른 것이 막는다고 적었다 | ADR-038 적용 세부 3의 조건 6 행(규칙 전의 PR은 전달된 때의 규칙으로 보고 gate 보고서가 이름과 근거를 적는다. 소급 리뷰는 이 문서로는 조건이 아니고 소유자가 정할 열린 결정으로 보고한다), 한계 12(덜 막는 쪽의 해석이라고 적었다), "적용 시점"의 마지막 문단. `context/gates/P1_GATE.md`의 2026-12-24 주, ACTIVE_TASKS의 P1-GATE `note`, `docs/P1_PLAN.md` 표 12행 |
| Codex M4 (medium) | "mock·fake의 통과는 조건을 채운 증거가 아니다"가 P2 gate의 "mock adapter full conformance"와 부딪혔다 | ADR-038 적용 세부 2(mock의 결과는 그것을 글자로 요구하는 기준의 증거다, 실제 환경의 동작을 요구하는 기준은 실제 실행으로만, 어느 gate도 mock만으로 통과하지 않는다), 한계 15 |
| Codex M5 (medium), Claude L1 (low) | 전환 gate 문서와 ADR-020 한계 1의 "세 번째 provider의 C2가 열려 있는 것은 전환을 막지 않는다"가 주 없이 남아 ADR-038의 조건 12 읽기와 어긋났다. 조사는 ADR-020의 그 줄을 "고치지 않음"으로 분류했다 | `docs/DEVELOPMENT_TRANSITION.md`의 "사람이 시작한 실행" 항목과 "승인과 그 뒤" 둘째 항목의 주, `docs/adr/ADR-020.md` 한계 1의 주(앞의 글은 그대로 두었다). ADR-038 적용 세부 9와 한계 5. survey.md에서 그 줄을 "나"로 옮겼다 |
| Codex M6 (medium) | Multi-AI 개발 정책과 P5 prompt의 "P4-000부터"가 P4-000 자체에 Multi-AI 방식을 쓰는 것으로 읽혔다 | `docs/MULTI_AI_DEVELOPMENT_POLICY.md` 3행, `prompts/phases/P5.md` 23행("P4-000이 끝난 뒤부터". 그 전의 글을 남겼다). 같은 꼴을 찾아 `docs/adr/ADR-020.md` 결정 6에 읽는 법의 주. ADR-038 적용 세부 9의 마지막 문장 |
| Codex L1 (low) | 조건 11(자체 개발 환경의 격리와 준비)을 TG-10에만 대어 격리 확인(TG-09)이 빠졌다 | ADR-038 적용 세부 9: 11은 TG-09의 격리 확인과 TG-10의 등록 준비 |
| Claude L2 (low) | 판정한 뒤에 main에 commit이 들어왔을 때 누가 다시 확인하는지 적지 않았다 | ADR-038 적용 세부 2: 두 reviewer가 새 끝 commit에서 본다. 무엇이 닿는지를 작성자가 혼자 정하지 않는다. 기록만 실은 commit의 경계 |
| Claude L3 (low) | "적용 시점"이 적용 전에 P1→P2로 답을 기다리지 않고 가도 되는 것으로 읽힐 수 있었다 | ADR-038 "적용 시점" 둘째 문단, `context/HANDOFF.md` OPS-012 절의 "언제부터인가" |
| Claude L4 (low) | "넓게도 좁게도 읽히는 곳은 좁게 읽었다"가 조건 13에서는 맞지 않았다(덜 막는 쪽의 읽기였다) | ADR-038 "적용 세부"의 머리 문단(덜 막는 쪽으로 읽은 곳 둘을 이름으로 적었다), 조건 13 행, 한계 4 |
| Claude L5 (low) | task 기록이 지난 상태를 적고 있었다(PR 없음, push 전, CI·리뷰 없음) | ACTIVE_TASKS의 OPS-012(`status`, `pull_request`, `delivery`), `context/HANDOFF.md` OPS-012 절, `context/PROJECT_STATUS.md`의 OPS-012 줄, 이 문서 |
| Claude L6 (low) | GEMINI.md 4행에 "Phase 전환"을 가리키는 말을 더하는 남긴 일이 survey.md에만 있었다 | `context/HANDOFF.md` OPS-012 절의 "남긴 일 (GEMINI.md)", ACTIVE_TASKS의 OPS-012 `note` |
| Claude L7 (low) | 자체 개발 runbook 15단계가 Orchestrator의 "gate의 판정과 보고"로 적혀 Orchestrator가 판정하는 것처럼 읽혔다 | `docs/SELF_DEVELOPMENT_RUNBOOK.md` 절차표 15단계 |
| Claude L8 (low) | ADR-029 결정 7의 주가 "사용자 결정 2026-12-24"로 적혀 있었지만 내용은 agent의 대응이었다 | `docs/adr/ADR-029.md` 결정 7의 주(agent가 적은 대응이라고 머리에 적었다) |

### 원인

결함의 대부분은 세 가지에서 나왔다. (1) 지시가 적지 않은 경우를 정할 때 "일을 잇는 쪽"을 골랐다(H1, Claude M2, L3). (2) 지시가 따로 적은 조건을 기존 문서의 한 증거에 묶어 조건이 합쳐지거나 좁아졌다(Codex M1·M2·L1, 그리고 리뷰가 지적하지는 않았지만 같은 꼴인 조건 8의 품질 기준과 P3→P4의 조건 3–11). (3) 조사의 물음이 "수동 전환을 말하는가"여서, 수동 전환의 문장은 아니지만 새 규칙과 어긋나는 문장을 "고치지 않음"으로 넘겼다(Codex M5·M6, Claude L1). 그래서 결함만 고치지 않고 "적용 세부" 전체를 아래 물음으로 다시 읽었다.

### "적용 세부"를 소유자의 글에 대어 다시 읽은 결과

문장마다 두 가지를 물었다: 소유자가 적지 않은 것을 허락하는가, 소유자가 적은 것보다 덜 금지하는가.

| 적용 세부 | 고치기 전에 있던 것 | 지금 |
|---|---|---|
| 1 판정은 두 reviewer | 없다. 하나라도 FAIL이면 통과가 아니고 작성자와 총괄 agent가 심각도를 낮추지 못한다 | 고치지 않았다 |
| 2 최신 main, 실제 검증 | 허락: 판정 뒤 main이 움직였을 때 다시 확인하는 쪽이 적히지 않아 작성자가 스스로 확인하는 것으로 읽혔다. 어긋남: mock의 결과를 전부 증거가 아니라고 적어 P2 gate의 기준과 부딪혔다 | 고쳤다. 남은 허락 하나: reviewer의 판정을 옮겨 적기만 한 commit으로는 gate를 다시 판정하지 않는다(그러지 않으면 통과의 기록이 다시 판정을 부른다). 한계를 함께 적었다: 그 commit의 main CI 성공, 그 PR의 보통의 독립 리뷰, 조건이나 증거의 글을 바꿨으면 기록만이 아니다 |
| 3 조건을 무엇에서 읽는가 | 덜 금지: 조건 2·3을 한 증거로 묶었다. 조건 7을 리뷰가 낸 결함과 필수 범위로 좁혔다. 조건 8에 품질 기준이 없었다(지시는 "필수 보안 및 품질 기준 충족"). 조건 6은 P1의 옛 PR에서 채울 수 없는 읽기였고 기록과 어긋났다 | 고쳤다. 덜 막는 쪽으로 읽은 곳이 둘 남아 있고 그렇게 적었다: 조건 6의 규칙 전 PR(한계 12), 조건 13(한계 4). 둘 다 소유자가 다르게 정하면 고친다 |
| 4 backlog인가 결함인가 | 덜 금지: 우선순위가 낮게 적힌 backlog 항목의 실제 결함이 막는지를 적지 않았다 | 고쳤다(지시 30의 7항) |
| 5 채워지지 않았을 때의 기록 | 없다. §3의 절차, 반복될 때의 원인 분석, 한 번에 묻는 것 그대로다 | 고치지 않았다 |
| 6 통과한 뒤의 순서 | 허락: "(1) 최종 검증"을 누가 하는지 적지 않았다. (5)의 재평가에서 gate의 조건에 닿는 것이 드러나도 (6)·(7)로 가는 것으로 읽혔다 | 고쳤다: (1)은 두 reviewer의 통과가 그 commit에 대한 것인지를 보는 것이고, (5)에서 드러나면 적용 세부 8 |
| 7 이어 가기 | 없다. 기록에 없는 통과는 없는 것이다 | 고치지 않았다 |
| 8 전환 뒤에 드러난 문제 | 허락: 승인이 유효해진 적이 없는 전환 아래에서 다음 Phase의 작업을 잇게 했다(§1, §3, POL-029에 어긋난다). 일하던 agent가 범위를 정했다 | 다시 썼다. 남은 것: §8의 "현재 진행 중인 작업은 중단하거나 초기화하지 않는다"와 닿는다(한계 11) |
| 9 P3→P4 | 덜 금지: 조건 3–11을 TG의 증거가 "보인다"고 적어 TG의 표가 `PASSED`이면 채워진 것으로 읽혔다. 조건 11에서 격리가 빠졌다. 다른 문서의 "세 번째 provider의 C2는 막지 않는다"와 "P4-000부터"가 남았다 | 고쳤다: 조건마다 증거를 대고 두 reviewer가 조건마다 본다 |
| 적용 시점 | 허락으로 읽힐 수 있었다: 적용 전의 P1→P2 | 고쳤다: 적용 전에는 보고하고 소유자의 답을 기다린다 |

이 표는 구현한 agent가 다시 읽은 결과다. 맞는지는 재리뷰가 본다.


### 2차 (둘 다 `7f7089f`를 읽었다. 그 commit의 CI는 job 다섯이 성공했다)

판정은 낸 그대로다. 등급을 바꾸거나 뺀 것은 없다. 아래의 "고친 곳"은 구현 쪽의 기록이고 닫는 것은 그 reviewer다.

| reviewer | 판정 | 1차의 지적 | 새 지적 |
|---|---|---|---|
| Codex CLI | FAIL | H1, M1–M6, L1 모두 닫힘 | N1 (medium): `context/HANDOFF.md`의 "언제부터인가" 끝 문장이 적용 뒤에도 답을 기다리는 것으로 읽힌다 |
| 새 문맥의 Claude reviewer | PASS | M1, M2, L1–L8 닫힘(L5의 마지막 delivery 기록은 merge 전에 남은 일) | N1 (low): 적용 세부 8의 마지막 항이 한계 11보다 넓게 읽힌다(뒤의 commit이 들여온 평범한 실패도 (가)로 다루는 것처럼). N2 (low): Codex N1과 같은 문장. N3 (low): 열린 결정 셋이 통과한 gate 보고서와 함께만 소유자에게 간다 |

| 지적 | 고친 곳 |
|---|---|
| Codex N1 (medium), Claude N2 (low) | `context/HANDOFF.md` "언제부터인가"의 끝: reviewer 둘은 적용 전후 모두, 소유자의 답을 기다리는 것은 적용 전까지, 적용 뒤에는 조건이 채워지고 두 reviewer가 통과하면 보고하고 기다리지 않고 시작한다고 나눠 적었다 |
| Claude N1 (low) | ADR-038 적용 세부 8의 마지막 항: 분명하게 (나)인 것은 판정한 commit에서 통과했고 뒤의 commit에서 처음 실패한 것이 기록으로 보이는 경우뿐이고 그 근거를 적는다. 그렇게 보이지 않는 것은 모두 두 reviewer의 판정까지 (가)로 다룬다(한계 11의 글과 같다). 이 수정은 총괄 agent가 했다 |
| Claude N3 (low) | 총괄 agent가 2026-12-24에 열린 결정 셋을 소유자에게 알렸다(답은 아직 없다). `context/HANDOFF.md`의 그 항에 적었다 |

## ADR-035 결정 2의 자체 점검

리뷰를 요청하기 전에 구현한 agent가 본 것이다. 독립 리뷰를 대신하지 않는다.

### 1. 수용 기준

| 수용 기준 (ACTIVE_TASKS의 OPS-012, 지시 31의 절) | 어디서 채웠나 |
|---|---|
| §1 여섯 전환의 사전 조건부 승인, 보고 뒤 답을 기다리지 않는다, 지시 19 §8의 인정, BL-102의 결정 | ADR-038 결정 1, "앞선 지시와의 관계". AGENTS.md "Phase 전환". BL-102의 항목은 고치지 않았다: registry가 main에 없다(PR #48) |
| §2 열세 조건, 실제 검증 결과와 독립 검토로 판정, 문서·mock·agent 자신의 판단만으로 통과시키지 않는다 | ADR-038 결정 2(목록은 여기 한 곳), 적용 세부 1–3(리뷰 1차 뒤에 조건 2·3·6·7·8과 mock의 증거를 고쳤다: 한계 12–15). AGENTS.md "Phase 전환"은 목록을 다시 적지 않고 가리킨다 |
| §3 채워지지 않았을 때의 자동 복구 | ADR-038 결정 3, 적용 세부 5. AGENTS.md "Phase 전환" |
| §4 backlog와 실장비 검증 | ADR-038 결정 4(지시 30의 1·6·7·8·9항), 적용 세부 4. platform별 검증 상태의 문서는 만들지 않았다(뒤의 task) |
| §5 P3→P4의 열두 조건, 추가 승인 요청 없이 P4-000, P4-000이 끝난 뒤에 Multi-AI 방식, 정해지지 않은 정책·권한은 승인된 것이 아니다 | ADR-038 결정 5(목록은 여기 한 곳), 적용 세부 9(조건 3–11은 조건마다 본다, 조건 12는 일곱 모두의 답). AGENTS.md "개발 주체의 전환", 전환 gate 문서 "승인과 그 뒤", ADR-020의 주(C1–C6·C8은 열린 채다) |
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
- 전환한 뒤에 조건이 채워지지 않았던 것이 드러남 → 적용 세부 8의 (가): 다음 Phase의 개발을 멈추고 앞 Phase의 일로 풀어 두 reviewer의 재판정을 받는다(지시가 적지 않은 경우다: 한계 11).
- 유효한 전환 뒤에 생긴 실패(회귀, 나중의 CI 실패) → 적용 세부 8의 (나): 지금 Phase의 결함으로 다룬다. 어느 경우인지는 두 reviewer가 판정하고 그때까지 (가)로 다룬다.
- merge된 PR 없이 main에 들어간 필수 변경 → 조건 2는 채워도 조건 3은 처리가 기록될 때까지 채우지 못한다(한계 14).
- 우선순위가 낮게 적힌 backlog 항목의 내용이 실제 결함 → 조건 7로 막는다(한계 13).
- 보고에 결정 6에 드는 요청이 섞임 → 그 부분은 답을 기다린다(적용 세부 6, 한계 8).

### 3. 경계

- P0→P1: 여섯 전환에 없다. `prompts/phases/P0.md`를 그대로 두었다(이미 지났다).
- P7 뒤: 사전 승인이 없다(결정 6의 9). `prompts/phases/P7.md`와 `docs/ROADMAP.md` 56행을 그대로 두었다.
- 적용 전(이 변경이 main에 들어가 검증되기 전): 고치기 전의 문장이 규칙이다. P1→P2도 같다: 조건이 보여도 보고하고 소유자의 답을 기다린다(ADR-038 "적용 시점". 리뷰 1차 뒤에 분명히 적었다).
- 독립 리뷰가 규칙이 되기 전에 전달된 PR: 전달된 때의 규칙으로 본다(조건 6, 한계 12).
- mock을 글자로 요구하는 기준과 실제 실행을 요구하는 기준: 적용 세부 2, 한계 15. 분명하지 않으면 실제 실행.
- merge와 main CI 사이: main의 글은 이미 새 문장이지만 "검증된 뒤"가 아니다. ADR-038 "적용 시점"과 AGENTS.md "Phase 전환"의 마지막 문장이 그 사이를 적는다.
- "첫 실제 개발 task"와 그 뒤의 task: 적용 세부 3의 조건 13.
- 판정한 commit 뒤에 main이 움직임: 적용 세부 2(두 reviewer가 새 끝 commit에서 닿는 조건을 다시 본다. reviewer의 판정을 옮겨 적기만 한 commit은 main의 CI만 확인한다).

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
- reviewer 둘이 같이 틀려 전환한 경우: 한계 1, 적용 세부 8의 (가). 통과의 기록은 지우지 않고 무엇이 틀렸는지와 멈춘 상태를 덧붙인다.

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

**새 조건을 덜 막는 쪽으로 읽은 곳 (agent의 해석이고 기존 규칙을 푼 것은 아니다: 그 전에는 정해진 것이 없었다)**:

- 조건 6에서 독립 리뷰 규칙 전에 전달된 PR: 전달된 때의 규칙으로 본다. 소급 리뷰(P1 gate 보고서의 BL-023, 소유자 승인 대기)는 ADR-038로는 전환의 조건이 아니고 소유자가 정할 열린 결정으로 보고한다(한계 12).
- 조건 13: 전환의 전제와 첫 개발 task까지. 뒤의 task가 기대는 결정은 그 task를 막는다(한계 4).

**새로 생겼거나 단단해진 것** (표시가 없는 것은 소유자의 글이 정했다):

- gate의 판정은 gate 보고서를 본 독립 reviewer 둘의 통과다(결정 2, 적용 세부 1). 그 전에는 P1 gate 보고서가 스스로 그렇게 했을 뿐 규칙으로 적혀 있지 않았다.
- gate가 채워지지 않았을 때 보고하고 끝내지 않는다(결정 3).
- (agent의 해석, 리뷰 1차 뒤) 조건 3은 조건 2와 따로 본다. 조건 7은 main의 제품에 대해 알려진 high·medium 결함 전부다. 무효였던 전환 뒤에는 다음 Phase의 개발을 멈춘다. P3→P4의 조건 3–11은 조건마다 본다. 넷 모두 처음 글보다 더 막는다(한계 11, 13, 14와 적용 세부 9).
- 필수 gate의 미충족이나 제품 결함을 backlog로 바꿔 통과시키지 않는다(결정 4).
- gate 조건의 완화나 삭제는 사용자의 승인이다(결정 6의 8).
- 통과 뒤의 순서와 이어 가기(결정 8).

**바뀌지 않은 것을 확인한 방법**: `git diff -U0 origin/main -- AGENTS.md`의 hunk는 셋이다(8행, "금지 그대로"의 줄과 그 바로 아래에 더한 한 줄, "개발 주체의 전환"의 한 줄). 자율 진행, 멈추고 확인하는 경우, 묻지 않고 하는 Git 작업, 독립 리뷰, 리뷰의 진행, 조건부 merge, 명시 승인이 필요한 변경, 전달 상태의 줄은 diff에 없다. "금지 그대로"의 금지 일곱("자기 변경의 승인, reviewer 판정의 변경·누락, 필수 리뷰·검증 우회, force push, 보호 규칙 변경, 검증 실패 상태의 merge, 이 지침을 바꿔 자기 권한을 넓히는 것.")은 글자 그대로 남아 있다("실행한 명령과 결과"의 확인). `policies/`, 헌법, `docs/TRACEABILITY.csv`, `evals/CASES.json`, `scripts/`, `.github/`, `Makefile`, code는 diff에 없다.

### 8. 빠진 test와 점검

- 이 규칙을 강제하는 장치는 없다(ADR-038 한계 6). 조건이 채워지지 않은 채로 다음 Phase의 task를 시작하는 것을 막는 검사를 만들지 않았다: 검증 script와 workflow의 추가는 gate 자체의 변경이고 지시가 요구하지 않았다.
- `scripts/validate_bundle.py`는 Phase 전환의 문장을 고정하지 않는다. 고친 문장을 고정하는 test는 없다(`cmd/controlplane/runbook_test.go` 51행이 고정하는 "사람의 승인"은 `docs/runbooks/RECOVERY.md`의 migration 되돌리기이고 건드리지 않았다).
- `check_phrases.py`와 `check_survey.py`는 증거이고 gate가 아니다. 뒤의 PR이 낡은 표현을 다시 들여와도 CI는 막지 않는다.

### 9. 기존 ADR과 계약

- ADR-018(결정 1·2의 Phase 문장만 주로 바뀜, 결정 3과 merge 조건은 그대로), ADR-020(결정 2·3의 P4 승인만 주로 바뀜, C1–C8은 그대로: C6에 "그 승인은 C6의 답이 아니다"를 적었다. 리뷰 1차 뒤에 결정 6의 "P4부터"에 읽는 법의 주, 한계 1의 "세 번째 provider의 C2"에 조건 12의 주), ADR-027(그대로), ADR-029(결정 7에 주: agent가 적은 대응이라고 적었다. 나머지 그대로), ADR-035(적용 세부의 한 구절에 주, 나머지 그대로).
- POL-029의 글 "Phase gate 미충족 시 다음 단계 착수 금지"와 어긋나지 않는다: 채워지지 않으면 가지 않는다.
- API, schema, protobuf, migration의 계약은 건드리지 않았다.

## 지시의 글로 정해지지 않아 열어 둔 것

ADR-038 "한계" 4·5·11–15와 "앞선 지시와의 관계"에 적었다. 5–9는 독립 리뷰 1차 뒤에 총괄 agent가 해석을 정한 것이다. 요지:

1. 조건 13 "별도 승인이 필요한 선행 결정 완료"의 범위(전환의 전제와 첫 개발 task까지로 읽었다).
2. §5의 조건 12 "ADR-020에서 별도 결정이 필요한 사항 해결"과 전환 gate 문서의 "세 번째 provider의 C2가 열려 있는 것은 전환을 막지 않는다"(일곱 항목 모두의 답으로 읽었다. "쓰지 않는다"도 답이다).
3. 같은 날 앞선 지시 28 §0·§11, 29 §8, 30 9항의 "기존 Phase 전환 승인 정책을 유지한다"와 지시 31(뒤의 글인 지시 31이 Phase 전환의 승인에 관해서 맞다고 읽었다).
4. BL-102가 묶은 결정 가운데 지시 31이 정한 것은 조건부 승인의 인정 하나로 읽었다.
5. 전환한 뒤에 조건이 채워지지 않았던 것이 드러나는 경우(지시 31이 적지 않았다). 다음 Phase의 개발을 멈추고 앞 Phase의 일로 풀어 다시 판정받는 것으로 읽었다. §8의 "현재 진행 중인 작업은 중단하거나 초기화하지 않는다"와 닿는다: 그 문장은 작업의 재개에 관한 것으로 읽었고, 이미 한 작업을 지우거나 처음으로 돌리지 않는 것으로 지킨다(한계 11).
6. 조건 6과 독립 리뷰 규칙 전에 전달된 PR. 전달된 때의 규칙으로 보고, 소급 리뷰(BL-023)는 조건으로 만들지 않았다. 덜 막는 쪽의 해석이고 비용과 P1의 범위에 닿아 소유자가 정한다(한계 12).
7. 조건 7의 범위. main의 제품에 대해 알려진 high·medium 결함 전부로 읽었고 예외는 소유자가 글로 승인한 것뿐이다(한계 13).
8. 조건 3과 merge된 PR 없이 main에 들어간 내용. 처리가 기록될 때까지 조건 3을 채우지 못한다(한계 14).
9. mock의 결과. 그것을 글자로 요구하는 기준의 증거로만 쓴다(한계 15).

소유자에게 gate 보고서와 함께 한 번에 보고할 것은 2, 5, 6이다(`context/HANDOFF.md` OPS-012 절).

## 하지 않은 것

- push, PR의 관리, 독립 리뷰, merge: 이 기록을 쓴 agent의 일이 아니다(총괄 agent가 한다). 재리뷰 전이고 merge하지 않았다.
- backlog registry의 BL-102 갱신(registry가 main에 없다), platform별 검증 상태의 문서와 BL-035·BL-047의 재분류(지시 28–30을 반영하는 뒤의 task).
- GEMINI.md의 가리키는 줄(survey.md, `context/HANDOFF.md` OPS-012 절의 "남긴 일").
- P1 gate의 열린 backlog를 조건 7에 대어 항목마다 분류하는 것: gate의 재판정에서 한다(P1 gate 보고서의 2026-12-24 주).
- P1 gate의 재판정.
