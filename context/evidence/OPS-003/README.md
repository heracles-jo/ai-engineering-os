# OPS-003 증거

- Task: OPS-003 CI를 self-hosted runner로 전환 · 결정: [ADR-022](../../../docs/adr/ADR-022.md) · 날짜: 2026-12-21 (run의 시각은 UTC다: 2026-12-20T18:56Z부터)
- 바꾼 것은 CI의 workflow, 검증 script, 문서다. 제품 code는 바꾸지 않았다.
- 구현과 아래의 검증은 같은 세션이 했다. 독립 리뷰의 결과와 **마지막 commit의 CI 결과는 PR #22의 설명에 적는다**(이 파일은 자기를 담은 commit의 결과를 담을 수 없다).
- 이 directory의 출력에는 token, 환경 변수의 값, 계정의 password가 없다. probe는 정한 항목만 찍었다(container의 환경 변수는 찍지 않았다). 주인의 계정 이름과 NAS의 host 이름은 `<owner>`, `<nas>`로 바꿨다.

## 사용자 지시와 한 일

| 지시 | 한 일 | 증거 |
|---|---|---|
| runner 둘의 라벨 그대로. 라벨을 더하지 않는다. 등록 상태가 다르면 보고 | 등록된 것은 `self-hosted, Linux, X64, aeos-linux`와 `self-hosted, macOS, ARM64`다. 대소문자만 다르고 job이 그대로 배정되었다 | [runners_and_settings.txt](runners_and_settings.txt) |
| GitHub-hosted runner를 쓰는 곳을 모두 찾는다 | workflow는 `ci.yml` 하나, job 둘(`ubuntu-24.04`, `macos-15`)이었다. 둘 다 바꿨다. ADR-004의 문장 하나를 고쳤다 | `git diff origin/main -- .github` |
| 검증, check 이름, `concurrency`, SHA 고정, 최소 권한을 유지 | job 이름과 `make` target, `permissions`, `concurrency`, action의 SHA는 그대로다 | workflow의 diff |
| `timeout-minutes` 유지 | **한도는 두고 Linux job의 값을 15분에서 45분으로 올렸다**: NAS에서 27분 30초가 걸린다. macOS는 10분 그대로. Go test의 package별 한도를 20분으로 했다(가장 긴 package가 9분 15초) | [run_50670230500.txt](run_50670230500.txt), [runs_hosted.txt](runs_hosted.txt), ADR-022 결정 8 |
| CI를 끄지 않는다, 실패를 무시하지 않는다, 검증을 건너뛰지 않는다 | Linux job이 처음에 실패했을 때 test를 고치지 않았다(아래). `continue-on-error`는 기록 검사가 거부한다 | [workflow_guard_probe.txt](workflow_guard_probe.txt) |
| hosted runner로 넘어가지 않는다. runner가 없을 때 성공으로 치지 않는다 | 넘어가는 길이 없다. `runs-on`이 self-hosted 목록이 아니면 `make docs-check`가 실패한다 | [workflow_guard_probe.txt](workflow_guard_probe.txt) |
| 돈이 드는 것을 더하지 않는다. 필요 없는 cache와 artifact를 두지 않는다 | self-hosted runner는 무료다(GitHub의 billing 문서, 2026-12-21). `cache: false`. 첫 run이 올린 cache 둘은 지웠다 | [runners_and_settings.txt](runners_and_settings.txt) (남은 26개는 hosted 때의 것이다) |
| Docker socket의 위험을 검토한다. 임의로 권한을 더하지 않는다 | runner container는 `privileged`가 아니고 Docker socket을 mount했다: job은 NAS의 root와 같다. workflow는 권한을 요구하지 않는다. ADR-022 결정 7, 위협 모델 T-44, 열린 위험 55–57 | [run_50670230500.txt](run_50670230500.txt), [run_50666261400_probe.txt](run_50666261400_probe.txt) |
| NAS의 기존 서비스와 data를 보호. 남은 test 자원을 정리 | test container는 label `aeos.owner`로 표시하고 그 label의 것만 지운다(이름으로 지우지 않는다). workspace를 비운다 | workflow, `scripts/test-integration.sh` |
| macOS: 사용자의 개발 환경과 격리 | **격리되어 있지 않다**: runner가 주인의 계정(관리자 group)으로 돈다. workflow가 할 수 있는 것(도구와 cache를 runner의 directory 안에)만 했다. 전용 계정은 주인이 정할 일로 적었다 | [run_50666261400_probe.txt](run_50666261400_probe.txt), runbook |
| 실제 runner에서 CI를 돌리고 결과를 확인 | 아래 | |

## 실제 runner에서 돌린 것

