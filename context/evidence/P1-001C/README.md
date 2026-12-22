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
| `make supply-chain` | `b602bba`(go.mod·go.sum은 지금과 같음) | 0. govulncheck "No vulnerabilities found", osv 결과 없음. `supply-chain.txt`에는 licence의 집합(ISC 포함)과 `licenses.csv`의 sha256만 있다. 그 파일의 `github.com/coder/websocket,…,ISC` 줄과 같은 sha256은 2차에 `licence-row.txt`로 저장했다 | `supply-chain.txt`, `licence-row.txt` |
| `make check` | `b19d884` | 0 | `make-check-b19d884.txt` |
| `make contract-breaking` | `b19d884` | 0 | `contract-breaking-b19d884.txt` |
| `go test -race -count=1` (위와 같은 package) | `b19d884` | 0 (DATA RACE 0건) | `go-test-race-b19d884.txt` |
| `GOOS=windows GOARCH=amd64 go build -o /dev/null ./cmd/worker && GOOS=windows GOARCH=amd64 go vet ./internal/worker/... ./internal/workertransport/... ./cmd/worker/...` | `b19d884` | 0 | `windows-build.txt` |
| `make docs-check` | 이 기록을 쓴 work tree | `docs-check.txt`의 끝 줄 | `docs-check.txt` |

## 결함과 처리

1. **gateway 시험의 bufconn이 hijack한 WSS 연결을 끊는다 (시험 대역의 결함, 제품 아님).** Codex의 sandbox가 socket을 열 수 없어 harness가 `bufconn`으로 바뀌었다. net/http는 Hijack 때 read deadline을 과거로 두었다가 지운다. bufconn은 과거 deadline에도 `time.AfterFunc`를 걸고, 지우는 `Stop`이 이미 시작된 함수를 막지 못하면 지운 뒤에 pipe가 timeout으로 표시된다. 다음 read가 실패하고 gateway가 WebSocket을 닫아 client는 EOF를 읽는다(기전은 bufconn source를 읽고 세운 설명이다; 아래 A/B가 증거다). 부하(바쁜 process 12개, `-race`, `-count=40`)에서 `0e3ced3`은 실패(`wss-flake-before-0e3ced3.txt`, exit 1), 실제 TCP로 바꾼 뒤 같은 조건에서 통과(`wss-flake-after.txt`, exit 0)했고, 같은 부하에서 gateway package 전체 `-count=5`도 통과했다(이 실행의 출력은 저장하지 않았다: 관찰로만 읽는다). Codex 기록의 "처음에는 이 차이 때문에 preface가 끝나기 전에 연결이 닫혔다"도 같은 현상으로 보인다.
2. **계약 시험의 일부만 두 전송에서 돌았다.** 수용 기준은 같은 schema·인증·replay·fencing 계약 시험이다. heartbeat 응답, lease, 설정 RPC 여섯 가운데 넷(`ListConfig`, `ReportConfig`, `ListConfigRevisions`, `RollbackConfig`), resume 없는 stream, 갱신 응답(`TestTheAnswerSaysASpentKey`, `TestExchangeErrors`, `TestActivationFailureEndsTheStream`)이 gRPC에서만 돌았다. 같은 `bothTransports` seam으로 옮겼고 두 전송 모두 처음부터 통과했다(제품 결함은 없었다; 고치기 전에 실패하는 시험이 없는 이유다).

## 보고된 race의 판정: P1-001D의 시험 대역

`go test -race -run TestAnEnrollmentRemovesOnlyTheKeyItWasAskedToReplace -count=20 ./internal/worker`가 이 branch(`race-repro-p1-001c-0e3ced3.txt`)와 `origin/agent/P1-001D-2`의 `git archive` 사본(`race-repro-p1-001d-58642c3.txt`) **둘 다에서** 재현된다(각각 exit 1, 보고 2건). P1-001C의 변경과 무관하다.

- 두 goroutine: 시험 본체의 `Enroll`(worker_test.go:644, P1-001D 줄 번호)이 `removeKey`(enroll.go:182 → 228) → `osKeyStore.Delete`(keystore.go:130) → go-keyring `mockProvider.Delete`(keyring_mock.go:44–45)에서 map을 읽고 지운다. `readStateFile` hook이 띄운 goroutine의 `Enroll`(worker_test.go:634)은 lock을 얻은 뒤 `chooseKeyStore`(enroll.go:134 → keystore.go:73) → `osKeyStore.Put`(keystore.go:104) → `mockProvider.Set`(keyring_mock.go:20)에서 같은 map에 쓴다.
- 두 접근은 실제로는 state directory의 lock으로 순서가 정해진다. 그 lock은 `flock`(internal/dirlock/dirlock_unix.go:33)이라 race detector가 happens-before로 보지 못한다. go-keyring v0.2.9의 mock은 mutex 없는 map이다. 실제 keychain은 process 밖이라 같은 memory를 나누지 않는다. 따라서 제품 결함이 아니라 시험 대역(mock)과 detector의 한계다.
- 최소 수정(P1-001D branch에서): `internal/worker/keystore.go`가 `keyring.Set/Get/Delete`를 package 변수로 부르게 하고, 시험(helpers_test.go의 `TestMain`)에서 그 변수를 `sync.Mutex`로 감싼 mock 호출로 바꾼다. 또는 시험에서만 쓰는 mutex 감싼 provider. 제품 동작은 바뀌지 않는다.
- detector는 같은 경쟁을 process마다 한 번만 보고하므로 `-count=1` 실행은 통과할 때도 있다(`go-test-race-b19d884.txt`).

## 그 밖의 관찰

