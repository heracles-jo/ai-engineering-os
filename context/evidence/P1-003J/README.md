# P1-003J 증거

- Task: P1-003J 설정 동기화의 데이터 보호(BL-069, BL-070, ADR-034 한계 2) · 날짜 2026-12-24 · 결정: [ADR-037](../../../docs/adr/ADR-037.md)
- 환경: macOS arm64(APFS), Go 1.27.5(`mise exec --`). Linux·Windows·FreeBSD는 `GOOS`를 바꾼 `go vet`만 했다. 실제 두 Mac의 측정은 하지 않았다(리뷰 뒤 orchestrator가 마련한다).
- 구현한 agent(Claude Code)가 한 검증이다: **독립 검증이 아니다.**
- 이 문서와 출력에는 host 이름, IP, 계정 이름, 홈 directory 경로가 없다.

## 범위

| | 무엇 | commit | 상태 |
|---|---|---|---|
| A | Worker가 놓는 순간의 저장(BL-069; ADR-015 한계 8, ADR-016 한계 19) | `832e1d4` | 구현 |
| B | 게시하는 사이의 되돌림(BL-070; ADR-034 한계 14) | `25f5b62` | 구현 |
| A(이어서) | link 오류의 구분과 경고, 잡아 둔 link의 정리 | `0598578`, `dac6f1a` | 구현 |
| C | 쓰다 쉰 내용의 게시(ADR-034 한계 2, BL-189) | 이 기록과 같은 PR의 C commit(git log) | 구현. 소유자 지시 26 §2가 12초 방식을 승인했다 |

## 고치기 전에 실패한 것 (재현)

- A: `TestASaveWhileAFileIsPutInPlaceIsKept`를 먼저 쓰고, `apply.go`에 test가 그 순간에 쓸 수 있는 단계(`fault`의 `place`)만 더한 code(동작은 main과 같다)에서 돌렸다: **14경우 모두 실패**(두 scope × 일곱 순간: 다시 본 뒤 제자리 쓰기 → `a2`로 덮어쓰임, rename 저장 → 덮어쓰임, 새 파일 자리에 만든 것 → 덮어쓰임, 지울 파일에 쓴 것 → 지워짐, 놓은 뒤의 제자리 쓰기·rename 저장 → 되돌릴 때 `a1`로 치워짐, 되돌리는 사이의 쓰기 → `a1`로 덮어쓰임). 고친 뒤 14경우 통과.
- B: `TestASaveWhileAPublicationIsOnItsWayIsKept`를 main의 code에서 돌렸다: **6경우 모두 실패**(답이 옴·답을 잃음·답을 잃고 다시 시작 × 되돌린 변경 → `v1`로 덮어쓰임, 다시 만든 지움 → 지워짐). 고친 뒤 통과.
- 틈은 test가 정한 순간에 쓴다(`fault` 단계 `place`·`held`·`readback`, plane의 `onPublish`): sleep으로 맞추지 않는다.

## 바뀐 기존 test

- `TestAFileThatIsNotWhatWasSentIsTakenBack`의 경우 "the file was changed right after it was put in place"를 뺐다: 그 경우는 놓은 뒤의 저장을 되돌릴 때 치우는 것(ADR-016 한계 19의 잃음)을 기대했다. 이제 그 저장은 남고, 그것은 `TestASaveWhileAFileIsPutInPlaceIsKept`의 두 경우가 본다. 남은 경우(staging의 파일이 바뀜 → `apply.failed`, 이전 revision 그대로)는 그대로다.
- 그 밖의 기존 test는 고치지 않았고 모두 통과한다.

## Mutation (고친 code를 일부러 되돌려 test가 잡는지)

| mutation | 실패한 test |
|---|---|
| `placeOver`가 잡아 둔 것을 다시 보지 않는다 | A의 제자리 쓰기·rename 저장·되돌리는 사이(6), descriptor test |
| `placeNew`가 link 대신 rename | A의 새 파일 자리(2) |
| `takeAway`가 되돌려 놓지 않는다 | A의 지울 파일(2) |
| 다시 읽기가 다른 내용을 Worker의 것으로 삼는다(전의 동작) | A의 놓은 뒤(4) |
| 되돌리기가 그냥 rename으로 놓는다 | A의 되돌리는 사이(2) |
| `sentFrom`이 앞의 revision을 기준으로 둔다(전의 동작) | B 6경우 |
| `sentFrom`이 보낸 지움을 기준에 넣지 않는다 | B의 다시 만든 지움(3) |

