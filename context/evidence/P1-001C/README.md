# P1-001C · Worker의 인증된 WSS fallback

2026-12-22 · [ADR-033 제안](../../../docs/adr/ADR-033.md), POL-004, AT-004 **PARTIAL**. branch `agent/P1-001C-1`, `agent/P1-001D-2`(`58642c3`) 위에 쌓음. 아래는 구현자(Codex CLI)와 통합·검증자(Claude Code)의 **자체 검증**이다. 독립 리뷰 두 건, CI, 소유자 승인, merge는 아직 없다.

## 누가 무엇을 했나 (commit 순)

| commit | 쓴 쪽 | 내용 |
|---|---|---|
| `482f7c3` | Codex CLI 0.179.0 (orchestrator가 바꾸지 않고 commit) | 구현 전체: `internal/workertransport`, gateway의 `--gateway-wss`·Upgrade·`CloseWSS`, Worker의 `--transport auto\|grpc\|wss`, 등록의 HTTP/1.1, 시험, ADR-033, 계약·runbook·위협 모델 |
| `0e3ced3` | Claude Code | `origin/agent/P1-001D-2`(`58642c3`) merge. 충돌 둘: `cmd/controlplane/main.go`의 `serveOptions`(두 쪽 field 모두 유지, `--gateway-wss` 검사를 P1-001D의 네 결과 `gatewayIdentity`에 맞춤), `internal/worker/config.go`의 `askConfig`(Codex의 전송 seam과 fallback을 두고, P1-001D가 지운 `resolveDir`는 빼서 directory를 명령 입구에서 한 번 정하는 규칙을 지킴) |
| `627f4f4` | Claude Code | gateway 시험 harness를 bufconn에서 loopback TCP로 되돌림(아래 결함 1) |
| `b602bba` | Claude Code | gRPC에서만 돌던 gateway 계약 시험 열 개를 같은 seam으로 두 전송에서 실행(아래 결함 2) |
| `b19d884` | Claude Code | ADR-033: 의존성의 licence, 시험 목록과 실행 환경 |
| 이 commit | Claude Code | 이 기록과 증거 파일 |

## 명령과 결과 (이 PC, macOS arm64, Docker 있음)

모든 명령은 `mise exec --`로 실행했고, 출력 전체와 끝의 `exit N`이 같은 디렉터리의 파일에 있다.

| 명령 | 시점 | 종료값 | 파일 |
|---|---|---|---|
| `make check` | merge 직후 `0e3ced3` | 0 | `make-check-0e3ced3.txt` |
| `make contract-breaking` | `0e3ced3` | 0 | `contract-breaking-0e3ced3.txt` |
| `go test -race -count=1 ./internal/gateway/... ./internal/worker/... ./internal/workertransport/... ./cmd/...` | `0e3ced3` | **1** | `go-test-race-0e3ced3.txt` — 실패 셋: WSS의 `TestCrossTransportReplayAndFencing`(결함 1), keyring mock 경쟁(아래), `TestRunBacksOff`의 시간 상한(아래) |
| `AEOS_TEST_OWNER=p1-001c-1 GOFLAGS='-count=1 -timeout=20m' make test-integration` | `b602bba` | 0 | `test-integration.txt` |
| `docker ps -a --filter label=aeos.owner=p1-001c-1` (통합 시험 뒤) | | 0, 남은 container 없음 | `test-integration-leftover-containers.txt` |
| `scripts/test-integration.sh -v -run '^(TestWorkerConnectsThroughTheGateway\|TestWorkerConfigTransport\|TestWorkerRenewsAndFollowsTheGateway\|TestUpdatesReplayOverTheStream)$' ./internal/controlplane` | `b602bba` | 0. 넷 모두 `/grpc`, `/wss` 하위 시험이 PASS, 남은 container 없음 | `test-integration-transports-v.txt` |
| `git diff origin/agent/P1-001D-2 -- go.mod go.sum` | | 0. 새 직접 의존성은 `github.com/coder/websocket v1.8.17` 하나, go.sum 두 줄 | `dependency-diff.txt` |
| `go mod verify` | | 0 | `go-mod-verify.txt` |
| `make supply-chain` | `b602bba`(go.mod·go.sum은 지금과 같음) | 0. govulncheck "No vulnerabilities found", osv 결과 없음, licence 목록에 `github.com/coder/websocket … ISC` | `supply-chain.txt` |
| `make check` | `b19d884` | 0 | `make-check-b19d884.txt` |
| `make contract-breaking` | `b19d884` | 0 | `contract-breaking-b19d884.txt` |
| `go test -race -count=1` (위와 같은 package) | `b19d884` | 0 (DATA RACE 0건) | `go-test-race-b19d884.txt` |
| `GOOS=windows GOARCH=amd64 go build ./cmd/worker`, `go vet` (Worker package) | `b19d884` | 0 | `windows-build.txt` |
| `make docs-check` | 이 기록을 쓴 work tree | `docs-check.txt`의 끝 줄 | `docs-check.txt` |

