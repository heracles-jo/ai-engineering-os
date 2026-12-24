# 소유자 지시 35 (2026-12-24) — Reference E: Claude Code Agent Monitor의 추가 (AEOS Architecture Enhancement v1.4)

아래는 소유자가 보낸 글의 원문이다. 고치거나 줄이지 않았다. 제목은 기록하면서 붙인 것이다: 원문의 첫 두 줄은 대괄호 안의 영문 이름이다.

```text
[AEOS Architecture Enhancement v1.4]
[Reference E — Claude Code Agent Monitor Integration]

프로젝트 소유자로서 기존 AEOS의 공식 Reference 목록에
다음 프로젝트를 다섯 번째 Reference로 추가하는 것을 승인한다.

이번 지시는 기존 Architecture Enhancement v1.2, v1.3,
Reference-Driven Implementation Policy 및 ADR-039를
보완하는 추가 지시다.

━━━━━━━━━━━━━━━━━━━━━━━━━━━━
0. 기존 개발 작업의 연속성 유지 — 최우선
━━━━━━━━━━━━━━━━━━━━━━━━━━━━

현재 진행 중인 모든 개발 작업을 그대로 유지한다.

- 실행 중인 Main Agent 및 Sub-Agent 유지
- 진행 중인 구현, 테스트, 리뷰, PR, Merge 유지
- 기존 작업 우선순위 및 의존성 유지
- 기존 자동 개발 및 병렬 개발 정책 유지
- 기존 자동 Merge 및 Conflict 해결 정책 유지
- 기존 Phase Gate 자동 전환 정책 유지
- 기존 Backlog 자동 처리 정책 유지
- 기존 Watchdog 및 장애 복구 정책 유지

이번 지시를 처리하기 위해 기존 작업을 중단하거나
취소하거나 초기화하지 않는다.

현재 Phase의 필수 완료 조건을 확대하지 않는다.

독립적으로 병행할 수 있는 경우 별도 Agent 및
Worktree에서 처리하고, 가용 자원이 부족하면
현재 개발 작업을 우선하고 적절한 시점에 처리한다.

Reference 분석 때문에 기존 제품 개발이 지연되지
않도록 한다.

━━━━━━━━━━━━━━━━━━━━━━━━━━━━
1. 공식 Reference E 추가
━━━━━━━━━━━━━━━━━━━━━━━━━━━━

[Reference E — Claude Code Agent Monitor (CCAM)]

Repository
https://github.com/hoangsonww/Claude-Code-Agent-Monitor

기존 공식 Reference 목록을 다음과 같이 유지 및 확장한다.

Reference A — Overseer
https://github.com/ErzenXz/overseer

Reference B — Trizano
https://github.com/1molchuan/Trizano

Reference C — Paseo
https://github.com/getpaseo/paseo

Reference D — Agent Dashboard
https://github.com/dustinblack/agent-dashboard

Reference E — Claude Code Agent Monitor
https://github.com/hoangsonww/Claude-Code-Agent-Monitor

Reference E에도 기존 A~D와 동일한 Reference 기반
분석 및 구현 정책을 적용한다.

기존 Reference를 삭제하거나 대체하지 않는다.

━━━━━━━━━━━━━━━━━━━━━━━━━━━━
2. Reference E의 주요 분석 대상
━━━━━━━━━━━━━━━━━━━━━━━━━━━━

다음 영역을 중점적으로 분석한다.

[Agent Monitoring]

- Main Agent 및 Sub-Agent 상태 관리
- Parent-Child Agent 관계
- Agent Tree 및 Agent Hierarchy
- Agent별 마지막 활동 시각
- Agent별 작업 진행 상태
- Agent별 실행 시간 및 대기 시간
- 실제 병렬 실행 여부
- Background Agent 상태 추적
- Agent별 실행 Model 및 Provider 식별

[Session Lifecycle]

- Session 생성, 실행, 대기, 종료
- Session 상태 전이
- 사용자 입력 대기
- 실행 권한 승인 대기
- Model 응답 대기
- Tool 실행 대기
- 정상적인 유휴 상태
- 비정상 종료
- 사용량 제한
- 연결 단절 및 재연결
- Session Resume 및 상태 복원
- Session 간 상태 정합성

[Hook 및 Event 처리]

- SessionStart
- SessionEnd
- PreToolUse
- PostToolUse
- PostToolUseFailure
- SubagentStart
- SubagentStop
- Stop
- StopFailure
- Notification
- UserPromptSubmit
- PermissionRequest
- 기타 공식 지원 이벤트

각 Provider의 공식 지원 여부를 별도로 검증한다.

[Watchdog 및 장애 감지]

- Session 전체의 활동 정체
- 개별 Sub-Agent의 활동 정체
- 특정 Tool 실행의 장시간 대기
- Process Liveness와 실제 작업 진행의 구분
- Main Agent와 Sub-Agent 상태의 독립적인 관리
- Main Agent 승인 대기 중 Sub-Agent 활동 처리
- 종료 이벤트 유실
- 비정상 종료된 Agent의 상태 정리
- 재시도 및 반복 오류 감지
- 장시간 실행 작업의 오탐 방지
- 장애 감지와 자동 복구의 역할 분리

[Usage Limit 및 자동 재개 관측]

- Provider별 사용량 제한 감지
- 사용량 초기화 시점
- 사용량 제한에 의한 대기
- 자동 재개 성공
- 자동 재개 실패 및 중단
- 사용자 개입이 필요한 상태
- 사용량 제한과 실제 장애의 구분

Claude Code에서 공식 지원하는 경우 다음 이벤트도
분석 대상으로 포함한다.

- quota_auto_resume_fired
- quota_auto_resume_stale
- quota_auto_resume_disabled

공식적으로 제공되지 않는 사용량 정보는 추측하여
확정값으로 표시하지 않는다.

[Observability 및 Analytics]

- 실시간 Event Streaming
- Event 중복 제거 및 순서 보장
- Event 유실 및 재연결 처리
- Token Usage Accounting
- Token 및 비용 중복 집계 방지
- Model별 사용량 및 비용 분석
- 실제 비용과 추정 비용 구분
- Tool 호출 빈도 및 실행 시간
- Agent별 작업 효율
- 오류 전파 분석
- Agent 간 작업 위임 분석
- Context Compaction 영향 분석
- Workflow 병목 분석

[Command Center 및 UI/UX]

- 실시간 Dashboard
- Agent Tree
- Active Sessions
- Agent별 Kanban Board
- Activity Feed
- Agent Execution Timeline
- Concurrency Timeline
- Workflow DAG
- Agent Collaboration Network
- Tool Execution Flow
- Error Propagation Map
- Model Delegation Flow
- Sub-Agent Effectiveness
- Session Detail 및 Drill-down
- 실시간 상태 알림
- 장비별, 사용자별, 프로젝트별 필터
- Desktop, Tablet, Mobile 반응형 화면

위 목록은 분석 대상이다.

Reference E가 실제로 지원하는 기능과 지원하지 않는
기능을 구분하고, 목록 전체를 무조건 신규 필수
요구사항으로 추가하지 않는다.

━━━━━━━━━━━━━━━━━━━━━━━━━━━━
3. 실제 Source Code 분석 의무
━━━━━━━━━━━━━━━━━━━━━━━━━━━━

기존 ADR-039의 Reference 기반 구현 정책을 동일하게
적용한다.

README, 기능 소개, Screenshot 검토만으로 해당 기능의
기술적 분석을 완료 처리하지 않는다.

실제 원본 Source Code와 관련 Test Code를 확인한다.

우선적으로 다음 파일과 관련 Module을 참고한다.

- server/routes/hooks.js
- server/routes/workflows.js
- server/lib/session-liveness.js
- server/lib/alerts.js
- server/lib/task-progress.js
- server/lib/token-usage.js
- server/lib/workflow-ingest.js
- client/src/pages/KanbanBoard.tsx
- client/src/pages/SessionDetail.tsx
- client/src/pages/Workflows.tsx
- client/src/components/workflows/
- server/__tests__/awaiting-subagent-guard.test.js
- server/__tests__/usage-dedup.test.js
- 기타 관련 구현 및 회귀 테스트

파일 경로가 변경된 경우 실제 최신 저장소 구조를
기준으로 대응하는 구현을 확인한다.

다음 관점에서 기술적으로 분석한다.

1. 내부 아키텍처 및 Module 구성
2. 자료구조 및 상태 관리
3. 동시성 및 병렬 처리
4. 성능 및 자원 사용
5. 장애 감지 및 복구
6. 플랫폼 호환성
7. 확장성 및 유지보수성
8. 데이터 정합성
9. Event 처리 및 중복 방지
10. 테스트 전략 및 회귀 방지

분석 결과에는 다음 근거를 기록한다.

- Repository URL
- 분석한 Commit SHA
- 실제 확인한 주요 파일 경로
- 핵심 Module, Interface, Function
- 내부 동작 방식
- 기술적 장점 및 한계
- AEOS 기존 구현과의 차이
- 채택, 개선하여 채택, 미채택 여부
- 기술적 판단 근거
- 관련 ADR, Requirement ID, Task ID

실제로 확인하지 않은 구현이나 동작을 확인한 것으로
기록하지 않는다.

━━━━━━━━━━━━━━━━━━━━━━━━━━━━
4. 기존 AEOS 아키텍처와의 통합 원칙
━━━━━━━━━━━━━━━━━━━━━━━━━━━━

Reference E의 기술적 장점을 참고하되 기존 AEOS의
독립적인 아키텍처를 유지한다.

- Go-First Architecture
- 기존 Control Plane 및 Worker 구조
- 기존 PostgreSQL 기반 저장 구조
- 기존 Next.js 및 TypeScript 기반 Web Console
- 기존 OS Adapter 및 AI Provider Adapter
- 기존 OpenTelemetry 기반 관측성
- 기존 인증, 권한, 감사 및 Tenant 격리
- 기존 설정 동기화 및 Revision 관리

Reference E의 구현 언어나 Database, Framework를
그대로 도입하지 않는다.

Reference E의 동작 원리, 자료구조, 처리 방식 및
장점과 한계를 분석하여 AEOS에 적합한 방식으로
독립적으로 설계하고 구현한다.

특히 다음 원칙을 유지한다.

- Provider의 공식 CLI, SDK, Hook, API 우선
- CLI 내부 비공개 데이터 및 세션 파일 직접 분석 금지
- 사용자 인증정보 및 Credential 수집 금지
- 전체 대화 및 민감한 Prompt의 기본 수집 금지
- Terminal 출력 문자열만으로 실행 상태 확정 금지
- Provider별 지원 여부를 Capability로 구분
- 공식 지원되지 않는 제어 방식 사용 금지
- 단순 경과 시간이나 CPU 사용량만으로 강제 종료 금지
- 기존 라이선스 및 오픈소스 사용 정책 준수
- 외부 프로젝트의 Source Code 및 UI Asset 무단 복사 금지
- 검증되지 않은 외부 설치 Script 실행 금지

━━━━━━━━━━━━━━━━━━━━━━━━━━━━
5. 기존 Phase별 개발 Task 연계
━━━━━━━━━━━━━━━━━━━━━━━━━━━━

현재 실제 Task Catalog와 최신 저장소를 확인하고
다음 Task에 Reference E의 관련 분석을 연결한다.

[P2 — Multi-AI Runtime]

- P2-001: Event 및 Runtime 상태 계약
- P2-002: Claude Code 공식 Hook 및 실행 상태
- P2-003: Codex Event 및 실행 상태
- P2-004: Antigravity CLI 지원 범위 비교
- P2-012: Session 및 Agent Lifecycle
- P2-013: Observability, Token, Usage, Event
- P2-014: Dashboard 및 실시간 관제 UI
- P2-015: Skills, MCP, Plugin 및 설정 관리

[P3 — Adaptive Orchestration]

- P3-003: Task Continuity 및 Checkpoint
- P3-005: Watchdog 및 장애 복구
- P3-006: Multi-Agent Collaboration
- P3-008: 통합 관제 및 Workflow 시각화

[P4 이후]

- 실제 Multi-AI 협업 운영
- Agent별 개발 생산성 분석
- Agent별 병목 및 실패 분석
- Model 및 Provider별 효율 분석
- Agent 협업 및 위임 최적화
- Context Compaction 영향 분석
- 자체 개발 및 개선을 위한 운영 데이터 활용

위 Task ID는 현재 알려진 기준이다.
실제 최신 Task Catalog를 확인하여 정확하게 연결한다.

기존 Task에 포함할 수 있는 사항은 해당 Task를 확장하고
불필요한 중복 Task를 생성하지 않는다.

기존 요구사항을 넘어서는 신규 기능은 기존 Backlog 및
승인 정책에 따라 분류한다.

━━━━━━━━━━━━━━━━━━━━━━━━━━━━
6. 실제 구현 단계에서의 Reference 활용
━━━━━━━━━━━━━━━━━━━━━━━━━━━━

Reference E는 이번 분석 이후에도 P2부터 P7까지
기존 A~D와 동일한 공식 Reference로 유지한다.

관련 개발 Task 착수 시 다음 순서를 적용한다.

1. 해당 기능에 관련된 Reference A~E 식별
2. 기존 기술 분석 결과와 분석 Commit 확인
3. 실제 관련 Source Code 및 Test Code 확인
4. 기존 AEOS 설계 및 구현과 비교
5. 기술적으로 적합한 방식 선정
6. AEOS에 맞는 독립적인 설계 및 구현
7. 단위, 통합, 회귀 및 장애 상황 테스트
8. 채택 여부와 기술적 판단 근거 기록

동일 Commit과 동일 기능에 대해 이미 충분히 분석한
기록이 있다면 기존 분석을 재사용한다.

변경된 부분과 근거가 부족한 부분만 추가 분석한다.

모든 Task마다 다섯 프로젝트 전체를 반복적으로
분석하지 않는다.

Reference를 검토했다는 사실만으로 작업을 완료하지
않으며 실제 AEOS 구현 및 테스트 결과로 판단한다.

━━━━━━━━━━━━━━━━━━━━━━━━━━━━
7. 프로젝트 영구 반영
━━━━━━━━━━━━━━━━━━━━━━━━━━━━

기존 PR #52 및 이후 변경사항의 실제 main 반영 여부를
확인한 후 기존 정책과 문서를 재사용한다.

필요한 범위에서 다음 문서를 갱신한다.

- REFERENCE_ANALYSIS.md
- COMMAND_CENTER_GAP.md
- ADR-039 관련 Reference 목록
- 관련 Architecture 및 Specification
- TASK_CATALOG.md
- 관련 Phase Prompt
- 관련 Backlog
- 구현 및 검증 절차
- 필요한 Agent 공통 지침

기존 문서의 공통 정책이 Reference E를 이미 포괄한다면
정책을 중복 작성하지 않고 해당 정책을 참조한다.

세션 재시작, Context 압축, Agent 교체, Provider 변경,
MacBook과 Mac mini 간 작업 인계 이후에도 유지한다.

P4부터 AEOS 내부 Orchestrator가 개발을 주도할 때도
동일한 Reference 활용 정책을 계승한다.

이번 지시 범위의 Reference E 추가, 기술 분석,
기존 설계 구체화, 관련 문서 및 Task 반영,
Commit, Push, PR 생성과 기존 검증 조건 충족 후
Merge를 명시적으로 승인한다.

기존 Q1~Q30 변경, 새로운 외부 의존성 도입,
보안 경계 변경, 신규 과금 및 Breaking Change는
기존 별도 승인 정책을 유지한다.

━━━━━━━━━━━━━━━━━━━━━━━━━━━━
8. 개발 생산성 및 작업 지속
━━━━━━━━━━━━━━━━━━━━━━━━━━━━

이번 작업을 독립적인 대규모 분석 프로젝트로
확대하지 않는다.

현재 개발 속도와 기존 로드맵을 최우선으로 유지한다.

다음 내용을 간략히 보고한다.

- Reference E에서 추가로 발견한 유용한 기술
- 기존 A~D와의 차별점
- 기존 AEOS에 이미 구현된 부분
- 추가로 반영할 설계 및 개발 사항
- 관련 Task와 적용 Phase
- 채택하지 않는 기술 및 사유
- 기존 개발 일정에 미치는 영향

보고를 위해 기존 개발 작업을 중단하지 않는다.

보고 완료 후 사용자 답변을 기다리며 종료하지 않고
기존에 진행하던 실제 개발 작업을 계속 수행한다.

기존 자동 개발, 자동 Review, 자동 Merge,
자동 Phase 전환 및 장애 복구 정책을 그대로 유지한다.
```