- `TestRunBacksOff`가 `0e3ced3`의 race 실행에서 한 번 "attempt 7 came 627ms after …; the ceiling is 80ms"(상한 480ms)로 실패했다. 그때 다른 `-race` 시험이 동시에 돌고 있었다. 이 시험은 `--transport grpc`로 고정되어 WSS와 무관하고, 부하를 준 상태에서 이 branch와 P1-001D 사본 모두 `-count=10` 통과했다(이 두 실행의 출력은 저장하지 않았다: 관찰로만 읽는다. 2차의 `go-test-race-fe4cde0.txt`에서는 통과). 시간에 민감한 시험의 부하 flake로 보고 고치지 않았다.

## 수용 기준 확인 (자체 검증, 독립 리뷰 아님)

- 한 seam: gateway 단위 시험은 `bothTransports`와 `harness.channel`(→ `workertransport.Credentials`)로, 통합 시험은 `transportContract`와 `worker.Transport`로 같은 시험 본문을 전송마다 한 번 실행한다. 복사본이 아니다.
- schema: 설정 RPC 여섯과 `Connect`가 두 전송에서 같은 시험을 통과(gateway 단위, `TestWorkerConfigTransport`).
- 인증: `TestConfigCallsAreAuthenticated`, `TestConnectRefusesWhatTheRegistryRefuses`, `TestWSSUpgrade`(인증서 없음 401, 모르는 CA·TLS 1.2 handshake 거절, 꺼진 서버 404), `TestWSSChecksServer`(서버 확인 callback이 불렸고 handshake가 실패했다는 것만 단언한다. HTTP 요청 수를 세지는 않는다), `TestWSSShutdown`(gRPC peer의 TLS 정보가 그 연결의 인증서).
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

## 2차 (1차 독립 리뷰 뒤)

### 1차 독립 리뷰의 판정 (받은 그대로)

| reviewer | 본 commit | 판정 | 리뷰 파일 |
|---|---|---|---|
| 새 문맥의 Claude reviewer (`claude-opus-5-5`) | `7f055cb` | FAIL (medium 1, low 6) | orchestrator 보관 `P1-001C_claude_1.md` |
| Codex CLI | `7f055cb` | FAIL (medium 3, low 4) | orchestrator 보관 `P1-001C_codex_1.md` |

reviewer의 자리(ADR-027): `482f7c3`(Codex CLI의 구현)의 첫 reviewer는 새 문맥의 Claude, 그 위의 Claude Code commit(merge와 수정)의 첫 reviewer는 Codex CLI다. 아래는 Claude Code의 **자체 검증**이며 2차 독립 리뷰가 아니다.

### commit (모두 Claude Code)

| commit | 내용 |
|---|---|
| `ee4c5f9` | `origin/agent/P1-001D-2`(`28d2295`, P1-001D 6차) merge. 충돌 둘: `docs/runbooks/RECOVERY.md`의 "Worker 인증서가 만료되었다"·"Worker PC를 잃었다"(P1-001D의 문장을 택하고 P1-001C의 HTTP/2가 막힌 PC 문단은 유지), `internal/controlplane/renewal_integration_test.go`의 `TestWorkerRenewsAndFollowsTheGateway`(P1-001C의 `transportContract` 감싸기를 두고 P1-001D의 `lifetime = 30s`와 주석을 받음). context 세 파일은 충돌 없이 P1-001D와 같다 |
| `0cf7c13` | 돌고 있는 Worker의 auto 전송 정책 시험(M-1, Codex M1, L-1, L-2) |
| `3596501` | 강제 WSS도 TLS 단계 오류를 gRPC처럼 돌려준다(L-4, 제품 변경) |
| `3248dc2` | WSS 한도마다의 시험, Upgrade의 정확성, 터널 안의 등록 부재(Codex M2, L-3) |
| `4498420` | 대체된 session이 남기는 것을 두 순서로 PostgreSQL에서 확인(Codex M3) |
| `fe4cde0` | 계약·위협 모델·ADR-033 문서, 의존성 release 재확인(L-5, Codex L1–L3) |
| 이 commit | 이 기록과 증거(Codex L4) |

### 결함마다의 조치

