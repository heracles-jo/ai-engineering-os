# P1-003J · 비밀 검사에만 쓰는 파일의 자리 (2026-12-26)

[ADR-014](../../../../docs/adr/ADR-014.md)의 2026-12-26 추가의 증거다. 구현한 agent의 자체 검증이고 독립 리뷰가 아니다. 기준은 main `b329f7b`다.

여기의 commit id 가운데 main에 없는 것은 공개하지 않은 작업 commit의 이름이다: 어느 판에서 무엇을 돌렸는지 가르는 데만 쓴다. 마지막 code는 이 글을 담은 commit의 것이다.

**이 변경이 보이는 것은 검사에 드는 시간이 준다는 것까지다. "2,000개가 30초 안에 닿는다"는 보이지 않는다**: 바꾼 뒤에도 30초를 넘은 표본이 있다.

## 시험
아래 표는 `e2aa8fc`(독립 리뷰 1차 뒤의 수정)의 것이다. 첫 code `da235d4`에서 한 것은 그렇게 적었다. 지금의 code에서 돌린 것은 다음 절이다.

| 무엇 | 어디 | 결과 | 파일 |
|---|---|---|---|
| `make go-check`(형식, vet, 모든 단위 test, build) | Mac 2 | 통과 | |
| `internal/configrepo`, race detector | Mac 2 | 통과([race_mac2.txt](race_mac2.txt)) | |
| 변형 57개 | Mac 2 | 모두 검출 | [mutations.py](mutations.py), [mutations.txt](mutations.txt) |
| `make docs-check compose-check contract-check` | Mac 1 | 통과 | |
| 정말로 찬 2 MiB tmpfs, Compose의 사용자, 다른 사용자, memory | Linux container, network 없음 | 통과. 져야 하는 변형은 졌다 | [linux.sh](linux.sh), [linux.txt](linux.txt) |
| 앞의 build(`b329f7b`)로 되돌리기: 절차서의 명령을 그대로 꺼내 돌렸다 | Mac 1 | 통과 | [rollback.sh](rollback.sh), [rollback.txt](rollback.txt) |
| 새 test를 이 변경 전의 code에 | Mac 1, 첫 code의 test | 모두 실패(기록의 나이, link를 한 번 읽는 것, 소유자, 다른 사용자의 directory의 test는 돌리지 않았다) | [tests_before.txt](tests_before.txt) |
| **통합 test 전체** | Mac 2, **첫 code `da235d4`** | 통과. **마지막 code로는 돌리지 않았다**: Mac 2에 `postgres:18.7` image가 없고 내려받지 않기로 했다 | [integration_mac2.txt](integration_mac2.txt) |
| **화면의 검사(`make web-check`)** | Mac 1, 첫 code에서 `make check`의 일부로 | 통과. 그 뒤 화면은 바뀌지 않았다 | |

`linux.sh`를 돌린 뒤에 제품 code는 바뀌지 않았고 test 셋이 더해지거나 엄해졌다.

## 너무 긴 경로 (독립 리뷰, `dc13cda`의 L11)
파일을 `os.Root`로 쓰면서 전체 경로가 system의 한도를 넘는 파일도 써졌고, gitleaks는 전체 경로로 열지 못하는 파일을 말없이 건너뛰었다. 파일 이름을 보는 규칙만 잡는 비밀이 그렇게 받아들여졌다. 그 전의 code는 쓰지 못해 거부했다. 이 test를 `dc13cda`에 돌린 것이 [long_before.txt](long_before.txt)다: 한도에서는 찾고, **1 byte만 넘어도 받아들였다**. macOS와 Linux 모두.

| | 경로의 한도 | 임시 directory(link를 푼 것) | 지금 |
|---|---|---|---|
| macOS | 1,023 byte | 568 byte까지 | 그 안에서는 gitleaks가 비밀을 찾는다. 넘으면 저장소가 열리지 않고, 시작의 확인을 건너뛰게 해도 올리기가 `scan.failed`다 |
| Linux(container) | 4,095 byte | 3,640 byte까지 | 같다 |
| Windows | | | code를 읽기만 했다. `NOT_VERIFIED` |

함께 고친 test: 잠그는 것이 연 그것인지, lock을 못 잡으면 닫는지, `removeEmpty`가 주인을 보는지(root가 필요해 `linux.sh`에서만 돈다), 이름을 빼앗긴 뒤에 파일의 쓰기까지 가는지(파일 하나하나의 뒤에서 빼앗는다), 시간이 다한 것을 기다린 뒤 보는지.

돌린 것(`dd2175c`. `mutations.txt`와 `linux.txt`는 위 절에 적은 만큼 새로 돌렸다):

| 무엇 | 어디 | 결과 |
|---|---|---|
| `go test -race`: `configspec`, `dirlock`, `configrepo`, `worker`, `worker/configsync`, `gateway`, `controlplane`, `telemetry`, `cmd/controlplane`, `cmd/worker` | Mac 2 | 통과 |
| `go test ./...` | Mac 2 | 통과 |
| 변형 80개 | Mac 2 | 80개를 모두 test가 잡는다([mutations.txt](mutations.txt)) |
| `go vet ./...`, darwin·linux·windows의 arm64·amd64 | Mac 1 | 통과 |
| `linux.sh` | Mac 1 | 통과([linux.txt](linux.txt)) |
| `rollback.sh` | Mac 1 | 통과([rollback.txt](rollback.txt)) |
| 통합 test | | **돌리지 않았다**: Mac 2에 `postgres:18.7` image가 없다. CI가 돌린다 |

## 파일마다 끝까지 (2026-12-27, ADR-014의 2026-12-27 추가)
**`linux.sh`, `linux.txt`, `mutations.py`, `mutations.txt`, `names.*`, `worst_space.py`는 이 절의 code의 것이다.** 뒤의 절들이 같은 이름의 파일을 말하는 것은 그때의 출력이고, 그 수는 git의 이력에 있다. 이 절과 출력 파일에 나오는 `4ea8d2c`, `6c639ea`, `8fc0488`, `eb9032d`, `5e2b9e0` 같은 이름은 올리기 전 작업 branch의 중간 판이다: 저장소의 이력에는 없다.

검사는 모든 파일을 끝까지 보았을 때만 받아들인다. 앞의 검사는 그것을 확인하지 않았다. 새 test를 앞의 code에 돌려 실패를 먼저 보았다. 줄 번호의 test는 앞에서도 통과한다(되돌아가지 않는지를 보는 것이다).

### 무엇을 test가 보는가
| 무엇 | test |
|---|---|
| 어느 파일이든, commit이든, 끝까지 보지 않았으면 받아들이지 않는다. 그 수와 번호를 말하고 경로는 말하지 않는다 | `TestAFileWithoutItsEndFailsTheScan`, `TestAGitleaksWithTooFewDescriptorsHidesNothing`, `TestAFileGitleaksMayNotReadIsNotAccepted` |
| 물음이 실패하거나 답이 없는 것은 "지나친다"는 답이 아니다 | `TestAFailedQuestionFailsTheScan`, `TestAPlaceWithASpace` |
| 이름을 보는 규칙을 파일이 있는 자리와 관계없이 묻는다 | `TestARuleAboutNamesIsAskedOfEveryFile` |
| 큰 파일의 어느 자리에 있든 한 번씩, 원래 파일의 줄로. 앞의 검사가 찾던 것을 잃지 않는다 | `TestASecretOverTheEndOfAPieceIsFoundOnce`, `TestWhatIsFoundInAFileAsItIsIsNotLost`, `TestTheLineIsTheLineOfTheFile` |
| 보통의 파일과 이름을 거부하지 않는다 | `TestNoOrdinaryNameIsRefused`, `TestManySuchFilesAreNotRefused` |
| 시작 시험이 네 차례를 모두 본다 | `TestOpenNeedsAScannerThatWorks`의 경우들, `TestOpenNeedsAScannerThatSeesTheWholeOfAFile` |
| 사본을 쓰다 시간이 다한 것은 `scan.timeout`이다 | `TestOutOfTimeWhileFilesAreWritten` |
| 검사한 사본을 지우지 못하면 검사 실패이고 다음 사본을 쓰지 않는다. 지울 수 있게 되면 다음 정리가 지운다 | `TestWhatCannotBeRemovedFailsTheScan` |
| 절차서의 명령이 번호로 그 파일을 찾는다 | `TestTheRunbookFindsAFileByItsNumber`, `TestTheRunbookFindsAFileOfACommit` |
| 기다리는 commit은 이 process가 검사했거나 다시 검사해 통과해야 게시한다(아래) | `recheck_test.go`, `recheck_integration_test.go` |

### 독립 리뷰의 지적과 처리 (Codex, Claude, Antigravity)
심각도는 reviewer의 것이다. code의 지적은 고치기 전에 그 판에서 재현했다. 자세한 것은 적지 않는다.

| 차수, 본 판 | 지적 | 처리 |
|---|---|---|
| 1차, `4ea8d2c` | 말이 없는 답을 "지나친다"로 읽었다(Antigravity 1 high, Claude L4 low) | 고침 |
| | 시작 시험이 이름의 차례를 보지 않았다(Antigravity 2 medium) | 고침 |
| | 사본을 쓰다 시간이 다한 것의 분류(Antigravity 3 medium, Claude L3 low) | 고침 |
| | 다른 까닭으로 통과하던 test(Antigravity 4 medium) | 경우마다 까닭을 본다. 변형 다섯을 더했다 |
| | 임시 자리의 가장 큰 값(Codex M1 medium, Antigravity 6 low) | 한도에서 셈하고 자리를 줄였다 |
| | commit을 0번 파일이라고 했다(Codex M2 medium, Antigravity 7 low) | 따로 말한다 |
| | 아주 긴 비밀(Claude L1 low) | 자르지 않은 사본도 둔다. 남는 것은 한계 (가) |
| | 보통의 이름과 내용이 늘 거부되는 경우(Claude L2 low, Antigravity 5 low와 확인 4) | 고침 |
| | Windows의 확인, script, 문장(Codex L1–L3) | 고침 |
| 2차, `eb9032d` | 지우지 못한 사본 옆에 다음 것을 썼다(Codex M1 medium) | 고침 |
| | 절차서의 명령이 지금의 directory만 셌다(Codex N1 medium) | 고침 |
| | 묻지 않은 파일에 대한 말을 지나쳤다(Antigravity N-1 low) | 고침 |
| | script와 문장(Codex N2–N4, Claude L5–L7, Antigravity N-2, 모두 low) | 고침 |
| 3차 | 문서의 문장(low) | 고침 |
| | gitleaks의 version을 올릴 때 볼 것(Antigravity F-5 low) | BL-086에 등록 |

| 기다리는 commit의 변경과 줄인 글, `84eb8c4` | 같은 commit을 게시하는 둘째 요청이 첫째의 답 대신 `unknown_commit`이나 503을 받았다(Codex M1, Claude M1, Antigravity R6-1 medium) | 고침: 검사가 실패해도 게시를 처음부터 다시 본다 |
| | 검사를 잊으면 한 요청이 두 번 검사할 수 있었다(Codex M2 medium) | 고침: 요청이 제 검사의 결과를 들고 간다. 잊는 때에 따라 요청이 이유 없는 503으로 끝나기도 했다 |
| | 읽지 못한 기록의 commit을 정리가 지웠다(Codex M3 medium. main도 그랬다) | 고침 |
| | ADR의 승인 기록이 조건 셋을 빠뜨렸고, 승인 뒤의 것을 가르지 않았다(Antigravity R6-2 medium, Claude L11·L12, Codex L3 low) | 고침 |
| | 적어 둔 검사의 시간, 절차서와 ADR의 문장, 기록의 수, 응답의 쓰기 기한에 test가 없던 것(low) | 고침. 기한은 `TestTheAnswerWaitsForTheCheck` |
| `84eb8c4`의 지적을 고친 것, `be9ae2b` | 기다리는 commit을 바꾸거나 지우는 일이 서로, 그리고 읽지 못하는 것과 겹치는 경우 여섯(Codex M1–M6 medium. 그 가운데 정리와 올리기가 겹치는 것은 Claude L16, Antigravity R7-1 low) | 고침: 하나씩이 아니라 규칙 하나로(ADR-014의 "정한 것" 6). 아래의 표 |
| | 없는 commit이라고 잘못 답하는 것(Claude L15 low) | 고침 |
| | 절차서와 ADR의 문장, 이 문서가 가리키는 출력(low) | 고침 |

`be9ae2b`의 지적을 고친 것은 아직 reviewer가 다시 보지 않았다.

### 기다리는 commit (소유자의 승인 조건, ADR-014의 "정한 것" 6)
먼저 바꾸기 전의 code(`a049583`)에 database와 함께 돌렸다: 다시 띄운 server가 검사 없이 게시하는 것, 검사하는 동안 scope를 붙잡지 않는 것, 검사하지 못한 것이 그대로 기다리는 것의 test 셋이 **실패했다**. 거절될 게시가 검사를 돌리지 않는 것과 이 process가 검사한 것을 두 번 검사하지 않는 것의 둘은 앞에서도 통과한다(되돌아가지 않는지를 보는 것이다).

앞의 test가 이것을 보지 못한 까닭: 올리기와 게시를 늘 같은 저장소 객체로 이어서 했다. 다시 연 저장소에서 앞의 것이 받아 둔 commit을 게시하는 test가 없었다.

돌린 것(제품 code와 test는 이 절의 commit의 것. 작업 branch의 `0d36984`). Mac 1은 다른 agent들의 일로 load가 30–150이었다:

| 무엇 | 어디 | 결과 |
|---|---|---|
| `go test -race`: `configrepo`, `gateway`, `controlplane`, `telemetry` | Mac 1, load 73–150 | 통과(`configrepo` 1,315초) |
| 같은 것, `worker/configsync` | Mac 1, load 73–150 | **실패**: 시간에 기대는 test 다섯이 정한 초 안에 끝나지 않았다(BL-086에 적힌 성질이다. 이 변경은 그 package에 절차서의 test 하나만 더한다) |
| 같은 것, `worker/configsync`를 다시 | Mac 2, load 8–19 | 통과(340초) |
| 통합 test 전체(`scripts/test-integration.sh`), `go test`의 한도 10분 그대로 | Mac 1, load 50–130 | **package 둘이 실패**, 나머지는 통과. `configrepo`는 한도 10분에 걸렸고 그때까지 실패한 test는 없다. `worker/configsync`는 위와 같은 시간의 test 하나가 실패하고 한도에 걸렸다 |
| `internal/configrepo`의 통합 test만, 한도 40분 | Mac 1, load 30–57 | 통과: 191개, 869초. 건너뛴 일곱은 다른 사용자, 작은 tmpfs, 재는 것이 필요한 test다 |
| 변형 넷, `service.go`의 것(database가 필요해 손으로) | Mac 1 | 모두 test가 잡는다(출력은 작업 branch의 `bc08293`에 있던 `mutations.txt`의 끝. 지금의 파일은 뒤의 실행의 것이다) |
| 변형 153개 전부 | Mac 2 | 모두 test가 잡는다(같은 파일의 처음) |
| `linux.sh`에서 정말로 찬 tmpfs와 새 test만 | Mac 1, Linux container | 통과([linux.txt](linux.txt)의 끝). 나머지는 다시 돌리지 않았다 |
| `go vet ./...`, darwin·linux·windows의 arm64·amd64. `make docs-check contract-check contract-breaking` | Mac 1 | 통과. 계약에 breaking change가 없다 |

새 test 아홉이 `configrepo`의 통합 test에 더한 것은 위의 실행에서 22초다. **한도 10분은 바꾸지 않았다**: load가 높은 장비에서는 이 package가 넘을 수 있다. CI에서 잰 것은 아니다.

### 기다리는 commit, 리뷰 뒤에 고친 것
고치기 전의 code(`84eb8c4`)에 새 test를 먼저 돌렸다. 일곱이 **실패했다**: `TestTheSecondRequestForAWaitingCommit`(경우 아홉 모두), `TestARequestChecksOnceWhateverIsForgotten`, `TestAWaitingCommitWhoseRecordCannotBeReadIsPublishedLater`, `TestWhatWaitsIsKeptWhenItsRecordCannotBeRead`(끝난 것을 지우는 경우만 통과), `TestOneThatCannotBeReadTakesNoPlace`(뒤에 규칙이 바뀌어 지금은 `TestOneThatCannotBeReadIsOneOfTheEight`다), `TestACheckIsOverWithItsTime`, 남은 사본의 정리를 보는 `TestACheckAtAPublicationSweepsWhenItIsDue`. `TestTheAnswerWaitsForTheCheck`는 앞에서도 통과한다: 게시의 기한만 전의 것으로 되돌리면 실패한다. 둘째 요청은 시간을 재어 기다리게 하지 않고, 검사 자리를 기다리는 그 자리에서(또는 검사하는 중에) 붙잡아 둔 채 첫째 요청을 끝낸다.

앞의 test가 이것을 보지 못한 까닭: 요청을 늘 하나씩 보냈고, 적어 둔 것을 잊는 일은 memory의 test에서만 보았으며, 기록을 읽지 못하는 경우의 test가 없었다.

| 무엇 | 어디 | 결과 |
|---|---|---|
| `internal/configrepo`의 통합 test 전부, 한도 60분 | Mac 1, load 37–61 | 통과: 199개, 1,077초 |
| `go test -race`: `configrepo`, `controlplane`, `gateway` | Mac 2, load 6–14 | 통과(216초, 4초, 32초) |
| `controlplane`, `gateway`, `worker/configsync`의 통합 test | Mac 1, load 77–86 | **package 둘이 실패**, `gateway`는 통과. `controlplane`은 Worker의 연결과 등록의 trace를 잇는 test 하나(`TestWorkerConnectsThroughTheGateway`. 이 변경이 닿지 않는 code다): 바로 따로 다시 돌려 통과했다. `worker/configsync`는 정한 초를 기다리는 test 하나(`TestAPublicationOnAMovedHeadIsTriedAgainSoon`)의 경우 둘 |
| `go test -race`: `worker/configsync` | Mac 2, load 2–19 | 통과(364초). 통합 test가 아니다(Mac 2에는 database가 없다) |
| 변형 163개 전부 | Mac 2, load 7–21 | 모두 test가 잡는다(출력은 작업 branch의 `be9ae2b`에 있던 `mutations.txt`의 처음). 첫 실행은 162개였다: 읽힌 뒤에 없어지는 commit의 test가 이 변경 때문에 그 순간을 비켜 갔고, 고친 뒤의 것이다 |
| 변형 열둘, `service.go`와 `worker.go`의 것(database가 필요해 손으로) | Mac 1 | 모두 test가 잡는다(같은 파일의 끝) |
| `go vet ./...`, darwin·linux·windows의 arm64·amd64. `make docs-check contract-check contract-breaking` | Mac 1 | 통과. 계약에 breaking change가 없다 |

돌리지 않은 것: CI, Windows에서의 실행(`NOT_VERIFIED`), `linux.sh`, 두 PC의 경로, 다른 package의 `-race`. 읽지 못하는 기록의 test는 권한으로 만든 것이라 그 사용자가 그래도 읽을 수 있으면(root, Windows) 건너뛴다.

### 기다리는 commit, 상태와 일의 표
`TestWhatBecomesOfAWaitingCommit`은 기다리는 commit이 있을 수 있는 상태 열다섯에 일어날 수 있는 일 열을 모두 곱한 것이다: 칸 150개, 칸마다 정한 끝이 하나. 두 칸은 건너뛴다(그 일이 닿기 전에 정리가 먼저 지운다). 순간은 시간을 재어 맞추지 않고 code가 그 자리에 왔을 때 붙잡아 만든다.

고치기 전의 code(`be9ae2b`에 붙잡는 자리만 더한 것)에 먼저 돌렸다. 표의 칸 69개, `TestASweepTakesOnlyWhatItLookedAt`(한 process, 두 process), `TestASweepIsDueWhenTheClockWasSetBack`, `TestOneThatCannotBeReadIsOneOfTheEight`, 그리고 database와 함께 `TestARollbackThatFailsTakesNothingOfAnother`의 경우 다섯이 **실패했다**. 잠금, 기한, 게시 중에 없어지는 것의 test는 새 code와 함께 썼다: 앞에서 실패를 본 것이 아니라 변형으로 확인한 것이다.

앞의 test가 이것을 보지 못한 까닭: 상태마다 test가 하나씩 있었고 그 test가 고른 일 하나만 보았다. 두 일이 겹치는 것, 바꾸다 실패하는 것, 앞선 시각을 보는 test가 없었다.

| 무엇 | 어디 | 결과 |
|---|---|---|
| `internal/configrepo`의 통합 test 전부, 한도 60분 | Mac 1, load 40–176 | **통과가 아니다**: 209개가 통과하고 하나, `TestAwaitEveryPublication`이 실패했다(77초. 아래). 그 test만 바로 다시 돌려 통과했다(7초). 전부 1,090초. 건너뛴 일곱은 앞과 같다. 전부가 통과한 실행은 이 판에 **아직 없다** |
| 그 앞의 실행 | Mac 1 | **끝나지 않아 멈췄다**: test의 도우미 하나가 잠금을 쥔 채 같은 잠금을 다시 잡았다. 이번에 생긴 test의 잘못이고, 고친 뒤의 것이 위의 실행이다 |
| database 없는 test, `configrepo`의 한도 25분 | Mac 1, 위의 실행과 겹쳐서, load 100 안팎 | `configrepo`가 **한도에 걸렸다**. 그때 표의 test가 36초째였고 멈춘 칸은 없었다. `dirlock`, `controlplane`, `gateway`는 통과 |
| `go test -race`: `configrepo`, `controlplane`, `gateway`, `dirlock` | Mac 2, load 3–8 | 통과(181초, 4초, 31초, 2초) |
| `controlplane`, `gateway`의 통합 test | Mac 1, load 18–73 | 통과(248초, 29초) |
| `TestAPublicationOnAMovedHeadIsTriedAgainSoon`만, database와 함께 | Mac 1, load 40 | 경우 넷 모두 통과(12초). 앞에서 실패한 둘도 여기에 든다 |
| 변형 194개 전부 | Mac 2, load 3–8 | 189개를 test가 잡았다. 나머지 다섯: 셋은 고른 test에 잠금의 test가 빠져 있었고, 하나는 test의 기록에 시각이 없어 다른 까닭으로 통과했으며, 하나는 변형이 build되지 않았다. 다섯을 모두 고친 뒤 Mac 1에서 다시 돌렸고 모두 test가 잡았다. 194개를 고친 판에서 한꺼번에 다시 돌리지는 않았다(출력은 작업 branch의 `5c34f9c`에 있던 `mutations.txt`) |
| 변형 열여섯, `service.go`와 `worker.go`의 것(database가 필요해 손으로) | Mac 1 | 모두 test가 잡는다(같은 파일의 끝) |
| `go vet ./...`, darwin·linux·windows의 arm64·amd64. `make docs-check contract-check contract-breaking` | Mac 1 | 통과. 계약에 breaking change가 없다 |

**`TestAwaitEveryPublication`은 부하만으로 실패할 수 있다.** 정해진 시간을 기다린다: 제품의 한도 20초(`awaitLimit`)를 그대로 쓰고, 그 안에서 게시를 한다. 실패한 경우("shared scope")는 한 번의 기다림 안에 게시가 셋이라, 셋이 20초 안에 끝나지 않으면 알림이 제대로 왔더라도 `changed false`, 오류 없음, 읽기 두 번으로 끝난다: 본 답이 그것이다. 그 test와 `await.go`는 이 변경이 고치지 않았지만, 그 안의 게시는 이 변경이 고친 길을 지난다. CI의 장비가 그만큼 느리면 거기서도 실패해 merge를 막을 수 있다. CI에서 본 것은 아니다.

돌리지 않은 것: CI, Windows에서의 실행(`NOT_VERIFIED`: 빈 잠금 파일과 directory의 이름 바꾸기를 포함해서), `linux.sh`, 두 PC의 경로, `worker/configsync`의 나머지 통합 test와 `-race`, `scripts/test-integration.sh`의 한도 10분 그대로의 전체 실행. 새 test가 더한 시간은 위의 실행에서 79초다. **한도 10분은 바꾸지 않았다.**

### 기다리는 commit, `3cf3b04`의 판
위의 세 절은 저마다 그때의 판의 것이다. 그 뒤로 리뷰가 이어졌고 규칙이 바뀌었다. **그 사이의 판들에서 돌린 것과 리뷰의 지적은 아직 여기에 옮기지 않았다.** 이 절은 `3cf3b04`의 제품 code에서 돌린 것만 적는다: 그 뒤에 규칙이 두 번 바뀌었고 지금의 것은 "지금의 판" 절이다. 제품 code는 `d0e595a`부터 거기까지 같고, 그 뒤에 바뀐 것은 test와 글이다. 실행에 쓴 commit은 `d7b9566`, `3441a02`, `1bf72d3`, `3cf3b04`의 차례이고 실행마다 적는다.

그때의 규칙: 같은 commit이 다시 오면 게시할 수 있는 것은 건드리지 않는다. 게시할 수 없는 것과 게시가 실패한 것은 방금 검사한 것으로 통째로 바꾸고, 되지 않으면 있던 것이 이름을 되찾는다. 실패한 게시만으로는 아무것도 치우지 않는다. 표는 지금 상태 스물다섯에 일 서른다섯을 곱한 875칸이고 건너뛰는 칸은 없다.

고치기 전의 제품 code(`7dace0a`)에 `3441a02`의 test를 돌렸다. 표의 칸 179개와 다른 test 열이 **실패했다**: `TestAFailedPublicationAndTheSameCommitAgain`, `TestTheSameCommitAgainWhileItIsPublished`, `TestWhichFailuresAreNoted`, `TestWhatEndsAFailure`, `TestARecordOfAnotherFinding`, `TestNeitherGetsItsPlace`, `TestFailuresDoNotAddUp`, `TestNothingIsPlacedBesideWhatDoesNotGo`, `TestARoomIsNotTakenWithoutItsLock`, `TestAnAnswerGitDoesNotGiveRefusesNothing`. 179칸이 모두 결함은 아니다: 규칙이 바뀌어 기대하는 끝이 달라진 칸이 들어 있고, 둘을 갈라 세지 않았다. `TestFailuresAreNotKeptForever`는 앞의 code에 없는 함수를 불러 돌리지 못했다.

모두 Mac 1에서 돌렸다. 다른 agent들의 일이 함께 돌아 걸린 시간은 견줄 수 없다: processor의 시간을 함께 적는다.

