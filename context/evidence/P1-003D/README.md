# P1-003D 증거

- Task: P1-003D 상대 경로 `--state-dir`로 실행한 `aeos-worker config diff`·`config resolve --theirs`의 결함 수정 · 날짜: 2026-12-22
- 환경: macOS arm64(APFS), Go 1.27.5, 시스템의 git. gitleaks와 mise는 이 PC에 없다(그래서 `configrepo`의 gitleaks test는 여기서 돌지 못했다. 아래).
- 역할 분담: 결함은 P1 gate smoke를 실제 Mac 둘로 처음 돌리면서 둘째 Mac에서 드러났다. 원인 분석과 재현 단위 test의 초안은 다른 provider(Antigravity CLI)가 냈고, 그 분석을 이 세션(Claude Code, 둘째 Mac)이 code로 검증한 뒤 구현했다. 구현한 세션이 한 검증은 **독립 검증이 아니다.** 독립 리뷰는 ADR-027대로 다른 provider가 한다.
- 이 directory의 출력에는 host 이름, IP, 계정 이름, 홈 directory 경로가 없다. test의 임시 directory 경로가 찍힌 출력은 싣지 않았다(실패한 자리만 남는 출력만 실었다).

## 결함
`aeos-worker config diff <file> --state-dir <상대 경로>`가 적용된 revision을 읽어야 할 때(충돌이 열려 있을 때가 그렇다) 다음으로 실패했다. revision은 그 PC의 저장소에 온전히 있었다.

```
configsync: the applied revision is not on this PC whole; run the Worker while it is connected, then try again
```

`config resolve --theirs`도 같은 길을 지나 같은 말로 실패했다. 절대 경로 `--state-dir`로는 둘 다 된다. 충돌이 없을 때의 `diff`(`No difference.`), `config status`, `config resolve --mine`은 상대 경로로도 되었다: 이들은 git을 부르지 않는다.

## 원인 (code로 확인한 것)
Antigravity CLI의 분석은 "`configsync.openDesk`가 state directory를 받은 그대로 쓰고, `gitexec`는 git을 `cmd.Dir = os.TempDir()`에서 돌리므로 상대 `GIT_DIR`이 아무 데도 가리키지 않아 git이 128로 끝나고, `gitexec.Git.OK`가 그것을 '그 object가 없다'로 보고한다"였다. code로 확인한 것:

1. `cmd/worker/config.go`는 `--state-dir`의 값을 `configsync.Diff`·`Resolve`·`Add`·`ReadStatus`에 그대로 넘긴다. `worker run`은 `configsync.New`를 지나는데, `New`는 `StateDir`과 `SyncDir`을 `filepath.Abs`로 절대 경로로 만든다(`internal/worker/configsync/sync.go:220-234`). 명령의 입구인 `openDesk`(`manage.go`)와 `ReadStatus`(`status.go`)는 그러지 않았다.
2. `openDesk`가 만드는 `desk.dir`과 `repo.dir`(`<state>/config/<scope>/repo.git`)이 상대 경로로 남는다. Go의 `os` 호출(`os.Stat`, lock, `os.OpenRoot`)은 process의 작업 directory 기준이어서 다 되지만, `repo.view()`(`repo.go:47`)가 그 경로를 `GIT_DIR`로 git에 넘기고, `gitexec.Git.Command`는 `cmd.Dir = os.TempDir()`로 git을 돌린다(`internal/gitexec/gitexec.go:115`). git은 임시 directory 아래에서 저장소를 찾다가 `fatal: not a git repository`로 128에 끝난다.
3. `Git.OK`는 git이 비정상 종료 code로 끝난 모든 경우를 `(false, nil)`로 돌려주었다(`gitexec.go:168-169`, 고치기 전). `desk.theirs`(`manage.go`)는 `repo.has`의 false를 "적용된 revision이 이 PC에 없다"로 말했다.
4. `Diff`는 `theirs`를 지나지 않는 경우(scope가 파일을 지웠을 때)에도 두 사본을 `<state>/config/<scope>/outgoing/{scope,here}`에 써서 `git diff --no-index`에 상대 경로로 넘겼다(`manage.go:333`): 같은 이유로 git이 다른 곳을 보고, "git printed no difference for two files that differ"로 실패했다.

