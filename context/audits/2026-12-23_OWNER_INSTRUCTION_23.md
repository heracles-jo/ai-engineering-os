# 소유자 지시 23 (2026-12-23): Backlog Lifecycle & Automatic Development v1.1 — 소급 감사, 일정 편입, 지속적인 자동 개발

저장소 소유자가 Claude Code 세션에 붙여 넣은 글 그대로다(구분선도 그대로 두었다). [지시 21](2026-12-23_OWNER_INSTRUCTION_21.md)(PR #45의 N26·N27을 P1-003E의 수용 기준에서 빼고 backlog로)과 [지시 22](2026-12-23_OWNER_INSTRUCTION_22.md)(backlog의 일정과 공통 관리) 뒤에 같은 날 왔고, 지시 22의 §2–§5를 넓혀 다시 적은 것이다(v1.1). 지시 21·22의 기록은 PR #45가 main에 넣는다: 그 PR이 merge되기 전에는 위 두 link가 main에 없다. 이 글이 [ADR-036](../../docs/adr/ADR-036.md)(backlog의 관리와 자동 개발 편입), AGENTS.md "운영 방식"의 "backlog" 항목, [`context/BACKLOG.yaml`](../BACKLOG.yaml), [최초 소급 감사 보고](2026-12-23_BACKLOG_AUDIT.md)의 원본이다. Task는 OPS-009다.

```text
[OWNER DIRECTIVE]
[AEOS Backlog Lifecycle & Automatic Development v1.1]

소유자로서 기존 Backlog를 포함한 전체 미처리 개선사항의
소급 조사, 개발 일정 편입 및 지속적인 자동 개발 정책을
다음과 같이 승인한다.

이번 정책은 일회성 작업이 아니며 현재 P1부터
P2~P7 및 향후 유지보수 단계까지 지속 적용한다.

━━━━━━━━━━━━━━━━━━━━━━━━━━━━
0. 기존 개발 우선순위 유지
━━━━━━━━━━━━━━━━━━━━━━━━━━━━

현재 진행 중인 PR #45 처리, P1 최종 검증 및
P2 진입 작업을 중단하지 않는다.

Backlog 조사와 관리 정책 반영은 가능한 경우
별도 Agent와 독립 Worktree에서 병행한다.

Backlog 전체 조사 완료를 기다리느라
현재 제품 기능 개발을 중단하지 않는다.

이미 완료한 작업은 반복하지 않는다.

━━━━━━━━━━━━━━━━━━━━━━━━━━━━
1. 기존 Backlog 전체 소급 감사
━━━━━━━━━━━━━━━━━━━━━━━━━━━━

프로젝트 최초 생성 시점인 P0부터 현재까지
누적된 모든 미처리 개선사항을 조사한다.

다음 자료를 포함한다.

- 전체 Git Commit History
- Open PR
- Merged PR
- Closed but unmerged PR
- PR 본문 및 Review Comments
- GitHub Issues
- 기존 작업 Branch 및 Worktree
- AGENTS.md
- CLAUDE.md
- GEMINI.md
- PROJECT_STATUS.md
- ACTIVE_TASKS.yaml
- HANDOFF.md
- TASK_CATALOG.md
- TRACEABILITY.csv
- ROADMAP.md
- 전체 ADR 및 결정 기록
- Phase별 Gate 보고서
- context/evidence/
- context/audits/
- docs/specifications/
- docs/runbooks/
- 기존 테스트 결과 및 리뷰 기록
- 코드 내부 TODO, FIXME, HACK, XXX

다음 명칭과 유사 표현으로 기록된 항목도 조사한다.

- Backlog
- Deferred
- Follow-up
- Future Enhancement
- Known Issue
- Known Limitation
- Technical Debt
- Pending
- Unresolved
- Out of Scope
- Not Implemented
- Recommendation
- Suggestion
- Low Severity Finding
- 제안(승인 전)
- 후속 Task
- 후속 개선
- 추후 구현
- 미해결 결함
- 보류 항목
- 알려진 한계
- 차기 단계 구현
- 향후 검토
- 다음 Phase 이관
- 수용 기준에서 제외된 항목
- 리뷰 과정에서 분리된 개선사항

검색된 문구만으로 기계적으로 개발 대상으로
확정하지 말고 실제 설계와 구현을 대조한다.

조사할 수 없는 과거 기록은 누락 사실과 사유를 남긴다.

━━━━━━━━━━━━━━━━━━━━━━━━━━━━
2. 기존 누락 가능성이 높은 Task 확인
━━━━━━━━━━━━━━━━━━━━━━━━━━━━

다음 항목은 반드시 현재 실제 상태를 확인한다.

- P1-004F
- P1-004G
- P1-004H
- P1-004I
- P1-004J
- P1-006A
- P1-006B
- P1-006C
- P1-006D
- P1-006E
- P1-003D 후속 개선사항
- P1-003E N26
- P1-003E N27
- P1-003E N46
- 기존 OPS Task의 미완료 후속사항
- 각 PR 리뷰에서 연기된 Low 항목
- 기존 ADR의 알려진 한계 및 후속 조치
- 기존 Phase에서 다음 Phase로 이관한 작업

위 목록은 최소 확인 대상이며 전체 조사 범위를
위 목록으로 제한하지 않는다.

━━━━━━━━━━━━━━━━━━━━━━━━━━━━
3. 중복 제거 및 실제 구현 상태 검증
━━━━━━━━━━━━━━━━━━━━━━━━━━━━

모든 후보 항목을 현재 main의 실제 구현,
최신 ADR, 테스트 및 기존 Task와 비교한다.

다음 상태로 분류한다.

- VERIFIED_DONE
  이미 실제 구현 및 검증까지 완료됨

- PARTIALLY_IMPLEMENTED
  일부만 구현되어 추가 개발이 필요함

- READY
  승인 범위 및 의존성이 충족되어 개발 가능함

- SCHEDULED
  향후 특정 Phase에 개발 예정임

- BLOCKED
  선행 작업 또는 외부 의존성이 필요함

- NEEDS_APPROVAL
  기존 정책상 별도의 사용자 결정이 필요함

- DUPLICATE
  기존 Task 또는 다른 Backlog와 중복됨

- SUPERSEDED
  후속 설계 또는 구현으로 대체됨

- ACCEPTED_LIMITATION
  명시적으로 수용된 설계 한계임

- REJECTED
  기존 사용자 결정으로 제외된 요구사항임

중복, 대체, 완료 항목은 근거를 연결한다.

이미 해결된 문제를 다시 개발하지 않는다.
기존 사용자가 거절한 기능을 임의로 복원하지 않는다.
개발 계획에서 제외된 로컬 LLM 등 기존 결정도 유지한다.

━━━━━━━━━━━━━━━━━━━━━━━━━━━━
4. Backlog 통합 관리
━━━━━━━━━━━━━━━━━━━━━━━━━━━━

기존 프로젝트의 Task 관리 체계를 우선 재사용한다.

기존 체계만으로 관리가 어렵다면 최소한의
공통 Backlog Registry를 구성한다.

예시
context/BACKLOG.yaml

각 항목에 다음 정보를 기록한다.

- ID
- Title
- Description
- Category
- Source Phase
- Source Task
- Source PR
- Source ADR
- Source Review Finding
- Original Severity
- Priority
- Risk
- Status
- Dependencies
- Target Phase
- Target Milestone
- Activation Condition
- Acceptance Criteria
- Approval Required
- Approval Status
- Assigned Agent
- Related Task ID
- Related Commit SHA
- Related PR
- Verification Evidence
- Created At
- Updated At
- Deferral Reason

기존 Task와 Backlog 간의 이중 관리 및
상태 불일치가 발생하지 않도록 한다.

실제 개발 Task로 편입한 경우 양쪽의 ID와
진행 상태를 추적할 수 있도록 연결한다.

━━━━━━━━━━━━━━━━━━━━━━━━━━━━
5. 우선순위 및 자동 개발 일정 결정
━━━━━━━━━━━━━━━━━━━━━━━━━━━━

모든 유효한 Backlog에 우선순위와 목표 Phase를 지정한다.

[Critical]

- 데이터 유실 또는 손상
- 인증 및 권한 위반
- 필수 보안 정책 위반
- 핵심 기능 동작 불가
- 기존 필수 요구사항의 심각한 회귀

즉시 영향 범위를 분석하고 기존 승인 정책에 따라
최우선으로 해결한다.

[High]

- 다중 Agent 및 Worker 운영에 영향을 주는 문제
- 무기한 대기 및 반복 장애
- 핵심 기능의 안정성 문제
- 향후 Phase 진입에 직접적인 영향을 주는 문제

관련 기능을 실제 운영하기 전에 해결하도록 편입한다.

[Medium]

- 성능 개선
- 예외 상황 및 복구 처리 개선
- 운영 안정성 개선
- 유지보수성 개선

다음 관련 Phase 또는 독립 개발이 가능한 시점에 편입한다.

[Low]

- 경미한 코드 개선
- 가독성
- 문서 정합성
- 선택적 리팩토링

관련 모듈 변경 시 함께 처리하거나
적절한 유지보수 Task에 통합한다.

[Enhancement]

- 추가 기능
- 새로운 사용자 경험
- 기존 요구사항을 넘어서는 확장 기능

기존 제품 방향 및 로드맵과의 정합성을 평가한 후
적절한 Phase에 배정한다.

기존 Reviewer가 판정한 결함의 심각도와
개발 일정의 우선순위는 별도로 관리한다.

━━━━━━━━━━━━━━━━━━━━━━━━━━━━
6. 기존 Backlog 자동 개발 승인
━━━━━━━━━━━━━━━━━━━━━━━━━━━━

소유자로서 기존 프로젝트 요구사항, 아키텍처,
확정된 Q1~Q30, 기존 승인 정책의 범위에 포함되는
유효한 Backlog의 자동 개발 편입을 승인한다.

기존에 단순히 "제안(승인 전)" 상태로 남아 있던
항목도 실제 내용을 검토하여 다음 조건을 충족하면
별도 반복 승인 없이 개발 Task로 전환한다.

- 기존 확정 요구사항의 구현 완성
- 기존 구현의 결함 수정
- 호환성을 유지하는 기능 개선
- 성능 및 안정성 개선
- 테스트 및 검증 보완
- 기존 아키텍처 범위의 리팩토링
- 문서와 실제 구현의 불일치 해소

다음 항목은 기존 명시 승인 정책을 유지한다.

- 신규 제품 요구사항
- 주요 아키텍처 변경
- 기존 사용자 결정 변경
- 새로운 외부 기술 및 의존성 도입
- 보안 및 인증 정책 변경
- 데이터베이스 Migration
- Breaking Change
- 추가 과금 또는 외부 서비스 계약
- 운영 데이터 변경 및 운영 배포
- 기존 품질 Gate 변경

별도 승인이 필요한 항목은 사유와 권장안을
일괄 정리하여 요청한다.

모든 Backlog를 무조건 구현하거나
기존 승인 정책을 우회하지 않는다.

━━━━━━━━━━━━━━━━━━━━━━━━━━━━
7. 현재 N26, N27, N46에 대한 소유자 결정
━━━━━━━━━━━━━━━━━━━━━━━━━━━━

N26 및 N27은 P1-003E의 성능 수용 기준에서
이전에 논의한 특정 예외 조건에 한해 제외한다.

두 항목을 해결 완료로 간주하지 않는다.

[N26 - Partial Publication Size Handling]

- Priority: Medium
- Target Phase: P2
- 완료 목표: P2 종료 전
- 독립적인 개발 Task로 등록
- 부분 게시 크기 계산 개선
- 무관한 변경사항의 장시간 지연 방지

[N27 - Concurrent Publication Starvation]

- Priority: High
- Target Phase: P3
- 완료 목표: P3 종료 전
- 여러 Worker가 동시 게시하는 환경의 공정성 확보
- 무기한 게시 대기 방지
- 다중 Agent 공유 Workspace 운영 전에 해결
- 서버 계약 변경이 필요하면 별도 설계 승인 요청

[N46]

- Priority: Low
- 관련 모듈 변경 시 자동 검토
- P3 종료 전까지 재평가

위 항목을 현재 #45의 Merge 및 P1 완료를
불필요하게 지연시키는 조건으로 사용하지 않는다.

단, 기존 독립 Reviewer가 수정된 수용 기준에 따라
공식적으로 결함을 재판정하도록 한다.

━━━━━━━━━━━━━━━━━━━━━━━━━━━━
8. Phase별 자동 개발 편입
━━━━━━━━━━━━━━━━━━━━━━━━━━━━

각 Phase 진입 시 기존 Backlog를 자동으로 조회한다.

P2 — Multi-AI Runtime
- CLI, Provider, 인증 프로필, 실행 환경
- 기존 Worker 안정성
- 설정 동기화 성능 및 호환성
- 관련 P1 잔여 개선사항

P3 — Adaptive Orchestration
- 동시성 및 분산 처리
- Worker Fairness
- Task Scheduling
- 장애 복구 및 Agent Lifecycle
- 다중 Worker 게시 경합
- N27

P4 — Memory & Knowledge
- 지식 저장 및 검색
- 장기 기억 및 Context
- 공유 지식의 정합성

P5 — Autonomous SDLC
- 자동 개발 및 리뷰
- 품질 평가와 자동 복구
- PR 및 Merge 관리
- Backlog 자동 선정과 실행 기능

P6 — Collective Evolution
- Agent 및 Skill 개선
- 집단 지식과 성능 개선

P7 — Enterprise Platform
- 기업 확장성
- 다중 테넌트 운영
- 대규모 배포 및 운영 안정성

위 분류는 참고 기준이며 실제 의존성과
현재 확정된 로드맵을 우선한다.

목표 Phase가 지정된 승인된 Backlog는
해당 Phase의 개발 계획 수립 시 실제 Task 목록에
자동 편입한다.

별도의 사용자 지시를 기다리지 않는다.

━━━━━━━━━━━━━━━━━━━━━━━━━━━━
9. 지속적인 자동 Backlog 처리
━━━━━━━━━━━━━━━━━━━━━━━━━━━━

다음 시점에 관련 Backlog를 확인한다.

- 신규 Phase 진입
- 신규 Task 선정
- 관련 모듈 수정
- 관련 API 및 Contract 수정
- 코드 리뷰 완료
- PR Merge 완료
- Phase Gate 검증
- Context 압축
- 세션 재시작
- Agent 및 Provider 전환

최초 전체 감사 이후에는 변경된 항목 중심으로
증분 확인하여 불필요한 Token 및 시간 소모를 방지한다.

READY 상태의 승인된 Backlog는 의존성 및
우선순위에 따라 실제 개발 Queue에 배정한다.

다음 개발 과정을 자동 수행한다.

Task 선정
→ Agent 배정
→ 독립 Worktree 생성
→ 구현
→ 테스트
→ 독립 리뷰
→ 문제 수정
→ PR 생성
→ CI 검증
→ 기존 정책에 따른 실제 Merge
→ main 반영 검증
→ Backlog 완료 처리

실제 구현과 검증이 끝나기 전에
Backlog를 DONE으로 처리하지 않는다.

━━━━━━━━━━━━━━━━━━━━━━━━━━━━
10. 신규 기능과 Backlog 개발의 균형
━━━━━━━━━━━━━━━━━━━━━━━━━━━━

기본적으로 다음 개발 자원 배분을 목표로 한다.

- 핵심 제품 기능 개발: 80%
- 기존 Backlog 및 기술 부채 해소: 20%

이는 고정 비율이 아닌 운영 목표다.

Critical 및 High 문제가 있는 경우
위험도와 의존성을 고려하여 조정한다.

독립적인 개발이 가능한 경우 다음 환경을 활용한다.

- Local Claude Code
- Local Codex CLI
- Local Antigravity CLI
- Remote Mac mini Claude Code
- Remote Mac mini Codex CLI
- Remote Mac mini Antigravity CLI

기존 프로젝트의 Provider별 승인 범위와
독립 리뷰 정책을 준수한다.

Backlog 개발을 위해 현재 Phase의 핵심 개발을
불필요하게 중단하지 않는다.

반대로 신규 기능 개발만 계속하면서
기존 Backlog를 무기한 연기하지 않는다.

━━━━━━━━━━━━━━━━━━━━━━━━━━━━
11. 장기 미처리 및 반복 이월 방지
━━━━━━━━━━━━━━━━━━━━━━━━━━━━

Phase Gate 검증 시 다음 정보를 확인한다.

- 기존 Backlog 전체 수
- 신규 등록 수
- 실제 개발 편입 수
- 완료 수
- 미완료 수
- 승인 대기 수
- 우선순위별 잔여 수
- 목표 Phase 초과 항목
- 반복 이월 항목
- 다음 Phase 개발 예정 항목

목표 Phase를 초과한 항목에는 다음을 기록한다.

- 미완료 사유
- 실제 영향도
- 해결에 필요한 조건
- 새로운 목표 일정
- 책임 Task

동일한 사유로 두 번 이상 이월되는 항목은
근본 원인을 분석하고 사용자에게 일괄 보고한다.

기존 필수 Gate를 충족하지 못한 항목을
단순 Backlog 이관으로 우회하지 않는다.

일반적인 Low 항목을 이유로
Phase 전체의 진행을 차단하지 않는다.

━━━━━━━━━━━━━━━━━━━━━━━━━━━━
12. 프로젝트 공통 운영 정책으로 영구 반영
━━━━━━━━━━━━━━━━━━━━━━━━━━━━

이번 정책은 현재 Claude Code 세션에 한정하지 않는다.

P0부터 누적된 기존 Backlog와 P1~P7,
향후 유지보수 및 기능 확장까지 지속 적용한다.

필요한 범위에서 다음 문서를 검토하고 반영한다.

- AGENTS.md
- CLAUDE.md
- GEMINI.md
- prompts/MASTER_PROMPT.md
- prompts/roles/review.md
- docs/TASK_CATALOG.md
- docs/ROADMAP.md
- context/ACTIVE_TASKS.yaml
- context/HANDOFF.md
- 관련 개발 운영 정책 및 ADR
- 향후 AEOS 자체 개발 운영 지침

공통 정책은 하나의 기준 문서로 관리하고
다른 문서에서는 해당 정책을 참조하도록 한다.

소유자로서 이번 Backlog 관리 정책의 문서 반영과
관련 지침 변경, Commit, Push, PR 생성,
필수 검증 및 독립 리뷰 통과 후 실제 Merge를 승인한다.

기존 ADR-018, ADR-027, ADR-035와
보안 및 품질 Gate를 약화하지 않는다.

별도의 대규모 Backlog Management System,
신규 Dashboard 또는 별도 Scheduler를
현재 단계에서 개발하지 않는다.

향후 자체 Orchestrator가 개발될 때
이 정책을 자동화 요구사항으로 추적한다.

━━━━━━━━━━━━━━━━━━━━━━━━━━━━
13. 최초 소급 감사 결과 보고
━━━━━━━━━━━━━━━━━━━━━━━━━━━━

최초 전체 조사 결과를 다음 형식으로 간략히 보고한다.

| ID | 발생 Phase | 내용 | 우선순위 |
| 현재 상태 | 개발 예정 Phase | 승인 필요 여부 |

추가로 다음 통계를 제공한다.

- 전체 발견 항목
- 이미 해결된 항목
- 중복 항목
- 실제 미해결 항목
- 자동 개발 편입 항목
- P2 개발 예정 항목
- P3 개발 예정 항목
- P4 이후 개발 예정 항목
- 별도 사용자 승인이 필요한 항목
- 조사하지 못한 범위

보고서 작성만으로 종료하지 않는다.

승인 조건이 충족된 항목은 실제 개발 계획과
Task Queue에 반영한다.

━━━━━━━━━━━━━━━━━━━━━━━━━━━━
14. 최종 실행 지시
━━━━━━━━━━━━━━━━━━━━━━━━━━━━

현재 실행 중인 개발 작업을 유지하면서
다음 작업을 병행한다.

1. PR #45 관련 N26, N27 Backlog 결정 반영
2. 기존 P0부터 현재까지의 Backlog 소급 조사
3. 실제 구현 상태 및 중복 검증
4. 미처리 Backlog의 우선순위 및 목표 Phase 지정
5. 프로젝트 공통 정책 반영
6. 승인된 Backlog의 자동 개발 Task 편입
7. 기존 PR #45 실제 Merge
8. P1 Gate 완료
9. 기존 승인 조건에 따른 P2 진입
10. 신규 기능과 Backlog 병렬 개발 지속

기존 Development First 정책과 자율 개발 방식을 유지한다.

이번 작업을 이유로 현재 제품 개발을 중단하지 않는다.

사용자의 추가 지시를 기다리지 말고
기존 승인 범위에서 실제 개발을 계속 진행하라.
```
