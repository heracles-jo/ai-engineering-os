# P1-001E 검증 · 2026-12-24

BL-056 · POL-004 / AT-004 · base `b0eca3d` · push 예정 branch `agent/P1-001E-2` · macOS arm64, Go 1.27.5. 구현자 sandbox에서는 loopback을 열 수 없어 전체 package 반복을 실행하지 못했다. coordinator의 첫 전체 실행에서 Worker가 실패했다. 수정 후 전체 재실행 결과는 coordinator가 별도 절에 추가한다. 전체 통과는 아직 확인 전이다. 독립 리뷰, CI, merge는 하지 않았다.

ADR-013 한계 25의 짧은 heartbeat·lease가 부하에 민감한 점을 다뤘다. ADR-036 결정 6과 적용 세부 3의 test 보완 범위다. ADR-039의 Reference 기반 구현 정책은 P2부터 적용한다. 변경은 test와 internal/testdb, 이 문서뿐이다. 실제 keychain을 사용하지 않았다. 설정 동기화는 조사만 했다. 작업 기록과 registry 갱신은 coordinator가 맡는다.

## BL-056의 52행

파일 약칭은 G가 `internal/gateway`, W가 `internal/worker`, C가 `cmd/worker`다. N은 일반 Go 실행, M은 TCP 대신 임시 메모리 전송을 쓴 실행이다. 변형은 각각 별도 Go overlay로 실행했다. 검출은 정상본이 통과하고 변형본이 해당 단언에서 실패했다는 뜻이다. 묶음 행의 근거는 바로 뒤의 세부 행이다.

