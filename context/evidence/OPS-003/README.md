# OPS-003 증거

- Task: OPS-003 CI를 self-hosted runner로 전환 · 결정: [ADR-022](../../../docs/adr/ADR-022.md) · 날짜: 2026-12-21 (run의 시각은 UTC다: 2026-12-20T18:56Z부터)
- 바꾼 것은 CI의 workflow, 검증 script, 문서다. 제품 code는 바꾸지 않았다.
- 구현과 아래의 검증은 같은 세션이 했다. 독립 리뷰의 결과와 **마지막 commit의 CI 결과는 PR #22의 설명에 적는다**(이 파일은 자기를 담은 commit의 결과를 담을 수 없다).
- 이 directory의 출력에는 token, 계정의 password, container의 환경 변수가 없다. 첫 run의 probe는 macOS job에서 `PATH`의 항목과 `SHELL`의 값을 찍었다: 이 사본에서는 뺐다(GitHub의 log에는 남아 있다). 주인의 계정 이름과 NAS의 host 이름은 `<owner>`, `<nas>`로 바꿨고 runner의 volume 경로와 disk의 줄을 뺐다. runner의 등록된 이름(Mac의 것에는 주인의 이름이 들어 있다), runner container의 image와 설정, 도구의 version은 그대로 있다(판단의 근거다. 저장소는 private이다).

## 사용자 지시와 한 일

| 지시 | 한 일 | 증거 |
|---|---|---|
| runner 둘의 라벨 그대로. 라벨을 더하지 않는다. 등록 상태가 다르면 보고 | 등록된 것은 `self-hosted, Linux, X64, aeos-linux`와 `self-hosted, macOS, ARM64`다. 대소문자만 다르고 job이 그대로 배정되었다 | [runners_and_settings.txt](runners_and_settings.txt) |
| GitHub-hosted runner를 쓰는 곳을 모두 찾는다 | workflow는 `ci.yml` 하나, job 둘(`ubuntu-24.04`, `macos-15`)이었다. 둘 다 바꿨다. ADR-004의 문장 하나를 고쳤다 | `git diff origin/main -- .github` |
| 검증, check 이름, `concurrency`, SHA 고정, 최소 권한을 유지 | job 이름과 `make` target, `permissions`, `concurrency`, action의 SHA는 그대로다 | workflow의 diff |
| `timeout-minutes` 유지 | **한도는 두고 Linux job의 값을 15분에서 45분으로 올렸다**: NAS에서 `843e22d`까지 일곱 번 재어 23분 22초에서 27분 30초(도구와 module을 모두 새로 받은 run)가 걸렸다. macOS는 10분 그대로. Go test의 package별 한도를 20분으로 했다(가장 긴 package가 9분 11초에서 9분 17초). **결정 8: 사용자의 명시 승인을 받는다** | [run_50670230500.txt](run_50670230500.txt), [run_50674865581.txt](run_50674865581.txt)와 그 뒤의 run 다섯(아래 표), [runs_hosted.txt](runs_hosted.txt), ADR-022 결정 8 |
| CI를 끄지 않는다, 실패를 무시하지 않는다, 검증을 건너뛰지 않는다 | Linux job이 처음에 실패했을 때 test를 고치지 않았다(아래). workflow에 실패를 넘기는 단계가 없다. `continue-on-error`라는 글자는 기록 검사가 거부한다(글자 검사다: `\|\| true`나 꺼 놓은 job은 잡지 못한다) | [workflow_guard_probe.txt](workflow_guard_probe.txt) |
| hosted runner로 넘어가지 않는다. runner가 없을 때 성공으로 치지 않는다 | 넘어가는 길이 없다. `runs-on` 줄이 한 줄의 self-hosted 목록이 아니면 `make docs-check`가 실패한다 | [workflow_guard_probe.txt](workflow_guard_probe.txt) |
| 돈이 드는 것을 더하지 않는다. 필요 없는 cache와 artifact를 두지 않는다 | self-hosted runner는 무료다(GitHub의 billing 문서, 2026-12-21). `cache: false`. 첫 run의 두 job이 cache를 하나씩 올렸고(log의 "Cache saved") 지웠다: 지운 명령의 출력은 두지 않았고, 지금의 목록에 self-hosted의 key가 없다 | [other_runs_and_caches.txt](other_runs_and_caches.txt) (남은 27개는 그 전의 것이다) |
| Docker socket의 위험을 검토한다. 임의로 권한을 더하지 않는다 | runner container는 `privileged`가 아니고 Docker socket을 mount했다: job은 NAS의 root와 같다. workflow는 권한을 요구하지 않는다. ADR-022 결정 7, 위협 모델 T-44, 열린 위험 55–57 | [run_50670230500.txt](run_50670230500.txt), [run_50666261400_probe.txt](run_50666261400_probe.txt) |
| NAS의 기존 서비스와 data를 보호. 남은 test 자원을 정리 | test container는 runner의 label `aeos.owner`로 표시하고 그 label의 것을 익명 volume과 함께 지운다(이름으로 지우지 않는다). workspace를 checkout이 가져온 commit으로 돌려놓는다(checkout이 되고 `.git`이 있을 때). runner가 꺼지거나 run이 강제로 취소되면 끝의 단계들은 돌지 않는다: 남은 container는 다음 job의 앞쪽 정리 단계가 돌아 성공하면 지워진다. **독립 리뷰가 찾은 것**: 지울 때 `-v`가 없어 run마다 volume이 남았다. 고쳤고 재었다 | [volume_probe.txt](volume_probe.txt), [test_integration_local.txt](test_integration_local.txt), [start_failure_probe.txt](start_failure_probe.txt) |
| macOS: 사용자의 개발 환경과 격리 | **격리되어 있지 않다**: runner가 주인의 계정(관리자 group)으로 돈다. workflow는 도구와 cache의 기본 자리를 runner의 directory로 정하고, 그 계정의 Go 설정 file과 mise 설정(설정 directory, 그리고 작업 directory 위로 찾아 올라가는 project 설정 file)을 읽지 않게 했다. runner가 물려받은 환경 변수는 그대로 온다: workflow가 정하지 않은 Go나 mise의 변수(`GOMODCACHE` 따위)가 있으면 그것이 쓰인다. home에 쓰이는 것이 남아 있다(runbook). 전용 계정은 주인이 정할 일로 적었다 | [run_50666261400_probe.txt](run_50666261400_probe.txt), [env_isolation_probe.txt](env_isolation_probe.txt), [mise_ceiling_probe.txt](mise_ceiling_probe.txt), runbook |
| 실제 runner에서 CI를 돌리고 결과를 확인 | 아래 | |

