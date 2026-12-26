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

## 독립 리뷰의 마지막 회차와 기록의 commit (2026-12-25)

이 절은 기록 agent가 썼다(조정 agent가 맡긴 새 문맥의 Claude다. 독립 reviewer가 아니고, 구현도 ADR의 글도 쓰지 않았다). 위의 절들은 구현자(Codex CLI)와 조정 agent의 글이고 고치지 않았다. reviewer의 판정과 등급은 세 reviewer의 회차마다의 보고서 열하나를 직접 읽고 낸 그대로 옮겼다: 보고서의 원문은 저장소에 없다(조정 agent의 작업 directory에 있다). 이 절의 commit은 제품 code, test, ADR을 건드리지 않는다.

### 리뷰 (장부의 4차)

세 reviewer가 `3c7a872`를 읽었다(범위 `48db511..3c7a872`: 문서만 바꾼 commit 둘). 위 "세 번째 수정"의 표가 "그 reviewer의 확인을 기다린다"고 적은 처분의 답이다.

| reviewer | 판정 | 닫은 것 | 열어 둔 것 | 새 지적 |
|---|---|---|---|---|
| Codex CLI (조정 agent가 쓴 범위의 첫 reviewer. 그 reviewer의 셋째 보고) | **PASS** | M1(medium): 가르는 문장이 `internal/controlplane/events.go`의 조건부 확인과 맞고 결정 7과 한계 5를 지킨다고 적었다 | 없다 | 없다("어느 등급의 새 지적도 없다") |
| Claude reviewer A (새 문맥) | **PASS** | N2(low) | L2, L4(low): "뒤의 기록 commit의 registry 등록을 기다려 열려 있다. 막지 않는다" | 없다 |
| Claude reviewer B (새 문맥) | **PASS** | N3(low) | L2(low): "기록 commit이 등록할 때까지 low의 backlog 항목으로 열려 있다" | 없다 |

- Codex CLI가 세 회차에 되풀이해 적은 것: 덧붙이기만 했다는 요구는 통과다. ADR에 더한 글에는 소유자의 명시 승인이 여전히 필요하다. AT-023은 PARTIAL로 남는다. 구현(Codex가 쓴 code)을 독립으로 리뷰하거나 승인한 것이 아니다.
- reviewer A와 B가 읽은 때에는 `3c7a872`의 CI가 끝나지 않았다. 그 뒤 job 다섯이 성공으로 끝났다(run 51645427875. 기록 agent가 2026-12-24T21:32Z(2026-12-25 06:32 +09:00)에 `gh pr checks 59`로 읽은 것: linux amd64의 go·web·docs, integration, e2e, compose와 macos arm64의 go가 모두 pass였고 그때 PR의 head는 `3c7a872`였다).
- 위 절들의 표가 "확인을 기다린다"고 적은 처분은 그 회차 전의 글이다. 지금의 처분은 [장부](review_findings.json)에 있다: 고친 것은 모두 낸 reviewer가 닫았다.
- **P1-004K의 리뷰에서 reviewer B가 낸 O1(medium: 이 task가 고친 결함)은 이 리뷰가 닫은 것이 아니다.** 이 PR의 보고서 가운데 O1을 닫는다고 적은 것은 없다(이 PR의 reviewer B는 1차의 등록할 목록에 "결함을 여기서 찾아 고쳤다"고 적었다: 닫는다는 말이 아니다. 이 PR의 reviewer B가 P1-004K의 reviewer B와 같은 실행인지는 기록 agent가 알지 못한다). 그 지적은 `context/evidence/P1-004K/review_findings.json`에 있고, 닫는 것은 고친 것을 본 그 reviewer다.

### 합친 것

base branch(`agent/P1-004K-1`, `179def3`: `main` 61699d7을 담고 있다)를 merge commit으로 합쳤다(`92456af`. 부모는 `3c7a872`와 `179def3`). 충돌은 없었다. 합친 바로 뒤의 두 registry 검사는 걸린 것 0이었고 그 출력은 그때 `context/evidence/P1-004K/`에 둔 것과 byte까지 같았다.

### 남은 것과 간 곳

조정 agent가 건넨 목록(reviewer A의 L2·L4, reviewer B의 L2, reviewer B의 N1의 닫는 알림의 내용, `startBrowser`의 10초, `TestWriteLimitHandoff`의 적어 둠, HTTP/2 연결의 쓰기에 한도가 없다는 것)을 보고서에 대어 보았다. 보고서가 열어 둔 것은 low 셋이고 그 목록과 같다: "HTTP/2 연결의 쓰기에 한도가 없다는 것"은 reviewer B의 L2와 같은 것이어서 한 줄이다. 더 찾은 것은 없다(나머지 지적 열넷은 낸 reviewer가 닫았다).

| 무엇 | 낸 쪽과 등급 | 간 곳 | 까닭 |
|---|---|---|---|
| HTTP/2 연결의 쓰기 자체에 한도가 없다: 연결(socket)을 읽지 않는 reader가 쓰기 한도 뒤에도 끊기지 않고 연결이 닫혀야 끝난다 | reviewer B의 L2(low). reviewer A가 "등록할 것"의 셋째로 적은 같은 한계(제품의 한계로서 low) | 새 항목의 첫 줄 | 고치지 않은 low는 merge 전에 registry의 줄로 등록한다(ADR-036 적용 세부 5). 한계 14의 덧붙임이 "backlog에 적는다"고 적은 것이다 |
| 그 경우에 실패하는 test가 없고, `TestHTTP2EventTermination`이 한도 없는 동작을 손으로 만든 서버에서 못박는다 | reviewer A의 L4(low) | 새 항목의 둘째 줄 | 같다. reviewer가 위의 항목과 함께 적으라고 했다 |
| HTTP/1.1의 끝 chunk의 기한(10초)과 종료 유예(10초)가 겹치는 좁은 경우 | reviewer A의 L2(low). reviewer B가 2차에 재어 low로 적었다 | 새 항목의 셋째 줄 | 같다. reviewer B의 N1(low, 그 reviewer가 3차에 닫았다)이 "registry의 줄에 실으라"고 적은 TLS의 닫는 알림의 내용과 두 reviewer가 잰 경계(6초·5초는 유예를 다 쓰고 4초·3초는 안에 끝난다)를 그 줄이 싣는다 |
| test helper `startBrowser`(cmd/controlplane/browser_tls_test.go)가 바로 난 bind 실패를 10초 뒤에야 알린다 | 구현자가 경로 밖에서 본 것. 두 reviewer가 등록할 것으로 적었다. 등급을 매긴 지적이 아니다 | BL-109의 줄(줄 46 → 47. `severity`는 적지 않았다) | main에도 같은 code가 있어 오늘 고칠 수 있다: 오늘 시작할 수 있는 줄은 기다리는 항목에 두지 않는다(registry 규칙 3, ADR-036 적용 세부 4·12). 그 module(cmd/controlplane의 test)을 다루는 READY인 항목이 BL-109다 |
| `TestWriteLimitHandoff`의 event stream 단언이 이 task에서 바뀌었다는 적어 둠 | 조정 agent의 절과 두 reviewer의 등록할 목록. P1-004K의 리뷰의 reviewer B R3-L1이 청한 것 | task P1-004M의 `acceptance_result`의 (3) | 지적이 아니라 기록에 적을 것이다. R3-L1의 줄(BL-275)은 고치지 않았다: 아래 "merge 뒤의 기록이 할 일" |
| reviewer B의 O1의 항목(BL-276), BL-048의 재생 e2e와 브라우저의 검증 | — | 고치지 않았다 | 항목은 task가 DONE이 되는 변경에서만 닫는다(registry 규칙 3, ADR-036 적용 세부 2). e2e의 구절은 BL-048이 실은 것이고 지금 BL-275에서 기다린다: 더한 것이 없다 |
| `docs/TRACEABILITY.csv` | 두 reviewer의 등록할 목록(POL-023 / AT-023은 PARTIAL로 남는다) | 고치지 않았다 | 정책마다 한 행이고 task의 행이 없다. POL-023의 행은 PARTIAL 그대로다 |

