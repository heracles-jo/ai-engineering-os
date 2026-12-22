# P1-001C · Worker의 인증된 WSS fallback

2026-12-22 · Codex 자체 검증 · `agent/P1-001C-1`의 `f63c00f` 위 미커밋 변경. [ADR-033 제안](../../../docs/adr/ADR-033.md), POL-004, AT-004 **PARTIAL**. 독립 리뷰·CI·소유자 승인·merge·main 검증은 하지 않았다.

## 환경과 명령

`GOCACHE="$TMPDIR/go-build-p1-001c"`, `GOPROXY=off`, `GOTOOLCHAIN=local`로 실행했다. 아래는 각 명령에서 공통인 `mise exec --` 뒤의 부분이다. `go get`에는 `GOFLAGS=-mod=mod`도 주었다.

| 명령 | 종료값과 결과 |
|---|---|
| `go get github.com/coder/websocket@v1.8.17` | 0. go.mod와 go.sum의 추가는 해당 모듈뿐 |
| `go build ./...`, `go vet ./...`, `go vet -tags integration ./...` | 각각 0 |
| `go test -c -tags integration -o "$GOCACHE/controlplane-integration.test" ./internal/controlplane` | 0. 컴파일만 |
| `make build-linux`, `make fmt-check`, `go mod verify` | 각각 0. Linux 실행과 취약점 검사는 하지 않음 |
| `make contract-check` | 0. 생성 코드 비교, buf format·lint·build, vacuum, API 테스트 |
| `make docs-check` | 0. bundle 검증과 pr-audit 단위 시험 60건 |
| `make contract-breaking` | 2. buf는 통과. oasdiff v1.46.0을 go run으로 시작할 때 모듈 deprecation 조회가 오프라인에서 중단됨 |
| `go test ./internal/gateway/... ./internal/worker/...` | 1. 최초 실행에서 127.0.0.1 bind 금지. configsync는 통과 |
| `go test ./internal/gateway/... ./cmd/worker ./internal/worker/configsync` | 0 |
| `go test -race ./internal/gateway/... ./cmd/worker` | 0 |
| `go test -count=6 -run 'TestCrossTransportReplayAndFencing\|TestWSS\|TestUpdatesFollowTheHello\|TestConfigCallsAreAuthenticated' ./internal/gateway` | 0 |
| `go test -run TestTransportPolicy ./internal/worker` | 0 |
| `go test -run 'TestServeRefusesAnUnusableGateway\|TestServeGatewayPins' ./cmd/controlplane` | 0 |
| `go test -race -timeout 180s ./internal/gateway/... ./cmd/worker ./cmd/controlplane` | 1. 마지막 package의 TestServeWithoutTheStoreStartsWithAnOldGit가 bind 실패 |

`git diff --exit-code HEAD -- api/protobuf api/gen api/openapi`와 `git diff --exit-code origin/main -- api/openapi`는 각각 0이다. 현재 worktree의 변경으로 schema나 생성 코드가 바뀌지 않았으며 로컬 origin/main과 OpenAPI 파일이 같다.

## 소켓 제약과 추가 확인

gateway 단위 시험은 `bufconn`으로 소켓을 만들고 실제 TLS, HTTP Upgrade, HTTP/2와 gRPC를 쓴다. HTTP hijack 때 read deadline을 해제할 수 있도록 bufconn의 만료 오류를 TCP와 같은 종류로 바꾼다. 처음에는 이 차이 때문에 preface가 끝나기 전에 연결이 닫혔다. TLS peer 시험도 HTTP/1.1에서 ALPN 생략을 허용하도록 고쳤다. CLI 시험에서 발견한 rollback의 옵션 미전달을 고쳤다.

Worker 시험의 저장소 코드는 loopback을 사용한다. 이 환경에서는 bind가 거절되어 Go build cache에 임시 overlay를 만들었다. 시험의 listener와 Worker의 dial을 메모리 소켓에 연결했다. 실제 TCP·DNS·proxy 경로는 검증하지 못했다. 아래 명령에는 모두 `mise exec -- go test -overlay "$GOCACHE/memory/overlay.json"`을 앞에 붙였다. overlay는 배포 코드나 저장소에 포함하지 않는다.

- `-timeout 300s ./internal/worker` 종료 0.
- `-timeout 300s ./...` 종료 1. Worker와 gateway는 통과했다. `cmd/controlplane`의 위 시험과 `internal/controlplane`의 TestEventsNeedASession에서 bind가 거절되었다.
- `-race -timeout 300s ./internal/worker` 종료 1. TestAnEnrollmentRemovesOnlyTheKeyItWasAskedToReplace에서 go-keyring mock의 Set과 Delete 사이 경쟁이 보고되었다. ADR-031의 directory lock을 쓰는 동시 등록 시험이다. 실제 keychain의 동작은 판정할 수 없다. P1-001D 담당자와 재현·판정이 필요하다.
- `-race -run 'TestTransportPolicy|TestBlockedHTTP2|TestForcedWSS|TestRollbackUnavailableIsNotRetried|TestSystemRoots|TestRunBacksOff|TestRunTellsRefusalsFromFaults' ./internal/worker` 종료 0.

## 남은 검증

- 소켓을 열 수 있는 환경에서 overlay 없이 전체 회귀 시험과 race 검사를 다시 실행한다. 오프라인 제약 때문에 전체 make check, 외부 문서·새 버전 조회를 하지 않았다.
- Docker와 PostgreSQL이 있는 곳에서 통합 시험을 실행한다. TestWorkerConnectsThroughTheGateway는 폐기·재접속·추적, TestWorkerConfigTransport는 게시와 보고, 이력·복원과 내려받기, TestWorkerRenewsAndFollowsTheGateway는 갱신·pin 교체, TestUpdatesReplayOverTheStream은 놓친 갱신과 전송을 바꾼 뒤 옛 ACK 거부를 검증하도록 작성했다.
- 실제 NAT·두 PC, 장기 실행, 중간 장비의 h2 차단과 WSS 허용은 확인하지 않았다. P1-001D 최종 변경과 맞춘 뒤 검증, 독립 리뷰 두 건, [소유자 승인](../../../docs/adr/ADR-033.md#승인받는-것)이 남았다.
