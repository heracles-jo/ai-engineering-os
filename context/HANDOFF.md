# 인계 — 2026-12-19, P1-001A 검토 대기

## 지금 상태
- main은 `fdd9383`(PR #10, P1-005B). 사용자가 merge했고 ADR-012는 승인되었다.
- **P1-001A** (Worker enrollment와 인증서): branch `agent/P1-001A-1`, worktree `.claude/worktrees/P1-001A-1`, base `fdd9383`. 구현과 검증이 끝났고 [PR #11](https://github.com/heracles-jo/ai-engineering-os/pull/11)이 열려 있다(CI 통과). **ADR-011(제안) 승인과 PR merge 승인을 기다린다.** merge는 사용자가 명시적으로 승인한 뒤에만 한다.
- **사용자에게 물을 것**: 구성원을 tenant에서 빼면 그 사람의 Worker를 폐기할 것인가. 지금은 거부만 하고 폐기하지 않는다(다시 넣으면 같은 인증서가 통한다). ADR-011 "승인받는 것" 8번.
- 사용자 결정 (2026-12-19, P1-001A): CA private key는 Control Plane host의 0600 파일(D5), Worker 인증서는 7일(D7), 구성원은 자기 Worker만 등록·폐기하고 owner·admin은 tenant의 모든 Worker를 폐기(D8).
- 사용자 결정 (2026-12-19, 이전): 역할 판단은 Go 코드로 하고 OPA는 P3, project 생성·수정은 owner·admin만, 구성원 관리는 DB 보호와 Go 함수까지. 로그인은 설정 code + passphrase, 인증 계약은 cookie 세션만, 두 번째 PC는 macOS가 있다, headless Linux의 Worker private key는 0600 파일 + 보호 수준 "약함" 보고(ADR-011에 적었다, 구현은 P1-001B). WSS fallback 시기(D3)는 묻지 않았고 POL-004대로 P1에 둔다.
- shell alias `claude --dangerously-skip-permissions`는 사용자가 직접 제거하기로 했다. 제거를 확인하면 threat model의 열린 위험 1번을 닫는다. 아직 확인하지 않았다.

## P1-001A (IN_REVIEW)
- 추가: `db/migrations/00004_worker_enrollment.sql`(workers, worker_enrollment_codes, worker_certificates, RLS), `internal/enrollment/`(`ca.go`: CA 파일·CSR·서명, `enrollment.go`: code 발급·등록·목록·폐기·`VerifyPeer`), `internal/controlplane/workers.go`(handler 4개), 테스트 파일들(`cmd/controlplane/main_test.go` 포함), `docs/adr/ADR-011.md`, `context/evidence/P1-001A/`.
- 수정: `cmd/controlplane/main.go`(`ca init`·`ca rotate`, `serve --ca-dir`/`AEOS_CA_DIR`), `internal/controlplane/router.go`·`auth.go`·`tenants.go`(route, 오류 mapping 401·409·429, cursor), `internal/authz/authz.go`(`worker.enroll`, `worker.manage`), `internal/tenant/service.go`(`Idempotent`·`LockRole` 공개), `api/openapi/openapi.yaml`(0.5.0, `workers` tag 구현), `api/contract_test.go`, `api/CONTRACTS.md`, `docs/security/THREAT_MODEL.md`(T-07, T-24, 열린 위험 14~18), `docs/runbooks/RECOVERY.md`(Worker CA), `docs/P1_PLAN.md`(D5·D7·D8), `evals/CASES.json`·`docs/TRACEABILITY.csv`(AT-004 PARTIAL).
- 실행한 검증과 결과 (log는 [증거](evidence/P1-001A/README.md)):
  - `mise exec -- make check` → exit 0. validator: 23 NOT_RUN, 6 PARTIAL, 1 PASSED.
  - `mise exec -- make test-integration` → exit 0 (PostgreSQL 18.7 container). `TZ=America/New_York`과 `-race`로도 exit 0.
  - `mise exec -- make contract-breaking` → exit 0.
  - `mise exec -- go test -race -count=1 ./internal/... ./api/... ./cmd/...` → exit 0.
  - 변형 검사: 1차 100개 중 89개 검출(8개는 compile되지 않는 변형, 1개는 결과가 같을 수밖에 없는 변형, **2개는 실제 테스트 공백**). 공백 2건에 테스트를 넣고 script를 고친 2차에서 99개 모두 검출.
  - 실제 binary smoke: `ca init` → migrate → serve → code 발급 → openssl로 만든 key·CSR로 등록 → 재사용·만료·key 재사용 거부 → 폐기 → `ca rotate` → 옛 인증서 유지. DB와 server log에 credential 0건.
  - CI run 50481690238 (commit `4fa2f7e`): Linux amd64 `make check`·`make test-integration`·`make contract-breaking` success(2분 4초), macOS arm64 `make go-check` success(41초).
  - reviewer agent(같은 세션, 독립 검토 아님): critical·high 없음, 결함 9건(medium 1)과 테스트 공백 9건. 결함 7건 수정, 공백 8건 추가, 나머지는 ADR-011의 한계로 기록. medium은 DB의 `interval '7 days'`가 서머타임 주간에 167시간이 되어 등록이 전부 실패하는 것이었다.
- 미검증·한계 (자세한 것은 ADR-011의 "한계" 20개):
  - **gateway가 없다.** `VerifyPeer`는 함수다. 폐기된 인증서의 접속 거부는 테스트가 띄운 mutual TLS 서버에서만 봤다. Worker binary는 등록하지 않는다. NAT·재연결은 손대지 않았다. 그래서 AT-004는 PARTIAL이다.
  - CA key는 암호화되지 않은 파일이다. 등록 요청은 TLS가 없으면 code가 노출된다(P1-006).
  - 구성원 제거는 Worker를 폐기하지 않는다. DB는 "자기 Worker만"을 지키지 않는다(Go 코드의 규칙).
  - 응답을 잃은 등록은 code와 key를 쓴다. 등록 endpoint에 요청 수 제한이 없다. 인증서 갱신이 없다.
  - `serve --ca-dir`의 정상 기동은 smoke로만 봤다. Linux에서 binary를 실행하지 않았다.
  - 독립 검토 없음.
- 비용: AI API 0.
- 실행 방법 (P1-005A의 실행 방법에 더해서):
  1. `bin/controlplane ca init --ca-dir <dir>` (한 번. `ca.pem`을 backup한다).
  2. `AEOS_DATABASE_URL=… bin/controlplane serve --ca-dir <dir>` (또는 `AEOS_CA_DIR`). 없으면 Worker 경로는 404다.
  3. 로그인한 구성원이 `POST /v1/workers/enrollment-codes {"name": "…"}` → code. Worker 쪽에서 P-256 key와 CSR을 만들어 `POST /v1/workers/enroll {"code": "…", "csr": "<PEM>"}`.

## 다음 task(P1-001B)를 시작할 때 알아야 할 것
- gateway는 TLS handshake의 `VerifyConnection`에서 `enrollment.Service.VerifyPeer(ctx, leaf)`를 부른다. `ClientCAs`는 `Authority.Pool()`. 예는 `TestRevokedCertificateCannotConnect`에 있다. `VerifyPeer`는 연결할 때만 확인하므로, 폐기 때 연결 중인 stream을 끊거나 주기적으로 다시 확인하는 것은 P1-001B가 만든다(ADR-011 한계 4번).
- Worker의 신원은 인증서의 URI SAN `urn:aeos:worker:<tenant>:<worker>` 하나다. `VerifyPeer`가 `Identity`로 돌려준다. stream의 message로 받은 tenant·worker ID를 믿지 않는다.
- 갱신은 새 key와 새 CSR이다. 같은 key는 409다(`worker_certificates.public_key_hash` UNIQUE). 갱신 endpoint는 mTLS로 인증한 Worker가 부르게 되므로 등록 code와 다른 경로다.
- Worker의 key 보관: macOS Keychain, headless Linux는 0600 파일 + 보호 수준 "약함" 보고(사용자 결정 C-3, ADR-011).
- 이 CA는 client 인증서만 보증한다. gateway의 server 인증서는 별개이고 아직 정해지지 않았다(Worker가 Control Plane을 확인하는 방법, ADR-011 한계 2번).
- 새 REST operation을 구현하면 그 tag를 `api/openapi/openapi.yaml`의 `x-implemented-tags`에 넣는다. 변경 operation은 `tenant.Idempotent`를 거친다(예외는 `api/contract_test.go`의 목록에 넣고 CONTRACTS.md에 이유를 적는다). 새 action은 `internal/authz`의 표에 넣는다.
- oasdiff는 응답 enum에 값을 더하는 것도 깨는 변경으로 본다(`api/CONTRACTS.md`).
- advisory lock 번호: 1001 idempotency, 1002 membership, 1003 enrollment code. 새 용도는 새 번호를 쓴다.
- DB의 기간 CHECK는 `interval 'N hours'`로 쓴다. `'N days'`는 세션 시간대의 달력 날짜다.
- 통합 테스트의 소유자 연결도 FORCE RLS를 받는다. 모든 행을 보려면 transaction 안에서 `ALTER TABLE … NO FORCE ROW LEVEL SECURITY` 뒤 rollback한다(`asOwner` helper).

## P1-005B (DONE)
- 추가: `db/migrations/00003_tenant_api.sql`(idempotency_keys, 마지막 owner trigger, membership은 역할 column만 UPDATE), `internal/authz/`(역할 표), `internal/tenant/service.go`(project·조직·idempotency), `internal/tenant/members.go`(역할 변경·제거), `internal/controlplane/tenants.go`(handler), `scripts/rest-breaking.sh`, `scripts/openapi_implemented.py`, 테스트 파일들, `docs/adr/ADR-012.md`, `context/evidence/P1-005B/`.
- 수정: `internal/identity/identity.go`(`SwitchTenant`), `internal/controlplane/router.go`·`auth.go`(route 6개, 오류 mapping, **401이 cookie를 지우지 않게 됨**), `cmd/controlplane/main.go`, `api/openapi/openapi.yaml`(0.4.0, `x-implemented-tags`), `api/contract_test.go`, `api/CONTRACTS.md`, `Makefile`·`ci.yml`(`contract-breaking`에 REST 검사), `internal/testdb/testdb.go`(`AddLocalUser`), `docs/security/THREAT_MODEL.md`, `evals/CASES.json`(AT-001·AT-019 증거 추가, 상태는 PARTIAL 그대로).
- 실행한 검증과 결과 (log는 [증거](evidence/P1-005B/README.md)):
  - `mise exec -- make check` → exit 0.
  - `mise exec -- make test-integration` → exit 0 (PostgreSQL 18.7 container). `TZ=UTC`와 `-race`로도 exit 0.
  - `mise exec -- make contract-breaking` → exit 0 (buf + oasdiff v1.46.0). 일부러 깬 계약은 검출.
  - `mise exec -- go test -race -count=1 ./internal/... ./api/...` → exit 0.
  - 변형 검사: 보호 조건을 하나씩 뺀 44개를 테스트가 모두 검출.
  - 실제 binary smoke: migrate → 첫 identity → project 생성·재전송·충돌 → 조직 생성 → 전환 → 격리 확인. server log에 비밀값 0건.
  - reviewer agent(같은 세션, 독립 검토 아님): critical·high 없음, 결함 5건과 의심 4건. 6건 수정, 나머지는 ADR-012의 한계로 기록.
  - 구현 중 테스트가 잡은 결함 1건: membership이 사라진 세션으로 tenant 전환이 가능했다. 고쳤다.
  - CI run 50467214768 (commit `9c869dc`): Linux amd64 `make check`·`make test-integration`·`make contract-breaking`(oasdiff 포함) success(2분 16초), macOS arm64 `make go-check` success(36초).
- 미검증·한계 (자세한 것은 ADR-012의 "한계" 15개):
  - DB는 역할을 판단하지 않는다. 애플리케이션 DB role로 임의 SQL을 실행하는 공격자가 구성원이면 역할을 올릴 수 있다.
  - 제품에 초대가 없어 조직의 구성원은 만든 사람 하나다. member 403은 테스트가 DB에 넣은 사용자로만 확인했다.
  - project 수정·삭제 API, 구성원 REST API 없음. 요청 수 제한 없음. idempotency 기록의 주기 청소 없음(P1-006).
  - 변경 중 membership 잠금(`FOR SHARE`)은 테스트가 없다. 브라우저와 Linux binary 실행은 확인하지 않았다.
  - 독립 검토 없음.
- 비용: AI API 0. CI의 `contract-breaking`이 `go run`으로 oasdiff를 받아 빌드하는 만큼 길어진다.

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
  - REST 호환성 자동 검사(oasdiff)를 넣지 않았다. P1-005B에서 넣었다.
  - 독립 검토 없음.
- 비용: AI API 0. CI는 통합 테스트가 늘어난 만큼 길어진다.
- 실행 방법:
  1. PostgreSQL에 소유자 role(로그인, `CREATEROLE`)과 database를 만든다.
  2. `AEOS_OWNER_DATABASE_URL=… bin/controlplane migrate`
  3. `aeos_app`에 속한 로그인 role을 만든다(`CREATE ROLE … LOGIN IN ROLE aeos_app`).
  4. `AEOS_DATABASE_URL=… bin/controlplane serve` (기본 `127.0.0.1:8080`)
  5. `AEOS_OWNER_DATABASE_URL=… bin/controlplane setup-code` → 출력된 code로 `POST /v1/auth/setup`.
  - 이 절차를 묶은 Compose와 `dev-up`은 아직 없다(P1-006).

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
