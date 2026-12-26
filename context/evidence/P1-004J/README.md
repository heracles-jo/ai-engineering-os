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
| BL-182 B-L15, 새 문맥 9차 관찰 (3) | `90b5ac3`에서는 `backup.go`의 상대 경로만 인용했고 `fileDigest`의 절대 경로와 잘못된 UTF-8을 놓쳤다. 아래 1차 뒤 수정에서 둘 다 고쳤다. OS 오류와 운영자가 준 root의 표시는 남았다 | `TestGitSettingPathOnOneLine`은 설정 문장만 보았다. 이번에 `TestRefusalPaths`·`TestGitFailures`·`TestDisplayPathBytes`로 넓혔다 | 처음에는 인용을 통째로 뺀 변형만 검출했다. 이번의 개별 위치별 결과와 남은 표시 모호성은 아래에 적었다 |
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

## 독립 리뷰 1차 뒤의 수정 (2026-12-24)

PR #57의 `90b5ac3`을 본 reviewer A는 **PASS**(low 7, 범위 밖 5), reviewer B는 **PASS**(low 11, 관찰 4)였다. 두 사람 모두 high·medium이 없었다. 두 보고서를 다 읽고 한 번에 고쳤다. 이 판정은 아래 수정 전의 것이다. 수정 뒤의 독립 리뷰와 CI, 명시 승인, merge, main 확인은 남았다. 아래 줄 번호는 따로 적지 않으면 이 수정 뒤의 것이다. 파일은 `internal/backup/` 아래다.

| id | 심각도 또는 원래 구분 | 조치와 근거, 남긴 일 |
|---|---|---|
| A-L1 | low | `backup.go:64`의 `fileDigest`도 절대 경로를 인용한다. `TestRefusalPaths`에서 줄바꿈이 든 directory를 주었다. 인용 삭제 → 검출 |
| A-L2 | low | `backup.go:91`의 `displayPath`가 UTF-8부터 검사한다. `TestDisplayPathBytes`에서 유효성 검사 생략 → 검출 |
| A-L3 | low | `backup.go`의 `gitStopReason`, `gitRefusal`, `Create`가 중단 사유를 남긴다. `TestGitFailures`에서 아래 5 × 4 변형 검출. context 종료 없이 신호로 끝난 경우와 설정 외의 원인으로 `for-each-ref`가 실패한 경우는 아래 실행 오류의 범위다 |
| A-L4 | low | left: coordinator — `docs/runbooks/RECOVERY.md` 전체 설치 복구 세트 3단계에 설정 확인 후에만 쓸 명령, 화면에 값이 나올 수 있다는 경고와 중단 때의 조치를 넣는다. 아래 문안 |
| A-L5 | low | (a) `backup_test.go`의 `TestCreateRefuses`·`TestVerifyRefusesWhatReadsOutsideTheSet`에서 `fsck`·`rev-list` 문장 전체를 본다. `fsck` 경로 앞 오류 삽입 → 검출. (b) `TestRefusalPaths`·`TestGitFailures`에서 symlink, `for-each-ref`, `fsck`, 목록에 없는 파일의 인용을 각각 빼면 검출. (c) 관찰, left: registry — `internal/backup`의 실제 catalog 출력 줄·순서가 바뀌어도 같은 새 코드끼리 비교하면 통과한다. 이전 코드가 읽은 기준 inventory와의 상시 대조가 남았다 |
| A-L6 | low | left: registry — `internal/backup.ownConfig`의 고정 문장과 `RECOVERY.md` 맨 위 목록·전체 설치 복구 세트의 3번이 겹친다. 어느 절인지 특정하는 변경은 이번에 하지 않았다 |
| A-L7 | low | left: coordinator — 승인 요청에 승인된 ADR, DB 권한 inventory, 거부 문장의 비밀 처리와 runbook 공유 주의 변경을 적는다. `expected_files`에 runbook을 더하고 task·delivery, BL-141·182, 추적표·상태 문서와 registry를 merge 전에 갱신한다 |
| A-B1 | 범위 밖 등록 대상(심각도 미지정) | left: registry — `cmd/controlplane`과 `internal/backup`에서 운영자가 준 세트 경로에 줄바꿈·제어 문자가 있으면 정리 안내 마지막 줄과 root 진단이 갈라진다. 아래 위치 참조 |
| A-B2 | 범위 밖 등록 대상(심각도 미지정) | left: registry — `internal/backup`에서 `repos/`·`keys/` 항목에 줄바꿈·제어 문자가 있고 읽기·쓰기·순회가 실패하면 OS 오류가 그 이름을 그대로 싣는다. 아래 위치 참조 |
| A-B3 | 범위 밖 등록 대상(심각도 미지정) | left: registry — `inventory.go:262,296,336`에서 DB의 role·객체 이름에 제어 문자가 있으면 표 이름은 그대로, catalog와 role은 공백 외의 제어 문자가 남는다 |
| A-B4 | 범위 밖 등록 대상(심각도 미지정) | left: registry — `internal/backup` inventory의 `standard_conforming_strings` 기본값이 봉인·대조 때 다르고 식에 역슬래시가 있으면 열·정책 또는 함수·view 정의 지문이 달라져 거부된다. 추가 session 설정은 이번 범위 밖이다. A가 언급한 `lc_monetary`·`xmloption`·`xmlbinary`의 영향은 A가 실측하지 않았다 |
| A-B5 | 범위 밖 등록 대상(심각도 미지정) | left: registry — `internal/backup`의 `TestGitSettingPathOnOneLine`과 이번 경로 test가 실제 줄바꿈 이름을 만든다. Windows native에서 만들 수 없으므로 기존 shell fixture와 함께 Windows CI 항목에 넣는다 |
| B-L1 | low | `backup.go:108,122,265`에서 시간 초과·취소·출력 한도를 구별한다. `TestGitFailures`에서 명령마다 세 중단을 각각 일반 실패로 돌린 15개 검출. `ErrInvalid` 대조는 아래 표 |
| B-L2 | low | `backup.go:64` 인용 삭제 → `TestRefusalPaths` 검출. 위 member 표를 바로잡았다. 후반은 left: registry — `internal/backup`에서 제어 문자가 든 항목의 순회·생성·복사·열기가 실패할 때의 OS 오류는 그대로다 |
| B-L3 | low | `backup.go:91`에 `utf8.ValidString`을 쓴다. `TestDisplayPathBytes`에서 잘못된 바이트 검사를 빼면 검출 |
| B-L4 | low | left: registry — `internal/backup.displayPath`에서 실제 줄바꿈이 든 최상위 이름과 인용 부호·역슬래시·n을 문자 그대로 쓴 이름의 표시가 같을 수 있다. 인쇄 가능한 이름의 표시는 그대로다 |
| B-L5 | low | `backup_test.go`에서 `fsck` 오류를 경로와 검사명 사이에 넣으면 봉인·검증 모두 검출. 설정 문장만 남기고 나머지 인용을 전부 빼면 `TestRefusalPaths`·`TestGitFailures`가 검출. 개별 위치는 아래 표 |
| B-L6 | low | left: coordinator — ADR-026 한계 25의 “(test)”를 “이전 코드로 봉인한 세트와의 일회성 대조는 P1-004J 증거에 있다. 단위 test는 고정 manifest를 읽는다”로 구체화한다. left: registry — `internal/backup`에서 migration 뒤 실제 catalog 줄·순서의 변경을 잡을 이전 inventory 기준값이 없다 |
| B-L7 | low | left: coordinator — `RECOVERY.md` 3단계에 `GIT_DIR`, `rev-list`가 받을 서명된 commit과 표준 입력, `fsck`만으로 찾지 못하는 경우와 출력 주의를 넣는다. 아래 문안 |
| B-L8 | low | left: registry — `inventory.go:58` 부근 session 목록에서 `standard_conforming_strings`를 고정하지 않았다. 접속 기본값이 바뀌면 실제 schema의 `events_type_check`처럼 역슬래시가 든 제약식이 달리 출력돼 같은 DB도 거부된다. 조정자가 등록한다 |
| B-L9 | low | `inventory_integration_test.go`의 `TestInventoryQuoteAllIdentifiers`가 실패한 단계와 걸러 낸 오류를 보인다. `TestInventoryErrorFilter`에서 원인 삭제·원문 두 곳 복원 → 3개 검출. DB 실행은 조정자에게 넘긴다 |
| B-L10 | low | left: registry — `cmd/controlplane.createFailed`의 두 `left.Dir`과 `internal/backup`의 root 두 문장. 입력 경로의 줄바꿈이 마지막 줄만 보고 지울 곳을 찾는 절차를 깨뜨린다 |
| B-L11 | low | left: coordinator — merge 전 `ACTIVE_TASKS.yaml`의 P1-004J 상태와 delivery, BL-141·182의 상태·`related_pr`·`verification_evidence`, 남은 항목의 등록, `HANDOFF.md:122`의 옛 “in that repository” 진행 기록을 갱신한다 |
| B-N1 | 관찰(결함 아님) | `backup_test.go`의 설정 문장 test 셋은 문장 전체를 대조하고 실패 때 받은 원문을 보이지 않는 선택을 유지했다 |
| B-N2 | 관찰(결함 아님) | `backup.go`의 stderr 주석을 `gitStopReason` 앞으로 옮겨 `refs/replace` 주석과 갈라졌다 |
| B-N3 | 관찰(결함 아님) | left: coordinator — ADR-026의 날짜 표시가 같은 문단의 옛 문장보다 앞에 있다. (3)을 고칠 때 옛 문장을 설명하는 날짜 표시를 유지한다 |
| B-N4 | 관찰(결함 아님) | left: registry — `internal/backup` DB role·표 이름의 제어 문자. `inventory.go:336`의 `abbreviate`는 공백만 접고 `:296`의 표 목록은 그 함수도 거치지 않는다 |

### 어느 오류를 남겼는가

**(2026-12-25 정정, 2차 B-N5)** 아래 `Run`·`RunHeeding`의 범위를 `121–156`에서 `122–157`로 바로잡았다. 신호 종료와 `cat-file`의 설명은 1차 수정 당시의 것이며 2차 뒤의 처리는 아래에 따로 적었다.

`internal/gitexec/gitexec.go:122–157`에서 `Run`은 `RunHeeding`의 오류를 그대로 준다. 먼저 표준 출력 한도를 넘으면 `gitexec.ErrOutputLimit`이고 `produced more output than the limit`라고 한다. 그다음 context가 끝났으면 명령명이 붙은 `context.DeadlineExceeded`는 `timed out`, `context.Canceled`는 `was interrupted`다. 그 밖의 `cmd.Run` 오류는 모두 `*gitexec.Error`다. 시작 실패, 비정상 종료, context가 끝나지 않은 신호 종료와 입출력 오류도 여기 든다. 이때는 기존 고정 실패 문장을 쓴다. 성공은 `nil`이다. 표준 오류가 길면 잘릴 뿐 출력 한도 오류가 되지 않는다. `ErrNotInstalled`와 경로를 찾는 오류는 `Find`의 것이다. 지금 `Run`에 다른 오류는 없다. 나중에 생길 분류 밖의 오류도 원문을 쓰지 않고 `was interrupted`로 둔다.

`git show origin/main:internal/backup/backup.go`로 `b0eca3d`의 반환식을 확인했다. 표의 세 열은 각각 `errors.Is(err, ErrInvalid)`의 변경 전 → 수정 뒤다. `version`은 세트나 저장소를 보기 전이라 경로가 없다. 나머지는 `invalid`가 검사명과 경로를 담고 `Create`의 `Incomplete`가 그 오류를 감싼다. 중단 자체로 저장소가 손상되었다고 판단할 수 없다.

| 검사 | 기준 줄 | 시간 초과 | 취소 | 출력 한도 |
|---|---|---|---|---|
| `version` | 221–223 | 아니오 → 아니오 | 아니오 → 아니오 | 아니오 → 아니오 |
| `for-each-ref` | 565–567 | 예 → 예 | 예 → 예 | 예 → 예 |
| `fsck --strict` | 572–573 | 예 → 예 | 예 → 예 | 예 → 예 |
| `rev-list` | 614–615 | 예 → 예 | 예 → 예 | 예 → 예 |
| `config` | 663–665 | 예 → 예 | 예 → 예 | 예 → 예 |

`displayPath`는 인쇄할 수 없는 문자나 잘못된 UTF-8이 있으면 `strconv.Quote`로 경로 전체를 감싼다. 잘못된 바이트 하나는 `\x`와 소문자 16진 두 자리로 보인다. 예컨대 a와 b 사이의 바이트 ff는 `"a\xffb"`, 85는 `"a\x85b"`다. 유효한 U+0085는 `"a\u0085b"`이고 유효한 한글과 U+FFFD는 그대로다. 잘못된 바이트는 문자열로 검사했다. 실제 디스크에 그런 파일을 두지는 않았다.

디렉터리 항목에서 온 경로를 거부 문장에 싣는 곳을 다시 보았다. 인용이 빠진 곳은 `fileDigest`였다. 공개 키 파일명은 `publicName`을 지난 64자리 16진수와 `.pub`뿐이다. `backup.go:628`의 키 읽기 실패는 OS 오류를 반환하지 않고 고정 문장을 낸다. 서명된 revision의 저장소 경로는 `Record.Valid`를 지난 UUID 둘로 만든다. 그래서 `rev-list`는 실제 호출에서 UUID 경로로, 공통 `gitRefusal`에서는 줄바꿈이 든 경로로도 검사했다. `cat-file`의 기존 고정 문장과 판정, `inventory.go`, `catalog.sql`, 세트 형식은 바꾸지 않았다.

- left: registry — 운영자가 준 경로는 `cmd/controlplane/backup.go:108,110`(`left.Dir`), `internal/backup/backup.go:283`(`exists already`), `:503`(`is not a directory`)에 그대로 나온다.
- left: registry — `internal/backup/backup.go`에서 OS 오류를 그대로 돌려주는 경로는 파일 열기·복사(`66–72`), 열기·동기화(`79–87`), `m.add`의 directory·파일 생성과 닫기(`183–196`), 봉인 때의 순회·상대 경로·directory 생성·키 읽기와 쓰기·복사(`324,328,339,345,352,358`), 동기화 순회(`377,381`), 검증 때의 순회·상대 경로·파일 읽기(`528,532,550`), 저장소 목록 읽기(`723,735`)다. 예컨대 읽을 권한이 없는 항목의 `open …: permission denied`는 이스케이프하지 않는다.

### 이번 실행과 변형

macOS arm64, Go 1.27.5, Git 2.54.0. 임시 `GOCACHE`와 `GOPROXY=off GOTOOLCHAIN=local GOSUMDB=off`로 실행했다. 처음에는 검증 fixture의 directory 권한, 검증 때 두 번째 저장소를 만든 위치, `refs/replace` 검사 전의 `for-each-ref` 실패로 기대한 문장에 닿지 않았다. 0700 하위 directory를 만들고 현재 저장소 옆에 두 번째 저장소를 만들도록 고쳤다. 마지막 경우에는 ref가 있다는 응답을 주었다. 해당 test를 다시 실행해 통과했다.

| 명령 | 결과 |
|---|---|
| `gofmt -l internal/backup` | exit 0, 출력 없음 |
| `go vet ./internal/backup/...`, `go vet -tags integration ./internal/backup/...` | 각각 exit 0 |
| `go build ./...` | exit 0, module stat cache 쓰기 권한 경고 |
| `go test -race -count=20 ./internal/backup/...` | exit 0, `ok` 204.131초 |
| `go test -c -tags integration -o "$d/it.test" ./internal/backup` | exit 0, DB test는 컴파일만 했다 |
| `go test -tags integration -run '^TestInventoryErrorFilter$' ./internal/backup` | exit 0, DB에 접속하지 않는 필터 test |
| `git diff --check`, `git diff --exit-code -- internal/backup/inventory.go internal/backup/catalog.sql` | 각각 exit 0 |

`TestGitFailures`는 `syncFile` test처럼 한 번에 명령 하나의 반환을 바꾼다. 각 경우 `Create`부터 호출해 문장 전체, `ErrInvalid`, `*gitexec.Error`가 남지 않았는지를 검사한다. 실제로 10분을 기다리거나 큰 출력을 만들지는 않았다. `TestInventoryQuoteAllIdentifiers`는 원문 중 일치하는 고정 사유만 내고 나머지는 원인 오류의 Go 타입만 낸다. 별도 package에서 온 옛 오류에도 같은 필터를 쓴다. 접속 정보, role이나 catalog 줄을 내지 않는다.

변형은 작업 tree 밖의 사본에 하나씩 두고 `go test -count=1 -overlay "$d/$o.json" -run "$pattern" ./internal/backup`으로 실행했다. 필터만 `-tags integration`을 더했다. 아래 **53개 모두** 해당 test에서 실패했다(exit 1). 필터의 원문 복원 한 건은 처음에 쓰지 않는 import 때문에 컴파일이 실패했다. `fmt.Sprint(err)`로 원문을 복원해 컴파일하고 test가 실패한 것만 셌다.

| 변형 | 검출한 test | 결과 |
|---|---|---|
| `version`, `config`, `for-each-ref`, `fsck`, `rev-list` 각각에서 deadline만 일반 실패로, 취소만 일반 실패로, 한도만 일반 실패로, 일반 실패에만 git 오류를 다시 출력 | `TestGitFailures`의 각 명령 아래 `deadline`, `cancel`, `limit`, `failed` | 각각 4/4, 합계 20/20 |
| `gitStopReason`의 시간·취소·한도 문구를 각각 `failed`로, 일반 실패를 `was interrupted`로 | `TestGitFailures`의 다섯 명령 | 4/4 |
| `displayPath` 한 곳씩 삭제. `backup.go:64,123,145,152,154,156,158,160,333,538,548,555,564,615,733,741` | `TestRefusalPaths`. `:123`은 `TestGitFailures`도 검출 | 16/16 |
| 설정 안내 `:713`만 인용 삭제 | `TestGitSettingPathOnOneLine` | 1/1 |
| 설정 안내만 남기고 나머지 모두 인용 삭제(B-L5) | `TestRefusalPaths`, `TestGitFailures` | 1/1 |
| 공통 함수 대신 `config`, `for-each-ref`, `fsck` 일반 실패에서 각각 원래 경로를 출력 | `TestGitFailures`의 각 `failed` | 3/3 |
| UTF-8 유효성 검사 생략 | `TestDisplayPathBytes` | 1/1 |
| `fsck`·`rev-list`에 각각 git 오류를 경로 앞, 경로 뒤 검사명 앞에 삽입 | `TestCreateRefuses`, `TestVerifyRefusesWhatReadsOutsideTheSet` | 4/4 |
| 필터에서 고정 사유를 지움, 사유가 있는 경우와 없는 경우에 각각 오류 원문 출력 | `TestInventoryErrorFilter` | 3/3 |

이 수에 앞서 살아남은 일곱 개가 든다. A의 다섯은 `fsck` 경로 앞 오류, symlink 인용 삭제(봉인·검증 위치를 각각 검사했다), `for-each-ref`와 `fsck`의 개별 인용 삭제, `is not in the manifest` 인용 삭제다. B의 둘은 `fsck` 경로와 검사명 사이 오류, 설정 안내 외 전부 인용 삭제다. A-L5(c)의 catalog 관찰과 앞 절의 단위 변형 17개 전체를 다시 돌린 것은 아니다.

### 조정자에게 넘기는 문안과 확인

**ADR-026 “세트의 Git 저장소는 세트 안에서 완결된다”의 날짜 단 추가문 (3) 교체안**

(3) `version`, `config`, `for-each-ref`, `fsck`, `rev-list`의 거부 문장에 git이 쓴 말은 싣지 않는다. 허용된 key의 값도 git이 표준 오류에 되풀이할 수 있다(B-L18). 어느 검사에서 멈췄는지와 실행기가 구별한 시간 초과·취소·표준 출력 한도 초과는 고정 문장으로 알린다. 디렉터리 항목에서 온 경로에 인쇄할 수 없는 문자나 잘못된 UTF-8 바이트가 있으면 경로 전체를 따옴표 안에 이스케이프해 한 줄로 쓴다. `fileDigest`의 `is not a regular file`도 같다. 거부 조건과 오류 분류는 그대로다.