직접 보인 것: 아래 [before_fix_library_test_with_gitexec_change.txt](before_fix_library_test_with_gitexec_change.txt)는 `gitexec.OK`만 고친 상태에서 돌린 것인데, git의 말 그대로 `fatal: not a git repository: '002/config/<scope>/repo.git'`(상대 경로)가 드러난다.

## 바꾼 것
제품 code 4곳, 모두 작은 diff다. `cmd/worker/main.go`는 건드리지 않았다(다른 PR이 바꾼다).

| 파일 | 변경 |
|---|---|
| `internal/worker/configsync/manage.go` `openDesk` | 들어온 `stateDir`을 `filepath.Abs`로 절대 경로로 만든다. `New`와 같은 방식, 같은 오류 문구. `Add`·`Resolve`·`Diff`가 모두 여기를 지나므로 `repo.dir`과 `git diff --no-index`의 두 경로가 다 절대 경로가 된다. 없는 directory는 그대로 `ErrNoOwnScope`(`Abs`는 경로를 보지 않는다). lock, link 검사는 그대로다 |
| `internal/worker/configsync/status.go` `ReadStatus` | 같은 정규화. git을 부르지 않으므로 결함은 없었지만 `New`·다른 명령과 같게 한다 |
| `internal/gitexec/gitexec.go` `Git.OK` | git이 **1**로 끝난 것만 "아니오"(`false, nil`)다. 128 등 다른 code는 "물을 수 없었다"는 오류다(아래 "결정") |
| `internal/configrepo/store.go` `open` | Control Plane 설정 저장소의 root를 `filepath.Abs`로 절대 경로로 만든다(아래 "같은 결함을 찾은 곳") |

test 3개를 더했다: `internal/worker/configsync/relative_test.go`, `internal/gitexec/relative_test.go`, `internal/configrepo/relative_test.go`. `cmd/worker`를 지나는 test는 더하지 않았다(아래 "하지 않은 것").

### 결정: `gitexec.OK`가 128을 "없다"로 보고하지 않게 했다
- 근거: 여기서 `OK`로 묻는 것은 `git cat-file -e <id>`뿐이고(`configsync/repo.go:70`, `configrepo/git.go:110`은 test에서만 쓴다), git은 "없다"를 1로, "할 수 없었다"(`die`: 저장소 없음, 잘못된 이름, 깨진 저장소)를 128로 말한다. 128을 "없다"로 읽으면 환경의 고장이 사용자에게 "revision이 없다"는 판단으로 둔갑한다: 이번 결함이 그것이다. 고친 뒤에는 같은 종류의 회귀가 git의 말 그대로 오류로 드러난다.
- 호출자가 **없는 object**에 대해 전과 같이 동작하는 것: `TestOKTellsNoFromNoRepository`가 실제 저장소에서 없는 object는 `(false, nil)`, 있는 object는 `(true, nil)`, 상대 `GIT_DIR`과 없는 directory는 exit 128의 오류임을 본다. `configsync`의 두 호출자(`desk.theirs`, `Syncer.ensureApplied`)는 `repo.ensure`가 저장소를 먼저 만든 뒤 ledger의 commit id로 묻는다: 기존 test(`TestTheWorkersRepository`: 저장소를 지운 뒤 다시 채우기, `TestAConflictIsResolved`, `TestRemovedOnOnePCAndChangedOnAnother` 등)가 그대로 통과한다. `configrepo`의 `ok`는 제품 code에서 호출하는 곳이 없다(test 셋뿐이고 모두 올바른 id로 묻는다).
- 달라지는 경우 하나: 사람이 `repo.git`을 손으로 지운 뒤 `config diff`를 치면 전에는 "revision이 없다, Worker를 돌려라"였고 지금은 `git cat-file: exit status 128: fatal: not a git repository: ...`다. Worker의 다음 look이 저장소를 다시 만드는 것은 같다.

