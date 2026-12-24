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

- 빌드에 쓴 Go 1.27.5의 `net/http/internal/http2/server.go` 2098–2100행은 서버의 쓰기 한도로 stream에 timer를 건다. `SetWriteDeadline`(2740–2764행)은 지난 시각이면 바로 `onWriteTimeout`을 부른다. 그 밖에는 서버의 처리 goroutine에서 기존 timer를 멈추고, 영 시각이면 없애고, 미래 시각이면 새로 만들거나 다시 맞춘다. 이미 만료됐거나 닫혀 멈출 수 없으면 돌아간다. `onWriteTimeout`(1855–1863행)은 쓰기가 진행 중인지 묻지 않고 그 stream에 `ErrCodeInternal`과 `os.ErrDeadlineExceeded`를 붙인 `StreamError`를 쓰도록 요청한다. 실제 reset은 연결의 쓰기 순서를 기다린다. 기한을 넘긴 뒤 다음 쓰기에서 고쳐 걸 기회가 없다.
- `internal/controlplane/events.go`의 `send`가 원래 쓰기를 마치며 잡던 `writing` 잠금 안에서 `SetWriteDeadline(time.Time{})`을 부른다. 기한 설정·Write·Flush 중 어디서 돌아가도 지난다. `context.AfterFunc`도 같은 잠금 아래 `inWrite`를 본다. 먼저 취소되면 기다리는 쓰기를 지금 끊고, 쓰기 정리가 먼저면 취소가 기한을 다시 걸지 않는다. 첫 message를 보낸 뒤부터 hub 종료를 받는 순서는 그대로다. keepalive를 앞당기거나 쓰기 한도를 늘리면 결정 7·8과 한계 5의 시간이 바뀌어 그렇게 하지 않았다.
- [ADR-024](../../../docs/adr/ADR-024.md) 결정 2 끝의 P1-004K 문단대로 HTTP/2에서 `TrackWriteLimit`은 응답 전까지만 만료를 가른다. `WriteHeader`에서 `finish`가 남은 서버 기한을 돌려준다. 그 뒤 `SetWriteDeadline`은 그대로 전달되고 `finish`는 다시 인계하지 않는다. 첫 frame이 30초 기한을 10초 기한으로 바꾸고 flush 뒤에 푼다. 30초 기한은 남지 않는다. `write_limit.go`·인증·세션·권한·event 형식·재생은 바꾸지 않았다.

## 약속과 test

| ADR-019 | 확인한 것 |
|---|---|
| 결정 7·8, 한가할 때와 세션 종료 | `TestIdleEventStreamTLS`의 session 경우(두 protocol)은 같은 응답에서 retry·ready와 15·30·45초의 keepalive를 끝까지 읽는다. 확인은 여는 때부터 하나씩 늘고 세션 사용은 0번이다. 45초 뒤 세션을 빼면 60초의 확인에서 다음 frame 없이 EOF이고 구독도 끝난다. |
| 결정 8, 응답 시작과 서버 한도 | `TestWriteLimitHandoff`의 event 경우는 진입 때 해제, header에서 30초 인계, ready와 두 keepalive에서 각각 10·25·40초의 절대 기한과 매번 그 뒤 해제를 본다. `TestIdleEventStreamTLS`의 shutdown 경우는 15초 읽기·30초 쓰기 한도보다 긴 **한 번의 공백** 뒤 40초에 첫 keepalive를 받는다. hub를 닫은 시각에 EOF와 구독 반환을 본다. |
| 결정 8, 오류 | `TestEventWriteFailureClearsDeadline`은 첫 frame에서 기한 설정·Write·Flush를 하나씩 실패시킨다. 실패한 단계까지 순서대로 불리고 frame 기한을 한 번 푼 뒤 HTTP/1 종료 기한 설정을 시도한다. |
| 결정 8, 한계 5·14, 받지 않는 reader | `TestBlockedEventStreamTLS`의 deadline 경우는 본문을 읽지 않는다. 다음 event는 서버 buffer에 들어가지만 HTTP/1.1에서는 pipe, HTTP/2에서는 256 byte의 stream 수신 창 때문에 flush가 막힌다. `synctest.Wait`로 두 번째 flush에 들어가 구독이 남은 것을 확인한다. 두 경우 다 10초에 오류와 handler 반환·구독 해제를 본다. HTTP/1.1은 transport flush의 `os.ErrDeadlineExceeded`, HTTP/2는 그 뒤 본문을 읽은 쪽의 `INTERNAL_ERROR`까지 본다. 11초는 실패를 알리는 상한이다. |
| 결정 8, 멈출 때 | 같은 test의 shutdown 경우는 막힌 뒤 hub를 닫으면 0초에 같은 결과다. `TestNoKeepaliveAfterHubClosedDuringLook`은 확인 도중 멈춘 경우를 본다. 기존 `TestClosingTheHubEndsEveryStream`(여는 중 포함)·`TestClosingTheHubEndsAStreamThatWaitsOnTheStore`·`TestClosingTheHubEndsAStreamThatWaitsOnItsReader`는 loopback이 필요하다. |
| 결정 7, 한계 5, 확인의 나이 | `TestAnIdleStreamLooksAgainAKeepaliveAfterTheLookThatLetItIn`·`TestLooksAreAKeepaliveApartFromWhenTheyBegan`·`TestAStreamLimitsItsLooksAtTheStore`가 확인의 시작 시각과 한도를 본다. 종료를 즉시 알아내는 것은 아니다. 마지막 좋은 확인을 시작한 뒤 15초 안에는 쓰기가 시작될 수 있고 한 번에 최대 200개를 쓰는 데 10초까지 걸린다. 바쁠 때와 tenant·사용자 변경은 기존 `TestABusyStreamEndsWithItsSession`·`TestAStreamEndsWithItsSession`, 확인 뒤 보낼 것이 없는 경우는 `TestALookAfterAReadIsFollowedByAKeepalive`가 본다(loopback 필요). |

