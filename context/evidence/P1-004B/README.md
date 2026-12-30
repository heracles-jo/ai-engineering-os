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

## 둘째 리뷰의 결함과 조치 · 2026-12-21

위의 수정(`eedf860..d40578b`)을 두 reviewer가 봤다.

| reviewer | 본 것 | 판정 |
|---|---|---|
| Claude Code, 새 문맥(1차 리뷰의 작성자와 같다. 수정도 Claude Code가 했으므로 이 수정에 대해서는 같은 공급자의 새 문맥 reviewer다) | `git diff eedf860 d40578b` | **PASS**: high 0, medium 0, low 7(N-1–N-7). 1차의 M-1·M-2는 닫힘 |
| Codex(이 수정의 교차 공급자 reviewer) | `eedf860..d40578b` | **FAIL**: medium 3(M-3, M-4, M-5), low 4(L-9–L-12) |

역할은 사용자 결정 2026-12-21(ADR-020 C7의 답)을 따른 것이다: 구현이 Codex이면 첫 reviewer는 Claude Code, 수정은 Claude Code, 수정의 교차 공급자 reviewer는 Codex다. 그 결정을 적은 ADR-027은 아직 merge되지 않은 PR #27에 있다. 위 "리뷰" 절의 "타 공급자 검토는 BLOCKED"는 구현 때의 상태이고 그 뒤에 풀렸다.

통과는 둘 다 high·medium이 없는 것이므로 한 번 더 고쳤다. 고친 것은 Claude Code의 session이고(1차 수정과 같은 쪽), commit은 `f3fc4f1`이다. **이 2차 수정은 아직 어느 reviewer도 보지 않았다.** 아래의 확인은 모두 고친 쪽의 자체 검증이다. 결정과 버린 대안은 [ADR-024](../../../docs/adr/ADR-024.md)의 "둘째 리뷰 뒤에 정한 것" 6–11, 한계는 7과 11–16에 있다.

| 결함 | 조치 | 무엇을 했나 |
|---|---|---|
| M-3 (Codex) 등록 응답의 Worker id를 꼴 검사 없이 저장하고 logger에 붙인다 | 고침 | `internal/worker/state.go`의 `idPattern`(소문자 UUID 꼴). 등록 응답은 저장하기 전에(`enrollResponse.check`), 있는 `worker.json`은 읽을 때(`State.validate`) Worker id와 tenant id를 본다. `TestEnrollRefusedOrAnsweredWrongly`에 꼴이 틀린 응답 넷(Worker가 id가 아님, tenant가 id가 아님, 대문자, id 뒤에 줄바꿈과 다른 글: 넷 모두 아무것도 저장되지 않고 오류에 그 값이 없다), `TestState`에 셋 |
| M-4 (Codex) `isCommit`이 git의 모든 오류를 "commit 없음"으로 바꾼다 | 고침 | `internal/configrepo/store.go`의 `isCommit`: "없다"는 git이 정상으로 끝나 없다고 답했고, 표준 오류에 아무것도 쓰지 않았고, 모든 pack과 index를 열 수 있을 때뿐이다. 아니면 새 분류 `store.unreadable`(`internal/telemetry/class.go`). `gitexec.RunHeeding`이 git이 표준 오류에 썼는지를 돌려준다(글은 돌려주지 않는다). `TestARepositoryThatCannotBeReadIsNotOneThatLostACommit`: mode 0으로 만든 다섯 가지(`objects/`, `objects/pack/`, 모든 객체 파일, 모든 pack, 모든 index. test의 저장소에는 loose 객체가 없어서 loose 객체의 파일·directory의 mode 0은 이 test가 해 보지 못한다: 그 경우 git이 표준 오류에 쓴다는 것은 `git-missing-run.txt`에서 쟀고, code는 손상의 경우와 같은 길로 간다)와 손상 셋(index를 덮어씀, index를 비움, pack을 자름)에서 올리기·rollback·Worker의 pack 요청이 모두 `store.unreadable`이고, 되돌리면 모두 성공한다. 저장소 위 directory가 mode 0이면 `store.unreadable`이나 `fs.permission`이다(어느 쪽이든 "없다"가 아니다). 저장소 directory가 통째로 없으면 "없다"다. git이 실제로 무엇을 답하는지는 `git-missing-run.txt`. runbook: `store.head_missing` 항목, 새 `store.unreadable` 항목, 표의 행 |
| M-5 (Codex) runbook의 복구 명령이 commit id로는 실패한다 | 고침 | runbook "DB는 복원했는데 저장소가 더 옛것이다"를 도는 절차로 바꿨다: `rev-list --objects --no-walk <commit> \| pack-objects --stdout`으로 꺼내 `index-pack --stdin --fsck-objects`로 넣고 `cat-file -t`와 `rev-list --objects --no-walk`로 확인한다. Codex가 제안한 "이름 있는 ref로 bundle"은 쓰지 않았다: Worker의 `repo.git`에는 부모 commit이 없어서 이름을 붙여도 `git bundle`이 실패한다(test가 그 실패를 확인한다). 명령 넷은 `internal/configspec/spectest/runbook.go`에 글자 그대로 있고, test가 runbook에 그 글이 있는지 본 뒤 그대로 실행한다: `TestARevisionCanBeTakenOutOfAWorkersRepositoryAsTheRunbookSays`(실제 Worker가 받아 둔 `repo.git`에서 꺼내 빈 저장소에 넣고, 들어간 객체가 그 revision의 것과 같은지 본다), `TestAStoreOlderThanTheDatabaseIsMendedAsTheRunbookSays`(옛 사본으로 되돌린 저장소에서 `store.head_missing` → 절차 → 같은 `Store`가 받기·올리기·rollback을 다시 한다. 넣지 않은 revision은 `store.commit_missing`으로 남고, 넣으면 된다). git 자체의 동작(옛 명령의 실패, `--strict`의 거부, 고친 뒤의 `fsck`와 `gc`)은 `recovery-git-run.txt`. runbook의 "다음 올리기가 '부모를 모른다'로 거부된다"도 고쳤다: 실제로는 503과 `store.head_missing`이다(test가 본다) |
| L-9 (Codex) busy의 503에는 failure log가 없다 | 문서와 test | 동작은 그대로 두었다(실패가 아니다). runbook "올리기가 503이다"가 응답의 문장으로 가르게 한다. `TestAFailureIsLoggedByItsClass`(REST: 503, `The server is busy. Try again.`, `request failed` 줄 없음)와 `TestConfigErrors`(gateway: `ResourceExhausted`, log가 그대로)가 그 동작을 잡아 둔다. ADR-024 한계 13 |
| L-10 (Codex) `Class`가 `LogCode()`를 두 번 부른다 | 고침 | 한 번 부르고 그 값을 검사해 돌려준다. `TestClassAsksForTheCodeOnce`(처음에는 목록의 값, 그 뒤로는 원문을 답하는 오류) |
| L-11 (Codex), N-2 (Claude) source를 읽는 test가 이름만 본다 | 고침, 남은 것은 한계 | `TestNoLogCallCarriesAnError`를 type으로 읽게 다시 썼다(`go list -export` + `go/types`, 새 의존성 없음): `log/slog`와 표준 `log`의 함수·method를 부르는 호출의 인자 어디에도 `error`인 값이 없어야 한다. logger와 변수의 이름과 무관하고, 허용하는 함수 넷은 package까지 본다. 읽은 호출은 68개(전에는 이름으로 57개). 보지 못하는 것(옮긴 글, `error`가 아닌 값, log 호출이 아닌 출력, `slog`를 감싼 자기 type)은 ADR-024 한계 7에 적었고, 그 가운데 둘은 변형으로 "지나간다"를 확인했다(아래) |
| L-12 (Codex) 인증서 거절의 두 경로를 문서가 가르지 않는다 | 문서 | runbook "Worker가 붙지 않는다"와 ADR-024 리뷰 뒤에 정한 것 3: 등록 기록과 맞춰 보는 단계의 거절은 `fingerprint`가 있고 `workerId`·`tenantId`·`traceId`가 없다. session을 여는 사이의 폐기는 그 반대다. code는 바꾸지 않았다 |
| N-1 (Claude) Worker의 `a revision was not applied` 줄이 원인이 바뀌어도 다시 남지 않는다 | 고침 | `internal/worker/configsync/sync.go`의 `fail`: 마지막으로 남긴 원인을 scope마다 memory에 두고, 바뀌면 다시 남긴다. `TestAFetchThatFailsIsTriedAgain`: `rpc.NotFound` → 같은 원인(다시 남지 않음) → gRPC가 아닌 오류 `internal`(Codex가 말한 빠진 fixture) → `fs.no_space` → 다시 `rpc.NotFound`. 줄 수와 마지막 줄의 분류를 보고, 원문이 어디에도 없는지 본다 |
| N-3 (Claude) `TestTheRunbookNamesEveryClass`가 표가 아니라 문서 어디든 본다 | 고침 | 분류는 `class.go`의 상수에서 읽고(test에 다시 적지 않는다), runbook "log의 오류 분류" 절의 표 첫 열과 양쪽으로 맞춘다: 분류마다 행 하나, 분류가 아닌 행 없음, 같은 행 둘 없음. "뜻"과 "볼 곳"의 내용은 보지 않는다(runbook과 ADR에 그렇게 적었다) |
| N-4 (Claude) 검증이 한 snapshot에서 읽는다는 test가 없다 | 고침 | `TestVerificationReadsOneSnapshot`: 검증의 transaction을 감싸, link를 읽는 query 직전에 다른 연결로 기록 하나를 넣는다(검증의 읽기 앞에 한 번, export의 읽기 앞에 한 번). 검증은 통과하고 export는 시작할 때의 chain(4행)이어야 한다. `READ COMMITTED` 변형에서 `audit: chain verification failed`로 실패한다. 한 순서만 본다(한계 16) |
| N-5 (Claude) 거절 이유가 고정 문장인 것이 규약이다 | 고침 | `internal/enrollment/enrollment.go`: `reason` type과 상수 아홉 개. `reject`는 그 type만 받는다. 리뷰어의 변형(T22: 문장에 인증서의 값을 이어 붙임)은 compile되지 않는다. type 변환, 이름 없는 문장, `rejection{}`을 직접 만드는 길은 `TestARefusalIsOneOfTheFixedSentences`가 source에서 찾는다. `TestVerifyPeer`의 helper는 이유를 문장 전체로 견준다(그 과정에서 CA 인증서 자체의 거절 이유가 `it names no worker`임이 드러나 그 기대값을 고정했다: 전에는 빈 문자열로 아무 이유나 받았다) |
| N-6 (Claude) context 문서가 리뷰와 수정을 반영하지 않는다 | 고침 | `context/HANDOFF.md`, `context/PROJECT_STATUS.md`, `context/ACTIVE_TASKS.yaml`: 1차 FAIL, 수정 commit들, 종료 상태 3, 2차의 두 판정, 리뷰의 실제 역할, 2차 수정이 아직 리뷰를 받지 않았다는 것. reviewer의 판정은 받은 그대로 적었다 |
| N-7 (Claude) `store.head_missing`의 log에 scope가 없다 | 일부 고침, 나머지는 한계 | gateway의 실패 줄에 `scopeId`(검사를 지난 id를 다시 적은 값). `TestConfigErrors`가 줄 전체를 본다. REST의 `request failed` 줄에는 넣지 않았다(ADR-024 한계 15). runbook에 scope와 commit을 어디서 찾는지 적었다 |

### 변형 결과 (2차)

방법은 1차와 같다: 보호 하나를 뺀 변형을 저장소의 사본에 만들고 그 보호를 지킨다는 test를 돌린다. 도구는 `mutation2-tool.txt`, 결과는 `mutation2-summary.txt`(변형마다), `mutation2-output.txt`(실행마다 명령·종료 상태·판정·실패한 test. 원래 출력에서 그 줄들과 compile 오류 줄만 남겼다). 기록한 실행은 `git archive f3fc4f1`로 뜬 사본에서 돌린 것이다.

- 변형 없는 기준 실행: 명령 11개 모두 종료 상태 0.
- 변형 66개, 실행 71번(변형 다섯은 test 묶음 둘로 돌렸다). 판정: **KILLED 68, SURVIVED 2, DOES-NOT-BUILD 1.**
  - M-3: 8개(응답의 검사 전체, tenant만, Worker만. state의 검사 전체, tenant만, Worker만. 꼴의 끝 `$`, 대문자 허용) 모두 KILLED.
  - M-4: 8개(git의 실패를 "없다"로, 실패에 이름을 붙이지 않음, 표준 오류를 보지 않음, pack을 열어 보지 않음, index만/pack만 열어 보지 않음, 없는 저장소를 "없다"로 보지 않음, 분류를 목록에서 뺌) 모두 KILLED.
  - M-5: 4개(runbook을 옛 명령으로 되돌림, 절차를 `git bundle`로, `--no-walk` 빼기, `--strict`로) 모두 KILLED. `--no-walk`를 뺀 변형은 꺼내는 명령이 오류 없이 끝나고(pipe의 종료 상태는 뒤 명령의 것이다) 확인 단계의 `cat-file -t`에서 드러난다: runbook의 3번(확인)이 필요한 까닭이다.
  - L-9 2개, L-10 1개, N-1 3개, N-3 4개(리뷰어의 X9 포함), N-4 1개(리뷰어의 X7), N-7 1개: 모두 KILLED.
  - N-5 4개: 셋은 KILLED, **하나(`N5-data`, 리뷰어의 T22)는 DOES-NOT-BUILD**다. 그것이 이 수정이 뜻한 결과다(`cannot use … (value of type string) as reason value in argument to reject`).
  - 읽는 test(L-11·N-2): 다른 이름의 logger, `slog.Default()`, package 함수 `slog.Warn`, 다른 이름의 오류 변수, `fmt.Sprintf("%v", err)`, 같은 이름의 다른 `Class`, `append(attrs, …, err)`, `With("cause", err)` 8개와, 분류를 남기는 log 호출 20곳마다 원문을 더한 20개: 28개 모두 KILLED.
  - **SURVIVED 2개는 한계를 확인한 것이다**: `N2-limit-moved`(글을 먼저 다른 값으로 옮긴 뒤 넣음), `N2-limit-stderr`(log 호출이 아닌 `fmt.Fprintln(os.Stderr, err)`). ADR-024 한계 7의 (가)와 (다)가 말하는 대로 읽는 test는 이 둘을 보지 못한다. 이 둘을 막는 test는 없다.
- 처음에는 잡히지 않았던 것: 1차 실행(commit 전의 사본)에서 `M4-readable-idx`와 `M4-readable-pack`이 살아남았다. test가 pack과 index를 한꺼번에 mode 0으로 만들어서, 둘 중 하나만 열어 봐도 걸렸기 때문이다. test의 그 경우를 둘로 나눈 뒤 둘 다 KILLED다. 그 1차 실행은 도구의 변형 정의 하나가 틀려(`M4-class-unknown`의 바꿀 글이 source와 달랐다) 변형 15개 뒤에 멈췄다(`mutation2-output.txt`의 "1차"). 정의를 고친 뒤 처음부터 다시 돌렸고(commit 전의 사본: KILLED 68, SURVIVED 2, DOES-NOT-BUILD 1), commit 뒤 `git archive`의 사본에서 한 번 더 돌린 것이 위의 기록이다.
- `readable`에 처음 넣었던 확인 둘(`objects/`를 읽을 수 있는가, 그 객체의 loose 파일이 있는가)은 뺐다: git이 그 경우에 표준 오류에 쓰거나 실패하므로 다른 확인이 먼저 걸리고, 빼도 실패하는 test가 없는 code였다.

### 실행한 명령 (2차)

worktree `.claude/worktrees/P1-004B-1`, commit `f3fc4f1`(2차 수정)에서. 두 검사를 시작할 때 `git status`는 깨끗했다(출력 파일의 첫 줄에 commit과 바뀐 파일 수 0이 있다). 이 문서와 아래 출력 파일들, context 문서는 그 뒤의 commit에 있다: 그 commit에서 다시 돌린 결과는 이 문서에 적을 수 없으므로 보고와 PR에 적는다.

| 명령 | 어디서 | 종료 상태 | 출력 |
|---|---|---|---|
| `mise exec -- make check` | `f3fc4f1` | 0 | `make-check-2.txt`. web 74건, Go test의 `ok` 21줄 가운데 8줄은 `(cached)`(이 수정이 입력을 바꾸지 않은 package: 같은 입력으로 앞서 통과한 결과) |
| `AEOS_TEST_OWNER=p1-004b-fix mise exec -- make test-integration` | `f3fc4f1` | 0 | `make-test-integration-2.txt`. PostgreSQL 18.7(digest로 고정한 image), `ok` 21줄, 실패 없음. 다른 agent들의 실행이 겹쳐 load average가 대략 60–120이던 기계였다: `configrepo` 513초, `configsync` 384초. Go의 기본 한도 10분에 걸린 package는 없지만 `configrepo`는 87초를 남겼다 |
| `python3 mutate3.py mutation2-raw3.txt`(기준 실행 11개, 변형 66개) | `git archive f3fc4f1`의 사본 | 도구 0. 실행마다의 `exit`와 `verdict`를 본다 | `mutation2-output.txt`의 "기록", `mutation2-summary.txt`, `mutation2-tool.txt` |
| 같은 도구의 1차(멈춤)와 2차 | commit 전의 사본 | 1차는 도구가 1(정의 오류), 2차는 0 | 1차는 `mutation2-output.txt`의 "1차". 2차의 출력은 넣지 않았다(판정이 "기록"과 같았다) |
| `bash recovery.sh`, `bash missing.sh` (git 2.56.1, 저장소 밖의 임시 directory) | 저장소와 무관 | 0, 0 | `recovery-git-run.txt`, `git-missing-run.txt`(script와 출력) |
| `mise exec -- make docs-check`, `git diff --check` (이 문서와 context 문서를 쓴 뒤) | 이 문서를 담을 tree | 0, 0 | 출력 파일 없음 |

통합 test의 PostgreSQL은 `scripts/test-integration.sh`가 띄우고 지운 container다(label `aeos.owner=p1-004b-fix`). 변형의 PostgreSQL은 같은 image로 내가 띄운 container이고 끝난 뒤 지웠다. 끝난 뒤 그 label의 container는 0개다. 다른 agent의 container는 건드리지 않았다. `make-check-2.txt`에서 worktree의 절대 경로 한 줄을 `<worktree>`로, 변형 도구와 git 실행 기록에서 임시 directory의 경로를 `<scratch>`로 바꿨고, 출력 파일들의 줄 끝 공백을 지웠다. 그 밖은 그대로다.

### 확인하지 못한 것 (2차)

- **이 2차 수정에 대한 독립 리뷰.** 두 reviewer 모두 아직 보지 않았다.
- 2차에서는 cache를 끈 `make check`(`GOENV=off GOFLAGS="-count=1 -timeout=20m"`)를 따로 돌리지 않았다. `(cached)` 8줄은 이 수정이 건드리지 않은 package다.
- `make test-e2e`와 `make contract-breaking`은 돌리지 않았다: REST·proto 계약(`api/`)과 web, migration은 이 수정에서 바뀌지 않았다(`git diff --stat d40578b f3fc4f1 -- api db web`이 비어 있다).
- M-5의 절차를 실제 서버 process·실제 Worker·DB 사이에서 처음부터 끝까지 해 보지 않았다. Worker의 저장소에서 꺼내는 것과 서버의 저장소(`configrepo.Store`)에 넣은 뒤의 동작을 각각의 test로 봤다. PC에서 Worker가 도는 동안 꺼내는 것도 해 보지 않았다.
- M-4: root로 도는 서버에서는 mode로 만든 경우가 나지 않는다(test는 root면 건너뛴다. 여기서는 root가 아니어서 돌았다). git이 아무 말 없이 "missing"이라 답하는 다른 손상이 있는지는 재 본 경우(`git-missing-run.txt`) 밖에서는 모른다. 다른 git version에서 재지 않았다.
- M-3: 꼴이 틀린 id를 가진 옛 `worker.json`이 실제로 있는지는 알 수 없다(서버는 늘 소문자 UUID를 낸다). 있으면 그 Worker는 시작하지 않고 다시 등록해야 한다.
- N-4: 쓰는 쪽이 많은 부하에서의 검증은 저장소의 test로 돌려 보지 않았다(리뷰어의 `TestRVConcurrentWriters`는 리뷰어의 사본에 있다).
- L-9: busy가 실제 부하에서 얼마나 자주 나는지 재지 않았다.
- 1차의 "확인하지 못한 것" 가운데 그대로인 것: L-1·L-2의 숫자, 00011을 되돌린 schema와 binary의 조합, 실제 배포의 role 구성에서의 `audit verify`.