### 같은 결함을 찾은 곳 (`gitexec.View`를 상대일 수 있는 경로로 만드는 자리)
| 자리 | 판단 |
|---|---|
| `internal/worker/configsync/repo.go:47` `repo.view()` ← `repo.dir` | Worker 명령 경로의 결함 그 자체. `openDesk`가 고친다. `worker run`은 `New`가 이미 절대 경로다 |
| `internal/worker/configsync/propose.go:173` `View{GitDir: r.dir, Quarantine: objects}` | `Syncer`만 지난다(`New`가 절대 경로). 결함 없음 |
| `internal/worker/configsync/repo.go:54-59` `ensure`가 `git init --bare <tmp>` | `tmp`는 `r.dir`의 부모에서 만든다. 명령은 `ensure`를 부르지 않고, `Syncer`는 절대 경로. `openDesk` 수정으로 명령 쪽도 절대 경로 |
| `internal/worker/configsync/manage.go:333` `git diff --no-index -- a b` | `a`, `b`는 `desk.dir` 아래. 결함(위 원인 4). `openDesk`가 고친다. 돌려주는 diff는 git이 찍은 두 경로를 잘라내고 `--- the scope: …`/`+++ this PC: …`로 바꾼다: test가 절대·상대 두 표기 모두 안 나오는 것을 본다 |
| `internal/configrepo/git.go:44` `view.of()` ← `Store.repoDir(k)` = `Join(s.root, …)`(`store.go:175`) | `root`는 `configrepo.Open(ctx, root)`가 받은 그대로였고, `cmd/controlplane/main.go:491`은 `--config-dir`(`main.go:317`)의 값을 그대로 넘긴다. **같은 결함**: 상대 `--config-dir`로 띄운 Control Plane은 첫 저장소를 만드는 `git symbolic-ref`부터 실패하고, test가 보인 대로 올바른 bundle을 `bundle.invalid`로 거부한다(환경의 고장을 Worker의 잘못으로 보고). 한 줄짜리 같은 수정이라 `open`에서 `Abs`로 고쳤고 `TestTheStoreTakesARelativeDirectory`가 덮는다. `config init`·`show-key`·`rotate-key`(`main.go:224`)는 `os` 호출만 한다 |
| `internal/backup/backup.go:559, 596, 613` `View{GitDir: Join(root, rel)}` | `Create`(`:185`)와 `verify`(`:452`)가 `root`를 먼저 `Abs`한다. 결함 없음 |
| `internal/configspec/spectest/spectest.go` | test 도우미, `t.TempDir()`의 절대 경로. 결함 없음 |

## 실행한 명령과 결과
모두 이 작업 tree에서, 저장소 root에서 `go`를 직접 돌렸다(mise 없음). 출력 파일은 이 directory에 있다.

| # | 명령 | 상태 | exit | 출력 |
|---|---|---|---|---|
| 1 | `go test -count=1 -run TestTheCommandsTakeARelativeStateDirectory ./internal/worker/configsync/` | **고치기 전**(main의 code, 새 test만 둠) | 1 | [before_fix_library_test.txt](before_fix_library_test.txt): `diff`·`resolve --theirs`가 보고된 그 문구로, `diff of a file the scope removed`가 "git printed no difference"로 실패. `resolve --mine`·`status`·`add`·`no record`는 통과(git을 부르지 않는다) |
| 2 | 같은 명령 | `gitexec.OK`만 고치고 `openDesk`는 전 그대로 | 1 | [before_fix_library_test_with_gitexec_change.txt](before_fix_library_test_with_gitexec_change.txt): 같은 셋이 실패하되 git의 말(`not a git repository: '<상대 경로>/repo.git'`)이 드러난다 |
| 3 | 같은 명령 | 고친 뒤 | 0 | [after_fix_library_test.txt](after_fix_library_test.txt) |
| 4 | `go test -count=1 -run TestOKTellsNoFromNoRepository ./internal/gitexec/` | `OK` 수정을 임시로 되돌리고 | 1 | [before_fix_gitexec_test.txt](before_fix_gitexec_test.txt): 상대 `GIT_DIR`에서 `false, <nil>` |
| 5 | 같은 명령 | 고친 뒤 | 0 | (아래 12번의 출력에 있다) |
| 6 | `go test -count=1 -run TestTheStoreTakesARelativeDirectory ./internal/configrepo/` | `open`의 `Abs`를 임시로 되돌리고 | 1 | [before_fix_configrepo_test.txt](before_fix_configrepo_test.txt): `Receive: … bundle.invalid` |
| 7 | 같은 명령 | 고친 뒤 | 0 | [after_fix_configrepo_test.txt](after_fix_configrepo_test.txt) |
| 8 | `go build ./...` | 고친 뒤 | 0 | [go_build.txt](go_build.txt) (빈 출력) |
| 9 | `go vet ./...`, 마지막 편집 뒤 `go vet ./internal/worker/... ./internal/gitexec/... ./internal/configrepo/... ./cmd/worker/...` | 고친 뒤 | 0, 0 | [go_vet.txt](go_vet.txt) (빈 출력) |
| 10 | `gofmt -l internal cmd` | 고친 뒤 | 0 | [gofmt.txt](gofmt.txt) (빈 출력: 고칠 파일 없음) |
| 11 | `go test -count=1 ./internal/worker/... ./internal/gitexec/... ./cmd/worker/...` | 고친 뒤 | 0 | [go_test_worker_gitexec_cmdworker.txt](go_test_worker_gitexec_cmdworker.txt) |
| 12 | `go test -count=1 -v -run '…RelativeStateDirectory\|…NoRepository\|…RelativeDirectory' ./internal/worker/configsync/ ./internal/gitexec/ ./internal/configrepo/` | 모든 편집을 마친 뒤 | 0 | [after_fix_new_tests_verbose.txt](after_fix_new_tests_verbose.txt): 새 test 전부, 하위 test 7개 포함 통과 |
| 13 | `go test -count=1 ./internal/configrepo/...` | 고친 뒤 | **1** | [go_test_configrepo.txt](go_test_configrepo.txt): `TestStagingIsBounded`는 main에서도 실패하는 무관한 것으로 다른 PR이 고친다(여기서 손대지 않았다). 나머지 실패 9개는 모두 `gitleaks is not installed or not in PATH`: 이 PC에 gitleaks가 없어서다(CI에는 있다). 그 밖의 `configrepo` test는 통과 |
| 14 | `go test -count=1 ./internal/backup/... ./internal/configspec/... ./cmd/controlplane/...` | 고친 뒤 (`gitexec.OK`·`configrepo.open`의 다른 사용자) | 0 | [go_test_backup_configspec_controlplane.txt](go_test_backup_configspec_controlplane.txt) |

