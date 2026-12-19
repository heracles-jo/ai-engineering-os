# 인계 — 2026-12-19, P1-005B 시작 전 결정 대기

## 지금 상태
- main은 `f64c08c`(PR #9, P1-005A). 사용자가 merge했고 ADR-010은 승인되었다. main CI 통과.
- **P1-005B** (tenant 범위 API와 역할 권한): branch `agent/P1-005B-1`, worktree `.claude/worktrees/P1-005B-1`, base `f64c08c`. 코드는 아직 없다. 이 branch의 첫 commit은 PR #9 merge 뒤에 남은 승인 기록이다.
- **사용자 결정 대기**: 역할 권한을 어디서 판단할지. 아키텍처와 ADR-004는 정책 엔진으로 OPA를 적고 있고(도입 시점 "P0-004 이후"), ADR-006은 tenant 안의 역할 권한을 "정책 계층(OPA)의 일"이라고 적었다. ADR-009(P1 의존성)에는 OPA가 없다. 2026-12-19 확인: OPA 최신은 v1.23.3(Apache-2.0)이고, `opa/v1/rego`를 내장하면 module 24개가 늘고 빈 program의 binary가 24.5 MiB다(지금 controlplane은 17.7 MiB).
- 사용자 결정 (2026-12-19, 이전): 로그인은 설정 code + passphrase, 인증 계약은 cookie 세션만, 두 번째 PC는 macOS가 있다, headless Linux의 Worker private key는 0600 파일 + 보호 수준 "약함" 보고(ADR-011에 적는다). WSS fallback 시기(D3)는 묻지 않았고 POL-004대로 P1에 둔다.
- shell alias `claude --dangerously-skip-permissions`는 사용자가 직접 제거하기로 했다. 제거를 확인하면 threat model의 열린 위험 1번을 닫는다. 아직 확인하지 않았다.

## P1-005A (DONE)
- 추가: `db/migrations/00002_local_identity.sql`, `internal/identity/`(passphrase, 설정 code, 로그인, 세션), `internal/controlplane/auth.go`, `internal/testdb/`(통합 테스트용 DB), 테스트 파일들, `docs/adr/ADR-010.md`, `context/evidence/P1-005A/`.
- 수정: `internal/controlplane/router.go`(`NewRouter(Options)`, `/v1` 구성, `/readyz`의 DB 검사, `CookiePolicy`), `cmd/controlplane/main.go`(`serve`가 DB를 요구, `migrate`, `setup-code`), `internal/tenant/tenant.go`(`WithSubject`, `Audit` 공개), `api/openapi/openapi.yaml`(0.3.0), `api/contract_test.go`, `api/CONTRACTS.md`, `go.mod`/`go.sum`(x/crypto v0.62.0, x/text v0.45.0 직접, x/sys 간접), threat model, P1 계획, ACTIVE_TASKS, `evals/CASES.json`(AT-019 증거 추가, 상태는 PARTIAL 그대로).
- 실행한 검증과 결과 (log는 [증거](evidence/P1-005A/README.md)):
  - `mise exec -- make check` → exit 0.
  - `mise exec -- make test-integration` → exit 0 (PostgreSQL 18.7 container).
  - `mise exec -- make contract-breaking` → exit 0.
  - `mise exec -- go test -race -count=1 ./internal/... ./api/...` → exit 0.
  - 변형 검사: 보안 조건을 하나씩 뺀 20개를 테스트가 모두 검출.
  - 실제 binary smoke: migrate → setup-code → 첫 identity → 세션 → 로그아웃 → 로그인 → 잠금 → reset → DB 중단. server log에 비밀값 0건.
  - reviewer agent(같은 세션, 독립 검토 아님)가 8건 지적. 6건 수정, 1건 일부 보강 + 한계 기록, 1건 남은 위험으로 기록.
- 미검증·한계 (자세한 것은 ADR-010의 "한계와 남은 위험"):
  - 애플리케이션 DB role로 임의 SQL을 실행하면 인증이 무너진다. RLS는 애플리케이션 실수를 막는 것이다.
  - TLS 없음. 웹 로그인 화면 없음(P1-004A). 브라우저에서 확인하지 않았다. Linux에서 binary를 실행하지 않았다.
  - reset과 겹친 로그인의 경합은 코드로만 확인했고 테스트가 없다.
  - IP별 제한 없음. login name을 아는 사람이 그 이름을 잠글 수 있다.
  - REST 호환성 자동 검사(oasdiff)를 넣지 않았다. P1-005B에서 넣는다.
  - 독립 검토 없음.
- 비용: AI API 0. CI는 통합 테스트가 늘어난 만큼 길어진다.
- 실행 방법:
  1. PostgreSQL에 소유자 role(로그인, `CREATEROLE`)과 database를 만든다.
  2. `AEOS_OWNER_DATABASE_URL=… bin/controlplane migrate`
  3. `aeos_app`에 속한 로그인 role을 만든다(`CREATE ROLE … LOGIN IN ROLE aeos_app`).
  4. `AEOS_DATABASE_URL=… bin/controlplane serve` (기본 `127.0.0.1:8080`)
  5. `AEOS_OWNER_DATABASE_URL=… bin/controlplane setup-code` → 출력된 code로 `POST /v1/auth/setup`.
  - 이 절차를 묶은 Compose와 `dev-up`은 아직 없다(P1-006).

## P1-005B를 시작할 때 알아야 할 것
- 세션은 tenant 하나에 묶여 있다(`identity.Principal.Scope()`). handler는 `requireSession`이 context에 넣은 principal에서 scope를 얻는다. 요청 값으로 scope를 만들지 않는다.
- `/v1`의 catch-all은 세션 group 안에 있다. 새 route는 그 group에 넣는다. `internal/controlplane/contract_test.go`의 `TestRoutesMatchTheContract`가 "계약의 `auth` tag = 구현됨"으로 가정하므로, 다른 tag의 operation을 구현하면 그 테스트의 구분 기준을 바꿔야 한다.
- 계약 테스트의 `Idempotency-Key` 예외는 세션 operation 셋뿐이다. tenant 전환(`PUT /v1/session/tenant`)을 넣을 때 예외에 넣을지 정해야 한다.
- 역할 권한은 DB가 판단하지 않는다(ADR-006 한계). 애플리케이션 계층에서 막고 테스트로 고정한다.

## P0 gate (승인됨)
- 보고서: [context/gates/P0_GATE.md](gates/P0_GATE.md). branch `agent/P0-GATE-1`, worktree `.claude/worktrees/P0-GATE-1`. 문서와 context만 바꾼다(코드 변경 없음).
- 이 branch에 함께 실은 것: PR #4 merge 뒤에 남은 승인 기록(ADR-007 상태 "승인", P0-004 DONE).
- main `19b6285` 상태에서 `mise exec -- make check`와 `mise exec -- make test-integration`을 다시 실행해 exit 0을 확인했다. 로그 `context/evidence/P0-GATE/full_check_main.txt`.
- 사용자가 2026-12-19에 승인했다. 보고서의 "P1로 넘기는 항목"은 [P1 계획](../docs/P1_PLAN.md)의 task에 배치했다.
- 보고서의 결정 사항 세 가지(gate 승인, 수용시험 상태 기록 방식, shell alias)는 모두 답을 받았다. 위 "지금 상태" 참조.

## P0-004 (DONE)
- base `084e98f`(main), branch `agent/P0-004-1`, worktree `.claude/worktrees/P0-004-1`, [PR #4](https://github.com/heracles-jo/ai-engineering-os/pull/4). 사용자가 [ADR-007](../docs/adr/ADR-007.md)을 승인하고 merge했다(2026-12-19, main `19b6285`).
- 추가: `buf.yaml`, `vacuum-ruleset.yaml`, `api/contract_test.go`, `docs/adr/ADR-007.md`, `docs/security/THREAT_MODEL.md`.
- 수정: `api/openapi/openapi.yaml`(0.2.0: typed list 7개와 `Decision`, 오류·parameter를 `components`로, tag와 설명), `api/protobuf/worker.proto` → `api/protobuf/engineering/worker/v1/worker.proto`(경로, `go_package`, 주석. 필드는 그대로), `api/CONTRACTS.md`(버전·호환성 규칙), `mise.toml`(buf 1.76.0, vacuum 0.43.2), `go.mod`/`go.sum`(jsonschema v6.0.3), `Makefile`(`contract-check`, `contract-breaking`, `check`에 포함), `.github/workflows/ci.yml`(pull request에서 `make contract-breaking`, Linux job `fetch-depth: 0`).
- 실행한 검증과 결과 (로그는 `context/evidence/P0-004/`):
  - `mise exec -- make contract-check` → exit 0. buf format·lint·build, vacuum lint(권장 규칙 57개, 경고 0), Go 계약 테스트.
  - `mise exec -- make contract-breaking` → exit 0. 필드 번호·타입을 바꾼 변형은 exit 100으로 검출.
  - 변형 검사: 계약 규칙을 하나씩 어긴 변형을 Go 테스트가 모두 검출(`mutation_check.txt`).
  - `mise exec -- make check`, `mise exec -- make test-integration` → exit 0.
  - CI run 50451570165: Linux amd64 `make check`·`make test-integration`·`make contract-breaking` success(job 87초), macOS arm64 `make go-check` success(39초).
- 미검증·한계: 계약을 구현한 서버가 없어 계약과 구현의 일치는 검증하지 않았다. REST 호환성 자동 검사 없음. event의 type별 `data` schema, WSS fallback, WS terminal 계약 없음. threat model의 통제 대부분은 계획 상태다(표의 상태 열 참고). 독립 reviewer 검토 없음.
- 비용: AI API 0. CI는 Linux job에 buf·vacuum 설치와 검사 시간이 더해진다.
- 실행 방법: `mise install` 후 `mise exec -- make contract-check`.
- 이 branch의 첫 commit(`P0-003: mark ADR-006 approved and task done`)은 PR #3 merge 직후에 push되어 main에 빠진 승인 기록을 옮겨 실은 것이다.

## 다음: P0 gate 보고
- P0-001–P0-004 증거를 모아 gate 항목별(공식 docs recheck, ADR dependency matrix, Go fmt/vet/test + web build, policy trace validator, RLS integration, bootstrap threat model)로 보고한다. 통과 못한 항목은 BLOCKED/FAILED로 남긴다. P1은 사람 승인 전 착수하지 않는다.

## P0-003 (DONE)
- base `ef0ca1d`(main), branch `agent/P0-003-1`, worktree `.claude/worktrees/P0-003-1`, [PR #3](https://github.com/heracles-jo/ai-engineering-os/pull/3). 사용자가 [ADR-006](../docs/adr/ADR-006.md)과 merge를 명시 승인했다(2026-12-19). merge commit은 `git log main`에서 확인한다.
- 추가: `db/migrations/00001_tenant_core.sql`(users, tenants, memberships, projects, audit_log, RLS 정책, `aeos_app` role과 grant), `db/migrations/migrations.go`(goose embed, `Up`), `internal/tenant`(`InScope`, `EnsurePersonalTenant`, `CreateOrganization`, `AddMember`), 통합 테스트 2개 파일, `scripts/test-integration.sh`, `docs/adr/ADR-006.md`.
- 수정: `go.mod`/`go.sum`(pgx v5.13.0, goose v3.30.2), `Makefile`(`test-integration`, Go 대상에 `db` 추가), `.github/workflows/ci.yml`(Linux job에 `make test-integration`).
- 실행한 검증과 결과 (로그는 `context/evidence/P0-003/`):
  - `mise exec -- make test-integration` → exit 0. `postgres:18.7@sha256:3eab16bc…9ac9` container, 애플리케이션 role(비소유자, superuser 아님, `BYPASSRLS` 없음)로 접속. 교차 tenant 읽기·쓰기·수정·삭제 거부, 문맥 없는 접근 0행, 위조 tenant 문맥 거부, 조직 활성화 후 개인 데이터 비노출, audit log 수정·삭제 거부, 신원 column 수정 거부, 소유자도 문맥 없이 0행, migration up → down → up.
  - 변형 검사: 정책을 하나씩 약화시킨 7건 모두 테스트가 실패로 검출(`mutation_check.txt`). 검사 스크립트는 저장소에 넣지 않았다.
  - `mise exec -- make check` → exit 0.
  - CI run 50449460588: Linux amd64 `make check`와 `make test-integration` success(job 96초), macOS arm64 `make go-check` success(32초).
- 미검증·한계: tenant 안의 역할 권한은 DB가 판단하지 않는다(구성원이면 membership 역할 변경 가능, 정책 계층에서 막아야 함). 구성원이 0명이 된 tenant는 tenant ID를 아는 사용자가 첫 구성원이 될 수 있다. API·인증 연결 없음(문맥을 인증 claim에서 유도하는 코드는 아직 없다). 백업 복원(AT-026의 나머지) 미실시. 동시 요청에서의 `EnsurePersonalTenant` 경합은 테스트하지 않았다(unique 제약으로 한쪽이 오류를 받는다). 독립 reviewer 검토 없음.
- 비용: AI API 0. CI Linux job이 통합 테스트 25초만큼 길어져 2분으로 계산된다(run당 Linux 2분 + macOS 1분).
- 실행 방법: Docker를 켠 상태에서 `mise exec -- make test-integration`.

## P0-002 (DONE)
- base `f552893`(main), branch `agent/P0-002-1`, [PR #2](https://github.com/heracles-jo/ai-engineering-os/pull/2), 사용자가 merge(main `ef0ca1d`).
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