**RECOVERY.md “P1-004C · 전체 설치 복구 세트” 3단계에서 “저장소의 경로에”부터 “직접 돌려 본다”까지의 교체안**

거부 문장은 디렉터리 항목에서 온 경로에 인쇄할 수 없는 문자나 잘못된 UTF-8 바이트가 있으면 따옴표 안에 이스케이프해 한 줄로 쓴다(`<경로> is not a regular file` 포함). 아래 `<저장소>`는 그 상대 경로다. 표시한 문자열을 shell 명령으로 실행하지 않는다.

git이 쓴 말은 싣지 않는다. 봉인 전에는 `backup: git version failed`가 나올 수 있다. 저장소 검사에서 `backup: invalid or inconsistent snapshot: ` 뒤에 나오는 문장은 `<저장소> has no configuration git can read`, `<저장소> is not a repository git can read: check its configuration (git for-each-ref failed)`, `<저장소>: git fsck --strict failed`, `<저장소> does not hold every object of the signed revisions: git rev-list failed`다. `for-each-ref`는 `HEAD`나 `objects/`가 없어도 실패한다.

검사가 중단되면 `backup: git version <사유>` 또는 `backup: invalid or inconsistent snapshot: <저장소>: git <검사> <사유>`가 나온다. `<검사>`는 `config`, `for-each-ref`, `fsck --strict`, `rev-list`다. `timed out`이면 호출 기한과 검사 시간(version은 기본 30초, 저장소 검사는 명령마다 10분), `was interrupted`이면 취소 여부, `produced more output than the limit`이면 해당 명령의 표준 출력 크기(기본 한도 32 MiB)를 확인한다. 이 사유만으로 손상을 단정하지 않는다. 원인을 확인한 뒤 아래 정리 절차를 따르고 다시 검사한다.

직접 확인할 때는 표준 출력과 표준 오류에 설정 값이나 비밀이 나올 수 있으므로 화면에서만 보고 기록하거나 나누지 않는다. 저장소 밖에서 `git version`과 위의 `config` 목록을 본다. 목록을 끝까지 읽었고 모든 key가 허용 목록에 들며 외부 저장소를 가리키는 항목도 없을 때만 다음 검사를 한다. `repo`는 해당 저장소의 실제 절대 경로다. `PATH`에 신뢰하는 도구의 directory만 두고 저장소 밖에서 `cd /` 후 `env -i PATH="$PATH" LC_ALL=C GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null GIT_ATTR_NOSYSTEM=1 GIT_TERMINAL_PROMPT=0 GIT_OPTIONAL_LOCKS=0 GIT_DIR="$repo" git -c core.hooksPath=/dev/null -c gc.auto=0 for-each-ref --count=1 refs/replace/`로 본다. 실패하거나 대체 ref가 나오면 멈춘다. 같은 명령의 `for-each-ref`부터 끝까지를 `fsck --strict --no-progress` 또는 `rev-list --quiet --objects --stdin`으로 바꿔 해당 검사를 한다.

ref가 닿지 않는 서명된 commit은 `fsck`가 통과해도 객체가 빠질 수 있다. `rev-list`에는 봉인 때 쓰기를 멈춘 DB의 `public.config_revisions`에서 해당 `tenant_id`와 `scope_id`의 서명된 `git_commit` 모두를, 세트 검증 때는 신뢰한 digest와 대조한 manifest의 `Inventory.Revisions`에서 같은 `TenantID`와 `ScopeID`의 서명된 `GitCommit` 모두를 쓴다. 소문자 16진 40자리인 commit 하나씩만 표준 입력에 한 줄씩 주고 입력을 끝낸다. 어느 이력에서 실패하는지 보려면 한 번에 commit 하나씩 검사한다.

**실행을 넘긴 것** — 수정 뒤 `scripts/test-integration.sh -v -run '^TestInventoryQuoteAllIdentifiers$'`, 위 “총괄이 실행할 검사”의 `compare`·`without`·`reorder`를 일회용 DB에서 다시 확인한다. `compare`는 통과하고 `without`은 `the name of this role needs quotes in SQL`, `reorder`는 `the database is not the one that was sealed`가 보여야 한다. `make restore-test`, `make check`, `make test-integration`, 최신 commit의 CI와 두 reviewer의 재검토도 조정자가 확인한다. 아래의 실행 기록은 이번 수정 전의 것이다.

## 독립 리뷰 2차 뒤의 수정 (2026-12-25)

PR #57의 `234c3dc`를 본 reviewer A는 **PASS**(low 3, 관찰 4), reviewer B는 **PASS**(low 4, note 6)였다. 두 보고서를 다 읽고 한 번에 고쳤다. 두 판정 모두 이 수정 전의 것이다. 1차 뒤에는 context가 끝났을 때만 신호에 의한 중단을 알아보았다. 터미널에서 같은 신호를 받은 git이 먼저 끝날 수 있고 외부에서 git만 끝낼 수도 있다. 또 서명된 revision을 읽는 `cat-file`은 중단을 가르는 곳을 거치지 않았다. 이번에는 실행기가 돌려준 종료 상태도 보고 여섯 명령을 같은 표로 검사한다.

| id | 심각도 또는 원래 구분 | 조치와 근거, 남긴 일 |
|---|---|---|
| A-N1 | low | `internal/backup.check`의 `cat-file`도 `runGit`과 `gitStopReason`을 쓴다. `TestGitFailures/cat-file`과 `TestCreateRefuses`에서 아래 새 변형 5·6 검출. ADR·runbook은 조정자에게 넘긴다 |
| A-N2 | low | left: coordinator — 복구 3단계에서 RLS 때문에 서명된 commit을 못 읽은 경우와 빈 입력으로도 성공하는 `rev-list`, 출력 한도 초과의 원인과 조치, 허용하는 `core` key 일곱을 다룬다 |
| A-N3 | low | left: coordinator — merge 전에 P1-004J의 상태·delivery·`expected_files`(runbook과 증거 directory 포함), BL-141·182, registry, `context/HANDOFF.md`, `context/PROJECT_STATUS.md`, `docs/TRACEABILITY.csv`를 갱신한다 |
| A-O1 | observation | `TestRefusalPaths`에서 ref 응답을 대신 주는 까닭을 고쳤다. 그 directory에는 config만 있다 |
| A-O2 | observation | left: registry — `internal/backup` test에서 실제 `gitexec.Git.Run`이 취소·기한·출력 한도·신호를 돌려주는 모양이 바뀌면 주입한 오류로는 문장의 회귀를 놓친다. 실제 실행기의 반환과 거부 문장을 함께 검사하는 일이 남았다 |
| A-O3, B-N3 | observation, note | left: registry — `internal/backup`과 `cmd/controlplane`에서 줄바꿈·제어 문자가 든 경로가 그대로 나오는 부류로 등록한다. 운영자가 준 경로를 직접 싣는 진단·정리 안내와, 운영자가 준 경로나 디렉터리 항목을 싣는 OS 오류(경로 해석·생성·순회·읽기·쓰기 등이 실패할 때)다. 1차의 위치 목록은 예다 |
| A-O4 | observation | left: coordinator — 3단계에 `backup: git version failed`도 적는다 |
| B-R2-1 | low | 이 PR에서 `gitStopReason`이 신호 종료를 가른다. `TestGitFailures` 여섯 명령의 `signal`·`exit1`에서 새 변형 1–4 검출. ADR·runbook 문안은 아래에 있다 |
| B-R2-2 | low | 외부에서 신호로 끝낸 경우는 R2-1과 같은 수정과 test다. 시작 실패는 left: registry — `internal/gitexec.Error`와 `internal/backup.gitStopReason`에서 실행 파일을 찾은 뒤 파일이 없어지거나 interpreter가 없거나 프로세스를 만들지 못해도 일반 실패 문장이 나온다. 실행조차 못 한 경우를 구별하는 일이 남았다 |
| B-R2-3 | low | A-N1과 함께 고쳤다. 중단 네 가지와 실제 commit 누락을 구별한다. 새 변형 5·6 검출 |
| B-R2-4 | low | left: coordinator — A-N3의 기록에 BL-141·182의 상태·`related_pr`·`verification_evidence`, ADR이 약속한 경로 표시와 옛 inventory 상시 대조, 1·2차에서 넘긴 항목과 이번 수정을 빠짐없이 반영한다 |
| B-N1 | note | left: coordinator — 손으로 돌릴 때와 도구의 `PATH`와 작업 directory 차이를 3단계에 반영한다 |
| B-N2 | note | left: coordinator — A-N2와 함께 10분을 실제로 넘기는 저장소의 조치도 다룬다 |
| B-N4 | note | 아래와 같이 context 오류를 다시 감싸지 않는다 |
| B-N5 | note | 1차 뒤의 “어느 오류를 남겼는가”에 날짜를 달아 줄 번호를 바로잡았다. left: coordinator — 기록을 합칠 때 정정도 함께 반영한다 |
| B-N6 | note | left: registry — `internal/backup.fileDigest`가 `is not a regular file`에 절대 경로 전체를 인용하면 운영자가 준 앞부분도 함께 이스케이프된다. 경로 표시 범위를 정리할 때 A-O3·B-N3와 함께 본다 |

### 어느 오류를 남겼는가

Go 1.27.5의 `GOROOT/src/os/exec_posix.go:155–157`에서 `os.ProcessState.ExitCode`의 설명을 확인했다. 아직 끝나지 않았거나 신호로 끝났으면 −1이다. `cmd.Run`이 자식을 기다린 뒤라서 `*gitexec.Error` 안의 `*exec.ExitError`에서 `ExitCode() == -1`이면 신호 종료다. OS별 타입은 쓰지 않았다.

`RunHeeding`이 먼저 가르는 표준 출력 한도(`gitexec.ErrOutputLimit`)는 `produced more output than the limit`, 기한(`context.DeadlineExceeded`)은 `timed out`, 취소(`context.Canceled`)는 `was interrupted`다. 이 셋은 `*gitexec.Error`로 오지 않는다. 신호 종료가 그 오류로 오면 `was stopped by a signal`이다. 종료 코드 1 등 0이 아닌 값으로 스스로 끝난 경우, 시작 실패와 입출력 오류는 아래 일반 실패다. `Find` 자체의 오류는 별개다. git의 출력이나 오류 원문을 문장에 넣지 않는다.

아래 `<까닭>`은 위 네 가지이고 저장소 다섯 줄의 두 문장 앞에는 모두 `backup: invalid or inconsistent snapshot: `이 붙는다. `<저장소>`는 세트 안의 상대 경로다. 마지막 열은 모든 경우에 `errors.Is(err, ErrInvalid)`가 `234c3dc`에서 이번 수정으로 어떻게 되었는지다.

| 확인 | 중단 | 일반 실패 | 전 → 뒤 |
|---|---|---|---|
| `version` | `backup: git version <까닭>` | `backup: git version failed` | 아니오 → 아니오 |
| `config` | `<저장소>: git config <까닭>` | `<저장소> has no configuration git can read` | 예 → 예 |
| `for-each-ref` | `<저장소>: git for-each-ref <까닭>` | `<저장소> is not a repository git can read: check its configuration (git for-each-ref failed)` | 예 → 예 |
| `fsck` | `<저장소>: git fsck --strict <까닭>` | `<저장소>: git fsck --strict failed` | 예 → 예 |
| `cat-file` | `<저장소>: git cat-file <까닭>` | `revision <id>: commit <sha> is not in <저장소>` | 예 → 예 |
| `rev-list` | `<저장소>: git rev-list <까닭>` | `<저장소> does not hold every object of the signed revisions: git rev-list failed` | 예 → 예 |

A의 두 생존 변형과 B-N4에 대해서는 `cmd/controlplane` 등 호출부가 `version`을 비롯한 중단 오류에서 context 오류를 찾지 않아 다시 감싸지 않았고, `Run`이 주는 오류에서는 `errors.As`와 두 `errors.Is`의 순서를 바꿔도 결과가 같아 순서도 그대로 두었다.

### 이번 실행과 변형

macOS arm64, Go 1.27.5, Git 2.54.0. 임시 `GOCACHE`와 `GOPROXY=off GOTOOLCHAIN=local GOSUMDB=off`를 썼다. 제품 수정 전에 새 test부터 돌렸다. `TestGitFailures`에서 기존 다섯 명령의 `signal`과 `runGit`을 거치지 않던 `cat-file`의 여섯 경우가 실패했다. 수정 뒤에는 다음과 같다.

`TestGitFailures`는 여섯 명령 모두 `Create`에서 닿는다. `Verify`에서만 닿는 곳은 없다. `signal`은 `/bin/sh -c 'kill -KILL $$'`로 자기 자신만 끝낸 자식의 실제 `*exec.ExitError`, `exit1`은 빈 설정에서 없는 key를 찾은 실제 git의 종료 코드 1을 쓴다. Windows에서는 POSIX 신호로 끝난 자식의 상태를 이 방법으로 만들 수 없어 `signal`만 건너뛴다. 선택한 명령의 반환만 바꿔 문장 전체와 `ErrInvalid`, `*gitexec.Error`가 남지 않았음을 대조한다. `TestCreateRefuses`에서는 실제로 없는 commit을 서명해 기존 문장 전체를 확인한다.

| 명령 | 결과 |
|---|---|
| `gofmt -l internal/backup` | exit 0, 출력 없음 |
| `go vet ./internal/backup/...`, `go vet -tags integration ./internal/backup/...` | 각각 exit 0. `GOOS=darwin`·`windows`·`linux` 각각에서 기본 arm64와 `GOARCH=amd64` 두 가지로 두 명령 모두 통과 |
| `go build ./...` | exit 0, module stat cache 쓰기 권한 경고 |
| `go test -race -count=20 ./internal/backup/...` | exit 0, `ok` 236.536초 |
| `go test -overlay "$d/probe.json" -count=1 -v -run '^TestStopProbe$' ./internal/backup` | exit 0, 일회성 대조 24개 subtest 통과 |
| `go test -c -tags integration -o "$d/it.test" ./internal/backup` | exit 0, DB test는 컴파일만 했다 |
| `go test -tags integration -run '^TestInventoryErrorFilter$' ./internal/backup` | exit 0, DB에 접속하지 않는 test |
| `git diff --check` | exit 0 |

일회성 대조(A-O2)는 선택한 명령에서 실제 `gitexec.Git.Run`에 표준 출력과 표준 오류에 표시값을 쓰고 신호로 자신을 끝내는 대역을 주었다. 그대로, 표준 출력 한도를 1 byte로 낮춰서, 기한이 지난 context로, 취소한 context로 각각 돌렸다. `Create` 24건과 `Verify` 20건(`version` 제외)에서 문장 전체와 오류 분류가 맞았다. 이 test는 저장소에 남기지 않았다.

작업 tree 밖에서 `backup.go` 사본을 하나씩 바꿔 `go test -count=1 -overlay "$d/$o.json" -run "$pattern" ./internal/backup`으로 검사했다. 새 변형 6개와 1차 뒤의 53개 가운데 `gitStopReason`·`gitRefusal`이나 그 호출에 걸리는 33개를 다시 대조했다. **39개 모두** 컴파일되고 해당 test에서 실패했다(exit 1).

| 변형 | 검출한 test | 결과 |
|---|---|---|
| 새 1. 신호 분기 삭제 | `TestGitFailures` 여섯 명령의 `signal` | 1/1 |
| 새 2. 신호를 `failed`로 | 같은 여섯 `signal` | 1/1 |
| 새 3. 신호를 `was interrupted`로 | 같은 여섯 `signal` | 1/1 |
| 새 4. 종료 코드 1도 신호로 | 여섯 명령의 `exit1` | 1/1 |
| 새 5. `cat-file`만 중단 사유 무시 | `TestGitFailures/cat-file`의 `limit`·`deadline`·`cancel`·`signal` | 1/1 |
| 새 6. commit 누락을 `was interrupted`로 | `TestGitFailures/cat-file`의 `failed`·`exit1`, `TestCreateRefuses`의 서명된 commit 누락 | 1/1 |
| 재실행. 시간·취소·한도 문구를 각각 `failed`로, 일반 실패를 `was interrupted`로 | `TestGitFailures` 여섯 명령의 `deadline`·`cancel`·`limit`·`failed` | 4/4 |
| 기존 다섯 명령에서 각각 시간·취소·한도를 하나씩 일반 실패로, 일반 실패에 git 오류 출력 | `TestGitFailures` 해당 명령의 해당 경우 | 20/20 |
| `config`·`for-each-ref`·`fsck` 일반 실패에 각각 인용하지 않은 경로 | `TestGitFailures` 각 `failed` | 3/3 |
| `fsck`·`rev-list` 각각 경로 앞과 경로 뒤 검사명 앞에 git 오류 삽입 | `TestCreateRefuses`·`TestVerifyRefusesWhatReadsOutsideTheSet` | 4/4 |
| `gitRefusal`에서만 경로 인용 삭제, 설정 안내 외 전부 삭제 | `TestRefusalPaths`·`TestGitFailures` | 2/2 |

### 조정자에게 넘기는 문안과 확인

**ADR-026의 날짜 단 추가문 (3)에 덧붙일 문장**

**(2026-12-25, 독립 리뷰 2차 뒤에 더한 것)** 저장소를 보는 다섯 확인(`config`, `for-each-ref`, `fsck --strict`, `cat-file`, `rev-list`)과 봉인 전의 `version`에서 신호로 끝난 git은 `<저장소>: git <확인> was stopped by a signal` 또는 `backup: git version was stopped by a signal`로 알린다. 실행기가 표준 출력 한도·시간 한도·취소를 돌려주면 각각 앞의 문장을 쓴다. `cat-file`에도 네 중단 문장을 모두 쓴다. 중단 때에도 git이 쓴 글은 싣지 않으며 저장소의 다섯 확인은 `ErrInvalid`이고 `version`은 아니다.

**RECOVERY.md 전체 설치 복구 세트 3단계에 넣을 문장**

`cat-file`도 중단되면 다른 저장소 확인과 같은 문장이 나온다. `<저장소>: git <확인> was stopped by a signal` 또는 `backup: git version was stopped by a signal`이면 신호가 git을 끝냈다. 세트가 상했는지 판단하기 전에 다시 검사한다. 되풀이되면 어떤 프로세스가 신호를 보냈는지, 메모리가 모자라 운영 체제가 git을 끝냈는지 확인한다.

