# P1-004B 검증 · 2026-12-21

Codex, agent/P1-004B-1, .claude/worktrees/P1-004B-1. #24 위에서 [ADR-024](../../../docs/adr/ADR-024.md)를 적용했다. AT-019와 AT-024는 PARTIAL이다. P3 판단·평가 연결과 provider 전송 통제는 확인하지 않았다.

## 검증 범위

- `mise exec -- scripts/test-integration.sh -run 'TestDatabaseGuardsWorkers|TestRolesAndTablesAreHardened|TestOppositeTenantSwitches|TestAFetchThatFailsIsTriedAgain|TestTraceBoundary|TestAudit|TestUpDownUp|TestWorkerConnectsThroughTheGateway'` 통과. 격리한 PostgreSQL 18.7에서 기존 감사 행 이관, 동시 추가·양방향 tenant 전환, RLS와 앱 권한, 행 변경 후 내보내기 거부, 등록 API와 실제 Worker stream의 trace를 검사했다. 오류·요청 fixture가 span과 로그로 유출되는지도 확인했다.
- 처음에는 Worker 재연결 때 첫 로그를 잃어 trace 대조가 실패했다. 첫 실행 로그를 재연결 전에 읽도록 수정했다. 원문 대신 제한된 오류 분류를 남기고 기존 시험이 요구한 안전한 분류를 복구했다. 신규 DB 열·테이블을 구조 검사에 추가하고 앱의 변경 거부를 검사했다. CLI의 잘못된 입력은 Cobra 오류만 내도록 시험의 기대값을 바로잡았다.
- 초기 fmt 실패는 gofmt로 해결했다. web-dist를 다시 만드는 동안 다른 빌드의 embed 입력이 없어지는 경우가 있어 전체 검증은 순차 실행한다.

## 리뷰

- Codex 새 문맥 review_b가 b6e1926 대비 구현 diff를 검토했다. 중간 2건(상호 전환의 감사 잠금 순서, Worker 동기화 오류 원문), 낮음 2건(인증서 거절 분류, 부모 span 검증)을 제기했다. 수정 후 같은 reviewer가 4건을 모두 닫았다. #24의 이후 변경 9007a00은 #21 SSE 시험과 그 증거뿐이다.
- 타 공급자 검토는 Claude Code 한도와 ADR-020 C7으로 BLOCKED다. 새 문맥 리뷰로 대체하지 않는다. DB·인증·민감 데이터 처리 변경은 사용자 명시 승인 대상이다. CI와 승인 전에 merge하지 않는다.
- 최종 9007a00 대비 구현 3a77810. review_b가 추가한 low 1건(잘못된 하위 명령 시험이 UUID 부재로 실패할 수 있음)은 유효한 ID와 오류 종류를 확인하도록 수정했다. reviewer가 3a77810에서 닫았다.
- `mise exec -- make check contract-breaking test-e2e test-integration` 성공. 웹 74건, Chromium 15건, 실제 PostgreSQL 18.7, Go 단위·통합, Linux 빌드, 계약 호환성 검사 통과. 전체 검사 중 CLI 시험만 위와 같이 강화했고 `mise exec -- go test ./cmd/controlplane`로 최종 확인했다. docs-check와 git diff --check도 통과했다. 실제 DB를 연결한 audit CLI 성공 경로는 Export 함수 수준까지 확인했다.
