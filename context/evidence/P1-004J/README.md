# P1-004J · backup inventory와 검사의 강화 · Codex · 2026-12-24

기준은 작업 시작 때의 `origin/main`과 같은 `b0eca3d89fff94c292edbf00a19f972158bde53e`다. branch는 `agent/P1-004J-1`이다. POL-025·026, ADR-026 결정과 한계 24·25, [P1-004C의 여섯째·여덟째 리뷰와 옮긴 diff의 처분](../P1-004C/README.md)을 대조했다. **단위 검증까지 했다. PostgreSQL 대조와 그 변형은 컴파일만 했다.** 독립 리뷰, CI, 명시 승인, merge와 main 확인은 남았다. commit과 ADR-029 결정 5의 전달 기록은 총괄이 맡는다.

**(조정 agent가 덧붙임, 2026-12-24)** 위 문단은 구현자(Codex CLI)가 sandbox 안에서 쓴 그대로다. 그 뒤에 조정 agent가 이 변경을 commit `7745499`로 옮기고 일회용 PostgreSQL과 실제 도구로 돌린 결과는 맨 아래 "조정 agent의 실행 결과"에 있다: PostgreSQL 대조와 그 변형 둘은 이제 실행한 결과가 있다.

## 항목별 조치와 회귀 검사

파일은 모두 `internal/backup/` 아래다. 표의 J 번호는 `p1-004j-inventory-and-checks`의 하위 항목이다. 테스트는 통합 하나를 빼면 모두 `backup_test.go`에 있다. 변형은 매번 제품 파일 하나에만 적용했다. “검출”은 지목한 test가 변형에서 실패(exit 1)하고 원본에서 통과했다는 뜻이다.

| 항목 | 파일과 조치 | test | 변형과 결과 |
|---|---|---|---|
| BL-141 `p1-004j-inventory-and-checks` | `inventory.go`의 세션 설정만 바꿨다. 형식 3, `catalog.sql`, 줄의 정렬, role 이름 거부 규칙은 그대로다 | `TestSetSealedBeforeQuoteSetting`이 변경 전의 manifest 원문과 digest로 DB 대조까지 하는 `Verify`를 호출한다. 이 단위 test의 DB와 dump는 fixture다 | `backup.go`의 `manifestFormat`을 4로 올림 → 검출 |
| BL-141 J-1 B-M4, 중복 `bm4-quote-all-identifiers` | `inventory.go`의 `Database`가 읽기 전용 transaction 안에서 `SET LOCAL quote_all_identifiers = off`를 실행한다. 실제로 따옴표가 필요한 이름은 계속 거부한다 | `inventory_integration_test.go`의 `TestInventoryQuoteAllIdentifiers`. 접속 기본값 on에서 봉인·대조하고 각각 끝난 뒤 on을 확인한다. 아래의 옛 코드와 대조도 같은 test다 | 설정 한 줄 삭제, 새 쪽만 catalog 줄을 역순으로 정렬. 각각 vet·컴파일 성공, **실행 전** |
| BL-182 J-3 B-B-L1 | `outside`에 `remote.origin.url`, `extensions.worktreeconfig`, `core.hookspath`, `core.sshcommand`, `core.attributesfile`을 각각 단독으로 둔다 | `TestCreateRefuses`와 `TestVerifyRefusesWhatReadsOutsideTheSet`의 key 이름별 subtest. 검증할 때는 바꾼 파일과 manifest의 digest를 맞춘다 | `backup.go`의 `sealedConfig`에 해당 key 하나만 허용하는 변형 5개 → 각각 두 test 모두 검출 |
| BL-182 J-4 B-L2 | 같은 SET 권한을 같은 role이 서로 다른 parameter에서 위임한다. 첫 option이 둘째 위임을 풀지 못한다 | `TestGrantOrderAcrossParameters` | `backup.go`의 `inGrantOrder`에서 권한 구분에 `m[2]`만 써서 parameter 이름을 뺌 → 검출 |
| BL-182 B-L12 | 형식과 파일 목록이 맞는 manifest에서 `Restore`만 boolean `true`로 바꾸고 digest를 다시 계산한다. `Roles`가 줄을 주지 않고 `Verify`도 같은 형식 오류를 내야 한다 | `TestRoleNamesThatNeedQuotes`의 `boolean Restore` | r8l12c, `backup.go`의 `verify`에서 `json.Unmarshal`을 실행하고 오류만 무시 → 두 subtest 모두 검출. 잘린 JSON과 달리 나머지 field가 채워진다 |
| BL-182 B-L14 | `backup.go`의 `ownConfig` 거부에서 오류 종류와 접두어·경로·고정 문장 전체를 대조한다 | `TestGitSettingNotRepeated`의 봉인·검증 8건 | 문장 끝에 단어 하나 추가 → 8건 모두 검출 |
| BL-182 B-L15, 새 문맥 9차 관찰 (3) | `backup.go`의 `displayPath`는 제어 문자 등이 있는 상대 경로를 인용하고 줄바꿈을 이스케이프한다. 표시만 바꾸며 파일 접근과 manifest에는 원래 경로를 쓴다 | `TestGitSettingPathOnOneLine`이 실제 줄바꿈이 든 저장소를 봉인할 때와 파일 목록을 맞춘 사본을 검증할 때 문장 전체를 본다 | 인용을 건너뛰고 원래 경로를 출력 → 두 경로에서 검출 |
| BL-182 B-L16 | `backup.go`의 안내 명령에도 `--name-only`를 준다. subsection에 민감한 정보가 있을 수 있어 공유하지 말라고 한다 | `TestGitSettingNotRepeated` | 안내에서만 `--name-only` 삭제 → 검출 |
| BL-182 B-L19와 J의 B-L19(같은 지적) | `backup.go`의 안내가 저장소 밖에서 절대 경로로 그 파일을 보라고 한다. 시작할 때 include를 읽는 문제를 피한다 | `TestGitSettingNotRepeated` | 위치 안내를 `in that repository`로 되돌림 → 검출 |
| BL-182 J-5 B-L18 | `backup.go`의 `ownConfig`와 `check`는 실패한 검사를 말하고 Git의 stderr를 싣지 않는다. 허용된 `core.bare`에 boolean이 아닌 표시값을 주면 key 검사를 지나 `for-each-ref`가 실패한다 | `TestGitSettingValueNotRepeated`의 봉인·검증, `TestGitSettingNotRepeated`의 읽을 수 없는 설정 | `for-each-ref`와 `config`의 오류 원문을 각각 다시 출력 → 2개 검출 |
| BL-182 J-5의 나머지 Git 오류 | `backup.go`에서 `fsck --strict`, `rev-list`, 봉인 전 `git version`도 원문을 싣지 않는다. `cat-file`은 원래 싣지 않았다 | `TestCreateRefuses`의 객체 내용 불일치·엄격한 검사만 거부하는 tree·ref가 닿지 않는 commit, `TestOfflineBackup`의 version 실패 | 세 명령의 stderr를 하나씩 복원 → 3개 검출 |

