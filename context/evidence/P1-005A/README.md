# P1-005A 증거 — 로컬 로그인과 세션

- 2026-12-19, macOS arm64(개발 PC), branch `agent/P1-005-1`, base `dc3b34a`. 결정 기록은 [ADR-010](../../../docs/adr/ADR-010.md).
- 모든 검증은 자체 검증이다. 같은 세션의 reviewer agent 검토가 한 번 있었고, 독립 검토는 없었다.
- 일회성 script(smoke, 변형 검사)는 저장소에 넣지 않았다. 여기에는 그 출력만 있다.

## 실행한 명령과 결과
| 명령 | 결과 | log |
|---|---|---|
| `mise exec -- make check` | exit 0. gofmt, vet, 단위 테스트, build(macOS·linux-amd64), web lint·build, validator, buf, vacuum lint(오류 0, 경고 0), 계약 테스트 | [make_check_local.txt](make_check_local.txt) |
| `mise exec -- make test-integration` | exit 0. PostgreSQL 18.7 container. `internal/identity`, `internal/controlplane`, `internal/tenant`, `db/migrations` | [test_integration_local.txt](test_integration_local.txt) |
| `mise exec -- make contract-breaking` | exit 0 (Worker protobuf는 바꾸지 않았다) | [contract_breaking_local.txt](contract_breaking_local.txt) |
| 변형 검사 (일회성 script) | 보안 조건을 하나씩 뺀 변형 20개를 테스트가 모두 실패로 검출. 끝난 뒤 원본 checksum 일치 | [mutation_check.txt](mutation_check.txt) |
| 실제 binary smoke (일회성 script) | 아래 표 | [smoke_local.txt](smoke_local.txt) |
| `mise exec -- go test -race -count=1 ./internal/... ./api/...` | exit 0 (단위 테스트 범위. 통합 테스트는 race detector 없이 돌렸다) | [race_local.txt](race_local.txt) |

## 수용 기준별 증거
| 기준 | 증거 |
|---|---|
| 인증 없는 요청 401 | `TestAPIRequiresASession`(구현된 path와 없는 path 모두), smoke 4번 |
| 위조·만료·폐기된 세션 401 | `TestSessionLifecycle`(글자 하나 바꾼 token, 잘린 token, 미사용 30분, 최대 12시간, 로그아웃, 비활성 사용자), `TestPassphraseResetRevokesSessions`, smoke 6·7번 |
| 다른 origin의 변경 요청 403 | `TestCrossOriginRequestsAreRejected`(로그인·설정·로그아웃, identity 계층에 도달하지 않음), smoke 6번 |
| 반복 실패 시 잠금 | `TestLoginAndLockout`(5회 뒤 맞는 passphrase도 거부, 잠긴 동안 세지 않음, 병렬 40개에도 5회만 검사, 6번째 실패는 더 길게), `TestSignInAttemptsAreCountedOneAtATime`, smoke 6b번 |
| 실패 응답이 이름을 드러내지 않음 | `TestSignInOverHTTP`(잠긴 이름과 없는 이름의 응답이 같다), smoke 6b번 |
| 비밀값이 log와 응답에 없음 | `TestLogsCarryNoCredentials`, `TestSignInFailuresMapToTheContract`, `TestLoginSetsTheSessionCookie`(body에 token 없음), smoke 9번(server log에서 passphrase·code·token·DB 비밀번호 0건) |
| code는 한 번, 10분, 첫 identity는 한 번 | `TestBootstrapCreatesTheFirstIdentityOnce`(table에 직접 넣은 두 번째 bootstrap code도 거부), `TestSetupCodeIsValidatedBeforeItIsConsumed`, `TestSetupCodeExpiresAndIsSuperseded`, `TestSetupCodeConcurrentRedemption`(동시 8개 중 1개만 성공) |
| DB 권한 | `TestApplicationRoleIsConfined`(문맥 없이·남의 문맥으로 0행, code 생성·세션 소유자 변경·연장·삭제 거부, 12시간 넘는 세션 거부, 폐기된 세션 되살리기 불가), `TestRolesAndTablesAreHardened`(새 table 3개 포함) |
| `/readyz`가 DB 장애를 반영 | `TestReadinessFollowsTheDatabase`(schema 없는 DB 503, 끊긴 DB 503, `/healthz`는 200), smoke 8번 |
| `migrate`, `setup-code` 명령 | smoke 1·2·5·7번(URL 없으면 거부, 두 번 실행해도 같음, 애플리케이션 role로는 code 발급 실패) |
| 평문 HTTP는 loopback만 | `TestCookiePolicy`, smoke 3번 |
| 구현과 계약의 일치 | `TestResponsesMatchTheContract`, `TestRoutesMatchTheContract` |

## Reviewer agent의 지적과 처리
같은 세션에서 띄운 reviewer agent가 migration, `internal/identity`, `internal/controlplane`, `cmd/controlplane`을 읽고 8건을 지적했다. 독립 검토로 세지 않는다.

| # | 지적 | 처리 |
|---|---|---|
| 1 | 병렬 요청이 잠금 확인을 먼저 통과해 5회 넘게 검사되고, 잠긴 중에도 맞는 passphrase가 통과한다 | 고침. 시도를 검사 전에 row lock 아래에서 센다. 테스트 2개와 변형 2개 |
| 2 | RLS가 애플리케이션 role이 스스로 정하는 `app.user_id`를 믿는다. 임의 SQL이면 verifier 교체·세션 생성이 된다 | 일부 보강(세션 12시간 제약, 폐기된 세션 수정 불가, insert column 제한, verifier parameter 상한 256 MiB). 근본 한계는 ADR-010 한계 1번, threat model T-23 |
| 3 | 잠긴 이름만 429를 받아 이름이 존재하는지 드러난다 | 고침. 잠긴 이름도 같은 401 |
| 4 | reset 직전에 시작한 로그인이 reset 뒤에 세션을 얻는다 | 고침(검증한 verifier가 그대로일 때만 성공). **경합을 재현하는 테스트는 없다** |
| 5 | hash 자리 대기에 상한이 없다 | 고침. 3초 뒤 503. `TestAcquireWaitIsBounded` |
| 6 | 감사 기록 실패가 실패 횟수와 잠금을 함께 되돌린다 | 고침. 횟수와 잠금을 먼저 commit하고 감사는 따로 쓴다 |
| 7 | 설정 code 처리 중의 다른 "행 없음" 오류가 "잘못된 code"로 보고된다 | 고침. code를 소비하는 UPDATE의 결과만 그렇게 답한다 |
| 8 | 이름이 있을 때와 없을 때 작업량이 달라 ms 단위 시간 차이가 난다 | 고치지 않음. ADR-010 한계 5번 |

## 하지 않았거나 확인하지 못한 것
- 독립 검토. 브라우저에서의 cookie·cross-origin 확인. Linux에서 binary 실행. TLS.
- reset과 겹친 로그인의 경합 테스트(위 4번). 응답 시간으로 이름을 구별할 수 있는지의 측정.
- 부하 시험과 반복 측정. smoke의 응답 시간과 메모리(RSS 211 MiB)는 한 번 잰 값이다.
- CI 결과는 PR에 있다. 이 문서를 쓸 때는 로컬 결과만 있었다.
