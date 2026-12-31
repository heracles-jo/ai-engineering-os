# CI runner (GitHub-hosted)

CI(`.github/workflows/ci.yml`)는 GitHub의 Standard hosted runner에서만 돈다([ADR-032](../adr/ADR-032.md), 사용자 지시 2026-12-22). 저장소는 public이고 그 runner는 public 저장소에서 무료다. 저장소 주인의 self-hosted runner는 쓰지 않고 그리로 넘어가는 길도 없다. 2026-12-21–22의 self-hosted 구성([ADR-022](../adr/ADR-022.md))은 맨 아래 "지난 구성"에 그때의 글 그대로 두었다.

## job 여덟

| check의 이름 | `runs-on` | 돌리는 것 | 언제 | 한도 |
|---|---|---|---|---|
| `linux amd64 (go, web, docs)` | `ubuntu-24.04` (x64) | `make check`(Compose 구성 검사 `make compose-check`가 들어 있다), Linux binary 둘의 실행과 `make supply-chain`(P1-006, ADR-025), pull request에서 `make contract-breaking` | pull request, main의 push | 25분 (2026-12-31, ADR-032 결정 5. 2026-12-30에 7분 3초) |
| `linux amd64 (integration)` | `ubuntu-24.04` | console의 build(`make web-install web-dist`), `make test-integration` | pull request, main의 push | 55분 (2026-12-31, ADR-032 결정 5. 2026-12-30에 19분 47초) |
| `linux amd64 (e2e)` | `ubuntu-24.04` | Chromium 설치, `make test-e2e` | pull request, main의 push | 10분 |
| `linux amd64 (compose)` | `ubuntu-24.04` | `make test-compose`: ADR-025의 개발 배포를 Linux host에서 실제로 띄웠다 내린다(P1-006) | pull request, main의 push | 15분 |
| `macos arm64 (go)` | `macos-15` (arm64) | `make fmt-check vet test-others build build-linux`: `make go-check`에서 아래 두 줄의 package 하나를 뺀 것 | pull request | 20분 (2026-12-28, 나눈 뒤 run 하나: 3분 30초. 나누기 전 2026-12-24: 7분 41초–8분 21초) |
| `macos arm64 (configsync)` | `macos-15` (arm64) | `go test` 둘(`$OTHER_FIRST`의 것과 그 나머지), 둘 다 `-skip "$REVIEW_TESTS|$WALK_TESTS"`: `internal/worker/configsync`의 test에서 아래 두 줄의 것을 뺀 것 (2026-12-28, ADR-032 결정 2의 추가 둘) | pull request | 25분 (2026-12-31: 20분이던 때 Go의 10분에 끊긴 run이 11분 2초) |
| `macos arm64 (configsync, reviews)` | `macos-15` (arm64) | `go test` 둘(`-run "$REVIEW_FIRST"`와 `-run "$REVIEW_TESTS"`의 나머지): 같은 package에서 이름이 `TestR`와 숫자, `TestReport22`, `TestReport23`으로 시작하는 test | pull request | 20분 |
| `macos arm64 (configsync, walks)` | `macos-15` (arm64) | `go test` 둘(`-run "$WALK_FIRST"`와 `-run "$WALK_TESTS"`의 나머지), 둘 다 `-skip "$REVIEW_TESTS"`: 같은 package의 무작위 걸음과 표 (2026-12-30, ADR-032 결정 2의 추가 셋. 소유자 결정 42 ■ 3이 승인했다) | pull request | 20분 |

- job은 서로 기다리지 않고 나란히 돈다. **"CI 통과"는 그 commit의 run 전체의 성공이다**: `linux amd64 (go, web, docs)` 하나의 성공은 통합 test와 e2e test의 통과를 뜻하지 않는다.
- 같은 branch에 새 commit이 오면 앞의 run은 취소된다(`concurrency`).
- 잰 시간은 ADR-032 결정 5에 있다. macOS의 시험을 나눈 뒤(2026-12-28)의 시간은 결정 2의 추가에 있다.

run이 어느 runner에서 돌았는지 보기: `gh api repos/<owner>/<repo>/actions/runs/<id>/jobs --jq '.jobs[] | "\(.name) \(.runner_group_name) \(.labels|join(","))"'`. hosted runner의 group은 `GitHub Actions`다.

## runner의 image가 주는 것

`mise.toml`이 고정하는 것(Go, Node, pnpm, buf, vacuum, protoc plugin, gitleaks, syft, osv-scanner)은 job이 스스로 받는다. `make supply-chain`의 govulncheck와 go-licenses는 version을 적은 `go run`으로 받는다(ADR-025). **나머지는 image의 것이고 GitHub가 주마다 바꾼다**: 이 저장소는 image를 고정하지 않는다. job의 `scripts/ci-preflight.sh`가 아래 표의 도구가 있는지, git의 version, (Docker를 쓰는 job에서) Docker daemon이 답하는지를 확인하고, 없거나 낮으면 이유를 말하고 job을 멈춘다. 확인한 version은 job의 log에 남는다.

