# P1-001A 증거

- Task: P1-001A Worker enrollment와 인증서 발급·폐기 · 결정: [ADR-011](../../../docs/adr/ADR-011.md) (제안) · 날짜: 2026-12-19
- 환경: macOS arm64, Go 1.27.5, PostgreSQL 18.7 (digest 고정 container), oasdiff v1.46.0, OpenSSL(smoke에서 Worker 쪽 key와 CSR을 만들고 인증서를 검증)
- 모든 검증은 구현한 같은 세션이 했다. **독립 검증이 아니다.**
- 이 directory의 출력에는 code, passphrase, 세션 token, private key, DB password가 없다. smoke 출력은 UUID·시각·hash·PEM을 가렸다.

## 수용 기준과 증거
| 기준 | 증명한 테스트 | 계층 |
|---|---|---|
| 일회성 code 재사용 거부 | `TestEnrollmentCodeWorksOnce`, `TestOneCodeEnrollsOneWorkerUnderRace`(같은 code로 8개가 동시에, 6회 → 매번 Worker 하나), `TestDatabaseGuardsWorkers`(발급자도 소지자도 쓴 code를 되돌리지 못한다), `TestWorkerEnrollmentOverHTTP`, smoke 5번 | service + DB, DB, HTTP + DB, binary |
| code 만료 거부 | `TestEnrollmentCodeLimits`(10분, 상한 5개 → 429), `TestWorkerEnrollmentOverHTTP`, smoke 5번(DB에서 만료시킨 code → 401) | service + DB, HTTP + DB, binary |
| CSR로 단기 인증서 발급 | `TestIssueSetsEveryFieldItself`(CSR이 요청한 이름·SAN·CA 여부를 버린다, 7일, CA보다 오래가지 않는다), `TestParseRequest`(P-256만, 서명 검증, 하나만, 같은 key를 다르게 적어도 같은 hash), `TestDatabaseGuardsWorkers`(DB의 168시간 CHECK, 서머타임 주간의 시간대에서도), smoke 4번(openssl이 만든 key·CSR, `openssl verify`) | 단위, DB, binary |
| 폐기된 인증서 거부 | `TestRevokedCertificateCannotConnect`(실제 mutual TLS handshake: 폐기 전 성공, 폐기 뒤 실패), `TestVerifyPeer`(폐기된 Worker, 폐기된 인증서 하나, 폐기 뒤에 기록된 인증서, 기록에 없는 인증서, 다른 Worker·tenant 이름, 구성원이 아닌 소유자, 정지된 tenant), `TestRotationKeepsWorkersConnected` | TLS + DB, service + DB |
| 빠진 구성원·정지된 tenant의 code 거부 | `TestCodeOfSomeoneWhoLeft`(제거된 구성원, 역할 정책이 거부하는 사람, 정지·닫힌 tenant, 비활성 사용자. 거부는 code를 쓰지 않는다) | service + DB |
| 구성원은 자기 Worker만, owner·admin은 전부 | `TestWorkerVisibilityAndRevocation`, `TestWorkerEnrollmentOverHTTP`(member가 owner의 Worker를 폐기 → 404), `TestRolesGateWorkerOperations`, `TestRolePolicy` | service + DB, HTTP + DB, handler, 표 |
| CA key는 0600 파일에만 | `TestInitAuthorityWritesAnOwnerOnlyFile`, `TestInitAuthorityIsExclusive`, `TestLoadAuthorityRefusesAnExposedOrBrokenCA`(권한, symlink, 맞지 않는 key, 만료, 남이 쓸 수 있는 `trusted/`), `TestRotationKeepsOldCertificatesValid`(만료된 CA 교체 포함), `TestCACommands`·`TestServeRefusesAnUnusableCA`(명령 출력에 key 없음), smoke 1·3·7번 | 단위, binary |
| credential이 DB·log·응답에 남지 않는다 | `TestWorkerEnrollmentOverHTTP`(저장된 모든 행과 server log를 검사, DB가 끊긴 실제 오류 경로 포함), `TestWorkerLogsCarryNoCredentials`, `TestDatabaseGuardsWorkers`(column 목록), `TestOpenAPIEnrollmentCode`, smoke 8·9번 | HTTP + DB, handler, 계약, binary |
| AT-019: Worker의 교차 tenant 비노출 | `TestDatabaseGuardsWorkers`(다른 tenant와 범위 없는 접근 5가지: 조회 0행, 삽입 거부), `TestWorkerVisibilityAndRevocation`, `TestWorkerEnrollmentOverHTTP`(bob은 alice의 Worker를 보지도 폐기하지도 못한다) | DB, service + DB, HTTP + DB |