## A의 뒤따른 수정 (link 오류의 구분, 잡아 둔 link의 정리)

orchestrator가 `832e1d4`를 읽고 낸 두 점이다.

1. 전에는 not-exist·exist가 아닌 모든 link 오류를 "link를 만들 수 없는 file system"으로 보아 아무것도 잡지 않고 조용히 놓았다. 이제 그렇게 보는 것은 지원하지 않음(`errors.ErrUnsupported`), device를 건넘(`EXDEV`), Worker 자기 파일로 다시 해 보아도 거절인 거절뿐이다. 그 밖(그 파일에만 거절, link 수 한도, disk 오류)은 그 적용을 `apply.failed`로 멈춘다. 보호 없이 놓을 때는 scope마다 한 번 경고한다(ADR-037 결정 A 7).
2. 되돌려 놓은 뒤와, 두 번 저장되어 앞의 저장을 놓아 줄 때, 잡아 둔 link를 바로 지운다(ADR-037 결정 A 8, 한계 3). code로 확인한 것: 전에도 그 적용이 멈추면 되돌리기가 `.aeos-tmp`를 통째로 지웠으므로 둘째 이름이 남는 것은 그 적용이 끝날 때까지였다(다음 staging까지는 아니다).

test: `TestWhereNoLinkCanBeMade`(네 경우, `fault`의 새 단계 `link`로 오류를 넣는다), `TestWhatWasHeldIsNotLeftBehind`(두 경우). mutation 다섯이 모두 잡혔다:

| mutation | 실패한 test |
|---|---|
| 모든 link 오류를 file system의 것으로 본다(`832e1d4`의 동작) | 그 파일에만 거절, 다른 오류 |
| 거절을 자기 파일로 다시 해 보지 않는다 | 자기 파일도 거절 |
| 보호 없이 놓아도 경고하지 않는다 | 지원하지 않음, 자기 파일도 거절 |
| 되돌려 놓은 link를 남긴다 | 지우는 파일의 되돌림 |
| 두 번 저장에서 앞의 저장을 남긴다 | 다시 저장된 바꾸는 파일 |

## C: 12초 안정화 (ADR-037 결정 C)

**이 규칙이 실제로 주는 것.** 대부분의 편집기는 숨김 이름의 임시 파일을 쓰고 몇 ms 안에 rename한다: glance는 그 임시 파일을 보지 못하므로 그 저장도 12초 쪽이다. 그래서 제자리 쓰기만이 아니라 **거의 모든 저장이** AwaitConfig가 있는 길에서 약 5초에서 약 14–15초가 된다. 2초가 남는 것은 지움, 따르던 파일의 이름 바꾸기·이동, glance가 다른 경로에서 먼저 본 파일뿐이다. 12초 대기만으로 모든 미완성 게시가 막히는 것은 아니다(ADR-037 한계 6–11).

**고치기 전에 실패한 것.** 새 test를 C 전의 code(`ca189ca`의 `run.go`·`sync.go`·`inode_*.go`·`helpers_test.go`, 그 code에 없는 필드를 쓰는 경우만 뺀 test)에 대어 돌렸다: `TestAFileWrittenInPlaceWithAPauseIsNotPublishedHalfWritten`의 5초·11초 쉼(쓰다 만 절반이 게시되었다), `TestANewFileWaitsTheUnsureTime`, `TestAChangeWaitsForTheRestAsLongAfterItIsRipeAsBefore`, `TestWhatArrivesWholeWaitsTheQuietTime`의 12초 쪽 여섯 경우(제자리, 지우고 다시 만듦, hard link, 복사, 보지 못한 임시 파일, 본 뒤 더 쓴 임시 파일)가 실패했다. 그 뒤 고친 code에서 모두 통과한다.