| 도구 | 조건 | 왜 |
|---|---|---|
| git | **2.38 이상** | 설정 저장소는 git이 정리해 보여 주는 file mode(`100664` 따위)를 `index-pack --strict=badFilemode=error`로 거부한다. 옛 git은 tree의 mode를 정리한 뒤에 검사해서 그런 mode를 보지 못한다. 잰 것: 2.34.1과 2.36.6·2.37.0·2.37.1·2.37.2는 받아들이고 2.37.3·2.37.7·2.38.0과 2.39.5·2.40.4·2.43.0은 거부한다(경계는 2.37.2와 2.37.3 사이다. 고친 것은 2.37.3과 2.38.0의 release note에 있다: ADR-028 배경). 받아들이는 git에서는 `internal/configrepo`의 `TestReceiveRefusesAFileModeGitWouldTidy`가 실패한다(runner의 git이 2.34.1일 때 그랬다). 조건은 2.38 그대로다: preflight는 major.minor만 견주므로 그 검사가 있는 2.37.3–2.37.7의 runner도 멈추고, 그때 preflight가 내는 문구("it does not refuse a non-canonical file mode")는 그 git에는 맞지 않는다(script는 gate라 P1-002B가 고치지 않았다: ADR-028 한계 6) |
| make, C compiler(`cc`), python3, openssl, curl, tar | 있어야 한다 | `Makefile`, Go의 cgo, `scripts/*.py`(표준 library만 쓴다), `scripts/test-integration.sh`의 password 생성, mise의 설치 |
| Docker (Linux job 모두) | CLI가 있고 daemon이 답한다. **`docker compose` plugin이 있다** | `scripts/test-integration.sh`와 `scripts/test-e2e.sh`가 digest로 고정한 PostgreSQL을 `-p 127.0.0.1::5432`로 띄우고 그 port로 붙는다. `make compose-check`(`make check`의 일부)가 `docker compose config`로 구성을 렌더링해 허용 목록에 대고, `make test-compose`가 배포를 띄운다(ADR-025). preflight는 plugin이 있는지만 본다: version은 견주지 않고 log에 남긴다. 잰 것: 2.25.0 이하는 이 구성을 다르게 렌더링해 `make compose-check`가 실패한다(ADR-025 한계 1). 2026-12-22의 image: Engine 28.0.4, Compose v2.38.2 |
| 밖으로 나가는 network | GitHub, mise가 받는 곳, Go module proxy, npm registry, Docker Hub와 gitleaks image의 registry, 취약점 DB(OSV의 offline DB, vuln.go.dev) | 도구·module·browser는 cache에 있으면 받지 않는다. **취약점 DB는 run마다 받는다**(`make supply-chain`). osv-scanner는 의존성 목록을 밖으로 보내지 않고 받아 온 DB와 대조한다 |
| Chromium (`(e2e)` job) | Playwright의 `install --with-deps chromium`이 browser를 받고(cache에 있으면 받지 않는다) OS package를 설치한다 | `make test-e2e` |

이 저장소의 제품도 같은 git을 쓴다: **Control Plane을 돌리는 host의 git도 2.38 이상이어야 한다**(ADR-028).

## cache

읽는 것은 Linux job 넷(넷 모두 mise의 도구와 Go·pnpm의 cache를, `(e2e)`는 browser도), **main의 workflow대로면 저장하는 것은 main의 push의 run뿐이다**(ADR-032 결정 4). workflow를 바꾼 pull request는 cache를 저장할 수 있지만 GitHub가 그것을 그 pull request의 범위에 가둔다: main과 다른 pull request는 읽지 못한다. macOS job은 cache를 쓰지 않는다. mise의 도구는 action이 받은 직후에 저장한다(검사 전). 나머지 셋은 그 job의 검사가 통과한 뒤에 저장한다.

| cache | key의 앞머리 | 저장하는 job |
|---|---|---|
| mise의 도구 | `mise-v1-` (`jdx/mise-action`이 정한다) | `linux amd64 (go, web, docs)` |
| Go의 module과 build cache | `go-Linux-X64-` | `linux amd64 (go, web, docs)` |
| pnpm의 store | `pnpm-Linux-X64-` | `linux amd64 (go, web, docs)` |
| Playwright의 browser | `playwright-Linux-X64-` | `linux amd64 (e2e)` |

- 보기: `gh cache list`. 지우기: `gh cache delete <key>`(다음 main의 push가 다시 저장한다).
- **key 하나를 지워도 새로 받는다는 보장은 없다**: Go와 pnpm의 cache는 같은 앞머리의 다른 key로 되살아난다(`restore-keys`). cache가 깨져 job이 실패하는 것으로 보이면 그 앞머리의 key를 모두 지운다(`gh cache list --key go-Linux-X64-`로 보고 하나씩 `gh cache delete`). 그동안의 run은 모두 새로 받는다: 느려질 뿐이다.
- test는 cache와 상관없이 매번 전부 돈다(`GOFLAGS=-count=1`).
- 저장소마다 10 GB이고 7일 동안 읽히지 않은 cache는 GitHub가 지운다. 2026-12-22에 hosted runner 때(2026-12-20 전)의 cache 27개가 남아 있었다.