## 결함과 처리

1. **gateway 시험의 bufconn이 hijack한 WSS 연결을 끊는다 (시험 대역의 결함, 제품 아님).** Codex의 sandbox가 socket을 열 수 없어 harness가 `bufconn`으로 바뀌었다. net/http는 Hijack 때 read deadline을 과거로 두었다가 지운다. bufconn은 과거 deadline에도 `time.AfterFunc`를 걸고, 지우는 `Stop`이 이미 시작된 함수를 막지 못하면 지운 뒤에 pipe가 timeout으로 표시된다. 다음 read가 실패하고 gateway가 WebSocket을 닫아 client는 EOF를 읽는다(기전은 bufconn source를 읽고 세운 설명이다; 아래 A/B가 증거다). 부하(바쁜 process 12개, `-race`, `-count=40`)에서 `0e3ced3`은 실패(`wss-flake-before-0e3ced3.txt`, exit 1), 실제 TCP로 바꾼 뒤 같은 조건에서 통과(`wss-flake-after.txt`, exit 0)했고, 같은 부하에서 gateway package 전체 `-count=5`도 통과했다. Codex 기록의 "처음에는 이 차이 때문에 preface가 끝나기 전에 연결이 닫혔다"도 같은 현상으로 보인다.
2. **계약 시험의 일부만 두 전송에서 돌았다.** 수용 기준은 같은 schema·인증·replay·fencing 계약 시험이다. heartbeat 응답, lease, 설정 RPC 여섯 가운데 넷(`ListConfig`, `ReportConfig`, `ListConfigRevisions`, `RollbackConfig`), resume 없는 stream, 갱신 응답(`TestTheAnswerSaysASpentKey`, `TestExchangeErrors`, `TestActivationFailureEndsTheStream`)이 gRPC에서만 돌았다. 같은 `bothTransports` seam으로 옮겼고 두 전송 모두 처음부터 통과했다(제품 결함은 없었다; 고치기 전에 실패하는 시험이 없는 이유다).

## 보고된 race의 판정: P1-001D의 시험 대역

`go test -race -run TestAnEnrollmentRemovesOnlyTheKeyItWasAskedToReplace -count=20 ./internal/worker`가 이 branch(`race-repro-p1-001c-0e3ced3.txt`)와 `origin/agent/P1-001D-2`의 `git archive` 사본(`race-repro-p1-001d-58642c3.txt`) **둘 다에서** 재현된다(각각 exit 1, 보고 2건). P1-001C의 변경과 무관하다.

