# P1-005C 증거 — 로그인·tenant 회귀 시험과 변형 검사

2026-12-24 · 기준 `b0eca3d` · macOS arm64, Go 1.27.5 · POL-001 / AT-001, POL-019 / AT-019. 2026-12-25 수정. 조정 agent가 첫 구현의 PostgreSQL 검증을 마쳤고, `c1316cd`의 독립 리뷰 1차는 A·B 모두 FAIL이다. 아래 수정본은 구현자의 자체 검증까지다. 수정본의 DB 실행·재리뷰와 BL-026·BL-031의 완료 판정은 남아 있다. **2026-12-25(기록의 commit)에 덧붙인다: 앞의 두 문장은 수정본(`ec100ca`)을 쓴 때의 것이고 지금은 이렇다.** 수정본의 DB 실행은 조정 agent가 했다(아래 "독립 리뷰 1차 뒤의 수정에 대한 조정 agent의 실행 결과 (2026-12-25)"). 재리뷰(독립 리뷰 2차)는 두 reviewer가 `6bac8fd`를 보고 둘 다 PASS로 냈다(아래 "독립 리뷰 2차의 결과 (2026-12-25)"). BL-026·BL-031의 완료 판정은 남아 있다: 이 PR은 소유자의 merge 승인을 기다리고(승인은 아직 없다) 두 항목은 task가 DONE이 되는 변경에서 닫는다(아래 "기록의 commit (2026-12-25)").

## product code changed

**있음.** `origin/main`(`b0eca3d`)과 비교해 client가 달라진 응답을 받을 수 있는 연산은 **`createTenant`와 `createProject`**다. 같은 key를 앞 요청이 계속 잡고 있어 두 번째 요청이 3초 안에 lock을 얻지 못하면 기존 오류 처리로 HTTP 503 `unavailable`(`retryable: true`)을 받는다(`internal/controlplane/auth.go:350–353`, 코드 확인). 앞 요청이 성공해 commit한 뒤 같은 요청을 보관 기간 안에 다시 보내면 권한 확인을 거쳐 그 결과를 replay한다. 역할 판단, 인증·세션 처리, 오류 응답을 만드는 코드, 계약, migration은 그대로다.

