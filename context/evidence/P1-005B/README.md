# P1-005B 증거

- Task: P1-005B tenant 범위 API와 역할 권한 · 결정: [ADR-012](../../../docs/adr/ADR-012.md) (제안) · 날짜: 2026-12-19
- 환경: macOS arm64, Go 1.27.5, PostgreSQL 18.7 (digest 고정 container), oasdiff v1.46.0
- 모든 검증은 구현한 같은 세션이 했다. **독립 검증이 아니다.**

## 수용 기준과 증거
| 기준 | 증명한 테스트 | 계층 |
|---|---|---|
| 남의 tenant resource는 404 | `TestTenantsAndProjectsOverHTTP` (bob이 alice의 project와 tenant를 조회·전환 → 404), `TestProjectsAreScopedToTheTenant` (위조한 범위 6가지), `TestGetProject` | HTTP + DB, service + DB, handler |
| 역할 없는 변경은 403 | `TestTenantsAndProjectsOverHTTP` (member의 `POST /v1/projects` → 403, admin이 되면 같은 세션으로 201), `TestServiceChecksTheRole`, `TestRolesGateProjectMutations`, `TestRolePolicy`, `TestMemberManagementFollowsTheRolePolicy` | HTTP + DB, service + DB, handler, 표 |
| 마지막 owner 제거 거부 | `TestLastOwnerIsProtected` (Go 함수, 애플리케이션 role의 SQL, table 소유자의 SQL, 한 문장으로 전원 삭제, owner 둘을 한 문장으로), `TestOwnersCannotRemoveEachOtherAtOnce`, `TestTriggerSerialisesOwnerRemoval`, `TestFirstMemberMustBeTheOwner`, smoke 5번(superuser의 DELETE도 거부) | DB |
| 같은 Idempotency-Key, 다른 body는 409 | `TestMutationsAreIdempotent` (재전송, 다른 body, 범위 4가지, 실패는 기록 없음, 변조 불가, 만료, 청소), `TestConcurrentRequestsWithOneKeyRunOnce`, `TestTenantsAndProjectsOverHTTP`, `TestCreateProjectPassesTheMutation` | service + DB, HTTP + DB, handler |
| tenant 전환은 membership이 있을 때만 | `TestSwitchTenant` (identity: 남의 personal·조직·없는 tenant·zero ID 거부, 세션 교체, 만료 유지, 죽은 세션, membership 재확인, suspended), `TestSwitchTenant` (handler), `TestTenantsAndProjectsOverHTTP` | service + DB, handler, HTTP + DB |
| AT-001: 조직 활성화 뒤 개인 데이터 비노출 (API 경로) | `TestTenantsAndProjectsOverHTTP` (조직으로 전환하면 개인 project가 목록에 없고 ID로도 404, 돌아오면 다시 보임), `TestOrganizationThroughTheService`, smoke 4번 | HTTP + DB |

두 번째 사용자(bob)는 제품 경로로 만들 수 없어서(초대 없음) 테스트가 DB에 넣는다(`testdb.AddLocalUser`). bob은 실제 로그인 API로 로그인한다.

## 실행한 명령과 결과
| 명령 | 결과 | 출력 |
|---|---|---|
| `mise exec -- make check` | exit 0 | [make_check_local.txt](make_check_local.txt) |
| `mise exec -- make test-integration` | exit 0 | [test_integration_local.txt](test_integration_local.txt) |
| `TZ=UTC mise exec -- make test-integration` | exit 0 (출력은 보관하지 않았다) | — |
| `mise exec -- env GO=go scripts/test-integration.sh -race` | exit 0 | [race_integration_local.txt](race_integration_local.txt) |
| `mise exec -- go test -race -count=1 ./internal/... ./api/...` | exit 0 | [race_local.txt](race_local.txt) |
| `mise exec -- make contract-breaking` (base `origin/main`) | exit 0, 깨는 변경 없음 | [contract_breaking_local.txt](contract_breaking_local.txt) |
| REST 호환성 검사가 깨는 변경을 잡는지 (base를 이 branch의 commit `dd748be`로 두고 계약을 일부러 바꾼 9가지) | 깨는 변경 5개 거부, 허용되는 변경 3개와 변경 없음 1개 통과 | [contract_breaking_trial.txt](contract_breaking_trial.txt) |
| 변형 검사 (보호 조건을 하나씩 망가뜨림) | 44개 중 44개 검출, 원본 복원 확인 | [mutation_check.txt](mutation_check.txt) |
| 실제 binary smoke (migrate → serve → API) | exit 0 | [smoke_local.txt](smoke_local.txt) |
| vacuum lint (`make contract-check`에 포함) | 100/100, 오류·경고 0 | make_check_local.txt |
| CI run 50467214768 (commit `9c869dc`) | Linux amd64 success (`make check`, `make test-integration`, `make contract-breaking`: oasdiff가 CI에서 받아져 실행되었고 깨는 변경 없음), macOS arm64 success | GitHub Actions |

### 변형 검사
보호 조건 44개를 하나씩 없애거나 뒤집고, 지정한 테스트가 실패하는지 봤다. 단위 13개, 통합 31개. 전부 검출되었고 끝난 뒤 원본 파일의 checksum이 같았다.

