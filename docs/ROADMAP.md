# 단계별 개발 로드맵

전업에 가까운 개인 개발 1인 + AI 가정 초기 추정. 전체 32–49주 이상은 계획용 범위이며 실측 아님. P1 최초 실사용 5–7주; P3 12–17주. P0 후 실제 throughput으로 갱신.

Phase 전환 ([ADR-038](adr/ADR-038.md), 소유자 지시 31, 2026-12-24): P1→P2부터 P6→P7까지의 전환은 소유자가 미리, 조건부로 승인했다. 아래 각 Phase의 Gate를 포함해 ADR-038의 조건이 모두 채워지면 gate 결과를 보고하고 답을 기다리지 않고 다음 Phase의 첫 개발 task를 시작한다. 하나라도 채워지지 않았으면 가지 않고, 원인을 고쳐 다시 판정한다. 그 전에는 Phase마다 gate를 보고하고 사용자의 승인을 받았다(P0→P1이 그랬다). P7 뒤의 정식 release와 운영 배포는 지금도 사용자의 승인이다.

## P0 Architecture & Foundation (2–3주)
- 구현: 문서/정책/도메인 계약, 버전 및 라이선스 확인, Go/웹 초기 골격, CI, tenant/security schema
- Gate: 공식 docs recheck; ADR exact dependency matrix; Go fmt/vet/test + web build; policy trace validator; RLS integration; bootstrap threat model
- 다음: P1
- 제한: design; baseline; no live AI

## P1 Core & Synchronization (3–4주)
- 구현: worker enrollment/mTLS/heartbeat, Git manifest sync, revision/conflict/rollback, dashboards, base audit/backup
- Gate: 두 PC virtual/real worker smoke; conflicting revisions, secret exclusions, offline, revoke, backup restore; latency/memory 측정
- 다음: P2
- 제한: no unattended provider

## P2 Multi-AI Runtime (3–4주)
- 구현: provider registry, 공식 CLI/SDK adapters, profile/capability probes, terminal consent, plugin/MCP quarantine
- Gate: mock adapter full conformance; 실제 계정별 approved auth/session/cancel smoke; unsupported blocked; cost switch approval
- 더한 범위 (소유자 지시 2026-12-24, [ADR-039](adr/ADR-039.md)·[ADR-040](adr/ADR-040.md)): 장비별 provider inventory와 인증 profile, 세션의 lifecycle과 이름으로 지정한 Worker 위의 단일 run의 실행·취소·event, 최소 관측, provider와 세션의 화면, 종류를 아는 설정 registry, OS Adapter와 Windows native Worker, provider × OS의 검증, CI의 OS matrix. 위 Gate의 문장은 그대로다. 아래 "지시 28·29의 Phase별 목록과의 대조"
- 다음: P3
- 제한: only verified surfaces
- 개발 방식 (ADR-020): Claude Code 중심. provider마다 아홉 항목(인증, 세션, 실행, 중단, 결과 수집, 오류 처리, 사용량·비용 확인 범위, 자동화 지원, 인계 범위)을 실제로 검증한다

## P3 Adaptive Orchestration (4–6주)
- 구현: Temporal/NATS, DAG, model/effort/worker routing, budget ledger, git worktree, evaluation, checkpoint
- Gate: deterministic replay, idempotency/unknown external effect, budget concurrency, independent QA, worker failover; external CI ready
- 더한 범위 (소유자 지시 2026-12-24, [ADR-039](adr/ADR-039.md)·[ADR-040](adr/ADR-040.md)): OS와 OS × provider capability에 따른 routing, 이기종 OS에서의 장애 감지와 복구, watchdog, 여러 agent의 통합 관제와 승인·제어 화면. 위 Gate의 문장은 그대로다
- 다음: P4
- 제한: self-dev isolated PR only after gate
- 개발 방식 (ADR-020): Claude Code 중심. 끝날 때 이 Gate와 함께 [Development Transition Gate](DEVELOPMENT_TRANSITION.md)의 조건 열 개를 검증한다(P3-006, P3-007). 둘을 포함한 P3→P4 전환의 조건([ADR-038](adr/ADR-038.md) 결정 5)이 모두 채워지기 전에는 P4로 가지 않는다(2026-12-24 전의 문장은 "통과와 사용자 승인 전에는 P4로 가지 않는다"였다)

