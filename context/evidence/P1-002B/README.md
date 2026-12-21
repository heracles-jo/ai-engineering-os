# P1-002B 증거

- Task: P1-002B Control Plane이 git의 version을 확인한다 · 결정: [ADR-028](../../../docs/adr/ADR-028.md) (제안, 사용자 승인 전) · 날짜: 2026-12-21
- branch `agent/P1-002B-1`, base main `a6b2c85`. push와 PR은 하지 않았다: CI(self-hosted runner)에서는 돌지 않았다.
- 환경: macOS arm64, Go 1.27.5, git 2.56.1, gitleaks 8.30.1, PostgreSQL 18.7(digest 고정 container), Docker 29.6.2. Linux는 arm64 container: Debian 13(git 2.47.3), Ubuntu 22.04(git 2.34.1), Alpine 3.16(git 2.36.6), Debian 12(git 2.39.5).
- 모든 검증은 구현한 같은 세션이 했다. **독립 검증이 아니다.**
- 이 directory의 출력에는 password, token, private key가 없다. 실제 binary의 출력에서 서명 key의 id와 public key는 뺐고(`<id>`, `<public key>`), 임시 directory의 경로는 `<tmp>`로 바꿨다. test의 database 주소는 닿지 않는 주소(`127.0.0.1:1`)이고 password가 없다. probe와 변형 검사의 script는 저장소에 넣지 않았다: probe script는 출력 파일의 머리에, 변형이 바꾸는 글자는 출력 파일의 끝에 있다.

## 수용 기준과 증거
수용 기준(ACTIVE_TASKS): "Control Plane이 뜰 때 git의 version을 확인하고 2.38보다 낮으면 이유를 말하고 뜨지 않는다(설정 저장소를 쓰지 않는 구성이면 경고). Worker가 쓰는 git에도 같은 조건이 필요한지 정한다".

| 기준 | 증명한 것 | 계층 |
|---|---|---|
| 뜰 때 git의 version을 확인하고, 낮으면 뜨지 않는다 | `TestServeRefusesAnOldGit`(가짜 git이 2.34.1, 2.37.7, 2.38.0.rc0을 말한다: `serve --config-dir`와 `AEOS_CONFIG_DIR` 양쪽이 오류로 끝나고 저장소의 directory에 아무것도 만들지 않는다), `TestOpenRefusesAGitThatIsTooOld`(진짜 gitleaks를 둔 채로: git만이 저장소를 막는다), `TestRequire`. 실제 binary: 가짜 git([binary_refusal.txt](binary_refusal.txt)), **실제 git 2.34.1**(Ubuntu 22.04 container, [linux_container.txt](linux_container.txt) 2번) | 명령, 저장소, gitexec, binary |
| 이유를 말한다(무엇이 필요하고 무엇을 찾았는지) | 위의 test가 오류에서 `git 2.38.0 or newer is required`, 실행 파일의 경로, `is git 2.34.1`, `file mode`를 찾는다. 실제 문장은 [binary_refusal.txt](binary_refusal.txt) | 명령, binary |
| 읽을 수 없으면 거부한다 | `TestParseVersion`(읽는 꼴과 읽지 않는 꼴의 표), `TestRequire`·`TestOpenRefusesAGitThatIsTooOld`(version이 없는 출력, 빈 출력, 둘째 줄의 version, version을 말하고 실패한 git, 없는 실행 파일), `TestServeRefusesAnOldGit`(`git version unknown`) | gitexec, 저장소, 명령 |
| 정상 version은 통과한다 | `TestOpenRefusesAGitThatIsTooOld`의 뒤쪽(가짜 git이 2.38.0, 2.47.3, Apple의 것, Windows의 것을 말하면 저장소가 열린다), `TestServeRefusesAnOldGit`의 끝(2.38.0이면 git 확인을 지나 다음에 필요한 gitleaks에서 멈춘다), `TestRequire`("the git of this host"), 그리고 진짜 git으로 저장소를 여는 기존 test 전부(`make check`, `make test-integration`). 실제 git 2.39.5의 container에서 server가 git 확인을 지난다([linux_container.txt](linux_container.txt) 2번) | 저장소, 명령, binary |
| 설정 저장소를 쓰지 않는 구성이면 경고 | `TestServeWithoutTheStoreStartsWithAnOldGit`(server를 실제로 띄운다: 가짜 git 2.34.1이면 listen하고 `WARN` 한 줄, 2.47.3이면 경고 없음, git이 없으면 경고 없음). [binary_refusal.txt](binary_refusal.txt)의 마지막 | 명령, binary |
| git에 기대지 않는 명령은 막지 않는다 | `TestServeRefusesAnOldGit`의 앞쪽(`config init`과 `config rotate-key`는 가짜 git 2.34.1에서, `config show-key`는 git이 없는 PATH에서 된다) | 명령 |
| Worker에도 같은 조건이 필요한지 정한다 | **필요하지 않다**(ADR-028 결정 4). code: Worker는 `index-pack --stdin --fsck-objects`와 `ls-tree`를 쓴다(`internal/worker/configsync/repo.go`). 잰 것: 그 두 명령은 git 2.34.1·2.36.6·2.39.5·2.56.1에서 mode `100664`·`100600`·`0100644`·`100644`의 tree에 같은 답을 냈다([worker_git_probe.txt](worker_git_probe.txt)) | code, 실제 git 넷 |