## 실패했을 때

- preflight에서 멈췄다: image가 바뀌어 도구가 없거나 git이 낮아진 것이다. log의 version을 보고 workflow나 조건을 고친다(gate의 변경: 사용자 승인).
- job이 시작되지 않는다: [GitHub의 상태](https://www.githubstatus.com/)를 본다. public 저장소의 Standard runner에는 요금이 없다. "spending limit" 알림이 나오면 저장소가 private으로 바뀌었거나 larger runner를 부른 것이다.
- 한도에 닿았다: 성공이 아니다. 잰 시간(ADR-032 결정 5)과 견주어 test가 느려진 것인지 runner가 느린 것인지 본다.
- 끝난 run을 다시 돌리기: 실패한 job만은 `gh run rerun <id> --failed`, 전부는 `gh run rerun <id>`. **다시 돌린 run은 처음의 commit과 그 commit의 workflow를 그대로 쓴다.** workflow가 주인의 runner를 고르는 run은 다시 돌리지 않는다: 2026-12-24부터 등록된 runner가 없어 그런 run은 받을 runner 없이 기다리다 실패하고, runner가 다시 등록되어 있으면 주인의 기계에서 돈다(아래 "보안"). 2026-12-22 14:27 KST에 main이 바뀌기 전에 만들어진 run이 그렇다(PR #36의 run만은 그 전에도 hosted였다). 가릴 때에는 시각이 아니라 그 run의 "Workflow file"의 `runs-on`을 본다. 그런 commit은 main을 합친 새 commit을 올려 새 run을 받는다.

## 보안: public 저장소

- pull request의 code는 버려지는 가상 기계에서 돈다. workflow에 secret이 없고 token은 `contents: read`다. fork의 run은 읽기만 하는 token을 받는다.
- **fork의 pull request는 workflow도 바꿔 온다.** 외부 기여자의 run은 주인이 승인해야 돈다(2026-12-22에 모든 외부 기여자로 올렸다). 보기와 되돌리기:
  - `gh api repos/<owner>/<repo>/actions/permissions/fork-pr-contributor-approval`
  - `gh api -X PUT repos/<owner>/<repo>/actions/permissions/fork-pr-contributor-approval -f approval_policy=first_time_contributors` (전의 값)
- **외부 pull request의 run을 승인하기 전에** 보는 것은 그 pull request가 고친 줄도, head의 파일도 아니고 **승인을 기다리는 바로 그 run이 쓰게 될 workflow 전체**다. `pull_request`의 run은 head를 그때의 base(main)에 합친 commit(`refs/pull/<번호>/merge`)의 workflow를 쓴다(GitHub 문서 "Events that trigger workflows"). 그래서 head의 파일과 run이 쓰는 파일은 다를 수 있다: PR #32는 workflow를 고치지 않았는데 head `26385c8`의 workflow는 주인의 runner를 불렀고 main에 합친 것은 hosted runner를 불렀다. workflow를 고친 pull request는 합친 뒤에도 고친 것이 남는다. 이미 만들어진 run은 만들어질 때의 commit을 그대로 쓴다(다시 돌려도).
  1. 기다리는 run을 찾는다: `gh run list --event pull_request --status action_required --json databaseId,headSha,headBranch,createdAt`.
  2. **그 run의 workflow 파일을 읽는다**: `https://github.com/<owner>/<repo>/actions/runs/<run id>/workflow`(run의 화면의 "Workflow file"). 그 run이 실제로 쓰는 파일이다. job마다의 `runs-on`을 모두 읽는다.
  3. 견주어 본다: 합친 commit의 파일(`gh api "repos/<owner>/<repo>/contents/.github/workflows/ci.yml?ref=refs/pull/<번호>/merge" --jq .content | base64 -d | grep -n "runs-on"`)과, `.github/workflows/`에 다른 파일이 없는지(같은 API로 directory를 읽는다). 이 ref는 base가 움직이면 바뀌므로 2를 대신하지 못한다: 둘이 다르면 2가 그 run의 것이다.
  4. 2에서 `runs-on`이 모두 `ubuntu-24.04`나 `macos-15`인 때에만 승인한다. 그 밖의 것(목록, `self-hosted`, 식, 다른 label)이 하나라도 있으면 승인하지 않는다. **2의 파일을 읽지 못했거나 그 run이 어느 runner에서 돌지 확정하지 못해도 승인하지 않는다**: 기여자에게 지금의 main을 합친 새 commit을 올려 달라고 하고 새 run을 본다.
  5. 승인한 뒤에는 run이 어디서 돌았는지 본다(이 문서 맨 위의 명령: group이 `GitHub Actions`여야 한다).
  6. 새 commit이 오면 다시 본다: 승인은 run마다다.
- **self-hosted runner의 등록은 없다 (2026-12-24부터 0개).** 소유자가 지우기로 정했고([소유자 지시 26](../../context/audits/2026-12-24_OWNER_INSTRUCTION_26.md) 1절) orchestrator가 id 21(NAS의 Linux runner)과 id 22(Mac mini의 runner)의 등록을 지웠다: 직전에 id와 이름을 확인했고 뒤에 등록이 0개인 것을 확인했다([증거](../../context/evidence/OPS-007/runner_unregistration.txt)). 지운 것은 GitHub의 등록뿐이다. 그 기계의 runner process와 container, data, 설정은 건드리지 않았다(등록이 없어 job을 받지 못한다. 멈추거나 치우는 것은 그 기계에서 소유자가 정한다). 그래서 지금은 workflow가 주인의 runner를 골라도 그 run은 돌 곳이 없다. **runner를 다시 등록하지 않는다**(public 저장소: GitHub 문서, ADR-032 결정 7). 다시 등록하면 아래의 위험이 돌아온다. 위의 승인 전 확인은 그대로 한다(hosted runner에서도 남의 code가 돈다). 등록이 다시 생겼는지는 아래 "등록 보기"로 본다. 아래는 등록이 남아 있던 때(2026-12-22–23)의 글이다. 등록이 남아 있으면 주인의 runner를 부르는 workflow의 run이 승인될 때 NAS(Docker socket: host의 root와 같다)와 Mac mini(주인의 계정)에서 돈다. 위의 확인은 사람의 눈에 기대는 것이다. **그 길을 닫는 것은 등록을 떼는 것뿐이다. 주인이 떼기를 권한다**(NAS와 Mac mini의 data와 설정은 지워지지 않는다):
  - 주인의 결정: **2026-12-24 지우기로 정했고 지웠다**(위). 그 전의 기록: 아직 없다(2026-12-22. agent가 보고에서 알렸고 답을 받지 않았다). 그때까지 지시 6의 6절 "외부 Fork PR이 Self-hosted Runner에서 실행되지 않도록 한다"는 **일부만** 채워졌다: 승인 없이는 돌지 않지만 승인되면 돈다.
  - 등록 보기: `gh api repos/<owner>/<repo>/actions/runners --jq '.runners[] | "\(.id) \(.name) \(.status)"'`
  - 등록 지우기: `gh api -X DELETE repos/<owner>/<repo>/actions/runners/<id>` (runner의 process는 그 뒤 GitHub에 붙지 못한다. NAS의 container `aeos-linux-runner`와 Mac mini의 runner process를 멈추는 것은 그 기계에서 한다)
  - 다시 쓰려면 runner를 새로 등록해야 한다. public 저장소에서는 권하지 않는다(GitHub 문서).
  - 뗀 뒤에는 이 항목과 ADR-032 결정 7, 위협 모델 55번을 고친다. (2026-12-24에 뗐고 셋을 고쳤다.)
- workflow를 고칠 때: `make docs-check`가 글자로 본다(ADR-032 결정 6에 받는 꼴과 거부하는 꼴이 있다). job은 id, `name:`, `runs-on:`의 세 줄로 시작하고, 이름은 `linux amd64 (`나 `macos arm64 (`로 시작하며 runner는 그 platform의 것이어야 한다. 주석에 `runs-on`, `uses`, `permissions`, `secrets`, `self-hosted`라고 써도(그 글자가 든 다른 낱말도) 거부한다. 꺼 놓은 job이나 `|| true`는 잡지 못하니 리뷰에서 본다.

## 지난 구성: self-hosted runner (2026-12-21 – 2026-12-22, ADR-022)

아래는 그때의 runbook이다. **지금의 CI에는 해당하지 않는다.** P1-006(PR #34)이 이 글에 더한 문장(Compose plugin, syft·osv-scanner, 취약점 DB, label로 고르는 명령)은 그 task가 self-hosted 구성일 때 쓴 것이고, 지금도 맞는 것은 위의 표에 옮겼다. 그 기계들에 남아 있는 것(도구의 directory, 익명 volume, runner의 process와 container)을 정리할 때 본다(GitHub의 등록은 2026-12-24에 지웠다: 위 "보안").

### runner 둘

| | Linux | macOS |
|---|---|---|
| 이름 (2026-12-21에 등록된 것) | `aeos-synology-linux-01` | `Mac 2` |
| `runs-on` | `[self-hosted, linux, x64, aeos-linux]` | `[self-hosted, macOS, ARM64]` |
| 돌리는 것 | job `linux amd64 (go, web, docs)`: `make check`(Compose 구성 검사 `make compose-check`가 들어 있다), Linux binary 둘의 실행과 `make supply-chain`, `make test-integration`, Chromium 설치와 `make test-e2e`, pull request에서 `make contract-breaking` | job `macos arm64 (go)`: `make go-check` (pull request에서만) |
| 어디서 | Synology NAS의 Docker container (x86_64, image `myoung34/github-runner`, host network) | Mac mini의 macOS (arm64) |
| 걸리는 시간 (2026-12-21) | 23–28분 (`843e22d`까지 일곱 번 잰 것: 도구와 module을 모두 새로 받은 run이 27분 30초, 그 뒤의 여섯이 24분 12초, 23분 24초, 23분 35초, 23분 22초, 23분 43초, 23분 54초. 그중 `make test-integration`이 17분쯤). 한도 45분 | 2분쯤. 한도 10분 |

라벨은 대소문자를 가리지 않고 맞춰진다(등록된 것은 `Linux`, `X64`이고 workflow는 `linux`, `x64`다: 그대로 job이 배정되었다). 라벨을 더하거나 바꾸면 workflow의 `runs-on`과 `scripts/validate_bundle.py`의 검사를 같이 본다.

등록 상태 보기: `gh api repos/<owner>/<repo>/actions/runners --jq '.runners[] | "\(.name) \(.status) \(.labels|map(.name)|join(","))"'`.

### runner가 갖춰야 하는 것

`mise.toml`이 고정하는 것(Go, Node, pnpm, buf, vacuum, protoc plugin, gitleaks, syft, osv-scanner)은 job이 스스로 받는다. `make supply-chain`의 govulncheck와 go-licenses는 version을 적은 `go run`으로 받는다(ADR-025). **나머지는 runner의 것이다.** GitHub-hosted runner에서는 image가 주던 것이다. job의 `scripts/ci-preflight.sh`가 아래 표의 도구가 있는지, git의 version, Docker daemon이 답하는지, Docker Compose plugin이 있는지를 확인하고, 없거나 낮으면 이유를 말하고 job을 멈춘다. Chromium은 별도 설치 단계에서 검증한다. 표의 나머지(database의 port에 닿는지, 밖으로 나가는 network)는 확인하지 않는다: job이 돌면서 드러난다.

| 도구 | 조건 | 왜 |
|---|---|---|
| git | **2.38 이상** | 설정 저장소는 git이 정리해 보여 주는 file mode(`100664` 따위)를 `index-pack --strict=badFilemode=error`로 거부한다. 옛 git은 tree의 mode를 정리한 뒤에 검사해서 그런 mode를 보지 못한다. 잰 것: 2.34.1과 2.36.6·2.37.0·2.37.1·2.37.2는 받아들이고 2.37.3·2.37.7·2.38.0과 2.39.5·2.40.4·2.43.0은 거부한다(경계는 2.37.2와 2.37.3 사이다. 고친 것은 2.37.3과 2.38.0의 release note에 있다: ADR-028 배경). 받아들이는 git에서는 `internal/configrepo`의 `TestReceiveRefusesAFileModeGitWouldTidy`가 실패한다(runner의 git이 2.34.1일 때 그랬다). 조건은 2.38 그대로다: preflight는 major.minor만 견주므로 그 검사가 있는 2.37.3–2.37.7의 runner도 멈추고, 그때 preflight가 내는 문구("it does not refuse a non-canonical file mode")는 그 git에는 맞지 않는다(script는 gate라 P1-002B가 고치지 않았다: ADR-028 한계 6) |
| make, C compiler(`cc`), python3, openssl, curl, tar | 있어야 한다 | `Makefile`, Go의 cgo, `scripts/*.py`(표준 library만 쓴다), `scripts/test-integration.sh`의 password 생성, mise의 설치 |
| Docker (Linux runner만) | CLI가 있고 daemon이 답한다. **job이 띄운 container의 `127.0.0.1:<port>`에 job이 닿아야 한다**. **`docker compose` plugin이 있어야 한다(2.26 이상: P1-006의 4차 리뷰가 잰 것으로, 2.25.0 이하는 이 구성을 다르게 렌더링해 검사가 실패한다. ADR-025 한계 1)**: `make compose-check`가 `docker compose config`로 Compose 구성을 렌더링해 허용 목록에 대고(ADR-025. daemon에 묻지 않고 container를 띄우지 않으므로 Engine의 version과 무관하다), plugin이 없으면 preflight가 `the Docker Compose plugin is not installed`로 job을 세운다. preflight는 `docker compose version`의 출력을 log에 남긴다. NAS의 runner에 plugin이 있는지는 P1-006에서 확인하지 못했다(지난 log에는 그 줄이 없었다): 없어서 job이 서면 runner의 image에 plugin을 더한다. 검사를 `--file-only`로 돌리는 것은 CI에서 거부된다 | `scripts/test-integration.sh`가 digest로 고정한 PostgreSQL을 `-p 127.0.0.1::5432`로 띄우고 그 port로 붙는다. runner가 container이고 host의 Docker를 쓰면(socket), runner container가 host의 network를 같이 써야 닿는다 |
| Chromium (Linux job) | 기존 Playwright의 `install --with-deps chromium`이 runner 컨테이너 안에서 OS 패키지를 설치한다. Ubuntu 패키지 저장소와 Playwright CDN에 접속해야 한다. | `make test-e2e`는 별도 PostgreSQL을 사용한다. 통합 테스트와 같은 소유자 label로 정리한다. |
| 밖으로 나가는 network | GitHub, mise가 받는 곳(go.dev, nodejs.org, GitHub release), Go module proxy, npm registry, Docker Hub, 취약점 DB(OSV의 offline DB, vuln.go.dev) | 도구·module·image는 처음 한 번 받고 그 뒤에는 runner에 남은 것을 쓴다. **취약점 DB는 run마다 받는다**(`make supply-chain`: osv-scanner의 `--download-offline-databases`, govulncheck). osv-scanner는 의존성 목록을 밖으로 보내 조회하지 않는다: 받아 온 DB를 runner에서 대조한다(ADR-025). govulncheck가 vuln.go.dev에 무엇을 묻는지는 확인하지 않았다. 그곳에 닿지 못하면 그 단계가 실패한다 |

이 저장소의 제품도 같은 git을 쓴다: **Control Plane을 돌리는 host의 git도 2.38 이상이어야 한다**(설정 저장소를 여는 Control Plane은 뜰 때 git의 version을 확인하고 2.38.0보다 낮으면 뜨지 않는다: ADR-028. 제품과 preflight가 version을 읽는 규칙은 같지 않다: ADR-028 한계 6).

### job이 runner에 남기는 것

hosted runner는 job마다 새 기계였다. self-hosted runner는 남는다. 그래서 workflow가 아래를 한다.

- **도구와 cache의 자리를 runner의 directory로 정한다**: `$RUNNER_TOOL_CACHE/aeos/` 아래에 mise가 받은 도구(`mise/`, `mise-cache/`, `mise-state/`), mise의 설정 directory(`mise-config/`: workflow는 아무것도 두지 않는다), Go module(`go/`), Go build cache(`go-build/`). 그래서 기본 자리인 runner를 돌리는 계정의 `~/.local/share/mise`, `~/go`, `~/Library/Caches/go-build`에는 쓰지 않고, 그 계정의 mise 설정(`~/.config/mise`, 그리고 mise가 찾아 올라가며 읽는, 작업 directory보다 위의 `mise.toml`이나 `.tool-versions`)과 Go 설정(`go env -w`의 file: `GOENV=off`)을 읽지 않는다. **runner의 process가 물려받은 환경 변수는 job에 그대로 온다.** workflow가 정한 이름의 변수는 workflow의 값이 덮지만, workflow가 정하지 않은 것(`GOMODCACHE`, mise의 global 설정 file을 가리키는 변수 따위)은 그대로 쓰여 위의 자리를 바꾼다: runner를 띄우는 shell에 Go나 mise의 변수를 두지 않는다. **그 계정의 home에 쓰이는 것이 남아 있다**: pnpm의 store(Linux job만 쓴다), Go가 적는 telemetry counter(macOS에서는 `~/Library/Application Support/go/telemetry`. 기본 mode는 밖으로 보내지 않는다). Linux job은 `XDG_CACHE_HOME`도 `$RUNNER_TOOL_CACHE/aeos/cache`로 정한다(P1-006): 그 변수를 따르는 도구의 cache(buf, osv-scanner가 받는 offline DB)는 home이 아니라 거기에 쓰인다. 그 뒤 NAS의 home에 무엇이 남는지는 다시 보지 않았다.
- **GitHub의 cache에 올리지 않는다**(`jdx/mise-action`의 `cache: false`). artifact도 없다. GitHub에 남는 것은 job의 log뿐이다.
- **test는 매번 전부 돈다**(`GOFLAGS=-count=1`): 남아 있는 Go test cache가 "(cached)"로 답하지 않는다. build cache는 쓴다.
- **test container는 표시를 달고, 그 표시의 것을 지운다**: `scripts/test-integration.sh`가 띄우는 PostgreSQL은 label `aeos.owner=ci-<runner 이름>`을 단다(local에서는 `aeos.owner=local`). job은 시작할 때와 끝날 때(앞의 단계가 실패해도 돈다. 취소된 job에서도 돌 수 있지만 끝까지 도는지는 runner와 취소의 때에 달렸고, runner가 꺼지거나 강제로 취소되면 돌지 않는다. 그때 남은 것은 다음 job의 앞쪽 정리 단계가 돌아 성공하면 지워진다) 그 label의 container를 모두, 그것이 만든 익명 volume과 함께 지운다(`docker rm -f -v`). 정리 단계는 label만 본다: 그 label을 단 container는 누가 만들었든 모두 지운다(runner는 job을 하나씩 돌므로 이 workflow가 만든 것이라면 지난 job이나 이 job의 것이다). **이름으로 지우지 않는다**: NAS에는 `aeos-`로 시작하는 다른 container가 있다(runner 자신이 `aeos-linux-runner`다). Docker가 답하지 않으면 정리 단계가 실패한다.
- **workspace를 checkout이 만든 대로 돌려놓는다**: 끝날 때 checkout이 가져온 commit으로 되돌리고 추적하지 않는 파일을 모두 지운다(작업 directory에 `.git`이 있고 이 job의 checkout이 된 때에만. runner가 꺼지거나 강제로 취소되면 돌지 않는다. `.git` 안의 config와 hook은 그대로다). 다음 job의 `actions/checkout`은 시작할 때 directory를 정리하고 그 job의 commit을 꺼낸다(이 단계와 같은 일은 아니다: 이 단계는 이 job의 commit으로 되돌리고 지운다).

Linux runner에서 `$RUNNER_TOOL_CACHE`는 container 안의 `/opt/hostedtoolcache`이고 volume이 아니다: container를 다시 만들면 그 안의 것은 사라진다. 다음 job이 무엇을 다시 받는지는 image에 든 것과 cache의 자리에 달렸다. 본 것은 한 번이다: 사용자가 runner를 다시 띄운 뒤의 run 50670230500은 도구 여덟, Go의 module, npm의 package를 모두 받았다(mise의 단계 24초). 그런 run이 한 번 27분 30초였고 그 뒤의 여섯은 24분 12초, 23분 24초, 23분 35초, 23분 22초, 23분 43초, 23분 54초였다(workflow가 조금씩 달랐다: 같은 조건에서 견준 것은 아니다). Mac mini에서는 runner directory의 `_work/_tool`이다.

runner를 비우려면 `$RUNNER_TOOL_CACHE/aeos`를 지운다(다음 job이 다시 받는다). test container가 남았는지 보려면 `docker ps -a --filter label=aeos.owner=ci-<runner 이름>`(개발 기계에서는 `label=aeos.owner=local`). **값 없이 `label=aeos.owner`로 고르지 않는다**: 오래 두는 개발 배포(`make dev-up`, [COMPOSE](COMPOSE.md))의 container도 그 이름의 label을 값 `dev`로 단다. 그것은 test의 것이 아니다.

### runner가 꺼져 있으면

job은 기다린다. 하루가 지나면 GitHub가 실패로 끝낸다. **성공으로 끝나는 길은 없고, 다른 runner로 넘어가지도 않는다.** 기다리는 CI는 통과한 CI가 아니다: merge의 조건(AGENTS.md "조건부 merge"의 CI 통과)을 채우지 못한다. runner가 job을 돌리던 중에 꺼지면 그 job은 성공으로 끝나지 않는다. 한 번 본 것(2026-12-21, runner를 다시 띄웠을 때): 돌던 job이 GitHub에 "진행 중"으로 남아 같은 branch의 다음 run을 막았고, `gh run cancel <id>`로는 풀리지 않았다. `gh api -X POST repos/<owner>/<repo>/actions/runs/<id>/force-cancel` 뒤에 "취소됨"으로 끝났고 다음 run이 시작되었다(그 명령들의 출력은 두지 않았다: 증거에는 그 run의 마지막 상태와 시각이 있다). 끝난 run을 다시 돌리려면 `gh run rerun <id> --failed`.

같은 branch에 새 commit이 오면 앞의 run은 취소된다(`concurrency`). runner 하나는 job을 하나씩 돈다: PR 둘이 같이 올라오면 뒤의 것이 기다린다.

### 보안: job이 그 기계에서 할 수 있는 것

**job은 PR의 code를 그 기계에서 그대로 실행한다**(test, build script, 의존성의 설치 script). hosted runner에서는 버려지는 가상 기계 안의 일이었다. 지금은 아니다(위협 모델 T-44).

- **Linux runner**: container 안에서 root로 돌고 host의 Docker socket을 쓴다(2026-12-21에 본 것: `privileged` 아님, 더한 capability 없음, host network, memory·CPU 한도 없음, mount는 Docker socket과 runner의 data volume). Docker socket을 쓸 수 있으면 그 host의 root와 같다: NAS의 어느 directory든 mount한 container를 띄울 수 있다. **PR의 code는 NAS 전체를 읽고 쓸 수 있다고 보아야 한다.** 한도가 없으므로 job이 NAS의 memory와 CPU를 다 쓸 수 있다(그 daemon에 container 여덟이 돌고 있었다: runner를 포함한 수다). **host network를 쓰므로 job은 NAS의 `localhost`에서 듣는 서비스와 LAN의 다른 기계에 닿는다.** NAS의 Docker server는 24.0.2다: Docker의 문서는 28 전의 version에서 `127.0.0.1`에 내놓은 port가 같은 network segment의 다른 기계에서 닿을 수 있다고 경고한다(통합 test의 database가 test 동안 그렇게 내놓인다. password는 run마다 새로 만든다. LAN에서 닿는지는 재지 않았다). **job은 runner container 자신도 들여다볼 수 있다**(`docker inspect`가 보이는 환경 변수, data volume): runner를 오래가는 personal access token으로 등록했다면 PR의 code가 그것을 읽는다.
- **macOS runner**: runner가 Mac mini의 사용자 계정으로 돈다(2026-12-21: 관리자 group의 계정이고, launchd service가 아니라 terminal에서 띄운 것으로 보인다). **PR의 code는 그 계정이 읽을 수 있는 모든 것을 읽고, 쓸 수 있는 모든 것을 고칠 수 있다**: home의 파일, SSH key, 로그인해 둔 CLI의 token, 그 terminal의 환경 변수, shell의 설정, 다른 저장소의 checkout. 그 Mac에서 닿는 network에도 닿는다. GitHub의 SSH key로는 push를, 로그인해 둔 `gh`의 token으로는 그 token의 권한만큼 merge와 저장소 설정의 변경까지 할 수 있다(아래 1–3이 기대는 설정이다).
- runner는 job 사이에 남는다: 한 job이 남긴 것(바꿔 놓은 도구, cache)이 다음 job에 영향을 줄 수 있다.

그래서 지켜야 하는 것:

1. **저장소는 private이고 쓰기 권한은 주인 한 사람이다.** 다른 사람에게 쓰기 권한을 주거나 저장소를 public으로 바꾸기 전에 runner를 떼거나 격리한다(public 저장소에서는 fork의 PR이 runner에서 code를 돌릴 수 있다. fork의 run에 승인을 요구하는 설정이 있어도 승인하면 돈다: GitHub 문서도 public 저장소에 self-hosted runner를 쓰지 말라고 한다).
2. fork의 PR에서 workflow를 돌리는 설정은 꺼 둔다(2026-12-21에 꺼져 있다: `gh api repos/<owner>/<repo>/actions/permissions/fork-pr-workflows-private-repos`).
3. workflow에 secret을 두지 않는다(지금 없다). `permissions: contents: read`, `persist-credentials: false`, action은 commit SHA로 고정. 이것들은 그대로다.
4. workflow에 `privileged`나 다른 권한을 더하지 않는다. job은 container를 `docker create`와 `docker start`로 띄울 뿐이다.

주인이 정할 수 있는 강화(이 저장소의 변경이 아니다):

- macOS: runner 전용의 표준(관리자가 아닌) 계정을 만들고 그 계정의 launchd service로 돌린다. 그러면 job이 주인의 home과 token을 읽지 못하고, terminal을 닫아도 runner가 남는다.
- Linux: runner container에 host의 Docker socket을 주는 대신, rootless Docker daemon이나 NAS의 가상 기계 안에서 runner를 돌린다. 그러면 job이 닿는 것이 그 daemon의 사용자나 가상 기계에 그친다(같은 NAS에서 root로 도는 daemon을 하나 더 두는 것은 격리가 아니다). runner container에 memory와 CPU의 한도를 준다. NAS의 Docker를 28 이상으로 올리면 `127.0.0.1`에 내놓은 port가 LAN에 보이지 않는다.
- **먼저 확인할 것**: Linux runner를 무엇으로 등록했는지. 오래가는 personal access token이 container의 환경 변수나 data volume에 있으면 job이 읽을 수 있다(이 저장소의 작업은 그것을 보지 않았다). 한 번 쓰는 등록 token으로 등록하거나, 그 token이 할 수 있는 것을 runner의 등록에 한정한다. Mac mini의 그 계정에 로그인해 둔 `gh`와 SSH key도 같다: CI만 도는 계정이면 두지 않는다.

### 처음 옮길 때 남은 것 (2026-12-21)

- 첫 실행이 Mac mini의 `~/.local/share/mise`에 mise와 도구 여덟을 받았다(workflow가 runner의 directory를 쓰게 하기 전이다). 자리를 정한 뒤의 macOS job은 runner의 directory의 것을 썼다(run 50670230500의 log). 그 directory가 그 전부터 있었는지, 주인의 다른 일이 쓰는지는 보지 않았다: 주인이 mise를 따로 쓰지 않을 때에만 지운다.
- GitHub의 cache에 hosted runner 때의 것 27개(6.7 GB)가 남아 있다. 더는 쓰이지 않고, GitHub가 일주일 동안 쓰이지 않은 cache를 지운다. 먼저 지우는 것은 주인의 선택이다.
- **NAS에 익명 volume이 셋쯤 남았을 것이다**(추정이다. NAS에서 세어 보지 않았다): `-v`를 넣기 전의 run이 통합 test의 database를 띄울 때마다 PostgreSQL의 data volume 하나를 남겼다. **이 저장소는 그것이 어느 volume인지 말할 수 없다**: label이 없고, `docker volume ls -f dangling=true`는 NAS의 다른 서비스가 남긴 volume도 보인다. 만든 때(`docker volume inspect`의 `CreatedAt`: 2026-12-20 19시와 20시 UTC)는 후보를 좁힐 뿐이다. **그것만으로 지우지 않는다**: volume마다 안을 보고 NAS의 다른 서비스의 것이 아님을 주인이 확인한 뒤에 지운다. 두어도 CI에는 영향이 없다. 개발 기계에서도 이 script는 P0-003부터 run마다 하나를 남겼다.