## 변형

아래는 2026-12-25 후속 수정까지 포함해 다시 돌린 결과다. 정상본이 통과한 뒤 `go test -race -count=1 -timeout 25s -overlay=<json> -run <해당 test> ./internal/controlplane`으로 한 번에 한 가지씩 바꿨다. 모두 컴파일되고 단언으로 실패했다(각각 1). overlay는 남기지 않았다.

| 변형 | 검출 |
|---|---|
| 해제 제거 | `TestIdleEventStreamTLS`의 HTTP/2가 10초에 reset됐다. HTTP/1.1은 이제 종료 때 새 기한을 받아 예전의 60초 TLS 오류가 나지 않는다. `TestWriteLimitHandoff`에도 해제가 빠졌다. |
| 성공할 때만 해제 | `TestEventWriteFailureClearsDeadline`의 set·write·flush 셋 모두 종료 기한을 걸기 전 clear가 빠졌다. |
| flush 전에 해제 | 같은 test가 `set write clear flush set`를 보았다. `TestBlockedEventStreamTLS`의 두 protocol 다 11초에도 막혀 있었다. |
| 쓰기마다 기한을 거는 줄 제거 | 두 protocol 다 11초에도 막혀 있었다. |
| 해제할 때 서버의 원래 기한 복원 | `TestIdleEventStreamTLS`에서 HTTP/2가 30초에 reset됐다. `TestWriteLimitHandoff`에서는 해제할 자리에 30초가 남았다. |
| header에서 인계 생략 | `TestWriteLimitHandoff`에서 event와 설정 응답 모두 인계가 빠졌다. |
| 응답을 시작한 뒤의 기한 변경 무시 | HTTP/2가 30초에 reset됐다. recorder에는 첫 해제와 인계만 남았다. |
| 종료 callback에서 지금으로 기한을 옮기는 줄 제거 | `TestBlockedEventStreamTLS`의 shutdown 두 경우가 0초 대신 10초에 끝났다. |
| HTTP/1 종료 기한 제거 | `TestHTTP1EventTermination`의 plain·TLS 각각 session·hub는 종료 시도 11초 뒤, cancel은 5초 뒤에도 연결이 active이고 쓰기가 막혀 있었다. `TestEventWriteFailureClearsDeadline` 세 경우 모두 마지막 set이 빠졌다. |
| HTTP/2에도 종료 기한 설정 | `TestWriteLimitHandoff`의 event에 55초 기한이 하나 더 있었다. `TestHTTP2EventTermination`의 연결 쓰기는 그래도 막혀 있었다. |

## 구현자가 돌린 명령과 결과 (첫 수정)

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

## 2026-12-25 후속 확인 — 마지막 frame 뒤에 응답을 끝내는 쓰기

조정 agent가 독립 리뷰 전에 물었다. frame마다 기한을 풀면 handler가 돌아간 뒤 응답을 끝내는 쓰기는 무엇이 끊는가? **HTTP/1.1에서 끝 chunk의 한도가 사라졌다.** `internal/controlplane/events.go` 328–335행에서 응답을 시작한 HTTP/1에만 반환 시각부터 `h.writeTimeout`을 새로 건다. 마지막 frame을 쓴 지 얼마나 됐든 같다. `send`의 정리가 끝나면 `inWrite`가 거짓이므로 취소 callback은 그 기한을 옮기지 않는다. 응답 전 오류와 HTTP/2의 인계는 그대로다.

### HTTP/1.1

- Go 1.27.5 `net/http/server.go` 505–506, 1038–1041, 2153–2189행. handler를 부른 연결 goroutine이 반환 뒤 요청 context를 취소하고 `finishRequest`를 부른다. 1718–1730, 409–423행에서 응답 buffer를 비우고 `chunkWriter.close`가 연결 buffer에 `0\r\n`과 빈 줄을 쓴 뒤 그 buffer를 flush한다. 그 다음에야 2169행이 연결 쓰기 기한을 푼다. 재사용할 때 idle 한도는 읽기에 걸고 다음 요청 header를 읽고 돌아갈 때 서버 쓰기 기한을 다시 건다.
- 1656–1662, 2060, 4282–4288, 1763–1767, 1804–1817행과 `bufio/bufio.go` 635–653, 676–696, 747–775행. 연결의 4 KiB writer는 쓰기 오류를 기억한다. 앞서 실제 연결 쓰기가 실패했으면 추가 WriteString·Flush도 그 오류로 돌아가고 종료 때 재시도하지 않는다. `checkConnErrorWriter`도 첫 오류를 기록하고 context를 취소하며 서버는 그 연결을 재사용하지 않는다. 마지막 flush가 **성공**한 경우에는 끝 chunk가 새로 막힐 수 있다. handler와 구독은 이미 끝났지만 연결과 그 goroutine은 peer·OS·서버가 끊을 때까지 남을 수 있었다.
- `TestHTTP1EventTermination`은 `Serve`와 `ServeTLS`에서 ready를 정확히 읽고 멈춘다. `net/pipe.go` 181–207행의 pipe에는 여유 buffer가 없어 다음 쓰기가 바로 막힌다. 실제 TCP에서는 끝 5 byte나 이를 담은 TLS record가 대개 송신 buffer에 들어간다. 직전 쓰기 직후 여유가 모자라고 계속 진행이 없어야 같은 지연이 생겨 pipe에서 훨씬 쉽게 보인다. 실제 발생률과 재전송 시간은 재지 않았다.
- `543ef47`의 `events.go`만 overlay로 돌리면 3초에 hub가 닫힌 경우 절대 시각 10초에, 15초에 세션 종료를 본 경우 이미 기한이 지나 즉시 실패했다. 첫 수정에서는 두 transport의 두 경우 모두 종료 시작 11초 뒤에도 오류 없이 쓰는 중이었다(`go test -race -count=1 -run '^TestHTTP[12]EventTermination$' ./internal/controlplane` exit 1). 후속 수정 뒤에는 종료 시작 10초 뒤 `os.ErrDeadlineExceeded`다. 추가한 요청 context 취소 경우는 1초에 취소하고 설정한 4초 뒤 실패한다. 후속 수정을 뺀 변형에서는 5초 뒤에도 막혀 있다. 세 경우 모두 handler 반환·구독 해제·frame flush 성공을 따로 확인했다. 읽는 상대의 정상 EOF는 `TestIdleEventStreamTLS`가 본다.
- `crypto/tls/conn.go` 153–157, 1422–1454, 1470–1482행. TLS도 기한을 아래 연결에 전달한다. 응답 쓰기가 끝난 뒤 TLS 자체의 `close_notify`에 별도 5초가 들 수 있다. test는 첫 쓰기 오류 시각과 그 뒤 5초 이내의 StateClosed를 구분한다.