| member id | 확인한 동작과 test | 변형과 결과 또는 남긴 까닭 |
|---|---|---|
| `timing-dependent-tests` | ADR-013 한계 25. 아래 여덟 줄과 잠금 표에 남은 실제 시간 의존을 구분했다. | 묶음 |
| `timing-dependent-tests / TestRunBacksOff` | W/worker_test.go TestRunBacksOff와 W/backoff_test.go checkRetryClock. 실제 요청 간격 하한을 유지한다. 상한은 가상 시계에서 ±20%와 타이머가 끝나는 순간을 확인한다. 거절만 볼 때는 첫 tick을 실패 기한 뒤로 뒀다. 여섯 실패 뒤 connected 로그와 heartbeat 수신을 확인하고 다음 대기값의 초기화를 본다. 침묵이면 새로 시작한다. | M 대기를 두 배로 바꾸자 late retry. 수락 뒤 초기화를 빼자 20 ms 대신 최초 1.156837603 s, 수정 후 1.313642739 s를 검출했다. |
| `timing-dependent-tests / TestLease 등` | G/server_test.go TestLease와 G/lease_test.go checkLeaseClock. 두 전송에서 Hello와 heartbeat를 연달아 보내고 Ack 둘의 순서·번호, 종료 코드와 세션 정리를 본다. 400 ms lease 안에 Ack 왕복을 요구하지 않는다. 실제 Connect에 채널을 주고 60초 기한을 세 번 연장한다. 매번 1 ns 전까지 열려 있고 마지막 경계에서 끝난다. | N heartbeat의 timer.Reset을 두 lease로 늘리자 still open at lease expiry. |
| `timing-dependent-tests / TestAVanishedGatewayIsNoticedOnEitherTransport` | W/vanish_test.go의 기존 test가 FIN 전송, 다음 dial, 끊긴 이유와 재접속을 확인한다. FIN을 2 interval 안에 읽지 못하면 제품은 침묵으로 분류한다. 실제 FIN과 CloseNow의 1초 제한을 유지했다. | 미변경. 실제 TCP가 필요하다. FIN 처리와 silence timer를 독립 제어하려면 제품의 수신·시계 주입이 필요해 P1-001F(BL-057)로 이관한다. |
| `timing-dependent-tests / TestOneCodeEnrollsOneWorkerUnderRace, TestInitAuthorityIsExclusive` | internal/enrollment의 enrollment_integration_test.go와 ca_test.go. 둘 다 허용 경로 밖이다. | 기존 경합 test 유지. DB와 CA의 경합 지점 제어는 해당 모듈 후속 작업이다. |
| `timing-dependent-tests / TestAutoBacksOffAcrossTransports` | W/fallback_test.go TestAutoBacksOffAcrossTransports. 침묵 타이머가 끼어들지 않게 첫 tick을 실패 기한 뒤로 뒀다. 실제 gRPC·WSS 시도 순서, 하한과 기록값을 유지하고 가상 시계로 실제 재시도 타이머의 상한까지 본다. | M 대기를 두 배로 바꾸자 late retry. |
| `timing-dependent-tests / keyring mock 경쟁(TestAnEnrollmentRemovesOnlyTheKeyItWasAskedToReplace)` | W/worker_test.go TestAnEnrollmentRemovesOnlyTheKeyItWasAskedToReplace. 두 mock 접근을 잇는 thisReturned를 유지하고 200 ms 대신 두 번째 등록의 잠금 대기를 확인했다. | M Enroll의 lockForCommand를 빼자 대기 없음과 조기 읽기를 검출했다. |
| `timing-dependent-tests / TestStagingIsBounded` | internal/configrepo/hardening_test.go. OPS-009 worker_abc의 확인 기록에 따르면 PR #40에서 처리했다. | 허용 경로 밖. 재수정하지 않았다. |
| `timing-dependent-tests / 고친 flake 넷` | G/server_test.go TestConnectRequiresAClientCertificate와 TestConnectRefusesWhatTheRegistryRefuses, internal/controlplane의 TestWorkerConnectsThroughTheGateway와 TestUpdatesReplayOverTheStream. | #13·#16·#42·#47에서 이미 수정한 사례다. 뒤 둘은 범위 밖이며 실제 TCP·DB 회귀는 이 환경에서 확인하지 못했다. |
| `p1-001ab-test-gaps` | 등록과 접속, 종료 경로를 나눴다. | 묶음 |
| `p1-001ab-test-gaps / B-gap-1` | W/handshake_test.go TestResumedGatewayVerification. TLS 1.3 첫 연결에서 ticket을 받아 실제 DidResume과 그대로인 pin의 성공, 달라진 pin의 거절을 본다. | N 재개 시 VerifyConnection을 즉시 성공시키자 잘못된 pin이 통과해 실패했다. |
| `p1-001ab-test-gaps / B-gap-2` | G/live_test.go TestGatewayHandshakeBudget. HTTPServer의 ReadHeaderTimeout 5초와 전역 read/write timeout 0을 단언한다. | N 7초로 바꾸자 실패했다. Go net/http가 소켓을 끊는 실제 경과 시간은 재지 않았다. |
| `p1-001ab-test-gaps / B-gap-3` | serve의 gateway 종료 → stream 정리 → API 종료 → DB 종료 순서는 cmd/controlplane의 책임이다. | 허용 경로 밖. gateway.Drain만 호출해서는 순서를 입증할 수 없다. |
| `p1-001ab-test-gaps / B-gap-4` | W/handshake_test.go TestResumedGatewayVerification/expired. 같은 서버를 유지하고 Worker의 시계만 NotAfter로 옮긴 다음 handshake를 거절한다. | N 재개 시 검증 생략으로 만료된 인증서를 허용해 실패했다. 기존 연결을 중간에 끊는다는 주장은 하지 않는다. |
| `p1-001ab-test-gaps / B-proxy` | W/handshake_test.go TestGatewayProxyFromEnvironment. 별도 test process에서 HTTPS_PROXY를 로컬 거절 서버로 두고 등록·gRPC·WSS의 CONNECT를 각각 확인했다. 외부 대상에 연결하지 않는다. | M 등록의 Proxy 제거, gRPC의 WithNoProxy 추가를 각각 검출했다. 터널 안의 실제 전달은 범위에 넣지 않았다. |
| `p1-001ab-test-gaps / A-mut` | cmd/controlplane의 등록 명령 연결. | 허용 경로 밖. Worker 명령 test로 대신할 수 없다. |
| `p1-001c-open-lows-tests` | WSS·재접속과 과거 증거를 구분했다. | 묶음 |
| `p1-001c-open-lows-tests / rapid-reconnect+WSS` | W/fallback_test.go TestRapidReconnectsAcrossFallback. 첫 tick 전에 gRPC 실패와 WSS의 pin 발표·철회를 교대로 보낸다. 즉시 재접속 세 번 뒤 네 번째 WSS에서만 대기를 더한다. | M gRPC 때 quick을 초기화하면 대기가 gRPC 네 번뿐이라 실패했다. |
| `p1-001c-open-lows-tests / r3-goroutine` | G/wss_limits_test.go TestWSSMessageLimitFromTheGateway의 기존 goroutine 단언을 단독으로 확인했다. | M workertransport.binaryConn.Close에 끝나지 않는 goroutine 하나를 추가했다. 크기·종료 코드 실패 없이 213행의 종료 대기만 5.04초 후 실패했다. |
| `p1-001c-open-lows-tests / #47-comment` | internal/controlplane/renewal_integration_test.go:118에서 replay update가 pin 뒤에 올 수 있다. | 주석 수정도 허용 경로 밖이다. |
| `p1-001c-open-lows-tests / TestWSSChecksServer` | G/wss_test.go TestWSSChecksServer. bufconn에서 실제 TLS와 HTTP 요청 읽기를 끝내고 요청 0건, 검증 호출과 handshake 실패를 모두 확인한다. | N WSS의 VerifyConnection을 빼자 HTTP 요청 1건을 검출했다. |
| `p1-001c-open-lows-tests / r3e 출력` | 5f52ad9 전후의 과거 3회 출력 가운데 빠진 두 회는 복원할 수 없다. | 기존 증거를 고치지 않았다. TCPConn.CloseWrite를 쓰는 FIN 재실행은 이 환경에서 불가능하다. |
| `p1001d-open-lows-worker-tests` | 갱신 fixture가 발급한 값과 Worker가 기록한 값, gateway가 읽은 메시지를 나눠 확인한다. | 묶음 |
| `p1001d-open-lows-worker-tests / B-L21` | W/renewal_test.go TestRenewedCertificateIsTakenUp. 발급을 직렬화하고 첫 CSR의 발급을 다음 stream의 replay 확인 직후로 미룬 순서를 강제한다. 뒤의 CSR에도 남은 갱신을 보낸다. 침묵으로 첫 요청 기회를 잃으면 새 등록부터 다시 한다. | M 새 Hello의 LastControlSeq를 0으로 고정하자 issued_after_replay_check도 실패했다. |
| `p1001d-open-lows-worker-tests / B-L22` | W/renewal_test.go TestRenewalContinuesOnTheSameStream/spent와 W/keys_test.go TestASpentKeyIsDropped, TestUndeletableKeysAreKept. 한 stream에서 seq 2와 3의 다른 key를 요구한다. 침묵과 중간 heartbeat를 구분해 아래와 같이 제한적으로 다시 한다. 삭제 실패 사례는 첫 CSR에서 끊고 같은 key의 재요청, 새 key와 stale 기록을 확인한다. | M spent && seq != 2는 같은 key로 검출했다. spent 무시는 pending 대기 실패, discard 제거는 stale 대기 실패로 검출했다. |
| `p1001d-open-lows-worker-tests / B-L23` | W/renewal_test.go TestRenewalContinuesOnTheSameStream/rejected_update. 기존 TestRenewedCertificateThatDoesNotFitIsNotUsed를 유지하고 별도로 거절한 update의 Ack 뒤 같은 stream에서 같은 key로 보낸 CSR을 요구한다. 침묵 없는 재접속은 즉시 실패한다. | M Ack 뒤 불필요한 errStateChanged 반환으로 재접속하면 다음 CSR 전에 실패했다. |
| `p1001d-open-lows-worker-tests / B-L24` | W/renewal_test.go TestRenewedCertificateIsTakenUp. 400 ms 조정을 없애고 gateway의 Ack 수신 신호를 기다린다. 전달 중 침묵으로 끊기면 새 시나리오에서 수신을 다시 입증한다. 별도 경우에 Ack를 읽기 전에 stream을 닫고 다음 Hello의 seq 1로 복구를 확인한다. | M Ack seq +1은 수신 대기 실패, Hello seq 0은 끊김 뒤 복구 실패로 검출했다. |
| `p1001d-open-lows-worker-tests / 민감한 곳` | 인증서·key 제품 파일을 수정하지 않았다. | 변형은 임시 overlay에만 뒀다. |
| `p1001d-open-low-gateway-deadline-test` | 실제 handler와 method 사이의 기한 전달을 본다. | 묶음 |
| `p1001d-open-low-gateway-deadline-test / B-L25` | G/live_test.go TestDeadlinesWhileTheHandlerRuns와 TestNoDeadlineAfterTheHandlerReturned. 실제 gRPC method context에서 holdWrites와 restartCallLimit을 부른다. Connect의 읽기·쓰기 횟수는 0/0→0/1, Fetch는 1/1→2/2이며 반환 뒤 둘 다 그대로다. | N Connect controller 전달 제거, 설정 최초 적용 제거, 재설정 제거, live.end 무효화를 각각 검출했다. |
| `p1001d-open-low-gateway-deadline-test / 민감한 곳` | gateway의 handler와 controller 제품 코드는 유지했다. | 시험용 writer만 사용했다. |
| `p1001d-time-dependent-tests-false-pass` | 창 안에 끝나지 않았다는 관찰을 잠금 대기·해제·결과로 바꿨다. | 묶음 |
| `p1001d-time-dependent-tests-false-pass / TestRotationRemovesOnlyWhatItRead` | G/identity_test.go TestRotationRemovesOnlyWhatItRead. 읽은 직후와 지우기 전 각각 다음 회전의 identitiesLocking 진입과 synctest.Wait 정지를 확인하고 해제 뒤 두 번째 준비 결과를 본다. | N lockIdentities 호출 제거 시 두 지점에서 조기 완료를 검출했다. 5회 반복했다. |
| `p1001d-time-dependent-tests-false-pass / TestAServerReadsTheCertificatesOfOneMoment` | G/identity_test.go TestAServerReadsTheCertificatesOfOneMoment. 두 인증서 사이에서 같은 방식으로 대기를 확인하고 해제 뒤 실제 회전 결과를 읽는다. | N 잠금 제거 시 조기 완료와 준비 인증서 누락을 검출했다. 5회 반복했다. |
| `p1001d-time-dependent-tests-false-pass / TestServeWaitsForTheCertificateCommands` | cmd/controlplane/spelling_test.go TestServeWaitsForTheCertificateCommands의 300 ms 창. | 허용 경로 밖. gateway 함수만 호출해도 serve가 잠금을 우회하는 경우는 남는다. |
| `p1001d-time-dependent-tests-false-pass / TestTrustChangeEndsTheChannel` | W/trust_test.go TestTrustChangeEndsTheChannel. 첫 연결에서 신뢰 변경 전에 침묵으로 끊기지 않도록 첫 tick을 실패 기한 뒤로 뒀다. 1.5초 대신 신뢰 변경 뒤 fingerprint 거절 두 건을 기다린다. 회복 뒤까지 폐기한 인증서 위의 호출이 없는지도 확인한다. | M errTrustChanged 대신 계속 실행하면 철회 후 거절 두 건이 없어 실패했다. |
| `p1001d-time-dependent-tests-false-pass / TestWaitingForTheLockEnds` | W/review3_test.go TestWaitingForTheLockEnds. 실행 중인 Worker가 실제 잠금 재시도에 들어가면 취소한다. 명령 둘은 synctest로 1분 전체를 기다린 뒤 ErrStateBusy와 기한을 확인한다. | M 잠금 오류 매핑 제거 시 두 명령 모두 실패했다. 같은 파일의 TestStoppedWhileItStartsAgainFromZero는 첫 tick 전에 gateway의 잠금 신호를 기다린다. 그 밖의 잠금 변형은 아래에 적었다. |
| `p1001d-missing-tests` | 명령 철자·상태 파일·이전 버전을 구분했다. | 묶음 |
| `p1001d-missing-tests / ca rotate 철자` | ca rotate는 cmd/controlplane/spelling_test.go의 표에 들어갈 명령이다. | 허용 경로 밖이다. |
| `p1001d-missing-tests / config status의 입구` | C/spelling_test.go TestConfigStatusCleansTheFlag. alias/.. 인자 실행 뒤 실제 bound flag와 출력을 모두 읽어 ReadStatus의 내부 정리와 구분한다. | N requireDir의 정리 결과 대입을 제거하자 flag에 alias/..가 남아 실패했다. |
| `p1001d-missing-tests / lock 없이 사람이 worker.json을 고침` | W/lock_test.go TestManualStateEditSurvivesChange. 잠금에 참여하지 않은 변경 뒤 changedOutside, change의 거절, callback 미실행과 편집 보존을 본다. | N 다시 읽은 값의 동등성 검사를 제거하자 callback 실행과 덮어쓰기를 검출했다. 비교 이후의 비협조적 동시 쓰기까지 보장하지 않는다. |
| `p1001d-missing-tests / 앞 판 binary로의 폐기` | 00012를 되돌린 DB와 앞 판의 폐기 binary가 필요하다. | migration·DB와 controlplane 실행은 범위 밖이다. 기존 rollback 시험은 앞 판 binary의 증거가 아니다. |
| `p1001d-flaky-configsync-under-load` | fb4dde5 이후 base에서 여섯 process로 재시도했다. 원래 부하와 다른 점은 아래에 적었다. | 조사만 했다. 다른 branch 반영 뒤 재검증한다. |
| `p1001d-flaky-configsync-under-load / pkg-stress-3` | W/config_test.go TestRunFollowsAgainAfterReconnecting. 두 revision에 fetch 3회인 사례. | M 6×20회 미재현. N은 listener 생성에서 실패했다. |
| `p1001d-flaky-configsync-under-load / pkg-stress-4` | W/config_test.go TestRunPublishesWhatWasChanged. desktop 변경 대기 시간 초과 사례. | M 6×20회 미재현. N은 listener 생성에서 실패했다. |
| `p1001d-flaky-configsync-under-load / pkg-stress-1·2·6` | 같은 두 test에서 gateway.holdWrites의 DATA RACE를 찾았다. | M 6×20회 보고 없음. coordinator의 첫 전체 반복에서도 이 두 test의 실패는 없었다. |
| `p1-004b-open-lows-worker` | 명령 환경과 status 가림을 보완했다. | 묶음 |
| `p1-004b-open-lows-worker / A-L9` | C/runbook_test.go TestTheRunbooksReenrollmentIsACommandThatRuns. state와 기본 경로를 t.TempDir 아래로 한정하고 state·sync·등록 code 환경을 격리했다. | N --replace를 무시하면 서버까지 진행하지 못해 실패했다. |
| `p1-004b-open-lows-worker / B-L17` | W/worker_test.go TestRunTellsRefusalsFromFaults. 첫 tick 전에 거절을 받고 시도 수, 반환 오류 전체와 JSON의 필드별 비공개 표식, ERROR의 code를 확인한다. | M detail 필드에 private-fixture만 넣어도 실패했다. |
| `p1-004b-open-lows-worker / B-L21` | W/worker_test.go TestGatewayVersionTwoIsReported. 첫 tick 전에 받은 `the gateway speaks 2`가 ErrIncompatible에 보존되는지 확인한다. | M this만 허용하자 버전이 사라져 실패했다. |
| `p1-004b-open-lows-worker / B-L22` | C/runbook_test.go 같은 test. 원문을 먼저 나눈 뒤 토큰별로 치환해 worker state 경로를 한 인자로 유지한다. | N A-L9와 같은 test와 변형이다. 공백 포함 실제 경로에서 검증했다. |
| `p1-gate-testdb-ignores-shared-deadline` | internal/testdb/testdb.go New와 NewContext, context.go setupContext, context_test.go TestSetupBudget. 부모와 t.Deadline 중 이른 기한을 연결·DDL·migration·pool·Ping에 전달한다. | N helper에서 부모를 Background로 대체하자 만료된 부모를 놓쳐 실패했다. 실제 DB는 미실행이다. |

