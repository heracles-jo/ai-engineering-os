# P1-001B 증거

- Task: P1-001B Worker mTLS stream과 heartbeat · 결정: [ADR-013](../../../docs/adr/ADR-013.md) (제안) · 날짜: 2026-12-19
- 환경: macOS arm64, Go 1.27.5, PostgreSQL 18.7 (digest 고정 container), buf 1.76.0, protoc-gen-go 1.36.12, protoc-gen-go-grpc 1.6.2, grpc v1.86.0, go-keyring v0.2.9, oasdiff v1.46.0, OpenSSL(smoke에서 fingerprint 대조와 TLS version 확인)
- 모든 검증은 구현한 같은 세션이 했다. **독립 검증이 아니다.**
- 이 directory의 출력에는 code, passphrase, 세션 token, private key, DB password가 없다. smoke 출력은 UUID·시각·fingerprint·port·임시 경로를 가렸다.

## 수용 기준과 증거
| 기준 | 증명한 테스트 | 계층 |
|---|---|---|
| mTLS 없는 접속 거부 | `TestConnectRequiresAClientCertificate`(인증서 없음, 다른 CA의 인증서), `TestConnectRefusesWhatTheRegistryRefuses`(CA 서명은 맞지만 registry가 거부), `TestListenerRefusesOldTLS`(TLS 1.2), `TestHandlerServesEnrollmentOnly`(gateway에서 REST API는 404), `TestWorkerConnectsThroughTheGateway`(실제 DB: 인증서 없는 stream → `Unauthenticated`), smoke 5번 | gateway + fake registry, HTTP + DB + gateway + Worker library, binary |
| protocol version 불일치 종료 | `TestHelloIsCheckedBeforeASessionOpens`(모르는 version·빈 version → `FailedPrecondition`, 접속 기록이 열리지 않는다), `TestRunTellsRefusalsFromFaults`(Worker는 다시 시도하지 않고 `ErrIncompatible`로 끝난다), `TestSupported` | gateway, Worker library |
| heartbeat 끊김 감지 | 서버: `TestLease`(heartbeat가 lease를 늘리고, 멈추면 `DeadlineExceeded`), `TestWorkerSessionLease`(DB: 마지막 heartbeat가 60초를 넘으면 `connected`가 false). Worker: `TestRunReconnectsWhenHeartbeatsGoUnanswered`(응답이 두 간격 없으면 끊고 다시 붙는다), `TestRunReconnects`, `TestRunBacksOff`. 양쪽: `TestWorkerConnectsThroughTheGateway`(gateway를 닫았다 다시 열면 Worker가 다시 붙는다), smoke 7번(서버 process를 멈췄다 다시 띄움) | gateway, DB, Worker library, binary |
| 폐기 후 접속 실패 | `TestStreamEndsOnAProtocolViolationOrARefusal`(연결 중 registry가 거부 → 다음 heartbeat에서 `Unauthenticated`), `TestRunStopsWhenRevoked`, `TestRevokedWorkerHasNoSession`(DB: 폐기된 인증서는 접속 기록을 열지도 이어 가지도 못한다), `TestWorkerConnectsThroughTheGateway`(연결 중 폐기 → `ErrRefused`로 끝남, 다시 띄워도 거부), smoke 6번(폐기 12초 뒤 Worker process가 exit 1) | gateway, Worker library, service + DB, 전체, binary |
| Worker가 서버를 먼저 확인한다 | `TestEnrollChecksTheServerFirst`(다른 서버의 pin, pin 없이 self-signed, 만료된·아직 유효하지 않은 인증서: 모두 code를 보내지 않는다), `TestSystemRoots`(운영자 인증서 방식), `TestRunAfterTheGatewayCertificateChanged`(`trust-server`), `TestInitIdentity`·`TestLoadIdentityRefusals`·`TestLoadOperatorIdentity`, smoke 3·8번 | Worker library + 실제 gateway, 단위, binary |
| private key 보관 | `TestKeyStorage`(keychain 우선, 없으면 0600 파일, `os`를 요구했는데 없으면 code를 쓰지 않고 실패, 보호 수준 보고), `TestKeyStorageChecksTheKeychain`(key를 돌려주지 않는 keychain에는 사본을 남기지 않는다), `TestEnroll`, `TestEnrollRefusedOrAnsweredWrongly`·`TestEnrollThatCannotBeRecorded`(실패하면 key가 남지 않고, 바꾸려던 등록은 그대로 동작한다), `TestRunNeedsAUsableEnrollment`, `TestReadRefusesAnExposedFile` | Worker library (keychain은 go-keyring의 mock), 단위 |
| 접속 기록과 `connected` | `TestWorkerSession`(epoch, 대신한 stream·닫힌 stream은 쓰지 못한다), `TestDatabaseGuardsWorkerSessions`(RLS: 인증서 없이는 쓰지 못한다, 다른 tenant는 읽지 못한다, 옮기거나 지울 수 없다), `TestListShowsTheSession`, `TestDrain`, smoke 4·7·9번 | service + DB, DB, handler, gateway, binary |
| 비밀이 log·인자·파일·DB에 없다 | `TestWorkerConnectsThroughTheGateway`(gateway와 Worker의 log), `TestEnroll`(`worker.json`, 요청에 key 없음), `TestEnrollArguments`(code는 환경 변수나 표준 입력), `TestGatewayCommands`(출력에 key 없음), `TestErrorLog`, smoke 10번(세 log와 모든 행의 dump에서 code·passphrase·key 0건) | 전체, Worker library, 명령, binary |
| AT-028: 계약에서 생성한 코드 | `make gen-check`(`api/gen`이 `worker.proto`에서 다시 생성한 것과 같다. 일부러 한 줄을 더하면 실패하는 것을 확인했다), 위의 모든 gateway·Worker 테스트가 생성된 message로 통신한다 | 계약, 전체 |