| 결함 | 조치 | 시험 / 근거 |
|---|---|---|
| Claude M-1 · Codex M1 | 닫음 | 시도마다 전송과 시각을 기록하는 fixture(`helpers_test.go`의 `plane.record`, scripted 서버도 WSS를 받음). `TestAutoChoosesTheTransportOfEachAttempt`(ACK 전 Unavailable→WSS 하나, WSS 뒤 gRPC로 복귀, ACK 뒤 Unavailable→gRPC, Internal→gRPC, DeadlineExceeded→WSS, WSS 거절(소진)→gRPC, 답 없는 gRPC→WSS, WSS의 PermissionDenied→ErrRefused), `TestAutoEndsOnARefusalWithoutWSS`, `TestAutoStopsWhileWaitingForWSS`(취소), `TestAutoBacksOffAcrossTransports`(최소·최대·증가, 두 전송의 시도 모두 셈). 빠른 재접속 제한은 기존 `TestAnnouncementsThatComeAndGo`(review3)가 기본값 auto에서 지킨다: 그 경로의 오류는 Unavailable이 아니어서 WSS로 넘어가지 않는다. 새 시험은 아니다 |
| Claude L-1 | 닫음 | w01, w08을 위 시험이 죽인다 |
| Claude L-2 | 닫음 | `TestConfigRefusalIsNotAskedAgainOverWSS`(registry가 거절하면 HTTP/1.1·WSS 시도 0) |
| Claude L-3 | 닫음 | `TestWSSUpgradeIsExact`(query·body·POST 400, `CloseWSS` 뒤 503), `TestWSSDoesNotCarryEnrollment`, 1 MiB는 M2 |
| Claude L-4 | 닫음(제품 변경) | `workertransport` WSS credentials가 TLS handshake를 직접 하고 그 오류를 그대로 돌려준다. `TestPinMismatchIsSaidOnEitherTransport`(두 전송 모두 log에 `fingerprint mismatch`, registry 확인 0). 이전 code에서는 wss 하위 시험이 실패(`pin-mismatch-before-ee4c5f9.txt`). HTTP·WebSocket 단계의 오류는 여전히 고정 문장(ADR-033 결정 4, 한계 1). 보안 동작(연결 거부)은 같다 |
| Claude L-5 · Codex L1·L2 | 닫음 | `api/CONTRACTS.md`, `docs/security/THREAT_MODEL.md` |
| Claude L-6 | 손대지 않음 | context 파일은 orchestrator의 몫(지시) |
| Codex M2 | 닫음 | `TestWSSMessageLimitFromTheWorker`·`…FromTheGateway`(1 MiB는 지나고 넘으면 1009), `TestWSSIdleConnectionEnds`(idle 만료), `TestWSSStalledConnectionEnds`(쓰기 진전 만료, session 정리), `…FromTheWorker`·idle·쓰기 진전 시험 뒤 `Drain`과 goroutine 수 확인(`…FromTheGateway`는 시험의 endpoint를 써서 2차에는 정리를 보지 않았다: 3차에서 두 끝의 goroutine 수를 더했다). 시간 값은 시험에서만 바꾸는 atomic(`wssIdle`, `wssWriteByte`)으로 줄였고 기다림은 모두 기한을 두고 사건을 기다린다. 기존 protobuf 64 KiB·stream deadline 시험은 그대로 |
| Codex M3 | 닫음 | `TestUpdatesReplayOverTheStream`(grpc→wss, wss→grpc): 옛 ACK가 Aborted인 뒤 미수신 update가 남고, 옛 session의 갱신 CSR이 Aborted인 뒤 `worker_control_updates`·`control_seq`·`worker_certificates`가 그대로. 첫 실행 `test-integration-updates-replay-4498420.txt` |
| Codex L3 | 닫음 | 2026-12-22 Go module proxy와 GitHub release 목록: v1.8.17(2026-12-18)이 최신, prerelease 아님 → pin 유지(`dependency-release-check.txt`, ADR-033) |
| Codex L4 | 닫음 | licence 줄(`licence-row.txt`), 저장하지 않은 실행은 "관찰"로 낮춤, Windows 명령을 파일 그대로, `TestWSSChecksServer`의 설명을 단언한 것으로 좁힘(위 1차 기록을 고침) |

library 동작 하나: coder/websocket은 `SetReadLimit(n)`에서 n+1 byte짜리 message를 넘긴 뒤 그다음 읽기에서 1009로 끊는다. 시험은 이 동작을 고정한다(ADR-033 결정 9, CONTRACTS).

### 변형 (사본에서, `round2-mutations/`)

작업 트리가 아닌 `fe4cde0`의 사본에서 하나씩 적용하고 시험한 뒤 되돌렸다(`mut.sh.txt`). 파일마다 변형 diff, 명령, 출력, `exit`가 있다. 모두 잡혔다.

| 변형 | 빼낸 방어 | 잡은 시험 |
|---|---|---|
| w01 | Run의 `!connected` | `TestAutoChoosesTheTransportOfEachAttempt` |
| w08 | Run의 status 조건 | `TestAutoChoosesTheTransportOfEachAttempt` |
| w02b | WSS 시도 전 대기 | `TestAutoBacksOffAcrossTransports` |
| w02c | auto에서 backoff 증가 | `TestAutoBacksOffAcrossTransports` |
| w03 | 설정 명령의 status 조건 | `TestConfigRefusalIsNotAskedAgainOverWSS` |
| l4 | TLS 오류 보존(고정 문장으로 되돌림) | `TestPinMismatchIsSaidOnEitherTransport/wss` |
| m04 / m05 / m06 | Upgrade의 RequestURI / body / method 검사 | `TestWSSUpgradeIsExact` |
| m11 | 종료 중 503 | `TestWSSUpgradeIsExact` |
| m07 | `SetReadLimit(1 << 20)` | `TestWSSMessageLimitFromTheWorker`, `…FromTheGateway` |
| m09 | 터널 안 handler에 등록 API | `TestWSSDoesNotCarryEnrollment` |
| m12 | 안쪽 HTTP/2 `IdleTimeout` | `TestWSSIdleConnectionEnds` |
| m13 | 안쪽 HTTP/2 `WriteByteTimeout` | `TestWSSStalledConnectionEnds` |
| x1 | `Exchange`의 epoch 확인(PostgreSQL) | `TestUpdatesReplayOverTheStream/grpc`, `/wss` |
| x3 | 대체된 session의 `Exchange`가 거절은 하되 쓴 것을 commit | 같음(`a refused acknowledgement changed the state`) |
| x4 | x3 + heartbeat의 epoch 확인 | 같음(`a refused renewal request changed the renewal state`) |

m12·m13의 첫 시도는 compile 오류로 실패해 변형을 고쳐 다시 돌렸다(요약에 적음). x2는 두 번째 치환이 적용되지 않아 x1과 같았으므로 버리고 x4로 대신했다.

### 명령과 결과 (`fe4cde0`, 이 PC, macOS arm64; 다른 리뷰가 돌아 부하가 있음)

