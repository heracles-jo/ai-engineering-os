# P1-001D 검증 · 2026-12-22

Claude Code, branch `agent/P1-001D-2`, worktree `.claude/worktrees/P1-001D-2`, base `agent/P1-004B-2`(`de88c86`, PR #30에 의존한다). 결정은 [ADR-031](../../../docs/adr/ADR-031.md)(제안). **아래는 모두 구현한 세션이 돌린 것이다. 독립 리뷰가 아니다.** 독립 리뷰(Codex CLI, 새 문맥 reviewer)는 아직이다.

## 명령과 결과

출력 파일의 줄 끝 공백은 `git diff --check`에 맞추어 지웠다. 호스트 부하가 높았다(다른 agent의 test가 같은 때 돌았다). 시간은 그 조건의 값이다.

| 명령 | 코드의 commit | exit | 출력 | 결과 |
|---|---|---|---|---|
| `git fetch origin` 뒤 `mise exec -- make check` | `0f5094f` | 0 | [make-check.txt](make-check.txt) | Go vet·단위 test·lint·contract-check·web 모두 통과 |
| `mise exec -- make contract-breaking` | `0f5094f` | 0 | [make-contract-breaking.txt](make-contract-breaking.txt) | `buf breaking --against origin/main` 통과(proto는 더하기만), REST "No changes detected" |
| `GOFLAGS='-count=1 -timeout=20m' AEOS_TEST_OWNER=p1-001d-2 mise exec -- make test-integration` (1회) | `0f5094f` | 2 | [make-test-integration-1-fail.txt](make-test-integration-1-fail.txt) | **실패**: `TestRolesAndTablesAreHardened` "tables in public: got 22 rows, want 21". 결함(새 표를 점검 목록에 넣지 않았다)이고 시간 초과가 아니다. `4622abe`에서 고쳤다 |
| 같은 명령 (2회) | `4622abe` | 0 | [make-test-integration.txt](make-test-integration.txt) | PostgreSQL 18.7, 21 package ok, FAIL 없음(`internal/controlplane` 87.6초, `internal/enrollment` 33.9초, `internal/tenant` 13.5초). container는 script가 지웠다(`aeos.owner=p1-001d-2` label 0개) |
| `mise exec -- make docs-check` | `c532972` | 0 | [make-docs-check.txt](make-docs-check.txt) | validate_bundle PASS(30 정책·30 trace·30 수용 사례, 20 NOT_RUN·9 PARTIAL·1 PASSED), test_pr_audit 60 tests OK |
| `git diff --check agent/P1-004B-2...HEAD` | `c532972` → 이 기록의 commit | 2 → 0 | — | 처음에는 이 디렉터리의 출력 파일(make-check.txt의 next build 줄 끝 공백, 두 변형 기록의 끝 빈 줄)에 걸렸다. 출력 파일의 줄 끝 공백과 끝 빈 줄만 지웠다(내용은 그대로). 다시 돌린 결과는 이 기록의 commit에서 exit 0 |

그 전에 돌린 것(출력은 이 세션의 scratchpad에만 있어 여기에 옮기지 않았다): 새 test만 고른 `scripts/test-integration.sh -run ...` 네 번(`TestRenewal`, `TestUpdatesReplayAfterTheAck`, `TestRenewalRefusals`, `TestDatabaseGuardsControlUpdates`, `TestUpDownUp`, `TestWorkerRenewsAndFollowsTheGateway` 47.8초, `TestUpdatesReplayOverTheStream`: 셋째 실행에서 test의 Idempotency-Key가 짧아 실패, 고친 뒤 9.4초 통과). registry test 셋을 같은 DB에 세 번 되풀이해 모두 통과(8.4초, 11.0초, 11.4초).

## 새 test가 무엇을 보나 (수용 기준과의 대응)

| 수용 기준 | test |
|---|---|
| 재접속 replay (ack 기준) | `TestUpdatesReplayAfterTheAck`(registry, 실제 PostgreSQL), `TestUpdatesReplayOverTheStream`(실제 gRPC stream: ack되지 않은 것의 재전송, 보내지 않은 seq의 ack는 `InvalidArgument`, 갱신 인증서를 지키기 전에 끊기면 다음 stream에서 그것만 다시, 1 다음에는 2만, resume 없는 Worker에게는 없음, 앞선 seq는 `OutOfRange`), `TestUpdatesFollowTheHello`·`TestNoUpdatesWithoutResume`·`TestExchangeErrors`(gateway), `TestOutOfRangeStartsFromZero`·`TestKeepIsOnce`(Worker) |
| 갱신: 7일을 넘김 | `TestWorkerRenewsAndFollowsTheGateway`: 실제 DB·gateway·Worker library, 인증서 수명 15초(`Authority.WithLifetime`)로 수명의 세 배 넘게 같은 Worker가 갱신을 거듭하며 연결 유지, key 넷 이상. `TestRenewalWaitsForTheWindow`: Worker의 시계를 주입해 7일 인증서의 4일째에는 묻지 않고 5일째에 묻는다. `TestRenewal`: 인증서 행을 5일 앞당겨 registry가 창 안에서만 발급 |
| 갱신: 새 key | `TestRenewalWaitsForTheWindow`(지금 key가 아닌 새 key, 재시작해도 같은 key), `TestRenewal`(지금 key의 CSR은 거절) |
| 갱신: 옛 인증서의 처리 | `TestRenewal`(새 인증서로 처음 열 때 옛 것 폐기와 감사), `TestRenewedCertificateIsTakenUp`(Worker가 옛 key·인증서를 지운다), `TestWorkerRenewsAndFollowsTheGateway`(첫 인증서는 거절, 옛 key 파일 없음) |
| 갱신: revoke된 Worker | `TestRenewalRefusals`, `TestUpdatesReplayOverTheStream`(폐기·retired 인증서는 `Unauthenticated`), `TestDatabaseGuardsControlUpdates` |
| 갱신 중 끊김 | `TestUpdatesReplayOverTheStream`("The stream breaks before the Worker keeps it"), `TestRenewalRefusals`(잃은 갱신의 교체), `TestRenewalWaitsForTheWindow`(재시작 뒤 같은 key) |
| 맞지 않는 인증서 | `TestRenewedCertificateThatDoesNotFitIsNotUsed`(다른 key, 다른 이름, 더 짧음, 인증서 아님) |
| gateway fingerprint 전달 | `TestPins`(연결의 pin이 `current`가 아니면 버림, system root Worker는 무시), `TestWorkerFollowsAnAnnouncedRotation`(실제 rotation, 알려지지 않은 Worker는 따르지 않음), `TestPreparedRotation`, `TestNewRefusesANextPinWithoutAPin`, `TestWorkerRenewsAndFollowsTheGateway`(준비된 인증서로의 rotation을 실제 Worker가 따름), `cmd/controlplane`의 `gateway prepare`·`rotate` |
| DB | `TestDatabaseGuardsControlUpdates`(RLS, 권한, CHECK), `TestRolesAndTablesAreHardened`, `TestUpDownUp` |

**바뀌기 전의 코드에서**: 새 test 파일 넷을 base `de88c86`의 tree에 넣으면 build되지 않는다(`undefined: Exchange`, `undefined: workerv1.ControlUpdate`): [before-change.txt](before-change.txt) (`go vet -tags integration`, exit 1). test가 그 동작 없이는 통과할 수 없다는 근거는 아래 변형이다.

**7일은 실제 시계로 기다리지 않았다.** DB의 `now()`는 옮길 수 없다(ADR-031 결정 7, 한계 7).

## 변형 검사

[mutations.py](mutations.py)가 한 번에 하나씩 source를 바꾸고 해당 test를 돌리고 되돌린다. 결과: [mutations-unit.txt](mutations-unit.txt), [mutations-integration.txt](mutations-integration.txt)(PostgreSQL 18.7, `aeos.owner=p1-001d-2` label의 일회용 container). **29건 가운데 28건 검출, 1건 생존.**

- 첫 실행에서 W1·W11(Worker), R2(registry)는 변형이 build되지 않아 "검출"로 잘못 셌다. 컴파일되는 꼴로 바꿔 다시 돌렸고 셋 다 test 실패로 검출되었다(각 파일의 rerun 절).
- R1의 첫 실행에서 `TestRenewal`이 변형과 상관없는 까닭(같은 초에 발급된 두 인증서의 NotAfter 비교)으로도 실패하는 것이 드러나 test를 고쳤다(`0f5094f`). 고친 뒤 R1은 `TestUpdatesReplayAfterTheAck`로 검출된다.
- **생존 R5** (Exchange의 잠금 query에서 `w.status = 'active' AND c.revoked_at IS NULL`을 뺌): 그래도 폐기된 Worker의 Exchange는 거절된다. DB가 같은 것을 막기 때문이다: `SELECT … FOR UPDATE OF w`는 `workers_update` 정책(USING `status = 'active'`, migration 00004)을 따르므로 폐기된 Worker의 행을 잠글 수 없고, `worker_sessions`의 정책(00005)은 폐기되지 않은 인증서를 요구한다. Go의 조건은 그 위의 이중 방어다. 이 판정은 정책을 읽은 것이고, DB 정책까지 함께 빼는 변형은 돌리지 않았다.

| id | 변형 | 결과 |
|---|---|---|
| G1–G4 | gateway: 아무 ack나 받음, 이미 보낸 update를 다시 보냄, resume 없이 보냄, ErrCursor를 Unavailable로 | 모두 검출 |
| W1–W12 | Worker: 다른 key·다른 이름·더 짧은 인증서를 씀, 연결하지 않은 인증서의 pin을 믿음, system root Worker가 pin을 씀, next pin을 TLS에서 받지 않음, 창 전에 물음, 매번 새 key, OutOfRange에 되돌리지 않음, 지킨 update를 다시 지킴, 옛 key를 지우지 않음, trust-server가 next를 남김 | 모두 검출 |
| P1 | `RenewalDue`가 늘 참 | 검출 |
| R1–R10 | registry: ack된 것을 지우지 않음, 창 밖에서 발급, 처음 쓰일 때 옛 것을 폐기하지 않음, 앞선 cursor를 받음, 폐기된 Worker를 거절하지 않음(**생존**), 잃은 갱신을 교체하지 않음, backlog 상한 없음, 옛 pin을 지우지 않음, 지금 key를 pending으로, epoch를 보지 않음 | 9 검출, 1 생존 |
| D1–D2 | migration: RLS가 아무 인증서나 통과, 두 종류를 함께 담는 행 | 모두 검출 |

## 열린 것

- 독립 리뷰 둘, push, PR, CI, 명시 승인(ADR-031 "승인받는 것").
- 실제 Keychain·Secret Service에서의 갱신, Linux binary, 두 PC·NAT(AT-004는 `PARTIAL` 그대로).