"임시로 되돌리고"는 `git stash` 없이 해당 줄을 편집기로 되돌렸다가 test를 돌린 뒤 다시 적용한 것이다. 마지막의 `git diff`로 제품 code 4곳의 수정이 모두 들어 있는 것을 확인했다(12번은 그 상태에서 돌렸다).

### 수정 없이 실패하는 test
- `TestTheCommandsTakeARelativeStateDirectory`의 `diff`, `diff of a file the scope removed`, `resolve --theirs`(1·2번). `resolve --mine`·`status`·`add`·`no record` 하위 test는 수정 없이도 통과한다: 이 길들은 git을 부르지 않아 결함이 없었고, 정규화가 이들을 깨지 않는 것과 `ErrNoOwnScope`가 그대로인 것을 지키는 용도다.
- `TestOKTellsNoFromNoRepository`(4번).
- `TestTheStoreTakesARelativeDirectory`(6번).

## 하지 않은 것
- **독립 검증.** 모든 검증은 구현한 세션이 했다.
- **실제 두 Mac에서의 재실행.** 이 결함이 드러난 gate smoke를 고친 binary로 다시 돌리지 않았다. 재현과 수정의 확인은 단위 test다(실제 git은 돈다).
- **`cmd/worker`를 지나는 test.** `config` 명령은 `--state-dir`의 값을 그대로 library에 넘기고(`cmd/worker/config.go`), `cmd/worker/main.go`는 이 task가 건드리지 않는다. 명령 수준에서 충돌 상태를 만들려면 서명된 revision을 내는 가짜 Control Plane이 필요한데 그것은 `configsync`의 내부 test 도우미에만 있어 싸지 않았다. 결함 없이 통과할 test(없는 상대 directory에 `ErrNoOwnScope`)는 더하지 않았다.
- `config history`·`rollback`은 state directory에서 등록 정보만 읽고(`internal/worker/config.go`, `os` 호출) Control Plane에 묻는다: git을 부르지 않아 이 결함이 없다. 상대 경로 test는 더하지 않았다(`history`가 쓰는 `ReadStatus`는 `status` 하위 test가 덮는다).
- gitleaks가 없어 `configrepo`의 gitleaks test 9개와 `Open`(실제 scanner)을 지나는 길은 이 PC에서 돌지 않았다. `open`의 수정은 가짜 scanner를 쓰는 test로 확인했다.
- Linux, Windows(`lock_other.go`), Apple Git과 다른 git 버전. git의 종료 code 1/128 구분은 이 PC의 git으로만 확인했다.
- 이 PC의 git 버전을 적지 못했다: 이 세션에서 `git --version` 실행이 승인되지 않았다.
