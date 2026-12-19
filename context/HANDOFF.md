# 인계 — 2026-12-19, P0-001 완료

## 위치
- base commit `21cb083e216ad0af61cd2ebb7690a6a2cc14b652`. 기본 branch를 `master`에서 `main`으로 변경했다.
- 작업 branch `agent/P0-001-1`(worktree `.claude/worktrees/P0-001-1`)을 PR로 `main`에 merge. merge commit은 `git log main`에서 확인한다.
- main checkout의 `.git/info/exclude`에 `.claude/worktrees/` 한 줄을 추가했다(로컬 전용, 추적되지 않음).

## 한 일 (P0-001, DONE)
- 개발 환경 읽기 전용 점검, 공식 release·라이선스 레지스트리 조회, 공급자 정책 문서 원문 대조.
- 신규: `docs/adr/ADR-004.md`(승인), `docs/adr/ADR-005.md`(사용자 결정), `docs/CLI_CAPABILITY_MATRIX.md`, `docs/P0_PLAN.md`, `context/evidence/P0-001/`.
- 수정: `docs/SOURCE_VALIDATION.md`, `docs/TASK_CATALOG.md`(P2-004), `context/ACTIVE_TASKS.yaml`, `context/PROJECT_STATUS.md`, `VALIDATION.md`, 이 파일.
- 변경하지 않음: 정책, PRD, 명세, API 계약, `docs/TRACEABILITY.csv`, `evals/CASES.json`(수용시험 미실행, 전부 NOT_RUN).

## 사용자 결정 (2026-12-19)
1. ADR-004를 제안 그대로 승인: Go 1.27.5, Node 26.15.1, pnpm 12.30.1, PostgreSQL 18.7, Next 16.5.3, TypeScript 5.9.3.
2. 설치 방식: Homebrew로 mise, mise로 Go·Node. 설치 완료.
3. Gemini CLI는 Antigravity CLI로 대체(ADR-005). 공식 문서 검증은 P2-004 선행 조건.
4. 기본 branch `main`, 이 branch는 commit → PR → merge.

## Toolchain 사용법
- `mise exec go@1.27.5 -- go version` → `go version go1.27.5 darwin/arm64`, `mise exec node@26.15.1 -- node --version` → `v26.15.1` (2026-12-19 확인).
- shell 활성화(`mise activate`)와 사용자 dotfile 수정은 하지 않았다. P0-002에서 저장소에 `mise.toml`을 추가해 버전을 고정한다.
- PATH의 기본 `node`는 여전히 Hermes 번들(v22.22.3)이다. 프로젝트 명령은 반드시 mise 경유로 실행한다.

## 검증 결과
- `python3 scripts/validate_bundle.py`: 변경 전후 PASS. 신규·수정 Markdown 로컬 링크 검사: 깨진 링크 0.
- 제품 빌드·테스트: 해당 없음. AT-001–AT-030 미실행.
- 독립 reviewer 검토 없음. merge는 사용자 지시에 따른 것이며 자체 검증만 거쳤다.

## 미해결 / 위험
- shell alias `claude --dangerously-skip-permissions`가 프로젝트 정책과 충돌한다(사용자 판단 대기).
- 인프라 문서 인용 일부와 Gemini 문서 3건은 조사 에이전트 보고에 의존(증거 README 4절). SOURCE_VALIDATION S13, S15, S19, S23, S29, S30 미재검증.
- SBOM·취약점·전이 라이선스 스캔 미실시. Linux amd64 실기 없음. `postgres:18.7` digest는 P0-003에서 고정.
- P2 설계 입력: Codex app-server 인증은 상용·hosted 서비스에 불허, `~/.codex/auth.json`은 동기화 제외 대상, Antigravity CLI 정책 미검증.

## 다음 task
P0-002 (Go/Next repository 초기화 및 CI). 새 worktree `agent/P0-002-1`에서 [P0 계획](../docs/P0_PLAN.md)의 범위와 수용 기준을 따른다. CI workflow를 추가하기 전에 GitHub Actions 과금 조건을 공식 문서로 확인하고 runner 구성을 승인받는다.