## 실제 runner에서 돌린 것

| run | commit | Linux job | macOS job | 출력 |
|---|---|---|---|---|
| 50666261400 | `fcda80a` (`runs-on`만 바꾸고 임시 probe를 넣은 것) | **failure**: `internal/configrepo`의 `TestReceiveRefusesAFileModeGitWouldTidy`. runner의 git이 2.34.1이었다 | success | [run_50666261400.txt](run_50666261400.txt), [run_50666261400_probe.txt](run_50666261400_probe.txt) |
| 50668080334 | `3edc891` | 끝나지 않았다: `make check`가 실패한 뒤(그 job의 log는 끊겨서 남지 않았다: 까닭을 보인 출력이 없다), 사용자가 runner를 다시 띄우는 동안 끊겼다(취소됨) | success (2분 19초) | [other_runs_and_caches.txt](other_runs_and_caches.txt) |
| 50670230500 | `5d937b8` (이 변경의 그때 workflow에 임시 단계 둘: probe, 실패한 뒤에만 도는 단계. 한도는 45분, `GOFLAGS`는 `-count=1`뿐이어서 Go의 기본 10분) | **success**, 27분 30초. git 2.43.0. `make check` 8분 17초, `make test-integration` 17분 37초(PostgreSQL 18.7, `127.0.0.1`의 port로 붙었다), `make contract-breaking` 49초 | **success**, 1분 41초 | [run_50670230500.txt](run_50670230500.txt) |
| 50674865581 | `f827831` (임시 단계를 뺀 것, `-timeout=20m`. 독립 리뷰의 지적을 고치기 전) | **success**, 24분 12초(새로 받은 것이 없다). `make check` 6분 31초, `make test-integration` 17분 15초, 가장 긴 package 553.3초 | **success**, 1분 41초 | [run_50674865581.txt](run_50674865581.txt) |
| 50678638306 | `8aee69c` (독립 리뷰 1차의 지적을 고친 것: `-v`, `pipefail`, `GOENV=off`, `MISE_CONFIG_DIR`) | **success**, 23분 24초. `make check` 5분 38초, `make test-integration` 17분 22초, 가장 긴 package 553.3초 | **success**, 1분 40초 | [run_50678638306.txt](run_50678638306.txt) |
| 50681788671 | `e4c7fd8` (독립 리뷰 2차의 지적을 고친 것: `docker create`와 `start`, preflight, `MISE_CEILING_PATHS`, workspace 단계) | **success**, 23분 35초. `make check` 6분 1초, `make test-integration` 17분 10초, 가장 긴 package 554.7초 | **success**, 1분 41초 | [run_50681788671.txt](run_50681788671.txt) |
| 50684841816 | `515f270` (3차의 지적을 고친 것: 주석과 기록, 그리고 두 job의 같은 한 곳: `GITHUB_WORKSPACE`가 없으면 단계가 실패하게) | **success**, 23분 22초. `make check` 5분 46초, `make test-integration` 17분 11초, 가장 긴 package 556.4초 | **success**, 1분 42초 | [run_50684841816.txt](run_50684841816.txt) |
| 50687701431 | `8c1bf40` (마감 확인의 지적을 고친 것: 주석과 기록, 단계의 이름 하나) | **success**, 23분 43초. `make check` 6분 11초, `make test-integration` 17분 9초, 가장 긴 package 550.9초 | **success**, 1분 33초 | [run_50687701431.txt](run_50687701431.txt) |
| 50704064240 | `843e22d` (마지막 재확인의 지적을 고친 것: 주석과 기록, 단계의 이름 하나) | **success**, 23분 54초. `make check` 6분 14초, `make test-integration` 17분 18초, 가장 긴 package 557.1초 | **success**, 1분 34초 | [run_50704064240.txt](run_50704064240.txt) |
| 마지막 commit | 6차의 지적을 고친 것: 주석과 기록 | PR #22에 적는다 | PR #22에 적는다 | — |

