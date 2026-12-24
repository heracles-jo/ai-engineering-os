# P1-004K 증거

2026-12-24 · 기준 `b0eca3d` · BL-109 · POL-023·024, AT-023·024. 작업 branch `agent/P1-004K-1`의 미커밋 변경이다. 아래는 작성자의 검증이다. DB 실행, 독립 리뷰, CI, 승인, merge와 main 확인은 남아 있다.

## 수용 기준과 결정

- ADR-019 결정 8의 browser 종료 부분을 `cmd/controlplane/main.go`의 `shutdownBrowser`로 분리했다. 기존 10초는 `internal/controlplane/events.go`의 `BrowserShutdownTimeout` 한 곳에서 정한다. gateway의 drain 시간은 별개다. `http.Server.Shutdown` 실패 때 연결을 닫기 전에 `BaseContext`를 취소한다. 종료 원인으로 `http.ErrServerClosed`를 붙여도 요청의 `Err()`는 `context.Canceled`다.
- `internal/controlplane/auth.go`의 `fail` 기본 분기에서 요청 자체의 취소 원인과 실패 분류를 함께 본다. 분류만 보면 서버가 끊은 요청과 하위 작업만 취소된 경우도 낮추게 된다. 탭을 닫았다는 사실 자체는 알 수 없고 일반적인 요청 취소를 그 신호로 쓴다. 응답, traceId, 오류 분류, 세션 검사, 권한과 감사 쓰기는 바꾸지 않았다.
- `internal/controlplane/events.go`에서 읽기 뒤에 밀린 keepalive와 timer가 보내는 keepalive 모두 보내기 직전에 hub의 종료 신호를 본다. 이미 시작된 쓰기까지 회수할 수는 없다. 종료 도중 열리는 stream의 첫 ready·resync는 그대로 둔다(ADR-019 결정 8).
- ADR-024 한계 25와 RECOVERY의 SIGPIPE(13, shell 141)를 유지했다. 끊어진 출력은 버린다. 일반 쓰기 오류의 종료 상태는 1이다.

### 조정자에게 제안하는 ADR-024 문장

`docs/adr/ADR-024.md`의 “리뷰 뒤에 정한 것 (2026-12-21)” 2번 “오류 분류는 고정된 목록이다” 끝에 다음 한 문장을 더한다.

> REST의 기본 실패 처리에서 `request failed`는 `errorClass`가 `cancelled`이고 요청 context의 취소 원인이 `context.Canceled`인 경우(탭 닫기 등)에만 INFO로 남기며, 서버 종료로 끊은 요청(`http.ErrServerClosed`), 기한 초과, 하위 작업만 취소된 경우와 그 밖의 실패는 ERROR로 남긴다.

ADR은 수정하지 않았다. 이 문장을 반영하는 PR은 BL-109의 `approval_required: merge`와 ADR-036 적용 세부 3에 따라 명시 승인이 필요하다. ADR-024 자체의 승인 기록은 BL-088의 몫이다.

## BL-109의 항목별 결과

각 묶음 아래의 `/ …`는 바로 위 묶음 ID에 이어 읽는다. `검출`은 정상본 통과 후 해당 변형에서 지목한 test가 실패한 경우다. `컴파일만`은 원본과 변형이 빌드되었고 DB에서 실패하는지는 미확인이라는 뜻이다. 파일 앞의 C는 `cmd/controlplane/`, P는 `internal/controlplane/`, E는 `internal/events/`다.