| 명령 | 종료값 | 파일 |
|---|---|---|
| `make check` | 0 | `make-check-fe4cde0.txt` |
| `make contract-breaking` | 0 | `contract-breaking-fe4cde0.txt` |
| `go test -race -count=1 ./internal/gateway/... ./internal/worker/... ./internal/workertransport/... ./cmd/...` | 0, DATA RACE 0건 | `go-test-race-fe4cde0.txt` |
| `go test -race -run TestAnEnrollmentRemovesOnlyTheKeyItWasAskedToReplace -count=20 ./internal/worker` | 0, DATA RACE 0건(1차에는 이 branch·P1-001D 모두 exit 1) | `race-repro-p1-001c-fe4cde0.txt` |
| `AEOS_TEST_OWNER=p1-001c-2 GOFLAGS='-count=1 -timeout=20m' make test-integration` | **2**. 실패 하나: `internal/configrepo`의 `TestStagingIsBounded`(아래). 나머지 package는 모두 ok, `internal/controlplane`(WSS 통합 시험 넷 포함)·`internal/gateway`·`internal/worker` ok | `test-integration-fe4cde0.txt` |
| `docker ps -a --filter label=aeos.owner=p1-001c-2` (와 `p1-001c-2-mut`) | 0, 남은 container 없음 | `test-integration-leftover-containers-fe4cde0.txt` |
| `scripts/test-integration.sh -v -run '^TestUpdatesReplayOverTheStream$' ./internal/controlplane` (`4498420`) | 0 | `test-integration-updates-replay-4498420.txt` |
| `go list -m -versions`·`@latest`, `gh api …/releases` | 0 | `dependency-release-check.txt` |
| `make docs-check` | `docs-check-r2.txt`의 끝 줄(이 기록을 commit하기 전 work tree에서) | `docs-check-r2.txt` |
| `git diff --check origin/agent/P1-001D-2...HEAD` | `diff-check-r2.txt`의 끝 줄(그 파일을 더한 다음 commit에서) | `diff-check-r2.txt` |

`TestStagingIsBounded`의 실패는 P1-001C와 무관하고 시간 부하도 아니다. 시험은 고정 시각 2026-12-20T09:00Z에서 시작해 48시간 뒤(2026-12-22T09:00Z)에 sweep을 기대하지만, `open`은 `lastSweep`을 실제 시계(`time.Now`)로 둔다. 실제 시각이 2026-12-22T08:50Z를 넘은 뒤로는 `sweepEvery`(10분)가 차지 않아 sweep이 일어나지 않는다. 같은 시험이 `origin/main`(`6da7b0a`)의 사본에서도 실패한다(`staging-bounded-clock.txt`, 둘 다 exit 1). 이 branch는 `internal/configrepo`를 바꾸지 않았다(`git diff origin/agent/P1-001D-2...HEAD -- internal/configrepo` 비어 있음). 다른 task의 시험이라 고치지 않았다: 시험에서 `s.lastSweep`도 고정 시각으로 두면 된다.

keyring 경쟁: P1-001D 6차의 시험 순서 변경 뒤 `-count=20`에서 재현되지 않는다. 새 시험의 시간 단언은 `TestAutoBacksOffAcrossTransports` 하나다: log에 적힌 대기(지터 ±20%)를 비교하고 실제 간격은 하한(0.8배)만 본다. 부하에서 늦어지는 쪽으로는 실패하지 않는다.

### 남은 위험과 검증하지 않은 것

- 실제 두 PC, NAT, HTTP/2를 막는 실제 중간 장비, Windows 실행은 그대로 미검증.
- 빠른 재접속 제한은 auto에서 도는 기존 시험이 지키지만 WSS 시도와 섞인 경우의 전용 시험은 없다(그 경로는 Unavailable을 거치지 않는다).
- WSS의 HTTP·WebSocket 단계 오류는 계속 고정 문장이다(서버가 보낸 내용을 log에 옮기지 않기 위해).
- `x/net/http2.Server.ServeConn`의 deprecated 상태(ADR-033 한계 3)는 그대로.
- 2차 독립 리뷰, CI, 소유자 승인은 아직 없다.

증거 `.txt`는 `git diff --check`를 지나도록 tab을 공백으로 펴고 줄 끝 공백을 지웠다(내용은 같다). 시간 값과 commit은 각 파일의 첫 줄에 있다.

## 3차 (2차 독립 리뷰 뒤, P1-001D 7·8차의 merge)

2차 독립 리뷰(받은 그대로): 새 문맥의 Claude reviewer(`claude-opus-5-5`) PASS(low 2: N-1, N-2), Codex CLI PASS(low 4: R1–R4), 둘 다 `0d65f51`. 아래는 Claude Code의 자체 검증이며 3차 독립 리뷰가 아니다.

### commit (모두 Claude Code)

| commit | 내용 |
|---|---|
| `1f0691c` | `origin/agent/P1-001D-2`(`581b048`) merge. 충돌은 `context/PROJECT_STATUS.md` 하나(같은 자리의 두 기록 줄, 둘 다 남김). `internal/gateway/server.go`는 충돌 없이 합쳐졌다: WSS 터널의 안쪽 handler도 `handler(rpc, nil, timeout)`이라 `fb4dde5`의 `liveController`·`holdWrites`·설정 호출 기한이 WSS로 온 gRPC 요청에도 걸리고, `wss.go`에는 따로 쓰는 `ResponseController`가 없다. 그래서 WSS 쪽은 고치지 않았다 |
| `e31211b` | `updatesReplay`의 전송 교차 replay 읽기를 P1-001D M17의 꼴(`awaitUpdates`: 기한까지 기다린 뒤 조용한 구간)로 |
| `5e22b9d` | WSS TLS handshake의 10초 상한을 child context로 되살림(Codex R1, 제품), `TestTheHandshakeHasItsOwnBound` |
| `d727427` | `tunnelServer()`와 `TestWSSTimeoutsByDefault`(Codex R2), `TestWSSMessageLimitFromTheGateway`의 정리 확인(Codex R3). 동작 변화 없음 |
| `a596095` | ADR-033(결정 4·9, 검증, 리뷰 표, 승인받는 것 3), THREAT_MODEL 87행(Claude N-1, Codex R1·R3·R4) |
| 이 commit | 이 기록과 증거 |

Claude N-2와 Codex R4의 HANDOFF 두 문장은 orchestrator가 고친다(지시).

### 변형 (`round3-mutations/`)