## 셋째 리뷰의 결함과 조치 · 2026-12-21

2차 수정(`d40578b..cb27984`)을 두 reviewer가 봤다. 판정은 받은 그대로다.

| reviewer | 본 범위 | 판정 |
|---|---|---|
| Codex(이 수정의 교차 공급자 reviewer) | `d40578b..cb27984` | **FAIL**: medium 3(M-4, M-6, M-7), low 3(L-11, L-12, L-13) |
| Claude Code, 새 문맥(같은 공급자의 새 문맥 reviewer. 1차·2차를 본 reviewer와 같다) | `d40578b..cb27984` | **PASS**: high 0, medium 0, low 4(P-1–P-4) |

Codex는 2차의 M-3, M-5(저장소가 있는 경우), L-9, L-10, 그리고 1차의 M-1·L-8을 닫았고 M-4는 열린 채로 두었다(index가 없는 pack). 통과는 둘 다 high·medium이 없는 것이므로 한 번 더 고쳤다. 고친 것은 Claude Code의 session이고(1차·2차 수정과 같은 쪽), commit은 `4070a6b`다. **이 3차 수정은 아직 어느 reviewer도 보지 않았다.** 아래의 확인은 모두 고친 쪽의 자체 검증이다. 결정과 버린 대안은 [ADR-024](../../../docs/adr/ADR-024.md)의 "셋째 리뷰 뒤에 정한 것" 12–16, 한계는 7·11과 17–20에 있다.

결함은 고치기 전에 하나씩 재현했다: `git archive cb27984`의 사본에 재현용 test를 넣어 돌렸고(그 test들은 저장소에 없다), 출력은 `reproductions-3.txt`다. git 자체의 동작은 저장소 밖에서 쟀다(`git-pairing-run.txt`, `pack-arrival-run.txt`).

| 결함 | 재현 | 조치 | 무엇을 했나 |
|---|---|---|---|
| M-4 (Codex, medium) index가 없는 pack의 commit을 "없다"로 본다 | 됐다. `.idx`만 옮겨 놓으면 올리기는 `store.head_missing`, rollback은 `store.commit_missing`, Worker의 받기는 `ErrUnknownCommit`. `.pack`만 옮겨도 같다. git 2.56.1은 두 경우 모두 `missing`이라 답하고 표준 오류가 0 byte다 | 고침 | `internal/configrepo/store.go`의 `readable`: `objects/pack/`(과 quarantine)의 `.pack`마다 같은 이름의 `.idx`가, `.idx`마다 `.pack`이 있어야 한다. 아니면 `store.unreadable`. `TestARepositoryThatCannotBeReadIsNotOneThatLostACommit`에 두 경우(모든 index를 옮김, 모든 pack을 옮김: 올리기·rollback·받기 셋 다 `store.unreadable`, 되돌리면 셋 다 성공). runbook: `store.head_missing` 항목에 "잃었다고 결론짓기 전에 host에서 저장소를 직접 본다"(`cat-file -t`, `fsck --strict`, pack과 index의 짝), `store.unreadable` 항목에 짝이 깨진 경우와 고치는 법(`.idx`만 없으면 `git index-pack objects/pack/pack-<hash>.pack`: 다시 만든 index가 옮겨 둔 것과 byte까지 같았다). ADR-024 결정 12, 한계 11·18 |
| M-6 (Codex, medium) 복구 절차가 scope의 저장소가 있다고 가정한다 | 됐다. 저장소가 없는 scope에 runbook의 `index-pack`을 하면 `fatal: cannot change to …`, 종료 상태 128 | 고침(문서와 test. 서버의 동작은 그대로) | runbook "DB는 복원했는데 저장소가 더 옛것이다"에 "그 scope의 저장소가 통째로 없을 때" 갈래: volume부터 확인하고, 정말 없으면 서버를 띄우는 사용자로 `(umask 077 && GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null git init --bare --initial-branch=main repos/<tenant>/<scope>.git)`, 그 뒤 넣고 확인한다. 명령은 `internal/configspec/spectest/runbook.go`의 `RunbookMakeRepo`에 글자 그대로 있고 `spectest.MakeRepository`가 runbook에 그 글이 있는지 본 뒤 실행한다(사용자의 git 설정에 `core.sharedRepository = world`와 `init.defaultBranch = other`를 둔 채로). 새 test `TestAScopeWithoutARepositoryIsMendedAsTheRunbookSays`: tenant의 directory까지 지운 store에서 받기는 `ErrUnknownCommit`, rollback은 `store.commit_missing`이고 묻는 것만으로는 저장소가 생기지 않는다 → 명령으로 만든 저장소의 `HEAD`·`config`가 서버가 만든 것과 같고 directory 넷이 0700 → head를 넣으면 받기·올리기가 되고 branch가 새 revision으로 간다 → 넣지 않은 revision으로의 rollback은 `store.commit_missing`, 넣으면 된다. 올리기를 한 번 시도한 scope에는 서버가 빈 저장소를 이미 만들어 둔다는 것도 test가 본다(runbook이 그렇게 적는다). ADR-024 결정 13, 한계 19 |
| M-7 (Codex, medium) `worker.json`의 id가 꼴에 맞지 않으면 `--replace`가 옛 key와 인증서를 남긴다 | 됐다. Worker id만 꼴이 틀리게 바꾸고 `--replace`: 파일 보관은 옛 `<key id>.key`·`.crt`가 남고(파일 5개), OS keychain(mock)은 옛 항목과 옛 `.crt`가 남는다 | 고침 | `internal/worker/state.go`의 `recordedKey`: `worker.json`에서 `keyStorage`와 `keyId`만 따로 읽고 둘의 꼴을 본다(`os`/`file`, 32자 소문자 hex). `Enroll`은 옛 key의 위치를 거기서 얻는다(`LoadState`의 결과가 아니라). `LoadState`의 검사는 그대로다. 새 test `TestReplacingAnEnrollmentThatCannotBeLoaded`: 보관 둘(파일, keychain) × 틀린 기록 넷(Worker id, tenant id, version, 서버 없음)마다, 거절된 `--replace` 뒤에는 옛 key·인증서·`worker.json`이 byte까지 그대로이고 새 key가 남지 않으며, 성공한 `--replace` 뒤에는 옛 key와 인증서가 없고 새 것만 있다. 보관 위치가 모르는 값이면 아무것도 지우지 않는다. `recordedKey` 자체의 경우 열 개. 인증·권한의 모델은 바꾸지 않았다(지우는 대상과 때가 전과 같다). ADR-024 결정 14, 한계 17. ADR-013과 runbook에 한 줄씩 |
| L-11 (Codex, low) (a) logger의 method value를 거친 호출을 읽지 못한다 (b) 표의 test가 따옴표 없는 행을 지나친다 · P-2 (Claude, low) (a)와 같다 | 됐다. gateway의 `open session` 줄을 `say := log.Error; say(…, "why", err)`로 바꾸고 표에 `\| fs.gone \| example \| example \|`를 더해도 두 test가 통과했다(읽은 호출 67개) | 고침 | (a) `TestNoLogCallCarriesAnError`: `log/slog`·`log`의 함수·method가 **호출이 아닌 자리에 나오면**(method value, 함수 값, `(*slog.Logger).Info`, 다른 함수에 넘김) 실패다. test 안의 sample에 다섯 자리를 더했고, 지금 code에는 그런 자리가 없다(읽은 호출 68개 그대로). (b) `tableRows`: 그 절에서 `\|`로 시작하는 모든 줄을 읽고, 첫 칸이 code로 적은 분류 하나가 아니면 실패다. 새 test `TestTheRunbooksTableIsReadWhole`(틀린 표 여덟 가지). 남은 것은 한계 7의 (라): 자기 type이나 자기 interface 뒤에 logger를 둔 호출. ADR-024 결정 16 |
| L-12 (Codex, low) ADR-024 결정 4가 거절 log에 fingerprint와 trace가 함께 있다고 읽힌다 | 문서를 읽어 확인(26행) | 고침(문서) | 결정 4를 결정 3과 같은 구분으로 고쳤다. `internal/gateway/server.go`의 두 줄(316행: `With`로 붙은 `traceId`·`tenantId`·`workerId`, fingerprint 없음. 426행: `fingerprint`만)과 맞춰 봤다 |
| L-13 (Codex, low) 보고가 닿지 않으면 실패 줄이 주기마다 남는다 | 됐다. 받기와 보고가 함께 실패하면 look 네 번에 네 줄 | 고침 | `internal/worker/configsync/sync.go`: scope마다 마지막으로 **남긴** 것(revision, rule, 원인)을 `logged`에 두고 그것과 견준다. 보고에 실패가 없는 look에서 지운다. 새 test `TestAFailureIsLoggedOnceWhateverBecomesOfItsReport`: 거절(`revision.older_than_applied`)과 실패(`apply.failed`) 각각 보고가 닿지 않는 look 세 번에 한 줄, 보고가 닿아도 한 줄, 끝났다가 다시 생기면 한 줄 더, 다음 revision이 같은 원인으로 실패하면 한 줄 더, 같은 revision이 다른 rule로 거절되면 한 줄 더. runbook "log의 오류 분류"의 문장을 고쳤다. ADR-024 결정 15, 한계 20 |
| P-1 (Claude, low) ADR-024 한계 7의 "자리마다 test가 값으로 확인한다"가 실제보다 넓다 | 됐다. 같은 변형을 21곳에 다시 넣었다(아래 "옮긴 글의 변형") | 고침(문서) | 한계 7의 그 문장을 사실대로 고쳤다: 값으로 보는 test가 있는 자리는 일부이고 나머지에서 (가)의 길을 막는 것은 code review뿐이다. 자리마다의 결과는 `moved-text-summary.txt` |
| P-3 (Claude, low) ADR-024 한계 11의 "응답은 어느 쪽이든 503"이 Worker의 받기에는 맞지 않다 | 됐다. 표준 오류에 경고 한 줄을 쓰는 wrapper를 git으로 두면 없는 commit의 받기가 `ErrUnknownCommit`이 아니라 `store.unreadable`이다. 있는 commit의 받기는 된다 | 고침(문서) | 한계 11: 그런 환경에서 Worker의 받기는 `NotFound`가 아니라 `Unavailable`, Worker log는 `rpc.Unavailable`이 된다고 적었다. 그런 환경이 실제로 있는지는 확인하지 못했다고도 적었다. code는 그대로다 |
| P-4 (Claude, low) `isCommit`의 두 분기에 test가 없다 | 됐다. 두 분기(`fullObjectID` 검사, quarantine의 pack)를 지운 사본에서 `go test -tags integration ./internal/configrepo/`가 `ok`(392초) | 고침(test) | `TestIsCommit`에 온전한 id가 아닌 것 넷(`HEAD`, 줄인 id, `v1^{commit}`, 대문자 id: git은 앞의 둘을 그 commit으로 읽는다는 것도 test가 확인한다). 새 test `TestIsCommitInAQuarantineThatCannotBeRead`(quarantine의 pack이 mode 0, quarantine의 pack에 index가 없음: 둘 다 `store.unreadable`) |

### 변형 결과 (3차)

방법은 앞과 같다. 도구는 `mutation3-tool.txt`, 결과는 `mutation3-summary.txt`(변형마다), `mutation3-output.txt`(실행마다 명령·종료 상태·판정·실패한 test). 기록한 실행은 `git archive 4070a6b`로 뜬 사본에서 돌린 것이다.

- 변형 없는 기준 실행: 명령 7개 모두 종료 상태 0.
- 변형 29개, 실행 29번. 판정: **KILLED 28, SURVIVED 1.**
  - M-7: 7개(옛 key의 위치를 `LoadState`에서 얻음 = 고치기 전, 아무것도 지우지 않음, key만 남김, 인증서만 남김, 거절돼도 지움, 보관 위치의 꼴을 보지 않음, key id의 꼴을 보지 않음) 모두 KILLED.
  - M-4: 3개(index 없는 pack을 보지 않음, pack 없는 index를 보지 않음, 둘 다) 모두 KILLED. P-4: 2개(id의 꼴을 보지 않음, quarantine을 보지 않음) 모두 KILLED.
  - M-6: 5개(runbook의 명령이 test의 것과 다름, `--initial-branch=main` 빼기, `umask 077` 빼기, 환경 변수 둘 빼기, `--bare` 빼기: 뒤의 넷은 runbook과 test의 상수를 함께 바꿨다) 모두 KILLED.
  - L-13: 6개(닿은 보고와 견줌 = 고치기 전, 끝나도 잊지 않음, look마다 남김, 원인·revision·rule을 각각 견주지 않음) 모두 KILLED.
  - L-11·P-2: 5개(값으로 쓰인 log 함수를 찾지 않음 = 고치기 전, 실제 code에 method value, 실제 code에서 method를 넘김, 표에 따옴표 없는 행, 표의 test가 그런 행을 지나침 = 고치기 전) 모두 KILLED.
  - **SURVIVED 1개는 뜻한 결과다**: `L11-row-without-marks-and-passed-over`는 고치기 전의 표 읽기로 되돌리고 따옴표 없는 행을 더한 것으로, `TestTheRunbookNamesEveryClass`만 돌리면 통과한다. Codex가 말한 구멍 그대로이고, 그 되돌림 자체는 `L11-rows-passed-over`에서 `TestTheRunbooksTableIsReadWhole`이 잡는다.
- 처음에는 잡히지 않았던 것: commit 전의 사본에서 돌린 1차 실행에서 `L13-rule-not-compared`가 살아남았다(같은 revision이 다른 rule로 거절되는 경우가 test에 없었다). `TestAFailureIsLoggedOnceWhateverBecomesOfItsReport`에 그 경우(key를 보여 주지 않아 `signature.unknown_key`, 그 뒤 서명을 잘라 `signature.invalid`)와 "다음 revision이 같은 원인으로 실패" 경우를 더했고, 위 기록에서는 KILLED다. 1차 실행의 출력은 넣지 않았다(나머지 판정은 기록과 같았다).

### 옮긴 글의 변형 (P-1)

ADR-024 한계 7의 (가): `moved := err.Error()` 뒤에 `"why", moved`를 log 호출에 넣는 꼴은 읽는 test가 보지 못한다. `errorClass`를 남기는 log 호출마다 그 꼴을 하나씩 넣고, 그 줄이 있는 package의 test 전체를 `-tags integration`으로 돌렸다(도구와 자리마다의 결과: `moved-text-summary.txt`).

- 자리 21곳(`telemetry.Class(…)`를 남기는 20곳과 `a revision was not applied` 줄): **KILLED 5, SURVIVED 16.**
- test가 실패한 5곳: `request failed`(`TestAFailureIsLoggedByItsClass`, `TestLogsCarryNoCredentials`), gateway의 설정 RPC 실패 줄(`TestConfigErrors`), `a scope was not followed this time`(`TestAnUndoingStoppedByTheDirectoryIsLoggedByItsClass`), `an application could not be undone`(같은 test와 `TestUndoingPutsBackOnlyWhatTheRecordSays`), `a revision was not applied`(`TestAFetchThatFailsIsTriedAgain`).
- 나머지 16곳은 모든 test가 통과했다: 그 자리의 log를 값으로 보는 test가 없다. reviewer가 잰 것(20곳 가운데 4곳 실패, 16곳 통과)과 같다. reviewer는 이웃 package 하나를 더 돌렸고 나는 그 줄이 있는 package만 돌렸다.
- 1차 증거의 "이 17곳을 지키는 것은 source를 읽는 그 test 하나다"는 오류를 **그대로** 넣는 꼴에 대한 말이다. 옮긴 꼴은 그 test도 보지 못한다.

### 실행한 명령 (3차)

worktree `.claude/worktrees/P1-004B-1`, commit `4070a6b`(3차 수정)에서. 세 검사를 시작할 때 `git status`는 깨끗했다(출력 파일의 첫 줄에 commit과 바뀐 파일 수 0이 있다). 이 문서와 아래 출력 파일들은 그 뒤의 commit에 있다: 그 commit에서 다시 돌린 결과는 이 문서에 적을 수 없으므로 보고와 PR에 적는다.

| 명령 | 어디서 | 종료 상태 | 출력 |
|---|---|---|---|
| `mise exec -- make check` | `4070a6b` | 0 | `make-check-3.txt`. web 74건, Go test의 `ok` 21줄 가운데 11줄은 `(cached)`(이 수정이 입력을 바꾸지 않은 package) |
| `mise exec -- make docs-check` | `4070a6b` | 0 | `make-docs-check-3.txt` |
| `GOFLAGS='-count=1 -timeout=20m' AEOS_TEST_OWNER=p1-004b-fix mise exec -- make test-integration` | `4070a6b` | 0 | `make-test-integration-3.txt`. PostgreSQL 18.7(digest로 고정한 image), `ok` 21줄, `(cached)` 없음, 실패 없음. CI와 같은 한도(package마다 20분)이고 가장 오래 걸린 것은 `configrepo` 260초, `configsync` 219초다 |
| `python3 mutate4.py mutation3-raw.txt`(기준 실행 7개, 변형 29개) | `git archive 4070a6b`의 사본 | 도구 0. 실행마다의 `exit`와 `verdict`를 본다 | `mutation3-output.txt`, `mutation3-summary.txt`, `mutation3-tool.txt` |
| `python3 moved.py moved-raw.txt`(자리 21곳, 그 package의 `go test -tags integration -count=1 -p 1 -timeout 30m`) | commit 전의 작업 tree의 사본(test가 아닌 Go code는 `4070a6b`와 같다: `store.go`의 주석 한 줄의 줄바꿈만 다르다) | 도구 0 | `moved-text-summary.txt` |
| 재현용 test(`go test -run 'TestRepro…'`), 그리고 P-4의 `go test -tags integration -count=1 -p 1 -timeout 30m ./internal/configrepo/` | `git archive cb27984`의 사본 | 0(재현용 test는 관찰한 것을 출력만 한다) | `reproductions-3.txt` |
| `bash pairing.sh`, `python3 racewatch.py 400`(git 2.56.1, 저장소 밖의 임시 directory) | 저장소와 무관 | 0, 0 | `git-pairing-run.txt`, `pack-arrival-run.txt`(script와 출력) |
| `mise exec -- make docs-check`, `git diff --check`(이 문서를 쓴 뒤) | 이 문서를 담을 tree | 0, 0 | 출력 파일 없음 |

통합 test의 PostgreSQL은 `scripts/test-integration.sh`가 띄우고 지운 container다(label `aeos.owner=p1-004b-fix`). 옮긴 글의 변형과 P-4의 재현에 쓴 PostgreSQL은 같은 image로 내가 띄운 container이고 끝난 뒤 지웠다. 끝난 뒤 그 label의 container는 0개다. 다른 agent의 container는 건드리지 않았다. 출력 파일에서 worktree의 절대 경로를 `<worktree>`로, 임시 directory의 경로를 `<scratch>`·`<tmp>`로 바꿨고 줄 끝 공백을 지웠다. 그 밖은 그대로다. `context/ACTIVE_TASKS.yaml`, `context/HANDOFF.md`, `context/PROJECT_STATUS.md`는 이번에 고치지 않았다(조정자의 지시): 그 문서들은 2차까지의 상태를 적고 있다.

### 확인하지 못한 것 (3차)

