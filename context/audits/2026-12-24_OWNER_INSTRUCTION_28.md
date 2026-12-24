# 소유자 지시 28 (2026-12-24) — [AEOS Architecture Enhancement v1.2] [Multi-Machine AI Command Center & Runtime Enhancement]

아래는 소유자가 보낸 글의 원문이다. 고치거나 줄이지 않았다.

```text
[AEOS Architecture Enhancement v1.2]
[Multi-Machine AI Command Center & Runtime Enhancement]

소유자로서 기존 AEOS 프로젝트의 제품 요구사항을
구체화하기 위한 다음 아키텍처 및 기능 개선 방향을 승인한다.

이번 지시는 기존 프로젝트를 폐기하거나
전면 재설계하는 지시가 아니다.

기존 AEOS의 아키텍처, Q1~Q30, 승인된 ADR,
Phase별 개발 로드맵을 유지하면서
다음 오픈소스 프로젝트의 우수한 설계와
사용자 경험을 참고하여 제품을 고도화한다.

━━━━━━━━━━━━━━━━━━━━━━━━━━━━
0. 기존 개발 작업 최우선 유지
━━━━━━━━━━━━━━━━━━━━━━━━━━━━

현재 진행 중인 다음 작업을 중단하지 않는다.

- P1-003J 동기화 결함 수정
- PR #37 관련 잔여 작업
- PR #48 Backlog 관리 정책
- PR #50 및 현재 진행 중인 후속 PR
- P1 Gate 미충족 항목 해결
- 기존 사용자 승인 사항 반영
- P2 진입 준비

실제 최신 GitHub 상태를 확인하고
이미 완료한 작업은 반복하지 않는다.

이번 지시로 인해 P1의 필수 완료 범위를 확대하지 않는다.

아키텍처 비교 및 요구사항 정리는 기존 작업과
독립적으로 병행할 수 있다.

P2 기능 구현은 기존 P1 Gate 통과 및 승인 후 시작한다.

━━━━━━━━━━━━━━━━━━━━━━━━━━━━
1. 공식 Reference Project
━━━━━━━━━━━━━━━━━━━━━━━━━━━━

다음 네 개의 프로젝트를 AEOS의 주요 설계
Reference로 지정한다.

[Reference A — Overseer]

https://github.com/ErzenXz/overseer

주요 참고 대상

- 중앙 통합 관제
- Multi-Machine Management
- 장비별 AI Agent 관리
- 사용자 및 역할 기반 권한 관리
- Skills 관리
- MCP Server 관리
- Plugin 및 Hook 관리
- Agent Session 관리
- 실행 승인 및 사용자 개입
- Activity History
- Web Terminal

[Reference B — Trizano]

https://github.com/1molchuan/Trizano

주요 참고 대상

- Go 기반 분산 Control Plane
- Hub / Node 역할 분리
- 장비별 Native Agent 실행
- 중앙 이벤트 집계
- Multi-Machine 통신
- Local Credential 관리
- CLI 자동 탐색
- 장비별 Capability Detection
- 원격 Workspace 관리
- 연결 복구 및 상태 동기화

[Reference C — Paseo]

https://github.com/getpaseo/paseo
https://paseo.sh/docs/providers

주요 참고 대상

- AI Provider Adapter
- 공식 CLI 및 SDK 연동
- Provider별 Capability
- Session Lifecycle
- Plugin Architecture
- SDK 확장성
- Git Worktree
- Project Workspace
- Terminal 및 Agent 통합
- Diff 및 개발 Workflow
- Agent 실행 및 결과 수집

[Reference D — Agent Dashboard]

https://github.com/dustinblack/agent-dashboard

주요 참고 대상

- OpenTelemetry 기반 관측성
- Multi-Host Agent Monitoring
- 실시간 실행 상태
- Token 및 비용 추적
- 실시간 Terminal
- Session별 실행 이력
- Agent Health Monitoring
- 개발 작업 진행 상태
- 사용량 및 성능 Dashboard

각 프로젝트의 실제 공식 문서, README, 아키텍처,
지원 기능 및 License를 확인한다.

위 참고 대상은 조사할 기능 목록이다.
실제 해당 프로젝트에서 지원하지 않는 기능을
지원한다고 가정하지 않는다.

━━━━━━━━━━━━━━━━━━━━━━━━━━━━
2. Reference 활용 원칙
━━━━━━━━━━━━━━━━━━━━━━━━━━━━

외부 프로젝트는 설계와 기능을 참고하는 대상으로 사용한다.

- 기존 AEOS의 독립적인 제품 구조 유지
- 기존 Go-First 정책 유지
- 기존 Control Plane 및 Native Worker 유지
- 기존 PostgreSQL 및 Git 기반 구조 유지
- 기존 Next.js 기반 Web Console 유지
- 기존 mTLS, gRPC, WSS, SSE 유지
- 기존 인증 및 보안 정책 유지
- 기존 상용 AI Provider 정책 유지

외부 프로젝트 전체를 Fork하여 제품 기반으로
교체하지 않는다.

외부 프로젝트를 필수 Runtime Dependency로
임의 도입하지 않는다.

외부 프로젝트의 소스코드, UI 자산 및 구현을
무분별하게 복사하지 않는다.

특히 AGPL 및 Copyleft License가 적용되는
코드의 직접 도입은 별도 검토 및 승인을 받는다.

검증되지 않은 외부 설치 스크립트를 실행하지 않는다.

기존 AEOS의 구조와 Reference 설계가 충돌하면
기존 승인 정책을 우선하고 필요한 결정만 보고한다.

━━━━━━━━━━━━━━━━━━━━━━━━━━━━
3. Architecture Gap Analysis
━━━━━━━━━━━━━━━━━━━━━━━━━━━━

다음 기존 문서와 실제 구현을 조사한다.

- PROJECT_CONSTITUTION.md
- PRD.md
- ARCHITECTURE.md
- RUNTIME.md
- UI.md
- OBSERVABILITY.md
- SYNC.md
- CONTINUITY.md
- ORCHESTRATION.md
- SDLC.md
- POLICY_REGISTRY.yaml
- TRACEABILITY.csv
- TASK_CATALOG.md
- ROADMAP.md
- ACTIVE_TASKS.yaml
- BACKLOG.yaml
- 기존 ADR 전체 중 관련 항목

특히 다음 정책과 연결한다.

- POL-004 Hybrid Network
- POL-005 Authentication Profile
- POL-007 Hybrid Workspace
- POL-008 Configuration Sync
- POL-009 Agent Lifecycle
- POL-010 Adaptive Orchestration
- POL-012 Adaptive Harness
- POL-018 Task Continuity
- POL-019 Zero Trust
- POL-020 Resource Optimization
- POL-022 Extensible Ecosystem
- POL-023 AI Command Center
- POL-024 Observability
- POL-028 Go-First Architecture

기능마다 다음 상태로 분류한다.

- IMPLEMENTED_AND_VERIFIED
- PARTIALLY_IMPLEMENTED
- SPECIFIED_NOT_IMPLEMENTED
- MISSING
- REQUIRES_DECISION
- NOT_APPLICABLE

명세에 존재한다는 사실만으로 구현 완료로
판정하지 않는다.

실제 코드, 테스트, API 및 UI를 근거로 판단한다.

기존 Task와 Backlog를 먼저 대조하고
이미 존재하는 기능은 중복 개발하지 않는다.

━━━━━━━━━━━━━━━━━━━━━━━━━━━━
4. Multi-Machine AI Command Center
━━━━━━━━━━━━━━━━━━━━━━━━━━━━

AEOS의 핵심 사용자 경험은 하나의 Web Console에서
여러 장비와 각 장비의 AI 개발 환경을 통합 관리하는 것이다.

다음 기능을 제품 요구사항에 반영한다.

[Machine Management]

- 등록된 전체 장비 목록
- OS 및 Architecture
- Host 상태
- CPU, Memory, Disk
- 연결 상태 및 마지막 Heartbeat
- Worker Version
- Worker Capability
- 장비별 실행 중인 Agent 수
- 장비별 동시 실행 제한
- 그룹 및 Tag
- 사용자 및 Team 소속
- 장비 Drain 및 사용 중지
- 인증서 상태 및 폐기

[AI Provider Management]

- 장비별 설치된 AI CLI 자동 탐색
- 실제 CLI Version 확인
- 실행 가능 여부
- 인증 상태
- 지원 Model 및 Capability
- 지원 Reasoning Effort
- Interactive 지원 여부
- 공식 Automation 지원 여부
- Session Resume 지원 여부
- 사용량 및 비용 조회 가능 여부
- Provider별 상태 및 오류

AI Credential 자체는 중앙 서버로 수집하지 않는다.

장비별 인증 상태 및 Credential Reference만 관리한다.

[Agent Session Management]

- 현재 실행 중인 전체 Agent Session
- 장비별 Agent Session
- 사용자별 Agent Session
- 프로젝트별 Agent Session
- 실행 시간
- 마지막 활동 시간
- 현재 Task
- 현재 Git Branch 및 Worktree
- 실행 Model
- 승인 대기 여부
- 종료 상태 및 실패 사유

AEOS에서 직접 실행한 Agent뿐 아니라
사용자가 각 장비에서 직접 실행한 외부 AI Agent도
공식적으로 지원되는 범위에서 탐색할 수 있도록 한다.

Managed Session과 Discovered Session을 구분한다.

외부 Session은 기본적으로 조회 전용으로 처리한다.
사용자 동의, 권한 및 공식 Provider 지원이 확인된
경우에만 제어 기능을 제공한다.

임의의 프로세스 탈취, 인증정보 추출,
지원되지 않는 세션 조작은 금지한다.

━━━━━━━━━━━━━━━━━━━━━━━━━━━━
5. Multi-AI Runtime Adapter
━━━━━━━━━━━━━━━━━━━━━━━━━━━━

P2-001의 기존 Provider Adapter 계약을 기준으로
다음 Capability를 검토하고 필요한 부분을 보완한다.

- Discover
- Probe
- Validate
- Start
- Status
- Stream Events
- List Sessions
- Attach
- Send Input
- Cancel
- Resume
- Collect Result
- Read Usage
- Read Capabilities
- Health Check

모든 Adapter에 모든 기능 구현을 강제하지 않는다.

필수 Interface와 선택적 Capability를 분리한다.

기존 Probe, Validate, Start, Cancel, Status 계약을
불필요하게 변경하지 않는다.

기능 지원 상태는 다음을 명확하게 구분한다.

- SUPPORTED
- UNSUPPORTED
- UNVERIFIED
- DISABLED_BY_POLICY
- APPROVAL_REQUIRED

공식적으로 확인되지 않은 기능은 비활성화한다.

초기 Provider

- Claude Code
- Codex CLI
- Antigravity CLI

향후 다른 승인된 상용 AI Provider를
Core 변경 없이 추가할 수 있도록 설계한다.

기존 ADR-005 및 ADR-020을 준수한다.

━━━━━━━━━━━━━━━━━━━━━━━━━━━━
6. Skills / MCP / Plugin 통합 관리
━━━━━━━━━━━━━━━━━━━━━━━━━━━━

기존 설정 동기화 기반을 활용하여
다음 관리 기능을 구체화한다.

- Skill Registry
- Prompt Registry
- Rule Registry
- MCP Server Registry
- Plugin Registry
- Hook Registry
- Subagent Template Registry

다음 관리 범위를 지원하도록 설계한다.

- Personal
- Team
- Project
- Organization
- Machine
- Provider

다음 기능을 단계적으로 지원한다.

- 설치 현황 조회
- Version 관리
- 활성화 및 비활성화
- 변경 Diff
- 배포 대상 선택
- 권한 검증
- 충돌 감지
- Dry Run
- Rollback
- 승인된 설정 동기화
- Provider별 설정 변환
- 호환되지 않는 설정 표시

기존 P1 설정 동기화 및 Revision 구조를 재사용한다.

BL-076, BL-077 등 기존 관련 Backlog와 연결하고
중복 Task를 생성하지 않는다.

실행 가능한 Skill, MCP, Plugin, Hook은
명시된 출처, 버전, 권한 및 승인 정책을 적용한다.

━━━━━━━━━━━━━━━━━━━━━━━━━━━━
7. OpenTelemetry Observability
━━━━━━━━━━━━━━━━━━━━━━━━━━━━

기존 POL-024 및 OBSERVABILITY.md를 확장하여
P2 Runtime 실행 시점부터 관측 가능한 구조를 확보한다.

다음 식별자의 상관관계를 유지한다.

- Tenant ID
- Project ID
- Worker ID
- Provider ID
- Agent ID
- Session ID
- Task ID
- Attempt ID
- Trace ID
- Span ID
- Decision ID

필요한 경우에만 해당 식별자를 부여한다.

다음 항목을 지원 범위에서 수집한다.

- 실행 시간
- 첫 응답 시간
- 마지막 활동 시간
- Model
- Input Token
- Output Token
- Cache Token
- Tool 실행 횟수
- Task 성공 및 실패
- Retry 횟수
- 승인 대기 시간
- CPU 및 Memory 사용량
- Agent 중단 및 복구 이력
- Provider 오류
- 비용 및 사용량

사용량과 비용은 다음을 구분한다.

- ACTUAL
- ESTIMATED
- UNKNOWN
- UNSUPPORTED

Token 기반 예상 금액을 실제 구독 결제 금액으로
표시하지 않는다.

Session ID와 Task ID처럼 값이 지속적으로 증가하는
식별자는 Metrics Label로 무분별하게 사용하지 않는다.

원본 Credential, Secret, API Key, OAuth Token,
민감한 Prompt 및 Terminal 원문은 기본 수집하지 않는다.

기존 감사 기록과 운영 Telemetry를 구분한다.

수집 시스템이 중단되더라도 기존 정책상 허용된
핵심 실행이 불필요하게 중단되지 않도록 한다.

━━━━━━━━━━━━━━━━━━━━━━━━━━━━
8. Agent Lifecycle & Health Management
━━━━━━━━━━━━━━━━━━━━━━━━━━━━

기존 Agent Lifecycle 정책을 기반으로 다음 상태를
일관되게 표현하도록 한다.

- CREATED
- QUEUED
- STARTING
- RUNNING
- WAITING_FOR_MODEL
- WAITING_FOR_APPROVAL
- WAITING_FOR_INPUT
- WAITING_FOR_TOOL
- RATE_LIMITED
- AUTH_REQUIRED
- SUSPECTED_STALL
- DISCONNECTED
- RECOVERING
- COMPLETED
- FAILED
- CANCELLED
- UNKNOWN

기존 상태 모델과 중복되는 경우 매핑하여 재사용한다.

프로세스 생존 여부와 실제 작업 진행 여부를 구분한다.

다음 장애를 탐지할 수 있는 실행 근거를 확보한다.

- 장시간 Shell 대기
- Subagent 응답 정체
- SSH 연결 종료
- AI 사용량 제한
- 사용자 승인 대기
- 인증 만료
- 임시 Lock 잔존
- 종료된 작업의 결과 미수집
- 반복적인 오류 및 재시도
- Worker 연결 단절

P2에서는 상태 수집 및 실행 제어 기반을 구축한다.

P3에서는 Heartbeat, Lease, Fencing,
Checkpoint 및 Reconciliation을 기반으로
안전한 복구와 재할당을 구현한다.

단순 Timeout 또는 CPU 사용률만으로
Agent를 강제 종료하지 않는다.

외부 부작용의 결과가 불명확한 작업을
무조건 재실행하지 않는다.

━━━━━━━━━━━━━━━━━━━━━━━━━━━━
9. Web Console 사용자 경험
━━━━━━━━━━━━━━━━━━━━━━━━━━━━

기존 UI.md 및 Next.js Web Console을 기반으로
다음 화면을 설계하고 단계적으로 구현한다.

- Overview
- Machines / Workers
- AI Providers
- Agents
- Active Sessions
- Projects
- Tasks
- Runs
- Terminal
- Git / Worktrees
- Skills
- MCP Servers
- Plugins
- Configuration Sync
- Approvals
- Resources & Usage
- Observability
- Audit
- Administration

기존 화면과 Route를 우선 재사용한다.

사용자는 하나의 화면에서 다음을 파악할 수 있어야 한다.

- 어느 장비에서
- 어떤 AI와 Model이
- 어떤 Project 및 Task를
- 얼마나 오래 실행 중이며
- 정상 진행 중인지
- 승인을 기다리는지
- 오류 또는 정체 상태인지
- 어떤 결과를 생성했는지

장비 → Agent → Session → Task → Trace로
상세 내용을 탐색할 수 있도록 한다.

브라우저에서 Worker에 직접 명령 권한을 부여하지 않는다.

모든 제어 요청은 Control Plane의 인증,
권한, 정책 및 감사 절차를 통과한다.

한국어 기본 및 향후 다국어 지원을 유지한다.

Desktop, Tablet 및 Mobile Browser의
반응형 관제 환경을 고려한다.

Reference 프로젝트의 화면을 그대로 복제하지 않고
AEOS 고유의 일관된 Enterprise UI를 설계한다.

━━━━━━━━━━━━━━━━━━━━━━━━━━━━
10. 실제 두 장비 검증 시나리오
━━━━━━━━━━━━━━━━━━━━━━━━━━━━

현재 개발 환경을 활용한다.

Machine A
- MacBook Pro
- Claude Code
- Codex CLI
- Antigravity CLI

Machine B
- Mac mini
- Claude Code
- Codex CLI
- Antigravity CLI

기존 SSH 환경은 개발 및 테스트를 위한
장비 접근 수단으로 활용한다.

실제 AEOS 제품 통신은 기존 Native Worker와
Control Plane의 공식 통신 계약을 사용한다.

P2 진행 시 다음 시나리오를 검증한다.

1. 두 장비 등록 및 상태 확인
2. 장비별 설치된 세 Provider 탐색
3. 각 Provider의 Version 및 Capability 확인
4. 인증 상태 및 실행 가능 여부 확인
5. 승인된 Provider에서 실제 테스트 Task 실행
6. 장비별 Session 상태 표시
7. 실행 이벤트 실시간 수집
8. 사용자 승인 및 입력 대기 상태 표시
9. 지원되는 작업 중단 및 재개
10. Worker 단절 및 재접속 상태 확인
11. 실제 사용량 및 미지원 정보 구분
12. 사용자별 권한 및 Tenant 격리 검증

실제 AI 실행은 승인된 인증 방식과
공식 지원 범위 안에서만 수행한다.

Public 저장소에 실제 내부 IP, 계정,
인증정보 및 개인 장비의 민감한 정보를 기록하지 않는다.

━━━━━━━━━━━━━━━━━━━━━━━━━━━━
11. 기존 Phase별 개발 계획 반영
━━━━━━━━━━━━━━━━━━━━━━━━━━━━

[P1]

기존 개발 및 Gate 마무리를 유지한다.
이번 요구사항을 이유로 P1을 확장하지 않는다.

[P2]

- Provider Adapter Contract
- Runtime Capability Detection
- Multi-Machine Provider Inventory
- Authentication Profile
- Agent Session Lifecycle
- Execution 및 Cancel
- Streaming Event
- Terminal Consent
- 최소 OpenTelemetry 연동
- 기본 Provider 및 Session 관제 화면
- Plugin 및 MCP 확장 기반

[P3]

- Adaptive Orchestration
- Worker Routing
- Agent 자동 분배
- Watchdog 및 Recovery
- Resource 및 Budget Management
- 다중 Agent 통합 관제
- Worktree 기반 병렬 개발
- 자동 승인 정책 및 제어 화면

[P4]

- Collective Memory
- Knowledge Management
- Agent 경험 및 실행 이력 연계
- 자체 개발 환경 전환

[P5]

- Autonomous SDLC
- Git 및 PR 관리 자동화
- 개발 Workflow 및 Plugin 확장
- 자체 Backlog 처리 자동화

[P6]

- Self-Evolving Agent
- 최적화 및 학습 경험 활용
- 비용 및 품질 기반 개선

[P7]

- Enterprise Management
- Multi-Tenant Organization
- 중앙 권한 및 정책 관리 고도화
- 대규모 분산 장비 운영

기존 Phase 순서와 Gate 정책은 유지한다.

━━━━━━━━━━━━━━━━━━━━━━━━━━━━
12. 문서 및 개발 Task 반영
━━━━━━━━━━━━━━━━━━━━━━━━━━━━

이번 방향을 프로젝트의 지속적인 설계 기준으로
반영하는 것을 승인한다.

필요한 범위에서 다음 문서를 갱신한다.

- Architecture 및 관련 ADR
- PRD
- RUNTIME.md
- UI.md
- OBSERVABILITY.md
- 관련 상세 명세
- ROADMAP.md
- TASK_CATALOG.md
- TRACEABILITY.csv
- ACTIVE_TASKS.yaml
- BACKLOG.yaml
- P2 및 후속 Phase Prompt

공통 기준을 한 곳에서 관리하고
중복 문서는 최소화한다.

기존 181개 Backlog 감사 결과 및 최신 Registry에서
관련 항목을 찾아 연결한다.

기존에 설계된 기능에 대해 새로운 중복 Task를
생성하지 않는다.

Reference 비교 문서만 작성하고 종료하지 않는다.

실제 차이가 존재하는 기능은 구현 가능한 Task로
세분화하고 다음 정보를 연결한다.

- Requirement ID
- Policy ID
- Acceptance Test
- Target Phase
- Dependencies
- Priority
- Implementation Scope
- Verification Method
- Approval Requirements

기존 승인 정책과 충돌하지 않는 범위의
설계 구체화, 문서 변경, Task 편입,
Commit, Push, PR 및 검증 후 Merge를 승인한다.

기존 Q1~Q30의 변경, 신규 외부 의존성 도입,
새로운 과금, 보안 경계 변경 또는
Breaking Change는 별도 승인 대상으로 유지한다.

━━━━━━━━━━━━━━━━━━━━━━━━━━━━
13. 개발 생산성 및 실행 원칙
━━━━━━━━━━━━━━━━━━━━━━━━━━━━

이번 지시는 Reference 분석 자체가 목적이 아니다.

기존 제품이 개발되어야 할 방향을 구체화하고
P2 이후 재설계 비용을 최소화하는 것이 목적이다.

다음 원칙을 유지한다.

- 기존 구현 전면 재작성 금지
- 불필요한 신규 프레임워크 도입 금지
- 외부 프로젝트 전체 이식 금지
- 불필요한 문서 및 관리 Task 증가 방지
- 기존 Development First 유지
- 기존 Multi-Provider 병렬 개발 유지
- 기존 ADR-035 리뷰 효율화 유지
- 기존 Backlog 자동 편입 정책 유지
- 기존 자동 Merge 및 Conflict 해결 유지
- 기존 보안 및 품질 기준 유지

최초 비교 결과는 다음 형식으로 간략히 보고한다.

| Reference | 기능 | 기존 AEOS 구현 상태 |
| GAP | 반영 Phase | 관련 Task | 추가 승인 필요 여부 |

추가로 다음 내용을 보고한다.

- 기존 아키텍처 재사용 가능 범위
- 신규 개발이 필요한 핵심 기능
- P2 시작 전 확정해야 하는 계약
- 기존 Backlog와 중복되는 항목
- P1 완료 일정에 미치는 영향
- 기존 로드맵 변경 여부

현재 진행 중인 P1 마무리 작업을 유지하면서
독립적인 Reference 분석을 병행한다.

P1 Gate 통과 이후에는 이번 결정이 반영된
P2-001부터 실제 구현을 진행한다.

분석과 계획 보고만으로 작업을 종료하지 않는다.
```