| 변형 | 빼낸 방어 | 결과 |
|---|---|---|
| r1 | handshake의 child context(= `3596501`의 상태) | `TestTheHandshakeHasItsOwnBound` 실패(30초에 "waited past its own bound") |
| r2a / r2b | idle 2분 → 1분 / 쓰기 진전 lease 둘 → 하나 | `TestWSSTimeoutsByDefault` 실패 |
| r3 | Worker 쪽 `binaryConn.Close`가 아무것도 닫지 않음 | `TestWSSMessageLimitFromTheGateway` 실패. 단 새 goroutine 단언보다 앞의 "endpoint가 끝나지 않았다"에서 잡혔다: 새 단언만으로 잡는 변형은 보이지 못했다 |
| live | HTTPServer가 터널 안쪽에 `handler` 대신 grpc server를 바로 줌(`liveController`·기한을 건너뜀) | `TestAWorkerThatTakesNothingLosesItsStream/wss`, `TestWSSDoesNotCarryEnrollment` 실패 |

### 명령과 결과 (`a596095`, 깨끗한 tree, macOS arm64, load 약 11–14)

| 명령 | 종료값 | 파일 |
|---|---|---|
| `make check` | 0 | `r3-make-check-a596095.txt` |
| `make contract-breaking` | 0 | `r3-contract-breaking-a596095.txt` |
| `go test -race -count=1 ./internal/gateway/... ./internal/worker/... ./internal/workertransport/... ./cmd/... ./internal/enrollment/...` | 0, DATA RACE 0건 | `r3-go-test-race-a596095.txt` |
| `AEOS_TEST_OWNER=p1-001c-3 make test-integration` | **2** | `r3-test-integration-a596095.txt` — 실패 하나: `TestWorkerConnectsThroughTheGateway/wss`(아래). 나머지 package 모두 ok(gatesmoke, gateway, worker, configrepo 포함) |
| `docker ps -a --filter label=aeos.owner=p1-001c-3` (통합 시험 뒤) | 0, container 0개 | `r3-test-integration-leftover-containers-a596095.txt` |
| 같은 시험 다시: `scripts/test-integration.sh -count=8 -run '^TestWorkerConnectsThroughTheGateway$'` | 0 (grpc·wss 각 8회) | `r3-connects-repeat-a596095.txt` |
| `scripts/test-integration.sh -count=25 -run '^TestWorkerConnectsThroughTheGateway$/^wss$'` | 0 (25회) | `r3-connects-wss-repeat-a596095.txt` |
| `make docs-check` | `r3-docs-check.txt`의 끝 줄 | `r3-docs-check.txt` |
| `git diff --check origin/agent/P1-001D-2...HEAD` | `r3-diff-check.txt`의 끝 줄 | `r3-diff-check.txt` |

**`TestWorkerConnectsThroughTheGateway/wss`의 한 번 실패 (원인은 아래 "3차의 원인 조사"에서 찾았다: 시험의 결함. 이 문단의 "gateway를 닫은 뒤 10초 동안 아무 줄도 없다"는 근거 없이 단정한 것이다: 재현에 따르면 그 세 줄은 닫은 뒤의 것으로 읽힌다. 원래 log에는 닫은 시각이 없어 직접 확인하지는 못했다).** "the gateway goes away and comes back" 단계에서 다시 띄운 gateway에 10초 안에 다시 붙지 않았다. 그 Worker의 log(다시 시작한 뒤의 것)는 `Unavailable` 두 줄, `connected` 한 줄이고, gateway를 닫은 뒤 10초 동안 아무 줄도 없다. heartbeat가 250ms이고 답 없는 heartbeat 둘이면 끊으므로, 부하(load 약 12)만으로는 설명되지 않는다. 시간 문제라고 판정하지 않는다. 같은 시험을 33회(두 전송 8회, wss 25회) 다시 돌려 모두 통과했다. 이 시험의 "Worker가 알아챘다" 기다림은 log에 `connecting again`이 있는지만 보는데, 다시 시작할 때의 `Unavailable` 줄이 이미 그 문장을 담고 있어 실제로 알아챘는지를 기다리지 않는다(시험의 약점, 2차까지 통과). 이 시험과 그 code(`gateway_integration_test.go`)는 이번에 바뀌지 않았고, 이번 제품 변경(handshake 10초 상한, merge가 가져온 `liveController`)과의 관계는 확인하지 못했다. 2차(`fe4cde0`)와 1차의 전체 통합 실행에서는 통과했다.

### 남은 위험과 확인하지 못한 것

- 위 간헐 실패의 원인.
- r3의 새 goroutine 단언만으로 잡히는 변형은 보이지 못했다.
- 1·2차의 미검증(실제 두 PC, NAT, 실제 중간 장비, Windows 실행)은 그대로.
- 3차 독립 리뷰, CI, 소유자 승인은 아직이다.

## 3차의 원인 조사 (`TestWorkerConnectsThroughTheGateway/wss`의 실패)

### 원인: 시험의 결함 (재현함)

registry는 `OpenSession`이 끝나면 `connected`라고 하고, gateway는 그 뒤 `Activate`를 거쳐 Hello에 답한다. Worker는 그 답을 받아야 `connected`를 log에 쓴다. 시험의 "And back" 단계는 registry의 `connected`만 기다리고 곧바로 gateway를 닫았다. 닫기가 그 둘 사이에 떨어지면 그 stream은 답을 받기 전에 끊긴다. Worker는 그 stream을 `connected`로 적지 않고, 끊김을 바로 알아채고(`Unavailable`), 다시 띄운 gateway에 붙어 `connected`를 한 번 쓴다. `Run`을 다시 시작할 때 log가 비워지므로 그 log의 `connected`는 하나뿐인데, 시험은 둘을 기다렸다. Worker는 새 gateway에 붙어 있었고 시험은 오지 않을 둘째 줄을 기다렸다.

실패한 실행의 log는 이 설명과 어긋나지 않는다: `connected` 앞에 `Unavailable` 둘이 있고 `connected`는 하나다. 재현한 경합에 따르면 첫 `Unavailable`은 gateway를 닫은 때, 둘째는 새 listener가 서기 전의 dial, 마지막 `connected`는 새 gateway의 것이다. 그러나 이것은 재현한 경합이 받치는 설명이다: 원래 실패의 log에는 Worker의 시각만 있고 gateway를 닫고 다시 띄운 시각이 없어, 각 줄이 어느 listener에서 나왔는지는 직접 확인하지 못했다(3차 리뷰 Codex N3). 앞 문단의 "닫은 뒤 10초 동안 아무 줄도 없다"도 같은 까닭으로 근거가 없었다.