두 번째 사용자(bob)는 제품 경로로 만들 수 없어서(초대 없음) 테스트가 DB에 넣는다. Worker는 테스트가 만든 key와 CSR, smoke에서는 openssl이 만든 key와 CSR이다. **Worker binary는 등록하지 않는다(P1-001B).**

## 실행한 명령과 결과
| 명령 | 결과 | 출력 |
|---|---|---|
| `mise exec -- make check` | exit 0 | [make_check_local.txt](make_check_local.txt) |
| `mise exec -- make test-integration` | exit 0 | [test_integration_local.txt](test_integration_local.txt) |
| `TZ=America/New_York mise exec -- make test-integration` | exit 0 | [test_integration_tz_local.txt](test_integration_tz_local.txt) |
| `GO=go mise exec -- scripts/test-integration.sh -race` | exit 0 | [race_integration_local.txt](race_integration_local.txt) |
| `mise exec -- go test -race -count=1 ./internal/... ./api/... ./cmd/...` | exit 0 | [race_local.txt](race_local.txt) |
| `mise exec -- make contract-breaking` (base `origin/main`) | exit 0, 깨는 변경 없음 | [contract_breaking_local.txt](contract_breaking_local.txt) |
| 변형 검사 (보호 조건을 하나씩 망가뜨림) | 99개 중 99개 검출, 원본 복원 확인 | [mutation_check.txt](mutation_check.txt) |
| 실제 binary smoke (`ca init` → migrate → serve → 등록 → 폐기 → `ca rotate`) | exit 0 | [smoke_local.txt](smoke_local.txt) |
| vacuum lint (`make contract-check`에 포함) | 100/100, 오류·경고 0 | make_check_local.txt |
| CI run 50481690238 (commit `4fa2f7e`) | Linux amd64 success (`make check`, `make test-integration`, `make contract-breaking`), macOS arm64 success | GitHub Actions |

모두 검토 지적을 고친 뒤의 최종 소스에서 다시 돌린 결과다.

### 변형 검사
보호 조건 99개를 하나씩 없애거나 뒤집고, 지정한 테스트가 실패하는지 봤다. 단위 45개, 통합 54개. 대상: `internal/enrollment/ca.go`·`enrollment.go`, `internal/controlplane/workers.go`·`auth.go`·`router.go`, `internal/authz/authz.go`, migration 00004, `api/openapi/openapi.yaml`.

- **1차 실행은 100개 중 89개 검출이었다.** 검출되지 않은 11개:
  - 8개는 변형한 코드가 compile되지 않아 무효였다(변형 script의 잘못). script는 build 실패를 "검출"로 세지 않는다. compile되는 변형으로 고쳤다.
  - **2개는 실제 테스트 공백이었다.** (1) DB가 "쓴 code는 발급자만 지운다"를 지키는지 보는 테스트가 없었다. (2) DB가 "인증서 기록은 그 tenant의 범위에서만 넣는다"를 지키는지 보는 테스트가 없었다. 둘 다 `TestDatabaseGuardsWorkers`에 넣었다. 코드는 맞았고 테스트만 없었다.
  - 1개는 결과가 달라질 수 없는 변형이라 뺐다: 폐기 SQL의 `tenant_id` 조건을 빼도 RLS가 같은 행만 보여 준다.
