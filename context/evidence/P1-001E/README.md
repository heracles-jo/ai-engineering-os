# P1-001E 검증 · 2026-12-24

BL-056 · POL-004 / AT-004 · base `b0eca3d` · PR #55 `agent/P1-001E-2` · macOS arm64, Go 1.27.5. 조정 agent가 `715eefa`에서 실제 loopback 전체 20회 통과를 기록했다. 그 코드의 `b1f6ae6` 독립 리뷰 1차는 A·B 모두 FAIL이다. 1차 뒤의 구현자 수정은 `5b74c5c`로 commit되었고 조정 agent가 그 commit에서 실제 TCP 반복을 돌렸다(아래 "조정 agent의 실행 결과"). 독립 리뷰 2차는 `16339a8`에서 A·B 모두 PASS이고 그 head의 CI는 통과했다(아래 "독립 리뷰 2차와 기록"). 남은 것은 2차 뒤의 기록 commit을 두 reviewer가 다시 보는 것, 그 head의 CI, merge다. (2026-12-25에 기록 작성 agent가 이 단락의 끝 두 문장을 고쳤다. 앞의 글은 구현자가 수정본을 commit하기 전에 쓴 "아래 구현자 수정본은 미커밋 상태다. 수정본의 실제 TCP 반복, 최신 CI, 재리뷰와 merge는 남아 있다."였고 그 뒤에 지난 것이 되었다: 독립 리뷰 2차의 A의 N1, B의 R2-L2.)

ADR-013 한계 25의 짧은 heartbeat·lease가 부하에 민감한 점을 다뤘다. ADR-036 결정 6과 적용 세부 3의 test 보완 범위다. ADR-039의 Reference 기반 구현 정책은 P2부터 적용한다. 변경은 test와 internal/testdb, 이 문서뿐이다. 실제 keychain을 사용하지 않았다. 설정 동기화는 1차 리뷰 뒤 두 test와 fixture를 수정했다. 작업 기록과 registry 갱신은 coordinator가 맡는다.

## BL-056의 52행

파일 약칭은 G가 `internal/gateway`, W가 `internal/worker`, C가 `cmd/worker`다. N은 일반 Go 실행, M은 TCP 대신 임시 메모리 전송을 쓴 실행이다. 변형은 각각 별도 Go overlay로 실행했다. 검출은 정상본이 통과하고 변형본이 해당 단언에서 실패했다는 뜻이다. 묶음 행의 근거는 바로 뒤의 세부 행이다.

