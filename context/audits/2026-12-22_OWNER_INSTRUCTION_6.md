# 사용자 지시 (2026-12-22 오후) — GitHub Actions Hosted Runner 전환

저장소 주인이 Claude Code 세션에 붙여 넣은 글 그대로다(구분선만 뺐다). OPS-007과 [ADR-032](../../docs/adr/ADR-032.md)의 근거이고, 7절이 그 변경의 명시 승인이다.

```text
[최우선 긴급 작업 — GitHub Actions Hosted Runner 전환]

현재 저장소를 Private에서 Public으로 변경했다.
기존 Self-hosted Runner의 성능 문제를 해결하기 위해
GitHub 공식 Hosted Runner 환경으로 다시 전환한다.

이번 작업을 현재 진행 중인 모든 개발 작업보다
최우선으로 처리하라.

기존 프로젝트 개발 목표, 로드맵, 자율 개발 모드 및
자동 Merge 정책은 그대로 유지한다.

1. 현재 작업 일시 중단 및 상태 보존

- 현재 진행 중인 신규 개발 작업을 일시 중단한다.
- 현재 Task, 브랜치, Worktree, 미커밋 변경사항,
  진행 중인 PR 및 후속 작업을 기록하고 보존한다.
- 기존 작업의 변경사항을 유실하지 않는다.
- 다른 개발 작업에서 추가 CI가 발생하지 않도록 한다.

2. 기존 GitHub Actions 실행 즉시 중단

현재 저장소의 GitHub Actions 실행 상태를 전체 조회한다.

- in_progress
- queued
- waiting
- pending
- requested

기존 Self-hosted 기반 CI Workflow의 실행 중이거나
대기 중인 Run을 모두 취소한다.

GitHub CLI 또는 GitHub API를 직접 사용한다.

- 취소 완료 여부까지 확인한다.
- 이미 완료된 실행 기록은 삭제하지 않는다.
- 기존 PR 및 브랜치를 삭제하지 않는다.
- 다른 저장소의 Workflow는 건드리지 않는다.
- 운영 서비스 및 관련 없는 컨테이너를 중단하지 않는다.

3. GitHub-hosted Runner 전환

최신 origin/main을 기준으로 독립적인 작업 브랜치를 생성한다.

.github/workflows 하위 전체 파일을 점검하고
Self-hosted Runner 의존성을 제거한다.

Linux

기존
runs-on: [self-hosted, linux, x64, aeos-linux]

변경
runs-on: ubuntu-24.04

macOS

기존
runs-on: [self-hosted, macOS, ARM64]

변경
runs-on: macos-15

다음 원칙을 준수한다.

- GitHub 공식 Standard Hosted Runner만 사용한다.
- 유료 Larger Runner를 사용하지 않는다.
- Self-hosted fallback을 구성하지 않는다.
- Linux amd64 및 macOS ARM64 검증 환경을 유지한다.
- 기존 필수 CI Job 이름과 검증 범위를 유지한다.
- 기존 PR 및 main 트리거 정책을 유지한다.
- 기존 Action SHA 고정 정책을 유지한다.

4. 관련 정책 및 검증 로직 동시 변경

단순히 runs-on만 수정하지 마라.

다음 파일과 관련된 모든 구현을 조사한다.

- .github/workflows/*
- AGENTS.md
- CLAUDE.md
- Makefile
- docs/adr/ADR-022.md
- docs/runbooks/CI_RUNNERS.md
- policies/*
- scripts/*
- docs-check 관련 검증 코드
- Runner 관련 테스트 및 정책
- Self-hosted 전용 환경변수 및 사전 검증
- Docker Container 정리 및 격리 로직

Self-hosted Runner 사용을 강제하는 규칙이 있다면
GitHub-hosted 환경에 맞게 변경한다.

기존 ADR의 변경 이력을 보존하고 프로젝트 규칙에 따라
필요한 신규 ADR 또는 대체 결정을 작성한다.

검증 자체를 삭제하거나 무력화하지 말고
새로운 Runner 정책을 검증하도록 변경한다.

5. CI 성능 최적화

GitHub-hosted 환경의 특성을 활용하여 실행 시간을 최적화한다.

- Go Module Cache
- Go Build Cache
- Node.js 및 pnpm 의존성 Cache
- mise Tool Cache
- Playwright Browser Cache
- Docker Build Cache
- 독립적인 Job 병렬 실행
- 중복 설치 및 중복 빌드 제거
- 불필요한 Self-hosted 전용 초기화 작업 제거
- 동일 PR의 이전 실행 자동 취소 유지
- 실제 실행 시간을 기준으로 timeout 재조정

Public 저장소의 외부 PR과 Cache 신뢰 경계를 고려한다.

성능 향상을 이유로 다음 항목을 생략하지 않는다.

- Unit Test
- Integration Test
- E2E Test
- Regression Test
- Security Audit
- Supply Chain 검증
- Contract 검증
- Documentation 검증
- 기존 필수 품질 Gate

6. Public 저장소 보안 조치

저장소가 Public으로 변경된 점을 반영한다.

- 외부 Fork PR이 Self-hosted Runner에서 실행되지 않도록 한다.
- GITHUB_TOKEN 최소 권한 원칙을 유지한다.
- Secret 및 인증정보가 로그에 노출되지 않도록 한다.
- 신뢰할 수 없는 PR에 쓰기 권한을 제공하지 않는다.
- 기존 Self-hosted Runner의 저장소 접근을 점검한다.
- 기존 NAS 및 Mac mini 구성과 데이터는 삭제하지 않는다.
- 기존 시스템의 다른 서비스에 영향을 주지 않는다.

7. 사용자 명시 승인 및 실제 배포

이번 GitHub-hosted Runner 전환에 필요한 다음 변경을
사용자로서 명시적으로 승인한다.

- GitHub Actions Workflow 변경
- Runner 관련 ADR 및 정책 변경
- Runner 검증 코드 변경
- 관련 문서 변경
- 기존 CI 실행 취소
- Commit 및 Push
- PR 생성
- 필수 검증 통과 후 실제 main Merge

동일한 변경에 대한 사용자 승인을 반복 요청하지 마라.

기존 독립 리뷰 및 필수 품질 Gate는 유지한다.
Branch Protection을 우회하지 않는다.

다음 작업을 실제로 수행한다.

1. 구현
2. 로컬 검증
3. Commit
4. Push
5. PR 생성
6. GitHub-hosted Runner 실행 확인
7. CI 실패 원인 분석 및 수정
8. 필수 리뷰 및 검증 완료
9. 실제 main Merge
10. main Workflow 정상 동작 확인

PR 생성이나 설정 변경만 하고 종료하지 마라.

8. 기존 PR의 CI 정상화

Workflow 변경이 main에 반영되면
현재 열려 있는 모든 기존 PR을 다시 점검한다.

- 기존 Self-hosted 기반 CI 실행 여부 확인
- 취소된 Workflow 확인
- 최신 main의 Workflow 반영
- 필요한 경우 의존성 순서에 따라 브랜치 동기화
- Conflict 해결
- 새로운 GitHub-hosted 환경에서 CI 재실행
- 기존 리뷰 및 검증 상태 재확인

이전 Workflow를 그대로 사용하는 단순 Re-run에 의존하지 마라.

새로운 Workflow가 적용된 Commit을 기준으로
실제로 GitHub-hosted Runner에서 실행되는지 확인한다.

9. 기존 자율 개발 프로세스 자동 복귀

이번 작업은 일시적인 인프라 개선 작업이다.
기존 프로젝트 개발 목표를 대체하지 않는다.

다음 조건이 충족되는 즉시 기존 개발을 자동 재개한다.

- GitHub-hosted 전환 완료
- 실제 main Merge 완료
- main CI 정상 동작 확인
- 기존 PR의 CI 환경 정상화 확인

이후 중단했던 Task와 기존 개발 상태를 복원한다.

기존 Autonomous Development Mode를 그대로 유지하고
다음 과정을 반복 실행한다.

Task 선정
→ 설계
→ 구현
→ 테스트
→ 독립 코드 리뷰
→ 보안 감사
→ Commit 및 Push
→ PR 생성
→ CI 검증
→ Conflict 해결
→ 기존 승인 정책에 따른 자동 Merge
→ 다음 Task 자동 진행

기존 Phase Gate, ADR-018, 승인 정책,
AI 협업 전략 및 개발 로드맵을 유지한다.

인프라 전환 완료 보고만 하고 멈추지 마라.
사용자의 추가 지시를 기다리지 마라.

현재 진행 중인 개발 단계부터 즉시 자율 개발을 재개하라.

10. 결과 보고

다음 결과를 간략히 보고하고 개발을 계속하라.

- 취소한 Workflow 목록
- 변경한 Workflow 및 정책
- 전환 작업 PR 번호
- 실제 Merge Commit SHA
- Linux 및 macOS Runner 실행 환경
- 변경 전후 CI 소요 시간
- 기존 PR별 CI 상태
- 현재 재개한 개발 Task
- 다음 개발 예정 Task

지금 즉시 실행하라.
```