**실행을 넘긴 것** — 실제 터미널의 프로세스 그룹에 신호를 보내거나 실제 10분·32 MiB 한도를 넘기지는 않았다. Linux·Windows·WSL2에서 실행하지 않았다. DB 접속과 복원 훈련, CI는 이 환경에서 하지 않았다. 조정자가 일회용 DB에서 `scripts/test-integration.sh -v -run '^(TestInventoryQuoteAllIdentifiers|TestInventoryErrorFilter)$'`와 위의 `compare`·`without`·`reorder` 대조, `make restore-test`, `make check`, `make test-integration`을 다시 확인한다. 아래 실행 기록은 2차 수정 전의 것이다. 이번 변경의 commit, 최신 commit의 CI와 두 reviewer의 재검토, 명시 승인, merge와 main 반영 확인은 남았다.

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
- 범위 밖의 발견(`cmd/controlplane/backup.go`의 `createFailed`가 줄바꿈이 든 `Dir`을 그대로 출력한다)은 이 변경에서 고치지 않았다. registry에 올린다(`context/BACKLOG.yaml`은 열려 있는 PR #53이 크게 고치고 있어, #53이 main에 들어간 뒤 이 PR 안에서 merge 전에 올린다. task 기록과 BL-141·BL-182의 상태도 그때 함께 고친다). (2026-12-25의 주: 기록의 commit이 넣었다. 맨 아래 "기록의 commit".)
- 한계 24(BL-183)는 소유자의 형식 결정을 기다린다. 이 변경이 건드리지 않았다.
- 이 변경은 승인된 ADR-026의 본문과 DB 권한 inventory를 읽는 code를 고친다: 독립 리뷰와 CI 뒤에 소유자의 명시 승인을 받아야 merge한다.

### 독립 리뷰 1차 뒤의 수정에 대한 조정 agent의 실행 결과 (2026-12-24)

구현자가 1차 리뷰 뒤에 고친 것(위 "독립 리뷰 1차 뒤의 수정")을 내용을 바꾸지 않고 commit `5fd2407`로 옮긴 뒤 그 commit에서 돌렸다. 장비와 조건은 위와 같다(다른 task의 반복 test와 통합 test가 함께 돌고 있었다).

| 명령 | 결과 |
|---|---|
| `gofmt -l internal/backup` | 출력 없음, 종료 상태 0 |
| `go vet ./internal/backup/...`, `go vet -tags integration ./internal/backup/...` | 둘 다 종료 상태 0 |
| `go test -race -count=20 -timeout 40m ./internal/backup/...` | `ok`, 443.7초 |
| `scripts/test-integration.sh -v -run '^(TestInventoryQuoteAllIdentifiers\|TestInventoryErrorFilter)$'` | `--- PASS: TestInventoryErrorFilter`, `--- PASS: TestInventoryQuoteAllIdentifiers (0.55s)`, 종료 상태 0 |
| `make restore-test` | `--- PASS: TestBackupRestore (30.41s)`, 종료 상태 0 |
| `make check` | 종료 상태 0 |
| `make test-integration` | 종료 상태 0, package 25개가 모두 `ok`(`internal/backup` 16.6초) |
| `git diff --check origin/main..HEAD` | 종료 상태 0 |
| 변경 전 code와의 대조(위와 같은 script) | `compare` 통과(`--- PASS: TestInventoryQuoteAllIdentifiers (0.50s)`), `without` 실패(`inventory_integration_test.go:120: cannot seal with quoting on the name of this role needs quotes in SQL`), `reorder` 실패(`inventory_integration_test.go:130: the previous set no longer verifies the database is not the one that was sealed`). 실패 문장이 이제 걸러 낸 원인을 싣는다(B-L9) |

구현자의 변형 53건은 조정 agent가 다시 돌리지 않았다(구현자의 결과다). 올바르지 않은 UTF-8 이름의 실제 파일, 실제 10분 시간 초과, Linux에서의 실행은 이 장비에서 하지 않았다: Linux는 이 PR의 CI가 돈다.

**조정 agent가 고친 문서(구현자가 "조정자"로 넘긴 것).** `docs/adr/ADR-026.md`: (3)에 날짜와 리뷰의 id를 단 문장을 더했다(멈춘 git의 세 문장, `ErrInvalid`인지는 전과 같다는 것, 올바르지 않은 UTF-8과 `is not a regular file`의 이스케이프, 이스케이프하지 않는 두 부류). 앞의 날짜 단 문장은 지우지 않았다(B-N3). 한계 25의 "(test)"를 "한 번의 대조로 보였고 저장소의 test가 지키는 성질이 아니다"로 고쳤다(B-L6). `docs/runbooks/RECOVERY.md` 3단계: 만날 수 있는 고정 문장, 멈춘 git의 문장과 그때 할 일, 손으로 확인하는 명령(`GIT_DIR`, 검사가 쓰는 환경, `rev-list`에 줄 commit을 어디서 얻는가), 그 명령들의 출력에 값이 되풀이될 수 있다는 경고(A-L4, B-L7). 구현자가 넘긴 문안을 그대로 쓰지 않고 code에 대어 다시 썼다: 시간 한도(version 30초, 저장소의 확인 10분)와 출력 한도(32 MiB)는 `internal/gitexec/gitexec.go`와 `internal/backup/backup.go`에서 읽은 값이다.

**아직 이 PR에 없는 것(merge 전에 넣는다).** task 기록과 BL-141·BL-182의 상태, 두 reviewer와 구현자가 registry로 넘긴 것의 등록(A-L5 (c), A-L6, A-B1–A-B5, B-L2의 뒷부분, B-L4, B-L6의 남는 test, B-L8, B-L10, B-N4), `context/HANDOFF.md`의 옛 문장(B-L11). `context/BACKLOG.yaml`을 크게 고치는 PR #53이 main에 들어간 뒤에 넣는다. 승인 요청에는 까닭 셋을 적는다(A-L7): 승인된 ADR의 글, DB 권한 inventory를 읽는 code, 비밀이 출력에 닿는 길에 있는 거부 문장(BL-182의 `approval_reason`), 그리고 복구 runbook 3단계가 바뀐다는 것. (2026-12-25의 주: 기록의 commit이 넣었다. 맨 아래 "기록의 commit".)

### 독립 리뷰 2차 뒤의 수정에 대한 조정 agent의 실행 결과 (2026-12-25)

구현자가 2차 리뷰 뒤에 고친 것(위 "독립 리뷰 2차 뒤의 수정")을 내용을 바꾸지 않고 commit `01f4985`로 옮긴 뒤 그 commit에서 돌렸다. 장비는 위와 같다. 독립 리뷰가 아니다. 다른 task의 검사와 리뷰가 같은 장비에서 함께 돌았다(끝날 때 load average 52).

| 한 것 | 결과 |
|---|---|
| `gofmt -l internal/backup` | 출력 없음 |
| `go vet ./internal/backup/...`, `go vet -tags integration ./internal/backup/...` | 둘 다 0 |
| `GOOS=windows go vet ./internal/backup/...`, `GOOS=linux go vet -tags integration ./internal/backup/...` | 둘 다 0(build되는지를 본 것이다. 그 OS에서 돌린 것이 아니다) |
| `go test -race -count=5 -timeout 60m ./internal/backup/...` | ok, 111.3 s |
| `make check` | 0 |
| `make restore-test` | 0 |
| `make test-integration`(pin된 PostgreSQL container, 저장소 전체) | 0, package 25개 ok |

구현자의 변형 39건은 조정 agent가 다시 돌리지 않았다(구현자의 결과다). 터미널에서 실제로 Ctrl-C를 누르는 것, 실제 10분 시간 초과와 32 MiB 출력, Linux·Windows에서의 실행은 이 장비에서 하지 않았다: Linux는 이 PR의 CI가 돈다. 신호로 끝난 git을 가르는 test는 Windows에서 건너뛴다(구현자가 적은 대로다): Windows에서 그 문장이 나오는지는 확인하지 않았다.

**조정 agent가 고친 문서(구현자가 "조정자"로 넘긴 것).** `docs/adr/ADR-026.md` (3): 날짜와 리뷰의 id를 단 문장을 더했다(네 번째 멈춤 문장 `was stopped by a signal`, `cat-file`도 멈춤 문장을 낸다는 것, 멈춘 것을 가르는 확인은 저장소를 보는 다섯과 version이라는 것, `ErrInvalid`인지는 그대로라는 것, 시작하지 못한 git은 그대로 실패 문장이라는 것). 앞의 문장은 지우지 않았다. `docs/runbooks/RECOVERY.md` 3단계: `backup: git version failed`(A-O4), 새 멈춤 문장과 그것이 되풀이될 때 볼 것(B-R2-1·R2-2), `cat-file`(A-N1, B-R2-3), 출력 한도는 다시 돌려도 같다는 것과 10분으로 모자란 저장소(A-N2 (b), B-N2), 허용 목록의 key 아홉 개(A-N2 (c), B-N2), 손으로 돌리는 명령의 환경에서 다른 것(B-N1), 표준 입력이 비면 `rev-list`가 0으로 끝난다는 것과 commit을 읽을 때 `row_security = off`로 읽으라는 것(A-N2 (a))을 적었다. `SET row_security = off`에서 정책에 걸러지는 질의가 오류가 된다는 것은 PostgreSQL의 문서에 적힌 동작이고 검사의 code가 쓰는 방식이다(`internal/backup/inventory.go`): 이 runbook의 문장대로 손으로 해 보지는 않았다.

**아직 이 PR에 없는 것(merge 전에 넣는다, A-N3·B-R2-4).** task 기록(P1-004J의 상태와 delivery, `expected_files`에 `docs/runbooks/RECOVERY.md`와 증거 directory), BL-141·BL-182의 상태와 `related_pr`·`verification_evidence`, 추적성 표와 상태 문서(HANDOFF, PROJECT_STATUS), 위 두 표가 registry로 넘긴 것의 등록(2차의 것: 시작하지 못한 git — B-R2-2의 나머지, A-O2, A-O3·B-N3, B-N6. ADR-026의 "(backlog에 적는다)" 두 곳). `context/BACKLOG.yaml`을 크게 고치는 PR #53이 main에 들어간 뒤에 넣는다. 승인 요청에는 세 까닭(승인된 ADR-026의 글, DB 권한 inventory를 읽는 code, 비밀이 있을 수 있는 경로의 거부 문장)과 runbook 3단계가 바뀐다는 것을 적는다. (2026-12-25의 주: 기록의 commit이 넣었다. 맨 아래 "기록의 commit".)

### 바뀐 범위 재리뷰와 그 뒤에 고친 문서 (2026-12-25)

2차를 본 같은 두 reviewer가 `234c3dc..0f0b487`을 보았다. 둘 다 **PASS**다(high·medium 없음). 아래는 조정 agent가 두 보고서를 옮겨 적은 것이고, 심각도는 reviewer가 준 그대로다.

| reviewer·ID | 심각도 | 내용 | 처리 |
|---|---|---|---|
| A: N1, N2 (a)(b)(c), O1, O4 / B: R2-1, R2-2(신호로 끝난 git), R2-3, N1, N2, N5 | — | 2차의 지적 | reviewer가 닫았다. B-R2-1은 측정으로 닫았다: process group 전체에 신호를 보낸 실행에서 확인이 실패했다거나 commit이 없다는 문장으로 읽힌 것은 B의 125회 가운데 0, A의 60회 가운데 0이다(A가 같은 방법으로 잰 `234c3dc`의 code는 60회 가운데 13). |
| A-N3, B-R2-4 | low | task 기록과 registry가 아직 PR에 없다 | 열려 있다. 아래 "아직 이 PR에 없는 것" 그대로 merge 전에 넣는다. |
| A-R3-1, B-R3-2 | low | git이 제 잘못으로 죽은 경우(SIGSEGV·SIGBUS·SIGABRT)도 `was stopped by a signal`로 읽히는데 runbook은 신호를 보낸 쪽만 찾으라고 한다. 세트는 그때에도 거부된다 | 이 commit에서 runbook 3단계와 ADR-026 (3)에 그 경우를 적었다. 실제 git을 상한 data로 죽여 보지는 않았다(두 reviewer도 대역 git으로 보았다). |
| A-R3-2, B-R3-1 | low | Windows에서는 `ExitCode()`가 −1이 되지 않아 이 분기를 타지 않는데 문서가 그것을 말하지 않는다 | 이 commit에서 ADR-026 (3)과 runbook에 "POSIX의 것"임을 적었다. Windows에서 신호로 끝난 git을 가르는 일은 registry로 넘긴다(module `internal/backup`의 `gitStopReason`, 조건: 이 검사를 Windows native에서 돌릴 때. Windows의 항목들과 함께). |
| B-N1 | note | ADR의 문장이 Ctrl-C가 늘 `was stopped by a signal`인 것처럼 읽힌다 | 이 commit에서 ADR-026 (3)에 대개 `was interrupted`라는 것을 적었다. |
| B-N3 | note | `backup: git version produced more output than the limit`에는 "그 저장소"가 없다 | 이 commit에서 runbook에 한 구절을 더했다. |
| B-N2 | note | `PATH`의 git이 `exec`하지 않는 wrapper이면 신호가 종료 상태 128+n으로 바뀌어 실패 문장으로 읽힌다 | 고치지 않았다: 환경에 따른 것이고 본 적이 없다. registry의 "시작하지 못한 git" 항목에 조건으로 함께 적는다. |
| B-N4 | note | `cat-file` 멈춤 문장의 `displayPath`를 잡는 test가 없다(그 경로는 UUID 둘이다) | 고치지 않았다(동등한 변형). |
| A의 관찰 둘 | 관찰 | `config_scopes`에 `SELECT`가 없는 role은 "행 없음"이 아니라 권한 오류를 받는다. `cat-file` 멈춤 문장은 어느 revision에서 멈췄는지 말하지 않는다 | 고치지 않았다. 둘째는 registry의 A-O3·B-N3 항목(운영자가 읽는 문장)에 함께 적는다. |

이 commit이 바꾼 것은 문서뿐이다(`docs/adr/ADR-026.md`, `docs/runbooks/RECOVERY.md`, 이 파일). code와 test는 `0f0b487` 그대로다. 위 "아직 이 PR에 없는 것"에 더한다: R3의 Windows 항목과 B-N2의 조건의 등록. (2026-12-25의 주: 기록의 commit이 넣었다. 맨 아래 "기록의 commit".)

### 기록의 commit (2026-12-25)

기록을 쓴 agent(새 문맥의 Claude Code subagent)가 이 문서, PR #57, 두 reviewer의 보고서 여섯을 읽고 적었다. 구현자도 reviewer도 아니다. `216b5a6` 위에 `main`(`e0dfb15`: PR #53이 들어온 것)을 합쳤고(`8dbd59f`, 충돌 없음) 그 위에 이 commit을 쌓았다. 바꾼 것은 기록뿐이다: `context/BACKLOG.yaml`, `context/ACTIVE_TASKS.yaml`, `context/HANDOFF.md`, `context/PROJECT_STATUS.md`, `context/audits/2026-12-23_BACKLOG_AUDIT.md`, 이 파일. code, test, ADR, runbook은 `216b5a6` 그대로다. 두 reviewer는 `216b5a6`도 이 commit도 아직 보지 않았다: 위 표의 지적은 그 reviewer가 닫을 때까지 열려 있다.

**넣은 것.** task P1-004J의 기록(상태 IN_REVIEW, 구절마다의 `acceptance_result`, `expected_files`에 runbook과 증거 directory, `delivery` 여덟 칸), BL-141과 BL-182(READY 그대로. `related_pr`, `verification_evidence`, 실제 diff에 맞춘 `approval_reason`, 줄마다의 처분을 적은 `note`. 2026-12-25의 자기 점검: 두 칸은 `main`에 있는 대로 다시 비웠다. 맨 아래 "기록의 자기 점검".), 새 항목 둘(BL-279, BL-280), 상태 문서 둘과 감사 보고의 수. 추적성 표(`docs/TRACEABILITY.csv`)는 고치지 않았다: 그 표의 행은 정책마다이고 이 task가 그 행의 상태(PARTIAL)를 바꾸는 증거를 더하지 않는다.

**하지 않은 것.** BL-141과 BL-182를 VERIFIED_DONE으로 고치지 않았다: registry의 상태는 진행을 따라 적지 않고, task가 DONE이 되는 변경(merge와 `main`에서의 확인을 적는 변경)에서 고친다(ADR-036 적용 세부 2, registry 규칙 3). `related_commit`은 비워 두었다(`main`의 commit이 아직 없다). `verification_evidence`에는 그것이 닫는 근거가 아니라는 말과 이 문서의 자리를 적었다 (2026-12-25의 자기 점검: 두 칸은 `main`에 있는 대로 다시 비웠다. 맨 아래 "기록의 자기 점검".). 승인은 필요하고 아직 없다고 적었다: 승인으로 적은 것은 없다.

**위 표들이 registry와 기록으로 넘긴 것이 간 곳.** 줄의 이름은 "회차 / reviewer와 그 reviewer의 id (reviewer가 준 구분)"이고 구분은 reviewer가 준 그대로다.

| 위 표의 id | reviewer가 준 구분 | 간 곳 |
|---|---|---|
| A-L5 (c) | 관찰(L5는 low) | BL-279 `P1-004J 1차 / reviewer A L5 (c)` |
| A-L6 | low | BL-279 `P1-004J 1차 / reviewer A L6` |
| A-B1, 구현자의 범위 밖 발견(`createFailed`) | 범위 밖 등록 대상(심각도 미지정) | BL-279 `P1-004J 1차 / reviewer A B1` |
| A-B2 | 범위 밖 등록 대상(심각도 미지정) | BL-279 `P1-004J 1차 / reviewer A B2` |
| A-B3 | 범위 밖 등록 대상(심각도 미지정) | BL-279 `P1-004J 1차 / reviewer A B3` |
| A-B4 | 범위 밖 등록 대상(심각도 미지정) | BL-279 `P1-004J 1차 / reviewer A B4` |
| A-B5 | 범위 밖 등록 대상(심각도 미지정) | BL-280 `P1-004J 1차 / reviewer A B5` |
| B-L2의 뒷부분 | low | BL-279 `P1-004J 1차 / reviewer B L2의 뒷부분` |
| B-L4 | low | BL-279 `P1-004J 1차 / reviewer B L4` |
| B-L6의 남는 test | low | BL-279 `P1-004J 1차 / reviewer B L6의 남는 test` |
| B-L8 | low | BL-279 `P1-004J 1차 / reviewer B L8` |
| B-L10 | low | BL-279 `P1-004J 1차 / reviewer B L10` |
| B-N4 (1차) | 관찰(결함 아님) | BL-279 `P1-004J 1차 / reviewer B N4` |
| A-O2 | 관찰 | BL-279 `P1-004J 2차 / reviewer A O2` |
| A-O3 | 관찰 | BL-279 `P1-004J 2차 / reviewer A O3` |
| B-N3 (2차) | note | BL-279 `P1-004J 2차 / reviewer B N3` |
| B-R2-2의 나머지(시작하지 못한 git) | low | BL-279 `P1-004J 2차 / reviewer B R2-2의 나머지` |
| B-N6 | note | BL-279 `P1-004J 2차 / reviewer B N6` |
| A-R3-2 (Windows) | low | BL-280 `P1-004J 3차 / reviewer A R3-2`. 문서의 몫은 `216b5a6` |
| B-R3-1 (Windows) | low | BL-280 `P1-004J 3차 / reviewer B R3-1`. 문서의 몫은 `216b5a6` |
| B-N2 (3차) | note | BL-279 `P1-004J 3차 / reviewer B N2` |
| B-N4 (3차) | note | BL-279 `P1-004J 3차 / reviewer B N4`(reviewer가 등록을 요구한 것은 아니다) |
| B-N5 (3차) | note | BL-279 `P1-004J 3차 / reviewer B N5` |
| A의 3차 관찰 둘 | 관찰 | BL-279 `P1-004J 3차 / reviewer A 관찰 1`, `관찰 2` |
| 구현자, 조정 agent, 두 reviewer가 "확인하지 않았다"고 적은 것 | 결함이 아니다 | BL-279 `P1-004J / 확인하지 않은 것` |
| A-L7, A-N3 | low | 이 commit의 기록(task 기록, `expected_files`, BL-141·BL-182, 상태 문서, 승인의 까닭 넷). reviewer A가 닫는다 |
| B-L11, B-R2-4 | low | 이 commit의 기록(위와 같다. `context/HANDOFF.md`의 P1-004C 인계에 남아 있던 옛 문장 둘에는 날짜를 단 주를 더했다). reviewer B가 닫는다 |
| A-R3-1, B-R3-2 (스스로 죽은 git), B-N1·B-N3 (3차) | low, note | `216b5a6`의 문서. registry에 넣지 않았다: 그 reviewer들이 닫지 않으면 BL-279의 줄로 더한다 |
| B-N1 (1차), B-N4 (2차) | note | 등록하지 않았다: reviewer가 선택이라고 적었거나(1차 N1) 까닭이 적힌 것을 보고 받아들였다(2차 N4) |

ADR-026이 "(backlog에 적는다)"로 약속한 네 곳: 운영자가 준 경로와 운영 체제의 오류에 든 경로는 BL-279, Windows에서 신호로 끝난 git은 BL-280, 시작하지 못한 git은 BL-279, schema의 inventory를 고정해 두고 대조하는 test는 BL-279이다.

위 "어느 오류를 남겼는가"의 줄 번호는 그 절을 쓴 commit의 것이다. `0f0b487`(과 지금)에서 운영자가 준 경로를 그대로 싣는 두 문장은 `internal/backup/backup.go`의 290행(`exists already`)과 510행(`is not a directory`)이다(`234c3dc`에서는 283·503행). BL-279의 줄은 두 번호를 다 적는다.

**이 commit에서 돌린 것**(기록과 registry의 검사다. 제품 test는 돌리지 않았다: 이 commit은 `context/` 아래의 기록만 바꾼다. macOS, 시스템의 python3 3.9).

| 명령 | 결과 |
|---|---|
| `python3 scripts/validate_bundle.py` | 종료 상태 0. `PASS: 30 policies / 30 trace rows / 30 acceptance cases, all specs present; 8 phases; structured document parse and API references. Acceptance status: 18 NOT_RUN, 11 PARTIAL, 1 PASSED.` |
| `mise exec -- make docs-check` | 종료 상태 0. `Ran 66 tests`, `OK` |
| `python3 context/evidence/OPS-009/registry_rules_check.py` | 종료 상태 0, `registry_rules_check: 272 items, 62 tasks`, `total flagged: 0`(규칙 스물일곱). 고치기 전(`8dbd59f`, registry는 `main`과 같다)에도 종료 상태 0, `total flagged: 0` |
| `python3 context/evidence/OPS-009/conservation_check.py` | 종료 상태 0, `flagged: 0`. 고치기 전의 출력과 다른 것은 첫 줄의 항목 수(270 → 272)뿐이다 |
| `git diff --check origin/main` (이 commit의 tree) | 종료 상태 0, 출력 없음 |
| 두 context 파일의 JSON 읽기(겹친 key를 오류로 보는 읽기) | 둘 다 읽히고 겹친 key가 없다 |
| registry를 `origin/main`의 것과 field마다 견줌 | 아래 |
| 이 commit이 더한 줄의 개인 정보 검사(home 경로, e-mail 주소, IP 주소, 접속 문자열, host와 계정의 이름, 임시 경로) | 걸린 것 0 |

**번호는 옮겨질 수 있다.** 이 기록을 쓸 때 새 항목의 번호는 이 branch의 tree에서 270 다음의 둘이었다(번호가 파일의 순서대로 이어지는지를 R01이 본다). 2026-12-26에 옮겼다: 옮기기 전과 뒤의 번호는 이 문서 끝의 "번호를 옮김 (2026-12-26)"에 있고, 이 문서의 다른 자리는 두 항목을 옮긴 뒤의 번호로 적는다. 조정 agent가 알렸다: 열려 있는 다른 PR(#55)도 같은 첫 번호의 항목을 만들고 먼저 merge될 것이어서, 그 `main`을 다시 합칠 때 이 두 항목의 번호를 그 뒤의 번호로 옮긴다. 옮길 때 고칠 곳: registry의 두 항목과 BL-141·BL-182의 `note`, `incremental_checks`의 줄, task P1-004J의 기록(`acceptance_result`, `note`, `delivery`), `context/HANDOFF.md`와 `context/PROJECT_STATUS.md`의 P1-004J의 글, 감사 보고의 "task P1-004J의 기록"과 두 표의 줄, 이 문서. 그 뒤에 수를 registry에서 다시 센다.

**registry에서 `origin/main`(`e0dfb15`)과 다른 것은 아래가 전부다**(도구로 견준 것이다: 항목 270개의 순서와 나머지 268개의 모든 칸, 맨 위의 다른 칸은 같다).

- 맨 위: `incremental_checks`에 줄 하나(11 → 12. 앞의 열하나는 그대로).
- BL-141: `activation_condition`(바꿈), `approval_reason`(뒤에 더함), `related_pr`(null → 57), `verification_evidence`(null → 글), `updated_at`, `authorization_reading.approved_value`(뒤에 더함), `approval_basis`의 둘째의 `covers`(바꿈: B-M4를 "default ACL의 inventory"로 잘못 풀어 적은 것을 고쳤다. 그것은 B-M5다), `note`(뒤에 더함).
- BL-182: `activation_condition`(바꿈), `approval_reason`(뒤에 더함), `related_pr`(null → 57), `verification_evidence`(null → 글), `updated_at`, `authorization_reading.approved_value`(뒤에 더함), `note`(뒤에 더함).
- 2026-12-25의 자기 점검: 두 칸은 `main`에 있는 대로 다시 비웠다. 맨 아래 "기록의 자기 점검". 두 항목 모두다. `activation_condition`은 시작한 것만 남겼다.
- 새 항목: BL-279(줄 23), BL-280(줄 3).
- 두 항목의 상태, 우선순위, 목표, 승인 구분, 수용 기준, 옮겨 실은 글, 줄은 바뀌지 않았다.

**수.** 항목 270 → 272, 열린 것 225 → 227, SCHEDULED 73 → 74, BLOCKED 22 → 23, 열린 `merge` 64 → 66, Low 88 → 90, 목표 P2 103 → 104, "관련 모듈 변경 시" 17 → 18, 묶인 줄 1361 → 1387. READY 27, NEEDS_APPROVAL 100, 개발 task를 가리키는 열린 항목 44는 그대로다(`python3 context/evidence/OPS-014/totals.py`).

**이 기록이 보지 못한 것과 조정 agent가 볼 것.**
- 열려 있는 다른 PR(조정 agent가 알린 것: #55, #56)도 `context/BACKLOG.yaml`의 끝과 `incremental_checks`, 감사 보고의 수, `context/HANDOFF.md`와 `context/PROJECT_STATUS.md`의 수를 적은 문장을 고친다: 합칠 때 그 수를 registry에서 다시 세어야 한다(R15가 본다).
- Windows native에서 도는 Control Plane을 바라는지(ADR-040 한계 9)를 묻는 항목이 registry에 없다. BL-280의 `gitStopReason`의 줄을 고칠지가 그 답에 달려 있다. 이 기록의 범위 밖이어서 만들지 않았다.
- BL-141의 `risk`의 글은 B-M5(BL-183)에 관한 것이다: 나눌 때 남은 글이고 고치지 않았다.
- PR의 본문("merge 전에 남은 것", "승인")은 이 기록 전의 글이다: 조정 agent가 고친다.

### 기록의 보충 (2026-12-25)

조정 agent가 전한 보충 지시를 같은 기록 작성 agent가 따랐다. 그 지시는 다른 PR(#55)의 기록의 commit을 본 세 reviewer의 지적 가운데 모든 기록의 commit에 해당하는 일곱 가지다. 기록의 commit `96c2c09`(올라가 있다) 위에 commit 하나를 더 쌓았고 올리지 않았다. `main`을 다시 합치지 않았고 번호를 옮기지 않았다. 바꾼 것은 기록뿐이다. 이 commit도 어느 reviewer도 아직 읽지 않았다.

**1. 지적의 장부.** [`review_findings.json`](review_findings.json)(ADR-036 적용 세부 5, 꼴은 `context/evidence/OPS-014/review_findings.json`). 두 자리(A, B)의 보고서 여섯(회차 1–3)을 다시 읽고 적었다: 회차, reviewer, id, reviewer가 준 심각도, 처분. 심각도가 있는 지적은 29개다(모두 low: A 7·3·2, B 11·4·2. 뒤 회차에 부분으로 나눠 처분된 넷을 부분마다 적어 34줄). 심각도 없이 적힌 것은 26개다(관찰, note, 범위 밖 등록 대상: A 5·4·2, B 4·6·5).

| 처분 | 줄 | 뜻 |
|---|---|---|
| `closed_by_reviewer` | 18 | 그 자리의 뒤 회차 보고서가 닫았다고 적었다 |
| `fixed` | 6 | 고친 commit이 있고 그 reviewer의 확인 전이다: A의 1차 L7과 2차 N3, B의 1차 L11과 2차 R2-4(기록의 commit), A의 3차 R3-1과 B의 3차 R3-2(`216b5a6`) |
| `registered` | 10 | 고치지 않고 registry의 줄로 등록했다(BL-279에 8, BL-280에 2). 등록은 닫는 것이 아니다 |

심각도 없이 적힌 26개 가운데 15개는 registry의 줄이 되었고(BL-279에 14, BL-280에 1), 6개는 고쳐졌고 reviewer가 뒤 회차에 끝났다고 적었으며, 2개는 `216b5a6`이 고쳤고 확인 전이며(B의 3차 N1·N3), 3개는 바꾸지 않았다(B의 1차 N1·N3, 2차 N4: reviewer가 선택이라고 적었거나 그대로 둔 것을 받아들였다). 처분이 없는 것은 없다. BL-279의 줄 23개 가운데 22개와 BL-280의 줄 3개가 장부의 한 줄에 대응한다(만든 script가 대어 보았다). 남는 한 줄("확인하지 않은 것")은 지적이 아니다.

**2. 검사의 출력을 둔다.** 이 tree에서 돌린 두 검사의 출력이 [`registry_rules_check.txt`](registry_rules_check.txt)와 [`conservation_check.txt`](conservation_check.txt)다(둘 다 종료 상태 0, 걸린 것 0. 예외를 더하지 않았다). 위 "기록의 commit"의 표는 결과만 적고 출력을 두지 않았다: 이제 둔다. 번호를 옮긴 뒤에 다시 만든다.

**3. 옮긴 줄과 고쳐 쓴 수용 기준을 출처에 대어 본 것.**
- 견준 것: BL-141과 BL-182의 `acceptance_criteria`와 `source_acceptance`를 `main`(`e0dfb15`)의 것과(기록의 commit은 둘을 고치지 않았다: 도구로 견주었다), BL-279와 BL-280의 `acceptance_criteria`와 줄 26개를 두 reviewer의 보고서의 그 지적의 글과(줄마다: module, 조건, reviewer가 적은 근거와 고칠 방향, 구분), BL-182의 `note`가 BL-279로 넘겼다고 적은 구절을 그 옮겨 실은 글과.
- 찾은 것 하나: "고쳤거나 하지 않는 까닭을 적는다"의 갈래는 reviewer가 low로 적은 줄에만 쓴다(registry 규칙 10). BL-279와 BL-280의 처음의 글은 그 갈래를 모든 줄에 주었다. reviewer A가 심각도를 매기지 않은 줄 다섯(1차의 B1–B4는 BL-279, B5는 BL-280)에서 그 갈래를 뺐다: 그 줄은 고쳐야 채워지고, 고칠 수 없으면 닫지 않고 소유자의 결정을 묻는 항목으로 올린다. reviewer가 결함이 아니라고 적은 줄(관찰, note)과 "확인하지 않은 것"의 줄에는 남겼다(low보다 가볍게 적힌 것이다: 이 읽기는 작성자의 것이고 독립 리뷰가 본다).
- 찾은 것 둘: BL-182가 옮겨 실은 글의 구절 "거부 문장이 줄바꿈이 든 경로를 한 줄로 낸다"에는 까닭의 갈래가 없다. 기록의 commit은 그 구절의 남은 부분(운영자가 준 경로)이 BL-279에 있다고 `note`에만 적었고 BL-279의 그 줄들은 low의 갈래를 가졌다: 갈래가 생긴 것이다. 구절을 나눠 BL-182의 `source_acceptance`의 `moved`에 적었다. 세트 안에서 온 경로를 싣는 거부 문장은 BL-182가 맡고(수용 기준의 끝 문장), 운영자가 명령에 준 경로를 싣는 거부 문장 둘(`… is not a directory`, `… exists already`)은 BL-279가 그 글 그대로, 까닭의 갈래 없이 맡는다. `home_words`는 BL-279의 수용 기준에 글자 그대로 있다(script가 보았고 R27이 떠난 항목 쪽을 본다). 운영 체제의 오류는 거부 문장이 아니어서 그 구절의 것이 아니다: reviewer B가 "고치거나, 까닭을 적고 등록한다"로 준 low 줄 그대로다.
- 바꿀 것이 없던 것: BL-141의 글(옮긴 구절 둘의 `home_words`는 `main`에서 온 것이고 BL-183과 BL-182의 수용 기준에 글자 그대로 있다), 줄 26개의 글(빠진 조건이나 더해진 갈래를 찾지 못했다. 부하나 반복 실행의 출력을 요구하는 구절은 이 줄들에 없다), task의 `acceptance`(고치지 않았다). task의 `acceptance_result`와 `context/HANDOFF.md`에는 나눈 구절을 따라 문장을 더했다.

**4. commit 범위마다의 리뷰 기록**(ADR-027 적용 세부 1과 7). 구현 provider는 조정 agent의 기록이다. reviewer의 도구와 model은 조정 agent가 읽은 것이다: 두 자리 모두 새 문맥의 Claude Code subagent이고 model은 claude-fable-5-2다(그 transcript의 model 칸). 판정은 기록 작성 agent가 여섯 보고서의 머리에서 읽었다.

| commit 범위 | 쓴 provider | 첫 reviewer | 둘째 reviewer | 읽은 commit | 판정 |
|---|---|---|---|---|---|
| `7745499`(처음의 구현: `internal/backup`의 code와 test, 증거의 구현자 절) | Codex CLI | Claude Code 자리 A | Claude Code 자리 B | 1차 `90b5ac3` | PASS, PASS |
| `5fd2407`(1차 뒤의 수정) | Codex CLI | Claude Code 자리 A | Claude Code 자리 B | 2차 `234c3dc` | PASS, PASS |
| `01f4985`(2차 뒤의 수정) | Codex CLI | Claude Code 자리 A | Claude Code 자리 B | 3차 `0f0b487` | PASS, PASS |
| `90b5ac3`, `234c3dc`, `0f0b487`(조정 agent: ADR-026과 runbook의 문장, 증거의 조정 agent 절) | Claude Code | Codex CLI: **아직 하지 않았다** **(2026-12-26 고침: 이 리뷰는 있었다. Codex CLI가 `14d4b8a`에서 조정 agent의 commit 넷을 읽었고 판정은 PASS다. 아래 "Codex CLI의 `14d4b8a` 리뷰와 B-M4의 확인 (2026-12-26)".)** | Claude Code 자리 A·B가 그 회차의 diff 안에서 읽었다 | 1차 `90b5ac3`, 2차 `234c3dc`, 3차 `0f0b487` | 첫 reviewer의 판정은 없다. 두 자리는 그 회차마다 PASS |
| `216b5a6`(조정 agent: 3차 뒤의 문서), `8dbd59f`(`main`을 합친 것), `96c2c09`와 이 보충(기록 작성 agent) | Claude Code | Codex CLI: **아직 하지 않았다** (2026-12-26 고침: 이 행의 `216b5a6`은 위와 같이 Codex CLI가 `14d4b8a`에서 읽었다. `8dbd59f`와 기록의 commit은 그 리뷰의 범위가 아니었다: 기록의 commit은 뒤의 기록 확인 리뷰가 읽었다) | 아직 없다 | 읽은 reviewer가 없다 | 없다 |

어느 자리가 첫째인지를 가르는 기록은 없다: 둘 다 구현 provider가 아닌 provider의 새 문맥 reviewer여서 자리의 순서로 적었다. Claude가 쓴 commit들은 지금까지 Claude 쪽 reviewer만 읽었다. 그 범위의 첫 reviewer는 다른 provider여야 하고(적용 세부 1), 마지막 기록 head에서 그 commit들만 읽는 Codex CLI의 리뷰를 merge 전에 한다(조정 agent). 그 판정은 아직 없고 여기에 적지 않았다. (2026-12-26 고침: 그 리뷰는 merge 전에 있었고 판정은 PASS였다. 이 기록에 실리지 않았을 뿐이다: 아래 "Codex CLI의 `14d4b8a` 리뷰와 B-M4의 확인 (2026-12-26)".)

**5. 시작 전의 다시 읽기**(registry 규칙 13, ADR-036 적용 세부 11). task의 `note`가 그것을 시작한 뒤인 2026-12-25에 한 것으로 적는다(기록의 commit). 보충에서 BL-182의 수용 기준에 더한 끝 문장과 나눈 구절까지 지시 23 §6의 목록에 다시 대어 읽었다: 명시 승인으로 남긴 것에 드는 구절이 없고 `merge` 그대로다.

**6. 글이 바뀐 항목의 읽기**(적용 세부 12).
- 다시 하고 적은 것: BL-182, BL-279, BL-280의 `authorization_reading`(보충에서 수용 기준이 바뀌었다). 세 칸을 모두 다시 읽었고 결과는 같다: 값을 바꾸는 것 없음, 실제 실행이 있어야 하는 것 없음, 미정의 결정은 BL-280이 BL-245에 묶인 것 하나.
- 다시 읽고 그대로 참이라고 본 것: BL-141의 `authorization_reading`(기록의 commit이 `activation_condition`, `approval_reason`, `verification_evidence`, `note`를 고쳤고 수용 기준은 고치지 않았다: 2026-12-25의 읽기가 그 글에 맞는다). (2026-12-25의 자기 점검: 두 칸은 `main`에 있는 대로 다시 비웠다. 맨 아래 "기록의 자기 점검".)
- `protected_reading`은 네 항목에 없다: `merge` 항목은 `approval_reason`이 들지 않은 이름만 그 꼴로 적고(registry 규칙 13) R19가 건 이름이 없다.
- 감사 보고의 승인 표: 네 항목의 줄이 registry의 우선순위, 상태, 제목, `approval_reason`과 글자 그대로 같다(도구로 견주었다). 보충은 그 칸들을 바꾸지 않았다.

**7. 수.** 감사 보고의 "통계"의 수를 registry에 대어 모두 다시 세었다(R15가 찍는 수, 그리고 그 검사가 보지 않는 수는 손으로): 전체 272, 묶인 줄 1387, 후보 388(등록 379, 등록하지 않은 것 9), VERIFIED_DONE 18, SUPERSEDED 6, DUPLICATE 4, 두 영역 이상이 낸 것을 합친 항목 40, 열린 것 227(27, 3, 74, 23, 100), 우선순위 2·41·89·90·5, 개발 task를 가리키는 열린 항목 44와 task 24, P2 104, P3 23, P4 뒤 32(10, 6, 1, 15), 100 + 66(31, 65, 4). 맞다. 한 줄은 예외다: "그 밖의 수"의 줄은 `main`의 글(49와 16) 그대로 두었다. registry가 주는 수는 이 branch에서 50과 18, `main`에서 50과 17이다. 그 줄은 #55가 고치므로 충돌을 피하려고 건드리지 않는다는 것이 보충 지시다: 기록의 commit이 50과 18로 고쳤던 것을 되돌렸다. `main`을 다시 합친 뒤 이 branch의 수는 다시 18이어야 한다.

**번호를 옮길 때 고칠 곳에 더한다**(위 "번호는 옮겨질 수 있다"의 목록에): `review_findings.json`(항목의 id와 줄의 이름), BL-182의 `source_acceptance`의 `moved`의 `to`와 그 `note`·`authorization_reading`, task의 `acceptance_result`, 감사 보고의 "보충", 두 검사의 출력(다시 만든다).

**이 보충에서 돌린 것**(기록과 registry의 검사다. 제품 test는 돌리지 않았다. macOS, 시스템의 python3 3.9).

| 명령 | 결과 |
|---|---|
| `python3 scripts/validate_bundle.py` | 종료 상태 0, `PASS: 30 policies / 30 trace rows / 30 acceptance cases, all specs present; 8 phases; structured document parse and API references.` |
| `mise exec -- make docs-check` | 종료 상태 0, `Ran 66 tests`, `OK` |
| `python3 context/evidence/OPS-009/registry_rules_check.py` | 종료 상태 0, `registry_rules_check: 272 items, 62 tasks`, `total flagged: 0`. 출력: `registry_rules_check.txt` |
| `python3 context/evidence/OPS-009/conservation_check.py` | 종료 상태 0, `flagged: 0`. `96c2c09`의 출력과 다른 것은 옮긴 구절의 수(55 → 56, 다른 항목으로 32 → 33)와 그 한 줄(BL-182의 구절 → BL-279)이다. 출력: `conservation_check.txt` |
| `git diff --check`(commit 전), `git diff --check origin/main..HEAD`(commit 뒤) | 종료 상태 0, 출력 없음 |
| 세 JSON 파일(`context/BACKLOG.yaml`, `context/ACTIVE_TASKS.yaml`, `review_findings.json`)의 읽기(겹친 key를 오류로 보는 읽기) | 모두 읽히고 겹친 key가 없다 |
| registry를 앞의 head(`96c2c09`)의 것과 field마다 견줌 | 아래 |
| 이 commit이 더한 줄의 개인 정보 검사(home 경로, e-mail 주소, IP 주소, 접속 문자열, host와 계정의 이름, 임시 경로) | 더한 줄 1748개에 개인 정보가 없다. home 경로의 틀이 건 것이 하나 있다: 둔 검사의 출력에 실린 BL-076의 읽기의 글(실제 Runtime 설정 directory를 가리키는 일반적인 꼴이고 `main`의 registry에 있는 글이다). 누구의 경로도 아니다 |

**registry에서 `96c2c09`와 다른 것은 아래가 전부다**(도구로 견주었다: 항목 272개의 순서, 나머지 269개의 모든 칸, 맨 위의 칸은 같다).
- BL-182: `acceptance_criteria`(끝에 한 문장을 더함), `source_acceptance`의 첫째의 `moved`(새로: 구절 하나를 BL-279로), `authorization_reading.approved_value`(뒤에 더함), `note`(뒤에 더함).
- BL-279: `acceptance_criteria`(첫 문장을 셋으로 고쳐 씀: 갈래의 범위를 좁히고 나눠 온 구절을 더함. 뒤의 문장들은 그대로), `authorization_reading.approved_value`(뒤에 더함), `note`(뒤에 더함).
- BL-280: `acceptance_criteria`(앞의 두 문장을 고쳐 씀: 갈래의 범위를 좁힘. 뒤의 문장은 그대로), `authorization_reading.pending_decision`(뒤에 더함), `note`(뒤에 더함).
- 상태, 우선순위, 목표, 승인 구분, `approval_reason`, `approval_basis`, 줄, 수는 바뀌지 않았다.

### 기록의 자기 점검 (2026-12-25)

조정 agent가 전한 지시다: 다른 PR(#56)의 기록에서 다른 공급자의 reviewer(Codex CLI)가 결함으로 낸 두 꼴이 이 기록의 두 commit(`96c2c09`, `14d4b8a`)에 있는지 스스로 보고, 있으면 commit 하나로 고친다. `main`은 다시 합치지 않았고 번호도 옮기지 않았다(이 PR의 차례에 한다). 기록을 쓴 agent의 점검이고 독립 리뷰가 아니다. 바꾼 것은 기록뿐이다: `context/BACKLOG.yaml`, `context/ACTIVE_TASKS.yaml`, `context/audits/2026-12-23_BACKLOG_AUDIT.md`, 이 파일, 장부의 `note`, 둔 검사의 출력 하나(`registry_rules_check.txt`: BL-279의 읽기를 찍는 한 줄. `conservation_check.txt`는 다시 만들어도 같다).

**꼴 2 — registry의 `related_pr`, `related_commit`, `verification_evidence`를 task가 IN_REVIEW인 동안 채운 것: 있었고 고쳤다.** ADR-036 적용 세부 2는 그 세 칸을 task가 DONE이 되는 변경에서 채운다. `96c2c09`가 두 칸을 채웠다.

| 항목 | 칸 | `14d4b8a` | 지금 | `main` |
|---|---|---|---|---|
| BL-141, BL-182 | `related_pr` | 57 | null | null |
| BL-141, BL-182 | `verification_evidence` | "닫는 근거가 아니다: …"로 시작하는 글 | null | null |
| BL-141, BL-182 | `related_commit` | null | null(고치지 않았다) | null |
| BL-141, BL-182 | `activation_condition` | "시작했다: task P1-004J(…). 구현과 독립 리뷰 세 회차를 지났고 PR #57이 열려 있다(…)" | "시작했다: task P1-004J(2026-12-24 시작, branch agent/P1-004J-1, base main b0eca3d)" | "지금 할 수 있다"(BL-182는 "…(P1-004J와 함께)") |

`activation_condition`은 지시가 든 세 칸이 아니다. 같은 까닭(registry는 진행을 따라 적지 않는다: registry 규칙 1)으로 진행을 적은 뒷부분을 빼고, `main`에서 시작한 다른 항목이 쓰는 꼴(시작한 날, branch, base)만 남겼다. PR은 task P1-004J의 `delivery.pr`과 이 문서에 있다. 두 항목의 `note`에 날짜를 단 문장을 더했다. 수용 기준과 줄은 그대로여서 `authorization_reading`은 다시 하지 않았다.

**reviewer의 지적과 맞서는 곳이 하나 있다.** 두 reviewer는 그 두 칸을 merge 전에 있어야 하는 기록으로 들었다(reviewer A의 1차 L7과 2차 N3, reviewer B의 1차 L11과 2차 R2-4의 그 부분). 승인된 ADR-036의 글이 그 칸을 DONE이 되는 변경에서 채운다고 적으므로 그 부분에는 고친 것이 아니라 그 까닭으로 답한다. 닫는 것은 그 reviewer다: 장부의 그 네 줄은 그대로 두고 `note`에 날짜를 단 문단으로 적었다(심각도와 판정은 바뀌지 않았다).

**꼴 1 — 시작할 수 있다고 적힌 항목(READY, 선행 조건 없는 SCHEDULED) 안의, 지금 없는 것이나 다른 PR·task를 기다리는 구절과 줄: 찾지 못했다. 틀린 읽기 하나를 고쳤다.** ADR-036 적용 세부 4와 12 (다), registry 규칙 3에 대어 네 항목의 구절과 줄을 하나씩 다시 읽었다.

| 항목 | 상태, 선행 조건 | 본 것 | 결과 |
|---|---|---|---|
| BL-141 | READY, 없음 | 수용 기준의 두 문장, 줄 셋(묶음의 줄, J-1, 중복으로 적힌 줄) | 기다리는 것 없음: 모두 이 PR의 code와 test의 일이다. 환경이나 동의를 이름하는 낱말이 없다(R25가 건 것 0) |
| BL-182 | READY, 없음 | 수용 기준의 네 문장, 줄 열 | 기다리는 것 없음: 같다. Windows의 줄은 처음부터 BL-280에 두었다 |
| BL-279 | SCHEDULED, 없음 | 수용 기준의 문장들, 줄 스물셋 | 기다리는 줄 없음. "확인하지 않은 것"의 줄은 아래 표. `authorization_reading.real_execution`의 틀린 글 하나를 고쳤다 |
| BL-280 | BLOCKED, BL-245 | 줄 셋 | 이 꼴이 아니다: 시작할 수 있다고 적힌 항목이 아니고 막는 것이 `dependencies`에 있다 |

BL-279의 줄 가운데 "확인하지 않은 것"을 뺀 스물둘은 code, test, 문서의 글을 고치는 일이다. database가 있어야 하는 줄(reviewer A의 1차 B3·B4와 3차 관찰 1, reviewer B의 1차 L8·N4·L6의 남는 test)은 통합 test가 쓰는 일회용 database로 한다. 줄이 가리키는 code는 PR #57이 `main`에 들어갈 때 이 항목과 함께 들어가므로 다른 PR을 기다리는 줄이 없다.

"확인하지 않은 것"의 줄(돌려 보지 않은 것의 목록이고 결함으로 적힌 것이 아니다)은 부분마다 보았다.

| 부분 | 있어야 하는 것 | 지금 있는가 |
|---|---|---|
| terminal에서 누른 Ctrl-C | terminal의 line discipline이 foreground process group에 SIGINT를 보내는 길 | pty로 본다. 개발 장비에서 pty를 열 수 있다는 것은 재었다(아래). pty가 그 길을 그대로 낸다는 것은 작성자의 읽기다: reviewer가 확인한 것이 아니다 |
| version 확인과 database 단계에 보낸 process group의 신호 | 개발 장비, 일회용 database | 있다. 그 줄이 적듯 두 reviewer가 다른 단계에 같은 방식의 신호를 보냈다 |
| 저장소를 보는 확인이 10분의 한도에 닿는 경우 | 10분을 넘기는 실행(만든 저장소나 느린 대역 git) | 장비는 있다. 시간이 드는 일이다 |
| 상한 data에서 git이 스스로 죽는 경우 | 그런 data | 장비는 있다. 만들어 낼 수 있을지는 모른다: 되지 않으면 까닭을 적는다 |
| 올바르지 않은 UTF-8 이름의 파일을 disk에 두는 경우 | 그런 이름을 받는 파일 system | 개발 장비에는 없다(그 줄이 그렇게 적는다). CI의 Linux job `linux amd64 (go, web, docs)`가 ubuntu-24.04에서 `make check`로 `go test`를 돌린다(`.github/workflows/ci.yml`과 `Makefile`에서 읽었다. `14d4b8a`의 run 51641415096에서 success). **그 job의 파일 system이 그런 이름을 받는지는 재지 않았다** |
| 행이 든 config_revisions를 정책에 걸리는 role로 읽는 것 | 일회용 database | 있다 |

그래서 그 줄을 다른 항목으로 옮기지 않았고 새 항목도 만들지 않았다. 고친 것은 그 항목의 `authorization_reading.real_execution`이다: 앞의 글은 "확인하지 않은 것의 줄은 개발 장비와 일회용 database에서 본다"였고, 줄이 스스로 개발 장비의 파일 system이 거절한다고 적는 부분까지 개발 장비에서 본다고 적은 것이었다. 부분마다 볼 곳으로 고쳐 적었다. `pending_decision`에는 한 가지를 더했다: Ctrl-C를 남는 Go test로 만들려고 PTY를 다루는 library를 들이는 것은 BL-259가 묻는 새 의존성이고 이 항목의 일이 아니다(그 줄이 지는 것은 한 번 돌려 결과를 적는 것이다). 줄의 글, 수용 기준, 상태, `dependencies`는 고치지 않았다.

**pty의 측정**(개발 장비, macOS, 시스템의 python3 3.9, 대화형이 아닌 shell). pty에 붙인 자식 process에 0x03을 쓰고, master를 읽으며 끝나기를 기다렸다.

```
python3 - <<'EOF'
import os, pty, signal, time, select
pid, fd = pty.fork()
if pid == 0:
    os.execv('/bin/sleep', ['sleep', '20'])
time.sleep(0.8)
os.write(fd, b'\x03')
t0 = time.time(); st = None
while time.time() - t0 < 8:
    r, _, _ = select.select([fd], [], [], 0.2)
    if r:
        try: os.read(fd, 1024)
        except OSError: pass
    p, s = os.waitpid(pid, os.WNOHANG)
    if p: st = s; break
print('child ended after %.2fs: signaled=%s signal=%s (SIGINT is %d)' % (time.time() - t0, os.WIFSIGNALED(st), os.WTERMSIG(st), int(signal.SIGINT)))
EOF
child ended after 0.00s: signaled=True signal=2 (SIGINT is 2)
```

처음에 돌린 꼴(shell이 background로 띄운 sleep을 기다리게 하고, master를 읽지 않은 채 끝나기를 기다린 것)은 2분 안에 끝나지 않아 그 process를 끝냈다. 원인은 재지 않았다. 위는 둘째 꼴이다. 이 측정이 보인 것은 개발 장비에서 pty를 열 수 있고 0x03이 SIGINT가 된다는 것까지다: `backup` 명령을 pty에서 돌린 것이 아니다(그것은 그 줄을 맡는 task의 일이다).

**고치지 않고 적어 두는 것.**
- BL-280의 줄 가운데 reviewer A의 1차 B5(Windows에서 만들 수 없는 이름과 `sh` 대역이 있어야 하는 test)는, test에 건너뛰는 까닭을 적는 부분만 보면 Windows의 job 없이도 쓸 수 있다(돌려서 확인하는 것은 그 job이 있어야 한다). reviewer A가 Windows의 CI 항목과 함께 두라고 적어 그대로 두었다. 이 점검이 본 꼴의 반대 방향이다(기다리는 항목 안의, 일부는 지금 할 수 있는 줄).
- BL-141의 첫 줄(묶음의 줄)에 적힌 `status` NEEDS_APPROVAL은 최초 감사 때의 후보의 분류이고 `main`에 있는 글이다: 이 기록이 적은 것이 아니고 고치지 않았다.
- `context/HANDOFF.md`와 `context/PROJECT_STATUS.md`의 P1-004J의 글은 고치지 않았다(두 칸이나 그 줄의 볼 곳을 말하지 않는다. CI는 `96c2c09`의 run까지 적혀 있다). 지금의 값은 task의 `delivery`에 있다: 올라가 있는 head `14d4b8a`의 run 51641415096은 success이고, PR은 `main`(b02e29b: PR #55가 들어온 것)과 conflict가 있다(읽기만 하는 gh). `incremental_checks`의 줄도 그대로다.

**registry에서 `14d4b8a`와 다른 것은 아래가 전부다**(도구로 견주었다: 항목 272개의 순서, 나머지 269개의 모든 칸, 맨 위의 칸은 같다).
- BL-141, BL-182: `activation_condition`(뒷부분을 뺌), `related_pr`(57 → null), `verification_evidence`(글 → null), `note`(뒤에 더함).
- BL-279: `authorization_reading.real_execution`(마지막 문장을 고쳐 씀), `authorization_reading.pending_decision`(뒤에 더함), `note`(뒤에 더함).
- BL-280은 그대로다. 상태, 우선순위, 목표, 승인 구분, `approval_reason`, `approval_basis`, 수용 기준, 줄, 수는 어느 항목에서도 바뀌지 않았다.

task P1-004J의 기록에서는 `delivery.pr`(올라가 있는 head와 conflict)과 `delivery.ci`(`14d4b8a`의 run)만 고쳤다. 장부(`review_findings.json`)에서 바뀐 것은 `note`의 끝에 더한 문단뿐이다(도구로 견주었다: `rounds`, `findings`, `observations`는 같다).

**번호를 옮길 때 고칠 곳에 더한다**: 감사 보고의 "자기 점검", 이 절, BL-141·BL-182·BL-279의 `note`와 BL-279의 `authorization_reading`에 이 점검이 더한 글.

**이 점검에서 돌린 것**(기록과 registry의 검사다. 제품 test는 돌리지 않았다. macOS, 시스템의 python3 3.9).

| 명령 | 결과 |
|---|---|
| `python3 scripts/validate_bundle.py` | 종료 상태 0, `PASS: 30 policies / 30 trace rows / 30 acceptance cases, all specs present; 8 phases; structured document parse and API references.` |
| `mise exec -- make docs-check` | 종료 상태 0, `Ran 66 tests`, `OK` |
| `python3 context/evidence/OPS-009/registry_rules_check.py` | 종료 상태 0, `registry_rules_check: 272 items, 62 tasks`, `total flagged: 0`. 출력을 다시 만들었다: `registry_rules_check.txt` |
| `python3 context/evidence/OPS-009/conservation_check.py` | 종료 상태 0, `flagged: 0`. 출력을 다시 만들었다: `conservation_check.txt`(`14d4b8a`의 것과 같다) |
| `git diff --check`(commit 전) | 종료 상태 0, 출력 없음 |
| 세 JSON 파일(`context/BACKLOG.yaml`, `context/ACTIVE_TASKS.yaml`, `review_findings.json`)의 읽기(겹친 key를 오류로 보는 읽기) | 모두 읽히고 겹친 key가 없다 |
| registry와 장부를 앞의 head(`14d4b8a`)의 것과 field마다 견줌 | 위 |
| 이 commit이 더한 줄의 개인 정보 검사(home 경로, e-mail 주소, IP 주소, 접속 문자열, host와 계정의 이름, 임시 경로) | 더한 줄 120개에 개인 정보가 없다(일곱 틀 모두 건 것 0) |

### 번호를 옮김 (2026-12-26)

조정 agent가 정한 번호다(merge 순서 #56, #59, #57, #58에 따라). 이 branch가 만든 두 항목의 번호를 옮겼다. 내용, 상태, 승인 구분, 등급, 수용 기준, 줄은 그대로다.

| 옮기기 전(이 branch에서만 쓴 임시 번호) | 옮긴 뒤 | 항목 |
|---|---|---|
| BL-271 | BL-279 | backup 명령의 진단 문장과 inventory session에 남은 것 |
| BL-272 | BL-280 | backup 명령의 git 확인을 Windows native에서 돌릴 때 |

- **까닭.** 이 branch가 갈라진 뒤에 `main`이 같은 두 번호를 다른 항목에 썼다(PR #55와 #54의 merge). `main`의 그 번호는 그대로다. 위 표의 왼쪽 칸을 빼면 이 문서와 이 branch의 기록에서 옛 번호는 이 branch의 항목을 가리키지 않는다.
- **고친 자리.** `main`을 합치기 전에, 이 branch가 갈라진 자리(`e0dfb15`)에 없던 두 번호가 적힌 곳을 모두 고쳤다(그 자리에는 BL-270보다 큰 번호가 없으므로 이 branch의 두 번호는 모두 이 branch의 항목이다): `context/BACKLOG.yaml`(두 항목의 id, BL-141·BL-182의 글, `incremental_checks`의 줄), `context/ACTIVE_TASKS.yaml`(task P1-004J), `context/HANDOFF.md`, `context/PROJECT_STATUS.md`, 감사 보고, 이 문서, `review_findings.json`. 일곱 파일에서 BL-279가 131곳, BL-280이 53곳이다. 번호 뒤의 조사를 새 번호의 읽기에 맞췄다(열다섯 곳). 날짜를 단 앞 절들이 적은 그때의 수(항목 270 → 272 등)와 그때의 일("번호를 옮기지 않았다")은 그때의 기록이어서 그대로 두었다.
- **검사의 출력 둘**(`registry_rules_check.txt`, `conservation_check.txt`)은 손으로 고치지 않았다: 합친 tree에서 명령으로 다시 만든다.

**PR #59의 branch를 합쳤다**(같은 날, merge commit `efe254f`). 조정 agent의 결정이다: 번호는 자리 순서대로 이어져야 하고(규칙 검사 R01) BL-275–BL-278은 PR #56과 #59의 branch에만 있어서, `main`(`61699d7`)이 아니라 PR #59의 branch(`agent/P1-004M-1`, `b8e3929`: PR #56의 branch와 `main` `61699d7`을 담고 있다)를 합쳤다. `main`만 합친 tree에서는 BL-274 다음이 BL-279여서 R01이 두 항목을 건다(번호만 옮긴 commit `4a8e61a`의 tree에서 돌려 본 것: 종료 상태 1, `BL-279: expected BL-271 at this place`, `BL-280: expected BL-272 at this place`). PR #57은 PR #59 위에 쌓여 있고 base는 `agent/P1-004M-1`이다.

- **충돌**은 context의 네 파일이고 모두 양쪽이 같은 자리에 더한 것이다. 둘 다 두었다: registry의 항목은 그 branch의 278개 뒤에 이 branch의 둘, `incremental_checks`는 그 branch의 줄들 뒤에 이 branch의 줄, 감사 보고의 절은 그 branch의 것들 뒤에 "task P1-004J의 기록", 표의 행은 번호 순서, PROJECT_STATUS는 그 branch의 줄들 뒤에 이 branch의 줄, HANDOFF는 "P1-004J 인계"를 그 branch의 절들 앞에. `context/ACTIVE_TASKS.yaml`과 `docs/runbooks/RECOVERY.md`는 git이 충돌 없이 합쳤다.
- **registry를 도구로 견주었다**: 앞의 270개의 칸마다 한쪽만 고친 값이 들어 있고(이 branch: BL-141, BL-182. 그 branch: BL-048, BL-056, BL-057, BL-086, BL-109. 양쪽이 함께 고친 칸은 없다), BL-271–BL-278은 그 branch의 것과, BL-279·BL-280은 이 branch의 것과 같다. 세 문서에서 어느 쪽이 쓴 줄도 빠지지 않았다(빠진 것은 지금의 수를 적는 줄뿐이고 그 줄은 아래처럼 다시 적었다).
- **수를 다시 세었다**(규칙 검사의 `--counts`와 손으로 센 것): 항목 280, 열린 것 235(READY 26, PARTIALLY_IMPLEMENTED 4, SCHEDULED 75, BLOCKED 27, NEEDS_APPROVAL 103), 우선순위 2 / 42 / 90 / 93 / 8, 열린 `merge` 71, `no` 61, 목표 P1 51, P2 109, P3 24, "관련 모듈 변경 시" 18, 묶인 줄 1426, 개발 task를 가리키는 열린 항목 46(그 task 26), `authorization_reading` 132와 닫힌 BL-151, 묶인 부분을 적는 것 25(부분 43). 고친 자리: 감사 보고의 "통계"의 표와 "그 밖의 수"의 줄(위 "기록의 commit"과 "기록의 보충"이 `main`을 다시 합칠 때 다시 센다고 한 줄이다: 17이 18이 되었다), 그 보고의 문장 둘과 제목 하나, HANDOFF의 "OPS-009 인계"의 두 줄. 이 문서의 앞 절들과 감사 보고의 "수의 변화"가 적은 수는 그때의 것이어서 그대로다.
- **더한 기록**: registry의 `incremental_checks`의 줄 하나, PROJECT_STATUS의 줄 하나, HANDOFF "P1-004J 인계"의 맨 위 줄, 감사 보고의 "PR #59의 branch를 합친 뒤: 번호를 옮김", task P1-004J의 `delivery.pr`에 덧붙인 문장, 장부의 `note`의 한 문장.
- **하지 않은 것**: 제품 code, test, ADR, runbook은 건드리지 않았다. 독립 리뷰가 아니다: 번호를 옮긴 commit과 합친 commit, 이 기록은 어느 reviewer도 읽지 않았다. PR의 본문은 조정 agent의 것이다.
- **남은 일**: PR #56과 #59가 `main`에 들어간 뒤에 `origin/main`을 이 branch에 한 번 더 합치고 PR의 base를 `main`으로 되돌린다. base인 branch를 그 전에 지우면 이 PR이 merge 없이 닫힌다.

**돌린 것**(합친 tree, commit 전. macOS arm64, 시스템의 python3, mise의 Go 1.27.5).

| 명령 | 결과 |
|---|---|
| `python3 context/evidence/OPS-009/registry_rules_check.py` | 종료 상태 0, `registry_rules_check: 280 items, 66 tasks`, `total flagged: 0`(R01 포함 규칙 스물일곱 모두 ok, 쓴 예외 넷). 출력을 다시 만들었다: `registry_rules_check.txt` |
| `python3 context/evidence/OPS-009/conservation_check.py` | 종료 상태 0, `flagged: 0`. 출력을 다시 만들었다: `conservation_check.txt` |
| `python3 scripts/validate_bundle.py` | 종료 상태 0, `PASS: 30 policies / 30 trace rows / 30 acceptance cases, all specs present; 8 phases; structured document parse and API references.` |
| `mise exec -- make check` | 종료 상태 0(351초. Go test의 package 25개 ok, 실패 없음) |
| `git diff --check` | 종료 상태 0, 출력 없음 |

### merge의 차례의 준비 (2026-12-26)

조정 agent가 맡긴 일이다. 쓴 것은 위 "번호를 옮김 (2026-12-26)"을 쓴 agent(Claude)다: 이 PR의 구현자(Codex CLI)가 아니다. merge하지 않았다: 준비까지다. 독립 리뷰가 아니다.

**합친 것.** PR #56(`a1836d8`), PR #60(`c9097a8`), PR #59(`c57fd0f`, 2026-12-26T00:17:08Z)가 main에 들어왔다. main `c57fd0f`를 이 branch에 합쳤다: merge commit `ac2cc5c`. PR #59는 squash merge여서 main의 tree가 그 PR의 마지막 commit `92d2210`의 tree와 같고(`72aa558`), 이 branch는 그 PR의 branch를 `b8e3929`까지만 담고 있었다(위 "번호를 옮김"의 `efe254f`). 이력이 이어지지 않아 git이 여덟 파일을 양쪽이 고친 것으로 보았다. (2026-12-26 고침, Claude reviewer가 `e9249b1`의 확인 리뷰에서 낸 L2: 여덟은 합칠 때 git이 충돌로 꼽은 파일의 수다. `git merge-tree --write-tree --name-only c91ee52 c57fd0f`가 같은 여덟을 낸다. `git show --cc ac2cc5c`가 보이는 것은 셋뿐이다(`context/ACTIVE_TASKS.yaml`, `context/BACKLOG.yaml`, `context/HANDOFF.md`): 결과가 어느 부모의 것과도 다른 파일만 거기에 나오고, 한쪽 부모의 것을 그대로 둔 다섯은 나오지 않는다. 그래서 그 commit만 보아서는 여덟이라는 수를 확인할 수 없다.) 어느 쪽을 통째로 고르지 않고 파일마다 셋을 견주었다: 양쪽이 함께 담은 `b8e3929`의 것(S), main `c57fd0f`의 것(M), 이 branch `c91ee52`의 것(B).

| 파일 | 견준 것 | 둔 것 |
|---|---|---|
| `context/PROJECT_STATUS.md` | M이 S와 같다(`git diff --quiet b8e3929 origin/main -- 파일`). 고친 것은 B뿐이다 | B |
| `context/audits/2026-12-23_BACKLOG_AUDIT.md` | M이 S와 같다. 고친 것은 B뿐이다 | B |
| `context/evidence/P1-004K/README.md` | B가 S와 같다(`git diff --quiet b8e3929 c91ee52 -- 파일`). 고친 것은 M뿐이다 | M |
| `context/evidence/P1-004M/README.md` | B가 S와 같다. 고친 것은 M뿐이다 | M |
| `context/evidence/P1-004M/review_findings.json` | B가 S와 같다. 고친 것은 M뿐이다 | M |
| `context/ACTIVE_TASKS.yaml` | 양쪽이 고쳤다. S를 바탕으로 `git merge-file`: 겹친 자리 0. 결과를 task마다 견주었다(66개): M이 고친 것은 P1-004K와 P1-004M, B가 고친 것은 P1-004J, 양쪽이 함께 고친 task는 없다 | 합친 것 |
| `context/BACKLOG.yaml` | 양쪽이 고쳤다. S를 바탕으로 `git merge-file`: 겹친 자리 0. 결과를 항목의 칸마다 견주었다(280개): M이 고친 것은 BL-278의 `note`와 `updated_at`, B가 고친 것은 BL-141과 BL-182, B가 더한 것은 BL-279와 BL-280과 `incremental_checks`의 줄 둘, 양쪽이 함께 고친 칸은 없다 | 합친 것 |
| `context/HANDOFF.md` | 양쪽이 고쳤다. S를 바탕으로 `git merge-file`: 겹친 자리 0(M은 "P1-004M 인계"와 "P1-004K 인계"의 줄을, B는 "P1-004J 인계"의 절을 고쳤다) | 합친 것 |

- 합친 결과가 `c91ee52`에 더한 것은 main이 `b8e3929` 뒤에 더한 것과 글자까지 같다: stage한 tree와 `c91ee52`의 차이가 `git diff b8e3929 origin/main`과 같다(파일 10개, 더한 568줄과 뺀 16줄. 파일마다의 수와 더하고 뺀 줄을 견주었다). 들어온 것은 PR #59의 merge의 차례의 기록(`92d2210`)과 PR #60의 파일 둘이다.
- 이 PR이 main에 더하는 것은 합치기 전과 같다: `git diff origin/main...HEAD`(합친 뒤, 이 절의 기록 전)는 파일 15개, 더한 3184줄과 뺀 83줄이고 `git diff b8e3929...c91ee52`와 파일마다의 수와 더하고 뺀 줄이 같다.
- 충돌하지 않은 것 가운데 이 PR의 제품 파일(`internal/backup`의 넷, `docs/adr/ADR-026.md`, `docs/runbooks/RECOVERY.md`)은 main이 건드리지 않았다.

**기록 확인 리뷰가 남긴 low.** 두 reviewer가 `c91ee52`에서 낸 것이다(Codex CLI: PASS, low 2. Claude의 새 문맥 reviewer: PASS, low 3). 두 보고서의 원문을 읽고 적었다(보고서는 저장소에 없고 조정 agent의 작업 directory에 있다). **고쳤다는 것은 닫은 것이 아니다: 낸 reviewer가 닫는다.** 이 고침을 읽은 reviewer는 아직 없다.

| 지적 | 낸 reviewer가 적은 것 | 한 것 |
|---|---|---|
| Codex CLI의 첫째 (low) | PR의 본문의 독립 리뷰 표가 reviewer B의 L2, L6, R2-2를 닫힌 것으로만 적는다. 장부는 reviewer가 닫은 몫과 BL-279에 올린 몫으로 가른다 | PR의 본문의 표의 그 두 칸에 날짜를 단 고침을 넣는다(저장소 밖이다: 이 commit을 올린 뒤에 한다). 장부와 task의 `delivery.review`는 처음부터 갈라 적고 있어 고치지 않았다 |
| Codex CLI의 둘째 (low) | PR의 본문이 registry의 등록을 PR #53 뒤의 일로 적는다. 리뷰의 절에 공급자별 구성과 reviewer의 model이 없다 | 앞의 것은 조정 agent가 본문에서 이미 고쳤다("merge 전에 남은 것"의 2026-12-26의 글). 뒤의 것은 이 차례에 본문에 더하는 절에 적는다(구현 Codex CLI, reviewer 둘은 새 문맥의 Claude Code subagent이고 model은 claude-fable-5-2: task의 `delivery.review`가 조정 agent의 읽기로 적은 것이다) |
| Claude reviewer L1 (low) | 장부의 "fixed"인 넷(1차 A의 L7, 1차 B의 L11, 2차 A의 N3, 2차 B의 R2-4)의 `disposition.where`가 `96c2c09`가 BL-141·BL-182의 `related_pr`과 `verification_evidence`를 채웠다고 적는다. `8c6ef59`가 그 칸들을 다시 비웠다(장부의 `note`는 그렇게 적는다) | [`review_findings.json`](review_findings.json)의 그 넷의 `where`의 끝에 날짜를 단 고침을 달았고 `note`에 한 문장을 더했다. `kind`, 심각도, 판정은 그대로다 |
| Claude reviewer L2 (low) | 번호만 옮긴 commit `4a8e61a`는 그것 하나만으로는 R01이 통과하지 않는다(합친 tree는 통과한다. 위 "번호를 옮김"이 그렇게 적는다) | 고치지 않았다. 지나간 commit의 tree는 고칠 수 없다(commit을 고쳐 쓰거나 force push하지 않는다). 그 commit 하나만 떼어 검사하거나 bisect할 때만 드러난다. 앞의 PR들처럼 squash merge로 들어가면 그 commit은 main에 남지 않는다 |
| Claude reviewer L3 (low) | task의 `delivery.pr`과 `delivery.ci`가 head `14d4b8a`, CONFLICTING, "지금의 head의 run은 아직 없다"를 지닌다(날짜가 있는 글이다) | 두 칸의 끝에 2026-12-26의 글을 더했다: 어느 문장이 그때의 글인가, 그 뒤의 head와 run(`c91ee52`의 run 51824764084: job 다섯 성공), 이 차례의 merge. `delivery.review`에도 기록 확인 리뷰의 판정을 더했다 |

**승인.**

| | |
|---|---|
| 누가 | 소유자의 위임을 받은 쪽. 댓글은 저장소 소유자의 GitHub 계정으로 적혔고 자기를 이렇게 적는다: "이는 ChatGPT가 소유자 위임에 따라 남긴 결정 기록이며, 독립 reviewer의 추가 PASS 또는 미결 사항에 대한 포괄적 승인이 아닙니다. 범위가 실질적으로 변경되는 경우 기존 승인 정책을 적용합니다." |
| 언제 | 2026-12-25T23:33:56Z (2026-12-26 08:33 +09:00) |
| 어디 | https://github.com/heracles-jo/ai-engineering-os/pull/57#issuecomment-8079134726 |
| 든 head | "대상 head: `c91ee524c0fafe03ce5d93718fab82e0175ccf39`" |
| 든 범위 | "승인 범위: ADR-026 보완, 기존 백업 형식과 호환되는 DB 권한 inventory 조회 설정 및 진단 메시지, RECOVERY.md 3단계 변경. BL-183의 별도 형식 변경은 제외" |
| 위임의 기록 | [소유자 지시 39](../../audits/2026-12-26_OWNER_INSTRUCTION_39.md). 그 원문은 조정 agent가 건넨 글이다: 이 절의 작성자는 소유자의 말을 직접 확인하지 않았다 |

댓글의 범위가 든 것은 이 PR이 승인을 구한 넷(task의 `delivery.approval`의 (1)–(4): ADR-026의 글, DB 권한의 inventory를 읽는 code, 명령의 거부 문장, 복구 runbook의 3단계)과 같은 것이라고 읽었다. 낱말은 다르다: 작성자의 읽기다. "BL-183의 별도 형식 변경은 제외"는 이 PR이 하지 않은 default ACL의 줄이다.

**지금의 head는 그 댓글이 든 head(`c91ee52`)가 아니다.** 그 위에 commit 둘이 있다: main을 합친 `ac2cc5c`와 이 절을 싣는 기록의 commit. 그 댓글은 이 일을 미리 적는다: "실제 merge는 기존 필수 검증, 최신 main 기준 및 보호 규칙, 선행 PR/Backlog 번호 정합성 조건을 모두 충족할 때만 진행합니다. 선행 PR을 먼저 main에 반영하고 현재 작업 방식대로 base를 갱신하여 필요한 영향 범위 검증과 CI를 마칩니다." 이 commit들이 그 일이다(먼저 들어온 PR #56, #60, #59를 담은 main을 합쳤고, 아래의 검사를 돌렸으며, CI는 올린 뒤에 돈다).

승인 범위가 든 것은 `c91ee52`와 같다(기록을 commit하기 전의 tree에서 돌렸다):

```
$ git diff --stat c91ee52 -- internal cmd web docs/adr/ADR-026.md docs/runbooks/RECOVERY.md
(출력 없음)
$ git diff --stat c91ee52 ac2cc5c
 context/ACTIVE_TASKS.yaml                         |  22 +--
 context/BACKLOG.yaml                              |   4 +-
 context/HANDOFF.md                                |   4 +-
 context/audits/2026-12-26_OWNER_INSTRUCTION_38.md | 216 ++++++++++++++++++++++
 context/audits/2026-12-26_OWNER_INSTRUCTION_39.md |  73 ++++++++
 context/evidence/P1-004K/README.md                |  30 +++
 context/evidence/P1-004K/delivery_check.txt       |  81 ++++++++
 context/evidence/P1-004M/README.md                | 100 +++++++++-
 context/evidence/P1-004M/review_findings.json     |   2 +-
 docs/adr/ADR-035.md                               |  52 ++++++
 10 files changed, 568 insertions(+), 16 deletions(-)
```

`c91ee52`와 달라진 것은 둘뿐이다: main이 들여온 것(위의 열 파일. PR #59의 기록과 PR #60의 파일 둘이고 이 PR의 diff가 아니다)과 이 절의 기록(아래 "바꾼 파일": 모두 `context/` 아래다). 그 댓글은 "범위가 실질적으로 변경되는 경우 기존 승인 정책을 적용합니다"라고도 적는다. 위의 diff가 보이는 것은 여기까지이고, 그것으로 충분한지를 이 절이 판정하지 않는다.

task의 `delivery.approval`을 `YES`와 이 기록으로 적었다. registry의 BL-141과 BL-182의 `approval_status`는 `pending` 그대로 두었다: 항목을 닫는 변경(merge와 main의 확인 뒤)이 함께 고친다(닫힌 BL-151이 그 꼴이다).

**이 commit이 함께 싣는 기록.** 먼저 들어온 PR #59(task P1-004M)의 merge 뒤의 사실이다: 그 task의 `delivery`, [`context/evidence/P1-004M/README.md`](../P1-004M/README.md)의 "merge 뒤의 기록 (2026-12-26)", [`delivery_check.txt`](../P1-004M/delivery_check.txt), 인계의 "P1-004M 인계"의 줄, `context/PROJECT_STATUS.md`의 끝 줄(PR #56, #60, #59의 merge), 그 PR의 마지막 확인 리뷰가 낸 low 여섯 가운데 다섯의 고침. **task P1-004M은 DONE으로 적지 않았다**(IN_REVIEW): 그 task의 항목 BL-276이 열려 있고(규칙 검사 R07), 그 항목은 reviewer가 medium으로 낸 것이어서 고친 것을 본 그 reviewer의 확인으로 닫히는데 그 확인을 적은 보고서가 없다. task P1-004K의 DONE과 BL-109를 가르는 것은 조정 agent가 PR #58 뒤의 기록에서 한다고 전했다: 이 commit은 하지 않았다.

**수와 번호.** registry의 수는 `c91ee52`와 같다: 항목 280, 열린 것 235, task 66. 이 차례에 registry에서 바뀐 것은 main이 들여온 BL-278의 `note`의 한 군데와 `updated_at`뿐이고, 이 절의 기록은 registry를 바꾸지 않았다. `incremental_checks`에 기록을 더하지 않았다(항목의 내용, 상태, 줄, 수가 바뀌지 않았다). 이 task의 두 항목의 번호는 BL-279와 BL-280 그대로다: main의 마지막 항목이 BL-278이 되어 그 다음이다(규칙 검사 R01 ok).

**branch.** 이 commit을 올린 다음 PR의 base를 `agent/P1-004M-1`에서 main으로 되돌린다. **PR #57을 merge할 때 branch `agent/P1-004J-1`을 지우지 않는다**: PR #58(task P1-005C)의 base가 그 branch다. 지우면 그 PR이 merge 없이 닫힌다. base를 되돌린 뒤에는 `agent/P1-004M-1`을 base로 둔 열린 PR이 없다(2026-12-26에 `gh pr list`로 읽은 것: 열린 PR은 #50, #57, #58이고 #58의 base는 위와 같다). `agent/P1-004K-1`과 `agent/P1-004M-1`도 이 차례에 지우지 않았다.

**바꾼 파일**(기록의 commit. 모두 `context/` 아래다).

| 파일 | 바꾼 것 |
|---|---|
| `context/ACTIVE_TASKS.yaml` | task P1-004J의 `delivery`의 pr·ci·review(끝에 2026-12-26의 글)와 approval(승인의 기록). task P1-004M의 `delivery`의 여섯 칸과 `note`의 끝. 두 task의 `status`는 IN_REVIEW 그대로다 |
| `context/HANDOFF.md` | "P1-004J 인계"의 맨 위 줄. "P1-004M 인계"의 한 문장 뒤의 고침과 2026-12-26의 줄 |
| `context/PROJECT_STATUS.md` | 끝의 줄 하나 |
| [`review_findings.json`](review_findings.json) | 넷의 `disposition.where`의 끝과 `note`의 끝(Claude reviewer L1) |
| 이 문서 | 이 절 |
| [`registry_rules_check.txt`](registry_rules_check.txt), [`conservation_check.txt`](conservation_check.txt) | 바뀌지 않았다: 이 tree에서 명령으로 다시 냈고 둘 다 `c91ee52`에 commit된 것과 byte까지 같다(그래서 이 commit의 diff에 없다) |
| `context/evidence/P1-004M/README.md` | 번호 목록의 고침, 한 문장 뒤의 고침, "merge 뒤의 기록 (2026-12-26)" |
| `context/evidence/P1-004M/delivery_check.txt` | 새 파일 |

`context/BACKLOG.yaml`, 감사 보고, `docs/`, 제품 code와 test, workflow, 검증 script는 이 commit이 바꾸지 않았다.

**돌린 것**(기록까지 한 tree, commit 전. macOS arm64, 시스템의 python3, mise의 Go 1.27.5).

| 명령 | 결과 |
|---|---|
| `python3 context/evidence/OPS-009/registry_rules_check.py` | 종료 상태 0, `registry_rules_check: 280 items, 66 tasks`, `total flagged: 0`(R01, R07, R15 포함 규칙 스물일곱 모두 ok, 쓴 예외 넷). 출력을 다시 냈다: `registry_rules_check.txt`와 byte까지 같다 |
| `python3 context/evidence/OPS-009/conservation_check.py` | 종료 상태 0, `flagged: 0`. 출력을 다시 냈다: `conservation_check.txt`와 byte까지 같다 |
| `python3 scripts/validate_bundle.py` | 종료 상태 0, `PASS: 30 policies / 30 trace rows / 30 acceptance cases, all specs present; 8 phases; structured document parse and API references.` |
| `mise exec -- make docs-check` | 종료 상태 0 |
| `git diff --check` | 종료 상태 0, 출력 없음 |
| `mise exec -- make check` | 종료 상태 0(Go test의 package 25개 ok, 실패 없음) |
| 더한 줄의 비공개 정보 검사(`git diff c91ee52`의 더한 줄에서 host 이름, IP 주소, 계정 이름, home 경로를 찾았다) | 나온 것은 이 저장소의 공개 주소(PR의 댓글의 URL)뿐이다. 계정의 이름은 "저장소 소유자의 계정"으로만 적었다 |

작성자의 확인이고 독립 리뷰가 아니다. **읽은 reviewer가 없는 commit**: main을 합친 `ac2cc5c`와 이 기록의 commit. 제품 code와 test는 이 둘에서 바뀌지 않았다.

### merge 뒤의 기록 (2026-12-26)

PR #57이 main에 들어온 뒤의 사실이다. 쓴 것은 위 "merge의 차례의 준비 (2026-12-26)"를 쓴 agent(Claude)다: 이 PR의 구현자(Codex CLI)가 아니다. PR #57은 자기의 merge 뒤의 사실을 실을 수 없어 그 다음 PR(#58, branch `agent/P1-005C-1`)의 기록 commit이 싣는다. 독립 리뷰가 아니다: 이 절과 그 commit은 어느 reviewer도 읽지 않았다.

**merge와 그 근거.** 명령과 출력은 [`delivery_check.txt`](delivery_check.txt)에 있다(읽기만 했다).

| 무엇 | 읽은 것 |
|---|---|
| merge | PR #57, squash merge, 2026-12-26T00:54:58Z(2026-12-26 09:54 +09:00). merge한 것은 저장소 소유자의 GitHub 계정이다. main `14ac171`, 부모는 `c57fd0f` 하나 |
| merge된 것 | PR의 마지막 commit `e9249b1`. main의 tree가 그 commit의 tree와 같다(`6e64d5c`) |
| 그 commit의 CI | run 51872357525(pull_request): job 다섯 성공. 이 run은 push로 생기지 않았다: 올린 때에 PR이 그때의 base와 충돌하고 있었고 base를 되돌린 것도 run을 만들지 않아, PR을 한 번 닫았다가 다시 열었다(이 절의 작성자가 했고 조정 agent에게 보고했다). 위 "merge의 차례의 준비"가 "CI는 올린 뒤에 돈다"고 적은 것은 그렇게 되지 않았다 |
| 그 commit의 리뷰 | 확인 리뷰 둘, 범위는 `c91ee52..e9249b1`의 merge의 해결과 기록. Codex CLI: PASS, high 0, medium 0, low 2. Claude의 새 문맥 reviewer: PASS, high 0, medium 0, low 2. PR의 댓글 issuecomment-8080547881이 같은 판정을 적는다. 보고서는 저장소에 없다 |
| 승인 | 위 "승인"의 댓글(head `c91ee52`). merge된 head와 그 head 사이에 `internal`, `cmd`, `web`, ADR-026, RECOVERY.md의 차이가 없다 |
| merge 뒤 main의 CI | run 51873881262(push): linux의 job 넷 성공, macOS의 job은 push에서 돌지 않는다(skipped는 통과가 아니다. 같은 tree의 PR run에서는 성공이었다). integration job의 log에 `ok … internal/backup`이 있다 |
| 점검 도구 | `python3 scripts/pr-audit.py`가 `#57 … MERGED_INTO_MAIN`을 낸다. exit status 1은 앞서부터 있던 PR #24, #26, #32 때문이다 |
| 되돌려지지 않았다 | 읽은 때의 `origin/main`이 `14ac171` 자신이다 |

**task P1-004J는 DONE이다.** `delivery`의 여섯 칸을 위의 사실로 적었다. 글이 있던 넷(pr, ci, review, approval)은 앞의 글을 "앞의 기록" 뒤에 그대로 두었고, `merged`와 `main_verified`의 앞의 값은 `NO`였다.

**BL-141과 BL-182를 닫았다(VERIFIED_DONE).** task가 DONE이 되는 변경에서 닫는다(ADR-036 적용 세부 2, registry 규칙 3: 위 "기록의 자기 점검"이 그때까지 비워 둔 `related_pr`, `related_commit`, `verification_evidence`를 이 변경이 채웠다). 닫기 전에 두 항목의 수용 기준을 구절마다 main `14ac171`의 code와 test에 다시 대어 읽었다. test의 이름과 자리는 `git grep`으로 `origin/main`에서 찾았다([`delivery_check.txt`](delivery_check.txt)의 5). **이 절의 작성자는 그 test들을 따로 돌리지 않았다**: 돌린 것은 위의 두 CI run이다. 채워지지 않은 구절은 찾지 못했다. 작성자의 읽기다.

| 항목 | 수용 기준의 구절 | main에 있는 것 |
|---|---|---|
| BL-141 | inventory를 읽는 session이 quote_all_identifiers를 끄고 | `inventory.go` 62행: 읽기 전용 transaction 안의 `SET LOCAL quote_all_identifiers = off` |
| BL-141 | 그 설정이 켜진 role로도 backup create와 verify --role이 선다는 test가 있다 | 통합 test `TestInventoryQuoteAllIdentifiers`: 그 설정을 login의 기본값으로 켠 접속으로 봉인하고(`Create`), 켜진 접속이 읽은 inventory로 설정이 꺼진 접속이 봉인한 세트를 대조하며(`verify`), 켜진 접속이 봉인한 세트를 대조한다(`Verify`). CLI를 부르는 test는 아니다: 위 "변경 전 세트와 같은 DB의 대조"의 2가 CLI의 `verify --role`과 같은 DB 읽기와 검증이라고 적는다 |
| BL-141 | inventory의 줄이 바뀌지 않아 그 전에 봉인한 세트가 그대로 통과한다 | 같은 통합 test가 두 inventory 전체가 같음을 본다. 단위 test `TestSetSealedBeforeQuoteSetting`이 변경 전의 manifest 원문과 digest를 검증한다(fixture). 변경 전의 code가 실제 database에서 봉인한 세트와의 대조는 한 번의 실행이다(위 "조정 agent의 실행 결과"의 `compare`): 저장소에 남는 test가 그것을 쥐지 않는다. 그 남는 test는 BL-279의 줄이다(열려 있다) |
| BL-141 | (옮겨 실은 글) 설정이 켜진 login으로도 inventory가 같은 줄을 내고 봉인과 대조가 통과한다 | 위의 둘 |
| BL-182 | 허용 목록 밖 key 다섯과 parameter 둘의 순서에 따로 된 test가 있고 | `TestCreateRefuses`와 `TestVerifyRefusesWhatReadsOutsideTheSet`의 key 이름별 subtest 다섯, `TestGrantOrderAcrossParameters` |
| BL-182 | 허용된 key의 이상한 값이 거부 문장에 나오지 않으며 | `TestGitSettingValueNotRepeated`, `TestGitSettingNotRepeated` |
| BL-182 | 거부 문장의 "in that repository"가 고쳐져 있다 | `origin/main`의 `internal/backup`에 그 낱말이 든 줄이 없다. 안내는 저장소 밖에서 절대 경로로 이름만 보는 명령이다(`TestGitSettingNotRepeated`가 문장 전체를 견준다) |
| BL-182 | internal/backup의 열린 low(members)마다 고쳐졌거나 하지 않는 까닭이 적혀 있다 | 줄 열 가운데 아홉은 고쳤고 "새 문맥 9차 관찰 (3)"은 까닭을 적었다(항목의 `note`, 위 "항목별 조치와 회귀 검사"). 열 줄 모두 reviewer가 low로 낸 것이다 |
| BL-182 | 타입이 틀린 JSON manifest가 거부되는 test가 있고 변형 r8l12c가 죽는다 | `TestRoleNamesThatNeedQuotes`의 `boolean Restore`. 변형의 검출은 구현자의 실행 결과다(위 "항목별 조치와 회귀 검사"): 다시 돌리지 않았다 |
| BL-182 | 세트 안에서 온 경로를 싣는 거부 문장은 줄바꿈이 든 경로를 한 줄로 낸다 | `TestGitSettingPathOnOneLine`, `TestRefusalPaths`, `TestGitFailures`, `TestDisplayPathBytes`. 운영자가 명령에 준 경로를 싣는 거부 문장 둘은 BL-279가 맡는다(열려 있다) |

닫힌 항목은 수용 기준, 우선순위, 목표, 활성화 조건을 두지 않는다(규칙 검사 R02): 수용 기준의 글은 항목의 `verification_evidence`에 그대로 옮겼고 나머지 값은 `note`에 적었다. `approval_status`는 `approved`다(위 "승인"의 기록). BL-141의 묶음의 줄 둘에 `evidence`를 적었고(registry 규칙 9) 제목 끝에 지금의 사실을 더했다(제목의 "main에서 그대로다"는 최초 감사 때의 사실이다).

**닫음이 기대는 것 — 읽는 쪽이 볼 것.** BL-141의 출처 B-M4는 P1-004C의 리뷰에서 Codex가 medium으로 낸 것이다. 그것을 고친 구현자가 Codex CLI이고, 수정을 읽고 통과시킨 것은 Claude 쪽의 새 문맥 reviewer 둘이다(세 회차). **Codex CLI가 reviewer로서 이 수정을 닫는다고 적은 보고서는 없다**(Codex CLI의 기록 확인 리뷰 둘은 범위가 기록이었다). 이 절의 작성자는 이렇게 읽었다: B-M4는 PR #57의 리뷰가 낸 지적이 아니라 이미 main에 있던 결함이고(ADR-026 한계 25), 소유자 지시 23 §6으로 개발에 편입된 항목이며, 그런 항목은 task가 DONE이 되는 변경에서 닫는다(ADR-036 적용 세부 2). reviewer의 확인을 닫음의 조건으로 적은 BL-276과는 다르다(그 항목은 자기의 `note`가 그 조건을 적는다). 이 읽기는 작성자의 것이고 판정이 아니다: 틀렸다면 BL-141의 닫음과 이 task의 DONE은 그 확인 뒤로 미뤄야 한다. **(2026-12-26 고침: PR #58의 기록 확인 리뷰가 `47b8a6d`에서 이 읽기를 지적했다. Codex CLI는 medium으로(M1: 낸 reviewer의 확인 없이 닫혔다), Claude reviewer는 low로(L1: 버틸 만하나 세워진 것은 아니다). 그 뒤 B-M4의 확인이 났다: 새 문맥의 Claude reviewer, main `14ac171`, "B-M4: CLOSED". 아래 "Codex CLI의 `14d4b8a` 리뷰와 B-M4의 확인 (2026-12-26)".) (2026-12-26 고침: 이 확인은 기술적 증거이고 B-M4의 닫음이 아니다. PR #58의 `e90486c`의 재확인에서 두 reviewer가 그렇게 냈다. 닫음은 그 뒤 B-M4를 낸 reviewer의 자리에서 Codex CLI가 냈다(main `14ac171`, "B-M4: CLOSED"): 아래 "B-M4의 닫음: 낸 reviewer(Codex CLI)의 처분 (2026-12-26)".)**

**남은 것.** 이 task의 리뷰가 남긴 것은 BL-279(SCHEDULED)와 BL-280(BLOCKED)에 열려 있다: 고치지 않았다. default ACL의 줄은 BL-183이 소유자의 결정을 기다린다.

**확인 리뷰가 남긴 low.** 두 reviewer가 `e9249b1`에서 낸 넷이다. 두 보고서의 원문을 읽고 적었다. **고쳤다는 것은 닫은 것이 아니다: 낸 reviewer가 닫는다.**

| 지적 | 낸 reviewer가 적은 것 | 한 것 |
|---|---|---|
| Codex CLI의 첫째 (low) | `context/HANDOFF.md`가 이 PR이 main에 더하는 파일을 15개로 적는다. 합친 commit `ac2cc5c`에서는 맞고, 기록 commit `e9249b1`이 task P1-004M의 증거 파일 둘을 더해 head에서는 17개다 | 그 문장 뒤에 날짜를 단 고침을 달았다(15는 `ac2cc5c`까지의 수, merge된 head에서는 17) |
| Codex CLI의 둘째 (low) | `context/evidence/P1-004M/README.md`가 `delivery`의 여섯 칸의 앞의 글을 모두 남겼다고 적는다. 남긴 것은 넷이고 `merged`와 `main_verified`의 `NO`는 바꾼 것이다(새 값은 맞다) | 그 문장 뒤에 날짜를 단 고침을 달았다 |
| Claude reviewer L1 (low) | BL-276이 BLOCKED이고 막는 까닭으로 적은 것(PR #56이 main에 들어간다)이 지난 것이다 | 그 항목의 `note`에 날짜를 단 문장을 더했다: PR #56과 #59는 main에 들어왔고, reviewer의 확인은 2026-12-26에 났으며(새 문맥의 Claude reviewer가 O1을 낸 reviewer의 자리를 대신해 main `c57fd0f`에서 보고 닫았다. 새 low 하나), 닫음은 뒤의 기록이 한다. **상태와 다른 칸은 고치지 않았다**(조정 agent의 지시다) |
| Claude reviewer L2 (low) | 증거가 충돌한 파일을 여덟으로 적는다. `git show --cc ac2cc5c`가 보이는 것은 셋이어서 그 commit으로는 여덟을 확인할 수 없다 | 위 "merge의 차례의 준비"와 인계의 그 문장 뒤에 날짜를 단 고침을 달았다: 여덟은 합칠 때 git이 충돌로 꼽은 수이고 `git merge-tree`로 다시 낼 수 있다 |

**하지 않은 것.** BL-109를 가르는 것과 task P1-004K의 DONE, BL-276의 닫음과 task P1-004M의 DONE, O1의 확인이 낸 새 low의 등록: 조정 agent가 PR #58 뒤의 기록에서 한다고 전했다. 장부([`review_findings.json`](review_findings.json))에 `c91ee52`와 `e9249b1`의 회차를 더하지 않았다. (2026-12-26 고침: 더했다. 그것을 빼 둔 것이 PR #58의 `47b8a6d`의 리뷰에서 지적되었다: 아래 "Codex CLI의 `14d4b8a` 리뷰와 B-M4의 확인 (2026-12-26)".) 이 directory의 [`registry_rules_check.txt`](registry_rules_check.txt)와 [`conservation_check.txt`](conservation_check.txt)는 PR #57의 마지막 commit 때의 출력 그대로다: 이 변경의 tree의 출력은 [`../P1-005C/`](../P1-005C/registry_rules_check.txt)에 있다. branch `agent/P1-004J-1`은 지우지 않았다.

**바꾼 파일과 돌린 검사**는 [P1-005C의 증거](../P1-005C/README.md)의 "merge의 차례의 준비 (2026-12-26)"에 있다(같은 commit이다).

### Codex CLI의 `14d4b8a` 리뷰와 B-M4의 확인 (2026-12-26)

기록을 쓴 agent가 조정 agent의 지시로, PR #58의 branch(`agent/P1-005C-1`)에서 적었다(이 task의 PR #57은 이미 main에 들어갔다). 독립 리뷰가 아니다. 까닭과 그 PR의 리뷰가 낸 지적은 [P1-005C의 증거](../P1-005C/README.md)의 "기록 확인 리뷰(47b8a6d)의 지적을 고침 (2026-12-26)"에 있다: 뿌리는 리뷰의 장부와 registry를 ADR-036 적용 세부 5대로 지키지 않은 것이다. 보고서들은 저장소에 없다(조정 agent의 작업 directory에 있다): 전문을 읽고 옮겼다. 따옴표 안의 영어 문장은 보고서의 글 그대로다(굵게 적는 표시만 뺐다).

**1. Codex CLI의 `14d4b8a` 리뷰 — 기록에 없던 회차.** 위 "commit 범위마다의 리뷰 기록"과 task의 `delivery.review`의 (나)는 조정 agent(Claude Code)가 쓴 commit을 다른 공급자가 읽은 리뷰가 "아직 없다"고 적는다. 그 리뷰는 PR #57이 main에 들어가기 전에 있었다. 보고서가 조정 agent의 다른 작업 directory에 있었고 이 기록에 실리지 않았다.

보고서에서 옮긴 줄:

```
VERDICT: PASS
PR #57 · P1-004J · POL-025 / POL-026 · BL-141 / BL-182
Confirmed HEAD `14d4b8a460f289e2ac2ee81bd7a31272841b0397`. Reviewed the coordinator’s four commits `90b5ac3`, `234c3dc`, `0f0b487` and `216b5a6`.
0 high, 0 medium, 3 low. All three findings are backlog items under ADR-035. None changes the acceptance result or the requirement for explicit owner approval.
```

- 읽지 않았다고 적은 것: "I did not independently review the Codex implementation commits or the two record commits. I did not rerun PostgreSQL integration, restoration, mutation overlays, race tests, live process-group experiments or Windows execution. I did not verify GitHub CI, PR contents or external reviewer transcripts."
- 끝 줄: "Final disposition — PASS for the specified coordinator-authored range. The three low findings can be tracked under ADR-035 and ADR-036. Explicit owner approval and the separately scheduled record-range review remain outstanding."

그 low 셋은 등록되지 않은 채 PR #57이 main에 들어갔다. 지적마다 뒤의 commit이 고쳤는지, registry의 줄이 지니는지를 보았다(자리의 행 번호는 `14d4b8a`의 것이다).

| 지적 | 보고서가 적은 자리와 처분 | 뒤의 commit이 고쳤는가 | registry의 줄이 지니는가 | 지금 |
|---|---|---|---|---|
| L1 (Low) "The frequency of Ctrl-C outcomes exceeds the recorded evidence" | 자리: `docs/adr/ADR-026.md:8`, 이 파일 394·398행. 처분: "Backlog. Describe both possible results without assigning frequency unless the underlying measurements support it." | 아니다. `git diff 14d4b8a origin/main -- docs/adr/ADR-026.md`가 비어 있고 이 파일의 그 두 행도 같다 | 아니었다. BL-279의 줄 `P1-004J / 확인하지 않은 것`은 terminal의 Ctrl-C를 돌려 보지 않았다는 것을 적고, ADR이 잦기를 말한다는 것은 적지 않는다 | **등록했다(늦은 등록)**: BL-279의 줄 `P1-004J Codex CLI 리뷰(14d4b8a) / L1 (low)` |
| L2 (Low) "The exception for operator-supplied paths is stated too broadly" | 자리: `docs/adr/ADR-026.md:8`. 처분: "Backlog, together with the existing B-N6 path-display issue. Qualify the exception for diagnostics that directly interpolate the operator's path and for operating-system errors." | 아니다(같다) | 아니었다. B-N6은 BL-279의 줄 `P1-004J 2차 / reviewer B N6 (note)`이고 code가 경로 전체를 이스케이프한다는 사실을 적는다: ADR의 문장이 넓다는 것은 적지 않는다 | **등록했다(늦은 등록)**: BL-279의 줄 `P1-004J Codex CLI 리뷰(14d4b8a) / L2 (low)` |
| L3 (Low) "Repeated-signal troubleshooting assumes a repository exists" | 자리: `docs/runbooks/RECOVERY.md:183`(3단계). 처분: "Backlog. Direct repeated version-check signals toward the host Git executable and execution environment. Reserve repository-specific investigation for repository checks." | 아니다. 그 파일의 183행은 `14d4b8a`와 main이 같다(그 사이에 바뀐 것은 PR #56이 표에 더한 `cancelled` 행 하나다) | 아니었다 | **등록했다(늦은 등록)**: BL-279의 줄 `P1-004J Codex CLI 리뷰(14d4b8a) / L3 (low)` |

BL-279는 SCHEDULED 그대로이고 줄은 23 → 26이다. 그 항목에 둔 까닭은 항목의 `note`에 있다(셋 모두 그 항목이 이미 고치기로 한 ADR-026과 복구 runbook 3단계의 글이다). ADR-036 적용 세부 5는 merge 전의 등록을 요구한다: 이 등록은 그 뒤에 한 것이고 그렇게 적는다.

**2. 장부에 더한 회차.** [`review_findings.json`](review_findings.json)의 rounds는 3 → 8, findings는 34 → 46, observations는 26 → 28이 되었고 `confirmations`가 생겼다. 앞의 줄들은 바꾸지 않았다.

| 회차 | head | 누가 | 판정 | 지적과 처분 |
|---|---|---|---|---|
| 4차 | `14d4b8a` | Codex CLI(조정 agent의 commit 넷) | PASS | L1–L3(low): BL-279의 줄(위 표) |
| 5차 | `c91ee52` | Codex CLI, Claude reviewer(기록 확인. 두 PR을 한 보고서로 냈다) | PASS, PASS | Codex CLI의 low 둘(PR의 본문): 그 reviewer가 6차에서 고침을 확인했다("P1-004J — four corrections confirmed."). Claude reviewer L1(장부의 `where` 넷), L3(`delivery`의 낡은 문장): `e9249b1`이 고쳤고 그 reviewer가 6차에서 고친 것을 보았다고 적었다(닫는다는 낱말이 없어 fixed로 두었다). L2(번호만 옮긴 commit `4a8e61a`): 고칠 수 없다. BL-281의 줄로 등록했다(PR #58의 `f9a6662`와 한 줄이다). `4a8e61a`는 main의 이력에 없다(`git merge-base --is-ancestor 4a8e61a origin/main`이 1) |
| 6차 | `e9249b1` | Codex CLI, Claude reviewer(기록 확인: merge 전의 마지막 확인) | PASS, PASS | Codex CLI의 low 둘(15개와 17개, `delivery`의 여섯 칸): `a9636b8`이 고쳤고 그 reviewer가 7차에서 확인했다("I verified the earlier corrections concerning 15 versus 17 files, four retained delivery values versus six updated fields, and eight conflicted files versus three combined-diff files."). Claude reviewer L1(BL-276의 낡은 까닭): `a9636b8`이 `note`를, 이 변경이 `dependencies`와 `activation_condition`을 고쳤다. 확인 전이다. L2(여덟 파일): `a9636b8`이 고쳤다. 확인 전이다(Codex CLI가 본 것은 그 reviewer의 확인이 아니다) |
| 7차 | `47b8a6d` | PR #58의 기록 확인 리뷰(이 task의 merge 뒤의 기록 `a9636b8`이 그 PR의 branch에 있다) | FAIL, FAIL | 지적은 task P1-005C의 장부의 5차에 있다. 이 task에 닿는 것: Codex CLI M1(medium)과 Claude reviewer L1(low), 둘 다 BL-141의 닫음 |
| 8차 | main `14ac171` | Claude reviewer(새 문맥, B-M4의 확인) | "B-M4: CLOSED" | 아래 3 (2026-12-26 고침: 기술적 증거다. 닫음은 10차다: 아래 "B-M4의 닫음: 낸 reviewer(Codex CLI)의 처분 (2026-12-26)") |

**3. B-M4의 확인.** PR #58의 `47b8a6d`의 리뷰에서 Codex CLI가 이 task의 닫음을 medium으로 냈다(M1): BL-141의 출처인 B-M4를 낸 reviewer의 확인 없이 닫혔다. 조정 agent가 그 확인을 새 문맥의 reviewer에게 맡겼다. (2026-12-26 고침: 이 확인은 기술적 증거이고 B-M4의 닫음이 아니다. PR #58의 `e90486c`의 재확인에서 두 reviewer가 그렇게 냈다. 닫음은 그 뒤 B-M4를 낸 reviewer의 자리에서 Codex CLI가 냈다(main `14ac171`, "B-M4: CLOSED"): 아래 "B-M4의 닫음: 낸 reviewer(Codex CLI)의 처분 (2026-12-26)".)

| 물음 | 답 |
|---|---|
| B-M4를 낸 것은 누구인가 | Codex CLI. task P1-004C의 리뷰(Codex 6차, Part B)의 medium이다. ADR-026 한계 25, registry의 BL-141 |
| 그 수정을 구현한 것은 누구인가 | Codex CLI(이 task. PR #57) |
| 확인한 것은 누구인가 | 새 문맥의 Claude reviewer. 보고서가 자기를 이렇게 적는다: "Reviewer: Claude (fresh context, other provider than the finding's reviewer and the fix's implementer)". **B-M4를 낸 reviewer가 아니다.** 구현한 공급자는 자기 변경을 리뷰하지 않으므로(ADR-027) 다른 공급자가 했다 |
| 어느 commit에서 | main `14ac1718d6c48ae2c7d473df9a6d0afa139021ac`(보고서: "`git rev-parse HEAD` = `14ac1718d6c48ae2c7d473df9a6d0afa139021ac`") |
| 판정 | 보고서의 첫 줄 "B-M4: CLOSED". 새 지적: "None at high or medium." |
| 까닭으로 적은 것 | 보고서의 "Reason"의 첫 항목: "The only code that reads the inventory is `backup.Database` (`internal/backup/inventory.go:93`). It now runs `SET LOCAL quote_all_identifiers = off` (`inventory.go:62`) inside the read-only REPEATABLE READ transaction, before any catalogue read." 넷째 항목: "Run against PostgreSQL 18.7: the pre-fix code refuses `create` and the `verify --role` read with the setting on; HEAD seals and verifies. A set sealed by the pre-fix code verifies unchanged with HEAD under the setting on." |
| 돌린 것 | 보고서의 "What I ran"(macOS arm64, Go 1.27.5, Docker. 저장소의 통합 test script와 같은 digest로 고정한 postgres:18.7 image를 쓰는 따로 둔 runner로 package 하나씩 돌렸다고 적었다): 1. HEAD에서 수정의 test 셋, exit 0("--- PASS: TestSetSealedBeforeQuoteSetting", "--- PASS: TestInventoryErrorFilter", "--- PASS: TestInventoryQuoteAllIdentifiers"). 2. HEAD에서 package 전체 `./internal/backup/...`, exit 0. 3. 수정 전의 inventory.go(`git show 14ac171^:internal/backup/inventory.go`)를 `-overlay`로 덮은 같은 test, exit 1("inventory_integration_test.go:119: cannot seal with quoting on the name of this role needs quotes in SQL", "--- FAIL: TestInventoryQuoteAllIdentifiers"). 4. 자기의 probe(수정 전의 package 전체를 `internal/backup/baseline`으로 덮었다), "--- PASS: TestReviewBM4"가 두 번: 수정 전의 code는 `SET quote_all_identifiers = on`인 session에서 Create와 inventory 읽기를 거부한다("The finding reproduces."), HEAD는 그 session에서 봉인하고 읽는다, 수정 전의 code가 봉인한 세트가 설정이 켜진 채 HEAD의 Verify를 통과하고 그 반대도 그렇다, 두 inventory가 같다(reflect.DeepEqual), 실패한 capture 뒤에도 연결이 idle이고 쓸 수 있으며 설정이 켜져 있다, login에 설정을 저장한 경우(ALTER ROLE … IN DATABASE … SET: ADR의 조건)와 container의 실제 pg_dump 18.7로도 수정 전의 code는 거부하고 HEAD는 봉인하고 검증한다. 5. HEAD에서 실제 CLI와 pg_dump·pg_restore로 도는 복구 연습 `TestBackupRestore`, exit 0. 6. `gh run list --commit 14ac171…`(읽기만): ci, push, completed, success. 7. checkout의 `git status --short`가 비어 있고 남은 container가 없다 (2026-12-26 고침, PR #58의 `e90486c`의 재확인의 Codex CLI N4: 보고서의 글은 "`git status --short` in the checkout is empty; no container with my label is left."다. 그 reviewer의 label을 단 container가 남지 않았다는 말이고 다른 container까지 보았다는 말이 아니다) |
| 하지 않은 것 | 보고서의 "Not checked": "The full `make test-integration` (only `internal/backup` whole, plus `TestBackupRestore` of `internal/configrepo`)." "The `controlplane` binary itself under the setting on. The setting-on runs call `backup.Create`, `backup.Database` and `backup.Verify`, which are the functions the CLI calls; the CLI ran only at default settings in the drill." "Restoring an archive dumped under the setting on and comparing the restored database." "The setting turned on in `postgresql.conf` or by `ALTER SYSTEM` (same session GUC as what I tested, but not run)." "The superuser `postgres` was both login and role, as in the repository's test; a separate NOLOGIN backup role with a member login was not run with the setting on." "Linux beyond the CI result; Windows." "The other session settings of the same kind (`standard_conforming_strings`: BL-279) are outside B-M4." "The registry fields of BL-141 (status, `verification_evidence`) are not mine to change, and I did not." 읽기만 한 것으로 적은 것 가운데: Codex의 그 보고서의 원문은 저장소에 그 행과 한계 25 밖에 없다, 어느 PostgreSQL 함수가 그 설정을 따르는지는 오늘의 문서가 아니라 자기의 지식이다, `TestSetSealedBeforeQuoteSetting`의 manifest는 줄인 fixture이고 그 byte가 어디서 왔는지 증명할 수 없다(실제의 대조는 자기의 P6과 P7이다) |
| 관찰 | 하나(low, backlog). 새 것이 아니라고 적었다: "already registered as BL-279 (not new)". inventory의 줄을 수정 전의 code에 대어 쥐는 남는 test가 없다는 것이고 BL-279의 줄 `P1-004J 1차 / reviewer A L5 (c) (관찰, 결함 아님)`와 `P1-004J 1차 / reviewer B L6의 남는 test (low)`가 지닌다 |

**이 확인이 닫는 규칙을 채우는가.** 이 기록은 판정하지 않는다. 규칙의 글은 "결함을 낸 reviewer가 닫는다"이고(ADR-035 결정 5와 적용 세부 4, ADR-036 적용 세부 5) 확인한 것은 낸 reviewer가 아니라 수정을 본 다른 공급자의 reviewer다. 낸 reviewer(Codex CLI)가 곧 그 수정의 구현자여서 그렇게 했다: 조정 agent의 결정이고 O1의 확인(BL-276)과 같은 방식이다. **PR #58의 기록을 다시 보는 두 reviewer가 이것이 규칙을 채우는지를 판정한다.** 채우지 않는다고 나오면 이 task를 IN_REVIEW로, BL-141과 BL-182를 READY로 되돌리고 수와 기록을 되돌린다(PR #57의 merge, 승인, CI의 사실은 남긴다). (2026-12-26 고침: 판정이 났다. 두 reviewer 모두 채우지 않는다고 냈다. Codex CLI: "The confirmation does not satisfy the written closure rule." Claude reviewer: "No, not as written." 둘 다 이 확인이 기술적 증거로는 충분하다고 적었다. 되돌리지는 않았다: 그 뒤 Codex CLI가 B-M4를 낸 reviewer의 자리에서 닫았다. 아래 "B-M4의 닫음: 낸 reviewer(Codex CLI)의 처분 (2026-12-26)".)

**그대로 둔 것.** task P1-004J는 DONE, BL-141과 BL-182는 VERIFIED_DONE이다. BL-141의 `verification_evidence`와 `note`에 이 확인을 옮겼다(앞의 글 "Codex CLI가 reviewer로서 이 수정을 닫는다고 적은 보고서는 없다"는 그대로 참이다: 확인한 것은 Codex CLI가 아니다) (2026-12-26 고침: 이제 그 보고서가 있다. 아래 "B-M4의 닫음: 낸 reviewer(Codex CLI)의 처분 (2026-12-26)"). 이 directory의 [`registry_rules_check.txt`](registry_rules_check.txt)와 [`conservation_check.txt`](conservation_check.txt)는 PR #57의 마지막 commit 때의 출력 그대로다: 이 변경의 tree의 출력은 [`../P1-005C/`](../P1-005C/registry_rules_check.txt)에 있다. 바꾼 파일과 돌린 검사는 [P1-005C의 증거](../P1-005C/README.md)의 "기록 확인 리뷰(47b8a6d)의 지적을 고침 (2026-12-26)"에 있다(같은 commit이다).

### B-M4의 닫음: 낸 reviewer(Codex CLI)의 처분 (2026-12-26)

PR #58의 branch에서 적었다(이 task의 PR #57은 main에 들어가 있다). 기록을 쓴 agent의 일이고 독립 리뷰는 따로 받는다. 보고서는 저장소에 없고 조정 agent의 작업 directory에 있다: 전문을 읽고 옮겼다. 따옴표 안의 영어 문장은 보고서의 글 그대로다.

**왜.** PR #58의 `e90486c`의 재확인에서 두 reviewer가 위 "3. B-M4의 확인"의 확인이 닫는 규칙을 채우지 않는다고 냈다(Codex CLI: M1 "NOT CLOSED". Claude reviewer: M-A, medium). 낸 reviewer가 아닌 reviewer의 "CLOSED"는 그 reviewer의 기술적 결론이고 닫는 권한은 넘어가지 않는다. 둘 다 무엇이 닫는지를 같게 적었다: Codex CLI reviewer가 main `14ac171`의 고친 diff를 다시 보고 제 처분을 낸다. 조정 agent가 그것을 청했다.

**1. 처분.** 장부의 `closings`와 같은 글이다.

| | |
|---|---|
| 지적 | B-M4(medium). task P1-004C의 독립 리뷰(Codex). 이 장부의 회차에서 낸 지적이 아니다. 보고서가 적는 앞의 경위: "5b, lines 83–100 raise the inventory quoting defect and require transaction-scoped normalization and regression coverage." "6a, line 66, and 6b, line 97 accept the documented limitation for P1-004C because it fails closed, describes recovery, and retains follow-up work. That acceptance did not establish an implementation fix." |
| 닫은 쪽 | Codex CLI, B-M4를 낸 reviewer의 자리에서 |
| 어느 commit | main 14ac1718d6c48ae2c7d473df9a6d0afa139021ac(보고서: "Reviewed commit — `14ac1718d6c48ae2c7d473df9a6d0afa139021ac`", "Confirmed `HEAD` and `origin/main` are identical.") |
| 판정 | 보고서의 첫 줄 "B-M4: CLOSED". 끝 줄: "Scoped verdict — PASS. B-M4 closed. Two earlier records lows remain unconfirmed on main." |
| 그 reviewer의 글 | "Closure rationale. The corrected diff resolves the original medium defect without changing the sealed contract. I am closing the finding in the originating reviewer role under ADR-018 decision 3, ADR-035 decision 5 and application detail 4, and ADR-036 application detail 5. ADR-027's cross-provider requirement remains applicable to the implementation's independent review. This disposition does not substitute for that review." |
| 읽고 판정한 것 | 보고서의 "Corrected implementation"의 표(읽고 판정한 것): inventory를 읽는 모든 길이 인용을 끈다("PASS. `cmd/controlplane/backup.go:201,229` and the restore drill use the shared `backup.Database` implementation."), transaction의 범위("PASS."), catalogue의 호환("PASS. `catalog.sql` has identical Git blob `80c3de828542c15a44f5b3fc50091a0ea55af52f` before and after the fix. The setting is the only change in `inventory.go`."), 봉인의 형식("PASS. Format remains 3."), 회귀 test의 민감도("PASS by reading only.": 수정이 없으면 그 test가 실패한다는 것은 읽어서 판정했고 돌린 것이 아니다) |
| 돌린 것 | 보고서의 "Executed verification"의 표: `git diff --check 14ac171^ 14ac171` PASS, 바뀐 Go 파일 넷의 `gofmt -l` PASS, `go test -mod=readonly -count=1 ./internal/backup` PASS, 같은 package의 `-race` PASS, `go test -mod=readonly -count=1 -run '^TestBackup' ./cmd/controlplane` PASS(test 넷), integration tag의 compile과 인용된 role·옛 manifest·오류 걸러내기의 test PASS, `go vet -mod=readonly -tags integration ./internal/backup ./cmd/controlplane` PASS, 자기의 호환 test PASS("Independent parent-writer / HEAD-reader compatibility test": 저장소 밖의 Go overlay로 부모의 구현이 fixture를 봉인하고 HEAD가 파일 검증, inventory 대조, role 목록을 했다. "PostgreSQL was simulated in that fixture.") |
| 돌리지 못한 것 | 보고서: Control Plane의 단위 test 전체는 "Sandbox-blocked listener tests. Remaining tests passed with four listener tests excluded." `scripts/test-integration.sh`(inventory의 test만 골라서)는 "BLOCKED — Docker socket permission denied". "I did not execute live PostgreSQL inventory capture, the pre-fix PostgreSQL mutation, or the restore drill." "I did not inspect #58's branch contents, rerun CI or establish full merge readiness." |
| 실제 PostgreSQL에 댄 실행 | 위 "3. B-M4의 확인"의 새 문맥의 Claude reviewer가 돌렸다(수정 전의 code의 거부, 수정 전의 code가 봉인한 세트의 검증, 복구 연습). 그 확인은 기술적 증거이고(그 reviewer의 보고서) 닫음이 아니다 |
| 기록 작성 agent가 확인하지 못한 것 | 이 처분을 낸 것이 task P1-004C의 리뷰를 한 바로 그 session인지, task P1-004J의 수정을 구현한 session과 다른지는 기록 작성 agent가 확인하지 못했다. 조정 agent가 맡긴 방식이고, 보고서는 낸 reviewer의 자리에서 닫는다고 적으며 구현의 독립 리뷰를 대신하지 않는다고 적는다(구현의 독립 리뷰는 이 장부의 1–3차다: 두 Claude reviewer) |

**2. 같은 보고의 둘째 부분: 그 reviewer가 앞의 기록 확인 리뷰 둘에서 낸 low 넷의 공식 처분.** e90486c의 기록은 그 넷을 `closed_by_reviewer`로 적었고 재확인의 Codex CLI가 그것을 medium으로 냈다(N1: 근거가 고침의 확인이었고 그 보고서는 "Formal closure remains with the reviewers who raised the findings."라고 스스로 적는다). 넷을 공식 처분으로 다시 적었다.

| 장부의 지적 | 공식 처분 | 장부의 지금 |
|---|---|---|
| 5차 `low 1 (PR의 리뷰 표)` | "CLOSED" | `closed_by_reviewer`, 10차 |
| 5차 `low 2 (두 PR의 본문)` | "CLOSED" | `closed_by_reviewer`, 10차 |
| 6차 `low 1 (HANDOFF의 15개)` | "NOT CLOSED": "Main still lacks the qualification. Any correction confined to #58 cannot be confirmed here." | `fixed`. 고침은 PR #58의 branch에 있다(기록 commit `a9636b8`). 그 reviewer의 확인을 기다린다 |
| 6차 `low 2 (delivery의 여섯 칸)` | "NOT CLOSED": "Main retains the inaccurate sentence. Any correction confined to #58 cannot be confirmed here." | `fixed`. 고침은 PR #58의 branch에 있다(기록 commit `a9636b8`). 그 reviewer의 확인을 기다린다 |

**3. 장부.** 9차(PR #58의 `e90486c`의 재확인: 지적은 task P1-005C의 장부의 6차에 있다)와 10차(이 처분 보고)를 더했다. `closings`가 생겼다(하나). 8차의 `range`와 `confirmations`에 날짜를 단 글을 더했다: 그 확인은 기술적 증거다. findings는 46 그대로이고 그 넷의 처분만 바뀌었다(앞의 인용은 `round_6`, `round_7`에 남겼다).

**그대로 둔 것.** task P1-004J는 DONE, BL-141과 BL-182는 VERIFIED_DONE이다: 되돌리지 않았다. PR #57의 merge, 승인, CI의 사실은 그대로다. 그 reviewer가 적은 대로 main의 이 장부는 1–3차만 지닌다("Main contains only rounds 1–3."): 4차–10차는 PR #58이 main에 들어가면 함께 간다. 바꾼 파일과 돌린 검사는 [P1-005C의 증거](../P1-005C/README.md)의 "재확인(e90486c)의 지적을 고침과 B-M4의 닫음 (2026-12-26)"에 있다(같은 commit이다).

**덧붙임 (2026-12-26, PR #58의 `cfc2512`의 재확인 뒤. PR #58의 branch에서 적었다).** 두 reviewer가 위의 닫음을 다시 보았고 둘 다 닫는 규칙을 채운다고 냈다. Codex CLI: "I accept the recorded originating-reviewer disposition." "BL-141 and BL-182 may remain VERIFIED_DONE. P1-004J may remain DONE." Claude reviewer: "M-A: does the Codex CLI disposition meet the closing rule?"에 "Yes." 위 표의 "기록 작성 agent가 확인하지 못한 것"(그 처분을 낸 session)은 그대로 남는 한계다: Claude reviewer는 저장소로는 세울 수 없고 규칙이 묻는 것이 아니라고 적었고("This is not a defect."), Codex CLI는 확인하지 않았다고 적었다. 위 "2"의 표에서 확인을 기다리던 둘(6차의 `low 1 (HANDOFF의 15개)`, `low 2 (delivery의 여섯 칸)`)은 Codex CLI가 PR #58의 `cfc2512`에서 그 두 자리를 보고 닫았다: "I now formally close the remaining two lows on `cfc2512`." 장부에 11차를 더했고 그 둘은 `closed_by_reviewer`(11차)다. 두 reviewer가 low로 낸 것(앞의 처분의 칸이 덮였다)을 고쳤다: 처분이 바뀐 넷은 앞의 처분을 통째로 `disposition.earlier`에 지닌다. 바꾼 파일과 돌린 검사는 [P1-005C의 증거](../P1-005C/README.md)의 "재확인(cfc2512)의 지적을 고침 (2026-12-26)"에 있다(같은 commit이다).
