# P1-001D 검증 · 2026-12-22

Claude Code, branch `agent/P1-001D-2`, worktree `.claude/worktrees/P1-001D-2`. 개발 이력의 base는 `agent/P1-004B-2`다(처음 `de88c86`, `a50a524`를 `a8f1091`에서 merge). PR #30은 main에 `5e8a496`으로 merge되었고(2026-12-22 10:55 KST) 그 tree는 `a50a524`와 같다: 의존은 채워졌다. 이 branch에 main을 합치는 것은 이 구현 세션이 하지 않았다. 결정은 [ADR-031](../../../docs/adr/ADR-031.md)(제안). **아래 명령과 변형은 모두 구현한 세션이 돌린 것이다. 독립 리뷰가 아니다.** 독립 리뷰의 판정은 "1차–6차 독립 리뷰"에 reviewer가 낸 그대로 옮겼다.

## 7차 독립 리뷰 (f536bf2)

coordinator가 전한 판정(이 세션은 reviewer를 돌리지 않았다): Codex 7A **FAIL**(medium 2: N7, M4-A. low 5), Codex 7B **PASS**(low 5: L21–L25), 새 문맥 Claude는 이 기록 때 아직 도는 중이었다. CI는 `f536bf2`에서 다섯 job 모두 성공했다(coordinator). 보고서: coordinator의 scratchpad `P1-001D_codex_7a.md`, `P1-001D_codex_7b.md`. **아래의 처리와 명령은 구현한 세션의 것이고 독립 리뷰가 아니다.**

## 결함마다의 처리 (7차 리뷰)

| 지적 | 내용 | 처리 | 근거·test |
|---|---|---|---|
| A-N7 (medium) | rollback 분류의 맞물린 증거가 모자란다: 발급의 commit과 gateway의 `certificate renewed` log는 따로여서 "뒤의 log 없음"이 "뒤의 발급 없음"이 아니다. 받았지만 쓰지 않은 갱신 | 고침(문서, test). orchestrator의 결정대로 **분류를 없앴다** | [WORKER_RENEWAL.md](../../../docs/runbooks/WORKER_RENEWAL.md) "migration 00012 되돌리기": 값이 있는 채로 되돌렸으면 어느 Worker도 분류하지 않고, 00012가 적용되어 있던 동안 갱신이 발급되었을 수 있는 Worker(확실히 가려낼 증거가 없으면 그 기간에 접속한 모든 Worker, 그것도 모르면 전부)를 폐기하고 다시 등록한다. 옛 key가 지워졌다고 가정하지 않는다. 왜 분류할 수 없는지만 짧게 남기고 (가)·(나)·(다), 맞물린 증거, 예, "되돌리기 전에 남길 것"은 지웠다(test가 받치지 않던 "C가 설치되었다" 같은 문장 포함). 폐기가 모든 인증서를 거절하는지: code(`VerifyPeer`는 `workers.status`가 `revoked`이면 인증서의 행과 계보와 상관없이 `revoked`로 거절한다. `Revoke`는 `workers`와 `worker_certificates`만 쓰고 00012의 표·column을 쓰지 않는다)와 test. 받치는 test가 없어 `TestRenewalAcrossARollback`·`TestRollbackAfterTheWorkerMoved`의 끝에 `revokedAcrossARollback`을 더했다: 00012를 다시 되돌리고 그 schema에서 Worker를 폐기한 뒤, 원래 인증서, 계보를 잃은 갱신, 그 뒤의 갱신이 모두 `revoked`로 거절되는지를 되돌린 schema와 다시 올린 schema에서 본다. 두 test 통과([test-integration-8.txt](test-integration-8.txt)). 제품 code는 바꾸지 않았고 제품 결함은 보지 못했다. ADR-031 한계 15·"승인받는 것" 1, THREAT_MODEL(T-07, 남은 위험 22), [RECOVERY.md](../../../docs/runbooks/RECOVERY.md)(00012 항목을 새로)를 같은 말로 맞췄다 |
| A-M4 (medium) | ADR-031 "승인받는 것" 10에 `mutations7.py`가 없다 | 고침(문서) | 실행할 수 있는 script 여섯(`mutations2.py`–`mutations7.py`)과 옛 것 하나. `mutations7.py`가 하는 일: `git ls-files -co --exclude-standard`의 파일을 임시 directory에 복사, 사본의 source 변형, `go vet`, 단위(`go test -run`)나 통합(사본의 `scripts/test-integration.sh`, `AEOS_TEST_OWNER` label의 일회용 container) 실행, 판정 기준(6차와 같다), 결과를 저장소의 증거 directory에 쓰기. ACTIVE_TASKS의 approval 항목과 PR 본문은 coordinator가 고친다 |
| A-N28 (low) | `liveController`가 main에 있던 설정 RPC의 기한 제어에도 걸린다는 것이 ADR에 없다 | 고침(문서) | ADR-031 결정 7과 "승인받는 것" 3(ADR-013 결정 4·한계 3의 항목): controller가 handler가 도는 동안만 쓰이고, 설정 RPC의 `callLimit`·`restartCallLimit`도 같은 controller를 쓴다. 바뀐 것은 controller의 수명이고 timeout 값은 그대로다 |
| A-N18 (low) | `worker.proto`의 `ControlUpdate` 주석 첫머리가 무조건 전달("delivered at least once", "not sent at all")을 말한다 | 고침(주석) | 첫머리를 "Control Plane이 갖고 있는 동안 보낸다, seq는 건너뛸 수 있다, ack되지 않은 채 끝날 수 있다"로. `make gen`으로 `worker.pb.go`를 다시 만들었다(주석 줄만 바뀌었다). `make contract-breaking` exit 0 |
| A-N29 (low) | stress-7의 설정 동기화 실패를 "바꾸지 않은 길"로만 적었다 | 고침(이 README) | 다섯 가운데 셋은 `gateway.holdWrites` race(`fb4dde5`가 고침)와 함께였고, 둘(`config_test.go:402` 시간 초과, `:489` fetch 3회)은 원인을 밝히지 못한 관찰로 따로 적었다(아래 "스스로 찾은 것 (7차)"의 줄과 "열린 것") |
| A-L3, A-N23 (low) | ACTIVE_TASKS·HANDOFF·PR 본문 | coordinator가 고친다 | 이 세션은 건드리지 않았다 |
| B-L21–L25 (low) | test fixture의 경쟁(L21), 7차가 낮춘 단언의 민감도(L22·L23), ack 관찰의 시간 의존(L24), deadline test의 범위(L25) | 고치지 않음(후속) | 7B가 PASS였고 code를 바꾸면 code 리뷰가 다시 필요하다(orchestrator의 결정). "열린 것"에 하나씩 적었다. L22·L23은 7차가 민감도를 낮춘 것임을 그대로 적었다 |

## 명령과 결과 (8차)

이 세션이 macOS(arm64)에서 돌렸다. 독립 리뷰가 아니다.

| 명령 | 대상 | exit | 기록 |
|---|---|---|---|
| `AEOS_TEST_OWNER=p1-001d-8 scripts/test-integration.sh -run 'TestRenewalAcrossARollback$\|TestRollbackAfterTheWorkerMoved$' -v` | `68cb092`의 test | 0 (두 test PASS). 끝난 뒤 그 label의 container 0개 | [test-integration-8.txt](test-integration-8.txt) |
| `make contract-breaking` | `859a18a` | 0 | [contract-breaking-8.txt](contract-breaking-8.txt) |
| `make check` | `859a18a`(이 README의 고침은 commit 전) | 0. Go test 일부는 `(cached)`다. 7차에 실패하던 `TestStagingIsBounded`도 통과했다(merge된 main의 것) | [make-check-8.txt](make-check-8.txt) |
| `make docs-check` | `859a18a`(README 고침 commit 전), 그리고 README commit 뒤 다시 | 0 | [docs-check-8.txt](docs-check-8.txt) |
| `git diff --check` | 각 commit 전 | 0 | — |

돌리지 않은 것: 통합 test 전체(`make test-integration`), `-race`, 변형 검사(8차는 제품 code를 바꾸지 않았다), 7B가 보인 재현(L21–L25).

## 6차 독립 리뷰 (28d2295)

Codex CLI Part A FAIL(medium 1: N7의 나머지, low 7), Part B FAIL(medium 1: M17, low 4), 둘째 자리의 새 문맥 Claude reviewer(claude-opus-5-5, 990b6e9의 남은 것) PASS(결함 없음), 같은 새 문맥의 Claude reviewer(claude-opus-5-5)의 6차 PASS(low 4), CI run 51009650137 실패(M17). 모두 28d2295.

| reviewer | 도구·model | 본 범위 | 판정 | 보고 |
|---|---|---|---|---|
| Codex 6A | Codex CLI(사용자가 로그인한 그대로), `gpt-6.3-astra` | HEAD `28d2295`, task 전체와 6차의 바뀜 | **FAIL**: medium 1(N7의 나머지), low 7(N25·N26·N27 새로, N18·N24·L3·N23 일부 남음) | coordinator의 scratchpad `P1-001D_codex_6a.md` |
| Codex 6B | Codex CLI, 보고서의 머리에 "OpenAI Codex, GPT-6" | HEAD `28d2295`, 5차 B의 처리와 6차의 바뀜 | **FAIL**: medium 1(M17 새로: CI의 `TestRenewedCertificateIsTakenUp` panic), low 4(L17·L18 일부 남음, L19·L20 새로) | `P1-001D_codex_6b.md` |
| 새 문맥 Claude Code, `990b6e9`의 둘째 자리 | Claude Code subagent `claude-opus-5-5` | `990b6e9`(Codex WIP를 옮긴 것)의 남은 것 | **PASS**: 결함 없음 | `P1-001D_claude_6_seat2.md` |
| 새 문맥 Claude Code | Claude Code subagent `claude-opus-5-5`(작성자의 문맥·결론 없음) | `28d2295` | **PASS**: high·medium 없음, low 4(L1 고정 창의 양성 확인, L2 읽히는 기록의 `staleKeyIds`에 test 없음, L3 = Codex M17, L4 `TestABlockedSendEndsTheStream`이 부하에서 거짓으로 실패). reviewer가 따로 적은 것: 최신 commit의 CI는 실패였다 | `P1-001D_claude_6.md` |
| CI | GitHub Actions run 51009650137, job "linux amd64 (go, web, docs)" | `28d2295`(merge `a83af85`) | **실패**: `make check`에서 `TestRenewedCertificateIsTakenUp` panic(`renewal_test.go:317`, nil 역참조) | — |

Codex가 FAIL이고 CI가 실패했으므로 7차에서 고쳤다. id 앞의 A·B는 Codex 6A·6B, Claude는 새 문맥 Claude Code(28d2295)의 것이다. **아래의 명령·재현·변형은 모두 구현한 세션이 돌린 것이고 독립 리뷰가 아니다.**

## 결함마다의 처리 (6차 리뷰)

"변형"은 [mutations7.py](mutations7.py)(임시 사본, 판정은 mutations6.py와 같다). 결과 [mutations7-unit.txt](mutations7-unit.txt), [mutations7-integ.txt](mutations7-integ.txt).

| 지적 | 내용 | 처리 | 근거·test·재현·변형 |
|---|---|---|---|
| B-M17 (medium) = Claude L3 | `TestRenewedCertificateIsTakenUp`이 갱신 없이도 참인 조건(Hello 둘, 빈 `RetiredKeyID`)을 기다리고 nil을 읽어 CI에서 panic | 고침(test). **원인은 test다** | 원인을 먼저 가렸다([m17-cause-7.txt](m17-cause-7.txt)): `28d2295`의 test에 "갱신이 없으면 Worker log와 함께 실패"하는 진단 한 줄을 넣은 사본. 혼자 `GOMAXPROCS=1 -race -count=150`은 모두 통과, 같은 binary 여덟 개를 동시에(load 약 23) 돌리면 여섯이 실패했고 실패마다 Worker log가 `connected` → 약 230ms 뒤 `"no answer to the last heartbeats"`(침묵 timer: test 간격 100ms의 둘, 200ms) → 둘째 `connected`이고 갱신이 없다. 둘째 stream(attempt 2는 갱신하지 않는다)이 두 기다림을 채워 nil을 읽었다. 제품 쪽 가설(6차의 `ownAcks`, Worker가 자기 pending key 쓰기를 "다른 명령의 변경"으로 보는 것)은 log에 없다: 끊긴 까닭은 침묵이고, update가 없어 `ownAcks`는 비어 있으며, `changedOutside`는 Worker 자신의 쓰기를 `s.state`로 따라간다. 고친 것: gateway는 **어느 stream이든 처음 온 요청에** 갱신을 내고 ack될 때까지 다음 stream에서 다시 보낸다. test는 갱신의 양성 증거(nil 아닌 renewed, 바뀐 key와 seq 1, 갱신 인증서로 연 stream, 옛 key의 지움)를 하나씩 기다리고, 시간이 넘으면 Worker log와 함께 실패한다(`waitForLogged`). 기존 단언(갱신 전 stream은 옛 인증서·seq 0, 갱신 인증서로 연 stream은 seq 1, ack, 상태, fingerprint, 옛 key·인증서의 지움)은 그대로. "첫 요청 전에 끊김"을 실제로 돌리는 경우를 더했다(첫 stream은 Hello에 답한 뒤 끝난다). 갱신을 지킨 Worker가 gateway가 그 ack를 읽기를 기다리는 시간이 한 간격이어서 부하에서 ack가 읽히지 않은 일이 있어(8×60 가운데 2) 이 test의 간격을 400ms로 했다. 같은 꼴(한 번만, 어느 stream에서든)의 test를 함께 고쳤다: `TestReplacedKeyGoesOnlyAfterTheAnswer`(stream의 차례가 아니라 그 stream이 연 인증서로 단계를 정한다), `TestRenewedCertificateThatDoesNotFitIsNotUsed`(stream 수 대신 모든 stream이 옛 인증서로 열렸고 "certificate renewed"가 log에 없음), `TestASpentKeyIsDropped`·`TestUndeletableKeysAreKept`의 spent(처음 요청의 key마다 spent라고 답한다). 부하 반복([stress-7.txt](stress-7.txt)): 고치기 전 binary 여덟은 모두 exit 1(TakenUp 52, ReplacedKey 61, SpentKey 8 실패), 고친 binary 여덟은 같은 부하에서 모두 exit 0. 변형 R1(지킨 갱신이 쓰는 key가 되지 않음)·R2(옛 key를 답 전에 지움) 검출. `internal/controlplane`의 통합 test에는 nil을 읽는 같은 꼴이 없었고, 고정 창의 양성 확인은 아래 Claude L1로 고쳤다 |
| A-N7 (medium) | rollback 분류가 모자란 증거로 (나)·(가)를 정한다 | 고침(문서) | [WORKER_RENEWAL.md](../../../docs/runbooks/WORKER_RENEWAL.md): (가)·(나)는 맞물린 증거가 모두 있을 때만(되돌리기 전에 남긴 REST `certFingerprint`와 `status`가 서로 다름, 그 뒤 서버 log에 그 `workerId`의 `certificate renewed` 없음, 되돌린 뒤 다시 붙기 전의 `status`가 A면 (가), B면 (나)). 지금 깔린 인증서, 되돌린 뒤의 갱신, log가 없음은 각각으로는 근거가 아니라고 적었다. (다)는 가르지 않는다. 그 밖은 모두 판정 불가: 폐기하고 다시 등록. 옛 key는 지웠다고 보지 않는다(`staleKeyIds`, Hello의 답 전의 `retiredKeyId`). "되돌리기 전에 남길 것"을 더했다. 예: `TestRenewalAcrossARollback`, `TestRollbackAfterTheWorkerMoved`, 기록 없음. ADR-031 한계 15와 승인받는 것 1을 맞췄다. 새 권한·RLS 변경 없음 |
| A-N25 (low) | 탈취 절차가 gateway 관리를 혼자 한다고 가정한다 | 고침(문서) | WORKER_RENEWAL.md 0단계(다른 `prepare`·`rotate`를 멈춘다)와 2단계("This is the prepared certificate."면 멈추고 처음부터), RECOVERY.md의 같은 절 |
| A-N26 (low) | ADR-011:149–150, ADR-013:98의 대응이 없다. 대체 status가 항목 3 안에서 어긋난다 | 고침(문서) | ADR-031 승인받는 것 3에 ADR-013 결정 4(98행)의 항목, 4에 ADR-011의 DB column 목록(149–150행)과 `renewed_from`. 결정 2의 항목과 더할 문장에 `Unauthenticated`의 우선을 적었다 |
| A-N27 (low) | 답으로 치는 조건에 6차의 제외가 없다 | 고침(문서) | `api/CONTRACTS.md`와 ADR-031 결정 7: Hello·heartbeat의 답만, update `Ack`의 seq에 온 답은 살아 있음도 진전도 아니다 |
| A-N18 (low) | proto 주석과 ADR-031:30의 무조건 재전송, CONTRACTS의 부모 폐기에 rollback 예외가 없다 | 고침(문서) | `worker.proto`의 `ControlUpdate` 주석(생성 code `worker.pb.go`도 `make gen`으로), ADR-031 결정 2, CONTRACTS의 활성화·갱신 문장(갱신 관계가 남아 있을 때) |
| A-N24 (low) | ADR-031:231과 T-26이 `staleKeyIds`를 무조건으로 적는다 | 고침(문서) | 둘 다 결정 10의 조건(같은 store이고 다시 써 내면, 아니면 사람이 지울 id) |
| A-L3 (low) | 옛 script의 머리말이 판정을 부풀린다 | 고침(문서) | `mutations3.py`·`mutations4.py`·`mutations5.py`의 머리말에 "그때의 설명"과 실제 판정을 덧붙였다(동작은 그대로). `ACTIVE_TASKS.yaml:939`는 coordinator가 고친다 |
| A-N23 (low) | 지금 상태의 낡은 문장 | 이 README만 | 아래 "열린 것"의 첫 줄을 고쳤다. HANDOFF·ACTIVE_TASKS·PR 본문은 coordinator가 고친다 |
| B-L17 (low) | `config status`의 철자 test가 d와 e를 가르지 못한다 | 고침(test) | e에 `config/<UUID>/state.json`(읽히지 않는 기록), test가 먼저 `ReadStatus(e)`가 실패하고 `ReadStatus(d)`가 비었는지 보고, 명령의 출력이 "nothing applied yet"인지 본다. 변형 D1(e를 읽음)이 지금은 검출, `28d2295`의 test에서는 살아남았다(사본에서 돌림, exit 0). 입구의 인자를 잡는 것은 하지 않았다: `ReadStatus`가 안에서 `filepath.Join`으로 정리하므로 이 명령에서는 입구의 정리가 결과를 바꾸지 않는다 |
| B-L18 (low) | 유효 기간을 lock 전에 읽은 시각(단조 시계로 옮긴 것)으로 본다 | 고침 | `RotateIdentity`·`PrepareIdentity`·`LoadIdentities`가 시계(`func() time.Time`)를 받아 lock을 얻은 뒤 읽는다. `serve`는 `time.Now`. test `TestAnOperationThatWaitedChecksTheTimeItGotTheLock`(rotate와 시작하는 server): 기다리기 시작한 것을 hook으로 안 뒤 시계를 만료 뒤로 옮긴다(정해진 sleep 없음). 변형 T2(lock 전에 읽음) 검출 |
| B-L19 (low) | replay 통합 test가 pins의 중복을 보지 않는다 | 고침(test) | 조용한 구간 뒤에 `wantPins`를 다시(첫 stream, 셋째 rotation, 거둔 rotation). 변형 P1(pins를 두 번 알림)이 새 줄(`renewal_integration_test.go:641`, 첫 stream의 조용한 구간 뒤)에서 검출 |
| B-L20 (low) | 교체 test의 이른 끝 단언이 자기 동기화에 가려진다 | 고침(test) | 다른 enrollment가 `worker.json`을 읽기 시작하면(기다리기 전에) 닫는 channel을 따로 두고, 이쪽이 쥐고 있는 동안 그것이 오면 실패. 변형 E1(enroll이 lock을 쥐지 않음)이 그 줄(`worker_test.go:685`)에서 검출 |
| Claude L1 (low) | 통합 test 642·659행의 "update가 와야 한다"가 고정 700ms 창 | 고침(test) | `awaitUpdates`: 기다리는 수가 올 때까지 15초 기한, 그 뒤 조용한 구간은 "더 오지 않는다"에만 |
| Claude L2 (low) | 읽히는 기록의 `staleKeyIds`를 `--replace`가 지우는 것에 test가 없다 | 고침(test) | `TestUndeletableKeysAreKept`에 stale key 둘이 있는 읽히는 기록. 변형 Q4 검출 |
| Claude L4 (low) | `TestABlockedSendEndsTheStream`이 부하에서 거짓으로 실패 | 고침(test) | 막힌 send로 끝난 stream이 나올 때까지(다섯까지) stream을 막는다. 아니면 끊긴 send의 시간들과 Worker log와 함께 실패. 고치기 전 package 전체를 여섯 개 동시에(load 약 44) 돌렸을 때 여섯 모두 이것으로 실패했다([stress-7.txt](stress-7.txt)의 pkg-stress). 변형 B1(침묵이 stream을 끊지 않음) 검출 |

