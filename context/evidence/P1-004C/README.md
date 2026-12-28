# P1-004C · Claude Code · 2026-12-21

**지금의 branch는 agent/P1-004C-2(.claude/worktrees/P1-004C-2, agent/P1-006-2의 2f7f1b2 위)다: 아래 "main 쪽으로 옮기기".** 리뷰받은 head는 agent/P1-004C-1, .claude/worktrees/P1-004C-1이다. agent/P1-006-1의 4791f49 위에 605fe48(첫 구현), 0f77b4a(첫 리뷰 반영), d54a0b5(그 증거), 8b5fb35(둘째 리뷰 반영), ca05722(변형 검사가 찾은 훈련의 빈 곳), 9b850fa(그 증거), 624c625(셋째 리뷰 반영), 3005980(그 증거), a927392(넷째 리뷰 반영), 51c6716(그 증거), 1e26a75·a81d717(다섯째 리뷰 반영), ee36c3e(그 증거), c08de7c(여섯째 리뷰 반영), d378fbb(그 증거), a219ca7(일곱째 리뷰 반영), 05e7ff8(그 증거), 971fb32(여덟째 리뷰 반영), 그리고 이 증거 commit. push하지 않았고 PR은 없다. [설계와 한계](../../../docs/adr/ADR-026.md)(제안 상태), [복구 절차](../../../docs/runbooks/RECOVERY.md)의 "P1-004C", 위협 모델 T-46(처음에는 T-45였다: main 쪽으로 옮길 때 P1-004E가 그 번호를 먼저 써서 바꿨다. 아래의 옛 round 기록과 그 출력 파일은 T-45라고 적은 그대로 둔다). 새 의존성, migration, `.github/workflows` 변경은 없다. `scripts/test-integration.sh`의 순 변경(이 task 앞의 4791f49와 견주어)은 세 줄을 더한 것이다: `export AEOS_TEST_POSTGRES_IMAGE="$IMAGE"`와 그 위의 주석 두 줄. 605fe48에서 함께 더한 `AEOS_TEST_CONTAINER` export는 0f77b4a에서 다시 뺐다(앞의 이 문서는 뺀 것만 적었다: 셋째 리뷰 L13).

여덟째 리뷰 뒤의 수(971fb32)는 아래 "여덟째 리뷰의 결함과 조치"에, 일곱째 리뷰 뒤의 수(a219ca7)는 "일곱째 리뷰의 결함과 조치"에, 여섯째 리뷰 뒤의 수(c08de7c)는 "여섯째 리뷰의 결함 분류와 조치"에, 다섯째 리뷰 뒤의 수(a81d717: 6차 리뷰 L24, 앞의 이 줄은 1e26a75라고 했다)는 "다섯째 리뷰의 결함과 조치"에, 넷째 리뷰 뒤의 수(a927392)는 "넷째 리뷰의 결함과 조치"에 따로 있다. 그 밖의 수는 따로 적지 않으면 commit 624c625ae297a2ca4f45cb3d523d16523fdcd871의 tree에서(출력 파일마다 첫 줄에 commit과 `git status`의 줄 수가 있다), macOS arm64(Apple M1 Max)의 Docker 29.6.2, go1.27.5, `postgres:18.7@sha256:3eab16bc…9ac9`로 잰 것이다. 같은 기계에서 다른 작업들이 함께 돌고 있었다(출력 파일의 `load:` 줄: 1분 load average 40.3–61.2): 시간은 한가한 기계보다 길게 나왔다. Linux와 CI의 self-hosted runner에서는 돌리지 않았다. 출력 파일은 줄 끝의 공백만 지웠다.

## 무엇이 증명되었고 무엇이 아닌가

- **AT-025와 AT-026은 PARTIAL이다.** AT-025(`evals/CASES.json`, `docs/TRACEABILITY.csv`)를 NOT_RUN에서 PARTIAL로 올렸다: 복구를 실제로 하고 RPO·RTO를 쟀지만, "파생 리빌드"는 파생 저장소가 생기는 P4의 일이고 잰 값은 아래의 뜻뿐이다. AT-026은 PARTIAL 그대로이고 남은 것을 고쳐 적었다: 설치 전체의 복원만 훈련했고 tenant별 개별 내보내기는 검증하지 않았다. 둘 다 `verified_by: self`다.
- **잰 RPO는 훈련이 스스로 둔 간격이다.** `restore drill:` 줄의 `RPO upper bound`는 `backup create`를 시작하기 직전부터 test가 "장애"라고 정한 시각까지이고, backup 주기가 아니다. 쓰기를 멈추고 뜨는 이 방식에서 실제 RPO는 마지막 backup 뒤로 흐른 시간이다. 그래서 이 수는 목표(개인 1h/4h)와 견줄 수 없고, "목표 달성"의 근거가 아니다. RTO는 장애 시각부터 세트 검증, `backup roles`, 새 cluster 기동, role 생성, `pg_restore --create`, `backup verify --role`, 격리·감사 확인, 복구한 저장소 열기까지다. 장비 확보, 오프사이트 사본 회수, 키 재발급, 서비스 재개는 들어 있지 않다. fixture는 tenant 3, revision 3, 사용자 3이다.
- **독립 리뷰는 통과가 아니다.** 새 문맥 reviewer가 605fe48을 보고 FAIL(medium 3, low 8), Codex가 `605fe48..d54a0b5`를 보고 FAIL(high 1: H1, medium 6: M4–M9, low 4: L9–L12), 같은 범위를 새 문맥 reviewer가 보고 FAIL(medium 1: N1, low 5: N2–N6)을 냈다. 8b5fb35와 ca05722가 뒤의 둘을 반영했다. 그 수정(`d54a0b5..9b850fa`)을 Codex가 보고 FAIL(high 2: H1·H2, medium 7: M10–M16, low 2: L10·L13), 새 문맥 reviewer가 보고 PASS(low 3: R1–R3)를 냈다. 624c625가 그 둘을 반영했다. 그것(`9b850fa..3005980`)을 Codex가 보고 FAIL(medium 5: M13·M15의 남은 부분, M17–M19, low 3: L14–L16), 새 문맥 reviewer가 보고 PASS(low 4: F1–F4)를 냈다. a927392가 그 둘을 반영했다. 그것(`3005980..51c6716`)을 Codex가 두 부분으로 보고 FAIL(Part A: medium 3, low 6. Part B: medium 6, low 4), 새 문맥 reviewer가 보고 PASS(low 3: N1–N3)를 냈다. 1e26a75·a81d717이 그것들을 반영했다. 그것(`51c6716..ee36c3e`)을 Codex가 두 부분으로 보고 FAIL(Part A: medium 3, low 4. Part B: medium 6, low 7), 새 문맥 reviewer가 보고 FAIL(medium 1: R1, low 3: R2–R4)을 냈다. c08de7c가 그 가운데 이 task의 수용 기준에 필요한 것을 고치고 나머지를 한계와 제안 task로 옮겼다(아래 "여섯째 리뷰"). 그것(`ee36c3e..d378fbb`)을 Codex가 보고 Part A PASS(low 5), Part B FAIL(medium 1, low 3), 새 문맥 reviewer가 보고 PASS(열린 결함 0)를 냈다. a219ca7이 그것들을 반영했다. 그것(`d378fbb..05e7ff8`)을 Codex가 두 부분으로 보고 FAIL(Part A: medium A1, low A2–A5. Part B: medium B-M2, low B-L10–B-L13), 새 문맥 reviewer가 보고 PASS(low R5)를 냈다. 971fb32가 그것들을 반영했다. 그것(`05e7ff8..a31c3e6`: 971fb32와 a31c3e6)을 Codex CLI가 두 부분으로 보고 PASS(Part A: low 6, A6–A11. Part B: low 6, B-L12·B-L14–B-L18), 새 문맥 reviewer가 보고 PASS(low 0, 권고 셋)를 냈다: 리뷰받은 head는 a31c3e6이다(옮긴 diff 1차 리뷰 A12·L1: 앞의 글은 범위를 `d378fbb..a31c3e6`이라 했다). main 쪽으로 옮긴 diff(`2f7f1b2..0c15eaa`)를 Codex CLI가 두 부분으로 보고 PASS(Part A: low 4, A12–A15. Part B: low 6, 새 B-L19와 이월 5), 새 문맥 reviewer가 보고 PASS(low 2, L1·L2)를 냈다(아래 "옮긴 diff의 리뷰와 조치"). 아래 "결함별 조치"는 작성자의 기록이지 reviewer의 판정이 아니다.
- 이 변경은 명시 승인이 필요한 부류다(AGENTS.md): BYPASSRLS 역할과 RLS를 다루고, 운영 DB에 읽기 전용으로 접속하는 명령이 생겼으며, 검증 script를 고쳤고, ADR-026은 제안이다. ADR-026의 "승인받는 것"은 지금 열 가지다(셋째 리뷰 뒤 일곱, 넷째 리뷰 뒤 아홉, 다섯째 리뷰 뒤 열: 5차 리뷰 L22가 이 줄이 낡았다고 본 것을 고쳤다). 모두 사용자 승인을 기다린다.

## 실행한 명령과 결과

| 명령 | 종료 상태 | 결과 | 출력 |
|---|---|---|---|
| `mise exec -- make check` | 0 | web lint·test(74)·build, gofmt, vet, 단위 test(`ok` 줄 21개: `./api`가 두 번 나와 package는 20개다. cache에서 나온 줄 18개, package로 17개. 5차 리뷰 L21: 앞의 글은 줄을 package로 셌다. cache 없이 돈 셋은 `internal/backup`(16.1초)·`cmd/controlplane`(3.1초)·`internal/webui`다), build(darwin, linux/amd64), `docs-check` PASS, contract 검사 | [make_check_local.txt](make_check_local.txt) |
| `mise exec -- make docs-check` | 0 | `PASS: 30 policies / 30 trace rows / 30 acceptance cases …` | [docs_check_local.txt](docs_check_local.txt) |
| `mise exec -- go test -count=1 ./internal/backup/ ./cmd/controlplane/` | 0 | cache 없이: `internal/backup` 11.6초, `cmd/controlplane` 1.6초 | [unit_tests_local.txt](unit_tests_local.txt) |
| `AEOS_TEST_OWNER=p1-004c-impl GOFLAGS='-count=1 -timeout=20m' mise exec -- make test-integration` (CI와 같은 한도) | 0 | package 21개 ok, 실패 없음. `internal/configrepo` 278.0초(훈련 포함), `internal/worker/configsync` 223.7초, `internal/backup` 13.0초 | [test_integration_local.txt](test_integration_local.txt) |
| `AEOS_TEST_OWNER=p1-004c-impl mise exec -- make restore-test` | 0 | `TestBackupRestore` PASS(55.86초). `restore drill: 3 tenants, 3 revisions and 3 users sealed (manifest 144122 bytes, dump 141730 bytes), 1 later user excluded, 49 changes of the restored database refused, RPO upper bound 3.434235458s, RTO 10.010455875s` | [restore_test_local.txt](restore_test_local.txt) |
| 변형 104개(`GOFLAGS=-overlay=…`, worktree는 바꾸지 않는다) | 0(script) | 단위 45, CLI 7, 훈련 52: 모두 test가 실패한다. 살아남은 것은 없다 | [mutation_check.txt](mutation_check.txt) |
| `git diff --check 4791f49..HEAD` (이 증거 commit에서), `gofmt -l cmd internal`, `go vet -tags integration ./cmd/controlplane/ ./internal/backup/ ./internal/configrepo/` (624c625에서) | 0 | 출력 없음 | (보관하지 않았다) |

**앞의 실행.** ca05722(둘째 리뷰 반영)에서는 `make check` 0, `make test-integration` 0(기본 제한, `internal/configrepo` 283.0초), `make restore-test` 0(69.02초, 변경 47개), 변형 78개 모두에서 test 실패였다. 그 출력은 9b850fa의 이 directory에 있다(`git show 9b850fa:context/evidence/P1-004C/<파일>`).

**624c625를 commit하기 전의 작업 tree에서.** 훈련의 첫 실행은 실패했다: 새로 넣은 변경 하나(`drill_setting`의 설정을 지운다)에 대해 test가 기다린 문장이 틀렸다(설정이 없어지면 그 role의 줄도 함께 빠진다). 문장을 고친 둘째 실행은 통과했다(57.66초, 변경 49개). 새 변형 26개를 먼저 돌렸을 때 내 변형 script의 잘못 셋이 나왔다. (1) 출력 directory를 상대 경로로 주어 go가 overlay를 읽지 못했는데 script는 16개 모두를 KILLED로 적었다: test가 하나도 실패하지 않은 실패는 이제 ERROR로 적는다. (2) r3h2c는 변형이 compile되지 않았다. (3) r3m11a-drill은 처음에 SURVIVED였다: 조건의 앞쪽만 `false &&`로 막아 port 비교가 남은 변형이었다. 고친 변형은 한 번 더 compile되지 않았고(쓰이지 않는 변수), 그것을 고친 뒤에 훈련이 `got: <nil>`로 실패했다. 이 출력들은 보관하지 않았다.

**그 앞(8b5fb35).** 같은 넷을 8b5fb35에서 먼저 돌렸다: `make check` 0, `make test-integration` 0(`internal/configrepo` 493.6초, 그때의 load average는 38–61), `make restore-test` 0(70.21초, 변경 43개), 변형 75개 가운데 74개에서 test가 실패했다. **하나가 살아남았다**: i15(membership으로 이어진 role을 세트에 넣는 부분). 이번에 원본 database의 `CONNECT`를 세 login에 직접 주면서 fixture의 모든 login이 자기 몫을 갖게 되어, 그 부분이 없어도 훈련이 통과했다. 또 p01(`--create` 없는 절차)은 훈련이 실패하기는 했지만 변형 자체의 잘못(`pg_restore -l`이 `--create` 없이는 database 항목을 내지 않는다)으로 실패한 것이었다. ca05722가 fixture에 membership뿐인 login과 그 login의 변경을 더하고(변경 셋도 더했다: CHECK 제약, view, extension), p01을 고쳐 다시 돌린 것이 ca05722의 실행이다. 8b5fb35의 출력은 보관하지 않았다.

`make test-integration`은 앞의 두 번 모두 기본 제한(package마다 10분)에 걸리지 않았다: `internal/configrepo`는 283.0초와 493.6초(제한의 82%)였다. 부하가 더 큰 때에는 넘을 수 있으므로 CI와 같이 `GOFLAGS=-timeout=20m`으로 돌린다(ADR-026 한계 11): 624c625에서는 그렇게 돌렸고 278.0초였다. 그 package의 시간 가운데 훈련은 이 기계에서 29–193초였고(아래. 624c625에서는 따로 돌린 것이 55.86초), 나머지는 원래 있던 test다.

commit 전의 작업 tree에서 훈련을 여러 번 돌렸다. 실패한 것: database의 ACL을 `CREATE DATABASE … TEMPLATE`으로 만든 사본이 물려받지 않아 대조가 거부한 것(사본을 만드는 쪽에서 ACL을 다시 주도록 고쳤다), `pg_parameter_acl`에 bootstrap superuser 자신의 항목이 섞여 나온 것(그 항목을 뺐다). 변경을 하나씩 돌린 실행은 153.1초, 넷씩 함께 돌린 뒤는 117.9초·193.0초(단계별 시간을 재는 줄을 overlay로 넣은 실행)·52.2초, ca05722와 같은 test로는 46.0초·28.8초였다(부하가 달랐다). 이 출력들은 보관하지 않았다.

## 훈련이 한 일

[restore_test_local.txt](restore_test_local.txt)의 `=== RUN   TestBackupRestore`부터다. [runbook_cli_transcript.txt](runbook_cli_transcript.txt)는 그 test의 줄만 뽑은 것이다(`$`로 시작하는 줄이 명령, 그 아래가 stdout·stderr와 종료 상태).