| member id | 확인한 동작과 test | 변형과 결과 또는 남긴 까닭 |
|---|---|---|
| `timing-dependent-tests` | ADR-013 한계 25. 아래 여덟 줄과 잠금 표에 남은 실제 시간 의존을 구분했다. | 묶음 |
| `timing-dependent-tests / TestRunBacksOff` | W/worker_test.go TestRunBacksOff와 W/backoff_test.go checkRetryClock. 실제 요청 간격 하한을 유지한다. 상한은 가상 시계에서 ±20%와 타이머가 끝나는 순간을 확인한다. 거절만 볼 때는 첫 tick을 실패 기한 뒤로 뒀다. 여섯 실패 뒤 connected 로그와 heartbeat 수신을 확인하고 다음 대기값의 초기화를 본다. 침묵이면 새로 시작한다. | M 대기를 두 배로 바꾸자 late retry. 수락 뒤 초기화를 빼자 20 ms 대신 최초 1.156837603 s, 수정 후 1.313642739 s를 검출했다. |
| `timing-dependent-tests / TestLease 등` | G/server_test.go TestLease와 G/lease_test.go checkLeaseClock. 두 전송에 Hello·heartbeat를 먼저 대기시키고 Ack 1·2, 종료 코드와 정리를 본다. 가상 시계의 Connect에서 Hello만 보낸 경우와 heartbeat 세 번인 경우에 각각 마지막 메시지 뒤 60초 경계, 매번 1 ns 전 생존과 쓰기 기한 설정 횟수를 검사한다. | M Hello 또는 heartbeat 뒤 두 배 lease, heartbeat 때 timer 재설정 또는 쓰기 기한 갱신 누락을 각각 검출했다. 실제 전송에서 여러 lease 동안 기다린 결과는 아니다. |
| `timing-dependent-tests / TestAVanishedGatewayIsNoticedOnEitherTransport` | W/vanish_test.go의 기존 test가 FIN 전송, 다음 dial, 끊긴 이유와 재접속을 확인한다. FIN을 2 interval 안에 읽지 못하면 제품은 침묵으로 분류한다. 실제 FIN과 CloseNow의 1초 제한을 유지했다. | 미변경. 실제 TCP가 필요하다. FIN 처리와 silence timer를 독립 제어하려면 W/vanish_test.go TestAVanishedGatewayIsNoticedOnEitherTransport에 쓸 수신·시계 주입이 남는다. P1-001F(BL-057) 등록은 조정 agent가 확인한다. |
| `timing-dependent-tests / TestOneCodeEnrollsOneWorkerUnderRace, TestInitAuthorityIsExclusive` | internal/enrollment/enrollment_integration_test.go TestOneCodeEnrollsOneWorkerUnderRace와 internal/enrollment/ca_test.go TestInitAuthorityIsExclusive. 둘 다 허용 경로 밖이다. | 기존 경합 test 유지. DB와 CA의 경합 지점 제어는 해당 모듈 후속 작업이다. |
| `timing-dependent-tests / TestAutoBacksOffAcrossTransports` | W/fallback_test.go TestAutoBacksOffAcrossTransports. 침묵 타이머가 끼어들지 않게 첫 tick을 실패 기한 뒤로 뒀다. 실제 gRPC·WSS 시도 순서, 하한과 기록값을 유지하고 가상 시계로 실제 재시도 타이머의 상한까지 본다. | M 대기를 두 배로 바꾸자 late retry. |
| `timing-dependent-tests / keyring mock 경쟁(TestAnEnrollmentRemovesOnlyTheKeyItWasAskedToReplace)` | W/worker_test.go TestAnEnrollmentRemovesOnlyTheKeyItWasAskedToReplace. 두 mock 접근을 잇는 thisReturned를 유지하고 200 ms 대신 두 번째 등록의 잠금 대기를 확인했다. | M Enroll의 lockForCommand를 빼자 대기 없음과 조기 읽기를 검출했다. |
| `timing-dependent-tests / TestStagingIsBounded` | internal/configrepo/hardening_test.go. OPS-009 worker_abc의 확인 기록에 따르면 PR #40에서 처리했다. | 허용 경로 밖. 재수정하지 않았다. |
| `timing-dependent-tests / 고친 flake 넷` | G/server_test.go TestConnectRequiresAClientCertificate와 TestConnectRefusesWhatTheRegistryRefuses, internal/controlplane의 TestWorkerConnectsThroughTheGateway와 TestUpdatesReplayOverTheStream. | #13·#16·#42·#47에서 이미 수정한 사례다. 뒤 둘은 범위 밖이며 실제 TCP·DB 회귀는 이 환경에서 확인하지 못했다. |
| `p1-001ab-test-gaps` | 등록과 접속, 종료 경로를 나눴다. | 묶음 |
| `p1-001ab-test-gaps / B-gap-1` | W/handshake_test.go TestResumedGatewayVerification. 제품 W/state.go serverTLS와 W/client.go Transport.client는 ClientSessionCache를 설정하지 않아 현재 Worker는 세션을 재개하지 않는다. test가 직접 cache를 설치한다. TLS 1.3 첫 연결에서 ticket을 받아 실제 DidResume과 그대로인 pin의 성공, 달라진 pin의 거절을 본다. | N 재개 시 VerifyConnection을 즉시 성공시키자 잘못된 pin이 통과해 실패했다. |
| `p1-001ab-test-gaps / B-gap-2` | G/live_test.go TestGatewayHandshakeBudget. HTTPServer의 ReadHeaderTimeout 5초와 전역 read/write timeout 0을 단언한다. | N 7초로 바꾸자 실패했다. Go net/http가 소켓을 끊는 실제 경과 시간은 재지 않았다. |
| `p1-001ab-test-gaps / B-gap-3` | cmd/controlplane/main.go serve의 gateway 종료 → stream 정리 → API 종료 → DB 종료 순서를 검증할 cmd/controlplane/main_test.go의 test가 없다. | 허용 경로 밖. gateway.Drain만 호출해서는 순서를 입증할 수 없다. |
| `p1-001ab-test-gaps / B-gap-4` | W/handshake_test.go TestResumedGatewayVerification/expired. 같은 서버를 유지하고 Worker의 시계만 NotAfter로 옮긴 다음 handshake를 거절한다. | N 재개 시 검증 생략으로 만료된 인증서를 허용해 실패했다. 기존 연결을 중간에 끊는다는 주장은 하지 않는다. |
| `p1-001ab-test-gaps / B-proxy` | W/handshake_test.go TestGatewayProxyFromEnvironment. 별도 test process에서 HTTPS_PROXY를 로컬 거절 서버로 두고 등록·gRPC·WSS의 CONNECT를 각각 확인했다. 외부 대상에 연결하지 않는다. | M 등록의 Proxy 제거, gRPC의 WithNoProxy 추가를 각각 검출했다. 터널 안의 실제 전달은 범위에 넣지 않았다. |
| `p1-001ab-test-gaps / A-mut` | P1-001A에서 제외한 cmd/controlplane/main.go의 명령 연결 변형 검사. cmd/controlplane/main_test.go의 TestCACommands와 TestServeRefusesAnUnusableCA가 관련 test다. | 허용 경로 밖. Worker 명령 test로 대신할 수 없다. |
| `p1-001c-open-lows-tests` | WSS·재접속과 과거 증거를 구분했다. | 묶음 |
| `p1-001c-open-lows-tests / rapid-reconnect+WSS` | W/fallback_test.go TestRapidReconnectsAcrossFallback. 첫 tick 전에 gRPC 실패와 WSS의 pin 발표·철회를 교대로 보낸다. 즉시 재접속 세 번 뒤 네 번째 WSS에서만 대기를 더한다. | M gRPC 때 quick을 초기화하면 대기가 gRPC 네 번뿐이라 실패했다. |
| `p1-001c-open-lows-tests / r3-goroutine` | G/wss_limits_test.go TestWSSMessageLimitFromTheGateway의 기존 goroutine 단언을 단독으로 확인했다. | M workertransport.binaryConn.Close에 끝나지 않는 goroutine 하나를 추가했다. 크기·종료 코드 실패 없이 213행의 종료 대기만 5.04초 후 실패했다. |
| `p1-001c-open-lows-tests / #47-comment` | internal/controlplane/renewal_integration_test.go renewalPlane.serve 117–118행의 마지막 전송이 pin이라는 주석 수정. TestUpdatesReplayOverTheStream에서 replay update가 뒤에 올 수 있다. | 주석 수정도 허용 경로 밖이다. |
| `p1-001c-open-lows-tests / TestWSSChecksServer` | G/wss_test.go TestWSSChecksServer. bufconn에서 실제 TLS와 HTTP 요청 읽기를 끝내고 요청 0건, 검증 호출과 handshake 실패를 모두 확인한다. | N WSS의 VerifyConnection을 빼자 HTTP 요청 1건을 검출했다. |
| `p1-001c-open-lows-tests / r3e 출력` | 5f52ad9 전후의 과거 3회 출력 가운데 빠진 두 회는 복원할 수 없다. | 기존 증거를 고치지 않았다. TCPConn.CloseWrite를 쓰는 FIN 재실행은 이 환경에서 불가능하다. |
| `p1001d-open-lows-worker-tests` | 갱신 fixture가 발급한 값과 Worker가 기록한 값, gateway가 읽은 메시지를 나눠 확인한다. | 묶음 |
| `p1001d-open-lows-worker-tests / B-L21` | W/renewal_test.go TestRenewedCertificateIsTakenUp. 발급을 직렬화하고 첫 CSR의 발급을 다음 stream의 replay 확인 직후로 미룬 순서를 강제한다. 뒤의 CSR에도 남은 갱신을 보낸다. 침묵으로 첫 요청 기회를 잃으면 새 등록부터 다시 한다. | M 새 Hello의 LastControlSeq를 0으로 고정하자 issued_after_replay_check도 실패했다. |
| `p1001d-open-lows-worker-tests / B-L22` | W/renewal_test.go TestRenewalContinuesOnTheSameStream/spent와 W/keys_test.go TestASpentKeyIsDropped, TestUndeletableKeysAreKept. 한 stream에서 seq 2와 3의 다른 key를 요구한다. 침묵과 중간 heartbeat를 구분해 아래와 같이 제한적으로 다시 한다. 삭제 실패 사례는 첫 CSR에서 끊고 같은 key의 재요청, 새 key와 stale 기록을 확인한다. | M spent && seq != 2는 같은 key로 검출했다. spent 무시는 pending 대기 실패, discard 제거는 stale 대기 실패로 검출했다. |
| `p1001d-open-lows-worker-tests / B-L23` | W/renewal_test.go TestRenewalContinuesOnTheSameStream/rejected_update. 기존 TestRenewedCertificateThatDoesNotFitIsNotUsed를 유지하고 별도로 거절한 update의 Ack 뒤 같은 stream에서 같은 key로 보낸 CSR을 요구한다. 침묵 없는 재접속은 즉시 실패한다. | M Ack 뒤 불필요한 errStateChanged 반환으로 재접속하면 다음 CSR 전에 실패했다. |
| `p1001d-open-lows-worker-tests / B-L24` | W/renewal_test.go TestRenewedCertificateIsTakenUp. 실제 수신이 필요한 세 경우는 Ack 1을 반드시 읽어야 한다. 새 인증서의 Hello가 seq 1인데 Ack를 읽지 못했다면 관찰을 새로 시작한다. 유실 사례는 발급한 stream을 Recv 전에 끊고 바로 다음 Hello의 인증서·seq로 판정한다. | M 150·300 ms 늦게 읽기 통과. Ack seq +1, Ack 누락, Hello seq 0 검출. 재시도 상한과 중단 구별은 아래 1차 리뷰 수정에 적었다. |
| `p1001d-open-lows-worker-tests / 민감한 곳` | 인증서·key 제품 파일을 수정하지 않았다. | 변형은 임시 overlay에만 뒀다. |
| `p1001d-open-low-gateway-deadline-test` | 실제 handler와 method 사이의 기한 전달을 본다. | 묶음 |
| `p1001d-open-low-gateway-deadline-test / B-L25` | G/live_test.go TestDeadlinesWhileTheHandlerRuns와 TestNoDeadlineAfterTheHandlerReturned. 실제 gRPC method context에서 holdWrites와 restartCallLimit을 부른다. Connect의 읽기·쓰기 횟수는 0/0→0/1, Fetch는 1/1→2/2이며 반환 뒤 둘 다 그대로다. | N Connect controller 전달 제거, 설정 최초 적용 제거, 재설정 제거, live.end 무효화를 각각 검출했다. |
| `p1001d-open-low-gateway-deadline-test / 민감한 곳` | gateway의 handler와 controller 제품 코드는 유지했다. | 시험용 writer만 사용했다. |
| `p1001d-time-dependent-tests-false-pass` | 창 안에 끝나지 않았다는 관찰을 잠금 대기·해제·결과로 바꿨다. | 묶음 |
| `p1001d-time-dependent-tests-false-pass / TestRotationRemovesOnlyWhatItRead` | G/identity_test.go TestRotationRemovesOnlyWhatItRead. 읽은 직후와 지우기 전 각각 다음 회전의 identitiesLocking 진입과 synctest.Wait 정지를 확인하고 해제 뒤 두 번째 준비 결과를 본다. | N lockIdentities 호출 제거 시 두 지점에서 조기 완료를 검출했다. 5회 반복했다. |
| `p1001d-time-dependent-tests-false-pass / TestAServerReadsTheCertificatesOfOneMoment` | G/identity_test.go TestAServerReadsTheCertificatesOfOneMoment. 두 인증서 사이에서 같은 방식으로 대기를 확인하고 해제 뒤 실제 회전 결과를 읽는다. | N 잠금 제거 시 조기 완료와 준비 인증서 누락을 검출했다. 5회 반복했다. |
| `p1001d-time-dependent-tests-false-pass / TestServeWaitsForTheCertificateCommands` | cmd/controlplane/spelling_test.go TestServeWaitsForTheCertificateCommands의 300 ms 창. | 허용 경로 밖. gateway 함수만 호출해도 serve가 잠금을 우회하는 경우는 남는다. |
| `p1001d-time-dependent-tests-false-pass / TestTrustChangeEndsTheChannel` | W/trust_test.go TestTrustChangeEndsTheChannel. 첫 연결에서 신뢰 변경 전에 침묵으로 끊기지 않도록 첫 tick을 실패 기한 뒤로 뒀다. 신뢰 변경 뒤 fingerprint 거절 두 건과 첫 연결 수명 이후의 추가 거절을 기다린다. 회복 뒤까지 폐기한 인증서 위의 호출이 없는지도 확인한다. | M errTrustChanged 대신 계속 실행하면 철회 후 거절 두 건이 없어 실패했다. |
| `p1001d-time-dependent-tests-false-pass / TestWaitingForTheLockEnds` | W/review3_test.go TestWaitingForTheLockEnds. 실행 중인 Worker가 실제 잠금 재시도에 들어가면 취소한다. 명령 둘은 synctest로 1분 전체를 기다린 뒤 ErrStateBusy와 기한을 확인한다. | M 잠금 오류 매핑 제거 시 두 명령 모두 실패했다. 같은 파일의 TestStoppedWhileItStartsAgainFromZero는 첫 tick 전에 gateway의 잠금 신호를 기다린다. 그 밖의 잠금 변형은 아래에 적었다. |
| `p1001d-missing-tests` | 명령 철자·상태 파일·이전 버전을 구분했다. | 묶음 |
| `p1001d-missing-tests / ca rotate 철자` | cmd/controlplane/spelling_test.go TestEveryCommandTakesTheCADirectoryAsSpelled의 표에 ca rotate 추가가 남았다. | 허용 경로 밖이다. |
| `p1001d-missing-tests / config status의 입구` | C/spelling_test.go TestConfigStatusCleansTheFlag. alias/.. 인자 실행 뒤 실제 bound flag와 출력을 모두 읽어 ReadStatus의 내부 정리와 구분한다. | N requireDir의 정리 결과 대입을 제거하자 flag에 alias/..가 남아 실패했다. |
| `p1001d-missing-tests / lock 없이 사람이 worker.json을 고침` | W/lock_test.go TestManualStateEditSurvivesChange. 잠금에 참여하지 않은 변경 뒤 changedOutside, change의 거절, callback 미실행과 편집 보존을 본다. | N 다시 읽은 값의 동등성 검사를 제거하자 callback 실행과 덮어쓰기를 검출했다. 비교 이후의 비협조적 동시 쓰기까지 보장하지 않는다. |
| `p1001d-missing-tests / 앞 판 binary로의 폐기` | internal/enrollment/update_integration_test.go TestRollbackAfterTheWorkerMoved의 00012 rollback 뒤 앞 판 controlplane binary로 폐기를 확인하는 시험이 남았다. | migration·DB와 controlplane 실행은 범위 밖이다. 기존 rollback 시험은 앞 판 binary의 증거가 아니다. |
| `p1001d-flaky-configsync-under-load` | W/config_test.go와 W/helpers_test.go. 리뷰 A가 실제 loopback에서 게시 실패를 재현했다. 두 증상을 M의 강제 침묵으로 재현하고 test의 100/200 ms 설정으로 분류했다. | 두 test만 첫 tick 1분, 침묵·lease 2분으로 분리했다. 아래에 취소 위치별 결과와 실제 TCP 미확인 범위를 적었다. |
| `p1001d-flaky-configsync-under-load / pkg-stress-3` | W/config_test.go TestRunFollowsAgainAfterReconnecting. 최초 applied 보고 뒤 명시적으로 연결을 끊는다. 두 revision의 fetch 두 번을 유지한다. | 리뷰 A의 실제 실행에서는 미재현. M 첫 fetch 도중 응답 350 ms 지연 시 기존 3/3회 fetch 세 번, 수정 후 3/3회 두 번. |
| `p1001d-flaky-configsync-under-load / pkg-stress-4` | W/config_test.go TestRunPublishesWhatWasChanged. 변경 세 건의 한 번 게시, 양쪽 전달과 충돌 해결을 유지했다. | A의 실제 12회 중 2회 desktop 대기 실패. M에서 반복 침묵 시 같은 증상, 중단을 풀면 게시·적용 성공. 수정 후 반복 통과. |
| `p1001d-flaky-configsync-under-load / pkg-stress-1·2·6` | 과거 두 test에서 찾은 gateway.holdWrites 경쟁은 fb4dde5에서 수정됐다. | 리뷰 A 12회와 B 6회 실제 실행에서 DATA RACE 보고 없음. M의 수정본 반복도 보고 없음. 이 사실만으로 실제 전송의 모든 경쟁을 배제할 수 없다. |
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

여섯 process 모두 PASS, exit 0. 각 test 120회다. 두 실행 모두 shell이 background nice(5) 조정을 거부했지만 process 여섯 개씩은 실행됐다. 과거의 load 약 44, package 전체 동시 TCP 실행과 일치하지 않는다. 이 최초 실행만으로는 원인 분류를 보류했다. 리뷰 1차 뒤 재현과 분류, helpers_test.go 변경은 아래에 적었다.

### 변형과 인계

`go test -overlay=<임시 JSON> -race -count=1 -timeout=60s -run '^Test이름$' ./해당/package`로 제품 파일 하나의 사본을 바꿨다. gateway 잠금 변형은 count=5다. N은 변형 대상 파일만, M은 메모리 전송도 포함했다. 실제 DB가 필요 없는 TestSetupBudget은 제품 변경 범위에 해당하는 helper를 변형했다. 컴파일 실패는 검출에 넣지 않았다. spent 변형에서 사용하지 않는 변수가 생긴 시도와, 이미 지운 csrSeq와 비교해 동작이 같아 통과한 시도가 있었다. `spent && false`로 바꿔 무시하는 동작을 확인했다. discard 제거 시 실패 정리 중 mock을 되돌리는 경쟁도 한 번 나와 그 test가 실패해도 Worker 종료를 기다리게 고쳤다. 다시 돌리자 stale 미기록 단언만 실패했다.

새 제품 결함을 확인하지 못했다. 구현자 sandbox에서는 실물 keychain, 앞 판 binary와 DB rollback, Docker 통합, 실제 loopback 반복을 검증하지 않았다. gate smoke의 별도 기한은 t.Deadline보다 1분 이르다. 기존 호출은 t.Deadline을 받는다. 더 이른 공유 context를 그대로 쓰려면 허용 경로 밖의 internal/gatesmoke/harness_integration_test.go newLab의 testdb.New(t)를 NewContext(t, ctx)로 연결해야 한다(TestP1GateSmoke).

