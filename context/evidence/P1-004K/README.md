# P1-004K 증거

2026-12-24 · 기준 `b0eca3d` · BL-109 · POL-023·024, AT-023·024. 작업 branch `agent/P1-004K-1`의 구현은 `61512ae`, 조정 agent가 ADR과 검증 결과를 더한 1차 리뷰 대상은 `c596ccc`다. 조정 agent의 DB 실행 결과는 맨 아래에 있다. 독립 리뷰 A·B는 1차 모두 FAIL, 수정 `a181334`와 조정 agent의 문서 변경을 포함한 `bdb3129`에서 2차 모두 PASS다. 아래 2차 뒤 수정의 재검토·최신 CI·소유자 승인·merge·main 반영과 그 CI는 확인 전이다. (2026-12-25에 더함: 2차 뒤 수정의 재검토는 `294843a`에서 A·B 모두 PASS이고 그 commit의 CI는 성공이다. 맨 아래 "바뀐 범위 재리뷰와 기록의 commit". 기록의 commit에 대한 재확인과 그 CI, 소유자 승인, merge, main 반영은 확인 전이다.)

## 수용 기준과 결정

- ADR-019 결정 8의 browser 종료 부분을 `cmd/controlplane/main.go`의 `shutdownBrowser`로 분리했다. 기존 10초는 `internal/controlplane/events.go`의 `BrowserShutdownTimeout` 한 곳에서 정한다. gateway의 drain 시간은 별개다. `http.Server.Shutdown` 실패 때 연결을 닫기 전에 `BaseContext`를 취소한다. 종료 원인으로 `http.ErrServerClosed`를 붙여도 요청의 `Err()`는 `context.Canceled`다.
- `internal/controlplane/auth.go`의 `fail` 기본 분기에서 요청 자체의 취소 원인과 실패 분류를 함께 본다. 분류만 보면 서버가 끊은 요청과 하위 작업만 취소된 경우도 낮추게 된다. 탭을 닫았다는 사실 자체는 알 수 없고 일반적인 요청 취소를 그 신호로 쓴다. 응답, traceId, 오류 분류, 세션 검사, 권한과 감사 쓰기는 바꾸지 않았다.
- `internal/controlplane/events.go`에서 읽기 뒤에 밀린 keepalive와 timer가 보내는 keepalive 모두 보내기 직전에 hub의 종료 신호를 본다. 이미 시작된 쓰기까지 회수할 수는 없다. 종료 도중 열리는 stream의 첫 ready·resync는 그대로 둔다(ADR-019 결정 8).
- ADR-024 한계 25와 RECOVERY의 SIGPIPE(13, shell 141)를 유지했다. 끊어진 출력은 버린다. 일반 쓰기 오류의 종료 상태는 1이다.

위는 1차 전의 판단이다. 아래 항목별 표의 컴파일만 한 DB 변형 다섯 건은 맨 아래의 조정 agent 실행 기록에서 결과를 보완했다. 요청 context의 일반 취소를 모두 client 쪽으로 본 한계와 ADR-024 교체안은 아래 “독립 리뷰 1차 뒤의 수정”에 적었다.

## BL-109의 항목별 결과

각 묶음 아래의 `/ …`는 바로 위 묶음 ID에 이어 읽는다. `검출`은 정상본 통과 후 해당 변형에서 지목한 test가 실패한 경우다. `컴파일만`은 원본과 변형이 빌드되었고 DB에서 실패하는지는 미확인이라는 뜻이다. 파일 앞의 C는 `cmd/controlplane/`, P는 `internal/controlplane/`, E는 `internal/events/`다.

| member | 한 일과 test | 변형과 결과 또는 남긴 까닭 |
|---|---|---|
| shutdown-cut-has-no-go-test | C/main.go, C/shutdown_test.go · `TestBrowserShutdownCutsPendingRequests`. 실제 browserServer와 net.Pipe에 GET /v1/events와 본문을 보내지 않은 POST를 각각 건다. handler가 DB처럼 context를 기다리게 하고 반환을 붙든 채 10초에 종료 함수가 돌아오고 요청과 연결이 모두 끝났는지 본다. | 명시적인 cutRequests 제거, srv.Close 제거, 9초로 단축을 각각 두 요청 모두 검출. 실제 pool.Close까지의 process 시간은 재지 않았다. |
| client-abort-logged-as-error | P/auth.go, P/unverified_log_test.go · `TestRequestFailureLevel`. 연결 없이 직접 만든 context와 응답 recorder로 events route를 호출해 감싼 취소, 종료, 기한, 살아 있는 요청에서 작업만 취소, 끊김과 겹친 timeout을 가른다. | 수정 전 client가 ERROR여서 실패. INFO를 ERROR로 되돌려 검출. |
| handoff-request-failed-level-on-cancel | 같은 test에서 수준, 한 줄, traceId, errorClass와 기존 503 unavailable을 확인. 아래 ADR 문장 교체안 참조. | 원인 검사를 빼면 shutdown과 operation까지 INFO가 되어 검출. |
| p1-004a-open-lows-event-tests | ADR-019 독립 리뷰 3–6차. 아래 여섯 건. | DB의 두 번째 stream은 실행 대기. |
| / 3차 low | E/events_test.go · `TestAssignmentPoliciesNameOnlyTheMigrationOwner`. grant에서 먼저 막히는 문제를 피해 00010 원문에서 세 assign 정책의 대상이 CURRENT_USER 하나인지 본다. | 임시 사본에서 events, event_streams, event_epoch의 TO CURRENT_USER를 하나씩 제거해 모두 검출. 실제 DB catalog 검사는 아니다. |
| / 4차 low | P/events_test.go · `TestAStreamLimitsItsLooksAtTheStore`. 저장소·세션의 5초와 실제 종료 한도를 비교한다. C/shutdown_test.go도 10초를 별도로 확인한다. | 공유 상수를 5초로 단축해 검출. |
| / 5차 low (1) | P/events_integration_test.go · `TestEventsOverHTTP`. Bob의 별도 stream이 처음 읽은 후에 탈퇴시킨다. 통지 후 숨겨진 head 0을 실제로 읽으면 한 번 더 깨운다. 다음 Read에 종전 cursor 1로 들어와야 하며 그때 검사용 읽기를 끝내고 HTTP 응답의 정상 끝까지 resync가 없음을 확인한다. | head가 cursor보다 작을 때도 gap으로 처리하는 변형은 컴파일만. 통지가 오지 않으면 한도에서 실패한다. 1초 동안 조용하면 통과하던 판정은 뺐다. |
| / 5차 low (2) | P/events_test.go · `TestLooksAreAKeepaliveApartFromWhenTheyBegan`. 가상 시계로 확인 시작 시각 0·15·30·45초를 비교한다. | timer를 매번 1ms 일찍 재설정하면 29.999초, 44.998초가 되어 검출. |
| / 6차 low (1) | P/events.go, P/events_test.go · `TestNoKeepaliveAfterHubClosedDuringLook`. 느린 읽기 직후 확인 안에서 hub를 닫았다. | 수정 전 ready 뒤 keepalive 재현. 종료 신호를 무시하거나 취소 goroutine에만 의존하면 검출. |
| / 6차 low (2) | P/events_test.go · `TestAnIdleStreamLooksAgainAKeepaliveAfterTheLookThatLetItIn`. 첫 확인의 답을 가상 1초 늦추고 세션이 끝난 stream이 정확히 15초에 끝남을 확인한다. | timer를 첫 확인이 끝난 뒤부터 세면 16초가 되어 검출. 750ms 허용 폭과 느릴 때 통과하던 가지를 없앴다. |
| p1-004b-open-lows-controlplane | ADR-024 결정 30·35, 한계 25. 아래 다섯 건. | SIGPIPE는 명시된 동작을 test로 고정했다. |
| / A-L8 | C/runbook_test.go · `TestTheRunbookSaysWhatUndoing00011Takes`. 전제와 순서, 중복, 문장 속 명령을 검사한다. | migrate에 down flag 추가, 임시 runbook의 옵션 붙은 goose reset, DROP TABLE 코드, (4) 뒤로 옮긴 승인 또는 GOOSE_DRIVER를 각각 검출. |
| / B-L23 | 같은 test에서 (3) version 11 확인 → (4) down 한 번 → (5) version 10 확인과 그 뒤 효과를 설명하는 down 언급을 구별한다. | (4) 뒤에 따옴표가 있거나 없는 goose down을 하나 더 넣어 각각 검출. |
| / B-4 | P/unverified_log_test.go · `TestARevisionThatDoesNotVerifyIsLoggedWithoutItsText`. manifest_format도 넣고 원래 줄의 수준·수·필드를 확인한다. | Error→Info, 같은 줄 두 번, check 필드 추가 모두 검출. |
| / B-5 | C/main_test.go · `TestServeWithoutTheStoreStartsWithAnOldGit`. 원래 JSON 줄의 필드와 가림을 검사한다. | 정상 code 앞에 거부 원문을 담은 같은 키를 추가해 검출. bind와 DB listener를 제거한 외부 overlay에서 비교했다. |
| / 한계 25 / B-L14 | C/audit_output_integration_test.go · `TestAuditExportOutputFailures/closed_pipe`. Unix에서 읽는 쪽을 미리 닫고 기존 TestMain으로 main을 별도 process에서 실행해 signal을 검사한다. | 출력 전에 성공으로 돌아오는 변형은 컴파일만. |
| p1-004b-unverified | 실제 확인과 미검증을 아래에 나눈다. | Compose와 goose CLI 실행 증거는 없다. |
| / 결정 30 / L-32 | 00011 되돌리기는 위 정적 검사만 했다. | goose CLI가 설치되어 있지 않다(`which goose`로 확인). 도구 설치는 범위 밖이다. 폐기용 DB를 쓸 수 있다. |
| / 한계 10-가 | P/events_integration_test.go · `TestConcurrentWorkerEventsDuringAuditExport`. 실제 등록과 폐기를 다섯 작업에서 실행하고 감사 수 증가, 검증, event 순번과 Worker별 등록→폐기를 본다. | E/events.go에서 WorkerRevoked를 저장하지 않는 변형은 컴파일만. 설정 게시·보고의 동시 실행은 configrepo·Worker 범위여서 남겼다. |
| / 한계 10-나 | 00011 도중 실패를 주입하지 않았다. | migration과 그 transaction의 검증은 db/migrations 소관이다. task note와 경로 제한에 따라 여기서 migration을 바꾸거나 되돌리지 않았다. |
| / 한계 10-다 | C/audit_output_integration_test.go · `TestAuditExportOutputFailures/full_disk`. 첫 행 다음에 ENOSPC를 주고 checkpoint 없이 종료 상태 1인지 본다. | 출력 오류를 삼키고 성공으로 처리하는 변형은 컴파일만. 물리 disk를 채우지 않는다. |
| / 한계 10-라 | 기존 C/audit_integration_test.go의 `TestAuditCommandOnARealDatabase`는 분리된 시험 role을 쓴다. | Compose가 role과 접속 URL을 만든다. 그 설치에서 두 명령을 실행하지 않았다. 조정 agent가 실행한다. |
| / 한계 16 / N-4 | 위 `TestConcurrentWorkerEventsDuringAuditExport`에서 head를 읽은 뒤 첫 links 조회 직전에 쓰는 쪽이 모두 commit하게 한다. 앞선 export와 checkpoint·바이트가 같고 다음 검증에서 10행이 늘어야 한다. | REPEATABLE READ를 READ COMMITTED로 바꾼 변형은 컴파일만. 한 번의 경합이며 지속 부하·처리량은 측정하지 않았다. |
| / 결정 27 / L-23 | 소유자 URL을 넣는 shell 절차는 실행하지 않았다. | 폐기용 DB로 할 수 있다. 실제 TTY에서 echo를 끄고 되돌리는 절차여서 환경 변수만 주는 test로 입증할 수 없다. |
| / 한계 1 / L-1·L-2 | 40,000행 초과 backfill 미측정. | 폐기용 DB에서 잴 수 있다. 측정은 이 task 밖인 `db/migrations` 소관이다. |
| / 한계 18 | pack이 들어오는 순간과 겹치는 게시를 재현하지 않았다. | pack 설치 시점의 제어가 internal/configrepo에 필요하며 그 경로는 변경 범위 밖이다. |
| / 한계 25 / B-L14 | 위 closed_pipe가 DB와 별도 process를 쓰는 재현 test다. | 컴파일만. 실제 SIGPIPE 관측은 남았다. |
| / 증거 1–7차 | 다른 git version은 판정 보류다. Apple Git 2.54.0의 두 test가 sandbox에서 실패했다. | host sudo는 허용되지 않았고 root container는 시도하지 않았다. 같은 상태 directory를 쓰는 두 process는 Worker 등록 경로다. 실제 keychain은 BL-045, Windows openable은 BL-035에서 다룬다. |
| / 결정 35 | revision과 git 줄은 위 B-4·B-5로 확인했다. | 세 번째 줄은 configrepo 소관이다. 세 줄의 운영상 정보 손실은 실제 운영 기록과 담당자의 판단이 필요해 확인하지 않았다. |
| / A-L7 | 현행 internal/worker/enroll.go에는 oldKeyID == keyID일 때 건너뛰는 조건이 있다. | Worker가 만드는 새 키와 교체 대상의 관계를 검증해야 한다. 변경 허용 경로 밖이며 과거 변형의 생존을 동등성 증명으로 보지 않았다. |

## 1차 전 작성자가 실행한 명령과 결과

macOS arm64, `go version go1.27.5 darwin/arm64`. `GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local`, `GOCACHE`는 checkout 밖 임시 directory다. 아래 `$pkgs`는 `./cmd/controlplane/... ./internal/controlplane/... ./internal/events/...` 세 인자를 줄여 적었다.

| 명령 | 결과 |
|---|---|
| `gofmt -l` (변경한 Go 파일 11개) | 0, 출력 없음 |
| `go vet $pkgs` · `go vet -tags integration $pkgs` | 각각 0 |
| `go build ./...` | 0. 쓰기 금지된 module cache에 현재 module의 stat 정보를 쓰지 못한다는 경고가 있었다. |
| `go test ./internal/telemetry -run '^TestNoLogCallCarriesAnError$'` | 0 |
| `go test -race -tags integration -run '^$' $pkgs` | 0. 실행할 test를 고르지 않고 빌드와 시작만 확인했다. |
| `GOMAXPROCS=1 go test -race -count=20 -p 3 -failfast $pkgs` | 1. C의 TestServeOpensTheBrowserListenerOverTLSOnly와 P의 TestEventsNeedASession에서 각각 127.0.0.1과 [::1]의 bind가 operation not permitted. E는 통과. 변경 전 1회 실행에서도 같은 제한이 있었다. |
| `GOMAXPROCS=1 go test -race -count=20 -run '<변경한 단위 test 9개>' $pkgs` | 0. 위 표에서 B-5와 integration을 제외한 서로 다른 test 아홉 개. 기본 GOMAXPROCS로 같은 아홉 개를 세 package에서 `-race -count=100`으로도 실행해 0. |
| `GOMAXPROCS=1 go test -race -count=20 -p 3 -skip "$skip" $pkgs` | 1. bind가 필요한 29개를 뺐다. P(4.050초), E(21.400초)는 통과했다. C는 기존 TestServeRefusesAnOldGit 실행 중 package 전체의 10분 한도를 넘겼다(600.284초). |
| `GOMAXPROCS=1 go test -race -count=20 -p 3 -skip "$skip\|^TestServeRefusesAnOldGit$" $pkgs` | 0. 위에서 시간 한도에 걸린 test 하나를 더 분리했다. C 228.391초, P 5.774초, E 21.967초. |
| `go test -race -c -o "$tmp/commands.test" ./cmd/controlplane` 뒤 C에서 `GOMAXPROCS=1 "$tmp/commands.test" -test.run '^TestServeRefusesAnOldGit$' -test.count=5 -test.timeout=10m -test.v` | 4개 process에서 5회씩 모두 0(총 20회, 한 번에 약 21–22초). |
| `git diff --check` | 0 |

위 `$skip`과 아홉 개를 고른 명령은 아래와 같다. `$tmp`는 checkout 밖의 임시 directory다.

```sh
skip='^(TestServeOpensTheBrowserListenerOverTLSOnly|TestBrowserListenerServesOnlyTLS|TestBrowserListenerWithoutACertificateIsPlain|TestServeWithoutTheStoreStartsWithAnOldGit|TestEventsNeedASession|TestAStreamStartsFromNow|TestAStreamReplaysWhatWasMissed|TestAStreamThatCannotResumeSaysResync|TestAStreamThatFallsBehindSaysResync|TestAKeepaliveMovesThePlacePastWhatIsForOthers|TestAStreamEndsWithItsSession|TestAStreamDoesNotUseItsSession|TestAStreamOutlivesTheLimitsOfTheServer|TestStreamsAreBounded|TestClosingTheHubEndsEveryStream|TestWhatARoleMayBeToldIsDecidedFromTheSession|TestAStreamEndsWhenTheStoreFails|TestAReaderFromBeforeTheFirstEvent|TestARunOfNumbersThatEndsSaysResync|TestAStreamThatIsHiddenIsNotARunThatEnded|TestABusyStreamEndsWithItsSession|TestWhatWasReadForARoleThatWasLostIsNotSent|TestTheFirstEventsAreNotSentOnTheLookThatLetTheStreamIn|TestAStreamThatWasSlowToOpenIsNotOpenedOnAnOldLook|TestALookAfterAReadIsFollowedByAKeepalive|TestAStreamThatOpensQuicklyLooksAtItsSessionOnce|TestAReaderThatDoesNotReadIsCutOff|TestClosingTheHubEndsAStreamThatWaitsOnTheStore|TestClosingTheHubEndsAStreamThatWaitsOnItsReader)$'
GOMAXPROCS=1 go test -race -count=20 -run 'Test(BrowserShutdownCutsPendingRequests|RequestFailureLevel|ARevisionThatDoesNotVerifyIsLoggedWithoutItsText|AnIdleStreamLooksAgainAKeepaliveAfterTheLookThatLetItIn|LooksAreAKeepaliveApartFromWhenTheyBegan|NoKeepaliveAfterHubClosedDuringLook|AStreamLimitsItsLooksAtTheStore|TheRunbookSaysWhatUndoing00011Takes|AssignmentPoliciesNameOnlyTheMigrationOwner)$' ./cmd/controlplane/... ./internal/controlplane/... ./internal/events/...
```

변형은 모두 checkout 밖에 만들었다. Go는 `GOMAXPROCS=1 go test -race -overlay <json> -run '^Test…$' -count=1 <package>`로 한 번에 한 곳을 바꿨다. 위 표에서 검출한 Go 변형은 해당 test의 assertion 실패로 종료 상태 1이었다. B-5는 별도 overlay에서 DB listener 시작을 생략하고 listen이 http.ErrServerClosed를 돌려주게 했다. 그 조건에서 정상본 0, 중복 키 변형 1이다. 같은 정상 overlay로 `GOMAXPROCS=1 go test -race -count=20 -overlay <json> -run '^TestServeWithoutTheStoreStartsWithAnOldGit$' ./cmd/controlplane`도 통과했다(173.321초). runbook과 00010은 `go test -race -c`로 만든 test binary를 원본과 변형 파일을 둔 임시 tree에서 각각 실행했다(원본 0, 각 변형 1). SQL과 runbook의 명령을 실행하지 않았다. integration 변형 다섯 개는 `go test -race -overlay <json> -tags integration -c -o <임시 파일> <package>`가 모두 0이다. 컴파일은 변형 검출 횟수에 넣지 않았다.

## 범위 밖에서 재현한 문제

`git version 2.54.0 (Apple Git-157)`에서 `go test -race -count=1 ./internal/configrepo -run '^Test(AMissingCommitHasACauseForTheLog|ARepositoryThatCannotBeReadIsNotOneThatLostACommit)$' -v`는 기본 PATH에서 1이다. 두 test가 `store_test.go:694,931`에서 없는 commit을 `store.unreadable`로 받았다. 같은 명령 앞에 `PATH="/Library/Developer/CommandLineTools/usr/bin:$PATH"`를 두면 둘 다 통과했다.

빈 bare 저장소에 40자리 a를 넣어 `internal/gitexec.Git.Env`와 같은 조건으로 두 실행 파일을 비교했다. 다음은 재현 방법이다.

```sh
dir=$(mktemp -d)
git -c init.defaultBranch=main init --bare "$dir/empty.git"
for exe in /usr/bin/git /Library/Developer/CommandLineTools/usr/bin/git; do
  printf 'aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa\n' |
    env -i PATH=/usr/bin:/bin LC_ALL=C GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null \
    GIT_ATTR_NOSYSTEM=1 GIT_TERMINAL_PROMPT=0 GIT_OPTIONAL_LOCKS=0 GIT_DIR="$dir/empty.git" \
    "$exe" -c core.hooksPath=/dev/null -c gc.auto=0 cat-file '--batch-check=%(objecttype)'
done
```

둘 다 0과 `… missing`이다. 이 sandbox에서 /usr/bin/git만 stderr에 `confstr() failed with code 5: couldn't get path of DARWIN_USER_TEMP_DIR; using /tmp instead`를 경고한다. `internal/gitexec/gitexec.go`의 RunHeeding이 stderr 유무를 넘기고 `internal/configrepo/store.go:633–636`의 isCommit이 missing과 경고를 함께 받으면 읽기 실패로 분류한다(ADR-024 결정 7). 제한 없는 host에서도 생기는지는 모른다. 두 package를 고치지 않았다.

## 독립 리뷰 1차 뒤의 수정

2026-12-24 · `c596ccc` · P1-004K / BL-109 · PR #56. A(`P1-004K_claude_a_1.md`) **FAIL**, B(`P1-004K_claude_b_1.md`) **FAIL**. 두 보고서를 모두 읽은 뒤 수정했다. 아래는 작성자의 처리와 자체 검증이다. 각 판정은 해당 reviewer가 다시 본다.

### ADR-024 결정 2 끝의 P1-004K 문단 교체안

> **(2026-12-24에 더한 것, P1-004K·BL-109)** REST의 기본 실패 처리에서 `request failed`는 `errorClass`가 `cancelled`이고 요청 context의 취소 원인이 `context.Canceled`이며 서버의 HTTP/2 쓰기 한도 표시가 없을 때만 INFO로 남긴다. 탭을 닫았다는 사실 자체를 알 수는 없어 이 셋을 요청한 쪽이 끊은 신호로 쓴다. 서버가 종료로 끊은 요청, 기한 초과, 하위 작업만 취소된 경우와 그 밖의 실패는 ERROR로 남긴다. 종료 때는 연결을 닫기 전에 요청 context를 `http.ErrServerClosed`로 취소한다. gateway는 바로 끊고 browser는 10초를 기다린 뒤 남은 요청을 끊는다. HTTP/2에서 응답을 시작하기 전에 browser API의 쓰기 한도(handler 진입부터 기본 30초)나 gateway 등록의 쓰기 한도(30초)가 오면 요청에 먼저 표시하고 stream을 끊는다. 설정 작업이 기한을 옮기면 그 기한을 따르고, event stream은 응답을 시작하면 쓰기마다 제 한도를 쓴다. 오류 분류와 503 `unavailable`의 `traceId`는 그대로다. 응답 전에 쓰기 한도로 끊은 stream에는 503이 닿지 않는다. 종료 때는 연결이 닫히기 전에 응답이 닿을 수도 있다. 버린 대안 (가) 분류와 취소 원인만 본다 — 서버의 HTTP/2 reset도 일반 취소여서 장애가 INFO에 묻힌다. (나) 쓰기 한도보다 먼저 요청 기한을 둔다 — 등록을 일찍 끊고 reset 대신 503을 보낼 수 있으며 일률적으로 걸면 긴 stream도 끊긴다.

### 구현과 영향

- C/main.go의 `runListeners`는 `serve`가 두 서버를 만든 뒤 호출하는 부분이다. 각 listener에 `BaseContext`를 지정한 뒤에만 시작한다. 한 context를 공유하면 gateway를 닫을 때 browser의 유예도 끝나므로 둘을 따로 두었다. gateway 구성 오류는 두 listener를 열기 전에 반환한다. 시작 뒤에 `defer cutRequests(nil)`로 빠지는 길을 없앴다. gateway의 연결 종료와 WSS 정리·drain, browser의 Shutdown 순서는 유지한다. `internal/gateway`는 변경하지 않았다.
- Go 1.27.5의 `net/http/internal/http2/server.go`에서 쓰기 만료와 peer reset 모두 stream의 context를 일반 취소한다. C/browser_tls.go와 C/main.go는 HTTP/2의 browser API와 gateway 등록에 P/write_limit.go의 `TrackWriteLimit`을 쓴다. browser에서는 handler 진입 때 기존 쓰기 timer를 풀고 그 시점부터 서버의 `WriteTimeout`을 센다. 따라서 stream 생성부터 handler 진입까지의 지연만큼 만료가 늦어질 수 있다. gateway에서는 기존 wrapper가 정한 절대 시각을 그대로 받는다. 따라서 등록 한도를 중복 정의하지 않았다. HTTP/1.1의 쓰기 한도는 context를 취소하지 않으므로 그대로 두었다.
- 응답 전 timer는 아직 살아 있는 요청에 표시한 뒤 `ResponseController`로 기한을 만료시킨다. 경과 시간만 보면 peer가 떠난 뒤 늦게 돌아온 DB 오류를 잘못 가른다. timer를 교체하거나 응답을 시작하거나 handler에서 돌아갈 때 실행 중인 callback까지 기다린다. 응답 시작부터 남은 쓰기 시간은 다시 net/http가 맡는다. 요청 context에 새 기한은 없다. stream의 확인·읽기·쓰기 한도와 첫 ready·resync도 그대로다.
- P/auth.go의 `fail`에서만 표시를 읽는다. 두 HTTP/2 한도에서 기다리던 client는 여전히 `INTERNAL_ERROR` reset을 받고 이때의 DB 대역은 `cancelled`다. gateway 종료 때는 등록 대기가 연결을 닫기 전에 풀리므로 빠르면 기존 503 `unavailable`과 traceId가 client에 닿을 수 있고, 늦으면 연결이 먼저 끊긴다. 두 순서를 모두 시험했다. 정상 응답·인증·세션·권한·등록 규칙·오류 분류·감사 쓰기·계약을 바꾸지 않았다. 롤백은 이번 코드와 test diff를 함께 되돌리는 것이다.

### 지적별 처리