- **이 3차 수정에 대한 독립 리뷰.** 두 reviewer 모두 아직 보지 않았다. 위 표의 "고침"은 고친 쪽의 말이고, 결함을 닫는 것은 reviewer다.
- CI: push하지 않았으므로 `4070a6b`의 CI 결과가 없다.
- `make check`의 `(cached)` 11줄은 이 수정이 건드리지 않은 package다. cache를 끈 `make check`는 따로 돌리지 않았다(통합 test는 `-count=1`로 돌았다). `make test-e2e`와 `make contract-breaking`은 돌리지 않았다: `git diff --stat cb27984 4070a6b -- api db web`이 비어 있다.
- M-7: OS keychain은 test에서 mock이다. 실제 keychain(macOS Keychain, Secret Service)에서 옛 항목이 지워지는지는 보지 않았다. `worker.json`을 읽을 수 없는 경우와 key 위치가 꼴에 맞지 않는 경우에는 옛 key가 남는다(ADR-024 한계 17).
- M-4: pack이 들어오는 순간의 `store.unreadable`(ADR-024 한계 18)이 올리기가 겹칠 때 실제로 나오는지는 test로 만들어 보지 않았다. 잰 것은 git이 `.pack`과 `.idx`에 이름을 주는 순서뿐이다. pack과 index가 함께 빠진 것은 서버가 알 수 없다(한계 11).
- M-6: 저장소를 만드는 명령은 git 2.56.1에서만 해 봤다. 다른 OS 사용자로 만든 경우, mount가 빠진 volume 위에 만든 경우는 test에 없다(사람이 확인할 일로 runbook에 적었다). 실제 서버 process·Worker·DB 사이에서 처음부터 끝까지 해 본 것이 아니다(2차와 같다).
- L-11: 자기 type이나 자기 interface 뒤에 logger를 둔 호출은 읽는 test가 보지 못한다(지금 code에는 없다. 한계 7의 (라)).
- P-1: 옮긴 글의 변형에서 test가 통과한 16곳에는 그 길을 막는 test가 없다. 더하지 않았다(리뷰의 결함은 문서의 문장이었다).
- P-3: git이 해가 없는 경고를 표준 오류에 쓰는 환경이 실제로 있는지 확인하지 못했다.
- 2차의 "확인하지 못한 것" 가운데 그대로인 것: N-4의 부하 test, L-9의 빈도, 다른 git version, root로 도는 서버, 1차의 L-1·L-2의 숫자.

## 넷째 리뷰의 결함과 조치 · 2026-12-22

3차 수정(`cb27984..31f43ec`)을 두 reviewer가 봤다. 판정은 받은 그대로다.

| reviewer | 본 범위 | 판정 |
|---|---|---|
| Codex(교차 공급자 reviewer) | `cb27984..31f43ec`(전체 `9007a00..31f43ec`의 문맥에서) | **FAIL**: medium 1(M-8), low 5(L-14–L-18) |
| Claude Code, 새 문맥(같은 공급자의 새 문맥 reviewer. 1차–3차를 본 reviewer와 같다) | `cb27984..31f43ec` | **PASS**: high 0, medium 0, low 3(Q-1–Q-3) |

Codex는 3차의 M-4, M-6, L-12를 닫았고 M-7, L-11, L-13은 보고된 경우에 대해 닫았다(새로 낸 M-8, L-14, L-17이 그 이웃이다). 통과는 둘 다 high·medium이 없는 것이므로 한 번 더 고쳤다. 고친 것은 Claude Code의 session이다: 앞서 고치던 session이 사용 한도로 멈추며 commit하지 않은 변경 여섯 파일(M-8의 code와 test, L-18·Q-2·L-14의 test, L-16의 test helper, L-17의 표 읽기)을 남겼고, 이어받은 session이 그것을 읽어 그대로 두고 runbook·ADR·configrepo의 test와 나머지를 더해 한 commit `e225fb9`로 만들었다. **이 4차 수정은 아직 어느 reviewer도 보지 않았다.** 아래의 확인은 모두 고친 쪽의 자체 검증이다. 결정과 버린 대안은 [ADR-024](../../../docs/adr/ADR-024.md)의 "넷째 리뷰 뒤에 정한 것" 17–22, 한계는 17–20에 있다.

결함의 재현: 고치기 전의 동작을 되살린 변형(아래 표의 "되돌린 변형")을 `e225fb9`의 사본에 넣어 새 test가 실패하는 것으로 확인했다. 31f43ec 자체에서 재현용 test를 따로 돌리지는 않았다. L-17은 31f43ec의 표 읽기를 되살리고 reviewer의 세 행을 runbook에 넣은 사본에서 `TestTheRunbookNamesEveryClass`가 통과하는 것(SURVIVED)으로 재현했다.

| 결함 | 조치 | 무엇을 했나 | 되돌린 변형 → 결과 |
|---|---|---|---|
| M-8 (Codex, medium) `--replace` 없이 다른 등록의 key·인증서를 지울 수 있다 | 고침(code) | `internal/worker/enroll.go`, `state.go`: `Enroll`은 `worker.json`을 한 번 읽고(`readRecord`) 그 한 번에서 등록해도 되는지(`decodeState`)와 지울 key(`replacedKey(record, o.Replace)`)를 함께 얻는다. `--replace`가 아니면 지울 key가 없다. 두 번째 읽기가 실패해 지울 것을 잃는 경우도 함께 없어졌다. 새 test `TestAnEnrollmentRemovesOnlyTheKeyItWasAskedToReplace`: 첫 읽기 바로 뒤에 다른 등록을 끝까지 돌리고(`readStateFile`을 바꿔 끼움) 보관 둘 × `--replace` 유무에서 다른 등록의 key·인증서가 내용까지 그대로인지, 이 등록이 기록되고 쓰이는지, 둘 다 바꾸라고 받은 옛 key만 없어졌는지 본다. `replacedKey`의 표 test는 `--replace` 없이 언제나 빈 값인지도 본다. 지우는 범위는 넓히지 않았다(전과 같거나 좁다). 동시 등록에서 다른 쪽의 key가 남는 것은 ADR-013 한계 23 그대로이고 ADR-024 한계 17에 적었다 | `M8-second-reading-as-before`(31f43ec처럼 다시 읽음), `M8-second-reading-with-replace-only` → 새 test 실패(네 경우 또는 `--replace` 두 경우에서 "the other enrollment's key is as it was: false"). `M8-no-replace-gate` → `TestReplacingAnEnrollmentThatCannotBeLoaded` 실패 |
| L-14 (Codex, low) 다시 접속하면 실패 줄의 기억이 비워진다 | 고침(문서). code는 그대로 | 기억이 접속(`Syncer`)마다 새로 생긴다는 것을 runbook "log의 오류 분류", ADR-024 결정 15·21, 한계 20에 적었다. `TestAFailureIsForgottenWhenItIsOverAndByANewSyncer`의 뒷부분이 새 `Syncer`에서 계속되는 실패가 한 번 더, 한 번만 남는 것을 고정한다. 기억을 process에 두는 쪽을 버린 까닭은 결정 21 | 문서의 결함이므로 변형 없음 |
| L-15 (Codex, low) PC의 pack으로 되돌리면 옛 index가 짝 없이 남는다 | 고침(문서와 test) | runbook `store.unreadable` 항목: `.pack`이 없는 `.idx`는 그것이 담았던 객체를 `git show-index --object-format=sha1 < … \| cut -d' ' -f2 \| git -C … cat-file --batch-check`로 본 뒤 `mv … <aside>/`로 저장소 밖에 옮긴다. 명령은 `spectest`의 상수와 글자 그대로 같고 test가 runbook에서 확인한 뒤 실행한다. 새 test `TestAPackAndAnIndexThatAreNoPairAreMendedAsTheRunbookSays`: 둘째 게시의 pack을 지우고 그 commit을 client의 저장소에서 runbook대로 꺼내 넣으면(다른 이름의 pack이 된다는 것도 본다) 그 commit은 받을 수 있지만 없는 commit의 받기·rollback은 두 번 물어도 `store.unreadable` → 옮긴 뒤에는 `ErrUnknownCommit`·`store.commit_missing`, 옛 index가 담은 객체는 모두 저장소에 있다 | `L15-index-copied-not-moved`, `L15-runbook-without-set-aside` → 새 test 실패 |
| L-16 (Codex, low) 저장소를 만드는 명령이 git의 환경 변수를 물려받는다 | 고침(문서와 test) | runbook: 복구 명령은 `env -i PATH="$PATH" /bin/sh`로 연 shell에서 친다. 저장소를 만드는 명령에 `--object-format=sha1`. `spectest.runner`는 `GIT_DIR`, `GIT_OBJECT_DIRECTORY`, `GIT_TEMPLATE_DIR`, `GIT_CONFIG_COUNT`(…`core.sharedRepository`, `init.defaultBranch`), `GIT_DEFAULT_HASH=sha256`, `HOME`의 git 설정(`init.defaultObjectFormat=sha256`, `init.templateDir` 등)을 둔 shell에서 runbook의 방법 그대로 친다(`Recover`, `MakeRepository`, `IndexAgain`, `SetAside` 모두). `TestAScopeWithoutARepositoryIsMendedAsTheRunbookSays`는 그 shell 없이 `GIT_DEFAULT_HASH=sha256`과 사용자 설정만 있는 shell에서 만든 저장소도 서버의 것과 `HEAD`·`config`가 같은지 본다 | `L16-no-object-format`(runbook과 상수 함께) → `TestAScopeWithoutARepository…` 실패. `L16-not-in-the-clean-shell`, `L16-runbook-without-the-shell` → runbook을 쓰는 test 셋 모두 실패 |
| L-17 (Codex, low) 표 test가 `\|` 없는 행, 첫 칸이 `-`·`:`인 행을 지나친다 | 고침(test) | `internal/telemetry/class_test.go`의 `tableRows`: `errorClass` 머리줄 하나, 바로 다음 줄의 같은 칸 수의 구분줄, 그 뒤 빈 줄까지 모든 줄이 `\|`로 시작·끝나고 칸 수가 같으며 첫 칸이 code로 적은 분류 하나. 절의 다른 곳에 표의 줄이 있으면 실패. `TestTheRunbooksTableIsReadWhole`: 받는 표 다섯, 거절하는 표 스물일곱 | 31f43ec의 읽기 + reviewer의 세 행 → `TestTheRunbookNamesEveryClass` 통과(재현, SURVIVED 셋). 지금 읽기 + 세 행 → 셋 다 실패. 31f43ec의 읽기만 → `TestTheRunbooksTableIsReadWhole` 실패 |
| L-18 (Codex, low) 증거가 test의 확인보다 넓게 적었다 | 고침(test) | `TestReplacingAnEnrollmentThatCannotBeLoaded`: 거절된 `--replace` 뒤 옛 key와 인증서를 **내용까지** 견주고(전에는 이름·mode·있음만), plane이 받은 서명 요청의 공개 key에서 거절된 시도의 key id를 얻어 그 key와 인증서가 파일·keychain(mock) 어디에도 없는지 본다. 비밀값은 견주기만 하고 출력하지 않는다(실패 문장은 같은가/있는가의 bool만 싣는다). 3차 증거 README의 그 문장은 기록이므로 고치지 않았다: 그 문장이 맞는 것은 이 commit부터다 | `L18-refused-key-kept` → 여러 test 실패. `L18-refused-keychain-key-kept`(keychain에서만 남김: 파일 목록으로는 보이지 않는다) → `TestReplacingAnEnrollmentThatCannotBeLoaded`만 실패(`the key of the refused replacement is kept in "os": true`) |
| Q-1 (Claude, low) 끊긴 게시가 남긴 index 없는 pack은 저절로 풀리지 않는데 문서는 한 번뿐이라 한다 | 고침(문서와 test). code는 그대로 | runbook `store.unreadable` 항목: 짝이 깨지는 까닭에 끊긴 게시를 더하고, 짝이 깨진 채로는 풀리지 않으며 되풀이되면 짝을 보라고 적었다. 고치는 명령 `git -C repos/<tenant>/<scope>.git index-pack objects/pack/pack-<hash>.pack`. ADR-024 결정 12에 한 줄, 결정 19(서버가 짝 없는 pack을 치우지 않는 까닭), 한계 18. 같은 새 test의 앞부분: index를 지운 뒤 없는 commit을 두 번 물어도 `store.unreadable` → runbook의 명령 → 짝이 맞고 답이 돌아온다. reviewer가 잰 비율(1,500번에 27번)은 reviewer의 측정으로 인용했고 다시 재지 않았다 | `Q1-index-not-made-again`(명령을 `verify-pack`으로, runbook과 상수 함께) → 새 test 실패 |
| Q-2 (Claude, low) 보고가 닿지 않은 채 끝난 실패를 잊는 자리에 test가 없다 | 고침(test) | `TestAFailureIsForgottenWhenItIsOverAndByANewSyncer`의 앞부분: 보고가 실패하는 look에서 거절 → head가 돌아와 끝남(보낼 것이 없는 look) → 다시 거절이면 두 줄 | `Q2-forgotten-only-after-a-report-is-sent`(reviewer의 B6) → 새 test 실패(`logged 1 times in all, want 2`) |
| Q-3 (Claude, low) context 문서 셋이 낡았다 | 이번에 고치지 않음(조정자의 지시) | `context/ACTIVE_TASKS.yaml`, `context/HANDOFF.md`, `context/PROJECT_STATUS.md`는 조정하는 세션이 복구 branch를 만들 때 다시 쓴다. 그 문서들은 여전히 2차까지의 상태를 적고 있다 | — |

### 변형 결과 (4차)

도구는 `mutation4-tool.txt`(`mutate5.py`와 31f43ec의 표 읽기), 결과는 `mutation4-summary.txt`(변형마다 한 줄), `mutation4-output.txt`(실행마다 명령·종료 상태·판정·실패한 test와 출력 전체). `git archive e225fb9`로 뜬 사본에서 돌렸다. 명령은 변형이 닿는 package의 해당 test만 고른 `go test -count=1 -p 1 -timeout 30m -run '…'`(configrepo·configsync는 `-tags integration`)이다.

- 변형 없는 기준 실행: 명령 5개 모두 종료 상태 0(keychain 변형을 따로 돌릴 때의 기준 실행 1개도 0).
- 변형 16개: **KILLED 16, SURVIVED 0.** 재현 3개(31f43ec의 표 읽기 + reviewer의 행): 셋 다 SURVIVED, 곧 그 결함이 31f43ec에 있었다는 재현이다.
- `M8-no-replace-gate`는 `Enroll`의 동작으로는 드러나지 않는다: 한 번 읽는 지금 구조에서 `--replace` 없이 넘어가는 길은 기록이 없을 때뿐이어서 지울 key가 원래 없다. 그 gate는 이중의 막음이고, 잡는 것은 `replacedKey`의 표 test다.

### 실행한 명령 (4차)

worktree `.claude/worktrees/P1-004B-1`, commit `e225fb9`(4차 수정)에서. 세 검사를 시작할 때 `git status`는 깨끗했다(출력 파일의 첫 줄에 commit과 바뀐 파일 수 0이 있다. 추적하지 않는 `.pnpm-store/`는 수에 넣지 않았다). 이 문서와 아래 출력 파일들은 그 뒤의 commit에 있다.

| 명령 | 어디서 | 종료 상태 | 출력 |
|---|---|---|---|
| `mise exec -- make check` | `e225fb9` | 0 | `make-check-4.txt`. web 74건, Go test의 `ok` 21줄 가운데 13줄은 `(cached)` |
| `mise exec -- make docs-check` | `e225fb9` | 0 | `make-docs-check-4.txt` |
| `GOFLAGS='-count=1 -timeout=20m' AEOS_TEST_OWNER=p1-004b-fix mise exec -- make test-integration` | `e225fb9` | 0 | `make-test-integration-4.txt`. PostgreSQL 18.7(digest로 고정한 image), `ok` 21줄, `(cached)` 없음, 실패 없음. 가장 오래 걸린 것은 `configrepo` 562초, `configsync` 489초(같은 host에서 다른 검증이 함께 돌았다. CI의 한도는 package마다 20분) |
| `python3 -X utf8 mutate5.py …`(기준 실행 5개, 변형 15개, 재현 3개), 이어서 keychain 변형 1개(합쳐 변형 16개. 5차 리뷰의 L-25로 "변형 16개, 이어서 1개"를 고쳤다) | `git archive e225fb9`의 사본 | 도구 0, 0 | `mutation4-output.txt`, `mutation4-summary.txt`, `mutation4-tool.txt` |
| `mise exec -- make docs-check`, `git diff --check`(이 문서를 쓴 뒤) | 이 문서를 담을 tree | 0, 0 | 출력 파일 없음 |
| 개발 중의 package 단위 test(`go test -count=1 ./internal/worker/ ./internal/telemetry/`, configrepo·configsync의 해당 test만) | 작업 tree | 0 | 출력 파일 없음 |

출력 파일에서 scratch directory의 경로를 `<scratch>`로, 임시 directory를 `<tmp>`로 바꿨고 줄 끝 공백을 지웠다. `mutation4-output.txt`에서는 들여쓰기의 공백 뒤 tab을 공백 넷으로 바꿨다(git config의 줄). 그 밖은 그대로다. 출력에 나오는 key id와 server pin은 공개 key·공개 인증서의 hash이고 비밀값이 아니다. private key와 인증서의 내용은 어느 출력에도 없다(test는 견주기만 한다).

### 확인하지 못한 것 (4차)

- **이 4차 수정에 대한 독립 리뷰.** 두 reviewer 모두 아직 보지 않았다. 위 표의 "고침"은 고친 쪽의 말이고, 결함을 닫는 것은 reviewer다.
- CI: push하지 않았으므로 `e225fb9`의 CI 결과가 없다. `make test-e2e`와 `make contract-breaking`은 돌리지 않았다: `git diff --stat 31f43ec e225fb9 -- api db web`이 비어 있다.
- M-8: 실제 두 process가 같은 state directory에서 동시에 등록하는 것은 돌려 보지 않았다. test는 한 process 안에서 순서를 정해 끼운 것이다. 실제 OS keychain(macOS Keychain, Secret Service)은 test에서 mock이다.
- L-16: runbook의 shell(`env -i … /bin/sh`)은 `/bin/sh`가 있는 OS의 것이다. Windows PC에서 꺼내는 명령은 해 보지 않았다. test가 넣어 본 환경 변수는 위의 것뿐이고, git이 읽는 다른 변수는 넣어 보지 않았다(`env -i`가 모두 지운다는 것은 그 명령의 뜻이다).
- L-15·Q-1: 실제 서버 process에서 게시가 끊겨 index 없는 pack이 남는 것은 내가 재지 않았다(reviewer의 측정을 인용했다). test는 index를 지워서 그 상태를 만든다. git 2.56.1 밖의 version에서 `show-index --object-format`은 해 보지 않았다.
- L-14: 기억을 process에 두는 쪽은 만들지 않았다(문서를 고쳤다). 접속이 자주 끊기는 Worker는 접속마다 한 줄을 남긴다.
- 3차의 "확인하지 못한 것" 가운데 그대로인 것: 한계 18의 겹치는 올리기, N-4의 부하 test, L-9의 빈도, root로 도는 서버, 실제 서버·Worker·DB 사이에서 복구 절차를 처음부터 끝까지 해 보는 것, 1차의 L-1·L-2의 숫자.

## 다섯째 리뷰의 결함과 조치 · 2026-12-22

4차 수정과 그 증거(`31f43ec..47465ad`)를 두 reviewer가 봤다. 판정은 받은 그대로다.

| reviewer | 본 범위 | 판정 |
|---|---|---|
| Codex(교차 공급자 reviewer) | `31f43ec..47465ad`(전체 `9007a00..47465ad`의 문맥에서) | **FAIL**: medium 4(M-9–M-12), low 7(L-19–L-25) |
| Claude Code, 새 문맥(같은 공급자의 새 문맥 reviewer) | `31f43ec..47465ad` | **PASS**: high 0, medium 0, low 2(R5-1, Q-3) |

통과는 둘 다 high·medium이 없는 것이므로 한 번 더 고쳤다. 고친 것은 Claude Code의 다른 session이고, 두 보고서만 받았다. 수정은 commit 넷이다: `0e1121b`(code·test·문서), `cef4515`(M-10·M-11의 test를 넓힘), `31bae64`(ADR-024 결정 25에 한 자리를 더함), `003687c`(lock test의 `run`에 기한: 아래 "변형 결과"). **이 5차 수정은 아직 어느 reviewer도 보지 않았다.** 아래의 확인은 모두 고친 쪽의 자체 검증이다. 결정과 버린 대안은 [ADR-024](../../../docs/adr/ADR-024.md)의 "다섯째 리뷰 뒤에 정한 것" 23–28, 한계는 7(다)·17·21–23에 있다.