관찰 (3)의 인쇄 가능한 상대 경로는 계속 보인다. ADR-026이 거부된 저장소를 이름하도록 하고 복구 절차 3단계가 그 경로에서 설정 파일을 찾기 때문이다. 이름을 가리거나 새 이름 규칙으로 거부하지 않았다. 경로 인용은 줄바꿈을 막는 처리다. 임의의 파일 이름 속 민감한 문자열을 찾아 지우지는 않는다.

## 변경 전 세트와 같은 DB의 대조

1. 제품 파일을 고치기 전 `git diff origin/main -- internal/backup`이 비어 있는 상태에서 `go test -overlay "$d/gen.json" -count=1 -v -run '^TestBaseline$' ./internal/backup`을 실행했다(exit 0). 임시 test는 기존 `newFixture`의 config를 빈 keys·repos로 바꾸고 revision을 빈 배열로, catalog를 relations 두 줄과 row security 한 줄로 두어 `f.seal`을 불렀다. 반환된 digest `3646debafe3fa82269a3164ec4e6cc4bde97b3acb3131d6a003ccbf76eead760`과 manifest 바이트를 그대로 단위 test에 고정했다. 새 코드로 다시 봉인하거나 digest를 다시 만들지 않는다.
2. 통합 test는 `testdb.New`의 일회용 DB에서만 현재 login에 DB 한정 기본값을 건다. 기존 접속은 off로 두고 새 접속은 on인지 확인한다. 저장된 설정은 두 쪽이 같으므로 설정 줄을 빼거나 다듬을 이유가 없다. `Create`와 `Database`를 거쳐 양쪽 세트를 대조하며 transaction 시작 시각만 맞춘 뒤 inventory 전체를 순서까지 비교한다. CLI의 `verify --role`과 같은 DB 읽기와 검증을 사용한다. archive 도구만 대역이다. 실제 도구와 CLI를 함께 쓰는 기존 복원 훈련은 별도다.
3. 일반 통합 실행은 현재 코드의 off와 on을 비교한다. 아래 추가 실행은 off 쪽의 `Database`와 `Create`만 기준 commit의 실제 코드로 바꾼다. 옛 쪽은 당시의 SQL도 그대로 embed한다. `go tool nm`으로 기준 package의 두 함수가 들어간 것을 확인했다. 기준 소스는 Git의 로컬 객체에서 가져온다. 아래 빈 directory는 vet의 작업 경로다. 처음에는 가상 경로만 두어 vet의 chdir이 실패했다. 별도 컴파일로 원인을 확인한 뒤 빈 directory를 두어 세 경우 모두 vet까지 다시 통과했다.