## 잠금과 시간에 관한 추가 근거

- G/identity_test.go에서 기존 `identitiesLocking` hook은 시도 직전에 불린다. 그 뒤 경쟁 goroutine이 진행할 수 없을 때까지 `synctest.Wait`로 기다린다. 그 사이 결과가 오면 실패한다. 잠금을 풀면 회전이 끝나야 하고 두 파일의 결과도 맞아야 한다.
- W/lock_test.go의 `waitForStateLock`은 실제 연결을 쓰는 Worker가 `runtime.selectgo → dirlock.Lock → worker.lockState`에서 대기 중인지를 `runtime.GoroutineProfile`로 본다. 인자나 stack을 출력하지 않는다. 이 test들은 직렬이고 경쟁자는 한 명이다. 1 ms는 관찰 주기, 5초는 대기가 관찰되지 않을 때 실패하는 기한이다. Go runtime의 함수명이 바뀌면 재검증해야 한다. 명령의 1분 기한, lease와 backoff의 경계는 가상 시간으로 진행했다. 새 retry 전용 resolver는 test 초기화 때 전용 scheme으로만 등록한다.
- 변형 M에서 W/state.go의 TrustServer 잠금을 빼면 W/lock_test.go TestStateWritersTakeTurns와 W/review3_test.go TestAStateDirectorySpelledAnotherWay에 대기자가 없었다. W/client.go에서 enrolled 잠금을 빼면 W/review3_test.go TestReplacedWhileTheWorkerReads가 대기 없음과 교체된 파일 누락을 잡았다. OutOfRange 복구 중 취소를 오류로 반환하면 같은 파일 TestStoppedWhileItStartsAgainFromZero가 context canceled를 잡았다.
- 3·5·10초 등의 실제 상한은 goroutine 종료, I/O, 수신과 상태 변경이 영영 오지 않는 경우의 실패 기한이다. Worker의 실제 heartbeat와 silence timer는 실행 중이다. heartbeat가 필요 없는 script는 첫 tick을 1분 뒤에 둔다. 실제 heartbeat가 필요한 곳의 침묵 처리는 2차 결과에 적었다. Ack를 읽은 경우와 Ack를 읽기 전 끊긴 경우를 분리했다.