| run | commit | Linux job | macOS job | 출력 |
|---|---|---|---|---|
| 50666261400 | `fcda80a` (`runs-on`만 바꾸고 임시 probe를 넣은 것) | **failure**: `internal/configrepo`의 `TestReceiveRefusesAFileModeGitWouldTidy`. runner의 git이 2.34.1이었다 | success | [run_50666261400.txt](run_50666261400.txt), [run_50666261400_probe.txt](run_50666261400_probe.txt) |
| 50668080334 | `3edc891` | 끝나지 않았다: `make check`가 같은 까닭으로 실패한 뒤, 사용자가 runner를 다시 띄우는 동안 끊겼다(취소됨) | success (2분 19초) | 출력을 두지 않았다 |
| 50670230500 | `5d937b8` (이 변경의 workflow에 임시 단계 셋: probe, 한도 45분, 실패한 뒤에만 도는 단계) | **success**, 27분 30초. git 2.43.0. `make check` 8분 17초, `make test-integration` 17분 37초(PostgreSQL 18.7, `127.0.0.1`의 port로 붙었다), `make contract-breaking` 49초 | **success**, 1분 41초 | [run_50670230500.txt](run_50670230500.txt) |
| 마지막 commit | 임시 단계를 뺀 것 | PR #22에 적는다 | PR #22에 적는다 | — |

- **첫 실패의 까닭**: git 2.38 전에는 `index-pack --strict=badFilemode=error`가 표준이 아닌 file mode를 보지 못한다. 일회용 container에서 재었다: 2.34.1과 2.36.6은 mode `100664`의 tree를 받아들이고 2.39.5·2.40.4·2.43.0은 거부한다([git_filemode_probe.txt](git_filemode_probe.txt)). test가 맞고 runner의 git이 낮았다. 사용자가 runner의 image를 올렸다(Ubuntu 24.04, git 2.43.0).
- GitHub-hosted runner에서 마지막으로 돈 run과, 시작되지 않은 run의 알림: [runs_hosted.txt](runs_hosted.txt).
- run 50670230500의 Linux job은 임시 단계가 있는 workflow로 돌았다. 그 가운데 "실패한 뒤에만 도는 단계"는 건너뛰었고(실패가 없었다), probe는 읽기만 했다. 임시 단계를 뺀 workflow의 결과는 마지막 commit의 run이다.

## local에서 돌린 것

| 명령 | 결과 | 출력 |
|---|---|---|
| `mise exec -- make check` | exit 0 (기록 검사: 30 정책 / 30 trace 행 / 30 수용 사례) | [make_check_local.txt](make_check_local.txt) |
| `scripts/validate_bundle.py`에 workflow의 여섯 꼴을 넣어 본다 | 그대로는 통과. `macos-15`, `[macos-15, self-hosted]`, `${{ vars.RUNNER }}`, `[self-hosted]`, `continue-on-error`, 여러 줄의 목록은 모두 exit 1 | [workflow_guard_probe.txt](workflow_guard_probe.txt) |
| `scripts/ci-preflight.sh` | 개발 기계에서 exit 0. git 2.34.1의 container에서 exit 1(git이 낮다, curl이 없다). make가 없는 container에서 exit 1 | [preflight_probe.txt](preflight_probe.txt) |
| `GOFLAGS="-count=1 -timeout=20m"`로 `go vet`, `go build`, `go test` | 모두 받아들인다. test를 두 번 돌려도 "(cached)"가 아니다 | [goflags_probe.txt](goflags_probe.txt) |
| `gitleaks dir context/evidence/OPS-003`, commit 전의 `gitleaks protect --staged` | no leaks found | 출력을 두지 않았다 |

`make_check_local.txt`의 Go test 두 줄은 "(cached)"다: local에는 `GOFLAGS`가 없다(CI의 workflow만 `-count=1`을 준다).

## 확인하지 못한 것

- **push로 도는 main의 CI**: merge한 뒤에 처음 돈다(pull request에서만 도는 macOS job은 돌지 않는다. 전과 같다).
- **runner가 꺼져 있을 때**: job이 기다리다 24시간 뒤 실패한다는 것은 GitHub의 문서로 확인했고 재지 않았다. job 중에 runner가 꺼진 것은 한 번 보았다(run 50668080334: 성공으로 끝나지 않았다. 강제 취소가 필요했다).
- **취소되거나 죽은 job이 남긴 test container를 다음 job이 지우는 것**: 그 단계는 돌았지만 지울 것이 없었다. 남은 container가 있을 때 지워지는 것은 보지 못했다.
- **P1-004D가 더하는 브라우저 test**(Chromium, NAS의 kernel 4.4): 그 PR에서 처음 확인된다.
- NAS가 바쁠 때 얼마나 느려지는지. 잰 것은 한 번이다.
- macOS runner가 어떻게 뜨는지는 probe의 출력으로 미루어 적었다(launchd에 `actions.runner`가 없고 `PATH`에 terminal의 것이 있다). 주인에게 확인하지 않았다.

## 주인의 기계에 남은 것과 주인이 정할 것

- Mac mini의 `~/.local/share/mise`: 첫 run(`fcda80a`)이 mise와 도구 여덟을 받았다(workflow가 runner의 directory를 쓰게 하기 전이다). 그 뒤의 job은 쓰지 않는다.
- GitHub의 Actions cache 26개(6.7 GB): hosted runner 때의 것이다. 쓰이지 않으면 GitHub가 지운다.
- runner의 격리(macOS의 전용 계정, Linux의 전용 Docker daemon이나 가상 기계), runner container의 memory·CPU 한도: runbook에 적었다. 이 저장소의 변경이 아니다.
