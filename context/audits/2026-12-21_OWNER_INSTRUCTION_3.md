<!-- 사용자가 2026-12-21 21시경(KST)에 준 셋째 지시의 원문이다. 고치지 않는다. ADR-029와 context/audits/2026-12-21_RECOVERY.md가 이 글을 적용한다. -->

# 긴급 작업 — GitHub Stacked PR 및 Merge Conflict 복구

사용자가 수동으로 여러 PR을 Merge하는 과정에서
일부 Stacked PR의 의존 관계가 변경되었으며
Merge Conflict 및 main 미반영 문제가 발생했다.

현재 진행 중인 신규 기능 개발보다
기존 개발 결과의 안전한 복구 및 main 통합을
우선적으로 수행하라.

기존 자율 개발 모드 및 확정된 정책은 유지한다.

## 1. 현재 확인된 상태

GitHub 확인 시점 기준:

- main: ec57500
- PR #21: main Merge 완료
- PR #23: main Merge 완료
- PR #24: 작업 브랜치에 Merge, main 미반영 확인 필요
- PR #25: CLOSED WITHOUT MERGE
- PR #26: 작업 브랜치에 Merge, main 미반영 확인 필요
- PR #27: Merge Conflict
- PR #28: Merge Conflict

복구에 참고할 Commit:

- PR #24 merge commit: b84bb93
- PR #25 head commit: d566531
- PR #26 merge commit: d566531
- PR #27 head commit: 4469976
- PR #28 head commit: 6885dc4

위 정보는 참고용이다.
최신 원격 및 로컬 상태를 다시 확인한다.

## 2. 작업 보호 및 복구 준비

모든 복구 작업에 앞서 다음을 수행한다.

- 전체 Local 및 Remote Branch 조사
- 전체 Git Worktree 조사
- Git Status 및 미커밋 변경 확인
- Git Stash 및 Reflog 확인
- 전체 PR의 Base, Head, Merge Commit 확인
- 최근 수동 Merge 이력 확인
- 복구 대상 Commit의 접근 가능 여부 확인
- 복구 대상별 로컬 백업 Ref 생성
- 복구 전 상태 및 Commit SHA 기록
- 미커밋 및 untracked 파일 안전하게 보존

금지사항:

- git reset --hard
- git clean
- 강제 Push
- 기존 Branch 임의 삭제
- 기존 Worktree 임의 삭제
- 기존 사용자 변경사항 덮어쓰기
- 무조건적인 ours/theirs 선택
- 승인되지 않은 main 직접 Push

## 3. 실제 main 반영 여부 분석

PR의 merged 상태만 신뢰하지 않는다.

다음 사항을 종합적으로 분석한다.

- Commit ancestry
- Merge Base
- Git Diff
- Patch equivalence
- Squash Merge
- Cherry-pick
- Rebase
- 대체 PR을 통한 반영
- 실제 파일 및 기능 구현 상태

각 Task별로 다음 상태를 구분한다.

- FULLY_INTEGRATED
- PARTIALLY_INTEGRATED
- NOT_INTEGRATED
- CONFLICTED
- SUPERSEDED
- NEEDS_REVIEW

이미 반영된 변경을 중복 적용하지 않는다.

## 4. PR #24, #25, #26 복구

최신 main을 기준으로 별도의 Recovery Branch와
독립적인 Worktree를 생성한다.

다음 기능의 실제 반영 상태를 확인한다.

### PR #24 — P1-004E

- 설정 동기화 화면
- Revision 비교
- Diff
- Worker 충돌 표시
- Rollback
- ADR-023
- 관련 테스트 및 Evidence

### PR #25 — P1-004B

- Audit Hash Chain
- Worker 등록 및 연결 추적
- DB Migration
- Telemetry
- ADR-024
- 관련 테스트 및 Evidence

### PR #26 — P1-006

- HTTPS Docker Compose
- TLS CLI
- 공급망 검증
- 관련 Workflow 및 Makefile
- ADR-025
- 관련 테스트 및 Evidence

d566531 Commit에 여러 선행 작업이 포함되었을
가능성을 고려한다.

각 PR의 변경분을 무조건 순차 Cherry-pick하지 않는다.

최신 main과 의미적으로 비교하여 누락된 변경만
복구하는 최적의 방법을 선택한다.

기존 개발 결과 및 테스트의 유실을 방지한다.

