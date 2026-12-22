# P1-003D 증거

- Task: P1-003D 상대 경로 `--state-dir`로 실행한 `aeos-worker config diff`·`config resolve --theirs`의 결함 수정 · 날짜: 1차 2026-12-22, 2차 2026-12-22
- 환경: macOS arm64(APFS), Go 1.27.5, 시스템의 git(버전은 적지 못했다: 이 세션에서 `git --version` 실행이 승인되지 않았다). 1차에는 gitleaks와 mise가 PATH에 없었고, 2차에는 gitleaks가 PATH에 있다(mise는 없다). Linux·Windows는 `GOOS`를 바꾼 `go vet`만 했다.
- 역할 분담: 결함은 P1 gate smoke를 실제 Mac 둘로 처음 돌리면서 둘째 Mac에서 드러났다. 원인 분석과 재현 단위 test의 초안은 다른 provider(Antigravity CLI)가 냈고, 이 세션(Claude Code, 둘째 Mac)이 code로 검증한 뒤 구현했다. 1차 구현(PR #43, commit `12d21aa`)은 독립 리뷰(Codex CLI: FAIL, H1·M1·M2·L1–L3)와 Antigravity CLI의 추가 점검(`OK` 호출자 점검)을 받았고, CI의 통합 job이 실패했다. 2차는 그 지적을 이 세션이 하나씩 재현해 확인하고 고친 것이다. 구현한 세션이 한 검증은 **독립 검증이 아니다.**
- 이 directory의 출력에는 host 이름, IP, 홈 directory 경로, 이 PC의 계정 이름이 없다. test의 임시 directory 경로가 찍힌 줄은 `<tmp>/…`로 바꿨다. Go module 경로(`github.com/heracles-jo/…`)는 공개 저장소의 소유자 이름이라 그대로 있다(1차 README의 "계정 이름이 없다"는 문장은 이것까지 말한 것이 아니어서 고쳤다: L3).

## 결함
`aeos-worker config diff <file> --state-dir <상대 경로>`가 적용된 revision을 읽어야 할 때(충돌이 열려 있을 때가 그렇다) 다음으로 실패했다. revision은 그 PC의 저장소에 온전히 있었다.

```
configsync: the applied revision is not on this PC whole; run the Worker while it is connected, then try again
```

`config resolve --theirs`도 같은 길을 지나 같은 말로 실패했다. 절대 경로 `--state-dir`로는 둘 다 된다. 충돌이 없을 때의 `diff`(`No difference.`), `config status`, `config resolve --mine`은 상대 경로로도 되었다: 이들은 git을 부르지 않는다.

## 원인 (code로 확인한 것)
Antigravity CLI의 분석은 "`configsync.openDesk`가 state directory를 받은 그대로 쓰고, `gitexec`는 git을 `cmd.Dir = os.TempDir()`에서 돌리므로 상대 `GIT_DIR`이 아무 데도 가리키지 않아 git이 128로 끝나고, `gitexec.Git.OK`가 그것을 '그 object가 없다'로 보고한다"였다. code로 확인한 것:

1. `cmd/worker/config.go`는 `--state-dir`의 값을 `configsync.Diff`·`Resolve`·`Add`·`ReadStatus`에 그대로 넘긴다. `worker run`은 `configsync.New`를 지나는데, `New`는 `StateDir`과 `SyncDir`을 절대 경로로 만든다(`internal/worker/configsync/sync.go`). 명령의 입구인 `openDesk`(`manage.go`)와 `ReadStatus`(`status.go`)는 그러지 않았다.
2. `openDesk`가 만드는 `desk.dir`과 `repo.dir`(`<state>/config/<scope>/repo.git`)이 상대 경로로 남는다. Go의 `os` 호출은 process의 작업 directory 기준이어서 다 되지만, `repo.view()`(`repo.go:47`)가 그 경로를 `GIT_DIR`로 git에 넘기고, `gitexec.Git.Command`는 `cmd.Dir = os.TempDir()`로 git을 돌린다(`internal/gitexec/gitexec.go:115`). git은 임시 directory 아래에서 저장소를 찾다가 `fatal: not a git repository`로 128에 끝난다.
3. `Git.OK`는 git이 0이 아닌 code로 끝난 모든 경우를 `(false, nil)`로 돌려준다(main의 code 그대로다. 2차에서 1차의 변경을 되돌렸다: 아래). `desk.theirs`(`manage.go`)는 `repo.has`의 false를 "적용된 revision이 이 PC에 없다"로 말했다.
4. `Diff`는 `theirs`를 지나지 않는 경우(scope가 파일을 지웠을 때)에도 두 사본을 `<state>/config/<scope>/outgoing/{scope,here}`에 써서 `git diff --no-index`에 상대 경로로 넘겼다(`manage.go`): 같은 이유로 git이 다른 곳을 보고, "git printed no difference for two files that differ"로 실패했다.

직접 보인 것: [before_fix_library_test_with_gitexec_change.txt](before_fix_library_test_with_gitexec_change.txt)(1차, `gitexec.OK`만 고친 상태)에 git의 말 그대로 `fatal: not a git repository: '002/config/<scope>/repo.git'`(상대 경로)가 드러난다.

## 2차: 리뷰 지적의 확인과 처리
reviewer의 보고는 주장으로 받고 하나씩 재현했다. 이 세션의 sandbox는 작업 tree 밖(시스템 임시 directory 포함)에 쓰지 못해 **scratch copy를 만들지 못했다**: 재현은 이 clone 안에서, 고치기 전의 code 상태 그대로(H1·M2) 또는 해당 줄만 임시로 되돌린 상태(New, `OK`)에서 새 test를 돌려서 했고, 되돌린 줄은 다시 적용한 뒤 전체 test로 확인했다.

| 지적 | 확인한 것 | 처리 |
|---|---|---|
| **H1** (high) 상대 경로가 다른 Worker의 state를 고르고 그 파일을 덮어쓴다 | **재현했다.** 작업 directory가 link(`alias -> real/child`)를 지나 들어간 곳이고 `../state`를 주면, OS는 `real/state`(없음)를 읽는데 `filepath.Abs`는 `alias/..`를 글자로 접어 `base/state`(다른 state)를 고른다. 1차 code에서 `ReadStatus`·`Diff`가 그 state의 기록을 읽고(`+the decoy's line`이 diff에 나온다), `Resolve`가 그 state의 lock을 기다렸다(lock을 쥐고 있으니 `context deadline exceeded`): [r2_before_fix_h1_configsync.txt](r2_before_fix_h1_configsync.txt). **`configsync.New`도 main에서 같은 `Abs`를 쓰고 같은 결함이 있다**: 같은 상황에서 기록을 `base/state`에 두었다([r2_before_fix_new_configsync.txt](r2_before_fix_new_configsync.txt)). 돌아가는 Worker와 명령이 같은 directory를 말해야 하므로 같은 방법으로 고쳤다 | `gitexec.Locate`(아래 "결정")로 세 곳(`openDesk`, `ReadStatus`, `configrepo.Open`)과 `New`를 고쳤다. 회귀 test: `TestARelativeDirectoryIsReadAsTheSystemReadsIt`(link를 지난 작업 directory, 앞의 `..`, 구별되는 state 둘, 다른 쪽은 lock도 변경도 받지 않는다는 단언: 그쪽 lock을 쥔 채 명령을 돌리고 파일·기록을 앞뒤로 비교), `TestTheWorkerReadsItsDirectoriesAsTheSystemDoes`(New), `TestLocateReadsAPathAsTheSystemDoes`(gitexec) |
| **M1** (medium) 복구 통합 test `TestBackupRestore`가 바르게 지워진 파일에서 실패한다 | **재현했다**(Docker 없이, git의 종료 code로): `git cat-file -e <commit>:<없는 path>`는 128로 끝난다. main의 `OK`는 그것을 `(false, nil)`로 보고 1차의 `OK`는 오류로 보았을 것이므로 `err != nil` → `t.Fatal("deletion lost")`. [r2_m1_git_exit_codes.txt](r2_m1_git_exit_codes.txt)에 여섯 형태의 종료 code와 main의 `OK`가 내는 답을 적었다(`<40-hex>` 없음 → 1, `<commit>:<없는 path>` → 128, `<없는 id>^{commit}` → 128, 빈 저장소의 `HEAD` → 128) | `gitexec.go`를 main과 같게 되돌렸다(`git diff dcb73fb -- internal/gitexec/gitexec.go`가 비어 있다). 1차의 `TestOKTellsNoFromNoRepository`는 지웠다(되돌린 의미를 고정한 test다; L2의 임시 directory 의존도 함께 사라졌다) |
| **M2** (medium) 상대 `--config-dir`로는 공개 `configrepo.Open`이 여전히 실패한다 | **재현했다, 보고 그대로.** 1차는 `open`(내부)에서 절대 경로로 만들어서, `Open`이 그 전에 하는 `prepareRoot`와 `findGitleaks`가 상대 이름으로 scanner의 파일을 만들고 gitleaks에 상대 이름을 넘겼다(gitleaks는 `cmd.Dir = ignoreDir`에서 돈다). 1차의 배치로 공개 `Open(ctx, "plain")`은 scanner self-test에서 `gitleaks did not finish (exit status 1)`로 실패한다: [r2_before_fix_configrepo_open_plain.txt](r2_before_fix_configrepo_open_plain.txt). link를 지난 작업 directory에서는 그보다 앞서 H1의 꼴로 실패한다(`stat <tmp>/…/store/scanner: no such file`: scanner directory는 OS가 읽는 곳에 만들어지고 self-test는 글자로 접은 곳을 본다): [r2_before_fix_configrepo_open.txt](r2_before_fix_configrepo_open.txt) | 정규화를 `Open`의 맨 앞으로 옮겼다(`prepareRoot`·`findGitleaks`·`open`이 모두 같은 절대 root를 본다). `open`의 1차 변경은 뺐다. test는 공개 `Open`을 실제 gitleaks로 지난다(이 package의 다른 test처럼 gitleaks가 없으면 실패한다): `TestTheStoreTakesARelativeDirectory`(link + `..`, 게시, 절대 이름으로 다시 열기, 글자로 접은 자리의 directory는 비어 있음), `TestTheStoreTakesAPlainRelativeDirectory`(평범한 상대 이름, 게시) |
| **L1** (low) 절대 경로가 CLI 오류 문구에 나올 수 있다 | 맞다. `OK`를 되돌려 `desk.theirs`는 다시 `lost` 문구를 내므로 L1이 든 `git cat-file … '<절대 경로>/repo.git'`는 사라졌다. 남는 것은 `os` 호출의 오류(`ReadDir`, `Stat` 등)에 들어가는 경로가 전에는 상대였고 지금은 절대라는 것이다. 어디로 가는지 확인했다: Worker의 log는 `errorClass`(`telemetry.Class`: 고정 code, 오류의 text를 쓰지 않는다. `class.go` 주석대로다)만 적고 `followConfig`(`internal/worker/config.go:194`)도 그렇다. Control Plane에 보내는 report는 `ReasonCode`(규칙 이름)뿐이다(`internal/worker/config.go:121`). 명령의 오류는 cobra가 사용자 자신의 터미널(stderr)에 찍고 끝난다(`cmd/worker/main.go:41`) | **결정: 그대로 둔다.** 사용자 자신의 터미널에 자기 directory의 절대 경로가 보이는 것은 받아들인다. PC를 떠나는 log·report·telemetry에는 가지 않는다. 새 가림 층은 만들지 않았다 |
| **L2** (low) `TestOKTellsNoFromNoRepository`가 host 임시 directory의 내용에 의존한다 | 주장이 맞다(`$TMPDIR/001`에 저장소가 있으면 git이 그것을 찾아 1로 끝난다). 재현은 하지 않았다 | test를 지웠다(결정 1). 새 `Locate` test는 상대 `GIT_DIR`을 git에 넘기지 않는다 |
| **L3** (low) README가 범위를 과장하고 실패 수를 잘못 셌다 | 보고의 각 항목을 1차 README와 출력에 대어 확인했다. 모두 맞다 | 아래 "1차 README의 정정"에 항목별로 적었다 |
| Antigravity 1: `repo.git`이 없거나 깨졌을 때 `config diff`·`resolve --theirs`가 안내 문구 대신 raw git 오류를 낸다 | 1차 출력 [before_fix_library_test_with_gitexec_change.txt](before_fix_library_test_with_gitexec_change.txt)가 바로 그 문구다. `openDesk`는 `repo.ensure`를 부르지 않는다는 지적도 맞다(1차 README가 틀렸다) | `OK`를 되돌려 사라졌다 |
| Antigravity 2 | = M1 | 되돌렸다 |
| Antigravity 3: `Syncer.ensureApplied`가 128에서 다시 받지 않고 실패한다 | code로 확인했다: `ensureApplied`는 `has`가 오류면 그대로 돌려준다(`sync.go:1049`). 1차의 `OK`로는 object가 깨진 저장소가 다시 받기 대신 `git.failed`로 끝났을 것이다. 돌려 보지는 않았다 | 되돌려 사라졌다 |
| Antigravity 4: `cat-file -e`에 revspec을 주면 "아니오"도 128이라 1차 `OK`의 계약이 지나치게 넓다 | [r2_m1_git_exit_codes.txt](r2_m1_git_exit_codes.txt)가 보인다 | 되돌렸다. 아래 "열린 후속" |

### 결정: 경로는 OS가 읽는 대로 절대 경로로 만든다 (`gitexec.Locate`)
- 고른 꼴: `internal/gitexec/path.go`의 `Locate(dir)`. 상대 경로면 `os.Getwd()`와 구분자로 **이어 붙이고**(`filepath.Join`은 `..`을 먼저 접으므로 쓰지 않는다) 마지막 요소를 뗀 **부모**를 `filepath.EvalSymlinks`로 푼다. 부모가 아직 없으면 있는 가장 긴 앞부분까지 풀고 나머지는 쓴 그대로 잇는다(없는 부분에는 link가 없다). **마지막 요소는 쓴 그대로** 둔다: directory 자체가 link인지는 호출자가 전처럼 판단한다(`realDir`은 적용 directory가 link면 거부한다). Windows의 drive 상대 경로(`C:foo`, `\foo`)는 `filepath.Abs`에 맡긴다. 새 의존성은 없다. 저장소에 선례가 있다: `internal/backup/backup.go:196-200`이 `EvalSymlinks(Dir(root))`에 `Base(root)`를 이어 같은 일을 한다.
- 버린 대안: 받은 경로와 `filepath.Abs`의 결과를 `os.Stat`·`os.SameFile`로 비교해 다르면 거부하는 것. lock 전에 막기는 하지만 (1) link를 지난 작업 directory에서 `../state`처럼 정당한 쓰임을 거부해 절대 경로를 치게 하고, (2) `New`가 directory를 만드는 경우(둘 다 아직 없을 때)에는 비교할 것이 없어 글자로 접은 자리에 만든다. 고른 꼴은 두 경우 모두 OS가 읽는 곳을 쓴다. 증명은 test로 했다(`TestLocateReadsAPathAsTheSystemDoes`: `../state`, `.`, `..`, `alias/../state`, 끝 구분자, link 자체, 없는 경로 넷, 빈 경로).
- 첫 판에서 찾은 것: `Locate`가 마지막 요소까지 풀었더니 기존 test 둘이 잡았다 — `TestNewRequiresItsDirectories`("a link was accepted as the directory to apply to")와 `internal/worker`의 `TestRunWithoutConfiguration/a_directory_that_is_a_link`. 적용 directory가 link면 거부하는 검사가 풀린 경로를 보아 통과시킨 것이다. 마지막 요소를 그대로 두는 것으로 고쳤고 둘 다 다시 통과한다([r2_after_fix_configsync.txt](r2_after_fix_configsync.txt), [r2_after_fix_worker_link.txt](r2_after_fix_worker_link.txt)). 그 실패 출력은 마지막 전체 실행이 같은 파일에 덮어써서 남아 있지 않다(이 문단이 기록이다).
- 지키는 것: 없는 directory는 명령에서 그대로 `ErrNoOwnScope`(`no record` 하위 test, H1 test의 앞부분), `ReadStatus`는 `nil, nil`. lock은 정규화 뒤, 어떤 쓰기보다 앞에 잡는다. link 검사(`realDir`, `os.OpenRoot`, 기록의 mark)는 그대로다. `GOOS=linux`·`GOOS=windows`로 `go vet ./...`가 통과한다(실행은 macOS에서만 했다).
- 1차에 `gitexec.go`에 더했던 `OK`의 변경은 되돌렸다. `gitexec` package에 **새 파일** `path.go`(`Locate`)를 더한 것은 기존 함수의 의미를 바꾸지 않는다: git을 다른 곳에서 돌리는 것이 이 package이므로 "git에 주는 경로를 절대 경로로 만드는" 함수가 여기 있다. `configsync`와 `configrepo` 둘이 같은 것을 쓴다.

### 바꾼 것 (main 대비, 2차 끝)
| 파일 | 변경 |
|---|---|
| `internal/gitexec/path.go` (새 파일) | `Locate` |
| `internal/gitexec/path_test.go` (새 파일) | 그 test |
| `internal/gitexec/gitexec.go` | **main과 같다** (1차의 `OK` 변경을 되돌렸다) |
| `internal/gitexec/relative_test.go` | 1차에 더했던 것을 지웠다 |
| `internal/worker/configsync/sync.go` `New` | `filepath.Abs` 둘을 `gitexec.Locate`로 (H1: 돌아가는 Worker도 같은 directory를 말해야 한다) |
| `internal/worker/configsync/manage.go` `openDesk` | 들어온 `stateDir`을 `gitexec.Locate`로 절대 경로로 만든다. 오류 문구는 `New`와 같다 |
| `internal/worker/configsync/status.go` `ReadStatus` | 같은 정규화 |
| `internal/configrepo/store.go` `Open` | 맨 앞에서 root를 `gitexec.Locate`로 절대 경로로 만든다(`prepareRoot`·`findGitleaks`·`open`이 다 그것을 본다). 1차에 `open`에 넣었던 `Abs`는 뺐다 |
| `internal/worker/configsync/relative_test.go` | 1차 test + `conflictAt`, `TestARelativeDirectoryIsReadAsTheSystemReadsIt`, `TestTheWorkerReadsItsDirectoriesAsTheSystemDoes` |
| `internal/configrepo/relative_test.go` | 공개 `Open`과 실제 gitleaks를 지나는 test 둘로 다시 썼다 |

`cmd/worker/main.go`, `.github/`, `Makefile`, `scripts/`, `db/`, `policies/`, `prompts/`, `AGENTS.md`, `CLAUDE.md`, `context/ACTIVE_TASKS.yaml`, `context/HANDOFF.md`, `context/PROJECT_STATUS.md`는 건드리지 않았다.

### 2차에 실행한 명령과 결과
저장소 root에서 `go`를 직접 돌렸다(mise 없음). 빈 출력으로 끝난 명령의 파일에는 명령과 exit code를 적어 두었다.

| # | 명령 | 상태 | exit | 출력 |
|---|---|---|---|---|
| 1 | `go test -count=1 -run TestARelativeDirectoryIsReadAsTheSystemReadsIt ./internal/worker/configsync/` | 1차 code(`Abs`) 그대로 | 1 | [r2_before_fix_h1_configsync.txt](r2_before_fix_h1_configsync.txt) |
| 2 | `go test -count=1 -run TestTheWorkerReadsItsDirectoriesAsTheSystemDoes ./internal/worker/configsync/` | `New`만 main의 `Abs`로 임시로 되돌리고 | 1 | [r2_before_fix_new_configsync.txt](r2_before_fix_new_configsync.txt) |
| 3 | `go test -count=1 -run TestTheStoreTakesARelativeDirectory ./internal/configrepo/` | 1차 code(`open`의 `Abs`) 그대로, 실제 gitleaks | 1 | [r2_before_fix_configrepo_open.txt](r2_before_fix_configrepo_open.txt) |
| 4 | `go test -count=1 -run TestTheStoreTakesAPlainRelativeDirectory ./internal/configrepo/` | `Locate`를 1차의 자리(`open`)에 임시로 두고 | 1 | [r2_before_fix_configrepo_open_plain.txt](r2_before_fix_configrepo_open_plain.txt): M2 그대로 |
| 5 | `go test -count=1 -v -run TestScratchM1 ./internal/gitexec/` (임시 test, 실행 뒤 지움) | main의 `OK` | 0 | [r2_m1_git_exit_codes.txt](r2_m1_git_exit_codes.txt) |
| 6 | `go test -count=1 -v -run TestLocateReadsAPathAsTheSystemDoes ./internal/gitexec/` | 고친 뒤 | 0 | [r2_after_fix_gitexec_locate.txt](r2_after_fix_gitexec_locate.txt) |
| 7 | `go test -count=1 -v -run 'TestNewRequiresItsDirectories\|TestTheCommandsTakeARelativeStateDirectory\|TestARelativeDirectoryIsReadAsTheSystemReadsIt\|TestTheWorkerReadsItsDirectoriesAsTheSystemDoes' ./internal/worker/configsync/` | 고친 뒤 | 0 | [r2_after_fix_configsync.txt](r2_after_fix_configsync.txt) |
| 8 | `go test -count=1 -run TestRunWithoutConfiguration ./internal/worker/` | 고친 뒤 | 0 | [r2_after_fix_worker_link.txt](r2_after_fix_worker_link.txt) |
| 9 | `go test -count=1 -v -run 'TestTheStoreTakesARelativeDirectory\|TestTheStoreTakesAPlainRelativeDirectory' ./internal/configrepo/` | 고친 뒤, 실제 gitleaks | 0 | [r2_after_fix_configrepo_open.txt](r2_after_fix_configrepo_open.txt) |
| 10 | `go build ./...` | 고친 뒤 | 0 | [r2_go_build.txt](r2_go_build.txt) |
| 11 | `go vet ./...` | 고친 뒤 | 0 | [r2_go_vet.txt](r2_go_vet.txt) |
| 12 | `GOOS=linux go vet ./...` | 고친 뒤 | 0 | [r2_go_vet_linux.txt](r2_go_vet_linux.txt) |
| 13 | `GOOS=windows go vet ./...` | 고친 뒤 | 0 | [r2_go_vet_windows.txt](r2_go_vet_windows.txt) |
| 14 | `gofmt -l internal cmd` | 고친 뒤 | 0 | [r2_gofmt.txt](r2_gofmt.txt) |
| 15 | `go test -count=1 ./internal/gitexec/... ./internal/worker/... ./internal/configrepo/... ./internal/backup/... ./cmd/...` | 고친 뒤, 실제 gitleaks | 0 | [r2_go_test.txt](r2_go_test.txt): 7개 package 모두 ok(`configrepo`의 gitleaks test와 `TestStagingIsBounded` 포함) |
| 16 | `git diff dcb73fb -- internal/gitexec/gitexec.go` | | 0, 빈 출력 | `gitexec.go`는 main과 같다 |

같은 명령의 중간 실행(첫 `Locate`, 마지막 요소까지 풀던 것)은 15번이 `internal/worker`와 `configsync`에서 실패했다(위 "첫 판에서 찾은 것"). 그 뒤 15번을 다시 돌린 것이 위 결과다.

### 고치지 않으면 실패하는 test (2차)
- `TestARelativeDirectoryIsReadAsTheSystemReadsIt`(1번: 1차 code에서 실패), `TestTheWorkerReadsItsDirectoriesAsTheSystemDoes`(2번: main의 `New`에서 실패), `TestTheStoreTakesARelativeDirectory`(3번), `TestTheStoreTakesAPlainRelativeDirectory`(4번: 1차의 자리에서 실패), 1차의 `TestTheCommandsTakeARelativeStateDirectory`의 세 하위 test(1차 증거 그대로). `TestLocateReadsAPathAsTheSystemDoes`는 새 함수의 test라 "고치기 전"이 없다.

### 2차 변경이 영향을 줄 수 있는 통합 test (Docker, orchestrator가 돌린다)
- `internal/configrepo/restore_integration_test.go` `TestBackupRestore`: `Open`(정규화 자리가 바뀌었다)과 `git.ok`의 `<commit>:<path>` 단언(`OK`를 되돌려 main과 같다. M1이 낸 실패가 사라져야 한다).
- `internal/configrepo/service_integration_test.go`(`setup`의 `Open`), `worker_integration_test.go`·`rollback_integration_test.go`(`git.OK`: main과 같다), `revision_files_integration_test.go`·`events_integration_test.go`(store를 연다).
- `internal/gatesmoke/harness_integration_test.go`·`smoke_integration_test.go`: 가상 Worker 둘이 `configsync.New`와 `config` 명령을 절대 경로로 쓴다(macOS에서 `EvalSymlinks(t.TempDir())`를 쓰는 곳이다: `Locate`는 부모만 풀므로 결과는 같은 directory다).
- `internal/worker`의 통합 test(`followConfig` → `New`), `cmd/controlplane/audit_integration_test.go`(serve의 `--config-dir`을 쓰면).

### 열린 후속 (한 것이 아니다): `Git.OK`가 "아니오"와 "물을 수 없었다"를 구분하는 것
1차에 `OK`가 종료 code 1만 "아니오"로 보게 바꿨다가 되돌렸다. 이유: 보고된 결함은 directory가 맞으면 고쳐지고, 공유 helper의 의미를 모든 호출자에 대해 바꾸는 것이며, `cat-file -e`에 revspec(`<commit>:<path>`, `<id>^{commit}`, `HEAD`)을 주면 "아니오"도 128이라서 `TestBackupRestore`의 삭제 단언이 깨졌고(M1), `Syncer.ensureApplied`가 object가 깨진 저장소를 다시 받는 대신 실패하게 된다(Antigravity 3). 그래도 환경의 고장(저장소 없음)이 "revision이 없다"는 판단으로 둔갑하는 것은 그대로 남아 있다: 상대 경로의 결함은 이제 directory 쪽에서 막지만, 같은 종류의 다른 고장은 여전히 `lost` 문구가 된다. 제안은 이렇다.
- `repo.has`(Worker, 제품 code의 유일한 호출자)만 바꾼다: `cat-file -e <40-hex>`에 한해 1은 "없다", 128은 오류로 본다. 또는 `OK`에 "1만 아니오" 변형을 따로 두고 호출자가 고른다. 공용 `OK`의 의미는 두거나, 바꾼다면 아래 표의 호출자를 모두 고친 뒤 통합 test(`TestBackupRestore`)까지 돌린다.
- 호출자 표(Codex CLI의 조사를 이 세션이 `r2_m1_git_exit_codes.txt`의 종료 code로 확인한 것. 모두 `git cat-file -e`다; 제품 code의 Control Plane 호출자는 없다):

| 호출자 | 인자 | "아니오"의 종료 code | 128이 나는 경우 |
|---|---|---|---|
| `internal/worker/configsync/repo.go:70` `repo.has` ← `manage.go` `desk.theirs` | 기록의 commit id(40-hex) | 1 | 저장소 없음·깨짐(명령은 `repo.ensure`를 부르지 않는다), id가 40-hex가 아님 |
| 같은 `repo.has` ← `sync.go:1049` `Syncer.ensureApplied` | 기록의 commit id | 1 | `ensure`가 `HEAD`만 보므로 `objects/`가 없거나 object가 깨진 경우 |
| `internal/configrepo/git.go:110` `git.ok` | 넘겨받은 그대로 | | test에서만 쓴다 |
| `internal/configrepo/helpers_test.go:245` `inRepo` | 40-hex | 1 | |
| `internal/configrepo/store_test.go:494, 497` | 40-hex (quarantine view) | 1 | 오류를 버린다(`ok, _ :=`) |
| `internal/configrepo/worker_integration_test.go:116` `unpack` | 40-hex와 `<commit>:<path>` | 1 / **128** | 없는 path |
| `internal/configrepo/worker_integration_test.go:225` | `<id>^{commit}` | **128** | 없는 object |
| `internal/configrepo/restore_integration_test.go:871` | `<commit>:claude/settings.json` | **128** (지워진 파일) | M1 |

## 1차 README의 정정 (L3)
1차에 적은 문장 가운데 리뷰가 틀렸거나 근거가 없다고 한 것을 바로잡는다. 1차의 출력 파일은 그대로 두었다.
- "`configrepo`의 `ok`는 test 셋뿐이고 모두 올바른 id로 묻는다" → 틀렸다. `restore_integration_test.go:871`은 `<commit>:<path>`로, `worker_integration_test.go:225`는 `<id>^{commit}`으로 묻고, 둘 다 "아니오"가 128이다(위 표).
- "`configsync`의 두 호출자는 `repo.ensure`가 저장소를 먼저 만든 뒤 묻는다" → `ensureApplied`만 그렇다(`sync.go:406-409`의 `follow`가 `ensure`를 부른다). `desk.theirs`(명령)는 `ensure` 없이 저장소를 연다.
- "상대 `--config-dir`로 띄운 Control Plane은 … `open`에서 `Abs`로 고쳤다" → 1차의 고침은 공개 `Open`을 고치지 못했다(M2). 2차에서 `Open`으로 옮기고 공개 입구를 실제 gitleaks로 test했다.
- "첫 저장소를 만드는 `git symbolic-ref`부터 실패하고" → 근거 없는 추정이었다. 저장한 출력은 `bundle.invalid`만 보여 주고 어느 git 호출이 실패했는지는 밝히지 않는다. 지금도 밝히지 않았다.
- "`TestStagingIsBounded` … 나머지 실패 9개는 모두 gitleaks" → [go_test_configrepo.txt](go_test_configrepo.txt)의 최상위 실패는 **9개**이고 그중 `TestStagingIsBounded` 1개, gitleaks 부재 **8개**다. `TestStagingIsBounded`는 그 뒤 main(`dcb73fb`, #40)이 고쳤고 2차의 15번에서 통과한다.
- 빈 출력 파일(`go_build.txt`, `go_vet.txt`, `gofmt.txt`)은 exit code를 담지 않았다. 2차 파일(`r2_*`)에는 명령과 exit code를 적었다.
- "계정 이름이 없다" → 이 PC의 계정 이름은 없지만 Go module 경로의 공개 저장소 소유자 이름은 있다. 위 머리말에 그렇게 고쳐 적었다.
- 1차의 "결정: `gitexec.OK`가 128을 '없다'로 보고하지 않게 했다"는 2차에서 되돌렸다. 그 절의 내용은 위 "열린 후속"으로 옮겼다.

## 1차 기록 (2026-12-22, commit `12d21aa`. 2차에서 바뀐 것은 위에 적었다)
### 1차에 바꾼 것
`manage.go` `openDesk`와 `status.go` `ReadStatus`에 `filepath.Abs`, `gitexec.go` `OK`가 종료 code 1만 "아니오"로, `configrepo/store.go` `open`에 `filepath.Abs`. test 셋(`configsync/relative_test.go`, `gitexec/relative_test.go`, `configrepo/relative_test.go`).

### 1차에 실행한 명령과 결과
| # | 명령 | 상태 | exit | 출력 |
|---|---|---|---|---|
| 1 | `go test -count=1 -run TestTheCommandsTakeARelativeStateDirectory ./internal/worker/configsync/` | **고치기 전**(main의 code, 새 test만 둠) | 1 | [before_fix_library_test.txt](before_fix_library_test.txt): `diff`·`resolve --theirs`가 보고된 그 문구로, `diff of a file the scope removed`가 "git printed no difference"로 실패. `resolve --mine`·`status`·`add`·`no record`는 통과(git을 부르지 않는다) |
| 2 | 같은 명령 | `gitexec.OK`만 고치고 `openDesk`는 전 그대로 | 1 | [before_fix_library_test_with_gitexec_change.txt](before_fix_library_test_with_gitexec_change.txt): 같은 셋이 실패하되 git의 말(`not a git repository: '<상대 경로>/repo.git'`)이 드러난다 |
| 3 | 같은 명령 | 1차의 고침 뒤 | 0 | [after_fix_library_test.txt](after_fix_library_test.txt) |
| 4 | `go test -count=1 -run TestOKTellsNoFromNoRepository ./internal/gitexec/` | `OK` 수정을 임시로 되돌리고 | 1 | [before_fix_gitexec_test.txt](before_fix_gitexec_test.txt) (test는 2차에 지웠다) |
| 5 | `go test -count=1 -run TestTheStoreTakesARelativeDirectory ./internal/configrepo/` | `open`의 `Abs`를 임시로 되돌리고(가짜 scanner) | 1 | [before_fix_configrepo_test.txt](before_fix_configrepo_test.txt): `Receive: … bundle.invalid` |
| 6 | 같은 명령 | 1차의 고침 뒤 | 0 | [after_fix_configrepo_test.txt](after_fix_configrepo_test.txt) |
| 7 | `go build ./...`, `go vet ./...`, `gofmt -l internal cmd` | | 0, 0, 0 | [go_build.txt](go_build.txt), [go_vet.txt](go_vet.txt), [gofmt.txt](gofmt.txt) (빈 출력, exit code는 적지 않았다) |
| 8 | `go test -count=1 ./internal/worker/... ./internal/gitexec/... ./cmd/worker/...` | | 0 | [go_test_worker_gitexec_cmdworker.txt](go_test_worker_gitexec_cmdworker.txt) |
| 9 | `go test -count=1 -v -run '…' ./internal/worker/configsync/ ./internal/gitexec/ ./internal/configrepo/` | 1차의 새 test 전부 | 0 | [after_fix_new_tests_verbose.txt](after_fix_new_tests_verbose.txt) |
| 10 | `go test -count=1 ./internal/configrepo/...` | gitleaks 없음 | 1 | [go_test_configrepo.txt](go_test_configrepo.txt): 최상위 실패 9개 = `TestStagingIsBounded` 1 + gitleaks 부재 8 |
| 11 | `go test -count=1 ./internal/backup/... ./internal/configspec/... ./cmd/controlplane/...` | | 0 | [go_test_backup_configspec_controlplane.txt](go_test_backup_configspec_controlplane.txt) |

## 하지 않은 것
- **독립 검증.** 2차의 모든 검증도 구현한 세션이 했다. 2차 reviewer의 판정은 이 기록 뒤에 온다.
- **작업 tree 밖의 scratch copy.** 이 세션의 sandbox가 clone 밖(`$TMPDIR`, `/tmp`)에 쓰는 것을 허락하지 않아, 재현은 clone 안에서 고치기 전 code와 임시로 되돌린 줄로 했다(위 표의 "상태" 열). 되돌린 줄은 모두 다시 적용했고 15번이 그 상태에서 돌았다.
- **Docker 통합 test**(`TestBackupRestore` 포함)는 이 세션이 닿지 못한다. orchestrator가 돌린다(위 "영향을 줄 수 있는 통합 test").
- **실제 두 Mac에서의 재실행.** 고친 binary로 gate smoke를 다시 돌리지 않았다.
- **`cmd/worker`를 지나는 test.** 1차와 같은 이유다: 명령 수준에서 충돌 상태를 만들려면 서명된 revision을 내는 가짜 Control Plane이 필요하고 그것은 `configsync`의 내부 test 도우미에만 있다. 명령은 `--state-dir`의 값을 그대로 library에 넘긴다(`cmd/worker/config.go`).
- `config history`·`rollback`은 state directory에서 등록 정보만 `os` 호출로 읽고 Control Plane에 묻는다: git을 부르지 않는다. 상대 경로 test는 더하지 않았다(`history`가 쓰는 `ReadStatus`는 덮인다).
- Linux·Windows에서의 실행(`go vet`만), 다른 git 버전, Windows의 drive 상대 경로(`C:foo`, `\foo`: `filepath.Abs`에 맡겼고 test는 없다), 이 PC의 git·gitleaks 버전 기록.
- L2는 재현하지 않았다(test를 지웠다). Antigravity 3은 code로만 확인했다.
