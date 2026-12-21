# 독립 리뷰 — #21·#23에 main(a6b2c85, OPS-003)을 통합한 commit

## Reviewer
- 도구: Claude Code(Claude Agent SDK의 subagent). model: Claude Fable 5.2 (`claude-fable-5-2`).
- 역할: 교차 공급자 reviewer. 기록(`context/HANDOFF.md`)에 따르면 통합의 작성자는 Codex다. 작성자의 설명·결론은 받지 않았고, `context/HANDOFF.md`·`context/PROJECT_STATUS.md`·`context/evidence/*/README.md`는 결함 목록을 만든 뒤에 "기록이 사실과 맞는가"만 보았다. (한 가지 어긋남: `git show --remerge-diff ff9fba8`의 첫 출력에 HANDOFF의 "Codex 인계" 세 줄이 같이 나와 code를 보기 전에 눈에 들어왔다. 그 뒤로는 context 문서를 빼고 diff를 읽었다. 판정에 그 문장을 근거로 쓰지 않았다.)
- 검토한 때: 2026-12-21 03:20–03:56 UTC. worktree의 tracked 파일을 고치지 않았고 commit·push·branch 이동을 하지 않았다(끝에 `git status --short` 둘 다 0줄).

## 읽은 commit
| SHA | 무엇 | 부모 |
|---|---|---|
| `ff9fba821ee68f5b752c4ce9ed9ff8d1b3ce7608` | agent/P1-004A-1 ← main merge | `7d3a2c9`, `a6b2c85` |
| `bc0c72fca56aa8d797ce13c27aa4998fb8e86541` | P1-004A 위의 test 변경 | `ff9fba8` |
| `c6a539200acbc898aa5cc33b9cf95b1437970694` | agent/P1-004D-1 ← ff9fba8 merge + 변경 | `c51b2dd`, `ff9fba8` |
| `69f3aa289f5d22835921bb8fa1dd8d32825f2f38` | agent/P1-004D-1 ← bc0c72f merge | `c6a5392`, `bc0c72f` |
| `9007a00d36c16e72b9088cef8c05ef5d36173c6a` | agent/P1-004E-1 ← 69f3aa2 merge | `b6e1926`, `69f3aa2` |

기준으로만 쓴 것: `ffd1b29`(7d3a2c9와 a6b2c85의 merge base), `7d3a2c9`, `a6b2c85`, `c51b2dd`. P1-004E의 commit(`9cd168a`, `b6e1926`)은 대상이 아니어서 읽지 않았다.

읽은 문서(worktree `P1-004D-1`, 69f3aa2): `AGENTS.md`, `prompts/roles/review.md`, `docs/adr/ADR-022.md`, `docs/runbooks/CI_RUNNERS.md`, `docs/adr/ADR-021.md`(CI·e2e 부분), `docs/security/THREAT_MODEL.md`(T-41–T-44, 열린 위험 43–57). ADR-019는 test가 보는 동작(세션을 다시 보는 간격)에 한해 제품 code의 주석과 위협 모델 T-41로 확인했다(ADR-019 전문은 읽지 않았다).

## 판정

**PASS** — high 0, medium 0, low 5.