최초 작업 checkout의 linked Git index.lock 쓰기가 거부됐고 권한 요청도 거절됐다. 변경 파일은 checkout에 두고 같은 base와 branch 이름의 임시 로컬 clone에 commit했다. 원래 branch ref는 이동하지 않았다. push하지 않았다.

이 구현 worktree에서는 `git rev-parse HEAD FETCH_HEAD`가 각각 `0d8cac7`, `b1f6ae6`으로 시작한다. 이번 비교 기준은 시작 시 작업 파일과 차이가 없던 FETCH_HEAD다. 다른 checkout의 로컬 객체 보유 여부는 검증하지 않았다.

## 독립 리뷰 1차 뒤의 수정 · 2026-12-24

PR #55 `b1f6ae6a5a0a5aa42aefbf327688233f4c2a47ef`에 대한 독립 리뷰 A와 B는 **각각 FAIL**이다. A의 medium 4건, low 5건과 B의 medium 2건, low 4건을 아래에 모두 적었다. high는 양쪽 모두 없었다. 두 보고서와 A의 실패 출력 세 종류를 읽은 뒤 한 번에 수정했다. 아래 판정과 재현은 구현자의 자체 검사다. 원 reviewer가 다시 보고 닫기 전까지 medium은 열려 있다.

| reviewer와 심각도 | 원래 지적 | 이번 조치와 남은 확인 |
|---|---|---|
| A-M1 medium 필수 · B-M2 medium 필수 | heartbeat 후 쓰기 기한 갱신 삭제가 gateway 전체를 통과했다. main의 두 전송은 검출했다. | G/lease_test.go의 가상 시계에 실제 liveController와 deadlineWriter를 연결했다. Hello와 각 heartbeat의 Ack 뒤 누적 설정 횟수를 단언한다. G/server_test.go의 주석과 두 전송의 준비 순서도 수정했다. B가 별도로 찾은 Hello 직후 두 배 lease도 별도 경계로 검사한다. |
| A-M2 medium 필수 | 유실 사례가 재전송의 정상 Ack까지 거부했다. 실제 1/12회 실패, 당시 원인을 가릴 log가 없다. | W/renewal_test.go에서 발급·절단 stream, Hello의 인증서와 seq, Worker log를 함께 본다. 아래의 취소 실험으로 같은 경로를 만들었다. A의 단일 출력만으로 그때의 중단 지점은 모른다. |
| A-M3 medium 필수 · B-M1 medium 필수 | B-L24의 수신 관찰이 400 ms에서 100 ms로 짧아졌다. 침묵 없이 늦게 읽으면 10초 뒤 실패한다. | W/renewal_test.go에서 Ack를 읽지 못한 채 갱신 Hello가 오면 새 시도에서 수신을 입증한다. 세 번 모두 놓치면 실패한다. |
| A-M4 medium 필수 · B-L2 low 기록 필수 | 실제 동시 실행 증거와 설정 동기화 원인 분류가 없다. | 아래에 두 리뷰 실행, 코드 경로, 주입 실험과 test 수정 근거를 기록했다. 조정 agent의 수정 후 TCP 부하 실행은 남았다. (2026-12-25의 덧붙임, 기록 작성 agent: 구현자가 쓴 때의 상태다. 그 뒤에 조정 agent가 `5b74c5c`에서 돌렸다: 아래 "독립 리뷰 1차 뒤의 수정을 조정 agent가 돌린 결과". B의 R2-L2) |
| A-L1 low 종료 전 필수 · B-L1 low 기록 필수 | 넘긴 작업이 registry에 연결되어 있지 않다. | 52행의 해당 파일·test와 gate smoke 호출 위치만 명확히 했다. 목록과 registry는 바꾸지 않았다. 조정 agent가 등록한다. (2026-12-25의 덧붙임, 기록 작성 agent: 등록했다. 자리는 아래 "넘긴 줄과 리뷰의 low를 등록한 자리") |
| A-L2 low backlog | 목록 밖의 TestRenewalWithASkewedClock이 4/12회 실패했다. 한 번 발급하고 재전송하지 않는다. | **52행 밖 추가 수정**. W/renewal_test.go에서 발급을 직렬화하고 발급 직후 송신 전에 강제로 끊는다. seq 0에 같은 DER을 다시 보내고 replay 확인 뒤 발급된 경우 다음 CSR에도 그 DER을 보낸다. 단 한 번 발급, 실제 교체와 그 인증서·seq 1의 Hello를 요구한다. |
| A-L3 low backlog · B-L3 low backlog | 재시도·최종 실패에서 관찰값과 Worker log가 빠졌다. | W/renewal_test.go logExchange와 W/worker_test.go TestRunBacksOff에서 시도가 끝날 때마다 관찰 결과를 기록한다. 실패 출력과 `-v`에 각 시도의 Hello 목록·seq, Ack 번호, 메시지 수와 script 오류 또는 시도 수·heartbeat 수신 여부, Worker log가 남는다. |
| A-L4 low 표현 · B-L4 low backlog | 첫 단락의 통과 상태와 lease·Ack·설정 동기화 행의 주장, B-gap-1의 cache 전제, 로컬 commit과 WSS 주석이 부정확했다. | 위 본문에 시점과 검증 범위를 구분하고 G/wss_test.go에 bufconn을 명시했다. 제품은 재개 cache를 설정하지 않는다. 아래 조정 agent 원문은 그대로 보존했다. |
| A-L5 low backlog, 약화 미입증 | 신뢰 변경 뒤 거절 두 건이 300 ms 연결 수명보다 먼저 올 수 있다. | W/trust_test.go에서 두 거절 뒤 수명의 두 배를 지난 시점의 거절 수를 읽고 추가 거절 뒤에만 복구한다. 옛 1.5초는 GOAWAY가 일어날 기회를 줬다. 실제 GOAWAY 수신이나 follower 종료를 관찰하지는 않았다. 두 reviewer의 follower 잔류 변형은 main과 리뷰본 모두 놓쳤다. 이번에도 별도 follower의 종료를 증명한다고 주장하지 않는다. |

### 갱신의 판정과 중단 실험

- W/client.go:488–530, 558–589, 611–699, 705–727에서 침묵은 context를 취소한다. 연결·Hello·settle·CSR 생성 전후에 끊기면 발급까지 가지 못하거나 송신된 CSR만 남을 수 있다. 발급 뒤에도 gateway Send 실패, 수신 goroutine과 취소의 경합, 다음 heartbeat 송신 실패로 `ended`가 수신함을 비우는 경로, stream 종료로 update가 처리되지 않을 수 있다. 정상적으로 같은 stream에 먼저 실린 update와 그 뒤의 종료는 수신 순서대로 온다. gateway handler 반환만으로 Worker의 로컬 context가 즉시 취소되는 것은 아니다.
- keep은 W/client.go:415–442, 737–745, 787–805, 869–918에서 잠금, 재읽기·비교, 키 로드, 인증서 쓰기, 상태 저장을 거친다. 잠금 취득 때 취소되면 W/lock.go:30–44에서 context 취소가 돌아온다. 이때 `could not keep an update`의 `errorClass=cancelled`와 `Unavailable`이 남을 수 있다. why를 지난 송수신 오류의 침묵 문구와 다르다. 잠금을 이미 얻었다면 취소돼도 저장까지 갈 수 있다. 상태 변경·실제 저장 오류는 별도 오류이며, 맞지 않는 인증서를 무시하고 seq만 올린 경우도 새 인증서 검사에서 통과할 수 없다. 이 fixture에는 외부 writer가 없다.
- 절단 후 첫 Hello가 이전 인증서·seq 0이면 아직 적용 전이다. 재전송분의 Ack는 허용하되 그 실행으로 유실 복구를 입증하지 않는다. 침묵·상태 작업 취소나 절단에 따른 Unavailable 기록을 확인해 새 등록으로 다시 한다. 새 인증서·seq 1이어야 적용 후 절단이다. 발급한 stream에서 Recv 전에 끊었다는 기록과 읽힌 Ack가 없음을 이 경우에 요구한다. seq 0의 새 인증서, seq 1의 이전 인증서, 잘못된 Ack는 실패다.
- 수신이 목표인 세 경우에는 갱신 후 CloseSend와 `ended(nil)`의 한 interval을 넘겨 Worker가 떠나도 재전송이 없다. 새 인증서·seq 1을 본 뒤 gateway의 실제 수신 목록을 확인한다. 수신이 없으면 100 → 300 → 900 ms 간격으로 최대 세 번의 독립 실행만 허용한다. 이후 stream에서 seq 1을 봤다는 사실만으로 수신을 인정하지 않는다.
- 임시 M overlay에서 `GOMAXPROCS=1 go test -race -v -count=4 -timeout=3m -run '^TestRenewedCertificateIsTakenUp$' -overlay=<JSON> ./internal/worker/`로 update Send 직후 다음 Recv를 150 ms와 300 ms 늦췄다. 각각 4/4회 통과했다(13.622초와 15.532초). 두 실험 모두 실제 수신이 필요한 12개 하위 실행에서 첫 관찰 중단을 12번 기록했다. 매번 읽기 전에 끊는 대조군은 세 수신 시나리오 모두 세 시도 뒤 실패했다.
- 같은 명령의 count=1에서 유실 사례의 첫 시도만 ① 발급 후 전달 전 Unavailable ② Send 전 stream 취소까지 대기 ③ Send 직전부터 세 interval 동안 상태 잠금 보유로 바꿨다. 셋 모두 재시도 후 통과했다. ③은 실제 cancelled → Unavailable, Hello seq [0, 0, 1], 재전송 Ack [1]이었다. 다음 시도는 [0, 1], Ack []였다. ①을 매번 강제하면 세 번 뒤 실패했다.
- TestRenewalContinuesOnTheSameStream은 첫 CSR 응답 250 ms 지연과 첫 시도 105 ms 지연에서 각각 통과했다. 매번 응답을 취소까지 보류하면 두 경우 모두 실패했다. TestRunBacksOff도 앞선 거절 여섯 번 뒤 일곱째 시도마다 Hello 응답을 보류하자 세 번 뒤 실패했다. 각 회차의 log가 출력됐다.
- **점검 중 추가 재현**. TestRunBacksOff의 첫 시도에서 일곱째 Hello 응답 직전 상태 잠금을 300 ms 잡았다. W/client.go:636–642, 756–776에서 settle 취소가 stateError로 나간다. 리뷰본은 cancelled와 Unavailable을 기록하고 heartbeat 누락으로 실패했다. W/worker_test.go의 streamInterrupted가 갱신과 이 경로를 함께 구분하도록 하고, 시험 종료 자체의 취소가 섞이지 않도록 stop 전에 판정했다. 같은 주입으로 재시도 후 통과했다(3.93초).

### 설정 동기화 원인 분류

**두 증상 모두 이 fixture의 짧은 침묵 기한에 의한 test 문제로 분류한다.** 관찰한 변경이 정상 연결을 되찾고도 사라지거나 영구 대기하는 경로를 찾지 못했다. 계속 끊기는 동안에는 게시가 무기한 미뤄질 수 있다.

