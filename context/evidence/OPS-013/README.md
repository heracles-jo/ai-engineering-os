# OPS-013 증거 — Command Center, Runtime 계약, Cross-Platform (ADR-039, ADR-040)

모두 작성한 세션(Claude Code, 조정 agent가 띄운 작성 agent)이 돌리고 적은 것이다. **작성자의 기록이고 독립 리뷰가 아니다.** 독립 리뷰의 결과는 PR(#52)에 있고, 1차의 결함마다 한 일은 아래 "1차 독립 리뷰의 결함과 한 일"에, 2차의 것은 "2차 독립 리뷰의 결함과 한 일"에 적었다. 소유자 지시 32(Reference 분석의 보완)로 한 일은 "소유자 지시 32"에, 소유자 지시 33(Reference 기반 구현 정책의 영구 적용)으로 한 일은 "소유자 지시 33"에 있다. 이 작업은 문서와 계획이다: 제품 code와 test를 쓰지 않았다.

## 지시와 승인의 근거

- 소유자 지시 28, 29, 30(2026-12-24). 원문의 기록은 `context/audits/2026-12-24_OWNER_INSTRUCTION_28.md`, `…_29.md`, `…_30.md`이고 다른 task(OPS-012)가 더했다. 처음에는 이 branch에 없었고, main을 들인 merge(`6b17280`) 뒤로 있다.
- 소유자 지시 32(2026-12-24, 2차 독립 리뷰 중에 받았다). 원문의 기록은 `context/audits/2026-12-24_OWNER_INSTRUCTION_32.md`이고 이 branch가 더했다(조정 agent가 준 원문을 28–31의 기록과 같은 꼴로 옮겼다. 원문에 제목 줄이 없어서 제목은 기록하면서 붙였다).
- 소유자 지시 33(2026-12-24, 3차 독립 리뷰의 수정 뒤, 4차 리뷰 전에 받았다). 원문의 기록은 `context/audits/2026-12-24_OWNER_INSTRUCTION_33.md`이고 이 branch가 더했다(조정 agent가 준 원문을 같은 꼴로 옮겼다: 옮긴 글이 준 글과 글자까지 같은 것을 `diff`로 보았다). 이 지시가 gate 파일 넷(AGENTS.md, CLAUDE.md, `prompts/MASTER_PROMPT.md`, Phase prompt)과 "개발 Task 수행 절차"를 이름으로 든다: 아래 "소유자 지시 33".
- 읽은 승인: 지시 28 §12("기존 승인 정책과 충돌하지 않는 범위의 설계 구체화, 문서 변경, Task 편입, Commit, Push, PR 및 검증 후 Merge를 승인한다. 기존 Q1~Q30의 변경, 신규 외부 의존성 도입, 새로운 과금, 보안 경계 변경 또는 Breaking Change는 별도 승인 대상으로 유지한다."), 지시 29 §5(BL-035의 Windows 작업을 P7에서 P2로, "해당 지시 범위의 아키텍처 및 요구사항 변경을 승인한다")와 §8(PRD, Architecture, ADR, Roadmap, Task Catalog, Backlog, AGENTS.md, CLAUDE.md, Phase Prompt, Traceability에 "필요한 범위만" 반영), 지시 30의 10("관련 문서, ADR, Roadmap, Backlog 및 Phase별 검증 기준에 반영").
- 이 승인들이 gate 파일의 변경을 merge 때의 명시 승인에서 빼 주는지는 작성자가 정하지 않았다: 아래 "gate 파일에서 바꾼 줄"을 그대로 내고 조정 agent와 소유자가 본다.
- 2차 독립 리뷰에서 조정 agent가 이것을 Codex CLI에게 물었고 답을 받았다: 이 변경이 AGENTS.md, CLAUDE.md, `prompts/phases/P2.md`–`P7.md`에 더한 줄은 소유자가 글로 준 승인(지시 28 §12, 지시 29 §5·§8, 지시 30)의 범위 안이고 따로 승인이 필요한 줄은 찾지 못했다는 것이다. **이것은 reviewer의 판단이고 소유자를 대신한 승인이 아니다**(그 reviewer가 그렇게 적었다). merge를 누가 언제 하는지는 이 기록이 정하지 않는다. 2차 리뷰 뒤에 gate 파일에 더한 줄(아래)은 그 reviewer가 본 것이 아니다: 재리뷰가 본다.

## commit

| commit | 내용 |
|---|---|
| `de3dfd6` | 문서 전부(ADR 둘, 차이 분석, 명세·계획·prompt의 더한 절과 주, cross build 기록, backlog 변경 목록) |
| `e754973` | 이 README, `context/ACTIVE_TASKS.yaml`의 OPS-013 기록, `context/HANDOFF.md`와 `context/PROJECT_STATUS.md`의 항목 |
| `5d76796` | 작성자가 리뷰 전에 스스로 고친 것 둘. (1) 로드맵의 P2·P3 절에 더한 줄의 자리를 Gate 줄 바로 뒤로 옮겼다: 다른 열린 branch(OPS-012)가 고치는 "개발 방식" 줄과 붙어 있어 merge가 부딪쳤다(`git merge-tree`로 확인). (2) 이 작업이 새로 쓴 문장 가운데 Phase를 넘어가는 절차를 말하던 셋(로드맵의 대조 절 둘, 인계 하나)을 그 절차를 말하지 않게 고쳤다: 그 절차는 이 task의 범위가 아니고 OPS-012(ADR-038)가 다룬다. `e754973`에서 다시 돌린 것: `make check` exit 0, `validate_bundle.py` PASS, `git diff --check` 출력 없음 |
| `31946b1` | 이 README의 개인 정보 검사 줄을 고쳤다(넓힌 정규식에 걸리는 한 줄이 기존 PRD 문장의 인용이라는 것). 조정 agent가 이 commit을 그대로 올려 PR #52가 되었고 1차 독립 리뷰가 이 commit을 보았다 |
| `0750c9a` | 1차 독립 리뷰의 결함을 한 번에 고친 것(문서 23개: 계약의 문장, 기록, 증거). 아래 "전달과 독립 리뷰"와 "1차 독립 리뷰의 결함과 한 일" |
| `409a1e9` | `0750c9a`에서 돌린 검사의 결과를 적었다(이 README와 ACTIVE_TASKS의 두 줄). 아래 "1차 독립 리뷰 뒤에 돌린 검사" |
| `d7a17c7` | backlog 변경 목록을 registry의 `2f77ec3`과 다시 견준 것, main이 움직였다는 기록 |
| `6b17280` | **조정 agent의 merge commit**(작성 agent의 것이 아니다): main `05edcbb`(OPS-012)를 이 branch에 들였다. 충돌은 `context/PROJECT_STATUS.md` 하나였고 두 줄을 다 두었다. 2차 독립 리뷰가 이 commit을 보았다 |
| `31c0047` | 2차의 결함을 한 번에 고친 것과 소유자 지시 32의 보완(Reference 분석, 구현 때의 재확인 규칙, 지시 32의 기록). 아래 "2차 독립 리뷰의 결함과 한 일"과 "소유자 지시 32" |
| `dc3ac33` | `31c0047`에서 돌린 검사의 결과를 적었다(이 README와 ACTIVE_TASKS의 한 줄). 아래 "2차 독립 리뷰 뒤에 돌린 검사". 조정 agent가 올렸고 3차 독립 리뷰가 이 commit을 보았다 |
| `3b44373` | 3차 독립 리뷰 뒤, 고치기 전에 적은 원인의 기록(ADR-035 결정 7). 아래 "3차 독립 리뷰 뒤: 원인의 기록과 바꾼 방법" |
| `137b595` | 3차의 결함을 한 번에 고친 것과 승인·선행 조건의 한 번의 대조. 아래 "3차 독립 리뷰의 결함과 한 일" |
| 그 뒤의 commit(이 줄을 담았다) | `137b595`에서 돌린 검사의 결과를 적었다(이 README와 ACTIVE_TASKS의 한 줄, backlog 변경 목록의 N-03 줄의 말 한 곳). 아래 "3차 독립 리뷰 뒤에 돌린 검사". (그 commit은 `a1cb044`다) |
| `bcf9fd9` | **조정 agent의 merge commit**(작성 agent의 것이 아니다): main `1053caa`(OPS-009, PR #48: ADR-036, AGENTS.md "backlog", `context/BACKLOG.yaml`, OPS-012의 delivery 기록)를 이 branch에 들였다. 조정 agent가 전한 것: 충돌은 `context/PROJECT_STATUS.md`의 끝 하나였고 두 쪽의 줄을 다 두었다 |
| `d24f563` | 소유자 지시 33의 반영(ADR-039 "Reference 기반 구현 정책", gate 파일의 줄, 지시 33의 기록)과 task OPS-009의 delivery 기록. 아래 "소유자 지시 33" |
| `d8ed06e` | `d24f563`에서 돌린 검사의 결과를 적었다(이 README와 ACTIVE_TASKS의 한 줄). 아래 "소유자 지시 33 뒤에 돌린 검사" |
| 그 뒤의 commit(이 줄을 담았다) | ADR-039 한계 15가 적은 읽기의 수를 아래 읽기 13과 맞췄다(셋이라고 적었으나 넷이다: 4단계의 비교가 구조상의 판단이라는 것이 빠져 있었다). 그 commit에서 `validate_bundle.py`, `make docs-check`, `check_phrases.py`, `git diff --check`를 다시 돌렸다: 모두 exit 0 |
| `1b10cab` | 4차 독립 리뷰 뒤, 고치기 전에 적은 원인의 기록에 더한 것(ADR-035 결정 7). 아래 "4차 독립 리뷰 뒤: 원인의 기록에 더한 것". (위 줄의 "그 뒤의 commit"은 `c3977c5`다: 조정 agent가 올렸고 4차 독립 리뷰가 그 commit을 보았다) |
| `3c16d8b` | backlog 변경 목록의 제안 모두를 ADR-036 결정 6과 적용 세부 3에 대어 본 표([`backlog_class_table.md`](backlog_class_table.md))와 그에 따른 목록의 수정(N-03을 나눠 N-27, N-07의 범위, 섞였거나 조건부인 다른 줄). 차이 분석의 한 칸에 N-27을 적었다 |
| `04f604c` | 4차의 low를 고친 것: 일곱 단계가 시작하는 때(`prompts/roles/coding.md`, runbook), 차이 분석의 다섯 칸, ADR-039 "Reference 기반 구현 정책"의 1항·3항·5단계·6항과 머리의 한 문장, Reference 분석의 머리, 이 README의 읽기 13 |
| 그 뒤의 commit(이 줄을 담았다) | 4차의 결과와 한 일의 기록(이 README, ACTIVE_TASKS의 OPS-013, HANDOFF, PROJECT_STATUS), gate 파일의 줄에 대한 두 reviewer의 답과 조정 agent의 결정의 기록, runbook의 그 줄이 가리키는 표의 이름. (그 commit은 `ae71d78`이다) |
| `de8a184` | backlog 변경 목록의 BL-050 줄: 고치기 전의 글이 두 부분을 가르지 않고 제안한 `merge 때`를 두 부분 모두에 그대로 두었다(`3c16d8b`가 한 부분을 registry의 `없음`으로 적었던 것을 되돌렸다: 가볍게 하지 않는다). 표의 그 줄과 결과의 한 문장 |
| 그 뒤의 commit(이 줄을 담았다) | `ae71d78`과 `de8a184`에서 돌린 검사의 결과를 적었다(이 README와 ACTIVE_TASKS의 한 줄). 아래 "4차 독립 리뷰 뒤에 돌린 검사" |

## 돌린 명령과 결과

`de3dfd6`에서(base `cb37a8b`, 2026-12-24, macOS arm64, Go 1.27.5):

| 명령 | 결과 |
|---|---|
| `python3 scripts/validate_bundle.py` | exit 0. `PASS: 30 policies / 30 trace rows / 30 acceptance cases, all specs present; 8 phases; structured document parse and API references. Acceptance status: 18 NOT_RUN, 11 PARTIAL, 1 PASSED.` |
| `mise exec -- make docs-check` | exit 0 (`Ran 66 tests … OK`) |
| `mise exec -- make check` | exit 0. `check: web-check go-check docs-check compose-check contract-check`(Makefile). web: test 파일 9개, test 77개 통과. go: `go test`의 package 줄이 모두 `ok`(FAIL 없음), native build와 `GOOS=linux GOARCH=amd64` build. docs: `Ran 66 tests … OK`. compose: `Ran 67 tests … OK`와 `compose.py check` PASS. 출력에 보이는 `pr-audit: … failed` 줄들은 `scripts/test_pr_audit.py`가 일부러 넣는 실패 입력의 출력이다 |
| `git diff --check cb37a8b de3dfd6` | 출력 없음, exit 0 |
| 더한 줄의 개인 정보 검사: `git diff cb37a8b de3dfd6`의 `+` 줄 986개에서 IPv4 꼴, 홈 directory 경로(`/Users/`, `/home/<이름>`), 임시 작업 경로, e-mail 꼴, 계정·host 이름, 장비의 기종 이름을 정규식으로 찾았다 | 걸린 것 0. 기종을 뺀 제품 이름만으로 넓혀 찾으면 한 줄이 걸린다: ADR-040의 대조 표가 PRD의 기존 문장(R1)을 그대로 인용한 줄이다. 새로 적은 장비 정보는 없다 |
| 금지 경로의 diff: `git diff --name-only cb37a8b de3dfd6`에서 `.github/`, `scripts/`, `Makefile`, `db/`, `internal/`, `cmd/`, `web/`, `policies/`, `evals/`, `docs/TRACEABILITY.csv`, `docs/PROJECT_CONSTITUTION.md`, `GEMINI.md`, `prompts/phases/P1.md`, `context/gates/` | 없음. `api/` 아래는 문서 `api/CONTRACTS.md` 하나(더한 줄 1) |
| 기존 줄의 보존: `git diff -U0 cb37a8b de3dfd6`에서 지워진 줄 11개마다 새 줄이 옛 줄로 시작하는가 | 11개 모두 그렇다(줄 끝에 날짜가 있는 주를 붙인 것이다). 그 밖의 지워진 줄은 없다 |
| 상대 link: 바꾼 Markdown 파일의 link가 가리키는 파일이 있는가(임시 script, 저장소에 넣지 않았다) | `de3dfd6`에서 없는 것: 소유자 지시 28·29·30의 기록(OPS-012가 더한다)과 이 README(다음 commit에 있다). 그 밖에는 없다 |
| 여섯 대상의 `go build ./...`와 `go vet ./...` (`cb37a8b`) | 여섯 모두 exit 0: [cross_build.txt](cross_build.txt) |

마지막 commit에서 다시 돌린 결과는 저장소가 아니라 작성자의 보고와 PR에 적는다(이 파일이 자기 commit의 결과를 담을 수 없다).

**돌리지 않은 것**: `make check` 밖의 것 — 브라우저 e2e(Playwright), integration tag의 test와 `go vet -tags integration`, Compose stack을 실제로 올리는 test, gate smoke, CI(push하지 않았다), AI CLI. 공급자의 공식 문서와 Reference 프로젝트는 이 세션에서 다시 읽지 않았다(아래 "확인한 것과 받아 쓴 것").

## gate 파일에서 바꾼 줄 (merge 때 명시 승인 대상)

모두 **더한 줄**이다. 기존 줄은 한 글자도 바꾸지 않았다(`git diff --numstat origin/main`의 삭제 0). 1차 독립 리뷰 뒤에 고친 것은 이 작업이 더한 줄뿐이고(P2.md의 여덟 줄과 새 두 줄, P3.md와 P7.md의 한 줄씩), main에 대해서는 여전히 더한 줄만이다: P2.md 13줄, P3.md 6줄, P4.md 4줄, P5.md 4줄, P6.md 3줄, P7.md 4줄, AGENTS.md 1줄, CLAUDE.md 1줄.

| 파일 | 더한 곳 (`de3dfd6`의 줄) | 내용 | 근거 |
|---|---|---|---|
| `AGENTS.md` | 4 (한 줄, "Go-first" 줄 뒤) | 지원 목표 플랫폼, provider adapter는 OS Adapter의 interface만 쓴다, 검증 상태 여섯과 표의 자리, 장비 대기는 gate를 막지 않고 다섯 가지는 그대로 막는다 | 지시 29 §8(AGENTS.md에 반영), §1·§3, 지시 30의 4·7·8·10 |
| `CLAUDE.md` | 4 (한 줄) | AGENTS.md의 그 줄을 가리킨다 | 지시 29 §8(CLAUDE.md에 반영) |
| `prompts/phases/P2.md` | 처음(`de3dfd6`)에는 29–39(빈 줄, 제목, 항목 아홉). 1차 리뷰 뒤에는 29–41(항목 열하나) | 1차 리뷰 뒤의 줄: 31 범위와 task가 있는 곳. 32 P2-001이 첫 task이고 OS 경계의 분석이 먼저다, 열다섯 기능 모두의 interface, 업데이트는 시험용 binary까지. 33 지원 상태 다섯, 허용의 규칙 하나, 두 가지 승인, 값 구분 넷. 34 P2와 P3의 경계. **35(새 줄) run을 보내기 전의 두 통제.** 36 Managed·Discovered(P2는 조회 전용, 모든 제어 거절), Attach·Send Input, 사람 없는 실행·입력은 DISABLED_BY_POLICY, Hook. 37 정체의 추정·시간·CPU만으로 끝내지 않는다, 기한은 그 run에 정한 것만(기본으로 없다), 기존의 필수 통제는 그대로. **38(새 줄) credential류는 예외 없이 모으지 않는다.** 39 별도 승인으로 남은 것은 승인 전에 만들지 않는다. 40 두 장비의 열두 단계(실제 실행은 BL-227의 허락 뒤). 41 검증 상태와 gate 문장의 읽기(장비 대기의 뜻, console의 세 칸) | 지시 28 §12("P2 및 후속 Phase Prompt"), §3–§8, §10, §13 끝("P2-001부터 실제 구현"), 지시 29 §3("P2의 Runtime Adapter 구현 전에 OS 종속성을 분석"), §8, 지시 30의 1–10 |
| `prompts/phases/P3.md` | 23–28 ("개발 방식 전환" 절 앞. 제목, 항목 넷, 빈 줄) | 더해진 task와 구절, P3가 P2 위에 더하는 것과 watchdog(1차 리뷰 뒤: 기한과 기존의 필수 통제, 보내기 전의 두 통제가 배정에도 적용된다는 것을 같은 줄에 적었다), OS가 다른 Worker로의 인계, 검증 상태와 "worker failover"의 읽기 | 지시 28 §8·§11[P3], 지시 29 §4·§5[P3], 지시 30의 10 |
| `prompts/phases/P4.md` | 29–32 (빈 줄, 제목, 항목 둘) | OS를 가리지 않는 배정과 인계, 검증 상태 | 지시 29 §5["P4 이후"], 지시 30의 10 |
| `prompts/phases/P5.md` | 26–29 (빈 줄, 제목, 항목 둘) | P5-005 자체 backlog 처리의 자동화, 검증 상태 | 지시 28 §11[P5], 지시 30의 10 |
| `prompts/phases/P6.md` | 26–28 (빈 줄, 제목, 항목 하나) | 검증 상태 | 지시 30의 10 |
| `prompts/phases/P7.md` | 21–24 (빈 줄, 제목, 항목 둘) | P7-005 플랫폼 인증과 P7-001의 구절(1차 리뷰 뒤: BL-022·BL-112의 결정 뒤에만 만든다는 것을 같은 줄에 적었다), 검증 상태 | 지시 29 §5[P7], 지시 28 §11[P7], 지시 30의 10 |

건드리지 않은 gate 파일: `GEMINI.md`, `prompts/phases/P0.md`·`P1.md`, `prompts/MASTER_PROMPT.md`, `prompts/roles/`, `policies/`, 헌법, `.github/workflows/`, `scripts/`, `Makefile`. (소유자 지시 33 뒤로는 `prompts/MASTER_PROMPT.md`와 `prompts/roles/coding.md`에 한 줄씩 더했다: 아래 "소유자 지시 33"의 표. 그 밖은 그대로다.) `GEMINI.md`에 같은 가리키는 줄이 필요한지는 정하지 않았다: 지시 29 §8의 목록에 없다.

## 리뷰 전 자체 점검 (ADR-035 결정 2)

작성자의 주장이다. reviewer는 이것을 판정의 근거로 삼지 않는다.

| 항목 | 본 것 |
|---|---|
| 수용 기준 | ACTIVE_TASKS의 OPS-013 기록의 (1)–(8)을 하나씩 대어 보았다. 지시 28 §12의 아홉 가지 정보가 task catalog의 표 열에 다 있는지(처음에는 스물세 줄, 1차 리뷰 뒤 스물네 줄: P2-016), 지시 28 §13의 여섯 보고 항목이 차이 분석 3절에 다 있는지, 지시 30의 열 항목이 ADR-040 결정 7·8과 prompt의 줄에 다 있는지 보았다 |
| 정상과 예외 처리 | code가 없다. 계약의 글에서 본 것: capability가 SUPPORTED가 아닐 때, 값이 없을 때(UNKNOWN과 0의 구분), provider의 공식 수단이 없을 때(UNVERIFIED), 수집이 멈출 때, stream이 끊길 때의 동작이 Runtime·관측 명세에 적혀 있는가 |
| 경계값 | 표의 개수를 세었다: capability 15, 지원 상태 5, 세션 상태 17, 장애 10, OS 기능 15, 화면 19(표 17줄: Skills·MCP Servers·Plugins가 한 줄), 요구사항 18(1차 리뷰 뒤 19: CC-10), 검증 상태 6. P2와 P3의 경계(단일 run과 배정)가 ADR-039, Runtime 명세, CONTRACTS의 주, P2·P3 prompt에서 같은 말인지 보았다 |
| 동시성과 경쟁 상태 | code가 없다. 다른 열린 branch(OPS-009 `880a61b`, OPS-012 `d7b2a9f`)와 같은 줄을 고치지 않도록 넣는 자리를 골랐고 `git merge-tree`로 대어 보았다: 부딪치는 것은 `context/PROJECT_STATUS.md`의 끝 하나다(시간순으로 끝에 붙이는 파일이어서 두 branch 모두와 부딪친다. 양쪽 줄을 다 두면 풀린다) |
| 데이터 유실과 중복 처리 | 기존 문장을 지우지 않았다(지워진 줄 11개는 모두 줄 끝에 주를 붙인 것). task와 backlog의 중복: 기존 task·항목이 가진 것은 새로 만들지 않고 구절을 더했다(차이 분석 3절의 표, backlog 변경 목록 3절). 계약의 글에서: 결과가 불명확하면 다시 실행하지 않는다 |
| 실패 뒤의 복구 | 문서 변경이다. 되돌리려면 이 branch의 commit을 revert한다: 다른 파일이 새 문서에 기대지 않는다(새 절과 주가 새 ADR을 가리킬 뿐이다) |
| 기존 기능의 회귀 | `make check` 결과는 위 표. 제품 code·test·workflow·script의 diff가 없다 |
| 빠진 test | 새 요구사항의 수용 시험(AT-CC·AT-XP·AT-PV)은 글이고 실행되는 test가 아니다: `evals/CASES.json`에 넣지 않았다(검증 script가 30개로 고정한다). Markdown의 link를 보는 검사가 저장소에 없다: 임시 script로 한 번 보았을 뿐이다. 플랫폼 표와 문서의 "지원" 표현이 어긋나지 않는지를 보는 자동 검사는 없다 |
| 기존 ADR과 계약 | ADR-002·005·009·013·014·015·016·018·019·020·024·028·031·032·034·035와의 관계를 ADR-039 "기존 정책과의 대조"와 ADR-040 "기존 gate·수용 문장과의 대조"에 적었다. POL-009·POL-024·POL-028의 최초 도입 Phase와 수용 문장은 고치지 않았다. Worker stream과 REST의 구현된 계약 파일은 건드리지 않았다. ADR-009의 승인된 표에 trace exporter가 있다는 것과 ADR-024 결정 3(외부 Collector 없음)의 관계는 ADR-039 "별도 승인으로 남는 것" 1에 적었다 |

## 확인한 것과 받아 쓴 것

**이 세션에서 저장소의 파일로 직접 확인한 것** (`cb37a8b`):
- 여섯 대상의 build와 vet(위).
- `cmd`와 `internal`의 test가 아닌 Go 파일에 process group, job object, PTY를 다루는 code가 없다. migration은 00001–00012다. `web/package.json`에 terminal library가 없다. `go.mod`에 OTLP exporter, Prometheus, 장비 metric library가 없다(`go.opentelemetry.io/otel/metric`은 간접 요구로 있다: 처음에 이것을 빠뜨리고 "metric library가 없다"고 적었고 1차 리뷰 뒤에 고쳤다). `web/app`의 route는 overview, settings, workers, login, setup이다.
- Worker stream의 구현이 배정을 받지 않는다는 것, CI workflow의 runner label과 "Every test runs every time" 문장, Makefile의 Linux build 대상, P1 gate 보고서의 기기·OS에 관한 줄, 두 Mac 실행의 환경 기록이 arm64라는 것.
- 주를 단 일곱 ADR의 문장과 Worker·동기화·연속성·배포·orchestration 명세, `api/CONTRACTS.md`의 문장(원문 그대로 인용했다).
- `scripts/validate_bundle.py`가 정책 30 = 추적표 30 = case 30을 고정한다는 것.
- OPS-009 branch(`880a61b`)의 backlog registry에서 변경 목록이 든 항목의 id, 제목, 상태, 우선순위, target, member.

**받아 쓴 것(직접 확인하지 않았다)**:
- 지시 28의 기능 180개와 지시 29의 열다섯 기능을 code에 대어 본 상태 분류의 대부분(12/27/104/31/4/2와 1/8/6/0/0/0): 조정 agent가 준 분석의 결과다. 위에 적은 것만 내가 다시 보았다.
- Reference 프로젝트 넷의 내용과 license: 조정 agent가 준 요약이다. 그 저장소를 작성 agent는 읽지 않았다(지시 32의 보완도 같다: 조사 agent의 기록을 받아 옮겼다. 아래 "소유자 지시 32"). 그 프로젝트의 code, protocol과 schema의 정의, 화면의 글, asset은 이 저장소에 넣지 않았고, 그 식별자를 AEOS의 API로 옮기지 않았다(ADR-039 결정 2). Reference 분석에는 파일·type·함수의 이름이 원본 그대로 있다: 어디를 읽었는지를 가리키는 말이다(3차 독립 리뷰 뒤에 이 문장을 그렇게 고쳤다: 전의 글은 "식별자"도 넣지 않았다고 적었다).
- provider마다의 공식 surface(세션 목록, 인증 상태 조회, 구조화된 event, 사용량, telemetry): 공급자의 문서를 이 세션에서 읽지 않았다. 그래서 명세에 사실로 적지 않고 UNVERIFIED와 "P2-002–P2-004가 확인한다"로 적었다.
- GitHub-hosted runner의 label과 비용: 읽지 않았다(P2-010의 일로 적었다).
- Linux arm64 Control Plane의 VM_VERIFIED: "linux/arm64"라고 적은 기록은 없다. Compose의 build가 host의 architecture를 쓴다는 것(Makefile)과 두 Mac의 환경 기록이 arm64라는 것에서 얻은 것이다.

## 전달과 독립 리뷰

- 조정 agent가 이 branch를 고치지 않고 올렸다: **PR #52**(head `31946b1`).
- CI(`31946b1`): 다섯 job 모두 통과 — `linux amd64 (go, web, docs)` 3분 32초, `linux amd64 (integration)` 12분 43초, `linux amd64 (e2e)` 2분 36초, `linux amd64 (compose)` 1분 13초, `macos arm64 (go)` 6분 35초. 작성자는 CI를 직접 보지 않았다: 조정 agent가 전한 값이다.
- **독립 리뷰 1차(`31946b1`)**: Codex CLI — **FAIL**(high 2, medium 9, low 4). 새 문맥의 Claude reviewer — **PASS**(low 16). 둘 다 `31946b1`을 보았다. **이 task는 독립 리뷰를 지나지 않았다**: 고친 commit을 같은 reviewer들이 다시 본다. 판정과 등급은 reviewer의 것 그대로 적었고 작성자가 바꾸거나 뺀 것이 없다.
- 리뷰 보고서의 원문은 조정 agent가 가지고 있다(저장소에 넣을지는 조정 agent가 정한다).
- 1차 리뷰 뒤의 commit 셋(`0750c9a`, `409a1e9`, `d7a17c7`)을 조정 agent가 올렸고, main(`05edcbb`)을 들인 merge commit `6b17280`을 만들어 올렸다. PR #52의 head는 `6b17280`이 되었다.
- CI(`6b17280`, run 51511857204, pull_request): 다섯 job 모두 통과 — `linux amd64 (go, web, docs)` 3분 47초, `linux amd64 (integration)` 14분 50초, `linux amd64 (e2e)` 2분 36초, `linux amd64 (compose)` 1분 4초, `macos arm64 (go)` 7분 38초. 작성 agent가 2차 리뷰 뒤에 `gh pr checks 52`와 `gh run view`로 직접 본 값이다(그 run의 head가 `6b17280`이고 결론이 success라는 것까지).
- **독립 리뷰 2차(`6b17280`)**: Codex CLI — **FAIL**(새 결함 medium 2: M10, M11. low 2: L5, L6. 1차의 high 2와 medium 9는 모두 닫혔고 L1–L4도 닫혔다고 판정했다). 새 문맥의 Claude reviewer — **PASS**(1차의 L1–L16은 닫혔다고 판정했다. 새 결함 low 6: N1–N6). 둘 다 `6b17280`을 보았다. **이 task는 독립 리뷰를 지나지 않았다**: 한 reviewer의 판정이 FAIL이다. 2차의 결함을 한 번에 고쳤고 고친 commit을 같은 reviewer들이 다시 본다. 판정과 등급은 reviewer의 것 그대로 적었고 작성자가 바꾸거나 뺀 것이 없다.
- 2차 리뷰 뒤의 commit은 올라가지 않았다(작성 agent는 push하지 않는다). 그 commit의 CI와 재리뷰는 아직 없다. (그 뒤: 아래 세 줄.)
- 2차 리뷰 뒤의 commit 둘(`31c0047`, `dc3ac33`)을 조정 agent가 올렸다. PR #52의 head는 `dc3ac33`이다(작성 agent가 3차 리뷰 뒤에 `gh pr view 52`로 본 값).
- CI(`dc3ac33`, run 51517988651, pull_request): 다섯 job 모두 통과 — `linux amd64 (go, web, docs)` 3분 48초, `linux amd64 (integration)` 14분 35초, `linux amd64 (e2e)` 2분 11초, `linux amd64 (compose)` 1분 16초, `macos arm64 (go)` 7분 38초. 작성 agent가 `gh pr checks 52`와 `gh run view`로 직접 본 값이다(그 run의 head가 `dc3ac33`이고 결론이 success라는 것까지).
- **독립 리뷰 3차(`dc3ac33`)**: Codex CLI — **FAIL**(2차의 M10, M11, L5, L6은 닫혔다고 판정했다. 새 결함 medium 1: M12. low 3: L7, L8, L9). 새 문맥의 Claude reviewer — **PASS**(2차의 N1–N6은 닫혔다고 판정했다. 새 결함 low 8: R1–R8). 둘 다 `dc3ac33`을 보았다. **이 task는 독립 리뷰를 지나지 않았다**: 한 reviewer의 판정이 FAIL이다. 다음이 4차이므로 원인을 먼저 적었고(아래 "3차 독립 리뷰 뒤: 원인의 기록과 바꾼 방법") 3차의 결함을 한 번에 고쳤다. 고친 commit을 같은 reviewer들이 다시 본다. 판정과 등급은 reviewer의 것 그대로 적었고 작성자가 바꾸거나 뺀 것이 없다.
- 3차 리뷰 뒤의 commit은 올라가지 않았다(작성 agent는 push하지 않는다). 그 commit의 CI와 재리뷰는 아직 없다.
- 조정 agent가 3차 리뷰 뒤의 commit 셋(`3b44373`, `137b595`, `a1cb044`)을 확인했고, 올리지 않은 채 main `1053caa`(OPS-009)를 들인 merge commit `bcf9fd9`를 이 branch에 만들었다고 전했다(충돌은 `context/PROJECT_STATUS.md`의 끝 하나, 두 쪽의 줄을 다 두었다. 두 쪽이 함께 고친 파일 다섯에서 어느 쪽이 더한 줄도 빠지지 않았음을 script로 보았다고 한다: 조정 agent의 확인이고 작성 agent가 다시 돌린 것이 아니다). 작성 agent가 본 것: `git log --oneline -3`의 끝이 `bcf9fd9`이고 그 부모가 `a1cb044`와 `1053caa`다. `origin/agent/OPS-013-1`은 `dc3ac33` 그대로다.
- 그 위에 소유자 지시 33의 반영과 task OPS-009의 delivery 기록을 commit했다(아래 "소유자 지시 33"). **올라가지 않았다.** 4차 독립 리뷰와 그 commit의 CI는 아직 없다: 4차가 볼 것은 3차의 수정(`dc3ac33..a1cb044`), main을 들인 merge, 지시 33의 반영(gate 파일의 새 줄과 그 근거 포함), OPS-009의 delivery 기록이다.
- 조정 agent가 지시 33 뒤의 commit까지 올렸다: PR #52의 head는 `c3977c5`다(작성 agent가 4차 리뷰 뒤에 `gh pr view 52`와 `git rev-parse origin/agent/OPS-013-1`로 본 값). 위 줄의 "올라가지 않았다"는 그 글을 쓴 때의 상태다.
- CI(`c3977c5`, run 51529156916, pull_request): 다섯 job 모두 통과 — `linux amd64 (go, web, docs)` 3분 33초, `linux amd64 (integration)` 13분 36초, `linux amd64 (e2e)` 2분 34초, `linux amd64 (compose)` 1분 20초, `macos arm64 (go)` 7분 49초. 작성 agent가 `gh pr checks 52`와 `gh run view`로 직접 본 값이다(그 run의 head가 `c3977c5`이고 결론이 success라는 것까지).
- **독립 리뷰 4차(`c3977c5`)**: Codex CLI — **FAIL**(3차의 M12, L7, L8, L9는 닫혔다고 판정했다. 새 결함 medium 1: M13. low 3: L10, L11, L12). 새 문맥의 Claude reviewer — **PASS**(3차의 R1–R8은 닫혔다고 판정했다. 새 결함 low 6: S1–S6). 둘 다 `c3977c5`를 보았다. **이 task는 독립 리뷰를 지나지 않았다**: 한 reviewer의 판정이 FAIL이다. 다음이 5차이므로 원인의 기록에 먼저 더했고(아래 "4차 독립 리뷰 뒤: 원인의 기록에 더한 것") 4차의 결함을 한 번에 고쳤다. 고친 commit을 같은 reviewer들이 다시 본다. 판정과 등급은 reviewer의 것 그대로 적었고 작성자가 바꾸거나 뺀 것이 없다.
- 4차 리뷰 뒤의 commit(`1b10cab`부터)은 올라가지 않았다(작성 agent는 push하지 않는다). 그 commit의 CI와 재리뷰는 아직 없다.
- **merge의 승인.** 두 reviewer가 통과하고 CI가 통과한 뒤에 소유자에게 명시적인 merge 승인을 요청한다: reviewer의 판단으로 merge하지 않는다(조정 agent의 결정. 아래 "4차 독립 리뷰의 결함과 한 일"의 "gate 파일의 줄에 대한 두 reviewer의 답").

## 1차 독립 리뷰의 결함과 한 일

"한 일"은 작성자의 주장이다. 닫혔는지는 reviewer가 판정한다. 조정 agent가 결함마다 방향을 정했고(열네 가지), 그 방향이 해석인 곳은 ADR의 한계에 해석이라고 적었다.

| reviewer의 결함(등급은 reviewer의 것) | 한 일 | 있는 곳 |
|---|---|---|
| Codex H1 — telemetry 명세가 credential 수집의 예외를 허용한다 | 한 문장을 셋으로 갈랐다: credential·secret·API key·OAuth token은 예외도 켜는 설정도 승인 항목도 없이 모으지 않는다. 민감한 prompt는 지금의 redaction·전송 규칙 그대로. terminal 내용에만 보안 명세의 조건(동의·암호화·TTL)이 해당하고 그것을 켜는 것은 별도 승인(목록 12) | 관측 명세 "모으지 않는 것", ADR-039 결정 8·한계 9·목록 12, PRD CC-06·AT-CC-06, P2 prompt 38, task catalog P2-013, 차이 분석의 그 줄 |
| Codex H2 — 실행을 P2로 옮기면서 보내는 일에 걸린 보안 통제가 P3에 남았다 | 두 통제를 P2로 가져왔다: 보내기 직전의 인증서 상태 재확인, key 보호가 약하거나 확인되지 않은 Worker에 높은 위험의 run을 보내지 않는 것. 계약은 P2-001, 구현은 P2-012, 수용 시험 AT-CC-10·AT-CC-11. BL-044·BL-050의 해당 부분을 P2로 옮기는 변경을 적었다. P3의 scheduling·lease·fencing은 P3에 남는다 | Runtime 명세 "P2와 P3의 경계"·"P2-001이 고정할 계약" 4, ADR-039 결정 3·한계 10, ADR-013의 두 문장 끝의 주, PRD CC-10, task catalog P2-001·P2-012, P2 prompt 35, P3 prompt 25, `api/CONTRACTS.md`의 주, backlog 변경 목록 1절 |
| Codex M1, Claude L2 — APPROVAL_REQUIRED의 뜻이 어긋난다 | 허용의 규칙을 하나로 적었다(SUPPORTED이거나, 승인이 기록된 APPROVAL_REQUIRED만). 승인을 둘로 갈랐다(소유자의 사전 허가, 제품 안의 개별 승인: 뒤의 것이 앞의 것을 대신하지 못한다). 사람 없는 실행과 입력은 소유자가 그 provider에 대해 C2에 답하기 전에는 DISABLED_BY_POLICY | Runtime 명세 "지원 상태 다섯", ADR-039 결정 5·6·한계 11, PRD AT-CC-04, P2 prompt 33·36, task catalog P2-001·P2-005, 차이 분석의 Send Input 줄 |
| Codex M2, Claude L1 — run을 끝내는 목록이 lease 만료를 빼고, 기한의 조건이 prompt에서 빠졌다 | 목록이 기존의 필수 통제(lease 만료, 권한의 철회, 보안 봉쇄)를 대신하지 않는다고 적었다. "그 run에"와 "기한은 기본으로 없다"를 기한을 말하는 모든 곳에 넣었다. 해석이라는 것은 ADR-039 한계 4에 남겼고 아래 "소유자에게 확인을 구하는 읽기"에 올렸다 | Runtime 명세 "생존과 진행, 정체"·CANCELLED 줄·`RunSpec`, ADR-039 결정 7·한계 4, Worker 명세의 주, P2 prompt 37, P3 prompt 25, PRD CC-07·AT-CC-07, task catalog P2-012·P3-005 |
| Codex M3 — P2의 의존과 승인에 순환하는 선행 조건이 있다 | 선행 조건을 넷으로 갈랐다(설계 선행, 실제 호출·로그인의 허락, 사람 없는 실행의 결정, 실행 파일의 배포). task catalog의 줄마다 해당하는 것을 적었다. ADR-039 목록 7을 둘로 갈랐다(7: BL-227, 11: BL-164). 어느 task도 자기 결과가 있어야 내릴 수 있는 결정을 선행 조건으로 두지 않는다 | ADR-039 "별도 승인으로 남는 것"과 "선행 조건의 네 가지", task catalog의 머리글과 줄, Runtime 명세 "P2-001이 고정할 계약" 9, 차이 분석 3절, backlog 변경 목록 3절 |
| Codex M4 — 세션 모델이 Discovered 세션을 나타낼 수 없다 | run은 Managed 세션에만 있다. Discovered 세션은 AEOS의 run이 0개다. P2에서는 조회 전용이고 모든 제어 요청을 거절한다. 조건부 제어의 길은 P2에 없고 별도의 결정이다(목록 14) | Runtime 명세 "세션 모델", ADR-039 결정 4·한계 12·목록 14, PRD CC-03·AT-CC-03, UI 명세의 Active Sessions 줄, 차이 분석의 두 줄, P2 prompt 36, task catalog P2-012 |
| Codex M5, Claude L5 — Worker 업데이트와 rollback이 분석에서 끝난다, 맡은 task도 항목도 없다 | P2에 interface 계약(P2-001)과 OS별 부분의 검증 task(P2-016: 시험용 binary로 교체·보관·재시작·되돌리기)를 두었다. 서명·channel·배포·rollout은 별도 승인(목록 13)이고 그 전에는 제품에 업데이트를 시키는 길을 두지 않는다. 새 항목 N-18. BL-051과의 연결을 지웠다. network도 같은 규칙으로 interface를 갖는다 | Worker 명세의 표(두 줄)와 머리의 항목, ADR-040 한계 11, task catalog P2-016·P2-001·P2-006·P2-007, PRD XP-02, 차이 분석의 두 줄, backlog 변경 목록 N-18 |
| Codex M6, Claude L9 — console의 검증이 증거를 넘는다. 그 밖의 작은 부정확 | console을 셋으로 갈랐다(web build, binary에 든 것, 그 OS의 브라우저). cross build밖에 없는 칸은 NOT_VERIFIED. Go binary의 칸은 그대로. "Windows는 WSL2 없이도 돈다"를 목표의 말로, PROJECT_STATUS의 "나머지는 BUILD_VERIFIED 이하"를, metric library의 문장을 고쳤다 | 차이 분석 4절과 "확인한 것"의 `MISSING` 줄, ADR-040 적용 세부 1·한계 10, PRD 21행, 배포 명세, PROJECT_STATUS |
| Codex M7 — ADR-040이 P1의 성능 기준을 채웠다고 적는다 | 채웠다고 적지 않는다: Exit Criterion 17과 gate 항목 8은 부분, AT-008은 PARTIAL, 제품 Compose 정의대로 다시 재는 일이 남았다(BL-102). 측정을 마친 것과 기준을 채운 것은 다르다 | ADR-040 적용 세부 2의 표(AT-008 줄, PRD R1 줄) |
| Codex M8, Claude L3·L11 — 장비 대기 backlog가 검증을 몇 잃는다, NAS는 있다, Linux의 VM 단계가 없다 | 표에서 보지 않은 검증마다 항목과 열리는 조건을 적은 표를 두었다. 장비 대기는 없는 장비만이고 무엇이 없는지 적었다. NAS는 있고 검증에 쓰는 것이 소유자의 결정이다. Podman은 software다. Linux는 가진 VM에서의 단계(N-19)가 먼저다. P7-005의 결과가 중간 상태를 지우지 않는다 | 차이 분석 4절 "남은 검증과 그 backlog 항목", ADR-040 결정 8·9·한계 6, backlog 변경 목록(머리, N-09·N-10·N-11·N-15–N-17·N-19·N-20, 4절 끝), task catalog의 머리글과 P2-008·P7-005, P2 prompt 41 |
| Codex M9 — 승인 열이 열려 있는 소유자 결정과 어긋난다 | 승인을 넷으로 갈랐다([설계]·[결정]·[허락]·[merge]). 차이 분석의 "아니오"였던 네 줄에 BL-059·BL-022·BL-112·BL-081을 적었다. P2-006의 자원 값은 Worker 명세가 이미 적은 등록 때의 값까지이고 그 밖은 목록 3. P2-011의 실제 CLI 탐색은 BL-227 | task catalog의 머리글과 모든 줄의 승인 칸, 차이 분석 2절의 머리글과 그 줄들, ADR-039 목록 3, P7 prompt 23 |
| Codex L1, Claude L10 — Reference 조사의 확실성, 저장소에 출처가 없다 | 고친 것: Reference 열과 5절이 "조사의 보고"라는 것, "—"는 "보지 못했다"라는 것, 세 provider 줄의 Reference 칸, 3절의 "어느 Reference도 권한을 갖고 있지 않다"(A에 owner·member가 있다는 줄과 어긋났다). backlog로: 읽은 revision과 출처의 기록(N-21) | 차이 분석 2절 머리글·그 줄·3절·5절, backlog 변경 목록 N-21 |
| Codex L2 — 지금 상태의 말 셋이 tree와 어긋난다 | 셋 다 고쳤다: metric module은 간접 요구로 있다, `KeyStore`가 "유일한 interface"라는 말의 범위, 환경변수와 장비 경로가 "지금처럼 제외된다"는 말(지금 있는 것은 특정한 검사 둘이다) | 차이 분석 "확인한 것"·Credential Storage 줄, ADR-040 결정 3, 동기화 명세 |
| Codex L3 — 새 항목이 기존 항목과 겹치고 BL-071의 의존이 빠졌다 | N-04는 BL-049에, N-05는 BL-090·BL-187의 member에 합쳐 만들지 않는다(번호는 비워 두었다). BL-071을 adapter가 동기화 directory에 쓰기 시작하는 task의 선행으로 이었다 | backlog 변경 목록 1·2·4절, task catalog P2-002–004·P2-015, Runtime 명세 9 |
| Codex L4, Claude L8 — 전달 기록이 낡았다, commit 표가 셋이다 | PR #52, CI, 1차 리뷰를 조정 agent가 전한 그대로 적었다. commit 표에 네 commit을 다 적었다 | 이 README, ACTIVE_TASKS의 `delivery`, PROJECT_STATUS, HANDOFF |
| Claude L4 — ADR-011의 주가 P2-007에 그 범위 밖의 일을 준다 | 주를 고쳤다: Control Plane의 key와 CA 파일을 Windows에서 지키는 방식은 P2-007이 정하지 않는다 | ADR-011 한계 18의 주, ADR-040 한계 9, task catalog P2-007 |
| Claude L6 — D2에 대해 "지시 30이 답했다"는 말이 지시보다 많다 | 6항과 9항을 인용하고, 작성 agent의 읽기이며 P1 gate 보고서가 소유자에게 확인한다고 적었다 | ADR-040 적용 세부 2의 표, backlog 변경 목록(BL-047 줄, BL-211 줄) |
| Claude L7 — 소유자의 말로 인용한 문장이 기록에 없다 | 지시 28 §6·§12와 지시 29 §5의 문장 그대로로 바꿨다 | backlog 변경 목록의 "근거" |
| Claude L12 — "SSH 연결 종료"를 해당 없음으로 분류했다 | 작성 agent의 읽기라고 적고 소유자에게 확인을 구한다(아래). 새 항목 N-22 | Runtime 명세의 장애 표, 차이 분석의 그 줄, backlog 변경 목록 N-22 |
| Claude L13 — merge 순서(소유자 지시의 기록은 OPS-012에 있다) | 조정 agent의 일이다. 이 branch에서 한 것이 없다 | — |
| Claude L14 — 하위 요구사항이 기계가 읽는 추적에 없고 그것을 가진 항목도 없다 | 새 항목 N-23 | backlog 변경 목록 N-23, ADR-039 한계 8 |
| Claude L15 — PC 밖으로 나가는 event의 내용이 분류되어 있지 않다 | P2-001이 정하고, 정하기 전에는 metadata만 싣는다고 계약에 적었다. 새 항목 N-24 | Runtime 명세 `EventSink`, task catalog P2-001, backlog 변경 목록 N-24 |
| Claude L16 — task 표의 작은 어긋남 | Subagent Template은 P3(P3-003)이고 P2-015는 종류 여섯이다. task가 스스로 푸는 항목은 "의존"이 아니라 "푸는 항목"으로 적었다 | task catalog P2-015·P2-002–004, 동기화 명세, UI 명세, PRD CC-05 |

## 1차 독립 리뷰 뒤에 돌린 검사 (`0750c9a`, 2026-12-24)

작성자가 돌린 것이고 독립 리뷰가 아니다. CI는 push 뒤에 돈다(작성 agent는 push하지 않는다).

| 명령 | 결과 |
|---|---|
| `python3 scripts/validate_bundle.py` | exit 0. `PASS: 30 policies / 30 trace rows / 30 acceptance cases` |
| `mise exec -- make docs-check` | exit 0 (66 tests OK) |
| `mise exec -- make check` | exit 0 (web-check, go-check, docs-check, compose-check, contract-check) |
| `git diff --check origin/main..HEAD` | 출력 없음 |
| 지운 줄의 검사: `git diff -U0 origin/main..HEAD`의 `-` 줄마다 같은 파일의 `+` 줄 가운데 그것으로 시작하는 줄이 있는가 | `-` 줄 13개, 어긋난 것 0. 기존 문장은 그대로 있고 그 끝에 주가 붙었다(1차 리뷰 뒤에 더해진 것: ADR-013의 두 줄) |
| gate 파일의 `git diff --numstat origin/main..HEAD` | 삭제 0: AGENTS.md 1/0, CLAUDE.md 1/0, P2.md 13/0, P3.md 6/0, P4.md 4/0, P5.md 4/0, P6.md 3/0, P7.md 4/0 |
| 금지 경로의 diff(`.github`, `scripts`, `Makefile`, `db`, `internal`, `cmd`, `web`, `policies`, `evals`, 헌법, 추적표, GEMINI.md, P1 prompt) | 0개. `api/` 아래는 `api/CONTRACTS.md`(문서)뿐 |
| 더한 줄 1332개의 개인 정보 검사(IPv4 꼴, 홈 directory 경로, 임시 작업 경로, e-mail 꼴, 계정·host 이름, 장비의 기종 이름) | 걸린 줄 둘, 둘 다 값이 아니다: 이 README가 검사한 꼴을 적은 줄, 기존 PRD R1 문장의 인용 |
| `git merge-tree --write-tree --name-only HEAD origin/agent/OPS-012-1` (그때의 tip `0658bf6`) | 충돌 하나: `context/PROJECT_STATUS.md`(두 branch가 파일 끝에 줄을 더한다). 그 밖은 자동으로 합쳐진다 |
| `git merge-tree --write-tree --name-only HEAD origin/agent/OPS-009-1` (tip `e6614b6`) | 충돌 하나: `context/PROJECT_STATUS.md`(같은 이유) |
| `git merge-tree --write-tree --name-only HEAD origin/main` (`cb37a8b`) | 충돌 없음 |
| backlog 변경 목록과 registry의 대조 | `origin/agent/OPS-009-1`의 `e6614b6`(231개)과 견주었다. 목록이 가리키는 항목 51개가 모두 그 registry에 있다. 그 가운데 이 작업을 시작할 때의 registry(229개)에도 있던 49개는 제목·상태·우선순위·Phase·승인 구분이 그때와 같다. 나머지 둘은 그 뒤에 생긴 BL-230·BL-231이고 이 목록의 새 항목(N-01–N-24)과 겹치지 않는다. **그 뒤 그 branch가 `2f77ec3`(233개)으로 움직여 다시 견주었다**: 결과는 같고(49개의 다섯 값이 그대로다), 더해진 BL-232·BL-233은 이 목록과 겹치지 않는다. 목록의 머리와 3절을 `2f77ec3`에 맞춰 고쳤다(이 줄을 담은 commit) |
| `git status --short` | 출력 없음 |

1차 리뷰 뒤의 commit은 OPS-012 branch가 새로 건드린 줄(개발 방식 전환의 문서들, ADR-020, ADR-029, P1 계획, P5 prompt)이 있는 파일을 하나도 바꾸지 않았다(`git diff 31946b1..0750c9a`에 그 파일들이 없다).

**위 검사 뒤에 main이 움직였다.** OPS-012가 main에 들어와(PR #51) `origin/main`이 `cb37a8b`에서 `05edcbb`가 되었다. 이 branch의 base는 `cb37a8b` 그대로다(작성 agent는 rebase도 main의 merge도 하지 않았다). `409a1e9`에서 다시 본 것: `git merge-tree --write-tree --name-only HEAD origin/main`(`05edcbb`)의 충돌은 하나, `context/PROJECT_STATUS.md`다(main의 OPS-012 줄과 이 branch의 OPS-013 줄이 파일 끝의 같은 자리에 더해졌다: 두 줄을 다 두면 된다). 그 밖의 파일은 자동으로 합쳐지고 합쳐진 `context/ACTIVE_TASKS.yaml`은 JSON으로 읽힌다. `origin/agent/OPS-009-1`(`2f77ec3`)과의 충돌도 그 파일 하나다. main이 움직인 뒤의 diff는 base에서 잰다(`git diff origin/main...HEAD`): 위 표의 수(더한 줄, 지운 줄, gate 파일의 numstat)는 base `cb37a8b`에서 잰 것이다. merge 조건의 "base가 지금의 main"은 아직 아니다: main을 이 branch에 들이는 일과 그 뒤의 CI가 남았다. (그 뒤: 조정 agent가 main을 이 branch에 들였다 — merge commit `6b17280`. 그 commit의 CI는 다섯 job 모두 통과했다. 위 "전달과 독립 리뷰".) 소유자 지시 28·29·30의 기록(ADR-039·040의 link 셋)은 이제 main에 있다.

## 2차 독립 리뷰의 결함과 한 일 (`6b17280`을 본 리뷰)

"한 일"은 작성자의 주장이다. 닫혔는지는 reviewer가 판정한다. 결함마다의 방향은 조정 agent가 정했다. 등급은 reviewer의 것이다.

| reviewer의 결함(등급은 reviewer의 것) | 한 일 | 있는 곳 |
|---|---|---|
| Codex M10 (medium) — 고친 허락의 모델이 BL-227의 한 꼴을 뺐다: 소유자의 실제 Runtime 설정에 쓰는 검증 | 선행 조건 (나)와 목록 7을 두 꼴로 적었다: 실제 provider 호출과 실제 로그인, 그리고 소유자의 실제 Runtime 설정에 쓰는 검증(써도 되는 directory의 범위와 되돌리는 방법이 정해진 뒤). P2-015에 그 선행과 [허락]을 적고, 실제 설정에 쓰는 어느 task에나 해당한다고 적었다. BL-076의 merge 승인의 구분은 그대로 두었다. 임시 directory에서의 변환과 fake fixture는 그 허락 없이 한다. registry의 글은 `origin/agent/OPS-009-1`의 `2f77ec3`에서 직접 읽었다 | ADR-039 목록 7과 선행 조건 (나), task catalog의 머리와 P2-015·P2-002–004, Runtime 명세 "P2-001이 고정할 계약" 9, `prompts/phases/P2.md`의 별도 승인 줄, backlog 변경 목록의 BL-227·BL-076 줄, 차이 분석 2절의 "추가 승인" 열의 설명 |
| Codex M11 (medium) — event의 내용을 내보내는 허락이 backlog의 제안에만 있다 (Claude N3과 같은 것) | event의 schema를 정하는 것은 그 내용을 PC 밖으로 내보내도 된다는 허가가 아니라고 계약에 적었다: 기본은 metadata만이고, 어느 종류든 내용이 PC를 떠나는 것은 소유자가 그 범위를 정한 뒤다. **목록에 새 항목 15로 더했다**(기존 항목의 확장이 아니다. 1–14의 번호는 바뀌지 않아 다른 문서의 번호를 고칠 것이 없다). 계약과 fake test는 실제 내용 없이 한다. credential, redaction, terminal 내용(12), 장비 밖 telemetry(1), Discovered metadata(6), console로 가는 API event의 한계는 그대로다 | Runtime 명세 `EventSink`와 "P2와 P3의 경계", ADR-039 결정 8과 목록 15, task catalog P2-001·P2-012의 승인 칸, PRD CC-06과 AT-CC-06, `prompts/phases/P2.md`, backlog 변경 목록 N-24 |
| Codex L5 (low) — BL-038의 처분이 그 대상을 범위에서 뺀 task를 가리킨다 | member 18(Control Plane의 CA 파일)을 P2-007로 옮기지 않는다고 고쳤다: Windows native의 Control Plane이 범위에 드는지의 결정(ADR-040 한계 9)에 딸린 조건부 항목이다. Worker의 key와 state 보호는 N-02로 P2-007에 그대로 있다 | backlog 변경 목록 2절의 BL-038 member 18 줄 |
| Codex L6 (low) — catalog가 mobile 기기가 없다는 것을 정해진 사실처럼 적는다 | P7-005의 의존 칸에서 mobile·tablet을 "없는 것"에서 빼고 "있는지 저장소에 기록이 없다"로 적었다(N-17, 플랫폼 표와 같게). viewport test는 P2-014에 그대로 있다 | task catalog P7-005 |
| Claude N1 (low) — "승인 전에 만들지 않는다"와 [merge]의 어긋남 | 한 구절을 더했다: [결정]·[허락]은 그 결정이나 허락 전에 만들거나 하지 않고, [merge]인 변경은 그 task의 branch에서 만들어 리뷰와 CI를 마치고 main에 들어가기 전에 승인을 기다린다 | `prompts/phases/P2.md`의 별도 승인 줄 |
| Claude N2 (low) — 실행 중인 run이 있는 동안의 철회: P2에 장치도 task도 수용 시험도 없다 | 계약 4에 그 경우를 넣었다. lease가 없는 P2에서 지금 있는 것은 둘(폐기된 인증서의 stream이 다음 heartbeat에서 닫히는 것, 취소 message)이고, P2-001이 그 둘을 넘는 장치 없이 길을 정한다(Control Plane이 무엇을 보내는가, 다시 붙지 못하는 Worker가 자기 run을 어떻게 하는가, 기록이 어떻게 닫히는가). 수용 시험 AT-CC-12를 더했고 필수이며 P2-012가 가진다. 새 항목 N-25 | Runtime 명세 "P2-001이 고정할 계약" 4와 "생존과 진행, 정체", PRD CC-10, task catalog P2-001·P2-012, ADR-039 한계 14, backlog 변경 목록 N-25 |
| Claude N3 (low) — 어느 event 종류가 내용을 싣는지를 누가 정하는가 | Codex M11과 같이 고쳤다 | 위 M11의 줄 |
| Claude N4 (low) — Discovered 세션이 보이는 상태가 정해져 있지 않다 | 계약 3에 넣었다: run이 없어 `RunStatus`가 없으므로 어느 상태를 무엇을 근거로 보이는지(공식 목록 수단의 metadata뿐)와 근거가 없을 때의 값(UNKNOWN)을 P2-001이 정한다. 새 항목 N-26 | Runtime 명세 "P2-001이 고정할 계약" 3, task catalog P2-001·P2-012, backlog 변경 목록 N-26 |
| Claude N5 (low) — "Linux amd64 장비가 없다"고 적었으나 저장소가 NAS를 Linux x64 장비로 기록한다 | N-11의 NAS와 같은 꼴로 고쳤다: 장비는 기록되어 있고, 세션 없는 Linux의 Worker 검증에 맞는지와 써도 되는지는 열려 있으며 소유자의 결정이다. 장비 대기로 적지 않는다. desktop의 Secret Service 부분은 장비 대기 그대로다 | 차이 분석 4절의 남은 검증 표와 그 아래 문장, ADR-040 한계 6, task catalog P7-005, backlog 변경 목록의 머리·BL-047·N-11·4절의 요약 |
| Claude N6 (low) — merge 뒤의 기록이 한 걸음 늦다 | 두 ADR의 머리에서 "이 branch에는 아직 없다"를 뺐다. commit 표에 `409a1e9`, `d7a17c7`, merge `6b17280`을 적었다. 2차 리뷰와 `6b17280`의 CI를 적었다 | ADR-039와 ADR-040의 머리, 이 README, ACTIVE_TASKS의 `delivery`, HANDOFF, PROJECT_STATUS |

Claude reviewer가 결함이 아니라고 적고 남긴 것 둘: (1) BL-112의 목표 Phase가 registry(P2)와 이 목록(P7-001의 설계 선행)에서 다르다 — backlog 변경 목록의 그 줄에 맞춰야 한다는 주를 더했다. (2) `prompts/phases/P2.md`의 "모으지 않는다"는 telemetry의 뜻이고 Runtime 명세의 기존 credential 참조(vault 경로)를 말하지 않는다 — 고치지 않았다(그 reviewer도 결함으로 적지 않았다).

Codex의 보고서가 M10과 함께 적은 것: `prompts/phases/P2.md`의 별도 승인 줄을 M10에 맞출 것 — 맞췄다(gate 파일이고 더하기만 했다: 아래 "2차 독립 리뷰 뒤에 gate 파일에 더한 것").

### 2차 독립 리뷰 뒤에 gate 파일에 더한 것

main(`05edcbb`)에 대해 더하기만 했다(삭제 0). 이 변경이 전에 더한 줄 안에 구절을 더한 것과 새 줄이다. **2차 reviewer들은 아래를 보지 않았다.**

| 파일 | 더한 것 |
|---|---|
| `prompts/phases/P2.md` | 머리 줄에 Reference 재확인의 구절(지시 32, ADR-039 적용 세부 8). 별도 승인 줄에 [결정]·[허락]·[merge]의 구절(N1), 소유자의 실제 Runtime 설정에 쓰는 검증(M10), run의 event의 내용을 PC 밖으로 싣는 것(M11) |
| `prompts/phases/P3.md`–`P7.md` | 파일마다 한 줄: Reference의 재확인(지시 32, ADR-039 적용 세부 8)을 가리킨다. P2의 줄에 기대지 않고 파일마다 둔 까닭: Phase의 prompt는 그 Phase에서 따로 읽힌다 |
| AGENTS.md, CLAUDE.md | 2차 리뷰 뒤에 바꾼 것 없음 |

## 소유자 지시 32 — Reference 분석의 기술적 근거 보완

지시는 2차 독립 리뷰 중에 왔다. 요구: 넷 각각에 대해 URL과 commit, 읽은 파일, 핵심 module·interface·function, 내부 동작과 흐름, 장점과 한계, AEOS가 채택한 설계와 채택하지 않은 설계, 관련 ADR·Requirement ID·Task ID를 기존 Reference 분석 문서에 보완한다. 처음부터 다시 조사하지 않는다. 기록으로 확인되지 않는 분석 이력을 추정해 적지 않는다. P2부터의 구현 때 Reference를 다시 확인하고 독립적으로 설계·구현한다. license와 보안 정책은 그대로다. P1을 늦추지 않는다.

**한 일**

- **지시의 기록**: `context/audits/2026-12-24_OWNER_INSTRUCTION_32.md`.
- **[Reference 분석](../../../docs/architecture/REFERENCE_ANALYSIS.md)**(새 문서)을 차이 분석 5절의 보완으로 두었다. 5절 안에 넣지 않은 까닭: 5절은 한 화면의 요약 표이고 보완은 프로젝트마다 일곱 항(파일 목록과 읽은 범위 포함)이어서 5절에 넣으면 차이 분석의 대부분이 Reference의 내부가 된다. 5절에는 프로젝트별 표(URL, commit, `LICENSE`가 적은 것, 가리키는 곳)와 재확인으로 달랐던 곳을 더했다.
- **프로젝트마다 1–7항**은 조사 agent의 기록을 옮긴 것이다. 작성 agent는 네 저장소를 읽지 않았다.
- **프로젝트마다 8항과 9항**(AEOS에 채택한 설계와 채택하지 않은 설계, 관련 ADR·Requirement ID·Task ID)은 작성 agent가 적었다: 6항의 생각 80개를 ADR-039, ADR-040, 명세, PRD의 하위 요구사항, task catalog에 대어 보았다. 지금 있는 결정의 대응이고 설계를 바꾸지 않았다.

  | | 생각 | 채택 | 바꿔서 채택 | 채택하지 않음 | 대응하는 결정 없음 | 갈림 |
  |---|---|---|---|---|---|---|
  | Overseer | 20 | 4 | 2 | 8 | 3 | 3 |
  | Trizano | 21 | 3 | 4 | 8 | 4 | 2 |
  | Paseo | 20 | 3 | 3 | 8 | 5 | 1 |
  | Agent Dashboard | 19 | 3 | 1 | 7 | 7 | 1 |
  | 합 | 80 | 13 | 10 | 31 | 19 | 7 |

  (3차 독립 리뷰 뒤의 수다. 2차 뒤에는 Overseer가 9와 2, 합이 32와 18이었다: Overseer 피-3을 "채택하지 않음"에서 "대응하는 결정 없음"으로 고쳤다.)

  "채택" 13 가운데 여섯은 Reference를 보기 전부터 AEOS에 있던 같은 쪽의 결정이나 구현이고 가져온 것이 아니다(그 줄에 그렇게 적었다). 나머지 일곱은 차이 분석 5절이 "가져오는 생각"으로 적었던 것이다. "대응하는 결정 없음" 19와 "갈림" 7은 그 문서에 줄마다 있다: 그 기능을 구현하는 task가 다시 읽는다. task의 설계로 정하는 것은 그 결정이 그 task의 몫인 줄뿐이고, 줄의 대상이 소유자의 결정이나 별도 승인에 걸린 것이면 그 결정 뒤다(그 문서 "8–9항의 수" 아래의 문단이 그런 줄을 적는다). 그 가운데 하나는 "피할 것"인데 지금의 결정이 같은 쪽인 것이다: Agent Dashboard의 "daemon이 끝나면 모든 세션을 닫는다"에 대해 P2의 run은 "Worker의 종료"로 끝난다(ADR-039 결정 7). 그것을 피하기로 한 결정은 없다.
- **구현 때의 재확인 규칙**을 ADR-039 적용 세부 8로 한 번 적고, task catalog의 P2+ 머리, Reference 분석의 프로젝트별 "관련 task"(9항), P2–P7 prompt에서 가리켰다.
- **backlog의 N-21**(조사의 출처가 저장소에 없다)은 대부분 풀렸다고 고치고 남은 부분만 항목으로 두었다(조사가 열지 않은 파일과 ◇의 서술, provider surface의 공식 여부, 실제 동작).
- ADR-039 결정 2의 "읽은 revision과 license 원문의 발췌는 이 저장소에 없다"를 그 문서를 가리키게 고쳤고, 한계 13(분석의 근거의 한계)을 더했다.

**지금 다시 확인한 것과 받아 쓴 것**

- 조사 agent가 이번 보완에서 다시 연 파일은 Overseer 7, Trizano 24, Paseo 14, Agent Dashboard 3개다. 앞선 조사에서만 연 파일은 46, 8, 12, 20개다(조사 agent가 직접 연 것만 센 수). 많은 파일은 일부만 읽었고 읽은 범위가 파일마다 적혀 있다.
- Trizano와 Paseo의 앞선 조사는 대부분 위임한 조사가 읽었다. 그것에만 기댄 서술은 ◇이고 직접 확인된 것이 아니다. 8항에서 ◇의 줄은 그렇게 적었고 그 줄을 근거로 "AEOS가 채택했다"고 적지 않았다.
- 작성 agent가 다시 확인한 것은 AEOS 쪽뿐이다: 8항의 근거로 든 결정과 명세의 문장을 이 branch의 글에서 읽었다. Reference 쪽의 어느 문장도 작성 agent가 확인한 것이 아니다.

**부록의 세 곳(재확인이 앞선 조사와 달랐던 곳)**

1. Agent Dashboard의 agent 상태 값은 둘이 아니라 셋이다(`active`, `closed`, `stopped`).
2. Overseer에 대해 근거의 위치로 적혔던 파일 가운데 연 기록이 없는 것이 있다(목록은 그 문서 1.7). 그 파일들은 "읽은 파일"에 넣지 않았다.
3. Paseo의 `plugins/` 아래 directory는 21개이나 모두 기본 내장인지는 확인되지 않았다.

차이 분석 5절의 표는 이 셋을 그대로 되풀이한 문장을 갖고 있지 않아서 표의 글은 고치지 않았고, 5절에 "재확인으로 고친 것과 이 표의 한계"를 더해 셋을 적었다. B와 C의 줄 가운데 위임 조사에 기댄 서술이 어느 것인지도 거기에 적었다.

**확인되지 않은 채로 남은 것**

- 넷의 실제 동작: 아무것도 실행하지 않았다.
- 그 프로젝트들이 쓰는 provider surface가 공급자가 공식으로 지원하는 것인지: 공급자의 문서를 보지 않았다. Reference가 그 surface를 쓴다는 것을 공식 지원의 근거로 적지 않았다(P2-002–P2-004가 확인한다).
- 조사가 열지 않은 파일과 일부만 읽은 파일의 나머지(프로젝트마다 7항).
- 새로 적힌 관찰 둘(고친 것이 아니다): Overseer의 장비 쪽은 연결이 끊긴 동안의 event를 버린다, Paseo의 architecture 문서는 code보다 뒤처진 곳이 있다.

**3차 독립 리뷰 뒤에 그 문서에서 바꾼 것**: "읽는 법"의 표시 없는 문장의 뜻과 표시 둘([앞선 보고], [확인되지 않음]), Overseer 피-3의 판정과 수, 소유자의 글의 인용 둘, 실제 Runtime 설정·목록 3·목록 13에 관한 줄 다섯의 조건, "관련 task" 표가 색인이라는 문장, 마지막 문단(위 "3차 독립 리뷰의 결함과 한 일").

**옮기면서 바꾼 것**(그 문서의 끝에도 있다): "나"를 "조사 agent"로, 머리의 "읽는 법"을 다시 적음, 6항에 번호, 그 프로젝트들의 글자 그대로의 문구 여섯(오류 문구 둘, frame의 표기, 환경 변수 값의 표기, 화면의 글 둘)을 설명으로, loopback 주소의 숫자 표기 둘을 말로. 뺀 내용은 없다. 그 저장소들 안의 AI용 지시는 조사 agent가 따르지 않았다고 보고했고 그 문장을 수행 방식에 두었다.

**하지 않은 것**: 설계의 변경, 새 task, P1의 일, Reference 저장소의 재조사. `LICENSE`의 저작권 표기(사람의 이름 둘)는 그 파일이 적은 그대로 옮겼다: license의 표기다.

## 2차 독립 리뷰 뒤에 돌린 검사 (`31c0047`, 2026-12-24)

작성자가 돌린 것이고 독립 리뷰가 아니다. CI는 push 뒤에 돈다(작성 agent는 push하지 않는다). main은 `05edcbb`, 이 branch와 main의 merge base도 `05edcbb`다(조정 agent의 merge `6b17280` 뒤).

| 명령 | 결과 |
|---|---|
| `python3 scripts/validate_bundle.py` | exit 0. `PASS: 30 policies / 30 trace rows / 30 acceptance cases` |
| `mise exec -- make check` | exit 0 (web-check, go-check, docs-check, compose-check, contract-check. docs-check는 그 안에서 돈다) |
| `git diff --check origin/main..HEAD` | 출력 없음 |
| 지운 줄의 검사: `git diff -U0 origin/main...HEAD`의 `-` 줄마다 같은 파일의 `+` 줄 가운데 그것으로 시작하는 줄이 있는가 | `-` 줄 13개, 어긋난 것 0(1차 뒤와 같은 13줄이다: 2차 뒤에 main의 글을 지운 것이 없다) |
| gate 파일의 `git diff --numstat origin/main...HEAD` | 삭제 0: AGENTS.md 1/0, CLAUDE.md 1/0, P2.md 13/0, P3.md 7/0, P4.md 5/0, P5.md 5/0, P6.md 4/0, P7.md 5/0. P2.md의 13은 그대로다(이 변경이 더한 줄 안에 구절을 더했다). P3–P7은 한 줄씩 늘었다 |
| 금지 경로의 diff(`.github`, `scripts`, `Makefile`, `db`, `internal`, `cmd`, `web`, `policies`, `evals`, 헌법, 추적표, GEMINI.md, P1 prompt, P1 gate 보고서, ADR-038) | 0개. `api/` 아래는 `api/CONTRACTS.md`(문서)뿐이고 2차 뒤에 바꾸지 않았다 |
| 더한 줄 2295개(`origin/main...HEAD`)의 개인 정보 검사(IPv4 꼴, 홈 directory 경로, 임시 작업 경로, e-mail 꼴, 계정·host 이름, 장비의 기종 이름, GitHub의 계정 경로) | 걸린 줄 14. 열둘은 Reference 네 저장소의 공개 URL이다(차이 분석 5절의 표 넷, Reference 분석의 표 넷과 1항 넷): 지시 32가 적으라고 한 것이고 이 프로젝트의 계정이 아니다. 나머지 둘은 1차 때와 같은 줄이고 값이 아니다(이 README가 검사한 꼴을 적은 줄, 기존 PRD R1 문장의 인용). Reference 분석에 주소의 숫자, 홈 경로, 임시 경로, e-mail은 없다 |
| 바뀐 문서의 상대 link(504개)가 가리키는 파일이 있는가 | 없는 것 0 |
| `context/ACTIVE_TASKS.yaml`을 JSON으로 읽기, 바뀐 파일의 UTF-8 | 읽힌다 |
| 지시 32의 기록과 조정 agent가 준 원문의 대조(`diff`) | fence 안의 글이 같다 |
| Reference 분석을 만드는 script의 확인 | 조사 agent의 기록에서 바꾸려던 문구가 정한 수만큼만 있었다(1인칭 표현 12곳, 글자 그대로의 문구 6곳, 주소의 숫자 2곳). 8항의 줄 수가 6항의 줄 수와 같다(20, 21, 20, 19). 판정의 수는 줄에서 세었다 |
| backlog registry의 tip | `origin/agent/OPS-009-1`은 `2f77ec3` 그대로다(다시 견줄 것이 없다). BL-227·BL-076·BL-038·BL-112의 글은 그 commit에서 읽었다 |
| `git status --short` | 출력 없음 |

`31c0047`의 범위: `git diff --shortstat 6b17280..31c0047`은 파일 19개, 더한 줄 1002, 지운 줄 64다(지운 줄은 이 변경이 전에 더한 줄을 고친 것이고 main의 글이 아니다).

## 3차 독립 리뷰 뒤: 원인의 기록과 바꾼 방법 (ADR-035 결정 7, 적용 세부 5)

3차의 결함을 고치기 전에 적었다. 다음 리뷰가 4차다.

- **되풀이된 꼴.** 조정 agent는 2차와 3차의 medium 셋(M10, M11, M12)이 한 꼴이라고 보았다: 이미 다른 자리에서 구속하는 승인·선행 조건을 새로 쓴 요약이 자기 말로 다시 적었고, 다시 적은 글이 그 규칙보다 좁거나 넓었다. 작성 agent는 M10과 M12에 대해 그대로 동의한다. M10은 1차 뒤에 고쳐 적은 허락의 모델이 registry의 BL-227이 처음부터 갖고 있던 둘째 꼴(소유자의 실제 Runtime 설정에 쓰는 검증)을 뺐다(좁았다). M12는 2차 뒤에 새로 쓴 Reference 분석의 한 줄이 BL-076의 merge 승인을 그 검증의 선행 조건으로 적었다(넓었고, 그 승인은 사전 검증 뒤에 오므로 순환이었다). M11은 같은 뿌리의 반대쪽이다: 조건(event의 내용을 PC 밖으로 싣는 것은 소유자가 범위를 정한 뒤)이 구속하지 않는 자리(backlog 변경 목록의 N-24)에만 있었고 구속하는 목록에 없었다. 셋의 공통점은 **같은 조건이 여러 문서에 작성 agent의 말로 따로 적혀 있고, 어느 것이 원본인지와 나머지를 원본에 대어 보는 절차가 없었다**는 것이다.
- **분류**(결정 7의 일곱 가운데). **수정이 만든 새 결함**이다: 셋 다 앞 회차의 수정이나 그 회차에 새로 쓴 글에서 나왔다(M10은 1차의 수정, M11은 1차 뒤에 더한 N-24, M12는 2차 뒤에 쓴 Reference 분석의 8항). 그 밑의 구조의 원인은 **지나치게 복잡한 구성**이다: 승인·선행 조건 하나가 ADR, task catalog, 명세, phase prompt, 차이 분석, backlog 변경 목록, Reference 분석, 이 문서에 되풀이되어 한 곳을 고치면 다른 곳이 어긋난다. 같은 원인이 두 회차에 나왔으므로 결정 7대로 증상 하나를 고치는 데서 멈추지 않고 구성을 다시 본다. 첫 리뷰의 누락이나 reviewer 사이의 기준 불일치로 보지 않는다: 이 셋에 대해 두 reviewer의 판정이 서로 어긋난 것이 없다.
- **바꾸는 방법.**
  1. 조건의 원본을 정해 적는다. 별도 승인과 선행 조건의 원본은 ADR-039 "별도 승인으로 남는 것"(1–15)과 "선행 조건의 네 가지"이고, task마다의 조건의 원본은 task catalog의 그 task 줄의 "의존"·"승인" 칸이다. backlog 항목 자체의 조건의 원본은 registry다(`origin/agent/OPS-009-1`의 `context/BACKLOG.yaml`. 아직 main에 없다). (2026-12-24의 주: 이 글을 쓴 뒤에 registry가 main에 들어왔다 — PR #48, `1053caa`. 원본은 이제 main의 `context/BACKLOG.yaml`이다.)
  2. 구속하지 않는 글과 대응표(Reference 분석의 8·9항, 차이 분석, backlog 변경 목록, 이 문서)는 승인·선행 조건이 필요한 곳에서 **원본의 칸을 가리킨다.** 조건을 자기 말로 다시 적지 않는다. 문장의 뜻 때문에 다시 적어야 하면 원본에 대어 본다.
  3. 이 변경이 더한 글 전체에 그 대조를 한 번 한다: Reference 분석의 8·9항, 차이 분석, backlog 변경 목록, phase prompt에 더한 줄에서 "언제 해도 되는가, 무엇이 먼저인가, 누가 승인하는가"를 말하는 문장을 뽑아 원본에 대어 보고 다른 것을 고친다. 방법과 수는 아래 "3차 독립 리뷰의 결함과 한 일"의 "한 번의 대조"에 있다.
- **지킬 불변조건**: 구속하지 않는 글이 적은 승인·선행 조건은 원본의 칸보다 좁지도 넓지도 않다. 이것을 기계가 보는 test는 두지 못했다: 문장의 뜻을 대어 보는 일이고, 검증 script를 더하는 것은 gate 파일의 변경이어서 이 task가 하지 않는다. 위의 대조는 작성 agent가 읽어서 한 대조이고 독립 reviewer의 확인이 아니다.

## 별도 승인 목록의 번호

ADR-039 "별도 승인으로 남는 것"은 열에서 열넷이 되었고, 2차 독립 리뷰 뒤에 열다섯이 되었다(더한 것: 15 Managed 세션의 run이 내는 event의 내용을 PC 밖으로 싣는 것. 1–14의 번호는 그대로다. 7에는 BL-227의 둘째 꼴 — 소유자의 실제 Runtime 설정에 쓰는 검증 — 을 적어 넣었다: 새 항목이 아니라 그 항목이 처음부터 가진 것이다). 아래는 1차 리뷰 뒤의 기록이다. 열넷이 된 때: 1–6과 8–10은 번호와 내용이 그대로다. 7은 둘로 갈랐다: 7은 실제 provider 호출과 실제 로그인의 허락(BL-227), 11은 ADR-020 C2(BL-164). 더한 것: 12 terminal 내용의 기록, 13 Worker 업데이트의 서명·channel·배포·rollout, 14 밖에서 시작된 세션의 제어. **어느 것도 승인된 것이 아니다.** credential·secret·API key·OAuth token의 수집은 이 목록에 없다: 승인으로도 열지 않는다.

## 3차 독립 리뷰의 결함과 한 일 (`dc3ac33`을 본 리뷰)

"한 일"은 작성자의 주장이다. 닫혔는지는 reviewer가 판정한다. 결함마다의 방향은 조정 agent가 정했다. 등급은 reviewer의 것이다. Codex CLI는 2차의 M10, M11, L5, L6을 닫혔다고 판정했고, 새 문맥의 Claude reviewer는 2차의 N1–N6을 닫혔다고 판정했다. Codex CLI는 소유자 지시 32가 실질적으로 채워졌다고 보았고, gate 파일에 더한 구절이 소유자가 글로 준 승인의 범위 안이라고 판단했다: reviewer의 판단이고 소유자를 대신한 승인이 아니다. Codex CLI는 이 문서에 3차부터의 원인 기록이 없다는 것과 delivery의 "올라가지 않았다"가 낡았다는 것도 적었다: 앞의 것은 위 절이고, 뒤의 것은 "전달과 독립 리뷰"와 ACTIVE_TASKS의 delivery를 고쳤다.

| reviewer의 결함(등급은 reviewer의 것) | 한 일 | 있는 곳 |
|---|---|---|
| Codex M12 (medium) — Reference 분석의 Trizano 피-7 줄이 BL-076의 merge 승인을 실제 Runtime 설정에 쓰는 검증의 선행으로 적는다 | 승인의 자리 둘을 갈라 적었다: 소유자의 실제 Runtime 설정에 쓰는 검증은 ADR-039 목록 7(BL-227: 써도 되는 directory의 범위와 되돌리는 방법)의 허락 뒤에 한다. BL-076의 변환은 사전 검증을 마친 뒤 merge 때 따로 명시 승인을 받는다(ADR-029): 그 승인은 그 검증의 선행 조건이 아니다. 조건의 원본으로 task catalog의 P2-015 줄을 가리켰다. 같은 꼴의 줄 하나(Agent Dashboard 피-6: "BL-076의 절차 뒤에만")를 대조에서 찾아 같이 고쳤고, Overseer 참-9는 조건을 다시 적지 않고 P2-015 줄을 가리키게 했다 | Reference 분석 2.8의 피-7, 4.8의 피-6, 1.8의 참-9 |
| Codex L7 (low) — 차이 분석이 BL-227을 실제 CLI 단계만의 것으로 적은 곳이 남았다 | 3절의 선행 조건 문장을 두 꼴로 적었고(실제 CLI 검증 단계, 소유자의 실제 Runtime 설정에 쓰는 검증 단계), 2절의 설정 변환 줄의 "추가 승인" 칸에 7과 merge 때의 승인을 적었으며, 3절의 backlog 대응 표의 BL-076 줄과 BL-227 줄을 고쳤다. "추가 승인" 열의 설명에 그 열이 색인이고 조건의 원본은 task catalog의 칸이라는 것, 7은 기능이 아니라 검증 단계에 걸린다는 것을 적었다 | 차이 분석 2절의 "추가 승인" 열의 설명과 설정 변환 줄, 3절 "P2 시작 전 확정해야 하는 계약"과 "기존 Backlog와 중복되는 항목" |
| Codex L8 (low) — 플랫폼 표의 Linux amd64 Worker 칸이 "실장비 없음"이라고 적는다 | 남은 한계를 그대로 적었다: 실제 장비에서는 돌려 보지 않았다, 세션 없는 Linux amd64의 장비로는 NAS가 기록되어 있고 맞는지와 써도 되는지가 소유자의 결정이다, desktop이 있는 Linux 실장비는 없다(장비 대기). 아래 표와 ADR-040 한계 6의 글과 같다 | 차이 분석 4절 Go binary 표의 Linux amd64 줄 |
| Codex L9 (low), Claude R7 (low) — "읽는 법"이 표시 없는 문장을 code에서 본 것이라고 적는데, 본문을 읽지 않았다고 적힌 함수의 동작을 적은 문장이 있다 | "읽는 법"을 읽은 깊이가 받치는 만큼으로 고쳐 적었다: 표시 없는 문장은 2항에 적힌 깊이로 읽은 것에 기대고, 표시가 없다는 것이 본문을 읽어 확인했다는 뜻이 아니다. 문장 다섯에 표시를 붙였다. 조사 agent의 기록이 "앞선 조사의 서술뿐"이나 "앞선 조사에서 … 확인"이라고 적은 둘(1.4 (다)의 `foldEvent`, 4.4 (나)의 환경 변수)은 **[앞선 보고]**, 기록으로 어느 쪽인지 가릴 수 없는 셋(2.4 (다)·(라)·(사))은 **[확인되지 않음]**이다. 4.4 (나)의 줄 범위가 4.7의 것과 다르다는 것은 가리지 않고 그대로 적었다. 2.6과 2.8의 피-4 줄에 그 관찰이 확인되지 않았고 판정은 AEOS의 규칙에 기댄다고 적었다. Reference 저장소를 다시 열지 않았다. 서술 자체는 고치지 않았다 | Reference 분석 "읽는 법", 1.4 (다), 2.4 (다)·(라)·(사), 2.6·2.8의 피-4, 4.4 (나), "옮기면서 바꾼 것" |
| Claude R1 (low) — "관련 task" 표가 규칙보다 좁다 | 그 표가 출발점의 색인이고 전부가 아니라고 적었다. 그런 task에 드는 경우 둘을 더했다: 그 task의 기능의 줄에 차이 분석의 "Reference" 열이 글자를 적은 task(지금 표에 없는 것은 P2-010, P3-002, P3-005, P3-008, P6-004, P7-001: script로 세었다), 시작할 때 스스로 확인해서 대응하는 구현을 찾은 task. 표에 없다는 것이 재확인을 건너뛰는 까닭이 되지 않는다 | ADR-039 적용 세부 8(첫 문단과 "범위"), task catalog의 "구현 때의 Reference 재확인" 문단, Reference 분석의 9항 넷 |
| Claude R2 (low) — 소유자의 말로 인용한 둘이 소유자의 글이 아니다 | 기록의 글 그대로 고쳤다: 지시 28 §4 "AI Credential 자체는 중앙 서버로 수집하지 않는다.", "장비별 인증 상태 및 Credential Reference만 관리한다."(절 번호도 §3에서 §4로), 지시 28 §2 "검증되지 않은 외부 설치 스크립트를 실행하지 않는다." | Reference 분석 1.8의 피-4, 피-8 |
| Claude R3 (low) — "식별자를 저장소에 넣지 않는다"는 두 문장이 새 문서와 어긋난다 | 두 문장을 ADR-039 결정 2에 맞췄다: code, protocol과 schema의 정의, 화면의 글, asset을 넣지 않고, 식별자를 AEOS의 API로 옮기지 않는다. 파일·type·함수의 이름은 어디를 읽었는지를 가리키는 말로 적혀 있다 | 차이 분석 5절의 머리 문단, 이 문서 "확인한 것과 받아 쓴 것" |
| Claude R4 (low) — 마지막 문장이 "대응하는 결정 없음"의 줄을 모두 task의 설계에 맡긴다 | task의 설계로 정하는 것은 그 결정이 그 task의 몫인 줄뿐이라고 고쳤다. 줄의 대상이 소유자의 결정이나 별도 승인에 걸린 것이면 그 결정 뒤이고, 그런 줄을 이름으로 적었다. 다른 Phase의 일인 줄과 task가 적히지 않은 줄도 따로 적었다 | Reference 분석 "8–9항의 수" 아래 문단, 이 문서 "소유자 지시 32" |
| Claude R5 (low) — Overseer 피-3의 판정이 그 뜻과 어긋난다 | "대응하는 결정 없음"으로 고치고 가까운 규칙을 적었다(registry의 목록은 revision에서 온다, 결정 4의 금지는 세션 파일과 credential 파일에 대한 것이다, PC에서 읽는 것을 넓히는 일은 목록 3에 걸린다). 수를 줄에서 다시 세었다: 채택하지 않음 31, 대응하는 결정 없음 19(Overseer는 8과 3) | Reference 분석 1.8의 피-3과 그 아래의 수, "8–9항의 수", 이 문서 "소유자 지시 32"의 표 |
| Claude R6 (low) — 차이 분석의 "가져오는 생각" 열과 새 문서의 판정이 생각 넷에서 다르다 | 5절의 주에 적었다: 둘이 다르면 Reference 분석의 8항이 기준이다. 넷을 이름으로 적었다(Overseer 참-10과 참-7, Paseo 참-4, Agent Dashboard 참-5). 그 열에 있고 8항에 같은 이름의 줄이 없는 생각 셋도 적었다 | 차이 분석 5절 "재확인으로 고친 것과 이 표의 한계" |
| Claude R8 (low) — metadata가 네 가지로만 적혀 있다 | metadata를 event의 종류·시각·크기·참조와, 종류마다 P2-001이 metadata로 정한 field로 적었다. 세션 상태의 값, 사용량의 수와 값 구분, 오류의 분류는 P2가 장비 밖에서 필요로 하는 것이어서 metadata에 든다(AT-CC-06). tool의 인자와 출력은 내용이다. N-24의 수용 기준에 같은 것을 적었다. Runtime 명세에는 P2-001이 metadata로 정하지 않은 field를 내용으로 다룬다는 문장을 더했다(작성 agent가 정한 것: 아래 "소유자에게 확인을 구하는 읽기" 12) | Runtime 명세 `EventSink`, ADR-039 목록 15, task catalog P2-001, backlog 변경 목록 N-24 |
| Claude의 사소한 지적 — P2-001의 수용 시험 칸에 AT-CC-12의 계약 부분이 없다 | "AT-CC-10·AT-CC-11·AT-CC-12는 계약까지"로 고쳤다 | task catalog P2-001 |

### 한 번의 대조 (위 "바꾸는 방법" 3)

작성 agent가 한 대조이고 독립 리뷰가 아니다. 대상은 `dc3ac33`의 글이다.

- **뽑은 방법.** Reference 분석의 머리·"확인하지 못한 것"·"판정의 뜻"·프로젝트별 8항과 9항·"8–9항의 수", 차이 분석 전체, backlog 변경 목록 전체, `AGENTS.md`·`CLAUDE.md`·`prompts/phases/P2.md`–`P7.md`에 이 변경이 더한 줄을 문장과 표의 칸으로 쪼개고, 승인·허락·선행·"먼저"·"뒤"·"전에"·결정·"만들지 않는다"·목록의 번호·BL-227·BL-076·BL-164·BL-077 같은 말이 든 것을 script로 뽑았다. 조건을 말하지 않는 것(표의 머리, 상태 이름 `WAITING_FOR_APPROVAL` 따위)도 함께 걸린다: 걸린 것을 모두 읽었다.
- **수.** 뽑힌 문장과 칸은 288개다: Reference 분석 38, 차이 분석 95, backlog 변경 목록 122, gate 파일에 더한 줄 33(P2 22, P3 3, P4 1, P5 2, P6 1, P7 2, AGENTS.md 1, CLAUDE.md 1). 따로, 차이 분석 2절의 표 아홉의 "추가 승인" 칸 90개를 그 줄의 task가 task catalog에서 갖는 "승인" 칸의 번호와 script로 견주고(칸의 번호가 catalog에 없는 줄은 하나였고 목록 2를 직접 가리키는 줄이었다) 기능마다 읽어서 대었다. backlog 변경 목록의 항목 id 54개와 그 목록이 적은 상태·우선순위·target 열다섯, 승인 구분 스물둘은 registry(`origin/agent/OPS-009-1`의 `14c2664`, 항목 234)와 script로 견주었다: 다른 것이 없다.
- **견준 원본.** ADR-039 "별도 승인으로 남는 것" 1–15와 "선행 조건의 네 가지", task catalog의 P2-001–P2-016·P3-002–P3-008·P5-005·P6-002·P6-004·P7-001·P7-005 줄의 "의존"·"승인" 칸과 그 표 머리의 뜻, registry의 BL-227·BL-076과 위의 54개.
- **다른 것과 고친 것**(위 표의 M12와 L7이 든 것 말고 대조가 찾은 것).
  - Reference 분석: Agent Dashboard 피-6("BL-076의 절차 뒤에만": M12와 같은 꼴). Overseer 참-12(목록 13에 없는 checksum을 그 목록의 결정에 건 것으로 적었다: 목록의 글대로 고치고 checksum은 "대응하는 결정 없음"으로 적었다. 그 줄은 처음부터 "갈림"이다). Overseer 참-8(목록 3을 등록 때의 값의 예외 없이 적었다: 목록의 글대로 고쳤다).
  - 차이 분석 2절의 "추가 승인" 칸 열: 원본보다 좁았던 것 일곱 — Managed Session과 Stream Events의 줄에 15가 없었다, Attach와 Terminal의 줄에 실제 terminal 단계의 7이 없었다, Credential Storage의 줄에 실제 Keychain 검증의 BL-045가 없었다, 줄 끝의 정책의 줄이 "아니오"였다(catalog는 저장된 revision의 내용을 바꾸면 소유자 결정이다), 파일 변경 감지의 줄이 새 의존성의 승인을 괄호 안의 말로만 적었다. 원본보다 넓었던 것 셋 — "ID: Project, Trace, Span", "수집 시스템이 멈춰도 실행은 멈추지 않음", Observability 화면의 줄이 목록 1을 그 기능 전체에 걸었다(catalog의 P2-013은 지금 있는 것으로 하는 범위가 [설계]이고 exporter·collector만 1이다).
  - 차이 분석 3절: BL-019·BL-163의 선행에 P2-001의 부분(세 번째 provider의 snapshot)이 빠져 있었다.
  - backlog 변경 목록: BL-019 줄(같은 것), BL-227 줄(P3-006의 실제 provider 실행이 빠져 있었다), N-03(표준 library로 하는 부분을 "merge 때"라고만 적었다. catalog의 칸은 process tree에 따로 결정을 걸지 않고, 그 task들의 merge 때 승인은 비밀 처리와 동의·권한의 계약 때문이다: catalog의 칸을 가리키고 registry에는 무거운 쪽으로 넣는다고 적었다), N-09(workflow 변경의 merge 때가 빠져 있었다), 머리의 낡은 인용("실제 CLI 검증 단계에만 선행한다").
  - gate 파일에 더한 줄: 다른 것이 없다. 이번에 gate 파일은 바꾸지 않았다.
  - 대상 밖에서 같은 꼴 하나: `context/HANDOFF.md`의 (9)가 BL-227을 실제 CLI 단계만의 것으로 적고 있었다(같은 문서의 (10)이 뒤에 고쳐 적었으나 (9)가 남아 있었다). 고쳤다.
- **가리키게 바꾼 것.** 차이 분석의 "추가 승인" 열과 backlog 변경 목록의 머리에 "조건의 원본은 여기가 아니다"를 적었다. Reference 분석의 실제 Runtime 설정에 관한 세 줄은 P2-015 줄을 가리킨다.
- **이 대조가 보지 않은 것.** 뽑는 말에 걸리지 않는 문장(조건을 다른 말로 적은 것)은 Reference 분석의 8항 표 넷, 차이 분석 3–5절, backlog 변경 목록 1–4절을 처음부터 끝까지 읽은 범위에서만 보았다. 차이 분석 2절의 표는 "추가 승인" 칸과 뽑힌 칸만 보았다. 구속하는 글(ADR-039, task catalog, Runtime 명세) 사이의 일치는 이 대조의 대상이 아니다: 두 reviewer가 2차와 3차에서 본 범위다.

## 3차 독립 리뷰 뒤에 돌린 검사 (`137b595`, 2026-12-24)

작성자가 돌린 것이고 독립 리뷰가 아니다. CI는 push 뒤에 돈다(작성 agent는 push하지 않는다). main은 `05edcbb`, 이 branch와 main의 merge base도 `05edcbb`다. `origin/agent/OPS-013-1`은 `dc3ac33`이다.

| 명령 | 결과 |
|---|---|
| `python3 scripts/validate_bundle.py` | exit 0. `PASS: 30 policies / 30 trace rows / 30 acceptance cases` |
| `mise exec -- make check` | exit 0 (web-check, go-check, docs-check, compose-check, contract-check. docs-check의 test 66개와 compose-check의 test 67개가 OK) |
| `git diff --check origin/main..HEAD` | 출력 없음 |
| 지운 줄의 검사: `git diff -U0 origin/main...HEAD`의 `-` 줄마다 같은 파일의 `+` 줄 가운데 그것으로 시작하는 줄이 있는가 | `-` 줄 13개, 어긋난 것 0(1차 뒤와 같은 13줄이다: 3차 뒤에 main의 글을 지운 것이 없다) |
| gate 파일의 `git diff --numstat origin/main...HEAD` | 삭제 0: AGENTS.md 1/0, CLAUDE.md 1/0, P2.md 13/0, P3.md 7/0, P4.md 5/0, P5.md 5/0, P6.md 4/0, P7.md 5/0. 2차 뒤와 같다: 3차 뒤에 gate 파일을 바꾸지 않았다(`git diff --name-only dc3ac33..137b595`에 없다) |
| 금지 경로의 diff(`.github`, `scripts`, `Makefile`, `db`, `internal`, `cmd`, `web`, `policies`, `evals`, 헌법, 추적표, GEMINI.md, P1 prompt, P1 gate 보고서, ADR-038, `context/BACKLOG.yaml`) | 0개. `api/` 아래는 `api/CONTRACTS.md`(문서)뿐이고 3차 뒤에 바꾸지 않았다 |
| 더한 줄 2383개(`origin/main...HEAD`)의 개인 정보 검사(IPv4 꼴, 홈 directory 경로, 임시 작업 경로, e-mail 꼴, 계정·host 이름, 장비의 기종 이름, GitHub의 계정 경로) | 걸린 줄 14. 2차 뒤와 같은 줄이다: 열둘은 Reference 네 저장소의 공개 URL, 나머지 둘은 값이 아니다(이 README가 검사한 꼴을 적은 줄, 기존 PRD R1 문장의 인용) |
| 바뀐 문서의 상대 link(509개)가 가리키는 파일이 있는가 | 없는 것 0 |
| 바뀐 문서의 표 줄 757개의 칸 수가 그 표의 머리와 같은가 | 다른 것 0 |
| `context/ACTIVE_TASKS.yaml`을 JSON으로 읽기, 바뀐 파일의 UTF-8 | 읽힌다 |
| Reference 분석의 판정의 수를 8항의 줄에서 세기 | Overseer 20(4, 2, 8, 3, 3), Trizano 21(3, 4, 8, 4, 2), Paseo 20(3, 3, 8, 5, 1), Agent Dashboard 19(3, 1, 7, 7, 1), 합 80(13, 10, 31, 19, 7). 프로젝트별 줄, "8–9항의 수", 이 문서의 표와 같다 |
| backlog registry의 tip | `origin/agent/OPS-009-1`은 `14c2664`다(항목 234). backlog 변경 목록의 id 54개와 상태·승인 구분 서른일곱을 그 registry와 견주었다: 다른 것 0 |
| CI(`dc3ac33`) | `gh pr checks 52`: 다섯 job 모두 pass(위 "전달과 독립 리뷰"). `137b595`의 run은 없다(push 전) |
| `git status --short` | 출력 없음 |

`dc3ac33..137b595`의 범위: 파일 10개, 더한 줄 135, 지운 줄 70이다(지운 줄은 이 변경이 전에 더한 줄을 고친 것이고 main의 글이 아니다). 바뀐 파일: 증거 README, backlog 변경 목록, ACTIVE_TASKS, HANDOFF, PROJECT_STATUS, task catalog, ADR-039, 차이 분석, Reference 분석, Runtime 명세. 이 표를 담은 commit은 그 뒤의 것이고 backlog 변경 목록의 N-03 줄의 말 한 곳을 함께 고쳤다(catalog의 칸을 그대로 가리키게): 그 commit에서 `validate_bundle.py`, `make docs-check`, `git diff --check`, 위의 지운 줄·gate 파일·금지 경로·개인 정보·link 검사를 다시 돌린 결과는 조정 agent에게 한 보고에 있다.

## 소유자 지시 33 — Reference 기반 구현 정책의 영구 적용

2026-12-24, 3차 독립 리뷰의 수정(`a1cb044`) 뒤에 받았다. 원문: `context/audits/2026-12-24_OWNER_INSTRUCTION_33.md`. 지시 32로 적은 규칙(ADR-039 적용 세부 8)을 이 작업에 한정하지 않고 P2–P7의 공통 개발 정책으로 영구 적용하게 한 지시다. **작성자의 기록이고 독립 리뷰가 아니다.**

**정책의 자리.** [ADR-039](../../../docs/adr/ADR-039.md)에 절 "Reference 기반 구현 정책"을 두었다. 새 ADR을 만들지 않았다. 적용 세부 8에 그대로 두지 않은 까닭: "적용 세부"의 머리는 "작성 agent가 정한 것"이고 ADR의 상태 줄이 그것을 "소유자가 고치라고 하면 고친다"의 범위에 둔다. 영구 정책은 소유자가 정한 것이어서, 뒤의 task의 작성 agent가 자기 판단으로 고칠 수 있는 자리에 두면 맞지 않는다. "결정"의 머리도 "조정 agent가 정한 것"이다. 그래서 소유자의 문장을 인용으로 싣는 절을 따로 두고, 적용 세부 8은 그 절을 가리키는 한 문장으로 줄였다(앞의 기록이 "적용 세부 8"로 적은 것은 그 절을 뜻한다고 적었다). 그 절 안에서 따옴표 안은 소유자의 문장이고 그 밖은 작성 agent가 적은 적용이다.

**지시 32와 33을 하나로 적은 방법.**

| 지시 | 적은 곳(그 절의 항) |
|---|---|
| 33: OPS-013에 한정하지 않고 P2–P7에 영구 적용 | 머리, 1항 |
| 33: 절차 일곱 단계(소유자의 순서와 말) | 2항의 표(왼쪽 열은 인용) |
| 32: 일곱 관점(내부 아키텍처, 자료구조, 동시성, 성능, 장애 복구, 플랫폼 호환성, 확장성) | 2항: 2–4단계를 읽는 관점 |
| 33: 비교 기준 넷(성능, 안정성, 확장성, 유지보수성) | 2항: 4단계의 기준. 일곱 관점으로 읽은 것을 넷으로 견준다(두 번의 분석이 아니다) |
| 32: "다시 확인" / 33: 같은 버전·같은 기능의 재사용 | 3항: 기존 분석이 덮는 범위는 인용으로, 덮지 않는 범위는 추가 분석으로. 적용 세부 8의 "다시 읽는다"는 이것으로 바뀌었다 |
| 32: "추정하여 작성하지 않는다" | 3항: 확인되지 않았다고 표시된 서술은 확인 전에는 채택의 근거가 아니다 |
| 33: task의 기록 다섯 | 4항: task의 증거 README. 관련 Reference가 없으면 한 줄 |
| 32·33: license와 보안 | 6항(적용 세부 8의 문장 그대로 옮겼다) |
| 33: 독립 리뷰, 자동 개발 정책의 유지 | 6항: ADR-018·035·036·038을 가리키고 조건을 다시 적지 않았다 |
| 32: P1을 늦추지 않는다, 대규모 분석 프로젝트를 만들지 않는다 / 33: 분석이 개발을 늦추지 않게 | 1항, 5항 |
| 33: 유지되는 자리 | 7항 |

적용 세부 8에서 옮기며 바뀐 것은 둘이다: "다시 읽는다"가 재사용과 추가 분석으로 바뀌었고(지시 33), task의 증거에 적는 것이 다섯으로 정해졌다(지시 33). 어느 task가 대상인지를 찾는 방법(색인과 두 경우: 3차 리뷰의 R1)과 license·보안의 문장은 그대로 옮겼다.

**gate 파일에 더한 줄과 그 근거.** 근거는 지시 33의 문장이다: "이 정책을 AGENTS.md, CLAUDE.md, MASTER_PROMPT, Phase별 Prompt 및 개발 Task 수행 절차에 반영하여 세션 변경, Context 압축, Agent 교체 이후에도 유지한다." 소유자가 그 자리들을 이름으로 들었다. **이것은 그 줄들을 더한 근거다: merge는 독립 리뷰와 CI를 지난 뒤이고, 이 근거가 merge 때의 명시 승인을 대신하는지는 작성자가 정하지 않았다**(조정 agent가 reviewer에게 묻는다). 모두 main(`1053caa`)에 대해 더한 줄이다(삭제 0).

| 파일 | 더한 것 | 내용 |
|---|---|---|
| `AGENTS.md` | "운영 방식"의 끝("Phase 전환" 항 다음)에 한 줄: "Reference 기반 구현" | 기준 문서(ADR-039의 그 절), 일곱 단계의 이름, 재사용, 기록 다섯, 그대로인 것. 세부는 그 절을 가리킨다. "backlog"와 "Phase 전환" 항의 글은 건드리지 않았다 |
| `CLAUDE.md` | "운영 방식"의 끝에 한 줄 | AGENTS.md의 그 항과 ADR-039의 그 절을 가리킨다. 구현을 다른 agent에게 맡길 때 지시에 넣는다는 것 |
| `prompts/MASTER_PROMPT.md` | 10항(9항 다음, "첫 작업" 줄 앞) | 같은 것을 한 줄로 |
| `prompts/phases/P2.md` | 이 변경이 전에 더한 머리 줄 안의 Reference 구절을 바꿨다(줄 수는 그대로) | 정책의 이름, 일곱 단계, 재사용, 기록 다섯 |
| `prompts/phases/P3.md`–`P7.md` | 이 변경이 전에 더한 "Reference의 재확인" 줄을 "Reference 기반 구현" 줄로 바꿨다(줄 수는 그대로) | 같은 것 |
| `prompts/roles/coding.md` | 끝에 한 줄 | 개발 task를 시작할 때 하는 일로 적었다(아래 "개발 Task 수행 절차") |

`git diff --numstat origin/main`(삭제는 모두 0): AGENTS.md 2, CLAUDE.md 2, `prompts/MASTER_PROMPT.md` 1, `prompts/roles/coding.md` 1, P2.md 13, P3.md 7, P4.md 5, P5.md 5, P6.md 4, P7.md 5. 지시 33 전에는 AGENTS.md 1, CLAUDE.md 1이었고 MASTER_PROMPT와 coding.md에는 diff가 없었다. `GEMINI.md`는 지시 33이 이름으로 들지 않아 건드리지 않았다: 그 파일의 2행이 AGENTS.md 전체를 들이고 4행이 AGENTS.md "운영 방식"을 가리키며, 새 항은 그 "운영 방식" 안에 있다(4행의 괄호 안 목록에는 그 이름이 없다).

**"개발 Task 수행 절차"로 본 것.** 저장소에 그 이름의 문서는 없다. 구현하는 agent가 task를 시작할 때 따르는 글은 셋이고 셋 모두에 적었다.
- `prompts/roles/coding.md`: Coding 역할의 지침이다(Multi-AI 개발 정책의 역할 표가 Coding Agent의 role prompt로 든다). 어느 provider가 구현하든, 전환 전에도 뒤에도 읽힌다. 그래서 이것을 주된 자리로 골랐다. gate 파일이다(`prompts/`): 근거는 위와 같다.
- [task catalog](../../../docs/TASK_CATALOG.md)의 P2부터의 task 머리: task의 범위를 읽는 자리다. 이 변경이 전에 더한 "구현 때의 Reference 재확인" 문단을 정책에 맞게 바꿨다.
- [자체 개발 runbook](../../../docs/SELF_DEVELOPMENT_RUNBOOK.md) "지키는 것": P4부터의 절차(단계 1·6·7)에 대어 한 줄을 더했다. gate 파일이 아니다.
- `prompts/roles/architecture.md`와 `docs/MULTI_AI_DEVELOPMENT_POLICY.md`에는 더하지 않았다: 앞의 것은 구현을 시작하는 절차가 아니고, 뒤의 것은 누가 무슨 역할을 맡는지의 정책이다.

**원인 기록의 방법을 새 글에 적용한 것**(위 "3차 독립 리뷰 뒤: 원인의 기록과 바꾼 방법"). 새로 더한 AGENTS.md·CLAUDE.md·MASTER_PROMPT·Phase prompt·coding.md·runbook·task catalog의 줄은 승인이나 선행 조건을 자기 말로 다시 적지 않는다: license와 보안은 "ADR-039 결정 2"나 "그대로다"로, 독립 리뷰·merge 조건·gate 조건은 "그대로다"·"더하거나 줄이지 않는다"로만 적고 원본을 가리킨다. 그 줄들이 되풀이하는 것은 소유자의 문장에 있는 것(일곱 단계의 이름, 재사용, 기록 다섯)뿐이다. 더한 뒤에 한 대조: 새 줄 열하나(AGENTS 1, CLAUDE 1, MASTER 1, coding 1, P2–P7 여섯, runbook 1)와 task catalog의 문단을 ADR-039의 그 절과 문장마다 견주었다. 일곱 단계의 이름은 한 문자열에서 만들어 넣었다: script로 지시 33의 일곱 줄과 견주어 여섯은 글자까지 같고, 넷째만 쉼표를 가운뎃점으로 적었다(한 줄에 일곱을 쉼표로 늘어놓아서다). ADR-039의 표는 일곱 모두 원문 그대로 인용한다. 기록 다섯도 한 문자열이다. 견주어 고친 것은 하나다: runbook의 줄이 "단계 14에서 기록이 있는지를 본다"고 적어 그 절에 없는 확인 단계를 더했다. 구현하는 agent가 적고 빠진 것은 단계 7의 리뷰가 제기한다로 고쳤다(그 절 6항).

**main이 지금 가진 것과의 대조**(조정 agent가 시킨 것).
- AGENTS.md "backlog"(ADR-036): 이 정책은 backlog의 규칙을 건드리지 않는다. 분석에서 남은 일은 그 규칙대로 registry에 간다.
- AGENTS.md "Phase 전환"(ADR-038): 이 정책은 전환의 조건을 더하지 않는다. task의 기록이 빠진 것은 그 task의 증거의 결함이고 그 task의 독립 리뷰가 제기한다(ADR-039의 그 절 6항). ADR-036과 ADR-038은 고치지 않았다.
- `context/evidence/OPS-012/check_phrases.py`(수동 전환의 문장 검사): 새 줄이 그 문장을 다시 들이지 않았다(아래 검사).

**작성 agent의 읽기(소유자의 확인을 구한다: 아래 읽기 13).** 대상을 문서와 기록만 바꾸는 task를 뺀 P2–P7의 모든 task로 읽은 것(처음에는 "제품의 기능을 설계하고 구현하는 task"라고 적었고 4차 독립 리뷰 뒤에 고쳤다: CI, test, 검증, 배포의 task가 든다), 새 commit을 읽을지를 그 task가 정한다고 읽은 것, 관련 Reference가 없는 task가 그것을 한 줄로 적게 한 것, Reference를 실행하지 않으므로 4단계의 비교를 "구조상의 판단"이라고 적게 한 것.

### task OPS-009의 delivery 기록 (조정 agent가 시킨 것)

PR #48(OPS-009)이 2026-12-24에 main에 들어왔다(`1053caa`). 그 PR은 자기의 `merged`와 `main_verified`를 적을 수 없어서 이 변경이 적었다: `context/ACTIVE_TASKS.yaml`의 OPS-009(status DONE, `pr`·`ci`·`review`·`merged`·`main_verified`)와 OPS-012의 `main_verified`(약속한 재확인). 작성 agent가 돌리고 조회한 것과 조정 agent가 전한 것을 갈라 적었다: [기록](../OPS-009/delivery_check.txt). 9차 리뷰의 판정과 merge 직전의 재확인은 조정 agent가 전한 값이다. registry(`context/BACKLOG.yaml`)는 고치지 않았다.

## 소유자 지시 33 뒤에 돌린 검사 (`d24f563`, 2026-12-24)

작성 agent가 개발 장비에서 돌렸다. `origin/main`은 `1053caa`다(`git fetch` 뒤).

| 검사 | 결과 |
|---|---|
| `python3 scripts/validate_bundle.py` | exit 0 (PASS: 30 policies / 30 trace rows / 30 acceptance cases) |
| `mise exec -- make check` | exit 0 (web 77 tests, Go `ok` 24 package, docs 66 tests OK, compose 67 tests OK). commit 전의 작업 tree에서도 한 번 돌렸고 exit 0이었다 |
| `git diff --check origin/main..HEAD` | 출력 없음 |
| `python3 context/evidence/OPS-012/check_phrases.py` (main의 수동 전환 문장 검사) | exit 0 (`PASS: REMAINS 0, lists not in one place 0`). 처음 돌렸을 때는 `REMAINS 1`이었다: `docs/adr/ADR-040.md`의 한 줄(결정 8의 항)이 지시 30 9항의 "기존 Phase 승인 절차에 따라"를 인용하고 ADR-038을 이름으로 적지 않았다. 지시 33으로 더한 줄이 아니라 이 변경이 처음부터 가진 줄이고, 그 검사가 이 branch에 들어온 뒤(merge `6b17280`)로 한 번도 돌리지 않아 몰랐다. 그 줄에 날짜가 있는 주를 달았다(그 절차는 지시 31로 바뀌었고 지금의 규칙은 ADR-038이다). 지시 33으로 더한 줄에 걸린 것은 없다 |
| gate 파일의 `git diff --numstat origin/main..HEAD` | 삭제는 모두 0. AGENTS.md 2, CLAUDE.md 2, `prompts/MASTER_PROMPT.md` 1, `prompts/roles/coding.md` 1, P2.md 13, P3.md 7, P4.md 5, P5.md 5, P6.md 4, P7.md 5. `GEMINI.md`, `policies/`, 헌법, `.github/`, `scripts/`, `Makefile`에는 diff가 없다 |
| 금지 경로 | 제품 code, `.github/`, `scripts/`, `Makefile`, `db/`, `policies/`, 헌법, 추적표, `evals/`, `GEMINI.md`, P1 prompt, P1 gate 보고서, ADR-036, ADR-038, `context/BACKLOG.yaml`에 diff가 없다. `api/`는 `api/CONTRACTS.md`뿐이다(이번에 바꾸지 않았다). 앞 회차까지 건드리지 않던 `prompts/MASTER_PROMPT.md`와 `prompts/roles/coding.md`에 한 줄씩 있다: 지시 33이 든 자리다 |
| 기존 글의 보존(`origin/main..HEAD`의 지운 줄) | 21줄. 13줄은 앞 회차와 같다(모두 그 줄로 시작하는 새 줄을 갖는다). 새 8줄은 모두 `context/ACTIVE_TASKS.yaml`의 delivery 값이다: OPS-012의 `main_verified`와 OPS-009의 `implemented`·`pr`은 끝에 글을 더한 것이고(닫는 따옴표 앞까지가 새 줄의 앞머리다), OPS-009의 `status`·`ci`·`review`·`merged`·`main_verified`는 값이 바뀐 것이다(IN_PROGRESS → DONE, PENDING·NO → YES. `ci`와 `review`는 앞의 글을 새 머리 뒤에 그대로 두었다). 검사 script는 8줄 가운데 6줄을 앞머리가 아닌 것으로 세고, `merged`·`main_verified`의 "NO" 두 줄은 다른 task의 같은 꼴의 줄 때문에 세지 않는다: 그래서 손으로 갈라 적었다 |
| 더한 줄의 개인 정보 검사 | `+` 줄 2,630개. 걸린 것 14줄은 앞 회차와 같은 줄이다(Reference 저장소의 공개 URL 12, 값이 아닌 줄 2). 새 파일 둘(지시 33의 기록, OPS-009의 조회 기록)에는 걸린 것이 없다: 조회 기록은 점검 도구의 출력 가운데 저장소의 주소와 장비의 경로를 적는 줄을 싣지 않았다 |
| 바뀐 문서의 상대 link | 593개, 죽은 것 0 |
| 표의 열 수(이번에 바꾼 문서) | 584줄, 어긋난 것 0 |
| `context/ACTIVE_TASKS.yaml` | JSON으로 읽힌다 |
| 지시 33의 기록과 받은 원문 | code block 안의 글이 `diff`로 같다 |
| registry와 backlog 변경 목록 | main의 `context/BACKLOG.yaml`(항목 234)과 `14c2664`의 것을 항목마다 견주었다: 다른 항목은 BL-102 하나(note)이고 목록이 든 54개에 없다 |
| CI | 이 commit의 run은 없다(올라가지 않았다). PR #52의 head는 `dc3ac33` 그대로다 |
| `git status --short` | 출력 없음 |

돌리지 않은 것: `make test-integration`, `make test-compose`, e2e(제품 code를 바꾸지 않았다: PR의 CI가 돌린다).

## 4차 독립 리뷰 뒤: 원인의 기록에 더한 것 (ADR-035 결정 7, 적용 세부 5)

4차의 결함을 고치기 전에 적었다. 다음 리뷰가 5차다. 위 "3차 독립 리뷰 뒤: 원인의 기록과 바꾼 방법"에 잇는 글이고 그 기록을 고치지 않는다.

- **같은 갈래다.** 4차의 medium M13(backlog 변경 목록의 N-03이 새 의존성의 결정이 든 범위를, N-07이 있을지도 모르는 새 table이 든 범위를 "merge 때"로 적었다)은 그 기록이 적은 갈래다: 구속하지 않는 글이 승인의 구분을 작성 agent의 말로 적었고 그 글이 원본보다 넓게 허용했다.
- **다른 점 하나: 원본이 이 branch에 온 때.** 승인 구분 셋의 뜻(`decision`·`merge`·`no`가 무엇인가, 새 의존성과 migration은 `decision`이다, 섞였거나 조건부인 범위는 나누거나 무거운 쪽을 항목 전체에 적용한다)은 ADR-036 결정 6과 적용 세부 3의 글이다. 그 글은 3차 뒤의 대조를 한 다음에 main을 들인 merge(`bcf9fd9`)로 이 branch에 들어왔다. 대조하던 때에 작성 agent가 읽은 것은 OPS-009 branch의 registry의 값(항목마다의 상태·우선순위·target·승인 구분)이었고 그 구분을 정의한 글이 아니었다.
- **대조가 보지 않은 것.** 3차 뒤의 대조는 **기존 BL 항목**의 구분을 registry의 값과 견주었다(1절의 괄호 안 상태 열다섯, 3절의 승인 구분 스물둘). 이 목록이 **스스로 제안하는** 구분 — 새 항목(N-)의 "승인" 칸과, 기존 항목을 나누고 옮기고 넓히며 그 부분에 주는 구분 — 은 값을 견줄 registry의 항목이 없어서 대조에 들지 않았고, 정의에 대어 본 적이 한 번도 없다. main을 들인 뒤에 한 것도 id와 값의 재대조였다: 정의의 글이 들어왔는데 그 글로 목록의 제안을 다시 읽지 않았다.
- **분류**(결정 7의 일곱 가운데). N-03의 그 구절("registry에는 무거운 쪽인 merge 때로 넣는다")은 3차 뒤의 대조가 고쳐 적은 것이어서 **수정이 만든 새 결함**이다. N-07의 칸은 처음부터 있던 것이고 그 뒤에 들어온 정의에 대지 않은 것이다. 밑의 원인은 앞의 기록과 같다(**지나치게 복잡한 구성**: 같은 조건이 여러 문서에 작성 agent의 말로 적혀 있다). 같은 원인이 세 회차에 나왔다. reviewer 사이의 기준 불일치로 보지 않는다: M13에 대해 다른 reviewer가 반대로 판정한 것이 없다.
- **닫는 방법은 사례가 아니라 방법이다.** N-03과 N-07 두 줄을 고치는 데서 멈추지 않는다. 증거에 표 하나를 둔다(`context/evidence/OPS-013/backlog_class_table.md`. 이 글 다음의 commit이 만든다): backlog 변경 목록의 **제안 모두** — 새 항목(N-)마다, 그리고 기존 항목의 구분이나 범위를 바꾸는 제안마다 — 를 main에 있는 그대로의 ADR-036 결정 6과 적용 세부 3에 대어, 줄마다 다음을 적는다. (1) 목록이 제안한 구분, (2) 그 범위 안에 있는 것 가운데 새 의존성·migration·보안 경계의 변경·gate 파일의 변경·소유자만 답할 수 있는 읽기, (3) 범위가 섞였는가, 조건부인가(필요한지가 아직 정해지지 않았는가), (4) 그래서 따르는 구분이나 나눔. 표가 섞였거나 조건부라고 보인 줄은 backlog 변경 목록에서 모두 같은 방식으로 고친다: 나누거나, 무거운 쪽을 항목 전체에 적용하거나, 조건부인 부분을 범위에서 빼고 "필요하다고 나오면 `decision` 항목으로 따로 올린다"고 적는다(ADR-036 적용 세부 3의 글 그대로). ADR-036과 registry는 main의 글이고 이 변경이 고치지 않는다.
- **더한 불변조건**: 이 목록이 `merge 때`나 `없음`으로 제안하는 범위에는 ADR-036 결정 6이 명시 승인으로 남긴 것(새 제품 요구사항, 주요 아키텍처 변경, 기존 사용자 결정의 변경, 새 외부 기술과 의존성, 보안·인증 정책의 변경, database migration, breaking change, 추가 과금 또는 외부 서비스 계약, 운영 데이터의 변경과 운영 배포, 기존 품질 gate의 변경)과 소유자만 답할 수 있는 물음이 없다. 있으면 그 줄은 `소유자 결정`이거나 그 부분이 범위 밖이라고 적혀 있다. 앞의 불변조건처럼 이것도 기계가 보는 test가 아니다: 작성 agent가 읽어서 한 대조이고 독립 reviewer의 확인이 아니다.

## 4차 독립 리뷰의 결함과 한 일 (`c3977c5`를 본 리뷰)

Codex CLI — **FAIL**: medium 1(M13), low 3(L10, L11, L12). 3차의 M12, L7, L8, L9는 닫혔다고 판정했다. 새 문맥의 Claude reviewer — **PASS**: low 6(S1–S6). 3차의 R1–R8은 닫혔다고 판정했다. 판정과 등급은 reviewer의 것 그대로다. 두 보고서를 작성 agent가 끝까지 읽었다(원문은 조정 agent가 가지고 있다). 결함을 고치기 전에 원인의 기록에 더했다(위).

| 결함 | 한 일 | 자리 |
|---|---|---|
| Codex M13 (medium) — backlog 변경 목록의 N-03이 새 의존성(ConPTY library)의 결정이 든 줄을 registry에 `merge 때`로 넣으라고 적었고, N-07이 있을지 모르는 새 table을 `merge 때`로 적었다. ADR-036 적용 세부 3: 새 의존성과 migration은 `decision`이고, 섞였거나 조건부인 범위는 나누거나 무거운 쪽을 적용하거나 범위에서 뺀다 | 두 줄만 고치지 않고 목록의 제안 일흔둘을 그 정의에 대어 본 표를 만들었다. N-03을 둘로 나눴다(process tree의 종료는 N-03 `merge 때`, terminal의 library는 N-27 `소유자 결정`). N-07은 새 table 없이 하는 범위까지이고 migration은 범위 밖이며 필요하다고 나오면 `소유자 결정` 항목으로 따로 올린다. 표가 섞였거나 조건부라고 보인 다른 스무 줄도 같은 방식으로 고쳤다. task catalog의 [merge](PR의 의무)와 backlog 항목의 구분이 다른 것이라는 말을 목록의 머리에 한 번 적었다. registry와 ADR-036, task catalog, ADR-039의 목록은 고치지 않았다 | [`backlog_class_table.md`](backlog_class_table.md), [backlog 변경 목록](backlog_changes.md)의 머리와 1·2·4절 |
| Codex L10 (low) — "구현하기 전에 일곱 단계"는 할 수 없다: 6·7단계가 구현과 검증이다 | 절차는 task를 시작할 때 시작하고, 1–5단계는 구현의 근거가 되며, 6·7단계는 그 task의 구현과 검증으로 한다고 적었다. `prompts/roles/coding.md`는 gate 파일이다: 이 변경이 더한 한 줄 안에서 고쳤고 main에 대해 더한 줄은 그대로 하나다 | `prompts/roles/coding.md` 4행, 자체 개발 runbook "지키는 것" |
| Codex L11 (low) — 차이 분석이 BL-081을 Organization 범위에 걸었고(BL-081은 공용 범위에 게시하는 client 도구다), Team·Project 줄에 4만 적었다(Team은 BL-022에도 걸린다) | Organization 줄을 둘로 갈라 적었다: tenant 아래의 Organization 층은 P7-001과 BL-022, 지금 있는 공용 범위에 게시하는 도구는 BL-081(P7-001의 일이 아니다). Team·Project 줄은 Project(P3-003: 4)와 Team(P7-001: [결정] BL-022와 4)을 갈랐다. task catalog의 P7-001 줄과 registry의 BL-081·BL-022에 대어 보았다 | 차이 분석 2절의 "Scope: Organization", "Scope: Team, Project" 줄 |
| Codex L12 (low) — SSH 줄의 승인 칸이 "아니오"인데 N-22는 소유자 결정(읽기의 확인)이다 | 그 칸에 열려 있는 읽기를 적고 N-22를 가리켰다 | 차이 분석 2절의 "장애: SSH 연결 종료" 줄 |
| Claude S1 (low) — 재사용에서 확인이 먼저인 서술의 열거에 [문서 주장]과, `목록`·`grep` 깊이로만 읽은 파일의 함수 동작에 대한 표시 없는 서술이 없다 | 열거를 일반의 규칙으로 바꿨다: 분석이 code에서 그 서술에 필요한 깊이로 읽었다고 기록하지 않은 서술은 확인하기 전에는 채택의 근거가 아니다. 그 넷을 적었고, 기준이 표시의 유무가 아니라 기록된 깊이라고 적었다. 재사용이 되는 범위도 그 깊이로 읽었다고 기록한 것까지다 | ADR-039 "Reference 기반 구현 정책" 3항, Reference 분석 머리의 "이 문서의 재사용" |
| Claude S2 (low) — 정책의 대상을 "제품의 기능을 설계하고 구현하는 task"로 적어 CI·test·검증·배포의 task가 빠지는 것으로 읽힐 수 있다 | 증거의 문장대로 적었다: 문서와 기록만 바꾸는 task를 뺀 P2–P7의 모든 task이고 CI, test, 검증, 배포의 task(P2-008, P2-010 같은 것)가 든다. 한계 15와 아래 읽기 13의 (ㄱ)을 같은 말로 맞췄다. gate 파일의 줄에는 그 좁은 괄호가 없어서 고치지 않았다(찾아보았다) | ADR-039 그 절의 1항과 한계 15, 이 README의 "소유자 지시 33"과 읽기 13 |
| Claude S3 (low) — 차이 분석의 Hook 줄과 Plugins 줄이 8을 기능 전체에 걸었다(catalog와 목록 8은 배포에만 건다) | 두 칸을 배포에만 걸리는 것으로 적었다. 바로 위의 Skills·MCP Servers 화면 줄("아니오")과 같은 말이 되었다 | 차이 분석 2절의 "Registry: Hook", "Plugins" 줄 |
| Claude S4 (low) — 비교가 승인된 ADR이나 정책과 다른 쪽을 가리킬 때의 소유자의 규칙이 그 절에 가리키는 말로만 있다 | 5단계에 지시 28 §2의 문장을 글자 그대로 옮겼다: "기존 AEOS의 구조와 Reference 설계가 충돌하면 기존 승인 정책을 우선하고 필요한 결정만 보고한다." 6항의 그대로 필요한 승인에 "승인된 ADR이나 정책을 바꾸는 것"을 이름으로 적었다 | ADR-039 그 절의 2항 5단계, 6항 |
| Claude S5 (low, 기록) — OPS-013의 delivery가 "올라가지 않았다"고 적는데 origin의 head는 `c3977c5`다 | delivery의 `pr`과 `ci`에 지금의 값을 더했다(앞의 글은 그 글을 쓴 때의 상태로 남겼다) | `context/ACTIVE_TASKS.yaml`의 OPS-013, 위 "전달과 독립 리뷰" |
| Claude S6 (low, 말. reviewer가 조치가 필요 없다고 적었다) — (i) "따옴표 안은 소유자의 문장"이라는 말이 문서와 절의 이름을 넣은 따옴표까지 덮는다. (ii) GEMINI.md 4행의 괄호가 "Reference 기반 구현"을 이름으로 들지 않는다 | (i)은 고쳤다(문서와 절의 이름을 따옴표에 넣은 것은 뺀다). (ii)는 고치지 않았다: GEMINI.md는 gate 파일이고 지시 33이 이름으로 들지 않았다. 두 reviewer 모두 그 파일을 그대로 둔 것에 빈 곳이 없다고 적었다(GEMINI.md가 AGENTS.md를 통째로 들이고 "운영 방식"을 가리킨다). 소유자가 그 이름을 거기에도 두라고 하면 따로 승인된 변경으로 한다 | ADR-039 그 절의 머리 |

Codex CLI가 4차에서 함께 적은 판단(조정 agent가 전했고 보고서에서 읽었다. reviewer의 판단이다): 지시 33의 문장 일곱이 글자 그대로 있고 실질적으로 채워졌다, 작성 agent의 읽기 넷이 무리가 없다, `prompts/roles/coding.md`를 개발 task의 수행 절차로 본 것이 타당하다, GEMINI.md를 그대로 둔 것에 빈 곳이 없다, main을 들인 merge(`bcf9fd9`)가 온전하다, OPS-009와 OPS-012의 delivery 기록이 ADR-029 결정 5를 채운다.

### gate 파일의 줄에 대한 두 reviewer의 답과 조정 agent의 결정

지시 33으로 gate 파일에 더한 줄에 대해 작성 agent는 "소유자가 그 자리들을 이름으로 든 문장이 merge 때의 명시 승인을 대신하는가"를 reviewer에게 물었다(위 "소유자 지시 33"). 두 reviewer가 다르게 답했다. 있는 그대로 적는다: 작성 agent는 이것을 정하지 않았다.

- **Codex CLI**: 그 줄들은 소유자가 글로 준 승인의 범위 안이다 — 그 자리들에 정책을 반영하라는 지시 33과, 범위 안의 문서 변경과 검증된 merge에 대한 지시 28 §12. reviewer의 판단이고 소유자를 대신한 승인이 아니다.
- **새 문맥의 Claude reviewer**: 소유자가 그 파일들을 이름으로 든 것은 줄을 더한 근거이지만 그것만으로 AGENTS.md가 gate 파일에 요구하는 merge 때의 명시 승인을 대신하지 않는다. 지시 33에는 지시 31 §7에 있던 것과 같은 merge 승인의 문장이 없다. 읽기와 함께 명시 승인을 요청하라고 적었다.
- **조정 agent의 결정**(ADR-035 적용 세부 4, AGENTS.md "애매하면 여기에 넣는다"): 이 PR은 두 reviewer가 통과하고 CI가 통과한 뒤에, 아래의 읽기와 함께 소유자에게 명시적인 merge 승인을 요청한다. reviewer의 판단으로 merge하지 않는다.
- **요청하는 것**(OPS-013의 `delivery.approval`은 PENDING이다): gate 파일(AGENTS.md, CLAUDE.md, `prompts/MASTER_PROMPT.md`, `prompts/roles/coding.md`, `prompts/phases/P2.md`–`P7.md`)에 줄을 더한 이 PR의 merge에 대한 소유자의 명시 승인, 그리고 아래 읽기 열셋의 확인. ADR-039 "별도 승인으로 남는 것" 열다섯은 이 승인과 다른 것이고 어느 것도 승인되지 않았다.

## 4차 독립 리뷰 뒤에 돌린 검사 (`ae71d78`과 `de8a184`, 2026-12-24)

작성 agent가 개발 장비에서 돌렸다. `origin/main`은 `1053caa`다(`git fetch` 뒤). `de8a184`는 `ae71d78`에서 증거의 두 파일(backlog 변경 목록, 그 표)의 세 줄만 바꾼 commit이다.

| 검사 | 결과 |
|---|---|
| `python3 scripts/validate_bundle.py` | exit 0 (PASS: 30 policies / 30 trace rows / 30 acceptance cases). `ae71d78`과 `de8a184` 둘 다 |
| `mise exec -- make check` | `ae71d78`에서 exit 0 (web 77 tests, Go `ok` 24 package, docs 66 tests OK, compose 67 tests OK). `de8a184`에서는 `mise exec -- make docs-check`만 다시 돌렸다: exit 0 (66 tests OK) |
| `git diff --check origin/main..HEAD` | 출력 없음 |
| `python3 context/evidence/OPS-012/check_phrases.py` | exit 0 (`PASS: REMAINS 0, lists not in one place 0`) |
| gate 파일의 `git diff --numstat origin/main..HEAD` | 삭제는 모두 0이고 더한 줄의 수가 앞 회차와 같다: AGENTS.md 2, CLAUDE.md 2, `prompts/MASTER_PROMPT.md` 1, `prompts/roles/coding.md` 1, P2.md 13, P3.md 7, P4.md 5, P5.md 5, P6.md 4, P7.md 5. 이번에 gate 파일에서 바꾼 것은 `prompts/roles/coding.md`의 그 한 줄의 글뿐이다(이 변경이 더한 줄 안에서 고쳤다). `GEMINI.md`에는 diff가 없다 |
| 금지 경로 | 제품 code, `.github/`, `scripts/`, `Makefile`, `db/`, `policies/`, 헌법, 추적표, `evals/`, `GEMINI.md`, P0·P1 prompt, `prompts/roles/review.md`, P1 gate 보고서, ADR-036, ADR-038, `context/BACKLOG.yaml`에 diff가 없다(이름을 세는 명령의 출력 0줄). `api/`는 `api/CONTRACTS.md`뿐이다(이번에 바꾸지 않았다) |
| 기존 글의 보존(`origin/main..HEAD`의 지운 줄) | 21줄. 앞 회차와 같은 줄이다(13줄은 그 줄로 시작하는 새 줄을 갖고, 8줄은 OPS-009와 OPS-012의 delivery 값이다: "소유자 지시 33 뒤에 돌린 검사"). 이번에 main의 줄을 지우거나 바꾼 것이 없다. `c3977c5..HEAD`의 지운 57줄은 모두 이 변경이 전에 더한 줄을 고친 것이다 |
| 더한 줄의 개인 정보 검사 | `origin/main..HEAD`의 `+` 줄 2,840개. 걸린 것 14줄은 앞 회차와 같은 줄이다(Reference 저장소의 공개 URL 12, 값이 아닌 줄 2). `c3977c5..HEAD`의 `+` 줄 241개에는 걸린 것이 없다(IPv4 꼴, 홈·임시 작업 경로, e-mail 꼴, 계정·host 이름, 저장소의 계정 경로) |
| 바뀐 문서의 상대 link | 606개, 죽은 것 0 |
| 표의 열 수(바뀐 문서) | 1,267줄, 어긋난 것 0(세는 방법이 앞 회차와 다르다: 바뀐 `.md` 모두의 표 줄을 셌다) |
| `context/ACTIVE_TASKS.yaml` | JSON으로 읽힌다. OPS-013의 `ci`·`review`·`approval`은 PENDING, 상태는 IN_REVIEW 그대로다 |
| 표가 인용한 ADR-036의 문장 일곱 | script로 보았다: 일곱 모두 `docs/adr/ADR-036.md`에 글자 그대로 한 번씩 있다 |
| 표와 목록의 줄 수, registry의 값 | 목록의 1·2·3·4절이 15·6·27·27줄(4절은 비워 둔 N-04와 N-05를 포함), 표가 15·6·27·25줄이다. 표의 1절과 3절이 적은 registry의 구분을 main의 `context/BACKLOG.yaml`의 `approval_required`와 script로 견주었다: 다른 것이 없다 |
| ADR-039에 옮긴 지시 28 §2의 문장 | 공백을 고른 뒤 `context/audits/2026-12-24_OWNER_INSTRUCTION_28.md`에 글자 그대로 있다 |
| CI | `c3977c5`: run 51529156916(pull_request), job 다섯 모두 성공(`gh pr checks 52`, `gh run view`로 본 값. 위 "전달과 독립 리뷰"). 4차 뒤의 commit의 run은 없다(올라가지 않았다) |
| `git status --short` | 출력 없음 |

돌리지 않은 것: `make test-integration`, `make test-compose`, e2e(제품 code를 바꾸지 않았다: PR의 CI가 돌린다).

`c3977c5..de8a184`의 범위: 파일 11개, 더한 줄 241, 지운 줄 57이다. 바뀐 파일: 증거 README, backlog 변경 목록, 그 표(새 파일), ACTIVE_TASKS, HANDOFF, PROJECT_STATUS, ADR-039, 차이 분석, Reference 분석, 자체 개발 runbook, `prompts/roles/coding.md`.

## 소유자에게 확인을 구하는 읽기 (승인 요청과 함께)

작성 agent나 조정 agent가 지시와 기존 글을 읽은 방식이다. 소유자가 다르게 정하면 그 문장을 고친다.

1. **그 run에 정해 둔 기한은 run을 끝낸다**(ADR-039 한계 4). 지시 28 §8은 "단순 Timeout 또는 CPU 사용률만으로 Agent를 강제 종료하지 않는다"이다. 사람이 그 run에 건 기한(과 그 run을 가리켜 정한 승인된 정책이 그 run에 건 기한, P3에서 Task에 정한 time cap)은 "단순 Timeout"에 들지 않는다고 읽었다. 기한은 기본으로 없다. 기한으로도 끝내지 않기를 바라면 그 문장만 고친다.
2. **"기본 수집하지 않는다"를 credential류에는 예외가 없다는 뜻으로 읽었다**(ADR-039 한계 9). 지시보다 좁다.
3. **ADR-013이 "P3"에 건 통제 둘을 P2로 앞당겼다**(ADR-039 한계 10). "높은 위험"의 등급을 정하는 규칙이 아직 없어서, 정해지기 전에는 key를 파일로 보관하는 Worker가 등급이 낮다고 정해진 run만 받는다.
4. **제품 안의 승인은 소유자의 사전 허가를 대신하지 못한다**(ADR-039 한계 11).
5. **밖에서 시작된 세션의 제어는 P2에 없다**(ADR-039 한계 12, 목록 14). 지시 28 §4는 세 조건이 확인된 경우의 제어를 금지하지 않았다.
6. **"SSH 연결 종료"를 해당 없음으로 읽었다**(Runtime 명세의 장애 표, N-22). 지시 28 §8의 장애 열 가지의 하나다.
7. **P1 gate 보고서의 D2**(Linux·Windows Worker의 실제 기기 smoke 없음을 받아들이는가)에 지시 30의 6·9항이 같은 답이 된다고 읽었다. 이것은 P1 gate 보고서가 확인할 일이고 이 작업은 그 보고서를 고치지 않았다(backlog 변경 목록 BL-211).
8. **Windows native에서 도는 Control Plane은 P2-007의 범위에 넣지 않았다**(ADR-040 한계 9).
9. **가진 NAS를 Control Plane의 container 검증에 써도 되는가**(N-11의 NAS 부분). 장비는 있다: 쓰는 것이 소유자의 결정이다. 2차 리뷰 뒤에 더한 것: 같은 NAS는 Linux amd64 장비로 기록되어 있다(ADR-022). 세션 없는 Linux에서의 Worker 검증에 그것이 맞는지와 써도 되는지도 같은 물음이다(N-11의 (다)). 맞지 않거나 쓰지 않기로 하면 그 부분은 장비 대기가 된다.
10. **run의 event의 내용을 PC 밖으로 싣는 범위**(ADR-039 목록 15, N-24). 읽기가 아니라 결정이다: 소유자가 정하기 전에는 어느 종류도 metadata만 싣는다.
11. **BL-112의 Phase**(backlog 변경 목록). registry는 P2로 적고 이 목록은 P7-001에 이었다. 소유자가 범위와 Phase를 정하면 그 답대로 한다.
12. **metadata의 뜻**(Runtime 명세 `EventSink`, ADR-039 목록 15. 3차 리뷰 뒤에 적었다). 소유자가 범위를 정하기 전에도 장비 밖으로 나가는 metadata에 세션 상태의 값, 사용량의 수와 그 값 구분, 오류의 분류가 든다고 적었다: 상태 수집과 AT-CC-06이 그것을 필요로 한다. tool의 인자와 출력은 내용이다. P2-001이 metadata로 정하지 않은 field는 내용으로 다룬다(이 문장은 작성 agent가 더했다: 정해지지 않은 것이 나가지 않게 하는 쪽이다). 소유자가 metadata를 더 좁게 정하면 그 문장을 고친다.
13. **Reference 기반 구현 정책의 적용**(ADR-039의 그 절과 한계 15. 소유자 지시 33 뒤에 적었다). 넷이다. (ㄱ) 대상을 문서와 기록만 바꾸는 task를 뺀 P2–P7의 모든 task로 읽었다: 문서와 기록만 바꾸는 task에는 절차를 걸지 않았다. CI, test, 검증, 배포의 task(P2-008, P2-010 같은 것)는 대상에 든다(처음에는 "제품의 기능을 설계하고 구현하는 task"라고 적어 그런 task가 빠지는 것으로 읽힐 수 있었다: 4차 독립 리뷰 뒤에 ADR-039의 글을 이 문장에 맞췄다). (ㄴ) 기존 분석의 commit보다 새 commit을 읽을지는 그 task가 정한다고 읽었다: Reference가 그 뒤에 바뀌었는지를 task마다 확인하게 하지는 않았다(지시의 "개발 속도 저하를 방지"). (ㄷ) 관련 Reference가 없는 task도 없다는 것을 한 줄로 적게 했다(조정 agent의 결정: 빠뜨린 것과 없는 것을 가르려고). (ㄹ) Reference를 실행하지 않으므로 성능과 안정성의 비교는 code를 읽어 얻은 구조상의 판단이라고 적었다: 실행해 재기를 바라면 license와 보안의 규칙("검증되지 않은 외부 설치 스크립트를 실행하지 않는다")에 닿는 결정이다.

## 문장마다 다시 읽은 결과 (조정 agent의 결정 14)

ADR-039 전부, Runtime 명세의 "Command Center 계약" 절, 관측 명세의 "P2의 최소", P2 prompt의 더한 줄(31–41)을 문장마다 한 물음으로 다시 읽었다: 이 문장이 agent나 제품에게, 소유자의 세 지시나 기존 보안 규칙이 허락하지 않은 일을 허락하는가. **작성자의 읽기이고 독립 리뷰가 아니다.**

- 위 표의 결함들이 그 물음에 걸린 문장이었다(credential의 예외, 사람 없는 입력의 상태, 조건부 제어, 통제 없이 보내는 run, 기본 기한으로 읽힐 수 있는 문장, terminal 통로를 "예외 후보"라고 한 문장). 모두 좁히는 쪽으로 고쳤다.
- 그 밖에 이 읽기에서 더 좁힌 문장 다섯(reviewer의 결함이 아니다. 작성자가 더했고 조정 agent가 뺄 수 있다): (1) APPROVAL_REQUIRED의 예에 "자동으로 넘어가는 전환은 없다"를 적었다(기존 "유료 fallback 거부"). (2) `CapabilitySnapshot`의 credential 참조는 계정의 e-mail이나 계정 id를 싣지 않는다. (3) `RunSpec`의 권한 mode에 provider CLI의 권한 확인을 통째로 끄는 값은 없다. (4) 수집 항목의 CPU·memory 사용량은 사용자의 PC에서 읽는 범위의 결정(목록 3) 뒤에만 읽는다. (5) "수집이 멈춰도 실행은 멈추지 않는다"는 telemetry에 대한 문장이고 감사 기록에는 해당하지 않는다.
- 남겨 둔 것(허락으로 읽힐 수 있으나 기존 글이 이미 정한 것): 그 run에 정한 기한으로 끝내는 것(위 읽기 1), 유료 profile로의 전환이 승인 기록이 있으면 되는 것(Runtime 명세의 기존 문장 "유료 전환은 명시적 profile/예산 승인"), 사람의 Attach와 Send Input(Worker 명세의 기존 문장 "raw 입력은 사용자 행위·scope·TTL 승인": 계약은 별도 승인).
- 이 문서들이 여는 것으로 읽은 것은 없다: 별도 승인 열넷(2차 리뷰 뒤로 열다섯)은 모두 "승인 전에 만들지 않는다"이고([merge]로 적힌 변경은 branch에서 만들어 merge 때 승인을 기다린다: 2차의 N1), credential류의 수집, 브라우저가 Worker에 직접 붙는 길, CLI의 세션·credential 파일을 읽는 것, 서명 없는 업데이트를 시키는 길은 승인 대상에도 두지 않았다.

## 알려진 한계

- 계약은 글이다. P2-001이 code로 고정하면서 바뀔 수 있다(ADR-039 한계 1).
- 소유자 지시의 기록 link는 OPS-012가 main에 들어올 때까지 죽어 있다. (그 뒤: main을 들인 merge `6b17280`부터 살아 있다.)
- backlog registry는 고치지 않았다: [backlog_changes.md](backlog_changes.md). (2026-12-24: registry는 main에 들어왔고 merge `bcf9fd9`부터 이 branch에도 있다. 여전히 고치지 않았다: 목록의 적용은 따로 하는 변경이다.)
- P2의 기간(3–4주)은 다시 추정하지 않았다. 1차 리뷰 뒤에 task가 하나 더 늘었다(P2-016).
- backlog 변경 목록은 OPS-009 branch의 registry와 견준 것이다: 견준 commit은 그 파일의 머리에 있다. registry가 main에 들어오기 전에 더 바뀌면 다시 견준다. (2026-12-24: main의 registry와 다시 견주었다. 그 파일의 머리.)
- 1차 리뷰 뒤의 수정은 문서의 문장이다. 수용 시험 AT-CC-10·AT-CC-11을 포함해 어느 것도 실행되는 test가 아니다.
- 승인·선행 조건을 구속하지 않는 글이 원본과 같게 적었는지를 기계가 보는 검사는 없다. 3차 리뷰 뒤의 대조는 작성 agent가 읽어서 한 것이고, 뽑는 말에 걸리지 않은 문장은 처음부터 끝까지 읽은 절에서만 보았다("한 번의 대조").
- Reference 분석의 **[앞선 보고]**와 **[확인되지 않음]**은 3차 리뷰의 두 reviewer가 짚은 문장 다섯과 그것을 가리키는 두 줄에만 붙였다. 같은 깊이에 기대는 5항과 6항의 문장에는 붙이지 않았고 "읽는 법"이 그것을 말한다. 어느 문장이 사실과 다른지는 작성 agent가 알 수 없다: Reference 저장소를 읽지 않았다.
- backlog 변경 목록의 제안을 ADR-036의 승인 구분에 대어 본 표(`backlog_class_table.md`)는 작성 agent의 읽기이고 검사가 아니다. 범위 안의 것을 빠뜨렸을 수 있다. N-03과 N-07의 `merge 때`, N-20의 `소유자 결정`처럼 애매해서 무거운 쪽으로 적은 구분은 항목을 registry에 넣는 변경이 근거의 글(`approval_basis`)과 함께 다시 본다: 그 변경이 ADR-036 적용 세부 11·12의 읽기를 항목마다 한다. 목록은 여전히 적용할 변경의 목록이고 registry는 고치지 않았다.
- Reference 기반 구현 정책(소유자 지시 33)은 글이다. task가 기록 다섯을 적었는지를 기계가 보는 검사는 없고(검증 script는 gate 파일이다), 이 변경에는 그 절차를 실제로 해 본 task가 없다: 처음 하는 것은 P2-001이다. 일곱 단계의 "이 저장소에서 하는 일"과 재사용의 경계는 작성 agent가 적은 것이고 그 task가 해 보면서 고칠 수 있다(고치는 것은 그 절의 따옴표 밖의 글뿐이다).