| reviewer·ID | 심각도 | 처리와 근거 |
|---|---|---|
| A-M1 | medium · 필수 | 두 HTTP/2 쓰기 한도와 두 protocol의 gateway 종료를 ERROR로 구별했다. C/request_level_test.go의 `TestListenerFailureLevel`과 아래 R1 변형. 시작 오류의 일반 취소도 없앴다. |
| B-M1 | medium · 필수 | 위 세 경로와 양 listener의 peer 끊김을 TLS로 대조했다. 같은 test에서 실제 client 결과도 본다. P/write_limit_test.go로 기한 인계도 검사한다. ADR은 위 교체안을 조정 agent에게 넘긴다. |
| A-L1 | low | C/shutdown_test.go의 `TestBrowserShutdownCutsPendingRequests`가 `serve`의 `runListeners`를 지난다. m9·m9b 검출. |
| A-L2 | low | P/events_test.go의 `TestNoKeepaliveAfterHubClosedDuringLook/after_read`가 첫 Done을 호출한 watcher를 붙들고 handler가 닫힌 hub를 직접 보게 했다. m4와 읽기 뒤의 단독 변형 검출. |
| A-L3 | low · 기록 필수 | 항목별 미실행 사유를 바로잡고 다른 git version은 판정 보류로 고쳤다. 남은 부분별 이관 표는 아래에 있다. |
| A-L4 | low | backtick 없는 명령 누락과 무해한 수정의 오탐을 아래 표에 남겼다. |
| A-L5 | low | 운영 문구는 조정 agent 담당이다. 아래 표에 남겼다. |
| A-L6 | low | 소유자 승인 요청에 ADR과 P/auth.go의 log 수준 변경, 한도·종료 시 client 영향을 함께 명시하도록 조정 agent에게 인계한다. |
| A-L7 | low | 머리말과 연결 없이 만든 events 요청의 설명을 고쳤다. git 종료 상태는 조정 agent 담당이다. |
| A-L8 | low | Apple Git 경고 재현 조건과 영향은 아래 표에 남겼다. |
| B-L1 | low | P/events_test.go의 `TestNoKeepaliveAfterHubClosedDuringLook`에 `timer`를 더했다. `due.C`에서만 검사를 우회한 e2 검출. |
| B-L2 | low | C/shutdown_test.go는 연결 Close 진입 시, C/request_level_test.go는 gateway listener Close 진입 시 원인을 읽는다. 두 순서 반전과 잘못된 연결을 검출했다. |
| B-L3 | low | 00010 원문 검사의 한계와 catalog 확인을 아래 표에 남겼다. |
| B-L4 | low · merge 전 기록 필수 | goose·Compose·root·backfill의 사유를 고쳤다. 미완료 부분의 module과 조건을 아래 표로 분리했다. |
| B-L5 | low | 두 reviewer가 `cat-file --batch-check`에서 본 값은 종료 0, stderr 0 byte다. 아래 조정 agent 원문의 종료 1은 해당 agent가 정정한다. |
| B-L6 | low | ADR-019·024의 과거 한계에 날짜별 주석을 붙이는 일은 조정 agent 담당이다. 아래 표에 남겼다. |

### 1차 뒤의 검증

macOS arm64, Go 1.27.5, 앞 절과 같은 offline 설정과 세 package(`$pkgs`). 별도 임시 GOCACHE와 checkout 밖의 변형 파일을 썼다. C/browser_tls_test.go는 helper의 생성자 호출 인자만 맞췄다. 기존 loopback test의 단언은 바꾸지 않았다.

- C/request_level_test.go는 `synctest` 안에서 두 서버의 실제 `ServeTLS`, `http.Transport`, router와 gateway 등록 wrapper를 `net.Pipe`로 연결한다. 인증서와 키는 test가 새로 만든다. `GET /v1/session`의 Authenticate와 `POST /v1/workers/enroll`의 Enroll만 DB처럼 context가 끝나기를 기다린다. 양 listener에서 HTTP/1.1 연결 끊김과 HTTP/2 stream 취소는 INFO이고 두 30초 한도와 종료는 ERROR다. HTTP/2 peer 취소와 기한 만료 뒤 pipe가 열려 있는지도 본다. 실제 브라우저, PostgreSQL, TCP는 쓰지 않았다. C/shutdown_test.go는 같은 기동·종료 경로에서 가상 10초, 본문 전 POST와 stream 진입 중인 GET, 연결이 닫히는 순간을 본다. process가 pool.Close를 끝낼 때까지의 시간은 측정하지 않았다.
- 초안의 GOMAXPROCS=1 `go test -race -count=20`에서 gateway HTTP/1.1 종료 중 TLS close_notify 쓰기가 버퍼 없는 pipe에서 멈췄다(기본 10분 한도에서 실패, `-count=50 -timeout 20s`로 재현). 종료를 먼저 마치는 경우에는 DB 대역의 반환을 붙들고, 응답이 먼저인 경우에는 listener의 Close 진입에서 client가 응답을 읽을 때까지 기다리게 분리했다. 대기 시간으로 통과를 정하지 않는다.
- P/write_limit_test.go는 연결 없이 recorder로 events route의 가상 45초와 쓰기별 10초 인계를 본다. 설정 기한 연장은 controller로 재현했다. 실제 TLS stream의 지속 시간을 잰 값은 아니다.

| 명령 | 결과 |
|---|---|
| `gofmt -l` (이번 Go 파일 9개) | 0, 출력 없음 |
| `go vet $pkgs`, `go vet -tags integration $pkgs` | 각각 0 |
| `go build ./...` | 0. 읽기 전용 module cache에 stat 정보를 쓰지 못한다는 경고가 있었다. |
| `go test -race -tags integration -run '^$' $pkgs` | 0, 컴파일과 시작만 확인 |
| `go test -race -run '^TestNoLogCallCarriesAnError$' ./internal/telemetry` | 0 |
| `go test -race -count=20 -timeout 40m -failfast -p 3 $pkgs` | 기본·GOMAXPROCS=1 모두 1. C의 TestServeOpensTheBrowserListenerOverTLSOnly(127.0.0.1), P의 TestEventsNeedASession([::1])에서 bind operation not permitted. E는 양쪽 통과. |
| `go test -race -count=100 -run 'Test(ListenerFailureLevel\|WriteLimitHandoff\|NoKeepaliveAfterHubClosedDuringLook\|BrowserShutdownCutsPendingRequests\|RequestFailureLevel)$' -timeout 90s ./cmd/controlplane ./internal/controlplane` | 기본·GOMAXPROCS=1 모두 0. 같은 명령을 `-count=20`으로도 양쪽 통과했다. `TestListenerFailureLevel`만 GOMAXPROCS=1에서 120회 더 통과. |
| `go test -race -count=20 -p 3 -skip "$skip\|^TestServeRefusesAnOldGit$" -timeout 40m $pkgs` | 위의 loopback 29개와 별도로 돌린 git test 한 개를 제외했다. 기본·GOMAXPROCS=1 모두 0. C는 각각 138.267초·291.775초, P는 6.805초·7.490초, E는 21.590초·21.615초. |
| `go test -race -c -o "$TMPK/commands.test" ./cmd/controlplane` 뒤 C에서 `"$TMPK/commands.test" -test.run=^TestServeRefusesAnOldGit$ -test.count=5 -test.timeout=15m` | 두 설정 각각 4개 process에서 5회씩 20회 모두 0. TMPK는 checkout 밖 임시 directory다. |
| `git diff --check` | 0 |

각 변형은 `go test -race -count=1 -timeout 25s -overlay=<json> -run <test> <package>`로 확인했다. keepalive는 각 변형을 기본·GOMAXPROCS=1에서 각각 `-count=50`으로 돌렸다. 아래 실패는 모두 단언 실패(종료 1)다.

| test | 변형 | 검출 결과 |
|---|---|---|
| TestListenerFailureLevel | R1. fail의 표시 검사를 제거하고 gateway에서 원인을 주지 않고 Close. 한도 처리도 통째로 건너뛰어 net/http가 직접 만료시키는 변형까지 따로 확인 | browser와 등록의 HTTP/2 한도, gateway 종료 HTTP/1.1·HTTP/2 모두 INFO가 되어 실패 |
| 같은 test | 표시를 false로 고정 / INFO를 ERROR로 고정 | 앞 변형은 두 한도, 뒤 변형은 두 listener의 두 protocol에서 peer 취소 모두 실패 |
| 같은 test | gateway Close를 cut 앞으로 이동 / 기본 실패의 503을 502로 변경 | 앞 변형은 종료 시 원인, 뒤 변형은 빠른 등록 응답의 상태에서 두 protocol 모두 실패 |
| TestBrowserShutdownCutsPendingRequests | m9 무동작 cut, m9b Background, B의 m5 Close 먼저, nil 원인 | 각 변형에서 GET·POST 모두 실패. A의 m14가 바꾸던 defer 자체는 구성 순서 변경으로 제거했다. |
| TestNoKeepaliveAfterHubClosedDuringLook | m4 공통 확인 제거 / 읽기 뒤만 우회 / e2 timer만 우회 | 양 설정에서 m4는 두 경로 각각 50/50, 단독 변형은 해당 경로만 각각 50/50 실패 |
| TestWriteLimitHandoff | 응답 시작 때 기한 복원 삭제 / 응답 시작 뒤 기한 갱신 무시 | 앞 변형은 stream과 설정, 뒤 변형은 stream에서 실패 |

조정 agent는 loopback 허용 환경에서 위 세 package를 두 설정으로 `go test -race -count=20 -timeout 40m $pkgs`로 다시 돌리고, 새 diff에서 `make check`와 폐기용 DB의 `make test-integration`, 최신 CI와 두 reviewer의 재검토를 확인한다. 1차 전 조정 agent의 통과 기록을 새 diff의 결과로 쓰지 않는다.

### 남은 부분과 이관

아래 표가 맨 아래 조정 agent의 1차 전 “남은 것”을 대체한다. 원래의 기록은 보존했다. 아래의 goose와 Compose 작업에는 소유자의 접속값이 필요하지 않다. 기존 ID가 있는 부분은 해당 항목에 연결한다. 이 checkout에서 registry는 수정하지 않았다.

| 항목 | 남은 부분 | module | 필요한 때 | 이관 |
|---|---|---|---|---|
| 결정 30 / L-32 | 미설치인 goose v3.30.2 CLI로 runbook의 00011 되돌리기 명령을 그대로 쳐서 결과 확인 | cmd/controlplane · db/migrations | 도구와 폐기용 DB가 준비될 때 | registry: BL-109의 줄 `P1-004K 뒤에 남은 것 / 결정 30 / L-32`. 2026-12-25에 등록 |
| 한계 10-가 | 설정 게시와 Worker 보고를 감사·event 기록과 동시에 실행 | internal/configrepo · internal/worker | 설정 동시성 검증 때 | registry: BL-109의 줄 `P1-004K 뒤에 남은 것 / 한계 10-가`. 2026-12-25에 등록 |
| 한계 10-나 | 00011 도중 실패를 주입하고 transaction 되돌림 확인 | db/migrations | migration 검증 범위와 필요한 승인이 갖춰질 때 | registry: BL-109의 줄 `P1-004K 뒤에 남은 것 / 한계 10-나`. 2026-12-25에 등록 |
| 한계 10-라 | Compose 설치의 role로 audit verify·export 종료 상태와 checkpoint 확인. 조정 agent가 실행한다 | deploy/compose · cmd/controlplane | 일회용 Compose 설치에서 | **끝냈다**(2026-12-24, 아래 "Compose 설치에서의 `audit verify`·`audit export`"). registry에 올리지 않는다(2026-12-25에 고침: A-N4, B-N2) |
| 한계 16 / N-4 | 쓰는 쪽이 많은 지속 부하에서 snapshot 일관성과 처리량 측정 | internal/audit | 장시간 동시 export 검증 때 | registry: BL-109의 줄 `P1-004K 뒤에 남은 것 / 한계 16 / N-4`. 2026-12-25에 등록 |
| 결정 27 / L-23 | owner URL 입력 절차와 TTY echo 복구 확인 | docs/runbooks/RECOVERY.md · cmd/controlplane | 실제 TTY와 폐기용 DB가 있을 때 | registry: BL-109의 줄 `P1-004K 뒤에 남은 것 / 결정 27 / L-23`. 2026-12-25에 등록 |
| 한계 1 / L-1·L-2 | 40,000행을 넘는 backfill 시간 측정 | db/migrations | 큰 DB의 00011 적용 시간 산정 때 | registry: BL-109의 줄 `P1-004K 뒤에 남은 것 / 한계 1 / L-1·L-2`. 2026-12-25에 등록 |
| 한계 18 | pack 도착과 게시가 겹치는 순서를 재현 | internal/configrepo | pack 설치 시점을 제어할 수 있을 때 | registry: BL-109의 줄 `P1-004K 뒤에 남은 것 / 한계 18`. 2026-12-25에 등록 |
| 증거 1–7차 / root | root 서버에서 저장소 권한과 오류 분류 확인. host sudo 금지, root container 미시도 | cmd/controlplane · internal/configrepo | 격리된 root 실행 환경에서 | registry: BL-109의 줄 `P1-004K 뒤에 남은 것 / 증거 1–7차 (root로 도는 서버)`. 2026-12-25에 등록 |
| 증거 1–7차 / 다른 git version | 판정 보류. Apple Git 2.54.0을 sandbox 밖에서 재검증하고 버전 영향 분리 | internal/gitexec · internal/configrepo | 같은 실행 파일로 두 환경을 비교할 때 | registry: BL-109의 줄 `P1-004K 뒤에 남은 것 / 증거 1–7차 (다른 git version)`. 2026-12-25에 등록 |
| 증거 1–7차 / 두 process | 같은 상태 directory를 쓰는 실제 두 process의 경합 확인 | cmd/worker · internal/worker | Worker 등록 경합 시험 때 | registry: BL-109의 줄 `P1-004K 뒤에 남은 것 / 증거 1–7차 (두 process)`. 2026-12-25에 등록 |
| 증거 1–7차 / 실제 keychain (BL-045) | 실제 keychain에서 재등록·실패 시 키 정리 확인 | internal/worker | 해당 Mac과 소유자 동의가 있을 때 | registry: BL-045의 줄 `p1-004b-unverified / 증거 1–7차 (실제 keychain의 몫)`. main의 registry에 이미 있었다: 더하지 않았다(2026-12-25에 확인) |
| 증거 1–7차 / Windows (BL-035) | Windows의 `openable` 동작 확인 | internal/configrepo/store.go | 해당 검증 환경과 선행 조건이 갖춰질 때 | registry: BL-035의 줄 `p1-004b-unverified / 증거 1–7차 (Windows의 몫)`. main의 registry에 이미 있었다: 더하지 않았다(2026-12-25에 확인) |
| 결정 35 | 옮긴 세 번째 log 줄의 검증과 세 줄에서 잃은 정보에 대한 운영자 판단 | internal/configrepo · internal/controlplane · cmd/controlplane | 운영자가 실제 기록으로 진단 가능성을 검토할 때 | registry: BL-109의 줄 `P1-004K 뒤에 남은 것 / 결정 35`. 2026-12-25에 등록 |
| P1-004B / A-L7 | L16-same-key-unguarded 변형의 동등성 검증 | internal/worker/enroll.go | 등록 시 새 키와 교체 대상의 관계 검증 때 | registry: BL-109의 줄 `P1-004K 뒤에 남은 것 / A-L7 (P1-004B)`. 2026-12-25에 등록 |
| A-L4 (low) | backtick 밖의 DROP TABLE·controlplane migrate 누락, 무해한 코드 표기와 GOOSE_DBSTRING 반복의 오탐 | cmd/controlplane/runbook_test.go | RECOVERY.md의 00011 절차 편집 때 | registry: BL-109의 줄 `P1-004K 독립 리뷰 1차 / reviewer A L4`(low). 2026-12-25에 등록 |
| A-L5 (low) | cancelled 행에 INFO와 ERROR의 운영상 차이를 적기 | docs/runbooks/RECOVERY.md | log 수준 변경 반영 때 | **끝냈다**(`bdb3129`가 `cancelled` 행에 적었다). registry에 올리지 않는다(2026-12-25에 고침: A-N4, B-N2) |
| A-L8 (low) | DARWIN_USER_TEMP_DIR 경고가 missing을 store.unreadable로 바꾸는 조건 추적 | internal/gitexec · internal/configrepo | P2 이후 Apple Git을 제한된 sandbox에서 돌릴 때 | registry: BL-109의 줄 `P1-004K 독립 리뷰 1차 / reviewer A L8`(low). 2026-12-25에 등록 |
| B-L3 (low) | 세 _assign 정책의 실제 대상 role을 pg_policies로 확인 | internal/events | 후속 migration이 정책에 닿을 때 | registry: BL-109의 줄 `P1-004K 독립 리뷰 1차 / reviewer B L3`(low). 2026-12-25에 등록 |
| B-L6 (low) | ADR-019의 3–6차 항목과 ADR-024 한계 10·16·25에 날짜와 해결 범위 주석 | docs/adr/ADR-019.md · ADR-024.md | 조정 agent가 이번 결과를 기록할 때 | registry: BL-109의 줄 `P1-004K 독립 리뷰 1차 / reviewer B L6 (ADR-019의 몫)`(low). ADR-024의 몫은 `bdb3129`가 적었다. 2026-12-25에 등록 |

## 독립 리뷰 2차 뒤의 수정

2026-12-25 · P1-004K / BL-109 · PR #56. A(`review_a_2.md`)·B(`review_b_2.md`) 모두 `bdb3129`에서 **PASS**, 각각 1차 M1을 닫았다. 두 보고서를 모두 읽은 뒤 한 번에 고쳤다. 아래는 작성자의 자체 검증이다. 두 판정은 이 수정 전 commit에 대한 것이다.

| reviewer·ID | 심각도 | 처리와 근거 |
|---|---|---|
| A-N1 | low | P/write_limit.go의 `finish`에서 peer가 끊은 stream에 기한을 다시 걸지 않는다. P/write_limit_test.go의 `TestWriteLimitOnReturn/peer_reset`이 수정 전과 조건을 뺀 변형에서 모두 실패했다. |
| A-N2 | low | C/request_level_test.go의 `TestListenerShutdownTiming`이 두 요청의 종료 시각을 함께 본다. x1 검출. |
| A-N3 | low | `TestListenerFailureLevel`에 peer가 먼저 떠나고 저장소가 늦게 답하는 경우를 더했다. P/write_limit_test.go의 `TestWriteLimitJoinsReset`이 표시 순서와 실행 중인 callback을 기다리는 것까지 본다. w5·w9·w7 검출. |
| A-N4 | low | 머리말의 commit을 바로잡았다. 조정 agent가 지난 실행 명령의 `TestGatewayShutdown`은 일치한 test가 없었다고 밝히고 A-L5의 이관 표와 통합 재실행 결과를 정리한다. |
| B-N1 | low | A-N3과 같은 세 가지다. 두 listener의 INFO와 두 경합을 가상 시계로 고정했다. |
| B-N2 | low · merge 전 기록 | 머리말은 위와 같다. 조정 agent가 이미 끝낸 한계 10-라와 A-L5를 이관 표에서 정정하고 미완료로 등록하지 않는다. 통합 재실행과 남은 registry 등록·task 기록은 조정 agent가 맡는다. |
| B-O1 | 변경 범위 밖이며 이 변경에 대한 지적이 아니다. reviewer는 그 자체로는 medium으로 본다. | 조정 agent가 BL-048의 `sse-over-https-http2-unverified`에 B가 재현한 기존 결함으로 등록한다. 아래 조건 참조. |

### 기한 인계와 test가 보는 것

- Go 1.27.5의 `net/http/internal/http2/server.go`를 읽었다. `processResetStream`은 요청 context를 취소하고 `closeStream`은 그때 있는 timer를 멈추고 stream을 지운다(1553–1614행). 진입 때 이미 해제한 쓰기 timer는 여기서 멈출 수 없다. 이때 `SetWriteDeadline`에 미래 시각을 주면 stream 상태를 확인하지 않고 새 timer를 만든다(2740–2764행). 이 timer가 stream을 붙들고 있다가 `onWriteTimeout`이 `INTERNAL_ERROR`를 보낸다(1855–1863행). 닫힌 stream에도 `RST_STREAM`은 허용한다(1088–1095행).
- `finish`는 callback을 기다린 뒤 기존 만료 표시와 함께 `context.Cause(w.ctx)`를 본다. 일반 취소(`context.Canceled`)면 인계를 생략한다. 종료 신호(`http.ErrServerClosed`)가 먼저 왔을 때는 아직 응답을 쓸 수 있어 기존 기한을 유지한다. `TestWriteLimitOnReturn`은 30초 한도에서 1초 뒤 응답 없이 돌아간다. recorder에 남은 호출은 peer reset을 대신한 일반 취소 때는 진입 때의 해제 한 번, 살아 있는 요청과 종료 때는 해제와 원래 절대 시각의 복원이다. 실제 frame 수나 메모리 보유량을 재지 않았다. 확인 직후 net/http가 기한을 걸기까지의 사이에 들어오는 reset은 이 검사로 막을 수 없다.
- `TestListenerFailureLevel`의 `peer_late_return`은 두 listener의 HTTP/1.1·HTTP/2에서 한도 전에 요청이 취소된 것을 확인하고 가상 31초 뒤 DB 대역을 풀어 `INFO cancelled` 한 줄을 본다. `TestWriteLimitJoinsReset`은 만료 시각을 받은 writer를 붙들어 표시를 읽고 `synctest.Wait`로 `finish`가 기다리는지 본다. `TestListenerShutdownTiming`은 `runListeners`에서 두 HTTP 서버에 `net.Pipe`로 요청을 하나씩 걸고 두 handler의 반환을 붙든다. gateway의 drain 대기가 없을 때 gateway는 즉시, browser는 10초에 취소된다. TLS·등록 처리는 앞의 listener test가 본다.
- B-O1의 module은 `internal/controlplane/events.go`다. 인증서를 쓴 browser listener에서 HTTP/2로 연결한 한가한 event stream은 마지막 쓰기의 10초 기한이 남아 첫 15초 keepalive 전에 reset된다. B가 변경 전에도 재현했다. 기존 `TestWriteLimitHandoff`의 45초는 recorder에서 기한 호출을 본 값이다. 수정은 ADR-019 결정 8에 닿아 별도 승인이 필요하다. 실제 HTTPS에서 36초 넘게 연결을 유지하고 끊긴 뒤 재생되는지도 확인해야 한다. 이 수정에서 event stream의 쓰기 기한은 건드리지 않았다.

### 2차 뒤의 검증

macOS arm64, Go 1.27.5, 앞 절과 같은 offline 설정과 checkout 밖 임시 GOCACHE를 썼다. 이 절의 `$pkgs`는 `./cmd/controlplane/... ./internal/controlplane/... ./internal/events/... ./internal/gateway/...`다.

| 명령 | 결과 |
|---|---|
| `gofmt -l cmd/controlplane internal/controlplane` | 0, 출력 없음 |
| `go vet $pkgs`, `go vet -tags integration $pkgs` | 각각 0 |
| `go build ./...` | 0. 읽기 전용 module cache에 stat 정보를 쓰지 못한다는 경고가 있었다. |
| `go test -race -count=50 -run '^Test(ListenerFailureLevel\|ListenerShutdownTiming\|WriteLimitHandoff\|WriteLimitOnReturn\|WriteLimitJoinsReset\|BrowserShutdownCutsPendingRequests\|RequestFailureLevel\|NoKeepaliveAfterHubClosedDuringLook)$' ./cmd/controlplane ./internal/controlplane` | 기본·`GOMAXPROCS=1` 모두 0 |
| `go test -race -count=5 $pkgs` | 1. sandbox에서 loopback bind가 `operation not permitted`로 거부됐다. C의 `TestServeOpensTheBrowserListenerOverTLSOnly` 등과 `internal/gateway`의 `TestAwaitConfig` 등은 IPv4에서 실패했다. P는 `TestEventsNeedASession`에서 `httptest`가 IPv6 listener를 열지 못해 panic으로 중단됐다. E만 통과(6.230초). |
| `git diff --check` | 0 |

변형은 checkout 밖에서 `go test -race -count=1 -timeout 25s -overlay=<json> -run <test> <package>`로 한 건씩 돌렸다. C는 위의 Listener 두 test와 BrowserShutdown, P는 WriteLimit 세 test다. 첫 다섯 변형은 해당 test만 골라 `-count=50 -timeout 90s`로 기본·`GOMAXPROCS=1`에서도 반복했다. 검출은 정상본 통과 뒤 변형에서 단언으로 실패한 것(종료 1)이다.

| 변형 | 결과 |
|---|---|
| A-N1 · 인계 때 일반 취소 검사 제거 | `TestWriteLimitOnReturn/peer_reset`에 30초 기한이 다시 남아 양쪽 50/50 검출 |
| w5 · timer에서 요청 종료 검사 제거 | `peer_late_return`의 browser·gateway HTTP/2가 각각 ERROR로 바뀌어 양쪽 각각 50/50 검출 |
| w9 · reset 뒤에 표시 | `TestWriteLimitJoinsReset`이 reset 진입 때 표시가 없어 양쪽 50/50 검출 |
| w7 · 실행 중인 callback을 기다리지 않음 | 같은 test에서 writer를 풀기 전에 반환해 양쪽 50/50 검출 |
| x1 · gateway가 browser의 context와 cut을 공유 | `TestListenerShutdownTiming`에서 둘 다 0초라 양쪽 50/50 검출 |
| w1 · 인계 제거 / w2 · 응답 시작 뒤 갱신 무시 / w4 · 진입 때 해제 생략 | `TestWriteLimitHandoff`에서 각각 검출. w1·w4는 `TestWriteLimitOnReturn`도 검출 |
| 만료 표시를 false로 고정 / 추적 전체 생략 / r1a · fail에서 표시 무시 / r1c·r1d · browser 또는 등록의 추적만 생략 | 각각 해당 HTTP/2 한도에서 검출. r1c의 첫 overlay는 사용하지 않는 import로 컴파일 실패해 그 import를 빼고 다시 돌린 결과다. |
| r1b · gateway 원인 없이 취소 / r3 · Close 먼저 / R1 · r1a와 r1b 함께 / e502 · 503을 502로 변경 | 앞 셋은 두 protocol의 gateway 종료, R1은 양쪽 HTTP/2 한도도 검출. e502는 두 `shutdown_response`에서 검출 |
| r2 · INFO를 ERROR로 고정 | 두 listener의 두 protocol에서 바로 돌아오는 경우와 늦게 돌아오는 경우 모두 검출 |
| m9 · browser cut 생략 / m9b · BaseContext 미지정 / m5 · Close 먼저 / m8 · nil 원인 / m7 · Close 제거 / 유예 9초 | `TestBrowserShutdownCutsPendingRequests`에서 각각 두 요청 모두 검출. 앞 다섯은 listener의 종료 test에서도, 9초는 두 listener의 시각 비교에서도 검출 |
| 인계 때 만료 표시 검사 제거 / HTTP/1.1도 추적 | 각각 0, 미검출. 전자는 reset으로 이미 일반 취소가 된 경우 새 검사도 인계를 막는다. 후자는 HTTP/1.1에서 wrapper를 거치는지 직접 보지 않는다. |

조정 agent가 loopback을 허용한 환경에서 네 package의 `go test -race -count=5 $pkgs`, `make check`와 폐기용 DB의 `make test-integration`을 새 diff로 다시 돌리고 결과를 덧붙인다. 최신 commit의 CI·재검토와 소유자 승인도 남았다.

## 조정 agent의 실행 결과 (2026-12-24)