- 리뷰본의 실제 loopback에서 A는 `go test -race -c -o <tmp>/worker.test ./internal/worker/` 뒤 W에서 `GOMAXPROCS=1 <tmp>/worker.test -test.timeout=20m` 여섯 process 동시 실행을 두 번 했다. 둘째는 A-M2 실패 출력만 늘렸다. 게시 2/12회 실패, 재접속 0/12회 실패였다. laptop에는 각각 네 번과 세 번의 침묵, seq 1·Pending 3·Drift 2, desktop에는 v1이 남았다. B의 같은 형태 한 차례는 6/6 통과했다. DATA RACE 보고는 없었다. 보고된 부하는 약 15–16이며 과거 약 44와 동일하지 않다.
- W/client.go:488–530, 635–650에서 침묵이 stream과 follower를 함께 취소한다. 이전 follower 종료를 기다린 다음 재접속한다. Hello 승인과 settle 뒤 W/config.go:217–232의 followConfig가 새 Syncer를 만든다. W/configsync/sync.go:357–361, 647–705, 839–860과 run.go:71, 107–109, 157–191에서 경로별 관찰 시작 시각은 메모리에만 있다. 매번 첫 조사부터 동일 digest를 적어도 2초 간격으로 다시 봐야 한다. Pending은 관찰한 변경 수다. 새 stream은 디스크와 ledger를 다시 대조한다. 200 ms 침묵으로 거듭 끊기면 10초 안에 조사·재확인·Git 작업·게시·수신이 끝나지 않을 수 있다.
- 제안 작성 중 취소는 오류로 돌아간다. 전송 전에는 sync.go:1248–1291에서 Proposed를 저장한다. 전송·응답 중 취소는 W/config.go:164–211에서 일반 오류이며 권한 거절로 기록되지 않는다. head가 그대로면 다시 조사해 게시한다. 이미 저장됐으면 다음 List가 새 head를 주고 sync.go:614–644, 1351–1387, 1416–1426, 1464–1473에서 전송한 내용과 대조해 적용한다. parent가 먼저 이동하면 mismatch를 받고 다시 조회한다. 적용 중단은 같은 파일 538–562, 1561–1618, 1733–1757에서 journal과 ledger로 복구한다.
- desktop도 승인된 stream에서 List 또는 Await 뒤 List, fetch·검증·적용을 끝내야 한다. 알림이 끊겨도 새 follower가 처음부터 조회한다. pack을 받아 ingest하고 Fetched를 저장하기 **전**에 끊기면 같은 revision의 fetch가 한 번 더 필요하다. 그래서 파일 출현 뒤에 첫 applied 보고까지 본 후 명시적으로 끊도록 했다.
- M에서 리뷰본 W/config_test.go·helpers_test.go를 임시 overlay로 주고 위 단독 명령의 count=1, TestRunPublishesWhatWasChanged로 실행했다. 첫 Pending 3 보고부터 11초 동안 fakeRegistry.Heartbeat가 취소까지 응답을 보류하자 10.80초에 같은 desktop 대기 실패와 양쪽 상태를 재현했다. 관찰 기한만 30초로 둔 대조 실험은 보류 해제 뒤 33.29초에 전체 통과했다. 30초는 제품이나 제출 test에 넣지 않았다.
- 별도 실험에서 첫 WorkerPublish의 저장 전과 head 반영 직후 응답 전에 각각 heartbeat를 막고 RPC 취소를 확인한 뒤 풀었다. 각각 16.51초, 14.31초에 통과했다. 최초 변경 한 번 게시, 충돌 중 게시 금지, 해결 뒤 반영도 유지됐다. TestRunFollowsAgainAfterReconnecting은 첫 WorkerPack을 350 ms 잡고 그동안 heartbeat를 막자 리뷰본은 3/3회 fetch 세 번으로 실패했다. 수정본에 같은 지연을 두자 3/3회 통과했다. 실험용 overlay의 파일 매핑 오기를 바로잡고 다시 실행한 결과다.
- 두 test만 W/helpers_test.go의 별도 lease와 W/config_test.go의 followWithoutHeartbeats를 쓴다. 설정 동기화는 Hello 뒤 시작되며 heartbeat를 기다리지 않는다. 첫 tick 1분, 침묵과 gateway lease 2분이므로 단계별 10초 기한 안에 200 ms 절단이 개입하지 않는다. 다른 test의 기본 lease는 5초 그대로다. 실제 실패 당시의 정확한 syscall·취소 시점, 모든 디스크 오류와 crash, 수정본의 TCP 부하 결과는 미확인이다. BL-057로 넘길 제품 결함을 입증하지 못했다. (2026-12-25의 덧붙임, 기록 작성 agent: "TCP 부하 결과는 미확인"은 구현자가 쓴 때의 상태다. 그 뒤에 조정 agent가 `5b74c5c`에서 실제 loopback의 부하로 돌렸다: 아래 "독립 리뷰 1차 뒤의 수정을 조정 agent가 돌린 결과". B의 R2-L2)

### 이번 task가 바꾼 G 7개·W 22개와 fixture의 시간 점검

각 행은 해당 test가 쓰는 공통 fixture 행도 포함한다. '기한만'은 정상 판정이 사건이나 값에 달려 있고, 극단적 정지로 실패 기한을 넘으면 거짓 실패할 수 있다는 뜻이다. package 전체의 실행 제한은 별도다.

| test 또는 공통 fixture | 남은 실제 시간 | 느린 장비의 영향 | 침묵 절단 처리와 거짓 실패 가능성 |
|---|---|---|---|
| G/start·harness·fakeRegistry·bothTransports | TLS header 5초, stream 10초, 정리 대기 5초, 5 ms 관찰 | 기한만 | Worker Run 없음. 전송 지연은 아래 lease에 영향 |
| G TestLease / leaseEnds·leaseStream·deadlineWriter | wire Hello·lease 400 ms, 쓰기 800 ms. clock은 가상 60초 | VerifyPeer를 두 Send까지 막았다. 큐 이후 전송 자체가 지연되면 가능 | Worker 침묵 없음. 전송이 끊기면 실패. 연장과 경계는 스케줄링과 무관 |
| G TestRotationRemovesOnlyWhatItRead · TestAServerReadsTheCertificatesOfOneMoment / observeIdentityWait·checkIdentityWait | 경합 중 1분 잠금 기한과 retry는 synctest, 준비 파일은 실제 I/O | 경합 창 없음 | stream 없음. 잠금 진입·정지·해제 후 결과를 검사 |
| G TestNoDeadlineAfterTheHandlerReturned · TestDeadlinesWhileTheHandlerRuns / handler·deadlineWriter | 1분은 기록하는 설정값 | 경과 시간 조건 없음 | Worker 없음. 반환 전후 호출 횟수 검사 |
| G TestGatewayHandshakeBudget / HTTPServer | 5초 설정값 | 기다리지 않음 | 연결 없음 |
| G TestWSSChecksServer / bufconn·TLS·HTTP reader | 3초 | 기한만 | Run 없음. 요청 수·검증 호출·실패 확인, 기한 만료로 성공 불가 |
| W/startPlane·startConfigPlane·plane.serve·enroll·testCA | 재bind 최대 100×10 ms, TLS header·Hello와 기본 lease 각 5초, 등록 30초, 명령 잠금 1분 | 기한만. 인증서 시각은 실제 시계, 유효 기간을 넘는 정지는 제외 | 등록에는 침묵 없음. 실제 gateway의 lease 절단은 Run이 재접속. scripted Connect는 기본 lease를 쓰지 않음 |
| W/start·running.wait/stop·waitFor[Logged]·syncBuffer | 기본 tick 100 ms, 침묵 200 ms, 재시도 10–40 ms에 jitter, 사건·종료별 10초, 관찰 5 ms | 짧은 침묵은 가능 | 각 행의 복구 방법을 적용. 반복 중단으로 사건이 없으면 실패 |
| W/startScripted[By]·startUpdateScript[At]·updateScript.answerAfter/record/snapshot | 별도 응답 기한 없음. beforeHeartbeats 사용 시 tick 1분, 침묵 2분 | 후자는 사건별 기한을 먼저 넘김 | 응답을 기다리는 동안 절단되면 Run이 재접속. script 오류는 정리 때도 실패 |
| W/renewalScenario·withResponsiveStream·streamInterrupted·logExchange | 시도별 tick 100/300/900 ms, 침묵 두 배, 최대 세 번 | 가능 | 매번 새 등록·script. 중단이 세 번이면 거짓 실패 가능. 관찰값과 log 보존 |
| W TestRenewedCertificateIsTakenUp / issue·replay | 위 세 간격과 Ack 후 한 interval, wait별 10초 | 가능 | 발급 전 중단은 재시도, 발급 후 절단은 재전송 또는 위 Ack·Hello 판정. 세 번 중단 시 실패 |
| W TestRenewalWithASkewedClock / startUpdateScriptAt | 기본 간격, Worker 시계 −10분, 첫 인증서 수명 3분 | 10초 기한만 | 발급 전 재요청, 발급 후 seq 0에 재전송, 보관 뒤 새 Hello를 기다린다. 중단이 계속되면 실패 |
| W TestRenewalContinuesOnTheSameStream / spentAck·ctlAck | 세 간격, 같은 stream의 다음 CSR까지 10초 | 가능 | 침묵·취소 또는 spent 처리 전 추가 tick은 재시도. 세 번이면 실패 가능. 잘못된 key·빠진 Ack·근거 없는 재접속은 실패 |
| W TestASpentKeyIsDropped / firstKeyOnly·serveAcks | 기본 간격, 10초 | 기한만 | 첫 key 재요청마다 답한다. 중단을 허용하고 다음 key·상태를 대조. 계속 끊기면 실패 |
| W TestUndeletableKeysAreKept / memKeychain·firstKeyOnly | 기본 간격, 10초 | 기한만 | 첫 CSR 절단 뒤 같은 key에 계속 답한다. 중간 절단은 재접속·settle로 회복. stale 기록·새 key 검사. 계속 끊기면 실패 |
| W TestRunBacksOff / scripted.times·saidWaits·checkRetryClock | 초기 20/40/80 ms 하한, 거절 구간 beforeHeartbeats. 수락 구간 세 간격 | 느리면 하한에는 유리. 침묵 가능 | 수락 전후 침묵·settle 취소이면 새로 시작. 세 번이면 실패 가능. reset은 기록값, 실제 retry 경계는 가상 시계 |
| W TestAutoBacksOffAcrossTransports / startScriptedBy·downResolver·checkRetryClock | beforeHeartbeats, 20/40/80 ms 하한, 10초 | 기한만 | 정상 구간에 침묵 없음. 조기 절단으로 순서·간격이 바뀌면 실패 |
| W TestRapidReconnectsAcrossFallback / scriptedWSS·transportsSeen | beforeHeartbeats, 10초 | 기한만 | 첫 tick 전 완료. 의도한 gRPC 거절과 pin 변경 이외의 절단은 순서 검사에서 실패 |
| W TestRunTellsRefusalsFromFaults · TestGatewayVersionTwoIsReported / scripted.Connect | beforeHeartbeats, 10초 | 기한만 | 의도한 거절·일시 오류를 판별. 침묵 전 완료, 잘못된 상태·시도 수는 실패 |
| W TestTrustChangeEndsTheChannel / twoCertGateway | beforeHeartbeats, 300 ms age, grace 1분, 600 ms 하한, SyncInterval 20 ms, 사건별 10초 | 하한은 안전, 기한 초과 가능 | 침묵 전 신뢰 변경·재접속. 거절·복구 신호가 없거나 폐기 인증서의 호출이 보이면 실패 |
| W/meanwhile·waitForStateLock·stateLockWaiting·readStateFile | profile 관찰 1 ms 간격·5초, 실제 dirlock 재시도 20 ms | 정지·프레임명 변경으로 실패 가능 | hook 자체에 stream 없음. 대기를 놓치면 실패 |
| W TestAnEnrollmentRemovesOnlyTheKeyItWasAskedToReplace / thisReturned·keyring mock | 잠금 관찰·등록 기한 | 기한만 | stream 없음. 읽기 순서와 결과 대조 |
| W TestStateWritersTakeTurns · TestAStateDirectorySpelledAnotherWay / meanwhile·session.change | 잠금 관찰·명령 기한 | 기한만 | Run 없음. 해제 후 두 결과를 확인 |
| W TestManualStateEditSurvivesChange / session.change | 실제 파일 I/O | 경과 시간 조건 없음 | stream 없음 |
| W TestWaitingForTheLockEnds / dirlock | 기본 간격, 10초·5초·종료 3초. 명령 1분은 가상 | 기한만 | 요청 중 절단되면 다음 요청 또는 다음 enrollment 읽기가 같은 잠금에서 대기. 계속 끊겨 pending이 없으면 실패 |
| W TestStoppedWhileItStartsAgainFromZero / updateScript·held | beforeHeartbeats, 10초·관찰 5초·종료 5초 | 기한만 | 침묵 전에 OutOfRange와 잠금 대기를 관찰. 취소가 오류면 실패 |
| W TestReplacedWhileTheWorkerReads / readStateFile·openedWith | 기본 간격, 관찰 5초·교체 30초·세션 10초 | 기한만 | 읽기 경합은 stream 전. 절단돼도 교체 인증서로 열린 세션을 기다린다. 반복 절단 시 기한 실패 가능 |
| W TestResumedGatewayVerification / gatewayHandshake·bufconn | 각 연결 I/O 5초 | 기한만 | Run 없음. ticket과 DidResume 확인 |
| W TestGatewayProxyFromEnvironment / child·httptest | 자식의 등록·두 전송에 공유 10초 | 기한만 | Run 없음. CONNECT 수·거절과 context 확인 |
| W/configStore·startConfigPlaneWithLease·followWithoutHeartbeats | tick 1분·침묵/lease 2분, Await 2초, quiet 2초, gateway 호출 제한 10초당 40회 | Git·I/O가 단계 기한을 넘으면 가능 | 위 두 test에서는 200 ms 침묵 절단이 없다. 무한 재접속은 성공 조건이 아님 |
| W TestRunPublishesWhatWasChanged / WorkerPublish·holds·gone | SyncInterval 400 ms, 단계별 10초 | 기한만 | 임의 절단 뒤 재조사·적용 가능. 반복 절단으로 게시나 전달이 지연되면 실패 |
| W TestRunFollowsAgainAfterReconnecting / WorkerPack·said·serveSame | SyncInterval 30 ms, 단계별 10초 | 기한만 | 첫 보고 뒤 서버 중단은 필수. 임의 fetch 중단이면 횟수 검사에서 실패 가능. 제출 설정에서 200 ms 절단을 없앴다 |