## 부하 반복 결과

### 1차 · 수정 전, coordinator의 실제 loopback 실행

다른 고부하 test와 함께 macOS arm64, Go 1.27.5에서 실행했다.

```text
go test -race -count=20 -timeout 50m ./internal/gateway/ ./internal/worker/ ./cmd/worker/ ./internal/testdb/
ok   internal/gateway   613.081s
FAIL internal/worker   2044.946s
ok   cmd/worker           6.436s
ok   internal/testdb      2.513s
--- FAIL: TestRenewalContinuesOnTheSameStream (1.00s)
    --- FAIL: TestRenewalContinuesOnTheSameStream/spent (0.44s)
        renewal_test.go:1152: stream ended before next CSR: worker: this build cannot talk to the Control Plane
    --- FAIL: TestRenewalContinuesOnTheSameStream/rejected_update (0.56s)
        renewal_test.go:1152: stream ended before next CSR: worker: this build cannot talk to the Control Plane
```

20회 중 한 회에서 위 두 경우만 실패했다. 단독 `go test -race -count=150 -failfast -run TestRenewalContinuesOnTheSameStream ./internal/worker/`는 150회 통과(82 s)했다.

### 2차 · 원인 재현과 수정, 구현자의 메모리 전송 실행

- W/helpers_test.go의 `start`는 heartbeat를 100 ms로 둔다. W/client.go의 `session.run`은 dial 전부터 200 ms 침묵 타이머를 걸고 유효한 Ack 처리 뒤에만 다시 건다. Hello Ack 뒤 첫 tick까지 약 100 ms를 쓰면 CSR 생성·파일 쓰기·왕복·답 처리에 약 100 ms가 남는다. update나 Worker가 보낸 Ack만으로는 연장되지 않는다. `p.serve`의 5초 lease는 실제 gateway의 값이다. 여기서는 별도 gRPC script가 Connect를 받는다.
- CA가 시작을 한 시간 전, 만료를 30분 뒤로 둬 `workerproto.RenewalDue`의 마지막 1/3은 발급 시점부터다. 지연 자체로 갱신이 늦춰지지 않는다. Hello가 seq 1이고 이 script는 첫 요청 전 update를 보내지 않는다. CSR 생성 오류라면 빈 heartbeat가 먼저 갈 수 있다. 원래 `script.fail`의 일반 오류는 Unknown으로 재시도되고 정리 때 별도 오류가 남는다. 재접속에 준 FailedPrecondition이 ErrIncompatible로 바뀐다.
- 수정 전 M에서 `GOMAXPROCS=1 go test -race -count=1 -run '^TestRenewalContinuesOnTheSameStream$' -overlay=$D/delay.json ./internal/worker`를 실행했다. fixture가 seq 2의 CSR을 확인하고 답하기 전 250 ms 쉬게 했다. 두 경우 모두 `no answer to the last heartbeats` → 두 번째 Hello → FailedPrecondition → 원래 오류로 실패했다(1.063 s). 1차에는 Worker log가 없어 당시 지연 지점과 첫 종료 사유는 확정할 수 없다. 전달받은 출력에는 별도 script 오류가 없고 같은 증상을 재현해 침묵에 따른 재접속이 가장 유력하다.
- 수정 후에도 실제 Run과 첫 CSR seq 2를 검사한다. 만료를 20분 뒤로 두어 갱신 구간 안에서 시작한다. 정상 결과는 한 Hello에서만 받는다. spent는 다음 CSR의 key가 달라야 하고 거절은 update Ack 뒤 같은 key여야 한다. spent 처리 전 빈 heartbeat가 먼저 간 경우에는 key 검사 뒤에도 seq 3의 CSR을 보는 실행을 요구한다. 그래야 `spent && seq != 2`를 놓치지 않는다.
- `withResponsiveStream`은 100·300·900 ms 간격으로 최대 세 번, 매번 새 등록·script·Worker로 시작한다. 위 seq 3 조건 외에는 Worker가 명시적으로 기록한 침묵만 재시도한다. 잘못된 key, 빠진 Ack, 침묵 없는 재접속, script 오류와 실패 기한 초과는 실패다. 실패 시 stream 수, 재접속 여부, 메시지 수, script 오류와 Worker log를 함께 본다. `RunOptions.Now`는 실제 ticker와 침묵 타이머를 제어하지 못하고 실제 소켓은 synctest로 제어할 수 없다.
- 같은 지연을 수정 후 M에 넣자 두 경우 모두 첫 실행의 침묵을 기록한 뒤 새 실행에서 통과했다(3.211 s). 매번 첫 답을 stream 취소까지 보류하면 둘 다 세 번 뒤 실패했다(5.950 s). seq 2에서 CSR을 생략하는 변형은 둘 다 `script errors=[no CSR on first heartbeat (seq 2)]`로 실패했다. 별도 M에서 첫 Hello 응답 전 250 ms 지연을 넣은 TestRenewedCertificateIsTakenUp, TestUndeletableKeysAreKept와 수락 시점에 같은 지연을 둔 TestRunBacksOff도 함께 통과했다(9.302 s). 모두 `GOMAXPROCS=1`, `-race -count=1`의 임시 overlay다.

