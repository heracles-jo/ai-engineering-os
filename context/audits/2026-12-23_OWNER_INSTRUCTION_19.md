# 소유자 지시 19 (2026-12-23): P1의 마무리와 P2 진입의 조건부 승인

저장소 소유자가 Claude Code 세션에 붙여 넣은 글 그대로다(구분선과, §5에 있던 두 번째 Mac의 SSH alias 이름만 뺐다: 앞선 지시가 접속 정보를 공개 저장소에 적지 말라고 했다). 이 글이 (1) PR #42와 ADR-033의 명시 승인, (2) PRD 22행의 30초 수렴이 무엇을 재는지의 확정, (3) 그것을 채우는 동기화 개선의 구현·merge 승인, (4) P1 완료와 P2 진입의 **조건부** 승인의 근거다.

기록해 둘 사실: PR #42는 이 글보다 먼저, 소유자의 앞선 말("42 승인. merge 진행해줘.", 2026-12-23 대화) 뒤에 agent가 merge했다(2026-12-22T15:11:42Z, main `b9f7638`). 승인 시점과 merge 시점은 이 순서 그대로다.

```text
[OWNER EXPLICIT APPROVAL — P1 Completion & P2 Transition]

저장소 소유자로서 다음 사항을 명시적으로 결정하고 승인한다.

이번 지시는 P1의 최종 완료와 P2 개발 진입을 위한
공식적인 사용자 결정이다.

1. PR #42 및 ADR-033 명시 승인

PR #42 P1-001C 인증된 WSS Fallback에 대한
다음 사항을 명시적으로 승인한다.

- ADR-033의 승인 대상 전체
- github.com/coder/websocket 의존성 추가
- 공개 Worker 전송 계약 확장
- WSS 기반 통신 구현
- TLS, 인증서, 인증 및 Session 처리
- gRPC와 WSS의 Replay 및 Fencing 계약
- 관련 구현, 테스트 및 문서 변경

현재 GitHub 상태를 확인하여 이미 Merge되었다면
실제 main 반영 및 Merge 이후 CI 결과를 검증한다.

승인 시점과 Merge 시점은 실제 기록대로 남긴다.

미병합 상태라면 필수 검증과 독립 리뷰를 충족한 후
직접 main으로 Merge한다.

이미 완료한 작업은 반복하지 않는다.

2. 설정 동기화 성능 요구사항 최종 확정

PRD의 설정 변경 이벤트 30초 이내 수렴 요구사항을
다음과 같이 최종 확정한다.

동기화 시작 시점
- 사용자가 원본 PC에서 동기화 대상 파일의
  수정 및 저장을 완료한 시점

동기화 종료 시점
- 다른 온라인 PC의 Worker가 변경된 파일을
  실제 대상 경로에 정상적으로 적용 완료한 시점

필수 요구사항
- 파일 저장 완료부터 대상 PC 적용 완료까지 30초 이내
- 사용자 수동 게시 작업 없이 자동 처리
- 정상적으로 연결된 온라인 Worker 기준
- 동일한 논리적 Revision 및 파일 내용 보장
- 기존 명세에서 정의한 충돌 상황은 별도 처리

서버에 게시된 시점을 동기화 시작 시점으로
변경하여 요구사항을 충족한 것으로 처리하지 마라.

파일 편집 시점부터 실제 반영까지의 전체 구간을
측정하고 개선한다.

기존 PRD의 30초 요구사항은 완화하지 않는다.

3. 현재 동기화 지연 원인 분석 및 개선

기존 실제 두 Mac 테스트 결과를 참고한다.

- 게시 이후 적용 5.4~16초
- 파일 편집 이후 적용 35.6초
- 파일 편집 이후 적용 37.2초
- 파일 편집 이후 적용 53.9초

현재 구현에서 발생하는 지연을 구간별로 분석한다.

- 파일 변경 감지
- 안정화 대기
- 중복 변경 처리
- 변경사항 비교
- Git Revision 생성
- 서버 게시
- Worker 변경 통지
- Worker 다운로드
- 검증 및 실제 파일 적용

다음 개선 방안을 기존 아키텍처와 비교하여 검토한다.

- Event-driven File Watcher
- 기존 Polling 주기 최적화
- Debounce 및 변경사항 병합
- Adaptive Polling
- 즉시 변경 통지
- 불필요한 대기 구간 제거
- 초기 동기화와 증분 동기화 최적화

특정 구현 방식을 무조건 적용하지 말고
현재 구조에 적합하고 유지보수 가능한 방법을 선택한다.

단순히 Polling 간격을 극단적으로 줄여
CPU, Disk I/O 및 Network 사용량이 급증하지 않도록 한다.

가능하다면 정상적인 일반 환경에서
5~10초 이내 동기화를 성능 최적화 목표로 삼는다.

5~10초는 권장 목표이며 필수 수용 기준은 30초다.

4. 기존 데이터 정합성 및 안전성 유지

성능 개선 과정에서 다음 기능을 반드시 보존한다.

- 파일 변경 유실 방지
- 부분 저장 파일의 잘못된 게시 방지
- 연속 저장 및 Atomic Save 처리
- 중복 이벤트 처리
- 동시 변경 Conflict 감지
- 사용자 로컬 변경사항 보존
- Secret 및 제외 대상 파일 정책
- Revision 정합성 검증
- Atomic Apply
- Rollback
- Offline 및 재접속 처리
- Replay 및 Fencing
- 인증서 및 mTLS 검증

속도 개선을 위해 기존 데이터 보호 및 검증 로직을
삭제하거나 약화하지 않는다.

5. 실제 두 Mac을 이용한 최종 성능 검증

현재 사용 가능한 두 물리 장비를 이용한다.

Mac 1
- MacBook Pro
- Control Plane 및 Worker A

Mac 2
- Mac mini
- Worker B
- (기존 SSH alias 활용: 이름은 옮기지 않았다)

다음 시나리오를 양방향으로 검증한다.

1. 단일 파일 생성
2. 기존 파일 수정
3. 파일 삭제
4. 파일 이름 변경
5. 여러 파일 동시 변경
6. 짧은 시간 내 연속 저장
7. Atomic Save 방식의 편집기 저장
8. 서로 다른 PC의 동시 변경 및 Conflict
9. Offline 이후 재접속
10. Worker 재시작 이후 동기화
11. gRPC 및 WSS 통신 환경

정상 온라인 동기화는 반복 측정하고 다음 값을 기록한다.

- 측정 횟수
- 최소 시간
- 평균 시간
- P95
- 최대 시간
- 30초 초과 횟수
- 성공률
- 데이터 정합성
- CPU 및 Memory 사용량

측정 장비 간 시계 오차도 고려한다.

정상 온라인 환경에서 30초 초과가 발생하면
원인을 분석하고 개선 후 재검증한다.

평균값만으로 통과 처리하지 않는다.
최초 실패 결과와 개선 결과를 모두 기록한다.

6. 구현 및 실제 Merge 승인

이번 동기화 성능 요구사항을 충족하기 위한
기존 아키텍처 범위 내의 변경을 승인한다.

- 동기화 로직 개선
- 변경 감지 방식 개선
- 기존 동기화 주기 및 대기 방식 개선
- Unit Test 및 Integration Test 추가
- 실제 두 Mac 간 테스트 수행
- 관련 명세 및 문서 정합성 갱신
- Commit 및 Push
- PR 생성
- 독립 리뷰 및 필수 CI 통과 후 실제 Merge

새로운 외부 의존성, 보안 정책 변경 또는
기존 승인 범위를 벗어나는 중요한 설계 결정은
기존 승인 정책을 따른다.

PR 생성 및 테스트 통과만으로 종료하지 않는다.

실제 main Merge와 통합 검증까지 완료한다.

7. P1 전체 최종 검증

동기화 개선 및 Merge 이후 최신 main을 기준으로
P1 Exit Criteria를 전체 점검한다.

- Worker Enrollment
- mTLS 및 인증서 자동 갱신
- Heartbeat
- gRPC 및 WSS Fallback
- 재접속 Replay
- Fencing
- 설정 동기화 30초 이내
- Conflict 처리
- Revision 및 Rollback
- Tenant Isolation
- Secret Exclusion
- Offline Recovery
- 감사 로그 및 무결성
- Backup 및 Restore
- Docker Compose 배포
- 실제 두 PC 연동 테스트
- 성능 및 메모리 측정
- 필수 테스트 및 독립 리뷰
- main CI 결과

기존에 유효한 검증 증거는 재사용하고
변경의 영향을 받는 검증은 다시 수행한다.

승인 전 추가 개선 제안은 P1 필수 수용 기준에
해당하지 않는 한 별도 Backlog로 유지한다.

불필요하게 P1의 개발 범위를 계속 확대하지 않는다.

미완료된 필수 요구사항은 누락하거나
임의로 완료 처리하지 않는다.

8. P1 Gate 보고서 작성 및 조건부 승인

다음 공식 Gate 보고서를 작성한다.

context/gates/P1_GATE.md

보고서에는 다음 내용을 포함한다.

- 전체 P1 Task 완료 현황
- 요구사항별 Acceptance Criteria 충족 여부
- 실제 테스트 결과 및 증거
- 실제 두 Mac 연동 결과
- 동기화 성능 개선 전후 비교
- 관련 PR 및 Merge Commit
- 독립 리뷰 결과
- 알려진 제한사항
- 잔여 위험 및 후속 Backlog
- P2 진입 가능 여부

프로젝트의 실제 상태를 기준으로 다음 문서를 갱신한다.

- ACTIVE_TASKS.yaml
- PROJECT_STATUS.md
- HANDOFF.md
- TRACEABILITY.csv
- 관련 ADR 및 명세

사용자로서 다음 조건부 승인을 명시한다.

P1의 모든 필수 Exit Criteria가 충족되고
필수 독립 리뷰 및 테스트가 통과하며
최신 main의 정상 동작이 확인되고
동기화 30초 요구사항이 검증된 경우에 한하여
P1 완료 및 P2 진입을 승인한다.

이 메시지를 조건부 사용자 승인 근거로 기록한다.

프로젝트 정책상 사전 조건부 승인이 인정되는 경우
동일한 승인을 다시 요청하지 않고 P2로 진행한다.

최종 Gate 보고서 작성 이후 별도의 사람 승인이
반드시 필요한 경우에는 보고서와 승인 대상만
한 번에 정리하여 요청한다.

승인 조건을 충족하지 못한 상태에서
임의로 P2에 진입하지 않는다.

9. P2 Multi-AI Runtime 개발 시작

P1 Gate 통과 및 승인 조건 충족 후
즉시 P2 개발을 시작한다.

다음 문서를 기준으로 진행한다.

- AGENTS.md
- CLAUDE.md
- docs/ROADMAP.md
- docs/TASK_CATALOG.md
- prompts/phases/P2.md
- ADR-005
- ADR-020
- 기존 확정 정책 Q1~Q30

P2의 주요 개발 범위는 다음과 같다.

- P2-001 Provider Adapter Contract 및 Fake Fixture
- P2-002 Claude Code Integration
- P2-003 Codex Integration
- P2-004 Antigravity CLI Integration
- P2-005 Automation, Plugin Quarantine 및 PTY

기존 ADR-005에 따라 세 번째 Provider는
Antigravity CLI를 기준으로 진행한다.

각 Provider에 대해 다음 항목을 실제로 검증한다.

1. 인증
2. 세션 관리
3. 작업 실행
4. 작업 중단
5. 결과 수집
6. 오류 처리
7. 사용량 및 비용 확인 범위
8. 자동화 지원 여부
9. 작업 인계 가능 범위

특정 AI Provider에 종속되지 않는 확장 가능한
Adapter Architecture를 유지한다.

기존 상용 AI 전용 정책을 준수한다.

Ollama, Hermes Agent 등 로컬 LLM을 추가하지 않는다.

승인되지 않은 유료 API 및 인증 방식 전환은 금지한다.

10. 기존 자율 개발 환경 유지

기존에 승인된 다음 개발 방식을 계속 적용한다.

- Development First
- Claude Code 중심의 개발 총괄
- Claude Code, Codex, Antigravity 활용
- MacBook Pro 및 Mac mini 병렬 개발
- 독립 Git Worktree
- Agent 상태 점검 및 장애 복구
- GitHub-hosted Runner
- 기존 독립 리뷰 정책
- Conflict 자동 해결
- 승인 범위 내 자동 Merge
- 미병합 PR 추적
- 작업 완료 후 다음 Task 자동 진행

이번 지시로 기존 개발 자동화를 수동 방식으로
전환하지 않는다.

운영 관리 작업이 실제 기능 개발을 지연시키지
않도록 유지한다.

11. 최종 실행 지시

지금 즉시 다음 순서로 진행하라.

1. PR #42 실제 Merge 및 main CI 확인
2. 파일 수정 시점 기준 동기화 성능 개선
3. 실제 Mac 두 대 반복 측정 및 검증
4. 개선 코드의 독립 리뷰 및 실제 Merge
5. P1 전체 Exit Criteria 검증
6. P1 Gate 보고서 작성
7. P1 완료 및 승인 조건 확인
8. P2 개발 진입
9. P2-001 실제 구현 시작
10. 기존 자율 개발 프로세스 지속

각 단계의 완료 사실과 주요 결과는 간략하게 보고하되,
보고 자체를 작업 종료 조건으로 삼지 않는다.

계획서 작성, 상태 점검, 문서 갱신 또는
Merge 완료만으로 작업을 종료하지 마라.

이번 지시의 최종 목표는 P1을 정상적으로 마무리하고
P2의 실제 제품 기능 개발을 시작하는 것이다.
```