### 구현자 검증

M은 앞에서 설명한 임시 메모리 전송이다. 제품과 표준 라이브러리 원본을 수정하지 않았다. `go test -race -count=50 -timeout=40m -overlay=<mem.json> -run '^Test(…)$' <package>`를 기본값과 GOMAXPROCS=1에서 실행했다. 아래는 같은 행의 test 이름을 묶은 package 시간(초)이다. shell의 background nice 조정 거부가 있었고 각 실행의 종료 상태를 따로 확인했다.

| 범위 | 기본 | GOMAXPROCS=1 |
|---|---:|---:|
| G 표 7개 | 51.070 | 50.810 |
| G TestLease, 두 Send 전에 registry를 잡도록 순서 확정 뒤 재실행 | 43.577 | 43.347 |
| W 잠금 7개, TLS 재개·proxy, 버전·거절, AutoBacksOff·RapidReconnects 13개 | 185.454 | 184.192 |
| W TestASpentKeyIsDropped·TestUndeletableKeysAreKept·TestTrustChangeEndsTheChannel | 145.437 | 144.426 |
| W TestRunBacksOff | 105.313 | 105.616 |
| W TestRenewalContinuesOnTheSameStream·TestRenewalWithASkewedClock·TestRenewedCertificateIsTakenUp | 81.907 | 81.124 |
| W TestRenewedCertificateIsTakenUp, 잘못된 Ack 즉시 실패 반영 뒤 단독 실행(공통 취소 판정 정리 전) | 44.983 | 43.300 |
| W 설정 동기화 2개 | 703.011 | 715.744 |
| C 명령 2개 / internal/testdb TestSetupBudget | 2.222 / 1.298 | 2.025 / 1.096 |

설정 동기화 두 test만 별도로 같은 M 명령에서 count=10으로 바꿔 각 모드 다섯 process씩 병행했다. 열 실행 모두 통과했다(기본 142.214–143.808초, 한 코어 144.083–147.933초). 이 실행은 실제 TCP package 여섯 개의 부하와 다르다.

추가로 `go test -race -overlay=<mem.json> -c -o <tmp>/subset.test ./internal/worker/` 뒤 W에서 `GOMAXPROCS=1 <tmp>/subset.test -test.run=<정규식> -test.timeout=20m`을 여섯 process 동시에 두 차례 실행했다. 정규식은 이번에 수정한 W test 일곱 개(설정 두 개, 갱신 세 개, RunBacksOff와 TrustChangeEndsTheChannel)만 골랐다. 12/12회 PASS, DATA RACE 보고 없음. 전체 package나 TCP 검증은 아니다.

### 변형 재실행

M의 임시 사본으로 `go test -race -overlay=<JSON> -count=1 -timeout=65s -run '^Test(…)$' <package>` 54건을 실행했다. 같은 변형을 다른 test에 따로 실행하면 두 건으로 센다. 54건 모두 의도한 test에서 실패했다. 빌드 실패·race 보고를 검출로 세지 않았다. 변형 생성 때 callLimitKey 철자 오류는 실행 전에 수정했다.

| 범위 | 건수 | 검출한 변형 |
|---|---:|---|
| G lease | 5 | Hello와 heartbeat의 쓰기 제한 각각 삭제(Ack 1에 0회, Ack 2에 1회), Hello 또는 heartbeat 뒤 lease 두 배(정확한 경계에 열려 있음), heartbeat timer 재설정 삭제(Ack 2 뒤 조기 만료) |
| G 나머지 | 10 | identity 잠금 제거 두 test, header 7초, live.end 무력화, Connect controller·config 최초 설정·재설정·context 각각 제거, WSS 검증 제거, binaryConn.Close goroutine 누수. 마지막은 기존 TestWSSMessageLimitFromTheGateway 213행, 정상 M count=5 통과 |
| W 갱신·키 | 10 | spent를 Worker seq 2 또는 Ack seq 2일 때 무시, 전부 무시(세 test), 거절 Ack 뒤 재접속, 첫 CSR 생략, discard 생략, Hello seq 0(네 경우), Ack seq +1 및 갱신 Ack 생략(각 수신 세 경우), Worker 시계로 NotBefore 거절 |
| W 잠금 | 8 | TrustServer 잠금 제거 두 test, Enroll 잠금 제거, enrolled 잠금 제거, change 비교 제거, busy 매핑 제거, 명령 timeout 제거, OutOfRange 대기 취소를 오류로 반환 |
| W backoff·fallback | 8 | 실제 대기 두 배 두 test, 반감·상한 제거·증가 제거 각각 두 test 묶음, 수락 후 초기화 제거, gRPC마다 quick 초기화, quick 한도 확대 |
| W 전송·신뢰·오류 | 7 | TLS 재개 검증 생략, 등록·gRPC·WSS proxy 각각 제거, 신뢰 변경 뒤 계속 실행, 버전 패턴 축소, 거절 log 필드에 외부 문구 노출 |
| W 설정 | 2 | Publish 호출 전 취소 반환 시 desktop 대기 실패, 첫 연결에서만 follower를 시작하면 재접속 뒤 새 revision 대기 실패 |
| C 및 testdb | 4 | --replace 무시, 정리한 경로 미저장, 부모 context 무시, test 기한 무시 |

- `gofmt -l $(git diff --name-only origin/main -- '*.go')` 21개 출력 없음. `go vet ./internal/gateway/... ./internal/worker/ ./cmd/worker/... ./internal/testdb/...`, `go vet -tags=integration ./internal/testdb/...`, `go build ./...` 모두 exit 0. build에서 module stat cache 임시 파일 쓰기 거부 경고가 있었다.
- N `go test -race -count=50 ./internal/gateway/ -run '^TestLease$/^clock$'` 1.430초 통과. `go test -race -count=20 -tags=integration ./internal/testdb/ -run '^TestSetupBudget$'` 1.277초 통과. DB 준비는 하지 않았다.
- `git diff --check`, `git diff --check FETCH_HEAD`, `git diff --check origin/main` 모두 출력 없음. 실제 TCP loopback, DB 통합, 수정본의 전체 package 20회, CI와 독립 재리뷰는 이 실행에 포함되지 않는다. 조정 agent가 미등록 항목 연결, commit, TCP 재검증과 두 reviewer 재확인을 맡는다.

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

### 독립 리뷰 1차 뒤의 수정을 조정 agent가 돌린 결과 (2026-12-24, `5b74c5c`)

구현자의 둘째 수정(위 "독립 리뷰 1차 뒤의 수정")을 내용을 바꾸지 않고 `5b74c5c`로 commit한 뒤, 리뷰가 실패를 재현한 것과 같은 꼴로 실제 loopback에서 돌렸다. 독립 리뷰가 아니다. 같은 장비에서 다른 test 실행이 함께 돌고 있었다(load average 17–22).

- **전체 package를 `GOMAXPROCS=1`로 여섯 개 동시에, 두 번**(`go test -race -c ./internal/worker/`로 만든 binary를 `internal/worker`에서 `GOMAXPROCS=1 worker.test -test.timeout=30m`으로 여섯 개 동시에): 12회 모두 PASS, `DATA RACE` 없음. 이 두 번이 도는 동안 아래의 20회 반복도 함께 돌고 있었다.
- **그 앞에, 조정 agent의 script 잘못으로 두 번이 겹쳐 열두 개가 동시에 돈 실행이 있다**(같은 binary, 같은 명령, 20회 반복도 함께). 12회 가운데 10회 PASS, 2회 FAIL이고 `DATA RACE`는 없다. 실패한 test는 이 task가 바꾸지 않은 것 둘이다(둘 다 `alternating` helper의 10초 기다림이 끝났다): `TestANewUpdateIsProgress`(`review4_test.go:84: timed out waiting for eight streams`), `TestAnnouncementsThatComeAndGo`(`review3_test.go:222: timed out waiting for the wait to be said`). 리뷰가 실패를 본 test 넷(`TestRunPublishesWhatWasChanged`, `TestRenewedCertificateIsTakenUp`의 두 경우, `TestRenewalWithASkewedClock`)은 이 열두 번에서도 실패하지 않았다. 그 둘은 BL-056의 줄이 아니고 이 변경이 건드리지 않았다: 리뷰가 적은 부하(여섯 개)의 두 배에서 10초 한도가 걸린 것이고, 남기는 일로 registry에 올린다(조정 agent의 기록 변경).
- `go test -race -count=20 -timeout 90m ./internal/gateway/ ./internal/worker/ ./cmd/worker/ ./internal/testdb/`: ok 712.504s / ok 2104.820s / ok 9.817s / ok 3.029s.
- `mise exec -- make check`: exit 0. `gofmt -l`: 출력 없음. `go vet`: exit 0. `git diff --check origin/main..HEAD`: exit 0.
- 한 번씩의 통과는 증명이 아니라는 것은 위에 적은 대로다. 설정 동기화 test의 실패를 "fixture의 시간 문제"로 가른 근거는 구현자의 재현(위 절)이고, 조정 agent가 더한 것은 실제 loopback의 같은 부하에서 다시 나오지 않았다는 것뿐이다.

