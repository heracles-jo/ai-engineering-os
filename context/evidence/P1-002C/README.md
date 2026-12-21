# P1-002C 증거 — rollback이 옛 tree의 raw file mode도 지금의 규칙으로 검사한다

- 결정: [ADR-030](../../../docs/adr/ADR-030.md) (제안, 명시 승인 대상)
- branch `agent/P1-002C-1`, base main `7f1d88d`. 검증한 commit은 code·test·문서의 commit `5ece0c5`(깨끗한 tree)이고, 이 증거는 그 다음 commit에 있다.
- 모든 검증은 구현한 세션(Claude Code, model claude-opus-5-5)이 했다. **독립 검증이 아니다.** 독립 리뷰, push·PR, CI, 사용자 승인은 아직이다.
- host: macOS arm64, git 2.56.1. host의 부하가 높았다(다른 검증이 같이 돌았다). 시간 초과는 나지 않았다.

## 실행한 명령과 결과

| 명령 | 결과 | 파일 |
|---|---|---|
| `mise exec -- go test -count=1 -run TestRestoreChecksTheRawTreeAsTheDoorDoes ./internal/configrepo/` (고치기 전 code + 새 test) | **FAIL**(기대한 실패: rollback이 `<nil>`, 올리기는 `bundle.invalid`) | [regression_red_green.txt](regression_red_green.txt) |
| 같은 test와 `TestRestore*`·`TestARestored*` (고친 뒤) | PASS 10건 | [regression_red_green.txt](regression_red_green.txt) |
| `mise exec -- make check` (`5ece0c5`) | exit 0 | [make_check.txt](make_check.txt) |
| `git fetch origin` 뒤 `mise exec -- make docs-check` (`5ece0c5`, origin/main `7f1d88d`) | exit 0 (`validate_bundle.py`, `test_pr_audit.py` 60 tests OK. 중간의 `pr-audit:` 줄은 그 test들이 일부러 낸 실패의 출력이다) | [docs_check.txt](docs_check.txt) |
| `GOFLAGS='-count=1 -timeout=20m' AEOS_TEST_OWNER=p1-002c mise exec -- make test-integration` (`5ece0c5`) | exit 0 (PostgreSQL 18.7, `internal/configrepo` 508초) | [test_integration.txt](test_integration.txt) |
| `mise exec -- make contract-breaking` | exit 0 (`No changes detected`) | [contract_and_diffcheck.txt](contract_and_diffcheck.txt) |
| `git diff --check origin/main...HEAD` | exit 0 (`5ece0c5`에서. 증거 commit `5274ddc`까지 넣으면 `make_check.txt`의 줄 끝 공백 셋 때문에 exit 2였다: 리뷰 1차가 찾았고 그 사본의 공백을 지웠다. 아래 2차) | [contract_and_diffcheck.txt](contract_and_diffcheck.txt) |
| 변형 다섯 (`go test -overlay`) | 다섯 모두 새 저장소 test가 실패(검출) | [mutations.txt](mutations.txt) |
| 변형 m1을 통합 test에 | 새 통합 test가 실패(검출). script의 종료 상태는 그 줄을 잡지 못해 비어 있다: 판정은 `--- FAIL` 줄로 한다 | [mutations.txt](mutations.txt) |

통합 test가 끝난 뒤 label `aeos.owner=p1-002c`인 container는 없다(`docker ps -a --filter label=aeos.owner=p1-002c`가 빈 답). script가 자기 container를 지운다.

## 수용 기준과 test
- (1) 그런 tree를 옛 git이 남겼을 모양으로 저장소에 넣고 그 revision으로 rollback하면 거부되고 head·저장소·기다리는 commit이 그대로다:
  - `TestRestoreChecksTheRawTreeAsTheDoorDoes`(저장소 함수): `--strict`를 모든 git 명령에서 빼는 wrapper(`olderGit`)로 `100664` 항목의 revision을 게시하고, 저장소가 그 tree를 `fsck.badFilemode=error`로 짚는 것을 확인한 뒤, 두 revision을 더 게시하고 그 revision으로 `Restore`한다. 위반이 같은 tree의 올리기와 같고(`[bundle.invalid]`), head·저장소의 객체(pack 색인의 목록)·staging이 그대로다.
  - `TestRollbackChecksTheRawTreeAsTheDoorDoes`(PostgreSQL): `Service.Rollback`(REST의 길)과 `Service.WorkerRollback`(Worker RPC의 길)이 같은 위반을 답하고, revision이 셋 그대로, 저장소의 head 그대로, staging이 비고, 감사 `config.rejected`가 `config_scope:<id> rules:bundle.invalid`로 셋(올리기 하나, rollback 둘), `config.rolled_back`은 없다.
- (2) 정상 revision으로의 rollback은 그대로 된다: 두 새 test의 끝(같은 저장소에서 정상 revision의 rollback이 된다)과 기존 rollback test 전부(`make check`, `make test-integration`).
- (3) 그 검사를 빼면 (1)의 test가 실패한다: 변형 m1(호출을 뺀다)과 m2(`strictObjects`를 뺀다)가 저장소 test를, m1이 통합 test를 실패시킨다. 고치기 전의 code에서도 실패했다.
- 거부의 종류와 감사: 내용의 위반(422 `config_rejected`, `bundle.invalid`)이고 `config.rejected`로 감사한다(ADR-030 결정 3). m3(5xx로 돌림)와 m4(다른 규칙)가 그것을 test가 본다는 것을 보인다. 객체를 잃은 저장소는 5xx로 남는다(`TestRestoreFromARepositoryThatLostAnObject`가 그대로 지난다).

