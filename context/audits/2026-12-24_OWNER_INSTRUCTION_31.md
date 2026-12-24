# 소유자 지시 31 (2026-12-24) — [AEOS Autonomous Phase Transition Policy v1.0]

아래는 소유자가 보낸 글의 원문이다. 고치거나 줄이지 않았다.

```text
[AEOS Autonomous Phase Transition Policy v1.0]

이 지시는 프로젝트 소유자의 명시적인 운영 정책 변경
승인이며, 현재 및 이후 모든 개발 Phase에 적용한다.

기존 지시 중 Phase 전환 시마다 사용자에게 별도의
승인을 요청하도록 하는 정책을 다음과 같이 변경한다.

1. Phase 전환 사전 조건부 승인

프로젝트 소유자는 다음 Phase 전환을 사전에 승인한다.

- P1 → P2
- P2 → P3
- P3 → P4
- P4 → P5
- P5 → P6
- P6 → P7

각 Phase의 모든 필수 Gate 조건이 충족되면
해당 사전 승인이 유효해진다.

Gate 결과를 사용자에게 보고한 후 답변을 기다리지 않고
다음 Phase의 첫 번째 실제 개발 작업을 즉시 시작한다.

기존 사용자 지시 19 §8의 조건부 승인도 인정하며,
BL-102에 해당하는 조건부 승인 정책의 결정을
이번 지시로 확정한다.

2. 자동 Phase 전환 필수 조건

다음 조건이 모두 충족되어야 한다.

- 해당 Phase의 필수 Task 완료
- 필수 구현이 실제 main에 반영된 상태
- 필수 PR의 실제 Merge 완료
- 최신 main 기준 필수 CI 성공
- Unit, Integration, Regression Test 통과
- 독립 Reviewer 2명의 검증 통과
- 미해결 High 및 Medium 결함 없음
- 필수 보안 및 품질 기준 충족
- 해당 Phase의 모든 필수 Exit Criteria 충족
- 검증 증거 및 Gate Report 작성 완료
- Backlog 검토 및 분류 완료
- 프로젝트 상태 및 인수인계 문서 갱신
- 별도 승인이 필요한 선행 결정 완료

실제 검증 결과와 독립적인 검토를 근거로 판정한다.

문서 작성 완료, Mock Test 통과 또는 Agent 자신의
판단만으로 Gate를 통과시키지 않는다.

3. Gate 미충족 시 자동 복구

Gate 조건이 충족되지 않은 경우 단순히 사용자에게
보고하고 작업을 종료하지 않는다.

다음 절차를 자동 수행한다.

- 미충족 원인 분석
- 수정 가능한 항목 자동 수정
- 필요한 추가 테스트 작성
- 독립 리뷰 및 CI 재실행
- PR 생성 및 조건부 Merge
- main 반영 검증
- Gate 재평가

동일한 문제가 반복되면 근본 원인을 분석하고
기존 접근 방법을 재검토한다.

사용자의 결정이 반드시 필요한 항목만 모아서
한 번에 질문한다.

답변을 기다리는 동안 현재 Phase에서 독립적으로
진행할 수 있는 승인된 작업을 계속한다.

4. Backlog 및 실장비 검증 정책

필수 Gate와 관계없는 Backlog가 남아 있다는 이유로
다음 Phase 진입을 차단하지 않는다.

Windows, Linux 등 실장비 미보유에 따른 추가 검증은
기존 Cross-Platform 검증 정책에 따라 별도 추적한다.

장비 확보 후 자동으로 검증 대상에 편입한다.

단, 필수 Gate 미충족 항목이나 실제 제품 결함을
임의로 Backlog로 변경하여 통과시키지 않는다.

5. P3 → P4 개발 방식 자동 전환

P3에서 P4로의 전환도 사전 조건부 승인 대상에 포함한다.

다음 조건이 모두 충족되어야 한다.

- 기존 P3 Phase Gate 통과
- Development Transition Gate TG-01~TG-10 전체 PASSED
- Claude Code 실제 연동 검증
- Codex 실제 연동 검증
- Multi-AI 협업 검증
- Provider 간 작업 인계 검증
- 독립적인 Cross-Model Review 검증
- 병렬 Worktree 검증
- 외부 CI 및 장애 복구 검증
- 보안 및 비용 정책 검증
- 자체 개발 환경의 격리 및 준비 완료
- ADR-020에서 별도 결정이 필요한 사항 해결

모두 충족되면 전환 보고서를 작성한 후 추가적인
Phase 승인 요청 없이 P4-000을 진행한다.

P4-000 완료 후 기존 ADR-020에 따라 AEOS 내부
Orchestrator와 서로 다른 AI Provider를 활용하는
Multi-AI 개발 체계로 전환한다.

아직 결정되지 않은 별도 정책이나 권한까지 이번
Phase 전환 승인으로 승인된 것으로 간주하지 않는다.

6. 사용자 승인 유지 대상

다음 사항은 기존 승인 정책을 유지한다.

- 핵심 아키텍처 및 확정 정책의 변경
- 인증, 보안 및 권한 정책 변경
- 새로운 비용 발생 및 예산 초과
- 운영 환경 배포
- 복구하기 어려운 데이터 변경
- 기존에 명시적 승인을 요구하는 고위험 변경
- GitHub 보호 규칙 변경
- Gate 조건의 완화 또는 삭제
- P7 완료 후 정식 Release 및 운영 배포

단순한 Phase 전환을 위한 추가 승인은 요청하지 않는다.

7. 프로젝트 영구 정책 반영

이번 정책을 현재 세션에만 적용하지 않는다.

관련 문서를 전체 조사하여 기존 수동 Phase 전환
정책과 충돌하는 내용을 일관되게 변경한다.

- AGENTS.md
- CLAUDE.md
- GEMINI.md
- MASTER_PROMPT.md
- Phase별 Prompt
- PROJECT_CONSTITUTION.md
- POLICY_REGISTRY.yaml
- ROADMAP.md 및 관련 명세
- DEVELOPMENT_TRANSITION.md
- MULTI_AI_DEVELOPMENT_POLICY.md
- SELF_DEVELOPMENT_RUNBOOK.md
- 기존 관련 ADR 및 신규 ADR
- Gate 검증 절차
- Backlog 및 Task 관리 정책
- PROJECT_STATUS 및 HANDOFF

필요한 문서만 변경하고 기존 결정의 이력은 보존한다.

이번 지시 범위에 해당하는 정책 변경, 관련 문서 변경,
검증 절차 변경 및 해당 PR의 Merge를 명시적으로 승인한다.

기존 독립 리뷰, CI, 보호 규칙 및 품질 기준은 준수한다.
정책 변경이 main에 반영되고 검증된 뒤 적용한다.

8. 연속 자동 개발

Phase Gate 통과 시 다음 절차를 수행한다.

- Gate 최종 검증
- 완료 보고서 기록
- 사용자에게 간략한 완료 보고
- 다음 Phase 활성화
- Backlog 및 의존성 재평가
- 다음 Phase 작업 계획 구체화
- 첫 번째 개발 Task 자동 착수

보고 후 사용자 답변 대기 상태로 종료하지 않는다.

세션 재시작, Context 압축, Agent 변경, 장비 변경,
사용량 제한 이후 작업 재개 시에도 저장소의 진행 상태와
검증 기록을 복원하여 중단 지점부터 이어서 진행한다.

현재 진행 중인 작업은 중단하거나 초기화하지 않는다.

기존 병렬 개발, 자동 Merge, 자동 Backlog 처리,
Sub-Agent 상태 점검 및 장애 복구 정책을 유지한다.

이번 정책 변경 작업을 완료한 후에도 기존 로드맵에
따라 실제 제품 개발을 계속 진행한다.
```
