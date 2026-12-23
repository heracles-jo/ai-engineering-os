# ADR-029 결정 7 (가)·(나)·(다)의 확인 (P1 gate 전, 2026-12-23 KST)

PR의 "Merged" 표시를 믿지 않고 main의 내용으로 확인했다. 대상 main은 `30e43af`(`git fetch origin` 뒤). (라)는 P1-001C가 merge된 뒤 main의 끝에서 한다.
작성 쪽(Claude Code)이 돌리고 적은 것이다. 독립 검증이 아니다.

## 파일
| 파일 | 무엇 |
|---|---|
| [not_verified_and_closed.txt](not_verified_and_closed.txt) | (나) #24·#26·#32의 `NOT_VERIFIED`와 #25의 `CLOSED_UNRESOLVED`를 따로 확인한 명령과 출력. 2026-12-24에 줄 끝 공백 열한 줄(206–211, 266, 267, 271, 274, 275행)을 지웠다(`git diff --check`). 그 밖의 글자는 바꾸지 않았다. `scripts/gen_not_verified.sh` 36행의 줄 끝 공백도 지웠다 |
| [later_commits.txt](later_commits.txt) | (다) revert commit과, 필수 task마다 그 merge 뒤에 그 파일을 건드린 main의 commit |
| [later_commits_dde676b.txt](later_commits_dde676b.txt) | 같은 것을 main `dde676b`에서 다시 낸 것(2026-12-24, P1-001C `b9f7638`과 P1-003E `dde676b`를 더했다) |
| [later_commits_ops008_dde676b.txt](later_commits_ops008_dde676b.txt) | 같은 방식을 OPS-008(PR #46)의 merge `0d20e58`에 대해 main `dde676b`에서 낸 것(2026-12-24): 돌아간 파일 없음, 더한 줄 77개 모두 그대로, 그 뒤 그 파일을 건드린 main commit 없음(빈 목록. `git log 0d20e58..origin/main -- <그 열 파일>`도 비었다) |
| [ops008_delivery.md](ops008_delivery.md) | OPS-008의 `tested`·`main_verified`가 가리키는 기록: PR #46 본문의 검증 명령·결과·commit을 2026-12-24에 읽어 옮긴 것과 위 파일의 요약 |
| [delivery_check.txt](delivery_check.txt) | (가) main commit과 PR head의 CI run, 마지막 리뷰 판정이 적힌 PR 본문의 줄, 승인의 출처를 찾은 명령 |
| [../pr_audit_30e43af.txt](../pr_audit_30e43af.txt) | 기록을 고친 뒤의 `scripts/pr-audit.py` 전체 출력과 exit |
| [scripts/](scripts/) | 위 출력을 다시 내는 script. 모두 읽기만 한다(`git merge-file -p`는 임시 파일에 쓴다). worktree의 root에서 `bash context/evidence/P1-GATE/decision7/scripts/gen_*.sh` |

## (나) PR마다 찾은 것과 판정
| PR | 도구 | 찾은 것 | 판정 |
|---|---|---|---|
| #24 P1-004E (base `agent/P1-004D-1`) | `NOT_VERIFIED`: merge commit `b84bb93`이 main의 조상이 아니다 | 같은 변경을 #29가 main `dfdb573`에 넣었다. `git diff 69f3aa2 64a2137`과 `git diff ec57500 dfdb573`의 `git patch-id --stable`이 같다(`2f2aa87c6c06`). 41 파일 모두 head와 main commit의 blob이 같다. `64a2137`·`b84bb93`·`4fb73c6`의 tree가 같다(`1d7fac969672`) | 변경이 그대로 main에 있다 |
| #32 P1-002C (base main) | `NOT_VERIFIED`: merge commit이 head가 바꾼 것과 정확히 같은 것을 바꾸지 않는다 | `git diff 5e8a496 26385c8`과 `git diff a444915 7534096`의 patch-id가 같다(`201cf00fc58c`). 23 파일 가운데 21은 blob이 같다. 다른 둘(`context/ACTIVE_TASKS.yaml`, `context/HANDOFF.md`)은 23초 먼저 main에 들어간 #31(`a444915`)이 바꾼 파일이고, `git merge-file -p <a444915> <5e8a496> <26385c8>`의 결과가 `7534096`과 byte까지 같다 | PR의 변경을 잃지 않았다. main의 다른 변경(#31)과 합쳐진 것이다 |
| #26 P1-006 (base `agent/P1-004B-1`) | `NOT_VERIFIED`: merge commit `d566531`이 main의 조상이 아니다 | head `4791f49`는 그대로 main에 있지 않다. 그 뒤 일곱 round의 수정을 더 받았다: `4791f49`는 리뷰받은 끝 `f418d8e`의 조상이고, 그 변경을 옮긴 `agent/P1-006-2`가 #34(main `5d13406`, `MERGED_INTO_MAIN`)다. #26의 18 파일을 `f418d8e`에서 `5d13406`까지 대었다: 7은 blob이 같다, 3은 main과의 3-way merge 결과와 같다, 3은 그 branch의 뒤 commit(`2f7f1b2`, `95d2618`, `339fd4b`, `c7c0c7b`, `2f0cb5b` 등)이 바꿨다, 5는 손으로 푼 충돌이다. 손으로 푼 code 파일에서 리뷰받은 변경이 더한 줄은 `main_test.go` 14/14가 있고 `ci.yml`은 6 가운데 5가 있다. 없는 하나는 `echo "XDG_CACHE_HOME=$base/cache"`이고, 그 줄이 들어 있던 self-hosted runner의 env 묶음이 main(`7534096`)에서 이미 없어졌다(`grep -c` 0). 그 결정은 ADR-032 결정 3이다: ADR-032는 main에 없고 OPS-007의 branch(PR #37)에만 있다. main에서는 ADR-025 115행이 그 줄을 뺀 것을 적었다. context 문서 셋의 줄은 main 기준으로 다시 썼다 | 잃은 것 없음. 다른 길로 main에 있다(#34). ci.yml의 한 줄은 main의 runner 전환과 합쳐지며 쓸 곳이 없어졌다 |
| #25 P1-004B (base `agent/P1-004E-1`, 닫힘) | `CLOSED_UNRESOLVED` → 기록 뒤 `CLOSED_REPLACED by #30` | head `d566531` = P1-004B(`9007a00..eedf860`, 37 파일) + #26의 squash(18 파일, tree가 `4791f49`와 같다). P1-004B 부분: `eedf860`은 리뷰받은 끝 `076edb9`의 조상이고 그 변경을 옮긴 `agent/P1-004B-2`가 #30(main `5e8a496`, `MERGED_INTO_MAIN`)이다. 37 파일을 `076edb9`에서 `5e8a496`까지 대었다: 27은 blob이 같다, 1은 3-way merge와 같다, 2(`cmd/controlplane/main.go`, `internal/controlplane/auth.go`)는 3-way 결과와의 차이가 `9c3226d`(ADR-024 결정 35)의 변경과 같다, 2는 그 branch의 뒤 commit이 바꿨다, 5는 손으로 푼 충돌이다(`main_test.go` 41/41, `THREAT_MODEL.md` 3/3의 더한 줄이 있다. context 문서 셋은 다시 썼다). P1-006 부분은 #26과 같다 | `context/audits/CLOSED_UNMERGED.json`에 `replaced_by: 30`으로 적었다. 이 파일은 감사 도구의 입력이다 |

`scripts/pr-audit.py`는 `NOT_VERIFIED`를 기록으로 닫는 꼴이 없다. 그래서 고친 뒤에도 exit 1이고 남은 셋(#24, #26, #32)은 위 표가 결정 7 (나)의 "따로 확인한 명령과 결과"다.

## (가) task의 기록에 쓴 근거
- main commit과 그 CI: `delivery_check.txt`의 `gh run list --commit`. `682f4b5`(#12, P1-001B)의 main run은 failure였고 다음 main commit `a9a578e`(#13)의 run이 성공했다. `a444915`(#31)의 main run은 cancelled였고 다음 main commit `7534096`의 run이 성공했다.
- 리뷰: PR 본문의 리뷰 표에서 마지막 범위의 줄(`delivery_check.txt`에 그 줄을 옮겼다). PR #30–#35에는 comment와 GitHub review가 없다.
- 승인: `context/audits/2026-12-22_OWNER_INSTRUCTION_9.md`의 1절(#31), 2절(#32), 3절(#34), 4절(#35). **#30의 명시 승인은 저장소 기록에서 찾지 못했다**: 그 파일은 #30을 5절 "#30 Merge 및 main 반영 확인"으로만 들고, PR #30의 본문은 "명시 승인이 필요한 PR이다"이며 comment가 없다. (2026-12-23 덧붙임: 그 뒤 대화에만 있던 소유자의 글을 [../../../audits/2026-12-23_OWNER_APPROVALS_30_38.md](../../../audits/2026-12-23_OWNER_APPROVALS_30_38.md)에 옮겨 적었고, P1-004B를 그 근거로 `DONE`으로 고쳤다.) #30·#31·#32·#34·#35는 모두 저장소 소유자의 계정으로 merge되었다(agent도 같은 계정을 쓴다).

## (다) 찾은 것
- main의 first-parent commit 39개 가운데 첫 commit을 뺀 38개는 부모가 하나이고 제목이 `(#n)`으로 끝난다(PR의 squash). 스스로 revert라고 하는 commit은 없다: `scripts/pr-audit.py`(message의 줄이 "revert"로 시작하는 commit을 나열한다)의 그 목록이 비어 있다. 넓게 찾은 `git log --first-parent origin/main -i --grep=revert`는 `7f1d88d`(OPS-004, #27) 하나를 내는데, squash message의 본문에 "그 뒤의 revert는 따로 본다", "revert 목록" 같은 도구 설명이 든 것이다(`git log -1 --format=%B 7f1d88d | grep -i revert`로 읽었다). 되돌리는 commit이 아니다.
- 필수 task 열아홉(merge commit 스물)에서 main 끝의 파일이 merge 전의 내용으로 돌아간 것은 없다.
- 더한 줄이 main 끝에 글자 그대로 남지 않은 것이 가장 많은 것은 P1-002(7422줄 가운데 651)다. 대부분은 `internal/configrepo`의 `pack.go`·`policy.go`·`git.go`·`manifest.go`이고, P1-003A(#15)가 Worker와 함께 쓰려고 그 code를 `internal/configspec`으로 옮겼다(그 넷의 빠진 줄 484 가운데 392가 main 끝의 다른 `internal/*.go`에 있다). 나머지 task의 빠진 줄은 그 뒤 task(모두 리뷰받은 PR의 squash)가 고친 것이다. 되돌린 것은 찾지 못했다.
- 한계: 줄의 대조는 글자 그대로의 대조다. 옮기거나 고친 줄이 같은 뜻인지는 위 P1-002의 넷 말고는 읽지 않았다. context의 상태 문서는 대조에서 뺐다.
