# P1-003D 증거

- Task: P1-003D 상대 경로 `--state-dir`로 실행한 `aeos-worker config diff`·`config resolve --theirs`의 결함 수정 · 날짜: 1차 2026-12-22, 2차 2026-12-22, 3차 2026-12-22, 4차 2026-12-22, 5차 2026-12-22
- 환경: macOS arm64(APFS), Go 1.27.5, 시스템의 git(버전은 적지 못했다: 이 세션에서 `git --version` 실행이 승인되지 않았다). 1차에는 gitleaks와 mise가 PATH에 없었고, 2차부터는 gitleaks가 PATH에 있다(mise는 없다). Linux·Windows는 `GOOS`를 바꾼 `go vet`만 했다.
- 역할 분담: 결함은 P1 gate smoke를 실제 Mac 둘로 처음 돌리면서 둘째 Mac에서 드러났다. 원인 분석과 재현 단위 test의 초안은 다른 provider(Antigravity CLI)가 냈고, 이 세션(Claude Code, 둘째 Mac)이 code로 검증한 뒤 구현했다. 1차 구현(PR #43, commit `12d21aa`)은 독립 리뷰(Codex CLI: FAIL, H1·M1·M2·L1–L3)와 Antigravity CLI의 추가 점검을 받았고 CI의 통합 job이 실패했다. 2차 구현(commit `be8c85e`)은 독립 리뷰 둘을 받았다: 새 문맥의 Claude Code reviewer는 PASS(low 넷: 아래 "2차에 있었던 일"), Codex CLI는 FAIL(H2·H3·M3·M4·M5·L4·L5). 3차(commit `e1d05c9`)는 Codex의 지적을 재현해 확인하고 2차의 방법(`gitexec.Locate`)을 거둔 것이다. 3차의 리뷰: Claude Code reviewer(1·2차를 본 같은 reviewer 문맥, 작성자의 문맥은 받지 않음)는 FAIL(medium 하나 M1, low 넷 L1–L4); Codex CLI의 실행은 보고 없이 끝났다(판정이 아니다). 4차는 그 M1을 재현해 닫고 L1–L4를 처리한 것이다. 4차(commit `d517031`)의 리뷰: Claude Code reviewer(같은 reviewer 문맥)는 PASS(low 하나: 이 README의 철자 표 두 칸과 `EvalSymlinks` 문장), Codex CLI는 FAIL(M6·L6·L7). 5차는 그 M6를 시간에 기대지 않고 재현해 닫고 L6·L7과 Claude의 low를 처리한 것이다(아래 "5차"). 구현한 세션이 한 검증은 **독립 검증이 아니다.**
- 이 directory의 출력에는 host 이름, 장비를 가리키는 IP(loopback `127.0.0.1`은 `r5_integration_second_mac.txt`의 첫 줄에 있다), 홈 directory 경로, 이 PC의 계정 이름이 없다. test의 임시 directory 경로가 찍힌 줄은 `<tmp>/…`로 바꿨다(3차·4차·5차 출력에는 그런 줄이 없다). Go module 경로(`github.com/heracles-jo/…`)는 공개 저장소의 소유자 이름이라 그대로 있다. 이 branch에 먼저 push된 commit 다섯(`12d21aa`…`9d7bb02`)의 author e-mail에는 이 PC의 계정 이름과 host 이름이 들어 있다(2차 Claude reviewer의 low-4): push된 commit의 author는 force push 없이는 바꿀 수 없고 force push는 금지된 작업이라 그대로 둔다. 그 뒤의 commit(`e1d05c9`부터)은 GitHub 계정의 noreply 주소를 쓴다. squash merge면 main에는 남지 않는다.

## 결함
`aeos-worker config diff <file> --state-dir <상대 경로>`가 적용된 revision을 읽어야 할 때(충돌이 열려 있을 때가 그렇다) 다음으로 실패했다. revision은 그 PC의 저장소에 온전히 있었다.

```
configsync: the applied revision is not on this PC whole; run the Worker while it is connected, then try again
```

`config resolve --theirs`도 같은 길을 지나 같은 말로 실패했다. 절대 경로 `--state-dir`로는 둘 다 된다. 충돌이 없을 때의 `diff`(`No difference.`), `config status`, `config resolve --mine`은 상대 경로로도 되었다: 이들은 git을 부르지 않는다.

## 원인 (code로 확인한 것)
Antigravity CLI의 분석은 "`configsync.openDesk`가 state directory를 받은 그대로 쓰고, `gitexec`는 git을 `cmd.Dir = os.TempDir()`에서 돌리므로 상대 `GIT_DIR`이 아무 데도 가리키지 않아 git이 128로 끝나고, `gitexec.Git.OK`가 그것을 '그 object가 없다'로 보고한다"였다. code로 확인한 것:

1. `cmd/worker/config.go`는 `--state-dir`의 값을 `configsync.Diff`·`Resolve`·`Add`·`ReadStatus`에 그대로 넘긴다. `worker run`은 `configsync.New`를 지나는데, `New`는 `StateDir`과 `SyncDir`을 `filepath.Abs`로 절대 경로로 만든다(`internal/worker/configsync/sync.go`). 명령의 입구인 `openDesk`(`manage.go`)와 `ReadStatus`(`status.go`)는 그러지 않았다.
2. `openDesk`가 만드는 `desk.dir`과 `repo.dir`(`<state>/config/<scope>/repo.git`)이 상대 경로로 남는다. Go의 `os` 호출은 process의 작업 directory 기준이어서 다 되지만, `repo.view()`(`repo.go:47`)가 그 경로를 `GIT_DIR`로 git에 넘기고, `gitexec.Git.Command`는 `cmd.Dir = os.TempDir()`로 git을 돌린다(`internal/gitexec/gitexec.go:115`). git은 임시 directory 아래에서 저장소를 찾다가 `fatal: not a git repository`로 128에 끝난다.
3. `Git.OK`는 git이 0이 아닌 code로 끝난 모든 경우를 `(false, nil)`로 돌려준다(main의 code 그대로다). `desk.theirs`(`manage.go`)는 `repo.has`의 false를 "적용된 revision이 이 PC에 없다"로 말했다.
4. `Diff`는 `theirs`를 지나지 않는 경우(scope가 파일을 지웠을 때)에도 두 사본을 `<state>/config/<scope>/outgoing/{scope,here}`에 써서 `git diff --no-index`에 상대 경로로 넘겼다(`manage.go`): 같은 이유로 git이 다른 곳을 보고, "git printed no difference for two files that differ"로 실패했다.

직접 보인 것: [before_fix_library_test_with_gitexec_change.txt](before_fix_library_test_with_gitexec_change.txt)(1차, `gitexec.OK`만 고친 상태)에 git의 말 그대로 `fatal: not a git repository: '002/config/<scope>/repo.git'`(상대 경로)가 드러난다. 같은 결함이 Control Plane의 `configrepo.Open`에도 있다(상대 `--config-dir`: scanner의 파일을 상대 이름으로 만들고 gitleaks에 상대 이름을 넘긴다. gitleaks는 `cmd.Dir = ignoreDir`에서 돈다. 2차 M2).

## 5차 뒤: 리뷰의 판정과 전달 (orchestrator가 merge 뒤 P1-GATE의 기록 PR에서 더했다)
- 5차 독립 리뷰(`33dc83f`: `c075c71`과 기록 commit): 새 문맥의 Claude Code(claude-opus-5-5) **PASS**(결함 없음), Codex CLI **PASS**(M6·L7 닫힘, L6 일부 열림, 새 low L8). 두 reviewer 모두 high risk 목록에 걸리지 않는다고 보았다. 1–4차는 통과가 아니었다(아래 절들과 PR #43의 표).
- 열린 low(고치지 않았다): L6의 두 문장(접은 directory가 없을 때의 실제 오류 문구는 `could not be read as its text folds: no such file or directory`다; "main은 상대 저장소를 열지 못한다"는 너무 넓다: `../../../store`처럼 scanner의 작업 directory에서도 같은 곳을 가리키는 철자는 main에서도 열렸다), L8(`errRootAppeared`: 첫 확인이 "없음"이 아닌 일시적 오류로 실패하고 다음 확인이 통과해도 "directory가 생겼다"고 말한다: 거절은 맞고 진단의 말이 부정확하다).
- 두 번째 Mac의 전체 통합 test(`c075c71`, orchestrator가 돌렸다): exit 0, package 23 ok([r5_integration_second_mac.txt](r5_integration_second_mac.txt)). `33dc83f`의 CI run 51053158103 성공(job 다섯).
- merge: PR #43, main `9bac5d1`(squash, tree가 `33dc83f`와 같다). merge 뒤 main의 CI run 51054575465 성공(Linux job 넷 성공, macOS job은 main에서 돌지 않는다: skipped).
- 고친 binary로의 실제 두 Mac 재실행(상대 경로 `--state-dir`): a–e PASS, 충돌 중 `config diff` exit 0([실행 2](../P1-GATE/two_mac_run_2/two_mac_run_2.md)). 아래 "하지 않은 것"의 그 항목은 구현 세션이 쓴 때의 말이다.

## 5차: 4차 리뷰의 M6·L6·L7과 Claude의 low를 닫은 것 (지금의 상태는 3차 + 4차 + 이 절)
4차(commit `d517031`)의 리뷰: 새 문맥의 Claude Code reviewer(1–3차를 본 같은 reviewer 문맥)는 PASS(low 하나: 철자 표의 두 칸과 `EvalSymlinks` 문장), Codex CLI는 FAIL(M6·L6·L7). reviewer의 보고는 주장으로 받아 code를 읽고 test로 재현한 뒤 고쳤다. `internal/gitexec`와 `configsync/sync.go`는 그대로 main과 같다([r5_git_diff_stat_gitexec_sync.txt](r5_git_diff_stat_gitexec_sync.txt)).

### M6: 첫 `Stat`이 실패하면 비교 없는 경로가 `prepareRoot`에 닿을 수 있었다 (medium)
- **확인했다.** 4차의 `absRoot`는 쓴 그대로의 첫 `os.Stat`이 **어떤 이유로든** 실패하면 root를 받은 그대로 `(root, nil)`로 돌려주었고, `Open`은 `findGit`·`checkVersion`을 거쳐 `prepareRoot`에서 `keyfile.CheckDir`로 다시 보았다. 그 사이에 directory가 생기면 세 비교를 하나도 지나지 않은 상대 경로가 directory 생성(`repos`·`staging`·`scanner`)과 scanner 설정에 닿는다. reviewer는 1ms 뒤에 directory를 만드는 방식으로 5/5 재현했다. 이 세션은 시간에 기대지 않고 재현했다: `store.go`에 비공개 package 변수 `statRoot = os.Stat`(첫 `Stat`만 이것으로 읽는다)을 두고, test가 그 자리에 "첫 호출에서 `ENOENT`를 확인한 뒤 그 directory를 만들고 `ENOENT`를 돌려주는" 함수를 넣는다. 배치는 reviewer 그대로: `base/link -> base/real/child`, `base/store`에 `InitKeys`, `base/real/store` 없음, base에서 `link/../store`(쓴 그대로 = `real/store`, 없음; 접으면 `base/store`). 4차의 logic에 seam만 더한 상태에서 `TestTheStoreStopsWhenTheDirectoryAppearsWhileOpening`이 "the folded directory holds: keys repos scanner staging"으로 실패한다([r5_before_fix_configrepo.txt](r5_before_fix_configrepo.txt)): `Open`은 접은 `base/store`에 directory를 만들고(scanner self-test에서 실패) 그 사이에 생긴 `base/real/store`는 비어 있다.
- **고친 것**(`store.go`): 첫 `Stat`의 실패는 **최종**이다. 그 자리에서 main의 `prepareRoot`가 쓰는 같은 검사 `keyfile.CheckDir(root)`를 쓴 그대로의 경로로 부른다. 실패하면 그 오류를 그대로 돌려준다: main이 그 root에 내던 바로 그 문구다("the directory … does not exist", "read directory: …", not a directory, 남이 쓸 수 있는 권한). 그 검사가 뜻밖에 통과하면(그 사이에 directory가 생겼다) `errRootAppeared`("configrepo: the store's directory appeared while it was being opened; try again")로 거부한다. 어느 쪽도 아무것도 만들지 않는다. main과의 차이는 없는 root에 대해 `findGit`·`checkVersion`이 먼저 돌지 않는 순서뿐이다(문구는 같다). 둘째·셋째 `Stat`의 실패와 불일치도 모두 거부이므로(L7), `absRoot`가 절대 경로를 돌려주지 않은 길로 `prepareRoot`·`findGitleaks`·`open`에 닿는 경로는 없다: `Open`은 `absRoot`의 오류를 그대로 돌려준다.
- **`absStateDir`도 같은 꼴인지 보았다**: 이미 최종이었다. 첫 `Stat`이 `ErrNotExist`면 `errNoStateDir`, 다른 실패면 그 오류를 돌려주고, 경로를 그대로 돌려주는 가지가 없다. 호출자 둘(`openDesk`: `errNoStateDir` → `ErrNoOwnScope`, 다른 오류는 그대로; `ReadStatus`: `errNoStateDir` → `nil, nil`, 다른 오류는 그대로)도 비교되지 않은 경로로 이어 가지 않는다. 그 부분은 바꾸지 않았다(L7의 분리만 더했다).
- **seam이 제품 code에서 닿는가**: 닿지 않는다. `statRoot`는 `internal/configrepo`의 export되지 않은 package 변수라 다른 package는 이름을 볼 수 없고, 이 package 안에서 대입하는 곳은 `relative_test.go`뿐이다(`grep statRoot`: `store.go`의 선언과 호출 한 곳, test의 대입과 `t.Cleanup`의 복원). 제품 code의 값은 언제나 `os.Stat`이다. 같은 꼴의 seam이 이미 `internal/worker`에 있다(`readStateFile`). 이 package의 test는 `t.Parallel`을 쓰지 않는다.
- **회귀 test**: `TestTheStoreStopsWhenTheDirectoryAppearsWhileOpening` — `LoadSigner("link/../store")`는 접은 store의 key를 주고(main과 같다), `Open`은 오류여야 하며, seam은 꼭 한 번 불려야 하고, 접은 store에는 `keys`만, 쓴 그대로의 store(그 사이에 생긴 것)에는 아무것도 없어야 한다. 시간에 기대지 않는다. 4차의 code에서 실패한다(위). 고친 뒤의 답은 `errRootAppeared`다([r5_after_fix_configrepo.txt](r5_after_fix_configrepo.txt)).

### L7: 둘째·셋째 `Stat`의 실패가 "link가 있다"로 보고되었다 (low)
- **확인했다.** 4차의 두 helper는 `if folded, err := os.Stat(abs); err != nil || !os.SameFile(given, folded)`로 "읽지 못했다"와 "다른 directory다"를 한 오류(`errOtherReading`: "a link is on the way; give it as an absolute path")로 합쳤다. reviewer의 배치(`base/link -> real/child`, directory `real/file/store`, 일반 파일 `base/file`, `Open("link/../file/store")`: 쓴 그대로는 directory, 접은 `base/file/store`는 `ENOTDIR`)와 거울 배치(`base/link`에서 `../link2/../file2/store`: Clean한 `../file2/store`가 물리 `real/file2` 파일을 지난다)를 두 package의 test로 두고 4차 code로 돌리면 둘 다 `errOtherReading`의 문구가 나온다([r5_before_fix_configrepo.txt](r5_before_fix_configrepo.txt), [r5_before_fix_configsync.txt](r5_before_fix_configsync.txt)).
- **고친 것**(두 helper 같은 꼴): 비교마다 `Stat`의 실패와 `SameFile`의 불일치를 나눴다. `errOtherReading`은 **두 읽기가 모두 성공하고 `SameFile`이 아니오라고 했을 때만** 쓴다. 둘째·셋째 `Stat`이 실패하면 `unreadable(how, err)`: "configsync: the state directory could not be read as its text folds: not a directory", "… as its text is cleaned: …"; `configrepo`도 같은 꼴("configrepo: the store's directory could not be read …"). 첫 `Stat`의 실패는 그대로다(`configsync`: `ErrNotExist`는 `errNoStateDir`, 그 밖은 쓴 그대로의 `*PathError`를 감싼 오류; `configrepo`: M6의 `CheckDir`).
- **결정: 원인은 감싸되 경로는 찍지 않는다.** `*fs.PathError`면 그 `.Err`(errno: `not a directory`, `too many levels of symbolic links`, `file name too long`, `permission denied`)만 `%w`로 감싸고, 어느 읽기에서 실패했는지("as its text folds" / "as its text is cleaned")를 문구가 말한다. 이유: (1) 그 경로는 사용자가 친 글자가 아니라 helper가 만든 접은/Clean한 꼴이라 보여 주면 오히려 헷갈리고, 작업 directory의 절대 경로를 담는다. (2) 2차 L1의 결정은 "받아들인 뒤의 `os` 오류에 절대 경로가 들어가는 것은 사용자 자신의 stderr에만 가므로 둔다"였지 guard의 거부 문구에 경로를 넣기로 한 것이 아니다: guard의 sentinel 둘(`errOtherReading`·`errNoStateDir`)은 경로를 담지 않고, 새 거부도 같은 편에 선다. (3) `errors.Is(err, syscall.ENOTDIR)` 같은 원인 검사는 그대로 된다(test가 그렇게 확인한다). 반대로 첫 `Stat`의 실패(`configsync`)는 쓴 그대로의 경로를 담은 `*PathError`를 그대로 감싼다: 그것은 사용자가 친 글자이고, main의 `Join` 읽기와 `CheckDir`가 내던 것과 같은 모양이다.
- **test**: `TestTheStoreTellsAnUnreadablePathFromAnotherDirectory`(configrepo: 두 배치; `absRoot`의 오류가 `errOtherReading`이 아니고 `ENOTDIR`을 감싸며 문구에 base의 경로도 친 글자도 없다; `Open`도 같은 오류; store directory는 비어 있다), `TestARelativeStateDirectoryThatCannotBeReadTheOtherWay`(configsync: 같은 두 배치로 `absStateDir`·`ReadStatus`·`Add`). 둘 다 4차 code에서 실패한다.

### L6와 Claude의 low: README·test 주석의 정정
확인한 뒤 고친 것(이 문서 안의 해당 자리에 반영했다):
1. 철자 표의 `alias/../state`, L만 → 4차 README는 "거부"라 적었으나 실제는 **기록 없음**(쓴 그대로의 P가 없어 `errNoStateDir`). main은 L을 읽었다. 고쳤다.
2. `../link2/../state`, P만 → 표에 없었다. main은 P를 읽었고(git 없는 명령은 됐다) 지금은 기록 없음(3차도 같다). 행을 더했다.
3. "`EvalSymlinks`는 없으며" → 틀렸다. `internal/configrepo/scan.go:181,188`의 `located`가 gitleaks가 보고한 파일을 scan directory 기준 이름으로 바꾸는 데 쓰고, `scan.go:70`은 gitleaks 실행 파일의 경로에 `filepath.Abs`를 쓴다. 둘 다 root를 고르지 않는다. 고쳤다.
4. 소비자 표: `worker.readRecord`는 성공 경로에서는 Clean(`Join`)으로 읽지만, 읽기가 "없음"이 아닌 이유로 실패했을 때 `os.Stat(dir)`를 쓴 그대로(R) 불러 directory 자체가 없는지만 가린다(`internal/worker/state.go:117`). `enroll`·`run` 행과 표 아래 문단에 적었다(`LoadState`를 지나는 모든 행이 그렇다).
5. test 주석(`configsync/relative_test.go`의 `a link in the path`): "main은 물리 directory를 읽었다"고 적었으나 main의 `ReadStatus("alias/../state")`는 `Join`이 접은 **L**을 읽었다(reviewer가 실행으로 확인; 이 README의 표와 3차 L4 행은 그렇게 적고 있었다). 주석을 고쳤다.
6. 철자 표의 범위: 표는 평범하고 안정된 철자만 다룬다고 적고, "없음"이 아닌 실패·지워진 작업 directory·너무 긴 경로의 표를 따로 더했다(configsync에서 임시 probe로 돌려 본 것: [r5_probe_configsync.txt](r5_probe_configsync.txt); probe 파일은 지웠다). 긴 논리 작업 directory는 두 갈래였다: OS의 한계를 넘는 길이에서는 `os.Getwd`가 물리 경로로 물러나 **받아들여지고 main과 같이 읽으며**, 한계 안이지만 `<PWD>/state`가 너무 긴 길이에서는 "could not be read as its text folds: file name too long"으로 거부한다(main은 읽었다).
7. "아무것도 만들기 전에 거부한다"류의 문장: 4차까지는 첫 `Stat`이 실패한 상대 root에 대해 맞지 않았다(M6). 5차부터 맞다: guard의 답은 절대 경로 아니면 모두 최종이다. 검사와 사용 사이의 시간차는 그대로 남는다("알려진 한계"에 적었다).

### 5차에 실행한 명령과 결과
모든 `r5_*` 파일의 끝에 명령, code 상태, exit code를 적었다(exit code는 도구가 보고한 것을 손으로 적었다: sandbox가 `echo $?`를 허락하지 않는다).

| # | 명령 | 상태 | exit | 출력 |
|---|---|---|---|---|
| 1 | `go test -count=1 -v -run 'TestTheStoreStopsWhenTheDirectoryAppearsWhileOpening\|TestTheStoreTellsAnUnreadablePathFromAnotherDirectory' ./internal/configrepo/` | 4차의 `absRoot` logic + `statRoot` seam만, 5차의 test, 실제 gitleaks | 1 | [r5_before_fix_configrepo.txt](r5_before_fix_configrepo.txt): M6 — 접은 store에 `keys repos scanner staging`; L7 — `errOtherReading`의 문구 |
| 2 | `go test -count=1 -v -run TestARelativeStateDirectoryThatCannotBeReadTheOtherWay ./internal/worker/configsync/` | 4차의 `manage.go`, 5차의 test | 1 | [r5_before_fix_configsync.txt](r5_before_fix_configsync.txt): L7 — `errOtherReading`의 문구 |
| 3 | `go test -count=1 -v -run '<configrepo의 상대 경로 test 여섯>' ./internal/configrepo/` | 5차, 실제 gitleaks | 0 | [r5_after_fix_configrepo.txt](r5_after_fix_configrepo.txt) |
| 4 | `go test -count=1 -v -run 'TestTheCommandsTakeARelativeStateDirectory\|TestARelativeStateDirectoryMustBeOneDirectory\|TestARelativeStateDirectoryThatCannotBeReadTheOtherWay\|TestNewRequiresItsDirectories' ./internal/worker/configsync/` | 5차 | 0 | [r5_after_fix_configsync.txt](r5_after_fix_configsync.txt) |
| 5 | `go build ./...` | 5차 | 0 | [r5_go_build.txt](r5_go_build.txt) |
| 6 | `go vet ./...` | 〃 | 0 | [r5_go_vet.txt](r5_go_vet.txt) |
| 7 | `GOOS=linux go vet ./...` | 〃 | 0 | [r5_go_vet_linux.txt](r5_go_vet_linux.txt) |
| 8 | `GOOS=windows go vet ./...` | 〃 | 0 | [r5_go_vet_windows.txt](r5_go_vet_windows.txt) |
| 9 | `gofmt -l internal cmd` | 〃 | 0, 빈 출력 | [r5_gofmt.txt](r5_gofmt.txt) |
| 10 | `git diff --stat origin/main -- internal/gitexec internal/worker/configsync/sync.go` | 〃 | 0, 빈 출력 | [r5_git_diff_stat_gitexec_sync.txt](r5_git_diff_stat_gitexec_sync.txt) |
| 11 | `go test -count=1 ./internal/gitexec/... ./internal/worker/... ./internal/configrepo/... ./internal/backup/... ./cmd/...` | 〃, 실제 gitleaks | 0 | [r5_go_test.txt](r5_go_test.txt): 7개 package 모두 ok |
| 12 | `go test -count=1 -v -run TestProbe ./internal/worker/configsync/` | 5차 + 임시 probe 파일(단언 없음, 돌린 뒤 지웠다) | 0 | [r5_probe_configsync.txt](r5_probe_configsync.txt): 둘째 철자 표의 근거 |

고치지 않으면 실패하는 test(5차): `TestTheStoreStopsWhenTheDirectoryAppearsWhileOpening`은 첫 `Stat`의 실패에 경로를 그대로 돌려주는 4차의 가지로 되돌리면 실패한다(1번). `TestTheStoreTellsAnUnreadablePathFromAnotherDirectory`와 `TestARelativeStateDirectoryThatCannotBeReadTheOtherWay`는 둘째·셋째 비교를 4차의 합친 꼴(`err != nil || !SameFile` → `errOtherReading`)로 되돌리면 실패한다(1·2번). 3차·4차의 다른 test는 5차에서도 각각의 되돌림으로 실패한다(아래 4차·3차 절).

## 4차: 3차 리뷰의 M1을 닫은 것 (3차에 더한 것)
3차의 guard는 상대 경로의 두 읽기를 비교했다: OS가 쓴 그대로 읽는 것과 `filepath.Abs`(논리 작업 directory에 붙여 글자로 접은 것). 3차 리뷰 M1: 같은 인자를 **셋째 방식**으로 읽는 소비자가 있다 — `filepath.Join(dir, …)`은 글자를 **Clean**하고(가운데의 `x/..`을 접고 앞의 `..`은 남긴다) 그 결과를 OS가 **물리** 작업 directory에서 읽는다. `configrepo.LoadSigner`, `worker.LoadState`와 `internal/worker`의 다른 읽기가 모두 이것이다. 앞에 `..`가 남는 경로에서는 셋째가 앞의 둘과 다를 수 있다.

- **재현했다**(reviewer의 배치 그대로, 실제 `InitKeys`·`LoadSigner`·`Open`): `base/alias -> base/real/child`(작업 directory), `base/real/link2 -> base/zzz`, store 둘 `base/store`(L)·`base/real/store`(P)에 다른 서명 key. 인자 `../link2/../store`: OS가 쓴 그대로 읽으면 `real/child/../link2/..` = `base` → L. `Abs`는 `base/alias/../link2/../store` → L. **Clean은 `../store`** → 물리 `real/child`의 부모 `real` → **P**. 3차의 `Open`은 L을 열었고 `LoadSigner`는 P의 key를 주었다: [r4_before_fix_configrepo.txt](r4_before_fix_configrepo.txt) `open by "../link2/../store": <nil>`. 명령도 같다: 같은 배치에서 `../link2/../state`를 3차의 명령은 받아들여 L의 기록을 읽고 L의 lock을 기다렸다([r4_before_fix_configsync.txt](r4_before_fix_configsync.txt)), 그동안 Worker의 등록(`LoadState`)은 P를 읽는다.
- **고친 것**: `absRoot`(`store.go`)와 `absStateDir`(`manage.go`)에 셋째 비교를 더했다 — `os.Stat(filepath.Clean(dir))`가 쓴 그대로의 `Stat`과 `os.SameFile`이 아니면 `errOtherReading`. 다른 것은 바꾸지 않았다(소비자는 손대지 않았다). 이제 상대 인자가 받아들여지면 세 읽기(쓴 그대로, `Abs`, Clean)가 모두 같은 directory이고, 그 directory가 `LoadSigner`·`LoadState`(Clean)·`New`(`Abs`)·명령(`Abs`)의 것이다. 3차 README의 "`LoadSigner`가 읽는 directory와 `Open`이 쓰는 directory는 같다"는 문장은 두 읽기만으로는 틀렸고(M1), 셋째 비교로 맞게 되었다(아래 H2 행을 고쳤다).
- **3차는 받고 4차는 거부하는 것**: 쓴 그대로의 읽기와 `Abs`는 같은데 Clean만 다른 상대 경로. 그러려면 경로 안에 `link/..`(link를 지나 되돌아오는 조각: Clean이 지우고 OS는 따라간다)가 있고 **동시에** 앞의 `..`가 link를 지난 작업 directory에서 그 차이를 상쇄해야 한다. `../link2/../state`가 그 꼴이다. `link/..`만 있으면(`alias/../state`) 쓴 그대로와 `Abs`가 달라 3차도 거부했고, 앞의 `..`만 있으면(`../state`) 역시 3차도 거부했다. 명령이 새로 거부하는 것은 이 꼴뿐이다: 회귀 test `a cleaned text that reads elsewhere`(configsync), `TestTheStoreRefusesADirectoryWhoseCleanedTextReadsElsewhere`(configrepo). 절대 경로는 그대로 받은 그대로다(비교하지 않는다).

### `--config-dir`·`--state-dir`의 소비자와 각각의 읽기 (4차 결정 1)
`cmd/controlplane`·`cmd/worker`에서 두 flag의 값이 가는 곳을 따라갔다. 읽기의 종류: **R**(쓴 그대로를 OS가 읽음), **A**(`filepath.Abs`: 논리 작업 directory에 붙여 접음), **C**(`filepath.Join`/`Clean`: 글자를 Clean한 뒤 OS가 물리 작업 directory에서 읽음). guard는 상대 인자에 대해 R = A = C를 요구한다.

| 입구 | 소비자 | 읽기 | guard가 덮는가 |
|---|---|---|---|
| `controlplane serve --config-dir` (`main.go:487`) | `configrepo.LoadSigner(dir)` → `keyfile.Read(Join(root,"keys",…))`, `PublicKeys`(`signing.go:160,195`) | C | 덮는다(4차의 셋째 비교). 받아들여지면 `Open`과 같은 directory |
| 〃 (`main.go:491`) | `configrepo.Open(ctx, dir)` → `absRoot` → `prepareRoot`·`findGitleaks`·`Store.root`(모두 abs를 Join) | R·A·C를 비교한 뒤 A | guard 자체. (5차) `absRoot`의 답은 절대 경로 아니면 모두 오류라, 비교되지 않은 경로는 `prepareRoot`에 닿지 않는다(4차까지는 첫 `Stat`이 실패하면 경로를 그대로 돌려주었다: M6) |
| `controlplane config init/rotate-key/show-key --config-dir` (`main.go:244,260,279`) | `InitKeys`·`RotateKey`·`LoadSigner`(`Join(root,"keys")`) | C | guard를 지나지 않는다(store를 열지 않는다). 읽기가 하나(C)뿐이라 자기 안에서 어긋날 것이 없다. 그 key를 `serve`가 쓰려면 `serve`의 인자가 R = A = C를 지나야 하고, 그때 C의 directory가 바로 이것이다 |
| `worker enroll --state-dir` (`main.go:233`) | `worker.Enroll`: `keyfile.MakeDir(o.StateDir)`(`os.MkdirAll` + `Stat` 쓴 그대로: R), `readRecord`·`saveState`·`certPath`·`fileKeyStore`(`Join`: C) (`enroll.go:92-166`, `state.go:111,178,185`, `keystore.go:146`); `readRecord`는 `Join`한 읽기가 "없음"이 아닌 이유로 실패했을 때만 `os.Stat(dir)`를 쓴 그대로 불러 directory 자체가 없는지 가린다(`state.go:117`: R, 오류 경로. 4차 리뷰 L6) | R(directory 생성, 오류 경로의 `Stat`) + C(파일) | guard를 지나지 않는다(configsync가 아니다). main의 동작이다. OS keychain(`StorageOS`)은 경로를 쓰지 않는다 |
| `worker run --state-dir` (`main.go:142`) | `worker.Run` → `enrolled`: `LoadState`·`loadCertificate`·`openKeyStore`(`Join`: C) (`client.go:63-72`); `LoadState` → `readRecord`의 오류 경로는 `os.Stat(dir)` 쓴 그대로(`state.go:117`) | C(오류 경로에 R) | guard를 지나지 않는다. main의 동작 |
| 〃 `--sync-dir`와 함께 | `followConfig` → `configsync.New`(`sync.go:220-224`: `filepath.Abs`) | A | guard를 지나지 않는다(`New`는 main 그대로). 같은 Worker 안에서 등록(C)과 설정 기록(A)은 앞에 `..`가 남는 경로에서 다를 수 있다(아래 L2: main의 동작, 알려진 한계) |
| `worker status --state-dir` (`main.go:91,96`) | `worker.ReadStatus`(`LoadState`·`loadCertificate`: C), `describe`(인자를 글자로 출력), `configsync.ReadStatus`(guard) | C / guard | 앞은 지나지 않는다, 뒤는 guard |
| `worker trust-server --state-dir` (`main.go:301`) | `worker.TrustServer` → `LoadState`·`saveState`(C) | C | 지나지 않는다 |
| `worker config add/resolve/diff --state-dir` (`config.go:54,79,181`) | `configsync.Add`·`Resolve`·`Diff` → `openDesk` → `absStateDir` | R·A·C 비교 뒤 A | guard 자체 |
| `worker config status --state-dir` (`config.go:164`), `describeRollback`(`config.go:238`) | `configsync.ReadStatus` → `absStateDir` | 〃 | guard 자체 |
| `worker config history --state-dir` (`config.go:106,112`) | `worker.ReadConfigHistory` → `askConfig` → `enrolled`(C); 그 다음 `configsync.ReadStatus`(guard) | C, 그리고 guard | 앞은 지나지 않는다(등록을 읽어 Control Plane에 묻는다), 뒤는 guard |
| `worker config rollback --state-dir` (`config.go:146,150`) | `worker.RollbackConfig` → `askConfig` → `enrolled`(C); `describeRollback` → `configsync.ReadStatus`(guard) | C, 그리고 guard | 〃 |
| 기본값 | `defaultStateDir`: `$AEOS_WORKER_STATE_DIR` 그대로, 없으면 `os.UserConfigDir()`(절대) | — | 환경 변수가 상대면 위 각 행대로 |

두 flag의 directory를 고르는 다른 읽기 방식은 찾지 못했다: `internal/worker`·`internal/configrepo`의 제품 code에서 `filepath.Abs`는 `configsync.New`, 두 guard, 그리고 `scan.go:70`(gitleaks **실행 파일**의 경로: root가 아니다)이고, `EvalSymlinks`는 `scan.go:181,188`의 `located`(gitleaks가 보고한 파일 이름을 scan directory 기준으로 바꾸는 것: root를 고르지 않는다)와 `internal/backup`(두 flag와 무관)에 있으며, 나머지는 모두 `filepath.Join`이다(C). 예외 하나: `worker.readRecord`는 `Join`한 읽기가 "없음"이 아닌 이유로 실패했을 때만 `os.Stat(dir)`를 쓴 그대로 불러(R, `state.go:117`) directory 자체가 없는지 가린다 — `LoadState`를 지나는 모든 행(`enroll`·`run`·`status`·`trust-server`·`history`·`rollback`)이 그렇다. 4차 README가 "`EvalSymlinks`는 없다"고 적은 것은 틀렸다(4차 리뷰 L6, Claude low); 결론(root를 고르는 읽기는 R·A·C 셋)은 그대로다. `keyfile.MakeDir`의 `os.MkdirAll`은 쓴 그대로(R)로 만든다. guard는 R·A·C 셋을 비교하므로, 명령이나 `Open`이 받아들인 상대 directory는 이 표의 모든 소비자가 읽는 directory와 같다. guard를 지나지 않는 소비자끼리(등록 C ↔ `New` A)의 차이는 main의 동작이고 이 task가 손대지 않는다.

### main과 다르게 답하는 철자 (4차 결정 2, 3차 리뷰 L1)
세 입구가 **평범하고 안정된 철자**(있거나 없는 directory, link, `..`: 읽기가 성공하거나 "없음"으로 실패하는 경우)의 상대 경로에 main과 다르게 답하는 경우의 전부다. "없음"이 아닌 실패, 지워진 작업 directory, 너무 긴 경로는 아래 둘째 표에 따로 있다(4차 리뷰 L6). L = 글자를 접은 자리(`base/state`), P = 쓴 그대로 OS가 읽는 자리(`base/real/state`), 작업 directory는 `base/alias -> base/real/child` 또는 `base`. main의 동작은 code로 읽었다(`openDesk`·`ReadStatus`는 `filepath.Join(쓴 그대로, "config")`: Clean 읽기; 그 뒤 git에는 상대 경로가 간다). 절대 경로는 세 입구 모두 main과 같다. `configrepo.Open`은 main에서 상대 root가 아예 열리지 않았으므로(M2: scanner self-test 실패, 그 전에 접은 자리에 `repos`·`staging`·`scanner`를 만든다) 거부가 늘어도 회귀가 아니고, 표에는 명령만 적는다.

| 철자 (작업 directory) | 무엇이 있나 | main의 답 | 지금의 답 | 사용자가 하는 것 |
|---|---|---|---|---|
| `missing/../state` (base) | L | Join이 L로 접어 L을 읽고 lock한다(`status`·`add`·`resolve --mine`은 됐다; `diff`·`resolve --theirs`는 상대 `GIT_DIR`로 실패) | 기록 없음(`ErrNoOwnScope` / 빈 status) | 절대 경로나 `state`를 준다 |
| `../state` (alias) | P만 | Join은 앞의 `..`를 접지 못해 P를 읽는다: `status`·`add`·`resolve --mine`은 됐다, git을 부르는 둘은 실패 | `errOtherReading`으로 거부 | 절대 경로를 준다 |
| `../state` (alias) | L만 | P에 아무것도 없어 기록 없음 | 기록 없음(같다) | — |
| `../state` (alias) | P와 L | P를 읽는다(git을 부르지 않는 명령) | 거부 | 절대 경로 |
| `alias/../state` (base) | P만 | Join이 L로 접고 L이 없으니 기록 없음 | 거부(오류) | 절대 경로 |
| `alias/../state` (base) | L만 | L을 읽는다(git 없는 명령은 됐다) | 기록 없음(쓴 그대로의 P가 없다: `errNoStateDir`). 4차 README는 이 칸을 "거부"라 적었다(틀렸다: 4차 리뷰 L6, Claude low) | 절대 경로나 `state`를 준다 |
| `alias/../state` (base) | P와 L | L을 읽고 lock한다 | 거부 | 절대 경로 |
| `../link2/../state` (alias, `real/link2 -> base/zzz`) | L(과 P) | Join이 `../state`로 Clean해 P를 읽는다(없으면 기록 없음) | 거부(4차). 3차는 L을 읽었다 | 절대 경로 |
| `../link2/../state` (alias, 〃) | P만 | Join이 `../state`로 Clean해 P를 읽는다(git 없는 명령은 됐다) | 기록 없음(쓴 그대로는 L, 없다: `errNoStateDir`). 3차도 같다. 4차 README에 이 행이 빠져 있었다(4차 리뷰 L6, Claude low) | 절대 경로 |
| `""` | — | `config`(작업 directory 아래)를 읽었다 | 기록 없음. CLI는 `requireDir`가 먼저 막아 닿지 않는다 | — |
| 평범한 상대 경로(`state`, `./state`, `state/`, link 없음) | 그 directory | git 없는 명령은 됐고 git을 부르는 둘은 실패(이 task의 결함) | 모두 된다 | — |

거부의 문구는 경로를 담지 않고 절대 경로를 치라고 말한다(fail-safe). 받아들인 뒤의 `os` 오류에는 절대 경로가 들어간다(사용자 터미널에만, 2차 L1).

#### P1-001D(PR #38)가 들어간 뒤의 Worker 명령 (P1-001D 9차 확인에서 더함)
위의 표와 아래의 표는 `9bac5d1`의 세 입구(helper)를 그대로 부른 답이다. P1-001D는 Worker의 모든 명령이 directory 인자를 입구에서 한 번 `filepath.Clean`으로 정리하게 한다(`dirlock.Dir`, ADR-031 결정 8). 그것이 들어가면 **`aeos-worker`의 명령으로는** 가운데의 `x/..`가 helper에 닿기 전에 접혀, 아래 줄들의 답이 달라진다(P1-001D의 merge commit `bf9a822`에서 두 reviewer가 build한 binary와 probe로 본 것이다. 이 표를 적은 세션이 직접 돌린 것은 `../state`의 거절과 `alias/../state`(P와 L)의 L 읽기 둘이다). Control Plane의 `--config-dir`는 `dirlock.Dir`를 거치지 않아 위의 표 그대로다.

| 철자 (작업 directory) | 무엇이 있나 | 위 표의 답 | P1-001D가 들어간 뒤 Worker 명령의 답 |
|---|---|---|---|
| `missing/../state` (base) | L | 기록 없음 | L을 읽는다(`state`로 정리된다) |
| `alias/../state` (base) | P만 | 거부 | 기록 없음 |
| `alias/../state` (base) | L만 | 기록 없음 | L을 읽는다 |
| `alias/../state` (base) | P와 L | 거부 | L을 읽는다 |
| `../link2/../state` (alias) | L만 / P와 L | 거부 | `../state`로 정리되어 그 줄들처럼: L만이면 기록 없음, 둘 다면 거부 |
| `../link2/../state` (alias) | P만 | 기록 없음 | `could not be read as its text folds` 오류 |
| `../state` (alias) | P만 | 위 표는 `errOtherReading`이라 적었으나 5차 뒤의 실제 답은 `could not be read as its text folds: no such file or directory`다(P1-003D 5차 리뷰 L6) | 그 오류 그대로(`9bac5d1`과 같다) |
| `file/../state`, `loop/../state` | 접은 `state`는 있다 | 첫 `Stat`의 오류 | 정리된 `state`를 읽는다 |

#### "없음"이 아닌 실패, 지워진 작업 directory, 너무 긴 경로 (5차, 4차 리뷰 L6)
configsync의 helper와 `ReadStatus`로 이 PC(macOS, APFS)에서 돌려 본 것이다([r5_probe_configsync.txt](r5_probe_configsync.txt): 단언 없이 답만 적는 임시 probe test, 돌린 뒤 지웠다). `Open`은 code로 읽었다: 첫 `Stat`의 실패는 `keyfile.CheckDir`가 같은 root에 내는 문구이고, 그 뒤의 실패는 같은 꼴의 "could not be read …"다. main의 답은 code로 읽었고(`Join`한 상대 경로를 물리 작업 directory에서 읽는다) 지워진 작업 directory·긴 경로의 main 칸은 4차 Codex reviewer의 관찰이다.

| 조건 | main의 답 | 지금의 답 (5차) | 4차의 답 |
|---|---|---|---|
| `file/../state`, `file`은 일반 파일(접은 `state`는 있다) | Join이 `state`로 접어 읽는다 | 오류 `configsync: the state directory: stat file/../state: not a directory`(쓴 그대로의 첫 `Stat`: 친 글자 그대로 들어간다) | 같다(3차부터) |
| `loop/../state`, `loop -> loop` | 〃 | 오류 `… stat loop/../state: too many levels of symbolic links` | 같다 |
| 접은 경로가 파일을 지난다: base에서 `link/../file/store`(`link -> real/child`, directory `real/file/store`, 일반 파일 `base/file`) | (`Open`: main은 상대 root를 열지 못한다, M2) | `could not be read as its text folds: not a directory`(L7) | `errOtherReading`("a link is on the way") |
| Clean한 경로가 파일을 지난다: `base/link`에서 `../link2/../file2/state`(`real/link2 -> base/zzz`, directory `base/file2/state`, 일반 파일 `real/file2`) | Join이 `../file2/state`로 Clean해 물리 `real/file2/state`를 읽다 `not a directory` | `could not be read as its text is cleaned: not a directory`(L7) | `errOtherReading` |
| 지워진 작업 directory에서 `.` | 빈 status(`./config`가 없다) | `could not be read as its text folds: no such file or directory`(첫 `Stat(".")`은 되고, `Abs`가 이어 붙인 옛 경로는 없다) | reviewer 관찰: `errOtherReading` |
| 논리 작업 directory가 OS의 한계를 넘는다(`PWD` 1109·1023 byte; link를 지나 짧은 물리 directory에 있다), `state` | 읽는다 | **읽는다**(main과 같다): `os.Getwd`가 `PWD`를 확인하지 못해 물리 경로로 물러나고 `Abs`도 물리 경로가 되어 세 읽기가 같다 | 같다 |
| 논리 작업 directory는 한계 안인데(`PWD` 1015 byte) `<PWD>/state`를 OS가 너무 길다고 한다 | 읽는다(Join은 상대 `state/config`를 물리에서 읽는다) | `could not be read as its text folds: file name too long`(L7) | reviewer 관찰: `errOtherReading`. reviewer는 또 조금 더 짧은 철자에서 helper는 지나고 그 뒤 ledger 읽기가 `ENAMETOOLONG`으로 실패하는 것을 보았다(받아들인 뒤의 `os` 오류: 절대 경로가 들어간다, L1). 이 세션은 그 길이를 찾아 돌리지 않았다 |
| 일반 파일을 state로(`file`) | `open file/config: not a directory` | `open <절대>/file/config: not a directory`(받아들인 뒤의 오류: 2차 L1 그대로) | 같다 |

### 3차 리뷰 L2: `LoadState`는 `New`처럼 접지 않는다 (main의 동작, 알려진 한계)
3차 README는 "등록 기록(`worker.LoadState`)도 같은 방식으로 접으므로 Worker 자신 안에서는 일관된다"고 적었다. **틀렸다.** `LoadState` → `readRecord`(`internal/worker/state.go:110-111`)는 `filepath.Join(dir, stateFile)`이다: 가운데의 `x/..`은 접지만 **앞의 `..`는 남기고**, 그 결과를 OS가 물리 작업 directory에서 읽는다. `New`는 `filepath.Abs`로 논리 작업 directory에 붙여 접는다. 그래서 `base/alias -> base/real/child` 안에서 `aeos-worker run --state-dir ../state --sync-dir ../sync`를 돌리면 등록은 `base/real/state`(P)에서 읽고 설정 기록은 `base/state`(L)에 둔다. main의 동작이고 이 PR이 만든 것이 아니며 이 task는 `New`도 `LoadState`도 바꾸지 않는다(알려진 한계). 가운데의 link(`alias/../state`)에서만 둘이 같다(Join도 접는다). 4차의 명령은 그 경우 어느 쪽에도 쓰지 않는다: P가 있으면 거부, 없으면 기록 없음.

### 3차 리뷰 L4: 성공 경로의 deadline
`the same directory both ways`는 3초 context 안에서 git을 부르는 `Resolve`가 **성공**하기를 요구했다(이 PC에서 약 0.6초). 이 package의 다른 test는 성공하는 명령을 test 자체의 deadline으로만 묶고(`context.Background()`), 짧은 deadline은 "lock을 기다렸다"를 잡는 데만 쓴다(`own_test.go`의 300ms). 같은 꼴로 바꿨다: 그 하위 test는 두 미끼의 lock을 쥔 채 `context.Background()`로 `Resolve`를 부른다. 단언은 약해지지 않았다 — 미끼로 갔다면 `lockWait`(20초) 뒤 `ErrBusy`로 실패하고, 두 미끼의 파일·기록은 앞뒤로 비교한다. 거부를 보는 하위 test들은 3초 deadline 그대로다(거부는 lock 전에 즉시 나온다).

### 4차에 실행한 명령과 결과
모든 `r4_*` 파일의 끝에 명령, code 상태, exit code를 적었다(exit code는 도구가 보고한 것을 손으로 적었다: sandbox가 `echo $?`를 허락하지 않는다).

| # | 명령 | 상태 | exit | 출력 |
|---|---|---|---|---|
| 1 | `go test -count=1 -v -run TestARelativeStateDirectoryMustBeOneDirectory ./internal/worker/configsync/` | 3차의 `manage.go`(두 읽기), 4차의 test | 1 | [r4_before_fix_configsync.txt](r4_before_fix_configsync.txt): `a cleaned text that reads elsewhere`만 실패 — status가 L의 기록을 내고 네 명령이 L의 lock을 기다린다 |
| 2 | `go test -count=1 -v -run TestTheStoreRefusesADirectoryWhoseCleanedTextReadsElsewhere ./internal/configrepo/` | 3차의 `store.go`, 실제 gitleaks | 1 | [r4_before_fix_configrepo.txt](r4_before_fix_configrepo.txt): `open by "../link2/../store": <nil>` (signer는 P의 것) |
| 3 | `go test -count=1 -v -run 'TestTheCommandsTakeARelativeStateDirectory\|TestARelativeStateDirectoryMustBeOneDirectory\|TestNewRequiresItsDirectories' ./internal/worker/configsync/` | 4차 | 0 | [r4_after_fix_configsync.txt](r4_after_fix_configsync.txt) |
| 4 | `go test -count=1 -v -run 'TestTheStoreTakesAPlainRelativeDirectory\|TestTheStoreRefusesARelativeDirectoryReadTwoWays\|TestTheStoreRefusesADirectoryWhoseCleanedTextReadsElsewhere\|TestTheStoreTakesAnAbsoluteDirectoryAsGiven' ./internal/configrepo/` | 4차, 실제 gitleaks | 0 | [r4_after_fix_configrepo.txt](r4_after_fix_configrepo.txt) |
| 5 | `go build ./...` | 4차 | 0 | [r4_go_build.txt](r4_go_build.txt) |
| 6 | `go vet ./...` | 〃 | 0 | [r4_go_vet.txt](r4_go_vet.txt) |
| 7 | `GOOS=linux go vet ./...` | 〃 | 0 | [r4_go_vet_linux.txt](r4_go_vet_linux.txt) |
| 8 | `GOOS=windows go vet ./...` | 〃 | 0 | [r4_go_vet_windows.txt](r4_go_vet_windows.txt) |
| 9 | `gofmt -l internal cmd` | 〃 | 0, 빈 출력 | [r4_gofmt.txt](r4_gofmt.txt) |
| 10 | `git diff --stat origin/main -- internal/gitexec internal/worker/configsync/sync.go` | 〃 | 0, 빈 출력 | [r4_git_diff_stat_gitexec_sync.txt](r4_git_diff_stat_gitexec_sync.txt) |
| 11 | `go test -count=1 ./internal/gitexec/... ./internal/worker/... ./internal/configrepo/... ./internal/backup/... ./cmd/...` | 〃, 실제 gitleaks | 0 | [r4_go_test.txt](r4_go_test.txt): 7개 package 모두 ok |

고치지 않으면 실패하는 test(4차): `a cleaned text that reads elsewhere`와 `TestTheStoreRefusesADirectoryWhoseCleanedTextReadsElsewhere`는 셋째 비교를 빼면(3차의 helper) 실패한다(1·2번). 3차의 다른 test는 4차에서도 같은 되돌림으로 실패한다(아래 3차 절). `the same directory both ways`는 deadline만 바꿨고 main에서 여전히 실패한다(상대 경로가 git에 간다).

## 3차: 고친 것 (main 대비; 4차는 위의 셋째 비교를 더했다)
2차의 `gitexec.Locate`(경로를 "OS가 읽는 대로" link를 풀어 절대 경로로 만드는 함수)는 거두었다(아래 "2차에 있었던 일"). 3차의 변경은 작다: **상대** directory 인자를 받는 세 함수(`configsync.openDesk`, `configsync.ReadStatus`, `configrepo.Open`)만, main의 `New`가 쓰는 `filepath.Abs`로 절대 경로를 만들되, 쓰기 전에 그 결과가 OS가 그 경로에서 읽는 directory와 같은지 확인한다(4차: 글자를 Clean한 경로의 읽기와도 같은지). 절대 directory 인자는 세 함수 모두 받은 그대로 쓴다(정리도, link 읽기도, 새 거부도 없다: main과 같다).

| 파일 | 변경 |
|---|---|
| `internal/gitexec/*` | **main과 같다.** 2차의 `path.go`(`Locate`)·`path_test.go`를 지웠다. [r3_git_diff_stat_gitexec_sync.txt](r3_git_diff_stat_gitexec_sync.txt) |
| `internal/worker/configsync/sync.go` (`New`) | **main과 같다.** 2차의 `Locate` 호출을 main의 `filepath.Abs`로 되돌렸다(이 task는 돌아가는 Worker의 입구를 바꾸지 않는다) |
| `internal/worker/configsync/manage.go` | 비공개 `absStateDir(dir)`과 sentinel `errOtherReading`·`errNoStateDir`을 더하고 `openDesk`의 맨 앞(lock보다 앞)에서 부른다. `errNoStateDir`은 `ErrNoOwnScope`로 답한다. (5차) 둘째·셋째 `Stat`의 실패는 `unreadable`로 따로 말한다 |
| `internal/worker/configsync/status.go` | `ReadStatus`의 맨 앞에서 같은 helper를 부른다. `errNoStateDir`은 `nil, nil`(기록 없음)로 답한다 |
| `internal/configrepo/store.go` | 비공개 `absRoot(root)`와 sentinel `errOtherReading`을 더하고 `Open`의 맨 앞(`findGit`·`prepareRoot`·`findGitleaks`보다 앞)에서 부른다. 1차·2차에 `open`(내부)에 두었던 변경은 없다. (5차) 첫 `Stat`의 실패는 `keyfile.CheckDir`의 오류 또는 `errRootAppeared`로 최종이고, 첫 `Stat`은 test만 바꾸는 비공개 변수 `statRoot`(기본 `os.Stat`)로 읽으며, 둘째·셋째 `Stat`의 실패는 `unreadable`로 따로 말한다 |
| `internal/worker/configsync/relative_test.go` | 1차의 `TestTheCommandsTakeARelativeStateDirectory`(하위 test 7 + 절대 경로 1), `TestARelativeStateDirectoryMustBeOneDirectory`(하위 test 5). 2차의 `TestARelativeDirectoryIsReadAsTheSystemReadsIt`·`TestTheWorkerReadsItsDirectoriesAsTheSystemDoes`는 지웠다(`Locate`의 의미를 고정한 test다). (4차) 하위 test `a cleaned text that reads elsewhere`, (5차) `TestARelativeStateDirectoryThatCannotBeReadTheOtherWay`를 더했다 |
| `internal/configrepo/relative_test.go` | `TestTheStoreTakesAPlainRelativeDirectory`(2차 그대로), `TestTheStoreRefusesARelativeDirectoryReadTwoWays`, `TestTheStoreTakesAnAbsoluteDirectoryAsGiven`. 2차의 `TestTheStoreTakesARelativeDirectory`(link를 지나 읽는 test)는 지웠다. (4차) `TestTheStoreRefusesADirectoryWhoseCleanedTextReadsElsewhere`, (5차) `TestTheStoreStopsWhenTheDirectoryAppearsWhileOpening`·`TestTheStoreTellsAnUnreadablePathFromAnotherDirectory`를 더했다 |

helper의 규칙(두 package에 같은 꼴로 하나씩 둔다. 공유할 자연스러운 자리가 없었다: `gitexec`는 main과 같아야 하고, `keyfile`·`telemetry`는 경로 해석과 무관하다. 새 공개 함수는 없다):
1. `filepath.IsAbs(dir)`이면 **받은 그대로** 돌려준다.
2. `os.Stat(dir)`(쓴 그대로)이 실패하면 그 답은 **최종**이다(5차. 4차까지 `configrepo`는 경로를 그대로 돌려주어 main의 `prepareRoot` → `keyfile.CheckDir`가 다시 보게 했고, 그 사이에 directory가 생기면 비교 없이 만들 수 있었다: M6). `configsync`: `ErrNotExist`면 "그 경로에 아무것도 없다"(`errNoStateDir` → 명령은 `ErrNoOwnScope`(`openDesk`)·`nil, nil`(`ReadStatus`)), 다른 실패(`not a directory`, `too many levels of symbolic links` 등)는 쓴 그대로의 `*PathError`를 감싼 오류. `configrepo`: 그 자리에서 main의 `prepareRoot`가 쓰는 같은 검사 `keyfile.CheckDir(dir)`를 쓴 그대로의 경로로 불러 그 오류를 돌려준다(`CheckDir`는 `Join`하지 않고 받은 경로를 `Stat`한다: main의 거부와 같은 문구 — "does not exist", "read directory: …", not a directory, 남이 쓸 수 있는 권한); 그 검사가 통과하면(directory가 그 사이에 생겼다) `errRootAppeared`("the store's directory appeared while it was being opened; try again")로 거부한다. 어느 쪽도 아무것도 만들지 않는다.
3. 있으면 `filepath.Abs(dir)`를 구하고 `os.Stat(abs)`와 `os.SameFile`로 비교한다. `Stat(abs)`가 실패하면 "could not be read as its text folds: <원인>"(5차 L7: 경로 없이 errno만), 성공했는데 다른 directory면 `errOtherReading`: "the … directory is read differently from this working directory than its text says (a link is on the way); give it as an absolute path". 이때까지 lock도, directory 생성도, scanner 설정도, 쓰기도 없다(이 helper는 `lockDir`·`prepareRoot`보다 앞이다).
4. (4차) `os.Stat(filepath.Clean(dir))`도 쓴 그대로의 `Stat`과 `SameFile`이어야 한다. 읽지 못하면 "could not be read as its text is cleaned: <원인>"(5차), 다른 directory면 같은 `errOtherReading`.
5. 같으면 abs를 쓴다. (5차) 절대 경로를 돌려주는 길은 이것뿐이다: 다른 모든 답은 오류이고, 호출자(`openDesk`·`ReadStatus`·`Open`)는 그 오류를 돌려주며 비교되지 않은 경로로 이어 가지 않는다.

왜 이 꼴인가: `filepath.Abs`는 `..`을 글자로 접는다(`alias/..` → `alias`가 있는 directory). OS는 link를 따라간다(`alias/..` → link가 가리키는 곳의 부모). 둘이 다르면 어느 쪽을 골라도 다른 소비자(Worker의 등록 기록 `LoadState`, Control Plane의 `LoadSigner`, `New`: 모두 글자로 접는다)와 어긋날 수 있다(2차 H2). 그래서 다르면 고르지 않고 거부하고, 절대 경로를 치게 한다. 2차에 "정당한 쓰임을 거부한다"는 이유로 버렸던 대안이 이것이고, 3차는 그 거부를 택했다: 결함의 범위(명령 셋이 git에 상대 경로를 넘기는 것)에 맞는 가장 작은 변경이다.

### 3차: 2차 리뷰 지적의 확인과 처리
reviewer의 보고는 주장으로 받고 재현했다. 이 세션의 sandbox는 작업 tree 밖(시스템 임시 directory 포함)에 쓰지 못해 scratch copy는 없다: 재현은 이 clone 안에서 제품 파일을 main·2차(`9d7bb02`)·guard 없는 `Abs`로 임시로 바꾸고 3차의 test를 돌려서 했다. 바꾼 파일은 모두 되돌렸고(마지막 전체 실행 15번이 그 상태다), 임시로 둔 `_test.go` 파일(main의 제품 code에 없는 sentinel을 정의해 compile되게 한 것)도 지웠다.

| 지적 | 확인한 것 | 처리 |
|---|---|---|
| **H2** (high) `Locate`가 link를 풀어 고른 directory가 같은 인자를 글자로 접어 쓰는 다른 소비자(`LoadSigner`, `LoadState`, `New`)와 어긋난다: `link/../store`에서 signer는 `base/store`의 것, store는 `real/store` | 주장이 맞다(2차 code를 읽어 확인: `LoadSigner`는 `filepath.Join(root, "keys")`로 접고, `Locate`는 `link`를 먼저 푼다). 3차 test로 **main·2차·guard 없는 `Abs` 모두에서** `Open("link/../store")`가 거부되지 않음을 보였다: main은 scanner self-test까지 가서 실패하고([r3_before_fix_main_configrepo.txt](r3_before_fix_main_configrepo.txt): 그 전에 `repos/staging/scanner`를 접은 자리에 만든다), guard 없는 `Abs`는 **열린다**([r3_before_fix_abs_only_configrepo.txt](r3_before_fix_abs_only_configrepo.txt): `open by "link/../store": <nil>`) | `Locate`를 거두었다. `Open`은 두 읽기가 다르면 아무것도 만들기 전에 거부한다(4차 리뷰 M6: 첫 `Stat`이 실패한 상대 root에 대해서는 4차까지 이 말이 맞지 않았다 — 그 사이에 directory가 생기면 비교 없이 만들었다. 5차에서 그 실패도 최종으로 만들어 맞게 되었다). `TestTheStoreRefusesARelativeDirectoryReadTwoWays`: store 둘에 `InitKeys`로 다른 서명 key를 두고, `cmd/controlplane/main.go:487-495`(`LoadSigner(o.configDir)` 다음 `Open(ctx, o.configDir)`: 중간에 끼어들 seam이 없어 library 수준에서 같은 두 호출을 한다)와 같은 순서로 `LoadSigner(rel)` → `Open(ctx, rel)`을 부른다. `link/../store`(base에서)는 signer가 접은 자리(`base/store`)의 것이고, `../store`(link를 지난 directory에서)는 OS가 읽는 자리(`real/store`)의 것이다: 어느 쪽이든 `Open`은 `errOtherReading`으로 거부하고 두 store에는 `keys`만 남는다. 3차 README는 여기에 "쓴 경로와 접은 경로가 같은 directory일 때 `LoadSigner`와 `Open`의 directory는 같다"고 적었는데 **틀렸다**(3차 리뷰 M1: `LoadSigner`는 Clean한 경로를 읽는 셋째 방식이고 `../link2/../store`에서 앞의 둘과 다르다). 4차에서 셋째 비교를 더해 **상대 `--config-dir`은 쓴 그대로·`Abs`·Clean의 세 읽기가 같은 directory일 때만 열리고, 그때 `LoadSigner`가 읽는 directory(Clean)와 `Open`이 쓰는 directory(`Abs`)는 같다**(위 "4차"). Worker 쪽: `New`를 main으로 되돌려 등록 기록(`LoadState`: Clean)과 설정 기록(`New`: `Abs`)은 main의 동작 그대로다(앞에 `..`가 남는 경로에서 둘이 다를 수 있다: 위 "3차 리뷰 L2") |
| **H3** (high) 없는 요소 뒤의 `..`(`missing/../state`, 절대 `base/absent/../store`)을 `Locate`가 접어 다른 directory를 고르고 쓴다 | 주장이 맞다. 절대 `base/absent/../store`: main은 거부하고(`CheckDir`가 쓴 그대로 `Stat`) 2차는 열어 `base/store`에 scanner를 만든다([r3_before_fix_r2_locate_configrepo.txt](r3_before_fix_r2_locate_configrepo.txt)). 상대 `missing/../state`: **main의 명령도** `filepath.Join`에서 접어 `base/state`를 읽고 lock한다([r3_before_fix_main_configsync.txt](r3_before_fix_main_configsync.txt) `a_missing_element_before_..`: status가 접은 자리의 기록을 내고 diff·resolve가 그쪽 lock을 기다린다). guard 없는 `Abs`도 같다 | 절대 경로는 받은 그대로(main과 같다: `TestTheStoreTakesAnAbsoluteDirectoryAsGiven`은 main에서 통과하고 2차에서 실패한다). 상대 경로는 쓴 그대로 `Stat`해 없으면 "기록 없음"(`ErrNoOwnScope`·`nil`)·main의 거부(`Open`)로 답한다. **`missing/../state`에 대한 명령의 답은 main과 다르다**: main은 접어서 `base/state`를 읽었고 3차는 "기록 없음"이다. orchestrator의 3차 결정("쓴 경로가 OS에 없으면 없는 directory로 답한다")을 따른 것이고, 쓴 경로가 닿지 않는 directory를 읽거나 lock하지 않는 쪽이다 |
| **M3** (medium) `StateDir: "st"`(link → `data`), `SyncDir: "st/sub"`가 `within` 검사를 지난다 | 2차 code를 읽어 확인했다(`Locate`가 마지막 요소는 두고 부모만 풀어 `<base>/st`와 `<base>/data/sub`가 된다). 돌려 보지는 않았다 | `New`를 main으로 되돌려 사라졌다. 기존 `TestNewRequiresItsDirectories`가 통과한다([r3_after_fix_configsync.txt](r3_after_fix_configsync.txt)) |
| **M4** (medium) 기존 Worker가 upgrade 뒤 다른 state·sync directory를 보게 된다 | 주장이 맞다(2차가 `New`의 directory 해석을 바꿨다). 돌려 보지는 않았다 | `New`를 main으로 되돌려 사라졌다. 명령도 `Abs`로 접으므로 돌아가는 Worker와 같은 directory를 말한다(둘이 다를 수 있는 경우는 거부한다) |
| **M5** (medium) `alias/.`가 마지막 link 검사를 지난다 | 2차 code를 읽어 확인했다(`EvalSymlinks`가 `.`의 부모 `alias`를 푼다). 돌려 보지는 않았다 | `Locate`를 거두어 사라졌다. main의 `filepath.Abs`는 `alias/.`를 `alias`로 정리하고 `realDir`가 `Lstat`으로 link를 거부한다(main의 동작) |
| **L4** (low) `ReadStatus`를 main으로 통째로 되돌려도 2차 test가 다 통과한다 | **재현했다**(2차 test가 아니라 3차 test로 같은 점검을 했다): `status.go`만 main으로 두면 `TestARelativeStateDirectoryMustBeOneDirectory`의 status 단언 셋이 실패한다([r3_before_fix_main_status_only.txt](r3_before_fix_main_status_only.txt)) | reviewer가 제안한 "물리 directory에서 `alias/../state`, 구별되는 state 둘"을 `a_link_in_the_path` 하위 test로 넣었다 |
| **L5** (low) README·기록의 문장이 넓다(항목 1–7) | 1–5·7을 2차 README와 대어 확인했다. 모두 맞다 | 아래 "2차 README의 정정". 6은 orchestrator의 파일(`context/ACTIVE_TASKS.yaml`)이라 여기서 다루지 않는다 |
| L1 (low, 2차에 "partly open") 상대 directory가 있을 때 `os` 오류 문구에 절대 경로가 들어간다(`ReadStatus("file")` → `open <절대>/file/config: not a directory`) | 맞다. 3차도 있는 상대 directory는 abs로 바꿔 쓰므로 같다 | 2차의 결정대로 둔다: 명령의 오류는 사용자 자신의 터미널(stderr)에만 간다(`cmd/worker/main.go:41`). Worker의 log는 `errorClass`(고정 code), Control Plane에 가는 report는 `ReasonCode`뿐이다(`internal/worker/config.go:121,194`). 3차의 새 문구(`errOtherReading`)는 경로를 담지 않는다 |
| Claude reviewer low: `alias/.`가 link 검사를 지난다 | = M5 | 사라졌다 |
| Claude reviewer low: 없는 요소 뒤의 접힌 경로 | = H3 | 위와 같다 |
| Claude reviewer low: update 뒤 directory가 바뀐다 | = M4 | 사라졌다 |
| Claude reviewer low-4: push된 commit의 author e-mail에 이 PC의 계정 이름과 host 이름이 있다 | 맞다(`12d21aa`…`9d7bb02`) | push된 commit은 force push 없이 바꿀 수 없고 force push는 금지다: 그대로 둔다. `e1d05c9`부터는 GitHub 계정의 noreply 주소다. squash merge면 main에 남지 않는다(머리말에도 적었다). 3차 README가 이 low를 빠뜨리고 "low 셋"이라 적은 것을 4차에 고쳤다(3차 리뷰 L3) |

### 3차에 실행한 명령과 결과
저장소 root에서 `go`를 직접 돌렸다(mise 없음). **모든 `r3_*` 파일의 끝에 명령, 그때의 code 상태, exit code를 적었다**(이 세션의 sandbox가 `echo $?`를 허락하지 않아, 도구가 보고한 exit code를 손으로 적었다).

| # | 명령 | 상태 | exit | 출력 |
|---|---|---|---|---|
| 1 | `go test -count=1 -v -run 'TestTheCommandsTakeARelativeStateDirectory\|TestARelativeStateDirectoryMustBeOneDirectory' ./internal/worker/configsync/` | `manage.go`·`status.go`·`sync.go` main | 1 | [r3_before_fix_main_configsync.txt](r3_before_fix_main_configsync.txt) |
| 2 | `go test -count=1 -v -run 'TestTheStoreTakesAPlainRelativeDirectory\|TestTheStoreRefusesARelativeDirectoryReadTwoWays\|TestTheStoreTakesAnAbsoluteDirectoryAsGiven' ./internal/configrepo/` | `store.go` main, 실제 gitleaks | 1 | [r3_before_fix_main_configrepo.txt](r3_before_fix_main_configrepo.txt) |
| 3 | 1번과 같은 명령 | `status.go`만 main (L4) | 1 | [r3_before_fix_main_status_only.txt](r3_before_fix_main_status_only.txt) |
| 4 | 1번과 같은 명령 | helper의 상대 경로 가지를 guard 없는 `filepath.Abs`로 임시 교체(1차의 꼴) | 1 | [r3_before_fix_abs_only_configsync.txt](r3_before_fix_abs_only_configsync.txt) |
| 5 | 2번과 같은 명령 | 같은 임시 교체(`Open`의 맨 앞에서 `Abs`만) | 1 | [r3_before_fix_abs_only_configrepo.txt](r3_before_fix_abs_only_configrepo.txt) |
| 6 | `go test -count=1 -v -run TestTheStoreTakesAnAbsoluteDirectoryAsGiven ./internal/configrepo/` | 2차(`9d7bb02`)의 `path.go`·`store.go`를 임시로 둠 | 1 | [r3_before_fix_r2_locate_configrepo.txt](r3_before_fix_r2_locate_configrepo.txt) |
| 7 | 1번의 명령 + `TestNewRequiresItsDirectories` | 3차 제출 상태 | 0 | [r3_after_fix_configsync.txt](r3_after_fix_configsync.txt) |
| 8 | 2번과 같은 명령 | 3차 제출 상태 | 0 | [r3_after_fix_configrepo.txt](r3_after_fix_configrepo.txt) |
| 9 | `go build ./...` | 3차 제출 상태 | 0 | [r3_go_build.txt](r3_go_build.txt) |
| 10 | `go vet ./...` | 〃 | 0 | [r3_go_vet.txt](r3_go_vet.txt) |
| 11 | `GOOS=linux go vet ./...` | 〃 | 0 | [r3_go_vet_linux.txt](r3_go_vet_linux.txt) |
| 12 | `GOOS=windows go vet ./...` | 〃 | 0 | [r3_go_vet_windows.txt](r3_go_vet_windows.txt) |
| 13 | `gofmt -l internal cmd` | 〃 | 0, 빈 출력 | [r3_gofmt.txt](r3_gofmt.txt) |
| 14 | `git diff --stat origin/main -- internal/gitexec internal/worker/configsync/sync.go` | 〃 | 0, 빈 출력 | [r3_git_diff_stat_gitexec_sync.txt](r3_git_diff_stat_gitexec_sync.txt) |
| 15 | `go test -count=1 ./internal/gitexec/... ./internal/worker/... ./internal/configrepo/... ./internal/backup/... ./cmd/...` | 〃, 실제 gitleaks | 0 | [r3_go_test.txt](r3_go_test.txt): 7개 package 모두 ok |

9–14번은 `manage.go`의 마지막 손질(`Stat`의 `ErrNotExist`가 아닌 실패를 오류로 돌려주는 것) 뒤에 다시 돌려 같은 결과였고, 7번과 15번도 그 뒤에 돌린 것이다.

### 고치지 않으면 실패하는 test (3차) — 어떤 되돌림이 실패시키는가
- `TestTheCommandsTakeARelativeStateDirectory`: `diff`, `diff of a file the scope removed`, `resolve --theirs`는 `manage.go`를 main으로 되돌리면 실패한다(1번: 보고된 그 문구). `resolve --mine`, `status`, `add`, `no record`는 main에서도 통과한다(git을 부르지 않는다: 동작을 고정하는 test다). `an absolute directory is taken as given`은 main·2차·3차 모두 통과한다(절대 경로가 바뀌지 않았음을 고정한다).
- `TestARelativeStateDirectoryMustBeOneDirectory`: `the path as written reads nothing`(link를 지난 작업 directory, `../state`, 접은 자리의 state)은 main에서는 통과하고(main도 OS가 읽는 `../state/config`에서 아무것도 못 찾는다) guard 없는 `Abs`에서 실패한다(4번: 접은 자리의 기록을 읽고 그쪽 lock을 기다린다. 1차의 결함 H1이 이것이다). `a missing element before ..`는 main과 guard 없는 `Abs`에서 실패한다(1·4번). `a link in the path`(`alias/../state`, 둘 다 있고 다름)와 `a link in the working directory`(`../state`, 둘 다 있음)는 main·guard 없는 `Abs`·`status.go`만 main(3번)에서 실패한다. `the same directory both ways`(link를 지난 작업 directory 아래의 `state`)는 main에서 실패한다(1번: 상대 경로가 git에 간다).
- `TestTheStoreTakesAPlainRelativeDirectory`: `store.go`를 main으로 되돌리면 실패한다(2번: M2 그대로, scanner self-test).
- `TestTheStoreRefusesARelativeDirectoryReadTwoWays`: main(2번: 거부 대신 scanner까지 가서 실패하고, 그 전에 접은 자리에 directory를 만든다)과 guard 없는 `Abs`(5번: 열린다)에서 실패한다.
- `TestTheStoreTakesAnAbsoluteDirectoryAsGiven`: 2차의 `Locate`에서 실패한다(6번). main에서는 통과한다(같아야 한다).

### 알려진 한계 (고친 것이 아니다)
- **`configsync.New`(돌아가는 Worker)는 main 그대로이고, 작업 directory에 link가 있으면 접은 자리를 고른다.** 정확한 경우: `base/alias -> base/real/child`가 있고 그 안(`cd base/alias`)에서 `aeos-worker run --state-dir ../state --sync-dir ../sync`를 돌리면, `New`는 `filepath.Abs`로 `base/state`·`base/sync`를 고른다(OS가 `../state`에서 읽는 것은 `base/real/state`다). 2차 README는 이것을 `New`의 결함으로 적고 `Locate`로 고쳤었다: 3차에서 되돌렸다. 같은 곳에서 같은 `../state`를 준 명령은 이제 `base/real/state`에 아무것도 없으면 "기록 없음"이라 답하고(3차의 `the path as written reads nothing`), 둘 다 있으면 거부한다: 그런 Worker의 기록을 명령으로 보려면 절대 경로를 준다. 그 Worker의 등록 기록(`worker.LoadState`)은 `New`와 **다르게** 읽는다(Clean: 앞의 `..`를 남겨 `base/real/state`를 본다): main의 동작이고 위 "3차 리뷰 L2"에 적었다.
- **절대 경로 안의 `link/..`은 main처럼 다른 code가 글자로 접는다.** `filepath.Join`(`openDesk`·`ReadStatus`·`repoDir`·`LoadSigner`·`LoadState`)은 `base/link/../store`를 `base/store`로 접는다. 3차는 절대 경로를 건드리지 않았다(`TestTheStoreTakesAnAbsoluteDirectoryAsGiven`, `an absolute directory is taken as given`). 4차도 그대로다.
- 상대 경로가 main과 다르게 답하는 **안정된** 철자의 전부는 위 "main과 다르게 답하는 철자" 표이고, "없음"이 아닌 실패·지워진 작업 directory·너무 긴 경로는 그 아래 둘째 표다(5차). 접은 경로만 있으면(1차 H1의 꼴) "기록 없음"이다: 어느 쪽도 읽지 않지만, 사용자에게 왜 없는지는 말하지 않는다.
- guard는 받아들이는 순간의 일치를 확인할 뿐이다. 받아들인 뒤 directory가 바뀌는 것(검사와 사용 사이의 시간차)은 막지 않는다: 이 guard는 같은 글자를 읽는 소비자끼리의 일치를 위한 것이지 보안 경계가 아니다. 5차가 닫은 M6는 그 시간차가 아니라 "비교를 건너뛴 경로가 뒤로 넘어가는 것"이었다.
- Windows에서는 `os.Stat("missing\\..\\state")`가 OS의 글자 정리로 성공할 수 있어 `a missing element before ..`의 답이 다를 수 있다. 실행은 macOS에서만 했다(`GOOS=windows`는 `go vet`만). Windows는 ADR-016 제한 17대로 지원 범위 밖이다.

### 3차 변경이 영향을 줄 수 있는 통합 test (Docker, orchestrator가 돌린다)
3차의 변경은 상대 directory 인자에만 닿는다. 통합 test는 `t.TempDir()` 등 절대 경로로 store·state를 연다: 그 경로는 받은 그대로 지나므로 동작이 바뀌지 않아야 한다. `Open`·`openDesk`·`ReadStatus`를 지나는 것: `internal/configrepo/restore_integration_test.go` `TestBackupRestore`(`Open`; `git.ok`의 `<commit>:<path>` 단언은 `OK`가 main과 같아 M1의 실패가 없어야 한다), `service_integration_test.go`(`setup`의 `Open`), `worker_integration_test.go`·`rollback_integration_test.go`·`revision_files_integration_test.go`·`events_integration_test.go`(store를 연다), `internal/gatesmoke/harness_integration_test.go`·`smoke_integration_test.go`(가상 Worker 둘의 `config` 명령: 절대 경로), `internal/worker`의 통합 test(`followConfig` → `New`: main과 같다), `cmd/controlplane/audit_integration_test.go`(serve의 `--config-dir`: 절대 경로).

### AGENTS.md의 high-risk 목록에 드는가 (3차 결정 6)
orchestrator의 판단(들지 않는다)에 동의한다. 근거: `New`·`LoadSigner`·`LoadState`·`keyfile`·서명·인증·session 처리는 바뀌지 않았다. 바뀐 것은 명령 셋과 `Open`이 상대 인자를 절대로 만드는 자리와, 두 읽기가 다를 때의 거부뿐이다. `Open`의 guard는 서명 key를 읽지도 쓰지도 않는다: `LoadSigner`와 **같은 directory를 쓰게** 할 뿐이다(2차 Codex가 high-risk로 분류한 이유 — signer와 store의 짝이 바뀌는 것 — 는 `Locate`를 거두어 없어졌고, 3차의 test가 짝이 갈릴 수 있는 두 경우를 거부로 고정한다). db/migrations·.github·scripts·policies·prompts·AGENTS.md·CLAUDE.md·공개 계약은 건드리지 않았다. 5차의 변경도 같다: `keyfile.CheckDir`는 main의 `prepareRoot`가 이미 같은 root에 부르던 검사이고 부르는 자리만 앞당겼다; 서명 key의 읽기·쓰기·인증은 바뀌지 않았다; `statRoot`는 비공개 변수이고 제품 code의 값은 `os.Stat`뿐이다. 4차 Codex reviewer는 "key 읽기·서명·인증을 바꾸는 수정이면 high-risk를 다시 본다"고 했는데 5차의 수정은 그것을 바꾸지 않는다. 판정은 reviewer와 orchestrator가 한다.

## 2차에 있었던 일 (commit `be8c85e`; 3차에서 거둔 것)
2차는 1차 리뷰(H1·M1·M2·L1–L3)를 재현해 확인하고 고쳤다. 확인한 것은 지금도 맞다:
- **H1** 재현: 작업 directory가 link(`alias -> real/child`)를 지나 들어간 곳이고 `../state`를 주면, OS는 `real/state`(없음)를 읽는데 `filepath.Abs`는 `alias/..`를 글자로 접어 `base/state`(다른 state)를 고른다. 1차 code에서 `ReadStatus`·`Diff`가 그 state의 기록을 읽고(`+the decoy's line`), `Resolve`가 그 state의 lock을 기다렸다: [r2_before_fix_h1_configsync.txt](r2_before_fix_h1_configsync.txt). `configsync.New`도 main에서 같은 `Abs`를 써 같은 상황에서 기록을 `base/state`에 둔다: [r2_before_fix_new_configsync.txt](r2_before_fix_new_configsync.txt) (3차에서는 이것을 고치지 않고 위 "알려진 한계"로 적는다).
- **M1** 재현(Docker 없이 git의 종료 code로): `git cat-file -e <commit>:<없는 path>`는 128로 끝나고 main의 `OK`는 그것을 `(false, nil)`로 보므로 1차의 `OK`(1만 "아니오")는 `TestBackupRestore`의 삭제 단언을 깼을 것이다: [r2_m1_git_exit_codes.txt](r2_m1_git_exit_codes.txt). 2차에서 `gitexec.go`를 main으로 되돌렸고 3차도 그대로다.
- **M2** 재현, 보고 그대로: 1차는 `open`(내부)에서 절대 경로로 만들어 공개 `Open`의 `prepareRoot`·`findGitleaks`가 상대 이름을 썼다. 공개 `Open(ctx, "plain")`은 scanner self-test에서 `gitleaks did not finish (exit status 1)`로 실패한다: [r2_before_fix_configrepo_open_plain.txt](r2_before_fix_configrepo_open_plain.txt). link를 지난 작업 directory에서는 `stat <tmp>/…/store/scanner: no such file`로 실패한다: [r2_before_fix_configrepo_open.txt](r2_before_fix_configrepo_open.txt). 2차에서 정규화를 `Open`의 맨 앞으로 옮겼고 3차도 그 자리다.
- **L1** 결정(그대로 둔다: 명령의 오류는 사용자 터미널에만 간다), **L2**(`TestOKTellsNoFromNoRepository` 삭제), **L3**(1차 README의 정정, 아래), Antigravity 1–4(`OK`를 되돌려 사라졌다; 4는 아래 "열린 후속").

2차가 고른 방법은 **`gitexec.Locate`**였다: 상대 경로를 `os.Getwd()`에 이어 붙이고 마지막 요소를 뗀 부모를 `filepath.EvalSymlinks`로 풀어(없는 부모는 있는 가장 긴 앞부분까지) "OS가 읽는 directory"를 고르는 함수. `openDesk`·`ReadStatus`·`configrepo.Open`과 **`configsync.New`**에 썼다. 2차의 test는 통과했고(`r2_after_fix_*`), 빌드·vet(세 OS)·gofmt·7개 package test가 통과했다(`r2_go_*`). 그 출력 파일은 그대로 두었다.

2차 리뷰: 새 문맥의 Claude Code reviewer는 PASS(low 넷: `alias/.`가 link 검사를 지남, 없는 요소 뒤의 접힌 경로, update 뒤 directory가 바뀜, push된 commit의 author e-mail에 계정·host 이름이 있음. 3차 README는 셋이라 적었다: 3차 리뷰 L3로 고쳤다). Codex CLI는 FAIL: H2(`Locate`가 고른 directory가 `LoadSigner`·`LoadState`·`New`의 글자 접기와 어긋나 signer와 store, 등록과 설정의 짝이 바뀐다), H3(없는 요소 뒤의 `..`을 `Locate`도 접어 다른 directory를 쓴다; 절대 `base/absent/../store`를 main은 거부하고 2차는 받는다), M3(`within` 검사가 풀린 부모와 안 풀린 마지막 요소를 비교해 겹침을 놓친다), M4(기존 Worker가 upgrade 뒤 다른 directory를 본다), M5(`alias/.`), L4, L5. 지적은 모두 맞았다(위 표).

**왜 거두었는가**(orchestrator의 3차 결정): 한 package에서만 "OS가 읽는 대로" 풀면 같은 명령줄 directory를 쓰는 다른 모든 소비자(등록, 인증서, signer, 뒤의 task의 dirlock)와 어긋난다. 그 소비자들은 쓴 그대로를 두고 글자로 접는다. 또 돌아가는 Worker의 directory(`New`), state/sync 분리 검사, 마지막 link 검사까지 바꿨다. 이 결함(명령 셋이 git에 상대 경로를 넘기는 것)에 비해 너무 큰 변경이다. 3차는 `Abs`로 접되 OS의 읽기와 다르면 거부하는 작은 변경으로 바꿨다.

### 2차 README의 정정 (L5의 1–5·7)
2차 README에 적었던 문장 가운데 리뷰가 틀렸다고 한 것을 바로잡는다(2차 README 자체는 이 문서로 대체되었고, 그 출력 파일은 그대로 있다).
1. "없는 부분에는 link가 없다, 나머지는 쓴 그대로 잇는다" → 틀렸다. `filepath.Join`이 그 나머지를 접는다: `missing/../alias/../state`처럼 없는 부분 뒤의 `..`이 있는 directory로 되돌아가면 link를 만난다(H3). 3차에는 그 함수가 없다.
2. "link 검사(`realDir`, `os.OpenRoot`, 기록의 mark)는 그대로다" → 틀렸다. `alias/.`는 `Locate`가 `alias`를 풀어 `realDir`의 거부를 지났고(M5), `within`의 비교도 바뀌었다(M3). 3차에서 `New`를 되돌려 둘 다 main의 동작이다.
3. "lock은 정규화 뒤, 어떤 쓰기보다 앞에 잡는다" → 명령(`openDesk`)에만 맞다. `New`는 directory를 만들고 `where.json`을 쓴 뒤 `Once`에서 lock을 잡는다(`sync.go`). 3차도 이 문장은 명령에 대해서만 말한다: `absStateDir`는 `lockDir`보다 앞이고, `absRoot`는 `prepareRoot`보다 앞이다.
4. "`context/ACTIVE_TASKS.yaml`, `context/HANDOFF.md`, `context/PROJECT_STATUS.md`는 건드리지 않았다" → 구현 세션의 commit에 대해서만 맞다. PR 전체(`9d7bb02` 이후)에서는 orchestrator가 그 셋을 고쳤다. 3차 구현 세션도 그 셋을 건드리지 않았다(위 "3차: 고친 것"의 표가 구현 세션의 변경 전부다).
5. "2차 파일(`r2_*`)에는 명령과 exit code를 적었다" → 빌드·vet·gofmt 파일(`r2_go_build.txt`, `r2_go_vet*.txt`, `r2_gofmt.txt`)에만 적었고, test 출력 파일(`r2_before_fix_*`, `r2_after_fix_*`, `r2_go_test.txt`, `r2_m1_git_exit_codes.txt`)에는 Go의 결과 줄만 있고 shell의 exit code가 없다. 그 파일들의 exit code는 2차 README의 표에 적은 것(1·1·1·1·0·0·0·0·0·0)이 전부이고, 파일 자체에는 더하지 않았다(2차의 출력을 그대로 둔다). 3차의 `r3_*` 파일에는 모두 적었다.
7. "1차 리뷰의 지적을 고쳤다" → 보고된 재현(H1의 `../state`, M1, M2의 `plain`)은 2차에서 닫혔지만, directory 해석의 보장 일반은 닫히지 않았었다(H2·H3). 3차는 보장을 넓히는 대신 좁혔다: 상대 경로는 두 읽기가 같을 때만 쓰고 아니면 거부한다. 그 밖은 "알려진 한계"다.

### 열린 후속 (한 것이 아니다): `Git.OK`가 "아니오"와 "물을 수 없었다"를 구분하는 것
1차에 `OK`가 종료 code 1만 "아니오"로 보게 바꿨다가 2차에 되돌렸다. 이유: 보고된 결함은 directory가 맞으면 고쳐지고, 공유 helper의 의미를 모든 호출자에 대해 바꾸는 것이며, `cat-file -e`에 revspec(`<commit>:<path>`, `<id>^{commit}`, `HEAD`)을 주면 "아니오"도 128이라서 `TestBackupRestore`의 삭제 단언이 깨졌고(M1), `Syncer.ensureApplied`가 object가 깨진 저장소를 다시 받는 대신 실패하게 된다(Antigravity 3). 그래도 환경의 고장(저장소 없음)이 "revision이 없다"는 판단으로 둔갑하는 것은 그대로 남아 있다. 제안: `repo.has`(Worker, 제품 code의 유일한 호출자)만 바꾼다 — `cat-file -e <40-hex>`에 한해 1은 "없다", 128은 오류. 또는 `OK`에 "1만 아니오" 변형을 따로 두고 호출자가 고른다. 공용 `OK`의 의미를 바꾼다면 아래 호출자를 모두 고친 뒤 통합 test(`TestBackupRestore`)까지 돌린다.

| 호출자 | 인자 | "아니오"의 종료 code | 128이 나는 경우 |
|---|---|---|---|
| `internal/worker/configsync/repo.go:70` `repo.has` ← `manage.go` `desk.theirs` | 기록의 commit id(40-hex) | 1 | 저장소 없음·깨짐(명령은 `repo.ensure`를 부르지 않는다), id가 40-hex가 아님 |
| 같은 `repo.has` ← `sync.go` `Syncer.ensureApplied` | 기록의 commit id | 1 | `ensure`가 `HEAD`만 보므로 `objects/`가 없거나 object가 깨진 경우 |
| `internal/configrepo/git.go:110` `git.ok` | 넘겨받은 그대로 | | test에서만 쓴다 |
| `internal/configrepo/helpers_test.go:245` `inRepo` | 40-hex | 1 | |
| `internal/configrepo/store_test.go:494, 497` | 40-hex (quarantine view) | 1 | 오류를 버린다(`ok, _ :=`) |
| `internal/configrepo/worker_integration_test.go:116` `unpack` | 40-hex와 `<commit>:<path>` | 1 / **128** | 없는 path |
| `internal/configrepo/worker_integration_test.go:225` | `<id>^{commit}` | **128** | 없는 object |
| `internal/configrepo/restore_integration_test.go:871` | `<commit>:claude/settings.json` | **128** (지워진 파일) | M1 |

(종료 code는 [r2_m1_git_exit_codes.txt](r2_m1_git_exit_codes.txt)로 확인한 것이다.)

## 1차 README의 정정 (2차 L3)
1차에 적은 문장 가운데 리뷰가 틀렸거나 근거가 없다고 한 것을 바로잡는다. 1차의 출력 파일은 그대로 두었다.
- "`configrepo`의 `ok`는 test 셋뿐이고 모두 올바른 id로 묻는다" → 틀렸다. `restore_integration_test.go:871`은 `<commit>:<path>`로, `worker_integration_test.go:225`는 `<id>^{commit}`으로 묻고, 둘 다 "아니오"가 128이다(위 표).
- "`configsync`의 두 호출자는 `repo.ensure`가 저장소를 먼저 만든 뒤 묻는다" → `ensureApplied`만 그렇다. `desk.theirs`(명령)는 `ensure` 없이 저장소를 연다.
- "상대 `--config-dir`로 띄운 Control Plane은 … `open`에서 `Abs`로 고쳤다" → 1차의 고침은 공개 `Open`을 고치지 못했다(M2). 2차에서 `Open`으로 옮기고 공개 입구를 실제 gitleaks로 test했다. 3차도 그 자리다.
- "첫 저장소를 만드는 `git symbolic-ref`부터 실패하고" → 근거 없는 추정이었다. 저장한 출력은 `bundle.invalid`만 보여 주고 어느 git 호출이 실패했는지는 밝히지 않는다.
- "`TestStagingIsBounded` … 나머지 실패 9개는 모두 gitleaks" → [go_test_configrepo.txt](go_test_configrepo.txt)의 최상위 실패는 **9개**이고 그중 `TestStagingIsBounded` 1개, gitleaks 부재 **8개**다. `TestStagingIsBounded`는 그 뒤 main(#40)이 고쳤고 2차·3차의 전체 실행에서 통과한다.
- 빈 출력 파일(`go_build.txt`, `go_vet.txt`, `gofmt.txt`)은 exit code를 담지 않았다.
- "계정 이름이 없다" → 이 PC의 계정 이름은 없지만 Go module 경로의 공개 저장소 소유자 이름은 있다. 위 머리말에 그렇게 적었다.
- 1차의 "결정: `gitexec.OK`가 128을 '없다'로 보고하지 않게 했다"는 2차에서 되돌렸다(위 "열린 후속").

## 1차 기록 (2026-12-22, commit `12d21aa`)
### 1차에 바꾼 것
`manage.go` `openDesk`와 `status.go` `ReadStatus`에 `filepath.Abs`, `gitexec.go` `OK`가 종료 code 1만 "아니오"로, `configrepo/store.go` `open`에 `filepath.Abs`. test 셋(`configsync/relative_test.go`, `gitexec/relative_test.go`, `configrepo/relative_test.go`). 이 가운데 3차에 남은 것은 `openDesk`·`ReadStatus`의 `Abs`(guard가 붙었다)와 `configsync/relative_test.go`의 1차 test다.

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
- **독립 검증.** 3차·4차·5차의 모든 검증도 구현한 세션이 했다. reviewer의 판정은 이 기록 뒤에 온다.
- **작업 tree 밖의 scratch copy.** 이 세션의 sandbox가 clone 밖(`$TMPDIR`, `/tmp`)에 쓰는 것을 허락하지 않아, 3차의 재현은 clone 안에서 제품 파일을 임시로 바꾸고 되돌려서 했다(위 표의 "상태" 열). 4차의 "고치기 전"은 test를 먼저 쓰고 3차의 제품 code 그대로 돌린 것이라 되돌릴 것이 없었다. 5차의 "고치기 전"도 test를 먼저 쓰고 4차의 제품 code(+ `statRoot` seam만)로 돌린 것이다.
- **시간에 기댄 M6 재현.** reviewer의 "1ms 뒤에 directory를 만드는" 방식은 되풀이하지 않았다: seam으로 결정론적으로 재현했다. `controlplane serve`를 process로 띄운 M6 재현도 하지 않았다.
- **둘째 철자 표의 `Open` 쪽과 Linux.** "없음"이 아닌 실패·지워진 작업 directory·긴 경로는 configsync에서만, macOS에서만, 임시 probe로 돌렸다(`Open`은 code로 읽었다). reviewer가 본 "helper는 지나고 ledger 읽기에서 `ENAMETOOLONG`"인 길이는 찾아 돌리지 않았다. 경로 길이의 한계는 OS·파일 시스템마다 다르다.
- **`controlplane serve`를 process로 띄운 M1 재현.** library 수준에서 `LoadSigner` → `Open`을 같은 순서로 불렀다(`cmd/controlplane/main.go:487-491`에는 끼어들 seam이 없다). 소비자 표의 `cmd/worker` 쪽 읽기(등록·실행)는 code를 읽어 분류했고 돌려 보지는 않았다.
- **Docker 통합 test**(`TestBackupRestore` 포함)는 이 세션이 닿지 못한다. orchestrator가 돌린다(위 "영향을 줄 수 있는 통합 test").
- **실제 두 Mac에서의 재실행.** 고친 binary로 gate smoke를 다시 돌리지 않았다.
- **`cmd/worker`·`cmd/controlplane`을 지나는 test.** 명령 수준에서 충돌 상태를 만들려면 서명된 revision을 내는 가짜 Control Plane이 필요하고 그것은 `configsync`의 내부 test 도우미에만 있다. 명령은 `--state-dir`의 값을 그대로 library에 넘기고(`cmd/worker/config.go`), serve는 `--config-dir`의 값을 `LoadSigner`와 `Open`에 그대로 넘긴다(`cmd/controlplane/main.go:487-495`): 3차의 H2 test는 그 두 호출을 library 수준에서 같은 순서로 한다.
- `config history`·`rollback`은 state directory에서 등록 정보만 `os` 호출로 읽고 Control Plane에 묻는다: git을 부르지 않는다. 상대 경로 test는 더하지 않았다(`history`가 쓰는 `ReadStatus`는 덮인다).
- M3·M4·M5는 code를 읽어 확인했고 돌려 보지는 않았다(`New`를 되돌려 그 code가 없다).
- Linux·Windows에서의 실행(`go vet`만), 다른 git 버전, 이 PC의 git·gitleaks 버전 기록.
- L2는 재현하지 않았다(test를 지웠다). Antigravity 3은 code로만 확인했다.
