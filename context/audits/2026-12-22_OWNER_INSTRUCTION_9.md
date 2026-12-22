# 사용자 지시 (2026-12-22 오후) — PR #31, #32, #34, #35의 일괄 명시 승인과 merge 지시

저장소 주인이 Claude Code 세션에 붙여 넣은 글 그대로다(구분선만 뺐다). 이 글이 PR #34(P1-006)와 PR #35(P1-004C)의 명시 승인의 근거다. #31과 #32는 이 글이 오기 전에 주인이 직접 merge했다(main `a444915`, `7534096`).

```text
[OWNER EXPLICIT APPROVAL — PR #31, #32, #34, #35]
[일괄 승인 및 실제 Merge 완료 지시]

저장소 소유자로서 PR #31, #32, #34, #35의
현재 PR 본문에 명시된 승인 대상과 설계 결정을
일괄적으로 명시 승인한다.

이번 지시는 검토 요청이 아니라 실제 Merge 실행 지시다.

기존 자율 개발 및 병렬 개발 지시는 그대로 유지한다.

1. PR #31 — OPS-006 승인

다음 변경사항을 승인한다.

- scripts/pr-audit.py 변경
- ADR-029 관련 변경
- 감사 출력의 민감정보 노출 방지
- 검증 로직 및 오류 처리 개선
- 관련 테스트 및 문서 변경

이미 Merge되었다면 main 반영과 검증 결과만 확인하고
동일한 작업을 반복하지 마라.

2. PR #32 — P1-002C 승인

다음 변경사항을 승인한다.

- ADR-030 승인
- Rollback 대상 Revision 전체 재검증
- Raw File Mode 검증 강화
- ADR-017 및 ADR-028 수정
- 관련 구현, 테스트 및 문서 변경

이미 Merge되었다면 main 반영과 검증 결과만 확인한다.

3. PR #34 — P1-006 승인 및 Merge

다음 변경사항을 승인한다.

- ADR-025에 따른 구현 및 설계 결정
- Docker Compose 배포 구성
- 브라우저 TLS 및 인증서 처리
- Supply Chain 검증
- GitHub Actions Workflow 변경
- Makefile 및 mise.toml 변경
- CI 관련 scripts 변경
- 배포 관련 scripts 변경
- PostgreSQL 및 관련 Container Image 선정
- syft, osv-scanner, govulncheck,
  go-licenses, gitleaks 관련 변경
- 관련 테스트 및 문서 변경

Linux 환경의 Compose 실행 검증은 가능한 범위에서
격리된 Linux 테스트 환경을 통해 수행한다.

이미 승인 및 Merge된 #36의 GitHub-hosted Runner
구성과 병렬 CI 구조를 반드시 유지한다.

기존 Self-hosted Runner 설정으로 되돌리지 마라.

최신 main과의 정합성을 확인하고 필요한 수정,
테스트, 독립 리뷰 및 CI를 완료한 후
직접 main으로 Merge하라.

4. PR #35 — P1-004C 승인 및 Merge

ADR-026의 승인 대상 1~10을 명시적으로 승인한다.

- 백업 Role과 운영자 Login의 수명 규칙
- 운영 DB 연결 명령의 구현
- PostgreSQL 복구 절차
- Integration Test Script 변경
- Threat Model T-46
- 복구 Cluster의 권한 재설정
- 환경 및 저장소 검증 강화
- Makefile restore-test Target
- Dump에 평문으로 남는 DB 설정값 관련 설계
- 복구 Cluster의 Login 비밀번호 재설정 절차

위 사항은 코드와 설계의 승인이다.
실제 운영 데이터베이스의 변경, 삭제, 복구 실행이나
실제 운영 비밀번호 변경은 승인 범위에 포함하지 않는다.

#34가 먼저 main에 Merge된 것을 확인한 후
#35의 Conflict를 직접 해결하라.

- 최신 origin/main 반영
- 기존 구현 의도 보존
- 중복 변경 제거
- GitHub-hosted Runner 설정 유지
- 테스트 및 독립 리뷰 재수행
- 필수 CI 통과
- 격리된 환경에서 백업 및 복구 검증
- 실제 main Merge

make restore-test가 기본 CI에 포함되지 않은 경우
별도로 실행하고 결과를 기록한다.

기존 Linux 환경 검증의 미비점도 가능한 범위에서
이번 작업 중 해소한다.

P1-004I 및 P1-004J는 후속 검토 대상으로 기록하고
이번 승인 범위와 구분한다.

5. 실제 Merge 실행 순서

현재 GitHub 상태를 다시 확인하고 다음 순서로 처리한다.

1. #36 GitHub-hosted Runner 전환 완료 확인
2. #30 Merge 및 main 반영 확인
3. #31 Merge 및 main 반영 확인
4. #32 Merge 및 main 반영 확인
5. #34 검증 및 실제 main Merge
6. main 최신화 및 통합 검증
7. #35 Conflict 해결
8. #35 검증 및 실제 main Merge
9. main 최종 통합 검증

이미 완료된 항목은 건너뛴다.

기존 PR과 Commit을 최대한 재사용하고
불필요하게 새로운 복구 PR을 생성하지 않는다.

단, 기존 PR의 정상적인 복구가 불가능한 경우에는
안전한 복구 브랜치와 PR을 생성할 수 있다.

6. 사용자 승인 범위 및 실행 권한

이번 지시를 해당 PR에 대한 명시적 사용자 승인
근거로 기록하라.

다음 작업을 승인한다.

- Conflict 해결
- 필요한 범위의 코드 수정
- 테스트 및 검증
- 독립 리뷰 수행
- Commit 및 Push
- PR 업데이트
- 승인 범위 내 실제 Merge
- Merge 후 main 검증
- 프로젝트 진행 상태 및 인계 문서 갱신

동일한 승인 사항을 다시 질문하지 마라.

다만 기존 승인 범위를 벗어나는 새로운 설계 결정이나
실질적으로 추가된 위험은 별도로 구분한다.

기존 독립 리뷰 2인 체계와 필수 CI를 유지한다.
Branch Protection 및 필수 GitHub 승인을 우회하지 않는다.
Force Push 및 강제 Merge를 사용하지 않는다.

7. Merge 완료 후 기존 자율 개발 자동 재개

이번 PR 일괄 처리와 Merge는 전체 프로젝트의
최종 목표가 아니다.

Merge 완료 후 즉시 기존 개발 방식으로 복귀한다.

다음 기존 지시를 모두 유지한다.

- GitHub-hosted Runner 운영
- AEOS Development Acceleration v1.0
- AEOS Autonomous Merge & Delivery v1.0
- Claude Code + Codex 병렬 개발
- Git Worktree 기반 독립 구현
- 기존 독립 리뷰 및 품질 정책
- Autonomous Development Mode

현재 P1의 실제 완료 상태를 재산정하고
의존성이 충족된 다음 Task를 자동 선정한다.

Claude Code와 Codex CLI를 실제로 활용하여
병렬 개발을 진행한다.

Merge 가능한 PR은 기존 정책에 따라 자동 Merge하고
승인 대상은 일괄 정리한다.

특정 작업이 외부 요인으로 차단되면
다른 진행 가능한 개발을 계속 수행한다.

8. 완료 보고 및 실행

다음 내용을 실제 GitHub 기록에 근거하여 보고한다.

- PR별 Merge 완료 여부
- 실제 Merge Commit SHA
- main 반영 여부
- Conflict 해결 결과
- CI 및 통합 테스트 결과
- 남아 있는 Open PR
- 현재 P1 완료율 및 산정 근거
- Claude Code가 진행 중인 Task
- Codex가 진행 중인 Task
- 다음 개발 Task

검토 결과나 계획만 보고하고 종료하지 마라.

실제 Merge까지 진행하고 Merge 완료 후에도
기존 자율 개발을 중단하지 마라.

지금 즉시 실행하라.
```
