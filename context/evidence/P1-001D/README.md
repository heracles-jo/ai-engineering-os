# P1-001D 검증 · 2026-12-22

Claude Code, branch `agent/P1-001D-2`, worktree `.claude/worktrees/P1-001D-2`, base `agent/P1-004B-2`(처음 `de88c86`, `a50a524`를 `a8f1091`에서 merge, PR #30에 의존한다). 결정은 [ADR-031](../../../docs/adr/ADR-031.md)(제안). **아래 명령과 변형은 모두 구현한 세션이 돌린 것이다. 독립 리뷰가 아니다.** 독립 리뷰의 판정은 "1차 독립 리뷰"에 reviewer가 낸 그대로 옮겼다.

## 1차 독립 리뷰 (c51de80)

| reviewer | 도구·model | 본 범위 | 판정 | 보고 |
|---|---|---|---|---|
| Codex Part A | Codex CLI(사용자가 로그인한 그대로) | `de88c86..c51de80` 앞 절반(990b6e9 포함) | **FAIL**: high 2, medium 8, low 4 | coordinator의 scratchpad `P1-001D_codex_1a.md` |
| Codex Part B | Codex CLI | 같은 범위 뒤 절반 | **FAIL**: high 2, medium 7, low 4 | `P1-001D_codex_1b.md` |
| 새 문맥 Claude Code | Claude Code subagent(작성자의 문맥·결론 없음) | `de88c86..c51de80` 전체 | **FAIL**: medium 2, low 6 | `P1-001D_claude_1.md`, 재현 test `rv_skew_test.go`·`rv_overwrite_test.go`·`rv_r5_integration_test.go` |

ADR-027로 본 자리: `990b6e9`(Codex가 쓴 WIP를 바꾸지 않고 옮긴 것)의 첫 reviewer는 Claude Code다. Codex A·B는 그 범위에서 첫 reviewer가 아니다(같은 provider). 새 문맥 Claude는 그 범위를 보았으나 990b6e9가 원래 ref(`refs/backup/recovery-20261221/wip-P1-001D-1`, 45ba553)와 같은지 확인하지 못했다고 적었다. 나머지 범위는 Claude Code가 썼고 첫 reviewer는 Codex, 둘째는 새 문맥 Claude다. 2차 계획은 ADR-031 "리뷰 계획".

## 결함마다의 처리

"고침"은 test와 변형으로 보였다(아래 표의 id). "근거와 함께 열어 둠"은 고치지 않은 까닭을 적었다. 틀린 지적은 없다고 판단했다.

| 지적 | 내용 | 처리 | 근거·test·변형 |
|---|---|---|---|
| A-H1 | 저장된 pin update가 gateway의 준비된 인증서와 무관하게 신뢰를 세울 수 있다 | 고침 | pin을 DB에서 뺐다(migration의 pin 열·kind CHECK·`control_pin` 삭제). gateway가 읽어 들인 인증서의 pin만 stream마다 `GatewayPins`로 알린다. `TestUpdatesReplayOverTheStream`(재시작마다 그때 읽은 pin, 거두면 빈 next), `TestServeGatewayPins`, `TestNoPinsFromAnOperatorCertificate`, `TestDatabaseGuardsControlUpdates`(열 목록). 변형 G5, C1 |
| A-H2, B-H1 | 옛 인증서의 은퇴가 새 client의 resume에 달렸다 / 은퇴 없이 stream이 열린다 | 고침 | `Registry.Activate`를 Connect에서 Hello Ack 전에, 모든 Worker에. 실패하면 Ack 없음. Worker는 Ack 뒤에 옛 key를 지운다. `TestNoUpdatesWithoutResume`, `TestActivationFailureEndsTheStream`, `TestUpdatesReplayOverTheStream`(resume 없는 client, 동시에 연 옛 stream), `TestOldAndRenewedOpenTogether`, `TestReplacedKeyGoesOnlyAfterTheAnswer`. 변형 G1, G2, W2, R8, R13 |
| B-H2 | pin 비교가 channel의 "마지막으로 본 pin"과 한다 | 고침 | stream의 `peer.FromContext`(그 stream transport의 handshake 인증서). `TestPinsFollowTheConnectionOfTheStream`, `TestPins`. 변형 W1 |
| A-M1, B-M1 | 건너뛴 seq의 ack를 받는다 | 고침 | gateway가 보낸 seq의 목록으로 검사. `TestUpdatesFollowTheHello`(2와 5를 보내고 3을 ack하면 `InvalidArgument`, 5의 ack는 2도 지운다). 변형 G3 |
| A-M2, B-M2 | pending key를 잃으면 끝없는 replay와 재접속 | 고침 | Worker: key store에 없는 pending key의 갱신은 ack하고 key를 버린다. registry: update가 기다릴 때만 `pending`, 그 밖의 같은 key는 `refused`. `TestRenewedCertificateThatDoesNotFitIsNotUsed/its_key_gone`, `TestRenewalGivenAndNotUsed`. 변형 W5, R7 |
| A-M3, B-M3, Claude M1 | 쓰지 못한 갱신이 영영 막힌다 / 시계가 늦으면 갱신이 끝나지 않는다 | 고침 | Worker는 유효 기간을 자기 시계로 보지 않는다. 쓰지 않을 갱신의 key는 버리고 다음 요청을 새 key로. 1차 판의 "다음 갱신이 대신한다"는 같은 key에서는 틀렸다(ADR에서 고침). `TestRenewalWithASkewedClock`(registry처럼 5분 앞당겨 서명, Worker 시계 −10분), `TestRenewedCertificateThatDoesNotFitIsNotUsed`(다음 요청은 다른 key). 변형 W6(생존, 아래), W7. 바뀌기 전 코드의 재현: [before-change-2.txt](before-change-2.txt)의 `TestRVSkewedClockNeverRenews` FAIL |
| A-M4, Claude L5 | ADR-013의 신뢰 모델 변경을 낮춰 적었다 / 바뀌는 문장을 이름으로 적지 않았다 | 고침(문서) | ADR-031 결정 5에서 "신뢰 근거는 그대로"를 지우고 "승인받는 것" 3에 바뀌는 문장과 승인되면 더할 문장. THREAT_MODEL T-25, CONTRACTS |
| A-M5, Claude M2 | 탈취된 key의 "최대 7일"이 바뀐다 | 근거와 함께 열어 둠(사용자 결정) | 무기한 갱신은 수용 기준이다. ADR-031 한계 4(탐지에 대해 남는 것과 남지 않는 것), "승인받는 것" 4·5(사슬 총수명 상한은 대안). THREAT_MODEL T-07·T-26·위험 22 |
| A-M6 | runbook이 감사 기록에 없는 계보를 약속한다 | 고침 | 감사 target `worker:<id> certificate:<새> renews:<옛>` / `retires:<옛>`. `TestRenewal`이 두 target을 그대로 비교. 변형 R9 |
| A-M7, B-M6 | 다시 등록하면 pending·retired key가 남는다 | 고침 | `replacedKeys`. `TestReplaceRemovesTheKeysOfARenewal`. 변형 W11 |
| A-M8 | 리뷰 계획이 두 provider를 다루지 않는다 | 고침(문서) | ADR-031 "리뷰 계획", 위 "1차 독립 리뷰" |
| B-M4 | pin 저장 실패가 Worker를 고립시킨다 | 고침 | settle과 pin 기록이 실패하면 stream을 끝낸다(다음 stream에서 다시). `TestSettleThatCannotBeRecordedEndsTheStream`. 변형 W3 |
| B-M5, Claude L1 | 돌고 있는 Worker가 `trust-server`·`enroll --replace`를 덮는다 | 고침 | `session.change`가 쓰기 전에 다시 읽어 비교, 다르면 `errStateChanged`로 끝내고 다시 읽는다. `TestRunningWorkerKeepsWhatAnotherCommandWrote`. 변형 W4. 재현: before-change-2.txt의 `TestRVRunningWorkerUndoesTrustServer` FAIL |
| B-M7 | 받지 않는 Worker가 갱신 경로를 lease 넘게 붙잡는다 | 고침 | Connect write에 lease 둘의 deadline. `TestAWorkerThatTakesNothingLosesItsStream`(4000개×8 KiB를 받지 않는 client, session이 닫힌다). 변형 G4 |
| A-L1 | runbook의 운영자 인증서 flag | 고침 | `--gateway-tls-cert`/`--gateway-tls-key` |
| A-L2 | 통합 test의 연결 인증서 검사가 활성화 전에도 통과한다 | 고침 | `worker_sessions.cert_fingerprint`를 직접 읽는다(`renewalPlane.sessionCert`) |
| A-L3 | 변형 script가 한 worktree의 절대 경로에 묶이고 제자리를 고친다 | 고침 | [mutations2.py](mutations2.py): `git rev-parse`로 뿌리를 찾고 임시 사본에서 고친다. build되지 않는 변형은 BUILD로 따로 센다. 1차의 [mutations.py](mutations.py)는 역사 기록으로 남기고 다시 돌리지 않는다(절대 경로, 제자리 수정) |
| A-L4 | Keychain 한계의 번호 | 고침 | ADR-013 한계 15번 |
| B-L1 | prepare와 rotate가 겹치면 nil, nil | 고침 | `PrepareIdentity`는 쓴 내용을 parse해 돌려준다. `TestPrepareReturnsWhatItWrote`. 경쟁 자체를 일으키는 test는 없다(아래 "열린 것") |
| B-L2 | log를 기다리지 않는다 | 고침 | `waitFor(... "certificate renewed")` |
| B-L3 | backlog 경계 7/8/9 | 지적의 대상이 없어짐 | 기다리는 갱신은 하나뿐이라 backlog를 없앴다. page(8)의 경계는 `TestUpdatesReplayAfterTheAck`(11개 중 8개, 다음 2개). 변형 R11 |
| B-L4 | handler goroutine의 `t.Fatal` | 고침 | handler는 오류를 `updateScript.fail`로 모으고 test 끝에 `t.Errorf` |
| Claude L2 | `serve`가 `gateway-next.pem`을 읽는 연결을 test가 보지 않는다(U8 생존) | 고침 | `serveOptions.gatewayPins`, `TestServeGatewayPins`. 변형 C1 |
| Claude L3 | 탈취 대응이 `gateway-next.pem`을 먼저 지우라 하지 않는다 | 고침 | runbook |
| Claude L4 | settle이 옛 key를 못 지워도 이름을 잊는다 / `renewed`가 `RetiredKeyID`를 덮는다 | 고침 | settle은 삭제가 실패하면 이름을 남기고, `renewed`는 남은 retired key를 먼저 지우고 실패하면 ack하지 않는다. key store가 실패하는 test는 없다(file store를 실패시킬 길이 없다: 코드로만 판단) |
| Claude L6 | `renewed_from`이 같은 Worker로 묶이지 않는다 | 고침 | 복합 외래 key. `TestDatabaseGuardsControlUpdates`(다른 Worker의 인증서를 부모로: 23503). 변형 D1 |
| Codex R5, B의 "덮이지 않은 조건" | 개별 폐기 인증서, 만료, 다른 인증서·닫힌 stream, `!mayEnroll`, 부모보다 먼저 끝남, 더 오래된 seq, 유효 시작 검사, URI 비교, pending key id 검사, rotation의 유효 기간 | 고침 / 조건을 뺌 | `TestRenewalRefusals`(R1–R6), `TestKeepIsOnce`(W8), `TestSameIdentity`(W9), `TestPreparedRotation`(C2). 유효 시작 검사는 조건 자체를 뺐다(Claude M1). pending key id 검사는 뺐다: key store가 그 이름으로 준 key의 공개키가 인증서와 같은지를 이미 보고, 이름과 key가 어긋나는 것은 state directory를 고친 경우뿐이다 |

## 명령과 결과 (2차)

출력 파일의 줄 끝 공백은 `git diff --check`에 맞추어 지웠다. 호스트 부하가 높았다(다른 agent의 test가 같은 때 돌았다). 시간은 그 조건의 값이다.

| 명령 | 코드의 commit | exit | 출력 | 결과 |
|---|---|---|---|---|
| `git fetch origin` 뒤 `mise exec -- make check` | `3e5d3be` | 0 | [make-check-2.txt](make-check-2.txt) | Go vet·단위 test(21 package ok)·lint·contract-check·web(9 file, 77 test) 통과 |
| `mise exec -- make contract-breaking` | `3e5d3be` | 0 | [make-contract-breaking-2.txt](make-contract-breaking-2.txt) | `buf breaking --against origin/main` 통과(proto는 main에 대해 더하기만), REST "No changes detected" |
| `GOFLAGS='-count=1 -timeout=20m' AEOS_TEST_OWNER=p1-001d-2 mise exec -- make test-integration` | `87e0f61`(코드는 `9324aab`와 같다) | 0 | 남기지 않음(아래 줄이 마지막 코드의 것) | 21 package ok, FAIL 없음, 10분 22초 |
| 같은 명령 | `3e5d3be` | 0 | [make-test-integration-2.txt](make-test-integration-2.txt) | PostgreSQL 18.7, 21 package ok, FAIL 없음(`internal/controlplane` 77.1초, `internal/enrollment` 29.6초, `internal/worker` 23.0초), 670초. container는 script가 지웠다(`aeos.owner=p1-001d-2` label 0개) |
| 리뷰 재현 test 둘을 `a8f1091` 사본에서 `go test -run TestRV ./internal/worker/` | `a8f1091` | 1 | [before-change-2.txt](before-change-2.txt) | 둘 다 FAIL(바뀌기 전의 결함이 재현된다) |
| `python3 context/evidence/P1-001D/mutations2.py unit` / `integ` | `9324aab`의 tree(사본) | 0 | mutations2-*.txt | 아래 |
| `mise exec -- make docs-check` | `c33e80e` | 0 | [make-docs-check-2.txt](make-docs-check-2.txt) | validate_bundle PASS(30 policies, 30 trace rows, 30 acceptance cases; 20 NOT_RUN, 9 PARTIAL, 1 PASSED), test_pr_audit 60 tests OK (`pr-audit:` lines are the test cases' deliberate failure inputs) |
| `git diff --check agent/P1-004B-2...HEAD` | `c33e80e` → this record's commit | 2 → 0 | — | At first the variant files tripped on a blank line at EOF (three files). Only the blank lines at the ends of the files were removed (content unchanged). The rerun was exit 0 on this record's commit |

## 변형 검사 (2차)

[mutations2.py](mutations2.py)가 저장소의 임시 사본에 변형 하나씩 넣고 그 test를 돌린다(저장소의 파일은 고치지 않는다). 결과: [mutations2-unit.txt](mutations2-unit.txt), [mutations2-integ.txt](mutations2-integ.txt)와 [mutations2-integ-R12.txt](mutations2-integ-R12.txt)(R12의 첫 실행은 pattern이 맞지 않아 돌지 않았다: 고쳐 따로 돌렸다). 통합 변형은 `scripts/test-integration.sh`와 같은 image의 일회용 container(`aeos.owner=p1-001d-2`, 끝나고 지움)에서 돌렸다.

**단위 19건 중 18건 검출, 1건 생존. 통합 15건 모두 검출.** build되지 않은 변형은 없다(첫 실행의 W9·C1·C2는 build되지 않아 BUILD로 찍혔고, 컴파일되는 꼴로 고쳐 다시 돌려 셋 다 검출되었다. W7·W11도 첫 실행에서 생존·PATTERN이었다: W7은 test가 registry처럼 서명하도록 고친 뒤, W11은 pattern을 고친 뒤 검출. 파일의 결과는 고친 뒤 처음부터 다시 돌린 것이다).

| id | 변형 | 결과 (test) |
|---|---|---|
| G1 | gateway가 활성화를 건너뜀 | 검출 (`TestNoUpdatesWithoutResume`, `TestUpdatesFollowTheHello`) |
| G2 | 활성화 오류를 무시 | 검출 (`TestActivationFailureEndsTheStream`) |
| G3 | 보낸 것 이하의 아무 seq나 ack로 받음 | 검출 (`TestUpdatesFollowTheHello`) |
| G4 | write에 deadline 없음 | 검출 (`TestAWorkerThatTakesNothingLosesItsStream`) |
| G5 | pin이 없는 gateway도 pin을 알림 | 검출 (`TestNoPinsFromAnOperatorCertificate`) |
| G6 | resume 없는 Worker에게도 update·pin | 검출 (`TestNoUpdatesWithoutResume`) |
| W1 | Worker가 믿는 next를 `current`로 말한 pin도 받음 | 검출 (`TestPinsFollowTheConnectionOfTheStream`) |
| W2 | gateway가 답하기 전에 옛 key를 지움 | 검출 (`TestReplacedKeyGoesOnlyAfterTheAnswer`) |
| W3 | settle이 기록 실패를 무시 | 검출 (`TestSettleThatCannotBeRecordedEndsTheStream`) |
| W4 | 다른 명령이 쓴 `worker.json`을 덮음 | 검출 (`TestRunningWorkerKeepsWhatAnotherCommandWrote`) |
| W5 | key가 없는 갱신을 ack하지 않음 | 검출 (`.../its_key_gone`) |
| W6 | 쓰지 않을 갱신의 pending key 이름을 남김 | **생존**: 같은 함수가 그 key를 지우므로 다음 요청은 "key가 없다"를 보고 새 key를 만든다. 둘이 갈리는 것은 key 삭제가 실패할 때뿐이고, file key store를 실패시킬 test 길이 없다. 이름을 지우는 것은 삭제가 실패해도 같은 key로 끝없이 묻지 않게 하는 방어다 |
| W7 | Worker가 자기 시계로 "아직 유효하지 않음"을 거절 | 검출 (`TestRenewalWithASkewedClock`) |
| W8 | 더 오래된 seq를 다시 지킴(`<=`를 `==`로) | 검출 (`TestKeepIsOnce`) |
| W9 | URI 이름을 비교하지 않음 | 검출 (`TestSameIdentity`) |
| W10 | 더 일찍 끝나는 갱신을 씀 | 검출 (`.../shorter`) |
| W11 | `--replace`가 pending key를 남김 | 검출 (`TestReplaceRemovesTheKeysOfARenewal`) |
| C1 | `serve`가 준비된 pin을 알리지 않음 | 검출 (`TestServeGatewayPins`) |
| C2 | `rotate`가 만료된 준비 인증서를 받음 | 검출 (`TestPreparedRotation`) |
| R1 | 개별 폐기된 인증서를 거절하지 않음(Go 조건) | 검출 (`TestRenewalRefusals`: RLS가 막아 `ErrSessionReplaced`가 나와 기대한 `ErrCertificateRejected`가 아니다. 1차의 R5 생존을 test가 구분한다) |
| R2 | 만료된 인증서를 거절하지 않음 | 검출 (`TestRenewalRefusals`) |
| R3 | stream의 인증서를 비교하지 않음 | 검출 (`TestRenewalRefusals`) |
| R4 | 닫힌 stream을 거절하지 않음 | 검출 (`TestRenewalRefusals`) |
| R5 | 등록 권한이 없는 소유자에게 갱신 | 검출 (`TestRenewalRefusals`, 주입한 정책) |
| R6 | 부모보다 먼저 끝나는 갱신을 발급 | 검출 (`TestRenewalRefusals`, `WithLifetime(1h)`) |
| R7 | 받고 쓰지 않은 갱신이 영영 pending | 검출 (`TestRenewalGivenAndNotUsed`) |
| R8 | 활성화가 부모를 폐기하지 않음 | 검출 (`TestRenewal`) |
| R9 | 감사 target에 계보가 없음 | 검출 (`TestRenewal`) |
| R10 | 앞선 cursor를 받음 | 검출 (`TestRenewal`) |
| R11 | page 상한 없음 | 검출 (`TestUpdatesReplayAfterTheAck`) |
| R12 | 앞선 갱신을 대신하지 않음 | 검출 (`TestRenewalRefusals`, 따로 돌림) |
| R13 | 대체된 epoch의 stream이 활성화 | 검출 (`TestUpdatesReplayAfterTheAck`) |
| D1 | `renewed_from`이 다른 Worker의 인증서를 가리킴(단일 열 외래 key) | 검출 (`TestDatabaseGuardsControlUpdates`) |
| D2 | RLS가 아무 인증서나 통과 | 검출 (`TestDatabaseGuardsControlUpdates`) |

리뷰의 재현 test 둘(`TestRVSkewedClockNeverRenews`, `TestRVRunningWorkerUndoesTrustServer`)을 바뀌기 전의 코드(a8f1091를 `git archive`로 푼 사본)에 넣어 돌렸다: 둘 다 FAIL(exit 1, [before-change-2.txt](before-change-2.txt)). 새 test 대부분은 바뀐 API(`Activate`, `GatewayPins` envelope)를 써서 옛 코드에서 build되지 않으므로, "고치기 전에 실패한다"는 근거는 위 변형(고친 조건을 하나씩 되돌림)이다.

## 1차의 기록

1차(`c51de80`까지)의 명령 출력과 변형은 이 디렉터리에 그대로 있다: [make-check.txt](make-check.txt), [make-contract-breaking.txt](make-contract-breaking.txt), [make-test-integration-1-fail.txt](make-test-integration-1-fail.txt), [make-test-integration.txt](make-test-integration.txt), [make-docs-check.txt](make-docs-check.txt), [before-change.txt](before-change.txt), [mutations-unit.txt](mutations-unit.txt), [mutations-integration.txt](mutations-integration.txt)(29건 중 28 검출, R5 생존). 2차의 출력은 이름에 `-2`를 붙였다. 1차의 [mutations.py](mutations.py)는 다시 돌리지 않는다.

## 열린 것

- 2차 독립 리뷰(ADR-031 "리뷰 계획"), push, PR, CI, 명시 승인(ADR-031 "승인받는 것" 1–9).
- 사용자가 고를 것: 갱신의 끝(무기한 / 사슬 총수명 상한), ADR-013·ADR-011 문장의 변경.
- test가 없는 것: prepare와 rotate의 실제 경쟁, key store가 실패하는 경우(settle·renewed), Worker의 send가 흐름 제어에 묶이는 경우(ADR-031 한계 11).
- 실제 Keychain·Secret Service에서의 갱신, Linux binary, 두 PC·NAT(AT-004는 `PARTIAL` 그대로), 실제 시계로 7일.