### 수정 후 반복과 변형

`go test -race -overlay=$D/mem.json -count=50 -timeout=20m -run '^Test(이름1|이름2)$' <packages>`에서 아래 이름을 `|`로 이었다. 기본 실행과 `GOMAXPROCS=1`을 동시에 시작했다. shell의 nice(5) 조정은 거부됐지만 네 실행 모두 exit 0이다.

| 범위 | 기본 | GOMAXPROCS=1 |
|---|---|---|
| `./internal/worker` · RenewalContinuesOnTheSameStream, RenewedCertificateIsTakenUp, UndeletableKeysAreKept | 93.705 s | 92.293 s |
| `./internal/worker ./internal/gateway` · RunBacksOff, AutoBacksOffAcrossTransports, RapidReconnectsAcrossFallback, RunTellsRefusalsFromFaults, GatewayVersionTwoIsReported, TrustChangeEndsTheChannel, StoppedWhileItStartsAgainFromZero, Lease | W 186.463 s, G 43.283 s | W 186.213 s, G 43.273 s |

변경한 11개 test에 대해 위 member 행과 잠금 근거의 변형 14건을 각각 M으로 재실행했다(`go test -race -overlay=<JSON> -count=1 -timeout=60s -run '^Test이름$' ./해당/package`). 14건 모두 해당 단언에서 실패했다.