### HTTP/2

아래 경로는 Go의 `net/http/internal/http2/` 기준이다.

- `server.go` 2300–2332, 2944–2949, 2775–2795, 2640–2649, 1002–1034행. `runHandler`가 정상 반환 뒤 `handlerDone`에서 flush한다. 이미 본문을 비운 이 GET은 빈 DATA에 END_STREAM을 붙이고 frame 처리나 stream·연결 종료를 기다린다. `writesched.go` 108–128행은 빈 DATA와 RST_STREAM을 창 검사 전에 통과시킨다. `TestHTTP2EventTermination/zero_window`는 ready 크기만큼만 창을 열었다. 본문을 읽어 창을 돌려주기 전에 Idle이 됐고 이어 ready와 EOF를 읽었다.
- `server.go` 714–725, 1116–1127, 1176–1190, 1200–1255, 1268–1314, 1572–1614행과 `write.go` 65–71, 108–114행. 연결마다 비동기 쓰기는 한 번에 하나다. END_STREAM이 서버 buffer에 들어가면 이 GET은 `closeStream`에서 timer를 멈추고 닫힐 수 있다. 뒤의 실제 연결 flush는 따로 막힐 수 있다. 앞의 연결 flush부터 막혔다면 END_STREAM도 그 뒤에 기다린다. 1855–1863, 1049–1059, 2740–2764행의 만료 처리도 같은 경로로 reset을 요청한다. stream timer로 막힌 연결 쓰기를 끊을 수 없다. timer를 푼 채 이미 닫힌 stream에는 반환 때 새 timer를 걸 위험도 있다.
- `cmd/controlplane/browser_tls.go` 84–98행, Go `net/http/server.go` 2012–2029행과 `net/http/http2.go` 52–71, 194–215행, `config.go` 28–32, 50–66, 103–111행, `server.go` 260–267, 804–812, 863–865, 895–902, 1351–1363, 2098–2100행, `http2.go` 319–340행. TLS handshake 기한은 풀린다. 서버의 30초는 stream timer다. 연결의 `WriteByteTimeout`은 0이라 바로 `conn.Write`한다. idle 60초에 요청하는 GOAWAY도 쓰기 순서를 기다리고 그 쓰기가 끝나야 종료 timer를 시작할 수 있다.
- client transport의 읽기를 한 keepalive 뒤 멈췄다. 원래 frame 기한이 지나기 전에 종료하도록 이 HTTP/2 종료 test에서는 간격을 3초로 줄였다. `final_flush`는 hub 종료 뒤 Idle, `earlier_flush`는 한 번 더 keepalive를 보내고 hub를 닫아 Active였다. 두 경우 모두 응용 handler는 돌아왔고 65초 뒤에도 연결 쓰기가 막혀 있었다. `543ef47` overlay와 후속 수정본에서 같았다. HTTP/2 종료 timer를 더한 변형도 같았다. 연결 단위 한도는 이 변경 전부터 없었다. 다른 stream에도 영향을 주는 서버 설정은 바꾸지 않았다.

### 종료와 검증