| member | 한 일과 test | 변형과 결과 또는 남긴 까닭 |
|---|---|---|
| shutdown-cut-has-no-go-test | C/main.go, C/shutdown_test.go · `TestBrowserShutdownCutsPendingRequests`. 실제 browserServer와 net.Pipe에 GET /v1/events와 본문을 보내지 않은 POST를 각각 건다. handler가 DB처럼 context를 기다리게 하고 반환을 붙든 채 10초에 종료 함수가 돌아오고 요청과 연결이 모두 끝났는지 본다. | 명시적인 cutRequests 제거, srv.Close 제거, 9초로 단축을 각각 두 요청 모두 검출. 실제 pool.Close까지의 process 시간은 재지 않았다. |
| client-abort-logged-as-error | P/auth.go, P/unverified_log_test.go · `TestRequestFailureLevel`. 실제 events route에서 감싼 취소, 종료, 기한, 살아 있는 요청에서 작업만 취소, 끊김과 겹친 timeout을 가른다. | 수정 전 client가 ERROR여서 실패. INFO를 ERROR로 되돌려 검출. |
| handoff-request-failed-level-on-cancel | 같은 test에서 수준, 한 줄, traceId, errorClass와 기존 503 unavailable을 확인. 위 ADR 문장 제안. | 원인 검사를 빼면 shutdown과 operation까지 INFO가 되어 검출. |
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
| / 결정 30 / L-32 | 00011 되돌리기는 위 정적 검사만 했다. | goose CLI가 PATH에 없고 설치·접속·자격증명 사용과 migration 변경은 범위 밖이다. 승인 후 폐기용 DB에서 runbook 순서와 결과를 기록해야 한다. |
| / 한계 10-가 | P/events_integration_test.go · `TestConcurrentWorkerEventsDuringAuditExport`. 실제 등록과 폐기를 다섯 작업에서 실행하고 감사 수 증가, 검증, event 순번과 Worker별 등록→폐기를 본다. | E/events.go에서 WorkerRevoked를 저장하지 않는 변형은 컴파일만. 설정 게시·보고의 동시 실행은 configrepo·Worker 범위여서 남겼다. |
| / 한계 10-나 | 00011 도중 실패를 주입하지 않았다. | migration과 그 transaction의 검증은 db/migrations 소관이다. task note와 경로 제한에 따라 여기서 migration을 바꾸거나 되돌리지 않았다. |
| / 한계 10-다 | C/audit_output_integration_test.go · `TestAuditExportOutputFailures/full_disk`. 첫 행 다음에 ENOSPC를 주고 checkpoint 없이 종료 상태 1인지 본다. | 출력 오류를 삼키고 성공으로 처리하는 변형은 컴파일만. 물리 disk를 채우지 않는다. |
| / 한계 10-라 | 기존 C/audit_integration_test.go의 `TestAuditCommandOnARealDatabase`는 분리된 시험 role을 쓴다. | 실제 배포 role에서 verify·export의 종료 상태는 확인하지 않았다. Compose와 소유자 접속이 필요하다. |
| / 한계 16 / N-4 | 위 `TestConcurrentWorkerEventsDuringAuditExport`에서 head를 읽은 뒤 첫 links 조회 직전에 쓰는 쪽이 모두 commit하게 한다. 앞선 export와 checkpoint·바이트가 같고 다음 검증에서 10행이 늘어야 한다. | REPEATABLE READ를 READ COMMITTED로 바꾼 변형은 컴파일만. 한 번의 경합이며 지속 부하·처리량은 측정하지 않았다. |
| / 결정 27 / L-23 | 소유자 URL을 넣는 shell 절차는 실행하지 않았다. | 실제 TTY의 echo 전환과 소유자 접속값이 필요한 절차다. 자격증명 사용 금지이며 환경 변수만 주는 test로 그 절차를 입증할 수 없다. |
| / 한계 1 / L-1·L-2 | 40,000행 초과 backfill 미측정. | 큰 시험 DB와 migration down/up이 필요하다. reviewer의 수치를 자체 측정으로 쓰지 않았다. |
| / 한계 18 | pack이 들어오는 순간과 겹치는 게시를 재현하지 않았다. | pack 설치 시점의 제어가 internal/configrepo에 필요하며 그 경로는 변경 범위 밖이다. |
| / 한계 25 / B-L14 | 위 closed_pipe가 DB와 별도 process를 쓰는 재현 test다. | 컴파일만. 실제 SIGPIPE 관측은 남았다. |
| / 증거 1–7차 | Apple Git 2.54.0으로 기존 test 두 개를 실행했다. 결과는 아래에 있다. | root는 sudo 금지, 같은 상태 directory를 쓰는 두 process는 Worker 등록 경로다. 실제 keychain은 BL-045, Windows openable은 BL-035에서 다룬다. |
| / 결정 35 | revision과 git 줄은 위 B-4·B-5로 확인했다. | 세 번째 줄은 configrepo 소관이다. 세 줄의 운영상 정보 손실은 실제 운영 기록과 담당자의 판단이 필요해 확인하지 않았다. |
| / A-L7 | 현행 internal/worker/enroll.go에는 oldKeyID == keyID일 때 건너뛰는 조건이 있다. | Worker가 만드는 새 키와 교체 대상의 관계를 검증해야 한다. 변경 허용 경로 밖이며 과거 변형의 생존을 동등성 증명으로 보지 않았다. |