| 무엇 | 결과 |
|---|---|
| `go test ./...`, 한도 30분 | 통과, `3441a02`: 761개 통과, 8개 건너뜀, 0개 실패. 457초, processor 874초, 시작할 때의 load 76 |
| `go test -race`: `configrepo`, `controlplane`, `gateway`, `dirlock` | **처음에 실패**, `3441a02`: `TestWhichFailuresAreNoted`에서 data race 하나(337개 통과, 7개 건너뜀, 1개 실패. 450초, processor 496초, 시작할 때의 load 17). `controlplane`, `gateway`, `dirlock`은 통과. test의 잘못이었다(아래). 고친 뒤 `3cf3b04`의 `configrepo` 전체: 통과, 179개 통과, 7개 건너뜀, 0개 실패. 624초, processor 481초, 시작할 때의 load 56 |
| 통합 test 전체(`scripts/test-integration.sh`), 한도 60분 | 통과, `3441a02`: 900개 통과, 8개 건너뜀, 0개 실패. 4,313초, processor 1,201초, 시작할 때의 load 20(도는 동안 180까지). `configrepo`는 test를 고친 뒤 `3cf3b04`에서 한 번 더: 통과, 233개 통과, 7개 건너뜀, 0개 실패. 1,718초, processor 597초, 시작할 때의 load 113 |
| `go vet ./...`, darwin·linux·windows, `integration`이 있을 때와 없을 때. `go build ./...` | 모두 통과, `3cf3b04` |
| `make docs-check contract-check contract-breaking`, `validate_bundle.py`, 등록과 보존의 검사, gitleaks(`c199249`부터) | 모두 통과, `3cf3b04`. 이 증거를 넣은 commit에서 한 번 더 돌리고, 그 결과는 여기에 적지 못한다 |
| 변형 246개 전부(출력은 작업 branch의 `f9d2b3a`에 있던 `mutations.txt`) | `d7b9566`에서 244개를 test가 잡았다. 남은 둘은 아래의 test를 더한 뒤 잡는다(`3441a02`). 246개를 그 뒤에 한꺼번에 다시 돌리지는 않았다 |
| 변형 열아홉, `service.go`와 `worker.go`의 것(database가 필요해 손으로, 하나는 다른 test들로 두 번), `3cf3b04` | 스무 번 모두 test가 잡는다(같은 파일의 끝) |

`3441a02`와 `3cf3b04` 사이에 바뀐 것은 `internal/configrepo`의 test뿐이고, 제품 code는 이 표의 모든 실행에서 같다. 그래서 `go test ./...`와 다른 package의 실행은 다시 하지 않았다. 여기의 commit 이름은 작업 branch의 것이다.

**변형이 찾은 test의 빈틈.** 새 규칙의 변형을 처음 돌렸을 때 다섯이 살아남고 하나는 build되지 않았다: git이 읽기 전에 시간이 다한 검사, 바꾼 뒤 다른 이름으로 남는 옛것, 넘는 것이 비켜나지 않는데 하나 더 놓는 것, 객체의 이름이 없는 답, 끝나지 않은 마지막 파일. 다섯은 test를 더해 잡고, build되지 않던 것은 변형을 고쳐 잡는다. 전부를 돌리니 둘이 더 살아남았다: 비밀 검사의 정리가 기록이 아닌 것(link, 너무 긴 것)을 기록으로 읽는 것. 뒤에 생긴 같은 확인이 앞의 것을 가려 test가 둘을 가르지 못했다. 둘을 따로 보는 test를 더했다. 제품 code의 결함이 드러난 것은 없다.

**`-race`의 실패.** 올리기와 검사는 남은 사본의 정리를 뒤에서 시작하고, 그것은 저장소의 값을 잠금 없이 읽는다. 제품은 연 저장소의 값을 바꾸지 않는다. test가 정리가 도는 동안 바꿨다. 그 경우만 되풀이해서 고치기 전(`3441a02`) 60번에 한 번 나왔고, 고친 뒤(`1bf72d3`) 90번에 나오지 않았다. 같은 잘못이 더 있는지는 정리를 늦추고 저장소의 값을 모두 계속 읽게 한 build로 찾았다: 진짜 정리가 읽는 값을 도는 동안 바꾸는 곳은 더 없었고, 읽지 않는 값(시계, scanner, 붙잡는 자리)을 바꾸는 곳은 기다리게 고쳤다. 고친 뒤 그 build로 `configrepo` 전체에서 나오지 않는다. 통합 test의 그런 곳은 읽어서 고쳤고 그 build로 돌리지 않았다.

돌리지 않은 것: CI, Windows에서의 실행(`NOT_VERIFIED`: 열린 파일이 있는 directory의 이름을 바꾸는 것과 요청의 directory를 한 번 더 바꾸는 것을 포함해서), `linux.sh`, 두 PC의 경로. **Linux에서는 이 판을 돌리지 않았다**: vet까지다. **통합 test의 한도 10분(script의 기본)은 바꾸지 않았고 그 한도로는 돌리지 않았다.** `configrepo`만으로 위의 load에서 10분을 넘었으니, 느린 장비에서는 그 한도에 걸릴 수 있다. 조용한 장비에서 얼마인지는 재지 않았다.

### 기다리는 commit, `d2b0c01`의 판
그때의 규칙이다. 지금의 것은 다음 절이다. 같은 commit이 다시 올라왔을 때 있던 것을 바꿀지를 **disk가 말했다**(ADR-014의 "정한 것" 6의 (4)). 앞의 판은 실패한 게시를 memory에 표시해 두고 다음 올리기가 바꾸게 했다. 그 표시는 멀쩡한 것도 가리켰고, 다시 뜬 server나 다른 server는 몰랐다. git의 답도 이제 물은 객체의 id가 나올 때만 받는다.

| 규칙 | test |
|---|---|
| 필요한 객체가 모두 온전한 pack에 있고 기록도 맞으면 건드리지 않는다 | `TestTheSameCommitAgainWhileItIsPublished`, `TestANewerOneIsNotReplaced`, `TestAPackAsItWasWritten` |
| 객체가 온전하면 기록만 새로 쓴다. 어느 순간에 죽어도, 이름을 바꿀 수 없어도, 시계가 틀려도 객체는 남는다 | `TestAGoodOneOutlivesACrash`, `TestARecordOfAnotherFinding` |
| 객체가 깨진 것은 올리기 한 번으로 고쳐진다. 어느 server가 받아도 같다 | `TestTheNextUploadMendsItWhereverItGoes`, `TestAPublicationThatFailedAndTheNextUpload`(database) |
| 읽지 못하면 그대로 두고 503이다. 저장소에 물을 수 없으면 온 것 모두를 본다 | `TestARepositoryThatCannotBeAsked`, `TestAnotherListOfTheSameCommit` |
| 놓은 것은 제자리에서 다시 본 뒤에 답한다 | `TestWhatIsPlacedHasItsObjects`, `TestNeitherGetsItsPlace` |
| 답은 이번 검사가 본 것이다 | `TestTheAnswerIsWhatWasFound` |
| 실패한 게시와 검사는 아무것도 바꾸지 않는다 | `TestAFailureTakesNothingAway` |
| 물은 객체가 아닌 답, 모르는 말로 한 거부는 내용의 탓이 아니다. log는 분류만 적는다 | `TestAnAnswerThatIsNotTheObjectRefusesNothing`, `TestAPackIsRefusedInKnownWordsOnly`, `TestAnUnknownSentenceOfGitIsLoggedByItsClass`(gateway) |
| 많은 것을 말하는 작은 pack은 422이고 싸다 | `TestASmallPackThatSaysMuch`, `TestTheLargestDirectoriesAreRead` |
| 상태 스물다섯에 일 서른다섯, 875칸 모두 | `TestWhatBecomesOfAWaitingCommit` |

고치기 전의 제품 code(`f9d2b3a`)에 지금의 test를 돌렸다. 이 판을 위해 고른 test 열일곱 가운데 열넷이 실패한다: `TestAnAnswerThatIsNotTheObjectRefusesNothing`(예순에서 마흔다섯), `TestAPackIsRefusedInKnownWordsOnly`(열하나에서 여덟), `TestASmallPackThatSaysMuch`(아홉에서 둘), `TestTheSameCommitAgainWhileItIsPublished`(둘에서 하나), `TestAFailureTakesNothingAway`(열에서 둘), `TestAGoodOneOutlivesACrash`(아홉에서 넷), `TestWhatIsPlacedHasItsObjects`(넷 모두), `TestTheAnswerIsWhatWasFound`(둘에서 하나), `TestARepositoryThatCannotBeAsked`(여섯 모두), `TestAWaitingCommitThatCannotBeChecked`(열에서 둘), `TestWhatBecomesOfAWaitingCommit`(875칸에서 125), `TestTheNextUploadMendsItWhereverItGoes`, `TestANewerOneIsNotReplaced`, `TestNeitherGetsItsPlace`. 표의 125칸이 모두 결함은 아니다: 규칙이 바뀌어 기대하는 답이 달라진 칸이 들어 있고, 둘을 갈라 세지 않았다. 통과한 셋은 `TestADirectoryOfAnOlderGitStays`, `TestAnotherListOfTheSameCommit`, `TestAPublicationOfWhatCannotBeOpened`다: 앞의 판도 맞던 것을 지키게 한다. gateway의 `TestAnUnknownSentenceOfGitIsLoggedByItsClass`와 database가 드는 `TestAPublicationThatFailedAndTheNextUpload`(넷에서 셋: 다시 뜬 server, 다른 server, Worker가 올린 것)도 실패한다. 새 code에만 있는 것을 부르는 test 셋(`TestAReadThatIsStopped`, `TestTheLargestDirectoriesAreRead`, `TestAPackAsItWasWritten`)은 앞의 판에서 build되지 않아 뺐다. 지금은 모두 통과한다.

모두 Mac 1, 제품 code와 test는 `d2b0c01`의 것이다(변형은 아래). 다른 agent들의 일이 함께 돌아 걸린 시간은 견줄 수 없다. 그 뒤에 바뀐 것은 통합 test 하나뿐이다(`a89e97d`): 네 경우가 같은 순간에 database를 만들다 서로를 막을 수 있어 차례로 돌게 했다. 그 test만 다시 돌려 넷 다 통과했다.

| 무엇 | 결과 |
|---|---|
| `go test -race`: `configrepo`, `controlplane`, `gateway`, `dirlock`, 한도 30분 | 통과: 351개 통과, 7개 건너뜀, 0개 실패. 675초, processor 520초, 시작할 때의 load 75. `configrepo` 혼자 670초 |
| `go test ./...`, 한도 30분 | 통과: 774개 통과, 8개 건너뜀, 0개 실패. 735초, processor 1,006초, 시작할 때의 load 78. `configrepo` 혼자 732초 |
| 통합 test 전체(`scripts/test-integration.sh`), 한도 60분 | 통과: 913개 통과, 8개 건너뜀, 0개 실패. 2,540초, processor 1,180초, 시작할 때의 load 113. `configrepo` 혼자 1,317초 |
| `go vet ./...`, darwin·linux·windows, `integration`이 있을 때와 없을 때. `go build ./...` | 모두 통과 |
| `make docs-check contract-check contract-breaking`, `validate_bundle.py`, 보존의 검사, gitleaks(`c199249`부터) | 모두 통과. 계약에 breaking change가 없다 |
| 등록의 규칙 검사(`registry_rules_check.py`) | 하나를 찍는다: BL-319 앞의 번호가 이 branch에 없다. 다른 변경의 것이고 main을 합치면 다시 본다 |
| 변형 267개 전부(출력은 작업 branch의 `014164f`에 있던 `mutations.txt`) | `a00e64f`에서 265개를 test가 잡았다. 남은 둘은 `d2b0c01`에서 잡는다: 하나는 test를 더했고, 하나는 고른 test에 빠져 있던 것이다. 두 commit의 제품 code는 한 함수의 한 줄이 다르고, 그 함수의 변형 일곱은 `d2b0c01`에서 다시 돌렸다 |
| 변형 열아홉, `service.go`와 `worker.go`의 것(database) | `a89e97d`에서 다시 돌렸다. 하나는 다른 test들로 두 번이라 스무 번이고, 모두 test가 잡는다(같은 파일의 끝) |

**변형이 찾은 것.** 이 판의 code에 처음 돌렸을 때 열하나가 잡히지 않았다. *test가 없던 것 일곱*: 부모가 다르게 적힌 기록, 거부하는 동안 없어진 commit, 열 수 없는 pack의 게시, 다른 version의 index(결과는 같아서 그 함수를 바로 본다), 실패한 게시 뒤에도 검사한 것으로 남는 것, 크기를 거짓으로 말하는 답, 멈춘 읽기. *필요 없던 code 둘*: 시간이 다했는지를 두 곳에서 가르던 조건. 뺐다. *변형의 잘못 하나*(build되지 않았다)와 *끝나지 않던 test 하나*는 고쳤다. 그 뒤의 실행에서 셋이 더 남았고 필요 없던 code 하나(긴 이름의 directory를 열지 않는 것)를 빼고 나머지는 위 표에 적었다.

**작은 pack의 값**(올리기 하나, load 11, Go가 잡은 memory를 모두 더한 것이고 git의 것은 들지 않는다): 같은 directory 마흔을 열네 겹으로 가리키는 2.6 KB의 pack은 58ms에 1.8 MiB(앞의 판 192ms, 65 MiB), 그 끝에 파일이 없는 것은 64ms에 18 MiB(203ms, 65 MiB), 빈 directory의 이름 60,000개는 82ms에 0.5 MiB(109ms, 17 MiB), 2,500겹은 86ms에 0.6 MiB(107ms, 33 MiB), 1 MiB 파일의 이름 2,000개는 65ms에 2.6 MiB(69ms, 1.7 MiB). 답은 모두 422다.

**시간**(잠금 아래의 물음, 시험용 판, load 8–33): 파일 셋이면 0.1ms, 2,000개 15 MiB면 9ms까지. 잠금 앞에서 저장소에 묻는 것은 9–70ms다. test가 한도 10분에 드는지는 CI만 말할 수 있다: 이 판의 `configrepo`는 Linux의 통합 test가 280–465초일 것으로 셈했다(main은 159–264초).

돌리지 않은 것: CI, Windows에서의 실행(`NOT_VERIFIED`: 다른 process가 읽는 동안 기록의 이름을 바꾸는 것을 포함해서), `linux.sh`, 두 PC의 경로. **Linux에서는 이 판을 돌리지 않았다**: vet까지다. git은 2.56.1만 써 보았다: 거부하는 말의 목록은 그 version의 것이고, 다른 version이 모르는 말을 하면 422가 아니라 5xx다.

### 기다리는 commit, `1803b82`의 판
그때의 규칙이다. 지금의 것은 다음 절이다.

있던 것을 쓸 수 있는지를 이제 **git이 말한다**: 게시 전의 검사가 읽는 객체를 모두 읽고, 게시와 같은 함수로 요청의 빈 directory에 게시해 본다. 되면 건드리지 않는다. 되지 않으면 disk에 깨진 것이 보일 때만 바꾸고, 알 수 없으면 그대로 둔다. 올라온 pack을 git이 거부하면 같은 pack을 두 번 더 주어 누구의 탓인지 가른다(ADR-014의 "정한 것" 6).

| 규칙 | test |
|---|---|
| 게시할 수 있는 것은 어떤 꼴이든 건드리지 않고, 게시할 수 없고 깨진 것이 보이는 것은 올리기 한 번으로 바뀌고, 알 수 없는 것은 한 시간이 지날 때까지 그대로다. 저장소에 그 객체가 있을 때와 없을 때, 꼴 스물아홉 | `TestWhatTheNextUploadDoesWithACopy` |
| 놓은 것은 그 commit이다 | `TestWhatIsPlacedIsTheCommit` |
| 게시해 보는 것은 저장소, ref, 기다리는 것을 바꾸지 않고 남기는 것이 없다. disk가 차면 5xx다 | `TestTheQuestionLeavesNothing` |
| pack이나 index의 어느 글자가 바뀌든, 검사하지 않은 server도 게시할 수 있거나 깨진 것이 disk에 보인다 | `TestADamagedLetterShows` |
| git에 묻는 동안 `staging/`의 잠금은 비어 있다 | `TestTheQuestionIsAskedWithoutTheLock` |
| 게시는 쓰는 것이 온전한지 본다 | `TestAPackThatLacksAFileIsNotPublished` |
| git이 답하지 않으면 아무것도 바뀌지 않는다 | `TestAQuestionWithoutAnAnswer`(앞의 `TestARepositoryThatCannotBeAsked`) |
| 객체가 잘못되었으면 git이 무엇이라고 하든 422다(쉰셋) | `TestAMalformedObjectIsRefused` |
| pack이 맞지 않으면 422다 | `TestAPackThatDoesNotHoldTogetherIsRefused` |
| 여기의 탈은 세 번 가운데 언제 나든 5xx이고, 아무것도 남지 않는다 | `TestAFaultHereIsNotTheSenders` |
| 보지 않고 받은 것은 다른 일이 읽는 자리에 없고 바로 지워진다. 세 번 모두 크기의 한도를 받는다 | `TestWhatNobodyLookedAtIsNowhere`, `TestRestoreChecksTheRawTreeAsTheDoorDoes`(되돌리기) |
| 끝까지 듣지 못한 말과 죽은 git은 거부가 아니다 | `TestAnAnswerThatIsNotWholeRefusesNothing`, `TestHowGitFailed` |
| 저장소가 잃은 것은 올린 쪽의 탓이 아니다 | `TestWhatTheRepositoryLostIsNotTheSenders` |
| 게시 전의 다시 검사는 그대로다: 이 process가 검사하지 않은 것은 검사하고 게시한다 | `TestWhatTheNextUploadDoesWithACopy`, `TestWhatWaitedOverARestartIsCheckedBeforeItIsPublished`(database) |

위 절의 `TestAPackAsItWasWritten`은 그것이 보던 함수와 함께 없어졌다: 보던 것은 `TestWhatTheNextUploadDoesWithACopy`와 `TestADamagedLetterShows`가 결과로 본다. `CheckAgain`, `Checked`, `check`와 `service.go`는 `014164f`와 글자까지 같다.

**`gitexec`의 `OK`는 Worker도 쓴다**(`worker/configsync`에서 가진 revision인지 묻는 곳 하나, 부르는 쪽 둘). 죽은 git을 "없다"로 듣던 것이 이제 오류다. 적용하는 쪽은 그 한 번의 보기를 `apply.failed`로 끝내고 아무것도 쓰지 않으며, 다음 간격에 다시 본다: 그 보기의 다른 git이 죽었을 때와 같다. 충돌을 푸는 명령은 틀린 안내 대신 git의 오류로 끝나고, 파일과 충돌은 그대로다(`TestAGitThatIsKilledDoesNotSayTheRevisionIsLost`, `TestAConflictStaysWhenGitIsKilled`). Windows에서는 죽은 것과 스스로 끝난 것을 가르지 못한다(`NOT_VERIFIED`).

**만드는 동안 찾은 것.** (1) 객체도 잘못되고 pack도 맞지 않는 것을 여기의 탈로 답했다: 첫 실행이 객체에서 멈춰 pack의 말이 나오지 않는다. 이제 pack의 말은 객체를 보지 않은 실행의 것만 듣는다. (2) 게시는 저장소가 가진 객체를 기다리는 것에서 읽지 않는다. 그런 객체가 깨진 것은 그것을 검사한 server만 게시할 수 있었고 다시 올려도 그대로였다. `-race`의 실행에서 `TestADamagedLetterShows`가 찾았다. 742 byte의 pack에서 byte마다 bit 둘을 바꿔 보면 1,484번 가운데 고치기 전에는 23번이 그랬고, 고친 뒤에는 없다(1,056번은 게시할 수 있고 428번은 깨진 것이 보인다). (3) 변형이 test가 없던 것 셋을 찾았다: 잠금을 쥔 채 git에 묻는 것, index가 pipe인 것, 게시가 쓰는 것을 보지 않는 것.

고치기 전의 제품 code(`014164f`)에 새 test를 돌렸다. 열하나 가운데 열이 **실패했다**: `TestWhatTheNextUploadDoesWithACopy`, `TestWhatIsPlacedIsTheCommit`, `TestAMalformedObjectIsRefused`, `TestAPackThatDoesNotHoldTogetherIsRefused`, `TestAFaultHereIsNotTheSenders`, `TestWhatNobodyLookedAtIsNowhere`, `TestAnAnswerThatIsNotWholeRefusesNothing`, `TestWhatTheRepositoryLostIsNotTheSenders`, `TestHowGitFailed`, `TestAGitThatIsKilledDoesNotSayTheRevisionIsLost`. 통과한 하나는 앞의 판도 맞던 것을 지키게 하는 것이다(`TestAConflictStaysWhenGitIsKilled`). `TestHowGitFailed`는 앞의 code에 있는 `OK`의 부분만 돌렸다. 칸이 모두 결함은 아니다: 앞의 판에서 한 번 돌던 git이 이제 세 번 돌고, 기대하는 끝이 달라진 칸이 있다. `TestTheQuestionLeavesNothing`, `TestTheQuestionIsAskedWithoutTheLock`, `TestADamagedLetterShows`, `TestAPackThatLacksAFileIsNotPublished`와 고쳐 쓴 앞의 test는 앞의 code에서 돌리지 않았다: 앞의 code에 없는 것을 부르거나 보는 것이 거기에 없다. 지금은 모두 통과한다.

모두 Mac 1, `1803b82`. 다른 agent들의 일이 함께 돌아 걸린 시간은 견줄 수 없다.

| 무엇 | 결과 |
|---|---|
| `go test -race`: `configrepo`, `gateway`, `dirlock`, `gitexec`, 한도 40분 | 통과. `configrepo` 혼자 1,414초, 시작할 때의 load 67 |
| 같은 실행의 `worker/configsync` | **처음에 실패**: test 넷(`TestAnApplicationThatFailsIsTriedAtTheInterval`, `TestAnApplicationIsNoChangeOfTheDirectory`, `TestAPublicationOnAMovedHeadIsTriedAgainSoon`, `TestASaveDuringTheLookAfterAnApplication`). 모두 정해진 시간 안에 몇 번이 있었는지를 센다. load가 11–20으로 내려간 뒤 package 전체를 다시 돌려 통과: 176개 통과, 0개 실패, 368초. 그 넷만 앞의 code와 지금의 code로 번갈아 세 번씩 `-race`로 돌리면 모두 통과하고 걸린 시간도 같다(13–16초) |
| `go test ./...`, 한도 30분 | 788개 통과, 8개 건너뜀, **1개 실패**: `TestAPublicationOnAMovedHeadIsTriedAgainSoon`(위의 넷 가운데 하나, 시작할 때의 load 70). `worker/configsync` 전체를 다시 돌려 통과: 176개, 256초. 아래의 통합 실행은 이 test들을 모두 다시 돌렸고 실패가 없다 |
| 통합 test 전체(`scripts/test-integration.sh`), 한도 60분 | 통과: 928개 통과, 8개 건너뜀, 0개 실패. 1,983초, 시작할 때의 load 64. `configrepo` 혼자 870초 |
| Linux container(Compose의 image와 사용자, network 없음), git 2.49.1: `configrepo`와 `gitexec`의 test 전체 | 통과: 203개와 6개 통과, 10개 건너뜀(다른 사용자나 작은 tmpfs가 있어야 하는 것과 재는 것: `linux.sh`의 몫이다), 0개 실패. 85초와 3초 |
| `go vet ./...`, darwin·linux·windows, `integration`이 있을 때와 없을 때. `go build ./...` | 모두 통과 |
| `make docs-check contract-check contract-breaking`, `validate_bundle.py`, 보존의 검사, gitleaks(`c199249`부터) | 모두 통과. 계약에 breaking change가 없다 |
| 등록의 규칙 검사(`registry_rules_check.py`) | 앞과 같은 하나를 찍는다: BL-319 앞의 번호가 이 branch에 없다. main을 합치면 다시 본다 |

**변형**([mutations.txt](mutations.txt)): 이 판이 바꾼 함수와 `gitexec`의 것 68개를 돌렸고 모두 test가 잡는다. 나머지 228개는 그 함수가 앞의 판과 같아 다시 돌리지 않았다. `service.go`와 `worker.go`의 열아홉도 그렇다. **296개를 한꺼번에 돌리지는 않았다.**

**늘 거부되는 pack의 값**(올리기 하나를 다섯 번씩 두 차례, 차례마다의 가운데 값, 괄호는 processor의 시간. head는 파일 1,900개, load 60–74. 출력은 [waiting_usable.txt](waiting_usable.txt)):

| 보낸 것 | 앞의 판 `014164f` | 지금 |
|---|---|---|
| 작은 것 | 51, 33ms (0.02초) | 142, 113ms (0.10초) |
| 한도에 닿는 15 MiB, 파일 열다섯 | 151, 147ms (0.12초) | 633, 594ms (0.41초) |
| 객체 49,000개, 6.5 MiB | 149, 165ms (0.12초) | 473, 494ms (0.39초) |
| 0.1 MiB인데 풀면 62 MiB | 230, 234ms (0.21초) | 680, 653ms (0.59초) |
| 15 MiB, pack 자체도 맞지 않는다(git이 두 번) | 156, 129ms (0.12초) | 433, 396ms (0.31초) |

거부 하나에 git이 많으면 세 번 돌고 저장소의 head를 한 번 읽는다: 큰 것은 앞의 2.5–3.5배, 작은 것은 네댓 배(0.1초)이고, 받아들이는 올리기보다 싸다(파일 1,900개를 받아들이는 데 load 70에서 5–7초, 비밀 검사는 빼고). 모두 그 요청의 차례 하나(전체 4개)와 2분 안이다. **있던 것을 읽고 게시해 보는 값**은 같은 load에서 파일 셋이면 0.1–0.2초, 1,900개(풀어서 15 MB)면 0.5–1.0초이고, 올리기마다 새것에 한 번, 있던 것이 새것과 다르면 한 번 더다. 거부된 것의 disk는 도는 동안 pack 하나(16 MiB까지)를 두 벌 더 쓴다: 보지 않고 받은 것과, git이 거부하고 두고 간 것이다. 요청이 끝나면 모두 지워진다.

돌리지 않은 것: CI, Windows에서의 실행(`NOT_VERIFIED`), 두 PC의 경로. `linux.sh` 전체(검사의 자리는 바뀌지 않았다). git은 2.56.1과 2.49.1만 써 보았다.

### 기다리는 commit, 지금의 판
같은 commit이 다시 오면 **거기 있는 것이 어떤지 아무에게도 묻지 않는다**. 방금 검사한 것을 요청의 빈 directory에 게시해 보고, 새 파일을 먼저 모두 넣은 다음에 있던 파일을 내놓는다. 올라온 pack을 받아들일지는 git이 한 번 보고 정하고, 거부했을 때 누구의 탓인지는 server가 그 pack을 직접 읽어 정한다. 게시는 그 revision 전체를 저장소에서 읽은 뒤에 끝난다(ADR-014의 "정한 것" 6).