- **첫 실패의 까닭**: git 2.38 전에는 `index-pack --strict=badFilemode=error`가 표준이 아닌 file mode를 보지 못한다. 일회용 container에서 재었다: 2.34.1과 2.36.6은 mode `100664`의 tree를 받아들이고 2.39.5·2.40.4·2.43.0은 거부한다([git_filemode_probe.txt](git_filemode_probe.txt)). test가 맞고 runner의 git이 낮았다. 사용자가 runner의 image를 올렸다(Ubuntu 24.04, git 2.43.0).
- GitHub-hosted runner에서 마지막으로 돈 run과, 시작되지 않은 run(2026-12-20T13:52Z)의 알림: [runs_hosted.txt](runs_hosted.txt). 알림은 결제 실패나 지출 한도라고만 말한다. 무료 제공량이 소진되었다는 것은 사용자가 알린 것이다.
- run 50670230500의 Linux job은 임시 단계가 있는 workflow로 돌았다. 그 가운데 "실패한 뒤에만 도는 단계"는 건너뛰었고(실패가 없었다), probe는 읽기만 했다. 그 run은 사용자가 runner를 다시 띄운 뒤의 첫 run이고 도구, Go의 module, npm의 package를 모두 새로 받았다(그 file의 끝). 다음 run은 받은 것이 없다. 임시 단계를 빼고 `-timeout=20m`을 준 workflow는 run 50674865581이 돌았다. 독립 리뷰 1차의 지적을 고친 것(정리 단계와 script의 수정, `GOENV`, `MISE_CONFIG_DIR`)은 run 50678638306이 돌았다. 2차의 지적을 고친 것은 run 50681788671이 돌았다. 그 뒤의 commit(`515f270`)이 바꾼 것은 주석, 기록, 그리고 두 job의 같은 한 곳(작업 directory의 부모를 먼저 변수에 받는다)이고 run 50684841816이 돌았다. 마지막 commit이 바꾼 것은 주석, 기록, 단계의 이름 하나다.

