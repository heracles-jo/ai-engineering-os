# P1-004M 증거

2026-12-25 · 기준 `543ef47` (P1-004K, PR #56의 `origin/agent/P1-004K-1`과 같은 commit) · POL-023·AT-023 · [P1-004K 2차 리뷰의 B-O1](../P1-004K/README.md). 별도 worktree에서 구현자가 확인한 것이다. commit·PR·독립 리뷰·CI·소유자 승인·merge·main 반영은 조정 agent에게 넘긴다.

## 고치기 전에 본 것

- [ADR-019](../../../docs/adr/ADR-019.md) 결정 7·8의 한가한 stream은 15초쯤마다 세션을 다시 보고 keepalive를 쓴다. 첫 쓰기가 끝난 뒤에도 10초 기한이 살아 있었다. HTTPS에서 HTTP/2를 고르면 첫 keepalive가 오기 전에 stream이 끊긴다. 브라우저가 3초 뒤 다시 붙어도 한가하면 같은 일이 일어난다. 보존 범위 안의 event는 `Last-Event-ID` 뒤부터 다시 받으므로 그만큼 늦어진다. P1-004K 전에도 재현됐다는 것은 reviewer의 기록이고 여기서 직접 돌린 기준은 위 commit이다.
- 먼저 `TestIdleEventStreamTLS`를 썼다. `go test -race -count=1 -run '^TestIdleEventStreamTLS$' -v ./internal/controlplane`이 1이었다. `-count=5`로 다시 돌려 다섯 번 다 같은 두 줄을 보았다(아래는 처음 test의 출력 중 위치를 뺀 부분이다).

```text
HTTP/1.1
stream ended at 1m0s after 5 checks: local error: tls: bad record MAC
HTTP/2.0
waiting for keepalive after 10s: stream ended: stream error: stream ID 1; INTERNAL_ERROR; received from peer
```

- HTTP/1.1에서는 keepalive 셋을 다 받았다. 다만 45초에 건 기한이 55초에 지난 뒤 세션이 끝난 것을 60초에 알아보고 돌아가면, 응답 끝을 읽을 때 위 오류가 났다. Go의 `net/http/server.go`에서 `response.SetWriteDeadline`은 연결에 기한을 건다. handler가 돌아온 뒤에도 `finishRequest`가 마지막 chunk를 쓰고 flush한 **뒤에** 서버가 기한을 푼다. 이 test에서 수정 뒤에는 정상 EOF다. 실제 TCP에서도 오류의 글이 같은지는 모른다.
- sandbox에서 `go test -run '^TestAStreamOutlivesTheLimitsOfTheServer$' ./internal/controlplane`은 `httptest`가 loopback에 bind하지 못했다. 그래서 `cmd/controlplane`의 `TestListenerFailureLevel`처럼 `net.Pipe` 양쪽에서 `http.Server.ServeTLS`와 `http.Transport`를 `testing/synctest`의 시계로 돌렸다. 인증서는 test 안에서 만들어 그 인증서를 신뢰하게 했다. 실제 protocol과 TLS, 응답 상태·Content-Type·Cache-Control·X-Accel-Buffering을 본다. `TrackWriteLimit`와 `NewRouter`를 지난다. hub는 실제 것이고 세션과 event 저장소는 대역이다. 가상 시간 10초·15초에는 각각 `EventWriteTimeout`·`EventKeepalive`를 쓴다. 연결을 다시 열지 않는다.

## 읽은 것과 바꾼 것

- 빌드에 쓴 Go 1.27.5의 `net/http/internal/http2/server.go` 2098–2100행은 서버의 쓰기 한도로 stream에 timer를 건다. `SetWriteDeadline`(2740–2764행)은 지난 시각이면 바로 `onWriteTimeout`을 부른다. 그 밖에는 서버의 처리 goroutine에서 기존 timer를 멈추고, 영 시각이면 없애고, 미래 시각이면 새로 만들거나 다시 맞춘다. 이미 만료됐거나 닫혀 멈출 수 없으면 돌아간다. `onWriteTimeout`(1855–1863행)은 쓰기가 진행 중인지 묻지 않고 그 stream에 `ErrCodeInternal`과 `os.ErrDeadlineExceeded`를 붙인 `StreamError`를 보낸다. 기한을 넘긴 뒤 다음 쓰기에서 고쳐 걸 기회가 없다.
- `internal/controlplane/events.go`의 `send`가 원래 쓰기를 마치며 잡던 `writing` 잠금 안에서 `SetWriteDeadline(time.Time{})`을 부른다. 기한 설정·Write·Flush 중 어디서 돌아가도 지난다. `context.AfterFunc`도 같은 잠금 아래 `inWrite`를 본다. 먼저 취소되면 기다리는 쓰기를 지금 끊고, 쓰기 정리가 먼저면 취소가 기한을 다시 걸지 않는다. 첫 message를 보낸 뒤부터 hub 종료를 받는 순서는 그대로다. keepalive를 앞당기거나 쓰기 한도를 늘리면 결정 7·8과 한계 5의 시간이 바뀌어 그렇게 하지 않았다.
- [ADR-024](../../../docs/adr/ADR-024.md) 결정 2 끝의 P1-004K 문단대로 HTTP/2에서 `TrackWriteLimit`은 응답 전까지만 만료를 가른다. `WriteHeader`에서 `finish`가 남은 서버 기한을 돌려준다. 그 뒤 `SetWriteDeadline`은 그대로 전달되고 `finish`는 다시 인계하지 않는다. 첫 frame이 30초 기한을 10초 기한으로 바꾸고 flush 뒤에 푼다. 30초 기한은 남지 않는다. `write_limit.go`·인증·세션·권한·event 형식·재생은 바꾸지 않았다.

## 약속과 test

| ADR-019 | 확인한 것 |
|---|---|
| 결정 7·8, 한가할 때와 세션 종료 | `TestIdleEventStreamTLS`의 session 경우(두 protocol)은 같은 응답에서 retry·ready와 15·30·45초의 keepalive를 끝까지 읽는다. 확인은 여는 때부터 하나씩 늘고 세션 사용은 0번이다. 45초 뒤 세션을 빼면 60초의 확인에서 다음 frame 없이 EOF이고 구독도 끝난다. |
| 결정 8, 응답 시작과 서버 한도 | `TestWriteLimitHandoff`의 event 경우는 진입 때 해제, header에서 30초 인계, ready와 두 keepalive에서 각각 10·25·40초의 절대 기한과 매번 그 뒤 해제를 본다. `TestIdleEventStreamTLS`의 shutdown 경우는 15초 읽기·30초 쓰기 한도보다 긴 **한 번의 공백** 뒤 40초에 첫 keepalive를 받는다. hub를 닫은 시각에 EOF와 구독 반환을 본다. |
| 결정 8, 오류 | `TestEventWriteFailureClearsDeadline`은 첫 frame에서 기한 설정·Write·Flush를 하나씩 실패시킨다. 실패한 단계까지 순서대로 불리고 끝에 해제가 한 번 있다. |
| 결정 8, 한계 5·14, 받지 않는 reader | `TestBlockedEventStreamTLS`의 deadline 경우는 본문을 읽지 않는다. 다음 event는 서버 buffer에 들어가지만 HTTP/1.1에서는 pipe, HTTP/2에서는 256 byte의 stream 수신 창 때문에 flush가 막힌다. `synctest.Wait`로 두 번째 flush에 들어가 구독이 남은 것을 확인한다. 두 경우 다 10초에 오류와 handler 반환·구독 해제를 본다. HTTP/1.1은 transport flush의 `os.ErrDeadlineExceeded`, HTTP/2는 그 뒤 본문을 읽은 쪽의 `INTERNAL_ERROR`까지 본다. 11초는 실패를 알리는 상한이다. |
| 결정 8, 멈출 때 | 같은 test의 shutdown 경우는 막힌 뒤 hub를 닫으면 0초에 같은 결과다. `TestNoKeepaliveAfterHubClosedDuringLook`은 확인 도중 멈춘 경우를 본다. 기존 `TestClosingTheHubEndsEveryStream`(여는 중 포함)·`TestClosingTheHubEndsAStreamThatWaitsOnTheStore`·`TestClosingTheHubEndsAStreamThatWaitsOnItsReader`는 loopback이 필요하다. |
| 결정 7, 한계 5, 확인의 나이 | `TestAnIdleStreamLooksAgainAKeepaliveAfterTheLookThatLetItIn`·`TestLooksAreAKeepaliveApartFromWhenTheyBegan`·`TestAStreamLimitsItsLooksAtTheStore`가 확인의 시작 시각과 한도를 본다. 종료를 즉시 알아내는 것은 아니다. 마지막 좋은 확인을 시작한 뒤 15초 안에는 쓰기가 시작될 수 있고 한 번에 최대 200개를 쓰는 데 10초까지 걸린다. 바쁠 때와 tenant·사용자 변경은 기존 `TestABusyStreamEndsWithItsSession`·`TestAStreamEndsWithItsSession`, 확인 뒤 보낼 것이 없는 경우는 `TestALookAfterAReadIsFollowedByAKeepalive`가 본다(loopback 필요). |

## 변형

정상본이 통과한 뒤 `go test -race -count=1 -timeout 25s -overlay=<json> -run <해당 test> ./internal/controlplane`으로 한 번에 한 가지씩 바꿨다. 모두 컴파일되고 단언으로 실패했다(각각 1). overlay는 남기지 않았다.

| 변형 | 검출 |
|---|---|
| 해제 제거 | `TestIdleEventStreamTLS`의 HTTP/2가 10초에 reset, HTTP/1.1의 session 경우가 60초에 TLS 오류. `TestWriteLimitHandoff`에도 해제가 빠졌다. |
| 성공할 때만 해제 | `TestEventWriteFailureClearsDeadline`의 set·write·flush 셋 모두 마지막 clear가 빠졌다. |
| flush 전에 해제 | 같은 test가 `set write clear flush`를 보았다. `TestBlockedEventStreamTLS`의 두 protocol 다 11초에도 막혀 있었다. |
| 쓰기마다 기한을 거는 줄 제거 | 두 protocol 다 11초에도 막혀 있었다. |
| 해제할 때 서버의 원래 기한 복원 | `TestIdleEventStreamTLS`에서 HTTP/2가 30초에 reset됐다. `TestWriteLimitHandoff`에서는 해제할 자리에 30초가 남았다. |
| header에서 인계 생략 | `TestWriteLimitHandoff`에서 event와 설정 응답 모두 인계가 빠졌다. |
| 응답을 시작한 뒤의 기한 변경 무시 | HTTP/2가 30초에 reset됐다. recorder에는 첫 해제와 인계만 남았다. |
| 종료 callback에서 지금으로 기한을 옮기는 줄 제거 | `TestBlockedEventStreamTLS`의 shutdown 두 경우가 0초 대신 10초에 끝났다. |

## 구현자가 돌린 명령과 결과

macOS arm64, Go 1.27.5. 처음에는 기본 build cache가 쓰기 금지여서 checkout 밖 임시 `GOCACHE`로 돌렸다. Go 검사에는 `GOPROXY=off GOSUMDB=off GOTELEMETRY=off`를 썼다. 별도로 `go doc net/http.HTTP2Config`를 한 번 이 설정 없이 호출해 Go가 module metadata를 조회하려다 sandbox에서 이름 해석이 거부됐다. 내려받거나 설치한 것은 없다. 아래 `$p`는 `./internal/controlplane/...`, `$c`는 `./cmd/controlplane/...`, `$e`는 `./internal/events/...`다.

```sh
changed='^Test(IdleEventStreamTLS|BlockedEventStreamTLS|WriteLimitHandoff|EventWriteFailureClearsDeadline)$'
existing='^Test(AnIdleStreamLooksAgainAKeepaliveAfterTheLookThatLetItIn|LooksAreAKeepaliveApartFromWhenTheyBegan|NoKeepaliveAfterHubClosedDuringLook|AStreamLimitsItsLooksAtTheStore|WriteLimitOnReturn|WriteLimitJoinsReset|ListenerFailureLevel|ListenerShutdownTiming|BrowserShutdownCutsPendingRequests)$'
```

| 명령 | 결과 |
|---|---|
| `gofmt -l internal/controlplane` | 0, 출력 없음 |
| `go vet $p $c`, `go vet -tags integration $p $c` | 각각 0 |
| `go test -c -tags integration -o /dev/null ./internal/controlplane`, 같은 명령의 `./cmd/controlplane` | 각각 0. DB test는 컴파일만 했다. |
| `go build ./...` | 0. 읽기 전용 module cache에 stat 정보를 쓸 수 없다는 경고가 있었다. |
| `go test -race -count=50 -run "$changed" ./internal/controlplane` | 0(3.861초), 앞에 `GOMAXPROCS=1`을 붙여서도 0(3.747초) |
| `go test -race -count=5 -run "$existing" ./internal/controlplane ./cmd/controlplane` | 0(각각 1.200초·1.961초) |
| `go test -race -count=5 $p $c $e` | 1. `internal/events` 통과(6.399초). 아래 두 package는 loopback bind가 `operation not permitted`였다. sandbox 밖 재실행 승인 요청도 실패했다(`approval request failed`). |
| `git diff --check` | 0 |

- `internal/controlplane`은 `TestEventsNeedASession`에서 IPv6 listener를 열지 못해 panic으로 중단됐다. `cmd/controlplane`은 `TestServeOpensTheBrowserListenerOverTLSOnly`·`TestBrowserListenerServesOnlyTLS`·`TestBrowserListenerWithoutACertificateIsPlain`·`TestServeWithoutTheStoreStartsWithAnOldGit`에서 IPv4 bind 실패를 보았다.
- 범위 밖에서 본 test의 지연도 있다. bind가 금지된 곳에서 `go test -race -count=1 -v -run '^Test(ServeOpensTheBrowserListenerOverTLSOnly|BrowserListenerServesOnlyTLS|BrowserListenerWithoutACertificateIsPlain)$' ./cmd/controlplane`은 1이다. 첫 test는 0.37초에 bind 오류가 나고 뒤 둘은 각각 10.00초 뒤에 listener가 시작되지 않았다고 한 다음 cleanup에서 같은 오류를 보여 준다. `cmd/controlplane/browser_tls_test.go`의 `startBrowser`가 시작을 기다릴 때는 `bound`와 10초 timer만 보고 `done`은 cleanup에서야 읽는다. 제품의 10초 쓰기 한도와 무관하다. 수정하지 않았다.

## 조정 agent에게 남은 확인

- loopback이 되는 장비에서 위 세 package의 `-race -count=5`를 다시 돌리고, 일회용 DB 환경에서 `go test -race -tags integration -count=1 ./internal/controlplane/... ./cmd/controlplane/... ./internal/events/...`로 `TestEventsOverHTTP`와 재생·세션 종료 등을 확인한다.
- 실제 브라우저·Linux·앞에 reverse proxy가 있는 경로는 보지 않았다. 실제 TLS listener에서 HTTP/2로 36초 넘게 같은 응답이 이어지고 끊었다 붙였을 때 `Last-Event-ID` 뒤부터 받는지 확인하는 BL-048의 e2e는 남는다. 이 test로 TCP buffer·재전송 한도나 사라진 reader를 알아채는 시간을 재지 않았다.

## ADR-019에 더할 문장 제안

결정 8의 첫 문단 끝에 더한다.

> **(2026-12-25에 더한 것, P1-004M)** ‘쓰기마다 10초’는 한 번에 보낼 내용을 쓰기 시작할 때부터 flush가 끝날 때까지의 한도다. HTTP/2에서는 기한이 지나면 쓰는 중이 아니어도 그 stream이 reset된다. 그래서 HTTP/1.1과 HTTP/2 모두 쓰기가 끝나면 성공·실패에 관계없이 기한을 풀고, 다음 쓰기까지 서버의 30초 기한도 다시 걸지 않는다.

한계 14에는 HTTP/2의 흐름 제어가 빠져 있다. 다음을 더한다.

> **(2026-12-25에 더한 것, P1-004M)** 위의 ‘socket buffer가 찼을 때만’은 HTTP/1.1에서 쓰기가 막히는 예다. HTTP/2에서는 상대가 stream의 흐름 제어 창을 늘려 주지 않아도 쓰기가 막힐 수 있다. 10초는 쓰기와 flush에 걸린 시간이고, reader가 사라진 뒤 흐른 시간이 아니다.

ADR-024 결정 2의 “event stream은 응답을 시작하면 쓰기마다 제 한도를 쓴다”는 그대로 맞는다. 그 문장은 바꾸지 않는다. 승인된 ADR의 변경은 조정 agent가 맡고 merge 때 소유자의 명시 승인을 받는다.