결정적 재현(`round3b-cause/`, 사본에서만, commit하지 않음): gateway가 session을 연 뒤 120 ms 늦게 Hello에 답하게 한 사본(`repro-patch-copyA.diff.txt`. 그 안의 주석 "200ms"는 처음 시도의 값으로, 120 ms로 바꿀 때 주석은 고치지 않았다: 실제로 자는 것은 `time.Sleep(120 * time.Millisecond)`이다)에서 그때의 시험은 **8번 중 8번** 같은 문장("the Worker did not connect again")과 같은 log 모양으로 실패했다(grpc 4, wss 4; `repro-old-test-delay120.txt`). 고친 시험은 같은 지연에서 8번 중 8번 통과(`repro-fixed-test-delay120.txt`, exit 0). 첫 시도의 200 ms는 Worker의 첫 heartbeat(250 ms)가 Hello 뒤에 쌓여 gateway가 그 stream을 flood로 끊었고, 그 때문에 생긴 `connected`가 더 있어 시험이 통과했다(`repro-old-test-delay200-flood.txt`): 그래서 120 ms로 했다. 이 경합은 전송과 무관하다(grpc도 실패). wss에서만 한 번 보인 것은 창이 우연히 그쪽에 걸린 것으로 본다.

### 배제한 후보와 근거

- (a) WebSocket 닫기가 기다림에 걸린다: library v1.8.17의 `Close`는 close frame 쓰기 5초, 답 기다리기 5초, goroutine 기다리기 15초의 기한을 둔다. Worker의 `binaryConn.Close`는 `CloseNow`를 먼저 불러 기다리지 않는다. 새 시험 `TestAVanishedGatewayIsNoticedOnEitherTransport`(proxy가 연결을 조용히 끊거나 FIN만 보냄, close frame·GOAWAY 없음)로 쟀다: 다음 dial까지 silent 최대 0.227 s(grpc)·0.222 s(wss), FIN 최대 0.024 s(`-race -count=30`, load 약 21, `r3b-vanish-race-count30.txt`). `CloseNow` 대신 기다리는 `Close`로 바꾸면 wss/silent가 1.2 s가 되어 시험이 잡는다(`mut-v1-graceful-close.txt`, exit 1). `mut-v1-graceful-close-times.txt`는 시간만 보려고 그 앞에 돈 실행이다: 그때 시험의 한도는 `2*testInterval + 3s`(3.2 s)여서 1.2 s로도 통과했고 package가 ok로 끝났다. 그 측정을 보고 한도를 1초로 줄였으며(`b0833bc`), 줄인 한도로 다시 돌린 것이 `mut-v1-graceful-close.txt`다. 실패한 실행의 log에는 gateway를 닫은 시각이 없어, Worker가 닫힌 바로 그때 `Unavailable`을 적었는지는 그 log로 확인할 수 없다: 닫는 시각을 함께 적은 재현(`round3b-cause/repro-old-test-delay120.txt`)에서는 그랬다.
- (b) gateway를 내리는 순서가 연결을 반쯤 열어 둔다: 위 silent 경우가 바로 TCP가 열린 채 쓰기는 성공하고 답이 없는 경우다. heartbeat의 침묵(두 간격)이 두 전송에서 끊는다. 침묵 timer를 없애면 silent 두 경우가 10초 안에 다시 dial하지 않아 시험이 잡는다(`mut-v2-no-silence-timer.txt`).
- (c) 이번 round의 변경: 재현은 WSS handshake를 쓰지 않는 grpc에서도 같고, 원인은 Hello 답의 시점이다. `0d65f51` 사본에 같은 지연을 넣으면 P1-001D가 `fb4dde5`에서 고친 gateway panic(handler가 끝난 뒤 `holdWrites`)이 먼저 나서 비교할 수 없었다(`repro-0d65f51-delay120.txt`). 그 panic은 merge로 들어온 `liveController`가 막는 것이다.
- (d) 지적한 약점("알아챘다"가 앞의 `Unavailable` 줄에 맞음)은 재현한 경합에서는 원인이 아니었다(재현에서 그 줄들은 닫은 뒤의 것이었다. 원래 실패의 log에는 닫은 시각이 없어 그 순서를 직접 되짚을 수 없다). 그러나 같은 꼴의 약점이므로 함께 고쳤다.

### 고친 것

- `bd37113`: 시험은 gateway를 닫기 전에 Worker 자신의 `connected`를 기다리고, 닫는 때부터 `connecting again`과 `connected`를 세어 각각 하나 더(그리고 registry의 connected)를 요구한다. 옛 listener와 Upgrade한 연결은 닫혔으므로 그 뒤의 `connected`는 새 gateway의 것이다. 새 gateway를 띄우지 않는 변형(t1)은 여전히 실패한다(`mut-t1-gateway-not-back.txt`).
- `b0833bc`: `TestAVanishedGatewayIsNoticedOnEitherTransport`(위). 제품 code는 바꾸지 않았다. ADR-033의 결정과 "승인받는 것"은 바뀌지 않는다.

### 명령과 결과 (3차 b)