| 규칙 | test |
|---|---|
| 올리기 한 번으로 어떤 꼴이든 방금 보낸 것이 되고 게시된다. 꼴 서른일곱, 저장소에 그 객체가 있을 때와 없을 때, 제때 온 것과 시간이 지났는데 정리되지 않은 것과 directory의 시각이 몇 해 앞선 것(222칸) | `TestOneUploadMendsEveryForm` |
| 게시할 수 있던 것은 고치는 모든 걸음에서 게시할 수 있다: 거기서 process가 끝나도, 거기서부터 `staging/`에서 아무것도 이름을 바꿀 수 없어도, 기다리는 것을 물은 git이 죽어도. 게시할 수 없던 것은 다음 올리기 뒤에 게시할 수 있다(꼴 서른일곱, 둘씩) | `TestNothingIsTakenAwayWhileItIsMended`, `TestAGoodOneOutlivesACrash`, `TestNothingCanBeRenamed` |
| 새 파일이 모두 올 때까지 있던 것은 모두 있고, index는 제 pack보다 먼저 오지 않는다. 왔다는 것을 disk에 쓰게 한 뒤에 있던 것이 나간다. 나가는 것은 옮기고, 잠금을 쥔 동안 지우지 않는다. 걸음마다 잠금을 쥐고 있다 | `TestHowItIsMended` |
| 새 파일 가운데 하나라도 오지 못하면 아무것도 나가지 않는다 | `TestANewFileDoesNotCome` |
| 게시와 검사가 읽는 동안 고쳐도 그 게시와 검사는 끝난다 | `TestItIsMendedWhileItIsPublished`, `TestTheSameCommitAgainWhileItIsPublished` |
| 게시해 본 것과 byte까지 같은 것만 들어가고, 끝에 그 자리에 있는 것도 그것이다 | `TestWhatIsMendedIsWhatWasChecked`, `TestWhatIsPlacedHasItsObjects`, `TestWhatIsPlacedIsTheCommit` |
| pack이나 index의 어느 글자가 바뀌었어도 다음 올리기가 고친다 | `TestADamagedLetterIsMended` |
| `staging/`의 잠금을 쥔 동안 git은 돌지 않는다. 모든 꼴과, 아무것도 기다리지 않을 때 | `TestNoGitRunsUnderTheLock` |
| 게시해 보는 것은 저장소, ref, 기다리는 것을 바꾸지 않고 남기는 것이 없다. 그 revision을 저장소에 있던 것까지 읽는다 | `TestTheTrialLeavesNothing`, `TestTheTrialReadsTheRevision` |
| symlink는 따라가지 않는다. 뒤에 있는 것은 이름, byte, mode, 시각이 모두 그대로다(directory 셋: `0700`, `0500`, `0755`, 그리고 `0600`인 파일). 옮기거나 지우지 못했을 때도 그렇다. 시간이 지난 뒤의 정리는 link만 치운다. 객체의 파일이 있을 자리의 link는 읽지 않고, 온 파일이 대신한다 | `TestALinkInWhatWaitsIsNotFollowed`, `TestALinkThatDoesNotGoIsNotFollowed`, `TestContentsReadsThroughNoLink`, `TestALinkToAPackGivesWay`, `TestWhatIsLeftAndIsNoDirectoryGoes` |
| 옮길 수 없는 것이 있으면 답은 5xx이고, 다른 것은 모두 나간다. 거듭 올려도 그것과 방금 온 것뿐이고, 내내 게시할 수 있다 | `TestWhatCannotGoDoesNotAddUp` |
| 게시는 저장소에 있던 것까지 읽은 뒤에 끝난다. 잃었거나 깨진 것이 있으면 503이고 revision, head, 거부의 감사 기록이 생기지 않으며, commit은 그대로 기다리고, 같은 `Idempotency-Key`가 뒤에 게시한다. 되돌리기도 같다 | `TestAPublicationReadsTheWholeRevision`, `TestAPublicationThatDoesNotNeedWhatWasLost`, `TestWhatTheRepositoryLostIsNotPublished`(database), `TestWhatTheRepositoryLostOverHTTP`(database) |
| server가 읽는 것은 git이 스스로 거부한 뒤뿐이다. 받아들인 것, 죽은 git, 시작하지 못한 git에서는 읽지 않고, 읽은 것이 받아들이게 하는 일은 없다 | `TestTheReaderIsAskedOnlyAfterARefusal`, `TestAGitThatDoesNotStartRefusesNothing` |
| git이 무엇이라고 하든 그 말로는 422가 되지 않는다. 올리기와 되돌리기, 말 열아홉 | `TestAPackIsNotRefusedInAnyWords`, `TestAnAnswerThatIsNotWholeRefusesNothing` |
| 객체가 잘못되었거나 pack이 맞지 않으면 422다 | `TestAMalformedObjectIsRefused`, `TestAPackThatDoesNotHoldTogetherIsRefused` |
| 여기의 탈은 5xx다. 거부된 것은 어디에도 남지 않는다 | `TestAFaultHereIsNotTheSenders`, `TestWhatIsRefusedIsNowhere` |
| 앞의 revision에 있던 객체, 저장소가 잃은 객체, 없던 객체를 가른다 | `TestWhatAnOlderRevisionHadIsNotTheSenders`, `TestWhatTheRepositoryLostIsNotTheSenders` |
| 읽는 쪽의 git이 답하지 않거나 시간이 다하면 누구의 탓이라고도 하지 않는다 | `TestAReaderWithoutItsGitRefusesNothing`, `TestAReaderThatIsStoppedSaysNothing`, `TestAnAnswerAboutTheKinds` |
| 한도에 닿는 가장 나쁜 pack(객체의 수, 푼 크기, delta의 깊이와 크기)을 시간과 memory 안에서 읽고, 어떤 입력에도 panic하지 않는다 | `TestTheWorstPacksAreRead`, `TestADelta`, `TestReadPack`, `TestTheEdgesOfACommit`, `TestAPackThatIsDamagedOnItsWayBackIsNoRefusal` |
| 아무렇게나 만든 pack에서 git과 server의 읽기가 어긋나지 않는다(정한 seed로 300개. `AEOS_TEST_PACKS=<seed>,<수>`로 길게) | `TestTheReaderAgreesWithGit` |
| 객체가 온전한데 새 기록이 오지 않으면 있던 기록은 무엇이든 그대로다 | `TestARecordThatDoesNotComeChangesNothing` |
| 상태 스물여섯에 일 서른다섯, 910칸 모두 | `TestWhatBecomesOfAWaitingCommit` |

**소유자가 볼 것: 같은 commit을 다시 올리면 무엇이 없어지는가.** *없어지는 것*은 둘이다. 같은 객체를 담은 두 번째 사본(있던 pack, index, 낱개의 객체)과, `objects/` 안에 있던 그 commit의 것이 아닌 파일이다. 앞의 판은 그 commit을 게시할 수 있는 동안 뒤의 것을 두었다. *없어지지 않는 것*은 commit이다: 방금 검사한 같은 객체가 모두 들어온 뒤에야 있던 것이 나가므로, 모든 걸음에서 제 이름으로 있고 게시할 수 있던 것은 내내 게시할 수 있다. 게시할 수 있는 기록은 시각까지 그대로다. ADR-014의 "승인 뒤에 더한 것"에도 같은 것을 적었다. 승인된 글은 고치지 않았다.

**있던 test가 기대하던 것이 바뀐 곳.** 앞은 `58252b0`의 것이다. 꼴이나 상태를 뺀 곳은 없다.

| test | 앞에서 기대한 것 | 지금 기대하는 것 | 까닭 |
|---|---|---|---|
| `TestWhatBecomesOfAWaitingCommit`: 객체가 없다, 깨졌다, index가 없다 | 다시 오면 새것과 새 한 시간 | 다시 오면 객체는 새것, 시각은 처음 그대로 | 멀쩡한 기록은 시각을 지킨다(이 변경 전의 build와 같다) |
| 같은 표: 열 수 없는 객체 | 다시 와도 503, 그대로 | 다시 오면 고쳐진다, 시각은 처음 그대로 | 있던 것을 읽을 필요가 없다 |
| 같은 표: 새 상태 "낱개의 객체" | (없던 줄) | 다시 오면 방금 온 pack이 된다 | 꼴이 다른 멀쩡한 것도 표에 둔다 |
| 같은 표: 일 "있던 것이 비켜난 때에 process가 끝난다" | commit이 없다 | (그런 때가 없다) "객체가 온전해진 때에 끝난다": 고쳐져 있다 | commit이 이름을 잃는 순간이 없어졌다 |
| 같은 표: 일 "검사한 뒤로 git을 시작할 수 없다" | 있던 것을 물을 git이 없다. 온전한 것은 받아들인다 | 그 뒤로 git을 부르지 않는다(불리면 적힌다) | 앞의 것은 git이 불렸는지를 적지 않았다 |
| `TestAFailedPublicationAndTheSameCommitAgain`, 일곱 줄 | 게시할 수 있으면 있던 pack과 시각, 없으면 새것과 새 한 시간 | 모두 새것과 처음의 시각 | 게시할 수 있는지를 묻지 않는다 |
| `TestTheSameCommitAgainWhileItIsPublished` | 다른 pack이 와도 객체의 파일이 그대로 | 게시는 모두 되고, 끝에 있는 것은 둘 가운데 하나이고 온전하다. 온 수만큼 고쳤다 | 같은 까닭 |
| `TestAnotherListOfTheSameCommit` | 다른 pack이 와도 그대로 | 온 것이 되고, 앞의 것도 뒤의 것도 게시된다 | 같은 까닭 |
| `TestAQuestionWithoutAnAnswer`, 기다리는 것을 묻는 줄 다섯 | 503 `store.unreadable`, 그대로 | 받아들이고 고친다. git이 불리지 않았다는 것도 본다 | 기다리는 것을 묻지 않는다. 새것을 묻는 줄은 그대로이고 한 줄을 더했다 |
| `TestAGoodOneOutlivesACrash` | 걸음 셋에서 객체가 글자까지 그대로 | 걸음 넷에서 다른 server가 게시할 수 있다 | 걸음이 바뀌었다 |
| `TestNeitherGetsItsPlace` → `TestNothingCanBeRenamed` | 둘 다 이름을 못 받으면 commit이 없다(422) | commit은 제 이름으로 있고, 게시할 수 있던 것은 게시된다 | 더 엄하다: 앞의 끝이 결함이었다 |
| `TestAPackThatIsAPipeIsNotWaitedFor` | 503, pipe가 그대로 | 받아들이고, 파일이 그 자리에 선다. pipe는 여전히 열지 않는다 | 늘 고친다 |
| `TestWhatTheNextUploadDoesWithACopy`, `TestADamagedLetterShows`, `TestTheQuestionIsAskedWithoutTheLock`, `TestTheQuestionLeavesNothing` | 있던 것을 판단하는 함수가 무엇이라고 하는가 | `TestOneUploadMendsEveryForm`, `TestADamagedLetterIsMended`, `TestNoGitRunsUnderTheLock`, `TestTheTrialLeavesNothing` | 판단이 없어졌다. 꼴 스물아홉은 모두 옮겼고 여덟을 더했다 |
| `TestAPackIsRefusedInKnownWordsOnly` → `TestAPackIsNotRefusedInAnyWords` | 멀쩡한 pack에 git이 아는 말 여덟을 하면 422 | 모두 5xx. 아는 말이 아니던 것은 5xx 그대로 | 말은 증거가 아니다. 말 넷과 되돌리기를 더했다 |
| `TestAnAnswerThatIsNotWholeRefusesNothing`, "그렇게 말하고 끝난다" | 멀쩡한 pack인데 422 | 5xx | 같은 까닭 |
| `TestAFaultHereIsNotTheSenders`: 잘못된 pack에 memory나 자리가 모자란다 | 5xx | 422 | server가 잘못을 직접 읽었다 |
| 같은 test: 둘째와 셋째 실행의 줄 여덟 | 5xx | (그 실행이 없다. 첫 실행의 줄은 남고 잘못된 것과 깨진 것의 줄로 옮겼다) | git은 한 번 돈다 |
| `TestWhatNobodyLookedAtIsNowhere` → `TestWhatIsRefusedIsNowhere` | 세 번 돌고, 보지 않는 실행은 따로 쓴다 | 한 번 돌고, 엄격하고 한도가 있으며, 아무것도 남지 않는다 | 같은 까닭 |
| `TestHowGitFailed` | 줄 아홉에 "들은 말이 온전한가"의 칸 | 줄 아홉 그대로, 그 칸만 없다 | 그 칸을 쓰는 곳이 없어졌다 |
| `TestAConflictStaysWhenGitIsKilled` | 명령이 실패한다 | 명령이 git의 오류로 실패한다 | "이 PC에 없다"는 말로 실패해도 통과했다 |
| `TestAGitThatDoesNotStartRefusesNothing` | 거부가 아니다 | 오류이고, 거부가 아니고, 누구의 탓인지 묻지도 않는다 | 오류 없이 끝나도 통과했다 |

**시험의 시간.** `go test`의 한도는 package마다 600초이고 CI의 macOS는 processor가 셋이다. Mac 1에서 셋으로(`GOMAXPROCS=3`) 재면 `internal/configrepo`가 main에서 137초, 이 판의 처음 test로 902초였다. 한도, Makefile, workflow는 그대로 두고 **같은 일을 한 번만 하게** 했다: 366초(load 17–28), 마지막 commit들의 test로 393초(load 28–46), 리뷰 15차 뒤의 test로 392초(load 28–35). 앞과 뒤의 이름을 하나씩 대어 보았다: test 234개와 그 안의 칸 2,031개가 모두 있고 결과도 같다(그 뒤에 test 하나와 칸 넷을 더했다: 아래 "변형").

| 한 번만 하는 것 | 더는 되풀이하지 않는 것 | 같다는 것을 무엇으로 보았나 |
|---|---|---|
| 모든 test가 시작하는 revision 셋 | test마다 새로 만드는 것 | 만든 것을 복사한다. 바꾸는 것은 저마다의 사본이다 |
| 보낸 것을 검사하고 게시해 보는 것(git 열셋) | `TestNothingIsTakenAwayWhileItIsMended`의 걸음마다, `TestWhatBecomesOfAWaitingCommit`의 칸마다 다시 검사하는 것. 앞의 것은 꼴마다 하나, 뒤의 것은 상태마다 둘(두 commit 하나씩)이 처음부터 끝까지의 올리기이고, 나머지는 검사한 것이 들어가는 데(`Store.goesIn`)서 시작한다 | 앞의 것은 1,366곳 모두에서 처음부터의 올리기를 나란히 돌려 기다리는 것, 저장소, 답을 견주었다: 다른 곳이 없다. 뒤의 것은 910칸을 처음부터의 올리기로도 돌렸다: 모두 통과. `TestOneUploadMendsEveryForm`의 222칸은 모두 처음부터의 올리기다 |
| process가 끝난 자리의 상태를 게시하고 다시 올리는 것 | 이름을 바꿀 수 없게 막힌 걸음 644개 가운데, process가 끝난 때와 이름, mode, byte가 모두 같은 566개를 다시 게시하고 올리는 것. 78개는 다르므로 돌린다 | 걸음마다 이름, mode, byte를 견준다(처음에는 byte만 견주려 했고, 그것은 같은 상태가 아니다) |
| test의 가짜 scanner를 시험하는 것 | 저장소를 여는 때마다(수천 번) 하는 것. 진짜 scanner와, 다르게 구는 scanner의 시험은 그대로다 | 가짜는 늘 같은 것이다 |

그 밖에는 git의 예제 hook을 복사하지 않고, 나누어 쓰는 것이 없는 test 108개를 나란히 돌린다. 시계, memory, 환경변수, package의 변수를 쓰는 test는 앞처럼 혼자 돈다. 이 일을 하다가 아무것도 보지 않던 확인 하나를 찾아 고쳤다: "검사한 적 없는 server는 게시하기 전에 검사한다"가 server를 여는 때의 scanner 시험까지 세고 있었다.

**고치기 전에는.** 제품 code `58252b0`에 지금의 test를 돌렸다: 바뀐 test 파일 여덟의 것 모두, 일흔일곱. 앞의 code에 없는 함수는 이름만 이어 build했고(부르면 없다는 오류다), pack을 읽는 새 파일(`sent.go`)은 지금의 것을 옆에 두었다: 앞의 code는 그것을 부르지 않는다. **29개 실패, 47개 통과, 1개는 재는 것이라 돌지 않는다.** 한꺼번에 돌린 실행은 `TestAPackThatIsAPipeIsNotWaitedFor`에서 멈췄다: 앞의 code는 pipe를 그대로 두고, test가 견주려고 스스로 그것을 열었다. 지금은 열기 전에 파일의 종류를 보고 바로 실패한다. 끝나지 않은 둘은 따로 돌려 합쳤다. 이 실행은 `cdeaecc`의 test로 했다: 그 뒤의 test는 위의 "시험의 시간"과 아래의 "변형"에 적은 만큼 다르다.

실패가 모두 결함의 증거는 아니다. 셋으로 가른다.

| 앞의 code의 결함이 드러난 것 | 실패한 줄 | 무엇이 드러났나 |
|---|---|---|
| `TestNothingIsTakenAwayWhileItIsMended` | 74 가운데 54 | 26줄은 고치는 도중에 process가 끝나면 그 commit이 없다. 나머지 28줄은 그 걸음이 앞의 code에 없는 것이다 |
| `TestNothingCanBeRenamed` | (줄이 없다) | 이름을 바꿀 수 없게 되면 commit이 기다리지 않는다 |
| `TestOneUploadMendsEveryForm` | 222 가운데 169 | 24줄: 읽지 못하는 것이 있으면 다시 올려도 5xx이고, 시간이 지난 뒤에도 그렇다. 나머지는 아래 둘째 표의 것이다(다른 pack을 그대로 두었다, 새 시각을 주었다) |
| `TestALinkInWhatWaitsIsNotFollowed` | 27 가운데 11 | 둘은 link 뒤의 것이 바뀌었다. 나머지는 답이나 게시가 다르다 |
| `TestAPublicationReadsTheWholeRevision` | 12 모두 | 저장소가 잃었거나 깨진 revision이 게시된다. 게시와 되돌리기 모두 |
| `TestAPackIsNotRefusedInAnyWords` | 39 가운데 9 | 여덟은 멀쩡한 pack이 git의 말 때문에 422. 하나는 되돌리기의 답 |
| `TestAnAnswerThatIsNotWholeRefusesNothing`, `TestAPackThatIsDamagedOnItsWayBackIsNoRefusal` | 6 가운데 1, 하나 | 멀쩡한 pack이 422 |
| `TestWhatAnOlderRevisionHadIsNotTheSenders` | 3 가운데 1 | 저장소가 잃은 객체가 올린 쪽의 탓(422)이 된다 |
| `TestACommitWithAnotherHeader` | 하나 | git이 아는 말 없이 거부하면 잘못된 commit이 5xx |
| `TestAnAnswerAboutTheKinds` | 9 가운데 1 | 저장소의 너무 큰 객체가 올린 쪽의 탓(422)이 된다. 나머지 일곱은 아래 둘째 표의 것이다(오류의 분류) |

database가 있어야 하는 `TestWhatTheRepositoryLostIsNotPublished`와 `TestWhatTheRepositoryLostOverHTTP`는 게시를 고치기 전의 제품 code(`24b3b09`)에서 실패했다(콘솔의 게시, 되돌리기, HTTP. Worker의 길은 앞에서도 통과한다). `configsync`의 `TestAConflictStaysWhenGitIsKilled`와 `TestAGitThatIsKilledDoesNotSayTheRevisionIsLost`는 바꾼 code에서 실패하는 것을 보았다.

| 기대가 바뀌었거나 그 걸음이 앞의 code에 없어 실패한 것 | 까닭 |
|---|---|
| `TestWhatBecomesOfAWaitingCommit`(910칸 가운데 62), `TestAFailedPublicationAndTheSameCommitAgain`, `TestTheSameCommitAgainWhileItIsPublished`, `TestAnotherListOfTheSameCommit`, `TestAQuestionWithoutAnAnswer`, `TestAPackThatIsAPipeIsNotWaitedFor`, `TestAFaultHereIsNotTheSenders`(세 줄) | 위의 표에 앞과 지금의 기대가 있다 |
| `TestHowItIsMended`, `TestANewFileDoesNotCome`, `TestAGoodOneOutlivesACrash`, `TestWhatIsMendedIsWhatWasChecked`, `TestADamagedLetterIsMended`, `TestTheTrialLeavesNothing` | 보는 걸음이나 부르는 함수가 앞의 code에 없다 |
| `TestNoGitRunsUnderTheLock`(일곱 줄) | 읽지 못하는 것을 다시 올려 5xx를 받은 줄이다. 앞의 code도 잠금을 쥐고 git을 부르지는 않았다. 부르게 고친 code에서는 실패한다(변형 "git is asked under the lock") |
| `TestTheReaderIsAskedOnlyAfterARefusal`, `TestWhatIsRefusedIsNowhere` | server가 읽는 걸음이 앞의 code에 없고, git이 세 번 돌던 것이 한 번이 되었다. 답은 같다 |
| `TestAReaderWithoutItsGitRefusesNothing`(여섯 줄), `TestTheTrialReadsTheRevision` | 앞의 code는 죽게 한 그 git을 돌리지 않는다. 뒤의 것은 답이 5xx로 같고 분류만 다르다 |

| 새 test인데 앞의 code에서도 통과하는 것 | 까닭 |
|---|---|
| `TestItIsMendedWhileItIsPublished` | 앞에서도 맞던 것을 지킨다: 앞의 code는 멀쩡한 사본을 건드리지 않아 게시와 부딪칠 일이 없었다. 늘 고치게 되어 필요해졌다 |
| `TestAPublicationThatDoesNotNeedWhatWasLost` | 앞에서도 맞던 것을 지킨다: 저장소가 무엇을 잃었어도 그것이 필요 없는 revision은 게시된다 |
| `TestACommitWithAModuleBesideIt` | 앞에서도 맞던 것을 지킨다: 앞의 code에는 읽는 쪽이 없어 잘못 읽을 것도 없었다 |
| `TestADelta`, `TestReadPack`, `TestTheEdgesOfACommit`, `TestTheWorstPacksAreRead`, `TestAReaderThatIsStoppedSaysNothing`, `TestTheReaderAgreesWithGit` | 앞의 결함을 보는 것이 아니다: 새로 만든 읽기 자체를 부른다. 앞의 code 옆에 놓인 지금의 파일을 부른 것이라, 통과는 앞의 code에 대해 아무것도 말하지 않는다 |

모두 Mac 1. 다른 agent의 일이 함께 돌아 걸린 시간은 견줄 수 없다.

제품 code는 `16da457`부터 그대로이고(그 commit은 두 함수를 나누기만 했다), 그 뒤의 commit 넷(`8c1b7af`까지)은 test만 바꾼다. 어느 commit에서 돌렸는지는 줄마다 적는다.

| 무엇 | 결과 |
|---|---|
| `go test ./...`, 한도 30분, `f4d49c4` | 통과: 813개 통과, 9개 건너뜀, 0개 실패, 375초. `configrepo` 혼자 355초(227개와 그 안의 칸 2,034개 통과, 8개와 한 칸 건너뜀) |
| `go test -race`: `configrepo`, `gateway`, `dirlock`, `gitexec`, 한도 40분, `16da457` | 통과: 303개 통과, 8개 건너뜀, 0개 실패, 446초. `configrepo`만 `f4d49c4`에서 다시: 통과, 439초 |
| 통합 test 전체(`scripts/test-integration.sh`), 한도 60분, `16da457` | 통과: 953개 통과, 9개 건너뜀, 0개 실패, 1,602초. `configrepo` 혼자 678초. 게시와 되돌리기의 실패를 PostgreSQL에 대어 보는 `TestWhatTheRepositoryLostIsNotPublished`, `TestWhatTheRepositoryLostOverHTTP`가 들어 있다 |
| processor 셋(`GOMAXPROCS=3`), `configrepo`, `5343f6d` | 통과, 393초(load 28–46). `16da457`의 test로는 366초(load 17–28)였다. 그 뒤로 test 하나와 칸 넷이 늘었다 |
| Linux container(Compose의 image와 사용자, network 없음), git 2.49.1: `configrepo`와 `gitexec` 전체, `5343f6d` | 통과: 227개와 6개 통과, 11개 건너뜀(다른 사용자나 작은 tmpfs가 있어야 하는 것과 재는 것), 0개 실패. 58초와 3초. `8c1b7af`가 고친 둘은 그 commit으로 다시 돌렸다: 통과, 건너뛴 칸 없음 |
| [linux.sh](linux.sh)(진짜 gitleaks 8.30.1, 찬 tmpfs, 다른 사용자, memory, 넷을 동시에), `f4d49c4` | 통과, 453초. 줄마다의 판정이 [linux.txt](linux.txt)와 모두 같다: 져야 하는 변형은 졌다. 사본의 최대는 209 MiB로 셈 안이다. descriptor가 모자란 gitleaks의 스무 번 가운데 19번은 온전히 보고 받아들였고, 파일을 빠뜨린 한 번은 거부했다 |
| container에 이 Mac의 directory를 붙인 자리(Docker Desktop의 bind mount), 손으로 한 번: 고치기의 test 일곱, `8c1b7af` | 여섯 통과, 하나 건너뜀, 0개 실패(칸 234개 통과, 92개 건너뜀), 118초. **걸음마다 process가 끝나는 것은 모든 꼴에서 보았다. 이름을 바꿀 수 없게 막힌 것은 여기서 보지 못했다**: 이 자리에서는 나중에 준 mode가 이름 바꾸기를 막지 않아 막을 방법이 없다(따로 재었다: 처음부터 `0500`으로 만든 directory는 스무 번 모두 막고, `0700`으로 만들어 `0500`으로 바꾼 것은 스무 번 모두 막지 않는다). 처음 돌렸을 때 `TestNothingCanBeRenamed`가 그래서 실패했고, 이제 그것을 먼저 물어 건너뛴다(CI에서는 건너뛰지 않고 실패한다). 막힌 것은 macOS와 Linux의 tmpfs에서 보았다. 읽지 못하는 꼴 셋도 이 자리에서는 만들 수 없어 건너뛴다 |
| 무작위 비교를 길게(`TestTheReaderAgreesWithGit`), `f4d49c4` | Mac의 git 2.56.1로 6,000개(seed 20261229), container의 git 2.49.1로 6,000개(seed 20261230): 어긋난 것이 없다. 225초와 76초. 앞의 것은 거부 4,395, 받아들임 966, git은 받고 이 저장소의 규칙이 거부하는 것 216, git에 주기 전에 거부하는 것 423 |
| 고치는 동안 읽기: 쉬지 않고 고치는 옆에서 게시와 읽기 480번, `5343f6d` | 실패 0. 고친 것 1,122번. 저장소에 없는 test다(긴 부하) |
| `go vet ./...`, darwin·linux·windows, `integration`이 있을 때와 없을 때. `go build ./...`, `8c1b7af` | 모두 통과 |
| `make docs-check contract-check contract-breaking`, `validate_bundle.py`, 보존의 검사, gitleaks(`c199249`부터), `8c1b7af` | 모두 통과. 계약에 breaking change가 없다 |
| 등록의 규칙 검사(`registry_rules_check.py`) | 앞과 같은 하나를 찍는다: BL-319 앞의 번호가 이 branch에 없다. main을 합치면 다시 본다 |