## 독립 리뷰 2차와 기록 (2026-12-25, 기록 작성 agent가 덧붙인 절)

이 절은 구현자(Codex CLI)도 조정 agent도 reviewer도 아닌 기록 작성 agent(Claude Code의 다른 세션)가 썼다. 독립 리뷰가 아니다. 위의 글 가운데 고친 것은 첫 단락의 끝 두 문장과 날짜를 적은 덧붙임 셋뿐이다: 구현자와 조정 agent가 적은 결과와 reviewer의 판정은 고치지 않았다. reviewer의 보고서는 저장소에 없다: 조정 agent가 전했고 아래는 두 회차의 보고서 넷을 읽고 옮긴 것이다. 지적은 낸 reviewer가 닫는다: 아래의 "한 일"은 작성한 쪽의 주장이고 그 reviewer들이 이 commit을 다시 본 뒤에 정해진다.

### 리뷰 회차

구현이 Codex CLI여서 reviewer는 둘 다 새 문맥의 Claude reviewer다(A, B).

| 회차 | 본 commit | reviewer | 판정 | 낸 지적 |
|---|---|---|---|---|
| 1차 | `b1f6ae6` | Claude reviewer A | FAIL | high 0, medium 4(M1–M4), low 5(L1–L5) |
| 1차 | `b1f6ae6` | Claude reviewer B | FAIL | high 0, medium 2(M1, M2), low 4(L1–L4) |
| 2차 | `16339a8` | Claude reviewer A | PASS | 자기의 M1–M4를 닫았다. L2, L3을 닫았다. L4는 한 문장을 빼고 닫았다(그 문장이 N1). L5는 적은 대로 닫혔고 등록 하나가 남았다고 적었다. L1은 열려 있다. 새 low 2(N1, N2) |
| 2차 | `16339a8` | Claude reviewer B | PASS | 자기의 M1, M2를 닫았다. L2, L3을 닫았다. L4는 인용한 문장은 고쳐졌으나 같은 규칙이 새 문장에서 다시 어겨졌다고 적었다(R2-L2). L1은 열려 있다. 새 low 4(R2-L1–R2-L4) |

1차의 지적과 구현자의 조치는 위 "독립 리뷰 1차 뒤의 수정"의 표에 있다. CI: `16339a8`의 run 51584715763 성공(job 다섯: linux amd64 (go, web, docs), (integration), (e2e), (compose), macos arm64 (go)). `b1f6ae6`의 run 51569038668 성공. 이 절을 더한 commit의 run은 조정 agent가 올린 뒤에 돈다.

### 2차 뒤에 열려 있는 지적과 이 commit이 한 일

| reviewer와 지적 | 심각도와 reviewer가 적은 처분 | 이 commit이 한 일 |
|---|---|---|
| A의 L1 | low. BL-056을 닫기까지 필요(기록의 일) | 등록 목록 아홉을 registry에 적었다: 아래 표 |
| B의 L1 | low. merge에 앞서 기록으로 필요 | 등록 목록 1–11과 12를 registry에 적었다: 아래 표 |
| A의 N1 | low. 기록의 수정(등록 commit과 함께 해도 된다) | 첫 단락의 끝 두 문장을 지금의 상태로 고치고 앞의 글을 그 자리에 옮겨 적었다 |
| A의 N2 | low. backlog(이 task에서 고칠 것은 없다) | BL-057의 줄로 등록했다 |
| B의 R2-L1 | low. merge에 앞서 기록으로 필요(이 변경의 결함은 아니다) | BL-057의 줄로 등록했다(A의 등록 목록의 8과 같은 것이다) |
| B의 R2-L2 | low. 기록(마지막 증거 commit의 한 문장) | 첫 단락과, reviewer가 든 두 자리("TCP 부하 실행은 남았다", "미확인이다")에 날짜를 적은 덧붙임을 더했다. 구현자의 문장은 그대로 두었다 |
| B의 R2-L3 | low. backlog(사라진 gateway를 알아채는 test의 seam과 함께) | BL-057의 줄로 등록했다 |
| B의 R2-L4 (a), (b) | low. backlog(main에도 있는 빈틈) | BL-057의 줄 둘로 등록했다((b)는 A의 등록 목록의 9와 같은 것이다) |
| B의 R2-L4 (c) | low. backlog(제품의 한계) | BL-086의 줄로 등록했다 |

### 넘긴 줄과 리뷰의 low를 등록한 자리

registry는 `context/BACKLOG.yaml`이다. 줄의 이름은 BL-056에 있던 그대로 옮겼다. "목록"은 2차 보고서의 L1이 든 등록 목록의 번호다(A의 §3, B의 §2). 심각도는 reviewer가 낸 그대로다: 모두 low.

| 넘긴 것 | 위 표의 행 또는 자리 | 등록한 항목과 줄 | 목록 |
|---|---|---|---|
| `TestAVanishedGatewayIsNoticedOnEitherTransport`의 수신·시계 seam | `timing-dependent-tests / TestAVanishedGatewayIsNoticedOnEitherTransport` | BL-057(task P1-001F)의 같은 이름의 줄. 옮겼다 | A 4, B 1 |
| `TestOneCodeEnrollsOneWorkerUnderRace`, `TestInitAuthorityIsExclusive` | `timing-dependent-tests / TestOneCodeEnrollsOneWorkerUnderRace, TestInitAuthorityIsExclusive` | 새 항목 BL-271의 같은 이름의 줄. 옮겼다 | A 4, B 2·3 |
| `serve`의 종료 순서 | `p1-001ab-test-gaps / B-gap-3` | BL-109(task P1-004K)의 같은 이름의 줄. 옮겼다 | A 2, B 4 |
| cmd/controlplane의 명령 연결의 변형 검사 | `p1-001ab-test-gaps / A-mut` | BL-109의 같은 이름의 줄. 옮겼다 | A 2, B 5 |
| renewal_integration_test.go 117–118행의 주석 | `p1-001c-open-lows-tests / #47-comment` | BL-109의 같은 이름의 줄. 옮겼다 | A 5, B 6 |
| `TestServeWaitsForTheCertificateCommands`의 300 ms 창 | `p1001d-time-dependent-tests-false-pass / TestServeWaitsForTheCertificateCommands` | BL-109의 같은 이름의 줄. 옮겼다 | A 3, B 7 |
| 철자 표의 `ca rotate` | `p1001d-missing-tests / ca rotate 철자` | BL-109의 같은 이름의 줄. 옮겼다 | A 1, B 8 |
| 00012 rollback 뒤 앞 판 binary로의 폐기 | `p1001d-missing-tests / 앞 판 binary로의 폐기` | BL-271의 같은 이름의 줄. 옮겼다 | A 6, B 9 |
| gate smoke의 `newLab`이 `testdb.NewContext`로 공유 기한을 넘기는 호출 | 위 "새 제품 결함을 확인하지 못했다"의 단락(internal/gatesmoke/harness_integration_test.go) | BL-271의 줄 `P1-001E 독립 리뷰 2차 / L1의 등록 목록: Claude reviewer B의 10, Claude reviewer A의 7`. 새로 적었다 | A 7, B 10 |
| `TestANewUpdateIsProgress`, `TestAnnouncementsThatComeAndGo`(helper `alternating`) | 위 "조정 agent의 실행 결과"의 열두 개 동시 실행 | BL-057의 줄 `P1-001E 독립 리뷰 2차 / Claude reviewer B R2-L1` | A 8, B 11 |
| `TestTrustChangeEndsTheChannel`이 follower의 잔류를 가리지 못한다 | 위 1차의 표의 A-L5 | BL-057의 줄 `P1-001E 독립 리뷰 2차 / Claude reviewer B R2-L4 (b)` | A 9, B 12 |
| 버린 시도가 `t.Log`로만 남는다 | B의 R2-L3 | BL-057의 줄 `P1-001E 독립 리뷰 2차 / Claude reviewer B R2-L3` | B 12 |
| Hello 뒤의 쓰기 한도의 값을 보는 test가 없다 | B의 R2-L4 (a) | BL-057의 줄 `P1-001E 독립 리뷰 2차 / Claude reviewer B R2-L4 (a)` | B 12 |
| 짧게 끊기기를 되풀이하는 동안 게시가 미뤄진다(제품의 한계) | B의 R2-L4 (c), 위 "설정 동기화 원인 분류" | BL-086(task P1-003I)의 줄 `P1-001E 독립 리뷰 2차 / Claude reviewer B R2-L4 (c)` | B 12 |
| `streamInterrupted`를 정지 뒤에 읽는다 | A의 N2 | BL-057의 줄 `P1-001E 독립 리뷰 2차 / Claude reviewer A N2` | — |

