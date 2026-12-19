# P0 구현 계획 — Architecture & Foundation

- 작성: 2026-12-19, task P0-001 산출물. 기준: [P0 prompt](../prompts/phases/P0.md), [로드맵](ROADMAP.md), [ADR-004](adr/ADR-004.md).
- 원칙: task 하나씩 순차 진행, 각 task는 별도 worktree `agent/<task-id>-<attempt>`, 수용 기준 미통과 시 완료 처리 금지, P1 자동 진입 금지.
- 기계 판독용 상태는 [ACTIVE_TASKS](../context/ACTIVE_TASKS.yaml)가 원본이다. 이 문서는 근거와 순서를 설명한다.

## Gate 항목과 담당 task

| P0 Gate 항목 | 담당 | 증거 형태 |
|---|---|---|
| 공식 docs recheck | P0-001 | [SOURCE_VALIDATION 재검증 표](SOURCE_VALIDATION.md), [증거](../context/evidence/P0-001/README.md) |
| ADR exact dependency matrix | P0-001 | ADR-004 (사용자 승인 필요) |
| Go fmt/vet/test + web build | P0-002 | 실행 로그, CI run |
| policy trace validator | P0-002 | `scripts/validate_bundle.py`를 `make docs-check`와 CI에 연결 |
| RLS integration | P0-003 | 교차 tenant 거부 통합 테스트 로그 |
| bootstrap threat model | P0-004 | threat model 문서 + 계약 lint/compile 로그 |

## Task

### P0-001 공식 release/auth/license 검증 및 exact version ADR — 완료 (2026-12-19 사용자 승인)
- REQ-005, REQ-022, REQ-028. 해당 AT(AT-005, AT-022, AT-028)는 제품 코드가 필요해 이 task에서 실행하지 않는다.
- 산출물: ADR-004, [CLI capability matrix](CLI_CAPABILITY_MATRIX.md), 증거 디렉터리, SOURCE_VALIDATION 재검증, 이 계획.
- 수용 기준 "버전/라이선스/CLI capability matrix 및 미지원 flag 기록": 기록 완료. ADR-004 승인은 사람 gate.
- 비용: AI API 0, 유료 서비스 0.

### P0-002 Go/Next repository 초기화 및 CI
- 선행: ADR-004 승인, Go·Node 설치 승인. REQ-028, REQ-030 · AT-028(빌드·smoke 부분), AT-030.
- 범위: `go.mod`(go 1.27 / toolchain 1.27.5), `cmd/controlplane`·`cmd/worker` 최소 binary(`version`, health만. 그 외 기능은 명시적 disabled), 실제 쓰는 `internal/` package만, `web/` Next.js 16.5.3 최소 앱, `Makefile`(fmt, vet, test, web-build, docs-check), `.gitignore`, `.node-version`, CI workflow.
- 수용: `gofmt -l` 무출력, `go vet ./...`, `go test ./...`, `pnpm build` 실제 통과. `GOOS=linux GOARCH=amd64 go build` 통과. validator PASS.
- 예상 파일: `go.mod`, `go.sum`, `cmd/**`, `internal/version/**`, `web/**`, `Makefile`, `.github/workflows/ci.yml`, `.gitignore`.
- 비용/승인: AI API 0. private 저장소의 GitHub Actions 사용량이 발생하며 macOS runner는 Linux보다 비싸게 계산된다. 정확한 한도·배수는 task 시작 시 공식 문서로 확인하고 runner 구성을 승인받는다.
- 위험: Node 26·TypeScript 5.9·Next 16.5.3 조합의 실제 빌드, Linux amd64 실기 부재.

### P0-003 Tenant/schema/security boundary integration
- 선행: P0-002. REQ-001, REQ-019, REQ-026 · AT-001, AT-026(접근 테스트 부분), AT-019(교차 tenant 부분).
- 범위: goose migration으로 tenants, users, memberships, projects, audit 최소 스키마. 모든 scoped table에 `tenant_id` 복합 키와 RLS policy. DB role 분리: migration 소유자와 application role(비소유자, `NOSUPERUSER`, `NOBYPASSRLS`). 개인 기본 tenant 자동 생성. ID 형식(UUID 대 ULID) ADR.
- 설계 입력(공식 문서 재확인): 정책이 없는 RLS 활성 table은 default-deny. table 소유자는 `FORCE ROW LEVEL SECURITY` 없이는 RLS를 우회하고, superuser와 `BYPASSRLS` role은 항상 우회한다. 따라서 application은 소유자가 아닌 role로 접속해야 하고 테스트도 그 role로 수행한다.
- 수용: PostgreSQL 18.7 container에서 tenant A 세션이 tenant B 행을 읽기·쓰기·수정·삭제 모두 못함을 통합 테스트로 증명. tenant context 미설정 시 0행. image digest 기록.
- 비용: 0. Docker 필요.

### P0-004 Versioned API/events/worker contracts 및 threat model
- 선행: P0-002. REQ-019, REQ-030 · AT-030, AT-019(위협 식별 부분). TASK_CATALOG와 P0 prompt에는 있으나 기존 ACTIVE_TASKS에 빠져 있어 추가했다.
- 범위: OpenAPI lint, protobuf compile(도구는 buf 또는 protoc 중 결정), event JSON schema 검증, 계약 버전 필드와 호환성 규칙, `make contract-check`. bootstrap threat model(신뢰 경계, 자산, tenant 격리, credential 경로, prompt injection, Worker 연결).
- 수용: 세 계약의 lint/compile 실제 통과, threat model이 POL-019 수용 기준의 각 거부 사례에 대응.
- 비용: 0.

### P0 Gate 검토
- 위 증거를 모아 사람에게 보고. 통과 못한 항목은 BLOCKED/FAILED로 남긴다. 승인 전 P1 착수 금지.

## 순서와 의존성
`P0-001 → (승인) → P0-002 → P0-003 → P0-004 → Gate`. P0-003과 P0-004는 서로 독립이지만 한 번에 하나만 수행한다.

## P0에서 하지 않는 것
live AI 호출, CLI 로그인 테스트, Temporal/NATS/Neo4j/Qdrant/Redis 도입, Worker 연결·mTLS, 배포, 제품 기능 UI.