**변형**([mutations.txt](mutations.txt)). 이 판이 바꾸거나 더한 함수의 것이 118개, 나머지가 233개다. **351개 모두 이름이 있는 test의 실패로 잡힌다**(리뷰 15차 뒤에 아홉이 늘었다. 아래). test의 시간을 줄인 뒤(`79f2702`)에 모두 다시 돌렸다: 변형마다 그것을 잡아야 할 test만이고, 전체 test를 한꺼번에 돌린 것은 아니다. 344개는 그대로 잡혔고 일곱이 남아 하나씩 보았다.

- *변형이나 고른 test의 잘못 셋*: 하나는 없어진 변수를 써서 build되지 않았고, 하나는 다른 줄을 바꾸고 있었고, 하나는 맞지 않는 test를 준 것이다(있던 test 둘이 잡는다).
- *test의 빠짐 셋*: 고치는 걸음이 바뀌면서 아무도 보지 않게 된 것이다. 기록의 자리에 있던 directory가 새 기록이 오지 않으면 돌아온다(`TestARecordThatDoesNotComeChangesNothing`을 더했다. 앞의 code에서도 통과한다: 맞던 것을 지킨다). 나가지 못한 가장 오래된 것은 온전하다(`TestTheOldestDoesNotGo`에 더했다). 읽을 때는 멀쩡하던 git이 옮길 때 다른 것을 담는다(`TestWhatIsPlacedIsTheCommit`에 줄 하나를 더했다).
- *load에 흔들리던 test 하나*: 잠금이 잡혀 있는지를 5ms의 한도로 물어, 바쁜 장비에서는 한도가 다한 것을 잡힌 것으로 보았다. 같은 방법으로 묻던 test 넷을 기다리지 않고 묻게 고쳤다(`dirlock.Try`).

그 전에는 113개를 한 번 돌렸다: 77개를 test가 잡았고, 27개는 판정 없이 끝났고, 9개는 build되지 않았다.

- *판정 없이 끝난 27개는 잡은 것으로 세지 않는다.* 그 변형을 보라고 고른 test를 모두 통과한 뒤, 목록의 test 전체를 돌리다가 script가 준 한도 900초에서 끊겼다. 출력을 남기지 않아 걸린 시간으로 안 것이다: 스물일곱 모두 976–1,303초로, 고른 test의 시간에 900초를 더한 것이다(load 70–160). 변형이 만든 멈춤은 보이지 않는다: 고른 test에서는 모두 끝났고, 다시 돌린 것은 57초 안에 끝났다. `mutations.py`는 그런 끝을 "detected"로 적고 있었고, 이제 `NO VERDICT`로 적고 성공으로 세지 않는다.
- 그 가운데 22개는 test를 더하거나 고친 뒤, 그것을 잡아야 할 test 한둘만으로 다시 돌려 잡힌다. 더한 것: `TestHowItIsMended`, `TestANewFileDoesNotCome`, `TestTheTrialReadsTheRevision`, `TestAnAnswerAboutTheKinds`, `TestACommitWithAnotherHeader`, `TestACommitWithAModuleBesideIt`, 객체의 꼴 셋, 잘못된 directory의 줄 넷, `TestADelta`의 줄 둘, link의 "시간이 지났는데 정리되지 않은 것". 하나는 있던 test(910칸의 표)가 잡는데 고른 것에 빠져 있었다.
- 하나는 code에서 그 조건 자체를 없앴다: 객체가 없을 때만 분류를 다르게 하던 예외다. 지금은 읽지 못한 것과 같은 `store.unreadable`이다.
- 넷은 어떤 입력에도 답이 같아 목록에서 뺐다. (1) 있는지 물을 수 없는 자리를 없다고 보는 것: 물을 수 없는 자리에서는 만들기도 이름 바꾸기도 실패해 똑같이 5xx이고 바뀌는 것이 없다. (2) 나가지 않는 파일을 지나치는 것: 끝에 그 자리에 있는 것을 보는 데서 걸려 같은 5xx다(답은 같아도 쌓이는 것이 다르다: 리뷰 15차 뒤로 code가 그렇게 하고, 처음 것에서 멈추는 쪽이 목록에 있다. 아래). (3) 풀리지 않는 pack을 여기의 탈로 보는 것: git에 주기 전의 검사가 같은 함수로 먼저 거부한다. (4) 이름을 한꺼번에 묻는 것: 답은 같고 한 번에 쥐는 memory만 다르다.
- build되지 않던 9개는 고쳐서 같은 방법으로 돌렸고 모두 잡힌다. 첫 실행 뒤에 code의 줄이 바뀐 일곱도 다시 돌렸다.
- 바뀐 함수 안에 있는데 처음의 113개에 빠져 있던 아홉을 뒤에 찾아 더했다.
- "왔다는 것을 disk에 쓰게 한다"는 그 걸음이 제자리에 있는지까지만 test가 본다. fsync가 하는 일 자체는 전원을 끊어야 보인다(`NOT_VERIFIED`).

`service.go`와 `worker.go`의 것 열아홉(database)은 `a89e97d`의 실행 그대로다: 그 뒤로 두 파일에서 바뀐 것은 주석 한 줄이다.

**값**(가짜 scanner. 설계할 때 만든 시제품으로 잰 것이고 load 25–37, 다섯에서 일곱 번의 가운데 값을 두 차례):

| 무엇 | 앞의 판 `58252b0` | 이 설계 |
|---|---|---|
| 올리기, 파일 셋 | 215, 236ms | 217, 235ms |
| 올리기, 파일 1,900개(pack 8.9 MB) | 3.2, 3.6초 | 2.5, 3.3초 |
| 같은 것을 다시, 파일 1,900개 | 3.2, 3.2초 | 2.3, 3.0초 |
| 게시, 파일 셋 가운데 하나가 바뀜 | 41, 44ms | 67, 76ms |
| 게시, 파일 1,900개, 처음 | 272, 273ms | 302, 402ms |
| 게시, 파일 1,900개 가운데 하나가 바뀜 | 45, 62ms | 159, 197ms |
| 거부, 작은 것 | 143, 201ms | 32, 36ms |
| 거부, 15 MiB | 675, 819ms | 208, 314ms |
| 거부, 객체 49,000개 | 475, 547ms | 224, 299ms |

게시가 더 걸리는 것은 revision 전체를 읽는 값이다. 그동안 쥐는 것은 그 scope의 database 잠금과 연결 하나다. 제품 code(`9dd81f3`)로 다시 잰 것은 [mending.txt](mending.txt)에 있다(파일 1,900개, load 19, 세 번. `AEOS_TEST_TIME=1`로 `TestTheTimeOfMending`): `staging/`의 잠금을 쥔 시간은 있던 것이 온 것과 같으면 15.0–16.4ms, pack은 같고 index가 version 1이면 44.9–55.9ms, 객체마다 파일 하나면 189.4–215.7ms이고, 처음 게시 326.6–381.7ms, 하나가 바뀐 게시 156.3–178.1ms다.

돌리지 않은 것: CI, Windows에서의 실행(`NOT_VERIFIED`. vet만 했다), 두 PC의 경로, 전원이 나가는 것. git은 2.56.1과 2.49.1만 써 보았다. `sent.go`가 git과 다르게 볼 수 있는 곳 하나를 안다: commit이 닿지 않는 directory의 `.gitmodules`처럼 git만 거부하는 것은 5xx다(거부하지 않는 쪽으로 어긋난다).

**독립 리뷰 15차와 그 뒤의 수정 (2026-12-29).** 본 것은 `28b9c75`다. *Antigravity*는 읽기만 했고 아무것도 돌리지 않았다. medium 하나(R15-1): 기다리는 commit의 `objects/`나 `objects/pack/`이 symlink이면, 올리기를 거부하면서도 link가 가리키는 것의 mode를 `0700`으로 바꾼다. low 하나(R15-2): 여기와 ADR-014의 시간이 [mending.txt](mending.txt)와 조금 다르다. 앞에서 온 low 둘은 backlog에 있다(BL-285, BL-086). *새 문맥의 Claude*는 low 둘을 냈다. L27: 옮길 수 없는 파일이 있으면 올릴 때마다 pack이 하나씩 는다. L28: 이름이 같은 directory 둘을 보는 test가 없다. 돌린 것은 `-race`(`configrepo`, `configspec`, `gitexec`, `configsync`, 맨 위의 test 185개), 무작위 pack 1,500개씩 두 seed, fuzz 40초, PostgreSQL test 여섯, 스스로 만든 변형 15개(14개가 잡혔고 남은 하나가 L28이다), 세 system의 vet, bundle 검사, gitleaks이고, 전체 test와 Linux·Windows에서 돌리는 것과 전원 차단과 CI는 하지 않았다. *Codex*는 공급자 쪽에서 막혀 판정을 내지 않았고 되풀이하지 않았다. **그래서 Codex가 14차에 낸 다섯은 고쳤지만 낸 쪽이 다시 보지 않았고, 형식으로는 아직 열려 있다.**

고친 것과, 새 test를 `28b9c75`의 `store.go`에 돌린 것:

| 무엇 | 고친 것 | 고치기 전의 code에서 |
|---|---|---|
| R15-1 | mode는 directory인 것을 안 뒤에만 준다. 같은 길에서 셋을 더 찾았다: 치우지 못한 link의 시각을 되돌리면 link 뒤의 것의 시각이 바뀌었고(지금은 directory일 때만), 있던 것을 견줄 때 link 뒤의 파일을 읽었고(지금은 읽지 않는다), 비켜 놓은 뒤 지우지 못한 link를 다음 정리가 따라가 잠금을 물었다(지금은 묻지 않고 link만 치운다. directory가 아닌 것은 요청의 것이 아니다. 전에는 파일이나 없는 곳을 가리키는 link와 파일이 거기 남았다). test의 `looksLike`는 이제 mode도 본다(저장소의 사본을 만드는 함수는 directory에 저장소가 주는 `0700`을 준다). 그래서 "바뀌지 않았다"고 하는 다른 test도 mode까지 견준다. 상태의 표(910칸)만은 test가 스스로 mode를 주므로 이름과 byte를 견준다 | `TestALinkInWhatWaitsIsNotFollowed` 54칸 가운데 12(기다리는 동안의 `objects/`와 `objects/pack/` 모두), `TestALinkThatDoesNotGoIsNotFollowed` 12 모두, `TestContentsReadsThroughNoLink` 9 모두, `TestALinkToAPackGivesWay` 3 가운데 1, `TestWhatIsLeftAndIsNoDirectoryGoes` 4 모두가 실패 |
| L27 | 옮기지 못한 것에서 멈추지 않고 나머지를 모두 내놓는다. 까닭은 답의 오류에 함께 있다. 새 상태는 없다. macOS의 표시(`uchg`)로도 손으로 보았다: 다섯 번 올려도 pack은 하나다. 넣을 수만 있게 정한 접근 목록에서는 여전히 는다(ADR-014 "막지 못하는 것" (라)) | `TestWhatCannotGoDoesNotAddUp` 7 가운데 6이 실패. 그때도 게시는 된다 |
| L28 | code는 맞았다. 줄 하나를 더했다 | 통과한다. 비교를 바꾼 변형에서 실패한다 |
| R15-2 | 시간을 잰 그대로 적었다. ADR에는 올림해서, 무엇을 잰 것인지와 함께 | |

제품 code에서 바뀐 것은 `store.go`의 함수 넷(`mend`, `contents`, `remove`, `left`)이고, 저장 형식과 계약은 그대로다. 모두 Mac 1에서 만든 쪽이 돌렸고, 건수는 실행마다의 출력에서 셌다. 마지막 제품 code는 `a282a3c`이고, 그 뒤의 `f72d220`은 test만 바꾼다.

| 무엇 | 결과 |
|---|---|
| processor 셋(`GOMAXPROCS=3`), `configrepo` 전체, `f72d220` | 통과: 232개 통과, 8개 건너뜀, 0개 실패, 392초(load 28–35) |
| Linux container, git 2.49.1: `configrepo`와 `gitexec` 전체, `f72d220` | 통과: 232개와 6개 통과, 11개 건너뜀, 0개 실패. 53초와 3초 |
| `go test -race`, `configrepo`, `f72d220` | 통과: 232개 통과, 8개 건너뜀, 0개 실패, 420초 |
| 통합 test 가운데 `configrepo`(PostgreSQL), `f72d220` | 통과: 287개 통과, 8개 건너뜀, 0개 실패, 634초 |
| 통합 test 전체, `a282a3c` | **1개 실패**, 958개 통과, 9개 건너뜀, 1,563초. 실패는 `TestTheTrialLeavesNothing`이고, 그 commit의 다른 실행(processor 셋, Linux, `-race`)에서도 같았다. test의 잘못이다: mode까지 견주게 되면서, 저장소를 스스로가 아니라 mode가 다른 사본과 견주던 것이 드러났다. `f72d220`이 스스로와 견주게 고쳤고, 전체는 그 뒤에 다시 돌리지 않았다 |
| 변형: 바뀐 함수 넷의 것 모두와 그 곁의 것, 37개, `f72d220` | 모두 test가 잡는다. 목록은 이제 360개이고(아홉을 더하고 셋을 고쳤다), 나머지 323개는 다시 돌리지 않았다. link 뒤에 mode를 주는 변형은 자리마다 하나씩 셋이다(commit의 이름, `objects/`, `objects/pack/`). 셋 다 제 자리의 칸에서만, 뒤에 있는 것 넷(directory 셋과 파일) 모두에서 실패한다 |
| `go vet ./...`(darwin·linux·windows, `integration`이 있을 때와 없을 때), `go build ./...`, `make docs-check contract-check contract-breaking`, `validate_bundle.py`, 보존의 검사, gitleaks(`c199249`부터), `f72d220` | 모두 통과 |

돌리지 않은 것은 앞과 같다: CI, Windows에서의 실행, 두 PC의 경로, 전원이 나가는 것.

### 기다리는 commit, main에 올리는 판 (2026-12-30)

**독립 리뷰 16차.** 본 것은 제품 code와 test가 `f72d220`과 같은 `35c2112`다. *새 문맥의 Claude*: 통과, 열린 지적이 없다. *Antigravity*: 통과, 읽기만 했다. low 하나(R16-1): `mutations.py`가 그냥 돌릴 때 고르는 test에 `TestWhatIsLeft…`와 `TestContents…`가 없어, 그것만 보는 변형이 남는다. 고쳤고, 같은 빠짐을 하나 더 찾아 `TestARestored…`도 넣었다. Antigravity는 Codex가 14차에 낸 지적에 의견도 냈다(16차의 둘째). 읽은 것이고, 그것으로 닫히지 않는다. 거기서 나온 low 하나는 BL-321이다.

**Codex의 지적은 닫히지 않았다.** Codex가 끝까지 본 마지막은 14차다. 그 뒤의 것은 공급자의 정책에 막혔고 되풀이하거나 돌아가지 않았다. 16차 뒤에 형식으로 열려 있던 것: medium R7-M1, R11-M1, R12-M3, R14-M1, R14-M2, low R7-L1, R14-L1, R14-L2. 소유자는 2026-12-30에 그 medium 다섯만, 이 수정에서만, Antigravity가 하나씩 다시 판정하게 했다. Codex의 지적과 심각도는 그대로 두고, 확인하지 못한 것은 BLOCKED로 남는다. 그 판정은 17차와 함께 왔다: R12-M3, R14-M1, R14-M2는 닫혔고 R7-M1과 R11-M1은 BLOCKED였다(아래 "리뷰 17차와 macOS 15"). 고친 `793577b`에서 다섯 모두 닫혔고(아래 "리뷰 18차") `7634b03`("리뷰 19차")과 `b0a3d96`("리뷰 20차")에서도 그렇다. 열린 것은 low 셋이다.

**리뷰 16차 뒤에 바뀐 제품 code 둘(17차가 보았다).** 하나는 Worker가 실패한 게시를 다시 보내는 규칙이다(아래 "게시가 거듭 실패할 때"). 다른 하나: 게시하거나 게시할 때 다시 검사하는 동안 기다리던 commit이 치워지면 422 `unknown_commit`이었다. Worker는 그것을 거부로 알고 한 시간 동안 다시 보내지 않는다. main은 503이었다. 지금은 main처럼 5xx이고, 그다음에 물으면 422 `unknown_commit`이다(`store.go`의 `fault`). 먼저 test로 보았다: `TestWhatIsSentAgainIsPublishedOnce`의 "it is taken away as it is published"가 console과 Worker 둘 다 고치기 전의 code에서 실패한다. 앞의 답을 적어 두었던 test 둘(`TestAWaitingCommitIsTakenAwayDuringItsPublication`, `TestAWaitingCommitIsTakenAwayDuringItsCheck`)과 변형 셋을 고치고 변형 하나를 더했다. 고친 뒤에 변형 하나("a check does not say that the commit cannot be read")가 두 번 살아남아 빠진 물음을 찾았다: 다른 까닭(검사기의 실패)으로 재검사가 끝날 때에도 기다리던 commit을 열 수 없다고 말하는지를 아무도 보지 않았다. `TestAPublicationOfWhatCannotBeOpened`에 더했고 이제 검출된다.

**소유자의 조건(2026-12-30, 결정 39 ■ 5)과 그것을 보는 test.** 조건의 칸은 소유자의 말이다. 원문은 PR #50과 함께 온다. 이름 뒤의 (db)는 PostgreSQL이 있어야 돈다.

| 조건 | test |
|---|---|
| "검사 실패 및 검사 미완료 시 게시 차단" | **새것** `TestNothingIsPublishedWithoutAWholeScan`(db): 들어오는 길 다섯(console, Worker, 되돌리기, Worker의 되돌리기, 재시작을 넘어 기다리던 것) × 까닭 다섯(실패, 시간이 다함, 끝까지 보지 못함, 파일 하나만 끝까지 보지 못함, 차례가 오지 않음). revision도 감사 기록도 저장소의 변화도 없고, 거부로 답하지 않고, 검사가 되면 같은 요청이 한 번 게시된다. 있던 것: `TestAFileWithoutItsEndFailsTheScan`, `TestAWaitingCommitThatCannotBeChecked`, `TestAWaitingCommitThatCannotBeCheckedWaits`(db), `TestWhatWaitedOverARestartIsCheckedBeforeItIsPublished`(db), `TestOutOfTimeWhileFilesAreWritten` |
| "오류 응답 변경에 따른 재시도 및 중복 게시 영향 검증" | **새것** `TestWhatIsSentAgainIsPublishedOnce`(db): 넷(console, Worker, 되돌리기, Worker의 되돌리기) × 처음의 실패 넷(disk에 자리가 없다, git이 죽었다, 게시하는 동안 치워졌다, **게시되었는데 답이 오지 않았다**). 세 번 더 보내도 revision 하나, 감사 기록 하나다. 되돌리기의 commit은 기다리지 않으므로 치워지는 칸은 앞의 둘에만 있다. **새것** `TestAFaultOfTheServerIsNoRefusal`과 `TestWhatWasPublishedWithoutAnAnswerIsNotSentAgain`(Worker). 있던 것: `TestAFaultHereIsNotTheSenders`, `TestWhatIsRefusedIsNowhere`, `TestPublishIsIdempotent`(db), `TestPublishIsCompareAndSwap`(db), `TestWhatTheRepositoryLostOverHTTP`(db), `TestAPublicationThatFailedAndTheNextUpload`(db), `TestConfigErrors`, `TestAFailedPublicationWaitsForTheInterval`, `TestAnAnswerThatDidNotArrive`, `TestAnAnswerThatDidNotArriveAndAnotherPCWentOn` |
| "기존 정상적인 정책 거부 동작 유지" | 있던 것: `TestReceiveRefuses`(main의 것에 `t.Parallel()`만 더했다), `TestUploadRefusesAndAudits`(db, main 그대로), `TestReceiveRefusesWhatIsNotOneCommit`, gateway의 `TestPublishConfig`, Worker의 `TestConfigSourcePublish`, `TestAFileTheControlPlaneRefuses`, `TestChangesRefusedAsAWhole` |

**다시 보내기(Worker).** 5xx는 gRPC `Unavailable`이다. Worker는 바뀐 것을 그대로 두고 다시 보낸다: 5분쯤은 제 주기(기본 8초, 9.6초까지)마다, 그다음은 점점 드물게(아래 "게시가 거듭 실패할 때"). 횟수의 끝은 없고, 게시되거나 파일이 다시 바뀌거나 head가 움직이면 끝난다. 새 test는 거부를 기억하는 한 시간을 넘겨서까지 보았다: 거부로 적는 것이 없고, 탈이 걷히면 한 번 게시되고 다른 PC에 닿는다. 422는 전과 같다: 경로가 있으면 그 파일만 내용이 바뀔 때까지 빼고 나머지를 보내고, 없으면 그 변경 전체를 한 시간 뒤에 다시 보낸다. **처음 것이 실은 게시되었으면**: REST는 같은 `Idempotency-Key`에 그 revision을 답하고, Worker가 다시 보낸 것은 head가 움직여 거절되며, Worker는 head에서 제 commit을 알아보고 다시 보내지 않는다.

**보고한 범위를 넘던 계약 변경 여섯**은 소유자가 2026-12-30에 승인했다([소유자 결정 40](../../../audits/2026-12-30_OWNER_DECISION_40.md) ■ 가, 17–69행의 조건 모두). 무엇인지와 조건마다 채운 곳은 ADR-014의 "승인된 계약 변경 여섯"과 "결정 40의 조건과 채운 곳"에 있다. 아래는 그 조건의 값이다.

#### 제한 시간과 다시 보내기

이 변경이 바꾼 제한은 둘이다: 게시의 답(3분에서 7분, 올리기와 되돌리기가 main에서 이미 쓰던 값)과 되돌리기 전체(끝이 없던 것에서 10분). 나머지는 main 그대로다. 값은 code의 상수다(`internal/controlplane/config.go`, `internal/gateway/server.go`, `internal/worker/config.go`, `internal/configrepo/store.go`·`service.go`, `web/lib/api.ts`).

| 호출의 길 | 부른 쪽이 기다리는 시간 | 서버가 답할 수 있는 시간 | 서버가 하는 일의 상한 | 먼저 끝나는 것과 그 결과 |
|---|---|---|---|---|
| REST 올리기 | client가 정한다(console은 부르지 않는다) | 받기 3분, 답 7분 | 차례 2분 + 검사 2분 | 답이 먼저 끊기지 않는다. client가 떠나면 멈춘다: 기다리거나 기다리지 않는다. 게시되는 것은 없다 |
| REST 게시 | client가 정한다(console은 부르지 않는다) | **7분**(main 3분) | 재검사가 있으면 차례 2분 + 검사 2분. 그 밖에 같은 scope의 게시를 기다리는 시간에는 상한이 없다(main과 같다) | client가 떠나면 멈춘다. 7분이 지나면 HTTP/2는 멈추고 HTTP/1.1은 끝까지 한다. 답이 없으면 같은 key로 다시 묻는다 |
| REST 되돌리기 | console 30초(main과 같다) | 7분(main과 같다) | **모두 합쳐 10분**(main은 끝이 없었다) | 보통 console이 먼저 떠나고, 그러면 멈춘다. 7분과 10분 사이에 끝난 것은 HTTP/1.1에서만 있을 수 있고 답이 없다: 같은 key면 그 revision을 답한다. console은 누를 때마다 새 key를 만든다: head가 이미 움직였으므로 409이거나, 새 head에서는 되돌릴 것이 없다는 422다 |
| Worker의 게시(gRPC, WSS) | Worker 5분 | gateway가 bundle을 받는 데 2분, 다 받은 때부터 다시 2분 | 위 REST 게시와 같은 일이지만 그 뒤의 2분에 끊긴다 | **늘 gateway가 먼저다**(가장 늦어도 4분). 끊으면 저장소의 일도 멈춘다. 7분은 이 길에 닿지 않는다. Worker는 거부가 아닌 실패로 알고 다시 보낸다(5분쯤은 제 간격에, 그다음은 드물게) |
| Worker의 되돌리기 명령 | 3분 | gateway 2분 | 2분에 끊긴다. 10분은 이 길에 닿지 않는다 | 명령은 스스로 다시 하지 않는다. 되었을 수 있고, 다시 실행하면 되돌릴 것이 없다고 답한다([ADR-017](../../../../docs/adr/ADR-017.md)의 승인된 한계 12) |
| Worker의 묻기, 받기, 새 revision 기다리기 | 30초, 3분, 1분 | gateway 2분(기다리기는 약 20초에 답한다) | — | 바꾸지 않았다 |
| 브라우저 서버의 기본값 | — | header 5초, 읽기 15초, 쓰기 30초, 쉬는 연결 60초 | — | 바꾸지 않았다. 위의 올리기, 게시, 되돌리기는 이것을 제 값으로 바꾸고, 읽기 15초와 쓰기 30초가 지나도 그 요청은 끝나지 않는다 |

검사 안의 시간(gitleaks 한 번 60초, git 한 번 30초, 차례 2분, 검사 2분)도 main과 같다. **서버가 아주 바쁘면** 차례 2분과 검사 2분이 gateway가 다 받은 뒤에 주는 2분을 넘을 수 있다: 그때 Worker의 게시는 되지 않고 다시 시도된다. 거기까지는 main과 같다. 이제는 5분쯤 뒤부터 드물게 시도하므로 바쁜 서버에 검사를 덜 얹는다.

