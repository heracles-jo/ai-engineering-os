# P1-004B 검증 · 2026-12-21

Codex, agent/P1-004B-1, .claude/worktrees/P1-004B-1. #24 위에서 [ADR-024](../../../docs/adr/ADR-024.md)를 적용했다. AT-019와 AT-024는 PARTIAL이다. P3 판단·평가 연결과 provider 전송 통제는 확인하지 않았다.

## 검증 범위

- `mise exec -- scripts/test-integration.sh -run 'TestDatabaseGuardsWorkers|TestRolesAndTablesAreHardened|TestOppositeTenantSwitches|TestAFetchThatFailsIsTriedAgain|TestTraceBoundary|TestAudit|TestUpDownUp|TestWorkerConnectsThroughTheGateway'` 통과. 격리한 PostgreSQL 18.7에서 기존 감사 행 이관, 동시 추가·양방향 tenant 전환, RLS와 앱 권한, 행 변경 후 내보내기 거부, 등록 API와 실제 Worker stream의 trace를 검사했다. 오류·요청 fixture가 span과 로그로 유출되는지도 확인했다.
- 처음에는 Worker 재연결 때 첫 로그를 잃어 trace 대조가 실패했다. 첫 실행 로그를 재연결 전에 읽도록 수정했다. 원문 대신 제한된 오류 분류를 남기고 기존 시험이 요구한 안전한 분류를 복구했다. 신규 DB 열·테이블을 구조 검사에 추가하고 앱의 변경 거부를 검사했다. CLI의 잘못된 입력은 Cobra 오류만 내도록 시험의 기대값을 바로잡았다.
- 초기 fmt 실패는 gofmt로 해결했다. web-dist를 다시 만드는 동안 다른 빌드의 embed 입력이 없어지는 경우가 있어 전체 검증은 순차 실행한다.

## 리뷰

- Codex 새 문맥 review_b가 b6e1926 대비 구현 diff를 검토했다. 중간 2건(상호 전환의 감사 잠금 순서, Worker 동기화 오류 원문), 낮음 2건(인증서 거절 분류, 부모 span 검증)을 제기했다. 수정 후 같은 reviewer가 4건을 모두 닫았다. #24의 이후 변경 9007a00은 #21 SSE 시험과 그 증거뿐이다.
- 타 공급자 검토는 Claude Code 한도와 ADR-020 C7으로 BLOCKED다. 새 문맥 리뷰로 대체하지 않는다. DB·인증·민감 데이터 처리 변경은 사용자 명시 승인 대상이다. CI와 승인 전에 merge하지 않는다.
- 최종 9007a00 대비 구현 3a77810. review_b가 추가한 low 1건(잘못된 하위 명령 시험이 UUID 부재로 실패할 수 있음)은 유효한 ID와 오류 종류를 확인하도록 수정했다. reviewer가 3a77810에서 닫았다.
- `mise exec -- make check contract-breaking test-e2e test-integration` 성공. 웹 74건, Chromium 15건, 실제 PostgreSQL 18.7, Go 단위·통합, Linux 빌드, 계약 호환성 검사 통과. 전체 검사 중 CLI 시험만 위와 같이 강화했고 `mise exec -- go test ./cmd/controlplane`로 최종 확인했다. docs-check와 git diff --check도 통과했다. 실제 DB를 연결한 audit CLI 성공 경로는 Export 함수 수준까지 확인했다.

## 독립 리뷰의 결함과 조치 · 2026-12-21

교차 공급자 리뷰(Claude Code의 새 문맥 reviewer, commit `eedf860`)의 판정은 FAIL이었다: medium 2(M-1, M-2), low 8(L-1–L-8). 아래는 그 결함을 고친 기록이다. 고친 것은 Claude Code의 다른 session이고, reviewer의 보고서와 재현 출력만 받았다. **이 수정은 아직 독립 리뷰를 받지 않았다.** 아래의 확인은 모두 고친 쪽의 자체 검증이다. 결정과 한계는 [ADR-024](../../../docs/adr/ADR-024.md)의 "리뷰 뒤에 정한 것"과 "한계"에 있다.