1. 원본 cluster와 복원 cluster를 각각 새 container로 띄운다(통합 test의 container와 별개). container는 만들어질 때부터 20분 뒤 스스로 멈추는 명령으로 돈다. 원본에 사용자 둘, tenant 둘, revision 셋을 실제 service로 만든다. 원본 database는 runbook대로 `REVOKE CONNECT … FROM PUBLIC` 뒤 세 login에만 `CONNECT`를 주고, `aeos_app`에 custom 설정(`app.drill_marker`, 임의의 값)을 걸고, `aeos_app`의 member일 뿐 이 database에 다른 몫이 없는 login(`drill_idle`)을 하나 둔다. 셋째 리뷰 뒤에 더한 것: database에 건 custom 설정(`app.drill_sealed`, 임의의 값), 이 database에서의 설정(`statement_timeout`)만 걸린 role(`drill_setting`), server parameter 권한 하나(`GRANT SET ON PARAMETER log_min_duration_statement TO drill_operator`). 훈련은 시작할 때 돌리는 사람의 `PG*` 환경 변수를 모두 지운다.
2. RLS에 걸러지는 session은 inventory를 내지 못한다(표 소유자, application login).
3. **출력에 비밀이 없다(M7)**: 비밀번호를 되풀이하는 가짜 `pg_dump`(환경의 것, password file의 것)에 대해 CLI의 stderr는 `[redacted]`만 낸다. 비밀번호가 든 연결 URI를 `PGDATABASE`에 넣으면 `the database of PGDATABASE does not exist (SQLSTATE 3D000)`, 틀린 비밀번호는 `password authentication failed (SQLSTATE 28P01)`. test는 CLI의 출력을 log에 남기기 전에 비밀번호 여섯과 custom 설정의 값 셋, URI 안의 비밀번호가 있는지 본다. 실패한 이 두 `create`는 directory를 만든 뒤였으므로 마지막 줄이 `an incomplete set without a manifest is left in <경로>: this command made that directory, remove it`이고 그 directory에 manifest가 없는지 본다(M16).
4. **한 snapshot(M1, N1)**: 표를 잠근 쓰기(두 사용자의 이름 변경)가 backup session이 그 lock을 기다리기 시작한 뒤에 commit하고, `pg_dump`를 부르기 직전에 사용자 하나(carol)가 commit된다. 그 세트(`raced`)를 복원하면 사용자는 둘이고 이름은 바뀌기 전이며 복원한 DB의 inventory가 봉인된 것과 같다.
5. dump 도중에 sequence가 움직이면 봉인을 거부한다.
6. runbook 2–3단계: build한 `controlplane` binary(Makefile과 같은 값으로: version `0.0.0-dev`, revision은 `git rev-parse --short HEAD`)로 `backup create`. manifest가 설치가 게시한 commit 셋의 revision을 모두 담고, 도구 셋의 version과 그 revision을 말하고(L10), 비밀번호나 custom 설정의 값을 담지 않는지 본다. 같은 명령을 방금 만든 세트의 경로에 한 번 더 하면 `… exists already`와 `nothing was written: this command made no directory and changed none`으로 거부되고(M16), 그 세트는 아래에서 그대로 검증된다.
7. 봉인 뒤에 쓴 사용자(dave)가 있는 원본에 `backup verify … --role`을 하면 거부되고 달라진 표가 나온다. 다른 세트의 digest로는 거부된다.
8. runbook 4단계: `backup verify`(파일) → `backup roles`(검증한 세트의 role·membership·설정 줄과 `parameter …` 줄: `drill_setting`과 그 설정, database의 설정, parameter 권한이 목록에 있는지 본다. M12·M13). 5단계: 복원 cluster의 superuser가 그 role들을 만들고 parameter 권한을 다시 준다. database에 건 설정은 손으로 만들지 않는다. dump를 `pg_restore --create --file=-`로 풀어, database에 건 설정이 값과 함께 있고 role에 cluster 전체로 건 설정과 parameter 권한은 없는지 본다(M14: 출력은 log에 남기지 않는다). 이어서 `pg_restore --exit-on-error --create -d postgres`(TCP, 그 cluster의 주소). 6단계: 운영자 login으로 `backup verify … --role` → `verified the sealed files and the database "<이름>" at 127.0.0.1 port <복원 cluster의 port>`(문장 전체를 대조한다). 같은 명령을 원본을 가리키는 service(`PGSERVICE`, `PGSERVICEFILE`)를 남긴 채 돌리면 `PGSERVICE is set together with PGHOST …`로(M10), host 둘(`PGHOST=127.0.0.1,127.0.0.1`, `PGPORT=1,<복원 cluster의 port>`)을 주면 `… names more than one server …`로 거부된다(M11).
9. 복원한 DB에서: 사용자 수, application login으로 세 scope의 `config_revisions`(자기 것만 보이고 남의 것은 0), tenant 둘의 감사 checkpoint가 원본과 같음, 복구한 저장소를 실제 `Store`로 열어 head와 삭제가 유지됨.
10. 원본에서 운영자 login을 `NOLOGIN`으로 돌리면 CLI는 `the server does not accept this login … (SQLSTATE 28000)`으로 거부된다(M4의 수명 규칙). 그 전에 열어 둔 운영자 session은 `NOLOGIN` 뒤에도 backup role로 사용자 넷을 읽는다. runbook 3단계의 문장 셋(`endSessions`)을 돌리면 `pg_terminate_backend`가 `t`, 남은 session이 0이고 그 session의 다음 query는 실패한다(M15).
11. **대조의 범위(M2, M4, M5, N2)**: 복원한 DB의 사본 49개에 변경을 하나씩 하고 매번 inventory를 떠서 `backup.Verify`가 그 변경의 이름으로 거부하는지 본다(바꾸지 않은 사본 하나는 통과해야 한다). cluster를 건드리지 않는 변경은 넷씩 함께, role과 server parameter를 건드리는 것은 하나씩 하고 되돌린다. 목록은 아래에 있다.
12. **모든 revision(M9)**: 실제 DB에서 revision 하나의 서명을 한 bit 바꾸면 `backup.Create`가 `the signature is not of key`로, scope를 지우면 inventory가 `has no scope: the database is damaged`로 거부한다.
13. (사본을 만들 때 `CREATE DATABASE … TEMPLATE`이 물려주지 않는 database의 설정도 ACL처럼 다시 건다.) 원본과 복원 server의 log 각각에 운영자 session의 문장(`begin isolation level repeatable read read only`, `SET LOCAL ROLE "drill_backup"`, `pg_export_snapshot()`; 원본에는 `SET TRANSACTION SNAPSHOT`과 `COPY public.users`도)이 있고 비밀번호와 custom 설정의 값은 없다. 예외 하나: 연결 URI를 database 이름으로 받은 원본 server는 그 이름을 자기 log에 남긴다(3의 실수를 일부러 한 것이다. ADR-026 한계 12).

거부를 확인한 49개: `users`의 RLS 끄기 / `config_revisions`의 FORCE 빼기 / 정책 삭제 / 정책의 식을 `true`로 / 새 정책 추가 / `GRANT ALL ON ALL TABLES … TO aeos_app` / column 권한 추가 / 함수 `EXECUTE`를 PUBLIC에 / schema `CREATE`를 PUBLIC에 / **default privileges 추가 / database의 `CREATE`를 `aeos_app`에 / database의 `TEMPORARY`를 `aeos_app`에 / database의 `CONNECT`를 PUBLIC에** / application login에 BYPASSRLS / SUPERUSER / `pg_write_all_data` membership / `aeos_app`의 새 BYPASSRLS member / **membership으로만 세트에 든 login(`drill_idle`)에 BYPASSRLS** / application login의 `search_path` 설정 / database의 `search_path` 설정 / **custom 설정의 값 변경(digest로 안다)** / ***database에 건 custom 설정의 값 변경 / `drill_setting`의 database 설정 지우기*** / `audit_log` 소유자 변경 / database 소유자 변경 / **schema 소유자 변경 / 함수 소유자 변경** / `audit_inserted` trigger 삭제 / 그 trigger 끄기 / `audit_log`에 `DO INSTEAD NOTHING` rule / **event trigger 추가 / `audit_heads`의 `DISABLE TRIGGER ALL`(외래 키 trigger) / `config_revisions`의 `DISABLE TRIGGER ALL` / `session_replication_role`의 `SET` 권한을 `aeos_app`에 / `ALTER SYSTEM SET session_replication_role = 'replica'`** / `app_scope_is_member()`를 `SELECT true`로 / sequence 되감기 / `shadow.users`(읽을 권한 없음: inventory 자체가 실패) / `shadow.users`(권한 있음) / 권한 없는 새 표 / **`idempotency_keys`를 UNLOGGED로 / `users`의 REPLICA IDENTITY FULL** / `NOT NULL` 빼기 / UNIQUE 제약 삭제 / **column의 collation을 "C"로 / CHECK 제약 삭제 / view 추가 / extension(`tcn`) 추가** / 행 하나의 timestamp를 1 microsecond. (굵은 것이 둘째 리뷰 뒤에 더한 19개, 굵고 기운 것이 셋째 리뷰 뒤에 더한 2개다.)

## main 쪽으로 옮기기 (작성자의 기록)