| 어느 때에 | 결과 | test |
|---|---|---|
| client가 떠난다(검사 중, 옮겨 보는 중, 객체가 저장소에 들어간 뒤, 줄을 쓸 때, 거두기 직전, 거둔 뒤). 부르는 길 다섯 | revision은 온전히 있거나 없다. 그 scope에서 기다리던 다른 설정도, 요청이 말한 설정도 그대로 기다린다. 다시 보내면 revision 하나이고 저장소에서 끝까지 읽힌다 | **새것** `TestARequestThatIsGivenUp`(db) |
| REST에서 client가 떠난다, 답의 시간이 지난다. HTTP/1.1과 HTTP/2, 게시와 되돌리기 | 떠나면 하던 일이 멈춘다. 시간이 지나면 HTTP/2는 멈추고 HTTP/1.1은 끝까지 한다. 어느 때나 client는 답을 받지 못한다. 서버의 기본 읽기·쓰기 시간은 요청을 끝내지 않는다 | **새것** `TestAPublicationWithoutItsClient` |
| Worker의 call이 제 시간을 넘거나 Worker가 떠난다. gRPC와 WSS, bundle이 오는 중, 게시, 되돌리기 | 저장소의 일이 멈춘다. Worker가 듣는 것은 거부가 아니다. 다음 call은 받아들여진다. bundle이 다 오면 시간은 처음부터 다시 센다 | **새것** `TestTheStoreStopsWithTheCall`, `TestTheCheckHasItsOwnTime` |
| 서버는 끝냈는데 답이 오지 않는다 | 위의 `TestWhatIsSentAgainIsPublishedOnce`, `TestWhatWasPublishedWithoutAnAnswerIsNotSentAgain` | |
| Worker 자신의 시간이 지난다 | 거부가 아닌 실패다 | `TestConfigSourceDoesNotWaitWithoutEnd`, `TestConfigSourcePublish` |
| 올리기가 끝난 뒤에 답을 두 번 잃는다. 같은 게시 둘이, 둘 다 올리기를 지나서, 함께 온다 | revision 하나, 감사 기록 하나다. 둘째는 같은 key(Worker는 같은 commit)면 그 revision을, 아니면 409를 듣는다 | **새것** `TestASecondPublicationPastItsUpload`(db) |

#### 두 번째 revision을 막는 것마다

위의 test들은 대부분 올리기나 되돌리기의 첫 비교에서 이미 막힌다. 그 비교가 보지 못하는 때를 `TestASecondPublicationPastItsUpload`가 만든다: 요청마다 게시하는 transaction 앞에서 다른 요청을 기다리게 하거나, 한 번 올린 것을 답을 잃어 가며 세 번 게시한다. 열 가지다(답을 두 번 잃음: 같은 key, 다른 key. 함께 옴: commit 하나에 key 하나, commit 하나에 key 둘, commit 둘, Worker의 commit 하나, Worker의 commit 둘, 되돌리기에 key 하나, 되돌리기에 key 둘, Worker의 되돌리기). 그리고 막는 것을 하나씩, 이어서 함께 없애고 돌렸다([second_revision.txt](second_revision.txt)).

| 막는 것 | 그것만 없앴을 때 | 말할 수 있는 것 |
|---|---|---|
| 요청이 말한 head와 지금의 head의 비교 | `TestPublishIsCompareAndSwap`과 `TestPublishIsIdempotent`가 실패한다. 두 번째 revision은 생기지 않는다: 아래 줄이 막는다 | test가 있다 |
| 기다리던 commit의 부모와 지금의 head의 비교 | `TestPublishIsCompareAndSwap`이 실패한다. 두 번째 revision은 생기지 않는다: 위 줄이 막는다 | test가 있다 |
| 위의 둘 다 | `TestASecondPublicationPastItsUpload`가 실패한다: **서로 다른 commit 둘이면 revision이 둘이 된다**(commit 둘, Worker의 commit 둘, 초가 다른 되돌리기 둘). 같은 commit의 두 번째는 database가 거절한다 | 둘 가운데 하나는 있어야 하고, 그것을 보는 test가 있다 |
| database의 규칙(한 scope에서 commit 하나에 revision 하나) | 실패하는 test가 없다 | **어떤 요청도 여기에 닿지 않는다**: 게시된 commit의 부모는 다시 head가 되지 않으므로 위의 두 비교가 먼저 막는다. test가 있다고 세지 않는다. 위의 둘을 없앤 실행에서만 일했고, 이것까지 없애면 같은 commit이 두 번 게시된다. 이 규칙은 main의 것이고 고치지 않았다 |
| 게시한 뒤에 기다리던 것을 치우는 것 | `TestPublishSignsAndRecords`, `TestRollbackIsIdempotent`, `TestConcurrentRollbacksHaveOneWinner`가 실패한다. 두 번째 revision은 생기지 않는다: 첫 줄이 막는다 | test가 있다. 다만 두 번째 revision을 막는 것은 아니다: 두 비교와 함께 없앤 실행에서도 막은 것은 database뿐이었다 |
| `Idempotency-Key`에 적어 둔 답 | 없애지 않았다(고치지 않은 `internal/tenant`) | 위의 넷을 모두 없애도 같은 key(Worker는 같은 commit)의 두 번째는 같은 revision을 들었다. 보는 것은 `TestPublishIsIdempotent`, `TestRollbackIsIdempotent`다 |

#### 게시가 거듭 실패할 때 (결정 40의 50행과 51행)

main의 Worker는 실패한 게시를 끝까지 간격마다, 시도마다 새 commit으로 보냈다. 이 변경 뒤에는 그 시도가 더 잦다: main이 한 번에 게시했거나 한 시간 동안 거부로 기억하던 것 가운데 일부가 5xx가 되었다. 시도마다 gitleaks가 두 번 돌고, 올리기는 되고 게시만 안 되는 때에는 새 commit들이 1분 남짓에 여덟 자리를 채워 다른 client가 올려 둔 것을 밀어낸다. 그래서 Worker의 규칙 둘을 바꿨다([ADR-034](../../../../docs/adr/ADR-034.md) 결정 5의 2026-12-30 글. code는 `internal/worker/configsync/resend.go`). 저장 형식은 바뀌지 않았다: 시각과 기다림은 memory에만 있다.

| test의 시계로 잰 것 | 보낸 횟수 | 기다림 |
|---|---|---|
| 처음 6분쯤(376초) | 48 | 8초씩 |
| 그다음 7분쯤 | 5 | 16, 32, 56, 104, 208초 |
| 그 뒤 | 5분에 하나 | 296초씩 |
| 한 시간 합 | 62 (main의 규칙이면 451) | |

게시가 바로 실패할 때의 값이다. 실패하기까지 오래 걸리면 그 시간도 5분에 세므로 더 일찍 드물어진다.

| 물음 | 결과 | test |
|---|---|---|
| 끝난 뒤 언제 게시되는가 | 1분 이어진 것은 다음 간격. 20분 이어진 것은 5분 안. 파일을 고치거나 새로 만들거나 Worker를 다시 띄우면 두 간격 안이다(하나는 바뀐 것을 확인한다). 연결만 새것이면 기다림은 그대로다. 게시된 뒤의 다음 실패는 다시 간격마다다 | `TestAfterAFault` |
| 연결이 10분 끊긴 뒤 | 다음 간격. 확인은 head를 먼저 묻고, 거기서 실패한 확인은 세지 않는다. 게시하던 중에 끊긴 것도, 돌아온 뒤 두 번 더 실패한 것도 같다(그 두 번도 간격마다다) | 같은 test |
| 오래 실패한 뒤에 서버가 거부하고, 한 시간 뒤 다시 보낼 때 또 실패한다 | 간격부터다: 거부도 답이다 | `TestAFaultAfterARefusal` |
| 이 PC의 git이 20분 동안 죽는다 | 다음 간격. 서버의 실패가 아니므로 세지 않는다 | 같은 test |
| 자리 | 실제 저장소(gitleaks까지)에 10분 동안 열다섯 번 넘게 보내고 게시는 모두 실패했다: 모두 같은 commit이고 한 자리이며, 먼저 와 있던 다른 PC의 commit이 그대로 기다린다. 끝나면 그 commit이 게시된다. 1분마다 연결이 새로 이어져도 같다(기억을 넘기지 않으면 열 번에 commit 열이다) | `TestAFailingWorkerTakesOnePlace`, 진짜 gateway로는 `TestRunSendsTheSameCommitAfterReconnecting` |
| 한 시간 | 같은 commit은 50분까지만 보낸다. Control Plane은 온 지 한 시간 된 commit을 잊는다. PC가 10분이나 45분 잠들거나, 시계를 20분이나 한 시간 되돌리거나 한 시간 앞으로 돌려도 진짜 시간으로 50분을 넘지 않는다 | `TestTheSameCommitIsNotSentForAnHour` |
| 몇 번 실패한 뒤의 시도가 게시되었는데 답이 오지 않는다 | 같은 commit이고 revision은 하나다. Worker는 head에서 제 commit을 알아보고 다시 보내지 않는다 | `TestWhatWasPublishedWithoutAnAnswerIsNotSentAgain`, 서버 쪽은 `TestWhatIsSentAgainIsPublishedOnce` |

**남는 것.** (1) 횟수의 끝은 없다(소유자가 2026-12-31에 조건을 붙여 승인했다: 아래 "결정 41"). (2) 오래 실패한 서버를 고친 뒤 저장이 다른 PC에 닿기까지 5분쯤 더 걸릴 수 있다. (3) head에는 답이 오고 큰 요청만 끊기는 연결은 서버의 실패와 가리지 못한다: 게시의 실패로 센다. (4) 실패하는 동안 파일이 거듭 달라지면 달라진 것마다 새 commit이고 간격도 처음부터다. 그런 PC나 실패하는 PC 여럿이 한 scope의 여덟 자리를 채우면 가장 오래 기다린 것이 잊힌다: 그것을 게시하면 422 `unknown_commit`이고 다시 올리면 된다. 게시된 것은 잃지 않는다. (5) 첫 시도에서 50분이 지나 새 commit이 되면 앞의 것이 제 한 시간을 채울 때까지 자리 둘을 쓴다: 첫 시도가 바로 닿았으면 10분쯤, 늦게 닿았으면 더 길고 셋까지다. 여덟이 차 있으면 그때 가장 오래된 것이 잊힌다(아래 "결정 41"에서 시험했다). (6) Worker의 process가 새로 뜨면 새 commit이다. (7) PC가 잠든 만큼 시계도 되돌아가 있으면 50분을 알 수 없다: 그 commit의 한 시간이 올리기와 게시 사이에 끝나면 `NotFound`를 듣고, 다음 확인에 새 commit으로 보낸다(아래 "리뷰 20차"). (8) 서버가 그 commit 하나만 받지 못하면 50분 뒤의 새 commit에서야 게시된다(같은 곳).

**다시 보내기를 말하는 글.** openapi, CONTRACTS, ADR-014·017, RECOVERY, THREAT_MODEL의 문장을 main과 하나씩 대조했다. 멱등성을 말하는 문장 가운데 달라진 것은 올리기의 하나다("같은 답을 준다"가 "다시 보내도 안전하다"가 되었다). `Idempotency-Key`의 절(CONTRACTS, ADR-012)과 그 구현(`internal/tenant`)은 main과 byte까지 같다.

#### 보통의 변경 하나

저장에서 다른 PC의 파일까지다. Mac 하나에 server마다 Worker 둘을 두고, 하나를 고칠 때마다 main, 이 변경, 그리고 **대조로 둔 같은 main 하나 더**를 섞어 물었다. 장비는 내내 바빴다(processor 10개에 load 31–76). 값은 모두 [one_change.txt](one_change.txt)에 있다. z는 순위 검정의 값이고 1.96을 넘으면 보통 갈라진다고 본다.

| 파일 | 번 | main, 대조, 이 변경의 중앙값 | 가장 긴 것 | main과 대조의 z | 이 변경과 둘의 z |
|---|---|---|---|---|---|
| 10개 | 24번씩 | 4.69, 4.88, 4.96초 | 6.99, 7.19, 6.42초 | 0.93 | −0.08: **흩어짐과 갈라지는 차이가 없다** |
| 1,000개 | 20번씩 | 5.95, 5.88, 6.74초 | 9.04, 7.96, 12.09초 | −0.24 | 1.72 |
| 1,999개 | 20번씩 | 8.66, 8.04, 9.42초 | 11.04, 9.28, 10.84초 | −1.00 | 3.03 |

272번 가운데 30초를 넘은 것은 없다(가장 긴 것 12.09초). 대조 없이 먼저 잰 20번씩에서는 10개에 z 2.95(6.17초와 7.23초, load 42–45), 1,000개에 z 1.57(6.87초와 8.09초)이었다. 그래서 대조를 두고 다시 쟀고, 10개의 차이는 다시 나오지 않았다.

**어디서 느려지는가.** 늘어난 것은 저장에서 게시까지다. server만 따로 재면(20번씩 번갈아, load 48–79) 올리기의 중앙값이 1,000개에서 세 번 모두 길었고(2,400 → 2,977, 1,577 → 2,254, 2,607 → 2,920ms), 10개에서는 두 번 길고 한 번 짧았다(1,029 → 1,230, 1,130 → 1,420, 915 → 882ms). 올리기를 git과 gitleaks가 시작하고 끝난 때로 나누면 이렇다(중앙값, ms).

| 파일 | | 첫 gitleaks까지 | gitleaks 둘 | 둘 사이 | 그 뒤 | 전체 |
|---|---|---|---|---|---|---|
| 1,000개, 57번 | main | 837 | 872 | 13 | 485 | 2,389 |
| | 이 변경 | 605 | 1,042 | **501** | 817 | 3,251 |
| 1,999개, 19번 | main | 1,791 | 1,256 | 15 | 1,033 | 4,233 |
| | 이 변경 | 1,500 | 1,458 | **696** | 994 | 4,546 |
| 10개, 57번 | main | 215 | 744 | 12 | 263 | 1,299 |
| | 이 변경 | 158 | 724 | 16 | 456 | 1,414 |

두 판 모두 보통의 revision에 gitleaks를 두 번 돌린다. 기다리는 것도, 되풀이하는 검사도 없다. "둘 사이"는 첫 벌의 사본을 지우고 다음 벌을 쓰는 시간이다: 임시 자리의 한도(ADR-014)가 두 벌을 함께 두지 못하게 한다. 이 변경에서는 줄이지 않았다(BL-319).

**처음에 소유자에게 알린 25–130ms는 게시 단계만의 값이다.** 파일이 많은 scope에서 전체의 차이는 그보다 크다: 중앙값으로 1,000개에서 0.8초, 1,999개에서 1.1초(이 변경과 두 main을 합친 것의 차이). 장비 두 대 사이에서는 재지 않았다.

**돌린 것 (이 판. Mac 1, processor 넷까지, 다른 일과 함께).** 통합 test 전체, `-race`의 단위 test, 닿은 다른 package는 새 test 셋(`call_limit_test.go`, `publication_limit_test.go`, `retry_integration_test.go`의 뒤의 둘)과 `objects_test.go`의 물음 하나가 들어오기 전의 tree에서 돌렸고, 그 뒤에 제품 code는 바뀌지 않았다. 바뀐 test와 `configrepo` 전체는 그 뒤에 다시 돌렸다. main의 #66–#69에는 Go file이 없다.

| 무엇 | 결과 |
|---|---|
| gofmt, `go vet`(darwin/arm64, linux/amd64, linux/arm64, windows/amd64, `integration`이 있을 때와 없을 때) | 통과 |
| 통합 test 전체(`scripts/test-integration.sh`, 한도 60분), 새 test 전의 tree | 963개 통과, 9개 건너뜀, 0개 실패, package 26개, 2,322초(load 22–51) |
| `configrepo`의 통합 test 전체, 새 test와 함께 | 291개 통과, 8개 건너뜀, 0개 실패, 981초(load 15–110) |
| 그 뒤에 `TestASecondPublicationPastItsUpload`의 검사기만 바꾼 것 | 통과, 41초(load 40–68) |
| `configrepo` `-race`, database 없이 | 232개 통과, 8개 건너뜀, 735초(load 50–73). 물음을 더한 test는 따로: 통과 |
| `-race`, 새 통합 test 넷 | 통과, 296초(load 38–66). **첫 실행은 실패했다**: `TestASecondPublicationPastItsUpload`에서 data race 셋이 나왔고, 모두 test의 가짜 검사기의 세는 수였다(두 요청이 함께 검사하는 첫 test다). 제품 code의 것은 없었다. 검사기를 요청마다 따로 두게 고쳤다 |
| `-race`, `TestTheStoreStopsWithTheCall`과 `TestAPublicationWithoutItsClient`, 세 번 | 통과 |
| `configspec`, `gitexec`, `dirlock`, `controlplane`, `gateway`, `worker/configsync` | 349개 통과(새 test 전). `gateway` 64개, `controlplane` 90개 통과(새 test와 함께) |
| Linux(Compose의 image, network 없이) | `configspec` 5, `dirlock` 8, `gitexec` 6, `gateway` 64, `controlplane` 90, `configsync` 173(5개 건너뜀), `configrepo` 232(11개 건너뜀), 0개 실패 |
| Linux, `configrepo`의 통합 test(processor 넷, 옆에 PostgreSQL, `TestBackupRestore` 없이) | 290개 통과, 11개 건너뜀, 0개 실패, 246초(load 32–81). 앞의 두 실행은 container에 저장소를 잘못 붙여 9개가 실패했다(저장소의 자리를 찾지 못했다). 그것을 고친 실행이다 |
| 변형([mutations.txt](mutations.txt)) | 바뀐 답과 link의 변형 8 가운데 7 검출, 물음을 더한 뒤 8. 부르는 쪽이 떠나는 것의 변형 5 가운데 5. database가 있어야 하는 것 3 가운데 3(하나는 제 test가 본다) |

**Worker의 규칙을 바꾼 뒤에 돌린 것 (2026-12-30, Mac 1, processor 넷까지).** 바뀐 제품 code는 `internal/worker/configsync`뿐이므로 그것과 그것을 쓰는 것만 돌렸다. 위의 표는 그 앞의 tree의 값이고, 다른 package의 code는 그 뒤에 바뀌지 않았다.

| 무엇 | 결과 |
|---|---|
| gofmt, `go vet`(darwin/arm64, linux/amd64, linux/arm64, windows/amd64, `integration`이 있을 때와 없을 때), 닿은 package | 통과 |
| `worker/configsync` 182, `worker` 97, `cmd/worker` 14 | 293개 통과, 0개 실패, 454초(load 22–65) |
| `worker/configsync` `-race` | 182개 통과, 0개 실패, 867초(load 65–80) |
| Worker가 도는 통합 test(`controlplane`의 넷) | 4개 통과, 267초(load 27–80) |
| Linux(Compose의 image, network 없이) | `worker/configsync` 177(5개 건너뜀), `worker` 97, 0개 실패, 212초 |
| 변형([mutations.txt](mutations.txt)) | 새 규칙의 변형 10 가운데 9 검출. 물음 둘을 더한 뒤 10 |

**돌리지 않은 것.** CI, Windows에서의 실행(`NOT_VERIFIED`), 전원이 꺼지는 것(`NOT_VERIFIED`), 장비 두 대 사이, 변형 376개 전부(바뀐 것만 돌렸다), 새 test가 모두 들어온 tree에서의 통합 test 전체(위의 나눠 돌린 것이 그것을 대신한다).

### 리뷰 17차와 macOS 15 (2026-12-30)