| 파일·줄 | 연산 | 수정 뒤 대기와 근거 |
|---|---|---|
| [internal/tenant/service.go](../../../internal/tenant/service.go#L193) 40, 193, 276, 315–328, 365 | `CreateOrganization`(`createTenant`), `CreateProject`(`createProject`) | BL-031 한계 14. key lock을 얻는 SQL에만 3초 상한을 둔다. 호출자 기한이 더 짧으면 그것을 따른다. 만료되면 `errors.Is(err, context.DeadlineExceeded)`이고 transaction을 되돌린다. |
| [internal/tenant/members.go](../../../internal/tenant/members.go#L45) 45–48 | `ChangeRole`, `RemoveMember`의 `changeMembership` | 역할을 읽기 전 구성원 lock 대기도 같은 3초다. 저장소의 Go 코드를 검색했다. **두 함수 모두 test에서만 호출하며 지금 제품 호출자는 없다.** |
| [internal/tenant/service.go](../../../internal/tenant/service.go#L331) 331–335, 318–320, 365 | 공개 `tenant.Idempotent`를 쓰는 `publishConfig`, `rollbackConfig`, Worker RPC `PublishConfig`·`RollbackConfig`, `revokeWorker` | `origin/main`과 같다. 호출자 context로 기다리고 앞 요청이 성공하면 같은 요청은 replay한다. `TestKeyLockContext/Idempotent`와 `TestIdempotentWaitsPastTenantLimit`가 store 경계에서 확인하는 동작이다. 후자는 이번에 컴파일만 했다. |

3초는 ADR-012에 값이 없어 ADR-010의 자원 대기 상한을 참고한 구현 선택이다. 즉시 거절하면 정상적인 동시 재전송도 replay를 받지 못한다. 게시 경로는 key를 잡은 채 scope lock을 기다리고 Git 명령을 실행한다(`internal/configrepo/service.go:376,382,417`, `git.go:17`의 명령당 기한 30초). 정상적인 작업도 3초를 넘길 수 있어 공유 store에 일괄 적용하던 상한을 호출별로 나눴다. ADR-014 121행·ADR-016 47행·ADR-017 26행의 replay 동작은 유지한다.

lock 번호·순서·보유 기간은 그대로다. 획득 뒤에는 원래 context를 사용한다. 전체 요청, 다른 row lock, 직접 SQL이나 trigger 내부의 대기까지 제한하지 않는다. 되돌릴 때는 두 명시적 lock의 실행을 기존 `tx.Exec`로 복구하고 helper와 대기 인자를 뺀다. 데이터 변환은 없다.

## BL-031 — members별 처리

아래 A는 `p1005a-open-identity`, B는 `p1005b-open-tenant`이다. 파일명 앞 경로는 각각 `internal/identity/`, `internal/tenant/`다. **검출**은 변형 시 지정한 test가 실제로 실패했다는 뜻이다. 표의 **조정자 실행**은 맨 아래 「조정 agent의 실행 결과 (2026-12-24)」의 첫 구현(`d4bac93`) DB 검출·반복 결과를 가리킨다. 수정본의 실행 범위는 「독립 리뷰 1차 뒤의 수정」에 적었다.

| member | 파일과 test, 확인한 동작 또는 남긴 이유 | 변형과 결과 |
|---|---|---|
| A (묶음) | `identity_integration_test.go`의 `TestSignInAttemptsAreCountedOneAtATime`은 두 hash 자리를 쓰는 시도가 모두 잠금 대기에 들어간 것을 `pg_locks`에서 본 뒤 행을 놓는다. 종전 500 ms 대기를 없앴다. | A8 시도 수를 읽는 `FOR UPDATE` 제거, 조정자 실행 |
| A / 지적 4 | 같은 파일 `TestResetWinsOverInFlightLogin`. 시도 수 1이 commit된 뒤 로그인 성공 transaction을 열기 직전 별도 service에서 실제 reset을 마친다. 진행 중이던 로그인은 `ErrInvalidCredentials`, 반환 token 없음, 유효한 세션은 reset으로 연 하나뿐이다. | N3 검증한 verifier 일치 조건과 해당 인자 제거, 조정자 실행 |
| A / 지적 8 | `identity_test.go`의 `TestUnknownLoginChecksDummy`는 이름을 찾지 못해도 dummy 검증을 거치는지 확인한다. 이름이 있을 때 추가되는 DB 작업의 시간차는 측정하지 않았다. 실측 환경과 통계 기준이 없고 실행 시간에 의존하는 단언은 두지 않는다(ADR-010 한계 5). | N1 없는 이름을 즉시 거부, 검출 |
| A / 지적 2 | 기존 `identity_integration_test.go`의 `TestApplicationRoleIsConfined`가 문맥 누락·다른 사용자와 쓰기 제약을 확인한다. 임의 SQL까지 격리하려면 role·함수 경계와 migration 승인이 필요하다(ADR-006, ADR-010 한계 1). | A14–20 폐기·수명·열 권한·조회·설정 code·강제 RLS 제약 제거, 조정자 실행 |
| A / 브라우저의 cross-origin | 기존 `internal/controlplane/auth_test.go`의 `TestCrossOriginRequestsAreRejected`, `TestLoginSetsTheSessionCookie`로 서버 처리를 확인했다. 실제 브라우저와 다른 origin은 허용 경로·네트워크 밖이다. 아래 인계 참조. | A1–3 검사 또는 cookie 속성 제거, 검출 |
| A / 부하·반복 측정 | `identity_test.go`의 `TestAcquireWaitIsBounded`를 `testing/synctest` 가상 시간으로 바꿨다. 포화·취소·재사용을 확인한다. 실제 RSS·지연 분포는 별도 서버·DB와 부하 조건이 필요하며 race 반복 실행으로 대체할 수 없다. | A6 timer 신호 제거, 검출 |
| B (묶음) | 기존 `internal/authz/authz_test.go`의 `TestRolePolicy`, `TestCheck`와 `service_integration_test.go`의 `TestServiceChecksTheRole`로 역할 표와 replay 전 재확인을 유지한다. | B4–6 역할 확대·nil 허용 검출, B14–16 transaction 안의 권한 확인 약화 조정자 실행 |
| B / 한계 14 (의심) | `lock_test.go`의 `TestAdvisoryLockDeadline`. 두 실제 진입점에 잠금을 주지 않는 transaction 대역을 넣어 가상 3초와 호출자 1초, 오류와 rollback을 확인한다. | N2 내부 deadline 제거, 검출. 수정 전 두 경로 모두 실패. N10–12는 아래 수정 기록 참조 |
| B / 한계 13 | `service_integration_test.go`의 `TestProjectMutationLocks`. 상위 transaction 안에서 project를 만든 뒤 별도 연결에서 SHARE는 성공, NO KEY UPDATE NOWAIT는 55P03, 같은 key의 try-lock은 실패해야 한다. commit 뒤 갱신 잠금은 성공한다. | N4 `FOR SHARE` 제거, B19 같은 key의 advisory lock 제거, 조정자 실행 |
| B / 한계 6 (low) | 같은 파일 `TestReplayStoredProject`. 현재 struct로 다시 인코딩하지 않고 기존 JSON 표현을 직접 심어 ID·이름·분류·버전·시각과 새 쓰기 없음을 확인한다. ADR-012대로 최초 응답을 유지한다. 미래 저장 형식 변경의 자동 변환은 없다. | N7 replay decode 생략, 조정자 실행 |
| B / 한계 10 (low) | 같은 파일 `TestTenantListBound`. 501개 중 personal 우선, 500개 반환을 확인한다. 페이지 추가는 승인된 목록 계약 범위 밖이다. | N6 상한 501, 조정자 실행 |
| B / 한계 12 | 기존 `internal/controlplane/tenants_test.go`의 `TestTenantErrorsMapToTheContract`, `TestSwitchTenant`가 403·404 구분을 확인한다. 서로 다른 연산의 실제 지연 분포는 측정 환경과 평가 기준이 없어 남겼다. | B11–12 상태 코드 교환, 검출 |
| B / 한계 5 (medium의 나머지) | `service_integration_test.go`의 `TestExpiredSweepBound`. 만료 101건이 변경 두 번 뒤 1건, 0건으로 줄어야 한다. 기존 `TestMutationsAreIdempotent`는 다른 actor와 유효 기록 보존도 확인한다. 돌아오지 않는 actor의 주기 청소는 ADR-012 한계 5에 따라 P1-006 배포 설계에 남는다. | N5 한 번에 101건, B17 청소 0건, 조정자 실행 |
| B / 확률에 기대는 test 둘 | `members_integration_test.go`의 `TestOwnersCannotRemoveEachOtherAtOnce`, `TestTriggerSerialisesOwnerRemoval`. 첫 변경을 미확정으로 두고 두 번째 연결이 첫 연결의 advisory lock을 기다리는지 PID로 확인한 뒤 commit한다. 제거·강등의 패자, SQL trigger의 마지막 owner 제약과 남은 owner 수를 확인한다. | N8 Go 잠금 제거, B30 trigger 잠금 제거, 조정자 실행 |
| `p1-002-open-lows-configrepo / Linux container: internal/tenant 통합 test의 -test.count=2 실패` | `tenant_integration_test.go`의 `newUser`가 매번 새 subject를 만든다. `TestEnsurePersonalTenantIsIdempotent`만 한 번 만든 subject로 두 번 호출한다. 전체 package를 같은 process에서 두 번 실행하는 검사를 DB baseline에 포함했다. | N9 기존 personal tenant 조회 무효화, 조정자 실행. 같은 절의 tenant `-count=2` 참조. |

## BL-026 — 한 명령으로 재실행

저장소 root에서 Python 3 표준 라이브러리와 준비된 Go toolchain·module cache를 쓴다. 네트워크에서 의존성을 받지 않는다.

```sh
python3 context/evidence/P1-005C/run.py
```

- [목록](mutations.py)은 [P0-003](../P0-003/mutation_check.txt) M1–7, [P0-004](../P0-004/mutation_check.txt) C1–15, [P1-005A](../P1-005A/mutation_check.txt) A1–20, [P1-005B](../P1-005B/mutation_check.txt) B1–44의 원래 출력 순서다. 옛 script가 없어 출력에 적힌 동작을 복원했다. N1–9는 첫 구현에서, N10–12는 1차 리뷰 뒤에 추가했다. 각 항목에 대상 파일·변형 전후·실패해야 하는 test가 있다.
- `kept`는 같은 동작, `adapted`는 A4(공용 decoder가 tenants.go로 이동), A6(실제 timeout 대신 가상 시간 단언), B19(겹칠 때까지 반복하는 대신 같은 key의 잠금 직접 확인)다. 폐기한 항목은 없다.
- [run.py](run.py)는 DB 유무와 상관없이 전체 목록의 원문 일치와 개수를 먼저 확인한다. 원본 test 통과 뒤 한 번에 한 변형만 `go test -overlay`로 실행한다. SQL은 embed 입력을 바꾼다. 계약은 실행 중 파일을 읽으므로 임시 사본과 작업 경로를 옮기는 test 전용 overlay를 쓴다. 계약 test 8개는 같은 overlay에 원문을 놓고 각각 한 번 먼저 통과해야 한다. checkout에 덮어쓰지 않는다. 원문 누락·중복, baseline 실패, 생존, 빌드 실패, panic, skip, 지정 test 실패가 없는 경우 exit 0으로 끝나지 않는다. 하위 명령의 원문은 출력하지 않는다.
- `scripts/test-integration.sh`와 같이 **폐기할 PostgreSQL 18 클러스터**의 `AEOS_TEST_DATABASE_URL`을 실행 환경에만 주면 같은 명령이 DB 그룹도 순차 실행한다. 실제 URL은 적지 않는다. 기존 통합 fixture가 만드는 DB와 role은 그 클러스터와 함께 폐기한다. URL이 없으면 DB 그룹은 건너뛴다. `--compile-db`는 DB 연결 없이 그 그룹만 `go test -tags=integration -c`로 빌드한다. Makefile·CI에 연결하지 않았다.

| task | 수정본 로컬 검출 (두 번 동일) | 수정본 DB 그룹 컴파일만 | DB 포함 시 검출 목표 |
|---|---:|---:|---:|
| P0-003 | 0건 대상 | M1–7 7건 | 7 |
| P0-004 | C1–15 15/15 | 없음 | 15 |
| P1-005A | A1–6 6/6 | A7–20 14건 | 20 |
| P1-005B | B1–13 13/13 | B14–44 31건 | 44 |
| 기존 합계 | 34/34 | 52건 | 86 |
| P1-005C | N1–2, N10–12 5/5 | N3–9 7건 | 12 |
| 전체 | 39/39 | 59건 | 98 |

## 첫 구현에서 실행한 명령과 결과 (2026-12-24)

기본 Go build cache에 쓰기가 거절되어 임시 `GOCACHE`를 썼다. `GOPROXY=off`, `GOSUMDB=off`, `GOTOOLCHAIN=local`. 아래 `$pkgs`는 `./internal/identity/... ./internal/tenant/... ./internal/authz/... ./api/...` 네 인자다.

| 명령 | 결과 |
|---|---|
| `go test ./internal/tenant -run TestAdvisoryLockDeadline` | 수정 전 두 하위 test 실패(exit 1), 수정 뒤 통과 |
| `gofmt -l internal/tenant/{lock_test,members,members_integration_test,service,service_integration_test,tenant_integration_test}.go internal/identity/{identity_test,identity_integration_test}.go` | 출력 없음 |
| `go vet $pkgs`, `go vet -tags integration $pkgs` | 각각 exit 0 |
| `go build ./...` | exit 0. sandbox가 module 통계 cache 쓰기를 거절한 경고가 있었다. |
| `go test -race -count=20 $pkgs` | exit 0. 네 package 통과, 생성된 Worker 코드에는 test 없음 |
| `python3 context/evidence/P1-005C/run.py` | 새 임시 소스 사본 두 개에서 각각 exit 0. 매번 `historical detected=34 total detected=36`. 실행 전후 파일 목록·내용 해시 동일 |
| `python3 context/evidence/P1-005C/run.py --compile-db` | exit 0. `historical compiled=52 total compiled=59`. SQL 유효성은 확인하지 못함 |
| `python3 -B`로 메모리에서 단일 항목을 바꾼 음성 대조 | 없는 원문은 `no longer applies`, 동작이 그대로인 설명 변경은 `survived`로 각각 실패. 최초 N2는 대역이 취소 가능 여부만 봐서 유효하지 않은 실행이었다. 기한 유무를 확인하도록 고친 뒤 단언 실패로 검출했다. |
| `git diff --check` | exit 0 |

## 첫 구현 때 조정자에게 넘긴 검증 (2026-12-24)

1. 이 환경은 URL이 없고 `docker info`가 exit 1이었다. 폐기용 DB에서 `go test -tags integration -count=2 -p 1 ./internal/tenant/...`, `go test -tags integration -count=1 -p 1 ./internal/identity/...`와 위 변형 명령을 실행한다. 특히 N3·N4·N8·B30과 두 번째 tenant 반복을 확인한다. 컴파일만 한 59건을 검출로 집계하지 않는다.
2. 브라우저 검증은 `web/e2e/console.spec.ts`에서 서로 다른 두 origin을 띄우고 실제 브라우저가 보낸 설정·로그인·로그아웃 POST를 관찰한다. 다른 origin의 form POST는 403과 세션 불변, 같은 origin의 정상 요청은 성공, cookie의 HttpOnly·SameSite와 HTTPS에서 Secure를 확인한다. `internal/controlplane/auth_integration_test.go`의 `TestSignInOverHTTP`는 브라우저 동작을 대신하지 않는다.
3. 지연과 부하는 계측 가능한 격리 환경에서 로그인 실패 유형별, 권한 거부와 다른 tenant 조회별 분포와 동시 요청 수별 RSS·응답 지연을 별도로 기록한다. 이번 작업에서 이 수치나 시간차의 유무를 판정하지 않았다.
4. ADR-036 결정 6·적용 세부 3과 ADR-029 결정 5에 따라 조정자가 검증·승인·전달 상태를 별도로 기록한다. 이 작업에서는 commit·PR·CI·독립 리뷰·merge를 수행하지 않았다.

## 독립 리뷰 1차 뒤의 수정

2026-12-25 · PR #58 · 두 reviewer 모두 `c1316cd`를 보았다. high 없음, 각각 medium 하나로 FAIL이다. 두 보고서를 다 받은 뒤 같은 원인을 한 번에 고쳤다. 아래는 구현자가 한 일과 조정자에게 넘기는 일이다. **A-M1·B-M1을 닫는 판정은 각각 그 reviewer에게 남아 있다.**

| 지적 | 심각도 | 처리 |
|---|---|---|
| A-M1, B-M1 | medium | 호출별 대기 상한과 위 제품 범위를 고쳤다. `TestKeyLockContext`(N10–12), 아래 PostgreSQL test 둘을 더했다. 조정자는 ADR-012와 승인 문단에 해당 연산·3초·503·재시도 및 제외 경로를 반영한다. |
| A-L1 | low | `idempotent`와 `Idempotent`의 주석에 호출별 기한과 획득 뒤의 context를 적었다. |
| A-L2, B-L1 | low | registry. `internal/tenant`·`internal/controlplane`에서 중복 요청이 잦아져 Error 로그가 경보를 내거나 호출자 기한과 구별해야 할 때 다룬다. 지금은 같은 `DeadlineExceeded`이고 늦게 온 driver 오류도 가릴 수 있다. 별도 오류와 매핑을 검토한다. `internal/gateway`는 이번 상한을 받지 않으며 향후 적용할 때 함께 본다. |
| A-L3, B-L3 | low | 실제 대기·재시도와 3초를 넘긴 replay test를 더했다(아래, DB 실행은 조정자). 획득 뒤 context는 단위 test와 N12로 확인했다. **2026-12-25(기록의 commit)에 덧붙인다:** 끝 문장은 key lock에 대해서만 참이다. 구성원 변경의 lock에 대해서는 "기다림에만 한도가 있다"는 것과 실제 timeout을 잡는 test가 저장소에 없다: `changeMembership` 전체를 3초의 context 아래에 두어도 저장소의 test가 모두 통과한다(reviewer B 2차 N2, low, backlog: BL-281의 줄). reviewer B는 2차에 B-L3을 client가 닿는 경로에 대해 닫았고 나머지를 N2로 냈다. reviewer A는 A-L3을 닫았다. |
| A-L4, B-L4 | low | `competingChanges`와 새 test들이 쓰는 `blockedBy`, `TestSignInAttemptsAreCountedOneAtATime`의 관찰에 query를 포함한 5초 기한과 조회 사이 10 ms 대기를 뒀다. 실패하면 기다리던 backend나 로그인 시도 수와 대상을 알린다. |
| A-L5 | low | registry. 부하로 `internal/tenant`의 `competingChanges` 또는 `TestConcurrentRequestsWithOneKeyRunOnce`가 3초를 넘겨 실패할 때 실행 환경과 동기화를 확인한다. 1차 리뷰에서 재현되지 않았다. |
| A-L6, B-L5 | low | `run.py`에서 원문 overlay 대조군을 test별로 한 번 실행한다. 실패하면 test 이름과 함께 중단한다. 대조군은 검출 수에 넣지 않는다. |
| A-L7 | low | `internal/testdb/testdb.go:92,99,106,122`의 fixture 준비 전용 메시지 넷을 `run.py`의 무효 판정에 한 줄 더했다. registry에 남는 것은 133행의 표식 없는 `t.Fatal(err)`와 새 준비 오류다. fixture 변경이나 원인 불명 검출 때 준비 실패를 따로 식별할 방법을 검토한다. |
| B-L2 | low | registry. `internal/tenant`에서 같은 key에 지속적인 부하가 걸리거나 연결 한도가 작을 때 본다. pgx의 대기 만료마다 연결 종료·취소 연결·재연결 비용이 들고, 취소 연결이 거절되면 서버 대기가 남을 수 있다(1차 리뷰 관찰과 분석). 서버에서 제한하는 `SET LOCAL lock_timeout`(55P03)과 획득 뒤 설정 복구를 검토한다. |
| B-L6 | low | registry. `context/evidence/P1-005C/run.py`를 강제로 중단하거나 CI에서 반복 취소할 때 임시 cache·빌드 directory와 남은 Go 자식 process의 정리를 확인한다. |
| B-L7 | low | 첫머리·제품 동작·member 표와 주석을 고쳤다. 아래 조정자 원문의 승인 문단 갱신은 조정자 몫이다. |
| B-L8 | low | 조정자가 BL-031 `approval_reason`에 `internal/tenant`의 실제 변경 경로를, `authorization_reading.approved_value`에 승인된 ADR-012 한계 14의 변경과 3초 승인 필요를 적는다. P1-005C의 수용 기준과 승인 목록을 대조한 시점과 결과도 기록한다(ADR-036 적용 세부 11). |

### 수정본의 검증

- `TestKeyLockContext`는 기한이 없는 호출과 1분 기한의 호출을 대역에 넣는다. tenant 두 연산은 가상 시간 3초, 공개 함수는 호출자 기한 그대로다. transaction 시작과 lock 뒤 첫 조회는 원래 context여야 한다. N10은 공개 함수에도 상한을 주고, N11은 `CreateProject`에서 빼고, N12는 대기 대신 transaction 전체에 준다.
- `TestCreateProjectKeyTimeout`은 첫 생성을 상위 transaction 안에 두고 pgx로 같은 요청을 보낸다. `pg_locks`와 `pg_blocking_pids`에서 두 번째 연결이 첫 연결의 advisory lock을 기다리는 것을 본다. 호출자 기한 12초 전에 8초 이내로 `DeadlineExceeded`가 돌아와야 한다. 다른 transaction에서 project·key 기록이 각각 0건이고 첫 commit 뒤 재시도는 같은 project의 replay이며 각각 1건이어야 한다.
- `TestIdempotentWaitsPastTenantLimit`은 공개 함수로 첫 기록을 만들고 같은 방식으로 실제 대기를 확인한 때부터 3.1초 더 잡아 둔다. 그 뒤 commit하면 두 번째 호출은 함수를 다시 실행하지 않고 첫 결과를 받아야 한다. 예상 시간은 앞 test 약 3초, 이 test 약 3.1초에 각각 DB 준비·조회 시간이 더해진다. **두 test 모두 이 환경에서 실측하지 않았다.**

`$pkgs`와 오프라인 설정은 첫 구현과 같다. 임시 Go build cache를 썼다.

| 명령 | 이번 결과 |
|---|---|
| `go test ./internal/tenant -run '^TestKeyLockContext$'` | 수정 전 공개 함수에서만 실패(기한 없는 호출에 3초). 수정 뒤 `go test ./internal/tenant -run 'TestKeyLockContext\|TestAdvisoryLockDeadline'` 통과 |
| `gofmt -l internal/tenant/{lock_test,members,members_integration_test,service,service_integration_test}.go internal/identity/identity_integration_test.go` | 출력 없음 |
| `go vet $pkgs`, `go vet -tags integration $pkgs` | 각각 exit 0 |
| `go build ./...` | exit 0. sandbox가 module 통계 cache 쓰기를 거절한 경고가 있었다. |
| `go test -race -count=20 $pkgs` | exit 0. identity 17.100초, tenant 1.317초, authz 1.616초, api 5.096초. 생성된 Worker 코드에는 test 없음 |
| `python3 context/evidence/P1-005C/run.py` | DB 없이 새 임시 소스 사본과 빈 build cache로 두 번, 각각 exit 0. 매번 `historical detected=34 total detected=39`. 위 BL-026 표 참조 |
| `python3 context/evidence/P1-005C/run.py --compile-db` | exit 0. `historical compiled=52 total compiled=59`. M1–7, A7–20, B14–44, N3–9는 컴파일만 했다. |
| `python3 -B`에서 overlay 음성 대조 | N10은 공개 함수, N11은 project의 기한 단언에서, N12는 두 tenant 연산의 context 단언에서 실패했다. 대조군의 임시 계약 파일을 비우니 `api TestOpenAPIOperationRules: unmutated overlay control failed`로 중단했다. |
| `git diff --check` | exit 0 |

**조정자가 다시 돌릴 것.** 폐기용 PostgreSQL 18에서 `go test -tags integration -count=2 -p 1 ./internal/tenant/...`, `go test -tags integration -count=1 -p 1 ./internal/identity/...`, `go test -race -tags integration -count=5 -p 1 -timeout 60m $pkgs`와 DB를 준 `python3 context/evidence/P1-005C/run.py`를 실행한다. 새 두 test와 관찰을 바꾼 `TestOwnersCannotRemoveEachOtherAtOnce`, `TestTriggerSerialisesOwnerRemoval`, `TestSignInAttemptsAreCountedOneAtATime` 모두 이번에는 컴파일만 했다. 검출 목표는 기존 7+15+20+44=86과 이번 12를 합친 98이다. 아래 95건은 첫 구현의 결과다.

### 조정자에게 넘기는 기록과 승인

- 양쪽 보고서의 등록 목록을 합쳐 BL-031의 지적 8·한계 12(시간차), 실제 브라우저 cross-origin, 부하·반복 측정은 별도 항목으로 잇거나 BL-031을 `PARTIALLY_IMPLEMENTED`로 둔다. 지적 2는 ADR-010 한계 1(role 경계·migration 결정), 한계 5의 주기 청소는 BL-032에 남는다. 한계 6의 저장 형식 이행과 한계 10의 paging 계약도 이번 test로 끝나지 않는다.
- 별도 상한이 없는 대기도 registry에서 추적한다. 같은 key의 게시·rollback·폐기 요청이 겹칠 때 공개 `Idempotent`(`internal/tenant/service.go:318–320,335,365`, 호출은 `internal/configrepo/service.go:376`·`internal/enrollment/enrollment.go:441`), 같은 scope의 게시가 겹칠 때 `internal/configrepo/service.go:382`, 같은 Worker·scope의 보고가 겹칠 때 `internal/configrepo/worker.go:375`, 같은 구성원의 code 발급이 겹칠 때 `internal/enrollment/enrollment.go:209`, 구성원 추가·owner 제거 또는 강등이 겹칠 때 trigger(`db/migrations/00003_tenant_api.sql:57,67`)다. 대기 중 연결 점유와 정상 replay 조건을 경로별로 검토한다.
- 조정자는 아래 첫 구현의 승인 문단과 PR에 위 제품 범위, 제외한 다섯 연산과 ADR-014·016·017의 동작 유지, ADR-012 「승인받는 것」 8에 든 한계 14와 3초 값까지 명시해 소유자에게 merge 승인을 요청한다. 이번 수정에서 ADR·registry·task 기록은 고치지 않았다.

**ADR-012 추가 문안(조정자 제안용, 승인 전)**

- Idempotency의 같은 key 항목에 덧붙일 문장 — 2026-12-25 추가. tenant API의 `createTenant`와 `createProject`는 같은 key의 advisory lock을 최대 3초 기다린다(호출자 기한이 더 짧으면 그때까지). 앞 요청이 계속 lock을 잡고 있어 3초 안에 얻지 못한 두 번째 요청은 HTTP 503 `unavailable`(`retryable: true`)을 받는다. 앞 요청이 성공해 commit한 뒤 같은 요청을 보관 기간 안에 다시 보내면 권한 확인을 거쳐 그 결과를 돌려받는다. 다른 서비스가 쓰는 `tenant.Idempotent`는 호출자 context 외에 별도 대기 상한을 두지 않는다.
- 한계 14에 덧붙일 문장 — 2026-12-25 추가. 위 두 연산의 key lock과 `changeMembership`의 명시적 advisory lock은 획득 대기에만 3초 상한을 둔다. 획득 뒤에는 호출자 context를 따르며 다른 서비스의 key lock, trigger 내부의 대기와 다른 row lock에는 이 상한이 없다. 대기 중에는 요청마다 DB 연결 하나를 점유하고 기한이 지나면 연결을 교체할 수 있다.

아래는 수정 전 조정자가 남긴 원문이다. 실행 결과와 승인 문단 모두 첫 구현 기준이다. **2026-12-25(기록의 commit)에 덧붙인다:** 이 문장이 맞는 범위는 바로 아래 절 "조정 agent의 실행 결과 (2026-12-24)"의 앞부분, 곧 그 절의 첫 "승인" 문단까지다. 그 뒤의 "독립 리뷰 1차 뒤의 수정에 대한 조정 agent의 실행 결과 (2026-12-25)"부터는 수정본(`ec100ca`)을 돌린 결과이고, 그 끝의 "승인" 문단이 첫 "승인" 문단을 대신한다. 그 아래의 "독립 리뷰 2차의 결과 (2026-12-25)"와 "기록의 commit (2026-12-25)"도 수정 뒤의 글이다.

## 조정 agent의 실행 결과 (2026-12-24)

이 절은 구현자(Codex CLI)의 글이 아니다. 조정 agent(Claude Code)가 구현자의 변경을 내용을 바꾸지 않고 저장소의 작성자 identity로 commit한 뒤(`d4bac93`) loopback과 Docker를 쓸 수 있는 장비(macOS arm64, go1.27.5)에서 돌린 것이다. 독립 리뷰가 아니다. 같은 장비에서 다른 task의 test 반복이 함께 돌고 있었다. `$pkgs`는 `./internal/identity/... ./internal/tenant/... ./internal/authz/... ./api/...`다.

| 한 것 | 결과 |
|---|---|
| `gofmt -l internal/identity internal/tenant internal/authz api` | 출력 없음 |
| `go vet $pkgs`, `go vet -tags integration $pkgs` | 둘 다 0 |
| `go test -race -count=20 -timeout 60m $pkgs` | ok: identity 21.1 s, tenant 1.5 s, authz 2.2 s, api 6.9 s |
| `GOMAXPROCS=1 go test -race -count=20 -timeout 60m $pkgs` | ok: identity 62.8 s, tenant 1.3 s, authz 1.2 s, api 5.2 s |
| `python3 context/evidence/P1-005C/run.py` (DB 없이, 두 번) | 둘 다 0, 출력이 byte까지 같다: `historical detected=34 total detected=36` |
| 일회용 PostgreSQL(저장소가 pin한 image, 127.0.0.1의 임의 port, 끝나고 volume과 함께 지움)에서 `go test -tags integration -count=2 -p 1 ./internal/tenant/...` | ok (7.1 s). 구현자가 남긴 "두 번째 tenant 반복"이다 |
| 같은 DB에서 `go test -tags integration -count=1 -p 1 ./internal/identity/...` | ok (5.6 s) |
| 같은 DB에서 `go test -race -tags integration -count=5 -p 1 -timeout 60m $pkgs` | ok: identity 99.9 s, tenant 83.8 s, authz 1.4 s, api 2.4 s |
| 같은 DB에서 `python3 context/evidence/P1-005C/run.py` (`AEOS_TEST_DATABASE_URL`을 준 실행, 2분 11초) | 0. `P0-003 detected=7/7`, `P0-004 detected=15/15`, `P1-005A detected=20/20`, `P1-005B detected=44/44`, `P1-005C detected=9/9`, `historical detected=86 total detected=95` |
| `make check` | 0 |
| `make test-integration` (저장소 전체, 자기 container) | 0. package 25개가 ok이고 FAIL이 없다: identity 6.1 s, tenant 5.4 s, authz 0.4 s |
| `git diff --check origin/main..HEAD` | 0 |

**"컴파일만"이던 59건.** 위의 DB를 준 실행에서 95건이 모두 검출로 집계되었다: 구현자가 컴파일만 확인한 59건(구현자가 따로 꼽은 N3·N4·N8·B30 포함)이 그 안에 있다. 조정 agent는 runner의 집계를 읽었고 변형 하나하나의 실패 줄을 따로 읽지는 않았다. runner가 "살아남은 변형"과 "적용되지 않는 변형"을 실패로 끝내는지는 구현자의 음성 대조에 기대고 있고 조정 agent가 다시 해 보지 않았다.

**하지 않은 것.** 구현자가 남긴 2(실제 브라우저의 cross-origin 확인)와 3(지연·부하의 분포 측정)은 하지 않았다: 이 task가 닫지 않는 구성원이고 registry에 남긴다. Linux에서는 이 PR의 CI가 돈다.

**승인.** 제품 code가 바뀌는 곳은 `internal/tenant`의 두 자리다: idempotency key의 advisory lock과 구성원 변경의 advisory lock을 기다리는 시간에 3초 한도를 둔다(전에는 요청의 기한까지 기다렸다. lock을 얻은 뒤의 transaction은 전과 같이 요청의 context를 따른다). 구성원 변경 경로의 동작이 바뀌고 BL-031이 `approval_required: merge`이므로 이 PR의 merge는 소유자의 명시 승인을 받는다. 3초라는 값은 구현자의 선택이고(ADR-010의 자원 대기 한도를 따랐다고 적었다) 승인된 ADR에 적힌 값이 아니다: 승인을 요청할 때 그 값을 함께 묻는다.

### 독립 리뷰 1차 뒤의 수정에 대한 조정 agent의 실행 결과 (2026-12-25)

구현자가 1차 리뷰 뒤에 고친 것(위 "독립 리뷰 1차 뒤의 수정")을 내용을 바꾸지 않고 commit `ec100ca`로 옮긴 뒤 그 commit에서 돌렸다. 장비는 위와 같다(macOS arm64, go1.27.5, loopback과 Docker). 독립 리뷰가 아니다. 같은 장비에서 다른 task의 통합 test와 race 반복이 함께 돌고 있었다. `$pkgs`는 위와 같다. DB는 pin된 PostgreSQL 18.7 image로 만든 폐기용 container다(127.0.0.1에만 묶었고, 비밀번호는 script 안에서 만들어 출력하지 않았으며, 끝나고 volume과 함께 지웠다).

| 한 것 | 결과 |
|---|---|
| `gofmt -l internal/identity internal/tenant internal/authz api` | 출력 없음 |
| `go vet $pkgs`, `go vet -tags integration $pkgs` | 둘 다 0 |
| `go test -race -count=20 -timeout 60m $pkgs` | ok: identity 39.5 s, tenant 1.5 s, authz 2.7 s, api 11.2 s |
| `GOMAXPROCS=1 go test -race -count=10 -timeout 60m $pkgs` | ok: identity 32.8 s, tenant 1.3 s, authz 1.2 s, api 3.4 s |
| `python3 context/evidence/P1-005C/run.py`(DB 없이) 두 번 | 둘 다 0, 출력이 같다: `historical detected=34 total detected=39`(P0-004 15/15, P1-005A 6/6, P1-005B 13/13, P1-005C 5/5) |
| `go test -tags integration -count=2 -p 1 ./internal/tenant/...` | ok, 48.7 s |
| `go test -tags integration -count=1 -p 1 ./internal/identity/...` | ok, 20.3 s |
| `go test -race -tags integration -count=5 -p 1 -timeout 60m $pkgs` | ok: identity 74.6 s, tenant 133.8 s, authz 1.4 s, api 2.4 s |
| 구현자가 재지 못한 DB test를 따로 `-v -count=3`으로: `TestCreateProjectKeyTimeout`, `TestIdempotentWaitsPastTenantLimit`, `TestOwnersCannotRemoveEachOtherAtOnce`, `TestTriggerSerialisesOwnerRemoval` | 세 번 모두 PASS(건너뛴 것 없음). 걸린 시간: `TestCreateProjectKeyTimeout` 3.58–3.61 s, `TestIdempotentWaitsPastTenantLimit` 3.17–3.41 s |
| DB를 준 `python3 context/evidence/P1-005C/run.py` | 0. `historical detected=86 total detected=98`: P0-003 7/7, P0-004 15/15, P1-005A 20/20, P1-005B 44/44, P1-005C 12/12 |
| `make check` | 0 |
| `make test-integration`(pin된 PostgreSQL container, 저장소 전체) | 0, package 25개 ok(tenant 11.5 s, identity 7.8 s, configrepo 439.3 s, enrollment 39.4 s, controlplane 241.4 s) |
| `git diff --check origin/main..HEAD` | 0 |

**읽은 것과 읽지 않은 것.** 변형 98건은 runner의 집계를 읽었다: 변형 하나하나의 실패 줄을 따로 읽지 않았다. 1차의 95건에서 늘어난 셋은 N10–N12다. 새로 생긴 대조군(원문 overlay로 test별 한 번)은 runner가 실패하면 멈추게 되어 있고 이번 실행은 끝까지 갔다. 3초 한도가 실제 DB에서 걸리는 것은 위의 `TestCreateProjectKeyTimeout`이 본다(3.6 s쯤에 돌아왔다). 한도를 넘겨 기다리는 공개 함수의 호출이 첫 결과를 받는 것은 `TestIdempotentWaitsPastTenantLimit`이 본다. 설정의 게시·rollback과 Worker 폐기의 실제 경로(`internal/configrepo`, `internal/enrollment`)에서 3초를 넘겨 기다리는 것을 직접 본 test는 없다: 그 package들의 기존 통합 test가 통과했다는 것까지다.

**조정 agent가 고친 문서(구현자가 "조정자"로 넘긴 것).** `docs/adr/ADR-012.md`: "Idempotency"의 같은 key 항목과 한계 14에 날짜를 단 문장을 더했다(앞의 문장은 지우지 않았다). 적은 것: `createTenant`·`createProject`는 key lock을 길어야 3초 기다리고, 넘으면 HTTP 503 `unavailable`(`retryable: true`)이며 아무것도 하지 않는다(한도가 지난 오류는 `internal/controlplane`의 기본 실패 처리로 간다: `auth.go`의 `fail`의 마지막 갈래). 구성원 변경의 lock도 얻기를 기다리는 데에만 3초다(지금 그것을 부르는 API는 없다). `tenant.Idempotent`를 쓰는 다른 작업(설정의 게시와 rollback, Worker 폐기)에는 이 한도가 없고 ADR-014·016·017의 글 그대로다: 그 세 ADR은 고치지 않았다. 한도가 지난 요청의 연결을 driver가 닫고 pool이 새로 연다는 것은 reviewer B가 1차에서 실행으로 본 것을 옮긴 것이다(B-L2).

**1차의 결정(조정 agent, 2026-12-25).** 두 reviewer의 M1은 같은 것이었다: 첫 구현의 3초 한도가 `tenant.Idempotent`를 거쳐 설정의 게시·rollback과 Worker 폐기에도 걸렸는데 증거와 승인 문단, ADR이 그것을 말하지 않았다. 고르는 길은 둘이었다: (가) 한도를 tenant 자신의 작업에만 두고 공개 함수는 main과 같이 둔다, (나) 다섯 작업 모두에 한도를 두고 ADR-014·016·017까지 고친다. (가)를 골랐다: BL-031의 그 구성원이 말한 것은 ADR-012 한계 14(tenant의 작업)이고, 게시는 key를 잡은 채 scope lock을 기다리고 git을 돌리므로 3초가 정상적인 겹침을 끊을 수 있으며, 다른 세 ADR의 동작을 이 task가 바꿀 근거가 없다. 한도가 없는 대기들은 registry로 넘긴다(아래).

**아직 이 PR에 없는 것(merge 전에 넣는다).** task 기록(P1-005C의 상태와 delivery), BL-026의 상태, BL-031: 구성원 가운데 이 task가 닫은 것과 남는 것(위 "조정자에게 넘기는 기록과 승인"의 첫 줄 그대로: 지적 8·한계 12의 시간차, 실제 브라우저의 cross-origin, 부하·반복 측정, 지적 2, 한계 5의 주기 청소, 한계 6, 한계 10은 남는다), `approval_reason`과 `authorization_reading.approved_value`의 글(B-L8), 추적성 표와 상태 문서, 위 표가 registry로 넘긴 것의 등록(A-L2·B-L1 한도가 지난 것을 가르는 오류, A-L5, A-L7의 나머지, B-L2 연결 비용과 `lock_timeout`, B-L6 runner의 정리, 한도가 없는 대기들). `context/BACKLOG.yaml`을 크게 고치는 PR #53이 main에 들어간 뒤에 넣는다.

**승인(위 "조정 agent의 실행 결과 (2026-12-24)"의 "승인" 문단을 이것이 대신한다).** 이 PR의 merge는 소유자의 명시 승인을 받는다. 까닭은 셋이다. (1) 승인된 ADR-012의 글이 바뀐다(날짜를 단 문장 둘을 더한다). (2) 제품 code가 바뀌는 곳이 `internal/tenant`의 lock 대기다: `createTenant`·`createProject`의 idempotency key lock과 구성원 변경의 lock을 얻기를 기다리는 시간에 3초 한도가 생긴다(전에는 요청의 기한까지 기다렸다). 겹친 두 번째 요청이 3초 뒤 503을 받는다는 것이 client가 보는 변화다. (3) 3초라는 값은 구현이 고른 것이다: ADR-012에 값이 없었고 ADR-010의 3초는 다른 자원의 값이다. 설정의 게시·rollback, Worker 폐기, 그 밖의 lock 대기는 바뀌지 않는다. BL-031이 `approval_required: merge`인 것도 같은 결론이다.

## 독립 리뷰 2차의 결과 (2026-12-25)

기록을 적은 agent가 두 reviewer의 2차 보고서를 읽고 옮겼다. 판정과 심각도는 reviewer가 낸 그대로다. 두 reviewer는 작성자의 문맥을 받지 않은 새 문맥의 Claude Code reviewer이고(reviewer A, reviewer B) 둘 다 `6bac8fd`를 보았다. **reviewer A PASS, reviewer B PASS. 둘 다 열린 high와 medium이 없다고 적었다.** 두 판정은 그 commit에 대한 것이다: 그 뒤의 commit(main `e0dfb15`의 병합과 기록의 commit)은 두 reviewer가 아직 보지 않았다.

| 지적 | reviewer가 낸 심각도 | 2차에 그 reviewer가 적은 상태 | 그 뒤(기록의 commit) |
|---|---|---|---|
| A-M1 | medium | 닫힘 | — |
| A-L1 | low | 닫힘 | — |
| A-L2 | low, backlog | 열림, registry로 넘김(timeout은 여전히 맨 `context.DeadlineExceeded`다) | BL-282의 줄 `PR #58 독립 리뷰 1차 / reviewer A L2` |
| A-L3 | low | 닫힘 | — |
| A-L4 | low | 닫힘 | — |
| A-L5 | low, backlog | 열림, registry로 넘김. 다시 나지 않았다(load average 20–57). 등록이 새 test의 여유도 이름해야 한다고 적었다(R2-L2) | BL-281의 줄 `PR #58 독립 리뷰 1차 / reviewer A L5` |
| A-L6 | low | 닫힘 | — |
| A-L7 | low | 일부 닫힘, 나머지를 registry로 넘김(`testdb.go:133`의 표식 없는 `t.Fatal(err)`가 남았다) | BL-281의 줄 `PR #58 독립 리뷰 1차 / reviewer A L7 (나머지)` |
| A R2-L1 (새 지적) | low, 승인을 요청하기 전에. commit의 일이 아니다 | PR의 본문이 1차의 글이다(변형 36·95건, 승인 문단이 ADR-012의 변경을 말하지 않는다) | 조정 agent가 PR의 본문을 고쳤다(조정 agent가 전했다. 기록의 commit은 PR을 고치지 않는다) |
| A R2-L2 (새 지적) | low, backlog | 새 DB test가 고정된 시간 여유를 더했다. A-L5를 넓힌다 | BL-281의 줄 `PR #58 독립 리뷰 2차 / reviewer A R2-L2` |
| B-M1 | medium | 닫힘 | — |
| B-L1 | low, backlog | 열림, registry로 넘김(아직 등록 전) | BL-282의 줄 `PR #58 독립 리뷰 1차 / reviewer B L1` |
| B-L2 | low, backlog | 열림, registry로 넘김(아직 등록 전). 이 head에서 다시 관찰했다 | BL-282의 줄 `PR #58 독립 리뷰 1차 / reviewer B L2` |
| B-L3 | low, backlog | client가 닿는 경로에 대해 닫힘. 나머지는 새 지적 N2 | 위 표의 A-L3, B-L3 줄에 날짜를 단 고침 |
| B-L4 | low, backlog | 닫힘(그 지적의 관찰 하나는 A-L5로 registry에 간다고 적었다) | — |
| B-L5 | low, backlog | 닫힘 | — |
| B-L6 | low, backlog | 열림, registry로 넘김(아직 등록 전) | BL-281의 줄 `PR #58 독립 리뷰 1차 / reviewer B L6` |
| B-L7 | low, 기록의 변경에서 | 문장 넷은 닫힘. 같은 조건이 다른 문장에 다시 있다: N1 | N1의 줄 |
| B-L8 | low, 기록의 변경에서 | 열림 | BL-031의 `approval_reason`, `authorization_reading.approved_value`, `approval_basis`의 covers 둘을 고쳤고 task P1-005C의 `note`에 다시 읽기를 적었다 |
| B N1 (새 지적) | low, 승인을 요청하기 전에. 기록의 변경 | 이 README의 3행과 139행, PR의 본문에 낡은 문장이 있다 | 3행과 139행에 날짜를 단 고침(앞의 문장은 지우지 않았다). PR의 본문은 조정 agent가 고쳤다(조정 agent가 전했다) |
| B N2 (새 지적) | low, backlog | 구성원 변경의 lock에서 "기다림에만"과 실제 timeout을 잡는 test가 저장소에 없다 | BL-281의 줄 `PR #58 독립 리뷰 2차 / reviewer B N2` |

reviewer B는 L1, L2, L6, L8과 N2가 기록의 commit이 그것을 실은 것을 본 때에 닫힌다고 적었다. 위 표의 넷째 칸은 기록을 적은 agent가 한 일이고 닫힘이 아니다: **닫는 것은 그 reviewer다.** (2026-12-25의 보충: 두 회차의 지적 스물하나마다의 처분은 장부 [`review_findings.json`](review_findings.json)에 있다. 위 표에서 BL-282의 줄로 적힌 것 가운데 바뀐 것은 없다.)

두 reviewer가 2차에 다시 돌린 것(보고서에서): 둘 다 `python3 context/evidence/P1-005C/run.py`가 DB 없이 39건, DB를 주어 98건을 내는 것을 다시 냈다. `go test -tags integration -count=2 -p 1 ./internal/tenant/...`는 reviewer A가 32.4 s, reviewer B가 30.1 s에 ok였다. reviewer B는 구성원 변경의 경로에서 실제 timeout을 scratch test로 관찰했다(3.004 s, 연결이 닫히고 pool의 수가 하나 줄었다): 그 test는 저장소에 없다(N2).

## 기록의 commit (2026-12-25)

조정 agent가 기록을 맡긴 Claude Code agent가 썼다(구현자도 reviewer도 아니다). 독립 리뷰가 아니다. PR #53이 들어온 main `e0dfb15`를 합친 뒤(`12ade14`: 충돌 없음) 기록만 고쳤다: `context/BACKLOG.yaml`, `context/ACTIVE_TASKS.yaml`, `context/HANDOFF.md`, `context/PROJECT_STATUS.md`, `context/audits/2026-12-23_BACKLOG_AUDIT.md`, 이 README. code, test, ADR, gate 파일(AGENTS.md, CLAUDE.md, GEMINI.md, `prompts/`, `policies/`, `scripts/`, `.github/`, Makefile), 검사 script와 보존 검사의 손으로 적는 표는 고치지 않았다. 이 README에서는 위 세 곳(3행, 표의 A-L3·B-L3 줄, 139행)에 날짜를 단 글을 덧붙였고 이 두 절을 더했다: 앞에 적힌 결과와 판정은 고치지 않았다.

**위 "아직 이 PR에 없는 것"에 적힌 것마다.**

| 적힌 것 | 한 것 |
|---|---|
| task 기록(P1-005C의 상태와 delivery) | `context/ACTIVE_TASKS.yaml`: IN_REVIEW, `acceptance_result`, `delivery`의 여덟 key. `expected_files`에 `docs/adr/ADR-012.md`를 더했다(실제로 바뀐 파일이다) |
| BL-026의 상태 | READY 그대로다. 항목은 task가 DONE이 되는 변경(merge와 main 확인을 기록하는 변경)에서 닫는다(registry 규칙 3): 이 commit이 아니다. 활성화 조건의 첫 구절, `related_pr`, `protected_reading.task_paths`, note를 지금의 사실로 고쳤다 (2026-12-25의 자체 점검: `related_pr`은 null로 되돌렸다. 아래 "자체 점검") |
| BL-031: 구성원 가운데 이 task가 닫은 것과 남는 것 | 상태는 READY 그대로다(같은 까닭). 줄 열셋마다 한 것과 남은 일의 자리를 그 줄의 `evidence`에 적었다. 줄을 "닫았다"고 적지 않았다: 묶음을 닫는 것은 task가 DONE이 되는 변경의 일이다 |
| `approval_reason`과 `authorization_reading.approved_value`의 글(B-L8) | 고쳤다(아래). 승인을 받았다고 적은 곳은 없다 |
| 추적성 표와 상태 문서 | `docs/TRACEABILITY.csv`는 고치지 않았다: 그 표의 줄은 정책마다의 것이고 task를 적지 않으며, POL-001과 POL-019의 상태(PARTIAL)는 이 task로 바뀌지 않는다. 상태 문서는 `context/HANDOFF.md`("P1-005C 인계"), `context/PROJECT_STATUS.md`의 마지막 줄, 감사 보고의 "task P1-005C의 기록"이다 |
| 위 표가 registry로 넘긴 것의 등록, 한도가 없는 대기 | 새 항목 BL-281, BL-282, BL-283(아래). 보충에서 한도가 없는 대기를 BL-282에서 새 항목 BL-284로 옮겼다(아래 "기록의 보충") |
| task의 수용 기준을 승인 목록에 다시 대어 본 것(ADR-036 적용 세부 11) | task P1-005C의 `note`. task를 시작할 때 한 읽기는 기록에 없다: 2026-12-25에 기록을 적으며 읽었고 그렇게 적었다 |

**BL-031의 승인의 글(reviewer B L8).** `approval_reason`: 닿는 보호 경로를 "internal/identity·authz의 code"에서 `internal/tenant`의 lock 대기 code와 승인된 ADR-012의 글로 고쳤고, 3초라는 값이 승인된 내용에 들어 있지 않다고 적었다. `authorization_reading.approved_value`: "없다"를 "있다"로 고쳤다 — PR #58이 ADR-012 "승인받는 것" 8이 든 한계 14와 "Idempotency"의 같은 key 항목에 문장을 더하고, 3초는 구현이 고른 값이며, 그 글의 변경과 그 값이 소유자의 명시 승인을 기다린다(승인은 아직 없다). `approval_basis`의 covers 둘의 "internal/identity·authz"도 고쳤다. `approval_required`(merge)와 `approval_status`(pending)는 그대로다.

**등록한 자리.** reviewer의 심각도는 낸 그대로다. high·medium과 묶은 것은 없다.

| 무엇 | 누가, 심각도 | 자리 |
|---|---|---|
| 한도가 지난 것이 구별되는 오류가 아니다 | reviewer A 1차 L2, low | BL-282의 줄 |
| timeout이 package가 정한 오류가 아니다, 늦게 온 driver의 오류가 가려진다 | reviewer B 1차 L1, low | BL-282의 줄 |
| 기한이 지난 대기마다 연결 하나, `SET LOCAL lock_timeout`이라는 대안 | reviewer B 1차 L2, low | BL-282의 줄 |
| 한도가 없는 대기(`tenant.Idempotent`를 쓰는 다른 작업, 같은 scope의 게시, Worker의 보고, code 발급, 구성원 trigger) | reviewer의 번호를 단 지적이 아니다(1차의 medium을 고치며 좁힌 범위의 밖). low는 BL-031의 그 줄의 묶음의 심각도다 | BL-284의 줄(소유자의 결정). 보충 전에는 BL-282의 줄이었다 |
| replay의 저장 형식이 바뀔 때 | BL-031의 줄 한계 6, low | BL-282의 줄 |
| 통합 test가 제품의 3초 한도에 기댄다 | reviewer A 1차 L5, low | BL-281의 줄 |
| 새 DB test의 고정된 시간 여유 | reviewer A 2차 R2-L2, low | BL-281의 줄(L5의 줄과 따로, 서로를 가리킨다) |
| 준비 실패를 가르는 문자열 목록의 나머지 | reviewer A 1차 L7, low | BL-281의 줄 |
| runner를 강제로 끝낼 때 남는 것 | reviewer B 1차 L6, low | BL-281의 줄 |
| 구성원 변경의 lock의 test 공백 | reviewer B 2차 N2, low | BL-281의 줄 |
| 이름 유무의 시간 차이, 403·404의 시간 차이, 브라우저의 cross-origin, 부하·반복 측정 | BL-031의 줄 넷, low(그 묶음의 심각도) | BL-281의 줄 넷 |
| tenant 목록의 page | BL-031의 줄 한계 10, low | BL-283(소유자의 결정) |
| 만료 기록의 주기 청소 | BL-031의 줄 한계 5 | 이미 있던 BL-032의 줄 `expired-rows-cleanup`(새로 적은 것 없음) |
| 임의 SQL까지 막는 것 | BL-031의 줄 지적 2 | 이미 있던 BL-008과 BL-188(새로 적은 것 없음) |

BL-281은 `no`(test, 측정의 기록, 증거 directory의 도구만 고친다), BL-282는 `merge`(`internal/tenant`의 lock 대기 code와 승인된 ADR-012의 글에 닿는다. 3초의 값, 다른 작업의 replay 동작, schema를 바꾸는 부분은 들어 있지 않다), BL-283은 `decision`(목록 계약에 page를 더하는 것은 소유자가 정한다)이다. 셋 다 Low, 목표는 "관련 모듈 변경 시"다. 보충에서 더한 BL-284도 `decision`, Low, 같은 목표다(다른 작업의 lock 대기에 한도를 둘지는 소유자가 정한다). BL-031의 줄은 옮기지 않았다: 줄을 옮기면 보존 검사가 읽는 손으로 적는 표(`context/evidence/OPS-009/conservation_map.json`)에 말을 더해야 하고 그 파일은 이 기록이 고치는 범위 밖이다. 남은 일은 새 항목의 새 줄이 든다.

**돌린 검사(2026-12-25, 기록을 적은 agent. macOS arm64).**

| 한 것 | 결과 |
|---|---|
| `python3 scripts/validate_bundle.py` | 0. `PASS: 30 policies / 30 trace rows / 30 acceptance cases` |
| `mise exec -- make docs-check` | 0 |
| `python3 context/evidence/OPS-009/registry_rules_check.py` | 0. 규칙 스물일곱, 걸린 것 0(`origin/main` e0dfb15와 같다). 이 기록의 첫 commit(`2098ce6`)에서는 1이었다: 새 항목을 301부터의 번호로 적어 R01에 셋이 걸렸고, 다음 commit에서 이어지는 번호로 고쳤다 |
| `python3 context/evidence/OPS-009/conservation_check.py` | 0. 걸린 것 0(`origin/main`과 같다) |
| `git diff --check origin/main..HEAD` | 0, 출력 없음 |
| `context/BACKLOG.yaml`, `context/ACTIVE_TASKS.yaml`의 JSON 읽기와 겹친 key 검사 | 둘 다 읽힌다. 겹친 key 없음 |
| registry를 `origin/main`의 것과 field마다 대조 | 바뀐 항목은 BL-026, BL-031 둘이고 새 항목은 BL-281, BL-282, BL-283 셋이다. 그 밖의 항목 268개는 같다. 맨 위의 key 가운데 바뀐 것은 `incremental_checks`(하나를 더했다)뿐이다 |
| 더한 줄의 개인 정보 검사(home 경로, 계정·host 이름, e-mail 주소, IP 주소, 연결 문자열, 저장소 URL) | 걸린 것 없음 |

Go test는 다시 돌리지 않았다: 기록의 commit과 main의 병합은 code와 test를 바꾸지 않았다(병합이 이 branch에 들인 것은 `context/` 아래의 파일뿐이다). 그 head의 CI가 돈다.

**조정 agent가 정할 것**(기록을 적은 agent가 정하지 않았다).

1. **새 항목 넷(지금의 BL-281, BL-282, BL-283과 보충에서 더한 BL-284)의 처음의 번호는 이 branch의 tree에서 BL-270에 이어지는 번호였다. 다른 PR(#55)도 같은 번호의 항목을 만들고 이 PR보다 일찍 merge된다고 조정 agent가 알렸다.** (2026-12-26에 옮겼다: 옮기기 전과 뒤의 번호는 이 문서 끝의 "번호를 옮김 (2026-12-26)"에 있고, 이 문서의 다른 자리는 네 항목을 옮긴 뒤의 번호로 적는다.) `main`을 다시 합칠 때 이 넷의 번호와 그것을 가리키는 글을 옮겨야 한다. 그 번호를 적는 자리: registry의 항목(서로를 가리키는 글과 줄의 `evidence`)과 `incremental_checks`, task P1-005C의 기록, HANDOFF, PROJECT_STATUS, 감사 보고의 절과 표, 이 README, **리뷰의 장부 [`review_findings.json`](review_findings.json)**(보충에서 더했다: 처분마다 항목의 번호와 줄의 이름을 적는다). 검사의 출력 둘(`registry_rules_check.txt`, `conservation_check.txt`)도 항목의 번호를 찍는다: 번호를 옮긴 뒤 다시 돌려 바꾼다. 이 기록의 첫 commit(`2098ce6`)은 조정 agent가 미리 준 301부터의 번호로 적었고 규칙 검사 R01(번호는 자리의 순서대로 이어진다)에 걸려 다음 commit에서 고쳤다.
2. 조정 agent가 쓴 commit(`c1316cd`, `35021ef`, `6bac8fd`: 이 README의 절과 ADR-012의 문장)과 기록의 commit은 Claude Code가 썼고, 그것을 본(볼) reviewer도 둘 다 Claude Code의 새 문맥이다. ADR-027 적용 세부 1("한 PR에 두 provider의 commit이 섞여 있으면, 범위마다 그 범위를 쓰지 않은 provider가 첫 reviewer다")에 대어 그 범위의 첫 reviewer를 어떻게 할지. (2026-12-25의 보충: 조정 agent가 답했다. 그 범위의 첫 reviewer는 Codex CLI이고 그 리뷰는 마지막 기록의 head에서 merge 전에 돌린다. 아직 없다: 아래 "commit 범위마다의 리뷰 기록".) (2026-12-26 고침: "아직 없다"는 지난 글이다. 그 리뷰는 있었다: 아래 "Codex CLI의 `c4f4d8f` 리뷰를 기록에 넣음 (2026-12-26)".)
3. BL-031을 `merge`로 둔 채 값(3초)이 승인된 내용에 없다고 적었다. 승인 구분을 `decision`으로 올리지 않았다: 구현과 리뷰가 끝난 뒤의 일이고, 그 값은 이 PR의 merge 승인의 요청이 함께 묻는다. 요청에 그 값과 ADR-012의 글의 변경이 둘 다 들어가야 한다.
4. BL-283을 `decision`으로 적었다. ADR-012 "승인받는 것" 8("위 한계 15개")이 한계 10을 든다는 것으로 그 줄을 받아들인 한계로 닫을 수 있는지는 정하지 않았다.
5. 같은 사실이 BL-006의 줄 둘(받아들인 한계: ADR-010 한계 5·8)과 BL-031의 줄 둘(열린 줄: 지적 8, 부하·반복 측정)에 함께 있다. 최초 감사 때부터이고 이 기록은 고치지 않았다. BL-281의 줄 둘이 그 재는 일을 든다.
6. main의 기록 가운데 이 기록이 고치지 않은 것: task OPS-014는 `context/ACTIVE_TASKS.yaml`, `context/HANDOFF.md`("OPS-014 인계"의 첫 줄), `context/PROJECT_STATUS.md`에 IN_REVIEW·"PR #53이 열려 있다"로 적혀 있고, 그 PR은 main `e0dfb15`로 들어와 있다. 그 task의 기록의 일이다.
7. 같은 때에 다른 task의 기록의 commit이 registry의 끝, 수를 적은 문장, 감사 보고의 표에 글을 더하면 이 commit과 글자 수준에서 충돌한다. 합칠 때 수는 다시 센다(`registry_rules_check.py`의 R15가 본다).
8. 감사 보고의 한 문장("그 밖의 수: 목표 Phase가 P1인 열린 항목 49, "관련 모듈 변경 시" 16")은 main `e0dfb15`에서 이미 registry와 달랐다(그때 50과 17). 이 기록으로 뒤의 수는 20이 된다(보충 뒤에는 21). 여러 PR이 함께 고치는 자리여서 이 기록은 그 문장을 고치지 않았다.

## 기록의 보충 (2026-12-25)

조정 agent가 기록의 둘째 commit(`29b6c4e`)을 보고 올린 뒤에 넘긴 보충을, 기록을 적은 같은 Claude Code agent가 한 commit으로 적었다(구현자도 reviewer도 아니다). 독립 리뷰가 아니다. 고친 파일은 기록뿐이다: `context/BACKLOG.yaml`, `context/ACTIVE_TASKS.yaml`, `context/HANDOFF.md`, `context/PROJECT_STATUS.md`, `context/audits/2026-12-23_BACKLOG_AUDIT.md`, 이 README, 그리고 이 directory의 새 파일 셋([`review_findings.json`](review_findings.json), [`registry_rules_check.txt`](registry_rules_check.txt), [`conservation_check.txt`](conservation_check.txt)). code, test, ADR, gate 파일, 검사 script, 보존 검사의 손으로 적는 표는 고치지 않았다. 앞에 적힌 결과와 판정은 고치지 않았다: 위 "기록의 commit"의 검사 표는 그때의 결과 그대로다.

### commit 범위마다의 리뷰 기록 (ADR-027 적용 세부 1·7)

이 PR에는 두 provider의 commit이 섞여 있다. commit은 `git log origin/main..HEAD`에서 옮겼다. reviewer의 종류와 model은 조정 agent의 읽기다(두 reviewer는 새 문맥의 Claude Code subagent이고 그 대화 기록의 model 칸이 `claude-fable-5-2`다).

| commit 범위 | 구현한 provider | 첫 reviewer (도구와 model) | 둘째 reviewer | 읽은 commit | 판정 |
|---|---|---|---|---|---|
| `d4bac93`(첫 구현), `ec100ca`(1차 뒤의 수정) | Codex CLI | reviewer A와 reviewer B가 두 자리를 맡았다(조정 agent가 붙인 자리의 이름이다). 둘 다 작성자의 문맥을 받지 않은 새 문맥의 Claude Code subagent, model `claude-fable-5-2`. 이 범위에 대해서는 둘 다 다른 provider다 | 왼쪽과 같다 | 1차: 둘 다 `c1316cd`. 2차: 둘 다 `6bac8fd` | 1차: reviewer A FAIL, reviewer B FAIL. 2차: reviewer A PASS, reviewer B PASS |
| 조정 agent의 `c1316cd`, `35021ef`, `6bac8fd`. 기록을 적은 agent의 `12ade14`(main `e0dfb15`의 병합), `2098ce6`, `29b6c4e`, 이 보충의 commit | Claude Code | **아직 없다.** (2026-12-26 고침: 지난 글이다. 조정 agent의 commit 셋은 Codex CLI가 `c4f4d8f`에서 읽었다: 아래 "Codex CLI의 `c4f4d8f` 리뷰를 기록에 넣음 (2026-12-26)".) ADR-027 적용 세부 1("한 PR에 두 provider의 commit이 섞여 있으면, 범위마다 그 범위를 쓰지 않은 provider가 첫 reviewer다")대로 Codex CLI여야 한다. 조정 agent가 마지막 기록의 head에서 merge 전에 Codex CLI가 바로 이 commit들을 보게 한다고 전했다 | 새 문맥의 Claude Code reviewer(reviewer A, reviewer B): 같은 provider다 | Codex CLI: 없음. (2026-12-26 고침: 지난 글이다. 같은 절.) Claude reviewer 둘: `c1316cd`는 1차에, `35021ef`와 `6bac8fd`는 2차에 그 head의 일부로 읽었다. `12ade14`부터의 commit은 어느 reviewer도 읽지 않았다 | Codex CLI: **없다(리뷰가 아직 돌지 않았다).** (2026-12-26 고침: 지난 글이다. 조정 agent의 commit 셋에 대해 PASS, high·medium 없음, low 2: 같은 절.) Claude reviewer 둘의 판정은 위 줄의 것이고 그 head 전체에 대한 것이다 |

지적마다 그 reviewer가 닫았는지, 고치고 확인을 기다리는지, registry의 어느 줄로 등록했는지는 장부 [`review_findings.json`](review_findings.json)에 있다(ADR-036 적용 세부 5). 꼴은 `context/evidence/OPS-014/review_findings.json`과 같다.

### 보충의 일곱 가지마다 한 것

**1. 리뷰의 장부.** 새 파일 [`review_findings.json`](review_findings.json). 두 reviewer의 보고서 넷(reviewer A의 1차와 2차, reviewer B의 1차와 2차)을 다시 읽고 옮겼다. 회차 둘(1차 `c1316cd`: FAIL, FAIL. 2차 `6bac8fd`: PASS, PASS), 지적 스물하나(1차 reviewer A: medium 1, low 7. 1차 reviewer B: medium 1, low 8. 2차 reviewer A: low 2. 2차 reviewer B: low 2), 지적이 아닌 관찰 열다섯. 처분: 그 reviewer가 2차의 보고서에서 닫은 것 열(reviewer A의 M1, L1, L3, L4, L6. reviewer B의 M1, L3, L4, L5, L7), 고치고 그 reviewer의 확인을 기다리는 것 셋(reviewer B의 L8과 N1, reviewer A의 R2-L1), registry의 줄로 등록한 것 여덟(reviewer A의 L2, L5, L7의 나머지, R2-L2. reviewer B의 L1, L2, L6, N2). 처분이 없는 지적은 없다. 등록과 고쳤다는 것과 낸 reviewer의 닫음은 서로 다른 것으로 적었다: reviewer B가 "기록의 commit이 실은 것을 본 때에 닫힌다"고 적은 다섯(L1, L2, L6, L8, N2)은 닫힌 것으로 적지 않았다. 위 "조정 agent가 정할 것" 1의 번호를 옮길 자리에 이 장부를 더했다.

**2. 검사의 출력.** 보충 뒤의 tree에서 돌린 두 출력을 두었다: [`registry_rules_check.txt`](registry_rules_check.txt), [`conservation_check.txt`](conservation_check.txt)(두 script의 표준 출력 그대로다). 출력을 두지 않는다고 적은 문장은 이 README와 감사 보고의 절에 없었다(찾아 보았다): 고친 문장이 없다. 감사 보고의 "검사 (P1-005C의 기록)"에 두 파일을 가리키는 말을 더했다.

**3. 옮겨 적은 줄의 수용 기준.** 원본은 BL-031의 줄의 글과 `acceptance_criteria`, `source_acceptance`, 그리고 최초 감사의 후보 기록(`context/evidence/OPS-009/candidates/p0.json`의 `p1005a-open-identity`, `p1005b-open-tenant`)이다. 줄마다 대어 본 것:

| BL-031의 줄 (원본의 글) | 간 자리 | 대어 본 결과 |
|---|---|---|
| 지적 8 "이름 유무에 따른 ms 단위 시간 차이: 고치지 않았고 재지 않았다" | BL-281의 줄, 수용 기준 (1) | **고쳤다.** 줄의 글이 "ms 단위"와 "고치지 않았고"를 빠뜨렸다: 원본의 글을 그대로 싣고, 고치지 않은 쪽이 ADR-010 한계 5의 받아들인 한계(BL-006의 줄)라는 것을 적었다. 수용 기준의 끝에 잰 차이를 이 항목이 고치지 않는다는 문장을 더했다((1)의 글은 그대로다: "잰 값과 그 차이의 판정이 증거에 있다") |
| 한계 12 "403과 404의 응답 시간 차이를 재지 않았다" | BL-281의 줄, (2) | **고쳤다.** 줄의 글이 풀어 쓴 것이었다: 원본의 글을 그대로 싣는다 |
| 브라우저의 cross-origin "Go의 요청 header 수준에서만 test했다" | BL-281의 줄, (4) | 그대로다: 줄이 원본의 글로 시작하고 (4)가 브라우저의 e2e test를 든다 |
| 부하·반복 측정 "응답 시간과 memory는 한 번 잰 값" | BL-281의 줄, (3) | 그대로다: 줄이 원본의 글을 싣고 (3)이 부하(동시 요청 수마다)와 반복(되풀이해 잰 값), 증거에 있다는 것을 다 든다 |
| 한계 14 (의심) "advisory lock을 기다리는 데 시간 제한이 없다". 옮겨 온 구절 "advisory lock 대기에 상한이 있고 넘으면 정해진 오류로 답하며" | 한 것은 BL-031의 줄의 `evidence`. 남은 것: 한도를 두지 않은 대기, 한도가 지난 것을 가르는 오류, 구성원 변경의 lock의 test | **고쳤다.** (ㄱ) 한도를 두지 않은 대기: BL-282의 (다)가 "경로마다 검토한 기록이 있다"였다. 원본의 구절에는 그런 갈래가 없다. 한도를 두는 것은 승인된 ADR-014·016·017이 적은 동작과 migration에 닿아 `merge` 항목이 실을 수 없으므로 소유자의 결정을 묻는 새 항목 **BL-284**로 옮겼고, 그 (가)가 구절의 글을 그대로 싣는다("advisory lock 대기에 상한이 있고 넘으면 정해진 오류로 답한다"). (ㄴ) BL-282의 (가)의 첫 문장을 구절의 글대로 적었다("넘으면 정해진 오류로 답한다": 뜻은 같다). (ㄷ) 구성원 변경의 lock의 test(BL-281 (5))는 reviewer B의 N2에서 온 것이고 그대로다 |
| 한계 6 (low) "replay가 옛 표현을 돌려주고 저장 형식이 내부 struct의 JSON이다: struct를 바꾸는 배포는 24시간 안의 기록을 replay하지 못할 수 있다" | BL-282의 줄, 수용 기준(보충 뒤의 (다)) | **고쳤다.** 줄의 글이 "옛 표현을 돌려주고"를 "저장된 표현을 그대로"로 바꿔 적었다: 원본의 글을 그대로 싣는다. 수용 기준에 기록의 첫 commit이 더한 갈래("못 하는 경우에는 정해진 답을 돌려준다")를 뺐다: replay할 수 없는 변경을 내야 하면 그 부분을 `decision` 항목으로 올린다 |
| 한계 10 (low) "tenant 목록이 page 없이 500에서 잘린다" | BL-283(소유자의 결정) | 그대로다: 줄이 원본의 글로 시작한다. 결정 항목이어서 두 대안((가) page를 더한다, (나) 받아들인 한계로 닫는다)을 적는다 |
| 한계 5 (medium의 나머지) "idempotency 기록의 주기 청소 없음" | 이미 있던 BL-032의 줄 `expired-rows-cleanup` | 새로 적은 것이 없다. 그 줄("만료된 세션·설정 code·idempotency 기록을 치우는 주기 작업이 없다")과 그 항목의 수용 기준을 읽었다: 같은 일을 든다 |
| 지적 2 "RLS가 app.user_id를 믿는다: 일부 보강하고 한계로" | 이미 있던 BL-008, BL-188 | 새로 적은 것이 없다. 두 항목의 제목과 BL-188의 수용 기준을 읽었다: 같은 것을 든다(ADR-010 한계 1) |
| 지적 4, 한계 13, 확률에 기대는 test 둘, `-test.count=2` | 옮기지 않았다(PR #58이 했다) | 해당 없다. BL-031의 `acceptance_criteria`와 `source_acceptance`는 한 글자도 고치지 않았다 |

`moved`와 `home_words`는 이 기록이 고친 어느 항목에도 없다: BL-031의 옮겨 온 구절은 그 항목에 그대로 있고(그 항목은 열려 있고 PR #58이 그 구절의 몫을 했다) 구절마다 끝난 것과 간 곳을 `moved`로 적는 것은 그 항목을 닫는 변경의 일이다. 그때 쓸 수 있게 BL-284의 (가)와 BL-282의 (가)가 구절의 글을 그대로 싣는다. 리뷰의 low의 줄 여덟(reviewer가 낸 것이고 옮겨 온 수용 기준이 없다)은 보고서의 글과 다시 대었고 고친 것이 없다. task 기록에는 `acceptance_result`와 `delivery.review`, `note`에 같은 것을 적었다.

**4. commit 범위마다의 리뷰 기록.** 위의 표와 task P1-005C의 `delivery.review`. Claude Code가 쓴 범위의 첫 reviewer(Codex CLI)의 리뷰는 아직 없다고 적었고 판정을 적지 않았다.

**5. task를 시작할 때의 다시 읽기.** 고친 것이 없다. task P1-005C의 `note`에 그 읽기가 있고(기록의 첫 commit `2098ce6`), 시작할 때 한 것이 아니라 2026-12-25에 기록을 적으며 한 늦은 읽기라고 적혀 있다. 대어 본 것: 그 note가 읽은 것(BL-026의 `acceptance_criteria`, BL-031의 `acceptance_criteria`의 두 문장과 `source_acceptance`의 두 구절)이 두 항목의 지금의 글과 같은지(같다: 그 글은 이 보충에서 바뀌지 않았다), 지시 23 §6의 열 가지를 다 대었는지(다 대었다). 감사 보고의 "이 규칙 전에 편입된 task의 다시 읽기"의 문장은 고치지 않았다(그 절을 쓴 때의 말이다): 감사 보고의 "같은 기록의 보충"에 P1-005C의 note에 그 읽기가 있다고 적었다.

**6. 읽기는 글을 따른다.** 글이 바뀐 항목은 다섯이다(BL-026, BL-031, BL-281, BL-282와 새 BL-284). 항목마다 `authorization_reading`의 셋을 다시 읽었다.

| 항목 | 다시 읽은 결과 |
|---|---|
| BL-026 (`no`) | 셋 다 그대로 참이다. `protected_reading`은 기록의 첫 commit이 이미 다시 적었다(`task_paths`). 고친 글이 없다(다시 읽었다는 것을 note에 적었다) |
| BL-031 (`merge`) | `approved_value`는 기록의 첫 commit이 고친 글 그대로 참이다(ADR-012의 글과 3초의 값이 승인을 기다린다). `real_execution`은 그대로 참이다. `pending_decision`에 한 문장을 더했다: 줄 셋의 남은 일을 결정 항목(BL-032, BL-283, BL-284)이 들고, 이 항목의 수용 기준과 옮겨 온 구절은 그 답을 기다리지 않는다 |
| BL-281 (`no`) | `approved_value`에 ADR-010 한계 5를 읽기만 한다는 것을 더했고 `protected_reading`에 ADR-010의 문장을 더했다(줄과 수용 기준이 그 ADR을 이름하게 되었다). `real_execution`과 `pending_decision`은 그대로 참이다 |
| BL-282 (`merge`) | `approved_value`는 참이고 옮긴 것을 한 문장으로 더했다. `real_execution`과 `pending_decision`은 그대로 참이다. `approval_reason`과 `approval_basis`의 covers 하나에서 한도가 없는 대기에 관한 글을 뺐다 |
| BL-283 (`decision`) | 글이 바뀌지 않았다. 결정 항목에는 `authorization_reading`이 없다 |
| BL-284 (`decision`, 새 항목) | 결정 항목이다: `approval_reason`이 왜 소유자의 결정인지를 적는다 |

감사 보고의 승인 표: BL-031의 줄은 그 항목의 `approval_reason`과 같아 그대로 두었고(글자까지 대었다), BL-282의 줄을 고친 제목과 `approval_reason`에 맞췄으며, BL-284의 줄을 결정의 표에 더했다. BL-283의 줄은 그대로다.

**7. 수.** 감사 보고의 통계 표의 수를 registry에서 다시 세었다(규칙 검사의 `counts`와 R15). BL-284로 움직인 수: 전체 273 → 274, 열린 것 228 → 229, NEEDS_APPROVAL(결정 필요) 101 → 102, 그 가운데 module 변경 때의 것 5 → 6, Low 91 → 92, 목표가 "관련 모듈 변경 시"인 열린 항목 20 → 21. 그대로인 수: READY 27, PARTIALLY_IMPLEMENTED 3, SCHEDULED 75, BLOCKED 22, 열린 `merge` 65, 열린 `no` 62, VERIFIED_DONE 18, DUPLICATE 4, SUPERSEDED 6, ACCEPTED_LIMITATION 16, REJECTED 1, Critical 2, High 41, Medium 89, Enhancement 5, P2 103, P3 23, P4 이후 32, 개발 task를 가리키는 열린 항목 44와 task 24, 후보 388(등록 379, 등록하지 않은 것 9), 묶인 줄 1376(줄 하나가 BL-282에서 BL-284로 옮겨 갔다). 고치지 않은 한 문장: "그 밖의 수: 목표 Phase가 P1인 열린 항목 49, "관련 모듈 변경 시" 16"은 다른 PR(#55)이 고친다고 조정 agent가 알려 그대로 두었다. 이 tree에서 그 두 수는 50과 21이다. registry에서 다시 낼 수 없어 세지 않은 수: "두 영역 이상이 낸 같은 일을 하나로 합친 항목 40", "조사하지 못한 범위 11".

### 새 항목 BL-284를 만든 까닭

조정 agent는 새 항목보다 있던 항목의 줄을 먼저 쓰라고 했다. 이 물음(다른 작업의 lock 대기에 한도를 둘 것인가, 한계로 받아들일 것인가)을 실을 수 있는 열린 결정 항목이 없었다: BL-283은 목록 계약의 물음이고 까닭과 계기가 다르며, 한 항목에 두 물음을 넣으면 하나의 답으로 닫을 수 없다. `merge` 항목(BL-282)에 그대로 두면 원본의 구절보다 약한 수용 기준("검토한 기록")으로 남는다. 그래서 이 tree의 다음 번호로 하나를 만들었다. **이 항목의 처음의 번호도 앞의 셋과 같이 다른 PR(#55)의 번호와 겹칠 수 있었다: 2026-12-26에 넷을 함께 옮겼다(지금의 BL-281–BL-284).**

### 돌린 검사 (2026-12-25, 보충의 tree. macOS arm64)

| 한 것 | 결과 |
|---|---|
| `python3 scripts/validate_bundle.py` | 0. `PASS: 30 policies / 30 trace rows / 30 acceptance cases` |
| `mise exec -- make docs-check` | 0 |
| `python3 context/evidence/OPS-009/registry_rules_check.py` | 0. 항목 274, 규칙 스물일곱, 걸린 것 0. 새 예외 없음. 출력: [`registry_rules_check.txt`](registry_rules_check.txt). 고치는 동안 한 번 7이 걸렸다(R15: 항목을 더한 뒤 문서의 수를 고치기 전) |
| `python3 context/evidence/OPS-009/conservation_check.py` | 0. 걸린 것 0. 출력: [`conservation_check.txt`](conservation_check.txt) |
| `git diff --check` | 0, 출력 없음 |
| `context/BACKLOG.yaml`, `context/ACTIVE_TASKS.yaml`, `review_findings.json`의 JSON 읽기와 겹친 key 검사 | 셋 다 읽힌다. 겹친 key 없음 |
| registry를 앞의 head(`29b6c4e`)의 것과 field마다 대조 | 바뀐 항목은 넷이다. BL-026: `note`(덧붙임). BL-031: 줄 하나(한계 14)의 `evidence`, `authorization_reading.pending_decision`(덧붙임), `note`(덧붙임). BL-281: `description`, `acceptance_criteria`(덧붙임), 줄 둘의 `gist`, `protected_reading.mentions`, `authorization_reading.approved_value`, `note`(덧붙임). BL-282: `title`, `description`, `source_adr`, `source_review_finding`, `risk`, `activation_condition`, `acceptance_criteria`, `approval_reason`, `deferral_reason`, `authorization_reading.approved_value`, `approval_basis`의 covers 하나, `note`, 줄 다섯이 넷으로(하나가 BL-284로 갔고 한계 6의 줄의 `gist`를 고쳤다). 새 항목은 BL-284 하나다. 그 밖의 항목 269개는 같다. 맨 위의 key 가운데 바뀐 것은 `incremental_checks`의 마지막 줄의 `why`뿐이다. task는 P1-005C만 바뀌었다(`acceptance_result`, `note`, `delivery`) |
| 더한 줄(새 파일 셋 포함)의 개인 정보 검사(home 경로, 계정·host 이름, e-mail 주소, IP 주소, 연결 문자열, 저장소 URL) | 걸린 것 없음. 보고서는 reviewer와 회차로 이름했고 경로를 적지 않았다 |

Go test는 다시 돌리지 않았다: 보충의 commit은 code와 test를 바꾸지 않는다.

### 조정 agent가 정할 것 (보충에서 더한 것)

9. BL-284를 `decision`으로 적었다. PR #58이 ADR-012 한계 14에 더한 문장이 그 대기들을 "남은 것"으로 적는다: 그 PR의 merge 승인이 그것을 받아들인 한계로 만드는지, 그래서 BL-284가 그 승인으로 닫히는지는 정하지 않았다(승인의 글로 볼 일이다: ADR-036 적용 세부 5·8). merge 승인의 요청에 이 물음을 함께 넣을 수 있다.
10. BL-031의 옮겨 온 구절("advisory lock 대기에 상한이 있고 넘으면 정해진 오류로 답하며")이 tenant 자신의 작업의 몫만으로 채워진 것인지는 정하지 않았다. 조정 agent는 1차 뒤에 그 줄을 ADR-012 한계 14(tenant의 작업)로 읽었고(위 "1차의 결정"), 그 줄이 가리킨 key lock은 다른 작업도 쓴다. BL-031을 닫는 변경이 정하고 `moved`를 적는다.
11. 장부의 reviewer B의 지적 다섯(L1, L2, L6, L8, N2)과 reviewer A의 R2-L1, reviewer B의 N1은 낸 reviewer가 기록의 commit을 본 뒤에야 닫힌다. Claude Code가 쓴 범위에 대한 Codex CLI의 리뷰가 지적을 내면 장부에 회차를 더한다. (2026-12-26 고침: 그 리뷰는 `c4f4d8f`에서 있었고 low 둘을 냈다. 이 문장대로 하지 않았다: 회차는 `47b8a6d`의 기록 확인 리뷰가 그것을 지적한 뒤에야 더했다. 아래 "기록 확인 리뷰(47b8a6d)의 지적을 고침 (2026-12-26)".)

## 자체 점검 (2026-12-25)

조정 agent의 지시로, 기록을 적은 agent가 자기 기록의 commit 셋(`2098ce6`, `29b6c4e`, `c4f4d8f`)을 다른 기록 PR의 리뷰가 결함으로 낸 두 가지 꼴에 대어 보았다. 독립 리뷰가 아니다. 고친 파일: `context/BACKLOG.yaml`, 감사 보고의 한 문장, 이 README, 장부의 note(날짜를 단 문장 하나. 회차·지적·처분은 그대로다). 새 항목은 만들지 않았고 줄을 옮기지 않았으며 수는 바뀌지 않았다.

**꼴 1 — 시작할 수 있다고 적힌 항목이 시작할 수 없는 줄이나 구절을 드는가**(registry 규칙 3, ADR-036 적용 세부 4와 12 (다)).

| 항목 | 상태, 선행 조건 | 읽은 결과 |
|---|---|---|
| BL-026 | READY, 없음 | 해당 없다. 묶인 줄이 없고 수용 기준의 한 문장은 PR #58이 했다 |
| BL-031 | READY, 없음 | 수용 기준의 두 문장과 옮겨 온 구절 둘은 PR #58이 했다(기다리는 것은 그 PR의 merge 승인이다: 승인 구분 `merge`가 적는 것이다). 줄 넷(지적 8, 한계 12, 부하·반복 측정, 브라우저의 cross-origin)은 하지 않았고 그 일은 기록의 첫 commit이 BL-281의 줄 넷으로 넘겼다. **고친 것은 BL-281 쪽이다**(아래). BL-031에 남은 그 줄은 한 것과 간 곳을 적은 기록이다. 그 줄을 BL-031에서 들어내지는 않았다: 보존 검사의 손으로 적는 표(`context/evidence/OPS-009`)를 고쳐야 하고 그 파일은 이 기록이 고치는 것이 아니다. 조정 agent가 정할 것 12 |
| BL-281 | SCHEDULED, PR #58의 merge | **고쳤다.** 측정의 줄 셋과 수용 기준 (1)–(3)은 PR #58이 들어가도 시작할 수 없다: 재는 환경(다른 부하와 떨어진 서버와 DB, 부하 조건)과 판정 기준이 있어야 하고, task의 실행에는 없었으며(위 "BL-031 — members별 처리"의 표), 이 project의 장비에서 갖출 수 있다는 기록이 없다. 그것이 활성화 조건과 줄의 글에만 있었다: `dependencies`에 둘째 줄로 적었다. 나머지 줄 여섯은 지금의 장비에서 할 수 있는 것으로 읽었다(브라우저: `web/e2e`의 Playwright test와 CI의 e2e job이 있다. 나머지: 폐기용 PostgreSQL과 저장소의 도구). 실행으로 확인한 읽기가 아니다 |
| BL-282 | SCHEDULED, PR #58의 merge | 해당 없다. 줄 넷과 (가)–(다)는 그 선행 조건 밖에 없는 것을 기다리지 않는 것으로 읽었다 |
| BL-283, BL-284 | NEEDS_APPROVAL | 시작할 수 있다고 적힌 항목이 아니다 |

**꼴 2 — task가 DONE이 되기 전에 `related_pr`·`related_commit`·`verification_evidence`를 채웠는가**(ADR-036 적용 세부 2). 해당했다: 기록의 첫 commit이 BL-026과 BL-031의 `related_pr`에 58을 적었고(main에서는 null이다) 새 항목 넷에도 58을 적었다. 여섯 모두 null로 되돌렸다. `related_commit`과 `verification_evidence`는 여섯 모두 처음부터 null이다. PR #58은 task P1-005C의 `delivery.pr`과 이 README, 새 항목의 `source_pr`에 있다.

**돌린 검사**(자체 점검의 tree): `python3 scripts/validate_bundle.py` 0. `registry_rules_check.py` 0, 걸린 것 0, 새 예외 없음. `conservation_check.py` 0, 걸린 것 0. 두 출력을 다시 냈다: 증거에 둔 것과 글자까지 같아 그 파일은 바뀌지 않았다(두 검사는 고친 field를 찍지 않는다). `git diff --check` 0. `context/BACKLOG.yaml`과 장부는 JSON으로 읽히고 겹친 key가 없다. 앞의 head(`c4f4d8f`)와 field마다 대조: 바뀐 것은 항목 여섯의 `related_pr`과 `note`, BL-281의 `dependencies`뿐이다. 더한 줄의 개인 정보 검사: 걸린 것 없음.

**조정 agent가 정할 것 (자체 점검에서 더한 것)**

12. BL-031(READY)에는 task가 하지 않은 줄 넷이 기록으로 남아 있다(그 일은 BL-281에 있다). 그 줄을 BL-031에서 들어내 BL-281로 옮겨야 한다고 보면 보존 검사의 표(`context/evidence/OPS-009`의 것)를 함께 고쳐야 한다: 이 기록의 범위 밖이어서 하지 않았다.
13. BL-031의 옮겨 온 첫 구절이 tenant 자신의 작업 밖의 대기에도 닿는다고 읽으면, READY인 항목의 구절 가운데 한 몫이 소유자의 답(BL-284)을 기다리는 것이 된다(위 10과 같은 물음이다). `moved`는 구절을 통째로 옮겨 tenant의 몫까지 BL-031에서 빼므로 적지 않았다.

## 번호를 옮김 (2026-12-26)

조정 agent가 정한 번호다(merge 순서 #56, #59, #57, #58에 따라). 이 branch가 만든 네 항목의 번호를 옮겼다. 내용, 상태, 승인 구분, 등급, 수용 기준, 줄은 그대로다.

| 옮기기 전(이 branch에서만 쓴 임시 번호) | 옮긴 뒤 | 항목 |
|---|---|---|
| BL-271 | BL-281 | P1-005C가 하지 않은 측정과 남긴 test 공백 |
| BL-272 | BL-282 | tenant의 lock 대기 한도가 제품 code에 남긴 것 |
| BL-273 | BL-283 | tenant 목록의 page (소유자의 결정) |
| BL-274 | BL-284 | 한도가 없는 그 밖의 lock 대기 (소유자의 결정) |

- **까닭.** 이 branch가 갈라진 뒤에 `main`이 같은 네 번호를 다른 항목에 썼다(PR #55와 #54의 merge). `main`의 그 번호는 그대로다. 위 표의 왼쪽 칸을 빼면 이 문서와 이 branch의 기록에서 옛 번호는 이 branch의 항목을 가리키지 않는다.
- **고친 자리.** `main`을 합치기 전에, 이 branch가 갈라진 자리(`e0dfb15`)에 없던 네 번호가 적힌 곳을 모두 고쳤다(그 자리에는 BL-270보다 큰 번호가 없으므로 이 branch의 네 번호는 모두 이 branch의 항목이다): `context/BACKLOG.yaml`(네 항목의 id와 서로를 가리키는 글, BL-026·BL-031의 글, `incremental_checks`의 줄), `context/ACTIVE_TASKS.yaml`(task P1-005C), `context/HANDOFF.md`, `context/PROJECT_STATUS.md`, 감사 보고, 이 문서, `review_findings.json`. 일곱 파일에서 BL-281이 89곳, BL-282가 83곳, BL-283이 40곳, BL-284가 59곳이다. 번호 뒤의 조사는 바뀌지 않는다(끝자리의 읽기가 같다).
- **고쳐 적은 문장.** "이 branch의 tree에서 BL-270에 이어지는 번호다"와 "main을 다시 합칠 때 옮긴다"는 그때의 일이어서 그렇게 고쳐 적었다: 위 "조정 agent가 정할 것" 1, "같은 기록의 보충"의 굵은 문장, 감사 보고의 "새 항목 넷", HANDOFF의 (다), registry의 네 항목의 `note`와 `incremental_checks`의 줄, 장부의 `note`. 날짜를 단 앞 절들이 적은 그때의 수와 그때의 일은 그대로 두었다.
- **검사의 출력 둘**(`registry_rules_check.txt`, `conservation_check.txt`)은 손으로 고치지 않았다: 합친 tree에서 명령으로 다시 만든다.

**PR #57의 branch를 합쳤다**(같은 날, merge commit `5309af0`). 조정 agent의 결정이다: 번호는 자리 순서대로 이어져야 하고(규칙 검사 R01) BL-275–BL-280은 PR #56, #59, #57의 branch에만 있어서, `main`(`61699d7`)이 아니라 PR #57의 branch(`agent/P1-004J-1`, `c91ee52`: PR #59와 #56의 branch, `main` `61699d7`을 담고 있다)를 합쳤다. `main`만 합친 tree에서는 BL-274 다음이 BL-281이어서 R01이 네 항목을 건다(번호만 옮긴 commit `f9a6662`의 tree에서 돌려 본 것: 종료 상태 1, `BL-281: expected BL-271 at this place`부터 `BL-284: expected BL-274 at this place`까지). PR #58은 PR #57 위에 쌓여 있고 base는 `agent/P1-004J-1`이다.

- **충돌**은 context의 네 파일이다. 양쪽이 같은 자리에 더한 것은 둘 다 두었다: registry의 항목은 그 branch의 280개 뒤에 이 branch의 넷, `incremental_checks`는 그 branch의 줄들 뒤에 이 branch의 줄, 감사 보고의 절은 그 branch의 것들 뒤에 "task P1-005C의 기록", 표의 행은 번호 순서, PROJECT_STATUS는 그 branch의 줄들 뒤에 이 branch의 줄, HANDOFF는 "P1-005C 인계"를 그 branch의 절들 앞에. 더한 것이 아닌 충돌은 세 가지다: (1) 지금의 수를 적는 줄(양쪽이 저마다의 수로 고쳤다: 합친 registry에서 다시 세었다), (2) 한 문장에 양쪽이 저마다 말을 덧붙인 것 넷(감사 보고의 "새 task는 모두 TODO다"와 "SCHEDULED …개는", HANDOFF의 "최초 감사 …를 거친 수"와 "제안(승인 전) task 아홉": 양쪽의 말을 모두 두었다), (3) 감사 보고의 task 표에서 붙어 있는 두 행(P1-005C의 행은 이 branch만, P1-001E의 행은 그 branch만 고쳤다: 갈라진 자리 `e0dfb15`의 행에 대어 보았고 각각 고친 쪽의 것을 두었다). `context/ACTIVE_TASKS.yaml`은 git이 충돌 없이 합쳤다.
- **registry를 도구로 견주었다**: 앞의 270개의 칸마다 한쪽만 고친 값이 들어 있고(이 branch: BL-026, BL-031. 그 branch: BL-048, BL-056, BL-057, BL-086, BL-109, BL-141, BL-182. 양쪽이 함께 고친 칸은 없다), BL-271–BL-280은 그 branch의 것과, BL-281–BL-284는 이 branch의 것과 같다. 세 문서에서 어느 쪽이 쓴 줄도 빠지지 않았다(빠진 것은 위 (1)–(3)의 줄뿐이고 그 줄은 양쪽의 말을 담아 다시 적었다).
- **수를 다시 세었다**(규칙 검사의 `--counts`와 손으로 센 것): 항목 284, 열린 것 239(READY 26, PARTIALLY_IMPLEMENTED 4, SCHEDULED 77, BLOCKED 27, NEEDS_APPROVAL 105), 우선순위 2 / 42 / 90 / 97 / 8, 열린 `merge` 72, `no` 62, 결정이 필요한 것 가운데 목표 P1 31·뒤 Phase 68·module 변경 때 6, 목표 P1 51, P2 109, P3 24, "관련 모듈 변경 시" 22, 묶인 줄 1441, 개발 task를 가리키는 열린 항목 46(그 task 26), `authorization_reading` 134와 닫힌 BL-151, 묶인 부분을 적는 것 25(부분 43). 고친 자리: 감사 보고의 "통계"의 표와 "그 밖의 수"의 줄(위 "조정 agent가 정할 것" 8과 "같은 기록의 보충"이 고치지 않고 둔 줄이다: 18이 22가 되었다), 그 보고의 문장 셋과 제목 둘, HANDOFF의 "OPS-009 인계"의 두 줄. 이 문서의 앞 절들과 감사 보고의 "수의 변화"가 적은 수는 그때의 것이어서 그대로다.
- **더한 기록**: registry의 `incremental_checks`의 줄 하나, PROJECT_STATUS의 줄 하나, HANDOFF "P1-005C 인계"의 맨 위 줄, 감사 보고의 "PR #57의 branch를 합친 뒤: 번호를 옮김", task P1-005C의 `delivery.pr`에 덧붙인 문장.
- **하지 않은 것**: 제품 code, test, ADR은 건드리지 않았다. 변형 runner(`run.py`)는 다시 돌리지 않았다. 독립 리뷰가 아니다: 번호를 옮긴 commit과 합친 commit, 이 기록은 어느 reviewer도 읽지 않았다. PR의 본문은 조정 agent의 것이다.
- **남은 일**: PR #56, #59, #57이 `main`에 들어간 뒤에 `origin/main`을 이 branch에 한 번 더 합치고 PR의 base를 `main`으로 되돌린다. base인 branch를 그 전에 지우면 이 PR이 merge 없이 닫힌다.

**돌린 것**(합친 tree, commit 전. macOS arm64, 시스템의 python3, mise의 Go 1.27.5).

| 명령 | 결과 |
|---|---|
| `python3 context/evidence/OPS-009/registry_rules_check.py` | 종료 상태 0, `registry_rules_check: 284 items, 66 tasks`, `total flagged: 0`(R01 포함 규칙 스물일곱 모두 ok, 쓴 예외 넷). 출력을 다시 만들었다: `registry_rules_check.txt` |
| `python3 context/evidence/OPS-009/conservation_check.py` | 종료 상태 0, `flagged: 0`. 출력을 다시 만들었다: `conservation_check.txt` |
| `python3 scripts/validate_bundle.py` | 종료 상태 0, `PASS: 30 policies / 30 trace rows / 30 acceptance cases, all specs present; 8 phases; structured document parse and API references.` |
| `mise exec -- make check` | 종료 상태 0(166초. Go test의 package 25개 ok, 실패 없음) |
| `git diff --check` | 종료 상태 0, 출력 없음 |

## merge의 차례의 준비 (2026-12-26)

조정 agent가 맡긴 일이다. 쓴 것은 위 "번호를 옮김 (2026-12-26)"을 쓴 agent(Claude)다: 이 PR의 구현자(Codex CLI)가 아니다. merge하지 않았다: 준비까지다. 독립 리뷰가 아니다.

**합친 것.** PR #56(`a1836d8`), PR #60(`c9097a8`), PR #59(`c57fd0f`), PR #57(`14ac171`, 2026-12-26T00:54:58Z)이 main에 들어왔다. main `14ac171`을 이 branch에 합쳤다: merge commit `07d261b`. 앞의 PR들은 squash merge여서 main의 tree는 PR #57의 마지막 commit `e9249b1`의 tree와 같고, 이 branch는 그 PR의 branch를 `c91ee52`까지만 담고 있었다(위 "번호를 옮김"의 `5309af0`). 이력이 이어지지 않아(git이 찾는 공통 조상은 `61699d7`이다) git이 열 파일을 충돌로 꼽았다. **열은 합칠 때 git이 낸 충돌 목록의 수다**: `git merge-tree --write-tree --name-only 554d27e 14ac171`이 같은 열을 낸다. (2026-12-26 고침, Claude reviewer가 `47b8a6d`의 기록 확인 리뷰에서 낸 L3: 열이 어디서 온 수인지를 적는다. 합칠 때(2026-12-26) `git merge origin/main`이 충돌로 꼽은 파일의 목록에서 센 수다. 그 열 파일: `context/ACTIVE_TASKS.yaml`, `context/BACKLOG.yaml`, `context/HANDOFF.md`, `context/PROJECT_STATUS.md`, `context/audits/2026-12-23_BACKLOG_AUDIT.md`, `context/evidence/P1-004J/README.md`, `context/evidence/P1-004J/review_findings.json`, `context/evidence/P1-004K/README.md`, `context/evidence/P1-004M/README.md`, `context/evidence/P1-004M/review_findings.json`. 앞의 명령은 그 수를 다시 내는 길이다: 2026-12-26에 다시 돌려 같은 열 파일을 얻었다.) `git show --cc 07d261b`가 보이는 것은 넷뿐이다(`context/ACTIVE_TASKS.yaml`, `context/BACKLOG.yaml`, `context/HANDOFF.md`, `context/PROJECT_STATUS.md`): 결과가 어느 부모의 것과도 다른 파일만 거기에 나오고, 한쪽 부모의 것을 그대로 둔 여섯은 나오지 않는다. 어느 쪽을 통째로 고르지 않고 파일마다 셋을 견주었다: 양쪽이 함께 담은 `c91ee52`의 것(S), main `14ac171`의 것(M), 이 branch `554d27e`의 것(B).

| 파일 | 견준 것 | 둔 것 |
|---|---|---|
| `context/audits/2026-12-23_BACKLOG_AUDIT.md` | M이 S와 같다(`git diff --quiet c91ee52 origin/main -- 파일`). 고친 것은 B뿐이다 | B |
| `context/evidence/P1-004J/README.md` | B가 S와 같다(`git diff --quiet c91ee52 554d27e -- 파일`). 고친 것은 M뿐이다 | M |
| `context/evidence/P1-004J/review_findings.json` | B가 S와 같다. 고친 것은 M뿐이다 | M |
| `context/evidence/P1-004K/README.md` | B가 S와 같다. 고친 것은 M뿐이다 | M |
| `context/evidence/P1-004M/README.md` | B가 S와 같다. 고친 것은 M뿐이다 | M |
| `context/evidence/P1-004M/review_findings.json` | B가 S와 같다. 고친 것은 M뿐이다 | M |
| `context/ACTIVE_TASKS.yaml` | 양쪽이 고쳤다. S를 바탕으로 `git merge-file`: 겹친 자리 0. 결과를 task마다 견주었다(66개): M이 고친 것은 P1-004J, P1-004K, P1-004M, B가 고친 것은 P1-005C, 양쪽이 함께 고친 task는 없다. 맨 위의 칸들은 셋이 같다 | 합친 것 |
| `context/BACKLOG.yaml` | 양쪽이 고쳤다. S를 바탕으로 `git merge-file`: 겹친 자리 0. 결과를 항목의 칸마다 견주었다(S 280, M 280, B 284, 결과 284개. 번호는 BL-001부터 BL-284까지 이어진다): M이 고친 것은 BL-278, B가 고친 것은 BL-026과 BL-031, B가 더한 것은 BL-281–BL-284와 `incremental_checks`의 줄 둘, 양쪽이 함께 고친 칸은 없다 | 합친 것 |
| `context/HANDOFF.md` | 양쪽이 고쳤다. S를 바탕으로 `git merge-file`: 겹친 자리 0 | 합친 것 |
| `context/PROJECT_STATUS.md` | 양쪽이 파일의 끝에 줄을 더했다: `git merge-file`이 겹친 자리 하나를 냈다. S, main이 더한 줄(2026-12-26의 PR #56·#60·#59의 줄), 이 branch가 더한 줄 둘(P1-005C)의 순서로 모두 두었다. 결과가 `S + M의 끝 + B의 끝`과 글자까지 같은지 도구로 견주었다 | 양쪽의 줄 모두 |

- 합친 결과가 `554d27e`에 더한 것은 main이 `c91ee52` 뒤에 더한 것과 글자까지 같다: stage한 tree와 `554d27e`의 차이가 `git diff c91ee52 origin/main`과 같다(파일 14개, 더한 833줄과 뺀 31줄. 파일마다의 수와 더하고 뺀 줄을 견주었다). 들어온 것은 PR #59와 PR #57의 merge의 차례의 기록과 PR #60의 파일 둘이다.
- 이 PR이 main에 더하는 것은 합치기 전과 같다: `git diff origin/main...HEAD`(합친 뒤, 이 절의 기록 전)는 파일 20개, 더한 3058줄과 뺀 166줄이고 `git diff c91ee52...554d27e`와 파일마다의 수와 더하고 뺀 줄이 같다. 그 20개: `internal/tenant`의 여섯(`service.go`, `members.go`와 test 넷), `internal/identity`의 test 둘, `docs/adr/ADR-012.md`, 이 directory의 여섯, `context/`의 기록 다섯(`ACTIVE_TASKS.yaml`, `BACKLOG.yaml`, `HANDOFF.md`, `PROJECT_STATUS.md`, 감사 보고).
- 충돌하지 않은 것 가운데 이 PR의 제품 파일과 ADR-012는 main이 건드리지 않았다.
- 합친 tree에서 `registry_rules_check.py`와 `conservation_check.py`는 걸린 것 0이었다(항목 284, task 66).

**기록 확인 리뷰가 남긴 low.** 두 reviewer가 `554d27e`에서 낸 것 가운데 이 PR에 닿는 둘이다(Codex CLI: PASS, 이 PR의 저장소 기록에 대한 지적 없음. Claude의 새 문맥 reviewer: PASS). 두 보고서의 원문을 읽고 적었다(보고서는 저장소에 없고 조정 agent의 작업 directory에 있다). **고쳤다는 것은 닫은 것이 아니다: 낸 reviewer가 닫는다.**

| 지적 | 낸 reviewer가 적은 것 | 한 것 |
|---|---|---|
| Codex CLI가 두 PR의 본문에 함께 낸 것 (low) | PR의 본문이 registry의 등록을 PR #53 뒤의 일로 적는다. 리뷰의 절에 공급자별 구성과 reviewer의 model이 없다 | 앞의 것은 조정 agent가 본문에서 이미 고쳤다("merge 전에 남은 것"의 2026-12-26의 글). 뒤의 것은 이 차례에 본문에 더하는 절에 적는다(구현 Codex CLI, 조정 agent의 commit과 기록은 Claude Code, reviewer 둘은 새 문맥의 Claude Code subagent이고 model은 claude-fable-5-2: 위 "commit 범위마다의 리뷰 기록"이 조정 agent의 읽기로 적은 것이다). 저장소 밖이다: 이 commit을 올린 뒤에 한다 |
| Claude reviewer L2 (low) | 번호만 옮긴 commit `f9a6662`는 그것 하나만으로는 R01이 통과하지 않는다(합친 tree는 통과한다. 위 "번호를 옮김"이 그렇게 적는다) | 고치지 않았다. 지나간 commit의 tree는 고칠 수 없다(commit을 고쳐 쓰거나 force push하지 않는다). 그 commit 하나만 떼어 검사하거나 bisect할 때만 드러난다. 앞의 PR들처럼 squash merge로 들어가면 그 commit은 main에 남지 않는다 |

장부([`review_findings.json`](review_findings.json))에는 `554d27e`의 회차를 더하지 않았다.

**읽은 reviewer에 대하여 조정 agent가 볼 것.** 위 "commit 범위마다의 리뷰 기록"의 둘째 줄(Claude Code가 쓴 범위)은 첫 reviewer가 Codex CLI여야 한다고 적고 "아직 없다"고 적는다. 그 뒤 Codex CLI가 `554d27e`에서 읽은 것은 그 범위 가운데 `6bac8fd` 뒤의 기록 commit과 merge `5309af0`이다(PR의 본문과 그 보고서가 적는 범위다. 보고서: "I did not review product code or tests"). 그 범위의 나머지인 조정 agent의 `c1316cd`, `35021ef`, `6bac8fd`(증거의 실행 결과와 `docs/adr/ADR-012.md`에 더한 문장 둘)를 Codex CLI가 읽었다고 적은 보고서를 이 절의 작성자는 받지 못했다: 그 commit들을 읽은 것은 Claude reviewer 둘이다(1차와 2차). 그것이 ADR-027 적용 세부 1에 비추어 merge 전에 남은 일인지는 이 절이 판정하지 않는다. **(2026-12-26 고침: 이 문단은 지난 글이고 틀렸다. 그 commit 셋을 Codex CLI가 읽은 리뷰가 있었다: head `c4f4d8f`, PASS, high·medium 없음, low 2. 이 문단을 쓴 agent가 그 보고서가 놓인 자리를 찾지 않았던 것이다. 아래 "Codex CLI의 `c4f4d8f` 리뷰를 기록에 넣음 (2026-12-26)".)**

**승인.**

| | |
|---|---|
| 누가 | 소유자의 위임을 받은 쪽. 댓글은 저장소 소유자의 GitHub 계정으로 적혔고 자기를 이렇게 적는다: "이는 ChatGPT가 소유자 위임에 따라 남긴 결정 기록이며, 독립 reviewer의 추가 PASS 또는 미결 사항에 대한 포괄적 승인이 아닙니다. 범위가 실질적으로 변경되는 경우 기존 승인 정책을 적용합니다." |
| 언제 | 2026-12-25T23:34:01Z (2026-12-26 08:34 +09:00) |
| 어디 | https://github.com/heracles-jo/ai-engineering-os/pull/58#issuecomment-8079136355 |
| 든 head | "대상 head: `554d27efdd1db4dce041f33b913e7970ee9b9d2b`" |
| 든 범위 | "승인 범위: ADR-012 보완, tenant 생성·프로젝트 생성·구성원 변경의 lock 대기 3초 한도 및 retryable 503 반환. 그 외 lock과 설정 게시·rollback·Worker 폐기 동작은 기존대로 유지" |
| 위임의 기록 | [소유자 지시 39](../../audits/2026-12-26_OWNER_INSTRUCTION_39.md). 그 원문은 조정 agent가 건넨 글이다: 이 절의 작성자는 소유자의 말을 직접 확인하지 않았다 |

댓글의 범위가 든 것은 이 PR이 승인을 구한 셋(task의 `delivery.approval`의 (1)–(3): ADR-012의 글, `internal/tenant`의 lock 대기의 한도와 503, 3초라는 값)과 같은 것이라고 읽었다. 낱말은 다르다: 작성자의 읽기다. "그 외 lock과 설정 게시·rollback·Worker 폐기 동작은 기존대로 유지"는 이 PR이 바꾸지 않은 것이다(독립 리뷰 1차의 medium 뒤에 한도를 tenant 자신의 작업으로 좁혔다).

**지금의 head는 그 댓글이 든 head(`554d27e`)가 아니다.** 그 위에 commit 둘이 있다: main을 합친 `07d261b`와 이 절을 싣는 기록의 commit. 그 댓글은 이 일을 미리 적는다: "실제 merge는 기존 필수 검증, 최신 main 기준 및 보호 규칙, 선행 PR/Backlog 번호 정합성 조건을 모두 충족할 때만 진행합니다. 선행 PR을 먼저 main에 반영하고 현재 작업 방식대로 base를 갱신하여 필요한 영향 범위 검증과 CI를 마칩니다." 이 commit들이 그 일이다(먼저 들어온 PR #56, #60, #59, #57을 담은 main을 합쳤고 아래의 검사를 돌렸다. CI는 올린 뒤의 일이다).

승인 범위가 든 것은 `554d27e`와 같다(기록을 commit하기 전의 tree에서 돌렸다):

```
$ git diff --stat 554d27e -- internal cmd web docs/adr/ADR-012.md
(출력 없음)
$ git diff --stat 554d27e -- internal cmd web docs
 docs/adr/ADR-035.md | 52 ++++++++++++++++++++++++++++++++++++++++++++++++++++
 1 file changed, 52 insertions(+)
$ git diff --stat 554d27e 07d261b
 context/ACTIVE_TASKS.yaml                         |  38 ++--
 context/BACKLOG.yaml                              |   4 +-
 context/HANDOFF.md                                |   6 +-
 context/PROJECT_STATUS.md                         |   2 +
 context/audits/2026-12-26_OWNER_INSTRUCTION_38.md | 216 ++++++++++++++++++++++
 context/audits/2026-12-26_OWNER_INSTRUCTION_39.md |  73 ++++++++
 context/evidence/P1-004J/README.md                | 104 +++++++++++
 context/evidence/P1-004J/review_findings.json     |  10 +-
 context/evidence/P1-004K/README.md                |  30 +++
 context/evidence/P1-004K/delivery_check.txt       |  81 ++++++++
 context/evidence/P1-004M/README.md                | 164 +++++++++++++++-
 context/evidence/P1-004M/delivery_check.txt       |  82 ++++++++
 context/evidence/P1-004M/review_findings.json     |   2 +-
 docs/adr/ADR-035.md                               |  52 ++++++
 14 files changed, 833 insertions(+), 31 deletions(-)
```

`554d27e`와 달라진 것은 둘뿐이다: main이 들여온 것(위의 열네 파일. PR #59와 PR #57의 기록과 PR #60의 파일 둘이고 이 PR의 diff가 아니다. `docs/adr/ADR-035.md`의 52줄은 PR #60의 것이다)과 이 절의 기록(아래 "바꾼 파일": 모두 `context/` 아래다). 그 댓글은 "범위가 실질적으로 변경되는 경우 기존 승인 정책을 적용합니다"라고도 적는다. 위의 diff가 보이는 것은 여기까지이고, 그것으로 충분한지를 이 절이 판정하지 않는다.

task의 `delivery.approval`을 `YES`와 이 기록으로 적었다. registry의 BL-031의 `approval_status`는 `pending` 그대로 두었다(BL-026은 승인 대상이 아니다): 항목을 닫는 변경(merge와 main의 확인 뒤)이 함께 고친다.

**이 commit이 함께 싣는 기록.** 먼저 들어온 PR #57(task P1-004J)의 merge 뒤의 사실이다: 그 task의 `delivery`와 `status`(DONE), 그 task의 항목 BL-141과 BL-182의 닫음(VERIFIED_DONE), [`context/evidence/P1-004J/README.md`](../P1-004J/README.md)의 "merge 뒤의 기록 (2026-12-26)", [`delivery_check.txt`](../P1-004J/delivery_check.txt), 감사 보고의 "task P1-004J의 기록"의 "merge 뒤의 기록", 인계와 `context/PROJECT_STATUS.md`의 줄, 그 PR의 마지막 확인 리뷰가 낸 low 넷의 고침(그 가운데 하나가 BL-276의 `note`의 문장이고 하나가 `context/evidence/P1-004M/README.md`의 한 문장이다). **BL-141의 닫음이 기대는 읽기**(그 항목의 출처는 reviewer가 medium으로 낸 것이고, 낸 쪽인 Codex CLI가 reviewer로서 닫은 기록은 없다)는 그 README의 "닫음이 기대는 것"에 적었다: 독립 리뷰가 본다. **하지 않은 것**: BL-109를 가르는 것과 task P1-004K의 DONE, BL-276의 닫음과 task P1-004M의 DONE, O1의 확인이 낸 새 low의 등록. 조정 agent가 이 PR 뒤의 기록에서 한다고 전했다.

**수와 번호.** 합친 tree의 registry는 `554d27e`와 수가 같았다(항목 284, 열린 것 239, task 66). 이 기록이 BL-141과 BL-182를 닫아 움직인 수: 열린 것 239 → 237, READY 26 → 24, VERIFIED_DONE 18 → 20, 열린 Medium 90 → 89, 열린 Low 97 → 96, 열린 `merge` 72 → 70, 목표가 P2인 열린 항목 109 → 107, 개발 task를 가리키는 열린 항목 46 → 44와 그 task 26 → 25. 항목의 수와 묶인 줄(1441)은 그대로다. 수를 적는 문장(감사 보고의 통계와 표, 인계, `context/PROJECT_STATUS.md`의 끝 줄)을 그 수로 고쳤고 `incremental_checks`에 줄 하나를 더했다. 이 task의 네 항목의 번호는 BL-281–BL-284 그대로다: main의 마지막 항목이 BL-280이 되어 그 다음이다(규칙 검사 R01 ok). 이 task의 항목 BL-026과 BL-031, 새 항목 넷은 고치지 않았다.

**branch와 CI.** 이 commit을 올린 다음 PR의 base를 `agent/P1-004J-1`에서 main으로 되돌린다. PR #57에서는 충돌하던 PR에 올린 commit에 CI run이 생기지 않았고 base를 되돌린 것도 run을 만들지 않았다: 이번에 run이 생기지 않으면 PR을 닫았다가 다시 열지 않고 조정 agent에게 알린다(조정 agent의 지시다). `agent/P1-004J-1`, `agent/P1-004M-1`, `agent/P1-004K-1`은 이 차례에 지우지 않았다.

**바꾼 파일**(기록의 commit. 모두 `context/` 아래다).

| 파일 | 바꾼 것 |
|---|---|
| `context/ACTIVE_TASKS.yaml` | task P1-005C의 `delivery`의 pr·ci·review(끝에 2026-12-26의 글)와 approval(승인의 기록): `status`는 IN_REVIEW 그대로다. task P1-004J의 `delivery`의 여섯 칸, `status`(DONE), `note`의 끝 |
| `context/BACKLOG.yaml` | BL-141과 BL-182의 닫음(상태, 비운 칸 다섯, `approval_status`, `related_pr`, `related_commit`, `verification_evidence`, `note`, `updated_at`. BL-141은 제목의 끝과 묶음의 줄 둘의 `evidence`도). BL-276의 `note`의 끝과 `updated_at`. 머리의 `updated`와 `incremental_checks`의 새 줄 |
| `context/audits/2026-12-23_BACKLOG_AUDIT.md` | 통계의 줄 다섯, 수를 적는 문장 하나, "개발은 시작할 수 있고 merge에 명시 승인이 필요한 것"의 제목의 수와 줄 둘(뺐다), "제안에서 개발 task로 바꾼 것"의 표의 P1-004J의 줄, 전체 표의 줄 둘, 새 절 "merge 뒤의 기록 (2026-12-26, `main` 14ac171)" |
| `context/HANDOFF.md` | "P1-005C 인계"와 "P1-004J 인계"의 맨 위 줄, "P1-004J 인계"의 문장 셋 뒤의 고침, 수를 적는 문장 셋 |
| `context/PROJECT_STATUS.md` | 끝의 줄 하나 |
| 이 문서 | 이 절 |
| [`registry_rules_check.txt`](registry_rules_check.txt), [`conservation_check.txt`](conservation_check.txt) | 이 tree에서 명령으로 다시 냈다 |
| `context/evidence/P1-004J/README.md` | 한 문장 뒤의 고침, "merge 뒤의 기록 (2026-12-26)" |
| `context/evidence/P1-004J/delivery_check.txt` | 새 파일 |
| `context/evidence/P1-004M/README.md` | 한 문장 뒤의 고침 |

이 commit 뒤에 `git diff origin/main...HEAD`가 보이는 파일은 23개다: 이 PR의 20개와, 이 기록이 더한 셋(`context/evidence/P1-004J/README.md`, `context/evidence/P1-004J/delivery_check.txt`, `context/evidence/P1-004M/README.md`). 나머지 기록 파일은 그 20개 안에 있다.

**돌린 것**(이 기록의 tree, commit 전. macOS arm64, 시스템의 python3, mise의 Go 1.27.5).

| 명령 | 결과 |
|---|---|
| `python3 context/evidence/OPS-009/registry_rules_check.py` | 종료 상태 0, `registry_rules_check: 284 items, 66 tasks`, `total flagged: 0`(R01 포함 규칙 스물일곱 모두 ok, 쓴 예외 넷). 출력을 다시 만들었다: `registry_rules_check.txt` |
| `python3 context/evidence/OPS-009/conservation_check.py` | 종료 상태 0, `flagged: 0`. 출력을 다시 만들었다: `conservation_check.txt` |
| `python3 scripts/validate_bundle.py` | 종료 상태 0, `PASS: 30 policies / 30 trace rows / 30 acceptance cases, all specs present; 8 phases; structured document parse and API references.` |
| `mise exec -- make docs-check` | 종료 상태 0(`Ran 66 tests`, `OK`) |
| `git diff --check` | 종료 상태 0, 출력 없음(새 파일 `context/evidence/P1-004J/delivery_check.txt`를 넣고 돌렸다) |
| `mise exec -- make check` | 종료 상태 0(96초. Go test의 package 25개 ok, 실패 없음. web의 test 77개 통과, python의 test 66개와 67개 통과). 이 절과 `context/evidence/P1-004J/README.md`의 새 절을 쓰기 전의 tree에서 돌렸다: 그 뒤에 바뀐 것은 `context/` 아래의 그 두 문서와 검사의 출력 둘뿐이고, 문서를 읽는 검사(위의 다섯)는 마지막 tree에서 다시 돌렸다 |
| 더한 줄의 비공개 정보 검사(`git diff 07d261b`의 더한 줄에서 host 이름, IP 주소, 계정 이름, home 경로를 찾았다) | 나온 것은 이 저장소의 공개 주소뿐이다(PR의 댓글의 URL 셋과 CI log에서 옮긴 Go module의 경로 하나). 계정의 이름은 "저장소 소유자의 계정"으로만 적었다 |

작성자의 확인이고 독립 리뷰가 아니다. **읽은 reviewer가 없는 commit**: main을 합친 `07d261b`와 이 기록의 commit. 제품 code와 test는 이 둘에서 바뀌지 않았다.

## Codex CLI의 `c4f4d8f` 리뷰를 기록에 넣음 (2026-12-26)

위 "merge의 차례의 준비 (2026-12-26)"을 쓴 agent(Claude)가 조정 agent의 지시로 적었다. 독립 리뷰가 아니다. 바꾼 것은 기록뿐이다(`context/` 아래). merge하지 않았다.

**무엇이 틀렸는가.** 이 README의 "commit 범위마다의 리뷰 기록"의 둘째 줄과 "merge의 차례의 준비 (2026-12-26)"의 문단 "읽은 reviewer에 대하여 조정 agent가 볼 것", task P1-005C의 `delivery.review`, `context/HANDOFF.md`의 P1-005C의 글, PR의 본문의 "리뷰의 구성"은 조정 agent의 commit 셋(`c1316cd`, `35021ef`, `6bac8fd`)을 Codex CLI가 읽은 리뷰가 없다고, 또는 그 보고서를 받지 못했다고 적는다. 그 리뷰는 있었다. 보고서는 조정 agent의 다른 작업 directory에 있었고, 앞의 절을 쓴 agent는 그 자리를 찾지 않은 채 "받지 못했다"고 적었다. 조정 agent가 자리를 알려 주어 이번에 보고서 전체를 읽었다(보고서는 저장소에 없다). 앞의 글은 지우지 않았다: 자리마다 2026-12-26의 글을 더해 지난 글임을 적었다. "아직 없다"는 그 줄을 쓴 commit `c4f4d8f`의 때에는 맞는 글이었다: 그 리뷰는 그 commit을 head로 하여 돌았다.

**보고서가 적는 것.** 아래는 보고서에서 옮긴 줄이다. 이 절의 작성자의 판정이 아니고, 보고서의 까닭의 글은 옮기지 않았다.

- reviewer: Codex CLI. 그 commit 셋을 쓴 쪽(Claude Code)과 다른 공급자다.
- 때: 2026-12-25(조정 agent가 전한 날짜다. 보고서에는 날짜가 없다).
- 판정의 줄(머리): "**VERDICT: PASS**", "No high or medium findings. Two low findings remain. **Explicit owner approval is still required before merge.**"
- 판정의 줄(마지막 줄): "**VERDICT: PASS — 0 high, 0 medium, 2 low. Owner approval pending.**"
- 본 head와 범위의 표:

```
| Review scope | Confirmed |
| HEAD | `c4f4d8ff8e6cb98bd2ee9b9e1e266debf52d0b91` |
| Baseline | `e0dfb15` |
| Coordinator commits | `c1316cd`, `35021ef`, `6bac8fd` |
| Policies | POL-001, POL-019 |
| Backlog | BL-026, BL-031 |
```

- 자기 판정의 밖이라고 적은 것: "The implementation commits and subsequent registry, task-record and ledger commits remain outside this review’s verdict under ADR-027."
- 스스로 돌려 보지 않았다고 적은 것: "**Not independently checked** — Go test execution, PostgreSQL execution, mutation execution, original reviewer reports, GitHub CI, PR contents and merge protections."

**범위마다 누가 읽었는가(이 절을 쓴 때).** commit은 `git log --first-parent 6bac8fd..HEAD`와 그 앞의 다섯에서 옮겼다. 위 "commit 범위마다의 리뷰 기록"의 표를 이 표가 잇는다.

| commit | 쓴 쪽 | 다른 공급자의 reviewer | 같은 쪽(Claude)의 새 문맥 reviewer |
|---|---|---|---|
| `d4bac93`, `ec100ca`(구현과 1차 뒤의 수정) | Codex CLI | Claude Code의 새 문맥 reviewer A·B가 다른 공급자다: 1차 `c1316cd`에서 FAIL·FAIL, 2차 `6bac8fd`에서 PASS·PASS | 해당 없음 |
| `c1316cd`, `35021ef`, `6bac8fd`(조정 agent: 증거의 실행 결과와 ADR-012에 더한 문장 둘) | Claude Code | **Codex CLI가 `c4f4d8f`에서 읽었다: PASS, high·medium 없음, low 2**(위의 인용) | reviewer A·B가 1차와 2차에 그 head의 일부로 읽었다(위 표의 글) |
| `12ade14`(main `e0dfb15`의 병합), `2098ce6`, `29b6c4e`, `c4f4d8f`, `e18cf80`, `f9a6662`, `5309af0`(PR #57의 branch의 병합), `554d27e` (기록을 적은 agent) | Claude Code | `c4f4d8f`의 리뷰는 기록의 commit을 자기 판정의 밖이라고 적는다(위의 인용). 이 commit들은 기록 확인 리뷰에서 Codex CLI가 `554d27e`에서 읽었다: PASS(범위의 글은 PR의 본문의 "기록 확인 리뷰 (2026-12-26)": `6bac8fd..554d27e`의 기록 commit과 merge `5309af0`). **(2026-12-26 고침, Codex CLI가 `47b8a6d`의 기록 확인 리뷰에서 낸 L2: 이 행의 첫 칸의 `12ade14`는 `554d27e`의 리뷰가 읽은 commit으로 적을 수 없다. 그 리뷰의 범위의 글과 두 보고서는 기록 commit들과 merge `5309af0`을 이름하고 `12ade14`를 이름하지 않는다. `12ade14`는 그때의 main `e0dfb15`를 바꾸지 않고 들인 병합이다: 충돌을 푼 줄이 없고(`git show --cc 12ade14`가 비어 있다), 첫 부모와의 차이가 main에서 온 것과 같다(`git diff --stat 12ade14^1 12ade14`와 `git diff --stat 6bac8fd...e0dfb15`가 같다: 파일 37개). 그것을 따로 읽었다는 리뷰의 증거를 찾지 못했다: 이 행에서 `12ade14`를 뺀 것으로 읽는다. 아래 문단의 "병합"도 `5309af0`이다.)** | Claude Code의 새 문맥 reviewer가 `554d27e`에서: PASS (2026-12-26 고침: 왼쪽 칸과 같다. 그 보고서도 `12ade14`를 이름하지 않는다) |
| `07d261b`(main `14ac171`의 병합), `a9636b8`, 이 절의 commit | Claude Code | 없다 | 없다 |

앞의 절이 조정 agent에게 물은 것(그 commit 셋을 Codex CLI가 읽었는가)의 답은 "읽었다"이다. Claude Code가 쓴 범위 가운데 `554d27e`까지는 그 범위를 쓰지 않은 공급자(ADR-027 적용 세부 1의 첫 reviewer의 자리)가 읽은 리뷰가 있다: 조정 agent의 셋은 `c4f4d8f`에서, 그 뒤의 기록 commit과 병합은 `554d27e`에서.

**low 둘과 지금.** 조정 agent의 지시대로 지적마다 뒤의 commit이 고쳤는지, registry의 줄이 지니는지를 보았다. 어느 쪽도 아닌 것에 처분을 지어 적지 않았다. 지적의 이름, 자리, 처분의 글은 보고서의 것이다(자리의 행 번호는 `c4f4d8f`의 것이고 그 행들은 지금도 같은 행에 있다).

| 지적 | 보고서가 적은 자리와 처분 | 뒤의 commit이 고쳤는가 | registry의 줄이 지니는가 | 지금 |
|---|---|---|---|---|
| L1 (Low) "The approval summary overgeneralizes the 503 condition" | 자리: `docs/adr/ADR-012.md:78`, `context/evidence/P1-005C/README.md:194`. 처분: "Low, clarify in the owner approval request. The surrounding ADR and evidence already establish the correct scope, so this does not block merge independently." | 아니다. `git diff c4f4d8f HEAD -- docs/adr/ADR-012.md`가 비어 있고, 이 README의 194행은 `c4f4d8f`의 것과 같다. PR의 본문의 "승인" 문단도 194행과 같은 문장을 지닌다("겹친 두 번째 요청이 3초 뒤 503을 받는다"). 승인의 기록인 PR의 댓글(issuecomment-8079136355)은 승인 범위를 "lock 대기 3초 한도 및 retryable 503 반환"으로 적는다: 그것이 보고서가 말한 승인 요청에서의 분명히 함인지는 이 절이 판정하지 않는다 | 아니다. BL-026, BL-031, BL-281–BL-284의 칸과 줄에서 그 문장을 다루는 것을 찾지 못했다. BL-282의 수용 기준 (가)와 줄 "PR #58 독립 리뷰 1차 / reviewer A L2"는 다른 지적이다(한도가 지난 것을 호출자의 기한과 가르는 오류) | **열린 low다.** 고친 것도 등록한 것도 없다. 뒤의 기록이 다룬다 (2026-12-26 고침: 등록했다. BL-282의 줄 `PR #58 Codex CLI 리뷰(c4f4d8f) / L1`. 아래 "기록 확인 리뷰(47b8a6d)의 지적을 고침 (2026-12-26)") |
| L2 (Low) "The reported test duration is not an isolated lock-wait measurement" | 자리: `context/evidence/P1-005C/README.md:180,186`. 처분: "Low, backlog documentation clarification. Identify 3.58–3.61 seconds explicitly as whole-test duration. The recorded results support the functional conclusion." | 아니다. 이 README의 180행과 186행은 `c4f4d8f`의 것과 같다 | 아니다. registry에 "3.58"이 없다. `TestCreateProjectKeyTimeout`을 이름하는 것은 BL-031의 줄 "p1005b-open-tenant / 한계 14 (의심)"의 `evidence`와 BL-281의 수용 기준 (6)이고, 둘은 다른 것을 적는다(그 test가 무엇을 보는가, 멈춘 장비에서 시간에 기대어 실패하는가) | **열린 low다.** 고친 것도 등록한 것도 없다. 뒤의 기록이 다룬다 (2026-12-26 고침: 등록했다. BL-281의 줄 `PR #58 Codex CLI 리뷰(c4f4d8f) / L2`. 아래 같은 절) |

**장부.** [`review_findings.json`](review_findings.json)의 `rounds`, `findings`, `observations`에는 이 회차를 더하지 않았다. 조정 agent가 준 가름이다: task P1-004J의 장부가 PR #57의 같은 꼴의 회차(조정 agent의 commit을 Codex CLI가 읽은 회차)를 어떻게 했는지 보고 같게 한다. `main`(14ac171)의 `context/evidence/P1-004J/review_findings.json`의 `rounds`는 셋이고(Claude reviewer A·B의 1차–3차: `90b5ac3`, `234c3dc`, `0f0b487`) 그 회차는 거기에 없다. 이 장부도 `554d27e`의 회차를 더하지 않았다(위 절). 장부에서 바뀐 것은 `note`의 끝에 더한 2026-12-26의 글뿐이다("그 리뷰(Codex CLI)는 아직 없다"가 지난 글이라는 것). low 둘은 장부에 없고 위 표에 있다. PR #57의 그 회차가 task P1-004J의 기록(`main`)에 적혀 있지 않은 것은 이 PR에서 고치지 않았다: 조정 agent에게 알렸고 뒤의 기록의 몫이다. **(2026-12-26 고침: 이 문단의 처리는 틀렸다. 두 reviewer가 `47b8a6d`에서 그것을 냈다: task P1-004J의 장부의 빠짐은 예외의 근거가 아니다. 이 장부에 3차–5차를, 그 task의 장부에 4차–8차를 더했다: 아래 "기록 확인 리뷰(47b8a6d)의 지적을 고침 (2026-12-26)".)**

**하지 않은 것.** low 둘을 고치지 않았고 registry에 등록하지 않았다(`context/BACKLOG.yaml`은 이 commit에서 바뀌지 않았다: 항목 284개, 열린 것 237개 그대로다). **(2026-12-26 고침: 등록하지 않고 둔 것이 `47b8a6d`의 기록 확인 리뷰의 지적이다. 그 뒤의 commit에서 등록했다: 아래 절.)** task P1-005C의 상태(IN_REVIEW)와 `delivery.review`의 머리(PENDING)는 그대로다. 제품 code, test, `docs/adr/ADR-012.md`는 바뀌지 않았다.

**바꾼 파일**(이 commit).

| 파일 | 바꾼 것 |
|---|---|
| 이 파일 | "기록의 commit"의 2, "commit 범위마다의 리뷰 기록"의 둘째 줄의 세 칸, "읽은 reviewer에 대하여 조정 agent가 볼 것"의 끝에 2026-12-26의 글. 이 절 |
| `context/ACTIVE_TASKS.yaml` | task P1-005C의 `delivery.review`의 끝에 2026-12-26의 글(다른 칸과 다른 task는 그대로다) |
| `context/HANDOFF.md` | "P1-005C 인계"의 2026-12-26의 글의 "조정 agent가 볼 것" 뒤와 2026-12-25의 글의 "그 Codex CLI의 리뷰는 아직 없다" 뒤에 2026-12-26의 글 |
| `context/PROJECT_STATUS.md` | 2026-12-25의 P1-005C의 줄의 "그 Codex CLI의 리뷰는 아직 없다" 뒤에 2026-12-26의 글(마지막 줄과 그 수는 그대로다) |
| `context/audits/2026-12-23_BACKLOG_AUDIT.md` | "task P1-005C의 기록"의 "그 리뷰(Codex CLI)는 아직 없다" 뒤에 2026-12-26의 글(수와 표는 그대로다) |
| `review_findings.json` | `note`의 끝에 2026-12-26의 글 |
| `registry_rules_check.txt`, `conservation_check.txt` | 바뀌지 않았다. 두 검사를 이 tree에서 다시 돌린 출력이 둔 파일과 byte까지 같다(`cmp`): 이 commit에 들어 있지 않다 |

**돌린 것**(이 절을 쓴 tree에서. macOS arm64).

| 명령 | 결과 |
|---|---|
| `python3 context/evidence/OPS-009/registry_rules_check.py` | 종료 상태 0, `registry_rules_check: 284 items, 66 tasks`, `total flagged: 0` |
| `python3 context/evidence/OPS-009/conservation_check.py` | 종료 상태 0, `flagged: 0` |
| `python3 scripts/validate_bundle.py` | 종료 상태 0, `PASS` |
| `mise exec -- make docs-check` | 종료 상태 0(`Ran 66 tests`, `OK`) |
| `git diff --check` | 종료 상태 0, 출력 없음 |
| 세 JSON 파일(`context/BACKLOG.yaml`, `context/ACTIVE_TASKS.yaml`, `review_findings.json`)의 읽기와 앞의 commit(`a9636b8`)의 것과의 견줌 | 모두 읽힌다. registry는 같다. task 목록에서 다른 것은 task P1-005C의 `delivery.review` 하나이고 앞의 값이 새 값의 앞부분이다. 장부에서 다른 것은 `note` 하나이고 앞의 값이 새 값의 앞부분이다 |
| 더한 줄의 비공개 정보 검사(`git diff a9636b8`의 더한 줄에서 host 이름, IP 주소, e-mail 주소, 계정 이름, home 경로와 임시 경로를 찾았다) | 더한 줄 84개에서 나온 것은 이 저장소의 공개 주소 하나뿐이다: task 목록의 한 줄이 통째로 다시 적히면서 함께 든 앞의 글의 PR 댓글 URL이고, 이 commit이 더한 글자에는 없다(낱말 단위로 견준 diff에서 0) |
| `mise exec -- make check` | 돌리지 않았다: `context/` 밖에서 바뀐 것이 없다(`git diff --stat a9636b8 -- . ':!context'`가 비어 있다) |

작성자의 확인이고 독립 리뷰가 아니다. **읽은 reviewer가 없는 commit**: main을 합친 `07d261b`, 기록의 commit `a9636b8`, 이 절의 commit. 제품 code와 test는 이 셋에서 바뀌지 않았다. (2026-12-26 고침: 그 셋은 그 뒤 기록 확인 리뷰가 `47b8a6d`에서 읽었다. 둘 다 FAIL이다: 아래 절.)

## 기록 확인 리뷰(47b8a6d)의 지적을 고침 (2026-12-26)

기록을 쓴 agent가 조정 agent의 지시로 적었다. 독립 리뷰가 아니다: 이 절의 commit은 아직 어느 reviewer도 읽지 않았다. 보고서 아홉(이 PR과 PR #57의 리뷰 여덟, B-M4의 확인 하나)은 저장소에 없고 조정 agent의 작업 directory에 있다: 전문을 읽고 옮겼다. 따옴표 안의 영어 문장은 보고서의 글 그대로다(굵게 적는 표시만 뺐다).

**무엇이 있었는가.** 기록 확인 리뷰 둘이 `47b8a6d`에서 이 PR의 `554d27e..47b8a6d`(merge `07d261b`, 기록 commit `a9636b8`과 `47b8a6d`)를 읽었다. 둘 다 merge `07d261b`가 잃은 것 없이 합쳐졌다고 적었고, 둘 다 기록에 대해 FAIL을 냈다.

| reviewer | 판정 | 지적 |
|---|---|---|
| Codex CLI | "VERDICT: FAIL". 끝 줄: "Merge remains blocked by M1 and M2." | medium 2(M1, M2), low 2(L1, L2) |
| Claude Code의 새 문맥 reviewer("Claude Code, fresh context, read-only") | "VERDICT: FAIL" | medium 1(M1: Codex CLI의 M2의 한 부분과 같은 것이다), low 3(L1, L2, L3) |

**뿌리.** 리뷰의 장부와 registry를 ADR-036 적용 세부 5대로 지키지 않았다. 그 세부는 회차마다 장부에 적고, 지적마다 처분을 적고(그 reviewer가 닫았는가, 어디서 고쳤는가, 어느 항목으로 등록했는가), 고치지 않은 low를 그 PR이 merge되기 전에 등록하게 한다. `47b8a6d`의 기록은 Codex CLI의 `c4f4d8f` 리뷰를 README에만 옮기고 장부에 회차를 더하지 않았으며, 그 low 둘을 "열린 low … 뒤의 기록이 다룬다"로 두었다. task P1-004J의 장부가 같은 꼴의 회차를 지니지 않는 것을 따른 것이었는데, 그것도 같은 빠짐이었다. 그래서 고친 것은 지적 하나하나가 아니라 두 장부와 registry다.

**지적마다 한 것.** 처분의 글 전체는 [장부](review_findings.json)의 5차에 있다. "고쳤다"는 닫은 것이 아니다: 낸 reviewer가 닫는다.

| 지적 | reviewer가 적은 것 | 한 것 |
|---|---|---|
| Codex CLI M1 (medium) | "BL-141 was closed without the originating reviewer's confirmation". "Required correction: Obtain qualifying reviewer confirmation of B-M4 or undo the premature completion records." | 앞의 길. 조정 agent가 B-M4의 확인을 새 문맥의 Claude reviewer에게 맡겼고 그 reviewer가 main `14ac171`에서 "B-M4: CLOSED"로 냈다. BL-141의 `verification_evidence`와 `note`, [P1-004J의 증거](../P1-004J/README.md)의 "Codex CLI의 `14d4b8a` 리뷰와 B-M4의 확인 (2026-12-26)", 그 task의 장부(8차와 `confirmations`)에 누가, 어느 commit에서, 무엇을 돌리고 무엇을 하지 않았는지를 옮겼다. task P1-004J의 DONE과 BL-141·BL-182의 VERIFIED_DONE은 그대로다. **확인한 것은 B-M4를 낸 reviewer가 아니다**(아래 "B-M4의 확인에 대하여") (2026-12-26 고침: 이 확인은 기술적 증거이고 B-M4의 닫음이 아니다. PR #58의 `e90486c`의 재확인에서 두 reviewer가 그렇게 냈다. 닫음은 그 뒤 B-M4를 낸 reviewer의 자리에서 Codex CLI가 냈다(main `14ac171`, "B-M4: CLOSED"): 아래 "재확인(e90486c)의 지적을 고침과 B-M4의 닫음 (2026-12-26)".) |
| Codex CLI M2 (medium) | "Review rounds and undisposed findings are omitted from the required ledger". "Required correction: Record the missing applicable rounds and dispositions. Register unresolved lows in `BACKLOG.yaml` or document actual fixes awaiting reviewer confirmation. Preserve the original severities. Reconcile the analogous omission in the #57 after-merge record." | 이 장부에 회차 셋, task P1-004J의 장부에 회차 다섯을 더했다(아래 표). 고치지 않은 low 여섯을 줄로 등록했다(아래 표). 심각도는 reviewer가 준 그대로다 |
| Codex CLI L1 (low) | "BL-276 still names a satisfied dependency as its blocker". "Reconcile these fields in the planned P1-004M follow-up. This finding does not authorize closing O1 or changing its severity." | BL-276의 `dependencies`와 `activation_condition`을 날짜를 단 글로 고쳐 적었다: 지금 기다리는 것은 닫는 기록이다(PR #56과 #59는 main에 들어왔고 O1은 2026-12-26에 새 문맥의 reviewer가 닫았다고 확인했다) (2026-12-26 고침, 재확인(`e90486c`)의 Codex CLI N3과 Claude reviewer L-1: 그 확인은 O1을 낸 reviewer의 것이 아니다. 기술적 증거이고 O1의 닫음이 아니다. BL-276의 두 칸을 다시 고쳐 적었다: 아래 "재확인(e90486c)의 지적을 고침과 B-M4의 닫음 (2026-12-26)"). 앞의 글은 두 칸에 그대로 남겼다. **상태는 BLOCKED 그대로다**: READY로 바꾸면 규칙 검사가 건다(아래 "돌린 것"). O1을 닫지 않았고 심각도를 바꾸지 않았다. reviewer는 뒤의 P1-004M의 기록에서 하라고 적었다: 칸의 글만 여기서 고쳤다(조정 agent의 지시) |
| Codex CLI L2 (low) | "The corrected review coverage table overstates the cited scope". "Describe `12ade14` as an unchanged main integration unless separate review evidence establishes its inclusion." | 위 "범위마다 누가 읽었는가"의 셋째 행에 날짜를 단 고침을 달았다: `12ade14`는 main을 바꾸지 않고 들인 병합이고 `554d27e`의 리뷰가 읽은 commit에서 뺐다 |
| Claude reviewer M1 (medium) | "the two open lows from the Codex CLI review of c4f4d8f are left unregistered". "(a) register two items … or (b) fix the two doc lines … and have Codex close them." | (a)의 길로 등록했다. 다만 새 항목 둘이 아니라 있는 항목의 줄 둘이다(아래 표와 "줄로 둔 까닭") |
| Claude reviewer L1 (low) | "the BL-141 closing reading is defensible but not established; one follow-up needed". "either ask Codex to confirm the B-M4 fix at 14ac171, or put the reading to the owner as a question." | Codex CLI의 M1과 같은 변경이다. reviewer가 든 두 길과 같지는 않다: 확인한 것은 Codex가 아니고 소유자에게 물은 것도 아니다 |
| Claude reviewer L2 (low) | "task P1-004K and P1-004M still IN_REVIEW with merged YES". "Not a blocker. The later record needs to do it." | 하지 않았다(조정 agent의 지시: BL-109를 가르는 것과 task P1-004K의 DONE, BL-276의 닫음과 task P1-004M의 DONE은 뒤의 기록 하나가 한다). 새 줄을 만들지 않았다: 그 일은 BL-276의 `dependencies`와 `activation_condition`이 이제 글로 적는다("닫는 기록을 기다린다 …"). 장부는 그것을 그 항목이 지니는 것으로 적었고 줄이 아니라고 밝혔다 |
| Claude reviewer L3 (low) | ""열은 합칠 때 git이 낸 충돌 목록의 수다" is only partly checkable" | 위 "merge의 차례의 준비"의 그 문장 뒤에 날짜를 단 글을 더했다: 열은 합칠 때 git이 충돌로 꼽은 목록에서 센 수이고 그 열 파일을 적었다 |

**장부에 더한 회차.**

| 장부 | 회차 | head | 누가 | 판정 | 지적과 처분 |
|---|---|---|---|---|---|
| [P1-005C](review_findings.json) | 3차 | `c4f4d8f` | Codex CLI(조정 agent의 commit `c1316cd`, `35021ef`, `6bac8fd`) | PASS | L1, L2(low): 등록(BL-282, BL-281) |
| P1-005C | 4차 | `554d27e` | Codex CLI, Claude reviewer(기록 확인) | PASS, PASS | Codex CLI의 low 하나(두 PR의 본문): 고쳤다(PR의 본문), 확인 전. Claude reviewer L2(low: 번호만 옮긴 commit): 등록(BL-281) |
| P1-005C | 5차 | `47b8a6d` | Codex CLI, Claude reviewer(기록 확인) | FAIL, FAIL | 위 표의 여덟. 닫힌 것은 없다: 일곱은 고쳤고 확인 전, 하나(Claude reviewer L2)는 BL-276이 지닌다 |
| [P1-004J](../P1-004J/review_findings.json) | 4차 | `14d4b8a` | Codex CLI(조정 agent의 commit `90b5ac3`, `234c3dc`, `0f0b487`, `216b5a6`) | PASS | L1–L3(low): 등록(BL-279) |
| P1-004J | 5차 | `c91ee52` | Codex CLI, Claude reviewer(기록 확인) | PASS, PASS | Codex CLI의 low 둘: 그 reviewer가 6차에서 고침을 확인했다("four corrections confirmed"). Claude reviewer L1, L3: 고쳤다(그 reviewer가 6차에서 고친 것을 보았다고 적었다. 닫는다는 낱말은 없다). L2(번호만 옮긴 commit): 등록(BL-281의 같은 줄) |
| P1-004J | 6차 | `e9249b1` | Codex CLI, Claude reviewer(기록 확인) | PASS, PASS | Codex CLI의 low 둘: 그 reviewer가 `47b8a6d`에서 고침을 확인했다("I verified the earlier corrections …"). Claude reviewer L1(BL-276), L2(여덟 파일): 고쳤다, 확인 전 |
| P1-004J | 7차 | `47b8a6d` | 이 PR의 5차와 같은 리뷰 | FAIL, FAIL | 지적은 이 장부의 5차에 있다(다시 적지 않았다) |
| P1-004J | 8차 | main `14ac171` | Claude reviewer(새 문맥, B-M4의 확인) | "B-M4: CLOSED" | `confirmations`에 있다. 관찰 하나(low, 새 것 아님: BL-279가 이미 지닌다) (2026-12-26 고침: 이 회차는 기술적 증거다. 닫음은 그 장부의 10차와 `closings`다) |

이 장부는 rounds 2 → 5, findings 21 → 33, observations 15 → 18이 되었다. task P1-004J의 장부는 rounds 3 → 8, findings 34 → 46, observations 26 → 28이고 `confirmations`(하나)가 생겼다. 앞의 줄들은 바꾸지 않았다. 처분을 적은 법: 지적을 낸 reviewer가 제 지적의 고침을 확인했다고 적은 것만 `closed_by_reviewer`다(Codex CLI의 넷: 그 reviewer의 낱말은 confirmed와 verified다). (2026-12-26 고침, 재확인(`e90486c`)의 Codex CLI N1: 이 법이 틀렸다. 고침을 확인했다는 글은 닫음이 아니다. 그 넷의 출처 가운데 하나(`e9249b1`의 보고서)는 스스로 이렇게 적는다: "These are confirmations of the corrections within this review’s scope. Formal closure remains with the reviewers who raised the findings." 그 문장을 옮기지 않고 "confirmed"만 옮겼다. 넷을 그 reviewer 자신의 공식 처분으로 다시 적었다(둘은 "CLOSED", 둘은 "NOT CLOSED"): 아래 "재확인(e90486c)의 지적을 고침과 B-M4의 닫음 (2026-12-26)".) 다른 reviewer가 본 것, 고친 것을 보았다고만 적은 것은 닫음으로 적지 않았다.

**registry에 등록한 줄 여섯.** 새 항목은 만들지 않았다(조정 agent가 새 항목이 필요하면 쓰라고 준 번호 BL-285, BL-286과 그 뒤의 번호는 쓰지 않았다). 항목은 284개 그대로다.

| 지적 (reviewer가 준 심각도) | 뒤의 commit이 고쳤는가 | 둔 항목과 줄 | 그 항목에 둔 까닭 |
|---|---|---|---|
| Codex CLI `c4f4d8f` L1 (low): 승인의 글이 503의 조건을 넓게 적는다 | 아니다(`docs/adr/ADR-012.md`는 `c4f4d8f`와 같고 이 파일의 194행도 같다) | BL-282 `PR #58 Codex CLI 리뷰(c4f4d8f) / L1`. 수용 기준 (라) | 고치는 글이 승인된 ADR-012의 글이어서 승인 구분이 `merge`여야 한다. BL-282는 이 PR의 lock 대기 한도가 남긴 것을 지니고 `source_adr`이 그 문장의 자리를 이미 이름한다. `approval_reason`과 `approval_basis`(지시 23 §6의 "문서와 실제 구현의 불일치 해소")에 그 줄의 몫을 더했다 |
| Codex CLI `c4f4d8f` L2 (low): 증거가 적은 test의 시간은 lock 대기만을 잰 값이 아니다 | 아니다(이 파일의 180·186행이 `c4f4d8f`와 같다) | BL-281 `PR #58 Codex CLI 리뷰(c4f4d8f) / L2`. 수용 기준 (9) | 고치는 것이 증거 README의 글이다. BL-281은 이 PR의 리뷰가 남긴 test와 증거의 일을 지니고(`protected_reading.changes`가 "측정의 기록"과 증거 directory의 README를 든다) 승인 구분이 `no`다 |
| Claude reviewer `554d27e` L2 (low): 번호만 옮긴 commit `4a8e61a`, `f9a6662`는 그것 하나만으로는 R01이 통과하지 않는다 | 고칠 수 없다(지나간 commit) | BL-281 `PR #58 기록 확인 리뷰(554d27e) / Claude reviewer L2`. 수용 기준 (10) | 앞의 기록이 "고칠 수 없어 두었다"로만 적고 등록하지 않았다: 같은 빠짐이어서 함께 등록했다. 남은 일은 merge 뒤의 기록이 그 commit이 main의 이력에 없음을 적는 것이다(`4a8e61a`는 지금 없다: `git merge-base --is-ancestor 4a8e61a origin/main`이 1) |
| Codex CLI `14d4b8a` L1 (low): ADR-026이 Ctrl-C의 두 결과의 잦기를 증거보다 많이 말한다 | 아니다(`docs/adr/ADR-026.md`는 `14d4b8a`와 main `14ac171`이 같다) | BL-279 `P1-004J Codex CLI 리뷰(14d4b8a) / L1 (low)` | 셋 모두 backup 명령의 진단 문장을 적은 ADR-026과 복구 runbook 3단계의 글이다. BL-279는 그 글을 고치는 것을 이미 `approval_reason`과 `approval_basis`에 든다. **늦은 등록이다**: PR #57은 이 등록 없이 main에 들어갔다 |
| Codex CLI `14d4b8a` L2 (low): 운영자가 준 경로의 예외가 너무 넓게 적혀 있다 | 아니다(같다) | BL-279 `P1-004J Codex CLI 리뷰(14d4b8a) / L2 (low)` | 위와 같다. reviewer가 함께 보라고 한 B-N6은 같은 항목의 줄 `P1-004J 2차 / reviewer B N6 (note)`다 |
| Codex CLI `14d4b8a` L3 (low): 되풀이되는 신호의 안내가 저장소가 있다고 전제한다 | 아니다(`docs/runbooks/RECOVERY.md`의 183행이 같다) | BL-279 `P1-004J Codex CLI 리뷰(14d4b8a) / L3 (low)` | 위와 같다 |

**줄로 둔 까닭.** registry의 항목은 한 변경으로 고칠 수 있는 일의 묶음이고 reviewer가 남긴 low는 그 묶음의 줄로 둔다(BL-279, BL-281, BL-282가 그렇게 만들어진 항목이다). 여섯 가운데 다섯은 그 항목들이 이미 고치기로 한 글의 줄이고, 줄마다 승인 구분을 보았다(승인된 ADR의 글에 닿는 줄은 `merge`인 항목에만 두었다). 항목의 수용 기준, 계기, `authorization_reading`, 근거에 더한 줄의 몫을 날짜를 달아 더했다. 이 가름이 reviewer가 적은 "register two items"를 채우는지는 그 reviewer가 본다.

**수.** 묶인 줄 1441 → 1447(BL-279 23 → 26, BL-281 9 → 11, BL-282 4 → 5). 항목 284, 열린 것 237, 상태·우선순위·목표·승인 구분마다의 수는 그대로다: 인계, 상태 문서, 감사 보고서의 수의 문장은 바뀌지 않았다. registry의 `incremental_checks`에 이 변경의 줄을 더했다(27번째).

**B-M4의 확인에 대하여.** B-M4를 낸 reviewer는 Codex CLI다(task P1-004C의 리뷰). 그 수정을 구현한 것도 Codex CLI다(task P1-004J). 구현한 공급자는 자기 변경을 리뷰하지 않으므로(ADR-027) 확인은 다른 공급자의 새 문맥 reviewer(Claude)가 했다. 조정 agent의 결정이고 O1의 확인과 같은 방식이다. **이 확인이 "결함을 낸 reviewer가 닫는다"는 규칙을 채우는지는 이 기록이 판정하지 않는다: 이 기록을 다시 보는 두 reviewer가 판정한다.** 채우지 않는다고 나오면 task P1-004J를 IN_REVIEW로, BL-141과 BL-182를 READY로 되돌린다(PR #57의 merge, 승인, CI의 사실은 남긴다). 확인이 돌린 것과 하지 않은 것은 [P1-004J의 증거](../P1-004J/README.md)의 "Codex CLI의 `14d4b8a` 리뷰와 B-M4의 확인 (2026-12-26)"에 보고서의 글로 있다. (2026-12-26 고침: 판정이 났다. 재확인(`e90486c`)에서 두 reviewer 모두 채우지 않는다고 냈다(Codex CLI: M1 "NOT CLOSED". Claude reviewer: M-A, medium). "O1의 확인과 같은 방식"이라는 글도 같은 까닭으로 닫음의 근거가 되지 못한다. 되돌리지는 않았다: 둘이 앞세운 길대로 Codex CLI가 B-M4를 낸 reviewer의 자리에서 고친 diff를 다시 보고 닫았다. 위의 "확인"은 기술적 증거로 읽는다. 아래 "재확인(e90486c)의 지적을 고침과 B-M4의 닫음 (2026-12-26)".)

**하지 않은 것.** low 여섯을 고치지 않았다(등록했다). 제품 code, test, `docs/` 아래의 파일은 바뀌지 않았다. BL-109를 가르는 것과 task P1-004K의 DONE, BL-276의 닫음과 task P1-004M의 DONE, O1의 확인이 낸 새 low의 등록은 하지 않았다(뒤의 기록). BL-276의 `target_milestone`의 글도 그대로다. task P1-004M의 장부와 task P1-004K의 장부에 그 PR들의 기록 확인 리뷰의 회차가 있는지는 이 변경에서 고치지 않았다: task P1-004M의 장부의 회차는 넷(`3c7a872`까지)이고 그 PR의 기록 확인 리뷰의 회차가 없다. 조정 agent에게 알렸다. task P1-005C의 상태(IN_REVIEW)와 `delivery.review`의 머리(PENDING)는 그대로다.

**바꾼 파일**(이 commit).

| 파일 | 바꾼 것 |
|---|---|
| `context/BACKLOG.yaml` | BL-279(줄 셋과 수용 기준·근거·읽기의 덧붙임), BL-281(줄 둘, 수용 기준 (9)·(10)), BL-282(줄 하나, 수용 기준 (라), `approval_basis` 하나), BL-276(`dependencies`, `activation_condition`, `note`), BL-141(`verification_evidence`, `note`), `incremental_checks`에 한 줄. 다른 항목과 상태는 그대로다 |
| `review_findings.json` | 3차–5차, 지적 열둘, 관찰 셋, `note`의 덧붙임 |
| `../P1-004J/review_findings.json` | 4차–8차, 지적 열둘, 관찰 둘, `confirmations`, `note`의 덧붙임 |
| 이 파일 | 날짜를 단 고침 여덟 자리와 이 절 |
| `../P1-004J/README.md` | 날짜를 단 고침과 "Codex CLI의 `14d4b8a` 리뷰와 B-M4의 확인 (2026-12-26)" |
| `context/ACTIVE_TASKS.yaml` | task P1-005C의 `delivery.ci`와 `delivery.review`, task P1-004J의 `delivery.review`의 끝에 2026-12-26의 글. 상태와 다른 칸은 그대로다 |
| `context/HANDOFF.md`, `context/PROJECT_STATUS.md`, `context/audits/2026-12-23_BACKLOG_AUDIT.md` | 이 변경의 글(인계의 두 절의 첫 줄, 상태 문서의 마지막 줄, 감사 보고서의 "task P1-005C의 기록"의 끝 절과 날짜를 단 고침 하나) |
| `registry_rules_check.txt` | 이 tree에서 다시 돌린 출력(줄 다섯이 다르다: BL-279·BL-281·BL-282의 읽기의 글과 `members = 1447`). `conservation_check.txt`는 다시 돌린 출력이 둔 파일과 byte까지 같아 바뀌지 않았다 |

**돌린 것**(이 절을 쓴 tree에서. macOS arm64).

| 명령 | 결과 |
|---|---|
| `python3 context/evidence/OPS-009/registry_rules_check.py` | 종료 상태 0, `registry_rules_check: 284 items, 66 tasks`, `total flagged: 0`. 출력의 `members = 1447`. 처음 돌렸을 때 R26이 하나를 걸었다(BL-281의 새 줄이 결정 항목의 번호를 이름했다): 줄의 글을 고쳤다(그 번호를 적지 않고 "PR #58의 새 항목 넷"으로) |
| `python3 context/evidence/OPS-009/conservation_check.py` | 종료 상태 0, `flagged: 0` |
| 두 검사의 출력과 둔 파일의 견줌(`cmp`) | 다시 돌린 출력이 이 commit의 `registry_rules_check.txt`와 byte까지 같다(이 commit에서 바뀐 파일이다: 줄 다섯이 다르다). 보존 검사의 출력은 앞의 `conservation_check.txt`와 byte까지 같아 이 commit에 들어 있지 않다 |
| BL-276을 READY로 바꾼 사본에서의 규칙 검사(상태 READY, `dependencies` 빈 목록, `activation_condition`의 머리 "지금 할 수 있다". 저장소 밖의 사본이고 버렸다) | 종료 상태 1. R21: `BL-276: task P1-004M waits for P1-004K (IN_REVIEW)`. R15도 인계의 수의 문장 하나를 건다(READY와 BLOCKED의 수가 하나씩 움직여서다). 그래서 상태를 BLOCKED로 두었다 |
| `python3 scripts/validate_bundle.py` | 종료 상태 0, `PASS` |
| `mise exec -- make docs-check` | 종료 상태 0(`Ran 66 tests`, `OK`) |
| `git diff --check` | 종료 상태 0, 출력 없음 |
| `git merge-tree --write-tree --name-only 554d27e 14ac171` | 충돌한 파일 열(위 "merge의 차례의 준비"에 적은 열과 같다) |
| `git merge-base --is-ancestor 4a8e61a origin/main`, 같은 것을 `f9a6662`로 | 둘 다 종료 상태 1(main의 이력에 없다. `f9a6662`는 이 PR이 아직 열려 있어서다) |
| 앞의 commit(`47b8a6d`)과의 견줌(도구로) | registry: 바뀐 항목은 다섯(BL-141, BL-276, BL-279, BL-281, BL-282)이고 상태가 바뀐 것은 없다. 글의 칸은 앞의 값 뒤에 덧붙였고(BL-276의 두 칸은 앞의 글을 안에 지닌다) 줄은 뒤에 더했다. `incremental_checks`는 26 → 27이고 앞의 26은 그대로다. task 목록: 바뀐 것은 task P1-005C의 `delivery.ci`·`delivery.review`와 task P1-004J의 `delivery.review`이고 셋 다 앞의 값이 새 값의 앞부분이다. 두 장부: 앞의 rounds, findings, observations가 그대로 앞에 있고 `note`는 덧붙였다. `registered`인 처분 일곱의 줄이 registry에 있다(나머지 하나는 줄이 아니라고 적은 BL-276의 것이다). Markdown 다섯: 지워진 줄이 없고 고친 줄 열넷은 글자를 더하기만 했다 |
| 옮겨 적은 영어 문장의 대조(따옴표 안의 영어 문장을 보고서 아홉의 글에 대어 찾았다. 굵게 적는 표시와 줄바꿈은 무시했다) | 두 장부 83개, 문서와 task 목록 47개: 보고서에 없는 것 0 |
| 더한 줄의 비공개 정보 검사(`git diff 47b8a6d`의 더한 줄 730개(빈 줄 43개를 포함한다)에서 host 이름, IP 주소, e-mail 주소, 계정 이름, home 경로와 임시 경로, token 꼴을 찾았다) | 나온 것은 이 저장소의 공개 주소 하나뿐이다: task 목록의 한 줄이 통째로 다시 적히면서 함께 든 앞의 글의 PR 댓글 URL이고, 이 commit이 더한 글자에는 없다(낱말 단위로 견준 diff에서 0) |
| `mise exec -- make check` | 돌리지 않았다: `context/` 밖에서 바뀐 것이 없다(`git diff --stat 47b8a6d -- . ':!context'`가 비어 있다) |

작성자의 확인이고 독립 리뷰가 아니다. **읽은 reviewer가 없는 commit**: 이 절의 commit. `47b8a6d`의 CI run 51881593192는 성공으로 끝났다(job 다섯 모두 성공: 2026-12-26에 `gh run view`로 읽었다). 이 commit의 run은 올린 뒤에 돈다. (2026-12-26 고침: 이 절의 commit은 `e90486c`다. 그 뒤 두 reviewer가 그 commit을 다시 보았다(둘 다 FAIL). 그 commit의 CI run은 첫 시도에서 job 하나가 실패했고 다시 돌려 성공했다: 아래 "재확인(e90486c)의 지적을 고침과 B-M4의 닫음 (2026-12-26)"의 "CI".)

## 재확인(e90486c)의 지적을 고침과 B-M4의 닫음 (2026-12-26)

기록을 쓴 agent의 일이고 독립 리뷰는 따로 받는다. `e90486c`(위 절의 commit)를 두 reviewer가 다시 보았고(`47b8a6d..e90486c`) 둘 다 FAIL을 냈다. 그 뒤 조정 agent가 Codex CLI reviewer에게 B-M4의 처분과 앞의 low 넷의 공식 처분을 청했고 그 보고가 났다. 보고서 셋(재확인 둘, 처분 보고 하나)은 저장소에 없고 조정 agent의 작업 directory에 있다: 전문을 읽고 옮겼다. 따옴표 안의 영어 문장은 보고서의 글 그대로다(굵게 적는 표시만 뺐다). 판정은 reviewer의 것이고 이 절은 그것을 옮긴다.

| reviewer | 본 것 | 판정 | 제 앞의 지적(`47b8a6d`)에 적은 것 | 새 지적 |
|---|---|---|---|---|
| Codex CLI | `e90486c` | "VERDICT: FAIL". 끝 줄: "Merge remains blocked by M1, M2 and N1." | M1 "NOT CLOSED", M2 "NOT CLOSED", L1 "CLOSED", L2 "CLOSED" | N1(medium), N2·N3·N4(low) |
| Claude reviewer(새 문맥, 기록 확인) | `e90486c` | "VERDICT: FAIL" | M1 "CLOSED", L1 "CLOSED as a low, but it exposes M-A", L2 "CARRIED, acceptable", L3 "CLOSED" | M-A(medium), L-1·L-2(low) |
| Codex CLI(처분 보고. PR의 리뷰가 아니다) | main `14ac171` | 첫 줄 "B-M4: CLOSED". 끝 줄: "Scoped verdict — PASS. B-M4 closed. Two earlier records lows remain unconfirmed on main." | 앞의 기록 확인 리뷰 둘에서 낸 low 넷: 둘 "CLOSED", 둘 "NOT CLOSED" | "No new implementation defect found in the reviewed diff." |

**지적마다 한 것.** 처분의 글 전체는 [장부](review_findings.json)의 5차–7차에 있다. "고쳤다"는 닫은 것이 아니다: 낸 reviewer가 닫는다.

| 지적 | reviewer가 적은 것 | 한 것 |
|---|---|---|
| Codex CLI M1(medium, "NOT CLOSED")과 Claude reviewer M-A(medium): 같은 것이다 | Codex CLI: "The confirmation does not satisfy the written closure rule." Claude reviewer: "Required: Codex CLI closes B-M4 in its own words (preferred), or the owner accepts the substitute reviewer explicitly; otherwise do the undo above before merge." | 둘이 앞세운 길이 일어났다. Codex CLI가 B-M4를 낸 reviewer의 자리에서 main `14ac171`의 고친 diff를 다시 보고 "B-M4: CLOSED"로 냈다. 그 닫음을 낸 reviewer의 것으로 적었다(BL-141, task P1-004J의 장부의 10차와 `closings`, [P1-004J의 증거](../P1-004J/README.md)의 "B-M4의 닫음: 낸 reviewer(Codex CLI)의 처분 (2026-12-26)"). 앞의 새 문맥의 Claude reviewer의 확인은 모든 자리에서 기술적 증거로 고쳐 적었다. **되돌리지 않았다**: task P1-004J는 DONE, BL-141과 BL-182는 VERIFIED_DONE 그대로다 |
| Codex CLI M2(medium, "NOT CLOSED") | 더한 회차와 줄 여섯은 받아들였다("Separate new item IDs are unnecessary for these six findings."). 남은 것은 처분이 없는 low 둘이다: `47b8a6d`의 Claude reviewer L1(`fixed`로 적었으나 청한 두 길 가운데 어느 것도 일어나지 않았다)과 L2(`registered`로 적었으나 줄이 없다) | L1: 그 reviewer가 재확인에서 "CLOSED as a low, but it exposes M-A"로 적었다(낸 reviewer의 닫음이다). 그것이 드러낸 물음은 M-A이고 위 행의 답을 받았다. L2: BL-281의 줄 `PR #58 기록 확인 리뷰(47b8a6d) / Claude reviewer L2`로 등록했다(severity low). BL-276이 아니다(medium의 묶음에 low를 둘 수 없다: registry 규칙 9) |
| Codex CLI N1(medium)과 Claude reviewer L-2(low): 같은 자리다 | "Four reviewer closures exceed the cited evidence". "Use `fixed` awaiting reviewer confirmation unless the originating reviewer's own closure can be supplied." | task P1-004J의 장부의 그 넷을 그 reviewer 자신의 공식 처분으로 다시 적었다(아래 "Codex CLI의 공식 처분 넷"). 둘은 `closed_by_reviewer`(10차), 둘은 `fixed`로 되돌렸다. 앞의 인용과 고친 자리는 남겼다. 위 절의 그 설명 문장에 날짜를 단 고침을 달았다 |
| Codex CLI N2(low) | "Audit summary retains the previous member count". "Update or explicitly date the summary's historical count and contribution breakdown." | 감사 보고서의 요약의 표의 그 행에 날짜를 단 고침을 달았다(1441은 `47b8a6d`까지의 수다. 지금의 수와 그 뒤에 더한 줄의 내역) |
| Codex CLI N3(low)과 Claude reviewer L-1(low): 같은 것이다 | Codex CLI: "Keep the qualifying closure requirement explicit in the activation condition. Preserve the substitute review as technical evidence and obtain originating reviewer confirmation or an authorized resolution before completion." Claude reviewer: "consider wording "closes if the rule is met" rather than "closes"" | BL-276의 `dependencies`와 `activation_condition`을 다시 고쳐 적었다: 닫는 조건은 O1을 낸 reviewer의 확인이거나 권한이 있는 해결(대신하는 reviewer나 예외를 소유자가 명시해 받아들인 기록)이다. 2026-12-26의 새 문맥의 reviewer의 "O1: CLOSED"는 기술적 증거이고 그것만으로는 닫지 않는다. 앞의 글은 두 칸에 남겼다. **상태는 BLOCKED 그대로다.** O1을 닫지 않았다. 낸 reviewer의 확인이나 권한이 있는 해결을 얻는 일은 하지 않았다(그 항목의 조건이고 뒤의 기록의 몫이다) |
| Codex CLI N4(low) | "Container-cleanup evidence loses its scope qualification". "Preserve the label qualification to satisfy accurate verification-evidence reporting." | task P1-004J의 증거 README의 표와 그 장부의 `confirmations`의 `ran`의 그 구절 뒤에 날짜를 단 고침을 달았다: 보고서의 글은 "no container with my label is left"이고 그 reviewer의 label을 단 container에 대한 말이다 |

**B-M4의 닫음.** 누가: Codex CLI, B-M4를 낸 reviewer의 자리에서(조정 agent가 그 reviewer의 task P1-004C의 보고서들을 주고 맡겼다고 전했다). 어느 commit: main `14ac1718d6c48ae2c7d473df9a6d0afa139021ac`. 그 reviewer의 글: "I am closing the finding in the originating reviewer role under ADR-018 decision 3, ADR-035 decision 5 and application detail 4, and ADR-036 application detail 5." 구현의 독립 리뷰를 대신하지 않는다고도 적었다("This disposition does not substitute for that review."). 읽은 것, 돌린 것, 돌리지 못한 것은 [P1-004J의 증거](../P1-004J/README.md)의 "B-M4의 닫음: 낸 reviewer(Codex CLI)의 처분 (2026-12-26)"에 보고서의 글로 갈라 적었다. 줄이면: 수정의 다섯 가지를 읽고 판정했고(회귀 test의 민감도는 "PASS by reading only."), 단위 test와 `-race`, integration tag의 compile과 고른 test, `go vet`, 자기의 호환 test(PostgreSQL은 흉내 낸 것이다: "PostgreSQL was simulated in that fixture.")를 돌렸고, Docker socket이 막혀 실제 PostgreSQL에 댄 것은 돌리지 못했다("I did not execute live PostgreSQL inventory capture, the pre-fix PostgreSQL mutation, or the restore drill."). **실제 PostgreSQL에 댄 앞뒤의 실행은 앞의 새 문맥의 Claude reviewer가 돌린 것이다: 그 확인은 기술적 증거이고(그 reviewer의 보고서) 닫음이 아니다.** 기록 작성 agent가 확인하지 못한 것: 이 처분을 낸 것이 task P1-004C의 리뷰를 한 바로 그 session인지, 수정을 구현한 session과 다른지(조정 agent가 맡긴 방식이다). M1과 M-A를 낸 두 reviewer가 이 닫음이 규칙을 채우는지를 다시 본다.

**Codex CLI의 공식 처분 넷 (N1).** 처분 보고의 "Part 2 — Earlier records findings"의 표다. 그 reviewer는 두 PR의 살아 있는 본문과 main `14ac171`을 보았다("I did not inspect #58's branch contents").

| 낸 보고서와 지적 | 공식 처분 | 그 reviewer의 근거 | 장부(task P1-004J)의 지금 |
|---|---|---|---|
| `c91ee52`·`554d27e`의 보고서: "#57 overstated closure of reviewer B's L2, L6 and R2-2" | "CLOSED" | "Live description lines 25–26 distinguish the closed portions from the remaining portions. The ledger agrees." | 5차의 `low 1 (PR의 리뷰 표)`: `closed_by_reviewer`, 10차 |
| 같은 보고서: "#57 and #58 retained obsolete registration instructions and omitted reviewer composition and model" | "CLOSED" | "#57 lines 34 and 78, and #58 lines 24, 69, 79 and 96 supply the corrections." | 5차의 `low 2 (두 PR의 본문)`: `closed_by_reviewer`, 10차. 이 장부의 4차의 같은 지적도 같다(7차) |
| `e9249b1`의 보고서: "`context/HANDOFF.md:4` describes the final contribution as 15 files" | "NOT CLOSED" | "Independently reproduced 15 files at `ac2cc5c` and 17 at `e9249b1` and HEAD. Main still lacks the qualification. Any correction confined to #58 cannot be confirmed here." | 6차의 `low 1 (HANDOFF의 15개)`: `fixed`. 확인을 기다린다 |
| 같은 보고서: "`context/evidence/P1-004M/README.md:509` claims preservation of all six previous delivery values" | "NOT CLOSED" | "Parsed task records confirm preservation of four historical descriptions. `merged` and `main_verified` previously contained `NO` and were replaced. Main retains the inaccurate sentence. Any correction confined to #58 cannot be confirmed here." | 6차의 `low 2 (delivery의 여섯 칸)`: `fixed`. 확인을 기다린다 |

"NOT CLOSED"인 둘의 고침은 이 branch에 있다. 기록 commit `a9636b8`(2026-12-26)이 두 문장 뒤에 날짜를 단 고침을 달았고 앞의 글은 남아 있다: [`context/HANDOFF.md`](../../HANDOFF.md)의 task P1-004J의 절에서 "15는 합친 commit `ac2cc5c`까지의 수다 … merge된 head에서는 17개였다"로 시작하는 고침, [`../P1-004M/README.md`](../P1-004M/README.md)의 509행에서 "앞의 글을 그대로 둔 것은 글이 있던 넷(pr, ci, review, approval)이다"로 시작하는 고침. main에는 없다(PR #58이 들어가면 함께 간다): 그 reviewer는 main을 보았으므로 닫지 않았다. 이 commit에서 그 두 문장을 다시 고치지는 않았다(이미 고쳐져 있다). 그 reviewer는 그 둘에 대해 "Neither remaining low has a corresponding registry member I could establish on `14ac171`. I therefore cannot classify either as CARRIED."라고 적었다: registry의 줄로 두지 않았다. 고친 것이고 남은 것은 그 reviewer가 이 PR의 head에서 그 두 자리를 보고 닫는 것이다.

**장부.**

| 장부 | 더한 것 | 바꾼 것 |
|---|---|---|
| 이 task([`review_findings.json`](review_findings.json)) | 6차(재확인, `e90486c`: FAIL, FAIL), 7차(Codex CLI의 처분 보고, main `14ac171`). 6차의 지적 일곱(Codex CLI N1–N4, Claude reviewer M-A·L-1·L-2)과 관찰 셋 | 5차의 지적 여덟의 처분: 다섯은 `closed_by_reviewer`(6차. Codex CLI L1·L2, Claude reviewer M1·L1·L3), 둘은 `fixed` 그대로이고 글을 바꿨다(Codex CLI M1·M2: `round_6`에 "NOT CLOSED"), 하나는 줄을 지닌 `registered`(Claude reviewer L2 → BL-281). 4차의 Codex CLI의 low 하나: `closed_by_reviewer`(7차). rounds 5 → 7, findings 33 → 40, observations 18 → 21 |
| task P1-004J([`../P1-004J/review_findings.json`](../P1-004J/review_findings.json)) | 9차(이 재확인: 지적은 이 장부의 6차에 있다), 10차(Codex CLI의 처분 보고), `closings`(하나: B-M4), 관찰 하나 | `closed_by_reviewer` 넷을 공식 처분으로 다시 적었다(위 표). 8차의 `range`와 `confirmations`에 날짜를 단 글을 더했다(기술적 증거다, label의 한정). rounds 8 → 10, findings 46 그대로, observations 28 → 29 |

`closed_by_reviewer`를 적는 법을 고쳤다: 그 reviewer가 그 지적에 대해 닫는다고 적은 것(재확인의 표의 "CLOSED", 공식 처분의 "CLOSED")만 닫음이다. 고침을 확인했다는 글은 닫음이 아니다. 6차의 새 지적 일곱은 모두 `fixed`이고 닫힌 것은 없다.

**registry.** 새 항목은 만들지 않았다(조정 agent가 필요하면 쓰라고 준 새 번호는 쓰지 않았다). 항목은 284개 그대로다.

| 항목 | 한 것 |
|---|---|
| BL-281 (SCHEDULED, Low, `no`) | 줄 하나를 더했다: `PR #58 기록 확인 리뷰(47b8a6d) / Claude reviewer L2`(SCHEDULED, low). 수용 기준 (11)과 `dependencies`의 셋째 줄(task P1-004K와 task P1-004M을 이름한다: 처음 돌린 규칙 검사에서 R06이 그 둘을 걸었다)을 더했다. 줄은 11 → 12 |
| BL-276 (BLOCKED, 그대로) | `dependencies`와 `activation_condition`을 다시 고쳐 적었다(닫는 조건을 밝혀 적었다). `note`에 한 줄 |
| BL-141 (VERIFIED_DONE, 그대로) | `verification_evidence`와 `note`에 낸 reviewer의 닫음을 옮겼고 앞의 확인을 기술적 증거로 적었다 |
| `incremental_checks` | 스물여덟째 기록 |

**BL-281에 둔 까닭.** 그 low는 PR #58의 리뷰가 냈고 BL-281은 그 PR의 리뷰가 남긴 low 가운데 승인이 필요 없는 것을 지닌다. 계기가 같다(PR #58이 main에 들어간 뒤의 기록: 같은 계기의 줄이 이미 있다). 고치는 것이 task의 기록뿐이어서 승인 구분 `no`가 그대로다. 줄이 모두 low여서 심각도가 섞이지 않는다. 제목의 "test 공백"에 꼭 맞는 줄은 아니다: 그 항목의 description과 수용 기준 (11)에 따로 적었다. 수용 기준 (11)은 두 task의 상태를 그 PR들의 merge에 맞게 적거나 IN_REVIEW로 두는 까닭을 적는 것이고, 그 task에 묶인 항목(BL-109, BL-276)을 닫는 조건을 정하지 않는다.

**수.** 묶인 줄 1447 → 1448(BL-281 11 → 12). 항목 284, 열린 것 237, 상태·우선순위·목표·승인 구분마다의 수는 그대로다.

**CI.** `e90486c`의 run 51886138950(event pull_request, 2026-12-26T02:48:03Z에 만들어졌다)은 첫 시도에서 실패했다: job 다섯 가운데 "linux amd64 (go, web, docs)" 하나가 `make check`에서 실패했고 나머지 넷은 성공했다. 실패한 것은 test 하나다: package `internal/worker/configsync`의 `TestSavesThatGoOnDoNotPutOffLooksForGood/a_file_that_keeps_changing`(`run_test.go:1470: a file that kept changing was published 1 times`). 그 job을 한 번 다시 돌렸고(둘째 시도) 성공했다: run은 completed, success이고 job 다섯이 모두 성공이다. 같은 commit이고 그 사이에 바뀐 것은 없다(기록을 적은 agent가 2026-12-26에 `gh run view`와 그 job의 log로 읽었다. 다시 돌린 것은 조정 agent가 전했다). 그 test는 main의 제품 code의 시간에 기대는 test다. `e90486c`는 `context/` 아래의 파일만 바꿨고(`git diff --stat 47b8a6d e90486c -- . ':!context'`가 비어 있다) 이 PR은 그 package를 바꾸지 않는다(`git diff --stat origin/main...HEAD -- internal/worker`가 비어 있다). 그 test의 이름을 지닌 registry의 줄은 찾지 못했다(이름으로 찾았다: 0). 이 기록은 그것을 등록하지 않았다: 조정 agent에게 알렸다. (2026-12-26 고침, 재확인(`cfc2512`)의 Claude reviewer N-1과 Codex CLI R4-L2: 등록했다. BL-086의 줄. 등록하지 않고 둔 것이 틀린 처리였다: 작업 중에 찾았으나 그 task의 범위가 아닌 것은 그 PR이 merge되기 전에 등록한다. 아래 "재확인(cfc2512)의 지적을 고침 (2026-12-26)".) `47b8a6d`의 run 51881593192는 성공이었다(위 절).

**하지 않은 것.** 되돌리기(task P1-004J를 IN_REVIEW로, BL-141과 BL-182를 READY로): 낸 reviewer의 닫음이 났다. BL-109를 가르는 것과 task P1-004K의 DONE, BL-276의 닫음과 task P1-004M의 DONE, O1의 확인이 낸 새 low의 등록: 뒤의 기록이다. 제품 code, test, `docs/`, gate의 파일은 바꾸지 않았다.

**바꾼 파일.**

| 파일 | 무엇을 |
|---|---|
| `context/BACKLOG.yaml` | BL-281(줄 하나, 수용 기준 (11), 칸의 덧붙임), BL-276(두 칸과 note), BL-141(두 칸), `incremental_checks`의 스물여덟째 기록 |
| `review_findings.json`(이 directory) | 6차, 7차, 처분의 바뀜 |
| `../P1-004J/review_findings.json` | 9차, 10차, `closings`, 넷의 처분, `confirmations`와 8차의 덧붙임 |
| 이 README | 날짜를 단 고침 여섯과 이 절 |
| `../P1-004J/README.md` | 날짜를 단 고침과 "B-M4의 닫음: 낸 reviewer(Codex CLI)의 처분 (2026-12-26)" |
| `context/ACTIVE_TASKS.yaml` | task P1-005C의 `delivery.ci`와 `delivery.review`, task P1-004J의 `delivery.review`에 덧붙임(상태는 그대로다) |
| `context/HANDOFF.md`, `context/PROJECT_STATUS.md`, `context/audits/2026-12-23_BACKLOG_AUDIT.md` | 이 변경의 글(인계의 두 절의 첫 줄, 상태 문서의 마지막 줄, 감사 보고서의 "task P1-005C의 기록"의 끝 절)과 앞의 글에 단 날짜를 단 고침 |
| `registry_rules_check.txt`(이 directory) | 이 tree에서 다시 낸 출력 |

**돌린 것** (이 변경의 tree에서, 2026-12-26).

| 명령 | 결과 |
|---|---|
| `python3 context/evidence/OPS-009/registry_rules_check.py` | 종료 상태 0, `registry_rules_check: 284 items, 66 tasks`, `total flagged: 0`. 출력의 `members = 1448`. 쓰는 동안 두 번 걸렸고 고쳤다: R06(BL-281의 수용 기준이 DONE이 아닌 task 둘을 이름하는데 `dependencies`에 없었다), R16(registry의 글이 없는 항목의 번호를 이름했다) |
| `python3 context/evidence/OPS-009/conservation_check.py` | 종료 상태 0, `flagged: 0` |
| 두 검사의 출력과 둔 파일의 견줌(`cmp`) | 다시 돌린 출력이 이 commit의 `registry_rules_check.txt`와 byte까지 같다(이 commit에서 바뀐 파일이다). 보존 검사의 출력은 앞의 `conservation_check.txt`와 byte까지 같아 이 commit에 들어 있지 않다 |
| `python3 scripts/validate_bundle.py` | 종료 상태 0, `PASS` |
| `mise exec -- make docs-check` | 종료 상태 0(`Ran 66 tests`, `OK`) |
| `git diff --check` | 종료 상태 0, 출력 없음 |
| 앞의 commit(`e90486c`)과의 견줌(도구로) | registry: 바뀐 항목은 셋(BL-141, BL-276, BL-281)이고 상태가 바뀐 것은 없다. 글의 칸은 앞의 값 뒤에 덧붙였고(BL-276의 두 칸은 앞의 글을 안에 지닌다) 줄은 뒤에 더했다. `incremental_checks`는 27 → 28이고 앞의 기록은 그대로다. 장부: 앞의 회차와 관찰은 그대로이고, 처분이 바뀐 지적은 이 절이 적은 것뿐이다(이 장부의 아홉, task P1-004J의 장부의 넷). Markdown: 지워진 글이 없다(바뀐 줄은 모두 앞의 글에 끼워 넣은 것이다) |
| 옮겨 적은 영어 문장의 대조(바뀐 줄과 칸에서 따옴표로 묶인 영어 글을 모두 보고서 열둘의 글에 대어 찾았다. 굵게 적는 표시와 줄바꿈은 무시했다. 앞의 절의 도구는 짧은 인용 뒤에서 따옴표의 짝을 잘못 맞출 수 있어 짝을 차례로 맞추는 것으로 바꿨다) | 찾은 것 201개 가운데 보고서에 없는 것은 21개이고 모두 보고서의 글이 아니다: 절의 이름, 다시 적힌 앞의 글, CI의 job 이름, 규칙 검사의 출력 |
| 더한 줄의 비공개 정보 검사(`git diff e90486c`의 더한 줄 434개(빈 줄 37개를 포함한다)에서 host 이름, IP 주소, e-mail 주소, 계정 이름, home 경로와 임시 경로, token 꼴을 찾았다) | 나온 것은 이 저장소의 공개 주소 하나뿐이다: task 목록의 한 줄이 통째로 다시 적히면서 함께 든 앞의 글의 PR 댓글 주소다. 낱말 단위로 견주면(`git diff --word-diff`) 더한 글에는 하나도 없다 |
| `mise exec -- make check` | 돌리지 않았다: `context/` 밖에서 바뀐 것이 없다(`git diff --stat e90486c -- . ':!context'`가 비어 있다) |

작성자의 확인이고 독립 리뷰가 아니다. **읽은 reviewer가 없는 commit**: 이 절의 commit. 이 commit의 CI run은 올린 뒤에 돈다. (2026-12-26 고침: 이 절의 commit은 `cfc2512`다. 그 뒤 두 reviewer가 그 commit을 다시 보았다(Codex CLI PASS, Claude reviewer FAIL). 그 commit의 CI run 51890325876은 첫 시도에서 성공으로 끝났다: job 다섯 모두 성공, 2026-12-26T03:40:57Z, `gh run view`로 읽었다. 아래 "재확인(cfc2512)의 지적을 고침 (2026-12-26)".)

## 재확인(cfc2512)의 지적을 고침 (2026-12-26)

기록을 쓴 agent의 일이고 독립 리뷰는 따로 받는다. `cfc2512`(위 절의 commit)를 두 reviewer가 다시 보았다(`e90486c..cfc2512`). 보고서 둘은 저장소에 없고 조정 agent의 작업 directory에 있다: 전문을 읽고 옮겼다. 따옴표 안의 영어 문장은 보고서의 글 그대로다(굵게 적는 표시만 뺐다). 판정은 reviewer의 것이고 이 절은 그것을 옮긴다.

| reviewer | 본 것 | 판정 | 제 앞의 지적에 적은 것 | 새 지적 |
|---|---|---|---|---|
| Codex CLI | `cfc2512` | "VERDICT: PASS". 끝 줄: "Final disposition — PASS for the requested record diff. All my previous medium findings are closed. The two new lows remain for tracking." | M1, M2, N1, N2, N3, N4 모두 "CLOSED". task P1-004J의 장부에서 확인을 기다리던 low 둘도 닫았다: "I now formally close the remaining two lows on `cfc2512`." | R4-L1(low), R4-L2(low) |
| Claude reviewer(새 문맥, 기록 확인) | `cfc2512` | "VERDICT: FAIL". "One open item stops the PASS: the flaky test that failed in CI is described in the records and not registered (N-1, medium). Every one of my earlier findings is closed." | M-A, L-1, L-2 "CLOSED". `47b8a6d`의 L2는 "CLOSED (carried by a registry line)" | N-1(medium), L-3(low), L-4(low) |

**B-M4의 닫음에 대한 두 reviewer의 판정.** 둘 다 Codex CLI가 B-M4를 낸 reviewer의 자리에서 낸 처분이 닫는 규칙을 채운다고 냈다. Codex CLI: "I accept the recorded originating-reviewer disposition." "BL-141 and BL-182 may remain VERIFIED_DONE. P1-004J may remain DONE." Claude reviewer: 물음 "M-A: does the Codex CLI disposition meet the closing rule?"에 "Yes." 위 절이 확인하지 못했다고 적어 둔 것(그 처분을 낸 session)에 대해 Claude reviewer는 "I judge that it cannot be established from the repository and that the rule does not ask for it. It is a limit to carry, and the two reviewers' acceptance is how it is carried. This is not a defect."라고 적었고, Codex CLI는 session을 확인하지 않았다고 적었다("I did not independently authenticate reviewer session identities"). 그 한계는 그대로 남는다.

**새 지적마다 한 것.** 처분의 글 전체는 [장부](review_findings.json)의 8차에 있다. "고쳤다"는 닫은 것이 아니다: 낸 reviewer가 닫는다.

| 지적 | reviewer가 적은 것 | 한 것 |
|---|---|---|
| Claude reviewer N-1(medium, merge 전에 필요)과 Codex CLI R4-L2(low): 같은 것이다. 심각도는 두 reviewer가 준 그대로 적는다 | Claude reviewer: "N-1 (medium, required before merge): the flaky test seen in CI is unregistered". Codex CLI: "Register the observed failure with its run, test name, retry outcome and investigation trigger, potentially as a compatible BL-086 member. Preserve the uncertainty about its cause." | BL-086에 줄 하나를 더했다(아래 "registry"). 위 절의 "등록하지 않았다"에 날짜를 단 고침을 달았다(이 문서, 인계) |
| Codex CLI R4-L1(low)과 Claude reviewer L-3(low): 같은 것이다 | Codex CLI: "Preserve the two previous strings in a clearly identified historical disposition field when the ledger is next updated. Keep BL-281 as the current registration." Claude reviewer: "Next time, add a new disposition entry and keep the old one." | 두 장부에서 처분이 바뀐 지적마다 앞의 처분을 통째로 `disposition.earlier`에 두었다(아래 "장부") |
| Claude reviewer L-4(low) | "No action beyond keeping the wording." | 그 글("다시 돌린 것은 조정 agent가 전했다")을 그대로 두었다. 새로 적은 글도 같은 한정을 지닌다 |

**registry.** 새 항목은 만들지 않았다(조정 agent가 필요하면 쓰라고 준 새 번호는 쓰지 않았다). 항목은 284개 그대로다. 바뀐 항목은 BL-086 하나다.

| 항목 | 한 것 |
|---|---|
| BL-086 (READY, Low, `merge`: 그대로) | 줄 하나를 더했다: `PR #58(P1-005C)의 CI에서 본 것 / internal/worker/configsync의 TestSavesThatGoOnDoNotPutOffLooksForGood`(severity low). `description`, `authorization_reading`, `note`에 덧붙였다. 수용 기준은 바꾸지 않았다(첫 문장이 건다). 줄은 58 → 59 |
| `incremental_checks` | 스물아홉째 기록 |

줄이 지니는 것: run 51886138950, 첫 시도, job "linux amd64 (go, web, docs)", test와 subtest의 이름, 실패의 글(`run_test.go:1470: a file that kept changing was published 1 times`), commit `e90486c`(돈 code는 그 branch에 합쳐져 있던 main `14ac171`의 것이다), 둘째 시도의 통과. **원인은 모른다고 적었다**: Codex CLI의 글 "The available evidence does not establish whether the failure arose from scheduling, the test design or product behavior."를 줄에 옮겼다. 두 reviewer의 심각도(Claude reviewer의 medium은 등록이 없다는 지적의 값, Codex CLI의 low)를 줄과 장부에 낸 그대로 적었다. 줄의 `severity`는 그 실패 자체의 값 low다(Codex CLI가 준 값이고 Claude reviewer도 줄의 값으로 low를 적었다: "I'd keep severity as what the record can honestly say").

함께 적은 사실: PR #50(task P1-003J)은 2026-12-26에 열려 있고 main에 들어가지 않았다(head `533f887`: `gh pr view`). 그 branch에서는 이 subtest가 달리 적혀 있다: main의 `run_test.go` 1470행의 단언(`a file that kept changing was published %d times`)이 없고 게시마다의 내용을 보는 단언이 있다(`git grep`으로 읽었다). 그 PR의 작성 쪽은 고쳐 쓴 subtest가 쓰는 쪽의 박자에 기대어 단언하지 않는다고 말한다: 조정 agent가 전한 것이고 여기서 확인하지 않았다. 줄의 계기: PR #50이 main에 들어간 뒤 main의 그 subtest가 이 꼴로 실패할 수 있는지를 본다. 그 PR이 main에 없는 채로 그 항목의 task가 그 줄에 이르면 그때의 main의 subtest를 되풀이해 돌려 본 결과를 적는다(READY인 항목이 오늘 채울 수 없는 줄을 지니지 않게 적은 길이다: 기록 작성 agent가 더했다).

**BL-086에 둔 까닭.** 그 항목의 제목이 `internal/worker/configsync`를 이름하고, 같은 package의 같은 꼴의 줄이 이미 있다(`PR #56(P1-004K)의 통합 test 실행에서 본 것 / internal/worker/configsync의 시간에 기대는 test`: 다른 test 둘이다). Codex CLI도 그 항목을 들었다. 조정 agent가 함께 보라고 든 BL-056의 묶음 둘(`timing-dependent-tests`, `p1001d-flaky-configsync-under-load`)도 읽었다: 그 둘은 package `internal/worker`와 `internal/gateway`의 test이고, 그 항목은 test 파일만 고치며(원인이 제품 code이면 다른 항목으로 넘긴다) 남은 몫이 줄 넷으로 정해져 task P1-001H에 맡겨져 있다. 심각도: BL-086의 줄은 low이거나 심각도가 없다(medium이 없어 섞이지 않는다: registry 규칙 9). 승인 구분: 원인이 test인지 제품 code인지 모르고, BL-086(`merge`: 기존 구현의 결함 수정과 test 보완)은 둘 다를 지닌다.

**장부.**

| 장부 | 더한 것 | 바꾼 것 |
|---|---|---|
| 이 task([`review_findings.json`](review_findings.json)) | 8차(재확인, `cfc2512`: PASS, FAIL). 지적 다섯(Codex CLI R4-L1·R4-L2, Claude reviewer N-1·L-3·L-4)과 관찰 둘 | 열을 `closed_by_reviewer`(8차)로: Codex CLI의 5차의 M1·M2와 6차의 N1–N4, Claude reviewer의 6차의 M-A·L-1·L-2와 5차의 L2(그 일은 BL-281의 줄이 지닌다: `registered_as`). 처분이 바뀐 지적 열여섯에 `disposition.earlier`. rounds 7 → 8, findings 40 → 45, observations 21 → 23 |
| task P1-004J([`../P1-004J/review_findings.json`](../P1-004J/review_findings.json)) | 11차(이 재확인: 새 지적은 이 장부의 8차에 있다). `closings`의 `accepted_at_recheck` | 둘을 `closed_by_reviewer`(11차)로: Codex CLI의 6차의 low 둘(HANDOFF의 15개, delivery의 여섯 칸). 처분이 바뀐 지적 넷에 `disposition.earlier`. rounds 10 → 11, findings 46 그대로, observations 29 그대로 |

앞의 처분을 남기는 꼴(R4-L1, L-3): `disposition.earlier`는 그 지적이 앞에 지녔던 처분을 통째로 지니는 목록이고 항목마다 `recorded_at`이 그 처분이 적혀 있던 commit(`e90486c`, `cfc2512`)을 적는다. 다른 task의 장부가 이미 쓰는 칸이다. Codex CLI가 없다고 든 둘(`e90486c`의 5차의 Claude reviewer L2의 `member`와 `trigger`)은 그 지적의 `earlier`에 그대로 있다. 8차의 새 지적 다섯 가운데 닫힌 것은 없다(넷은 `fixed`, R4-L2는 `registered`).

**수.** 묶인 줄 1448 → 1449(BL-086 58 → 59). 항목 284, 열린 것 237, 상태·우선순위·목표·승인 구분마다의 수는 그대로다.

**CI.** `cfc2512`의 run 51890325876(event pull_request, 2026-12-26T03:27:02Z에 만들어졌다)은 첫 시도에서 completed, success이고 job 다섯이 모두 성공이다(2026-12-26T03:40:57Z. 기록을 적은 agent가 `gh run view`로 읽었다). `e90486c`의 run 51886138950의 두 시도는 GitHub에 그대로 있다: `gh run view 51886138950 --attempt 1`이 failure(그 job 하나가 failure, 나머지 넷 success)를, 지금의 시도 2가 success를 낸다. 다시 돌리기를 시작한 것은 조정 agent다(조정 agent가 전했다). Codex CLI는 첫 시도의 log를 스스로 읽지 못했다고 적었다("First-attempt verification is incomplete."). Claude reviewer는 읽었다고 적었다.

**하지 않은 것.** 그 subtest를 고치거나 원인을 찾는 것: 이 task의 범위가 아니고 BL-086의 줄이 지닌다. BL-109를 가르는 것과 task P1-004K의 DONE, O1의 자격 있는 닫음과 BL-276의 닫음, task P1-004M의 DONE, O1의 확인이 낸 새 low의 등록: 뒤의 기록이다. 제품 code, test, `docs/`, gate의 파일은 바꾸지 않았다.

**바꾼 파일.**

| 파일 | 무엇을 |
|---|---|
| `context/BACKLOG.yaml` | BL-086(줄 하나, 칸의 덧붙임), `incremental_checks`의 스물아홉째 기록 |
| `review_findings.json`(이 directory) | 8차, 닫힌 열의 처분, `earlier` |
| `../P1-004J/review_findings.json` | 11차, 닫힌 둘의 처분, `earlier`, `closings`의 덧붙임 |
| 이 README | 날짜를 단 고침 둘과 이 절 |
| `../P1-004J/README.md` | 끝의 덧붙임 한 문단 |
| `context/ACTIVE_TASKS.yaml` | task P1-005C의 `delivery.ci`와 `delivery.review`, task P1-004J의 `delivery.review`에 덧붙임(상태는 그대로다) |
| `context/HANDOFF.md`, `context/PROJECT_STATUS.md`, `context/audits/2026-12-23_BACKLOG_AUDIT.md` | 이 변경의 글(인계의 첫 줄, 상태 문서의 마지막 줄, 감사 보고서의 "task P1-005C의 기록"의 끝 절)과 앞의 글에 단 날짜를 단 고침 |
| `registry_rules_check.txt`(이 directory) | 이 tree에서 다시 낸 출력 |

**돌린 것** (이 변경의 tree에서, 2026-12-26).

| 명령 | 결과 |
|---|---|
| `python3 context/evidence/OPS-009/registry_rules_check.py` | 종료 상태 0, `registry_rules_check: 284 items, 66 tasks`, `total flagged: 0`. 출력의 `members = 1449`. 쓰는 동안 한 번 걸렸고 고쳤다: R19(BL-086의 새 줄이 검사 target의 이름을 적었다: 줄에서는 이름 없이 적었다) |
| `python3 context/evidence/OPS-009/conservation_check.py` | 종료 상태 0, `flagged: 0` |
| 두 검사의 출력과 둔 파일의 견줌(`cmp`) | 다시 돌린 출력이 이 commit의 `registry_rules_check.txt`와 byte까지 같다(이 commit에서 바뀐 파일이다). 보존 검사의 출력은 앞의 `conservation_check.txt`와 byte까지 같아 이 commit에 들어 있지 않다 |
| `python3 scripts/validate_bundle.py` | 종료 상태 0, `PASS` |
| `mise exec -- make docs-check` | 종료 상태 0(`Ran 66 tests`, `OK`) |
| `git diff --check` | 종료 상태 0, 출력 없음 |
| 두 장부의 글자열 값의 견줌(`e90486c`와 `cfc2512`의 두 장부의 글자열 값마다 지금의 장부의 글자열 값 안에 있는지를 찾았다) | 없는 것 0. `e90486c`: 이 장부 377개(값 그대로 376, 더 긴 값 안에 1), task P1-004J 582개(577, 5). `cfc2512`: 이 장부 456개(455, 1), task P1-004J 615개(614, 1) |
| 앞의 commit(`cfc2512`)과의 견줌(도구로) | registry: 바뀐 항목은 BL-086 하나이고 상태가 바뀐 것은 없다. 글의 칸은 앞의 값 뒤에 덧붙였고 줄은 뒤에 더했다. `incremental_checks`는 28 → 29이고 앞의 기록은 그대로다. 장부: 앞의 회차와 관찰은 그대로이고, 처분이 바뀐 지적은 이 절이 적은 것뿐이다(이 장부의 열, task P1-004J의 장부의 둘). 그 밖의 바뀜은 `earlier`를 더한 것뿐이다. Markdown: 지워진 글이 없다(바뀐 줄은 모두 앞의 글에 끼워 넣은 것이다) |
| 옮겨 적은 영어 문장의 대조(바뀐 줄과 칸에서 따옴표로 묶인 영어 글을 모두 보고서 열넷의 글에 대어 찾았다. 굵게 적는 표시와 줄바꿈은 무시했다) | 찾은 것 116개 가운데 보고서에 없는 것은 5개이고 모두 보고서의 글이 아니다: 절의 이름, 장부의 지적 이름, 다시 적힌 앞의 글 |
| 더한 줄의 비공개 정보 검사(`git diff cfc2512`의 더한 줄 488개(빈 줄 28개를 포함한다)에서 host 이름, IP 주소, e-mail 주소, 계정 이름, home 경로와 임시 경로, token 꼴을 찾았다) | 나온 것은 이 저장소의 공개 주소 하나뿐이다: task 목록의 한 줄이 통째로 다시 적히면서 함께 든 앞의 글의 PR 댓글 주소다. 낱말 단위로 견주면(`git diff --word-diff`) 더한 글에는 하나도 없다 |
| `mise exec -- make check` | 돌리지 않았다: `context/` 밖에서 바뀐 것이 없다(`git diff --stat cfc2512 -- . ':!context'`가 비어 있다) |

작성자의 확인이고 독립 리뷰가 아니다. **읽은 reviewer가 없는 commit**: 이 절의 commit. 이 commit의 CI run은 올린 뒤에 돈다. (2026-12-26 고침: 이 절의 commit은 `eb02ed5`다. 두 reviewer가 `cfc2512..eb02ed5`를 읽었고 둘 다 PASS로 냈다. 그 commit의 CI run 51893634771은 첫 시도에서 성공으로 끝났다. PR #58은 그 head에서 main에 들어갔다: 아래 "merge 뒤의 기록: task P1-005C는 DONE이다 (2026-12-26)".)

## merge 뒤의 기록: task P1-005C는 DONE이다 (2026-12-26)

PR #58이 main에 들어간 뒤에, branch `agent/P1-GATE-5`에서 조정 agent가 맡긴 기록 agent(Claude)가 적었다. 그 branch에 main `b329f7b`를 먼저 합쳤다(충돌한 파일이 없었다). 제품 code와 test, 지침 문서, gate 파일은 고치지 않았다.

| 무엇 | 사실 | 읽은 것 |
|---|---|---|
| merge | PR #58이 2026-12-26T04:20:57Z(KST 13:20)에 head `eb02ed5`에서 main에 들어갔다. squash merge `b329f7b`(부모는 `14ac171` 하나). main의 tree가 `eb02ed5`의 tree와 같다 | `gh pr view 58`, `git rev-parse` |
| PR의 마지막 commit의 CI | run 51893634771(`eb02ed5`, pull_request): 첫 시도에서 success, job 다섯 성공 | `gh run view` |
| merge 뒤 main의 CI | run 51895990888(`b329f7b`, push): 첫 시도에서 success. linux amd64의 job 넷 성공, macos arm64 (go)는 skipped(push에서는 돌지 않는다) | `gh run view` |
| 점검 도구 | `#58 agent/P1-005C-1 -> main head eb02ed5 merge b329f7b MERGED_INTO_MAIN` | `python3 scripts/pr-audit.py` |
| 마지막 확인 리뷰(`cfc2512..eb02ed5`) | Codex CLI: PASS(R4-L1, R4-L2를 닫음, 새 지적 없음). 새 문맥의 Claude reviewer: PASS(N-1, L-3, L-4를 닫음, 새 low L-5) | 두 보고서의 전문(저장소에 없다), PR의 댓글 issuecomment-8084393333 |
| 승인 | PR의 댓글 issuecomment-8079136355(head `554d27e`). 그 head와 `eb02ed5` 사이에 `internal`과 `docs/adr/ADR-012.md`의 차이가 없다 | `git diff --stat` |

명령과 출력은 [`delivery_check.txt`](delivery_check.txt)에 있다. task의 `delivery`의 여섯 칸(pr, ci, review, approval, merged, main_verified)을 이 사실로 적었다: 글이 있던 넷은 앞의 글을 "앞의 기록" 뒤에 그대로 두었고(approval은 뒤에 덧붙였다), `merged`와 `main_verified`의 앞의 값 `NO`는 새 값의 끝에 적었다.

**task P1-005C는 DONE이다.** 같은 변경에서 이 task의 항목 둘을 닫았다(registry 규칙 3, ADR-036 적용 세부 2).

| 항목 | 닫기 전 | 수용 기준에 댄 것 | 남은 것 |
|---|---|---|---|
| BL-026 | READY, Low, `no` | "변형 목록과 실행 script가 증거 directory에 있고 한 명령으로 다시 돌아 같은 검출 수를 낸다.": `mutations.py`와 `run.py`가 main에 있다. 닫기 전에 다시 돌렸다(아래) | 없다. runner에 대한 리뷰의 low 둘은 BL-281의 줄이다 |
| BL-031 | READY, Low, `merge` | 수용 기준의 두 문장과 옮겨 온 구절 둘을 구절마다 main의 test에 대었다(`verification_evidence`의 (1)–(4)). 줄 열셋의 처리는 줄마다의 `evidence`에 있다 | 이 항목의 것은 없다. 하지 않은 줄의 일과 남은 일은 BL-281, BL-282, BL-283, BL-284, BL-032, BL-008, BL-188에 열려 있다 |

**BL-031의 옮겨 온 첫 구절의 읽기**(위 "조정 agent가 정할 것" 10이 이 항목을 닫는 변경에 남긴 것). 구절 "advisory lock 대기에 상한이 있고 넘으면 정해진 오류로 답하며"는 tenant 자신의 작업(createTenant, createProject, 구성원 변경)의 몫으로 채워진 것으로 읽었다. 조정 agent가 1차 뒤에 그 줄을 ADR-012 한계 14(tenant의 작업)로 읽은 것(위 "1차의 결정")을 따랐다: 이 기록이 새로 정한 읽기가 아니다. 같은 key lock을 `tenant.Idempotent`로 쓰는 다른 작업과 그 밖의 대기의 몫은 BL-284가 그 구절의 글을 그대로 싣고 소유자에게 묻는다. BL-031의 `source_acceptance`에 그 구절의 `moved`를 적었다(간 곳 BL-284, 나눈 것이라는 `replaced`). **이 읽기가 맞는지는 이 기록의 독립 리뷰가 본다**: 맞지 않다고 나오면 BL-031은 닫힌 항목이 아니라 남은 몫이 있는 항목이다.

**"조정 agent가 정할 것" 9**(PR #58의 merge 승인이 한도를 두지 않은 대기를 받아들인 한계로 만드는가)는 이 기록도 정하지 않았다. 승인의 기록이 적은 범위의 끝 문장("그 외 lock과 설정 게시·rollback·Worker 폐기 동작은 기존대로 유지")과 그 기록이 스스로 적은 한정("미결 사항에 대한 포괄적 승인이 아닙니다")을 BL-284의 `note`에 사실로 옮겼다. BL-284는 소유자의 답을 기다리는 그대로다.

**이 task가 만든 항목 넷의 `related_pr`.** BL-281–BL-284의 `related_pr`은 null 그대로다: 그 칸은 그 항목의 일을 한 PR을 적고(ADR-036 적용 세부 2, 위 "자체 점검"), 그런 PR은 아직 없다. 나온 PR은 `source_pr`(58)이 적는다. BL-281과 BL-282의 `dependencies`의 "PR #58이 main에 들어간 뒤다"에는 채워졌다는 날짜 단 글을 더했다. 두 항목의 상태는 SCHEDULED 그대로다(줄마다의 계기는 그대로다).

**닫기 전에 다시 돌린 것**(이 기록의 작성자, macOS arm64, main `b329f7b`를 합친 tree. 출력은 `delivery_check.txt`의 5).

| 명령 | 결과 |
|---|---|
| `python3 context/evidence/P1-005C/run.py` (DB 없이) | 0. `historical detected=34 total detected=39` |
| 같은 명령 (폐기용 PostgreSQL 18.7 container, 2분 43초) | 0. `P0-003 detected=7/7`, `P0-004 detected=15/15`, `P1-005A detected=20/20`, `P1-005B detected=44/44`, `P1-005C detected=12/12`, `historical detected=86 total detected=98` |
| `go test -tags integration -count=2 -p 1 ./internal/tenant/... ./internal/identity/...` (같은 꼴의 container) | 둘 다 ok(29.9 s, 28.3 s) |

**리뷰의 장부.** [`review_findings.json`](review_findings.json)에 9차(확인, `eb02ed5`: 둘 다 PASS)를 더했다. merge 전에는 그 회차의 결과가 PR의 댓글에만 있었다(마지막 확인은 그 확인이 본 commit에 들어갈 수 없다). 닫힌 것 다섯: Codex CLI의 R4-L1·R4-L2, Claude reviewer의 N-1·L-3·L-4(두 보고서의 "Closing table"의 "CLOSED"). 새 지적 하나: Claude reviewer의 L-5(low). 그 reviewer가 같은 보고서에 날짜를 달아 덧붙인 글("L-5 is (b): residual work that is already carried by a registry line as it stands at eb02ed5.")을 `clarification`에 옮기고, 새 줄을 더하지 않고 BL-086의 그 줄을 가리키는 등록으로 적었다. 처분이 바뀐 다섯은 앞의 처분을 `disposition.earlier`에 지닌다. 지금의 수: 지적 46 가운데 낸 reviewer가 닫은 것 31, registry의 줄로 등록해 열려 있는 것 12, 고쳤다고 적고 확인을 기다리는 것 3(구현의 독립 리뷰 1차와 2차의 low 셋: reviewer B의 L8과 N1, reviewer A의 R2-L1. 앞의 commit들에 있던 그대로다). task P1-004J의 장부는 고치지 않았다: 그 회차에 그 장부의 지적 가운데 닫히거나 새로 난 것이 없다.

**이 절이 하지 않은 것.** Codex CLI가 9차에 적은, 이 PR의 것이 아닌 앞의 기록 하나(task P1-003J의 `delivery`가 PR이 없다고 적는다)는 고치지 않았다: 그 task의 기록(PR #50의 branch)의 것이다. 작성자의 확인이고 독립 리뷰가 아니다. **읽은 reviewer가 없는 commit**: 이 절을 실은 기록의 commit들(branch `agent/P1-GATE-5`).

### 계기가 이 기록이던 줄 둘 (2026-12-26, 같은 branch의 뒤의 commit)

BL-281의 줄 가운데 둘은 계기가 "PR #58이 main에 들어간 뒤의 기록"이었다. 둘의 일을 했고 줄마다 `evidence`를 적었다. 줄은 지우지 않았고 항목은 나머지 줄 열로 SCHEDULED 그대로다. 낸 reviewer가 본 것은 아니다.

| 줄 | 수용 기준 | 한 것 |
|---|---|---|
| `PR #58 기록 확인 리뷰(554d27e) / Claude reviewer L2` | (10) | 번호만 옮긴 commit 둘(`f9a6662`, `4a8e61a`)은 main의 이력에 없다: `git merge-base --is-ancestor`가 둘 다 1을 냈다([`delivery_check.txt`](delivery_check.txt)의 3). 두 PR은 squash로 들어왔다 |
| `PR #58 기록 확인 리뷰(47b8a6d) / Claude reviewer L2` | (11) | task P1-004K는 DONE이다([증거](../P1-004K/README.md)). task P1-004M은 IN_REVIEW이고 까닭이 적혀 있다([증거](../P1-004M/README.md)의 "IN_REVIEW로 둔 까닭") |

장부의 두 지적(4차와 5차의 Claude reviewer의 L2)에 `after_merge`를 더했다. 처분의 kind와 수는 그대로다. BL-279와 BL-282에는 계기가 이 기록인 줄이 없다(registry의 줄 1450개에서 "들어간 뒤의 기록"을 찾았다: 위의 둘뿐이다).

### 수의 문장과 두 검사의 출력 (2026-12-26, 같은 branch의 마지막 기록 commit)

이 기록(branch `agent/P1-GATE-5`의 commit들)의 끝이다. registry의 `incremental_checks`에 서른째 확인을 적었고, `context/HANDOFF.md`(이 task와 task P1-004K, P1-004M의 인계에 줄 하나씩, 앞의 줄들에 날짜를 단 고침, 수의 문장), `context/PROJECT_STATUS.md`(마지막 줄), 감사 보고서(새 절 "PR #58의 merge 뒤의 기록 (2026-12-26, `main` b329f7b)", 통계 표와 표들의 그 항목들의 줄)를 registry의 수에 맞췄다. 수의 변화는 그 절의 표에 있다.

| 무엇 | 결과 |
|---|---|
| `python3 context/evidence/OPS-009/registry_rules_check.py` | 종료 상태 0, `total flagged: 0`. 출력을 이 directory의 `registry_rules_check.txt`에 다시 냈다(`eb02ed5` 때의 출력을 덮었다) |
| `python3 context/evidence/OPS-009/conservation_check.py` | 종료 상태 0, `flagged: 0`. 출력을 이 directory의 `conservation_check.txt`에 다시 냈다 |
| 두 출력과 둔 파일의 견줌(`cmp`) | 다시 돌린 출력이 둔 파일과 byte까지 같다 |
| `python3 scripts/validate_bundle.py` | 통과 |
| `mise exec -- make docs-check` | 통과 |
| `git diff --check` (이 기록의 commit들) | 출력 없음 |

`delivery_check.txt`에 6을 더했다(task를 DONE으로 적었을 때의 규칙 검사). [P1-004K의 같은 파일](../P1-004K/delivery_check.txt)에는 5를 더했다. 이 기록의 앞의 commit들의 tree에서는 규칙 검사의 R15 하나가 걸린다(수의 문장이 따라오기 전이다): 한 commit씩 떼어 보면 그렇고, 이 commit의 tree에서는 걸린 것이 없다.

작성자의 확인이고 독립 리뷰가 아니다. **읽은 reviewer가 없는 commit**: 이 기록의 commit들 모두(branch `agent/P1-GATE-5`에서 `cc43c5d` 뒤).