**기존 test가 잡은 것.** 선택 1(새 경로를 곧 본다)의 첫 구현은 기다리는 경로의 나이를 glance가 버린 뒤 그 경로를 "새 경로"로 보아, 한 파일을 계속 저장할 때 quiet마다 look했다: `TestSavesThatGoOnPutOffTheLook`(ADR-034의 경제)이 실패했다. 지난 look이 찾은 경로(`Syncer.found`)로 가르게 고쳤다.

**C를 고치며 기존 test가 잡은 둘째.** `make check`에서 `internal/worker`의 `TestRunPublishesWhatWasChanged`가 실패했다: 바꾸기·새 파일·지움을 함께 했는데 지움만 2초 뒤에 따로 revision이 되었고(나머지는 12초), 그 test의 기다림(10초)도 넘었다. 함께 찾은 변경이 익기 전에는 혼자 가지 않게 고쳤고(`aloneAt`, 새 test `TestARemovalGoesWithAFileSavedWithIt`; 그 부분을 되돌리면 두 test가 실패한다), `internal/worker` test의 `waitFor` 기다림을 10초에서 30초로 늘렸다(시간을 재는 단언이 아니라 기다림이다: 시간의 한계는 `TestRunPassesASavedFileOnWithoutTheInterval`이 30초로 본다. 늦춘 것을 여기 적는다). Run test `TestRunKeepsTheUnsureTime`은 "rename 저장이 먼저 따로 간다"에서 "함께 저장한 둘이 12초 뒤 한 revision으로 간다"로 바꾸었다(같은 까닭).

**Mutation** (고친 code를 일부러 되돌려 새 test와 관련 기존 test를 돌렸다; 스크립트는 scratchpad, 출력 보관):

| mutation | 잡은 test |
|---|---|
| 모든 변경이 quiet 뒤에 익는다(C 전의 code) | 쉼 5·11초, 새 파일, 재시작, groupWait, Worker가 놓은 파일, Run의 unsure |
| 지움도 12초 | 지움, 이동 |
| 다른 파일이 그 경로에 오면 모두 온전한 것 | 새 파일, 지우고 다시 만듦, 복사, inode 재사용, 본 뒤 더 쓴 임시 파일, Worker가 놓은 파일, groupWait |
| 다른 경로의 크기·시각을 대어 보지 않는다 | inode 재사용, 본 뒤 더 쓴 임시 파일 |
| 다른 경로에 그대로 있는 파일(hard link)도 온전하다 | hard link |
| 두 경로에서 본 파일을 가려내지 않는다 | `TestAFileSeenAtTwoPathsIsAtNone` |
| 제자리 쓰기를 본 glance가 "온전함"을 지우지 않는다 | 온전히 들어온 뒤의 제자리 쓰기 |
| 나이를 둔 변경이 glance가 본 것을 받지 않는다 | look이 먼저 찾은 rename |
| 익은 변경이 처음 찾은 때부터 groupWait만 기다린다(grace 없음) | groupWait |
| 12초에 groupWait를 더한다 | groupWait |
| Run이 제 unsure를 쓰지 않는다 | `TestRunKeepsTheUnsureTime` |
| 다른 파일이 계속 저장될 때 새 경로도 deferMost까지 미룬다 | `TestRunLooksAtANewSaveSoonWhileAnotherFileKeepsBeingSaved` |
| AwaitConfig 없을 때 heads를 묻지 않는다 | `TestRunAsksForTheHeadsAtThePollTimeWithoutAWait` |
| glance가 나이를 버린 기다리는 경로를 새 경로로 본다 | `TestSavesThatGoOnPutOffTheLook` |
| glance가 어느 파일인지 말하지 않는다 | 보고 rename한 저장, 온전한 뒤의 제자리 쓰기, look이 먼저 찾은 rename, Worker가 놓은 파일 |

열다섯이 모두 잡혔다. 그 뒤 더한 `aloneAt`의 mutation(함께 찾은 변경을 기다리지 않는다)은 `TestARemovalGoesWithAFileSavedWithIt`과 `TestRunPublishesWhatWasChanged`가 잡았다. ("기다리는 변경이 있으면 익을 때까지 미룬다"는 그 code가 선택 1로 바뀌어 대상이 없어졌다: 위 "deferMost까지 미룬다"가 그 자리다.)