## P4 Memory & Knowledge (4–6주)
- 구현: source ingest/diff/learning, provenance, PG+lexical, authorized commercial embeddings/Qdrant, Neo4j projection/wiki
- Gate: citation accuracy, correction/delete, scope isolation, stale projection recovery, contradictory source tests
- 다음: P5
- 제한: no local LLM
- 개발 방식 (ADR-020): P4-000으로 이 저장소를 관리 대상 project로 등록한 뒤, 내부 Orchestrator와 서로 다른 provider 둘 이상(구현과 독립 검토)으로 개발한다. 개발 경험·실패 사례·검증된 절차를 쌓는다

## P5 Autonomous SDLC & Self-Development (4–6주)
- 구현: PR/MR and branch protection, artifact sync, CI deploy, platform self-project, independent security gate
- Gate: integration tests on test repo/CI, risk approvals, canary and rollback drill, signed build
- 다음: P6
- 제한: no self approval
- 개발 방식 (ADR-020): Multi-AI 자체 개발. 요구사항 기반 개발, test, PR/MR, CI/CD, canary와 rollback 검증을 자동화한다

## P6 Collective Evolution & Proactive (4–8주)
- 구현: candidate version eval, goal scheduler, cost optimization, anomaly detection, memory learning
- Gate: holdout baseline vs candidate, hard gate, rollback, idle no LLM, budget caps & stop switch
- 다음: P7
- 제한: proactive off by default
- 개발 방식 (ADR-020): Multi-AI 자체 개발. provider·agent별 평가, prompt·Skill·routing·비용 개선, 검증된 개선안의 version 관리와 승격

## P7 Enterprise Platform (8–12주+)
- 구현: SSO/org/physical isolation, Helm HA, tenant billing/DR, observability scale
- Gate: multi-tenant cross access tests, load/HA and RPO/RTO measured, edition/license review and upgrade compatibility
- 다음: release
- 제한: enterprise deployment requires operator acceptance
- 더한 범위 (소유자 지시 2026-12-24, [ADR-040](adr/ADR-040.md)): 장비가 없어 남은 플랫폼 검증의 실장비 인증과 대규모 호환성 검증(P7-005). 장비가 그 전에 생기면 그때 한다

## 지시 28·29의 Phase별 목록과의 대조 (2026-12-24, [ADR-039](adr/ADR-039.md)·[ADR-040](adr/ADR-040.md))
소유자 지시 28 §11과 지시 29 §5가 Phase마다 든 항목을 지금의 task에 대어 본 것이다. **Phase의 순서와 Gate의 문장은 바뀌지 않았다. Phase를 넘어가는 절차도 이 대조가 바꾸지 않는다**(그 기준은 AGENTS.md와 이 문서의 다른 절이다). P1의 범위는 늘지 않았다: 아래의 어느 것도 P1 gate의 조건이 아니고, P2의 구현은 P1 gate 뒤에 시작한다. task마다의 요구사항·수용 시험·의존·검증 방법·승인 조건은 [task catalog](TASK_CATALOG.md)에, 기능마다의 지금 상태는 [차이 분석](architecture/COMMAND_CENTER_GAP.md)에 있다.