- ADR-019 결정 8 및 ADR-024 결정 2, `cmd/controlplane/main.go` 603–605, 654–669, 678–694행. gateway 종료와 drain 뒤 browser의 Shutdown이 hub를 닫도록 등록돼 있다. 10초가 지나면 요청을 `http.ErrServerClosed`로 취소하고 Close하며 종료 오류를 돌려준다. Go `net/http/server.go` 3226–3244, 3276–3315, 3328–3351행, `crypto/tls/conn.go` 1434–1442행. 진행 중인 Write가 있으면 TLS Close도 바로 아래 연결을 닫는다. HTTP/2의 Idle 통지는 hook에만 간다(`internal/http2/server.go` 570–575행). 바깥 연결은 ServeConn을 기다리며 Active다.
- 두 새 test의 `endingStream.shutdown`은 Shutdown과 Close를 직접 부른다. HTTP/1은 hub가 닫혀 끝 chunk가 막히게 하고 쓰기 한도를 20초로 늘려 Close만 분리해 보았다. HTTP/2는 이미 막힌 두 경우를 보았다. 모두 유예 10초를 다 쓰고 DeadlineExceeded가 났으며 같은 시각에 Close로 쓰기가 풀리고 StateClosed가 됐다. 이 경로에서 종료가 더 지연되지 않았다. 실제 `runListeners`의 취소 원인과 순서는 기존 `TestBrowserShutdownCutsPendingRequests`·`TestListenerShutdownTiming`이 본다. 한도 둘이 동시에 만료되는 모든 순서나 process 전체 종료 시간은 검증하지 않았다.
- test 작성 중 읽기 중지와 관찰 값의 race를 찾아 channel·atomic과 관찰 순서로 고쳤다. Idle 통지만 보고 기한 없는 Shutdown을 시도한 실험은 멈춰 중단했고 4초 test timeout으로 재현했다. 위의 바깥 연결 상태를 확인하고 실제 유예를 쓰는 test로 바꿨다.
- 최종 `changed`는 아래와 같다. 첫 수정과 같은 오프라인 환경에서 `gofmt -l internal/controlplane`(출력 없음), `go vet $p $c`, `go vet -tags integration $p $c`, `git diff --check` 모두 0이다. `go test -race -count=50 -run "$changed" ./internal/controlplane`은 0(6.259초), `GOMAXPROCS=1`로도 0(6.541초)이다. `go test -race -count=5 -run '^Test(BrowserShutdownCutsPendingRequests|ListenerShutdownTiming|ListenerFailureLevel)$' ./cmd/controlplane`은 0(2.034초)이다. 변형 표 10개를 모두 다시 검출했다. DB·실제 socket·브라우저는 이번에 돌리지 않았다.

```sh
changed='^Test(IdleEventStreamTLS|BlockedEventStreamTLS|WriteLimitHandoff|EventWriteFailureClearsDeadline|HTTP[12]EventTermination)$'
```

## 조정 agent에게 남은 확인

- loopback이 되는 장비에서 위 세 package의 `-race -count=5`를 다시 돌리고, 일회용 DB 환경에서 `go test -race -tags integration -count=1 ./internal/controlplane/... ./cmd/controlplane/... ./internal/events/...`로 `TestEventsOverHTTP`와 재생·세션 종료 등을 확인한다.
- 실제 브라우저·Linux·앞에 reverse proxy가 있는 경로는 보지 않았다. 실제 TLS listener에서 HTTP/2로 36초 넘게 같은 응답이 이어지고 끊었다 붙였을 때 `Last-Event-ID` 뒤부터 받는지 확인하는 BL-048의 e2e는 남는다. 이 test로 TCP buffer·재전송 한도나 사라진 reader를 알아채는 시간을 재지 않았다.

## ADR-019에 더할 문장 제안

결정 8의 첫 문단 끝에 더한다.

> **(2026-12-25에 더한 것, P1-004M)** ‘쓰기마다 10초’는 한 번에 보낼 내용을 쓰기 시작할 때부터 flush가 끝날 때까지의 한도다. HTTP/2에서는 기한이 지나면 쓰는 중이 아니어도 서버가 그 stream의 reset을 요청한다. 두 protocol 모두 frame 쓰기가 끝나면 성공·실패에 관계없이 기한을 풀고, 다음 쓰기까지 서버의 30초 기한도 다시 걸지 않는다. HTTP/1.1은 handler 반환 뒤 서버가 쓰는 끝 chunk와 flush에 반환 때부터 별도 10초를 준다.

한계 14에는 HTTP/2의 흐름 제어가 빠져 있다. 다음을 더한다.

> **(2026-12-25에 더한 것, P1-004M)** 위의 ‘socket buffer가 찼을 때만’은 HTTP/1.1에서 쓰기가 막히는 예다. HTTP/2에서는 상대가 stream의 흐름 제어 창을 늘려 주지 않아도 쓰기가 막힐 수 있다. 10초는 handler가 쓰기와 flush에 건 한도다. reader가 사라진 때부터 세지 않는다. HTTP/2에서 END_STREAM을 붙인 빈 DATA는 창을 쓰지 않지만 연결 쓰기가 막히면 END_STREAM과 reset도 기다릴 수 있다. 현재 서버에는 HTTP/2 연결 쓰기 자체의 한도가 없다.

ADR-024 결정 2의 “event stream은 응답을 시작하면 쓰기마다 제 한도를 쓴다”는 그대로 맞는다. 그 문장은 바꾸지 않는다. 승인된 ADR의 변경은 조정 agent가 맡고 merge 때 소유자의 명시 승인을 받는다.

## 조정 agent의 실행 결과와 결정 (2026-12-25)

이 절은 조정 agent(Claude Code)가 썼다. 위의 절들은 구현자(Codex CLI)의 글이고 내용을 바꾸지 않았다. 여기의 실행은 작성자 쪽의 확인이고 독립 리뷰가 아니다.