## 실행한 검사

Go 1.27.5, Git 2.54.0, macOS arm64. 기본 Go build cache에 쓸 수 없어 첫 단위 명령이 setup에서 실패했다. 이후 쓰기 가능한 임시 `GOCACHE`와 `GOPROXY=off GOTOOLCHAIN=local`을 사용했다. 수정 전 `go test -count=1 -run '^TestGitSetting|^TestGrantOrderAcrossParameters' ./internal/backup`에서 고정 문장·이상한 값·경로의 test가 실패했다. 옛 세트 test의 첫 실행에서는 임시 상위 directory가 0755여서 거부되었다. 0700 하위 directory에 세트를 재현한 뒤 통과했다.

| 명령 | 결과 |
|---|---|
| `gofmt -l internal/backup/{inventory.go,backup.go,backup_test.go,inventory_integration_test.go}` | exit 0, 출력 없음 |
| `go vet ./internal/backup/...` | exit 0 |
| `go vet -tags integration ./internal/backup/...` | exit 0 |
| `go build ./...` | exit 0. module stat cache 쓰기 권한 경고가 있었다 |
| `go test -race -count=20 ./internal/backup/...` | exit 0, 181.111초 |
| `go test -count=1 -overlay "$d/overlay.json" -run "$pattern" ./internal/backup/...` | 위 단위 변형 17개 각각 해당 test에서 exit 1. checkout 밖의 임시 제품 사본을 바꿨다 |
| `go test -c -tags integration -o "$d/it.test" ./internal/backup`와 아래 세 overlay의 vet·컴파일 | 모두 exit 0. DB 실행 결과는 없다 |
| `git diff --check`, `git diff --exit-code origin/main -- internal/backup/catalog.sql` | 각각 exit 0 |

## 총괄이 실행할 검사

이 작업에서는 네트워크와 자격 증명을 쓰지 않아 일회용 PostgreSQL 접속을 열지 않았다. Docker 접근 여부를 시험하지 않았다. 총괄은 일회용 환경에서 `scripts/test-integration.sh -v -run '^TestInventoryQuoteAllIdentifiers$'`와 기존 `make restore-test`를 실행하고 실제 PASS 줄을 확인한다. 아래는 저장소 루트에서 같은 shell로 실행하는 추가 대조다. 여기서는 컴파일 블록까지만 실행했다.

```sh
set -eu
base=b0eca3d89fff94c292edbf00a19f972158bde53e
d=$(mktemp -d)
mkdir internal/backup/baseline
trap 'rmdir internal/backup/baseline' EXIT
for f in backup.go inventory.go catalog.sql; do
  git show "$base:internal/backup/$f" > "$d/$f"
done
python3 - "$d" "$(go list -m)" <<'PY'
from pathlib import Path
import json, sys
d, module = Path(sys.argv[1]).resolve(), sys.argv[2]
p = Path("internal/backup")
test = p / "inventory_integration_test.go"
src = test.read_text()
old = 'Create(ctx, old, config, "", Database(before, cfg.User, run), run)'
assert src.count(old) == 1
src = src.replace("import (", f'import (\n oldbackup "{module}/internal/backup/baseline"')
src = src.replace(old, 'oldbackup.Create(ctx, old, config, "", oldbackup.Database(before, cfg.User, run), run)')
(d / "compare.go").write_text(src)
files = {str(p / "baseline" / f): str(d / f) for f in ("backup.go", "inventory.go", "catalog.sql")}
files[str(test)] = str(d / "compare.go")
def overlay(name, extra):
    (d / (name + ".json")).write_text(json.dumps({"Replace": {**files, **extra}}))
overlay("compare", {})
inventory = p / "inventory.go"
overlay("without", {str(inventory): str(d / "inventory.go")})
reorder = inventory.read_text().replace("slices.Sort(lines)", "slices.Sort(lines); slices.Reverse(lines)", 1)
(d / "reorder.go").write_text(reorder)
overlay("reorder", {str(inventory): str(d / "reorder.go")})
PY
for o in compare without reorder; do
  go vet -tags integration -overlay "$d/$o.json" ./internal/backup/...
  go test -tags integration -overlay "$d/$o.json" -c -o "$d/$o.test" ./internal/backup
done
go tool nm "$d/compare.test" | grep -E 'backup/baseline\.(Create|Database)' | head
```

