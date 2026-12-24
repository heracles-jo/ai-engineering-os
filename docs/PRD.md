# PRD — AI Engineering OS
## 문제 및 목표
여러 PC에서 Skill/Prompt/규칙/MCP 설정을 수동 동기화하고, AI별 세션과 학습 경험이 분절되는 문제를 해결한다. 단일 콘솔에서 AI 개발 조직을 운영하고 프로젝트·개인 지식을 축적한다. 사용자 개인용으로 시작하여 기업으로 확장한다. 로컬 LLM/모델 훈련은 비목표다.

## 사용자 및 대표 시나리오
- 개인 개발자: 회사 MacBook 설정 변경 → 승인된 개인 범위의 집 Mac mini에 수렴; 비밀·회사 기밀 제외.
- 개발 리드: 기능 요청 → 계획 및 DAG 생성 → 역할별 agent/runtime/model/effort/worker 추천 → 승인 → 구현 및 독립 QA → PR → 지식 반영.
- 운영자: worker 단절 → 임대 만료 및 fencing → 부작용 확인 → checkpoint 기반 재배치/대기.
- 개인 학습자: Markdown·사용자 노트·코드 diff 수집 → 출처 있는 지식 후보 → 검증 → 다음 작업 retrieval.
- 관리자: 기업 Tenant에서 개인 기억 공유 금지, 예산 및 작업 승인, 감사 이력, 서명된 release.

## MVP 릴리스 정의
R1(P1): MacBook/Mac mini 또는 Linux Worker 두 대 연결; 중앙 Git revision 동기화; 웹 상태, 권한, 로그; 충돌 해결.
R2(P2): 공식 AI CLI 연결, interactive 터미널/허용된 automation, 실제 인증 프로필 선택. 세 공급자 capability가 미확인일 때 fake success 대신 blocked 상태.
R3(P3): DAG, 모델 및 노력 선택·설명, Git 격리, checkpoint, Temporal 실행, 별도 평가·승인. 이 단계 완료 후 제한 self-dev.
이후 P4 지식, P5 SDLC, P6 진화/능동 실행, P7 기업. 기업 경계 및 최소 관측·백업은 처음부터 적용.
## 기능 요구사항
세부 30개 정책, 요구사항 ID 및 수용 기준은 PROJECT_CONSTITUTION.md와 TRACEABILITY.csv를 참조한다. 권한·비용·테넌트·지원 capability는 품질 점수보다 우선한다.
### Command Center와 Cross-Platform (소유자 지시 2026-12-24, [ADR-039](adr/ADR-039.md)·[ADR-040](adr/ADR-040.md))
- **핵심 사용자 경험**: 하나의 Web Console에서 여러 장비와 각 장비의 AI 개발 환경을 통합 관리한다. 사용자는 한 화면에서 어느 장비에서, 어떤 AI와 model이, 어떤 project와 task를, 얼마나 오래 돌리는 중이며, 나아가고 있는지, 승인을 기다리는지, 오류나 정체인지, 무엇을 만들었는지를 안다. 모든 제어는 Control Plane의 인증·권한·정책·감사를 거친다. AI credential은 중앙으로 모으지 않는다.
- **지원 목표 플랫폼**: macOS arm64, macOS amd64, Linux amd64, Linux arm64, Windows amd64 native, Windows arm64 native, Windows WSL2. Windows는 WSL2 없이도 독립적으로 동작할 수 있어야 한다(목표다: 지금 Windows에서 실행해 본 것은 없다). Control Plane의 container 배포 대상으로 Docker·Podman·Synology NAS를 고려하고, iOS·iPadOS·Android는 responsive web의 원격 관제 대상이다. 목표와 검증된 지원은 다르다: 플랫폼마다 어디까지 검증되었는지는 [플랫폼 표](architecture/COMMAND_CENTER_GAP.md)가 말한다.
- 기능별로 지금 있는 것과 없는 것은 [차이 분석](architecture/COMMAND_CENTER_GAP.md), 계약은 [Runtime 명세](specifications/RUNTIME.md), 화면은 [UI 명세](specifications/UI.md)에 있다.