## 확인하지 못한 것
- 실제 2.37.2 이하의 git이 받아들인 저장소(흉내 낸 것으로만 시험했다), `100664`가 아닌 mode의 rollback.
- HTTP handler와 gateway를 거친 끝에서 끝까지의 rollback, 실제 binary smoke, Linux container, Windows.
- rollback 하나에 더해진 시간과 memory(재지 않았다: ADR-030 한계 3).
- ADR-030 한계 2(올리기는 지났지만 rollback은 거부되는 경우)는 읽은 것이고 재지 않았다.

## 독립 리뷰 1차 뒤 (2차 검증, commit `50d6f6a`)
리뷰 1차(`5274ddc`): Codex CLI 0.179.0(gpt-6.3-astra) PASS low 6, 새 문맥의 Claude reviewer(claude-opus-5-5) PASS low 4. 고친 것과 그 검증이다. 모두 구현한 세션이 했다(독립 검증 아님). 수정 commit을 reviewer가 다시 본 결과는 PR #32에 적는다.

| 명령 (`50d6f6a`, 깨끗한 tree) | 결과 | 파일 |
|---|---|---|
| `mise exec -- make check` | exit 0 | [make_check_round2.txt](make_check_round2.txt) |
| `git fetch origin` 뒤 `mise exec -- make docs-check` (origin/main `7f1d88d`) | exit 0 | [docs_and_diffcheck_round2.txt](docs_and_diffcheck_round2.txt) |
| `git diff --check origin/main...HEAD` | exit 0 | [docs_and_diffcheck_round2.txt](docs_and_diffcheck_round2.txt) |
| `GOFLAGS='-count=1 -timeout=20m' AEOS_TEST_OWNER=p1-002c mise exec -- make test-integration` | exit 0 (PostgreSQL 18.7, `internal/configrepo` 654초) | [test_integration_round2.txt](test_integration_round2.txt) |
| 변형 아홉(`go test -overlay`, 저장소 test) | 아홉 모두 검출 | [mutations_round2.txt](mutations_round2.txt) |
| 변형 m6(root tree만 검사) + 통합 test | 검출(script exit 1, `--- FAIL`) | [mutation_integration_round2.txt](mutation_integration_round2.txt) |

`make contract-breaking`은 다시 돌리지 않았다: 2차는 `api/`와 proto를 바꾸지 않는다(1차의 결과는 위). 통합 test 뒤 label `aeos.owner=p1-002c`인 container는 0개다.

| low | 한 것 |
|---|---|
| Codex L1 `door`를 지우지 못하면 pack이 staging에 남는다 | **열어 두었다.** 올리기의 같은 자리(검사용 사본 `scan-neutral`·`scan-paths`의 `defer os.RemoveAll`)도 오류를 보지 않는 main의 동작이라 code는 두고 ADR-030 한계 7에 적었다 |
| Codex L2, Claude L3(일부) 성공한 길의 삭제를 test가 보지 않는다 | `TestRestoreChecksTheRawTreeAsTheDoorDoes`가 성공한 rollback 뒤 staging에 `door`가 없는 것을 본다. 변형 m7이 걸린다. 거부의 길은 바깥 directory가 통째로 지워지는 것(`waiting`이 빈다)으로 본다 |
| Claude L1 하위 directory | 같은 test를 `odd.md`·`sub/odd.md` 둘로 돌리고(`oddRevision`이 한 단계 아래 tree도 고친다), 통합 test는 `sub/odd.md`를 쓴다. 변형 m6이 둘 다에서 걸린다 |
| Claude L3 순서와 검사 자리 | `TestRestoreChecksTheRawTreeFirstAndInTurn`: 오늘의 scan 규칙에도 걸리는 tree의 rollback이 올리기와 같은 첫 답(`bundle.invalid`)을 내고(m8이 걸린다), 자리가 없으면 검사 없이 `ErrBusy`다(m9가 걸린다). **열어 둔 일부**: 자리를 얻은 뒤 `CheckTimeout`을 걸기 전으로 옮기는 변형은 잡지 못한다(상수 2분을 test가 바꿀 수 없다: ADR-030 한계 8) |
| Codex L3 크기 한도 | ADR-030 한계 3을 16 MiB(`maxTotalBytes`)와 출력 상한 32 MiB로 고쳤다 |
| Codex L4 아포스트로피가 든 git 경로 | `olderGit`가 경로의 `'`를 `'\''`로 바꿔 넣는다. `/Users/O'Brien/bin/git`으로 만든 script가 `sh`에서 그 경로를 그대로 낸다(scratch의 작은 Go 프로그램으로 확인, 저장소의 test는 아니다) |
| Codex L5, Claude L2 줄 끝 공백 | `make_check.txt`의 공백을 지우고 첫 줄에 적었다. 2차의 diff-check는 exit 0 |
| Codex L6, Claude L4 PR 전의 기록 | `ACTIVE_TASKS.yaml`(IN_REVIEW, PR #32, delivery), `HANDOFF.md`, `PROJECT_STATUS.md` |
| ADR-030 한계 2 | "재지 않았다"를 Claude reviewer의 재현(thin bundle로 부모에서 물려받은 옛 하위 tree)과 Codex reviewer의 확인으로 바꿨다 |