**새 항목을 만든 까닭과 그 칸들.** 있는 항목에 둘 수 없었다: 그 module을 다루는 열린 항목 가운데 BL-109(task P1-004K)와 BL-048(task P1-001G)은 READY여서 오늘 시작할 수 없는 줄을 싣지 못한다(P1-004K의 기록에서 READY인 항목에 그런 줄을 둔 것이 Codex CLI의 medium이었다). BL-276은 reviewer가 medium으로 낸 것 하나의 항목이어서 low의 줄을 묶지 않는다(registry 규칙 9). BL-275는 task P1-004K가 남긴 것의, BL-277은 task P1-004N의 항목이다. 새 항목의 칸: BLOCKED(막는 것 하나: PR #59가 main에 들어가는 것. 세 줄이 고치거나 더하라고 적는 code, test, ADR-019의 덧붙임이 그 PR에만 있다), `merge`(ADR-019의 글에 문장을 더하고 browser listener의 서버 설정을 고친다), Low, 목표 P2, task 없음. 세 줄 모두 `severity` low이고 medium과 묶지 않았다. 승인된 값(쓰기 10초, 종료 유예 10초)을 바꾸는 것은 범위에서 뺐다: 그래야 한다고 나오면 소유자에게 묻는 항목으로 따로 올린다(ADR-036 적용 세부 3). Codex CLI의 M1(medium)은 ADR-019의 글에 대한 지적이고 그 reviewer가 닫았다: 이 항목에 묶이지 않았다.

**BL-109에서 건드린 것.** 마지막에 줄 하나, `note` 끝의 날짜 단 문장, `authorization_reading`의 세 칸의 끝에 날짜 단 다시 읽기(ADR-036 적용 세부 12). `approval_reason`, 상태, 수용 기준, 다른 줄은 그대로다.

### 이 branch에서 매긴 id를 적은 자리

새 항목의 id `BL-278`은 **이 branch에서 매긴 번호**다(합친 base의 마지막 번호 BL-277의 다음). 번호는 조정 agent가 merge 순서로 주므로(소유자 지시 37 §3) PR #59가 main에 들어가는 차례에 다시 매겨질 수 있다. (2026-12-26: PR #59가 main에 들어와(`c57fd0f`) 이 번호는 굳었다. 다시 매기지 않는다. 아래 표는 PR #59의 마지막 commit `92d2210`까지의 자리다: 그 뒤의 branch의 기록이 이 번호를 적은 자리는 싣지 않는다.) 적은 자리는 아래가 전부다(`grep -rno`로 저장소 전체에서 세었다. `.git` 제외. 수는 나온 횟수다).

| 파일 | 횟수 | 자리 |
|---|---|---|
| `context/BACKLOG.yaml` | 1 | 그 항목의 `id` |
| `context/audits/2026-12-23_BACKLOG_AUDIT.md` | 2 | 승인 표("개발은 시작할 수 있고 merge에 명시 승인이 필요한 것")의 마지막 행, 전체 표의 마지막 행 |
| `context/evidence/P1-004M/review_findings.json` | 9 | `note`의 하나, 등록한 지적 셋의 `disposition.item`, reviewer B의 N1의 `disposition.fixed_where`의 하나, 관찰 넷의 `disposition.what`. 장부를 만든 script의 상수 하나에서 나왔다 |
| 이 문서 | 6 | 이 절의 첫 문장, 아래 "돌린 검사와 둔 출력"의 표의 한 칸, "merge의 차례의 준비 (2026-12-26)"의 넷("고친 low 다섯"의 R5-L1의 행, "수와 번호"의 둘, "바꾼 파일"의 registry의 행). (2026-12-26 고침, Codex CLI가 `92d2210`의 확인 리뷰에서 낸 L2: 앞의 글은 횟수 2와 처음의 두 자리였다. `92d2210`이 넷을 더하고 이 행을 고치지 않았다. 6은 `92d2210`의 횟수이고 이 고침을 실은 commit에서도 6이다: 이 고침과 끝의 "merge 뒤의 기록 (2026-12-26)"은 그 번호를 글자로 적지 않았다. `grep -o`로 센 것이다) |
| `context/evidence/P1-004M/registry_rules_check.txt` | 1 | 검사의 출력이다(R26이 읽기를 찍는 줄): 고치지 않고 다시 낸다 |

적지 않은 곳: `context/ACTIVE_TASKS.yaml`, `context/HANDOFF.md`, `context/PROJECT_STATUS.md`, registry의 `incremental_checks`와 항목들의 `note`·`dependencies`의 글, 감사 보고서의 글(표의 행 말고), `context/evidence/P1-004M/conservation_check.txt`, commit message. 그 자리들은 "새 항목 하나", "이 기록이 더한 새 항목"처럼 적는다. task P1-004M의 `backlog_ids`는 BL-276 그대로다(새 항목은 그 task의 일이 아니다). PR #59의 본문은 저장소 밖이다(조정 agent).

번호를 옮길 때 지킬 것: 그 항목은 registry의 끝에 있다(규칙 검사 R01이 id가 순서대로 이어지는지를 본다). 감사 보고서의 두 표의 행과 장부의 상수를 함께 옮기고 두 검사의 출력을 다시 낸다. 번호만 옮기면 함께 바뀌는 수는 없다.

### 수

| | base를 합친 것 (`92456af`) | 이 기록 |
|---|---|---|
| 항목 | 277 | 278 |
| 열린 것 | 232 | 233 |
| BLOCKED | 25 | 26 |
| 열린 Low | 90 | 91 |
| 열린 `merge` | 68 | 69 |
| 목표 P2 | 107 | 108 |
| 묶인 줄 | 1396 | 1400 (새 항목의 셋, BL-109의 하나) |
| BL-109의 줄 | 46 | 47 |

그대로인 것: READY 26, PARTIALLY_IMPLEMENTED 4, SCHEDULED 74, NEEDS_APPROVAL 103, 닫힌 것(VERIFIED_DONE 18, DUPLICATE 4, SUPERSEDED 6, ACCEPTED_LIMITATION 16, REJECTED 1), 열린 Critical 2·High 42·Medium 90·Enhancement 8, 열린 `decision` 103·`no` 61, 목표 P1 51, 개발 task를 가리키는 열린 항목 46과 그 task 26, task 66(DONE 40, TODO 21, IN_PROGRESS 2, IN_REVIEW 2, BLOCKED 1). 감사 보고서의 통계 표와 수의 문장, 인계의 두 문장, 상태 파일의 새 줄을 이 수로 맞췄다(규칙 검사 R15가 견준다).

### 장부

[`review_findings.json`](review_findings.json). 꼴은 `context/evidence/P1-004K/review_findings.json`과 같고 끝에 `totals`를 더했다. 회차 넷, 지적 17, 번호 없는 관찰 10.

| | 지적 | medium | low | 낸 reviewer가 닫은 것 | 줄로 등록한 것 (열려 있다) | 고쳤다고 적고 확인을 기다리는 것 |
|---|---|---|---|---|---|---|
| Claude reviewer A | 6 (L1–L4, N1, N2) | 0 | 6 | 4 (L1, L3: 2차. N1: 3차. N2: 4차) | 2 (L2, L4) | 0 |
| Claude reviewer B | 7 (L1–L4, N1–N3) | 0 | 7 | 6 (L1, L3, L4: 2차. N1, N2: 3차. N3: 4차) | 1 (L2) | 0 |
| Codex CLI | 4 (M1, M2, L1, L2) | 2 | 2 | 4 (M2, L1, L2: 3차. M1: 4차) | 0 | 0 |
| 합 | 17 | 2 | 15 | 14 | 3 | 0 |

회차의 번호는 장부 안의 순서다: 1차 `37636b8`(A PASS, B PASS), 2차 `e4a7fe8`(A PASS, B PASS, Codex CLI FAIL: 그 reviewer의 첫 보고), 3차 `48db511`(A PASS, B PASS, Codex CLI FAIL), 4차 `3c7a872`(셋 다 PASS). **등록은 지적을 닫지 않는다**: 등록한 셋은 낸 reviewer가 그 등록을 본 것이 아니다(이 기록의 commit은 어느 reviewer도 읽지 않았다).

### commit 범위마다의 리뷰 기록

[ADR-027](../../../docs/adr/ADR-027.md) 적용 세부 7이 구하는 기록이다. reviewer의 도구와 model은 위 절들이 조정 agent의 읽기로 적은 값이다: 기록 agent가 확인한 것이 아니다.

| 범위 | 쓴 것 | 첫 reviewer (도구와 model) | 둘째 reviewer | 읽은 commit과 판정 |
|---|---|---|---|---|
| `c473578`, `f55f7c7`, `68e8304` (code와 test, 이 문서의 구현자 절) | Codex CLI | Claude Code의 새 문맥 subagent, 자리 A(model `claude-fable-5-2`) | Claude Code의 새 문맥 subagent, 자리 B(model `claude-fable-5-2`. A와 다른 실행이다) | A: `37636b8` PASS, `e4a7fe8` PASS, `48db511` PASS, `3c7a872` PASS. B: 같은 네 commit에서 PASS 넷. `68e8304`는 2차부터의 범위다 |
| `37636b8`, `e4a7fe8`, `48db511`, `3e8b177`, `3c7a872` (ADR-019 결정 8과 한계 14에 더한 글, 이 문서의 조정 agent 절) | 조정 agent(Claude Code) | Codex CLI v0.179.0(model `gpt-6.3-astra`, reasoning effort high) | 위의 Claude 자리 A와 B(작성자와 같은 공급자다: reviewer A가 그 범위에서는 새 문맥의 자리만 채운다고 적었다) | Codex CLI: `e4a7fe8` FAIL(medium 2, low 2), `48db511` FAIL(medium 하나가 일부 열림), `3c7a872` PASS. A와 B: 위의 네 회차의 PASS |
| `432f295` (P1-004K의 head `294843a`를 합친 것) | 조정 agent | — | — | 1차의 범위(`294843a..37636b8`) 안이다 |
| `92456af` (base branch `179def3`을 합친 것), 이 절의 기록 commit, 그 뒤의 소유자 지시 36의 기록 commit | 기록 agent(새 문맥의 Claude) | 읽은 reviewer가 없다(Claude가 쓴 범위다: 첫 reviewer는 다른 공급자여야 한다. ADR-027 적용 세부 1) | 읽은 reviewer가 없다 | 판정이 없다 |

### 승인

소유자의 명시 승인이 필요하고 **아직 요청하지 않았다. 받은 승인은 없다.** 이 branch가 base에 더한 것(`git diff origin/agent/P1-004K-1...HEAD`)을 AGENTS.md "조건을 채워도 명시 승인이 필요한 변경"의 목록에 대어 읽었다(기록 agent의 읽기다. 요청은 조정 agent가 한다).

| diff의 파일 | 목록에 대어 읽은 것 |
|---|---|
| `docs/adr/ADR-019.md` (106행, 145행) | **승인을 구한다.** 승인된 ADR의 글에 "(2026-12-25에 더한 것, P1-004M)"으로 더한 것이다(결정 8의 첫 문단 끝, 한계 14의 끝). 앞의 승인된 글은 그대로다. 더한 글이 적는 것: 쓰기마다 10초가 무엇의 한도인가, 한 번의 쓰기가 끝나면 기한을 푼다는 것, HTTP/1.1의 끝 chunk의 기한, HTTP/2에서 연결의 쓰기가 막힌 경우에 결정 8의 두 문장과 결정 7의 "시작된 쓰기는 10초 안에 끝나거나 끊긴다", 한계 5의 "25초쯤"이 성립하지 않는다는 것, 끝 chunk의 기한과 종료 유예가 겹치는 경우. 값은 바꾸지 않았다. Codex CLI는 승인된 운영상의 약속을, 그 가운데 세션에 관한 한도를 한정하는 변경이어서 명시 승인이 맞다고 적었다 |
| `internal/controlplane/events.go` | **승인을 구한다(무거운 쪽으로 넣었다).** event stream의 쓰기 기한을 거는 때와 푸는 때, HTTP/1.1의 끝 chunk에 따로 거는 기한. 인증, 세션, 권한의 줄은 바뀌지 않았다(diff로 확인한 것이다: `git diff origin/main...HEAD -- internal/controlplane/events.go`의 더한 13줄과 뺀 2줄은 쓰기 기한을 걸고 푸는 줄과 주석이다. 2026-12-26 고침, Codex CLI의 R4-L3: 앞의 글은 "세 reviewer가 그렇게 적었다"였다. 세 reviewer가 함께 그렇게 적은 것으로 둘 근거가 없다: Codex CLI는 자기의 보고서 셋에 그 말이 없다고 적었다). 세션이 끝난 stream이 언제 끝나는가에 닿는 동작이고 위 "승인"이 ADR의 글과 함께 든 것이다 |
| `internal/controlplane/events_tls_test.go`, `internal/controlplane/write_limit_test.go` | 해당하지 않는다고 읽었다. test 파일이다(앞의 것이 test 안에서 일회용 인증서를 만든다: 제품의 인증서 처리가 아니다) |
| `context/evidence/P1-004M/`, 이 기록의 `context/` 파일(registry, task 기록, 감사 보고, 인계, 상태, 소유자 지시 36의 원문 기록) | 해당하지 않는다고 읽었다. 기록이다 |

diff에 없는 것: db/migrations, 계약(api/), 의존성(go.mod, go.sum), .github/workflows, 검증 script와 Makefile, policies/, prompts/, 지침 문서(AGENTS.md, CLAUDE.md, GEMINI.md), 운영 배포. 새 항목의 승인 구분 `merge`는 그 항목을 하는 뒤의 PR의 것이고 이 PR이 구하는 승인이 아니다. 요청이 함께 알려야 할 것: PR #56이 먼저라는 순서, 고치지 않고 등록한 low 셋, reviewer B의 O1(medium)은 그 reviewer의 확인으로 닫힌다는 것.

### merge 뒤의 기록이 할 일

지금 하지 않았고, task P1-004M이 DONE이 되는 변경(merge와 main의 확인 뒤)이 한다(ADR-036 적용 세부 2).

1. BL-276을 VERIFIED_DONE으로 고치고 `related_pr`, `related_commit`, `verification_evidence`를 채운다. 그 항목은 reviewer B의 O1(medium)의 것이다: 닫는 것은 고친 것을 본 그 reviewer이고, P1-004K의 장부의 O1의 처분도 그때 고친다.
2. BL-275의 `reviewer B R3-L1`의 줄과 수용 기준 (6): 이 task가 `TestWriteLimitHandoff`의 단언을 바꾸어 채웠다고 본다. 줄을 닫는 것은 낸 reviewer다.
3. BL-275의 수용 기준 (7)(TLS로 뜬 Control Plane에 대한 재생 e2e의 구절)을 BL-048로 돌려보낸다.
4. 이 기록이 더한 새 항목을 다시 가른다(막는 것이 풀린다).
5. `delivery`의 `ci`, `review`, `approval`, `merged`, `main_verified`를 그때의 사실로 고친다.
6. BL-109의 상태를 확인하고, 이 기록이 그 항목에 더한 `startBrowser`의 줄(`P1-004M의 구현자가 그 task의 경로 밖에서 본 것 / …`)을 다시 놓는다. 그 줄은 task P1-004K의 일이 아니다(BL-109의 `note`): 그 task를 DONE으로 적는 변경(PR #56의 merge 기록)이 BL-109를 닫거나 나눌 때, 오늘 시작할 수 있는 그 줄이 닫힌 항목에 남거나 충돌을 풀다 빠지지 않게 열린 항목에 둔다. (2026-12-26 더함, reviewer B의 R5-L2: 위 다섯에 이 일이 빠져 있었다. 더한 때의 사실: PR #56은 main에 들어왔고(`a1836d8`) 그 merge 기록은 아직 없다. BL-109는 READY이고 그 줄은 그 항목에 그대로 있다.)

### 돌린 검사와 둔 출력

이 절의 기록 commit의 tree에서의 결과다.

| 한 것 | 결과 |
|---|---|
| `mise exec -- python3 scripts/validate_bundle.py` | 0, PASS |
| `mise exec -- make docs-check` | 0, test 66개 OK |
| `mise exec -- python3 context/evidence/OPS-009/registry_rules_check.py` | 0, `total flagged: 0`, 항목 278, task 66. 쓰인 예외는 넷 그대로다(새 예외 없음). 출력: [`registry_rules_check.txt`](registry_rules_check.txt). 표준 출력을 그대로 받은 것이고 손으로 고치지 않았다. BL-278의 읽기 한 줄이 든다 |
| `mise exec -- python3 context/evidence/OPS-009/conservation_check.py` | 0, `flagged: 0`. 출력: [`conservation_check.txt`](conservation_check.txt). 같은 방식으로 받았다 |
| 둔 두 출력과 새로 낸 출력의 비교(`cmp`) | 같다 |
| `git diff --check origin/agent/P1-004K-1..HEAD` | 0 |
| `git diff 3c7a872 HEAD -- docs/adr/ADR-019.md` | 비어 있다: 이 기록은 그 파일을 건드리지 않았다 |
| `context/BACKLOG.yaml`, `context/ACTIVE_TASKS.yaml`, `review_findings.json`의 JSON 읽기와 겹친 key | 셋 다 읽히고 겹친 key가 없다 |
| registry와 task 기록의 칸별 비교(`92456af`에 대어) | 바뀐 항목은 BL-109 하나(`members`, `note`, `authorization_reading`)와 새 항목 하나, `incremental_checks`에 기록 하나. 바뀐 task는 P1-004M 하나(`evidence`, `acceptance_result`, `note`, `delivery`) |
| `gh pr checks 59`, `gh pr view 59 --json state,baseRefName,headRefOid,mergeable` (읽기만. 2026-12-24T21:32Z) | job 다섯 pass(run 51645427875). 열려 있고 base는 `agent/P1-004K-1`, head는 `3c7a872`, 충돌 없음. 그 뒤의 commit은 push 전이어서 run이 없다 |
| 더한 줄의 개인 정보 검사(home 경로, 계정·host 이름, 전자우편, IP, 작업 directory의 경로) | 0 |
| 새 항목의 id가 적힌 곳(`grep -rno`, 저장소 전체. `.git` 제외) | 위 표의 파일뿐이다 |

Go test는 다시 돌리지 않았다: 이 기록은 code와 test를 건드리지 않는다.

**`context/evidence/P1-004K/`의 둔 출력.** 그 directory의 `registry_rules_check.txt`와 `conservation_check.txt`는 이 기록의 registry로 다시 내면 달라진다(항목의 수와 줄의 수, 새 항목의 읽기 한 줄, BL-109의 읽기의 글). 다시 내지 않았고 그 directory의 파일은 하나도 건드리지 않았다: 그 출력은 그 task의 기록 때의 것이다. 조정 agent가 정한다.

### 기록 agent의 읽기와 하지 않은 것

규칙이 정한 것이 아니라 기록 agent가 읽어 정한 것이다. 독립 리뷰가 본다.

- 새 항목의 우선순위 Low와 목표 P2(세 줄이 모두 reviewer의 low이고, 같은 module의 BL-109와 BL-275가 P2다), 승인 구분 `merge`(browser listener의 서버 설정은 인증서를 받는 TLS listener를 만드는 자리여서 애매해 무거운 쪽으로 적었다), 상태 BLOCKED와 막는 것 하나(한도의 부재 자체는 main에도 있으나 수용 기준이 드는 test와 ADR-019의 덧붙임이 PR #59에만 있다).
- HTTP/2 연결의 쓰기 한도에 승인된 값 10초를 쓰는 것은 적힌 값을 바꾸지 않는다고 읽은 것, 값을 바꾸는 길을 그 항목의 범위에서 뺀 것.
- `startBrowser`를 새 항목이 아니라 BL-109의 줄로 둔 것. **BL-109는 task P1-004K의 항목이다**: 이 기록이 그 항목의 마지막 줄, `note`, `authorization_reading`에 글을 더했으므로, PR #56의 merge 기록이 같은 자리를 고치면 base를 다시 합칠 때 충돌한다(양쪽의 글을 둔다). 감사 보고서와 인계의 수의 문장도 같다.
- 두 Claude reviewer를 "첫 reviewer의 자리 A, 둘째 reviewer의 자리 B"로 적은 것(위 절은 둘을 "첫 reviewer와 둘째 reviewer"로 함께 적는다).
- `delivery.review`를 PENDING으로 적은 것: `3c7a872`까지는 세 reviewer가 통과로 냈으나 그 뒤의 commit을 읽은 reviewer가 없다.
- 승인을 구하는 것의 목록(위 "승인").
- 하지 않은 것: 제품 code·test·ADR의 수정, push와 GitHub의 변경, PR 본문, `docs/TRACEABILITY.csv`, BL-276·BL-275·BL-048·BL-086의 수정, `context/evidence/P1-004K/`의 파일, 위 절들의 글의 수정(위 절들의 표가 "확인을 기다린다"고 적은 것과 "아직 이 PR에 없는 것"은 그때의 글로 두었다: 지금의 것은 이 절이다).

### 소유자 지시 36의 원문 기록 (2026-12-25, 기록의 commit `9a2507a` 다음 commit)

조정 agent가 맡긴 일이다. 합친 base branch의 기록들(소유자 지시 37의 기록의 첫 문단, 인계의 "P1-004K 인계", 상태의 P1-004K의 줄, P1-004K의 증거)이 소유자 지시 36(2026-12-24, PR의 수명 주기 자동 관리)의 원문 기록이 아직 어느 branch에도 없다고 적고 있었다. 그 기록을 놓았다: [`context/audits/2026-12-24_OWNER_INSTRUCTION_36.md`](../../audits/2026-12-24_OWNER_INSTRUCTION_36.md). **2026-12-25에 적힌 그 빚은 이것으로 갚았다.**

- 꼴은 지시 34, 35, 37의 기록과 같다: 기록하면서 붙인 제목, 어떻게 만들었는지를 적은 첫 문단, 원문 전체를 담은 `text` 구역 하나. 해석의 절은 두지 않았다(34와 35의 기록에도 없다).
- 원문은 조정 agent가 건넨 글이다. 그 글의 앞의 빈 줄 둘과 client가 붙인 `<pasted_content …>` 감싸는 줄 둘(여는 줄과 닫는 줄)은 뺐고 첫 문단에 그렇게 적었다. 그 사이의 89행(3042 byte)을 script로 견주었다: 놓은 파일의 `text` 구역 안이 건네받은 글의 그 89행과 byte까지 같다.
- 받은 때(2026-12-24, 세션의 기록에 13:07 UTC)는 조정 agent가 알린 값이다: 기록 agent가 확인한 것이 아니다.
- 빚을 적은 글들은 고치지 않았다(P1-004K의 날짜 단 문장들과 지시 37의 기록): 그때의 글이다. 갚았다는 문장은 이 절, 인계의 "P1-004M 인계", 상태의 P1-004M의 줄에 날짜를 달아 적었다.
- 놓은 글은 기록이다: 그 내용을 다른 문서에 옮겨 적거나 지침에 반영하지 않았다. registry와 수는 이 commit으로 바뀌지 않는다(두 검사의 출력은 위의 것과 byte까지 같다).

## merge의 차례의 준비 (2026-12-26)

조정 agent가 맡긴 일이다. 쓴 것은 이 PR의 구현자도 앞 절의 기록 agent도 아닌 다른 agent(Claude)다. merge하지 않았다: 준비까지다.

### 합친 것

- PR #56(task P1-004K)이 main에 들어왔다(squash merge `a1836d8`, 2026-12-25T23:34:20Z). main을 합쳤다: merge commit `d1ec8f1`. 파일 여섯이 충돌했다(`context/ACTIVE_TASKS.yaml`, `context/BACKLOG.yaml`, `context/HANDOFF.md`, `context/PROJECT_STATUS.md`, 감사 보고, `internal/controlplane/write_limit_test.go`). squash merge가 이력을 잇지 않아 git이 양쪽이 고친 것으로 본 것이다. 파일마다 main의 것이 이 branch가 이미 담은 PR #56의 head(`179def3`)의 것과 같다는 것을 확인하고(`git diff --quiet 179def3 origin/main -- 파일`: 여섯 다 차이 없음. main의 tree 전체도 `179def3`의 tree와 같다: `9ac1151`) 이 branch의 것을 두었다. 합친 tree는 합치기 전의 head `b8e3929`의 tree와 같다(`5a893f4`).
- 이어 PR #60(task OPS-016)이 main에 들어왔다(squash merge `c9097a8`, 2026-12-25T23:49:57Z). 다시 합쳤다: merge commit `8a08e22`, 충돌 없음. 들어온 것은 그 PR이 main에 더한 파일 둘이다(`context/audits/2026-12-26_OWNER_INSTRUCTION_38.md`, `docs/adr/ADR-035.md`의 절 하나).
- `git diff origin/main...HEAD --stat`(둘째 merge 뒤, 이 절의 기록 전): 이 PR의 파일 14개, 더한 2386줄과 뺀 30줄. 합치기 전(`origin/agent/P1-004K-1...b8e3929`)과 같은 14개다.

### 고친 low 다섯

두 reviewer가 `b8e3929`의 기록에서 낸 것이다(PR의 댓글 issuecomment-8047895904가 한 줄씩 적는다). 고친 글은 두 reviewer의 보고서의 원문을 읽고 적었다: 보고서는 저장소에 없고 조정 agent의 작업 directory에 있다. **고쳤다는 것은 닫은 것이 아니다: 낸 reviewer가 닫는다.** 고친 자리마다 날짜와 지적의 이름, 앞의 글을 적어 두었다.

| 지적 | 낸 reviewer가 적은 것 | 고친 자리 | 고친 것 |
|---|---|---|---|
| R4-L1 (low) | Codex CLI: 장부의 마지막 회차의 "확인하지 않았다고 적은 것"이 Codex CLI가 제품의 Go test를 다시 돌리지 않았다고만 적어, 첫 보고에서 돌린 것을 빠뜨린다 | `review_findings.json`의 그 관찰의 `about` | 회차마다 나눠 적었다: 첫 보고(장부의 2차, `e4a7fe8`)에서 좁힌 Go test 여섯 묶음을 Go 1.27.5, darwin/arm64에서 돌려 모두 통과했다고 적은 것, 그 보고가 다시 돌리지 않았다고 적은 것, 둘째와 셋째 보고가 그 회차에 돌리지 않았다고 적은 것. 그 reviewer의 보고서 셋에서 옮겼다(첫 보고서 115–128행, 둘째 187행, 셋째 55행) |
| R4-L2 (low) | Codex CLI: task의 `acceptance_result`의 끝 문장들이 commit된 pipe 위의 test가 연결의 재사용까지 보이는 것으로 읽힌다. 그 test들은 요청 하나를 보내고 응답과 EOF를 보며 재사용을 단언하지 않는다 | `context/ACTIVE_TASKS.yaml`의 task P1-004M의 `acceptance_result` | commit된 test가 제품의 값으로 보이는 것(깨끗이 끝나는 것과 기한의 동작)과 두 reviewer가 한도를 줄인 loopback의 실험에서 따로 본 것(연결의 재사용)을 갈라 적었다. `internal/controlplane/events_tls_test.go`를 읽어 확인했다: 요청은 연결마다 하나이고(`open`의 `RoundTrip` 한 번), 연결의 상태(`connState`)를 보는 단언은 두 종료 test(`TestHTTP1EventTermination`, `TestHTTP2EventTermination`)에만 있으며, 같은 연결로 보내는 다음 요청은 어디에도 없다 |
| R4-L3 (low) | Codex CLI: 승인의 설명이 "인증, 세션, 권한의 줄은 바뀌지 않았다"를 세 reviewer가 그렇게 적었다고 한다. 자기의 보고서 셋에는 그 말이 없다. 그 사실 자체는 diff가 받친다 | task P1-004M의 `delivery.approval`, 위 "승인"의 표의 `events.go`의 행 | diff의 확인으로 고쳐 적었다: `git diff origin/main...HEAD -- internal/controlplane/events.go`는 더한 13줄과 뺀 2줄이고 쓰기 기한을 걸고 푸는 줄과 주석이다(이 절의 작성자가 읽었다) |
| R5-L1 (low) | reviewer B: 새 항목의 `note`가 Codex CLI의 M1이 닫힌 회차를 3차로 적는다. 장부는 4차(`3c7a872`)다 | `context/BACKLOG.yaml`의 BL-278의 `note` (그 항목의 `updated_at`도 2026-12-26으로) | "3차"를 "4차"로. 같은 항목의 다른 두 곳의 "3차에 닫았다"는 reviewer B의 N1의 것이고 맞다: 그대로 두었다 |
| R5-L2 (low) | reviewer B: "merge 뒤의 기록이 할 일"의 목록 셋(이 README, task의 `note`, 인계의 (나))에 BL-109에 더한 `startBrowser`의 줄을 다시 놓는 일이 빠졌다 | 위 "merge 뒤의 기록이 할 일"의 6, task P1-004M의 `note`의 (마), 인계 "P1-004M 인계"의 (나) | 그 일을 세 목록에 더했다 |

장부(`review_findings.json`)에는 이 다섯을 지적으로 더하지 않았다: 장부가 적는 마지막 회차는 4차 그대로이고 `totals`의 수(지적 17)도 그대로다. `b8e3929`의 회차를 장부에 적을지는 조정 agent가 정한다. (2026-12-26 고침: PR #58이 main에 들어간 뒤의 기록이 그 회차를 장부의 5차로 적었다. 아래 "PR #58의 merge 뒤의 기록 (2026-12-26)".)

### 승인

| | |
|---|---|
| 누가 | 소유자의 위임을 받은 쪽. 댓글은 저장소 소유자의 GitHub 계정으로 적혔고 자기를 이렇게 적는다: "이는 ChatGPT가 소유자 위임에 따라 남긴 결정 기록이며, 독립 reviewer의 추가 PASS 또는 미결 사항에 대한 포괄적 승인이 아닙니다. 범위가 실질적으로 변경되는 경우 기존 승인 정책을 적용합니다." |
| 언제 | 2026-12-25T23:33:48Z (2026-12-26 08:33 +09:00) |
| 어디 | https://github.com/heracles-jo/ai-engineering-os/pull/59#issuecomment-8079132265 |
| 든 head | "대상 head: `b8e392906cd9ddd0c3334df71f3d8a5b25dd5399`" |
| 든 범위 | "승인 범위: ADR-019 결정 8 및 한계 14 보완, Event Stream 쓰기 제한 적용 및 해제 방식(기존 10초 값 유지)" |
| 위임의 기록 | [소유자 지시 39](../../audits/2026-12-26_OWNER_INSTRUCTION_39.md). 그 원문은 조정 agent가 건넨 글이다: 이 절의 작성자는 소유자의 말을 직접 확인하지 않았다 |

**지금의 head는 그 댓글이 든 head(`b8e3929`)가 아니다.** 그 위에 commit 셋이 있다: main을 합친 `d1ec8f1`와 `8a08e22`, 그리고 이 절을 싣는 기록의 commit. 그 댓글은 이 일을 미리 적는다: "실제 merge는 기존 필수 검증, 최신 main 기준 및 보호 규칙, 선행 PR/Backlog 번호 정합성 조건을 모두 충족할 때만 진행합니다. 선행 PR을 먼저 main에 반영하고 현재 작업 방식대로 base를 갱신하여 필요한 영향 범위 검증과 CI를 마칩니다." 이 commit들이 그 일이다(먼저 들어온 PR #56과 그 뒤의 main을 합쳤고, 아래의 검사를 돌렸으며, CI는 올린 뒤에 돈다).

승인 범위가 든 것은 `b8e3929`와 같다:

- `git diff b8e3929 HEAD -- internal cmd web`: 비어 있다(제품 code와 test).
- `git diff b8e3929 HEAD -- docs/adr/ADR-019.md`: 비어 있다(결정 8과 한계 14의 덧붙임).
- `b8e3929`와 달라진 것은 둘뿐이다: main이 들여온 것(PR #60의 파일 둘: 소유자 지시 38의 원문 기록, `docs/adr/ADR-035.md`의 절 하나. 이 PR의 diff가 아니다)과 이 절의 기록(`context/` 아래의 기록 파일. 아래 "바꾼 파일").

그 댓글은 "범위가 실질적으로 변경되는 경우 기존 승인 정책을 적용합니다"라고도 적는다. 위의 diff가 보이는 것은 여기까지이고, 그것으로 충분한지를 이 절이 판정하지 않는다.

### 이 PR이 함께 싣는 기록

- [소유자 지시 39](../../audits/2026-12-26_OWNER_INSTRUCTION_39.md)의 원문 기록(조정 agent가 건넨 글을 byte까지 그대로).
- 먼저 들어온 PR #56(task P1-004K)의 merge 뒤의 사실: 그 task의 `delivery`, [`context/evidence/P1-004K/README.md`](../P1-004K/README.md)의 끝 절, [`delivery_check.txt`](../P1-004K/delivery_check.txt), 인계의 "P1-004K 인계"의 줄. **그 task는 DONE으로 적지 않았다**: 까닭과 남은 일은 그 README의 끝 절에 있다. registry는 그 merge 때문에 바뀐 것이 없다(BL-109, BL-275, BL-276, BL-277은 그대로다).

### 수와 번호

registry의 수는 그대로다: 항목 278, 열린 것 233, task 66. 이 절의 기록이 registry에서 바꾼 것은 BL-278의 `note`의 한 군데와 `updated_at`뿐이다. `incremental_checks`에 기록을 더하지 않았다(항목의 내용, 상태, 줄, 수가 바뀌지 않았다). 새 항목의 번호는 BL-278 그대로다: main의 마지막 항목은 BL-277이고 이 PR이 그 다음이다.

### branch

이 commit을 올린 다음 PR의 base를 `agent/P1-004K-1`에서 main으로 바꾼다. **PR #59를 merge할 때 branch `agent/P1-004M-1`을 지우지 않는다**: PR #57(task P1-004J)의 base가 그 branch이고 PR #58(task P1-005C)의 base는 PR #57의 branch다. base가 바뀐 뒤에는 `agent/P1-004K-1`을 base로 둔 열린 PR이 없다(2026-12-26에 `gh pr list`로 읽은 것: 열린 PR은 #50, #57, #58, #59이고 #57과 #58의 base는 위와 같다). 그 branch를 지울지는 이 기록이 정하지 않는다.

### 바꾼 파일

기록의 commit 하나가 바꾼 것이다(merge commit 둘은 위 "합친 것"). 제품 code, test, ADR, gate 파일, 검증 script는 없다.

| 파일 | 바꾼 것 |
|---|---|
| `context/ACTIVE_TASKS.yaml` | task P1-004M: `acceptance_result`(R4-L2), `delivery.approval`(R4-L3과 승인의 기록을 가리키는 문장), `delivery.pr`(이 차례의 문장), `note`의 (마)(R5-L2). task P1-004K: `delivery`의 여섯 값과 `note`의 2026-12-26의 글. `status`는 둘 다 그대로다 |
| `context/BACKLOG.yaml` | BL-278의 `note`의 한 군데(R5-L1)와 `updated_at` |
| `context/HANDOFF.md` | "P1-004M 인계"의 (나)(R5-L2)와 2026-12-26의 줄, "P1-004K 인계"의 2026-12-26의 줄 |
| `context/evidence/P1-004M/review_findings.json` | 4차의 관찰 "확인하지 않았다고 적은 것"의 `about`(R4-L1) |
| `context/evidence/P1-004M/README.md` | "승인"의 표의 한 행(R4-L3), "merge 뒤의 기록이 할 일"의 6(R5-L2), 이 절 |
| `context/evidence/P1-004K/README.md` | 끝 절 "merge 뒤의 기록 가운데 적은 것" |
| `context/evidence/P1-004K/delivery_check.txt` | 새 파일 |
| `context/audits/2026-12-26_OWNER_INSTRUCTION_39.md` | 새 파일 |

`context/PROJECT_STATUS.md`, 감사 보고(`context/audits/2026-12-23_BACKLOG_AUDIT.md`), `docs/TRACEABILITY.csv`는 고치지 않았다: 상태와 수가 바뀌지 않았다. (2026-12-26 고침, Claude reviewer가 `92d2210`의 확인 리뷰에서 낸 L1: "상태가 바뀌지 않았다"는 맞지 않는다. PR #56과 #60이 main에 들어온 것은 상태의 변화이고 `context/PROJECT_STATUS.md`에 그 줄이 있어야 했다. 바뀌지 않은 것은 registry의 수와 task의 `status`다. 그 줄은 끝의 "merge 뒤의 기록 (2026-12-26)"의 기록이 더했다.)

### 돌린 검사

이 절의 표를 적기 바로 전의 tree에서의 결과다(그 뒤에 바뀐 것은 이 "바꾼 파일"과 "돌린 검사" 두 절뿐이다). 표를 적은 뒤에 `make check`를 뺀 나머지를 다시 돌렸고 같았다.

| 한 것 | 결과 |
|---|---|
| `python3 scripts/validate_bundle.py` | 0, PASS |
| `python3 context/evidence/OPS-009/registry_rules_check.py` | 0, `total flagged: 0`, 항목 278, task 66, 쓰인 예외 넷 그대로. 표준 출력이 둔 [`registry_rules_check.txt`](registry_rules_check.txt)와 byte까지 같다(`cmp`): 둔 파일은 바뀌지 않았다 |
| `python3 context/evidence/OPS-009/conservation_check.py` | 0, `flagged: 0`. 표준 출력이 둔 [`conservation_check.txt`](conservation_check.txt)와 byte까지 같다 |
| `mise exec -- make check` | 0 (164초). Go package 25개 ok, web test 77개 통과, python test 66개와 67개 OK |
| `git diff --check` | 0 |
| `context/BACKLOG.yaml`, `context/ACTIVE_TASKS.yaml`, `review_findings.json`의 JSON 읽기 | 셋 다 읽힌다 |
| 소유자 지시 39의 `text` 구역과 건네받은 글의 비교 | byte까지 같다(58행, 2685 byte) |
| `git diff b8e3929 HEAD -- internal cmd web docs/adr/ADR-019.md` | 비어 있다 |
| 더한 줄의 개인 정보 검사(home 경로, host 이름, 전자우편, IP, 작업 directory의 경로) | 0. 저장소의 공개 주소(PR 댓글의 URL)는 싣는다: 인계와 상태가 이미 같은 주소를 적는다 |

Go test는 `make check`가 돌린 것이 전부다: 통합 test(`make test-integration`)와 e2e는 다시 돌리지 않았고 CI가 돌린다. 이 절의 commit들은 code와 test를 건드리지 않는다.

### 읽은 reviewer가 없는 commit

`b8e3929`까지는 두 reviewer(Codex CLI, reviewer B)가 기록의 범위를 통과로 냈다. 그 뒤의 셋은 어느 reviewer도 읽지 않았다: main을 합친 `d1ec8f1`(바꾼 내용 없음: tree가 `b8e3929`와 같다), main을 합친 `8a08e22`(PR #60의 파일 둘이 들어왔다), 이 절을 싣는 기록의 commit.

## merge 뒤의 기록 (2026-12-26)

조정 agent가 맡긴 일이다. PR #59는 자기의 merge 뒤의 사실을 실을 수 없어서, 그 다음 차례인 PR #57(task P1-004J)의 branch `agent/P1-004J-1`의 기록 commit이 싣는다. 쓴 것은 위 "merge의 차례의 준비"를 쓴 agent(Claude)다. **task P1-004M은 DONE으로 적지 않았다**: 아래 "DONE으로 적지 않은 것".

### merge의 사실

| | |
|---|---|
| merge | 2026-12-26T00:17:08Z (09:17 +09:00), squash merge, main `c57fd0f694bf34330709e1055e40d424d112c88b`. merge한 것은 저장소 소유자의 GitHub 계정이다 |
| merge된 head | `92d221030f90effe8cf7ab2406b47f6cdb7b1b8f`. main의 tree가 그 commit의 tree(`72aa558`)와 같다. merge commit의 부모는 `c9097a8` 하나다 |
| 그 head의 CI | run 51867982515(event pull_request): job 다섯 성공 |
| 그 head의 리뷰 | 확인 리뷰 둘이다. Codex CLI: PASS, high 0, medium 0, low 3. Claude의 새 문맥 reviewer: PASS, high 0, medium 0, low 3. 범위는 `b8e3929..92d2210` 가운데 main에서 온 것이 아닌 것(main을 합친 둘의 해결과 기록의 commit)이다. PR의 댓글 issuecomment-8079783458이 같은 판정을 적는다 |
| 승인 | 위 "merge의 차례의 준비"의 "승인"의 댓글이다(소유자의 위임을 받은 쪽이 적었다. head `b8e3929`를 든다). merge된 head는 그 위에 commit 셋(main을 합친 둘, 기록)을 더 지닌다: `git diff b8e3929 92d2210 -- internal cmd web docs/adr/ADR-019.md`는 비어 있다 |
| main의 확인 | run 51869662053(`c57fd0f`, event push)은 completed, success다(2026-12-26T00:17:11Z에 만들어져 00:31:44Z에 끝났다): linux amd64의 job 넷이 성공이고 macos arm64 (go)는 skipped다(workflow가 그 job을 pull_request에서만 돌린다. 돌지 않은 것이다. 같은 tree의 PR run 51867982515에서는 success였다). `python3 scripts/pr-audit.py`는 PR #59를 MERGED_INTO_MAIN으로 낸다. `c57fd0f`는 읽은 때의 origin/main 자신이다 |
| branch | `agent/P1-004M-1`은 지워지지 않았다(origin에 `92d2210`으로 있다) |

명령과 출력은 [`delivery_check.txt`](delivery_check.txt)에 있다. task의 `delivery`의 여섯 칸(pr, ci, review, approval, merged, main_verified)을 이 사실로 적었다: 앞의 글은 칸마다 "앞의 기록" 뒤에 그대로 두었다. (2026-12-26 고침, Codex CLI가 PR #57의 `e9249b1`의 확인 리뷰에서 낸 low: 앞의 글을 그대로 둔 것은 글이 있던 넷(pr, ci, review, approval)이다. `merged`와 `main_verified`의 앞의 값은 `NO`와 `NO`였고 새 값으로 바꾸었다: 그 둘에는 "앞의 기록"이 없다.) 위 "merge 뒤의 기록이 할 일"의 5가 이것이다. 그 목록의 1–4와 6은 하지 않았다(아래).

### 확인 리뷰의 low 여섯

두 reviewer가 `92d2210`에서 낸 것이다. 두 보고서의 원문을 읽고 적었다(보고서는 저장소에 없고 조정 agent의 작업 directory에 있다). **고쳤다는 것은 닫은 것이 아니다: 낸 reviewer가 닫는다.** 이 고침을 읽은 reviewer는 아직 없다. 고친 자리마다 날짜와 지적의 이름을 적어 두었다.

| 지적 | 낸 reviewer가 적은 것 | 고친 자리 | 고친 것 |
|---|---|---|---|
| Codex CLI L1 (low) | 인계가 BL-109, BL-275, BL-276, BL-277이 PR #56의 head의 것 그대로라고 적는다. BL-109는 줄이 47이고 `179def3`에서는 46이었다(`members`, `note`, `authorization_reading`이 다르다) | `context/HANDOFF.md`의 "P1-004M 인계"의 "2026-12-26 (merge의 차례의 준비…)"의 줄 | 그 문장 뒤에 고침을 달았다: BL-109는 그대로가 아니다(46 → 47. 이 task의 기록이 `startBrowser`의 줄을 더했다). 나머지 셋은 `179def3`의 registry와 칸마다 견주어 같다 |
| Codex CLI L2 (low) | 번호 목록이 이 문서의 횟수를 2로 적는다. `92d2210`에서는 여섯이다 | 위 "이 branch에서 매긴 id를 적은 자리"의 첫 문단과 표의 "이 문서"의 행 | 횟수와 자리를 고쳤고 번호가 굳었다는 것을 적었다. 표의 다른 행(registry 1, 감사 보고 2, 장부 9, 검사의 출력 1)은 main `c57fd0f`에서 다시 세어 적힌 그대로다 |
| Codex CLI L3, Claude reviewer L3 (low) | task의 `delivery.approval`이 `PENDING`으로 시작하고 받은 승인이 없다는 글을 머리에 둔다. `note`가 승인을 받지 않았다는 문장으로 끝난다 | `context/ACTIVE_TASKS.yaml`의 task P1-004M의 `delivery.approval`과 `note` | approval을 `YES`와 승인의 기록으로 적었다: 누가 적은 댓글인가(소유자의 위임을 받은 쪽), 든 head, merge된 head가 그 head와 무엇이 다른가. `note`의 끝 문장 뒤에 고침을 달았다 |
| Claude reviewer L1 (low) | `context/PROJECT_STATUS.md`에 PR #56과 #60의 merge의 줄이 없다. 이 문서가 든 까닭("상태와 수가 바뀌지 않았다")이 조금 틀리다 | `context/PROJECT_STATUS.md`의 끝, 위 "바꾼 파일"의 끝 문장 | PR #56, #60, #59의 merge를 적는 줄 하나를 더했다. 그 문장 뒤에 고침을 달았다 |
| Claude reviewer L2 (low) | task P1-004K가 `merged`와 `main_verified`가 YES인 채 IN_REVIEW다. 그 task의 `delivery.approval`은 "YES"만 보면 소유자가 직접 승인한 것으로 읽힐 수 있다(바로 뒤의 글이 위임받은 쪽의 댓글이라고 적는다) | 고치지 않았다 | 조정 agent의 뒤의 기록에 남겼다: BL-109를 가르고 task P1-004K를 DONE으로 적는 기록(PR #58 뒤)이 함께 한다. 이 task와 task P1-004J의 `delivery.approval`은 "소유자의 위임을 받은 쪽이 적은"으로 시작하게 적었다 |

여섯은 다섯 행이다(L3는 두 reviewer가 같은 것을 냈다). 장부(`review_findings.json`)에는 이 여섯을 더하지 않았다: 장부가 적는 마지막 회차는 4차 그대로다. (2026-12-26 고침: PR #58이 main에 들어간 뒤의 기록이 그 회차를 장부의 6차로 적었다. 아래 "PR #58의 merge 뒤의 기록 (2026-12-26)".)

### DONE으로 적지 않은 것

**task P1-004M은 IN_REVIEW 그대로다.** 까닭은 둘이고, 둘째가 첫째를 푸는 길을 막는다.

1. **규칙 검사.** `status`를 DONE으로, `merged`와 `main_verified`의 머리를 YES로만 바꾼 tree에서 `registry_rules_check.py`를 돌렸다(바꾼 것은 되돌렸다): 종료 상태 1, R07 "BL-276: open (BLOCKED) on task P1-004M which is DONE". 열린 항목을 DONE인 task에 둘 수 없다(registry 규칙 3): DONE으로 적으려면 같은 변경에서 그 항목을 VERIFIED_DONE으로 닫아야 한다.
2. **그 항목을 이 기록이 닫을 수 없다.** 그 항목은 P1-004K의 리뷰에서 reviewer B가 medium으로 낸 O1의 것이다. reviewer의 medium은 고친 것을 그 reviewer가 보아야 닫힌다(ADR-036 적용 세부 5). 위 "merge 뒤의 기록이 할 일"의 1, 그 항목의 `note`, P1-004K의 장부의 O1의 처분("PR #59의 수정을 reviewer가 보고 닫는다")이 모두 그렇게 적는다. O1을 닫는다고 적은 보고서가 없다: `b8e3929`까지의 보고서에는 없다고 task의 `note`의 (가)가 적고, `92d2210`의 확인 리뷰 둘은 범위가 기록이어서 제품의 수정을 다시 보지 않았다. 이 기록의 작성자가 그 확인을 대신 적을 수 없다.

조정 agent가 정할 것은 그 확인을 누구에게서 어떻게 받는가다(O1을 낸 reviewer의 실행이 남아 있지 않으면 누가 그 자리를 잇는가). 확인이 오면 한 변경에서 한다:

1. 그 항목을 VERIFIED_DONE으로 닫는다(`related_pr`, `related_commit`, `verification_evidence`, `approval_status`). P1-004K의 장부의 O1의 처분을 고친다.
2. task P1-004M의 `status`를 DONE으로 적는다. 그 task가 기다리는 task P1-004K는 아직 IN_REVIEW다(BL-109를 가르는 기록이 남아 있다): 순서는 조정 agent가 정한다.
3. 위 "merge 뒤의 기록이 할 일"의 2–4: BL-275의 `reviewer B R3-L1`의 줄과 수용 기준 (6), 수용 기준 (7)을 BL-048로 돌려보내는 것, 이 task의 기록이 더한 새 항목을 다시 가르는 것(그 항목을 막던 PR #59의 merge는 이제 채워졌다). 상태가 바뀌면 수의 문장(감사 보고, 인계, 상태)과 registry의 `incremental_checks`도 함께다.
4. 그 목록의 6(BL-109의 `startBrowser`의 줄)은 조정 agent가 PR #58 뒤의 기록에서 BL-109를 가를 때 한다고 전했다.

registry는 이 기록에서 바뀌지 않았다. 그 항목이 BLOCKED인 까닭으로 적힌 것("PR #56이 main에 들어간다")은 채워졌으나 READY로 가르지 않았다: READY인 항목의 task가 기다리는 task는 모두 DONE이어야 하고(ADR-036 적용 세부 4, 규칙 검사 R21) task P1-004K가 IN_REVIEW다.

### 바꾼 파일

| 파일 | 바꾼 것 |
|---|---|
| `context/ACTIVE_TASKS.yaml` | task P1-004M의 `delivery`의 여섯 칸과 `note`의 끝. `status`는 그대로다 |
| `context/HANDOFF.md` | "P1-004M 인계"의 한 문장 뒤의 고침(Codex CLI L1)과 2026-12-26의 줄 하나 |
| `context/PROJECT_STATUS.md` | 끝의 줄 하나(Claude reviewer L1) |
| 이 문서 | 번호 목록의 첫 문단과 한 행(Codex CLI L2), "바꾼 파일"의 끝 문장 뒤의 고침(Claude reviewer L1), 이 절 |
| [`delivery_check.txt`](delivery_check.txt) | 새 파일 |

이 directory의 `registry_rules_check.txt`와 `conservation_check.txt`는 `92d2210`의 것 그대로다(항목 278). 이 기록을 실은 tree(항목 280)의 출력은 [`context/evidence/P1-004J/`](../P1-004J/README.md)에 있다. 같은 commit이 task P1-004J의 기록도 싣는다: 그 README의 "merge의 차례의 준비 (2026-12-26)".

## PR #58의 merge 뒤의 기록 (2026-12-26)

조정 agent가 맡긴 일이다. PR #58(task P1-005C)이 main에 들어온 뒤(`b329f7b`) branch `agent/P1-GATE-5`에서 적었다. 쓴 것은 위 "merge 뒤의 기록"을 쓴 agent(Claude)다: 독립 reviewer가 아니다. 제품 code, test, ADR은 건드리지 않았다. **task P1-004M은 DONE으로 적지 않았다**: 아래 "IN_REVIEW로 둔 까닭".

### 장부의 5–7차

[`review_findings.json`](review_findings.json)은 4차(`3c7a872`)에서 끝나 있었다. 세 회차를 더했다. 보고서 다섯의 전문을 읽고 옮겼다(보고서는 저장소에 없고 조정 agent의 작업 directory에 있다). 이 세 회차의 reviewer의 말은 옮겨 적지 않고 글자 그대로 따왔다.

| 회차 | 읽은 commit | 누가 | 판정 | 새 지적 | 처분 |
|---|---|---|---|---|---|
| 5 | `b8e3929` (기록의 리뷰) | Claude reviewer B, Codex CLI. reviewer A는 읽지 않았다 | 둘 다 PASS | low 다섯: reviewer B의 R5-L1·R5-L2, Codex CLI의 R4-L1·R4-L2·R4-L3 | 다섯 다 `92d2210`이 고쳤다(위 "고친 low 다섯"). **고쳤고 낸 reviewer의 확인을 기다린다** |
| 6 | `92d2210` (merge의 차례의 확인 리뷰) | Codex CLI, 새 문맥의 Claude reviewer(A·B가 아닌 다른 실행) | 둘 다 PASS | low 여섯: Codex CLI의 L1·L2·L3, Claude reviewer의 L1·L2·L3 | 다섯은 `e9249b1`이 고쳤다(위 "확인 리뷰의 low 여섯"). Claude reviewer의 L2는 이 branch의 기록이 고쳤다(아래). **고쳤고 낸 reviewer의 확인을 기다린다** |
| 7 | main `c57fd0f` (PR의 리뷰가 아니다: 수정의 확인) | 새 문맥의 Claude reviewer 하나(O1을 낸 reviewer가 아니다) | 보고서의 첫 줄: "O1: CLOSED". "No high or medium finding." | low 하나: N1 | registry의 줄로 등록했다(BL-278). **등록은 닫는 것이 아니다** |

**고친 것을 본 reviewer의 말은 닫음으로 옮기지 않았다.** 6차의 두 reviewer가 5차의 low 다섯의 고침을 보고 적었다 — Codex CLI: "The five corrections preserve their intended meaning. I found no additional changes to product acceptance, reviewer dispositions or approval scope. Formal closure remains with the originating reviewers." Claude reviewer: "**Five lows: each fixed, nothing else changed in meaning.**" PR #57의 `e9249b1`을 읽은 Codex CLI가 6차의 low의 고침을 보고 적었다: "**P1-004M — five corrections confirmed.**" 그리고 바로 뒤에: "These are confirmations of the corrections within this review’s scope. Formal closure remains with the reviewers who raised the findings." 열하나의 처분은 그래서 `fixed`이고, 그 말들은 지적마다 `seen_since`에 있다. 그 가운데 여섯(R4-L1·R4-L2·R4-L3, 6차의 L1·L2·L3)은 낸 것도 Codex CLI다: 뒤의 회차의 Codex CLI가 닫음을 "the originating reviewers"에게 남긴다고 적어 닫음으로 적지 않았다(그 보고서는 앞의 보고서를 볼 수 없었다고 적는다: "The original off-repository reviewer reports were unavailable."). 이것을 닫음으로 볼지는 조정 agent와 그 reviewer의 일이다.

**Claude reviewer의 L2(6차)**: 두 반이다. task P1-004K가 merge가 기록된 채 IN_REVIEW였던 것은 이 branch의 앞의 commit(`5fd94c6`)이 그 task를 DONE으로 적어 풀었다. 그 task의 `delivery.approval`의 머리("YES")가 소유자가 직접 승인한 것으로 읽힐 수 있다는 것은 그 값의 끝에 날짜를 단 문장을 더해 고쳤다.

**7차의 판정은 기술적 증거로 적었다.** 그 reviewer는 자기를 이렇게 적는다: "not the session that made O1 (not available). I confirm the closure in its place. I wrote none of the code." O1은 P1-004K의 리뷰에서 reviewer B가 낸 medium이고 [그 장부](../P1-004K/review_findings.json)의 지적이다: 그 처분(등록, 닫히지 않음)은 이 기록에서 바뀌지 않았다. BL-276의 `dependencies`가 적는 대로 대신하는 reviewer의 확인은 그것만으로 닫음이 아니다. 장부의 7차의 `standing`이 그것을 적는다.

**7차의 새 low(N1).** 보고서: "**N1 — low — backlog, not required before the phase gate. Not part of O1 and not caused by this fix.**" 자리는 `internal/controlplane/events.go:288-295`("the cut in `context.AfterFunc`")다. HTTP/2에서 server가 설 때, 쓴 frame이 reader에 닿았으나 `Flush`가 돌아오지 않은 사이에 stream의 context가 취소되면 reader가 깨끗한 끝 대신 reset을 받는다. 잃는 것은 없고 수정 전에도 같았다고 그 reviewer가 적었다. BL-278의 넷째 줄로 등록했다(reviewer의 글을 그대로 실었다). 그 항목에 둔 까닭은 그 항목의 `note`에 있다(같은 파일의 종료 때의 끊음의 일이고 줄이 모두 low다. BL-276은 reviewer의 medium 하나의 항목이어서 low의 줄을 묶지 않는다). 새 항목은 만들지 않았다.

장부의 수: 지적 29(medium 2, low 27) 가운데 낸 reviewer가 닫은 것 14, 고쳤고 확인을 기다리는 것 11, registry의 줄로 등록해 열려 있는 것 4. 관찰 14. medium 둘(Codex CLI의 M1, M2)은 닫혀 있다. `totals`를 다시 세어 적었다.

### 다시 가른 것

위 "DONE으로 적지 않은 것"의 3이 든 일이다. task의 DONE과 묶여 있지 않은 것만 했다(조정 agent가 그렇게 맡겼다).

| 무엇 | 한 것 |
|---|---|
| BL-278 (이 task의 기록이 더한 항목) | BLOCKED → SCHEDULED. 막던 것은 PR #59의 merge 하나였고 채워졌다(`c57fd0f`). 그 module을 맡은 task가 없어 READY가 아니다(registry 규칙 3). 줄 둘을 더했다: 7차의 N1, 그리고 BL-275에서 온 `reviewer B L6 (ADR-019의 몫)`의 줄. 줄은 다섯, 수용 기준은 (1)–(5)다. 앞의 값은 그 항목의 `note`에 있다 |
| BL-275의 `reviewer B R3-L1`의 줄과 수용 기준 (6) | 그 단언(`TestWriteLimitHandoff`의 event stream 경우)은 이 task의 변경이 고쳐 main에 있다. `git diff c57fd0f^ c57fd0f -- internal/controlplane/write_limit_test.go`를 읽었다: 기한 다섯을 세던 단언이 걸고 푸는 순서 여덟을 견주는 단언으로 바뀌었다. 줄에 `evidence`를 적고 그 자리에 두었다. P1-004K의 장부의 그 지적은 `registered`에서 `fixed`로 적었다. **닫은 것이 아니다**: 낸 reviewer(P1-004K의 리뷰의 reviewer B)의 확인이 없다 |
| BL-275의 수용 기준 (7) (재생 e2e의 구절) | BL-048로 돌려보냈다: BL-048의 `source_acceptance`의 `moved`에서 그 기록을 지웠다(지운 기록은 BL-048의 `note`에 있다). 그 구절의 검증은 task P1-001G의 일 그대로다. 재생 e2e는 아무도 돌리지 않았다 |
| BL-275의 `reviewer B L6 (ADR-019의 몫)`의 줄과 수용 기준 (5) | PR #56의 merge(`a1836d8`)가 막던 줄이다. BL-278로 옮겼다(작성자의 읽기다: ADR-019의 글을 고치는 일을 실은 열린 항목이 그것이다. 줄이 온 BL-109로 돌려보내는 길도 있다: BL-275의 `note`). BL-275는 도구와 환경을 기다리는 줄 넷으로 BLOCKED 그대로다 |
| BL-109의 `startBrowser`의 줄 (위 "merge 뒤의 기록이 할 일"의 6) | 다시 놓지 않았다. 앞의 commit이 BL-109를 PARTIALLY_IMPLEMENTED로 적었고 그 줄은 남은 줄 열일곱 가운데 하나로 있다(task P1-004K의 일이 아니라고 그 항목의 `verification_evidence`가 적는다). 남은 줄을 맡을 task는 조정 agent가 정한다 |

### IN_REVIEW로 둔 까닭

task P1-004M에 묶인 BL-276(BLOCKED, reviewer의 medium O1의 항목)이 열려 있다. 열린 항목을 DONE인 task에 둘 수 없다(registry 규칙 3, 규칙 검사 R07). 그 항목이 닫히는 조건은 그 칸에 적혀 있다: O1을 낸 reviewer가 고친 것을 보고 닫는다고 적은 것, 또는 권한이 있는 해결(대신하는 reviewer나 예외를 소유자가 명시해 받아들인 기록). 이 기록의 작성자는 둘 가운데 어느 것도 받지 못했다. 그래서 하지 않은 것: BL-276의 닫음, P1-004K의 장부의 O1의 처분, 이 task의 DONE. 기다리던 다른 조건은 찼다: 이 task가 기대는 task P1-004K는 DONE이다.

BL-281의 줄 `PR #58 기록 확인 리뷰(47b8a6d) / Claude reviewer L2`가 청한 것(두 task의 상태를 merge에 맞게 적거나 IN_REVIEW로 두는 까닭을 적는다)이 이 절과 [P1-004K의 증거](../P1-004K/README.md)의 "task P1-004K는 DONE이다"다.

### 바꾼 파일과 검사

`context/BACKLOG.yaml`(BL-048, BL-275, BL-278, BL-281), `context/ACTIVE_TASKS.yaml`(task P1-004M의 `note`와 `delivery.review`, task P1-004K의 `delivery.approval`과 `delivery.review`, task P1-001G의 `note`), 세 장부(이 directory, P1-004K, P1-005C), 이 문서와 두 증거 README. 수와 검사의 출력은 이 branch의 마지막 기록 commit이 적는다. 이 directory의 `registry_rules_check.txt`와 `conservation_check.txt`는 `92d2210`의 것 그대로다.

작성자의 확인이고 독립 리뷰가 아니다. **읽은 reviewer가 없는 commit**: 이 절을 실은 기록의 commit들(branch `agent/P1-GATE-5`).