- 갱신 5건. spent의 seq 2 예외는 한 stream에서 seq 3의 같은 key, 거절 Ack 뒤 errStateChanged는 침묵 없이 두 stream으로 검출했다. Hello seq 0은 네 경우 모두, Ack seq +1은 수신해야 하는 세 경우 모두 실패했다. discard 생략은 stale 대기에서 실패했다. 추가로 미변경 TestASpentKeyIsDropped도 정상 통과와 spent 무시 변형 실패를 재확인했다.
- 재시도 4건. 두 backoff test 모두 두 배 대기를 검출했다. 수락 뒤 초기화 생략은 1.313642739 s, gRPC마다 quick 초기화는 WSS 대기 누락으로 검출했다.
- 나머지 5건. 버전 패턴 축소, 거절 로그에 detail 노출, 신뢰 변경 뒤 계속 실행, OutOfRange 잠금 취소 시 오류 반환, lease 두 배를 검출했다. TestLease/clock은 N으로도 정상 통과와 변형 실패를 재확인했다.
- `gofmt -l`(base 대비 Go 파일 19개), `go vet ./internal/gateway/... ./internal/worker/... ./cmd/worker/... ./internal/testdb/...`, `go vet -tags=integration ./internal/testdb/...`, `go build ./...`, `go build -buildvcs=false ./...`, `git diff --check`, `git diff --check b0eca3d` 모두 exit 0. 일반 build에는 module stat cache 임시 파일 쓰기 거부 경고가 있었다.

### 나머지 변경 test의 같은 위험 점검

- TestASpentKeyIsDropped는 첫 key를 재요청할 때마다 답하고 pending 상태를 기다린다. 특정 stream이나 seq에 매이지 않는다.
- TestWaitingForTheLockEnds는 다음 요청이나 재접속의 잠금 대기를 관찰한다. TestReplacedWhileTheWorkerReads는 교체 인증서로 연 세션을 기다린다. TestStateWritersTakeTurns, TestAStateDirectorySpelledAnotherWay, TestAnEnrollmentRemovesOnlyTheKeyItWasAskedToReplace는 잠금 대기 관찰 뒤 해제한다. TestManualStateEditSurvivesChange는 순차 실행이다.
- TestResumedGatewayVerification의 2는 직접 시작한 두 번째 TLS handshake다. TestGatewayProxyFromEnvironment는 CONNECT 건수를, TestWSSChecksServer는 TLS 검증과 읽기 종료를 확인한다. I/O 실패 기한은 남는다.
- TestRotationRemovesOnlyWhatItRead와 TestAServerReadsTheCertificatesOfOneMoment는 synctest로 대기를 본다. TestNoDeadlineAfterTheHandlerReturned, TestDeadlinesWhileTheHandlerRuns와 TestGatewayHandshakeBudget은 호출 횟수 또는 설정값을 본다.
- TestTheRunbooksReenrollmentIsACommandThatRuns와 TestConfigStatusCleansTheFlag는 명령 결과를, TestSetupBudget은 이미 지난 기한과 전달값을 본다. 위 test들은 후속 수정이 필요하지 않았다.

## 최초 구현 시 실행과 한계