- 두 goroutine: 시험 본체의 `Enroll`(worker_test.go:644, P1-001D 줄 번호)이 `removeKey`(enroll.go:182 → 228) → `osKeyStore.Delete`(keystore.go:130) → go-keyring `mockProvider.Delete`(keyring_mock.go:44–45)에서 map을 읽고 지운다. `readStateFile` hook이 띄운 goroutine의 `Enroll`(worker_test.go:634)은 lock을 얻은 뒤 `chooseKeyStore`(enroll.go:134 → keystore.go:73) → `osKeyStore.Put`(keystore.go:104) → `mockProvider.Set`(keyring_mock.go:20)에서 같은 map에 쓴다.
- 두 접근은 실제로는 state directory의 lock으로 순서가 정해진다. 그 lock은 `flock`(internal/dirlock/dirlock_unix.go:33)이라 race detector가 happens-before로 보지 못한다. go-keyring v0.2.9의 mock은 mutex 없는 map이다. 실제 keychain은 process 밖이라 같은 memory를 나누지 않는다. 따라서 제품 결함이 아니라 시험 대역(mock)과 detector의 한계다.
- 최소 수정(P1-001D branch에서): `internal/worker/keystore.go`가 `keyring.Set/Get/Delete`를 package 변수로 부르게 하고, 시험(helpers_test.go의 `TestMain`)에서 그 변수를 `sync.Mutex`로 감싼 mock 호출로 바꾼다. 또는 시험에서만 쓰는 mutex 감싼 provider. 제품 동작은 바뀌지 않는다.
- detector는 같은 경쟁을 process마다 한 번만 보고하므로 `-count=1` 실행은 통과할 때도 있다(`go-test-race-b19d884.txt`).

## 그 밖의 관찰

- `TestRunBacksOff`가 `0e3ced3`의 race 실행에서 한 번 "attempt 7 came 627ms after …; the ceiling is 80ms"(상한 480ms)로 실패했다. 그때 다른 `-race` 시험이 동시에 돌고 있었다. 이 시험은 `--transport grpc`로 고정되어 WSS와 무관하고, 부하를 준 상태에서 이 branch와 P1-001D 사본 모두 `-count=10` 통과했다. 시간에 민감한 시험의 부하 flake로 보고 고치지 않았다.

## 수용 기준 확인 (자체 검증, 독립 리뷰 아님)

- 한 seam: gateway 단위 시험은 `bothTransports`와 `harness.channel`(→ `workertransport.Credentials`)로, 통합 시험은 `transportContract`와 `worker.Transport`로 같은 시험 본문을 전송마다 한 번 실행한다. 복사본이 아니다.
- schema: 설정 RPC 여섯과 `Connect`가 두 전송에서 같은 시험을 통과(gateway 단위, `TestWorkerConfigTransport`).
- 인증: `TestConfigCallsAreAuthenticated`, `TestConnectRefusesWhatTheRegistryRefuses`, `TestWSSUpgrade`(인증서 없음 401, 모르는 CA·TLS 1.2 handshake 거절, 꺼진 서버 404), `TestWSSChecksServer`(pin 실패가 HTTP 요청 전), `TestWSSShutdown`(gRPC peer의 TLS 정보가 그 연결의 인증서).
- replay와 fencing: `TestUpdatesFollowTheHello`, `TestCrossTransportReplayAndFencing`(옛 stream이 다른 전송의 새 stream 뒤에 ACK·heartbeat를 쓰면 Aborted, 기록 안 됨), 통합 `TestUpdatesReplayOverTheStream`(실제 registry에서 전송을 바꾼 replay와 옛 ACK 거절).
- Origin·subprotocol·text frame·redirect 거절: `TestWSSUpgrade`, `TestWSSRejectsText`, `TestWSSRejectsRedirectAndMissingProtocol`. 압축은 라이브러리 기본값(꺼짐)이다.
- fallback: Hello ACK 전의 `Unavailable`/`DeadlineExceeded`(답 없는 heartbeat 둘 포함)에서만 다음 시도 하나를 WSS로; 설정 명령은 첫 `ListConfig`만 다시 읽고 복원은 한 번(`TestTransportPolicy`, `TestBlockedHTTP2`, `TestRollbackUnavailableIsNotRetried`). 등록은 처음부터 HTTP/1.1 한 번.
- 남는 한계(ADR-033 한계 2): 독립 설정 RPC는 stream epoch에 묶이지 않고 호출마다 인증서로 판정한다. 두 전송에서 같다.

## 검증하지 않은 것