**이 task가 생긴 까닭.** P1-004K(PR #56)의 독립 리뷰 2차에서 reviewer B가 그 변경 밖에서 이 결함을 찾아 실제 listener로 재현했고, 결함 자체는 medium으로 본다고 적었다(그 변경에 대한 지적은 아니다. main에도 같다). reviewer가 medium으로 본 실제 제품 결함을 backlog로 옮겨 P1 gate를 지나가지 않는다([ADR-038](../../../docs/adr/ADR-038.md) 결정 2의 조건 7, 결정 4). 그래서 등록만 하지 않고 지금 고친다. 같은 파일을 바꾸므로 P1-004K의 branch 위에 쌓았다. task 기록과 registry(BL-048의 그 줄, 아래 "아직 이 PR에 없는 것")는 P1-004K의 기록 commit이 들어온 뒤 이 PR 안에서 올린다.

**commit.** `c473578`(구현자의 첫 수정), `f55f7c7`(구현자의 후속 수정: HTTP/1.1의 끝맺음 기한) — 둘 다 구현자의 작업 파일을 내용 그대로 commit했다. `432f295`는 P1-004K의 head(`294843a`: 문서만 바뀐 commit)를 합친 것이다. 그 뒤의 commit이 ADR-019의 문장 둘과 이 절이다.

**리뷰 전에 조정 agent가 물은 것.** 첫 수정(`c473578`)을 commit한 뒤, 리뷰에 올리기 전에 구현자에게 물었다: frame마다 기한을 풀면, handler가 돌아간 뒤 응답을 끝내는 쓰기는 무엇이 끊는가. 구현자가 test로 HTTP/1.1에서 끝맺음 쓰기의 한도가 없어진 것을 재현했고(읽지 않는 상대에게 11초 뒤에도 쓰는 중) 고쳤다(위 "후속 확인" 절). HTTP/2에서 연결의 쓰기 자체가 막히면 stream의 끝(END_STREAM)과 reset도 그 뒤에서 기다린다는 것은 이 변경 전의 code에서도 같다고 구현자가 재현했다: 이 PR이 만든 것이 아니고 이 PR이 고치지도 않는다. (2026-12-25 고침, Codex CLI의 L2: 구현자가 test로 본 것은 handler가 돌아간 뒤에도 연결의 쓰기가 막혀 있어 끝맺음이 나가지 못하는 것이고, reset이 그 뒤에서 기다린다는 것은 표준 library의 source로 읽은 설명이다. reset되지 않는 것을 실제 연결에서 잰 것은 그 뒤의 두 reviewer다.) ADR-019 한계 14에 적었고 registry에 올린다.

**조정 agent의 실행**(loopback과 Docker가 되는 장비, macOS arm64, Go 1.27.5. 다른 검사와 리뷰가 함께 돌아 load average 24쯤이었다). 대상은 `432f295`의 code다(그 뒤의 commit은 문서만 바꾼다).

| 명령 | 결과 |
|---|---|
| `gofmt -l internal/controlplane` | 출력 없음 |
| `go vet ./internal/controlplane/... ./cmd/controlplane/...`, 같은 것에 `-tags integration` | 0, 0 |
| 새 test와 바뀐 test(`TestIdleEventStreamTLS`, `TestBlockedEventStreamTLS`, `TestEventWriteFailureClearsDeadline`, `TestWriteLimit…`, `TestHTTP1EventTermination`, `TestHTTP2EventTermination`) `-race -count=50` | ok (22.2초). `GOMAXPROCS=1`: ok (13.7초) |
| `go test -race -count=5 ./internal/controlplane/... ./cmd/controlplane/... ./internal/events/...` | ok (16.4초, 125.7초, 6.4초). `GOMAXPROCS=1`: ok (14.9초, 358.0초, 6.5초) |
| `make check` | 0 |
| `make test-integration`(일회용 PostgreSQL) | 0, package 25개 ok (`cmd/controlplane` 22.8초, `internal/controlplane` 249.4초, `internal/events` 7.4초, `internal/gateway` 31.6초, `internal/worker/configsync` 280.4초) |
| `git diff --check origin/main..HEAD` | 0 |

후속 수정 전의 `c473578`에서도 새 test 50회(두 설정)와 세 package의 race 5회(두 설정)는 통과했다. 그 실행은 후속 수정이 와서 `make check` 전에 멈췄고, 위 표는 그 뒤 처음부터 다시 돌린 것이다.

**실제 연결에서 본 것(조정 agent, 저장소 밖의 임시 test를 overlay로 끼워 한 번 돌렸다. 저장소에는 없다).** 실제 router의 stream handler를 실제 loopback TCP 위의 TLS로 띄우고(`httptest`의 TLS 서버, 쓰기 한도 1초, keepalive 2.5초, 서버 `WriteTimeout` 4초, 실제 시계) 조용한 stream을 11초 읽었다.

| | HTTP/1.1 | HTTP/2 |
|---|---|---|
| 이 head | 11초 동안 keepalive 4번, 끊기지 않음 | 11초 동안 keepalive 4번, 끊기지 않음 |
| `events.go`만 이 task 전(`294843a`)의 것으로 바꿈 | 11초 동안 keepalive 4번 | **1.00초에 reset**(`stream error: … INTERNAL_ERROR`), keepalive 0번 |

즉 결함은 실제 연결에서 쓰기 한도 시각에 나타나고, 이 수정 뒤에는 쓰기 한도(1초)와 서버의 쓰기 한도(4초)를 모두 넘겨도 stream이 산다. 한 번씩 돌린 것이고 실제 시계에 기댄다. 읽지 않는 상대를 끊는 쪽은 실제 socket에서 보지 않았다(socket buffer가 차야 쓰기가 막힌다): 그 약속은 구현자의 pipe 위 test가 붙든다. (2026-12-25 고침, Codex CLI의 L1: 괄호의 말은 HTTP/1.1의 것이다. HTTP/2에서는 stream의 흐름 제어 창이 다해도 쓰기가 막히고, 구현자의 `TestBlockedEventStreamTLS`가 그 경우를 본다.)

**ADR-019에 더한 문장.** 구현자가 제안한 문장을 바탕으로 조정 agent가 썼다. 결정 8의 첫 문단 끝과 한계 14의 끝에 날짜를 달아 더했고 앞의 글은 지우거나 고치지 않았다. 구현자의 제안과 다른 점: 결함이 어떻게 드러났는지(HTTP/1.1에서는 왜 드러나지 않았는지, 누가 어떻게 재현했는지, 실제 브라우저로 본 것은 아니라는 것)와 받지 않는 reader가 10초 뒤 끊기는 것이 protocol마다 어떤 꼴인지를 더 적었다. [ADR-024](../../../docs/adr/ADR-024.md) 결정 2의 문장("event stream은 응답을 시작하면 쓰기마다 제 한도를 쓴다")은 그대로 맞아 고치지 않았다.

**하지 않은 것.** 실제 브라우저(EventSource), Linux에서의 실행(CI가 돈다), 앞에 reverse proxy를 둔 경로, 실제 socket의 buffer와 재전송 한도, 부하에서의 분포. BL-048의 e2e(실제 TLS listener에서 HTTP/2로 36초 넘게 이어지고 끊었다 붙였을 때 `Last-Event-ID` 뒤부터 받는다)는 남는다.

**아직 이 PR에 없는 것(merge 전에 이 PR 안에서 넣는다).** P1-004M의 task 기록(`context/ACTIVE_TASKS.yaml`), BL-048의 구성원 `sse-over-https-http2-unverified`와의 연결과 그 줄의 지금 상태, registry에 올릴 것 — HTTP/2 연결의 쓰기 자체에 한도가 없다는 것(위), 구현자가 허용 경로 밖에서 본 것(`cmd/controlplane/browser_tls_test.go`의 `startBrowser`가 바로 난 bind 실패를 10초 기다린 뒤에야 알린다), P1-004K의 3차 리뷰가 이 task의 기록에 적으라고 한 것(`TestWriteLimitHandoff`의 event stream 경우는 이 task에서 바뀌었다: 10·25·40초의 기한을 기대하던 단언이 쓰기마다 푸는 순서를 기대한다), 독립 리뷰가 남기는 low —, 추적표와 HANDOFF·PROJECT_STATUS. `context/BACKLOG.yaml`은 P1-004K의 기록 commit도 고치므로 그것이 이 branch에 들어온 뒤에 쓴다.

**승인.** merge 전에 소유자의 명시 승인이 필요하다: 승인된 ADR-019의 글에 문장을 더한다(결정 8, 한계 14). 함께 바뀌는 것은 `internal/controlplane/events.go`의 쓰기 기한을 거는 때와 푸는 때다. 계약(`/v1/events`의 형식과 상태 code), 인증·세션, migration, 의존성은 바뀌지 않는다. 이 PR은 P1-004K(PR #56) 위에 쌓여 있어 그 PR이 먼저 main에 들어가야 한다.

## 독립 리뷰 1차와 그 뒤에 바꾼 것 (2026-12-25)

이 절도 조정 agent(Claude Code)가 썼다. reviewer의 판정과 등급은 reviewer가 낸 그대로 옮겼다.

**누가 무엇을 읽었나.** 구현은 Codex CLI가 했다(`c473578`, `f55f7c7`). 그 범위의 첫 reviewer와 둘째 reviewer는 구현자의 문맥을 받지 않은 새 문맥의 Claude Code subagent 둘이다(reviewer A, reviewer B. model은 `claude-fable-5-2`: 조정 agent가 그 실행 기록의 model 칸에서 읽었다). 둘 다 `294843a..37636b8`을 읽었다. 조정 agent가 쓴 범위(`37636b8`의 ADR-019 문장과 이 문서의 조정 agent 절, 그리고 이 절과 그 뒤의 기록 commit)는 [ADR-027](../../../docs/adr/ADR-027.md) 적용 세부 1에 따라 다른 provider(Codex CLI)가 첫 reviewer여야 한다: **그 리뷰는 아직 하지 않았다.** 기록 commit까지 들어간 마지막 head에서 한다.

| 회차 | commit | reviewer A | reviewer B |
|---|---|---|---|
| 1차 | `37636b8` | PASS — high·medium 없음, low 4(L1–L4) | PASS — high·medium 없음, low 4(L1–L4) |
| 2차 (바뀐 범위) | `e4a7fe8` | PASS — L1·L3 닫힘, L2·L4는 registry 등록이 남아 열림(low), 새 low 1(N1) | PASS — L1·L3·L4 닫힘, L2는 registry 등록이 남아 열림(low), 새 low 2(N1, N2) |

두 reviewer 모두 변형을 저장소 밖에서 직접 넣어 표의 test가 잡는 것을 보았고(A 여덟, B 열), loopback의 실제 TLS 연결에서 제품의 한도 그대로(쓰기 10초, keepalive 15초, 서버 30초) 50초를 읽었다: 이 head는 두 protocol 모두 keepalive가 15·30·45초에 오고 끊기지 않았고, `events.go`만 이 task 전의 것으로 바꾸면 HTTP/2가 10.00초(A), 10.01초(B)에 reset됐다.

**지적과 처분.** 두 reviewer의 번호는 따로 매긴 것이다.

| 지적 | 등급 | 처분 |
|---|---|---|
| A L1, B L1 — 결정 8에 더한 문장("받지 않는 reader가 10초 뒤 끊기는 것은 그대로다")이 HTTP/2에서 연결의 쓰기 자체가 막힌 경우에는 code보다 세다. 한계 14가 그 결과를 적지 않았다 | low, low | 이 절의 commit에서 고쳤다(두 reviewer의 확인을 기다린다): 결정 8의 그 문장이 한계 14를 가리키고, 한계 14가 두 reviewer가 잰 결과(끊기지 않는다, handler가 자리를 쥔다, hub를 닫아도 끝나지 않는다, 연결이 닫혀야 끝난다)와 결정 8의 어느 문장이 그 경우에 성립하지 않는지를 적는다 |
| B L2, A의 "등록할 것" 3 — HTTP/2 연결의 쓰기에 한도가 없다(이 변경 전부터, 나빠지지 않음) | low | registry에 올린다(기록 commit). 고칠 때 `TestHTTP2EventTermination`이 지금의 동작(65초 뒤에도 쓰는 중)을 단언하고 있어 함께 바뀌어야 한다는 것도 그 줄에 적는다 |
| A L2 — HTTP/1.1의 끝 chunk에 거는 10초가 종료 유예 10초와 같아, 끝 chunk를 쓸 수 없는 좁은 경우에 graceful shutdown이 유예를 다 쓰고 오류를 돌려준다(이 task 전에는 앞 frame의 기한이 먼저 끝났다). 가상 시계의 test 틀에서 재현, 실제 socket에서는 재현하지 않음 | low | 한계 14에 한 문장으로 적었고 registry에 올린다(기록 commit) |
| A L3, B L4 — "HTTP/1.1에서는 드러나지 않았으나"가 세다: 마지막 쓰기 10초 뒤에 끝나는 HTTP/1.1 stream은 이 task 전에는 깨끗이 끝나지 못했다(A가 실제 TLS 연결에서 `tls: bad record MAC`과 연결이 재사용되지 않는 것을 보았다). 이 수정으로 받는 쪽이 보는 끝이 바뀐다(좋아지는 쪽) | low, low | 이 절의 commit에서 그 문장을 고쳤다(확인을 기다린다) |
| A L4 — HTTP/2의 받지 않는 reader를 보는 test는 흐름 제어 창이 다한 경우뿐이고, `TestHTTP2EventTermination`은 손으로 만든 서버에서 한도 없는 동작을 못박는다 | low | registry에 올린다(HTTP/2 연결 쓰기 한도의 줄과 함께) |
| B L3 — test의 `state` 칸을 서버 goroutine이 쓰고 test가 실패 문구에서 읽는다: 단언이 실패할 때만 race 보고가 덧붙는다 | low | 구현자(Codex CLI)가 고쳤다: 이 절의 앞 commit(test 파일만. 조정 agent가 내용을 바꾸지 않고 commit했다). 확인을 기다린다 |

이 절의 commit에서 [ADR-019](../../../docs/adr/ADR-019.md)에 바꾼 것은 이 task가 2026-12-25에 더한 문장 안이다(`37636b8`에서 더했고 아직 승인되지 않은 글). 그 앞의 승인된 글은 지우거나 고치지 않았다: `294843a`의 두 줄은 지금 두 줄의 앞머리와 글자까지 같다.

**조정 agent의 실행 (1차 리뷰 뒤).** 대상은 test 파일을 고친 commit `68e8304`의 code다(이 절의 commit은 문서만 바꾼다). 같은 장비(macOS arm64, Go 1.27.5), 다른 작업이 함께 돌아 load average 23–36이었다. 작성자 쪽의 확인이고 독립 리뷰가 아니다.

| 명령 | 결과 |
|---|---|
| `gofmt -l internal/controlplane` | 출력 없음 |
| `go vet ./internal/controlplane/... ./cmd/controlplane/...`, 같은 것에 `-tags integration` | 0, 0 |
| 새 test와 바뀐 test(위 표와 같은 pattern) `-race -count=50` | ok (14.0초). `GOMAXPROCS=1`: ok (10.9초) |
| `go test -race -count=5 ./internal/controlplane/... ./cmd/controlplane/... ./internal/events/...` | ok (18.3초, 173.2초, 7.2초) |
| `make check` | 0 |

`make test-integration`은 이 commit에서 다시 돌리지 않았다(바뀐 것은 test 파일의 칸 하나의 형이고 `-tags integration`의 vet이 통과한다. CI가 돈다). 구현자가 적은 것(단언 하나를 일부러 뒤집어 실패시키면 race 보고 없이 그 실패만 나온다)은 조정 agent가 다시 해 보지 않았다.

**Claude Code가 쓴 범위의 첫 reviewer (Codex CLI, `e4a7fe8`).** 위에서 "아직 하지 않았다"고 적은 리뷰다. Codex CLI v0.179.0(model `gpt-6.3-astra`, reasoning effort high: 실행 log의 머리에서 조정 agent가 읽었다)이 `37636b8`과 `e4a7fe8`의 ADR-019 문장과 이 문서의 조정 agent 절을 읽었다. 판정은 **FAIL**: medium 2, low 2. 덧붙이기만 했는지(`294843a`의 두 줄이 지금 두 줄의 앞머리와 같은지)는 통과로 적었고, 소유자의 명시 승인이 필요하다는 것에 동의했다.

| 지적 | 등급 | 처분 (이 절의 commit. 그 reviewer의 확인을 기다린다) |
|---|---|---|
| Codex M1 — 한계 14의 HTTP/2 예외는 결정 8의 두 문장만이 아니라 결정 7("시작된 쓰기는 10초 안에 끝나거나 끊긴다")과 한계 5("25초쯤")에도 닿는데 적지 않았다 | medium | 한계 14에 적었다: 그 둘도 그 경우에는 성립하지 않는다는 것, 걸려 있는 것은 허락받고 시작한 한 묶음이지 끝난 세션으로 시작한 새 묶음이 아니라는 것, 늦어지는 상한은 정해져 있지 않고 재지 않았다는 것 |
| Codex M2 — "event를 잃지는 않고 늦는다", "잃는 event는 없다"가 보존 범위의 조건 없이 적혀 있다 | medium | 두 곳 모두 고쳤다: 들고 온 자리가 최근 1000개 안이면 그 뒤부터 받고, 벗어나면 `resync`로 상태를 다시 읽는다(결정 3·6, 한계 3·16). 저장된 상태를 잃지 않는다는 것과 event가 모두 전달된다는 것을 갈라 적었다 |
| Codex L1 — 이 문서의 "socket buffer가 차야 쓰기가 막힌다"는 HTTP/1.1의 말이다 | low | 그 문장에 날짜를 달아 덧붙였다 |
| Codex L2 — 구현자가 "reset도 기다린다"를 재현했다고 적은 것은 실험이 보인 것보다 넓다 | low | 그 문장에 날짜를 달아 덧붙였다 |
| reviewer A의 N1, reviewer B의 N2 — "(브라우저는 읽는다)"는 이 task에서 잰 것이 아니다 | low, low | 한계 14의 그 괄호를 고쳤다 |
| reviewer B의 N1 — TLS에서는 닫는 알림에 5초까지 더 걸려, 끝 chunk의 기한이 유예보다 짧아도 유예를 다 쓴다(가상 시계의 test 틀) | low | 한계 14에 한 문장으로 적었고 registry의 그 줄에 싣는다(기록 commit) |

reviewer A는 2차에서 한계 14의 두 구절을 실제 loopback TLS 연결에서 더 쟀다고 적었다(걸려 있는 9초 동안 세션 확인이 더 일어나지 않았다, 서버의 `Close`가 바로 끝냈다). reviewer B는 고치기 전의 test 파일에서는 실패하는 단언에 race 보고가 붙고 고친 파일에서는 붙지 않는 것을 다시 보았다고 적었다(L3을 닫았다). 이 절의 commit은 문서만 바꾼다: 돌린 것은 `validate_bundle.py`, `make docs-check`, `git diff --check`다.

**원인 기록 — ADR-019에 더한 문장의 세 번째 수정 앞에 (2026-12-25, ADR-035 결정 7).** 조정 agent가 한계 14와 결정 8에 더한 문장은 두 번 고쳤고(`e4a7fe8`, `48db511`) 세 번째 수정이 필요하다: Codex CLI가 `48db511`에서 M1을 "일부 열림"으로 두었고(같은 자리를 reviewer B가 low N3으로 적었다), 판정은 FAIL이다. 남은 것은 "끝난 세션으로 새 묶음이 시작되는 것은 아니다"라는 문장이다. `internal/controlplane/events.go`의 그 확인은 마지막 좋은 확인이 시작된 지 15초가 지났을 때만 일어난다(`time.Since(checked) >= h.keepalive`). 그 15초 안에는 세션이 끝난 뒤에도 다음 묶음이 시작될 수 있고, 그것은 결정 7과 한계 5가 이미 적은 것이다. 문장이 code보다 셌다.

왜 세 번인가. (1) 고칠 때마다 조정 agent가 reviewer가 청한 구분을 새 단언으로 적었고, 그 단언을 code의 조건문에 줄 단위로 대지 않았다: 1차에서는 "HTTP/2에서도 10초 뒤 끊긴다"를, 2차에서는 "잃는 event는 없다"와 "새 묶음이 시작되는 것은 아니다"를 reviewer의 측정과 자기 요약에서 썼다. (2) 승인된 글(결정 7, 한계 3·5·16)이 이미 조건을 달아 적은 것을 다시 말하면서 그 조건을 뺐다. 이번 수정부터의 방법: 더하는 문장마다 그것을 정하는 code의 줄을 읽고 조건을 그대로 옮긴다, 승인된 글이 이미 적은 규칙은 다시 말하지 않고 그 자리를 가리킨다, reviewer가 청한 것보다 넓은 단언을 더하지 않는다. 구조를 다시 본 결과: 제품 code와 test는 이 지적들과 무관하다(세 reviewer 모두 code의 결함을 들지 않았다). 바뀌는 것은 문장뿐이다.

**세 번째 수정 (위 원인 기록 다음 commit).** `48db511`을 본 세 판정: Codex CLI **FAIL** — M2, L1, L2는 닫았고 M1은 일부 열림(medium), 새 지적 없음, 덧붙이기만 했는지는 다시 통과. reviewer A PASS — N1을 닫았고 새 low N2. reviewer B PASS — N1, N2를 닫았고 새 low N3.

| 지적 | 등급 | 처분 (그 reviewer의 확인을 기다린다) |
|---|---|---|
| Codex M1의 남은 부분, reviewer B의 N3 — "끝난 세션으로 새 묶음이 시작되는 것은 아니다"가 code보다 세다: 다시 확인하는 것은 마지막 좋은 확인이 시작된 지 15초가 지났을 때뿐이다 | medium, low (medium이 따른다) | 한계 14의 그 문장을 지우고 code의 조건대로 적었다(`events.go`의 `time.Since(checked) >= h.keepalive`): 15초가 지났으면 다음 묶음 앞에서 다시 확인하고, 그 15초 안에는 세션이 끝난 뒤에도 새 쓰기가 시작될 수 있다(결정 7, 한계 5). 위 표의 Codex M1 줄의 처분 가운데 "끝난 세션으로 시작한 새 묶음이 아니라는 것"은 이 문장으로 바뀌었다 |
| reviewer A의 N2 — "10초를 줄이는 것만으로는 TLS에서 충분하지 않다"가 돌린 것보다 넓다: 같은 틀에서 4초와 3초는 유예 안에 끝났다 | low | 그 구절을 "그 기한에 닫는 알림의 5초까지를 더한 것이 유예 안에 들어야 한다"로 고치고 4초와 3초의 결과를 적었다 |

reviewer A는 이번에 더 쟀다고 적었다(실제 loopback TLS, HTTP/2, 쓰기 한도 3초): 7초 걸려 있다가 client가 다시 읽으니 보내던 frame의 나머지가 닿고 그다음 reset이 왔으며 묶음의 나머지는 오지 않았다. 이 commit은 문서만 바꾼다: 돌린 것은 `validate_bundle.py`와 `git diff --check`다.