`GOPROXY=off GOSUMDB=off GOTELEMETRY=off`로 실행했다. 기본 Go build cache가 쓰기 금지라 임시 directory를 D로 두고 `GOCACHE=$D/cache`를 썼다. 아래 시간은 go test가 출력한 package 시간이다.

| 명령 | 결과 |
|---|---|
| `gofmt -l` 변경한 Go 파일 19개 | 출력 없음 |
| `go vet ./internal/gateway/... ./internal/worker/... ./cmd/worker/... ./internal/testdb/...` 및 `go vet -tags=integration ./internal/testdb/...` | 모두 exit 0 |
| `go build ./...` | exit 0. 모듈 버전 stat cache의 임시 파일 쓰기 경고(operation not permitted)가 있었다. `go build -buildvcs=false ./...`도 exit 0 |
| `git diff --check` 및 임시 commit과 base의 `git diff --check b0eca3d` | 출력 없음 |
| `go test -race -count=20 ./cmd/worker ./internal/testdb` | N 통과 4.181 s, 1.285 s |
| `go test -tags=integration -race -count=20 ./internal/testdb` | N 통과 1.274 s. integration build와 기한 단위 test다. PostgreSQL을 띄우거나 DB를 준비하지 않았다 |
| `go test -race -count=20 ./internal/gateway` | N 실패 22.375 s. `listen tcp 127.0.0.1:0: bind: operation not permitted` |
| `go test -race -count=20 ./internal/worker` | N listener 생성이 차단돼 중단했다(exit 130). 별도 `go test -race -count=1 ./internal/worker`도 실패 149.302 s. bind 거부 131건이며 proxy child의 httptest도 listener를 만들지 못했다 |
| `go test -race -count=20 ./internal/worker -run '^Test(ManualStateEditSurvivesChange\|ResumedGatewayVerification)$'` | N 통과 2.217 s |
| `go test -race -count=20 ./internal/gateway -run '^Test(NoDeadlineAfterTheHandlerReturned\|DeadlinesWhileTheHandlerRuns\|GatewayHandshakeBudget\|WSSChecksServer\|RotationRemovesOnlyWhatItRead\|AServerReadsTheCertificatesOfOneMoment)$'` | N 통과 3.382 s. 같은 명령의 `-run '^TestLease$/^clock$'`도 통과 1.250 s |

### 전송 대체 실행 M

sandbox가 loopback bind를 거부했고 일반 TCP 실행을 위한 권한 요청도 거절됐다. 임시 Go overlay에서 test process 안의 net.ListenConfig.Listen과 net.Dialer.DialContext의 TCP 경로를 메모리 주소 표와 버퍼를 둔 net.Pipe로 연결했다. 실제 소켓을 열지 않는다. 저장소와 Go 설치본은 바꾸지 않았다. TLS·HTTP·gRPC·WSS와 제품 로직은 그대로 실행했다. kernel의 TCP 시간, FIN과 실제 proxy 연결은 검증하지 못했다. 이 결과를 전체 TCP 검증으로 세지 않는다.

`go test -race -count=20 -overlay=$D/mem.json ./internal/worker -run <정규식>` 또는 gateway와의 조합을 사용했다. 아래 이름은 `^Test(이름1|이름2)$` 형식이다.

- Worker 잠금과 신뢰 변경 24.200 s 통과. `AStateDirectorySpelledAnotherWay|StateWritersTakeTurns|WaitingForTheLockEnds|StoppedWhileItStartsAgainFromZero|ReplacedWhileTheWorkerReads|AnEnrollmentRemovesOnlyTheKeyItWasAskedToReplace`와 `TrustChangeEndsTheChannel`, `ManualStateEditSurvivesChange`를 포함했다.
- Worker 갱신 51.799 s 통과. `RenewalContinuesOnTheSameStream|RenewedCertificateIsTakenUp|ASpentKeyIsDropped|UndeletableKeysAreKept`. 첫 spent 응답 전 끊김을 추가한 뒤 `UndeletableKeysAreKept|GatewayProxyFromEnvironment|ResumedGatewayVerification` 33.888 s 통과.
- Worker 재시도와 status 72.337 s 통과. `RunBacksOff|AutoBacksOffAcrossTransports|RapidReconnectsAcrossFallback|GatewayVersionTwoIsReported|RunTellsRefusalsFromFaults`.
- gateway 20.844 s 통과. `Lease|RotationRemovesOnlyWhatItRead|AServerReadsTheCertificatesOfOneMoment|WSSMessageLimitFromTheGateway|WSSChecksServer|GatewayHandshakeBudget|NoDeadlineAfterTheHandlerReturned|DeadlinesWhileTheHandlerRuns`.
- 마지막에 수신 전 종료와 두 전송의 heartbeat Ack를 명시한 뒤 `go test -race -count=20 -overlay=$D/mem.json ./internal/worker ./internal/gateway -run '^Test(RenewedCertificateIsTakenUp|Lease)$'` 통과 18.702 s, 18.288 s.

### 설정 동기화 부하

base의 `go test -race -c -o $D/w.test ./internal/worker` 후 internal/worker에서 `GOMAXPROCS=1 $D/w.test -test.timeout=6m`을 여섯 개 동시에 실행했다. 모두 bind 차단으로 실패했다. 두 test 모두 config_test.go:397·530의 listener 준비에서 멈췄다. M으로 같은 package를 `go test -race -overlay=$D/mem.json -c -o $D/load.test ./internal/worker`로 만들고 같은 위치에서 다음 실행을 여섯 개 동시에 했다.