**하위 요구사항.** 정책 30개와 추적표의 30줄은 그대로다(추적표는 검증 script가 정책 30 = 30줄 = 수용 case 30으로 고정한다). 아래는 그 정책들 아래의 요구사항이고 [전환 gate](DEVELOPMENT_TRANSITION.md)의 TG 표와 같은 꼴이다: 줄마다의 정책 id가 추적표의 그 정책 줄로 이어진다. 수용 시험(AT-CC·AT-XP·AT-PV)의 결과는 그 task의 증거와 Phase의 gate 보고서에 적는다. task마다의 범위·의존·검증 방법·승인 조건은 [task catalog](TASK_CATALOG.md)에 있다.

| id | 요구 | 정책 | 명세 | 수용 시험 | 최초 Phase | task |
|---|---|---|---|---|---|---|
| CC-01 | 장비 관리: 등록된 모든 장비의 OS와 architecture, host 상태, CPU·memory·disk, 연결과 마지막 heartbeat, Worker version과 capability, 세션 수와 동시 실행 한도, 그룹과 tag, 사용자와 team 소속, drain과 사용 중지, 인증서 상태와 폐기 | POL-004, POL-020, POL-023 | UI, WORKER | AT-CC-01: 두 장비를 등록하면 장비 화면이 그 항목을 실제 API의 값으로 보이고, 읽지 못한 값은 0이 아니라 모름으로 보인다. drain한 장비는 새 run을 받지 않는다 | P1(있는 것), P2, P3 | P2-011, P2-012, P2-014, P3-002, P3-008 |
| CC-02 | provider 관리: 장비마다 설치된 AI CLI, 실제 version, 실행 가능 여부, 인증 상태, model·effort·capability, interactive와 공식 automation의 지원, resume, 사용량·비용을 볼 수 있는 범위, 상태와 오류. credential 자체는 중앙에 없고 상태와 참조만 있다 | POL-005, POL-012, POL-022 | RUNTIME, UI | AT-CC-02: 두 장비에서 세 provider가 탐색되어 version·capability·인증 상태가 장비별로 보인다. 중앙의 DB·log·event·Git에 credential 원문이 없다(AT-005의 검사) | P2 | P2-001, P2-011, P2-002–P2-004, P2-014 |
| CC-03 | 세션 관리: 모든 장비의 세션을 장비·사용자·project별로, 실행 시간·마지막 활동·model·승인 대기·종료 상태와 함께 본다. Managed와 Discovered를 가르고 Discovered는 공식 수단으로만 찾으며 조회 전용이다. run은 Managed 세션에만 있다 | POL-012, POL-019, POL-023 | RUNTIME, UI | AT-CC-03: 시작한 run이 세션 목록에 그 항목과 함께 보인다. 공식 목록 수단이 확인되지 않은 provider의 Discovered 세션은 UNVERIFIED로 보이고 찾지 않는다. Discovered 세션에는 AEOS가 만든 run이 없고, 그 세션에 대한 제어 요청(시작·취소·입력·attach·resume)은 동의나 승인이 있어도 P2에서 모두 거절된다 | P2 | P2-012, P2-014 |
| CC-04 | Adapter 계약: 필수 다섯 operation은 그대로, capability 열다섯을 필수와 선택으로, capability마다 지원 상태 다섯 가운데 하나, 확인되지 않은 것은 꺼짐, 새 provider는 core 변경 없이 | POL-012, POL-022 | RUNTIME | AT-CC-04: fake adapter 둘 이상이 같은 적합성 test를 지난다(AT-012). `Validate`가 허용하는 것은 SUPPORTED인 capability와, APPROVAL_REQUIRED이면서 그 capability가 요구하는 승인이 그 동작에 대해 기록된 capability뿐이고, 그 밖(DISABLED_BY_POLICY, UNSUPPORTED, UNVERIFIED, 승인 기록이 없는 APPROVAL_REQUIRED)은 이유와 함께 거절한다. 사람 없는 실행과 사람 없는 입력은 제품 안의 승인 기록이 있어도 DISABLED_BY_POLICY로 거절된다(소유자의 사전 허가가 기록되기 전). fake provider를 하나 더할 때 core를 고치지 않는다(AT-022) | P2 | P2-001 |
| CC-05 | Registry: Skill·Prompt·Rule·MCP Server·Plugin·Hook·Subagent Template을 범위 여섯에서, 설정 revision 위에 관리한다. 실행 가능한 것은 출처·version·권한·승인을 선언한다 | POL-008, POL-019, POL-022 | SYNC, UI | AT-CC-05: 한 항목이 종류·version·범위·켜짐과 함께 장비별로 보이고, 끄면 그 장비에서 빠지고 되돌리면 돌아온다. 호환되지 않는 설정은 그렇게 표시된다. 실행 파일(Hook 포함)의 배포 요청은 DISABLED_BY_POLICY로 거절된다 | P2(종류 여섯과 범위 넷), P3(Subagent Template, Project 범위), P7(Team 범위) | P2-015, P2-005, P3-003, P7-001 |
| CC-06 | 관측: 식별자 열하나의 상관관계, 수집 항목 열다섯(지원 범위에서), 값 구분 넷, 늘어나는 id를 label로 쓰지 않음, credential·secret·API key·OAuth token은 예외 없이 모으지 않음, 민감한 prompt와 terminal 원문은 모으지 않음(관측 명세의 세 구분), run의 event는 소유자가 범위를 정하기 전에는 metadata만 PC 밖으로 나감, 감사와 telemetry의 분리, 수집이 멈춰도 실행은 계속 | POL-024, POL-020 | OBSERVABILITY | AT-CC-06: 한 run의 기록이 Tenant·Project·Worker·Provider·Session·Trace로 이어진다. 사용량 값마다 값 구분이 있다. metric의 label에 세션·task id가 없다. span·log·event·metric에 credential·secret·API key·OAuth token이 없고 그것을 켜는 설정이 없다. prompt와 terminal의 원문도 없다. Worker에서 나가는 run의 event에 내용이 없다(metadata만: 소유자가 범위를 정하기 전). 수집하는 쪽을 멈춰도 run이 끝까지 돈다 | P2 | P2-013 |
| CC-07 | Lifecycle과 health: 세션 상태 열일곱, 생존과 진행의 구분, 장애 열 가지의 근거, 정체의 추정·시간·CPU만으로 끝내지 않음, 기한은 그 run에 정한 것만(기본으로 없음), 불명확하면 다시 실행하지 않음 | POL-012, POL-018, POL-009 | RUNTIME, WORKER | AT-CC-07: fake adapter로 상태 열일곱의 전이를 본다. 살아 있고 진행이 없는 run이 SUSPECTED_STALL로 표시되고 끝내지지 않는다. 취소와 그 run에 정해 둔 기한은 process tree를 끝낸다. 기한을 정하지 않은 run은 시간이 지나도 끝내지지 않는다. Worker가 끊기면 DISCONNECTED가 되고, 다시 붙으면 실제 상태가 보고되며 run이 다시 실행되지 않는다 | P2(수집과 제어), P3(복구와 재할당) | P2-012, P3-003, P3-005 |
| CC-08 | 화면: 열아홉 화면, 장비 → Agent → 세션 → Task → Trace의 탐색, 모든 제어는 Control Plane을 거침, 한국어 기본과 다국어 준비, desktop·tablet·mobile 반응형 | POL-023, POL-019 | UI | AT-CC-08: 장비 → 세션 → run의 탐색이 실제 data로 된다. 모든 제어가 REST의 변경 요청이고 감사 기록이 남는다. 새 화면의 e2e가 desktop·tablet·mobile viewport에서 지난다. 화면의 글이 catalogue에 있다 | P2, P3 | P2-014, P3-008 |
| CC-09 | 실제 두 장비의 검증 시나리오 열둘(지시 28 §10): 등록, 세 provider 탐색, version과 capability, 인증과 실행 가능 여부, 승인된 provider에서의 실제 실행, 세션 상태, event, 승인·입력 대기, 중단과 재개, 단절과 재접속, 실제 사용량과 미지원의 구분, 권한과 tenant 격리 | POL-012, POL-004, POL-005, POL-026 | RUNTIME, P2 prompt | AT-CC-09: 열두 단계의 결과가 Machine A(macOS arm64 laptop)와 Machine B(macOS arm64 desktop)에서 기록된다. 실제 AI 실행은 승인된 인증과 공식 지원 범위 안에서만 한다. 지원되지 않는 단계는 그 지원 상태로 기록한다 | P2 | P2-008(P2 gate의 smoke) |
| CC-10 | run을 보내기 전의 통제(ADR-013이 일을 내려보내는 때에 건 것): 보내기 직전에 그 Worker의 인증서 상태를 다시 확인한다. key 보호가 약하거나 확인되지 않은 Worker에는 높은 위험의 run을 보내지 않는다. 실행 중인 run이 있는 동안 권한이 철회되면 그 run은 계약이 정한 대로 끝난다(lease가 없는 P2에서의 길은 P2-001이 정한다) | POL-004, POL-019, POL-012 | RUNTIME, WORKER, ADR-013 | AT-CC-10: stream이 열려 있는 Worker의 인증서를 폐기한 직후(다음 heartbeat 전) 그 Worker에 run을 시작하면 보내지지 않고 그 이유가 기록된다. AT-CC-11: key 보호를 약함으로 보고했거나 보고하지 않은 Worker에 높은 위험의 run을 시작하면 거절되고, 위험 등급이 정해지지 않은 run도 같이 거절된다. AT-CC-12: 실행 중인 run이 있는 Worker의 인증서를 폐기하면 그 run이 계약이 정한 대로 끝나고 그 기록이 이유를 싣는다 | P2 | P2-001(계약), P2-012(구현) |
| XP-01 | 지원 목표 플랫폼 일곱, container의 Control Plane, responsive web의 mobile 관제 | POL-028, POL-002 | DEPLOY | AT-XP-01: 플랫폼 표의 칸마다 상태와 증거가 있고, 표가 받치지 않는 플랫폼을 지원한다고 적은 문서가 없다 | P2 | P2-007, P2-008, P2-010 |
| XP-02 | OS Adapter: 열다섯 기능의 공통 interface와 OS별 구현. provider adapter는 OS와 shell에 직접 기대지 않는다 | POL-028, POL-012 | WORKER | AT-XP-02: 열다섯 기능 모두(network, Worker 업데이트와 rollback 포함)의 interface마다 적합성 test가 macOS·Linux·Windows의 CI에서 지난다. 시험용 binary의 교체·재시작·되돌리기가 세 OS에서 지난다. provider adapter의 package에 OS 갈래가 없다(검사로 고정) | P2 | P2-001, P2-006, P2-007, P2-016 |
| XP-03 | OS × provider의 지원은 capability의 탐색으로 정한다 | POL-012, POL-022 | RUNTIME | AT-XP-03: capability snapshot이 OS와 architecture를 싣는다. 확인하지 않은 조합은 UNVERIFIED다. provider × OS의 표가 증거와 함께 있다 | P2 | P2-008 |
| XP-04 | 이기종 OS의 설정: 경로·줄 끝·실행 권한·환경변수·대소문자의 차이, 공통 설정과 OS별 설정의 구분, 인증정보는 동기화하지 않음 | POL-008, POL-007 | SYNC | AT-XP-04: OS 조건이 있는 항목이 맞는 OS의 Worker에만 적용된다. 줄 끝만 다른 같은 내용이 충돌이 되지 않는다(정한 정책대로). 대소문자만 다른 이름은 거절된다. credential 파일은 어느 OS의 이름으로도 거절된다 | P2 | P2-015, P2-007, P2-009 |
| XP-05 | OS가 다른 Worker로의 인계: 공식 지원 범위의 세션 인계, 그 밖에는 task context·Git 상태·산출물·checkpoint로 재개 | POL-018, POL-007 | CONTINUITY | AT-XP-05: OS가 다른 Worker에서 checkpoint로 다시 시작해 patch가 적용되고 같은 부작용이 두 번 일어나지 않는다(AT-018) | P3 | P3-003, P3-005 |
| XP-06 | CI: GitHub-hosted Standard runner의 Ubuntu·macOS·Windows에서 build와 test. cross compilation과 실제 실행을 대상마다 가른다. self-hosted runner 없음 | POL-028, POL-021 | DEPLOY, ADR-040 | AT-XP-06: 세 OS의 job이 최신 commit에서 지난다. 대상마다 cross compilation인지 실제 실행인지가 적혀 있다. workflow에 self-hosted runner가 없다(지금의 검사) | P2 | P2-010 |
| PV-01 | 플랫폼의 검증 상태 여섯과 상태마다의 증거. 표는 한 곳 | POL-028, POL-030 | ADR-040, 플랫폼 표 | AT-PV-01: 표의 칸마다 여섯 가운데 하나와 ADR-040 결정 7이 정한 종류의 증거가 있다 | P2부터 모든 Phase | 플랫폼에 닿는 모든 task, Phase의 gate 보고서 |
| PV-02 | 구현과 실장비 인증의 분리. 장비가 없어서 기다리는 검증은 backlog이고 Phase gate를 막지 않는다. 구현 결함·보안 문제·데이터 유실 위험·필수 CI 실패·필수 수용 기준 미충족은 그대로 막는다 | POL-028, POL-029 | ADR-040 | AT-PV-02: 플랫폼에 닿는 task의 수용 기준이 "가진 환경으로 하는 검증"과 "장비 대기"로 나뉘어 있고, 장비 대기마다 backlog 항목이 있다. gate 보고서가 막는 조건을 장비 대기로 적지 않는다 | P2부터 모든 Phase | Phase의 gate 보고서 |
| PV-03 | 검증하지 못한 플랫폼을 지원한다고 표시하지 않는다. 장비 대기만 남으면 gate 보고서에 적고 기존 절차대로 간다 | POL-028, POL-029 | ADR-040 | AT-PV-03: gate 보고서에 장비 대기로 남은 검증이 항목마다 있다. 문서와 화면이 표의 상태보다 강한 말을 쓰지 않는다 | P2부터 모든 Phase | Phase의 gate 보고서 |