| 결함 | 조치 | 무엇을 했나 |
|---|---|---|
| M-1 변조 검출의 test가 한 필드와 library 호출에만 걸려 있다 | 고침 | `internal/audit/tamper_integration_test.go`: `TestAuditChainRefusesEveryKindOfChange`(subtest 20: 행의 target·action·시각·행위자(없앰, 다른 사용자)·id, 가운데 행 삭제, head를 둔 채 끝 행 삭제, 두 행의 자리 바꿈, trigger를 끄고 넣은 행, 전부 삭제(head를 0으로, head까지), link 삭제(가운데, 끝), link·head의 digest와 head의 행 수 변경, head 삭제, 행을 고치고 head만 다시 계산, 행을 지우고 digest를 모두 다시 계산), `TestAuditChainIsBoundToItsTenant`, `TestTheHashesAreWhatTheADRSays`(행 해시와 link를 DB 함수 없이 열에서 계산), `TestEveryRecordThatIsWrittenJoinsTheChain`, `TestTheApplicationRoleCannotReachTheChain`, `TestAuditExportNeedsTheOwnerAndATenant`, `TestACheckpointKeptOutsideShowsWhatTheChainAloneCannot`. `cmd/controlplane/audit_integration_test.go`: `TestAuditCommandOnARealDatabase`가 test binary를 명령으로 다시 실행해 실제 process의 종료 상태를 본다(맞으면 0, 변조면 `verify`·`export` 모두 3이고 표준 출력이 비어 있음, 검증을 못 하면 1). 실제 흐름 뒤의 chain은 `TestWorkerConnectsThroughTheGateway`의 끝에서 검증한다. 보호마다 그것을 뺀 변형이 test를 실패시키는지 확인했다(아래 "변형 결과") |
| M-2 오류 log가 네 분류만 남겨 runbook의 진단이 성립하지 않는다 | 고침 | `internal/telemetry/class.go`: 원문 대신 고정된 목록의 분류(이름 붙인 원인 다섯, `db.<SQLSTATE>`, `rpc.<code>`, `net`, `fs.*` 다섯, `timeout`, `cancelled`, `eof`, `internal`). 원인을 아는 자리에 이름을 붙였다(`configrepo`의 head·commit 없음과 검사 실패·시간 초과, `gitexec.Error`). `docs/runbooks/RECOVERY.md`의 네 곳(과 인증서 거절 줄)을 binary가 실제로 남기는 값으로 고치고 "log의 오류 분류" 표를 더했다. 표와 code의 목록은 `TestTheRunbookNamesEveryClass`가 맞춰 본다. 분류가 log에 실리고 원문은 실리지 않는다는 것: `TestClass`, `TestAFailureIsLoggedByItsClass`(REST, 원인 여덟), `TestConfigErrors`(gateway), `TestAFetchThatFailsIsTriedAgain`·`TestAnUndoingStoppedByTheDirectoryIsLoggedByItsClass`(Worker), `TestAMissingCommitHasACauseForTheLog`, `TestAScanThatFailsHasACauseForTheLog`, `TestAFailureHasACauseForTheLog`(실제 git) |
| L-1 backfill이 행 수에 비례하지 않게 느리고 표를 잠근다 | 한계로 기록 | migration은 고치지 않았다. ADR-024 한계 1과 runbook "migration 00011을 올린다"에 리뷰어가 잰 값을 리뷰어의 것으로 적었다. 내가 다시 재지 않았다 |
| L-2 down→up 뒤 head가 달라질 수 있다 | 한계로 기록 | ADR-024 한계 2, runbook "migration 00011을 되돌린다". 리뷰어의 재현을 다시 하지 않았다 |
| L-3 문서에 결과가 반영되지 않았다 | 고침 | runbook: 00011을 되돌리는 항목, "감사 기록의 검증"(`audit verify`·`export`, 종료 상태, checkpoint의 보관과 대조, 실패했을 때). `THREAT_MODEL.md` T-14 행. ADR-019(두 곳)·ADR-013·ADR-010의 "P1-004B" 표시에 ADR-024의 답을 달았다(ADR-024 "리뷰 뒤에 정한 것" 4, 5) |
| L-4 redaction이 호출 쪽의 규약이고, 한 곳이 남았고, test가 없다 | 일부 고침, 나머지는 한계 | `cmd/controlplane/main.go`의 남은 한 곳을 분류로 바꿨다. 리뷰어의 변형 M4, M5, M10, M11, M13, M18, M20, M21, M23을 이제 test가 잡는다. `TestNoLogCallCarriesAnError`가 `cmd`·`internal`의 source를 읽어 logger 호출의 인자에 오류나 `.Error()`가 있으면 실패한다(읽은 호출 57개). run time에 막는 handler는 없고, 이름을 읽는 검사라는 한계는 ADR-024 한계 7에 있다 |
| L-5 거절 log의 fingerprint, 두 번 적은 allowlist | 고침 | 거절은 `enrollment`의 type이고 이유는 `enrollment.RejectionReason`으로 꺼낸다(아홉 문장 모두). `certificate refused` 줄에 `fingerprint`(pin)를 되살렸다. `TestConnectRefusesWhatTheRegistryRefuses`, `TestWorkerConnectsThroughTheGateway`, `TestVerifyPeer` |
| L-6 trace가 잇는 범위 | 한계로 기록 | ADR-024 한계 6. code는 바꾸지 않았다. 범위를 넓힐지는 승인하는 사람이 정한다 |
| L-7 ADR이 적지 않은 chain의 한계 둘 | 한계로 기록, test 둘 | ADR-024 한계 3(시각·행위자는 증명하지 않는다: `TestTheApplicationRoleCannotReachTheChain`이 2001년 시각과 다른 사용자를 actor로 한 행이 들어가고 검증이 통과함을 그대로 확인한다), 한계 4(검증은 DB의 함수로 계산한다: `TestTheHashesAreWhatTheADRSays`가 함수의 정의를 열에서 따로 계산해 확인한다), 한계 5(끝을 지우고 head를 되감는 것) |
| L-8 종료 상태가 변조와 접속 실패를 가리지 않는다 | 고침 | 변조 3, 검증을 못 함 1. `TestExitCode`, `TestAuditCommandOnARealDatabase` |

