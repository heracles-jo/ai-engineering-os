# 상태
- 2026-12-19: 30개 정책 확정, 설계 패키지 v1.0 생성 단계.
- 2026-12-19: GitHub private 저장소 `ai-engineering-os` 생성. 기본 branch는 `main`(초기 `master`에서 변경).
- 2026-12-19: **P0-001 DONE**. 개발 환경과 공식 문서 재검증, [ADR-004](../docs/adr/ADR-004.md) 사용자 승인, [ADR-005](../docs/adr/ADR-005.md)(Gemini CLI → Antigravity CLI) 결정, [CLI capability matrix](../docs/CLI_CAPABILITY_MATRIX.md), [P0 계획](../docs/P0_PLAN.md). branch `agent/P0-001-1`을 PR로 `main`에 merge.
- 2026-12-19: toolchain 설치 — Homebrew로 mise 2026.12.12, mise로 Go 1.27.5·Node 26.15.1.
- 현재 P0 / IN_PROGRESS. 제품 코드, 실제 AI 연결, 실행 성능 검증 없음.
- 2026-12-19: **P0-002 DONE** ([PR #2](https://github.com/heracles-jo/ai-engineering-os/pull/2), main `ef0ca1d`, 사용자 merge). Go module과 control plane/worker 최소 binary, Next.js 16.5.3 scaffold, Makefile, CI. 제품 기능은 health/ready endpoint뿐이며 worker 실행은 disabled.
- 2026-12-19: PR merge는 task마다 사용자 명시 승인 후 진행하기로 결정.
- 2026-12-19: **P0-003 IN_REVIEW** ([PR #3](https://github.com/heracles-jo/ai-engineering-os/pull/3), CI 통과). tenant 최소 schema(users, tenants, memberships, projects, audit_log), RLS, DB role 분리, personal tenant 자동 생성, [ADR-006](../docs/adr/ADR-006.md)(제안 상태, 승인 필요). PostgreSQL 18.7 container 통합 테스트 통과. API 연결과 `/readyz`의 DB 검사는 아직 없다.
- 다음: ADR-006 승인과 P0-003 PR merge 승인 → P0-004 (계약 lint/compile, threat model) → P0 gate 보고.