| Phase | 지시의 항목 | task |
|---|---|---|
| P1 | 기존 개발과 Gate 마무리. 범위를 늘리지 않는다 | 바뀐 것이 없다 |
| P2 | Provider Adapter Contract, Runtime Capability Detection | P2-001(넓힘), P2-002–P2-004(넓힘) |
| P2 | Multi-Machine Provider Inventory, Authentication Profile | P2-011 |
| P2 | Agent Session Lifecycle, Execution 및 Cancel, Streaming Event | P2-012. run을 보내기 전의 두 통제(직전의 인증서 상태 재확인, key 보호가 약하거나 확인되지 않은 Worker에 높은 위험의 run을 보내지 않는 것)가 함께 온다(ADR-039 결정 3) |
| P2 | Terminal Consent, Plugin 및 MCP 확장 기반 | P2-005(넓힘), P2-015 |
| P2 | 최소 OpenTelemetry 연동 | P2-013. 장비 밖으로 내보내는 exporter·collector·dashboard는 별도 승인이다 |
| P2 | 기본 Provider 및 Session 관제 화면 | P2-014 |
| P2 | OS Abstraction Layer, Cross-Platform Worker | P2-001(경계의 분석과 열다섯 기능의 interface), P2-006, P2-016(Worker 업데이트와 rollback의 OS별 부분. 서명·배포는 별도 승인) |
| P2 | Windows Native 지원 구현 | P2-007. Windows의 key 보호 방식은 별도 승인이다 |
| P2 | Provider별 OS 호환성 검증 | P2-008 |
| P2 | Cross-Platform 통합 테스트, CI matrix(지시 29 §6) | P2-009, P2-010 |
| P3 | Adaptive Orchestration, Worker Routing, Agent 자동 분배, Resource 및 Budget Management, 이기종 OS 기반 작업 분배, OS Capability 기반 Routing | P3-001, P3-002(넓힘) |
| P3 | Watchdog 및 Recovery, 장애 감지 및 작업 복구 | P3-003(넓힘), P3-005(넓힘) |
| P3 | Worktree 기반 병렬 개발, Cross-Platform 병렬 실행 | P3-003, P3-006(넓힘) |
| P3 | 다중 Agent 통합 관제, 자동 승인 정책 및 제어 화면 | P3-008. 승인 정책 자체는 P3-004·P3-005와 POL-011 그대로다 |
| P4 | Collective Memory, Knowledge Management, Agent 경험 및 실행 이력 연계, 자체 개발 환경 전환 | P4-000–P4-005 그대로. 이기종 OS에서의 협업과 인계는 P4-000에 구절로 |
| P5 | Autonomous SDLC, Git 및 PR 관리 자동화, 개발 Workflow 및 Plugin 확장 | P5-001–P5-004 그대로 |
| P5 | 자체 Backlog 처리 자동화 | P5-005 |
| P6 | Self-Evolving Agent, 최적화 및 학습 경험 활용, 비용 및 품질 기반 개선 | P6-001–P6-004 그대로(P6-002·P6-004에 구절) |
| P7 | Enterprise Management, Multi-Tenant Organization, 중앙 권한 및 정책 관리 고도화, 대규모 분산 장비 운영 | P7-001(넓힘)–P7-004 |
| P7 | Enterprise 환경 인증 및 대규모 호환성 검증 | P7-005 |

- **P2의 기간.** P2의 범위가 늘었다(task 다섯에서 열여섯). 위의 "3–4주"는 그 전의 추정이고 이 문서에서 다시 추정하지 않았다: P2의 계획을 세울 때(P2 prompt의 작업 분해 2) 다시 잡는다.
- **플랫폼의 검증.** Phase의 gate 보고서는 [플랫폼 표](architecture/COMMAND_CENTER_GAP.md)의 상태를 갱신하고, 장비가 없어 남은 검증을 항목마다 적는다. 장비 대기는 가지지 않은 장비가 있어야 하는 검증만이다(무엇이 없는지는 플랫폼 표 아래의 표). 그것만 남았으면 Phase를 넘어가는 기존 절차를 그대로 따른다(지시 30의 9). 구현 결함, 보안 문제, 데이터 유실 위험, 필수 CI의 실패, 필수 수용 기준의 미충족은 지금처럼 gate를 막는다(ADR-040 결정 8).