단, 아래 "확인하지 못한 것" 1번: **69f3aa2(PR #23의 head)의 Linux CI job은 검토를 마친 때(03:56 UTC)까지 `queued`였다.** 이 판정은 diff에 대한 것이고 "CI 통과(최신 commit)"를 대신하지 않는다.

## 결함

### L1 (low) — Linux job의 제한 시간 45분에 e2e가 더해져 여유가 줄었고, 그 측정이 문서에 없다
- 파일:줄: `.github/workflows/ci.yml:46`(`timeout-minutes: 45`), `:95-97`(e2e 두 단계); `docs/adr/ADR-022.md:89`("45분은 잰 시간의 1.6배쯤이다"), `docs/runbooks/CI_RUNNERS.md:13`("23–28분 … 한도 45분").
- 근거: 45분은 e2e가 없는 job을 잰 값(27분 30초)에 맞춘 것이다(ADR-022 결정 8). 통합은 P1-004D의 `timeout-minutes: 20`을 버리고 main의 45를 그대로 두면서 e2e 단계 둘을 넣었다. e2e를 포함해 끝까지 돈 Linux job은 하나뿐이고(run 50714628075, `9007a00`) **38분 18초**였다(02:55:48→03:34:06Z: `make check` 10분 37초, `make test-integration` 20분 17초, browser 설치 4분 39초, `make test-e2e` 2분 16초). 여유는 6분 42초(1.18배)다. `make test-integration`만 해도 run마다 17분 15초–20분 17초로 움직였다.
- 영향: 한도에 닿으면 job은 실패한다(성공이 아니다: 닫힌 쪽). 그래서 low다. 하지만 NAS가 조금 바쁘면 test의 결함이 아닌 까닭으로 CI가 실패한다. 값을 올리는 것은 gate의 변경이어서 사용자 승인이 필요하다(ADR-022 승인 3은 "15→45"다).
- 재현: `gh run view 50714628075 --json jobs`의 step 시각.
- 주의: 그 run은 9007a00의 것이다(P1-004E의 test가 `make check`에 더해져 있다). 69f3aa2 자체의 시간은 재지 못했다.

### L2 (low) — e2e가 self-hosted runner에 남기는 것과 새로 믿는 것이 runbook·위협 모델에 다 적히지 않았다
- 파일:줄: `docs/runbooks/CI_RUNNERS.md:11`(Linux job이 "돌리는 것"에 `make test-e2e`와 browser 설치가 없다), `:37`(`$RUNNER_TOOL_CACHE/aeos/` 아래의 목록에 `playwright/`가 없다), `:45`("runner를 비우려면 `$RUNNER_TOOL_CACHE/aeos`를 지운다": apt로 깐 것은 거기에 없다), `docs/security/THREAT_MODEL.md:78`(T-44의 의존성 목록 "npm, Go module, mise가 받는 도구, action"), `:148`(56번의 남는 것 목록), `docs/adr/ADR-022.md:33`(결정 3-2의 목록).
- 근거: 통합이 더한 것은 `ci.yml:68`의 `PLAYWRIGHT_BROWSERS_PATH=$base/playwright`와 runbook `:28`의 한 줄("Chromium (Linux job) | … runner 컨테이너 안에서 OS 패키지를 설치한다 …")이다. 그 한 줄은 사실이다. 하지만 `ci.yml:96`의 `pnpm exec playwright install --with-deps chromium`은 남는 runner container 안에서 root로 `apt-get`을 돌린다(run 50714628075의 log: "Installing dependencies..." 뒤 `Setting up …` 96줄). hosted runner에서는 버려지는 기계의 일이었다. 남는 것: (1) system에 깔린 OS package(버전 고정 없음, Ubuntu 저장소), (2) `$RUNNER_TOOL_CACHE/aeos/playwright`의 browser, (3) 임시 directory의 `playwright-transform-cache-<uid>`와 `node-compile-cache`(내 기계에서 `TMPDIR`을 따로 주고 `make test-e2e`를 돌려 본 것이다: script의 `$WORK`는 지워지고 이 둘이 남았다. NAS에서 보지는 않았다). 새로 믿는 것: Ubuntu package 저장소와 Playwright CDN.
- 영향: 보안 경계가 새로 뚫린 것은 아니다(ADR-022 결정 7이 이미 "PR의 code와 의존성이 NAS의 root와 같은 권한으로 돈다"를 받아들였다. workflow의 `permissions`도 그대로다). 문서가 "job이 runner에 남기는 것"을 다 적는다고 읽히는데 빠진 것이 있다.
- 재현: `gh run view 50714628075 --log | grep 'browser for the end-to-end test' | grep -c 'Setting up'` → 96. 임시 directory는 아래 "실행한 명령" 6번.

### L3 (low) — `context/HANDOFF.md`가 통합 뒤의 사실과 어긋나는 문장을 같은 문서 안에 둔다
- 파일:줄 (69f3aa2): `context/HANDOFF.md:11` "**OPS-003: IN_REVIEW** … 둘의 명시 승인을 받은 뒤 merge한다. merge한 뒤 열려 있는 PR(#21, #23)의 branch에 main을 merge해 다시 검증한다" ↔ `:16` "main은 `a6b2c85`(PR #22)", `:63` "## OPS-003 (DONE)"(둘은 통합이 고친 줄이다). `:4` "#21 CI 50710019696 대기" ↔ 그 run은 실패로 끝났고(Linux job의 `make check`) 그것을 고친 `bc0c72f`가 이 tree에 들어 있다. `:23` "**PR #21과 이 PR의 CI가 돌지 못한다**"(hosted runner 때의 문장) ↔ `:5`의 통합 기록.
- 파일:줄 (bc0c72f): `context/HANDOFF.md:9`가 같은 "OPS-003: IN_REVIEW"다. bc0c72f의 HANDOFF에는 실패한 run 50710019696과 test 수정이 없다(`context/evidence/P1-004A/README.md:116-120`에는 있다).
- 근거: `git show --remerge-diff ff9fba8 -- context/HANDOFF.md`: 통합은 제목, "main은 …" 줄, "## OPS-003 (IN_REVIEW)" → "(DONE)"을 손으로 고쳤고 "지금 상태"의 첫 항목은 main의 것을 그대로 두었다.
- 영향: 다음에 읽는 agent가 OPS-003을 아직 승인 전으로 읽을 수 있다. 실제 상태는 `gh pr view 22`(MERGED, mergeCommit a6b2c85)다.
- 사실로 확인한 기록: `context/evidence/P1-004A/README.md:118`("CI 50710019696에서 … 첫 조회 전에 빈 슬라이스를 읽었다", "서버 변경 없음")은 log와 diff에 맞다. `PROJECT_STATUS.md:70-71`(69f3aa2)의 두 줄도 맞다(#22 head `7e5f34f`, run 50706914783 success, main `a6b2c85`).

### L4 (low) — 기능 변경이 merge commit 안에 들어 있다
- 파일:줄: `c6a5392`의 `scripts/test-e2e.sh`(+15/−8: `docker run` → `docker create`+`start`, label, id로 `-v`와 함께 삭제, `sed -n '1s/.*://p'`), `.github/workflows/ci.yml:68`, `docs/runbooks/CI_RUNNERS.md:28`, `context/ACTIVE_TASKS.yaml:3`. `ff9fba8`의 `docs/adr/ADR-022.md:3`(상태 줄), `context/ACTIVE_TASKS.yaml:394-395`(OPS-003 `DONE`, `merged`).
- 근거: `git show --remerge-diff c6a5392 --stat`에서 충돌이 없던 파일 넷(`ACTIVE_TASKS.yaml`, `CI_RUNNERS.md`, `test-e2e.sh`, 그리고 `ci.yml`의 충돌 밖 한 줄)이 자동 merge와 다르다. `ff9fba8`도 충돌이 없던 `ADR-022.md`와 `ACTIVE_TASKS.yaml`이 다르다.
- 영향: 내용은 아래 질문 1·3에서 한 줄씩 확인했고 틀린 것은 없다. 다만 이 변경들은 따로 된 commit이 아니어서 그것만 되돌릴 수 없고(merge 전체를 되돌려야 한다), 통합을 "main을 합쳤다"로 읽는 사람은 검증 script와 workflow의 변경(gate 자체의 변경: 명시 승인 대상)을 놓칠 수 있다. HANDOFF `:5`는 "workflow·검증 script 변경은 사람 승인 대상"이라고 적었다: 맞다.

### L5 (low) — `ACTIVE_TASKS.yaml`의 OPS-003 `merged` 줄이 PR의 run을 merge commit 옆에 적는다
- 파일:줄: `context/ACTIVE_TASKS.yaml:395` `"merged": "a6b2c85 (#22, 2026-12-21, CI 50706914783 성공)"`.
- 근거: run 50706914783은 PR head `7e5f34f`의 run이다(`gh run view 50706914783`: headSha 7e5f34f, pull_request, success). merge commit `a6b2c85`의 main run은 50709692992다(push, success). 둘 다 성공이어서 결론은 같다. AGENTS.md의 "merge 뒤 main의 CI를 확인"에 해당하는 run이 기록에 없다.

## 질문의 답

### 1. 통합이 어느 쪽의 변경을 잃거나 바꿨는가 — 잃은 것 없음. 바꾼 것은 아래가 전부다

**`git diff 7d3a2c9 ff9fba8`** — 35개 파일. 파일마다 blob을 견주었다: 30개는 `ff9fba8`의 blob이 `a6b2c85`의 것과 같고 `7d3a2c9`의 blob이 merge base `ffd1b29`의 것과 같다(main에서 온 그대로: `.github/workflows/ci.yml`, `scripts/ci-preflight.sh`, `scripts/test-integration.sh`, `scripts/validate_bundle.py`, `docs/adr/ADR-004.md`, `docs/runbooks/CI_RUNNERS.md`, `context/evidence/OPS-003/*` 24개). 나머지 다섯:

| 파일 | main에서 온 것을 뺀 나머지 | 설명 |
|---|---|---|
| `docs/security/THREAT_MODEL.md` | 없음 | 충돌 둘(T-41 ↔ T-44, 43–49 ↔ 55–57)을 양쪽 다 남겨 풀었다. `git diff ffd1b29 a6b2c85`의 +/− 줄과 `git diff 7d3a2c9 ff9fba8`의 +/− 줄이 같고, `git diff ffd1b29 7d3a2c9`와 `git diff a6b2c85 ff9fba8`도 같다 |
| `docs/adr/ADR-022.md` | `:3` 상태 줄 | "결정 2–8은 제안이다 …" → "승인 (2026-12-21). PR #22에서 결정 7 … 결정 8 … 명시 승인을 기록했다. 승인 대상은 `7e5f34f`, merge는 `a6b2c85`". PR #22의 comment(2026-12-21T01:46:22Z)와 `gh pr view 22`(head 7e5f34f, mergeCommit a6b2c85)에 맞다. 그 comment 자신이 "ADR-022의 상태 줄에도 다음 commit에서 옮겨 적는다"고 한다 |
| `context/ACTIVE_TASKS.yaml` | OPS-003의 `status` `IN_REVIEW`→`DONE`, `merged` 줄 추가 | 사실에 맞다(L5의 표기만) |
| `context/HANDOFF.md` | 제목의 날짜, "Codex 인계" 절(세 항목), "main은 …" 줄, "## OPS-003 (IN_REVIEW)"→"(DONE)" | 양쪽의 절(P1-004A, OPS-003)은 모두 남았다. main 쪽에서 사라진 줄 넷(OPS-002 IN_REVIEW, P1-004A IN_PROGRESS, "main은 da0e3fc", 순서 문장)은 7d3a2c9가 이미 고친 줄이다(3-way merge가 맞게 골랐다). L3 |
| `context/PROJECT_STATUS.md` | 새 줄 하나(OPS-003 DONE …), main의 "다음: P1-004A의 독립 리뷰를 닫고 PR." 삭제 | 지워진 것은 지난 "다음" 줄이다. 양쪽의 나머지 줄은 모두 있다 |

`Makefile`, `scripts/rest-breaking.sh`, `mise.toml`은 양쪽이 같아 diff에 없다.

**`git diff c51b2dd c6a5392`** — ff9fba8에서 온 그대로가 아닌 파일은 일곱:

| 파일 | ff9fba8에서 온 것을 뺀 나머지 | 설명 |
|---|---|---|
| `.github/workflows/ci.yml` | 충돌(`runs-on`·`timeout-minutes`)은 ff9fba8 쪽을 골랐다: P1-004D의 `ubuntu-24.04`와 `timeout-minutes: 20`이 사라졌다. P1-004D의 e2e 단계 둘(`:94-97`)은 남았다. 손으로 더한 것: `:68` `PLAYWRIGHT_BROWSERS_PATH=$base/playwright` | `git diff a6b2c85 69f3aa2 -- .github/workflows/ci.yml`은 +5줄뿐이다(그 env 한 줄과 e2e 단계 넷 줄). 20분은 hosted runner에서 15→20으로 올린 값이었고 45가 그것을 덮는다(L1) |
| `scripts/test-e2e.sh` | 손으로 고친 +15/−8 | 질문 3 |
| `docs/runbooks/CI_RUNNERS.md` | `:28` 한 줄 추가 | 사실에 맞다. 빠진 것은 L2 |
| `docs/security/THREAT_MODEL.md` | 없음 | 충돌 둘(T-42·T-43 ↔ T-44, 50–54 ↔ 55–57)을 양쪽 다 남겼다. 양쪽의 +/− 줄 집합이 그대로다. 번호는 T-01–T-44, 열린 위험 …49, 50–54, 55–57 순서다 |
| `context/ACTIVE_TASKS.yaml` | `:3` `"updated"` 날짜 | 양쪽의 나머지 변경은 그대로다. JSON으로 읽힌다 |
| `context/HANDOFF.md` | 제목은 P1-004D 쪽, "Codex 인계"에 두 항목 추가, 한 항목의 문장 수정 | ff9fba8 쪽에서 사라진 줄(P1-004A 절의 "화면은 없다" 따위 셋)은 c51b2dd가 고친 줄이다(base 7d3a2c9에 있고 c51b2dd에 없다: 확인했다) |
| `context/PROJECT_STATUS.md` | 새 줄 하나, ff9fba8 쪽의 "다음: P1-004D …" 삭제 | 지워진 것은 c51b2dd가 이미 바꾼 지난 "다음" 줄이다. 날짜 순서가 한 곳 어긋난다(12-21의 P1-004D 줄이 12-20의 hosted runner 줄 앞에 온다): 내용은 맞다 |

`scripts/ci-preflight.sh`, `scripts/test-integration.sh`, `scripts/validate_bundle.py`, `docs/adr/ADR-022.md`, `docs/adr/ADR-004.md`는 c6a5392·69f3aa2에서 ff9fba8의 blob 그대로다. `Makefile`은 c51b2dd의 blob 그대로다(`e3732b6`).

**`69f3aa2`, `9007a00`**: `git show --remerge-diff`가 둘 다 비어 있다(손댄 것 없음). `git diff c6a5392 69f3aa2`와 `git diff b6e1926 9007a00`은 `git diff ff9fba8 bc0c72f`와 같은 두 파일(`events_test.go`, `evidence/P1-004A/README.md`)이고, `events_test.go`와 `events.go`의 blob은 bc0c72f·69f3aa2·9007a00에서 같다.

### 2. `ci.yml`이 ADR-022를 지키는가 — 지킨다
- `runs-on`: `:43` `[self-hosted, linux, x64, aeos-linux]`, `:124` `[self-hosted, macOS, ARM64]`. 파일에 `runs-on`은 이 둘뿐이다.
- hosted runner로 넘어가는 길: 없다. workflow 파일은 `ci.yml` 하나, matrix·변수·재사용 workflow·`continue-on-error` 없음. `python3 scripts/validate_bundle.py`가 bc0c72f와 69f3aa2에서 PASS(exit 0).
- 검증 단계: `make check`, `make test-integration`, `make contract-breaking`(pull request), `make go-check`, 정리 단계 둘, workspace 되돌리기, preflight가 a6b2c85와 같고 e2e 둘이 더해졌다. 빠지거나 `if`가 붙은 것, `|| true`가 붙은 것 없다. e2e는 `make test-integration` 뒤, `make contract-breaking` 앞이다(c51b2dd의 순서 그대로). 끝의 정리 단계(`if: always()`)는 e2e의 container도 같은 label로 지운다.
- 그대로인 것: job 이름 둘, `on`, `permissions: contents: read`, `persist-credentials: false`, `concurrency`+`cancel-in-progress`, action의 SHA 둘, mise version, `timeout-minutes` 45/10, `GOFLAGS`, `GOENV`, `cache: false`.
- 권한: 늘지 않았다. `privileged`·`sudo`·secret·새 action 없음. 단 `playwright install --with-deps`는 runner container의 root로 OS package를 깐다(L2): workflow가 권한을 더 받는 것이 아니라 runner가 이미 가진 root를 쓰는 것이다.
- 실제 runner에서: `9007a00`의 run 50714628075가 두 job 모두 success(Linux 38분 18초, e2e "15 passed": P1-004E의 test 둘 포함, kernel 4.4의 NAS에서 Chromium이 돈 것을 처음 보인 run이다). `bc0c72f`의 run 50713729446도 두 job success. **69f3aa2 자신의 Linux job은 아직 돌지 않았다.**

### 3. `scripts/test-e2e.sh` — 지적할 결함 없음
- 자기가 만들지 않은 것을 지울 수 있는가: 없다. 지우는 것은 `docker create`가 돌려준 id(`$CID`)뿐이고(`:31-34`), `CID`는 create가 성공해야 채워진다(`:20`, `:46`). `-v`는 그 container의 익명 volume만 지운다. 같은 이름의 남의 container가 있으면 create가 실패하고 script는 아무것도 지우지 않는다(재현: 아래 "실행한 명령" 5번의 `name-taken`: decoy가 남았다). 이름에도 무작위 8자가 붙었다(`:19`). CI의 정리 단계는 label만 본다(ADR-022 결정 3-4가 적은 대로: 이 통합이 바꾼 것이 아니다).
- 실패 때 정리: trap은 create 앞에서 걸린다(`:41`). 재 본 것: 서버가 뜬 뒤의 실패, `docker start` 실패, `docker port` 실패, 실행 중 SIGTERM — 넷 다 container와 그 volume, `$WORK`가 없어졌고 Control Plane process가 남지 않았다. 성공한 run(`make test-e2e`, 13 passed)도 같다.
- 실패를 삼키는 곳: `docker rm`이 실패하면 "could not remove …"를 적고 exit code는 바꾸지 않는다(`:32-33`. 재 본 것: `rm-fails`). `scripts/test-integration.sh:26-27`과 같은 모양이고(a6b2c85에서 리뷰된 것), CI에서는 바로 뒤의 정리 단계가 다시 지우거나 실패한다. local에서는 그 글만 남는다. `docker port`의 실패는 `pipefail`로 script를 멈춘다(재 본 것). 그 밖의 `>/dev/null 2>&1`(`:66-68`)은 c51b2dd의 것 그대로이고 실패하면 `set -e`로 멈춘다(왜인지는 가려진다: 통합이 바꾼 줄이 아니다).
- runner에 남는 것: L2. script가 만든 것 가운데 남는 것은 보지 못했다. SIGKILL이나 강제 취소면 trap이 돌지 않는다: container는 다음 job의 앞쪽 정리 단계가 지우고(label), `$WORK`(test용 CA의 key, 서버 log)는 임시 directory에 남는다(재지 않았다. ADR-022 한계 3의 "runner의 임시 directory"에 든다).

### 4. `bc0c72f`의 test — 제품의 결함을 가리지 않는다. test 자신의 경합을 고친 것이다
- 실패한 것은 test의 code다: 옛 test는 `asked[len(asked)-1]`을 길이를 보지 않고 읽었다. run 50710019696(ff9fba8, Linux)의 log: `--- FAIL: TestWhatARoleMayBeToldIsDecidedFromTheSession (0.05s)` / `panic: runtime error: index out of range [-1]`.
- 제품 code(`internal/controlplane/events.go`, bc0c72f에서 바뀌지 않았다): stream은 `ready`를 먼저 보내고(`:329`) 그 뒤에 처음으로 저장소를 읽는다(`:346`). client가 `ready`를 받은 때에 `Read`가 아직 한 번도 기록되지 않았을 수 있다. 이것은 결함이 아니다: 구독은 자리를 읽기 전에 걸리고(`:236`), `ready`가 말한 자리 뒤의 것을 읽는다. 순서를 바꿔 달라는 요구는 ADR에 없다.
- 새 test가 보는 것: 첫 읽기가 member로 온 것을 본 뒤(`waitForRead(false)`) 역할을 admin으로 올리고, manager로 읽는 것을 기다린다(`waitForRead(true)`). `managers`는 handler의 goroutine에서만 바뀌고(`:184`, `:220`), `true`가 되는 길은 `look()`이 올라간 역할을 본 뒤뿐이다(`due.C` → `current()` → 다음 `readEvents`). 그러니 `waitForRead(true)`는 "다음 세션 확인부터 새 역할로 읽는다"가 사실일 때에만 통과한다. 단언은 약해지지 않았다(전의 조건 "마지막 읽기가 manager"는 그대로이고 "그 전에 member로 읽었다"가 더해졌다). 옛 test가 우연히 지나가던 길(첫 읽기 전에 역할이 바뀌는 것)은 이제 지나가지 않는다: 그 길의 보안 조건(읽은 뒤 역할을 잃으면 보내지 않는다)은 `TestWhatWasReadForARoleThatWasLostIsNotSent` 따위가 따로 본다(읽지 않고 이름만 확인했다).
- 반복: ff9fba8의 test는 내 기계에서 `-race -count=300`에 같은 panic으로 실패했다(재현). bc0c72f의 test는 `-race -count=300` 통과, `-race -count=200 -cpu 1,2,8`(600번) 통과, package 전체 `-race -count=3` 통과.

### 5. 문서와 구현 (통합이 건드린 문장)
- 맞는 것: `ADR-022.md:3`, `CI_RUNNERS.md:28`, `ACTIVE_TASKS.yaml`의 OPS-003, `PROJECT_STATUS.md:70-71`, `evidence/P1-004A/README.md:116-120`, HANDOFF의 "workflow와 검증 script는 #22 그대로다"(ff9fba8에서 blob이 같다), "`scripts/test-e2e.sh`는 CI 소유자 label과 container ID로 PostgreSQL과 volume을 정리한다"(재서 확인), "Chromium 13건"(내 기계에서도 13 passed).
- 어긋나는 것: L3(HANDOFF), L5(run 번호), L2(빠진 것), L1(시간).

## 실행한 명령과 결과
모두 `/Users/heracles/project/ai-engineering-os`에서 `git -C` 또는 `gh`로, 재현은 `/private/tmp/claude-501/s/646896434162/scratchpad/rv-integration/` 아래에서(`git archive <sha> | tar -x`로 꺼낸 `ff9fba8/`, `bc0c72f/`, `69f3aa2/`). 기계: macOS(arm64), Docker Desktop 29.6.2, Go 1.27.5(mise). 출력은 그 directory에 있다.

1. `git show --remerge-diff --stat` 다섯 commit → ff9fba8: 5 files(+12/−18), c6a5392: 7 files(+22/−29), 69f3aa2·9007a00: 비어 있음.
2. blob 견주기(`git rev-parse <sha>:<file>`)와 +/− 줄 집합 견주기(`git diff … | grep '^[+-]' | sort`를 `diff`) → 질문 1의 표. `THREAT_MODEL.md`는 두 merge 모두 차이 0줄.
3. `python3 scripts/validate_bundle.py`(bc0c72f, 69f3aa2) → 둘 다 `PASS: 30 policies / 30 trace rows …`, exit 0.
4. `go test -race -count=300 -run TestWhatARoleMayBeToldIsDecidedFromTheSession ./internal/controlplane/` → bc0c72f: `ok … 24.403s`(`bc0c72f_race300.txt`). ff9fba8: `--- FAIL … panic: runtime error: index out of range [-1]`, exit 1(`ff9fba8_race300.txt`). bc0c72f `-count=200 -cpu 1,2,8` → `ok … 45.712s`. bc0c72f package 전체 `-race -count=3` → `ok … 22.705s`.
5. `scripts/test-e2e.sh`(69f3aa2, `go build -o bin/ ./cmd/...`로 지은 화면 없는 binary, `AEOS_TEST_OWNER=rv-integration-claude`, 실제 docker를 부르며 한 가지 실패를 넣는 wrapper `tools/docker`):

   | 경우 | exit | container | 그 volume | `$WORK` | 남의 것 |
   |---|---|---|---|---|---|
   | 실패 없음(서버가 뜬 뒤 "the binary holds no console"로 멈춤) | 1 | 없어짐 | 없어짐 | 없어짐 | |
   | `docker start` 실패 | 125 | 없어짐 | 없어짐 | 없어짐 | |
   | 같은 이름의 container가 이미 있음 | 1 | (만들지 못함) | | 없어짐 | decoy가 그대로 남음 |
   | `docker port` 실패 | 1 | 없어짐 | 없어짐 | 없어짐 | |
   | `docker rm` 실패 | 1 | 남음 + "test-e2e: could not remove the container …" | 남음 | 없어짐 | |
   | 2.5초 뒤 SIGTERM | 143 | 없어짐 | 없어짐 | 없어짐 | |

   내가 만든 decoy와 `rm` 실패의 container는 id로 지웠다(`docker rm -f -v`). 끝에 `docker ps -a --filter label=aeos.owner=rv-integration-claude`와 `…=rv-integration-decoy`가 비어 있다. 그때 돌던 다른 label의 container(`rv-004b-claude`, `review-004e`)는 건드리지 않았다.
6. `make test-e2e`(69f3aa2 전체: `pnpm install --frozen-lockfile`, `next build`, binary, PostgreSQL 18.7, 내 기계에 있던 Chromium) → `13 passed (1.2m)`, exit 0. container·volume 없어짐, process 남지 않음. `TMPDIR`에 `node-compile-cache`, `playwright-transform-cache-501`이 남았다(`case_full.out`, `case_full.log`).
7. `gh run view`/`gh run list`/`gh pr view 22`:
   - 50710019696 (`ff9fba8`): Linux **failure**(`make check`), macOS success.
   - 50713729446 (`bc0c72f`): 두 job success(Linux 25분 42초).
   - 50710376261 (`c6a5392`): Linux cancelled(다음 push의 `concurrency`), macOS success.
   - 50714625585 (`69f3aa2`): macOS success, **Linux queued**(03:56 UTC에 본 것).
   - 50714628075 (`9007a00`): 두 job success(Linux 38분 18초, e2e 15 passed).
   - 50706914783 (`7e5f34f`, PR #22): success. 50709692992 (`a6b2c85`, main push): success.
   - PR #22: MERGED, head `7e5f34f`, mergeCommit `a6b2c85`, 승인 기록 comment 2026-12-21T01:46:22Z.
8. `git -C .claude/worktrees/P1-004A-1 status --short`, `…/P1-004D-1 status --short` → 0줄(HEAD `bc0c72f`, `69f3aa2`).

돌리지 않은 것: `make check`, `make test-integration`, `make contract-breaking`(통합된 tree에서 내 기계로는 돌리지 않았다: 위의 CI run으로 보았다).

## 확인하지 못한 것
1. **69f3aa2의 Linux CI.** run 50714625585의 Linux job이 03:56 UTC까지 `queued`다. NAS에서 e2e가 도는 것은 `9007a00`(69f3aa2 + P1-004E)의 run으로만 보았다. 69f3aa2의 job이 45분 안에 끝나는지도 보지 못했다.
2. **사용자의 승인 자체.** ADR-022의 상태 줄이 가리키는 것은 PR #22의 comment다. 그 comment는 주인의 계정으로 올라온 "Claude Code 세션의 질문에 대한 답"의 기록이다: 사용자가 그렇게 답했는지는 내가 확인할 수 없다. 그 comment가 명시한 것은 결정 7, 결정 8, merge다(ADR-022 "승인받는 것"의 1번과 4번은 merge의 승인에 든 것으로 읽었다).
3. **NAS에서의 동작.** 모든 재현은 macOS의 Docker Desktop 29.6.2에서 했다. NAS(Docker 24.0.2, kernel 4.4)에서 `test-e2e.sh`의 실패 경로, runner container에 apt package와 임시 cache가 실제로 남는지(L2의 (1)(3)은 log와 내 기계에서 본 것으로 미룬 것이다), SIGKILL·강제 취소 뒤의 상태는 보지 않았다.
4. HANDOFF의 "자동 병합 결과와 작업 파일이 일치했다", "첫 시도는 sandbox DNS 실패, 다음 시도는 포트가 두 번 출력돼 실패했다", evidence의 "Codex 새 문맥 review_stack … PASS": 확인할 수단이 없다.
5. ADR-019 전문, P1-004E의 commit, 이미 리뷰된 commit(7d3a2c9까지, c51b2dd까지, a6b2c85)의 내용: 대상이 아니어서 다시 보지 않았다. `TestWhatWasReadForARoleThatWasLostIsNotSent` 따위는 이름만 확인했다.
6. 통합된 tree 전체의 `make check`·`make test-integration`을 내 기계에서 돌리지 않았다.
