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