**지연 한계 표**는 [ADR-037](../../../docs/adr/ADR-037.md) 결정 C에 있다(`TestTheProductsPace`가 상수로 계산한다). 느려지는 까닭이 하나인 줄: 다른 파일 계속 저장 21초, glance가 놓침 24.6초, AwaitConfig 없음 20.8초, 알림을 잃음 25.6초(모두 일 2초 포함). 넘는 조합(glance 놓침 + 알림을 잃음 33.2초, glance 놓침 + 다른 파일 + AwaitConfig 없음 32.4초)은 ADR-037 한계 7이고, ADR-034 결정 7의 약속이 바뀐 것으로 적었다.

**제품 상수로 두 PC** (`TestTheProductsPaceAcrossTwoPCs`, 실제 시간, 제자리 저장): 알림을 잃음 19.28초(한계 25.6), AwaitConfig 없음 14.41/15.23초(20.8), 다른 파일을 0.3초마다 저장하는 동안 15.23/14.41초(21). (두 하위 test가 함께 돌아 log 줄의 순서로는 어느 값이 어느 쪽인지 가를 수 없다.) e2e `TestRunPassesASavedFileOnWithoutTheInterval`: 바뀐 파일·새 파일 14.3초, 지움 4.3초(gRPC, WSS). 그 test는 제자리로 저장하므로 30초 단언은 그대로 두고 주석의 "약 5초"만 "약 15초, 지움 약 5초"로 고쳤다.

### 다시 잴 때의 예상 (harness를 읽기만 하고 정했다, 재지 않았다)

harness(`bench.py`, `agent.py`)가 쓰는 방식: `write`는 `open(path, "wb")`로 제자리에 쓴다(새 파일이면 처음 보는 경로). `atomic`(s7)은 숨김 이름의 임시 파일을 쓰고 rename한다(glance가 보지 않는다). `rename`(s4, s14)은 따르던 파일의 이름을 바꾼다. `delete`(s3)는 지운다. `partial`(p1, p5)은 절반을 쓰고 쉬었다 나머지를 쓴다(같은 descriptor, 제자리).

| 시나리오 | 쓰는 방식 | 12초/2초 | 예상(AwaitConfig, gRPC·WSS) | 예상(옛 Control Plane) |
|---|---|---|---|---|
| s1_create, s11_create_*wss | 새 파일 | 12초 | 13–17초 | 13–21초 |
| s2_modify, s11_modify_*wss | 제자리 | 12초 | 13–17초 | 13–21초 |
| s3_delete | 지움 | 2초 | 3–7초(지금과 같다) | 3–11초 |
| s4_rename | 이름 바꾸기 | 2초 | 3–7초(지금과 같다) | 3–11초 |
| s5_multi10 | 새 4·제자리 4·지움 2 | 12초 | 13–17초(한 revision) | 13–21초 |
| s6_burst5 | 0.3초 간격 제자리 5번 | 12초 | 마지막 저장부터 13–17초, 중간 내용 게시 없음 | 13–21초 |
| s7_atomic | 숨김 임시 파일 rename | 12초 | 13–17초 | 13–21초 |
| s12_keepsaving, s12_keepsaving_Bwss | 다른 파일을 1초마다 저장하는 동안 한 번 제자리 저장 | 12초 | 그 파일 14–21초, X의 마지막 저장부터 13–17초 | 14–25초 |
| s13_together5 | 0.1초 간격 새 파일 5 | 12초 | 13–17초, 한 revision | 13–21초 |
| s14_case_rename | 다른 파일 저장 뒤 이름의 대소문자 바꾸기 | 다른 파일이 12초 | 13–17초 | 13–21초 |
| p1_partial_1s | 절반, 1초 쉼, 나머지 | 12초 | 끝부터 13–17초, 절반 게시 없음 | 13–21초 |
| p5_partial_5s | 절반, 5초 쉼, 나머지 | 12초 | **합격 조건: 절반이 게시되지 않는다**(전에는 10/10 게시). 지연은 끝부터 13–17초 | 13–21초 |