결함마다 그 결함이 속한 **종류**를 닫으려 했다. 종류와 그 범위:

- 자격 증명과 `worker.json`을 읽고 쓰는 명령(M-12): `enroll`과 `trust-server`는 state directory의 lock을 혼자, `run`의 시작·`config history`·`config rollback`·`status`는 함께 잡는다. 그 밖에 `worker.json`을 읽거나 쓰는 code가 없다는 것은 호출하는 곳을 찾아 확인했다(ADR-024 결정 23). 이미 돌고 있는 `run`, 손으로 고치는 것, Unix가 아닌 OS는 범위 밖이다(한계 17·21).
- Worker의 명령이 출력하는 server의 글(M-11): 등록의 거절·응답의 이름·답이 없는 등록의 오류·server 주소·config 명령의 gRPC 오류·rollback 거절의 규칙과 경로. 이미 걸러지던 자리도 결정 25에 적었다. `controlplane`과 web console은 범위 밖이다(한계 22).
- 등록의 지우기(M-10): `Enroll`의 지우기와 `auto` 보관의 keychain 지우기가 모두 한 곳을 지나고, 지우지 못한 것은 key id로 말한다(결정 24).
- runbook의 옮기거나 이어 치는 명령(M-9, L-19, L-24): 옮기는 명령은 하나(짝 없는 index)이고 대상이 맞는지 먼저 본다. 지우는 명령은 없다. pipe를 없애고 `&&`와 `umask 077`(결정 26). 지우는 범위는 넓히지 않았다.

| 결함 | 조치 | 무엇을 했나 | 되돌린 변형 → 결과 |
|---|---|---|---|
| M-9 (Codex, medium) 복구가 되살린 pack의 index를 옮길 수 있다 | 고침(runbook과 test) | `RunbookSetAside`: `pack-<hash>.pack`이 있으면 옮기지 않고 그렇다고 말한다. 새 test `TestAnIndexWhosePackComesBackByItsNameStays`(첫 revision의 pack을 지우고 runbook대로 되살리면 이름이 같은 pack이 된다는 것까지 본다)와 `TestAnIndexIsSetAsideOnlyWithoutItsPack` | `M9-index-set-aside-whatever`(47465ad처럼 언제나 옮김, runbook과 상수 함께) → KILLED |
| M-10 (Codex, medium) 실패한 등록이 지우지 못한 자격 증명을 말하지 않는다 | 고침(code) | `internal/worker/enroll.go`의 `cleanup`과 `*LeftCredentials`, `keystore.go`의 auto 보관. 성공한 `enroll`은 `Warning: …`과 종료 상태 0. 새 test `TestEnrollSaysWhatItCouldNotRemove`(거절 뒤의 새 key, 바꾼 옛 key, 바꾼 옛 인증서, keychain이 놓지 않는 key) | `M10-refused-key-not-reported`, `M10-old-key-not-reported`, `M10-old-certificate-not-reported`, `M10-keychain-copy-kept`(47465ad처럼) → 모두 KILLED |
| M-11 (Codex, medium) 등록의 응답이 등록 code를 CLI 출력에 싣게 할 수 있다 | 고침(code) | 결정 25의 (가)–(바). 새 test `TestTheServerCannotHaveTheWorkerPrintTheCode`(code를 되돌려 보내는 server, gateway를 지난 rollback 거절, 오류 값) | `M11-refusal-in-the-servers-words`, `M11-name-not-checked`, `M11-name-may-hold-the-code`, `M11-unreached-in-its-own-words`, `M11-address-as-before`, `M11-status-message-back`, `M11-violations-as-answered`, `M11-name-not-checked-when-read` → 모두 KILLED |
| M-12 (Codex, medium) 동시의 `trust-server`가 지워진 자격 증명을 가리키는 기록을 되살린다 | 고침(code) | `internal/worker/lock.go`, `lock_unix.go`, `lock_other.go`와 그것을 거치는 명령들. 새 test `TestTrustServerDoesNotUndoAnEnrollment`(reviewer의 순서), `TestEveryCommandOfAStateDirectoryTakesItsLock`. `TestAnEnrollmentRemovesOnlyTheKeyItWasAskedToReplace`는 lock에 맞춰 다시 썼다(다른 등록이 기다린다) | `M12-trust-server-without-the-lock`, `M12-enroll-without-the-lock`, `M12-status-without-the-lock`, `M12-run-and-config-without-the-lock`, `M12-writers-share-the-lock` → 모두 KILLED |
| L-19 (Codex, low) 복구의 pipe가 앞 단계의 실패를 감춘다 | 고침(runbook과 test) | `RunbookTakeOut`, `RunbookWhatItHeld`: 단계마다 파일, `&&`. 새 test `TestTheRunbooksCommandsStopAtTheStepThatFailed`(없는 commit, 잘린·머리가 틀린·빈 index) | `L19-take-out-in-a-pipeline`, `L19-what-it-held-in-a-pipeline` → KILLED |
| L-20 (Codex, low) 짝 없는 index의 test가 목록 전체를 보지 않는다 | 고침(test) | `internal/configrepo/store_test.go`: 고장 내기 전에 index의 객체 목록을 읽어 두고 runbook의 출력과 집합으로 견준다 | `L20-list-cut-short`(목록을 한 줄로, runbook과 상수 함께) → KILLED |
| L-21 (Codex, low) 등록해도 되지 않는 경우의 test가 없다 | 고침(test) | 새 test `TestEnrollDoesNotTakeTheDirectoryOfARecordItCannotRead`(읽을 수 없는 기록 다섯 가지) | `L21-unreadable-record-taken` → KILLED |
| L-22 (Codex, low) runbook의 재등록 명령에 `--server`가 없다 | 고침(runbook과 test) | runbook의 `aeos-worker enroll` 명령 모두에 `--server`·`--server-fingerprint`. 새 test `TestTheRunbooksEnrollCommandsRun`이 runbook에서 꺼내 돌린다 | `L22-runbook-enroll-without-server` → KILLED |
| L-23 (Codex, low) 감사 export 예시가 소유자 접속을 적지 않는다 | 고침(문서) | runbook "감사 기록의 검증": `AEOS_OWNER_DATABASE_URL`을 명령줄에 적지 않고 shell에 넣는 법과 끝난 뒤 지우는 것. 이 절차를 치는 test는 없다 | 문서의 결함이므로 변형 없음 |
| L-24 (Codex, low) 꺼낸 pack이 느슨한 mode를 물려받을 수 있다 | 고침(runbook과 test) | 꺼내는 명령에 `umask 077`. test는 `umask 022`의 shell에서 치고 꺼낸 파일의 mode를 본다 | `L24-no-umask` → KILLED |
| L-25 (Codex, low) 4차 명령 기록이 keychain 실행을 두 번 셌다 | 고침(증거) | 위 "실행한 명령 (4차)"의 그 행을 "변형 15개, 이어서 keychain 변형 1개(합쳐 16개)"로 고쳤다. `mutation4-summary.txt`에서 다시 셌다: 별도 실행 앞의 KILLED 15, 재현 SURVIVED 3, 별도 실행의 KILLED 1 | 증거의 결함이므로 변형 없음 |
| R5-1 (Claude, low) `worker.json`을 쓰지 못한 등록이 옛 key를 남기는 것을 지키는 test가 없다 | 고침(test) | 새 test `TestAReplacementThatCannotBeRecordedKeepsTheOldKey` | `R51-old-key-removed-before-the-record`(reviewer의 E4) → KILLED |
| Q-3 (Claude, low) context 문서 셋이 낡았다 | 이번에 고치지 않음(조정자의 지시) | `context/ACTIVE_TASKS.yaml`, `context/HANDOFF.md`, `context/PROJECT_STATUS.md`는 손대지 않았다 | — |

### 변형 결과 (5차)

도구는 `mutation5-tool.txt`(`mutate6.py`), 결과는 `mutation5-summary.txt`(변형마다 한 줄), `mutation5-output.txt`(실행마다 명령·종료 상태·판정·실패한 test와 출력 전체). `git archive 003687c`로 뜬 사본에서 돌렸다. 명령은 변형이 닿는 package의 해당 test만 고른 `go test -count=1 -p 1 -timeout 30m -run '…'`이다.

- 변형 없는 기준 실행: 명령 9개 모두 종료 상태 0.
- 변형 25개: **KILLED 25, SURVIVED 0.** 도구의 종료 상태 0.
- 처음에는 `cef4515`의 사본에서 돌렸다. `M12-run-and-config-without-the-lock`에서 lock을 기다리지 않는 `run`이 접속해서 계속 돌아, test가 실패하지 않고 30분 한도까지 멈춰 있었다. 그 실행을 11분쯤에 멈췄고(그때까지 끝난 변형 셋은 KILLED) 결과로 쓰지 않았다. test의 `run`에 10초 기한을 준 `003687c`에서 처음부터 다시 돌린 것이 위의 결과다.

### 실행한 명령 (5차)

worktree `.claude/worktrees/P1-004B-1`, commit `003687c`(마지막 code commit)에서. 세 검사를 시작할 때 `git status`는 깨끗했다(출력 파일의 첫 줄에 commit과 바뀐 파일 수 0이 있다. 추적하지 않는 `.pnpm-store/`는 수에 넣지 않았다). 이 문서와 아래 출력 파일들은 그 뒤의 commit에 있다.

| 명령 | 어디서 | 종료 상태 | 출력 |
|---|---|---|---|
| `mise exec -- make check` | `003687c` | 0 | `make-check-5.txt`. web 74건, Go test의 `ok` 22줄 가운데 13줄은 `(cached)`. 변형 실행과 같은 때에 돌았다 |
| `mise exec -- make docs-check` | `003687c` | 0 | `make-docs-check-5.txt`(`31bae64`에서 한 번 더 돌려 0이었다. 그 출력은 덮어썼다) |
| `GOFLAGS='-count=1 -timeout=20m' AEOS_TEST_OWNER=p1-004b-fix mise exec -- make test-integration` | `003687c` | 0 | `make-test-integration-5.txt`. PostgreSQL 18.7, `ok` 22줄, `(cached)` 없음, 실패 없음. 가장 오래 걸린 것은 `configrepo` 465초, `configsync` 172초. 끝난 뒤 label `aeos.owner=p1-004b-fix`인 container는 0개. 이 실행이 도는 동안 이 문서의 4차 표 한 줄(L-25)을 고쳤다: 추적하는 파일이지만 test가 읽지 않는 증거 문서다 |
| `python3 -I mutate6.py …`(기준 실행 9개, 변형 25개) | `git archive 003687c`의 사본 | 0 | `mutation5-output.txt`, `mutation5-summary.txt`, `mutation5-tool.txt` |
| `mise exec -- make docs-check`, `git diff --check`(이 문서를 쓴 뒤) | 이 문서를 담을 tree | 0, 0 | 출력 파일 없음 |
| 개발 중의 package 단위 test(`go test -count=1 ./internal/worker/ ./cmd/worker/ ./internal/configspec/...`, configrepo·configsync의 해당 test만, `GOOS=windows`·`GOOS=linux`의 `go vet`) | 작업 tree | 0(처음 한 번 `./internal/worker/`가 실패: 내가 넣은 UTF-8이 아닌 이름의 경우가 JSON에서 U+FFFD로 바뀌어 성립하지 않았다. 그 경우를 뺐다) | 출력 파일 없음 |

출력 파일에서 worktree의 경로를 `<worktree>`로 바꿨고 줄 끝 공백을 지웠다. 그 밖은 그대로다. 출력에 나오는 `aaaa-bbbb-…`는 test의 고정된 가짜 등록 code이고, key id와 server pin은 공개 key·공개 인증서의 hash다. private key와 인증서의 내용, 실제 등록 code는 어느 출력에도 없다.

### OpenTelemetry 의존성의 근거

`go.mod`의 `go.opentelemetry.io/otel`, `/sdk`, `/trace` v1.48.0(직접)과 `/log`, `/metric` v1.48.0, `go.opentelemetry.io/auto/sdk` v1.2.2(간접)는 이 task의 `9007a00..` 범위에서 더해졌다. [ADR-009](../../../docs/adr/ADR-009.md)의 표 A에 `go.opentelemetry.io/otel`, `/sdk`, `/exporters/otlp/otlptrace/otlptracegrpc` v1.48.0, P1-004B, "trace"가 있고, 그 승인은 `context/PROJECT_STATUS.md`의 "사용자가 PR #8(P1-000, `dc3b34a`)을 merge했다. P1-000 DONE, ADR-009 승인"이다(ADR-009 본문의 상태 줄은 아직 "제안 (사용자 승인 대기)"이다). 표 A에 없는 것: `go.opentelemetry.io/otel/trace`는 따로 적히지 않았고, 간접 의존성(`otel/log`, `otel/metric`, `auto/sdk`, `go-logr`, `cespare/xxhash`, `google/uuid`)은 ADR-009가 "전이 의존성의 라이선스는 확인하지 않았다"고 적은 범위다. 표 A의 `otlptracegrpc`와 `otelhttp`·`otelgrpc`(v0.73.0)는 `go.mod`에 없다. 이번 수정은 의존성을 더하거나 빼지 않았다.

### 확인하지 못한 것 (5차)

- **이 5차 수정에 대한 독립 리뷰.** 두 reviewer 모두 아직 보지 않았다. 위 표의 "고침"은 고친 쪽의 말이고, 결함을 닫는 것은 reviewer다.
- CI: push하지 않았으므로 `003687c`의 CI 결과가 없다. `make test-e2e`와 `make contract-breaking`은 돌리지 않았다: `git diff --stat 47465ad 003687c -- api db web`이 비어 있다.
- M-12: 실제 두 process가 같은 state directory를 두고 다투는 것은 돌려 보지 않았다(test는 한 process 안에서 lock을 잡아 두고 명령을 부른다. `flock`은 같은 process의 다른 fd 사이에서도 막는다). Linux에서 돌리지 않았다(macOS에서만, `GOOS=linux go vet`은 통과). network file system은 해 보지 않았다.
- M-10: 실제 OS keychain이 지우기를 거절하는 경우는 mock으로 만든 것이다.
- M-11: HTTP/2 GOAWAY의 debug 글처럼 fake로 만들 수 없는 글은 오류 값을 직접 넣어 봤다.
- L-19·L-24·M-9: Linux의 `/bin/sh`(dash)에서 runbook의 명령을 치지 않았다(ADR-024 한계 23).
- L-23: 소유자 접속을 넣는 절차를 치는 test는 없다.
- 4차의 "확인하지 못한 것" 가운데 그대로인 것: 실제 서버 process에서 끊긴 게시, 다른 git version, Windows PC에서 꺼내는 명령, 1차의 L-1·L-2의 숫자.

## 여섯째 리뷰의 결함: 분류와 범위 줄이기 · 2026-12-22

5차 수정과 그 증거(`47465ad..2702c8a`)를 세 보고서가 봤다. 판정은 받은 그대로다.

| reviewer | 본 범위 | 판정 |
|---|---|---|
| Codex(교차 공급자), Part A: 앞 결함의 닫힘·runbook·증거 | `47465ad..2702c8a` | **FAIL**: medium 3(M-11 남음, M-13, M-14), low 9(L-21, L-26–L-33). M-9·M-10·M-12, L-19·L-20·L-22–L-25는 닫힘(M-10은 "원래의 실패에 대해", M-12는 "지원하는 Unix에서") |
| Codex(교차 공급자), Part B: 새 code | `47465ad..2702c8a` | **FAIL**: medium 8(B-M1–B-M8), low 11(B-L1–B-L11) |
| Claude Code, 새 문맥(같은 공급자) | `47465ad..2702c8a` | **PASS**: low 4(R6-1, R6-2, R6-3, Q-3)와 관찰 하나(좁힌 server 주소 검사가 이미 있는 `worker.json`에도 걸린다) |

Codex의 리뷰는 한 번에 하면 그쪽 안전 필터에서 끊겨 조정자가 둘로 나눠 돌렸다. 겹치는 것: M-11 ≈ B-M5(+B-M7), M-13 ≈ B-M1, M-14 ≈ B-M4, L-26 ≈ B-L9, L-33 ≈ B-L10, L-29 ≈ R6-3, M-11의 A ≈ R6-2.

조정자의 지시(2026-12-22)대로 **고치기 전에** 열린 결함을 나눴다. 기준:

- (가) 이 task가 처음 넣은 동작(수용 기준 셋 "감사 행을 고치면 검증 실패, API에서 Worker stream까지 trace 연결, span·log에 비밀값 없음"에 필요한 것)의 결함.
- (나) 3–5차 수정이 수용 기준 밖에서 더한 강화의 결함. 그 강화가 고치려던 원래 결함이 이 task가 넣은 것인지, main에 이미 있던 동작인지를 함께 적는다.
- (다) 이 task가 바꾸지 않은, main에 이미 있는 동작의 결함.

"main"은 Worker·runbook에 대해서는 이 branch의 바탕 `9007a00`이다(`git merge-base HEAD origin/main`은 `a6b2c85`이지만, `git diff --stat 9007a00 origin/main -- internal/worker cmd/worker internal/keyfile internal/enrollment internal/configspec`은 비어 있다. 다른 것은 `internal/configrepo`의 P1-002B와 runbook 6줄이다). 줄의 출처는 `git blame`으로 봤다: 예를 들어 `enroll.go`의 인증서를 쓰는 줄과 등록 transport(`682f4b5`, main에 있다), 이름 검사·거절 문장표·`LeftCredentials`·`askFailure`·`shownViolation`·`hostPattern`·`lock_unix.go`·`RunbookTakeOut`·`RunbookWhatItHeld`·`RunbookSetAside`·runbook의 "등록이 지우지 못한 key"·`TestTheRunbooksEnrollCommandsRun`(모두 `0e1121b`), Worker id의 꼴 검사(`f3fc4f1`), runbook의 `goose down`(`8962859`).

### 분류표