`compare`는 통과해야 한다. `without`은 새 코드에서도 설정 한 줄을 뺀 경우로 on에서 봉인이 실패해야 한다. `reorder`는 새 쪽의 정렬만 뒤집어서 옛 세트 검증이 실패해야 한다. 두 실패 모두 실제 test에서 해당 원인으로 실패했는지 확인한다.

```sh
scripts/test-integration.sh -v -overlay "$d/compare.json" -run '^TestInventoryQuoteAllIdentifiers$'
for o in without reorder; do
  if scripts/test-integration.sh -v -overlay "$d/$o.json" -run '^TestInventoryQuoteAllIdentifiers$'; then
    echo "$o survived"
    exit 1
  fi
done
```

## 총괄에 넘기는 문장과 남은 일

- ADR-026 한계 25의 제목 뒤 본문 교체안. “P1-004J부터 inventory를 읽는 transaction은 `SET LOCAL quote_all_identifiers = off`를 실행한다. 접속 기본값이 켜져 있어도 `quote_ident`는 따옴표가 필요한 이름에만 따옴표를 붙인다. 그런 role의 거부(한계 21), 저장된 설정의 대조, 형식 3의 줄과 순서는 그대로다.”
- ADR-026의 ‘세트의 Git 저장소는 세트 안에서 완결된다’에서 ‘문장은 고정이다’부터 옛 위치 안내의 설명까지의 교체안. “거부 문장은 저장소의 상대 경로(인쇄할 수 없는 문자가 있으면 이스케이프해 한 줄로 쓴다)와 `has a git setting that no repository of a set may have (only what git init writes): from outside any repository, use git config --file /absolute/path/to/config --no-includes --name-only --list (RECOVERY.md step 3, do not share the output)`이다. 저장소 안에서 실행하면 Git이 시작할 때 include를 읽을 수 있으므로 저장소 밖에서 복구 절차 3단계의 환경으로 해당 파일의 절대 경로를 준다. 설정의 값은 목록에 나오지 않지만 subsection에 비밀이 있을 수 있어 출력을 기록하거나 나누지 않는다. 설정과 저장소 검사에 실패해도 Git의 stderr를 거부 문장에 싣지 않는다.” 같은 단락의 ‘그 출력에는 값도 나오므로’ 문장은 삭제하고 뒤의 ‘그 저장소에서 …가 key를 보인다’는 “저장소 밖에서 위 명령으로 key를 본다”로 바꾼다. 깨진 subsection의 ‘줄 번호와 경로만 말한다’는 “Git이 파일을 읽지 못했다는 고정 문장을 낸다”로 바꾼다.
- `docs/runbooks/RECOVERY.md` 3단계에도 옛 위치 안내와 값이 출력된다는 설명이 남는다. 명령의 `--list` 앞에 `--name-only`를 넣고 위 문장에 맞추는 것은 총괄에게 넘긴다.
- 범위 밖의 별도 재현. `cmd/controlplane/backup.go`의 `createFailed`에 `Dir`이 줄바꿈을 포함하는 `backup.Incomplete`를 주면 두 분기 모두 `left.Dir`을 그대로 출력해 마지막 정리 안내가 여러 줄이 된다. 예를 들어 새 세트 경로를 두 줄로 하고 directory 생성 뒤 dump가 실패하면 지울 경로를 마지막 줄만으로 알 수 없다. 코드 대조로 확인했고 CLI 실행은 하지 않았다. 주어진 범위에서 이 문장과 실제 경로 값은 바꾸지 않았다.
- 한계 24(B-M5)는 BL-183에서 소유자의 형식 결정을 기다린다. 빈 default ACL의 존재를 나타내는 줄을 추가하지 않았다. 이전 세트가 거부될 수 있기 때문이다. BL-141·182는 ADR-036 결정 6과 적용 세부 3에 따라 개발에 편입됐고 DB 권한 inventory와 거부 문장을 다루므로 merge 전에 명시 승인이 필요하다. 이 기록은 P1-004C reviewer의 판정이나 독립 승인을 대신하지 않는다.

## 조정 agent의 실행 결과 (2026-12-24)