## 실행한 명령과 결과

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

## 조정자에게 남은 확인

1. loopback이 허용된 환경에서 `GOMAXPROCS=1 go test -race -count=20 -timeout 30m $pkgs` 전체를 실행한다. overlay 없이 git 경고와 실제 listener까지 본다.
2. 시험용 DB가 준비된 환경에서 `go test -race -tags integration -count=1 $pkgs`를 실행한다. 특히 TestEventsOverHTTP, TestConcurrentWorkerEventsDuringAuditExport, TestAuditExportOutputFailures(Unix), 기존 TestAuditCommandOnARealDatabase를 확인하고 위 표의 integration 변형도 각각 확인한다. 이 작업에서는 접속값을 쓰거나 Docker를 실행하지 않았다.
3. 실제 Compose 설치의 role에서 audit verify·export 종료 상태와 checkpoint를 확인한다. 소유자 URL을 기록하지 않는다. goose 절차는 승인과 폐기 가능한 DB가 있을 때만 별도로 검증한다. 운영 DB에는 적용하지 않는다.
4. 위 ADR 문장 반영, 미검증 항목의 분리와 전달 상태 기록은 조정자에게 남긴다. 변경을 되돌릴 때는 이 task의 diff만 되돌리면 된다. 데이터나 공개 계약을 바꾸지 않았다.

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

**"범위 밖에서 재현한 문제"에 대하여.** sandbox 밖의 이 장비에서는 재현되지 않았다: `/usr/bin/git`(Apple Git 2.50.1)으로 빈 bare 저장소에 없는 객체를 물었을 때 종료 상태 1, 표준 오류 0 byte였고, 그 두 configrepo test는 기본 PATH(git 2.56.1)에서 통과했다. 구현자가 본 경고(`DARWIN_USER_TEMP_DIR`)는 sandbox가 사용자 임시 directory를 주지 않아서 난 것으로 보이고, sandbox 밖의 Apple Git 2.54.0에서는 확인하지 못했다. git이 표준 오류에 무엇이든 쓰면 `store.unreadable`로 보는 것은 ADR-024 결정 7이 정한 동작이다("썼는지 여부만 본다"). backlog에 올리지 않았다.

**ADR-024의 문장.** 구현자가 제안한 문장을 ADR-024 "리뷰 뒤에 정한 것 (2026-12-21)" 2번 끝에 날짜와 함께 더했다(이 PR의 둘째 commit). 승인된 ADR의 글에 더하는 것이므로 이 PR의 merge는 소유자의 명시 승인을 받는다(BL-109의 `approval_required: merge`).

**남은 것.** "조정자에게 남은 확인"의 1과 2는 위 표로 했다. 3(실제 Compose 설치의 role에서의 audit 명령, goose 절차)은 하지 않았다: 소유자의 접속과 승인이 필요한 일이고 운영 DB에는 아무것도 하지 않았다. 독립 리뷰, CI, 승인, merge, main 확인은 이 글을 쓰는 때에 아직이다.