알림을 잃은 run: 받는 Worker가 AwaitConfig의 답을 받지 못하면 주기(8초 ±20%)로 본다: 12초 쪽 13–26초. 지금 harness와 제품 stack에는 그 상태를 만드는 스위치가 없다(Worker의 fault 스위치나 답하지 않는 gateway 설정이 필요하다). 그 전에는 `TestTheProductsPaceAcrossTwoPCs`의 "a lost word"가 대신한다. 변경 전의 466건(P1-003E)은 기준으로 그대로 두고 바뀐 구현의 결과와 섞지 않는다.

## 자기 점검 (ADR-035 결정 2, 구현 agent의 것: 독립 리뷰가 아니다)

| 항목 | 본 것과 결과 |
|---|---|
| 수용 기준 | task 기록의 acceptance를 줄마다 대었다: 셋 다 고치기 전에 실패하는 test가 있고, C는 "12초보다 짧은 쉼을 막는다"로 적었다(완전한 방지라고 하지 않는다). 두 Mac 재측정이 남았다 |
| 정상과 예외 처리 | 제자리·새 파일·rename·이동·지움·hard link·복사·재시작·파일을 가를 수 없는 OS(`TestWhatArrivesWholeWaitsTheQuietTime` 외). link 오류의 갈래(`TestWhereNoLinkCanBeMade`). 없다 |
| 경계값 | 11초 쉼은 막고 12초 쉼은 게시된다(한계 6), 정확히 12초째에 익는 것, groupWait grace의 끝(14초), poll의 ±20% 끝(4.8초), 표의 값(`TestTheProductsPace`). 없다 |
| 동시성과 경쟁 상태 | `-race -count=20`(새 test), `-race -count=3`(package). 새 test의 가짜 Control Plane에 있던 data race를 race detector가 잡아 고쳤다(`a7a9f52`, test만). 제품 code의 race는 없었다 |
| 데이터 유실과 중복 처리 | C는 게시를 늦출 뿐 내용을 버리지 않는다. 지움 뒤 늦게 다시 만드는 저장은 중간 상태(파일 없음)가 게시된다: 한계 12, `TestARemovalAndALateRecreationGoApart`. 중복 게시는 없다(같은 변경은 한 revision) |
| 실패 뒤의 복구 | AwaitConfig 없는 Control Plane, 알림 누락에서 주기·poll로 따라잡는다(`TestTheProductsPaceAcrossTwoPCs`). 재시작 뒤의 첫 변경은 12초(`TestAfterARestartTheFirstChangeWaitsTheUnsureTime`). 없다 |
| 기존 기능의 회귀 | `make check`, 넓은 `-race`, e2e. 기존 test 셋을 바꾸었다: `TestRunPassesASavedFileOnWithoutTheInterval`의 주석(단언 그대로), `internal/worker`의 `waitFor` 기다림 10초 → 30초(**늦춘 것**: 단언이 아니라 기다림이고 30초 한계는 e2e가 본다), `TestRunKeepsTheUnsureTime`(이번 round에 쓴 test) |
| 빠진 test | `make test-integration`(Docker)을 이 PC에서 돌리지 않았다. 두 Mac 재측정과 알림 누락의 실제 run이 없다(harness와 stack에 스위치가 없다). Windows·FreeBSD는 `go vet`만 했다 |
| 기존 ADR과 계약 | ADR-034 결정 2·7과 한계 2를 바꾼 것을 ADR-034 안에 적었다(결정 7은 바뀐 약속으로). ADR-015·016 그대로. proto·REST 계약, migration, 의존성, gate 파일 변경 없다 |

## 실행한 명령과 결과: A를 이어 고친 것과 C (commit `5ec6230`·`a7a9f52`, 문서는 작업 tree)