| 명령 | 종료값 | 파일 |
|---|---|---|
| `scripts/test-integration.sh -count=30 -run '^TestWorkerConnectsThroughTheGateway$' ./internal/controlplane` (부하: vanish `-race -count=30`과 다른 통합 package를 함께, load 약 21) | 0 (두 전송 각 30회) | `r3b-connects-count30.txt` |
| `go test -race -count=30 -v -run '^TestAVanishedGatewayIsNoticedOnEitherTransport$' ./internal/worker` (같은 때) | 0 | `r3b-vanish-race-count30.txt` |
| `go test -race -count=1 ./internal/gateway/... ./internal/worker/... ./internal/workertransport/...` (`b0833bc`) | 0, DATA RACE 0건 | `r3b-go-test-race-b0833bc.txt` |
| `scripts/test-integration.sh -race -count=1 -run '^TestWorkerConnectsThroughTheGateway$' ./internal/controlplane` (`b0833bc`) | 0, DATA RACE 0건 | `r3b-connects-race-b0833bc.txt` |
| `AEOS_TEST_OWNER=p1-001c-3b make test-integration` (`2c9fbd6`, 깨끗한 tree) | 0 | `r3b-test-integration-2c9fbd6.txt` |
| `docker ps -a --filter label=aeos.owner=p1-001c-3b` (그 뒤) | 0, container 0개 | `r3b-leftover-containers-2c9fbd6.txt` |
| `make check` (`2c9fbd6`) | 0 | `r3b-make-check-2c9fbd6.txt` |
| `make docs-check` (`2c9fbd6`) | 0 | `r3b-docs-check-2c9fbd6.txt` |
| `git diff --check origin/agent/P1-001D-2...HEAD` | `r3b-diff-check.txt`의 끝 줄 | `r3b-diff-check.txt` |

부하를 주려고 함께 돌린 `scripts/test-integration.sh -count=2`(enrollment, gateway, configrepo와 그 script가 붙이는 나머지 package)는 판정에 쓰지 않았다. `-count=2`로 같은 DB에서 두 번 돌면 project 이름이 겹치는 tenant 시험과 configrepo의 10분 기한이 실패했고, 부하로서 할 일을 마친 뒤 멈췄다(scratchpad에만 있다).

## 증거의 경로를 가렸다 (3차 리뷰 Codex N1, Claude L3-1)

공개 저장소이므로 이 directory(`context/evidence/P1-001C/`만)의 출력에서 이 PC의 계정 이름이 든 home 경로와 기계마다 다른 임시 directory를 script로 기계적으로 바꿨다. 규칙(위에서부터 먼저 적용):

| 바꾼 것 | 바꾼 꼴 | 곳 |
|---|---|---|
| 이 저장소의 worktree 경로(`<home>/project/ai-engineering-os/.claude/worktrees/<이름>`)와 checkout 경로 | `<repo>` | 60 |
| Claude 세션의 scratch directory(`/private/tmp` 아래 `claude-<uid>`의 `scratchpad`) | `<tmp>` (그 아래의 상대 경로는 그대로) | 30 |
| 그 밖의 `/tmp` 아래 `claude-<uid>`, `/var/folders` 아래의 임시 directory, `/private/tmp` | `<tmp>` | 0 |
| 남은 home(`/Users` 또는 `/home` 아래의 계정 directory: mise·Go의 설치와 module cache, osv cache) | `$HOME` (그 아래는 그대로) | 100 |

13개 파일, 190곳. 상대 source 경로, 의존성 version, 줄 번호, 시각, exit code, test 이름과 출력은 바꾸지 않았다. 바꾸기 전의 파일은 이 branch의 앞선 commit(`9833e11`)에 그대로 남아 있다. 확인(`mask-check.txt`, README도 포함해 directory 전체): 위 경로 꼴의 grep 0건, 계정 이름은 공개된 Go module·저장소 이름 `heracles-jo` 안에만 있다(가린 때 792곳, 3차 low의 출력을 더한 `429b431`에서 838곳: `mask-check.txt`는 그때의 수다. 그 뒤에 더한 출력으로 수는 더 늘었고 모두 공개된 Go module 경로다), host 이름 0건. 이 뒤에 저장하는 출력도 같은 규칙으로 가린 뒤 저장한다.

가린 script는 scratch에 두었다(그 정규식 자체가 위의 경로 꼴을 담아, 저장하면 확인 grep에 걸린다: 규칙은 위 표 그대로다). 이 README와 `mask-check.txt`는 규칙 자체를 적으므로 대상에서 뺀다. 그 뒤 저장한 3차 low의 출력(`r3c-*`, `round3c-mutations/`)도 같은 script로 가린 뒤 저장했다.

## 실제 Mac 두 대에서의 WSS (2026-12-22, `9833e11`의 binary, orchestrator가 맡긴 실행)
위 절들의 "미검증: 실제 두 PC"는 이 실행으로 일부 채워졌다. 기록은 [two_mac_wss/two_mac_wss_run.md](two_mac_wss/two_mac_wss_run.md)(출력 27개 파일, 저장 전에 계정·host·IP·경로를 가렸다). 작성 쪽의 실행이다: 독립 리뷰가 아니다. 제품 code는 `9833e11`과 같다(그 뒤의 commit은 test·증거·기록만 바꿨다: `git diff 9833e11..HEAD -- '*.go' ':!*_test.go'`가 비어 있다).

| # | 본 것 | 판정 |
|---|---|---|
| 1 | 두 번째 Mac의 Worker를 `--transport wss`로 등록·실행: Worker 로그 `connected` `"transport":"wss"`, `/v1/workers`의 connected, heartbeat 모두 ACK | PASS |
| 2 | gRPC Worker(Mac 1)와 WSS Worker(Mac 2) 사이의 설정 동기화 양방향: 게시 → 적용 보고 12.6 s, 16.1 s | PASS |
| 3 | `--transport auto`로 다시 실행: gRPC로 붙음 | PASS |
| 4 | fallback: ClientHello의 ALPN에 h2가 있는 연결만 끊는 relay(python 표준 library, TLS를 끝내지 않는다) 뒤에서 `grpc` 강제는 30초 동안 연결 0, `auto`는 `next attempt uses WSS` 뒤 약 2초 만에 wss로 붙고 heartbeat가 이어짐 | PASS |
| 5 | 끊김: gateway(이 실행의 container만)를 25초 멈췄다 다시 띄움, 터널을 끊었다 다시 엶: 두 번 모두 wss로 다시 붙음(재개 요청부터 약 6.9 s) | PASS |
| 6 | 폐기: 거부되고 exit 1, 재시도(wss, auto)도 거부·exit 1. auto는 거부 뒤 WSS로 다시 시도하지 않음 | PASS |

