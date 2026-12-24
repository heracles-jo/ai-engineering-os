# OPS-013 증거 — Command Center, Runtime 계약, Cross-Platform (ADR-039, ADR-040)

모두 작성한 세션(Claude Code, 조정 agent가 띄운 작성 agent)이 돌리고 적은 것이다. **작성자의 기록이고 독립 리뷰가 아니다.** 독립 리뷰의 결과는 PR에 적는다. 이 작업은 문서와 계획이다: 제품 code와 test를 쓰지 않았다.

## 지시와 승인의 근거

- 소유자 지시 28, 29, 30(2026-12-24). 원문의 기록은 `context/audits/2026-12-24_OWNER_INSTRUCTION_28.md`, `…_29.md`, `…_30.md`이고 다른 task(OPS-012)가 더한다: 이 branch에는 아직 없다.
- 읽은 승인: 지시 28 §12("기존 승인 정책과 충돌하지 않는 범위의 설계 구체화, 문서 변경, Task 편입, Commit, Push, PR 및 검증 후 Merge를 승인한다. 기존 Q1~Q30의 변경, 신규 외부 의존성 도입, 새로운 과금, 보안 경계 변경 또는 Breaking Change는 별도 승인 대상으로 유지한다."), 지시 29 §5(BL-035의 Windows 작업을 P7에서 P2로, "해당 지시 범위의 아키텍처 및 요구사항 변경을 승인한다")와 §8(PRD, Architecture, ADR, Roadmap, Task Catalog, Backlog, AGENTS.md, CLAUDE.md, Phase Prompt, Traceability에 "필요한 범위만" 반영), 지시 30의 10("관련 문서, ADR, Roadmap, Backlog 및 Phase별 검증 기준에 반영").
- 이 승인들이 gate 파일의 변경을 merge 때의 명시 승인에서 빼 주는지는 작성자가 정하지 않았다: 아래 "gate 파일에서 바꾼 줄"을 그대로 내고 조정 agent와 소유자가 본다.

## commit

| commit | 내용 |
|---|---|
| `de3dfd6` | 문서 전부(ADR 둘, 차이 분석, 명세·계획·prompt의 더한 절과 주, cross build 기록, backlog 변경 목록) |
| `e754973` | 이 README, `context/ACTIVE_TASKS.yaml`의 OPS-013 기록, `context/HANDOFF.md`와 `context/PROJECT_STATUS.md`의 항목 |
| 그 뒤의 commit(이 줄을 담았다) | 작성자가 리뷰 전에 스스로 고친 것 둘. (1) 로드맵의 P2·P3 절에 더한 줄의 자리를 Gate 줄 바로 뒤로 옮겼다: 다른 열린 branch(OPS-012)가 고치는 "개발 방식" 줄과 붙어 있어 merge가 부딪쳤다(`git merge-tree`로 확인). (2) 이 작업이 새로 쓴 문장 가운데 Phase를 넘어가는 절차를 말하던 셋(로드맵의 대조 절 둘, 인계 하나)을 그 절차를 말하지 않게 고쳤다: 그 절차는 이 task의 범위가 아니고 OPS-012(ADR-038)가 다룬다. `e754973`에서 다시 돌린 것: `make check` exit 0, `validate_bundle.py` PASS, `git diff --check` 출력 없음 |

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

모두 **더한 줄**이다. 기존 줄은 한 글자도 바꾸지 않았다(`git diff --numstat`의 삭제 0).

