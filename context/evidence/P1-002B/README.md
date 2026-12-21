# P1-002B 증거

- Task: P1-002B Control Plane이 git의 version을 확인한다 · 결정: [ADR-028](../../../docs/adr/ADR-028.md) (제안, 사용자 승인 전) · 날짜: 2026-12-21
- branch `agent/P1-002B-1`. main `a6b2c85`에서 시작했고 **`dc950f2`에서 main `e996a77`(P1-004A, PR #21)을 합쳤다.** PR https://github.com/heracles-jo/ai-engineering-os/pull/28. commit: `782795a`(구현), `61c3300`(2차 commit: 독립 리뷰 1차의 결함 수정), `dc950f2`(main의 merge), `dabe88f`(3차: 독립 리뷰 2차의 결함 수정), 그 위의 증거 commit(이 파일이 든 commit: `context/` 아래만 바꾼다). push는 조정하는 세션이 한다: `dabe88f`와 증거 commit의 CI(self-hosted runner)는 이 파일을 쓸 때 돌지 않았다.
- 환경: macOS arm64, Go 1.27.5, git 2.56.1, gitleaks 8.30.1, PostgreSQL 18.7(digest 고정 container), Docker 29.6.2. Linux는 arm64 container: Debian 13(git 2.47.3), Ubuntu 22.04(git 2.34.1), Alpine 3.16(git 2.36.6), Debian 12(git 2.39.5), 그리고 `debian:12-slim`에 release tarball로 build한 git 여덟(2.36.6–2.38.0: 독립 리뷰 1차의 reviewer가 build한 것).
- 이 directory의 검증은 모두 구현한 세션이 했다. **독립 검증이 아니다.** 독립 리뷰 1차(Codex CLI, 새 문맥의 reviewer: 둘 다 `782795a`를 보았다)는 둘 다 FAIL이었다. 아래 "독립 리뷰 1차의 결함과 한 것"은 구현한 세션이 적은 것이고 reviewer의 판정이 아니다: 닫는 것은 그 reviewer가 고친 diff를 다시 보고 한다. 독립 리뷰 2차(같은 두 reviewer: 둘 다 `dc950f2`를 보았다)도 둘 다 FAIL이었다: "독립 리뷰 2차의 결함과 한 것".
- **출력 파일은 어느 commit의 것인가.** 3차에 더한 파일 넷([make_check_head.txt](make_check_head.txt), [serve_warning_count50.txt](serve_warning_count50.txt), [mutation_check_round3.txt](mutation_check_round3.txt), [integration_head.txt](integration_head.txt))은 merge 뒤의 `dabe88f`에서(변형은 그 tree의 사본에서), [gitleaks_scan_round3.txt](gitleaks_scan_round3.txt)와 [docs_check_head.txt](docs_check_head.txt)는 이 파일이 든 commit의 work tree에서(commit하기 전에) 돌린 것이다. **그 밖의 출력 파일은 2차 commit(`61c3300`)의 소스에서 돌린 것이고 main을 합치기 전이다**: 3차에 다시 돌리지 않았다. 1차의 출력은 git 이력(`782795a`)에 있다. 다시 돌리지 않고 그대로 둔 것은 제품 code에 기대지 않는 둘이다: [worker_git_probe.txt](worker_git_probe.txt), [fsck_probe.txt](fsck_probe.txt).
- 이 directory의 출력에는 password, token, private key가 없다. 실제 binary의 출력에서 서명 key의 id와 public key는 뺐고(`<id>`, `<public key>`), 임시 directory의 경로는 `<tmp>`로 바꿨다. test의 database 주소는 닿지 않는 주소(`127.0.0.1:1`)이고 password가 없다. 표식 문자열(`SYNTHETIC-MARKER-…`)은 test가 지어낸 글이고 비밀이 아니다. probe와 변형 검사의 script는 저장소에 넣지 않았다: probe script와 임시 test는 출력 파일의 머리나 끝에, 변형이 바꾸는 글자는 출력 파일의 끝에 있다.

## 수용 기준과 증거
수용 기준(ACTIVE_TASKS): "Control Plane이 뜰 때 git의 version을 확인하고 2.38보다 낮으면 이유를 말하고 뜨지 않는다(설정 저장소를 쓰지 않는 구성이면 경고). Worker가 쓰는 git에도 같은 조건이 필요한지 정한다".

| 기준 | 증명한 것 | 계층 |
|---|---|---|
| 뜰 때 git의 version을 확인하고, 낮으면 뜨지 않는다 | `TestServeRefusesAnOldGit`(가짜 git이 2.34.1, 2.37.7, 2.38.0.rc0을 말한다: `serve --config-dir`와 `AEOS_CONFIG_DIR` 양쪽이 오류로 끝나고, 저장소 directory의 파일이 앞뒤로 같다), `TestOpenRefusesAGitThatIsTooOld`(진짜 gitleaks를 둔 채로: git만이 저장소를 막는다), `TestARefusedOpenLeavesTheStoreAsItWas`(revision이 든 저장소의 모든 파일이 거부 앞뒤로 같다), `TestRequire`. 실제 binary: 가짜 git([binary_refusal.txt](binary_refusal.txt)), **실제 git** 2.34.1(Ubuntu 22.04)과 tarball로 build한 2.37.2·2.37.3·2.37.7·2.38.0.rc0([linux_container.txt](linux_container.txt) 2·3번) | 명령, 저장소, gitexec, binary |
| 이유를 말한다(무엇이 필요하고 무엇을 찾았는지) | `TestRequire`가 오류 문장 전체를 글자 그대로 견준다(필요한 version, 따옴표 안의 경로, 읽은 version 또는 정해진 실패 종류). 위의 test가 `git 2.38.0 or newer is required`, 끝 문장, `file mode`를 찾는다. 실제 문장은 [binary_refusal.txt](binary_refusal.txt) | gitexec, 명령, binary |
| 읽을 수 없으면 거부한다 | `TestParseVersion`(읽는 꼴과 읽지 않는 꼴의 표: 빈 마디가 든 꼬리 포함), `TestRequire`·`TestOpenRefusesAGitThatIsTooOld`(version이 없는 출력, 빈 출력, 둘째 줄의 version, version을 말하고 실패한 git, 없는 실행 파일, 실행 파일이 아닌 것, **답하지 않는 git**, 4 KiB를 넘게 쓰는 git), `TestServeRefusesAnOldGit` | gitexec, 저장소, 명령 |
| git이 쓴 것이 오류와 log에 나오지 않는다 (리뷰 1차 뒤에 더한 기준) | `TestRequireRepeatsNothingGitWrote`(표식 문자열과 제어 문자: 표준 출력, 표준 오류, 덧말, 꼬리, directory의 이름), `TestOpenRefusesAGitThatIsTooOld`, `TestServeRefusesAnOldGit`(기동 오류), `TestServeWithoutTheStoreStartsWithAnOldGit`(log). 실제 binary: [binary_refusal.txt](binary_refusal.txt)의 `fakenoise` | gitexec, 저장소, 명령, binary |
| 정상 version은 통과한다 | `TestOpenRefusesAGitThatIsTooOld`의 뒤쪽(가짜 git이 2.38.0, 2.47.3, Apple의 것, Windows의 것을 말하면 저장소가 열린다), `TestServeRefusesAnOldGit`의 끝(2.38.0이면 git 확인을 지나 다음에 필요한 gitleaks에서 멈춘다), `TestRequire`("the git of this host"), 그리고 진짜 git으로 저장소를 여는 기존 test 전부(`make check`, `make test-integration`). 실제 git 2.39.5(Debian 12)와 **tarball로 build한 2.38.0**의 container에서 server가 git 확인을 지난다([linux_container.txt](linux_container.txt) 2·3번) | 저장소, 명령, binary |
| 설정 저장소를 쓰지 않는 구성이면 경고 | `TestServeWithoutTheStoreStartsWithAnOldGit`(server를 실제로 띄우고 log를 record마다 읽는다: 가짜 git 2.34.1이면 `control plane listening` record까지 나아가고(그 record는 bind보다 먼저 남는다: test는 bind의 성공을 보지 않는다) 그 경고의 record가 정확히 하나이며 그 record의 level이 `WARN`이고 `error`가 글자 그대로 맞다. 2.47.3이면 그 record가 없고, git이 없어도 없다. 같은 log의 다른 경고는 세지 않는다. git은 한 번, version만 묻는다. `AEOS_CONFIG_DIR`가 있어도 `--config-dir=`면 저장소 없이 뜬다: 3차에 고친 test다). [binary_refusal.txt](binary_refusal.txt)의 뒤쪽 | 명령, binary |
| git에 기대지 않는 명령은 막지 않는다 | `TestServeRefusesAnOldGit`의 앞쪽: 실행될 때마다 기록을 남기는 가짜 git(2.34.1)을 PATH에 두고 `config init`, `rotate-key`, `show-key`를 돌린다. 셋 다 되고 **기록이 없다**. 같은 가짜 git이 `serve`에서는 `git … version` 한 줄을 남긴다. `show-key`는 git이 없는 PATH에서도 된다 | 명령 |
| 확인한 git을 계속 쓴다 (리뷰 1차 뒤에 더한 기준) | `TestTheStoreRunsTheGitItChecked`: 저장소를 연 뒤 PATH의 앞에 기록을 남기는 다른 git을 둔다. 저장소는 revision을 받고 게시하고 읽으며, 그 git은 한 번도 실행되지 않는다 | 저장소 |
| Worker에도 같은 조건이 필요한지 정한다 | **필요하지 않다**(ADR-028 결정 4). code: Worker가 받은 pack의 mode를 보는 길은 `index-pack --stdin --fsck-objects`와 `ls-tree`다(`internal/worker/configsync/repo.go`). 잰 것: 그 두 명령은 mode `100664`·`100600`·`0100644`·`100644`의 tree에 git 2.34.1·2.36.6·2.39.5·2.56.1에서 같은 답을 냈고([worker_git_probe.txt](worker_git_probe.txt)), tarball로 build한 여덟(2.36.6–2.38.0)에서도 같았다([boundary_probe.txt](boundary_probe.txt)). 재지 않은 것: 다른 mode, 다른 version, Worker의 다른 git 명령 | code, 실제 git 열둘 |

## 실행한 명령과 결과
아래의 출력은 모두 2차 commit(`61c3300`)과 같은 소스에서 돌린 것이다. **main을 합치기 전이다**: 합친 뒤의 head에서 돌린 것은 아래 "merge 뒤의 head에서 다시 돌린 것"에 있다(이 표의 것 가운데 거기서 다시 돌린 것은 `make check`, `make test-integration`, `make contract-breaking`, `make docs-check`, `gitleaks`다). (`make check`, 통합 test, 계약 검사, 변형 검사, binary, Linux는 `context/`의 기록과 이 파일을 쓰기 전에 돌렸다. 그 뒤에 바뀐 것은 `context/` 아래뿐이고, 그 뒤 `make docs-check`, `gofmt -l`, `go vet`을 다시 돌렸다: [docs_check_after.txt](docs_check_after.txt)).

| 명령 | 결과 | 출력 |
|---|---|---|
| `GOFLAGS=-count=1 mise exec -- make check` (`-count=1`: cache에서 온 test 결과가 없다) | exit 0. `ok` 18줄. `gofmt`(`fmt-check`)와 `go vet`은 이 target에 들어 있다(`go-check: fmt-check vet test build build-linux`). 기록 검사: 22 NOT_RUN, 7 PARTIAL, 1 PASSED | [make_check_local.txt](make_check_local.txt) |
| `GOFLAGS=-count=1 mise exec -- make test-integration` | exit 0 (`go vet -tags integration`, PostgreSQL 18.7 container, `ok` 17 package) | [test_integration_local.txt](test_integration_local.txt) |
| `mise exec -- make contract-breaking` | exit 0. `buf breaking` 통과, REST는 "No breaking changes to report, but the specs are different": 이 branch는 `api/`를 바꾸지 않는다(`git diff a6b2c85 -- api/`가 비어 있다). 그 사이 `origin/main`이 `e996a77`(P1-004A)로 나아가 spec이 달라진 것이다 | [contract_breaking_local.txt](contract_breaking_local.txt) |
| `make docs-check` (기록을 쓴 뒤) | exit 0 (22 NOT_RUN, 7 PARTIAL, 1 PASSED). `gofmt -l`은 파일을 내지 않고 `go vet`은 exit 0 | [docs_check_after.txt](docs_check_after.txt) |
| 새 test만 `-v`로, 그리고 `go test -count=3 -race ./cmd/controlplane/ ./internal/gitexec/` | 모두 exit 0. race 없음(`internal/configrepo`의 새 test 셋도 `-race`로 한 번) | [new_tests.txt](new_tests.txt) |
| 변형 검사 | 41건 모두 검출(macOS). 그 가운데 `internal/gitexec`의 파일을 바꾸는 26건은 Linux container에서도 모두 검출. 실행 뒤 바뀐 채 남은 소스 파일 0개 | [mutation_check.txt](mutation_check.txt) |
| 실제 binary, 가짜 git | `config init` exit 0. `serve --config-dir`·`AEOS_CONFIG_DIR` exit 1(가짜 git이 2.34.1, 2.37.3, `2.38.0.RC1`, `2.47.GIT`, `2.38.0.windows.`를 말할 때, 표식과 제어 문자를 쓰고 실패할 때: 출력에 표식도 제어 문자도 없다). 저장소 없는 `serve`는 뜨고 경고(SIGTERM 뒤 exit 0). 답하지 않는 git: 저장소를 주면 10.1초 뒤 exit 1, 저장소 없이는 약 10초 뒤 listen | [binary_refusal.txt](binary_refusal.txt) |
| Linux container: test의 binary(`gitexec` 전부, `cmd/controlplane`의 `TestServe…`) | exit 0 (Debian 13, git 2.47.3, uid 1000) | [linux_container.txt](linux_container.txt) 1번 |
| Linux container: 실제 binary와 **실제 git** | Ubuntu 22.04(git 2.34.1)와 tarball의 build 2.37.2·2.37.3·2.37.7·2.38.0.rc0: `serve --config-dir` exit 1, 위의 오류, directory에는 `keys`뿐. Debian 12(git 2.39.5)와 tarball의 build 2.38.0: git 확인을 지나 `gitleaks is not installed`로 멈춘다(container에 gitleaks가 없다) | [linux_container.txt](linux_container.txt) 2·3번 |
| 경계를 다시 잰 것: tarball로 build한 git 여덟에 Control Plane의 명령과 Worker의 두 명령 | `100664` tree: 2.36.6·2.37.0·2.37.1·2.37.2는 받고 2.37.3·2.37.7·2.38.0.rc0·2.38.0은 거부한다. Worker의 두 명령은 여덟 모두 받고 `ls-tree`는 `100644`를 찍는다. binary는 reviewer가 build했고 이 실행은 구현한 세션의 pack과 script다 | [boundary_probe.txt](boundary_probe.txt) |
| git의 release note | 같은 고침이 2.37.3과 2.38.0에 적혀 있다 | [relnotes.txt](relnotes.txt) |
| Worker의 git 명령을 배포판의 version 넷에서 (1차의 것) | 위 표 | [worker_git_probe.txt](worker_git_probe.txt) |
| `scripts/ci-preflight.sh`와 제품이 같은 출력에 내는 답 | release의 이름에서는 같다. 다른 줄이 아홉이다(ADR-028 한계 6의 표) | [preflight_compare.txt](preflight_compare.txt) |
| 표준이 아닌 mode의 tree로의 rollback (저장소에 넣지 않은 임시 test) | git 2.56.1: 올리기는 거부(`bundle.invalid`), 같은 tree가 이미 저장소에 있으면 그 revision으로의 rollback은 받아들여지고 새 head의 tree가 그 tree다 | [rollback_probe.txt](rollback_probe.txt) |
| 이미 저장된 `100664` tree를 찾는 명령 (runbook에 적은 것, 1차의 것) | git 2.56.1: `git fsck`는 말이 없고 exit 0, `git fsck --strict`는 `warning`을 내고 exit 0, `git -c fsck.badFilemode=error fsck --strict`는 `error`를 내고 exit 1 | [fsck_probe.txt](fsck_probe.txt) |
| `gitleaks dir`(이 directory, `context/` 전체, 바꾼 code와 문서의 directory 여섯) | 여덟 번 모두 `no leaks found`, exit 0 | [gitleaks_scan.txt](gitleaks_scan.txt) |

## merge 뒤의 head에서 다시 돌린 것 (3차: `dabe88f`)
`dc950f2`는 `61c3300`에 main `e996a77`(P1-004A, PR #21)을 합친 commit이다. **구현한 세션은 그 commit에서 검증을 다시 돌려 기록하지 않았다**(위 표의 출력은 모두 merge 전의 것이다). 그 commit의 실패는 독립 리뷰 2차의 두 reviewer가 찾았다: `TestServeWithoutTheStoreStartsWithAnOldGit`이 main에서 온 event listener의 `WARN` 때문에 대부분 실패한다(새 문맥의 reviewer의 보고: `make check` exit 2, 20번 중 15번 FAIL). 아래는 그것을 고친 `dabe88f`의 work tree에서, commit하지 않은 변경이 없는 채로 구현한 세션이 돌린 것이다(macOS arm64, Go 1.27.5, git 2.56.1. 다른 세션들 때문에 host의 부하가 높았다). **독립 검증이 아니다.** `dabe88f`가 `dc950f2`에서 바꾼 것은 test 파일 셋(`cmd/controlplane/main_test.go`, `internal/gitexec/version_test.go`, `internal/configrepo/hardening_test.go`)과 문서·기록이다: 제품 code는 바꾸지 않았다(`git diff --stat dc950f2 dabe88f`).

| 명령 | 결과 | 출력 |
|---|---|---|
| `GOFLAGS=-count=1 mise exec -- make check` | exit 0. `ok` 19줄(`go test`의 package 18개와 contract-check의 `api` 한 번 더: `internal/events`가 main에서 왔다). 기록 검사: 21 NOT_RUN, 8 PARTIAL, 1 PASSED. build에 박힌 commit은 `dabe88f`다 | [make_check_head.txt](make_check_head.txt) |
| `mise exec -- go test -count=50 -run TestServeWithoutTheStoreStartsWithAnOldGit ./cmd/controlplane/` | exit 0 (199.6초). 같은 것을 `-v`로 한 번 더: exit 0, `--- PASS` 50줄, `--- FAIL` 0줄 | [serve_warning_count50.txt](serve_warning_count50.txt) |
| 견주려고: 고치기 전의 test(`dc950f2`의 tree를 `git archive`로 꺼낸 사본)를 `-count=20 -v`로 | exit 1. `--- PASS` 15줄, `--- FAIL` 5줄(`a warning about a git that is new enough` 3줄, `a host without git was warned` 4줄) | 같은 파일의 끝 |
| 변형: 제품을 하나씩 틀리게 바꾼 사본에서 그 test | 13건 모두 실패한다(아래 "3차의 변형") | [mutation_check_round3.txt](mutation_check_round3.txt) |
| `GOFLAGS=-count=1 mise exec -- make test-integration` | 첫 실행은 **exit 2**: `internal/configrepo`의 test binary가 Go가 package에 주는 기본 한도(10분)에 걸렸다(`panic: test timed out after 10m0s`. 실패한 검사는 없다: `--- FAIL` 줄이 없고 다른 package는 모두 `ok`였다. host의 부하가 높았다: 실행 중에 두 번 본 load average가 62와 90이었다). CI가 쓰는 flag(`GOFLAGS='-count=1 -timeout=20m'`: `.github/workflows/ci.yml`)로 다시 돌려 **exit 0**(`ok` 18 package, `internal/configrepo` 418.8초, PostgreSQL 18.7) | [integration_head.txt](integration_head.txt) |
| `mise exec -- make contract-breaking` | exit 0. `buf breaking` 통과, REST는 `No changes detected`(main `e996a77`을 합친 뒤라 `origin/main`과 spec이 같다) | 같은 파일 |
| `gitleaks git --log-opts=dc950f2..dabe88f`, 그리고 증거와 기록을 쓴 뒤의 work tree에서 `gitleaks dir`(이 directory, `context/` 전체) | [gitleaks_scan_round3.txt](gitleaks_scan_round3.txt)에 적힌 대로 | [gitleaks_scan_round3.txt](gitleaks_scan_round3.txt) |
| 기록을 쓴 뒤(이 파일이 든 commit의 work tree에서): `python3 -B scripts/validate_bundle.py`, `git diff --check origin/main...HEAD`, `gofmt -l cmd internal db api`, `go vet ./cmd/... ./internal/... ./db/... ./api/...` | [docs_check_head.txt](docs_check_head.txt)에 적힌 대로 | [docs_check_head.txt](docs_check_head.txt) |

**3차의 변형**([mutation_check_round3.txt](mutation_check_round3.txt): `dabe88f`의 tree의 사본에서, 하나씩).
- 저장소 없는 server의 경고(Codex M1·L3, Claude N1). 경고를 빼면, `INFO`로 낮추면, 두 번 내면, 충분히 새 git에도 내면, git이 없는 host에도 내면, 경고에 field를 하나 더 실으면, `error`를 다른 문장으로 바꾸면, git을 두 번 부르면, `--config-dir=`가 `AEOS_CONFIG_DIR`로 되돌아가게 하면: 아홉 모두 `TestServeWithoutTheStoreStartsWithAnOldGit`이 실패한다.
- **무관한 경고를 허용하는가**: server를 1.5초 늦게 멈추게 한 사본에서(모든 log에 event listener의 `WARN` record가 2개씩 있었다) 제품을 바꾸지 않으면 test는 통과하고, 그 사본에서 git 경고만 `INFO`로 낮추면 실패한다: 다른 `WARN`이 그 경고의 level을 대신하지 못한다.
- 더한 회귀 test(Codex L3). version 확인의 제한 시간을 30초로 바꾸면 `TestOpenRefusesAGitThatIsTooOld/a_git_that_does_not_answer`가, release candidate를 꼬리의 첫 마디에서만 알아보게 하면 `TestParseVersion`·`TestVersionBefore`·`TestRequire/a_candidate_after_a_name`이, 4 KiB를 넘는 출력을 첫 줄이 version이 아닐 때만 거부하게 하면 `TestRequire/a_good_version,_then_much_more`만 실패한다(그 앞의 test는 이 변형을 잡지 못한다는 뜻이다).
- 변형 하나(S05)는 처음의 꼴이 compile되지 않아(쓰지 않는 import가 남았다) 꼴을 바꿔 다시 돌렸다. compile 실패는 검출로 세지 않았다. 둘 다 출력에 있다.
- 내가 고른 변형만 본다. `internal/configrepo`·`internal/gitexec`의 2차 변형 41건은 다시 돌리지 않았다(그 두 package의 제품 code는 `61c3300`과 같다: `git diff 61c3300 dabe88f -- internal/gitexec/version.go internal/configrepo/git.go internal/configrepo/store.go`가 비어 있다).

## 독립 리뷰 2차의 결함과 한 것
두 reviewer가 `dc950f2`를 보고 낸 것이다(Codex CLI: medium 2, low 4. 새 문맥의 reviewer: 머리말에 medium 1, low 3이라고 적었고 번호를 붙인 것은 N1(medium), N2·N3(low)이다). 둘 다 FAIL이었다. "한 것"은 구현한 세션의 말이고 reviewer의 판정이 아니다: 닫는 것은 그 reviewer가 고친 diff를 다시 보고 한다.

| 결함 | 한 것 |
|---|---|
| Codex M1, Claude N1 (medium) — merge 뒤 `TestServeWithoutTheStoreStartsWithAnOldGit`이 event listener의 `WARN` 때문에 실패한다. 거꾸로, 다른 `WARN`이 git 경고의 level 검사를 대신 채울 수 있다 | **고쳤다(test만. 제품 code는 두 reviewer가 맞다고 보았고 바꾸지 않았다).** test가 log를 record마다 decode해서 message가 그 경고인 record만 센다. 정확히 하나여야 하고, 그 **같은 record**의 level이 `WARN`, `error`가 결정 1의 문장과 글자 그대로 같아야 하며, 다른 field가 있으면 실패한다. 충분히 새 git과 git이 없는 host에서는 그 record가 0개여야 한다. 다른 경고는 보지 않는다. record가 아닌 줄에 그 문장이 있어도 실패한다. 위 표: `-count=50` 두 번 모두 통과, 변형 |
| Codex M2 (medium) — rollback의 한계가 승인된 ADR-017 결정 D24와 어긋나는데 ADR-028이 그것을 밝히지 않고, 고치는 task가 없다 | **rollback code는 이 PR에서 고치지 않았다. 어긋남을 밝히고 task를 등록했다.** ADR-028 한계 3: D24의 문장과 무엇이 다른지(rollback은 옛 tree를 문의 `index-pack --strict`에 다시 넘기지 않는다. `Store.check`는 정리된 mode를 읽는다), 생기는 조건(그런 tree가 이미 저장소에 있다), 잰 것과 재지 않은 것([rollback_probe.txt](rollback_probe.txt): 새로 재지 않았다), 이 PR이 넓히지 않는다는 것. "승인받는 것" 7: 그 어긋남을 안 채로 merge하고 P1-002C로 고친다(D24는 그대로다). `context/ACTIVE_TASKS.yaml`에 **P1-002C**(TODO, 제안: 수용 기준에 회귀 test). RECOVERY.md와 위협 모델 열린 위험 24에 한 구절씩 |
| Codex L1 — 복구 안내가 `AEOS_CONFIG_DIR`을 빠뜨린다 | **고쳤다.** code: `--config-dir`의 기본값이 그 환경 변수다(`cmd/controlplane/main.go`). RECOVERY.md의 두 항목(gitleaks, git)과 ADR-028(결정 2·3, 승인받는 것 1): flag와 환경 변수를 둘 다 없애거나 `--config-dir=`로 비운다. test가 본다: 환경 변수가 있어도 `--config-dir=`인 server는 저장소 없이 뜨고(변형 S09), flag 없이 환경 변수만 있으면 저장소를 연다(`TestServeRefusesAnOldGit`: 전부터 있던 검사) |
| Codex L2, Claude N2 — "2.38 전의 git은 보지 못한다"가 ADR-022의 결정과 `CI_RUNNERS.md`에 남아 있고, ADR-028은 script의 주석만 남았다고 적는다 | **문서는 고쳤다. script는 고치지 않았다.** ADR-022 결정 4의 문장(고쳐 적었다고 그 자리에 밝혔다), `CI_RUNNERS.md`의 표와 그 아래 문장(제품이 이제 확인한다는 것도). `scripts/ci-preflight.sh`는 gate라 그대로다: ADR-028 한계 6과 승인받는 것 2에 **주석과 진단 문구 둘 다** 잰 경계와 다르다고 적었다(2.37.3·2.37.7에 그 문구가 나오는 것은 [preflight_compare.txt](preflight_compare.txt)에 있다). 그대로 둔 것: 날짜가 붙은 기록(`context/PROJECT_STATUS.md`의 2026-12-21 줄, OPS-003의 증거 README), `ACTIVE_TASKS.yaml`의 P1-002B `note`(뒤에 바로잡는 구절이 이미 있다) |
| Codex L3 — 빠진 회귀 test 넷과 낡은 주석 | **넷 다 넣었다.** 제한 시간의 실제 값(10초이고 저장소의 명령보다 짧다), 다른 마디 뒤의 `rc`(`2.38.0.vendor.rc1`, `2.38.0.windows.1.RC2`, `2.38.0-1-rc0`), 올바른 첫 줄 뒤에서 한도를 넘는 출력, 경고가 정확히 한 번. 주석("runs no git")은 "version만 묻는다"로 고쳤고 test가 그것을 본다(git의 실행 기록이 `… version` 한 줄) |
| Codex L4 — `boundary_probe.txt`의 명령에 mount가 빠졌다 | **고쳤다.** 빠진 것은 `-v <boundary.sh>:/boundary.sh:ro`다. 실제로 돌린 명령을 그 세션의 기록(shell 명령)과 남아 있는 `boundary.sh`에서 다시 읽어 맞췄다. 출력은 그대로다(보관된 실행 출력과 `diff`로 같다). 다시 돌리지는 않았다 |
| Claude N3 — 기록이 merge를 말하지 않고, rollback의 task가 없다 | **고쳤다.** 이 파일의 머리와 위 절, `ACTIVE_TASKS.yaml`(`base_sha`, `acceptance_result`, `note`, P1-002C), HANDOFF, PROJECT_STATUS |
| Claude 참고 — `version_test.go`의 "after a version that is too old"가 한도에 11 byte 남는다, pipe를 쥔 자식 process, 2.38.1 이후는 재지 않았다, event listener가 1초마다 `WARN` | 고치지 않았다(reviewer가 결함으로 세지 않았다). 마지막 것은 main의 P1-004A의 동작이다 |

## 독립 리뷰 1차의 결함과 한 것
두 reviewer가 `782795a`를 보고 낸 것이다. "한 것"은 구현한 세션의 말이다.

| 결함 | 한 것 |
|---|---|
| Codex M1, Claude L1 — git의 표준 오류(4 KiB까지)와 표준 출력의 앞 80 byte가 기동 오류와 `WARN` log에 그대로 들어간다(여러 줄, terminal의 제어 문자) | **고쳤다.** `Git.Require`의 오류는 필요한 version, 따옴표 안의 경로, 읽은 version 또는 정해진 실패 종류 하나만 말한다. git이 쓴 것은 어디에도 옮기지 않는다. version의 출력은 4 KiB로 제한한다. test: `TestRequireRepeatsNothingGitWrote`와 세 곳의 표식 검사. ADR-028 결정 1 |
| Codex M2 — `2.38.0..`, `2.38.0---`, `2.38.0.windows.`를 받아들이고 `2.38.0.RC1`을 release로 읽는다 | **고쳤다.** 꼬리의 마디는 비어 있을 수 없다. `rc`는 대소문자를 가리지 않는다. 알지 못하는 마디는 build 표시로 읽는다고 정하고 그 한계를 적었다(ADR-028 결정 1, 한계 1). Apple·Windows·개발 build의 꼴은 그대로 읽는다(`TestParseVersion`) |
| Claude M1 — 경계는 2.38이 아니라 2.37.3이다 | **사실의 서술을 고쳤다. 가장 낮은 version은 2.38.0 그대로다**(수용 기준과 CI의 gate script가 2.38이다: 내리는 것은 사용자의 결정). 다시 재었다([boundary_probe.txt](boundary_probe.txt)). 고친 자리: ADR-028(배경, 결정 2, 한계 1·3, 승인받는 것), ADR-014 한계 5의 구절, ADR-022 한계 2의 구절, RECOVERY.md, 위협 모델 T-28과 열린 위험 24, `git.go`의 주석과 오류 문장(`…, and not every older git does`), test의 주석. ADR-028 "승인받는 것"에 (가) 2.37.3–2.37.7도 막힌다는 것과 (나) 2.37.3으로 내리는 대안을 적었다. **고치지 않은 것**: `scripts/ci-preflight.sh`의 주석("git before 2.38 does not see such a mode at all")과 오류 문장도 같은 말을 한다. 검증 script는 gate라 이 task가 고치지 않는다: ADR-028 한계 6과 "승인받는 것" 2에 적었다 |
| Codex L1, Claude L4 — 답하지 않는 git의 test가 없고, 저장소 없는 server가 30초 늦게 뜬다 | **고쳤다.** version의 확인에만 쓰는 제한 시간(10초, `gitVersionTimeout`)을 두었다. test: `TestRequire/does_not_answer`(`Git.Timeout` 200 ms), `TestOpenRefusesAGitThatIsTooOld/a_git_that_does_not_answer`(300 ms로 줄여서). 실제 binary로 잰 것: 답하지 않는 가짜 git으로 저장소를 준 server는 10.1초 뒤에 거부하고, 저장소 없는 server는 약 10초 뒤에 listen한다([binary_refusal.txt](binary_refusal.txt)의 끝) |
| Codex L1 — `Open` 뒤 PATH가 바뀌었을 때, 채워진 저장소, key 명령이 git을 부르지 않는다는 것의 test가 약하다 | **고쳤다.** `TestTheStoreRunsTheGitItChecked`, `TestARefusedOpenLeavesTheStoreAsItWas`(파일마다 mode·고친 시각·내용의 hash), `TestServeRefusesAnOldGit`(기록을 남기는 가짜 git, directory의 파일마다 mode와 hash) |
| Claude L2 — 80 byte 검사가 경로의 길이에 기댄다(macOS에서만 변형을 잡는다) | **없앴다.** 출력을 오류에 넣지 않으므로 자르는 일이 없다. 대신 오류 문장 전체를 글자 그대로 견준다(platform에 기대지 않는다). 출력을 다시 오류에 넣는 변형 셋은 macOS와 Linux container 양쪽에서 걸린다([mutation_check.txt](mutation_check.txt)) |
| Codex L4, Claude L2 — 변형 "unreadable accepted"와 "failed git believed"가 실제로는 받아들이지 않았다 | **고쳤다.** 정말로 받아들이게 하는 변형(`return nil`)으로 바꾸고 이름을 맞췄다. 새 보호마다 변형을 더했다. 다시 돌렸다(아래) |
| Codex L2 — Worker에 대해 잰 것보다 넓게 말한다("어느 git에서도"), HANDOFF의 "Worker는 `index-pack`과 `ls-tree`만 쓴다" | **고쳤다.** 잰 mode(`100664`·`100600`)와 잰 version만 말한다(ADR-028 결정 4·한계 4, HANDOFF, 이 파일). Worker는 그 밖에 `show-index`, `rev-list`, `cat-file` 등을 쓴다고 적었다 |
| Codex L2 — 옛 revision으로의 rollback은 엄격한 검사를 다시 지나지 않는다(기존 한계) | **한계로 적었다. 이 PR은 고치지 않는다.** 재었다([rollback_probe.txt](rollback_probe.txt)). ADR-028 한계 3, RECOVERY.md(찾는 법, 그런 revision으로 rollback하지 않는다), 위협 모델 열린 위험 24. 고치는 것은 rollback과 서명의 길을 바꾸는 일이라 뒤의 task다(3차에 task P1-002C로 적었다: 2차의 Codex M2) |
| Codex L3 — ADR-014의 문장을 틀렸다고 적었다(그 문장은 문법을 모르는 git에 대한 것이다) | **고쳤다.** ADR-028 배경, ADR-014 한계 5의 구절, 이 파일의 "구현하면서 찾은 것" |
| Codex L3 — preflight와 제품의 읽는 규칙이 문서에 적은 것보다 더 다르다 | **문서를 사실대로 고쳤다.** 같은 출력들을 양쪽에 주어 재었다([preflight_compare.txt](preflight_compare.txt)). ADR-028 한계 6의 표. preflight는 고치지 않았다(gate) |
| Claude L3 — 기록이 낡았다("push와 PR은 하지 않았다", `pull_request` 없음) | **고쳤다.** ACTIVE_TASKS의 그 항목(`pull_request`, 상태 IN_REVIEW), HANDOFF, PROJECT_STATUS, 이 파일 |
| Claude 참고 — `2.38.0.RC1` | Codex M2와 같이 고쳤다 |

## 변형 검사
확인을 하나씩 빼거나 틀리게 바꾸고 test를 돌려, 실패하는 test가 있는지 보았다([mutation_check.txt](mutation_check.txt): 변형의 이름, 실패한 test, 끝에 변형이 바꾼 글자). 돌린 test: `internal/gitexec` 전부, `internal/configrepo`의 `TestOpenRefuses…|TestARefusedOpen…|TestTheStoreRunsTheGit…|TestReceiveRefusesAFileModeGitWouldTidy`, `cmd/controlplane`의 `TestServe…`. `internal/gitexec`의 파일을 바꾸는 변형은 그 package의 test를 Linux container(Debian 13, git 2.47.3)에서도 돌렸다.

- **41건 모두 검출했다**(macOS). `internal/gitexec`의 변형 26건은 Linux에서도 모두 검출했다. 실행 뒤 바뀐 채 남은 소스 파일은 없다.
- **`Open`에서 확인을 빼면** `TestOpenRefusesAGitThatIsTooOld`, `TestARefusedOpenLeavesTheStoreAsItWas`, `TestServeRefusesAnOldGit`이 실패한다. 확인을 directory를 만든 뒤로 옮겨도 실패한다. 확인한 뒤 명령마다 PATH에서 git을 다시 찾게 하면 `TestTheStoreRunsTheGitItChecked`가 실패한다.
- 가장 낮은 version을 2.37, 2.37.3, 2.39로, 또는 2.38.0의 release candidate로 바꾸면 실패한다. version 확인의 제한 시간을 빼면(다른 명령과 같은 30초) 실패한다.
- **정말로 받아들이게 하는 변형** 일곱(낮은 git은 비교를 끄고, 나머지 여섯은 `return nil`): 낮은 git, 읽을 수 없는 version, 실패한 git, 실행할 수 없는 git, 답하지 않는 git, 부른 쪽이 그만둔 git, 4 KiB를 넘게 쓴 git. 모두 실패한다.
- **git이 쓴 것을 오류에 다시 넣는 변형** 셋(표준 오류, 표준 출력 전체, 표준 출력의 앞 80 byte)과 경로를 따옴표 없이 적는 변형: macOS와 Linux 양쪽에서 실패한다.
- 꼬리: 빈 마디를 받게, 아무 글자나 받게, 대문자 `RC`를 release로 읽게, candidate를 알아보지 못하게 바꾸면 실패한다. 수의 비교(major, minor, patch, 방향), 읽는 꼴(앞, 뒤, 수가 둘, 첫 줄)을 바꾸면 실패한다.
- 저장소 없는 server: 경고를 빼면, 경고 대신 멈추게 하면, git이 없는 host에도 경고하게 하면 `TestServeWithoutTheStoreStartsWithAnOldGit`이 실패한다. `config rotate-key`가 git을 실행하게 하면 `TestServeRefusesAnOldGit`이 실패한다(기록이 남는다).
- 변형을 돌린 뒤에 `TestOpenRefusesAGitThatIsTooOld`의 하위 test 둘의 이름을 바꿨다(이름뿐이다: 출력 파일의 머리에 적었다).

- 1차의 변형 둘("a version that cannot be read is accepted", "a git that failed is believed")은 이름과 달리 받아들이게 하지 않았다(다른 문장으로 여전히 거부했다: 리뷰가 찾았다). 이번에는 `return nil`로 바꾸는 변형이다.
- 변형 검사는 내가 고른 변형만 본다. 고르지 않은 것은 보지 않았다.

## 구현하면서 찾은 것
- **Worker는 `100664`·`100600`을 보지 못한다**(잰 version 모두에서: ADR-028 한계 4). `ls-tree`가 정리한 mode를 찍기 때문이다. 이 변경이 만든 것이 아니고, 고치지 않았다. Worker는 tree의 mode를 파일에 옮기지 않는다(`apply.go`가 `0o644`로 만든다).
- `git fsck --strict`만으로는 저장된 `100664` tree에 exit 0이다(경고만). runbook에는 exit 1이 되는 명령을 적었다.
- ADR-014 한계 5의 "`--strict=<id>=error` 문법을 모르는 오래된 git에서는 모든 올리기가 거부된다"는 그 문법을 모르는 git에 대한 말이고 틀리지 않았다(1차의 이 파일은 그것을 틀렸다고 적었다: 리뷰가 바로잡았다). 빠져 있던 것은 문법은 알지만 mode를 보지 못하는 git이고(잰 것으로 2.34.1–2.37.2), 그 문장 뒤에 그것을 적는 구절을 더했다(승인된 ADR의 본문에 더한 것이다: 리뷰에서 본다).
- **경계는 2.37.3이다**(리뷰가 찾았고 다시 재었다). 1차는 2.36.6과 2.39.5만 재고 2.38이라고 적었다.
- 옛 revision으로의 rollback은 엄격한 검사를 다시 지나지 않는다(리뷰가 code에서 찾았고 재었다: ADR-028 한계 3).

## 검증하지 못한 것
- **독립 리뷰 3차**(`dabe88f`를 두 reviewer가 다시 보는 것), `dabe88f`와 증거 commit의 CI(self-hosted runner: Linux amd64, macOS).
- **merge 뒤의 head에서 다시 돌리지 않은 것**: 2차의 변형 41건, 실제 binary(가짜 git, 실제 git의 Linux container), Linux container에서의 test, `-race`. 3차는 제품 code를 바꾸지 않았지만, main에서 온 code(P1-004A)와 합쳐진 binary를 구현한 세션이 본 것은 test(`make check`, `make test-integration`)를 통해서뿐이다.
- 3차에 고친 test를 Linux에서(macOS에서만 돌렸다). 고치기 전의 test는 reviewer의 Linux container에서 10번 중 3번 실패했다(reviewer의 보고).
- **Windows.** 가짜 git은 `/bin/sh` script다. `2.45.1.windows.1`을 읽는 것은 표 test만 본다.
- `internal/configrepo`의 새 test를 Linux에서(진짜 gitleaks가 필요하고 container에 없다). Linux에서 돌린 것은 `gitexec`의 test와 `cmd/controlplane`의 `TestServe…`다. `internal/configrepo`와 `cmd/controlplane`의 변형도 Linux에서 돌리지 않았다.
- 2.37.4–2.37.6, 2.38.0의 다른 candidate, amd64의 git. tarball의 sha256은 reviewer의 build 기록에 있는 것이고 다시 확인하지 않았다.
- 표준이 아닌 mode의 tree가 든 revision을 Worker가 끝까지 적용하는 것. 잰 것은 Worker가 쓰는 git 명령 둘이다. `100664`·`100600`이 아닌 mode.
- Worker가 쓰는 다른 git 명령이 version마다 같은지(읽기만 했다).
- 옛 git이 실제로 받아들인 저장소에서의 rollback. 잰 것은 git 2.56.1의 저장소에 같은 객체를 `--strict` 없이 넣은 것이다.
- 실제 Control Plane host(Linux amd64)에서의 실제 binary.