여전히 미검증: 실제 NAT와 HTTP/2를 막는 실제 중간 장비(4는 만든 조건이다: TLS 연결을 끊는 실패만 보았고 `DeadlineExceeded`·무응답 경로는 보지 않았다), Windows, WSS 경로의 rollback·인증서 갱신 중 전송 교체·한도·장시간 실행. 관찰 셋(결함으로 단정하지 않았다): dev Compose에는 `--gateway-wss`가 없어 사본의 Compose 정의에만 더했다(`two_mac_wss/00_compose_wss_change.diff`: 이 저장소의 Compose는 바꾸지 않았다), 일시 장애 뒤 `auto`의 첫 성공이 WSS면 그 stream이 끝날 때까지 WSS에 머문다(ADR-033 결정 6대로), 서버 로그에는 전송이 보이지 않는다.

## 3차 low의 마감 (HEAD `c0145c4`, 2026-12-22)

- Codex N2: `vanish_test.go`가 이제 gateway가 본 전송(자르기 전 `[tr]`, 다시 붙은 뒤 `[tr tr]`), FIN이 실제로 나갔는지(`CloseWrite` 오류면 실패, FIN 수: fin이면 1 이상, silent면 0), 그리고 둘이 다르게 알아채짐(FIN은 한 interval 0.1 s 안, silent는 반 interval 0.05 s 뒤)을 본다. 한도의 근거: 측정은 FIN 0.011–0.027 s, silent 0.209–0.227 s(부하 약 12–21). FIN 한도 0.1 s는 측정의 네 배 가까이이고, 부하는 알아챔을 늦출 뿐이므로 silent의 아래 한도는 부하로 깨지지 않는다(silent는 침묵 타이머만 알아챌 수 있고 마지막 답은 자르기 전 한 interval 안에 왔으므로 최소 한 interval 뒤다). 변형(사본에서, `round3c-mutations/`): reviewer의 둘(n2a 모든 연결에 gRPC credentials → wss 경우가 "the gateway saw [grpc]"로 실패, n2b 모든 경우 silent → fin 경우가 "no FIN was sent"로 실패), n2c(FIN을 세되 보내지 않음 → 0.216 s로 "not within an interval" 실패), v1·v2 다시(모두 exit 1).
- **그 뒤의 정정 (orchestrator, 같은 날):** FIN과 silent를 가르는 두 시간 한도(0.1 s 안, 0.05 s 뒤)를 **Worker가 스스로 적는 이유**의 확인으로 바꿨다. 0.1 s는 이 PC에서의 측정의 네 배일 뿐이라 느린 CI 장비에서 흔들릴 수 있다고 보았다. 지금의 단언: silent 뒤에는 Worker의 `disconnected; connecting again` 줄의 `error`가 `no answer to the last heartbeats`(침묵 timer, `client.go`의 `errStalled`)이고, FIN 뒤에는 그것이 아니다. 시간 한도는 1 s 하나만 남는다(`CloseNow`와 기다리는 close를 가른다). 위 문단의 "한 interval 안 / 반 interval 뒤"와 n2c의 실패 문구는 바꾸기 전의 것이다. 다시 본 것: 부하 아래 `-race -count=20` exit 0(`r3d-vanish-race-count20-loaded.txt`), FIN을 세되 보내지 않는 변형은 사본에서 exit 1("after a FIN the Worker says the silence ended the stream", `round3c-mutations/mut-n2c-fin-counted-not-sent-r3d.txt`). reviewer의 두 변형(n2a, n2b)이 걸리는 단언(전송, FIN 수)은 그대로다: 다시 돌리지는 않았다.
- **그 확인에서 나온 것 (Codex, `b4e6832`):** 이유의 단언이 log 전체를 뒤져, 첫 stream 전에 침묵으로 끝난 시도가 있으면(느린 장비에서 생길 수 있다) FIN 경우가 그 줄 때문에 잘못 실패할 수 있었다(reviewer가 첫 시도를 300 ms 늦춰 재현). 자른 뒤에 쓰인 첫 `disconnected` 줄만 읽게 고쳤다. FIN이 두 interval 동안 읽히지 않으면 침묵으로 끝나는 것은 제품의 정한 동작이고(`client.go`의 `why`), 그때는 이 test가 실패한다: 남은 민감함으로 적어 둔다. 다시 본 것: 사본에서 경우마다 첫 시도를 300 ms 늦추면 고치기 전의 test는 FIN 경우 둘이 실패하고(3/3, `round3c-mutations/r3e-delayed-first-attempt-before.txt`) 고친 test는 통과한다(3/3, `…-after.txt`). 부하 아래 `-race -count=20` exit 0(`r3e-vanish-race-count20-loaded.txt`).

| 명령 | 파일 | exit |
|---|---|---|
| `go test -race -count=10 -v -run TestAVanishedGatewayIsNoticedOnEitherTransport ./internal/worker/` | `r3c-vanish-race-count10.txt` | 0 |
| 같은 것, gateway·configrepo·configsync의 `go test -race`를 동시에 돌린 부하 아래 | `r3c-vanish-race-count10-loaded.txt` | 0 |
| `go test -count=1 ./internal/worker/... ./internal/gateway/... ./internal/workertransport/...` | `r3c-go-test-c0145c4.txt` | 0 |
| `mise exec -- make check` | `r3c-make-check-c0145c4.txt` | 0 |
| `make docs-check` | `r3c-docs-check-c0145c4.txt` | 0 |
| `git diff --check origin/agent/P1-001D-2...HEAD` | `r3c-diff-check.txt` | 0 (commit 직전, staged 포함) |

이 검증은 작성자 자신의 것이며 독립 리뷰가 아니다.