| 파일 | 더한 곳 (`de3dfd6`의 줄) | 내용 | 근거 |
|---|---|---|---|
| `AGENTS.md` | 4 (한 줄, "Go-first" 줄 뒤) | 지원 목표 플랫폼, provider adapter는 OS Adapter의 interface만 쓴다, 검증 상태 여섯과 표의 자리, 장비 대기는 gate를 막지 않고 다섯 가지는 그대로 막는다 | 지시 29 §8(AGENTS.md에 반영), §1·§3, 지시 30의 4·7·8·10 |
| `CLAUDE.md` | 4 (한 줄) | AGENTS.md의 그 줄을 가리킨다 | 지시 29 §8(CLAUDE.md에 반영) |
| `prompts/phases/P2.md` | 29–39 (빈 줄, 제목, 항목 아홉) | 31: 범위와 task가 있는 곳. 32: P2-001이 첫 task이고 OS 경계의 분석이 먼저다. 33: 지원 상태 다섯과 값 구분 넷. 34: P2와 P3의 경계. 35: Managed·Discovered, Attach·Send Input, Hook. 36: 시간·CPU만으로 끝내지 않는다. 37: 별도 승인으로 남은 것은 승인 전에 만들지 않는다. 38: 두 장비의 열두 단계. 39: 검증 상태와 gate 문장의 읽기 | 지시 28 §12("P2 및 후속 Phase Prompt"), §3–§8, §10, §13 끝("P2-001부터 실제 구현"), 지시 29 §3("P2의 Runtime Adapter 구현 전에 OS 종속성을 분석"), §8, 지시 30의 1–10 |
| `prompts/phases/P3.md` | 23–28 ("개발 방식 전환" 절 앞. 제목, 항목 넷, 빈 줄) | 더해진 task와 구절, P3가 P2 위에 더하는 것과 watchdog, OS가 다른 Worker로의 인계, 검증 상태와 "worker failover"의 읽기 | 지시 28 §8·§11[P3], 지시 29 §4·§5[P3], 지시 30의 10 |
| `prompts/phases/P4.md` | 29–32 (빈 줄, 제목, 항목 둘) | OS를 가리지 않는 배정과 인계, 검증 상태 | 지시 29 §5["P4 이후"], 지시 30의 10 |
| `prompts/phases/P5.md` | 26–29 (빈 줄, 제목, 항목 둘) | P5-005 자체 backlog 처리의 자동화, 검증 상태 | 지시 28 §11[P5], 지시 30의 10 |
| `prompts/phases/P6.md` | 26–28 (빈 줄, 제목, 항목 하나) | 검증 상태 | 지시 30의 10 |
| `prompts/phases/P7.md` | 21–24 (빈 줄, 제목, 항목 둘) | P7-005 플랫폼 인증과 P7-001의 구절, 검증 상태 | 지시 29 §5[P7], 지시 28 §11[P7], 지시 30의 10 |

건드리지 않은 gate 파일: `GEMINI.md`, `prompts/phases/P0.md`·`P1.md`, `prompts/MASTER_PROMPT.md`, `prompts/roles/`, `policies/`, 헌법, `.github/workflows/`, `scripts/`, `Makefile`. `GEMINI.md`에 같은 가리키는 줄이 필요한지는 정하지 않았다: 지시 29 §8의 목록에 없다.

## 리뷰 전 자체 점검 (ADR-035 결정 2)

작성자의 주장이다. reviewer는 이것을 판정의 근거로 삼지 않는다.