| 결함 (보고서) | 분류 | 결함이 걸린 것과 그 출처 | 강화가 고치려던 원래 결함의 출처 | 처리 |
|---|---|---|---|---|
| M-11 (Part A, medium) 남음: A 구분자를 바꾼 code가 이름으로 · B 인증서 파일에 code · C rollback 출력 | A·C (나), B (다) | A·C: 5차의 이름 검사·`shownViolation`(`0e1121b`). B: 응답의 PEM을 그대로 쓰는 줄(`682f4b5`, main) | 5차 M-11: 등록 거절의 `message`, 응답의 이름, 오류의 글을 CLI가 출력한다 — 모두 main의 동작(`9007a00`의 `ServerError.Message`, 이름 검사 없음, `%w`) | 뺀다 → 제안 B |
| B-M5 (Part B, medium), R6-2 (Claude, low) = M-11의 A | (나) | 같다 | 같다 | 뺀다 → 제안 B |
| B-M7 (Part B, medium) = M-11의 B | (다) | `682f4b5` | — | 고치지 않음 → 제안 B |
| B-L1, B-L2 (Part B, low) 이름 검사가 server와 다르다, UTF-8 검사가 JSON 뒤라 듣지 않는다 | (나) | 5차의 `validName`(`0e1121b`) | main(위) | 뺀다 → 제안 B |
| B-L3 (Part B, low) rollback 출력이 아무 글이나 받는다 | (나) | 5차의 `shownViolation`(`0e1121b`) | main: P1-004E의 rollback 출력(`9007a00`) | 뺀다 → 제안 B |
| B-M6 (Part B, medium) net/http가 idle 연결의 응답 밖 byte를 기본 logger로 쓴다 | (다). 판단이 갈림 | 등록 transport(`682f4b5`, main). 이 task는 그 transport를 바꾸지 않았다 | — | 고치지 않음 → 제안 B. 근거: 그 줄은 이 task가 더한 log·span이 아니고, 실리는 byte는 server가 보낸 것이며(등록 code는 그 server가 이미 받은 것), main에서도 같다. "span·log에 비밀값 없음"을 이 task가 더한 출력에 대해 읽고 좁은 쪽(빼는 쪽)을 골랐다 |
| 관찰 (Claude) 좁힌 주소 검사가 이미 등록된 Worker의 `worker.json`도 거부한다 | (나) | 5차의 `checkServer`(`0e1121b`) | main: `net.SplitHostPort`만 보는 검사(`9007a00`) | 뺀다(검사가 main으로 돌아가 관찰도 없어진다) → 제안 B의 목록에 적는다 |
| M-13 (Part A, medium), B-M1 (Part B, medium) 성공한 등록이 경고를 잃거나 1로 끝나거나 남의 등록을 보여 준다 | (나) | 5차의 `LeftCredentials`와 CLI의 경고·종료 상태(`0e1121b`), lock | 5차 M-10: 지우기 실패를 버린다 — main(`9007a00`의 `_ = store.Delete`) | 뺀다 → 제안 A |
| R6-1 (Claude, low) CLI의 경고·0에 test가 없다 | (나) | 같다 | 같다 | 뺀다 → 제안 A |
| M-14 (Part A, medium), B-M4 (Part B, medium) 등록이 server에서 끝난 뒤 PC에서 실패하면 runbook이 "쓰인 적 없는 key"라고 한다 | (나). 밑의 동작은 (다) | 5차의 runbook "등록이 지우지 못한 key"(`0e1121b`). server에 Worker가 남는 것은 main의 등록 순서 | main(위) | 뺀다(그 runbook 문장이 없어진다) → 제안 A. server에 남는 Worker를 runbook이 다루지 않는 것은 main 그대로이고 제안 A에 적는다 |
| B-M2 (Part B, medium) symlink와 `..`로 lock과 파일이 다른 directory를 가리킨다 | (나) | 5차의 lock(`0e1121b`) | 5차 M-12: `trust-server`와 `enroll --replace`의 경쟁 — main(`9007a00`의 `TrustServer`는 읽고 고쳐 쓴다. ADR-013 한계 23이 동시 `enroll`을 적고 있었다) | 뺀다 → 제안 A |
| B-M3 (Part B, medium) Secret Service가 지우기를 거절해도 nil이다 | (나). 밑은 (다) | 5차의 "지우지 못하면 말한다"는 보장(결정 24) | main(위). `go-keyring`의 동작은 main의 의존성 | 뺀다 → 제안 A |
| B-L4, B-L5, B-L6 (Part B, low) lock의 FIFO, 취소, busy 문장 | (나) | 5차의 lock(`0e1121b`) | main(위) | 뺀다 → 제안 A |
| B-L7 (Part B, low) `LeftCredentials` 문장의 위치 | (나) | `0e1121b` | main(위) | 뺀다 → 제안 A |
| B-L8 (Part B, low) `keyfile`의 임시 파일 지우기 실패 | (다) | `internal/keyfile`(`682f4b5`, 이 task는 바꾸지 않았다) | — | 고치지 않음 → 제안 A |
| B-L11 (Part B, low), L-31 (Part A, low) lock·cleanup test와 문서의 범위 | (나) | `0e1121b`, `003687c` | main(위) | 뺀다 → 제안 A |
| L-21 (Part A, low) 남음: 읽을 수 없는 기록에 대한 `Enroll`의 test(mode, 읽기 실패) | (나) | 등록 자격의 판단(`case err != nil && !o.Replace`는 main에 있다. test는 `0e1121b`) | main | 뺀다(5차의 test가 없어진다) → 제안 A |
| L-33 (Part A, low), B-L10 (Part B, low) runbook의 enroll 명령 test가 `--replace`·`--server-fingerprint`를 보지 않는다 | (나) | `TestTheRunbooksEnrollCommandsRun`(`0e1121b`) | 5차 L-22: runbook의 enroll 명령에 `--server`가 없다 — main의 runbook(`9007a00`) | 뺀다(L-22의 runbook 수정과 test를 함께) → 제안 A |
| L-26 (Part A, low), B-L9 (Part B, low) 깨진 index의 목록이 0으로 끝난다 | (나) | `RunbookWhatItHeld`(`0e1121b`, 처음은 `e225fb9`) | 2차 M-5: runbook의 `git bundle` 복구 명령이 commit id로 돌지 않는다 — main의 runbook(`9007a00`). 그 뒤 M-6(`4070a6b`), L-15·L-16·Q-1(`e225fb9`), M-9·L-19·L-24(`0e1121b`)는 모두 그 절차를 다듬은 것 | 뺀다 → 제안 C |
| L-27 (Part A, low) runbook 한 단락의 모순 | (나) | 짝 없는 index의 단락(`e225fb9`, `0e1121b`) | main(위) | 뺀다 → 제안 C |
| B-M8 (Part B, medium) 확인과 옮기기 사이의 경쟁 | (나) | `RunbookSetAside`(`0e1121b`) | main(위) | 뺀다 → 제안 C |
| L-30 (Part A, low) M-9 변형의 명령이 `spectest`의 test를 고르지 않았다 | (나) | 5차 증거의 변형 도구 | main(위) | 뺀다(그 절차와 test가 없어진다) → 제안 C. 5차 증거는 기록으로 둔다 |
| L-32 (Part A, low) runbook의 00011 되돌리기에 `goose`가 없다 | **(가)** | runbook의 "migration 00011을 되돌린다"(`8962859`). 00011은 이 task가 넣었다 | — | 고친다 |
| L-28 (Part A, low) 증거가 줄 끝의 `t`를 잃었다 | **(가)** | 5차 증거(`2702c8a`) | — | 고친다 |
| L-29 (Part A, low), R6-3 (Claude, low) 증거가 `git diff --check`에 실패한다 | **(가)** | 5차 증거(`2702c8a`) | — | 고친다 |
| Q-3 (Claude, low) context 문서 셋이 낡았다 | — | `context/ACTIVE_TASKS.yaml`, `HANDOFF.md`, `PROJECT_STATUS.md` | — | 손대지 않음(조정자의 지시. 새 task의 등록과 함께 조정자가 한다) |

수(보고서의 id로, 겹치는 것도 따로 센다): 열린 결함 36개(Part A 12, Part B 19, Claude 4, 관찰 1) 가운데 (가) 4개(L-28, L-29, R6-3, L-32), (다) 3개(B-M6, B-M7, B-L8), Q-3 1개, 나머지 28개는 (나)다(M-11은 A·C를 따라 (나)로 셌고 그 B는 B-M7과 같다). M-14·B-M4·B-M3의 밑에 있는 main의 동작은 (나)의 행에 함께 적었다. (이 문장은 처음 commit `2d56542`에서 "(나) 22, (다) 4"라고 잘못 셌던 것을 여섯째 round의 증거 commit에서 고쳤다.)

### 남기는 강화와 그 까닭

빼지 않는 것: 되돌리면 이 task가 넣은 결함을 다시 열거나 "span·log에 비밀값 없음"을 깨는 것.

- Worker id·tenant id의 꼴 검사(결정 6, 2차 M-3, `f3fc4f1`). Worker는 그 id를 모든 log 줄에 붙인다(main에서도). 빼면 server가 보낸 임의의 글(등록 code를 포함해)이 log에 실린다: "log에 비밀값 없음"에 닿는다.
- `--replace`가 옛 key를 기록에서 따로 읽고, 한 번만 읽는 것(결정 14·17·22, 3차 M-7·4차 M-8, `4070a6b`·`e225fb9`). M-7은 결정 6이 `LoadState`를 좁혀서 생긴 결함이다(이 task가 넣었다). M-8은 그 수정이 만든 결함이다. 둘 다 Codex가 닫았다.
- 설정 저장소의 "없다"와 "읽지 못했다"의 구분(결정 7·12, `store.unreadable`). log의 분류(수용 기준)이고 열린 결함이 없다. 서버 code(`internal/configrepo/store.go`)와 그 test는 그대로다. runbook에서는 분류의 뜻과 볼 곳만 남기고 짝이 깨진 pack·index를 고치는 명령은 뺀다(제안 C).
- 감사 기록의 runbook(L-23의 소유자 접속을 넣는 법). 감사 명령은 이 task의 것이다.

### 빼는 것

- Worker: `internal/worker/{enroll,state,keystore,client,config}.go`, `cmd/worker/main.go`와 그 test를 `47465ad`(5차 수정 전)로 되돌리고 `lock.go`·`lock_unix.go`·`lock_other.go`·`lock_test.go`·`fifth_review_test.go`를 지운다. `47465ad`의 이 파일들은 main(`9007a00`)에 이 task의 log 분류·trace와 위의 남기는 강화만 더한 것이다.
- 설정 저장소 복구 runbook: `internal/configspec/spectest/runbook.go`·`runbook_test.go`를 지우고, 그 명령을 치는 test(`internal/configrepo/store_test.go`의 넷, `internal/worker/configsync/sync_test.go`의 하나)를 지운다. runbook의 "DB는 복원했는데 저장소가 더 옛것이다"는 main의 글로 되돌리고 그 명령이 돌지 않는다는 것(2차 M-5)과 제안 C를 적는다. `store.unreadable` 항목은 분류의 뜻과 볼 곳만 남긴다.
- runbook의 Worker 재등록 문장(5차 L-22, "다시 등록하는 명령", "등록이 지우지 못한 key")과 ADR-013의 5차 수정은 `47465ad`로 되돌린다.
- ADR-024: 결정 8·13·18·19(runbook의 부분)·23–28과 한계 12·19·21–23은 "이 task에서 뺐다"로 남기고 원문은 이력(`2702c8a`)을 가리킨다.

뺀 code는 이력에 남는다(amend·rebase 없이 새 commit으로 뺐다). 제안 task는 아래 commit에서 가져갈 수 있다.

### 제안 task와 옮겨 간 결함

| 제안 | 범위 | 가져갈 code·문서 | 옮겨 간 결함 |
|---|---|---|---|
| A. Worker 등록의 자격 증명 정리와 동시성 | state directory의 lock, 지우지 못한 key·인증서의 보고와 CLI의 경고·종료 상태, `auto` 보관의 keychain 사본, 등록이 server에서 끝난 뒤 PC에서 실패한 경우의 runbook(server의 Worker 폐기), runbook의 재등록 명령(`--server`·`--server-fingerprint`·`--replace`)과 그 test | `0e1121b`·`cef4515`·`003687c`의 `internal/worker/lock*.go`, `enroll.go`의 `cleanup`·`LeftCredentials`, `keystore.go`, `cmd/worker/main.go`, `fifth_review_test.go`, `lock_test.go`, `cmd/worker/main_test.go`, ADR-024 결정 23·24·27(L-22 부분)·28, 한계 21 | 5차: M-10, M-12, L-21, L-22, R5-1(닫혔던 것을 함께 뺐다). 6차: M-13, M-14, L-21(남음), L-31, L-33, B-M1, B-M2, B-M3, B-M4, B-L4, B-L5, B-L6, B-L7, B-L8, B-L10, B-L11, R6-1. ADR-013 한계 23(동시 `enroll`)은 다시 열린다 |
| B. Worker CLI가 출력하는 server의 글 | 등록 거절의 문장, 응답의 이름(구분자·대소문자를 바꾼 code), 답이 없는 등록의 오류, server 주소의 꼴(이미 등록된 `worker.json`에 미치는 영향 포함), config 명령의 gRPC 오류와 rollback 거절의 규칙·경로, 인증서 파일을 검증한 DER로 다시 쓰는 것, 등록 transport의 연결 재사용 | `0e1121b`·`cef4515`의 `enroll.go`(`refusalSentences`, `unreached`, 이름 검사), `state.go`(`checkServer`, `validName`), `config.go`(`askFailure`, `shownViolation`), `TestTheServerCannotHaveTheWorkerPrintTheCode`, ADR-024 결정 25, 한계 22 | 5차: M-11. 6차: M-11(남음 A·B·C), B-M5, B-M6, B-M7, B-L1, B-L2, B-L3, R6-2, Claude의 관찰(주소 검사) |
| C. 설정 저장소 복구 runbook | DB보다 옛 저장소에 commit을 되돌리는 절차, 저장소가 없는 scope, 짝이 깨진 pack·index를 고치는 명령, 그 명령을 치는 test runner | `2702c8a`의 `internal/configspec/spectest/runbook.go`·`runbook_test.go`, `internal/configrepo/store_test.go`의 runbook test 넷과 helper, `internal/worker/configsync/sync_test.go`의 `TestARevisionCanBeTakenOutOfAWorkersRepositoryAsTheRunbookSays`, runbook의 그 절들, ADR-024 결정 8·13·18·19·26·27(L-20 부분), 한계 12·19·23, 증거의 `git-pairing-run.txt`·`recovery-git-run.txt` | 2차: M-5. 3차: M-6. 4차: L-15, L-16, Q-1. 5차: M-9, L-19, L-20, L-24. 6차: L-26, L-27, L-30, B-M8, B-L9 |

닫혔던 결함(M-5, M-6, L-15, L-16, Q-1, M-9, M-10, M-11, M-12, L-19, L-20, L-22, L-24, R5-1)은 그 code가 이 task에서 빠졌으므로 이 task에서는 "뺐다"이고, 제안 task가 그 code를 다시 가져오면 그 결함과 6차의 결함을 함께 다시 본다. reviewer의 판정은 바꾸지 않았다.

### 여섯째 round의 commit

| commit | 무엇 |
|---|---|
| `2d56542` | 분류표와 뺄 것의 목록(위의 절). code는 바꾸지 않았다 |
| `7d9d751` | Worker의 5차 강화를 뺀다: `internal/worker/{enroll,state,keystore,client,config}.go`, `worker_test.go`, `helpers_test.go`, `cmd/worker/main.go`·`main_test.go`, `docs/adr/ADR-013.md`를 `47465ad`로(`git restore --source=47465ad`), `lock*.go`·`fifth_review_test.go`를 지움 |
| `ab3a8e6` | 설정 저장소 복구 runbook의 명령과 `internal/configspec/spectest/runbook.go`·`runbook_test.go`, 그 명령을 치는 test 다섯(`internal/configrepo/store_test.go`의 넷과 helper 셋, `internal/worker/configsync/sync_test.go`의 하나)을 뺀다. runbook과 ADR-024(결정 29·30, 뺀 결정과 한계의 표시). L-32를 고친다(`cmd/controlplane/runbook_test.go`) |
| `6bec2ba` | 5차 증거를 받은 출력 그대로 다시 쓴다(L-28, L-29, R6-3) |
| 이 commit | 여섯째 round의 증거(이 절과 출력 파일) |

`git diff --stat 9007a00 HEAD -- . ':!context/evidence'`: 5차 증거 때(`2702c8a`) 72 파일 +6111/−253이던 것이 63 파일 +4243/−178이다. `git diff --stat 2702c8a ab3a8e6 -- . ':!context/evidence'`는 22 파일 +208/−2001이다.

### (가)를 고친 것