| 명령 | 결과 |
|---|---|
| `mise exec -- make check` (`5ec6230`) | exit 0 (348 s). 그 앞의 `e3362bd`에서는 `internal/worker`의 `TestRunPublishesWhatWasChanged`가 실패했다: 위 "둘째" |
| `mise exec -- go test -race -count=20 -run '<A를 이어 고친 것과 C의 새 test 열일곱>' ./internal/worker/configsync/` (`a7a9f52`) | ok (631.7 s) |
| `mise exec -- go test -race -count=3 -p 1 -timeout 90m ./internal/worker/configsync/` (`a7a9f52`) | ok (1139.3 s) |
| `mise exec -- go test -race -count=1 -p 1 -timeout 60m ./internal/worker/... ./cmd/worker/... ./api/...` (`a7a9f52`) | 모두 ok (configsync 373.3 s, worker 169.9 s) |
| `GOOS=linux\|windows\|freebsd mise exec -- go vet ./internal/worker/... ./cmd/worker/...` | 셋 다 exit 0 |
| `mise exec -- go test -race -count=1 -v -run TestRunPassesASavedFileOnWithoutTheInterval ./internal/worker/` | PASS (67.3 s): 바뀐 파일 14.51/14.43 s, 새 파일 14.41/14.39 s, 지움 4.36/4.38 s (gRPC/WSS) |

`5ec6230`에서 돌린 첫 race 묶음은 실패했다: 새 test `TestTheProductsPaceAcrossTwoPCs`의 두 PC가 test의 가짜 Control Plane을 서로 다른 lock으로 물어 race detector가 data race를 알렸다(제품 code가 아니라 test의 가짜다. 같은 package의 동시에 돈 test들도 그 때문에 실패로 표시되었다). 두 PC가 한 lock을 쓰게 고친 `a7a9f52`에서 세 race 단계를 다시 돌린 것이 위 결과다. 그 첫 묶음에서도 잰 시간은 모두 표의 한계 안이었다(알림을 잃음 최대 21.97 s/한계 25.6, 그 밖 최대 16.16 s/한계 21).

## 실행한 명령과 결과 (commit `25f5b62`, 문서는 작업 tree)

| 명령 | 결과 |
|---|---|
| `mise exec -- make check` | exit 0 (web, go, docs, compose, contract. `validate_bundle.py` PASS, `test_pr_audit.py` 66 OK, `compose_test.py` 67 OK) |
| `mise exec -- go test -race -count=20 -run 'TestASaveWhileAFileIsPutInPlaceIsKept\|TestAWriteThroughADescriptor\|TestASaveWhileAPublicationIsOnItsWayIsKept' ./internal/worker/configsync/` | ok (100.9 s) |
| `mise exec -- go test -race -count=1 -p 1 -timeout 30m ./internal/worker/... ./cmd/worker/... ./api/...` | 모두 ok (configsync 367.7 s) |
| `mise exec -- go test -race -count=3 -p 1 -timeout 60m ./internal/worker/configsync/` | ok (1152.3 s): 시간에 민감한 기존 test를 포함한 package 전체를 세 번 |
| `GOOS=linux\|windows\|freebsd mise exec -- go vet ./internal/worker/... ./cmd/worker/...` | 셋 다 exit 0 |
| `mise exec -- go test -race -count=1 -v -run TestRunPassesASavedFileOnWithoutTheInterval ./internal/worker/` | PASS (27.1 s) |
| `mise exec -- make docs-check` | exit 0 (기록을 쓴 뒤 작업 tree에서: `validate_bundle.py` PASS, `test_pr_audit.py` 66 OK) |

`make test-integration`(Docker)은 돌리지 않았다: package 밖의 code를 바꾸지 않았다(바뀐 것은 `internal/worker/configsync/`와 문서뿐이다).

## 측정에 미치는 영향 (예상, 재지 않았다)

- A·B는 저장부터 게시까지의 시간을 바꾸지 않는다. 적용할 때 바꾸는 파일마다 hard link 하나와 다시 읽기 하나가 더해진다(파일 크기만큼의 읽기). 놓은 파일의 link 수가 바뀌어 가벼운 확인이 그 파일을 바뀐 것으로 볼 수 있다: 적용 뒤의 전체 확인 한 번(ADR-034 한계 7에 이미 있다).
- B는 시나리오 8(충돌)의 결과를 바꾸지 않는다: 보낸 내용과 다른 revision의 경로는 지금과 같이 판단한다.
- C: 위 "다시 잴 때의 예상".