## 실행한 명령과 결과
아래의 출력은 모두 이 branch의 commit과 같은 소스에서 돌린 것이다(`make check`, 통합 test, 계약 검사, 변형 검사, Linux는 `context/`의 기록과 이 파일을 쓰기 전에 돌렸다. 그 뒤에 바뀐 것은 `context/` 아래뿐이고, 그 뒤 `make docs-check`와 `gofmt -l`을 다시 돌렸다: [docs_check_after.txt](docs_check_after.txt)).

| 명령 | 결과 | 출력 |
|---|---|---|
| `GOFLAGS=-count=1 mise exec -- make check` (`-count=1`: cache에서 온 test 결과가 없다) | exit 0. `gofmt`(`fmt-check`)와 `go vet`은 이 target에 들어 있다(`go-check: fmt-check vet test build build-linux`). 기록 검사: 22 NOT_RUN, 7 PARTIAL, 1 PASSED | [make_check_local.txt](make_check_local.txt) |
| `GOFLAGS=-count=1 mise exec -- make test-integration` | exit 0 (`go vet -tags integration`, PostgreSQL 18.7 container, `ok` 17 package) | [test_integration_local.txt](test_integration_local.txt) |
| `mise exec -- make contract-breaking` | exit 0 (`buf breaking` 통과, REST는 "No changes detected": `origin/main` 대비) | [contract_breaking_local.txt](contract_breaking_local.txt) |
| 새 test만 `-v`로, 그리고 `go test -count=3 -race ./cmd/controlplane/ ./internal/gitexec/` | 모두 exit 0. race 없음 | [new_tests.txt](new_tests.txt) |
| 변형 검사 | 25건 모두 검출. 실행 뒤 바뀐 채 남은 소스 파일 0개 | [mutation_check.txt](mutation_check.txt) |
| 실제 binary, 가짜 git | `config init` exit 0, `serve --config-dir`·`AEOS_CONFIG_DIR` exit 1(2.34.1, `2.47.GIT`), 저장소 없는 `serve`는 뜨고 경고(SIGTERM 뒤 exit 0) | [binary_refusal.txt](binary_refusal.txt) |
| Linux container: 새 test의 binary(`gitexec`, `cmd/controlplane`의 `TestServe…`) | exit 0 (Debian 13, git 2.47.3, uid 1000) | [linux_container.txt](linux_container.txt) 1번 |
| Linux container: 실제 binary와 **실제 git** | Ubuntu 22.04(git 2.34.1): `serve --config-dir` exit 1, 위의 오류, directory에는 `keys`뿐. Debian 12(git 2.39.5): git 확인을 지나 `gitleaks is not installed`로 멈춘다(container에 gitleaks가 없다) | [linux_container.txt](linux_container.txt) 2번 |
| Worker의 git 명령을 version 넷에서 | 위 표 | [worker_git_probe.txt](worker_git_probe.txt) |
| 이미 저장된 `100664` tree를 찾는 명령 (runbook에 적은 것) | git 2.56.1: `git fsck`는 말이 없고 exit 0, `git fsck --strict`는 `warning`을 내고 exit 0, `git -c fsck.badFilemode=error fsck --strict`는 `error`를 내고 exit 1 | [fsck_probe.txt](fsck_probe.txt) |
| `gitleaks dir`(이 directory, `context/` 전체, 바꾼 code와 문서의 directory 여섯) | 여덟 번 모두 `no leaks found`, exit 0 | [gitleaks_scan.txt](gitleaks_scan.txt) |