### 스스로 찾은 것 (7차)

| 찾은 것 | 처리 |
|---|---|
| B-L18의 바뀜(시계를 받는 함수)이 test 호출부를 고치므로, 그 호출부가 든 앞의 두 commit(`88c674a` M17, `e313af1` B-L19)은 그 자체로는 Worker·통합 test가 build되지 않는다 | 고치지 않았다(amend·rebase 금지). `07c628d`부터 build된다. commit message에 적었다 |
| **제품 결함(스스로 찾음)**: `f3f458e`의 검증에서 `go test -race ./internal/worker/...`가 gateway의 DATA RACE와 panic(nil 역참조, `net/http/internal/http2.(*responseWriter).SetWriteDeadline`, `holdWrites` ← `Connect`의 heartbeat 처리)을 냈다. grpc의 `ServeHTTP`는 요청이 끝나면(client가 stream을 reset) 돌아오지만 method의 goroutine은 그것을 알 때까지 돈다. 그 사이 `holdWrites`가 끝난 handler의 ResponseWriter에 deadline을 두면 server process 전체가 panic으로 멈춘다(인증된 Worker의 stream 끝과 heartbeat가 겹치는 때). 설정 RPC의 `restartCallLimit`(P1-006부터 있는 것)도 같은 꼴이다 | 고침(`fb4dde5`): 두 controller를 lock 뒤에 두고 handler가 돌아오면 아무것도 하지 않는다(`liveController`). test `TestNoDeadlineAfterTheHandlerReturned`(실제 `grpc.Server`와 `handler`로, method가 handler가 돌아온 뒤 `holdWrites`·`restartCallLimit`을 부른다), `TestDeadlinesWhileTheHandlerRuns`. 변형 L1(handler가 끝을 알리지 않음)·L2(끝을 보지 않음) 검출([mutations7-unit-L1-L2.txt](mutations7-unit-L1-L2.txt)). 출력 [race-7-f3f458e.txt](race-7-f3f458e.txt) |
| `make check`가 `internal/configrepo`의 `TestStagingIsBounded`(`hardening_test.go:809`)에서 실패한다. `28d2295`와 `origin/main`(`6da7b0a`)의 사본에서도 같다 | **이 task가 바꾸지 않은 test의 날짜 폭탄이다**: test는 고정 시계 `2026-12-20 09:00 UTC`에서 48시간 뒤(2026-12-22 09:00 UTC)의 sweep을 기대하는데, store의 `lastSweep`은 `New`가 실제 시각으로 잡는다(`store.go:171`). 실제 시각이 2026-12-22 09:00 UTC를 넘은 뒤로는 `now - lastSweep`이 음수여서 sweep이 돌지 않는다. 고치지 않았다(다른 task의 code, 이 task의 수용 기준 밖): coordinator에게 보고한다. main의 CI도 지금부터 이것으로 실패한다 |
| package 전체를 부하에서 돌릴 때 `internal/worker`의 설정 동기화 test가 다섯 번 실패했다(stress-7의 pkg-stress) | 8차에 다시 읽었다(7차 리뷰 A-N29): 셋(pkg-stress-1·2·6의 `TestRunPublishesWhatWasChanged`, "race detected during execution of test")은 같은 실행의 `gateway.holdWrites` DATA RACE와 함께였다. 그 race는 `fb4dde5`가 고친 것이다(위 줄). 나머지 둘(pkg-stress-3의 `TestRunFollowsAgainAfterReconnecting` "fetched 3 times for two revisions"(`config_test.go:489`), pkg-stress-4의 `TestRunPublishesWhatWasChanged` "timed out waiting for the desktop to get the change"(`config_test.go:402`))에는 race 보고가 없고 **원인을 밝히지 못한 관찰**이다. 고치지 않고 "열린 것"에 적었다 |

## 명령과 결과 (7차)

돌린 tree는 `19a4a1d`(scratch의 깨끗한 detached worktree, `git fetch origin` 뒤). 다른 worktree의 test가 같이 돌던 host였다(load 16–20). 그 앞의 `f3f458e` 실행은 gateway의 race를 잡았다(위 "스스로 찾은 것", [race-7-f3f458e.txt](race-7-f3f458e.txt), [make-check-7-f3f458e.txt](make-check-7-f3f458e.txt), [make-test-integration-7-f3f458e.txt](make-test-integration-7-f3f458e.txt)).

| 명령 | exit | 출력 | 결과 |
|---|---|---|---|
| `mise exec -- make check` | **2** | [make-check-7.txt](make-check-7.txt) | `ok` 21줄. **실패는 `internal/configrepo`의 `TestStagingIsBounded` 하나**: 이 task가 바꾸지 않은 test의 날짜 폭탄(위). `28d2295`와 `origin/main` `6da7b0a`의 사본에서도 실패한다 |
| `mise exec -- go test -count=1 -race ./internal/worker/... ./internal/gateway/ ./cmd/controlplane/ ./cmd/worker/ ./internal/enrollment/` | 0 | [race-7.txt](race-7.txt) | 여섯 package ok, DATA RACE 없음 |
| `mise exec -- make contract-breaking` | 0 | [contract-breaking-7.txt](contract-breaking-7.txt) | `buf breaking` 통과(proto는 주석만 바뀌었다) |
| `GOOS=windows mise exec -- go vet ./internal/worker ./internal/dirlock ./internal/gateway ./cmd/...`, 같은 것을 `GOOS=linux` | 0, 0 | — (출력 없음) | build 확인만 |
| `GOFLAGS='-count=1 -timeout=20m' AEOS_TEST_OWNER=p1-001d-7 mise exec -- make test-integration` | **2** | [test-integration-7.txt](test-integration-7.txt) | PostgreSQL 18.7, `ok` 22줄. **실패는 같은 `TestStagingIsBounded` 하나**. 끝난 뒤 `aeos.owner=p1-001d-7` container 0개 |
| `mise exec -- make docs-check` | 0 | [docs-check-7.txt](docs-check-7.txt) | 66 tests OK |
| `git diff --check a50a524...HEAD` | 0 | — | 공백 오류 없음 |
| `python3 context/evidence/P1-001D/mutations7.py unit`, `... unit L1,L2`, `AEOS_TEST_OWNER=p1-001d-7 ... integ` | 0, 0, 0 | [mutations7-unit.txt](mutations7-unit.txt), [mutations7-unit-L1-L2.txt](mutations7-unit-L1-L2.txt), [mutations7-integ.txt](mutations7-integ.txt) | R1·R2·B1·Q4·E1·T2·D1·L1·L2·P1 검출, 대조 W0 OTHER. 변형 D1은 `28d2295`의 test에서 살아남았다(사본, exit 0) |
| 부하 반복(M17 원인과 고친 뒤) | — | [m17-cause-7.txt](m17-cause-7.txt), [stress-7.txt](stress-7.txt) | 위 "결함마다의 처리 (6차 리뷰)"의 M17 |

**완료로 적지 않는다**: `make check`와 `make test-integration`이 날짜 폭탄 하나로 0이 아니다. 이 task의 test는 모두 통과했지만, 검증 실패 상태이므로 그 test가 고쳐지기 전에는 CI도 실패한다.

## 5차 독립 리뷰 (58642c3)

| reviewer | 도구·model | 본 범위 | 판정 | 보고 |
|---|---|---|---|---|
| Codex 5A | Codex CLI(사용자가 로그인한 그대로), `gpt-6.3-astra` | HEAD `58642c3`, base `origin/main` `37df047`. task 전체 diff, rework 여덟 commit, merge 둘, PR #38 | **FAIL**: high 1(N20 새로), medium 3(M4·N7 일부 남음, N21 새로), low 6(L3·N18·N19 일부 남음, N22–N24 새로) | coordinator의 scratchpad `P1-001D_codex_5a.md` |
| Codex 5B | Codex CLI, 보고서의 머리에 "OpenAI Codex, GPT-6" | HEAD `58642c3`, base `37df047`. 4차 B의 처리, 5차의 바뀜, merge 둘 | **FAIL**: high 0, medium 1(M6 일부 남음), low 5(L10 일부 남음, L15–L18 새로) | `P1-001D_codex_5b.md` |
| 새 문맥 Claude Code | Claude Code subagent `claude-opus-5-5`(작성자의 문맥·결론 없음) | `58642c3`: `f63c00f..ecaf73c`, merge 둘, `git diff origin/main...58642c3`. 변형 Y·Z를 스스로 넣었다(Z10 생존: 같은 뜻이라고 보았다) | **PASS**: low 1(L1: 통합 test 둘이 시간에 기대어 부하에서 거짓으로 실패). 4차 L1은 닫혔다고 확인 | `P1-001D_claude_5.md` |

통과는 둘 다여야 하므로(Codex FAIL) 6차에서 고쳤다. id 앞의 A·B는 Codex 5A·5B, Claude는 새 문맥 Claude Code의 것이다. **아래의 명령·재현·변형은 모두 구현한 세션이 돌린 것이고 독립 리뷰가 아니다.**

## 결함마다의 처리 (5차 리뷰)

"재현"은 고치기 전의 코드(`58642c3`)에 새 test를 먼저 넣어 돌린 것이다([before-change-6.txt](before-change-6.txt)). "변형"은 [mutations6.py](mutations6.py)(임시 사본, 판정은 mutations5.py와 같다)와 손으로 한 통합 변형 하나([mutations6-integration-I1.txt](mutations6-integration-I1.txt)).