**까닭.** agent/P1-004C-1의 base agent/P1-006-1은 main에 들어가지 못했다(옛 stack agent/P1-004B-1 ← agent/P1-006-1 ← agent/P1-004C-1. context/audits/2026-12-21_RECOVERY.md). 같은 변경을 main 쪽의 새 branch에 옮긴다: agent/P1-004B-2(PR #30) ← agent/P1-006-2(2f7f1b2, 옮긴 diff는 리뷰 중) ← **agent/P1-004C-2**. 옛 branch와 worktree는 그대로 둔다.

**범위.** 이 task의 변경은 `4791f49..a31c3e6`(commit 19개, 파일 58개)이다. 지난 리뷰 지시문에 적힌 `3005980..`은 그 일부(넷째 리뷰 뒤)였다.

**방법.** `git worktree add -b agent/P1-004C-2 … agent/P1-006-2` 뒤, `git commit-tree 'a31c3e6^{tree}' -p 4791f49`로 만든 commit(5b332fd)을 `git cherry-pick -n`으로 적용했다: 3-way 한 번(base 4791f49). commit f0d5dc7.

**충돌 다섯과 해소** (hunk마다 양쪽을 읽었다):

| 파일 | 양쪽 | 해소 |
|---|---|---|
| `docs/runbooks/RECOVERY.md` | main 쪽이 "log의 오류 분류 (ADR-024)"·"감사 기록의 검증 (ADR-024)" 절을, 이 task가 "P1-004C · 전체 설치 복구 세트" 절을 같은 자리(끝)에 더했다 | 둘 다 남겼다: main 쪽 절 다음에 이 task의 절. 훈련이 읽는 "P1-004C" 절은 글자가 그대로다(아래 대조) |
| `docs/security/THREAT_MODEL.md` | 두 쪽이 모두 T-45를 더했다: main 쪽은 P1-004E(게시된 revision의 파일 목록 읽기, 열린 위험 58이 그것을 가리킨다), 이 task는 backup | 둘 다 남기고 이 task의 것을 **T-46**으로 바꿨다. ADR-026의 결정 5와 한계 13, 이 README의 머리 줄도 T-46으로. 옛 round의 기록과 출력 파일(`review5_reproduction.txt` 등)은 그때의 번호 T-45를 그대로 둔다 |
| `context/ACTIVE_TASKS.yaml` | main 쪽은 P1-004C를 `IN_PROGRESS`로, 이 task는 `IN_REVIEW`와 그때의 기록으로 | agent/P1-006-2 쪽을 남기고, 이 task의 항목을 지금의 사실로 따로 썼다(증거 commit: `delivery` 여덟 항목, 제안 task P1-004I·P1-004J) |
| `context/HANDOFF.md` | main 쪽은 머리와 P1-004B·P1-006 인계, 이 task는 그때의 P1-004C 인계 | agent/P1-006-2 쪽을 남기고 "P1-004C 인계"를 새로 썼다 |
| `context/PROJECT_STATUS.md` | 양쪽이 같은 자리에 날짜 줄을 더했다 | agent/P1-006-2 쪽을 남기고 이 task의 줄 하나를 끝에 더했다. 옛 round의 줄들은 리뷰받은 branch에 남는다 |

자동으로 합쳐진 `Makefile`(`restore-test` target), `cmd/controlplane/main.go`(`newBackupCmd`), `evals/CASES.json`, `docs/TRACEABILITY.csv`의 결과는 대조로 확인했다.

**원래 변경과의 대조** ([move_compare.txt](move_compare.txt)). `git diff 4791f49 a31c3e6`과 `git diff 2f7f1b2 f0d5dc7`을 파일마다 바뀐 줄로 견줬다: 58개 가운데 **53개는 바뀐 줄이 같다.** 바뀐 줄이 다른 다섯: context 문서 셋(옮기는 commit에서는 바뀐 줄이 없다)과 THREAT_MODEL(T-46)은 충돌 파일이고, ADR-026(T-46 두 곳)은 충돌이 없었지만 T-46으로 맞추느라 손으로 고친 파일이다. 충돌한 RECOVERY.md는 바뀐 줄이 원래와 같아 53개 쪽에 든다(옮긴 diff 1차 리뷰 A13·L2: 앞의 글은 다섯을 모두 충돌 파일이라 했다). 옮긴 쪽에만 있는 파일은 없다.

**P1-004B-2의 log 규칙.** `TestNoLogCallCarriesAnError`(internal/telemetry: cmd와 internal의 log 호출에 오류 값을 싣지 않는다)는 이 branch에서 통과했다. 이 task의 code(`internal/backup`, `cmd/controlplane/backup.go`)에는 log 호출이 없고, `cmd/controlplane/main.go`의 변경은 명령 하나를 더한 것뿐이다: 맞출 줄이 없어 별도 commit과 ADR-026의 기록은 만들지 않았다.

**리뷰(a31c3e6)가 낸 것의 조치** (commit a54a2cc):

- **고침**: 진단 명령을 `git config --file config --no-includes --list`로(거부 문장, runbook 3단계, ADR-026 8행): 검사가 읽은 것과 같이 include를 따르지 않고 그 파일만 읽는다. 출력에 값도 나오므로(비밀번호가 든 URL) 화면에서만 보고 기록하거나 나누지 말라고 적었다(새 문맥 reviewer 9차 권고 (2), Codex 8차 B-L16). 임시 bare 저장소에 include와 비밀번호가 든 url을 넣고 그 directory에서 돌려 exit 0과 목록을 확인했다(출력은 보관하지 않았다). B-L16의 "이름만 보는 것"(`--name-only`)은 쓰지 않았다: subsection 자체에 비밀이 있을 수 있어 줄이는 것이 크지 않다. 닫혔는지는 reviewer가 정한다.
- **고침(문장)**: r8l12c가 형식 검사와 겹치는 것은 잘린 JSON뿐이라고 좁혔다(9차 권고 (1)). 타입이 틀린 JSON의 test는 없다: 열린 low B-L12.
- **제안 task로**: B-L18(허용된 key의 이상한 값이 뒤의 git 명령의 오류 문장에 되풀이된다) → 제안 후속 B(P1-004J).

**열린 low와 그 밖의 처분** (판정과 심각도는 reviewer가 적은 그대로. 닫는 것은 reviewer다. 지난 round의 low 열둘(A6–A11, B-L12·B-L14–B-L18)을 모두 적는다: 옮긴 diff 1차 리뷰 A15):

| reviewer | 번호 | 내용 | 처분 |
|---|---|---|---|
| Codex CLI 8차 Part A | A6 | 증거가 이미 끝난 재리뷰를 남은 것으로 적었다 | 기록을 고쳤다(위 리뷰 줄). 닫는 것은 reviewer |
| Codex CLI 8차 Part A | A7 | 한계 26이 fixture의 비밀번호를 틀리게 적는다 | 열림 |
| Codex CLI 8차 Part A | A8 | 5단계의 실행 대응에 단서 둘이 필요하다 | 열림 |
| Codex CLI 8차 Part A | A9 | 6단계 표시 파일의 경로에 `'`가 없다고 가정한다 | 열림 |
| Codex CLI 8차 Part A | A10 | ADR 한계 10이 실패의 결과가 둘이라고 한다 | 열림 |
| Codex CLI 8차 Part A | A11 | 6단계가 `PGSERVICE` 거부를 실제보다 크게 적는다 | 열림 |
| Codex CLI 8차 Part B | B-L12 | 형식이 틀린 manifest의 test가 decode 오류를 따로 지키지 않는다(r8l12c 생존) | 열림(옮긴 diff 1차 Part B가 이월했다) |
| Codex CLI 8차 Part B | B-L14 | 고정 문장의 계약을 일부만 확인한다 | 열림(이월) |
| Codex CLI 8차 Part B | B-L15 | 저장소 경로가 진단에 줄을 더 넣을 수 있다 | 열림(이월) |
| Codex CLI 8차 Part B | B-L16 | 안내하는 명령이 설정의 값도 출력한다 | 완화: 화면에서만 보고 기록·공유하지 말라는 경고(a54a2cc). 값은 여전히 나온다. 닫는 것은 reviewer |
| Codex CLI 8차 Part B | B-L17 | 6단계 표시 파일의 경로가 escape 없이 shell source에 들어간다(A9와 같은 자리) | 열림(이월) |
| Codex CLI 8차 Part B | B-L18 | 허용된 key의 이상한 값을 뒤의 git 명령이 오류 문장에 되풀이한다 | 제안 task P1-004J로 옮겼다. 동작은 그대로이고 옮긴 것은 닫은 것이 아니다(옮긴 diff 1차 Part B가 이월했다) |
| 새 문맥 reviewer 9차 | 관찰 (3) | 거부 문장의 `rel`이 세트의 directory 이름을 그대로 싣는다(이 범위 전부터의 것) | 결함으로 세지 않은 관찰. 그대로 |

**검증** (a54a2cc의 깨끗한 tree, `git status --short` 0줄, 출력 파일마다 첫 줄에 commit. macOS arm64, 1분 load average 60.6–75.1. 출력 파일은 줄 끝의 공백만 지웠다):

| 명령 | 종료 상태 | 결과 | 출력 |
|---|---|---|---|
| `git fetch origin` | 0 | origin/main 7f1d88d, HEAD의 조상이다(그때의 사실. 그 뒤 main은 d4c4699로 나아갔고, agent/P1-006-2 936276a를 합친 e972950부터 다시 조상이다) | (출력 없음) |
| `mise exec -- make check` | 0 | web test 77, Go `ok` 줄 22개, docs-check PASS | [move_make_check.txt](move_make_check.txt) |
| `mise exec -- make docs-check` | 0 | `PASS: 30 policies / 30 trace rows / 30 acceptance cases …` | [move_docs_check.txt](move_docs_check.txt) |
| `mise exec -- make contract-breaking` | 0 | buf breaking(origin/main 대비)와 REST: `No changes detected` | [move_contract_breaking.txt](move_contract_breaking.txt) |
| `GOFLAGS='-count=1 -timeout=20m' AEOS_TEST_OWNER=p1-004c-rec mise exec -- make test-integration` | 0 | `ok` 줄 22개, 실패 없음. `internal/configrepo` 598.8초(훈련 포함, 20분 한도의 50%), `internal/worker/configsync` 273.7초, `internal/backup` 51.5초. 시작부터 끝까지 1250초 | [move_test_integration.txt](move_test_integration.txt) |
| `AEOS_TEST_OWNER=p1-004c-rec mise exec -- make restore-test` | 0 | `TestBackupRestore` PASS(107.34초). `restore drill: 3 tenants, 3 revisions and 3 users sealed (manifest 144291 bytes, dump 141756 bytes), 1 later user excluded, 50 changes of the restored database refused, RPO upper bound 4.131273s, RTO 22.238595541s` | [move_restore_test.txt](move_restore_test.txt) |
| `make test-compose` | 돌리지 않음 | 이 task는 Compose(deploy/, compose script)에 닿지 않는다: 2f7f1b2 대비 Makefile은 `restore-test` target 네 줄, scripts는 `test-integration.sh` 세 줄이다 | — |
| 변형 9개(mutate9.py, 단위 6, 훈련 3) | 0(script) | 8개 실패(r8a, r8b, r8c, r8l12a, r8l12b, r8l11a, r8l11b, r8a5: 진단이 `(reading it: grep failed …)`를 낸다), 대조 r8l12c 생존 | [move_mutation_check.txt](move_mutation_check.txt) |
| `git diff --check agent/P1-006-2...HEAD` (증거 commit 직전의 tree) | 0 | 출력 없음 | (출력이 없다) |

`p1-004c-rec` label의 container와 volume은 끝난 뒤 0개였다.

### 옮긴 diff의 리뷰와 조치 (2f7f1b2..0c15eaa)

Codex CLI 0.179.0이 두 부분으로 보고 PASS(Part A: low 4, A12–A15. Part B: low 6, 새 B-L19와 이월 B-L12·B-L14·B-L15·B-L17·B-L18), 새 문맥 Claude reviewer(claude-opus-5-5)가 보고 PASS(low 2, L1·L2)를 냈다. 보고서: `P1-004C_rec_codex_1a.md`, `P1-004C_rec_codex_1b.md`, `P1-004C_rec_claude_1.md`. 그 뒤 agent/P1-006-2(936276a: agent/P1-004B-2 a50a524와 main d4c4699를 합친 것, PR #34)를 합쳤다(merge commit e972950, 충돌은 `context/PROJECT_STATUS.md` 하나: base 쪽 줄을 두고 이 task의 줄 하나를 뒤에). 이 merge와 아래 문서 commit은 리뷰 전이다: 확인은 PR에 적는다.

| 결함 | 조치 |
|---|---|
| A12 = L1 (low): 리뷰 범위가 틀렸다 | **고침(기록).** Codex 8차와 새 문맥 9차의 범위는 `05e7ff8..a31c3e6`이다(위 리뷰 줄, ACTIVE_TASKS의 `cross_provider_review`). 새 문맥 8차(`d378fbb..05e7ff8`, low 1 R5)를 따로 적었다 |
| A13 = L2 (low): 대조 문장이 충돌 파일과 바뀐 줄이 다른 파일을 섞었다 | **고침(문장).** 위 "원래 변경과의 대조" |
| A14 (low): r8l12c의 반례가 틀렸다 | **고침(문장).** `Files` 배열은 빈 map이 되어 거부된다. 반례는 `Restore`가 `true`인 것이다(Go로 두 입력을 decode해 확인) |
| A15 (low): 열린 low 목록이 지난 low 열둘을 다 맞추지 않는다 | **고침(표).** 위 표에 열둘과 처분, 관찰 (3)은 세지 않은 관찰이라고 |
| B-L19 (low): 안내하는 명령도 git이 시작할 때 include를 처리할 수 있다 | **고침(문서).** 재현했다(git 2.56.1, 임시 bare 저장소, 아래). runbook 3단계는 저장소 밖에서 절대 경로로, `GIT_CONFIG_*`를 비우고 system·global 설정 없이 보라고 하고, ADR-026 8행은 약속을 목록의 내용으로 좁혔다. code의 고정 문장("see it with git config --file config --no-includes --list in that repository")은 바꾸지 않았다: 목록에 대해 틀린 말은 아니고, runbook이 "in that repository"를 그 저장소의 config 파일로 풀어 적는다. 다만 그 문장대로 저장소 안에서 돌리면 시작할 때 include를 처리하므로, 문장에서 "in that repository"를 빼거나 절대 경로를 쓰라고 바꾸는 것은 code 변경이라 이 round에서 하지 않고 보고한다 |
| 새 문맥 9차 권고 (2)의 정정(그 reviewer가 스스로 틀렸다고 함) | **확인하고 기록을 고쳤다.** `git config --list --local`도 include한 파일의 것을 목록에 싣지 않는다(재현: include한 파일의 key가 `--list --local`과 `--file config --no-includes --list`에는 0번, `--file config --includes --list`에는 1번 나왔다). 두 명령의 차이는 목록의 대상(그 파일을 직접 이름하는가)뿐이다. ADR-026 8행과 위 a54a2cc 조치의 "include를 따르지 않고 그 파일만 읽는다"는 저장소 밖에서 절대 경로로 돌릴 때만 맞다 |
| 세지 않은 관찰(새 문맥 1차): runbook이 거부된 저장소를 CONFIG_DIR 아래에서 보라고 한다 | **고침(한 줄).** 4단계의 `backup verify`가 거부했으면 `NEW_DIR/repos/<tenant>/<scope>.git`이라고 더했다 |

**B-L19의 재현** (git 2.56.1, scratchpad의 임시 bare 저장소 `r.git`, 출력은 종료 상태만 보관하지 않고 여기 적는다):

| 시험 | 종료 상태 |
|---|---|
| 저장소 config에 `include.path`가 깨진 파일을 가리킴. 저장소 안에서 `git config --file config --no-includes --list` | 128 (`fatal: bad config line 1 in file …/bad.cfg`) |
| 같은 config, 저장소 밖에서 `git config --file <절대 경로>/config --no-includes --list` | 0 |
| 같은 config, 저장소 안에서 옛 `git config --list --local` | 128 |
| 환경 `GIT_CONFIG_COUNT=1`, `includeIf.gitdir:**/r.git.path` = 깨진 파일. 저장소 안에서 안내 명령 | 128 |
| 같은 환경, 저장소 밖에서 절대 경로 | 0 |
| `cd / && GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null git config --file <절대 경로>/config --no-includes --list` | 0 (git init이 쓴 다섯 줄) |
| include가 맞는 파일을 가리킴. 저장소 안에서 `git config demo.included`(include한 key) | 0, 값 `yes`: 시작할 때 include를 읽었다 |

**647a162에서 다시 돌린 것** (깨끗한 tree. code는 0c15eaa 뒤로 바뀌지 않았다: merge가 가져온 base의 변경과 문서뿐이라 test-integration, restore-test, 변형은 다시 돌리지 않았다):

| 명령 | 종료 상태 | 결과 |
|---|---|---|
| `python3 scripts/validate_bundle.py` | 0 | `PASS: 30 policies / 30 trace rows / 30 acceptance cases …` |
| `git fetch origin` 뒤 `mise exec -- make docs-check` | 0 | PASS. origin/main d4c4699는 HEAD의 조상이다 |
| `mise exec -- make check` | 0 | web test 77, Go `ok` 줄 22개, docs-check PASS |
| `git diff --check agent/P1-006-2...HEAD` | 0 | 출력 없음 |
| `git diff --stat agent/P1-006-2 HEAD`와 `git diff --stat 2f7f1b2 0c15eaa`의 파일 목록 | — | 같다(65개). 바뀐 줄 수의 차이(8585와 8555 더함)는 이 문서 commit의 문서 변경이다 |

**열린 low (옮긴 diff 1차)**: 새 low 가운데 고치지 않은 것은 없다. 이월된 다섯(B-L12, B-L14, B-L15, B-L17, B-L18)은 위 표 그대로다.

## 여덟째 리뷰의 결함과 조치 (작성자의 기록)

`d378fbb..05e7ff8`(구현 a219ca7)을 Codex가 두 부분으로 보고 FAIL(Part A: medium A1, low A2–A5. Part B: medium B-M2, low B-L10–B-L13), 새 문맥 reviewer가 보고 PASS(low R5)를 냈다. A1, B-M2, R5는 같은 결함이다: git 2.56.1에서 quoted subsection 안의 NUL이 key를 `url.DemoSecret-123`이나 `url.https://user:prefix.DemoSecret-123`으로 자르고, 7차의 규칙은 그것을 `url.DemoSecret-123`, `url.<…>.DemoSecret-123`으로 실었다. 판정과 심각도는 각 reviewer가 적은 그대로이고, 닫혔는지는 reviewer가 다시 보고 정한다. 고친 commit은 971fb32, 재현은 [review8_reproduction.txt](review8_reproduction.txt), 변형은 [mutation_check_r8.txt](mutation_check_r8.txt)에 있다. **7차 규칙이 모자랐던 까닭**: key의 꼴로는 git이 돌려준 것이 key인지 잘린 subsection인지 가릴 수 없다. 그래서 꼴을 더 맞추지 않고 싣는 길을 없앴다: 거부 문장은 저장소의 경로와 고정 문장(`has a git setting that no repository of a set may have (only what git init writes): see it with git config --list --local in that repository`)만 낸다.

| 결함 | 재현 | 조치 | test와 변형 |
|---|---|---|---|
| A1 = B-M2 = R5 (medium, medium, low): NUL에서 잘린 key의 비밀번호 조각이 거부 문장에 실린다 | 재현됨(05e7ff8의 `backup.go`에 새 test): 봉인과 검증 모두에서 문장에 `url.DemoSecret-123`, `url.<…>.DemoSecret-123`이 나왔다(합성 값) | **고침.** `settingName`, `settingToken`, `unshownKey`와 subsection을 가리는 code를 지웠다. 거부 문장은 고정이다. ADR-026 8행, `ownConfig`의 주석, runbook 3단계를 맞추고, runbook에 그 저장소에서 `git config --list --local`로 보라는 줄을 더했다 | `TestGitSettingNotRepeated`: `[url "DemoSecret-123\0"]`, `[url "https://user:prefix.DemoSecret-123\0@localhost/"]`, `[url "https://user:DEMO@host.example"]`, `core.hooksPath`를 봉인과 검증 양쪽에서 거부하고, 문장에 key의 조각(section 이름 `url`·`core` 포함)이 없는지 대소문자를 접어 본다. 줄바꿈 경우는 그대로. `outside`의 기대도 고정 문장으로. 변형 r8a(7차의 `settingName`을 다시 실음), r8b(key 그대로), r8c(section만) 모두 실패 |
| B-L13 (low): `strings.Split`이 subsection마다 문자열을 만든다 | — | **없어짐.** 그 code를 지웠다 | — |
| A2 (low): ADR-026 18행의 순서 목록에 `''` 규칙이 없다, 한계 22·27이 맞지 않는다 | 재현됨(문서와 `runbookGives`를 견줌) | **고침(문서).** 목록에 `NOLOGIN` 규칙 다음으로 `''` 규칙을 넣고, 한계 22에 글자로 보는 것으로 더하고, 한계 27에 그 목록이 `runbookGives`와 같은 순서라고 적었다 | — |
| A3 (low): 7차 README가 변형 9개를 모두 "수정을 뺀 변형"이라 했다 | 재현됨(문서) | **고침(문서).** 7차 표의 그 줄을 종류별로: 구현 되돌림 6(r7bm2a–d, r7l8a·b), 장애 주입 3(r7l4b, r7l9, r7q) | — |
| A4 (low): RECOVERY.md 1단계가 database 설정이 모두 SHA-256으로만 나온다고 했다 | 재현됨(7차 `restore_test_r7.txt`의 `statement_timeout=30s` 줄) | **고침(문서).** 이름에 점이 있는 설정만 SHA-256이고 내장 설정은 값이 그대로 나온다(`statement_timeout=30s`) | — |
| A5 (low): 다시 만든 `roles.sql`이 실패할 때 보고를 읽는 오류를 버린다 | 확인됨(code 읽기) | **고침.** 그 오류도 실패 문장에 낸다(`(reading it: …)`. step의 오류는 명령 이름과 바이트 수만 담는다) | r8a5(장애 주입: 둘째 `roles.sql`도 틀리게, 보고 읽기도 실패하게): 훈련이 `roles.sql: psql failed …`와 `(reading it: grep failed: exit status 2 (stderr bytes 47))`로 실패 |
| B-L10 (low): 진단의 오류 처리에 회귀 test가 없다 | — | **한계로 옮김.** ADR-026 한계 28: 진단 경로는 변형으로 한 번 확인했고(r8a5, 7차 r7l4b) 회귀 test는 없다. 장애 주입 장치를 더하는 것은 이 round의 범위 밖이다 | — |
| B-L11 (low): 6단계의 확인이 shell 변수만 보고, `if shell != ""`를 통째로 빼도 통과한다 | 돌려서 재현하지는 않았다(code 읽기: 고치기 전 code에는 shell이 돌았는지 보는 것이 없다) | **고침.** 확인을 자식 process(`sh -c '[ "$PGOPTIONS" = … ]'`)로 하고(export되었는지), shell이 돌았다는 파일을 남겨 test가 본다 | r8l11a(export 없이 shell 변수만), r8l11b(cliIn이 shell을 돌리지 않음) 모두 실패 |
| B-L12 (low): 형식이 없는 것, 0, JSON이 아닌 것, 파일이 없는 manifest를 test하지 않는다 | 확인됨(code 읽기: 네 경우의 test가 없었다) | **고침(test).** 맞는 digest로 넷 모두 `backup roles`와 `verify`가 "the manifest is of another format"으로 거부하는지 본다 | r8l12a(파일 없음을 받음), r8l12b(형식 없음·0을 받음) 실패. r8l12c(`json.Unmarshal`의 오류를 보지 않음)는 **통과**: test의 JSON 아닌 경우는 잘린 JSON 하나이고, 잘린 JSON은 m을 비운 채 두어 형식 검사가 거부한다. 겹치는 것은 이 경우뿐이다: 타입이 틀린 JSON 가운데 `Format`과 `Files`를 맞게 둔 것(예: `Restore`가 `true`)은 그 두 field를 채운 채 오류를 내므로 형식 검사가 대신하지 못하고, 그런 경우의 test는 없다. (`Files`가 배열인 것은 map이 비어 `len(m.Files) == 0`이 거부한다: 옮긴 diff 1차 리뷰 A14. 앞의 글은 그것을 예로 들었다. Go 1.27.5로 두 입력을 decode해 확인했다)(새 문맥 reviewer 9차의 권고, Codex 8차 B-L12: 열린 low) |

ADR-026의 "승인받는 것"은 열 가지 그대로이고 모두 사용자 승인을 기다린다: 이 round는 7번(명령이 거부하는 것)의 문장과, 10번이 따르는 runbook 3·1단계의 글에 닿는다. 새 의존성, migration, `.github/workflows`, `Makefile`, `scripts/` 변경은 없다.

### 971fb32에서 실행한 명령

깨끗한 tree(`git status --short` 0줄, 출력 파일마다 첫 줄에 commit), macOS arm64. 기계의 부하가 컸다(네 명령의 출력에서 1분 load average 57.1–108.1). 출력 파일은 줄 끝의 공백만 지웠다.

| 명령 | 종료 상태 | 결과 | 출력 |
|---|---|---|---|
| `mise exec -- make check` | 0 | web test 74, Go `ok` 줄 21개(cache 없이 돈 것은 `cmd/controlplane` 2.7초·`internal/backup` 21.3초·`internal/webui`), docs-check PASS | [make_check_r8.txt](make_check_r8.txt) |
| `mise exec -- make docs-check` | 0 | `PASS: 30 policies / 30 trace rows / 30 acceptance cases …` | [docs_check_r8.txt](docs_check_r8.txt) |
| `GOFLAGS='-count=1 -timeout=20m' AEOS_TEST_OWNER=p1-004c-fix mise exec -- make test-integration` | 0 | `ok` 줄 21개, 실패 없음. `internal/configrepo` 832.1초(훈련 포함, 20분 한도의 69%), `internal/worker/configsync` 223.6초, `internal/backup` 21.6초. 시작부터 끝까지 1238초 | [test_integration_r8.txt](test_integration_r8.txt) |
| `AEOS_TEST_OWNER=p1-004c-fix mise exec -- make restore-test` | 0 | `TestBackupRestore` PASS(105.40초). `restore drill: 3 tenants, 3 revisions and 3 users sealed (manifest 144290 bytes, dump 141751 bytes), 1 later user excluded, 50 changes of the restored database refused, RPO upper bound 3.796911791s, RTO 20.988205042s` | [restore_test_r8.txt](restore_test_r8.txt) |
| 변형 9개(`GOFLAGS=-overlay=…`, 셋씩. 단위 6, 훈련 3) | 0(script) | 8개가 실패: 구현 되돌림 5(r8a, r8b, r8c, r8l12a, r8l12b), 훈련의 shell 되돌림 2(r8l11a, r8l11b), 장애 주입 1(r8a5). 대조 r8l12c는 통과(위) | [mutation_check_r8.txt](mutation_check_r8.txt) |
| `git diff --check 4791f49` (이 증거 commit의 내용을 둔 tree에서, commit 직전) | 0 | 출력 없음 | (출력이 없다) |

`p1-004c-fix` label의 container와 volume은 끝난 뒤 0개였다.

## 일곱째 리뷰의 결함과 조치 (작성자의 기록)

`ee36c3e..d378fbb`을 Codex가 두 부분으로 보고(Part A: PASS, low F1–F5. Part B: FAIL, medium B-M2, low B-L4·B-L8·B-L9), 새 문맥 reviewer가 보고 PASS(열린 결함 0, 권고: `''` 규칙을 runbook에도)를 냈다. F1과 B-L4는 같은 결함이다. 이 round는 medium 하나를 종류로 닫았다고 적었으나 닫히지 않았다(8차 리뷰 A1·B-M2·R5): key의 꼴을 보는 규칙은 NUL에서 잘린 subsection의 앞부분이 그 꼴이면(`url.DemoSecret-123`) 그대로 실었다. 지금은 거부 문장이 key의 글자를 하나도 싣지 않는다(아래 "여덟째 리뷰"). low는 code를 크게 더하지 않고 닫았다. 새 강화는 없다. 고친 commit은 a219ca7, 재현은 [review7_reproduction.txt](review7_reproduction.txt), 변형은 [mutation_check_r7.txt](mutation_check_r7.txt)와 [mutation_check_r7_rerun.txt](mutation_check_r7_rerun.txt)에 있다.

| 결함 | 재현 | 조치 | test와 변형 |
|---|---|---|---|
| B-M2 (Part B, medium): NUL에서 잘린 url key(점 하나)가 거부 문장에 그대로 실린다 | 재현됨(d378fbb의 `backup.go`에 이번 test): NUL이 든 subsection의 config로 봉인하면 문장에 `url.https://user:<합성 값>@localhost/`가 나왔다. `settingName`은 꼴이 아닌 key 아홉을 그대로 냈다 | **고침(종류).** 글자를 싣는 조건을 뒤집었다: section과 이름이 각각 `[A-Za-z][A-Za-z0-9-]*`인 `section.name`은 그대로, subsection이 있으면 양 끝이 그 꼴일 때 `section.<…>.name`, 그 밖의 key는 글자 없이 `(a key not shown: …)`. 줄바꿈이 든 subsection은 git이 config를 읽지 못하고 그 문장은 줄 번호와 경로만 말한다(test로 본다). ADR-026의 그 문장을 code대로 고쳤다. (8차 리뷰: 닫히지 않았다. 위 "여덟째 리뷰") | `TestGitSettingNotRepeated`(NUL, 줄바꿈), `TestSettingName`(맞는 꼴 둘, subsection 셋, NUL, 줄바꿈 둘, 점 없음, 빈 것, 끝이 빈 것 둘, 숫자로 시작). 변형 r7bm2a(점 하나면 그대로: 6차의 규칙), r7bm2b(꼴을 보지 않음), r7bm2c(이름 쪽을 보지 않음), r7bm2d(점 말고 무엇이든) 모두 실패 |
| B-L4 = F1 (low): 실패한 `grep`·`cat`이 낸 출력을 훈련이 증거로 쓴다 | 재현됨(reviewer의 것과 같은 꼴을 변형으로: `grep`이 없는 파일도 읽게 해 출력은 내고 2로 끝나게 했다) | **고침.** `provisionSaid`, `restoreSaid`, `cat restore-errors.txt`의 오류를 확인하고, 실패하면 그 출력을 쓰지 않고 멈춘다. 6차 증거의 "버린 값이 비면 뒤의 비교가 실패한다"는 틀린 말이었다(F1) | r7l4b(그 장애 + 이 수정): 실패. r7l4a(그 장애 + 오류 확인을 뺌): 통과 — 수정이 없으면 장애를 놓친다는 것을 보인다 |
| B-L8 (low): 형식 3을 test가 따로 세우지 않는다 | 재현됨(reviewer의 변형 둘이 그대로 통과할 꼴이었다) | **고침(test).** 봉인한 manifest의 형식 숫자가 3인지, 그 밖은 그대로인 형식 1·4와 옛 줄의 형식 2를 `backup roles`가 거부하는지 본다 | r7l8a(3을 4로), r7l8b(2만 거부) 모두 실패 |
| B-L9 (low): 6단계 test가 5단계의 환경 없이도 통과한다 | 재현됨: r7l9b(5단계 줄을 빼고, 새 확인도 뺌)가 통과 | **고침.** 6단계의 shell이 `unset PGOPTIONS` 전에 5단계의 `PGOPTIONS`를 가졌는지 shell 안에서 확인한다 | r7l9(5단계 줄을 뺌): 실패. r7l9b는 이 확인이 없을 때의 통과를 보인다(처음 실행은 변수를 쓰지 않아 build되지 않았다: script를 고쳐 다시 돌렸다) |
| F2 (Part A, low): 한계 24가 권한이 넓어지는 쪽을 적지 않았다 | 재현됨(문서) | **고침(문서).** 한계 24: 대조는 양쪽으로 같다, 항목이 없으면 기본 권한(새 함수의 `PUBLIC EXECUTE`)이 되살아난다, 미치는 곳은 앞으로 만들 객체, 훈련은 빈 항목을 시험하지 않는다 | — |
| F3 (Part A, low): 한계 26이 commit되는 번역 실수에도 되돌림을 약속했다 | 재현됨(문서) | **고침(문서).** 한계 26을 셋으로 나눴다: 문법 오류는 되돌림, 문법이 맞는 다른 값의 설정은 6단계 대조가 거부, 다른 비밀번호는 대조가 보지 않고 6단계의 접속에서만 드러남 | — |
| F4 (Part A, low): 한계 25가 backup role에만 건 설정도 해당한다고 했다 | 재현됨(문서) | **고침(문서).** session에 적용되는 곳(server, 운영자 login, database)만 적고, `SET ROLE`은 backup role의 설정을 적용하지 않는다고 적었다 | — |
| F5 (Part A, low): 훈련의 주석 둘(창은 대조 하나만, 빈 chain도 비교)이 실제보다 크다 | 재현됨(code 읽기) | **고침(주석).** 창 안에서 하는 일과, 세 tenant 모두 사건이 있어 빈 chain은 비교하지 않는다는 것 | — |
| 권고(새 문맥 reviewer): `''` 규칙이 runbook에 없다 | — | **고침.** runbook 5단계에 "**값과 비밀번호 안의 `'`는 `''`로 적는다**". 훈련이 이 규칙을 글자로 읽고(`doubledQuote`), 훈련의 `roles.sql`은 설정 값의 `'`를 두 번 적는다(비밀번호에는 `'`가 없다) | r7q(runbook에서 그 문장을 바꿈): 실패 |

한계나 제안으로 옮긴 것은 이 round에 없다. ADR-026의 "승인받는 것"은 열 가지 그대로이고 모두 사용자 승인을 기다린다: 이 round는 7번(명령이 거부하는 것)의 문장(무엇을 거부 문장에 싣는가)과 10번이 따르는 runbook 5단계(`''` 규칙)에 닿는다.

### a219ca7에서 실행한 명령

깨끗한 tree(`git status --short` 0줄, 출력 파일마다 첫 줄에 commit), macOS arm64. 이 round에는 기계의 부하가 컸다(네 명령의 출력에서 1분 load average 32.9–189.4). 출력 파일은 줄 끝의 공백만 지웠다.

| 명령 | 종료 상태 | 결과 | 출력 |
|---|---|---|---|
| `mise exec -- make check` | 0 | web test 74, Go `ok` 줄 21개(package 20개, cache에서 나온 것은 package로 17개, cache 없이 돈 것은 `cmd/controlplane` 5.4초·`internal/backup` 34.6초·`internal/webui`), docs-check PASS, 74초 | [make_check_r7.txt](make_check_r7.txt) |
| `mise exec -- make docs-check` | 0 | `PASS: 30 policies / 30 trace rows / 30 acceptance cases …` | [docs_check_r7.txt](docs_check_r7.txt) |
| `GOFLAGS='-count=1 -timeout=20m' AEOS_TEST_OWNER=p1-004c-fix mise exec -- make test-integration` | 0 | `ok` 줄 21개, 실패 없음. `internal/configrepo` 610.4초(훈련 포함, 20분 한도의 51%), `internal/worker/configsync` 151.8초, `internal/backup` 31.4초. 전체 937초 | [test_integration_r7.txt](test_integration_r7.txt) |
| `AEOS_TEST_OWNER=p1-004c-fix mise exec -- make restore-test` | 0 | `TestBackupRestore` PASS(53.70초). `restore drill: 3 tenants, 3 revisions and 3 users sealed (manifest 144291 bytes, dump 141724 bytes), 1 later user excluded, 50 changes of the restored database refused, RPO upper bound 2.009503333s, RTO 9.319516875s` | [restore_test_r7.txt](restore_test_r7.txt) |
| 변형 11개(`GOFLAGS=-overlay=…`, 둘씩. 단위 6, 훈련 5) | 0(script) | 변형 9개가 모두 실패. 종류가 둘이다(8차 리뷰 A3: 앞의 글은 모두 "수정을 뺀 변형"이라 했다): 6개(r7bm2a–d, r7l8a·b)는 formatter와 manifest 형식의 구현을 되돌린 것, 3개(r7l4b, r7l9, r7q)는 진단·shell·runbook에 장애를 넣은 것이다. 대조용 r7l4a는 뜻대로 통과. r7l9b는 처음에 build되지 않았고 다시 돌려 뜻대로 통과 | [mutation_check_r7.txt](mutation_check_r7.txt), [mutation_check_r7_rerun.txt](mutation_check_r7_rerun.txt) |
| `git diff --check 4791f49` (이 증거 commit의 내용을 둔 tree에서, commit 직전) | 0 | 출력 없음 | (출력이 없다) |

a219ca7을 commit하기 전 작업 tree에서 훈련을 한 번 돌렸다(종료 상태 0, 179.13초). 출력은 보관하지 않았다. `p1-004c-fix` label의 container와 volume은 끝난 뒤 0개였다.

## 여섯째 리뷰의 결함 분류와 조치 (작성자의 기록)

`51c6716..ee36c3e`을 Codex가 두 부분으로 보고(Part A: FAIL, medium M22·M23·M24, low B-L1·L12·L23·L24. Part B: FAIL, medium B-M1–B-M6, low B-L1–B-L7), 새 문맥 reviewer가 보고 FAIL(medium R1, low R2–R4)을 냈다. 판정과 심각도는 reviewer가 적은 그대로이고, 같은 자리를 여럿이 본 것은 묶어 높은 쪽으로 다뤘다: R1 = M22 = Part B의 B-M3, M23 = Part B의 B-M1, M24 = Part A가 B-M6이라고 부른 것, R2 = Part B의 B-L5, R4 = L12. Part A의 B-L1과 Part B의 B-L1은 다른 결함이다(아래 "A-B-L1", "B-B-L1"). 묶은 뒤의 열린 결함은 열아홉이다.

**이번에는 고치기 전에 분류했다.** 다섯 round 동안 Codex가 직전 수정이 더한 것에서 새 medium을 냈다(이번 것도 대부분 5차가 더한 `PGOPTIONS` export, role 이름의 제한, config 허용 목록, 운영자 login의 수명에서 나왔다). 그래서 이 task의 수용 기준(`context/ACTIVE_TASKS.yaml`: "백업 manifest 생성, 격리 환경 복원 후 hash·tenant 격리 검증, RPO/RTO 실측 기록", `docs/P1_PLAN.md` 10행: "복원 후 통합 테스트 통과, RPO/RTO 실측 기록", `docs/TRACEABILITY.csv`의 POL-025·POL-026)에 결함마다 대어 셋으로 나눴다. (가) 이 task의 수용 기준에 필요한 동작(backup, restore, 복구 훈련이 통과하고 그 결과가 믿을 만한 것)의 결함: 고친다. (나) 2–5차 수정이 수용 기준 밖에서 더한 강화의 결함: 더 정교하게 만들지 않고 ① 거부하거나 손으로 하는 절차로 두고 ADR-026의 한계에 적거나, ② 이 task에서 뺀다. 다만 뺀 상태가 이 task가 넣은 결함(비밀값이 출력·log·증거에 실리는 길, 다른 tenant나 cluster에 쓰는 길, 복구 결과를 틀리게 판정하는 길)을 다시 열면 (가)로 보고 고친다. (다) 이 task가 바꾸지 않은 동작의 결함: 제안 task로 옮긴다. "들어온 commit"은 결함의 자리를 `git blame ee36c3e`로 찾은 것이다.

| 결함 | 들어온 commit | 분류 | 근거 | 조치 |
|---|---|---|---|---|
| R1 = M22 = B-M3 (medium, 셋 모두): 5단계가 export한 `PGOPTIONS`가 6단계의 운영자 접속을 막는다 | 1e26a75(6단계 글), a81d717(5단계의 그 한 줄) | 가 | runbook대로 하면 복구의 판정 단계(6단계)가 실패한다 | **고침.** runbook 6단계에 `unset PGOPTIONS`. 훈련이 6단계의 대조를 5단계의 줄과 그 줄을 차례로 한 shell에서 돌린다. 변형 r6m22p(code), r6m22d(runbook) |
| B-M2 (Part B, medium): git config 거부 문장이 key의 subsection(URL의 비밀번호)을 낸다 | 1e26a75(`ownConfig`) | 가 | 강화(나)의 결함이지만 비밀값이 출력에 실리는 길을 이 task가 넣었다 | **고침.** 문장은 section과 이름만 쓰고 사이를 `<…>`로 쓴다. `TestGitSettingNotRepeated`. 변형 r6bm2 |
| M23 = B-M1 (medium, 둘 모두): 형식 2의 manifest(이름을 따옴표 없이 씀)가 role 이름의 제한을 피한다 | 0f77b4a(형식 2), 1e26a75(이름의 제한) | 나 → ① | 이름의 제한은 5차의 강화다. 원래 결함(한 줄이 두 가지로 읽혀 대조가 다른 두 상태를 같다고 보는 것, 5차 M13·B-M2)은 이 task가 만든 inventory 형식에서 나왔다: 빼면 그것이 다시 열리므로 ②는 아니다 | **거부로 닫음.** manifest 형식을 3으로 올리고 형식 2는 읽지 않는다(형식 2는 이 task의 test 밖에서 쓰인 적이 없다). test는 형식 2와 옛 꼴의 줄을 넣은 manifest를 `Roles`가 거부하는지 본다. 변형 r6m23 |
| M24 (Part A, medium; Part A의 B-M6): 훈련이 runbook의 login 수명보다 길게 켠다(원본 운영자는 복구 뒤에 끄고, 마지막 창이 변조 사본의 준비까지 덮는다) | 1e26a75(`let`), a927392·624c625(끄는 문장) | 나 → ① | 켜 두는 시간을 줄이는 것은 3–5차의 강화다(원래 결함 4차 M15, 3차 M15, 재리뷰 M4: 운영자 login은 이 task가 만들었다). 이 결함은 비밀·다른 cluster·판정의 길이 아니다 | **한계로 둠(ADR-026 한계 23).** runbook의 시간은 관리자의 절차로 두고 "대조 한 번 동안"이라는 말을 "대조 동안"으로, 훈련이 보는 것(복원 때 꺼져 있음, 창마다 session 0)만 근거로 적었다. 훈련의 순서는 바꾸지 않았다 |
| B-M4 (Part B, medium): `quote_all_identifiers`가 켜지면 정상 이름도 거부된다 | 1e26a75(`quote_ident`) | 나 → ① | 5차의 강화가 backup을 멈추는 쪽으로 틀린다(fail-closed) | **한계로 둠(한계 25).** 설정을 끄고 다시 뜬다 |
| B-M5 (Part B, medium): 빈 default ACL 항목이 대조에 보이지 않는다 | 0f77b4a(default ACL을 펼친 줄로 봄) | 나 → ① | catalog 객체의 대조는 첫 리뷰(M2) 뒤의 강화이고, 빈 ACL 항목은 권한을 거두는 쪽이라 격리를 깨지 않는다. `pg_restore`는 항목을 그대로 되살린다 | **한계로 둠(한계 24, 한계 2와 같은 종류)** |
| B-M6 (Part B, medium): 받는 parameter 이름이 틀린 복원 SQL을 만든다(`app.select`) | 1e26a75(정해진 꼴) | 나 → ① | `psql -1`이 transaction째 되돌리고 이유를 말한다(fail-closed) | **한계로 둠(한계 26)** |
| A-B-L1 (Part A, low): runbook 검사가 backup 명령 넷과 4단계의 순서를 보지 않는다 | 1e26a75(`runbookGives`) | 나 → ① | 검사의 범위를 넓히는 것은 강화다 | **한계로 둠(한계 27)** |
| B-B-L1 (Part B, low): 허용 목록의 key 몇에 따로 된 test가 없다 | 1e26a75 | 나 → 제안 | test 보강 | **제안 task 2로 옮김** |
| B-L2 (Part B, low): 권한 순서의 parameter 구분에 test가 없다 | a927392(`inGrantOrder`) | 나 → 제안 | test 보강 | **제안 task 2로 옮김** |
| B-L3 (Part B, low): runbook 검사가 HTML 주석 안의 명령과 6단계의 빠진 줄을 받는다 | 1e26a75 | 나 → ① | A-B-L1과 같다 | **한계로 둠(한계 27)** |
| R2 = B-L5 (low): 비밀번호·값의 `'`를 어떻게 적는지 없다 | 1e26a75(비밀번호 줄) | 나 → ① | 틀리면 `psql -1`이 되돌린다. 보이는 줄은 관리자의 화면이다(한계 20) | **한계로 둠(한계 26)** |
| B-L6 (Part B, low): 목록 값의 설정을 한 값으로 옮긴다 | 1e26a75(훈련의 `roles.sql`) | 나 → ① | 훈련의 fixture 밖의 옮기기 | **한계로 둠(한계 26)** |
| R3 (low): 실패할 수 없는 훈련 검사 둘(history, `roles.sql`의 mode) | 1e26a75 | 가 | 결과가 믿을 만해야 한다: 근거가 실제보다 컸다 | **고침.** 두 검사를 근거에서 뺐다(history 검사는 지웠고, mode는 runbook이 정하는 WORK와 `roles-errors.txt`만 본다). r5p3a(umask 없음)는 여전히 `roles-errors.txt` 644로 죽는다 |
| B-L4 (Part B, low): 훈련이 검사 오류를 버린다 | 1e26a75 | 가 | R3의 history 검사가 그 꼴이었다(`ls`가 실패하면 통과). 나머지 자리는 버린 값이 비면 뒤의 비교가 실패한다 | **고침(R3과 함께).** 실패를 통과로 바꾸던 자리는 지웠다 |
| B-L7 (Part B, low): log 검사가 `log_statement=all`이 켜졌는지 보이지 않는다 | 1e26a75 | 가 | 비밀이 log에 없다는 검사의 전제다 | **고침.** 복원 cluster의 log에 application login(자기 log 설정이 없다)의 문장이 있기를 요구한다. 변형 r6bl7 |
| L23 (Part A, low): 감사 chain을 tenant 둘만 비교한다 | 605fe48 | 가 | tenant마다 복원 결과가 맞는지가 수용 기준이다 | **고침.** 복원한 tenant 셋 모두를 비교한다. 변형 r6l23은 살아남았다(아래) |
| L24 (Part A, low): 증거의 commit과 수가 맞지 않는다, ADR이 검사 순서를 거꾸로 적었다 | ee36c3e, 1e26a75 | 가 | 증거가 믿을 만해야 한다 | **고침(문서).** 이 문서의 첫 두 단락과 "확인하지 못한 것", ADR-026의 그 결정 |
| R4 = L12 (low): 증거 파일의 줄 끝 공백, `git diff --check` 실패 | ee36c3e | 가 | 증거가 README의 말과 달랐다 | **고침.** `make_check_r5.txt`의 줄 끝 공백 셋을 지웠다. 이번 출력도 지운 뒤 넣었다. `git diff --check 4791f49..HEAD`의 결과는 아래 |

**수**: (가) 8(R1·M22·B-M3, B-M2, R3, B-L4, B-L7, L23, L24, R4·L12), (나) 11(M23·B-M1은 거부로, M24·B-M4·B-M5·B-M6·A-B-L1·B-L3·R2·B-L5·B-L6은 한계로, B-B-L1·B-L2는 제안 task로), (다) 0. 이 task가 바꾸지 않은 동작에서 나온 결함은 없었다: 열아홉 모두 이 task의 commit에서 들어왔다.

**②(이 task에서 빼기)는 쓰지 않았다.** 검토한 것: 5단계의 `PGOPTIONS` 한 줄(빼면 실패한 복원의 문장과 비밀번호가 server log에 남는다: 4차 M18·5차 M21이 다시 열린다), role 이름의 제한(빼면 한 줄이 두 상태로 읽혀 대조가 틀린다: 5차 M13), config 허용 목록(빼면 세트 밖을 읽는 저장소를 받는다: 5차 B-M1), parameter 줄의 꼴(빼면 이름의 제한과 같다). 이것들은 빼면 이 task가 넣은 결함을 다시 연다. login의 수명(`let`의 창과 복원 때의 `NOLOGIN` 확인)은 빼도 그런 길이 열리지 않지만, 이미 돌고 있는 검사를 code에서 빼는 것도 새 diff다: 검사는 두고 runbook의 시간을 관리자의 절차로 적는 ①을 골랐다.

### 제안 task (이 task에서 고치지 않고 옮긴 결함)

1. **P1-004C 후속 A: 복구 절차와 훈련의 충실도.** 옮긴 결함: M24(Part A; 원본 운영자를 3단계 끝에 끄고, 창 안에서는 대조만 한다), A-B-L1과 B-L3(runbook 검사에 backup 명령 넷, 4→5단계의 순서, 6단계의 대조와 끄는 문장, 보이지 않는 글을 넣는다), R2·B-L5(`'`가 든 비밀번호와 값), B-L6(목록 값의 설정), B-M6(따옴표가 필요한 parameter 이름의 옮기기). 지금은 ADR-026 한계 23·26·27이다.
2. **P1-004C 후속 B: inventory와 검사의 강화.** 옮긴 결함: B-M4(inventory session에서 `quote_all_identifiers`를 끈다), B-M5(default ACL 항목의 있음과 범위를 줄로 적는다), B-B-L1(허용 목록 밖의 key마다 따로 된 test: `remote.*.url`, `extensions.worktreeconfig`, `core.hookspath`, `core.sshcommand`, `core.attributesfile`), B-L2(parameter가 둘인 권한 순서의 test), 그리고 Codex 8차 B-L18(허용된 key에 이상한 값이 있으면 뒤의 git 명령이 그 값을 오류 문장에 되풀이한다: git의 stderr를 그대로 싣지 않는 문장). 지금은 ADR-026 한계 24·25와 이 목록이다.

둘 다 사용자가 task로 올릴지 정한다. main 쪽으로 옮길 때 ACTIVE_TASKS에 제안 task P1-004I(후속 A)와 P1-004J(후속 B)로 넣었다(title 앞에 "제안(승인 전): ", status TODO).

### c08de7c에서 실행한 명령

깨끗한 tree(`git status --short` 0줄, 출력 파일마다 첫 줄에 commit), macOS arm64, 같은 기계에서 다른 검증들이 함께 돌았다(네 명령의 출력에서 1분 load average 20.1–87.6). 출력 파일은 줄 끝의 공백만 지웠다.

| 명령 | 종료 상태 | 결과 | 출력 |
|---|---|---|---|
| `mise exec -- make check` | 0 | web test 74, Go `ok` 줄 21개(`./api`가 두 번이라 package 20개. cache에서 나온 것은 package로 17개, cache 없이 돈 것은 `cmd/controlplane` 2.8초·`internal/backup` 24.4초·`internal/webui`), docs-check PASS, 44초 | [make_check_r6.txt](make_check_r6.txt) |
| `mise exec -- make docs-check` | 0 | `PASS: 30 policies / 30 trace rows / 30 acceptance cases …` | [docs_check_r6.txt](docs_check_r6.txt) |
| `GOFLAGS='-count=1 -timeout=20m' AEOS_TEST_OWNER=p1-004c-fix mise exec -- make test-integration` | 0 | `ok` 줄 21개, 실패 없음. `internal/configrepo` 326.2초(훈련 포함), `internal/worker/configsync` 134.9초, `internal/backup` 15.6초. 전체 599초 | [test_integration_r6.txt](test_integration_r6.txt) |
| `AEOS_TEST_OWNER=p1-004c-fix mise exec -- make restore-test` | 0 | `TestBackupRestore` PASS(39.61초). `restore drill: 3 tenants, 3 revisions and 3 users sealed (manifest 144291 bytes, dump 141727 bytes), 1 later user excluded, 50 changes of the restored database refused, RPO upper bound 1.66049275s, RTO 7.229492333s` | [restore_test_r6.txt](restore_test_r6.txt) |
| 변형 39개(`GOFLAGS=-overlay=…`, 둘씩. 단위 13, 훈련 26: 다섯째 round의 33개를 c08de7c에서 다시, 새 6개) | 0(script) | 38개에서 test나 훈련이 실패했다. **하나가 살아남았다**: r6l23(감사 chain을 tenant 둘만 비교한다). 아래 | [mutation_check_r6.txt](mutation_check_r6.txt) |
| `git diff --check 4791f49`, `git diff --check 3005980` (이 증거 commit의 내용을 stage한 tree에서, commit 직전) | 0, 0 | 출력 없음(5차 증거의 줄 끝 공백 셋을 지운 뒤) | (보관하지 않았다: 출력이 없다) |

**살아남은 r6l23.** L23의 수정은 비교하는 tenant를 둘에서 셋으로 넓힌 것이다. 복원한 세 tenant의 chain이 모두 같으므로, 둘만 비교하는 변형도 통과한다: 이 수정은 수정을 뺀 변형으로 실패하게 만들 수 없었다. 셋째 tenant의 chain만 다르게 만드는 장애 주입(복원한 DB의 감사 행을 바꾸는 것)은 이 round에서 더하지 않았다(새 검사를 더하지 않는다는 방침). 수정이 확인하는 것은 "복원한 tenant가 셋이고 셋 모두 원본의 chain과 같다"는 것이고, 셋이 아니면 실패한다. L23은 이 근거로만 닫았다고 적는다.

변형이 도는 동안 작업 tree의 이 문서와 context 문서 셋을 고쳤다(변형은 code와 runbook을 overlay로 읽으며, 이 파일들은 test가 읽지 않는다). 그 밖에는 tree를 바꾸지 않았다.

c08de7c를 commit하기 전 작업 tree에서 훈련을 두 번 돌렸다: 첫 실행은 감사 chain을 원본의 tenant 목록으로 비교하려다 실패했다(원본에는 backup 뒤에 생긴 사용자의 tenant가 하나 더 있어 넷이다: 복원한 cluster의 tenant 목록으로 고쳤다), 둘째는 통과했다(47.84초). 출력은 보관하지 않았다.

## 다섯째 리뷰의 결함과 조치 (작성자의 기록)

`3005980..51c6716`을 Codex가 두 부분으로 보고 FAIL(Part A: medium M13의 남은 부분·M20·M21, low L17–L22. Part B: medium B-M1–B-M6, low B-L1–B-L4), 새 문맥 reviewer가 보고 PASS(low N1–N3)를 냈다. 같은 자리를 여럿이 본 것은 하나로 묶고 높은 쪽으로 다뤘다: N3(low) = B-M1(medium), M13 = B-M2, L17(low) = B-M3(medium), L18(low) = B-M5(medium), M21 = B-M4, N1 = B-L4 = L19, N2 = B-L1. 판정과 심각도는 각 reviewer가 적은 그대로이고, 닫혔는지는 reviewer가 다시 보고 정한다. 고친 commit은 1e26a75(결함 전체)와 a81d717(변형 검사에서 확인되지 않은 설정 둘을 5단계에서 뺀 것, 아래). 재현은 [review5_reproduction.txt](review5_reproduction.txt), 수정을 뺀 변형은 [mutation_check_r5.txt](mutation_check_r5.txt)에 있다.

| 결함 | 재현 | 조치 | 종류로 닫은 것, 더는 받지 않는 입력 | 수정을 뺀 변형 |
|---|---|---|---|---|
| B-M1(Codex, medium) = N3(새 문맥, low): 저장소 config의 거부 목록이 include를 놓친다 | 재현됨: 1e26a75의 test를 51c6716의 `backup.go`로 돌리면 `include.path`, `includeIf.gitdir:<복원할 자리>/**.path`, `core.fsmonitor`가 `Create`·`Verify` 모두에서 `got: <nil>`(재현 2) | **고침(code).** config를 `git config --file … --no-includes --name-only --list`로 읽고, git init이 쓰는 key(core 7개, `extensions.objectformat`·`refstorage`) 밖의 key가 하나라도 있으면 거부한다. 읽지 못하는 config도 거부한다 | 거부 목록을 허용 목록으로 바꿨다. 더는 받지 않는 것: `include.*`·`includeIf.*`, `remote.*`, `extensions.partialclone`, `core.fsmonitor`·`core.hooksPath`·`core.sshCommand` 같은 host 명령, 그 밖에 허용 목록에 없는 모든 key | r5b1a, r5b1b(앞의 거부 목록), r5b1c(include를 따른다), r5l3c, r5l3d |
| M13(Codex Part A, medium의 남은 부분) = B-M2(Part B, medium): ` by `가 든 role 이름이 parameter 줄을 두 가지로 읽게 한다 | 재현됨: 51c6716의 식이 `SET to a by z by team`을 받는 role `a by z`, 준 role `team`으로 나눈다(재현 1). 51c6716의 code로는 그런 role의 inventory가 봉인되고 `backup roles`가 낸다(재현 2의 `TestRoleNamesThatNeedQuotes`) | **고침(code).** `catalog.sql`이 roles 줄을 `quote_ident`로 시작한다. 따옴표로 시작하는 roles 줄, 정해진 꼴(`[a-z_][a-z0-9_]*` 또는 `PUBLIC`)이 아닌 parameter 줄이 있으면 `Create`, `Verify`(세트의 inventory, 복원한 database), `backup roles`가 거부한다. 훈련에 그런 role을 만드는 변경을 더했다(변경 50개) | 이름의 허용 목록. 더는 받지 않는 것: SQL에서 따옴표가 필요한 이름(대문자, 공백, 따옴표, 예약어)의 role이 이 database에 몫이 있는 세트. 이름을 바꾸면 선다(ADR-026 한계 21) | r5m13a, r5m13a-drill, r5m13b, r5m13c(이때는 parameter 줄의 검사가 다른 문장으로 거부해 훈련이 실패한다: 두 검사가 겹친다) |
| M20(Codex, medium): 복원 cluster의 login에 비밀번호가 없다 | 재현됨(r5p20): roles.sql에 비밀번호 줄이 없으면 6단계의 접속이 `password authentication failed`로 실패한다 | **고침(절차, 훈련이 본다).** 5단계 roles.sql에 `ALTER ROLE <login> PASSWORD '<비밀번호>';`(1단계에서 따로 둔 비밀번호). 훈련이 그 꼴을 runbook에서 확인하고 그대로 쓴다 | — | r5p20, r5d20(runbook의 그 꼴을 지운다) |
| M21(Codex, medium) = B-M4(Part B, medium): role을 만드는 문장과 비밀번호가 psql history와 server log에 남는다 | 재현됨(r5p21a): 관리자 shell에 `PGOPTIONS`가 없으면 모든 문장을 log에 남기는 복원 cluster의 server log에 비밀번호나 설정 값이 있다 | **고침(절차, 훈련이 본다).** 5단계의 첫 줄 `unset …; umask 077; export PGOPTIONS='-c log_min_messages=panic'`가 그 shell의 모든 session에 미친다. role은 `psql -X -n -1 -v ON_ERROR_STOP=1 -d postgres -f roles.sql`로 만든다(대화형 입력이 없어 history가 없다). 훈련의 복원 cluster는 `log_statement=all`로 뜨고, 훈련은 그 log와 `/root`의 history 파일을 본다 | 비밀이 지나는 자리를 한 줄과 한 directory로 정했다. 더는 하지 않는 것: 대화형 `psql`에서 role 만들기, `pg_restore` 한 명령에만 `PGOPTIONS` | r5p21a(PGOPTIONS 없음), r5p21b(`log_min_messages=log`: 오류는 빠지고 문장은 남는다), r5p21c(문장만 빼고 오류는 남긴다), r5d21a(session 줄을 지운다), r5d21b(`psql -f` 대신 대화형) |
| B-M3(Part B, medium) = L17(Part A, low): 이미 있는 보고 파일의 mode가 그대로 남는다 | 재현됨: umask는 이미 있는 파일의 mode를 바꾸지 않는다(재현 3, 644가 남는다). 훈련에서는 r5p3a(umask 없음)에서 `roles-errors.txt`가 644 | **고침(절차, 훈련이 본다).** 5단계의 파일은 모두 `mkdir -m 700 WORK && cd WORK`로 새로 만든 directory 안에서 쓴다. 이미 있는 이름(directory, symlink)이면 mkdir이 실패한다. 훈련은 두 경우의 실패와 `700 600 600`, 복원 보고의 600을 본다 | 이미 있는 자리에 쓰지 않는다. 더는 받지 않는 것: 이미 있는 WORK(파일·directory·symlink) | r5p3a, r5p3b(`mkdir -p`), r5d3(runbook의 그 명령을 지운다) |
| B-M5(Part B, medium) = L18(Part A, low): 붙은 곳을 확인하기 전에 복원 cluster에 쓴다 | 재현됨(r5p5a): 훈련이 원래 하던 대로 cluster를 띄우면서 role을 만들면 확인 전에 role이 있다 | **고침(절차, 훈련이 본다).** 복원 cluster는 bootstrap superuser만 있는 채로 확인을 받고(훈련이 확인 전에 몫 있는 role이 없는지 본다), 확인은 `postgres`, 주소, port, 원본과 다른 system identifier를 본다. 훈련은 원본에 같은 확인을 돌려 거부되는 것도 본다 | 확인 전에는 쓰지 않는다 | r5p5a, r5p5b(system identifier를 견주지 않는다), r5d5(runbook의 확인 문장에서 `-d postgres`를 뺀다) |
| B-M6(Part B, medium): 대조가 끝난 뒤에도 운영자 login이 켜져 있다 | 재현됨(r5p6): 대조가 연 login을 끝내지 않으면 다음 복원이 `rolcanlogin t`로 시작한다 | **고침(절차, 훈련이 본다).** 6단계는 login을 대조 한 번에만 켜고 끝나면 `NOLOGIN`과 session 종료. 훈련은 대조마다 창을 열고 닫으며, 복원을 시작할 때마다 `NOLOGIN`인지 본다 | — | r5p6, r5d6(`ALTER ROLE <login> LOGIN;`을 지운다) |
| B-L1(Part B, low) = N2(새 문맥, low): 훈련이 runbook의 명령을 순서와 code span으로 보지 않는다 | 재현됨(문서와 훈련 code) | **고침.** 훈련이 P1-004C 절에서 명령을 순서대로, 각각 backtick 하나로 둘러싼 code span으로 찾고, 규칙 문장(운영자를 `NOLOGIN`으로, `SET ROLE`의 꼴)을 찾는다 | — | r5d1a(`2>&1`을 덧붙인다), r5d1b, r5d1c, r5d1d(role 만들기를 복원 뒤로), r5p1u(`unset` 없음) |
| B-L2(Part B, low): parameter 권한의 순서 test가 여러 단계를 보지 않는다 | 재현됨(test가 없었다) | **고침(test).** 세 단계 위임, 막히지 않는 ALTER SYSTEM, 순환, 그 밖의 줄 | — | r5l2a(한 번만 훑는다), r5l2b(privilege의 종류를 보지 않는다) |
| B-L3(Part B, low): git 검사가 하나씩 test되지 않는다 | 재현됨(test가 없었다) | **고침(test).** `fsck --strict`만 잡는 tree(zeroPaddedFilemode), 세트에 없는 저장소를 가리키는 revision, partialclone·partialclonefilter 각각 | — | r5l3a–r5l3d |
| N1(새 문맥) = B-L4 = L19(low): T-45의 깨진 문장 | 재현됨: 51c6716의 T-45에 `This account is currently not available.`(shell이 backtick 안의 `nologin`을 돌린 출력, 재현 4) | **고침(문서).** Edit 도구와 파일로 쓴 script로만 고쳤다. `git diff 3005980..HEAD`의 다른 문서에서 같은 사고(빈 code span, 명령의 출력)를 찾았고 더 없었다 | — | — |
| L20(Codex, low): 내구성의 설명이 manifest를 세트의 기준으로 적었다 | 재현됨(문서·주석) | **고침(문서).** 세트를 정하는 것은 digest라고 ADR-026 한계 8과 code 주석에 적었다 | — | — |
| L21(Codex, low): make check의 package 수 | 재현됨: `make_check_r4.txt`의 `ok` 줄 21개는 `./api`가 두 번이라 package 20개, cache 17개(재현 5) | **고침(문서).** 위 표와 넷째 리뷰의 표 | — | — |
| L22(Codex, low): 낡은 줄(승인받는 것 일곱, 깨진 객체 test 없음, 확인 문장을 훈련이 돌리지 않음) | 재현됨(문서) | **고침(문서).** 이 문서의 해당 줄 | — | — |

medium 열(B-M1, M13=B-M2, M20, M21=B-M4, B-M3, B-M5, B-M6)은 모두 code이거나, 훈련이 runbook에서 글자 그대로 읽어 돌리는 절차다. code 변형(r5b1·r5m13·r5p*)과 runbook의 그 문장을 지운 변형(r5d*) 모두에서 test나 훈련이 실패한다. 절차로만 남기고 훈련이 보지 못하는 것은 ADR-026 한계 20(실행 중인 문장이 `pg_stat_activity`에 보이는 것, extension의 log, 편집기의 swap 파일, tty의 대화형 `psql`을 돌려 보지 않은 것)과 22(`backup roles`의 줄을 SQL로 옮기는 세부는 훈련 code가 runbook을 따라 구현했다)에 있다.

**1e26a75 뒤에 a81d717을 더한 이유.** 1e26a75에서 네 명령을 돌린 뒤 변형 33개를 돌렸다. 처음 실행에서 여섯이 build되지 않았다: runbook 검사를 빼는 내 변형이 변수 `runbook`을 쓰이지 않게 남겼다(script의 잘못, `_ = runbook`으로 고쳐 다시 돌렸다). 다시 돌린 여섯 가운데 하나가 **살아남았다**: `PGOPTIONS`에서 `log_statement=none`과 `log_min_duration_statement=-1`을 빼도 훈련이 통과했다. 그 둘이 남기는 문장은 LOG 수준이고 `log_min_messages=panic`이 그것도 거르기 때문이다. 확인되지 않는 설정을 절차에 두지 않으려고 a81d717이 runbook, 훈련, ADR-026에서 그 둘을 뺐다. 아래의 네 명령과 변형 33개는 a81d717에서 다시 돌린 것이다. 1e26a75에서의 출력(네 명령 모두 종료 상태 0, 변형 27개 실패와 여섯 build 실패, 다시 돌린 여섯 가운데 다섯 실패와 하나 생존)은 보관했지만 이 directory에 넣지 않았다.

### a81d717에서 실행한 명령

깨끗한 tree(`git status --short` 0줄, 출력 파일마다 첫 줄에 commit), macOS arm64, 같은 기계에서 다른 검증들이 함께 돌았다(네 명령의 출력에서 1분 load average 14.6–27.2).

| 명령 | 종료 상태 | 결과 | 출력 |
|---|---|---|---|
| `mise exec -- make check` | 0 | web test 74, Go `ok` 줄 21개(`./api`가 두 번이라 package 20개. cache에서 나온 것은 package로 18개, cache 없이 돈 것은 `cmd/controlplane` 2.0초·`internal/webui`. `internal/backup`은 1e26a75 뒤로 바뀌지 않아 cache에서 나왔다), docs-check PASS, 15초 | [make_check_r5.txt](make_check_r5.txt) |
| `mise exec -- make docs-check` | 0 | `PASS: 30 policies / 30 trace rows / 30 acceptance cases …` | [docs_check_r5.txt](docs_check_r5.txt) |
| `GOFLAGS='-count=1 -timeout=20m' AEOS_TEST_OWNER=p1-004c-fix mise exec -- make test-integration` | 0 | `ok` 줄 21개, 실패 없음. `internal/configrepo` 207.0초(훈련 포함), `internal/worker/configsync` 106.6초, `internal/backup` 13.9초. 전체 405초 | [test_integration_r5.txt](test_integration_r5.txt) |
| `AEOS_TEST_OWNER=p1-004c-fix mise exec -- make restore-test` | 0 | `TestBackupRestore` PASS(33.49초). `restore drill: 3 tenants, 3 revisions and 3 users sealed (manifest 144291 bytes, dump 141716 bytes), 1 later user excluded, 50 changes of the restored database refused, RPO upper bound 1.436909541s, RTO 7.539666459s` | [restore_test_r5.txt](restore_test_r5.txt) |
| 변형 33개(`GOFLAGS=-overlay=…`, 둘씩. 단위 11, 훈련 22) | 0(script) | 33개 모두 test나 훈련이 실패했다. 살아남은 것, build되지 않은 것, 시간을 넘긴 것은 없다 | [mutation_check_r5.txt](mutation_check_r5.txt) |
| `gofmt -l cmd internal db`, `go vet -tags integration ./internal/configrepo/ ./internal/backup/` (각 code commit 전), 재현 1–5 | 0(재현 2는 51c6716의 code에서 test가 실패하는 것이 재현이라 1) | gofmt·vet 출력 없음 | gofmt·vet은 보관하지 않았다. 재현은 [review5_reproduction.txt](review5_reproduction.txt) |

`p1-004c-fix` label의 container와 volume은 끝난 뒤 남지 않았다(`docker ps -a`, `docker volume ls`를 label로 걸러 0개). 앞 round들의 변형(104개, 15개)은 다시 돌리지 않았다. 이번 33개는 이 round에 고친 것만 뺀다. 훈련의 RPO·RTO가 넷째 round보다 짧은 것은 부하가 낮았기 때문이라고 보지만 따로 재지 않았다.

## 넷째 리뷰의 결함과 조치 (작성자의 기록)

`9b850fa..3005980`을 Codex가 보고 FAIL(medium 5: M13·M15의 남은 부분, 새 M17·M18·M19, low 3: L14–L16), 새 문맥 reviewer가 보고 PASS(low 4: F1–F4)를 냈다. 같은 자리를 다르게 본 것이 둘이다: M19(medium) = F2(low, revision이 없는 저장소의 검사), L14(low) = F3(low, manifest를 지우지 못한 실패의 문장). 판정과 심각도는 각 reviewer가 적은 그대로이고, 조치는 높은 쪽에 맞췄다. 고친 것은 a927392 하나다(code, test, 훈련, ADR-026, runbook, 위협 모델 T-45). `Makefile`과 `scripts/`는 바꾸지 않았다.

| 결함 | 재현 | 조치 | 수정을 뺀 변형 |
|---|---|---|---|
| M19(Codex, medium) = F2(새 문맥, low): promisor 설정·`refs/replace/`·`fsck`가 서명된 revision이 가리키는 저장소에만 돈다 | 재현됨: a927392의 test를 3005980의 `backup.go`로 돌리면 revision 없는 저장소의 세 경우(promisor, replace, 깨진 객체)가 `Create`·`Verify` 모두에서, revision이 하나도 없는 inventory가 `Create`에서 `got: <nil>`([review4_reproduction.txt](review4_reproduction.txt)) | **고침.** `repos/<tenant>/<scope>` 자리의 directory를 모두 열거해 셋을 하고, 서명된 commit의 확인은 그다음에 한다. revision이 이름한 저장소가 세트에 없으면 그 이름으로 거부한다. 게시되지 않은 저장소를 세트에서 빼는 대안을 버린 이유는 ADR-026 | r4m19 |
| M13(Codex, medium의 남은 부분): 다른 role이 grant option으로 준 parameter 권한을 절차대로 되살리면 준 role이 바뀐다 | 재현됨(r4p13): superuser가 그대로 다시 주면 6단계가 `only in the sealed set: parameter log_lock_waits: SET to drill_idle by drill_operator …; only in the database: … by postgres`로 거부한다 | **고침(code와 절차).** `backup roles`가 grant option을 주는 줄을 그것으로 준 줄보다 먼저 낸다. runbook 5단계: 준 role이 bootstrap superuser가 아니면 `SET ROLE <준 role>`로 준다. 훈련의 원본에 grant option과 위임된 권한을 두고(이름의 정렬로는 위임된 줄이 먼저 온다), 훈련이 `backup roles`의 `parameter` 줄을 runbook의 규칙대로 SQL로 옮겨 복원 cluster에 준다 | r4m13a, r4m13a-drill, r4p13 |
| M15(Codex, medium의 남은 부분): 복원이 대조 전에 실패하면 운영자 login이 켜진 채 남는다 | 재현됨(r4p15): 복원 cluster의 운영자를 `LOGIN`으로 만들면 실패한 복원 뒤 `rolcanlogin t` | **고침(절차, 훈련이 본다).** 복원 cluster의 운영자는 `NOLOGIN`으로 만들고 6단계 바로 전에 `ALTER ROLE <login> LOGIN;`. 훈련은 role 하나를 빠뜨려 복원을 실제로 실패시키고, 그 뒤 운영자가 접속하지 못하는지(`rolcanlogin f`, CLI `SQLSTATE 28000`) 보고, database를 지우고 다시 복원한 뒤 켜고, 대조가 끝나면 문장 셋으로 끈다 | r4p15, r4d15 |
| M17(Codex, medium): 5단계의 확인이 남은 `PGDATABASE`(아직 없는 database)에 붙는다 | 재현됨(r4p17): `-d postgres` 없는 문장이 복원 cluster에서 `psql` 종료 상태 2 | **고침(절차, 훈련이 본다).** 5단계의 명령은 모두 `-d postgres`. 훈련은 `PGDATABASE`를 원본 database의 이름으로 둔 채 runbook의 확인 문장을 두 cluster에서 돌려 답이 `postgres|127.0.0.1|5432|…`이고 system identifier가 다른지 본다. owner 접속(감사 chain)의 대상을 먼저 보라는 문장도 6단계에 더했다 | r4p17, r4d17 |
| M18(Codex, medium): 실패한 `pg_restore`의 보고와 server log에 database 설정의 값 | 재현됨(r4p18a, r4p18b): `PGOPTIONS` 없이 복원하면 복원 cluster의 server log에 그 값이 있고, 보고 전체를 보이면 값이 나온다. 3005980의 증거 [review3_reproduction.txt](review3_reproduction.txt) 87–94행이 이미 그 꼴이었다 | **고침(절차, 훈련이 본다).** runbook 5단계: 보고는 `2> restore-errors.txt`(umask 077)로만, 보이고 옮기는 것은 `grep '^pg_restore: '`의 줄, session에 `PGOPTIONS='-c log_min_messages=panic'`. 훈련은 실패한 복원의 보고 전체(282 bytes)에 그 값이 있는지(위험이 실제로 만들어졌는지), 보이는 줄과 복원 cluster의 server log에는 없는지 본다. `pg_restore:` 줄도 행의 값을 인용할 수 있는 것은 ADR-026 한계 19 | r4p18a, r4p18b, r4d18 |
| L14(Codex, low) = F3(새 문맥, low): manifest를 지우지 못한 실패에 "manifest 없는 세트"라고 말한다 | 재현됨(r4l14a·r4l14b가 그 동작으로 되돌린 것이다) | **고침.** `Incomplete.Manifest`. 마지막 줄이 `an incomplete set is left in <경로>: its manifest could not be removed, and no digest was printed for it, so it is no set: …`이다. 단위 test가 manifest의 sync를 실패시키고 directory를 0500으로 만들어 그 경우를 만든다(root로 돌면 그 부분은 건너뛴다). runbook 3단계, ADR-026 한계 10 | r4l14a, r4l14b |
| L15(Codex, low): 호출자의 `PGSERVICE`가 있으면 CLI test가 실패한다 | 재현됨: `PGSERVICE=retained`로 3005980의 test가 `PGSERVICE is set together with PGHOST`로 실패([review4_reproduction.txt](review4_reproduction.txt)) | **고침.** CLI test 셋이 시작할 때 `PG*` 변수를 모두 지운다(`isolate`) | r4l15(`PGSERVICE=retained`로 돌림) |
| L16(Codex, low): ADR-026 한계 15가 Linux에서도 돌린 것처럼 적었다 | 재현됨(문서) | **고침(문서).** APFS에서만 돌렸고 Linux(CI)는 push 전이라 돌지 않았다고 적었다 | — |
| F1(새 문맥, low): `fsck`만 잡는 경우(있는 객체가 깨진 것)의 test가 없다 | 재현됨: 3005980에서 `fsck`를 빼도 실패하는 것은 문장 비교 하나였다(셋째 리뷰의 변형 u03) | **고침.** 이름에 다른 객체의 내용을 둔 경우(`hash-path mismatch`)를 서명된 저장소와 revision 없는 저장소에 더했다 | r4f1(`got: <nil>`) |
| F4(새 문맥, low): "승인받는 것"에 `restore-test` target과 M14 결정이 없다 | 재현됨(문서) | **고침(문서).** ADR-026 "승인받는 것" 8·9. 승인된 것으로 적지 않았다 | — |

절차로만 닫은 medium은 없다: M15·M17·M18은 runbook의 절차를 고친 것이지만, 훈련이 runbook에 적힌 명령을 글자 그대로 돌리고(`RECOVERY.md`에 그 명령이 없으면 훈련이 실패한다: r4d15·r4d17·r4d18) 그 절차를 뺀 변형에서 훈련이 실패한다(r4p15·r4p17·r4p18a·r4p18b).

### a927392에서 실행한 명령

깨끗한 tree(`git status --short` 0줄, 출력 파일마다 첫 줄에 commit), macOS arm64, 같은 기계에서 다른 검증들이 함께 돌았다(출력의 `load:` 줄에서 1분 load average 34.6–67.4).

| 명령 | 종료 상태 | 결과 | 출력 |
|---|---|---|---|
| `mise exec -- make check` | 0 | web test 74, Go `ok` 줄 21개(`./api`가 두 번 나와 package는 20개, cache에서 나온 것은 package로 17개: 5차 리뷰 L21. cache 없이 돈 것은 `cmd/controlplane` 4.5초·`internal/backup` 28.5초·`internal/webui`), docs-check PASS, 74초 | [make_check_r4.txt](make_check_r4.txt) |
| `mise exec -- make docs-check` | 0 | `PASS: 30 policies / 30 trace rows / 30 acceptance cases …` | [docs_check_r4.txt](docs_check_r4.txt) |
| `GOFLAGS='-count=1 -timeout=20m' AEOS_TEST_OWNER=p1-004c-fix mise exec -- make test-integration` | 0 | package 21개 ok. `internal/configrepo` 555.5초(훈련 포함), `internal/worker/configsync` 258.6초, `internal/backup` 27.0초. 전체 1007초 | [test_integration_r4.txt](test_integration_r4.txt) |
| `AEOS_TEST_OWNER=p1-004c-fix mise exec -- make restore-test` | 0 | `TestBackupRestore` PASS(150.36초). `restore drill: 3 tenants, 3 revisions and 3 users sealed (manifest 144291 bytes, dump 141778 bytes), 1 later user excluded, 49 changes of the restored database refused, RPO upper bound 3.048232792s, RTO 20.932936375s` | [restore_test_r4.txt](restore_test_r4.txt) |
| 변형 15개(`mutate4.py`, `GOFLAGS=-overlay=…`, 둘씩) | 0(script) | 15개 모두 test나 훈련이 실패했다. 살아남은 것은 없다 | [mutation_check_r4.txt](mutation_check_r4.txt) |
| `gofmt -l cmd internal db`, `go vet -tags integration ./cmd/controlplane/ ./internal/backup/ ./internal/configrepo/`, `git diff --check` (a927392를 commit하기 전) | 0 | 출력 없음 | (보관하지 않았다) |

RTO가 앞(10.0초)보다 긴 것은 훈련이 실패한 복원 한 번, database 삭제, 두 번째 복원, 붙은 곳의 확인을 더 하기 때문이고 부하도 달랐다. a927392를 commit하기 전 작업 tree에서 훈련을 한 번 돌렸다(종료 상태 0, 245.62초, RTO 56.3초. 출력은 보관하지 않았다). 그 앞에 `go vet`이 compile 오류 둘을 냈다(같은 scope의 `err`를 다시 선언, 이미 있던 `attempt`와 이름이 겹침): 고친 뒤 위의 실행이다. 훈련의 log에서 실패한 복원의 줄이 `(PGOPTIONS='-c failed: exit status 1 …)`로 나오는 것은 test가 명령의 첫 낱말을 이름으로 쓰기 때문이다(보이는 글자의 흠이고 판정에는 쓰지 않는다).

앞 round들의 변형 104개는 a927392에서 다시 돌리지 않았다. 그 가운데 몇은 고친 자리의 글자가 바뀌어 그대로는 적용되지 않는다(예: r3h2c, r3m16a, r3p03, r3p04). 이번 변형 15개는 이 round에 고친 것만 뺀다.

## 셋째 리뷰의 결함별 조치 (작성자의 기록)

`d54a0b5..9b850fa`를 Codex가 보고 FAIL(high 2: H1·H2, medium 7: M10–M16, low 2: L10·L13), 새 문맥 reviewer가 보고 PASS(low 3: R1–R3)를 냈다. 같은 것을 다른 심각도로 적은 곳이 둘이다: Codex H1(high)과 R1(low), Codex M13(medium)과 R2(low). 판정과 심각도는 각 reviewer가 적은 그대로이고, 조치는 높은 쪽에 맞췄다. 결함마다 먼저 9b850fa에서 재현했다: 명령과 출력은 [review3_reproduction.txt](review3_reproduction.txt).

| 결함 | 재현 | 조치 | 보호를 뺀 변형 |
|---|---|---|---|
| H1(Codex, high) = R1(새 문맥, low): 대소문자를 가리지 않는 file system에서 `CommonDir`·`ALTERNATES` | 재현됨(APFS): `Create`와 `Verify`가 nil, 세트의 `objects/` 아래 0개 | **고침.** 이름을 대소문자를 접어 비교한다(`ſ`, Kelvin 기호까지). `info/grafts`도 거부한다. 저장소가 세트 밖을 읽게 하는 17가지를 `Create`가 거부하는지 보고, 같은 17가지를 봉인된 세트에 넣고 manifest를 맞춘 뒤 `Verify`도 거부하는지, 바깥 저장소를 지운 뒤에도 그런지 본다(`TestVerifyRefusesWhatReadsOutsideTheSet`). NTFS의 짧은 이름과 HFS+가 무시하는 문자는 한계 15 | r3h1a, r3h1b, r3h1d (+ 앞의 h1b–h1h) |
| H2(high): `fsck`가 ref에서만 출발한다, replace 객체 | 재현됨: ref를 지우고 blob 하나를 지운 서명된 commit이 통과, 서명된 commit을 지우고 `refs/replace`로 다른 commit을 세운 것도 통과 | **고침.** 저장소마다 DB의 서명된 commit 전부를 `git rev-list --quiet --objects --stdin`으로 확인한다. `refs/replace/`가 있으면 거부한다(`--no-replace-objects`를 쓰지 않은 이유는 ADR-026) | r3h2a, r3h2b, r3h2c |
| M10: 남아 있는 `PGSERVICE`가 `PGHOST`·`PGPORT`를 이긴다, 훈련이 호출자의 환경을 물려받는다 | 재현됨: pgx v5.13.0과 18.7의 `psql` 모두 service의 값을 쓴다 | **고침(code와 절차).** 명령은 `PGSERVICE`가 `PGHOST`·`PGPORT`·`PGDATABASE`·`PGUSER` 가운데 하나와 함께 있으면 접속 전에 거부한다. runbook 5단계는 `unset PGSERVICE PGSERVICEFILE PGHOSTADDR` 뒤 붙은 곳을 확인하고 쓴다. 훈련은 시작할 때 `PG*` 변수를 모두 지우고, 원본을 가리키는 service를 남긴 채 6단계를 돌려 거부되는지 본다. `psql`·`pg_restore` 자체는 한계 18 | r3m10a, r3m10a-drill |
| M11: host가 여럿이면 성공 문장이 첫 host를 말한다 | 재현됨: 첫 host가 답하지 않고 둘째가 답할 때 `conn.Config()`는 첫 host의 port를 준다. 검사를 뺀 변형에서 실제 CLI가 `verified … at 127.0.0.1 port 1`을 냈다 | **고침.** host가 둘 이상인 환경은 접속 전에 거부한다(붙은 주소를 내는 대안을 버린 이유는 ADR-026) | r3m11a, r3m11c, r3m11a-drill, r3m11b |
| M12: database의 설정에만 이름이 나오는 role | 재현됨: `backup roles`에 없고 `pg_restore --create`가 `role "…" does not exist`로 종료 상태 1 | **고침.** 그런 role을 inventory의 role에 넣는다. 훈련의 원본에 그런 role(`drill_setting`)을 두고, 목록에 나오는지와 복원·대조가 되는지 본다 | r3m12, r3p02(그 role을 만들지 않은 절차) |
| M13(Codex, medium) = R2(새 문맥, low): 원본의 parameter 권한을 되살릴 길이 없다 | 재현됨: dump에 `ON PARAMETER`가 없다(0줄) | **고침.** `backup roles`가 `parameter …` 줄을 함께 낸다. runbook 5단계가 `GRANT … ON PARAMETER`로 옮긴다. 훈련의 원본에 권한 하나를 두어 이 길을 돈다. **복원 cluster에서 다시 주는 권한이라 승인 대상에 적었다**(ADR-026 "승인받는 것" 6) | r3m13a, r3m13b, r3m13a-drill, r3p03(다시 주지 않은 절차) |
| M14: database에 건 custom 설정의 값이 dump에 있다 | 재현됨: `pg_restore --create --file=-`의 출력에 `ALTER DATABASE … SET`과 `ALTER ROLE … IN DATABASE … SET`이 값과 함께 있다. role에 cluster 전체로 건 설정은 없다 | **문서를 고쳤다(결정: 받아들인다).** ADR-026, runbook 1·5단계, `catalog.sql`의 주석. 금지하지 않은 이유는 ADR-026. 훈련이 archive에 무엇이 있고 없는지, 그 설정이 복원되고 대조되는지, 값이 manifest·출력·server log에 없는지를 본다 | (code의 보호가 아니다. 훈련의 변경 둘이 그 설정의 변조를 본다) |
| M15: `NOLOGIN`은 열린 session을 끝내지 않는다 | 재현됨: `NOLOGIN` 뒤에도 열린 session이 `SET ROLE`로 읽는다 | **절차로 닫았다.** runbook 3·6단계: 어떻게 끝났든 `NOLOGIN`, `pg_terminate_backend`, 남은 session 0 확인. 훈련이 열린 session을 두고 그 문장들을 돌린다. 명령이 스스로 하지 않는 이유는 ADR-026. **운영 role의 수명 규칙이라 승인 대상이다**("승인받는 것" 1). 남는 것은 한계 17 | r3p04(끝내지 않는 절차) |
| M16: 실패하면 NEW_DIR을 지우라는 절차가 이미 있던 세트를 지우게 한다 | 재현됨: 있는 경로에 대한 실패는 `mkdir …: file exists`뿐이었다 | **고침.** 실패한 `create`의 마지막 줄이 `nothing was written …` 또는 `an incomplete set … is left in <경로> …`을 말한다. 있는 경로는 `exists already`이고 지우라고 하지 않는다. runbook 3단계와 한계 10을 고쳤다. 스스로 지우지 않는 이유는 한계 10 | r3m16a, r3m16b, r3m16d, r3m16c |
| L10: 훈련의 placeholder version, version 없는 build | 재현됨: ldflags 없이 build하면 `0.0.0-dev unknown`이 봉인된다 | **고침.** revision을 모르는 binary는 봉인하지 않는다. 훈련은 `git rev-parse --short HEAD`를 넣어 build하고 manifest가 그것을 말하는지 본다 | r3l10a, r3l10b |
| L13: script의 순 변경을 문서가 잘못 적었다 | 재현됨: `git diff 4791f49..9b850fa -- scripts/test-integration.sh`는 세 줄을 더한 것이다 | **고침(문서).** ADR-026 "승인받는 것" 4, 이 문서의 첫 문단, HANDOFF | — |
| R3(새 문맥, low): `http-alternates`를 빼도 test가 통과한다 | 재현됨: 9b850fa에서 그 이름을 빼도 `go test ./internal/backup/`가 통과한다 | **고침.** `http-alternates`의 case를 더했다 | r3h1c |
| 새 문맥 reviewer의 메모: `pg_restore` 줄의 `(exit status 0)`은 test가 쓴 글자다 | — | **고침.** `(pg_restore ended without an error)`로 바꿨다(실패하면 test가 그 자리에서 끝난다). 실패했을 때는 `pg_restore:`로 시작하는 줄만 낸다(실패한 문장에는 database 설정의 값이 있다) | — |
| 같은 reviewer의 메모: `repos/` 아래의 `.DS_Store`가 거부된다 | — | **고치지 않았다.** 저장소 자리의 파일은 무엇이든 거부한다는 규칙 그대로다(이름으로 예외를 두지 않는다). 지우고 다시 한다 | — |

## 둘째 리뷰의 결함별 조치 (작성자의 기록)

| 결함 | 조치 | 보호를 뺀 변형 |
|---|---|---|
| H1 `gitdir:` 파일과 `commondir` | **고침.** `Create`와 `Verify`가 `repos/` 아래에서 저장소 자리의 directory 아닌 것, `commondir`, `alternates`·`http-alternates`, `shallow`, `*.promisor` pack을 거부하고, 저장소의 config에 promisor remote가 있으면 거부한다. 세트를 옮기고 원래 설정 directory를 지운 뒤 검증되는지 본다(`TestASetStandsAlone`) | h1a–h1h |
| M4 database의 ACL, `--create`, 운영자 login | **고침.** `privileges` section에 database 자체의 ACL. 절차와 훈련은 `pg_restore --create`. 운영자 login은 평소 `NOLOGIN`(runbook 1·3·6단계, ADR-026). **수명 규칙과 `--create`는 승인 대상이다** | m4, p01(절차에서 `--create`를 뺀 훈련) |
| M5 꺼진 내부 FK trigger | **고침.** `triggers` section에 제약마다 내부 trigger의 `tgenabled` | m5 |
| M6 `--role ""` | **고침.** 빈 값이면 거부한다 | m6 |
| M7 진단과 catalog의 비밀 | **고침.** 접속 실패는 정해진 문장과 SQLSTATE만, 환경의 비밀번호는 오류와 도구의 stderr에서 `[redacted]`, custom 설정의 값은 SHA-256. 내장 parameter의 값은 그대로다(ADR-026 결정과 한계 12) | m7a, m7b, m7a-drill, m7a+m7e, m7c, m7d, m7f, m7g |
| M8 검증 전에 manifest의 role을 믿는 것, superuser socket | **고침.** `backup roles`(검증한 세트에서만). runbook의 순서는 검증 → role → 복원(대상 cluster의 관리자, TCP) → 대조(운영자) | u13(digest 대조를 빼면 `Roles`의 test도 실패한다) |
| M9 revision 열거 | **고침.** scope 없는 revision도 읽고 거부한다(LEFT JOIN). 훈련이 세트의 revision을 게시한 commit과 대조하고, 실제 DB의 틀린 서명과 지워진 scope를 본다 | m9a, m9b, m9c |
| L9 manifest와 sync의 순서 | **고침.** 파일과 directory 전부 → manifest → manifest·세트 directory·그 부모의 fsync. 실패하면 manifest를 지운다 | l9a, l9b, l9c |
| L10 version probe | **고침.** git이나 `pg_dump`가 version을 말하지 않으면 directory를 만들기 전에 그만둔다. 훈련은 CLI를 version ldflags와 함께 build하고 manifest의 version을 본다 | l10a, l10b, l10c |
| L11 훈련의 log와 watchdog | **고침.** CLI 출력은 비밀이 없는지 본 뒤에 log에 남긴다(실패 문장도 비밀을 싣지 않는다). 원본과 복원 server의 log를 따로 본다. container는 만들 때부터 20분 뒤 멈추는 명령으로 돈다(12초로 줄여 멈춤과 volume 삭제를 한 번 확인했다: 출력은 보관하지 않았다) | (test 쪽의 변경이다) |
| L12 `git diff --check` | **고침.** 증거 파일의 줄 끝 공백을 지웠다. `git diff --check 605fe48..HEAD`는 이 증거 commit에서 돌렸다 | — |
| N1 REPEATABLE READ 변형이 살아남는다 | **고침.** 위 4의 lock 순서 경합. reviewer의 probe(`rv2race_integration_test.go`)는 읽기만 했고 같은 뜻의 경합을 훈련에 넣었다 | n1, i01 |
| N1의 살아남은 catalog 변형(j07, j14, j16, j18, j17) | **고침.** 변경 다섯을 더했다(default privileges, event trigger, 함수·schema 소유자, UNLOGGED). 내 변형 검사가 찾은 것(i15)과 어느 변경도 가리지 못하던 줄 셋(제약, view, extension)도 더했다 | j07, j14, j16, j18, j17, i15, j20, j21, j22 |
| N2 대조의 빈 곳 | **셋 다 고침**(FK trigger, `pg_parameter_acl`, `ALTER SYSTEM session_replication_role`). column collation과 REPLICA IDENTITY도 대조한다. database ACL의 범위와 남은 것은 ADR-026 한계 1·2 | m5, n2a, n2b, j19, j24 |
| N3 어느 DB를 검증했는지 | **고침.** 성공 문장이 database 이름, host, port를 말한다 | n3 |
| N4 `make test-integration`의 시간 여유 | **한계로 남김**(ADR-026 한계 11). script의 제한 시간은 바꾸지 않았다. `internal/configrepo`는 283.0초(ca05722), 493.6초(8b5fb35)였다 | — |
| N5 위협 모델 | **고침(문서).** T-45, ADR-026 한계 13 | — |
| N6 수용 기준 문서 | **고침(문서).** CASES·TRACEABILITY·context 문서 | — |
| Codex의 메모: `scripts/test-integration.sh:23–24`가 관리자 비밀번호를 Docker의 인자로 넘긴다 | **고치지 않았다.** 이 task 전부터 있던 것이고 검증 script다. 훈련이 띄우는 cluster는 비밀번호를 환경으로만 넘긴다 | — |

첫 리뷰(605fe48)의 결함 M1–M3, L1–L8의 조치는 d54a0b5의 이 문서에 있다(`git show d54a0b5:context/evidence/P1-004C/README.md`). 그 뒤 바뀐 것: 7단계의 복원이 `CREATE DATABASE`와 `--single-transaction`에서 `--create`로, L7의 내구성이 위 L9로. [epoch_probe.txt](epoch_probe.txt)는 0f77b4a에서 돌린 것 그대로다(이번에 다시 돌리지 않았다).

## 변형 검사

[mutation_check.txt](mutation_check.txt). 보호 하나를 뺀 사본을 `GOFLAGS=-overlay=…`로 넣고 `./internal/backup/`(unit), `./cmd/controlplane/`의 `TestBackup…`(cli), `TestBackupRestore`(drill)를 돌렸다. overlay가 `GOFLAGS`에 있으므로 훈련이 build하는 CLI binary에도 들어간다. 한 번에 셋씩 돌렸다. 앞의 78개에 셋째 리뷰의 26개(`r3…`)를 더한 104개다.

104개 모두에서 test가 실패했다(각 줄 아래에 실패한 test와 마지막 실패 문장이 있다. test가 하나도 실패하지 않고 명령만 실패한 것은 KILLED로 세지 않는다). 읽을 때의 주의:

- **보호가 없으면 받아들여진다(52개)**: 실패 문장이 `got: <nil>`이다. 셋째 리뷰의 것 가운데 r3h1a–r3h1d, r3h2a–r3h2c, r3l10a, r3m11a-drill, r3m11b가 여기 든다. r3m11a-drill에서는 실제 CLI가 답하지 않은 host의 port로 `verified … port 1`을 냈다.
- **다른 확인이 여전히 막거나 다른 길로 가고, test는 이유가 달라진 것으로 안다(23개)**: u03, u04, u09, u09b, u12, u16, u20, l10a, l10b, m6, m7a-drill, m9b, j14, j16, j18, j21, j22, i09, i13, 그리고 r3m10a·r3m11a·r3m11c(거부하는 대신 접속을 시도해 `no server answers`가 된다)와 r3m10a-drill(service가 가리키는 원본에 복원 cluster의 비밀번호로 붙으려다 `28P01`이 된다: 비밀번호가 같았다면 원본을 대조했을 것이다).
- **test가 결과를 직접 본다(29개)**: 비밀이 출력에 나온 것(m7a, m7b, m7a+m7e, m7c, m7d, m7f), l9a–l9c, n3, i01, n1, i03, m9c, n2a, i15, p01, 그리고 r3m12·r3m13a·r3m13b·r3m13a-drill(`backup roles`의 줄), r3m16a–r3m16d(실패한 create가 무엇을 남겼다고 말하는지), r3l10b(manifest의 revision), r3p02–r3p04(절차).

- `r3p02`–`r3p04`는 제품이 아니라 훈련이 따르는 절차를 바꾼 것이다: 설정에만 이름이 나오는 role을 만들지 않으면 `pg_restore`가 실패하고(M12), parameter 권한을 다시 주지 않으면 6단계가 `privileges: only in the sealed set: parameter …`로 거부하고(M13), `pg_terminate_backend`를 빼면 운영자 session이 남는다(M15).
- 겹친 보호: u03(`git fsck`를 뺀다)은 이제 이유가 달라져서 실패한다. 없는 blob은 `rev-list --objects`도 잡는다. 624c625 때는 `fsck`만 보는 것(있는 객체가 깨진 것)을 따로 가르는 test가 없었다. a927392가 그 test를 더했고(F1), 1e26a75가 `--strict`만 잡는 것을 더했다(B-L3).
- M14에는 code의 보호가 없어 변형도 없다(문서와, archive의 내용을 보는 훈련의 단언이다).
- 변형마다의 전체 log는 보관하지 않았다. 앞 round의 분류(78개: 받아들여짐 44, 이유가 달라짐 18, 결과를 직접 봄 16)는 9b850fa의 이 문서에 있다.

## 확인하지 못한 것

- host에 설치된 PostgreSQL 18.7 client로 CLI를 돌린 것(고정 image의 도구를 PATH의 script로 불렀다).
- Linux, CI의 self-hosted runner, 이 commit의 CI(push하지 않았다).
- 다른 minor(18.8)나 다른 locale의 cluster로의 복원, 수천만 행의 표, 큰 Git 저장소의 `git fsck` 시간, 전원 차단 때의 내구성(fsync의 실패는 단위 test가 끼워 넣어 본다).
- backup 도중의 DDL, service 파일로 실제 접속한 것(거부되는 조합과, service만 준 환경이 접속을 시도하는 데까지만 보았다), TLS 접속(훈련은 `PGPASSWORD`와 평문 TCP의 loopback이다. `PGPASSFILE`은 실패하는 가짜 `pg_dump`까지만 간다).
- 대소문자를 가리는 file system(Linux)에서의 단위 test: 다른 철자의 case들은 이름만으로 거부되어야 하지만 이 기계(APFS)에서만 돌렸다. NTFS와 HFS+에서는 돌리지 않았다(ADR-026 한계 15). Kelvin 기호가 든 이름은 test에 없다(`go run`으로 접히는 것만 보았다: [review3_reproduction.txt](review3_reproduction.txt)).
- 5단계의 `psql`·`pg_restore`가 남은 `PGSERVICE`의 원본에 실제로 쓰는 경우(훈련은 container에 없는 service를 남겨 `unset`이 없으면 실패하는 데까지 본다). 붙은 곳을 확인하는 문장은 a927392부터 훈련 안에서 돈다(5차 리뷰 L22: 앞의 이 줄은 돌리지 않은 것으로 적었다).
- 중단된(SIGINT, SIGKILL) `backup create`가 session이나 directory를 실제로 남기는지. 명령이 죽어 마지막 줄이 없는 경우의 절차는 글로만 있다.
- 큰 저장소에서 `rev-list --objects`의 시간, revision이 많은 설치.
- 실제 git이 만든 partial clone이나 shallow clone을 설정 directory에 넣어 본 것(단위 test는 그 표지 파일과 config를 직접 만든다).
- Compose로 띄운 설치(P1-006)에서의 절차, 실제 운영 role의 승인과 생성, 운영자 login을 켜고 끄는 것을 운영 cluster에서 해 본 것.
- a219ca7에 대한 같은 reviewer들의 재리뷰(6차 리뷰 뒤 c08de7c의 재리뷰는 위에 적었다. 6차 리뷰 L24: 앞의 이 줄은 a927392의 재리뷰를 기다린다고 했으나 그 결과는 위에 있다).
- 넷째 리뷰 뒤: Linux·CI(push 전), 실제 운영자 shell에서의 `PGOPTIONS`·`restore-errors.txt` 절차(훈련은 container 안의 `sh`로 돌린다), 실패한 COPY가 행을 인용하는 경우(훈련이 만드는 실패는 role이 없는 것 하나다), store가 만들다 죽은 임시 저장소가 있는 설정 directory의 봉인.

## Linux에서의 훈련 (2026-12-22, main `5d13406`을 합친 뒤)

- 사용자의 승인 지시(`context/audits/2026-12-22_OWNER_INSTRUCTION_9.md` 4절)가 `make restore-test`를 따로 돌려 기록하라고 했다. commit `6dd8947`이 CI에 job `linux amd64 (restore)`를 더했고 GitHub Actions run 50988316166에서 job 여섯이 모두 성공했다(GitHub-hosted, `ubuntu-24.04`·`macos-15`).
- 그 job의 `make restore-test` 출력: [`ci_restore_job_50988316166.txt`](ci_restore_job_50988316166.txt). `--- PASS: TestBackupRestore (31.72s)`, `ok … internal/configrepo 31.728s`. 같은 run의 통합 test job에서 `internal/configrepo`는 163.480초, 통합 test job 전체는 4분 42초였다.
- 독립 리뷰 둘(Codex CLI, 새 문맥의 Claude reviewer)이 그 job을 medium으로 냈다(M1: workflow 변경은 명시 승인 대상인데 승인은 ADR-026의 1–10이다). 다음 commit이 job을 뺐다: `.github/workflows/ci.yml`은 main의 것과 byte까지 같다(`git diff origin/main -- .github/workflows/` 출력 없음). 따라서 위 출력은 한 번 돌린 기록이고, 뒤의 commit에서는 `TestBackupRestore`가 통합 test job 안에서만 돈다.
- 돌리지 않은 것: local의 `make test-integration`과 `make restore-test`(이 merge에서 제품 code가 바뀌지 않았다: `git diff 03ac4e3 f94965e`와 `git diff 5d13406 HEAD`의 code 부분이 같다). rootless Docker, 다른 file system.

## 첫 구현 605fe48의 provider 확인 (2026-12-28)

확인한 날 2026-12-28, 확인한 쪽 조정 agent(Claude Code), provider **Codex**. 작업 기록과 대조했다. 기존 기록("Codex의 구현")과 같다. 소유자 결정 33 ■ 5([원문](../../audits/2026-12-28_OWNER_DECISION_33.md))에 따라 그 밖의 것은 적지 않는다.