Worker 쪽 테스트(`internal/worker`)는 가짜 Control Plane에 붙는데, 그 gateway는 제품의 `internal/gateway`이고 registry와 등록 응답만 가짜다. `TestWorkerConnectsThroughTheGateway`는 전부 실제다: PostgreSQL, 제품의 router와 gateway, Worker library. 두 번째 Worker는 같은 PC의 다른 state directory다.

## 실행한 명령과 결과
| 명령 | 결과 | 출력 |
|---|---|---|
| `mise exec -- make check` | exit 0 (`gen-check` 포함, validator: 23 NOT_RUN, 6 PARTIAL, 1 PASSED) | [make_check_local.txt](make_check_local.txt) |
| `mise exec -- make test-integration` | exit 0 | [test_integration_local.txt](test_integration_local.txt) |
| `TZ=America/New_York mise exec -- make test-integration` | exit 0 | [test_integration_tz_local.txt](test_integration_tz_local.txt) |
| `GO=go mise exec -- scripts/test-integration.sh -race` | exit 0 | [race_integration_local.txt](race_integration_local.txt) |
| `mise exec -- go test -race -count=1 ./internal/... ./api/... ./cmd/...` | exit 0 | [race_local.txt](race_local.txt) |
| `mise exec -- make contract-breaking` (base `origin/main`) | exit 0, 깨는 변경 없음 | [contract_breaking_local.txt](contract_breaking_local.txt) |
| 변형 검사 (보호 조건을 하나씩 망가뜨림) | 132개 모두 검출(본 실행 130개 + 잘못 쓴 변형 2개를 고친 추가 실행), 원본 복원 확인 | [mutation_check.txt](mutation_check.txt) |
| 실제 binary smoke (`ca init` → `gateway init` → serve → Worker 2개 등록·접속 → 폐기 → 서버 재시작 → `gateway rotate` → `trust-server`) | exit 0 | [smoke_local.txt](smoke_local.txt) |
| vacuum lint (`make contract-check`에 포함) | 100/100 | make_check_local.txt |
| CI run 50499372487 (commit `1e63aea`) | Linux amd64 success (`make check`, `make test-integration`, `make contract-breaking`), macOS arm64 success | GitHub Actions |