### 변형 결과

보호 하나를 뺀 변형을 저장소의 복사본에 만들고(worktree는 건드리지 않았다) 그 보호를 지킨다는 test를 돌렸다. 도구는 `mutation-tool.txt`(변형의 정의와 명령), 결과는 `mutation-summary.txt`(변형마다 한두 줄), `mutation-output.txt`(실행마다 명령·종료 상태·실패한 test 이름)다. `mutation-output.txt`는 원래 출력에서 그 줄들만 남긴 것이다: 실패한 test가 쏟는 log에는 token처럼 보이는 fixture가 있어서 원문을 저장소에 넣지 않았다.

- 변형 없는 기준 실행: 명령 16개 모두 종료 상태 0.
- 변형 73개(실행 88번). **마지막 실행에서 73개 모두 test가 실패했다.** 실행 88번의 판정은 KILLED 73, SURVIVED 12, build 실패 3이다.
  - 행 해시의 필드(tenant, id, 행위자의 값, 행위자 전체, 행위자의 있다/없다 표시, 시각, action, target, 리뷰어의 M17, link의 순번): 10개. 필드마다 `TestAuditChainRefusesEveryKindOfChange`의 그 필드 subtest나 `TestAuditChainIsBoundToItsTenant`, 그리고 `TestTheHashesAreWhatTheADRSays`가 실패했다.
  - 검증 조건(순번, link digest, head의 행 수, head digest, 빈 chain, head 없음, link 없는 행, 소유자 확인과 그 조합): 13개. head 비교를 뺀 변형(M2)에서 "끝 행을 지우고 head는 둠"이, digest 비교를 모두 뺀 변형에서 "두 행의 자리 바꿈"이, 비교를 모두 뺀 변형에서 "가운데 행 삭제"가 실패했다. subtest 20개가 저마다 적어도 한 변형에서 실패했다.
  - migration(함수의 REVOKE, RLS, trigger의 조건, `workers_trace_format`): 4개. 명령의 종료 상태(M15, 3→1, main이 0으로 끝남): 3개.
  - log(분류가 원문을 돌려줌, 목록·SQLSTATE·gRPC code의 형식 검사, 이름 붙인 원인 다섯, 호출 자리들, 인증서 거절의 이유·pin·type, 리뷰어의 M10·M11·M18·M20·M23): 23개. trace와 잠금 순서(M21, M12, M7): 3개.
  - 분류만 남기는 나머지 log 호출 17곳에 원문을 더하는 변형: 17개.
- 처음에는 잡히지 않았던 것(고친 뒤 다시 돌려 잡혔다):
  - Worker가 끊긴 까닭에 오류의 원문을 쓰는 변형(`L-worker-text`)이 1차에서 살아남았다. `TestALostConnectionIsDescribedWithoutItsText`를 더했다.
  - 나머지 log 호출 17곳 가운데 11곳을 그 package의 test로 돌렸고 11곳 모두 살아남았다(값으로 확인하는 test가 그 자리에는 없다). 나머지 6곳(`configrepo/service.go` 둘, `configsync/sync.go` 넷)은 기계가 느려 그 package의 test로는 돌리지 않았다. `TestNoLogCallCarriesAnError`를 더한 뒤 17곳 모두 그 test가 실패했다. 즉 이 17곳을 지키는 것은 source를 읽는 그 test 하나다.
  - build되지 않은 변형 셋(`L-gateway-config`, `V-digests`, `V-all`: 변형이 import를 쓰지 않게 만들었다)은 변형을 고쳐 다시 돌렸다.
