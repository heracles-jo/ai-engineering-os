# P1-003C 증거

- Task: P1-003C 설정 rollback · 결정: [ADR-017](../../../docs/adr/ADR-017.md) (승인: 사용자, 2026-12-20, PR #17 merge `835fc6d`) · 날짜: 2026-12-20
- 환경: macOS arm64(APFS), Go 1.27.5, PostgreSQL 18.7 (digest 고정 container), git 2.56.1, gitleaks 8.30.1, buf 1.76.0, oasdiff(`make contract-breaking`이 돌린다). Linux 실행은 Debian 13 container(arm64, uid 1000, git 2.47.3).
- 모든 검증은 구현한 같은 세션이 했다. **독립 검증이 아니다.** reviewer agent도 이 세션이 띄운 것이다.
- 이 directory의 출력에는 passphrase, 세션 cookie, private key, DB password, 등록 code가 없다. smoke 출력은 UUID·hash·시각·port를 가렸다. smoke script와 변형 검사 script는 저장소에 넣지 않았다(smoke script는 실행할 때 passphrase를 만든다. 단계는 아래에 적었다).
- Worker가 파일을 쓰는 모든 test와 smoke는 임시 directory에서 했다. 실제 홈 directory와 실제 Keychain은 건드리지 않았다(smoke의 Worker key는 `--key-storage file`).

## 수용 기준과 증거
수용 기준(ACTIVE_TASKS): "옛 revision의 내용으로 새 revision을 만든다(이력은 앞으로만 간다), 모든 Worker가 그 내용으로 수렴, 권한 없는 rollback 거부, 감사 기록". 사용자 결정 D22(REST와 Worker 명령), D23(권한은 게시와 같다), D24(옛 내용을 지금의 규칙으로 다시 검사하고 거부).

| 기준 | 증명한 테스트 | 계층 |
|---|---|---|
| 옛 revision의 내용으로 **새 revision**을 만든다, 이력은 앞으로만 | `TestRestoreMakesACommitOfTheOldContent`(tree는 대상의 tree 그 object, 부모는 head 하나, author·message, 이력의 commit은 그대로), `TestRestoreTwice`, `TestRestoreOfWhatTheHeadHolds`(같은 내용이면 만들지 않는다), `TestRestoreNeedsCommitsOfTheRepository`, `TestARestoredCommitAddsOnlyItself`(저장소에 더해지는 것은 commit object 하나), `TestRollbackMakesTheNextRevision`(다음 순번, 서명 검증, `restoresSeq`, 옛 revision 행 그대로), `TestRollbackRefuses`(옛 head 위의 요청, 다른 scope의 revision, 없는 revision, head 자신), `TestRollbackIsIdempotent`, `TestConcurrentRollbacksHaveOneWinner`(같은 head의 rollback 넷 중 하나만, 4회. 그리고 게시와 겨뤄 하나만), `TestARollbackAnsweredAsAnEarlierOneLeavesNothing`, `TestWhatARevisionRestoresInTheDatabase`(migration 00009를 SQL로), `TestRollbackConfig`(REST: 202, body 검증, `Idempotency-Replayed`), `TestConfigErrors`, 계약 test(OpenAPI 0.10.0 `rollbackConfig`). smoke 4번 | 저장소, service + DB, DB(SQL), API, binary |
| 모든 Worker가 그 내용으로 수렴 | `TestARollbackReachesEveryPC`(실제 gateway, 실제 mTLS, Worker 둘: 그 뒤 생긴 파일은 없어지고 지워진 파일은 돌아온다, 요청한 PC도 명령이 아니라 Worker가 바꾼다). smoke 4·5·8번(두 PC의 파일이 대상 revision과 byte 단위로 같다), 9번(새로 등록한 PC가 같은 파일에 이른다) | gateway + Worker, binary |
| 올리지 않은 변경이 있는 PC (ADR-017 결정 7) | `TestARollbackReachesEveryPC`의 뒷부분(offline PC가 고친 두 파일: rollback이 바꾸는 파일과 지우는 파일 둘 다 충돌로 남고 그 PC의 내용 그대로, 다른 PC로 가지 않는다). smoke 6번(rollback이 건드리지 않는 파일의 변경은 다음 revision으로 올라간다), 7번(같은 파일은 충돌, `rollback` 명령이 "이 PC에 충돌이 있다"고 말한다) | gateway + Worker, binary |
| 권한 없는 rollback 거부 (D23) | `TestWhoMayRollBack`(공용 scope는 owner·admin만, 남의 개인 scope는 닿지 못한다, 거절된 요청은 commit을 만들지도 검사를 돌리지도 못한다), `TestAWorkerRollsBackItsOwnersOwnScope`(공용 scope는 주인이 owner여도 거부, 남의 scope는 없음), `TestRollbackConfig`·`TestOneRollbackAtATime`·`TestConfigErrors`(gateway: 인자, 인증서 하나에 게시와 rollback을 합쳐 하나), `TestConfigNeedsASessionAndAStore`. smoke 4번(세션 없음 401, 없는 scope 404), 8번 | service + DB, gateway, API, binary |
| 감사 기록 | `TestRollbackMakesTheNextRevision`(`config.rolled_back`의 target, `config.published`는 따로 없다), `TestAWorkerRollsBackItsOwnersOwnScope`(`worker:<id>`, `published_by_worker`), `TestRollbackChecksByTheRulesOfNow`(`config.rejected`). smoke 9번(6건 모두 `restores_seq`가 같은 scope의 앞선 순번) | service + DB, binary |
| 옛 내용도 지금의 규칙으로 검사 (D24) | `TestRestoreChecksTheContentAgain`(그때는 통과했고 지금은 걸리는 내용: 거부, 남는 것 없음), `TestRestoreChecksItsOwnCommit`, `TestRollbackChecksByTheRulesOfNow`, `TestRestoreFromARepositoryThatLostAnObject`(저장소의 고장은 거부가 아니다), `TestRestoreWaitsItsTurn`(검사 자리를 기다린다) | 저장소, service + DB |
| Worker 명령 (D22) | `TestListConfigRevisions`·`TestRollbackConfig`(gateway), `TestRollbackAnswers`(없는 순번, head 자신, head가 움직임, 등록 안 됨, 폐기된 인증서, 설정 저장소 없는 Control Plane), `TestConfigHistoryAndRollbackArguments`, `TestDescribeHistory`, `TestDescribeRollback`, 계약 test(`ListConfigRevisions`, `RollbackConfig`). smoke 3·5·7·8번 | gateway, Worker, 명령, binary |

## 실행한 명령과 결과
제품 code의 최종 commit은 `cb3545a`다(리뷰의 결함을 고친 것). 그 뒤의 commit은 문서와 이 기록만 바꾼다. 아래의 출력은 모두 그 소스에서 돌린 것이다.

| 명령 | 결과 | 출력 |
|---|---|---|
| `mise exec -- make check` | exit 0. validator: 22 NOT_RUN, 7 PARTIAL, 1 PASSED. 문서를 다 쓴 뒤 마지막으로 돌린 출력이다(`(cached)`는 같은 소스로 바로 앞에 돌린 결과) | [make_check_local.txt](make_check_local.txt) |
| `mise exec -- make test-integration` | exit 0 (package 16개, PostgreSQL 18.7 container) | [test_integration_local.txt](test_integration_local.txt) |
| 같은 통합 test를 `TZ=Asia/Seoul`, `-race`로 (`configrepo`, `gateway`, `worker/...`, `controlplane`, `tenant`, `configspec`, `cmd/...`, `api`, `db/migrations`) | exit 0 (package 11개), race 없음 | [race_integration_local.txt](race_integration_local.txt) |
| `mise exec -- make contract-breaking` | exit 0 (`buf breaking` 통과, oasdiff "No breaking changes": `origin/main` 대비) | [contract_breaking_local.txt](contract_breaking_local.txt) |
| 변형 검사 (DB 없이) | 46개 모두 검출. 실행 뒤 바뀐 채 남은 소스 파일 0개 | [mutation_check.txt](mutation_check.txt) |
| 변형 검사 (PostgreSQL) | 24개 중 23개 검출(migration 00009의 SQL 변형 4개 포함). 남은 하나는 결과가 같은 지름길이다(아래). 그래서 script의 exit는 1이다. 실행 뒤 바뀐 채 남은 소스 파일 0개 | [mutation_check_db.txt](mutation_check_db.txt) |
| 실제 binary smoke (Control Plane 1, Worker 2 + 새 PC 1, PostgreSQL) | exit 0: 기다린 조건이 모두 시한 안에 찼다 | [smoke_local.txt](smoke_local.txt) |
| Linux container에서 test binary | 11개 묶음 모두 exit 0 | [linux_container.txt](linux_container.txt) |
| `gitleaks git`(이 branch의 commit), `gitleaks dir context/evidence/P1-003C` | 0건 | 아래 "gitleaks" |
| PR의 CI ([#17](https://github.com/heracles-jo/ai-engineering-os/pull/17)) | run 50604055619(`d59c84d`): Linux amd64·macOS arm64 모두 success. 그 뒤의 commit은 이 기록만 바꾼다 | - |

### reviewer agent가 낸 결함과 처리
같은 세션이 띄운 agent가 `464bedd..6b7db3b`를 읽고 냈다(단위 test와 build는 돌렸고 통합 test는 돌리지 않았다). **독립 리뷰가 아니다.** high는 없었다: "rollback은 같은 호출자의 게시가 할 수 없는 일을 하지 못한다"가 결론이었다.

| # | 심각도 | 결함 | 처리 |
|---|---|---|---|
| 1 | medium (test) | `TestConcurrentRollbacksHaveOneWinner`가 rollback 둘과 이미 staged된 게시를 겨루게 해서 늘 게시가 이겼다: rollback이 이기는 경우를 돌리지 않았고, 이기면 다음 round가 `nothing_to_restore`로 실패했을 것이다 | 고쳤다: rollback끼리만 4회(같은 대상 셋, 그중 둘은 같은 key, 다른 대상 하나), 그 뒤 게시와 한 번. round마다 revision이 하나만 늘고, 답을 받은 쪽은 모두 그 revision이고, staging이 비었는지 본다 |
| 2 | medium (계약) | `PolicyVersion`을 올리면 그 전의 **모든** revision이 `config_rejected`가 된다(manifest가 자기 version을 적고 있다). ADR은 "일부"라고 적었다 | code는 그대로다(D24의 귀결이다). ADR-017 결정 3, 한계 2번, 승인받는 것 3번과 P1 계획 D24에 적었다. version을 올리는 task가 정해야 한다 |
| 3 | medium (자원, agent는 재지 않았다) | rollback마다 되살리는 파일이 저장소에 한 벌 더 쓰였다: 작은 요청 하나가 revision 크기(16 MiB까지)만큼 disk를 쓰게 한다 | **재서 확인했다**: 첫 smoke의 구성원 저장소에 object 86개(pack 9개), blob 13종 중 11종이 두 번 이상(여분 21벌), tree 17종 중 14종(여분 26벌). 고쳤다: 기다리는 것은 commit object 하나이고, `Promote`가 저장소에 있는 object를 다시 쓰지 않는다(`pack-objects --local`, 올리기에도 적용). 고친 뒤 같은 smoke: object 39개(pack 9개), 두 번 이상 0. `TestARestoredCommitAddsOnlyItself` |
| 4 | low–medium (test) | Worker test의 가짜 저장소가 만드는 rollback commit은 실제 `Store.Restore`의 것과 author·message가 다르다. 결정 7의 "지우는 파일을 그 PC가 고쳤다"는 rollback 고유의 test가 없다 | 실제 commit을 실제 Worker가 받는 것은 smoke가 본다(server가 만든 commit 5개를 Worker 둘과 새 PC가 검증·적용, `git fsck --strict`). `TestARollbackReachesEveryPC`에 "rollback이 지우는 파일을 offline PC가 고쳤다"를 더했다. 가짜 저장소의 commit은 그대로 두었다 |
| 5 | low | 같은 key의 요청 둘이 함께 검사를 지나면, 앞선 요청의 답으로 대신 답한 쪽이 만든 commit이 staging에 1시간 남았다 | 고쳤다: 그렇게 답한 요청의 commit도 버린다. `TestARollbackAnsweredAsAnEarlierOneLeavesNothing`(두 요청을 scan에서 같이 세워 두고, 시계를 요청마다 다르게 해서 commit 둘을 만든다) |
| 6 | low | 같은 초의 같은 rollback 둘은 staging의 한 자리를 같이 쓰고, 한쪽이 실패하며 치우면 다른 쪽이 503을 받는다 | 고치지 않았다: 다시 보내면 되고 잘못 기록되는 것이 없다. ADR-017 한계 9번 |
| 7 | low | 쓸 수 없는 `Idempotency-Key`의 요청도 commit을 만들고 검사(와 거부 감사)를 한 뒤에야 400이 되었다 | 고쳤다: key의 형식을 먼저 본다(`tenant.Mutation.Validate`). `TestRollbackIsIdempotent`가 그런 요청에 scan이 돌지 않는 것을 본다 |
| 8 | low | 서버 저장소가 옛 revision의 object를 잃었으면 422 `config_rejected`(`bundle.invalid`)로 답하고 거부로 감사했다: 보낸 사람이 없는 고장이다 | 고쳤다: 서버의 오류다. `TestRestoreFromARepositoryThatLostAnObject` |
| 9 | low | gateway의 call 한도(2분)가 "검사 자리 기다리기 2분 + 검사 2분"보다 짧다. 끊기면 명령은 실패라고 하는데 rollback은 되었을 수 있다 | 고치지 않았다(`PublishConfig`도 같다). 틀린 주석을 고쳤고 ADR-017 한계 12번에 적었다. 다시 실행하면 "Nothing to do"다 |
| 10 | low | client가 서버와 같은 author·message의 commit을 올릴 수 있다 | 고치지 않았다: DB의 `restores_seq`와 감사 기록은 사실 그대로다. ADR-017 결정 1과 CONTRACTS에 "author는 신원이 아니다"로 적었다 |
| 11 | low | 인계·상태 문서와 증거가 비어 있다. OpenAPI의 `restoresSeq` 설명이 REST만 말한다. `config rollback`의 출력에 test가 없다. 거부의 감사 기록이 rollback인지 말하지 않는다 | 문서를 채웠다. OpenAPI 문구를 고쳤다. 출력을 함수(`describeRollback`)로 떼어 `TestDescribeRollback`을 더했다. 감사 기록은 그대로다(ADR-017 한계 11번) |

agent가 읽고 문제없다고 한 것(옮겨 적는다. 독립 확인이 아니다): 권한을 준비와 게시 양쪽 transaction에서 보는 것, Worker와 공용 scope(Go와 migration 00008의 정책), 대상 조회가 tenant·scope에 묶인 것, 같은 `Store.check`, compare-and-swap, 누가 했는지의 기록, 모든 새 RPC가 인증서 판정(`peer()`)을 지나는 것, migration 00009, replay, 임시 directory 정리, Worker의 파일(rollback은 플랫폼이 놓은 그대로인 파일만 바꾼다), 오류 답의 문장, 명령의 시한, REST의 쓰기 시한.

### 구현하고 검증하면서 찾은 것
- **변형 검사가 찾은 test 공백 둘**: commit의 author를 test가 제품 code의 상수로 비교해서 상수를 바꿔도 통과했다(문자열을 적어 비교하게 고쳤다). Control Plane이 그 종류의 scope를 목록에 주지 않을 때 `history`가 빈 목록을 내는 길에 test가 없었다(더했다).
- 검출되지 않는 변형 하나: "대상이 head 자신이면 저장소에 묻기 전에 `nothing_to_restore`"를 빼도 결과가 같다(저장소가 두 tree가 같다는 것으로 같은 답을 낸다). git 호출 넷을 아끼는 지름길이어서 code는 그대로 두었다.
- `git index-pack`은 object가 0개인 pack을 받지 않는다(변형으로 확인했다): `Promote`가 빈 pack을 건너뛰는 것은 필요한 code다.
- gateway의 호출 제한(인증서 하나에 10초에 40번) 때문에 사례마다 RPC 여섯을 부르는 test가 `ResourceExhausted`를 받았다: 사례마다 다른 인증서를 쓰게 했다(test만).
- smoke script의 한 줄이 두 번 찍혔다: macOS의 bash 3.2가 `echo "…$(…)"` 안의 JSON을 brace expansion했다. script만 고쳤다(제품과 무관).

### 변형 검사
제품 code의 한 곳을 틀리게 바꾸고 test가 실패하는지 본다.
- DB 없이: 46개 모두 검출. 저장소가 만드는 commit(tree·부모·author·시각·같은 내용이면 만들지 않음·기다리는 것은 object 하나·저장소의 고장), `Promote`(`--local`, 빈 pack), REST(body 검증, scope, replay, 오류 code, 경로), gateway(인자, 한 번에 하나, 답의 넷, 이력의 쪽 나눔), Worker의 명령(없는 순번, head, 오류의 이름, 이력), 명령의 출력.
- PostgreSQL: 24개 중 23개 검출. 권한(사람, Worker), head를 먼저 보는 것, 다른 scope의 revision, 거부의 감사, 게시되지 못한 commit의 정리, key를 먼저 보는 것, replay, `restores_seq`의 기록과 감사, migration 00009의 제약 넷. 검출되지 않는 하나는 "대상이 head 자신이면 저장소에 묻지 않고 `nothing_to_restore`"를 뺀 것이다: 저장소가 같은 답을 낸다(위 "찾은 것").
- 처음 실행은 DB 없이 39개 중 32개(리뷰의 수정 전), PostgreSQL은 24개 중 19개(수정 뒤)였다. 검출되지 않은 12개 가운데 9개는 build되지 않는 변형이거나 바꿀 text가 두 곳에 있던 것이어서 변형을 고쳤고, 2개가 실제 test 공백이었고(author, 목록에 없는 scope의 이력: test를 더했다), 1개가 위의 지름길이다. 리뷰에서 고친 code에 변형 9개를 더했다(모두 검출).
- 변형 script는 파일을 바꾸고 test를 돌린 뒤 되돌린다. 실행 앞뒤의 `git status`가 같다.

### 실제 binary smoke에서 본 것
`bin/controlplane`과 `bin/aeos-worker`(commit `cb3545a`에서 build), PostgreSQL 18.7 container, 임시 directory. Worker는 각자 state directory와 sync directory를 가진다. look은 15초(±20%)마다다.
1. migration(schema version 9), CA·gateway 인증서·서명 key 생성, `serve`.
2. 구성원 하나가 Worker 둘(pc1, pc2)을 등록하고 `run --sync-dir`로 띄운다.
3. 로그인해서 개인 scope에 revision 1~3(파일을 고치고, 지우고, 더한다), 공용 scope에 revision 1 → 두 PC가 revision 3의 파일을 갖는다. `aeos-worker config history`(`--limit 2`, `--shared`)가 순번과 "이 PC가 따르는 것"을 보여 준다.
4. **REST로 revision 1로 되돌린다** → 202, seq 4, `restoresSeq` 1. 두 PC가 정확히 revision 1의 파일을 갖는다(그 뒤 더한 파일은 없어지고 지운 파일은 돌아온다). revision 4의 manifest는 revision 1의 것이고 commit은 새것이다: tree는 revision 1의 tree, 부모는 revision 3, author `aeos-control-plane`. 감사 `config.rolled_back … restores_seq:1`, `config.published`는 늘지 않는다. 같은 key로 다시 보내면 같은 revision(`Idempotency-Replayed`). 거절: 옛 head 위 409 `parent_mismatch`, head 자신과 head와 같은 내용의 revision 422 `nothing_to_restore`, 없는 revision과 공용 scope의 revision 422 `unknown_revision`, 없는 scope 404, 다른 요청의 key 409, key 없음 400, 세션 없음 401. 거절 뒤 seq 그대로, 기다리는 commit 0.
5. **pc2에서 `aeos-worker config rollback --to 3`** → revision 5(게시자는 구성원, 감사에 `worker:<id>`). 두 PC가 revision 3의 파일을 갖는다. 명령의 거절: head(`Nothing to do`), head와 같은 내용, 없는 순번, `--to` 없음. 20초 뒤에도 seq 5: PC는 받은 것을 다시 올리지 않는다.
6. pc1을 멈추고 pc1의 파일 하나에 줄을 더한 뒤, REST로 revision 1로 되돌린다(revision 6) → pc1을 띄우면 revision 6을 받고 **자기 변경을 revision 7로 올린다**: rollback은 올리지 않은 변경을 지우지 않는다. 두 PC가 같다.
7. pc2를 멈추고 pc2에서 `claude/settings.json`을 고친 뒤, pc1에서 `rollback --to 3`(revision 8) → pc2는 **충돌 하나**: 파일은 pc2의 것 그대로, 나머지는 revision 3대로. `listWorkers`와 `config status`에 보인다. 충돌이 있는 pc2에서 `rollback --to 2`(revision 9): 명령이 "이 PC에 충돌 1개가 있고 지워지지 않는다"고 말한다. `resolve --theirs` 뒤 두 PC가 revision 2의 파일이고 새 revision은 생기지 않는다.
8. 공용 scope에 revision 2를 게시하고 REST로 revision 1로 되돌린다(revision 3) → 두 PC의 `shared/`가 revision 1이다. `history --shared`에 `restores revision 1`. 명령의 도움말이 공용 scope는 로그인해서 되돌린다고 말한다.
9. 기록: 개인 scope의 revision 9개(사람 5, pc1 2, pc2 2. 그중 rollback 5개), 감사 `config.rolled_back` 6건·`config.published` 6건·`config.applied` 20건·`config.conflict`와 `config.conflict_resolved` 1건씩. `restores_seq` 6개 모두 같은 scope의 앞선 순번. 구성원 저장소에 server가 만든 commit 5개, `git fsck --strict` 통과, **object 39개 중 두 번 저장된 것 0**. staging에 남은 commit과 임시 directory 0. 새로 등록한 pc3가 pc1과 같은 파일에 이른다. Worker log에 파일 내용·경로 0건, 모든 log에 private key·cookie·passphrase 0건, Control Plane log의 ERROR·WARN 0건.

처음 smoke(commit `6b7db3b`, 리뷰의 수정 전)도 exit 0이었다. 그 저장소에서 중복 object를 쟀다(위 리뷰 3번).

### Linux container
Debian 13(arm64), git 2.47.3, uid 1000. macOS에서 `GOOS=linux`로 만든 test binary(commit `cb3545a`)를 돌렸다: `configrepo`의 rollback 부분(단위와 통합) 3회와 전체 1회, `worker`(실제 gateway에 Worker 둘, 이력과 rollback) 3회, `gateway` 3회, `cmd/worker` 3회, `controlplane` 5회, `api` 계약 test 1회, `configsync` 1회, `tenant`·`controlplane`·`db/migrations` 통합 1회씩. 모두 exit 0. Linux에서 실제 binary smoke는 하지 않았다.

### gitleaks
- `gitleaks git --log-opts="464bedd..HEAD"`: 이 branch의 commit에서 0건.
- `gitleaks dir context/evidence/P1-003C`: 0건.
- working directory 전체(`gitleaks dir .`)는 이번에 돌리지 않았다(P1-003A 때 낸 12건은 build 산출물과 이전 task의 test 파일의 시험용 상수이고, 이 branch가 바꾼 파일이 아니다).

## 하지 않은 것
- **독립 리뷰.** reviewer agent는 같은 세션의 것이고 한 번 읽혔다. 리뷰 뒤에 고친 code(`Promote`의 `--local`, key를 먼저 보는 것, replay의 정리, 저장소 고장의 구분)는 다시 읽히지 않았다: test와 변형 검사, smoke로만 확인했다.
- **실제 두 PC.** smoke는 한 PC에서 directory를 나눈 Worker 둘(끝에 셋)이다.
- **D24를 실제 binary로.** 실행 중인 서버의 검사 규칙을 바꿀 길이 없다. "그때는 통과했고 지금은 걸리는 내용"은 규칙을 바꿀 수 있는 가짜 scanner로 한 test만 보인다. 실제 gitleaks로 옛 revision이 걸리는 것은 보지 않았다.
- `PolicyVersion`이 바뀐 뒤의 rollback(지금 version은 하나뿐이다: code를 읽은 것이다, ADR-017 한계 2번).
- 검사 자리가 2분 넘게 밀릴 때 gateway가 `RollbackConfig`를 끊는 것(ADR-017 한계 12번: code를 읽은 것이다).
- 같은 초의 같은 rollback 둘 중 하나가 실패하며 다른 쪽에 503을 주는 것(한계 9번: 재현하지 않았다).
- migration 00009를 되돌린 schema에 이 binary를 띄우는 것(runbook에 "읽은 것"이라고 적었다).
- 큰 revision(16 MiB 가까이)의 rollback에 걸리는 시간, 이력이 긴 scope(revision 수천 개)의 `history`.
- 실제 Keychain, 실제 홈 directory, Linux host에서의 실제 binary smoke, Windows.
- 화면(P1-004A), 실제 Runtime 설정(P2).
