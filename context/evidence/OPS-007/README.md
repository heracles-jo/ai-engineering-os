# OPS-007 증거 — CI를 GitHub-hosted Standard runner로 (ADR-032)

모두 구현한 세션(Claude Code)이 돌린 것이다. 독립 리뷰의 결과는 PR #36에 적는다.

## 지시와 승인

[지시문 원문](../../audits/2026-12-22_OWNER_INSTRUCTION_6.md). 7절이 workflow, runner에 관한 ADR과 정책, runner 검증 code, 관련 문서의 변경과 검증 통과 뒤의 main merge를 명시 승인했다.

## 전환 전에 한 것 (2026-12-22 13:55 KST쯤)

| 확인 | 결과 |
|---|---|
| 저장소의 공개 여부 (`gh repo view --json visibility`) | `PUBLIC` |
| 돌거나 기다리는 run (`gh run list --status in_progress\|queued\|waiting\|pending\|requested`) | **없음**: 취소한 run이 없다. 마지막 self-hosted run 50958599439(PR #31, `20062c5`)는 04:51:37Z에 성공으로 끝나 있었다. 그날 앞서 agent가 취소한 것은 50949664164(PR #35, `f94965e`: #34가 들어간 뒤 다시 돌려야 해서 queue에서 뺐다) 하나다 |
| 등록된 runner (`gh api …/actions/runners`) | `aeos-synology-linux-01`(online), `heracless-Mac-mini`(online). **지우지 않았다**: 주인의 기계의 일이다(ADR-032 결정 7, runbook) |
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
- cache: mise의 도구는 되살렸다("Cache restored successfully"). Go·pnpm·browser는 "Cache not found"(main이 아직 저장하지 않았다). 저장하는 단계 넷은 pull request라서 `skipped`.
- 단계별 시간과 전과의 비교는 ADR-032 결정 5.
- 뒤의 commit의 run은 PR에 적는다.

## 기록 검사가 거부하는 것

`python3 context/evidence/OPS-007/workflow_check_mutations.py` → [`workflow_check_mutations.txt`](workflow_check_mutations.txt): 32가지(바꾸지 않은 것 하나는 통과, 서른하나는 그 검사의 말로 거부), 예상과 다른 것 0, exit 0.

## local 검증

PR에 적는다(마지막 commit에서 돌린 것).

## 하지 않은 것, 남은 위험

- **cache를 저장하는 단계는 main의 push에서만 돈다**: merge 뒤 main의 run이 처음이다. 그 run과, cache가 채워진 뒤의 PR의 run 시간을 여기에 더한다.
- self-hosted runner의 등록을 지우지 않았다(주인의 일). 그때까지의 위험은 ADR-032 결정 7과 위협 모델 55번.
- 열려 있는 PR(#31, #32, #34, #35)은 merge 뒤 main을 합쳐 hosted runner에서 다시 돌린다. #34(P1-006)는 workflow를 고치므로 이 구조에 맞춰 손으로 합친다.