이 절은 구현자(Codex CLI)의 글이 아니다. 조정 agent(Claude Code)가 구현자의 변경을 저장소의 작성자 identity로 commit한 뒤(`61512ae`: 위의 "미커밋 변경"이 그 commit이다) loopback과 Docker를 쓸 수 있는 장비(macOS arm64, go1.27.5)에서 돌린 것이다. 독립 리뷰가 아니다. 같은 장비에서 다른 test의 반복이 함께 돌고 있었다.

| 한 것 | 결과 |
|---|---|
| `gofmt -l cmd/controlplane internal/controlplane internal/events` | 출력 없음 |
| `go vet $pkgs`, `go vet -tags integration $pkgs` | 둘 다 0 |
| `GOMAXPROCS=1 go test -race -count=20 -timeout 40m $pkgs` | ok: cmd/controlplane 1399.9 s, internal/controlplane 50.8 s, internal/events 21.8 s |
| `go test -race -count=20 -timeout 40m $pkgs` | ok: 531.4 s, 53.6 s, 21.6 s |
| `make check` | 0 |
| `make test-integration`(pin된 PostgreSQL container, 저장소 전체) | 0. 이 task의 package: cmd/controlplane, internal/controlplane 241.7 s, internal/events 7.9 s 모두 ok |
| `git diff --check origin/main..HEAD` | 0 |

**"컴파일만"이던 변형 다섯.** 위 표에서 DB가 없어 컴파일만 확인했던 다섯을 일회용 PostgreSQL container 하나에서 overlay로 하나씩 돌렸다(`go test -race -tags integration -count=1 -overlay=… -run … <package>`). 변형 없이는 모두 통과했고, 변형마다 한 번의 시도에서 지목한 test가 자기 단언으로 실패했다(컴파일 오류나 시간 초과가 아니다).

| 변형 | test | 실패한 줄 |
|---|---|---|
| `internal/controlplane/events.go`: head가 cursor보다 작을 때도 gap으로 본다 | `TestEventsOverHTTP` | `events_integration_test.go:571`: 숨겨진 stream을 읽은 뒤 `resync`(reason gap)가 왔다 |
| `internal/audit/export.go`: 쓰기 전에 성공으로 돌아온다 | `TestAuditExportOutputFailures/closed_pipe` | `audit_output_integration_test.go:69`: `closed pipe: <nil>, want SIGPIPE` |
| `internal/events/events.go`: `WorkerRevoked`를 저장하지 않는다 | `TestConcurrentWorkerEventsDuringAuditExport` | `events_integration_test.go:732`: 쓴 뒤의 event가 5개 |
| `internal/audit/export.go`: 출력 오류 둘을 삼키고 성공으로 돌아온다 | `TestAuditExportOutputFailures/full_disk` | `audit_output_integration_test.go:49`: 종료 상태 0 |
| `internal/audit/export.go`: `REPEATABLE READ`를 `READ COMMITTED`로 | `TestConcurrentWorkerEventsDuringAuditExport` | `events_integration_test.go:724`: 쓰는 동안의 snapshot이 chain 검증에 실패 |

둘째와 넷째 변형은 구현자의 글이 어느 파일인지 적지 않아 `internal/audit/export.go`에 썼다(`cmd/controlplane/audit.go` 쪽의 꼴은 해 보지 않았다). 새 통합 test 둘(`TestConcurrentWorkerEventsDuringAuditExport`, `TestAuditExportOutputFailures`)은 변형 없이 `-race -count=5`에서 5/5 통과했다. `TestEventsOverHTTP`는 그 반복에 넣지 않았다(변형 없이 한 번, 그리고 `make test-integration`에서 한 번 통과).

**"범위 밖에서 재현한 문제"에 대하여.** sandbox 밖의 이 장비에서는 재현되지 않았다: `/usr/bin/git`(Apple Git 2.50.1)으로 빈 bare 저장소에 없는 객체를 물었을 때 표준 오류는 0 byte였다(**2026-12-24에 고침**: 처음에 여기 적은 "종료 상태 1"은 `cat-file -e`로 본 값이고 구현자의 명령이 아니었다. 구현자의 명령 `cat-file --batch-check`로는 종료 상태 0, 표준 출력 `… missing`, 표준 오류 0 byte다. 두 reviewer가 본 값과 같다), 그 두 configrepo test는 기본 PATH(git 2.56.1)에서 통과했다. 구현자가 본 경고(`DARWIN_USER_TEMP_DIR`)는 sandbox가 사용자 임시 directory를 주지 않아서 난 것으로 보이고, sandbox 밖의 Apple Git 2.54.0에서는 확인하지 못했다. git이 표준 오류에 무엇이든 쓰면 `store.unreadable`로 보는 것은 ADR-024 결정 7이 정한 동작이다("썼는지 여부만 본다"). backlog에 올리지 않았다.

**ADR-024의 문장.** 구현자가 제안한 문장을 ADR-024 "리뷰 뒤에 정한 것 (2026-12-21)" 2번 끝에 날짜와 함께 더했다(이 PR의 둘째 commit). 승인된 ADR의 글에 더하는 것이므로 이 PR의 merge는 소유자의 명시 승인을 받는다(BL-109의 `approval_required: merge`).

**남은 것.** "조정자에게 남은 확인"의 1과 2는 위 표로 했다. 3(실제 Compose 설치의 role에서의 audit 명령, goose 절차)은 하지 않았다: 소유자의 접속과 승인이 필요한 일이고 운영 DB에는 아무것도 하지 않았다. 독립 리뷰, CI, 승인, merge, main 확인은 이 글을 쓰는 때에 아직이다.

### 독립 리뷰 1차 뒤의 수정에 대한 조정 agent의 실행 결과 (2026-12-24)

구현자가 1차 리뷰 뒤에 고친 것(위 "독립 리뷰 1차 뒤의 수정")을 내용을 바꾸지 않고 commit `a181334`로 옮긴 뒤 그 commit에서 돌렸다. 장비는 위와 같다(macOS arm64, go1.27.5, loopback과 Docker). 독립 리뷰가 아니다. 검사가 도는 동안 Claude Code의 세션이 한 번 끝났다: `GOMAXPROCS=1` 반복의 gateway부터는 다시 띄운 세션이 이어서 돌렸다(앞의 세 package의 결과는 끝나기 전에 난 것이다). `$pkgs`는 `./cmd/controlplane/... ./internal/controlplane/... ./internal/events/... ./internal/gateway/...`다.

| 한 것 | 결과 |
|---|---|
| `gofmt -l cmd/controlplane internal/controlplane` | 출력 없음 |
| `go vet $pkgs`, `go vet -tags integration $pkgs` | 둘 다 0 |
| 새 test만 `go test -race -count=50 -timeout 60m -run 'TestListenerFailureLevel\|TestWriteLimit\|TestBrowserShutdown\|TestRequestFailureLevel\|TestNoKeepalive\|TestGatewayShutdown' ./cmd/controlplane/ ./internal/controlplane/` | 기본과 `GOMAXPROCS=1` 모두 0 |
| `go test -race -count=20 -timeout 120m $pkgs` | ok: cmd/controlplane 477.8 s, internal/controlplane 53.2 s, internal/events 22.7 s, internal/gateway 778.6 s |
| `GOMAXPROCS=1 go test -race -count=20 -timeout 120m $pkgs` | ok: cmd/controlplane 1492.5 s, internal/controlplane 50.7 s, internal/events 21.8 s, internal/gateway 1101.5 s |
| `make check` | 0 |
| `make test-integration`(pin된 PostgreSQL container, 저장소 전체) | **종료 상태 2.** package 24개가 ok이고 하나가 실패했다: `internal/worker/configsync`(이 변경이 건드리지 않는 package다. `git diff --name-only origin/main..HEAD -- internal/worker`는 비어 있다). 이 task의 package는 모두 ok: cmd/controlplane 12.5 s, internal/controlplane 266.1 s, internal/events 7.7 s, internal/gateway 31.3 s |
| `git diff --check origin/main..HEAD` | 0 |