## 개발 주체의 전환 (Evolutionary Bootstrap, [ADR-020](adr/ADR-020.md))
POL-029를 풀어 적은 것이다. Phase의 범위와 Gate는 위 그대로다.

| Phase | 누가 개발하는가 | 전환을 위해 하는 일 |
|---|---|---|
| P0–P1 | Claude Code 중심 | 기반 인프라, Worker, 개발 환경 동기화, 보안과 실행 기반 |
| P2 | Claude Code 중심 | Claude Code·Codex·세 번째 provider(ADR-005)의 실제 실행 기반과 아홉 항목 검증. adapter 구조 유지 |
| P3 | Claude Code 중심 | Multi-AI orchestration의 구현과 실제 검증. 끝에 [Development Transition Gate](DEVELOPMENT_TRANSITION.md) |
| P4 이후 | 내부 Orchestrator + 서로 다른 provider 둘 이상 | P4-000으로 자체 project 등록. [Multi-AI 개발 정책](MULTI_AI_DEVELOPMENT_POLICY.md), [자체 개발 runbook](SELF_DEVELOPMENT_RUNBOOK.md) |

- 전환은 P3 gate와 전환 gate의 조건 열 개를 포함해 [ADR-038](adr/ADR-038.md) 결정 5의 조건이 모두 채워져야 한다: 채워지면 전환 보고서를 낸 뒤 추가 승인 요청 없이 P4-000을 진행한다(소유자의 사전 조건부 승인, 2026-12-24. 그 전의 문장은 "전환은 P3 gate와 전환 gate의 조건 열 개, 사용자의 P4 승인이 모두 있어야 한다."였다). 조건은 실제 provider로 검증한다(mock만으로는 안 된다).
- 전환 뒤에도 자기 변경의 최종 승인 금지, high risk의 사람 승인, Phase gate는 그대로다.
- 기간 추정은 바꾸지 않았다. P3-006·P3-007·P4-000이 더하는 시간은 P2의 검증 결과가 나온 뒤에 적는다.

## backlog의 편입 ([ADR-036](adr/ADR-036.md))
Phase의 범위와 Gate는 위 그대로다. 앞 Phase가 끝내지 않고 남긴 일은 [`context/BACKLOG.yaml`](../context/BACKLOG.yaml)에 목표 Phase와 함께 적혀 있다.

- Phase에 들어가 계획을 세울 때 목표 Phase가 그 Phase인 backlog 항목 가운데 승인되었거나 결정이 필요 없는 것을 task 목록에 넣는다(사용자의 지시를 따로 기다리지 않는다). 소유자의 결정이 필요한 항목(`NEEDS_APPROVAL`: 새 제품 요구사항, 주요 아키텍처 변경, 기존 사용자 결정의 변경, 새 외부 기술과 의존성, 보안·인증 정책의 변경, database migration, breaking change, 추가 과금 또는 외부 서비스 계약, 운영 데이터의 변경과 운영 배포, 기존 품질 gate의 변경)은 답을 받기 전에는 넣지 않는다. merge 때의 명시 승인도 기존 규칙 그대로다.
- 핵심 제품 기능 80%, backlog와 기술 부채 20%가 운영 목표다(고정 비율이 아니다).
- Phase gate 보고서에 backlog의 수, High 이상의 미해결 항목, 목표 Phase를 넘긴 항목을 적는다. 필수 Gate의 미충족을 backlog로 옮겨 우회하지 않고, 보통의 low는 Phase를 막지 않는다.
- 지금은 사람이 읽는 registry와 절차뿐이다. backlog의 자동 선정과 실행은 P5(Autonomous SDLC)의 자동화 요구사항이다: 그 전에 따로 된 관리 시스템, dashboard, scheduler를 만들지 않는다.