| 항목 | 본 것 |
|---|---|
| 수용 기준 | ACTIVE_TASKS의 OPS-013 기록의 (1)–(8)을 하나씩 대어 보았다. 지시 28 §12의 아홉 가지 정보가 task catalog의 표 열에 다 있는지(스물세 줄), 지시 28 §13의 여섯 보고 항목이 차이 분석 3절에 다 있는지, 지시 30의 열 항목이 ADR-040 결정 7·8과 prompt의 줄에 다 있는지 보았다 |
| 정상과 예외 처리 | code가 없다. 계약의 글에서 본 것: capability가 SUPPORTED가 아닐 때, 값이 없을 때(UNKNOWN과 0의 구분), provider의 공식 수단이 없을 때(UNVERIFIED), 수집이 멈출 때, stream이 끊길 때의 동작이 Runtime·관측 명세에 적혀 있는가 |
| 경계값 | 표의 개수를 세었다: capability 15, 지원 상태 5, 세션 상태 17, 장애 10, OS 기능 15, 화면 19(표 17줄: Skills·MCP Servers·Plugins가 한 줄), 요구사항 18, 검증 상태 6. P2와 P3의 경계(단일 run과 배정)가 ADR-039, Runtime 명세, CONTRACTS의 주, P2·P3 prompt에서 같은 말인지 보았다 |
| 동시성과 경쟁 상태 | code가 없다. 다른 열린 branch(OPS-009 `880a61b`, OPS-012 `d7b2a9f`)와 같은 줄을 고치지 않도록 넣는 자리를 골랐고 `git merge-tree`로 대어 보았다: 부딪치는 것은 `context/PROJECT_STATUS.md`의 끝 하나다(시간순으로 끝에 붙이는 파일이어서 두 branch 모두와 부딪친다. 양쪽 줄을 다 두면 풀린다) |
| 데이터 유실과 중복 처리 | 기존 문장을 지우지 않았다(지워진 줄 11개는 모두 줄 끝에 주를 붙인 것). task와 backlog의 중복: 기존 task·항목이 가진 것은 새로 만들지 않고 구절을 더했다(차이 분석 3절의 표, backlog 변경 목록 3절). 계약의 글에서: 결과가 불명확하면 다시 실행하지 않는다 |
| 실패 뒤의 복구 | 문서 변경이다. 되돌리려면 이 branch의 commit을 revert한다: 다른 파일이 새 문서에 기대지 않는다(새 절과 주가 새 ADR을 가리킬 뿐이다) |
| 기존 기능의 회귀 | `make check` 결과는 위 표. 제품 code·test·workflow·script의 diff가 없다 |
| 빠진 test | 새 요구사항의 수용 시험(AT-CC·AT-XP·AT-PV)은 글이고 실행되는 test가 아니다: `evals/CASES.json`에 넣지 않았다(검증 script가 30개로 고정한다). Markdown의 link를 보는 검사가 저장소에 없다: 임시 script로 한 번 보았을 뿐이다. 플랫폼 표와 문서의 "지원" 표현이 어긋나지 않는지를 보는 자동 검사는 없다 |
| 기존 ADR과 계약 | ADR-002·005·009·013·014·015·016·018·019·020·024·028·031·032·034·035와의 관계를 ADR-039 "기존 정책과의 대조"와 ADR-040 "기존 gate·수용 문장과의 대조"에 적었다. POL-009·POL-024·POL-028의 최초 도입 Phase와 수용 문장은 고치지 않았다. Worker stream과 REST의 구현된 계약 파일은 건드리지 않았다. ADR-009의 승인된 표에 trace exporter가 있다는 것과 ADR-024 결정 3(외부 Collector 없음)의 관계는 ADR-039 "별도 승인으로 남는 것" 1에 적었다 |

## 확인한 것과 받아 쓴 것

**이 세션에서 저장소의 파일로 직접 확인한 것** (`cb37a8b`):
- 여섯 대상의 build와 vet(위).
- `cmd`와 `internal`의 test가 아닌 Go 파일에 process group, job object, PTY를 다루는 code가 없다. migration은 00001–00012다. `web/package.json`에 terminal library가 없다. `go.mod`에 OTLP exporter, Prometheus, 장비 metric library가 없다. `web/app`의 route는 overview, settings, workers, login, setup이다.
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

## 알려진 한계

- 계약은 글이다. P2-001이 code로 고정하면서 바뀔 수 있다(ADR-039 한계 1).
- 소유자 지시의 기록 link는 OPS-012가 main에 들어올 때까지 죽어 있다.
- backlog registry는 고치지 않았다: [backlog_changes.md](backlog_changes.md).
- P2의 기간(3–4주)은 다시 추정하지 않았다.