```sh
GOMAXPROCS=1 "$D/load.test" -test.run='^TestRun(PublishesWhatWasChanged|FollowsAgainAfterReconnecting)$' -test.count=20 -test.timeout=10m
```

여섯 process 모두 PASS, exit 0. 각 test 120회다. 두 실행 모두 shell이 background nice(5) 조정을 거부했지만 process 여섯 개씩은 실행됐다. 과거의 load 약 44, package 전체 동시 TCP 실행과 일치하지 않는다. 원인 분류는 보류한다. 이후 coordinator의 실제 loopback 1차 결과는 위에 적었다. 재현되면 test와 제품 원인을 구분하고 제품 결함이면 P1-001F(BL-057)로 넘긴다. configsync, await_test.go와 helpers_test.go는 수정하지 않았다.

### 변형과 인계

`go test -overlay=<임시 JSON> -race -count=1 -timeout=60s -run '^Test이름$' ./해당/package`로 제품 파일 하나의 사본을 바꿨다. gateway 잠금 변형은 count=5다. N은 변형 대상 파일만, M은 메모리 전송도 포함했다. 실제 DB가 필요 없는 TestSetupBudget은 제품 변경 범위에 해당하는 helper를 변형했다. 컴파일 실패는 검출에 넣지 않았다. spent 변형에서 사용하지 않는 변수가 생긴 시도와, 이미 지운 csrSeq와 비교해 동작이 같아 통과한 시도가 있었다. `spent && false`로 바꿔 무시하는 동작을 확인했다. discard 제거 시 실패 정리 중 mock을 되돌리는 경쟁도 한 번 나와 그 test가 실패해도 Worker 종료를 기다리게 고쳤다. 다시 돌리자 stale 미기록 단언만 실패했다.

새 제품 결함을 확인하지 못했다. 구현자 sandbox에서는 실물 keychain, 앞 판 binary와 DB rollback, Docker 통합, 실제 loopback 반복을 검증하지 않았다. gate smoke의 별도 기한은 t.Deadline보다 1분 이르다. 기존 호출은 t.Deadline을 받는다. 더 이른 공유 context를 그대로 쓰려면 허용 경로 밖의 internal/gatesmoke/harness_integration_test.go에서 NewContext(t, ctx)를 호출해야 한다.

최초 작업 checkout의 linked Git index.lock 쓰기가 거부됐고 권한 요청도 거절됐다. 변경 파일은 checkout에 두고 같은 base와 branch 이름의 임시 로컬 clone에 commit했다. 원래 branch ref는 이동하지 않았다. push하지 않았다.

후속 수정은 coordinator가 준비한 `0d8cac7` 위의 작업 파일로 남겼다. commit과 전체 package 재실행은 coordinator가 맡는다.

## 조정 agent의 실행 결과 (구현자가 아닌 쪽이 덧붙인 절)

이 절은 구현자(Codex CLI)가 쓴 것이 아니다. 작업을 조정한 agent(Claude Code)가 loopback이 열리는 장비(macOS arm64, Go 1.27.5)에서 직접 돌린 결과를 적는다. 독립 리뷰가 아니다.

- 구현자의 실행 환경은 이 worktree의 git index에 쓸 수 없었다. 구현자가 만든 commit과 작업 파일은 내용을 바꾸지 않고 저장소의 작성자 정보로 다시 commit했다. 위의 `0d8cac7`은 둘째 장비에만 있는 commit이고 이 저장소에는 없다: 그 tree는 이 branch의 일곱째 commit(`c1685db`)의 tree와 같다.
- 실행한 명령은 두 번 모두 같다: `go test -race -count=20 -timeout 55m ./internal/gateway/ ./internal/worker/ ./cmd/worker/ ./internal/testdb/` (첫 번은 `-timeout 50m`). 두 번 모두 같은 장비에서 다른 무거운 test 실행이 함께 돌고 있었다.

| commit | internal/gateway | internal/worker | cmd/worker | internal/testdb |
|---|---|---|---|---|
| `c1685db` (수정 전) | ok 613.081s | **FAIL** 2044.946s: `TestRenewalContinuesOnTheSameStream`의 두 하위 test가 20회 가운데 한 번 실패 | ok 6.436s | ok 2.513s |
| `715eefa` (수정 후) | ok 631.307s | ok 2047.321s | ok 9.013s | ok 2.474s |

- 수정 전의 실패 test만 따로 돌린 것: `go test -race -count=150 -failfast -run TestRenewalContinuesOnTheSameStream ./internal/worker/`가 150회 모두 통과했다(82.470s). 실패는 전체 package를 부하 속에서 돌릴 때에만 나왔다.
- `715eefa`에서 `gofmt -l`(출력 없음), `go vet`(exit 0), `mise exec -- make check`(exit 0), `python3 scripts/validate_bundle.py`(PASS), `git diff --check origin/main..HEAD`(exit 0).
- 한 번의 20회 통과는 "부하에서 다시 실패하지 않는다"의 증명이 아니다: 수정 전에도 20회 가운데 19회는 통과했다. 근거는 구현자가 원인을 재현한 것(응답을 250 ms 늦춘 실행)과 그 재현이 수정 뒤에 통과한 것이다(위 "2차").
- 하지 않은 것: 통합 test(`make test-integration`)와 e2e는 여기서 돌리지 않았다. PR의 CI가 돌린다.
