# P1-004E 검증 기록

2026-12-21, Codex, macOS arm64. base `agent/P1-004D-1` / `c6a5392`. AT-008·AT-023은 PARTIAL이다. 실제 두 PC, P2 adapter와 P3 승인·중단 UI는 이 검증 범위 밖이다.

- `mise exec -- scripts/test-integration.sh -run '^TestRevisionFiles$'` 통과. 실제 PostgreSQL 18.7, git과 gitleaks 사용. 개인·공용, 다른 tenant, 다른 구성원, 잘못된 scope와 과거 revision을 검사했다.
- `mise exec -- make contract-check`의 첫 vacuum 검사에서 새 응답 스키마 설명 누락 2건을 발견했다. 보완 후 재검사 성공. `make contract-breaking`은 origin/main 대비 호환성 위반 없음.
- Chromium에서 실제 Git 번들 두 개를 게시했다. SSE로 변경을 읽고 파일 차이 확인, 취소, 다른 탭의 세션 알림, 재확인, 실제 rollbackConfig로 #3 생성과 restoresSeq=1을 확인했다. Worker 충돌 표시는 실제 Worker 목록에 합성한 충돌 보고를 붙여 경로·삭제·해시와 공용 범위 전환을 검사했다. 실제 두 PC 충돌 시험과 구분한다.
- Codex 새 문맥 검토 1차 FAIL. high 1건은 세션 전환 중 옛 확인이 다른 사용자로 실행될 위험이다. 비차단 확인과 서버의 사용자 일치 사전 조건을 추가했다. medium 2건은 페이지 갱신 시 명시적 선택을 보존하고 복원 중 범위 전환을 잠가 수정했다. low 1건은 PC에서 충돌을 해소하는 명령과 파일 덮어쓰기 안내를 수정했다.
- 교차 공급자 리뷰 BLOCKED. Claude Code 사용량 소진과 ADR-020 C7을 따른다. 같은 공급자의 새 문맥 검토는 첫 리뷰어를 대체하지 않는다.
- 2차 PASS(기준 c6a5392 대비 제품 diff, 신규 파일 포함). 이전 4건 모두 닫힘. 새 low 1건은 SSE 재접속으로 확인이 만료될 때 알림을 표시하도록 보완했다. 검토자는 검증을 직접 실행하지 않았다.
- `mise exec -- make check` 통과(웹 74건, Go 테스트와 빌드, Linux 교차 빌드, 계약·문서 검사). `mise exec -- make contract-check contract-breaking test-integration` 통과. `mise exec -- make test-e2e` Chromium 15건 통과. 통합 시험은 최종 세션 확인 보완 이전에 시작했으며 최신 변경은 별도 재검증한다.