## 비기능 요구/성공 지표 (제안, P0 승인)
- 오프라인 Worker가 없어도 콘솔은 동작. 제어 API p95 500ms(외부 AI 시간 제외, 동시 사용자 5·Worker 3 기준); 이벤트 반영 p95 2초(연결 유지).
- 메타데이터 99.5% 월간 목표, 개인 RPO 1h/RTO 4h, 기업 5m/30m은 투자 및 검증 후 목표.
- 설정 변경 이벤트 30초 이내 온라인 Worker 수렴(충돌 제외). 동일 논리 revision 100%. 재는 구간(소유자 결정 2026-12-23, [ADR-034](adr/ADR-034.md)): 사용자가 원본 PC에서 동기화 대상 파일의 수정과 저장을 마친 때부터, 다른 온라인 PC의 Worker가 그 파일을 실제 대상 경로에 적용을 마친 때까지. 수동 게시 없이 자동으로, 정상적으로 연결된 온라인 Worker 기준. 서버에 게시된 때를 시작으로 삼지 않는다. 권장 목표는 정상적인 환경에서 5–10초다(필수는 30초). 이 보장의 범위 밖으로 소유자가 명시적으로 둔 경우는 둘이다(소유자 결정 2026-12-23, [지시 21](../context/audits/2026-12-23_OWNER_INSTRUCTION_21.md)): revision이 크기 상한(16 MiB) 가까이에 있고 그것을 상한 안에 두는 변경이 계속 바뀌어 일부 게시가 크기 상한에 걸려 거절되는 경우와, 여러 PC가 같은 scope에 번갈아 쉬지 않고 게시해 revision 경합이 되풀이되는 경우(ADR-034 한계 12·15: 조건은 거기 적힌 대로이고 그보다 넓지 않다). 둘은 풀린 것이 아니라 backlog의 기술 부채다(P1-003F, P1-003G).
- 동일 idempotency key당 외부 효과 1회 목표; 원격 idempotency 불가/결과 불명은 자동 재시도 금지.
- 정책 위반 0건, 교차 tenant 접근 0건, secrets 평문 보존 0건. 보안 실패 시 릴리스 금지.
- 라우팅 개선은 holdout 품질과 전체 완료 비용, 사용자 개입률로 평가. 구독 잔량 모르면 추정/unknown 표시.
- Mac mini M4 16GB: P1 Control Plane/DB/Web 합산 idle 메모리 4GB 이하를 초기 실험 목표로 하고 CLI 사용 메모리는 별도 측정. 모든 저장소 동시 구동 의무 없음.
## 비목표
기존 AI 서비스 UI 복제, LLM 자체 학습, 로그인/과금 중계, arbitrary unattended subscription use, 회귀 검증 없는 자동 배포, 실시간 세션 메모리 복제.
## 출시 승인
각 Phase gate에서 실제 테스트 로그, ADR, 변경된 문서, 다음 task, 알려진 위험을 제출. 실패 시 다음 Phase 진입 금지. 설정된 인증/자동화 범위 외 기능은 비활성.