구현자의 변경(제품 code와 test, 이 문서의 위쪽)은 고치지 않고 commit `7745499`로 옮겼다. 아래는 조정 agent가 그 commit에서 돌린 것이다. macOS arm64, Go 1.27.5, git 2.56.1, Docker 29.6.2의 일회용 PostgreSQL container(`scripts/test-integration.sh`가 띄우고 지운다). 같은 장비에서 다른 test가 함께 돌고 있었다: 시간은 조용한 장비의 것이 아니다.

| 명령 | 결과 |
|---|---|
| `gofmt -l internal/backup` | 출력 없음, 종료 상태 0 |
| `go vet ./internal/backup/...`, `go vet -tags integration ./internal/backup/...` | 둘 다 종료 상태 0 |
| `go test -race -count=20 -timeout 40m ./internal/backup/...` | `ok`, 609.3초 |
| `scripts/test-integration.sh -v -run '^TestInventoryQuoteAllIdentifiers$'` | `--- PASS: TestInventoryQuoteAllIdentifiers (0.64s)`, 종료 상태 0 |
| `make restore-test` | `--- PASS: TestBackupRestore (31.25s)`, 종료 상태 0 |
| `make check` | 종료 상태 0 |
| `make test-integration` | 종료 상태 0, package 25개가 모두 `ok`(`internal/backup` 13.5초) |
| `git diff --check origin/main..HEAD` | 종료 상태 0 |

**변경 전 code와의 대조("총괄이 실행할 검사"의 두 block을 그대로 실행).** 기준 commit `b0eca3d`의 `backup.go`·`inventory.go`·`catalog.sql`을 overlay로 `internal/backup/baseline` package에 두고, 옛 code가 봉인한 세트를 새 code가 검증하게 했다. `go tool nm`에 `backup/baseline.Create`와 `backup/baseline.Database`가 있다.

| overlay | 기대 | 결과 |
|---|---|---|
| `compare` (옛 code로 봉인, 새 code로 대조) | 통과 | `--- PASS: TestInventoryQuoteAllIdentifiers (0.50s)` |
| `without` (새 code에서 `SET LOCAL quote_all_identifiers = off` 한 줄을 뺀 것) | 실패 | `inventory_integration_test.go:80: cannot seal with quoting on`, `--- FAIL` |
| `reorder` (새 쪽의 정렬만 뒤집은 것) | 실패 | `inventory_integration_test.go:90: the previous set no longer verifies`, `--- FAIL` |

두 실패는 문서가 말한 그 원인의 줄에서 났다. overlay가 쓰는 빈 directory `internal/backup/baseline`은 실행이 끝나며 지워졌고 작업 tree에 남은 것이 없다.

**조정 agent가 고친 문서(이 commit).** 구현자가 넘긴 문장을 받아 ADR-026과 runbook을 고쳤다.
- `docs/adr/ADR-026.md` "세트의 Git 저장소는 세트 안에서 완결된다": 날짜를 단 문단을 더했다(지금의 거부 문장, 바뀐 것 셋, 그 전 문장이 그때의 것이라는 표시). 앞의 글은 지우지 않았다.
- `docs/adr/ADR-026.md` 한계 25: 닫혔다는 날짜 단 문장을 더했다.
- `docs/runbooks/RECOVERY.md` 3단계: 명령에 `--name-only`를 넣고, 값이 나온다는 설명과 "in that repository" 설명을 지금의 문장에 맞췄다. 거부 문장이 git이 한 말을 싣지 않는다는 것과 경로를 이스케이프한다는 것을 더했다.

**하지 않은 것과 남은 것.**
- 단위 변형 17개는 조정 agent가 다시 돌리지 않았다(구현자의 결과다). 통합 변형 둘은 위 표대로 돌렸다.
- Linux에서의 결과는 이 PR의 CI가 본다. 실제 `pg_dump`·`pg_restore`와 CLI는 `make restore-test`가 쓴 것이 전부다.
- 범위 밖의 발견(`cmd/controlplane/backup.go`의 `createFailed`가 줄바꿈이 든 `Dir`을 그대로 출력한다)은 이 변경에서 고치지 않았다. registry에 올린다(`context/BACKLOG.yaml`은 열려 있는 PR #53이 크게 고치고 있어, #53이 main에 들어간 뒤 이 PR 안에서 merge 전에 올린다. task 기록과 BL-141·BL-182의 상태도 그때 함께 고친다).
- 한계 24(BL-183)는 소유자의 형식 결정을 기다린다. 이 변경이 건드리지 않았다.
- 이 변경은 승인된 ADR-026의 본문과 DB 권한 inventory를 읽는 code를 고친다: 독립 리뷰와 CI 뒤에 소유자의 명시 승인을 받아야 merge한다.