| 결함 | 무엇을 했나 | 그것을 빼면 실패하는 test와 변형 |
|---|---|---|
| L-32 (Part A, low) runbook의 00011 되돌리기에 `goose`가 없다 | runbook "migration 00011을 되돌린다": 이 저장소의 명령(`controlplane migrate`)은 올리기만 한다는 것, goose CLI를 `go.mod`의 library와 같은 v3.30.2로 따로 받는다는 것, 소유자 접속을 명령줄이 아니라 goose가 읽는 환경 변수(`GOOSE_DRIVER`, `GOOSE_DBSTRING`, `GOOSE_MIGRATION_DIR`)로 준다는 것, `goose version`으로 11인지 먼저 본다는 것, 해 보지 않은 절차이고 사람의 승인 뒤에 한다는 것. 환경 변수의 이름은 module cache의 goose v3.30.2 `cmd/goose/main.go`의 usage에서 확인했다. 그 CLI를 받거나 돌려 보지는 않았다. ADR-024 결정 30 | 새 test `TestTheRunbookSaysWhatUndoing00011Takes`(`cmd/controlplane/runbook_test.go`): `migrate`에 하위 명령·flag가 없고, runbook의 그 항목이 위의 것을 말하고 goose의 명령줄에 URL이 없다. 변형 셋(`mutation6-summary.txt`): `L32-runbook-as-before`(그 항목을 `2702c8a`의 글 그대로), `L32-url-on-the-command-line`, `L32-another-goose`(go.mod와 다른 version) → 모두 KILLED |
| L-28 (Part A, low) 증거가 줄 끝의 `t`를 잃었다 | 5차 증거를 만들 때 쓴 BSD sed의 `s/[ \t]*$//`가 `[]` 안의 `\t`를 tab이 아니라 `\`와 `t`로 읽었다. scratch에 남은 원래 출력에서 줄 끝의 공백·tab·CR과 파일 끝 빈 줄만 지우는 도구(`normalize6-tool.txt`)로 `make-check-5.txt`, `mutation5-output.txt`, `mutation5-summary.txt`를 다시 썼다(`make-docs-check-5.txt`, `make-test-integration-5.txt`는 같은 결과였다) | test가 아니라 확인: `make-check-5.txt`에 `cd web && pnpm lint`, `cd web && pnpm test`, `buf lint` 세 줄이 그대로 있고(`grep -c` 3), 변형 25개의 요약이 출력의 `--- FAIL:` 이름과 모두 같다(25/25) |
| L-29 (Part A, low), R6-3 (Claude, low) 증거가 `git diff --check`에 실패한다 | 같은 도구로 줄 끝의 CR·공백과 파일 끝 빈 줄을 지웠다 | `git diff --check` 결과는 아래 "실행한 명령" |

Q-3은 손대지 않았다.

### 변형 결과 (6차)

도구는 `mutation6-tool.txt`(`mutate7.py`: 5차의 도구에서 변형 목록만 바꿨다. `L32-runbook-as-before`가 쓰는 두 줄은 `mutation6-items.txt`), 결과는 `mutation6-summary.txt`, `mutation6-output.txt`. `git archive 6bec2ba`의 사본에서 돌렸다(code는 `ab3a8e6`과 같다).

- 변형 없는 기준 실행: 명령 1개, 종료 상태 0.
- 변형 3개: **KILLED 3, SURVIVED 0.** 도구의 종료 상태 0. 처음에 돌린 `L32-runbook-as-before`는 그 항목의 앞부분만 바꾼 것이라(KILLED) 항목 전체를 `2702c8a`의 글로 바꾸도록 고쳐 다시 돌렸다. 위의 결과는 다시 돌린 것이다.
- 뺀 강화의 변형은 돌리지 않았다: 그 code가 없다.

### 실행한 명령 (6차)

worktree `.claude/worktrees/P1-004B-1`. 세 검사는 `6bec2ba`에서 돌렸다: 마지막 code commit `ab3a8e6` 위에 증거만 바꾼 commit 하나다(`git diff --stat ab3a8e6 6bec2ba -- . ':!context/evidence'`는 비어 있다). 시작할 때 `git status`는 깨끗했다(출력 파일의 첫 줄).

| 명령 | 어디서 | 종료 상태 | 출력 |
|---|---|---|---|
| `mise exec -- make check` | `6bec2ba` | 0 | `make-check-6.txt`. web 74건, Go test의 `ok` 21줄 가운데 14줄은 `(cached)`(5차의 22줄에서 하나 준 것은 `internal/configspec/spectest`에 test가 없어졌기 때문이다) |
| `mise exec -- make docs-check` | `6bec2ba` | 0 | `make-docs-check-6.txt` |
| `GOFLAGS='-count=1 -timeout=20m' AEOS_TEST_OWNER=p1-004b-fix mise exec -- make test-integration` | `6bec2ba` | 0 | `make-test-integration-6.txt`. PostgreSQL 18.7, `ok` 21줄, `(cached)` 없음, 실패 없음. `configrepo` 247초, `configsync` 137초. 끝난 뒤 label `aeos.owner=p1-004b-fix`인 container는 0개 |
| `python3 -I mutate7.py …`(기준 실행 1개, 변형 3개) | `git archive 6bec2ba`의 사본 | 0 | `mutation6-*.txt` |
| 개발 중: `go vet ./...`, `go vet -tags integration ./internal/... ./cmd/...`, `go test -count=1 ./internal/telemetry/ ./internal/configspec/... ./internal/worker/... ./cmd/worker/`, `go test -run TestTheRunbookSaysWhatUndoing00011Takes ./cmd/controlplane/` | 작업 tree | 0 | 출력 파일 없음 |
| `git diff --check 47465ad -- context/evidence`(5차 증거를 다시 쓴 뒤의 작업 tree) | 작업 tree | 0 | 출력 파일 없음 |
| `git diff --cached --check 9007a00`, `… 47465ad`, `… 2702c8a`(이 증거를 stage한 뒤, commit 전. 이 task 전체, 5차 증거 앞, 5차 증거 뒤의 범위) | 이 commit의 tree | 0, 0, 0 | 출력 파일 없음. commit 뒤의 `git diff --check 9007a00 HEAD` 등은 보고에 적는다 |

출력 파일은 `normalize6-tool.txt`로 줄 끝 공백·CR과 파일 끝 빈 줄을 지우고 worktree 경로를 `<worktree>`로 바꿨다. 그 밖은 그대로다. 출력에 나오는 key id와 server pin은 공개 key·공개 인증서의 hash이고, private key·인증서의 내용·실제 등록 code·password는 어느 출력에도 없다.

### 명시 승인이 필요한 변경에 닿는 곳 (뺀 뒤)

`git diff 9007a00 HEAD`에서, AGENTS.md의 high risk 목록에 닿는 것:

- `db/migrations/00011_audit_chain.sql`: 새 표, backfill, trigger, RLS, `workers.enrollment_trace`, 되돌리면 chain을 잃는다.
- 감사 export와 소유자 role 접속: `cmd/controlplane/audit.go`·`main.go`, `internal/audit/export.go`.
- 인증·세션·인증서: `internal/identity/identity.go`, `internal/enrollment/{enrollment,session}.go`, `internal/controlplane/auth.go`, `internal/gateway/{server,config}.go`(거절 이유의 type, trace, log 분류).
- 비밀 처리: Worker의 `internal/worker/enroll.go`·`state.go`(Worker id의 꼴 검사, `--replace`가 옛 key를 기록에서 한 번 읽고 지우는 것: 결정 6·14·17), log의 분류(`internal/telemetry`).
- 의존성: `go.mod`·`go.sum`의 OpenTelemetry(ADR-009 표 A, 위 "OpenTelemetry 의존성의 근거").
- 이 round에서 뺀 것(lock, `LeftCredentials`, CLI 출력의 가림, 좁힌 주소 검사, runbook의 복구 명령과 그 test runner)은 이제 승인 대상이 아니다. 지운 `internal/configspec/spectest/runbook.go`는 test helper다(검증 target·script인 `Makefile`, `scripts/`, `.github/`는 바꾸지 않았다).

### 확인하지 못한 것 (6차)

- **이 6차 변경에 대한 독립 리뷰.** 두 reviewer 모두 아직 보지 않았다. 위의 분류와 "고침"은 고친 쪽의 판단이고, 뺀 결함을 제안 task로 옮기는 것과 남긴 강화가 맞는지는 reviewer와 조정자가 본다.
- CI: push하지 않았다.
- `make test-e2e`, `make contract-breaking`: 돌리지 않았다. `git diff --stat 2702c8a HEAD -- api db web`은 비어 있다.
- L-32의 goose CLI 절차: 받거나 돌려 보지 않았다(문서가 그렇게 적는다).
- 뺀 강화가 이 task가 넣은 결함을 다시 열지 않는다는 것은 code를 읽고 판단한 것이다: 되돌린 Worker 파일은 `47465ad`의 것이고, 그 상태의 Worker log 분류와 id 검사, `--replace`의 정리는 `47465ad`를 본 Codex의 리뷰(`P1-004B_fix_codex_4.md`)가 닫은 것이다(M-8). 이 round에 그 판단을 따로 test로 보지는 않았다.
- 제안 task A·B·C의 등록과 context 문서(Q-3)는 조정자가 한다.

## 일곱째 리뷰의 결함과 조치 · 2026-12-22

리뷰한 commit은 `2001ded`(여섯째 round의 증거). 보고서: Codex Part A `P1-004B_fix_codex_6a.md`(PASS, low 6), Codex Part B `P1-004B_fix_codex_6b.md`(FAIL, medium 2, low 7), 새 문맥 Opus reviewer `P1-004B_claude_7.md`(PASS, low 4와 Q-3). 판정과 심각도는 보고서 그대로다. 이 round의 목표는 조정자의 지시대로 medium 둘을 닫고, low를 싸게 닫되 새 표면을 만들지 않는 것이었다. main과의 conflict, Q-3, context 문서 셋은 손대지 않았다(조정자가 한다).

### 결함마다의 조치

| 결함 | 조치 | 무엇을 했나 | 지키는 test와 변형 |
|---|---|---|---|
| B-M9 (Part B, medium) 검사 시간 초과의 test가 제한된 PATH에 `sleep`이 없어 127로 끝날 수 있다 | 고침(test) | `TestAScanThatFailsHasACauseForTheLog`: fixture directory에 `sleep`을 symlink로 두고, fixture는 `command -v sleep`(shell의 것)으로 찾은 뒤에만 시작 표시를 남긴다. 기한과 취소는 시계가 아니라 test가 끝내는 context(`stopper`)로, 시작 표시를 본 뒤에 끝낸다: fixture를 준비한 뒤에 기한이 시작된다. 기한과 취소를 따로 보고, 오류가 말하는 원인(`context deadline exceeded`/`context canceled`)을 본다 | 변형 `M9-timeout-not-classified`, `M9-cancel-as-timeout`, `M9-cause-from-the-exit`, `M9-test-fixture-without-sleep`(`2001ded`처럼 `sleep`이 없는 fixture) → 모두 KILLED |
| B-M10 (Part B, medium), A-L6 (Part A, low) `readable`이 FIFO에서 멈추고 `Pack`의 자리를 쥔다 | 고침 | 먼저 `2001ded`에서 재현했다(`bm10-repro-2001ded.txt`: FIFO 하나로 `Pack` 다섯 번이 90초 안에 하나도 끝나지 않았다, 종료 상태 1). `store.go`의 `openable`: 목록이 주는 type이 일반 파일이 아니면(FIFO, directory, symlink) 열지 않고, `O_NONBLOCK`으로 연 뒤 `Fstat`으로 다시 본다. helper를 지우는 대안과 견준 것은 ADR-024 결정 31 | 새 `TestAPackEntryThatIsNotAFileIsNotOpened`(FIFO, directory, FIFO로의 symlink, git이 읽는 pack으로의 symlink. `maxPacks`+1번의 `Pack`이 기한 안에 `store.unreadable`로 끝나고 그 뒤 한 번 더 된다: 자리가 돌아온다), `TestOpenableDoesNotWaitOnWhatTookAFilesPlace`(목록이 파일이라 한 이름이 열 때는 FIFO). 변형 `M10-open-as-before`, `M10-no-type-from-the-listing`, `M10-no-nonblock`, `M10-no-fstat` → 모두 KILLED |
| R7-1 (Claude, low), A-L3 (Part A, low), B-L16 (Part B, low) 남긴 결정 6·14·17·22의 test가 없다 | 고침(test) | `2702c8a`의 `TestAReplacementThatCannotBeRecordedKeepsTheOldKey`(R5-1)를 그대로, `TestEnrollDoesNotTakeTheDirectoryOfARecordItCannotRead`(L-21)를 남긴 code가 말하는 범위로 되살렸다(이름의 줄바꿈 경우는 `47465ad`의 code에서 실패해 뺐다: 제안 A의 것). id 앞에 다른 글이 붙은 경우와 다른 보관소로의 `--replace`(`TestAReplacementIntoAnotherStorageRemovesTheOldKeyWhereItIs`)를 더했다. `internal/worker/seventh_review_test.go` | 변형 `R51-old-key-removed-before-the-record`, `L21-unreadable-record-taken`, `L16-decode-ignored`, `L16-no-start-anchor`, `L16-new-storage-for-the-old-key` → KILLED. `L16-same-key-unguarded`(`oldKeyID != keyID`를 뺀다) → **SURVIVED**: key id는 새로 만든 key의 공개 key hash여서 그 조건이 거짓이 되는 입력을 만들 수 없다(동등한 변형. ADR-024 결정 34) |
| B-L17 (Part B, low) fatal status test가 gateway의 실제 문장과 log를 보지 않는다 | 고침(test) | `TestRunTellsRefusalsFromFaults`가 비공개 fixture 뒤에 gateway의 문장 `this gateway speaks <workerproto.Version>`을 보내고, 오류와 log 모두에 fixture가 없고 log에 code가 있는지 본다. 새 `TestAVersionThatIsNotOneIsNotRepeated`(버전이 아닌 버전 넷) | 변형 `L17-no-this`, `L17-no-end-anchor`, `L17-reason-in-the-incompatible-line`, `L17-reason-in-the-refused-line`, `L17-text-in-the-fallback` → 모두 KILLED |
| A-L1 (Part A, low) 잘못된 id에서 다시 등록하는 runbook 명령이 돌지 않는다(`--server`가 없다) | 고침(문서와 test) | runbook "Worker의 state directory": `aeos-worker enroll --replace --server <host:port> --server-fingerprint <fingerprint> --state-dir <dir>`과 code·fingerprint·state directory를 주는 법. 새 `cmd/worker/runbook_test.go`의 `TestTheRunbooksReenrollmentIsACommandThatRuns`: runbook에서 그 명령을 읽어 꼴이 틀린 `worker.json` 위에서 치면 인자와 기록을 지나 server에 닿지 못한 것으로만 실패하고, `--replace`를 빼면 기록이 먼저 막는다 | 변형 `AL1-no-server`, `AL1-as-before`(`2001ded`의 글) → KILLED |
| A-L2 (Part A, low), R7-3 (Claude, low) ADR-024 한계 18이 뺀 runbook 명령을 가리킨다 | 고침(문서) | 한계 18: "운영자가 host에서 짝을 고칠 때까지", 절차는 runbook에 없고 제안 task C, runbook에는 진단만 있다 | 문서 |
| A-L4 (Part A, low), B-L15 (Part B, low), R7-4 (Claude, low) 00011 되돌리기의 순서·directory와 그 test | 고침(문서와 test) | runbook의 항목을 번호 붙인 단계로: (1) binary를 되돌림 (2) 00011 파일이 있는 tree에서, `db/migrations/00011_audit_chain.sql`이 있는지 보고 (3) `goose version`이 11인지, 아니면 멈춤 (4) `goose down` 한 번 (5) `goose version`이 10인지. `TestTheRunbookSaysWhatUndoing00011Takes`가 단계와 그 순서, 그 파일이 있는 것, goose에 `version`·`down` 말고 다른 명령이 없는 것, 항목 어디에도 URL이 없는 것(마침표 뒤도)을 본다 | 변형 `AL4-down-to-status`, `AL4-version-10`, `AL4-down-before-the-version`, `AL4-binary-after-down`, `AL4-no-tree`, `AL4-url-after-a-period` → 모두 KILLED |
| A-L5 (Part A, low) 6차 변형 도구를 문서의 호출대로 다시 돌릴 수 없다 | 고침(문서) | 아래 "6차 변형을 다시 돌리는 법". 이 round의 도구(`mutation7-tool.txt`, `mutate8.py`)는 옆 파일 없이 혼자 돈다 | 문서 |
| R7-2 (Claude, low) B-M6을 (다)로 둔 근거가 ADR에 없다 | 고침(문서) | ADR-024 결정 29: 수용 기준 "span·log에 비밀값 없음"을 이 task가 더한 span과 log 줄에 대한 것으로 읽은 것, B-M6의 줄이 `log` package의 표준 오류 줄이고 main에 있다는 것, 제안 B에 있다는 것, 버린 대안 | 문서 |
| B-L12 (Part B, low) git의 예상하지 못한 답을 "없다"로 본다 | 고침 | `isCommit`: `tree`·`blob`·`tag`만 다른 종류의 객체, 그 밖(빈 답, 여러 줄, 모르는 말)은 `store.unreadable`(ADR-024 결정 32, runbook) | 새 `TestAnAnswerGitDoesNotGiveIsNotAMissingCommit`(git 자리에 답을 꾸미는 script). 변형 `L12-default-as-before`, `L12-tag-unreadable` → KILLED |
| B-L18 (Part B, low) 기한이 이미 지난 검사는 `scan.failed` | 고침 | `scan`: gitleaks가 시작하지 못했을 때도 context가 기한으로 끝났으면 `scan.timeout`(ADR-024 결정 33) | `TestAScanThatFailsHasACauseForTheLog`의 "시작하기 전" 두 경우. 변형 `L18-start-as-before`, `L18-cancel-as-timeout` → KILLED |
| B-L13 (Part B, low) gateway의 status 글이 `fingerprint mismatch`를 꾸밀 수 있다 | 한계(이 task의 동작) | 이 Worker의 pin 확인 실패도 `Unavailable` status로 와서(재 봤다: `describe`가 status를 먼저 보게 바꾸면 `TestRunAfterTheGatewayCertificateChanged`가 실패한다, `bl13-probe.txt`, 종료 상태 1) 몇 줄로 가를 수 없다. ADR-024 한계 24 | — |
| B-L14 (Part B, low) 출력 pipe가 닫히면 `audit export`가 SIGPIPE로 끝난다 | 한계(이 task의 동작) | runbook "내보낸다"에 signal 13(141)으로 끝나는 경우와 그 출력을 버린다는 것. ADR-024 한계 25. 일반 쓰기 오류로 바꾸는 것은 test에 binary와 DB가 필요해 하지 않았다 | — |
| Q-3 | 손대지 않음 | 조정자가 한다 | — |

새 제안 task는 없다. 이 round에서 (다)로 옮긴 것도 없다.

### 일곱째 round의 commit

| commit | 무엇 |
|---|---|
| `9fe5057` | 위의 고침(code, test, runbook, ADR-024 결정 31–34와 한계 24·25) |
| `df140e7` | 변형 `M10-no-type-from-the-listing`이 `9fe5057`에서 살아남아(`mutation7-run1-summary.txt`) 고친 test: "symlink인 pack"의 경우가 빈 `.idx`를 두어 git이 먼저 불평했다. 이제 git이 읽고 온전하다고 보는 pack을 넣고 pack만 symlink로 바꾼다 |
| 이 commit | 일곱째 round의 증거(이 절과 출력 파일) |

### 변형 결과 (7차)

도구는 `mutation7-tool.txt`(`mutate8.py`), 결과는 `mutation7-summary.txt`, `mutation7-output.txt`. `git archive df140e7`의 사본에서 돌렸다. 다시 돌리는 법: `git archive df140e7 | tar x -C <src>` 뒤 `python3 -I mutate8.py <src> <work> <out>`(`mise`가 그 사본의 `.mise.toml`을 쓴다).

- 변형 없는 기준 실행: 명령 4개, 모두 종료 상태 0.
- 변형 31개: **KILLED 30, SURVIVED 1**(`L16-same-key-unguarded`, 동등한 변형: 위의 표). 도구의 종료 상태 0.
- 첫 실행은 `9fe5057`의 사본이었다(`mutation7-run1-summary.txt`): `M10-no-type-from-the-listing`이 SURVIVED였고(그래서 `df140e7`), `L16-new-storage-for-the-old-key`는 변형이 compile되지 않아(`oldStorage`를 쓰지 않게 됨) 무효였다. 그 변형을 compile되게 고쳐(`store.Kind()+oldStorage[:0]`) 위의 실행에 넣었다.

### 6차 변형을 다시 돌리는 법 (A-L5)

`mutation6-tool.txt`의 머리 주석은 이름을 `mutate6.py`라고 하지만 그 파일은 `mutate7.py`로 돌렸다. 도구는 자기와 같은 directory의 `old00011.txt`와 `new00011.txt`를 읽는다. 그 둘은 `mutation6-items.txt`의 둘째 줄과 셋째 줄이다(첫 줄은 설명). 다시 돌리려면:

```sh
mkdir run6 && cp context/evidence/P1-004B/mutation6-tool.txt run6/mutate7.py
sed -n 2p context/evidence/P1-004B/mutation6-items.txt > run6/old00011.txt
sed -n 3p context/evidence/P1-004B/mutation6-items.txt > run6/new00011.txt
mkdir src6 && git archive 6bec2ba | tar x -C src6
python3 -I run6/mutate7.py "$PWD/src6" "$PWD/work6" "$PWD/out6.txt"
```

이 명령을 이 round에 다시 쳐 보지는 않았다. 6차의 결과(`mutation6-summary.txt`)는 그때 돌린 그대로다.

### 실행한 명령 (7차)

worktree `.claude/worktrees/P1-004B-1`. 세 검사는 `df140e7`에서 돌렸다(이 증거 commit의 code와 같다: `git diff --stat df140e7 HEAD -- . ':!context/evidence'`는 비어 있다). 출력 파일의 첫 줄들은 그때의 `git status --short`와 `git log --oneline -1`이다. `make check`와 `make docs-check` 때는 비어 있었고, `make test-integration` 때는 이 README만 바뀌어 있었다(이 절을 쓰던 중이었다. 증거 파일이고 code가 아니다).

| 명령 | 어디서 | 종료 상태 | 출력 |
|---|---|---|---|
| `mise exec -- make check` | `df140e7` | 0 | `make-check-7.txt`. web 74건, Go test의 `ok` 21줄 가운데 18줄은 `(cached)`. 다시 돈 것은 `cmd/controlplane`, `internal/configrepo`(262초), `internal/webui`. `internal/worker`·`cmd/worker`의 cached는 같은 code(`9fe5057`)에서 먼저 돌린 `make check`(종료 상태 0)의 것이다 |
| `mise exec -- make docs-check` | `df140e7` | 0 | `make-docs-check-7.txt` |
| `GOFLAGS='-count=1 -timeout=20m' AEOS_TEST_OWNER=p1-004b-fix mise exec -- make test-integration` | `df140e7` | 0 | `make-test-integration-7.txt`. PostgreSQL 18.7, `ok` 21줄, `(cached)` 없음, 실패 없음. `configrepo` 680초, `configsync` 158초. 끝난 뒤 label `aeos.owner=p1-004b-fix`인 container는 0개 |
| `python3 -I mutate8.py …`(기준 4, 변형 31) | `git archive df140e7`의 사본 | 0 | `mutation7-*.txt` |
| 같은 도구, 첫 실행 | `git archive 9fe5057`의 사본 | 0 | `mutation7-run1-summary.txt` |
| B-M10의 재현: `go test -count=1 -run TestAPackEntryThatIsNotAFileIsNotOpened -v ./internal/configrepo/` | `2001ded`에 새 test 파일만 더한 작업 tree(`store.go`를 바꾸기 전) | 1 | `bm10-repro-2001ded.txt` |
| B-L13의 확인: `describe`만 바꾼 사본에서 `go test -count=1 -run TestRunAfterTheGatewayCertificateChanged ./internal/worker/` | `git archive 2001ded`의 사본 | 1 | `bl13-probe.txt` |
| 개발 중: `go vet ./...`, `go vet -tags integration ./internal/... ./cmd/...`, `GOOS=windows go vet ./internal/configrepo/`, `GOOS=linux go vet ./internal/configrepo/`, `go test -count=1 ./internal/configrepo/ ./internal/worker/ ./cmd/worker/ ./cmd/controlplane/`, `go test -race -run TestAScanThatFailsHasACauseForTheLog ./internal/configrepo/` | 작업 tree | 0 | 출력 파일 없음 |
| `git diff --cached --check 9007a00`, `… 2001ded`(이 증거를 stage한 뒤, commit 전) | 이 commit의 tree | 0, 0 | 출력 파일 없음 |

출력 파일은 `normalize6-tool.txt`로 줄 끝 공백·CR과 파일 끝 빈 줄을 지우고 worktree와 scratch 경로를 `<worktree>`·`<scratch>`로 바꿨다. 출력에 나오는 key id와 server pin은 공개 key·공개 인증서의 hash이고, private key·인증서의 내용·실제 등록 code·password는 어느 출력에도 없다.

### 명시 승인이 필요한 변경에 닿는 곳 (7차에서 바뀐 것)

6차의 목록(위)은 그대로다. 이 round에 그 목록 안에서 바뀐 것:

- 비밀 처리에 닿는 Worker test: `internal/worker/seventh_review_test.go`(새 test만, Worker code는 바꾸지 않았다), `worker_test.go`의 fatal status test.
- 설정 저장소의 서버 동작: `internal/configrepo/store.go`(`openable`, `isCommit`의 답 분류), `scan.go`(시작 전 기한). 인증·세션·권한 code는 바꾸지 않았다.
- runbook의 운영 절차: 00011 되돌리기(되돌리기 어려운 데이터 변경의 절차 문서. 그 절차는 여전히 사람의 승인 뒤에 한다고 적는다), 다시 등록하는 명령, `audit export`의 SIGPIPE.
- `db/migrations/`, `go.mod`·`go.sum`, `Makefile`, `scripts/`, `.github/`, `policies/`, `prompts/`, AGENTS.md·CLAUDE.md·GEMINI.md, context 문서 셋은 바꾸지 않았다. 새 의존성은 없다(`syscall`은 표준 library).

### 확인하지 못한 것 (7차)

- **이 7차 변경에 대한 독립 리뷰.** 두 reviewer 모두 아직 보지 않았다. 위 표의 "고침"과 "한계"는 고친 쪽의 판단이다.
- CI: push하지 않았다.
- `make test-e2e`, `make contract-breaking`: 돌리지 않았다. `git diff --stat 2001ded HEAD -- api db web`은 비어 있다.
- Windows에서 `openable`의 동작: build(vet)만 보았다. 서버의 build 대상은 macOS와 Linux다.
- B-M10이 실제 운영에서 생길 길(누가 `objects/pack/`에 FIFO를 두는가)은 보지 않았다: 재현은 test가 직접 만든 FIFO다.
- 00011 되돌리기의 goose 절차: 여전히 해 보지 않았다(문서가 그렇게 적는다). 되돌린 binary의 tree에서 goose가 어떻게 실패하는지도 보지 않았다.
- B-L14의 SIGPIPE를 binary와 DB로 재현하지 않았다: reviewer의 재현과 Go 문서를 따른 것이다.
- 6차 변형을 다시 돌리는 위의 명령은 쳐 보지 않았다.

## 여덟째 리뷰의 판정과 열린 low · 2026-12-22

`076edb9`를 본 두 reviewer: Codex Part A `P1-004B_fix_codex_7a.md`(PASS, low 6), Codex Part B `P1-004B_fix_codex_7b.md`(PASS, low 7), Claude Code 새 문맥 reviewer `P1-004B_claude_8.md`(PASS, low 2: R8-1, Q-3). 셋 모두 high·medium 없음. 조정자의 지시대로 아래 low는 고치지 않고 여기에 옮겨 적는다(R8-1만 ADR-024 한계 26에 한 줄을 더했다. Q-3은 context 문서 셋을 main 기준으로 다시 써서 다룬다). 판정과 심각도는 보고서 그대로다.

### 열린 low

| id | 보고서 | 내용(보고서의 제목) |
|---|---|---|
| A-L7 | Codex 7a | 살아남은 같은 key 변형(`L16-same-key-unguarded`)이 동등하다는 것이 증명되지 않았다 |
| A-L8 | Codex 7a | 00011 되돌리기 test가 다른 파괴적인 명령과 자리가 틀린 전제를 받아들인다(각 단계의 첫 출현만 보고, 알려진 goose 명령은 몇 번이든 허용) |
| A-L9 | Codex 7a | Worker runbook test가 임시 state directory 밖으로 나갈 수 있다(runbook이 `--state-dir <dir>`를 주는 것에 기대고 `AEOS_WORKER_STATE_DIR`를 따로 막지 않는다) |
| A-L10 | Codex 7a | 증거 README가 일곱째 round 검증의 출처를 잘못 적었다(재현 가능한 어긋남 둘) |
| A-L11 | Codex 7a | runbook이 `store.head_missing`·`store.commit_missing`이 확인하는 것을 부풀려 말한다 |
| A-L12 | Codex 7a | 한계 24가 기존 fingerprint runbook의 안전장치를 부풀려 말한다 |
| B-L12 | Codex 7b | git의 꼴이 틀린 답이 여전히 "없다"나 "있다"가 될 수 있다(`strings.TrimSpace`가 앞뒤의 공백과 빈 줄을 지운 뒤 분류한다) |
| B-L17 | Codex 7b | fatal status의 가림 확인이 비공개 fixture의 노출을 놓칠 수 있다(문자열 전체만 찾는다) |
| B-L19 | Codex 7b | 목록을 읽은 뒤 일반 파일이 일반 파일로의 symlink로 바뀌면 `openable`을 지난다 |
| B-L20 | Codex 7b | 검사 test가 scanner 자신의 60초 기한과 subprocess의 중단을 따로 확인하지 않는다 |
| B-L21 | Codex 7b | 바꾼 gateway version test가 있던 긍정 사례(`the gateway speaks 2`)를 잃었다 |
| B-L22 | Codex 7b | 새 Worker runbook test가 경로를 넣은 뒤 `strings.Fields`로 나눠 공백이 있는 경로를 쪼갠다 |
| B-L23 | Codex 7b | 00011 되돌리기 test가 `goose down`이 여러 번인 것을 허용한다 |
| R8-1 | Claude 8 | 짝 있는 `.pack` 옆의 `.idx`가 FIFO면 git이 기한까지 기다리고 분류가 시간 초과다 → ADR-024 한계 26 |
| Q-3 | Claude 8(앞 round들) | context 문서 셋이 낡았다 → 이 복구 branch에서 main 기준으로 다시 썼다(reviewer가 닫을 일이다) |

## main 위로 옮기기 · 2026-12-22

`agent/P1-004B-1`은 squash 전의 P1-004D/P1-004E branch(`9007a00`) 위에 쌓여 있어서, main(`origin/main` = `c6d7813`: P1-004D #23, P1-004E #29, P1-002B #28이 squash로 들어가 있다)과 그냥 합치면 다른 task의 옛 내용까지 충돌한다. 그래서 이 task의 변경(`9007a00..076edb9`, 스물세 commit)만 main 위로 옮긴 복구 branch `agent/P1-004B-2`(worktree `.claude/worktrees/P1-004B-2`)를 만들었다. 리뷰받은 head인 `agent/P1-004B-1`(`076edb9`)은 그대로 둔다.

### 방법

1. `git fetch origin` 뒤 `git worktree add -b agent/P1-004B-2 <path> origin/main`(`c6d7813`).
2. `git commit-tree '076edb9^{tree}' -p 9007a00`으로 이 task의 변경 전부를 담은 commit `79eb0c6`을 만들고 `git cherry-pick -n 79eb0c6`: `9007a00`을 base로 한 3-way 한 번이다. rebase·force·`reset --hard`·`git clean`·파일 통째로 한쪽 고르기는 쓰지 않았다.
3. commit 넷:

| commit | 무엇 |
|---|---|
| `9f770e1` | 옮긴 것과 충돌 해소. **이 commit에서는 `TestNoLogCallCarriesAnError`가 실패한다**(아래 "옮기고 생긴 의미의 충돌") |
| `9c3226d` | main에 그 뒤 들어온 log 줄 셋을 이 task의 규칙에 맞춘다(ADR-024 결정 35) |
| `12ee70c` | context 문서 셋을 main 기준으로 다시 쓰고, 제안 task 셋(P1-004F·G·H)과 열린 low, ADR-024 한계 26(R8-1) |
| 이 commit | 이 절과 검증 출력 |

### 충돌 여섯과 해소

`git merge-tree --write-tree --name-only --merge-base=9007a00 origin/main 076edb9`가 예측한 여섯 파일 그대로였다. 모두 양쪽이 같은 자리에 무엇을 **더한** 것이었고, 양쪽을 다 살렸다. git의 충돌 hunk가 함수 중간을 자른 곳(양쪽의 끝 `}`를 공통으로 묶었다)은 한쪽을 고르지 않고 손으로 다시 짰다.

| 파일 | main 쪽 | 이 task 쪽 | 해소 |
|---|---|---|---|
| `cmd/controlplane/main_test.go` | P1-002B의 git version test와 helper(`io`·`strconv` 등의 import) | `TestAuditRejectsInvalidArguments`, `TestExitCode`, import `fmt`·`internal/audit` | main의 것에 이 task의 import와 두 함수(파일 끝) |
| `internal/configrepo/hardening_test.go` | import `internal/gitexec` | `TestIsCommit`의 경우 넷, `TestIsCommitInAQuarantineThatCannotBeRead`, import `internal/telemetry` | 둘 다 |
| `internal/controlplane/config_test.go` | `expecting`, `TestRollbackExpectsTheSessionsUser`, `TestRevisionFiles` 등 | import 여섯, `sqlFailure`, `TestAFailureIsLoggedByItsClass` | main의 것에 이 task의 import와 함수(파일 끝) |
| `docs/runbooks/RECOVERY.md` | gitleaks 항목의 수정, git version 항목 둘(ADR-028) | "올리기가 503이다"를 다시 씀(main은 그 항목을 바꾸지 않았다) | main의 세 항목, 이 task의 "올리기가 503이다" |
| `docs/security/THREAT_MODEL.md` | 열린 위험 58번 | P1-004B 절 | 58번 뒤에 P1-004B 절 |
| `context/PROJECT_STATUS.md` | P1-002B의 이력 줄 | P1-004B의 이력 줄 | 첫 commit에서는 둘 다. `12ee70c`에서 main의 것에 P1-004B 한 줄로 다시 썼다 |

확인: 앞의 네 파일마다 "main → 결과"의 바뀐 줄과 "`9007a00` → `076edb9`"의 바뀐 줄을 견줬다. 다른 것은 main에 이미 있던 import(`errors`, `fmt`)와 import 묶음의 빈 줄 하나뿐이다.

### 자동 병합된 것과 손본 곳

이 task와 main이 둘 다 바꾼 파일은 열둘이다(위 여섯과 `cmd/controlplane/main.go`, `internal/configrepo/service.go`, `internal/configrepo/store.go`, `internal/controlplane/auth.go`, `context/ACTIVE_TASKS.yaml`, `context/HANDOFF.md`). 자동으로 합쳐진 여섯은 hunk가 겹치지 않았고 바뀐 줄이 원래 변경과 같다. 뜻으로 본 것:

- `db/migrations`: main은 00010까지이고 이 task는 00011 하나를 더한다. 번호가 겹치지 않는다.
- ADR 번호: main에 ADR-028이 있고 이 task는 ADR-024다. 겹치지 않는다.
- `go.mod`·`go.sum`: main은 바꾸지 않았다. 이 task의 OpenTelemetry 줄이 그대로 들어간다.
- `api/openapi/openapi.yaml`, `web/`: 이 task는 바꾸지 않는다. `make contract-breaking`이 "No changes detected"다.
- `docs/TRACEABILITY.csv`: 이 task의 한 줄 변경이 그대로 들어간다.
- `context/ACTIVE_TASKS.yaml`, `HANDOFF.md`: 자동 병합이 `agent/P1-004B-1`의 옛 줄(P1-004E의 #24 참조 등 다른 task의 옛 내용)을 들여왔다. `12ee70c`에서 main의 것을 바탕으로 다시 썼다(아래).

### 옮기고 생긴 의미의 충돌 (ADR-024 결정 35)

옮긴 tree에서 `go test ./...`는 `internal/telemetry`의 `TestNoLogCallCarriesAnError` 하나만 실패했다: `9007a00` 뒤에 main에 들어온 log 줄 셋이 오류의 글을 싣는다. 조정자의 결정에 따라 test를 느슨하게 하지 않고 줄을 고쳤다(`9c3226d`):

- `internal/controlplane/auth.go`의 `revision_unverified`(P1-004E, ADR-023): `errorClass`와 `code`(`revision_unverified`)만. 어느 검사인지는 log에서 잃고 `config.unverified` 감사 기록의 target에 남는다.
- `cmd/controlplane/main.go`의 git version 경고(P1-002B, ADR-028): `errorClass`, `code`(`config_store.git_unusable`), `required`(`2.38.0`)만. git의 경로와 까닭은 싣지 않고, runbook은 `git --version`을 직접 보게 한다. 찾은 version은 code가 숫자로 들고 있지 않아 싣지 않는다.
- `internal/configrepo/revision_files.go`의 `auditFailure`: 정해진 낱말만 돌려주는 분류기여서 test의 분류기 목록에 더하고 그 집합을 test로 고정했다.
- ADR-023·ADR-028과 RECOVERY.md의 그 문장, P1-002B의 test 기대값을 새 꼴에 맞추고 "P1-004B(ADR-024 결정 35)가 log의 꼴을 바꿨다"고 적었다. 동작(언제 경고·거부하는지, HTTP 답)은 그대로다.

### context 문서 셋 (Q-3)

`12ee70c`: 세 파일을 main `c6d7813`의 것에서 시작해 다시 썼다. `ACTIVE_TASKS.yaml`은 main의 형식 그대로 P1-004B 항목만 바꿨다(`TODO` → `IN_REVIEW`, DONE이 아니다: 리뷰 통과, 복구 branch, PR·CI·명시 승인 대기). 제안 task 셋은 main에 `PROPOSED` 상태의 선례가 없어 `TODO`와 note "제안, 승인 전"으로 더했다(P1-004F, P1-004G, P1-004H). 다른 task 27개의 항목이 main과 같은 것을 `json.load`로 대조했다(처음에는 28개로 적었다: `c6d7813`의 task 28개는 P1-004B를 포함한 수다. Codex rec-1a의 A-T4). `HANDOFF.md`와 `PROJECT_STATUS.md`는 main의 것에 P1-004B의 인계와 상태 한 줄을 더했다.

### `git diff origin/main HEAD`와 원래 변경의 대조

`12ee70c`에서: `git diff --name-only origin/main HEAD`는 123 파일이다. 원래 변경(`git diff --name-only 9007a00 076edb9`)의 119 파일이 모두 들어 있고, 더해진 넷은 결정 35의 것이다(`docs/adr/ADR-023.md`, `docs/adr/ADR-028.md`, `internal/configrepo/audit_failure_test.go`, `internal/controlplane/unverified_log_test.go`). 119 파일 가운데 107은 바뀐 줄이 원래와 같다. 다른 열둘과 그 까닭:

| 파일 | 까닭 |
|---|---|
| `cmd/controlplane/main_test.go`, `internal/configrepo/hardening_test.go`, `internal/controlplane/config_test.go` | main에 이미 있던 import. `main_test.go`는 결정 35의 기대값도 |
| `cmd/controlplane/main.go`, `internal/controlplane/auth.go`, `internal/telemetry/logcalls_test.go` | 결정 35 |
| `docs/adr/ADR-024.md` | 결정 35, 한계 26 |
| `docs/runbooks/RECOVERY.md` | 결정 35의 문장 |
| `context/ACTIVE_TASKS.yaml`, `HANDOFF.md`, `PROJECT_STATUS.md` | main 기준으로 다시 씀 |
| `context/evidence/P1-004B/README.md` | 여덟째 리뷰의 절과 이 절 |

main의 최종 내용을 `9007a00`의 옛 내용으로 되돌리는 자리는 찾지 못했다: 원래 변경에 없던 파일을 건드린 것은 결정 35의 넷뿐이고, 다른 task의 파일에서 바뀐 줄은 원래 변경의 줄과 같다.

### 검증

모두 깨끗한 tree의 `12ee70c`에서 돌렸다(출력 파일의 첫 줄들이 그때의 `git status --short`(비어 있다)와 `git log --oneline -1`이다). 이 증거 commit은 code를 바꾸지 않는다(`git diff --stat 12ee70c HEAD -- . ':!context/evidence'`는 비어 있다).

| 명령 | 종료 상태 | 출력 |
|---|---|---|
| `mise exec -- make check` | 0 | `rec-make-check.txt`. web 77건, Go test의 `ok` 21줄 가운데 `(cached)` 1줄 |
| `mise exec -- make docs-check` | 0 | `rec-make-docs-check.txt` |
| `GOFLAGS='-count=1 -timeout=20m' AEOS_TEST_OWNER=p1-004b-rec mise exec -- make test-integration` | 0 | `rec-make-test-integration.txt`. PostgreSQL 18.7, `ok` 21줄, `(cached)` 없음, 실패 없음. `configrepo` 549초, `configsync` 180초. 끝난 뒤 label `aeos.owner=p1-004b-rec`인 container는 0개 |
| `mise exec -- make contract-breaking` | 0 | `rec-make-contract-breaking.txt`. `buf breaking`과 REST 비교 모두 깨는 변경 없음("No changes detected") |
| `AEOS_TEST_OWNER=p1-004b-rec mise exec -- make test-e2e` | 0 | `rec-make-test-e2e.txt`. Chromium 16건 통과 |
| `python3 -I mutate9.py …`(기준 5, 변형 35) | 0 | `mutation8-*.txt`(도구 `mutation8-tool.txt`). 기준 실행 5개 모두 0. 변형 35개: **KILLED 34, SURVIVED 1**(`L16-same-key-unguarded`, 일곱째 round와 같은 동등한 변형: 열린 low A-L7). 일곱째 round의 31개는 결과가 같고, 결정 35의 넷(`D35-auth-error-text`, `D35-git-warning-text`, `D35-auditFailure-text`, `D35-auditFailure-any-sqlstate`)은 모두 KILLED |
| `git diff --check origin/main...HEAD` | 0 | 출력 파일 없음 |
| 개발 중: `go vet ./...`, `go test -count=1 ./...`(첫 commit의 tree: `internal/telemetry`만 실패), 결정 35 뒤 `go test ./internal/telemetry/ ./internal/controlplane/ ./cmd/controlplane/` | 0(뒤의 것) | 출력 파일 없음 |

출력 파일은 `normalize6-tool.txt`로 줄 끝 공백·CR과 파일 끝 빈 줄을 지우고 worktree와 scratch 경로를 `<worktree>`·`<scratch>`로 바꿨다. private key·인증서의 내용·실제 등록 code·password는 어느 출력에도 없다.

### 명시 승인이 필요한 변경에 닿는 곳 (지금의 main 기준, `git diff origin/main HEAD`)

- `db/migrations/00011_audit_chain.sql`: 새 표, backfill, trigger, RLS, `workers.enrollment_trace`. 되돌리면 chain을 잃는다.
- 감사 export와 소유자 role 접속: `cmd/controlplane/audit.go`·`main.go`, `internal/audit/`.
- 인증·세션·인증서: `internal/identity/identity.go`, `internal/enrollment/`, `internal/controlplane/auth.go`, `internal/gateway/`(거절 이유의 type, trace, log 분류).
- 비밀 처리: Worker의 `internal/worker/enroll.go`·`state.go`(id의 꼴, `--replace`의 한 번 읽기), log의 분류(`internal/telemetry`), 설정 저장소의 `store.go`·`scan.go`.
- log에서 오류의 글을 뺀 호출하는 쪽(Codex rec-1a의 A-T2가 빠졌다고 한 것): `internal/configrepo/service.go`, `internal/gitexec/gitexec.go`, `internal/controlplane/auth.go`·`events.go`·`router.go`, `internal/events/hub.go`, `internal/worker/client.go`·`config.go`, `internal/worker/configsync/sync.go`(`changes were refused` 줄에서 거절의 규칙 `rule`을 뺀 것 포함). 빠짐없는 목록은 `git diff origin/main HEAD -- cmd internal`에서 `log`·`slog`를 부르는 줄이다.
- 새 의존성: `go.mod`·`go.sum`의 OpenTelemetry(ADR-009 표 A).
- **승인된 ADR-028(P1-002B)과 ADR-023(P1-004E)의 log 줄의 꼴을 바꾼다**(ADR-024 결정 35): git version 경고와 `revision_unverified`의 log 줄이 오류의 글 대신 고정된 필드를 싣는다. ADR-028은 사용자가 직접 승인한 것이어서 따로 적는다. 동작은 바꾸지 않는다.
- `Makefile`, `scripts/`, `.github/`, `policies/`, `prompts/`, AGENTS.md·CLAUDE.md·GEMINI.md는 바꾸지 않았다.

### 확인하지 못한 것 (옮기기)

- 옮긴 diff(`c6d7813..HEAD`)의 독립 리뷰. 두 reviewer 모두 아직 보지 않았다.
- CI: push하지 않았다.
- PR #27(OPS-004)이 먼저 merge되면 context 문서 셋을 다시 합쳐야 한다(조정자가 그때 요청한다). → 합쳤다: 아래 절.
- 결정 35의 log 줄 변경이 운영자에게 주던 정보를 잃는 것(어느 검사인지, git의 경로와 까닭)의 영향은 runbook과 감사 기록으로 대신한다고 적었을 뿐 운영에서 확인하지 않았다.

### main `7f1d88d`(PR #27, OPS-004)를 합친 것 · 2026-12-22

옮기기를 마친 사이에 main이 `7f1d88d`(#27)로 나아갔다. `git fetch origin` 뒤 `git merge --no-ff origin/main`으로 합쳤다(merge commit `a5301f9`, 부모 `6a56181`·`7f1d88d`). rebase·force·한쪽 통째 고르기는 쓰지 않았다. 합친 뒤 다시 `git fetch origin`을 했을 때도 `origin/main`은 `7f1d88d`였다.

`git diff c6d7813 7f1d88d --stat`은 29 파일이고 모두 `context/`, `docs/`, `scripts/`, `AGENTS.md`, `CLAUDE.md`, `Makefile`(`docs-check`에 `scripts/test_pr_audit.py` 한 줄)이다. Go code, `web/`, `api/`, `db/`, `go.mod`·`go.sum`은 바뀌지 않았고, `git diff 6a56181 a5301f9 -- '*.go' go.mod go.sum web api db`는 비어 있다. 그래서 통합 test, e2e, 변형은 다시 돌리지 않았다.

| 파일 | 해소 |
|---|---|
| `context/ACTIVE_TASKS.yaml` | P1-004B 항목만 충돌했다. main의 기록(`pull_request` #25)을 지우지 않고 이 branch의 항목을 이어 붙였다. ADR-029 결정 5의 `delivery` 여덟 항목을 더했다: implemented·tested `YES`, pr `PENDING`(push 전), ci·review·approval·merged·main_verified `NO`. review는 리뷰받은 head `076edb9`의 판정과 옮긴 diff가 아직 리뷰 전이라는 것을, approval은 명시 승인 대상의 목록을 적는다. note에는 #25가 merge 없이 닫혔고 이 branch가 그 복구라는 것을 더했다. `status`는 `IN_REVIEW`이고 DONE이 아니다. 제안 task P1-004F·G·H에는 `delivery`를 두지 않았다: main의 `TODO` task(P1-002C, P1-006 등)에도 없고 validator가 요구하지 않는다(ADR-029 한계 1). 다른 task의 항목은 main과 같다(`json.load`로 대조, 다른 것은 P1-004B와 `updated`뿐) |
| `context/HANDOFF.md` | main의 머리와 본문은 그대로 두고, 그 아래에 이 branch의 "P1-004B 인계" 절을 넣었다. 그 절의 "#27이 먼저 merge되면 다시 합친다"는 합쳤다는 문장으로 바꿨다 |
| `context/PROJECT_STATUS.md` | main의 줄 뒤에 P1-004B 줄을 두었다 |
| `docs/adr/ADR-019.md` (자동 병합) | main은 상태 줄을, 이 branch는 `traceId`의 두 문장을 바꿨다. 서로 다른 줄이고 둘 다 남았다 |

OPS-004 쪽의 문장(`HANDOFF.md`·`PROJECT_STATUS.md`의 main 줄, `context/audits/`)은 main 그대로다. `context/audits/CLOSED_UNMERGED.json`에는 #25의 기록이 없고 이 branch도 더하지 않았다.

합친 뒤 깨끗한 tree의 `a5301f9`에서 돌린 것:

| 명령 | 종료 상태 | 출력 |
|---|---|---|
| `mise exec -- make docs-check` | 0 | `merge-make-docs-check.txt`. `validate_bundle.py`와 `test_pr_audit.py`(60 tests OK) |
| `mise exec -- make check` | 0 | `merge-make-check.txt`. web 77건, Go `ok` 21줄 가운데 `(cached)` 18줄(Go 입력이 `12ee70c`와 같다: cache 없이 돈 결과는 위의 `rec-make-check.txt`) |
| `mise exec -- go test -count=1 -v -run TestNoLogCallCarriesAnError ./internal/telemetry/...` | 0 | `merge-telemetry-test.txt`. PASS: #27은 log 줄을 더하지 않았다 |
| `git diff --check origin/main...HEAD` | 0 | 출력 파일 없음 |

`git diff --stat origin/main HEAD`의 끝 줄은 `131 files changed, 13221 insertions(+), 197 deletions(-)`다(이 증거 commit 전).

## main 위로 옮긴 diff의 리뷰(아홉째)와 그 뒤의 문서 정리 · 2026-12-22

PR #30(`agent/P1-004B-2`, base main)의 head `de88c86`, 범위 `origin/main`(`7f1d88d`)`..de88c86`을 본 reviewer 둘: Codex CLI 0.179.0(model gpt-6.3-astra) Part A `P1-004B_rec_codex_1a.md`(기록, PASS, low 4: A-T1–A-T4), Part B `P1-004B_rec_codex_1b.md`(code, PASS, low 5: B-1–B-5), 새 문맥의 Claude Code reviewer(model claude-opus-5-5) `P1-004B_rec_claude_1.md`(PASS, low 1: R9-1, 관찰 셋). 모두 high·medium 없음. 판정과 심각도는 보고서 그대로다. 이 절의 commit은 문서만 고친다(code와 test는 바꾸지 않는다).

| id | 보고서 | 한 것 |
|---|---|---|
| A-T1, B-1 | Codex rec-1a, rec-1b | 고쳤다. ADR-023 결정 6(어느 검사였는지는 감사 기록의 target에만, 기록을 쓰지 못하면 그 실패의 log 줄)과 결정 8의 actor 문단(요청마다의 log 줄은 추적 id·`errorClass`·`code`만, 검사는 `config.unverified` 기록들에서, 기록에 추적 id가 없어 요청 하나와 검사를 잇지 못한다), ADR-024 한계 15(`revision_unverified`의 줄은 `code`도 싣는다), RECOVERY.md의 "`request failed` 줄을 찾고" 문장(감사 기록으로 찾는 법, 기록이 하나뿐인 것, 요청과 잇지 못하는 것, 기록을 쓰지 못했을 때의 줄) |
| A-T2 | Codex rec-1a | 고쳤다. 위 "명시 승인이 필요한 변경에 닿는 곳"과 `ACTIVE_TASKS.yaml`의 `delivery.approval`에 log의 가림을 바꾼 호출하는 쪽의 경로를 더했다 |
| A-T3 | Codex rec-1a | 고쳤다. `delivery`의 pr·ci·review·approval을 지금의 사실로 적고, `pull_request`를 #30으로 바꿨다(#25는 note에 남긴다) |
| A-T4 | Codex rec-1a | 고쳤다. "다른 task 28개" → 27개 |
| B-2 | Codex rec-1b | 고쳤다. ADR-024 한계 7의 허용 함수 "넷" → 다섯(`internal/configrepo.auditFailure`를 목록에 더함), "(마) 허용한 함수 넷" → 다섯 |
| B-3, B-4, B-5 | Codex rec-1b | 고치지 않았다(test의 변경이다). 아래 "열린 low" |
| R9-1 | Claude rec-1 | 고쳤다. `ADR-029`와 `scripts/validate_bundle.py`가 허용하는 task status는 `TODO`·`IN_PROGRESS`·`IN_REVIEW`·`DONE`·`BLOCKED`이고(validator는 task status를 검사하지 않는다) 제안을 뜻하는 값이 없다. status는 `TODO`로 두고 P1-004F·G·H의 title 앞에 "제안(승인 전): "을 붙였다 |
| 관찰 (a) | Claude rec-1 | A-T3과 같이 고쳤다 |
| 관찰 (b) | Claude rec-1 | 다음 단계로 적었다: #30이 main에 들어간 뒤의 문서 PR에서 `context/audits/CLOSED_UNMERGED.json`에 #25의 기록(`replaced_by` 30)을 더한다. `scripts/pr-audit.py`는 `replaced_by`가 `MERGED_INTO_MAIN`인 PR일 때만 그 기록을 받으므로 이 branch에서는 넣을 수 없다. `HANDOFF.md`, `PROJECT_STATUS.md`, `context/audits/2026-12-21_RECOVERY.md`의 P1-004B 줄 |
| 관찰 (c) | Claude rec-1 | 고치지 않았다: 원격의 `agent/P1-006-2`가 `de88c86`을 가리킨다. 조정하는 세션이 확인할 일이다 |

### 열린 low (아홉째)

| id | 보고서 | 내용(보고서의 제목) |
|---|---|---|
| B-3 | Codex rec-1b | 새 분류기 test가 SQLSTATE의 길이와 글자 경계를 따로 지키지 않는다(`len != 5`, `c < '0'`, `c < 'A'`를 빼도 fixture가 모두 통과한다. 글자가 든 올바른 SQLSTATE의 긍정 사례가 없다) |
| B-4 | Codex rec-1b | revision log test가 수준·횟수·더한 필드의 변경을 받아들인다(`Error`→`Info`, 두 번, `check` 필드를 더함. `manifest_format`이 test 표에 없다) |
| B-5 | Codex rec-1b | git 경고의 가림 확인이 다시 만든 JSON을 본다(같은 이름의 필드가 둘이면 앞의 것이 사라진 map을 본다) |

## 출처 commit을 다시 만든 것 (2026-12-28, BL-267, 소유자 결정 35 ■ 3의 나)

이 문서가 옛 id로 가리키는 commit 21개(`d566531..076edb9`)를 저장소의 noreply 식별 정보로 다시 만들어 원격의 새 branch `agent/P1-004B-1-public`(head `81f58e3`. 범위의 바닥은 `eedf860`이고 head의 부모는 `8eb0afc`다)에 두었다. 옛 id와 새 id는 [`commit_map.tsv`](commit_map.tsv)에 있다: 이 문서와 task 기록의 옛 id는 그 표로 찾는다.

- 동일성: 21개 모두 tree, message, 두 시각이 옛것과 같다. tree의 값은 대응표에 쌍마다 있다(`git rev-parse <id>^{tree}`, 2026-12-30에 git에서 읽어 적었다: 21쌍이 모두 같다). 표의 옛 id 21개는 `git rev-list d566531..076edb9`와, 새 id 21개는 `git rev-list eedf860..81f58e3`과 같은 집합이다.
- 식별 정보: 21개 모두 작성자와 commit한 이의 주소가 저장소의 noreply 주소다(`git log --format='%ae %ce' eedf860..81f58e3 | sort | uniq -c`: 한 가지, 21).
- 원본은 로컬의 `agent/P1-004B-1`(`076edb9`)에 그대로 있다. force push는 하지 않았다: 원격의 같은 이름 branch는 바뀌지 않았다.

### 내용과 metadata의 확인: 때마다 무엇을 보았나

찾은 값은 적지 않는다.

**올리기 전 (2026-12-28).** commit을 다시 만든 agent가 했다. 실행 기록과 출력 파일이 작성 agent의 장비에 남아 있어 2026-12-30에 거기서 옮긴다. 시각은 실행 기록, 출력 파일, git의 reflog에서 읽었다(KST).

| 시각 | 한 일 |
|---|---|
| 15:31:27 | 소유자의 답(결정 35)이 왔다 |
| 15:32:23 | 일을 맡겼다. 맡은 agent가 15:32:26에 답을 읽었다 |
| 15:33:27–15:33:43 | **원본** 21개(`d566531..076edb9`)를 검사했다. 다시 만든 것은 아직 없었다. 넷이 이때 이미 나왔다 |
| 15:35:31 | 답을 기록한 commit `5db534b1`(로컬) |
| 15:37:03 | 21개를 다시 만들었다. 15:37:04에 branch를 만들었다 |
| 15:37:07–15:37:25 | 다시 만든 것을 검사했다 |
| 15:38:57 | push를 시작했다. 원격을 좇는 ref는 15:38:59에 바뀌었다 |

다시 만들기와 올리기는 답을 기록한 뒤에 시작했다. 원본을 읽고 검사한 것(준비)은 답이 온 뒤, 기록되기 전에 시작했다. 이 문서의 앞 판은 15:33의 검사를 다시 만든 commit의 것으로 적었다: 틀렸다.

| 명령 | 본 것 | 결과 |
|---|---|---|
| 21개의 header, message, 파일 이름, 더하고 뺀 줄을 정규식으로 찾는 일회용 script(저장소에 없다)를 두 번 돌렸다: 15:33에 원본 `scan.py -v commits <repo> d566531..076edb9`, 15:37:07에 다시 만든 것 `scan.py commits . eedf860..agent/P1-004B-1-public` | home 경로, 계정 이름, 장비의 이름과 기종, `.local` 이름, 사설 IP, MAC과 IPv6 주소, 주소 꼴의 글(시험용 예약 domain과 noreply는 뺐다), 계정별 임시 directory, agent의 임시 directory, private key와 token의 꼴 | 원본: header의 주소와 아래의 넷. 다시 만든 것: **넷이 나왔다**: `mutation-tool.txt`(`e935052`, 원본 `d40578b`)에 agent의 임시 directory 한 줄(운영체제의 사용자 번호가 들어 있다), `mutation7-output.txt`(`81f58e3`, 원본 `076edb9`)에 계정별 임시 directory 세 줄. 나머지는 0건 |
| 다시 만든 것: `gitleaks git --redact --log-opts=eedf860..81f58e3` (15:37:23) | 비밀 | 0건 |
| 다시 만든 것: `git log --format=%B eedf860..81f58e3`에서 link와 trailer (15:37:20 뒤) | message | 21개 가운데 19개에 Claude session의 link가 있다 |
| 21쌍의 commit object를 대어 봄 (15:37:07까지) | tree, message, 두 시각, 식별 정보 | 모두 같고 식별 정보는 noreply 하나다 |

그 agent는 넷과 link를 조정 agent에게 알리고 받아들일지를 물었다. **조정 agent는 소유자에게 먼저 묻지 않고 올렸고, 올린 직후(15:39 KST) 넷과 link가 남아 있다는 것과 그대로 둔 까닭을 소유자에게 알렸다.** 그때는 소유자의 답이 기록에 없었다. 답은 2026-12-30에 왔다(아래 "소유자의 답"). 까닭으로 든 것: 두 파일은 같은 내용으로 이미 `main`에 있었고, 같은 종류의 link도 `main`의 message에 있었다.

**올린 뒤 (2026-12-28 15:39 KST).** 기록을 쓴 agent가 `git log -p --format= eedf860..81f58e3`의 더한 줄을 다시 찾았다: `/Users/<이름>` 0, `/home/<이름>` 0, `.local` 0, private key의 머리 0, 주소 꼴은 `example.invalid`와 `example.test`뿐. 임시 directory의 두 종류는 이 찾기에 없었고, 이 문서의 앞 판은 이 결과만 적어 앞의 넷과 link를 빠뜨렸다.

**2026-12-30 (PR #67 독립 리뷰 1차와 2차 뒤).** 같은 script를 다시 돌려 같은 넷을, gitleaks로 0건을, link 19개를 보았다. 네 줄은 올리기 전에 `main`의 이력에 같은 줄로 공개되어 있었다(`5e8a496`, 2026-12-22. `603b33a`까지 있었고 `a4ff399`가 가렸다). link가 있는 message는 `603b33a`까지의 `main`에 551줄이 있다. 새로 드러난 값의 종류는 없다.

**앞 판의 고침.** PR #67의 1차 수정은 "올리기 전의 확인이 계정별 임시 directory를 찾지 않았다"고 적었다. 틀렸다: 찾았고, 나왔고, 묻지 않고 올렸고, 기록에서 빠졌다. 소유자 결정 35 ■ 3의 나는 올리기 전에 남아 있지 않은지 확인하라고 적었다: 남아 있는 채 올린 것이 그 결정의 잔여 위험에 드는지를 소유자에게 물었다. 올라간 branch는 바꾸지 않았다.

**소유자의 답 (2026-12-30, [소유자 결정 40](../../audits/2026-12-30_OWNER_DECISION_40.md) ■ 다와 그 보충).** 네 줄은 그 기록의 97–106행의 조건이 모두 붙어 잔여 위험에 든다. session link는 소유자가 자기 계정에서 그 session이 Private인 것을 확인하고 잔여 위험으로 수용했다: agent가 본 것이 아니고 그 날의 상태다. 둘 다 BL-322가 추적한다.

### BL-267의 닫는 기준 (2026-12-30에 대어 봄)

갈래 (ㄴ)이다. **하나가 채워지지 않아 닫지 않았다.**

| 기준 | 본 것 | 결과 |
|---|---|---|
| 21개가 새 이름의 branch로 원격의 ref에서 닿는다 | `git ls-remote origin 'refs/heads/agent/P1-004B-1*'`: `agent/P1-004B-1-public`이 `81f58e3`. `git rev-list eedf860..81f58e3`: 21개 | 채움 |
| 이 문서가 ref의 이름과 대응표를 적고, 표가 21개를 모두 든다 | 표의 옛 id와 새 id가 `git rev-list d566531..076edb9`와 `eedf860..81f58e3`의 집합과 같다. 이름이 든 다섯이 모두 있다 | 채움 |
| 대응하는 commit마다 tree가 같고 값이 표에 있다 | 쌍마다 `git rev-parse <id>^{tree}`: 21쌍이 같고 표의 값과 같다. message와 두 시각도 21쌍이 같다 | 채움 |
| 옛 id를 적은 기록이 표를 가리킨다 | 이 문서, task P1-004F, P1-004G, P1-004H, BL-121(BL-084, BL-120, BL-122도)에 `commit_map.tsv`가 있다 | 채움 |
| 작성자와 commit한 이의 주소가 noreply다 | `git log --format='%ae %ce' eedf860..81f58e3`: 21개 모두 | 채움 |
| 올리기 전에 내용과 metadata를 확인한 명령과 결과가 있다 | 위의 "올리기 전" 표 | 채움 |
| **내용에 가릴 것이 나오면 올리지 않고 소유자에게 묻는다** | 넷과 session link가 나왔는데 묻기 전에 올렸다. 소유자는 뒤에 알았고 뒤에 수용했다. 그 순서는 되돌릴 수 없다 | **채우지 못함** |
| 원본은 로컬에 있고 force push는 없다 | `git rev-parse agent/P1-004B-1`: `076edb9`. 원격의 같은 이름은 `d566531` 그대로다. `git branch -r --contains 076edb9`: 없다 | 채움 |
| 답이 기록되기 전에는 어느 갈래도 시작하지 않는다(다시 만들기와 올리기) | 답 15:31:27, 그 기록의 commit `5db534b1` 15:35:31, 다시 만들기 15:37:03, push 15:38:57(위의 시각 표). 원본을 읽고 검사한 것(준비)은 15:33:27에, 곧 답이 온 뒤이고 기록되기 전에 시작했다 | 채움: 다시 만들기와 올리기에 대하여 |
| session link를 확인한 결과가 있고 소유자에게 보고했다 | 결정 40의 기록의 표. 조정 agent가 2026-12-30에 보고했고 소유자가 답했다 | 채움 |
| 필요한 조치를 했다 | 소유자가 정한 조치는 없다. 앞으로의 기록에 session URL과 id를 넣지 않는 규칙은 PR #68이 `main`에 넣었다(`c3fff406`) | 채움 |

채우지 못한 하나를 뒤의 두 답으로 갈음해도 되는지 2026-12-30에 소유자에게 물었고 답은 아직 없다. **그래도 된다는 명시적인 답이 있어야 닫는다.** 아니라는 답, 아직이라는 답, 더 하라는 답이면 열어 두고, 소유자가 정한 것이 채워진 뒤에 닫는다. 이 항목이 열려 있는 것은 BL-084, BL-120, BL-121, BL-122와 task P1-004F, P1-004G, P1-004H를 막지 않는다: 넷의 `dependencies`와 셋의 `blocked_on`은 비어 있고, 기다리던 commit은 원격에 있다.