BL-056의 줄 52개는 이렇게 가려진다: 묶음의 줄 10개는 남고, 그 아래의 줄 42개 가운데 이 task가 한 것이 29개, 하지 않고 까닭을 적은 것이 3개(`TestStagingIsBounded`, 고친 flake 넷, r3e 출력), 경계를 적은 줄이 2개("민감한 곳" 둘), 위 표대로 옮긴 것이 8개다. 옮긴 뒤 BL-056에 남은 줄은 44개다. BL-056은 READY 그대로다: task P1-001E가 DONE이 되는 변경(merge와 main의 확인을 적는 변경)에서 닫는다(registry 규칙 3). 옮긴 몫은 BL-056의 `source_acceptance`에 옮긴 구절의 기록 일곱으로 적었고, 받은 항목의 수용 기준에 그 몫의 문장을 더했다. BL-057, BL-109, BL-271, BL-086은 승인 구분이 `merge`다: 그 일을 하는 PR이 merge 때 명시 승인을 기다린다는 뜻이고 이 PR(#55)의 승인과는 다른 것이다.

## 독립 리뷰 3차와 그 뒤의 수정 (2026-12-25, 기록 작성 agent가 덧붙인 절)

이 절도 기록 작성 agent(Claude Code)가 썼다. 독립 리뷰가 아니다. 3차의 보고서 셋은 저장소에 없다: 조정 agent가 전했고 아래는 셋을 읽고 옮긴 것이다. 아래의 "한 일"은 작성한 쪽의 주장이고 그 reviewer들이 다시 본 뒤에 정해진다. 지적마다의 처분은 장부 [`review_findings.json`](review_findings.json)에 있다(ADR-036 적용 세부 5).

### 3차에 들어간 까닭과 바꾼 방법 (ADR-035 결정 7, 적용 세부 5)

이 PR의 리뷰는 3차에 들어갔고 아래의 수정은 이 PR의 세 번째 수정이다(1차 뒤의 구현 수정, 2차 뒤의 기록, 3차 뒤의 이 수정). 수정보다 먼저 원인을 적는다. 다음 두 단락은 조정 agent의 말이고 기록 작성 agent가 받아 옮겼다.

원인(조정 agent): 2차 뒤의 기록 commit을 시킨 지시문이 registry의 규칙들은 들었지만 (1) ADR-036 적용 세부 5의 장부를 이름하지 않았고, (2) 옮기는 줄마다 받는 항목의 수용 기준을 원래의 구절과 구절 단위로 견주라고 하지 않았다. 그리고 (3) Claude Code가 쓴 범위의 reviewer를 그 범위를 쓴 쪽이 아니라 PR의 구현자에 맞춰 배정했다: 구현자가 Codex CLI여서 reviewer를 Claude로만 두었고, Claude가 쓴 commit들을 Claude reviewer만 읽었다.

바꾼 방법(조정 agent): 기록 commit의 공통 지시문에 이 셋을 넣었다(장부, 옮긴 줄의 구절 대조, 범위를 쓴 쪽에 따른 reviewer의 배정). 열려 있는 다른 기록 PR(#56–#59)은 merge 전에 장부를 갖추고 Codex CLI의 리뷰를 받는다.

기록 작성 agent의 읽기(조정 agent의 말이 아니다): ADR-035 결정 7의 일곱 원인으로는 (1)과 (2)가 "불명확한 요구사항"에 가장 가깝다(작성을 시킨 글이 요구를 다 싣지 않았고, 작성자인 나도 옮긴 구절의 뒤 절반과 "부하에서도"를 견주지 않고 지나쳤다). (3)은 일곱 가운데 꼭 맞는 것이 없다: reviewer의 배정이 ADR-027 적용 세부 1을 놓친 것이고 그 결과가 "첫 리뷰의 누락"이다. 수정이 만든 새 결함이기도 하다: 옮긴 구절을 느슨하게 적은 것은 2차 뒤의 기록 commit(debce1d)이 만들었다. test의 code에 관한 지적은 3차에 없다.

### 리뷰 기록: commit 범위마다 (ADR-027 적용 세부 7)

도구의 version과 model은 조정 agent가 읽은 값이다(Claude 쪽은 subagent 기록의 model field, Codex 쪽은 실행 log의 머리). 기록 작성 agent는 그 기록을 보지 않았다.

| commit 범위 | 구현한 provider | 첫 reviewer (도구와 model) | 둘째 reviewer | 읽은 commit과 판정 |
|---|---|---|---|---|
| 구현: `2ba92fa`, `2532acb`, `9624528`, `242a177`, `38b42a2`, `6b5d95d`, `c1685db`, `715eefa`, 1차 뒤의 수정 `5b74c5c` | Codex CLI | Claude Code의 새 문맥 subagent, 자리 A (model claude-fable-5-2) | Claude Code의 새 문맥 subagent, 자리 B (model claude-fable-5-2) | 1차 `b1f6ae6`: A FAIL, B FAIL. 2차 `16339a8`: A PASS, B PASS |
| 증거에 덧붙인 `b1f6ae6`, `16339a8`(조정 agent), 기록의 `debce1d`, `11a33c9`(기록 작성 agent) | Claude Code | Codex CLI v0.179.0 (model gpt-6.3-astra, reasoning effort high) | Claude의 자리 A와 자리 B | 3차 `11a33c9`: Codex CLI FAIL, 자리 A PASS, 자리 B PASS |
| 3차 뒤의 수정: `93b4fcf`와 이 절을 더한 commit(`8cfb99a`. 기록 작성 agent) | Claude Code | Codex CLI | Claude의 자리 A와 자리 B | 아직 아무도 보지 않았다(3차 뒤에 쓴 때의 상태다). 2026-12-25, 4차 `8cfb99a`(범위 `11a33c9..8cfb99a`): Codex CLI PASS, 자리 A PASS, 자리 B PASS. 4차 뒤의 마지막 기록 commit(4차의 결과와 Codex CLI의 L4·L5)은 어느 reviewer도 읽지 않았다: 그 확인은 PR에 적고 저장소에는 적지 않는다 |

- **놓친 것**: 2026-12-25까지 이 PR의 Claude Code가 쓴 범위(`b1f6ae6`, `16339a8`, `debce1d`, `11a33c9`)는 Claude reviewer만 읽었다. ADR-027 적용 세부 1("한 PR에 두 provider의 commit이 섞여 있으면, 범위마다 그 범위를 쓰지 않은 provider가 첫 reviewer다")을 놓친 것이다. `11a33c9`에서의 Codex CLI의 리뷰가 그것을 바로잡은 것이다. 위 "리뷰 회차"의 "구현이 Codex CLI여서 reviewer는 둘 다 새 문맥의 Claude reviewer다"는 표의 첫 행의 범위에만 맞는다.
- `b1f6ae6`과 `16339a8`은 1차와 2차에 자리 A와 B가 diff의 일부로 읽었다(증거 문서의 절이다). 그것은 같은 provider의 읽기다.
- main을 합친 commit `cefbac8`은 리뷰의 대상이 아니었다: Codex CLI는 그 commit을 뺐다고 적었고, 자리 A는 그 commit의 기록 파일들이 origin/main의 것과 같다는 것만 확인했다고 적었다.
- 3차의 자리 A와 자리 B는 그 자리의 앞 회차 보고서를 받은 새 문맥의 reviewer다(두 보고서가 그렇게 적는다). 2026-12-25에 덧붙인다(4차의 Codex CLI L4): 1차와 2차의 reviewer와 같은 reviewer가 아니다(그 reviewer들은 다시 부를 수 없었다). 아래 표가 3차의 자리가 2차의 L1, N1, R2-L2를 "닫았다"고 적은 것은 지적을 낸 reviewer의 닫음이 아니라 자리를 이은 reviewer의 확인이다: 장부는 그것을 `verified_by_seat_successor`로, 낸 reviewer의 닫음을 `closed_by_reviewer`로 가른다. 2차의 닫음은 1차의 그 reviewer가, 4차의 닫음은 3차의 그 reviewer가 했다.

### 3차의 판정 (셋 다 `11a33c9`)

| reviewer | 본 범위 | 판정 | 앞 회차의 지적 | 새 지적 |
|---|---|---|---|---|
| Codex CLI | Claude Code가 쓴 commit 넷 | FAIL | (첫 회차다) | medium 2(M1, M2), low 3(L1–L3) |
| Claude reviewer, 자리 A | `cefbac8..11a33c9` | PASS | 2차의 L1, N1을 닫았다. N2는 등록된 것으로 닫았다 | low 2(N3, N4), 관찰 |
| Claude reviewer, 자리 B | `cefbac8..11a33c9` | PASS | 2차의 L1, R2-L2를 닫았다. R2-L1, R2-L3, R2-L4는 등록된 것으로 적었다(일은 registry에 열려 있다) | low 5(N1–N5), 관찰 |

통과가 아니다: Codex CLI의 medium 둘이 열려 있다. head `11a33c9`의 CI run 51635741656은 성공이다(job 다섯). 같은 것을 다르게 매긴 곳은 낸 그대로 둘 다 적는다(무거운 쪽이 정한다). 2026-12-25에 덧붙인다: 4차(셋 다 `8cfb99a`)는 Codex CLI PASS(M1, M2, L2, L3을 닫았다. L1은 PR의 설명의 몫이 일부 열려 있다고 적었다. 새 low L4, L5), 자리 A PASS(N3, N4를 닫았다. 새 low N5), 자리 B PASS(N1–N5를 닫았다. 새 low N6)다. 열린 high와 medium이 없다. N5, N6과 L1의 남은 몫은 PR의 설명이고 조정 agent가 고쳤다. L4와 L5는 마지막 기록 commit이 고쳤고 Codex CLI가 확인하지 않았다(장부). head `8cfb99a`의 CI run 51641077521은 성공이다(job 다섯).

### 3차의 지적과 이 수정이 한 일

| 지적 (낸 그대로의 심각도) | 한 일 |
|---|---|
| Codex CLI M1 (medium) = 자리 B N1 (b) (low) = 자리 A N3 (c) (low): `TestServeWaitsForTheCertificateCommands`의 "부하에서도"가 옮기며 빠졌다 | BL-109의 문장을 "lock을 지우는 변형이 부하에서도 검출된다: 그 test의 부하 아래 반복 실행(-race -count=N)의 출력이 증거로 남는다"로 고치고 BL-056의 실은 글에 그 문장의 `moved` 기록을 더했다. task P1-004K의 수용 기준을 맞췄다 |
| 자리 B N1 (a) = 자리 A N3 (a) (low): BL-271 (1)의 까닭을 적고 마치는 갈래 | 뺐다("그렇게 하지 않는 test가 있으면 그 까닭이 적혀 있다"). 원래의 구절에는 그 갈래가 없다 |
| 자리 B N1 (c) = 자리 A N3 (b) (low): 부하 반복의 구절이 옮긴 test를 따라가지 않았다 | "부하 아래 반복 실행(-race -count=N)의 출력이 증거로 남는다"를 BL-057(사라진 gateway의 test)과 BL-271(enrollment의 경합 test 둘)의 수용 기준에 문장으로 더하고 BL-056에 `moved` 기록 둘을 더했다. task P1-001F의 수용 기준을 맞췄다. BL-056에 남는 줄에는 그 구절이 그대로 걸린다(`replaced`) |
| Codex CLI M2 (medium) = 자리 B N5 (low): 장부가 없다. 자리 B N5 (low)만: 두 검사의 출력을 두지 않았다(ADR-036 적용 세부 9. 2026-12-25에 이 칸을 고쳤다: 출력의 몫까지 M2의 것으로 적혀 있었다. 4차의 Codex CLI L5) | [`review_findings.json`](review_findings.json)을 만들었다. 이 수정의 tree에서 낸 [`registry_rules_check.txt`](registry_rules_check.txt)(걸린 것 0)와 [`conservation_check.txt`](conservation_check.txt)(걸린 것 0)를 두었다. "그 출력은 저장소에 두지 않았다"는 문장을 고쳤다 |
| Codex CLI L1 (low): 첫 reviewer의 model이 기록에 없다 | 위 "리뷰 기록: commit 범위마다"와 task의 `delivery.review` |
| Codex CLI L2 (low) = 자리 B N4 (low): 시작할 때의 다시 읽기가 note에 없다 | 그 읽기를 2026-12-25에 하고 task P1-001E의 note에 적었다. 시작할 때가 아니라 뒤에 한 것이라고 적었다 |
| Codex CLI L3 (low) = 자리 B N2 (low): BL-057의 권한 읽기와 감사 보고의 승인 표가 앞의 범위를 적는다 | BL-057의 `authorization_reading`을 지금의 글로 다시 읽어 적었다(답은 그대로 "없다"). 감사 보고의 승인 표의 그 행을 지금의 `approval_reason`으로 맞췄다. BL-109와 BL-086의 읽기는 다시 읽었고 그대로 맞아 고치지 않았다. 구분과 승인의 근거는 그대로다 |
| 자리 A N4 (low) = 자리 B N3 (low): 감사 보고 49행의 두 수 | registry가 주는 대로 50과 17로 고치고 PR #53부터 main에서 틀려 있었다고 적었다 |

옮긴 줄 여덟의 수용 기준을 BL-056이 지니던 글과 구절마다 견준 것(M1과 같은 종류를 찾으려고 읽었다. 조정 agent의 결정: 옮긴 구절은 BL-056이 지니던 대로 싣고 더 느슨하게 적지 않는다):

| 옮긴 줄 | BL-056이 지니던 글 | 받은 항목의 글 | 결과 |
|---|---|---|---|
| `TestAVanishedGatewayIsNoticedOnEitherTransport` | "남은 시간 단언이 사건을 기다리는 꼴(또는 주입한 시계)로 바뀌고, 부하 아래 반복 실행(-race -count=N)의 출력이 증거로 남는다" | BL-057: seam이 있고 그 test가 두 갈래를 실제 시간의 경합 없이 본다. 그 test의 부하 반복의 출력 | 뒤 절반이 빠져 있었다: 더했다 |
| `TestOneCodeEnrollsOneWorkerUnderRace`, `TestInitAuthorityIsExclusive` | 같은 글 | BL-271 (1): 경합의 지점을 test가 정해 놓고 본다. 그 두 test의 부하 반복의 출력 | 뒤 절반이 빠져 있었고 없던 갈래가 더해져 있었다: 더하고 뺐다 |
| `B-gap-3` | "종료 순서 … 에 test가 있고" | BL-109: `serve`의 종료 순서에 test가 있다 | 같다 |
| `A-mut` | 따로 된 구절이 없다. 수용 기준의 첫 문장(test가 생겼거나 … 하지 않는 까닭) | BL-109: test가 생겼거나 고쳐졌거나 하지 않는 까닭 | 같다 |
| `#47-comment` | "아래 항목마다 test가 있거나, 두지 않는 까닭이 기록에 있다" | BL-109: 같은 문장 | 같다 |
| `TestServeWaitsForTheCertificateCommands` | "기다리는 쪽이 lock을 기다리기 시작했다는 사건(hook)으로 동기화하고 고정 창을 없앤다. lock을 지우는 변형이 부하에서도 검출된다." | BL-109: 사건으로 동기화하고 300ms의 고정 창을 없애며, 변형이 부하에서도 검출된다(부하 반복의 출력) | "부하에서도"가 빠져 있었다: 되살렸다 |
| `ca rotate 철자` | "`ca rotate`가 철자 표에 들어가고" | BL-109: 철자 표에 들어간다 | 같다 |
| `앞 판 binary로의 폐기` | "나머지 member는 돌릴 수 있는 환경 … 이 생긴 때 그 결과를 증거에 적는다". main의 BL-056의 note는 지금의 장비에서 볼 수 있는 이 줄을 수용 기준의 첫 문장(… 하지 않는 까닭)이 건다고 적었다 | BL-271 (2): 돌린 결과가 증거에 있다. 돌리지 않으면 그 까닭 | BL-056의 note의 읽기와 같다. 구절의 글만 보면 까닭의 갈래가 없다: 고치지 않고 조정 agent에게 보고했다 |

옮긴 구절의 기록(`moved`)은 일곱에서 열이 되었고 열 모두의 `home_words`가 받은 항목의 수용 기준에 글자 그대로 있다(보존 검사가 보고, 따로 읽어서도 확인했다).

위 "넘긴 줄과 리뷰의 low를 등록한 자리"의 끝 단락에 덧붙인다: "이 task가 한 것이 29개" 가운데 둘(`r3-goroutine`, `pkg-stress-1·2·6`)은 test를 더하거나 바꾼 것이 아니라 있는 test를 변형이나 다시 돌리기로 확인한 것이다(이 문서의 표의 그 행이 그렇게 적는다. 3차의 두 Claude reviewer의 관찰). "옮긴 구절의 기록 일곱"은 이 수정 뒤에 열이다.

### 이 수정에서 돌린 것

기록 작성 agent가 2026-12-25에 이 수정의 tree에서 돌렸다: `python3 scripts/validate_bundle.py`, `mise exec -- make docs-check`, `python3 context/evidence/OPS-009/registry_rules_check.py`(출력: [`registry_rules_check.txt`](registry_rules_check.txt)), `python3 context/evidence/OPS-009/conservation_check.py`(출력: [`conservation_check.txt`](conservation_check.txt)), `git diff --check`, registry와 task 목록과 장부의 JSON 읽기와 겹친 key 검사. 결과는 task의 `delivery.tested`에 적었다. 두 검사는 읽기만 하고 gate가 아니다(ADR-036 한계 11): 옮긴 구절의 글이 뜻까지 같은지는 보지 못한다(3차의 M1이 그 예다).

## merge 뒤의 기록 (2026-12-25, 기록 작성 agent가 덧붙인 절)

이 절도 기록 작성 agent(Claude Code)가 썼다. 독립 리뷰가 아니다. PR #55는 자기의 merge를 적을 수 없어 그 뒤의 기록 변경(branch `agent/OPS-015-1`)의 commit이 적는다. 위의 글은 고치지 않았다.

- **merge**: PR #55는 2026-12-24T18:49:07Z(KST로는 2026-12-25 03:49)에 main에 들어왔다(squash merge `b02e29b`). main의 tree가 리뷰와 CI를 지난 `62ce49b`의 tree와 같다. PR의 마지막 commit의 CI run 51644860631 성공(job 다섯), merge 뒤 main의 CI run 51647080645 성공(linux amd64의 job 넷. `macos arm64 (go)`는 그 run에서 skipped다: 돌지 않은 것이다). 명령과 출력: [`delivery_check.txt`](delivery_check.txt).
- **마지막 commit `62ce49b`의 확인**(PR #55의 댓글, 2026-12-24T18:39:06Z. 범위 `8cfb99a..62ce49b`. 회차로 세지 않은 좁힌 확인이다): Codex CLI PASS(4차의 L4, L5를 닫았다. 3차의 L1은 "Open in part"로 두었다: PR의 설명의 몫이고 그 reviewer는 GitHub을 보지 않는다), Claude reviewer 자리 B PASS(4차의 N6을 닫았다. 자기의 열린 것 없음). 자리 A는 그 commit을 다시 보지 않았다: 4차의 N5는 그 reviewer가 닫지 않았다(같은 자리를 자리 B의 N6이 닫았다). 낸 reviewer가 닫지 않은 것은 low 둘이고 둘 다 PR의 설명에 관한 것이다. 열린 high와 medium은 없다. 지적마다의 처분: 장부 [`review_findings.json`](review_findings.json)의 `last_confirmation`.
- **BL-056은 닫지 않았다(PARTIALLY_IMPLEMENTED).** 위 "넘긴 줄과 리뷰의 low를 등록한 자리"의 끝 단락의 "task P1-001E가 DONE이 되는 변경에서 닫는다"는 merge 전의 글이다. 닫기 전에 옮긴 구절 셋의 `replaced`를 읽었다(4차의 자리 A의 관찰: 옮기지 않은 글을 기계로만 읽으면 남는 줄에 걸리는 그 구절들이 없다).

| 남는 줄에 걸리는 구절 | 이 문서에 있는 것 | 읽기 |
|---|---|---|
| "남은 시간 단언이 사건을 기다리는 꼴(또는 주입한 시계)로 바뀌고" (남는 줄은 수용 기준의 첫 문장이 건다) | "BL-056의 52행"의 표: 줄마다 바꾼 것이나 하지 않는 까닭 | 채워졌다 |
| "부하 아래 반복 실행(-race -count=N)의 출력이 증거로 남는다" (남는 줄의 몫은 BL-056이 채운다) | "조정 agent의 실행 결과": `5b74c5c`에서 네 package의 `-race -count=20`, 다른 무거운 test 실행이 함께 도는 장비 | 채워졌다 |
| "lock을 지우는 변형이 부하에서도 검출된다" (남는 줄 넷: `TestRotationRemovesOnlyWhatItRead`, `TestAServerReadsTheCertificatesOfOneMoment`, `TestTrustChangeEndsTheChannel`, `TestWaitingForTheLockEnds`) | 표의 그 네 행: gateway의 두 test는 잠금을 뺀 변형을 일반 Go 실행(N)에서 검출했고 5회 반복했다. `TestWaitingForTheLockEnds`는 잠금 오류의 매핑을 뺀 변형을, `TestTrustChangeEndsTheChannel`은 신뢰가 바뀐 뒤에도 계속 도는 변형을 임시 메모리 전송의 실행(M)에서 검출했다. "변형 재실행"의 54건은 `-count=1`이다. 그 실행들은 부하를 적지 않는다. 변형하지 않은 test의 부하 반복은 위 행의 출력에 있다 | 변형을 부하 아래에서 돌린 실행이 없다: 채워졌다고 적지 않았다 |

  gateway의 두 test가 synctest의 가상 시간으로 기다림을 보고 Worker의 두 test가 사건을 기다리게 바뀌어 부하가 검출을 바꾸지 않으리라는 것은 미루어 읽을 수 있으나 실행의 기록이 아니다. 그 구절에는 까닭을 적고 마치는 갈래가 없다. 그래서 registry 규칙 10과 ADR-036 한계 5대로 PARTIALLY_IMPLEMENTED로 적었다(그 항목의 `note`와 `verification_evidence`). 남은 몫을 맡은 task는 없다. 그 네 줄의 변형을 부하 아래에서 돌린 출력을 이 문서에 더해 닫을지, 그 몫을 task가 있는 항목이나 새 항목으로 옮길지는 기록 작성 agent가 정하지 않았다: 조정 agent에게 보고했다. 이 읽기는 작성한 쪽의 것이고 독립 리뷰가 본다.
- **보관한 출력**: [`registry_rules_check.txt`](registry_rules_check.txt)와 [`conservation_check.txt`](conservation_check.txt)를 이 변경의 tree에서 다시 냈다(둘 다 걸린 것 0. registry는 274개다). 위 "이 수정에서 돌린 것"이 적은 출력은 3차 뒤의 수정의 tree의 것이었고(271개) main `b02e29b`의 그 두 파일이 그것이다.

**2026-12-25, merge 기록의 독립 리뷰 뒤**(기록 작성 agent가 덧붙였다. 위의 글은 고치지 않았다). 이 절을 실은 commit(`5248481`)을 PR #54(task OPS-015)의 독립 리뷰 8차가 `b1daf78`에서 읽었다. Codex CLI는 medium R8-M1을 냈다("BL-056's remaining acceptance work has no successor task or separate item": ADR-036 적용 세부 2는 task가 끝났는데 항목의 일부가 남으면 남은 것을 새 task에 잇거나 새 항목으로 나누라고 적고, 한계 5는 상태를 설명할 뿐 그 일을 대신하지 않는다). 새 문맥의 Claude reviewer는 같은 것을 low N13으로 냈다("the remaining share of BL-056 has no owning task"). 그 commit에 대한 다른 지적은 없었다. 답(조정 agent의 결정): 남은 몫을 새 항목으로 나누지 않고, 지금 변형을 돌리지도 않고, 뒤를 잇는 task P1-001H(TODO, `depends_on` P1-001E)에 이었다. BL-056의 `related_task`가 P1-001H를 가리키고 task P1-001E의 `backlog_ids`에서 BL-056이 빠졌다. 위의 "남은 몫을 맡은 task는 없다"는 이 단락이 고쳤다. P1-001H의 수용 기준은 위 표의 셋째 행의 줄 넷마다 그 줄에 맞는 변형을 까닭과 함께 정하고(Worker의 두 줄은 이 문서가 든 변형이 글자 그대로 lock을 지우는 것이 아니다) 그 변형이 부하 아래에서 검출된 출력을 `context/evidence/P1-001H/`에 두는 것이다. 이 문서의 변형은 임시 overlay로 돌렸고 그 파일은 저장소에 없다: 그 task가 표의 글에서 다시 만든다. 두 지적은 고친 것이고 낸 reviewer가 닫는다: 장부 [`review_findings.json`](review_findings.json)의 `merge_record_review`. 보관한 출력 둘([`registry_rules_check.txt`](registry_rules_check.txt), [`conservation_check.txt`](conservation_check.txt))은 이 변경의 tree에서 다시 냈다(둘 다 걸린 것 0. task는 64개다).