**독립 리뷰 17차.** 본 것은 `ef664b2`(PR #70의 둘째 commit)다. *새 문맥의 Claude*: 통과, low 넷(L29–L32). *Antigravity*: FAIL, 읽기만 했다. medium 넷(R17-1–R17-4), low 둘(R17-5, R17-6). *Codex의 medium 다섯을 다시 판정한 reviewer*(소유자의 결정, Antigravity CLI, 읽기만 했다): R12-M3, R14-M1, R14-M2 닫힘, **R7-M1과 R11-M1 BLOCKED**. 같은 commit의 CI는 `macos arm64 (go)`가 실패했다. 아래는 그 뒤에 고친 것이고(`793577b`) 18차가 보았다: 그 판정은 다음 절에 있다. 이 절의 표는 `793577b`의 것이다.

| 무엇 | 고친 것 | 보는 test |
|---|---|---|
| R7-M1, R11-M1 | 먼저 `ef664b2`에서 다시 나타나게 했다: 객체의 꼴 37 가운데 28에서 어긋났다. 쓸 수 있던 commit이 없어지거나(고치기 시작한 때부터 마지막 확인까지의 모든 걸음), 온전하지 않은 pack이나 index를 두고 올리기가 성공을 답했다(25꼴). 고치는 차례를 하나로 했다: 넣고, 그 자리에서 보고, 내놓고, 다시 본다. 기준은 게시해 볼 때 정한 것뿐이다. 온전하지 않으면 옮긴 것을 거꾸로 되돌린다 | `TestWhatIsHarmedOnItsWayTakesNothingAway`(망가뜨리는 넷 × 모든 걸음 × 게시할 수 있는 꼴마다: 520번), `TestWhatCannotGoBackIsNotRemoved`, `TestTheNewOnesStayBesideWhatCannotGo` |
| 고치는 도중에 process가 끝나면 | 옮길 때마다 끝내 보았다. 아무도 망가뜨리지 않으면 새것과 있던 것이 섞인 채로 언제나 게시된다. 망가진 것을 되돌리는 도중에 끝나면 게시가 5xx일 수 있고 다시 올리기 한 번으로 고쳐진다 | `TestNothingIsTakenAwayWhileItIsMended`(꼴 37, 저장소에 객체가 있을 때와 없을 때), `TestTheProcessEndsWhileItGoesBack` |
| 함께 온 게시와 올리기 | 고치는 것은 `staging/`의 잠금(`internal/dirlock`) 아래에서다. 둘째 올리기는 그 잠금을 기다리고, 게시는 기다리지 않고 섞인 것을 읽는다 | `TestTwoUploadsMendOneAfterTheOther`, `TestHowItIsMended`, `TestItIsMendedWhileItIsPublished`, `TestTheLockOfStagingIsHeld` |
| macOS 15의 CI | 쓰기 권한이 없는 directory의 이름을 macOS 15는 같은 자리 안에서도 바꾸지 않는다. macOS 26.5와 Linux는 다른 directory로 옮길 때만 거절한다(둘은 재었고, 15는 CI의 실패가 말한다). 그래서 시간이 지난 commit을 치우지 못했고 여덟의 자리를 차지했다: main보다 나빴다. 제 것이면 mode를 돌려놓고 옮기고, 그래도 안 되면 여덟 옆에 남긴다. 이 package의 test는 이제 어느 system에서나 15의 규칙으로 이름을 바꾼다 | `TestWhatBecomesOfAWaitingCommit`(그대로), `TestWhatCannotBeMovedKeepsNobodyOut`, `TestOnlyItsOwnIsMadeWritable`, `TestASweepTellsWhatIsStuck` |
| R17-1, L32 | 50분을 시계 둘로 잰다 | `TestTheSameCommitIsNotSentForAnHour` |
| L29 | 다시 보내는 기억을 다음 연결에 넘긴다. 저장하지 않는다 | `TestAFailingWorkerTakesOnePlace`, `TestAfterAFault`, `TestRunSendsTheSameCommitAfterReconnecting` |
| R17-2 | gateway의 시간을 바로 적었다. 다시 세는 호출은 받기(`FetchConfig`)와 게시뿐이고, 되돌리기와 나머지는 2분이다 | `TestTheStoreStopsWithTheCall`의 "upload", `TestTheCheckHasItsOwnTime` |
| R17-3, L30, L31, R17-5 | 글과 수. 빠르기를 말하는 다른 문장도 모두 찾아보았다(95줄. 고칠 것은 ADR-014의 둘과 RECOVERY의 하나였다) | — |
| R17-4 | 결정 40의 50행을 미결로 적었다. 소유자의 답을 기다린다 | — |
| R17-6 | 그만둔 call과 시간이 지난 call은 그렇다고 답한다 | `TestAPublicationOfWhatCannotBeOpened` |

**값.** 고칠 때 잠금 아래에서 읽는 것은 있던 것 한 번과 새것 두 번이고, 온 것과 같으면 있던 것 한 번이다. 파일 1,900개로 잰 시간(세 번, Mac 1, load 13–24): 온 것과 같으면 7.1–7.9ms, index가 version 1이면 32.5–39.7ms, 객체마다 파일 하나면 178.4–189.3ms([mending.txt](mending.txt)). 앞의 판은 load 19에서 16.4, 55.9, 215.7ms까지였다.

**돌린 것.** 이 수정의 tree에서다. Mac 1은 macOS 26.5.2, Mac 2는 macOS 27.0.1이고, Linux는 Mac 1의 container(Compose stack의 image)다. `internal/configrepo`의 test는 어디서나 macOS 15의 규칙으로 이름을 바꾼다. 진짜 macOS 15에서 돌리는 것은 CI뿐이다. 단위 test와 `-race`는 Mac 2에서 돌린 뒤 `TestANewFileDoesNotCome`의 물음 하나가 엄해졌다(왜 실패했는지도 묻는다). 그 판은 Mac 1의 통합 실행과 Linux의 실행이 돌렸다. `TestTheNewOnesStayBesideWhatCannotGo`는 마지막에 더했고 Mac 1에서 혼자서만 돌렸다(`-race`로도): 위의 수에 들어 있지 않다.

| 무엇 | 어디 | 결과 |
|---|---|---|
| gofmt. `go vet` darwin/arm64, linux/amd64, linux/arm64, windows/amd64를 `integration` 없이와 있이 | Mac 1 | 통과 |
| `configrepo`의 단위 test | Mac 2 | 240개 통과, 8개 건너뜀, 0개 실패, 351초(load 2.5) |
| 같은 것을 `-race`로 | Mac 2 | 240개 통과, 8개 건너뜀, 0개 실패, 493초 |
| `cmd/worker`, `configspec`, `controlplane`, `dirlock`, `gateway`, `gitexec`, `worker`, `worker/configsync` | Mac 2 | 468개 통과, 0개 실패 |
| `controlplane`, `gateway`, `worker`, `worker/configsync`를 `-race`로 | Mac 2 | 435개 통과, 0개 실패 |
| `configrepo`의 통합 test | Mac 1 | 299개 통과, 8개 건너뜀, 0개 실패, 986초(도중에 본 load 17–42: 다른 agent의 일과 함께) |
| `controlplane`의 통합 test | Mac 1 | 101개 통과, 0개 실패 |
| `cmd/controlplane`, `gatesmoke`, `backup`의 통합 test | Mac 1 | 55개 통과(36, 1, 18), 0개 실패 |
| 위의 여덟 package(`cmd/worker` 대신 `configrepo`) | Linux | 689개 통과, 16개 건너뜀, 0개 실패. `configrepo`는 81초 |
| `configrepo`의 통합 test(PostgreSQL을 옆에, `TestBackupRestore` 없이) | Linux | 298개 통과, 11개 건너뜀, 0개 실패, 177초 |
| 변형 | Mac 1, Mac 2, Linux | 바뀐 code에 닿는 116개를 test가 모두 잡는다. 17개는 commit을 만든 뒤에 끝났다 |
| `make docs-check`, `contract-check`, `contract-breaking`, backlog의 검사 둘 | Mac 1 | 통과 |

**test의 시간.** `configrepo` 하나를 Mac 2에서 번갈아 두 번씩, 옆에 다른 일 없이 쟀다: 앞 판(`ef664b2`) 182.3초와 181.8초, 이 판 197.8초와 196.4초(8% 는다). CI에서는 macOS 15.8.3이 280.5초(앞 판의 실패한 실행은 296초), Linux가 111.8초다. 한 package의 한도는 10분이다.

**CI**(`793577b`): 일곱 모두 통과했고, 진짜 macOS 15가 그 안에 있다.

**돌리지 않은 것.** Windows에서의 실행(`NOT_VERIFIED`), 전원이 꺼지는 것(`NOT_VERIFIED`), 장비 두 대 사이, 나머지 통합 test(CI가 돌린다), 바뀌지 않은 code의 변형 291개(모두 아직 들어맞고 build된다).

**변형이 보인 것.** test의 빈틈 둘이었고 물음을 더했다: 새 파일을 옮기지 못한 까닭이 답에 있는가(`TestANewFileDoesNotCome`), 게시할 수 없던 것에서 치울 수 없는 것이 나왔을 때 새것이 남는가(`TestTheNewOnesStayBesideWhatCannotGo`). 바뀐 code에 맞지 않아 build되지 않던 셋은 변형의 글을 고쳤다. "what another user owns is made writable"는 root만 볼 수 있어 Linux container에서 root로 돌렸다: CI는 이것을 보지 못한다. 출력은 [mutations.txt](mutations.txt).

### 리뷰 18차 (2026-12-30)

**독립 리뷰 18차.** 본 것은 `793577b`(PR #70의 셋째 commit)다. *새 문맥의 Claude*: 통과, low 하나(L33). 17차의 L30–L32를 닫았고 L29는 일부만 닫았다: 남은 것이 L33이다. *Antigravity*: FAIL, 읽기만 했다. medium 하나(R18-1), low 셋(R18-2–R18-4). 17차의 R17-1, 2, 3, 5, 6을 닫았고 R17-4는 소유자의 답을 기다린다. *Codex의 medium 다섯을 다시 판정한 reviewer*: **R7-M1, R11-M1, R12-M3, R14-M1, R14-M2 모두 닫힘**. 아래는 그 뒤에 고친 것이고 19차가 보았다.

| 무엇 | 고친 것 | 보는 test |
|---|---|---|
| R18-1 | `793577b`에서 다시 나타나게 했다. 기다리기 시작하는 길을 하나로 했다(`place`): 쓸모없는 것이 제자리에서 새 한 시간을 얻는 것도 새것과 같이 센다. 가장 오래된 것이 나가지 못하면 있던 기록이 시각까지 돌아온다. 나갈 것을 못 치운다고 더 젊은 것을 치우지 않는다: 치우는 함수가 하나(`makeRoom`)다 | `TestAtMostEightWaitWhateverIsSentAgain`(54), `TestNoYoungerOneGoesForAnOlder`(6), `TestARenewalThatDoesNotEndWell`(78), `TestWhatIsOfNoUseIsRenewedInOneUpload`(64), `TestWhatIsOverAndStuckIsMendedInItsPlace`(그대로), `TestNothingIsPlacedBesideWhatDoesNotGo`(엄해졌다) |
| R18-2 | log가 세는 것은 나가야 하는데 남아 있는 것 모두다. 말도 그렇게 고쳤다 | `TestASweepCountsWhatIsStillThere`, `TestASweepCountsWhatCannotBeRemoved`(macOS), `TestASweepTellsWhatIsStuck` |
| R18-3 (a) | 되돌리지 못한 것이 하나라도 있으면 log에 적는다 | `TestWhatCameAndCannotGoIsTold` |
| R18-3 (b) | 온 것이 그것만으로 온전한 pack 하나이고 그 안에 그 commit이 있는지 먼저 본다(`onePack`) | `TestTheTrialAsksWhatCameByItself`, `TestTheFormsGitWrites` |
| R18-4 (a) | 다른 Control Plane에 등록하거나 새로 등록하면 빈 기억으로 시작한다. (b)는 ADR-034에 한계로 적었다 | `TestRunStartsAnewAtAnotherControlPlane` |
| L33 | 보내는 도중에 연결이 끝나도 첫 시도의 시각과 기다림을 둔다. 되었는데 답만 못 받은 게시는 그다음 변경을 붙들지 않는다 | `TestAFailingWorkerTakesOnePlace`, `TestABrokenConnectionWaitsForTheInterval`, `TestAfterAFault`, `TestWhatWasPublishedAsTheConnectionBrokeHoldsNothingBack`, `TestRunSendsTheSameCommitWhenItIsCutOff` |
| R17-4 | ADR-034의 글에도 50행이 미결이라고 적었다 | — |

**고치기 전에 규칙 여섯을 적고, `staging/`을 바꾸는 곳을 하나씩 대었다**([self_check.md](self_check.md)). 그 표에서 스스로 찾은 것이 하나, 고치다 찾은 것이 하나다. 둘 다 `793577b`에 있었다: (1) 새것을 놓을 때도 넘는 것이 둘이고 첫째를 옮길 수 없으면 둘째를 치웠다. (2) 치운 것 안에 쓰거나 읽을 수 없는 directory가 있으면 끝내 지우지 못했다(정리의 여섯 꼴 가운데 넷).

**R18-1의 첫 고침은 버렸다.** 쓸모없는 것을 먼저 비키게 하고 온 것을 새것으로 놓았다. 새 test는 모두 통과했지만 전체를 돌리자 있던 test 다섯이 깨졌다(top-level로 243개 통과, 5개 실패). 새것이 서기 전에 자리가 비므로, 그 사이에 실패하거나 process가 죽으면 있던 것을 잃는다. 시계가 틀린 server에게는 성한 commit이 쓸모없어 보이므로 성한 것도 그렇게 잃는다. test는 고치지 않았고 고침을 바꿨다. 버린 고침은 이제 변형 하나다("what is of no use gives way first").

**앞의 code에서 새 물음을 돌린 것**(`793577b`, Mac 1). `TestAtMostEightWaitWhateverIsSentAgain`은 54 가운데 51 실패. 통과한 셋은 "하나가 쓸모없고, 가장 오래된 것은 옮길 수 있고, 이것이 먼저, 동시에"의 세 가지(시간이 지난 것, 다른 정책, 망가진 것)다: 누가 보기 전에 둘째 올리기가 수를 바로잡는다. `TestNoYoungerOneGoesForAnOlder` 6 가운데 3, `TestARenewalThatDoesNotEndWell` 78 가운데 36 실패. `TestWhatIsOfNoUseIsRenewedInOneUpload`는 64 모두 통과한다: 그 동작은 그대로다. `TestWhatCameAndCannotGoIsTold`는 8 모두, `TestASweepRemovesWhatIsClosed`는 6 가운데 4 실패. Worker의 것은 보내는 도중에 끊으면 2초마다 다른 commit을 보냈고(5분에 150번), 지금은 주기의 80%를 지키고 commit은 하나다.

**같은 물음을 처음 돌린 수는 일정하지 않았다**: 그때의 36 가운데 34가 실패했고 다시 돌리자 36이었다. 달랐던 둘은 "하나가 망가졌다"와 "하나가 시간이 지났다"를 동시에 올리는 것으로, 어느 쪽이 먼저 잠금을 얻는지에 달렸다. 지금은 차례를 정해 준다. 그 뒤 `-race`가 이 test의 잘못 하나를 더 찾았다: 나란히 도는 물음 셋이 변수 하나를 함께 썼다. 제품 code의 것은 아니다. 위의 수는 이 commit의 test로 다시 잰 것이다.

**main에서 잰 것**(`59e8d3e`, macOS 26.5.2, 시간이 지난 commit의 directory를 system이 옮기지 못하게 했다). 같은 commit을 다시 올리면 거절한다. 다른 commit은 받는다. 옮길 수 있게 하면 같은 commit도 받는다. 이 변경은 옮길 수 없는 동안에도 자리가 있으면 받는다.

**온 것만의 시험의 값.** git의 `verify-pack`은 파일 1,999개에서 366–819ms라 쓰지 않았다(1,000개 116–188ms, 1개 38–80ms). `onePack`은 10–21ms, 10–12ms, 0.1ms다(Mac 1, 다른 일과 함께, 세 번씩). 시간의 한도는 바뀌지 않았다.
Mac 2에서 옆에 다른 일 없이 세 번씩 다시 쟀다([mending.txt](mending.txt)): 1,999개에서 `onePack` 5.2–5.3ms(`verify-pack` 124ms), 그것이 든 시험 전체 235–237ms, 올리기 전체 1.44–1.47초. 1,000개에서 2.6–2.7ms, 1개에서 0.1ms 아래다. 고칠 때 잠금 아래의 시간(파일 1,900개)은 온 것과 같으면 4.0–4.4ms, index가 version 1이면 19.3–20.4ms, 객체마다 파일 하나면 129–138ms다.

**test의 시간.** `configrepo` 하나를 Mac 2에서 번갈아 두 번씩, 옆에 다른 일 없이 쟀다: 앞 판(`793577b`) 205.1초와 195.8초, 이 판 220.8초와 229.4초(12% 는다). CI의 macOS 15에서 앞 판은 280.5초였다. 한 package의 한도는 10분이고 그대로다.

**돌린 것.** 모두 이 commit의 Go file 그대로다(checksum을 두 Mac에서 대었다). Mac 1은 macOS 26.5.2, Mac 2는 macOS 27.0.1, Linux는 Mac 1의 container(Compose stack의 image, git 2.49.1)다. 진짜 macOS 15는 CI에만 있다.

| 무엇 | 어디 | 결과 |
|---|---|---|
| gofmt. `go vet` darwin/arm64, linux/amd64, linux/arm64, windows/amd64를 `integration` 없이와 있이 | Mac 1 | 통과 |
| `configrepo`의 단위 test | Mac 2 | 250개 통과, 10개 건너뜀, 0개 실패 |
| 같은 것을 `-race`로 | Mac 2 | 250개 통과, 10개 건너뜀, 0개 실패 |
| `cmd/worker`, `configspec`, `controlplane`, `dirlock`, `gateway`, `gitexec`, `worker`, `worker/configsync` | Mac 2 | 472개 통과, 0개 실패 |
| `controlplane`, `gateway`, `worker`, `worker/configsync`를 `-race`로 | Mac 2 | 439개 통과, 0개 실패 |
| `configrepo`의 통합 test | Mac 1 | 309개 통과, 10개 건너뜀, 0개 실패, 1,251초(시작할 때 load 46: 다른 agent의 일과 함께) |
| `controlplane`의 통합 test | Mac 1 | 101개 통과, 0개 실패 |
| `cmd/controlplane`, `gatesmoke`, `backup`의 통합 test | Mac 1 | 55개 통과(36, 1, 18), 0개 실패 |
| 위의 여덟 package(`cmd/worker` 대신 `configrepo`) | Linux | 702개 통과, 18개 건너뜀, 0개 실패. `configrepo`는 58초 |
| `configrepo`의 통합 test(PostgreSQL을 옆에, `TestBackupRestore` 없이) | Linux | 307개 통과, 13개 건너뜀, 0개 실패 |
| 바뀐 함수에 닿는 변형 136개 | Mac 2 | 모두 잡는다 |
| `make docs-check`, `contract-check`, `contract-breaking`, backlog의 검사 둘 | Mac 1 | 통과 |

**변형이 보인 것.** 136개를 처음 돌렸을 때 둘이 살아남았고, 하나는 그것을 보라고 둔 test가 보지 못했다(다른 test가 보았다). code의 잘못이 아니라 물음의 빈틈이었다.

- 잠겼는지 물을 수 없는 directory: test가 쓰는 macOS 15의 규칙이 그 directory(mode 0)를 어차피 옮기지 않아, 묻지 않아도 통과했다. 쓸 수는 있고 읽을 수는 없는 것을 더했다(`TestARequestKeepsItsDirectory`).
- 넘는 것을 못 치웠는데 하나를 더 놓는 것: 이제 더 젊은 것이 나가지 않으므로 끝의 모습이 같다. 한순간 열이 되는지를 본다. 시간이 지난 것을 다시 올릴 때도 본다(`TestNothingIsPlacedBesideWhatDoesNotGo`).
- 치우는 것 안의 link를 따라가는 것: link가 바깥 directory에만 있어 먼저 지워졌다. 닫힌 directory마다 두었다(`TestASweepRemovesWhatIsClosed`).

그 뒤 test만 바뀐 tree에서 위의 것을 모두, 변형 136개도 다시 돌렸다. 변형마다 그것을 보라고 둔 test를 돌렸고 모두 잡혔다. 전체 test가 필요한 것은 없었다. 나머지 295개는 바뀌지 않은 code의 것이고 다시 돌리지 않았다. 출력은 [mutations.txt](mutations.txt).

**돌리지 않은 것.** 이 commit의 CI(뒤에 돌았다: 아래 "리뷰 19차"), Windows에서의 실행(`NOT_VERIFIED`), 전원이 꺼지는 것(`NOT_VERIFIED`), 장비 두 대 사이, 나머지 package의 통합 test(CI가 돌린다), 바뀌지 않은 code의 변형 295개.

### 리뷰 19차 (2026-12-30)

**독립 리뷰 19차.** 본 것은 `7634b03`(PR #70의 넷째 commit)이다.

| 누가 | 판정 | 닫은 것 | 남기거나 새로 낸 것 |
|---|---|---|---|
| *새 문맥의 Claude* | 통과 | L29, L33 | low 둘: L34, L35 (둘 다 이 변경에 필요하다고 했다) |
| *Antigravity* (읽기만 했다) | FAIL | R18-1, R18-3, R18-4 | 이 변경에 필요한 것: R17-4(medium. 결정 40의 50행, 소유자의 답을 기다린다). backlog로 가른 것: R18-2(low. code는 되었고 절차서의 글이 남았다), 새 low 셋 R19-1–R19-3 |
| *Codex의 medium 다섯을 다시 판정한 reviewer* (읽기만 했다) | 다섯 모두 닫힘 | R7-M1, R11-M1, R12-M3, R14-M1, R14-M2 | – |

Claude가 스스로 만들어 돌린 것(그 보고서의 말이다): 여덟의 상한에 대한 제 모형 60번(50걸음씩, 걸음마다 규칙을 물었다), 기다리는 것을 고치는 길에 대한 시험 1,938번, 제 변형 열셋(모두 잡힌다), 이 변경의 test 일부를 `-race`로, 통합 test 열.

| 무엇 | 고친 것 |
|---|---|
| L34, R18-2 | 절차서가 따온 log의 줄이 code의 것과 달랐다. code의 말대로 고쳤다 |
| L35, R18-2 | 절차서가 "나가야 하는데 남아 있다"는 줄을 급하지 않다고만 했다. 여덟을 넘어 기다리는 것을 옮길 수 없을 때는 세는 것이 아직 게시할 수 있는 commit이고, 그 scope의 새 올리기는 길어야 한 시간 동안 5xx다. 두 경우를 가르는 법과 바로 할 일을 적었다 |
| R19-1–R19-3 | 고치지 않았다. BL-329에 자리, 조건, 재현을 적었다. 그 reviewer는 읽기만 했으므로 사본에서 돌려 보았다: R19-1, R19-2의 (b), R19-3의 앞부분은 나타난다. R19-2의 (a)와 R19-3의 link는 읽은 것이다 |
| R17-4 | 19차 때에는 소유자의 답을 기다렸다. 2026-12-31에 답이 왔다: 아래 "결정 41". 20차에서 닫혔다 |

**절차서의 다른 줄도 대었다.** RECOVERY.md가 따온 말 가운데 두 낱말 이상인 것 126개(명령은 뺐다)를 code와 견주었다. 틀린 것은 L34 말고 하나 더 있었다: Worker 둘이 같은 state directory를 쓸 때의 줄이다. main에도 있던 것이고 code는 2026-12-20(#16)에 바뀌었다. 함께 고쳤다. 나머지는 같거나, 값이 드는 자리만 다르거나, git과 PostgreSQL과 shell의 말이다.

**CI**(`7634b03`): 일곱 모두 통과했다.

| job | 걸린 시간 | `configrepo` | 앞 판 `793577b`의 `configrepo` |
|---|---|---|---|
| macOS 15.8.3, go(단위 test) | 7분 27초 | 343.2초 | 280.5초 |
| Linux, go(단위 test) | 5분 25초 | 201.5초 | 111.8초 |
| Linux, 통합 | 16분 29초 | 301.2초 | 440.9초 |

macOS 15에서는 22% 늘었다. 그 job의 `cmd/controlplane`, `backup`, `gateway`는 두 번이 거의 같은 시간이므로 runner의 차이로 보이지 않는다: 더한 test의 몫이다(옆에 다른 일이 없는 Mac 2에서는 12%였다). Linux는 다른 package도 함께 늘거나 줄어 두 값을 견줄 수 없다. 한 package의 한도는 10분이고 그대로다. macOS 15에서 그 57%를 쓴다.

**19차 뒤 `b0a3d96`까지 바뀐 것은 글과 기록, 그리고 test의 file 하나다.** 그때까지 제품의 code는 `7634b03`과 같다. 더한 test는 아래에 있다. 그 뒤에 바뀐 제품의 code는 "리뷰 20차"에 있다.

### 결정 41: 오래 이어지는 실패와 기다리는 자리 (2026-12-31)

소유자의 [결정 41](../../../audits/2026-12-31_OWNER_DECISION_41.md)이 횟수의 끝이 없는 것을 조건을 붙여 승인했다. 조건마다 code의 자리와 시험을 대어 보았다([ADR-014](../../../../docs/adr/ADR-014.md)의 "결정 41의 조건과 채운 곳"). 채우지 못한 조건은 없다고 보았고 제품의 code는 바꾸지 않았다. **20차에서 자리의 한계를 말한 글이 틀렸다는 것이 드러났고, 재는 동안 결함 하나를 찾아 code를 고쳤다**: 이 절의 글과 수는 고친 것이고, 까닭은 "리뷰 20차"에 있다. 시험이 없던 물음 다섯에 test를 더했다(`internal/worker/configsync/fault_test.go`). 자리를 보는 둘은 실제 저장소와 gitleaks를 쓰고, 시계만 test의 것이다. 이미 기다리는 commit을 다시 올리는 것은 "여섯이 앞서 왔다"(108분)에서만 저장소까지 간다: 아무것도 바꾸지 않는다는 것을 거기서 보고, 나머지에서는 시간을 아낀다.

| 물음 | 결과 | test |
|---|---|---|
| 50분 뒤의 새 commit과 앞의 commit. 자리는 몇인가, 앞의 것은 언제 나가는가 | 앞의 것은 저장소에 온 때부터 제 한 시간이 끝날 때 나간다. 첫 시도가 바로 닿으면 108분 동안 commit 셋, 자리는 둘까지이고 둘인 때는 이어서 많아야 7분, 모두 13분이다. 첫 시도가 45분 뒤에 닿으면 170분 동안 commit 넷, **자리는 셋까지이고 둘 이상인 때는 이어서 많아야 60분, 모두 1시간 10분이다**. 넷인 때는 없다 | `TestThePlacesOfALongFault` |
| 여덟이 찼을 때 다른 client의 성한 것이 나가는가 | 나간다. 가장 오래된 것이고, 기다린 시간은 경우에 따라 55분, 5분, 8초였다. 다른 것이 다섯이면 없고, 여섯이면 첫 시도가 늦게 닿은 때에 하나다. 다시 올리면 다시 기다리고 게시할 수 있다. 경우마다의 표와 까닭은 ADR-014에 있다 | 같은 test |
| 나간 것이 다른 PC의 Worker의 것이면 | 3분 뒤에 스스로 다시 보냈고 다시 기다리며 게시할 수 있다. 그 PC의 파일은 그대로이고 거부나 충돌로 적히지 않는다. 사람의 것은 두 시간에 둘이 나간다(14분과 49분 기다린 것). 그 시험에서 두 Worker는 서로를 다시 밀어내지 않는다: 아무도 더 올리지 않기 때문이다. 끝나면 두 변경이 revision 하나씩으로 두 PC에 닿는다 | `TestWhatGoesOfAnotherWorkerIsSentAgain` |
| 앞의 commit이 뒤늦게 게시되고, 그 순간 파일을 또 고친다 | revision은 하나다. 새 commit은 부모가 어긋나 거절되고, 그 뒤에 고친 것은 충돌이 아니라 다음 변경이다 | `TestTheCommitBeforeIsPublishedAfterAll` |
| 오래 실패하는 동안 다른 PC의 revision이 온다 | 바탕이 달라졌으므로 바로, 그리고 다시 간격마다 보낸다 | `TestAnotherRevisionBeginsAtTheInterval` |
| 시도와 시도 사이에 드는 것 | 30분의 확인 225번 가운데 시도는 6번이고, git은 그 여섯 번에서만 떴다(43번). 나머지 219번에는 한 번도 뜨지 않았다 | `TestBetweenTheTriesNoGitRuns` |

**main의 규칙과 견준 것.** 첫 test의 "일곱이 앞서 왔다"에 main의 다시 보내는 규칙(시도마다 새 commit, 끝까지 8초마다)을 넣어 돌렸다: 다른 client의 일곱이 첫 시도에서 56초 만에 모두 나갔고 가장 오래 기다린 것이 2분 50초였다. 이 변경에서는 같은 경우에 50분이 지나야 하나다.

**실패하는 PC가 더 많으면.** 앞의 글은 "여덟이면 5번이고 그친다"고 적었다. 틀렸다: 150분에서 끝난 실행이었고, 다음 50분의 차례가 바로 그 뒤였다. 260분으로 다시 잰 값은 "리뷰 20차"에 있다. 앞의 실행(150분, 1분 간격)에서 아홉의 변경은 실패가 끝난 뒤 3분 안에 모두 게시되었다.

**더한 test가 실패할 수 있는가.** 변형 열을 하나씩 넣었고 모두 잡힌다([long_fault.txt](long_fault.txt)): 시도마다 새 commit, 25분 뒤에 새 commit, 끝까지 간격마다, 길게 20분까지 기다리기, 가장 젊은 것이 나가기, 아홉까지, 일곱까지, 보낸 것을 그 commit이 head일 때만 알아보기, 달라진 변경에도 기다림을 지우지 않기, 확인마다 commit 만들기.

**돌린 곳 (`b0a3d96`의 tree).** 더한 test 다섯과 그 옆의 둘(`TestAFailingWorkerTakesOnePlace`, `TestAfterAFault`)은 Mac 2에서 `-race`로 통과했다. `configsync` package 전체는 Linux container(통과 184, 실패 0, 건너뜀 5)와 Mac 2(통과, `-race` 없이)에서 돌렸다. Windows는 `go vet`만 했다(`NOT_VERIFIED`). `b0a3d96`의 CI는 일곱 모두 통과했고 `configsync`가 도는 macOS 15의 job은 모두 7분이었다. 지금의 tree에서 돌린 것은 "리뷰 20차"에 있다.

### 리뷰 20차와 그 뒤에 고친 것 (2026-12-31)

**독립 리뷰 20차.** 본 것은 `b0a3d96`(PR #70의 다섯째 commit)이다.

| 누가 | 판정 | 닫은 것 | 남기거나 새로 낸 것 |
|---|---|---|---|
| *새 문맥의 Claude* | 통과 | L34, L35 | 없다. 틀린 문장을 찾지 못했다고 적었다 |
| *Antigravity* (읽기만 했다) | FAIL | R17-4, R18-2 | medium 하나: **R20-1**. low와 backlog의 것은 그대로다. 막지 않는 글 하나: 감사 기록의 날짜(고쳤다) |
| *Codex의 medium 다섯을 다시 판정한 reviewer* (읽기만 했다) | 다섯 모두 닫힘 | R7-M1, R11-M1, R12-M3, R14-M1, R14-M2 | – |

두 결과는 R20-1에서 갈린다. 재어 보니 Antigravity가 맞았다. 두 reviewer 모두 아홉째의 자리를 ADR-014 결정 1의 승인된 한계로 판정했다. 소유자의 승인이 아니다.

**R20-1: 자리의 한계를 말한 글과 test의 주석이 틀렸다.** "둘인 때는 10분 안이고 셋인 때는 없다", "다른 것이 여섯이면 없다", "여덟이면 5번이고 그친다"가 그렇다. 50분은 첫 시도부터 세고 한 시간은 저장소에 온 때부터 센다는 것을 놓쳤다. 참인 한계와 까닭은 ADR-014의 "기다리는 자리와 오래 이어지는 실패"에 있고, test의 줄 셋(늦게 닿은 다섯과 여섯, 108분까지 이은 일곱)이 그것을 지킨다. 잰 것은 이렇다([long_fault.txt](long_fault.txt)).

*실패하는 PC 하나, 230분, 8초 간격, 48가지*(첫 시도가 닿지 못한 시간 여덟 × 다른 것이 다섯, 여섯, 일곱 × 한 번 오거나 나갈 때마다 다시 온다):

| 닿지 못한 시간 | 가장 많은 자리 | 둘 이상인 때, 가장 길게 이어진 것 | 셋인 때, 같다 |
|---|---|---|---|
| 0분 | 2 | 7분 20초 | 0 |
| 1분 | 2 | 8분 24초 | 0 |
| 10분 | 2 | 20분 32초 | 0 |
| 25분 | 2 | 35분 20초 | 0 |
| 40분, 41분 | 2 | 50분 8초 | 0 |
| 45분 | **3** | **60분** | 48초 |
| 49분 (첫 commit은 끝내 닿지 못한다) | 2 | 5분 44초 | 0 |

*함께 실패하는 PC가 여럿, 260분, 8초 간격.* 마지막으로 보낸 commit이 제 한 시간 전에 나간 횟수다. 50분마다 나누어 센 것이 long_fault.txt에 있다: 되풀이된다.

| | 2, 4 | 5 | 6 | 7 | 8 | 9 |
|---|---|---|---|---|---|---|
| 함께 시작하고 3분씩 늦게 닿는다 | 0 | 1 | 2 | 5 | 9 | 125 |
| 첫 시도의 때를 3,000번 달리해 가장 많던 것 | 0 | 1 | 3 | 56 | 95 | – |
| 그때 나간 것이 기다린 가장 짧은 시간 | – | 48분 38초 | 38분 31초 | 9분 45초 | 6분 27초 | – |
| 같은 첫 시도에서 main의 규칙 (1분 간격, 84–119분) | – | 0 | 0 | 0 | 0 | – |
| 함께 시작할 때 main의 규칙 (1분 간격, 82–91분) | – | 15 | 72 | 161 | 260 | – |

"3,000번 달리해"는 저장소의 규칙을 옮긴 모형으로 찾은 것이고, 표의 수는 그것을 진짜 저장소에서 되풀이한 것이다. 나갈 때마다 다시 오는 다른 것과 함께면: PC 둘과 여섯에서 그들의 것 32번(가장 짧게 18분 44초)과 PC의 것 8번, PC 셋과 다섯에서 45번과 23번(앞 글의 28은 잘못 더한 것이다: 리뷰 21차). PC 둘과 넷까지, 셋과 둘에서는 없다. **"main보다 드물다"는 다른 client의 것에만 맞다**: PC 하나와 다른 것 다섯, 여섯, 일곱이면 main의 규칙에서는 8분 안에 모두 나간다.

**재는 동안 찾은 결함: 제 올리기와 게시 사이에 자리를 잃는 것.** 다시 보낸 commit은 처음 온 때부터의 나이를 가지므로 가장 오래된 것일 수 있다. 그 올리기와 게시 사이에 다른 올리기 하나가 오면 잊히고, 답은 `NotFound`이고, Worker는 그것을 거부로 적고 한 시간 멈췄다. main에서는 방금 보낸 것이 늘 가장 젊다. 어느 reviewer의 지적도 아니다: 작성 agent가 찾았고 총괄 agent가 이 변경에서 고치게 했다. 다른 것 일곱이 기다리고, 실패가 20분에 끝나고, 그때 하나가 더 오는 경우다(진짜 저장소. client의 답 옮기기는 흉내 냈다):

| 규칙 | 8초 간격: 실패가 끝난 뒤 게시까지 | 1분 간격 |
|---|---|---|
| `b0a3d96` (거부로 적는다) | 1시간 3분 4초 | 1시간 3분 |
| **지금: 다음 확인에 새 commit** | **3분 12초** | **4분** |
| 견준 것: 새 commit을 원래 차례까지 기다렸다 보낸다 | 8분 | 재지 않았다 |
| main의 규칙 | 재지 못했다(시험이 Go의 10분 한도에서 끝났다) | 바로. `NotFound`가 없었다 |

지금의 규칙의 시간은 대부분 원래의 다음 시도까지의 기다림이다(결정 41의 48–50행이 받아들인 것). 빠르기를 처음부터 세지 않으면서 새 commit만 다음 확인에 보내므로, 좋은 경우가 늦어지지 않고 실패가 이어질 때 5분을 다시 얻지 않는다.

**같은 commit에 올 수 있는 답 모두** (ADR-035: 하나가 아니라 부류를 본다). "새 뜻"은 앞의 시각을 그대로 쓰는 것이, 시도마다 새 commit이던 main에는 없던 뜻을 그 답에 주는가이다.

| 답 | 언제 | Worker가 하는 일 | 새 뜻 |
|---|---|---|---|
| 게시되었다 | 이 시도가 게시했다. 또는 앞선 호출이 이미 게시했고 둘 다 올리기를 지났다: 같은 revision이다 | 그 revision을 따른다 | 없다. main이면 뒤의 경우에 부모가 어긋난다는 답이다. 어느 쪽도 revision은 하나다 |
| 부모가 어긋난다 | head가 나아갔다. 답을 잃은 제 앞선 시도가 게시된 것일 수 있다 | 다음 확인에서 head를 따른다. 제가 보낸 것이면 알아보고 다시 보내지 않는다 | 없다 |
| `NotFound` | 여덟이 찼을 때 올리기와 게시 사이에 다른 것이 왔다 | 다음 확인에 새 commit | **있다. 고쳤다** |
| `NotFound` | 그 사이에 제 한 시간이 끝났다(두 시계가 함께 틀린 때만) | 같다 | **있다. 고쳤다.** 앞의 한계였다 |
| `NotFound` | scope나 등록이 없어졌다 | 새 commit으로 꼭 한 번 더 묻고, 거부로 적고 한 시간 멈춘다 | 없다. 한 번 더 묻는 것만 main과 다르다 |
| `PermissionDenied` | 게시할 수 없는 소유자다 | 거부. 한 시간 | 없다 |
| 규칙에 어긋난다 | 검사가 찾았다 | 이름이 나온 파일을 빼거나, 한 시간 | 없다: 내용과 경로를 보는 규칙이고, commit의 시각을 보는 규칙은 찾지 못했다(code에서 찾아보았다) |
| 5xx | 서버의 실패, 끝내지 못한 검사 | 빠르기대로 다시 | 없다 |
| 5xx | **그 commit만**: `staging/`의 그것이 온 것과 다르고 서버가 옮길 수 없다 | 빠르기대로, 50분까지 같은 commit | **있다. 고치지 않았다**(아래) |
| 5xx | 기다리던 기록이 앞 규칙의 것이거나 쓸모없다 | – | 없다: 같은 commit을 올리는 것이 그 자리에서 새것으로 만든다(`TestWhatIsOfNoUseIsRenewedInOneUpload`). 이 답은 올리지 않고 게시만 하는 REST의 것이다 |
| 409 | 같은 `Idempotency-Key`에 다른 내용 | – | 없다: Worker의 key는 commit이고 내용은 commit과 부모다. 같은 key면 늘 같은 내용이다. 실패한 호출은 key에 아무것도 남기지 않는다 |
| `ResourceExhausted`, `Aborted`, `InvalidArgument` | 바쁘다, 다 오지 않았다, 한도를 넘는다 | 빠르기대로 다시. 너무 큰 것은 보내기 전에 거부한다 | 없다 |
| 끊김, 제한 시간 | 답이 없다. 서버에서는 이어져 게시될 수 있다 | 빠르기대로 다시 | 없다: 같은 commit이면 위의 첫 두 줄이다 |

**두 번째 revision은 없다.** 자리를 잃은 commit C1과 그 대신 보낸 C2를 PostgreSQL까지 넣어 보았다(`TestWhatLostItsPlaceIsNotPublishedLater`): C1에 `NotFound`가 답이면 revision은 생기지 않았다. 게시 앞에 멈춰 있던 C1의 앞선 호출이 뒤늦게 가도 C2보다 먼저면 `NotFound`, 뒤면 부모가 어긋난다. C1을 다시 보내도 부모가 어긋난다. revision은 C2 하나다. 거꾸로 앞선 호출이 C1을 게시해 버린 때(`TestWhatIsNotFoundWasPublished`)에는 C2가 부모가 어긋나 거절되고, Worker는 head에서 제 변경을 알아보고 다시 보내지 않으며 충돌도 적지 않는다.

**묻는 수.** 앞서 보낸 commit이 `NotFound`이면 새 commit으로 꼭 한 번 더 묻는다. 그것은 처음 보낸 commit이므로 그 `NotFound`는 거부다: 새 commit, `NotFound`, 새 commit으로 이어지는 길이 없다. 50분 동안 물은 수는 1분이나 20분 이어진 실패 뒤에 2, 답마다 연결이 끊겨도 2, 처음부터 `NotFound`이면 1이다(`TestWhatIsNotFoundIsAskedOnceMore`). 서버가 5xx와 `NotFound`를 번갈아 답하면 80분에 85번이고 그 가운데 42번이 `NotFound`다(`TestThePaceGoesOnWhenItIsNotFound`): `NotFound` 하나는 기다림을 다 채운 시도 뒤에만 오므로 빠르기의 두 배를 넘지 않는다.

**서버 전체를 이은 것.** `TestRunSendsAnewWhatLostItsPlace`는 진짜 Worker, gRPC의 client와 gateway, 저장소(git과 gitleaks)를 잇는다. database를 쓰는 service만 흉내다: 부모의 비교와 revision의 기록은 거기 없고 위의 PostgreSQL test에 있다.

**남긴 것: 그 commit만 받지 못하는 서버.** 총괄 agent가 이번에는 고치지 않기로 했다. 소유자의 승인이 아니다. 서버의 답을 흉내 낸 실행이고 저장소에 두지 않았다(8초 간격):

| 한 일 | 게시된 때 |
|---|---|
| 아무것도 하지 않는다 | 첫 시도의 52분 40초 뒤 |
| 20분에 같은 내용을 다시 저장한다 | 같다: 듣지 않는다 |
| 20분에 다른 내용을 저장한다 | 그 8초 뒤 |
| 20분에 다른 파일을 만든다 | 그 16초 뒤 |
| 20분에 Worker를 다시 띄운다 | 그 16초 뒤 |
| main의 규칙 | 첫 시도의 8초 뒤 |

서버의 log는 그 directory를 말하지 않는다: gateway의 `publish a worker's configuration` 줄에 `tenantId`, `workerId`, `scopeId`, `errorClass`가 있을 뿐이다. 운영자가 할 일을 RECOVERY에 적었고 고칠 일은 BL-332에 있다.

**변형.** 스물셋을 하나씩 넣었고(Mac 2, overlay로: tree는 그대로) 모두 잡힌다. `NotFound`의 조건 열넷(main처럼 거부로 적기, 처음 보낸 것도 다시 묻기, 다른 거부도 다시 묻기, 만들기만 한 commit을 보낸 것으로 치기, PC 자신의 실패 뒤에 보낸 것을 잊기, 다른 commit을 보낸 것으로 치기, 같은 초를 다른 commit으로 치기, 같은 commit을 다시 보내기, 원래 차례까지 기다리기, 빠르기를 처음부터 세기, 빠르기에 세지 않기, 실패의 기억을 지우기, client가 `NotFound`를 말하지 않기, `PermissionDenied`도 `NotFound`로 말하기)과 자리의 한계 아홉(시도마다 새 commit, 25분, 70분, 끝없이 같은 commit, 20분까지 기다리기, 가장 젊은 것이 나가기, 아홉까지, 일곱까지, 두 시간 기다리기)이다. `TestThePlacesOfALongFault`의 일곱 줄은 저마다 적어도 넷에서 실패한다.

**돌린 곳 (고친 tree. Go 파일은 두 Mac에서 같다).**

| 무엇 | 어디 | 결과 |
|---|---|---|
| `internal/worker/...` 전체 | Mac 2 | 통과. `worker` 150초, `worker/configsync` 272초 |
| 더하고 고친 test와 그 옆의 것, `-race` | Mac 2 | 통과. `configsync` 2분 29초, `worker` 1분 34초 |
| `TestWhatLostItsPlaceIsNotPublishedLater`, PostgreSQL, `-race` | Mac 1 | 통과. 55초 |
| `gateway` 전체 | Linux container | 통과 65, 실패 0, 47초 |
| `worker/configsync` 전체, 첫 번째 | Linux container | 통과 187, **실패 1**, 건너뜀 5, 455초 |
| 같은 것, 두 번째 | Linux container | 통과 188, 실패 0, 건너뜀 5, 224초 |
| `worker` 전체 | Linux container | 통과 98, **실패 3**, 176초. **이 글을 쓸 때 전체가 한 번에 통과한 실행은 아직 없다** |
| `go vet`(darwin, linux 둘, windows. `integration`이 있을 때와 없을 때) | Mac 1 | 통과. Windows는 이것뿐이다(`NOT_VERIFIED`) |

**Linux에서 실패한 넷.** 다른 일로 바쁜 기계였다(processor 10, load 47–73). 까닭을 다 밝힌 것이 아니므로 센 수를 그대로 적는다. 견준 것은 같은 container에서 번갈아 돌린 것이다.

- `TestRunPublishesWhatIsDoneBesideWhatIsNot`(`configsync`): 3.15초가 걸렸고 한도는 3.0초다. 그 뒤 `b0a3d96`과 지금의 code에서 30번씩 모두 통과했다.
(아래의 셋은 이 글을 쓴 뒤에 열여섯 번씩까지 세었고 까닭도 보았다: "리뷰 21차".)

- `TestABlockedSendEndsTheStream`(`worker`): 첫 회차 넷씩에서 main 1번, `b0a3d96` 2번, 지금 4번 실패했다. 실패의 말은 셋 다 같다: 막힌 보내기로 끝난 stream이 없었다. main에서도 실패한다.
- `TestAutoChoosesTheTransportOfEachAttempt`(`worker`): 같은 회차에서 `b0a3d96` 1번, main과 지금은 0번이다. 까닭은 아직 보지 않았다.
- `TestRunPassesASavedFileOnWithoutTheInterval`(`worker`. 저장이 30초 안에 다른 PC에 닿는가): 전체 실행에서 1번, 견준 첫 회차에서 `b0a3d96` 1번 실패했다. main과 지금은 넷 가운데 0번이다. 넷으로는 갈리지 않는다. `b0a3d96`의 실패에 남은 log에서는 저장의 4.3초 뒤, 게시가 가는 그때에 연결이 끊겼다(`no answer to the last heartbeats`). **이 변경은 끊긴 게시의 기다림을 새 연결에서도 이어 간다**(결정 41의 34행). main은 새 연결에서 처음부터다. 그 시험의 간격은 한 시간이어서 30초 안에 다시 보내지 않는다. 제품의 간격은 8초다. log와 code를 읽은 것이고, 그 순간에 연결을 끊는 실행으로 보이지는 않았다. 시험도 제품도 이것 때문에 고치지 않았다.

### 리뷰 21차와 끊긴 연결 (2026-12-31)

**독립 리뷰 21차.** 본 것은 `e822b5e`(PR #70의 여섯째 commit)이다. 그 commit의 CI는 일곱 모두 통과했고, `worker` package 전체도 거기서 Linux와 macOS에서 통과했다(Linux에서 135초와 141초, macOS에서 154초).

| 누가 | 판정 | 닫은 것 | 남기거나 새로 낸 것 |
|---|---|---|---|
| *Antigravity* (읽기만 했다) | FAIL | R20-1 | medium 하나: **R21-1**. low 둘: R21-2, R21-3. "자리를 잃은 commit"을 고친 code에서는 결함을 찾지 못했다 |
| *Codex의 medium 다섯을 다시 판정한 reviewer* (읽기만 했다) | 다섯 모두 닫힘 | R7-M1, R11-M1, R12-M3, R14-M1, R14-M2 | – |
| *새 문맥의 Claude* (돌려 보았다: 새 test를 `-race`로, PostgreSQL과의 test 하나, 변형 여섯, 제가 만든 무작위 24열, 한 번 끊긴 연결의 시간) | 통과 | 열린 제 지적은 없었다. R20-1의 고친 한계를 code에서 다시 이끌어 내어 맞다고 적었다 | low 넷: L36, L37, L38, L39 |

main보다 나쁜 셋에 대한 두 reviewer의 판정(소유자의 승인이 아니다): 아홉째의 자리는 ADR-014 결정 1의 승인된 한계다. 그 commit 하나만 받지 못하는 서버는 받아들일 한계다(BL-332). 끊긴 연결은 지적이 아니다. **마지막 것은 아래의 수를 보기 전의 판정이다**: Antigravity는 재지 않았고, Claude는 한 번 끊긴 것만 쟀다(이 변경 13.6–18.1초, 기억을 넘기지 않으면 6.8–8.0초).

**R21-1: 30초를 보는 test가 이 변경에서만 우연히 실패한다.** `TestRunPassesASavedFileOnWithoutTheInterval`은 간격을 한 시간으로 두고 알림과 가벼운 확인만으로 30초 안에 닿는지 본다. 그런데 heartbeat는 100 ms여서, 기계가 200 ms만 멈춰도 연결이 끊긴다. 게시하는 도중이면 이 변경은 그 기다림(간격의 80%, 48분)을 새 연결에서도 이어 가고, main은 새 연결에서 처음부터다. 고친 것: 새 test들이 쓰는 틀(끊지 않는 heartbeat)로 옮겼다. **30초와 나머지는 그대로다.** 연결이 게시하는 도중에 끊기는 경우는 감추지 않고 제 test를 두었다: 제품의 간격으로 보는 `TestRunTriesAgainWhenTheWaitIsOver`와 `TestThreeLostConnectionsKeepAChangeForThreeWaits`다.

**Linux에서 실패한 셋을 끝까지 센 것.** 같은 container에서 번갈아 네 회차, 넷씩. 다른 일로 바쁜 기계(load 32–58)였고 test는 고치기 전의 것이다. 실패한 수 / 돌린 수:

| test | main | `b0a3d96` | `e822b5e` | 까닭 |
|---|---|---|---|---|
| 저장이 30초 안에 (위의 것) | 0 / 16 | 3 / 16 | 3 / 16 | **이 변경이다.** 위에 적었다. 따로 넷씩 네 회차를 더 돌렸다: 전의 틀 5 / 16, 새 틀 **0 / 16** |
| `TestABlockedSendEndsTheStream` | 11 / 16 | 10 / 16 | 13 / 16 | 이 변경이 아니다. 실패마다 stream 여섯이 모두, 막힌 보내기가 아니라 답이 없어서 끝났다(가장 긴 보내기가 25 ms에 못 미친다). heartbeat 50 ms가 답이 없는 100 ms 안에 gRPC의 창(64 KiB)을 채워야 하는데, 느린 기계에서는 그만큼 보내지 못한다. 그 code(heartbeat의 stream)는 이 변경이 고치지 않는다 |
| `TestAutoChoosesTheTransportOfEachAttempt` | 0 / 16 | 1 / 16 | 0 / 16 | 이 변경이 아니다. 따로 120번씩 돌리면 main 6번, `e822b5e` 11번이다(processor 4, 0.5, 0.25에 40번씩: main 0, 6, 0. `e822b5e` 4, 2, 5). heartbeat가 100 ms라서, 느린 Worker가 listener에 닿기 전에 시도를 그만두면 차례가 하나씩 밀린다. 그 test는 동기화 directory를 주지 않으므로 이 변경의 code(`followConfig`에서만 돈다)는 불리지 않는다(code를 읽은 것이다) |

넷째는 package 전체를 돌리다 나왔다. `TestANewUpdateIsProgress`(stream 여덟을 10초 안에 본다)는 16번씩에 main 0번, 이 변경 1번이었고, 200번씩 더 돌리면 main 2번, 이 변경 1번이다. 보통은 0.1–0.5초에 끝난다. 다시 잇는 기다림을 1분으로 둔 test라서, 느린 기계에서 연결 하나가 제대로 서지 못하면 10초 안에 끝날 수 없다(읽은 것이다). 설정을 따라가는 code는 거기서 돌지 않는다: 동기화 directory가 없다.

뒤의 셋은 main에도 있고 test가 시간에 기댄다: BL-056에 등록했다. 이 셋의 한도는 늘리지 않았다.

**끊긴 연결: 재다가 찾은 결함.** 게시가 끊기면 기다림(6.4초)이 새 연결로 이어진다. 그런데 새 연결의 첫 확인은 바로이고, 바뀐 것을 다시 재므로 2초 뒤에 한 번 더 보고, 간격(8초 ±20%)은 거기서 새로 시작했다. 기다림이 그 간격 안에서 끝나도 다음 확인까지 더 기다렸다. 그래서 `e822b5e`에서는 끊길 때마다 10초에서 13초가 들었고 세 번이면 30초를 넘었다. **고친 것**: 넘겨받은 기다림이 확인을 막았으면 다음 확인은 그 기다림이 끝나는 때다(`Syncer.resume`). 두 시도 사이는 기다림보다 짧아지지 않는다. 연결이 그대로일 때의 확인과 시도는 전과 같다.

저장에서 다른 PC까지, 초. Mac 2, 진짜 Worker와 gateway, 두 transport, 제품의 값. gateway는 끊긴 뒤 바로 돌아온다. 저장소에 두지 않은 test다([lost_connection.txt](lost_connection.txt)). "넘음"은 30초를 넘은 실행의 수다. main은 두 번 돌린 것을 합쳤고, 모두 180번에 실패는 없다.

| 이어서 끊긴 게시 | main | `e822b5e` | 지금 | 지금, 넘음 |
|---|---|---|---|---|
| 0 | 2.5–4.5 | 2.5–4.4 | 2.5–4.5 | 0 / 6 |
| 1 | 5.5–7.9 | 12.2–16.3 | 8.9–11.2 | 0 / 12 |
| 2 | 8.8–11.0 | 25.6–27.7 | 15.2–17.2 | 0 / 6 |
| 3 | 12.0–14.4 | 33.0–39.9 | 21.7–23.7 | 0 / 6 |
| 4 | 14.9–17.4 | 45.0–49.7 | 28.1–30.4 | **2 / 6** |
| 5 | 18.6–20.8 | 돌리지 않았다 | 34.5–36.6 | **6 / 6** |
| 게시는 되고 답만 잃었다 | 3.5–5.7 | 3.5–5.6 | 3.6–5.5 | 0 / 6 |

시도와 시도 사이는 main 2.9–3.4초, `e822b5e` 9.6–12.7초, 지금 6.3–6.5초다(서버에 닿은 때로 쟀다. 확인이 시작한 때로는 6.4초보다 짧지 않다: test의 시계로 본다). **네 번부터 30초를 넘을 수 있는 것은 main보다 나쁘고, 고치지 않았고, 받아들인 한계가 아니다.** ADR-014의 "게시하는 도중에 연결이 끊기는 것"에 조건과 다른 길을 적었다.

**연결이 새로 이어질 때 처음부터 시작하는 것 모두** (ADR-035: 하나가 아니라 부류를 본다). 연결을 넘어 남는 것은 실패의 기억 하나다. 나머지는 연결마다 새것이고, 그것이 저장에서 게시까지에 무엇을 더하는지다. 값은 test의 시계로 쟀다(실패한 시도에서 다음 시도까지, 기다림은 6.4초. 저장소에 두지 않은 test다).

| 새로 시작하는 것 | 저장에서 게시까지 | main과 |
|---|---|---|
| 첫 확인 | 바로다. 연결을 다시 잇는 기다림이 앞에 있다: 0.8–1.2초이고, gateway에 닿지 못하는 동안 두 배씩 1분까지 | 같다 |
| 바뀐 것의 나이(`ages`) | 2초를 다시 기다린다. 다른 파일의 저장이 이어지면 4초까지다. 연결이 2.4초 안에 돌아오면 기다림 안에 들어 0초다. 3초 뒤면 7초, 6초 뒤면 8초, 9초 뒤면 11초에 다음 시도다 | main은 언제나 이만큼이다 |
| 간격과 그 ±20% | **0초. 고쳤다.** 전에는 3–6초였다. 기다림이 끝나는 때의 확인에는 ±20%를 두지 않는다 | main에는 기다림이 없다 |
| 확인 뒤의 쉬는 때 | 많아야 2초(앞의 확인이 더 오래 걸렸으면 그만큼): 기다림이 앞의 확인에서 2초 안에 끝날 때만이다. 연결이 4초 뒤에 돌아오면 8초다 | 규칙이 같다 |
| 깨우는 것 (가벼운 확인의 기준, 알림의 기다림) | 0초. 새 연결에서 저장하면 깨운다. 서버에 앞의 기다림이 남아 있으면 새것은 거절되고 1초 뒤에 다시 묻는다: 받는 쪽의 일이다 | 같다 |
| head들 | 첫 확인이 묻는다. 묻지 못하면 간격으로 돌아간다: 첫 확인에서 12.2초, 둘째에서 10.2초, 기다림의 끝에서 13.5초 | 묻지 못하면 main도 간격이다 |
| 실패의 내용 (같은 변경인가) | 다른 PC가 게시했거나 파일이 다른 내용이 되면 기다림이 없어져 3초다. 같은 내용을 다시 저장하거나 다른 파일을 쓰는 것은 7.0초까지다 | main은 언제나 앞의 것이다 |
| 부모가 어긋난 횟수, 쓰는 일의 실패, 보고와 log | 0초이거나 main과 같다: 이 변경이 건드리지 않는다 | 같다 |
| process 전체 | 기억이 없다. 처음부터다 | 같다 |

**R21-2: 줄 하나가 제 이름의 것을 보지 않았다.** `TestWhatIsNotFoundIsAskedOnceMore`의 "50분 뒤의 새 commit의 첫 시도"는 그 새 commit이 거부된 뒤에만 세어서, 잘못 한 번 더 보내도 통과했다. 이제 새 commit을 처음 보낸 때부터 센다: `sentBefore`가 그것을 앞서 보낸 것으로 치면 둘이 되어 실패한다. `sendAnew`는 reviewer가 적은 대로 보냈다는 표시도 지운다. **그 표시만 남기는 변형은 어느 test도 잡지 못한다**: 때를 지우는 것만으로 이미 같은 답이라 동작이 다르지 않다.

**L36: 결과를 기다리는 시간이 짧은 test 하나.** `TestRunSendsAnewWhatLostItsPlace`(이 변경의 새 test)는 gitleaks까지 도는 시도 둘을 10초만 기다렸다. 그 reviewer의 기계(load 40쯤)에서 따로 돌린 다섯 가운데 넷이, `-race`로는 셋 가운데 셋이 실패했고, 90초로 하면 넷 모두 통과했다. 여기서도 load 47에 두 줄이 55초와 59초 걸렸다. 그 test의 기다림만 90초로 했다: 결과를 기다리는 것이고 빠르기를 말하는 것이 아니다. 다른 test의 10초는 그대로다.

**L37: 60분과 1시간 10분.** 둘 다 맞고 센 것이 다르다. 이제 test가 둘을 함께 적는다. 첫 시도가 45분 늦게 닿은 170분에서 자리가 둘 이상인 때는 **가장 길게 이어진 것이 60분, 모두 더하면 1시간 10분**이다. 첫 시도가 바로 닿은 108분에서는 7분과 13분이다. 230분을 8초 간격으로 본 위의 표는 이어진 것이다. PR 설명의 이름이 바뀐 test도 고쳤다.

**L38**은 BL-332의 (라)에 이미 있다. **L39: 자리를 잃었을 때의 log.** Worker가 `changes were not published this time`과 `errorClass` `internal`로 적어 PC의 탈처럼 보였다. 이제 그때의 줄이 따로 있다(`the control plane no longer holds the commit that was sent before; the changes go as another one`). 새 분류도 계약의 변경도 없다. `TestRunSendsAnewWhatLostItsPlace`가 그 줄을 본다.

**R21-3: 틀린 글 넷.** 28은 23이다. 1시간 10분은 모두 더한 것이다(L37). "둘인 때"는 "둘 이상인 때"다. PR 설명의 뒤처진 글 셋(이름이 바뀐 test, 뒤에 온 일곱, 절차서와 다른 조치)을 고쳤다. 그리고 그 commit만 5xx인 경우의 조건에 reviewer가 찾은 둘(`objects/`의 자리의 link, 읽을 수도 쓸 수도 없는 `staged.json`)을 더했다.

**시험의 시간.** `configsync`의 macOS job은 한도 600초 가운데 이 변경이 없을 때 315초, `b0a3d96`에 378초, `e822b5e`에 487초를 썼다. PR #50은 같은 job에 440초를 쓴다: 함께 들어오면 한도에 닿는다. 그래서 줄을 하나도 빼지 않고 싸게 했다.
- 20분 이어진 실패로 시작하는 줄들은 8초 간격으로 쉰 번쯤 보내고 있었다. 이제 1분 간격으로 같은 때까지 간다: 기다림은 그만큼 자라 있고 시도는 열 번쯤이다. `TestWhatIsNotFoundIsAskedOnceMore`는 줄마다 1분 간격이다. 8초 간격의 빠르기 전체는 `TestAFaultOfTheServerIsNoRefusal`과 `TestTheLongestWaitGoesOnOverTheNextConnection`이 그대로 본다.
- 가장 비싼 것은 gitleaks다. 기다리는 다른 것 여덟은 한 번만 만들어 진짜 저장소가 받게 하고, 줄마다 그 저장소가 둔 그대로 놓는다. 넘친 것과 다시 온 것은 줄마다 진짜 저장소가 받는다. `TestAFailingWorkerTakesOnePlace`는 한 줄에서만 매번 저장소에 준다.
- 실패의 test 전체에서 git은 16,181번이 11,747번으로, gitleaks는 424번이 300번으로 줄었다(새 test 다섯까지 넣은 수). **빨라졌다고 보인 것은 아니다**: 고치는 도중의 꼴은 이 test들만 번갈아 세 번 돌려 207, 212, 193초가 167, 93, 145초였지만, 마지막 꼴의 수를 셀 때 쓴 processor 시간은 274초보다 많은 352초였다(다른 때, 다른 load에서 한 번씩). package 전체를 CI의 macOS job처럼 번갈아 재려던 것은 Mac 2의 load가 21이어서 첫 실행에서 멈추었다. 실제의 시간은 이 commit의 CI가 말한다.

**변형.** 서른아홉을 모두 잡는다: 앞의 스물셋에 `sentBefore`의 하나(R21-2), log의 하나(L39), 새 연결의 기다림의 열넷([long_fault.txt](long_fault.txt)).

**돌린 곳 (고친 tree. Go 파일은 두 Mac에서 같다).**

| 무엇 | 어디 | 결과 |
|---|---|---|
| `internal/worker/...` 전체 | Mac 2 | 통과 300. `worker` 164초, `worker/configsync` 252초 |
| `internal/worker` 전체, 두 번 | Linux(container, 바쁜 기계) | 두 번 모두 통과 102, 실패 0, 170초와 150초. **마지막 test들로 바꾸기 전의 셋은 실패, 실패, 통과였다**: 실패는 위 표의 셋(`TestABlockedSendEndsTheStream`은 두 번 모두)이다 |
| `worker/configsync` 전체 | Linux(container, 바쁜 기계) | 통과 193, 실패 0, 건너뜀 5(파일 이름의 규칙이 다른 file system의 것), 189초 |
| 실패와 새 연결의 test, `-race` | Mac 2 | 통과. `configsync` 1분 3초, `worker` 1분 33초. **그 앞의 실행은 실패했다**: 새 test `TestAWaitThatEndsForNothingCallsForNoLook`이 확인과 같은 때에 다른 goroutine에서 값을 바꾸었다. test의 잘못이고 test를 고쳤다(제품의 code가 아니다) |
| `worker/configsync` 전체, 고치는 도중의 한 번 | Mac 2 | **600초의 한도에 닿아 끝났다**. 실패한 test는 없었고, 다른 일이 그 기계의 processor 넷을 쓰고 있었다(load 27–33). 시험의 시간을 줄인 까닭 가운데 하나다 |
| gofmt, `go vet`(darwin/arm64, linux/amd64, linux/arm64, windows/amd64, `integration`이 있고 없고) | Mac 1 | 통과. Windows에서 돌린 것은 없다(`NOT_VERIFIED`) |

### 임시 directory의 자리
[worst_space.py](worst_space.py)가 한도에서 셈한 가장 큰 값과 [linux.txt](linux.txt)의 잰 값(넷을 동시에, MiB):

| 모양 | 파일, 계산 | 파일, 잰 최대 | 파일과 slab, 같은 때의 최대 | container 전체의 최대(앞) |
|---|---|---|---|---|
| **어느 revision이든, 셈** | **211** | | | |
| 1 MiB 파일 16개와 빈 파일들, directory 1단계 | 209 | 209 | 227 | 759 (91) |
| 같은 것, 15단계, 이름 때문에 다시 보는 것 | 209 | 209 | 345 | 831 (119) |
| 크기가 같은 작은 파일들, 1단계 | 97 | 97 | 116 | 755 (137) |
| 같은 것, 15단계 | 97 | 97 | 218 | 772 (145) |
| 같은 것, 15단계, 이름 때문에 다시 보는 것 | 97 | 97 | 189 | 678 (300) |

사본의 크기는 5 ms마다 읽은 표본이라 최대를 지나칠 수 있다: 한도로는 셈을 쓴다. "(앞)"은 그 container에서 바로 앞에 돌던 것의 값이다.

### 시간
[whole_time.txt](whole_time.txt)의 첫 부분, Mac 2, 다른 agent의 일로 load 14–35, 번갈아 두 번. 올리기 하나 / 넷을 동시에, 초의 범위:

| revision | main `c199249` | 지금 |
|---|---|---|
| 파일 2,000개, 850 byte씩 | 1.8–3.4 / 3.0–6.0 | 2.2–4.8 / 3.5–6.5 |
| 같은데 gitleaks가 이름 때문에 보지 않는 것들 | 1.6–3.3 / 3.4–4.7 | 3.1–6.3 / 4.2–8.4 |
| 파일 2,000개, 16 MB | 2.3–3.8 / 3.6–5.5 | 2.7–4.8 / 4.8–8.2 |
| 1 MiB 파일 15개, 그런 이름 | 0.9–1.9 / 1.4–1.7 | 1.6–2.9 / 2.7–5.0 |

load가 실행마다 달라 작은 차이는 가릴 수 없고, 조용할 때 다시 재지 않았다. gitleaks를 여섯 번 다 부르게 만든 revision은 Mac 1에서 load 7일 때 한 번씩 재어 하나에 8.6초, 넷을 동시에 11.0초였고 모두 받아들여졌다(test로 남기지 않았다). 한도는 gitleaks 한 번에 60초, 검사 전체 2분이다. **두 PC 사이의 전체 시간(30초의 경로)은 이 변경으로 다시 재지 않았다.** (2026-12-30: 장비 하나에서 Worker 둘 사이를 쟀다. 위의 "보통의 변경 하나". 장비 두 대 사이는 그대로 재지 않은 것이다.) 파일의 뒷부분은 중간 판(`4ea8d2c`)을 잰 것이다.

test의 시간([test_time.txt](test_time.txt)): 이 변경 전(`7f955e0`)에 견준 `internal/configrepo`의 비는 중간 판 `2d4dea8`이 1.09–1.20배, 리뷰 1차 뒤의 것이 거기서 다시 1.08–1.25배다. 두 판을 같은 순간에 시작해 쟀다. CI에서 잰 것은 아니다. 위의 "기다리는 commit"의 test가 더한 시간은 견주어 재지 않았다.

### 앞의 중간 판에서 돌린 것
| 무엇 | 어디, 어느 판 | 결과 |
|---|---|---|
| `go test ./...` | Mac 2, `6c639ea` | 통과 |
| `go test -race`: `configrepo`, `gateway`, `controlplane`, `worker/configsync`, `telemetry` | Mac 2 `6c639ea`, Mac 1 `5e2b9e0` | 통과 |
| 변형 137개 | Mac 2, `8fc0488` | 모두 test가 잡는다(그 출력은 뒤의 실행의 것으로 바꿨다). 첫 실행은 132개였다: 셋은 test가 너무 물렀고 둘은 build되지 않았다. 고친 뒤의 것이다 |
| 그 뒤 바뀐 code에 닿는 변형 24개 | Mac 1, `5e2b9e0` | 모두 잡는다 |
| `linux.sh` 전체(재는 부분까지) | Mac 1, `6c639ea` | 통과([linux.txt](linux.txt)). descriptor 24개로 스무 번은 이번에 모두 끝까지 보고 받아들였다. 같은 날 Mac 2에서는 끝까지 보지 못한 실행이 나왔고 거부했다([low_fd.txt](low_fd.txt)) |
| `rollback.sh` | Mac 1, `6c639ea` | 통과, 출력은 [rollback.txt](rollback.txt)와 같다 |
| 통합 test 전체, `go test`의 한도 그대로 | Mac 1, `6c639ea` | 통과. `configrepo`는 398초. 더 앞의 판에서는 load 20–40일 때 한도 10분에 걸려 실패한 일이 있다([integration_mac1.txt](integration_mac1.txt)) |
| `go test -race ./internal/worker/configsync` | Mac 2, `f4c38fe` | 처음에 **실패**: `TestAPublicationOnAMovedHeadIsTriedAgainSoon`의 한 경우가 20초 안에 끝나지 않았다(load 26. BL-086에 이미 적힌, 시간에 기대는 test다). load가 내려간 뒤 다시 돌려 통과 |
| `names.py`(gitleaks 8.30.1의 기본 설정) | Mac 1 | [names.txt](names.txt). version을 올릴 때 다시 돌린다 |

**시작 시험의 우연한 실패.** Linux에서 되풀이하다가 시작 시험이 무작위로 만든 열쇠 하나를 gitleaks가 알리지 않아 저장소가 열리지 않은 일이 있다: 계산으로 약 2,450번에 한 번이다. 열쇠의 글자를 바꿔 그런 우연을 없앴다(`TestTheTestKeysMakeNoWord`).

**확인하지 않은 것.** Windows에서 돌린 것이 없다(`NOT_VERIFIED`). gitleaks 8.30.1만 보았다. CI, 두 PC 사이의 전체 길.

## 미리 아는 이름 (독립 리뷰, `dd2175c`의 N7)
시작의 확인이 임시 directory에서 정해진 이름 하나(`aeos-scan-`과 0 서른둘)를 물었다. 공용 `/tmp`에서 다른 사용자가 그 이름에 무엇을 두면 서버가 시작하지 않았다. 지금은 검사의 directory와 같은 함수가 뽑은 난수 이름을 묻는다. `TestOpenAsksForNoNameOthersCanTake`가 그 이름에 네 가지를 둔다([known_name.txt](known_name.txt)):

| 그 이름에 둔 것 | `dd2175c`, macOS | `dd2175c`, Linux | 고친 뒤, 둘 다 |
|---|---|---|---|
| 파일 | 열리지 않는다 | 열리지 않는다 | 열린다 |
| 아무도 들어갈 수 없는 directory | 열리지 않는다 | 열리지 않는다 | 열린다 |
| 자신을 가리키는 link | 열리지 않는다 | 열리지 않는다 | 열린다 |
| 깊은 directory로 가는 link | 열리지 않는다 | 열린다(Linux는 link가 가리키는 길이를 세지 않는다) | 열린다 |

돌린 것(Mac 1): `internal/configrepo` 전체를 `go test -race`로, `go vet ./...`를 여섯 대상으로, `linux.sh`([linux.txt](linux.txt)를 그 출력으로 바꿨다), `make docs-check`: 모두 통과. 변형은 더한 하나와 닿는 둘만 돌렸다: 모두 test가 잡는다. 다른 package의 test, 나머지 변형, `rollback.sh`, 통합 test는 이 수정 뒤에 돌리지 않았다. 임시 directory에서 server가 정해진 이름을 묻는 곳은 이것 하나였다: 시작 시험과 검사는 난수 이름을 만들고, 치우기와 절차서의 명령은 기록에 있는 난수 이름만 본다.

## 이름으로 여는 것 (독립 리뷰, `03ed7ad`의 N1–N4)
치우는 쪽이 쓰이고 있는 directory의 lock을 기다리는 사이 검사가 끝나고, 비는 이름에 다른 사용자가 FIFO를 놓으면, 치우는 쪽이 `scanner/`의 lock을 잡은 채 끝없이 멈췄다(N1). 같은 까닭의 것을 이 변경 전체에서 찾았다. `03ed7ad`의 code에서 실패를 먼저 보았다([names_before.txt](names_before.txt), Mac 1).

| 무엇 | `03ed7ad`에서 | 고친 뒤 |
|---|---|---|
| N1: 이름에 FIFO, 또는 FIFO로 가는 link | 치우기가 끝나지 않는다 | 이름은 한 번만, directory일 때만, link를 따라가지 않고 기다리지 않고 연다. 연 그것을 잠근다 |
| directory로 가는 link | 가리키는 directory를 잠갔다 | 거부한다 |
| 검사할 파일의 쓰기: 쓰이고 있는 directory가 지워지고 이름을 빼앗겼을 때(직접 찾은 것) | FIFO에서 멈췄고, link면 서버 자신의 파일을 덮어썼다 | 이름이 아니라 열어 둔 directory를 통해 쓴다 |
| N2: 취소되었거나 시간이 다했고 lock은 비어 있다 | "another process holds its lock" | 취소되었다거나 시간이 다했다고 한다 |
| N3: directory를 만들고 lock을 잡지 못했다(Windows에서 lock 파일이 남는다) | 파일을 미리 두어 흉내 내면 directory와 기록이 남았다 | 남지 않는다. **Windows에서 돌린 것이 아니다**: vet만 했다 |
| N4: 절차서의 명령을 다른 directory에서, 또는 읽을 수 없는 `scanner/`로 | "nothing is left" | `cannot look in: scanner/ of this directory` |

돌린 것(`dc13cda`. `mutations.txt`와 `linux.txt`는 그 뒤 지금 code의 출력으로 바꿨다):

| 무엇 | 어디 | 결과 |
|---|---|---|
| `go test -race`: `dirlock`, `configrepo`, `worker`, `gateway`, `controlplane`, `telemetry`, `cmd/controlplane`, `cmd/worker` | Mac 2 | 통과 |
| `go test ./...` | Mac 2 | 통과 |
| 변형 75개(새 code의 것 15개) | Mac 2 | 모두 검출([mutations.txt](mutations.txt)) |
| `go vet ./...`, darwin·linux·windows의 arm64·amd64 | Mac 1 | 통과 |
| `linux.sh` | Mac 1 | 통과([linux.txt](linux.txt)) |
| `rollback.sh`, 절차서의 명령을 BusyBox와 Debian의 dash에서 | Mac 1 | 통과([rollback.txt](rollback.txt), 뒤의 둘은 기록 파일이 없다) |
| 통합 test | | **돌리지 않았다** |
| 검사에 드는 시간(파일을 `os.Root`로 쓴 뒤) | | **다시 재지 않았다**: 아래의 시간은 앞의 code의 것이다 |

변형의 앞선 실행에서 둘이 살아남았다. 하나는 이제 겹치는 확인(만든 직후 이름을 한 번 더 보는 것)이라 code와 변형을 함께 뺐다: 쓸 자리를 열 때 같은 것을 댄다. 다른 하나는 test의 빈틈이라 경우를 더했다. 그 뒤 위의 표 전체를 다시 돌렸다.

`linux.sh`는 두 번 고쳤다. "차례도 확인도 없는 변형은 져야 한다"가 한 번의 실행에서 지지 않았다(370번 가운데 실패 0): 드문 경합이라 한 번으로는 알 수 없으므로 다섯 번까지 돌리고 실행마다 적는다. 정해진 순서의 test(변형의 "차례"와 "이름")가 규칙 자체를 본다. 그리고 다른 사용자의 process가 먼저 끝나며 test를 죽인 일(137)이 있어, test가 끝난 뒤에 끝내게 했다.

## 독립 리뷰 2차 뒤의 수정
먼저 `ef0b2cc`에서 재현했다(Mac 1).

| 지적 | 재현한 것 | 고친 뒤 |
|---|---|---|
| 취소된 시작이 `scanner/`의 lock을 계속 기다린다(Codex 관찰, Claude L7) | 1초 뒤 취소, 기록 둘: 60초. 올리기는 취소되면 바로 끝났다(고칠 것이 없었다) | 취소되면 바로 끝난다 |
| 기록마다 따로 기다린다(Claude L7) | 기다림을 0.5초로 줄이고 기록 20개: 10.5초 | 기록 수와 관계없이 한 번 |
| lock을 놓은 뒤 이름으로 다시 지운다(Codex 관찰) | 첫 지우기가 실패하면 lock이 비어 있는 채로 두 번째를 했다 | 한 번만 한다. 남으면 다음 치우기의 일이다 |
| 사본이 남았는데 절차서의 명령이 `nothing is left`라고 한다(Codex 관찰) | 들어갈 수 없는 임시 directory: 기록을 지우고 그렇게 말했다 | 기록을 두고 `cannot look in:`이라고 한다. 사본을 이름으로도 찾는다([rollback.txt](rollback.txt)) |
| 시작 시험의 마지막 확인에 test가 없다(Claude L9) | 그 확인을 뺀 변형 | test가 검출한다 |

Mac 1에서 차례로: `go test -race ./internal/configrepo`, `./cmd/controlplane`, `./internal/controlplane`, `make docs-check`, `rollback.sh` 통과. 변형은 이 수정에 닿는 것만 돌렸다([mutations_round2.txt](mutations_round2.txt)). 모두 검출했다. Windows의 지우기는 build와 vet만 했다. 통합 test와 `linux.sh`는 이 수정 뒤에 돌리지 않았다.

## 치우는 쪽과 검사의 경합 (독립 리뷰 1차: Codex M1, Claude M1)
첫 code에서는 만들어졌고 아직 lock이 없는 directory를 치우는 쪽이 지울 수 있었고, Claude reviewer는 다른 사용자가 그 이름을 가져가 token이 든 올리기 370번 가운데 1번이 받아들여지는 것을 보였다. 고친 것은 ADR-014의 추가 5번이다(차례, 이름과 물건). 확인한 것:

- 기록, 만들기, lock의 사이마다, 그리고 쓴 뒤와 검사한 뒤에 치우기를 부른다. 같은 서버에서와 다른 process에서. 앞의 셋에서는 기다리고, 어디서도 지우지 않으며, 올리기는 받아들여진다.
- lock 뒤, 쓴 뒤, 검사한 뒤에 그 이름을 비우거나, 깨끗한 파일이 든 다른 directory나 link로 바꾼다: 비밀이 든 revision은 받아들여지지 않고 `scan.failed`이며, 이름을 가져간 것은 지워지지 않는다. 검사 뒤에 보는 것을 뺀 변형에서는 이 test가 받아들여진 비밀을 잡는다.
- Linux container에서 uid 502가 비는 이름을 모두 가져가고 uid 501의 서버가 쉬지 않고 치우는 동안 token이 든 것을 370번 올렸다: 370번 모두 token 때문에 거부, 검사 실패 0, 받아들임 0, 다른 사용자가 읽은 파일 0. 차례를 뺀 변형에서는 검사 실패 14, 받아들임 0. 둘 다 뺀 변형에서는 검사 실패 7, 받아들임 0이다(지금 code의 `linux.txt`. 실행마다 다르고 0인 때도 있다): **reviewer가 본 받아들임 자체는 이 실행에서 다시 나오지 않았다.** 받아들여질 수 있다는 것은 위의 정해진 순서의 test가 보인다.

`e2aa8fc`에서 변형의 첫 실행(57개)은 51개를 검출했다. 둘은 build되지 않아 변형을 고쳤고, 넷은 살아남아 test를 더하거나 엄하게 했다.

## memory
**앞의 모양(사본 둘을 함께, `7f955e0`)의 것이다. 지금의 것은 위 "파일마다 끝까지"에 있다.** revision은 한도에 맞췄다: manifest를 넣어 파일 2,000개, 16,725,480 byte(파일마다 directory 1단계)와 16,775,887 byte(허용되는 가장 깊은 15단계). 한도는 16,777,216 byte다. 넷을 동시에 검사했고, 파일·inode·slab·container 전체를 같은 때에 5 ms 간격으로 읽었다.

| | 1단계 | 15단계 |
|---|---|---|
| 파일, 계산 | 190 MiB | 190 MiB |
| 파일, 잰 최대 | 190 MiB | 190 MiB |
| inode | 24,016 | 135,960 |
| slab이 는 것, 잰 최대 | 31 MiB | 103 MiB |
| 파일과 slab, 같은 때의 최대 | 221 MiB | 293 MiB |
| container 전체의 최대(gitleaks, git, test 자신의 파일을 넣은 것) | 710 MiB(앞 106) | 834 MiB(앞 296) |

앞의 판은 15단계를 파일 1,900개로 쟀는데 그 수를 적지 않았고 기본값으로는 한도를 넘었다(Codex M2). 그 수와 도구는 지웠다.

## 앞과 뒤 (두 Mac, 파일 2,000개, directory마다 20개)
**첫 code `da235d4`로 잰 것이다.** 마지막 code가 더한 것은 lock 하나와 확인 두 번이고, 두 Mac의 실행은 다시 하지 않았다. 서버의 받기만 Mac 2에서 두 code를 번갈아 다시 쟀다([native_mac2.txt](native_mac2.txt)): 첫 code와 마지막 code 모두 중앙값 약 1.00초(각각 32번, 0.98–1.04초와 0.98–1.06초).

trace를 넣은 사본 둘을 번갈아 돌렸다: 앞은 `52b8242`(설정 저장소는 main과 같다), 뒤는 거기에 이 변경만. 실행 넷, 쪽마다 추가·수정 표본 16개([measured.txt](measured.txt)). load는 Mac 1의 1분 평균이고 **표본의 앞과 뒤에만 쟀다: 도중의 값은 없다.** 실행 넷 동안 다른 agent가 Mac 1에서 일하고 있었고(그 작업 tree의 파일 시각이 그 사이에 있다), 무엇을 언제 돌렸는지는 여기 기록에 없다. 두 쪽의 load가 같지 않았다(시작 때의 중앙값 앞 12, 뒤 29).

| | 앞: 중앙값 / 최대 | 뒤: 중앙값 / 최대 |
|---|---|---|
| 사본 쓰기 | 1.5 / 48.6초 | 0.1 / 0.3초 |
| gitleaks 두 번 | 1.5 / 17.8초 | 0.5 / 2.1초 |
| 검사 전체 | 3.9 / 86.1초 | 0.6 / 3.5초 |
| 서버가 받는 데 | 4.2 / 90.8초 | 1.1 / 9.0초 |
| 저장에서 상대의 파일까지 | 22.9 / 124.6초 | 20.9 / 59.5초 |
| 30초를 넘은 표본 | 16개 가운데 2 | 16개 가운데 6 |

**전체 시간으로는 앞과 뒤를 가릴 수 없다.** 30초를 넘은 표본의 시간을 겹치지 않게 나눈 것이다(초, [parts.txt](parts.txt)). "보내는 Worker"는 저장을 알아채고 가라앉기를 기다리고 묶는 것, "git"은 서버가 bind mount에서 돌리는 것(받기, 검사 안의 읽기, 상대에게 주기), "그 밖"은 전송과 database와 나머지다.

| 표본 | load 앞→뒤 | 전체 | 쓰기 | gitleaks | 지우기 | git | Promote | 그 밖 | 보내는 Worker | 받는 쪽 적용 |
|---|---|---|---|---|---|---|---|---|---|---|
| 앞 B→A 추가 | 12→51 | 124.6 | 48.6 | 17.8 | 19.1 | 5.2 | 3.8 | 1.2 | 16.1 | 12.8 |
| 앞 B→A 수정 | 52→40 | 77.9 | 39.5 | 16.9 | 1.1 | 3.2 | 0.2 | 1.1 | 14.1 | 1.8 |
| 뒤 A→B 추가 | 22→38 | 32.2 | 0.1 | 1.0 | 0.0 | 3.2 | 1.9 | 1.0 | 23.0 | 1.9 |
| 뒤 A→B 수정, revision 2개 | 41→61 | 59.5 | 0.3 | 3.1 | 0.0 | 8.2 | 4.8 | 1.8 | 40.4 | 0.8 |
| 뒤 B→A 추가 | 75→76 | 38.6 | 0.2 | 1.3 | 0.0 | 5.1 | 4.5 | 1.4 | 14.8 | 11.4 |
| 뒤 B→A 수정 | 77→87 | 38.4 | 0.3 | 2.1 | 0.0 | 6.5 | 4.8 | 2.5 | 15.0 | 7.1 |
| 뒤 A→B 추가, revision 2개 | 95→82 | 52.9 | 0.2 | 3.0 | 0.1 | 9.6 | 4.4 | 1.5 | 33.4 | 0.6 |
| 뒤 A→B 수정 | 72→62 | 34.0 | 0.1 | 1.6 | 0.0 | 3.7 | 1.8 | 1.0 | 24.8 | 1.0 |

- 검사에 드는 부분(쓰기, gitleaks, 지우기)은 느린 표본에서 앞 57.5·85.5초, 뒤 1.1–3.4초다. 앞의 느린 표본은 둘뿐이다.
- 뒤의 느린 표본에서 남은 것은 Worker 쪽이 가장 크다: 보내는 쪽 14.8–40.4초(revision 둘로 나뉜 표본이 33초 이상), 받는 쪽의 적용 0.6–11.4초. 파일 저장이 끝난 뒤 가라앉기를 기다리는 시간은 조용할 때도 약 14초다.
- 서버의 git과 Promote가 5.1–14.0초다. bind mount에 있는 부분이고, 이 변경은 건드리지 않았다. 조용할 때는 합이 약 0.6초다.
- database만의 시간은 따로 재지 않았다: 전송과 합쳐 1.1초 이하다.
- 같은 받기를 Mac 2의 자기 file system에서(Docker 없이, load 2, 다섯 번씩) 돌리면 받기 0.95–0.99초, Promote 0.03초다([native_mac2.txt](native_mac2.txt)). 다른 장비이고 load가 낮다: 차이 가운데 얼마가 bind mount의 것이고 얼마가 load의 것인지는 이것으로 가르지 못한다.

**뺀 것.** load를 일부러 걸어 비교한 실행 둘(10:38:45, 10:46:10 UTC 시작)은 표에 없다. 뒤의 것에는 다른 agent가 일부러 건 load(10:46–10:55)가 겹쳤고, 앞의 것은 짝이 없다.

## 2분 한도
바꾼 뒤 검사는 가장 길 때 3.5초, 받기 전체는 9.0초다(시작 load 최대 95). 앞에서는 86.1초였고, 원인을 찾던 실행에서는 103.4초였다([diagnosis_sample.txt](diagnosis_sample.txt)). 잰 크기(약 1.7 MB)와 load에서는 한도에 가깝지 않다. 16 MiB의 revision을 bind mount와 높은 load에서 재지는 않았다. 한도는 바꾸지 않았다.
