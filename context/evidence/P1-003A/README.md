# P1-003A 증거

- Task: P1-003A Worker가 revision을 받아 원자적으로 적용 · 결정: [ADR-015](../../../docs/adr/ADR-015.md) (2026-12-20 승인, PR #15 merge `61091c6`) · 날짜: 2026-12-20
- 환경: macOS arm64, Go 1.27.5, PostgreSQL 18.7 (digest 고정 container), git 2.56.1, gitleaks 8.30.1, buf 1.76.0, oasdiff v1.46.0. Linux 실행은 Debian 13 container(arm64, uid 1000, git 2.47.3).
- 모든 검증은 구현한 같은 세션이 했다. **독립 검증이 아니다.** reviewer agent도 이 세션이 띄운 것이다.
- 이 directory의 출력에는 passphrase, 세션 cookie, private key, DB password, 등록 code가 없다. smoke 출력은 UUID를 가렸다. smoke script는 시험용 passphrase가 들어 있어 저장소에 넣지 않았다(아래에 단계를 적었다).
- Worker가 파일을 쓰는 모든 test와 smoke는 임시 directory에서 했다. 실제 홈 directory와 실제 Keychain은 건드리지 않았다(smoke의 Worker key는 `--key-storage file`).

## 수용 기준과 증거
| 기준 | 증명한 테스트 | 계층 |
|---|---|---|
| 서명·manifest·hash가 맞는 revision만 적용 | `TestRefusesWhatIsNotSigned`(15개 사례: 서명 한 bit, 다른 key, 모르는 key id, 다른 tenant·scope·revision·seq·parent·commit·manifest hash·policy로 서명한 것, 형식이 틀린 필드), `TestRefusesToGoBack`(옛 head, 같은 순번의 다른 revision), `TestTheAppliedRevisionShownWithAnotherCommit`, `TestRefusesAManifestThatIsNotTheSignedOne`, `TestRefusesContentThatBreaksTheRules`(15개 사례: link, 실행 파일, submodule, `..`, 숨김 이름, 대소문자만 다른 이름, manifest 없음·불일치·hash 틀림, 큰 파일), `TestRefusesAPackThatIsNotTheRevision`(8개 사례), `TestAPackMustHoldTheRevisionWhole`, `TestRefusesObjectsGitCallsBroken`, `TestRefusesAPolicyVersionItDoesNotKnow`. 거부하면 파일은 그대로이고 사유 code가 보고된다. smoke 8번: DB에서 head의 commit을 바꾸자 따르던 Worker 둘은 `revision.replaced`, 새 Worker는 `signature.invalid`로 거부하고 파일은 그대로 | Worker(실제 git, 실제 파일), binary + DB |
| 적용 실패 시 이전 revision 복구 | `TestAFailedApplicationRestoresThePreviousRevision`(9개 지점에서 실패시켜도 directory는 이전 revision 그대로, journal 없음, 다음 주기에 다시 받지 않고 적용), `TestAnApplicationThatWasCutOffIsUndone`(process가 죽은 것처럼 panic → 새 Syncer가 journal로 되돌림), `TestStoppingInTheMiddleUndoesTheApplication`, `TestAFileThatIsNotWhatWasSentIsTakenBack`, `TestUndoingLeavesWhatWasChangedSince`, `TestUndoingPutsBackOnlyWhatTheRecordSays`, `TestTheWorkersRepository`(저장소를 잃어도 다시 받아 되돌린다). smoke 7번: kill -9한 Worker가 다시 떠서 따라잡는다 | Worker, binary |
| traversal·symlink 거부 | `TestNothingIsDoneThroughALink`(파일 자리의 link, directory 자리의 link(밖으로·안으로), scope directory가 link, `.aeos-tmp`가 link, 적용 뒤에 놓인 link), `TestUndoingDoesNotGoThroughALinkedStagingDirectory`, `TestADirectoryWhereAFileGoes`, `TestScopesThatAreNotFollowed`(`../../escape`인 scope id), `TestNewRequiresItsDirectories`(sync directory가 link, state directory와 겹침), `TestRefusesContentThatBreaksTheRules`의 경로 사례. smoke 6번: link 뒤의 파일은 그대로, link도 그대로, "다름" 1 | Worker(`os.Root`), binary |
| 사람이 고친 파일은 덮어쓰지 않음 | `TestLeavesWhatWasChangedHere`(고친 파일, 플랫폼이 넣지 않은 파일, 고친 뒤 revision에서 빠진 파일), `TestAFileChangedDuringTheApplicationIsLeft`(적용하는 순간에 바뀐 파일), `TestAFileThatCannotBeReadIsLeft`, `TestRunFollowsConfiguration`(한 PC에서 고친 파일은 그 PC에만 남고 한 Worker만 "다름"을 보고). smoke 5번 | Worker, gateway + Worker(실제 mTLS), binary |
| 두 Worker가 같은 revision을 보고 | `TestRunFollowsConfiguration`(실제 gateway에 자기 인증서로 붙은 Worker 둘이 각자 보고: 인증서 fingerprint로 구분해서 둘 다 확인), `TestAWorkerReportsWhereItStands`(DB 기록, 감사 기록, 바뀔 때만 감사), `TestListWorkersShowsConfiguration`·계약 test(`listWorkers`의 `config`). smoke 3·4·7·10번: 두 PC의 파일이 byte 단위로 같고 `listWorkers`에 같은 seq | gateway + Worker, service + DB, API, binary + DB |
| Worker는 주인의 권한으로만 읽고, 상태는 인증서가 있어야 쓴다 (ADR-015 결정 2·7) | `TestConfigCallsAreAuthenticated`(인증서 없음·모르는 CA·폐기·다른 scope), `TestAWorkerReadsAsItsOwner`(남의 개인 scope, 다른 scope의 commit, revision이 아닌 commit, 읽기를 금지한 정책, 떠난 구성원), `TestAStateNeedsTheWorkersCertificate`, `TestStatePoliciesOneByOne`(migration 00007의 조건을 하나씩: insert 6, update 6, select 5), `TestRunStopsFollowingWhenRevoked`. smoke 9·10번 | gateway, service + DB, DB(SQL), binary |
| gateway가 쥐는 양에 상한 (리뷰에서 나온 것) | `TestFetchConfigHoldsFewPacksAndNotForLong`(받지 않는 Worker 넷이 자리를 차지: 같은 인증서의 두 번째는 거부, 다섯째는 pack을 만들지 않고 기다림, 시한 뒤 넷은 끊기고 다섯째는 천천히 받아도 다 받음), `TestConfigCallsAreLimited`, `TestConfigWindowPasses` | gateway(실제 HTTP/2) |

## 실행한 명령과 결과
제품 code의 최종 commit은 `f4606be`이고, 그 뒤의 두 commit(`f9ab284`, `5ffce5a`)은 test만 더했다. 그 뒤로는 문서만 바뀌었다.

| 명령 | 결과 | 출력 |
|---|---|---|
| `mise exec -- make check` | exit 0. validator `22 NOT_RUN, 7 PARTIAL, 1 PASSED`, buf format·lint·build, 생성 code 최신, vacuum, 계약 test | [make_check_local.txt](make_check_local.txt) |
| `mise exec -- make test-integration` | exit 0 (PostgreSQL 18.7 container, migration 00007 포함) | [test_integration_local.txt](test_integration_local.txt) |
| 같은 통합 test를 `TZ=Asia/Seoul`, `-race`로 (`configrepo`, `gateway`, `worker/...`, `controlplane`, `configspec`, `cmd/...`) | exit 0, race 없음 | [race_integration_local.txt](race_integration_local.txt) |
| `mise exec -- make contract-breaking` | exit 0 (buf breaking, oasdiff: 깨는 변경 없음) | [contract_breaking_local.txt](contract_breaking_local.txt) |
| 변형 검사 (DB 없이) | 62개 중 61개 검출, 1개 미검출(아래) | [mutation_check.txt](mutation_check.txt) |
| 변형 검사 (PostgreSQL) | 25개 모두 검출. 실행 뒤 바뀐 채 남은 소스 파일 0개 | 같은 파일 |
| 실제 binary smoke (Control Plane 1, Worker 3, PostgreSQL) | 통과: 기다린 조건이 모두 시한 안에 찼다 | [smoke_local.txt](smoke_local.txt) |
| Linux container에서 test binary | 10개 묶음 모두 exit 0 | [linux_container.txt](linux_container.txt) |
| `gitleaks git`(이 branch의 commit), `gitleaks dir context/evidence/P1-003A` | 0건 | 아래 "gitleaks" |
| PR #15의 CI run 50559208636 (commit `085e8dd`) | Linux amd64(`make check`, `make test-integration`, `make contract-breaking`), macOS arm64(`make go-check`) 모두 success | GitHub Actions |
| `go list -deps ./cmd/worker` | Worker binary에 DB driver와 `internal/tenant`가 들어가지 않는다 | - |

`make check`·`make test-integration`·`-race`·변형 검사·Linux 실행은 test를 모두 더한 최종 소스(`5ffce5a`)에서 돌린 출력이다. smoke는 `f4606be`에서 만든 binary로 돌렸다(그 뒤 제품 code는 바뀌지 않았다).

### 구현하면서 찾은 것
- **test가 찾은 결함**: `FetchConfig`가 대문자 16진수 commit id를 받았다(`gitexec.IsObjectID`로 바꿨다).
- **smoke script를 쓰다가 찾은 설계 빈틈**: 적용한 revision과 id는 같고 commit만 다른 head를 Worker가 아예 보지 않았다(거부 보고도 없었다). 이제 `revision.replaced`로 거부하고 보고한다. 거부를 revision id만으로 영원히 기억하던 것도 "판단의 근거 전부"로 기억하고 1시간 뒤 다시 보도록 바꿨다.
- 스스로 고친 것: 거부한 revision의 pack을 지우지 않던 것, `listWorkers`가 tenant의 모든 Worker의 상태를 읽던 것(그 page의 Worker만), sync directory와 state directory가 겹칠 수 있던 것.

### reviewer agent가 낸 결함과 처리
같은 세션이 띄운 agent가 `879f753..aa3d8f9`를 읽고 재현 test를 써서 냈다. **독립 리뷰가 아니다.**

| # | 심각도 | 결함 | 처리 |
|---|---|---|---|
| 1 | high | 받지 않는 `FetchConfig` 30개로 gateway가 582 MiB를 쥐었다(재현) | 고쳤다: pack은 동시에 4개·인증서 하나에 1개, 설정 호출에 2분 시한. gRPC를 `net/http`로 받는 구조에서는 handler가 끝나도 막힌 write가 풀리지 않아서, 시한은 HTTP/2 stream의 write deadline으로 걸었다 |
| 2 | medium | 준비해 둔 파일이 바뀌거나 두 process가 같이 적용하면 서명되지 않은 내용이 자리에 남고 "사람이 고친 파일"로 세어졌다 | 고쳤다: 놓기 직전에 준비한 파일을 다시 보고, 놓은 뒤 다르게 읽히면 되돌린다. state directory에 process lock. 한 sync directory를 두 Worker가 쓰는 것은 한계 7번 |
| 3 | medium | Worker가 이미 가진 객체를 뺀 pack을 받아 적용한 뒤 옛 pack을 지워, 적용한 revision을 다시 읽지 못했다 | 고쳤다: revision 전체가 그 pack에 있어야 한다(`pack.incomplete`) |
| 4 | medium | Worker의 저장소에 쓸 수 없을 때(권한, disk) `pack.invalid`로 거부하고 기억했다 | 고쳤다: git이 끝까지 돌지 못했거나 저장소에 쓸 수 없으면 `apply.failed`(기억하지 않음). 나머지는 한계 11번 |
| 5 | medium | 거부를 revision id만으로 영원히 기억했다 | 고쳤다(위). key도 근거에 넣었다: key가 빠졌다 돌아오면 바로 다시 판단한다 |
| 6 | medium/low | 되돌릴 때 `.aeos-tmp`가 scope 안의 directory를 가리키는 link이면 그 directory의 `undo` 파일을 지웠다 | 고쳤다: link는 link만 지운다 |
| 7 | low/medium | revision이 오기 전부터 있던 파일도 내용이 같으면 플랫폼의 파일이 되어 뒤에 바뀌거나 지워진다 | 설계대로다(내용으로 판단). ADR-015 결정 5와 `--sync-dir` 도움말을 그렇게 고쳐 썼다. 한계 9번 |
| 8 | low/medium | 읽을 수 없는 파일 하나가 scope 전체를 막고 보고도 없었다 | 고쳤다: 그 파일은 "다름", 나머지는 적용 |
| 9 | low | journal이나 장부를 고쳐 쓰면 scope 안의 파일을 지우게 할 수 있다(state directory에 쓸 수 있어야 한다) | 고치지 않았다. 한계 10번 |
| 10 | low | scope의 종류가 서명에 없다 | 고치지 않았다(ADR-014의 서명 형식을 바꾸는 일). 한계 6번, threat model 열린 위험 29번, P1-003B |
| 11 | low | 사용자가 만든 빈 directory가 지워진다 | 고치지 않았다. 한계 9번 |
| 12 | low | 되돌리는 중의 fetch와 gateway 호출에 시한이 없어 Worker가 끝나지 못했다 | 고쳤다: 호출 30초·받기 3분, 되돌릴 때 아무도 기다리지 않는 fetch는 기다리지 않는다 |
| 13 | low | SQL로 자기 Worker의 상태를 쓸 수 있다, 번갈아 보고하면 감사 기록이 쌓인다, 사유 code가 자유 text다, owner가 감사 기록에서 구성원 개인 scope의 적용을 본다, 호출 기록 표를 호출마다 훑는다, 한 Worker가 pack 자리 넷을 다 차지한다 | 뒤의 둘은 고쳤다. 나머지는 한계 13·14번 |
| 14 | - | 말하는 것보다 덜 확인하는 test 5개 | 넷을 고쳤다(읽기 실패의 실제 경우, 안쪽을 가리키는 link, 인증서 없이 SQL로 쓰는 경우, Worker별 보고 확인). `TestConfigWindowPasses`는 주석을 실제 보장에 맞췄다 |

reviewer가 보지 못했다고 적은 것: 적대적인 revision이 `pack-objects`로 하여금 Worker의 pack 검사 한도(64 MiB)를 넘는 delta를 만들게 할 수 있는지, 실제 두 process, Windows, OpenAPI·계약 변경, `cmd/worker` test.

### 변형 검사가 찾은 테스트 공백
처음 실행에서 DB 없는 변형 62개 중 7개가 살아남았고(6개는 변형이 build되지 않았다), DB 변형 23개 중 2개가 살아남았다(4개는 build되지 않았다). test를 더해 메웠다:
- 시계가 뒤로 간 경우의 거부 기억 → `TestARefusalIsOfWhatTheHeadSaid`에 사례 추가.
- 멈추라는 신호로 적용이 끊겼을 때 되돌리는 것 → `TestStoppingInTheMiddleUndoesTheApplication`.
- 되돌려 쓰는 내용을 장부의 hash와 대조하는 것 → `TestUndoingPutsBackOnlyWhatTheRecordSays`.
- 놓기 직전에 준비한 파일을 다시 보는 것(틀린 내용이 자리에 놓인 적이 없어야 한다) → `TestAFileThatIsNotWhatWasSentIsTakenBack`에 확인 추가.
- git에 객체 검사를 시키는 것(`--fsck-objects`) → `TestRefusesObjectsGitCallsBroken`.
- 자리를 기다린 호출의 시한 → `TestFetchConfigHoldsFewPacksAndNotForLong`(천천히 받는 Worker).
- 요청한 Worker의 상태만 읽는 것 → `TestStatePoliciesOneByOne`에 확인 추가.
- 역할 확인(지금 정책에서는 모든 역할이 설정을 읽을 수 있어 test가 없었다) → `TestAWorkerReadsAsItsOwner`에 읽기를 금지한 정책.

최종 소스에서 다시 돌린 결과: DB 없는 변형 62개 중 61개, DB 변형 25개 모두를 test가 검출한다. **검출하지 못하는 하나**: "준비한 파일을 쓰고 나서 다시 읽어 보는 것"을 뺀 변형. 준비한 파일은 놓기 직전에 한 번 더 확인하고 놓은 뒤에도 읽어 확인하므로, 이 확인을 빼도 틀린 내용이 자리에 남지 않는다(더 일찍 알아채는 것만 잃는다). code는 그대로 두었고 이 확인만을 고정하는 test는 없다.

### 실제 binary smoke에서 본 것
`bin/controlplane`과 `bin/aeos-worker`(이 branch에서 build), PostgreSQL 18.7 container, 임시 directory. Worker는 각자 state directory와 sync directory를 가진다.
1. migration(schema version 7), CA·gateway 인증서·서명 key 생성, `serve`.
2. 구성원 하나가 Worker 둘(pc1, pc2)을 등록하고 `run --sync-dir`로 띄운다.
3. 개인 scope와 공용 scope에 revision 1을 게시 → 두 PC가 한 주기 안에 받아 적용. 파일이 byte 단위로 같다. manifest는 directory에 쓰이지 않고 `.aeos-tmp`도 남지 않는다. `listWorkers`에 둘 다 `user: seq 1, tenant: seq 1`.
4. revision 2(파일 하나 바꿈, 하나 지움, 하나 더함) → 두 PC가 같다. 지워진 파일과 빈 directory가 없어졌다.
5. pc1에서 파일 하나를 고치고 자기 파일 하나를 더한다 → `drift=1` 보고. revision 3이 고친 파일과 다른 파일을 바꾼다 → pc2는 둘 다 받고, pc1은 다른 파일만 받고 고친 파일은 그대로다. pc1의 자기 파일은 그대로이고 pc2에는 없다. `aeos-worker status`(연결 없이)가 `revision 3 (3 files), 1 changed here and left alone`을 보여 준다. 고친 파일을 지우면 revision의 내용으로 다시 쓰이고 `drift`가 0이 된다.
6. pc1에서 파일 자리에 밖을 가리키는 symlink를 둔다. revision 4가 그 경로에 파일을 넣는다 → pc2는 받고, pc1은 link도 link 뒤의 파일도 그대로 두고 `drift=1`.
7. pc2를 `kill -9`하고 revision 5·6을 게시한다 → pc1은 6까지 간다. pc2를 다시 띄우면 한 번의 적용으로 6이 된다(5는 받지 않는다). 두 PC의 sync directory 전체가 같다.
8. DB superuser로 revision 6 행의 `git_commit`을 바꾼다(서명은 그대로) → pc1·pc2는 `seq 6 refused=revision.replaced`를 보고하고 파일은 그대로다. 새로 등록한 pc3는 개인 scope를 `signature.invalid`로 거부해 아무것도 쓰지 않고, 건드리지 않은 공용 scope는 적용한다. 행을 되돌리면 pc1·pc2는 다시 `applied`.
9. pc2를 폐기 → process가 11초 안에 끝난다(exit 1). revision 7은 pc1만 받는다. pc2를 다시 띄워도 받지 못한다.
10. 기록: 감사 `config.applied` 16건·`config.apply_failed` 3건(Worker·scope·revision id와 사유 code만), 상태 6행. aeos_app의 SQL로: 제시하지 않은 인증서로 INSERT는 row security가 거부, UPDATE는 0행(출력 없음), DELETE는 권한 없음, scope 없이 SELECT는 0행. Worker log에 sync directory의 파일 내용·경로 0건, 모든 log에 private key·cookie·passphrase 0건. Control Plane log의 ERROR 0건.

수렴에 걸린 시간은 대부분 한 주기(15초 ±20%) 안이다.

### Linux container
Debian 13(arm64), git 2.47.3, uid 1000. macOS에서 `GOOS=linux`로 만든 test binary를 돌렸다: `configsync` 3회, `worker`(실제 gateway에 Worker 둘) 3회, `gateway` 3회, `cmd/worker` 3회, `configspec` 3회, `controlplane` 5회, `configrepo` 통합 중 Worker 부분 3회·전체 1회, `tenant` 통합 1회, `controlplane` 통합 1회. 모두 exit 0. 권한을 쓰는 test(`chmod`)도 uid 1000이라 건너뛰지 않고 돌았다. Linux에서 실제 binary smoke는 하지 않았다.

### gitleaks
- `gitleaks git --log-opts="879f753..HEAD"`: 이 branch의 commit에서 0건.
- `gitleaks dir context/evidence/P1-003A`: 0건.
- `gitleaks dir .`(working directory 전체)은 12건을 낸다. 8건은 build 산출물 `web/.next/`(git이 무시한다), 4건은 이전 task의 test 파일에 있는 시험용 상수다(`internal/controlplane/auth_test.go`의 가짜 세션 token 둘, `tenants_test.go`의 idempotency key, `internal/tenant/service_integration_test.go`의 key 사례). 이 branch가 바꾼 파일이 아니고 실제 비밀이 아니다. 이번 task에서는 건드리지 않았다.

## 하지 않은 것
- **독립 리뷰.** reviewer agent는 같은 세션의 것이다.
- **실제 두 PC.** smoke는 한 PC에서 directory를 나눈 Worker 셋이다. 두 번째 macOS PC에서의 실행은 사용자가 해야 한다.
- 실제 Keychain(물어보기 전에는 건드리지 않는다), 실제 홈 directory, 실제 Runtime 설정.
- Linux host에서의 실제 binary smoke, Windows.
- 같은 state directory를 쓰는 실제 두 process(lock은 한 process 안의 두 handle로 시험했다).
- migration 00007을 되돌린 schema에 새 binary를 띄우는 것(runbook에 "읽은 것"이라고 적었다).
- 큰 revision(16 MiB 가까이)을 느린 link로 받는 것, Worker 수십 대가 한꺼번에 받는 것.
- 적대적인 revision이 서버의 `pack-objects`로 하여금 Worker의 pack 검사 한도를 넘는 pack을 만들게 할 수 있는지.