변형 검사를 뺀 나머지는 검토 지적을 고친 뒤의 최종 소스에서 돌린 결과다. 변형 검사의 본 실행도 최종 소스에서 돌렸다.

### 실제 binary smoke에서 본 것
`bin/controlplane`과 `bin/worker`를 실제로 띄웠다. Worker key는 `--key-storage file`로 임시 directory에 뒀다(사용자의 login keychain을 건드리지 않는다).

1. `gateway.pem`은 0600, fingerprint는 openssl이 계산한 값과 같고, 용도는 server 인증뿐이다. `gateway init`을 두 번 하면 거부한다.
2. CA 없이 `--gateway-addr`을 주면 서버가 시작하지 않는다.
3. 틀린 fingerprint와 fingerprint 없는 등록은 code를 보내기 전에 실패하고 state directory에 아무것도 남기지 않는다. 그래서 같은 code가 맞는 fingerprint로는 통했다. 쓴 code는 다시 통하지 않는다.
4. Worker 둘이 붙고 목록에 `connected=true`, version, OS, `key_protection.weak`가 나온다. 15초 뒤 `lastSeenAt`이 움직인다.
5. gateway는 TLS 1.2를 거부하고, REST 경로 넷은 404다.
6. 연결 중인 Worker를 폐기하면 12초 뒤 process가 스스로 exit 1로 끝나고, 다시 띄워도 바로 끝난다. 다른 Worker는 그대로다.
7. 서버를 SIGTERM으로 멈추면 열린 접속 기록이 0개가 되고, 다시 띄우면 Worker가 다시 붙는다(epoch 2).
8. `gateway rotate` 뒤 Worker는 새 인증서를 거부하면서 끝나지 않고 계속 시도한다. `trust-server` 뒤 다시 띄우면 붙는다.
9. Worker를 멈추면 lease를 기다리지 않고 바로 `connected=false`다.
10. 세 log와 DB 전체 dump에 code, passphrase, DB password, key PEM이 없다. server log에 ERROR가 없다.

**smoke가 찾은 결함 1건**: 서버가 멈출 때 gateway 연결을 닫자마자 DB를 닫아서, stream이 "끊김"을 쓰지 못했다. 다시 뜬 서버는 돌아오지 않은 Worker를 60초 동안 연결된 것으로 보여 줬다. 서버가 stream의 기록을 기다리게 고쳤고(`gateway.Server.Drain`, `TestDrain`) smoke에 확인 줄을 넣었다(7번의 "sessions the server left open: 0").

smoke script의 첫 실행은 script 자체의 잘못(curl 인자 조립)으로 첫 사용자 생성이 400이었다. 그 출력은 증거로 쓰지 않았다.

### 변형 검사
보호 조건 132개를 하나씩 없애거나 뒤집고, 지정한 테스트가 실패하는지 봤다. 단위 105개, 통합 27개. 대상: `internal/gateway/server.go`·`identity.go`, `internal/worker/state.go`·`keystore.go`·`enroll.go`·`client.go`, `internal/enrollment/session.go`·`enrollment.go`(접속 기록 부분), migration 00005, `internal/controlplane/workers.go`, `internal/keyfile/keyfile.go`, `internal/workerproto/workerproto.go`, 두 binary의 `main.go`.