- 2차 실행이 보관한 출력이다: 99개 모두 검출, 끝난 뒤 원본 파일이 backup과 같았다.
- 변형하지 않은 것: `tenant.Idempotent`와 `tenant.LockRole`(P1-005B에서 했다), `cmd/controlplane`의 명령 연결, TLS handshake 자체(Go 표준 라이브러리).
- `TestOneCodeEnrollsOneWorkerUnderRace`와 `TestInitAuthorityIsExclusive`는 경합을 되풀이해 잡는다. 확률에 기대는 테스트다. 보호를 뺀 변형은 이번 실행에서 검출되었다.

### 검토
같은 세션의 reviewer agent(읽기 전용)가 구현을 읽었다. **독립 검토가 아니다.** critical·high 없음. 결함 9건(medium 1, low 8)과 테스트가 없는 요구사항 9건.

| 지적 | 처리 |
|---|---|
| (medium) DB의 `interval '7 days'`는 세션 시간대의 달력 날짜라서 서머타임이 시작하는 주에는 167시간이 되고 그 주의 모든 등록이 실패한다 | 고침: `interval '168 hours'`. 뉴욕 시간대로 고정한 테스트 |
| CSR의 byte를 그대로 hash해서, 같은 key를 다르게 적으면 "key는 한 번만"을 피한다 | 고침: key를 표준 형식으로 다시 encode해 hash. 다르게 적은 CSR fixture로 테스트 |
| 만료된 CA는 교체할 수 없다. CA 만료 직전에 발급한 인증서가 CA보다 오래간다 | 고침: `ca rotate`는 만료된 CA도 바꾼다. 인증서는 CA 만료를 넘지 않는다 |
| 동시에 실행한 `ca init`이 서로 덮어쓴다 | 고침: hard link로 제자리에 놓는다. 8개 동시 실행 × 20회 테스트 |
| log 테스트가 약 270번에 한 번 우연히 실패한다 | 고침 |
| 서버를 멈추지 않고 교체하면 명령이 알려 주는 "지워도 되는 시각"이 틀리다 | 고침: 출력과 runbook에 적었다. reload는 없다(한계 11번) |
| 계약 테스트의 실패 loop가 상태 code를 비교하지 않는다 | 고침 |
| 응답을 잃은 등록은 code와 key를 쓴다 | 한계 7번, 계약 설명과 runbook에 적었다 |
| 구성원을 빼도 Worker는 폐기되지 않고, 다시 넣으면 살아난다 | **사용자 결정이 필요하다**(ADR-011 승인받는 것 8번). 지금 동작을 테스트로 고정하고 한계 6번에 적었다 |
| code 발급과 등록이 `Idempotency-Key` header를 조용히 무시한다 | 문서를 동작에 맞췄다(한계 16번) |
| DB 시계와 서버 시계가 5분 넘게 어긋나면 새 인증서가 거부된다 | 한계 12번 |
| 테스트 공백 9건 | 8건 추가(폐기된 Worker의 새 인증서, 거부 뒤 code 미사용, 비활성 사용자·닫힌 tenant, tenant 이름 불일치, 교체 뒤 `VerifyPeer`, HTTP에서 member 대 owner, CA 명령, 실제 오류 경로의 log). 1건은 일부만: `serve`의 정상 기동은 smoke로만 본다(한계 19번) |

## 증명하지 않은 것
- **AT-004는 PARTIAL이다.** NAT 뒤 연결과 재연결은 손대지 않았다. "인증서 폐기 후 접속 실패"는 테스트가 띄운 mutual TLS 서버에서만 봤다. 제품에는 Worker 인증서를 검사하는 gateway가 없다(P1-001B).
- Worker binary의 등록, key 보관(Keychain, Linux 0600 파일), 인증서 갱신: P1-001B.
- 등록 요청의 TLS: 서버에 TLS가 없다(P1-006). Worker가 Control Plane을 확인하는 방법도 정해지지 않았다.
- Linux에서의 binary 실행: CI의 테스트까지다. smoke는 macOS에서만 했다.
- 한계 20개는 ADR-011에 있다.
