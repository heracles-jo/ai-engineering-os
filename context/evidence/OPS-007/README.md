# OPS-007 증거 — CI를 GitHub-hosted Standard runner로 (ADR-032)

모두 구현한 세션(Claude Code)이 돌린 것이다. PR #36은 첫 commit `10e912e`에서 리뷰 전에 main에 들어갔고(`5ad04ab`), 문서와 리뷰 뒤의 수정은 PR #37이다(ADR-032 "들어간 순서와 리뷰 뒤의 보완"). 독립 리뷰의 결과는 PR #37에 적는다.

## 지시와 승인

[지시문 원문](../../audits/2026-12-22_OWNER_INSTRUCTION_6.md). 7절이 workflow, runner에 관한 ADR과 정책, runner 검증 code, 관련 문서의 변경과 검증 통과 뒤의 main merge를 명시 승인했다.

## 전환 전에 한 것 (2026-12-22 13:55 KST쯤)

| 확인 | 결과 |
|---|---|
| 저장소의 공개 여부 (`gh repo view --json visibility`) | `PUBLIC` |
| 돌거나 기다리는 run (`gh run list --status in_progress\|queued\|waiting\|pending\|requested`) | **없음**: 취소한 run이 없다. 마지막 self-hosted run 50958599439(PR #31, `20062c5`)는 04:51:37Z에 성공으로 끝나 있었다. 그날 앞서 agent가 취소한 것은 50949664164(PR #35, `f94965e`: #34가 들어간 뒤 다시 돌려야 해서 queue에서 뺐다) 하나다 |
| 등록된 runner (`gh api …/actions/runners`) | 2026-12-22: `aeos-synology-linux-01`(online), `heracless-Mac-mini`(online), 그때는 지우지 않았다(주인의 결정이 없었다). **2026-12-24: 소유자 지시 26 1절의 승인으로 둘의 등록을 지웠다. 지금 0개**([runner_unregistration.txt](runner_unregistration.txt): 직전의 확인, 삭제 둘의 응답 204, 뒤의 확인 total_count=0과 두 id의 404) |
| workflow | `ci.yml` 하나 |
| secret, variable, environment | 없음 (0, 0, 0) |
| 저장소의 기본 token 권한 | `read`, PR 승인 불가 |
| 쓰기 권한 | 주인 하나 (collaborator 1), fork 0 |
| fork PR run의 승인 설정 | `first_time_contributors` → **`all_external_contributors`로 올렸다** (`gh api -X PUT …/actions/permissions/fork-pr-contributor-approval -f approval_policy=all_external_contributors`. 응답: `{"approval_policy":"all_external_contributors"}`) |
| main의 보호 규칙 | 없음 (HTTP 404 "Branch not protected"): 우회할 것이 없다 |
| GitHub의 cache | 27개 (2026-12-20 전의 hosted run이 남긴 것) |
| 이력의 비밀 scan | [`gitleaks_history.txt`](gitleaks_history.txt): 걸린 것 여덟, 모두 Go test 파일의 꾸며 낸 상수(`testCode`, `testKey`, 표의 입력값) |

## 공식 문서에서 확인한 것 (2026-12-22)

- Standard hosted runner는 public 저장소에서 무료·무제한, larger runner는 public 저장소에서도 유료: <https://docs.github.com/en/actions/reference/runners/github-hosted-runners>, <https://docs.github.com/en/billing/concepts/product-billing/github-actions>
- `ubuntu-24.04`는 x64(4 CPU, 16 GB), `macos-15`는 arm64(3 CPU, 7 GB): 같은 첫 쪽
- cache의 범위(PR의 run은 기본 branch의 범위에 쓸 수 없다), 10 GB, 7일: <https://docs.github.com/en/actions/reference/workflows-and-actions/dependency-caching>
- self-hosted runner는 public 저장소에서 거의 쓰지 말 것: <https://docs.github.com/en/actions/reference/security/secure-use>
- fork PR workflow의 승인 설정 셋: <https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/enabling-features-for-your-repository/managing-github-actions-settings-for-a-repository>
- action의 version: `actions/cache` v6.1.0 = `55cc8345863c7cc4c66a329aec7e433d2d1c52a9`(`gh api repos/actions/cache/git/ref/tags/v6.1.0`: commit), `restore`와 `save`가 그 commit에 있다. `jdx/mise-action` v5.6.2의 `cache_save` 입력은 그 commit의 `action.yml`에서 읽었다.

## hosted runner에서의 실제 실행

run [50979407387](https://github.com/heracles-jo/ai-engineering-os/actions/runs/50979407387) (PR #36, commit `10e912e`): job 넷 모두 success.

| job | runner (`gh api …/runs/<id>/jobs`) | image (log) | 시작 → 끝 (UTC) | 걸린 시간 |
|---|---|---|---|---|
| `linux amd64 (go, web, docs)` | group `GitHub Actions`, label `ubuntu-24.04` | `ubuntu-24.04` 20261129.29.1, git 2.56.1 | 05:16:21 → 05:18:15 | 1분 54초 |
| `linux amd64 (integration)` | 같음 | 같음, Docker 28.0.4 | 05:16:21 → 05:22:30 | 6분 9초 |
| `linux amd64 (e2e)` | 같음 | 같음, Docker 28.0.4 | 05:16:20 → 05:19:09 | 2분 49초 |
| `macos arm64 (go)` | group `GitHub Actions`, label `macos-15` | `macos-15-arm64` 20261207.648, Darwin 24.6.0 arm64, git 2.56.1 | 05:16:20 → 05:19:45 | 3분 25초 |

- 통합 test: package 21개 `ok`, 가장 긴 것 `internal/configrepo` 193초.
- cache: mise의 도구는 되살렸다("Cache restored successfully"). Go·pnpm·browser는 "Cache not found"(main이 아직 저장하지 않았다). 저장하는 단계 셋(Go, pnpm, browser)은 pull request라서 `skipped`이고, mise의 action은 `cache_save`가 꺼져 저장하지 않았다(action 안의 일이라 step으로는 보이지 않는다).
- 단계별 시간과 전과의 비교는 ADR-032 결정 5.
- 뒤의 commit의 run은 PR에 적는다.

### merge 뒤의 run (cache를 저장한 run과 되살린 run)

| run | commit | job과 걸린 시간 | cache |
|---|---|---|---|
| [50981145345](https://github.com/heracles-jo/ai-engineering-os/actions/runs/50981145345) (main의 push) | `5ad04ab` | `(go, web, docs)` 1분 48초, `(integration)` 5분 10초, `(e2e)` 2분 39초, macOS는 돌지 않는다 | Go·pnpm·browser를 처음 저장했다(113 MB, 138 MB, 307 MB: `gh cache list`) |
| [50982434289](https://github.com/heracles-jo/ai-engineering-os/actions/runs/50982434289) (PR #37) | `b638d01` | `(go, web, docs)` 1분 44초, `(integration)` 4분 5초, `(e2e)` 2분 29초, macOS 3분 24초. 전체 4분 5초 | 넷 다 되살렸다(log의 "Cache restored from key") |
| [50982471511](https://github.com/heracles-jo/ai-engineering-os/actions/runs/50982471511) (main의 push) | `7534096` | `(go, web, docs)` 1분 33초, `(integration)` 4분 20초, `(e2e)` 2분 38초 | |

main `a444915`(#31의 merge)의 run 50982410803은 바로 뒤의 push(`7534096`)에 밀려 취소되었다(`concurrency`): GitHub에 그 run은 `cancelled`로 남아 있고, 그 commit에서 끝까지 돈 main run은 없다. 그 내용을 담은 다음 commit `7534096`의 run 50982471511이 성공했다.

그 뒤의 hosted run(job 다섯. `gh run view <id> --json jobs`의 시작과 끝):

| run | commit | `(go, web, docs)` | `(integration)` | `(e2e)` | `(compose)` | `macos arm64 (go)` |
|---|---|---|---|---|---|---|
| 50986037828 (PR #34) | `2f0cb5b` | 1분 57초 | 5분 36초 | 2분 20초 | 1분 15초 | 3분 18초 |
| 50987714299 (main, #34의 merge) | `5d13406` | 2분 13초 | 4분 17초 | 2분 24초 | 1분 6초 | — |
| 50990026847 (PR #35) | `0d001d1` | 1분 59초 | 4분 29초 | 2분 39초 | 1분 17초 | 3분 29초 |
| 50991113641 (main, #35의 merge) | `37df047` | 1분 39초 | 4분 27초 | 2분 35초 | 1분 8초 | — |
| 50993627669 (PR #37, console을 짓는 통합 job) | `3d3f456` | 1분 36초 | 4분 41초 | 2분 37초 | 1분 9초 | 3분 36초 |

통합 job은 PR #37에서 console을 짓고 나서 test를 돌린다: 4분 41초였다(그때의 한도 15분).

**2026-12-24, main을 합친 뒤의 시간과 한도** (독립 리뷰 4차의 R4-1. `gh api repos/<owner>/<repo>/actions/runs/<id>/jobs`의 job 시작–끝):

| run | commit | `(integration)` | `macos arm64 (go)` |
|---|---|---|---|
| 51000578765 (PR #37, main을 합치기 전: 2026-12-22) | `4bc268f` | 6분 53초 | 3분 15초 |
| 51375970409 (main) | `dde676b` | 13분 48초 | — |
| 51387011528 (PR #37) | `436a58f` | **14분 45초** | 7분 41초 |
| 51398392966 (main) | `124cfa4` | 14분 27초 | — |
| 51399006092 (PR #37) | `12a2e2e` | 12분 40초 | 7분 53초 |
| 51461569079 (PR #37) | `921e729` | 13분 55초 | 7분 46초 |
| 51462886300 (PR #48: 같은 main 위의 다른 branch) | `4bad3f6` | 12분 46초 | **8분 21초** |

"—"는 main의 push의 run이다: macOS job은 pull request에서만 돈다. 굵은 글씨가 가장 긴 값이다. main을 합친 뒤의 run은 아래 여섯이고 첫 줄은 그 전의 것이다. 이 표는 한도를 정할 때까지의 run이다. 그 뒤의 run은 이 범위를 넘지 않았다: `113a969`의 run 51465391861은 다음 push가 끊어 통합과 macOS job이 끝나지 않았고, `ba0924d`의 run 51466241913은 통합 13분 1초, macOS 6분 35초였다. `(go, web, docs)`의 가장 긴 값은 run 51465391861의 3분 51초다(run 51466241913에서는 3분 43초). 통합 job에서 가장 긴 package는 run 51387011528의 `internal/configrepo` 242.4초(4분 2초)였다(같은 run의 `internal/controlplane` 238.1초. job의 log에서 읽었다). 시간은 4차의 reviewer가 GitHub에서 읽은 값이다(작성 쪽은 같은 API로 다시 읽어 맞춰 보았다: 아래 PR의 자체 점검). main의 test가 늘어 통합 job이 두 배가 되었다. 한도를 ADR-032 결정 5의 규칙으로 다시 정했다: 통합 30분(main은 20분, 이 PR의 앞 commit은 15분), macOS 20분(앞은 10분).

## 기록 검사가 거부하는 것

`python3 context/evidence/OPS-007/workflow_check_mutations.py` → [`workflow_check_mutations.txt`](workflow_check_mutations.txt): 67가지(통과해야 하는 것 둘은 통과, 예순다섯은 그 검사의 말로 거부), 예상과 다른 것 0, exit 0. `10e912e`의 검사에는 32가지였다. 독립 리뷰 둘이 찾은, 그 검사를 지나가는 길마다 한 가지씩 더했다(1차 뒤 61가지, 2차 뒤 64가지, 3차 뒤 67가지: ADR-032 결정 6). 저장한 출력은 3차의 검사 commit의 파일에서 돌린 것이다(script는 `git archive HEAD`의 사본을 쓴다). 그 commit 전(`16611df`)에는 새 세 가지가 통과했다: [`workflow_check_mutations_before_r3.txt`](workflow_check_mutations_before_r3.txt)(67가지 가운데 예상과 다른 것 3, exit 1). 통과하는 두 줄에 찍히는 acceptance의 수(`NOT_RUN 18, PARTIAL 11, PASSED 1`)는 그때의 `evals/CASES.json`의 것이고 main이 바뀌면 달라진다(거부하는 줄은 달라지지 않는다).

## local 검증

PR에 적는다(마지막 commit에서 돌린 것).

## 하지 않은 것, 남은 위험

- self-hosted runner의 등록: 2026-12-24에 지웠다(소유자 지시 26 1절, [runner_unregistration.txt](runner_unregistration.txt)). 하지 않은 것은 그 기계의 runner process와 container를 멈추거나 치우는 것이다(소유자의 기계의 일. 등록이 없어 job을 받지 못한다). 2026-12-23까지의 기록: 등록을 지우지 않았다(주인의 일), 그때까지의 위험은 ADR-032 결정 7과 위협 모델 55번.
- 전환 때 열려 있던 PR 넷: #31과 #32는 주인이 옛 commit(self-hosted의 CI 결과)에서 merge했고, 그 뒤 main의 run(50982471511, hosted)이 성공했다. #34(P1-006)와 #35(P1-004C)는 main을 합쳐 hosted runner에서 다시 돌렸고(run 50986037828, 50990026847: 성공) 명시 승인 뒤 agent가 merge했다(main `5d13406`, `37df047`. main의 run 50987714299, 50991113641: 성공).
