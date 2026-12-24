# 사용자 지시 (2026-12-22 14:37 KST) — PR의 병합 지연 해소 (AEOS Autonomous Merge & Delivery v1.0)

저장소 주인이 Claude Code 세션에 붙여 넣은 글 그대로다(구분선만 뺐다). 새 관리 체계를 만들지 않고 `context/ACTIVE_TASKS.yaml`의 `status`와 `delivery`([ADR-029](../../docs/adr/ADR-029.md))로 적는다. 지금의 상태는 [인계](../HANDOFF.md)의 "병렬 개발과 전달" 절에 있다.

```text
[AEOS Autonomous Merge & Delivery v1.0]
[PR 병합 지연 해소 및 지속적 개발 생산성 개선]

0. 기존 작업 및 실행 우선순위 유지

이번 지시는 기존 작업을 중단하거나 대체하지 않는다.

기존에 전달한 다음 지시를 모두 유지한다.

1. GitHub-hosted Runner 전환
2. Claude Code + Codex 병렬 개발
3. Autonomous Development Mode
4. 기존 프로젝트 로드맵 및 Phase Gate
5. 기존 품질, 보안 및 독립 리뷰 정책

현재 GitHub-hosted Runner 전환 작업이 진행 중이라면
해당 작업의 실제 Merge 및 검증을 최우선으로 완료한다.

이미 완료한 작업은 반복하지 않는다.

이후 아래 Merge 관리 방식을 기존 자율 개발
프로세스에 통합하여 지속적으로 적용한다.

1. 핵심 개발 원칙

PR 생성은 Task의 완료가 아니다.
CI 성공만으로 Task를 완료 처리하지 않는다.
리뷰 완료만으로 Task를 완료 처리하지 않는다.

Task의 최종 완료 조건은 다음과 같다.

- 요구사항 및 Acceptance Criteria 충족
- 구현 완료
- 필수 테스트 통과
- 독립 리뷰 통과
- 필수 CI 통과
- 필요한 사용자 승인 확보
- 실제 대상 브랜치 Merge 완료
- main에 변경사항 반영 확인
- Merge 이후 필수 통합 검증 통과
- 프로젝트 진행 상태 및 관련 문서 동기화

위 조건이 충족되기 전에 DONE으로 기록하지 않는다.

2. 기존 전체 PR 및 브랜치 감사

최초 적용 시 현재 저장소의 전체 PR과 관련 브랜치를
조사하여 미처리 작업을 식별한다.

다음 항목을 확인한다.

- Open PR
- Draft PR
- CI 성공 후 미병합 PR
- CI 실패 PR
- CI 취소 PR
- Conflict 발생 PR
- 승인 대기 PR
- Review 대기 PR
- Closed but unmerged PR
- 다른 브랜치에만 Merge된 PR
- main에 실제 반영되지 않은 변경사항
- PR 없이 남아 있는 구현 브랜치
- 중복되거나 대체된 PR
- 선행 PR에 의존하는 후속 PR

특히 기존 P1 관련 PR 및 복구 PR의 실제 반영 상태를
확인한다.

과거 PR 번호에만 의존하지 말고 현재 GitHub 상태를
기준으로 판단한다.

이미 반영된 변경사항을 중복 적용하지 않는다.

감사 보고서 작성에만 집중하지 말고
해결 가능한 항목은 실제로 해결한다.

3. Autonomous Merge Manager 역할 추가

Claude Code Orchestrator가 지속적으로
PR Delivery 및 Merge 상태를 관리한다.

필요하면 별도의 Subagent를 활용하되
구현자와 독립 리뷰어의 역할을 구분한다.

프로젝트 진행 중 다음 상태를 관리한다.

- IMPLEMENTING
- REVIEWING
- CI_RUNNING
- CI_FAILED
- CONFLICT
- READY_TO_MERGE
- WAITING_FOR_APPROVAL
- MERGED
- POST_MERGE_VERIFYING
- DONE
- BLOCKED

기존 프로젝트 상태 체계가 있다면 그것을 재사용한다.

이를 위해 불필요한 별도 관리 시스템이나
대규모 신규 기능을 개발하지 않는다.

4. 자동 Merge 실행 정책

기존 ADR-018 및 프로젝트 승인 정책에 따라
자동 Merge가 허용되는 PR은 다음 조건을 충족하면
별도의 반복 승인 요청 없이 직접 Merge한다.

- Acceptance Criteria 충족
- 최신 Commit 기준 필수 CI 성공
- 독립 리뷰 정책 충족
- 미해결 High 및 Medium 결함 없음
- 필수 리뷰 의견 해결
- Conflict 없음
- 선행 Task 완료
- 기존 보안 및 품질 Gate 충족
- Rollback 가능성 확인
- GitHub Branch Protection 충족
- 필요한 사용자 승인 확보
- Merge 직전 검증한 Head SHA가 변경되지 않음

GitHub CLI 또는 GitHub API를 사용하여
실제 Merge를 수행한다.

저장소에서 지원하고 기존 정책과 호환된다면
GitHub Native Auto-merge 기능을 활용할 수 있다.

단, GitHub 필수 Check만으로 프로젝트의 모든
승인 조건이 보장되지 않는다면 별도로 검증한다.

Merge 가능 상태를 보고만 하고 종료하지 않는다.

Merge 후에는 실제 GitHub 상태가 MERGED인지 확인하고
대상 브랜치 및 Merge Commit SHA를 기록한다.

5. Merge 지연 자동 복구

Merge되지 않은 PR이 존재하면 원인을 분류하여
다음과 같이 대응한다.

[CI 실패]

- 실패 로그 분석
- 원인 수정
- 로컬 검증
- Commit 및 Push
- CI 재검증
- 통과 후 Merge 절차 재개

[CI 취소]

- 취소 원인 확인
- 새로운 Commit의 실행이 대체했는지 확인
- 필요한 경우 최신 Workflow로 재검증
- 불필요한 중복 실행 방지

[Conflict]

- 최신 대상 브랜치 확인
- 양쪽 변경사항의 의도 분석
- 기존 구현 및 요구사항 보존
- Conflict 직접 해결
- 영향 범위 테스트
- 필요한 독립 리뷰 재수행
- Push 및 CI 확인
- 조건 충족 후 실제 Merge

[Review 대기]

- 실제 독립 Reviewer 호출
- Claude Code와 Codex 교차 리뷰 정책 유지
- 리뷰 결과 수집
- 발견된 결함 일괄 수정
- 필요한 재리뷰 수행

[승인 대기]

- 기존 사용자 승인 기록과 승인 범위 확인
- 이미 승인된 동일한 사항은 재승인 요청 금지
- 새로운 승인 대상만 별도 목록으로 관리
- 승인 대기 중 다른 개발 진행

[외부 장애]

- 재시도 가능한 오류는 제한적으로 재시도
- 반복 실패 시 원인과 상태 기록
- 동일한 실패를 무한 반복하지 않는다.
- 다른 진행 가능한 Task를 계속 수행한다.

6. PR 의존성 및 Stacked PR 관리

가능한 경우 모든 독립적인 Task는 최신 main을
기준으로 작업 브랜치를 생성한다.

불필요한 Stacked PR 생성을 방지한다.

실제 의존성이 존재하는 경우에만 Stacked PR을 사용한다.

Stacked PR을 사용하는 경우 다음을 준수한다.

- 선행 PR과 후속 PR 의존성 기록
- 선행 PR부터 순차적으로 Merge
- 선행 PR Merge 후 후속 PR의 Base 확인
- 필요한 경우 main 기준으로 안전하게 재구성
- 이미 반영된 변경사항 중복 방지
- 후속 PR이 의존하는 브랜치 조기 삭제 금지
- 다른 브랜치에 Merge된 사실만으로 완료 처리 금지
- 최종적으로 main 반영 여부 확인

과거 #24, #25, #26과 같은 병합 누락이
재발하지 않도록 관리한다.

7. 사용자 승인 요청 최소화 및 일괄 처리

기존에 사용자 승인이 필요한 정책은 유지한다.

다만 승인 요청을 개별적으로 반복하여
전체 개발을 지연시키지 않는다.

승인 요청이 필요한 여러 PR이 존재하면
관련 내용을 모아서 일괄 보고한다.

승인 대상마다 다음 정보를 제공한다.

| PR | Task | 변경 내용 | 승인 사유 | 위험도 | 추천 결정 |

각 항목에 대해 다음을 구분한다.

- 승인 후 즉시 Merge 가능
- 추가 수정 필요
- 사용자 설계 결정 필요
- 외부 권한 필요
- 선행 Task 완료 필요
- 승인 불필요

사용자가 여러 PR에 대해 일괄 승인하면
해당 승인 범위 안에서 각각 직접 Merge한다.

이미 승인한 사항은 변경 범위나 위험이
실질적으로 달라지지 않는 한 반복해서 묻지 않는다.

사용자의 응답이 없다는 이유로 승인 처리하지 않는다.

승인 대기 중에도 다른 독립적인 개발을 수행한다.

8. 병렬 개발과 Merge의 통합 운영

기존 Claude Code + Codex 병렬 개발 방식을 유지한다.

다음과 같이 동시에 진행 가능한 작업을 활용한다.

- Agent A가 기능 구현 중
- Agent B가 다른 기능 구현 중
- 독립 Reviewer가 완료된 기능 검토 중
- GitHub Actions에서 이전 PR 검증 중
- Orchestrator가 Merge 가능 PR 처리 중

특정 PR의 CI 또는 승인 대기 때문에
모든 구현 Agent를 유휴 상태로 두지 않는다.

동시 구현 Task는 초기 최대 2개,
안정화 이후 최대 3개를 유지한다.

단, 미병합 PR이 계속 누적된다면 신규 작업 확대보다
기존 작업의 검증 및 통합을 우선한다.

Merge 작업은 의존성과 충돌을 고려하여 조율한다.

동일 파일이나 동일 공통 모듈을 수정하는 여러 PR을
무분별하게 동시에 Merge하지 않는다.

9. 미병합 PR 누적 방지

다음 운영 기준을 적용한다.

- Merge 가능한 PR은 확인 즉시 처리
- CI 종료 시 Merge 조건 재확인
- Task 완료 시 미병합 PR 재점검
- 신규 Task 선정 전 기존 PR 상태 확인
- main 변경 시 후속 PR Conflict 확인
- 사용자 승인 수신 시 대기 PR 즉시 재처리
- 세션 재시작 시 미완료 PR 복구

세션이 실행 중인 동안 작업 단계 전환 시점을 활용하여
PR 상태를 주기적으로 확인한다.

지원되는 백그라운드 작업을 활용할 수 있다.

불필요한 반복 조회와 Token 낭비를 방지한다.

진행 가능한 구현 작업이 있는데도
CI 상태 조회만 반복하지 않는다.

10. Merge 이후 검증 및 자동 복구

각 Merge 이후 다음 항목을 수행한다.

1. 실제 Merge 결과 확인
2. Merge Commit SHA 확인
3. origin/main 최신화
4. 구현 코드 및 문서 반영 확인
5. 필수 main CI 결과 확인
6. 후속 Task 의존성 갱신
7. 관련 PR의 Conflict 및 Base 확인
8. 프로젝트 진행 상태 갱신
9. 다음 Task 자동 선정

Merge 이후 main 검증 실패가 발생하면
원인을 분석하고 수정 PR을 우선 처리한다.

실패 상태를 무시하고 완료 처리하지 않는다.

기존 Commit을 강제로 삭제하거나
공유 브랜치의 이력을 재작성하지 않는다.

11. 기존 정책 및 품질 기준 유지

다음 정책을 임의로 해제하거나 완화하지 않는다.

- 기존 ADR 및 승인 정책
- ADR-018 자율 개발 정책
- ADR-027 독립 리뷰 정책
- ADR-029 PR 전달 및 감사 정책
- GitHub Branch Protection
- 필수 CI 및 테스트
- 보안 정책
- 데이터 무결성
- 사용자 승인 대상
- Phase Gate

다음 행위를 금지한다.

- Force Push
- 관리자 권한을 이용한 보호 규칙 우회
- 실패한 CI를 무시한 Merge
- 독립 리뷰 결과 조작
- 실제 실행하지 않은 테스트의 성공 처리
- 임의의 사용자 승인 기록 생성
- 자신의 Merge 권한을 확대하기 위한 정책 변경

개발 속도를 높이기 위해 품질 기준을 낮추지 않는다.

12. 세션 연속성 및 자동 복귀

이번 Merge 관리 방식을 현재 세션에 지속 적용한다.

기존 정책이 허용하는 인계 문서에 다음 정보를 유지한다.

- 현재 진행 중인 Task
- 미병합 PR
- 승인 대기 PR
- Conflict 발생 PR
- CI 대기 PR
- Agent별 담당 작업
- 다음 실행 예정 Task
- 병렬 개발 상태

Claude Code 세션 재시작, Context 압축,
Codex 전환 이후에도 기존 진행 상태를 복구할 수 있도록 한다.

사용자가 별도의 긴급 작업을 요청하는 경우에도
기존 프로젝트 개발 목표를 유지한다.

긴급 작업 완료 후 중단되었던 개발을 자동 재개한다.

13. 최종 실행 지시

현재 GitHub Actions 전환 작업이 진행 중이라면
최우선으로 실제 Merge 및 검증을 완료하라.

이후 다음 작업을 수행하라.

1. 전체 미병합 PR 및 미반영 작업 확인
2. 자동 해결 가능한 문제 직접 해결
3. Merge 가능한 PR 실제 Merge
4. 사용자 승인 대상 일괄 정리
5. 기존 Claude Code + Codex 병렬 개발 적용
6. 현재 Phase의 미완료 Task 개발 재개
7. PR 생성부터 Merge까지 지속적으로 관리
8. 다음 Task 자동 진행

최초 실행 결과는 다음 형식으로 간략히 보고한다.

- 현재 Phase 및 진행률
- 전체 Open PR 수
- 실제 Merge 완료 PR
- Conflict 해결 PR
- CI 진행 중 PR
- 사용자 승인 필요 PR
- 현재 Claude Code 담당 Task
- 현재 Codex 담당 Task
- 다음 개발 예정 Task

보고서를 작성하는 것 자체가 목적이 아니다.

상태 보고 후 작업을 종료하지 마라.
실제 구현과 통합을 계속 수행하라.

현재 Phase의 Exit Criteria를 충족할 때까지
기존 승인 범위에서 자율 개발을 지속한다.

모든 진행 가능한 작업이 실제로 차단되었거나
필수 사용자 결정 또는 Phase Gate에 도달한 경우에만
필요한 사항을 모아서 사용자에게 요청하라.
```
