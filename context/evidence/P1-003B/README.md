# P1-003B 증거

- Task: P1-003B Worker가 PC의 변경을 올리기, 충돌, tombstone · 결정: [ADR-016](../../../docs/adr/ADR-016.md) (2026-12-20 승인, PR #16 merge `464bedd`) · 날짜: 2026-12-20
- 환경: macOS arm64(APFS, 대소문자를 구분하지 않는다), Go 1.27.5, PostgreSQL 18.7 (digest 고정 container), git 2.56.1, gitleaks 8.30.1, buf 1.76.0, oasdiff v1.46.0. Linux 실행은 Debian 13 container(arm64, uid 1000, git 2.47.3, 대소문자를 구분하는 file system).
- 모든 검증은 구현한 같은 세션이 했다. **독립 검증이 아니다.** reviewer agent도 이 세션이 띄운 것이다.
- 이 directory의 출력에는 passphrase, 세션 cookie, private key, DB password, 등록 code, 시험용 token이 없다. smoke 출력은 UUID·hash·시각·port를 가렸다. smoke script와 변형 검사 script는 저장소에 넣지 않았다(smoke script에는 시험용 passphrase가 있다. 단계는 아래에 적었다).
- Worker가 파일을 쓰는 모든 test와 smoke는 임시 directory에서 했다. 실제 홈 directory와 실제 Keychain은 건드리지 않았다(smoke의 Worker key는 `--key-storage file`).

## 수용 기준과 증거
수용 기준(ACTIVE_TASKS): "두 Worker 변경 순서 역전, offline 재접속, 같은 파일 충돌 표시, 삭제 tombstone 유지. 개인 scope는 충돌이 없으면 자동 게시, 공용 scope는 Worker가 게시하지 않음".

| 기준 | 증명한 테스트 | 계층 |
|---|---|---|
| PC에서 고치고 만들고 지운 것이 다른 PC에 이른다 (개인 scope 자동 게시) | `TestPublishesWhatWasChangedHere`, `TestPublishesTheFirstRevision`, `TestWaitsUntilTheChangesAreStill`(두 look 동안 같을 때만), `TestAFileThatChangesWhileItIsRead`, `TestRunPublishesWhatWasChanged`(실제 gateway, 실제 mTLS, Worker 둘), `TestAWorkerPublishesToItsOwnersOwnScope`(DB: 주인의 이름, Worker id, 감사 기록, 같은 commit을 두 Worker가 보냈을 때). smoke 4번 | Worker, gateway + Worker, service + DB, binary |
| 두 Worker의 변경 순서 역전 | `TestTwoPCsChangeDifferentFiles`, `TestAPublicationOnAnOldHeadIsSentAgain`(`parent_mismatch` 뒤 새 head 위에 다시), `TestAScopeThatMovesDoesNotKeepAPCFromPublishing`. smoke 5번(두 PC가 같은 순간에 다른 파일을 고친다: revision 둘, 둘 다 남는다) | Worker, binary |
| offline 재접속 | `TestTheSameFileChangedInTwoPlacesIsMerged`(다른 줄: 합쳐서 올린다), `TestAMergeIsUndoneWithTheApplication`(적용이 실패하면 합치기 전으로), `TestAMergeThatBreaksTheRulesIsAConflict`, `TestAnAnswerThatDidNotArrive`, `TestAnAnswerThatDidNotArriveAndAnotherPCWentOn`. smoke 6번(Worker를 멈춘 동안 두 PC가 한 파일의 다른 줄을 고친다 → 돌아오면 두 줄이 다 든 revision) | Worker, binary |
| 같은 파일 충돌 표시 | `TestTheSameLinesChangedOnTwoPCsConflict`(파일은 그대로, 장부와 보고에 경로와 세 hash, 다른 파일은 계속 동기화), `TestAConflictIsResolved`(`--mine`, `--theirs`, 저절로), `TestAConflictFollowsTheRevision`, `TestTheSameNewFileOnTwoPCs`, `TestTheCommandsAndTheWorker`, `TestTheCommandsDoNothingThroughALink`, `TestAWorkerReportsItsChanges`(DB: 수와 충돌 목록의 검증 11가지, 감사는 시작과 끝만), `TestListWorkersShowsConfiguration`·계약 test(OpenAPI 0.9.0 `WorkerConfigConflict`). smoke 7번(`listWorkers`·`config status`·`config diff`에 보이고, `resolve --mine`은 게시되고 `--theirs`는 받는다) | Worker, service + DB, API, binary |
| 삭제 tombstone 유지 | `TestPublishesWhatWasChangedHere`(삭제가 게시된다), `TestRemovedOnOnePCAndChangedOnAnother`(지움 대 고침은 충돌), `TestALostRecordNeitherRemovesNorBringsBack`·`TestFilesThatWereThereBeforeAreHeld`·`TestWhatIsHeldIsTheFileThatWasThere`(장부 없이 본 파일은 보류: 지운 파일이 되살아나지 않는다), `TestARecordOfTheVersionBefore`. smoke 8번(장부를 잃고 지운 파일을 backup에서 되돌린 PC: 45초 뒤에도 게시되지 않는다, `config add` 뒤에야 게시) | Worker, binary |
| **없는 파일은 거기 놓인 적이 있을 때만 "지운 파일"이다** (리뷰에서 나온 것, ADR-016 결정 11) | `TestADirectoryThatIsNotTheOneOfTheRecord`(다른 `--sync-dir`, 새로 만든 directory, 잠깐 비어 있던 directory, 다른 내용이 든 directory, 처음 볼 때 비어 있던 directory, link인 표식, 쓰기가 실패하는 동안), `TestAFileRenamedToAnotherSpelling`(revision이 대소문자만 바꾼 이름: 파일·directory·되돌리기·고친 파일, 이 PC에서 바꾼 이름), `TestARevisionMakesAFileADirectory`(파일↔directory, 적용 실패, 사용자의 파일이 든 directory), `TestADirectoryUnderAnotherSpelling`(다른 철자의 directory를 거쳐 쓰지 않는다: macOS에서 돈다). smoke 11번 | Worker, binary |
| 공용 scope는 Worker가 게시하지 않는다 | `TestTheSharedScopeIsNotPublished`, `TestAWorkerPublishesToItsOwnersOwnScope`(공용 scope·남의 scope는 `Forbidden`/`NotFound`), `TestAWorkersPublicationNeedsItsCertificate`(migration 00008의 RESTRICTIVE 정책을 SQL로: 인증서 없음·폐기된 인증서·다른 Worker의 인증서·남의 Worker·공용 scope), `TestPublishConfig`·`TestOnePublicationAtATime`(gateway). smoke 9번(공용 scope의 seq 그대로, Worker 이름이 붙은 revision 0개) | Worker, service + DB, DB(SQL), gateway, binary |
| 올릴 수 없는 파일은 그 파일만 빠진다 (ADR-016 결정 3) | `TestFilesThatCannotBePublishedAreLeftOut`, `TestAFileTheControlPlaneRefuses`(서버가 짚은 파일만), `TestChangesRefusedAsAWhole`, `TestMoreFilesThanARevisionHolds`, `TestMoreContentThanARevisionHolds`, `TestChangesTooLargeToSend`, `TestANewFileInTheWayOfAFileOfTheRevision`, `TestCollisions`, `TestConfigSourcePublish`, `TestReceiveRefuses`(긴 경로도 그대로 답한다). smoke 10번(비밀·숨김 이름·기기 경로·binary 넷이 빠지고 나머지는 간다. token은 서버 저장소·log·감사 기록·상태 어디에도 없다) | Worker, service, binary |
| 서명 text v2: scope의 종류 (ADR-016 결정 10) | `TestRecordBytes`·`TestVerifyAndKeyID`(`internal/configspec`), `TestRecordText`, `TestRefusesWhatIsNotSigned`의 두 사례(다른 종류로 서명, 종류 없는 옛 text), `TestAScopeShownAsAnotherKind`, 통합 test의 `Verify(KindTenant, …)`. smoke 13번(새 PC가 v2 서명을 검증하고 따른다) | 규칙, Worker, service + DB, binary |

## 실행한 명령과 결과
제품 code의 최종 commit은 `466e5f3`이다(두 번째와 세 번째 리뷰의 결함을 고친 것). 그 뒤의 commit은 문서와 이 기록만 바꾼다. 아래의 출력은 모두 그 소스에서 돌린 것이다. 예외는 PostgreSQL 쪽 변형 검사다: `39f0c46`에서 돌렸고, 그 뒤 바뀐 제품 code는 `internal/worker/configsync`뿐이어서(그 검사가 바꾸는 `internal/configrepo`·`internal/gateway`·migration은 그대로다) 다시 돌리지 않았다.

| 명령 | 결과 | 출력 |
|---|---|---|
| `mise exec -- make check` | **첫 실행은 exit 2**(test 하나가 시한을 넘김: 아래 "최종 검증에서 찾은 것"). test를 고친 뒤 exit 0. validator: 22 NOT_RUN, 7 PARTIAL, 1 PASSED. 출력의 `(cached)`는 같은 소스로 바로 앞에 돌린 결과다(그 뒤 바뀐 `internal/worker`와 `internal/worker/configsync`는 새로 돌았다) | [make_check_local.txt](make_check_local.txt) |
| `mise exec -- make test-integration` | exit 0 (package 16개, PostgreSQL 18.7 container) | [test_integration_local.txt](test_integration_local.txt) |
| 같은 통합 test를 `TZ=Asia/Seoul`, `-race`로 (`configrepo`, `gateway`, `worker/...`, `controlplane`, `configspec`, `cmd/...`, `api`, `db/migrations`) | exit 0 (package 10개), race 없음 | [race_integration_local.txt](race_integration_local.txt) |
| `mise exec -- make contract-breaking` | exit 0 (`buf breaking` 통과, oasdiff "No breaking changes": `origin/main` 대비) | [contract_breaking_local.txt](contract_breaking_local.txt) |
| 변형 검사 (DB 없이) | 95개 중 93개 검출(둘은 변형의 text가 고치기 전 code의 것이어서 고쳐 다시 돌렸다: 출력의 끝). 실행 뒤 바뀐 채 남은 소스 파일 0개 | [mutation_check.txt](mutation_check.txt) |
| 변형 검사 (PostgreSQL) | 30개 모두 검출 (migration 00008의 SQL 변형 10개 포함). 실행 뒤 바뀐 채 남은 소스 파일 0개 | [mutation_check_db.txt](mutation_check_db.txt) |
| 실제 binary smoke (Control Plane 1, Worker 3, PostgreSQL) | exit 0: 기다린 조건이 모두 시한 안에 찼다 | [smoke_local.txt](smoke_local.txt) |
| Linux container에서 test binary | 12개 묶음 모두 exit 0 | [linux_container.txt](linux_container.txt) |
| `gitleaks git`(이 branch의 commit), `gitleaks dir context/evidence/P1-003B` | 0건 | 아래 "gitleaks" |
| PR #16의 CI | 첫 run 50592570367(`84fdf8c`): **Linux job 실패**, macOS job success. run 50592845369(`b3e1556`): 둘 다 success (Linux: `make check`, `make test-integration`, `make contract-breaking`. macOS: `make go-check`) | 아래 "CI에서 찾은 것" |
| `go list -deps ./cmd/worker` | Worker binary에 DB driver와 `internal/tenant`가 들어가지 않는다 | - |

### reviewer agent가 낸 결함과 처리
같은 세션이 띄운 agent가 `61091c6..b7927ca`를 읽고 냈다(test는 돌리지 않고 code를 읽었다). **독립 리뷰가 아니다.**

| # | 심각도 | 결함 | 처리 |
|---|---|---|---|
| 1 | high | 장부가 어느 directory의 것인지 확인하지 않았다: 다른 `--sync-dir`(상대 경로 포함), mount되지 않은 volume, 새로 만든 directory를 보면 revision의 모든 파일을 "지운 파일"로 게시해 주인의 모든 PC에서 지웠다. 처음 볼 때 비어 있던 directory에 나중에 나타난 파일은 보류 없이 게시되었다 | 고쳤다: directory의 표식 `.aeos-dir`와 장부의 `dir`(ADR-016 결정 11). 표식이 다르면 없는 파일은 써 넣을 파일이고, 다른 내용은 충돌, 나머지는 보류다. 명령도 표식을 확인한다 |
| 2 | high | 대소문자를 구분하지 않는 file system(macOS 기본)에서 revision이 이름의 대소문자만 바꾸면(`Foo.txt` → `foo.txt`) Worker가 하나뿐인 파일을 지우고, 다음 look에 그 삭제를 게시했다 | 고쳤다: 다른 철자로 있는 파일은 그 경로의 파일이 아니다(directory의 실제 이름을 읽는다). 놓지 못한 파일은 `unplaced`로 적고 같은 look에서 써 넣는다. macOS에서 재현 test가 이 경로를 실제로 돈다 |
| 3 | high | revision이 파일을 directory로(또는 반대로) 바꾸면 새 파일이 놓이지 않은 채 장부에 올라가, 다음 look에 삭제로 게시되었다 | 고쳤다: 2번과 같은 장치(`unplaced`). 사용자의 파일이 그 자리를 막고 있으면 치울 때까지 "동기화 안 됨"이고, 치우면 써 넣는다(삭제가 아니다) |
| 4 | medium | 새 파일이 revision의 다른 파일과 한 revision에 들어갈 수 없을 때(대소문자만 다른 이름, 파일과 같은 이름의 directory) 서버가 짚는 것이 revision의 파일이면 새 파일이 빠지지 않고 제안 전체가 1시간씩 거부되었다. 파일과 같은 이름의 directory가 한 tree에 들어간 commit도 만들어졌다 | 고쳤다: Worker가 미리 새 쪽을 뺀다(`collisions`). PC에서 파일을 같은 이름의 directory로 한 번에 바꾸는 것은 여전히 올라가지 않는다(ADR-016 한계 14번) |
| 5 | low | 올릴 내용을 memory에 쥐는 양에 한도가 없었다(16,000개 × 1 MiB까지). git이 만든 pack이 출력 한도를 넘거나 gateway가 "권한 없음"·"없음"으로 답하면 look마다 다시 만들어 보냈다 | 고쳤다: revision 전체 16 MiB를 Worker가 아는 만큼 세어 넘는 파일을 뺀다(`tree.too_large`). pack 한도는 `publish.too_large`, 권한·없음은 `publish.forbidden`으로 기억한다(1시간, 또는 변경이 달라질 때까지) |
| 6 | low | 서버가 거부에 싣는 경로를 200 byte에서 잘라, 그보다 긴 경로의 파일은 Worker가 찾지 못하고 제안 전체가 거부되었다 | 고쳤다: 경로 규칙이 허락하는 400 byte까지 그대로 싣는다 |
| 7 | low | 충돌의 "서버 것"이 옛 값으로 남을 수 있었다(파일 자리에 link가 있는 동안 revision이 바뀌면). 그 뒤 파일이 그 옛 내용이 되면 양쪽이 같은 충돌이 보고되어 서버가 그 scope의 보고를 계속 거절했다 | 고쳤다: 충돌의 양쪽은 look마다 "지금 파일"과 "지금 revision"이다. 같아지면 끝난다 |
| 8 | low | (a) 번갈아 게시하는 것을 막는 장치가 없다. (b) 다른 PC가 자주 올리면 head가 바뀔 때마다 기다림이 다시 시작되어 이 PC가 올리지 못했다. (c) head 없이 보이는 scope에 look마다 제안을 보냈다 | (b)(c)는 고쳤다. (a)는 고치지 않았다: ADR-016 한계 16번, threat model 열린 위험 38번(P2 adapter에서 정한다) |
| 9 | low | unix가 아닌 OS에서는 명령과 실행 중인 Worker 사이의 lock이 없다 | 고치지 않았다(Windows는 아직 지원 대상이 아니다). ADR-016 한계 17번 |

#### 두 번째 리뷰 (고친 code를 다시 읽힘)
위의 것을 고친 뒤(`b7927ca..39f0c46`) 같은 세션의 다른 agent에게 고친 code만 다시 읽혔다. **독립 리뷰가 아니다.** high 2건이 더 나왔고, 둘 다 이 PC(APFS)에서 test로 재현한 뒤 고쳤다.

| # | 심각도 | 결함 | 처리 |
|---|---|---|---|
| 10 | high | 표식이 다른 directory를 **head가 바뀐 것과 같은 look**에 보면, 장부의 revision에는 있었고 새 head에는 없는 파일(다른 PC가 지운 파일의 옛 사본)이 보류도 충돌도 아니게 되어 `config add` 없이 새 파일로 게시되었다: 지운 파일이 모든 PC에 되살아난다. P1-003A의 장부에서 올라오는 PC는 반드시 이 길을 지난다(서명 v2 때문에 head가 새로 게시되어야 한다) | 고쳤다: 그런 파일은 보류한다. `TestADirectoryThatIsNotTheOneOfTheRecord`의 "and the scope has moved on" |
| 11 | high | 대소문자를 구분하지 않는 file system에서 revision의 directory(`claude/`)와 철자만 다른 directory(`Claude/`)가 PC에 있으면, Worker가 revision의 파일을 그 directory를 거쳐 썼다. 다음 look에 그 파일은 "`claude/a.json`은 없고 `Claude/a.json`이라는 새 파일"로 보여 **삭제가 게시**되었다(아무도 지우지 않았다) | 고쳤다: 다른 철자의 directory를 거쳐서는 쓰지 않는다(놓지 못한 것으로 적는다). ADR-016 결정 6, 한계 15번. `TestADirectoryUnderAnotherSpelling` |
| 12 | low | `resolve --theirs`와 `diff`가 철자를 확인하지 않아, 다른 철자로 있는 사용자의 파일을 덮어쓸 수 있었다 | 고쳤다: 같은 확인을 한다 |
| 13 | low | 끝나지 않은 적용의 되돌리기가 표식 확인보다 먼저다: directory가 바뀌어 있으면 거기서 revision과 같은 내용인 파일이 한 번 치워졌다가 다시 써진다 | 고치지 않았다(잃는 것이 없다). ADR-016 한계 18번 |
| 14 | low | 표식을 읽다가 난 모든 오류를 "표식 없음"으로 보았다: 잠깐의 I/O 오류에 보류·충돌의 기억을 지운다(안전한 쪽이지만 기억을 잃는다) | 고쳤다: 없음·권한 없음만 "표식 없음"이고, 다른 오류는 그 look을 그만둔다. 이 오류 경로를 일으키는 test는 없다 |
| 15 | low | 대소문자를 구분하는 file system에서 새 파일 둘이 서로, 그리고 revision의 directory와 철자만 다르면(`A/b`, `a/B`, revision에 `a/…`) 둘 다 빠진다(하나는 올릴 수 있었다) | 고치지 않았다: 덜 올리는 쪽이고 `config status`에 이유가 보인다 |

고치면서 하나를 더 찾았다: directory 이름을 revision과 맞추면 그 안의 보류 파일이 "새 이름의 새 파일"이 되어 게시되었다. 보류는 바뀐 철자로 이어지게 했다(같은 test의 두 번째 사례).

#### 세 번째 리뷰 (두 번째를 고친 diff만)
`39f0c46..bcb1164`의 제품 code 150줄쯤을 같은 방식으로 읽혔다(그 뒤의 제품 변경은 아래 17번의 몇 줄뿐이다). **독립 리뷰가 아니다.** high·medium은 없었고 low 3건이다(셋 다 아무것도 게시하지 않는 쪽).

| # | 심각도 | 결함 | 처리 |
|---|---|---|---|
| 16 | low | directory의 철자를 바꾸고 그 안의 revision 파일을 지웠는데, 그 삭제가 게시되기 전에 새 head가 오면 삭제가 잊힌다(파일은 "놓지 못한 것"이 되고, directory 이름을 되돌리면 다시 써진다) | 고치지 않았다. ADR-016 한계 15번에 적었다 |
| 17 | low | 표식을 공용 scope의 directory에서도 읽었다(거기에는 표식이 없다): 그 이름의 파일이 I/O 오류를 내면 공용 scope를 따르지 못한다 | 고쳤다(`466e5f3`): 개인 scope에서만 읽는다 |
| 18 | low | directory의 철자를 바꾼 사이에 새 head가 그 안의 파일을 고치면, 이름을 되돌렸을 때 고치지 않은 파일이 충돌로 보인다(이번 diff 이전부터) | 고치지 않았다. 한계 15번에 적었다 |

reviewer가 결함이 없다고 적은 곳: 공용 scope와 `settle`, `recover`·`undo`, 철자 목록의 cache(쓰는 동안에는 쓰지 않는다), 없는 윗 directory, 대소문자를 구분하는 file system(`way`가 틀리게 답하지 않는다), 남은 쓰는 길(`merge`, `place`, `put`, `resolve --theirs`), 이름을 맞춘 뒤의 써 넣기, 보류로 넘긴 파일, `EqualFold`로 잇는 보류.

첫 리뷰에서 reviewer가 결함을 찾지 못했다고 적은 곳: 서버의 권한 확인과 migration 00008의 정책, 요청 기록(같은 commit의 재전송), `PublishConfig`의 자원과 동시성, `ReportConfig`의 검증, 명령의 경로·link·git 인자, Worker가 손으로 만드는 Git 객체(tree의 순서, mode, bundle header), 3-way 판단·merge·undo·recover(2·3번 말고는).

### 구현하면서 찾은 것
- **ADR-015가 P1-003B로 미룬 것이 빠져 있었다**: scope의 종류가 서명에 없었다(ADR-015 한계 6번, threat model 열린 위험 29번). 서명 text v2로 넣었다(ADR-016 결정 10). v1은 받지 않는다.
- **test가 찾은 결함**: 게시의 요청 기록에 쓴 method 이름이 DB의 check 제약을 어겼다(통합 test). 답을 못 받은 게시 뒤 다른 PC가 그 위에 더 올렸을 때, 내가 보낸 내용이 그대로 있는 파일까지 충돌로 판단했다(`TestAnAnswerThatDidNotArriveAndAnotherPCWentOn`). 한 사람의 두 PC가 같은 commit을 같은 순간에 보내면 두 번째가 `idempotency_key_reused`로 실패했다.
- **smoke가 찾은 것**: 제품의 결함은 없었다. script의 기대가 틀린 곳을 고쳤다(빈 directory를 차이로 셈, 보고 문자열, background에서 `tr … | head`가 끝나지 않음, 새 표식 파일을 차이로 셈).
- 변형 검사가 **같은 일을 두 번 하는 code**를 찾았다(리뷰의 2·3번을 처음에는 "없어질 파일이 없어진 뒤를 미리 계산하는 것"과 "놓지 못한 파일을 나중에 써 넣는 것" 둘로 고쳤는데, 앞의 것을 빼도 test가 모두 통과했다). 앞의 것 90줄을 지우고 장치를 하나로 두었다. 충돌의 "서버 것"을 고치는 곳도 둘에서 하나로 줄였다.

### 최종 검증에서 찾은 것
- `make check`의 첫 실행에서 `TestRunPublishesWhatWasChanged`(`internal/worker`: 실제 gateway, Worker 둘)가 "the desktop to get the change"를 10초 기다리다 실패했다. 전체 test를 세 번 더 돌려 두 번 재현했다.
- 실패할 때 두 Worker의 log·상태·파일을 찍게 해서 본 것: laptop의 `notes.md`가 test가 쓴 내용이 아니라 revision 1의 내용이었다. test는 laptop에 **첫 파일이 보이자마자** 같은 directory의 다른 파일을 고쳤는데, 그때 Worker는 아직 revision 1의 나머지 파일을 놓는 중이었다. 그 쓰기가 "다시 본다 → rename → 다시 읽는다" 사이에 들어가면 덮어쓰이거나(`notes.md does not read back as it was written` 뒤 되돌림) 치워진다.
- **제품의 새 결함이 아니다**: ADR-015 한계 8번에 적혀 승인된 틈이다. 다만 그 한계는 "되돌릴 때는 그 파일을 건드리지 않는다"고만 적었고, rename 직후에 쓴 내용은 되돌릴 때 같이 치워진다는 것은 적지 않았다. ADR-016 한계 19번에 정확히 적었고 "승인받는 것" 9번에 넣었다. P2 adapter가 이 directory에 자동으로 쓰기 전에 닫을지 정해야 한다.
- test의 전제를 고쳤다: 두 Worker가 revision 1을 **적용했다고 보고한 뒤**에 고친다. 그 test만 `GOMAXPROCS=2`로 여섯 process에서 동시에, 다른 무거운 test와 같이 돌렸을 때 고치기 전에는 36회 중 5회 실패했고 고친 뒤에는 48회 모두 통과했다. 실패할 때 log와 상태를 찍는 것은 남겼다.
- 이 실패는 리뷰 전에도 한 번 있었고 그때는 부하 탓으로 넘겼다. 틀린 판단이었다.

### CI에서 찾은 것
- 첫 CI run에서 Linux job의 `make check`가 실패했다: `internal/gateway`의 `TestConnectRefusesWhatTheRegistryRefuses`가 `server_test.go:252: Send: EOF`. P1-001B의 test이고 이 branch가 바꾸지 않은 파일이다.
- 원인: gateway는 인증서를 registry에 확인하고 거절할 때 Worker의 Hello를 **읽기 전에** stream을 끝낸다. test는 Hello를 보내고 그 결과가 오류가 아니기를 요구했는데, 거절이 먼저 닿으면 gRPC의 Send는 EOF를 낸다(stream이 어떻게 끝났는지는 Recv가 말한다). 이 PC에서는 한 번도 나지 않았다.
- test만 고쳤다(제품 code 변경 없음): Send의 결과를 보지 않고 Recv가 말하는 끝(`Unauthenticated`, `Unavailable`)을 본다. 같은 파일의 `TestConnectRequiresAClientCertificate`가 PR #13에서 같은 이유로 이미 그렇게 쓴다. 이 PC에서 20회 반복 통과, CI의 다음 run success.
- Worker의 `PublishConfig` client와 그 test helper는 같은 경우(보내는 도중 gateway가 답하고 끝냄)를 처음부터 다룬다(`io.EOF`면 `CloseAndRecv`의 답을 본다).

### 변형 검사
제품 code의 한 곳을 틀리게 바꾸고 test가 실패하는지 본다.
- DB 없이: 95개 중 93개 검출. 그중 33개는 세 번의 리뷰에서 고친 것을 되돌리는 변형이다(표식 확인을 뺀다, 놓지 못한 파일을 삭제로 본다, 다른 철자의 파일을 그 파일로 본다, 다른 철자의 directory를 거쳐 쓴다, head에서 빠진 파일을 보류하지 않는다, 새 쪽 대신 revision 쪽을 뺀다, 크기를 세지 않는다 등): 모두 검출된다. 검출되지 않는 둘은 code를 그대로 두었다.
  - "병합 직전에 파일을 다시 읽지 않는다": 병합한 내용을 놓을 때의 확인(`apply.changed_meanwhile`)이 같은 것을 잡는다. 중복이지만 병합에 쓸 내용과 놓을 때 비교할 내용이 같은 읽기에서 나오게 하려고 남겼다.
  - "여기서만 고친 파일이라는 지름길을 뺀다": 빼면 3-way 병합으로 가는데, 서버 쪽이 base와 같으므로 결과가 내 파일 그대로다. 결과가 같은 변형이다.
- 변형 검사가 찾은 test 공백(리뷰에서 고친 code): 표식이 link인 경우, 써 넣기가 실패하는 동안에도 삭제로 게시하지 않는 것, 그대로인 revision 파일이 전체 크기에 들어가는 것, 충돌한 파일 자리에 link가 있을 때의 "내 것", 새 directory를 본 뒤 보류가 다시 서는 것. test를 더했다.
- PostgreSQL: 30개 모두 검출.
- 처음 실행(리뷰 전)에서는 63개 중 38개만 검출되었다: 9개는 build되지 않는 변형이거나 엉뚱한 test를 돌린 것이었고, 나머지는 실제 test 공백이어서 test를 더했다(경로 형식, 충돌의 "내 것" 갱신, 옛 장부에서 명령 거절, 병합 결과의 세 가지 규칙 위반, 읽는 동안 바뀌는 파일, 파일 수 한도, bundle 크기, 답을 못 받은 뒤의 판단, 거부된 파일의 기억, 보류의 해제).
- macOS에서만 뜻이 있는 변형 셋(다른 철자의 파일을 그 파일로 보는 것)은 이 PC(APFS)에서 검출된다. Linux에서는 그런 file system이 아니어서 같은 변형이 살아남는다: 그 code는 대소문자를 구분하지 않는 file system에서만 다르게 동작한다.

### 실제 binary smoke에서 본 것
`bin/controlplane`과 `bin/aeos-worker`(이 branch에서 build), PostgreSQL 18.7 container, 임시 directory. Worker는 각자 state directory와 sync directory를 가진다. look은 15초(±20%)마다다.
1. migration(schema version 8), CA·gateway 인증서·서명 key 생성, `serve`.
2. 구성원 하나가 Worker 둘(pc1, pc2)을 등록하고 `run --sync-dir`로 띄운다. (출력의 "1 files"는 Worker가 쓴 표식 `.aeos-dir`다.)
3. 개인 scope와 공용 scope에 revision 1을 로그인해서 게시 → 두 PC가 받아 적용. 파일이 byte 단위로 같다.
4. pc1에서 파일 하나를 고치고, 하나를 지우고, 하나를 만든다 → revision 2가 되어 pc2에 셋 다 이른다. 게시자는 구성원이고 감사 기록에 `worker:<id>`가 붙는다.
5. 두 PC가 같은 순간에 서로 다른 파일을 고친다 → revision 3과 4, 두 PC가 같은 파일에 이른다.
6. pc2를 멈추고 두 PC가 한 파일의 다른 줄을 고친다 → pc2가 돌아와 합친다: 두 줄이 다 든 revision 7.
7. 두 PC가 같은 줄을 고친다 → pc2에 충돌: 파일은 그대로, `listWorkers`에 `conflict=1`과 경로·세 hash, `config status`·`config diff`에 보인다. 그동안 다른 파일은 계속 동기화된다. `resolve --mine` → pc2의 것이 revision 10으로. 반대 방향의 충돌에 `resolve --theirs` → 새 revision 없이 서버 것을 받는다. 감사 `config.conflict`·`config.conflict_resolved`(개수만).
8. pc1에서 파일을 지운다 → pc2에서도 지워진다. pc2의 장부를 지우고 그 파일을 되돌려 놓는다 → 보류(`not sent: … was here before`), 45초 뒤에도 scope는 그대로이고 pc1에 그 파일이 없다. `config add` 뒤에야 게시된다. pc1이 지우고 pc2가 고친 파일은 충돌이고, `--theirs`로 지워진다.
9. pc1의 `shared/`에서 파일을 고치고 하나를 만든다 → `drift=1`로 보고될 뿐, 40초 뒤에도 공용 scope는 seq 1이고 Worker 이름이 붙은 revision이 없다. 지운 파일은 다시 써진다.
10. pc1에 token이 든 파일, `.DS_Store`, 홈 경로가 든 파일, binary, 멀쩡한 파일을 만든다 → 멀쩡한 파일만 pc2에 이르고 넷은 `config status`에 이유와 함께 남는다(`secret.github-pat`, `path.hidden`, `content.device_path`, `content.not_text`). 거부의 감사 기록 1건(규칙 이름만). token은 서버의 저장소, 모든 log, 감사 기록, 상태 어디에도 없다. token을 지우면 그 파일도 올라간다.
11. pc1을 **빈 다른 directory**로 띄운다 → revision의 파일 6개를 거기에 써 넣고, 45초 뒤에도 scope는 그대로이며 pc2의 파일 6개도 그대로다. pc2의 `personal/`을 **통째로 치운다** → Worker가 새로 만들어 파일을 써 넣고(새 표식), 45초 뒤에도 scope와 pc1의 파일은 그대로다. 그 뒤 pc2에서 만든 파일은 revision 17로 양쪽에 이른다. 경고 log 3건(`the directory is not the one the record of the scope is of`).
12. pc2를 폐기 → process가 끝나고(exit 1), 다시 띄워도 pc2에서 만든 파일은 올라가지 않는다.
13. 기록: revision 17개의 게시자(사람 1, pc1 10, pc2 6), `published_by_worker`가 붙은 16개 모두 그 구성원의 Worker다. 감사 `config.applied` 35건, `config.published` 18건, `config.conflict`·`config.conflict_resolved` 3건씩, `config.rejected` 1건. 새로 등록한 pc3가 v2 서명을 검증하고 pc1과 같은 파일에 이른다. state directory에 `outgoing/`·`kept/`가 남지 않는다. Worker log에 sync directory의 파일 내용·경로 0건, 모든 log에 private key·cookie 0건. Control Plane log의 ERROR 0건. Worker log의 ERROR 2건은 10번의 거부다.

### Linux container
Debian 13(arm64), git 2.47.3, uid 1000. macOS에서 `GOOS=linux`로 만든 test binary를 돌렸다: `configsync` 3회, `worker`(실제 gateway에 Worker 둘, 게시) 3회, `gateway` 3회, `cmd/worker` 3회, `configspec` 3회, `controlplane` 5회, `api` 계약 test 1회, `configrepo` 통합 중 Worker 부분 3회·전체 1회, `tenant`·`controlplane`·`db/migrations` 통합 1회씩. 모두 exit 0. 대소문자를 구분하는 file system이어서 `TestANewFileInTheWayOfAFileOfTheRevision`의 "대소문자만 다른 이름" 사례가 건너뛰지 않고 돌았다(macOS에서는 두 이름을 같이 둘 수 없어 건너뛴다). Linux에서 실제 binary smoke는 하지 않았다.

### gitleaks
- `gitleaks git --log-opts="61091c6..HEAD"`: 이 branch의 commit에서 0건.
- `gitleaks dir context/evidence/P1-003B`: 0건.
- working directory 전체(`gitleaks dir .`)는 이번에 돌리지 않았다. P1-003A 때 낸 12건(build 산출물 8건, 이전 task의 test 파일에 있는 시험용 상수 4건)은 이 branch가 바꾼 파일이 아니다.

## 하지 않은 것
- **독립 리뷰.** reviewer agent 둘은 같은 세션의 것이다. 리뷰를 두 번 했고 두 번 다 high가 나왔다(3건, 2건: 모두 "아무도 지우거나 만들지 않은 것을 게시하는" 길). 리뷰를 세 번 했고 앞의 두 번은 high가 나왔다(3건, 2건: 모두 "아무도 지우거나 만들지 않은 것을 게시하는" 길). 세 번째(두 번째를 고친 diff만)는 low뿐이었다. 셋 다 code를 읽은 것이고 test를 돌리지 않았다. 이 영역(대소문자를 구분하지 않는 file system, directory가 바뀌는 경우)에 남은 결함이 없다는 근거로는 약하다.
- **실제 두 PC.** smoke는 한 PC에서 directory를 나눈 Worker 셋이다. 두 번째 macOS PC에서의 실행은 사용자가 해야 한다.
- 실제 Keychain(물어보기 전에는 건드리지 않는다), 실제 홈 directory, 실제 Runtime 설정(P2).
- Linux host에서의 실제 binary smoke, Windows.
- 실제로 mount되지 않은 volume(test와 smoke는 directory를 치우고 되돌리는 것으로 흉내 냈다).
- rollback(P1-003C), 화면(P1-004A).
- 큰 revision(16 MiB 가까이)을 느린 link로 올리는 것, Worker 수십 대가 한꺼번에 올리는 것.
- migration 00008을 되돌린 schema에 새 binary를 띄우는 것(runbook에 "읽은 것"이라고 적었다).
