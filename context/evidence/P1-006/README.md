# P1-006 · Codex · 2026-12-21

agent/P1-006-1, .claude/worktrees/P1-006-1, #25 eedf860 위 구현 820a49f. [설계](../../../docs/adr/ADR-025.md), [운영 절차](../../../docs/runbooks/COMPOSE.md).

- `mise exec -- make test-compose check test-e2e contract-breaking supply-chain test-integration` 성공. macOS arm64에서 PostgreSQL 18.7, Compose 5.3.1, Linux arm64 Control Plane과 내장 화면, mTLS 네이티브 Worker 두 개, 브라우저 TLS·Secure cookie와 다른 포트 재기동 후 세션 유지, migration 직전 중단 후 재시도를 확인했다. 웹 74건, Chromium 15건, PostgreSQL 통합과 계약 호환성 통과. 최초 internal network만으로는 호스트가 접속하지 못했다. control의 별도 network와 loopback publish로 고쳤다.
- Syft CycloneDX에서 Go 33, npm 501개. OSV는 go.mod 34, pnpm 501개를 로컬 DB로 검사했다. OSV 및 govulncheck가 보고한 취약점 0건. Go 라이선스 Apache-2.0·BSD-3-Clause·MIT. go-licenses는 assembly를 분석하지 못한다. pnpm 목록에 LGPL-3.0-or-later(sharp libvips)와 MPL-2.0 등이 있다. 출시 전 검토해야 한다. 컨테이너 전체 스캔이 아니다. CI가 실행할 Linux amd64 검사는 아직 대기다.
- 새 문맥 reviewer review_006이 eedf860 대비 구현을 검토했다. 최초 FAIL. medium 5건(웹 설치 누락, 초기화 재시도, HTTPS, Git 경로에 비밀 생성, Worker의 동기화 경로 상속), low 2건(원격 Docker 접속 순서, 인증서 갱신)을 수정하고 같은 reviewer가 PASS로 닫았다. 호스트의 동기화 경로는 미설정이었다. 최종 경로 차단은 `scratch=$(mktemp -d) && AEOS_WORKER_SYNC_DIR="$scratch" mise exec -- python3 -I scripts/compose.py smoke && rmdir "$scratch"`로 빈 디렉터리 유지와 재기동·연결을 확인했다. git diff --check와 make docs-check, bash -n도 통과했다.
- 교차 공급자 리뷰는 BLOCKED(Claude Code 한도, ADR-020 C7). 최신 self-hosted CI, workflow·인증·비밀 처리의 사용자 승인 전 병합 금지. 실기 두 대 검증과 P1-GATE는 별도다.