## local에서 돌린 것

| 명령 | 결과 | 출력 |
|---|---|---|
| `GOENV=off GOFLAGS="-count=1 -timeout=20m" mise exec -- make check` (workflow의 두 설정으로. commit `8c1bf40`을 만들기 직전의 worktree에서 돌렸다: build 정보의 `515f270`은 그때의 HEAD다. OPS-003은 Go code, `Makefile`, `go.mod`, `mise.toml`, `web/`을 바꾸지 않는다) | exit 0. Go test의 결과에 "(cached)"가 없다. 기록 검사: 30 정책 / 30 trace 행 / 30 수용 사례 | [make_check_local.txt](make_check_local.txt) |
| `scripts/validate_bundle.py`에 workflow의 열 꼴을 넣어 본다 | 그대로는 통과. `macos-15`, `[macos-15, self-hosted]`, `${{ vars.RUNNER }}`, `[self-hosted]`, `continue-on-error`, 여러 줄의 목록, 주석의 `runs-on`은 모두 exit 1. **잡지 못하는 셋도 넣었다**(exit 0): `if: false`로 끈 job, `make check \|\| true`, 단계를 뺀 것. 글자 검사다(ADR-022 결정 5) | [workflow_guard_probe.txt](workflow_guard_probe.txt) |
| `scripts/ci-preflight.sh` | 개발 기계에서 exit 0. git 2.34.1의 container에서 exit 1. make가 없는 container에서 exit 1. 모두 있는 container에서 exit 0, 거기서 Docker를 요구하면 exit 1. git의 version 글자 열일곱(Apple의 것, release candidate, 두 자리와 세 자리 minor, 읽을 수 없는 것, 뒤에 글자가 붙은 것), version을 말하고 실패하는 git과 compiler, 5000줄을 찍는 compiler | [preflight_probe.txt](preflight_probe.txt), [preflight_versions_probe.txt](preflight_versions_probe.txt) |
| `GOFLAGS="-count=1 -timeout=20m"`로 `go vet`, `go build`, `go test` | 모두 받아들인다. test를 두 번 돌려도 "(cached)"가 아니다 | [goflags_probe.txt](goflags_probe.txt) |
| `docker rm -f`와 `docker rm -f -v`로 test database의 container를 지운다 | `-v` 없이는 익명 volume 하나가 남는다. `-v`면 남지 않는다 | [volume_probe.txt](volume_probe.txt) |
| `GOENV=off mise exec -- make test-integration` (마지막 commit의 script) | exit 0, package 16개 `ok`. 앞뒤로 volume의 수가 같고 label의 container가 남지 않았다. 개발 기계에서 어느 container도 쓰지 않는 volume은 503개다(이 project의 것이 몇인지는 가리지 않았다) | [test_integration_local.txt](test_integration_local.txt) |
| Docker가 container를 만들고 띄우지 못할 때(stub으로 흉내 낸다) | 앞 commit의 script는 container 하나와 volume 하나를 남긴다. 마지막 commit의 script는 남기지 않는다 | [start_failure_probe.txt](start_failure_probe.txt) |
| `GOENV=off`와 `MISE_CONFIG_DIR`를 임시 home에서 | `GOENV=off`면 Go가 계정의 설정 file을 읽지 않는다(쓰기는 막지 않는다: 이 저장소는 `go env -w`를 쓰지 않는다). Go는 home에 telemetry counter를 적는다. mise는 빈 설정 directory로도 같은 도구 여덟을 본다. `MISE_CEILING_PATHS`가 없으면 mise는 위 directory의 `.tool-versions`도 읽고, 있으면 읽지 않는다(부모 directory의 것도) | [env_isolation_probe.txt](env_isolation_probe.txt), [mise_ceiling_probe.txt](mise_ceiling_probe.txt) |
| `gitleaks dir context/evidence/OPS-003`, commit 전의 `gitleaks protect --staged` | no leaks found | 출력을 두지 않았다 |