- 실제 두 PC와 NAT, 장기 실행, HTTP/2를 막고 WSS를 통과시키는 실제 proxy·중간 장비. 시험은 h2를 제안한 ClientHello를 거절하는 시험 서버로 그 상황을 흉내 낸다.
- Windows: `GOOS=windows`로 `cmd/worker` build와 Worker package의 vet만 했다(exit 0, `windows-build.txt`). 실행하지 않았다. Linux에서의 실행은 CI에서 할 일이다.
- CI, 독립 리뷰 두 건, 소유자 승인(ADR-033 ‘승인받는 것’: 새 의존성, 공개 전송 계약의 추가, 인증·session 경계).

## Codex가 쓴 자체 검증 (원문, `f63c00f` 위 미커밋 변경 당시)

### 환경과 명령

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

### 소켓 제약과 추가 확인

gateway 단위 시험은 `bufconn`으로 소켓을 만들고 실제 TLS, HTTP Upgrade, HTTP/2와 gRPC를 쓴다. HTTP hijack 때 read deadline을 해제할 수 있도록 bufconn의 만료 오류를 TCP와 같은 종류로 바꾼다. 처음에는 이 차이 때문에 preface가 끝나기 전에 연결이 닫혔다. TLS peer 시험도 HTTP/1.1에서 ALPN 생략을 허용하도록 고쳤다. CLI 시험에서 발견한 rollback의 옵션 미전달을 고쳤다.

Worker 시험의 저장소 코드는 loopback을 사용한다. 이 환경에서는 bind가 거절되어 Go build cache에 임시 overlay를 만들었다. 시험의 listener와 Worker의 dial을 메모리 소켓에 연결했다. 실제 TCP·DNS·proxy 경로는 검증하지 못했다. 아래 명령에는 모두 `mise exec -- go test -overlay "$GOCACHE/memory/overlay.json"`을 앞에 붙였다. overlay는 배포 코드나 저장소에 포함하지 않는다.

- `-timeout 300s ./internal/worker` 종료 0.
- `-timeout 300s ./...` 종료 1. Worker와 gateway는 통과했다. `cmd/controlplane`의 위 시험과 `internal/controlplane`의 TestEventsNeedASession에서 bind가 거절되었다.
- `-race -timeout 300s ./internal/worker` 종료 1. TestAnEnrollmentRemovesOnlyTheKeyItWasAskedToReplace에서 go-keyring mock의 Set과 Delete 사이 경쟁이 보고되었다. ADR-031의 directory lock을 쓰는 동시 등록 시험이다. 실제 keychain의 동작은 판정할 수 없다. P1-001D 담당자와 재현·판정이 필요하다.
- `-race -run 'TestTransportPolicy|TestBlockedHTTP2|TestForcedWSS|TestRollbackUnavailableIsNotRetried|TestSystemRoots|TestRunBacksOff|TestRunTellsRefusalsFromFaults' ./internal/worker` 종료 0.

### 남은 검증

- 소켓을 열 수 있는 환경에서 overlay 없이 전체 회귀 시험과 race 검사를 다시 실행한다. 오프라인 제약 때문에 전체 make check, 외부 문서·새 버전 조회를 하지 않았다.
- Docker와 PostgreSQL이 있는 곳에서 통합 시험을 실행한다. TestWorkerConnectsThroughTheGateway는 폐기·재접속·추적, TestWorkerConfigTransport는 게시와 보고, 이력·복원과 내려받기, TestWorkerRenewsAndFollowsTheGateway는 갱신·pin 교체, TestUpdatesReplayOverTheStream은 놓친 갱신과 전송을 바꾼 뒤 옛 ACK 거부를 검증하도록 작성했다.
- 실제 NAT·두 PC, 장기 실행, 중간 장비의 h2 차단과 WSS 허용은 확인하지 않았다. P1-001D 최종 변경과 맞춘 뒤 검증, 독립 리뷰 두 건, [소유자 승인](../../../docs/adr/ADR-033.md#승인받는-것)이 남았다.