- 1차 실행은 39개 중 36개 검출이었다. 나머지 3개는 변형한 코드가 compile되지 않아 무효였고(변형 script의 잘못), script를 고쳐 다시 돌려 39개 모두 검출했다.
- 검토 뒤 고친 코드에 변형 5개를 더해 44개로 다시 돌린 것이 보관한 출력이다.
- 변형하지 않은 것: `tenant.Service`가 변경 중에 membership을 잠그는 `FOR SHARE`. 이것을 실패시키는 테스트가 없다(ADR-012 한계 13번). service의 SQL에서 `tenant_id` 조건을 빼는 변형도 넣지 않았다. RLS가 같은 것을 막아 테스트 결과가 달라지지 않기 때문이고, RLS 자체의 변형은 P0-003에서 했다.
- `TestTriggerSerialisesOwnerRemoval`과 `TestOwnersCannotRemoveEachOtherAtOnce`는 경합을 12번 되풀이해 잡는다. 확률에 기대는 테스트다. lock을 뺀 변형은 이번 실행에서 검출되었다.

### REST 호환성 검사
oasdiff v1.46.0을 처음 실제로 돌렸다(ADR-009는 실행 없이 권고만 했다). 이 저장소의 계약(OpenAPI 3.1, JSON 문법)을 읽고, 이 PR의 추가 변경을 통과시킨다.

`make contract-breaking CONTRACT_BASE=HEAD`로 시험한 것:
- 거부: 응답 필드 삭제, 요청의 새 필수 필드, operation 삭제, 응답 필드 타입 변경, operation을 지우면서 그 tag를 `x-implemented-tags`에서 빼기.
- 통과: 응답의 새 optional 필드, 요청의 새 optional 필드, 초안 operation 삭제.
- 구현된 operation이 하나도 없는 비교는 script가 실패한다(빈 비교로 통과하지 않는다).
- 시험 뒤 계약 파일은 원래대로다(`git status`로 확인).

앞서 `origin/main`을 base로 한 탐색에서 본 것: 응답 enum에 값을 더하는 것도 oasdiff는 깨는 변경으로 본다. `api/CONTRACTS.md`의 규칙보다 엄격하고, 그대로 둔다. 이 탐색의 출력은 보관하지 않았다.

### smoke에서 본 것
migrate 두 번(schema version 3), 세션 없이는 401, 첫 identity, key 없는 생성 400, 생성 201, 같은 요청 재전송 201 + `Idempotency-Replayed: true`, 다른 body 409, 이름 중복 409, 모르는 필드 400, 조직 생성과 재전송, 전환 뒤 새 cookie(HttpOnly)·옛 cookie 401, 조직에서 개인 project 목록 비어 있음·ID 조회 404, 없는 tenant와 형식이 틀린 ID로의 전환 404, cross-site 전환 403, 돌아오면 개인 project가 다시 보임. DB: idempotency 기록 3개(보관 1일), 감사 기록, superuser의 마지막 owner 삭제도 거부. 서버 log에 passphrase·code·DB password·세션 token 0건.

## 같은 세션의 검토
reviewer agent(`ecc:code-reviewer`)가 변경을 읽었다. 독립 검토가 아니다. critical·high는 없었고 medium 2, low 3, 의심 4건이었다.

| 지적 | 처리 |
|---|---|
| idempotency 기록이 끝없이 쌓인다 (medium) | 고쳤다: 변경할 때 그 actor의 만료 기록을 최대 100개 지운다. 주기 청소가 없는 것은 한계 5번 |
| 역할 확인이 변경 transaction 밖이다 (medium) | 고쳤다: service가 transaction 안에서 membership을 잠그고 다시 확인한다. replay 전에도 확인한다 |
| 전환과 겹친 요청의 401이 새 cookie를 지울 수 있다 (low) | 고쳤다: 인증 실패 응답이 cookie를 지우지 않는다 (P1-005A 동작 변경, ADR-012 승인 항목 7) |
| tenant 목록이 말없이 500개에서 잘린다 (low) | 계약의 설명에 적었다. 한계 10번 |
| replay가 옛 표현을 돌려주고 저장 형식이 내부 struct다 (low) | 한계 6번 |
| 시간 비교 테스트가 UTC에서 깨질 수 있다 (의심) | 고쳤다(시각을 instant로 비교). `TZ=UTC`로 통합 테스트를 돌려 통과를 확인했다. 고치기 전 비교가 UTC에서 실제로 실패하는지는 확인하지 않았다 |
| owner 둘을 한 문장으로 지우는 경우의 테스트가 없다 (의심) | 테스트를 추가했다. 거부된다 |
| client가 고른 key가 membership lock과 충돌할 수 있다 (의심) | 고쳤다: lock을 용도별 번호로 나눴다. 기다림에 시간 제한이 없는 것은 한계 14번 |
| 호환성 검사가 빈 비교로 통과할 수 있다 (의심) | 고쳤다: 구현된 operation이 하나도 없으면 script가 실패한다 |

구현 중에 테스트가 잡은 결함도 하나 있다: membership이 사라진 세션으로 tenant 전환이 가능했다(`Authenticate`는 거절하는데 `SwitchTenant`는 받았다). `TestSwitchTenant`가 실패해 고쳤다.

## 확인하지 않은 것
- 독립 검토.
- 브라우저에서의 cookie 교체와 cross-origin 동작(화면은 P1-004A).
- Linux에서 binary 실행. 통합 테스트는 CI의 Linux에서 돈다.
- 변경 중 membership 잠금(`FOR SHARE`)의 동작. 테스트가 없다.
- 역할 부족(403)과 남의 tenant(404) 사이의 응답 시간 차이.
- 구성원이 많은 tenant, 기록이 많은 idempotency table에서의 성능.
- 이월: SBOM·취약점·라이선스 스캔, backup 복구, SOURCE_VALIDATION S13/S15/S19/S30, 개발 PC의 shell alias 제거 확인.
