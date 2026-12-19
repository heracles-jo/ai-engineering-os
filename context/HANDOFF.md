# 인계 — 2026-12-19, P0-002 검토 대기

## P0-002 (IN_REVIEW)
- base `f552893`(main), branch `agent/P0-002-1`, worktree `.claude/worktrees/P0-002-1`, [PR #2](https://github.com/heracles-jo/ai-engineering-os/pull/2). merge는 사용자 지시 대기.
- 추가: `go.mod`/`go.sum`, `cmd/controlplane`(`version`, `serve`: `/healthz`·`/readyz`만, 기본 bind `127.0.0.1:8080`), `cmd/worker`(`version`, `run`은 P1까지 disabled 오류 반환), `internal/version`, `internal/controlplane`, `web/`(Next.js 16.5.3 공식 템플릿 `--empty`), `mise.toml`, `Makefile`, `.gitignore`, `.github/workflows/ci.yml`.
- 수정: `scripts/validate_bundle.py`(JSON 파싱을 `api`, `configs`, `context`, `evals`, `policies`로 한정. `web/node_modules`와 `pnpm-lock.yaml` 때문에 필요), `docs/adr/ADR-004.md`(구현 기록).
- 실행한 검증과 결과:
  - `mise exec -- make check` → exit 0. gofmt, `go vet`, `go test`(3 package ok), `go build`, `GOOS=linux GOARCH=amd64 go build`, `pnpm install --frozen-lockfile`, `pnpm lint`, `pnpm build`, validator PASS. 로그 `context/evidence/P0-002/make_check_local.txt`.
  - binary smoke: `version`, `/healthz` 200, `/readyz` 200, 미정의 경로 404, SIGTERM 정상 종료, `worker run` exit 1. 로그 `smoke_local.txt`.
  - CI run 50447495411: Linux amd64 `make check` success(51초), macOS arm64 `make go-check` success(28초). 요약 `ci_run.txt`.
- 미검증: Linux amd64에서의 binary 실행 smoke(CI는 test와 build까지), Windows, SBOM·취약점·라이선스 스캔, web의 테스트(아직 없음). `cmd/controlplane`에는 단위 테스트가 없다(smoke로만 확인).
- 비용: AI API 0. GitHub Actions는 run당 Linux 1분 + macOS 1분으로 계산된다(공식 요금표 기준 약 $0.07, Pro 포함분 $18/월에서 차감). macOS job은 pull request에서만 돈다.
- 실행 방법: `mise exec -- make check`. shell에 mise가 활성화되어 있으면 `make check`.

## P0-001 위치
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
PR #2 merge 후 P0-003 (tenant schema, RLS 통합 테스트). 새 worktree `agent/P0-003-1`에서 [P0 계획](../docs/P0_PLAN.md)의 범위와 수용 기준을 따른다. `postgres:18.7` image digest를 pull 시점에 기록하고, ID 형식 ADR은 번호 ADR-006을 쓴다.
