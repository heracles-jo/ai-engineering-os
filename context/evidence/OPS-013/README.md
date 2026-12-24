# OPS-013 증거 — Command Center, Runtime 계약, Cross-Platform (ADR-039, ADR-040)

모두 작성한 세션(Claude Code, 조정 agent가 띄운 작성 agent)이 돌리고 적은 것이다. **작성자의 기록이고 독립 리뷰가 아니다.** 독립 리뷰의 결과는 PR(#52)에 있고, 1차의 결함마다 한 일은 아래 "1차 독립 리뷰의 결함과 한 일"에 적었다. 이 작업은 문서와 계획이다: 제품 code와 test를 쓰지 않았다.

## 지시와 승인의 근거

- 소유자 지시 28, 29, 30(2026-12-24). 원문의 기록은 `context/audits/2026-12-24_OWNER_INSTRUCTION_28.md`, `…_29.md`, `…_30.md`이고 다른 task(OPS-012)가 더한다: 이 branch에는 아직 없다.
- 읽은 승인: 지시 28 §12("기존 승인 정책과 충돌하지 않는 범위의 설계 구체화, 문서 변경, Task 편입, Commit, Push, PR 및 검증 후 Merge를 승인한다. 기존 Q1~Q30의 변경, 신규 외부 의존성 도입, 새로운 과금, 보안 경계 변경 또는 Breaking Change는 별도 승인 대상으로 유지한다."), 지시 29 §5(BL-035의 Windows 작업을 P7에서 P2로, "해당 지시 범위의 아키텍처 및 요구사항 변경을 승인한다")와 §8(PRD, Architecture, ADR, Roadmap, Task Catalog, Backlog, AGENTS.md, CLAUDE.md, Phase Prompt, Traceability에 "필요한 범위만" 반영), 지시 30의 10("관련 문서, ADR, Roadmap, Backlog 및 Phase별 검증 기준에 반영").
- 이 승인들이 gate 파일의 변경을 merge 때의 명시 승인에서 빼 주는지는 작성자가 정하지 않았다: 아래 "gate 파일에서 바꾼 줄"을 그대로 내고 조정 agent와 소유자가 본다.

## commit

| commit | 내용 |
|---|---|
| `de3dfd6` | 문서 전부(ADR 둘, 차이 분석, 명세·계획·prompt의 더한 절과 주, cross build 기록, backlog 변경 목록) |
| `e754973` | 이 README, `context/ACTIVE_TASKS.yaml`의 OPS-013 기록, `context/HANDOFF.md`와 `context/PROJECT_STATUS.md`의 항목 |
| `5d76796` | 작성자가 리뷰 전에 스스로 고친 것 둘. (1) 로드맵의 P2·P3 절에 더한 줄의 자리를 Gate 줄 바로 뒤로 옮겼다: 다른 열린 branch(OPS-012)가 고치는 "개발 방식" 줄과 붙어 있어 merge가 부딪쳤다(`git merge-tree`로 확인). (2) 이 작업이 새로 쓴 문장 가운데 Phase를 넘어가는 절차를 말하던 셋(로드맵의 대조 절 둘, 인계 하나)을 그 절차를 말하지 않게 고쳤다: 그 절차는 이 task의 범위가 아니고 OPS-012(ADR-038)가 다룬다. `e754973`에서 다시 돌린 것: `make check` exit 0, `validate_bundle.py` PASS, `git diff --check` 출력 없음 |
| `31946b1` | 이 README의 개인 정보 검사 줄을 고쳤다(넓힌 정규식에 걸리는 한 줄이 기존 PRD 문장의 인용이라는 것). 조정 agent가 이 commit을 그대로 올려 PR #52가 되었고 1차 독립 리뷰가 이 commit을 보았다 |
| `0750c9a` | 1차 독립 리뷰의 결함을 한 번에 고친 것(문서 23개: 계약의 문장, 기록, 증거). 아래 "전달과 독립 리뷰"와 "1차 독립 리뷰의 결함과 한 일" |
| 그 뒤의 commit(이 줄을 담았다) | `0750c9a`에서 돌린 검사의 결과를 적었다(이 README와 ACTIVE_TASKS의 두 줄). 아래 "1차 독립 리뷰 뒤에 돌린 검사" |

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

건드리지 않은 gate 파일: `GEMINI.md`, `prompts/phases/P0.md`·`P1.md`, `prompts/MASTER_PROMPT.md`, `prompts/roles/`, `policies/`, 헌법, `.github/workflows/`, `scripts/`, `Makefile`. `GEMINI.md`에 같은 가리키는 줄이 필요한지는 정하지 않았다: 지시 29 §8의 목록에 없다.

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
- Reference 프로젝트 넷의 내용과 license: 조정 agent가 준 요약이다. 그 저장소를 내가 읽지 않았다. 그 프로젝트의 code, 식별자, 화면의 글, asset은 이 저장소에 넣지 않았다.
- provider마다의 공식 surface(세션 목록, 인증 상태 조회, 구조화된 event, 사용량, telemetry): 공급자의 문서를 이 세션에서 읽지 않았다. 그래서 명세에 사실로 적지 않고 UNVERIFIED와 "P2-002–P2-004가 확인한다"로 적었다.
- GitHub-hosted runner의 label과 비용: 읽지 않았다(P2-010의 일로 적었다).
- Linux arm64 Control Plane의 VM_VERIFIED: "linux/arm64"라고 적은 기록은 없다. Compose의 build가 host의 architecture를 쓴다는 것(Makefile)과 두 Mac의 환경 기록이 arm64라는 것에서 얻은 것이다.

## 전달과 독립 리뷰

- 조정 agent가 이 branch를 고치지 않고 올렸다: **PR #52**(head `31946b1`).
- CI(`31946b1`): 다섯 job 모두 통과 — `linux amd64 (go, web, docs)` 3분 32초, `linux amd64 (integration)` 12분 43초, `linux amd64 (e2e)` 2분 36초, `linux amd64 (compose)` 1분 13초, `macos arm64 (go)` 6분 35초. 작성자는 CI를 직접 보지 않았다: 조정 agent가 전한 값이다.
- **독립 리뷰 1차(`31946b1`)**: Codex CLI — **FAIL**(high 2, medium 9, low 4). 새 문맥의 Claude reviewer — **PASS**(low 16). 둘 다 `31946b1`을 보았다. **이 task는 독립 리뷰를 지나지 않았다**: 고친 commit을 같은 reviewer들이 다시 본다. 판정과 등급은 reviewer의 것 그대로 적었고 작성자가 바꾸거나 뺀 것이 없다.
- 리뷰 보고서의 원문은 조정 agent가 가지고 있다(저장소에 넣을지는 조정 agent가 정한다).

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

**위 검사 뒤에 main이 움직였다.** OPS-012가 main에 들어와(PR #51) `origin/main`이 `cb37a8b`에서 `05edcbb`가 되었다. 이 branch의 base는 `cb37a8b` 그대로다(작성 agent는 rebase도 main의 merge도 하지 않았다). `409a1e9`에서 다시 본 것: `git merge-tree --write-tree --name-only HEAD origin/main`(`05edcbb`)의 충돌은 하나, `context/PROJECT_STATUS.md`다(main의 OPS-012 줄과 이 branch의 OPS-013 줄이 파일 끝의 같은 자리에 더해졌다: 두 줄을 다 두면 된다). 그 밖의 파일은 자동으로 합쳐지고 합쳐진 `context/ACTIVE_TASKS.yaml`은 JSON으로 읽힌다. `origin/agent/OPS-009-1`(`2f77ec3`)과의 충돌도 그 파일 하나다. main이 움직인 뒤의 diff는 base에서 잰다(`git diff origin/main...HEAD`): 위 표의 수(더한 줄, 지운 줄, gate 파일의 numstat)는 base `cb37a8b`에서 잰 것이다. merge 조건의 "base가 지금의 main"은 아직 아니다: main을 이 branch에 들이는 일과 그 뒤의 CI가 남았다. 소유자 지시 28·29·30의 기록(ADR-039·040의 link 셋)은 이제 main에 있다.

## 별도 승인 목록의 번호

ADR-039 "별도 승인으로 남는 것"은 열에서 열넷이 되었다. 1–6과 8–10은 번호와 내용이 그대로다. 7은 둘로 갈랐다: 7은 실제 provider 호출과 실제 로그인의 허락(BL-227), 11은 ADR-020 C2(BL-164). 더한 것: 12 terminal 내용의 기록, 13 Worker 업데이트의 서명·channel·배포·rollout, 14 밖에서 시작된 세션의 제어. **어느 것도 승인된 것이 아니다.** credential·secret·API key·OAuth token의 수집은 이 목록에 없다: 승인으로도 열지 않는다.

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
9. **가진 NAS를 Control Plane의 container 검증에 써도 되는가**(N-11의 NAS 부분). 장비는 있다: 쓰는 것이 소유자의 결정이다.

## 문장마다 다시 읽은 결과 (조정 agent의 결정 14)

ADR-039 전부, Runtime 명세의 "Command Center 계약" 절, 관측 명세의 "P2의 최소", P2 prompt의 더한 줄(31–41)을 문장마다 한 물음으로 다시 읽었다: 이 문장이 agent나 제품에게, 소유자의 세 지시나 기존 보안 규칙이 허락하지 않은 일을 허락하는가. **작성자의 읽기이고 독립 리뷰가 아니다.**

- 위 표의 결함들이 그 물음에 걸린 문장이었다(credential의 예외, 사람 없는 입력의 상태, 조건부 제어, 통제 없이 보내는 run, 기본 기한으로 읽힐 수 있는 문장, terminal 통로를 "예외 후보"라고 한 문장). 모두 좁히는 쪽으로 고쳤다.
- 그 밖에 이 읽기에서 더 좁힌 문장 다섯(reviewer의 결함이 아니다. 작성자가 더했고 조정 agent가 뺄 수 있다): (1) APPROVAL_REQUIRED의 예에 "자동으로 넘어가는 전환은 없다"를 적었다(기존 "유료 fallback 거부"). (2) `CapabilitySnapshot`의 credential 참조는 계정의 e-mail이나 계정 id를 싣지 않는다. (3) `RunSpec`의 권한 mode에 provider CLI의 권한 확인을 통째로 끄는 값은 없다. (4) 수집 항목의 CPU·memory 사용량은 사용자의 PC에서 읽는 범위의 결정(목록 3) 뒤에만 읽는다. (5) "수집이 멈춰도 실행은 멈추지 않는다"는 telemetry에 대한 문장이고 감사 기록에는 해당하지 않는다.
- 남겨 둔 것(허락으로 읽힐 수 있으나 기존 글이 이미 정한 것): 그 run에 정한 기한으로 끝내는 것(위 읽기 1), 유료 profile로의 전환이 승인 기록이 있으면 되는 것(Runtime 명세의 기존 문장 "유료 전환은 명시적 profile/예산 승인"), 사람의 Attach와 Send Input(Worker 명세의 기존 문장 "raw 입력은 사용자 행위·scope·TTL 승인": 계약은 별도 승인).
- 이 문서들이 여는 것으로 읽은 것은 없다: 별도 승인 열넷은 모두 "승인 전에 만들지 않는다"이고, credential류의 수집, 브라우저가 Worker에 직접 붙는 길, CLI의 세션·credential 파일을 읽는 것, 서명 없는 업데이트를 시키는 길은 승인 대상에도 두지 않았다.

## 알려진 한계

- 계약은 글이다. P2-001이 code로 고정하면서 바뀔 수 있다(ADR-039 한계 1).
- 소유자 지시의 기록 link는 OPS-012가 main에 들어올 때까지 죽어 있다.
- backlog registry는 고치지 않았다: [backlog_changes.md](backlog_changes.md).
- P2의 기간(3–4주)은 다시 추정하지 않았다. 1차 리뷰 뒤에 task가 하나 더 늘었다(P2-016).
- backlog 변경 목록은 OPS-009 branch의 registry와 견준 것이다: 견준 commit은 그 파일의 머리에 있다. registry가 main에 들어오기 전에 더 바뀌면 다시 견준다.
- 1차 리뷰 뒤의 수정은 문서의 문장이다. 수용 시험 AT-CC-10·AT-CC-11을 포함해 어느 것도 실행되는 test가 아니다.