| 지적 | 내용 | 처리 | 근거·test·재현·변형 |
|---|---|---|---|
| A-N20 (high) | 일반 복구 runbook의 gateway 탈취 절차가 보통의 rotate를 말해, 준비된 `gateway-next.pem`(의심되는 key일 수 있다)을 제자리에 놓는다 | 고침(문서) | `RECOVERY.md`의 gateway 절: 탈취는 "위의 교체를 쓰지 않는다"와 함께 [WORKER_RENEWAL.md](../../../docs/runbooks/WORKER_RENEWAL.md)의 절차 하나를 가리키고 그 안전장치(next를 먼저 지움, 새로 만듦, fingerprint를 기계에서 직접 읽음, Worker와 다른 명령을 멈춤)를 다시 적었다. CA directory가 새었으면 Worker CA 절차를 함께. 그 절은 "하나뿐인 절차"라고 적었다. 같은 절의 낡은 문장: 겹침(정기 교체는 prepare→rotate, 준비 없으면 겹침 없음), 잃은 파일(`gateway-next.pem`도 옮김), backup(`gateway-next.pem`), `certificate refused` 세 곳, 만료(갱신이 있음), 폐기 시점(update 교환, write deadline 120초), `--replace`의 정리. P1-004C(#35)의 복구 훈련 절은 건드리지 않았다 |
| A-M4 (medium) A | 1차의 `mutations.py`(절대 경로, 제자리 고침)가 승인 목록에 없다 | 고침 | 실행할 수 없는 꼴로 바꿨다: `git mv`로 [mutations1.py.txt](mutations1.py.txt)(내용 그대로). 승인받는 것 10에 그것과 그 동작, 고른 까닭을 적었다. 6차의 `mutations6.py`를 더했다 |
| A-M4 B | ADR-024 결정 3·4의 `certificate refused` 줄의 바뀜(세 곳)이 없다 | 고침(문서) | ADR-031 "승인받는 것" 13: 세 곳(`verify`, session을 여는 사이, 새 `exchangeError`)과 각 줄의 field. 한계 4와 WORKER_RENEWAL.md의 진단을 좁혔다(fingerprint가 늘 있지 않다, 감사 행을 읽는 명령이 없다) |
| A-M4 C | 동시 `--replace`의 더할 문장이 test와 어긋난다 | 고침(문서) | 승인받는 것 3(ADR-013 한계 23)과 12(ADR-024 한계 17): 보통 `enroll` 둘이면 뒤가 실패, `--replace` 둘이면 둘 다 성공하고 서버에 등록이 둘(test `TestAnEnrollmentRemovesOnlyTheKeyItWasAskedToReplace`), lock은 쓰기의 겹침만 막는다, 쓰지 않는 Worker는 폐기 |
| A-M4 (그 밖, 3절) | ADR-013:36의 Worker log `nextServerPin`, ADR-013:13·15·18·77·82의 시간 문장, ADR-024:64–65의 미뤘던 결정 | 고침(문서) | 승인받는 것 3의 두 항목과 12의 새 항목 |
| A-N7 (medium) | rollback 분류가 없는 증거(지난 session 행)와 FORCE RLS 표를 "소유자 role로 읽기"에 기댄다 | 고침(문서) | WORKER_RENEWAL.md의 분류를 다시 썼다: `worker_sessions`는 마지막 한 행이고 fingerprint를 덮어쓴다(migration 00005의 PK, `session.go`의 ON CONFLICT). 읽을 수 있는 지원된 길(PC의 `aeos-worker status`, REST `GET /v1/workers`, Info log)과 읽을 수 없는 것(인증서 행·감사 행을 읽는 API·명령은 없다. `audit export`는 hash만)을 나눴다. 양의 증거(PC에 깔린 인증서)를 먼저, 가르지 못하면 "판정 불가": 그 Worker를 폐기하고 다시 등록. 새 권한·role·migration 없음. ADR-031 한계 15와 승인받는 것 1을 맞췄다 |
| A-N21 (medium) | PR 본문의 오류 | coordinator가 고쳤다 | 이 세션은 PR과 기록 파일을 고치지 않았다 |
| A-L3 (low) | 옛 판정을 "단언 줄"로 부풀려 적었다 | 고침(문서) | 이 README의 2·3·4·5차 설명과 ADR-031 승인받는 것 10을 관찰할 수 있는 조건으로 고쳐 적었다(3·4차: `--- FAIL`과 `_test.go:`, 5·6차: 그 꼴의 줄이지 단언의 증명이 아니다). 대조 W0이 OTHER |
| A-N18 (low) | 공개 계약의 대체 status가 무조건 `Aborted`, replay가 무조건 | 고침(문서) | `api/CONTRACTS.md`: 인증서의 판정이 먼저(활성화가 옛 인증서를 폐기했으면 `Unauthenticated`), replay는 update가 남아 있을 때(활성화·대신한 갱신은 지운다) |
| A-N19 (low) | 2·3차 package 수, 4차 지적 수 | 고침(문서), 기록 파일은 보고 | 아래 "명령과 결과 (3차)"·"(2차)": `ok` 21줄, 서로 다른 package 20. 4차 지적: reviewer가 낸 것 22(4A 9, 4B 12, Claude 1), 이 README의 처리 표는 17행(같은 종류를 한 행에 묶었다). ACTIVE_TASKS·PROJECT_STATUS의 "18"은 coordinator에게 보고했다 |
| A-N22 (low) | THREAT_MODEL이 구현보다 많이 보장한다 | 고침(문서) | T-06: ack 밖의 두 지움(활성화, 대신한 갱신). T-07·열린 위험 20: 15초는 Worker가 제때 보낼 때의 값, write deadline 120초. T-25와 WORKER_RENEWAL.md 3단계: 보통 15초, 막혀 있으면 더 길다(그래서 멈춘다) |
| A-N23 (low) | HANDOFF와 이 README가 끝난 일을 남은 일로 적는다 | 이 README는 고침, HANDOFF는 보고 | 아래 "열린 것"을 지금의 상태로 고쳤다(push됨, PR #38 있음) |
| A-N24 (low) | 갱신 결과가 모두 log에 남는다는 문장, 정리의 `staleKeyIds`가 늘 남는다는 문장 | 고침(문서) | ADR-031 한계 10: Info는 `issued`뿐, 나머지는 Debug. 결정 10·승인받는 것 12: 둘째 쓰기가 실패하면 `Kept` 거짓, 사람이 지운다. RECOVERY.md의 `--replace` 문장도 |
| B-M6 (medium) | null로 끝나는 중복 항목이 있는 기록에서 `--replace`가 Worker가 쓰는 key를 남긴다 | 고침 | `replacedKeys`: 기록이 `decodeState`로 읽히면 그 값(Worker가 읽는 그대로)으로, 거절되는 기록일 때만 항목마다 읽는다. 읽힌 기록의 이름도 key id 꼴(32자리 hex)만(스스로 찾음: `validate`는 `keyId`의 꼴을 보지 않아 `../x` 같은 이름이 지울 것으로 갈 수 있었다). test: `TestReplacingAnEnrollmentThatCannotBeLoaded`(파일과 OS store × `keyStorage`·`keyId`를 null로 되풀이, 끝에서 끝까지 `Enroll --replace`), `TestUndeletableKeysAreKept`(모든 key 항목을 null로 되풀이, 읽히는 기록의 `../` 이름). 재현 FAIL 4+1. 변형 K2·K3 검출 |
| B-L10 (low) | Worker 자신의 update ack에 대한 ack가 진전으로 세어진다 | 고침 | `client.go`: 보낸 update ack의 seq(`ownAcks`)에 대한 ack는 진전도 살아 있음도 아니다. test `TestAnAnswerToAnAcknowledgementIsNoProgress`(Hello·heartbeat가 아닌 것에 답하는 gateway). 재현 FAIL. 변형 A4 검출 |
| B-L15 (low) | gRPC handler 안의 `t.Fatal` | 고침 | `requests_test.go`의 lateAnswer: `parseCSR`의 오류를 `script.fail`로 돌린다 |
| B-L16 (low) | 같은 seq의 되풀이가 test에서 관찰되지 않는다 | 고침 | `TestKeepIsOnce`: 받은 seq와 같은 seq의 갱신 인증서를 다시 주면 state·key·파일이 그대로, 더 큰 seq면 갱신된다. 변형 S1(`<=`→`<`) 검출 |
| B-L17 (low) | CA 철자 test가 `serve`의 입구를 지나지 않는다 | 고침 | `cmd/controlplane`: `serveWith` seam으로 실제 `serve` 명령을 돌리고 받은 `caDir`를 본다. Worker의 철자 표에 `config status`를 더했다. 변형 C1(serve의 `dirlock.Dir` 줄 삭제) 검출: 4차의 "test가 없는 것"의 그 한 줄이 닫혔다 |
| B-L18 (low) | 유효 기간을 lock을 기다리기 전의 시각으로 본다 | 고침 | `identity.go`의 `lockIdentitiesAt`: 기다린 만큼 `now`를 옮긴다(`Rotate`·`Prepare`·`LoadIdentities`). test `TestARotationThatWaitedChecksTheTimeItGotTheLock`. 재현 FAIL. 변형 T1 검출 |
| B (6절, 덮지 않은 것) | 활성화가 ack되지 않은 update를 지우는 것을 따로 보이는 단언이 없다 | 고침(test) | `TestActivationRemovesTheUpdateItDelivers`(통합). 사본에서 그 DELETE를 끈 변형 I1 검출 |
| Claude L1 (low) | `TestUpdatesReplayOverTheStream`(700ms 조용한 구간 뒤에 pins를 본다)과 `TestWorkerRenewsAndFollowsTheGateway`(heartbeat 250ms, 인증서 15초)가 부하(load 50–58)에서 거짓으로 실패 | 고침(test) | pins는 15초 기한까지 기다리고(`untilPins`), 조용한 구간은 update가 오지 않는다는 확인에만 쓴다. 갱신 test의 인증서 수명을 30초로(창 10초), 기한을 수명의 세 배 + 120초로, Worker가 멈추면 gateway log도 찍는다. 단언은 그대로다. ADR-031 결정 9·승인받는 것 9, THREAT_MODEL의 "15초"를 30초로 |
| 6차 검증에서 (스스로) | `go test -race`가 `TestAnEnrollmentRemovesOnlyTheKeyItWasAskedToReplace`에서 DATA RACE를 냈다(go-keyring의 메모리 mock map, 두 `Enroll`) | 고침(test) | `58642c3`에도 있다(그 사본에서 `-count=10`에 race 2건). 두 `Enroll`은 state directory의 flock으로 차례를 지키지만 race detector는 kernel lock을 보지 못하고, 둘은 한 process의 mock keychain을 쓴다. 뒤의 것의 읽기가 앞의 것이 돌아온 뒤로 기다리게 했다(detector가 보는 channel). 고친 뒤 `-count=20 -race` race 0. 제품 code의 경쟁은 아니다: 실제로는 다른 process이고 flock이 차례를 정한다 |
| B (4절, 문장) | "모든 명령이 입구에서 정리한다"가 넓다 | 고침(문서) | 승인받는 것 8: Worker의 명령과 `ca`·`gateway`·`serve --ca-dir`. `controlplane config`·`serve --config-dir`는 예전 처리 그대로 |
| B (4절, 예전부터) | 상대 경로와 논리적 `PWD`로 설정 directory의 분리 검사가 다른 철자를 볼 수 있다 | 고치지 않음 | reviewer가 main에도 있는 것으로 보고 이 task의 지적에서 뺐다. ADR-015의 분리 보장에 걸리므로 "열린 것"에 적었다 |

### 스스로 찾아 고친 것 (6차)

| 찾은 것 | 처리 |
|---|---|
| B-M6를 고친 길(읽히는 기록)에 key id 꼴의 검사가 없었다 | `keyIDPattern`으로 거른다. test와 변형 K3 |
| `serve`의 철자 test가 `filepath.Join`의 정리 때문에 입구의 `dirlock.Dir`를 지워도 통과했다 | 받은 `caDir`가 정리된 철자인지를 본다(변형 C1) |
| T1 변형의 첫 꼴이 build되지 않았다(`start`를 쓰지 않음) | 컴파일되는 꼴로 고쳐 다시 돌렸다 |
| `mutations.py` → `mutations1.py.txt`의 이름 바꿈이 미리 stage되어 있어 B-M6의 commit `b825b00`에 함께 들어갔다 | 고치지 않았다(amend 금지). 내용은 바뀌지 않았다(rename 100%) |

## 명령과 결과 (6차)

돌린 tree는 `da23a4c`(scratch의 깨끗한 detached worktree, 이 기록 commit의 바로 앞). 줄 끝 공백은 지우고 tab은 공백 넷으로 펼쳤다. 다른 worktree의 test가 같이 돌던 host였다(load 34–57).

| 명령 | tree | exit | 출력 | 결과 |
|---|---|---|---|---|
| `git fetch origin` 뒤 `mise exec -- make check` | `da23a4c` | 0 | [make-check-6.txt](make-check-6.txt) | `ok` 23줄, 서로 다른 package 22(`api`가 두 번). `internal/worker` 68.8초 |
| `mise exec -- go test -count=1 -race ./internal/worker/... ./internal/gateway/ ./cmd/controlplane/ ./cmd/worker/ ./internal/enrollment/` | `da23a4c` | 0 | [race-6.txt](race-6.txt) | 여섯 package ok, DATA RACE 없음 |
| `mise exec -- make contract-breaking` | `da23a4c` | 0 | [make-contract-breaking-6.txt](make-contract-breaking-6.txt) | `buf breaking` 통과, REST "No changes detected" |
| `GOOS=windows go vet ./internal/worker ./internal/dirlock ./internal/gateway ./cmd/...`, 같은 것을 `GOOS=linux` | `da23a4c` | 0, 0 | — (출력 없음) | build 확인만 |
| `GOFLAGS='-count=1 -timeout=20m' AEOS_TEST_OWNER=p1-001d-6 mise exec -- make test-integration` | `da23a4c` | 0 | [make-test-integration-6.txt](make-test-integration-6.txt) | PostgreSQL 18.7, 서로 다른 package 23 ok, FAIL 없음(`internal/controlplane` 118.3초). 끝난 뒤 `aeos.owner=p1-001d-6` container 0개 |
| `mise exec -- make docs-check`, `git diff --check a50a524...HEAD` | `da23a4c` | 0, 0 | [make-docs-check-6.txt](make-docs-check-6.txt) | validate_bundle PASS(30 policies, 30 trace rows, 30 acceptance cases), 66 tests OK. 공백 오류 없음(앞선 실행이 `mutations6-*`의 tab과 끝 빈 줄을 잡아 `da23a4c`에서 고쳤다) |
| `python3 context/evidence/P1-001D/mutations6.py unit` | 코드는 `4af52df`와 같은 working tree | 0 | [mutations6-unit.txt](mutations6-unit.txt) | 아래 "변형 검사 (6차)" |

이 표 앞의 실행 하나는 버렸다: 그 `make test-integration`이 도는 사이 같은 worktree의 test 파일을 고쳐(Claude L1) 섞인 tree를 돌렸다(exit 0이었으나 기록으로 쓰지 않는다). 그 실행의 `go test -race`는 위 "결함마다의 처리"의 DATA RACE를 잡아 1이었다.

부하에서 본 것(기록만): 고치는 중에 같은 worktree에서 `go test -race -count=3 ./internal/worker/...`를 load 54에서 돌렸을 때 `TestASpentKeyIsDropped/in_the_answer_to_the_request`와 `TestReplacedKeyGoesOnlyAfterTheAnswer`가 한 번씩 실패했고 `internal/worker/configsync`가 10분 시간 초과로 끝났다. 둘은 6차가 바꾸지 않은 길이다(update가 없어 `ownAcks`는 비어 있다). 같은 둘을 같은 load에서 `-race -count=5`로 다시 돌려 10번 모두 통과했다. 짧은 heartbeat 간격의 침묵 timer가 부하에서 stream을 끊어 그 stream의 `spent` 답을 잃는 것으로 보이나 log를 남기지 않은 실행이라 확인하지 못했다: "열린 것"에 적었다.

## 변형 검사 (6차)

[mutations6.py](mutations6.py)(판정은 mutations5.py와 같다): **단위 6건 모두 검출(K2·K3·A4·S1·T1·C1), 대조 W0은 OTHER.** T1은 첫 실행에서 BUILD였고 컴파일되는 꼴로 고친 뒤 검출. 결과 [mutations6-unit.txt](mutations6-unit.txt). 통합 변형 I1은 손으로 한 번: 검출([mutations6-integration-I1.txt](mutations6-integration-I1.txt)).

## 4차 독립 리뷰 (f63c00f)

| reviewer | 도구·model | 본 범위 | 판정 | 보고 |
|---|---|---|---|---|
| Codex 4A | Codex CLI(사용자가 로그인한 그대로), `gpt-6.3-astra` | `553bafb..f63c00f`(rework 여덟 commit), `a50a524..f63c00f` | **FAIL**: high 0, medium 4(M4·N7 남음, N14·N15 새로), low 5(L3 남음, N16–N19) | coordinator의 scratchpad `P1-001D_codex_4a.md` |
| Codex 4B | Codex CLI, `gpt-6.3-astra` | `a50a524..f63c00f`와 `553bafb..f63c00f`. sandbox로 Go를 build·실행하지 못했다 | **FAIL**: high 0, medium 6(M5·M6 일부 닫힘, M13–M16 새로), low 6(L9 일부 닫힘, L10–L14) | `P1-001D_codex_4b.md` |
| 새 문맥 Claude Code | Claude Code subagent `claude-opus-5-5`(작성자의 문맥·결론 없음) | `553bafb..f63c00f`와 `git diff a50a524 f63c00f`. 변형 X10·Y2–Y11을 스스로 넣었다 | **PASS**: low 1(L1: 새로 정한 동작 셋, Y3·Y9·Y10이 생존) | `P1-001D_claude_4.md` |

통과는 둘 다여야 하므로(Codex FAIL) 5차에서 고쳤다. id 앞의 A·B는 Codex 4A·4B, Claude는 새 문맥 Claude Code의 것이다. **아래의 명령·재현·변형은 모두 구현한 세션이 돌린 것이고 독립 리뷰가 아니다.**

## 결함마다의 처리 (4차 리뷰)

"재현"은 고치기 전의 코드(`f63c00f`를 `git archive`로 푼 scratch 사본)에 새 test를 넣어 돌린 것이다. 옛 API에 맞춘 곳은 [before-change-5-adapted-tests.diff.txt](before-change-5-adapted-tests.diff.txt)(tab을 공백 넷으로 펼친 unified diff. `-`가 이 branch, `+`가 사본: `dirlock.Dir` 대신 `filepath.Clean`, serve는 옛 `gatewayIdentity`와 `gatewayPins`, L13 test는 뺌)이고 출력은 [before-change-5-commands-worker.txt](before-change-5-commands-worker.txt)와 [before-change-5-dirlock-gateway.txt](before-change-5-dirlock-gateway.txt)다. 사본의 첫 dirlock 실행은 새 test가 옛 코드에서 끝없이 기다려 10분 시간 초과로 끝났고(그 test의 기다림에 5초 상한을 두고 다시 돌렸다: 둘째 파일), 그 줄은 첫 파일에서 뺐다. "변형"은 [mutations5.py](mutations5.py)가 고친 코드에서 그 조건만 되돌린 것이다(아래 "변형 검사 (5차)"). 틀렸다고 본 지적은 없다.

| 지적 | 내용 | 처리 | 근거·test·재현·변형 |
|---|---|---|---|
| A-N14, A-N15, B-M5, B-M13, B-M14, B-M15 | 같은 directory 인자를 명령마다 다르게 읽는다(`run`과 설정·`status`, `prepare`·`rotate`와 `init`·`serve`), 없는 꼬리의 link가 남는다, state directory만 풀려 설정 directory와의 분리 검사가 약해진다 | 고침: **풀지 않는다** | 지시 1의 더 작은 꼴을 골랐다. 모든 명령이 입구에서 `dirlock.Dir`(= `filepath.Clean`) 한 번, lock도 `dirlock.Lock`이 같은 함수로 연다. 아래 code는 받은 경로를 그대로 쓴다(`resolveDir`·`splitLast`·`EvalSymlinks`를 지웠다). 고른 까닭: 파일 경로는 이 task 전과 같은 곳이고(그래서 설정 follower의 분리 검사는 base와 같은 답), 꼬리를 붙이는 규칙이 없어지며, 고칠 곳이 명령 입구 넷과 dirlock 한 줄이다. 풀어도 이름은 directory의 정체를 쥐지 못해 rename·link 바꿈의 경쟁은 그대로다(ADR-031 한계 18, "고른 것과 버린 것"). `TestEveryCommandTakesTheStateDirectoryAsSpelled`(아래 표), `TestEveryCommandTakesTheCADirectoryAsSpelled`, `TestCAInitMakesTheDirectoryAsSpelled`, `TestLockIsOfTheDirectoryAsSpelled`, `TestAStateDirectorySpelledAnotherWay`(둘 다 이제 같은 lock을 기다리고 `d`에 쓴다), `TestTheDirectoriesStayApart`(B-M13의 `/tmp`→`/private/tmp` 표: link 아래와 실제 경로로 서로 안에 둔 두 directory를 거절). 재현: 사본에서 Worker 명령 9×2 철자 FAIL과 없는 directory의 `enroll` FAIL, `ca`·`gateway` 철자 둘 FAIL과 `ca init` FAIL, 분리 검사 둘 FAIL, lock 철자 FAIL. 변형 D1–D5 |
| B-M6 | `--replace`가 보통 reader가 받는 기록(이름의 대소문자만 다른 것)에서 옛 key를 남긴다 | 고침 | 옛 기록을 `json.RawMessage` field의 struct로 읽어 이름을 Go의 decoding과 같이 맞춘다(결정 10). `TestUndeletableKeysAreKept`의 "names in other cases", `TestReplacingAnEnrollmentThatCannotBeLoaded`(file·os store에서 `KeyStorage`·`KeyId`). 재현: 둘 다 FAIL(옛 key와 인증서가 남음). 변형 K1 |
| A-N16 | 모르는 key store를 말한다고 적었으나 말하지 않는다 | 고침(문서) | 문장을 code에 맞췄다: 아무것도 지우지 않고 알리지 않는다(ADR-024 한계 17 그대로). 말하게 하지 않은 까닭은 ADR-031 결정 10. `TestUndeletableKeysAreKept`의 모르는 store 경우가 그 동작을 지킨다(4차 변형 S2) |
| B-M16 | 시작하는 `serve`가 함께 있은 적 없는 인증서 쌍을 읽는다 | 고침 | `gateway.LoadIdentities`: gateway lock 아래에서 둘을 함께 읽는다. serve의 `gatewayIdentity`가 둘을 한 번에 돌려준다(옛 `gatewayPins`를 지웠다). `TestAServerReadsTheCertificatesOfOneMoment`(읽는 중에 rotate를 시작: rotate가 기다린다), `TestTheCertificateCommandsTakeTheLock`(Claude L1의 Y10도). 재현: 사본에서 두 읽기 사이에 rotate가 끝나면 (옛 인증서, 준비된 것 없음)을 알린다(`TestBeforeAServerReadsTheCertificatesOfOneMoment` FAIL). 변형 G2·G4 |
| A-M4 | "승인받는 것"이 승인된 문장을 다 들지 않는다 | 고침(문서) | 아래 "빠졌다고 한 줄과 받는 항목" |
| A-N7 | rollback 분류의 근거가 맞지 않는다(연결 log에 fingerprint가 없음, `OutOfRange` 조건이 엇갈림, 분류에 시점이 없음) | 고침(문서) | runbook "migration 00012 되돌리기": 연결 log 대신 `worker_sessions.cert_fingerprint`·폐기 여부·`aeos-worker status`·감사의 계보, REST 목록은 쓰지 않는다(가장 늦게 발급된 것), `OutOfRange`는 기억한 seq가 0보다 클 때만, 분류는 되돌린 때의 상태로(이미 (가)에서 돌아온 Worker도 (가)) |
| A-N17 | runbook이 `serve`가 내지 않는 Debug log에 기댄다 | 고침(문서) | runbook: 그 log는 기본 `serve`에서 보이지 않는다고 적고 진단을 status·감사로 바꿨다. 권한을 잃은 경우 다시 등록에도 권한이 필요하다고 고쳤다. log 수준 option은 "제안(승인 전)"(ADR-031) |
| A-N18 | 공개 계약에 옛 시간과 대체의 설명이 남았다 | 고침(문서) | `api/CONTRACTS.md`: write deadline(lease 둘)이 60초보다 늦게 끊을 수 있음, 새 stream이 옛 것을 update 교환에서도 끊음, 신뢰·갱신·`worker.json`의 바뀜 뒤 바로 다시 붙기와 그 상한, 답으로 치는 Ack |
| A-N19 | 증거 요약이 결과를 부풀렸다 | 고침(문서) | "명령과 결과 (4차)"의 `make check`: ok 22줄, 서로 다른 package 21(`api`가 두 번, 둘째는 cached). ADR-031·ACTIVE_TASKS·PROJECT_STATUS의 3차 요약: medium과 low, high 없음 |
| A-L3 | 변형 판정이 panic을 검출로 센다 | 고침 | `mutations5.py`: `panic:`이 어디에도 없고 `<이름>_test.go:<줄>: ` 꼴의 줄이 있을 때만 KILLED(그 꼴은 t.Error·t.Fatal의 줄의 꼴이지 단언에서 났다는 증명은 아니다: 5차 리뷰 A-L3). 일부러 panic하는 V5가 OTHER로 나오는 것이 그 확인이다. 3·4차 판정의 결함은 ADR-031 "승인받는 것" 10에 적었다(기록된 3·4차 결과에는 panic이 없다) |
| B-L9 | 막힌 send를 직접 보지 않는다 | 고침 | test hook `sending`(send가 시작하고 끝날 때): `TestABlockedSendEndsTheStream`은 gateway가 보낸 seq만 ack하고, 가장 오래 걸린 send가 heartbeat 간격의 반을 넘게 막혔다가 끊긴 것과 침묵 log를 본다(관찰 49.6ms, 간격 50ms). 25 간격의 안정 확인은 뺐다. 변형 L9 |
| B-L10 | 관계없는 Ack가 침묵을 막고 진전으로 세어진다 | 고침 | Worker는 이 stream이 보냈고 아직 답을 받지 않은 seq의 Ack만 받는다(나머지는 Warn하고 버린다). update는 지킨 seq보다 클 때만 진전(결정 7·11). `TestAnAnswerSaidAgainIsNoSignOfLife`, `TestAnAnswerToNothingSentIsNoProgress`, `TestAnUpdateSentAgainIsNoProgress`, `TestANewUpdateIsProgress`. 재현: 앞 셋 FAIL. 변형 A1–A3 |
| B-L11 | unix lock이 취소 전에 막힐 수 있다(pipe) | 고침 | `O_NONBLOCK`로 열고 directory가 아니면 바로 실패. `TestLockRefusesAPipe`, `TestLockRefusesAFile`. 재현: 둘 다 FAIL(pipe는 10초 기다림). 변형 D7·D8 |
| B-L12 | gateway가 기다림이 끝난 뒤에 lock을 얻는다 | 고침 | dirlock이 얻은 뒤 ctx가 끝났으면 풀고 `ErrBusy`(Worker의 같은 확인을 dirlock으로 옮겼다: Claude의 Y6도 닫힌다). `TestLockAfterTheContextEnded`. 재현: FAIL. 변형 D6 |
| B-L13 | `enroll`이 남은 key의 경고를 버릴 수 있다 | 고침 | `enrolled`가 status를 읽지 못하면 `errors.Join(err, left)`. `TestKeysLeftAreSaidWhateverFollows`. 재현은 하지 않았다(옛 코드에 그 함수가 없다: 같은 흐름이 RunE 안에 있었다). 변형 E3 |
| B-L14 | 읽는 중의 `--replace` test가 새 자격으로 stream이 열린 것을 보지 않는다 | 고침 | `TestReplacedWhileTheWorkerReads`: 첫 읽기에서 `--replace`를 시작하고 끝나기를 기다린 뒤, registry가 새 인증서로 연 stream을 본다(`openedWith`). 사본에서도 통과했다(빠진 단언이었지 코드의 결함이 아니다). 변형 R1 |
| Claude L1 | Y3(update를 진전으로 안 셈), Y9(홀수 길이 hex를 일시 오류로), Y10(prepare가 lock 없음)이 생존 | 고침 | `TestANewUpdateIsProgress`(Y3), `TestAKeychainThatCannotDecodeTheKey`의 "hex of an odd length"(Y9), `TestTheCertificateCommandsTakeTheLock`(Y10). 변형 Y3·Y9·G3 |

### 빠졌다고 한 줄과 받는 항목 (A-M4, 세 번째 지적)

Codex 4A §2 M4와 §3의 "Missing"·"Missing in part"·"subject to" 줄, 그리고 §3 "Actual duration"의 두 정정을 하나씩 받았다. 항목 번호는 ADR-031 "승인받는 것"이다.

| reviewer가 빠졌다고 한 줄 | 받는 곳 |
|---|---|
| ADR-013:36 fingerprint가 보이는 곳 (`prepare` 출력과 stream 안의 알림이 없다) | "승인받는 것" 3의 첫 줄 "결정 1의 … (36행)" |
| ADR-013:92–94·200–201 — 195행이 상태 쓰기 실패를 모두 종료로 적었다 | "승인받는 것" 3의 92–94행 줄: 종료는 stream 전의 읽기 실패와 `OutOfRange` 뒤 seq 0 쓰기 실패뿐, stream 안의 쓰기 실패는 `Unavailable`로 다시 붙는다 |
| ADR-024:45 — 지우는 key가 하나에서 여럿으로 | "승인받는 것" 12의 "결정 14(45행)" |
| ADR-024:53 — 버린 대안(등록 lock)을 이 ADR이 고른다 | "승인받는 것" 12의 "결정 17(53행)" |
| ADR-024:105 — 동시 등록, lock 없음, 두 `--replace` | "승인받는 것" 12의 "한계 17(105행)의 … 동시에 둘" |
| ADR-024:105 — 모르는 store의 침묵(N16) | "승인받는 것" 12의 마지막 줄, 결정 10 |
| THREAT_MODEL:41 — 15초·60초의 무조건 상한 | THREAT_MODEL T-07: 그 전의 update 교환, 막힌 write는 lease 둘(120초), 결정 7 |
| THREAT_MODEL:59 — 바뀜은 써 낸 뒤에 일어난다, 거둔 인증서의 범위 | THREAT_MODEL T-25: "써질 때까지", 쓰지 못한 바뀜은 일어나지 않은 것, 다른 명령의 바뀜은 알아챈 때부터 새 channel |
| ADR-031:36 — 겹침을 준비 기간으로 적었다 | 결정 5: 써 낸 때부터 승격·거둠까지, 시간 상한 없음, "승인받는 것" 3 |
| 항목 1 — 남는 부모와 정리의 선택 | "승인받는 것" 1: 폐기되지 않은 부모, 지금처럼 두기와 따로 task로 정리하기 |
| ADR-013:48·169·200 "subject to the threat model" | 위 T-07 줄 |
| ADR-013:116·118–121·203 "subject to N16" | 결정 10과 "승인받는 것" 12의 마지막 줄 |
| 항목 8 — N14·N15가 "모든 명령" 주장과 어긋난다 | "승인받는 것" 8을 다시 썼다(입구의 `dirlock.Dir`, 풀지 않음, serve의 lock) |
| 항목 10 — L3 | "승인받는 것" 10: 3·4차 판정의 결함과 `mutations5.py` |

### 명령 × 철자 (지시 1의 자기 점검)

모든 칸은 test가 돌린 것이다(macOS). "d"는 state directory, "e"는 `d/alias`가 가리키는 `e/sub`의 부모로, 읽으면 안 되는 `worker.json`("{")과 설정 기록("{")이 있다. 각 칸의 단언: 그 명령이 `d`를 읽고 쓰고 거기서 실패하며 `e/worker.json`은 그대로다.

| `aeos-worker` 명령 | `d/alias/..`(link와 `..`) | `d/`(끝 구분자) | `d/alias/..`(상대) | `link`(d로의 link) | `d/./x/..`(없는 것의 `.`·`..`) | 없는 directory |
|---|---|---|---|---|---|---|
| `status` | d의 Worker id | 같음 | 같음 | 같음 | 같음 | `d/alias/../none`: not enrolled, 아무 데도 만들지 않음 |
| `trust-server` | d의 `worker.json`에 pin | 같음 | 같음 | 같음 | 같음 | — |
| `run` | d의 key를 찾다 실패("not in its store") | 같음 | 같음 | 같음 | 같음 | — |
| `enroll` | d의 등록을 보고 거절 | 같음 | 같음 | 같음 | 같음 | `d/alias/../new`: `d/new`를 만든다(`e/new` 없음) |
| `config add`·`resolve`·`diff` | d의 기록 없음("has not followed …") | 같음 | 같음 | 같음 | 같음 | — |
| `config history`·`rollback` | d의 key를 찾다 실패 | 같음 | 같음 | 같음 | 같음 | — |

| `controlplane` 명령 | `c/alias/..` | `c/` | `c/alias/..`(상대) | `link`(c로의 link) | 없는 directory |
|---|---|---|---|---|---|
| `gateway init`, `gateway prepare`, `gateway rotate` | c에 쓴다, f는 그대로 | 같음 | 같음 | 같음 | `c/alias/../new`: `gateway init`이 `c/new`에 |
| `serve`(시작 때 인증서 읽기) | c의 두 인증서 | 같음 | 같음 | 같음 | — |
| `ca init` | — | — | — | — | `c/alias/../new`: `c/new/ca.pem`(`f/new` 없음) |

`serve`의 칸은 database 없이 돌릴 수 없어 RunE를 거치지 않고, RunE가 하는 대로 `dirlock.Dir(spelled)`를 `serveOptions`에 넣어 `gatewayIdentity`를 부른다. RunE의 그 한 줄은 test가 지키지 않는다(변형 D4는 `ca`·`gateway`의 입구다). `ca rotate`는 `ca init`과 같은 입구(`requireDir`)를 거치지만 이 표에서 돌리지 않았다. Windows의 철자(`\`, drive)는 돌리지 않았다(`GOOS=windows go vet`만).

### 스스로 찾아 고친 것 (5차)

| 찾은 것 | 처리 |
|---|---|
| 새 dirlock test가 옛 코드에서 끝없이 기다렸다(재현이 10분 시간 초과로 끝남) | 다른 directory의 lock을 5초 ctx로 기다린다. 재현을 다시 돌렸다 |
| `TestLock`이 시작 시각을 ctx를 만든 뒤에 재어 기다림의 길이를 보지 않았다 | 시작을 먼저 재고 200ms 넘게 기다렸는지 본다 |
| runbook의 `OutOfRange`: seq 0을 쓰지 못하면 Worker가 오류로 끝나는 것이 없었다 | runbook에 더했다(A-N7과 함께) |
| runbook·ADR이 `serve`가 lock을 기다리는 것을 말하지 않았다(B-M16의 고침이 만든 것) | runbook, 결정 8, 한계 12(1분, 넘으면 시작하지 않음) |
| 순서를 어기고 늦게 온 답도 이제 버려진다(B-L10의 고침이 만든 것) | 한계 19에 적었다 |

## 명령과 결과 (5차)

코드는 `7041f7e`, 돌린 tree는 그 위에 변형 script와 재현 출력만 더한 `def6412`(scratch의 깨끗한 detached worktree). 출력 파일의 줄 끝 공백은 지웠다. 문서·기록 commit 뒤의 `make docs-check`와 `git diff --check`는 아래 마지막 줄이다.

| 명령 | tree | exit | 출력 | 결과 |
|---|---|---|---|---|
| `git fetch origin` 뒤 `mise exec -- make check` | `def6412` | 0 | [make-check-5.txt](make-check-5.txt) | Go vet·단위 test(`ok` 22줄, 서로 다른 package 21: `api`가 두 번, 둘째는 cached. `internal/worker` 60.7초, `internal/dirlock` 4.2초, `cmd/controlplane` 26.0초)·lint·contract-check·web(9 file, 77 test) 통과 |
| `mise exec -- make contract-breaking` | `def6412` | 0 | [make-contract-breaking-5.txt](make-contract-breaking-5.txt) | `buf breaking --against origin/main` 통과, REST "No changes detected" |
| `GOOS=windows go vet ./internal/worker ./internal/dirlock ./internal/gateway ./cmd/...`, 같은 것을 `GOOS=linux` | `def6412` | 0, 0 | — (출력 없음) | build 확인만. Windows·Linux에서 돌리지 않았다 |
| `GOFLAGS='-count=1 -timeout=20m' AEOS_TEST_OWNER=p1-001d-2 mise exec -- make test-integration` | `def6412` | 0 | [make-test-integration-5.txt](make-test-integration-5.txt) | PostgreSQL 18.7, 서로 다른 package 22 ok, FAIL 없음(`internal/controlplane` 86.7초, `internal/enrollment` 20.1초, `internal/worker` 53.7초). 끝난 뒤 `aeos.owner=p1-001d-2` container 0개 |
| `python3 context/evidence/P1-001D/mutations5.py unit` | `def6412` | 0 | [mutations5-unit.txt](mutations5-unit.txt) | 아래 |
| 고치기 전 코드(`f63c00f` 사본)에 새 test(옛 API에 맞춘 곳: [before-change-5-adapted-tests.diff.txt](before-change-5-adapted-tests.diff.txt)) | `f63c00f` | 1 | [before-change-5-commands-worker.txt](before-change-5-commands-worker.txt), [before-change-5-dirlock-gateway.txt](before-change-5-dirlock-gateway.txt) | "결함마다의 처리 (4차 리뷰)"의 재현 열. 사본에서 돌려 통과한 것: `TestReplacedWhileTheWorkerReads`(B-L14), `TestANewUpdateIsProgress`와 `TestAKeychainThatCannotDecodeTheKey`의 홀수 길이 hex(Claude L1: 빠진 test였다), 바꾼 `TestAnnouncements…`·`TestALateAnswer…`·`TestAnAnswerIsTakenOnce`. 사본에서 돌리지 않은 것(옛 코드에 그 API가 없다): `TestABlockedSendEndsTheStream`(hook `sending`), `TestAServerReadsTheCertificatesOfOneMoment`·`TestTheCertificateCommandsTakeTheLock`·`TestServeWaitsForTheCertificateCommands`(`LoadIdentities`. B-M16은 옛 serve의 두 읽기로 따로 재현했다), `TestKeysLeftAreSaidWhateverFollows`(`enrolled`). 이것들의 근거는 변형이다 |
| `git fetch origin` 뒤 `mise exec -- make docs-check`, `git diff --check a50a524...HEAD` | `69d5bbf`(기록까지, 깨끗한 tree) | 0, 0 | [make-docs-check-5.txt](make-docs-check-5.txt) | validate_bundle PASS(30 policies, 30 trace rows, 30 acceptance cases; 20 NOT_RUN, 9 PARTIAL, 1 PASSED), test_pr_audit 60 tests OK. 공백 오류 없음. 첫 `git diff --check`(`0ad3bec`)는 재현 diff의 context 줄과 변형 결과 끝의 빈 줄을 잡아 `69d5bbf`에서 고쳤다 |

## 변형 검사 (5차)

[mutations5.py](mutations5.py)는 mutations4.py와 같은 틀이고 판정만 다르다(A-L3): 출력에 `panic:`이 없고 `<이름>_test.go:<줄>: ` 꼴의 줄이 있을 때만 KILLED(단언의 증명은 아니다). **단위 20건 모두 검출, 대조 V5는 OTHER(panic을 검출로 세지 않는다). BUILD·PATTERN·SURVIVED 없음**(`def6412`에서 처음부터 돌린 실행). 그 전의 작업 tree 실행에서: D8·A1은 BUILD였다(쓰지 않는 변수: 컴파일되는 꼴로 고쳤다), G4는 생존했다(serve가 두 인증서를 lock 없이 따로 읽어도 cmd/controlplane의 test가 통과했다: `TestServeWaitsForTheCertificateCommands`를 더해 검출).

| id | 변형 | 결과 (test) |
|---|---|---|
| D1 | lock이 정리하지 않은 철자를 연다 | 검출 (`TestLockIsOfTheDirectoryAsSpelled`) |
| D2 | `Dir`가 link를 푼다(4차 판) | 검출 (`TestEveryCommandTakesTheStateDirectoryAsSpelled`) |
| D3 | `aeos-worker`가 state directory를 받은 그대로 쓴다 | 검출 (같은 test) |
| D4 | `ca`·`gateway` 명령이 CA directory를 받은 그대로 쓴다 | 검출 (`TestCAInitMakesTheDirectoryAsSpelled`) |
| D5 | 설정 follower에 푼 state directory를 준다 | 검출 (`TestTheDirectoriesStayApart`) |
| D6 | 기다림이 끝난 뒤에도 lock을 얻는다 | 검출 (`TestLockAfterTheContextEnded`) |
| D7 | directory를 쓰는 쪽을 기다리며 연다 | 검출 (`TestLockRefusesAPipe`) |
| D8 | 파일을 directory로 잠근다 | 검출 (`TestLockRefusesAFile`) |
| G2 | 서버가 인증서를 lock 없이 읽는다 | 검출 (`TestAServerReadsTheCertificatesOfOneMoment`) |
| G3 | prepare가 lock을 쥐지 않는다(Claude Y10) | 검출 (`TestTheCertificateCommandsTakeTheLock`) |
| G4 | serve가 두 인증서를 따로 읽는다 | 검출 (`TestServeWaitsForTheCertificateCommands`) |
| K1 | `--replace`가 이름의 대소문자를 가린다 | 검출 (`TestUndeletableKeysAreKept`, `TestReplacingAnEnrollmentThatCannotBeLoaded`) |
| A1 | 같은 답의 되풀이가 stream을 살려 둔다 | 검출 (`TestAnAnswerSaidAgainIsNoSignOfLife`) |
| A2 | 보내지 않은 seq의 답이 진전이다 | 검출 (`TestAnAnswerToNothingSentIsNoProgress`) |
| A3 | 이미 지킨 update가 진전이다 | 검출 (`TestAnUpdateSentAgainIsNoProgress`) |
| Y3 | update가 진전이 아니다(Claude Y3) | 검출 (`TestANewUpdateIsProgress`) |
| Y9 | 홀수 길이 hex가 지나갈 오류다(Claude Y9) | 검출 (`TestAKeychainThatCannotDecodeTheKey`) |
| E3 | status를 읽지 못하면 남은 key를 버린다 | 검출 (`TestKeysLeftAreSaidWhateverFollows`) |
| L9 | 답이 침묵 timer를 되돌리지 않는다 | 검출 (`TestABlockedSendEndsTheStream`) |
| R1 | 등록을 lock 없이 읽는다 | 검출 (`TestReplacedWhileTheWorkerReads`) |
| V5 | (대조) test가 panic한다 | OTHER: panic은 검출로 세지 않는다 |

통합 변형은 이번에 더하지 않았다: 4차 리뷰의 결함에 DB 쪽 code의 변경이 없다(4차의 RB1은 [mutations4-integ.txt](mutations4-integ.txt)).

## 3차 독립 리뷰 (553bafb)

| reviewer | 도구·model | 본 범위 | 판정 | 보고 |
|---|---|---|---|---|
| Codex 3A | Codex CLI(사용자가 로그인한 그대로), `gpt-6.3-astra` | `79927bd..553bafb`(rework 여덟 commit), `a50a524..553bafb`. main 기준 `5e8a496` | **FAIL**: medium 4(M4 남음, N3 일부, N7·N8 새로), low 7(L3·N4 남음, N9–N13) | coordinator의 scratchpad `P1-001D_codex_3a.md` |
| Codex 3B | Codex CLI, `gpt-6.3-astra` | `a50a524..553bafb`의 Go code와 문서 | **FAIL**: medium 7(M3·M5·M6·M8 남음, M10–M12 새로), low 3(L5 남음, L8·L9) | `P1-001D_codex_3b.md` |
| 새 문맥 Claude Code | Claude Code subagent `claude-opus-5-5`(작성자의 문맥·결론 없음) | `79927bd..553bafb`와 `git diff a50a524 553bafb`. 변형 X1–X10을 스스로 넣었다 | **PASS**: low 2(L1 PR #30 의존의 기록, L2 X10 생존) | `P1-001D_claude_3.md` |

통과는 둘 다여야 하므로(Codex FAIL) 4차에서 고쳤다. id 앞의 A·B는 Codex 3A·3B, Claude는 새 문맥 Claude Code의 것이다. 1·2차 Codex의 model도 각 log의 9행이 `gpt-6.3-astra`라고 적는다(3차 리뷰 N11).

## 결함마다의 처리 (3차 리뷰)

"재현"은 고치기 전의 코드(`553bafb`를 `git archive`로 푼 scratch 사본)에 새 test를 넣어 돌린 것이고(출력은 이 directory의 `before-change-4-*.txt`), "변형"은 [mutations4.py](mutations4.py)가 고친 코드에서 그 조건만 되돌린 것이다(아래 "변형 검사 (4차)"). 틀렸다고 본 지적은 없다.

| 지적 | 내용 | 처리 | 근거·test·재현·변형 |
|---|---|---|---|
| B-M3, A-N3 | 늦은 `spent` 답을 놓쳐 갱신이 묶인다 | 고침 | 갱신 요청은 한 번에 하나(답이 오기 전에는 다음 heartbeat에 싣지 않는다), 답은 한 번, 나가 있는 요청은 stream과 함께 사라진다(ADR-031 결정 3, CONTRACTS). `TestALateAnswerToTheRequestOut`(heartbeat 15초에 답이 16·22·29초 늦게, 순서대로, 그 사이 Hello의 답을 반 간격마다 되풀이해 침묵 없음), `TestAnAnswerIsTakenOnce`(같은 seq에 "아님" 뒤 "spent" 둘). 재현: before-change-4-worker.txt 둘 다 FAIL(셋 다 key가 바뀌지 않음, 다시 온 말이 key를 버림). 변형 Q1·Q2 |
| B-M5 | 다른 철자의 state directory가 lock을 비켜 간다 | 고침 | 명령마다 시작할 때 한 번 풀어(`resolveDir`: 절대 경로, system이 따르는 대로 link를 따른다) lock·파일 모두에 쓴다(결정 8). `TestAStateDirectorySpelledAnotherWay`(`d/alias/..`가 다른 directory를 가리킬 때와 같은 directory를 가리킬 때, Worker가 쓰는 사이에 `trust-server`), `TestResolveDir`. 재현: 다른 directory의 경우 FAIL(lock 없이 Worker의 `worker.json`을 썼다). 변형 P1 |
| B-M6, A-N8 | 망가진 key 이름 하나가 다른 key의 정리를 막는다 / 역할이 겹친다 | 고침 | key store를 알면 꼴이 맞는 이름은 모두 지운다. 같은 id의 두 역할과 stale의 중복은 읽지도 쓰지도 않는다(`saveState`가 검사한다, 결정 10). `TestUndeletableKeysAreKept`(쓰는 key id가 숫자·없음·경로, 모르는 store), `TestState`(네 역할 모순: 읽기 거절과 쓰기 거절). 재현: 숫자 key id에서 아무것도 건지지 못함, 두 역할을 씀. 변형 S1·S2·V1–V4 |
| B-M8 | keychain library의 해독 오류를 지나갈 것으로 본다 | 고침 | `base64.CorruptInputError`, `hex.InvalidByteError`, `hex.ErrLength`는 손상(결정 4). 잠김·권한·연결은 그대로 지나갈 것, 쓰는 key는 fail-closed. `TestAKeychainThatCannotDecodeTheKey`(store interface로 그 오류형을 돌려주는 메모리 keychain, base64·hex). 재현: 둘 다 FAIL(update를 ack하지 않고 같은 key를 붙잡음). 변형 E1·E2 |
| B-M10 | 다시 읽는 사이의 `enroll --replace`가 Worker를 끝낸다 | 고침 | stream마다 `worker.json`·인증서·key를 lock 아래에서 함께 읽는다(결정 8). `TestReplacedWhileTheWorkerReads`(Worker가 등록을 읽는 순간에 `--replace`를 시작). 재현: FAIL("Run returned keyfile: <옛 id>.crt: file does not exist"). 변형 R1 |
| B-M11 | lock을 기다리는 Worker가 멈추지 않는다 | 고침 | 새 package `internal/dirlock`: 막지 않고 시도해 20ms마다 다시, ctx가 끝나면 그만둔다. Worker는 stream·`Run`의 ctx로, 얻은 뒤에도 멈추었으면 바꾸지 않는다. 명령(`enroll`·`trust-server`·설정 명령)은 1분(`ErrStateBusy`). ADR-031 한계 12를 고쳐 썼다. `TestWaitingForTheLockEnds`(lock을 쥔 채 Worker를 멈춤, 줄인 기다림으로 `trust-server`와 설정 명령), `TestLock`(dirlock). 재현: FAIL(10초 안에 멈추지 않음). 변형 C1·C2·C3 |
| B-M12 | 알림과 거둠을 번갈아 받으면 쉬지 않고 다시 붙는다 | 고침 | 진전(heartbeat의 답, update) 없이 바로 다시 붙기는 셋까지, 그 뒤 backoff와 Warn(결정 11). channel은 그대로 바로 버린다. `TestAnnouncementsThatComeAndGo`(2초에 stream 5–12개와 Warn), `TestAnnouncementsAfterProgress`(진전이 있으면 다시 센다). 재현: FAIL(2초에 stream 256개). 변형 B1–B3 |
| A-N7 | 값이 있는 rollback의 셋째 경우가 runbook에 없다 | 고침 | runbook "migration 00012 되돌리기": 후보 목록, 지금 쓰는 fingerprint와 폐기 여부로 (가) 받지 못함 (나) 이미 옮김(부모가 폐기되지 않음) (다) 대신되어 폐기됨을 가른다. `OutOfRange`가 나는 때. ADR-031 한계 15, "제안(승인 전)"과 "승인받는 것" 1에 부모의 정리. `TestRollbackAfterTheWorkerMoved`(설치와 활성화 사이의 rollback: 활성화는 아무것도 은퇴시키지 않고 부모는 유효, 감사 없음, 다음 갱신은 된다). 변형 RB1(통합) |
| A-M4 | "승인받는 것"이 승인된 문장을 다 들지 않는다 | 고침(문서) | ADR-031 "승인받는 것" 3에 ADR-013 6·18·167, 48·169·200, 60–65·78·87·178, 88·176, 92–94·200–201, 153·155, 185, 189. 4에 ADR-011 56·173. 12에 ADR-024 105(`KeysLeftError`). 겹치는 신뢰 기간을 Codex의 다섯 단계대로(시간 상한 없음). THREAT_MODEL T-25의 서로 어긋난 두 문장 |
| A-L3 | 변형 script 둘을 한데 적었다 | 고침(문서) | ADR-031 "승인받는 것" 10: 셋 다 증거 directory에 쓰고, mutations2만 0이 아닌 종료를 모두 센다 |
| A-N4 | "무기한 갱신이 수용 기준"이 남았다 / 발급과 활성화 | 고침(문서) | 이 README 1차 표 A-M5 행, THREAT_MODEL T-07·T-26·위험 22: 상한은 사용자의 선택, 이기는 것은 활성화 |
| A-N9, B-L5 | rotate의 마지막 비교와 지우기 사이 | 고침 | `gateway prepare`·`rotate`가 `--ca-dir`의 dirlock을 쥐고 하나씩(결정 8). `TestRotationRemovesOnlyWhatItRead`(읽은 뒤와 지우기 직전, 두 hook에서 다른 rotate·prepare를 시작: 그것들은 앞의 rotate가 끝날 때까지 기다린다). 재현: before-change-4-gateway.txt FAIL. 변형 G1 |
| A-N10, Claude L1 | PR #30의 의존이 지금의 일처럼 적혔다 | 고침(문서) | ADR-031 머리, 이 README 머리, ACTIVE_TASKS, HANDOFF, PROJECT_STATUS: merge됨(`5e8a496`), 의존 채워짐, 개발 이력의 base는 그대로 |
| A-N11 | reviewer model이 적히지 않았다 | 고침(문서) | ADR-031 리뷰 표와 이 README의 표: Codex `gpt-6.3-astra`, Claude `claude-opus-5-5` |
| A-N12 | "56시간" | 고침(문서) | 약 56시간, 정확히는 168시간 5분의 1/3 = 56시간 1분 40초(CA가 줄인 인증서는 더 짧다): ADR-031 결정 3, runbook |
| A-N13 | `unix` build tag의 범위 | 고침(문서) | ADR-031 결정 8·한계 12: `unix`는 macOS·Linux와 FreeBSD 등, 돌려 본 것은 macOS, Linux·Windows는 vet만 |
| B-L8 | 둘째 handshake와 새 신뢰로의 회복을 보지 않는다 | 고침 | `TestTrustChangeEndsTheChannel`: 연결이 셋 넘게 시도되고 `fingerprint mismatch`로 거절된 것, gateway가 믿는 인증서를 내자 그 인증서로 call이 오는 것. 변형 L8 |
| B-L9 | 막힌 send가 아니라 침묵이 끝냈을 수 있다 | 고침 | `TestABlockedSendEndsTheStream`: gateway는 첫 stream에서 끝까지 2ms마다 답하고, Worker는 답하는 둘째 stream에 머문다(그래서 첫 stream을 끝낸 것은 막힌 loop다). 변형 L9 |
| Claude L2 | X10(쓰지 않을 갱신의 지우지 못한 key)에 test가 없다 | 고침 | `TestAnUnusedRenewalWhoseKeyCannotBeRemoved`. 변형 X10 |

### 스스로 찾아 고친 것

| 찾은 것 | 처리 |
|---|---|
| 설정 명령(`aeos-worker config …`)이 등록을 읽을 때 lock을 끝없이 기다렸다(B-M11과 같은 종류, 리뷰가 든 명령 밖) | 1분으로 묶었다. `TestWaitingForTheLockEnds`의 설정 명령 단언, 변형 C3 |
| `OutOfRange` 뒤 seq를 0으로 쓰려고 lock을 기다리는 동안 멈추면 `Run`이 `context canceled`를 오류로 돌려주었다(자기 점검 (마)) | 멈춘 것으로 nil. `TestStoppedWhileItStartsAgainFromZero`, 변형 C4 |
| 진전을 센 값이 다시 0이 되는 것을 test가 보지 않았다(변형 B3이 처음 생존) | `TestAnnouncementsAfterProgress`(둘은 바로 끝나고 셋째는 heartbeat에 답한다) |

### 자기 점검 (지시의 (가)–(사))

| 점검 | 본 것 | 결과 |
|---|---|---|
| (가) 늦은·되풀이된·순서가 바뀐 답 | heartbeat 15초에 16·22·29초 늦은 답, 같은 seq의 다른 말, 뒤 seq의 답이 먼저 오는 경우 | 앞 둘은 test. 순서가 바뀐 경우(지금 gateway는 하지 않는다): 뒤 seq의 답이 요청을 끝낸 것으로 보므로 늦게 온 `spent`는 무시되고, 같은 key로 다시 묻는 다음 요청이 다시 `spent`를 받아 버린다(한 번 더 도는 값). ADR-031 한계 19 |
| (나) 다른 철자 | state directory(link + `..`, 상대 경로, 끝 `/`, 없는 꼬리), gateway `--ca-dir`(link), key id(대문자·경로·숫자), pin | 경로는 `resolveDir`/`EvalSymlinks`. key id와 pin은 꼴 검사(소문자 hex)가 다른 철자를 거절한다. `TestResolveDir`, `TestUndeletableKeysAreKept` |
| (다) 기록의 field마다 망가짐과 역할 모순 | `keyStorage`·`keyId`·`pendingKeyId`·`retiredKeyId`·`staleKeyIds` 각각이 숫자·object·경로·없음, 두 역할, 중복 | 읽기는 거절(Worker는 끝남, `--replace`는 이름을 건짐), 쓰기는 `saveState`가 거절. settle·갱신·spent·drop은 새 id를 무작위로 만들고 버린 id만 stale에 넣으므로 모순을 만들지 않는다(코드로 확인) |
| (라) writer·reader의 모든 끼어듦 | Worker 쓰기 ↔ `trust-server`·`enroll`(두 순서), Worker 읽기 ↔ `--replace`, 다른 철자의 `trust-server`, rotate ↔ rotate·prepare(두 지점) | `TestStateWritersTakeTurns`, `TestReplacedWhileTheWorkerReads`, `TestAStateDirectorySpelledAnotherWay`, `TestRotationRemovesOnlyWhatItRead`. 사람이 lock 없이 고치는 것은 한계 12 |
| (마) 멈춤·끝냄을 막을 수 있는 기다림 | dirlock(Worker·명령·gateway), HTTP 등록(30초), key store 호출, 막힌 send, backoff, `OutOfRange` 뒤 쓰기 | key store 호출(OS keychain)은 끊을 수 없다: 한계 12. `OutOfRange` 뒤의 것은 위에서 고쳤다. 나머지는 ctx·timer로 끝난다 |
| (바) 진전 없는 재접속 | 갱신 지킴, 신뢰 바뀜, `worker.json` 바뀜, `OutOfRange`, 오류 | 앞 셋은 결정 11로 셋까지. `OutOfRange`와 오류는 원래 backoff |
| (사) ADR-031의 문장마다 바뀐 승인 문장 | 결정 1–11과 한계를 ADR-013·ADR-011·ADR-024의 문장과 대조 | "승인받는 것" 3·4·12에 더했다(A-M4 행) |

## 1차 독립 리뷰 (c51de80)

| reviewer | 도구·model | 본 범위 | 판정 | 보고 |
|---|---|---|---|---|
| Codex Part A | Codex CLI(사용자가 로그인한 그대로) | `de88c86..c51de80` 앞 절반(990b6e9 포함) | **FAIL**: high 2, medium 8, low 4 | coordinator의 scratchpad `P1-001D_codex_1a.md` |
| Codex Part B | Codex CLI | 같은 범위 뒤 절반 | **FAIL**: high 2, medium 7, low 4 | `P1-001D_codex_1b.md` |
| 새 문맥 Claude Code | Claude Code subagent(작성자의 문맥·결론 없음) | `de88c86..c51de80` 전체 | **FAIL**: medium 2, low 6 | `P1-001D_claude_1.md`, 재현 test `rv_skew_test.go`·`rv_overwrite_test.go`·`rv_r5_integration_test.go` |

ADR-027로 본 자리: `990b6e9`(Codex가 쓴 WIP를 바꾸지 않고 옮긴 것)의 첫 reviewer는 Claude Code다. Codex A·B는 그 범위에서 첫 reviewer가 아니다(같은 provider). 새 문맥 Claude는 그 범위를 보았으나 990b6e9가 원래 ref(`refs/backup/recovery-20261221/wip-P1-001D-1`, 45ba553)와 같은지 확인하지 못했다고 적었다. 나머지 범위는 Claude Code가 썼고 첫 reviewer는 Codex, 둘째는 새 문맥 Claude다. 2차 계획은 ADR-031 "리뷰 계획".

## 2차 독립 리뷰 (79927bd)

| reviewer | 도구·model | 본 범위 | 판정 | 보고 |
|---|---|---|---|---|
| Codex 2A | Codex CLI(사용자가 로그인한 그대로) | `a50a524..79927bd`(이전 리뷰 `c51de80`). `45ba553`과 `990b6e9`의 stable patch-id가 같음(`599c1f9c976036a181816917b5a3f91cf78a7193`)을 쟀다 | **FAIL**: high 1(N1), medium 4(M4·M8 남음, N2·N3), low 5(L2·L3 남음, N4·N5·N6) | coordinator의 scratchpad `P1-001D_codex_2a.md` |
| Codex 2B | Codex CLI | `a50a524..79927bd`의 Go package 여섯, `a8f1091` 뒤의 rework를 따로. sandbox 때문에 Go를 build·실행하지 못했다 | **FAIL**: high 1(H3), medium 7(M2·M3·M5·M6·M7은 일부만 닫힘, M8·M9 새로), low 3(L5·L6·L7) | `P1-001D_codex_2b.md` |
| 새 문맥 Claude Code | Claude Code subagent `claude-opus-5-5`(작성자의 문맥·결론 없음) | `c51de80..79927bd`와 `git diff a50a524 79927bd`. `990b6e9`의 첫 reviewer로 `git diff 605fe48 45ba553`과 `git diff 990b6e9^ 990b6e9`가 같음을 확인. `make check`·통합 test 등을 돌렸다 | **PASS**: low 2(N1·N2) | `P1-001D_claude_2.md` |

통과는 둘 다여야 하므로(Codex FAIL) 3차에서 고쳤다. 리뷰의 자리(ADR-027)는 ADR-031 "리뷰 기록과 계획"에 고쳐 적었다(A-M8: `076cebe..HEAD`는 `076cebe`를 빠뜨렸다). id 앞의 A·B는 Codex 2A·2B, Claude는 새 문맥 Claude Code의 것이다.

## 2차·1차 리뷰 표의 model (3차 리뷰 N11)

아래 "1차 독립 리뷰"와 "2차 독립 리뷰"의 Codex는 모두 `gpt-6.3-astra`(각 log의 9행), 새 문맥 Claude Code는 모두 `claude-opus-5-5`(각 보고의 끝)다.

## 결함마다의 처리 (2차 리뷰)

Worker가 자기 상태(`worker.json`, key 셋, pin 둘)를 스스로 바꾸게 된 데서 나온 결함은 하나씩 덧대지 않고 그 상태 기계를 줄여서 닫았다(ADR-031 "2차 독립 리뷰 뒤에 바뀐 설계"). "재현"은 고치기 전의 코드(`79927bd`를 `git archive`로 푼 사본, 아직 없던 상수 `helloSeq` 하나만 더함)에 새 test를 넣어 돌린 것이고, "변형"은 [mutations3.py](mutations3.py)가 고친 코드에서 그 조건만 되돌린 것이다(아래 "변형 검사 (3차)"). 틀린 지적은 없다고 판단했다.

| 지적 | 내용 | 처리 | 근거·test·재현·변형 |
|---|---|---|---|
| B-H3 | 거둔 gateway 인증서가 설정 channel에서 계속 믿긴다 | 고침 | 믿는 것이 바뀌면(승격·알림·거둠) stream·channel·follower를 닫고 새 channel로(`errTrustChanged`). `TestTrustChangeEndsTheChannel`(연결마다 두 인증서를 번갈아 내는 실제 TLS gRPC 서버, `MaxConnectionAge`의 GOAWAY 뒤 새 연결). 재현: [before-change-3-worker.txt](before-change-3-worker.txt) 두 경우 FAIL("call 15 of 72 came over the certificate trusted no more"). 변형 T1·T2 |
| A-N1 (high) | 탈취 대응 절차가 Worker를 탈취된 gateway에 붙여 둘 수 있다 | 고침 | heartbeat마다 `worker.json`을 읽어 바뀌었으면 다시 붙는다. runbook의 절차는 이것에 기대지 않는다: Worker를 멈추고, Control Plane 기계에서 직접 읽은 fingerprint로 `trust-server`, `status`로 확인, 다시 띄운다. `TestAQuietWorkerNoticesTrustServer`. 재현: [before-change-3-keys.txt](before-change-3-keys.txt) FAIL. 변형 H1 |
| B-M5, A-N2, Claude N2 | 다시 읽어 비교한 뒤 쓰기 전의 틈 | 고침 | state directory의 OS lock(unix `flock`, Windows `LockFileEx`) 아래에서 Worker·`trust-server`·`enroll`이 읽고 쓴다. `TestStateWritersTakeTurns`(세 경우, 앞선 쪽이 읽은 순간에 다른 쪽을 시작). 재현: [before-change-3-lock.txt](before-change-3-lock.txt) 셋 다 FAIL. 변형 L1·L2·L3 |
| B-M2 | 늦게 온 갱신이 새 pending key를 되풀이해 지운다 | 고침 | 답은 그 요청의 key로만: 다른 key의 인증서는 ack하고 버리며 pending key는 둔다. `TestRenewedCertificateThatDoesNotFitIsNotUsed/another key`. 변형 K1 |
| B-M3, A-N3 | 이미 인증서를 받은 pending key가 끝없이 거절된다 / rollback이 갱신을 영영 막는다 | 고침 | registry `RenewalSpent`(update가 기다리지 않는 같은 key, 다른 tenant에서 받은 key), gateway가 그 heartbeat의 `Ack.renewal_key_spent`로 말하고, Worker는 그 요청의 key일 때만 버린다. `TestTheAnswerSaysASpentKey`, `TestASpentKeyIsDropped`(다른 seq의 답은 무시), `TestASpentWordForAnotherKeyKeepsThePendingKey`, `TestRenewalRefusals`(다른 tenant의 key), `TestRenewalAcrossARollback`(값이 있는 채로 00012를 내렸다 올림: 잃은 갱신 인증서는 유효한 채 남고, 같은 key는 spent, 새 key는 발급). runbook "migration 00012 되돌리기". 변형 S1–S4, E1·E2 |
| B-M6 | 지우기에 실패한 key가 이름 없이 남는다 | 고침 | `staleKeyIds`에 남겨 stream이 열릴 때 다시 지운다. `enroll --replace`는 다 지우지 못하면 `KeysLeftError`(등록은 되었다고 말하고 0이 아닌 종료). 옛 기록의 key 항목은 하나씩 읽는다. 다른 등록의 key를 지우지 않는 보호는 그대로. `TestUndeletableKeysAreKept`(지우기가 실패하는 메모리 keychain, 네 경우). 변형 R1–R4 |
| B-M7, A-N6 | Worker의 Ack send가 침묵 기한을 넘어 막힌다 / 한계 11의 문장 | 고침 | 침묵 timer가 stream context를 따로 끊는다. `TestABlockedSendEndsTheStream`(흐름 제어 창 64 KiB, 받지 않는 실제 gRPC 서버). 재현: before-change-3-worker.txt FAIL(40초). 변형 B1. 한계 11은 코드가 하는 것으로 다시 썼다 |
| B-M8 | 손상된 pending key를 영영 지나갈 오류로 본다 | 고침 | 없음·PKCS#8 아님·ECDSA 아님·그 id의 key 아님은 잃은 것(버리고 새 key), 그 밖의 key store 오류는 지나갈 것(key를 두고 ack하지 않음). 쓰는 key는 fail-closed(Run이 끝난다). `TestALostPendingKey`(일곱 경우, 마지막은 둘 다 못 읽어 Run이 끝남). 변형 D1–D3 |
| B-M9 | 아무 첫 Ack나 옛 key 정리를 일으킨다 | 고침 | Hello의 seq(1)를 가리키는 Ack만 stream을 연다. `TestOnlyTheAnswerToTheHelloOpensTheStream`(다른 seq, seq 0, Ack 없음). 재현: before-change-3-keys.txt 세 경우 FAIL(옛 코드는 그 Ack로 stream을 연 것으로 보아 다시 붙지 않았다: test는 둘째 stream을 기다리다 실패한다). 변형 O1(같은 실패) |
| A-M4 | "승인받는 것"이 다 적히지 않았다 | 고침(문서) | ADR-031 "승인받는 것" 3: ADR-013의 문장(34·37·87·92·118–120·168·171·178·198·200–201·203)마다 바뀌는 것과 더할 문장, 겹치는 신뢰 기간을 사실대로(끊긴 Worker는 rotate 뒤에도 둘을 믿는다). 6–10에 proto field, lock, 검증 도구 |
| A-M8 | 리뷰 범위가 첫 Claude commit을 빠뜨린다 | 고침(문서) | ADR-031 "리뷰 기록과 계획"의 표(구현 범위 둘과 reviewer의 자리, 1·2차의 판정), 위 표, ACTIVE_TASKS `delivery.review` |
| A-L2 | 연결 인증서 단언이 거짓 통과할 수 있다 | 고침 | `TestWorkerRenewsAndFollowsTheGateway`가 `worker_sessions`의 인증서로 기다린다 |
| A-L3 | 변형 script가 승인 목록에 없다 / 0이 아닌 종료를 그대로 센다 | 고침 | ADR-031 "승인받는 것" 10(`mutations2.py`, `mutations3.py`). mutations3.py는 출력에 `--- FAIL`과 `_test.go:`가 둘 다 있고 시간 초과가 아닌 것을 KILLED로 세고 나머지는 OTHER(단언의 줄인지는 보지 않는다: panic의 stack이나 log 줄도 센다. 4·5차 리뷰 A-L3) |
| A-N4 | 탐지 설명과 선택의 근거가 지나치다 | 고침(문서) | 한계 4: reason `it is revoked`, 동시 stream이 반드시 `replaced`를 남기지는 않음(인증서 재판단이 epoch 비교보다 먼저), 발급이 아니라 활성화가 이긴다. "고른 것과 버린 것": 7일보다 긴 유한 상한도 수용 기준을 채운다 |
| A-N5 | 계약이 재전송과 옛 Ack에 대해 애매하다 | 고침(문서) | CONTRACTS: registry가 같은 update를 돌려주어도 같은 stream에서는 다시 보내지 않음, ack 규칙은 `resume_updates`에만, 옛 Ack는 무시 |
| B-L5 | rotate가 새로 준비된 인증서를 지울 수 있다 | 고침 | 지우기 전에 다시 읽어 같을 때만. `TestRotationRemovesOnlyWhatItRead`(읽은 순간에 다른 rotate와 prepare). 변형 G1 |
| B-L6 | 활성화 실패 test가 앞선 Recv를 버린다 | 고침 | 첫 Recv가 그 오류여야 한다 |
| B-L7 | rotate 실패 진단이 nil을 읽는다 | 고침 | 오류를 먼저 본다. 겹친 단언 하나를 뺐다 |
| Claude N1, A-N6 일부 | runbook이 옛 한계 번호를 든다 | 고침(문서) | runbook 19행 → 한계 5, 9행(refused의 까닭과 spent), 36행(되돌린 뒤 먼저 실패하는 것은 활성화) |

## 결함마다의 처리 (1차 리뷰)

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
| A-M5, Claude M2 | 탈취된 key의 "최대 7일"이 바뀐다 | 근거와 함께 열어 둠(사용자 결정) | 수용 기준은 "7일을 넘겨" 이어지는 것이고, 7일보다 긴 유한한 사슬 상한도 그것을 채운다. 구현한 판에는 상한이 없고, 상한을 둘지와 그 길이는 사용자가 고른다(3차 리뷰 A-N4로 고친 문장). ADR-031 한계 4(탐지에 대해 남는 것과 남지 않는 것), "승인받는 것" 4·5(사슬 총수명 상한은 대안). THREAT_MODEL T-07·T-26·위험 22 |
| A-M6 | runbook이 감사 기록에 없는 계보를 약속한다 | 고침 | 감사 target `worker:<id> certificate:<새> renews:<옛>` / `retires:<옛>`. `TestRenewal`이 두 target을 그대로 비교. 변형 R9 |
| A-M7, B-M6 | 다시 등록하면 pending·retired key가 남는다 | 고침 | `replacedKeys`. `TestReplaceRemovesTheKeysOfARenewal`. 변형 W11 |
| A-M8 | 리뷰 계획이 두 provider를 다루지 않는다 | 고침(문서) | ADR-031 "리뷰 계획", 위 "1차 독립 리뷰" |
| B-M4 | pin 저장 실패가 Worker를 고립시킨다 | 고침 | settle과 pin 기록이 실패하면 stream을 끝낸다(다음 stream에서 다시). `TestSettleThatCannotBeRecordedEndsTheStream`. 변형 W3 |
| B-M5, Claude L1 | 돌고 있는 Worker가 `trust-server`·`enroll --replace`를 덮는다 | 고침 | `session.change`가 쓰기 전에 다시 읽어 비교, 다르면 `errStateChanged`로 끝내고 다시 읽는다. `TestRunningWorkerKeepsWhatAnotherCommandWrote`. 변형 W4. 재현: before-change-2.txt의 `TestRVRunningWorkerUndoesTrustServer` FAIL |
| B-M7 | 받지 않는 Worker가 갱신 경로를 lease 넘게 붙잡는다 | 고침 | Connect write에 lease 둘의 deadline. `TestAWorkerThatTakesNothingLosesItsStream`(4000개×8 KiB를 받지 않는 client, session이 닫힌다). 변형 G4 |
| A-L1 | runbook의 운영자 인증서 flag | 고침 | `--gateway-tls-cert`/`--gateway-tls-key` |
| A-L2 | 통합 test의 연결 인증서 검사가 활성화 전에도 통과한다 | 고침 | `worker_sessions.cert_fingerprint`를 직접 읽는다(`renewalPlane.sessionCert`) |
| A-L3 | 변형 script가 한 worktree의 절대 경로에 묶이고 제자리를 고친다 | 고침 | [mutations2.py](mutations2.py): `git rev-parse`로 뿌리를 찾고 임시 사본에서 고친다. build되지 않는 변형은 BUILD로 따로 센다. 1차의 [mutations1.py.txt](mutations1.py.txt)(1차의 `mutations.py`, 6차에 이름만 바꿨다)는 역사 기록으로 남기고 다시 돌리지 않는다(절대 경로, 제자리 수정) |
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

## 명령과 결과 (4차)

코드는 `57b8850`, 돌린 tree는 그 위에 변형 script와 재현 출력만 더한 `fbbe5e2`(scratch의 깨끗한 detached worktree, 돌린 뒤 지웠다). 출력 파일의 줄 끝 공백은 지웠다.

| 명령 | tree | exit | 출력 | 결과 |
|---|---|---|---|---|
| `git fetch origin` 뒤 `mise exec -- make check` | `fbbe5e2` | 0 | [make-check-4.txt](make-check-4.txt) | Go vet·단위 test(`ok` 22줄, 서로 다른 package 21: `api`가 두 번 나오고 둘째는 cached. 4차 리뷰 A-N19. `internal/worker` 58.0초, `internal/dirlock` 3.1초)·lint·contract-check·web(9 file, 77 test) 통과 |
| `mise exec -- make contract-breaking` | `fbbe5e2` | 0 | [make-contract-breaking-4.txt](make-contract-breaking-4.txt) | `buf breaking --against origin/main` 통과, REST "No changes detected" |
| `GOOS=windows go vet ./internal/worker ./internal/dirlock ./internal/gateway`, 같은 것을 `GOOS=linux` | `fbbe5e2` | 0, 0 | — | build 확인만. Windows·Linux에서 돌리지 않았다 |
| `GOFLAGS='-count=1 -timeout=20m' AEOS_TEST_OWNER=p1-001d-2 mise exec -- make test-integration` | `fbbe5e2` | 0 | [make-test-integration-4.txt](make-test-integration-4.txt) | PostgreSQL 18.7, 22 package ok, FAIL 없음(`internal/controlplane` 72.0초, `internal/enrollment` 17.9초, `internal/worker` 57.1초). 끝난 뒤 `aeos.owner=p1-001d-2` container 0개 |
| `python3 context/evidence/P1-001D/mutations4.py unit` | `fbbe5e2` | 0 | [mutations4-unit.txt](mutations4-unit.txt) | 아래 |
| `AEOS_TEST_OWNER=p1-001d-2 python3 context/evidence/P1-001D/mutations4.py integ` | `fbbe5e2` | 0 | [mutations4-integ.txt](mutations4-integ.txt) | 아래 |
| 고치기 전 코드(`553bafb` 사본)에 새 test: requests_test.go 그대로, review3 test는 옛 API에 맞춘 사본([before-change-4-base_review3_test.go.txt](before-change-4-base_review3_test.go.txt): lock은 `syscall.Flock`으로 쥐고, 역할·이름 건지기는 함수를 직접 부른다) | `553bafb` | 1 | [before-change-4-worker.txt](before-change-4-worker.txt) | 아홉 test 모두 FAIL(시간 초과 panic 없음, 단언으로) |
| 같은 사본에 이 branch의 `identity_test.go`(옛 코드에 없는 `rotationRemoving` 경우만 뺌) | `553bafb` | 1 | [before-change-4-gateway.txt](before-change-4-gateway.txt) | FAIL("the others did not wait for the rotation") |
| `go test -count=3 ./internal/worker/ ./internal/gateway/ ./internal/dirlock/`(commit 전의 작업 tree, 흔들림 점검) | 작업 tree | 0 | — | 셋 다 ok. 그 전의 `-count=4`에서 `TestABlockedSendEndsTheStream`이 한 번 실패했다(heartbeat 20ms의 답하는 stream이 바쁜 host에서 40ms 침묵으로 끊김): heartbeat를 50ms로 늘렸다 |
| `git fetch origin` 뒤 `mise exec -- make docs-check`, `git diff --check a50a524...HEAD` | `2632cc1`(기록까지, 깨끗한 tree) | 0, 0 | [make-docs-check-4.txt](make-docs-check-4.txt) | validate_bundle PASS(30 policies, 30 trace rows, 30 acceptance cases; 20 NOT_RUN, 9 PARTIAL, 1 PASSED), test_pr_audit 60 tests OK. 공백 오류 없음 |

새 test 가운데 고치기 전의 코드에서 build되지 않거나 그 동작이 없어 재현으로 쓰지 않은 것: `TestResolveDir`(`resolveDir`가 없다), `TestStoppedWhileItStartsAgainFromZero`(`dirlock`이 없다), `TestAnUnusedRenewalWhoseKeyCannotBeRemoved`와 `TestAnnouncementsAfterProgress`(같은 사본에서 돌려 둘 다 통과했다: 빠진 test였지 옛 코드의 결함이 아니다), `TestRollbackAfterTheWorkerMoved`(옛 사본에서 돌리지 않았다: 그 경우를 다루는 registry 코드는 바뀌지 않았고 결함은 runbook에 있었다), `TestLock`(새 package). 이것들의 근거는 아래 변형이다.

## 변형 검사 (4차)

[mutations4.py](mutations4.py)는 [mutations3.py](mutations3.py)와 같은 틀이다(임시 사본, `--- FAIL`과 `_test.go:`가 있고 시간 초과가 아니면 KILLED: 단언의 줄인지는 보지 않는다, BUILD·OTHER·PATTERN은 따로). **단위 23건, 통합 1건 모두 검출. BUILD·OTHER·PATTERN·SURVIVED 없음**(마지막 실행). 그 전의 실행에서: Q2는 변형이 고친 동작과 같은 쪽을 건드려 생존했다(변형을 "spent일 때만 지운다"로 고쳐 검출), B3은 생존했다(test가 진전 뒤 다시 세는 것을 만들지 않았다: `TestAnnouncementsAfterProgress`를 더해 검출), E2·V3은 BUILD였다(쓰지 않는 변수: 컴파일되는 꼴로 고쳐 검출). 파일의 결과는 그 뒤 처음부터 다시 돌린 것이다.

| id | 변형 | 결과 (test) |
|---|---|---|
| Q1 | heartbeat마다 갱신 요청을 싣는다 | 검출 (`TestALateAnswerToTheRequestOut`) |
| Q2 | 답을 한 번보다 많이 받는다 | 검출 (`TestAnAnswerIsTakenOnce`) |
| P1 | state directory를 철자대로 정리한다(`filepath.Abs`) | 검출 (`TestAStateDirectorySpelledAnotherWay`, `TestResolveDir`) |
| C1 | lock 기다림이 ctx로 끝나지 않는다 | 검출 (`TestWaitingForTheLockEnds`) |
| C2 | 명령이 끝없이 기다린다 | 검출 (같은 test) |
| C3 | 설정 명령이 끝없이 기다린다 | 검출 (같은 test) |
| C4 | `OutOfRange` 뒤 멈추면 오류 | 검출 (`TestStoppedWhileItStartsAgainFromZero`) |
| R1 | 등록을 lock 없이 읽는다 | 검출 (`TestReplacedWhileTheWorkerReads`) |
| B1 | 바뀔 때마다 바로 다시 붙는다 | 검출 (`TestAnnouncementsThatComeAndGo`) |
| B2 | 기다림을 말하지 않는다 | 검출 (같은 test) |
| B3 | 진전이 세기를 되돌리지 않는다 | 검출 (`TestAnnouncementsAfterProgress`) |
| E1 | 해독 오류를 지나갈 것으로 | 검출 (`TestAKeychainThatCannotDecodeTheKey`) |
| E2 | hex 해독 오류를 지나갈 것으로 | 검출 (같은 test, hex) |
| S1 | 망가진 쓰는 key 이름이 다른 이름을 막는다 | 검출 (`TestUndeletableKeysAreKept`) |
| S2 | 모르는 store에서도 이름을 건진다 | 검출 (같은 test) |
| V1 | pending이 retired여도 된다 | 검출 (`TestState`) |
| V2 | stale이 retired여도 된다 | 검출 (같은 test) |
| V3 | stale에 두 번 | 검출 (같은 test) |
| V4 | `saveState`가 검사하지 않는다 | 검출 (같은 test) |
| X10 | 쓰지 않을 갱신의 지우지 못한 key를 잊는다 | 검출 (`TestAnUnusedRenewalWhoseKeyCannotBeRemoved`) |
| G1 | gateway 인증서 작업이 하나씩 돌지 않는다 | 검출 (`TestRotationRemovesOnlyWhatItRead`) |
| L8 | 신뢰가 바뀐 뒤 다시 붙지 않고 기다린다 | 검출 (`TestTrustChangeEndsTheChannel`: 옛 단언만으로는 통과한다) |
| L9 | 답이 침묵 timer를 되돌리지 않는다 | 검출 (`TestABlockedSendEndsTheStream`: 옛 단언만으로는 통과한다) |
| RB1 | 활성화가 연결 없이도 다른 인증서를 은퇴시킨다(통합) | 검출 (`TestRollbackAfterTheWorkerMoved`) |

## 명령과 결과 (3차)

코드는 `1a0e39a`(그 위의 commit은 문서·증거뿐이다). 출력 파일의 줄 끝 공백은 지웠다.

| 명령 | 코드의 commit | exit | 출력 | 결과 |
|---|---|---|---|---|
| `git fetch origin` 뒤 `mise exec -- make check` | `1a0e39a`(깨끗한 tree) | 0 | [make-check-3.txt](make-check-3.txt) | Go vet·단위 test(`ok` 21줄, 서로 다른 package 20: `api`가 두 번. 5차 리뷰 A-N19. `internal/worker` 39.6초)·lint·contract-check·web(9 file, 77 test) 통과 |
| `mise exec -- make contract-breaking` | `1a0e39a` | 0 | [make-contract-breaking-3.txt](make-contract-breaking-3.txt) | `buf breaking --against origin/main` 통과(proto는 더하기만, `Ack.renewal_key_spent`도), REST "No changes detected" |
| `GOFLAGS='-count=1 -timeout=20m' AEOS_TEST_OWNER=p1-001d-2 mise exec -- make test-integration` | `1a0e39a` | 0 | [make-test-integration-3.txt](make-test-integration-3.txt) | PostgreSQL 18.7, 21 package ok, FAIL 없음(`internal/controlplane` 70.5초, `internal/enrollment` 13.7초, `internal/worker` 32.3초), 559초. `aeos.owner=p1-001d-2` container 0개 남음 |
| `GOOS=windows go vet ./internal/worker`, `GOOS=linux go vet ./internal/worker` | 작업 tree(= `595aaa0`의 lock 코드) | 0 | — | Windows·Linux build 확인만. Windows에서 돌리지 않았다 |
| 고치기 전 코드(`79927bd` 사본 + `helloSeq`)에 새 test: `TestABlockedSendEndsTheStream`, `TestTrustChangeEndsTheChannel` | `79927bd` | 1 | [before-change-3-worker.txt](before-change-3-worker.txt) | 둘 다 FAIL |
| 같은 사본에 `TestStateWritersTakeTurns` | `79927bd` | 1 | [before-change-3-lock.txt](before-change-3-lock.txt) | 세 경우 FAIL |
| 같은 사본에 `TestOnlyTheAnswerToTheHelloOpensTheStream`, `TestAQuietWorkerNoticesTrustServer` | `79927bd` | 1 | [before-change-3-keys.txt](before-change-3-keys.txt) | 둘 다 FAIL |
| `python3 context/evidence/P1-001D/mutations3.py unit`, 그 뒤 `unit S3` | `1a0e39a` 전의 작업 tree(사본) / `1a0e39a` | 0 | [mutations3-unit.txt](mutations3-unit.txt), [mutations3-unit-S3.txt](mutations3-unit-S3.txt) | 아래 |
| `AEOS_TEST_OWNER=p1-001d-2 python3 context/evidence/P1-001D/mutations3.py integ` | `1a0e39a` | 0 | [mutations3-integ.txt](mutations3-integ.txt) | 아래 |
| `git fetch origin` 뒤 `mise exec -- make docs-check` | `4a03aff`(기록까지, 깨끗한 tree) | 0 | [make-docs-check-3.txt](make-docs-check-3.txt) | validate_bundle PASS(30 policies, 30 trace rows, 30 acceptance cases; 20 NOT_RUN, 9 PARTIAL, 1 PASSED), test_pr_audit 60 tests OK(`pr-audit:` 줄은 test가 일부러 넣은 실패 입력의 출력) |
| `git diff --check agent/P1-004B-2...HEAD` | `4a03aff` | 0 | — | 공백 오류 없음 |

나머지 새 test(spent, 잃은 key, 지우지 못한 key, rotate, rollback)는 고치기 전의 코드에 없는 API(`Ack.renewal_key_spent`, `StaleKeyIDs`, `KeysLeftError`, `rotationRead`, `migrations.DownTo`)를 써서 build되지 않는다. 그 근거는 고친 조건을 되돌리는 변형이다.

## 변형 검사 (3차)

[mutations3.py](mutations3.py)는 저장소의 임시 사본에 변형 하나씩 넣고 그 test를 돌린다(저장소 파일은 고치지 않는다). 판정은 출력으로 한다: KILLED는 `--- FAIL`과 `_test.go:`가 있고 시간 초과가 아닌 것(그 줄이 단언에서 났는지는 보지 않는다: 5차 리뷰 A-L3), build되지 않으면 BUILD, 그 밖의 0이 아닌 종료는 OTHER(어느 것도 검출로 세지 않는다).

**단위 21건 모두 검출, 통합 2건 모두 검출. BUILD·OTHER·PATTERN 없음.** S3은 첫 실행(mutations3-unit.txt)에서 생존했다: spent의 답이 올 때 Worker가 다른 key를 기다리는 경우를 test가 만들지 않았다. `TestASpentWordForAnotherKeyKeepsThePendingKey`를 더하고 S3만 다시 돌려 검출되었다(mutations3-unit-S3.txt). D3은 첫 실행 전에 `TestALostPendingKey`에 "another key" 경우를 더한 뒤 돌렸다. O1과 B1은 Worker가 다시 붙지 않아 test가 기다리던 것(둘째 stream, 침묵의 log)을 보지 못한 단언(`waitFor`의 `t.Fatalf`)으로 실패한다: 시간 초과(panic)가 아니다.

| id | 변형 | 결과 (test) |
|---|---|---|
| T1 | 승격해도 channel을 둔다 | 검출 (`TestTrustChangeEndsTheChannel`) |
| T2 | 알림·거둠에 channel을 둔다 | 검출 (같은 test) |
| L1 | 돌고 있는 Worker가 lock 없이 쓴다 | 검출 (`TestStateWritersTakeTurns`) |
| L2 | `trust-server`가 lock 없이 쓴다 | 검출 (같은 test) |
| L3 | `enroll`이 lock 없이 쓴다 | 검출 (같은 test) |
| H1 | heartbeat가 `worker.json`을 읽지 않는다 | 검출 (`TestAQuietWorkerNoticesTrustServer`) |
| K1 | 다른 key의 인증서가 pending key를 버린다 | 검출 (`TestRenewedCertificateThatDoesNotFitIsNotUsed`) |
| S1 | Worker가 spent를 듣지 않는다 | 검출 (`TestASpentKeyIsDropped`) |
| S2 | 다른 message의 답의 spent도 듣는다 | 검출 (같은 test) |
| S3 | spent가 아무 pending key나 버린다 | 첫 실행 생존 → test를 더해 검출 (`TestASpentWordForAnotherKeyKeepsThePendingKey`) |
| S4 | gateway가 spent를 말하지 않는다 | 검출 (`TestTheAnswerSaysASpentKey`) |
| D1 | 손상된 pending key를 지나갈 오류로 | 검출 (`TestALostPendingKey`) |
| D2 | 모든 key store 오류를 잃은 것으로 | 검출 (같은 test) |
| D3 | 그 id가 아닌 key를 쓴다 | 검출 (같은 test) |
| R1 | 지우지 못한 key를 잊는다 | 검출 (`TestUndeletableKeysAreKept`) |
| R2 | 남은 key를 다시 지우지 않는다 | 검출 (같은 test) |
| R3 | `enroll --replace`가 남은 key를 말하지 않는다 | 검출 (같은 test) |
| R4 | 꼴이 틀린 항목 하나가 모든 key의 삭제를 막는다 | 검출 (같은 test) |
| O1 | 아무 첫 Ack나 stream을 연다 | 검출 (`TestOnlyTheAnswerToTheHelloOpensTheStream`) |
| B1 | 침묵 timer가 stream을 끊지 않는다 | 검출 (`TestABlockedSendEndsTheStream`) |
| G1 | rotate가 준비된 것이면 무엇이든 지운다 | 검출 (`TestRotationRemovesOnlyWhatItRead`) |
| E1 | 인증서를 받은 key를 refused로 | 검출 (`TestRenewal`, `TestRenewalGivenAndNotUsed`, `TestRenewalRefusals`, `TestRenewalAcrossARollback`) |
| E2 | 다른 tenant의 key를 refused로 | 검출 (`TestRenewalRefusals`) |

## 명령과 결과 (2차)

출력 파일의 줄 끝 공백은 `git diff --check`에 맞추어 지웠다. 호스트 부하가 높았다(다른 agent의 test가 같은 때 돌았다). 시간은 그 조건의 값이다.

| 명령 | 코드의 commit | exit | 출력 | 결과 |
|---|---|---|---|---|
| `git fetch origin` 뒤 `mise exec -- make check` | `3e5d3be` | 0 | [make-check-2.txt](make-check-2.txt) | Go vet·단위 test(`ok` 21줄, 서로 다른 package 20: `api`가 두 번. 5차 리뷰 A-N19)·lint·contract-check·web(9 file, 77 test) 통과 |
| `mise exec -- make contract-breaking` | `3e5d3be` | 0 | [make-contract-breaking-2.txt](make-contract-breaking-2.txt) | `buf breaking --against origin/main` 통과(proto는 main에 대해 더하기만), REST "No changes detected" |
| `GOFLAGS='-count=1 -timeout=20m' AEOS_TEST_OWNER=p1-001d-2 mise exec -- make test-integration` | `87e0f61`(코드는 `9324aab`와 같다) | 0 | 남기지 않음(아래 줄이 마지막 코드의 것) | 21 package ok, FAIL 없음, 10분 22초 |
| 같은 명령 | `3e5d3be` | 0 | [make-test-integration-2.txt](make-test-integration-2.txt) | PostgreSQL 18.7, 21 package ok, FAIL 없음(`internal/controlplane` 77.1초, `internal/enrollment` 29.6초, `internal/worker` 23.0초), 670초. container는 script가 지웠다(`aeos.owner=p1-001d-2` label 0개) |
| 리뷰 재현 test 둘을 `a8f1091` 사본에서 `go test -run TestRV ./internal/worker/` | `a8f1091` | 1 | [before-change-2.txt](before-change-2.txt) | 둘 다 FAIL(바뀌기 전의 결함이 재현된다) |
| `python3 context/evidence/P1-001D/mutations2.py unit` / `integ` | `9324aab`의 tree(사본) | 0 | mutations2-*.txt | 아래 |
| `mise exec -- make docs-check` | `c33e80e` | 0 | [make-docs-check-2.txt](make-docs-check-2.txt) | validate_bundle PASS(30 policies, 30 trace rows, 30 acceptance cases; 20 NOT_RUN, 9 PARTIAL, 1 PASSED), test_pr_audit 60 tests OK(`pr-audit:` 줄은 test가 일부러 넣은 실패 입력의 출력) |
| `git diff --check agent/P1-004B-2...HEAD` | `c33e80e` → `214c66c` | 2 → 0 | — | 처음에는 변형 출력 파일 셋의 끝 빈 줄에 걸렸다. 파일 끝의 빈 줄만 지웠다(내용은 그대로). 다시 돌린 결과는 `214c66c`에서 exit 0 |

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

1차(`c51de80`까지)의 명령 출력과 변형은 이 디렉터리에 그대로 있다: [make-check.txt](make-check.txt), [make-contract-breaking.txt](make-contract-breaking.txt), [make-test-integration-1-fail.txt](make-test-integration-1-fail.txt), [make-test-integration.txt](make-test-integration.txt), [make-docs-check.txt](make-docs-check.txt), [before-change.txt](before-change.txt), [mutations-unit.txt](mutations-unit.txt), [mutations-integration.txt](mutations-integration.txt)(29건 중 28 검출, R5 생존). 2차의 출력은 이름에 `-2`를 붙였다. 1차의 [mutations1.py.txt](mutations1.py.txt)(1차의 `mutations.py`, 6차에 이름만 바꿨다)는 다시 돌리지 않는다.

## 열린 것

- 지금(7차 수정 때): branch는 push되어 있고 PR #38이 main을 향해 열려 있다. 6차 수정은 리뷰를 받았다(위 "6차 독립 리뷰": Codex A·B FAIL, 새 문맥 Claude PASS 둘, `28d2295`의 CI 실패). 7차 수정의 commit은 이 세션이 push하지 않았다. 남은 것: 7차 수정에 대한 독립 리뷰(Codex와 새 문맥 Claude Code), 최신 commit의 CI, 명시 승인(ADR-031 "승인받는 것" 1–13), merge. `990b6e9`의 둘째 reviewer 자리는 6차에 채워졌다(PASS).
- 예전부터 있는 것(5차 리뷰 B 4절): 상대 경로와 논리적 `PWD`로, 설정 directory 분리 검사(`configsync.New`의 `filepath.Abs`)와 직접 여는 파일이 다른 directory를 볼 수 있다. main에도 있고 이 task가 바꾸지 않았다. ADR-015의 분리 보장에 걸린다: "제안(승인 전)" task 감.
- 사용자가 고를 것: 갱신의 끝(상한 없음 / 7일보다 긴 사슬 총수명 상한), ADR-013·ADR-011·ADR-024 문장의 변경, rollback 뒤 남는 부모 인증서의 정리.
- 남은 경쟁: 명령이 lock을 얻은 뒤 그 경로의 directory를 옮기거나 link를 바꾸는 것(ADR-031 한계 18, 닫는 길 `openat`은 "제안(승인 전)").
- test가 없는 것: 실제 OS keychain이 해독 오류를 내는 경우(그 오류형은 메모리 keychain으로 넣었다), Windows의 `LockFileEx`와 Windows의 경로 철자(build와 `GOOS=windows go vet`만), Linux에서의 실행(`GOOS=linux go vet`만), 사람이 lock 없이 `worker.json`을 고치는 경우(한계 12), 멈춘 key store 호출(끊을 수 없다, 한계 12), `ca rotate`의 철자(`serve`의 입구는 6차에 test가 생겼다: B-L17).
- 6차에 부하에서 한 번씩 실패한 단위 test 둘(`TestASpentKeyIsDropped`의 한 경우, `TestReplacedKeyGoesOnlyAfterTheAnswer`)은 7차에 M17과 같은 꼴(한 번만, 어느 stream에서든)로 보고 고쳤다(위 "결함마다의 처리 (6차 리뷰)"). 남은 부하 흔들림: package 전체를 `GOMAXPROCS=1`로 여섯 개 동시에(load 약 44) 돌릴 때 `internal/worker`의 설정 동기화 test가 다섯 번 실패했다([stress-7.txt](stress-7.txt)). 셋(pkg-stress-1·2·6, `TestRunPublishesWhatWasChanged`)은 같은 실행의 `gateway.holdWrites` DATA RACE와 함께였고 그 race는 `fb4dde5`가 고쳤다(고친 뒤 같은 부하로 다시 돌려 보지는 않았다). 나머지 둘은 race 보고가 없고 원인을 밝히지 못했다: pkg-stress-3의 `TestRunFollowsAgainAfterReconnecting`("fetched 3 times for two revisions", `config_test.go:489`), pkg-stress-4의 `TestRunPublishesWhatWasChanged`("timed out waiting for the desktop to get the change", `config_test.go:402`). CI에서 실패한 적은 없다. 고치지 않았다(7차 리뷰 A-N29).
- 7차 리뷰 B의 low 다섯(후속. Codex 7B는 PASS였고, 8차는 code를 바꾸지 않았다: 바꾸면 code 리뷰가 다시 필요하다):
  - B-L21: `TestRenewedCertificateIsTakenUp`의 test gateway는 replay를 stream이 열릴 때 정하고, heartbeat 처리는 갱신이 이미 있으면(`renewed.Load() != nil`) 아무것도 하지 않는다. 앞 stream의 handler가 서명하고 저장하는 것이 다음 stream의 replay 판단 뒤에 오면 그 갱신은 지금 stream에 가지 않고, 지금 stream은 답을 계속 받으므로 다시 열리지 않아 test가 시간 초과로 실패할 수 있다(reviewer가 사본에서 그 순서를 잡아 재현했다). `Load`·서명·`Store`가 따로여서 겹친 handler가 한 번만 발급한다는 보장도 없다. 제품의 registry는 session 단위로 직렬화하고 교환 때 남은 update를 읽는다(reviewer: 새 제품 결함 없음). 8차는 그 줄을 읽어 확인했고 재현은 돌리지 않았다. 닫는 길: fixture의 발급을 직렬화하고 뒤의 CSR 처리에서 남은 갱신을 다시 보내기, 재접속의 replay 판단 직후의 발급을 test로.
  - B-L22: **7차가 단언의 민감도를 낮췄다.** `firstKeyOnly`(`keys_test.go`)는 재전송을 받치려고 첫 key의 요청마다 `spent`를 답한다. 그래서 Worker가 seq가 맞는 첫 답을 무시하고 뒤의 답으로 회복해도 통과한다: reviewer의 변형(`spent && seq != 2`)이 `28d2295`에서는 실패하고 `f536bf2`에서는 통과했다. 모든 `spent`를 무시하는 변형은 아직 잡는다. 또 214·470행의 기다림은 gateway가 답을 보내기 전의 요청 수를 세므로, Worker가 유효한 답을 받기 전에 test가 Worker를 멈출 수 있다(reviewer가 첫 답을 끊고 둘째를 늦춰 재현). 닫는 길: 끊기지 않은 첫 답의 경우를 따로 두고(다음 CSR이 다른 key인지), 재접속의 경우는 pending/stale key의 바뀜을 기다리기.
  - B-L23: **7차가 단언의 민감도를 낮췄다.** `TestRenewedCertificateThatDoesNotFitIsNotUsed`의 `len(hellos) == 1`을 stream마다의 인증서 비교와 성공 log의 부재로 바꾸어, 맞지 않는 갱신을 거절한 뒤 건강한 stream이 그대로 도는지를 더 보지 않는다: 지키지 않은 update를 ack한 뒤 쓸데없이 다시 붙는 변형이 `28d2295`에서는 실패하고 `f536bf2`에서는 통과했다. 그 ack가 빠지는 것은 (전부터) 잡지 않는다. 닫는 길: 끊기지 않는 stream에서 update의 ack와 그 뒤의 CSR이 같은 stream에 오는지 보는 경우를 따로 두고, 끊김을 허용하는 경우는 그대로 두기.
  - B-L24: `TestRenewedCertificateIsTakenUp`의 ack 관찰은 여전히 시간에 기댄다. 간격을 400ms로 늘려 확률을 줄였을 뿐, Worker를 멈추고 기록을 읽기 전에 gateway가 ack를 받은 것을 기다리지 않는다(reviewer: 갱신을 보낸 뒤 gateway의 다음 receive를 520ms 늦추면 두 subtest가 "the renewed certificate was not acknowledged"로 실패). 처음의 nil panic(M17)과는 다른 것이다. 닫는 길: gateway 쪽의 ack 사건으로 동기화하고, 끊긴 ack와 `Hello.last_control_seq`로의 회복은 따로.
  - B-L25: gateway의 deadline test(`live_test.go`)는 handler가 돌아온 뒤 write 수만 비교하고, `TestDeadlinesWhileTheHandlerRuns`는 controller를 직접 만들어 handler의 연결과 설정 RPC의 기한을 거치지 않는다. 설정 RPC의 기한 적용을 지우는 변형과 Connect의 controller를 요청 context에서 빼는 변형이 두 test를 통과한다(reviewer). 느린 reader를 보는 다른 gateway test(`updates_test.go`, `config_test.go`)가 있어 심각도는 낮다. 닫는 길: 돌고 있는 method의 context에서 두 helper를 거치고, Connect의 write deadline과 설정 RPC의 처음·다시 둔 read/write deadline을 단언하고, 돌아온 뒤 두 수를 보기.
- 시간에 기대는 test 가운데 이번에 바꾸지 않은 것: `TestWaitingForTheLockEnds`의 기다림, trust test의 1.5초, identity test의 300ms 창(`TestRotationRemovesOnlyWhatItRead`, `TestAServerReadsTheCertificatesOfOneMoment`, `TestServeWaitsForTheCertificateCommands`: 기다리지 않는 쪽은 그 안에 끝나므로 바쁜 host에서는 놓칠 수 있다. 거짓 실패가 아니라 거짓 통과 쪽이다).
- 실제 Keychain·Secret Service에서의 갱신, Linux binary, 두 PC·NAT(AT-004는 `PARTIAL` 그대로), 실제 시계로 7일.