local의 명령에는 `MISE_CONFIG_DIR`를 주지 않았다(runner의 것이다). 그 설정으로 도는 것은 실제 runner의 run이다.

## 확인하지 못한 것

- **push로 도는 main의 CI**: merge한 뒤에 처음 돈다(pull request에서만 도는 macOS job은 돌지 않는다. 전과 같다).
- **runner가 꺼져 있을 때**: job이 기다리다 24시간 뒤 실패한다는 것은 GitHub의 문서로 확인했고 재지 않았다. job 중에 runner가 꺼진 것은 한 번 보았다(run 50668080334: 성공으로 끝나지 않았다. 취소 요청으로 풀리지 않아 강제 취소했다: 그 명령들의 출력은 두지 않았다).
- **취소되거나 죽은 job이 남긴 test container를 다음 job이 지우는 것**은 한 번 보았다: run 50670230500의 첫 정리 단계가, container 하나를 지웠다([run_50670230500.txt](run_50670230500.txt). 독립 리뷰가 log에서 찾았다). 끊긴 run 50668080334가 남긴 것으로 본다: 그 run의 임시 단계가 19:20:47에 시작한 뒤 끊겼다. label은 runner의 것이어서 어느 run이 만들었는지는 말하지 않는다. 그때의 명령은 `-v`가 없었다. 고친 명령이 남은 container를 지우는 것은 보지 못했다.
- **Linux runner를 무엇으로 등록했는지**(오래가는 token이 container의 환경 변수나 data volume에 있는지): 보지 않았다. 있으면 job이 읽을 수 있다.
- Go가 Mac mini의 그 계정의 home에 적는 것(telemetry counter): 개발 기계와 임시 home에서 보았고 Mac mini에서는 보지 않았다.
- **test database의 port가 LAN에서 보이는지**(NAS의 Docker 24.0.2, Docker 문서의 경고): 재지 않았다.
- NAS에 남은 익명 volume의 수: NAS의 Docker를 보지 않았다. `-v` 전에 database를 띄운 run을 셋으로 추정한다(50670230500, 50674865581, 그리고 끊긴 50668080334).
- **P1-004D가 더하는 브라우저 test**(Chromium, NAS의 kernel 4.4): 그 PR에서 처음 확인된다.
- NAS가 바쁠 때 얼마나 느려지는지. 잰 것은 `843e22d`까지 일곱 번이다(27분 30초, 24분 12초, 23분 24초, 23분 35초, 23분 22초, 23분 43초, 23분 54초).
- macOS runner가 어떻게 뜨는지는 probe의 출력으로 미루어 적었다(launchd에 `actions.runner`가 없고, job의 `PATH`에 terminal emulator의 것이 있었다: 그 항목은 이 사본에서 뺐다). 주인에게 확인하지 않았다.

## 주인의 기계에 남은 것과 주인이 정할 것

- Mac mini의 `~/.local/share/mise`: 첫 run(`fcda80a`)이 mise와 도구 여덟을 받았다(workflow가 runner의 directory를 쓰게 하기 전이다). 자리를 정한 뒤의 macOS job은 runner의 directory의 것을 썼다([other_runs_and_caches.txt](other_runs_and_caches.txt)의 끝: run 50670230500).
- GitHub의 Actions cache 27개(6.7 GB. 사용량 API는 26개라고 답한다): 모두 self-hosted로 옮기기 전에 만들어진 것이다([other_runs_and_caches.txt](other_runs_and_caches.txt)). 쓰이지 않으면 GitHub가 지운다.
- NAS와 개발 기계의 익명 volume(위와 runbook).
- **Linux runner를 무엇으로 등록했는지, Mac mini의 그 계정에 로그인해 둔 `gh`와 SSH key**: job이 읽고 쓸 수 있다(runbook의 "먼저 확인할 것").
- runner의 격리(macOS의 전용 계정, Linux의 rootless Docker daemon이나 가상 기계), runner container의 memory·CPU 한도: runbook에 적었다. 이 저장소의 변경이 아니다.