## 변형 검사
확인을 하나씩 빼거나 틀리게 바꾸고 새 test를 돌려, 실패하는 test가 있는지 보았다([mutation_check.txt](mutation_check.txt): 변형의 이름, 실패한 test, 끝에 변형이 바꾼 글자).

- **`Open`에서 확인을 빼면** `TestOpenRefusesAGitThatIsTooOld`와 `TestServeRefusesAnOldGit`이 실패한다. 확인을 directory를 만든 뒤로 옮겨도 둘이 실패한다.
- 가장 낮은 version을 2.37이나 2.39로, 또는 2.38의 release candidate로 바꾸면 실패한다. 낮은 git을 받아들이게, 읽을 수 없는 version을 받아들이게, 실패한 git을 믿게 바꾸면 실패한다. 수의 비교(major, minor, patch, 방향), release candidate, 읽는 꼴(앞, 뒤, 수가 둘, 첫 줄)을 바꾸면 실패한다.
- 저장소 없는 server: 경고를 빼면, 경고 대신 멈추게 하면, git이 없는 host에도 경고하게 하면 `TestServeWithoutTheStoreStartsWithAnOldGit`이 실패한다.
- **처음 돌렸을 때는 25건 중 24건이었다**: 하나("git이 없는 host에도 경고")는 내가 쓴 변형이 compile되지 않아(쓰지 않는 import가 남았다) 아무것도 보이지 못했다. compile되게 고쳐 전부 다시 돌린 것이 보관한 출력이다.
- 변형 검사는 내가 고른 변형만 본다. 고르지 않은 것은 보지 않았다(예: 제한 시간에 걸린 `git version`, `ErrVersion`을 감싸지 않는 오류).

## 구현하면서 찾은 것
- **Worker는 표준이 아닌 mode를 어느 git에서도 보지 못한다**(ADR-028 한계 4). `ls-tree`가 정리한 mode를 찍기 때문이다. 이 변경이 만든 것이 아니고, 고치지 않았다. Worker는 tree의 mode를 파일에 옮기지 않는다(`apply.go`가 `0o644`로 만든다).
- `git fsck --strict`만으로는 저장된 `100664` tree에 exit 0이다(경고만). runbook에는 exit 1이 되는 명령을 적었다.
- ADR-014 한계 5의 "오래된 git에서는 모든 올리기가 거부된다(받아들이는 쪽으로 실패하지 않는다)"는 2.34.1에서 맞지 않았다. 그 문장 뒤에 ADR-028을 가리키는 구절을 더했다(승인된 ADR의 본문에 더한 것이다: 리뷰에서 본다).

## 검증하지 못한 것
- **독립 리뷰**, PR의 CI(self-hosted runner: Linux amd64, macOS). push 전이다.
- **Windows.** 가짜 git은 `/bin/sh` script다. `2.45.1.windows.1`을 읽는 것은 표 test만 본다.
- `TestOpenRefusesAGitThatIsTooOld`를 Linux에서(그 test는 진짜 gitleaks가 필요하고 container에 없다). Linux에서 돌린 것은 `gitexec`의 test와 `cmd/controlplane`의 `TestServe…`다.
- 실제 git 2.38.0 자체(경계). 잰 실제 git은 2.34.1, 2.36.6, 2.39.5, 2.47.3, 2.56.1이다. 2.38.0은 가짜 git이 말한 것이다.
- 2.38 전의 git으로 받아들인 revision(표준이 아닌 mode의 tree)을 Worker가 끝까지 적용하는 것. 잰 것은 Worker가 쓰는 git 명령 둘이다.
- Worker가 쓰는 다른 git 명령이 version마다 같은지(읽기만 했다).
- 답하지 않는 git이 PATH에 있을 때 뜨는 것이 얼마나 늦어지는지(ADR-028 한계 8).
- 실제 Control Plane host(Linux amd64)에서의 실제 binary.