- script는 build 실패를 "검출"로 세지 않는다. 실행을 되풀이하며 compile되지 않거나 소스와 맞지 않는 변형을 고쳤다. 보관한 본 실행에서도 2개가 그랬고(하나는 pattern 불일치, 하나는 compile 실패), 고쳐서 따로 돌린 결과가 파일 끝에 있다. 둘 다 검출.
- **변형 검사가 찾은 테스트 공백 1건**: keychain이 key를 받고는 돌려주지 않을 때 그 사본을 지우는 코드에 테스트가 없었다. go-keyring의 mock으로는 그 상황을 만들 수 없어서, keychain을 테스트가 바꿔 끼울 수 있게 하고(`keychain` 변수) `TestKeyStorageChecksTheKeychain`을 넣었다.
- 뺀 변형 1개: `Connect`가 stream을 열 때의 인증서 확인만 없애는 변형은 전체 테스트에서 결과가 같다. 바로 뒤의 scope 대조와 DB의 정책이 같은 Worker를 거부하기 때문이다. 그 확인 자체는 단위 변형(`TestConnectRefusesWhatTheRegistryRefuses`)이 검출한다.
- 통합 변형의 기준 실행(변형 없는 소스)이 한 번 실패했다: `TestWorkerConnectsThroughTheGateway`가 "두 번째 Worker가 첫 번째를 밀어냈다"로. 원인은 테스트였다. heartbeat 간격을 50ms로 줄여 놓아서, DB가 100ms 넘게 걸리면 Worker가 (설계대로) 끊고 다시 붙는 그 순간을 테스트가 "밀려났다"로 읽었다. 간격을 250ms로 늘리고, 순간의 `connected` 대신 gateway와 Worker의 log에 "대신함"이 없는지를 보게 고쳤다. 고친 뒤 `-race`로 6회 반복(동시에 다른 테스트로 부하를 걸고) 모두 통과했고, 보관한 본 실행의 기준 실행은 exit 0이다.
- 변형하지 않은 것: `serve`의 종료 순서(smoke로만 본다), 등록 요청의 proxy 설정, TLS handshake 자체와 gRPC(library), 생성된 코드.

### 검토
같은 세션의 reviewer agent(읽기 전용)가 구현을 읽었다. **독립 검토가 아니다.** 인증 우회는 찾지 못했다고 보고했다. critical·high 없음. 결함 8건(medium 2, 그 아래 6), 문서 불일치 4건, 테스트가 없는 동작 11건, 흔들릴 수 있는 테스트 5건.

| 지적 | 처리 |
|---|---|
| (medium) 서버가 등록을 끝낸 뒤 Worker가 인증서나 `worker.json`을 쓰지 못하면 새 key가 남는다. `--replace`에서는 인증서를 먼저 덮어써서 옛 등록까지 깨진다 | 고침: 인증서 파일 이름을 key id로 하고(`<key id>.crt`) `worker.json`의 rename 한 번으로 넘어간다. 실패하면 새 key와 인증서를 지운다. `TestEnrollThatCannotBeRecorded` |
| (medium) 인증서를 가진 쪽이 heartbeat를 쏟아부으면 하나마다 DB transaction 둘이 든다. 빈도 제한이 없다 | 고침: 앞의 heartbeat(또는 Hello)에서 5초 안에 온 heartbeat는 registry에 닿기 전에 stream을 끝낸다(`ResourceExhausted`). `TestHeartbeatsThatFloodEndTheStream`. stream을 계속 다시 여는 것은 남았다(ADR-013 한계 10번) |
| gateway listener에 TLS handshake 제한 시간이 없을 수 있다 (reviewer도 확인하지 못한 의심) | **결함 아님**: Go 1.27.5의 `net/http` 소스에서 확인했다. `ReadHeaderTimeout`(5초)이 handshake 제한으로도 쓰인다(`Server.tlsHandshakeTimeout`). ADR에 적었다 |
| listener의 오류 log를 전부 debug로 보내서 handler의 panic까지 가려진다 | 고침: handshake와 HTTP/2 framing 오류만 debug, 나머지는 error. `TestErrorLog` |
| 종료 때 stream 기다림과 API 종료가 10초를 나눠 쓴다. gateway에서 진행 중이던 등록이 끊긴다 | 앞의 것은 고침(각각 10초). 뒤의 것은 한계 14번에 적었다 |
| key 파일을 놓을 때 hard link에 기댄다. 권한 검사가 마지막 경로 요소만 본다 | 한계 22번 |
| 등록 요청은 환경의 proxy를 무시하고 stream은 따른다 | 고침: 둘 다 따른다. 테스트는 없다 |
| Hello 전에 stream을 닫으면 `Unknown`이 된다. 접속 기록을 연 직후 응답을 잃으면 60초 동안 연결된 것으로 남는다 | 앞의 것은 고침(`InvalidArgument`, 테스트 추가). 뒤의 것은 한계 14번 |
| 문서 불일치 4건: 계약 문서의 status 표에 `ResourceExhausted`가 없다, runbook이 깨진 `gateway.pem`의 `rotate` 거부를 말하지 않는다, ADR의 "seq는 1부터"(코드는 0보다 크면 받는다), 종료 주석 | 모두 고침 |
| 테스트가 없는 동작 11건 | 6건 추가: TLS 1.2 거부, 아직 유효하지 않은 pin 인증서, 남이 쓸 수 있는 인증서 파일, 등록 뒤 기록 실패, heartbeat 빈도, Hello 전 종료. 1건은 이미 있었다(`Unimplemented` → `ErrIncompatible`). 남긴 4건: 재개된 TLS handshake에서의 pin 확인과 handshake 제한 시간(Go library의 동작), `serve`의 종료 순서(smoke로만), 실행 중 gateway 인증서 만료(한계 24번) |
| 흔들릴 수 있는 테스트 5건 | Worker 테스트의 heartbeat 간격을 40ms에서 100ms로, backoff 재시작의 상한을 두 배로 늘렸다. lease 상한이 느슨한 것과 하한만 보는 테스트 하나는 그대로 뒀다(한계 25번) |

