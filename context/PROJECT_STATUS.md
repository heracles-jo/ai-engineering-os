# 상태
- 2026-12-19: 30개 정책 확정, 설계 패키지 v1.0 생성 단계.
- 2026-12-19: GitHub private 저장소 `ai-engineering-os` 생성. 기본 branch는 `main`(초기 `master`에서 변경).
- 2026-12-19: **P0-001 DONE**. 개발 환경과 공식 문서 재검증, [ADR-004](../docs/adr/ADR-004.md) 사용자 승인, [ADR-005](../docs/adr/ADR-005.md)(Gemini CLI → Antigravity CLI) 결정, [CLI capability matrix](../docs/CLI_CAPABILITY_MATRIX.md), [P0 계획](../docs/P0_PLAN.md). branch `agent/P0-001-1`을 PR로 `main`에 merge.
- 2026-12-19: toolchain 설치 — Homebrew로 mise 2026.12.12, mise로 Go 1.27.5·Node 26.15.1.
- 현재 P0 / IN_PROGRESS. 제품 코드, 실제 AI 연결, 실행 성능 검증 없음.
- 2026-12-19: **P0-002 IN_REVIEW** ([PR #2](https://github.com/heracles-jo/ai-engineering-os/pull/2)). Go module과 control plane/worker 최소 binary, Next.js 16.5.3 scaffold, Makefile, CI. 로컬 `make check`와 CI(Linux amd64, macOS arm64) 통과. 제품 기능은 health/ready endpoint뿐이며 worker 실행은 disabled.
- 다음: PR #2 merge 후 P0-003 (tenant schema와 RLS 통합 테스트).