필요하면 복구 전용 PR을 새로 생성한다.

## 5. PR #27 및 #28 Conflict 해결

각 PR의 최신 원격 상태를 확인한다.

선행 복구 작업과의 의존성을 분석하고
안전한 Merge 순서를 결정한다.

최신 main을 각 작업 브랜치에 반영하고
발생하는 충돌을 직접 분석하고 해결한다.

특히 다음 파일들의 논리적 정합성을 유지한다.

- AGENTS.md
- CLAUDE.md
- context/ACTIVE_TASKS.yaml
- context/PROJECT_STATUS.md
- context/HANDOFF.md
- docs/TASK_CATALOG.md
- docs/TRACEABILITY.csv
- docs/adr/*
- .github/workflows/*
- Makefile
- Migration Files
- Test 및 Evidence

단순히 한쪽 파일 전체를 선택하여
다른 작업의 변경 이력을 유실하지 않는다.

상태 문서는 실제 GitHub 및 구현 상태를 기준으로
재구성한다.

완료된 Task를 TODO 상태로 되돌리거나
미완료 Task를 DONE 처리하지 않는다.

## 6. 전체 통합 검증

복구 이후 실제 저장소의 검증 방법에 따라
다음 검사를 수행한다.

- make check
- make test-integration
- make contract-breaking
- make test-e2e
- make test-compose
- make supply-chain
- Go 단위 테스트
- Frontend Build 및 Test
- DB Migration 정합성 검사
- 문서 및 정책 검증
- PR Audit 검증
- 회귀 테스트
- 독립적인 코드 리뷰

존재하는 검증 target을 확인하고 실제로 실행한다.

검증 실패 시 원인을 분석하고 직접 수정한 후
재검증한다.

검증을 생략하거나 성공으로 위장하지 않는다.

## 7. 실제 Merge 및 정상화

기존 ADR-018과 승인된 정책을 준수한다.

자동 Merge 가능한 PR은 필수 검증 및
독립 리뷰 완료 후 실제 Merge를 수행한다.

명시적 승인이 필요한 PR은 모든 사전 검증을
완료한 후 한 번에 승인 요청한다.

사용자의 기존 수동 Merge 행위가 다른 PR 또는
새로운 변경에 대한 포괄적인 승인이라고
임의로 해석하지 않는다.

각 Merge 이후:

- 최신 main 동기화
- 실제 변경 반영 확인
- main CI 확인
- 후속 PR Base 확인
- 후속 PR Conflict 재검사
- 문서 및 인계 상태 갱신

하위 PR의 안전한 이전을 확인하기 전에는
상위 Branch를 삭제하지 않는다.

## 8. 재발 방지

이번 문제의 근본 원인을 분석하고
기존 PR 관리 절차와 감사 도구에 반영할
개선 사항을 도출한다.

- Merged PR의 실제 main 반영 검증
- Closed Without Merge 자동 탐지
- Stacked PR 의존성 추적
- Base Branch 삭제 전 하위 PR 확인
- 수동 Merge 이후 상태 재동기화
- Merge Conflict 자동 탐지
- 미반영 개발 결과 탐지
- 중복 Merge 방지

기존 정책 변경이 필요한 경우 ADR을 작성한다.

## 9. 최종 완료 조건

다음 조건을 충족할 때까지 복구 작업을 진행한다.

- 기존 개발 결과 유실 없음
- 미반영 PR 복구
- Merge Conflict 해소
- 기존 30개 정책 유지
- 기존 Self-hosted Runner 구성 유지
- 필수 테스트 및 CI 통과
- 승인된 변경의 실제 main 반영
- 진행 문서와 GitHub 상태 일치
- 미처리 작업 및 승인 대상 명확화

최종적으로 각 PR별 복구 결과와 main 반영 여부를
표 형태로 보고한다.

## 10. 기존 자율 개발 자동 재개

이번 작업은 긴급 복구 작업이며
기존 자율 개발 방식을 변경하지 않는다.

복구 완료 후 기존 개발 진행 지점을 확인하고
P1-GATE를 목표로 자동 개발을 재개한다.

이미 구현한 기능을 처음부터 다시 개발하지 않는다.

필수 사용자 승인을 제외하고 반복적인 진행 여부를
질문하지 않는다.

현재 작업 상태를 안전하게 보존하고
즉시 복구 작업을 시작하라.