고친 뒤 위 표의 명령을 전부 다시 돌렸다.

## 증명하지 않은 것
- **AT-004는 PARTIAL이다.** NAT 뒤의 Worker와 두 PC 사이의 연결은 하지 않았다(P1 gate, 사용자의 두 번째 Mac). 모든 연결은 한 PC의 loopback이다. 재접속 때의 message replay와 인증서 갱신은 없다(P1-001D). WSS fallback도 없다(P1-001C).
- **AT-028은 PARTIAL이다.** Linux에서 binary를 실행하지 않았다. CI의 Linux job은 테스트까지다. smoke는 macOS arm64뿐이다.
- 실제 macOS Keychain과 Linux Secret Service: 써 보지 않았다. 테스트는 mock, smoke는 파일 보관이다. 실제 Keychain에 항목을 만드는 것은 사용자의 login keychain을 건드리므로 묻지 않고 하지 않았다.
- 운영자 인증서 방식: 테스트용 CA로만 확인했다. 공인 인증서와 실제 시스템 root로는 하지 않았다.
- Worker 수가 많을 때의 부하, 긴 시간(시간 단위)의 연결 유지, 실제 network 단절(cable, NAT timeout)은 재지 않았다. 60초 lease와 15초 heartbeat는 테스트에서 줄인 값으로 돌렸고 실제 값은 smoke에서 heartbeat 한두 번만 봤다.
- 한계 25개는 ADR-013에 있다.

## merge 뒤 main CI 실패와 수정 (2026-12-20, branch `agent/P1-001B-2`)
- main CI run 50515701363 (merge commit `682f4b5`): Linux job의 `make check`가 `TestConnectRequiresAClientCertificate`로 실패. macOS job과 뒤 단계는 건너뛰어졌다.
- 원인은 test의 가정이다: 모르는 CA의 인증서로 붙은 client가 보는 오류에 "tls"가 있기를 요구했는데, Linux에서는 timing에 따라 `write: broken pipe`나 `connection reset by peer`가 된다. 제품 코드는 바꾸지 않았다.
- [linux_flake_repro.txt](linux_flake_repro.txt): Linux container(arm64, uid 1000)에서 수정 전 600회 중 26회 실패, 수정 뒤 3000회 통과, `internal/gateway` 전체 40회 통과, root에서 `TestEnrollThatCannotBeRecorded`가 SKIP되는 것.
- 같은 방법으로 단위 test package 13개를 15회씩 돌려 모두 통과했다(출력은 남기지 않았다).
- 이 증거 묶음의 앞부분이 말하는 "CI 통과"는 PR의 run 둘(50499372487, 50499704212)이고 그 둘은 실제로 통과했다. 같은 test가 그때는 운 좋게 지나갔다.
- PR #13의 CI run 50518396860 (commit `2b581d5`): Linux amd64 success(2분 46초), macOS arm64 success(45초).