**`internal/worker/configsync`의 실패.** `go test`의 기본 10분 한도에 걸렸고(`panic: test timed out after 10m0s`, 600.5 s) 그 전에 test 둘이 실패했다: `TestAnApplicationThatFailsIsTriedAtTheInterval`(`run_test.go:1837`: "the looks saw 2 shared revisions while the application failed"), `TestAPublicationOnAMovedHeadIsTriedAgainSoon`의 한 경우(`run_test.go:3956`: "the look of the last attempt did not happen within 20s"). 그때 이 장비의 load average는 80이었다(다른 task의 통합 test 둘, race 반복, 독립 reviewer의 실행이 함께 돌았다). 같은 시간대에 다른 두 branch에서 돈 `make test-integration`은 같은 package(main의 code 그대로)를 292.2 s와 342.9 s에 통과했다. 이것으로 조정 agent가 말할 수 있는 것은 여기까지다: 이 변경의 code가 닿지 않는 package가, 부하가 큰 장비에서, 시간에 기대는 test와 package의 시간 한도로 실패했다. 제품의 결함이 아니라고 보인 것은 아니다: 그 package의 시간 의존은 task P1-003J(PR #50)가 다루고 있고, 같은 부류의 실패가 오늘 다른 PR 둘의 Linux CI에서도 났다(registry에 올린다). 이 PR의 판정에는 부하가 내려간 뒤 다시 돌린 결과와 최신 commit의 CI를 쓴다: 다시 돌린 결과는 이 절에 덧붙인다.

**다시 돌린 결과(2026-12-25).** `bdb3129`(code는 `a181334`와 같다: 그 사이의 commit은 문서만 바꿨다)에서 `make test-integration`을 다시 돌렸다: 종료 상태 0, package 25개 ok. `internal/worker/configsync`는 283.0 s에 통과했고, 이 task의 package는 cmd/controlplane 9.8 s, internal/controlplane 262.6 s, internal/events 7.3 s, internal/gateway 32.0 s였다. 2차 뒤의 수정 `543ef47`에서도 0이었다(아래 "독립 리뷰 2차 뒤의 수정에 대한 조정 agent의 실행 결과"). 첫 실행의 실패는 위에 적은 그대로 남긴다: 부하가 큰 장비에서 난 것이고 두 번의 재실행에서는 나지 않았다는 것까지가 본 것이다.

**위 표의 "새 test만" 줄에 대하여(2026-12-25, A-N4).** 그 줄의 `-run` pattern 가운데 `TestGatewayShutdown`에 맞는 test는 없었다: 그 줄이 돌린 것은 나머지 이름에 맞는 test다. gateway의 종료는 `TestListenerFailureLevel`의 종료 경우와, 2차 뒤에 생긴 `TestListenerShutdownTiming`이 본다.

**Compose 설치에서의 `audit verify`·`audit export`(A-L3, B-L4, ADR-024 한계 10).** 일회용 Compose 설치 하나(`scripts/compose.py up`이 만든 role과 접속 설정 그대로, 설치의 `operator` service로, migration 소유자 role)에서 서버가 도는 동안 돌렸다. `controlplane audit verify --tenant <tenant>`는 종료 상태 0에 한 줄(`count` 5와 `head`), `audit export`는 종료 상태 0에 여섯 줄(행 다섯과 checkpoint)이었다: checkpoint의 `count`가 행의 수와 같고 `head`가 마지막 행의 `digest`와 같으며 export 앞뒤의 `verify`가 같은 줄을 냈다. 없는 tenant는 둘 다 종료 상태 1(`audit unavailable: …`), 대문자 UUID는 1(`give a canonical --tenant UUID`)이었다. 설치는 끝나고 지웠고 image를 받지 않았다. 감사 행 다섯 개의 설치 하나에서 본 것이다: 큰 chain, 오래 돈 설치, 운영 배포의 role 구성을 본 것이 아니다. 이 실행은 조정 agent가 맡긴 새 문맥의 agent가 `a181334`의 별도 checkout에서 했다(검토가 아니라 실행이다).

**"범위 밖에서 재현한 문제"의 문장을 고쳤다.** 위 "조정 agent의 실행 결과"에서 git에 대해 적은 문장에 날짜를 달아 바로잡았다(A·B 두 reviewer가 본 값과 구현자의 명령에 맞춘다).

**조정 agent가 고친 문서(구현자가 "조정 agent"로 넘긴 것).** `docs/adr/ADR-024.md`: 결정 2 끝의 P1-004K 문단을 구현자의 교체안(위 "ADR-024 결정 2 끝의 P1-004K 문단 교체안")으로 바꿨다(서버가 끊은 요청은 ERROR, 요청한 쪽이 끊은 요청은 INFO). 한계 10·16·25에 날짜를 단 문장을 더했다(B-L6의 ADR-024 부분: 지금 확인한 것과 여전히 없는 것). `docs/runbooks/RECOVERY.md`: `cancelled` 행에 INFO와 ERROR가 뜻하는 것과 볼 곳을 적었다(A-L5). B-L6의 ADR-019 부분(3–6차 항목의 주석)은 이 PR에서 하지 않았다: registry에 올린다.

**아직 이 PR에 없는 것(merge 전에 넣는다).** task 기록과 BL-109의 상태, 구현자의 "남은 부분과 이관" 표가 registry로 넘긴 것의 등록. `context/BACKLOG.yaml`을 크게 고치는 PR #53이 main에 들어간 뒤에 넣는다. 승인 요청에는 ADR-024의 글, `internal/controlplane/auth.go`의 log 수준 변경, 쓰기 한도와 종료 때 client가 보는 것을 적는다(A-L6).

### 독립 리뷰 2차 뒤의 수정에 대한 조정 agent의 실행 결과 (2026-12-25)

구현자가 2차 리뷰 뒤에 고친 것(위 "독립 리뷰 2차 뒤의 수정")을 내용을 바꾸지 않고 commit `543ef47`로 옮긴 뒤 그 commit에서 돌렸다. 장비는 위와 같다(macOS arm64, go1.27.5, loopback과 Docker). 독립 리뷰가 아니다. 같은 장비에서 다른 task의 통합 test와 독립 reviewer의 실행이 함께 돌고 있었다(끝날 때의 load average 41). `$pkgs`는 `./cmd/controlplane/... ./internal/controlplane/... ./internal/events/... ./internal/gateway/...`다.

| 한 것 | 결과 |
|---|---|
| `gofmt -l cmd/controlplane internal/controlplane` | 출력 없음 |
| `go vet $pkgs`, `go vet -tags integration $pkgs` | 둘 다 0 |
| `go test -race -count=5 -timeout 120m $pkgs` | ok: cmd/controlplane 148.3 s, internal/controlplane 16.3 s, internal/events 7.6 s, internal/gateway 179.5 s |
| `GOMAXPROCS=1 go test -race -count=5 -timeout 120m $pkgs` | ok: cmd/controlplane 504.7 s, internal/controlplane 14.8 s, internal/events 6.6 s, internal/gateway 281.4 s |
| `go test -race -count=50 -timeout 60m -run 'TestListenerFailureLevel\|TestWriteLimit\|TestBrowserShutdown\|TestRequestFailureLevel\|TestNoKeepalive\|TestListeners' ./cmd/controlplane/ ./internal/controlplane/` | ok: cmd/controlplane 22.3 s, internal/controlplane 2.4 s |
| `make check` | 0 |
| `make test-integration`(pin된 PostgreSQL container, 저장소 전체) | 0, package 25개 ok |
| `git diff --check origin/main..HEAD` | 0 |

조정 agent가 처음 띄운 실행에서는 `go vet`과 race 반복의 package 인자가 한 덩어리의 문자열로 넘어가 "matched no packages"로 끝났다(종료 상태 1, 돌린 test 없음): code의 실패가 아니고 명령의 잘못이다. 위 표의 vet과 race 줄은 인자를 고쳐 다시 돌린 결과다. 구현자의 변형(A-N1, w5, w9, w7, x1과 그 밖의 것)은 조정 agent가 다시 돌리지 않았다(구현자의 결과다). `-count=50` 줄의 pattern은 구현자의 것과 다르다: `TestWriteLimit`으로 시작하는 test 셋과 `TestListenerFailureLevel`은 들어 있고, `TestListenerShutdownTiming`은 이 줄이 아니라 위의 `-count=5` 두 줄에서 돌았다.

**조정 agent가 고친 문서.** `docs/adr/ADR-024.md` 결정 2 끝의 P1-004K 문단에 날짜를 단 문장을 더했다: 요청한 쪽이 끊은 stream에는 남은 쓰기 기한을 다시 걸지 않는다는 것과 서버의 종료가 취소한 요청은 그대로 넘긴다는 것(A-N1. 구현자가 넘긴 문안에 까닭과 종료의 경우를 덧붙였다. `internal/controlplane/write_limit.go`의 `finish`가 하는 대로다). 이 파일: 위 "남은 부분과 이관" 표에서 이미 끝낸 두 줄(한계 10-라, A-L5)을 고쳤고, 통합 test를 다시 돌린 결과와 `TestGatewayShutdown` pattern에 대한 문장을 더했다(A-N4, B-N2).

**reviewer B의 O1을 어떻게 했는가(조정 agent의 결정, 2026-12-25).** O1은 이 변경 밖의 결함이다: 인증서를 준 browser listener(HTTP/2)에서 조용한 event stream이 마지막 쓰기 10초 뒤에 reset된다. main에도 같고, reviewer는 그것만 놓고 보면 medium이라고 적었다. 구현자는 BL-048의 구성원으로 등록하자고 넘겼으나 조정 agent는 등록만 하지 않고 고치기로 했다: 재현된 제품 결함이고, ADR-038 결정 2의 조건 7(풀리지 않은 high·medium 결함이 없다)과 결정 4("실제 제품 결함을 임의로 Backlog로 변경하여 통과시키지 않는다")에 따라 P1 gate를 막는 것으로 읽었다(둘로 읽히면 더 막는 쪽이다). 새 task P1-004M으로, 이 branch 위에 쌓아 고친다(같은 파일을 고친다). 구현은 Codex CLI, 리뷰는 새 문맥의 reviewer 둘이다. ADR-019의 글이 바뀌므로 그 PR의 merge는 소유자의 명시 승인을 받는다. 이 PR(P1-004K)은 event stream의 쓰기 기한을 건드리지 않았고 O1을 닫지 않는다.

**아직 이 PR에 없는 것(merge 전에 넣는다, 위의 같은 이름의 문단에 더한다).** task 기록과 BL-109의 상태, "남은 부분과 이관" 표가 registry로 넘긴 것의 등록(끝낸 두 줄은 빼고), 2차의 것 가운데 고치지 않고 남긴 것(구현자의 표: HTTP/1.1에서 wrapper를 거치는지 직접 보는 test가 없다는 것, 확인과 기한 걸기 사이에 들어오는 reset), BL-048의 `sse-over-https-http2-unverified`를 P1-004M에 잇는 것과 task P1-004M의 기록. `context/BACKLOG.yaml`을 크게 고치는 PR #53이 main에 들어간 뒤에 넣는다. 승인 요청에 적을 것은 위와 같다(ADR-024의 글, `internal/controlplane/auth.go`의 log 수준, 새 파일 `write_limit.go`의 쓰기 한도 인계, 종료 때의 순서와 client가 보는 것, runbook의 `cancelled` 행).

## 바뀐 범위 재리뷰와 기록의 commit (2026-12-25)

이 절은 구현자(Codex CLI)의 글도 조정 agent의 글도 아니다. 조정 agent가 기록의 commit을 맡긴 새 문맥의 작성 agent(Claude)가 두 reviewer의 보고서 여섯과 이 문서를 읽고 적었다. 독립 리뷰가 아니다. 앞 절들이 적은 결과와 판정은 고치지 않았다: 이 commit이 이 문서에서 고친 곳은 머리말에 날짜를 달아 더한 문장 하나, "남은 부분과 이관" 표의 이관 열, 그리고 이 절이다.

### 바뀐 범위 재리뷰

2차를 본 같은 두 reviewer가 `294843a`에서 `bdb3129..294843a`를 보았다(ADR-035 결정 5). 판정은 reviewer가 낸 그대로다.

| reviewer | 판정 | 앞 회차의 지적에 대해 적은 것 | 새 지적 |
|---|---|---|---|
| A (`P1-004K_claude_a_3.md`) | **PASS** | 2차의 N1–N4 닫힘. 1차의 L5·L7 닫힘. L3·L4·L8은 등록을 기다린다고, L6은 승인 요청에 적을 것의 목록이 빠짐없다고 적었다 | low 둘: R1, R2 |
| B (`P1-004K_claude_b_3.md`) | **PASS** | 2차의 N1·N2 닫힘. 1차의 L1·L2·L5 닫힘. L3은 registry로 넘긴 그대로이고 아직 등록되지 않았다고, L4는 등록이 merge의 선행 조건으로 열려 있다고, L6은 그대로(ADR-019의 몫은 registry로)라고 적었다. O1은 이 PR이 닫지 않았고 나쁘게 하지도 않았다는 것을 `294843a`에서 다시 재어 적었다 | low 하나: R3-L1 |

| reviewer·ID | 심각도 | reviewer가 적은 것 | 어디로 갔는가 |
|---|---|---|---|
| A-R1 | low · backlog나 test 하나, 기록 | P/write_limit.go의 `finish`의 만료 표시 확인(`!w.expired.Load()`, 93행)을 붙드는 test가 없다. 그 확인을 뺀 변형이 WriteLimit의 세 test와 Listener·BrowserShutdown의 세 test를 5/5로 지나간다(위 "2차 뒤의 검증"의 변형 표의 마지막 줄이 미검출로 적는 것과 같다). 조건은 wrapper의 timer가 요청에 표시하고 reset을 청한 바로 뒤, net/http가 stream의 context를 취소하기 전에 handler가 돌아오는 순간이고, 확인이 없으면 그 좁은 경합에서 `RST_STREAM`이 한 번 더 나간다. 확인은 있고 맞다. 그리고 위 "아직 이 PR에 없는 것"의 목록에 이것이 빠져 있다 | registry: BL-109의 줄 `P1-004K 바뀐 범위 재리뷰 / reviewer A R1`(low). module `internal/controlplane/write_limit.go`, `finish`를 다시 고칠 때. 목록에는 아래에서 더했다 |
| A-R2 | low · diff 밖의 기록의 글, 기록의 commit이나 승인 요청과 함께 고친다 | PR #56의 본문이 이 문서보다 낡았다. (가) "하지 않은 것"의 문장이 Compose 설치의 audit 명령과 소유자의 접속·승인을 든다(1차의 L3부터 열려 있었다). (나) O1의 문단이 registry에 올린다고 적는다: 뒤의 결정은 P1-004M이다. (다) 조정 agent의 실행을 "새 test 50회 ok"로 적은 것이 그 pattern이 실제로 돌린 것보다 넓다 | 저장소의 파일이 아니어서 이 commit이 고칠 수 없다. 조정 agent가 PR 본문의 세 곳을 날짜를 달아 고쳤다: 이 절을 쓰면서 `gh pr view 56`으로 읽은 본문에 세 곳이 모두 고쳐져 있다. reviewer A의 확인 전이다 |
| B-R3-L1 | low · 기록, 기록의 commit과 함께. 막지 않는다 | P/write_limit_test.go의 `TestWriteLimitHandoff`의 event stream 경우(`/v1/events`)가 요청을 HTTP/2로 표시하고 쓰기 기한이 10·25·40초에 걸리는 45초의 stream을 단언한다: 실제 HTTP/2 stream은 10초에 끝난다. 2차에 O1 가운데 이 변경 안의 면으로 low로 매긴 것인데, 위 2차의 표가 그 심각도와 함께 싣지 않았고 목록이 그 단언을 P1-004M과 함께 고쳐야 한다고 적지 않았다. 제품에는 영향이 없다. reviewer는 P1-004M의 task 기록에 한 줄로 적으라고 했다 | registry: BL-109의 줄 `P1-004K 바뀐 범위 재리뷰 / reviewer B R3-L1`(low). 리뷰가 남긴 low는 그 PR의 변경에 넣는다(ADR-036 적용 세부 5)고 읽었고, P1-004M의 기록은 이 branch에 없다. P1-004M의 task 기록에 한 줄로 적는 것은 그 task의 PR의 일이다: 조정 agent에게 넘겼다 |

두 reviewer가 지적이 아니라고 적은 것(기록만 한다): ADR-024에 날짜를 달아 더한 문장이 문단의 가운데에 놓였다는 것, 조정 agent의 `-count=50` pattern 가운데 `TestListeners`에 맞는 test가 없다는 것(위 "독립 리뷰 2차 뒤의 수정에 대한 조정 agent의 실행 결과"가 이미 적는다), reviewer A가 source에서 읽은 좁은 틈 가운데 둘째(종료가 취소한 뒤 handler가 돌아오기 전에 들어오는 reset. 첫째는 아래 목록에 있다). reviewer A는 리뷰하는 동안 main이 `e0dfb15`로 움직였고 base를 다시 맞춰야 한다고 적었다.

### "아직 이 PR에 없는 것"의 목록에 더하는 것

위의 같은 이름의 두 문단에 2026-12-25에 더한다.

- reviewer A의 R1: `finish`의 만료 표시 확인을 붙드는 test가 없다(module `internal/controlplane/write_limit.go`, `finish`를 다시 고칠 때). 변형 표가 미검출로 적었는데 목록에 빠져 있었다.
- reviewer B의 R3-L1: `TestWriteLimitHandoff`의 event stream 경우의 단언을 P1-004M이 쓰기 기한을 고칠 때 함께 고친다.
- 목록의 "BL-048의 `sse-over-https-http2-unverified`를 P1-004M에 잇는 것과 task P1-004M의 기록"은 이 PR이 아니라 P1-004M의 PR이 쓴다(조정 agent가 기록의 commit을 맡기며 정했다). 이 PR은 O1에 대해 이 task의 것만 적었다: reviewer B가 2차에 이 변경 밖에서 찾았다는 것, reviewer가 적은 심각도(그것만 놓고 보면 medium, 이 변경에 대한 지적은 아니다), P1-004M이 맡는다는 것. 적은 곳은 task P1-004K의 note, BL-109의 note, 인계 문서다. registry에 O1의 줄은 이 commit에 없다.

### 이 commit이 넣은 것

| 목록의 것 | 넣은 곳 |
|---|---|
| task 기록 | `context/ACTIVE_TASKS.yaml`의 P1-004K: IN_REVIEW, 수용 기준의 구절마다의 결과(`acceptance_result`), `delivery`의 여덟 값(review와 ci는 이 commit을 본 것이 아직 없어 PENDING, approval은 PENDING, merged와 main_verified는 NO) |
| BL-109의 상태 | READY 그대로다: task가 DONE이 되는 변경에서만 고친다(registry 규칙 3, ADR-036 적용 세부 2). 서른 줄마다의 결과는 그 항목의 note에 적었다 |
| "남은 부분과 이관" 표 | BL-109의 줄 열둘(위 표의 이관 열). 표가 끝냈다고 적은 둘(한계 10-라, A-L5)은 등록하지 않았다. 실제 keychain과 Windows의 줄은 BL-045와 BL-035에 이미 있었다 |
| 종료 test가 재지 않은 것(serve 자신의 준비 부분, pool.Close까지의 시간) | BL-109의 줄 `P1-004K 뒤에 남은 것 / shutdown-cut-has-no-go-test (serve의 준비와 pool.Close까지의 시간)`. 위 "BL-109의 항목별 결과"와 "1차 뒤의 검증"이 재지 않았다고 적은 것이다. 두 reviewer가 1차의 지적을 닫으면서 덮이지 않았다고 적었고, 심각도를 매긴 열린 지적은 아니다 |
| 1차의 low 가운데 registry로 넘긴 것 | A-L4, A-L8, B-L3, B-L6의 ADR-019의 몫: BL-109의 줄 넷(low) |
| 2차 뒤에 구현자가 남긴 둘 | BL-109의 줄 `P1-004K 독립 리뷰 2차 뒤에 구현자가 남긴 것 / HTTP/1.1이 쓰기 한도의 wrapper를 거치지 않는 것을 직접 보는 test가 없다`(두 reviewer가 심각도를 매기지 않았다)와 `… / 확인과 기한 걸기 사이에 들어오는 reset`(reviewer B가 바뀐 범위 재리뷰에서 low로 적었다) |
| 바뀐 범위 재리뷰의 low | A-R1, B-R3-L1: 위 표 |
| `internal/worker/configsync`의 실패(위 "독립 리뷰 1차 뒤의 수정에 대한 조정 agent의 실행 결과"가 registry에 올린다고 적은 것) | BL-086의 줄 `PR #56(P1-004K)의 통합 test 실행에서 본 것 / internal/worker/configsync의 시간에 기대는 test`. 다른 PR 둘의 Linux CI에서 난 실패는 이 commit이 본 것이 아니어서 적지 않았다 |
| 감사 보고서(`context/audits/2026-12-23_BACKLOG_AUDIT.md`) | "task P1-004K의 기록" 절을 더했고, 묶인 줄의 수(1361 → 1383), 승인 표의 BL-109의 행(고친 `approval_reason`과 같은 글), task 표의 P1-004K의 행(IN_REVIEW)을 맞췄다. registry의 `incremental_checks`에 기록 하나를 더했다 |
| 승인 | BL-109의 `approval_reason`의 끝 문장("code와 test만 고치는 부분은 해당 없다")이 맞지 않아 실제 diff에 맞춰 고쳤다(A-L6). 승인은 필요하고 요청 전이며 받은 것이 없다: task의 `delivery.approval`에 구하는 것 다섯을 적었다 |

**BL-109는 이 task가 끝나도 끝나지 않는다.** 그 항목이 실은 후보의 수용 기준 가운데 "버릴 수 있는 DB에서 runbook의 goose 절차를 글자 그대로 친 기록이 있다"가 채워지지 않았고(결정 30 / L-32) 남은 줄이 있다. task가 DONE이 되는 변경에서 남은 줄을 새 항목으로 나누거나 그 항목을 PARTIALLY_IMPLEMENTED로 둔다(ADR-036 적용 세부 2, 한계 5). 지금 새 항목으로 나누지 않은 까닭은 BL-109의 note에 있다.

**main.** PR #53이 들어온 main `e0dfb15`를 이 branch에 합쳤다(merge commit `e2e4f21`, 충돌 없음). 이 PR이 바꾸는 파일 가운데 main이 그 사이에 바꾼 것은 없었다.

**기록의 commit에서 돌린 검사(작성 agent, 2026-12-25).** code를 건드리지 않아 Go test는 다시 돌리지 않았다.

| 한 것 | 결과 |
|---|---|
| `python3 scripts/validate_bundle.py` | 0 |
| `mise exec -- make docs-check` | 0 |
| `python3 context/evidence/OPS-009/registry_rules_check.py` | 0, `total flagged: 0`(고치기 전의 main의 registry도 0이었다. 묶인 줄의 수만 1361에서 1383으로 바뀌었다) |
| `python3 context/evidence/OPS-009/conservation_check.py` | 0, `flagged: 0`(출력이 고치기 전과 같다) |
| `git diff --check origin/main..HEAD` | 0 |
| `context/BACKLOG.yaml`과 `context/ACTIVE_TASKS.yaml`의 JSON 읽기, 겹친 key | 둘 다 읽히고 겹친 key가 없다 |
| registry를 `origin/main`의 것과 칸마다 견줌 | 다른 항목은 둘이다: BL-109(`approval_reason`, `updated_at`, `related_pr`(없음 → 56), `protected_reading`, `authorization_reading`, `note`, 줄 21개 추가)와 BL-086(`updated_at`, `note`, 줄 하나 추가). 항목 밖에서는 `incremental_checks`에 이 기록 하나가 더해졌다. 항목의 수, 상태, 승인 구분은 그대로다 |
| 더한 줄의 개인 정보(집 경로, 계정·장비 이름, 메일 주소, IP 주소, 접속 문자열) 찾기 | 없다 |

**남은 것.** 이 commit을 두 reviewer가 보는 것(등록한 줄이 낸 지적을 그대로 싣는지는 낸 reviewer가 본다), 이 head의 CI, 소유자에게 승인을 요청하고 답을 받는 것, merge, main의 확인. P1-004M의 task 기록과 BL-048의 줄과의 연결은 그 task의 PR이 쓴다.

## 기록의 보완 (2026-12-25)

기록의 commit `694679f` 다음의 commit이다. 같은 기록 작성 agent(새 문맥의 Claude)가 적었다. 독립 리뷰가 아니다. 다른 PR(#55)의 기록 commit을 세 reviewer가 읽고 낸 지적 가운데 모든 기록 commit에 해당하는 것을, 이 PR의 기록이 리뷰를 받기 전에 조정 agent의 지시로 적용했다. 앞 절들이 적은 결과와 판정, 위 "바뀐 범위 재리뷰와 기록의 commit" 절은 고치지 않았다: 그 절이 적은 것 가운데 그 뒤에 달라진 것은 여기에 날짜와 함께 적는다. main을 다시 합치지 않았고 id를 옮기지 않았다(PR #55가 main에 들어간 뒤의 일이다).

### 지적의 장부

[`review_findings.json`](review_findings.json)(ADR-036 적용 세부 5. 꼴은 `context/evidence/OPS-014/review_findings.json`과 같다). 두 reviewer의 회차마다의 보고서 여섯(reviewer A의 1·2·3차, reviewer B의 1·2·3차)을 직접 다시 읽고 만들었다. 회차 셋, 지적 26, 번호 없는 관찰 12다. 지적마다 낸 reviewer, 번호, reviewer가 낸 심각도, 그 reviewer가 닫았는지와 어느 회차에서인지, 어디서 고쳤다고 적었는지, registry의 어느 항목의 어느 줄이 싣는지를 적는다. 처분이 없는 지적은 없다. 세 가지를 섞지 않는다.

| 처분 | 수 | 지적 |
|---|---|---|
| 낸 reviewer가 닫았다(`closed_by_reviewer`) | 15 | A: M1, L1, L2, L5, L7(2차에), N1–N4(3차에). B: M1, L1, L2, L5(2차에), N1, N2(3차에) |
| 고쳤다고 적었고 그 reviewer의 확인을 기다린다(`fixed`) | 4 | A-L3(글은 2차에 닫혔고 등록은 `694679f`가 했다), A-L6(`approval_reason`과 승인을 구하는 것의 목록. 승인 요청은 아직 내지 않았다), B-L4(까닭의 정정은 2차에 일부 닫혔고 등록은 `694679f`가 했다), A-R2(PR 본문: 저장소의 파일이 아니다) |
| 고치지 않고 BL-109의 줄로 등록했고 그 reviewer의 확인을 기다린다(`registered`) | 6 | A-L4, A-L8, B-L3, B-L6의 ADR-019의 몫(ADR-024의 몫은 2차에 닫혔다), A-R1, B-R3-L1 |
| 아직 등록하지 않았다(`not_registered_yet`) | 1 | B-O1 |

- 등록과 고쳤다는 주장은 지적을 닫지 않는다. 뒤의 세 줄의 열하나는 낸 reviewer가 `694679f`와 이 commit을 보고 닫을 때까지 열려 있다.
- **B-O1은 이 PR의 registry에 아직 없다.** reviewer B는 2차와 3차에 merge 전에 등록할 것으로 적었다(그것만 놓고 보면 medium이고 이 변경에 대한 지적은 아니라고 적었다). 조정 agent는 backlog로만 넘기지 않고 쌓은 task P1-004M에서 고치기로 정했고, 이 PR의 등록은 PR #55가 main에 들어간 뒤 main을 합칠 때 한다고 2026-12-25에 전했다. 그때까지 빚이다. 그 PR(P1-004M)은 merge되지 않았다.
- B-R3-L1에서 reviewer가 청한 것은 P1-004M의 task 기록의 한 줄이다. 그 기록은 이 branch에 없고 그 한 줄은 아직 없다. BL-109의 줄은 그것을 대신하지 않는다.
- A-R2: 2026-12-25에 `gh pr view 56`으로 다시 읽은 본문에 세 곳이 모두 날짜와 함께 고쳐져 있다. reviewer A의 확인 전이다.
- 두 reviewer가 지적이 아니라고 적은 것 가운데 하나를 여기에 적는다(reviewer B의 3차의 메모, reviewer A의 R2 (다)): 조정 agent의 `-count=50` 줄의 pattern의 마지막 갈래 `TestListeners`는 어느 test에도 맞지 않았다. 그 줄이 `TestListenerShutdownTiming`을 돌리지 않았다는 것은 위 "독립 리뷰 2차 뒤의 수정에 대한 조정 agent의 실행 결과"가 이미 적는다.

### commit 범위마다의 리뷰 기록 (ADR-027 적용 세부 1·7)

reviewer에 대한 것은 조정 agent의 읽기다: 자리 A와 자리 B는 둘 다 작성자의 문맥과 결론을 받지 않은 새 문맥의 Claude Code subagent이고 서로 다른 실행이며 model은 `claude-fable-5-2`다(그 transcript의 model 칸). 이 기록은 A를 첫 reviewer의 자리로, B를 둘째 reviewer의 자리로 적는다. commit의 author와 `Co-Authored-By` 줄은 누가 썼는지를 말하지 않는다: 아래의 "쓴 것"이 그것을 대신한다.

| commit 범위 | 쓴 것(구현한 provider) | 첫 reviewer(도구와 model) | 둘째 reviewer | 읽은 commit | 판정 |
|---|---|---|---|---|---|
| `61512ae` | Codex CLI (code, test, 증거의 구현자 절) | Claude Code, 자리 A, `claude-fable-5-2` | Claude Code, 자리 B(다른 실행), `claude-fable-5-2` | `c596ccc` (1차, 변경 전체) | A **FAIL**, B **FAIL** |
| `a181334` | Codex CLI | 같다 | 같다 | `bdb3129` (2차) | A **PASS**, B **PASS** |
| `543ef47` | Codex CLI | 같다 | 같다 | `294843a` (바뀐 범위 재리뷰, `bdb3129..294843a`) | A **PASS**, B **PASS** |
| `c596ccc`, `bdb3129`, `294843a` | Claude Code (조정 agent: ADR-024의 문장, `docs/runbooks/RECOVERY.md`의 행, 이 문서의 조정 agent 절) | **없다.** 다른 공급자여야 한다(Codex CLI): 아직 읽지 않았다 | 위의 두 Claude 자리가 그 head에서 변경 전체를 읽으며 함께 읽었다 | `c596ccc`, `bdb3129`, `294843a` | Codex CLI의 판정은 없다. 두 Claude 자리의 판정은 위 세 줄의 것이다 |
| `e2e4f21`(main `e0dfb15`를 합친 것), `694679f`(기록), 이 commit(보완) | Claude (기록 작성 agent) | **없다.** 다른 공급자여야 한다(Codex CLI): 아직 읽지 않았다 | **없다**: 아직 읽지 않았다 | — | 없다 |

- **Claude가 쓴 commit들은 지금까지 Claude 쪽 reviewer만 읽었거나 아무도 읽지 않았다.** ADR-027 적용 세부 1은 구현한 provider를 commit 범위로 보고, 범위마다 그 범위를 쓰지 않은 provider가 첫 reviewer다. 조정 agent가 전한 계획: 바로 그 commit들을 Codex CLI가 마지막 기록의 head에서 merge 전에 리뷰한다. **아직 하지 않았다.** 판정이 생기면 여기와 장부에 더한다.
- 그래서 이 PR의 독립 리뷰는 통과로 적지 않는다(task의 `delivery.review`는 PENDING이다).

### 두 검사의 출력

이 commit의 tree에서 돌린 출력을 두었다: [`registry_rules_check.txt`](registry_rules_check.txt)(`python3 context/evidence/OPS-009/registry_rules_check.py`의 표준 출력. 항목 270, 걸린 것 0, 쓰인 예외 넷은 main과 같다: 새 예외는 없다), [`conservation_check.txt`](conservation_check.txt)(`python3 context/evidence/OPS-009/conservation_check.py`의 표준 출력. 걸린 것 0). `694679f`에서는 결과만 적고 출력을 두지 않았다. main을 다시 합쳐 id가 움직이면 다시 낸다.

### 옮긴 줄과 고쳐 쓴 수용 기준의 글 (구절마다 출처와 견줌)

견준 것과 결과다.

- **줄을 옮기지 않았다.** `694679f`가 BL-109에 더한 스물한 줄과 BL-086에 더한 한 줄은 모두 새 줄이다: 다른 항목에서 온 줄이 없고, `source_acceptance`에 `moved`나 `home_words`를 더하지 않았다. 있던 줄 서른(BL-109)과 쉰다섯(BL-086)은 글자 그대로다(`origin/main`의 것과 견줌).
- **registry의 수용 기준을 고쳐 쓰지 않았다.** BL-109와 BL-086의 `acceptance_criteria`와 `source_acceptance`는 `origin/main`의 것과 같다. task P1-004K의 `acceptance`도 같다.
- **더한 줄이 출처의 조건을 그대로 싣는지**: reviewer의 지적을 실은 여덟 줄을 그 reviewer의 보고서의 그 지적과 구절마다 견주었다(A-L4, A-L8, B-L3, B-L6, A-R1, B-R3-L1, 그리고 구현자가 남긴 둘에 대해 두 reviewer가 3차에 적은 것). module과 계기, reviewer가 단 한정(이 변경의 결함이 아니다, code는 맞다, 제품에 영향이 없다)이 그대로 있다. 고칠 것을 찾지 못했다. "남은 부분과 이관" 표에서 온 열두 줄은 그 표의 행과 견주었다: 세 줄에서 한정 "실제"가 빠져 있어 되살렸다(결정 27 / L-23의 "실제 TTY", 두 process의 "실제 두 process", 결정 35의 "실제 기록"과 "실제 운영의 기록"). 나머지는 필요한 때와 module이 같다.
- **고친 것 하나: task의 `acceptance_result`.** (3)이 task의 수용 기준의 셋째 문장을 줄여 인용하고 있었다(따옴표와 가운데가 빠졌다): 글자 그대로로 고쳤다. 그리고 채워지지 않은 구절을 하나로만 적고 있었다. BL-109가 실은 글(`source_acceptance`)의 여섯 구절을 글자 그대로 놓고 다시 대어 보니 **둘**이다. (2026-12-25 고침: 이 수는 `client-abort-logged-as-error`의 구절을 채운 것으로 센 것이다. 그 구절은 일부만 채워졌다: 아래 "bdaeef6의 재확인과 그 뒤의 수정".)

| 구절(후보) | 글자 그대로의 요구 가운데 걸리는 말 | 결과(작성자의 읽기) |
|---|---|---|
| `shutdown-cut-has-no-go-test` | "serve가 한도 뒤 정해진 시간 안에 돌아오는 것을 Go test가 보고" | **일부.** test는 `serve`가 부르는 `runListeners`까지 본다. 본문을 읽기 전의 POST와 끊는 호출을 뺀 변형은 본다. `serve` 자신의 준비 부분과 pool.Close를 끝내고 돌아오는 것은 재지 않았다: BL-109의 줄 |
| `client-abort-logged-as-error` | "서버 쪽 기한 초과·종료로 끊긴 것과 구별된다. test가 두 경우의 수준을 본다" | 채웠다고 본다 (2026-12-25 고침, Codex CLI의 M2의 재확인: **일부만 채워졌다.** 수준은 정해져 구현되어 있으나 HTTP/1.1의 읽기 기한의 길에서는 글자 그대로의 구별이 서지 않고 test가 그 경우를 보지 않는다. 아래 "bdaeef6의 재확인과 그 뒤의 수정") |
| `handoff-request-failed-level-on-cancel` | "결정이 ADR에 있다" | test는 있다. 결정의 글은 ADR-024에 더했고 그 글의 승인은 받기 전이다 |
| `p1-004a-open-lows-event-tests` | "항목마다 변형을 넣으면 실패하는 test가 있거나, 시간 여유에 기대지 않는 꼴로 바뀌어 있다" | 여섯 줄마다 test와 검출된 변형이 있다. 까닭만 적고 넘긴 줄은 없다. 3차 low의 test는 catalog를 보지 않는다(B-L3: BL-109의 줄) |
| `p1-004b-open-lows-controlplane` | "process test가 보고", "`goose down`의 횟수와 자리를 본다" | 채웠다고 본다. runbook의 test가 backtick 없는 글을 보지 못하는 것은 A-L4(BL-109의 줄) |
| `p1-004b-unverified` | "종료 상태가 증거에 있고", "goose 절차를 글자 그대로 친 기록이 있다" | 앞의 절반은 이 문서에 글로 있다(출력 원문은 두지 않았다). **뒤의 절반은 채워지지 않았다** |

task의 수용 기준과 BL-109의 `acceptance_criteria`에는 "하지 않는 까닭이 적혀 있다"는 갈래가 있다(main의 글 그대로이고 이 기록이 더한 것이 아니다). 여섯 구절에는 그 갈래가 없다: 까닭을 적은 것으로 구절이 채워지지 않는다. 같은 것을 task의 `acceptance_result`, BL-109의 `note`, 인계, 감사 보고서의 절에 적었다. PR #55의 수정이 BL-109와 이 task의 기록에 더하는 글("부하에서도", 부하에서의 반복)은 이 branch에 아직 없다: main을 합칠 때 맞춘다.

### 시작 전의 다시 읽기 (registry 규칙 13, ADR-036 적용 세부 11)

task가 `61512ae`로 시작한 때에 note에 그 읽기가 없었다(이 task는 그 규칙 전에 편입된 task의 목록에 있다). `694679f`가 실제 diff에 대어 적었고, 이 commit이 그것을 **2026-12-25에 사후에 한 것**으로 밝히고 구절마다의 결과를 더했다: 수용 기준 전체가 지시 23 §6의 "기존 구현의 결함 수정"과 "테스트 및 검증 보완" 안이고, 명시 승인의 쪽에 닿는 한 부분(수준의 결정을 ADR-024에 적고 그대로 구현하는 것)은 등록 때 이미 `merge`로 올라 있었다. `decision`으로 올릴 부분은 없다. 자세한 것은 task의 note.

### 읽기를 글에 맞춤 (적용 세부 12)

- BL-109: 더한 줄 스물하나에 대어 `authorization_reading`을 다시 읽었다. `real_execution`에 한 줄을 더 적었고("다른 git version"의 줄은 그 실행 파일이 있는 장비가 있어야 한다) `pending_decision`에 무엇을 기다린다고 적는 줄 넷을 적었다(결정이 아니다). `approved_value`, `protected_reading`, `start_reading`은 다시 읽어 그대로다. `approval_reason`은 그대로여서 감사 보고서의 승인 표의 행도 그대로다.
- BL-086: 더한 줄에 대어 다시 읽었다. 그대로다(승인된 값을 바꾸지 않고, 지금 없는 환경이나 미정인 결정에 기대지 않는다).

### 수

감사 보고서의 통계의 표의 수를 registry에서 다시 세었다(규칙 검사가 찍는 수와 견줌): 전체 270, VERIFIED_DONE 18, SUPERSEDED 6, DUPLICATE 4, 두 영역 이상에서 온 항목 40, 열린 것 225와 그 상태와 우선순위마다의 수, 편입 44와 task 24, 목표 Phase마다의 수, 100 + 64와 그 안의 31·65·4, 조사하지 못한 범위 11, 묶인 줄 1383. 모두 맞는다. 그 아래 "그 밖의 수"의 줄 하나만 다르다(목표 Phase가 P1인 열린 항목과 "관련 모듈 변경 시": registry는 50과 17). 이 변경 전부터 그랬고 PR #55가 그 줄을 고치므로 고치지 않았다. 이 commit이 움직인 수는 없다(줄을 더하지 않았다).

### id가 움직일 때 함께 고칠 곳

이 task의 기록이 registry의 항목 id나 줄의 id를 드는 곳이다. main을 합쳐 id나 줄의 이름이 움직이면 함께 고친다.

- [`review_findings.json`](review_findings.json): `item`, `member`, `registered_as`, 글 속의 항목 id.
- 이 문서: "남은 부분과 이관" 표의 이관 열, "바뀐 범위 재리뷰와 기록의 commit" 절의 표, 이 절.
- `context/ACTIVE_TASKS.yaml`의 P1-004K: `backlog_ids`, `acceptance_result`, `note`, `delivery`.
- `context/BACKLOG.yaml`: BL-109와 BL-086의 `note`·줄·읽기(BL-035, BL-045, BL-048, BL-088을 이름한다), `incremental_checks`의 2026-12-25의 기록.
- `context/audits/2026-12-23_BACKLOG_AUDIT.md`: "task P1-004K의 기록" 절, 승인 표와 task 표와 전체 표의 BL-109의 행.
- `context/HANDOFF.md`의 "P1-004K 인계", `context/PROJECT_STATUS.md`의 2026-12-25의 항목.
- [`registry_rules_check.txt`](registry_rules_check.txt), [`conservation_check.txt`](conservation_check.txt): 다시 낸다.
- PR #56의 본문(저장소 밖).

### 이 commit에서 돌린 검사

| 한 것 | 결과 |
|---|---|
| `python3 scripts/validate_bundle.py` | 0, PASS |
| `mise exec -- make docs-check` | 0 |
| `python3 context/evidence/OPS-009/registry_rules_check.py` | 0, `total flagged: 0`. 쓰인 예외 넷은 main과 같다(새 예외 없음). 출력: [`registry_rules_check.txt`](registry_rules_check.txt) |
| `python3 context/evidence/OPS-009/conservation_check.py` | 0, `flagged: 0`. 출력이 `origin/main`의 tree에서 낸 것과 같다. 출력: [`conservation_check.txt`](conservation_check.txt) |
| `git diff --check`(commit 전), `git diff --check origin/main..HEAD`(commit 뒤) | 0, 0 |
| `context/BACKLOG.yaml`, `context/ACTIVE_TASKS.yaml`, `review_findings.json`의 JSON 읽기와 겹친 key | 셋 다 읽히고 겹친 key가 없다 |
| registry를 앞의 head(`694679f`)의 것과 칸마다 견줌 | 다른 항목은 BL-109 하나다: `authorization_reading`(`real_execution`, `pending_decision`), `note`, 줄 셋의 글(한정 "실제"). 줄의 수, 줄의 id, 다른 칸, 다른 항목, 항목 밖의 칸은 그대로다 |
| 장부의 자체 확인 | 장부가 드는 항목과 줄의 쌍(서로 다른 것 열여덟)이 모두 registry에 있고 그 항목이 열려 있다. 닫은 회차가 낸 회차보다 뒤다. 같은 지적이 두 번 적히지 않았다. 심각도는 high·medium·low 가운데 하나다 |
| 더한 줄의 개인 정보(집 경로, 계정·장비 이름, 메일 주소, IP 주소, 접속 문자열) 찾기 | 없다 |

code를 건드리지 않아 Go test는 다시 돌리지 않았다.

### 남은 것 (2026-12-25, 이 commit 뒤)

위 "바뀐 범위 재리뷰와 기록의 commit" 절의 "남은 것"에 더한다. `694679f`의 CI는 job 다섯 성공이다(run 51636438652: 2026-12-25에 `gh`로 읽었다). 남은 것: 이 commit의 CI, Codex CLI가 Claude가 쓴 commit들을 읽는 것, 두 Claude 자리가 기록의 범위를 다시 보고 자기 지적을 닫는 것, PR #55가 main에 들어간 뒤 main을 합치고 O1을 등록하고 그 PR이 BL-109에 더하는 글과 맞추는 것, 소유자의 명시 승인의 요청과 답, merge, main의 확인.

## main b02e29b를 합친 뒤의 기록 (2026-12-25)

같은 기록 작성 agent(새 문맥의 Claude)가 적었다. 독립 리뷰가 아니다. 앞 절들의 결과와 판정은 고치지 않았다: 달라진 것은 여기에 적는다. 이 절은 두 commit이다: `main`을 합친 `b6df7e8`과 그 뒤의 기록 commit.

### 합친 것과 충돌

PR #55(task P1-001E)가 `main`에 들어왔다(`b02e29b`). `git merge origin/main`으로 합쳤다(rebase와 force는 쓰지 않았다). 충돌은 `context/`의 다섯 파일이고 양쪽의 글을 모두 두었다. 같은 항목이나 문장을 양쪽이 쓴 곳은 `main`의 글을 바탕으로 하고 이 branch가 더한 것을 그 뒤에 놓았다. `main`이 merge한 기록의 글은 고치지 않았다.

| 파일 | 충돌한 곳 | 푼 방법 |
|---|---|---|
| `context/BACKLOG.yaml` | `incremental_checks`의 2026-12-25의 기록 | 둘 다 둔다: P1-001E의 것, 그 뒤에 P1-004K의 것 |
| | BL-086의 `note`, 줄 | `main`의 글 뒤에 이 branch가 덧붙인 글. `main`의 줄 뒤에 이 branch의 줄 |
| | BL-109의 `protected_reading`·`authorization_reading`·`approval_basis`·`note` (이웃한 줄이어서 한 덩어리로 충돌했다) | `approval_basis`는 `main`의 것(이 branch는 고치지 않았다), 두 읽기는 이 branch의 것(`main`은 고치지 않았다), `note`는 `main`의 글 뒤에 이 branch가 덧붙인 글 |
| | BL-109의 줄 | `main`이 BL-056에서 옮겨 온 다섯, 그 뒤에 이 branch의 스물하나 |
| `context/ACTIVE_TASKS.yaml` | P1-004K의 기록 | `acceptance`는 `main`의 것(문장 넷이 더해졌다), `note`는 `main`의 글 뒤에 이 branch가 덧붙인 글, 나머지 field(상태, `acceptance_result`, `delivery` 등)는 이 branch의 것. `main`이 옮겨 적은 문장을 다시 적지 않았다 |
| `context/HANDOFF.md` | OPS-009 인계의 두 줄 | 수를 적은 줄은 `main`의 것. task들의 상태를 적은 줄은 `main`의 문장(P1-001E) 뒤에 이 branch의 문장(P1-004K) |
| `context/PROJECT_STATUS.md` | 끝에 더한 항목 | `main`의 셋, 그 뒤에 이 branch의 하나 |
| `context/audits/2026-12-23_BACKLOG_AUDIT.md` | 묶인 줄의 수의 문장 | `main`의 문장에 이 기록의 몫을 더했다(1368 + 22 = 1390: 합친 registry에서 세었다) |
| | "이름으로 확인한 것" 앞에 넣은 절 | "task P1-001E의 기록", 그 뒤에 "task P1-004K의 기록" |

합친 뒤 칸마다 견준 것: registry의 항목은 `main`과 BL-109·BL-086만 다르고 그 둘의 다른 칸은 위 표대로다. task는 `main`과 P1-004K만 다르다. P1-001E의 기록과 BL-056은 `main`의 것 그대로다(그 task의 merge 기록은 이 PR의 일이 아니다).

### PR #55가 더한 글과 맞춘 것 (ADR-036 적용 세부 12)

PR #55는 BL-109의 `acceptance_criteria`에 문장 넷을, 줄에 다섯을(BL-056에서 옮겼다), task P1-004K의 `acceptance`에 같은 넷을 더했다. 위 "옮긴 줄과 고쳐 쓴 수용 기준의 글"의 여섯 구절의 표는 `source_acceptance`를 읽은 것이고 그 글은 바뀌지 않았다: 채워지지 않은 구절은 둘 그대로다. (2026-12-25 고침: 일부만 채워진 구절 하나를 세지 않은 수다. 아래 "bdaeef6의 재확인과 그 뒤의 수정".) 합친 `acceptance_criteria`의 일곱 문장은 이렇다(작성자의 읽기다).

| 문장 | PR #56 |
|---|---|
| 1. 서버가 멈출 때 한도 뒤에 요청을 끊는 것에 Go test가 있다 | 채웠다고 본다(앞 절) |
| 2. 탭을 닫아 끊긴 요청의 log 수준이 정해져 ADR-024에 있고 그대로 구현된다 | 채웠다고 본다(앞 절) |
| 3. 묶음의 항목마다 test가 생겼거나 하지 않는 까닭이 적혀 있다 | 있던 서른 줄에 대해서는 채웠다고 본다(앞 절) |
| 4. `serve`의 종료 순서(gateway 종료, stream 정리, API 종료, DB 종료)에 test가 있다 | **채우지 않았다.** `TestListenerShutdownTiming`은 `runListeners` 안에서 gateway의 요청이 0초에, browser의 요청이 10초에 끝나는 것만 본다 |
| 5. `ca rotate`가 철자 표(`TestEveryCommandTakesTheCADirectoryAsSpelled`)에 들어간다 | **채우지 않았다.** `cmd/controlplane/spelling_test.go`의 표에 그 줄이 없다 |
| 6. `TestServeWaitsForTheCertificateCommands`가 사건으로 동기화하고 300ms의 창을 없애며, lock을 지우는 변형이 부하에서도 검출된다: 부하 아래 반복 실행의 출력이 증거로 남는다 | **채우지 않았다.** 같은 파일 153행에 300ms의 창이 그대로 있고 그 출력이 없다 |
| 7. 나머지 줄 둘(명령 연결의 변형 검사, `renewal_integration_test.go`의 주석)은 test가 생겼거나 고쳐졌거나 하지 않는 까닭이 적혀 있다 | **채우지 않았다.** test도 수정도 없고, 하지 않는 까닭도 적혀 있지 않다 |

PR #56의 구현과 독립 리뷰 세 회차는 4–7이 오기 전에 끝났다. 옮겨 온 줄 다섯은 BL-109에 열린 채로 있다. **그래서 task P1-004K의 지금의 `acceptance`는 PR #56만으로 채워지지 않는다**: 그 넷을 이 task의 다음 변경에서 하는지, 다른 task로 넘기는지는 이 기록이 정하지 않았다(조정 agent에게 넘긴다). BL-109의 `authorization_reading`은 더해진 문장과 줄에 대어 다시 읽었고 답은 그대로다(읽은 것을 덧붙였다). `protected_reading`과 `start_reading`은 그대로다.

### O1의 등록과 P1-004M의 기록

- reviewer B의 O1을 BL-048의 묶음 줄 `sse-over-https-http2-unverified` 아래의 줄 하나로 등록했다: `sse-over-https-http2-unverified / P1-004K 독립 리뷰 2차 reviewer B O1`. 줄에 적은 것: reviewer가 본 것과 잰 값, 이 PR 전의 `main`에서도 같다는 것, 결과, 실제 브라우저로 돌린 것이 아니라는 것, reviewer의 등급(이 PR에 대한 지적이 아니고 막지 않는다. 결함만 떼어 보면 medium), 3차의 말, module과 걸리는 때, 고치는 task. 줄의 `severity`는 medium이다. 묶음 줄의 `severity` none과 항목의 `original_severity` none은 고치지 않았다(여덟 후보의 묶음이다).
- BL-048은 task P1-001G를 가리키는 그대로다(`related_task`, 그 task의 `backlog_ids`). 그래서 P1-004M의 기록에 `backlog_ids`를 두지 않았다: 규칙 검사 R06은 항목이 가리키는 task와 task가 가리키는 항목이 서로 맞는지를 보고, 항목 하나는 task 하나를 가리킨다. 연결은 그 줄의 글과 P1-004M의 `note`에 있다. **항목의 단위로 P1-004M과 이어진 자리는 없다**: 그것이 있어야 하면 새 항목이 필요하고 그 id는 조정 agent가 준다(남은 것).
- `context/ACTIVE_TASKS.yaml`에 P1-004M의 기록을 만들었다(P1-004L 뒤). 상태 IN_REVIEW, PR #59(base `agent/P1-004K-1`, head `3c7a872`, CI의 job 다섯 성공: 2026-12-25에 `gh`로 읽었다). `acceptance`는 reviewer B가 적은 관찰과 R3-L1에서 옮겨 적었다. `delivery`의 여덟 값은 지금 확인되는 것만 적었다: 리뷰의 회차와 판정은 그 branch의 증거가 적는 것을 그렇다고 밝혀 옮겼고 이 기록의 작성자가 그 보고서를 읽은 것은 아니다. 그 task의 기록 commit(PR #59)이 채운다.
- BL-048의 수용 기준의 재생 e2e("36초 넘게 열려 있음")는 PR #59의 수정이 들어가지 않은 code에서 HTTP/2로 돌리면 끊김이 결과로 남는다. 그 항목은 READY다. 그 구절을 옮기거나 그 항목의 상태를 고치지는 않았다(남은 것).

### 수 (합친 registry에서 다시 세었다)

항목 271, 열린 것 226(READY 27, PARTIALLY_IMPLEMENTED 3, SCHEDULED 74, BLOCKED 22, NEEDS_APPROVAL 100), 묶인 줄 1391(`main`의 1368 + 이 기록의 23: BL-109에 21, BL-086에 1, BL-048에 1). 이 기록은 항목을 만들거나 상태·우선순위·목표·승인 구분을 바꾸지 않았다: 수를 적은 문장 가운데 고친 것은 감사 보고서의 묶인 줄의 수 하나다. task는 63개다(P1-004M). 규칙 검사 R15가 보는 문장들은 그 검사가 맞다고 낸다.

### 장부

[`review_findings.json`](review_findings.json)을 다시 냈다. 바뀐 것: reviewer B의 O1이 `not_registered_yet`에서 `registered`로(BL-048의 그 줄. 닫은 것이 아니다), R3-L1의 글(P1-004M의 기록에 그 문장이 생겼다), 번호 없는 관찰 셋의 뒷일. 지적 26: 낸 reviewer가 닫은 것 15, 고쳤다고 적은 것 4, 등록한 것 7. 이 걸음에서 닫힌 지적은 없다: 닫는 것은 낸 reviewer다. Codex CLI의 리뷰(`4044a35`, FAIL)의 지적은 다음 commit이 이 장부에 더한다.

### commit 범위마다의 리뷰 기록에 덧붙임

| commit 범위 | 쓴 것 | 첫 reviewer | 둘째 reviewer | 판정 |
|---|---|---|---|---|
| `c596ccc`, `bdb3129`, `294843a`, `694679f`, `4044a35` | Claude Code (조정 agent의 셋, 기록 작성 agent의 둘) | Codex CLI가 `4044a35`에서 읽었다 | 기록의 둘(`694679f`, `4044a35`)은 Claude 자리가 아직 읽지 않았다 | Codex CLI **FAIL**(medium 2, low 2): 다음 commit이 적는다 |
| `b6df7e8`(main `b02e29b`를 합친 것), 그 뒤의 기록 commit | Claude (기록 작성 agent) | **없다**: 아직 읽지 않았다 | **없다** | 없다 |

위 "기록의 보완" 절의 "아직 하지 않았다"는 그 리뷰 전의 글이다.

### id가 움직일 때 함께 고칠 곳에 더하는 것

- `context/BACKLOG.yaml`의 BL-048: 줄 하나, `note`, `authorization_reading`. `incremental_checks`의 `main` b02e29b의 기록.
- `context/ACTIVE_TASKS.yaml`의 P1-004M: `acceptance`와 `note`가 BL-048을 이름한다.
- 이 절, 감사 보고서의 "task P1-004K의 기록"의 "main b02e29b를 합친 뒤", 인계와 상태의 2026-12-25의 덧붙임.

### 이 commit에서 돌린 검사

| 검사 | 결과 |
|---|---|
| `python3 scripts/validate_bundle.py` | 0, PASS |
| `mise exec -- make docs-check` | 0 |
| `python3 context/evidence/OPS-009/registry_rules_check.py` | 0, 걸린 것 0. 항목 271, task 63, 묶인 줄 1391, 예외 넷(그대로). 출력: [`registry_rules_check.txt`](registry_rules_check.txt) |
| `python3 context/evidence/OPS-009/conservation_check.py` | 0, 걸린 것 0. 출력: [`conservation_check.txt`](conservation_check.txt) |
| `git diff --check` | 0 |
| 세 JSON 파일(registry, task, 장부)의 읽기와 겹친 key | 읽힌다, 겹친 key 없음 |
| registry와 task의 칸별 비교(`main` b02e29b, 그리고 `4044a35`에 대어) | 위에 적은 것만 다르다 |
| 더한 줄의 개인 정보 검사(home 경로, 계정·host 이름, e-mail, IP, 접속 문자열) | 0 |

제품 code, test, ADR, `context/` 밖의 파일은 건드리지 않았다. Go test는 다시 돌리지 않았다.

### 남은 것 (이 commit 뒤)

- Codex CLI의 리뷰(`4044a35`, FAIL)의 지적 넷: 다음 commit들.
- PR #55가 더한 수용 기준의 문장 넷과 줄 다섯을 어디서 하는가(조정 agent).
- P1-004M과 항목의 단위로 이어진 자리, BL-048의 재생 e2e의 구절이 그 수정을 기다리는 것(조정 agent. 새 항목의 id는 조정 agent가 준다).
- `docs/TRACEABILITY.csv`의 P1-004M의 줄: `context/` 밖이어서 이 걸음에서 적지 않았다(그 task의 기록 commit).
- 두 Claude 자리가 기록의 범위를 다시 보고 자기 지적을 닫는 것, 승인의 요청과 답, merge, main의 확인.

## Codex CLI의 M2 — ADR-024 결정 2와 runbook의 `cancelled` 행 (2026-12-25)

Codex CLI가 Claude가 쓴 범위를 `4044a35`에서 리뷰해 낸 M2(medium)다: ADR-024 결정 2, runbook의 `cancelled` 행, task의 기록이 code보다 세게 적었다. INFO는 요청한 쪽이 끊었다는 추정이지 확인이 아니다. 고친 문장은 **조정 agent가 쓴 것이고 기록 agent가 그대로 넣었다**(한 글자도 고치지 않았다).

- `docs/adr/ADR-024.md` 결정 2의 줄(23행) 끝에 날짜를 단 문장들을 덧붙였다. 그 줄의 앞머리는 `4044a35`의 그 줄과 글자까지 같고, `4044a35`의 그 줄의 앞머리는 승인된 `e0dfb15`의 그 줄과 같다(앞머리 비교). 파일의 다른 줄은 그대로다.
- `docs/runbooks/RECOVERY.md`의 `cancelled` 행의 셋째 칸을 바꿨다. 앞의 두 칸은 그대로다(`internal/telemetry`의 test가 첫 칸을 분류의 목록과 견준다: 아래).
- 기록의 문장 가운데 INFO를 요청한 쪽이 끊은 것으로 단정한 곳을 "추정"으로 고치고 ADR-024 결정 2를 가리키게 했다: task P1-004K의 `acceptance_result`의 (2), `delivery.approval`의 (2), BL-109의 `approval_reason`(끝에 덧붙였다)과 감사 보고서의 승인 표의 그 행, 인계의 "바뀌는 동작", 상태의 2026-12-25의 항목. 구현자와 조정 agent가 쓴 앞 절들은 고치지 않았다(위 "독립 리뷰 1차 뒤의 수정"은 이미 "탭을 닫았다는 사실 자체를 알 수는 없어 이 셋을 요청한 쪽이 끊은 신호로 쓴다"고 적는다).
- **승인을 구하는 것에 더한다**: 소유자에게 승인을 구하는 ADR-024의 글에 이 문장들이 든다(결정 2 끝의 2026-12-25의 덧붙임). runbook의 `cancelled` 행은 이미 그 목록에 있고 지금의 글로 구한다. task의 `delivery.approval`에 적었다. 받은 승인은 없다.
- 이 문장들을 다른 공급자의 리뷰 뒤에 고친 것은 처음이다.

돌린 것: `mise exec -- go test ./internal/telemetry/... ./cmd/controlplane/... -run 'Runbook|Class|Recovery' -count=1`(runbook의 표와 분류의 목록을 견주는 test가 든다), `python3 scripts/validate_bundle.py`, `mise exec -- make docs-check`, 두 registry 검사, `git diff --check`. 결과는 아래 "Codex CLI의 리뷰와 그 뒤의 수정" 절의 표에 함께 적는다. 이 지적은 Codex CLI가 고친 글을 보고 닫는다: 여기 적은 것은 고쳤다는 주장이다.

## Codex CLI의 리뷰와 그 뒤의 수정 (2026-12-25)

기록 작성 agent(새 문맥의 Claude: 독립 reviewer가 아니다)가 썼다. M2의 문장은 조정 agent의 것이다(위 절).

### 리뷰

| | |
|---|---|
| reviewer | Codex CLI v0.179.0, model gpt-6.3-astra, reasoning effort high(조정 agent가 알린 값이다: 작성 agent가 확인한 것이 아니다) |
| 읽은 head | `4044a35` |
| 범위 | Claude가 쓴 commit 다섯: c596ccc, bdb3129, 294843a(조정 agent), 694679f, 4044a35(기록 작성 agent). ADR-027 적용 세부 1의 다른 공급자의 리뷰다. Codex가 쓴 구현의 독립 리뷰는 다시 열지 않았다고 적었다 |
| 판정 | **FAIL** (medium 2, low 2) |
| reviewer가 확인했다고 적은 것 | 승인된 ADR-024의 문장은 바뀌거나 지워지지 않았다. 소유자의 명시 승인이 필요하다(다섯 가지). 장부의 수와 registry의 수가 맞는다. 두 검사의 출력이 둔 것과 byte까지 같다 |
| reviewer가 하지 않았다고 적은 것 | PostgreSQL 통합 test, Compose, goose, 변형 실행, race 반복, 실제 CI. 저장소에 없는 reviewer 보고서 여섯의 진위 |

보고서의 원문은 저장소에 없다(조정 agent의 작업 directory에 있다). 작성 agent가 전문을 읽고 장부에 옮겼다.

### 지적과 처분

모두 "고쳤다고 적고 그 reviewer의 확인을 기다린다"이다. 닫힌 것은 없다: Codex CLI가 고친 것을 보고 닫는다.

| 지적 | 심각도 | reviewer의 처분 | 한 것 | commit |
|---|---|---|---|---|
| M1: READY인 BL-109가 시작할 수 없는 일을 싣는다 | medium | merge 전에 필수 | 기다리는 줄 여섯과 구절 하나를 새 항목 하나로 옮겼다. 두 줄은 옮기지 않고 근거를 적었다. 읽기를 같은 변경에서 맞췄다(아래) | 이 절의 commit |
| M2: 취소에 관한 문서가 구현보다 센 귀속을 약속한다 | medium | merge 전에 필수 | 조정 agent의 문장을 ADR-024 결정 2의 끝과 runbook의 `cancelled` 행에 넣고 기록의 문장을 "추정"으로 고쳤다(위 절) | 13250f0 |
| L1: 인계가 keepalive의 보장을 지나치게 적는다 | low | backlog | `context/HANDOFF.md`의 그 문장을 이 문서의 "수용 기준과 결정"이 적는 좁은 보장으로 고쳤다. 조정 agent가 이 변경에서 고치게 했다: 줄로 등록하지 않았다 | 이 절의 commit |
| L2: BL-109의 `related_pr`이 일찍 채워졌다 | low | 기록의 정정 | null로 되돌렸다. PR #56은 task의 `delivery.pr`과 이 문서에 있다 | 이 절의 commit |

### M1: 옮긴 줄과 간 곳

BL-109는 READY다. registry 규칙 3은 READY인 항목의 구절과 줄이 모두 오늘 시작할 수 있어야 하고, 기다리는 구절과 줄은 기다리는 항목으로 옮기며, 채워지지 않은 선행 조건이 있는 항목은 `dependencies`를 적은 SCHEDULED나 BLOCKED라고 정한다(ADR-036 적용 세부 4, 12(c)). 694679f가 BL-109에 더한 줄 스물하나 가운데 여섯이 오늘 시작할 수 없었다.

있는 항목을 먼저 찾았다. 열린 항목 가운데 그 줄들의 module을 다루면서 그 기다림에 맞는 상태와 선행 조건을 가진 것이 없었다. 살핀 것: 열린 항목의 글에서 goose CLI, TTY, Apple Git, docs/adr/ADR-019.md, write_limit_test, task P1-004M, PR #56, 운영의 기록을 든 것을 찾았고 나온 것은 BL-048, BL-086, BL-156 셋이다. 셋 다 READY여서 기다리는 줄을 둘 수 없다(같은 규칙 3). sandbox 때문에 돌리지 못한 round의 BL-066(SCHEDULED)은 reviewer의 실행 환경의 일이고 이 줄들의 module이 아니다. ADR의 한계를 묻는 항목들은 `decision`이고 소유자의 답을 기다리는 물음이다: 이 줄들의 일이 아니다. 그래서 새 항목 하나를 만들었다: `BL-275`(BLOCKED, `merge`, Low, 목표 P2, task 없음. 2026-12-25 고침: main 61699d7을 합치며 옮긴 지금의 번호다. 이 절을 쓴 때의 번호는 아래 "번호를 옮긴 기록"의 표에 있다).

| 옮긴 줄 (이름은 그대로) | 심각도 | 기다리는 것 (간 항목의 `dependencies`) | 근거 |
|---|---|---|---|
| `P1-004K 뒤에 남은 것 / 결정 30 / L-32` | 묶음의 low(줄에 따로 없음) | goose CLI(v3.30.2)가 개발 장비에 없다: 2026-12-25에 PATH와 mise의 도구 목록에 없고 go.mod에는 library만 있다 | 규칙 3 |
| `P1-004K 뒤에 남은 것 / 결정 27 / L-23` | 같다 | 사람이 앉은 terminal(TTY): agent의 실행에는 없다 | 규칙 3 |
| `P1-004K 뒤에 남은 것 / 증거 1–7차 (다른 git version)` | 같다 | 구현자의 sandbox가 쓴 git 실행 파일(Apple Git 2.54.0): 이 기록을 쓴 개발 장비에는 git 2.56.1과 Apple Git 2.50.1이 있다(`git --version`, `/usr/bin/git --version`) | 규칙 3 |
| `P1-004K 뒤에 남은 것 / 결정 35` | 같다 | 운영의 기록과 그것을 읽을 운영자: 운영 중인 설치가 없다 | 규칙 3 |
| `P1-004K 독립 리뷰 1차 / reviewer B L6 (ADR-019의 몫)` | low (reviewer B) | PR #56이 main에 들어간다 | 규칙 3, 심각도는 규칙 9대로 줄에 그대로 |
| `P1-004K 바뀐 범위 재리뷰 / reviewer B R3-L1` | low (reviewer B) | task P1-004M(PR #59) | 규칙 3, 심각도는 규칙 9대로 줄에 그대로 |
| 구절 "버릴 수 있는 DB에서 runbook의 goose 절차를 글자 그대로 친 기록이 있다" (BL-109가 실은 후보 `audit_trace:p1-004b-unverified`의 글) | — | goose CLI | 규칙 10: BL-109의 `source_acceptance`의 `moved`가 간 항목과 그 항목의 수용 기준 (1)의 글을 든다. 보존 검사 0 |

줄의 글은 한 글자도 바꾸지 않았다(script가 줄을 떼어 그대로 붙였다). 잃은 의무, 심각도, 수용 기준의 구절은 없다: 묶인 줄의 수는 1391 그대로이고 보존 검사는 걸린 것 0이다.

**옮기지 않고 근거를 적은 것**:

- `P1-004K 뒤에 남은 것 / 증거 1–7차 (root로 도는 서버)`: 선행 조건이 실제로 있다. 격리된 root 실행 환경은 root로 도는 container이고 Docker가 개발 장비에 있다(2026-12-25에 `docker version --format '{{.Client.Version}} {{.Server.Version}}'`: `29.6.2 29.6.2`). 이 task의 Compose 실행과 CI의 compose job이 그 위에서 돈다. host의 sudo는 쓰지 않는다. BL-109의 `start_reading`에 적었다.
- `P1-004K 뒤에 남은 것 / 한계 10-나`: 있는 migration(00011)을 버릴 수 있는 DB에서 도중에 실패하게 만들어 보는 일이어서 오늘 할 수 있다고 읽었다. 그 줄이 "필요한 승인"이라고 적은 것은 db/migrations의 파일을 고치거나 더하는 길로 하게 될 때의 것이고 그 길은 BL-109의 일이 아니다(그 항목의 `protected_reading`). **작성 agent의 읽기다**: reviewer가 이 줄을 이름으로 들지는 않았다. 달리 읽으면 이 줄도 기다리는 항목으로 간다.
- 그 밖의 열셋은 "필요한 때"가 그 module을 다음에 고치는 때이고 기다리는 도구나 환경, PR이 없다.

**같은 변경에서 맞춘 읽기**(적용 세부 12): BL-109의 `start_reading`(볼 수 있는 것과 없는 것을 갈랐다), `authorization_reading`의 셋(기다리는 줄을 든 문장마다 옮겼다고 덧붙였다), `protected_reading`(goose CLI의 줄과 구절이 나갔다), `approval_reason`(ADR-019의 줄이 나갔다: 승인 표의 행도 같다), `note`. 감사 보고서의 "task가 DONE이 되는 변경이 나눌 때 정한다"에 날짜를 단 정정을 달았다. 새 항목의 `authorization_reading`은 세 물음에 답한다: 승인된 글에 닿는 것은 ADR-019의 줄 하나(그래서 `merge`), 실제 provider나 운영 환경이 있어야 하는 것은 없다, 미정인 결정에 기대는 것은 없다.

### 새 항목의 id를 적은 자리

`BL-275`는 **이 branch에서 매긴 번호**다(merge한 main b02e29b의 마지막 번호 다음). (2026-12-25 고침: main 61699d7을 합치며 옮긴 지금의 번호다. 이 절을 쓴 때의 번호는 아래 "번호를 옮긴 기록"의 표에 있다. "이 branch에서 매긴 번호"와 "마지막 번호 다음"은 그 앞의 번호의 일이다.) 번호는 조정 agent가 merge 순서로 주므로 PR #56의 merge 차례에 다시 매겨질 수 있다. 그때 고칠 곳은 아래가 전부다(2026-12-25에 `grep -rn`으로 저장소 전체에서 세었다: 아래 "돌린 검사"의 마지막 행).

| 파일 | 자리 | 수 |
|---|---|---|
| `context/BACKLOG.yaml` | 새 항목의 `id` 하나, BL-109의 `source_acceptance`의 `moved`의 `to` 하나 | 2 |
| `context/audits/2026-12-23_BACKLOG_AUDIT.md` | "개발은 시작할 수 있고 merge에 명시 승인이 필요한 것" 표의 마지막 행, "전체 표"의 마지막 행 | 2 |
| `context/evidence/P1-004K/review_findings.json` | 옮긴 줄의 `item` 넷(reviewer A의 L3과 reviewer B의 L4의 `registered_as`의 둘째 묶음, reviewer B의 L6, reviewer B의 R3-L1). 장부를 만드는 script의 상수 하나에서 나온다 | 4 |
| 이 문서 | 이 절의 둘(위 "옮긴 줄과 간 곳"의 하나, 이 절의 첫 문장) | 2 |
| `context/evidence/P1-004K/registry_rules_check.txt`, `context/evidence/P1-004K/conservation_check.txt` | 검사의 출력이다(저마다 한 줄에 나온다): 고치지 않고 다시 낸다 | (다시 냄) |

적지 않은 곳: `context/ACTIVE_TASKS.yaml`, `context/HANDOFF.md`, `context/PROJECT_STATUS.md`, `incremental_checks`, BL-109의 `note`, 새 항목 자신의 `note`, 감사 보고서의 글, commit message. 그 자리들은 "새 항목 하나"라고 적는다. PR #56의 본문은 저장소 밖이다(조정 agent).

번호를 옮길 때 함께 바뀌는 수는 없다(항목의 수와 순서는 그대로다). 규칙 검사 R01은 id가 순서대로 이어지는지를, R16은 문서가 든 id가 있는지를 본다.

### 수

registry에서 다시 세었다(규칙 검사의 `counts`).

| | main b02e29b를 합친 뒤의 기록(7da6040) | 지금 |
|---|---|---|
| 항목 | 271 | 272 |
| 열린 것 | 226 | 227 |
| READY / PARTIALLY_IMPLEMENTED / SCHEDULED / BLOCKED / NEEDS_APPROVAL | 27 / 3 / 74 / 22 / 100 | 27 / 3 / 74 / 23 / 100 |
| 열린 Critical / High / Medium / Low / Enhancement | 2 / 41 / 89 / 89 / 5 | 2 / 41 / 89 / 90 / 5 |
| 열린 `decision` / `merge` / `no` | 100 / 65 / 61 | 100 / 66 / 61 |
| 목표 P2인 열린 항목 | 104 | 105 |
| 묶인 줄 | 1391 | 1391 (BL-109 56 → 50, 새 항목 6) |
| 개발 task를 가리키는 열린 항목, 그 task | 44, 24 | 44, 24 |
| task | 63 | 63 |

고친 수의 문장: 감사 보고서의 통계 표(전체, 미해결, P2, 승인)와 "열린 `merge` 66개마다"의 문장, 승인 표의 제목, `authorization_reading`이 있는 항목의 수(126 → 127: 검사가 보지 않는 문장이다. 2026-12-25 덧붙임, reviewer B의 4차의 메모: 열린 `no`·`merge` 항목의 수다. 닫힌 BL-151까지 치면 128이다), 인계의 두 줄, 상태의 새 항목. 감사 보고서의 지난 절의 표(그때의 수)는 그대로 두었다.

### 장부

[`review_findings.json`](review_findings.json)에 4차(Codex CLI)를 더했다. 지적 30(26에 넷), 번호 없는 관찰 15(12에 셋).

| 처분 | 앞 | 지금 |
|---|---|---|
| 낸 reviewer가 닫은 것 | 15 | 15 |
| 고쳤다고 적고 그 reviewer의 확인을 기다리는 것 | 4 | 8 (Codex CLI의 넷) |
| 줄로 등록해 그 reviewer의 확인을 기다리는 것 | 7 | 7 |

등록한 일곱 가운데 둘(reviewer B의 L6의 ADR-019의 몫, R3-L1)은 줄이 새 항목으로 갔다: 등록은 그대로이고 닫히지 않았다. `registered_as`는 항목마다의 목록이 되었다(줄 넷이 다른 항목으로 갔다). 장부의 자체 확인: 든 (항목, 줄)이 모두 registry에 있고 그 항목이 열려 있다.

### commit 범위마다의 리뷰 기록에 덧붙임

| 범위 | 쓴 것 | 읽은 reviewer와 판정 |
|---|---|---|
| c596ccc, bdb3129, 294843a (조정 agent의 글) | Claude Code | 두 Claude reviewer: 1–3차(위). **Codex CLI: `4044a35`에서 FAIL**(M2가 이 범위의 것이다) |
| 694679f, 4044a35 (기록) | 기록 작성 agent(Claude) | **Codex CLI: `4044a35`에서 FAIL**(M1, L1, L2). 두 Claude reviewer는 읽지 않았다 |
| b6df7e8 (main b02e29b를 합친 것), 7da6040 | 기록 작성 agent | 읽은 reviewer가 없다 |
| 13250f0 (M2의 수정) | 문장은 조정 agent, 넣은 것은 기록 작성 agent | 읽은 reviewer가 없다 |
| 이 절의 commit (M1, L1, L2, 장부) | 기록 작성 agent | 읽은 reviewer가 없다 |

Codex CLI의 넷은 그 reviewer가 고친 것을 보아야 닫힌다. 열린 medium이 둘 있는 동안 이 PR의 독립 리뷰는 통과가 아니다.

### 돌린 검사

두 commit마다 돌렸다. 아래는 이 절의 commit의 tree에서의 결과다(13250f0의 tree에서도 모두 0이었다: 그때는 항목 271, 묶인 줄 1391).

| 한 것 | 결과 |
|---|---|
| `python3 scripts/validate_bundle.py` | 0, PASS |
| `mise exec -- make docs-check` | 0, test 66개 OK |
| `mise exec -- go test ./internal/telemetry/... ./cmd/controlplane/... ./cmd/worker/... -run 'Runbook|Class|Recovery' -count=1` (13250f0의 tree) | 세 package ok. runbook의 표를 분류의 목록과 견주는 것은 `internal/telemetry`의 `TestTheRunbookNamesEveryClass`와 `TestTheRunbooksTableIsReadWhole`이다 |
| `python3 context/evidence/OPS-009/registry_rules_check.py` | 0, `total flagged: 0`, 항목 272, task 63. 쓰인 예외는 넷 그대로다(새 예외 없음). 출력: [`registry_rules_check.txt`](registry_rules_check.txt) |
| `python3 context/evidence/OPS-009/conservation_check.py` | 0, `flagged: 0`. 출력: [`conservation_check.txt`](conservation_check.txt) |
| `git diff --check`, `git diff --cached --check` | 0, 0 |
| `context/BACKLOG.yaml`, `context/ACTIVE_TASKS.yaml`, `review_findings.json`의 JSON 읽기와 겹친 key | 셋 다 읽히고 겹친 key가 없다 |
| registry와 task 기록의 칸별 비교(7da6040에 대어) | 바뀐 항목은 BL-109 하나와 새 항목 하나, `incremental_checks`에 기록 하나. 바뀐 task는 P1-004K 하나 |
| ADR-024 23행의 앞머리 비교(13250f0) | 지금의 줄이 `4044a35`의 줄로 시작하고, `4044a35`의 줄이 승인된 `e0dfb15`의 줄로 시작한다. 파일의 다른 줄은 같다 |
| 더한 줄의 개인 정보 검사(home 경로, 계정·host 이름, 전자우편, IP, 접속 문자열) | 0 |
| 새 항목의 id가 적힌 곳(`grep -rn`, 저장소 전체. `.git` 제외) | 위 표의 여섯 파일뿐이다: 손으로 고칠 네 파일의 열 곳과 다시 내는 출력 둘(2026-12-25 고침: 앞의 commit은 "다섯 파일"로 적었고 보존 검사의 출력을 빠뜨렸다) |

### 남은 것 (작성 agent가 정하지 못한 것)

- 새 항목의 번호는 이 branch의 것이다(위).
- `한계 10-나`를 BL-109에 둔 것은 작성 agent의 읽기다(위).
- `결정 35`의 줄은 통째로 옮겼다. 그 줄의 반(셋째 log 줄의 test)은 internal/configrepo를 고치는 task가 생기면 오늘이라도 할 수 있다: 줄을 쪼개지 않았다(새 항목의 `note`).
- 새 항목에는 task가 없다. 막는 것이 풀린 줄은 그때 시작할 수 있는 항목으로 옮긴다(그 항목의 활성화 조건).
- BL-048(READY)의 O1의 줄은 task P1-004M이 고치는 중이다(IN_REVIEW). 그 줄은 조정 agent의 지시로 그 자리에 두었고 이 수정에서 옮기지 않았다: 기다리는 것이 아니라 시작된 일이지만, BL-048의 `related_task`는 P1-001G이고 P1-004M이 아니다. M1과 같은 눈으로 보면 물을 수 있는 자리다.
- PR #55가 BL-109와 task P1-004K의 수용 기준에 더한 문장 넷을 어디서 하는지는 그대로 정해지지 않았다(위 절).
- Codex CLI의 넷과 두 Claude reviewer가 아직 읽지 않은 범위의 리뷰.

## bdaeef6의 재확인과 그 뒤의 수정 (2026-12-25)

기록 작성 agent(새 문맥의 Claude: 독립 reviewer가 아니다)가 썼다. 아래에서 "조정 agent의 결정"이라고 적은 것은 조정 agent가 정한 것이고 ADR-024의 두 문장도 조정 agent의 것이다. 이 절의 commit은 둘이다: `02b6e10`(ADR-024의 두 문장)과 그 뒤의 기록 commit.

### 리뷰

세 reviewer가 같은 head `bdaeef6`을 읽었다. 보고서의 원문은 저장소에 없다(조정 agent의 작업 directory에 있다). 작성 agent가 셋의 전문을 읽고 장부에 옮겼다(5차).

| reviewer | 읽은 범위 | 판정 | 낸 것 |
|---|---|---|---|
| Codex CLI v0.179.0, model gpt-6.3-astra, reasoning effort high(조정 agent가 알린 값이다) | 4044a35..bdaeef6(PR #55의 구현은 뺐다): 제 지적 넷의 재확인과 바뀐 범위 | **FAIL** | M1과 M2가 일부 열려 있다(같은 지적이고 medium 그대로다). 새 N1(medium, merge 전에 필수), N2(low). L1과 L2는 닫았다 |
| Claude reviewer A (좁은 확인) | 제 지적과 그것이 가리키는 registry의 줄, PR 본문. 기록의 commit들, ADR-024와 runbook의 새 문장, main의 merge는 리뷰하지 않았다고 적었다 | **PASS** | 3차의 R2, 1차의 L3과 L6을 닫았다(L6: 기록으로서 닫았고 승인 요청은 아직 나가지 않았으며 같은 목록을 실어야 한다). 3차의 R1, 1차의 L4와 L8은 등록을 받아들였다(닫은 것이 아니다) |
| Claude reviewer B (그 reviewer의 4차) | 294843a..4044a35의 context와 docs(694679f, 4044a35), b6df7e8부터 bdaeef6까지(7da6040, 13250f0, e0571b1, bdaeef6). merge commit b6df7e8은 이 task의 것이 잃지 않았는지만 | **PASS** | 1차의 L4를 닫았다. 1차의 L3, L6의 ADR-019의 몫, R3-L1은 등록을 받아들였다(닫은 것이 아니다). O1은 등록이 충실하고 medium 그대로이며 닫지 않는다. 새 low 둘: R4-L1(merge의 차례에 필수), R4-L2 |

Codex CLI가 FAIL이고 열린 medium이 있는 동안 이 PR의 독립 리뷰는 통과가 아니다.

### 지적과 처분

모두 "고쳤다고 적고 그 reviewer의 확인을 기다린다"이다. 이 절이 닫은 것은 없다.

| 지적 | 심각도 | 한 것 (조정 agent의 결정) | commit |
|---|---|---|---|
| Codex CLI M1의 남은 부분: `결정 35`의 셋째 log 줄의 test는 오늘 쓸 수 있는데 BLOCKED인 항목 안에 있다 | medium | 그 줄을 구절로 나눴다. 오늘 할 수 있는 몫은 BL-086의 줄(task P1-003I), 기다리는 몫은 기다리는 항목(아래 "옮긴 것과 간 곳") | 기록 commit |
| Codex CLI M2의 남은 부분: (가) ADR-024 23행이 읽기 기한의 예를 정해진 순서처럼 적는다 (나) 기록이 실은 구절의 구별을 채워졌다고 적는다 | medium | (가) 그 두 문장을 조정 agent의 문장으로 바꿨다 (나) 구절을 "일부만 채워졌다"로 고쳐 적고 남은 몫을 BL-109의 줄로 등록했다(아래 "M2") | (가) 02b6e10 (나) 기록 commit |
| Codex CLI N1: O1의 등록이 고치는 task와 그 선행 조건을 구조로 나타내지 않는다 | medium | O1의 줄을 BL-048에서 제 항목으로 옮겼다. BL-048의 재생 e2e의 구절 하나는 그 수정을 기다리는 자리로 옮겼다(아래) | 기록 commit |
| Codex CLI N2: task P1-004M의 `delivery.ci`가 끝난 run을 두고 PENDING이다 | low | YES와 그 head(3c7a872)의 run 51645427875로 고쳤다. 작성 agent가 2026-12-25에 `gh run view 51645427875 --json conclusion,headSha,jobs`로 다시 읽었다: success, 그 head, job 다섯 성공 | 기록 commit |
| reviewer B R4-L1: PR #55가 더한 수용 기준의 문장 넷을 어디서 하는지가 열려 있다 | low | 조정 agent가 정했다: PR #56에서 하지 않고 후속 task P1-004N과 새 항목 하나로 옮긴다(아래) | 기록 commit |
| reviewer B R4-L2: task P1-004K의 `delivery.pr`과 `delivery.ci`의 근거가 push 하나만큼 늦다 | low | 기록 commit마다 낡지 않는 꼴로 고쳤다: PR을 이름하고, 최신 head의 run과 마지막 확인이 PR에 있다고 적고, 읽은 것은 날짜와 함께 읽은 것으로만 적었다(bdaeef6의 run 51652724235: job 다섯 성공). task P1-004M의 `ci`도 같은 꼴이다 | 기록 commit |

R4-L1의 결정의 까닭(조정 agent): 그 네 문장은 2026-12-25에 다른 task(P1-001E)의 기록으로 이 task에 왔고 그때 이 PR의 code는 독립 리뷰 세 회차를 지난 뒤였다. 다섯 줄 모두 reviewer가 low로 낸 test의 공백이다. 여기서 하면 P1 gate가 기다리는 PR의 test code의 리뷰를 다시 연다(소유자 지시 37 §4–§6(`context/audits/2026-12-25_OWNER_INSTRUCTION_37.md`): 옮겨 적은 말로 "gate를 낮은 우선순위의 개선으로 늦추지 않고, 버리지도 않는다"이다. 원문의 문장은 §5 "낮은 우선순위의 개선이 남아 있다는 이유만으로 P1 완료를 지연시키지 않는다"(231–232행)와 §6 "리뷰 횟수를 줄이기 위해 미해결 결함을 무시하거나 Reviewer의 판정을 임의로 변경하지 않는다"(271–272행)이고, §4는 PR #56과 #59의 제품 결함 해결을 Priority 2에 둔다(174행)).

### M2: ADR-024의 두 문장과 실은 구절

**두 문장**(02b6e10). ADR-024 23행의 2026-12-25 덧붙임(13250f0이 넣은 것이고 승인된 글이 아니다) 가운데 읽기 기한의 경우를 적은 두 문장을 조정 agent가 쓴 문장으로 바꿨다. 새 문장이 적는 것: source에서 보이는 자리라는 것, 뒤에서 도는 읽기가 기한까지 남아 있을 때의 일이라는 것(다음 byte가 먼저 오면 이 길이 아니다), INFO로 남는지는 돌아온 오류가 `cancelled`로 분류되는지에 달렸다는 것, 그 조건도 분류도 실험으로 재현하지 않았다는 것. 23행은 4044a35의 행과 승인된 e0dfb15의 행으로 시작하고 파일의 다른 행은 4044a35와 같다. runbook의 칸은 그대로다(reviewer가 남긴 지적이 없다).

넣기 전에 작성 agent가 reviewer가 든 code를 읽었다(읽은 것이고 실행이 아니다). 새 문장이 그 code보다 단정적인 데는 찾지 못했다.

| 읽은 곳 | 본 것 |
|---|---|
| internal/controlplane/config.go (35, 163–170행) | 올리기 handler가 `h.config.Upload`를 부르기 전에 읽기 기한을 지금부터 `bundleTimeout`(3분) 뒤로 건다 |
| internal/configrepo/service.go (292–308행) | `Upload`는 저장소가 본문을 받기 전에 database로 권한과 head를 본다 |
| Go 1.27.5의 net/http server.go (`startBackgroundRead`, `backgroundRead`, `handleReadErrorLocked`, `registerOnHitEOF`) | 남은 본문이 없는 요청이면 handler가 돌기 전에 뒤의 읽기가 시작된다. handler가 건 기한은 그 읽기에 걸린다. 그 읽기가 오류로 끝나면(끊으려고 중단시킨 것이 아니면) 연결의 context를 일반 취소한다: 원인은 `context.Canceled`다. 먼저 온 byte 하나는 그 읽기를 취소 없이 끝낸다. 본문이 있으면 본문이 EOF에 닿을 때 뒤의 읽기가 시작되며 기한을 지운다 |
| internal/controlplane/auth.go (354–359행) | INFO는 분류가 `cancelled`이고 요청 context의 원인이 `context.Canceled`이며 쓰기 한도가 지난 것이 아닐 때다 |

reviewer B가 제품의 handler 밖에서 한 실험이 있다(그 reviewer의 4차 보고: net/http만으로 선 HTTP/1.1 서버 하나, handler가 읽기 기한을 400ms 뒤로 옮긴다). 본문이 없으면 client가 붙어 있는 채로 400ms에 요청 context가 `context canceled`로 취소되었고, 기한을 건 뒤 본문을 EOF까지 읽은 경우와 본문을 읽지 않고 둔 경우에는 2.5초 동안 취소되지 않았다. **reviewer B의 실험이고 제품을 거친 재현이 아니다**: 돌아온 오류가 제품에서 어떻게 분류되는지는 그 실험이 보이지 않는다. ADR의 새 문장은 그대로다.

**실은 구절**. BL-109가 실은 후보 `ui_events:client-abort-logged-as-error`의 수용 기준은 "client가 끊어서 취소된 요청은 ERROR가 아닌 수준(또는 다른 message)으로 남고, 서버 쪽 기한 초과·종료로 끊긴 것과 구별된다. test가 두 경우의 수준을 본다."이다. **일부만 채워졌다.**

- 채워진 것: 수준이 정해져 ADR-024에 있고 그대로 구현되어 있다. 종료, HTTP/2의 쓰기 한도, gateway 등록의 기한, 기한 초과, 하위 작업만의 취소는 ERROR로 가려낸다.
- 채워지지 않은 것: 위의 읽기 기한의 길에서는 서버 쪽 기한이 요청의 일반 취소로 보일 수 있어 글자 그대로의 구별이 서지 않는다. cmd/controlplane/request_level_test.go 93–103행은 HTTP/1.1의 기한 경우를 건너뛰고 internal/controlplane/unverified_log_test.go 43–53행은 만들어 넣은 원인으로 분류의 식을 본다(reviewer가 든 자리).
- task의 수용 기준 (2)("탭을 닫아 끊긴 요청의 log 수준이 정해져 ADR-024에 있고 그대로 구현된다")는 채웠다고 본 그대로다: 그 문장이 구하는 것은 수준의 결정을 적고 그대로 구현하는 것이고 그것은 되어 있다(reviewer도 그 좁은 요구는 채워질 수 있다고 적었다).

고쳐 적은 곳: task P1-004K의 `acceptance_result`의 (나), BL-109의 `note`, 이 문서의 위 세 곳(날짜를 단 정정), 감사 보고서, 인계, 상태. 남은 몫은 BL-109의 줄 `P1-004K 기록의 리뷰 / Codex CLI M2 (2026-12-25, 재확인)`이다(오늘 시작할 수 있다: HTTP/1.1의 읽기 기한의 경우를 실험이나 test로 보고, 결과에 따라 그 경우를 가른다). BL-109에 남은 채워지지 않은 구절은 이제 둘이다: `serve`의 종료를 끝까지 재는 것, 그리고 이 구절의 남은 몫.

**그 줄의 심각도**. 줄에 `severity`를 적지 않았다. reviewer는 M2(기록의 주장)를 medium으로 냈고 "This remains a documentation and acceptance-record finding"이라고 적었다: 제품의 동작에는 등급을 매기지 않았다. 조정 agent는 low로 적고 그 읽기가 reviewer의 확인을 기다린다고 표시하게 했다. registry의 그 칸(`values.original_severity`)의 값은 high, medium, low, none이고 확인을 기다리는 값이 없으며, 줄의 `severity`는 출처의 기록이 매긴 것만 적는다(registry 규칙 9). 그래서 칸은 비우고 줄의 글에 "작성자의 읽기는 low이고 그 reviewer의 확인을 기다린다"고 적었다. reviewer가 medium이라고 답하면 그 줄은 제 항목으로 간다(같은 규칙: reviewer의 medium을 low와 묶지 않는다). M2 자신은 medium 그대로이고 그 줄의 등록으로 닫히지 않는다.

### 옮긴 것과 간 곳

줄의 글은 한 글자도 바꾸지 않았다(script가 줄을 떼어 그대로 붙였다. 나뉜 `결정 35`의 두 줄만 새로 썼다). bdaeef6의 registry와 견주어 확인했다: O1의 줄 하나와 BL-056에서 온 줄 다섯이 byte까지 같다.

| 옮긴 것 | 있던 곳 | 간 곳 | 규칙과 기록 |
|---|---|---|---|
| 줄 `P1-004K 뒤에 남은 것 / 결정 35` 가운데 셋째 log 줄의 test (internal/configrepo) | 기다리는 항목(BLOCKED) | BL-086(READY, task P1-003I)의 줄 `P1-004K 뒤에 남은 것 / 결정 35 (셋째 log 줄의 test)` | ADR-036 적용 세부 4·12(c), registry 규칙 3. 수용 기준의 "셋째 줄이 test로 고정되고"를 BL-086과 task P1-003I의 수용 기준에 실었다. 줄에 따로 적힌 심각도는 없다(묶음의 low) |
| 같은 줄 가운데 운영의 기록으로 보는 판단 | 기다리는 항목 | 그대로: 줄 `P1-004K 뒤에 남은 것 / 결정 35 (운영의 기록으로 보는 판단)` | 그 항목의 dependencies의 넷째와 수용 기준 (4)를 그 몫으로 좁혔다. 그 항목에는 `source_acceptance`가 없어 `moved`의 기록은 없다: 두 항목의 수용 기준과 note가 적는다 |
| 줄 `P1-004K 독립 리뷰 2차 / reviewer B O1` (medium) | BL-048(READY, task P1-001G) | 새 항목 하나(O1의 항목): BLOCKED(PR #56의 merge), `merge`, High, 목표 P1, task P1-004M과 서로 가리킨다 | ADR-036 적용 세부 2·4·5·12, registry 규칙 2·3·9. 수용 기준은 reviewer의 관찰과 task P1-004M의 `acceptance`에서 옮겼다 |
| 구절 "TLS로 뜬 Control Plane에 대해 재생 e2e(끊김 뒤 Last-Event-ID 재생, 36초 넘게 열려 있음)가 통과한 출력이 있다" (BL-048이 실은 후보 `ui_events:sse-over-https-http2-unverified`의 글) | BL-048 | 기다리는 항목의 수용 기준 (7). dependencies의 여섯째가 task P1-004M의 수정을 든다 | registry 규칙 3·10: BL-048의 `source_acceptance`의 `moved`. 보존 검사 0. 풀리면 BL-048로 돌아간다 |
| 줄 다섯(`p1-001ab-test-gaps / B-gap-3`, `p1-001ab-test-gaps / A-mut`, `p1-001c-open-lows-tests / #47-comment`, `p1001d-time-dependent-tests-false-pass / TestServeWaitsForTheCertificateCommands`, `p1001d-missing-tests / ca rotate 철자`)과 PR #55가 더한 수용 기준의 문장 넷 | BL-109 | 새 항목 하나(다섯 줄의 항목): BLOCKED(PR #56의 merge), `merge`, Medium, 목표 P2, 새 task P1-004N과 서로 가리킨다 | 그 줄들의 후보의 주인은 BL-056이다: BL-056의 `moved`의 `to` 다섯을 그 항목으로 고쳤고 `home_words`는 그대로다(보존 검사 0). 문장 넷은 글자 그대로다 |
| task P1-004K의 `acceptance`의 넷째부터 일곱째 문장 | task P1-004K | task P1-004N의 `acceptance` | task P1-004K의 `acceptance`는 PR #55 전의 세 문장(e0dfb15의 글)으로 돌아갔고 간 곳을 적은 문장 하나가 붙었다. BL-109의 `acceptance_criteria`도 같다 |
| 새 줄 `P1-004K 기록의 리뷰 / Codex CLI M2 (2026-12-25, 재확인)` | — | BL-109 | 옮긴 것이 아니라 새 등록이다(위 "M2") |

그대로 둔 것: 줄 `P1-004K 바뀐 범위 재리뷰 / reviewer B R3-L1`(low)은 기다리는 항목에 있다. task P1-004M의 항목(O1의 항목)은 reviewer의 medium의 항목이어서 low의 줄을 거기에 묶지 않는다(registry 규칙 9). 줄이 그 task가 가리키는 항목에 있어야 한다는 규칙은 찾지 못했다: 기다리는 항목의 dependencies가 그 task를 이름한다. 그 줄의 끝 "그 기록은 그 task의 PR이 쓴다"는 옮긴 그대로다(reviewer B가 받아들였다).

새 task P1-004N: TODO, `depends_on`은 P1-004K, `expected_files`는 cmd/controlplane과 internal/controlplane, `acceptance`는 그 네 문장 글자 그대로, `delivery`의 여덟은 시작하지 않은 task의 값(모두 NO)이다.

### 이 branch에서 매긴 id 셋을 적은 자리

`BL-275`(기다리는 항목: e0571b1이 만들었다), `BL-276`(O1의 항목), `BL-277`(다섯 줄의 항목)는 **이 branch에서 매긴 번호**다(merge한 main b02e29b의 마지막 번호 다음부터). (2026-12-25 고침: main 61699d7을 합치며 옮긴 지금의 번호다. 이 절을 쓴 때의 번호는 아래 "번호를 옮긴 기록"의 표에 있다. "이 branch에서 매긴 번호"와 "마지막 번호 다음부터"는 그 앞의 번호의 일이고, 아래 표의 수도 그때 센 것이다: 지금의 자리와 수는 "번호를 옮긴 기록"에 있다.) 번호는 조정 agent가 merge 순서로 주므로 PR #56의 merge 차례에 다시 매겨질 수 있다. 위 "새 항목의 id를 적은 자리"의 표는 e0571b1 때의 것이고 아래가 지금의 것이다(2026-12-25에 `grep -rn`으로 저장소 전체에서 세었다. `.git` 제외. 수는 나온 횟수다).

| 파일 | 기다리는 항목의 id | O1의 항목의 id | 다섯 줄의 항목의 id |
|---|---|---|---|
| `context/BACKLOG.yaml` | 3: 그 항목의 `id`, BL-109의 `source_acceptance`의 `moved`의 `to`(goose 절차의 구절), BL-048의 `source_acceptance`의 `moved`의 `to`(재생 e2e의 구절) | 1: 그 항목의 `id` | 6: 그 항목의 `id`, BL-056의 `source_acceptance`의 `moved`의 `to` 다섯(한 행에 있다) |
| `context/ACTIVE_TASKS.yaml` | 0 | 1: task P1-004M의 `backlog_ids` | 1: task P1-004N의 `backlog_ids` |
| `context/audits/2026-12-23_BACKLOG_AUDIT.md` | 2: 승인 표("개발은 시작할 수 있고 merge에 명시 승인이 필요한 것")의 행, 전체 표의 행 | 2: 같은 두 표의 행 | 2: 같은 두 표의 마지막 행 |
| `context/evidence/P1-004K/review_findings.json` | 4: 옮긴 줄의 `item`(reviewer A의 L3과 reviewer B의 L4의 `registered_as`의 둘째 묶음, reviewer B의 L6, reviewer B의 R3-L1). 장부를 만드는 script의 상수 하나에서 나온다 | 1: reviewer B의 O1의 `item`. 같은 script의 상수 하나 | 0 |
| 이 문서 | 3: 위 "M1: 옮긴 줄과 간 곳"의 하나, 위 "새 항목의 id를 적은 자리"의 첫 문장, 이 절의 첫 문장 | 1: 이 절의 첫 문장 | 1: 이 절의 첫 문장 |
| `context/evidence/P1-004K/registry_rules_check.txt`, `context/evidence/P1-004K/conservation_check.txt` | 검사의 출력이다: 고치지 않고 다시 낸다 | 같다 | 같다 |

적지 않은 곳: `context/HANDOFF.md`, `context/PROJECT_STATUS.md`, `incremental_checks`, 항목들의 `note`와 `dependencies`의 글, 감사 보고서의 글(표의 행 말고), commit message. 그 자리들은 "기다리는 항목", "새 항목 하나"처럼 적는다. PR #56의 본문은 저장소 밖이다(조정 agent).

번호를 옮길 때 지킬 것: 세 항목은 registry의 끝에 이 순서로 있다(규칙 검사 R01이 id가 순서대로 이어지는지를 본다). task와 항목이 서로 가리키는 값은 함께 옮긴다(R06). 번호만 옮기면 함께 바뀌는 수는 없다.

### 수

registry에서 다시 세었다(규칙 검사의 `counts`).

| | Codex CLI의 리뷰 뒤(bdaeef6) | 지금 |
|---|---|---|
| 항목 | 272 | 274 |
| 열린 것 | 227 | 229 |
| READY / PARTIALLY_IMPLEMENTED / SCHEDULED / BLOCKED / NEEDS_APPROVAL | 27 / 3 / 74 / 23 / 100 | 27 / 3 / 74 / 25 / 100 |
| 열린 Critical / High / Medium / Low / Enhancement | 2 / 41 / 89 / 90 / 5 | 2 / 42 / 90 / 90 / 5 |
| 열린 `decision` / `merge` / `no` | 100 / 66 / 61 | 100 / 68 / 61 |
| 목표 P1인 열린 항목, 목표 P2인 열린 항목 | 50, 105 | 51, 106 |
| 묶인 줄 | 1391 | 1393 (BL-048 33 → 32, BL-086 57 → 58, BL-109 50 → 46, 기다리는 항목 6 → 6, 새 항목 둘 1과 5) |
| 개발 task를 가리키는 열린 항목, 그 task | 44, 24 | 46, 26 |
| task | 63 | 64 |
| `authorization_reading`이 있는 열린 `no`·`merge` 항목 (닫힌 BL-151까지) | 127 (128) | 129 (130) |

묶인 줄이 둘 는 것은 나뉜 줄 하나(`결정 35`가 둘이 되었다)와 새 줄 하나(M2의 남은 몫)다. 고친 수의 문장: 감사 보고서의 "먼저 볼 것"의 High와 목표 P1의 수, 통계 표(전체, 미해결, 자동 개발 편입, P2, 승인), "그 밖의 수", "열린 `merge` 68개마다"의 문장과 그 뒤의 수, 승인 표의 제목. 인계의 세 곳, 상태의 새 항목. 감사 보고서의 지난 절의 표(그때의 수)는 그대로 두었다.

### 장부

[`review_findings.json`](review_findings.json)에 5차를 더했다. 지적 34(30에 넷: Codex CLI의 N1과 N2, reviewer B의 R4-L1과 R4-L2), 번호 없는 관찰 24(15에 아홉). 심각도: medium 6, low 28.

| 처분 | 앞 | 지금 |
|---|---|---|
| 낸 reviewer가 닫은 것 | 15 | 21 (Codex CLI의 L1, L2. reviewer A의 R2, L3, L6. reviewer B의 L4) |
| 고쳤다고 적고 그 reviewer의 확인을 기다리는 것 | 8 | 6 (Codex CLI의 M1, M2, N1, N2. reviewer B의 R4-L1, R4-L2) |
| 줄로 등록해 그 reviewer의 확인을 기다리는 것 | 7 | 7 (reviewer A의 L4, L8, R1. reviewer B의 L3, L6, O1, R3-L1) |

M1과 M2는 새 지적으로 세지 않았다: 같은 지적이고 둘째 수정을 `where`에, 앞의 수정을 `earlier`에, reviewer가 이 회차에 적은 것을 `round_5`에 두었다. 등록한 일곱은 reviewer가 "등록을 받아들였다"고 적은 것까지 `registered` 그대로다: 받아들인 것은 닫은 것이 아니다(일이 되지 않았다). O1은 medium 그대로이고 `item`이 옮겨 간 항목을 가리킨다: reviewer B가 "충실하다"고 한 것은 BL-048에 있던 줄을 보고 한 말이고 옮긴 뒤의 자리는 아직 보지 않았다. 장부의 자체 확인: 든 (항목, 줄)이 모두 registry에 있고 그 항목이 열려 있다.

### commit 범위마다의 리뷰 기록에 덧붙임

| 범위 | 쓴 것 | 읽은 reviewer, head, 판정 |
|---|---|---|
| 694679f, 4044a35 (기록) | 기록 작성 agent(Claude) | Codex CLI: `4044a35`에서 FAIL(위 절). **reviewer B의 4차: `bdaeef6`에서 PASS**(294843a..4044a35의 context와 docs) |
| b6df7e8 (main b02e29b를 합친 것), 7da6040, 13250f0 (M2의 첫 수정: 문장은 조정 agent), e0571b1, bdaeef6 | 기록 작성 agent(Claude) | **Codex CLI의 재확인: `bdaeef6`에서 FAIL**(4044a35..bdaeef6). **reviewer B의 4차: `bdaeef6`에서 PASS**(b6df7e8은 이 task의 것이 잃지 않았는지만) |
| 제 지적, 그것이 가리키는 registry의 줄, PR 본문 | — | **reviewer A의 좁은 확인: `bdaeef6`에서 PASS**. 위 범위의 commit들의 리뷰가 아니라고 그 reviewer가 적었다 |
| 02b6e10 (ADR-024의 두 문장) | 문장은 조정 agent, 넣은 것은 기록 작성 agent | 읽은 reviewer가 없다 |
| 그 뒤의 기록 commit (이 절) | 기록 작성 agent | 읽은 reviewer가 없다 |

### 승인

소유자의 명시 승인이 필요하고 아직 요청하지 않았다. **받은 승인은 없다.** 구하는 것은 다섯 그대로다(task의 `delivery.approval`): (1) 승인된 ADR-024의 글에 더한 것 (2) internal/controlplane/auth.go의 log 수준 (3) 응답의 쓰기 한도를 다루는 새 code (4) 종료 때 진행 중인 요청을 끊는 순서와 그때 요청한 쪽이 보는 것 (5) runbook의 `cancelled` 행. 이 절이 바꾼 것은 (1) 안의 두 문장의 글뿐이다(02b6e10). 새 항목 둘의 승인 구분 `merge`는 그 항목들의 뒤의 PR의 것이고 이 PR이 구하는 승인이 아니다.

### 돌린 검사

이 절의 기록 commit의 tree에서의 결과다.

| 한 것 | 결과 |
|---|---|
| `python3 scripts/validate_bundle.py` | 0, PASS |
| `mise exec -- make docs-check` | 0, test 66개 OK |
| `mise exec -- go test ./internal/telemetry/... ./cmd/controlplane/... ./cmd/worker/... -run 'Runbook|Class|Recovery' -count=1` | 세 package ok |
| `python3 context/evidence/OPS-009/registry_rules_check.py` | 0, `total flagged: 0`, 항목 274, task 64. 쓰인 예외는 넷 그대로다(새 예외 없음). 출력: [`registry_rules_check.txt`](registry_rules_check.txt) |
| `python3 context/evidence/OPS-009/conservation_check.py` | 0, `flagged: 0`. 출력: [`conservation_check.txt`](conservation_check.txt) |
| 같은 규칙 검사를 다섯 줄의 항목을 READY로 적은 registry에 돌렸다(둔 것이 아니다: 해 보고 되돌렸다) | 1, R21이 건다: 그 항목의 task P1-004N이 끝나지 않은 P1-004K(IN_REVIEW)를 기다린다 |
| `git diff --check`, `git diff --cached --check` | 0, 0 |
| `context/BACKLOG.yaml`, `context/ACTIVE_TASKS.yaml`, `review_findings.json`의 JSON 읽기와 겹친 key | 셋 다 읽히고 겹친 key가 없다 |
| registry와 task 기록의 칸별 비교(bdaeef6에 대어) | 바뀐 항목은 BL-048, BL-056, BL-086, BL-109, 기다리는 항목 다섯과 새 항목 둘, `incremental_checks`에 기록 하나. 바뀐 task는 P1-003I, P1-004K, P1-004M 셋과 새 task P1-004N |
| 옮긴 줄의 byte 비교(bdaeef6의 registry에 대어) | O1의 줄 하나와 BL-056에서 온 줄 다섯이 같다 |
| ADR-024 23행의 앞머리 비교 | 지금의 행이 `4044a35`의 행으로 시작하고 승인된 `e0dfb15`의 행으로 시작한다. 파일의 다른 행은 `4044a35`와 같다 |
| `gh run view 51645427875 --json conclusion,headSha,jobs`, `gh run view 51652724235 --json conclusion,headSha,jobs` (읽기만) | 둘 다 success이고 job 다섯 성공. head는 3c7a872(PR #59)와 bdaeef6(PR #56) |
| 더한 줄의 개인 정보 검사(home 경로, 계정·host 이름, 전자우편, IP, 접속 문자열) | 0 |
| 세 id가 적힌 곳(`grep -rn`, 저장소 전체. `.git` 제외) | 위 표의 파일뿐이다 |

### 조정 agent의 결정과 달리 적은 것, 작성 agent의 읽기, 하지 않은 것

**규칙이 막아 달리 적은 것**

- **다섯 줄의 항목은 READY가 아니라 BLOCKED다.** 조정 agent는 READY로 적게 했다. 그 항목이 가리키는 task P1-004N은 끝나지 않은 task P1-004K를 기다리고, READY인 항목은 끝나지 않은 task를 기다릴 수 없다(registry 규칙 3, ADR-036 적용 세부 4, 규칙 검사 R21: 위 표). 검사에 예외를 더하지 않았다. PR #56의 merge를 기록하는 변경이 그 항목을 READY로 가른다(그 항목의 활성화 조건).
- **M2의 남은 몫의 줄에 `severity: low`를 적지 않았다**(위 "M2"). registry가 주는 꼴은 둘이다: 칸을 비우고 읽기를 글에 적는 것(고른 것), 또는 reviewer가 낸 medium을 적는 것(그러면 규칙 9대로 제 항목이 된다).

**작성 agent의 읽기(규칙이 정한 것이 아니다)**

- BL-048의 재생 e2e의 구절을 기다리는 항목에 둔 것. READY인 항목은 `dependencies`를 적지 못해서(R21) 구절을 나누는 꼴만 남는다. 간 곳은 고른 것이다: 그 항목이 이미 task P1-004M을 기다리는 줄을 싣고 있고, 구절에는 reviewer의 심각도가 없어 medium의 항목(O1의 항목)에 넣지 않았다. BL-048의 나머지 구절(Compose와 실제 브라우저로 SSE를 보는 것)은 오늘 볼 수 있다고 읽어 남겼다.
- O1의 항목의 우선순위 High(reviewer의 medium이고 P1의 제품 결함이다). 목표 P1과 BLOCKED는 조정 agent의 결정이다.
- 다섯 줄의 항목의 승인 구분 `merge`: 그 항목의 글만 놓고 읽었다. 인증서 명령의 lock을 기다리는 자리에 test의 hook을 넣게 되면 인증서를 다루는 code에 닿는다(애매하면 넣는다). 우선순위 Medium과 목표 P2는 그 줄들이 BL-109에서 지니던 것이다.
- `한계 10-나`를 BL-109에 둔 것(위 절)은 그대로다: 두 reviewer가 받아들였다고 적었다.

**하지 않은 것**

- `docs/TRACEABILITY.csv`에 task P1-004M과 P1-004N의 행을 더하지 않았다: 그 파일에는 이 task의 행도 그 두 task의 행도 없었고 조정 agent가 청한 것이 아니다.
- task의 `acceptance`를 main에 있는 글에서 바꾸는 것을 막는 규칙은 찾지 못했다(ADR-029, ADR-036, registry 규칙): 바꾼 자리마다 날짜와 간 곳을 적었다.
- PR #56의 본문, 승인 요청, push: 조정 agent의 일이다.
- 제품 code와 test 파일은 건드리지 않았다. `docs/adr/`에서는 조정 agent가 글자까지 준 두 문장만 바꿨다.

## main 61699d7을 합친 뒤의 기록 (2026-12-25, merge의 차례)

기록 작성 agent(새 문맥의 Claude: 독립 reviewer가 아니다)가 썼다. 번호를 주고 무엇을 할지를 정한 것은 조정 agent다. 이 절의 commit은 둘이다: main을 합친 `8321b9c`와 그 뒤의 기록 commit.

### 리뷰 (장부의 6차)

두 reviewer가 같은 head `c8303a0`을 읽었다(범위 bdaeef6..c8303a0: 02b6e10과 c8303a0). 보고서의 원문은 저장소에 없다. 작성 agent가 둘의 전문을 읽고 장부에 옮겼다.

| reviewer | 판정 | 낸 것 |
|---|---|---|
| Codex CLI (그 reviewer의 셋째 보고. 이 회차의 version과 model은 조정 agent가 알리지 않았다) | **PASS** | M1, M2, N1, N2를 닫았다. L1, L2는 닫힌 그대로다. 새 low 하나: N3. M2의 남은 몫의 줄의 심각도를 low로 답했다. O1 자체는 medium으로 열려 있다고 적었다 |
| Claude reviewer B (그 reviewer의 5차) | **PASS** | R4-L1, R4-L2를 닫았다. 새 low 하나: R5-L1. O1은 등록이 충실하고 medium 그대로이며 닫지 않는다. L3, L6의 ADR-019의 몫, R3-L1은 등록을 받아들인 그대로다(닫은 것이 아니다) |
| Claude reviewer A | — | 이 회차에 읽지 않았다 |

두 PASS는 `c8303a0`에 대한 것이다. 그 뒤의 commit 둘은 어느 reviewer도 읽지 않았다.

### 합친 것과 충돌

PR #54(task OPS-015)가 들어온 main(61699d7)을 합쳤다(merge commit 8321b9c. rebase가 아니다). main이 가져온 것 가운데 이 task의 기록에 닿는 것: registry의 새 항목 셋(BL-272, BL-273, BL-274: task OPS-015의 것이고 확정된 번호다), task OPS-015와 P1-001E의 DONE, 새 task P1-001H, BL-056의 바뀐 칸들, 소유자 지시 34와 35의 원문 기록.

충돌한 파일은 넷이다. 모두 main의 글을 먼저 두고 이 branch가 더한 것을 뒤에 두었다. main의 글은 고쳐 쓰지 않았고 같은 말을 두 번 적지 않았다.

| 파일 | 충돌 | 푼 방법 |
|---|---|---|
| `context/BACKLOG.yaml` | 일곱 곳(`incremental_checks`의 둘, BL-056의 note 하나, 두 쪽이 같은 번호로 끝에 더한 새 항목 셋의 자리의 넷) | main의 글에서 다시 지었다(script). main의 항목 274개는 main 그대로다. 이 branch가 바꾸고 main이 바꾸지 않은 BL-048, BL-086, BL-109는 이 branch의 것이다. BL-056은 아래. 이 branch의 새 항목 셋은 main의 마지막 항목 뒤에 새 번호로 있다. `incremental_checks`는 main의 열넷 뒤에 이 branch의 넷이다 |
| `context/HANDOFF.md` | 한 곳(OPS-009 인계의 두 줄: 감사의 이력과 수를 적는 줄, task로 바꾼 것과 수를 적는 줄) | main의 문장에 이 branch가 더한 구절을 이었다. 수는 합친 registry에서 다시 센 값이다 |
| `context/PROJECT_STATUS.md` | 한 곳(끝에 더한 항목들) | main의 셋 뒤에 이 branch의 넷 |
| `context/audits/2026-12-23_BACKLOG_AUDIT.md` | 세 곳(통계의 표, 절들, 전체 표의 끝의 행) | 통계의 표는 main의 행에 이 branch의 구절을 잇고 수를 다시 세었다. 절은 main의 것(task P1-001E의 merge 뒤의 기록 둘, "task OPS-015의 반영") 뒤에 "task P1-004K의 기록". 표의 행은 main의 셋 뒤에 이 branch의 셋(새 번호) |

`context/ACTIVE_TASKS.yaml`은 충돌 없이 합쳐졌다(두 쪽이 바꾼 task가 겹치지 않는다): task 66개가 저마다 main의 것이거나 이 branch의 것과 같다. 두 task의 `backlog_ids`의 번호만 옮겼다.

**BL-056.** main이 바꾼 칸(상태 PARTIALLY_IMPLEMENTED, `related_task` P1-001H, `related_commit`, `verification_evidence`, 활성화 조건, note)은 main 그대로다. 이 branch가 바꾼 것 둘을 더했다: 실은 글의 옮긴 구절의 기록 다섯의 `to`(다섯 줄의 항목의 지금의 번호)와 그 기록 셋의 `replaced`의 날짜를 단 덧붙임, 그리고 note의 덧붙임(main의 note 뒤에). main은 그 항목의 실은 글(`source_acceptance`)을 바꾸지 않았다. task P1-001H의 `acceptance`와 대어 보았다: 그 task는 실은 글 `worker_d:p1001d-time-dependent-tests-false-pass`의 문장 "lock을 지우는 변형이 부하에서도 검출된다"가 BL-056에 남은 줄 넷에 걸린다는 것을 "옮긴 구절의 둘째 기록의 `replaced`"로 든다. 그 기록은 그 문장이 남는 줄 넷에 그대로 걸린다고 적는 그대로이고, `TestServeWaitsForTheCertificateCommands`의 몫이 다섯 줄의 항목으로 갔다는 덧붙임이 뒤에 붙어 있다. 그 몫의 `home_words`는 다섯 줄의 항목의 수용 기준에 글자 그대로 있다(보존 검사 0). 서로 어긋나지 않는다: task P1-001H는 남은 줄 넷을, task P1-004N은 간 줄의 몫을 맡는다.

### 번호를 옮긴 기록

main이 BL-272, BL-273, BL-274를 task OPS-015의 항목 셋에 썼다. 이 task의 기록이 이 branch에서 같은 번호로 적어 두었던 항목 셋은 조정 agent가 merge 순서로 준 번호가 되었다(소유자 지시 37 §3 "기존 Orchestrator가 공유 Backlog ID 할당과 최종 등록을 조정한다": `context/audits/2026-12-25_OWNER_INSTRUCTION_37.md` 139–140행). **바뀐 것은 번호와 그것을 적은 자리뿐이다: 내용, 승인 구분, 심각도, 우선순위, 수용 기준, 근거는 그대로다.**

| 앞의 번호 (`e0571b1`, `bdaeef6`, `c8303a0`과 그때의 reviewer 보고서) | 지금의 번호 | 항목 |
|---|---|---|
| BL-272 | **BL-275** | task P1-004K가 남긴 것 가운데 지금 시작할 수 없는 것 (기다리는 항목. task 없음) |
| BL-273 | **BL-276** | HTTPS(HTTP/2)의 한가한 event stream이 마지막 쓰기 10초 뒤에 끊긴다 (reviewer B의 O1, task P1-004M) |
| BL-274 | **BL-277** | Control Plane 명령과 test의 공백 다섯 (BL-056에서 온 줄, task P1-004N) |

- **읽을 때.** commit `e0571b1`, `bdaeef6`, `c8303a0`과 그 tree의 기록, 그리고 그때의 reviewer 보고서(Codex CLI의 둘째와 셋째 보고, reviewer A의 좁은 확인, reviewer B의 4차와 5차)는 앞의 번호로 적혀 있다. 지금의 BL-272, BL-273, BL-274는 task OPS-015의 항목이다. 이 문서의 위 절들은 항목을 거의 이름으로 적었다("기다리는 항목", "O1의 항목", "다섯 줄의 항목"): 번호를 적었던 세 문장은 지금의 번호로 고치고 날짜를 단 말을 붙였다. 위 두 절의 "id를 적은 자리"의 표는 그때 센 것이다: 지금의 것은 아래다.
- **고친 자리**(지금의 번호가 나오는 횟수. 2026-12-25에 `grep -rno`로 저장소 전체에서 세었다. `.git` 제외).

| 파일 | BL-275 | BL-276 | BL-277 |
|---|---|---|---|
| `context/BACKLOG.yaml` | 5: 그 항목의 `id`와 note(옮긴 것을 적은 문장), BL-109와 BL-048의 `moved`의 `to`, `incremental_checks`의 마지막 줄 | 3: 그 항목의 `id`와 note, `incremental_checks`의 마지막 줄 | 8: 그 항목의 `id`와 note, BL-056의 `moved`의 `to` 다섯, `incremental_checks`의 마지막 줄 |
| `context/ACTIVE_TASKS.yaml` | 0 | 1: task P1-004M의 `backlog_ids` | 1: task P1-004N의 `backlog_ids` |
| `context/audits/2026-12-23_BACKLOG_AUDIT.md` | 3: 승인 표의 행, 전체 표의 행, "main 61699d7을 합친 뒤"의 표 | 3: 같다 | 5: 같은 셋과 그 절의 BL-056의 문장의 둘 |
| `context/evidence/P1-004K/review_findings.json` | 5: 줄의 `item` 넷과 `id_moves` | 2: O1의 `item`과 `id_moves` | 1: `id_moves` |
| 이 문서 | 5: 위 절들의 세 문장, 이 절의 앞뒤의 번호의 표, 이 표의 머리 | 3: 위 절의 한 문장, 이 절의 두 표 | 3: 같다 |
| `context/evidence/P1-004K/registry_rules_check.txt`, `conservation_check.txt` | 1, 2. 검사의 출력이다: 고치지 않고 다시 냈다 | 1, 0 | 1, 13 |

- **앞의 번호가 남은 곳.** 이 task의 글에 BL-272, BL-273, BL-274가 앞의 번호의 뜻으로 남은 곳은 옮긴 것을 적는 문장들뿐이다: registry의 그 항목 셋의 note와 `incremental_checks`의 마지막 줄, 감사 보고서의 "main 61699d7을 합친 뒤", 장부의 `id_moves`, 이 절. 그 밖의 곳의 그 번호는 main의 글이고 task OPS-015의 항목이다(파일마다 그 번호가 나오는 횟수를 main 61699d7의 것과 견주었다: 는 것은 위의 문장들의 몫뿐이다). 소유자 지시 37의 원문에 BL-272가 두 번 나온다: 소유자의 글이고 다른 PR의 일이다. 인계와 상태는 번호를 적지 않고 이 절을 가리킨다.
- **번호가 다시 옮겨질 수 있다.** 이 PR이 merge되기 전에 다른 PR이 먼저 들어와 같은 번호를 쓰면 위 표의 자리를 다시 고친다. 규칙 검사 R01은 id가 자리의 순서대로 이어지는지를, R06은 항목과 task가 서로 가리키는지를, R16은 문서가 든 id가 있는지를 본다.

### 지적과 처분

| 지적 | 심각도 | 한 것 | 지금 |
|---|---|---|---|
| Codex CLI N3: 위 "옮긴 것과 간 곳"의 표가 기다리는 항목의 없는 일곱째 dependency를 든다 | low | 그 낱말을 "여섯째"로 고쳤다. registry의 dependency와 수용 기준은 맞았고 건드리지 않았다 | 고쳤다고 적었다: 그 reviewer의 확인을 기다린다 |
| reviewer B R5-L1: 기록이 드는 소유자의 2026-12-25의 지시의 원문이 저장소에 없다 | low | 원문 기록을 놓고 인용을 그 파일과 절로 고쳤다(아래) | 고쳤다고 적었다: 그 reviewer의 확인을 기다린다 |
| Codex CLI의 답: M2의 남은 몫의 줄은 low이고 BL-109가 맞는 자리다 | (지적이 아니다) | BL-109의 줄 `P1-004K 기록의 리뷰 / Codex CLI M2 (2026-12-25, 재확인)`에 `severity` low를 적고 출처를 그 보고로 적었다. "확인을 기다린다"는 글을 바꿨다. 위 "M2"의 "그 줄의 심각도"는 그 답 전의 글이다 | 그 reviewer가 청한 대로다. M2 자체는 그 reviewer가 닫았다. 조사는 남아 있다 |
| reviewer B의 메모: High인 BL-048의 구절이 Low인 항목 안에서 기다린다 | (심각도 없음) | 더한 것이 없다. 그 항목의 note와 활성화 조건이 그 구절이 BL-048로 돌아간다고 적는다 | 더 구하는 규칙을 찾지 못했다(아래 "작성 agent의 읽기") |

이 절이 닫은 것은 없다. 닫은 것은 낸 reviewer들이 6차에 닫은 여섯이다(M1, M2, N1, N2, R4-L1, R4-L2).

### 소유자 지시 37의 기록과 인용

`context/audits/2026-12-25_OWNER_INSTRUCTION_37.md`를 놓았다. 꼴은 있는 지시의 기록과 같다(제목, 기록을 만든 경위, ` ```text ` 안의 원문 전체). 그 뒤에 "이 지시가 바꾸는 것과 바꾸지 않는 것"을 짧게 붙였다: main의 지시 34와 35의 기록에는 그런 절이 없고 조정 agent가 청한 것이다.

- 원문은 조정 agent가 건넨 글이다. client가 붙인 `<pasted_content …>` 감싸는 줄 둘(첫 줄과 마지막 줄)만 뺐고 다른 글자는 바꾸지 않았다: 기록의 원문 366행이 건넨 글의 나머지와 행마다 같은 것을 script로 견주었다. 개인 정보(home 경로, 계정·host 이름, 전자우편, IP, 접속 문자열)는 없다.
- 번호 37. 34와 35는 main에 있다. **36(PR의 수명 주기 관리, 2026-12-24)의 원문 기록은 아직 어느 branch에도 없다**: 그 기록과 인계에 남은 기록의 빚으로 적었다. 그 글은 지어 적지 않았다.
- 그 지시를 든 글 일곱 곳을 고쳤다: task P1-004K와 P1-004N의 `note`, BL-109의 `note`, 다섯 줄의 항목의 `deferral_reason`, 감사 보고서의 "세 reviewer의 재확인 뒤", 이 문서의 위 "지적과 처분"의 까닭, 장부의 R4-L1. 앞의 글은 "소유자의 2026-12-25의 우선순위 지시(§4–§6): gate를 낮은 우선순위의 개선으로 늦추지 않고, 버리지도 않는다"였다. 그 말은 **옮겨 적은 말이고 원문의 문장이 아니다**: 그렇게 밝히고 원문의 문장을 행과 함께 옮겼다.

| 옮겨 적은 말 | 원문 (따옴표 안은 글자 그대로. 두 행에 걸친 문장은 이어 적었다) |
|---|---|
| "gate를 낮은 우선순위의 개선으로 늦추지 않고" | §5 "낮은 우선순위의 개선이 남아 있다는 이유만으로 P1 완료를 지연시키지 않는다" (231–232행) |
| "버리지도 않는다" | §6 "리뷰 횟수를 줄이기 위해 미해결 결함을 무시하거나 Reviewer의 판정을 임의로 변경하지 않는다" (271–272행). 원문에 "버리지 않는다"는 낱말은 없다 |
| "§4" | §4는 우선순위의 순서다: "PR #56 및 #59의 실제 제품 결함 해결"이 Priority 2에 있다 (174행) |

그 지시에 PR #55의 네 문장을 옮기라는 문장은 없다. 옮기는 것은 조정 agent의 결정이고(위 절) 그 인용은 그 결정이 기댄 글이다. Codex CLI는 6차에 그 옮김이 그 지시에 기대지 않고도 ADR-036과 ADR-035의 틀에서 허락된다고 적었다.

### main의 항목과 견줌

합친 registry와 task 기록을 main(61699d7)의 것과 항목마다, 칸마다 견주었다(script).

- registry의 항목 277개 가운데 main에 있는 274개: 270개가 main과 같다. 다른 것은 넷이고 모두 이 task의 기록이 바꾼 것이다 — BL-048(`source_acceptance`, `authorization_reading`, `note`, `updated_at`. 줄은 main과 같다), BL-056(`source_acceptance`의 `moved`의 `to`와 `replaced`의 덧붙임, `note`의 덧붙임), BL-086(`members`, `acceptance_criteria`, `authorization_reading`, `note`), BL-109(이 task의 항목: `members`, `acceptance_criteria`, `source_acceptance`, `approval_reason`, `approval_basis`, 읽기의 칸 셋, `note`). main에 없는 것은 이 task의 새 항목 셋이다.
- `incremental_checks`: main의 열넷이 그대로 앞에 있고 이 task의 다섯이 뒤에 있다(앞의 넷과 이 절의 하나). 그 밖의 registry의 머리의 칸은 main과 같다.
- task 66개 가운데 main에 있는 64개: 62개가 main과 같다. 다른 것은 둘이고(P1-003I, P1-004K) 이 task의 기록이 바꾼 것이다. main에 없는 것은 이 task의 기록이 만든 둘이다(P1-004M, P1-004N).

### 수

registry에서 다시 세었다(규칙 검사의 `counts`). 둘이 갈라진 main b02e29b에서 저마다 움직인 것을 더한 값과 같다.

| | main 61699d7 | 이 branch의 `c8303a0` | 합친 것 |
|---|---|---|---|
| 항목 | 274 | 274 | 277 |
| 열린 것 | 229 | 229 | 232 |
| READY / PARTIALLY_IMPLEMENTED / SCHEDULED / BLOCKED / NEEDS_APPROVAL | 26 / 4 / 74 / 22 / 103 | 27 / 3 / 74 / 25 / 100 | 26 / 4 / 74 / 25 / 103 |
| 열린 Critical / High / Medium / Low / Enhancement | 2 / 41 / 89 / 89 / 8 | 2 / 42 / 90 / 90 / 5 | 2 / 42 / 90 / 90 / 8 |
| 열린 `decision` / `merge` / `no` | 103 / 65 / 61 | 100 / 68 / 61 | 103 / 68 / 61 |
| 목표 P1 / P2 / P3인 열린 항목 | 50 / 105 / 24 | 51 / 106 / 23 | 51 / 107 / 24 |
| 묶인 줄 | 1371 | 1393 | 1396 |
| 개발 task를 가리키는 열린 항목, 그 task | 44, 24 | 46, 26 | 46, 26 |
| task | 64 | 64 | 66 |
| `authorization_reading`이 있는 열린 `no`·`merge` 항목 (닫힌 BL-151까지) | 126 (127) | 129 (130) | 129 (130) |

이 절의 기록 commit이 움직인 수는 없다. 고친 수의 문장(합칠 때): 감사 보고서의 통계 표(전체, 미해결, 자동 개발 편입, P2, 승인), 인계의 두 곳. 상태에는 새 항목을 더했다.

### 장부

[`review_findings.json`](review_findings.json)에 6차와 `id_moves`를 더했다. 지적 36(34에 둘: Codex CLI의 N3, reviewer B의 R5-L1), 번호 없는 관찰 31(24에 일곱). 심각도: medium 6, low 30.

| 처분 | 앞 | 지금 |
|---|---|---|
| 낸 reviewer가 닫은 것 | 21 | 27 (Codex CLI의 M1, M2, N1, N2. reviewer B의 R4-L1, R4-L2) |
| 고쳤다고 적고 그 reviewer의 확인을 기다리는 것 | 6 | 2 (Codex CLI의 N3, reviewer B의 R5-L1) |
| 줄로 등록해 그 reviewer의 확인을 기다리는 것 | 7 | 7 (reviewer A의 L4, L8, R1. reviewer B의 L3, L6, O1, R3-L1) |

medium 여섯 가운데 다섯은 낸 reviewer가 닫았다. 남은 하나는 reviewer B의 O1이다: 등록되어 있고 닫히지 않았다(task P1-004M이 고치고 그 reviewer가 그 수정을 보고 닫는다). 장부의 자체 확인: 든 (항목, 줄)이 모두 registry에 있고 그 항목이 열려 있다.

### commit 범위마다의 리뷰 기록에 덧붙임

| 범위 | 쓴 것 | 읽은 reviewer, head, 판정 |
|---|---|---|
| 02b6e10 (ADR-024의 두 문장) | 문장은 조정 agent, 넣은 것은 기록 작성 agent | **Codex CLI: `c8303a0`에서 PASS. reviewer B의 5차: `c8303a0`에서 PASS** |
| c8303a0 (기록) | 기록 작성 agent(Claude) | **Codex CLI: `c8303a0`에서 PASS. reviewer B의 5차: `c8303a0`에서 PASS** |
| 8321b9c (main 61699d7을 합친 것) | 기록 작성 agent | 읽은 reviewer가 없다 |
| 그 뒤의 기록 commit (이 절) | 기록 작성 agent | 읽은 reviewer가 없다 |

### task의 기록과 승인

- task P1-004K의 `delivery`: `review`는 PENDING이다(두 reviewer가 `c8303a0`을 통과로 냈다고 적고, 그 뒤의 commit 둘은 읽은 reviewer가 없다고 적었다). `ci`는 PENDING이다(작성 agent가 2026-12-25에 `gh run view 51660011761`로 읽은 것: `c8303a0`은 job 다섯 성공. 그 뒤의 commit의 run은 push 뒤에 생긴다). `pr`은 YES다(읽은 때 PR #56은 열려 있고 head는 `c8303a0`, main과 충돌한다고 나왔다: 8321b9c가 그 충돌을 풀었고 push 전이다). `merged`와 `main_verified`는 NO다.
- **승인: 소유자의 명시 승인이 필요하고 아직 요청하지 않았다. 받은 승인은 없다.** 구하는 것은 다섯 그대로다. 요청이 함께 알려야 하는 것 둘을 `delivery.approval`에 더했다(두 reviewer가 6차에 적었다): PR #55가 이 task에 더한 수용 기준의 문장 넷이 task P1-004N으로 갔다는 것, BL-109에 채워지지 않은 몫이 남는다는 것(`serve`의 종료를 끝까지 재는 것, 끊긴 요청의 구별의 남은 몫).
- task P1-004M과 P1-004N: merge가 거짓으로 만든 문장을 찾지 못했다(작성 agent가 2026-12-25에 gh로 읽은 것: PR #59는 열려 있고 head는 3c7a872, base는 이 branch다). 바꾼 것은 `backlog_ids`의 번호와, P1-004N의 `note`의 인용 하나다.

### docs/TRACEABILITY.csv

고치지 않았다(조정 agent: 보기만 한다). 그 파일은 정책마다 한 행이다(머리 행과 POL-001부터 POL-030까지의 서른 행: 정책, 요구사항, 명세, 첫 Phase, 수용 test의 id, 수용 기준, 상태). task마다의 행은 없다: P1-004의 어느 task도 행이 없고, task의 id가 나오는 곳은 수용 기준의 글 안의 둘뿐이다(P1-001C, P1-001D). 그래서 task P1-004M과 P1-004N이 구하는 행은 없다. 두 task가 닿는 정책의 행(POL-023·POL-024, POL-004)의 상태는 이 기록이 바꿀 것이 아니다.

### 돌린 검사

이 절의 기록 commit의 tree에서의 결과다.

| 한 것 | 결과 |
|---|---|
| `python3 scripts/validate_bundle.py` | 0, PASS |
| `mise exec -- make docs-check` | 0, test 66개 OK |
| `mise exec -- go test ./internal/telemetry/... ./cmd/controlplane/... ./cmd/worker/... -run 'Runbook|Class|Recovery' -count=1` | 세 package ok |
| `python3 context/evidence/OPS-009/registry_rules_check.py` | 0, `total flagged: 0`, 항목 277, task 66. 쓰인 예외는 넷 그대로다(새 예외 없음). 출력: [`registry_rules_check.txt`](registry_rules_check.txt) |
| `python3 context/evidence/OPS-009/conservation_check.py` | 0, `flagged: 0`. 출력: [`conservation_check.txt`](conservation_check.txt) |
| 같은 규칙 검사를 merge commit 8321b9c의 tree에 | 1, R15 하나: 상태의 마지막 항목이 합치기 전의 수를 적는다. 이 commit이 새 항목을 더해 0이 되었다 |
| `git diff --check origin/main..HEAD` | 0 |
| `context/BACKLOG.yaml`, `context/ACTIVE_TASKS.yaml`, `review_findings.json`의 JSON 읽기와 겹친 key | 셋 다 읽히고 겹친 key가 없다 |
| registry와 task 기록의 칸별 비교(main 61699d7에 대어, `c8303a0`에 대어) | 위 "main의 항목과 견줌". `c8303a0`에 대어: 이 절이 바꾼 이 task의 항목은 BL-109(줄 하나의 `severity`와 글, note), 새 항목 셋(번호, note. 다섯 줄의 항목은 `deferral_reason`의 인용도), BL-048·BL-056의 `to`의 번호. 줄의 글은 M2의 남은 몫의 줄 하나만 바뀌었다 |
| ADR-024 23행 | `c8303a0`의 행과 같다. `4044a35`의 행으로 시작하고 승인된 `e0dfb15`의 행으로 시작한다. 파일의 다른 행은 `4044a35`와 같다(main은 그 파일을 바꾸지 않았다) |
| 소유자 지시 37의 원문과 건넨 글의 비교 | 감싸는 줄 둘을 뺀 366행이 행마다 같다 |
| `gh run view 51660011761 --json conclusion,status,headSha,jobs`, `gh pr view 56`, `gh pr view 59` (읽기만) | 그 run은 끝났고 success, head `c8303a0`, job 다섯 성공. PR #56은 열려 있고 head `c8303a0`. PR #59는 열려 있고 head 3c7a872 |
| 더한 줄의 개인 정보 검사(home 경로, 계정·host 이름, 전자우편, IP, 접속 문자열. 새 지시 기록을 넣어) | 이 기록 commit이 더한 줄: 0. merge commit이 두 부모와 다르게 적은 줄: 0. 이 branch의 기록 전체(`context/`와 `docs/adr/`)를 main에 대어 본 것: 식에 걸린 줄이 둘이고 개인 정보가 아니다(앞의 절의 test 이름에 붙은 loopback 주소, 보존 검사의 출력에 나온 다른 항목의 후보 이름의 낱말). 둘 다 이 절이 더한 줄이 아니다 |
| 세 번호가 적힌 곳(`grep -rno`, 저장소 전체. `.git` 제외) | 위 "번호를 옮긴 기록"의 표와 같다 |

### 작성 agent의 읽기와 하지 않은 것

**작성 agent의 읽기(규칙이 정한 것이 아니다)**

- 번호를 옮긴 것을 그 항목 셋의 note에 한 문장씩 적었다. 조정 agent는 번호와 그것을 적은 자리만 바꾸게 했다: 그 문장은 앞뒤의 번호를 그 항목에서 따라갈 수 있게 하는 것이고(소유자 지시 37 §3 "변경 전후의 ID 대응 관계를 추적할 수 있게 한다", task OPS-015의 기록이 같은 꼴이다) 내용을 바꾸지 않는다고 읽었다.
- merge commit에 번호의 옮김을 함께 담았다. 합친 registry에 같은 번호의 항목이 둘씩 있을 수 없어서다(규칙 검사 R01).
- 인용을 고칠 때 옮겨 적은 말을 지우지 않고 옮겨 적은 말이라고 밝힌 뒤 원문의 문장을 붙였다. "버리지도 않는다"에 대는 원문의 문장을 §6의 그 문장으로 고른 것은 작성 agent다: 조정 agent가 달리 읽으면 고친다.
- 지시 37의 기록에 붙인 "바꾸는 것과 바꾸지 않는 것"은 원문에서 옮긴 것이고 그 가운데 "특정 PR의 merge를 명시 승인한다는 문장은 없다"는 작성 agent의 읽기라고 그 기록에 적었다.
- High인 BL-048의 구절이 Low인 항목에서 기다리는 것에 더 구하는 규칙을 찾지 못했다: registry 규칙 9는 reviewer가 매긴 심각도를 묶는 것을 다루고 그 구절에는 reviewer의 심각도가 없다. 우선순위가 다른 항목이 구절을 맡는 것을 막는 규칙은 없다. 그 구절의 출처의 우선순위는 BL-048의 `moved`의 기록과 기다리는 항목의 note가 지닌다.

**하지 않은 것**

- task OPS-015의 상태에 대해서는 main이 가져온 것 말고 적지 않았다(그 task의 merge 기록은 다른 agent가 이 commit들 위에 적는다).
- 소유자 지시 36의 원문 기록: 원문을 받지 않았다.
- `docs/TRACEABILITY.csv`: 고치지 않았다(위).
- PR #56의 본문, 승인 요청, push: 조정 agent의 일이다.
- 제품 code, test, `docs/adr/`, gate 파일은 건드리지 않았다(main에서 온 것 말고).

## merge 뒤의 기록 가운데 적은 것 (2026-12-26, PR #59의 branch에서)

task P1-004M(PR #59)의 merge의 차례의 준비를 맡은 agent(Claude)가 조정 agent의 지시로 적었다. 이 PR(#56)의 작성 agent가 적은 것이 아니고, 위 절들의 글은 고치지 않았다(그때의 글이다). 근거의 명령과 출력: [`delivery_check.txt`](delivery_check.txt).

**merge.** PR #56은 2026-12-25T23:34:20Z(2026-12-26 08:34 +09:00)에 head `179def3`에서 squash merge되었다: main `a1836d8`(부모는 `61699d7` 하나). merge한 것은 저장소 소유자의 GitHub 계정이다. main의 tree는 `179def3`의 tree와 같다(둘 다 `9ac1151`). branch `agent/P1-004K-1`은 지워지지 않았다.

**승인.**

| | |
|---|---|
| 누가 | 소유자의 위임을 받은 쪽. 댓글은 저장소 소유자의 GitHub 계정으로 적혔고 자기를 이렇게 적는다: "이는 ChatGPT가 소유자 위임에 따라 남긴 결정 기록이며, 독립 reviewer의 추가 PASS 또는 미결 사항에 대한 포괄적 승인이 아닙니다. 범위가 실질적으로 변경되는 경우 기존 승인 정책을 적용합니다." |
| 언제 | 2026-12-25T23:33:41Z (2026-12-26 08:33 +09:00). merge의 39초 앞이다 |
| 어디 | https://github.com/heracles-jo/ai-engineering-os/pull/56#issuecomment-8079130340 |
| 든 head | "대상 head: `179def3234bf34e0f0ca81f631762176bd6b0ae8`": merge된 head와 같다 |
| 든 범위 | "승인 범위: ADR-024 보완(한계 포함), 요청 취소 로그 수준, HTTP/2 응답 쓰기 제한, Control Plane 종료 처리, RECOVERY.md 변경" |
| 위임의 기록 | [소유자 지시 39](../../audits/2026-12-26_OWNER_INSTRUCTION_39.md). 그 원문은 조정 agent가 건넨 글이다: 이 절의 작성자는 소유자의 말을 직접 확인하지 않았다 |

댓글의 범위가 든 다섯은 이 PR이 승인을 구한 다섯(task의 `delivery.approval`의 (1)–(5): ADR-024에 더한 글, `request failed`의 log 수준, 응답의 쓰기 한도의 새 code, 종료 때 요청을 끊는 순서, RECOVERY.md의 `cancelled` 행)과 같은 다섯이라고 읽었다. 낱말은 다르다: 작성자의 읽기다.

**main의 확인.** merge 뒤 main의 CI run 51864968210(`a1836d8`, event push)은 completed, success다: linux amd64의 job 넷이 성공이고 macos arm64 (go)는 skipped다(workflow가 그 job을 pull_request에서만 돌린다. 돌지 않은 것이다. 같은 tree의 PR run 51669599404에서는 success였다). `python3 scripts/pr-audit.py`는 PR #56을 MERGED_INTO_MAIN으로 낸다. 그 뒤의 main commit은 PR #60의 `c9097a8` 하나이고 파일 둘에 줄을 더하기만 한다.

**적은 것.** task P1-004K의 `delivery`의 pr, ci, review, approval, merged, main_verified와 `note`의 2026-12-26의 글, 인계의 "P1-004K 인계"의 2026-12-26의 줄, 이 절, `delivery_check.txt`. review의 값은 PR의 마지막 확인의 댓글(issuecomment-8047125515)에서 옮긴 것이다.

**하지 않은 것: task P1-004K는 DONE으로 적지 않았다(IN_REVIEW 그대로다).** (2026-12-26 고침: 그 뒤의 기록이 DONE으로 적었다. 아래 "task P1-004K는 DONE이다 (2026-12-26, PR #58의 merge 뒤의 기록)".) DONE으로 적으려면 그 task의 항목 BL-109(READY, 줄 47)를 함께 갈라야 한다: 열린 항목을 DONE인 task에 둘 수 없다(registry 규칙 3). `status`만 DONE으로 바꾼 tree에서 `registry_rules_check.py`를 돌려 보았고(바꾼 것은 되돌렸다) 둘이 걸렸다: R07 "BL-109: open (READY) on task P1-004K which is DONE", R21 "BL-109: task P1-004K is DONE". 아래는 조정 agent가 정하고 그 기록이 할 일이다.

1. BL-109의 줄 47 가운데 이 PR이 끝낸 것과 남은 것을 가르고, 남은 것을 어디에 두는가(새 task를 만들어 그 항목을 PARTIALLY_IMPLEMENTED로 두는가, 새 항목으로 나누는가: 새 항목은 번호를 쓰고 BL-279–BL-284는 PR #57과 #58이 쓴다). task P1-004M의 기록이 BL-109에 더한 `startBrowser`의 줄도 그때 다시 놓는다(그 task의 증거의 "merge 뒤의 기록이 할 일" 6).
2. 이 merge를 기다리던 것을 다시 가른다: BL-275의 dependency 가운데 PR #56의 merge를 든 것, BL-276(task P1-004M), BL-277(task P1-004N). 수가 움직이면 감사 보고, 인계, 상태의 수의 문장도 함께다.
3. 장부(`review_findings.json`)에 마지막 확인(`179def3`)의 닫음을 적는 것, registry의 `incremental_checks`에 이 merge의 점검을 적는 것, `context/PROJECT_STATUS.md`의 줄.
4. 이 directory의 `registry_rules_check.txt`와 `conservation_check.txt`는 그 task의 기록 때의 것이고 이 절은 다시 내지 않았다.

## task P1-004K는 DONE이다 (2026-12-26, PR #58의 merge 뒤의 기록)

PR #58(task P1-005C)이 main에 들어간 뒤에, branch `agent/P1-GATE-5`에서 조정 agent가 맡긴 기록 agent(Claude)가 적었다. 위 절이 "조정 agent가 정하고 그 기록이 할 일"로 남긴 넷을 차례로 적는다. 위 절들의 글은 고치지 않았다(위의 한 문장에 날짜 단 고침을 더한 것 말고).

**조건.** task의 `delivery`의 여덟이 모두 YES다(위 절과 [`delivery_check.txt`](delivery_check.txt)). 2026-12-26에 다시 본 것: `python3 scripts/pr-audit.py`가 origin/main `b329f7b`에서 `#56 agent/P1-004K-1 -> main head 179def3 merge a1836d8 MERGED_INTO_MAIN`을 내고, `a1836d8` 뒤의 main commit은 넷이다(`c9097a8`, `c57fd0f`, `14ac171`, `b329f7b`: PR #60, #59, #57, #58). 그 넷이 PR #56의 변경을 되돌리지 않았다는 것은 이렇게 보았다: `git diff --stat a1836d8 origin/main -- cmd/controlplane internal/events docs/adr/ADR-024.md`에 출력이 없다. `internal/controlplane`에서 다른 것은 PR #59가 고친 셋이다(`events.go`, `events_tls_test.go`, `write_limit_test.go`: event stream의 쓰기 기한의 수정이고 되돌린 것이 아니다). `docs/runbooks/RECOVERY.md`에서 다른 것은 PR #57이 고친 한 줄이다(backup 절차의 3단계: `cancelled` 행이 아니다).

**1. BL-109: PARTIALLY_IMPLEMENTED.** 줄 마흔일곱 가운데 앞의 서른(최초 감사의 묶음 여섯과 그 아래의 스물넷)은 이 PR이 다룬 줄이고 줄마다의 결과가 위 "BL-109의 항목별 결과"와 "남은 부분과 이관"에 있다. 뒤의 열일곱은 이 PR의 기록이 남은 일로 더한 줄이고 일이 되지 않았다.

| 뒤의 열일곱 | 수 | 무엇 |
|---|---|---|
| `P1-004K 뒤에 남은 것 / …` | 9 | 앞의 줄들의 남은 몫(구현자의 "남은 부분과 이관"에서 온 것 가운데 오늘 할 수 있는 것) |
| `P1-004K 독립 리뷰 1차 / …` | 3 | reviewer A의 L4·L8, reviewer B의 L3 (low. 낸 reviewer가 등록을 받아들였다: 닫은 것이 아니다) |
| `P1-004K 독립 리뷰 2차 뒤에 구현자가 남긴 것 / …` | 2 | HTTP/1.1이 wrapper를 거치지 않는 것을 보는 test, 확인과 기한 걸기 사이의 reset |
| `P1-004K 바뀐 범위 재리뷰 / reviewer A R1` | 1 | low. 등록을 받아들였다 |
| `P1-004K 기록의 리뷰 / Codex CLI M2 (2026-12-25, 재확인)` | 1 | 실은 구절(서버 쪽 읽기 기한의 길)의 남은 몫. low |
| `P1-004M의 구현자가 그 task의 경로 밖에서 본 것 / …` | 1 | `startBrowser`의 줄. 이 task의 일이 아니다 |

그래서 닫지 않았다: 상태를 READY에서 PARTIALLY_IMPLEMENTED로 고치고 `related_pr`(56), `related_commit`(`a1836d8`), `verification_evidence`(main에 있는 것과 "남은 것")를 채웠다. **나누지 않았다.** ADR-036 적용 세부 2는 "task 하나가 끝났는데 항목의 일부가 남으면 남은 것을 새 task에 잇거나 새 항목으로 나눈다"고 적고, 같은 ADR의 "한계" 5는 나누지 않으면 PARTIALLY_IMPLEMENTED로 남는다고 적는다. 새 항목은 새 번호를, 새 task는 task의 번호와 계획을 쓴다: 조정 agent가 이 기록에 새 번호를 쓰지 말라고 했고, 어느 쪽으로 할지는 조정 agent가 정한다. 그때까지: `related_task`는 P1-004K 그대로이고(끝난 몫은 그 task의 기록이다), 활성화 조건은 "지금 할 수 있다" 그대로이되 남은 줄을 맡은 task가 아직 없다고 적는다(남은 줄은 줄마다 오늘 할 수 있는 일이다. 그 말을 빼면 규칙 검사 R25가 `start_reading`을 둔 항목에 건다: 빼 보고 되돌렸다). 규칙 검사 R07은 열린 PARTIALLY_IMPLEMENTED 항목이 DONE인 task를 가리키는 것을 걸지 않는다.

**2. 이 merge를 기다리던 것.** BL-277(task P1-004N)을 BLOCKED에서 READY로 다시 갈랐다: 막던 것은 PR #56의 merge 하나였고 task P1-004N의 `depends_on`(P1-004K)이 DONE이다. BL-275의 dependency 가운데 PR #56의 merge를 든 것(`reviewer B L6 (ADR-019의 몫)`의 줄)과 BL-276(task P1-004M)은 이 branch의 뒤의 기록 commit이 본다. (2026-12-26 더함: 뒤의 기록 commit이 그 줄을 BL-278로 옮겼다. BL-276과 task P1-004M은 그대로다: [P1-004M의 증거](../P1-004M/README.md)의 "PR #58의 merge 뒤의 기록 (2026-12-26)".)

**3. 장부.** [`review_findings.json`](review_findings.json)에 7차(마지막 확인, `179def3`)를 더했다. 이 기록의 작성자가 두 보고서의 전문을 읽었다(위 절은 PR의 댓글에서 옮겼다).

| reviewer | 판정 | 닫은 것 | 열어 둔 것 |
|---|---|---|---|
| Codex CLI ("round 4") | PASS | N3 (low): "Closed at `0476706`". task OPS-015의 R9-L1 (low): "Closed at `179def3`" | 없다. "## 6. New findings" "**None.**" |
| Claude reviewer B ("round 6") | PASS | R5-L1 (low): "**R5-L1 — closed by me.**" | O1 (medium): "still not closed". L3, L6의 ADR-019의 몫, R3-L1: "All three remain `registered` (accepted, not closed)." |

reviewer A는 이 회차에 읽지 않았다. 처분이 바뀐 둘은 앞의 처분을 `disposition.earlier`에 지닌다. 지금의 수: 지적 36(medium 6, low 30) 가운데 낸 reviewer가 닫은 것 29, 등록해 열려 있는 것 7, 고쳤다고 적고 확인을 기다리는 것 0. 관찰 34. 등록된 일곱 가운데 medium은 O1 하나다: reviewer B가 "not a finding against PR #56"이라고 적은 것이고 task P1-004M의 항목 BL-276이 든다. R9-L1의 닫음은 [task OPS-015의 장부](../OPS-015/review_findings.json)에 적었다(그 장부의 지적 66이 모두 닫혔다).

**4. 두 검사의 출력.** 이 directory의 `registry_rules_check.txt`와 `conservation_check.txt`는 PR #56의 기록 때의 것 그대로다. 이 기록의 출력은 그 기록의 증거 directory에 둔다.

작성자의 확인이고 독립 리뷰가 아니다. **읽은 reviewer가 없는 commit**: 이 절을 실은 기록의 commit들(branch `agent/P1-GATE-5`).

### 뒤의 기록이 고쳐 적은 것 (2026-12-26, 같은 branch의 다음 commit)

장부의 reviewer B의 지적 둘의 처분이 바뀌었다. 닫은 것은 없다: reviewer B의 보고서는 `179def3`의 것이 마지막이다.

| 지적 | 앞의 처분 | 지금 | 까닭 |
|---|---|---|---|
| R3-L1 (low) | `registered` (BL-275의 줄) | `fixed`: 고쳤고 낸 reviewer의 확인을 기다린다 | 그 단언은 PR #59(task P1-004M)가 고쳐 main에 있다(`c57fd0f`). 줄은 BL-275에 `evidence`와 함께 남아 있다 |
| L6의 ADR-019의 몫 (low) | `registered` (BL-275의 줄) | `registered` (BL-278의 줄) | 막던 PR #56의 merge가 채워져 줄이 옮겨 갔다. ADR-019에 주석을 더한 변경은 아직 없다 |

둘 다 앞의 처분을 `disposition.earlier`에 지닌다. 지금의 수: 지적 36(medium 6, low 30) 가운데 낸 reviewer가 닫은 것 29, 등록해 열려 있는 것 6, 고쳤고 확인을 기다리는 것 1. O1(medium)의 처분은 그대로다(등록, 닫히지 않음). task의 `delivery.approval`의 끝에 날짜를 단 문장을 더했다(PR #59의 `92d2210`의 확인 리뷰의 Claude reviewer의 L2: 머리의 "YES"는 소유자의 위임을 받은 쪽이 적은 승인의 기록이 있다는 뜻이다). 위의 "등록해 열려 있는 것 7, 고쳤다고 적고 확인을 기다리는 것 0"은 이 고침 전의 수다.