- 1차 뒤에 바꾼 것은 test 둘(`TestALostConnectionIsDescribedWithoutItsText`, `TestNoLogCallCarriesAnError`)과 문서뿐이고, 1차의 변형 52개는 그 뒤에 다시 돌리지 않았다.

### 실행한 명령

worktree `.claude/worktrees/P1-004B-1`에서, 순서대로. 수정은 commit `8962859`이다. 아래의 검사는 그 commit을 만들기 직전의 worktree에서 돌렸고, 변형을 만든 복사본과 그 worktree의 내용이 같다는 것은 checksum으로 확인했다(증거 파일 제외).

| 명령 | 종료 상태 | 출력 |
|---|---|---|
| `mise exec -- make check` | 0 | `make-check.txt`. web 74건, Go test의 `ok` 21줄 가운데 17줄은 `(cached)`(같은 입력으로 앞서 통과한 결과) |
| `AEOS_TEST_OWNER=p1-004b-fix mise exec -- make test-integration` | 0 | `make-test-integration.txt`. PostgreSQL 18.7(digest로 고정한 image), `ok` 21줄, 실패 없음. 다른 작업이 같이 돌던 기계라 `configrepo` 279초, `configsync` 351초가 걸렸다 |
| `GOENV=off GOFLAGS="-count=1 -timeout=20m" mise exec -- make check` (CI의 두 설정: cache에서 온 결과가 없다) | 0 | `make-check-uncached.txt`. web 74건, Go test의 `ok` 21줄, `(cached)` 0줄 |
| `python3 mutate.py mutation-raw.txt baseline`, 이어서 변형 52개의 이름으로 | 도구의 상태가 아니라 실행마다의 `exit`와 `verdict`를 본다 | `mutation-output.txt`의 1차, `mutation-summary.txt`. 기준 실행 16개는 모두 `exit 0` |
| `python3 mutate.py mutation-raw2.txt L-gateway-config L-worker-text S-…`(17곳) | 내가 멈췄다 | 2차: 13개를 돌린 뒤 멈췄다. 돌지 않은 6곳은 위에 적었다 |
| `SITES_BY_READING=1 python3 mutate.py mutation-raw3.txt V-digests V-numbers V-all S-…`(17곳), 이어서 `V-digests V-all`, `V-unlinked+all` | 위와 같다 | 3차. `mutation-tool.txt`에는 build되지 않던 변형 셋을 고친 뒤의 정의가 있다 |
| `mise exec -- make docs-check`, `git diff --check` (이 문서를 쓴 뒤) | 0, 0 | 출력 파일 없음 |

변형과 통합 test의 PostgreSQL은 `scripts/test-integration.sh`와 같은 image로 내가 띄운 container다(label `aeos.owner=p1-004b-fix`). 끝난 뒤 지웠다. 출력 파일 둘(`make-check*.txt`)에서 worktree의 절대 경로 한 줄을 `<worktree>`로 바꿨고, 출력 파일들의 줄 끝 공백을 지웠다(`git diff --check`). 그 밖은 그대로다.

### 확인하지 못한 것

- L-1·L-2의 숫자와 재현은 리뷰어의 것이다. 다시 재지 않았다.
- 00011을 되돌린 schema에서 지금 binary를 띄우는 것, 이전 binary를 새 schema에서 띄우는 것: runbook의 그 문장들은 code를 읽은 것이다.
- `fs.permission` 분류의 Worker test(`TestAnUndoingStoppedByTheDirectoryIsLoggedByItsClass`)는 root로 돌리면 건너뛴다. 여기서는 root가 아니어서 돌았다.
- `TestNoLogCallCarriesAnError`가 막지 못하는 길(오류의 글을 다른 이름의 변수로 옮김, 요청·파일의 값을 직접 넣음)을 따로 찾아보지 않았다. `grep`으로 본 지금의 호출에는 없다.
- `web-check`가 아닌 브라우저 test(`make test-e2e`)와 `make contract-breaking`은 이 수정에서 돌리지 않았다: REST·proto 계약과 web은 바꾸지 않았다.
- 실제 배포의 role 구성에서 `audit verify`를 돌려 보지 않았다(통합 test의 소유자 role·애플리케이션 role·소유자가 아닌 superuser로만).
