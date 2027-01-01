# P1-003J 증거

- Task: P1-003J 설정 동기화의 데이터 보호(BL-069, BL-070, ADR-034 한계 2) · 날짜 2026-12-24 · 결정: [ADR-037](../../../docs/adr/ADR-037.md)
- 환경: macOS arm64(APFS), Go 1.27.5(`mise exec --`). Linux·Windows·FreeBSD는 `GOOS`를 바꾼 `go vet`만 했다(Linux의 package test는 CI가 돈다). 실제 두 Mac의 측정은 리뷰 1차 앞의 `5ec6230`으로 사전 측정만 있다(아래, gate 증거 아님).
- 구현한 agent(Claude Code)가 한 검증이다: **독립 검증이 아니다.**
- 이 문서와 출력에는 host 이름, IP, 계정 이름, 홈 directory 경로가 없다.

## 범위

| | 무엇 | commit | 상태 |
|---|---|---|---|
| A | Worker가 놓는 순간의 저장(BL-069; ADR-015 한계 8, ADR-016 한계 19) | `832e1d4` | 구현 |
| B | 게시하는 사이의 되돌림(BL-070; ADR-034 한계 14) | `25f5b62` | 구현 |
| A(이어서) | link 오류의 구분과 경고, 잡아 둔 link의 정리 | `0598578`, `dac6f1a` | 구현 |
| C | 쓰다 쉰 내용의 게시(ADR-034 한계 2, BL-189) | 이 기록과 같은 PR의 C commit(git log) | 구현. 소유자 지시 26 §2가 12초 방식을 승인했다 |

## 리뷰 2차(`0cc14e8`) 뒤: 리뷰마다 놓기·복구의 결함이 비슷한 수만큼 나온 까닭

리뷰 1차(`1f49f26`)는 놓기·복구에서 high 다섯(H1–H5)을, 리뷰 2차(`0cc14e8`)는 그것을 고친 code에서 다시 high 일곱(H1–H5가 바뀐 꼴로, 새 H8·H9)을 찾았다. 2차의 결함을 code에 대어 보면 원인은 하나다. **Worker가 "이 객체는 내 것이다", "이 작업은 일어났다"를 증거가 아닌 것에서 추론했다.** 추론의 근거는 셋이었다.

1. **경로 이름.** `commitOne`은 staged 파일을 handle로 열어 내용을 확인한 뒤 **이름**(`.aeos-tmp/<i>`)으로 맞바꿨다. 그 사이 그 이름이 다른 객체를 가리키면 확인하지 않은 객체가 놓인다(H5). `undoOne`은 `held-<i>`나 `<i>`라는 이름에 무엇이 있으면 "그 자리에서 꺼낸 것"으로 보고, 그 자리가 비었으면 되돌려 놓았다. 그래서 사용자가 맞바꾼 직후 지운 파일이 되살아났다(H3). `own()`은 배타적 생성이 성공하기 **전에** 그 이름을 Worker의 것으로 적었다. 그래서 그 이름을 먼저 차지한 남의 파일이 치울 때 지워졌다(H9). staging에 쓰고 재는 길은 이름으로 `os.Root`를 거쳤다. 그래서 staging directory가 link로 바뀌면 다른 directory에 썼다(H4).
2. **적용 전체에서 아는 digest(`knownOf`).** 치우기(`clean`)는 staging의 파일이 그 적용의 **어느 경로든** 앞이나 뒤의 내용과 같으면 버려도 되는 것으로 보았다. 그래서 다른 경로의 revision 내용과 우연히 같은 사용자의 저장이 지워졌다(H2 셋째 줄). 실패한 되돌리기 뒤에도 치웠으므로 그 자리에서 꺼낸 파일, 곧 되돌릴 증거가 지워졌다(H1).
3. **journal의 계획.** 복구는 journal에 적힌 계획 전체를 되돌렸다. 그 경로의 내용이 계획의 `After`와 같으면 Worker가 놓은 것으로 보았다. 그래서 맞바꾸기 전에 사용자가 같은 내용으로 저장한 파일을 되돌려 덮어썼다(H8). 지우기를 실제로 했는지(`taken`)는 메모리에만 있었다. 다시 시작한 Worker에게 "되돌리지 못한 지움"과 "하지 않은 지움"은 같아 보였고, 앞의 것은 사용자의 지움으로 게시되었다(H1).

지우거나 되돌리는 작업은 모두 그 증명이 필요하다. 그런데 위 세 추론은 각각 어느 순간에 틀린다. 리뷰 1차를 고칠 때 Worker는 재현된 순간마다 그 자리를 막았다. 그때 새 추론을 하나씩 더했다: `taken`, `mine`, `knownOf`로 치우기, 한 번만 하는 바로잡는 맞바꾸기. 그 추론이 다음 회차에서 다른 순간에 틀렸다. test도 보고된 순서 하나씩만 재현했다. 단계의 경계 × 밖의 행동 전체를 훑는 test가 없었으므로 reviewer가 그 공간을 대신 훑었다. 총괄 agent의 읽기는 code와 맞다. 더할 것이 둘이다. (가) "`After`와 같으면 Worker가 놓은 것"이라는 추론은 복구만이 아니라 적용 중 실패한 뒤의 되돌리기(`undoOne`의 `now == c.After`)에도 있었다. (나) B의 H6도 같은 종류다. directory의 표식 `.aeos-dir`을 잃은 것(`rebind`)이나 같은 commit의 나중 요청이 거절된 것을 "그 제안은 게시되지 않았다"의 증거로 썼다.

결함마다의 종류 (리뷰 2차의 판정과 심각도는 reviewer의 것 그대로다):

| 결함 | 종류 | 무엇에서 |
|---|---|---|
| Codex H1 | 구조 | 지움을 했다는 사실(`taken`)이 메모리에만 있고, 실패한 되돌리기 뒤에도 적용 전체의 digest로 staging을 치운다 |
| Codex H2 | 구조, test 공백 | 놓은 뒤 같은 handle로 다시 읽은 것을 staging의 손상으로 본다(이름과 handle의 추론). 적용 전체의 digest로 치운다. 바로잡는 맞바꾸기는 한 번이다. 셋째 저장과 놓은 뒤 연 handle을 보는 test가 없었다 |
| Codex H3, Claude N5 | 고침이 만든 회귀 | 1차 H3을 고칠 때 넣은 "그 자리가 비었으면 꺼낸 것을 되돌린다". 그 자리가 빈 까닭이 사용자의 지움일 수 있다 |
| Codex H4 | 구조, test 공백 | handle 규율을 목적지에만 적용했고 staging은 이름으로 다뤘다 |
| Codex H5, Claude N3 | 구조, 요구사항 충돌 | handle로 확인하고 이름으로 맞바꾼다. 맞바꾼 뒤의 불일치를 사용자의 저장과 가를 수 없다는 명세 충돌은 소유자 결정 28로 정했다 |
| Codex H6 | 요구사항을 잘못 읽음 | 표식을 잃은 것과 나중 요청의 거절을 "게시되지 않음"의 증거로 썼다 |
| Codex H8 | 구조 | 복구가 계획을 다시 돌리고, `After`와 같음을 놓은 증거로 쓴다 |
| Codex H9 | 고침이 만든 회귀 | 1차를 고칠 때 넣은 `mine`을 생성이 성공하기 전에 적는다 |
| Codex M1 | 구조(1차 고침이 덜 됨) | `whole`을 경로 이름에 매달아 다음 쓰기의 나이로 옮긴다 |
| Codex M2 | 고침이 만든 회귀 | 1차 M2를 고칠 때 넣은 경로마다의 기한이 함께 찾은 지움과 만들기를 가른다 |
| Codex M3, Claude N1 | 고침이 만든 회귀 | 2회차에 넣은 답을 받지 못한 제안의 한도에 빠져나갈 길이 없다 |
| Codex M5 | 고침이 만든 회귀 | 1차를 고칠 때 넣은 `setAside`의 끝없는 재시도 |
| Codex M6 | 규칙을 덜 적용함, test 공백 | 경고를 `placeOver`의 길에만 달았다 |
| Codex L1, Claude N7 | test 공백(platform) | identity가 없는 OS를 흉내 낸 test가 없다 |
| Codex L2, Claude N4 | 기록 | 고친 규칙을 모든 곳에 옮겨 적지 않았다 |
| Codex L3 | 구조(build 경계) | `dirfd_unix.go`가 `unix.Linkat`이 없는 unix에도 build된다 |
| Claude N2 | 기록과 code가 다름 | 남긴 파일의 이름이 runbook과 다르다 |
| Claude N6 | test 공백 | 고친 것을 빼도 실패하는 test가 없다 |
| Claude N8 | 비용 | 조상을 찾는 fetch |

**그래서 정한 것** (총괄 agent의 결정, ADR-015의 전부 아니면 전무와 되돌리기는 그대로다). 추론을 없애고 증거만 쓴다. 놓기 하나와 경로마다의 판단 하나를 적용·되돌리기·복구가 함께 쓴다. 복구는 계획을 다시 돌리지 않고 그 자리에 있는 것으로 경로마다 다시 판단한다. 내용의 판단은 그 경로의 앞 revision 내용과 받을 내용만 본다. Worker가 지우는 것은 둘뿐이다. 하나는 배타적으로 만든 뒤 file identity로 아는 객체이고 내용이 Worker가 쓴 그대로인 것이다. 다른 하나는 내용이 그 경로의 앞이나 받을 내용과 같은 것이다. Worker가 그 경로에서 꺼낸 것과 놓은 것은 다시 바뀔 수 있게 되기 전에 identity와 함께 journal에 쓴다. 이것을 한 번에 검증하려고, 단계의 경계 × 밖의 행동 × 작업의 종류 × scope를 훑고 결과가 아니라 불변식을 보는 test를 리뷰 전에 돌린다(결정 A, 검증).

### 리뷰 3차(`b5593be`)와 CI 뒤에 더한 원인 (2026-12-24, 고치기 전)

리뷰 3차는 둘 다 FAIL이었고, `b5593be`의 CI는 "linux amd64 (integration)"에서 `TestPlacementInterleavings`가 15780칸 가운데 3칸 실패했다(나머지 job 넷은 통과). 총괄 agent가 짚은 후보 여섯을 이 branch에서 실제로 한 것에 대어 보았다. 여섯 모두 맞다.

| 후보 | 맞는가 | 근거 (`b5593be`) |
|---|---|---|
| (가) matrix의 판정이 명세보다 약하다 | 맞다 | `matrix_test.go` 473행 `case res.applied, conflicting:` — 그 경로가 충돌이면 그 자리에 무엇이 있든 통과한다. 421–430행의 "잃지 않았다"는 scope 안 **어디든**(`.aeos-kept` 포함) 그 내용이 있으면 통과다: 사용자의 저장이 `.aeos-kept`에만 있어도 통과한다(Claude R3-M1, Codex H2a). matrix는 `placer`만 부르고 `Syncer`·장부·게시를 지나지 않는다. `user` 차원은 486–488행에서 쓰이지 않는 `ledger` 값 하나를 바꿀 뿐이라 15780칸은 다른 7890칸을 두 번 돈 것이다. "기록과 journal이 맞다"(490–501행)는 `pl.conflicts()`와 그것을 만든 바로 그 journal의 수를 비교한다: 늘 같다 |
| (나) 결정 28을 소유자의 결정보다 넓혔다 | 맞다 | ADR-037 A 2가 "맞바꿔 staging에 나온 것이 그 자리에 있던 그 객체가 아니면(`From`과 다르다)"를 결정 28에 넣었고, code도 그렇다(`placement.go` 520–536행 `exchange`, 846–851행 `takeOut`, 1061–1073행 `settle`, 되돌리기의 `unplace`). 그 경우 그 자리에는 Worker가 검증한 그 객체가 있고, 나온 것이 사용자의 새 저장이다. A 1·A 4는 그 저장을 되돌려 놓는다고 적었으면서 code는 그것을 `.aeos-kept`에만 남겼다: 소유자가 결정 28에서 고르지 **않은** 답 B의 결과("그 순간의 사용자 저장은 제자리가 아니라 보관 폴더에 남습니다") 그대로다 |
| (다) 복구가 없음에서 실행을 추론하고, 오래 가는 표시가 journal을 지운 뒤에 쓰인다 | 맞다 | `settle`(1046–1048행)은 지움(`moveTake`)의 staging 이름에 아무것도 없으면 "옮기지 않았다"로 본다. 그 경로도 비었으면 그 추론은 틀릴 수 있다(Codex H1). `change`의 `fail`은 `removeJournal`(2083행)을 먼저 하고, 충돌을 장부에 쓰는 `hold`는 그 뒤 `apply`에서 한다(1868행): 그 사이에 멈추면 표시가 없다(Claude R3-L1). `recover`의 "끝난 적용"·`put` 갈래(2290–2303행)와 `manage.go`의 `Resolve`는 `p.conflicts()`를 장부에 옮기지 않는다(Codex H5b). 충돌은 보통 충돌(`Conflicts`)로 적혀, 보통 충돌을 푸는 같음의 규칙(앞 장부나 받을 revision과 같다)으로 사라진다(Codex H3) |
| (라) journal을 파일마다 여러 번 통째로 fsync해 다시 쓴다 | 맞다 | `placer.note`가 부를 때마다 `journal.save` → `keyfile.Replace`(파일 전체를 새로 쓰고 fsync, directory fsync). 바꾸는 파일 하나에 `make`(Staged), `moving`, `From`, 옮긴 뒤, `Placed`로 네다섯 번이고, 매번 모든 경로의 `Changes`와 `Steps`를 담는다: 파일 수의 제곱으로 는다(Codex N5: 1,500개에 받는 쪽만 32초, Claude R3-L2: 2,000개 69.2초/141.1초, `0cc14e8`에서 16.1초/17.9초) |
| (마) 시간 분석이 process마다 `Syncer` 하나를 가정했다 | 맞다 | 관찰의 나이(`observed`, `arrived`)가 `Syncer`의 메모리에 있다. 연결이 바뀌면 `internal/worker`가 `Syncer`를 새로 만든다(Codex N4: 30.349초, Claude R3-L8). ADR-037 C의 표는 이것을 말하지 않는다 |
| (바) macOS에서 검증을 멈췄다 | 맞다 | matrix는 push 전에 macOS(APFS)에서만 돌렸다(위 표의 다섯 실행 모두). Linux의 package test는 CI에 맡겼다 |

**CI의 Linux 실패의 원인: inode 번호의 재사용.** 실패한 세 칸은 모두 지우기다: `remove/fails=false/user=false/5 held d/a.md/staged replaced by a link, then staged replaced by rename`("evil 1"), `…/user=true/4 rename d/a.md/save by rename, then staged replaced by rename`("evil 2"), `…/user=true/5 held …`(첫째와 같은 칸, 둘째 번). 엔진의 판단은 "staging 이름에 있는 것의 identity(device·inode)가 journal에 적은 것과 같으면 그것이 Worker가 꺼낸 그 파일이다"였다(`takeOut` 846행 `out.ID != moved.ID`, `untake`, `unplace`, `clean`의 `mine`). 그런데 그 파일을 쥐고 있지 않으면, 그 파일이 지워진 뒤 file system이 그 번호를 다음 새 객체에 줄 수 있다. 첫째 칸에서: `held-0`(꺼낸 `prev`)을 지우고 그 자리에 symlink를 만들면 Linux(ext4)는 방금 풀린 inode 번호를 그 symlink에 준다. 그래서 `out.ID == moved.ID`가 되어 symlink를 "꺼낸 파일"로 보고, 내용이 `Before`가 아니므로 "그 사이의 저장"으로 되돌려 놓으려(`putBack`) 한다. 그 journal 쓰기의 경계에서 `held-0`이 "evil 1"로 바뀌고, `into`는 옮기기 전에 그 이름의 객체를 다시 확인하지 않으므로 "evil 1"이 그 자리에 놓이고 충돌도 없다. 둘째 칸에서는 rename 저장이 `prev`의 번호를 풀고, 뒤의 "evil" 파일이 그 번호를 받는다. APFS는 객체 번호를 다시 쓰지 않으므로 macOS에서는 이 칸들이 통과했다.

- 증거 1 (원인을 그대로 만들어 봄): `b5593be`의 사본에서, 밖의 행동이 객체를 풀면 그 번호를 쌓아 두고 다음에 만드는 객체에 주는 seam(`idOf`·`identityOf`가 보는 표, 제품 code가 아니다)을 넣고 그 세 칸만 돌렸다. CI의 세 줄과 같은 실패가 같은 문장으로 나왔다(scratch의 `p003j/r4/reuse/evidence_with_reuse.out`). seam 없이 macOS에서는 세 칸 모두 통과한다(리뷰 2차 수정의 matrix 실행).
- 증거 2 (이 Mac의 file system): 파일을 만들고 지운 뒤 곧 symlink를 만들기를 1000번 했을 때 풀린 번호를 받은 것은 0번(scratch의 `p003j/r4/probe/apfs.out`). Linux에서 같은 것을 재지는 못했다: 이 저장소의 script가 쓰는 Go image가 이 Mac에 없고, image를 받지 않는다는 제약이 있다. Linux의 matrix는 CI가 돈다.
- 그래서 결함은 test의 것이 아니라 제품의 것이다. identity를 비교하는 모든 곳(staging의 꺼낸 것, 되돌릴 것, 치울 것, 복구)이 같은 가정에 기댄다. 그 객체를 열어 쥔 동안의 identity 비교만 재사용으로 속지 않는다. 쥐지 않은 동안(멈춘 뒤)은 identity와 내용을 함께 보아야 하고, 그래도 같은 내용의 다른 객체일 수 있으므로 그때 하는 일은 그 경우에도 잃는 것이 없어야 한다.

**그 밖에 이 회차에 드러난 것.** "리뷰가 찾은 그 밖의 유실 경로는 … code로 닫았다"(ADR-037 머리말)는 보이지 않은 주장이었다: matrix의 판정이 (가)처럼 약해서 그 문장을 뒷받침하지 못했다. 그리고 2차에서 "추론을 없애고 증거만 쓴다"고 정했으면서 identity를 쥐지 않은 채 비교한 것, 없음을 "하지 않았다"로 읽은 것, 나온 것이 다르면 결정 28로 보낸 것은 모두 같은 종류의 추론이 남은 것이다.

### 리뷰 4차(`d02c806`) 뒤에 더한 원인 (2026-12-25, 고치기 전)

리뷰 4차는 `d02c806`을 보았고 둘 다 FAIL이다. 판정과 심각도는 reviewer의 것 그대로다: Codex CLI는 high 열(R4-H1 … R4-H10), medium 열(R4-M1 … R4-M10)과 "Durability"의 medium 하나, low 몇. 새 문맥 Claude는 medium 둘(R4-M1 = Codex R4-H5의 핵심, R4-M2 = Codex R4-M1), low 여섯(R4-L1 … R4-L6). 같은 것을 다르게 매긴 것은 높은 쪽이 정한다. CI는 `d02c806`에서 다섯 job 모두 통과했다(`b5593be`에서 실패한 Linux integration job 포함). 이 문단은 ADR-035 결정 7의 원인 기록이고, 고친 것은 하나도 담지 않는다. 구현한 쪽의 분석이며 독립 검증이 아니다.

총괄 agent가 읽은 공통 원인 C1–C5를 `d02c806`의 code에 대어 보았다. 줄 번호는 `internal/worker/configsync/`의 그 commit 것이다.

| 원인 | 맞는가 | 근거 (`d02c806`) |
|---|---|---|
| C1. 나온 저장을 돌려 놓는 절차가 들어가는 길마다 따로 있다 | 맞다. 더 정확히는 **돌려 놓는 절차 넷과 끝내는 절차 넷**이다 | 돌려 놓기: 적용 중의 `giveWay`(`placement.go` 813–912: 옮기기 전에 적고, 나온 것을 읽고, 또 나오면 되풀이한다)·`giveBack`(1167–1208). 되돌리기의 `unplace`(1715–1792)는 제 맞바꾸기를 따로 하고, 그 자리가 놓은 것이 아니면 무엇이든 불확실로 적는다(1724–1726: `giveWay` 828–838은 같은 것을 사용자의 것으로 본다). 맞바꾸기가 없는 길의 `backHeld`(1796–1809)는 옮긴 뒤 읽지 않는다. 복구의 `settle`(1443–1467, 1500–1524)은 **불확실을 먼저 적고** 맞바꾸기를 그 자리에서 한 번 하며, 그 옮기기를 `Moving`으로 적지 않고 나온 것을 읽지 않는다: 그 직전에 멈추면 저장이 `.aeos-kept`로만 가고, 그 사이의 둘째 저장은 Worker의 파일로 적힌다(1515). `resumeGive`(1602–1605)는 Worker가 놓은 파일이 있던 자리가 비어 있으면 저장을 되살린다: `giveWay`는 같은 것을 사용자의 지움으로 본다. 끝내기: `tree.apply`의 `fail`(`sync.go` 2265–2283), `tree.recover`(2540–2585), `Syncer.put`의 `end`(2650–2659), 명령의 `desk.resolve`(`manage.go` 367–385)가 저마다 "표시 → 치우기 → journal 지우기"를 한다. 뒤의 둘은 **끝나지 않은 `Save`나 `Moving`이 있어도** journal을 지운다(Codex R4-H7). 4회차에 고친 K1–K5는 모두 `giveWay` 한 곳의 실행이었고, 4차의 R4-H3·H4·H7·H9·M3은 같은 불변식이 나머지 셋에서 깨진 것이다 |
| C2. "불확실"을 쓰는 쪽마다 따로 지킨다 | 맞다 (그 code를 쓴 것도 이 구현자다. 고치는 것은 다른 구현자의 몫이다) | `Uncertain`을 보는 곳이 제각각이다: `plan`(`apply.go` 331), `survey`(`scan.go` 329, 424), `place`(`sync.go` 2610). 답 없는 제안을 다시 보내는 길(`sync.go` 1572–1586, 1794–1805)은 보지 않는다. `ledger.uncertain()`(1540–1548)은 `Mine`이 revision의 것과 같으면 목록에서 빼는데 `plan`과 `survey`는 그 경로를 계속 뺀다. `Resolve`(`manage.go` 290–313)는 제가 쥔 lock을 다시 청하고 그 오류를 버린다 |
| C3. journal의 모든 record가 온전하고 그 머리의 것이라고 믿는다 | 맞다 | `replay`(`ledger.go` 373–394)는 깨진 줄에서 멈추고, `openLog`(316–322)는 그 뒤에 그대로 덧붙인다: 그 뒤에 쓴 record는 다시 읽히지 않는다. record에 어느 머리의 것인지가 없고, `started`(`sync.go` 2321–2325)는 머리를 쓴 뒤에 log를 비운다: 머리만 지워지고 log가 남은 뒤 그 사이에 멈추면 옛 log가 새 머리 아래에서 읽힌다(Claude R4-L3). `removeJournal`(472–481)은 두 이름을 지우고 directory를 내리지 않는다. `writeJSON`의 `keyfile.Replace` 뒤에도 directory를 내리지 않는다. `flushDirs`(`dirfd_unix.go` 438–441)는 directory를 열지 못한 까닭을 가리지 않고 넘어간다. `fromVersion1`(`placement.go` 386–389)은 읽지 못한 경로를 바뀌지 않은 경로처럼 넘어간다. `placer.undo`는 `clean`까지 하고 `mark`는 그 뒤다(ADR-037 A 2의 문장과 다르다: Claude R4-L6) |
| C4. matrix가 `tree.apply`·`tree.recover`에서 멈추고, 판정이 보지 않는 곳이 있다 | 맞다 | `matrix_test.go` 621행 `decided28 := uncertain && (m.staged \|\| res.after \|\| res.stopped)`: 멈춘 칸은 표시만 있으면 I1을 묻지 않는다. 631행 `case uncertain:`은 표시가 있으면 통과이고, **있어야 할 표시가 없는 것**은 그 자리가 기록과 다를 때만 잡힌다(사용자의 것이 제자리에 있으면 표시가 없어도 통과). 477–479행은 stop을 넣었다는 것만 적는다: `tree.move`(`dirfd_unix.go` 327)는 `rename` 경계에서 `errNoSwap`만 보고 다른 오류를 버리므로 그 경계의 stop은 아무 일도 하지 않고 칸은 통과로 세어진다. `failMid`(486행)는 둘째 변경의 `commit`에서 실패하는데 그것은 첫 파일을 놓기 **전**이다(같은 묶음의 판정이 먼저다). `m.parent`는 읽히기만 하고 어떤 행동도 켜지 않는다. `after`의 staging 행동은 건너뛴다(664행). 게시, 다시 보내기, status, `Resolve`, main의 version 1 journal은 칸에 없다 |
| C5. 오류와 기다림의 분류가 부르는 곳마다 다르다 | 내 몫은 하나이고 맞다: R4-M2 | `takeOut`(`placement.go` 1062–1068)은 옮기기가 "없다"고 하면 `t.identity(at)`로 다시 보는데, 그 함수는 **부모 directory가 없을 때도** `fs.ErrNotExist`를 돌려준다(`dirfd_unix.go` 159–161, `dirAt`의 오류 그대로): 부모가 옮겨진 것과 그 파일만 지워진 것이 같은 답이 된다. 나머지(R4-M7의 열쇠, R4-M9의 git 오류)는 다른 구현자의 파일이다 |

**4회차의 방법이 놓친 것.**

1. **실행을 고쳤고 일을 하나로 만들지 않았다.** 4회차는 판정을 세게 하고 칸을 늘려, 실패한 칸마다 그 실행이 지나는 함수를 고쳤다. 같은 일(나온 저장을 돌려 놓는다, journal을 끝낸다)을 하는 함수가 넷씩 있다는 것은 그대로 두었다. 그래서 고친 실행의 이웃(같은 일을 하는 다른 함수)은 다음 리뷰가 찾았다. 2차의 원인에 "추론을 없앤다"를, 3차에 "계약으로 판정한다"를 적었지만 "같은 일은 한 곳에서 한다"는 적지 않았다.
2. **불변식을 들어가는 길마다 묻지 않았다.** 이름한 test는 reviewer의 재현 하나에 하나였다: 그 재현이 지난 길(대개 적용 중)만 본다. "나온 저장은 제자리에 간다", "뒤의 지움은 보통 변경이다", "두 끝이 다 비면 불확실이다", "확인하지 않은 것은 표시 없이 되돌려 놓이지 않는다", "끝나지 않은 일이 있으면 journal은 남는다"를 적용·되돌리기·명령·복구에 각각 묻는 표가 없었다.
3. **판정이 "있으면 안 되는 표시"만 잡았다.** 3차의 N1(거짓 표시) 뒤에 넣은 판정은 한 방향이다. 없는 표시, 멈춘 뒤의 표시의 옳고 그름, 넣은 행동이 실제로 일어났는가는 묻지 않았다. 칸의 수(16,621)를 덮은 넓이로 읽었다: 4차의 반례는 모두 사건 셋 안에 있고, 칸이 아니라 판정과 경계가 모자랐다.
4. **journal을 파일로 시험하지 않았다.** journal의 test는 엔진이 쓴 온전한 log를 다시 읽는 것뿐이었다. 잘린 끝, 남은 옛 log, 지우는 순서의 사이는 만들어 보지 않았다.
5. **matrix의 끝을 엔진의 끝으로 두었다.** 엔진의 결과를 쓰는 쪽(게시, 다시 보내기, status, `Resolve`)은 이름한 test 몇으로만 보았고, 칸의 결과를 그 쪽에 이어 보지 않았다.

**이번에 바꾸는 방법.**

1. 돌려 놓는 절차를 하나로 한다: journal만으로 이어 할 수 있는 한 함수를 적용·되돌리기·명령·복구가 부른다. 복구가 하는 바로잡기도 그 함수의 journal 단계다. 끝내는 절차도 하나로 한다: 표시 → (끝나지 않은 `Save`·`Moving`이 없을 때만) 치우기 → journal 지우기.
2. test를 **불변식 × 들어가는 길**의 표로 쓴다(위 2의 다섯 줄 × 네 길). 빈 칸은 "돌릴 수 없다"와 그 까닭으로 적는다. 고치기 전에 `d02c806`에서 실패하는 것을 본 것과 보지 못한 것을 줄마다 가른다.
3. 판정: 칸마다 계약이 말하는 표시를 **있다/없다 둘 다** 정하고 견준다. 넣은 행동이 아무 일도 하지 않은 칸은 통과가 아니라 따로 센다. 멈춘 뒤의 표시도 계약으로 본다.
4. journal: 모든 record 경계와 record 가운데에서 자른 log, 다른 머리의 log, 지우는 두 걸음의 사이를 만들어, 읽은 뒤 덧붙인 record가 다시 읽히는지와 복구의 끝을 본다. 멈출 수 있는 자리와 그때 복구가 읽는 것을 ADR에 표로 적는다.
5. 엔진의 결과를 쓰는 쪽은 다른 구현자가 고치고, 칸의 결과에서 이어지는 게시·status·`Resolve`의 test는 이름한 test로 둔다. 두 branch를 합친 뒤에 통과해야 하는 것은 그렇게 적는다.

**이 기록이 정하지 않는 것.** 명세가 정하지 않은 넷은 소유자에게 물었고 답을 기다린다(이 회차에 어느 쪽으로도 구현하지 않는다): 맞바꾼 뒤 나온 것이 Worker가 쥐고 있던 객체가 아닌 경우(Codex R4-H1, R4-M3의 앞 절반, ADR-037 열린 질문 1·2), 마지막 치우기의 순간에 다른 프로그램이 Worker의 directory에 넣는 객체(Codex R4-H8의 마지막 걸음), 내용에 보이는 변화가 없는 시각·metadata의 변경(Codex R4-M5·R4-M6), N26·N27 밖의 시간(Worker process의 재시작, 파일 약 1,000개 이상의 revision: Codex R4-M8).

### 리뷰 5차(`a47726a`) 뒤에 더한 원인 (2026-12-25, 고치기 전)

리뷰 5차는 `a47726a`를 보았고 둘 다 FAIL이다. 판정과 심각도는 reviewer의 것 그대로다: Codex CLI는 새 high 아홉(R5-H1 … R5-H9. H3·H4·H7은 경우가 둘씩이고 H5는 셋이다), 새 medium 여섯(R5-M1 … R5-M6), low 몇, 그리고 4차의 finding마다의 처분. 새 문맥 Claude는 medium 하나(R5-M1: CI가 빨갛다), low 둘(R5-L1 = Codex R5-H2와 같은 것, R5-L2). 같은 것을 다르게 매긴 것은 높은 쪽이 정하고, finding을 닫는 것은 그것을 낸 reviewer다. CI는 `a47726a`에서 job 넷이 통과하고 `linux amd64 (integration)`이 `TestP1GateSmoke`에서 실패했다: `50e7a54`가 `config status`의 충돌 줄을 `conflict, in personal: …`로 바꿨는데 gate의 smoke test는 `conflict: theme.txt (`를 찾는다. 그 commit은 integration target을 돌리지 않고 들어갔다(이 구현자는 5회차에 `make check`를 돌리지 않았다고 적었고, integration target도 돌리지 않았다). 이 문단은 ADR-035 결정 7의 원인 기록이고, 고친 것은 하나도 담지 않는다. 구현한 쪽의 분석이며 독립 검증이 아니다.

다섯 회차가 저마다 새 high 열 안팎으로 끝났다. finding을 하나씩 고치는 동안 이 package의 제품 code는 main의 5,354줄에서 10,297줄이 되었고(`placement.go`는 3회차 1,570줄, 4회차 2,165줄, 5회차 2,427줄. test 파일을 뺀 줄 수를 commit마다 세었다), 회차마다 약 750–1,400줄이 늘었다. 그래서 이번에는 finding이 아니라 **왜 끝나지 않는가**를 새 문맥의 분석가가 따로 보았고, 아래는 그 분석을 이 구현자가 `a47726a`의 code에 대어 확인한 것이다. 줄 번호는 `internal/worker/configsync/`의 그 commit 것이다.

**열린 finding을 그것을 일으키는 사건의 종류로 세면.** 사건의 종류: 사용자가 그 경로에서 한 일(U), process가 한 번 멈춤(S), 복구 중의 또 한 번의 멈춤(S2), I/O 오류(E; 한 일이 이미 일어난 뒤에 돌아온 오류는 E-after), 다른 프로그램이 Worker의 두 directory(`.aeos-tmp`, `.aeos-kept`) 안에서 무엇을 만들거나 바꾸거나 지움(W), 상태 파일이 고쳐졌거나 뜻이 틀리거나 옛 binary가 읽음(ST), 맞바꾸기·배타적 rename·hard link가 없는 file system(FS), Worker가 다른 directory에 묶임(RB).

| 새 high (Codex 5차) | 필요한 사건 | 확인한 code |
|---|---|---|
| R5-H1 | U, 그리고 둘째 `after` 경계의 W | `give`의 `case landed`(`placement.go` 961–964)는 비운 이름에 있는 것을 뒤의 저장으로 읽는다. 같은 일을 `settle`(1634–1640)은 "아무것도 바꾸지 않는 옮기기에서는 나오는 것이 없다"로 안다 |
| R5-H2 (= Claude R5-L1) | U 또는 W, 그 다음 S, 그 다음 S2 | 표시가 `give`가 돌아온 **뒤에** 부르는 쪽 하나에서 만들어진다(`correct` 854–860). 끝난 give를 본 `settle`은 `Save`를 비우고 `Doubt`를 보지 않는다(1623–1631). `undoOne`(1702), `unfinished`(1460–1467), `tree.recover`(`sync.go` 2562)도 `Doubt`를 보지 않는다 |
| R5-H3A | E(짧게 쓰인 덧붙이기) + U + S | `fileLog.add`(`ledger.go` 380–388)는 오류를 돌려주고 잘린 byte를 남긴다. 같은 process의 되돌리기가 그 뒤에 다음 의도를 덧붙인다(`placement.go` 1850–1853) |
| R5-H3B | ST (reviewer의 말로 "synthetic mixed-log corruption") | `replay`(`ledger.go` 455–458)는 첫 record가 다른 journal의 것이면 뒤를 보지 않고 "읽은 것 없음, 오류 없음"을 돌려준다 |
| R5-H4A | E-after | `writeJSON`(`ledger.go` 508–512)은 `keyfile.Replace`가 이름을 바꾼 뒤의 directory flush 오류를 그냥 오류로 돌려주고, `tree.apply`(`sync.go` 2302–2304)는 `a.record()`의 어떤 오류든 "기록되지 않았다"로 읽어 되돌린다 |
| R5-H4B | E-after | `removeJournal`(`ledger.go` 569–575)은 머리를 지운 뒤의 flush 오류를 돌려주고, `tree.apply`는 그것을 그대로 돌려주며(2316–2317), `advance`(1863–1867)는 옛 `*l`을 쥔 채이고 `follow`(842)가 나중에 그것을 쓴다 |
| R5-H5 (경우 셋) | FS + S / E / 큰 저장 | 고치지 않는다(아래 "소유자에게 묻는 것"의 행 14). `into`의 복사(1100–1127), `copyNew`의 한도(2370–2371), `settle`의 "원본이 남아 있으면 하지 않은 것"(1666–1667) |
| R5-H6 과 이름으로 지우는 둘 | FS + W | 고치지 않는다(행 14, 행 12). `keepByLink`(2417–2426), `moveIn`(`dirfd_unix.go` 425–432), link 탐침(1149–1153) |
| R5-H7A | ST (손으로 만든 장부) | 다른 구현자의 파일. `recordOf`(`manage.go` 200–206)는 `loadLedger`가 거절하는 장부를 건너뛴다 |
| R5-H7B, R5-H8 | RB (+ U + 명령) | 다른 구현자의 파일. `manage.go` 254, 419–425 |
| R5-H9 | ST (옛 binary) | 다른 구현자의 파일. `ledgerVersion = 2`(`ledger.go` 47) |

세면 이렇다. **맞바꾸기가 있는 file system에서 사용자의 행동만으로, 또는 사용자의 행동과 한 번의 멈춤만으로 일어나는 새 high는 없다.** 아홉 가운데 일곱(R5-H1, H2, H3의 B, H5, H6, H7의 A, H9)은 소유자의 어떤 기록도 "Worker가 견뎌야 한다"고도 "범위 밖이다"고도 이름하지 않은 사건(W, ST, FS)이 있어야 한다. 답을 기다리던 high 둘(R4-H1, R4-H8의 마지막 걸음)도 W다. 나머지는 셋이 같은 기제이고(R5-H3A, H4A, H4B: 오류 뒤에 process가 기억으로 계속 간다) 둘이 낱개다(R5-H7B, R5-H8). 이 셈은 finding을 범위 밖으로 미는 근거가 아니다: 아래에서 말하듯 그 경계는 적힌 적이 없고, 정하는 것은 소유자다. 그때까지 모든 finding은 매겨진 심각도로 열려 있다.

**원인 셋.**

1. **계약에는 조건이 없는데 결함 모델이 적혀 있지 않다.** ADR-037의 I1–I5는 "적용이 어떻게 끝나든"이고 예외는 "소유자가 수용한 한계 둘과 결정 28의 경우뿐"이다. 이 글은 이 PR이 쓴 것이다. 그런 글 앞에서는 닿을 수 있는 어떤 위반이든, 무엇을 넣어 만들었든, 결함이다. 어떤 사건까지가 Worker가 견뎌야 하는 것인지는 어디에도 없다. 그래서 고칠 때마다 새 code에 새 경계가 생기고, 다음 리뷰는 그 경계에 다른 사건을 넣는다. 두 reviewer가 같은 code와 같은 기록을 읽고 갈린 곳이 정확히 여기다(아래).
2. **한 질문에 답이 둘이다.** (가) *이 옮기기가 무엇을 했는가*를 살아 있는 실행은 쥔 handle로 아홉 곳에서(`replace`, `give`, `putNew`, `takeOut`, `placeHeld`, `untake`, `unplace`, `backHeld`, `withdraw`) 가르고, 멈춘 뒤에는 `settle`이 기록된 identity와 내용으로 한 번 더 가른다. R5-H1은 `settle`에 있는 규칙이 `give`에 없는 것이고, R4-M3의 첫째 관찰은 둘이 일부러 다른 답을 내는 것이다. (나) *적용이 기록되었는가*를 살아 있는 실행은 `a.record()`가 돌려준 값으로 믿고, 멈춘 뒤에는 disk의 장부로 읽는다: R5-H4A. (다) *journal이 무엇을 말하는가*는 살아 있는 실행에서는 memory의 `Steps`와 열린 log이고, 멈춘 뒤에는 다시 읽은 파일이다: R5-H3A, R5-H4B. (라) 결정 하나(`Doubt`: 이 경로는 표시되어야 한다)가 그것이 딸린 옮기기 **뒤에** 실행된다: R5-H2. 넷 모두, 오류나 멈춤 뒤에 "disk에서 다시 정한다"가 아니라 "쥐고 있던 것으로 이어 간다"이다.
3. **맞바꾸기·배타적 rename·hard link가 없는 file system을 위한 길이 연산마다 따로 있다.** `giveHeld`, `into`와 `take`의 link·복사 갈래, `noLinks`, `copyIn`·`copyWhole`, `placeHeld`, `backHeld`, `unlinkSeen`, `keptAlone`, `asideUnswapped`, `copyNew`, `keepByLink`와 `errNoSwap` 갈래 아홉. P1의 대상(APFS, `renameat2`가 있는 Linux)에서는 돌지 않고 test의 seam으로만 돈다. 회차마다 여기서 finding이 나왔다(이번에는 R5-H5의 셋과 R5-H6). 소유자가 수용한 한계 (2)가 말하는 것("기존의 틈이 남고 경고 log를 남깁니다")보다 ADR-037 A 8이 스스로 좁힌 약속이 더 좁고, 이 길들은 그 좁은 약속을 지키려고 지은 것이다.

**4차의 수정이 더한 것 가운데 5차가 결함으로 본 것.** reviewer의 글이 자리를 말한 것과 이 구현자가 제 commit에서 확인한 것: R5-H1은 `8336f21`이 39칸을 고치며 `settle`에만 넣은 규칙이다. R5-H2의 `Doubt`, R5-H3의 journal version 4(`replay`, `fileLog`), R5-H4의 새 directory flush 오류(`writeJSON`, `removeJournal`), R5-M1의 `createLog`는 모두 `8336f21`의 것이다. R5-H6은 R4-H8을 위해 쓴 `keepByLink`·`copyWhole`이다. R5-H7·H8은 R4-H5를 위해 쓴 scope 고르기이고, Claude의 R5-M1은 `50e7a54`가 바꾼 status 줄이다. 새 finding 열여섯 가운데 일곱이 앞 회차의 수정이 쓴 code에 있다. 5회차의 원인 기록은 "같은 일은 한 곳에서 한다"를 적었고 돌려 놓는 절차와 끝은 하나로 했다. 그러나 *옮기기의 결과를 가르는 일*과 *오류 뒤에 무엇을 믿는가*는 하나로 하지 않았고, 하나씩 고친 자리마다 새 갈래를 더했다.

**두 reviewer가 갈린 곳과, 각 읽기가 기대는 것.** 같은 사건을 Codex는 high로, Claude는 low나 "소유자가 정할 일"로 매겼다: staging의 객체가 맞바꾼 직후 바뀌는 것(R4-H1 high / 4차 질문 1 low), 둘째 멈춤이 표시를 떨어뜨리는 것(R5-H2 high / R5-L1 low), downgrade가 `uncertain`을 잃는 것(R5-H9 high / "소유자의 결정, low"), git exit 128(R5-M4 medium / low), 거절된 journal의 runbook(R5-M6 medium, 안전하지 않다 / "읽기로는 옳고 안전하다"). 높게 매긴 읽기는 **reviewer에게 준 명세의 글자**에 기댄다: 조건 없는 I1–I5, 결정 27의 "다른 유실·지연 문제로 확대하지 않습니다", 결정 28이 준비 파일의 손상을 보호 쪽으로 답한 선례, 지시 19 §4. 낮게 매긴 읽기는 **소유자의 결정의 글자**에 기댄다: 결정 28은 "그 자리가 검증한 내용이 아니면"이고 나온 것이 다른 경우를 말하지 않는다, 지시 19 §2는 "정상적으로 연결된 온라인 Worker 기준"이다. 그리고 기록에 없는 논거 하나("staging에 쓸 수 있는 프로그램은 그 경로에도 쓸 수 있다")가 있는데, 이것은 악의에는 답하지만 그 directory를 건드리는 악의 없는 도구에는 답하지 않는다. 기록이 실제로 정한 것은 넷이다: 결정 28의 한 경우(보호), ADR-015 한계 7(한 directory의 두 Worker는 지원하지 않는다)과 한계 10(state directory를 고쳐 쓴 경우), 결정 27의 한계 (2). 5차의 두 보고서는 ADR-015의 한계 7과 10을 인용하지 않는다. 그 밖은 적혀 있지 않다. **어느 읽기가 옳은지는 이 기록이 정하지 않는다.** 구현한 쪽이 경계를 스스로 적는 것은 ADR-035가 금한 것("reviewer의 결함을 범위 밖으로 밀어내려고 요구사항을 고치지 않는다")이고, 정하는 길도 거기 있다("풀 수 없는 충돌은 사용자에게 묻고, 고친 글은 두 reviewer가 보는 diff에 든다").

**5회차의 방법이 놓친 것.**

1. **원인을 code에서만 찾았다.** 1–4회차의 원인 기록은 모두 "엔진의 어디가 모자란가"였다. 회차마다 일어나는 사건의 종류가 바뀌고 있다는 것(1–3회차는 그 순간의 저장과 한 번의 멈춤, 4–5회차는 한 일 뒤의 오류, 짧은 덧붙이기, 복구 중의 멈춤, Worker의 directory 안의 다른 writer)을 세지 않았다. 세었다면 4회차 뒤에 "경계가 적혀 있지 않다"가 보였을 것이다.
2. **줄 수를 보지 않았다.** 고칠 때마다 code가 늘었고 다음 finding의 절반 가까이가 그 늘어난 줄에 있었다. 줄이는 것을 목표로 둔 회차가 없었다.
3. **"하나로 한다"를 절차까지만 했다.** 돌려 놓는 절차와 끝은 하나가 되었지만, 옮기기의 결과를 가르는 곳은 열(아홉과 `settle`)이고, 오류 뒤의 실행은 memory로 이어 가며, 표시의 결정은 옮기기 뒤에 있었다.
4. **gate의 target을 돌리지 않았다.** `make check`와 `make test-integration`을 이 회차의 목록에 없다는 까닭으로 돌리지 않았고, 명령의 출력을 바꾼 commit이 그 출력을 읽는 gate test를 깼다.

**이번에 구조에서 바꾸는 것과 그 까닭.** 이 회차는 둘로 나뉜다. 지금 하는 것은 소유자가 어떻게 답하든 옳은 것뿐이다.

1. **오류가 나면 멈추고, disk가 정한다.** journal의 머리를 쓴 뒤에는 어떤 오류든(실패한 system call, 실패한 덧붙이기, 실패한 flush, `apply.changed_meanwhile` 같은 거절) 살아 있는 실행을 끝낸다: handle을 닫고, memory의 journal·step·장부를 버리고, 시작할 때와 똑같이 disk에서 장부와 journal을 다시 읽어 하나뿐인 복구를 돌린다. 적용이 기록되었는가는 disk의 장부가 말한다. 덧붙이기가 실패한 log에는 다시 덧붙이지 않는다. 까닭: 원인 2의 (나)·(다). R5-H3A, R5-H4A, R5-H4B가 같은 기제다. 실패한 적용이 복구의 길을 지나게 되므로, 드물게만 돌던 길이 늘 도는 길이 된다.
2. **옮기기의 결과를 가르는 곳을 하나로 한다(먼저 시험해 본다).** 살아 있는 자리가 의도를 적고, 옮기고, 답을 복구가 쓰는 그 함수에서 받는다. 경로마다의 상태를 명시해 그 함수만 정하게 하고, 그 함수의 표(연산 × 경로가 쥔 것 × staging의 이름이 쥔 것 → 상태)를 test와 ADR에 줄마다 견줄 수 있게 적는다. 까닭: 원인 2의 (가). 시험해서 깨끗하지 않으면 그렇게 보고하고, R5-H1은 `give`에 같은 규칙을 넣어 고친다. 소유자에게 묻는 행에 걸린 답(나온 것이 쥐고 있던 객체가 아닌 경우: 적용 중에는 사용자의 것으로 돌려 놓고, 멈춘 뒤에는 돌려 놓고 표시한다)은 **지금의 답 그대로** 두고, 그 답이 한 곳에만 있게 한다.
3. **옮기기를 건너 미뤄지는 결정을 없앤다.** 정해진 표시는 그것이 딸린 돌려 놓기보다 **먼저** durable하게 적고, 그 뒤의 멈춤이 지울 수 없게 한다(더할 수만 있다). 까닭: 원인 2의 (라), R5-H2.
4. **끝은 하나이고, 끝내기 전에 바뀐 directory를 내린다.** 되돌리기·복구의 바로잡기·보관이 바꾼 directory의 이름을 journal을 지우기 전에 flush한다. `createLog`가 잃던 두 오류를 돌려준다. 까닭: R5-M1.
5. **윗 directory는 본 때부터 옮길 때까지 같은 것이어야 한다.** 있다는 것이 아니라 같은 것임을 본다. 까닭: R5-M2.
6. **증거.** 판정은 표시를 양쪽으로 보고 표시가 아무것도 면해 주지 않는다. 판정이 거절해야 하는 **알려진 나쁜 엔진**의 목록을 두고(가르는 표의 줄을 하나씩 바꾼 것, Codex의 반례 둘, Claude의 MX1·MX7·Y1) 거절한 수를 목록의 수와 함께 보고한다. 넣은 행동이 아무 일도 하지 않는 칸은 만들지 않거나 세지 않는다. 고치는 finding마다 reviewer가 말한 대로의 재현을 먼저 두고 `a47726a`에서 실패하는 것을 본다(seam이 없어 실패할 수 없는 것은 그렇게 적는다).
7. **재는 것을 바꾼다.** 이 회차의 잣대는 제품 code가 **줄어드는가**와, 기대는 불변식마다 그것을 지키는 곳이 **한 곳**이고 그곳을 지나치면 실패하는 test가 있는가이다. `make check`와 `make test-integration`을 보고 전에 돌린다.

**소유자에게 묻는 것 (답이 오기 전에는 어느 쪽으로도 구현하지 않고, 어느 쪽도 정해진 것으로 적지 않는다).** 분석의 결함 모델 표에서 정해지지 않은 행을 총괄 agent가 한 번의 결정으로 묻는다: 한 번의 바로잡기 안에서 엔진이 따라가는 것보다 많은 저장(행 5: 지금은 64번까지 따라간다), Worker의 두 directory 안에 다른 프로그램이 쓰는 것(행 12: 앞의 Q-A와 Q-B가 이것의 두 얼굴이다. R4-H1, R4-M3의 첫째 관찰, R4-H8의 마지막 걸음, R5-H2를 어떻게 닫는가, 이름으로 지우는 나머지 곳), 맞바꾸기가 없는 file system에서 한계 (2)가 미치는 넓이(행 14: R5-H5, R5-H6), 옛 binary로의 downgrade(행 16: R5-H9), 시각만 바뀐 파일(행 21: R4-M5·M6), N26·N27 밖의 시간(행 22: R4-M8), 그리고 ADR-015 한계 10이 결정 27 뒤에도 서는지의 확인(행 13: R5-H3B, R5-H7A). 이 회차의 지금 단계에서 **고치지 않고 열어 두는 것**: R5-H5, R5-H6과 이름으로 지우는 두 곳(그 길을 하나씩 고치지도, 지우지도 않는다), R4-H1과 R4-M3의 첫째 관찰, R4-H8의 마지막 걸음, 여러 번의 바로잡기(64번의 loop). 예외 하나: 장부의 version을 올리는 것(행 16)은 두 reviewer의 글과 명세가 소유자의 답과 무관하게 요구하므로 다른 구현자가 R5-H9의 **제안된** 답으로 넣되, 승인된 것이 아니라 소유자의 승인을 기다리는 저장 형식의 변경으로 적는다(ADR-018 결정 5).

## 리뷰 27차 (`8f52e6f`, 2027-01-02)

`8f52e6f`에 두 reviewer 모두 **FAIL**이다: Antigravity(R27-M1, R27-M2, R17-M2, R9-M4, low 둘), 새 문맥의 Claude(L27-1은 low이지만 이 PR에 필수, L27-2, R9-M4). 26차의 지적 열과 M25-1, M25-2는 모두 닫혔다. 그 head의 CI(run 53200966114)는 여덟 job 모두 통과했다. 지적마다의 까닭, 고친 것과 시험은 [ADR-037](../../../docs/adr/ADR-037.md)의 "27차 리뷰의 지적", 장부는 [review_findings.json](review_findings.json)이다. 아래는 구현한 agent의 실행이고 독립 검증이 아니다. **이 수정을 본 reviewer는 아직 없다.**

| commit | 무엇 |
|---|---|
| `7e35cd8` | 장부의 까닭은 제 type이고 규칙은 `RuleOf`로, 옮긴 곳은 `MovedTo`로 묻는다 (R27-M1, R27-M2, 걸음의 판정) |
| `9faf67a` | 다시 시작할 때 찾은 장부가 `file.moved`를 적었으면 어떤 사본도 그 말을 풀지 않는다 (L27-1, ADR-037의 (f)). **제품의 마지막 commit이다** |
| `0c18f2c` | Linux의 configsync 명령을 둘에서 셋으로 (L27-2) |

### 고치기 전과 뒤

| 무엇 | 앞 | 뒤 |
|---|---|---|
| 옮겨 간 파일의 옛 이름에 쓰이고 있는 파일(R27-M1), 네 줄 | 2줄 실패(macOS, Linux). 나머지 둘은 옮긴 것이 없는 대조하는 줄이다 | 모두 통과 |
| 본 directory 안의 새 파일(R27-M2), 네 줄, Linux | 4줄 실패 | 모두 통과 |
| 같은 비교의 형제(`arrivals`, `lastFound`, 기다리는 이름을 모으는 자리) | 3줄 실패 | 모두 통과 |
| 걸음의 판정이 규칙을 읽는가 | 2줄 실패 | 모두 통과 |
| `config status`의 글(`file.changing`과 옮긴 말이 함께) | 1줄 실패 | 통과 |
| 옮긴 뒤에 만든 사본, 서른여섯 줄(옛 이름에 무엇이 있는가 × look의 수 × 사본의 때) | **12줄이 묻지 않고 나간다**(macOS, Linux. reviewer의 수와 같다) | 서른여섯 모두 묻고 `config resolve` 하나로 끝난다 |
| 옮기기 **전에** 만든 사본((e)), look 0, 1, 2 | 0과 1에서 묻지 않는다 | 0에서만 묻지 않는다(결정 46의 표 4. 건너뛴다) |
| `stays`에 걸음이 다른 시각(R27-L2) | 시험이 없었다. 글자로 견주게 되돌리면 4줄이 실패한다 | 통과 |

### 여느 일의 물음 수: L27-1을 고친 값

`TestDecision42OrdinaryWorkAsksNothing`과 `TestDecision44TheQuestionsOfOrdinaryWork`는 기대를 바꾸지 않고 통과한다. **그 둘이 보지 않는 때에 묻는 일이 는다.** 그래서 따로 재었다: 꺼진 동안 한 일 아홉(저장, 사본, 이름 바꾸기, 다른 directory로 옮기기, directory의 이름 바꾸기, 이름을 바꾸고 저장, 다른 파일 위로 옮기기, 지움, 여섯을 지움) × 기다리는 파일(그대로, mode만, rename으로 저장) × 둘의 차례 × 보내지 못한 채 다시 꺼지기까지의 look 0, 1, 3, 모두 162칸(macOS. 재는 시험은 저장소에 두지 않았다).

| | 앞(`7e35cd8`) | 뒤(`9faf67a`) |
|---|---|---|
| 162칸의 물음을 모두 더한 것 | 108 | **172** |
| 꺼진 동안 기다리는 파일을 건드리고 다른 파일의 이름을 바꿨고, 켠 뒤 그것이 나가기 전에 다시 꺼졌다 | 0 | **1** |
| 같은 때, 파일 여섯이 든 directory의 이름 바꾸기 | 0 | **6** |
| 기다리는 파일을 건드리지 않았다 | 0 | 0 |
| 다시 꺼지기 전에 이름 바꾸기가 나갔다(162칸의 밖, 아래의 고정 시험) | 0 | 0 |

달라진 줄은 이름 바꾸기, 다른 directory로 옮기기, directory의 이름 바꾸기 셋뿐이다. 묻는 파일마다 `config resolve --mine` 하나다. `TestReport27WhatItCostsThatTheWordStands`가 고정한다.

### 돌린 것

제품과 시험은 `0c18f2c`의 것이다. 건너뛴 것은 통과가 아니다.

**빨갰던 것.** 마지막 실행에는 없다. 걸음에도 새 빨강이 없다. 고치는 동안 빨갰던 것은 셋이다.

| 빨간 것 | 까닭 |
|---|---|
| `TestDecision46WhatNoChangeTimeTellsOf`의 한 줄("the same, and a look has written down that it was moved") | 그 줄은 (e)의 한계를 지금의 동작대로 고정하고 있었다: 묻지 않는다고 기대했다. 규칙 10 뒤로는 묻는다. 기대를 묻는 쪽으로 바꾸었다: 봐주던 것을 거둔 것이다 |
| `TestReport27ANewFileInADirectoryThatWasListed`의 첫 글 | 시험의 준비가 reviewer의 상태에 이르지 못했다. 준비를 고친 뒤 앞의 제품에서 네 줄이 모두 빨갛다 |
| `go list`를 부르는 시험 셋, Linux container | 그 container에 `go`가 없었다. 아래의 실행은 `go`가 있는 container다 |

| 무엇 | 통과 | 실패 | 건너뜀 | |
|---|---|---|---|---|
| Linux container(processor 여섯), configsync와 internal/worker, cmd/worker | 12,455 | 0 | 221 | `scripts/go-test.sh`, 명령 셋. configsync만 12,163과 221 |
| 같은 실행, configrepo, gitexec, gateway, backup, cmd/controlplane | 3,187 | 0 | 13 | |
| macOS(둘째 Mac, processor 여덟), configsync 전체를 명령 하나로 | 10,593 | 0 | 641 | 1,596초 |
| macOS, 나머지 일곱 package | 3,480 | 0 | 10 | |
| macOS `-race`, 가까운 시험(`^Test(Decision4[2467]\|Report2[67])`) | 908 | 0 | 18 | race 0. **`-race` 전체는 이 제품으로 돌리지 않았다** |
| 걸음, Linux 930001–942000 | 11,773 | 0 | 227 | 3,000개씩 넷. 판정을 고친 뒤의 것이다. 건너뛴 것은 모두 결정 46의 이름으로다 |
| 걸음, macOS 950001–952000 | 1,975 | 0 | 25 | |
| L27-1의 reviewer가 쓴 시험 그대로, 서른여섯 줄, macOS | 36 | 0 | 0 | 저장소에 두지 않았다. `TestReport27ACopyTakesNoWordBack`이 같은 표다 |
| `go vet` darwin, linux, windows, freebsd | | | | 넷 모두 깨끗하다 |

**Go의 10분에 대어**: CI에서 Linux의 둘째 명령은 342초(`cf5bb51`), 410초(`995a2ca`), 521초(`8f52e6f`)였다. 셋으로 나눈 뒤 이 Mac의 container에서: 첫째 229초, 둘째 167초, 셋째 255초. CI에서 얼마인지는 다음 run이 말한다. 그 job 전체는 25분 가운데 19분 18초였고 나누어도 줄지 않는다: 한도의 절반을 넘는다(ADR-032 결정 5). 한도는 바꾸지 않았다.

**이름마다 한 번**(`0c18f2c`): macOS의 여덟 명령에 31, 200, 157, 110, 206, 257, 56, 15, Linux의 셋에 562, 285, 185, 모두 1,032개이고 저마다 정확히 한 명령에 든다. 이름을 이은 것의 sha256은 `ac435da99f7d3fae`로 시작한다.

**하지 않은 것**: 두 Mac의 측정(R9-M4), `-race` 전체, 모든 조합(`AEOS_PAIRS=all`), 이 수정의 CI(push하지 않았다), Windows에서의 실행.

## 리뷰 26차 (`02ab16a`, 2027-01-01)

`02ab16a`에 두 reviewer 모두 **FAIL**이다: Antigravity(R26-M1, R26-M2, R17-M2, R9-M4, low 둘), 새 문맥의 Claude(M26-1, M26-2, M25-2, R9-M4, low 넷). 지적마다의 까닭, 고친 것과 시험은 [ADR-037](../../../docs/adr/ADR-037.md)의 "26차 리뷰의 지적", 장부는 [review_findings.json](review_findings.json)이다. 아래는 구현한 agent의 실행이고 독립 검증이 아니다. **이 수정을 본 reviewer는 아직 없다.** (2027-01-02 고침) 27차가 보았고 R17-M2와 R9-M4만 빼고 모두 닫았다. 아래의 "마지막 commit"은 그때의 것이다.

| commit | 무엇 |
|---|---|
| `7a766f7` | 장부의 날짜: 만들기, 읽기, 견주기를 하나씩으로 (R26-M1 = L26-2, 성긴 시각, R26-M2, R26-L2) |
| `0b7957e` | 시험의 준비 셋과 `go vet` (M26-2, L26-3) |
| `a36da0b` | `config status`가 막은 규칙을 옮겼다는 말과 함께 보인다 (M26-1, R26-L1) |
| `2d3bca1` | `7a766f7`이 만든 결함을 고쳤다: 아래의 "걸음이 찾은 것". **제품의 마지막 commit이다** |
| `6d99d7f`, `54f6092`, `4653f48`, `4605daa` | 시험의 이름(결정 46), 교차 실행의 판정과 값의 시험, 받아들여지지 않은 둘의 시험, 구조 시험의 줄 하나 |
| `0774585`, `30a5300`, `6c404e8`, `b6f9768` | 시험의 준비 둘(아래의 빨강), 심은 결함이 살아서 더한 줄. **시험의 마지막 commit은 `b6f9768`이다** |

**그 head의 CI (run 53113154882, 첫 시도)는 빨갛다.** 여덟 job 가운데 여섯이 통과했다. 다시 돌리지 않았다.

| job | 실패 | 까닭 |
|---|---|---|
| linux (go, web, docs) | `TestDecision44OnlyASurveyDatesTheRecord`의 한 줄 | 시험은 훑기가 시작한 같은 시계 걸음에 파일을 옮겼고 여유를 0으로 두었다. 지움이 나간 것은 제품의 비교에 걸음이 없어서이기도 했다: 제품의 여유 30초에서도 곧바로 만든 사본이 있으면 나갔다 |
| linux (integration) | `TestAnAnswerGitDoesNotGiveIsNotAMissingCommit`이 `text file busy` | 시험이 쓴 가짜 git을 곧바로 실행했고, 그 사이 다른 시험의 fork가 쓰기 handle을 쥐고 있었다 |

`TestWhatAGlanceSawIsNotReadAgain`은 앞서 부하에서 한 번 빨갰던 것이다. 준비가 실패한 적용을 놓치고 뒤의 판정이 빨개지는 것은 고쳤다. **그 한 번이 왜 실패했는지는 정해지지 않았다.**

### 고치기 전과 뒤

| 무엇 | `02ab16a` | 고친 뒤 |
|---|---|---|
| 날짜의 시험(`TestReport26…`)을 제품만 앞의 것으로 | 지적마다의 줄이 실패하고 대조하는 줄은 통과한다 | 모두 통과 |
| 옮기고 곧바로 사본을 만든다, 여유 30초, 시각을 만지지 않는다, 300번 (Linux) | 묻지 않은 지움 **53** | 0 |
| CI에서 빨간 그 줄 300번 (Linux) | 3번 실패 | 제품만 고치면 4번(날짜의 판정만이고 나간 지움은 0), 시험의 걸음까지 넣으면 300번 통과 |
| `text file busy`, 쓰고 곧바로 실행하기 32,000번 (Linux) | 2,135 | 0 |
| 막은 규칙이 status에 보이는가, 스무 줄 | 14줄 실패(나머지 여섯은 대조하는 줄이다) | 모두 통과 |

### 판정을 바꾼 것 (결정 45 ■ 4)

| 시험 | 앞의 기대 | 지금의 기대 | 까닭 |
|---|---|---|---|
| `TestDecision44WhatIsSavedWhileTheWorkerIsOffGoesOut` | 글이 아닌 파일의 status가 `file.moved`이기만 하면 된다 | `file.moved`이고 **`content.not_text`도** 말한다 | M26-1: 앞의 기대가 결함을 붙들고 있었다 |
| `TestDecision44WhatIsMadeInTheMomentOfTheRecord` | 장부와 같은 걸음에 만든 파일은 묻지 않는다. "한참 앞"은 날짜를 한 시간 뒤로 놓아 만들었다 | macOS는 그대로다. Linux에서는 같은 걸음이면 묻는다. 한 걸음 앞의 줄을 더했고, "한참 앞"은 앞날의 날짜를 쓰지 않는다 | 같은 걸음에서는 앞뒤를 말할 수 없다. look이 놓은 파일의 날짜는 그렇게 되지 않는다(`TestReport26EveryFileThatIsPutHereIsOfBeforeTheDate`). 앞날의 날짜는 이제 모르는 것이다(R26-M1) |
| `TestDecision44WhoseDateItIs` | 초 단위이고 둘이 같으면 이 Worker의 것이다 | Linux에서는 남의 것이다. 이 Worker의 것은 앞의 초다 | 이 Worker의 날짜는 언제나 만들어진 시각보다 이르다: 따로 둔 줄이 없어졌다 |
| `TestDecision44OnlyASurveyDatesTheRecord` | - | 기대는 그대로다. 훑기의 시작과 이동 사이에 시계의 한 걸음을 둔다 | 위의 CI |
| `TestDecision44WhatWasPutHereInTheStepOfTheDate` | - | 기대는 그대로다. 훑기가 두 걸음 뒤에 시작하는 것을 시험의 준비에 넣었다 | 제품이 이제 그렇게 한다 |
| `TestTheWalksFollowAMoveThatAnotherWorkerSeesFirst`의 두 줄 | - | 기대는 그대로다. 시험이 적는 날짜를 이동보다 한 걸음 뒤로 | 옮긴 것과 같은 걸음의 날짜를 적고 있었다. 그러면 제품은 묻는다. Linux에서 백 번씩: 앞은 600줄 가운데 187줄 실패, 뒤는 0 (`0774585`의 글은 이 수를 287과 700으로 적었다. 상위 시험의 줄까지 센 것이고 틀렸다) |
| 손으로 만든 장부를 쓰는 시험 모두(`forged`) | - | 기대는 그대로다. 장부를 쓰기 전에 시계의 두 걸음을 둔다. macOS에서는 바뀌는 것이 없다 | 방금 만든 파일과 같은 걸음의 날짜를 적고 있었다: 제품의 훑기는 그렇게 하지 않는다(`starts`). `TestR16NoWordLetsARenamedFileGoUnasked`를 Linux에서 혼자 60번씩: 앞은 55번 실패, 뒤는 0 |
| 절 M의 `analyse_m.py` | 지움은 모든 이력에서 head에 있다 | 기다리는 것이 있고 새 revision이 오지 않은 열두 이력에서는 묻고 `--mine` 하나로 끝난다 | 결정 44의 보호다: 아래 |

**결정 46이 받아들인 것**은 이름만 바꾸었다: 시험은 `A LIMIT, accepted for a time by owner decision 46`이라고 말하고 여전히 건너뛴다. 통과로 세지 않는다.

### 날짜를 만들고 읽고 견주는 자리 모두 × 시계와 시각

자리를 code에서 모두 찾았다: 만들기 `surveyed`, 읽기 `writtenAt`, 견주기 `before`. 견주는 곳은 셋이다: 기다리는 파일이 건드려졌는가(`touched`), 새 파일이 사본인가(`madeBefore`), 다시 쓸 것인가(`outdated`).

| | 만들기 | 읽기 | 견주기 |
|---|---|---|---|
| 시계가 뒤로 간다 | `TestReport26TheClockGoesBackWhileItSurveys`: 0, 1 ns, 10 ms, 1초, 한 시간 | `TestReport26ADateThatIsStillToCome` | 30초 안은 ADR-037의 (g), 넘는 것은 (c): 남는 것 |
| 같은 걸음 | `TestReport26EveryFileThatIsPutHereIsOfBeforeTheDate`, `TestReport26TheRecordIsWrittenAgainInOneStep` | `TestDecision44WhoseDateItIs` | `TestReport26ACopyMadeInTheStepOfTheDate`: 0, 1 ns, 1 ms, 한 걸음보다 1 ns 적게, 한 걸음 |
| 초 단위 | 표로만 | `TestDecision44WhoseDateItIs`: 표로만 | `TestReport26WhatIsBeforeTheDate`: 표로만 |
| 앞날 | - | `TestReport26EveryWayTheDateIsRead` | `TestReport26WhatIsBeforeTheDate` |
| 읽지 못한다, 말하지 않는다 | `TestDecision44TheDateOfTheRecordCannotBeSet` | `TestReport26EveryWayTheDateIsRead`, `TestDecision44ALookThatCannotAskWhenTheRecordWasMade` | `TestReport26WhatIsBeforeTheDate`: 모르면 먼저가 아니다 |

**찾았고 고치지 않은 것.** 결정 46의 글을 시험의 줄에 대다가 ADR-037의 (f)를 찾았다: 기다리는 이름 위로 옮긴 **뒤에** 같은 내용의 새 파일을 만들고, look이 꼭 하나 지나간 뒤 다시 시작하면 지움이 사본과 함께 묻지 않고 나간다. `02ab16a`도 같다. look이 없었거나 둘이면 묻는다. 시계를 30초 안으로 되돌린 (g)도 그렇다. 둘 다 표에 없고 아무도 받아들이지 않았다. 26차 수정의 중단 규칙(같은 부류가 또 나오면 멈추고 보고한다)에 따라 고치지 않았다. `TestNotAcceptedACopyMadeAfterTheMove`가 `OPEN`이라고 말하고 건너뛴다. (2027-01-02 더함) [소유자 결정 47](../../audits/2027-01-02_OWNER_DECISION_47.md)이 둘을 결정 46과 같은 조건에서 한시적으로 받아들였다: 소유자가 판단을 조정 agent에게 맡겼고 조정 agent가 판단했다. 시험은 이름만 바꾸었다: `TestDecision47ACopyMadeAfterTheMove`가 `A LIMIT, accepted for a time by owner decision 47`이라고 말하고 여전히 건너뛴다. 통과로 세지 않는다. (2027-01-02 더함, 리뷰 27차) 위의 "둘이면 묻는다"는 틀렸다: 옛 이름에 규칙이 막은 파일이 서 있으면 둘과 넷에서도 묻지 않았다(L27-1). (f)는 고쳤고 그 줄은 이제 건너뛰지 않는다. 남은 것은 (g)다.

### 여느 일의 물음 수

`TestDecision42OrdinaryWorkAsksNothing`(80칸, 물음 0)과 `TestDecision44TheQuestionsOfOrdinaryWork`(일마다 정확한 수)의 기대를 **한 글자도 바꾸지 않았고**, 두 commit에서 같은 줄이 통과한다: macOS에서 저마다 298 통과, 0 실패, 0 건너뜀(제품 `02ab16a`와 `a36da0b`. 그 뒤의 제품 `2d3bca1`에서는 아래의 전체 실행에 들어 있고 모두 통과했다). 새로 적은 값은 L26-1의 둘이다(한계 29 (파), 규칙 7). 첫째는 25차의 고침이 만들었다(`d9e072a`는 묻지 않는다): `TestReport26WhatWasSavedWhileItWasOffGetsAnotherName`이 이름 하나 1, 셋이 든 directory 3, 지움 1, 기다리는 파일을 건드리지 않았으면 0이라고 고정한다.

### 절 M을 지금의 build로 (L26-4)

새 build 자리에 `a36da0b`, 그리고 마지막 제품 `2d3bca1`로 다시(같은 결과다), main `6393ad4`, 앞 head `bd1012d`. 이력 스물여덟, 실행 252번. 앞의 판정은 reviewer가 본 그 열두 검사에서 실패한다("지움이 head에 있다"). 기다리는 파일(`mine.md`)이 있고 새 revision이 오지 않았으므로 결정 44의 보호가 `b.md`를 묻는다: main의 장부는 날짜를 모르는 것이고(규칙 7), 앞 head의 것에서는 기다리는 파일이 여유 안에 저장되었다(규칙 4). 묻지 않고 나간 것도 두 번 게시된 것도 잃은 것도 없고, `config resolve --personal --mine b.md` 하나로 끝난다. 고친 판정: macOS 252번 모두 기대대로이고 스물여덟 가운데 열둘을 묻는다. 판정에 틀린 결과 넷을 심었고 넷을 모두 말한다. Linux(container의 file system): 252번 모두 기대대로이고 같은 열둘을 묻는다.

### 걸음이 찾은 것: 이 고침이 만든 결함 하나

정해진 걸음을 `a36da0b`의 제품으로 Linux에서 돌리자 934512가 실패했다(930001–936000의 6,000개 가운데 하나. 나머지 6,000개는 제품이 바뀌어 멈추었고 아래에서 처음부터 다시 돌렸다): `the memory`, 훑기 11이 본 파일 셋을 기억이 다르게 말한다.

까닭은 제품의 것이고 `7a766f7`이 만들었다. 장부를 날짜 때문에 다시 쓸지 묻는 일(`outdated`)이 파일의 만들어진 때를 물으면서 **기억해 둔 훑기**에 지금 본 것을 적었다. 그 사이 저장된 파일이면 훑기가 보지 못한 파일을 본 것으로 적는다. `2d3bca1`이 묻는 일에서 적는 것을 뺐다.

| 본 것 | `6c404e8`(앞) | `b6f9768`(뒤) |
|---|---|---|
| `TestReport26TheQuestionOfTheDateChangesNoMemory`, 세 줄을 다섯 번 (macOS) | 15 실패 | 15 통과 |
| 그 물음을 언제나 하게 만든 사본으로 걸음 934401–934600 (macOS) | 200 가운데 59 실패, 모두 `the memory` | 0 실패 |
| 씨 934512를 혼자 60번 (Linux) | 60 통과 | 60 통과 |

씨 하나를 다시 돌려서는 나오지 않는다: 시각이 걸음의 경계에 놓일 때만 묻는다. 그래서 고쳤다는 근거는 셋째 줄이 아니라 앞의 둘이다. 묻지 않은 지움이 이것으로 나간 이력은 보지 못했다.

### 규칙을 깨 본 것

모은 규칙과 status의 까닭에 결함 열다섯을 하나씩 심어(제품 `a36da0b`) Linux에서 가까운 시험(1,722줄)을 돌렸다.

| 심은 것 | 처음 | 지금 |
|---|---|---|
| 시작을 벽시계로만 셈한다, 마지막으로 쓴 때보다 앞선 날짜를 적는다, 앞날의 날짜를 믿는다, 남이 준 날짜를 믿는다, 시계의 걸음을 두지 않는다, 초 단위의 시각을 그대로 견준다, 훑기가 시계를 기다리지 않는다 | 모두 잡혔다 | |
| 뒤에 만든 revision의 파일이 있어도, 건드린 기다리는 파일이 있어도 다시 쓰지 않는다 | 둘 다 잡혔다 | |
| 막은 규칙을 말하지 않는다, 규칙만 말하고 있을지 모르는 자리를 말하지 않는다 | 둘 다 잡혔다 | |
| 장부를 만든 바로 그 시각을 날짜로 준다 | **살았다** | `TestReport26TheDateIsAlwaysBeforeTheMaking`. Linux에서만 결함이다(macOS는 같은 시각도 이 Worker의 것으로 읽는다) |
| 켜져 있는 동안 남이 쓴 장부를 다시 쓰지 않는다 | **살았다** | `TestReport26AnotherProgramWritesTheRecord`의 둘. `02ab16a`의 제품도 이것은 맞았다 |
| 없는 이름에 대고 대소문자의 규칙을 말한다 | **살았다** | `TestAnotherCaseOfItsNameIsNoQuestion`에 판정을 더했다(기대를 더한 것이고 바꾼 것이 아니다) |
| `held`를 막은 규칙으로 말한다 | **살았다** | 살아 있다. 시험 전체를 돌려도 이 줄에 이르는 것이 없다(줄에 닿으면 적는 사본으로 macOS에서 보았다). 그런 이력을 만들지 못했다. 틀려도 status의 낱말 하나이고 나가는 것은 바뀌지 않는다 |

### 돌린 것

제품은 `2d3bca1`, 시험은 `b6f9768`의 것이다. 건너뛴 것은 통과가 아니다.

**빨갰던 것.** 다시 돌려 얻은 초록으로 덮지 않는다. 까닭은 모두 시험의 것이다. 제품의 결함을 말한 빨강은 위의 걸음 하나이고 여기에 다시 적지 않는다.

| 실행 | 빨간 것 | 까닭 |
|---|---|---|
| Linux 전체(`54f6092`), macOS의 `^TestR(1\|2[0-2])`(`6d99d7f`) | `TestR15AFunctionThatCannotFailAsksNothingThatCan` | 제품이 새로 부르는 `strconv.ParseInt`를 시험의 목록에 적지 않았다. `4605daa` |
| Linux 전체(`54f6092`) | `TestTheWalksFollowAMoveThatAnotherWorkerSeesFirst`의 두 줄 | 위의 표. `0774585` |
| Linux 전체(`6c404e8`): 12,374 통과, 226 건너뜀 | `TestR16NoWordLetsARenamedFileGoUnasked`의 두 줄 | 위의 표(`forged`). `b6f9768` |
| Linux의 configrepo, gateway(`54f6092`): 44줄 | gitleaks를 쓰는 시험 모두 | container에 gitleaks가 없었다. 넣고 돌린 것이 아래다 |

Linux의 시험 셋(CI의 한 줄, 위의 둘)이 차례로 빨갰던 까닭은 하나다: 이제 제품이 같은 걸음을 앞이라고 치지 않는데, 시험이 제 준비와 날짜를 같은 걸음에 두고 있었다. 장부의 날짜를 시험이 정하는 자리를 모두 찾아 보았고 남은 것은 정한 시각이거나 묻기를 기대하는 것이다.

| 무엇 | 통과 | 실패 | 건너뜀 | |
|---|---|---|---|---|
| Linux container(processor 여섯), configsync와 internal/worker, cmd/worker | 12,379 | 0 | 229 | `scripts/go-test.sh`. 명령의 시간은 아래 |
| Linux container, configrepo, gitexec, gateway, backup, cmd/controlplane (`6c404e8`. 그 뒤 이 package들은 바뀌지 않았다) | 3,187 | 0 | 13 | gitleaks 8.30.1을 넣었다 |
| macOS(둘째 Mac, processor 셋), configsync를 CI의 여덟 명령으로 | 10,521 | 0 | 649 | 641, 1,996, 1,441, 1,111, 2,003, 1,527, 1,313, 489 |
| macOS, 같은 일곱 package | 3,480 | 0 | 10 | |
| macOS, 놓은 파일의 시험(`^TestDecision44WhatWasPutHere`) 40번 | 880 | 0 | 0 | |
| macOS `-race`, 가까운 시험(`^Test(Decision4[246]\|Report26\|NotAccepted)`) | 796 | 0 | 14 | race 0. **`-race` 전체는 이 제품으로 돌리지 않았다** |
| 걸음, Linux 930001–942000 | 11,772 | 0 | 228 | 3,000개씩 넷 |
| 걸음, macOS 950001–952000 | 1,975 | 0 | 25 | |
| 고치기 전과 뒤의 표에 있는 둘, 300번씩 (Linux) | 300과 300 | 0 | 0 | 묻지 않은 지움 0 |

**Go의 10분에 대어**: 앞의 전체 실행(load 24에서 12로)에서 Linux의 긴 명령 둘은 226초와 324초, 마지막 실행(load 25–35)에서 431초와 435초, 첫 실행(load 40–90)에서 339초와 584초였다. 이 Mac의 다른 일이 시간을 정한다. CI에서 얼마인지는 다음 run이 말한다. 시험에 더한 기다림은 Linux에서만 있고, 손으로 만든 장부 하나에 0.02초다.

**이름마다 한 번**(`b6f9768`): macOS의 여덟 명령에 31, 200, 148, 110, 206, 257, 56, 15, Linux의 둘에 553과 470, 모두 1,023개이고 저마다 정확히 한 명령에 든다. 이름을 이은 것의 sha256은 `840a57cd6151fe0b`로 시작한다. (2027-01-02 더함) 결정 47로 시험 하나의 이름을 바꾼 뒤 다시 세었다: 명령마다의 수는 모두 같고 1,023개이며 sha256은 `d214aa0e64d57153`로 시작한다.

**하지 않은 것**: 두 Mac의 측정(R9-M4), `-race` 전체, 모든 조합(`AEOS_PAIRS=all`), 이 수정의 CI(push하지 않았다). (2027-01-02 더함) 그 뒤 `995a2ca`를 push했고 CI run 53148255020이 첫 시도에 여덟 job 모두 통과했다. 나머지 셋은 그대로다.

## 리뷰 25차 (`d9e072a`, 2027-01-01)

구현한 agent의 자체 검증이고 **독립 리뷰가 아니다**. 아래의 수정을 본 reviewer는 아직 없고, 여기서 닫은 finding도 없다.

| reviewer | 판정 | 무엇 |
|---|---|---|
| Antigravity CLI | `d9e072a`에 **FAIL** | 새 지적 R25-M1, R25-M2(medium), R25-L1, R25-L2, R25-L3(low). 열린 채인 것: R12-M1 (b), R17-M2, R9-M4, 그리고 backlog인 R24-L2. 닫은 것: R24-H1, R24-M1, R24-M2, R24-L1, R24-L3 |
| Claude(새 문맥) | `d9e072a`에 **FAIL** | 새 지적 M25-1, M25-2(medium). 열린 채인 것: R9-M4. 닫은 것: M24-1, M24-2, L24-1, L24-2 |

심각도는 그 보고의 것이고 고치지 않았다. 지적마다의 까닭, 고친 것, 시험은 [ADR-037](../../../docs/adr/ADR-037.md) "25차 리뷰의 지적"에 있다. [소유자 결정 45](../../audits/2027-01-01_OWNER_DECISION_45.md)가 그 뒤에 왔다.

### commit

| commit | 무엇 | 제품 |
|---|---|---|
| `ee82a65` | 다시 시작한 뒤의 물음에서 "옛 이름이 비었을 때만"을 뺐다(R25-M1, M25-1). 장부를 다른 것이 쓴 뒤의 훑기가 날짜를 한 번 쓴다(R25-M2). 이 Worker가 매기지 않은 날짜를 믿지 않는다(규칙 8). R25-L1, R25-L2 | 바뀐다 |
| `ff10a85` | 연결 시험(결정 45 ■ 2) | - |
| `3d9d50a` | CI가 configsync의 시험을 나누어 돌린다(결정 45 ■ 1과 ■ 5). `scripts/go-test.sh`, `ci.yml`, `Makefile`은 **gate 파일**이다 | - |
| `d26b0ac`, `8538d0f`, `16e007e` | 규칙 8이 이 Worker의 장부를 남의 것으로 읽던 때 셋 | 바뀐다 |
| `9d59a71`, `78f8fb2`, `0816fa9`, `d8861a0`, `0069ac3`, `2216f65`, `cd8f104`, `cf5bb51` | 시험의 판정(아래) | - |
| `b1c99f1` | `AEOS_PAIRS=all`이 같은 차례로 돈다(아래) | - |
| `ca1a85c`, `d34278e`, `e0827c4` | 시험을 더했다 | - |
| `b81d170`, `42eb6d8` | 기록 | - |
| `940fd5b` | AGENTS.md의 두 줄. 조정 agent가 결정 45의 글에서 적었다 | - |

마지막 제품 commit은 `16e007e`다.

### 빨간 것: CI와 지적

**CI run 53060511062(`d9e072a`)은 빨갛고, 다시 돌리지 않았다.** 까닭은 둘이다.

1. Linux "go, web, docs"에서 `internal/worker/configsync`가 Go의 package마다 10분에 끊겼다. 그때까지 실패한 시험은 없다. job은 11분 15초였다(한도 25분). 초록 run 52993966359에서 같은 package는 Linux 352.2초와 271초(4분 31초)였다.
2. 같은 run에서 `TestANewUpdateIsProgress`가 30초를 넘겼다. **runner가 느린 것만도, 제품의 결함도 아니다: 시험이 Worker에게 준 값이다.** heartbeat를 100 ms, 다시 잇기 전의 기다림을 1분으로 주었다. Worker는 heartbeat 둘 동안 답이 없으면 stream을 끊고 그만큼 기다린다: 늦은 답 하나가 1분이 되었다.

| 본 것 | 결과 |
|---|---|
| 답 하나를 250 ms 늦춘다 | 같은 실패가 난다. Worker의 log가 "no answer to the last heartbeats"라고 말한다 |
| 늦추지 않고 CPU만 줄인다 | 1과 0.2에서 12번 가운데 12번 통과, 0.08에서 5번 가운데 2번 실패, 0.04에서 5번 가운데 5번 실패 |
| 다시 잇기 전의 기다림을 제품의 값(1초)으로 | 0.9초 뒤에 다시 이어진다 |

고친 시험은 stream이 heartbeat를 쓰지 않는 곳에서 1분, 쓰는 곳에서 1초를 준다. 셋째 stream의 답은 늘 300 ms 늦고, 고치기 전의 시험은 그것에서 실패한다. 시험의 기다림은 어느 것도 늘리지 않았다.

**reviewer의 지적은 `d9e072a`에서 다시 나왔다.** 24차 뒤의 걸음에는 그것을 봐주는 이름이 있었다("옮긴 자리에 다른 파일이 있다"). 기록된 아홉 씨(Linux 넷, macOS 다섯)를 하나씩 보았다.

| 씨 | 무엇이었나 |
|---|---|
| 951850 | reviewer의 열두 줄과 같은 까닭이다: 꺼져 있는 동안 옛 이름에 다른 파일이 섰다. `ee82a65`가 고쳤고 고정 목록에 있다 |
| 951895, 951186, 936633, 940330 | 그때도 묻고 있었다. 봐주는 이름이 먼저 세었을 뿐이다 |
| 951751 | 다른 파일이 같은 look에 나갔다 |
| 950776 | `q.md`가 충돌에 있었다 |
| 930133, 930934 | 다른 PC가 `q.md`를 이미 지웠다 |

그 봐주는 이름과 그 시험(`TestTheWalksLetOffAMoveThatNoLookCanTell`)은 없앴다.

### 판정을 바꾼 것 (결정 45 ■ 4)

봐주는 것 마흔 줄을 저마다 소유자 결정, ADR, 승인된 기준의 글에 대어 보았다. **글이 있는 것만 통과로 친다.** 글이 없는 것은 결함이거나, 제 이름을 지니고 `OPEN, accepted by nobody, and no pass`로 건너뛴다. 건너뛴 것은 통과가 아니고, 아래의 모든 수에서 통과와 따로 적는다. (같은 날 더함) 그 뒤 [소유자 결정 46](../../audits/2027-01-01_OWNER_DECISION_46.md)이 표 2–8을 한시적으로 받아들였고 시험의 말이 바뀌었다: 위의 "리뷰 26차". 이 절의 실행은 그 앞의 이름으로 센 것이다.

| 봐주는 것 | 글 |
|---|---|
| `q.md`가 혼자 간다: 새 이름에 다른 PC의 파일이 있다(충돌), directory가 전부터 다른 철자다, 읽을 수 없다 | ADR-037 항목 20의 (1), (2), (3). 결정 36 ■ 2-2 |
| 같다: 새 이름과 대소문자만 다른 다른 PC의 파일이 나중에 왔다(762280) | 결정 42 ■ 4, 그 사례만 |
| `--theirs`가 놓은 파일을 다음 look 앞에 옮겼다 | 한계 28 (하). 결정 42 ■ 2 (나) |
| 보류 파일이 전혀 다른 이름으로 나간다 | 결정 38 ■ 2 ① |
| 기다리는 파일의 둘째 이름, 그 아래의 이름 | 결정 39의 표 10번과 11번 |
| directory가 사라진 적용이 기다린다(760865) | 결정 39의 760865 |
| 맞바꾼 뒤의 불일치, 한 번의 교정 뒤의 충돌 | 결정 28, 결정 29 |

**조인 것** (`9d59a71`): 지난 look과 이번 look에 다 기다리던 이름의 내용은 다른 이름에서 무슨 말을 들었든 나가면 결함이다. `q.md`가 혼자 가는 까닭은 위의 이름 가운데 하나여야 하고 나머지는 결함이다(`item20`). 둘째 이름의 말은 look이 보여 주지 않은 새 이름에만 든다. 멈춘 명령은 이름한 것을 다 했거나 하나도 하지 않았어야 한다. 다른 PC의 revision은 그것이 고친 이름만 봐준다. 짝의 시험은 다른 이름만 기다려도 지움에 말을 요구하고, 말 없이 끝난 충돌은 두 쪽이 같을 때만 끝난 것이다. 옮기기의 시험은 시험이 스스로 만든 사본을 지움의 답으로 치지 않는다. matrix는 그 경로가 지녔던 내용이 어딘가에 있어야 한다.

**OPEN의 이름** (`0816fa9`): 하나의 이름이 나머지를 모두 거두던 자리를 없앴다. 상태마다 이름과 조건이 하나씩이고, 어느 것도 아니면 결함이다. 하나의 걸음이 OPEN인 자리에 이르러도 걸음은 처음부터 끝까지 판정된다: 기다리는 내용을 그 앞이나 뒤에 다른 이름으로 내보내면 실패한다(`TestAWalkWithAnOpenPointFailsForAnyOtherFault`). 가려지는 것은 둘이다: 707327의 내용은 그때 이미 나갔으므로 다시 나가는 것을 묻지 않고, 730172는 그 뒤에 `add --all`을 하므로 기다리는 것이 없다.

**너무 조여서 고친 것.** 판정의 잘못이고 제품의 변경이 아니다. 앞뒤를 그대로 적는다.

| 무엇 | 앞 | 뒤 |
|---|---|---|
| 걸음 216(`78f8fb2`). `q.md`를 look이 나열한 directory 안으로 이름만 바꾼 뒤 `add --all`을 했다. 결정 39의 12번에 맞추려고 `add --all`의 말을 좁히자 이 파일까지 걸렸다. 그 파일은 아무것도 붙들지 않는다: 명령이 없어도 다음 look에 나간다. 이 build와 main이, macOS와 Linux에서 같다 | `9d59a71`에서 macOS의 고정 목록 216이 빨갛다(시험 둘). 처음에 조정 agent에게 "빨간 것이 없다"고 말했고, 실행을 끝까지 읽고 바로잡았다 | 명령 앞의 장부에 그 이름의 말이 없었으면 지나간다. 명령이 붙들었고 look이 보여 주지 않은 것은 여전히 결함이다(줄 하나를 더했다) |
| 짝의 시험, 지움 (`d8861a0`). 사용자가 게시된 `p.md`를 지우고, 그 자리를 기다리는 `o.md`의 hard link로 만들고, look이 오기 전에 그 link를 `r.md`로 옮긴다 | `0816fa9`의 macOS 실행이 빨갛다(씨 9849419010430763494의 열두 줄 가운데 하나, 시험 둘). `9d59a71`에서도 같은 씨로 실패한다. 이름을 바꾸는 줄들만 모든 조합으로 돌리면 부모를 더해 33이 실패한다 | 게시된 파일 자체에 이 PC의 이름이 하나도 없으면 지움이다: "지운 것은 삭제로 올라가 모든 PC에서 지워진다"(ADR-016 결정 1). 시험이 그 파일을 열어 쥐고 link 수를 묻는다. 그것만으로는 모자란다: 사용자가 rename으로 저장한 제 파일을 옮겨도 게시된 파일은 이름이 없는데, 그때는 그 파일이 지움과 함께 나가야 한다. 그래서 옮긴 것이 다른 이름의 파일이고, look도 시작도 그 사이에 없었던 때만이다 |
| 짝의 시험, 지움과 시작 (`2216f65`). 바로 위의 이력에서 look이 `p.md`가 없어진 것을 이미 보았고, **그 뒤에** Worker가 시작한다. 시험에서는 `config resolve --mine`이 다른 경로의 장부를 쓴 뒤 멈추고, 남은 journal 때문에 look이 시작보다 먼저 온다 | `e0827c4`의 macOS 조합이 빨갛다(8,092줄 가운데 네 줄). 주석은 "시작이 그 사이에 없었던 때"라고 적었는데 조건은 그 실행의 끝에 시작이 있는지를 물었다 | 옮긴 것을 look이 보기 **전에** 시작했을 때만 물음을 요구한다. 게시된 파일은 옮겨진 것이 아니라 지워졌다: 이 PC에 이름이 하나도 없다. 그 look은 그 경로를 알던 Worker의 것이고, `r.md`를 `o.md`의 다른 이름으로 장부에 적었다. 그 뒤의 시작에는 물을 것이 남지 않는다. ADR-016 결정 1 |
| 짝의 시험, rename으로 저장한 뒤 옮긴 파일(`d8861a0`) | 같은 실행에서 실패한다. 처음 내용만 찾았다 | 그 이름에서 옮긴 바로 그 내용이 새 이름으로 나갔으면 여느 이름 바꾸기다 |

| 걸음 938358 (`0069ac3`). 기다리는 `h.md`에 `d/l.md`라는 둘째 이름(hard link)을 준다. look. 다른 PC가 제 `h.md`를 게시한다. look이 오기 전에 `add --all`을 한다. 다음 look에 `h.md`는 충돌이 되고 `d/l.md`는 다시 `held`다 | `d34278e`에서 Linux 936001–939000이 빨갛다(씨 하나). `9d59a71` 앞의 걸음은 다른 PC가 무엇이든 게시했으면 "나간다"를 아예 묻지 않았고, 조이면서 같은 경로의 변경만 봐주었다. 같은 파일의 다른 이름을 빠뜨렸다 | 그 이름의 **바로 그 파일**에 다른 이름이 있고, 그 이름이 명령이 끝났을 때 기다리지 않았고 지금 충돌이면 묻지 않는다. "다른 이름이 기다리는 동안 그 파일의 어떤 것도 나가지 않는다"(ADR-037 규칙 A. 결정 36의 17번). 심은 이웃 셋은 여전히 결함이다: 다른 PC가 다른 파일만 바꾸었다, `d/l.md`가 사본이다, `h.md`가 명령이 끝났을 때 이미 기다렸다 |

둘째 줄의 두 꼴과 main (macOS, 한 번씩):

| 한 일 | 이 PR | main |
|---|---|---|
| `rm p.md`, `ln o.md p.md`, `mv p.md r.md` | `p.md`의 지움이 나간다. `r.md`는 `held` | 지움이 나가고 **기다리던 내용이 `r.md`로 나간다** |
| `ln o.md r.md`, `rm p.md` | 같다 | 같다 |
| 첫 줄 뒤에 look이 오고 그 다음에 Worker가 시작한다 | 첫 줄과 같다. `config status`는 `o.md`와 `r.md`를 `held`라고 하고 `p.md`는 말하지 않는다. `b2a42e9`도 줄마다 같다 | 둘 다 나간다 |
| 첫 줄에서 link와 이름 바꾸기 사이에 look이 온다, 또는 어느 쪽이든 **다음 look 앞에** Worker가 다시 시작한다 | 묻는다 | 둘 다 나간다 |
| 게시된 `p.md` 자체를 `o.md` 위로 옮기고, look, 시작 | 묻는다 | 둘 다 나간다 |

지움이 혼자 나가는 것은 이 PR이고 main에서는 둘 다 나간다. 기다리는 것은 두 이름으로 여기 있고, `p.md`의 옛 내용은 이 PC의 사용자가 지웠으며 이력에 있다. `TestThePairsTellARemovalThatWentAlone`이 이웃한 이력 일곱에 지움을 혼자 내보내고 모두 결함이라고 말하는지 본다: 사이에 look이 왔다, look 앞에 Worker가 시작한다, 사용자의 제 파일이다, 게시된 파일이 기다리는 이름으로 옮겨졌다, 그리고 그 뒤에 look과 시작이 온다, look이 그 자리에서 이미 보았고 다음 look과 시작이 온다, 게시된 그 파일을 옮겼다. 지나가야 하는 셋째(look이 없어진 것을 보고 그 뒤에 시작한다)는 좁히기 전의 판정에서 실패한다.

**걸음 938358의 값과 말** (macOS, 꼴마다 한 번). 잃거나 묻지 않고 나간 것은 없다. `--mine h.md` 뒤에 `add --all`을 한 번 더 하면 둘 다 나간다: 명령 하나가 더 든다. `b2a42e9`도 줄마다 같다: 25차의 수정이 만든 것이 아니다. main은 둘째 이름을 붙들지 않으므로 `d/l.md`가 곧바로 나간다. 다른 PC가 다른 파일만 바꾸었거나, `d/l.md`가 사본이거나, look이 충돌을 명령보다 먼저 보았으면 이 build에서도 나간다.

명령이 찍는 글은 이것이다.

```
added d/l.md
added h.md
The Worker publishes each file when it can be read, has not been changed for some seconds, and passes the rules for configuration; until then 'config status' says why not.
```

다음 look에 나간다고 약속하지는 않는다. **그러나 이 상태에서는 맞지 않는다**: 적힌 조건 셋이 다 맞아도 `d/l.md`는 나가지 않고, 넷째 조건(같은 파일의 다른 이름이 그 사이에 충돌이 되었다)을 말하지 않는다. 그때 `config status`는 `d/l.md`를 "held back; 'config add' publishes it"라고 하고 `h.md`를 충돌이라고 한다: 끝내는 길은 맞다. 글은 고치지 않았다. 26차의 reviewer에게 이름을 대어 말한다.

**무작위 표본이 그것을 가렸다.** 판정을 조인 `9d59a71` 뒤에 모든 조합을 돌리지 않았고, 표본 열둘은 그동안 통과했다. 그래서 표본을 뽑는 시험 셋의 모든 조합을 마지막 실행 **앞에** 한 번씩 돌린다(아래의 표).

**"모든 조합"도 그것을 가렸다.** `AEOS_PAIRS=all`은 조합을 모두 넣지만, 어느 경로가 한 scope에 들고 어느 차례로 오는지는 그때에도 뽑았다. 위의 셋째 줄(지움과 시작)은 macOS의 실행에서 네 줄이 빨갰고 같은 commit의 Linux 실행은 초록이었다. Linux에 그것이 없어서가 아니다: 경로의 차례를 정해 두면 Linux에서도 빨갛다. 그 열여섯 줄을 Linux에서 다섯 번 돌리니 80줄 가운데 4줄이 빨갛고, 다섯 번 가운데 세 번은 하나도 없었다. 그래서 `b1c99f1`부터 규칙이 차례를 정한다(`scopesFor`, 시험 파일 하나, 81줄을 더하고 9줄을 뺐다).

- 멈춘 명령은 journal을 남기고 그 뒤의 look이 그것을 끝낸다. 명령이 할 일이 없는 경로가 먼저 온다: 멈추는 것마다 그 앞에 경로가 있다.
- 모든 칸이 두 차례로 있다. 하나는 마지막에 멈춘 경로 뒤에 그런 경로가 다시 오고, 하나는 **멈춘 경로가 마지막이다**. 뒤의 것이 없으면 이 빨간 줄이 숨는다: 좁히기 전의 판정으로 첫 차례만 돌리니 초록이었다. 마지막 look 뒤에 옮긴 것이 있으면 시작 뒤에 Worker가 모두 묻기 때문이다.
- 그때에야 목록을 읽을 수 있는 directory의 경로는 제 scope를 가진다. 그런 이름 하나가 시작 뒤에 그 scope의 모두를 묻게 한다.
- journal이 그 차례대로 남지 않으면 시험이 실패한다.

좁히기 전의 판정은 이 규칙에서 돌린 두 번 모두 빨갛다(34줄 가운데 10과 6). **규칙이 정하지 않는 것**: 빨간 줄의 수는 같지 않다. 만진 것이 장부와 file system 시계의 같은 걸음에 들면 Worker가 묻고, 아니면 묻지 않는다. 차례는 이 둘뿐이고 scope를 나누는 법은 하나다. look이 보지 않은 채 멈추는 경로는 규칙이 처음에 둔 것뿐이다. revision이 실패하는 경로는 앞의 여덟 가운데 씨 1이 뽑는다. CI의 표본은 전과 같이 뽑고, 씨를 주면 전과 같이 되풀이된다.

**짝의 시험의 나머지 조건** (`cd8f104`). 빨간 줄을 하나씩 기다리지 않고, 그 판정의 조건을 모두 제 주석의 문장에 대어 보았다. 셋이 문장에 없는 것을 봐주었다. 셋을 빼고 Linux에서 모든 조합을 돌렸다(고쳐 본 사본).

| 봐주던 것 | 셋 없이 만난 것 | 이제 |
|---|---|---|
| 다른 이름의 충돌이 말 없이 끝났다 | 0 | 결함이다 |
| 그 경로의 충돌이 revision이나 실패한 `--theirs` 뒤에 말 없이 끝났다 | 0 | 두 쪽이 같지 않으면 결함이다 |
| revision 뒤에 보류가 말 없이 끝났다 | 192줄의 칸 624개. 모두 사용자가 그 파일을 옮기거나 지운 자리에 다른 PC의 파일이 놓인 것이다 | 그때만 지나간다. (`cd8f104`의 말에는 "624줄"이라고 적혀 있다. 줄은 192이고 624는 칸이다) |

가린 결함은 없었다. `TestThePairsTellAWaitThatEndedAlone`이 넷을 심고, 앞의 조건에서는 넷 모두 실패한다.

**matrix의 32칸은 통과 안에 있었다** (`cf5bb51`). `TestPlacementInterleavings`는 BL-333의 32칸을 세고 "OPEN, accepted by nobody, and no pass"라고 찍은 뒤 **통과했다**. 통과를 세면 그것도 세었고, `-v`가 없으면 그 말이 보이지 않는다. 이제 그 칸들은 제 줄 하나(subtest)이고 같은 말로 건너뛴다. 판정하는 것은 그대로다. 그 앞의 실행에서 이 시험의 통과 하나는 그 32칸을 안고 있다.

**조이지 않고 남긴 것.** 판정을 조금 바꾸어서는 되지 않는 줄이다. 무엇을 가릴 수 있는지만 적는다.

| 자리 | 가릴 수 있는 것 |
|---|---|
| `report23_test.go`의 표: 제자리의 파일이 보류로 보이는 것은 그 이름이나 대소문자만 다른 이름에 표시가 있으면 말하지 않는다 | 730172의 상태 |
| 걸음의 "말하지 않았다": 그 이름이 충돌이거나 같은 무리의 다른 이름이 답을 기다리면 묻지 않는다(1778) | 양쪽이 고친 충돌에서 명령이 덜 말한 것 |
| 실패한 `--theirs`의 경로는 견주지 않는다 | 그 순간의 저장이 아닌데 그 자리가 달라진 것 |
| 충돌인 이름에 directory가 서 있을 때의 `--mine`(705797) | 그 이름이 남는 까닭이 다른 것일 때 |
| 760865: directory가 없으면 나머지를 묻지 않는다 | 사용자가 아닌 것이 directory를 없앤 것 |
| 너무 많이 묻는 것은 세기만 한다 | 쓸데없는 물음. 여느 일은 `TestDecision42OrdinaryWorkAsksNothing`이 따로 본다 |
| matrix에서 staging을 건드린 칸의 남는 표시 | 물음 하나 |
| look의 오류, 남은 journal, 목록을 읽을 수 없는 directory의 내용 | 그 look이 말하지 않은 것 |
| 거절의 글에 "move "가 있으면 옮기라는 말로 읽는다 | 다른 말에 그 낱말이 든 것 |
| 옮기기의 시험은 실패한 걸음 뒤의 일을 look 하나 미룬다 | 돌지 않은 이력이다. 틀린 결과를 봐주는 것은 아니다 |
| matrix의 staging 일은 둘째 일과 복구에서 돌지 않는다. 적힌 까닭("답을 기다린다")은 결정 29 뒤로 맞지 않는다 | 돌지 않은 이력 |

### 규칙 8의 값

장부의 날짜를 만들어진 때에 대어 보는 것은 code 43줄을 더하고 10줄을 뺀 것이다(주석을 더하면 71과 14, 파일 다섯). 없으면 `touch`, 여느 복사, 되살린 `state.json`이 모두 (b)의 경우가 된다. 있을 때 (b)에 남는 것은 ADR-037의 표가 말한다. 이 대어 보기는 제 결함 셋을 만들었고, 그 셋은 ADR-037에 있다. **시각이 초 단위뿐인 file system은 시각을 적은 표로만 보였다**: 그런 곳에서 돌린 적이 없다. 만들어진 때를 말하지 않는 file system은 Linux의 `/proc`에서 물었다(`d8861a0`).

### 심은 결함

규칙 8과 25차의 고침을 하나씩 깨 보았다: Linux 23, macOS 21. system마다 그 system의 code만 깬다. 좁은 목록(`^Test(Decision44|NotAccepted|ARecord|StoredA|D31A)`)에서 돌리고, 산 것은 걸음의 시험과 9차–15차, 25차의 시험에도 대었다.

| system | 돌린 것 | 잡힌 것 | 산 것 |
|---|---|---|---|
| Linux (`0816fa9`) | 23 | 19 | 4. 넓은 목록에서도 살았다(첫째는 거기에 대지 않았다) |
| macOS (`0069ac3`) | 21 | 19 | 2. Linux는 둘 다 잡는다 |

Linux에서 산 넷은 모두 시험이 없던 것이다. 저마다 줄을 더했고, 그 줄이 그 결함을 잡는 것을 보았다. 제품은 바뀌지 않았다.

| 심은 결함 | 더한 시험 |
|---|---|
| 만들어진 때를 묻다가 실패하면 장부의 날짜를 믿는다 | `TestDecision44ALookThatCannotAskWhenTheRecordWasMade` (`d34278e`) |
| 만들어진 때를 말하지 않는 file system의 장부를 남의 것으로 친다 | `TestDecision44AFileSystemThatDoesNotSayWhenAFileWasMade` (`d8861a0`) |
| 기록이 "거기 아무것도 없었다"고 아는 기다리는 이름에 온 것을 묻지 않는다(바뀐 시각이 말하지 않을 때만 드러난다) | `TestDecision44WhatCameToANameWhereNothingWas` (`e0827c4`) |
| journal이 만들어진 때를 말하지 않으면 놓은 파일을 다른 파일로 친다 | `TestD31AFileOfItsUserWithTheNumberOfTheOneThatWasPutThere`의 줄 하나 (`e0827c4`) |

macOS에서 산 둘은 그 system에서 닿지 않는 길이다.

- "번호만 같으면 놓은 그 파일이다": APFS는 한 번 쓴 번호를 다시 주지 않는다. 그 줄은 macOS에서 까닭을 말하고 건너뛴다.
- "장부의 날짜가 만들어진 그때여도 된다"(`ledger.surveyed`의 가장 작은 걸음을 빼지 않는다): macOS에서는 쓴 시각을 만든 시각보다 앞으로 놓으면 만든 시각이 함께 물러나고, 둘이 같은 것을 제 것으로 친다. 걸음이 있는 Linux의 시계에서만 다른 결과가 된다.

### 마지막 code에서 돌린 것

제품의 마지막 commit은 `16e007e`다. 그 뒤의 commit은 시험과 기록이다. 건너뛴 것은 통과에 넣지 않는다. OPEN은 아무도 받아들이지 않은 상태이고 통과가 아니다.

| 무엇 | Linux container | macOS 27.0.1(둘째 Mac) |
|---|---|---|
| configsync 전체 (`cf5bb51`) | 11,996 통과, 231 건너뜀, 0 실패. `scripts/go-test.sh`의 두 명령: 2분 39초, 3분 47초 (processor 여섯, container) | 10,455 통과, 645 건너뜀, 0 실패. CI의 여덟 명령으로(아래) |
| cmd/worker, internal/worker (`cf5bb51`) | 289 통과, 1 건너뜀, 0 실패. cmd/worker 0.309초, internal/worker 4분 00초 | 292 통과, 0 건너뜀, 0 실패 |
| `-race` (`cf5bb51`) | **돌리지 않았다**: 그 container에 C linker가 없다. CI에도 `-race`는 없다 | 아래의 표 |
| 모든 조합, `TestWhatWaitsInTwoWays`(`AEOS_PAIRS=all`, 정한 차례, `cd8f104`) | 12,224줄 통과, 0 실패 | 10,876줄 통과, 0 실패 |
| 모든 조합, 다른 시험 둘(`AEOS_PAIRS=all`. 차례를 뽑지 않는다) | `0069ac3`: 700 통과, 46 OPEN, 0 실패 | `e0827c4`: 508 통과, 36 OPEN, 0 실패 |
| `TestDecision44WhatWasPutHere…` 마흔 번 (`cf5bb51`) | 800줄 통과, 0 실패 | 800줄 통과, 0 실패 |
| 정해 둔 무작위 범위 | 930001–942000, `0069ac3`: 12,000개 가운데 11,772 통과, 228 OPEN, 0 실패 | 950001–952000, `0816fa9`: 2,000개 가운데 1,975 통과, 25 OPEN, 0 실패 |

범위와 다른 시험 둘의 조합은 앞의 commit에서 돌았다. 그 뒤로 바뀐 시험 파일은 그 시험의 것이 아니거나, 걸음의 판정을 938358의 상태에서만 늦춘다. `cd8f104` 뒤의 `cf5bb51`은 `TestPlacementInterleavings`의 마지막 줄 하나다. 제품은 그대로다.

`-race`의 실행 (`cf5bb51`. 저마다 제 이름의 실행이다: 하나가 다른 하나의 통과가 아니다):

| 어디 | 무엇 | 결과 | 시간 |
|---|---|---|---|
| 첫째 Mac, 26.5.2, load 약 40 | configsync 전체 | **빨갛다.** 속도의 시험의 한 줄이 실패했고(아래), 제 한도 90분에 끊겼다: 시험 1,008개 가운데 795개가 끝났다(758 통과, 36 건너뜀, 1 실패). data race 0. 통과로 치지 않는다 | 90분에 끊김 |
| 둘 다 | internal/worker, cmd/worker | 돌리지 않았다 | - |
| 둘째 Mac, 27.0.1 | `TestTheProductsPaceAcrossTwoPCs` 혼자 | 7 통과, 0 건너뜀, 0 실패, data race 0 | 0분 38초 |
| 둘째 Mac, 27.0.1 | configsync 전체 | **빨갛다.** 시험 1,008개가 모두 끝났고(964 통과, 41 건너뜀, 3 실패. 안의 줄까지 10,436, 647, 3), 실패한 셋은 PATH의 것이다(아래). data race 0. 통과로 치지 않는다 | 54분 23초 |
| 둘째 Mac, 27.0.1 | PATH 때문에 빨갰던 셋 혼자 | 3 통과, 0 건너뜀, 0 실패, data race 0 | 2초 |

`-race` 전체의 두 실행을 나란히 놓으면: 첫째 Mac에서 끝나지 않은 213개는 둘째 Mac에서 모두 끝났고 통과했다. 둘째 Mac에서 `gitleaks`가 PATH에 없어 건너뛴 다섯(`TestAFailingWorkerTakesOnePlace`, `TestThePlacesOfALongFault`, `TestTheStoreTakesWhatAWorkerSends`, `TestWhatGoesOfAnotherWorkerIsSentAgain`, `TestWhatLostItsPlaceIsSentAnew`)과 빨간 셋은 첫째 Mac에서 통과했다. 두 곳 모두에서 건너뛴 36개는 `-race`로 본 적이 없다. 이것은 race detector가 어느 시험을 보았는지를 말할 뿐이고, 한 실행이 다른 실행을 초록으로 만들지 않는다. 첫째가 끊겼을 때 돌고 있던 여덟 줄은 시작한 지 14–51초였고 시험은 끝까지 이어서 끝나고 있었다: 멈춰 선 것은 보이지 않았다.

**세는 법.** 조합과 범위는 들여 쓴 줄만 센다(`^ +--- PASS`): 시험 자신의 줄은 세지 않는다. 그래서 output의 `--- PASS`를 모두 세면 명령의 수만큼 많다. 전체 시험은 시험 자신의 줄까지 센다(`^ *--- PASS`).

OPEN인 걸음을 상태마다 센 것이다. 걸음 하나는 한 줄에만 있다.

| 상태 | Linux | macOS |
|---|---|---|
| 항목 20: revision이 새 이름을 다른 철자로 이미 지녔다 | 80 | 4 |
| 항목 20: 새 이름의 directory가 전부터 revision의 파일이었다(철자는 어느 것이든) | 74 | 9 |
| 항목 20: 새 이름이나 그 위의 directory의 이름을 이 PC의 다른 새 것이 다른 철자로 지닌다(가르는 volume에서만) | 39 | 0 |
| 항목 20: 새 이름의 directory가 그 뒤에 revision에서 다른 철자가 되었다(936607) | 22 | 7 |
| 항목 20: 새 이름의 directory가 그 뒤에 revision의 파일이 되었다 | 9 | 2 |
| 707327 | 4 | 3 |
| 모두 | 228 | 25 |

(b)–(e)와 틀린 말(730172, 731922, 781291/781690, 213582046985284)은 범위에서 0이다. 걸음은 시계도, `state.json`의 날짜도, 만들어진 시각을 지니는 사본도 만들지 못한다: **0은 드물다는 뜻이 아니다.** 그것은 제 시험이 그대로 말한다.

전체 시험에서 건너뛴 까닭:

| 까닭 | Linux | macOS |
|---|---|---|
| OPEN: 아무도 받아들이지 않은 상태. 통과가 아니다 | 20 | 18 |
| 도구가 없다: `gitleaks`, `jq`, 만들어진 시각을 지니는 `cp` (CI는 `gitleaks`를 설치한다. macOS의 실행에서는 셋이 모두 돌았다) | 9 | 0 |
| 대소문자를 가르는(가르지 않는) volume에만 있는 이력 | 88 | 561 |
| 이 file system이나 system이 하지 못하는 것: 시각을 놓기, 번호를 다시 주기, 권한으로 막기 | 15 | 16 |
| 그 칸에는 그런 상태가 없다: 없는 경계, 앞의 칸과 같은 disk, 이름이 없는 것, 한 번만 도는 것 | 100 | 50 |
| 모두 | 232 | 645 |

**빨갰던 것.** 다시 돌려 초록으로 만든 것은 없다. 시험이나 제품을 고친 것은 그 뒤의 commit에서 돌렸다.

| 실행 | 무엇이 빨갰나 | 까닭 |
|---|---|---|
| Linux, `9d59a71`, 가까운 시험 | 1,675 통과, 2 실패(한 줄), 63 건너뜀 | 제품: 놓은 것과 장부가 시계의 같은 걸음에 쓰였다. `8538d0f` |
| Linux, `8538d0f`, 표 하나를 마흔 번 | 800줄 가운데 8줄 | 제품: 장부를 만들고 쓰는 사이에 시계가 한 걸음 갔다. `16e007e` |
| macOS, `9d59a71`, 가까운 시험 | 1,576 통과, 2 실패(걸음 216), 99 건너뜀 | 판정. `78f8fb2` |
| macOS, `0816fa9`, 가까운 시험 | 1,578 통과, 2 실패(짝의 한 줄), 106 건너뜀 | 판정. `d8861a0` |
| Linux, `d34278e`, 936001–939000 | 걸음 938358 | 판정. `0069ac3`. 그 뒤 범위 전체를 처음부터 다시 돌렸다 |
| macOS 26.5.2, `cf5bb51`, configsync 전체, `-race` | `TestTheProductsPaceAcrossTwoPCs/4`: 27.87초, 한도 27.6초 | 아래. 고친 것은 없다 |
| macOS 27.0.1, `cf5bb51`, configsync 전체, `-race` | 시험 셋 | 그 실행의 PATH에 go가 없었다. 아래 |
| macOS, `e0827c4`, 모든 조합 | 8,596 통과, 4 실패, 36 OPEN | 판정. `2216f65`. 같은 판정의 Linux 실행(`0069ac3`: 9,948 통과, 46 OPEN, 0 실패)은 차례를 뽑은 운으로 지나갔다: 위의 "모든 조합도 그것을 가렸다" |

**`-race`에서 빨간 줄 하나: `TestTheProductsPaceAcrossTwoPCs/4`.** 첫째 Mac에서 configsync 전체를 `-race`로 돌리는 동안(`cf5bb51`, load 약 39) 실패했다: 저장에서 다른 PC까지 27.87초, 한도 27.6초(ADR-037 결정 C의 표에서 가장 느린 줄). data race는 그 줄에 없다. **빨간 채로 둔다.** 한도도 시험도 바꾸지 않았다.

| 같은 줄, 같은 commit | 걸린 시간 |
|---|---|
| 첫째 Mac, `-race`, 전체, load 약 39 | **27.87초, 빨갛다** |
| Linux, `-race` 없음, 마지막 실행 | 24.18초 |
| 둘째 Mac, `-race` 없음, 마지막 실행 | 24.37초 |
| 둘째 Mac, `-race`, 이 시험 혼자(둘째 측정이다. 첫째의 통과가 아니다) | 24.34초 |

*0.27초가 어디로 갔는가.* **빨간 그 한 번의 안은 보지 못했다**: 그 log는 합만 적고 look의 때를 적지 않는다. 그래서 look의 때를 찍는 줄만 시험에 더한 사본(저장소에 없다)으로 그 줄을 같은 Mac에서, 그 빨간 실행이 아직 도는 동안(load 36–70) 144번 돌렸다. 그 절반은 받는 PC의 look이 가장 늦게 오는 때에 맞추었다. 아래는 **사본에서 본 것이고 빨간 실행에서 본 것이 아니다.**

| 토막 | 표의 값 | 144번 |
|---|---|---|
| 찾는 look, 앞 look 뒤 | ≤ 4.8초 | 4.79–4.84 |
| 보내는 look, 찾은 look이 끝난 뒤 | ≤ 16초 | 13.92–15.93 |
| 도착한 뒤에 시작한 받는 look의 수 | 1 | 언제나 1 |
| 그 look, 그 PC의 앞 look 뒤 | ≤ 4.8초 | 4.78–6.22. 4.9초를 넘은 것은 50번이고 그 가운데 49번은 도착한 지 0.6초 안에 시작했다: 시험이 두 PC의 물음에 lock 하나를 주어서, 한 PC가 보내는 동안 다른 PC의 물음이 기다린다 |
| look들의 일을 더한 것 | 2초 | 1.25–6.15 |

144번 가운데 **13번이 27.6초를 넘었다**(가장 긴 것 29.27초. 30초를 넘은 것은 없다). 가장 긴 넷에서 기다림은 표와 같고 일이 5.8–6.0초다: 보내는 데 3.5–4.0초, 적용하는 데 1.9–2.2초. 표가 세는 것보다 look이 하나 더 든 것은 없다. ADR-037은 그 표 아래에 look이 오래 걸리면 그만큼 더해진다고 적고 있다. 이 사본에 따르면 길어진 것은 기계의 일이고 제품의 look이 아니다.

**둘째 Mac의 `-race` 전체에서 빨간 셋.** `TestR21WhatIsLookedAtIsTold`, `TestReport25WhateverOpensANameSaysWhyItDoesNotWait`, `TestR15AFunctionThatCannotFailAsksNothingThatCan`이 `go list: exec: "go": executable file not found in $PATH`로 실패했다: 그 실행의 script가 PATH에 go를 두지 않았다. 셋은 source를 읽는 시험이다. 그 실행은 빨간 채로 두고, 셋만 PATH를 두고 `-race`로 따로 돌린 것은 제 이름의 실행이다(통과).

**macOS의 CI 명령이 걸린 시간** (`cf5bb51`, processor 셋, 둘째 Mac. GitHub의 runner가 아니다):

| 명령 | 결과 | 시간 |
|---|---|---|
| `^TestDecision44` | 640 통과, 1 건너뜀, 0 실패 | 1분 39초 |
| `^Test[A-C]` | 1,998 통과, 24 건너뜀, 0 실패 | 1분 55초 |
| `^Test[D-S]` | 1,375 통과, 68 건너뜀, 0 실패 | 2분 41초 |
| 나머지 | 1,110 통과, 57 건너뜀, 0 실패 | 1분 54초 |
| `reviews`의 첫째 | 2,003 통과, 13 건너뜀, 0 실패 | 1분 42초 |
| `reviews`의 둘째 | 1,527 통과, 118 건너뜀, 0 실패 | 1분 47초 |
| `walks`의 첫째 | 1,313 통과, 300 건너뜀, 0 실패 | 1분 41초 |
| `walks`의 둘째 | 489 통과, 64 건너뜀, 0 실패 | 2분 14초 |

**이름마다 한 번** (`cf5bb51`). `go test -list`의 이름을 CI의 명령에 대었다(`ci_names.py`): macOS의 1,008개와 지어낸 25개가 두 system에서 저마다 정확히 한 명령에 든다. macOS의 여덟 명령은 31, 200, 133, 110, 206, 257, 56, 15다. 이름을 이은 것의 sha256은 `e0ee1f1fb2b5deae`로 시작한다. 위의 실행에서 **실제로 돈 이름**도 그렇다: macOS 1,008개, Linux 1,009개(540과 469. 하나는 Linux에만 있는 `TestR13AnErrorOfStatxIsNoAnswer`), 두 번 돈 것과 빠진 것이 없다. 나누기 앞의 commit `d9e072a`의 시험은 하나를 빼고 모두 있다: `TestTheWalksLetOffAMoveThatNoLookCanTell`, 위에서 없앤 것이다.

**CI run 53104484803 (`cf5bb51`, 첫 시도)**: 나눈 뒤의 첫 run이고 여덟 job이 모두 통과했다. 시간은 `ci_times.py`가 읽은 것이다.

| job | `d2b959a` 52993966359, 초록 | `d9e072a` 53060511062, 빨강 | `cf5bb51` 53104484803, 초록 | 제한 |
|---|---|---|---|---|
| linux (go, web, docs) | 7분 35초 | 11분 15초, 끊김 | 15분 31초 | 25분 |
| linux (integration) | 23분 40초 | 30분 41초 | 24분 14초 | 55분 |
| macos (configsync) | 12분 40초 | 15분 27초 | 17분 02초 | 30분 |
| macos (configsync, reviews) | 8분 03초 | 7분 27초 | 8분 36초 | 20분 |
| macos (configsync, walks) | 7분 36초 | 9분 36초 | 6분 42초 | 20분 |
| macos (go) | 8분 16초 | 8분 18초 | 8분 24초 | 20분 |
| linux (e2e), linux (compose) | 2분 13초, 1분 14초 | 2분 27초, 1분 13초 | 2분 36초, 1분 12초 | 10분, 15분 |

configsync의 명령 가운데 가장 긴 것(Go의 제한은 명령마다 10분):

| job | `d2b959a` | `d9e072a` | `cf5bb51` |
|---|---|---|---|
| linux (go, web, docs) | 5분 52초 (명령 하나) | 10분 00초에 끊김 (하나) | 5분 42초 (둘: 2분 54초, 5분 42초) |
| linux (integration) | 4분 31초 (하나) | 8분 12초 (하나) | 3분 28초 (둘: 1분 35초, 3분 28초) |
| macos (configsync) | 5분 58초 (둘) | 8분 58초 (둘) | 4분 50초 (넷) |
| macos (configsync, reviews) | 3분 41초 (둘) | 3분 14초 (둘) | 3분 54초 (둘) |
| macos (configsync, walks) | 3분 36초 (둘) | 4분 46초 (둘) | 3분 19초 (둘) |

Go의 10분에 가장 가까운 package는 이제 나누지 않은 `internal/configrepo`다(macOS 6분 40초, 66%). job의 제한의 절반을 넘긴 것은 둘이다: linux (go, web, docs) 62%, macos (configsync) 56%. 세 commit은 시험의 수도 다르다: 시간의 차이가 나눈 것만의 효과는 아니다. 나누기만으로 시험이 빨라지지는 않는다.

시험의 범위: CI의 log에는 명령과 시간만 있고 시험의 이름은 없다. log에 찍힌 명령은 `ci.yml`과 `scripts/go-test.sh`의 것이고, 이름을 대어 본 것(위의 "이름마다 한 번")이 바로 이 명령들이다. CI에서 어느 이름이 돌았는지를 log로 직접 본 것은 아니다.

## 리뷰 24차 (`b0c4ed9`, 2026-12-30)

구현한 agent의 자체 검증이고 **독립 리뷰가 아니다**. 이 수정(`3e3a5fc`, `4994638`, `06e4036`, `c20f26b`, `26c6e9b`, `a4cd381`, `02c7279`, `644beed`, `b0310fd`, `91f076e`)을 본 reviewer는 아직 없고, 여기서 닫은 finding도 없다.

| reviewer | 판정 | 무엇 |
|---|---|---|
| Antigravity CLI | `b0c4ed9`에 **FAIL** | 새 지적 R24-H1(high), R24-M1, R24-M2(medium), R24-L1, R24-L2, R24-L3(low). 열린 채인 것: R12-M1 (b), R17-M2, R9-M4. 닫은 것: R23-H1, R23-H2, R23-H3, R23-M1, R23-M2, R23-L1, R23-L2 |
| Claude(새 문맥) | `b0c4ed9`에 **FAIL** | 새 지적 M24-1, M24-2(medium), L24-1, L24-2(low). 열린 채인 것: R9-M4. 닫은 것: M23-1, M23-2, L23-1, L23-2 |

심각도는 그 보고의 것이고 고치지 않았다. 무엇을 왜 고쳤는지, 23차가 바꾼 전제와 그것에 기대는 자리의 표, 버린 길, 값은 [ADR-037](../../../docs/adr/ADR-037.md) "24차 리뷰의 지적과 규칙"에 있다.

### 고치기 전에: 걸음을 넓히고 어느 씨가 무엇을 찾는지 보았다

23차의 걸음은 네 지적 가운데 하나도 찾지 못했다. 묻지 않았거나 만들지 않은 것이 있었다. 제품 code를 고치기 앞에 걸음에 넣은 것: 기다리는 이름의 **아래**로 옮긴다(목록을 다시 읽을 수 있게 된 directory, 표시된 directory), 풀고 나서 look 없이 옮긴다, 명령이 어느 걸음에서 실패하거나 멈추거나 기록을 쓰지 못한다(hard link가 있는 채로), 읽을 수 없는 여느 파일, **대소문자를 가르지 않는 volume**(전에는 Linux에서만 돌았다). 같은 씨가 전의 걸음과 다른 이력이 되었다.

그 걸음 4,000개(씨 1–4000, Linux)를 `b0c4ed9`의 제품 code, 고침을 모두 넣은 것, 고침을 하나씩 뺀 것에서 돌렸다. 여기의 고침은 **시제품**(저장소 밖의 사본)이다. 어느 씨가 결함을 찾았다는 것은 셋이 다 참이라는 뜻이다: `b0c4ed9`에서 실패하고, 고침을 모두 넣으면 통과하고, 그 고침만 빼면 다시 실패한다.

| 결함 | 찾은 씨 |
|---|---|
| R24-H1 | Linux에서는 나올 수 없다(대소문자를 가르지 않는 volume이 든다). macOS에서 `b0c4ed9`의 걸음 700개(씨 1–700)를 돌렸고 이것을 찾은 씨는 없다. 표 시험 `TestR24ADirectoryAtANameIsNotItsFile`이 찾는다 |
| R24-M1 | 1524 |
| M24-1 | 스물아홉: 196, 234, 269, 700, 742, 767, 795, 803, 931, 1146, 1454, 1709, 1826, 2057, 2145, 2472, 2528, 2577, 2717, 2811, 2849, 3050, 3126, 3243, 3440, 3512, 3519, 3674, 3677 |
| M24-2 | 열여섯: 34, 337, 367, 864, 908, 1162, 1164, 1495, 1575, 2040, 2042, 2257, 3061, 3605, 3693, 3999 |
| R24-L1 | 스물: 119, 422, 816, 945, 1204, 1823, 1873, 2003, 2130, 2567, 2672, 2766, 2963, 3052, 3254, 3270, 3337, 3703, 3879, 3949 |
| 표시된 directory 아래(고친 agent가 찾았다) | 걸음은 찾지 못했다: Linux의 씨 1–8000에 없다. 표 시험 `TestReport24WhereAFileOfTheScopeMayBeMoved`와 `TestReport24ARemovalIsAskedAboutOnce`가 찾는다 |
| 읽을 수 없는 둘째 이름(고친 agent가 찾았다) | 3358, 3508. 시제품에는 이 고침이 없어 거기서도 실패했다. 마지막 code에서는 둘 다 통과한다 |

`b0c4ed9`에서는 4,000개 가운데 68개가 실패했다. 하나씩 빼어 갈라 보면 예순여섯이 위의 표에 있고(1 + 29 + 16 + 20), 나머지 둘이 3358과 3508이다.

### 더 찾은 것

어느 reviewer도 보고하지 않은 것이다. 고친 agent가 찾았다.

| 무엇 | 어떻게 찾았나 | `72c3912` | main | 시험 |
|---|---|---|---|---|
| 표시(`uncertain`)가 있는 directory 아래로 옮기고 rename으로 저장하면, Worker가 도는 동안에도 지움만 나갔다 | "파일이 어디로 갈 수 있는가"를 자리 29 × 이력 16으로 만든 표 | 같다 | 표시가 없다. 가장 가까운 이력에서는 둘 다 나간다 | `TestReport24WhereAFileOfTheScopeMayBeMoved`, `TestReport24ARemovalIsAskedAboutOnce`. 걸음은 찾지 못했다(위의 표) |
| 보류된 파일의 둘째 이름을 look이 읽지 못하는 동안 첫 이름을 지우고, 다시 읽을 수 있게 하면 보류되던 내용이 나갔다 | 넓힌 걸음(씨 3358, 3508). 고침을 모두 넣은 시제품에서도 실패했다 | 같다 | 나간다 | `TestReport24AnotherNameThatCannotBeRead` |

첫째의 남은 것, 곧 Worker가 **멈춘 동안** 옮기고 고친 것은 닫지 못했다(ADR-037 한계 28 (사)). 닫으려면 표시가 붙을 때 그 아래에 무엇이 있었는지를 장부에 적어야 하고, 그것은 새 저장 형식이다. 2026-12-30에 소유자에게 물었다 (그 뒤의 답: [소유자 결정 39](../../audits/2026-12-30_OWNER_DECISION_39.md)와 보충). `TestTheLimitsOfDecision38AsTheyAre`에 "no decision"으로 지금의 동작 그대로 있다.

셋째는 고치지 않고 적었다. 도는 동안 `q.md`를 기다리는 이름으로 옮기고, look이 지나갈 때 `q.md`에 다른 것이 있었고, 그것을 치우면 지움만 나간다. 두 꼴이다(ADR-037 한계 28 (아)와 (자)). 보류된 이름 위로 옮긴 것은 main `603b33a`도 지움만 내보낸다. 그 다른 철자나 그 아래로 옮긴 것은 main에서 지움과 새 파일이 함께 나가고 **이 PR에서 지움만 나간다**: 옮긴 자리마다의 표가 ADR에 있다. 고친 agent는 처음에 보류된 이름 위로 옮긴 것만 재고 "이 PR이 만든 것이 아니다"고 조정 agent에게 보고했고, 나머지 자리를 재고 고쳐 보고했다. 조정 agent가 (아)를 닫는 조건 하나를 넣으라고 했고, 사본에서 그가 든 해를 먼저 시험하자 여느 지움 둘을 물었다. 그래서 그가 정한 대로 넣지 않았다. (자)에는 새 규칙이 든다. 둘 다 BL-318에 있다. 2026-12-30에 소유자에게 물었다 (그 뒤의 답: [소유자 결정 39](../../audits/2026-12-30_OWNER_DECISION_39.md)와 보충).

걸음은 이 이력을 전부터 만들었지만 묻지 않았다: `q.md`에 무엇이든 놓이면 그 물음을 통째로 거두었다. 이제 look이 지나간 그 두 꼴만 거두고 이름을 붙여 센다. look이 지나가지 않았거나, 이미 물은 뒤이거나, directory만 있다 없어진 것은 묻는다(`TestTheWalksAskWhereSomethingElseStoodAtTheOldName`: 꼴마다 Worker가 잊게 하면 걸음이 잡는다).

고치다가 만들고 고친 것도 있다. 둘째의 첫 고침은 대소문자를 가르지 않는 volume에서, 다른 이름이 하나 더 있는 기다리는 `d/H.md`를 revision의 `d/h.md`의 "둘째 이름"으로도 읽었다: `d/h.md`가 `uncertain`이 되고 어느 명령도 끝내지 못했다. commit하기 앞의 전체 실행(macOS)에서 걸음이 찾았다(씨 184186038454288, `b0c4ed9`는 통과한다). 기다리는 파일 자신이므로 묻지 않는다: `TestReport24AnotherCaseOfAWaitingFileIsNoSecondName`(고침이 없으면 macOS에서 여섯 줄이 모두 실패한다). 그 고침이 또 하나를 만들었다: revision의 directory 자리에 symbolic link가 있으면 철자를 물을 수 없고, 그 look 전체가 실패했다. commit `4994638`의 전체 실행(Linux)에서 있던 시험 셋이 잡았다(`TestNothingIsDoneThroughALink`, `TestR17AKnownNameBelowWhatIsNoDirectory`, `TestR19AFileRemovedElsewhereIsHeldWhateverHidesIt`: 28줄 실패). `06e4036`이 고쳤다: 다른 철자임을 **아는** 때만 뺀다. `4994638`의 실행은 결과로 세지 않는다.

둘째에 따라 status의 글 하나를 고쳤다: 읽을 수 없는 동안 그 이름은 `uncertain`으로 보이는데 "no plain file"이라고만 했다. 이제 "no plain file or cannot be read"다. 다시 읽을 수 있고 내용이 revision의 것이면 표시가 저절로 끝난다.

### 새 시험을 앞의 code에 넣어 본 것

새 시험을 `b0c4ed9`와 `72c3912`의 제품 code에 넣어 돌렸다. 거기 없는 이름만 바꿔 적었다.

칸은 통과한 줄 / 실패한 줄이다(가장 안쪽의 줄만 센다). 아래의 표는 `06e4036`의 시험이고 거기서는 모두 통과한다: Linux 969, macOS 465. `c20f26b`와 `26c6e9b`에서 더하거나 줄이 는 시험은 다음 표에 있다.

| 시험 | `b0c4ed9`, Linux | `72c3912`, Linux | `b0c4ed9`, macOS | `72c3912`, macOS |
|---|---|---|---|---|
| `TestDecision38ACommandEndsNoOtherHold` | 32 / 0 | 31 / 1 | - | - |
| `TestDecision38ACommandThatFailsChangesNoHold` | 348 / 72 | 299 / 27 | - | - |
| `TestReport23ARemovalInTheLookThatListsADirectoryAgain`(고친 기대) | 0 / 1 | 0 / 1 | 0 / 1 | 0 / 1 |
| `TestReport23AddADirectoryWithLinks`(고친 시험) | 0 / 1 | 0 / 1 | 0 / 1 | 0 / 1 |
| `TestReport23WhatACommandNames`(고친 글) | 2 / 1 | 1 / 2 | 건너뜀 | 건너뜀 |
| `TestR24ADirectoryAtANameIsNotItsFile`(R24-H1) | 30 / 0 | 8 / 22 | 22 / 8 | 16 / 14 |
| `TestReport24ADirectoryWhereAFileWasInConflict`(R12-M1 (b)) | 3 / 0 | 1 / 2 | 3 / 0 | 1 / 2 |
| `TestReport24ARemovalIsAskedAboutOnce`(M24-2) | 0 / 3 | 0 / 3 | 0 / 3 | 0 / 3 |
| `TestReport24AddAllAsksAgainOfWhatIsLeft`(R24-L1) | 0 / 1 | 0 / 1 | 건너뜀 | 건너뜀 |
| `TestReport24AddOfAnotherNameThatNoLookHasSeen`(R24-M1) | 3 / 9 | 6 / 6 | 2 / 6 | 2 / 6 |
| `TestReport24AnotherCaseOfAWaitingFileIsNoSecondName`(이웃) | 6 / 0 | 6 / 0 | 6 / 0 | 6 / 0 |
| `TestReport24AnotherNameThatCannotBeRead` | 0 / 4 | 0 / 4 | 0 / 4 | 0 / 4 |
| `TestReport24ResolvedAndMoved`(M24-1) | 16 / 4 | 20 / 0 | 16 / 4 | 20 / 0 |
| `TestReport24TwoNamesThatCannotBeReadForAWhile`(이웃) | 4 / 0 | 4 / 0 | 4 / 0 | 4 / 0 |
| `TestReport24WhatIsNotAskedAbout`(이웃) | 14 / 0 | 14 / 0 | 14 / 0 | 14 / 0 |
| `TestReport24WhatIsNotHereIsSaidToBeNotHere`(L24-2) | 0 / 1 | 0 / 1 | 0 / 1 | 0 / 1 |
| `TestReport24WhereAFileOfTheScopeMayBeMoved`(M24-2, 표시된 directory 아래) | 386 / 78 | 291 / 173 | 258 / 78 | 238 / 98 |
| `TestTheLimitsOfDecision38AsTheyAre` | 44 / 2 | 37 / 7 | 32 / 2 | 31 / 2 |

`TestDecision38ACommandThatFailsChangesNoHold`의 줄 수가 build마다 다른 것은 실패시킬 걸음의 수가 다르기 때문이다.

`c20f26b`의 새 시험과 줄이 는 시험이다. `c20f26b`에서는 모두 통과한다: Linux 322, macOS 217.

| 시험 | `b0c4ed9`, Linux | `72c3912`, Linux | `b0c4ed9`, macOS | `72c3912`, macOS |
|---|---|---|---|---|
| `TestReport24ADecidedRemovalAndWhatComes` | 24 / 12 | 29 / 7 | - | - |
| `TestReport24ADecidedRemovalGoesWithTheNewName`(705599) | 0 / 1 | 1 / 0 | - | - |
| `TestReport24MineOfOneOfTwoDirectories` | 1 / 0 | 0 / 1 | - | - |
| `TestReport24MineWhereNothingIs` | 20 / 0 | 15 / 5 | 17 / 1 | 17 / 1 |
| `TestReport24MineWhereNothingIsInTheSharedDirectory` | - | - | 1 / 0 | 1 / 0 |
| `TestReport24MineWhereNothingIsThatFails` | 1 / 0 | 1 / 0 | 0 / 1 | 0 / 1 |
| `TestR24WhatIsKnownOfAFileThatIsGone` | 154 / 54 | 102 / 106 | 114 / 42 | 108 / 48 |
| `TestTheLimitsOfDecision38AsTheyAre` | 53 / 2 | 47 / 8 | 39 / 2 | 39 / 2 |

통과하는 줄은 달라지지 않아야 하는 이웃이거나 한계를 지금대로 적은 것이다.

### 기대를 바꾼 있던 시험

- `TestReport23ARemovalInTheLookThatListsADirectoryAgain`은 M24-2가 적는 것을 **옳은 것으로** 적고 있었다: 목록을 다시 읽을 수 있게 된 바로 그 look에 지운 `k.md`는 묻지 않고 나간다. 그때의 까닭은 "directory가 다시 읽힌 것은 아무것도 온 것이 아니다"였다. 틀렸다. 그 look은 안의 파일을 모두 처음 보고, 그 가운데 어느 것이 옮겨 온 `k.md`인지 가를 것이 없다. 지움을 보내면 다른 PC가 내용을 잃을 수 있고, 한 번 묻는 것은 명령 하나의 값이다. 그래서 이제 `k.md`를 한 번 묻고, `--mine` 하나로 나가며, **그다음 look에서 지운 `l.md`는 묻지 않고 나간다**를 본다.
- `TestReport23AddADirectoryWithLinks`(R24-L3)는 link가 기다리는 파일의 것이 아니어서 R23-L2를 보지 않았다. 이제 기다리는 파일의 link다: look 앞에는 거절되고 아무것도 바뀌지 않으며, look 뒤에는 그 이름만 제 파일이 된다.
- `TestReport23WhatACommandNames`의 `--theirs H.md` 줄: 거절인 것은 같고 글이 달라졌다. 전에는 "it is held back"이었고 이제 놓지 않는 까닭과 기다리는 이름(`h.md`)을 말한다. 보류가 그대로인지도 본다.
- `TestDecision38ACommandThatFailsChangesNoHold`에 look이 아직 보지 않은 hard link와 명령 둘을 더했고, 실패한 명령 뒤에 link가 그대로인지도 본다.

### 고친 걸음의 물음

걸음의 물음(`r29_walk_test.go`)을 바꾼 것과 까닭이다. 덜 묻게 된 것마다, 바로 곁의 진짜 결함을 심으면 그래도 잡는다는 시험이 `r29_judge_test.go`에 있다.

| 무엇 | 까닭 | 곁의 결함을 심은 시험 |
|---|---|---|
| 덜: 명령 뒤에 같은 이름의 다른 철자가 새로 정할 것이 되었으면 "나간다"를 묻지 않는다(씨 1778) | 명령이 끝낸 뒤에 생긴 일이다 | 새로 정할 것이 없을 때 |
| 덜: 다른 곳의 둘째 이름은 목록을 읽을 수 없는 directory 안의 것에 대해 아무 말도 하지 않는다(1145) | status는 거기서 보류를 말할 수 없다 | 그 directory를 읽을 수 있을 때 |
| 덜: 읽을 수 없는 파일을 새 이름으로 옮겼고 그 이름에서 아무것도 기다리지 않으면 지움이 나간다 | "승인을 기다리는 것" 20의 (b)이고 소유자 결정 36 ■ 2-2의 것이다 | 그 이름이 보류일 때. **처음 고친 물음은 이것을 숨겼고 심은 시험이 잡았다** |
| 덜: 이미 나열한 directory에 새로 생긴 파일은 `add --all`이 놓는다(216, macOS) | 여느 새 파일이다 | 나열하지 못한 directory일 때 |
| 덜: 대소문자를 가르지 않는 volume에서 `h.md`를 적은 명령은 `H.md`로 있는 그 파일도 놓는다(183, 192, macOS) | 한 파일이다 | 가르는 volume일 때 |
| 덜: 걸음의 끝에 기다리는 것을 손으로 밖에 옮기는 것은 `add --all`이 "옮기라"고 한 때만이다(1246, 1198, 1724) | 명령이 말하는 길을 그대로 밟는다 | `TestTheWalksMoveOutWhatTheCommandSays` |
| 덜: directory의 목록을 읽을 수 없는 동안에도 그 안의 hard link를 안다. 멈춘 명령은 다음 look 뒤에 판정한다. `--theirs`가 다루는 이름의 link는 갈라져도 된다 | 그 순간에는 볼 수 없거나 아직 끝나지 않았다 | link가 갈라진 채 남을 때 |
| 묻지 않는다: Worker를 다시 시작한 뒤 표시된 directory 아래의 것 | 한계 28 (사)다. 닫지 못했고 물었다 | 도는 동안일 때 |
| 묻지 않는다: rename으로 저장하고 look 전에 옮긴 것 | 한계 28 (다)다. 23차부터 그랬다 | look이 보았을 때 |
| **더**: `q.md`에 다른 것이 놓여도 묻는다. 거두는 것은 한계 28 (아)·(자)의 두 꼴뿐이다 | 전에는 무엇이든 놓이면 묻지 않았다. 그래서 (아)·(자)를 걸음이 아니라 손으로 찾았다 | `TestTheWalksAskWhereSomethingElseStoodAtTheOldName` |
| 덜: 제 이름으로 기다리던 파일을 완전히 다른 이름으로 옮기면 나간다(5256): `m/s.md/s.md`에서 `m/S.md`로. 전에는 둘째 이름(hard link)만 그렇게 보았다 | 결정 38 ■ 2의 ①이다. status가 옛 이름을 기다린다고 말했고, 기다리는 어느 이름도 새 이름을 덮지 않을 때만이다. `72c3912`와 `b0c4ed9`도 같다 | 옛 이름의 말을 Worker가 앞서 잃었을 때 |
| 덜: `q.md`에 새로 둔 파일이 나간 것은 지움이 아니다(255 등 열여덟) | 여느 저장이다. 앞의 줄을 고치다가 물음이 넓어져 드러났다 | `TestTheWalksAskWhereSomethingElseStoodAtTheOldName` |
| **더**: 됐다고 말한 명령이 정말 했는가, 실패한 명령이 보류나 link를 바꾸었는가, 멈춘 뒤 link가 갈라졌는가, 양쪽이 고친 내용이 어디로 갔는가, `--mine q.md`가 `q.md`를 옮긴 것까지 놓지 않는가 | R24-M1과 M24-1이 걸렸어야 하는 물음이다 | 저마다 있다 |

### 마지막 걸음의 열

`06e4036`에서 쓴 적이 없는 씨로 걸음을 돌렸다: Linux 700001–712000에서 11,996 통과 4 실패, macOS 720001–722000에서 1,994 통과 6 실패. 그 위의 전체 실행은 통과했다(Linux configsync 8,538, macOS 7,402). **그 실행들은 이 PR의 결과로 세지 않는다**: 뒤에 제품 code가 바뀌었다. `-race`와 mutation은 그때 돌리기 전에 멈췄다. 열을 모두 모은 뒤에 가르고 한 번에 고쳤다. 어느 reviewer도 이것을 보고하지 않았다.

| 씨 | volume | 가장 짧은 이력 | 무엇인가 | 다른 build |
|---|---|---|---|---|
| 705599 | Linux | `h.md`에서 양쪽이 만나 충돌한다. `H.md`로 옮긴다. look. `--mine h.md`. 그 파일에 `d/H.md`라는 둘째 이름을 준다. look. `add --all` | **이 PR의 회귀**, 잃는 것은 없다. 이미 정한 지움을 또 묻고, 그래서 뒤의 명령이 끝나지 않는다. ADR의 (a) | `b0c4ed9`도 같다. `72c3912`와 main은 묻지 않는다 |
| 720481, 720848, 720901, 721524, 721860 | macOS | 예(721524): `h.md`를 `H.md`로. 다시 시작. `k.md`를 고치고 `K.md`로 | **이 PR의 회귀**, 잃는 것은 없다. 고친 파일이 대소문자만 다른 이름으로 여기 있는데 지움으로 묻고, `--mine`도 받지 않아 나갈 길이 없다. ADR의 (b) | `b0c4ed9`는 셋(720901, 721524, 721860)에서 그렇고 둘은 통과한다(24차의 수정이 넓혔다). `72c3912`와 main은 묻지 않는다 |
| 720419 | macOS | `d`를 `D`로. look이 멈춘다. `D/k.md`를 지운다 | 묻는 것은 한계 29의 값이다. **물어 놓고 `--mine`을 거절하는 것이 회귀**다. ADR의 (c) | `b0c4ed9`도 같다. `72c3912`와 main은 묻지 않는다 |
| 705797 | Linux | 충돌한 `h.md`를 `H.md`로, look, 다시 `h.md/s.md`로 옮긴다. `--mine h.md` | 걸음의 물음이 틀렸다. 충돌한 이름에 생긴 directory에 `--mine`은 지움만 말하고 안의 것은 놓지 않는다: status가 그 이름을 계속 보인다 | 넷 다 같다 |
| 706180 | Linux | `d/h.md`를 `D/H.md`로. `d/h.md`에 directory를 만든다. `D`를 나열할 수 없게 한다. look. `D/H.md`를 `d/h.md/s.md`로 | 기다리던 내용이 나간다. **받아들여지지 않은 이웃**이고 한계 41의 새 줄이다. 2026-12-30에 소유자에게 물었다 (그 뒤의 답: [소유자 결정 39](../../audits/2026-12-30_OWNER_DECISION_39.md)와 보충) | 넷 다 나간다 |
| 707327 | Linux | `d/h.md`에 둘째 이름 `d/l.md`를 준다. `q.md`를 `d/h.md`로 옮긴다. `d`를 `D`로 | 걸음의 물음이 이름의 대소문자를 따라가지 않았다. 이력은 한계 41의 "둘째 이름을 주고 첫 이름에 다른 파일을 두었다"이고, 소유자에게 물은 것이다. 받아들여진 것이 아니다 | 넷 다 나간다 |

세 고침을 넣은 **시제품**에서 걸음을 다시 돌렸다: Linux 700001–712000 12,000 통과, macOS 720001–722000 2,000 통과, Linux 1–4000에서 3,999 통과 1 실패(씨 1619). 이것은 시제품의 것이고 마지막 code의 것은 아래에 있다. 1619의 가장 짧은 이력은 이렇다: 기다리는 `h.md`에 둘째 이름 `x.md`를 주고, look이 보기 전에 `h.md`를 `y.md`로 바꾼다. 둘 다 나간다. 제품의 결함이 새로 생긴 것이 아니라, 705797의 물음을 고치며 걸음이 더 묻게 되어 드러났다. 네 build가 두 volume에서 같다. 새 이름만 보면 결정 38 ■ 2의 ①이지만 둘째 이름은 이름 바꾸기가 아니다. 한계 41의 새 줄 둘(첫 이름을 지운 것과 바꾼 것)이고, 2026-12-30에 소유자에게 물었다 (그 뒤의 답: [소유자 결정 39](../../audits/2026-12-30_OWNER_DECISION_39.md)와 보충). 제품은 고치지 않았다.

세 고침과, 묻기 전에 알아야 하는 것의 목록과 표, `--mine`이 지움이 되는 때의 표는 ADR-037 "24차 리뷰의 지적과 규칙"에 있다. 새 시험은 `report24_asks_test.go`다. 회귀 일곱의 뿌리는 하나다: 지움을 묻는 때를 넓히면서, 묻지 않아도 되는 까닭을 모두 적지 않았고, 물음에 답할 수 있는지를 두 volume에서 보지 않았다. 그래서 이번에는 까닭을 표로 적고 줄마다 시험했다.

걸음의 물음도 넷 바꿨다. 저마다 바로 그 이력만 거두고 제 이름으로 세며, 바로 곁의 결함을 심은 시험이 있다(`TestTheWalksLetOffASecondNameAHiddenOneAndADirectoryThatCame`).

| 무엇 | 까닭 | 곁의 결함을 심은 시험 |
|---|---|---|
| 덜: 둘째 이름이나 완전히 다른 이름은 그 directory의 대소문자가 바뀌어도 그 이름이다(707327) | 한계 41의 줄이다. "asked of the owner"로 따로 센다 | look이 두 이름을 다 보았는데 Worker가 둘째의 말을 잃었을 때 |
| 덜: 나열할 수 없는 directory의 `D/H.md`에서, 나열된 `d/h.md/` 안으로 옮긴 것은 나간다(706180). 옮길 때 `d/h.md`가 장부에서 기다리고 있을 때만이다 | 한계 41의 새 줄이다. 따로 센다 | 그 이름의 말을 Worker가 잃었을 때. `D`를 나열할 수 있었을 때 |
| 덜: 둘째 이름을 주고, look이 보기 전에 첫 이름을 완전히 다른 이름으로 바꿨으면 두 이름이 다 나간다(1619) | 한계 41의 새 줄이다. 따로 센다 | look이 둘째 이름을 보았는데 Worker가 그것을 잃었을 때. 아무도 주지 않은 셋째 이름이 있을 때 |
| 덜: directory가 생긴 충돌한 이름에 `--mine`을 하면 아무것도 나간다고 기대하지 않는다(705797). **그리고 더**: 안의 것을 놓은 것으로 치지 않는다 | ADR-037의 `--mine` 표다 | 안의 것이 나갈 때 |

### 그다음 걸음의 셋

`c20f26b`에서 쓴 적이 없는 씨로 다시 돌렸다: Linux 730001–742000에서 11,997 통과 3 실패(730172, 731922, 732875), macOS 750001–752000에서 2,000 통과. **이것도 이 PR의 결과로 세지 않는다**: 뒤에 제품 code가 바뀌었다. 전체 실행, `-race`, mutation은 그 commit에서 돌리지 않았다. 어느 reviewer도 셋을 보고하지 않았다.

| 씨 | 가장 짧은 이력 | 무엇인가 | 다른 build |
|---|---|---|---|
| 732875 | `h.md`가 기다린다. `q.md`를 `H.md/q.md`로 옮기고 rename으로 저장한다. 다른 파일의 `--mine`. `add h.md` | **이 PR의 회귀. `q.md`의 지움만 묻지 않고 나갔다**(내용은 이 PC의 `H.md/q.md`에 있다). 먼저 한 명령이 준 보류를 다음 명령이 look이 본 것으로 읽었다. ADR의 (d). 고쳤다 | `b0c4ed9`도 같다: 23차가 만들었다. `72c3912`는 `add`를 거절한다. main은 둘 다 내보낸다 |
| 730172 | 충돌한 `k.md`. `K.md`를 손으로 만든다. 다른 PC들도 같은 내용의 `K.md`를 갖는다. 읽을 수 없는 `k.md`에 둘째 이름 `H.md`를 준다 | 나가는 것도 잃는 것도 없다. 제자리에 있는 `K.md`가 보류로 보이고 명령이 하나 더 든다. **이 PR이 만든 값**이다: 한계 29 (사). 고치지 않았다. 2026-12-30에 소유자에게 알렸다 | `b0c4ed9`, `72c3912`: `add --all` 하나. main: `--mine k.md` 하나 |
| 731922 | `d/h.md/s.md`에 표시가 있다. `d/h.md/`를 치우고 파일 `d/h.md`를 둔다 | 전부터의 것이다. 끝내는 길이 있는데 거절하는 글이 다른 것을 가리켰다. 글만 고쳤다. 한계 42 (가) | `b0c4ed9`, `72c3912`가 같다. main은 표시가 없지만 물음이 없는 꼴에서 같이 갇힌다 |

732875를 고치기 앞에 표를 만들었다(`TestR24TwoCommandsBeforeALook`): Linux 120줄에서 `c20f26b`와 `b0c4ed9`가 같은 스무 줄에서 실패하고 고친 사본은 하나도 실패하지 않는다. macOS의 60줄은 고치기 앞뒤에 다 통과한다: 곁의 `H.md`가 그 volume에서는 `h.md` 자신이다.

730172는 읽을 수 없는 둘째 이름의 고침(위의 "더 찾은 것" 둘째)이 만들었다. 그 고침을 거두면 무엇이 되는지 사본에서 돌려 견주었다.

| 사본 | 730172 | 3358, 3508 | `TestReport24AnotherNameThatCannotBeRead` |
|---|---|---|---|
| 고침을 둔다 | 명령 하나가 더 든다 | 통과 | 통과 |
| 고침을 거둔다 | 통과 | 둘 다 실패: 보류되던 내용이 나갔고 status가 보이지 않는다 | 넷이 모두 실패(두 volume) |

그래서 고침을 두고 730172를 값으로 적었다.

걸음의 물음을 둘 더 바꿨다. 시험은 `TestTheWalksDoWhatTheCommandsSayAndThenAsk`다.

| 무엇 | 까닭 | 곁의 결함을 심은 시험 |
|---|---|---|
| 덜: 다른 철자에 표시가 있는 이름은 revision의 파일로 제자리에 있으면서 보류로 보여도 된다(730172). **그 대신** 걸음의 끝에 `--mine`과 `add --all`을 하고, 그 뒤에는 묻는다 | 한계 29 (사)다. 제 이름으로 센다 | 두 명령이 끝내지 않을 때. 어느 철자에도 표시가 없을 때 |
| 덜: 명령이 "`<이름>`은 여기 파일이다"라고 거절하면 걸음의 끝에 그 글을 그대로 따라 한다(731922). **그 대신** 기다리는 것이 없고 옮긴 파일의 byte가 그대로인지 묻는다 | 한계 42 (가)다. 제 이름으로 센다 | 따라 했는데 기다리는 것이 남을 때. 옮긴 파일의 내용이 바뀌었을 때 |

`26c6e9b`의 새 시험을 앞의 code에 넣어 본 것이다(통과한 줄 / 실패한 줄). `26c6e9b`에서는 모두 통과한다: Linux 133, macOS 72.

| 시험 | `b0c4ed9`, Linux | `72c3912`, Linux | `b0c4ed9`, macOS | `72c3912`, macOS |
|---|---|---|---|---|
| `TestR24TwoCommandsBeforeALook`(732875) | 100 / 20 | 75 / 45 | 60 / 0 | 10 / 50 |
| `TestReport24AddAllBeforeALook`(한계 42 (나)) | 4 / 0 | 3 / 1 | 4 / 0 | 3 / 1 |
| `TestReport24MineBesideAnotherIsAskedAboutOnce`(한계 29 (바)) | 1 / 0 | 0 / 1 | - | - |
| `TestReport24AFileAtTheNameOfADirectory`(731922) | 0 / 8 | 0 / 8 | 0 / 8 | 0 / 8 |

마지막 줄은 글을 그대로 보므로 앞의 build에서 모두 실패한다. 갇히는 상태 자체는 네 build에 있고 한계 42에 build마다 적었다. `72c3912`가 첫 줄에서 더 실패하는 것은 732875가 아니라 제자리의 것(M24-2의 꼴)이다: 24차의 규칙이 없다. "마지막 걸음의 열"의 표들은 `26c6e9b`에서 다시 돌렸고 줄마다 같다.

### `26c6e9b`의 걸음의 다섯

쓴 적이 없는 씨로 다시 돌렸다: Linux 760001–772000에서 11,998 통과 2 실패, macOS 780001–782000에서 1,997 통과 3 실패. 고치기 앞에 다섯을 모두 가렸다. **제품 code는 고치지 않았다.** 어느 reviewer도 이것을 보고하지 않았다. 여느 이력으로 만들어 네 build에서 돌렸다(762643과 760865는 `c20f26b`에서도: 같다. macOS의 셋은 `c20f26b`에서 돌리지 않았다).

| 씨 | 가장 짧은 이력 | `26c6e9b`, `b0c4ed9`, `72c3912` | main | 무엇인가 |
|---|---|---|---|---|
| 762643 (Linux) | 충돌한 `d/h.md`를 `d/h.md/s.md`로. look. `--mine d/h.md`. `D/h.md`로, 이어서 `d/H.md`로 | 나간다. 한 번에 바꿔도 같다 | 나간다 | 결정 38 ■ 2의 ①. 걸음의 물음은 look 사이의 이름 바꾸기를 하나만 알았다 |
| 〃, `--mine` 없이 | 같다 | 기다린다 | 기다린다 | 그 class의 말이 서 있다 |
| 〃, 충돌이 아니라 보류만 | `d/h.md/s.md`를 `d/H.md`로 | `26c6e9b`와 `b0c4ed9`는 기다린다. `72c3912`는 나간다 | 나간다 | 23차의 규칙이다 |
| 760865 (Linux) | `M/s.md/x.md`의 지움을 적용하다 멈췄고, 사용자가 `M/s.md`를 지웠다 | scope가 기다린다(멈춘 자리 38곳 가운데 같은 10곳) | 저절로 끝난다(7곳 모두) | W4다(ADR-037). RECOVERY의 "scope를 옆으로 옮기고 새로 받는다"가 기다리는 10곳에서 끝낸다(나머지 28곳은 저절로 끝나 따라 할 것이 없다. 앞 판의 "38곳 모두에서"는 정확하지 않았다). 걸음의 끝이 그 길을 밟지 않았다. 60935와 같은 꼴이다. 소유자 결정 39 ■ 4가 결정 36의 항목 13에 든다고 확인했다 |
| 781291, 781690 (macOS) | 읽을 수 없는 보류된 `h.md`. 다른 PC의 `h.md`가 온다. `H.md`로 바꾸고 읽을 수 있게 한다 | `h.md`로 되돌려야 나간다 | 같다 | 한계 42 (다). 거절하는 글이 말하는 길을 걸음이 밟지 않았다. 24차의 표시는 어느 글이 보이는지만 바꾼다 |
| 780874 (macOS) | 충돌한 `h.md`를 `H.md`로. 다시 시작. `--mine h.md`. 같은 내용의 `m/s.md`가 새로 기다린다 | 다시 묻고, `h.md`로 되돌려야 `--mine`이 된다 | 묻지 않고 `H.md`를 보낸다 | 한계 29 (아). 이 PR이 만들었고 `72c3912`부터다. 2026-12-30에 소유자에게 알렸다 |

걸음의 물음을 셋 고쳤다. 저마다 제 이름으로 세고, 심은 결함의 시험은 `TestTheWalksFollowTwoRenamesARefusalAndTheRunbook`이다. 고친 물음으로 그 다섯 씨가 모두 통과한다.

| 무엇 | 까닭 | 곁의 결함을 심은 시험 |
|---|---|---|
| 덜: 완전히 다른 이름을 받은 파일이 look 앞에 또 이름이 바뀌면 마지막 이름으로 본다(762643) | ①이다 | 옮기기 앞에 `d/h.md/s.md`의 말을 Worker가 잃었을 때. `--mine` 없이 기다리던 `d/H.md`의 말을 잃었을 때. 그리고 `--mine` 없이는 거두지 않는다 |
| 덜: `--mine`이 "이 이름으로 읽을 수 있는 파일로 만들라"고 거절했고 그 파일이 다른 대소문자로 있으면, 걸음의 끝에 이름을 되돌리고 look 뒤에 다시 한다(780874, 781291, 781690). **그 대신** 더 기다리지 않는지, byte가 그대로인지 묻는다 | 글이 말하는 길이다 | 따라 했는데 기다릴 때. 내용이 바뀌었을 때 |
| 덜: 멈춘 적용의 directory가 지워졌으면 걸음의 끝에 runbook대로 scope를 옆으로 옮긴다(760865). **그 대신** head가 그대로 여기 있는지, 기다리는 것과 journal이 없는지, 보낸 것이 없는지 묻는다 | RECOVERY의 길이다 | 기다리는 것이 있을 때. revision의 파일이 없을 때. 무엇이 나갔을 때. directory가 그대로 있으면 옮기지 않는다 |

**이번 회차에 쓴 적이 없는 씨로 돌린 걸음의 셈.** commit마다 Linux 12,000과 macOS 2,000이다. 걸음을 만드는 code는 세 실행에서 같다.

| commit | 씨 | 실패 | (i) 이 PR의 결함이나 값 | (ii) `72c3912`나 main에도 있는 이웃 | (iii) 걸음의 물음이 틀렸다 |
|---|---|---|---|---|---|
| `06e4036` | 14,000 | 10 | 7 (Linux 1, macOS 6. 까닭 셋) | 1 | 2 |
| `c20f26b` | 14,000 | 3 | 2 (Linux 2. 까닭 둘) | 1 | 0 |
| `26c6e9b` | 14,000 | 5 | 0 | 1 (780874) | 4 |

**그 뒤에 새 씨로 돌린 것**(같은 표에 넣지 않는다: 범위의 크기가 다르고, 걸음의 물음이 바뀌었다):

| commit | 범위 | 결과 |
|---|---|---|
| commit 앞의 초안 | Linux 780001–784000(이름을 정하지 않고 돌렸다) | 3,999 통과, 하나 실패(780614): 이 PR의 결함, `e80910d`가 고쳤다 |
| `e80910d` | Linux 870001–874000, macOS 880001–880800 | 4,798 통과, 둘 실패(873975, 880527): 걸음의 물음이 틀렸다 |
| `58619b9` | 같은 범위 | 4,800 통과, 0 실패 |
| `e42ad9a` | macOS 880001–880800 | 800 통과, 0 실패 |
| `20c558c` | Linux 800001–809000 | 9,000 통과, 0 실패(process 셋) |
| `20c558c` | Linux 809001–812000 | **멈추었다, 결과 없음**: 걸음 자신이 pipe를 읽으며 기다렸다(810013) |
| `20c558c` | macOS 820001–822000 | 2,000 통과, 0 실패 |
| `c6876ab` | macOS 820001–822000 | **멈추었다, 결과 없음**: 제품이 바뀌어서 멈췄다. 2,000개가 시작되었고 통과도 실패도 적히지 않았다 |
| `801dfea` | macOS 820001–822000(처음부터) | 1,998 통과, 2 실패(820165, 820924): 제품의 답이 틀렸다(위의 "같은 물음 셋 더"의 7). 남은 범위는 시작하지 않았다 |
| `27bba67` | **Linux 800001–812000**(처음부터) | 12,000 통과, 0 실패 |
| `27bba67` | **macOS 820001–822000**(처음부터) | 2,000 통과, 0 실패 |
| `27bba67` | 예비 범위, Linux 830001–842000 | 830001–836000 통과. 836001–839000에서 837720, 839001–842000에서 841903 실패 |
| `27bba67` | 예비 범위, macOS 850001–852000 | 850823 실패 |
| `27bba67` | 둘째 예비 범위, Linux 860001–872000 | 860001–863000과 869001–872000 통과. 863001–866000에서 865460, 866001–869000에서 866927 실패 |
| `27bba67` | 둘째 예비 범위, macOS 890001–892000 | 2,000 통과, 0 실패 |
| `523717e` | **Linux 800001–812000**(처음부터) | 12,000개 가운데 12,000개 통과(memory 563, 582, 575, 582 MB) |
| `523717e` | **macOS 820001–822000**(처음부터) | 2,000개 가운데 2,000개 통과(macOS 27.0.1) |
| `523717e` | 예비 범위, Linux 830001–842000 | 12,000개 가운데 12,000개 통과(27bba67에서 실패한 837720과 841903을 포함한다) |
| `523717e` | 예비 범위, macOS 850001–852000 | 2,000개 가운데 2,000개 통과(27bba67에서 실패한 850823을 포함한다) |
| `523717e` | 둘째 예비 범위, Linux 860001–872000 | 12,000개 가운데 12,000개 통과(memory 554, 578, 580, 573 MB) |
| `523717e` | 둘째 예비 범위, macOS 890001–892000 | 2,000개 가운데 2,000개 통과 |
| `523717e` | 셋째 예비 범위, Linux 900001–912000 | 12,000개 가운데 11,999개 통과, 하나 실패(906625): 걸음의 물음이 틀렸다(아래 "셋째 예비 범위에서 실패한 하나"). memory 594, 573, 622, 576 MB |
| `523717e` | 셋째 예비 범위, macOS 920001–922000 | 2,000개 가운데 2,000개 통과 |
| `e586a0b` | 씨 906625가 있던 부분, Linux 906001–909000(고친 판정으로 처음부터) | 3,000개 가운데 3,000개 통과(가장 많은 memory 611 MB) |
| `0adf45a` | 같은 부분을 고친 제품으로 다시 | 3,000 통과, 0 실패(부른 시험까지 3,001줄) |
| `3d43de8` | 넷째 예비 범위, Linux 930001–942000 | 12,000개 가운데 11,999개 통과, 하나 실패(936607): 걸음의 물음이 틀렸다(아래 "넷째 예비 범위에서 실패한 하나") |
| `3d43de8` | 넷째 예비 범위, macOS 950001–952000 | 2,000개 가운데 2,000개 통과 |
| `7d6468b` | **같은 범위, Linux 930001–942000**(고친 판정으로 처음부터) | 12,000개 가운데 12,000개 통과 |
| `7d6468b` | **같은 범위, macOS 950001–952000**(고친 판정으로 처음부터) | 2,000개 가운데 2,000개 통과 |


이 셈이 말하지 못하는 것: 780874는 `72c3912`에도 있어 (ii)로 셌지만 main에는 없다. main에 견주면 셋째 줄의 (i)은 1이다. 14,000개에서 하나도 없다는 것은 4,700에 하나까지의 비율을 배제하지 못한다(95%). Linux만 보면 1, 2, 0이어서 줄었다고 말하기에는 적다. macOS는 6, 0, 0이고 그 여섯 가운데 다섯은 까닭이 하나다. 걸음의 물음은 실행 사이에 고쳐졌고, 걸음은 묻는 것만 찾는다. 세 실행에서 묻지 않고 나간 지움은 하나다(732875, `c20f26b`. `b0c4ed9`에도 있었다).

### 소유자 결정 39와 40을 적용한 것

앞의 절들은 `a4cd381`까지의 code의 것이다. 그 뒤에 소유자가 표의 열셋에 답했고(`context/audits/2026-12-30_OWNER_DECISION_39.md`), 1번, 4번, 12번을 고쳤다. 까닭, 규칙, 값은 ADR-037 "소유자 결정 39와 40 뒤의 규칙 둘"에 있다.

**설계.** 이 문맥을 받지 않은 agent 하나가 같은 세 줄을 따로 설계하고 시제품과 시험을 만들었다. 까닭, 불변조건, 저장하는 글이 같았다. 두 설계가 다른 곳은 이렇게 정했다.

| | 정한 것 |
|---|---|
| 장부가 아는 directory가 목록을 읽을 수 없는 directory 아래에 있을 때 | 그 agent의 것을 넣었다: 묻는다. 여느 지움을 요구하는 시험 셋은 그대로 통과한다 |
| 앞 revision의 내용을 마지막으로 본 파일의 기억 | 그 agent의 것을 넣었다: 그것이 없으면 그의 줄 7과 8(밖에 있던 동안 look이 지나간 파일)이 실패했다 |
| 장부의 새 값(사용자가 지움을 정했다) | 넣지 않았다. 값: `--mine` 뒤 지움이 나가기 전에 다시 시작하면 한 번 더 묻는다. 그의 공격 열여덟 가운데 이 줄(4)만 결과가 다르다 |
| directory의 mode로 들어갈 수 있는지를 가르는 것 | 두 판 뒤에 뺐다: mode 000이어도 ACL이 들어가게 할 수 있음을 macOS에서 보았다 |

그의 공격 15(`--mine` 뒤 다른 PC가 그 파일을 바꾼다)에서 다른 PC들은 제 것을 지니고, 이 PC는 충돌을 보이고 아무것도 놓지 않는다. 어느 명령이든 하나로 끝난다(`TestReport25RemovedHereAndChangedThere`).

**고치다가 난 실패와 까닭.**

| 실패 | 까닭 | 고친 것 |
|---|---|---|
| 고정 목록의 씨 3698 (Linux) | 옮긴 파일을 rename으로 저장하자 비게 된 파일 번호를 옛 이름의 새 파일이 받았다. 번호만 보면 같은 파일이다 | 만들어진 시각까지 본다 |
| 그 agent의 걸음의 씨 145866592843621 (macOS) | 그의 시제품에서, 목록을 읽을 수 없는 directory 곁에서 `h.md`를 읽을 수 없는 `H.md`로 바꾸면 `--mine`이 거절하는 표시가 붙었다 | 다른 대소문자로 여기 있는 파일은 떠난 것이 아니다. 씨는 고정 목록에 있다 |
| 표시된 directory 아래로 옮긴 파일의 지움을 `--mine` 뒤에도 묻는다 (`26c6e9b`, `b0c4ed9`, `72c3912`) | 사용자가 정한 것을 내용이 같은 사본이 덮었다. 어느 reviewer도 보고하지 않았다 | 정한 이름은 다시 묻지 않는다 |
| 있던 시험 둘의 장면 | 이 변경의 값이다: 첫 look 둘 안의 지움을 묻는다 | 장면 앞에 look을 더했다. 전의 장면은 "price" 줄로 남겼다 |
| 새 시험의 기대 둘 | 시험이 틀렸다: `--mine` 뒤 다른 PC의 변경은 이 PC에서 충돌이다. 표의 3번을 되찾는 길은 `mine u` 하나다 | 기대를 고쳤다 |

**걸음의 물음을 바꾼 것.** 한계 28 (아)와 (자)를 빼 주던 물음(`letH29`, `letI29`와 그것이 기대던 셈)을 **없앴다**: 이제 결함으로 친다. 옮긴 파일을 어느 look보다 앞에 rename으로 저장했으면 걸음은 그 파일을 더 따라가지 않았다. `e80910d`부터는 그 look이 지나갈 때 옛 이름에 다른 것이 있었으면 따라간다(ADR-037 한계 28의 "겹치는 것": 물음을 **더한** 것이다). 놓아 주는 것은 셋이다: 아무것도 오지 않았다, 왔다가 look 앞에 없어졌다, 다른 Worker가 먼저 보았다(`TestTheWalksLetOffAMoveThatNoLookCanTell`). (2027-01-01 고침: 이 시험과 그것이 봐주던 이름 "옮긴 자리에 다른 파일이 있다"는 없다. 승인한 글이 없어서 `ee82a65`가 뺐다: 위의 "리뷰 25차") 목록을 읽을 수 없는 directory에서도 그 파일을 보았다고 친다. 그러자 씨 3698이 실패했다(위). 심은 결함의 시험 `TestTheWalksAskWhereSomethingElseStoodAtTheOldName`은 이력 열일곱마다 Worker가 그 말을 잊게 하고 걸음이 잡는지 본다. 이 걸음에서 느슨하게 한 것은 없다(그 뒤에 둘 있다: 아래 "겹치는 것을 고친 것").

**표의 13번(760865)의 수.** `TestDecision39TheScopeThatWaits`가 멈출 수 있는 자리마다 돌리고 센다(Linux와 macOS가 같다).

| 장면 | 멈추는 꼴 | 멈출 수 있는 자리 | 그 가운데 journal이 있는 것 | directory를 지우면 저절로 끝난다 | 기다린다 | 지우지 않으면 기다린다 |
|---|---|---|---|---|---|---|
| `m/x.md` 하나 | 쓰기의 걸음만 | 38 | 36 | 28 | 10 | 0 |
| 〃 | 읽기까지 | 71 | 47 | 58 | 13 | 0 |
| `M/s.md/x.md`와 보류된 파일 둘 | 쓰기의 걸음만 | 75 | 70 | 44 | 31 | 0 |
| 〃 | 읽기까지 | 136 | 91 | 93 | 43 | 0 |

앞의 기록이 말한 38과 91·43은 서로 다른 장면과 꼴의 수였다: 38은 첫 줄의 모든 자리이고, 91은 넷째 줄에서 journal이 있는 자리, 43은 그 줄에서 기다리는 자리다. 기다리는 자리마다 `config status`가 까닭과 길을 말하고, 묻지 않고 나간 것이 없고, runbook대로 하면 끝난다.

**762643**은 제품이 아니라 걸음의 물음이 틀린 것이었고, 결정 38 ■ 2의 ①의 정확한 조건 안이다: 충돌의 말은 사용자의 `--mine`이 끝냈고, 기다리던 이름과 완전히 다른 이름을 받았다. `--mine` 없이는 네 build 모두 기다린다.

### `02c7279`를 돌려 보고 찾은 것: push한 `b0c4ed9`에도 있던 정지

소유자 결정을 적용한 commit(`02c7279`)의 전체 시험이 Linux에서 실패했다: 9,955 통과, 22 실패, 247 건너뜀(`TestR19…` 18줄, `TestR17…` 2줄과 그것을 담은 시험 둘). 까닭을 보다가 넷을 찾았다. **그 commit의 실행은 아무것도 결과로 세지 않는다.** macOS의 것은 돌리지 않고 멈췄다.

**look이 끝나지 않는 것은 push한 head(`b0c4ed9`)에 있었고, 리뷰 23차(`72c3912`)와 24차(`b0c4ed9`)의 두 reviewer 모두와 고친 agent의 전체 시험이 지나쳤다.** directory의 이름을 대소문자만 바꾸고 옛 이름에 pipe를 두면 Worker가 그것을 열고 기다린다. 동기화가 아무 말 없이 멈춘다.

| | main `603b33a` | `72c3912`, `b0c4ed9` | `26c6e9b`, `02c7279` |
|---|---|---|---|
| 이름을 대소문자만 바꾼 뒤, 옛 이름에 pipe | 끝난다 | **끝나지 않는다**(6번에 6번) | 끝나지 않는다 |
| 다른 이름으로 바꾼 뒤, 옛 이름에 pipe | 끝난다 | 끝난다 | **끝나지 않는다** |
| 옛 이름에 밖이나 저 자신을 가리키는 link | 끝난다 | look마다 실패한다 | look마다 실패한다 |

이 PR의 `be5acb7`이 만들었다. 넷의 까닭, 규칙, 값은 ADR-037 "소유자 결정 39와 40 뒤의 규칙 둘"의 (e)–(h)에 있다.

| | 무엇 | 어떻게 찾았나 | 시험 |
|---|---|---|---|
| (e) | look이 pipe에서 기다린다. link가 look을 실패시킨다 | 위의 22줄의 까닭을 보다가 | `TestReport25NothingWaitsToOpenAPipe`, `TestReport25APipeKeepsNoLookAndNoCommand`(이름의 종류마다, look과 명령마다), `TestReport25WhateverOpensANameSaysWhyItDoesNotWait` |
| (f) | directory 자리에 파일이 놓인 사이에 지움이 묻지 않고 나간다 | 같은 자리의 이웃을 만들다가 | `TestReport25SomethingElseWasWhereTheDirectoryWas` |
| (g) | 새 파일이 처음 파일의 번호(inode)를 받으면 지움이 묻지 않고 나간다 | 전체 시험에서 5,392 가운데 한 번 우연히 실패했다. 번호를 정해 돌리면 `26c6e9b`와 `02c7279`에서 열 번에 열 번이다 | `TestReport25AnotherFileWithTheNumberOfTheFirst` |
| (h) | 기억이 look의 수만큼 자란다 | 조정 agent가 diff를 읽고 물었다 | `TestReport25WhatIsRememberedDoesNotGrowWithTheLooks`, 걸음의 `remembers` |

`26c6e9b`에서 쟀다: 이 PC가 offline인 동안 지움 200개가 look 200번에 668 MB를 더 쥔다. push한 `b0c4ed9`도 **code로 보아** 같은 표를 쥔다. 거기서 재지는 않았다.

**scope의 이름을 여는 자리 모두.** 이 package와 `cmd/worker`에서 이름을 여는 함수(`os.Root`, `io/fs`, `os`, `path/filepath`, `unix`, `syscall`의 여는 것)를 부르는 자리를 type 정보로 모두 찾고(darwin과 linux의 파일 둘 다) 까닭을 대었다. 시험이 이 목록을 그대로 지닌다: 까닭 없는 새 자리는 실패한다.

| 왜 기다리지 않는가 | 자리 |
|---|---|
| `O_NONBLOCK`으로, link를 따르지 않고 열고, 연 handle로 가린다(`readOpen`, `objectOf`) | `apply.go` `open`. `dirfd_unix.go` `openFile`, `open` |
| 위 directory의 handle에서 `O_DIRECTORY`와 `O_NOFOLLOW`로 연다 | `dirfd_unix.go` `dirAt`, `emptyDirAt`, `makeDirs`, `probe`, `stagingAt` |
| handle 자신이다(`.`) | `dirfd_unix.go` `names` |
| `/`로 끝나는 이름은 directory의 것뿐이다 | `dirfd_unix.go` `openRoot` |
| `O_EXCL`: 방금 만든 것만 연다 | `apply.go` `write`. `dirfd_unix.go` `create` |
| `fs.WalkDir`가 `tree.list`로 목록을 읽고 아무것도 열지 않는다(`scopeFS`) | `elsewhere.go` `nameless`, `names` |
| `os.ReadDir`와 `filepath.WalkDir`는 `O_DIRECTORY`로 연다 | `status_kept.go` `keptIn`. `manage.go` `records`. `propose.go` `dropCrashReports`. `repo.go` `keepOnly`, `unheld` |
| Worker 자신의 기록 directory(0700)와 그 아래의 git: 거기에 이름을 만드는 것은 Worker뿐이다 | `ledger.go` `createLog`, `loadJournal`, `openLog`, `syncDir`. `lock_unix.go` `lockDir`. `propose.go` `store`. `repo.go` `indexed` |

**그 commit들의 앞에서 난 실패와 까닭.** 아래는 모두 commit하기 전의 code에서 난 것이고, 통과한 실행만 적지 않는다.

| 실패 | 까닭 | 무엇을 했나 |
|---|---|---|
| `TestR15AFunctionThatCannotFailAsksNothingThatCan` 한 줄(두 system) | 시험이 부르는 함수의 이름이 바뀌었다 | 시험의 이름을 고쳤다 |
| 걸음의 씨 762280 (macOS의 여느 volume. "removed") | **걸음의 물음 둘이 틀렸다.** 하나: 지난 look 뒤에 `add --all`이 놓은 이름을 아직 기다리는 것으로 쳤다. 둘: look이 한 번도 읽지 못한 directory로 옮긴 것을 물었는데, 그 directory는 look 앞에 다시 읽을 수 있게 되었다 | 물음 둘을 고치고 이웃한 결함 셋을 심었다. 씨는 고정 목록에 있다 |
| 〃 | 고치는 도중에 판정에 예외 하나(다른 PC의 이름과 대소문자만 다른 이름)를 넣었다가 **뺐다**: 위의 둘을 고치자 필요가 없었다 | 남은 것이 없다 |
| 780874의 표 줄 (macOS의 여느 volume) | 제품이 `02c7279`부터 그 이력에서 묻지 않는다. 시험은 아직 묻는다고 적고 있었다 | 줄과 한계 29 (아)를 고쳤다 |
| `TestTheWalksAskOfAFileThatALookHasSeen/saved_by_a_rename_twice,_and_moved` (Linux에서 한 번) | 시험의 새 파일이 버린 파일의 번호를 받았다. Worker는 지움을 보내는 대신 **기다린다**: 물음 하나이고 안전한 쪽이다. 그 동작은 그대로 두었다 | 시험이 버린 파일을 열어 두어 번호가 다시 쓰이지 않는다 |

**762280이 만난 제품의 동작**은 그것과 따로다. 새 이름이 다른 PC의 파일과 대소문자만 다르면 옛 이름의 지움이 나가고 새 이름은 이 PC에 남는다. main을 포함한 다섯 build가 두 종류의 volume에서 같다. ADR-037 항목 20에 있다. 2026-12-30에 소유자에게 물었고, [소유자 결정 42](../../audits/2026-12-31_OWNER_DECISION_42.md) ■ 4가 이 사례만 한시적으로 받아들였다(아래 "소유자 결정 42의 조건").

**call 안에서 잊힌 commit** (`b0310fd`). 게시가 두 번째로 보내질 때, Control Plane이 처음 받은 때부터 한 시간을 지닌 commit을 그 call의 도중에 잊을 수 있었다. 답은 "그런 scope나 revision이 없다"이고, Worker는 그것을 "허락되지 않는다"로 읽어 한 시간 동안 보류했다. 이제 같은 call의 남은 시간 안에서 한 번 더 보낸다(ADR-037 B, 항목 8). Worker 쪽은 `TestConfigSourcePublishWhenTheCommitWasForgottenMeanwhile`이, 실제 저장소와 PostgreSQL은 저장소의 시계를 옮기는 `TestACommitForgottenWhileAWorkerSendsItAgain`이 본다. gateway를 거쳐 실제로 한 시간이 끝나게 해 보지는 않았다. **둘째 게시에 그 call의 시간과 따로 제 시간을 주는 mutant가 `b0310fd`의 시험에서 살아남았다**: 조건은 code에 있었고 지키는 시험이 없었다. `91f076e`가 두 게시의 끝나는 때가 같은지 본다. 그 조건의 mutant 여섯(보내지 않는다, 거절도 다시 묻는다, 끝없이 되풀이한다, 제 시간을 준다, 여느 시간을 다시 준다, 내용 없이 보낸다)이 이제 모두 잡힌다. 끝없이 되풀이하는 것은 시험의 제한 시간 15분이 잡았다. **(2026-12-31: 이 고침은 뺐다.)** PR #70이 같은 답을 다른 길로 다룬다: 다음 확인에 새 commit을 보낸다. 두 길을 다 두지 않고 그 길로 했다(ADR-037 결정 B 8). `TestConfigSourcePublishWhenTheCommitWasForgottenMeanwhile`은 함께 뺐고, 저장소와 PostgreSQL의 시험은 새 길에 맞추어 남겼다.

**답을 받지 못한 제안: 규칙 하나로** (2026-12-31). 답을 받지 못한 제안이 있으면 새 제안을 만들지 않고 마지막 것을 답이 올 때까지 다시 보내던 규칙을 뺐다. 지금은 언제나 directory의 지금 변경을 보내고, 앞의 제안은 증거로만 둔다(ADR-037 결정 B). 그 까닭과 값이다.

*무엇이 문제였나.* 작성자가 PR #70과 견주다가 찾았다. 어느 reviewer도 보고하지 않았고 push된 head `bd1012d`에도 그 code가 있다. 서버가 어떤 commit 하나에만 늘 5xx로 답하면 이 PC는 아무것도 게시하지 못했다. 시험의 시계로, 게시된 revision에서 시작해 `a.md`를 저장하고 그 첫 commit만 늘 실패하게 한 것이다(저장소에 두지 않은 시험).

| 한 일 | main (`603b33a`) | `523717e` |
|---|---|---|
| `a.md`를 저장하고 40초 | 둘째 commit이 게시되었다 | 같은 commit 4번, 게시 0 |
| 두 시간 더 | 그대로다 | 같은 commit 904번, 게시 0 |
| `a.md`와 `b.md`를 저장하고 80초 | 게시되었다 | 914번, 게시 0 |
| Worker를 다시 띄우고 80초 | 그대로다 | 924번, 게시 0 |
| 다른 PC가 `c.md`를 게시하고 80초 | 그대로다 | 게시되었다 |

*같은 자리에서 네 번 고쳤다.* 처음의 셋은 조건을 더했고 셋 다 틀렸다. PR #70의 작성자가 같은 시험으로 쟀다: 어떤 파일 하나를 지닌 commit이면 무엇이든 받지 못하는 서버이고, 그 파일이 몇 시간 있다가 치워진 뒤 다른 파일을 저장해 그것이 게시되기까지다(시험의 시계, 확인은 10분마다).

| 규칙 | 1시간 있었다 | 5시간 | 8시간 | 무엇이 틀렸나 |
|---|---|---|---|---|
| main | 20분 | 20분 | 20분 | |
| 마지막 것을 답이 올 때까지 (`523717e`까지) | 재지 않았다 | 재지 않았다 | 재지 않았다 | 서버가 받지 못하는 commit 하나가 끝없이 막는다(위의 표) |
| 50분 뒤에 새로 만들고, 여덟이면 다섯 시간이 지난 것부터 버린다 (commit하지 않았다) | 50분 | 20분 | 30분 | 시계가 앞으로 뛰면 방금 보낸 것도 버린다. 그것이 늦게 게시되면 되돌려 놓은 파일 하나가 덮이고 하나가 지워졌다 |
| 버리지 않고 여덟째를 계속 보낸다 (`252dccd`) | 50분 | 20분 | **24시간 안에 아무것도 게시되지 않았다**(144번. 다시 띄우고 한 번 더 저장해도) | 여덟이 모두 그 파일을 지녔으면 여덟째는 늘 실패한다 |
| 언제나 지금의 변경, 앞의 것은 증거로만 | 20분 | 20분 | 20분 | |

*개수로 묶는 것도 버렸다.* 지움을 보내다 끊기고, 그 파일을 되돌리고, 여덟 번 더 저장한 뒤 첫 요청이 늦게 게시되면, 그 제안을 잊은 PC는 되돌린 파일을 다른 PC가 지운 것으로 읽어 지운다. 고정된 줄이다(`TestNoNumberOfSavesForgetsWhatWasSent`).

*짓는 동안 틀렸던 것 셋.* (1) 보낸 때를 실패한 때에만 적어, 찾지 못한다는 답을 들은 것을 일찍 놓았다. 보낼 때마다 적는다. (2) 찾지 못한다는 답 뒤에 "새로 보낸다"만 적고 무엇에 대한 것인지를 적지 않아, 다시 띄운 뒤나 저장했다가 되돌린 뒤에는 다음 확인이 그것을 잊고 같은 commit을 50분 동안 찾았다(370번. main은 16초). PR #70의 작성자가 시험으로 찾았고 한 줄로 고쳤다(`TestWhatIsNotFoundGoesAsAnotherCommit`: 그 줄이 없으면 넷 가운데 셋이 실패한다). (3) 전체 시험의 첫 실행(둘째 Mac, commit하지 않은 code)에서 test 열의 53줄과 test 하나가 실패했다. 제품의 결함이 아니었다: 실패의 기억이 빈 map이기를 바란 확인 다섯, 앞의 규칙을 답으로 적은 줄들, 오류를 묻지 않아도 되는 함수의 목록에 남은 하나였다. 그 뒤로 제품에서 바뀐 것은 주석과 (2)의 한 줄이다. 그 실행의 셋째 부분(걸음)은 291줄이 통과한 뒤 멈추게 했다: 통과가 아니라 중단이다.

**앞의 규칙이 답하던 지적과 지금 그것을 지키는 것.** 심각도와 닫힘은 그대로 두었다: 그것은 지적한 reviewer의 것이다. 마지막 칸은 지금의 test다.

| 지적 | 전에 답하던 것 | 지금 답하는 것 | test |
|---|---|---|---|
| Codex M3 (2차, 3차), Claude N1: 답 없는 제안 아홉이 새 저장을 막는다 | 새 제안을 만들지 않고 마지막 것을 다시 보낸다. 한도 여덟. bundle을 장부보다 먼저 쓴다(`keepSent`) | 한도가 없다. 저장마다 새 commit이 곧바로 간다. 쓸 bundle도 없다 | `TestUnansweredProposalsAreSentAgainUntilAnswered` → `TestASaveGoesWhileNothingIsAnswered`. `TestUnansweredProposalsOfAnOlderLedgerAreBounded` → `TestUnansweredProposalsOfAnOlderLedgerHoldNothingBack`. `TestR3CodexM3ABundleThatCannotBeWrittenDownFillsNoQueue` → `TestWhatIsLeftOfAKeptBundleStopsNothing` |
| Codex R5-M3 (5차 뒤, 6차): 기다리는 제안이 한도를 채운다 | bundle이 하나도 없을 때만 한도를 쓴다(`keptBundle`) | 한도가 없다 | `TestR6S6…` 셋을 그대로 둔다: 제안 여덟을 만들고 다른 파일의 저장이 나가는지 본다. `TestR6RAKeptBundleNeedNotBeOfAProposalThatWaits`는 물을 것이 없어져 뺐다 |
| R4-H6: 답 없는 제안이 불확실한 경로를 다시 보낸다 | 다시 보내기 전에 그 제안의 경로가 기다리는지 묻는다(`waitingAmong`) | 다시 보내는 길이 없다. 보내는 것은 지금의 변경이고 기다리는 경로는 거기 들지 않는다 | `r5s_unanswered_test.go`의 둘, `r5s_onecheck_test.go` |
| Codex N3, Claude R3-L7: 거절의 기다림이 다른 변경까지 막는다 | 두 보내는 길이 같은 열쇠를 쓴다 | 보내는 길이 하나이고 열쇠는 변경의 말이다 | `TestR3CodexN3ARefusedSendingDoesNotHoldBackOtherChanges` 그대로, `TestR5S4BothWaysOfSendingHoldTheSameRefusal` → `TestR5S4ASendingAgainThatIsRefusedHoldsItsStatement` |
| Codex H6: 제안의 증거가 판단 전에 사라진다 | `rebind`와 권한의 거절이 제안을 지우지 않는다 | 그대로다 | `TestH6…` 둘 그대로 |
| Claude R3-L9의 bundle 부분: 쓰임이 끝난 `sent.bundle`이 남는다 | 쓰임이 끝나면 지운다(`dropSent`) | 쓰지 않는다. 앞의 build가 남긴 것은 다음에 보낼 때 지운다 | `TestR5S6TheKeptBundle…` 둘은 뺐다. `TestWhatIsLeftOfAKeptBundleStopsNothing` |

앞의 규칙을 답으로 적고 있어 고친 것이 더 있다: `TestARefusedProposalIsNoBaseline`(되돌린 뒤에는 아무것도 보내지 않는다), `TestR6S9…`의 runbook 줄(`--theirs` 뒤에는 다시 보내지 않고, 늦게 게시되면 그 뒤에 이 PC의 선택이 간다), `run_test.go`의 연결이 끊긴 줄(둘이 아니라 하나가 게시된다), 한계 28 (타)의 줄(이제 main과 같다), 그리고 `252dccd`가 더했던 `TestTheProposalsOfALongFaultAreFew`(→ `TestTheRecordOfALongFaultHoldsWhatMayLand`)와 `TestAFullRecordAsksAScopeThatIsGoneTwiceAnHour`(→ `TestARecordOfManyProposalsIsReadBack`)다.

**게시가 실패할 때 main과 여기** (저장소에 두지 않은 표, 새 규칙의 commit하지 않은 code, 둘째 Mac). 서버의 답, 그 뒤 사용자가 한 일, 보류와 표시의 상태, 다시 띄우기를 곱한 216칸이다. main과 견줄 수 있는 198칸 가운데 168칸이 같고 30칸이 다르다(앞의 규칙에서는 같은 것이 154칸이었다). 다른 30칸 가운데 12칸은 여기가 낫다: 늦게 게시되었거나 게시된 답을 듣지 못한 제안 뒤에 main은 되돌린 파일을 보낸 내용으로 덮고, 다시 만든 파일을 지우고, 이름을 바꾼 파일의 옛 이름을 되살린다. 여기서는 사용자가 둔 그대로 남아 게시된다. 18칸은 파일이 보류된 이름 위로 간 것이고 이 PR의 규칙이 묻는다(한계 29). 그 가운데 8칸은 묻는 데서 끝나지 않는다: 거절되었거나 찾지 못한다는 답 뒤이면 **다른 변경도 한 시간까지 기다린다**. main보다 나쁘고 열려 있다(한계 44, 고정된 줄 `TestARefusalOutlivesAQuestion`).

**늦게 온 앞의 것과 새것이 만날 때.** 변경 셋 × 그 사이의 일 넷 × 닿는 차례 다섯에 다시 띄우기를 더한 96칸(`TestTheProposalOfBeforeAndTheOneAfter`)이 모두 통과한다. 실제 저장소와 PostgreSQL에서는 한 Worker의 두 요청을 함께 가게 하고 36가지 자리에서 끊어 보았다(`TestTwoUploadsOfAWorkerAtOnce`): 21번은 먼저 보낸 것이, 15번은 나중에 보낸 것이 게시되었고, 어느 때나 revision은 하나, 다른 쪽의 답은 parent가 낡았다는 것이며, 다시 보내도 그렇다. PR #70의 작성자가 만든 무작위 차례(게시의 실패 다섯 가지, 저장, 되돌리기, 다시 띄우기, 늦은 게시, 시계의 뜀)는 정해 둔 씨 여덟로 저장소에 두었다(`TestPublicationsThatFailInAnyOrder`). 걸음(`r29_walk_test.go`)에는 게시가 실패하는 단계가 없다: 이 셋이 그 자리를 맡는다.

**장애 동안의 저장** (시험의 시계로 10분, 시험의 Control Plane. 보낸 횟수/서로 다른 commit). main의 수는 PR #70의 작성자가 쟀다.

| 저장 | 여기 | main의 commit |
|---|---|---|
| 없다 | 99/1 | 재지 않았다 |
| 한 파일을 3초마다 | 97/1 (12초 동안 그대로인 때가 없어 앞의 것이 다시 간다) | 87 |
| 한 파일을 20초마다 | 167/30 | 58 |
| 다섯 파일을 돌아가며 3초마다 | 168/66 | 213 |
| 마흔 파일을 돌아가며 3초마다 | 192/192 | 198 |

앞서 push한 head는 어느 줄에서도 commit 하나였다. 장부의 크기와 두 시간의 까닭은 ADR-037 한계 43과 결정 B 5에 있다. 제안 225개에 파일 2,000개씩이면 장부는 47 MB이고(가장 큰 것이 아니다: 두 시간이면 2,300개쯤 만들 수 있다), 둘째 Mac에서 파일 1,900개씩 200개(44.7 MB)를 쓰는 데 0.40초, 읽는 데 0.31초였다.

**PR #70과 합친 자리.** 두 쪽을 다 둔 것과 하나로 한 것이다.

| 자리 | 어떻게 했나 |
|---|---|
| 연결에서 연결로 넘기는 것 | 둘 다 넘긴다: look이 본 것(`Memory`)과 받지 못한 게시(`Unpublished`). 뒤의 것은 제안마다 마지막으로 보낸 때도 지닌다 |
| 앞서 보낸 commit인가 | 장부가 말한다(전의 PR #70은 memory가 말했다): 다시 띄운 뒤에도 같다 |
| 찾지 못한다는 답 | PR #70의 길이다. 장부의 앞선 commit을 한 번씩 더 찾는다(ADR-037 결정 B 8) |
| 실패의 기억을 지우는 때 | 보낼 것이 없거나 보낼 말이 달라졌을 때다. PR #70과 같다. 보낸 때만 남는다 |
| 빠르기를 세는 곳 | 한 곳이다(`offer`) |
| 주기 | 이 PR의 4초다. PR #70의 시험은 그 PR이 잰 8초로 돈다. 4초의 빠르기는 `TestThePaceAtTheInterval`이 본다: 주기마다 94번, 세 시간에 134번이나 135번 |

**전체 시험을 통과한 적이 없는 commit 둘.** `644beed`는 scope의 root를 이름 끝에 `/`를 붙여 연다. 시험 둘(`TestR9NothingIsDoneWhereTheFileSystemCouldNotBeAsked`, `TestD29ACommandChangesNothingInARefusedScope`)은 제 고리를 root가 열린 이름으로 걸었고, 제품은 `/`가 없는 이름으로 찾는다. 그래서 `644beed`와 `b0310fd`에서 둘은 늘 실패한다. 그 두 commit의 앞에 돌린 것은 건드린 시험만이었고 이 둘을 고르지 않았다. CI의 시간을 재려고 전체를 돌리다가 나왔다. 제품의 결함이 아니다. `91f076e`가 제품과 같은 이름(`rootName`)으로 건다.

**걸음과 판정을 바꾼 것 모두 (`26c6e9b` 뒤).**

| 바꾼 것 | 더 묻는가, 덜 묻는가 | 까닭 | 이웃한 진짜 결함을 아직 잡는가 |
|---|---|---|---|
| `letH29`, `letI29`를 없앴다 | 더 묻는다 | 결정 39의 4번을 고쳤다 | `TestTheWalksAskWhereSomethingElseStoodAtTheOldName` |
| `besides29`: 걸음 사이에 directory의 이름에 pipe와 link를 둔다. 걸음의 번호와 따로 난 번호로 정해서 앞의 씨들의 걸음은 그대로다 | 더 묻는다. **거기서 물은 것은 look이 기다리는지뿐이다**: 명령이 기다리는지와 그 pipe나 link가 그대로 있는지는 `c6876ab`까지 아무 걸음도 묻지 않았다 | 위의 (e) | 앞의 code에서 look이 끝나지 않는다 |
| 1분을 넘긴 look을 놓아주고 실패로 친다 | 더 묻는다 | 멈춘 look이 실행 전체를 멈추지 않게 한다 | 같다 |
| `c6876ab`: 3분을 넘긴 걸음도 그렇게 한다(명령, 그리고 걸음 자신의 읽기) | 더 묻는다 | 810013: 걸음이 pipe를 읽으며 서 있었다 | `TestTheWalksWaitAtNoPipeAndMissNone`의 "the Worker waits", 고침을 되돌린 810013 |
| `c6876ab`: look이나 명령 앞뒤에 pipe와 link가 같은 이름의 같은 것인지 본다 | 더 묻는다 | 그 앞에는 묻지 않았다 | 같은 시험의 "it is taken away", "it is moved", "it is another" |
| `c6876ab`: 걸음은 보통 파일만 읽는다. pipe는 읽을 내용이 없는 것이고, directory와 같게 친다 | 그대로다: 앞서 끝난 걸음은 pipe를 읽은 적이 없다(읽었으면 끝나지 못했다) | 810013 | 같은 시험의 줄마다 "nothing" |
| `remembers`: look마다 옛 꼴의 기억과 새 꼴의 답을 이름 하나하나 대어 본다 | 더 묻는다 | 위의 (h) | mutant `H-…` 여덟 |
| 지난 look 뒤에 명령이 놓은 이름은 기다리는 이름으로 치지 않는다 | 덜 묻는다 | 762280 | `TestWhatTheWalksLeaveOutHidesNoFaultNextToIt`의 줄 "a file moved to a name that a command has let go of, and that another PC has in another case (762280)" |
| 아무도 읽지 못한 directory로 옮긴 것은 look이 그것을 읽지 못한 때에만 묻는다 | 덜 묻는다 | 762280 | 줄 "a file moved into a directory that nobody could list, and that can be listed before a look (762280)"과 "the same, where no command has let go of it" |

### 걸음과 표가 하지 않는 것

걸음은 두 PC의 시계, 두 사용자의 동시 명령, 새 이름이 다른 directory의 표시와 겹치는 셋 이상의 조합을 만들지 않는다. 자리의 표는 한 파일을 한 번 옮긴다. (2026-12-31 더함) **걸음에는 보내기가 실패하는 단계도, 보내는 동안 파일이 옮겨지는 단계도 없다.** 정한 범위를 넓히지 않고 그 이력 108칸을 고정 시험으로 두었다(`TestAFileThatMovesWhileItsRevisionIsSent`). 두 단계를 더하는 것은 BL-296의 일이다. R24-L2의 넷(I/O 실패와 거친 시각)은 어느 쪽도 만들지 않는다: backlog BL-320이다.

### 겹치는 것을 고친 것 (`e80910d`)

한계 28의 (가)이면서 (아)이거나 (자)인 이력(기다리는 이름 위로 옮기고 어느 look보다 앞에 rename으로 저장했고, 그 look이 지나갈 때 옛 이름에 다른 것이 있었다)을 고쳤다. 까닭, 규칙, 값, 네 build의 표는 ADR-037 한계 28의 "겹치는 것"과 한계 29 (차)에 있다. 고친 code는 `scan.go`의 한 곳이다. 저장 형식도 저장하는 값도 ADR-016도 바꾸지 않았다. 48가지 표에서 달라진 것은 그 열넷뿐이다(Linux).

앞의 commit에서 이 열넷은 시험이 "받아들였다"며 건너뛰고 있었고 걸음은 그 파일을 따라가지 않아서, 어느 실행도 이것을 말하지 않았다. 건너뛴 줄을 세어 까닭을 하나씩 대다가 나왔다. 어느 reviewer도 보고하지 않았다.

**걸음의 물음을 셋 바꿨다.** 하나는 더했고, 둘은 느슨하게 했다.

- *더한 것*: 그런 파일을 따라가고, 지움이 혼자 나가면 결함으로 친다. 심은 줄 셋이 Worker가 잊게 하고 걸음이 잡는지 본다. 놓아 주는 셋도 시험에 있다(`TestTheWalksLetOffAMoveThatNoLookCanTell`). (2027-01-01 고침: 이 시험과 그것이 봐주던 이름 "옮긴 자리에 다른 파일이 있다"는 없다. 승인한 글이 없어서 `ee82a65`가 뺐다: 위의 "리뷰 25차")
- ***판정을 느슨하게 한 것 첫째*(a relaxation of a judge).** `aWhollyDifferentName`: 기다리던 글이 전혀 다른 이름을 얻으면 새 파일로 나간다는 것(결정 38 ■ 2의 ①)을 걸음은 그 글이 **그 이름에만** 있을 때 알아보았다. 이제 revision이 그 이름에 이미 지닌 같은 글(사용자가 고친 scope의 파일이고, 거기 제자리에 있다)은 세지 않는다. 씨 780614(Linux)가 그것이다: 이미 게시된 `d/k.md`의 둘째 이름 `d/H.md`가 기다리다가 `d/K.md`가 되었다. status는 그 이름을 `path.case_conflict`로 보이고, 다른 PC가 `d/k.md`를 지우자 새 파일로 나갔다. 걸음은 "아무것도 말하지 않는다"고 했다. `91f076e`, `26c6e9b`, `b0c4ed9`에서도 같다. main의 사본에는 이 시험이 없어 돌리지 못했다. 잃은 것은 없다. 처음 쓴 조건은 너무 넓어서 있던 심은 결함(1619의 셋째 이름)을 놓쳤고, 그 시험이 말해 주어 좁혔다. 이웃한 결함(그 둘째 이름이 이름을 바꾸지 않았는데 Worker가 그 말을 잊는다)은 여전히 잡는다. 씨는 고정 목록에 있다.
- ***판정을 느슨하게 한 것 둘째*(a relaxation of a judge).** `lets`(`58619b9`, 좁힌 것은 `5d4cba9`; 둘 다 시험만): `config add --all`이 기다리던 directory를 놓아 줄 때 그 안에 아무도 보이지 않은 글이 있으면 결함이다. look이 그 directory를 **목록으로 읽은 뒤에** 그 안에 새로 온 글은 세지 않는다. 스스로 나가는 새 파일이기 때문이다. 전에는 사용자가 옮긴 q.md의 글에만 그랬고, 이제 새로 온 둘째 이름(hard link)에도 그렇다. 씨 873975(Linux)와 880527(macOS)이 그것이다: `m`을 읽은 look 뒤에 `m/l.md`가 생겼고 `add --all`이 `m`을 놓아 주었다. `91f076e`, `26c6e9b`, `b0c4ed9`에서도 같다. 그 글을 놓아 준 것으로 적지는 않는다: 기다리는 원본의 말을 아무도 놓아 주지 않았는데 둘째 이름이 나가면 여전히 결함이다.
  - **`58619b9`의 조건은 너무 넓었다.** 조정자가 읽고 말했다: `m`은 읽었지만 그 안의 `m/x`는 읽지 못한 look에서는 `m/x`의 글이 처음부터 있었는지 새로 왔는지 알 수 없는데, 조건은 "새로 왔다"고 했다. 전부터 있던 q.md 쪽의 반도 같았다. 이제 그 글까지 가는 길에 그 look이 읽지 못한 directory가 있으면 새것이라 하지 않는다. 그 directory가 자기 이름으로 여전히 기다리면 놓아 준 것이 아니다.
  - **Worker는 그 자리에서 옳게 한다.** 심지 않고 돌린 줄(권한 0과 0300, 두 체계): `add --all`은 `m`을 놓아 주고 `m/x`는 놓아 주지 않으며 그렇다고 말한다(`m/x is not added: … which cannot be listed`). 그 뒤 `m/x`를 열어도 계속 기다리고, 그 안의 것은 하나도 나가지 않았다. 그래서 결함이 아니라 걸음의 빈틈이었다.
  - 이것을 잡는 시험은 `TestTheWalksCallNothingNewThatNoLookCouldSee`(같은 이름들을 권한 0, 0300, 0755에서: 앞의 둘에서는 `m/x`까지 놓아 준 Worker를 찾고, 0755에서는 새것이라 묻지 않는다)와 `TestWhatTheWalksLeaveOutHidesNoFaultNextToIt`의 세 줄이다. 조건의 여섯 조각을 하나씩 깨면 그때마다 줄이 실패한다.
  - **걸음의 판정은 이것으로 바뀌지 않는다. 그래서 앞의 두 범위를 이 commit에서 다시 돌리지 않았다.** 걸음을 만드는 바로 그 code로 네 범위(870001–874000, 880001–880800, 800001–812000, 820001–822000)의 모든 씨의 걸음을 만들어 권한을 바꾸는 것을 세었다: 맨 위의 `d`, `D`, `m`, `M`뿐이다(0이 4,495번, 0300이 15,227번, 0755가 17,909번). 조건은 놓아 준 directory 자신을 그 look이 읽었을 것을 이미 요구하므로, 그것과 그 글 사이에 읽지 못한 directory가 있을 수 없다.
  - **걸음이 가지 않는 곳**: 같은 까닭으로 어느 걸음도 다른 directory **안의** directory를 읽지 못하게 만들지 않는다. 이 이력은 무작위 걸음이 아니라 고정된 줄이 대신한다: 위의 시험의 권한 0, 0300, 0755의 줄들이다. 걸음은 넓히지 않았다.
  - **멈춘 실행 하나**: 이것을 고치던 초안(commit하지 않았다)의 시험이 Linux에서 memory 4 GB의 한도에 걸려 끝났고(exit 137), macOS에서는 12분 만에 202 GB에 이르러 조정자가 멈추었다. 까닭은 시험의 `upTo`가 절대 경로에서 끝나지 않은 것이다("/"의 위는 "/"다). 그 경로는 `look`이 모으는 목록에 하나 있던 잘못된 key, 곧 sync directory 자신이다. 나머지 key는 모두 상대 경로여서 조건은 처음부터 적용되고 있었다. 제품에는 없는 일이고, 걸음의 통과로도 실패로도 세지 않는다. 내가 처음 적은 까닭("VM의 memory가 모자란다")은 틀렸다. 그 뒤로 macOS의 시험은 8 GB를 넘으면 멈추게 하고 돌린다.

**이름을 정하지 않고 돌린 범위 하나.** commit하기 전에 Linux에서 780001–784000의 4,000개를 돌렸다. 쓴 씨라고 잘못 알았다: 쓴 것은 780001–782000뿐이고 macOS에서였다. 3,999개가 통과했고 하나(780614, 위)가 실패했다. 이 고침을 위해 미리 정한 범위는 Linux 870001–874000과 macOS 880001–880800이고, `e80910d`에서 돌렸다. 첫 실행: Linux 3,999개 통과와 하나 실패(873975), macOS 799개 통과와 하나 실패(880527). 둘 다 걸음의 잘못된 판정이었고(위의 둘째), 고친 뒤 같은 범위를 다시 돌렸다: `58619b9`에서 Linux 4,000개와 macOS 800개가 모두 통과했다. 그 실행이 세어 적은 "읽은 directory에 새로 왔다"의 수는 너무 크다: `q.md` 자신도 세고 있었다(판정에는 닿지 않는다, `5d4cba9`에서 고쳤다). `5d4cba9`에서 다시 돌리지 않은 까닭은 위의 둘째에 있다.

**깨 본 것**: 새 조건의 변형 아홉을 모두 시험이 잡는다(고침이 없다, 옛 이름이 비어도 묻는다, 그 이름 자신을 센다, 기억이 없어도 묻는다, 번호만 본다, 기다리는 이름이면 모두 묻는다, 온 것이 있을 때만 이름을 모은다, 정한 것도 묻는다, 다른 이름에 있음을 알고도 묻는다).

### 옛 이름의 다른 철자에 무엇이 있던 것 (`e42ad9a`)

규칙, 까닭, 네 build의 표, **답이 달라진 것 하나(a changed answer)**는 ADR-037 한계 28의 "옛 이름의 다른 철자에 무엇이 있던 것"에 있다. 고친 code는 `scan.go`의 한 곳이고 줄었다(7줄을 넣고 11줄을 뺐다).

**어떻게 찾았나.** 이 조건을 굽힌 mutant(N1-by-another-case-too)가 목록에 있었는데 compile되지 않았고, 돌리는 program은 그것을 잡힌 것으로도 산 것으로도 적지 않았다. 고쳐서 돌리니 살았고, 그 까닭을 찾다가 나왔다. 어느 reviewer도 보고하지 않았다.

- 그 목록 51개 가운데 셋이 compile되지 않았다(N1-by-another-case-too, H-nothing-older-is-kept, H-all-is-kept). 앞 목록 47개는 모두 compile된다. 이제 하나라도 compile되지 않으면 아무것도 돌리지 않는다. 셋의 앞의 결과는 없다: "돌리지 않았다"이다.
- **걸음은 이것을 찾을 수 없었다.** 걸음이 쓰는 이름에는 `q.md`의 다른 철자가 없고, 옮긴 파일의 옛 이름에 다른 철자로 무엇을 두지 않는다. 고정된 줄이 대신한다: 위의 192와 105. 걸음의 걸음은 바꾸지 않았다.
- 처음의 초안은 조건 둘을 더 지녔다. 그것을 굽힌 mutant 셋이 macOS에서 살아서 보니 전부터 있던 규칙(지움은 그 이름의 다른 철자에 있는 것과만 나간다)이 이미 말하는 것이었다. 그래서 뺐다. 그 초안과 지금 것은 표의 81개 줄 모두에서 같은 답을 낸다.
- 그 앞에 재어 본 더 작은 고침(조건만 뺀 것)은 240 가운데 24에서 지움을 혼자 내보냈고, 더 넓은 초안은 여느 이름 바꾸기 105 가운데 6을 물었다. 둘 다 넣지 않았다.
- **씨 762280**(소유자에게 물은 것)은 이것으로 달라지지 않는다. 항목 20의 줄 14가 고치기 전과 뒤에 같다. BL-318의 19줄짜리 고침은 그대로 얹히고, 얹으면 이 절의 줄은 모두 통과하고 그 한계를 적은 줄 하나만 달라진다. 제품에 넣지 않았다.

**같은 commit에 더한 줄.** 살아남은 mutant 아홉과 compile되지 않던 셋을 보고 썼다. 제품은 그 자리에서 옳았고 시험이 묻지 않고 있었다: 다른 이름에서 본 적이 있는 파일(N2-last-only, H-agreed-is-not-asked-about), 목록을 읽을 수 없는 directory에 보류된 파일이 있는 때(N6-not-held), `add --all`이 하는 말(N7-says-nothing), 목록이 받는 이름과 묻지 않는 길(O-list-of-an-invalid-name, O-list-proves-the-way), 묻는 것이 없는 look에서도 기억이 자라지 않음(H-all-is-kept).

이 code의 변이의 결과와 산 것의 판정은 아래 "깨 본 것"에 있다.

### 작성자가 찾아 고친 것: 거절의 안내대로 해서는 끝나지 않던 자리

변이의 줄을 쓰다가 하나를 찾았고(아래 표의 1), 같은 물음을 기계로 넓혀 더 찾았다. **고친 것은 답뿐이다**: 무엇이 막는지와 끝내는 길을 이름으로 말한다. 새 저장 형식은 없고, 받아들이던 명령을 거절하게 된 것도 없다. 다섯 다 24차 head `b0c4ed9`에 있었고 그 회차가 말하지 않았다. 표의 2, 3, 5는 23차 head `72c3912`에도 있었으므로 두 회차가 그 위를 지났다. 1과 4는 그 head에 없었다: 24차 앞의 수정이 들여왔다(같은 이력을 그 code에 돌려 보았다).

| | 상태 | volume | 명령 | `b0c4ed9`와 `e42ad9a`의 답 | 지금의 답이 말하는 것 | main(`59e8d3e`의 제품 code)의 답 |
|---|---|---|---|---|---|---|
| 1 | `H.md`가 충돌이고 여기 놓이지 않았고, 대소문자만 다른 `h.md`가 보류되어 기다린다(그 이름 위의 directory가 기다려도 같다) | 가르는 것 | `resolve` 둘 다 | "마지막 look이 본 것이 아니다: Worker가 보게 하라". 몇 번 보아도 같다 | `h.md`가 막고 있다. `h.md`를 밖으로 옮기거나 `config add h.md` | **이 상태가 없다**: `h.md`를 보류하지 않고 `H.md`를 놓으며 충돌이 저절로 끝난다 |
| 2 | 그 파일이 있을 수 있는 directory를 목록으로 읽을 수 없다(권한 0300) | 둘 다 | `resolve` 둘 다 | 1과 같다. 가르지 않는 volume에서는 "읽을 수 있는 파일로 만들라"(거기에는 아무것도 없다) | 어느 directory인지. 읽을 수 있게 하거나 밖으로 옮긴다 | `--mine`은 받아들인다. `--theirs`는 가르는 volume에서 받아들이고, 가르지 않는 volume에서 "그대로 둔다"로 거절하며 look 뒤에도 같다 |
| 3 | 아무것도 없고, 그것이 있을 directory가 다른 철자로 있다 | 가르지 않는 것 | `resolve` 둘 다 | `--mine`은 1과 같다. `--theirs`는 "읽을 수 있는 파일로 만들라"(거기에는 아무것도 없다) | 그 directory에 이 경로의 이름을 주거나 밖으로 옮긴다 | `--mine`은 받아들인다. `--theirs`는 2와 같다 |
| 4 | 보류된 이름에 link(directory, 읽을 수 없는 것)가 있고 revision에 그 이름의 파일이 있어 놓이지 않았다 | 둘 다 | `add`, `add --all` | "어느 look도 말하지 않았다: Worker가 보게 하라". 몇 번 보아도 같다. (`e42ad9a`는 directory면 옮기거나 이름을 바꾸라고 덧붙였고, link는 말하지 않았다) | 그 이름의 읽을 수 있는 파일로 만들거나 밖으로 옮긴다 | **이 상태가 없다**: 보류하지 않으므로 "is not a file that is held back"이고, link는 `file.unsafe`로 남는다 |
| 5 | 충돌 중인 `H.md`의 자리에 다른 철자의 파일이 있고, 그것이 보류된 파일의 hard link다 | 가르지 않는 것 | `resolve --mine` | 거절. "쓰기가 끝나기 전에 실패했다. Worker를 돌린 뒤 다시 하라"고 하지만 쓴 것은 없다: 세 번 되풀이해도 파일, 기록, 나간 것이 앞뒤로 같았다(재었다) | 같은 조건으로 조금 먼저 거절한다: 이 이름의 파일로 만들거나 밖으로 옮긴다 | 받아들인다. 보류된 파일의 내용이 `h.md`로 나갔다 |
| 6 | 적용이 끝나지 않았고, look도 끝내지 못한다 | 둘 다 | 모두 | "Worker를 돌린 뒤 다시 하라" | 위의 말에 더해, look 뒤에도 같으면 `config status`가 무엇을 기다리는지 말한다고 한다 | 재지 않았다 |

`b0c4ed9`와 main의 칸은 같은 이력을 그 code에 돌려 적었다(시험은 저장소에 없다). `config status`도 1에서 막는 이름을 말한다. `TestReport25ARefusalNamesWhatEndsIt`가 상태마다 답, look과 거절이 아무것도 바꾸지 않는 것, 답이 말하는 길마다 끝나는 것을 본다. 반대쪽도 본다: look이 끝내는 상태에서는 답이 전과 같고 look 하나 뒤에 같은 명령을 받는다(`TestReport25ARefusalSendsToALookWhereOneEndsIt`). 표의 6은 `TestReport25ACommandSaysWhereAnApplicationLeftIsExplained`, status의 글은 `TestStatusNamesWhatKeepsAFileOut`이다.

**어떻게 넓혔나**: 무작위 걸음의 둘째 걸음마다 look을 세 번 하고, 모든 이름에 모든 명령을 물어(행하지 않고) look 뒤에도 같은 거절을 적었다. 고치기 전 제품에서 Linux 800001부터 1,500걸음, macOS 800001부터 150걸음, 둘째 Mac 820001부터 1,000걸음. 가장 흔한 것은 표의 4와 2였다. Linux의 같은 1,500걸음에서 look 세 번 뒤에도 같던 거절 가운데(고친 뒤의 칸은 commit한 것보다 앞의, 더 큰 꼴로 잰 것이다. 줄인 뒤에는 이 걸음을 다시 돌리지 않았다):

| | 고치기 전 | 고친 뒤 |
|---|---|---|
| "마지막 look이 본 것이 아니다" | 448 | 0 |
| "어느 look도 말하지 않았다" | 2,628 | 0 |
| 할 일을 이름으로 말하지 않는 것 | 위의 둘 | 0 (모두 69,251) |
| "읽을 수 있는 파일로 만들라"인데 거기 아무것도 없는 것 | 0 | 0 |

걸음은 두 번 모두 1,500이 통과했다. 그리고 상태(충돌, 표시, 보류) × 그 이름에 있는 것 × directory와 다른 이름의 모양 × 명령 × 길의 표 7,680칸에서, 거절이 말하는 대로만 따라가 끝나는지 보았다. commit한 꼴로 둘째 Mac(macOS 27.0.1, 가르지 않는 volume)에서 **7,678칸이 통과했고 2칸이 남았다**. 둘은 같은 자리다: 보류된 파일의 hard link 곁에 읽을 수 없는 파일이 있을 때의 `add --all`이고, 답은 "cannot be read as a file of this name"이라며 무엇이 문제인지 말하지만 할 일을 문장으로 적지는 않는다. look으로 보내지도 않는다(그 뒤에 고쳤다: 다음 절의 9. 이 표가 말하지 않은 것도 거기 있다). 그 앞의, 줄인 꼴에서는 한 칸이 더 실패했다: 목록으로 읽을 수 없던 동안 다른 PC가 다시 바꾼 파일이 다른 철자의 directory에 있으면 `--mine`이 전처럼 look으로 보냈고 look은 끝내지 못했다. 답을 줄이면서 뺀 세 줄 때문이었고, 되돌렸다. 그 상태는 이제 시험의 행이다. 마지막 실행들에서 새 종류가 나오지 않아 찾기를 거기서 멈췄다. 나머지 거절의 글은 손으로 읽었다: **목록이 전부라는 증명은 아니다.** 이 도구들은 저장소에 없다.

**같은 말을 하는 다른 거절과 look이 그것을 끝내는 까닭**:

| 거절 | 왜 look이 끝내나 |
|---|---|
| directory가 다른 것이다(`ErrOtherDirectory`) | look이 그 directory를 받아들이고 표시를 쓴다 |
| 전 형식의 기록이다 | 첫 look이 옮긴다 |
| 끝난 적용의 journal이 남았다 | Worker가 치운다 |
| `add --all`: 어느 look도 보여 주지 않았다 | 모든 look이 보류된 이름마다 까닭을 적는다 |
| 같은 이름에 다른 것이 있고 아직 보지 않았다 | look이 그 하나하나에 제 말을 준다 |
| 기다리는 파일의 다른 이름인데 아직 보지 않았다 | 위와 같다 |
| look 뒤에 저장했거나 지웠다 | 다음 look이 지금 것을 본다. 계속 저장하는 프로그램은 답이 먼저 멈추라고 한다 |
| directory의 이름을 적는 파일이 없거나 비었다(status의 글 둘) | Worker가 다시 쓴다 |
| 다른 directory에서 찾았거나, 시작한 뒤 보지 않았다 | look이 찾은 자리를 적는다 |
| `--theirs`: 적용한 revision이 이 PC에 온전하지 않다 | 연결된 Worker가 다시 받는다 |
| 쓰기가 끝나기 전에 실패했다 | look이 끝내거나 되돌린다. 표의 5만 아니었다 |

**이 수정의 변이**: 고친 줄마다 27개를 만들었고 모두 compile된다. 위의 행에 대고 이 Mac의 두 volume에서 하나씩 돌렸다. 시험이 제가 도는 volume을 출력에 적고, 돌리는 도구가 그것을 확인한다. 가르지 않는 volume에서 22개, 가르는 volume에서 18개를 잡았고, 어느 한쪽에서라도 잡힌 것이 **26개**다. 한쪽에서만 잡히는 것은 그 상태가 그 volume에만 있기 때문이다. 하나가 두 곳 모두에서 살았다(`above-first`: 까닭 둘이 함께 있을 때 어느 것을 먼저 말하는지). 이름에 아무것도 없다고 알려면 그 길의 directory를 모두 목록으로 읽을 수 있어야 하므로 그 둘이 함께 있는 상태가 없다고 읽었다: 읽은 것이고 증명한 것이 아니다. 앞의 꼴에서는 넷이 두 곳 모두에서 살았고, 그래서 행 넷을 더했다. **결과로 치지 않은 실행**: 그 앞의 한 번은 가르는 volume에서 돌린다고 해 놓고 가르지 않는 volume에서 돌았다(시험의 임시 directory가 다른 환경 변수를 따랐다). 버렸고, 그 뒤로 volume을 확인한다.

### 같은 물음 셋 더: 무엇에게 그 이름을 주라는가 (`801dfea` 뒤)

`801dfea`의 답은 다섯 자리를 끝냈지만 셋이 더 있었다. 이번에도 답뿐이고, 잃거나 묻지 않고 나간 것은 없다. 규칙과 저장 형식은 그대로다. 24차 head `b0c4ed9`에서도 세 상태는 끝나지 않았고 그 회차가 말하지 않았다(그 code에 돌려 보았다). 답이 늘 같은 글은 아니다: 7의 `--theirs`와 8은 아래와 같은 답, 7의 `--mine`은 "쓰기가 끝나기 전에 실패했다", 9는 앞 표의 4처럼 "어느 look도 말하지 않았다"이다. **reviewer의 지적이 아니라 작성자의 실행이 찾았다**: 첫째는 소유자가 정한 macOS 820001–822000을 `801dfea`에서 돌린 것이, 둘째와 셋째는 그 뒤의 더 엄한 표가 찾았다.

| | 상태 | volume | 명령 | `801dfea`의 답 | 지금의 답 |
|---|---|---|---|---|---|
| 7 | 파일은 거기 있고 그 위의 **directory**가 다른 철자다(씨 820165, 820924: 그 파일의 둘째 이름도 기다린다. 둘째 이름이 없어도 `--theirs`는 같다) | 가르지 않는 것 | `resolve` 둘 다 | "이 이름의 읽을 수 있는 파일로 만들라". 파일에 그 이름을 주어도(`mv D/h.md d/h.md`) 아무것도 달라지지 않고 같은 답이 온다 | 그 directory에 이 경로의 이름을 주거나 밖으로 옮긴다 |
| 8 | 보류된 `h.md`의 곁에서 `H.md`가 충돌로 기다린다 | 가르는 것 | `add`, `add --all` | "둘을 함께 말하거나 **둘 가운데 하나를** 밖으로 옮기라". `H.md`를 옮기면 충돌은 그대로 기다리고 같은 답이 온다 | 옮길 것으로 `h.md`를 말한다. 둘 다 보류된 것이면 전과 같다 |
| 9 | 기다리는 파일의 둘째 이름을 읽을 수 없다(위의 표에서 남은 2칸이 이것이다) | 둘 다 | `add`, `add --all` | "이 이름의 파일로 읽을 수 없다"에서 끝난다 | 위에 더해, 읽을 수 있게 하거나 밖으로 옮기고 Worker가 보게 하라 |

**앞의 표 7,680칸은 왜 이것을 말하지 않았나.** 까닭이 둘이다. (1) "둘째 이름이 있다"와 "directory가 다른 철자다"가 한 축의 두 값이어서 함께 오는 칸이 없었다. (2) 답을 따라가는 쪽이 말보다 친절했다: "이 이름의 파일로 만들라"에 파일뿐 아니라 directory의 이름도 바꾸었다. 시험의 행 하나도 그랬다. 이제 따라가는 쪽의 규칙은 하나다: **말한 것만, 말한 것에게, 말한 이름으로 한다.** 다음에 무엇이 남는지는 다음 거절이 말해야 한다. 시험의 행도 그 규칙을 따른다(답이 둘 이어지는 행 셋에 둘째 답을 적었다).

**더 엄한 표**: 앞의 표에 값 넷(둘째 이름, 그것과 directory의 철자, 그것과 파일의 철자, 보류된 파일의 hard link와 directory의 철자)을 더해 11,520칸이고 그 규칙으로 따라간다.

| code | volume | 통과 | 실패 | 실패한 것 |
|---|---|---|---|---|
| `801dfea` | 가르지 않는 것 (둘째 Mac) | 11,340 | 180 | 7번 148, 9번 32 |
| 7번만 고친 초안 | 가르는 것 (Linux) | 11,438 | 82 | 8번 4, 9번 12, 따라가는 쪽이 없는 파일을 옮기려 한 것 66 |
| `27bba67`에 넣은 꼴 | 가르는 것 (Linux) | **11,520** | **0** | |
| `27bba67`에 넣은 꼴 | 가르지 않는 것 (둘째 Mac) | **11,520** | **0** | |

66칸은 빼지 않았다: 따라가는 쪽을 고쳐(없으면 거기 있는 쪽을 옮긴다) 모두 다시 돌렸다.

**말 말고는 달라진 것이 없다는 것을 재었다.** 같은 상태 5,760가지(길을 뺀 것)에서 `801dfea`와 지금 것에 같은 명령을 주고, 받아들였는지, `add --all`이 어느 이름을 뺐는지, 돌려준 것, 기록, 파일과 권한, 다른 PC로 나간 것을 명령 직후와 look 셋 뒤에 적었다. 그리고 답이 무엇이든 늘 같은 다음 걸음 둘(목록을 읽을 수 있게 한다, directory에 이름을 돌려준다) 뒤에 되풀이했다. **Linux에서도 가르지 않는 volume에서도 5,760칸이 모두 같았다**(명령 17,280번 가운데 받아들인 것 6,678과 6,051). 견주기 전에 맞춘 것은 셋이다: 파일의 번호, `.aeos-kept` 아래 이름에 든 시각, directory의 표시 파일에 든 무작위 글. 시각을 맞추기 전에는 Linux에서 972칸이 달랐고 모두 그것이었다. 견주는 도구가 다름을 말하는지도 보았다: 8번과 9번의 자리에 받아들임을 하나씩 심은 build에서 96칸 가운데 8칸을 다르다고 했다. 처음 심은 것 하나(7번의 자리)는 다르다고 하지 않았는데, 그 자리는 뒤의 다른 조건이 어차피 거절하기 때문이다.

**걸음의 판정을 바꾼 것**(더 묻는다): 걸음은 거절이 directory를 말하면 그 directory에만 그 이름을 주고, 그 뒤에 그 경로가 더 기다리면 결함으로 친다. 이웃한 결함 셋(그 뒤에도 기다린다, 파일이 다른 것이다, 파일이 없다)을 심어 본다(`TestTheWalksFollowTwoRenamesARefusalAndTheRunbook`의 820165의 행 넷). 두 씨는 고정 목록에 있다.

**이 수정의 변이**: 24개를 만들었고 모두 compile된다(처음에 하나가 되지 않아 아무것도 돌리지 않았고, 고쳐서 처음부터 돌렸다). 두 volume에서 하나씩 돌렸다. 가르지 않는 volume에서 17개, 가르는 volume에서 10개, 어느 한쪽에서라도 잡힌 것이 **20개**다. 첫 실행에서는 16개였고, 그래서 물음 넷을 더했다: 셋은 전부터 있던 조건이다(`TestReport25WhatIsSaidOfNothingBeingThere`). 네 개가 산다. 둘은 읽기가 오류로 끝나는 길이다(`in-error-lost`, `own-in-error-lost`: 시험이 그 오류를 만들지 않는다). 둘은 까닭 둘이 함께 있을 때 어느 것을 먼저 말하는지다(`in-over-unseen`, `in-unlisted-too`): 목록을 읽을 수 없는 directory가 있으면 철자를 말하지 않으므로 함께 있는 상태가 없다고 읽었다. 앞 절의 `above-first`와 같은 까닭이고, 읽은 것이지 증명한 것이 아니다.

**가까운 시험**: 가르지 않는 volume의 첫 실행에서 시험 하나(`TestReport25ASecondNameThatIsNotThereToReadStays`)가 실패했다: 전의 글을 끝 글자까지 붙들고 있었다. 새 글 전체를 붙들도록 고쳤다. 그 뒤 Linux 3,291 통과에 119 건너뜀, 가르는 volume(다른 것을 함께 돌리지 않았다) 3,298에 112, 가르지 않는 volume 2,166에 237, 실패는 없다. 마지막 것은 변이를 보고 물음 넷을 더하기 전의 것이고, 더한 것은 거기서 따로 돌려 통과했다.

### 걸음이 더 찾은 넷과, 조건 넷을 대신한 규칙 하나 (`523717e`, 2026-12-31)

`27bba67`에서 미리 정한 범위와 남겨 둔 범위를 돌렸다. 다섯이 실패했다. 하나는 걸음의 물음이 틀렸고 넷은 제품의 결함이다: 옮긴 파일의 옛 이름의 지움이 묻지 않고 **혼자** 나갔다. 어느 reviewer도 보고하지 않았다. 내용은 언제나 이 PC의 새 이름에 온전히 기다렸다.

| 씨 | 범위 | 가장 짧은 걸음 | main `603b33a` | `b0c4ed9` |
|---|---|---|---|---|
| 850823 | macOS 예비 | `m`이 처음부터 닫혀 있어(0300) 그 안의 `m/s.md`가 이름으로 기다린다, look, `q.md`를 `m/s.md` 위로, rename으로 저장, `m`을 연다 | 둘 다 나간다 | 지움만 |
| 841903 | Linux 예비 | directory를 닫고 옮기고 저장하고 여는 것이 모두 look 둘 사이다. 옮긴 자리는 보류된 이름의 곁에서 기다리는 다른 철자다 | 둘 다 나간다 | 지움만 |
| 865460 | Linux 둘째 예비 | `d`의 이름을 `D`로 바꾼다, look, `D`를 닫는다, `q.md`를 기다리는 `D/h.md` 위로, rename으로 저장, `D`를 연다: 841903과 같은 꼴이다 | 둘 다 나간다(가르지 않는 volume에서는 지움만) | 지움만 |
| 866927 | Linux 둘째 예비 | `m`의 이름을 바꾸고 그 자리에 pipe를 둔다, look, 되돌린다, `q.md`를 `m/s.md` 위로, rename으로 저장 | 지움만 | 지움만 |
| 837720 | Linux 예비 | 읽을 수 없는 보류된 파일의 이름을 아주 다른 이름으로 바꾸고 읽을 수 있게 한다 | 나간다 | 나간다: 걸음의 물음이 틀렸다(아래) |

네 번째로 같은 자리(`cameTo`)에서 난 결함이라, 미리 적은 대로 조건을 더하지 않고 구조를 다시 보았다. 규칙과 표와 값은 [ADR-037](../../../docs/adr/ADR-037.md) 한계 28의 "기다리는 파일이 전에 어디 있었는가"와 한계 29 (카)에 있다. `scan.go`는 23줄 늘고 `uncertain.go`는 13줄 줄었다. 저장 형식은 바뀌지 않았다.

**해 보고 넣지 않은 것** (모두 사본에서만 돌렸다. 마지막 code의 결과가 아니다):

| 시제품 | 무엇을 하나 | 왜 넣지 않았나 |
|---|---|---|
| A | 지움을 붙들지 않고 기다리는 파일을 함께 내보낸다 | 다른 PC가 지운 파일을 묻지 않고 되살린다: 6칸 가운데 6(main도 6, 지금은 0) |
| B | 850823의 조건 하나만 더한다 | 841903이 남는다. 조건이 하나 더 는다 |
| D, E | 닫힌 directory의 파일의 정체를 기억한다 | 0300 directory 안은 들여다볼 수도 없다: 기억할 것이 없다 |
| 좁은 길 | 앞의 look이 보지 못한 것만 묻는다 | 소유자에게 함께 물은 것이다. 사본에 patch와 시험으로 있다. 841903과 865460이 열린 채로 남는다 |

**값을 잰 것.** 보류된 `h.md`를 저장하는 네 가지와 파일 50개가 없어지거나 옮겨지는 네 가지를 main, `b0c4ed9`, `27bba67`, 지금의 code에서 돌렸다(이 Mac, 가르지 않는 volume). rename으로 저장한 것과 `rm -r`이나 다른 파일 50개로 바꾸기가 같은 사이이거나 저장이 look 하나 뒤이면 지금은 50을 묻고 나머지 셋은 0이다. 그 밖의 열여섯 칸은 네 build 모두 0이다. 실제 `git switch`로도 돌렸다: 그 branch의 `h.md`가 다르면 50, 같으면 0이고, 돌아가면 50이 모두 끝나고 아무것도 나가지 않는다. RECOVERY의 두 block을 그대로 실제 `aeos-worker`로 돌려 50을 끝냈고 지움이 나갔다(`-`로 시작하는 이름이었다. 빈칸이 든 이름은 설정의 경로가 될 수 없다: `path.charset`. 시험은 그런 이름으로도 돌린다, `TestTheRunbooksWayOutOfManyRemovals`).

**없어진 값 하나.** `27bba67`까지 한계 29 (바)가 한 번 물었다. 이제 묻지 않는다(`TestReport24MineBesideAnotherIsNoArrival`. 앞의 표에는 전의 이름 `TestReport24MineBesideAnotherIsAskedAboutOnce`로 있다).

**규칙을 깨 보다가 찾은 것 하나 더: 어느 look도 그 이름에서 본 적이 없는 파일.** 새 규칙은 없어진 파일을 마지막으로 본 look에 기댄다. 변이 `known-now`가 죽지 않아 그것을 죽일 줄을 썼더니 고치지 않은 code에서 그 줄이 실패했다: revision의 이름인데 그런 look이 없는 때가 있다. 어느 reviewer도 보고하지 않았고 걸음도 찾을 수 없었다(보내기가 실패하는 단계와 보내는 동안 옮기는 단계가 없다: BL-296). 그 이름이 생기는 길 열여섯과 견줄 것 하나를 파일에 한 일 여섯과 곱해 102칸, 보내는 동안 옮기는 이력 108칸을 네 build와 두 volume에서 돌렸다. 표는 ADR-037 한계 28의 "어느 look도 그 이름에서 본 적이 없는 파일"에 있다.

| 108칸 | 지움만 | 둘 다 | 묻는다 | 아무것도 나가지 않고 묻지도 않는다 | main은 혼자가 아닌데 여기서는 혼자 |
|---|---|---|---|---|---|
| main `603b33a` | 48 | 28 | 0 | 32 | |
| `b0c4ed9` | 66 | 36 | 6 | 0 | 24 |
| `27bba67` | 30 | 36 | 42 | 0 | 12 |
| 고침이 없는 새 규칙(사본) | 24 | 36 | 48 | 0 | 12 |
| `523717e` | 12 | 36 | 60 | 0 | 2 |

(`27bba67`은 가르지 않는 volume에서만 돌렸다. 나머지는 두 volume이 같다.) 남은 열둘은 모두 다시 시작한 뒤이고 그때는 열려 있었다((파)와 (하)는 그 뒤 결정 42 ■ 2의 (나)가 한시적으로 받아들였다): ADR-037 한계 28 (타) 둘과 (파) 열이다. 둘에서 main은 그 파일도 지움도 보낸 적이 없다. 다른 PC들의 끝은 같고, 이 PR은 그 사이에 파일을 보냈다가 지움을 보낸다. 앞의 표에서 "main은 되돌려 놓는다"고 본 것은 보내는 **동안** 옮긴 파일이고 이 둘이 아니다. `--theirs` 뒤의 하나((하))도 열려 있다.

**(파)의 열이 받아들인 말에 드는가.** 결정 39 ■ 1이 받아들인 것은 "ADR-037 한계 28의 기존 (가), (나), (다), (바)에 기록된 **정확한 발생 조건에 한정한다**"이다. 그 문장들은 이렇다: (가) "look 둘 사이에, 또는 Worker가 멈춘 동안, 옮기고 고치기까지 했다", (나) "Worker가 멈춘 동안, 고치지 않고, **전부터 보류이던 이름** 위로 옮겼다". 부분마다 대조했다. 한 부분이라도 맞지 않으면 열려 있다.

| 칸 (모두 `h.md` 위로 옮기고, 다음 look 전에 다시 시작한다) | 견준 문장 | Worker가 새 이름의 파일을 보고 옮긴 것임을 몰랐고, 다음 look에서 지움이 나갔다 | 전부터 보류이던 이름 | 고쳤는가 | 언제 옮겼는가 | 새 이름에 사용자의 내용이 온전하다 | 결과 |
|---|---|---|---|---|---|---|---|
| 새 파일, 보낸 뒤 look이 보았다, 그대로 | (나) | 맞다 | 맞다 | 맞다: 고치지 않았다 | **"멈춘 동안"만 맞다** | 맞다 | 멈춘 동안 옮겼으면 모두 맞는다. 마지막 look과 멈춤 사이에 옮겼으면 맞지 않는다: **열려 있다** |
| 이름을 바꾼 파일, 같다 | (나) | 맞다 | 맞다 | 맞다 | 같다 | 맞다 | 같다 |
| 고친 파일, 같다 | (나) | 맞다 | 맞다 | 맞다: 고친 것은 옮기기 전이고, 이미 보냈다 | 같다 | 맞다 | 같다 |
| 새 파일, 보낸 뒤 look이 보았다, rename으로 저장 | (가) | 맞다 | (가)는 묻지 않는다. 그렇다 | 맞다: 고쳤다 | 문장은 "look 둘 사이에, 또는 멈춘 동안"이라 둘 다 맞다. 한계 28의 표에는 멈춘 동안의 줄만 있다 | 맞다: 고친 내용이다 | 멈춘 동안이면 모두 맞는다. 마지막 look과 멈춤 사이는 문장에는 맞고 표에는 줄이 없다: **열어 둔다** |
| 이름을 바꾼 파일, 같다 | (가) | 맞다 | 같다 | 맞다 | 같다 | 맞다 | 같다 |
| 고친 파일, 같다 | (가) | 맞다 | 같다 | 맞다 | 같다 | 맞다 | 같다 |
| 이름을 바꾼 파일 둘(그대로, 저장), **아직 보내지 못했다** | 없다 | 맞다 | 맞다 | | | 맞다 | 기록된 조건에 "보내지 못한 채"가 없다. 옛 이름은 revision의 이름이 아니라 만들어 둔 revision의 이름이다: **열려 있다** |
| 고친 파일 둘(그대로, 저장), **아직 보내지 못했다** | 없다 | 맞다 | 맞다 | 옮기기 전에 고친 것을 보내지 못했다 | | 맞다 | 같은 까닭으로 **열려 있다** |

시험은 여섯에서 옮긴 때를 가르지 않는다: look과 look 사이에는 아무것도 돌지 않으므로 멈추기 전과 뒤가 같은 상태다. 그래서 여섯을 받아들인 것으로 세지 않고 열린 것으로 둔다. 결정 38 ■ 2의 다른 조건(격리된 환경, 폐기할 수 있는 자료)은 칸이 아니라 쓰는 곳에 걸리고 여기서도 같다.

**여느 일의 값은 달라지지 않았다.** 이 고침의 앞뒤를 견주었다: 여느 저장 140칸, 긴 이력 240칸, 앞의 표 208·240칸이 두 volume에서 칸마다 같다. 새 파일 50개로 96칸을 따로 돌렸다(기다리는 것 넷 × 때 넷 × 한 일 여섯, 가르지 않는 volume). 기다리는 것이 없거나 건드리지 않았거나 제자리에서 저장했으면 하나도 묻지 않는다. 기다리는 `h.md`를 같은 사이에 rename으로 저장하고 50개를 지우거나 다른 파일로 바꾼 여덟 칸에서 50을 묻는다: 그 가운데 넷(보내는 동안과 보내지 못한 채)이 이 고침이 새로 묻는 것이다. main은 묻지 않고, 보내는 동안의 열두 칸에서 치운 50개를 옛 이름에 다시 놓는다. **하나 더 묻는다**: 이 PC의 첫 look이 끝나기 전에(또는 그 look이 실패하는 동안에) 방금 놓인 파일을 지우면 전부터 있던 보류된 파일이 있기만 해도 묻는다.

**look 하나의 시간과 look이 지니는 것** (`27bba67`과 `523717e`, 파일 1,900개, 둘째 Mac. 부하는 4–8이었고 다른 일의 시험이 그 가운데 몇 번 함께 돌았다. 이 Mac은 memory가 모자라 거기서 잰 시간은 쓰지 않는다). 시계로는 가를 수 없었다: 같은 build의 같은 일이 그 Mac의 processor가 느리게 돌 때와 빠르게 돌 때 둘로 갈린다(기다리는 것이 없을 때 68과 83밀리초, 2,000일 때 144와 170밀리초). `27bba67`에서도, `523717e`에서도 그렇다. 처음 세 번씩 잰 것은 한 줄 안에서 71–138밀리초로 흔들려 쓰지 않았다. 그래서 processor가 한 명령의 수를 셌다(look 150번과 준비를 함께, 두 번씩):

| 기다리는 것 | `27bba67` | `523717e` | 차이 |
|---|---|---|---|
| 0 | 219.6, 241.9 | 219.7, 243.2 (10억) | +0.1%, +0.5% |
| 100, look마다 하나를 rename으로 저장 | 231.6, 253.0 | 231.3, 252.3 | −0.1%, −0.3% |
| 2,000 | 469.1, 500.8 | 481.7, 497.8 | +2.7%, −0.6% |
| 2,000, look마다 하나를 rename으로 저장 | 493.4, 499.5 | 462.5 (한 번은 내가 다른 것을 끝내다가 함께 끝냈다) | |

열의 하나에 못 미치고, look 하나는 0.2초 아래라 30초 기준에 닿지 않는다. 지니는 것: 시험 process의 가장 많은 memory가 두 build에서 33과 33 MB, 2,000이 기다릴 때 38과 38 MB다. 새 파일 1,900개를 보내지 못한 채 look 60번: 지운 때 42와 43 MB, 다섯씩 고쳐 쓴 때 45와 45 MB다. 본 것을 적어 둔 이름은 1,902개에서 2,001개가 되었다(보내는 중인 파일도 적는다). 앞의 look의 것은 1,960개 이름에 하나씩 남는다.

**기대를 바꾼 시험.** 결정 38 ■ 2 ②와 39 ■ 1이 한시적으로 받아들였던 줄 다섯(28 (a) 도는 동안, (c), (f) 셋)이 이제 묻는다: 받아들였던 말이 줄에 남아 있다. `TestReport24WhereAFileOfTheScopeMayBeMoved`의 "rename으로 저장, 도는 동안" 18줄, 가르는 volume의 `TestWhatStandsAtTheOldNameInAnotherCase` 24줄, `TestReport25AFileThatLeftItsNameIsNotRemovedElsewhere`의 둘도 그렇다. **묻지 않기를 요구하던 셋**은 뒤집었고 "규칙의 값"이라고 적었다(소유자 결정 42 ■ 1이 한시적으로 받아들였다): `TestDecision38WhatWaitsCostsAnOrdinarySaveNothing`의 줄 하나, `TestReport25WhatElseMayComeBetween`의 줄 하나, `TestReport25WhatComesToLightBelowAMarkWasThere`(변이 `below-though-held` 때문에 내가 만든 시험이다. 어느 reviewer의 지적도 아니다).

**걸음의 판정을 바꾼 것.** 셋은 엄해졌다: 옮기기 앞에 rename으로 저장한 파일을 놓아 주던 것, 표시된 이름 아래의 새 자리를 따로 세던 것, 저장 뒤에 따라가지 않던 것을 없앴다(그 자리의 시험 `TestTheWalksAskWhereSomethingElseStoodAtTheOldName`에 여덟 줄). **하나는 넓혔다**(837720): 읽을 수 없던 보류된 파일을 아주 다른 이름으로 바꾸고 읽을 수 있게 하면 그 파일이 나간다. 소유자 결정 38 ■ 2 ①이 받아들인 것과 같은데, 걸음은 status의 말이 `held`일 때만 알아보았고 사용자가 본 마지막 말은 `file.unsafe`였다. 이제 장부가 그 이름을 보류로 지니고 있었고 바로 그 이름에서 바꾸었을 때만 놓아 준다. 장부가 보류로 지니지 않은 이웃은 여전히 결함으로 친다(심은 결함의 줄이 있다).

**셋째 예비 범위에서 실패한 하나(906625).** `523717e`에서 Linux 900001–912000의 12,000개 가운데 하나가 "K.md에서 기다리는데 아무 말도 없다"로 실패했다. 가장 짧은 걸음: `k.md`를 고쳐 게시한다, 보류된 `h.md` 곁에 그 둘째 이름 `H.md`를 만든다(기다린다), `H.md`를 `K.md`로 바꾸는 같은 때에 다른 PC가 `k.md`를 지운다. 잃은 것도, 묻지 않은 지움도, 풀린 보류도 없다. `K.md`는 다음 확인에 나갔다.

- **걸음의 물음이 틀렸다**: 780614와 같은 일이다(결정 38 ■ 2의 ①). 걸음은 고친 파일이 나간 것인지를 **지금의 revision**에서만 찾았고, 여기서는 다른 PC가 그 사이에 지웠다. 이제 이 PC가 따르는 장부와 같은 내용이면 나간 것으로 본다(`agreed`).
- **판정을 넷째로 넓힌 것이다(a relaxation of a judge)**: 25차의 reviewer에게 이름을 대어 말한다. 이웃한 결함은 그대로 찾는다: 고친 것이 아직 나가지 않았으면 `K.md`는 기다려야 하고, 그 말을 잃으면 "published: E1! at K.md"다(`TestTheWalksFollowTwoRenamesARefusalAndTheRunbook`의 세 줄).
- **build마다**: 같은 씨가 `b0c4ed9`, `27bba67`, `523717e`, 그리고 새 규칙에서 똑같이 실패한다(고치기 전의 판정으로). main에는 걸음이 없어 손으로 했다: main은 `H.md`도, 이어서 `K.md`도 게시한다. 이 build는 `K.md`만 게시한다. main보다 나쁜 것이 없다.
- 씨는 고정 목록에 있다. 판정이 놓아 주는 것이 늘었을 뿐이라 통과한 걸음은 다시 실패하지 않는다. 그래도 정한 대로 그 부분(906001–909000)을 고친 판정으로 다시 돌렸다(위의 표).

**넷째 예비 범위에서 실패한 하나(936607).** `3d43de8`에서 Linux 930001–942000의 12,000개 가운데 하나가 "q.md의 지움이 나갔고, 파일은 d/q.md에 있다"로 실패했다. 걸음: `d`를 0300으로 한다, 다른 PC의 revision이 `D/k.md`를 지닌다, `q.md`를 `d/q.md`로 옮긴다, look이 장부를 쓰지 못한다, `d`를 연다. 다음 look 둘 뒤에 지움이 나간다. macOS에서도 같은 줄로 실패한다.

- **가장 짧은 이력에는 닫힌 directory도 실패한 look도 없다**: `q.md`를 `d/q.md`로 옮기고 다른 PC가 `D/...`를 지닌다. 48칸(상태 여섯 × 이름 넷 × 그대로와 고친 것)을 build 일곱에서 두 종류의 volume으로 돌렸다. main보다 나쁜 칸은 없다. 닫힌 `d`를 본 look이 끝까지 간 칸에서는 `bd1012d`부터 묻고, main과 `b0c4ed9`는 지움을 보낸다.

| 상태(옮긴 뒤, 다른 철자가 있는 칸) | main | `b0c4ed9` | `bd1012d`, `27bba67`, `523717e`, `0adf45a`, `3d43de8` |
|---|---|---|---|
| `d`를 언제나 나열할 수 있다 | 혼자 나간다 | 같다 | 같다 |
| 닫혔고 look이 오기 전에 열렸다 | 혼자 나간다 | 같다 | 같다 |
| 닫힌 것을 본 look이 장부를 쓰지 못했다(다시 시작했든 아니든) | 혼자 나간다 | 같다 | 같다 |
| 닫힌 것을 본 look이 끝났다(다시 시작했든 아니든) | 혼자 나간다 | 같다 | **묻는다** |

  macOS에서 `D`가 옮기기 **앞에** 있었으면 어느 build에서나 둘 다 나간다(그 volume에서 둘은 한 directory다). 다른 철자가 없는 칸은 둘 다 나가거나 묻는다.
- **어디서 왔나.** 새로 생긴 것이 아니다: 같은 씨가 `bd1012d`, `27bba67`, `523717e`의 걸음에서도 같은 줄로 실패한다. 앞의 범위에는 이 씨가 없었다.
- **무엇에 드는가.** 상태는 ADR-037 "승인을 기다리는 것" 항목 20의 (2)와 같은 글이고, 그것을 결정 36 ■ 2-2가 한시적으로 받아들였다. (2)는 때를 말하지 않으며 여기서는 다른 철자가 옮긴 뒤에 왔다. 조정 agent의 읽기이고 판정이 아니다. 결정 38 ■ 2의 ①부터 ③, 39와 그 보충, 40, 42 ■ 2의 (가)부터 (다)와 ■ 4는 이것을 말하지 않는다: 762280(결정 42 ■ 4)은 **파일**의 철자다.
- **이 PC의 내용.** 고친 것도 look마다 온전하다. 그 뒤 다른 PC가 내용이 다른 `D/q.md`를 보낸 네 칸(지움이 나가기 앞과 뒤, 그대로와 고친 것)에서 두 volume, 두 build 모두 `d/q.md`를 덮지 않았다. status는 그 칸들에서 충돌이 아니라 `path.case_conflict`를 보인다.

**판정을 바꾼 것(걸음에서 다섯째, 모두 여섯째로 넓힌 것이다. a relaxation of a judge).** 닫힌 directory로 옮긴 `q.md`를, 끝까지 가지 못한 look도 "보고 말했다"로 세고 있었다. 이제 **끝까지 가지 못했고 장부에 `q.md`의 말이 없으면** look이 오지 않은 것으로 센다. 같은 commit에서 **엄해진 것**: 그 directory가 열린 뒤에 혼자 나간 지움은 전에는 아예 보지 않았다. 이제 새 이름이 항목 20이 말하는 (1) 충돌이거나 (2) `path.case_conflict`일 때만 놓아 준다. 나머지는 결함이다. 심은 이웃 다섯이 두 system에서 잡히고, 심지 않으면 조용하다(`TestWhatTheWalksLeaveOutHidesNoFaultNextToIt`): 새 이름을 보낼 수 있는데 지움이 혼자 나간다(실패한 look 뒤, look이 없던 뒤), 장부를 쓴 look 뒤에 혼자 나간다, 말을 쓴 뒤 실패한 look 뒤에 혼자 나간다, 그리고 936607 자신이다. 씨는 고정 목록에 있고, 같은 범위 둘을 `56f0135`를 담은 `7d6468b`에서 처음부터 다시 돌렸다(위의 표). 그 뒤의 `a8e9884`, `f6cea64`, `9ebc19e`, `319c504`는 고정된 줄만 더한다: `git diff --name-only 7d6468b 319c504`는 `internal/worker/configsync/`의 `inflight_test.go`, `long_fault_test.go`, `unanswered_test.go` 셋이고, 제품도 걸음도 판정도 아니다. 그래서 두 범위는 그대로 센다.

**무작위로 고른 걸음 하나가 빨갰다(213582046985284, macOS, 2027-01-01).** `TestWalkOfNamesInEveryCase`는 범위를 주지 않으면 실행마다 새 걸음 24개를 무작위로 고른다(CI의 macOS와 Linux에서도 그렇다). 산 변이를 package 전체에 대던 실행 열한 번의 264개 가운데 하나가 실패했다: "no way out: d/h.md waits after what its command said was done". 심은 결함(`ours-no-proposals`)의 탓이 아니다: 심은 것과 심지 않은 제품에서 세 번씩 돌려 여섯 번 모두 같은 줄로 실패했다. 위의 범위들에 있던 걸음이 아니다.

*무엇인가.* 대소문자를 가르지 않는 volume에서만 있다. 충돌한 `d/h.md`의 파일을 `d/H.md`로, directory를 `D`로 바꾸었고, 그 파일에 둘째 이름(hard link)이 있다. `config resolve --mine d/h.md`는 directory에 이름을 주라고 거절하고, 그렇게 하고 look 뒤에 다시 하면 파일에 이름을 주라고 거절하고, 그것도 하면 끝난다. 두 답 모두 맞고 저마다 한 걸음 나아간다. **걸음이 첫 답만 밟고 둘째 답을 "길이 없다"고 불렀다**: 걸음의 물음이 틀렸다. 제품은 바꾸지 않았다.

열두 이력을 답이 말하는 글자 그대로 따라 했다(둘째 Mac, 제품은 `559fb34`, main은 `603b33a`). 칸은 끝나기까지의 거절 수다.

| 바뀐 이름 | 둘째 이름 | `--mine`, 이 PR | `--mine`, main | `--theirs`, 이 PR | `--theirs`, main |
|---|---|---|---|---|---|
| directory와 파일 | 없다 | 0 | 0 | 2 | **다섯 번에 끝나지 않았다** |
| directory와 파일 | 있다 | **2** | 0 | 2 | **다섯 번에 끝나지 않았다** |
| directory | 없다 | 0 | 0 | 1 | **다섯 번에 끝나지 않았다** |
| directory | 있다 | **1** | 0 | 1 | **다섯 번에 끝나지 않았다** |
| 파일 | 없다 | 0 | 0 | 1 | 1 |
| 파일 | 있다 | **1** | 0 | 1 | 1 |

- **main에 없는 값**: 둘째 이름이 있으면 `--mine`이 이름마다 한 번씩 더 묻는다. main은 곧바로 받는다. 까닭은 한계 42 (라)에 있는 규칙이다(기다리는 파일의 둘째 이름도 기다린다).
- **main보다 나은 것**: main의 `--theirs`는 "다른 철자로 있다"고만 하고 directory를 말하지 않는다. 그 말대로 파일에 이름을 주어도 같은 답이 온다. directory에 이름을 주는 것은 main에서 돌리지 않았다.
- 이 PR에서 잃은 것은 없다. `--mine`이면 내용이 온전하고 다른 PC로 나가고, `--theirs`면 그 명령이 하는 대로 `d/h.md`가 다른 PC의 것이 된다. 거절되는 동안에는 아무것도 나가지 않는다. 둘째 이름은 온전하고 `held`다. `TestReport25ARefusalForEachNameWithAnotherCase`가 열두 이력을 지닌다.

**판정을 바꾼 것(걸음에서 여섯째, 모두 일곱째로 넓힌 것이다. a relaxation of a judge, `fb8ef18`).** 걸음은 이제 둘째 답도 밟는다. 셋이 모두 참일 때만이다: 첫 답이 directory를 말했고, 파일이 정말 다른 철자로 있고, 둘째 거절이 "이 이름으로 읽을 수 있는 파일로 만들라"는 그 글자다. 그 뒤에 내용이 온전한지에 더해 **다른 PC가 그 내용을 가졌는지**를 묻는다. 심은 이웃 여덟이 빨갛다(`TestTheWalksFollowTwoRenamesARefusalAndTheRunbook`): 둘을 다 해도 기다린다, 파일이 다른 것이다, 파일이 없다, 다른 PC가 다른 것을 가졌다, 첫 답이 다시 온다, 둘째 답이 다시 온다, 셋째 답이 온다, 그 자리에 link가 있다. 마지막 넷은 전처럼 "no way out"이다.

**범위를 다시 돌리지 않은 까닭.** 새 갈래는 `respells`에서 전에 곧바로 "no way out"을 적던 `if` **안에** 있다(`git diff 5ae115d5 fb8ef18a -- internal/worker/configsync/r29_walk_test.go`). 통과한 걸음은 그 `if`에 들어간 적이 없으므로 하는 걸음이 전과 같다. 두 범위에서 통과한 것을 저마다 300개씩 다시 돌려 새 갈래의 수를 세었다: Linux 930001–930100, 936001–936100, 941901–942000과 macOS 950001–950100, 951001–951100, 951901–952000, 600개 모두 통과하고 **0번**이다. 걸음의 판정을 시험하는 것들은 두 system에서 다시 돌렸다: macOS 535 통과, 0 실패, 76 건너뜀. Linux 556 통과, 0 실패, 49 건너뜀. 이 걸음은 고정 목록에 있다. `5ae115d`의 시험으로는 빨갛고 `fb8ef18`에서는 통과한다.

**장부를 쓰지 못한 look이 잃는 것.** 물을 것이나 보류할 것 여덟을 다섯 가지 look으로 돌렸다(40칸, main과 `3d43de8`, 두 volume이 같다). 장부를 쓰지 못한 look의 끝은 여덟 모두에서 "look이 없었다"와 같다.

| 그 look이 물었거나 보류했을 것 | 다음 look, 다시 시작하지 않았다 | 다음 look 앞에 다시 시작했다 |
|---|---|---|
| 닫힌 채인 directory로 옮겼다 | 다시 묻는다 | 다시 묻는다 |
| 그 뒤 열린 directory로 옮겼다 | 묻지 않고 둘 다 나간다 | 같다 |
| 기다리는 파일 위로 옮겼다 | 다시 묻는다 | **지움이 혼자 나간다** |
| 그 위로 옮기고 rename으로 저장했다 | 다시 묻는다 | **지움이 혼자 나간다** |
| 기다리는 파일 위로 옮겼다가 빈 이름으로 다시 옮겼다 | 둘 다 나간다 | 같다 |
| 보류 셋(첫 look의 파일, 보류된 파일의 다른 철자, 충돌) | 다시 찾는다 | 다시 찾는다 |

main은 첫째, 셋째, 넷째 줄의 모든 칸에서 지움을 혼자 보낸다. **굵은 두 칸은 아무 결정도 받아들이지 않았다**: ADR-037 한계 28 (거). 물음을 잃는다. 내용은 기다리는 이름에 온전하다. 23차의 M23-1을 고친 것은 다시 시작하지 않은 때만 지킨다. 앞의 글("어디에서 실패하든 그렇지 않다")은 틀렸고 고쳤다. 고정된 줄은 `TestNotAcceptedAMoveThatNoRecordTellsOfBeforeAStart`이고, 받아들여지지 않았다고 스스로 말한다. 소유자에게 물었다. (2027-01-01) [소유자 결정 44](../../audits/2027-01-01_OWNER_DECISION_44.md) ■ 10이 최소 보호를 만들게 했고, 만들었다: **이제 두 칸도 묻는다.** 시험은 `TestDecision44AMoveThatNoRecordTellsOfBeforeAStart`가 되었다. 이 표는 그 앞의 code의 것이다. 아래 "소유자 결정 44의 최소 보호".

실패한 저장이 하나도 없어도 끝은 같다: 마지막 look 뒤에 옮기고 Worker가 멈춘다. 앞의 것, 곧 look이 없었던 것은 결정 38 ■ 2의 ②("Worker가 확인하기 전에")의 글이 덮는다고 작성자와 조정 agent가 읽는다. 읽기이고 판정이 아니다.

**(거)를 막는 길 하나를 사본에서 재 보았다. 제품에는 없고, 새 저장 형식이라 소유자의 결정이 있어야 한다(BL-296).** 장부가 "Worker가 돌고 있다"를 지니고, 차례대로 멈출 때 그것을 지운다. 장부를 쓸 수 없는 Worker는 그것도 지울 수 없으므로, 다음 시작이 그 말을 보면 장부가 모르는 것을 본 process가 있었을 수 있음을 안다. 그때 기다리는 파일이 있으면 없어진 파일을 보내지 않고 한 번 묻는다. 앞에 "저장 형식을 더해도 소용없다, 실패하는 것이 저장이므로"라고 조정 agent에게 말한 것은 틀렸고, 이 길은 그 agent가 냈다. `7d6468b`의 사본에서, macOS에서만 돌렸다. **아래 숫자는 이 PR의 code의 것이 아니다.**

| 재 본 것 | 결과 |
|---|---|
| (거)의 네 칸(장부를 쓰지 못한 look이나 없었던 look, 그대로와 rename으로 저장한 것) 뒤에 다시 시작 | 넷 다 묻는다 |
| 같은 것, 차례대로 멈춘 뒤 | 지움이 혼자 나간다(지금과 같다). 마지막 look과 멈춤 사이에 옮긴 것은 어느 장부에도 없다. 막으려면 멈출 때 look이 하나 더 있어야 한다 |
| 여느 일 20가지, 기다리는 것이 없다(100칸) | 물음 0 |
| 여느 일 20가지, 기다리는 것이 있다, 그 앞이나 뒤에 차례대로 멈췄다 | 물음 0 |
| 같은 것, 그 앞이나 뒤에 process가 죽었다 | 20가지에서 물음 13: 파일 여섯의 `rm -r` 6, branch 바꾸기 4, 지우기 1, 다른 파일 위로 옮기기 1, 이름을 바꾸고 저장하기 1 |

- *남는 틈.* 첫 look부터 장부를 쓰지 못한 Worker는 돌았다는 말도 남기지 못한다.
- *앞의 build로 돌아가기.* 이 build는 모르는 칸이 있는 장부를 읽지 않는다(`DisallowUnknownFields`): 새 build가 죽은 뒤 이 build로 돌아가면 그 scope에서 아무것도 하지 않고 그렇게 말한다. 잃는 것은 없다. 새 build를 차례대로 멈추면 칸이 없어져 읽힌다. 아니면 장부의 번호를 올려야 한다. main은 이 build의 장부를 칸이 없어도 읽지 않는다(번호 3).
- *그 밖에 달라지는 것.* 한시적으로 받아들여진 한계 28의 (가), (나), (사), (파)의 줄도 죽은 뒤에는 묻는다. 그 줄들을 다 돌리지는 않았다(100초에서 끝냈다).
- *하지 않은 것.* 차례대로 멈추는 것은 시험에서 장부를 고쳐 흉내 냈다: `Run`이 멈출 때 쓰는 code는 없다. Linux에서도 돌리지 않았다.

```diff
--- a/internal/worker/configsync/apply.go
+++ b/internal/worker/configsync/apply.go
@@ -80,6 +80,8 @@
     // last, when set, is what the surveys before remember of each file of the
     // revision (wentTo), and what this one adds to it.
     last map[string]sighting
+    // lost says that a Worker ran before this one and was not stopped in order: it may have seen what the record does not say.
+    lost bool
     // why is what the look before said of the files that are not sent (survey).
     why map[string]string
     // observe, when set, is asked before the tree looks at the name p of the
--- a/internal/worker/configsync/ledger.go
+++ b/internal/worker/configsync/ledger.go
@@ -159,6 +159,8 @@
     Pending  int               `json:"pending,omitempty"`
     Unsynced int               `json:"unsynced,omitempty"`
     Why      map[string]string `json:"why,omitempty"`
+    // Running says that a Worker works with this record, or did and was not stopped in order.
+    Running bool `json:"running,omitempty"`
 }

 // conflict is one file that was changed here and in the scope. Each of
--- a/internal/worker/configsync/scan.go
+++ b/internal/worker/configsync/scan.go
@@ -1114,7 +1114,7 @@
     }) {
         return ""
     }
-    if last.look == 0 {
+    if last.look == 0 && !t.lost {
         wait = came.anew
     }
     for _, q := range wait {
--- a/internal/worker/configsync/sync.go
+++ b/internal/worker/configsync/sync.go
@@ -825,10 +825,12 @@
             s.last[sc.ID] = before
         }
     }()
+    ran := l.Running && s.last[sc.ID][everyName].past == nil
     keep := func() (stop bool, err error) {
         if stop, err := allowed(); stop {
             return true, err
         }
+        l.Running = l.Kind == "user"
         err = l.save(dir)
         ahead = ahead && err != nil
         return err != nil, err
@@ -1083,7 +1085,9 @@
         // (aged): another may follow in the same look.
         t.why = l.Why // of the look before, in this directory
         survey := func() (local, bool, error) {
+            t.lost = ran && t.last[everyName].past == nil
             lc, changed, err := t.survey(&l)
+            changed = changed || !l.Running
             ahead = ahead || changed
             if err == nil {
                 s.aged(sc.ID, lc)
```

**깨 본 것.** 바뀐 줄의 변이 36: 둘째 Mac에서 판정한 10개 가운데 8개가 잡혔고 둘이 살았다(아래). 나머지 26개는 `0adf45a`에서 돌렸다: 16개가 잡혔고 열이 살았다. 산 열은 macOS에서 package 전체에 대어도 다른 시험이 하나도 잡지 않는다. 일곱은 줄을 더해 잡고(`95868f3`), 셋은 하는 일이 같다. 까닭은 증거 "깨 본 것"의 표에 있다.

- `anew-held-any-2`는 이제 변이가 아니다: "다른 말이 그 이름을 덮을 때만"이라는 조건을 빼도 달라지는 것이 첫 look뿐이라 조건을 뺐다. 그 값(PC의 첫 look이 성공하기 전에 파일을 지우면 묻는다)은 한계 29 (카)에 있고 줄은 `TestARemovalInTheFirstLook`이다.
- `anew-absent-too`: **같은 동작이다.** `arrivals`는 `found`의 이름만 돌고, `found`에는 없는 이름이 적히지 않는다(`survey`는 `now != absent`일 때만 적는다. 나머지 자리는 모두 읽을 수 없다는 말을 적는다). 그래서 뺀 조건은 거짓인 때가 없다. 표시된 빈 이름이 있는 채로 다시 시작하는 때를 줄로 만들어 돌려 보았고 둘이 같았다.
- `gone-not-respelled`: **줄이 없었다.** 가르지 않는 volume에서 파일의 이름이 대소문자만 바뀌고, 같은 사이에 그 파일의 둘째 이름(hard link)이 기다리는 이름의 자리에 놓이면, 변이는 까닭을 "다른 이름으로 갔다"고 말한다. 줄: `TestAnotherCaseOfItsNameWithASecondNameWhereItWaits`(그 volume에서 잡는다).

나머지 26개(둘째 Mac). 그 26개를 돌린 시험은 이름 18개였다: 파일이 어디로 갔는가를 묻는 것만 골랐다(그 commit의 이 package에는 시험 이름이 source에서 세어 953개 있다). 그래서 "살았다"는 **그 18개 가운데 잡는 것이 없었다**는 말이다. 깬 글 26개는 `559fb34`에도 저마다 정확히 한 번 있고, `scan.go`는 `0adf45a`와 같다. 산 열 개를 `559fb34`의 package 전체로 다시 돌렸다(둘째 Mac의 macOS, 하위 시험까지 9,655개. 심지 않은 것도 모두 통과한다). **다른 시험이 잡는 것은 하나도 없다**: 아홉은 9,655 통과, 0 실패다. 열째(`ours-no-proposals`)의 실행은 `TestWalkOfNamesInEveryCase` 하나가 빨갰지만 그 변이가 만든 것이 아니다: 그 걸음은 심지 않은 제품에서도 같은 줄로 실패한다("무작위로 고른 걸음 하나가 빨갰다"). 그러므로 `95868f3`의 줄이 없으면 이 가운데 일곱은 macOS에서 아무 시험도 지키지 않던 것이다. Linux에서는 `559fb34`의 package 전체를 이 열 개에 대지 않았다.

| 변이 | 무엇을 깼나 | 판정 |
|---|---|---|
| `last-decided-too` | 사용자의 말로 끝난 이름의 기억을, 그 뒤의 look이 거기서 본 것으로 바꾼다 | 줄: `TestTheWordOnARemovalHoldsForItsName`. 대소문자를 접는 volume에서만 가른다: 거기서는 `K.md`를 `k.md`에서 본다. Linux에서는 심은 것도 지나간다 |
| `last-no-id` | 그 이름을 본 look이 없을 때, 앞의 훑기가 거기서 찾은 파일을 잊는다 | 줄: `TestAMoveAfterALookThatFailedIsNoRemoval`(둘) |
| `ours-no-changes` | 보내기 전의 새 파일을 기억하지 않는다 | 줄: `TestAMoveIsKnownWhateverIsAtItsOldNameSince` |
| `ours-latest` | revision의 내용이 아니라 고친 내용을 본 때를 "합의된 파일을 본 때"로 친다 | 같은 시험의 다른 줄 |
| `ours-agreed-old` | 보내는 중인 파일을 본 때를 그렇게 치지 않는다 | 같은 시험의 다른 줄 |
| `ours-forgotten` | 아직 revision에 없는 파일의 기억을 look마다 버린다 | 같은 시험, 그리고 아래의 길 |
| `ours-no-proposals` | 답을 받지 못한 제안의 파일을 기억하지 않는다 | `TestEveryWayANameComesToBeOfTheRevisionUnseen`에 길 하나를 더했다: "보냈고, look 둘 뒤에 도착했다" |
| `ours-removals-too` | 제안의 지움도 기억한다 | 하는 일이 같다. 지움은 따르는 revision에 있는 경로에만 있고, 따르는 revision이 바뀌면 제안이 모두 지워진다. 그래서 먼저 적히는 것은 언제나 revision의 내용이다 |
| `seen-old` | 내용만으로 찾을지를 정할 때 앞의 훑기를 보지 않는다 | 하는 일이 같다. 다른 것은 파일이 없어진 것을 처음 찾은 look뿐이고, 처음 찾은 look에는 나가지 않는다. 그 look이 실패했으면 다음 look에 나갈 수 있다: 제품보다 look 하나 이르고 끝은 같다 |
| `known-at-p` | 다른 이름을 볼 때 없어진 이름 자신을 빼지 않는다 | 만든 때를 주는 file system에서는 앞의 조건이 먼저 답한다. 다른 것은 만든 때를 주지 않는 곳에서 한 look이 두 번 읽는 사이에 써진 파일뿐이고, 그때는 덜 묻는 쪽이다. 돌려 본 것이 아니라 읽은 것이다 |

줄마다 심은 것과 심지 않은 것을 두 system에서 돌렸다(`95868f3`의 시험, Linux 95 통과. `last-decided-too`만 macOS에서 가른다). 심으면 제 줄이 실패한다. 제품은 모든 줄에서 맞았다.

**이 줄들을 쓰다가 찾은 것 둘(`f365da8`, 시험만. 제품은 바꾸지 않았다).** 기다리는 `h.md` 위로 `p.md`를 옮긴 이력을, 어느 look이 `p.md`를 보았는가로 갈랐다. 이 PC의 `h.md`는 모든 줄에서 온전하고 `held`다(옮긴 뒤에 고친 것도 그렇고, 고친 것은 어디에도 나가지 않는다). status는 `p.md`에 대해 아무 말도 하지 않는다. `h.md`를 `p.md`로 되옮기면 다른 PC에도 돌아온다.

| `p.md`를 그 이름에서 본 look | 같은 내용의 새 파일 `x.md`가 없다 | `x.md`가 있다 | main |
|---|---|---|---|
| 있다 | 묻는다 | 묻는다 | 지움이 나간다 |
| 있다. 옮긴 것을 본 look이 장부를 쓰지 못했다 | 묻는다 | 묻는다 | 지움이 나간다 |
| 있다. 옮긴 뒤 다시 시작했고, `h.md`는 지난 look 전부터 기다렸다 | 지움이 나간다(한계 28 (나)) | 지움과 `x.md`가 나간다 | 지움이 나간다 |
| 있다. 옮긴 뒤 다시 시작했고, 지난 look은 그 이름(`h.md`나 `H.md`)을 보류로 적고 있지 않았다(충돌로 표시만 되었거나, 그 뒤에 다른 철자로 바뀌었다) | 묻는다 | 지움과 `x.md`가 나간다(ADR-037의 "같은 내용의 새 파일이 그 look에 나가면") | 돌리지 않았다 |
| **없다.** 놓은 look이 그 뒤에 장부를 쓰지 못했다(다음 look도 못 쓴 것까지) | 묻는다 | **지움과 `x.md`가 나간다** | 지움이 나간다. 상태 directory를 정말 쓸 수 없게 했고 그 look이 정말 실패했다 |
| **없다.** 놓은 look이 그 뒤에 파일을 읽지 못했다 | 묻는다 | **지움과 `x.md`가 나간다** | 만들지 못했다: 그 자리에 실패하게 할 단계가 main에 없다 |
| **없다.** 실패는 없다: 놓은 뒤 그 look이 보기 전에 옮겼다, rollback이 되살렸다, PC의 첫 look이 놓았다, 시작한 뒤로 들여다볼 수 없던 directory에 있었다 | 묻는다 | **지움과 `x.md`가 나간다** | 다른 줄과 같을 것으로 읽었고 이 순간은 돌리지 못했다 |
| **없다.** 놓은 look이 directory의 이름을 읽은 뒤, `h.md`와 `p.md`를 보기 전에 옮겼다 | **지움이 혼자 나간다** | 지움과 `x.md`가 나간다 | 만들지 못했다: 같은 까닭이다 |

- 굵은 칸은 어느 결정도 이름을 들어 받아들이지 않았다. (2027-01-01) 소유자 결정 44 ■ 11이 답했다: 최소 보호를 만들었고 이제 모두 묻는다. 이 표는 그 앞의 code의 것이다. ADR-037 한계 28 (너)와 (더), `TestDecision44AMoveOfAFileThatNoLookSawAtItsName`. "아무도 들여다볼 수 없던 directory"의 칸은 그때도 정확하지 않았다: 그 directory가 다시 닫힌 look이 지나가면 새 파일이 없어도 나갔다. 결정 38 ■ 2는 "장부 저장 실패로 인한 삭제 전파"를 뺀다: 넷째 줄이 그 길 가운데 하나다.
- (너)에서 다른 PC가 끝에 가진 것은 `x.md`(옮기기 전의 내용)이고 잃는 내용은 없다. (더)에서는 그 내용이 이 PC의 `h.md`에만 있다.
- (더)는 그 look의 열두 자리에서 모두 옮겨 보아 찾았다: 한 자리에서 지움이 혼자 나가고 열하나는 묻는다.
- `internal/worker/configsync/scan.go`의 주석 하나는 (너)를 덜 말한다: "내용만으로 아는 때"를 "이 Worker가 시작한 뒤로 그 파일을 보지 못했을 때"라고 적었다. 정확히는 **그 이름을 본 look이 남아 있지 않을 때**다. 제품을 얼려 두었으므로 글을 고치지 않았다. (2027-01-01) 결정 44의 commit이 고쳤다.
- 같은 날 조정 agent에게 처음 말한 조건은 좁았다("다시 시작했거나 실패한 look 뒤"). 실패가 없어도 그렇다.

**지금의 변경만 보내는 규칙(`05cd00f`)을 깨 본 것.** 규칙의 줄을 하나씩 깬 33개를 `0adf45a`에서 돌렸다(둘째 Mac): 28개가 잡혔고 다섯이 살았다. 그 다섯에 줄을 더해 이제 33개 모두 잡힌다(증거의 "지금의 변경만 보내는 규칙을 깨 본 것")

- PR #70을 만든 다른 agent가 같은 규칙을 제 방식으로 여덟 가지 깨고 시험 28개를 돌렸다(다른 이의 실행이고, 규칙이 commit되기 전의 사본이다. 깬 글은 `0adf45a`에도 그대로 있다). **일곱이 잡혔고 하나는 살았다**: 실패를 잊을 때 "언제 보냈나"까지 잊는 것이다.
- **산 하나는 내 시험이 이름대로 하지 않아서다.** `TestTheRecordOfALongFaultHoldsWhatMayLand`의 "사용자가 계속 저장한다" 줄은 look마다 저장했다. 막 저장한 파일은 아직 보내지 않으므로 저장이 하나도 나가지 않았고(30번 보내는 동안 commit 여섯), 잊을 것이 없었다. 이제 look 둘에 한 번 저장한다: 30번에 commit 20개, 기록에는 많아야 9개다. 그 변이는 "the record holds 14 proposals"로 실패한다. 저장이 정말 나갔는지도 줄이 스스로 확인한다.
- **33개 가운데 28개가 잡혔고 다섯이 살았다.** 다섯 다 줄이 없던 것이고, 줄을 더해 잡았다(시험만. 두 system에서 심은 것과 심지 않은 것을 돌렸다: 앞의 둘은 `7d6468b`에서, 나머지는 `9ebc19e`에서. 심으면 저마다 제 줄이 실패한다):
  - `date-of-another`(새 저장이 앞 제안의 시각을 갖는다): 그 저장은 제 것보다 일찍 다른 commit이 된다. `TestAnotherSaveHasItsOwnTime`: 40분 뒤의 저장이 9분 만에 다른 commit으로 간다.
  - `moving-is-nothing`(기다리는 파일이 읽는 동안 써지고 있으면 기다림을 잊는다): 같은 파일을 거듭 쓰는 program이 있으면 look마다 다시 보낸다. `TestAWaitGoesOnWhileTheFileIsWritten`: 기다릴 5분 사이에 12번을 보냈다.
  - `not-found-asked-for-ever`(다른 commit으로 다시 보낸 것도 찾지 못했다는 답을 거절로 치지 않는다): 다시 보낸 것은 초가 다른 commit이라 이 조건에 닿지 않는다. 닿는 것은 PC의 시계가 앞 commit의 바로 그 초로 돌려졌을 때다. `TestWhatGoesAnewIsAskedAboutOnce`.
  - `a-refused-commit-stays`(전에 보내 답을 받지 못한 commit을 다시 보내 변경 전체가 거절된 뒤에도 "아직 답이 없는 것"으로 남긴다): 그 이름의 시험(`TestAProposalSentAgainAndRefusedForWhatItHoldsIsOver`)이 이미 있었지만 **파일을 이름한 거절만** 보냈고, 그것은 code의 다른 길로 간다. 전체를 거절하는 줄을 더했다. 사용자가 보는 것은 달라지지 않는다: 남은 말은 그 commit이 head가 될 때만 쓰이고 많아야 두 시간 뒤에 지워진다.
  - `written-down-after-it-is-sent`(보내는 것을 보낸 뒤에야 적는다): "답을 잃고 다시 시작한다"는 줄은 보내기가 실패로 끝난 뒤 look을 이어 갔으므로 장부가 그래도 적혔다. 보내고 답을 기다리는 동안 Worker가 멈추는 줄이 없었다. `TestASaveWhileAPublicationIsOnItsWayIsKept`에 더했다: Control Plane이 commit을 받은 뒤에 멈춘다. 이 변이에서는 **그 사이에 사용자가 저장한 것이 덮이거나 지워진다.** 제품은 보내기 앞에 적고, 두 이력 모두에서 저장한 것이 남아 게시된다.
- **왜 여기에 줄이 적었나.** 다른 구석은 무작위 걸음이 섞어 주는데, 걸음에는 실패하는 게시가 없다. 그래서 다시 보내는 규칙에는 손으로 적은 줄만 있었고, 그 줄은 "무엇이 나가고 몇 번 나가는가"를 묻는다. 산 다섯은 그 물음이 보지 못하는 것이다: 둘째 일이 같이 있어야 보이거나(고쳐지는 중인 파일, 돌려진 시계, 보내는 동안의 멈춤, 앞의 제안 40분 뒤의 저장), 장부에만 남는다(거절된 commit). 새 걸음은 만들지 않았다.
- **그 규칙의 갈림길을 한 번 더 훑었다.** 아무것도 심지 않은 갈림길을 적어 26개를 더 심었다: 20개는 그 목록의 시험이 잡았다. 셋은 목록에서 빠져 있던 `reconnect_test.go`가 잡는다. 둘은 줄이 없었고 이제 있다. 하나는 하는 일이 같다. 줄 둘과 셋을 잡는 시험은 심은 것과 심지 않은 것을 두 system에서 돌렸다(`kept-back-…` 둘은 macOS에서만):
  - `anew-at-once`(찾지 못했다는 답 뒤에 다른 commit으로 다시 보내는 것이 간격을 기다리지 않는다): 줄이 없었다. `TestWhatGoesAnewWaitsForTheInterval`(`319c504`): 그 뒤 5초 동안 1초마다 look이 와도 보내지 않고, 간격이 지나면 다른 commit으로 보낸다. 그 변이는 1초 뒤에 보낸다.
  - `a-refusal-of-the-future-holds`(거절된 때가 PC의 시계로 앞날이면 그때까지 기다린다): 시계가 하루 뒤로 돌려지면 같은 변경이 하루 넘게 나가지 않는다. 거절된 revision에는 그 줄이 있었고(`TestARefusalIsOfWhatTheHeadSaid`) 거절된 변경에는 없었다. `TestChangesRefusedInTheFutureAreSentAgain`(`95868f3`).
  - `not-made-and-moved-all-the-same`(commit을 만들지 못한 때 앞 제안을 "답이 없는 것"으로 옮긴 채 둔다): 하는 일이 같다. 그 둘을 읽는 곳은 둘을 이은 목록 하나(`ledger.proposals`)뿐이고 옮겨도 그 목록은 차례까지 같다. 다른 것은 하나다: 두 시간이 지난 제안을 놓아주는 것이 다음 look이 아니라 그 look이고, 놓아줄 때는 이미 지났다.
  - **연결이 끊겼다 이어질 때의 기다림**(소유자 결정 41: "단순 재접속으로 재시도 간격을 초기화하지 않음")을 보이는 시험은 `reconnect_test.go`에 있다: `TestTheWaitGoesOnOverTheNextConnection`, `TestThreeLostConnectionsKeepAChangeForThreeWaits`, `TestTheLongestWaitGoesOnOverTheNextConnection`, `TestTheFirstWaitThatEndsCounts`. 거기를 깬 셋 가운데 둘(`kept-back-on-any-connection`, `kept-back-by-the-last`)은 마지막 것이, 하나(`handed-stays`: 이 연결이 스스로 보내 본 뒤에도 앞 연결의 기다림으로 친다)는 셋째가 잡는다.
- 그 여덟 가운데 내 31개에 없던 하나(놓아 주는 때를 벽시계로 재는 것)와, 그 agent가 "시험이 알아채는지 모르겠으니 더할 만하다"고 한 하나(적기 전에 보내는 것)를 더해 33개가 되었다. 변이마다 이 규칙에 닿는 시험 279개로 돌렸고 전체 package로 돌리지는 않았다: "줄이 없었다"는 그 시험들 가운데 없었다는 말이다. **그 목록에는 빠진 것이 있었다**: `reconnect_test.go`의 다섯(PR #70이 다음 연결로 넘기는 기다림에 대해 쓴 것)이다. 산 다섯을 그 시험들로도 돌렸고 그래도 살았다.

**까닭이 없어진 물음(`0adf45a`가 고쳤다).** 지운 `q.md`를 물은 뒤 `q.md`가 configuration에서도 없어졌는데 물음이 남았다. 그 뒤 다른 PC가 `q.md`를 새로 만들면 이 PC에 오지 않았고, 남은 물음에 `--mine`을 주면 사용자가 본 적 없는 그 파일이 모든 PC에서 지워졌다. status는 처음과 같은 말이었다. 규칙과 표는 ADR-037 한계 29 (타)다.

- *찾은 길.* PR #70을 만든 agent가 두 PC의 무작위 이력 500개로 이 build를 대어 보았다. **그 PR을 쓴 이의 대조이고 독립 리뷰가 아니다.** 487개가 통과했고 13개는 그 시험이 물음에 답하지 않아서 실패했다. 그 가운데 끝나지 않는 물음을 이 PR을 쓴 agent가 끝까지 돌려 보았다. 조정 agent가 **medium으로 잡았다**: reviewer의 심각도가 아니고, 25차 앞에 우리가 찾았다.
- *어디에 있었나.* 같은 이력을 `72c3912`(23차의 head), `b0c4ed9`(24차의 head), `bd1012d`(push한 head)에서 돌렸고 셋 다 그렇다. **23차와 24차의 두 reviewer 모두 말하지 않았다.** main(`6393ad4`)은 새 `q.md`를 놓고 묻지 않는다.
- *고친 것은 조건 하나를 줄인 것이다*: look의 물음은 이 PC와 configuration이 그 이름에서 같으면 끝난다(전에는 "물은 때의 내용과 같으면"이었다). 장부에 새 칸은 없다. 나머지는 말이다: 다른 PC가 그 파일을 고쳤으면 status와 `--mine`의 답이 그것을 말하고, 장부에 까닭이 없는 물음에도 까닭이 붙는다. "지금 여기 무엇이 있으면 전처럼 보낸다"는 글은 물은 뒤에는 틀렸고, 이제 묻기 전에만 나온다.
- *옛 status를 보고 준 `--mine`*: 양쪽을 두 PC로 돌렸고 끝은 줄마다 main과 같다. 한 줄에서 main은 명령을 거절하고 이 build는 받아들인 뒤 충돌을 보인다(표는 한계 29 (타)).
- *시험의 준비 하나를 고쳤다*: `uncertainAt`은 적용이 남긴 표시를 흉내 내면서 두 칸을 같은 내용으로 적었다. 적용은 그런 표시를 남기지 않는다: 그 꼴은 look의 물음이고 이제 저절로 끝난다. 이제 두 칸이 다르다. 그 준비를 쓰는 시험의 요구는 한 글자도 바꾸지 않았다(R4-M2의 `TestR5S3AMarkIsShownWhateverThePathHolds`가 그 가운데 하나다: 사용자의 말이 드는 표시는 내용이 같아져도 남고 보인다).
- *판정 하나를 고쳤다*(`r27_pairs_test.go`의 `marked`. 걸음의 판정이 아니다): 전체 시험의 표본에서 조합 하나가 "말 없이 표시가 끝났다"로 실패했다(씨 10280987034891349968, 보류되고 look이 물은 이름에서 사용자가 파일을 치웠고 revision에도 없다). 판정이 옛 규칙을 적고 있었다. 이제 look의 물음이 말 없이 끝나도 되는 것은 그 이름이 revision과 같을 때뿐이다. **느슨하게 한 것이므로 이웃 결함을 심어 보았다.** 처음에는 둘이 지나갔다: 그 시험은 첫 look 뒤에야 표시를 기억해서 첫 look이 끝낸 것을 몰랐다. 이제 그 앞에서도 기억한다. 씨 둘에서: 사용자의 말이 드는 표시까지 끝내는 결함은 12개 가운데 1개와 2개, 여기 파일이 있는데 물음을 끝내는 결함은 10개와 11개가 실패한다. 여기 파일이 없고 configuration에는 있는데 끝내는 결함은 이 시험이 보지 못한다(같은 look이 다시 묻는다). 그것은 `TestR27WhichMarksALookEnds`가 잡는다.
- *"여기 아무것도 없다"는 look이 본 것이어야 한다.* 조정 agent가 물었고 그 줄이 없었다. 이제 있다(`TestAQuestionStandsWhileNoLookCanSayThatNothingIsThere`, 열둘): 이름이 든 폴더를 나열할 수 없다(0, 0300), 그 이름에 폴더나 pipe나 읽을 수 없는 파일이 있다, 대소문자를 접는 volume에서 `Q.md`가 있다. configuration에 `q.md`가 없어도 물음은 남고, 다시 시작해도 그렇고, 치우면 끝난다. 새 조건이 "모른다"를 "없다"로 읽게 하면 열둘이 다 실패하고, `survey`의 표시 확인 둘을 빼면 저마다 제 줄 둘이 실패한다. 나열할 수 없는 폴더를 지키는 두 줄(`hiddenBy`)은 하나씩 빼도 둘 다 빼도 실패하지 않는다: 열 수 없는 폴더를 지나 그 이름을 보는 일이 그것만으로 "모른다"이다. 제품은 바꾸지 않았다.
- *commit 앞의 전체 실행 둘은 빨갰다*(둘째 Mac). 첫째는 다섯: 장부의 표시를 `uncertain.go` 밖에서 읽지 못하게 하는 source 검사 셋(code를 그리로 옮겼다)과 위의 `uncertainAt`을 쓰는 test 둘. 둘째는 하나: 아래의 판정이다.
- *깨 본 것*: 새 조건과 말을 하나씩 깬 25개. cmd/worker의 말 12개와 configsync의 조건 13개를 깼고(`0adf45a`), 모두 compile되고 모두 실패로 드러났다
- *열려 있다*: 물은 이름에 새로 놓은 파일은 답을 기다린다(main은 보낸다). 한계 29 (타), BL-296.

**연결이 이어서 끊길 때.** 제품의 간격(4초)과 조용한 시간(12초), 끊긴 뒤 1초에 다시 이어지는 것으로 시험의 시계에서 쟀다(둘째 Mac, `e586a0b`와 main `6393ad4`, 칸마다 세 번씩 두 가지 변경). 저장은 첫 look 바로 앞이다: **간격의 다른 자리에서 저장한 것은 재지 않았고, 이 PR은 4초까지, main은 8초까지 더 걸릴 수 있다.**

| 이어서 끊긴 게시 | 0 | 1 | 2 | 3 | 4 | 5 | 6 |
|---|---|---|---|---|---|---|---|
| 이 PR | 13.0–13.9초 | 15.2–16.5 | 18.4–20.1 | 21.6–23.5 | 24.8–26.6 | 28.0–29.6 | 31.2–32.7 |
| main | 2.0초 | 8.4 | 14.8 | 21.2 | 27.6 | 34.0 | 40.4 |

이어 붙은 연결이 앞 연결의 기억을 받을 때다(제품이 그렇게 한다). 기억이 없으면 이 PR은 한 번 끊겨도 25.0–28.3초, 두 번이면 38.0–41.6초다.

**멈춘 image와 멈춘 실행.** 10시 35분쯤 대소문자를 가르는 volume을 담은 sparse image가 답하지 않게 되었다. 까닭은 모른다. 거기서 돌던 내 시험 둘은 끝나지 않고(강제로도) image는 떼어지지 않는다. 그 volume의 자리를 만지는 명령도 멈춘다. 그때 돌던 변이의 실행은 결과로 세지 않았다. 그 뒤로 가르는 volume의 실행은 새 image와 Linux container에서 했다. 그 image에 증거는 없었다. 그 밖에 내가 앞뒤를 바꾸느라 멈춘 것: 이 Mac의 가르지 않는 volume의 답의 표(1,400칸에서, 실패 없음. 둘째 Mac에서 끝까지 돌렸다), Linux와 새 image의 변이(하나와 여섯에서), 둘째 Mac의 변이의 앞의 실행(아홉에서).

### 부하에서 실패한 시험과 그 까닭

2026-12-31, 이 Mac의 부하가 38에서 66일 때다(processor 10개. 얼마는 작성자가 여럿을 함께 돌린 탓이다). 가르는 volume에서 명령과 status 가까이의 시험을 돌린 첫 실행이 3,278 통과, 98 건너뜀에 시험 둘이 실패했다. 까닭을 찾으려고 기록을 붙인 사본을 돌리다가 다른 둘이 실패했다. **까닭이 실행에 남은 것은 둘이다**(D31의 실패한 줄, `TestRun…`의 잰 시간). 하나(`TestDecision39…`)는 같은 글로 재현했고 실패한 실행에는 남아 있지 않다. 하나(`TestWhatAGlanceSaw…`)는 **한 번 보였고 까닭을 밝히지 못했다**: 맞는 재현은 있다. 이 PR의 제품이나 위의 수정이 틀렸음을 보이는 것은 넷에서 찾지 못했다. 그 뒤 commit한 것과 같은 byte로 세 곳에서 다시 돌렸고 모두 통과했다: Linux 3,278 통과에 111 건너뜀, 가르지 않는 volume 2,154에 233, 가르는 volume 3,285에 104, 실패는 없다.

| 시험 | 무엇이 실패했나 | 어떻게 알았나 | 한 일 |
|---|---|---|---|
| `TestD31WhatWasTakenAwayIsCounted` | 시험의 가짜 Control Plane이 revision을 만들며 부른 제 git(`rev-list`). Worker는 아직 한 번도 보지 않았다 | 실패한 줄이 그 호출이다. 혼자 돌리면 이 꼴, `fee9939`, `e42ad9a`, `b0c4ed9`에서 저마다 5번 가운데 5번 통과했다 | 없다 |
| `TestDecision39TheScopeThatWaits`(멈추기만 한 장면) | 시험의 준비다. 준비의 look 하나가 git을 듣지 못하면 사용자의 새 파일이 나가지 않고, 그러면 다음 revision이 그것을 지우지 않는 것이 맞다. 시험은 그것을 "저절로 끝나지 않는다"로 읽었다 | 그 look의 git만 들리지 않게 하면 5번 가운데 5번 같은 글로 실패한다. 실패한 실행이 look의 답을 적지 않았으므로 그때도 이것이었다는 것은 재현이지 기록이 아니다. 혼자 돌리면 통과한다(그 자리를 세 build에서 4번씩) | 시험이 제 준비를 확인한다: 다음 revision이 오기 전에 그 파일이 나갔다. 멈출 자리가 남지 않은 look이 끝났는지도 본다: 아니면 고리가 일찍 끝나 적은 자리만 보고 통과할 수 있었다. 더 엄해졌고 느슨해진 것은 없다 |
| `TestWhatAGlanceSawIsNotReadAgain`(읽는 동안 바뀐 것) | **밝히지 못했다.** 준비의 look 둘이 모두 git을 듣지 못하면 같은 글로 실패하지만, 그때도 그랬다는 기록은 없다 | 준비의 look 둘을 그렇게 만들면(git 전부이든, `ls-tree`나 `rev-list`나 `cat-file --batch`만이든) 모두 실패하고, look 하나만이면 통과한다. 실패한 것은 6.19초 걸렸고 다른 실행에서는 0.11–2.29초다. 그 실행에서 들리지 않은 git 셋이 2.5초 안에 있었지만 누구의 것인지는 적히지 않았다. 혼자 30번, 열두 프로세스로 720번, 가까운 시험의 다섯 실행(앞의 꼴의 둘, commit한 byte의 셋)과 `801dfea`의 Linux 전체에서는 모두 통과했다 | 없다. 한 번 보였고 까닭을 모르는 채로 적는다 |
| `TestRunPublishesWhatIsDoneBesideWhatIsNot` | 시간이다. 시험의 한도는 3초(시험의 조용한 시간 0.3초의 열 배)이고 벽시계로 저장부터 도착까지 잰다. Worker가 실제로 돌지만 시간은 제품(12초)의 40분의 1이다. 7.8초(부하 57)와 17.0초(부하 44, 사본이 프로세스를 한 번에 하나씩만 시작하게 했다), 그리고 3.343초(부하 43–56, `e586a0b`의 통합 시험을 이 Mac에서 돌릴 때) | 혼자 10번 모두 통과했다(그때의 부하 59). 위의 다섯 실행과 Linux 전체에서도 통과했다 | 없다. **이 시험의 한계다**: 이만한 부하에서는 제품이 맞아도 실패할 수 있다. 소유자의 30초를 재는 시험이 아니다 |

**들리지 않은 git.** `internal/gitexec`은 git이 끝난 뒤 그 출력의 끝을 1초 기다리고, 그 안에 오지 않으면 `exec.ErrWaitDelay`로 실패한다. main과 같고 이 PR은 고치지 않는다. **왜 오지 않는지는 모른다.** 처음에는 다른 프로세스를 시작하는 중인 것이 그 pipe를 쥐고 있다고 보았다. 기록한 17건 가운데 9건에서 그런 시작이 그 1초와 겹쳤지만 8건에서는 아니었다. 시작을 한 번에 하나로 묶은 사본과 번갈아 200초씩 두 번 돌렸더니 묶지 않은 것이 4건과 3건, 묶은 것이 0건과 4건이었다. 한 번만 보고 까닭으로 적지 않는다. 시험 프로세스 자신이 늦은 것도 있었고(가장 큰 것 0.9초), 둘 다 아닌 것도 적어도 하나 있었다.

**제품은 그때 무엇을 하나.** Worker는 그 look의 실패로 보고 다시 하며 revision에 대한 판단으로 삼지 않는다(`internal/worker/configsync/repo.go`의 `saidNo`, `TestR5S5AGitThatCouldNotBeHeardIsNoVerdictOnARevision`). Control Plane의 게시는 commit 앞이면 transaction을 되돌리고 503을 답하며, 뒤면 저장소의 branch만 옮기지 못한 채 log에 남기고 다음 게시가 옮긴다(`internal/configrepo/service.go`의 `Publish`). **올리기는 다르다**: `internal/configrepo/store.go`의 `clientFault`가 이것을 보낸 쪽의 잘못으로 본다. 온전한 bundle을 올리며 git을 하나씩 들리지 않게 했더니 9개 가운데 4개에서 `bundle.invalid`로 거절했고, 바로 다시 올리면 받았다. 그 file은 main과 한 byte도 다르지 않고 이 PR이 고치지 않는다. PR #70의 head `7634b03`에서는 같은 시험이 13개 가운데 0개다. 거절된 변경을 Worker가 한 시간 다시 보내지 않는다는 것은 code를 읽어 안 것이고 돌려 보지 않았다: 변경은 그 PC에 남고, 거절로 보이고, 무엇이든 바뀌면 다시 간다. BL-331이 둘을 든다. 시험은 처음에 이 증거에 글로 두었다: 그때의 main에서는 실패했다. PR #70이 이 branch에 들어온 뒤 저장소에 넣었다(`internal/configrepo/unheard_test.go`, `TestAnUploadWithAGitThatIsNotHeardIsNoRefusal`). 같은 시험이 PR #70 앞의 저장소(`59e8d3e`)에서는 9개 가운데 4개에서 실패하고, 합친 code에서는 13개가 모두 통과한다.

**같은 날 한 번 더.** 두 번째 수정(아래)의 작업 tree로 가르는 volume에서 가까운 시험을 돌리던 때(부하 40을 넘었다) `TestTheStoreTakesWhatAWorkerSends`가 실패했다: `the store took 3 commits, want 4`, 17.84초. 출력은 저장소가 무엇을 답했는지 말하지 않는다. 그 시험을 그대로 두고 git을 하나씩 들리지 않게 했다. 자리마다 한 번씩이고, 올리기 다섯의 답을 함께 적었다.

| 들리지 않은 git | 자리 | 실패 | 그 글과 똑같은 것 | 온전한 올리기를 내용의 잘못으로 거절한 자리 |
|---|---|---|---|---|
| main과 같은 저장소의 것 | 62 (전부) | 62 | 8 (넷째 올리기에서 넷, 다섯째에서 넷) | 16 |
| Worker의 것 | 60 | 22 | 0 | 0 |
| PR #70의 저장소의 것 | 84 가운데 앞의 62 | 52 | 0 | 0 |

여덟 자리는 `index-pack --fix-thin`, `cat-file commit`, `ls-tree`, `cat-file --batch`이고 저장소의 답은 `bundle.invalid`다. 넷째 올리기는 비밀을 담아 `secret.github-pat`로 거절되는 것이 맞는데, 네 자리에서 그 답이 `bundle.invalid`가 된다(표의 16에 넣지 않았다). **그러니 올리기의 이 일이 그 실패를 낼 수 있다. 냈다는 것은 보이지 않았다.** 그 시험은 저장소를 바로 부르므로 Worker가 한 시간 기다리는 것도 여기서 보이지 않았다. PR #70이 main에 들어가기 전에는 CI의 바쁜 runner에서 이 시험이 같은 까닭으로 붉어질 수 있다: 그러면 다시 돌리기만 하지 않고 무엇이었는지 본다.

### CI의 시간 (24차 뒤의 시험)

Go는 package 하나에 10분을 준다. macOS의 CI는 이 package를 job 둘로 나눈다. 새 시험의 값을 이 Mac에서 processor 셋으로, 한 번에 하나씩 쟀다. 다른 일이 함께 돌아 시계의 시간은 흔들리므로 processor의 시간을 함께 적는다.

| 부분 | `b0c4ed9`의 CI (run 52561569793) | 여기서 `b0c4ed9` | 여기서 `b0310fd` |
|---|---|---|---|
| macOS, `TestR`와 숫자로 시작하지 않는 것 | 397초 | 558초, 1,151 CPU초 | 976초, 3,098 CPU초 |
| macOS, `TestR`와 숫자로 시작하는 것 | 375초 | 507초, 995 CPU초 | 698초, 1,023 CPU초 |
| Linux, 전체 | 186초와 233초 | 337초 | 337초(`91f076e`, build를 넣은 것) |

첫 부분은 그대로면 CI에서 1,000초를 넘는다고 보았다. 이름을 바꿔 두 job에 고르게 나누어도 680–750초로 본다. 시험이 함께 쓰는 준비를 늘려 줄이는 길도 보았다: 표본에서 processor의 시간의 3분의 2가 git process이고 그 3분의 2를 제품이 띄운다. 줄인 것은 하나다: `TestDecision39TheScopeThatWaits`의 줄 넷이 다른 넷의 멈추는 자리를 되풀이하고 있었다. 합쳤고 수는 같다(38과 71, 75와 136 자리. 기다리는 것 10과 13, 31과 43). 시험을 빼지 않았고, 시험 안에서 Go의 제한 시간을 늘리지도 않았다. 셋째 job을 더하는 변경은 commit 하나에 따로 있고 그것만 되돌릴 수 있다. 소유자 결정 42 ■ 3이 승인했다.

`91f076e`의 전체를 그 세 부분으로 돌려 잰 것(이 Mac, processor 셋, 한 번에 하나씩, 부하 38–63):

| 부분 | 잰 것 | 고르게 한 뒤 | CI에서의 어림 |
|---|---|---|---|
| reviews | 405초, 1,157 CPU초 | 1,228 CPU초 | 424–463초 |
| walks | 484초, 1,205 CPU초 | 1,205 CPU초 | 416–454초 |
| 나머지 모두 | 603초, 1,331 CPU초 | 1,260 CPU초 | 435–475초 |

고르게 한 것: `TestReport22`와 `TestReport23`으로 시작하는 시험 43개(71 CPU초쯤, 줄마다의 시간으로 나눈 어림)를 reviews의 pattern에 더했다. 리뷰의 지적에서 나온 시험이라 그 job의 규칙에 든다. 이름은 바꾸지 않았다. 어림은 `b0c4ed9`에서 CPU초 하나가 CI의 0.345초와 0.377초였던 것으로 셈했다. **GitHub에서 잰 것**(`bd1012d`, run 52684717578, 여덟 job 모두 통과. macOS는 `macos-15`다): package의 시간은 reviews 456초, walks 424초, 나머지 440초, Linux의 go job에서 302초, 통합 job에서 248초다. job 전체로는 macOS의 셋이 8분 14초에서 8분 37초다. 모든 시험이 정확히 한 job에서 도는 것은 Go의 test runner로 보았다: workflow에서 읽은 명령 셋을 package의 시험 873개의 이름과 어느 것에도 들지 않거나 둘에 드는 지어낸 이름 15개에 돌렸고, 빠진 것도 겹친 것도 없다(359, 467, 47개). 겹치게 만든 workflow는 그 확인이 잡는다. 새 job을 뺀 workflow는 `scripts/validate_bundle.py`가 거부한다.

**그 뒤의 시험을 더한 값.** `e42ad9a`에서 같은 세 부분을 다시 쟀다: reviews 1,223, walks 1,508, 나머지 1,111 CPU초. walks가 `91f076e`보다 25% 늘었고, GitHub에서 잰 비율(1,205 CPU초가 424초)로 530초를 넘는다: 10분에 너무 가깝다. 그래서 `e42ad9a`가 더한 시험 다섯의 이름에서 회차의 앞말을 뺐다(`20c558c`). 이름으로 나누는 job이라 나머지의 job에서 돈다. 어림: reviews 430–460초, walks 475–505초, 나머지 450–480초. gate 파일은 건드리지 않았다. 시험 885개가 정확히 한 job에서 도는 것은 workflow의 두 pattern으로 다시 세었다(469, 52, 364). 실제의 값은 다음 push의 run이 말한다. (2026-12-31 더함) **위의 어림은 CPU초가 일의 양을 말한다고 보았다. 그렇지 않다**: 같은 code와 같은 시험의 CPU초가 그 기계의 다른 일에 따라 1.4–1.6배까지 달라진다("소유자 결정 43"의 절). 어림은 그때 무엇을 보고 나누었는지의 기록으로만 둔다.

### 시제품의 결과 (마지막 code의 것이 아니다)

위의 씨의 표와, 고침을 모두 넣은 시제품에서 걸음 4,000개(3,998 통과, 둘 실패: 3358과 3508, 위의 "더 찾은 것")와, "마지막 걸음의 열" 뒤의 시제품의 걸음 18,000개(하나 실패: 1619)가 시제품의 것이다. 마지막 code의 것은 아래에 따로 있다.

### 마지막 code에서 돌린 것

(2027-01-01) 이 절은 소유자 결정 44 앞의 제품에서 돌린 것이다. 지금의 제품(`b2a42e9`)에서 돌린 것은 아래 "소유자 결정 44의 최소 보호"에 있다.

**제품 code의 마지막 commit도, 돌린 commit도 `3d43de8`다.** 앞 commit에서 돈 것은 그 줄에 commit을 적었다. 까닭은 둘이다. (1) `0adf45a`에서 `3d43de8`까지 제품에서 바뀐 것은 **사용자에게 하는 말뿐이다**(아래). 그래서 `-race`, 깨 본 것, 앞서 시작한 조합의 실행은 `0adf45a`의 것을 둔다. (2) `3d43de8`은 `e586a0b`에서 `cmd/worker`와 `internal/worker/configsync`, 문서와 workflow만 바꾼다: internal/configrepo와 통합 시험은 `e586a0b`의 것을 둔다(`git diff --name-only`). 전체 시험과 마지막 범위는 `3d43de8`에서 처음부터 돌렸다. **Linux의 전체는 `3d43de8`에서 빨갰다**: 11,180 통과, 5 실패(줄 넷과 그것을 부른 시험), 181 건너뜀. `TestReport23ResolveBesideWhatWaits`가 바뀐 거절의 글을 전의 글로 적고 있었다: 같은 글을 `config resolve --mine`도 답하는데 나는 `config add`만 찾아보았다. 제품은 그대로 두고 시험 파일 하나를 고친 `9c2e844`에서 Linux 전체를 다시 돌렸고, 표의 Linux 칸이 그것이다(`git diff --name-only 3d43de8 9c2e844`: `report23_test.go` 하나. 제품, 걸음, 그 판정에 닿지 않는다). 그 줄들은 macOS에서는 건너뛴다(volume이 대소문자를 가르지 않는다).

`git diff 0adf45a 3d43de8`이 제품에서 바꾸는 것: `cmd/worker/config.go`의 `describeChanges`(물음이나 충돌이 있는 이름에 이 PC의 파일이 있으면 한 줄을 더 적는다. 그것을 세는 변수 하나와 그 줄), `manage.go`의 거절의 글 둘(기다리는 결정이 있는 이름, 대소문자만 다른 이름의 곁). 무엇을 받고 거절하는지의 조건, 장부, 보내기, 파일을 다루는 code는 바뀌지 않았다. 이 셋의 시험과 cmd/worker의 변이 23개는 고친 글에서 돌렸고 모두 잡혔다(처음에 하나가 살아 줄을 더했다). 거절의 글 둘을 굽힌 다섯: 다섯 모두 Linux에서 잡혔다(`TestReport25ARefusalSendsToALookWhereOneEndsIt` 1, `TestReport25TheWaysOutBesideWhatWaitsByTheSameName` 3, `TestReport25ARefusalNamesWhatEndsIt` 1).

| 무엇 (`3d43de8`) | Linux container | macOS (둘째 Mac, macOS 27.0.1, 전체는 세 부분으로) |
|---|---|---|
| configsync 전체 | 11,195 통과, 0 실패, 183 건너뜀(`9c2e844`) | 9,631 통과, 0 실패, 600 건너뜀(나머지 4,381, reviews 3,528, walks 1,722 통과) |
| 그 가운데 고정 목록(22–25차의 실패 사례) | 204, 실패 0 | 196, 실패 0 |
| cmd/worker, internal/worker | cmd/worker 84 통과, internal/worker 205 통과, 1 건너뜀, 실패 0 | cmd/worker 84 통과, internal/worker 205 통과, 1 건너뜀, 실패 0 |
| internal/configrepo(macOS `e586a0b`, Linux `92612db`. 그 사이에 이 package에서 바뀐 것은 아래의 시험 파일 둘뿐이다) | 2,727 통과, 0 실패, 15 건너뜀 | 둘째 Mac(gitleaks 8.30.1)에서 2,730 통과, 0 실패, 10 건너뜀(328초). 이 Mac에서 2,729 통과, 0 실패, 11 건너뜀(646초). 둘째 Mac의 첫 실행은 빨갰다: 거기 gitleaks가 없었다(25개 test의 43줄) |
| `-race` | 돌리지 않았다 | configsync 9,488 통과, 0 실패, 579 건너뜀, race 없음 |
| 906001–909000 다시(`0adf45a`) | 3,000 통과, 0 실패(부른 시험까지 3,001줄) | |
| 넷째 예비 범위 | 930001–942000: 12,000개 가운데 11,999개 통과, 하나 실패(936607): 걸음의 물음이 틀렸다(아래 "넷째 예비 범위에서 실패한 하나") | 950001–952000: 2,000개 가운데 2,000개 통과 |
| **같은 범위를 고친 판정으로**(`7d6468b`) | 930001–942000: 12,000개 가운데 12,000개 통과 | 950001–952000: 2,000개 가운데 2,000개 통과 |
| 판정과 새 줄이 닿는 시험(`7d6468b`: 걸음의 시험 전부, `TestDecision39…`, 새 줄 셋) | 483 통과, 0 실패, 10 건너뜀 | 440 통과, 0 실패, 47 건너뜀 |
| 모든 조합(`AEOS_PAIRS=all`) | 9,255 통과, 0 실패, 0 건너뜀(`3d43de8`) | 8,099 통과, 0 실패, 0 건너뜀(`0adf45a`) |
| PostgreSQL과 실제 저장소로 보는 통합 시험(`e586a0b`) | | 이 Mac에서 **빨갛다**: configrepo와 configsync가 Go의 한도 10분을 넘었고 시간을 재는 test 하나가 실패했다. configrepo만 한도 30분으로 2,883 통과, 0 실패, 11 건너뜀(1,087초). 10분 안에 드는지는 CI가 답했다: `559fb34`의 run 52966981818에서 `linux amd64 (integration)`이 통과했다. configrepo 5분 44초, configsync 5분 57초 |

**빨간 실행 하나, 제품의 것이 아니다.** 둘째 Mac에서 돌린 internal/configrepo는 2,657 통과, 43 실패, 10 건너뜀이다. 실패한 43줄(시험 25개와 그 줄)을 모두 읽었고 까닭은 하나다: 그 장비에 gitleaks가 없다("gitleaks is not installed or not in PATH"). 이 package를 거기서 돌린 것이 내 script의 잘못이다. 그 뒤 gitleaks 8.30.1을 내 directory에만 두고 거기서 다시 돌린 것이 표의 macOS 칸이고, 이 Mac의 실행도 함께 적었다. Linux 칸은 container에 같은 version의 gitleaks를 넣어 돌린 것이다(처음의 실행은 다음 문단이다).

**git 2.47.3에서 internal/configrepo의 시험 둘이 끝까지 가지 못했다. main도 같다.** `git show-index`는 저장소 밖에서 부르면 git 2.47.3(Debian 13)에서 segmentation fault로 끝난다: 작은 저장소의 멀쩡한 색인(1,212 byte)으로 밖에서는 열 번에 열 번, 안에서는 열 번에 한 번도 아니고, 밖에서도 `--object-format=sha1`을 주면 읽는다. git 2.56.1은 밖에서도 읽고 "assuming SHA-1; use --object-format to override"라고 경고한다. 메모리가 아니다(그 container의 `oom_kill`은 0이다). PR #70이 더한 시험 둘이 그렇게 부른다: `TestTheTrialReadsTheRevision`, `TestAPackIsNotRefusedInAnyWords`의 "in a repository that cannot be read". 앞의 것에서 git이 죽자 package 전체가 거기서 멈추었다(502 통과, 하나 실패, 13 건너뜀, 나머지는 결과가 없다).

- **왜 이제야 보였나.** #70의 시험은 Linux에서 git 2.49.1(Compose의 image, 전체)과 2.56.1(CI)로 돌았고 #70의 증거가 그 둘만 써 보았다고 적는다. **git 2.47.3(Debian 13)으로는 2026-12-31의 이 실행이 처음이다.** 나도 이 실행을 하기로 적어 두고 빠뜨렸다가 표의 칸을 채우려다 알았다.
- **main**(`6393ad4`)에서 `TestTheTrialReadsTheRevision`을 같은 container에서 다섯 번: 다섯 번 모두 같은 자리에서 끊긴다. 다른 시험(`TestAPackIsNotRefusedInAnyWords`)은 한 번 돌렸고 그것도 끊긴다.
- **제품은 닿지 않는다.** 서버는 `show-index`를 부르지 않는다. Worker는 한 곳(`configsync/repo.go`의 `indexed`)에서 부르고 언제나 저장소를 말한다. 저장소를 말하지 않고 부르는 것은 넷이고 모두 git 2.47.3에서 돌았다: `init --bare`(configrepo와 configsync의 시험이 여는 저장소마다), `version`(`TestTheStoreTakesAPlainRelativeDirectory`, `TestTheStoreTakesAnAbsoluteDirectoryAsGiven`), `diff --no-index`(`TestTheSameLinesChangedOnTwoPCsConflict`, `TestRemovedOnOnePCAndChangedOnAnother`, `TestTheCommandsTakeARelativeStateDirectory`), `config --file`(internal/backup. 앞의 기록에서 2.47.3의 실행을 찾지 못해 한 번 돌렸다: 147 통과, 실패 0. `9ebc19e`에서 돌렸고 이 package는 그 앞에서 바뀌지 않았다. 처음에 돌린 것은 끝나기 전에 멈춰 결과가 없었다).
- **고친 것**: 시험 파일 둘에서 `show-index`에 `--object-format=sha1`을 더했다(`92612db`). 저장소 밖에서 부르는 것은 그대로여서, 어느 저장소를 읽는지는 두 시험 모두에서 바뀌지 않았다.
- **두 시험이 지키는 것을 아직 지키는가**(macOS의 git 2.56.1과 Linux의 2.47.3에서 저마다. 결과가 같다):

| 심은 잘못 | `TestTheTrialReadsTheRevision` | "in a repository that cannot be read" |
|---|---|---|
| 없음 | 통과 | 통과 |
| 제품: 게시해 보는 것이 그 revision을 읽지 않는다 | **실패**(받아들인다) | 통과 |
| 시험: 손상을 쓰지 않는다 | **실패**(받아들인다) | 통과 |
| 제품: 알 수 없는 것을 보낸 사람의 탓으로 답한다 | 통과 | **실패**(`bundle.invalid`로 거절한다) |
| 제품: "없다"는 답을 의심하지 않고 역사도 읽지 않는다 | 통과 | **실패**(`bundle.invalid`로 거절한다) |
| 제품: 역사만 읽지 않는다 | 통과 | 통과: "없다"는 답을 의심하는 앞의 확인이 먼저 막는다. 둘을 함께 뺀 것이 윗줄이다 |
| 시험: 색인을 치우지 않는다 | 통과 | **실패**(답이 "읽을 수 없는 저장소"가 아니다) |

**통합 시험은 이 Mac에서 빨갛다. 까닭은 시간의 한도다.** (1) `internal/configrepo`가 Go의 한도 10분을 넘었다. 혼자 두 번 더 돌려도 그렇고(600초), **main(`6393ad4`)도 같은 Mac에서 같은 한도를 넘는다**(600초). 한도를 30분으로 준 실행은 끝까지 통과한다(위의 수, 부하 73). 그러므로 모든 test가 끝나기는 하고, 10분 안에 드는지는 push한 head의 CI만 답한다. (2026-12-31 더함) 답했다: `559fb34`의 run 52966981818에서 이 package는 `linux amd64 (integration)`에서 5분 44초, `macos arm64 (go)`에서 6분 54초, `linux amd64 (go, web, docs)`에서 3분 18초에 통과했다. 두 commit이 다 끝낸 test는 172개이고, 2초를 넘는 61개의 시간의 비는 가운데값이 1.03이다. 가장 큰 비(1.79, 1.67, 1.58)는 1.6–3.6초짜리 test의 것이다. `TestBackupRestore`는 42.3초와 56.2초다. 이 branch에만 있는 것은 `TestACommitForgottenWhileAWorkerSendsItAgain` 34.7초와 `TestTwoUploadsOfAWorkerAtOnce` 8.95초다. (2) `internal/worker/configsync`는 macOS에서 나누지 않고 한 번에 돌리면 10분을 넘는다. 나눈 실행은 위의 표다. (3) `TestRunPublishesWhatIsDoneBesideWhatIsNot`가 3초의 한도에 3.343초였다(위의 줄). 나머지 package는 모두 통과했다.

`e586a0b`에서 끝난 것(기록으로만. 물음이 끝나는 규칙이 다르다): configsync 전체 Linux 10,946 통과, 0 실패, 180 건너뜀, macOS 9,464 통과, 0 실패, 579 건너뜀. `-race` 같은 수이고 race 없음. cmd/worker와 internal/worker 82와 205. 906001–909000 3,000 통과. 모든 조합은 macOS의 일곱 부분 가운데 둘(85와 1,513 통과)이 끝난 뒤 멈추게 했고 Linux는 시작하지 않았다: 통과로 세지 않는다.

걸음에는 게시가 실패하는 단계가 없다. 그것을 대신 보는 것: 위의 표 216칸, 고정 시험의 96줄과 차례 여덟, 다른 agent의 무작위 차례("규칙 하나로"의 절).

앞의 제품 code `523717e`에서 끝난 것(기록으로만. PR #70과 합치기 전이고, 답을 받지 못한 제안의 규칙이 다르다):

| 무엇 (모두 `523717e`) | Linux container | macOS (둘째 Mac, 전체는 세 부분으로) |
|---|---|---|
| configsync 전체 | 돌리지 않았다 | 9,252 통과, 0 실패, 572 건너뜀(reviews 3,534와 131, walks 1,719와 330, 나머지 3,999와 111) |
| cmd/worker, internal/worker | 돌리지 않았다 | 82와 196 통과, 0 실패 |
| `-race` | 돌리지 않았다 | configsync 9,252 통과, 0 실패, 572 건너뜀, internal/worker 196, cmd/worker 82. race 없음 |
| 마지막 걸음 | 800001–812000: 12,000 통과 | 820001–822000: 2,000 통과 |
| 예비 범위 | 830001–842000: 12,000 통과(27bba67에서 실패한 837720과 841903을 포함한다) | 850001–852000: 2,000 통과(27bba67에서 실패한 850823을 포함한다) |
| 둘째 예비 범위 | 860001–872000: 12,000 통과 | 890001–892000: 2,000 통과 |
| 셋째 예비 범위 | 900001–912000: 11,999 통과, 하나 실패(906625) | 920001–922000: 2,000 통과 |
| 모든 조합 | 시작하지 않았다 | 1,598 통과, 0 실패에서 내가 멈추었다: 제품이 바뀌어서다. 통과로 세지 않는다 |

- **앞의 제품 code에서 끝난 것**(기록으로만): `e42ad9a`의 전체, Linux 10,282 통과, 0 실패, 142 건너뜀, macOS 8,808 통과, 0 실패, 534 건너뜀. 더한 줄과 걸음의 시험, `c6876ab`, Linux 481 통과, 0 실패, 6 건너뜀.
- **`27bba67`에서 돌린 것**(기록으로만): 위의 걸음의 표. 넷이 제품의 결함이었고 하나는 걸음의 물음이 틀렸다. 그 commit의 `-race`와 모든 조합은 시작하지 않았다.
- **마지막 걸음을 처음부터 돌린 까닭**: `20c558c`에서 macOS의 2,000개와 Linux의 앞 9,000개는 통과했고, 나머지 3,000개는 걸음이 멈추어 서서 결과를 내지 못했다. `c6876ab`가 걸음의 code를 바꾸었고 `801dfea`와 `27bba67`가 제품을 바꾸었다. 그래서 미리 적은 대로([끝내는 기준](../../audits/2026-12-30_OWNER_INSTRUCTION_CONVERGENCE.md) 3) 같은 범위를 처음부터 돌렸고, 남겨 둔 범위(Linux 830001–842000, macOS 850001–852000)도 전부 돌렸다. `801dfea`에서 macOS의 둘이 제품의 답을 틀렸다고 했으므로 그때 남겨 두었던 둘째 예비 범위(Linux 860001–872000, macOS 890001–892000)도 전부 돌렸다. 남겨 두었던 Linux 900001–912000과 macOS 920001–922000은 `523717e`에서 돌렸다. 마지막은 Linux 930001–942000과 macOS 950001–952000이다: `523717e`의 결과가 나오기 전에 정했고, 제품과 걸음과 판정이 더 바뀌지 않는 commit에서 다른 것이 모두 끝난 뒤에 돌린다.
- **`801dfea`에서 돌린 것**(기록으로만): 전체 시험, Linux 10,438 통과, 0 실패, 161 건너뜀, macOS 8,950 통과, 0 실패, 564 건너뜀. macOS 820001–822000은 1,998 통과, 2 실패(820165, 820924). 그래서 멈추었다: 그 commit의 `-race`와 Linux 걸음은 시작하지 않았다.
- **제품이 바뀌어서 멈춘 실행**(결과 없음, 통과도 실패도 아니다): `c6876ab`에서 둘째 Mac의 macOS 820001–822000(exit 143. 2,000개가 시작되었고 실패한 줄은 없었다)과 이 Mac의 바꾼 시험의 macOS 부분. 그 commit의 Linux 걸음은 시작하지 않았다.
- **어느 장비였나**: Linux는 이 Mac의 container다. `27bba67`의 macOS 걸음과 `523717e`의 macOS 실행은 모두 둘째 Mac(macOS 27.0.1)이고, 그 앞의 나머지 macOS는 이 Mac(macOS 26.5.2)이다. `523717e`의 시험 program은 거기서 `git archive`한 그 commit에서 지었다(sha256이 `73a4a6a3`으로 시작한다). 둘째 Mac의 Go 파일은 `27bba67`의 것과 byte까지 같고(sha256), 시험 program은 거기서 Go 1.27.5로 지었다(sha256이 `323c3299`로 시작한다). 두 Mac의 volume은 모두 대소문자를 가르지 않는 APFS다.
- **멈춘 실행 하나: 걸음이 멈추어 섰다(810013).** `20c558c`의 Linux 넷째 부분(809001–812000)이다. 통과로도 실패로도 세지 않는다: Go는 나란히 도는 하위 시험의 결과를 모두 끝나야 적으므로 한 줄도 적히지 않았다.
  - **무엇이 멈추었나**: 걸음 810013이 `config resolve --mine M`을 하기 전에 `M`에 무엇이 있는지 읽었고, 거기 있는 것은 걸음이 앞서 놓은 pipe였다. pipe를 그냥 열면 누가 쓸 때까지 기다린다. 멈춘 process의 stack에서 system call에 있던 goroutine은 걸음의 `holds`(`os.ReadFile`) 하나이고, 제품의 code는 그 위에 없다. 열려던 이름은 그 process의 memory에서 읽었고, 그때의 directory도 남겨 두었다.
  - **제품은 sync directory의 이름을 기다리는 방식으로 열지 않는다**: 읽기는 `O_NONBLOCK`, 목록은 `O_DIRECTORY`, 새 파일은 `O_EXCL`이다. `TestReport25NothingWaitsToOpenAPipe`, `TestReport25APipeKeepsNoLookAndNoCommand`, 그리고 여는 자리마다 까닭을 묻는 `TestReport25WhateverOpensANameSaysWhyItDoesNotWait`가 두 system에서 지킨다. 고친 걸음으로 810013을 돌리면 Worker는 `--mine M`과 `--theirs M`에 곧바로 답한다("M is not in conflict, it is held back").
  - **고친 것(시험만)**: 걸음과 그 판정이 sync directory의 파일을 읽는 여섯 자리는 모두 `read29`를 지난다: `O_NONBLOCK`으로 열고, 보통 파일이 아니면 읽지 않는다. pipe는 directory처럼 "읽을 내용이 없는 것"이고 그 밖의 뜻은 없다. 걸음이 쓰는 네 자리는 아무것도 없는 이름이거나 이미 보통 파일임을 안 이름이어서 바꾸지 않았다. 앞서 끝난 걸음은 pipe를 읽은 적이 없다: 읽었으면 끝나지 못했다.
  - **판정은 느슨해지지 않았고 둘이 더해졌다.** ① 한 걸음이 3분 안에 끝나지 않으면 그 걸음의 이름으로 결함이라 말하고 pipe를 열어 계속 간다(전에는 look에만 1분의 한도가 있었고, 명령이 기다리면 걸음 전체가 서 있었다). ② look이나 명령이 pipe나 link를 옮기거나 없애거나 다른 것으로 바꾸면 결함이다. **전에는 이것을 묻지 않았다.** `TestTheWalksWaitAtNoPipeAndMissNone`이 pipe와 두 link에서 걸음마다 아무 말도 없음을, 그리고 심은 결함 넷(기다린다, 없앤다, 옮긴다, 바꾼다)을 찾음을 본다.
  - **고치지 않으면 실패하는 것**: 고정 목록에 810013을 넣었다. 고침을 되돌리면 멈추어 서지 않고 186초 뒤에 "a step hangs: mine", "a step hangs: theirs"로 실패한다. 새 시험도 실패한다.
  - 넷째 부분을 고친 걸음의 초안(commit하지 않았다)으로 돌려 보았다: 3,000 통과, 0 실패. 나만을 위한 것이고 마지막 걸음으로 세지 않는다.
  - 마지막 걸음은 process마다 시간의 한도를 두고 돌렸다: 멈추면 Go가 돌고 있던 씨의 이름을 적는다.
- **그 앞에 멈춘 실행 하나, 결과 없음**: Linux 12,000개를 처음에는 process 하나로 돌렸고, memory가 모자라 container가 끝났다(exit 137, Docker의 사건 "oom"). 10,512개가 시작된 뒤였고 통과도 실패도 하나도 적히지 않았다.
  - 끝없이 memory를 쓰는 걸음은 없었다. 걸음은 큰 번호부터 돌았고 그때 돌던 것은 801342 언저리다. 801320–801569의 250개를 따로 돌렸고 모두 통과했으며 가장 많이 쓴 memory는 117 MB였다. 그 뒤 나눈 실행의 첫 부분에서도 통과했다.
  - **느는 까닭**: Go의 시험은 나란히 도는 하위 시험이 끝나도 그것을 부른 시험이 끝날 때까지 지니고, 그것의 `t.Cleanup`이 걸음 전체를 붙들고 있다. 걸음 20개로 보았다: 부른 시험이 도는 동안 하나도 놓이지 않았다(하나에 0.1 MB쯤). 같은 걸음을 하나씩 이어 돌리면 40개가 모두 놓이고 남는 goroutine이 없다: 제품도 걸음도 새지 않는다.
  - **얼마나**: 3,000개를 도는 process에서 고르게 는다(30초마다 65–85 MiB, 끝에 600 MiB쯤. 거의 모두 process 자신의 memory이고 file은 17 MB, `/tmp`는 4 MB였다). 그 비율이면 10,512개에서 2.1 GB쯤이다. **container의 한도 4 GB에는 못 미친다.** 나머지를 설명하는 것은 그 container가 도는 VM이다: 모두 7.75 GiB이고 다른 container들과 나누어 쓰며, 나눈 실행이 도는 동안 남은 것이 2.0 GiB쯤이고 swap은 다 쓰여 있었다. 그러므로 한도에 닿기 전에 VM의 memory가 다했다고 본다. 어느 쪽이었는지는 그 container의 기록이 함께 지워져서 증명하지 못한다. 그때 멈추거나 다시 시작한 다른 container는 없다.
  - 그래서 그 뒤로 3,000개씩 process를 나누어 돌린다. process마다 container 하나이고 한도는 1.5 GB다: 모자라면 다른 것이 아니라 이것이 끝난다. 가장 많이 쓴 memory: `20c558c`의 셋 605 MB, 595 MB, 582 MB, `523717e`의 앞의 여덟 547–586 MB.
- **`523717e` 뒤의 commit**: `main`(PR #70이 든 `6393ad4`)과의 합침, 답을 받지 못한 제안의 규칙(`252dccd`, `05cd00f`), 시험(`e586a0b`), 까닭이 없어진 물음(`0adf45a`), 글 셋과 시험(`69ff45c`), CI의 한도(`62d2484`), AGENTS.md의 한 줄(`3d43de8`). `05cd00f`를 commit하기 전에 둘째 Mac에서 전체를 세 번 돌렸다: 첫 번째는 시험 열이 실패했고(위의 "짓는 동안 틀렸던 것 셋"의 (3)), 둘째는 통과했고, 거기의 (2)를 고친 셋째는 `05cd00f`와 같은 Go 파일이다: configsync 9,448 통과, 0 실패, 576 건너뜀, internal/worker 205, cmd/worker 82였다. 셋 다 예행이고 위의 표에는 넣지 않는다.


### 소유자 결정 42의 조건

[결정 42](../../audits/2026-12-31_OWNER_DECISION_42.md)의 조건마다 무엇이 그것을 보이는지다. 받아들인 것은 한시적이고 풀린 것이 아니다. 실행의 수는 앞 절의 표에 있다.

**■ 1. `--theirs`의 위험을 분명히 말하고, 사람 없이 돌지 않는다.**

| 조건 | 보이는 것 |
|---|---|
| 사용자가 고르는 자리에서 말한다 | `config status`의 물음 아래: `Where a file is here, --theirs REPLACES it …: what you wrote here is gone. Copy it out of the sync directory first …`. 그 자리에 이 PC의 파일이 있을 때만 나온다. `config add`가 거절하며 `--theirs`를 이름할 때도 같은 말을 한다. `config resolve`의 도움말에는 전부터 있다. `TestTheStatusSaysWhatTheirsTakesAway`, `TestReport25ARefusalSendsToALookWhereOneEndsIt` |
| 스스로 돌지 않는다 | 제품에서 그 일을 하는 함수를 부르는 곳은 명령 `config resolve` 하나다(읽어서 보았다). RECOVERY의 어느 명령 묶음에도 `--theirs`가 없다: 여러 파일을 답하는 묶음은 **여기 파일이 없는** 이름에 `--mine`만 준다. `TestNoCommandOfTheRunbookRunsTheirs` |
| 말을 깨 보면 잡힌다 | status의 그 줄을 굽힌 변이 11개를 모두 잡는다(하나는 처음에 살아서 줄을 더했다) |

**■ 1. 여느 저장과 동기화에 물음을 넓히지 않는다.** `TestDecision42OrdinaryWorkAsksNothing`: 여느 일 스무 가지(저장, rename으로 저장, 두 번 저장, 새 파일과 directory, 복사, 이름 바꾸기, 대소문자만 바꾸기, 옮기기, 다른 파일 위로 옮기기, 지우기, 지우고 다시 만들기, directory의 파일 모두 저장, directory의 이름 바꾸기와 옮기기, `rm -r`, 다른 branch로 바꾸기) × 기다리는 것이 없다/보류·충돌·물음이 하나씩 있고 아무도 그것을 저장하지 않는다 × Worker가 돈다/멈추어 있다. 80칸에서 물음 0이고 모두 다른 PC로 간다.

| 80칸에 들지 않는 것 | 묻는가 | 소유자의 글 |
|---|---|---|
| 기다리는 파일을 rename으로 저장하는 것과 같은 사이의 지움 | 파일마다 하나 | 결정 42 ■ 1이 이름한 값이다(한계 29 (차)(카)) |
| 이 PC가 scope를 처음 볼 때 그 look이 놓은 파일을, 그 look이 **성공하기 전에** 지웠고, 기다리는 파일이 있다 | 파일마다 하나 | **물은 것이 아니라 알린 것이고 결정 42의 글이 이름하지 않는다.** 알린 글과, 그 글보다 넓은 것 둘은 한계 29 (카)에 있다. `TestARemovalInTheFirstLook` |

**■ 2 (라). `sent.bundle`을 쓰지 않는 것의 조건 일곱.** 절 M은 실제 build 셋(main `6393ad4`, 앞 head `bd1012d`, `0adf45a`)으로 돌린 것이다: 이력 스물여덟, 실행 252번, macOS와 Linux에서 한 번씩([xbuild](xbuild/README.md)). 두 system의 표는 글자까지 같다. (2027-01-01 더함, 리뷰 26차 L26-4) **이것은 옛 build의 것이다.** 결정 44의 보호 뒤의 build로 다시 돌린 것과 달라진 기대는 위의 "리뷰 26차"의 "절 M을 지금의 build로"에 있다.

| 조건 | 보이는 것 |
|---|---|
| 기존 전송 재시도의 안전성 | 절 M: 이 build가 이어받아 보낸 것은 0번이나 1번이다. 앞 build 혼자서는 1번이나 2번이다. `TestTheProposalOfBeforeAndTheOneAfter`(96칸), `TestPublicationsThatFailInAnyOrder`(차례 여덟), `TestTwoUploadsOfAWorkerAtOnce`(실제 저장소와 PostgreSQL) |
| 중단과 재시작 뒤의 복구 | 절 M의 이어받기는 모두 멈춘 뒤의 시작이다: 모든 look이 끝났고 journal이 남지 않았다. 위 96칸의 절반이 다시 띄운다. 보내고 답을 기다리는 동안 멈춘 것: `TestASaveWhileAPublicationIsOnItsWayIsKept`의 "the Worker is stopped as it waits for the answer"(2026-12-31에 더한 줄이다. 그 전에는 이것을 보이는 시험이 없었다) |
| 게시하지 않은 변경의 보존 | 절 M: 보낸 뒤에 사용자가 고친 것(그 build가 본 것과 보지 못한 것)이 모두 이 PC에 있고, 게시되었거나 충돌로 보인다. `TestASaveGoesWhileNothingIsAnswered`. 보내는 동안 사용자가 저장한 것: `TestASaveWhileAPublicationIsOnItsWayIsKept` |
| 있던 저장 상태와의 호환, 복구 절차 | 절 M: main이 쓴 것과 `sent.bundle`이 있는 `bd1012d`의 것을 그대로 이어받고, 남은 `sent.bundle`은 없어진다. 그다음 RECOVERY의 되돌리는 걸음을 **실제로 밟아** 앞 build로 가서 일하고 다시 온다. 옮겨 둔 것은 byte 그대로였다. `TestWhatIsLeftOfAKeptBundleStopsNothing` |
| 두 번 게시하거나 틀리게 다시 보내지 않는다 | 절 M: 앞의 것과 같은 말을 하는 revision이 없다. 이 build가 게시한 뒤에 온 앞의 요청은 거절된다. 묻지 않은 지움이 없다. `TestNoNumberOfSavesForgetsWhatWasSent`, `TestWhatIsNotFoundGoesAsAnotherCommit`, `TestAWaitGoesOnWhileTheFileIsWritten`(기다릴 동안 다시 보내지 않는다), `TestAnotherSaveHasItsOwnTime` |
| 회귀 시험과 독립 리뷰 | 시험은 앞 절의 표. **독립 리뷰는 아직 통과하지 않았다**: 25차와 26차가 FAIL이다 |
| ADR과 저장 형식의 글 | ADR-037 결정 B 6, 한계 43과 44, "승인을 기다리는 것" 8의 목록, RECOVERY |

- **충돌로 끝난 이력 넷.** main의 state에서 네 번 보냈고 그 **첫째**가 게시된 이력(첫 look 앞, look 사이 × 두 system)에서 `c.md`가 충돌로 끝난다: main의 장부는 마지막 제안만 알아서 첫째를 제 것으로 알아보지 못한다. **main이 저 혼자 계속해도 넷 모두에서 같은 충돌이다.** 내용은 이 PC에 온전하다.
- **판정을 깨 본 것**: 결과를 읽는 `analyse_m.py`에 틀린 것 열둘을 심었고 열둘을 모두 말한다. 심지 않은 사본은 통과한다.
- **처음 실행의 잘못**: 견주는 쪽(앞 build 혼자) 넷이 내 driver 때문에 실패했다: 앞 build가 남겨 둔 `sent.bundle`을 스스로 다시 보내, 늦게 온 것이 거절되는 것이 맞는데 게시되기를 바랐다. 고치고 그 넷을 다시 돌렸다. 판정도 한 번 고쳤다: "충돌이 없어야 한다"에서 "앞 build 혼자일 때 없던 충돌이 없어야 한다"로(위의 넷 때문이다).
- **하지 않은 것**: Windows, 전원이 끊기는 것, 실제 두 Mac에서 사람이 손으로 하는 것.

**■ 2 (가)(나)(다)와 ■ 4 (762280).** 사용자의 내용(게시한 적 없는 고침까지)이 이 PC에 온전하고, `config status`가 그 이름을 말하고, RECOVERY의 걸음으로 되찾는다.

| 무엇 | 시험 |
|---|---|
| (가) 한계 28 (카). 가르는 volume에서만 있다: Linux에서 돌렸다 | `TestDecision42WhatIsAcceptedIsHereAndComesBack`(빈 이름을 준다), `TestDecision42TheWaysOutBesideATwin`(길 다섯 × 상태 여섯) |
| (나) 한계 28 (파)의 이력 다섯, (하) | 앞의 첫째. 길 둘(`config add`, 빈 이름을 준다) |
| (다) 한계 44 | `TestDecision42WhatWaitsForARefusalIsHereAndGoes`(길 셋), `TestARefusalOutlivesAQuestion`(한 시간) |
| ■ 4, 항목 20 | 앞의 첫째(빈 이름을 준다), `TestAFreeNameEndsTheHalfOfAMove` |

- **Linux에서 찾은 것.** RECOVERY에 처음 적은 (가)의 되찾는 길(`config add <새 이름>`)은 되지 않았다: 대소문자만 다른 파일이 곁에서 기다리면 그 명령은 거절한다. 거절은 옳다(한 revision은 그런 이름 둘을 담지 못한다). 되는 길은 빈 이름을 주는 것이고 이제 그것이 먼저다. **둘을 함께 적은 `config add`는 되찾는 길이 아니다**: 기다리던 다른 파일도 놓아주고, 나가는 것은 이름이 앞서는(대문자가 앞) 하나다. 여섯 상태 가운데 셋에서 다른 파일이 나가고 옮긴 파일은 남는다. 거절의 글도 그래서 고쳤다: 되는 길을 먼저 말하고, 밖으로 옮긴 뒤에는 look이 하나 필요하다고 말하고(전에는 말하지 않아 같은 거절이 되풀이되었다), 둘을 적으면 어떻게 되는지를 말한다. 조건은 바뀌지 않았다. `TestReport25TheWaysOutBesideWhatWaitsByTheSameName`이 그 글이 나오는 자리마다 이름한 길을 하나씩 해 본다. 한 volume이 두 이름을 하나로 치는 PC에는 언제나 이름이 하나뿐인 revision이 간다(어느 칸의 어느 revision에도 두 이름이 함께 없다. 그런 PC를 따로 띄워 본 것은 아니다).

**빨갰던 실행과 그 까닭** (모두 `69ff45c` 앞이다. 제품의 조건을 바꾼 것은 없다).

| 시험 | 빨간 줄 | 까닭 | 고친 것 |
|---|---|---|---|
| `TestReport23WhatWaitsBesideAMarkKeepsItsWord` (Linux, `0adf45a`의 전체 실행) | 2 (그때의 줄 모두) | 앞의 규칙을 답으로 적고 있었다: configuration에서 `H.md`가 없어지면 look의 물음은 이제 스스로 끝난다(`0adf45a`). 대소문자를 가르는 volume에서만 도는 줄이라 macOS에서 commit을 고를 때 보이지 않았다 | 줄 24개로 늘렸다: 물음이 끝나는 때와 남는 때, application이 남긴 표시, `--mine`과 `--theirs` |
| 같은 시험의 늘린 줄 가운데 `--theirs`의 것 (Linux) | 12 | 시험의 물음이 틀렸다: 다른 PC의 파일이 이 PC가 **보낸 것**에 있기를 바랐다. `--theirs`는 아무것도 보내지 않는 것이 맞다 | 시험이 head의 파일과 견준다. 보류된 비밀이 `--mine` 뒤에만 나가는지도 묻는다 |
| (가)의 "새 이름을 `config add`" (Linux) | 6 | **RECOVERY의 걸음이 틀렸다**: 곁에 다른 철자가 기다리면 거절한다 | 걸음의 차례(빈 이름이 먼저), 거절의 글, 길 다섯을 모두 해 보는 시험 |
| (가)의 "다른 것을 밖으로 옮기고 add" (Linux) | 6 | **거절의 글이 모자랐다**: 옮긴 뒤 look 하나가 그것을 보아야 놓는데 그 말이 없었다 | 글과 RECOVERY가 그 look을 말한다 |
| 첫 look의 줄 "같은 때에 되살린 것" | 1 | 시험의 물음이 틀렸다: 파일이 여기로 돌아오고, 물은 것도 보낸 것도 없다 | 그것을 묻는다 |
| 거절의 글이 이름한 길, "directory가 기다리던 바로 그 이름인 것" (두 system) | 2 | 내 가정이 틀렸다: 거기서는 거절하지 않고 받는다 | 받고 파일이 나가는 것을 묻는 줄로 바꾸었다 |

**■ 3. macOS의 셋째 job.** `fb8ef18`의 시험 이름 968개를 `ci.yml`의 세 명령에 대었다: 나머지 436, reviews 463, walks 69. 어느 job에도 들지 않는 이름 0, 둘 넘게 드는 이름 0. runner는 `macos-15`(표준), 권한과 action의 version은 앞의 두 job과 같다. 새 시험은 이름이 무엇이든 셋 가운데 하나에 든다(어느 pattern에도 맞지 않으면 마지막 job).

### 소유자 결정 43: Linux job의 한도와 잴 것

[결정 43](../../audits/2026-12-31_OWNER_DECISION_43.md) ■ 1로 두 수를 바꾸었다(10 → 25분, 30 → 55분). push한 뒤에 `ci_times.py <run>`으로 두 가지를 따로 읽는다: job마다 걸린 시간과 예상, 그리고 Go package마다 걸린 시간과 Go의 10분.

**`559fb34`의 run 52966981818은 빨갛다.** 여덟 job 가운데 일곱이 통과했고 `macos arm64 (configsync)`가 실패했다. 실패한 시험은 없다: 그 package가 **Go 자체의 10분**을 넘겼다(`panic: test timed out after 10m0s`). 그때 도는 시험은 여섯이었고 가장 오랜 것이 8초째였으며, 시험과 줄 328개가 자리를 기다리고 있었다: 선 것이 아니라 느린 것이다. 둘째 Mac에서 잰 시간으로 달면 일의 9%쯤이 남아 있었다(이름을 읽지 못한 47개는 세지 않은 예상이다). job의 한도 20분은 닿지 않았다. 다시 돌리지 않았다: 다시 돌려 통과하는 것은 통과가 아니다.

| job | 결과 | 걸린 시간 | 예상 | 한도 | 한도의 |
|---|---|---|---|---|---|
| linux amd64 (compose) | 통과 | 1분 16초 | - | 15분 | 8% |
| linux amd64 (e2e) | 통과 | 2분 41초 | - | 10분 | 26% |
| linux amd64 (go, web, docs) | 통과 | 7분 44초 | 10분 18초–11분 7초 | 25분 | 30% |
| linux amd64 (integration) | 통과 | 25분 33초 | 25분 47초–26분 28초 | 55분 | 46% |
| **macos arm64 (configsync)** | **실패** | 11분 2초(끊겼다) | - | 20분 | 55% |
| macos arm64 (configsync, reviews) | 통과 | 8분 34초 | - | 20분 | 42% |
| macos arm64 (configsync, walks) | 통과 | 9분 28초 | - | 20분 | 47% |
| macos arm64 (go) | 통과 | 8분 53초 | - | 20분 | 44% |

| Go package | job | 시간 | Go의 10분의 |
|---|---|---|---|
| **internal/worker/configsync** | macos (configsync) | **10분에 끊겼다** | 100% |
| **internal/worker/configsync** | macos (configsync, walks) | 8분 29초 | 84% |
| internal/worker/configsync | macos (configsync, reviews) | 7분 32초 | 75% |
| internal/configrepo | macos (go) | 6분 54초 | 68% |
| internal/worker/configsync | linux (go, web, docs) | 6분 10초 | 61% |
| internal/worker/configsync | linux (integration) | 5분 57초 | 59% |
| internal/configrepo | linux (integration) | 5분 44초 | 57% |
| internal/worker | macos (go) | 5분 33초 | 55% |
| internal/worker | linux (go, web, docs) | 4분 44초 | 47% |
| internal/controlplane | linux (integration) | 4분 37초 | 46% |
| internal/worker | linux (integration) | 4분 29초 | 44% |
| internal/configrepo | linux (go, web, docs) | 3분 18초 | 33% |
| internal/gatesmoke | linux (integration) | 2분 5초 | 20% |

나머지 package는 1분이 되지 않는다. **8분을 넘은 것은 지적이다**: 앞의 둘. 그 run 뒤에 더한 시험 다섯은 모두 끊긴 job의 것이다(이름 431개 → 436개). 그래서 **그 workflow로 다시 push하면 그 job은 다시 빨갛다.** 한 부분을 명령 둘로 나누는 patch를 먼저 저장소 밖에서 만들었다: Go의 10분은 명령마다 세어진다. 시험, runner, 권한은 그대로다. 결정 43 ■ 3은 `timeout-minutes`만 말하므로 이것은 소유자에게 물었다. 소유자 결정 44 ■ 9가 승인했다(2027-01-01). 제 commit 하나로 branch에 들었다. 시험 이름 968개와 지어낸 25개가 여섯 명령 가운데 정확히 하나에 든다. 여섯 명령마다의 이름: 275, 161, 206, 257, 56, 13(`ci_names.py`). 그 뒤의 run에서 명령마다의 시간을 다시 읽는다.

앞 head의 run 52684717578(`bd1012d`)에서 읽은 것이다:

| Go package | job | 시간 | Go의 10분의 |
|---|---|---|---|
| internal/worker/configsync | macos (configsync, reviews) | 7분 36초 | 75% |
| internal/worker/configsync | macos (configsync) | 7분 20초 | 73% |
| internal/worker/configsync | macos (configsync, walks) | 7분 4초 | 70% |
| internal/worker/configsync | linux (go, web, docs) | 5분 2초 | 50% |
| internal/controlplane | linux (integration) | 4분 31초 | 45% |
| internal/worker/configsync | linux (integration) | 4분 8초 | 41% |
| internal/configrepo | linux (integration) | 4분 3초 | 40% |

견주면: 끊긴 부분은 7분 20초에서 10분 너머로, 걸음은 7분 4초에서 8분 29초로 늘었다. 두 run 사이에 시험 이름이 그 부분에서 359 → 431, 걸음에서 47 → 68이다. 이름이 469 → 465인 리뷰의 부분은 7분 36초와 7분 32초다(이름은 source에서 세었다. 둘은 macOS에서 build되지 않는다).

**같은 일에 더 드는가.** 앞 head(`bd1012d`)와 `0adf45a`를 둘째 Mac에서 같은 이름의 시험으로 번갈아 돌렸다(앞, 뒤, 뒤, 앞. 세 번). processor 시간(user와 sys의 합)의 가운데 값과, git을 부른 수(한 번씩 세었다)다. 시계의 시간은 그 장비의 다른 일 때문에 견주지 않는다:

| 시험 | 개수 | `bd1012d` | `0adf45a` | git, 앞과 뒤 |
|---|---|---|---|---|
| 걸음 48개(`TestTheWalksThatFailedPass`의 같은 씨) | 49 | 86.7초 | 92.9초 | 5,140 / 5,140 |
| `TestReport25AFileThatLeftItsNameIsNotRemovedElsewhere`, link의 줄 | 49 / 51 | 28.3 | 28.0 | 1,877 / 1,905 |
| `TestReport24WhereAFileOfTheScopeMayBeMoved`, `off_true` | 169 | 82.0 | 81.9 | 5,230 / 5,226 |
| `TestDecision39TheScopeThatWaits` | 5 | 214.7 | 259.2 | 15,309 / 16,426 |
| `TestR24WhatIsKnownOfAFileThatIsGone`와 둘 | 297 | 190.9 | 190.4 | 13,271 / 13,273 |
| `TestReport25AnOrdinaryRemovalIsNotAskedAbout`와 둘 | 133 | 49.3 | 47.9 | 3,131 / 3,131 |

- *걸음의 7%는 걸음의 것이다.* `0adf45a`의 제품을 앞 head의 걸음 파일 셋으로 돌리면 앞 head와 같다(다시 세 번: 앞 head 94.0초, 제품만 새 것 94.4초, 둘 다 새 것 105.1초).
- *`TheScopeThatWaits`는 값이 부하를 크게 탄다*(차례마다 +14%, +25%, +4%). 멈추는 자리의 수는 같고(71과 136), 늘어난 git 1,117번은 대부분 이 시험에 더한 확인이다: 자리마다 "이미 나갔는가"를 두 번 묻고 한 번에 git 둘이다(137번 × 실행 둘 × 넷 = 1,096). 나머지는 따지지 않았다.
- *look 하나*(저장소에 두지 않은 시험). 파일 400개, directory 20개: 할 일이 없는 look은 앞 head 45.8 ms, 새 것 46.0 ms이고 git을 부르지 않는다. 저장 하나를 보내는 두 look은 제 process에서 230 ms와 232 ms, 지움 하나는 210 ms와 211 ms다(부하가 같았던 앞의 두 차례. 기다리는 파일 다섯이 있어도 2% 안이다). **같은 일에 더 든다는 증거를 찾지 못했다.** 늘어난 시간은 새 시험의 것이다.

### 소유자 결정 44의 최소 보호 (2027-01-01)

[소유자 결정 44](../../audits/2027-01-01_OWNER_DECISION_44.md) ■ 10과 ■ 11이 한계 28의 (거), (너), (더)에 최소 보호를 만들게 했다. 규칙과 견준 것, 닿지 않는 때와 조건 여섯의 표는 [ADR-037](../../../docs/adr/ADR-037.md)의 "소유자 결정 44 뒤의 규칙"에 있다. **해결이 아니다**: 파일이 어디로 갔는지 알아내지 않는다. 근본 해결은 BL-296의 필수 완료 조건이다.

| commit | 무엇 |
|---|---|
| `3fe3dd3` | 제품: `ledger.go`, `scan.go`, `sync.go` |
| `f4e3ab0`, `53b0b1f` | 제품: `status.go` 한 곳(아래 "만들다가 찾은 것" 1과 5)과 그 시험. |
| `fa3e6f0` | 제품: `placement.go`의 한 함수(아래 "만들다가 찾은 것" 4)와 그 시험 |
| `49aa2eb`, `17bfa7f`, `78d5339`, `ee3c0fb`, `8e4a15f` | 시험과 걸음의 판정 |
| `81da162`, `37aa09b` | 시험만: 옮긴 것을 처음 본 look의 줄, 살았던 심은 결함 셋의 줄 |
| `b2a42e9` | 제품: 훑은 것만 장부의 날짜를 바꾸고, main이 쓴 장부의 날짜는 모르는 것으로 친다(`ledger.go`, `sync.go`, `scan.go`는 주석뿐). (a)와 (b)를 닫는다. **제품의 마지막 commit이다** |

**고치기 전에 빨갛고 고친 뒤에 푸른 것.** 새 시험을 `9759d0e`의 제품에 넣어 돌렸다. 이름이 맞도록 하는 일이 없는 필드와 함수만 더했다.

Linux, configsync 전체(`49aa2eb`의 시험). 앞의 제품: 11,204 통과, 295 실패(이름의 끝까지 센 줄로 275), 193 건너뜀. `49aa2eb`의 제품: 11,500 통과, 0 실패, 192 건너뜀. 빨갰던 줄:

| 시험 | 빨갰던 줄 |
|---|---|
| `TestDecision44ARemovalThatNoRecordTellsOfWaits` | 52 |
| `TestDecision44AMoveThatNoRecordTellsOfBeforeAStart`(거), `TestDecision44AMoveOfAFileThatNoLookSawAtItsName`(너, 더) | 2, 15 |
| `TestDecision44TheQuestionsOfOrdinaryWork`(묻기를 요구하는 칸), `TestDecision44TheMargin`, `TestDecision44WhatIsMadeInTheMomentOfTheRecord` | 32, 5, 1 |
| `TestReport24WhereAFileOfTheScopeMayBeMoved` | 57 |
| `TestDecision42WhatIsAcceptedIsHereAndComesBack`, `TestDecision42TheWaysOutBesideATwin` | 36, 30 |
| `TestAFileThatMovesWhileItsRevisionIsSent` | 10 |
| `TestTheLimitsOfDecision38AsTheyAre`, `TestDecision39WhatIsAcceptedIsHereAndComesBack` | 5, 1 |
| `TestWhatNoLookSawMayBeWhatIsGone`, `TestEveryWayANameComesToBeOfTheRevisionUnseen`, `TestR21ARemovalWaitsForWhereTheFileIsHeld` | 6, 3, 3 |
| `TestR26ReportWhatWaitsBelowAMarkHidesNoMove`, `TestR27ReportWhatIsLeftOutHidesNoMove` | 2, 1 |
| `TestTheWalksAskOfAFileThatALookHasSeen` | 6 |
| status 하나: `TestTheWalksThatFailedPass`의 두 씨, `TestWhatIsNotPutIsShownAtOnce` | 2, 1(두 이력) |
| 권한 비트: `TestAFileMadeAgainUnderTheSameNumberHasItsMode` | 3 |
| 제품의 source를 읽는 둘: `TestR15AFunctionThatCannotFailAsksNothingThatCan`, `TestR21WhatIsLookedAtIsTold` | 1, 1. 새 함수의 이름이 목록에 있어서다. 동작이 아니다 |

`TestDecision46WhatNoChangeTimeTellsOf`(그때의 이름은 `TestNotAcceptedWhatNoChangeTimeTellsOf`이고, 그때 닿지 않던 넷이다)는 앞의 제품에서도 푸르다: 그것은 고친 것이 아니다.

**여느 일의 값** (`TestDecision44TheQuestionsOfOrdinaryWork`: 건드린 꼴 넷 × 때 셋 × 일 열둘, 144칸. 물은 것마다 `--mine` 하나로 끝나고, 다시 시작해도 다시 묻지 않는다).

| 기다리는 파일을 | 여느 일 스무 가지의 물음 |
|---|---|
| 아무도 건드리지 않았거나 읽기만 했다, 도는 동안과 멈춘 동안 | 0 |
| 멈춘 동안 건드렸다(저장, mode, 확장 속성, hard link, 시각을 되돌린 저장) | 13: `rm -r` 여섯 6, 다른 branch 4, 지우기 1, 다른 파일 위로 1, 이름을 바꾸고 저장 1 |
| 건드렸고, 멈추기 전에 look이 지나갔고, 30초가 넘었다 | 0 |
| 같고, 30초 안에 멈췄다 | 13과 같다. 결정 42의 80칸 가운데서는 다섯 칸이 묻는다(여유를 30초로 두고 모두 그 안에 하게 했을 때) |

스무 가지의 수는 시제품에서 쟀고(둘째 Mac), 저장소의 시험은 그 가운데 열둘을 요구한다. `TestDecision42OrdinaryWorkAsksNothing`의 80칸은 마지막 code에서도 0이다.

**장부를 더 쓰는 수.** 할 일이 없는 look 30번에 0. 기다리는 파일이 여유보다 자주 저장되는 동안 0, 쉬면 1. 그래서 많아야 분에 둘이다(여유를 30ms로 두고 세었다). 장부를 쓰는 데 걸린 만큼 날짜가 훑기의 시작보다 이르므로, 쓰기가 느린 때 여유가 막 지났으면 하나 더 쓴다: Linux의 전체 실행에서 한 번 보았고(시험이 여유만큼만 기다렸다), 쓰기를 50 ms 늦추면 언제나 그렇다. 시험은 이제 여유의 두 배를 기다린다. 쓸 수 없으면 옛 날짜가 남고, 다시 시작하면 묻고, 그 look은 실패하지 않는다. 쓸 수 없는 기록 directory로 보았고 정말 찬 디스크로는 보지 않았다.

**look의 시간** (시제품, 둘째 Mac, 파일 1,990개 16 MB). 할 일이 없는 look 78–80 ms로 앞과 같고, 가장 긴 look 0.8초(다른 것을 함께 돌린 한 번 1.4초). 읽기에서 쓰기까지는 잰 셋에서 0.4–17 ms. 여유 30초는 그 스무 배를 넘는다.

**만들다가 찾은 것.**

1. *status가 look 하나 늦게 말하는 파일*(무작위 걸음 `TestWhatWaitsOnAWalk`의 200950849649550과 200950849649714, Linux). 목록을 읽을 수 없던 directory가 열렸고 거기 대소문자만 다른 이름의 기다리는 파일이 있었다. revision의 파일은 놓이지 않는데(맞다), 그 look의 `config status`가 그것을 말하지 않고 다음 look부터 말했다. 잃는 것도 나가는 것도 없다. 이 PR 안에서 생겼다: 두 걸음은 `b0c4ed9`, `27bba67`, `523717e`, `e586a0b`에서 푸르고 `0adf45a`부터 빨갛다(`3d43de8`, `9ebc19e`, `9759d0e`에서도). 씨의 수: 이 둘이 든 이웃 600개에서 둘이고(`9759d0e`), 1–1500에서는 하나도 없다(`3d43de8`와 `9759d0e`에서 저마다 1,500개 통과). 이 시험은 돌 때마다 24개를 아무렇게나 고르므로 CI도 드물게 빨갰을 수 있다. status가 곧바로 말하게 했다. 두 씨는 늘 도는 목록에 들었고, 그 걸음에 필요한 것만 남긴 이력 둘이 `TestWhatIsNotPutIsShownAtOnce`다: 앞의 status에서 둘 다 빨갛다. main에서는 돌리지 않았다.
2. *사본이 없어도 혼자 나가던 것.* 시작한 뒤로 아무도 들여다볼 수 없던 directory에서 옮겼고, 그 directory가 다시 닫힌 look이 지나갔다. `9759d0e`까지 새 파일이 없어도 지움이 혼자 나갔다. 기록은 새 파일이 없으면 묻는다고 적고 있었다. 이제 묻는다.
3. *file system의 시계가 걸음으로 간다.* 규칙 3의 첫 꼴은 "장부보다 먼저 만들어졌다"였고, look이 놓은 파일과 그 look의 장부가 같은 순간에 놓이면 이름만 바꾼 파일을 물었다(Linux에서 한 줄. `TestR24WhatIsKnownOfAFileThatIsGone`). 이제 같은 순간도 먼저로 친다. `TestDecision44WhatIsMadeInTheMomentOfTheRecord`.
4. *되돌리면서 다시 만든 파일의 권한.* `TestD31AFileKeepsItsPermissions`의 한 줄이 Linux에서 한 번 빨갰다(0755가 아니라 0600. commit하지 않은 code의 전체 실행). 다시 돌려 넘기지 않고 까닭을 찾았다. 적용을 되돌릴 때 그 자리에 있던 파일이 staging directory에서 없어졌으면 내용을 앞의 revision에서 새로 만들고 앞의 권한을 준다. 돌려놓는 것이 원래 파일인지 새로 만든 것인지를 **inode 번호로** 갈랐는데, ext4는 방금 없어진 파일의 번호를 다음 파일에 준다. 그러면 원래 파일로 쳐서 만든 때의 0600이 남았다. `9759d0e`의 container에서 다른 시험 없이 돌리면 80번 가운데 80번 그랬고, 함께 도는 시험이 번호를 먼저 가져가면 드러나지 않는다. 결정 44와 관계없고 이 PR의 `3336a6a`부터다. 내용은 맞고, 권한은 좁아지기만 했다. 가져오는 함수가 어느 쪽인지 말하게 했다. `TestAFileMadeAgainUnderTheSameNumberHasItsMode`(앞의 code에서 다섯 가운데 셋이 빨갛다: 0600과 0400은 어느 쪽이나 같다. macOS는 번호를 다시 주지 않아 건너뛴다).
5. *status가 보류된 파일을 읽을 수 없는 것이라고 말했다.* 1을 고친 `f4e3ab0`이 만든 것이다. 기다리는 파일을 revision의 파일이 있을 이름으로 옮기고 다른 파일에 `config add`를 하면, 그 이름이 보류된다. 다음 look까지 status가 그것을 `held`가 아니라 `file.unsafe`로 말했다(앞에서는 `held`였다). 심은 결함 하나를 아무 시험도 잡지 않아서 드러났다: 걸음은 그 상태를 만들지만(1,500개 가운데 14) 판정이 무엇이라고 말하는지는 묻지 않는다. 이제 두 자리가 한 곳에서 말하고, 아직 아무 말도 없는 이름에만 말한다. `TestWhatACommandHeldIsShownAsHeld`(`f4e3ab0`의 status에서 빨갛다). push한 적은 없다.
6. *look이 아닌 것이 쓴 장부의 날짜*(정해 둔 범위의 씨 934601, Linux, `78d5339`). 아래의 "닫는 실행이 찾은 것"이다.
7. *날짜가 시계의 걸음만큼 이르다.* 6을 고치는 첫 꼴에 있었고 commit한 적이 없다. 훑기가 시작한 때는 쓴 때에서 거꾸로 세므로, look이 revision의 파일을 놓고 바로 훑으면 그 파일이 날짜보다 1–10 ms 뒤에 만들어진 것으로 보일 수 있다. 그러면 건드려진 기다리는 파일 곁에서 이름만 바꾼 파일을 물었다(Linux, `TestR24WhatIsKnownOfAFileThatIsGone`의 가지를 25번: 2,200줄 가운데 아홉). 날짜가 훑기 앞의 마지막 쓰기보다 이르지 않게 했다: 같은 시험에서 0이다. `TestDecision44TheDateIsNotOfBeforeWhatWasPutHere`는 쓰기를 느리게 하여 언제나 드러낸다.

**장부를 다시 쓰다가 죽는 것** (저장소에 두지 않은 시험. `53b0b1f`까지의 쓰기다. 날짜를 놓는 쓰기로 다시 한 것은 그 아래에 있다). look의 끝이 하는 것과 같은 함수로 29 KB의 장부를 이어서 쓰는 process를 아무 때나 SIGKILL로 죽였다. macOS 100번: 장부는 매번 온전하고 같은 글자였고, 64번은 곁에 쓰다 만 파일이 남았고, 33번은 앞의 장부 그대로였다. Linux: 같은 100번에 매번 온전하고, 61번은 쓰다 만 파일이 남았고, 47번은 앞의 장부 그대로였다. 장부를 쓰는 모든 곳과 같은 길이다. 전원이 끊기는 것은 보지 않았다. 쓰기가 실패하는 것은 `TestDecision44TheMargin`이 본다.

**닫는 실행이 찾은 것 (빨간 실행 하나, 까닭 둘).** Linux의 정해 둔 범위 930001–942000을 `78d5339`(제품 `53b0b1f`)에서 셋으로 나누어 돌렸다. 933001–936000이 **빨갰다**. 나머지 둘은 통과했다. 푸르게 하려고 다시 돌린 것은 없다.

- *934601: 제품의 결함이다.* 옮긴 파일의 지움이 묻지 않고 혼자 나갔다. 파일을 기다리는 이름 위로 옮겼고, 그 look이 강제로 끝났고, `config add` 하나가 장부를 썼고, 켰다. 규칙은 장부의 날짜를 "마지막으로 쓰인 때"로 읽었는데 명령은 파일이 어디에 있는지 보지 않는다. 그때 ADR-037은 이것을 (b)로 적고 있었고 걸음은 그 줄을 놓아 주었다. 이 씨는 놓아 주는 조건 밖이었다(강제로 끝난 look이 파일을 새 이름에서 본 뒤다). `d2b959a`와 main도 혼자 보낸다. 걸음 일곱으로 줄인 이력이 `TestDecision44OnlyASurveyDatesTheRecord`에, 씨는 늘 도는 목록에 있다.
- *934464: 시험의 결함이다.* 판정이 look 하나의 훑기 둘 가운데 둘째만 지녀서, 첫째에서 본 것을 물으면 없는 map을 읽고 죽었다. 처음에 "훑은 것이 아무것도 찾지 못했다"고 적었으나 틀렸고 고쳐 적는다. 고친 판정(`8e4a15f`)에서 그 씨는 통과한다. 죽은 뒤의 씨 1,970개는 그 실행에서 끝나지 않았다. 그래서 그 범위는 마지막 code에서 통째로 돌렸다.

**(b)가 남겨 둘 수 없던 까닭.** (b)는 실패 없이도 났다: Worker가 꺼진 동안 옮기고, 30초 넘게 뒤에 명령 하나를 하고, 켠다. 결정 44 ■ 11의 조건 1과 3을 채우지 못했다. 앞의 결정(38, 39, 42)이 한시적으로 받아들인 글 가운데 사이의 명령을 말하는 것은 없었다. 남는 것은 `state.json`의 시각을 다른 것이 바꾼 때이고, ADR-037의 (b)가 말한다.

**장부를 쓰는 자리와 날짜.** code에서 찾은 쓰는 자리마다 한 줄이다(`TestDecision44OnlyASurveyDatesTheRecord` 23줄): 명령 셋, 받아 적기, 게시의 네 쓰기, 놓기와 거절, 표시, 앞의 version을 옮겨 적기, 이어받은 적용. 줄마다 날짜가 그대로이고(앞의 version을 옮겨 적는 것은 모르는 날짜가 된다) 다시 시작하면 묻는다. 두 system에서 같다.

- *main에서 올리기*: main의 build는 무엇을 쓰든 쓴 때를 날짜로 놓았으므로, version이 앞의 것인 장부의 날짜는 모르는 것으로 친다. 올리기 전에 옮긴 것도 묻는다. 값은 한 번이다: 기다리는 파일이 있으면 main의 마지막 look 뒤로 없어진 파일마다 하나(이름만 바꾼 것도). 기다리는 것이 없으면 0이다. 첫 look이 실패했거나, 옮겨 적은 바로 뒤에 강제로 끝났거나, 다른 PC들에 닿지 못했어도 같다(`TestDecision44TheUpgradeFromMain`). *되돌아가면*: main `6393ad4`는 이 build의 장부를 "of another version"이라며 거절하고, 장부의 글자와 날짜를 그대로 두고, 아무것도 게시하지 않는다(날짜가 1970년인 것과 한 시간 전인 것에서 돌렸다. 저장소에 두지 않은 시험). 날짜를 두기 전에도 같았다.
- *state directory를 복사하거나 되살린 것* (저장소에 두지 않은 시험, macOS, 여유 0): 시각을 지니는 복사(`cp -Rp`)로 옮긴 앞이나 뒤에 뜬 것을 되돌려 놓으면 묻는다. 지니지 않는 복사(`cp -R`)로는 묻지 않고 지움이 나간다: ADR-037의 (b)다. 지운 것이 이미 나간 뒤에 앞의 사본을 되돌려 놓으면 어느 쪽도 다시 묻지 않는다.
- *이름을 처음 바꾼 때에 새로 묻는 것*: 놓은 look이 실패하거나 강제로 끝난 뒤 어느 look도 끝나기 전에 이름만 바꾼 파일. 둘레의 45칸 가운데 여섯이고(39칸은 앞과 같다: 28은 묻지 않고 11은 묻는다) 한계 29 (파)에 이 고침의 새 값으로 적었다(`TestDecision44RenamedBeforeALookSawIt`). 다른 꼴과 달리 **아무도 기다리는 파일을 건드리지 않았다**.
- *옮긴 것을 처음 본 look이 다른 까닭으로 장부를 쓰고 강제로 끝난 때*: 날짜가 옮긴 때보다 늦은 장부는 그 이름이 어디로 갔는지도 말한다(훑기가 찾은 것이 장부에 들어간 뒤에야 그 시작이 날짜가 된다). 쓰는 까닭 다섯 × 쓴 뒤마다 강제로 끝내기, 열다섯 칸(`TestDecision44TheLookThatSeesAMoveSaysSoWithItsDate`, `81da162`). 날짜만 있고 그 말이 빠진 장부를 쓰게 심으면 열다섯 모두 빨갛다.
- *날짜를 놓지 못하면*: 장부의 내용과 날짜와 기록 directory가 그대로이고, 명령이나 look이 그 error를 말하고, 곁에 남는 파일이 없고, 다시 시작하면 묻는다.
- *30초보다 긴 look* (저장소에 두지 않은 시험, 진짜 여유 30초, 34–35초짜리 look, 그 뒤의 두 look은 장부를 쓰지 못한다): 파일을 읽는 동안과 게시하는 동안 둘 다 `53b0b1f`에서는 혼자 나갔고(장부의 날짜가 look의 시작보다 34초 뒤였다) 이제 묻는다(0–3 ms 앞). macOS와 Linux에서 한 번씩.
- *시계*: 날짜는 장부가 있는 file system의 시계로 적는다. container의 여느 자리에서 두 시계의 차이는 −1.4에서 +6.8 ms였고, Mac의 directory를 container에 붙인 자리에서는 20–44 ms였고 놓은 날짜가 초 단위로 잘려 돌아왔다(더 이르므로 묻는 쪽이다).
- *쓰는 값*: flush의 수는 전과 같다(하나). 쓰는 시간 의 가운데 값은 파일 20개의 장부와 2,000개의 장부에서: macOS(둘째 Mac) 앞 7.94·10.88 ms, 지금 7.95·10.91 ms. Linux container 앞 3.48·2.85 ms, 지금 3.40·2.91 ms(저마다 200번). 할 일이 없는 look 60번에 쓰는 수는 앞과 같다: 1. 기다리는 파일이 저장되는 동안 1, 여느 파일이 저장되는 동안 2, 다른 PC가 게시한 때 1.
- *죽는 것*: 날짜를 놓는 쓰기로 같은 시험을 다시 했다. system마다 100번 죽였고 장부는 매번 온전했고, 쓴 때를 날짜로 지닌 적이 없다. 쓰다 만 파일이 남은 것은 macOS 43번, Linux 52번이고, 앞의 장부 그대로였던 것은 14번, 56번이다(macOS의 것은 위 7을 고치기 앞의 code다)
- *여느 일*: 명령이나 revision이 든 일흔두 가지 가운데 열에서 묻는 것이 1에서 6이 되었고 예순둘은 같다. 두 system에서 같다. 열 모두 건드려진 기다리는 파일 곁의 지움이고, 명령이 없었으면 앞의 code도 여섯을 물었다. 여느 저장과 동기화에 새로 묻는 줄은 없다. 저장소의 시험이 그 열을 이름을 들어 요구한다.
- *끝내는 길*: 물음 여섯에 명령 여섯. Worker가 도는 동안 하면 다시 시작해도, 강제로 끝나도 다시 묻지 않는다. 꺼진 동안 하면 켤 때 저마다 한 번 더 묻는 때가 있고 그 답으로 끝난다(`TestDecision44AnsweredWhileTheWorkerIsOff`).

**기대를 바꾼 시험.** 묻지 않고 나가기를 말하던 줄이 묻기를 요구한다. 줄마다 읽었다.

| 시험 | 전에 받아들여졌던 것 | 이제 |
|---|---|---|
| `TestTheLimitsOfDecision38AsTheyAre` | 28 (가)·(나)의 멈춘 동안, (사), (카) | 묻는다. 줄은 `closed44`로 남아 있다 |
| `TestDecision39WhatIsAcceptedIsHereAndComesBack` | 결정 39 표의 3번((사)) | 묻고, `--mine`까지가 되찾는 길이다 |
| `TestDecision42WhatIsAcceptedIsHereAndComesBack`, `TestDecision42TheWaysOutBesideATwin` | 28 (카), (파) | 같다 |
| `TestAFileThatMovesWhileItsRevisionIsSent` | 28 (파)의 열 칸 | 묻는다 |
| `TestReport24WhereAFileOfTheScopeMayBeMoved` | 28 (가), (나), (카)의 57줄 | 묻는다 |
| `TestDecision44AMoveThatNoRecordTellsOfBeforeAStart`, `TestDecision44AMoveOfAFileThatNoLookSawAtItsName` | 없다. 이름이 `TestNotAccepted…`였다 | 묻는다 |
| `TestR26ReportWhatWaitsBelowAMarkHidesNoMove` 2줄, `TestR27ReportWhatIsLeftOutHidesNoMove` 1줄 | 옮기면서 사본도 남긴 것이 함께 나갔다 | 묻는다. **새 값이다**: (너)와 가를 수 없다 |
| `TestWhatNoLookSawMayBeWhatIsGone` 5줄 | 기다리는 파일을 rename으로 저장하고 다시 시작했다 | 묻는다. 새 값이다(한계 29 (파)) |
| `TestEveryWayANameComesToBeOfTheRevisionUnseen` | 들여다볼 수 없던 directory에서 지운 파일은 나갔다. 첫 look이 보기 전에 이름을 바꾼 파일과, 첫 look이 실패한 뒤 이름을 바꾼 파일은 새 이름과 함께 나갔다 | 묻는다. 새 값이다 |
| 만든 장부를 `save`로 쓰던 시험 72자리 | 해당 없다. `save`는 쓴 때를 날짜로 놓았다 | 그 자리들은 `forged`로 쓴다: 앞의 `save`가 주던 날짜를 준다. 요구하는 것은 그대로다 |

그래서 결정 39와 42가 한시적으로 받아들인 줄 가운데 이제 묻는 것은 한계 28의 (가)의 멈춘 동안, (나), (사), (카), (파)다. 그대로 나가는 것은 (라)에 남은 하나, (마), (하)다.

**판정을 바꾼 것 (걸음).** *엄격해진 것*: 다시 시작한 뒤에는 옮긴 파일을 더 따라가지 않던 것을, 이제 따라가고 지움이 혼자 나가면 결함으로 친다. (2027-01-01 고침) **이 하나는 승인한 글이 없었고 리뷰 25차가 찾은 결함을 가렸다. 이제 없다**: 위의 "리뷰 25차". 그때의 글: *놓아 주는 것은 하나*이고 이름을 들어 센다: 옮긴 자리에 다른 파일이 있다. 처음에는 둘이었다: "옮긴 뒤에 look이 아닌 것이 장부를 썼다"도 놓아 주었고, 그것이 (b)였다. (b)를 닫은 commit이 그 줄을 뺐다. `TestTheWalksLetOffAMoveThatNoLookCanTell`이 남은 하나는 수까지 요구하고, 뺀 하나는 장부의 날짜를 앞처럼 놓는 Worker를 결함으로 찾기를 요구한다. *본 것을 말하는 곳*: 걸음은 look 하나가 두 번 훑을 때 둘째만 지니고 있었다. 이제 훑을 때마다 지닌다(`8e4a15f`. 아래의 934464). 장부보다 새것이 없다고 믿게 심은 Worker는 `TestTheWalksAskOfAFileThatALookHasSeen`과 `TestWhatTheWalksLeaveOutHidesNoFaultNextToIt`에서 빨갛다. 범위에서 놓아 준 수: Linux 930001–942000에서 4번(씨 넷), macOS 950001–952000에서 5번(씨 다섯). 모두 "옮긴 자리에 다른 파일이 있다"다.

**돌린 것.** 닫는 실행은 모두 제품의 마지막 commit `b2a42e9`의 제품에서 했다. Linux는 `b2a42e9` 자체, macOS는 시험만 더한 `37aa09b`다: 시험이 아닌 파일은 글자까지 같다(`git diff --stat b2a42e9 37aa09b -- . ':!*_test.go'`가 비어 있다). 그 앞의 실행은 commit을 적었고 닫는 것으로 세지 않는다.

| 무엇 | Linux (이 Mac의 container, 대소문자를 가른다), `b2a42e9` | macOS 27.0.1 (둘째 Mac, 가르지 않는다), `37aa09b` |
|---|---|---|
| configsync 전체 | 11,699 통과, 0 실패, 194 건너뜀 | 10,169 통과, 0 실패, 609 건너뜀(나머지 4,876, reviews 3,528, walks 1,765 통과) |
| cmd/worker, internal/worker | cmd/worker 84 통과, internal/worker 205 통과, 1 건너뜀, 실패 0 | cmd/worker 84 통과, internal/worker 205 통과, 1 건너뜀, 실패 0 |
| `-race` | 돌리지 않았다 | configsync 10,169 통과, 0 실패, 609 건너뜀. cmd/worker 84, internal/worker 205 통과, 0 실패. race 0 |
| 모든 조합(`AEOS_PAIRS=all`) | 9,248 통과, 0 실패 | 8,092 통과, 0 실패(1,156씩 일곱. Linux의 여덟째는 가르는 volume에서만 만들 수 있다) |
| 정해 둔 무작위 범위 | 930001–942000: 12,000개 가운데 12,000개 통과(3,000개씩 넷) | 950001–952000: 2,000개 가운데 2,000개 통과 |

`b2a42e9` 뒤의 시험(`81da162`, `37aa09b`)은 Linux에서 따로 돌렸다: `81da162`의 줄은 다섯 번에 80줄 통과, `37aa09b`의 새 줄이 든 시험들은 다섯 번에 230줄 통과, 실패 0.

닫는 실행이 아닌 것(제품이 그 뒤에 바뀌어 모두 새로 돌렸다):
- `78d5339`(제품은 `53b0b1f`). Linux: configsync 11,513 통과, 0 실패, 194 건너뜀. cmd/worker 84, internal/worker 205 통과, 0 실패. 조합 9,248 통과, 0 실패. **범위 930001–942000은 빨갛다**: 934601이 실패했고(제품의 결함), 934464에서 시험이 panic으로 끝나 그 묶음의 1,970개가 끝나지 않았다. 통과한 씨는 12,000 가운데 10,028개다. macOS: configsync 9,963 통과, 0 실패, 609 건너뜀(나머지 4,673, reviews 3,528, walks 1,762 통과). `-race`는 앞 절반 3,270 통과, 0 실패, race 없음이고 뒤 절반은 6,030 통과에서 멈췄다(제품이 바뀌게 되어서다). 조합과 범위는 시작하지 않았다.
- `b2a42e9`를 만드는 동안 commit하지 않은 code로 돌린 전체 실행은 여기 세지 않는다. 그때 빨갰던 것은 "만들다가 찾은 것" 7과, 바뀐 뜻에 맞춰 고친 시험이다.
- `49aa2eb`(제품은 `fa3e6f0`), Linux: configsync 11,500 통과, 0 실패, 192 건너뜀. cmd/worker 84, internal/worker 205 통과, 0 실패. 그 뒤에 제품이 한 번 바뀌어(`53b0b1f`) 다시 돌렸다.
- `78d5339`의 첫 실행(03:22)은 빨갰다. 돌린 사본에 `docs/`가 없었고, RECOVERY.md를 읽는 시험 여섯이 그것을 열지 못했다: configsync의 `TestR10EveryCauseOfTheLogIsInTheRunbook`, `TestTheRunbookFindsAFileOfACommit`, `TestTheRunbookFindsAFileByItsNumber`와 cmd/worker의 `TestTheRunbooksReenrollmentIsACommandThatRuns`, `TestTheRunbooksWayOutOfManyRemovals`, `TestNoCommandOfTheRunbookRunsTheirs`. 사본을 채우고 두 package를 처음부터 다시 돌린 것이 위의 표다.
- 조합의 첫 실행은 첫 부분 뒤에 멈춰 섰다: 돌리는 script가 끝나지 않는 감시를 기다렸다. 제품의 일이 아니다. 고친 script로 처음부터 다시 돌렸다.

internal/configrepo는 다시 돌리지 않았다: 앞의 실행 뒤로 그 package와 그것이 쓰는 것이 바뀌지 않았다. 통합 시험은 CI가 돈다.

**심은 결함.** 규칙의 결함 33개(`ledger.go`, `scan.go`, `sync.go`)를 하나씩 심었다. 고른 시험(다시 걷는 무작위 걸음은 뺐다)에 대어 27개가 잡혔고 **여섯이 살았다**. 여섯 모두 줄을 더했고 심으면 저마다 제 줄이 빨갛다. 제품은 그대로다. 29개는 둘째 Mac, 넷은 이 Mac에서 돌렸고 모두 macOS다.

| 살았던 것 | 그러면 무엇이 틀리나 | 이제 잡는 줄 |
|---|---|---|
| 장부를 저장 바로 뒤에 다시 쓴다 | 이어지는 저장마다 쓴다 | `TestDecision44TheMargin` "left alone for the margin" |
| 기다리지 않는 파일이 건드려져도 다시 쓴다 | 여느 저장마다 쓴다 | 같은 시험 "a file that does not wait" |
| 거절된 scope에서도 다시 쓴다 | 거절된 scope의 저장된 것이 바뀐다 | 같은 시험 "refuses the scope" |
| directory가 건드려지면 없어진 파일마다 건드려진 것으로 친다 | **기다리는 파일 곁의 파일을 지우면 묻는다** | `TestDecision44ADirectoryIsTouchedByWhatIsBesideTheFile` |
| 물을 때 이미 없는 파일은 건드리지 않은 것으로 친다 | 지움이 묻지 않고 나간다 | `TestDecision44WhatIsGoneWhenItIsAskedMayBeTheFile` |
| 만들어진 때를 말하지 않는 새 파일을 먼저 만들어진 것으로 친다 | 지움이 그 파일과 함께 나간다 | `TestDecision44ARemovalThatNoRecordTellsOfWaits` "nothing says when" |

33개 가운데 `ledger.go`와 `sync.go`에 심는 아홉은 `b2a42e9`가 그 글자를 바꾸어 다시 심었다(Linux): 아홉 모두 잡혔다. `scan.go`의 스물넷은 code가 바뀌지 않아 다시 돌리지 않았다.

**장부의 날짜에 심은 것** (`b2a42e9`, macOS, 23개. 결정 44의 시험과 걸음의 판정을 보는 시험에 대었고 package 전체가 아니다). 18개가 잡혔고 **다섯이 살았다**. 셋은 줄을 더했고(`37aa09b`) 심으면 빨갛다. 둘은 보이는 것을 바꾸지 않는다. 제품은 그대로다.

| 살았던 것 | 그러면 무엇이 틀리나 | 이제 |
|---|---|---|
| 훑기의 시작이 아니라 지금을 보고 날짜를 새로 할지 정한다 | 여유보다 오래 걸린 look이, 다음 look이 어차피 다시 쓸 것을 한 번 더 쓴다 | `TestDecision44TheMargin` "takes longer than the margin" |
| 장부를 이름을 주기 전에 flush하지 않는다 | 전원이 끊기면 새 이름에 빈 파일이 있을 수 있다 | `TestDecision44TheRecordIsFlushedBeforeItHasItsName` |
| 장부의 이름을 flush하지 않는다 | 전원이 끊기면 앞의 장부로 돌아갈 수 있다 | 같은 시험. 그 이름을 flush할 때의 실패를 심는 다른 시험들도 이것을 잡지 않았다 |
| 실패한 훑기도 날짜로 친다 | 없다: 부르는 셋이 모두 그 error로 끝나고 그 뒤에 쓰지 않는다 | 줄이 없다 |
| 임시 파일의 mode를 놓지 않는다 | 없다: 만들 때부터 0600이다. 주인의 권한을 빼는 umask에서만 다르다 | 줄이 없다 |

**`status.go`와 `placement.go`에 심은 것** (`53b0b1f`, `fa3e6f0`의 고침 일곱, Linux, 아무렇게나 걷는 시험 둘을 뺀 package 전체): 일곱 모두 잡혔다.

**CI의 시간** (run 52993966359, `d2b959a`, macOS의 configsync job 셋이 명령 둘씩인 첫 run. 여덟 job 모두 통과).

| job | 시간 | 앞의 어림 | 한도 |
|---|---|---|---|
| linux (go, web, docs) | 7분 35초 | 10분 18초–11분 7초 | 25분의 30% |
| linux (integration) | 23분 40초 | 25분 47초–26분 28초 | 55분의 43% |
| macos (configsync) | 12분 40초 | - | 그때 25분의 50% |
| macos (configsync, reviews) | 8분 3초 | - | 20분의 40% |
| macos (configsync, walks) | 7분 36초 | - | 20분의 38% |
| macos (go) | 8분 16초 | - | 20분의 41% |

Go의 10분에 가장 가까운 package는 `internal/configrepo`(macOS) 6분 29초, 64%다. 끊겼던 configsync는 명령마다 5분 58초와 5분 40초다. 8분을 넘은 package는 없다. `macos (configsync)`의 한도 30분은 이 측정으로 정했다(ADR-032, `9759d0e`).

시험 이름은 `37aa09b`에서 991개(macOS)이고, 이름마다 여섯 명령 가운데 정확히 하나에 든다(`ci_names.py`: 297, 162, 206, 257, 56, 13).

건너뛴 줄(위 표의 configsync 전체): Linux 194, macOS 609. `go test -v`의 `--- SKIP` 줄을 시험과 그 아래 시험 모두에서 센 것이다. **Linux 194 = 88 + 56 + 50, macOS 609 = 553 + 56.** 88은 Linux에서만 건너뛰었고 macOS에서 통과했다. 553은 macOS에서만 건너뛰었고 Linux에서 통과했다. 56은 두 곳에서 같은 이름으로 건너뛰었다. 50은 Linux에서 건너뛴 줄인데 macOS에는 그 줄이 없다: 그 줄을 지닌 `TestReport23AMoveToAnotherCaseOfWhatWaits`를 macOS가 통째로 건너뛰어 한 줄(553의 하나)로만 남는다. 그래서 macOS의 줄 수에 50이 들지 않고, 두 실행 어디서도 돌지 않은 것은 56 + 50 = 106이다: 101은 아래 "건너뛴 줄"이 까닭을 댄 것이고, 다섯은 gitleaks가 있어야 도는 것이다(container에도 둘째 Mac에도 없다: `TestWhatGoesOfAnotherWorkerIsSentAgain`, `TestAFailingWorkerTakesOnePlace`, `TestThePlacesOfALongFault`, `TestWhatLostItsPlaceIsSentAnew`, `TestTheStoreTakesWhatAWorkerSends`). 그 다섯은 gitleaks가 있는 이 Mac(macOS 26.5.2)에서 `37aa09b`로 따로 돌렸다: 줄로 19 통과, 0 실패, 0 건너뜀.

### 건너뛴 줄

`91f076e`의 configsync 전체에서 건너뛴 줄은 Linux 246, macOS 552다. 까닭은 모두 시험이 말한다(까닭을 말하지 않은 줄 0).

| | 줄 | 무엇 |
|---|---|---|
| macOS에서만 건너뛰고 Linux에서 돈다 | 479 | 대소문자를 가르는 volume이 있어야 하는 것 473, 지운 inode 번호를 다시 주는 volume이 있어야 하는 것 6. 479 모두 Linux에서 통과했다 |
| Linux에서만 건너뛰고 macOS에서 돈다 | 38 | 두 이름을 하나로 보는 volume이나 만든 때를 바꿀 수 있는 volume이 있어야 하는 것, container에 gitleaks가 없는 것 하나. 38 모두 macOS에서 통과했다 |
| 어디서도 돌지 않았다 | 208 | 73은 두 곳에서 모두 건너뛰고, 135는 Linux에서 건너뛰고 macOS에서는 시험 전체를 건너뛴다(대소문자를 가르는 volume의 것이다) |

**이 208줄의 까닭을 믿지 않고 해 보았다.** 처음에는 시험이 말하는 까닭만 읽고 189줄을 "만들 수 없는 조합"이라고 적었다(`bd1012d`의 이 절). 틀렸다. 그 189에서 15줄을 먼저 정한 씨(20261230)로 뽑았고, 뽑힌 것이 든 두 시험의 그런 줄 165개를 모두 실제로 해 보았다: 91개는 할 수 있는 것이었다. 뽑힌 15줄 가운데는 10이다. `860c75f`가 그 91과 한계 28 (가)의 16을 돌게 했다.

| 208줄 | 줄 | `860c75f`부터 |
|---|---|---|
| `TestReport25AFileThatLeftItsNameIsNotRemovedElsewhere`: 기다리는 이름 위로 옮기고 rename으로 저장한 것이 모두 look 앞이다(한계 28 (가)) | 16 | **돈다.** 건너뛰기를 빼고 돌려 보니 `b0310fd`에서는 열여섯 모두 옛 이름의 지움이 혼자 나갔다(내용은 새 이름에 온전하고 보류되어 있으며 `config status`가 보이고 나가지 않는다). **둘**(옛 이름에 아무것도 없었다)은 소유자가 한시적으로 받아들인 것이고(결정 38 ■ 2의 ②, 결정 39 ■ 1) 지금의 동작을 그대로 요구한다. BL-318이 닫으면 실패하고 물음을 뒤집는다. **열넷**(옛 이름에 다른 것이 있었다)은 한계 28의 (가)이면서 (아)이거나 (자)였다. 받아들였다고 적고 건너뛴 것이 틀렸다. `e80910d`에서 **고쳤다**: 이제 묻고 두 답이 끝낸다. main `603b33a`와 `b0c4ed9`는 나간다: 48가지의 표가 ADR-037 한계 28의 "겹치는 것"에 있다 |
| `TestReport23AMoveToAnotherCaseOfWhatWaits`의 `--mine`과 `--theirs` | 80 | **돈다.** 사용자가 칠 수 있는 명령이다. 거절되고, 줄은 이어서 본다 |
| 같은 시험의 directory가 대소문자를 바꾸는 것 | 5 | **돈다.** 표시만 있고 아무것도 없는 이름이라 바꿀 수 있다 |
| `TestWhatAGlanceSaysOfAPath`의 directory를 가리키는 link 아래 | 6 | **돈다.** 그 아래에는 무엇이 있을 수 있고, glance는 거기서 아무것도 보지 않는다 |
| 같은 시험의 나머지 | 24 | 남는다. 파일이거나 없는 것의 아래에는 만들 수 없다(해 보았다: 열기가 거절된다) |
| 위의 directory가 바꾸는 것의 나머지 | 50 | 남는다. scope의 맨 위라 directory가 없거나(35), 그 이름의 directory가 이미 있다(15) |
| `TestTheWayInvariants`의 `remove … undo after`와 `TestR10ADirectoryAtThePathOfAFileToBeTakenOutIsNeverLost` | 21 | 남는다. 시험이 그 경우를 실제로 돌리고 그 경계가 오지 않았거나 앞 경계와 같은 디스크일 때만 건너뛴다: 돌 때마다 다시 보인다 |
| `TestR15WhatIsHeldIsHeldInAnyCase`, `TestR26OnceTheRecordSaysItTheCommandIsDone`의 `the_journal,_stopped_true` | 3 | 남는다. 아무도 들어갈 수 없는 directory 안의 이름은 바꿀 수 없고, 닫힌 directory는 오류를 낼 뿐 process를 멈추지 않는다(읽은 것이고 해 보지 않았다) |
| `TestR27ReportWhatIsLeftOutHidesNoMove/zz.md,_it_goes_false`의 둘 | 2 | 남는다. 값 때문이다: 담을 수 있는 가장 많은 파일의 revision이다. 손으로 한 번씩 돌렸고 통과했다(Linux 3초, macOS 16초씩) |
| `TestARemovalWithoutItsOutcomeUnderAnIdentityGivenAgain/the_inode_given_again` | 1 | 남는다. container의 volume도 APFS도 같은 inode 번호를 다시 주지 않았다. 번호가 같은 것처럼 읽게 한 짝 `the_birth_told`는 두 곳에서 돈다 |

그래서 어디서도 돌지 않는 줄은 208에서 101이 되었다. 바꾼 세 시험은 그 commit의 code로 Linux에서 1,187줄이 통과했고(706과 481) 실패가 없다. macOS에서는 그 volume에서 도는 두 시험이 441줄 통과했고 실패가 없다. 제품은 바뀌지 않았다.

**`e42ad9a`의 전체에서**: 건너뛴 줄은 Linux 142, macOS 534다. macOS에서만 482(모두 Linux에서 통과했다), Linux에서만 40(모두 macOS에서 통과했다), 그 실행에서 어디서도 돌지 않은 것 102다. 위의 101에 `TestReport25AnotherFileWithTheNumberOfTheFirst`가 더해졌다: 지운 inode 번호를 file system이 다시 주어야 도는 줄이고, container에서도 그때그때 다르다. 셋을 이어 돌린 가운데 이 시험은 세 번 다 돌아 통과했고, 위에서 "주지 않았다"고 적은 `the_inode_given_again`도 한 번 돌아 통과했다(`20c558c`, Linux).

### 깨 본 것

목록은 101개다: 이번 회차의 조건 55와 앞 회차의 것 46. 모두 먼저 compile해 보고(하나라도 안 되면 아무것도 돌리지 않는다) 하나씩 심어 돌린다. 한 변이는 한 곳에서만 돈다.

- **둘째 Mac(macOS 27.0.1), `e42ad9a`의 code: 74개.** 목록의 앞에서부터. 처음에는 가까운 시험(24·25차와 결정 38–40의 것)으로, 거기서 산 것은 하나씩 본다: 그것을 가르는 시험을 찾거나 줄을 더하고, 그 시험만을 다시 돌린다.
- **이 Mac의 Linux container(memory 한도 1.5 GB), `20c558c`의 code와 아래에 이름을 댄 새 줄: 27개.** 새 목록의 끝에서부터. 같은 가까운 시험이고, Linux에서 산 것은 이 Mac의 macOS 26.5.2에서 다시 돌린다: 그런 것이 없었다. 둘의 제품 code는 같다(`20c558c`가 바꾼 것은 주석 하나다).

- 잡힌 것 74, 가까운 시험에서 산 것 27, 돌지 않은 것 0.
- A-of-any-conflict: **줄이 없었다.** 충돌 중인 파일을 directory 밖에 두고 `--mine`으로 지움을 정한 뒤, look이 그 지움을 보내기 전에 바로 그 파일이 기다리는 이름 위로 오면 다시 묻는다. 변이는 지움을 혼자 내보냈다. 줄: `TestReport25DecidedWhileItWasElsewhere`.
- A-forgets-below-a-mark: **줄이 없었다.** 표시된 directory에 대한 사용자의 말은 그 아래 있다가 기다리는 이름으로 간 파일에 대한 말이 아니다: 그것은 따로 묻는다. 변이는 묻지 않고 지움을 내보냈다. 있던 시험 `TestReport25ItWasBelowAMarkedDirectory`가 물음의 수를 세기만 하고 견주지 않았다. 이제 견준다.
- N1-number-only: 지워진 파일의 번호를 다시 주는 file system에서만 드러난다: macOS의 APFS는 주지 않는다. Linux에서 `TestReport25AnotherFileWithTheNumberOfTheFirst`와 `TestReport25SavedWithTheNumberOfWhatWaited`가 있다.
- N2-a-second-name-counts: 더 넓은 시험이 잡는다(`TestR21ARemovalWaitsForNoOtherHeldFile`, `TestTheLimitsOfDecision38AsTheyAre`): 이 Mac(macOS 26.5.2)에서 `e42ad9a`의 제품 code로 그 둘만 돌려 보았다.
- H-writes-into-the-one-before: **같은 동작이다.** 복사하지 않아도 `append`는 앞 look의 목록의 길이 밖에만 쓰고, 그 목록은 제 길이까지만 읽힌다. 새 look은 값을 제 목록에 옮겨 적는다. 실패한 look 뒤에는 그 자리를 다시 쓴다. 어느 시험도 다르다고 할 수 없다. 복사는 그대로 둔다: 빼는 것은 얻는 것이 없는 제품의 변경이다.
- N7-named-is-refused-too: **줄이 없었다.** command line은 이름과 `--all`을 함께 받지 않으므로 사용자는 거기 이르지 못하지만, 함수 `Add`는 둘을 함께 받는다. `20c558c`가 줄을 더했고(`TestReport25WhatIsNamedIsAddedWithAllToo`) 그 줄이 이 변이를 잡는다(macOS 26.5.2).
- C-shared-too: **줄이 없었다.** 공유 directory에서 불확실한 이름의 위 directory가 대소문자만 바뀌었고 거기 아무것도 없을 때 `--mine`은 거절한다. 변이는 표시를 끝냈다. 같은 시험이 잡는다(macOS 26.5.2).
- C-though-something-was-there: **줄이 없었다.** 마지막 look이 파일을 본 불확실한 이름이 지금은 다른 철자로 있을 때 `--mine`은 거절하고 까닭을 말한다. 변이는 받아들였다. 줄: `TestReport25MineGoesByWhatIsAtTheNameItself`(macOS 26.5.2에서 잡는다. 대소문자를 가르는 volume에서는 답이 같다).
- M242-every-new-hold: **줄이 없었다.** revision이 도중에 보류한 파일(다른 PC가 지웠고 여기서는 읽을 수 없다)은 전부터 그 이름에 있었으므로, 그때 다른 파일의 지움을 묻지 않는다. 변이는 물었다(더 묻는 쪽이다). 줄: `TestReport25WhatARevisionHoldsDidNotComeThere`(두 system에서 잡는다).
- D-held-is-seen: macOS에는 이것이 드러나는 자리가 없다: `h.md`와 `H.md`가 함께 있어야 한다. Linux에서 같은 가까운 시험(`TestR24TwoCommandsBeforeALook`)이 잡는다: 그 시험만 돌려 보았다.
- D-anew-though-marked: **줄이 없었다.** 보류되어 있고 불확실하기도 한 이름에 `add --all`이 `config resolve`를 말하는지 묻지 않았다. 변이는 "look을 기다리라"고 했고, 그 말대로 해서는 끝나지 않는다. 줄: `TestReport25AddAllNamesTheDecisionToBeMade`(두 system에서 잡는다).
- F-any-kind: **줄이 없었다.** 길에 있는 것이 파일이 아닐 때(link, 또는 읽을 수 없는 그 파일 자신) "여기서는 파일이다"라고 말하지 않는지 묻지 않았다. 줄: `TestReport25NotEverythingInTheWayIsAFile`(두 system에서 잡는다).
- F-shared-too: **줄이 없었다.** `--mine` 뒤에 돌아올 수 있다는 말은 사용자 자신의 directory에서만 한다. 줄: `TestReport25AFileInTheWayInTheSharedDirectory`(두 system에서 잡는다).
- below-though-held: **줄이 없었다.** 불확실한 directory 아래에 보류된 파일이 다시 보이게 된 것은 그것이 온 것이 아니므로, 그때 다른 파일의 지움을 묻지 않는다. 변이는 물었다(더 묻는 쪽이다). 줄: `TestReport25WhatComesToLightBelowAMarkWasThere`(두 system에서 잡는다).
- A10-shut-is-no-name: **같은 동작이다**(Linux와 macOS). 목록으로 읽을 수 없는 directory는 거기 있는 파일이 어느 것인지 물으려고 열 수도 없다. 그래서 묻는 쪽은 늘 "아무도 모른다"로 끝나고, 읽지 못하는 파일과 아무도 모르는 파일은 다음의 같은 갈래로 간다.
- L1-asks-once: 대소문자를 가르는 volume에만 드러난다: Linux에서 `TestReport24AddAllAsksAgainOfWhatIsLeft`가 잡는다.
- against-no-unseen: 더 넓은 시험이 잡는다(`TestR21AddOfADirectorySaysThatItIsOne`, `TestReport22AddOfWhatIsElsewhere`, `TestReport23`, `TestReport23WhatAnActCosts`. 이 Mac의 macOS 26.5.2).
- shared-with-one-that-goes-too: 더 넓은 시험이 잡는다(`TestR21AddOfTwoNamesOfOneFile`. 이 Mac의 macOS 26.5.2).
- shared-unreadable: **줄이 없었다.** 기다리는 파일의 다른 이름을 읽을 수 없을 때 `add --all`은 그 이름만 두고 까닭을 말하고 나머지를 놓아 준다. 줄: `TestReport25ASecondNameThatIsNotThereToReadStays`(macOS 26.5.2에서 잡는다).
- shared-gone: **줄이 없었다.** 같은 이름이 물음과 읽기 사이에 없어진 때다. 같은 시험이 그 사이에 지우고 본다(macOS 26.5.2에서 잡는다).
- shared-error-is-nothing: **가까운 줄이 macOS에는 없었다.** 기다리는 것을 볼 수 없어 아무도 모를 때다. 같은 시험이 잡는다(macOS 26.5.2).
- L242-resolve-though-conflicting: **줄이 없었다.** 놓이지 않은 이름이 충돌 중이고 거기 directory가 있을 때 `--mine`은 그 충돌을 푼다. 줄: `TestReport25WhatIsToBeDecidedIsNotOnlyNotHere`(대소문자를 가르는 volume에서 잡는다).
- L242-resolve-though-marked: **줄이 없었다.** 놓이지 않은 이름에 확인 필요 표시가 있으면 두 명령이 그 표시를 푼다. 줄: `TestReport25WhatIsToBeDecidedIsNotOnlyNotHere`(대소문자를 가르는 volume에서 잡는다).
- L242-resolve-though-held: **줄이 없었다.** 그 자리에 link가 있고 보류되어 있으면 명령은 그것을 말한다. 줄: `TestReport25NothingElseIsSaidToWaitForAnotherCase`(대소문자를 가르는 volume에서 잡는다).
- L242-resolve-though-a-file: **줄이 없었다.** 마지막 look 뒤에 파일이 생겼으면 "여기에 없다"고 말하지 않는다. 줄: `TestReport25NothingElseIsSaidToWaitForAnotherCase`(대소문자를 가르는 volume에서 잡는다).
- L242-not-unplaced: **줄이 없었다.** 여기 있다가 지워진 파일은 `--theirs`로 돌아온다. 줄: `TestReport25NothingElseIsSaidToWaitForAnotherCase`(대소문자를 가르는 volume에서 잡는다).
- L242-unplaced-by-nothing: **줄이 없었다.** link가 막고 있는 이름을 두고 다른 이름이 기다린다고 말하지 않는다. 줄: `TestReport25NothingElseIsSaidToWaitForAnotherCase`.

산 것을 더한 줄과 그것을 가르는 시험에만 다시 돌린 결과다(제품은 `20c558c`의 것, 시험은 `c6876ab`의 것. Linux container, 그리고 이 Mac의 macOS 26.5.2의 여느 volume):

| 변이 | Linux | macOS |
| --- | --- | --- |
| A-of-any-conflict | 잡힌다 | 잡힌다 |
| A-forgets-below-a-mark | 잡힌다 | 잡힌다 |
| N1-number-only | 잡힌다 | 산다 |
| N2-a-second-name-counts | 잡힌다 | 잡힌다 |
| H-writes-into-the-one-before | 산다 | 산다 |
| N7-named-is-refused-too | 잡힌다 | 잡힌다 |
| C-shared-too | 산다 | 잡힌다 |
| C-though-something-was-there | 산다 | 잡힌다 |
| M242-every-new-hold | 잡힌다 | 잡힌다 |
| D-held-is-seen | 잡힌다 | 산다 |
| D-anew-though-marked | 잡힌다 | 잡힌다 |
| F-any-kind | 잡힌다 | 잡힌다 |
| F-shared-too | 잡힌다 | 잡힌다 |
| below-though-held | 잡힌다 | 잡힌다 |
| A10-shut-is-no-name | 산다 | 산다 |
| L1-asks-once | 잡힌다 | 잡힌다 |
| against-no-unseen | 잡힌다 | 잡힌다 |
| shared-with-one-that-goes-too | 잡힌다 | 잡힌다 |
| shared-unreadable | 잡힌다 | 잡힌다 |
| shared-gone | 잡힌다 | 잡힌다 |
| shared-error-is-nothing | 잡힌다 | 잡힌다 |
| L242-resolve-though-conflicting | 잡힌다 | 산다 |
| L242-resolve-though-marked | 잡힌다 | 산다 |
| L242-resolve-though-held | 잡힌다 | 산다 |
| L242-resolve-though-a-file | 잡힌다 | 산다 |
| L242-not-unplaced | 잡힌다 | 산다 |
| L242-unplaced-by-nothing | 잡힌다 | 잡힌다 |

- `O-list-opens-anything`(directory가 아닌 것을 나열하려고 연다)은 스스로 pipe에서 기다린다. 시험 셋이 "waits for a pipe"라고 실패한 것이 적힌 뒤에도 process가 끝나지 않아 내가 그 container를 끝냈다. 실패가 적혔으므로 잡힌 것으로 센다.
- **앞서 `5d4cba9`에서 돌린 것**(Linux container와 이 Mac의 macOS 26.5.2): 그때의 목록 51 가운데 39가 잡혔고, 아홉이 살았고, 셋은 compile되지 않아 돌지 않았다. `e42ad9a`가 바꾼 것은 `survey`의 그 조건뿐이라 다른 함수의 결과는 이 code에도 맞지만, 위의 수에는 넣지 않았다. 산 아홉과 셋의 줄은 `e42ad9a`와 `20c558c`가 더했다("옛 이름의 다른 철자에 무엇이 있던 것").
- 둘째 게시(`b0310fd`)의 조건 여섯은 따로 돌렸고 모두 잡혔다(위).

### `AEOS_PAIRS=all`

`3d43de8`에서 명령마다 나누어 하나씩 돌렸다(`TestWhatWaitsInTwoWays`의 모든 조합). Linux: 9,255 통과, 0 실패, 0 건너뜀(`3d43de8`). macOS: 8,099 통과, 0 실패, 0 건너뜀(`0adf45a`).

앞의 세 실행은 통과로 세지 않는다: 4 GB container에서 memory가 모자라 끝난 것(exit 137), `b0c4ed9`에서 끝나지 않은 macOS의 것(2,733줄), 그리고 조정자가 `5f6dee0`에서 2시간 44분 만에 멈춘 macOS의 것(그때까지 통과한 줄 14,279, 실패 0).

### 글을 고친 것

- 결정 38의 기록: ②의 범위(한계 28의 (가)·(나)·(다)·(바))를 "든다"에서 "물었다"로, "이 변경이 만든 것은 없다"는 문장을 거두고 M24-1과 R24-M1을 적었다. 조건 여섯 가운데 실패한 명령과 두 volume의 줄을 고쳤다. **소유자의 글은 고치지 않았다.**
- ADR-037: 23차의 절에 날짜 있는 주를 달았고, 한계 28·29·39·41을 고쳤다.
- RECOVERY와 명령의 도움말(R12-M1 (b)): 충돌하던 파일의 자리에 만든 directory 안의 파일이 기다리는 때, `add`가 더하지 않는 것 둘, `--all`만의 거절, `--mine`이 바로 게시하는 때.
- 이 파일의 23차 절: `TestReport23AddADirectoryWithLinks`가 R23-L2를 보인다는 문장은 그때 틀렸다(위). 23차의 `-race`는 전체가 아니라 새로 쓰거나 고친 시험만이었다.
- registry: BL-320(새 항목, R24-L2), BL-328(새 항목), BL-296, BL-301, BL-305, BL-318. 두 번호는 임시다.

### 하지 않은 것, 남은 것

- 두 Mac의 측정(R9-M4). 이 code로 재야 한다.
- Windows에서의 실행, 전원을 끊는 시험. 대소문자를 가르는 macOS volume에서는 전체가 아니라 아래 "소유자 결정 39와 40"의 표만 돌렸다.

## 리뷰 23차 (`72c3912`, 2026-12-29–30)

구현한 agent의 자체 검증이고 **독립 리뷰가 아니다**. 이 수정(`72c3912` 위의 commit 열: `8e11090`, `cb4d53c`, `92e9df7`, `3efc883`, `7fb3e25`, `d21d76b`, `0d760ff`, `3fa99d9`, `dcd822e`, `cde06fe`. 제품 code는 `d21d76b`에서 끝났고 뒤의 넷은 시험만 바꾼다)을 본 reviewer는 아직 없고, 여기서 닫은 finding도 없다.

| reviewer | 판정 | 무엇 |
|---|---|---|
| Antigravity CLI | `72c3912`에 **FAIL** | 새 지적 R23-H1, R23-H2, R23-H3(high), R23-M1, R23-M2(medium), R23-L1, R23-L2(low). 열린 채인 것: R12-M1 (b), R17-M2, R9-M4 |
| Claude(새 문맥) | `72c3912`에 **FAIL** | 새 지적 M23-1, M23-2(medium), L23-1, L23-2(low). 열린 채인 것: R9-M4 |

심각도는 그 보고의 것이고 고치지 않았다. 그 commit의 CI는 통과했다(run 52449683193. macOS에서 이 package의 두 `go test`는 307초와 245초, Linux job에서 166초).

(2026-12-29 더함) **20–23차의 reviewer.** 이 파일의 20–22차와 PR은 Antigravity CLI의 근거로 소유자 결정 36을 적었는데, 그 결정은 19차 하나의 것이었고 따로 받은 승인은 없었다. [소유자 결정 38](../../audits/2026-12-29_OWNER_DECISION_38.md) ■ 4가 PR #50의 20–23차 증거를 인정하고 #50이 끝날 때까지 쓰는 것을 조건을 붙여 승인했다. 다른 PR에는 미치지 않는다. 앞의 기록과 판정은 그대로 둔다.

규칙과 까닭, 버린 길, 값은 [ADR-037](../../../docs/adr/ADR-037.md) "23차 리뷰의 지적과 규칙"에 있다. 한계 28·39·41에서 소유자가 받아들인 것과 아닌 것은 거기와 결정 38의 기록에 있다.

### 적힌 순서를 먼저 재현했다

아래의 시험은 새것이거나 이번에 더한 것이다. 마지막 시험 file을 `72c3912`의 제품 code에 넣어 Linux container(arm64, root 아님, 대소문자를 가른다)에서 돌렸다. 거기 없는 이름 둘(`Resolved.Beside`, `ledger.hold`)만 바꿔 적었다.

| 시험 | 이 build에서 통과한 줄 | `72c3912`에서 실패 | `72c3912`에서 통과 |
|---|---|---|---|
| `TestDecision38ACommandEndsNoOtherHold` | 32 | 1 | 31 |
| `TestDecision38ACommandThatFailsChangesNoHold` | 413 | 37 | 379 |
| `TestDecision38WhatWaitsCostsAnOrdinarySaveNothing` | 1 | 0 | 1 |
| `TestReport23` | 25 | 23 | 2 |
| `TestReport23AConflictOfTwoNewFilesHasTheOtherSideOfItsRevision` | 1 | 0 | 1 |
| `TestReport23AFreedNumberIsNoFileThatWaited` | 1 | 1 | 0 |
| `TestReport23AHoldAndTheReasonOfTheLook` | 1 | 1 | 0 |
| `TestReport23ALinkAndALookThatFails` | 1 | 1 | 0 |
| `TestReport23AMoveAndALookThatFails` | 142 | 12 | 128 |
| `TestReport23AMoveToAnotherCaseOfWhatWaits` | 580 | 376 | 204 |
| `TestReport23ARemovalBesideWhatWaitsIsARemoval` | 36 | 3 | 33 |
| `TestReport23ARemovalInTheLookThatListsADirectoryAgain` | 1 | 0 | 1 |
| `TestReport23ARenameInTheLookOfANewTwin` | 2 | 2 | 0 |
| `TestReport23AddADirectoryWithLinks` | 1 | 1 | 0 |
| `TestReport23AddOfDirectoriesThatCanBeListedAgain` | 2 | 1 | 1 |
| `TestReport23AnotherDirectoryIsAnotherMemory` | 1 | 1 | 0 |
| `TestReport23AnotherDirectoryIsAnotherMemoryAfterItsSurvey` | 1 | 1 | 0 |
| `TestReport23BesideWhatWaits` | 2 | 1 | 1 |
| `TestReport23MineBelowAMarkThatWasListed` | 1 | 1 | 0 |
| `TestReport23MineOfAConflictWhereADirectoryIs` | 1 | 1 | 0 |
| `TestReport23MineOfADirectory` | 1 | 1 | 0 |
| `TestReport23MineOfANameWhoseFileWaitsByAnother` | 1 | 1 | 0 |
| `TestReport23OneOfTwoNamesAlone` | 1 | 1 | 0 |
| `TestReport23ResolveBesideWhatWaits` | 36 | 22 | 14 |
| `TestReport23WhatACommandNames` | 3 | 2 | 1 |
| `TestReport23WhatAnActCosts` | 28 | 10 | 18 |
| `TestReport23WhatIsMovedOntoANameThatIsMarkedAndHeld` | 1 | 0 | 1 |
| `TestReport23WhatWaitsBesideAMarkKeepsItsWord` | 2 | 2 | 0 |
| `TestReport23WhatWaitsGetsAnotherCaseItself` | 24 | 12 | 12 |
| `TestReport23WhatWaitsInOneOfThreeCases` | 2 | 0 | 2 |
| `TestReport23WhenAFileWasMadeIsAskedOnce` | 1 | 0 | 1 |
| `TestTheLimitsOfDecision38AsTheyAre` | 30 | 5 | 25 |

`72c3912`에서도 통과하는 줄은 달라지지 않아야 하는 이웃이거나 지금의 동작을 적은 것이다. `TestReport23AMoveToAnotherCaseOfWhatWaits`의 135줄은 두 build에서 똑같이 건너뛴다(그 줄에 없는 조합).

(2026-12-30 고침, 리뷰 24차 R24-L3) 위의 `TestReport23AddADirectoryWithLinks`는 R23-L2를 보이지 않았다: 실패한 까닭은 답에 적힌 경로였고, 시험의 link는 기다리는 파일의 것이 아니었다. 고친 시험은 "리뷰 24차"에 있다. 위의 수는 그때의 것이다.

`TestTheLimitsOfDecision38AsTheyAre`의 나가는 줄은 `72c3912`에서도 모두 똑같이 나간다: 받아들인 셋도, 받아들이지 않은 것도 이 변경이 만든 것이 아니다. (2026-12-30 고침, 리뷰 24차) 이 시험에 있는 줄만의 말이다. 이 변경이 만든 결함이 둘 있었고(M24-1, R24-M1) 이 시험은 그것을 보지 않았다. 한계 28의 (가)·(나)·(다)·(바)를 "받아들인" 것으로 센 것도 고쳤다: 그때는 물은 것이었고, 소유자 결정 39 ■ 1이 그 글에 든다고 답했다.

걸음(`TestWalkOfNamesInEveryCase`, `r29_walk_test.go`)은 규칙을 만들기 전에 만들었고 제품의 함수를 쓰지 않는다. 마지막 걸음의 씨 300001–303000을 `72c3912`에서 돌리면 3,000 가운데 541개가 실패한다. 이 code에서는 실패가 없다.

### 만드는 동안 더 찾은 것

설계와 시제품에 없던 것이다. 모두 고쳤고 이름 있는 시험이 있다.

| 무엇 | 어떻게 찾았나 | 시험 |
|---|---|---|
| **규칙이 만든 구멍**: `q.md`를 기다리는 `h.md` 곁의 `H.md`로 바꾸고 저장하면 `q.md`의 지움만 나갔다(`72c3912`에서는 둘 다 나갔다) | ADR-037 "승인을 기다리는 것" 23의 글과 대어 보았다. 시제품의 걸음 12,000개는 못 보았다: 묻지 않았다 | `TestReport23AMoveToAnotherCaseOfWhatWaits`. 걸음도 이제 묻는다 |
| 그것을 막은 첫 code가 좁았다: 같은 look에서 다른 PC의 파일이 기다리던 이름에 놓이면 지움이 나갔다 | 걸음 2,500개(씨 30001–32500) 가운데 둘 | 같은 시험의 "another PC has the name that waits" |
| 또 넓었다: 기다리는 이름에 directory가 서 있으면 그 뒤의 **모든** 지움과 이름 바꾸기가 물었다 | 걸음 4,000개(씨 30001–34000) 가운데 하나. 다른 물음에 걸려 나왔다: 걸음은 값을 묻지 않는다 | `TestReport23ARemovalBesideWhatWaitsIsARemoval`(고치기 전 code에서 30줄 가운데 15가 실패) |
| 또 좁았다: 옮긴 새 이름에 앞의 look이 까닭을 적어 두었으면(거기 놓지 못한 다른 PC의 파일이 있었고, 그것이 지워졌다) 지움이 나갔다 | 걸음(씨 41833) | 같은 시험의 "another PC had the new name". 이제 보류를 적는 자리가 그 까닭을 지운다(`ledger.hold`) |
| 또 좁았다: 옮긴 뒤 그 directory의 대소문자까지 바꾸면 처음 만나는 다른 철자에는 파일이 없어, 지움이 나갔다 | 걸음(씨 101019) | 같은 시험의 "its directory gets another case". 이제 같은 이름의 모든 철자에 묻는다 |
| 또 좁았다: 표시(`uncertain`)가 있는 이름은 빼고 물었다. 새 `d/H.md`를 만든 look에 지운 `k.md`가 한 번 묻는데(한계 29 (다)), 그 자리의 `K.md`나 `k.md`로 `q.md`를 옮기고 저장하면 지움만 나갔다. **`72c3912`와 main에서는 둘 다 나갔다** | 걸음(씨 80762)이 `K.md`를, 그 이력을 세 build에서 돌려 본 것이 `k.md`를 찾았다. 걸음은 뒤의 것을 못 보았다: revision의 이름 위로 옮긴 것을 모두 그 파일의 고침으로 쳤다. 이제 묻는다 | 같은 시험의 "marked" 줄. `TestTheLimitsOfDecision38AsTheyAre` |
| 또 좁았다(아래 "늦게 실패한 걸음"의 X2): 기다리던 `h.md`가 그 사이 없어졌으면 `H.md`에 온 것이 그것일 수 있다며 묻지 않았다. `h.md`를 지우고 `q.md`를 `H.md`로 옮겨 저장하면 지움만 나갔다(`72c3912`도 같다. main은 둘 다 보낸다) | 늦게 나온 걸음들을 함께 따지다가. 처음에는 결정 38의 ②로 읽었는데, 소유자의 글은 "보류 중인 이름"이고 `H.md`는 그 이름이 아니어서 닫았다 | `TestReport23WhatWaitsGetsAnotherCaseItself`, `TestReport23AFreedNumberIsNoFileThatWaited`, 앞 시험의 "gone" 줄. 걸음도 묻는다 |
| 그것을 닫은 첫 code가 느렸다: 보류된 파일 6,000개의 directory를 대소문자만 바꾸고 모두 고친 look에 900개를 지우면 look 하나가 46초였다(파일을 만든 시각을 짝마다 다시 물었다) | 넣기 전에 재었다 | `TestReport23WhenAFileWasMadeIsAskedOnce`. 파일마다 한 번만 묻는다: 1.7초 |
| 넓었다: 다른 파일이 새로 기다리게 된 바로 그 look에 **상관없는 directory의 이름을 바꾸면** 그 안의 파일마다 물었다 | 앞의 build와 나란히 돌린 여느 일의 이력(아래) | `TestReport23ARenameInTheLookOfANewTwin` |
| **나가는 길이 없었다**: `H.md`에 표시가 있고 `h.md`가 기다리는데 다른 PC의 revision에 `h.md`가 오면, 보류가 끝나고 충돌은 생기지 않아 status가 `h.md`를 말하지 않았고 `--mine H.md`는 "look이 아직 보지 못한 파일이 있다"며 늘 거절했다(`72c3912`는 말하지 않지만 거절하지도 않는다) | 걸음(씨 70073) | `TestReport23WhatWaitsBesideAMarkKeepsItsWord`. 표시가 있는 동안에는 보류가 끝나지 않는다 |
| 승인받지 않은 것까지 했다: 옮긴 새 자리가 **충돌**이어도 지움이 기다렸다("승인을 기다리는 것" 20의 (가). BL-318이 물을 것이다) | 걸음의 물음을 좁히기 전에, 같은 이력을 두 build에서 돌려 대어 보았다 | 거두었다. `TestTheLimitsOfDecision38AsTheyAre`의 "20:" 네 줄 |
| directory의 이름을 disk에 내리는 것만 실패하면 명령은 실패했다고 했는데 보류는 끝나 있었다 | 결정 38의 조건을 옮긴 시험 | `TestDecision38ACommandThatFailsChangesNoHold` |
| 충돌하던 이름에 directory가 서면 look이 본 뒤에 만든 파일도 기다렸다(어느 volume에서나. RECOVERY의 글과 어긋났다) | 값의 표 | `TestReport23WhatAnActCosts`, `TestR15WhatStandsAtANameTheRecordKnows` |

### 늦게 실패한 걸음을 함께 따진 것

`3efc8833` 뒤에 실패한 걸음을 하나씩 고치지 않고 모아 놓고 따졌다. 씨마다 가장 짧은 걸음을 손으로 적어 세 build(main `603b33a`, `72c3912`, 이 code)에서 돌렸다. look이 중간에 끊기는 걸음은 끊기는 자리를 모두 해 보았다. (가) 규칙이 덮었어야 하는 제품의 결함, (나) 결정 38이 받아들인 정확한 한계 안, (다) 받아들이지 않은 열린 한계, (라) 물음이 틀렸다. (다)는 없었다.

| 씨 | 가장 짧은 걸음 | 사람이 잃거나 보는 것 | `72c3912` | main | |
|---|---|---|---|---|---|
| 80762 | `d/h.md`가 기다린다. 새 `d/H.md`를 만들고 `k.md`를 지운다, look 둘(하나는 실패), `mv q.md K.md`, rename으로 저장 | `q.md`가 다른 PC에서 혼자 지워졌다. 내용은 여기 `K.md`에만 있고 보류로 보인다 | 둘 다 나간다 | 둘 다 나간다 | (가). 이 build가 만든 것이었다 |
| 101019 | `d/h.md`가 기다린다. `mv d D`, 쓰지 못한 look, look, `mv q.md D/H.md`, rename으로 저장, `mv D d` | `d/H.md`로 같다 | 지움만 나간다 | 둘 다 나간다 | (가) |
| 70073 | `d/H.md`에 표시가 있고 `d/h.md`가 곁에서 기다리는데 다른 PC가 `d/h.md`를 보낸다 | 잃지 않는다. status가 `d/h.md`를 말하지 않고 `--mine d/H.md`가 늘 거절된다 | 끝난다 | 끝난다 | (가). 이 build가 만든 것이었다 |
| X1 (걸음이 아니라 따지다가 찾았다) | 80762와 같고 `mv q.md k.md`: 지워져 답을 기다리는 바로 그 이름 | `q.md`가 혼자 지워졌다. 내용은 `k.md`에 있다 | 둘 다 나간다. 거기서는 `k.md`에 표시가 없다 | 둘 다 나간다 | (가). 걸음은 이것을 고침으로 쳐서 보지 못했다 |
| X2 (따지다가 찾았다) | `h.md`가 기다린다. 지우고, look 앞에 `mv q.md H.md`, rename으로 저장 | `q.md`가 혼자 지워졌다. 내용은 `H.md`에 있고 보류다 | 지움만 나간다 | `H.md`가 나간다 | (가). 처음에는 (나)로 읽었다 |
| 108170 | `d/H.md`가 보류이고 `d`를 나열할 수 없을 때 `mv q.md d/H.md`, rename으로 저장 | `q.md`가 혼자 지워진다. 내용은 `d/H.md`에 있다 | 같다 | 같다 | (나) ②. 물음도 틀렸다: status는 거기서 보류를 말할 수 없다 |
| 106325 | `D/H.md`가 보류다. `mv q.md D/H.md`, `D`를 읽을 수 없게 하고 look, 다시 연 뒤 rename으로 저장 | 같다. 고치기 전에 거기서 본 look이 없다 | 같다 | 같다 | (나) ②. 물음도 틀렸다: 볼 수 없던 look을 세었다 |
| 108999 | 둘째 이름 `ls3.md`로 이미 나간 내용(①)을 `m/S.md`로 옮기고 `--theirs ls3.md` | 아무것도 잃지 않고 나가지 않는다 | 같다 | `m/S.md`도 나간다 | (라) |
| 80729 | revision의 `d/h.md`를 옮기고 그 이름에 directory를 만든다 | 아무것도 잃지 않는다. status가 말한다 | 같다 | `file.unsafe`로 보인다 | (라) |
| 60935 | Worker가 `M/s.md/x.md`의 지움을 적용하다 멈추고, 사용자가 **파일** `M/s.md`를 만든다 | 잃지 않는다. 그 파일을 치울 때까지 scope가 기다린다 | 같다 | 저절로 이어 간다 | (라). RECOVERY가 말하는 길을 걸음의 끝이 밟지 않았다. 기다림은 W4이고 23차보다 앞이다 |
| 409369 | `d/h.md`가 기다린다. `mv d/h.md D/h.md`, look, `q.md`를 rename으로 저장, look 없이 `mv q.md D/h.md` | `q.md`가 다른 PC에서 혼자 지워진다. 내용은 여기 `D/h.md`에 있고 보류로 보인다 | 같다 | 같다. `D/h.md`는 `path.case_conflict`로 보인다 | (나) ②, 한계 28 (다)의 글 그대로다. 물음도 틀렸다: 아래 |

**409369는 끝으로 정해 둔 걸음 12,000개에서 나왔다.** 제품 code가 끝난 뒤 새 씨 400001–412000을 `3fa99d9`에서 돌렸고, 11,999개가 통과하고 하나가 실패했다. 따로 세 번 되풀이해도 실패했다. 그 다섯 걸음과 이웃 일곱을 세 build에서 손으로 되풀이했다.

| 이웃 | 이 code와 `72c3912` | main |
|---|---|---|
| rename으로 저장, **look**, 옮긴다 | 기다린다 | 지움만 나간다 |
| 제자리에서 저장, 옮긴다 | 기다린다 | 지움만 나간다 |
| 옮긴다, 제자리에서 저장 | 기다린다 | 지움만 나간다 |
| 옮긴다, rename으로 저장(한계 28 (가)) | 지움만 나간다 | 지움만 나간다 |
| Worker가 멈춘 동안 옮긴다(나). 옮기고 고친다(가) | 지움만 나간다 | 지움만 나간다 |
| Worker가 방금 놓은 것을 옮긴다(바) | 지움만 나간다 | 그 순간을 만들지 못했다 |

지움이 나간 줄마다 look을 세었다. **옮긴 뒤의 첫 look은 새 이름의 파일을 보고 지나가며 `q.md`에 대해 아무 말도 하지 않고, 지움은 둘째 look에 나간다.** 그래서 "Worker가 거기서 보기 전에"라는 앞의 글은 정확하지 않다: 보지만 옮긴 파일임을 알 수 없다. ADR-037 한계 28의 표, 결정 38의 기록, BL-318, 시험의 주석을 고쳤다. 소유자의 글은 고치지 않았고 이 다름은 조정 agent가 소유자에게 알린다.

걸음의 물음이 틀린 까닭: 물음은 "지난 look이 제자리의 `q.md`를 보았다"를 기억하는데, 그 뒤 rename으로 저장해 look이 본 그 파일이 없어져도 기억을 지우지 않았다. 고친 것은 아래 "실패를 본 뒤 고친 걸음의 물음" 13이고, 같은 씨와 새 씨를 마지막 commit에서 다시 돌렸다(아래 "마지막 code에서 돌린 것").

(가)는 모두 한 문장이다: 규칙 1의 "기다리는 이름"은 보류 **와 표시** 둘 다이고 **모든 철자**다. look의 물음 둘(무엇이 기다리는 자리로 왔는가, 보류가 끝나는가)이 그 일부만 물었다. 새 규칙도 새 저장 형식도 없다.

**X2를 닫은 방법.** "기다리던 `h.md`가 `H.md`가 되었고 `q.md`는 지웠다"(`TestR21ARemovalWaitsForNoOtherHeldFile`: 지움이 나간다)와 X2는 disk의 끝이 같다. 지난 look의 기억(process 안의 것)이 `h.md`가 어느 파일이었는지 아는 동안은 가를 수 있다.

| `h.md`가 기다리고, 두 look 사이에 | `q.md`의 지움 |
|---|---|
| `mv h.md H.md`, `rm q.md` | 나간다 |
| 같고, `H.md`를 제자리에서 고쳤다 | 나간다 |
| 같고, `H.md`를 rename으로 저장했다 | 한 번 묻는다(한계 29 (다)) |
| Worker가 멈춘 동안 `mv h.md H.md`, `rm q.md` | 한 번 묻는다 |
| `rm h.md`, `mv q.md H.md`, 어느 꼴로든 저장(X2) | `H.md`의 이름을 대며 기다린다 |
| 둘의 내용이 같았다: `mv h.md H.md`, `rm q.md` | 나간다. 그 내용은 여기 `H.md`에 있다 |
| 둘의 내용이 같았다: `rm h.md`, `mv q.md H.md`, 저장했든 아니든 | 기다린다 |
| 둘의 내용이 같았고, Worker가 멈춘 동안 | 한 번 묻는다 |

내용이 같다는 것만으로는 빼지 않는다. 그래서 여기 없고 이름도 대지 않은 내용을 다른 PC가 잃는 줄은 없다. 줄마다 `TestReport23WhatWaitsGetsAnotherCaseItself`에 있다(보류와 표시 둘 다).

### 설계와 다른 것

- `resolve`는 `Resolved.Beside`로 "나가지 않는다"를 말하고 같은 저장에서 보류로 적는다. 설계는 `beside`를 버렸다: `--mine h.md`가 끝났다고 말하고 다음 look이 다시 붙들었다(확인했다).
- `desk.save`: 명령의 답은 disk의 기록이 말한다. 설계에 없었다.
- look이 나열한 directory는 충돌하던 이름에서도 그 안을 놓아 준다.
- 지난 look 뒤에 기다리는 이름의 철자들 가운데 하나로 온 것이 있으면 그 look이 본 지움이 함께 기다린다(`came`). 온 것이 거기서 기다리던 바로 그 파일임을 **알 때**와, 없어진 파일이 다른 이름에 있음을 알 때만 빼고 묻지 않는다. 그런 것을 look이 보기 전의 명령은 거절된다. 값은 ADR-037 한계 29 (다)다: 새 `H.md`를 만든(또는 기다리던 것의 이름을 `H.md`로 바꾸고 rename으로 저장한) 바로 그 사이의 지움은 한 번 묻는다.
- status의 글 "looks like that file"은 "may be that file"이 되었다: 이제 닮지 않은 것도 말한다.
- 설계는 "충돌 중인 이름 위로 옮긴 파일의 지움이 혼자 나간다"도 같은 규칙이 닫는다고 적었다. **닫지 않는다.** 그것은 "승인을 기다리는 것" 20의 남은 것이고, 소유자 결정 36이 한시적으로 받아들이고 (가)를 따로 승인할 것으로 갈랐다. `72c3912`의 동작 그대로다.
- 22차의 걸음(`r28_walk_test.go`)은 새 걸음 곁에 그대로 둔다. 다른 것을 묻는다(장부의 꼴).

### 여느 일은 달라지지 않는다: 두 build를 나란히 돌린 것

결정 38의 조건("일반적인 파일 저장의 기존 사용성 유지", "보류와 무관한 이름 변경 및 폴더 이동의 기존 동작 유지")을 있는 시험만으로 말하지 않으려고, 같은 이력을 `72c3912`와 이 code에서 돌려 look마다 게시한 것, disk, status를 대었다([`twobuilds/`](twobuilds)). 이력은 제자리 저장, rename 저장, 새 파일, 지움, 파일과 directory의 이름 바꾸기(대소문자만 바꾸는 것도), 다른 PC의 revision, 다시 시작이다. 이름 몇 개에 몰아 부딪치게 했다. 둘에 하나는 손대지 않는 이름에서 기다리는 파일이 곁에 있다.

이력 3,000개, 이력마다 일 14가지, `72c3912`와 마지막 code:

- 아무것도 기다린 적이 없는 이력 1,946개: **1,946개가 똑같다.**
- 모두 2,861개가 똑같다. 다른 139개 가운데 61개는 기다리는 이름의 것만 다르다(규칙이 바꾼 것이다). 78개는 기다리는 것과 이름이 상관없는 파일에서도 다르다.
- 그 78개 가운데 75개는 지움을 한 번 묻는 것이다(한계 29 (다)의 값). 둘(씨 819, 1059)은 같은 값이다: `a.md`의 이름을 `A.md`로 바꾸고 rename으로 저장한 것이라, 답할 때까지 `A.md`도 `path.case_conflict`로 기다린다.
- 하나(씨 1580)는 지움이 **더 일찍** 나간다: `d/b.md`를 다른 PC도 만든 `d/A.md`로 옮겼다("승인을 기다리는 것" 20, 소유자 결정 36 ■ 2-2의 한시적 예외. 그것만 있는 이력은 세 build가 같다). `72c3912`에서는 상관없는 새 `D/a.md`가 `path.case_conflict`여서 우연히 기다렸는데, 이제 `D/a.md`는 보류라 그 까닭이 없다. 같은 꼴이 씨 1962에도 있다: 거기서는 `72c3912`가 보류된 `d/A.md`를 `d/a.md`로 잘못 알아 기다렸다.

옮긴 파일의 지움이 혼자 나간 것(내용은 이 PC의 새 이름에 있고, 그 이름은 나가지 않았다)을 이력 모두에서 세었다(`twobuilds/alone.py`): `72c3912` 856번, 이 code 823번. 그 가운데 새 이름이 **보류**인 것은 13번에서 2번이 되었고, 그 둘은 세는 방식의 것이다(씨 609와 517: 사용자가 옛 이름에 다른 파일을 다시 두고 그것도 옮겼다. 손으로 읽었다). 나머지는 모두 새 이름이 `path.case_conflict`이거나 충돌인 것이고, "승인을 기다리는 것" 20의 (1)과 (2)다: main에서부터 있었고 이 변경이 닫지 않는다(BL-301, BL-318). `72c3912`에 없고 이 code에만 있는 것은 없다.

### 시제품의 결과 (마지막 code의 것이 아니다)

설계를 고를 때 시제품으로 돌린 것이다. 뒤의 "마지막 code에서 돌린 것"과 섞지 않는다: configsync 전체, Linux container 6,532 통과, 87 건너뜀, 실패 0. `cmd/worker` 80 통과. 걸음 12,000개(씨 1–12000) 통과. 14–23차의 시험, macOS 2,823 통과, 165 건너뜀, 실패 0. 새 시험의 줄은 `72c3912`에서 106 가운데 68이 실패했다. 걸음은 `72c3912`에서 씨 1–3000 가운데 457개가 실패했다. **시제품에는 위의 "만드는 동안 더 찾은 것"의 첫째 구멍이 그대로 있었다**: 그것을 막는 code(`came`)가 없었다.

### 실패를 본 뒤 고친 걸음의 물음

걸음이 실패했을 때 code가 아니라 물음을 고친 것 모두다. reviewer가 하나씩 따질 수 있게 적는다. 좁힌 물음마다 **바로 곁의 진짜 결함을 아직 찾는지**를 `TestWhatTheWalksLeaveOutHidesNoFaultNextToIt`(`r29_judge_test.go`)가 본다: 장부를 Worker 몰래 고쳐 그 결함을 심으면 걸음이 말해야 하고, 심지 않은 같은 이력에서는 아무 말도 없어야 한다. 처음에 "표시가 있는 이름의 다른 철자는 모두 한계 28"이라고 넓혔던 것은 거두었다: 제품의 결함(씨 80762)을 가렸다.

1. 기다리던 파일이 **완전히 다른 이름**으로 나간 것은 세지 않는다(`aWhollyDifferentName`: 대소문자만 다른 이름, 그 아래, 읽을 수 없는 곳은 들지 않는다). ADR-016 결정 2의 21·22행이고 한계 41이다.
2. 멈춘 적용 뒤의 끝 단계에서, 적용이 되돌리지 못한 directory에 제 이름을 준다(`apply.not_undone`은 사람이 이름을 되돌려야 풀린다). 처음에는 다른 directory에 주었고, 그다음 `d`, `m`, 둘 다로 넓혔다. 적용이 멈춘 사이에 directory의 자리에 **파일**이 섰으면 그것도 치운다(씨 60935). RECOVERY의 "윗 directory가 바뀌어 기다리는 경로"대로이고, `72c3912`에서도 같은 말로 기다린다.
3. `add --all`이 "아직 보이지 않은 것"을 올렸다고 묻지 않는 때: 그 내용의 이름을 사용자가 이미 명령에 적었다.
4. 기다리는 것의 아래에 revision의 파일을 놓은 것은, 기다리는 파일에 아직 제 말이 없을 때만 잘못이다.
5. scope의 파일을 고친 내용(E1!, E2!)은 revision에 그 파일이 있는 동안 기다리는 내용이 아니다.
6. "나가지 않는데 말하지 않는다"는, 마지막 look 뒤에 다른 PC의 revision이 왔으면 묻지 않는다(씨 30920: `--mine h.md` 뒤에 다른 PC가 `H.md`를 지웠고, look은 `h.md`를 보류로 적고 status가 보인다).
7. 옮긴 파일의 지움이 먼저 나간 것은, 옮긴 새 이름에서 다른 PC의 파일과 **충돌할 때** 묻지 않는다(씨 30895). 옮긴 새 이름이 **양쪽이 고친** 파일의 다른 철자여서 `path.case_conflict`일 때도 그렇다(씨 52170: 그런 충돌은 다른 철자로 말하지 않는다). 둘 다 "승인을 기다리는 것" 20의 남은 것이고 소유자 결정 36 ■ 2-2의 한시적 예외다. `72c3912`도 같다.
8. revision이 **바로 그 이름에 바로 그 내용**으로 지니고 있던 파일은 기다리는 내용이 아니다(씨 108999: 한계 41의 둘째 이름으로 이미 나간 내용을 `--theirs`가 되돌려 놓았다).
9. `q.md`를 기다리는 이름으로 옮긴 것과 다른 철자로만 기다리는 이름으로 옮긴 것을 가를 때, 장부가 보류라고 적은 이름은 앞의 것이다. 볼 수 없는 directory에 있어 status가 `file.unsafe`라고만 하는 이름도 그렇다(씨 108170: 한계 28 (가)이고 결정 38의 ②다). (한때 "다른 철자이고 거기 있던 파일이 그 사이 없어졌으면 그것도 앞의 것"이라고도 좁혔다. 거두었다: 위의 X2다.)
10. 옮긴 `q.md`를 "look이 거기서 보았다"고 치는 것은, 그 look이 그 directory를 볼 수 있었을 때만이다(씨 106325: 옮긴 뒤 look 앞에 directory를 읽을 수 없게 했고, 연 뒤에는 내용이 바뀌어 있었다. 어느 look도 보지 못했으니 한계 28 (가)다).
11. "보류인데 revision의 파일이 제자리에 있다"는 그 이름에 **파일**이 있을 때의 물음이다(씨 80729: revision의 파일을 옮기고 그 이름에 directory를 만들었다. 보류는 그 directory의 것이다).
12. (엄하게) 표시된 이름 위로 옮긴 것은 revision의 파일의 고침이 아니다. 지난 look에 비어 있던 표시된 이름으로 옮긴 것은 다른 철자로 옮긴 것처럼 묻는다.
13. 옮긴 `q.md`가 "look이 본 파일"인 것은 그 뒤 **rename으로 저장하지 않았을 때**다. rename으로 저장했으면 새 파일을 look이 제자리에서 볼 때까지 묻지 않는다(씨 409369: 한계 28 (다)). (엄하게) 옮긴 뒤 **제자리에서** 저장한 것은 전에는 물음을 거두었는데 이제 거두지 않는다: look이 본 그 파일이고 Worker가 안다. 이웃의 결함은 `TestTheWalksAskOfAFileThatALookHasSeen`이 본다: 저장과 옮기기의 순서 여섯을 그대로, 그리고 Worker가 본 것을 잊게 하고(장부는 그대로 두고 걸음 몰래 다시 시작한다) 돌린다. look이 본 파일인 넷에서 걸음이 `removed: q.md went`라고 말해야 하고, 나머지 둘에서는 말이 없어야 한다. 고치기 전의 물음은 이 시험의 열두 줄 가운데 다섯에서 틀린다: 앞의 둘은 두 꼴 다, "옮기고 제자리에서 저장"은 심은 결함을 찾지 못한다. 그렇게 새로 묻지 않게 된 걸음은 씨 400001–412000에서 4개다(걸음이 스스로 센다: `COUNT not asked: a file saved by a rename, and moved before a look`): 401542, 402748, 403526, 409369. 그 가운데 고치기 전에 실패한 것은 409369 하나다. 나머지는 고치기 전의 물음으로도 통과했다. 새 씨 500001–512000에서는 2개다.
14. 그 앞의 것(걸음을 만들면서): 장부의 자리, 첫 look 앞에는 장부가 없다, 끝 단계가 지운 파일, "잃었다"는 look마다 똑같은 내용으로 묻는다, 사용자가 다시 채운 `q.md`는 고침이다, 아무도 볼 수 없는 곳으로 옮긴 `q.md`는 지운 것과 같다, "여기 없다"는 다른 철자도 받는다, 보이지 않은 것이 든 directory의 `add --all`.

### 기대를 바꾼 있던 시험 아홉

"문장"은 ADR-037 23차의 규칙 다섯이다.

| file | 전의 기대 | 지금 | 문장 |
|---|---|---|---|
| `held_place_test.go` (`TestAHeldFileThatWasAwayWhileAnotherCaseOfItWasThere`) | 자리를 비운 사이 이 PC에서 `W.md`를 만들었으면 돌아온 `w.md`가 나가고 `W.md`가 보류된다 | 둘 다 기다리고 아무것도 나가지 않는다 | 2 |
| `r15_seen_test.go` (`TestR15WhatStandsAtANameTheRecordKnows`) | 충돌하던 `w.md`에 선 directory 안의 파일이 look 앞에 나간다(`file.unsafe`). 표시된 이름의 다른 철자에는 말이 없다 | 안의 것이 제 말을 받고 기다린다(`path.case_conflict`). 다른 철자의 것도 보류다 | 1, 2 |
| `r21_said_test.go` (`TestR21AddOfADirectorySaysThatItIsOne`) | 읽을 수 없는 `d`를 `add --all`이 더한다 | 읽을 수 있을 때까지 거절하고, 그 뒤 `add d`가 안의 파일을 하나씩 말한다(R23-M2, R23-L2) | 4 |
| `r21_words_test.go` (`TestR21AHeldNameInAnotherCase`, `…ThatIsFilledInTheLookOfItsRename`) | 전의 철자만 보류다. revision의 파일이 그 곁에 놓인다 | 두 철자 다 보류다. 놓지 않는다 | 2, 3 |
| `r26_release_test.go` (`TestR26WhoWaitsIsAskedOfEveryName`) | 규칙을 따로 적은 것에 "기다리는 그 파일이 아닌 다른 파일"의 예외가 있다 | 예외가 없다: 다른 이름의 말로도 기다린다 | 2 |
| `r27_pairs_test.go` | 명령은 이름한 것의 말만 바꾼다 | 그 철자들의 나머지에 보류가 **생길** 수 있다. 끝나는 것은 없다 | 4 |
| `r27_report20_test.go` (`TestR27WhatIsHeldIsHeldByTheNameItHas`) | revision의 `h.md`가 기다리는 `H.md` 곁에 놓인다 | 놓이지 않고 `file.unsafe`로 나온다 | 3 |
| `report21_test.go` (`TestReport21WhatIsHeldWaitsByItsNameNow`) | 첫 look 뒤에 놓으므로 그 놓기에서도 멈춰 본다(세 걸음) | 놓지 않으므로 그 걸음이 없다. 어느 줄에서도 채우지 않는지 본다 | 3 |
| `report22_test.go` | 기다리는 `h.md` 곁의 새 `H.md`가 나간다. revision의 파일이 곁에 놓인다. `tree.distinct`와 `ledger.elsewhere`의 시험 둘 | 둘 다 기다리고, 한 명령에 둘을 적으면 함께 놓인다. 놓지 않는다. 그 함수가 없어져 시험 둘을 뺐다 | 2, 3, 5 |

### 한 번 실패했던 `TestR6S7A…`

붐비는 run 하나에서 `refused = nil`로 실패했고, 열두 번 되풀이로는 나오지 않았다. **까닭을 찾았고, 시험의 것이다.** 이 시험은 `git`을 대신하는 script를 써 놓고 바로 실행한다. 같은 process의 다른 시험이 그 순간에 fork하면 자식이 쓰려고 연 그 파일을 exec할 때까지 쥐고 있고, Linux는 그런 파일의 실행을 `text file busy`(ETXTBSY)로 거절한다. 적용은 `git.failed`로 실패하고 다음 look이 다시 한다: 제품의 답은 맞고, 시험이 기다린 답(거절)은 그 look에 없다.

- 이 시험만 붐비게 돌린 run: 고치기 전 1,160 가운데 2가 실패했고, 까닭을 찍은 run에서 `text file busy`가 21줄이었다.
- 같은 꼴만 떼어 낸 program(script를 쓰고 실행하기를 12,000번, 곁에서 fork): `ForkLock` 없이 1,458번과 1,460번, 있으면 두 번 다 0번.
- 고침: script를 쓰는 동안 `syscall.ForkLock`을 쥔다(`helpers_test.go`의 `writeProgram`. 이 package에서 그렇게 쓰는 시험 넷이 쓴다. `8e11090`의 commit 글은 "다섯 곳"이라고 잘못 적었다). 고친 뒤 붐비는 run 여덟: 9,280 통과, 실패 0.
- 같은 꼴이 다른 package의 시험에도 있다(`internal/gitexec/version_test.go`, `internal/configrepo`의 scan·hardening·restore·seventh_review 시험, `internal/backup`, `cmd/controlplane/main_test.go`). 이 PR의 범위가 아니라 고치지 않았다.

### 깨 본 것

바꾼 자리마다 code를 하나씩 틀리게 한 것 94개를 `0d760ff`에서 돌렸다(Linux, 걸음 150개와 함께). **71개만 이름 있는 시험에 잡혔다.** 4개는 compile되지 않아 고쳐 다시 돌렸고 잡혔다. 19개는 살아남았다. 그 19개를 하나씩 보았다.

- 둘(`goes-over-alias`, `alias-never`)은 대소문자를 가르지 않는 volume에서만 뜻이 있다. macOS에서 돌리면 잡힌다.
- 하나(`add-once`)는 틀리게 한 방법이 잘못이어서 code와 같은 일을 했다. 고쳐 다시 돌렸다.
- 하나(`waits-by-its-own-word`)는 남는다. 그 자리의 물음은 look이 있는 것마다 제 말을 적은 뒤라 "다른 이름의 말로 기다리는가"까지 물을 것이 없다. 하나 다른 것은 revision의 파일을 놓지 않은 빈 이름인데, 거기에는 견줄 파일이 없어 아무 답도 바꾸지 않는다. 잡는 시험을 만들 수 없고, code를 고치지도 않았다.
- 나머지 열다섯과 고친 `add-once`에는 시험이 없었다. `3fa99d9`가 더했다(`report23_rest_test.go`, `TestReport23MineBelowAMarkThatWasListed`). **그 가운데 하나는 결정 38의 조건을 본다던 시험의 빈틈이었다**(`save-never-fails`): 저장이 말없이 실패해도 `TestDecision38ACommandThatFailsChangesNoHold`가 통과했다. 이제 "했다고 말한 명령은 정말 했다"도 묻는다. 제품은 어느 것에서도 고칠 것이 없었다.

<details><summary>변이마다 실패한 시험</summary>

| 변이 | 실패한 시험 |
|---|---|
| `speaks-every-conflict` | `TestTheLimitsOfDecision38AsTheyAre` |
| `speaks-not-new-here` | `TestReport23MineOfANameWhoseFileWaitsByAnother`, `TestTheLimitsOfDecision38AsTheyAre` |
| `speaks-not-removed` | `TestReport23AMoveToAnotherCaseOfWhatWaits`, `TestReport23ARemovalBesideWhatWaitsIsARemoval`, `TestReport23WhatAnActCosts`, `TestTheLimitsOfDecision38AsTheyAre` |
| `speaks-no-mark` | `TestReport23AMoveToAnotherCaseOfWhatWaits`, `TestReport23MineOfADirectory`, `TestReport23ResolveBesideWhatWaits`, `TestTheLimitsOfDecision38AsTheyAre` |
| `listed-never` | `TestReport23`, `TestReport23WhatAnActCosts` |
| `listed-of-a-mark` | `TestReport23MineBelowAMarkThatWasListed` (뒤에 더한 시험) |
| `listed-always` | `TestReport23ARemovalInTheLookThatListsADirectoryAgain`, `TestReport23WhatAnActCosts` |
| `listed-in-every-case` | `TestReport23`, `TestReport23WhatAnActCosts` |
| `over-this-case-only` | `TestReport23`, `TestReport23AMoveToAnotherCaseOfWhatWaits`, `TestReport23ARemovalInTheLookThatListsADirectoryAgain`, `TestReport23BesideWhatWaits`, `TestReport23MineOfANameWhoseFileWaitsByAnother`, `TestReport23OneOfTwoNamesAlone`, `TestReport23ResolveBesideWhatWaits`, `TestReport23WhatAnActCosts`, `TestReport23WhatWaitsGetsAnotherCaseItself`, `TestTheLimitsOfDecision38AsTheyAre`, `TestWhatTheWalksLeaveOutHidesNoFaultNextToIt` |
| `over-not-below` | `TestReport23AMoveToAnotherCaseOfWhatWaits`, `TestReport23ARemovalInTheLookThatListsADirectoryAgain`, `TestReport23MineOfADirectory`, `TestReport23WhatAnActCosts` |
| `holding-own-word-only` | `TestReport23AMoveToAnotherCaseOfWhatWaits`, `TestReport23WhatAnActCosts` |
| `holding-what-is-in-place-too` | `TestR21NoStopLeavesAHeadWithoutItsLog`, `TestR22AStopWhileTheNameIsKept`, `TestR26WhoWaitsIsAskedOfEveryName` |
| `holding-not-below-a-mark` | `TestR21NoStopLeavesAHeadWithoutItsLog`, `TestR22AStopWhileTheNameIsKept`, `TestR26WhoWaitsIsAskedOfEveryName` |
| `goes-over-no-file` | `TestDecision38ACommandEndsNoOtherHold`, `TestReport23`, `TestReport23AFreedNumberIsNoFileThatWaited`, `TestReport23AMoveToAnotherCaseOfWhatWaits`, `TestReport23ARemovalBesideWhatWaitsIsARemoval`, `TestReport23ARemovalInTheLookThatListsADirectoryAgain`, `TestReport23ARenameInTheLookOfANewTwin`, `TestReport23BesideWhatWaits`, `TestReport23MineOfADirectory`, `TestReport23MineOfANameWhoseFileWaitsByAnother`, `TestReport23OneOfTwoNamesAlone`, `TestReport23ResolveBesideWhatWaits`, `TestReport23WhatAnActCosts`, `TestReport23WhatWaitsGetsAnotherCaseItself`, `TestReport23WhatWaitsInOneOfThreeCases`, `TestTheLimitsOfDecision38AsTheyAre`, `TestWhatTheWalksLeaveOutHidesNoFaultNextToIt` |
| `goes-over-in-place-too` | `TestWalkOfNamesInEveryCase` |
| `goes-over-no-directory` | `TestR15WhatIsHeldIsHeldInAnyCase`, `TestR21AnUnlistedDirectoryIsHeldThroughRevisions`, `TestReport22BelowAHeldDirectory` |
| `goes-over-a-directory-beside` | `TestReport23MineOfADirectory` |
| `goes-over-alias` | macOS에서 `TestR15WhatStandsAtANameTheRecordKnows` |
| `goes-over-below-a-mark` | `TestReport23MineOfADirectory` |
| `settled-leaves-the-why` | `TestR22AStopWhileTheNameIsKept`, `TestReport22SettledIsAllOfIt` |
| `found-a-directory-is-its-file` | `TestReport23MineOfAConflictWhereADirectoryIs` (뒤에 더한 시험) |
| `survey-gives-no-word` | `TestReport23AFreedNumberIsNoFileThatWaited`, `TestReport23ARemovalInTheLookThatListsADirectoryAgain`, `TestReport23MineOfADirectory`, `TestReport23MineOfANameWhoseFileWaitsByAnother`, `TestReport23OneOfTwoNamesAlone`, `TestReport23WhatAnActCosts`, `TestReport23WhatWaitsGetsAnotherCaseItself`, `TestTheLimitsOfDecision38AsTheyAre` |
| `survey-not-shut` | `TestR21NoStopLeavesAHeadWithoutItsLog`, `TestR22AStopWhileTheNameIsKept`, `TestR25AStopWhileAMovedVersionIsTakenBack`, `TestReport22ARenameOntoTheFilledName`, `TestReport22HiddenAndFilled` |
| `came-never` | `TestReport23AFreedNumberIsNoFileThatWaited`, `TestReport23AMoveToAnotherCaseOfWhatWaits`, `TestReport23ARenameInTheLookOfANewTwin`, `TestReport23WhatWaitsGetsAnotherCaseItself`, `TestTheLimitsOfDecision38AsTheyAre`, `TestWhatTheWalksLeaveOutHidesNoFaultNextToIt` |
| `came-not-at-a-marked-name` | `TestReport23AMoveToAnotherCaseOfWhatWaits`, `TestWhatTheWalksLeaveOutHidesNoFaultNextToIt` |
| `came-at-any-marked-name` | `TestReport23ARemovalBesideWhatWaitsIsARemoval`, `TestWhatTheWalksLeaveOutHidesNoFaultNextToIt` |
| `came-at-every-look` | `TestReport23AMoveToAnotherCaseOfWhatWaits`, `TestReport23ARemovalBesideWhatWaitsIsARemoval`, `TestReport23WhatWaitsInOneOfThreeCases`, `TestWhatTheWalksLeaveOutHidesNoFaultNextToIt` |
| `came-of-a-mark-at-every-look` | `TestReport23ARemovalBesideWhatWaitsIsARemoval` |
| `came-not-what-cannot-be-read` | `TestReport23AMoveToAnotherCaseOfWhatWaits` |
| `came-beside-nothing` | `TestReport23ARemovalInTheLookThatListsADirectoryAgain` |
| `came-from-below` | `TestReport23ARemovalInTheLookThatListsADirectoryAgain` |
| `came-not-by-a-directory-in-another-case` | `TestReport23AMoveToAnotherCaseOfWhatWaits` |
| `came-by-one-other-name-only` | `TestReport23WhatWaitsInOneOfThreeCases` |
| `came-though-it-may-have-been-renamed` | `TestReport23AFreedNumberIsNoFileThatWaited`, `TestReport23AMoveToAnotherCaseOfWhatWaits`, `TestReport23WhatWaitsGetsAnotherCaseItself`, `TestTheLimitsOfDecision38AsTheyAre` |
| `came-though-it-is-known` | `TestReport23WhatWaitsGetsAnotherCaseItself`, `TestReport23WhatWaitsInOneOfThreeCases` |
| `came-for-a-file-known-elsewhere` | `TestReport23ARenameInTheLookOfANewTwin`, `TestReport23WhatWaitsGetsAnotherCaseItself` |
| `came-not-for-a-file-of-two-names` | `TestReport23WhatWaitsGetsAnotherCaseItself` |
| `known-by-the-number` | `TestReport23AFreedNumberIsNoFileThatWaited`, `TestReport23AMoveToAnotherCaseOfWhatWaits`, `TestReport23WhatWaitsGetsAnotherCaseItself` |
| `known-unwritten-only` | `TestReport23WhatWaitsGetsAnotherCaseItself` |
| `known-though-made-later` | `TestReport23AFreedNumberIsNoFileThatWaited`, `TestReport23AMoveToAnotherCaseOfWhatWaits`, `TestReport23WhatWaitsGetsAnotherCaseItself` |
| `made-asked-at-every-question` | `TestReport23WhenAFileWasMadeIsAskedOnce` |
| `came-after-the-holds-ended` | `TestReport23AFreedNumberIsNoFileThatWaited`, `TestReport23AMoveToAnotherCaseOfWhatWaits`, `TestReport23WhatWaitsBesideAMarkKeepsItsWord`, `TestReport23WhatWaitsGetsAnotherCaseItself`, `TestReport23WhatWaitsInOneOfThreeCases`, `TestTheLimitsOfDecision38AsTheyAre` |
| `conflict-is-where-a-file-went` | `TestTheLimitsOfDecision38AsTheyAre` |
| `conflict-held-is-not-where-a-file-went` | `TestTheLimitsOfDecision38AsTheyAre` |
| `hold-ends-below-a-mark` | `TestReport23WhatWaitsBesideAMarkKeepsItsWord` |
| `reason-not-below-a-mark` | `TestReport23AMoveToAnotherCaseOfWhatWaits`, `TestReport23ARemovalBesideWhatWaitsIsARemoval`, `TestReport23WhatWaitsGetsAnotherCaseItself` |
| `reason-of-a-marked-name-too` | `TestReport23WhatIsMovedOntoANameThatIsMarkedAndHeld` |
| `hold-keeps-the-reason` | `TestReport23AMoveToAnotherCaseOfWhatWaits` |
| `hold-again-clears-the-reason` | `TestReport23AHoldAndTheReasonOfTheLook` (뒤에 더한 시험) |
| `stray-keeps-the-reason` | `TestReport23AMoveToAnotherCaseOfWhatWaits` |
| `carry-shares-the-reasons` | `TestReport23AHoldAndTheReasonOfTheLook` (뒤에 더한 시험) |
| `missing-beside-what-waits` | `TestReport23`, `TestReport23AMoveToAnotherCaseOfWhatWaits`, `TestReport23WhatACommandNames`, `TestReport23WhatAnActCosts` |
| `waits-by-its-own-word` | 없다. 결과가 달라지지 않는다(위) |
| `conflict-directory-unlisted` | `TestReport23WhatAnActCosts` |
| `last-of-what-speaks` | `TestReport23MineOfANameWhoseFileWaitsByAnother` |
| `last-for-ever` | `TestR21NoStopLeavesAHeadWithoutItsLog`, `TestR21WhereAFileWasSeenIsForgottenWithIt`, `TestR22AStopWhileTheNameIsKept`, `TestR25AStopWhileAMovedVersionIsTakenBack` |
| `plan-puts-beside` | `TestReport23`, `TestReport23AMoveToAnotherCaseOfWhatWaits`, `TestReport23WhatAnActCosts` |
| `plan-not-what-was-never-put` | `TestReport23` |
| `plan-though-in-place` | `TestReport23AConflictOfTwoNewFilesHasTheOtherSideOfItsRevision` (뒤에 더한 시험) |
| `who-by-its-own-word` | `TestR21NoStopLeavesAHeadWithoutItsLog`, `TestR22AStopWhileTheNameIsKept`, `TestR25NothingGoesOutOfADirectoryThatWaitsByItsName`, `TestR26ReportALinkToWhatWaitsBelowAMark`, `TestR26WhoWaitsIsAskedOfEveryName`, `TestR27ReportWhatWaitsHasANameTheRecordDoesNot` |
| `who-asks-no-name-of-the-record` | `TestR21NoStopLeavesAHeadWithoutItsLog`, `TestR22AStopWhileTheNameIsKept`, `TestR25NothingOfAFileGoesOutWhileAnotherNameOfItWaits`, `TestR26ReportALinkOnTheWayToWhatWaits`, `TestR26ReportWhatWaitsBelowAMarkHidesNoMove`, `TestR26WhoWaitsIsAskedOfEveryName` |
| `alias-never` | macOS에서 `TestR15WhatStandsAtANameTheRecordKnows` |
| `memory-not-given-back` | `TestReport23ALinkAndALookThatFails` (뒤에 더한 시험) |
| `memory-of-another-directory` | `TestReport23AnotherDirectoryIsAnotherMemory` |
| `memory-of-before-in-another-directory` | `TestReport23AnotherDirectoryIsAnotherMemoryAfterItsSurvey` (뒤에 더한 시험) |
| `conflict-blocked-not-held` | `TestReport23`, `TestReport23AMoveToAnotherCaseOfWhatWaits` |
| `conflict-of-two-changes-held` | `TestR15AConflictIsNotOverWhileItsFileIsNotSeen`, `TestR21AnUnreadConflictHasTheOtherSideOfNow`, `TestR22ARevisionIsRecordedWithTheOtherSideOfItsConflicts` |
| `lets-no-word-to-the-rest` | `TestDecision38ACommandEndsNoOtherHold`, `TestReport23AMoveToAnotherCaseOfWhatWaits`, `TestReport23AddOfDirectoriesThatCanBeListedAgain`, `TestReport23MineOfAConflictWhereADirectoryIs` |
| `lets-though-shut` | `TestReport23`, `TestReport23WhatAnActCosts` |
| `lets-shut-above-only` | `TestReport23`, `TestReport23WhatAnActCosts` |
| `lets-shut-root` | `TestReport22AddOfWhatIsElsewhere` |
| `lets-beside` | `TestReport23ResolveBesideWhatWaits`, `TestReport23WhatAnActCosts` |
| `lets-beside-in-place` | `TestReport23ResolveBesideWhatWaits` |
| `lets-before-a-look` | `TestReport23AMoveToAnotherCaseOfWhatWaits` |
| `lets-before-a-look-below-too` | `TestReport23AddOfDirectoriesThatCanBeListedAgain`, `TestReport23MineOfAConflictWhereADirectoryIs` (뒤에 더한 시험) |
| `lets-unshown` | `TestReport23AddOfDirectoriesThatCanBeListedAgain` (뒤에 더한 시험) |
| `lets-says-all-that-waits` | `TestReport23MineOfADirectory`, `TestReport23MineOfANameWhoseFileWaitsByAnother`, `TestReport23ResolveBesideWhatWaits`, `TestReport23WhatWaitsBesideAMarkKeepsItsWord` |
| `add-only-the-record` | `TestReport23WhatACommandNames` (뒤에 더한 시험) |
| `add-directory-only-the-record` | `TestReport23AddADirectoryWithLinks` |
| `add-directory-in-place-too` | `TestReport23AddOfDirectoriesThatCanBeListedAgain` (뒤에 더한 시험) |
| `add-though-a-file` | `TestR22AddOfAFileAddsNothingOfTheDirectoryThatWasThere` |
| `add-unplaced` | `TestR21NoStopLeavesAHeadWithoutItsLog`, `TestReport22WhatIsHeldAndThereIsInConflict` |
| `add-once` | `TestReport23AddOfDirectoriesThatCanBeListedAgain` |
| `resolve-though-unseen` | `TestReport23`, `TestReport23AMoveToAnotherCaseOfWhatWaits` |
| `resolve-says-nothing-of-beside` | `TestReport23ResolveBesideWhatWaits` |
| `resolve-beside-though-gone` | `TestReport23WhatACommandNames` (뒤에 더한 시험) |
| `resolve-beside-not-held` | `TestReport23ResolveBesideWhatWaits` |
| `resolve-beside-is-its-own` | `TestReport23ResolveBesideWhatWaits` |
| `resolve-ends-this-name-only` | `TestReport23MineOfAConflictWhereADirectoryIs` (뒤에 더한 시험) |
| `resolve-theirs-of-what-is-held` | `TestReport23WhatACommandNames` (뒤에 더한 시험) |
| `save-by-the-error` | `TestDecision38ACommandThatFailsChangesNoHold` |
| `save-never-fails` | `TestDecision38ACommandThatFailsChangesNoHold` (뒤에 더한 시험) |
| `release-by-the-error` | `TestDecision38ACommandThatFailsChangesNoHold` |
| `theirs-by-the-error` | `TestDecision38ACommandThatFailsChangesNoHold` |

</details>

### 앞 build로 돌아가기

저장 형식은 바뀌지 않았다(장부 version 3, journal version 5). 필요한 확인은 넷이고 마지막 code로 돌렸다([`xbuild/`](xbuild)). macOS는 이 Mac에서, Linux는 container에서다.

| 절 | 무엇 | 결과 |
|---|---|---|
| K | 이 build로 모두 풀기, 옆으로 옮기기, main(`603b33a`)의 build가 처음부터 받아 일하기, 다시 이 build로 | macOS 84, Linux 84 실행 모두 통과. 기대와 다른 것 0 |
| L | 이 branch의 그 앞 build(`72c3912`)와 이 build가 두 방향으로 이어받는다: 쉬는 PC와 적용의 일곱 걸음에서 멈춘 PC | macOS 66, Linux 66 실행 모두 통과. 기대와 다른 것 0. 앞 build가 적은 보류는 이 build에서도 보류이고 거꾸로도 그렇다. 보류된 것은 어느 방향에서도 나가지 않고, 여느 고침은 나간다 |
| A | main의 장부를 이 build가 이어받는다 | 통과. main이 이어 간 것과 파일과 head가 같다 |
| D | 풀지 않고 main으로 되돌린다 | main이 거절하고 아무것도 바꾸지 않는다. 이 build로 돌아오면 이어 간다. 장부를 버리고 main을 띄우면 `.aeos-tmp`에 둔 사용자의 파일을 잃는 것은 전과 같다(RECOVERY가 하지 말라고 적은 길이다) |

절 L의 분석(`analyse_l.py`)은 앞의 commit에서 틀렸다: 게시된 내용을 commit의 이름만 있는 목록에서 찾아, "여느 고침이 나간다"는 언제나 실패했고 **"보류된 것이 나가지 않았다"는 언제나 통과했다**. 게시된 head의 blob으로 견주게 고쳤고, 글을 일부러 바꾸면 두 물음이 실제로 실패하는 것을 보았다. 쌍둥이를 Worker가 멈춘 동안 만들므로 앞 build도 둘 다 보류한다: 그 기대도 고쳤다.

### 값

`TestReport23WhatAnActCosts`가 하는 일마다 두 volume에서 나가는지, 기다리는지, 거절하는지를 본다(표는 ADR-037). `TestDecision38WhatWaitsCostsAnOrdinarySaveNothing`: look을 1초마다 할 때 제자리 저장, rename 저장, 새 파일, 이름 바꾸기는 열네 번째 look에, 지움은 네 번째에 나가고, 곁에 많은 것이 기다려도 같다(12초 규칙과 30초 목표는 그대로다). 걸음은 값을 세기도 한다. 걸음 12,000개(씨 400001–412000. 여느 일보다 부딪침이 훨씬 많다)에서 다른 PC의 파일이 놓이지 않은 것이 22,581번(걸음 10,292개), 새 파일이 기다린 것이 6,045번(걸음 4,743개)이다. 씨 300001–303000만 견주면 앞의 것은 `72c3912`에서 2,571번(걸음 1,788개), 이 code에서 5,760번(걸음 2,571개)이고, 뒤의 것은 1,021번(걸음 837개)과 1,477번(걸음 1,170개)이다: **더 많이 기다린다.** 여느 일의 이력에서 어떤지는 위의 "두 build를 나란히 돌린 것"이다. 보류가 6,000개일 때의 `add --all`은 시제품에서 44초에서 0.1–0.2초가 되었다.

**CI의 시간.** 새 시험은 CI의 "macos arm64 (configsync)" job에 든다(이름이 `TestR[0-9]`로 시작하지 않는다). 그 job의 선택(`-skip`)을 이 Mac에서 processor 셋으로 `72c3912`와 `cde06fe`를 번갈아 두 번씩 돌렸다: 308초와 288초, 363초와 355초다. CPU 시간으로도 약 1.2배다. 그 job은 `72c3912`에서 307초였으므로 370–380초쯤으로 본다(Go의 한도는 600초). CI에서 잰 것은 아니다. 이 네 번에서 `TestTheStoreTakesWhatAWorkerSends` 하나가 두 build 모두에서 실패했다: 시간을 재려고 시험 binary를 직접 돌려, `gitleaks`가 이 Mac의 도구 관리자의 대리 실행 파일로 잡혔고 그것이 끝나지 못했다. 진짜 `gitleaks`를 앞에 두면 같은 binary가 통과하고(5.8초), 위의 전체 run에서도 통과했다.

### 앞의 기록을 고친 것

22차의 표에 "macOS에서 조합 전부를 넣은 `5f6dee0`의 run"은 돌고 있다고 적었다. **그 run은 끝나지 않았다**: 총괄 agent가 14:24에 멈추었다(2시간 44분. 그때까지 통과 14,279줄, 실패 0). 통과로 세지 않는다. 마지막 code에서 다시 돌린다.

`context/BACKLOG.yaml`의 BL-306에 채우지 않은 자리표시가 하나 있었다(L23-1). 채웠고, `context`와 `docs`의 글에서 같은 꼴을 찾아 더 없음을 보았다.

### 하지 않은 것, 남은 것

- 두 Mac의 측정(R9-M4, 결정 38 ■ 5의 "두 Mac 최종 동기화 실측"). **이 code로 재야 한다.**
- 받아들여지지 않은 채 남은 것: ADR-037 한계 28 (라)·(마), 한계 39의 셋, 한계 41의 비슷한 셋. backlog BL-318과 BL-296.
- 대소문자를 가르는 volume의 줄과 걸음은 이 Mac에서 돌지 않는다. Linux에서만 보았다. 대소문자를 가르는 macOS volume, Windows, FreeBSD에서는 돌리지 않았다(Windows는 `go vet`뿐이다).
- `make check`와 통합 시험(CI가 한다).

### 마지막 code에서 돌린 것

세 commit에서 돌렸고 **제품 code는 셋이 같다**(`git diff 0d760ff cde06fe`는 시험 file뿐이다). `3fa99d9`는 변이가 찾은 빈틈의 시험을 더한 것이라 전체를 거기서 다시 돌렸다. `cde06fe`(와 `dcd822e`)는 걸음의 물음과 그 시험, 주석을 고친 것이라 Linux의 전체와 걸음을 다시 돌렸다. 언제나 `git archive`로 꺼낸 tree에서다. 그 뒤의 commit은 글과 증거의 script뿐이다. 이 Mac에는 그동안 다른 일의 부하가 컸다(load 14–115).

| 무엇 | 어디 | `cde06fe` | `3fa99d9` | `0d760ff` |
|---|---|---|---|---|
| configsync 전체 | Linux container(arm64, root 아님) | 7,859 통과, 실패 0, 222 건너뜀(맨 위 시험 819, 0, 5) | 7,846, 0, 222(818, 0, 5) | 7,832, 0, 223(810, 0, 5) |
| `cmd/worker` 전체 | 같은 곳 | | 80 통과, 실패 0 | 80 통과, 실패 0 |
| 걸음 12,000개, 씨 300001–312000 | 같은 곳 | | | 모두 통과 |
| **걸음 12,000개, 씨 400001–412000** | 같은 곳 | 모두 통과 | **11,999 통과, 하나 실패(409369)**. 위의 "늦게 실패한 걸음" | |
| **걸음 12,000개, 새 씨 500001–512000** | 같은 곳 | 모두 통과 | | |
| 걸음 12,000개, 씨 600001–612000. 옮긴 `q.md`의 저장 절반을 제자리 저장으로 바꾼 사본(commit의 것이 아니다) | 같은 곳 | 모두 통과 | | |
| configsync 전체 | macOS(대소문자를 가르지 않는 APFS) | 돌리지 않았다: 다른 것은 걸음(macOS에서는 건너뛴다)과 그 물음의 시험뿐이다 | 6,817 통과, 실패 0, 243 건너뜀(797, 0, 25) | 6,808, 0, 242(790, 0, 24) |
| `cmd/worker`, `internal/worker` | macOS | | 275 통과, 실패 0 | 275 통과, 실패 0 |
| `-race`, 새것이거나 고친 시험만(전체가 아니다) | macOS | | 2,036 통과, 실패 0, 166 건너뜀. data race 0 | 2,028 통과, 실패 0, 165 건너뜀(두 번에 나눠). data race 0 |
| `go vet` darwin, linux, windows, freebsd. `gofmt` | macOS | 통과(`gofmt`는 commit 앞의 worktree에서) | 통과 | 통과 |
| 늦게 실패한 걸음의 이력을 세 build에서 다시 | Linux container | | 409369와 이웃 | 나머지. 위의 표와 같다 |
| 두 build의 여느 이력 3,000개 | Linux container | | | 위에 적었다 |
| 변이 94개 | Linux container, 둘은 macOS | | 살아남은 것과 compile되지 않은 것 | 모두 |
| 앞 build로 돌아가기 K, L, A, D | macOS와 Linux(A, D는 macOS) | | | 위에 적었다 |

글까지 넣은 tree에서: `make docs-check` 통과(66), `registry_rules_check.py`와 `conservation_check.py` 0으로 끝남, `git diff --check 72c3912e` 지적 없음, `gitleaks`로 `72c3912` 뒤의 commit 모두를 보아 찾은 것 0.

앞의 중간 code에서 `TestR9TheCommandsOfAProposalDoNotGrowWithItsFiles`, `TestR9TheFilesOfAProposalAreNamedByGitOrNotAtAll`, `TestR9AProposalHoldsOnlyWhatItsLookRead`가 container에서 실패한 적이 있다. 까닭은 환경이다: worktree를 그대로 mount하면 그 `.git` file이 container에 없는 경로를 가리켜 `git hash-object`가 128로 끝난다. `git archive`로 꺼낸 tree에서는 셋 다 통과한다(위의 전체 run에 들어 있다).

조합을 모두 넣은 run(`AEOS_PAIRS=all`)은 `cde06fe`에서 Linux와 macOS로 마지막에 시작한다. 끝난 결과는 PR에 적는다: 여기에 통과로 적지 않는다.

## 리뷰 22차 (`3a0dbbf`, 2026-12-29)

구현한 agent의 자체 검증이고 **독립 리뷰가 아니다**. 이 수정(`efc2469`와 `5f6dee0`)을 본 reviewer는 아직 없고, 여기서 닫은 finding도 없다.

| reviewer | 판정 | 무엇 |
|---|---|---|
| Antigravity CLI | `3a0dbbf`에 **FAIL** | 새 지적 R22-H1(high), R22-M1과 R22-M2(medium), R22-L1과 R22-L2(low). 열린 채인 것: R12-M1 (b), R17-M2, R9-M4 |
| Claude(새 문맥) | 새 지적 없음 | 닫은 것: M21-1, L21-1. 열린 채인 것: R9-M4 |

심각도는 그 보고의 것이고 고치지 않았다. 그 commit의 CI는 통과했다(run 52384488765. macOS에서 이 package의 두 `go test`는 327초와 359초).

### 적힌 순서를 먼저 재현했다

시험은 `report22_test.go`에 있다. 고치기 전에 만들어 `3a0dbbf`에서 돌렸다. 아래의 수는 실패한 줄이고, 마지막 시험 file(`5f6dee0`)을 `3a0dbbf`의 사본에 넣어 Linux container(arm64, root 아님, 대소문자를 가른다)에서 다시 돌린 것이다. "나갔다"는 묻지 않은 내용이 게시되었거나 지움이 나간 줄이고, 나머지는 장부, status, 명령의 답만 다른 줄이다.

| 지적 | 순서 | 시험 | `3a0dbbf`에서 실패 | 그 가운데 나갔다 | 지금 |
|---|---|---|---|---|---|
| R22-H1 | 보류된 파일의 이름이 바뀌었고 revision이 옛 이름을 채운다. 적용의 기록 뒤에 멈추거나, `EIO`이거나, 목록을 읽을 수 없다. 그 뒤 명령 다섯 | `TestReport22BetweenTheRecordAndTheLook` | 30줄 가운데 30 | 12 | 0 |
| | 그 파일이 읽을 수 없는 directory에 있다 | `TestReport22HiddenAndFilled` | 12 가운데 6 | 4 | 0 |
| | 채워진 이름 위로 되돌린다 | `TestReport22ARenameOntoTheFilledName` | 1 가운데 1 | 1 | 0 |
| R22-M1 | 보류된 것이 `uncertain`인 경로의 아래나 다른 철자에 있다 | `TestReport22HeldBelowAMark` | 6 가운데 6 | 2 | 0 |
| | status에 없던 보류 | `TestReport22WhatIsHeldIsShown` | 1 가운데 1 | 0 | 0 |
| R22-M2 | 보류였다가 끝난 이름으로 scope의 파일을 옮긴다 | `TestReport22AMoveOntoANameThatWaitedOnce` | 18 가운데 8 | 8 | 0 |
| | 다른 directory의 까닭 | `TestReport22TheReasonsOfAnotherDirectory` | 1 가운데 1 | 0 | 0 |
| 보고에 없던 것 | 기다리는 것이 다른 이름이나 읽을 수 없는 directory에 있을 때의 `add` | `TestReport22AddOfWhatIsElsewhere` | 22 가운데 17 | 16 | 0 |
| | 보류된 것이 directory다 | `TestReport22BelowAHeldDirectory` | 8 가운데 8 | 4 | 0 |
| | 사용자의 다른 파일이 보류된(또는 지움과 충돌 중인) 이름에 있다 | `TestReport22AnotherFileAtAHeldName` | 33 가운데 17 | 16 | 0 |
| | 같은 것이고, 기다리는 파일이 숨어 있거나 look의 기록이 실패했다 | `TestReport22WhatALookSawIsWhatTheRecordHas` | 6 가운데 6 | 6 | 0 |
| R22-L2 | `settled`가 까닭을 남긴다 | `TestReport22SettledIsAllOfIt` | 1 가운데 1 | 0 | 0 |
| 만들어 돌리는 것 | 표 | `TestWhatARevisionHasForAHeldName` | 600 가운데 325 | 100 | 0 |
| | 걸음, 씨 1–1500 | `TestWhatWaitsOnAWalk` | 1,500 가운데 260 | 198 | 0 |
| 기대를 바꾼 시험 | | `TestReport21WhatIsHeldWaitsByItsNameNow` | 80 가운데 22 | 0 | 0 |
| | | `TestR27WhatIsHeldIsHeldByTheNameItHas` | 10 가운데 4 | 0 | 0 |
| | | `TestR26WhoWaitsIsAskedOfEveryName` | 1 가운데 1 | 0 | 0 |

"지금"은 `5f6dee0`이고, 만들어 돌리는 둘은 `efc2469`다(표 600줄. 걸음은 그 바로 앞의 code: 끝의 표). `3a0dbbf`에서도 통과하는 새 시험 다섯은 바뀌지 않아야 할 것을 본다: `TestReport22AFilledNameTakesOneLook`, `…AFileOfTheScopeBesideAHiddenDirectory`, `…WhatIsHeldAndThereIsInConflict`, `…AHeldNameBelowADirectoryWithNoRights`, `…AConflictWhoseFileIsGone`. 둘(`…WhichFileALookSaw`, `…WhatHasAWordOfItsOwnIsNotElsewhere`)은 새 함수를 직접 불러 거기서는 build되지 않는다.

보고에 없던 것 여섯을 같은 뿌리에서 찾아 함께 고쳤다.

- revision이 없어도 그렇다: 보류된 `d/h.md`를 `D/h.md`로 옮기고 `D`를 읽을 수 없게 한 뒤 `add d/h.md`.
- 보류된 `h.md`를 `H.md`로 바꾸고 look 전에 `add h.md`: 아무도 이름하지 않은 `H.md`가 나갔다.
- R22-M2의 첫째는 `add` 없이도 난다: 보류된 `h.md`를 지우고, revision이 그 이름을 채우고, `q.md`를 그 위로 옮기고, 멈춘다. 그래서 까닭을 `add`에서 지우는 것만으로는 닫히지 않는다.
- `add --all`이 status에 없던 보류를 놓았다: 적용이 방금 보류로 적고 look이 아직 말하지 않은 것.
- 보류된 것이 directory일 때: `M`이 `m`이 되었고 revision에 `M/x.md`가 있다. 이름 하나만 보는 규칙은 이것을 놓친다.
- 사용자의 **다른 파일**이 보류된 이름에 있을 때(아래).

### 무엇을 정했는가

까닭과 규칙은 [ADR-037](../../../docs/adr/ADR-037.md) "22차 리뷰의 지적과 규칙"에 있다. 견준 길 셋:

| | 전 | 적용의 저장에서 보류를 옮긴다 | 두고, 읽는 자리마다 막는다 | **고른 것**: 기다리는 이름을 비워 둔다 |
|---|---|---|---|---|
| 보류가 든 장부 칸의 꼴(설계 때 prototype으로 돌린 걸음 300개에서 저장마다 센 것) | 9 | 세지 않았다 | 9 | 5 |
| Worker가 보류를 옮기거나 끝내는 자리 | 1 | 2 | 1 | 1 |
| 적용 안에서 목록을 읽고 그 오류를 다룬다 | 아니다 | 그렇다 | 아니다 | 아니다 |
| 보류가 다른 파일의 것일 수 있음을 알아야 하는 읽는 자리 | 7 | 0 | 7 | 0 |

**줄이지 못했다.** 제품 code는 `3a0dbbf`에서 줄 +234 −56(빈 줄과 주석을 빼면 +174 −39)이다. 새 저장 형식은 없다.

### 사용자의 다른 파일이 보류된 이름에 있을 때

설계를 무작위 걸음으로 돌려 찾았다(걸음 300개 가운데 8). 보류된 `h.md`를 `H.md`로 바꾸고, look 전에 다른 파일을 `h.md`에 둔다. `H.md`가 새 파일로 나갔다. **main(`603b33a`)도 그렇다**(Linux container에서 돌렸다. 여기 없는 시험이다): 이름만 바꾸어도, 그 뒤 새 `h.md`를 만들어도, `q.md`를 `h.md`로 옮겨도 `H.md`가 나간다. 손대지 않은 `h.md` 곁에 만든 `H.md`도 나가는데, 그것은 여기서도 그대로다.

처음 규칙은 번호(device와 inode)만 견주었다. `TestReport22AnotherFileAtAHeldName`의 "it was renamed, and saved"가 Linux에서 실패했다: `H.md`를 rename으로 저장하자 놓여난 번호를 새 `h.md`가 받아 "지난 look에 본 그 파일"로 보였다. 그래서 만들어진 시각도 견준다.

남은 것은 revision과 충돌 중인 파일의 이름을 바꾼 것이다(설계를 돌린 300개에서 셋): ADR-037 한계 39. main은 더 이르게 내보낸다.

**만드는 동안 같은 종류의 결함을 하나 더 만들었고, 고쳤다.** 보류된 파일이 읽을 수 없는 `D`에 있고, 사용자의 다른 파일이 `d/h.md`에 있고, revision이 그 이름의 파일을 더했다가 뺀다. 이름이 scope의 것인 동안 look이 거기 있는 파일을 "본 그 파일"로 기억했고, `D`를 열자 보류된 파일이 나갔다. mutant 하나(`last-of-unplaced`)가 살아남은 까닭을 따지다 찾았다. 그때의 무작위 걸음은 1,500개에서 하나도 찾지 못했다. 그래서 넷에 하나를 보류된 파일이 이미 숨은 채로 시작하게 했다. 고치기 전의 code는 걸음 8,000개(씨 1501–9500)에서 여덟이 실패했다. 일곱이 이것이고(고치자 없어졌다), 하나는 시험이 잘못 물은 것이었다: 보류된 파일을 scope의 파일이 있던 이름으로 옮겼다. 고친 code는 9,500개(씨 1–9500)에서 실패가 없다. 그 run은 `efc2469` 바로 앞의 code였고(필요 없는 조건 둘을 빼기 전), 마지막 code에서 돈 걸음은 package 전체의 run에 든 24개다. 한계 39로 세지 않은 것이 63이고, 그 가운데 둘(69, 248)만 읽어 보았다.

### 불변식을 보는 시험

`TestWhatWaitsOnAWalk`(`r28_walk_test.go`)는 무작위 걸음이고, look과 명령마다 장부를 본다(`recordIsRight`): 보류된 이름에 revision의 파일이 놓여 있지 않다(놓지 못했다고 적혀 있거나, 충돌이거나, 표시되었다), 보류와 놓지 못한 것은 모두 status에 있다. 적힌 순서의 시험도 같은 것을 본다. 물음에서 뺀 것 셋: 충돌 중이던 파일(한계 39), look이 둘째 이름을 알아보기 전에 rename으로 저장된 hard link(사본이고, 전부터 새 파일이다), 보류된 파일을 scope의 파일이 있던 이름으로 옮긴 것(그 파일의 고침이고 나간다. main과 `3a0dbbf`에서도 그렇다는 것을 돌려 보았다).

`TestWhatARevisionHasForAHeldName`은 (있던 곳: 같은 directory, 다른 directory, 읽을 수 없는 directory, 지움과의 충돌, 지워졌음, 더한 뒤 지워졌음) × (그 look: 끝까지, 멈춤, `EIO`, 목록을 읽을 수 없음) × (명령 다섯) × (그 뒤 다섯) = 600줄(macOS에서는 400)이다. CI는 48을 돌고 씨를 찍는다.

(2026-12-29 고침) 앞 절의 "앞의 둘을 만드는 자리가 시험에 없다"는 틀렸다: `Syncer.observe`가 있었고 여기서는 `EIO`를 그것으로 만든다. `TestReport21WhatIsHeldWaitsByItsNameNow`에서 맨 위의 directory를 읽을 수 없게 하던 줄은 뺐다: 적용 앞에서 끝나(`OpenRoot`) 아무것도 보지 않았다. 그 대신 기록이 끝난 뒤에 목록을 읽을 수 없게 하는 줄이 새 시험에 있다.

기대를 바꾼 있던 시험: `TestR27WhatIsHeldIsHeldByTheNameItHas`(멈춘 바로 뒤를 본다: 장부는 옛 이름을 말하고 그 자리에 revision의 파일이 없다. 그리고 look **한 번** 뒤), `TestR26WhoWaitsIsAskedOfEveryName`(규칙을 따로 적은 것에 새 조건 둘. 파일이 아닌 것도 본다: R22-L2), `TestR15AFunctionThatCannotFailAsksNothingThatCan`(저를 품은 형에서 끝난다: R22-L2).

### 깨 본 것

새 조건마다 한 줄을 깨고 닿는 시험을 돌렸다(Linux container. `efc2469`이고, 시험이 달라진 둘은 `5f6dee0`에서 다시): 53개 가운데 51개를 시험이 잡는다. 잡지 못하는 둘은 "전부터 기다렸다"와 "두 look에 걸쳐 그랬다"를 look의 시작에 있던 까닭으로 묻는 것이다(`since-by-the-start`, `why-of-the-other-dir`). 다른 답이 나오려면 Worker가 방금 놓은 파일을 같은 look 안에서 사용자가 옮겨야 한다: 거기서는 지금의 code도 지움을 보낸다(ADR-037 한계 28 (바)로 적었다).

고쳐 가며 여러 번 돌리는 동안 스물이 넘게 살아남았다. 그 가운데

- **결함이었던 것 하나**: 위의 "만드는 동안"의 것.
- **틀린 거절 하나**: 지움과 충돌 중인 `h.md` 곁의 보류된 `H.md`를 `add`가 "아직 look이 말하지 않았다"며 거절했다. 그 충돌은 제 말이 있다. 고쳤다.
- **필요 없어 code에서 뺀 조건 다섯**: 적용이 윗 directory를 다시 보던 고리, 충돌만 따로 묻던 것, `unplaced`인 이름의 기억을 지우던 것, 볼 권한이 없는 오류의 예외(훑기가 먼저 끝난다), 비어 있는 칸을 비우던 것.
- 나머지 때문에 시험 일곱과 있던 표의 줄 여럿을 더했다.

### 값

look 하나의 시간이다. "지금"은 `efc2469`이고 `5f6dee0`에서 다시 재지 않았다. 일곱 번의 가운데 값(가장 빠른 것–느린 것)이고, 기록은 장부를 쓴 수다. 다른 일이 곁에서 도는 Mac에서 쟀다: 두 Mac의 측정(R9-M4)을 대신하지 않는다.

| Linux container | `3a0dbbf` | 지금 |
|---|---|---|
| 보류된 이름을 revision이 채우는 look, 파일 3개 | 16 ms (13–20), 기록 3 | 31 ms (21–49), 기록 5 |
| 같은 것, 파일 2,000개 | 140 ms (129–178), 기록 3 | 230 ms (193–296), 기록 5 |
| 채우지 않는 revision의 look, 2,000개 | 146 ms (124–193), 기록 3 | 168 ms (132–177), 기록 3 |
| 조용한 look, 2,000개 | 50–52 ms, 기록 0 | 49–51 ms, 기록 0 |
| 고친 뒤의 look 넷 | 기록 1, 4, 0, 0 | 기록 1, 4, 0, 0 |
| 보류된 파일이 2,000개일 때 조용한 look | 54 ms, 기록 0 | 68 ms, 기록 0 |

더 드는 것은 **보류된 이름을 채우는 look 하나**의 survey 한 번과 journal 한 번이다. 여느 look은 장부를 전보다 더 자주 쓰지 않는다. 보류된 파일마다 만들어진 시각을 한 번 묻는다(2,000개에 14 ms).

macOS에서는 이 volume이 대소문자를 가르지 않아 `H.md`가 `h.md`를 막는다: 채우는 look이 없고 기록은 어느 줄에서나 `3a0dbbf`와 같다(3, 0, 1·4·0·0). 시간은 부하(1분 평균 38–76)에 묻혔다: 두 번 번갈아 쟀는데 같은 code의 두 값이 둘 사이의 차이보다 더 달랐다(파일 2,000개의 조용한 look: 전 155–187 ms, 지금 173–380 ms, 부하가 낮아진 둘째 짝은 167과 173 ms). 대소문자를 가르는 macOS volume에서는 재지 않았다.

CI: 새 시험의 이름은 `TestR`과 숫자로 시작하지 않아 첫 job(`3a0dbbf`에서 327초)에 든다. 이 Mac에서 `efc2469`를 `GOMAXPROCS=3`으로 잰 `go test`의 시간은 11.5–16.7초다(부하 63–95). 둘째 job(359초)은 고친 시험 셋이 4.6–5.9초에서 5.3–7.8초가 되었다. CI의 runner가 두 배 느려도 첫 job은 370초를 넘지 않는 셈이다. 짐작이고, 말하는 것은 다음 run이다. 대소문자를 가르는 줄(걸음도)은 macOS job에서 건너뛰고 Linux job(`make check`. 그 run에서 이 package가 185초)에서 돈다: 새 시험이 Linux container에서 `GOMAXPROCS=4`로 11–14초다.

### 하지 않은 것, 남은 것

- 두 Mac의 측정(R9-M4). **이 code로 재야 한다.**
- `EMFILE`: `EIO`와 같은 길임을 읽어서만 확인했다.
- `TestAMoveToANameThatWaitsIsNoRemoval`에 칸을 더하지 않았다. 더하고 지운 이름 위로 옮기는 것은 `TestReport22AMoveOntoANameThatWaitedOnce`의 18줄이 본다.
- 대소문자를 가르는 volume의 줄은 이 Mac에서 돌지 않는다(건너뛴다). Linux에서만 보았다.
- 남는 한계: 20, 23, 28, 29, 39, 40.

### 마지막 code에서 돌린 것

code는 `efc2469`와 `5f6dee0`이고 마지막은 `5f6dee0`이다. 뒤의 것은 비어 있는 칸을 비우던 대입 하나를 빼고(제품 code 한 줄) 시험 하나를 늘렸다. 줄마다 어느 commit에서 돌렸는지 적는다: `efc2469`라고 적힌 것은 마지막 commit에서 다시 돌리지 않았다. 이 뒤의 commit은 기록뿐이다. 부하는 1분 평균이고 다른 agent의 일이 곁에서 돌았다.

| 무엇 | code | 결과 | 시간, 부하 |
|---|---|---|---|
| `internal/worker/configsync` 전체, Linux container(arm64, root 아님) | `5f6dee0` | 통과 786, 건너뜀 5, 실패 0 | 약 3분. `efc2469`에서는 280초에 같은 수 |
| 만들어 돌리는 시험 셋의 전부, Linux container | `efc2469` | scope 9,248개, move의 run 144개, 보류된 이름의 표 600줄 모두 통과 | 약 17분 |
| 걸음 9,500개(씨 1–9500), Linux container | `efc2469` 앞의 code: 기억을 지우던 조건 하나와 권한의 예외 하나가 아직 있었다 | 모두 통과 | 약 9분 |
| `internal/worker/configsync` 전체, macOS(대소문자를 가르지 않는다), 두 부분으로 나눈 것 | `efc2469` | 통과 775, 건너뜀 13, 실패 2(아래. `PATH` 때문이고 `go test`로는 통과한다) | 477초와 446초, 부하 60 안팎 |
| `internal/worker/configsync` 전체에 위의 셋 전부를 넣은 것, macOS, `go test` | `5f6dee0` | **이 글을 적을 때 아직 돌고 있었다**(11:39에 시작). 결과는 PR에 적는다 | 부하 55–90 |
| `cmd/worker`, `internal/worker`, macOS | `efc2469` | 통과 | 1.4초와 204초 |
| `go vet`(darwin, linux, windows, freebsd), `gofmt` | `5f6dee0` | 말이 없다 | |
| `make docs-check`, `validate_bundle.py`, `registry_rules_check.py`, `conservation_check.py`, `git diff --check` | 이 기록을 더한 commit | 통과. registry 0, 0 | |

앞서 `efc2469`를 macOS에서 `go test` 없이 컴파일한 binary로 두 부분으로 나눠 돌렸을 때 둘이 실패했다(`TestTheStoreTakesWhatAWorkerSends`, `TestR9AProposalHoldsOnlyWhatItsLookRead`). `PATH`에 mise의 shim이 먼저 와서였고 `go test`로는 통과한다. Linux에서 worktree를 그대로 붙인 container에서는 `git`이 저장소를 찾지 못해 `TestR9…` 셋이 실패했고, 사본에서는 통과한다. 걸음과 조합을 한 process에 함께 넣은 Linux의 run 하나는 memory가 모자라 끝나지 못했다. 나눠 다시 돌렸다.

돌리지 않은 것: `-race`(닿는 시험도 package 전체도), 앞 build로 돌아가는 연습(`xbuild`의 절 K)과 절 A–J, 마지막 code에서의 걸음 9,500개와 조합 전부(Linux), 대소문자를 가르는 macOS volume, `make check`와 통합 시험(CI가 한다), 두 Mac의 측정(R9-M4), 대소문자를 바꾸는 이름의 조합 5,040(21차에 `391b2a3`과 상태가 같은지 견준 것이다. 이번 수정은 그 상태를 일부러 바꾼다), Windows와 FreeBSD에서의 실행.

## 리뷰 21차 (`3adbff4`, 2026-12-29)

구현한 agent의 자체 검증이고 **독립 리뷰가 아니다**. 이 수정(`326bd1c`)을 본 reviewer는 아직 없고, 여기서 닫은 finding도 없다.

| reviewer | 판정 | 무엇 |
|---|---|---|
| Antigravity CLI | `3adbff4`에 **FAIL** | 새 지적 R21-H1(high), R21-M1(medium), R21-L1과 R21-L2(low). 열린 채인 것: R12-M1 (b), R17-M2, R9-M4. 닫은 것: R18-H2, R19-H1 B1과 B2, R19-M1, R20-M1 |
| Claude(새 문맥) | `3adbff4`에 **FAIL** | 새 지적 M21-1(medium), L21-1(low). 닫은 것: M20-1, L20-1 |

심각도는 그 보고의 것이고 고치지 않았다. 그 commit의 CI는 일곱 job 모두 통과했다(run 52339756853. macOS의 두 `go test`는 261초와 414초).

### 적힌 순서를 먼저 재현했다

시험은 `report21_test.go`에 있다. 고치기 전에 만들어 `3adbff4`에서 돌렸다. 아래의 수는 실패한 줄이고, 마지막 시험 file을 `3adbff4`와 `37678c0`의 사본에 넣어 Linux container(arm64, root 아님, 대소문자를 가른다)에서 다시 돌린 것이다.

| 지적 | 순서 | 시험 | `37678c0` | `3adbff4` | 지금 |
|---|---|---|---|---|---|
| R21-H1, L21-1 | `--theirs`의 쓰기가 실패하는 순간 경로가 scope의 것을 지닌다: 옮기기 앞이나 뒤에 같은 내용이 저장된다, 다른 저장 뒤에 같은 내용이 온다, 다른 이름으로 같은 내용이 쓰였다, scope에 파일이 없고 그 자리가 비었다. 장부의 말 없음, 충돌, look의 표시, 적용의 표시 | `TestReport21TheirsThatMeetsWhatTheScopeHas` | 32줄 가운데 0 | 32줄 가운데 22(macOS에서는 26: 놓인 파일의 시각만 바뀐 줄 넷이 더 있다) | 0 |
| M21-1 | 게시된 파일을 기다리는 이름으로 옮긴다. revision이 와서 적용되다가 걸음 여섯 가운데 하나에서 멈추거나 실패한다. 다시 시작한다 | `TestReport21AStopWhileARevisionIsApplied`의 앞 셋 | 78줄 가운데 0 | 36 | 0 |
| 그 좁은 경우 | revision이 바로 그 이름을 채우고, 옮긴 파일은 그 이름의 다른 철자에 있다 | 같은 시험, `… which the revision fills` 둘 | 52줄 가운데 28 | 20 | 0 |
| R21-M1 | 보류되었거나 충돌 중인 이름을 revision이 채우는데, 그 파일의 지금 이름이 있는 directory의 목록을 읽을 수 없다 | `TestReport21WhatIsHeldWaitsByItsNameNow` | 80줄 가운데 15 | 15 | 0 |

R21-M1의 보고가 든 오류는 `EIO`, `EMFILE`, 그리고 권한이다. 앞의 둘을 만드는 자리가 시험에 없어 권한으로 만들었다(맨 위의 directory, 그 아래의 둘). (2026-12-29 고침, 리뷰 22차: 틀렸다. `Syncer.observe`가 있었고 22차의 시험이 그것으로 `EIO`를 만든다. 맨 위의 directory를 읽을 수 없게 하던 줄은 적용 앞에서 끝나 아무것도 보지 않아 뺐다) 앞의 둘은 code를 읽어 확인했다: `walk`가 돌려주고 look이 거기서 끝난다. reviewer의 시험 셋(`rv21_test.go`, `rv21b_test.go`, `rv21c_test.go`)도 고친 code의 사본에서 돌렸고 모두 통과했다(Linux).

**좁은 경우는 실패했다.** 규칙 안에서 고쳤고 새 저장 형식은 들지 않았다.

**형제 둘을 찾았다.** 둘 다 두 보고에 없고 `37678c0`에도 있다. 적용이 새로 "기다린다"고 적는 자리가 둘 더 있다: 이 PC에 놓인 적 없는 경로를 revision이 지웠는데 거기 파일이 있다(보류), 놓은 뒤 그 자리가 다른 내용이다(결정 28의 표시). 사용자가 그 자리로 다른 파일을 옮겼고 훑기 전에 멈추면 옛 경로의 지움이 나갔다. 같은 시험의 뒤 둘이다: `37678c0`에서 52줄 가운데 30, `3adbff4`에서 9, 지금 0.

### 무엇을 정했는가

까닭과 규칙은 [ADR-037](../../../docs/adr/ADR-037.md) "21차 리뷰의 지적과 규칙"에 있다.

1. **`--theirs`의 갈래를 뺐다.** 남기려면 보고의 네 순서, scope에 파일이 없는 것, 떨어지지 않은 hard link를 저마다 가르는 code가 든다. 빼면 한 줄이다. 실패한 `--theirs`가 scope의 파일을 이미 놓았으면 있던 것은 끝났을 때처럼 버려진다: 오류의 글과 RECOVERY가 그렇게 말한다. scope에 파일이 없으면 있던 것은 언제나 남는다(만들어 돌리는 시험이 본다).
2. **적용은 이름의 말을 넘기지 않는다.** 그 저장과 목록을 읽는 걸음을 뺐다. look이 넘긴다: revision이 그 이름을 채웠어도 넘기고(`goesOver`), 그 파일이 있을 수 있는 곳을 다 본 때에만 옛 이름의 보류를 끝낸다(`survey`). 충돌이 지움과의 것인 이름을 revision이 채우면 적용이 그 이름을 보류로도 적는다.
3. **전부터 기다린 이름은 끝까지 간 지난 look이 `held`라고 적은 이름이다**(`ledger.Why`). 전에는 look이 시작할 때 장부에 있던 이름이었다.

**보고의 글과 다른 것 하나.** R21-M1은 목록의 오류가 아무것도 쓰기 전에 적용을 끝내기를 바란다. 이제 적용이 그 목록을 읽지 않으므로 끝낼 오류가 없다. 지키던 것은 장부의 옛 이름이 지닌다: 위의 80줄이 목록을 읽지 못하는 look 셋 뒤에, 그리고 revision의 파일이 없어진 뒤에 본다.

**좁게 바뀐 것 하나.** 표시(`uncertain`)는 언제 붙었는지를 장부가 말하지 않는다. 그래서 다시 시작한 뒤의 첫 look에서 표시된 이름은 언제나 "지난 look 뒤"의 것이다. Worker가 꺼진 동안 지운 파일이 표시된 파일과 내용이 같으면 그 지움은 이제 묻는다. 전에는 나갔다. Worker가 도는 동안의 지움은 파일의 정체로 판정하므로 그대로다.

### 만들어 돌리는 시험이 못 보던 까닭 셋

- **만든 저장이 scope의 것과 같은 적이 없었다.** 이제 그 순간의 저장에 "scope가 지닌 것 그대로"(파일이 없으면 지우기)가 있다.
- **실패한 `--theirs`의 뒤를 보지 않았다.** 이제 다른 명령처럼 본다: 장부의 말이 그대로인가, 있던 것과 저장된 것이 어디 있는가. 했다고 한 `--theirs`는 장부에 말이 없고 경로가 scope의 것이나 그 뒤의 저장을 지녀야 한다.
- **적용의 안에서 멈추지 않았다.** `TestWhatWaitsInTwoWays`의 revision 둘과 `TestAMoveToANameThatWaitsIsNoRemoval`의 revision이 이제 걸음 여덟(`journal`, `stage`, `commit`, `after`, `held`, `record`, `recorded`, `unlink`)에서 멈추거나 실패한다. 기다리던 이름을 채우는 revision도 있다.

구조 시험(`TestR15AFunctionThatCannotFailAsksNothingThatCan`)은 이제 map, 목록, struct의 칸으로 돌려주는 오류도 오류로 본다. 표본에 그 꼴을 넣었다. `names`의 예외는 필요 없어져 뺐고, 다른 자리는 걸리지 않았다.

CI가 도는 표본: 첫 시험은 전처럼 하는 일 12개에 칸 24개씩, 둘째는 2개에 칸 216개이던 것을 24개에 칸 24개씩으로 바꿨다.

### 만들거나 표로 돌리는 시험이 덮지 않는 짝

명령은 `add`, `add --all`, `--mine`, `--theirs`이고, 여기서 보는 것은 기다리는 이름이 있을 때다. 기다리는 이름이 없는 적용 하나하나는 `TestPlacementInterleavings`가 따로 본다.

| 걸음 | 멈춤 | 실패 | 다른 저장 | 같은 저장 | 목록의 오류 |
|---|---|---|---|---|---|
| 명령의 `stage`, `after`, `held` | 본다 | 본다 | 본다 | 본다 | 없다 |
| 명령의 `commit` | 본다 | 본다 | 없다 | `--theirs`만 | 없다 |
| 명령의 `journal`, `record`, `recorded`, `unlink` | 본다 | 본다 | 없다 | 없다 | 없다 |
| 명령의 `rename`(옮기기 바로 앞) | 없다 | 없다 | `--theirs`만 | `--theirs`만 | 없다 |
| 명령의 `place`, `swap`, `exchange`, `marked`, `undo` | 없다 | 없다 | 없다 | 없다 | 없다 |
| 적용의 여덟 걸음 | 본다 | 본다 | 없다 | 없다 | 이름이 채워지는 것만(`after`, `record`, `recorded`, `unlink`의 멈춤과 함께) |
| 적용의 `after`에서 다른 파일을 그 자리로 옮긴다 | 본다 | 본다 | - | - | 없다 |
| 멈춘 뒤의 복구가 다시 멈추거나 실패한다 | 없다 | 없다 | 없다 | 없다 | 없다 |

그 밖에 없는 것:

- 걸음 `journal`, `stage`, `commit`, `held`와 `after` 밖의 저장은 뒤의 일 여섯 가운데 둘(없음, 두 이름으로 고치기)하고만 만난다. 시간 때문이다.
- 옮긴 파일의 지움과 목록의 오류가 한 look에서 만나는 것. 읽을 수 없는 자리로 옮긴 것은 ADR-037의 표 20에 이미 있다(BL-301).
- `EIO`, `EMFILE`로 실패하는 목록. 만드는 자리가 없다. (2026-12-29 고침: `EIO`는 `Syncer.observe`로 만들고 22차의 시험이 본다)
- 훑는 도중에 없어진 directory(R21-L1의 셋째). 고쳤지만 시험이 없다.
- 기록을 쓴 적용의 look이 훑지 못하고 끝난 뒤, 다음 look 전에 옛 이름으로 `config add`를 하는 것. journal이 남아 있으면 명령이 거절된다(확인했다). 남아 있지 않은 때는 돌려 보지 못했다.
- revision을 되돌리는 일(`rollback`)과 게시의 실패가 이것들과 만나는 것.

### 깨 본 것

규칙마다 한 줄을 깨고 닿는 시험을 돌렸다(Linux container, 둘은 macOS에서도): 36개 가운데 35개를 시험이 잡는다. 잡지 못하는 하나는 훑는 도중에 없어진 directory다(위). 처음에는 넷이 더 살아남았다. 둘 때문에 `TestReport21WhatIsHeldWaitsByItsNameNow`에 물음 둘을 더했다(보류가 지금 이름 하나에만 남는가, 숨은 directory가 있어도 revision의 파일을 고친 것은 나가는가). 둘은 그때 돌리지 않은 있던 시험이 잡는다(`TestR15ARenameByCase…`, macOS의 `TestR16NoWord…`).

### 줄의 수와 시험의 시간

제품 code는 `3adbff4`에서 줄 +41 −61(순 −20), 빈 줄과 주석을 빼면 −16이다. 없어진 것: `--theirs`의 갈래, 적용의 `upToNames`와 그 저장, `allWaiting`과 `tree.waited`. 시험은 +598 −66줄이다.

사용자의 scope에 revision을 적용할 때 이름을 훑던 걸음(리뷰 20차의 "값")은 다시 없다. 여느 저장, 새 파일, 이름 바꾸기를 보내는 길에는 더한 것이 없다. **R9-M4는 이 code로 재야 한다.** journal과 장부의 형식은 바뀌지 않았다.

만들어 돌리는 시험과 `TestReport21…`은 이름이 `TestR`과 숫자로 시작하지 않으므로 CI의 첫 job(261초)이 돈다. 이 Mac에서 `GOMAXPROCS=3`으로 잰 `go test`의 시간은 `TestWhatWaitsInTwoWays` 4.2초에서 3.8–4.8초로, `TestAMoveToANameThatWaitsIsNoRemoval` 6.4–7.8초에서 8.8–10.9초로, `TestReport21…`은 새로 9.6–10.1초다. 그 job은 13–15초쯤 늘고(CI의 runner는 더 느릴 수 있다) 둘째 job(414초)에는 더한 시험이 없다.

### 마지막 code에서 돌린 것

모두 `326bd1c`다. 이 뒤의 commit은 기록뿐이다. 부하는 1분 평균이고 다른 agent의 일이 곁에서 돌았다.

| 무엇 | 결과 | 시간, 부하 |
|---|---|---|
| `internal/worker/configsync` 전체, macOS | 통과 765, 건너뜀 4, 실패 0 | 772초, 31에서 128. 시한은 60분으로 두었다 |
| 같은 것, Linux container(arm64, root 아님) | 통과 765, 건너뜀 5, 실패 0 | 179초 |
| 만들어 돌리는 시험 둘의 전부, Linux container | scope 9,248개와 move의 run 144개 모두 통과 | 약 13분, 11에서 53 |
| 같은 것, macOS(대소문자를 가르지 않는다) | scope 8,092개와 move의 run 144개 모두 통과 | 98분, 32에서 129 |
| 닿는 시험(`TestR2[1-7]…`, `TestReport21…`, 만들어 돌리는 둘, `TestR15…`, `TestR16No…`), `-race`, macOS | 통과 130, 건너뜀 3, 실패 0, data race 0 | 413초, 32에서 88 |
| 대소문자를 바꾸는 이름의 조합 5,040, macOS | `391b2a3`과 상태 15,120이 모두 같다 | 999초, 47에서 77 |
| 앞 build로 돌아가는 연습, `xbuild` 절 K(`XB_NEW=326bd1c`, main은 `b0eca3d`), macOS | 열네 길의 실행 84개 모두 통과, `analyse_k.py`: "all as expected 0" | 47초 |
| `cmd/worker`, `internal/worker`, macOS | 통과 | 1초, 169초 |
| `go vet`(darwin, linux, windows, freebsd), `gofmt` | 말이 없다 | |
| `make docs-check`, `validate_bundle.py`, `registry_rules_check.py`, `conservation_check.py`, `git diff --check` | 통과(이 기록을 더한 commit). registry 0, 0 | |

절 K를 다시 돌린 까닭: 적용이 끝난 뒤 장부에 남는 보류의 이름이 달라졌다(형식은 같다).

돌리지 않은 것: package 전체의 `-race`, 대소문자를 가르는 macOS volume(그 줄들은 Linux에서 돌았다), `make check`와 통합 시험(CI가 한다), 두 Mac의 측정(R9-M4), `xbuild`의 절 A–J, Windows와 FreeBSD에서의 실행.

## 리뷰 20차 (`37678c0`, 2026-12-28)

구현한 agent의 자체 검증이고 **독립 리뷰가 아니다**. 이 수정을 본 reviewer는 아직 없고, 닫은 finding도 없다.

| reviewer | 판정 | 무엇 |
|---|---|---|
| Antigravity CLI | `37678c0`에 **FAIL** | 닫은 것: R15-H5 (b), R15-H4. 열린 채인 것: R18-H2, R19-H1(B1, B2. A와 C는 닫았다), R19-M1, R12-M1 (b), R17-M2, R9-M4. 새 지적 R20-M1(medium). 읽기만 하고 돌리지 않았다 |
| Claude(새 문맥) | `37678c0`에 **FAIL** | 제품 code의 결함은 찾지 못했다. M20-1(medium): macOS job이 600초에 끝나지 않는다. L20-1(low, 글). L19-1과 L19-2를 닫았다 |

심각도는 그 보고의 것이고 고치지 않았다. M20-1은 PR #65(`603b33a`)가 시험을 두 job으로 나눠 다룬다.

### 적힌 순서를 하나씩 시험으로 옮긴 것

고치기 **전에** 만들어 `37678c0`의 code에서 돌렸다. macOS(APFS)와 Linux container(arm64, root 아님, 대소문자를 가른다) 둘 다다. 시험은 `r27_report20_test.go`에 있다. **모든 순서가 적힌 그대로 재현되었다.** 수는 실패한 줄이다. 마지막 시험 file을 `37678c0`의 사본에 넣어 다시 돌린 것이다.

| 지적 | 순서 | 시험 | `37678c0` macOS | `37678c0` Linux | 지금 |
|---|---|---|---|---|---|
| R18-H2 | 보류이면서 표시된 `a.md`에 `add a.md only-waits.md`, `add --all`, `--mine`. 장부를 쓴 뒤(`recorded`, `unlink`)에 실패하거나 멈춘다 | `TestR27ReportACommandOfAPathThatWaitsInTwoWays` | 12 | 12 | 통과 |
| R19-H1 B1 | 보류된 directory `h`가 읽히게 되었다. look이 훑기 전에 revision의 합치기, `add`, `--mine`이 묻는다. 깊이 하나와 둘 | `TestR27ReportWhatWaitsHasANameTheRecordDoesNot` | 6 | 6 | 통과 |
| R19-H1 B2 | 보류되었거나 충돌 중인 `h.md`가 `H.md`가 되었다. 같은 셋 | 같다 | 대소문자를 가르지 않아 건너뛴다 | 9 | 통과 |
| R19-M1 | look이 표시한 경로에서 `--mine`이나 `--theirs`가 저장을 만나 실패하거나 멈춘다. 뒤에 revision의 내용을 되돌려 놓는다 | `TestR27ReportAFailedCommandAtAPathALookMarked` | 6 | 6 | 통과 |
| R20-M1 | 다시 시작한 첫 look에서, 뒤에 빠지는 사본(대소문자, 파일의 아래, 파일의 수)이 지움을 놓아준다 | `TestR27ReportWhatIsLeftOutHidesNoMove` | 2 | 3 | 통과 |
| 그 형제 | 사본이 나가기로 한 look 뒤에, 나가기 전에 지워지거나 고쳐진다 | 같은 시험의 다른 줄 | 4 | 6 | 통과 |

`37678c0`, macOS의 출력에서 한 줄씩:

```
r27_report20_test.go:107: half of it is done: held [], marked [a.md]
r27_report20_test.go:217: published at [z.md], what was written to it later at [z.md]; held [h h/secret.md], in conflict map[], marked []
r27_report20_test.go:284: the mark of a command that failed (stopped) ended without a word of the user
r27_report20_test.go:355: revision 0 has what q.md holds nowhere; held [h h/q.md], marked [], not sent "path.case_conflict"
```

`--theirs`의 `after`에서 실패하거나 멈추는 두 줄은 처음에는 실패로 세었다가 뺐다: 그 명령은 파일이 바뀌지 않는다고 말하지 않는다. 표시는 남는다.

### 무엇을 정했는가

까닭과 규칙은 [ADR-037](../../../docs/adr/ADR-037.md) "20차 리뷰의 지적과 규칙"과 규칙 A, A 지움, B에 있다. 새 저장 형식도, 승인된 규칙의 바뀜도 없다.

1. **놓는 명령은 그 경로에 대한 장부의 말을 모두 끝낸다. 아니면 거절한다.** `config resolve`는 보류, 충돌, 표시를 함께 지운다(`ledger.settled`). `config add`는 충돌 중이거나 표시된 경로를 거절하고 명령을 말한다. "놓았는가"의 답은 `ledger.undecided` 하나이고, 쓸 장부가 아직 말하면 `release`가 파일에 손대기 전에 멈춘다.
2. **누가 기다리는지를 묻는 술어가 스스로 장부의 말을 지금의 이름으로 옮기고 묻는다** (`whoWaits` 안의 `ledger.goesOver`). 부르는 자리마다 옮기게 하지 않았다: 새로 부르는 자리가 빠뜨릴 수 있다. `TestR26WhoWaitsIsAskedOfEveryName`이 look보다 앞선 장부도 무작위로 만든다: 그 한 줄을 빼면 실패한다.
3. **사용자의 말이 드는 표시는 다른 표시로 바뀌지 않는다.** look의 표시 위에 명령이나 적용의 표시가 오면 뒤의 것이 남고, 그 뒤로는 고쳐지지 않는다(`ledger.mark`, `conflict.ofLook`).
4. **지움은 다른 것이 모두 정해진 뒤에, 정말 나가는 것으로 판정한다** (`fitting`의 `needs`). 함께 갈 것이 빠지면 지움도 빠진다. 나갈 때까지 장부에 `file.moved:<이름>`으로 남는다(있는 칸이다).

### 상태의 짝을 만들어 돌리는 시험 둘

| 시험 | 칸 | 전부 |
|---|---|---|
| `TestWhatWaitsInTwoWays` (`r27_pairs_test.go`) | 경로의 말 13(그 가운데 짝 5) × 다른 이름 12(대소문자를 가르는 곳에서 13). 하는 일 636(명령이나 revision × 걸음의 실패·멈춤·저장 × 뒤의 일 여섯 × 다시 시작) | macOS: scope 4,452개(칸 99,216개) 실패 0, 35분(부하 60–75, 8개씩). Linux container: scope 5,088개(칸 107,484개) 실패 0, 219초(다음 줄과 함께). macOS의 것은 고친 code에서 돌았고 마지막 code는 아니다(아래) |
| `TestAMoveToANameThatWaitsIsNoRemoval` (`r27_moves_test.go`) | 옮긴 곳 셋 × 사본 여섯 × 뒤의 일 다섯 × 언제 셋, × 다시 시작 넷 × 같은 look에 온 것 셋 | macOS 칸 2,124개(마지막 code가 아니다), Linux 2,592개, 실패 0 |

보는 것은 넷이다: 기다리던 것이 묻지 않고 나가지 않는다, 사용자가 쓴 것이 없어지지 않는다, 실패했다고 말한 명령은 아무것도 바꾸지 않았다, 말이 드는 표시가 말 없이 사라지지 않는다. 둘째 시험은 하나를 본다: 옮긴 파일이 제 경로에서 없어지고 그 내용이 어디에도 없는 revision은 없다.

**없는 짝 하나.** 한 경로에 look의 표시와 적용의 표시가 함께 있을 수는 없다: 장부의 칸이 경로마다 하나다(`Uncertain`). 나머지 다섯은 생길 수 있고, 어떻게 생기는지를 시험에 적었다.

**`37678c0`에서.** 첫 시험의 표본(CI가 도는 그 크기)을 씨 1–6으로 돌리면 여섯 번 모두 실패한다(하는 일 12개 가운데 5, 5, 1, 3, 4, 2개. macOS). 둘째 시험은 전부에서 Linux 276칸(macOS에서는 186칸)이 실패하고, 모두 다시 시작한 첫 look의 것이다.

**새로 찾은 것 넷.** 두 보고에 없다. 넷 다 고쳤고 시험이 `37678c0`에서 실패한다. 뒤의 하나는 깨 보다가 찾았다.

- 사본이 나가기로 한 look과 나가는 look 사이에 지워지거나 고쳐지면 지움만 나갔다(위의 표의 형제).
- 한 look이 두 번 훑으면(놓이지 않은 파일을 쓴 뒤, 일부를 게시한 뒤) 다시 시작한 뒤의 첫 look이 "이번 look부터 기다리는 이름"을 잊어 지움만 나갔다. 사본이 없어도 그랬다. `TestR27ASecondSurveyOfALookForgetsNothing`(만들어 돌리는 시험에서는 run 12개 가운데 하나에만 있어, 표본에 늘 들지 않는다).
- `--theirs`가 파일을 놓은 뒤 정리에서 실패하면, "있던 것은 거기 있거나 `.aeos-kept`에 있다"고 말했는데 둘 다 아니었다. 명령이 쓰기 시작한 것은 끝까지 하므로 이제 한 것으로 말하고 표시도 끝낸다. 끝내지 못했으면 실패이고 글도 고쳤다. `TestR27TheirsIsDoneOnceTheFileIsThere`. (2026-12-29 **거둔다**, 리뷰 21차 R21-H1: 이 갈래가 방금 붙은 표시를 끝냈다. 뺐고, 그 시험은 `TestR27TheirsThatFailedIsNotDone`이 되었다. 글은 남는다)
- 대소문자를 가르는 file system에서, 보류된 `x/h.md`를 `X/h.md`로 옮기고 `X`를 닫고 `x/H.md`를 새로 두면, `X`를 다시 열었을 때 옮긴 파일이 나갔다: 보류가 보이는 쪽으로만 넘어갔다. 이제 보이지 않는 동안에는 옛 이름에도 남는다. `TestR27WhatIsHiddenIsHeldThereToo`.

### 형제를 찾은 것

- `whoWaits`를 부르는 곳(look의 물음, 합치기, `add`, `--mine`)은 저마다 이르거나 늦을 수 있다. 술어가 스스로 옮기므로 어느 것이든 맞다.
- `Held`, `Conflicts`, `Uncertain`을 지우는 곳을 모두 보았다. 명령의 것은 `add`와 `settled` 둘이다. look의 것은 거기 있는 것을 읽었을 때뿐이다(`survey`, `nothingToAsk`).
- 표시를 쓰는 곳은 `mark` 하나이고 순서는 그 안에서 정한다.
- `fitting`을 부르는 곳은 둘(look 전체, 일부의 게시 `settled`)이고 같은 `needs`를 받는다.

### 깨 본 것

규칙마다 한 줄을 깨고 시험을 돌렸다: 32개 가운데 31개를 시험이 잡는다(Linux container와 macOS). 잡지 못하는 하나는 같은 뜻이다: `whoWaits`가 보이지 않는 directory를 `goesOver`에 주지 않아도, 넘어간 이름이 같은 directory의 아래라서 답이 같다. 처음 Linux에서 돌렸을 때는 열여섯이 살아남았다. 셋은 그때 돌리지 않은 있던 시험이 잡는다. 하나는 필요 없는 조건이어서 **code에서 뺐다**(`--theirs`의 저장된 파일: 없어도 답이 같다). (2026-12-29 고침, 리뷰 21차: 답이 같다는 말은 틀렸다. 시험이 만드는 저장이 scope의 것과 한 번도 같지 않아서 보이지 않았을 뿐이다) 열하나 때문에 시험 여섯(`TestR27WhatLetsGoOfAPathLetsGoOfAllOfIt`, `TestR27ACopyIsNotWhereAFileWentThatWasSeen`, `TestR27WhatIsHiddenIsHeldThereToo`, `TestR27TheirsIsDoneOnceTheFileIsThere`, `TestR27AReleaseThatLeavesAWordIsNone`, `TestR27WhatIsHeldIsHeldByTheNameItHas`)과 규칙의 표 하나(`TestR27WhichMarksALookEnds`)를 더했고, `TestR26WhoWaitsIsAskedOfEveryName`의 무작위 장부에 revision의 파일을 더 넣었다. 마지막 제품 code에서 32개를 다시 돌렸다: Linux에서 `TestR15*`, `TestR16*`, `TestR26*`, `TestR27*`, `TestR21AHeldName…`과 만들어 돌리는 둘의 표본이 29개를, `TestR21ARemovalWaitsForWhereTheFileIsHeld`가 하나를, macOS의 `TestR16NoWordLetsARenamedFileGoUnasked`가 하나를 잡는다.

### 줄의 수

제품 code는 `37678c0`에서 줄 +300 −181(순 +119), 빈 줄과 주석을 빼면 +71이다. 줄어든 것은 `scan.go`(+80 −106)와 `sync.go`(+15 −24)이고, 는 것은 `uncertain.go`(+94 −10: 옮겨 온 `goesOver`가 든다), `elsewhere.go`(+61 −20: 이름을 훑는 걸음을 떼어 둘이 쓴다), `manage.go`(+44 −19)다. 없어진 것: `survey`의 `moved`와 `before`와 `walked`, 지움을 뒤에 두는 정렬과 `since`를 도중에 지우는 것, 적용이 혼자 하던 훑기, `whoWaits`가 걸으며 묻던 갈래. 시험은 +1,479 −7줄이다.

### 값

(2026-12-29 고침: 리뷰 21차의 수정이 이 걸음을 뺐다. 지금은 없다) 사용자의 scope에 revision을 적용할 때 이름만 훑는 걸음이 하나 늘었다(앞에서는 비어 있는 보류된 이름이 있을 때만 훑었다). 파일 2,000개에 8–15ms다(리뷰 19차의 같은 걸음의 값). 여느 저장, 새 파일, 이름 바꾸기를 보내는 길에는 더한 것이 없다. **R9-M4는 이 code로 재야 한다.**

journal과 장부의 형식은 바뀌지 않았다. 바뀐 것은 언제 무엇을 지우는가뿐이고 앞 build가 읽는 칸과 뜻은 그대로다: 그래도 언제 무엇이 남는가가 바뀌었으므로 앞 build로 돌아가는 연습(`xbuild` 절 K)을 다시 돌렸다(아래).

### 마지막 code에서 돌린 것

표의 제품 code는 모두 같다: `7ba67a9`는 수정(`1710b53`)에 `main` 603b33a(PR #65)를 합친 것이고(그 merge는 Go code를 바꾸지 않는다), `96a9a43`은 거기에 시험 하나(`TestR27ASecondSurveyOfALookForgetsNothing`)를 더한 것이다. 이 뒤의 commit은 기록뿐이다. 부하는 1분 평균이고 다른 agent의 일이 곁에서 돌았다.

| 무엇 | commit | 결과 | 시간, 부하 |
|---|---|---|---|
| `internal/worker/configsync` 전체, macOS | `96a9a43` | 통과 762, 건너뜀 3, 실패 0 | 549초, 24에서 71. 시한은 60분으로 두었다. `7ba67a9`에서는 통과 761, 625초였다. CI의 두 job이 저마다 얼마나 걸리는지는 push 뒤에 안다 |
| 같은 것, Linux container(arm64, root 아님) | `96a9a43` | 통과 761, 건너뜀 5, 실패 0. 이번에는 container에 `go`를 넣어(같은 version을 이 Mac에서 cross-compile했다) 앞 회차에 돌지 못한 둘도 돌았다 | 156초 |
| 닿는 시험(`TestR25*`–`R27*`, 만들어 돌리는 둘, `TestR21ARemoval…`, `TestR15WhatIsHeld…`, `TestR16NoWord…`, `TestRun*`), `-race`, macOS | `7ba67a9` | 통과 56, 건너뜀 1, 실패 0, data race 0 | |
| 만들어 돌리는 시험 둘의 전부, Linux container | `7ba67a9` | scope 5,088개와 move의 run 12개 모두 통과 | 219초 |
| 같은 것, macOS | `1710b53`을 만들기 전의 code(아래) | scope 4,452개 모두 통과 | 2,119초, 60에서 75 |
| 앞 build로 돌아가는 연습, `xbuild` 절 K(`XB_NEW=7ba67a9`, main은 `b0eca3d`: 그 뒤 main의 `configsync`는 바뀌지 않았다), macOS | `7ba67a9` | 열네 길의 실행 84개 모두 통과, `analyse_k.py`: "all as expected 0" | 64초 |
| 대소문자를 바꾸는 이름의 조합 5,040, macOS | `7ba67a9` | `391b2a3`과 상태 15,120이 모두 같다 | 980초, 40에서 67 |
| `cmd/worker`, `internal/worker`, macOS | `7ba67a9` | 통과 | |
| `go vet`(darwin, linux, windows, freebsd), `gofmt` | `7ba67a9` | 말이 없다 | |
| `make docs-check`, `validate_bundle.py`, `registry_rules_check.py`, `conservation_check.py`, `git diff --check` | 이 기록을 더한 commit | 통과. registry 0, 0 | |

macOS에서 전부를 돌린 뒤에 제품 code를 한 곳 바꾸었다: `--theirs`가 실패한 것으로 말하는 조건 하나를 뺐고(위의 "깨 본 것"), 그 오류의 글을 고쳤다. macOS에서는 바꾼 뒤의 code로 표본만 돌았다(전체 실행과 `-race`에서 한 번씩).

돌리지 않은 것: package 전체의 `-race`, 대소문자를 가르는 macOS volume(그 줄들은 Linux에서 돌았다), `make check`와 통합 시험(CI가 한다), 두 Mac의 측정(R9-M4), 만들어 돌리는 시험의 전부를 마지막 code로 macOS에서, `xbuild`의 절 A–J, Windows와 FreeBSD에서의 실행.

## 리뷰 19차 (`6fc05c8`, 2026-12-28)

구현한 agent의 자체 검증이고 **독립 리뷰가 아니다**. 이 수정을 본 reviewer는 아직 없고, 닫은 finding도 없다.

| reviewer | 판정 | 무엇 |
|---|---|---|
| Claude(새 문맥) | `6fc05c8`에 **PASS** | low 둘: L19-1(이름으로 기다리는 directory의 안), L19-2(기록). M18-1과 L18-2–L18-7을 닫았다 |
| Codex CLI | **판정 없음** | 공급자의 콘텐츠 필터가 실행을 막았다. 돌아가지도 되풀이하지도 않았다 |
| Antigravity CLI | `6fc05c8`에 **FAIL** | [소유자 결정 36](../../audits/2026-12-28_OWNER_DECISION_36.md) ■ 1이 이 회차에 한해 첫 reviewer를 대신하게 했다. 읽기만 하고 돌리지는 못했다. 새 지적 R19-H1(high)과 R19-M1(medium). 열린 채인 것: R15-H5 (b), R18-H2, R15-H4(글), R12-M1 (b), R17-M2, R9-M4. 닫은 것: R15-H5 (a), R18-H1, R18-H3, R17-H4, R9-H3, R9-H2, R17-H5, R12-M1 (a), R18-M1 |

심각도는 그 보고의 것이고 고치지 않았다.

### 적힌 순서를 하나씩 시험으로 옮긴 것

고치기 **전에** 만들어 `6fc05c8`과 `71e516c`에서 돌렸다. macOS(APFS)와 Linux container(arm64, root 아님) 둘 다다. 시험은 `r26_report19_test.go`에 있다. 표에 따로 적은 것 말고는 두 code와 두 OS의 답이 같다. 뒤에 더한 줄까지 든 마지막 file을 두 code에 다시 대었고(macOS), 표의 macOS 수는 그것이다: 두 code의 사본에 이 file 하나만 넣어 `go test -run TestR26Report`를 부르면 다시 볼 수 있다.

| 지적 | 순서 | 시험 | `6fc05c8` | `71e516c` | 지금 |
|---|---|---|---|---|---|
| R15-H5 (b) | 만든 시각을 앞으로 돌렸다, 또는 읽을 수 없게 했다. 그 뒤 revision이 거두어지고, 사용자가 이름을 바꾼다. 새 경로(`n.md`)와 있던 경로(`q.md`) | `TestR26ReportAFileLeftAtItsPathGoesNowhere` | 실패 | 실패 | 통과 |
| (Linux) | 같다. 시각을 돌리는 두 줄은 만든 시각을 바꿀 수 없어 건너뛴다 | 같다 | 실패 둘, 건너뜀 둘 | 같다 | 통과 둘, 건너뜀 둘 |
| R18-H2 A | 둘을 더하는 명령이 둘째에서 실패하거나 멈춘다. `--all`도 | `TestR26ReportAReleaseThatFailsAtTheSecondFile` | 실패 넷 | 실패 넷 | 통과 |
| R18-H2 B | 파일은 제 것이 되었고 장부를 쓸 수 없다. `config add`, `--mine`, 충돌 중인 경로의 `--mine` | `TestR26ReportAReleaseWhoseRecordFails` | 실패 셋 | 실패 셋 | 통과 |
| R19-H1 A | 표시된 directory의 아래, 그보다 깊은 것, 표시된 이름의 다른 대소문자. 새 이름과 합의된 이름 | `TestR26ReportALinkToWhatWaitsBelowAMark` | 실패 | 실패 | 통과. 대소문자의 줄은 대소문자를 가르는 file system에서만 돈다(Linux에서 돌았다) |
| R19-H1 B | 목록을 읽을 수 없는 directory의 파일에 첫 look 전에 만든 link | `TestR26ReportALinkIntoADirectoryNobodyMayList` | **보고대로는 통과한다**. link의 이름을 바꾸면 실패 | 둘 다 통과 | 통과. 아래 |
| R19-H1 C | 기다리는 이름으로 가는 길이 link로 가려졌다. scope 안과 밖의 link, 보류·충돌·표시 | `TestR26ReportALinkOnTheWayToWhatWaits` | 실패 여섯 | 실패 여섯 | 통과 |
| R19-H1 D | 게시된 파일을 표시된 directory의 아래나 표시된 이름의 다른 대소문자로 옮긴다 | `TestR26ReportAMoveToWhatWaitsBelowAMark` | 실패 | 실패 | 통과 |
| R19-H1 D의 끝 | 다시 시작한 첫 look에서, 표시된 directory 안의 사본이 옮긴 것을 가린다 | `TestR26ReportWhatWaitsBelowAMarkHidesNoMove` | 실패(견주는 줄 넷은 통과) | 같다 | 통과 |
| 그 형제 | 같은 자리에서 나가지 않는 새 파일 셋이 가린다: 충돌, 알 수 없다, 규칙의 거절 | 같은 시험의 다른 줄 셋 | 실패 셋 | 실패 셋 | 통과 |
| R19-M1 | 결정 28의 표시가 있는 경로에서 명령이 실패하고, 뒤에 사용자가 revision의 내용을 되돌려 놓는다 | `TestR26ReportAFailedCommandLeavesTheMark` | 실패 넷 | 실패 넷 | 통과 |

**R19-H1 B를 보고에 적힌 그대로 돌린 것.** `personal/h/secret.md`를 쓰고, `personal/out.md`를 그 hard link로 만들고, `h`를 `chmod 0`으로 닫은 다음 Worker가 처음으로 본다. 여섯 look 뒤까지 아무것도 나가지 않았다. 첫 look이 link와 directory를 **함께** 보류하기 때문이다(ADR-016 결정 2: 처음 본 것은 보류한다). 두 code, 두 OS에서 같다. `6fc05c8`, macOS의 출력에서:

```
=== CONT  TestR26ReportALinkIntoADirectoryNobodyMayList/another_name_
    r26_report19_test.go:273: held at first [h out.md]
    --- PASS: TestR26ReportALinkIntoADirectoryNobodyMayList/another_name_ (0.32s)
=== NAME  TestR26ReportALinkIntoADirectoryNobodyMayList/another_name_out2.md
    r26_report19_test.go:273: held at first [h out.md]
    r26_report19_test.go:279: published at [out2.md]; not sent map[h:file.unsafe]
    --- FAIL: TestR26ReportALinkIntoADirectoryNobodyMayList/another_name_out2.md (1.68s)
```

둘째는 거기에 한 걸음을 더한 것이다: 보류된 link의 이름을 `out2.md`로 바꾼다. 그 까닭(목록을 읽을 수 없는 directory가 "없다"로 답했다)은 보고가 든 것과 같다. 순서의 판단은 reviewer의 것이다.

### 무엇을 고쳤는가

까닭과 규칙은 [ADR-037](../../../docs/adr/ADR-037.md) "19차 리뷰의 지적과 규칙"에 있다.

- **"기다린다"는 술어가 하나다** (`ledger.holdsBack`: 보류되었거나, 표시되었거나, 표시된 것의 아래이거나, 그 다른 철자이거나, 너무 깊다). `whoWaits`는 기록의 이름을 묻는 대신 disk에 있는 이름을 모두 훑으며 그 술어를 묻는다. 그 뒤에 훑으며 만나지 못한 기록의 이름만 따로 묻는다. 목록을 읽을 수 없는 directory(기다리는 이름이거나 그 위나 아래일 때), 길이 link로 가려진 이름은 "아무도 모른다"이다. L19-1의 특별한 경우 둘(`71e516c`)은 없어졌다. 삭제가 기다리는 곳의 목록(`wait`)도 같은 술어다.
- **명령 하나는 다 되거나 아무것도 되지 않는다** (`desk.release`. 앞의 `separate`를 대신한다). 새 저장 형식과 칸은 없다. 있는 journal이 묶는다: 명령의 journal은 장부가 그 경로를 모두 놓은 뒤에만 끝난 것이다(`journal.ended`). 그 전에 실패하거나 멈추면 되돌린다: 옛 파일이 staging에 그대로 있다.
- **제 경로에 남은 거둔 파일도 Worker의 이름을 받는다** (`nameless`): 되돌리기가 누구의 것인지 말하지 못해 표시한 경로일 때만이다.
- **표시의 두 쪽은 처음 표시한 그대로다** (`ledger.mark`). 뒤의 명령은 무엇이 거기 있는지만 고친다. (2026-12-29 고침, 리뷰 20차 R19-M1) 처음의 것이 look의 표시이면 틀렸다: 이제 그 위에 온 적용이나 명령의 표시가 두 쪽도 바꾼다.

**전제에서 어긋난 것 둘.**

1. "되돌릴 수 없으면 journal이 남고 scope가 기다린다"는 한 경우에 그대로 하지 않았다: 사용자가 staging의 옛 파일을 지웠을 때다. 돌려 놓을 것이 없으니 journal을 남기면 그 scope가 끝없이 기다린다. 그 경로의 파일(같은 내용의 사본)을 `uncertain`으로 표시하고 Worker의 이름을 주고 끝낸다. 나가지 않고, 잃는 것도 없다. scope는 간다.
2. 충돌 중인 이름과, 다른 이름을 묻다가 "아무도 모른다"가 나온 이름은 삭제의 `wait`에 넣지 않았다. 그것은 항목 20의 나머지(한시적 예외)의 (가)이고 소유자에게 따로 물을 것이다(BL-318): 넣으면 여느 충돌에서 삭제가 함께 묻게 된다.

### 형제를 찾은 것

묻는 곳, 맞바꾸기와 장부의 저장 사이, 표시를 쓰는 곳을 모두 훑었다. 줄은 이 절을 쓴 때의 것이다.

| 자리 | 무엇을 묻거나 쓰는가 | 왜 맞는가 |
|---|---|---|
| `elsewhere.go` `whoWaits` | disk의 이름마다 `holdsBack`이거나 `.aeos-kept`의 것인가 | (2026-12-29 고침, 리뷰 20차 R19-H1) look이 훑기 전의 장부로 물으면 틀린 답이었다: 이제 장부의 사본을 지금의 이름으로 옮기고 묻는다. 술어가 하나다. `.aeos-kept/removed`만 뺀다(revision이 지운 것이고 사용자의 것이 아니다) |
| `elsewhere.go` `besides` | 그 파일에 기다리는 다른 이름이 있는가 | 이름이 하나인 파일에는 묻지 않는다. 읽은 파일이 물은 그 파일인지는 부르는 쪽이 정체로 다시 본다(`scan.go`의 `cleared`, `sync.go`의 `merge`) |
| `scan.go` survey의 묻는 고리 | 바뀐 경로마다 `besides`. `Held`이거나 `waits`이거나 충돌이면 묻지 않는다 | 셋은 나가지 않는다. 충돌은 바로 아래에서 건너뛴다 |
| `scan.go` `wait`와 `since` | 삭제가 물을 이름: `holdsBack`인 것 | **`since`는 형제였다**: 나가지 않는 새 파일(충돌, 거절, "아무도 모른다")이 옮긴 것을 가렸다. 이제 정말 나가는 새 파일만 `since`를 끝내고, 삭제를 마지막에 본다. 시험의 줄 셋이 고치기 전에 실패했다(위의 표 "그 형제"). (2026-12-29 고침, 리뷰 20차 R20-M1) "정말 나가는"은 틀렸다: 뒤에 `fitting`이 빼는 파일도 `since`를 끝냈다. 이제 지움을 `fitting`의 안에서 마지막에 판정한다 |
| `scan.go` 428–461, 494–498, 817 | `Held`를 글자 그대로 | 보류를 **더하거나 끝내는** 곳이다. 표시는 경로의 것이라 여기서 끝나지 않는다. 450과 460은 `marks`: 그 이름 자체의 물음이다 |
| `scan.go` 508, 679, 684, 711 | `waits`가 먼저, `Held`가 뒤 | 둘 다 보내지 않는다. 다른 것은 까닭의 말뿐이다 |
| `scan.go` `nothingToAsk`(585) | look의 제 표시인가 | 두 쪽이 revision의 내용으로 같은 표시만이다. `mark`가 두 쪽을 지키므로 결정 28의 표시는 그렇게 되지 않는다. (2026-12-29 고침, 리뷰 20차 R19-M1) look의 표시 위에 온 결정 28의 표시는 그렇게 되었다: 고쳤다 |
| `manage.go` 407, 647 | `Held`를 글자 그대로 | 사용자가 이름을 댄 그 이름의 물음이다(`config add`가 받는가, 어떤 말을 하는가) |
| `manage.go` 431, 664 | `besides` | `add`는 함께 더하는 이름을 뺀다. 실패하면 더하지 않는다 |
| `manage.go` 319, 529, 567, `status.go` 347 | `ended`, `marks`, `waits` | 319와 347은 말을 고를 뿐이다. 529는 표시 자체, 530은 그 아래를 가른다 |
| `sync.go` 950, 954, 2478 | `Held`를 쓴다 | 처음 보는 것과 revision이 남긴 것: 더하기만 한다 |
| `sync.go` 2508–2511, 2686 | 합치기 앞의 `besides` | 보류, 충돌, 표시된 것은 합치지 않는다. 이름이 있거나 모르면 충돌로 남긴다 |
| `sync.go` 3291, 3372 | 없어진 것을 다시 쓸 때 `waits` | revision의 경로다: 거기 `Held`는 없다(있으면 survey가 끝낸다) |
| `sync.go` `ended`(2959) | 그 경로가 아직 `Held`, 충돌, 표시인가 | 그 경로 **자체**의 물음이다: 위의 directory가 표시되어 있어도 그것은 이 명령이 놓을 것이 아니다. 셋을 저마다 깨 보았다. (2026-12-29 고침, 리뷰 20차 R18-H2) 한 경로가 셋 가운데 둘에 있으면 이 답이 틀렸다: 이제 놓는 명령이 셋을 함께 끝내거나 거절한다 |
| `identity`, `nothingThere` | `nothingThere`는 link로 가려진 길도 "없다"로 센다 | `whoWaits`의 기록의 이름에는 쓰지 않는다: 가려진 것은 "아무도 모른다"다. `besides`의 첫 물음에는 맞다: 물은 경로에 파일이 없으면 보낼 것이 없다. `nameless`에서는 훑는 중에 없어진 것이다. `vanished`(`placement.go`)는 `ErrNotExist`만 받는다 |
| 맞바꾸기와 장부 사이: `tree.apply` | revision의 적용, `release` | 장부가 마지막이고 journal이 둘을 묶는다 |
| 같은 것: `desk.put`(`--theirs`) 뒤의 저장 | 파일은 놓였고 표시가 남을 수 있다 | 놓인 것은 revision의 내용이다. 표시나 충돌이 남아 기다리고, 같은 명령이 다시 되면 끝난다. 나가는 것은 없다 |
| 같은 것: `Syncer.put`(없어진 것을 다시 쓴다) | 장부가 바뀌지 않는다 | 다시 쓰는 것은 장부가 이미 말하는 내용이다 |
| 표시를 쓰는 곳 | `mark`와 `sees`뿐이다. 지우는 곳은 `settled`(사용자의 말)와 `nothingToAsk` | `mark`는 두 쪽을 지키고(2026-12-29: look의 표시의 것은 뒤의 표시가 바꾼다, 리뷰 20차 R19-M1), `sees`는 무엇이 거기 있는지와 어느 directory인지만 고친다. `TestR5S2TheRecordIsAskedInOnePlace`가 다른 file이 표시를 읽지 않는 것을 본다 |

보지 못하는 것: 훑는 동안 사용자가 이름을 바꾸면 그 이름을 놓칠 수 있다(`6fc05c8`도 같다. 읽은 파일이 물은 그 파일인지는 보지만, 다른 이름이 그 순간 옮겨진 것은 보지 못한다). look이 보지 않는 깊은 directory 안으로 옮긴 게시된 파일은 옮긴 것으로 찾지 못한다(한계 28).

### 훑는 값

`whoWaits`는 바뀐 파일의 이름이 **둘 이상일 때만**, look마다 많아야 한 번 돈다. 여느 저장, 새 파일, 이름 바꾸기, directory 이름 바꾸기에는 돌지 않는다(`TestR26ADirectoryNobodyMayListCountsWhereANameWaits`는 이름이 하나인 파일에 묻는 것 자체를 panic으로 만들어 본다. `TestR25AnOrdinaryRenameNeedsNobody`는 스물여덟 줄 그대로 통과한다).

| 파일 2,000개 (이 Mac, 부하 100쯤) | 시간 |
|---|---|
| 기다리는 것이 없거나 하나 | 8–15 ms |
| 2,000개가 모두 보류 | 0.11–0.13초 |
| 같은 때의 look 자신의 훑기 | 0.27–0.30초 |
| 표시 2,000개 × 파일 2,000개의 술어 | 0.11초 |

### 그 밖의 시험

- `TestR26WhoWaitsIsAskedOfEveryName`: 이름과 기록과 disk를 무작위로 만든 150 그루(씨를 적는다)에서 `whoWaits`의 답을 시험 안에 따로 적은 규칙과 견준다.
- `TestR26WhatIsDoneAfterACommandWasStopped`: 명령이 세 자리에서 멈춘 뒤 사용자가 하는 일 열 가지. 나가는 것이 없고 잃는 내용이 없다. 두 줄은 뺀다: 보류된 이름의 파일을 다른 이름으로 옮기면 나가는 것은 명령이 없어도 같다(ADR-016 결정 2. 명령 없이 돌려 확인했다).
- `TestR26OnceTheRecordSaysItTheCommandIsDone`: 장부가 놓은 뒤에 치우기가 실패하면 명령은 되었다고 말한다.
- `TestR26AFileLeftAtItsPathIsNamedWhereNobodyCanTell`, `TestR26AMarkKeepsTheTwoSidesItWasMadeWith`: 두 규칙의 표.

**고친 있던 시험.** `TestR25ACommandThatFailsChangesNoHold`: 보고가 말한 이름 바꾸기를 되돌렸고(줄마다 저장, 이름 바꾸기, 다시 하기), "치우기가 실패한다"는 줄은 `TestR26OnceTheRecord…`로 갔다. 장부가 말한 뒤에는 명령이 된 것이다. `TestR18AFailedCommandReleasesNothing`: 어느 줄이 실패해야 하는지를 적는다(`.aeos-kept/withdrawn`에 쓸 수 없는 줄은 이제 된다). 표시를 손으로 만들던 도움 함수 둘(`d31_names_test.go`, `r17_name_test.go`): 보고가 되돌리라고 한 꼴을 **글자 그대로는** 되돌리지 않았다. 세 칸이 모두 같은 표시는 look의 제 표시와 byte까지 같아 가를 수 없다. 대신 적용이 표시하고 명령이 실패한 순서로 만든다(`markedAndFailed`): `6fc05c8`에서는 그 순서가 보고가 이름한 꼴이 되고, 지금은 되지 않는다. `TestR15AFunction…`의 목록에 `release`가 들었다.

### 규칙을 깨 보기

제품 code를 한 자리씩 깬 것 34개를 `TestR26*`와 `TestR25ACommand…`, `TestD31ANewName…`에 대었다. **32개가 잡혔다.** 첫 실행에서 살아남은 것이 열, build되지 않은 것이 일곱이었다(둘은 깬 꼴의 잘못, 다섯은 그 순간 고치던 시험 file 때문이다). 꼴을 고치고 시험을 더해 다시 돌렸다. 나머지 둘:

- *`near`의 한 방향*(목록을 읽을 수 없는 directory가 기다리는 이름의 **위**일 때를 뺀다): 살아남는다. 그때는 기록의 이름을 따로 묻는 것이 같은 답을 낸다: `os.Root`는 길의 directory를 읽기로 열어서, 읽을 수 없는 directory 아래의 이름은 모두 `EACCES`다. 그것은 Go 표준 library의 지금 동작에 기대는 것이라 두 방향을 그대로 두었다.
- *`before`가 제 파일의 되돌리기에 revision의 내용을 쓰지 않는 것*: 살아남았고, 보니 필요 없는 갈래여서 **code를 지웠다**. 그렇게 만든 사본에도 `nameless`가 Worker의 이름을 준다.

### 줄의 수

`6fc05c8`에서 이 수정(`b86609c`)까지다. 제품 code +199/−83(빈 줄과 주석을 뺀 저장소 전체의 줄은 26,994에서 27,074로 80 늘었다), 시험 +1,210/−102. **줄이지 못했다.** 앞의 지시는 단순하게 하는 것이었으므로 어디서 늘었는지를 적는다.

| file | 줄 | 무엇 |
|---|---|---|
| `elsewhere.go` | +70/−28 | `whoWaits`가 disk의 이름을 훑는 것, `nameless`가 제 경로에 남은 것을 이름하는 것. `71e516c`에 견주면 +72/−51이다 |
| `uncertain.go` | +26/−2 | 술어 하나(`holdsBack`), 표시의 두 쪽을 지키는 것 |
| `manage.go` | +45/−27 | `release`가 `separate`를 대신한다: 한 번에 하고, 실패하면 되돌린다 |
| `sync.go`, `placement.go`, `ledger.go` | +32/−10 | 명령의 journal이 언제 끝난 것인가, 제 파일의 바꿈을 되돌릴 수 없을 때 |
| `scan.go`, `status_kept.go` | +16/−13 | 삭제를 마지막에 본다, 말 |
| `cmd/worker/config.go` | +10/−3 | 결정 36이 요구한 도움말 |

### 돌린 것

표의 code는 `b86609c`와 같다: `97986a6`은 거기에 `main` da379ea(PR #64)를 합친 것이고 그 merge는 Go code를 바꾸지 않는다. 이 뒤의 commit은 기록뿐이다. 부하는 1분 평균이고 다른 agent의 일이 곁에서 돌았다.

| 무엇 | commit | 결과 | 시간, 부하 |
|---|---|---|---|
| 닿는 시험(`TestR15*`, `R17*`–`R26*`, 고친 시험들), `-race`, macOS | `b86609c`의 code(commit하기 앞) | 통과 180, 건너뜀 2, 실패 0, data race 0 | 419초, 75에서 79 |
| `internal/worker/configsync` 전체, macOS | `97986a6` | 통과 749, 건너뜀 2, 실패 0 | 724초, 34에서 105. `go test`의 기본 시한 600초를 넘는 값이다: 시한을 60분으로 두고 돌렸다. CI의 새 job에서 얼마인지는 push 뒤에 안다(BL-306) |
| `cmd/worker`, `internal/worker`, macOS | `97986a6` | 통과 | 0.7초, 166초 |
| `internal/worker/configsync` 전체, Linux container(arm64, root 아님) | `97986a6` | 통과 745, 건너뜀 5, **실패 2**: `TestR21WhatIsLookedAtIsTold`와 `TestR15AFunctionThatCannotFailAsksNothingThatCan`. 그 container에 `go`가 없다(`exec: "go": executable file not found`). 둘은 macOS에서 통과한다 | 134초, 31 |
| 대소문자를 바꾸는 이름의 조합 5,040, macOS | `97986a6` | 끝까지 돌았다. `391b2a3`과 상태 15,120 가운데 15,119가 같고 하나가 다르다: 비밀이 든 파일 둘 가운데 `content.secret`이 어느 쪽에 붙는가다. `d50502a`에서도 하나가 그렇게 달랐고 실행마다 다른 것이다(아래 "리뷰 18차 뒤"의 (4)) | 1,276초, 23에서 55 |
| `go vet`(darwin, linux, windows, freebsd), `gofmt` | `97986a6` | 말이 없다 | |
| `make docs-check`, `registry_rules_check.py`, `conservation_check.py`, `git diff --check` | `97986a6`과 이 기록을 더한 commit | 통과. registry 0, 0 | |

돌리지 않은 것: package 전체의 `-race`, 대소문자를 가르는 macOS volume(그 줄들은 Linux에서 돌았다), `make check`와 통합 시험(CI가 한다), 두 Mac의 측정(R9-M4), Windows와 FreeBSD에서의 실행.

## 소유자 결정 36 뒤에 돌린 것 (`6fc05c8` 뒤의 commit, 2026-12-28)

구현한 agent의 자체 검증이고 **독립 리뷰가 아니다**. [소유자 결정 36](../../audits/2026-12-28_OWNER_DECISION_36.md)을 적으며 제품 code를 두 곳만 바꾸었다: 리뷰 19차(Claude, 새 문맥)의 낮은 지적 L19-1의 수정(`71e516c`)과, 명령의 도움말에 더한 문장(`config resolve`, `config add`). 두 reviewer 가운데 이 둘을 본 이는 없다.

### L19-1: 이름으로 기다리는 directory의 안

(2026-12-28 더함) 아래의 특별한 경우 둘은 `71e516c`의 것이다. 리뷰 19차의 수정이 술어 하나로 바꾸며 없앴고(위), 두 시험은 그대로 통과한다.

`whoWaits`(규칙 A의 물음)는 기다리는 이름이 directory면 directory 자신의 정체만 적었다. 그 안의 파일에 `personal/`의 다른 이름이 있으면 아무도 기다리지 않는 것으로 보여 나갔다. look이 안을 보지 않는 directory가 둘이라 함께 고쳤다: 목록을 읽을 수 없는 것(누구의 이름인지 알 수 없다: 이름이 둘 이상인 변경이 기다린다), 경로의 깊이 한도보다 깊은 것(안의 파일이 기다리는 이름이다).

| 무엇 | 결과 |
|---|---|
| `TestR25NothingGoesOutOfADirectoryThatWaitsByItsName`: 두 종류 × 다시 시작함과 아님, 넷. 합의된 이름과 새 이름을 하나씩 본다 | `6fc05c8`에서 넷 모두 실패: `k.md`와 `new.md`가 묻지 않고 게시되었다. `71e516c`에서 넷 모두 통과 |
| `TestR25WhatWaitsByItsNameKeepsNothingElse`: 파일을 가리키는 link, 없는 것을 가리키는 link, scope 밖을 가리키는 link, directory 자리의 파일 | 두 code에서 통과: 이 수정이 여느 것을 더 붙들지 않는다 |
| 수정을 깨 보기 넷(안을 보지 않는다, 깊이를 보지 않는다, 언제나 안을 센다, link를 따라간다) | 넷 모두 두 시험 가운데 하나가 실패로 알렸다. 넷째는 처음에 살아남아 scope 밖을 가리키는 link의 경우를 더했다 |
| 닿는 시험(`r25_*`, 이름·link·보류·볼 수 없는 것·여느 이름 바꾸기·거절, 구조를 보는 시험) 111개 | 109 PASS, 2 SKIP(대소문자를 가르는 volume이 필요하다), 0 FAIL. 132초. `TestR25AnOrdinaryRenameNeedsNobody`가 든다 |
| `go vet`(darwin, linux, windows, freebsd), `gofmt` | 깨끗하다 |

묻는 것은 바뀐 파일의 이름이 둘 이상일 때뿐이다. package 전체와 `-race`는 이 commit에서 돌리지 않았다: 합친 뒤의 최종 후보에서 돌린 것은 위의 "리뷰 19차"에 있다.

### K. 앞선 build로 돌아가는 절차를 끝까지 (`xbuild/run.sh k`)

결정 36: "이전 버전으로 복구하는 경우 기존 scope와 상태를 보존하고 안전하게 복구할 수 있는 절차와 검증 근거를 유지한다." 절차의 글은 있었고(RECOVERY "Worker를 옛 build로 되돌린다"), 그 부분들을 따로 돌린 기록은 있었지만 **처음부터 끝까지 이어서 돌린 적은 없었다.** 이번에 돌렸고, RECOVERY에 걸음으로 적었다. main `c076783`과 이 build `71e516c`, macOS APFS, 두 build의 code를 부르는 driver다.

시작 일곱: 기다리는 것이 종류마다 하나씩 있는 PC(보류, 충돌, 두 scope의 `uncertain`, 답을 받지 못한 제안. `quiet`), 그리고 이 build가 적용의 여섯 자리(8, 16, 33, 40, 50, 60번째 걸음)에서 멈춘 것. 돌아오는 길 둘(`up`: 이 build가 main의 상태를 이어받는다. `back`: main의 것을 치우고 옆에 둔 것을 되돌린다). 열네 이력, 실행 84번.

| 걸음 | 본 것 |
|---|---|
| 이 build가 journal을 끝내고 기다리는 것을 모두 푼다 | 열네 번 모두: `journal.json`도 `.aeos-tmp`도 없다 |
| 두 scope의 directory와 상태를 통째로 옆으로 옮긴다 | 파일마다 SHA-256을 적었다 |
| main의 build를 같은 state directory로 띄운다 | head를 처음부터 받고(장부 version 2), 사용자가 한 고침과 새 파일을 revision 하나로 게시했다 |
| 이 build로 돌아온다 | 두 길 모두: 이어 받고(장부 version 3) 사용자가 한 일을 revision 하나로 게시했다 |
| 끝에서 견준다 | 게시한 적 없이 없어진 사용자의 내용 0. 옆에 옮긴 것은 파일마다 SHA-256이 그대로다(`back`은 되돌리기 바로 앞에서 견주었다). `analyse_k.py`: "all as expected 0" |

`analyse_k.py`가 틀린 것을 알아보는지도 보았다: 결과 사본을 여섯 가지로 망가뜨려(없어진 내용, 남은 journal, 바뀐 옆의 것 등) 돌렸고 여섯 모두 실패로 알렸다. 처음 돌렸을 때는 113건이 어긋난다고 했는데 확인하는 쪽의 잘못이었다(disk에 놓이지 않는 manifest와, 게시된 뒤 고쳐진 내용을 잃은 것으로 세었다). 고치고 **같은 실행 결과**를 다시 읽은 것이 위의 값이다.

하지 않은 것: 다 풀지 않고 옮긴 것에서 복사해 오는 일은 여기서 돌리지 않았다(`TestR11AScopeSetAsideComesAnewAndOnlyWhatIsCopiedBackIsPublished`가 그 복사를 본다). 두 Mac 사이에서 사람이 손으로 하지 않았다. Linux, Windows, NAS에서 돌리지 않았다.

### A·D·E·F·J를 지금의 두 build로

같은 두 build로 되풀이했다. 실행 280번, 실패한 실행 0.

| 절 | 무엇 | 본 것 |
|---|---|---|
| A | 멈추지 않은 upgrade | main이 이어 간 것과 파일이 모두 같다. main이 지니고 이 build가 버린 칸은 없다 |
| D | 푼 것 없이 main으로 되돌린다 | main은 이 build가 본 scope를 거절한다: 상태와 directory에 아무것도 쓰지 않고, 게시 0. 이 build로 돌아오면 이어 간다. **장부를 버리고 main을 띄우면 main이 `.aeos-tmp` 안의 사용자 내용을 지운다**: RECOVERY가 하지 말라고 적은 그 길이다 |
| E | 이 build가 적용의 58자리에서 멈추고(journal version 5) main을 만난다 | 58 모두: main이 거절하고 아무것도 바꾸지 않으며, 이 build가 돌아와 끝낸다 |
| F | 이 build의 journal 옆에 version 2의 장부를 둔다(손으로) | main이 `the journal is of another version`으로 거절한다. 바뀐 것 0 |
| J | main이 적용의 열한 자리에서 멈추고 이 build로 올린다 | 이 build가 그 scope를 거절하고(directory에 쓰지 않는다. 멈추지 않은 다른 scope의 장부만 올려 쓴다) 게시 0. RECOVERY대로 옮기고 새로 받은 뒤의 파일은 main이 스스로 끝낸 것과 같다. 끝낸 journal만 남은 것(`je`)은 그대로 이어 간다 |

## 리뷰 18차 뒤: 규칙 다섯 (`a532461` 뒤의 commit, 2026-12-28)

구현한 agent의 자체 검증이고 **독립 리뷰가 아니다**. 리뷰 18차(`391b2a3..a532461`): Codex CLI FAIL(high 아홉, medium 넷. high 가운데 R15-H4는 소유자의 결정이 든다), 새 문맥의 Claude FAIL(medium M18-1, low 여섯). [소유자 결정 35](../../audits/2026-12-28_OWNER_DECISION_35.md) ■ 4대로 사례마다 고치지 않고 공통 원인 다섯(A–E)의 규칙을 세운 다음에 만들었다. 규칙, 전제, 지적과 규칙의 대응표는 [ADR-037](../../../docs/adr/ADR-037.md)의 "지금의 규칙 다섯"에 있고, 없어진 규칙의 글은 [RULES_WITHDRAWN.md](RULES_WITHDRAWN.md)로 옮겼다. 이 수정을 본 reviewer는 아직 없고 닫은 finding도 없다.

### commit

| commit | 무엇 | 규칙 |
|---|---|---|
| `6a5be4c`, `b3febe4` | file system에 묻는 일을 `.aeos-tmp` 안에서 하거나 하지 않는다 | D |
| `4e1f113` | 옮기기가 판정하기 전에 권한 bit를 뺀다 | C |
| `293740e` | 두 이름이 한 파일인 revision이 적용된다(리뷰가 낸 것이 아니다) | - |
| `95f92c5` | 명령이 그 경로에 제 파일을 만들고 아무것도 놓아주지 않는다 | B |
| `6c84e2d` | 다른 이름이 기다리는 동안 아무것도 나가지 않는다. 삭제의 규칙 | A |
| `2596c36` | journal이 남아 있으면 status가 언제나 말한다. 보관한 것은 파일마다 | E |
| `dcd02c6` | 두 보고가 재현한 이력 열넷 | - |
| `461cbfb` | ADR, runbook, registry | - |
| `c947c43` | status가 사본이 아닌 보관 이름을 지우는 것이 무슨 뜻인지 말한다(R12-M1). 남은 글의 지적 | E |
| `d50502a` | 표시를 읽는 곳을 `uncertain.go` 하나로 되돌린다. 행동은 같다 | A, 지움 |
| `39bf56e` | test의 도움 함수 하나(`putBack`). 제품 code는 `d50502a`의 것이다 | - |
| `560ab31` | ADR-037의 "늦게 찾는 경우" 1의 글과 test의 주석 하나 | - |

`6c84e2d`만 떼어 돌리면 test 다섯이 실패한다. `TestR21WhatIsLookedAtIsTold`(함수의 목록)와 `TestR21ARemovalWaitsForWhereTheFileIsHeld`의 열한 줄(저절로 끝나는 표시를 풀려고 했다)은 test의 글이고 `2596c36`이 고쳤다. `TestR5S2TheRecordIsAskedInOnePlace`와 `TestR6S9…`의 둘은 표시를 `uncertain.go` 밖에서 읽는다고 잡았고 `d50502a`가 고쳤다. 앞의 둘은 고른 test가 끝나기 전에 commit해서, 뒤의 셋은 고른 test에 그 이름이 없어서 놓쳤다.

### 고치기 전에 실패한 것

- **재현 시험 열넷**(`r25_report18_test.go`): `a532461`에서 열넷 모두 실패, 지금 모두 통과. (2026-12-28 고침) 이것이 R18-H2를 닫지는 못했다: 그 시험은 제 파일을 만들기 **전에** 실패하는 명령만 보았다. 만든 뒤의 실패 둘을 리뷰 19차가 찾았다(위 "리뷰 19차").
- **규칙마다 조합을 훑는 시험**을 `a532461`에서 돌린 것: 규칙 A(`TestR25NothingOfAFileGoesOutWhileAnotherNameOfItWaits`) directory 넷 모두 실패(저마다 48칸), 규칙 C(`TestR25WhatTheUserClosesStaysClosedWhateverComesAfter`) 69줄 가운데 42, 실패하는 물음(`TestR25WhatCannotBeAskedWaits`) 둘 가운데 하나, 두 이름의 revision(`TestR25ARevisionOfTwoNamesOfOneFileIsApplied`) 20줄 가운데 16.
- `a532461`에서도 통과하는 것(지금의 행동을 못 박거나 되살린 것이다): 합치기의 시험(`r25_merge_test.go`), 여느 이름 바꾸기(`r25_rename_test.go`).

### 여느 이름 바꾸기 (`TestR25AnOrdinaryRenameNeedsNobody`)

값의 표는 ADR의 "A, 지움"에 있다. 이력 열넷을 look 1초마다, 그리고 Worker가 꺼진 동안에도 돌린다(스물여덟). `a532461`과 지금은 스물여덟 모두 통과하고 나가는 때가 같다(12초 여섯, 13초 셋. 나머지 다섯은 나갈 것이 없다). main은 나가는 때가 2–3초이고(12초의 안정화가 없다) 하나가 실패한다: 보류된 이름 위로 옮겼다가 look 넷 뒤에 되돌리면 삭제가 나갔다가 다시 나간다. main에서는 도우미 함수를 옮겨 적은 사본에서 돌렸다.

**전보다 명령이 더 드는 것은 하나다**: 게시된 파일을 기다리는 이름(`held back`, `uncertain`)이나 이름으로 보류된 directory 안으로 옮기고 거기 둔다. `a532461`은 `config add <새 이름>` 하나로 둘이 나갔고, 이제 `config resolve --mine <옛 이름>`이 하나 더 든다. 옮긴 뒤 그 파일을 지운 때도 그렇다: 전에는 삭제가 저절로 나갔다.

### 기대가 바뀐 기존 시험

바꾸기 전에 전체를 돌려 실패한 함수는 24개였고 모두 아래에 있다. 규칙으로 설명되지 않는 것은 없었다.

| 시험 | 전의 기대 | 지금 | 규칙 | 사용자가 보는 것 |
|---|---|---|---|---|
| `TestR21ARemovalWaitsForWhereTheFileIsHeld`(90줄), `…OverAConnection`, `…WhileTheHeldFileIsHidden`, `TestR21WhatARemovalWaitsForOverAStart` | 그 이름이 보류인 동안 옛 경로가 `file.moved:<이름>`이다. `add`가 둘 다 보낸다 | look 둘 뒤에 옛 경로가 `uncertain`이다. `add`가 새 이름을, `--mine`이 삭제를 보낸다 | A, 지움 | 명령이 하나 더 들고, 기다림이 그 경로에 있다 |
| `TestR21WhatTheRecordSaysARemovalWaitsFor` | 그 이름이 보류이고 파일이 있을 때만 기다린다 | 그 말에 어떤 이름이 있든 기다린다 | A, 지움 | 없다 |
| `TestR21ARemovalWaitsForAFileThatIsMovedOn`, `TestR22ARemovalWaitsForWhatMayBeTheFile`, `TestR24ARemovalWaitsForWhatWasAnotherFile` | 이름에서 이름으로 따라간다. 의심스러우면 다른 보류 파일을 기다린다 | 시험 하나가 되었다: `TestR22ARemovalWaitsForItsUserWhateverBecomesOfTheFile`, 이력 열여섯(셋의 것과 R17-H4의 것)을 저마다 두 쪽으로 끝낸다 | A, 지움 | 상관없는 파일의 이름이 나오지 않는다 |
| `TestR24ACommandThatCannotLetGoOfAFile` | 여럿 가운데 일부가 더해지고 실패한 것은 look 뒤에 다시 기다린다 | `TestR25ACommandThatFailsChangesNoHold`: 무엇이 실패하든 아무것도 더해지지 않고, 그 뒤에 같은 명령이 된다 | B | 답이 단순하다 |
| `TestR21AddOfTwoNamesOfOneFile`, `TestD31ANewNameOfWhatWaits`(충돌, `uncertain`) | 기다리는 파일의 한 이름만 더하면 거절한다 | 받아들인다. 그 이름이 제 파일이 되고 다른 것은 기다린다 | B | 바로 된다. hard link가 끊어지고 명령이 말한다 |
| `TestR19AFileRemovedElsewhereIsHeldWhateverHidesIt`(들어갈 수 없는 directory의 셋) | 볼 수 없었는데도 `add`가 "added"라고 답한다 | 까닭을 말하며 거절한다 | B | 정직한 거절 하나 |
| `TestR14NoReadingIsForgotten`(한 줄) | 합의된 파일이 그 hard link가 충돌 중인데도 나간다 | 기다린다. 그 뒤의 나이는 전처럼 센다 | A | ADR의 표 17 첫째 줄 |
| `TestD31ADirectoryThatCannotBeListed`, `TestD31WhatKeepsAnApplicationFromEndingIsSaid`(한 줄씩) | 아무도 나열할 수 없는 directory 안의 둘째 이름이 scope를 멈춘다 | 멈추지 않는다: Worker가 그 파일을 지니고 있고 그 이름은 보이는 때에 보류된다. 여전히 멈추는 경우(파일이 그 안에만 있다)는 제 줄이 있다 | A | 덜 기다린다 |
| `TestR22TheQuestionIsAskedInTheStagingDirectoryOrNotAtAll`(넷), `TestD29TheQuestionIsNotAskedThroughALink`, `TestNothingIsDoneThroughALink`(하나), `TestUndoingDoesNotGoThroughALinkedStagingDirectory`, `TestR9AFileSystemThatExchangesNothing…` | 맨 위에서 묻고, `.aeos-tmp`의 자리에 있던 것을 옮겨 둔다 | 묻지 않고 아무것도 건드리지 않는다. 오류와 status가 자리를 말한다. 치우면 이어 한다 | D | 그 숨김 이름에 둔 것을 옮겨야 한다 |
| `TestR14TheStatusSaysWhy…`(둘) | Worker가 이어 할 journal에는 말이 없다 | 언제나 한 줄이 있다 | E | status가 말한다 |
| `TestD31ADirectoryMovedInTheInstantIsSaid`, `TestD31WhatWasAtTheNameOfTheMarkIsSaid`, `TestR24WhatIsCleared…`, `TestR23WhatAStoppedQuestionLeftIsSaidToBeThat`(하나) | 보관한 directory는 한 줄이거나 그 안의 하나다 | 안의 파일마다 제 경로로 말한다 | E | 어느 경우에나 맞는 말이다 |
| `TestR20…`의 "보관한 것의 다른 이름" | 만들어진 시각의 물음이 실패하면 오류다 | 그 물음을 하지 않는다. 시험은 directory를 닫아 같은 것을 본다 | A | 없다 |
| `TestR7…`, `TestR15AFunction…`, `TestR21WhatIsLookedAtIsTold` | 함수의 목록 | 새 함수와 까닭 | - | 없다 |

`uncertain` 표시를 손으로 만들어 넣던 시험 둘(`TestR17…`의 이름의 표, `TestD31…`의 다른 이름의 표)은 표시의 저쪽을 revision의 내용으로 적고 있었다. 적용은 그런 표시를 만들지 않고, 이제 look은 그런 표시를 제 것으로 보고 끝낸다: 실제의 것과 같은 꼴로 고쳤다.

**이름이 없어진 시험이 보던 것이 지금 어디에 있는가.** 이번에 없어진 것은 위의 표가 말하는 넷이다. 18차 리뷰의 Codex §7이 앞의 회차에 없앤 시험 가운데 빠진 것을 물었다:

| 없앤 것 | 지금 |
|---|---|
| `merged_age_test.go`: 쉬는 동안 이름으로 나머지를 쓴다 | `TestR25AHalfThatWasJoinedIsNotPublishedDuringThePause`(2, 8, 11초) |
| 적용의 단계마다 옛 handle로 쓴다 | `TestR25AHalfWrittenOnAtAnyStepOfItsMergeWaits`(Worker가 볼 수 있었던 것이 남는지도 본다) |
| 프로그램이 handle로 이어 쓰고 저장한다 | `TestALimitAHalfGoesOutWhileItsProgramWritesIntoTheFileAMergeTookAway`: R18-M1, 지금의 행동 |
| 충돌한 뒤 정했다 | `TestR25WhatWasDecidedForWaitsItsWholeTime` |
| 두 PC가 한 파일을 고친다 | `TestR25TwoPCsThatChangeOneFileHaveBothChanges` |
| 여러 번의 합치기, 그 사이의 시작 | `TestR22AMergedFileWaitsFromTheMerge`, `TestR22OnlyTheFileBothPCsChangeWaits`(전부터 있었다) |
| 나이를 이어받는 것, 지운 파일을 열어 두는 것, 32개의 한도, 함께 저장한 것 | 되살리지 않았다: 그 규칙이 없다(소유자 결정 32) |
| `quiet_test.go`의 여섯째 시나리오 | 여섯째 줄로 되살렸다: 다른 PC가 그 파일을 1초 간격으로 여섯 번 고친다. 그 마지막 고침부터 재어 30초 |
| `run_test.go`의 같은 파일의 경쟁 | `TestR25AFileThatIsSavedAtEveryLookIsReplacedOnceThatEnds`, 두 scope |

### 무엇이 없어지고 무엇이 새로 생겼는가

**제품 code는 줄지 않았다.** 주석과 빈 줄을 뺀 줄: main `c199249` 19,640, `a532461` 26,927, 지금 26,994(+67). 주석을 넣으면 37,009에서 37,118이다. test code는 1,500줄쯤 늘었다.

| 파일 | 줄 | 무엇 |
|---|---|---|
| `elsewhere.go`, `scan.go`, `uncertain.go` | −25, −8, +9 | 무엇이 다른 이름인지, 삭제가 무엇을 기다리는지, 표시가 언제 끝나는지를 정하는 code |
| `status_kept.go`, `status.go` | −4, +14 | 보관한 것과 막힌 적용의 말. `status.go`의 는 것은 `.aeos-tmp`를 쓸 수 없다는 오류와 남은 journal의 한 줄이다 |
| `manage.go` | +22 | 제 파일을 만드는 것과 볼 수 없는 것을 이름하며 빼는 것 |
| `placement.go` | +14 | 두 이름이 한 파일인 revision(`apart`), staging의 파일에 생긴 둘째 이름, 표시를 먼저 저장하는 순서 |
| `config.go`(명령), `main.go` | +33, +3 | 명령과 status가 하는 말 |
| 그 밖 | +9 | |

- *없어진 구조*: 파일을 이름에서 이름으로 따라가는 것(`heldAt`의 넷째 갈래와 앞의 이름들의 기억), 새 이름과 합의된 경로에 다른 목록을 묻는 것(`sharing`), 적용이 끝날 때 표시하는 둘째 길(`holdElsewhere`), 이름을 놓아주는 것과 그 실패의 처리(`letGo`), 맨 위에서 묻는 길 둘, 만들어진 시각으로 다른 이름을 가르는 것, status가 까닭을 따로 짐작하는 것, 옮겨진 것이 어느 단계인지의 짐작.
- *새 구조*: 물음 하나(`besides`, `whoWaits`), 제 파일을 만드는 것(`separate`. 2026-12-28 고침: 리뷰 19차의 수정이 `release`로 바꾸었다), look이 붙이는 표시와 그것이 끝나는 때, `apart`.
- *저장 형식*: 바뀐 것이 없다.

### 규칙을 깨 보기

규칙마다 제품 code를 한 자리씩 깨고, 이름한 시험이 잡는지 보았다(사본에서).

| 규칙 | 깬 것 | 잡은 시험 | 실패한 줄 |
|---|---|---|---|
| A | 물음의 오류를 "없다"로 읽는다 | `TestR25WhatCannotBeAskedWaits` | 3 |
| A | 합치기가 다른 이름을 묻지 않는다 | `TestR25NothingOfAFileGoesOutWhileAnotherNameOfItWaits`, 재현 시험 둘 | 5 |
| A | 합의된 경로는 보관한 것만 묻는다(전의 예외) | `TestR25NothingOf…`, `TestR25TheFileThatIsReadIsTheOneThatWasAskedOf`, `TestR25WhatCannotBeAskedWaits` | 7 |
| A | look이 읽은 파일이 물은 파일인지 보지 않는다 | `TestR25TheFileThatIsReadIsTheOneThatWasAskedOf` | 2 |
| A | 합치기가 읽은 파일이 물은 파일인지 보지 않는다 | 같다 | 2 |
| A | staging의 파일에 생긴 둘째 이름을 보지 않는다 | `TestD31AnotherNameOfAFileThatWasTakenBack` | 2 |
| A, 지움 | look 하나로 표시한다 | `TestR22ASaveThatMovesTheFileAsideWaitsForNobody`, `TestR22ARemovalWaitsForItsUserWhateverBecomesOfTheFile` | 5 |
| A, 지움 | 표시한 뒤에도 앞의 정체를 기억한다 | `TestR22ARemovalWaitsForItsUserWhateverBecomesOfTheFile` | 4 |
| A, 지움 | `uncertain`인 이름은 기다리는 이름으로 세지 않는다 | `TestR21ARemovalWaitsForWhereTheFileIsHeld`, 재현 시험 | 14 |
| A, 지움 | 되돌린 적용의 파일이 옮겨졌을 때 표시하지 않는다 | `TestR25AStopWhileAMovedVersionIsTakenBack`, `TestR21ARemoval…` | 22 |
| A, 지움 | 표시를 저장하기 전에 Worker의 이름을 만든다 | `TestR25AStopWhileAMovedVersionIsTakenBack` | 12 |
| A, 지움 | look이 어떤 표시든 끝낸다 | `TestD31ANewNameOfWhatWaits` | 2 |
| A, 지움 | look이 제 표시도 끝내지 않는다 | `TestR25AnOrdinaryRenameNeedsNobody`, `TestR21ARemoval…` | 14 |
| B | 장부를 제 파일보다 먼저 고친다 | `TestR25ACommandThatFailsChangesNoHold` | 39 |
| C | 내용이 그대로일 때만 좁힌다 | `TestR25WhatTheUserClosesStaysClosedWhateverComesAfter` | 19 |
| C | 열 수 있는 파일일 때만 좁힌다 | 같다 | 37 |

열여섯 모두 잡혔다. 규칙 D와 E에는 이런 실행이 없다: D는 묻는 자리가 하나라 `TestR22TheQuestionIsAskedInTheStagingDirectoryOrNotAtAll`의 줄이 자리마다 보고, E는 재현 시험과 status의 시험이 말의 글자를 견준다.

첫 실행에서 잡히지 않은 것이 둘 있었고 시험을 고쳤다: 읽은 파일이 물은 파일인지는 look이 `file.changing`이라고 말하는지까지 보고, 이름과 표시의 순서는 이름을 만드는 그때 표시가 disk에 있는지를 본다. 열은 look이 제 표시를 끝내는 것을 넣기 전의 code에서 깼고, 여섯(합치기의 둘, 읽은 파일의 하나, 이름과 표시의 순서, 표시의 끝 둘)은 그 뒤의 code에서 깼다.

### 결함을 찾은 agent의 시험

17·23·24회차의 시험 55개를 규칙 다섯을 넣은 code의 사본에서 돌렸다(저절로 끝나는 표시를 넣기 전이다). 저장소에 두지 않은 시험이다. 실패한 함수는 열셋이고 모두 앞에서도 실패하던 것이다: 아래 "리뷰 17차의 수정"의 목록과, 그 앞의 회차의 `TestR17H_R15H4_UnlistedAndAFileOfTheRevision`(정해지지 않은 이력 3), `TestR17H_R9H2_ADirectoryWithOneFileIsSaidToBeTheFile`.

- *함수 안에서 새로 실패하는 줄은 셋이다.* (1) `TestW23ARemovalWaitsForWhatIsKnownToBeAnother`의 첫 줄(대조): 게시된 `q.md`를 보류된 이름 위로 옮기고 look 둘 뒤에 그 파일을 지웠다. 전에는 삭제가 저절로 나갔고 이제 `--mine`을 기다린다(규칙 A, 지움). (2) `TestW23TheWayOutOfAWaitingRemoval`의 둘째 줄: 기다리던 이름을 지우면 삭제가 나가기를 바란다. 같은 까닭이다. (3) `TestR17H_R9H2…`의 파일 둘인 줄: "directory가 옮겨졌다"는 말을 바란다. 이제 파일마다 말한다(규칙 E).
- *이제 통과하는 줄*: `TestW24AddFailsTwice`, `TestW24TheMovedFileUnderAKnownIdentity`(보류된 이름 위로 복사하고 옮긴 이름을 지웠다), `TestW23TheWayOutOfAWaitingRemoval`의 첫 줄(기다리는 파일의 한 이름만 더한다).
- *전제가 없어진 것*: `TestW23AddOfTwoFailsAtTheSecond`는 `.aeos-kept`에 쓸 수 없으면 명령이 실패하기를 바란다. 이제 명령은 거기에 쓰지 않는다. `TestW24ResolveFailsToLetGo`는 놓아주는 code가 없어 돌리지 않았다.

### 돌린 것

제품 code는 `d50502a`에서 끝났고 아래의 전체 실행은 그 commit의 사본에서 했다. `39bf56e`는 test 도움 함수 하나만 바꾼다: 그것을 쓰는 test 여덟을 `39bf56e`에서 다시 돌렸고 전체를 다시 돌리지는 않았다.

| 실행 | 결과(함수 수) |
|---|---|
| package 전체, 여느 volume(APFS) | 통과 732, 건너뜀 2, 실패 0 |
| package 전체, 대소문자를 가르는 volume | 통과 731, 건너뜀 2, **실패 1**: 아래 (1) |
| package 전체, `-race` | 통과 732, 건너뜀 2, 실패 0, data race 0 |
| package 전체, Linux container(arm64) | 통과 727, 건너뜀 5, **실패 3**: 아래 (2)와 (3) |
| `cmd/worker`, `internal/worker` | 통과 |
| `go vet`(darwin, linux, windows, freebsd) | 말이 없다(`39bf56e`에서도) |
| 대소문자를 바꾸는 이름의 조합 5,040 | 끝까지 돌았다. `391b2a3`과 상태 15,120 가운데 15,119가 같고 하나가 다르다: 아래 (4) |

앞서 `461cbfb`에서 돌린 전체가 구조를 보는 test 셋의 실패를 찾았고(표시를 `uncertain.go` 밖에서 읽는다) 그 고침이 `d50502a`다. 그때의 수는 여느 volume 729·2·3, Linux 725·5·5였다.

- (1) *`TestAChangeSeenAfterALookThatWroteBeginsTheAgeAgain/0`, "published before A came back".* 부하가 70–100인 때의 한 번이다. 그 test만 같은 volume에서 12번(24줄) 되풀이해 모두 통과했다. test는 가운데 글을 쓴 뒤 5초(그 test의 unsure) 안에 A를 되돌려 놓아야 한다. test 쪽을 6초 붙들어 두면 `39bf56e`와 `a532461`에서 두 줄 모두 같은 말로 실패하고, 그때 나간 것은 5.0초 동안 그대로이던 가운데 글이다: 규칙대로다. 실패한 그 실행은 시각을 남기지 않아서 그것이 이 까닭이었다고 증명하지는 못한다. test는 고치지 않았다.
- (2) *`TestR21WhatIsLookedAtIsTold`, `TestR15AFunctionThatCannotFailAsksNothingThatCan`.* 둘은 `go`를 부르고 그 container에는 `go`가 없다. macOS에서는 통과한다.
- (3) *`TestR11AHalfThatWasReadAsSomethingElseDidNotStay/by_a_glance`.* 이 수정에서 생긴 것이 아니다: 같은 container에서 `a532461`은 300번 가운데 1번, `d50502a`는 60번 가운데 1번과 300번 가운데 0번 실패했다. 시각을 찍어 2,500번 돌리면 25번 실패하고, 마지막 쓰기가 앞의 쓰기와 file system 시계의 같은 눈금에 든 것이 바로 그 25번이다. 한 눈금 안의 두 쓰기를 가르는 것은 없다(ADR-034 한계 1). ADR-037의 "늦게 찾는 경우" 1은 ext4에서 그것이 "사실상 없다"고 적었고, 맞지 않아서 고쳤다. `39bf56e`의 commit 글이 "ADR-037 C"라고 부른 것이 이것이다. `39bf56e`가 도움 함수를 고쳐 시각이 달라질 때까지 다시 쓴다: 그 줄은 2,500번 모두 통과했다. 그 함수를 쓰는 test 여덟은 `39bf56e`에서 macOS 2번, Linux 3번 모두 통과했다.
- (4) *조합 하나의 이유.* 비밀이 든 파일 둘(`Dir/k.md`, `Dir/v.md`)이 함께 거부될 때 `content.secret`이 어느 쪽에 붙는가가 다르다. 그 조합만 여덟 번씩 되풀이하면 두 code 모두 두 답을 낸다(지금 7 대 1, `391b2a3` 6 대 2): 실행마다 다른 것이고 이 수정의 것이 아니다. 끝 상태는 같다. 이 조합은 이유의 code와 내용을 견주고 status의 문장은 견주지 않는다.

기록의 검사: `registry_rules_check.py` 0, `conservation_check.py` 0, `validate_bundle.py` PASS, `make docs-check` 통과, `git diff --check` 말이 없다.

### 하지 않은 것, 못 박지 않은 것

- 두 Mac의 측정(R9-M4). 제품의 상수로 재는 시간. `make check`와 통합 test. 진짜 hard link 없는 file system(link의 실패를 흉내 냈다). Windows와 FreeBSD에서의 실행(`go vet`만).
- 번호를 다시 쓰는 file system(ext4)에서 한계 29 (나)를 새 code로 다시 돌리지 않았다.
- 23의 표의 이력 가운데 7만 test로 못 박혀 있다. 나머지는 막는 code가 없고, BL-296이 고치기 전에 실패하는 test를 먼저 둔다.

## 리뷰 17차의 수정 (`391b2a3` 뒤의 commit, 2026-12-28)

구현한 agent의 자체 검증이고 **독립 리뷰가 아니다**. 리뷰 17차: Codex CLI FAIL, 새 문맥의 Claude PASS(low 넷). 규칙은 [ADR-037](../../../docs/adr/ADR-037.md)의 "리뷰 17차의 수정"에, 새로 묻는 것은 그 문서의 12의 끝 (다)와 17·24·25, 그리고 22와 23의 남은 것에 있다. 22와 23의 나머지는 [소유자 결정 32](../../audits/2026-12-28_OWNER_DECISION_32.md)가 정했다: 아래 "소유자 결정 32의 조건". 이 수정을 본 reviewer는 아직 없고, 닫은 finding도 없다.

### finding마다: `391b2a3`에서의 실패, commit, test

"`391b2a3`에서"는 새 test를 그 commit의 사본에 넣어 두 volume(여느 APFS, 대소문자를 가르는 APFS image)에서 돌린 것이다. 재현은 대부분 결함을 찾은 agent의 것을 이 package의 꼴로 옮긴 것이다.

| finding | `391b2a3`에서 | commit | test |
|---|---|---|---|
| R17-H2, R16-M3 | 가르는 volume에서 "목록을 읽을 수 없다"의 칸 모두와 충돌의 칸이 실패 | `7de0588` | `TestR22ADirectoryRenamedByCaseThatCannotBeListed`, `TestR22AConflictInADirectoryRenamedByCaseThatCannotBeListed` |
| R15-H4 (나열된 이름) | 두 volume에서 "첫 look 동안 없었다"의 여섯 칸이 실패 | `7de0588` | `TestR22WhatIsAwayDuringTheFirstLookIsHeld`, `TestR22WhatGoesWhileItsDirectoryIsWalkedStaysHeld` |
| R16-H1 | 네 칸 모두 실패 | `ae6a22e` | `TestR22ARevisionIsRecordedWithTheOtherSideOfItsConflicts` |
| R17-H1 | 여섯 칸 모두 실패 | `e62ef40` | `TestR22ASaveDuringResolveIsNotReplaced` |
| R9-H3 | 권한의 조합 가운데 11칸, 멈춤의 100칸 가운데 44칸이 실패 | `3336a6a` | `TestR22AMoveOnlyTakesPermissionsAway`, `TestR22AStopAtTheExchangeOpensNothing`, `TestR22ASaveThatGoesBackIsNotOpened` |
| R17-H5 | 세 칸 실패(물음이 맨 위에 있다) | `e74f5d7` | `TestR22TheQuestionIsAskedInTheStagingDirectory`. 틈은 닫히지 않았고 결함을 찾은 agent의 시험은 여전히 그 파일을 잃는다: 자리가 `.aeos-tmp` 안일 뿐이다 |
| R15-H5 | 이름만 한 번 바꾼 두 칸을 뺀 나머지, link를 만들 수 없는 여섯 칸, "사본이 아니다"가 실패 | `f07b57c` | `TestR22ATakenBackFileIsKnownUnderEveryName`, `TestR22WhereNoNameCanBeKeptNothingIsSent`, `TestR22TheOtherNameIsNoCopy`, `TestR22AStopWhileTheNameIsKept` |
| R17-H4 | 두 칸 실패 | `2be9bc3` | `TestR22ARemovalWaitsForWhatMayBeTheFile` |
| R14-H3 | "사본이 없고, 고쳤고, 멈추지 않았다"의 칸이 실패 | `b5a2a6b` | `TestR22AnEditIsKeptWithoutTheCopyOfIt` |
| R17-H3 | 두 칸 실패 | `1422af2` | `TestR22AddOfAFileAddsNothingOfTheDirectoryThatWasThere` |
| R17-M1 | panic | `2c9ced4` | `TestR22WhatWasRemovedCannotBeLookedAt` |
| R9-H2 | 글의 test라 돌리지 않았다 | `29d4851` | `cmd/worker/main_test.go` |
| R12-M1 | `where.json`이 없을 때의 침묵과 journal의 말 둘이 실패 | `7cc0350` | `r21_said_test.go`, `r8_begun_test.go` |
| R9-M3 | code와 함께 없어졌다. 되돌린 뒤의 규칙을 말하는 test가 없어 더했다: 앞 head에서 실패 | `fb86cbf`, `3e7783c` | `TestR22AMergedFileWaitsFromTheMerge` |
| special mode의 fixture (Codex, low) | 구현한 agent의 PC에서는 실패하지 않는다. test가 bit를 받았는지 먼저 묻는다 | `9858e1d` | `TestD31AFileKeepsItsPermissions` |
| R17-M2, L17-2, 기록 | — | 이 기록의 commit | — |
| R9-M4 | 두 Mac의 측정이다. **하지 않았다** | — | — |

**위의 규칙들을 다시 찾아본 뒤의 여섯** (2026-12-28 추가). 결함을 찾은 agent가 `18d4cc6`에서 찾았다. 그것은 리뷰가 아니다. "전에"는 새 test를 고치기 바로 전의 code에 넣어 돌린 것이다.

| 무엇 | 전에 | commit | test |
|---|---|---|---|
| 실패한 `config add`·`--mine`이 이미 놓았다 | "장부를 적지 못한다"의 네 칸과 "이름 하나를 놓지 못한다"의 두 칸(파일이 여럿인 것)이 실패. 나머지 여섯 칸은 전에도 통과한다 | `91c3790` | `TestR23ACommandThatFailsLetsGoOfNothing` |
| 합의된 파일의 고침이 `uncertain`이 된다 | "제자리에서"의 네 칸이 실패. rename으로 저장한 것과, look보다 먼저 고친 것(기다린다)은 전에도 통과한다. 적용이 거듭 실패한 경우는 `3124dde`에서도 실패했다: 구현한 agent가 뒤에 찾았다 | `3124dde`, `82be60c` | `TestR23AFileThatWasAgreedIsEditedAsAny`, `TestR23AFileTakenBackBeforeTheLastIsLetGoOfToo` |
| status가 Worker의 이름을 지워도 되는 것에 센다 | 실패 | `705cd32` | `TestR22TheOtherNameIsNoCopy`(더했다), `TestDescribeKept` |
| 멈춘 물음이 남긴 것을 사용자의 것이라 한다 | 결함을 찾은 agent의 시험이 실패했다. 이 test는 새 칸(`Taken.Asked`)을 보므로 전의 code에서는 돌지 않는다 | `fd404ae` | `TestR23WhatAStoppedQuestionLeftIsSaidToBeThat`, `TestDescribeKept` |
| 다른 파일인 줄 아는 것을 삭제가 기다린다 | 다섯 칸 가운데 두 칸이 실패(보류된 파일의 hard link, 대소문자만 바꾼 보류된 파일). 나머지 세 칸은 전에도 통과한다. 정체 번호만 보게 바꾼 code에서는 그 하나가 실패한다 | `77d04a4` | `TestR23ARemovalWaitsForNoFileKnownToBeAnother` |
| 돌아가는 저장이 아무도 닫지 않은 bit를 잃는다 | 75칸 가운데 15칸 실패. 닫힌 것을 보지 않게 바꾼 code와, Worker가 스스로 뺀 것을 잊게 바꾼 code에서도 실패한다 | `e9d6297` | `TestR23ASaveThatGoesBackKeepsItsPermissions` |
| (고치지 않았다: 한계 37) 읽을 수 없는 `D`가 `d/k.md`의 삭제를 붙든다 | 가르는 volume에서만 돈다. 지금의 행동과 푸는 길 둘을 본다 | `b2c8c38` | `TestR23AnUnlistedNeighbourKeepsARemovalBack` |

**그 여섯을 거두거나 좁힌 것** (2026-12-28 추가). 같은 agent가 `4aa8f46`에서 그 여섯의 수정을 다시 보았다(리뷰가 아니다). 저마다 겨눈 것은 닫았고, `18d4cc6`에서 맞던 것 여섯을 깨뜨렸다: 증명하지 않는 표시를 보고 bit, 보류, 기다림을 놓았다. 그래서 위의 표에서 `91c3790`은 절반만, `3124dde`·`82be60c`·`77d04a4`·`e9d6297`은 하나도 남지 않았다. 까닭과 남는 한계는 ADR의 "리뷰 17차의 수정" 12다. 제품 code는 `4aa8f46`보다 74줄 적다(더한 51, 뺀 125. 주석과 빈 줄을 빼면 52줄 적다). "전에"는 새 test를 바로 앞 commit의 code에서 돌린 것이다.

| 무엇이 깨졌는가 | 전에 | commit | test |
|---|---|---|---|
| 이미 0600인 파일을 저장하고 다시 닫았는데 열린 채 돌아갔다(`e9d6297`) | 100칸 가운데 15칸 실패. 그 가운데 넷이 사용자가 닫은 파일이 열려 있는 것이다. 나머지 열하나는 아무도 닫지 않은 것이고, 이제 거기서도 bit를 잃는다(한계 31) | `bb0c148` | `TestR24ASaveThatGoesBackIsClosedAsTheWorkersFileIs` |
| 아무도 더하지 않은 둘째 이름이 나갔고, 사용자의 것으로 보관한 directory에서 파일이 빠졌고, look마다 보관 directory를 다 훑었다(`3124dde`, `82be60c`) | 열두 칸 가운데 넷이 실패, 나머지 두 test도 실패. 보관한 파일이 22,000개일 때 look 하나가 결함을 찾은 agent의 측정에서 2.4초, 다시 재니 1.8–1.9초였고, 지금은 1 ms가 안 된다(같은 시험, 다섯 번 가운데 가장 짧은 것) | `175d2ba` | `TestR24AFileThatWasAgreedWaitsForItsUser`, `TestR24AFileTakenBackBeforeTheLastWaitsToo`, `TestR24NoLookLetsGo` |
| 파일 여럿의 `config add`가 실패한 뒤 둘째 적기도 실패하면, 더하지 않았다고 한 파일이 나갔다. 오류가 시키는 대로 바로 다시 한 `--mine`은 거절되었다(`91c3790`의 절반) | 열두 칸 가운데 넷이 실패("이름 하나를 놓지 못한다"). `18d4cc6`에서는 "장부를 적지 못한다"의 네 칸도 실패한다 | `472b890` | `TestR24ACommandThatCannotLetGoOfAFile` |
| 옮긴 파일을 전부터 보류이던 파일 위로 복사하면 삭제가 혼자 나갔다(`77d04a4`) | 스물네 칸 가운데 열여덟이 실패. "내용이 옛 경로의 revision의 것이면 기다린다"만 더한 code에서는 열둘이 실패하고, 그 가운데 여섯이 고친 뒤에 복사한 것이다: 그래서 조건을 더하지 않고 거두었다 | `6bb44e1` | `TestR24ARemovalWaitsForWhatWasAnotherFile` |
| 멈춘 물음이 남긴 것처럼 보이는 파일에 누가 쓴 것을 "사용자의 것이 아니고 지워도 된다"고 했다(`fd404ae`) | 글을 보는 test가 실패 | `1c649df` | `TestDescribeKept`, `TestR23WhatAStoppedQuestionLeftIsSaidToBeThat`(한 갈래 더했다) |
| 다른 이름이 밖에만 있는 파일에도 directory 안에 있다고 하고 `config add`를 시켰다(`705cd32`) | 글을 보는 test가 실패. 사실을 보는 test는 전에도 통과한다 | `29e7771` | `TestDescribeKept`, `TestR24TheOtherNameIsOutside` |

main(`c199249`)에서 돌려 본 것: 합의된 파일의 고침은 나간다(그 앞에 파일 자체가 묻지 않고 나갔다). 옮긴 파일을 보류된 파일 위로 복사한 다섯 이력에서 모두 삭제가 혼자 나간다. 이미 0600인 열쇠 파일의 저장은 닫힌 채다.

**기대를 바꾼 전의 test.** 느슨하게 한 것인지 볼 수 있게 적는다.

- `d31_names_test.go`: 되돌린 적용의 파일의 hard link에 하는 `config add`가 거절에서 받음으로(`f07b57c`).
- `review3_test.go` `TestR3CodexH5bACommandThatEndsUncertainIsMarked`: 멈추는 자리가 지우기에서 보관하는 옮기기로. 꺼낸 파일이 남는 것을 더 묻는다(`b5a2a6b`).
- `r8_begun_test.go`, `config_resolve_test.go`, `main_test.go`: 바뀐 글(`7cc0350`, `29d4851`).
- `r7_struct_test.go`: `uncertain`을 적는 함수의 이름. `r15_struct_test.go`: 실패할 수 있는 자리 둘(`7d9f13c`, `f07b57c`).
- `r17_probe_test.go`와 물음의 test들: 물음이 서는 자리(`e74f5d7`).
- `r21_struct_test.go`: `survey`를 "목록이다. 이름마다 따로 본다"에 더했다가(`3124dde`) 뺐다(`175d2ba`). `r15_struct_test.go`에 더한 한 줄(`47502a9`)도 뺐다(`472b890`).
- **거꾸로 돌린 것 넷.** 규칙을 거두었으므로 묻는 것이 반대가 되었고, 이름도 바꾸었다. `TestR23ASaveThatGoesBackKeepsItsPermissions` → `TestR24ASaveThatGoesBackIsClosedAsTheWorkersFileIs`(전의 것은 열린 열쇠를 바르다고 적고 있었다). `TestR23AFileThatWasAgreedIsEditedAsAny`, `TestR23AFileTakenBackBeforeTheLastIsLetGoOfToo` → `TestR24AFileThatWasAgreedWaitsForItsUser`, `TestR24AFileTakenBackBeforeTheLastWaitsToo`(푸는 길도 본다). `TestR23ARemovalWaitsForNoFileKnownToBeAnother` → `TestR24ARemovalWaitsForWhatWasAnotherFile`(푸는 길 셋도 본다).
- **일부를 바꾼 것 하나.** `TestR23ACommandThatFailsLetsGoOfNothing` → `TestR24ACommandThatCannotLetGoOfAFile`: 장부를 적지 못한 것과 사이에 멈춘 것은 그대로 묻고, 이름 하나를 놓지 못한 것은 나머지가 더해지기를 묻는다.
- `run_test.go` `TestAnApplicationThatFailsIsTriedAtTheInterval`: 저장하는 파일을 바꾸었다(`5a60218`, 아래).

**가끔 실패하던 test의 원인** (`5a60218`). `TestAnApplicationThatFailsIsTriedAtTheInterval`은 Worker가 look을 하게 하려고 `shared/team.md`의 시각을 20 ms마다 바꾸면서, 바로 그 파일의 새 revision 셋이 놓이기를 20초 기다렸다. 읽은 때와 맞바꾸는 때 사이에 바뀐 파일은 놓이지 않는다(`apply.changed_meanwhile`): 제품이 그래야 하는 것이고 결함이 아니다. 그 사이에 journal의 flush가 있어, flush가 20 ms쯤 걸리면 test가 다음 revision을 게시하느라 멈춘 틈에 든 맞바꾸기만 성공한다. 읽기와 맞바꾸기 사이를 120 ms 늘린 사본에서 그렇게 보았다: 시각을 바꾸는 세 번의 실행에서 64번 가운데 60번이 거절되었고 놓인 넷의 그 사이에는 시각을 바꾼 일이 없었다. 시각을 바꾸지 않은 실행에서는 5번이 모두 놓였다.

- 그렇게 늘리면 전의 test는 네 번 가운데 세 번 실패하고(남은 하나는 20초가 끝나기 전에 셋째가 놓였다), 새 test는 네 번 모두 통과했다. 앞의 네 번 가운데 셋은 시각을 적는 줄을 더한 사본이다.
- 새 test는 `shared/`의 다른 파일, revision이 바꾸지 않는 것을 저장한다. 기다리는 20초, 간격, 단언은 그대로다.
- 이 test가 막으려던 결함(실패한 head를 look마다 다시 시도한다)을 code에 넣으면 새 test도 전의 test도 실패한다: 두 번씩, 시도 사이가 0.53–0.56초였다(적어도 0.8초여야 한다).
- 가르는 volume에서 번갈아 열두 번씩(부하 24–46): 둘 다 실패 0. 걸린 시간은 전의 것이 7.7–24.2초, 새것이 7.7–12.9초다.

**지우는 동안의 status** (2026-12-28 추가). `config status`는 보관 directory의 이름을 나열하고 하나씩 묻는다. 사용자가 그 사이에 지우면, 묻는 때 이미 없는 것을 "보관한 것"으로 말했다. 이제 묻는 때 없는 것은 말하지 않는다. **없다는 답이 아닌 오류는 전과 같이 말한다**(R17-M1, R12-M1): 들어갈 수 없는 directory는 그 이름으로 나온다. `TestR24WhatIsClearedWhileItIsReadIsNotListed`는 그 순간을 이음매(`keptAsks`)로 정확히 만든다: 지운 아홉 자리는 이음매만 더한 전의 code에서 모두 실패하고, 들어갈 수 없게 한 여섯 자리는 전에도 통과한다. 우연히 실패하던 `TestR22WhatWasRemovedCannotBeLookedAt`은 바꾸지 않았고, 새 test와 함께 200번씩 macOS와 Linux container에서 실패 0이다.

### 무엇을 돌렸는가

| code | 무엇 | 결과 |
|---|---|---|
| `7cc0350` | 전체, 여느 volume | 하나 실패, 나머지 통과. 실패한 것은 `TestTheStoreTakesWhatAWorkerSends`이고 돌린 방법의 것이다: test binary를 바로 띄워, version 관리 도구의 대리 실행 파일로 부른 gitleaks가 그 test의 환경에서 끝나지 않았다. 진짜 실행 파일의 자리를 PATH에 주면 같은 binary로 통과하고, `go test`로도 통과한다 |
| `7cc0350` | 전체, 가르는 volume | 위의 하나와 **넷이 더 실패**, 나머지 통과. 넷은 `TestAChangeSeenAfterALookThatWroteBeginsTheAgeAgain`, `TestR10WhatIsMadeAnewWhereTheWorkerCreatedStays`, `TestR3CodexH2bASaveRightBeforeTheWithdrawal`, `TestR10ASaveAtAPathTheWorkerHadNotComeToIsOrdinaryAfterASecondStop`이다. 하나는 `git …: exec: WaitDelay expired before I/O complete`를 말한다(바쁜 PC에서 나는 것, `repo.go`의 `saidNo`). 끝날 무렵 부하는 35–60이었고 container의 실행과 네 OS의 vet이 함께 돌았다. 같은 binary로 같은 volume에서 그 넷을 세 번씩: 모두 통과. 나머지 셋의 원인도 부하로 보지만 증명한 것은 아니다. 그래서 `566faed`에서 전체를 한 번 더 돌렸다(아래) |
| `566faed` | 전체, 여느 volume | 통과 696, 건너뜀 1, 실패 0 |
| `566faed` | 전체, 가르는 volume | 통과 694, 건너뜀 2, **실패 1**: `TestAnApplicationThatFailsIsTriedAtTheInterval`("three shared revisions … did not happen within 20s"). 부하는 60–130이었다(다른 일도 이 PC에서 돌았다). 앞의 넷은 이번에 모두 통과했다. 이 하나를 같은 volume에서 다시 돌렸다: 부하 40–76에서 다섯 번에 한 번 실패했고, 그 뒤 `391b2a3`과 번갈아 열두 번씩(부하 14–34)은 **`391b2a3`이 한 번 실패**, 지금 것이 0번이다. 그 뒤로 다시 나오지 않았다(혼자 스무 번 남짓, 여덟을 한꺼번에 세 차례). 곧 이 수정이 낸 것이 아니라 전부터 드물게 실패하는 test다. (2026-12-28 고침) 원인은 뒤에 찾았고 test를 고쳤다: 위 "가끔 실패하던 test의 원인" |
| `18d4cc6` | `go build ./...`, `go vet ./...` 네 OS × tag 둘, `cmd/worker` 전체, `scripts/validate_bundle.py`, `scripts/test_pr_audit.py`(66) | 통과. `566faed` 뒤에 code는 주석 하나(`kept.go`)만 바뀌었다 |
| `18d4cc6` | `registry_rules_check.py`, `conservation_check.py` | 앞의 것은 R01만 건다: BL-286이 다른 branch의 것이라 번호가 하나 빈다. 뒤의 것은 0 |
| `9858e1d` | 전체, Linux arm64 container(ext4 volume, root가 아닌 계정) | 통과 690, 건너뜀 5, 실패 2. 실패한 둘은 앞의 head에서처럼 container에 `go`가 없어서다(`TestR15AFunctionThatCannotFailAsksNothingThatCan`, `TestR21WhatIsLookedAtIsTold`). 둘은 macOS에서 linux의 파일도 본다 |
| `9858e1d` | `go build ./...`, `go vet ./...` darwin·linux·windows·freebsd, 저마다 `integration` tag 없이와 있이 | 깨끗하다 |
| `9858e1d` | `cmd/worker` 전체, `scripts/validate_bundle.py` | 통과 |
| `b2c8c38` | 전체, 여느 volume | 통과 701, 건너뜀 2, **실패 1**: `TestR15AFunctionThatCannotFailAsksNothingThatCan`. `91c3790`이 더한 미뤄 둔 함수의 rename이 그 test의 목록에 없었다. 그 오류는 잃지 않는다(`letGo`가 돌려주는 오류에 더한다): 목록에 까닭을 적었고 제품은 바꾸지 않았다(`47502a9`). 부하 20–119 |
| `b2c8c38` | 전체, 가르는 volume | 통과 701, 건너뜀 2, 실패 1(같은 것). 가끔 실패하던 test는 두 volume에서 통과했다(8.8초, 15.4초) |
| `47502a9` | 위의 하나와 `TestR23`으로 시작하는 것 모두, 두 volume | 통과. 한계 37의 test는 여느 volume에서 건너뛴다 |
| `47502a9` | `go build ./...`, `go vet ./...` 네 OS × tag 둘, `cmd/worker` 전체 | 통과 |
| `4aa8f46` | `scripts/validate_bundle.py`, `scripts/test_pr_audit.py`(66), `registry_rules_check.py`, `conservation_check.py` | 앞의 둘은 통과. 뒤의 둘은 `18d4cc6`의 줄과 같다 |
| `29e7771` | 전체, 여느 volume과 가르는 volume, 한 번씩 | 저마다 통과 704, 건너뜀 2, 실패 0. 부하 26–108. 그 뒤에 제품 code가 한 번 더 바뀌었다: `d29406a`, `config status`가 보관 directory를 나열하는 함수 하나(위 "지우는 동안의 status") |
| `29e7771` | `-race`로 이 묶음이 닿은 test(`TestR23`·`TestR24` 모두, `TestR22`의 권한·삭제·이름 다섯, 가끔 실패하던 것), 두 volume | 통과(15, 가르지 않는 volume에서 한계 37의 것 하나는 건너뛴다). data race 0 |
| `29e7771` | `go build ./...`, `go vet ./...` 네 OS × tag 둘, `cmd/worker` 전체 | 통과 |
| `29e7771` | `TestR22`·`TestR23`·`TestR24`와 `TestR21ARemoval`로 시작하는 것, Linux arm64 container(root가 아닌 계정) | **하나 실패**, 나머지 통과: `TestR22WhatWasRemovedCannotBeLookedAt`의 "cleared away meanwhile". 이 묶음이 낸 것이 아니다: 그것만 마흔 번씩 돌리니 `18d4cc6`에서 두 번, `29e7771`에서 세 번 실패했다. 보관 directory를 지우는 바로 그 순간에 `config status`를 부르면 없어진 `removed`를 "보관한 directory" 한 줄로 말한다. 잃는 것은 없다. 뒤에 고쳤다: 아래 "지우는 동안의 status" |
| `29e7771` | 결함을 찾은 agent의 r23·r24 시험, 두 volume | 거둔 것이 닿은 줄은 바라던 대로다. 여전히 실패하는 줄과 까닭은 아래 |
| `d29406a` | `TestR22WhatWasRemovedCannotBeLookedAt`와 `TestR24WhatIsClearedWhileItIsReadIsNotListed`를 200번씩, macOS와 Linux arm64 container | 실패 0 |
| `d29406a` | status, 보관, 구조의 test와 `TestD31`·`TestR14`·`TestR15`·`TestR20`·`TestR21`·`TestR23`·`TestR24`로 시작하는 것, 여느 volume. `cmd/worker` 전체 | 통과. `-race` 없이 전체를 돌린 것은 이 code에 없다. `-race`로 돌린 것은 아래 `19c808a`의 줄이다 |
| `19c808a`(`main` c076783을 합친 것. `main`은 code를 가져오지 않는다) | `go build ./...`, `go vet ./...`, `make docs-check`, `registry_rules_check.py`, `conservation_check.py`, 두 부모에 대한 `git diff --check` | 통과. 규칙 검사가 건 것 0(R01의 예외 29개: BL-286이 아직 없다) |
| `19c808a` | 전체, `-race`, 여느 volume. 부하 10에서 250까지(리뷰 둘이 같은 PC에서 돌았다) | **실패**: 통과 673, 건너뜀 2, 실패 32, data race **1**. 31은 그 race 하나 때문이다: Go는 race를 본 순간에 돌고 있던 test를 모두 실패로 센다. race는 test의 것이다(아래). 나머지 하나는 `TestRunPublishesWhatIsDoneBesideWhatIsNot`이고 시간이다: 3초 안이어야 할 게시가 3.04초였다. 그것만 `-race`로 여섯 번: 모두 통과 |
| `e420ab9` | 전체, `-race` | **돌리지 않았다**: 시작했다가 멈췄고 세지 않는다. 18차 리뷰 뒤에 제품 code가 바뀌므로 마지막 후보에서 처음부터 한 번 돌린다 |
| `19c808a` | 이름의 조합 5,040가지, 여섯을 나란히, 32분 | 상태 15,120개가 `391b2a3`의 것과 하나하나 같다(다른 것 0, 한쪽에만 있는 것 0). 이 조합에는 거둔 파일, 권한, 실패하는 명령이 없다: `391b2a3` 뒤에 바뀐 것의 증거가 아니라, 이름을 바꾸고 볼 수 없는 경로를 다루는 일이 그대로라는 증거다 |
| 이 기록의 tree | `scripts/validate_bundle.py`, `scripts/test_pr_audit.py`(66), `registry_rules_check.py`, `conservation_check.py` | 앞의 둘은 통과. 뒤의 둘은 `18d4cc6`의 줄과 같다 |

**`-race`가 찾은 하나** (`e420ab9`가 고쳤다. 제품 code는 바뀌지 않았다). `TestAnApplicationThatFailsIsTriedAtTheInterval`은 끝에서 다른 PC가 한 번 보게 하는데, 그때 첫 PC의 Worker는 아직 돌면서 방금 게시한 것을 받는다. 두 PC의 Control Plane은 하나이고(test의 대역 `plane`, map을 함께 쓴다) `Run`이 도는 동안에는 모든 호출이 `served`의 자물쇠를 쥔다. 이 한 번만 쥐지 않아, 두 쪽이 같은 commit의 pack을 만들어 한 map에 썼다. 이제 쥔다. 다른 test에는 그런 곳이 없다.

- *제품에서 날 수 있는가*: 아니다. Worker 하나에 Syncer가 하나이고 한 goroutine이 만들고 돌린다(`internal/worker/config.go`의 `followConfig`). `Once`를 부르는 것은 `Run`뿐이다. 새 연결은 앞의 것이 끝나기를 기다린다. 제품의 source는 상태가 없는 gRPC client다.
- *언제부터*: pack을 처음 받을 때 만들게 한 `eaef322`부터다(test만 바꾼 commit). 두 쪽의 받기를 한 순간에 모은 사본에서 `391b2a3`도 다섯 번에 세 번 race가 나고, main(`c199249`)은 그 순간에 닿은 네 번 모두 나지 않았다(열한 번 가운데 일곱은 부하 때문에 그 전에 시간으로 실패했다).
- *고친 것이 맞는가*: 같은 사본에서 그 test만 `-race`로 고치기 전 열 번에 다섯 번, 고친 뒤 열다섯 번에 0번. 순간을 모으지 않으면 고치기 전에도 여덟 번에 0번이라 그것만으로는 증거가 되지 않는다.

**결함을 찾은 agent의 시험 가운데 여전히 실패하는 줄** (`29e7771`). 저장소에 두지 않은 시험이고, 저마다 까닭이 있다.

- 한계로 남긴 기다림이나 잃음: `TestW23AFileThatIsAgreedNow`와 `TestW23TheRenamingIsUndone`의 "제자리에서"(38), `TestW23ARemovalWaitsForWhatIsKnownToBeAnother`(29), `TestW23ACommonSaveThatGoesBackLosesABit`(31), `TestW24TheMovedFileUnderAKnownIdentity`의 첫 줄(28 (사). main도 같다), `TestW23AnUnlistedNeighbourKeepsADeletionBack`(37, 가르는 volume에서만).
- 규칙이 달라져 시험의 전제가 맞지 않는 것: `TestW23AddOfTwoFailsAtTheSecond`와 `TestW24AddFailsTwice`는 하나를 놓지 못하면 아무것도 더하지 않기를 바란다. `TestW24ResolveFailsToLetGo`의 첫 줄은 look 없이 바로 다시 한다: 오류가 이제 look 뒤에 하라고 말한다. `TestW23TheWayOutOfAWaitingRemoval`의 첫 줄은 hard link의 이름 하나만 더한다: 거절하며 둘을 함께 적으라고 말한다. `TestW24ALeftoverSomebodyWroteInto`와 `TestW24TheOtherNameIsOutside`는 status의 칸을 보고, 바뀐 것은 글이다.
- 전부터 알던 것: `TestW23TheKeptDirectoryIsClearedMeanwhile`(사용자가 보관 directory를 비웠다), `TestW23TheWayOutOfAnAgreedFile`의 둘째 줄(이름을 지워도 붙은 표시는 남는다), `TestR17H_R17H3`의 두 줄(ADR의 23의 표에 있는 정해지지 않은 이력).

- **돌리지 않은 것**: race를 고친 뒤의 전체 `-race`(마지막 후보에서 돌린다), 제품의 상수로 재는 시간, 두 Mac의 측정, `make check`와 통합 test, 진짜 hard link 없는 file system(link의 실패를 흉내 냈다), Windows와 FreeBSD에서의 실행(`go vet`만).
- **test가 잡지 못하는 것**: 정해지지 않은 이력 가운데 여섯(ADR의 23의 표에서 7이 아닌 것)은 test로 못 박지 않았다(막는 code가 없다). BL-296이 고치기 전에 실패하는 test를 먼저 둔다. 첫 look의 나열 순간에 없던 이름(한계 35)도 그렇다. 적용을 되돌릴 때 돌아가는 파일이 아무도 닫지 않은 bit를 잃는 것(한계 31)을 따로 보는 test도 없다: 사본에서 한 번씩 재었다. 규칙은 저장이 돌아갈 때와 같은 함수다. 한계 28 (사)도 test로 못 박지 않았다.

### backlog

조정 agent가 번호를 주었고 등록부(`context/BACKLOG.yaml`)에 넣었다. 소유자 결정 32가 바꾼 항목은 [감사](../../audits/2026-12-23_BACKLOG_AUDIT.md)의 "PR #50의 둘째 등록"에 있다.

- **BL-306**: macOS CI에서 이 package가 `go test`의 기본 시한 600초에 가깝다(`61299d9` 584초, `391b2a3` 553.3초).
- **BL-307**: revision 하나에 git process를 여섯 번 띄운다.
- **BL-308**: 밖에서 상한 상태 파일을 다 알아보지 못한다(ADR의 한계 24. 쓸 수 있는 줄이 하나도 없는 log를 넣었다).
- **BL-309**: 여러 PC가 같은 파일을 함께 고치는 동안의 지연(ADR의 22).
- **BL-315**: 거둔 파일이 다시 revision의 파일이 되어도 제자리에서 고친 것이 기다린다(ADR의 한계 38). 감사의 "PR #50의 셋째 등록".

### 소유자 결정 32의 조건

- **22.** 결정의 조건마다 무엇이 보는지는 ADR의 22에 표로 있다. 둘은 보는 test가 없어 더했다(`566faed`, `TestR22OnlyTheFileBothPCsChangeWaits`): 다른 파일이 함께 늦어지지 않는가, 함께 고치기가 끝나면 동기화도 끝나는가. 다른 PC가 그 파일을 5초마다 90초 동안 고치고, 이 PC는 한 번 고치거나 내내 고치며, 끝에 Worker가 그대로 돌거나 다시 시작한다(네 갈래). 옆의 저장과 새 파일은 14초, 지움은 5초 만에 나갔고, 그 파일은 마지막 revision 뒤 14초 안에 나갔다. 지금의 동작을 보는 test라 `391b2a3`에서 실패하는 것이 아니다. 대신 다른 변경을 기다리는 시간의 끝을 없앤 사본에서 네 갈래가 모두 실패한다.
- **22, 확인받지 않은 읽기.** 다른 PC가 그 파일을 쉬지 않고 고치는 동안에는 상한이 없다. 결정이 이것까지 받아들였는지는 18차 리뷰와 함께 소유자에게 묻는다.
- **23.** code와 test는 바뀌지 않았다. (2026-12-28 고침) 결정이 받아들인 것은 보류된 **파일**이 치워졌다가 돌아와 새 파일로 나가는 것과 main과 다른 것 둘이다. 목록을 읽을 수 없던 directory(한계 34)와 다른 PC의 파일을 바꾸는 것(한계 33 (가))은 물음에 없었으므로 뺐다. **정해지지 않은 이력 일곱**은 ADR의 23에 표로 있고 18차 리뷰와 함께 묻는다. 일곱을 main(`c199249`)과 이 branch(`ecddc66`)에서 저마다 돌렸다(여느 volume, 저장소에 두지 않은 시험):

    | 이력 | main | 이 branch | 이 branch, 같은 일을 Worker를 멈추고 |
    |---|---|---|---|
    | 목록을 읽을 수 없던 `d`를 치우고 look 하나, 되돌림 | 안의 파일이 나간다 | 나간다 | 보류 |
    | 같고, 그 사이 다른 directory가 섰다 | 나간다 | 나간다 | 보류 |
    | 같고, 그 사이 파일이 섰다(견주려고) | 나간다 | **보류** | 보류 |
    | 같고, 파일이 서 있거나 비어 있는 동안 다른 PC가 파일 `d`를 게시했다가 지웠다 | 나간다 | 나간다 | 보류 |
    | 다른 PC의 파일 `d`가 자리에 놓였고, 지우고 look 셋 뒤에 되돌림 | 나간다 | 나간다 | 보류 |
    | 같고, 바로 되돌린 뒤 다른 PC가 제 파일을 지운다 | 나간다 | 나간다 | 보류 |
    | `rules`와 `rules/n.md`가 번갈아 섰다 | `n.md`가 나간다 | 나간다 | 보류 |
    | 충돌하던 파일을 두 쪽이 다 지운 뒤 되돌림 | 나간다 | 나간다 | 충돌로 남는다 |
    | 첫 look 동안 밖에 있던 directory가 돌아옴(한계 35) | 나간다 | 나간다 | 보류 |
    | 보류된 `h.md`가 없는 동안 다른 PC가 `h.md`를 게시했고, 되돌린 파일이 그 위에 옴(한계 33 (가)) | 고침으로 나간다. 다른 PC의 내용은 이력에만 | 같다 | 충돌 |
    | 같고, 다른 PC가 제 파일을 다시 지운 뒤 | 나간다 | 나간다(다른 PC의 내용은 `.aeos-kept/removed/`에도) | 보류 |
    | 같고, 다른 PC가 되돌린 순간에 이어서 고쳤다 | 충돌 | 충돌 | 충돌 |

    한계 35는 결함을 찾은 agent가 실제 시간으로도 보았다(이 branch, 두 volume. 파일은 main도). 다른 PC의 파일이 놓인 둘도 그 agent가 먼저 찾았다.
- 결정이 요구한 두 Mac의 측정(일반 저장, 동시 수정, 연속 수정, 대량 변경)은 하지 않았다.

## 소유자 결정 31과 리뷰 16차의 수정 (`7dacec4` 뒤의 commit, 2026-12-27–28)

구현한 agent의 자체 검증이고 **독립 리뷰가 아니다**. 규칙은 [ADR-037](../../../docs/adr/ADR-037.md)의 "소유자 결정 31의 구현"과 "리뷰 16차의 수정"에, 승인을 기다리는 것은 그 문서의 11–22에 있다. 새 저장 형식은 없다. 낸 reviewer가 닫은 것은 아직 없다. X20은 결함을 찾은 agent의 번호다.

### finding마다: 고치기 전, commit, test

| 결함 | 고치기 전 | 제품 | test |
|---|---|---|---|
| R11-H1, R15-H5, R9-H2·H3, M16-1 (결정 31) | `7886e96`: 먼저 연 handle로 지운 파일에 쓴 것이 없어진다. 되돌린 적용의 파일의 hard link와 새 이름이 게시된다. 0600이 0644가 된다 | `a157761`, `35528ec`, `75b8eab` | `8523f67`, `c7a4ec5`: `d31_*_test.go` |
| R14-H3: 고침의 사본이 상했는데 "없다"로 읽어 마지막 고침을 지운다 | `7dacec4`: 고침이 어디에도 없고 journal도 없다 | `4e2de5a`, `d81b7f2` | `985120f`, `b953036` |
| R9-M3: 본 것을 알리지 않는 자리. 다섯이 더 있었다 | 쓰다 만 절반이 4–4.5초 뒤에 게시된다. `ab560c8`에서 macOS의 넷, Linux의 다섯이 실패 | `de7b4c1`, `41bdb9e` | `fab7abe`, `79ca2a6`, `r21_struct_test.go` |
| R16-M1: file system의 물음이 본 것 없이 "한다"고 답하고, 남의 파일을 치운다 | `75b8eab`: 방해한 칸 넷에서 "한다" | `bb2e0f1`, `f85fbf3` | `f8e6282` |
| R16-M2: 할 일이 없는 look이 묻지 않고 쓴다 | bundle을 지우고 저장소를 다시 만든다 | `086733a` | `08bef4e` |
| R15-H4: revision이 보지 않은 이름의 보류를 끝낸다 | 읽을 수 없던 directory의 파일이 묻지 않고 게시된다 | `be5acb7` | 같은 commit: `r21_words_test.go` |
| R16-M3: 대소문자를 가르는 volume에서 철자를 바꾸면 말이 끝난다 | 그런 volume에서만 실패한다 | `cdfe9a5`(승인된 글), `9d0634d`(제안) | 같은 commit, `6a1a9c3` |
| R16-M3의 남은 하나: 같은 look에 다른 PC가 옛 이름을 채운다 | 여섯 칸 가운데 셋, 그런 volume에서만 | `bcda9a4` | `3b1a389` |
| R16-H1: 읽을 수 없는 동안 옛 충돌이 남아 `--theirs`가 파일을 지운다. `resolve`가 보여 준 적 없는 것에 한다 | 낡은 충돌이 남고 파일이 없어진다 | `a5a7b90`, `926da6e`(제안) | 같은 commit: `r21_resolve_test.go` |
| R12-M1: status와 명령의 글 | 다섯 test가 실패 | `c7e3b4d`, `592b05c` | `r21_said_test.go`, `stored_test.go` |
| log가 없는 journal을 "한 일이 없다"로 읽는다(결함을 찾은 agent) | journal이 없어지고 반쯤 적용된 채다 | `d7da2a4` | 같은 commit: `r21_journal_test.go` |
| 나열하는 사이에 없어진 directory가 look을 실패시킨다(`41bdb9e`의 회귀는 그 look이 나이를 모두 끝낸 것이다) | 파일 200개를 걷는 동안 쉬지 않고 만들고 지우면 50번 가운데 20번, 10 ms마다면 103번에 6번, 100 ms마다면 97번에 1번 실패. 고친 뒤 403번에 0번 | `35198cc` | `a63111c`: 둘 다 실패 |
| 실패한 look이 scope의 모든 나이를 끝낸다(`41bdb9e`의 회귀) | 읽지 못하는 파일 하나가 look 열다섯 번 동안 다른 변경을 붙든다 | `ed76a26` | `f7f02de` |
| X20-1: 보류된 이름으로 옮긴 파일의 옛 이름이 지워진다 | 규칙을 끄면 76칸 가운데 72칸이 실패 | `32400de` | `3a131ea`: `r21_moved_test.go` |
| X20-1의 남은 것(결함을 찾은 agent의 M1–M3, M6): 기다린다고 말한 삭제가 Worker를 다시 시작하면 나간다. 옮긴 파일을 고쳤다, 읽을 수 없다, 보류된 directory 안으로 둘을 옮겼다, 옮기기 전에 그 directory를 나열할 수 없었다 | 새 칸 모두 실패 | `8c9de07` | `31c8ff0`, `e8bbb73`: `r21_moved_test.go` |
| 거꾸로(W2, W3, W7): 전부터 있던 같은 내용의 보류 파일이 사용자가 한 삭제를 붙들고, status가 틀린 까닭을 말한다(`32400de`의 회귀) | 새 칸 모두 실패 | `8c9de07` | 같은 commit |
| Linux에서 만들어진 시각을 이름으로 묻는 사이에 없어진 파일을 나이에 알리지 않는다(CI) | 새 칸이 실패 | `9cfefda` | `776da88`: `r21_struct_test.go`, `r14_age_test.go` |
| 기다리는 고침을 다른 PC의 revision과 합치면 12초를 처음부터 다시 센다(지연 측정) | test 여섯이 실패. 제품의 상수로 돌린 두 PC의 test도 30초 안에 끝나지 않는다 | `46aaab7`(**제안**: ADR의 22) | `93df093`, `f930431`: `merged_age_test.go`, `quiet_test.go` |
| `46aaab7`의 회귀: 연 채로 이어 쓰는 프로그램의 절반이 마지막 쓰기에서 1–4초 뒤에 나간다(결함을 찾은 agent의 이력 셋) | 셋 모두 실패. 한계로 적었던 칸을 뒤집은 것 둘, 두 번 합친 것 둘도 실패 | `106e58e`(**제안**: ADR의 22) | `76ac3c6`: `merged_age_test.go` |
| `46aaab7`의 회귀: 치울 때 쓰인 것을 찾았는데 그 look이 실패하면 다음 병합이 나이를 이어받는다(고치다 찾았다) | 새 칸이 실패 | `106e58e` | `76ac3c6` |
| 보류된 파일을 옮기고 그 이름의 directory가 한 look 동안 서 있다가 파일을 되돌리면 묻지 않고 게시된다(결함을 찾은 agent). `a45dd6b`과 `be5acb7`의 회귀다: main은 보류로 남긴다 | 새 test 셋의 칸 51개가 실패 | `d639a04` | 같은 commit: `held_place_test.go` |
| 같은 것, 그 사이 아무것도 없었다. **고치지 않았다**: main도 게시한다(본 예외 둘: ADR의 한계 33 (나), (다)). 규칙 둘을 해 보고 거두었다(ADR의 23) | | `485ff51`과 `df79cb0`을 `5f35b29`와 `2756cc4`가 되돌렸다 | `3d43516`: 한계로 적은 칸, `held_place_test.go` |
| 기다리는 삭제에 대해 status가 아는 것보다 많이 말한다: 옮기지 않은 파일도 "옮겼다"고 한다(ext4에서, 결함을 찾은 agent) | 글의 test를 함께 바꿨다. 기다리는 규칙은 그대로다 | `63c0785` | 같은 commit: `cmd/worker/config_resolve_test.go` |
| X20-2: 나열된 directory가 있는 충돌에 `--mine`을 거절한다(`926da6e`의 회귀). X20-3: 계속 저장되는 파일의 거절이 할 일을 말하지 않는다 | `--mine`이 거절된다 | `32400de` | `3a131ea`: `r21_resolve_test.go` |

- **기록을 바로잡는다.** `f7f02de`의 commit 글은 둘째 test의 칸 셋이 고치기 전에 실패한다고 한다. 돌린 것은 **둘**이었다("nothing"과 "a directory stands at the name of a removed file"). `a63111c`만으로는 windows와 freebsd의 `go vet`이 통과하지 않는다: `35198cc`가 고친다. `a5a7b90`은 대소문자를 가르는 volume에서 test 둘이 실패하는 채로 commit했고 `6a1a9c3`이 test를 고쳤다. `41bdb9e`의 commit 글의 "실패한 훑기는 그 scope의 나이를 끝낸다"는 `ed76a26`이 바꾸었다.

### 고치기 전의 점검 (소유자의 요구 일곱)

1. **원인과 같은 종류.** 뿌리는 넷이다. (가) 본 것과 보지 못한 것을 한 값으로 적었다(R14-H3, R16-M1·M2): package를 훑어 셋을 더 찾았다(`d81b7f2`). (나) 보지 않은 쪽이 장부의 말을 끝냈다(R15-H4, R16-M3, R16-H1): 말마다 끝내는 곳을 하나로 적은 표가 ADR에 있다. (다) 보고도 알리지 않았다(R9-M3): 리뷰마다 하나씩 나온 종류라 길을 하나로 만들고 구조 test를 두었다. (라) **이 묶음의 수정이 여느 행동을 바꾸었다**: `35528ec`가 보류의 까닭을 늘려 X20-1이 나왔고, `926da6e`가 X20-2를, `41bdb9e`가 실패한 look의 회귀 둘을, `32400de`가 W2·W3·W7을 냈다. X20-1은 까닭 하나가 아니라 보류 자체의 규칙으로 고쳤다.
2. **여느 행동에 미치는 것.** ADR "여느 사용에서 달라지는 것"의 표 열두 줄과 결정 31 절의 표 여섯 줄이다.
3. **바뀌는 길.** `survey`가 말을 끝내고 넘긴다. `apply`는 끝내지 않고, 채울 이름의 말만 먼저 넘긴다. journal은 log가 먼저, 머리가 다음이다. 끝내기는 지우는 대신 옮긴다. `resolve`와 `add`는 look이 본 것과 견준 뒤에만 한다.
4. **새 회귀의 위험.** 끝나지 않는 보류와 기다림이다. 끝나는 길을 줄마다 돌렸다: 더한다, 제자리로 돌린다, 지운다(`TestR21ARemovalWaitsForWhereTheFileIsHeld`의 세 끝). 기다리는 삭제에는 언제나 까닭과 이름이 status에 있다.
5. **불변식.** 잃지 않기(I1·I5)는 결정 31의 구현이, 게시(I3)는 2와 5가, 상태(I2)는 status의 글이 닿는다. 되돌리기의 판정(J1–J8, W1–W6)은 바뀌지 않았다.
6. **고치기 전에 실패한 test.** 위의 표다. 합친 고침의 나이(ADR의 22)는 일곱을 따로 보았다: 뿌리는 12초 규칙과 자동 병합이 만나는 자리를 표에 넣지 않은 것이고, 바뀌는 것은 합쳐 놓은 파일의 나이 하나이며, 저장 형식과 놓는 순서는 그대로다. 다시 쓰였을 수 있는 경우마다 칸이 하나씩 있고 모두 새로 센다.
7. **있던 test가 왜 못 보았는가.** 대소문자를 가르는 volume에서 이름의 test가 스스로 건너뛰었다(이제 둘만 건너뛴다). 이름의 조합 5,040가지에는 읽을 수 없던 directory와 보류된 이름으로 옮기는 사건이 없었다. look의 실패는 멈춤과 함께만 넣어 보았지 되풀이하지 않았다. `c7e3b4d` 뒤에 `stored_test.go`를 돌리지 않아 낡은 기대 하나가 `35198cc`의 전체 실행에서야 드러났다. 구조 test는 돌린 OS의 파일만 보았고(이제 둘 다 본다), Linux container에는 `go`가 없어 그 실패가 결함을 가렸다. 기다리는 동안 그 파일의 revision이 오는 일을 시간과 함께 돌린 test가 없었다. 연 handle로 이어 쓰는 칸은 있었지만 "전에도 그랬다"는 한계로 적혀 있었고 앞의 code에 대어 돌려 보지 않았다. 보류된 이름의 test는 자리를 비운 뒤 **돌아오는** 걸음이 없었고, 두 commit이 끝낸 이름의 보류를 옳은 기대로 적어 두었다.

### Mutation

| 묶음 | mutant | 결과 |
|---|---|---|
| 결정 31의 구현 | 21 | `75b8eab`에서 19를 잡았다. 남은 둘은 `c7a4ec5`의 test가 잡는다 |
| 말의 끝, `resolve`, journal, 글, 나이 | 29 | 26을 잡았다. 셋은 build되지 않아 결과가 아니었고, 아래 묶음에서 꼴을 바꿔 다시 했다 |
| 보류된 이름으로 옮긴 파일, `resolve`, 실패한 look | 31 | 28을 잡는다. 처음에 놓친 넷은 더한 test가 잡고(`31c8ff0`이 둘, `e8bbb73`과 `776da88`이 하나씩), build되지 않던 둘은 꼴을 바꿔 다시 했다. 남은 셋: 하나는 같은 code와 같고, 둘은 게시되는 것에 차이가 없다(code를 읽은 판단이다) |
| 다시 시작한 뒤의 규칙(`8c9de07`) | 9 | 8을 잡았다. 남은 하나는 같은 code와 같다(새 보류의 이름을 두 번 적을 뿐이다) |
| 합친 고침의 나이(`46aaab7`) | 14 | 11을 잡는다. 둘은 `f930431`의 칸이 잡는다. 남은 셋: 하나는 같은 code와 같다. 하나는 놓기가 거절된 뒤의 나이인데 그 파일은 어차피 새로 센다(읽은 판단이다). 하나는 여느 파일의 수정 시각 비교 하나를 뺀 것으로, 같은 비교가 네 곳에 있다: 넷을 다 빼면 칸 여섯이 실패한다. 조건 (가)·(나)·(다)는 저마다 잡히는 mutant가 있다 |
| 자리에서 나간 파일을 쥐고 묻는 것(`106e58e`) | 21 | 18을 잡는다. 남은 셋은 게시되는 것에 차이가 없다(code를 읽은 판단이다): 쥔 파일의 수를 "다르다" 대신 "늘었다"로 견주는 것, 크기를 묻는 호출의 오류를 보지 않는 것, 이어받은 나이의 look 번호를 비우는 것 |
| 보류된 이름에 directory가 서 있는 동안(`d639a04`) | 8 | 모두 잡는다. 하나(이름을 두 번 적은 `config add`)를 잡던 칸은 `df79cb0`과 함께 되돌려져 `f3b44f2`가 다시 두었다 |

- **아무 test도 결과로 보지 못하는 것**: macOS에서 `F_FULLFSYNC`를 여느 `fsync`로 바꾸는 것, staging을 만드는 함수 안의 내림 하나. disk의 cache를 비운 것은 전원을 끊어야 보인다.

### test가 덜 하는 것

- 한 build의 test는 이제 대부분 scope의 내림을 **실제로 하지 않는다**(`96c8814`: 내림의 앞뒤 단계와 실패는 그대로 알린다). macOS에서 package의 시간 대부분이 disk의 cache를 비우는 것이었다. `Run`을 그대로 돌리는 test와 내림에서 무엇을 하는 test는 여전히 내린다. **제품에서 내림 하나를 빼면 여전히 잡힌다**: revision의 파일의 내림과 scope directory의 내림을 각각 뺀 mutant가 `c7a4ec5`의 test로 실패한다. 제품이 내림을 빼는 길을 쓰지 않는다는 것은 `TestNoCodeOfTheWorkerLeavesOutAFlush`가 본다.
- 한 process의 test들은 같은 commit과 빈 저장소를 한 번만 만든다(`eaef322`, `ab560c8`). Worker가 받는 것과 하는 일은 같다. 저장소를 스스로 만드는 길은 `TestTheWorkersRepository`가 본다.
- `73fc55a`는 processor가 여덟보다 적으면 나란히 도는 자리를 늘린다. 빼거나 바꾼 test는 없다.

### 결함을 찾은 agent의 점검 (`41bdb9e`에서)

**내가 돌린 것이 아니고 독립 리뷰도 아니다.** 보고에서 옮긴다.

| 무엇 | 결과 |
|---|---|
| 낡은 값: 2,124칸(1,797칸은 `7886e96`에서도) | status나 보고가 낡은 값을 말한 칸 481 → **0**. `resolve`가 전에 하던 일을 거절하는 칸 629. look 하나 뒤에 전에 되던 명령이 거절되는 것은 없다. 남는 것: 충돌이 아닌 고친 파일의 `--theirs`(ADR-016의 글 그대로) |
| 멈춘 뒤 저장된 파일이 상한 것: 1,614칸(1,021칸은 `7886e96`에서도). 제 scope만, 끝까지 돌리지는 않았다 | `kept/`의 사본이 비었거나 잘렸거나 바뀐 것: 고침을 잃은 칸이 저마다 38 → **0**. 사본이 없어진 것: 36(전에는 38). 마지막 사본을 손상이 가져갔다: 그 경로는 충돌과 `uncertain`이다. log가 없어진 것: 어디서나 오류로 멈춘다. **값**: 그 가운데 83칸은 `7886e96`이 스스로 끝냈다 |
| 비었거나 잘린 log, 없어진 머리 | 다른 PC가 앞 revision으로 돌리면 더 새 내용이 다시 나가거나 파일이 다른 PC에서 지워진다. status는 말하지 않는다. 한계다(ADR의 한계 24. 밖의 손상으로만 생긴다는 까닭과 test도 거기 있다) |
| 옮기기 36가지 | 27가지에서 삭제만 나갔다. 보류가 까닭인 것은 X20-1로 고쳤다. 나머지는 main과 같다(ADR의 20) |

### 합친 고침의 나이를 되돌려 보았다 (`46aaab7`)

(2026-12-28 추가) **되돌렸다**: `fb86cbf`과 `3e7783c`가 이 branch에서 둘과 그 test를 거두었다. ADR의 22는 이제 code가 없는 물음이다. 아래는 그 전의 기록이다.

사본에서 `63c0785` 위에 `46aaab7` 하나를 `git revert`했다. 부딪히지 않는다. 제품의 네 파일은 `b423c46`의 것과 한 글자도 다르지 않다. build와 네 OS의 `go vet`이 통과한다. 이웃의 test(아래 표의 것과 같은 이름)를 거기서 돌리면 이 수정의 test 여섯과 두 PC의 test의 새 줄만 고치기 전처럼 실패하고 나머지는 통과한다. 그래서 되돌릴 때는 `f930431`과 `93df093`도 함께 되돌린다.

값은 [ADR-037](../../../docs/adr/ADR-037.md) 결정 C의 "기다리는 동안 다른 PC의 revision과 합친 고침"에 있다: 상수에서 유도한 것과 잰 것을 나누어 적었다. `46aaab7`에서 잰 값도 거기 있다.

**둘을 함께 되돌려 보았다**(`106e58e`과 `46aaab7`, 사본에서 `3d43516` 위에). ADR의 22는 둘에 하나로 답한다. 부딪히지 않는다. 그 뒤 제품에서 `b423c46`과 다른 것은 `d639a04`이 바꾼 `scan.go`, `manage.go`, `status.go`뿐이다. 이 수정의 test(`merged_age_test.go`와 `quiet_test.go`의 새 줄)는 함께 뺀다. `go vet`이 통과한다. 이웃 test는 앞서 `df79cb0` 위에서 같은 것을 되돌리고 돌렸다: 가리지 않는 volume에서 모두 통과(282초).

### 보류된 이름에 파일이 없는 동안 (`d639a04`. `485ff51`과 `df79cb0`은 되돌렸다)

규칙은 ADR의 같은 이름의 절에 있다. 제품은 `d639a04`의 것과 같다(`git diff d639a04 -- cmd internal`에 제품의 파일이 없다). 새 저장 형식은 없다. `TestWhatIsHeldIsTheFileThatWasThere`는 `t.Parallel()` 한 줄 말고 main의 것과 같다.

**기대를 바꾼 전의 test, 하나씩.**

| test | commit | 바꾼 기대 | 까닭 |
|---|---|---|---|
| `TestR15AHeldDirectoryIsWhatIsInIt` (3칸) | `d639a04` | 안의 파일과 함께 directory의 이름도 보류이고 말은 `path.case_conflict`다. 전에는 이름을 놓았다 | 이름의 보류는 나열로 끝나지 않는다 |
| `TestR15WhatIsHeldIsHeldInAnyCase` ("a directory held" 4칸) | `d639a04` | 지금 철자의 이름도 보류다 | 같다 |
| `TestR15WhatStandsAtANameTheRecordKnows` (held, held never seen × a directory) | `d639a04` | 이름이 보류로 남는다. 전에는 끝났다 | 결함 그 자체를 요구하던 칸이다 |
| `TestR21AnUnlistedDirectoryIsHeldThroughRevisions` (7칸) | `d639a04` | `d`와 `d/i.md`가 보류다. 전에는 `d/i.md`만 | 첫째와 같다 |

**이력을 다시 돌렸다** (구현한 agent, 부하가 있는 이 PC).

| 이력 | `106e58e` | `d639a04` |
|---|---|---|
| X17-1 때의 558가지(칸 560). 앞 열과 다른 칸 | | 48: 열은 게시되던 것이 보류로(보류된 파일, 사이에 look 없이 directory, 되돌림), 38은 이름의 줄 하나가 더 있을 뿐이다 |
| 결함을 찾은 agent의 "자리에 다른 것이 있었다" 249가지 가운데 묻지 않고 나간 것 | 65 | 41 |

- **나열하기 전의 directory**(ADR의 한계 34): 처음에 목록을 읽을 수 없던 directory를 한 look 동안 치웠다가 되돌렸다. 그 사이 아무것도 없었거나 다른 directory가 있었으면 main과 지금의 code 모두 게시한다. 파일이 있었으면 main은 게시하고 지금의 code는 보류한다. 다만 그 사이 다른 PC가 그 이름을 썼으면 파일이 있었어도 둘 다 게시할 수 있다: 결함을 찾은 agent의 487칸 가운데 12칸이 그랬고, 구현한 agent는 하나를 돌려 보았다(다른 PC가 그 이름의 파일을 게시했다가 지웠다).

**빈 이름의 보류를 해 보고 거두었다. 배운 것** (구현한 agent. main은 `c199249`. 아래의 이력은 두 volume에서 돌렸고, `W.md`가 나오는 것은 가르는 volume에서만 돌렸다)

- *내용과 정체로 가르는 규칙*(`485ff51`, `df79cb0`): 위의 249가지에서 묻지 않고 나간 것이 41에서 19로 줄었다. 결함을 찾은 agent가 뚫는 이력을 넷 찾았다: 저장, git의 다른 판, look 둘에 걸친 복사, 다른 보류 파일을 그 이름으로 옮긴 것.
- *`config add`까지 보류하는 규칙*(commit하지 않았다): 그 넷을 막는다. 지운 보류 파일 `h.md`의 이름으로 합의된 `q.md`가 온 이력에서 main과 견주었다.

| 이력 | main, `d639a04` | `485ff51` 뒤(`61299d9`) | `config add`까지 보류 |
|---|---|---|---|
| Worker를 끄고 이름을 바꿨다 | 둘이 함께 나간다 | **`q.md`의 지움만** | **지움만** |
| 같다, 고치기도 했다 | 함께 | **지움만** | **지움만** |
| 한 look에 복사하고 지웠다 | 함께 | 함께 | **지움만** |
| 복사하고, look 둘 뒤에 지웠다 | 새 파일이 먼저, 지움이 뒤따른다 | 같다 | **지움만** |
| 고친 것을 그 이름에 저장하고 지웠다, 한 look | 함께 | 함께 | **지움만** |
| 돌고 있는 Worker 앞에서 이름만 바꿨다 | 함께 | 함께 | 둘 다 기다린다(`file.moved:`) |

  첫째와 셋째는 빈 이름에 새로 온 것의 내용도 견주면 닫힐 것으로 보았다(만들지 않았다). 둘째와 다섯째는 내용이 이어지지 않고, 넷째의 사본은 지운 look에 온 것이 아니라 전부터 있던 것이다: 그것으로 닫히지 않는다.
- *main과 다른 것 둘.* 하나, *directory 안의 것도 보류하는 것*(ADR의 한계 33 (다). 결함을 찾은 agent가 `d639a04`을 main과 600가지쯤의 이력에서 견주어 찾았다. 삭제만 나간 것은 없었다고 한다): 보류된 `h.md`를 치운 look에 `h.md/1.md`가 있고, look 여섯, directory를 치우고 look 하나, `h.md`를 되돌리고 look 다섯. main은 둘째 look에 `h.md/1.md`를 묻지 않고 게시하고, 되돌린 `h.md`를 `path.case_conflict`로 남긴다(look 스물 뒤에도). `e747f59`은 `1.md`를 보류하고 `h.md`를 게시한다. `106e58e`도 `h.md`를 게시한다. directory를 본 look이 하나거나, 하나 뒤에 다시 시작하고 하나를 더 보았거나, 빈 이름을 본 look이 둘 또는 다섯이면 main도 게시한다. 빈 이름을 본 look이 없으면 둘 다 보류한다. 여덟 이력을 손으로 옮기는 것과 git branch 셋을 오가는 것으로, 두 volume에서 돌렸고 volume과 방법에 따른 차이는 없었다(`106e58e`은 가리지 않는 volume에서만 돌렸다). 새 칸 `TestAHeldFilePutBackAfterADirectoryWithAFile`은 두 volume에서 열 번씩 통과하고 main에서는 실패한다. `config add`까지 보류하는 시험용 code에서는 `h.md`가 보류로 남는다. 둘, *보류가 다른 철자로 옮겨 가는 것*(ADR의 한계 33 (나)): main만 다르고 `106e58e`, `d639a04`, `61299d9`이 같다. 이 묶음보다 먼저 생긴 것이다. "대소문자만 다른 둘이 함께 있으면 둘 다 기다린다"를 시험용 code로 돌려 보았다: 그 이력은 닫힌다. 그러나 합의된 `q.md`를 `W.md`로 바꾸고 고친 이력과 복사하고 뒤에 지운 이력에서 `q.md`의 지움만 나갔고(main과 `d639a04`은 둘 다 보낸다), `config add W.md`가 다음 look에서 되돌려졌다. 넣지 않았다.

### 두 PC의 test의 새 줄 (`d319be8`)

(2026-12-28 추가) 이 줄은 나이를 이어받는 규칙의 것이라 그 규칙과 함께 거두었다. 아래는 그 전의 기록이다.

`TestTheProductsPaceAcrossTwoPCs`의 "다른 PC가 그 파일을 계속 고친다"는 저장에서 다른 PC까지를 28.1초로 쟀다. 부하 70–90에서 26.05초와 28.98초가 나왔고, 뒤의 것은 실패다. 바쁜 PC 말고 틀린 것은 없었다. 이제 초가 아니라 look으로 판정한다: 저장은, 혼자 나가도 되는 때 뒤에 시작한 첫 look까지는 보내져야 한다. 상수의 28.1초는 올리지 않았고, 이 test가 그것을 재지는 않는다. log는 찾은 때, 보낸 때, 나가도 되는 때, 다른 PC에 닿은 때를 말한다. 다른 줄들은 전처럼 제 한도로 잰다.

| 규칙 | 돌린 수 | 결과 |
|---|---|---|
| 지금 | 10 (그 가운데 8은 test 전체를 여덟 개 한꺼번에), 부하 40–100 | 모두 통과. 찾은 지 14.7–18.2초에 보냈다(나가도 되는 때는 16.5–16.8초) |
| `b423c46`의 규칙 | 4 | 모두 실패: 찾은 지 18.1–20.8초에 시작한 look도 보내지 않았다 |

### CI (`5873919`)

실행 52126940074: **실패.** job 다섯 가운데 셋이 실패했고 원인은 둘이었다. e2e와 compose는 통과했다.

| job | 실패한 것 | 원인 | 고침 |
|---|---|---|---|
| Linux의 go와 통합 | `TestR21WhatIsLookedAtIsTold` | 제품의 결함이다. Linux는 만들어진 시각을 이름으로 묻고, 그 사이에 없어진 파일을 알리지 않았다 | `9cfefda`. test는 이제 어디서 돌리든 두 OS의 파일을 본다(`776da88`) |
| macOS | `TestR21WhatIsAwayWhileItIsListedKeepsItsWord`의 한 칸 | test의 잘못이다. 목록을 읽을 수 없는 directory를 옮기는 것이 그 runner에서 거절된 것으로 보인다. 거절을 넣으면 똑같은 글로 그 칸만 실패한다. **거절되는 것을 본 것은 아니다**: 두 Mac(다른 macOS)에서는 옮겨진다 | `b423c46`. processor 1, 3, 10개로 두 Mac에서 50번씩: 실패 없음. `35198cc`의 고침을 빼면 여전히 실패한다 |

`b423c46`의 CI(실행 52130392178)는 모두 통과했다. macOS runner에서 이 package의 시간은 한 번씩 `7dacec4` 516초, `5873919` 520초, `b423c46` 446초였다(한도 600초).

`63c0785`의 CI(실행 52133694425)도 다섯 job 모두 통과했다. 이 package는 macOS runner에서 438초였다. `61299d9`의 CI(실행 52149649655)도 다섯 job 모두 통과했다. 584초였다: 시한 600초까지 16초다. 줄이는 일은 BL-306이다. (2026-12-28 추가) `391b2a3`의 CI(실행 52158681465)도 다섯 job 모두 통과했다. macOS에서 553.3초, Linux에서 135.5초, 통합 job에서 122.7초였다.

### 무엇을 돌렸는가

이 표의 것은 구현한 agent가 부하가 있는 macOS(APFS)에서 돌렸다. "가르는 volume"은 대소문자를 가르는 APFS image다.

| code | 무엇 | 결과 |
|---|---|---|
| `35198cc` | `TestR21`, `TestR15`, `TestR17`의 이름, `TestR19`와 `TestR14`의 읽기 | 두 volume 모두 통과 |
| `ed76a26` | 나이와 look의 이웃(`TestR7`–`TestR12`, `TestR14`, `TestR15`, `TestR21`, 나이의 test) | 가리지 않는 volume에서 통과, 214초. 가르는 volume에서는 돌리지 않았다 |
| `5873919` | 이 묶음의 이웃(`TestR9`, `TestR10`, `TestR14`–`TestR21`, `TestD29`, `TestD31`, `TestStored`, 이름·충돌·지움·구조의 test) | 가리지 않는 volume: 통과. 가르는 volume: **하나 실패**, 나머지 통과. `TestAFileRenamedToAnotherSpelling/by_a_revision`이 `git rev-list: exec: WaitDelay expired before I/O complete`로 끝났다. git은 잘 끝났는데 그 출력의 끝을 정한 시간 안에 읽지 못했다는 오류다(`repo.go`의 `saidNo`가 적은 것: 바쁜 PC에서 난다. 제품은 look의 오류로 보고 다시 한다). 끝났을 때 부하는 65였다. 같은 binary로 그 test만 같은 volume에서 다섯 번: 모두 통과. 부하 때문으로 보지만 증명한 것은 아니다 |
| `5873919` | `cmd/worker` 전체, `go vet` darwin·linux·windows·freebsd | 통과, 깨끗하다 |
| `8c9de07` | 같은 이웃 | 두 volume 모두 통과. 부하 120이었고, 앞에서 실패한 test도 통과했다 |
| `9cfefda` | `TestR9`, `TestR11`–`TestR14`, `TestR21` | 가리지 않는 volume에서 통과 |
| `46aaab7` | 이웃(`TestR9`–`TestR21`, 나이·병합·충돌·게시·놓기의 test, 제품의 상수로 돌리는 두 PC의 test) | 가리지 않는 volume에서 통과. 끝났을 때 부하 87 |
| `63c0785` | 같은 이웃 | 가르는 volume에서 통과. 돌리는 동안 본 부하는 35–64 |
| `63c0785` | `cmd/worker` 전체, `go vet` darwin·linux·windows·freebsd | 통과, 깨끗하다 |
| `ee0af52` | 같은 이웃과 보류·놓기·`Run`의 test. 두 volume을 차례로, 다른 agent의 실행 없이 | 두 volume 모두 통과. 316초와 302초, 돌리는 동안 본 부하는 11–53 |
| `ee0af52` | `cmd/worker` 전체 | 통과 |
| `ee0af52` | `go vet` darwin·linux·windows·freebsd | 깨끗하다 |
| `3d43516` | 같은 이웃과 보류·놓기·`Run`의 test(제품의 상수로 돌리는 두 PC의 test는 빼고) | 두 volume 모두 통과(차례로 10분과 9분쯤). 다른 agent의 실행과 함께였고, 시작과 끝에 본 부하는 64–139다. 빼 둔 것은 부하가 40 아래일 때 돌린다: `3d43516` 뒤에는 돌리지 않았다 |
| `3d43516` | `cmd/worker` 전체, `go vet` darwin·linux·windows·freebsd | 통과, 깨끗하다 |

`config status`의 침묵(ADR의 한계 26)은 모든 훑기가 실패하게 해서 재었다: status에는 마지막 상태만 있고, 보고는 0건이며, log에만 `a scope was not followed this time`이 있다. 이 test는 저장소에 두지 않았다. Linux에서 UTF-8이 아닌 이름으로 돌린 것은 아니다.

**전체 실행(총괄 agent의 것).** 앞선 head의 것: `35198cc`, 두 번째 Mac: 통과 654, 실패 1(`stored_test.go`의 낡은 기대. `592b05c`가 고쳤다). `-race`: 경합 0. Linux container에서는 구조 test 둘이 `go`가 없어 실패했다(`TestR15AFunctionThatCannotFailAsksNothingThatCan`, `TestR21WhatIsLookedAtIsTold`). `63c0785`(총괄 agent가 알려 준 것): macOS 통과 678, 실패 0. `-race` 통과 678, 실패 0. Linux container에서는 `go`가 없는 같은 둘만 실패. 그 뒤의 code(`8c251e0` 다음부터)의 전체 실행은 이 글을 쓸 때 아직 없다.

**이름의 조합 5,040가지(총괄 agent, `8c9de07`, 두 번째 Mac):** 끝 상태 15,120개를 `7886e96`의 것과 견주었다. head, 이 PC의 파일, 충돌, 보낸 것은 모두 같다. 903개(조합 891가지)가 보류와 까닭의 말에서만 다르다. 그 가운데 12개는 끝까지 그렇다: 목록을 읽을 수 없는 동안 다른 PC가 `Dir/k.md`를 지웠다가 다시 두면 까닭이 없어진 뒤에도 보류로 남고, `config add`가 끝낸다. "말없이 기다린다"로 센 156줄은 저장 중인 파일이고 전과 같다.

돌리지 않은 것: `make check`, `make test-integration`(Docker), Windows와 FreeBSD에서의 실행, NTFS·SMB·NFS, 전원을 끊는 것, 이름의 조합 5,040가지(`8c9de07` 뒤의 code에서), 두 Mac 사이의 지연(이 code에서), 지움 1,900개와 되돌리기 뒤의 훑기의 시간(부하가 없는 Mac에서), Linux에서 "옮긴 뒤에 썼다"의 어림.

### backlog로 간 낮은 것

(2026-12-28 추가) 위에서부터 BL-303, BL-301, BL-304, BL-305, BL-296, BL-304다.

- 모든 look이 실패할 때 `config status`가 그것을 말하지 않는다(새 저장 칸이 든다). 그다음으로, Linux에서 UTF-8이 아닌 이름의 directory 하나가 scope 전체를 멈춘다. ADR의 한계 26.
- 보류된 이름으로 옮긴 파일의 옛 이름의 삭제가 그래도 나가는 때 다섯: 옮긴 것을 아무 look도 보지 못한 셋(멈춘 동안 옮기고 고쳤다, 멈춘 동안 전부터 보류이던 이름 위로 옮겼다, rename으로 저장한 파일을 다음 look 전에 옮겼다), 더한 뒤 규칙이 거절하는 이름, 목록을 읽을 수 없는 채인 directory 안. main과 같다. ADR의 한계 28.
- 목록을 읽을 수 없는 동안 다른 PC가 지웠다가 다시 둔 파일이 까닭이 없어진 뒤에도 보류로 남는다. `config add`가 끝낸다(위의 12개).
- 지운 파일의 번호를 다음 파일에 주는 file system(ext4)에서, 보류된 이름에 새로 저장한 파일이 지운 파일로 보여 그 삭제가 끝없이 기다린다. 잃는 것은 없다. ADR의 한계 29 (나). 결함을 찾은 agent가 말한 고침: 보류된 파일이 만들어진 때가 옛 이름의 파일의 마지막으로 안 inode 변경 시각보다 뒤면 다른 파일이다. 회귀 test로 쓸 것은 그 agent의 `x36_inode_test.go`다. 규칙을 닫은 뒤라 지금은 고치지 않았다.
- 보류된 파일이 한 look 동안 자리를 비웠다가 돌아오면 묻지 않고 게시된다. 본 예외 둘을 빼면 main과 같다(한계 33 (나), (다)). 낮은 것이 아니다: 소유자에게 묻는다(ADR의 23, 한계 33과 34. BL-296).
- 링크가 가려진 동안의 `config add`는 link가 없어지고 파일이 돌아올 때 듣는 동의다.

## 윗자리가 directory가 아닌 이름, 맞바꾸지 않는 file system, status의 말 (X17·X18, 2026-12-27)

구현한 agent의 자체 검증이고 **독립 리뷰가 아니다**. 규칙은 [ADR-037](../../../docs/adr/ADR-037.md) "윗자리가 directory가 아닌 이름"과 "리뷰 9차"의 C, 남긴 것은 20이다. 새 저장 형식은 없다.

| 결함 | 고치기 전 | 제품 | test |
|---|---|---|---|
| X17-3: 보류되었거나 거절된 파일의 윗 directory를 link나 파일로 바꾸면 look마다 실패하고 그 scope를 따르지 않는다 | 처음의 15칸 가운데 12칸이 실패 | `bbbb5b8` | `228fff1`, `14f3cf0`, `fea762b`: `TestR17AKnownNameBelowWhatIsNoDirectory` |
| X17-2: FAT32가 맞바꾸기에 "했다"고 답하고 다른 일을 한다. 그 scope는 거절되지 않고 look마다 directory를 남긴다 | 여섯 칸 가운데 셋, scope 두 칸 모두 실패 | `3462d55` | `228fff1`: `r17_probe_test.go` |
| X17-1: 보류된 이름을 다른 PC가 더했다가 지우면 보류가 잊힌다 | `9c755cb`와 main도 같다 | `7886e96`: link나 파일이 가리고 있던 경우. 가린 것 없이 치웠다가 되돌린 보류 파일은 전부터의 규칙대로 게시된다(ADR의 20). (2026-12-28 추가) ADR의 23이 묻는다 | `6622935` |
| X18-2: 다른 PC가 지운 파일이 link나 파일 뒤에서 돌아오면 묻지 않고 다시 게시된다 | 108칸 가운데 72칸, 288칸의 표에서 `personal/`의 "지웠다", 기대를 뒤집은 test의 세 칸이 실패. `9c755cb`와 main도 같다 | `7886e96` | `6622935`: `r19_hidden_test.go`, `r17_name_test.go` |
| X18-1: scope directory 자체의 자리에 link나 파일이 있으면 status가 아무 말도 하지 않는다 | 18칸 모두 실패 | `76568ac` | `e038dd8`: `r18_dir_test.go`, `config_directory_test.go` |

### X17-3: 고치기 전의 점검

test 일부와 몇 줄의 수정은 같은 종류를 모두 보기 전에 commit했다(`bbbb5b8`). 아래 점검과 표는 그 뒤에 했고 제품을 더 고칠 것은 나오지 않았다.

- *원인과 같은 종류*: 이 묶음의 원칙 "실패한 look은 값이 아니라 오류다"를 답인 것에도 적용했다. 길에 directory가 아닌 것이 있어 그 이름을 볼 수 없다는 것은 답이다. 이름을 묻는 자리를 모두 읽었다(ADR의 표). 길을 보지 않고 묻던 것은 `survey`의 directory 물음과 `unreadable`이고, 뒤엣것은 기다리는 쪽으로만 틀려 그대로 두었다. **이 판단은 모자랐다**: 그 물음은 link 뒤의 파일을 "거기 파일이 없다"로 답했고, 그것이 아래 X18-2다.
- *여느 행동에 미치는 것*: 길이 모두 directory이면 아무것도 바뀌지 않는다. 길에 다른 것이 있는 칸에서만 다르다(아래 표).
- *바뀌는 길*: `survey`에서 보류되었거나 거절된 이름의 directory 물음 하나. `onTheWay`를 먼저 부른다. 새 전이는 없다.
- *새 회귀의 위험*: 놓지 못한 파일의 말이 끝나지 않는 것. 끝나는 길을 돌려 보았다: 서 있는 것을 지우기, 그 자리에 진짜 directory를 만들기, `config add <파일>`. link와 파일에서 모두 끝난다.
- *불변식*: I2(상태), I3(게시). I1, I4, I5에는 닿지 않는다.
- *고치기 전에 실패한 test*: 위의 표. 288칸의 표는 역사 여섯에 담겨 있고, `ec19b0b`에서 `personal/`의 둘이 실패한다(look이 처음 실패한 곳에서 멈춘다).
- *5,040가지와 처음의 56칸이 왜 못 보았는가*: 파일의 **이름**에 link나 directory를 두는 것은 있었지만, 그 **위의 directory**를 다른 것으로 바꾸는 사건이 어느 역사에도 없었다. 역사를 섞는 test의 사건에도 없었다.

장부의 말 × 두 scope × 서 있는 것 열하나 × 깊이 둘 × 사건 열(다른 PC의 일, `config resolve`·`add`, 적용의 네 자리에서 멈춤) × look의 앞뒤를 모두 돌렸다(저장소에 두지 않은 test, macOS, Mac 2). 세 build 모두 4,004칸 가운데 3,993칸을 판정했다. 나머지 열하나는 test 자신의 rename이 실패한 것이다.

| | `9c755cb` | `ec19b0b` | `bbbb5b8` |
|---|---|---|---|
| look이 실패한다(멈춤이 없는 칸) | 0 | **248** | 0 |
| 멈춘 뒤의 복구가 기다린다 | 100 | 100 | 100 |
| 치웠다가 되돌린 파일이 새 파일로 게시된다: 윗자리가 비어 있었다 | 55 | 55 | 55 |
| 같은 것: 그동안 다른 PC가 더했다가(또는 지니고 있다가) 지웠다 | 96 | 76 | 72 |
| 같은 것: 다른 PC는 그 파일에 아무것도 하지 않았다 | 36 | 12 | **0** |

- **248칸의 실패는 모두 이 묶음의 회귀다**(`a45dd6b`). `ec19b0b`와 `bbbb5b8`이 다른 것은 294칸이고, 나머지 46칸은 link가 같은 이름의 directory로 이어질 때 말이 버려진 것이다. 보류의 24칸은 회귀이고, 거절의 22칸은 `9c755cb`도 거절을 잊었다.
- `9c755cb`의 36칸과 96칸 가운데 24칸은 거절된 파일의 말을 잊은 것으로, 이 묶음이 앞서 고친 것이다. `bbbb5b8`이 앞의 두 build보다 나쁜 칸은 없다.
- 남은 55칸은 전부터의 규칙이다(가린 것 없이 치운 파일을 되돌려 두면 새 파일이다). 72칸은 그때 같은 규칙으로 보았는데 **잘못 본 것이다**: 가려져 있던 동안 다른 PC가 지운 파일이다(X17-1과 X18-2). `7886e96`에서 0이다(아래).
- 복구의 100칸은 옮기기 도중에 멈춘 뒤 그 directory가 없거나 바뀌었거나 닫힌 것이다. 같은 directory를 돌려주는 64칸을 따로 돌렸다(62칸을 판정했고 둘은 test 자신의 rename이 실패했다): 모두 look이 이어지고 journal이 남지 않는다. 옮긴 directory가 돌아오기 전에 look이 실패했던 열두 칸은 경로가 표시되어 `config resolve`가 든다. `9c755cb`와 같다.

### X17-2: 고치기 전의 점검

- *원인과 같은 종류*: 물음은 두 파일의 identity로 답을 읽었고, 어느 답에도 맞지 않는 것을 "누가 건드렸다"로 보았다. FAT32에서는 맞바꾸기가 한 파일로 다른 파일을 대신하고, 남은 파일의 identity도 달라진다. 같은 까닭으로 치우기도 제 파일을 알아보지 못했다. 맞바꾸기의 "했다"를 확인 없이 읽는 곳은 이 물음뿐이다: 놓기는 옮긴 뒤에 나온 것을 다시 본다(소유자 결정 28).
- *여느 행동에 미치는 것*: 맞바꾸기를 하는 file system의 답은 같다. 물음마다 두 파일에 26바이트를 쓰고 읽는다.
- *바뀌는 길*: 답 없음 가운데 하나가 "못 한다"가 된다. 그 뒤(기억하기, 거절, 말하기)는 있던 길이다. 치우기는 물음이 쓴 글이 그대로 든 파일을 지운다.
- *새 회귀의 위험*: 맞바꾸기를 하는 file system을 거절하는 것(맞바꾼 바로 뒤에 누가 물음의 `a`만 지울 때 하나. ADR), 남의 것을 지우는 것(글이 다르면 남긴다: `TestR9WhatIsWrittenIntoAFileOfTheQuestionIsNotDeleted`와 여섯 칸이 본다).
- *불변식*: I4(소유). I4는 "적어 둔 identity와 내용으로" 제 것임을 안다고 말하고, 물음의 파일은 이제 내용만으로 안다: Worker가 물을 때마다 새로 만들고 아무 데도 적지 않는 무작위 글이고, 제 directory 안의 제 이름 셋에서만 지운다. identity는 FAT32에서 바뀌므로 증거가 되지 못한다. ADR의 "리뷰 9차" C에 적었다. 거절 뒤에 아무것도 하지 않는 것은 소유자 결정 29의 4번이고 그 code는 그대로다.
- *고치기 전에 실패한 test*: 위의 표.
- *있던 test가 왜 못 잡았는가*: 물음의 test는 맞바꾸기가 오류를 내는 것만 만들어 보았다. 진짜 FAT에는 한 번도 돌리지 않았고, 문서가 그렇다고 적고 있었다.

macOS에 disk image로 붙인 volume에서 물음을 200번씩 했다. image는 떼었다.

| | 고치기 전(`ec19b0b`) | 고친 뒤(`3462d55`) |
|---|---|---|
| FAT32 | 답 없음 200, 남은 이름 400, 12.4 ms | 거절 200, 남은 이름 0, 17.3 ms |
| exFAT | 거절 200, 0, 8.5 ms | 같다, 8.5 ms |
| APFS | 한다 200, 0, 0.42–0.51 ms | 한다 200, 0, 0.89–1.09 ms(directory마다 한 번) |

결함을 찾은 agent의 test(진짜 Worker를 60초 돌린다)를 내가 고친 code에서 돌렸다: FAT32와 exFAT 모두 거절되고 남은 이름이 없다. **보지 않은 것**: SMB, NFS, FUSE, NTFS, Linux의 vfat, 가득 찬 disk에서의 물음(글을 쓰지 못하면 답이 없는 것이다).

### X18-1: scope directory의 자리에 link나 파일이 있을 때의 status

결함을 찾은 agent가 `fea762b`에서 찾았다(main도 같다). 사용자가 `personal/`을 다른 disk로 옮기고 link를 두면 look은 옳게 실패하는데 status는 `revision 1 (4 files)`만 말했다.

- *원인과 같은 종류*: `refusedDir`는 directory가 아닌 것이 있음을 보았지만, 남은 journal이 없으면 아무 말도 돌려주지 않았다. 같은 종류를 명령에서 찾았다: journal이 남아 있으면 `add`·`resolve`·`diff`가 "Worker를 돌리면 되돌린다"고 말했고, Worker는 거기서 아무것도 하지 않는다.
- 함께 고친 말 하나(`b0e2059`): `config resolve --mine`이 status가 적지 않는 `held`를 보라고 했다. 이제 status의 말을 그대로 옮긴다. runbook의 같은 잘못은 `bf67260`에서 고쳤고, 다른 message와 runbook을 한 번 훑어 더 없음을 보았다.
- *여느 행동에 미치는 것*: 없다. directory가 있거나 아무것도 없으면 전과 같은 말이다. sync 자체의 code는 그대로다.
- *바뀌는 길*: `status`·`config status`의 `NOT SYNCED` 줄 하나, 세 명령의 거절하는 말.
- *새 회귀의 위험*: 처음 시작을 거절로 말하는 것(여섯 칸이 본다). 끝나지 않은 적용의 줄이 가려지는 것(여섯 칸이 본다).
- *불변식*: 닿지 않는다. 저장하는 것도, Control Plane에 보고하는 것도 바뀌지 않는다.
- *고치기 전에 실패한 test*: `e038dd8`의 18칸(link, 끊긴 link, 파일 × 두 scope × 따른 뒤·journal이 남음·따른 적 없음)과 진짜 명령을 부르는 test 하나.
- *있던 test가 왜 못 잡았는가*: `TestR15TheStatusOfAScopeWithoutItsDirectory`가 이 자리를 지났고, journal이 없으면 "아무 말도 없다"를 바른 답으로 적어 두었다.

### X18-2: 고치기 전의 점검

결함을 찾은 agent가 `cf0acc1`에서 찾았다. **새 행동이고 제안이며 승인되지 않았다**(ADR-037의 17).

- *원인과 같은 종류*: 지운 파일을 보류하는 규칙이 "볼 수 없다"를 무엇 때문인가로 갈랐다. 권한과 읽기 한도는 보류했고 link와 파일은 "파일이 없다"로 보았다. 같은 종류가 셋 더 있었다: `d/w.md` 자체의 자리에 둔 link, 다른 PC가 먼저 고치고 다음 revision에서 지운 것(고친 순간 "놓지 못했다"가 되어 앞에 있었다는 말이 없어진다), X17-1. 놓인 적이 있는 파일로 좁힌 시험용 code에서는 뒤의 둘이 남았다. 그래서 놓인 적을 묻지 않는다.
- *여느 행동에 미치는 것*: 가린 것이 없으면 아무것도 바뀌지 않는다. 가린 것이 있을 때 달라지는 것과 그대로인 것은 ADR의 표에 있고, 사용자가 치르는 값 둘도 거기 있다.
- *바뀌는 길*: `plan`에서 "다른 PC가 지웠고 이 PC에서는 볼 수 없다"일 때 묻는 것 하나(`unreadable`이 `hides`가 되었다). 답이 "가린다"이면 있던 길로 보류된다. 새 전이도 새 조건도 새 저장 형식도 없다.
- *새 회귀의 위험*: (1) 끝나지 않는 보류. 가린 것이 없어지고 파일이 없으면, directory가 그 파일 없이 돌아오면, `config add`로 끝나는 것을 54칸이 본다. 가린 것이 계속 있으면 status의 한 줄이 남는다: 그대로 두기로 했다(ADR). (2) 파일의 자리에 directory를 만들었을 때 그 안의 새 파일이 기다리는 것. `TestR19ADirectoryInTheFilesPlaceHidesNothing`이 본다. (3) 충돌과 거절의 말이 없어지는 것. 288칸의 표와 아래 4,004칸이 본다.
- *불변식*: I2(상태), I3(게시). I1, I4, I5에는 닿지 않는다.
- *고치기 전에 실패한 test*: 위의 표.
- *있던 test가 왜 못 잡았는가*: **보고도 잘못 읽었다.** 이름 바꾸기의 조합 5,040가지가 285번 "지운 것이 다시 게시되었다"고 말했고, 나는 판정의 잘못으로 적었다. 4,004칸의 표에서도 72칸을 "전부터의 규칙"으로 적었다. 그 밑에는 test 하나가 있었다: `TestR15WhatIsNoFileIsNotHeldForOneRemovedThere`가 이 행동을 바른 답으로 요구했다. 288칸의 표에는 가렸던 directory를 되돌려 놓는 걸음이 있었지만, 다른 PC가 지운 경우를 "지운 뒤에 둔 것은 새 파일"이라고 적고 판정에서 뺐다.

**기대를 뒤집은 test 둘.** 리뷰하는 이가 하나씩 보아야 한다.

| test | 전에 요구한 것 | 지금 요구하는 것 | 까닭 |
|---|---|---|---|
| `TestR15WhatIsNoFileIsNotHeldForOneRemovedThere` → `TestR15WhatIsMadeWhereAnUnseenFileWasRemovedWaits` | 지워진 이름에 보류가 없고, link를 치운 뒤 거기 만든 파일은 곧 게시된다 | 그 이름은 보류이고, 거기 만든 파일은 `config add` 뒤에 게시된다 | 새로 만든 파일과 돌아온 파일을 구별할 수 없다 |
| `TestNothingIsDoneThroughALink`, "a directory of the revision replaced by a link" | "동기화 안 됨"이 둘 | 셋 | link 뒤에서 지워진 파일이 사용자를 기다린다. 그 test의 다른 요구(link를 거쳐 쓰거나 지우지 않는다, 게시하지 않는다)는 그대로다 |

위의 4,004칸을 `b0e2059`와 고친 code(commit 직전. 제품의 code는 `7886e96`과 같다)에서 돌려 칸마다 견주었다(판정한 3,993칸, macOS, Mac 2).

| 달라진 196칸. 모두 `personal/`이고, 모두 다른 PC가 지웠고, 모두 윗 directory의 자리에 link나 파일이 있었다 | 칸 |
|---|---|
| 다시 게시되던 파일이 보류된다 | 144(72칸은 표가 앞서 표시한 것, 72칸은 그대로이거나 고친 파일과 답을 받지 못한 파일이라 표시하지 않던 것) |
| 거절된 파일의 status가 거절의 까닭 대신 보류를 말한다. 두 build 모두 게시하지 않는다 | 24 |
| directory의 자리에 둔 파일이 그동안 게시되어, 되돌린 directory와 이름을 다툰다: 그 안의 파일의 까닭이 `path.case_conflict`(거절된 파일이면 거절의 까닭)에서 보류로 바뀐다. 두 build 모두 게시하지 않는다 | 28 |

- 나빠진 칸은 없다: 새로 생긴 잘못(유실, 묻지 않은 게시, 되살아난 지움, 지움만 나감, 실패하는 look)이 하나도 없다.
- 사용자의 파일이 있었던 적이 없는데 기다리게 된 칸은 이 표에 없다(칸마다 파일이 하나 있다). 108칸의 표에는 여섯이 있다: 다른 PC가 더했다가 지운 이름에 사용자가 새 파일을 만든 것 × 가리는 것 여섯. 그 가운데 읽을 수 없는 것 둘은 전에도 보류였다.
- 결함을 찾은 agent의 `TestX18Back`: "다른 PC가 지운다"의 여섯 줄이 모두 보류로 끝난다. `TestX17D1`: link의 두 줄이 이제 보류로 남고, 가린 것 없이 치운 세 줄은 전과 같이 게시된다.

### 결함을 찾은 agent의 점검 (`ec19b0b`에서)

**내가 돌린 것이 아니고 독립 리뷰도 아니다.** 보고에서 옮긴다. 새로 나온 것은 X17-1과 X17-2뿐이다.

| 무엇 | 결과 |
|---|---|
| 보류된 경로의 조합 | 1,470 가운데 있을 수 있는 750을 모두 돌렸다: X17-1뿐 |
| call 하나의 실패 | 731곳, 2,818번 가운데 2,810번이 끝났고 결함 0. 여덟은 test 자신의 것 |
| runbook을 진짜 binary로 글자대로 따르기 | 73줄 가운데 71줄이 적힌 대로 끝난다. 둘은 X17-2 |
| 여느 사용 | 역사 42개를 실제 Worker 둘로 main과 나란히, 264번: 35개는 끝이 같고 일곱은 다를 수 있다. 그 일곱과 시간은 ADR의 "main과 견줘 사용자에게 달라지는 것"에 있다 |

- **덮지 않은 것**: 답을 받지 못한 제안에 대한 runbook의 줄, 만든 시각을 주지 않는 file system, scope 안에 붙인 volume, 서버 쪽의 실패와 rollback, 쓰는 도중에 build를 바꾸는 것, ADR의 "끝내는 길"을 하나씩 따라 해 보는 것. git을 부르는 곳은 자리마다 처음과 마지막 call만 실패시켰다. Linux, Windows, SMB, NFS에서는 하지 않았다.
- **X17-3은 이 점검이 아니라 X17-1의 수정을 해 보다가 나왔다.**

### 결함을 찾은 agent의 점검 (`fea762b`와 `cf0acc1`에서)

**내가 돌린 것이 아니고 독립 리뷰도 아니다.** 보고에서 옮긴다. 새로 나온 것은 X18-1과 X18-2뿐이다.

| 무엇 | 결과 |
|---|---|
| X17-3을 그 agent의 역사로(`fea762b`) | 2,040개(장부의 말 열셋, 꼴 여섯, 다른 PC가 한 일 다섯, 두 scope, 한 단계나 두 단계 위, 다시 시작이 있거나 없거나): scope가 멈추지 않고 잃는 것이 없다. X18-2뿐 |
| X17-2를 진짜 FAT32와 exFAT에서 | 거절된다. look 열다섯 번과 status 열 번 뒤에 남은 이름 0 |
| X18-1을 진짜 binary로(`cf0acc1`) | 24칸, 그 가운데 열둘은 둘째 volume에서 |
| 어느 묶음에도 없던 꼴 | 32줄, 그리고 진짜 volume을 떼었다 되돌리기: revision에서 지워진 것이 없다 |

- **덮지 않은 것**: 내려받지 않은 iCloud 파일, SMB와 NFS, Windows, 그리고 이 꼴들을 Linux에서.

### backlog로 간 낮은 것

(2026-12-28 추가) 1은 BL-300, 2·3·12·13은 BL-294, 4는 BL-295, 5·7·8은 BL-293, 6은 BL-296, 9는 BL-291, 10·11은 BL-297, 14는 BL-298, 15는 BL-299다.

1. `.state.json.*` 임시 기록을 지우지 못하면 남는다.
2. 파일이 같은 이름의 directory로, 또는 그 반대로 한 번에 바뀌면 사용자를 기다린다(main도 같다).
3. 파일이 directory에 자리를 내주는 적용 도중에 멈추면 빈 directory가 남을 수 있다.
4. `ß`·`ﬁ`처럼 대소문자보다 더 다른 철자의 이름(ADR의 20).
5. 충돌이 말하는 "이 PC의 내용"이 낡은 채 남는다(ADR의 20).
6. 보류된 파일을 가리는 것 없이 한 look 동안 치웠다가 되돌리면 묻지 않고 게시된다(전부터의 규칙. X17-1에서 남은 것이다. ADR의 20). (2026-12-27 추가) 충돌하던 파일을 치웠다가 되돌린 것도 이 규칙이다.
7. scope directory의 자리에 link나 파일이 있을 때 Control Plane에 가는 보고는 `failed=false`이고 까닭이 없다(main도 같다. status는 위 X18-1로 고쳤다).
8. 보고는 맞는데 status가 말하지 않는 것 둘: Finder에서 잠근 파일(`apply.failed`), 사용자의 파일이나 link가 `.aeos-kept`에 있는 것(`apply.not_undone`).

아래는 결함을 찾은 agent가 찾았고 내가 돌린 것이 아니다. 견준 것은 main도 같다.

9. 다른 PC가 파일을 고치면 이 PC에 있던 그 파일의 실행 권한과 확장 속성(extended attributes)이 없어진다. runbook에 적었다. (2026-12-27 고침) 권한 bit는 이제 남는다(`a157761`). 확장 속성, ACL, 소유 group은 없어진다.
10. link 뒤에 있던 파일을 다른 PC가 고치면 사용자가 만들지 않은 충돌이 나온다. 끝내는 길: `config resolve`.
11. `shared/`에서 같은 일이 있으면 옛 파일이 남고 여기서 바뀐 것으로 센다. 끝내는 길: 사용자가 그 파일을 지운다.
12. 다른 PC가 directory의 대소문자를 바꿨는데 이 PC의 그 directory에 `.DS_Store`가 남아 있으면 `file.unsafe`로 기다린다. 끝내는 길: `mv d tmp && mv tmp D`.
13. 다른 PC가 directory를 파일로 바꿨는데 이 PC의 그 directory에 `.DS_Store`가 남아 있으면 `file.unsafe`로 기다린다. 끝내는 길: 그것과 빈 directory를 지운다.
14. 파일 12,000개의 directory: 2,000개가 게시되고 status는 10,004줄이다.
15. 시계를 한 시간 되돌리면(흉내만 냈다) 기다리던 변경이 32초 안에 게시되지 않았다.

### `7886e96`의 실행

(2026-12-27 고침) 이 절을 쓸 때의 마지막 code는 `7886e96`이었다. 지금의 것은 위 "소유자 결정 31과 리뷰 16차의 수정"에 있다. macOS의 "통과"는 맨 위의 test를 센 것이다: 그 안에서 건너뛴 칸은 세지 않았다. macOS의 것은 Mac 2(core 10)에서 돌렸다.

| 무엇 | 결과 |
|---|---|
| configsync 전체, macOS (총괄 agent가 돌렸다) | 통과 608, 실패 0, 건너뜀 0, 253초 |
| 같은 것, `-race` (총괄 agent) | 통과 608, 실패 0, 경합 0, 438초 |
| `cmd/worker`, `internal/telemetry` (총괄 agent) | 통과 |
| Linux(container), root와 여느 계정 (총괄 agent) | root: 통과 566, **실패 1**, 건너뜀 42, 70초. 여느 계정(`TestR1[0-9]`만): 통과 120, **실패 1**, 건너뜀 12. 실패는 둘 다 `TestR15AFunctionThatCannotFailAsksNothingThatCan`이다: 이 test는 `go list`를 부르고 그 container에는 `go`가 없다 |
| `internal/worker` | 통과 97, 실패 0, 163초 |
| 역사를 섞는 test, 씨 1–1500 | 1,500개 모두 통과(4분 51초) |
| 이름 바꾸기의 조합 5,040가지 | 아래 |
| `go vet` darwin, linux, windows | 깨끗하다 |

commit하기 직전에 같은 제품 code로 configsync 전체를 한 번 돌렸다: 통과 607, 실패 1(255초). 하나는 `TestNothingIsDoneThroughALink`이고, 그 수를 고친 뒤 commit했다(위 X18-2의 표).

**조합 5,040가지를 `7886e96`에서 다시 돌렸다**(14분 30초, 여섯을 나란히). `fea762b`의 것과 상태 15,120개를 하나씩 견주었다. X18-2가 바꾼 줄은 이 조합이 지난다: 까닭 가운데 하나가 그 이름의 link다.

| 판정이 말한 것 | `fea762b` | `7886e96` |
|---|---|---|
| "지운 것이 다시 게시된다", 그 이름에 link가 있던 것 | 285 | **0** |
| "기다리는데 status가 말하지 않는다", 아직 저장되고 있는 파일 | 156 | 156(같은 156. 판정의 잘못이다: 기다리는 변경의 수에는 들어 있다) |

- 달라진 조합은 285가지이고 모두 그 285다. 상태로는 855개이고 모두 link가 있던 것이다. link가 없던 조합은 하나도 달라지지 않았다.
- 그 285가지에서 지워진 파일은 보류가 되고, 다른 PC로 다시 나가지 않는다. 이 PC의 파일은 그대로 있고, 조합의 끝에서 보류된 것을 지우면 기다리는 것이 남지 않는다. 더 보내거나 충돌이 달라진 조합은 없다.
- 판정이 **아무것도 찾지 않은 실행은 없었다**: `84abe6f`부터 `fea762b`까지의 모든 실행이 285와 156(처음에는 192)을 말했다. 앞의 285는 결함이었고 그때 판정의 잘못으로 적었다.

돌리지 않은 것: `make check`, `make test-integration`(Docker), Windows와 FreeBSD에서의 실행, NTFS·SMB·NFS 위에서의 실행.

## 다른 철자의 이름에 대한 규칙 하나 (X16-4, 리뷰 15차 뒤의 commit, 2026-12-27)

구현한 agent(Claude Code)의 자체 검증이다: **독립 리뷰가 아니다.** 규칙, 여느 행동의 표 열 줄, 열려 있는 것은 [ADR-037](../../../docs/adr/ADR-037.md) "다른 철자의 이름에 대한 규칙 하나"에 있다. **제안이고 승인되지 않았다**(17). 새 저장 형식은 없다. 설계한 agent가 구현했고, 이 task의 전 구현자(다른 문맥의 Claude Code)가 규칙을 깨 보았다. 그것도 독립 리뷰가 아니다.

| 결함 | 고치기 전 | 제품 | test |
|---|---|---|---|
| X16-4와 같은 종류: 이름의 대소문자가 바뀐 파일을 "없다"로 적는다 | `84abe6f`에서 438칸 가운데 160칸(다시 게시 16, 보류되지 않음 16, 충돌이 "여기 없다"고 말함 144. 한 칸이 둘을 어길 수 있다), 장부의 말 62칸 가운데 10칸, ASCII 밖의 이름 여섯 칸 모두, 표시된 경로 하나, 역사 열둘 가운데 여섯이 실패. `9c755cb`에서는 244칸, 14칸, 여섯, 하나, 열둘 | `3d9dbda` | `07cb472`: `r16_name_test.go`, `r16_words_test.go`, `r16_histories_test.go` |
| 앞의 look이 읽은 보류 파일을 revision이 온 look에서 잊는다(설계하다 찾았다) | 네 칸 가운데 하나 | `241cff4` | `56a325a`: `TestR16WhatTheLastLookReadOutlastsARevision` |
| 보류된 `k.md`의 이름을 U+212A로 바꿨다 돌리면 게시된다(전 구현자가 찾았다). 그런 이름으로 보류된 파일이 `k.md`, `s.md`가 되어도 같다 | 열네 칸 가운데 넷 | `ec19b0b` | `102b53b`: `TestR16AFileUnderANameTheFileSystemTakesForItsOwnIsNotGone` |

셋째는 `2f24daf`(리뷰 15차의 수정)가 낸 것이다: `9c755cb`는 `k`와 `s`의 보류를 지켰다. `07cb472`, `3d9dbda`, `56a325a`의 commit message는 제목과 본문 사이에 빈 줄이 없어 git이 한 제목으로 읽는다. `3d9dbda`의 "The exceptions are gone"은 넓게 말한 것이다: 없어진 예외는 `plan`의 것이고, 보류된 이름을 지금 이름으로 넘기는 `survey`의 걸음은 남아 있다.

### 고치기 전의 점검 (소유자의 요구)

- *원인과 같은 종류*: "이름이 바뀌었다"가 "없다"라는 값에 들어가 있었고, 그 값을 읽는 자리마다 예외가 필요했다. 이름을 묻는 자리 열여섯을 모두 읽었다. 틀린 답이 나오는 곳은 `plan`의 지움, `survey`의 충돌, 규칙이 받지 않는 이름(`ß`), 표시된 경로의 말이었다. 셋째 결함도 같은 종류다: "대소문자만 다르다"를 정하는 곳이 둘이었다. 뒤엣것은 이 점검이 찾지 못했다.
- *여느 행동에 미치는 것*: ADR의 표 열 줄. 이름을 붙인 역사 21개, 말 × revision × 서 있는 것 248칸을 `9c755cb`, `84abe6f`, 고친 code에서 돌려 견주었다. `config add`를 새로 기다리는 것은 둘, 새로 저절로 끝나는 충돌은 셋이다. `shared/`는 같다.
- *바뀌는 길*: `plan`(다른 철자의 파일은 충돌로 간다), `apply`(그런 충돌은 합치지 않는다), `survey`(충돌이 그 파일의 내용을 본다), 새 revision의 장부(`why`를 이어받는다). 새 전이는 없다: 충돌에서 보류로 가는 것은 `2f24daf`부터 있었다. 놓기, 복구, 게시의 code는 그대로다.
- *새 회귀의 위험*: (1) 여느 이름 바꾸기가 기다리게 되는 것. 역사의 판정 "다른 PC가 건드리지 않은 파일은 기다리지 않는다"와 438칸이 본다. (2) 충돌이 너무 일찍 끝나는 것. 장부의 말 62칸이 본다. (3) 이어받은 `why`를 어느 build가 잘못 읽는 것. 틀린 말을 넣은 장부를 main, `9c755cb`, 이 code에 주었다: 셋 다 게시하기 전에 새로 적었고 보류를 지켰다. 이 code에서만 그 말이 판단에 쓰이고(보류된 이름의 자리에 directory가 있을 때), 거기서 바라는 것이 앞의 look의 말이다.
- *불변식*: I2(상태), I3(게시). I1, I4, I5에는 닿지 않는다: 파일을 옮기거나 지우는 일을 더하지 않았고, 다른 철자를 거쳐 쓰거나 지우는 일은 없다.
- *고치기 전에 실패한 test*: 위의 표.
- *있던 test가 왜 못 잡았는가*: 리뷰 14차의 표는 충돌이 있는지와 그 출발점을 보았지만 "이 PC의 내용"은 보지 않았다: 144칸이 거기 있었다. 이름을 바꾼 뒤의 revision이 언제나 하나였고 둘이 아니었다. 조합 7,448가지에는 그것이 있었지만 102가지만 골라 돌렸다. ASCII 밖의 이름은 어느 test에도 없었다.

### 가능한 조합 전부 (5,040)

sweep이 쓴 조합의 표(저장소에 두지 않은 test)다: 다른 PC가 하는 일, 이름 바꾸기의 앞뒤, revision 하나나 둘, 파일이 나갈 수 없는 까닭, 되돌리는 차례. 7,448가지를 만들고 그 가운데 5,040가지가 있을 수 있는 것이다(나머지 2,408은 지운 적 없는 것을 되살리는 꼴이다). Mac 2, macOS. 명령: `AEOS_FIND=1 AEOS_FIND_OF=1 AEOS_FIND_SHARD=0 AEOS_SNAP=<파일> GOMAXPROCS=6 <test binary> -test.parallel <5|6> -test.timeout 0 -test.run '^TestX16Case$'`.

| | `84abe6f` | `3d9dbda`의 code | `ec19b0b` |
|---|---|---|---|
| 시간, 나란히 | 22분 36초, 5 | 23분 56초, 6 | 13분 41초, 6 |
| 이 종류의 "지운 것이 다시 게시된다" | **152가지** | **0** | **0** |
| 같은 말이지만 그 이름에 link가 있던 것(아래 1: X18-2) | 285 | 285 | 285 |
| "기다리는데 status가 말하지 않는다"(아래 2: 판정의 잘못) | 192줄 | 156줄 | 156줄 |

- **무엇이 달라졌는가.** 조합마다 세 때(기다리는 동안, 끝, 모두 되돌린 뒤)의 상태를 적어 견주었다. `84abe6f`와 `3d9dbda`의 code: 15,120개 가운데 14,664개가 같다. 다른 것은 모두 그 152가지의 것이고 모두 "다른 PC가 고치고 다음 revision에서 지웠다"이다: 게시되던 파일이 지금 이름으로 보류된다. 나빠진 조합은 없다. `ec19b0b`와 `3d9dbda`의 code: 15,119개가 같다. 다른 하나는 거절된 파일이 둘일 때 서버의 규칙이 어느 것을 먼저 말하는가이다: 같은 조합을 200번 되풀이하면 `84abe6f`는 164 대 36, `ec19b0b`는 173 대 27로 둘 다 나온다(때의 일이고 code의 차이가 아니다). 마지막 code의 실행은 아래 "마지막 code에서"에 있다.
- **판정이 말한 나머지 둘.** 처음에는 둘 다 판정의 잘못으로 적었다. 첫째는 아니다.
  1. *그 이름에 link가 있었다.* 사용자가 파일을 치우고 그 자리에 link를 두고, 다른 PC가 그 파일을 지우고, 사용자가 파일을 되돌려 놓는다. (2026-12-27 고침) **판정이 맞았고 내가 틀렸다**: 285가지는 모두 X18-2다. 여기에는 "지운 뒤에 둔 파일은 새 파일이고, 전부터 있던 규칙"이라고 적혀 있었다. 전부터 있던 것은 맞지만 다른 PC의 지움을 묻지 않고 되돌리는 결함이다. `7886e96`에서 고쳤고 그 수는 위 "마지막 code의 실행"에 있다.
  2. *아직 저장되고 있는 파일.* status는 그 이름을 말하지 않지만 셈에는 넣는다(기다리는 변경 2 또는 4. 156줄 모두 확인했다).
- **보지 못하는 것**: 이름 바꾸기 한 번, 철자 하나, directory의 이름만, 보류된 파일 없음, `shared/` 없음, 다시 시작 없음, 충돌이 무엇이라고 말하는지 보지 않는다. 그래서 역사를 섞는 test는 Worker의 모형 없이 **내용만으로** 판정한다(`TestR16HistoriesOfNamesAndCases`). 씨 1–1500에서 `9c755cb` 77개, `84abe6f` 여섯, `3d9dbda`의 code 0(씨 1501–5500에서도 0), `ec19b0b` 0.

### 규칙을 깨 보기 (전 구현자의 것)

`3d9dbda`의 code에 대고 했고, 아래 둘은 `ec19b0b`에서 다시 했다. **내가 돌린 것이 아니다.** 보고에서 옮긴다. ASCII 밖의 이름 하나가 규칙을 깼다(위의 셋째). 적용의 걸음마다 멈추고, 이름을 바꾸고, 다시 시작하는 656칸: 오류도 남은 journal도 없고, `84abe6f`와 다른 316칸은 모두 충돌이 말하는 "이 PC의 내용"에서만 다르다. `config resolve`·`add`, 멈춤, look 도중의 이름 바꾸기, 읽을 수 없는 파일을 섞은 역사 1,500개: `84abe6f` 61개, 고친 code 네 개가 실패했고, 넷 가운데 셋은 그 판정의 잘못, 하나는 ADR의 "열려 있는 것" 5다. `ec19b0b`에서 656칸과 역사 1,500개의 끝이 모두 같고 같은 넷이 실패한다. 이름만 바꾼 파일 2,000개를 한 번 훑는 시간은 186–205 ms(`84abe6f` 184–250 ms, 조용한 때의 한 쌍)로 `fold`의 값은 재지지 않았다. 두 PC 사이의 전체 시간은 다시 재지 않았다. 같은 절의 6, 7, 8도 거기서 나왔다. 5와 7은 나도 돌려 보았다: 끝과 끝내는 길은 ADR의 20에 있다. 둘은 고치지 않았고 backlog로 간다(낮음).

### 결함을 찾은 agent의 점검 (`84abe6f`에서)

이 task의 결함을 찾는 일만 한 agent(다른 문맥의 Claude Code)의 것이다. **내가 돌린 것이 아니고 독립 리뷰도 아니다.** 보고와 그 출력(저장소 밖의 scratch)에서 옮긴다. `84abe6f`의 결과다. `ec19b0b`에서 다시 한 것은 아래 절에 있다.

| 무엇 | 수 | 결과 |
|---|---|---|
| 기록(journal, log, 장부, 거기 딸린 파일)을 다루는 system call 하나를 실패시킨다. 처음과 마지막 것, 앞에서, 그리고 rename·unlink·flush는 뒤에서도. 저마다 다음 look과 다시 시작 | 629곳, 6,946번 | 6,945번을 판정했고 결함 0. 하나는 판정하지 못했다(아래) |
| 거기서 남은 기록을 main `c199249`가 읽는다 | 11,755개 | 11,729개를 다른 version이라고 거절, 26개를 읽었고(하나는 아직 아무것도 적지 않은 것) 모르는 칸은 없었다 |
| main과 번갈아 돌리며 기록의 읽기를 실패시킨다(R15-H1) | 144번 | 확인되지 않은 것이 게시된 적 0 |
| 하나뿐인 사본(R14-H3) | 78번 | 통과. 여덟은 아무것도 놓기 전에 멈춘 것이다 |
| scope directory의 flush와, 그 directory 자체를 절대 경로로 부르는 것 | 1,321번과 407번(여덟에 하나씩) | 17번이 한 가지로 끝났다: 아래의 낮은 것 |

- **판정한 것**: 사용자의 것을 잃지 않는다, 끝나지 않은 것이 게시되지 않는다, look들이 한곳으로 모인다, revision 하나가 더 적용되고 journal이 남지 않는다.
- **끝이 견줄 실행과 다른 것 124번**은 결함이 아니라고 보았다: 실패가 합치기를 늦춰 그 뒤의 사건과 차례가 바뀌었다. 62번은 740번을 다시 돌려 보였고 나머지는 그 꼴로 판단했다. **판정하지 못한 하나**는 잠금을 푸는 call이 실패한 것이다: 곁의 test가 띄운 process가 잠금을 잠깐(길어야 1.04초) 쥐어 "다른 Worker"로 보였다. 혼자 열두 번 돌리면 통과한다.
- **낮은 것**: `a.md`를 `a.md/x.md`로 바꾸는 적용 도중에 멈추고 head가 앞으로 돌아가면 빈 directory `a.md/`가 남아 파일이 놓이지 않는다. `personal/`은 `file.unsafe`, `shared/`는 "다름" 하나로 말한다. `9c755cb`도 같다. 빈 directory를 지우면 놓인다(runbook에 있는 길).
- **무효가 된 앞의 결과**: call을 가로채는 그 agent의 library에 빈틈이 넷 있었다(`/var`와 `/private/var`, 잡지 않던 call 여덟 가지, test의 지름길로 쓴 기록, Go에 닿지 않은 flush의 실패). 그래서 `5c5f206`부터의 "call 하나가 실패한다" 가운데 기록의 몫, R15-H1의 첫 실행들, `945efaf`에서의 R14-H3의 일부, 앞의 scope directory 점검에 있던 "flush가 실패한다"의 모든 결과는 **증거로 쓰지 않는다**. 이 README는 그것들을 인용한 적이 없다. 위 표가 `84abe6f`에서 대신한다.
- **덮지 않은 것**: git 자신의 파일(`repo.git`), link로 만드는 길(`keyfile`), 멈춤 보고의 삭제, `diff` 명령, state directory의 확인, 미뤄 둔 정리 셋의 실패. 실패한 call과 사용자의 행동을 섞은 것. 보류된 경로의 조합은 1,470 가운데 예닐곱(`ec19b0b`에서 있을 수 있는 것 전부를 돌렸다: 아래). 그 agent가 처음 받은 목록의 넷째(새 행동의 비교)와 다섯째(runbook을 글자대로 따르기)는 일부만 했다. 이름 바꾸기의 조합은 그때 102가지만 돌렸고, 전부는 위의 5,040이다.

### Mutation

`go test -overlay`로 하나씩 넣었다(macOS). 열하나 모두 잡힌다: "그대로다"에서 철자를 보지 않는 것, 합치기, 충돌이 보는 내용, 대소문자보다 더 다른 이름, 표시된 경로, `why`, `plan`의 답을 "없다"로 되돌린 것, `plan`과 `survey`의 놓지 못한 파일, `shared/`에도 쓰는 것, 없는 파일의 철자를 파일로 묻는 것. `survey`의 놓지 못한 파일과 마지막 것은 `TestR16*`가 아니라 있던 test가 잡는다(`TestAFileRenamedToAnotherSpelling` 등). `ec19b0b`를 되돌린 것은 고치기 전의 code 그대로이고, 거기서 네 칸이 실패한다.

### 시간과 전체 실행

- **새 test 여섯의 시간**: 함께 4.4초(Mac 2, 한 번에 넷, 1분 부하 3.4. 438칸 2.8초, 역사 열둘 1.1초, ASCII 밖의 이름 0.8초, 나머지 셋이 저마다 0.5초 아래). 처음 쓴 꼴은 438칸이 엔진 438개여서 전 구현자가 49초를 재었다. 이제 같은 차례를 지나는 칸들은 한 PC의 directory들이다: 칸과 판정과 고치기 전에 실패하는 칸의 수(160, 244)가 같다.
- **configsync 전체**(Mac 2, macOS, `go test -count=1 -v`): `ec19b0b` 통과 601개(그 안의 칸 3,508개), 실패 0, 232.5초(1분 부하 앞 3, 뒤 14). 그 앞의 `241cff4`는 통과 601개, 실패 0, 366.3초(부하 10에서 19). go test의 한도는 600초다. CI의 값은 push 뒤에 안다.
- `internal/worker`, `cmd/worker`: `ec19b0b` 통과(157.4초, 0.5초). `go vet`은 darwin, linux, windows에서 깨끗하다.
- **총괄 agent가 `ec19b0b`에서 돌린 것**(내가 돌린 것이 아니다): macOS 통과 601개(388초), `-race` 통과 601개에 race 없음(636초). Linux에서는 둘이 실패했다. 하나는 test의 기대가 macOS의 것이었다(`TestR14ADirectoryRenamedByCaseWhileARevisionComesIn`: `58740bd`에서 고쳤다. 두 이름이 다른 것인 file system에서는 여느 이름 바꾸기와 같아야 한다. Linux에서 역사 432개를 여느 이름과 견주었다: 370개가 같고, 62개는 그 PC의 파일이 같은 채 `path.case_conflict`만 더 말한다). 다른 하나는 `go` 명령이 없는 container에서 돌 수 없는 test이다.
- **마지막 code에서**: 아래 "마지막 code의 실행".

### 확인하지 않은 것

- 대소문자를 가리지 않는 다른 file system(NTFS)과 Windows. exFAT와 FAT32는 맞바꾸기가 없어 거절된다(아래 X17-2).
- ADR의 "열려 있는 것" 6과 8은 전 구현자가 돌린 것이고, 6이 Linux에서도 일어난다는 것은 읽어서 판단했다.

## 리뷰 15차의 수정 (`9c755cb` 뒤의 commit, 2026-12-27)

구현한 agent(Claude Code)의 자체 검증이다: **독립 리뷰가 아니다.** finding을 닫는 것은 그것을 낸 reviewer다. 리뷰 15차(`9c755cb`, CI run 52054373002, 다섯 job 통과, configsync는 macOS 445.2 s, linux 180.8 s): Codex FAIL, 새 문맥 Claude PASS와 낮은 것 둘. 결정과 한계는 [ADR-037](../../../docs/adr/ADR-037.md) "리뷰 15차의 수정", "ADR-015의 복구와 이 PR의 복구를 견준다", "승인을 기다리는 것" 11–21(18은 거두었다)이다. **그 항목 가운데 승인된 것은 없다.** 새 저장 형식은 없다.

### finding마다: 고치기 전, commit, test

test의 commit이 고친 commit보다 앞이고 고치기 전의 code에서 실패하는 것을 보았다(macOS, 대소문자를 가리지 않는 APFS). 예외는 표에 적었다.

| finding | 고치기 전 | 제품 | test |
|---|---|---|---|
| R14-H3 읽지 못한 사본을 버린다 | 재현 | `d6f48fc` | `17252cf`: `TestR15TheOnlyCopyOfAnEditIsReadBeforeItIsDropped` |
| R15-H1 옛 장부로 이어 간다, H3 지운 파일이 다시 게시된다, H8 묻지 않고 이어 한다 | 셋 다 재현 | `1c68620`, `71de0ff` | `17252cf`: `TestR15ARecordOfBeforeIsNotGoneOnWith`, `TestR15AFailedLookIsNoAnswer`(보기 하나씩을 실패시킨다. 105가지), `TestR15WhatCannotBeLookedAtIsNotTakenUpUnasked` |
| R15-M1 마지막 보기의 실패, 시각을 잃은 윗 directory | 재현 | `1b13100`, `ae5c9e5` | `17252cf`: `r13_ask_test.go`, `TestR15ADirectoryWithoutATimeOfMakingIsSaidToBeThat` |
| R9-M3 끝나지 않은 읽기, 다른 이름으로 읽은 것 | 재현 | `1b13100` | `17252cf`: `r14_age_test.go`, `TestR15AnAgeEndsWhereItsFileCannotBeLookedAt` |
| sweep의 U1: 되꺼낼 때 staging directory가 없어진 것을 파일이 없어진 것으로 본다 | 재현 | `ae5c9e5` | `17252cf`: `TestR15TheStagingDirectoryGoneIsNotTheFileGone` |
| R15-H2 보이지 않는 충돌이 끝난다 | 충돌이 사라지는 것은 재현. **Codex가 적은 게시는 내 장면에서 나오지 않았다**(보류로 끝났다) | `0c9d27e` | `5c5188b`: `TestR15AWordOfTheRecordStaysWhileTheFileIsNotSeen`, `TestR15AConflictIsNotOverWhileItsFileIsNotSeen` |
| R15-H4 처음에 읽을 수 없던 directory | 재현 | `0c9d27e` | `5c5188b`: `TestR15AHeldDirectoryIsWhatIsInIt` |
| R15-H6 이름 바꾸기가 다른 PC의 파일을 지운다 | 재현. 2초마다 저장되는 파일로도 재현(Codex의 글에 없던 것) | `b1afe4b` | `5c5188b`: `TestR15ARenameByCaseRemovesNothingItDoesNotSend`, `TestR15ARenameByCaseWaitsForAFileStillBeingSaved`(제품의 나이). 고친 뒤에 더한 것: `1f1d3ba` |
| R15-H7 다른 PC가 지운 파일이 되살아난다 | 재현. 이름을 되돌리지 않아도 재현 | `b1afe4b` | `5c5188b`: `TestR15AFileRemovedThereIsHeldUnderEitherSpelling` |
| R15-M2 이름만 바꾼 파일 2,000개 | 전체 길로 다시 쟀다(아래) | `b1afe4b` | 시간의 test는 두지 않았다 |
| R12-M1 status와 runbook | 재현 | `6a8ac00`, `0618da2` | `TestR15TheStatusOfAScopeWithoutItsDirectory`, `TestR15WhatIsSaidOfWhatWasLeft`, `cmd/worker`의 status의 글(고침과 한 commit, 고치기 전에 실패를 보았다). runbook: `bdec17b` |
| R15-H9 runbook이 하나뿐인 사본을 버리게 한다 | 글을 읽어 확인 | 없음 | `bdec17b`(글) |
| R15-H5 반쯤 적용된 파일의 둘째 이름 | 재현. code는 바꾸지 않았다: 복사와 가를 수 없다 | 없음 | **열려 있다**: 21 |
| L15-1 (글), L15-2 (살아남은 변형 넷) | | 없음 | 17. 둘은 `7bb29d0`. 나머지 둘은 아래 |
| R11-H1, R9-H2, R9-H3, 경계 4 | | 없음 | **열려 있다**: 11 |
| R9-M4 두 Mac의 시간 | | 없음 | **열려 있다** |
| sweep의 추가 확인 X16-1: 보류된 이름이 철자가 바뀌며 버려진다. 그 둘째 구멍: 다른 PC의 지움과 충돌하던 파일이 새 이름으로 게시된다 | 재현 | `2f24daf` | `8b095d3`: `TestR15WhatIsHeldIsHeldInAnyCase` |
| X16-2: 거부된 파일의 자리에 directory를 만들면 `file.unsafe`가 남는다 | 재현 | `a45dd6b` | `d6bf515`: `TestR15WhatStandsAtANameTheRecordKnows` |
| X16-4: 다른 PC가 `dir/v.md`를 고친 뒤 여기서 `dir`를 `Dir`로 바꾸고, 그 뒤 다른 PC가 그 파일을 지우면 `Dir/v.md`가 앞의 내용으로 게시된다. `9c755cb`와 main도 같다 | sweep이 재현했다 | `3d9dbda` | `07cb472`. 위의 "다른 철자의 이름에 대한 규칙 하나" |
| 이 회차의 고침(`0c9d27e`, `2f24daf`)이 여느 새 파일을 기다리게 했다 | 재현 | `34809d8` | `915a42a`: 같은 표의 두 칸 |

**내가 낸 실수 하나**: `1c68620`은 지워진 파일의 자리에 link가 있으면 그 경로를 보류로 적었다. `358acff`가 고쳤다(`TestR15WhatIsNoFileIsNotHeldForOneRemovedThere`, 고치기 전에 실패). (2026-12-27 추가) **그 고침이 틀렸다**: link 뒤의 파일도 볼 수 없는 것이다. `7886e96`이 보류로 되돌렸고 test의 기대를 뒤집었다(위 "X18-2").

**기대를 바꾼 기존 test 하나**(reviewer가 보아야 한다): `TestR14ADirectoryRenamedByCaseWhileARevisionComesIn`의 49칸 가운데 열. 모두 "다른 PC가 파일을 지웠다"이고, 전에는 그 파일이 다시 게시되는 것을 기대했다. 이제 보류를 기대한다.

**오류를 숨기는 함수의 test**(`aaf0612`, `TestR15AFunctionThatCannotFailAsksNothingThatCan`): `17252cf`의 code에 대면 `keptContent`, `unreadable`, `markTaken`을 짚는다. 함수 안에 바로 쓴 `err == nil`은 보지 않는다.

### Mutation

`go test -overlay`로 하나씩 넣었다(macOS). 이 회차의 규칙마다 하나: 보이지 않는 충돌, 보이지 않는 거부된 파일, 이름의 삭제가 기다리는 규칙, 그 규칙이 빠진 파일을 세는 것, 익은 일부에도 그 규칙을 쓰는 것, 나이를 끝내는 실패한 보기, U1, L15-2의 U2와 P5. **모두 잡힌다**(빠진 파일을 세는 것은 처음에 살아남아 `1f1d3ba`를 더했다). **L15-2의 나머지 둘은 test가 없다**(`give`의 `now.o.unread`와 `again.who(&now.o) == unsure`): 어느 쪽을 넣어도 시험해 본 기록 셋에서 끝이 같았다(경로는 표시되고, 저장은 한 번 보관되고, 아무것도 게시되지 않는다).

### 고치기 전의 점검 (소유자의 요구, 2026-12-27부터)

결함을 고치기 앞에 적는 짧은 점검이다. 첫 둘은 고친 뒤에 적었다(요구가 그 뒤에 왔다).

**X16-1과 그 둘째 구멍** (sweep의 추가 확인. `8b095d3`, `2f24daf`)

- *원인과 같은 종류*: 보류된 이름을 넘기는 걸음이 둘이었다(다른 철자로, directory에서 그 안의 파일로). 둘 다 필요한 이름은 어느 쪽도 넘기지 않고 버려져 그 안의 파일이 게시되었다. 같은 종류를 다른 말에서 찾아 하나가 나왔다: 다른 PC가 지운 파일과 충돌하던 파일은 철자를 바꾸면 새 파일로 게시되었다.
- *여느 행동에 미치는 것*: 처음에 볼 수 없던 directory가 있거나 그런 충돌이 있을 때뿐이어야 했다. **아니었다**: 충돌하던 파일의 자리에 사용자가 만든 directory의 새 파일도 보류되었다. 이 점검을 하며 찾았고 아래 셋째에서 되돌렸다.
- *바뀌는 길*: `survey`에서 충돌→보류의 전이 하나가 새로 생겼다. 게시, 적용, 복구의 길은 그대로다.
- *새 회귀의 위험*: 새 파일을 잘못 보류하는 것. `TestR15WhatStandsAtANameTheRecordKnows`와 49칸의 표가 본다.
- *불변식*: I2(상태), I3(게시). I1·I4·I5는 닿지 않는다: 파일을 옮기거나 지우지 않는다.
- *test*: `TestR15WhatIsHeldIsHeldInAnyCase`, 고치기 전에 여섯 칸이 실패했다. *있던 test가 왜 못 잡았는가*: `TestR15AHeldDirectoryIsWhatIsInIt`는 이름을 그대로 두었고, 이름을 바꾸는 표는 처음부터 볼 수 있는 파일만 다루었다: 두 조건을 곱하지 않았다.

**X16-2** (낮음, status만. `d6bf515`, `a45dd6b`)

- *원인과 같은 종류*: "목록으로 읽은 directory"와 "볼 수 없는 것"이 같은 값(`unsafe`)이었고, 그것을 가르는 일을 보류의 걸음만 했다. 이 회차가 "볼 수 없는 동안 말은 끝나지 않는다"를 넣으면서 거부된 파일의 말이 영영 끝나지 않게 되었다. 같은 종류: 그때의 표 48칸을 모두 보았고 틀린 칸은 이 하나였다.
- *구조*: 거부된 파일에 조건을 더하지 않았다. 적어 둔 이름을 보는 자리가 "없다"를 정하고, 말마다의 규칙은 그 답만 쓴다. code는 열두 줄 줄었다.
- *여느 행동에 미치는 것*: status의 줄 하나가 없어진다. *바뀌는 길*: `survey`뿐이다. revision에 있는 이름과 사용자를 기다리는 이름은 전과 같다.
- *새 회귀의 위험*: 볼 수 없는 directory를 "없다"로 읽는 것. 같은 표의 "목록으로 읽을 수 없는 directory" 칸과 `TestR15AWordOfTheRecordStaysWhileTheFileIsNotSeen`이 본다.
- *불변식*: I2. *test*: `TestR15WhatStandsAtANameTheRecordKnows`, 고치기 전에 한 칸이 실패했다. *있던 test가 왜 못 잡았는가*: 말마다의 표에 "볼 수 없다"의 꼴은 셋 있었고 "그 자리에 directory"는 없었다.

**사용자가 만든 directory의 새 파일** (이 회차가 낸 회귀. `915a42a`, `34809d8`)

- *원인과 같은 종류*: "그 자리에 directory가 있다"를 언제나 "처음부터 있던 것일지 모른다"로 읽었다. 충돌에서는 `2f24daf`, 보류된 파일에서는 `0c9d27e`(R15-H4의 고침)부터다. 둘 다 `9c755cb`에서는 게시되었다.
- *구조*: 조건을 다른 곳에 더하지 않고 "무엇이 서 있는가"를 정하는 그 자리가 정한다. 보류된 이름에서는 앞의 look이 그 이름에 대해 status에 적은 말(`held`면 파일을 읽었다)이 가른다: main부터 있던 칸이다. 가를 수 없을 때는 보류한다(R15-H4).
- *여느 행동에 미치는 것*: `9c755cb`의 행동으로 돌아간다. *바뀌는 길*: `survey`뿐이다.
- *새 회귀의 위험*: R15-H4가 다시 열리는 것. 표의 "보류, 읽은 적 없음"의 줄과 `TestR15AHeldDirectoryIsWhatIsInIt`이 본다.
- *불변식*: I2, I3. *test*: 고치기 전에 두 칸이 실패했다. *있던 test가 왜 못 잡았는가*: 표를 고치기 전의 code의 행동으로 채웠고 `9c755cb`와 견주지 않았다. 이제 견준다(아래).

### 이 묶음이 바꾸는 여느 행동

**적어 둔 이름의 표 56칸을 `9c755cb`에서도 돌렸다**(같은 test를 그 tree에 넣었다). 여섯 칸이 다르다. 나머지 50칸은 같다.

| 적어 둔 말 | 지금 서 있는 것 | `9c755cb` | 지금 | 까닭 |
|---|---|---|---|---|
| 보류(읽었다) | 목록으로 읽히는 directory | 안의 파일은 게시, 이름의 보류와 `file.unsafe`가 남는다 | 안의 파일은 게시, 보류는 끝난다 | 파일은 없어졌다. status의 낡은 줄 |
| 보류(읽지 못했다) | 같은 것 | 안의 파일이 게시된다 | 안의 파일을 보류한다 | R15-H4 |
| 충돌(저쪽이 지웠다) | 다른 철자 | 새 이름으로 게시된다 | 새 이름으로 보류한다 | X16-1의 둘째 구멍, R15-H7과 같은 규칙 |
| 거부 | 읽을 수 없는 파일 / link / 목록으로 읽을 수 없는 directory(세 칸) | 거부의 말이 없어진다: 다시 보이면 또 보낸다 | 말이 남는다 | 볼 수 없는 동안 말은 끝나지 않는다 |

`9c755cb`에는 "거부 × 목록으로 읽히는 directory"의 결함(X16-2)이 없었다: 이 묶음이 만들었다가 고쳤다. 표에 없는 것으로, 이 묶음이 여느 행동을 바꾸는 곳은 셋이다.

- 이름의 대소문자를 바꾼 파일이 나갈 수 없으면 옛 이름의 삭제도 기다린다(R15-H6). 전에는 삭제만 나갔다.
- 이름의 대소문자를 바꾼 파일을 다른 PC가 지웠으면 보류한다(R15-H7. 49칸의 표에서 열 칸). 전에는 다시 게시되었다.
- 충돌은 파일을 읽을 수 없는 동안 끝나지 않는다(R15-H2). 전에는 저쪽이 같은 내용이 되면 끝났다.

### 이름만 바꾼 파일 2,000개 (R15-M2)

저장소에 두지 않은 test다: 한 process의 두 Worker, 제품의 상수(12초를 포함), 실제 flush, test의 Control Plane, 실제 시간. 한 directory의 파일을 하나씩 대소문자만 바꾸고(`dir/f0001.md`를 `dir/F0001.md`로), 마지막 이름 바꾸기부터 다른 Worker의 directory에 모든 새 이름이 있을 때까지를 잰다. Mac 2, 다른 일이 곁에서 조금 돌았다(1분 부하는 1.4–7.6).

| 파일 | 알림 | `9c755cb` | `a45dd6b` |
|---|---|---|---|
| 2,000 | 온다 | 24.7, 15.0, 22.2, 21.9, 22.2, 22.3초 | 15.2, 15.2, 17.1, 17.1, 17.2, 16.7초 |
| 1,500 | 온다 | | 14.6, 15.1초 |
| 1,000 | 온다 | 17.5초 | 14.2, 14.7초 |
| 2,000 / 1,500 / 1,000 | 잃는다 | | 20.9 / 15.4 / 14.8초 |

- **Codex와 같은 조건이 아니다.** Codex는 고치기 전의 code에서 36.0초와 42.4초를 보았다(부하 12.6–18.6). 여기서는 같은 code가 15.0–24.7초로 끝났다: **30초를 넘는 것을 이 PC에서 재현하지 못했다.** 이 표가 보이는 것은 같은 PC에서 번갈아 잰 차이뿐이다. 큰 부하에서의 값과 두 실제 Mac 사이의 값(R9-M4)은 재지 않았다.
- 처음의 묶음(열 번)은 **버렸다**: directory의 이름을 바꾸는 것이어서 느린 길을 지나지 않았고, `9c755cb`도 15.4초였다.
- `a45dd6b` 뒤의 `34809d8`은 다시 재지 않았다: 이름마다 하는 일은 같다.

### CI의 시간

Mac 2의 이 package에서 가장 비싼 것은 조합 34,710칸(`TestPlacementInterleavings`)이다. APFS에서 칸들은 kernel에서 서로를 기다린다: 한 번에 열이면 91초, 여섯 60초, 넷 40초, 둘 49초다(혼자 돌린 값). 이제 macOS에서는 한 번에 넷만, 다른 test들과 나란히가 아니라 그 앞에 돈다. **칸의 수와 판정은 그대로다.**

| 차례대로 돌린 것 | 시간 | 1분 부하(앞 → 뒤) | system의 시간 |
|---|---|---|---|
| `9c755cb` | 284초 | 5.3 → 16.6 | 1,637초 |
| `945efaf` | 225초 | 16.6 → 9.4 | 882초 |
| `9c755cb` | 273초 | 9.4 → 13.1 | 1,531초 |
| `945efaf` | 271초 | 13.1 → 27.3 | 756초 |

첫 쌍에서는 21% 짧고 둘째 쌍에서는 같다. 둘째의 끝에는 다른 일의 부하가 27까지 올라 같은 조건이 아니다. **15% 줄었다고 할 만큼 재지 못했다**: 두 쌍에서 함께 보이는 것은 system의 시간이 절반이 된 것이다. CI의 값은 push 뒤에 안다. `TestR15*`의 몫은 `945efaf`에서 잎의 시간의 합 131–170초(열이 나란히 돌아 벽시계로 13–17초쯤)이고, 그 뒤에 더한 표 둘은 아직 재지 않았다.

### 전체 실행

(2026-12-27 추가) 이 묶음 뒤의 code(`241cff4`, `ec19b0b`)는 전체를 돌렸다: 위 절의 "시간과 전체 실행". 아래는 `34809d8`까지의 기록이다. **`34809d8` 자체의 전체 실행은 없다.** 있는 것(Mac 2, macOS, configsync 전체): `b1afe4b` 통과 589개, `dee17b8` 실패 0, `945efaf` 두 번 실패 0. `945efaf` 뒤의 `scan.go`의 수정 셋은 관련된 test만 돌렸다(Mac 1: `TestR14`, `TestR15`와 보류·충돌·거부·철자·표식의 test, 통과). `go vet`은 darwin, linux, windows에서 깨끗하다. `-race`와 Linux는 이 회차에 아직 돌리지 않았다.

### 확인하지 않은 것

- 전체 실행(위), push 뒤의 CI.
- 두 실제 Mac 사이의 시간(R9-M4), 큰 부하에서의 R15-M2.
- Codex R15-H2의 게시: 내 장면에서는 나오지 않았다.
- 전원이 끊긴 뒤의 disk, Windows와 FreeBSD에서 돌리기, 실패하는 실제 disk: 실패는 test의 seam으로 넣었다.
## 리뷰 14차의 수정 (`f56faae` 뒤의 commit, 2026-12-27)

구현한 agent(Claude Code)의 자체 검증이다: **독립 리뷰가 아니다.** finding을 닫는 것은 그것을 낸 reviewer다. 리뷰 14차(`f56faae`, CI run 52038882027, 다섯 job 통과, macOS configsync 397.5 s): Codex FAIL, 새 문맥 Claude PASS와 낮은 것 둘. 결정과 한계는 [ADR-037](../../../docs/adr/ADR-037.md) "리뷰 14차의 수정", "소유자가 정할 경계 셋", "승인을 기다리는 것" 11–20이다. **"(proposed)"가 붙은 commit은 소유자가 승인하지 않은 것에 기댄다.**

### finding마다: 고치기 전, commit, test

따로 적지 않은 것은 test의 commit이 고친 commit보다 앞이고, 그 test가 그 사이의 code에서 실패하는 것을 보았다(macOS, 대소문자를 가리지 않는 APFS). (2026-12-27 고침, Codex 리뷰 15차) **여섯은 고친 뒤의 commit이다**: `3ac523f`, `6818a7d`, `66f7647`, `cef4227`, `182dd44`, `0282418`. 고치기 전에 실패하는 것을 본 test가 아니라, 살아남은 변형을 잡거나 이미 고친 행동을 고정하려고 더한 것이다. 이름을 바꾸는 두 PC의 test(`TestR14ARenameByCaseHeldBackEndsWithEveryFileOnBothPCs`)는 제품의 나이(2초·12초)로 돌리지 않았고, 조합 49칸은 다른 PC의 변경이 **하나씩**인 것이다: 고치면서 더한 것 같은 겹친 변경은 들어 있지 않다. 15차가 거기서 결함을 찾았다("리뷰 15차의 수정").

| finding | 고치기 전 | 제품 | test |
|---|---|---|---|
| R14-H1 한 번 읽지 못한 파일이 사용자의 것이 된다 | 두 꼴(시각을 묻다 실패, mode 000) 다 두 scope에서 재현 | `6a3da36` | `47da4b0`: `TestR14AFileThatCannotBeReadIsNobodysForIt`(24칸). 고친 뒤에 더한 것: `8c0591e`, `f216ea3` |
| R14-H2 두 이름, 한 객체 | 거두기에서 재현. 여느 지움에서는 재현되지 않았다 | `00bcda4` | `0761620`: `TestR14TwoNamesOfOneFileAreNoProofThatThePathWasEmptied`. 판정의 표 네 칸 |
| R14-H3 하나뿐인 사본 | 재현: 경로에는 남의 파일, 고침은 어디에도 없다 | `dd34959` | `6183cc8`: `TestR14TheOnlyCopyOfAnEditIsNotDropped` |
| R14-H4 대소문자, sweep이 찾은 것, N2 | 재현. 조합 49칸 가운데 여느 이름으로 한 것과 같은 것은 24칸뿐이었다 | `8be35c2` (proposed) | `a409bdd` (proposed): `TestR14ARevisionThatDoesNotTouchAFileSaysNothingOfIt`, `TestR14AFileRemovedElsewhereWhileItCannotBeReadIsHeld`, `TestR14ADirectoryRenamedByCaseWhileARevisionComesIn`(49칸) |
| N1 이름 바꾸기의 반쪽이 나간다(구현자가 찾았다) | 재현. main `7f88986`의 code에서도 재현: 다른 PC가 파일을 잃는다 | `02fa2bb` (proposed) | `a409bdd`, `3ac523f`, `6818a7d`, `66f7647` (proposed): `TestR14ARenameByCaseHeldBackEndsWithEveryFileOnBothPCs`(두 PC), `TestR14ARenameByCaseGoesOnceItsConflictIsResolved`, `TestR14WhatWaitsWithARenameByCaseHoldsWhatNeedsItsPlace` |
| R9-M3 읽은 것을 버린다 | 역사 넷 모두 재현(합치기의 것은 `af85f65`가 더한 이음매로) | `da868f3` | `af85f65`: `TestR14NoReadingIsForgotten`. 고친 뒤에 더한 것: `6360e46`(`TestR14EveryReaderTellsWhatItRead`) |
| R14-M1 시각을 잃은 파일을 옮긴다 | 두 scope에서 재현 | `1a12bd5` | `a8d91bd`, `cef4227`: `TestR14AFileIsNotMovedOnceNothingSaysWhenItWasMade`, `TestR14AFileReadWhileItChangedIsNotMoved` |
| R14-M2, R12-M1 status | 둘 다 재현 | `ef41b92` | `b5ba7db`: `TestR14TheStatusSaysWhyItCannotTellWhatAnApplicationWaitsFor`, `TestR14ADirectoryAtTheMarkWithAnApplicationOfAnOlderWorkerLeft` |
| L14-1 test의 빈 곳 | 변형이 살아남았다 | 없음(code가 맞았다) | `d569d46`: `TestR14WhatIsAtThePathOfAFileTakenBackIsJudgedAgain` |
| R11-H1 `gone`에 쓰는 둘째 프로그램, 표시 없는 앞의 쓰기 | 둘 다 재현 | 보관하는 이름만 `a8f9643` | `a8e4286`: `TestR14WhatWasWrittenIntoAFileToBeDeletedIsKeptAsItsPath`. 나머지는 **열려 있다**: 경계 1 |
| R9-H2 멈춘 표식, 바로잡는 옮기기 | 멈춘 표식은 재현(`.aeos-kept`에 남고 아무것도 말하지 않는다). 바로잡는 옮기기는 Codex의 재현을 따랐고 돌리지 않았다 | 없음 | **열려 있다**: 경계 2 |
| R9-H3 합친 내용 | 재현(어느 revision에도 없다. 앞의 고침이 돌아온다) | 없음 | **열려 있다**: 경계 3 |
| sweep: 읽을 수 없는 표식 | 재현: 지운 파일이 다시 써지고, 고침은 충돌이 되고, 새 파일은 보류된다. 구현자는 이것을 결함이 아니라고 보고 `7e76d7d`에서 test로 고정했다: 틀렸고, 그 test는 없앴다 | `19ac11e` | `5d825a2`, `182dd44`, `0282418`: `TestR14AScopeWaitsForWhatNobodyMayRead`, `TestR14AFirstStartWaitsForAMarkNobodyMayRead`, `TestR14AnApplicationLeftWaitsForAMarkNobodyMayRead`(고치기 전에도 통과), `TestR14ADirectoryThatCannotBeListedIsNotEmpty`. status와 명령을 묻는 줄은 고친 뒤에 더했다 |
| R9-M4 큰 revision의 시간 | | | **열려 있다**: merge된 code로 두 Mac에서 잰다 |

**기대를 바꾼 기존 test 둘**(reviewer가 보아야 한다). `TestAFileWhoseSpellingIsNotKnownIsNoRename`: 사용자가 지운 파일이 다시 써지는 것을 고정하고 있었고, 이제 지움이 게시되는 것을 고정한다(ADR-016 한계 15의 마지막 문장: 소유자에게 묻는다). `TestR13TheLastLookBeforeAMove`: 마지막 보기가 시각을 묻지 않는 것을 고정하고 있었고, 이제 묻는 것을 고정한다(R14-M1).

**고치지 않은 것 하나**(N3): 첫 look에 읽을 수 없던 directory 안의 파일이 나중에 새 파일로 게시된다. 새 저장 형식이 필요하다. ADR-037 "승인을 기다리는 것" 18. (2026-12-27 고침: 새 저장 형식 없이 `0c9d27e`가 고쳤다. "리뷰 15차의 수정".)

**고치지 않은 것 또 하나**(옮기기의 반쪽, sweep이 찾았다): 옮긴 파일의 새 자리가 기다리면 옛 경로의 삭제만 나가고, 그 충돌을 `--theirs`로 풀면 옮긴 내용이 sync directory에서 없어진다. sweep의 test 둘과, 게시되지 않은 고침을 옮긴 꼴과 빈 이름으로 다시 옮긴 뒤 푸는 꼴을 `946bf9d`에서 돌렸다. 마지막 꼴을 뺀 셋은 main `c199249`에서도 돌렸고 결과가 같았다. 저장소에 test를 더하지 않았다. ADR-037 같은 목록의 20.

### main의 build와 (journal version 5)

[xbuild/run.sh](xbuild/run.sh)의 절 A, D, E, F, J다. main `7f88986`과 이 branch의 `0282418`을 각각 묶어 같은 directory에서 차례로 돌렸다(macOS, APFS). 280줄 모두 PASS다(표식을 읽는 것을 고치기 전의 `7e76d7d`로도 한 번 돌렸고 같았다).

- A: 장부 version 2에서 3으로, 파일은 main이 이어 간 것과 같고 잃은 것이 없다.
- E: 이 build가 적용의 단계에서 죽은 58가지에서 main은 아무것도 바꾸지 않고 게시하지 않으며, 다시 이 build가 그 적용을 끝낸다. F: 여섯 가지에서 main은 journal을 거절하고 아무것도 바꾸지 않는다.
- J(main이 단계 7–17에서 죽었다): 열한 가지 모두 이 build는 거절하고 파일을 바꾸지 않으며, 그 뒤의 main은 혼자 한 것과 같은 파일로 끝난다. 옆으로 옮기고 새로 받는 셋과 끝난 적용의 journal이 남은 하나도 전과 같다. 모두 게시 0이다.
- 절 B, C, G, H, I는 이번에도 되풀이하지 않았다(까닭은 13차의 같은 절).

### Mutation

`go test -overlay`로 하나씩 넣었다(macOS). 새 결정마다 하나 이상, 모두 41개다. **처음 돌렸을 때 열둘이 살아남았다.** 아홉은 그 자리에 test를 더해(`3ac523f`, `6818a7d`, `cef4227`, `6e13195`, `8c0591e`, `f216ea3`, `6360e46`, `0282418`) 이제 잡힌다. 그 가운데 하나는 실제 해를 드러냈다: 되돌리는 중에 Worker의 파일이 읽을 수 없게 되었을 때 그 확인이 없으면 revision의 파일이 이 PC의 변경으로 게시된다(code에는 확인이 있었고 test가 없었다). 남은 셋:

| 변형 | 왜 살아남는가 |
|---|---|
| `settled`에서 `fitting`을 `leftOut`으로 | 그 자리에서 둘이 달라지는 닿을 수 있는 경우를 찾지 못했다. 규칙을 하나로 두려고 남긴다 |
| `recover`가 log를 쓰지 못한 때 읽지 못한 경로의 오류를 버린다 | 그 자리에는 이미 log의 오류가 있다: 글만 달라진다 |
| `give`가 살아 있는 동안 읽을 수 없게 된 파일을 묻지 않는다 | 그 경로는 저장이 나온 것만으로 이미 표시된다(`Doubt`) |

### 시간과 전체 실행

제품 code의 마지막 commit은 `19ac11e`다. 전체는 `5c5f206`에서 돌렸고, 그 뒤의 `0282418`은 test 하나에 확인을 더했다(그 test는 따로 돌렸다).

| 무엇 | 결과 |
|---|---|
| macOS, configsync 전체(Mac 2) | 통과, 573개, 433초. 부하 44에서 24(다른 agent의 일이 곁에서 돌았다) |
| 같은 것, `-race` | 통과, 573개, 650초, race 0 |
| Linux container(root, ext4 volume), 전체 | 통과, 548개, 건너뜀 26, 112초 |
| Linux container(root가 아닌 사용자), `TestR10`–`TestR14` | 통과, 95개. root로는 건너뛰는 권한의 test를 위한 것이다 |
| `cmd/worker`, `internal/telemetry` | 통과 |
| gate smoke `TestP1GateSmoke`(Mac 1, `0282418`) | 통과, 133.7초 |
| `go vet`(darwin, linux, windows, freebsd), gofmt | 깨끗하다 |

**CI의 시간**: 이 회차의 test는 이 package의 test 시간의 11%다(잎 3,045개의 합 3,567초 가운데 396초, 가장 큰 것은 조합 49칸의 206초). 앞의 CI(397.5초)에 견주면 447초쯤으로 **어림한다**. CI에서 잰 값이 아니다. 제한은 600초다. 앞의 실행 하나(`7e76d7d`)는 부하 22–44에서 677초 걸렸다: 같은 test 3,008개가 1.8배 걸린 것이어서 기계의 부하로 본다.

### 확인하지 않은 것

- 시각을 말하지 않거나 묻기를 거절하는 실제 file system: test의 seam으로 했다.
- `make check`는 이 회차에 돌리지 않았다.
- 두 Mac 사이의 지연(R9-M4), 전원이 끊긴 뒤의 disk, Windows와 FreeBSD에서 돌리기, push 뒤의 CI.
- N2와 N3은 main의 code를 읽기만 했고 main으로 돌려 보지 않았다.

## 리뷰 13차의 수정 (`be3d6b7` 뒤의 commit, 2026-12-27)

구현한 agent(Claude Code)의 자체 검증이다: **독립 리뷰가 아니다.** finding을 닫는 것은 그것을 낸 reviewer다. 리뷰 13차(`be3d6b7`, CI run 52026575804, 다섯 job 통과, macOS configsync 371.6 s): Codex FAIL, 새 문맥 Claude PASS와 낮은 것 셋. 결정과 한계는 [ADR-037](../../../docs/adr/ADR-037.md) "리뷰 13차의 수정", "소유자가 정할 경계 셋", "승인을 기다리는 것" 11–15다. **"(proposed)"가 붙은 commit은 소유자가 승인하지 않은 것에 기댄다.**

### finding마다: 고치기 전, commit, test

test의 commit이 고친 commit보다 앞이고, 그 test가 그 사이의 code에서 실패하는 것을 보았다(macOS, APFS). (2026-12-27 고침, Codex 리뷰 14차) 예외 하나: R12-M1의 status의 글은 test와 고침이 한 commit(`0471cdc`)이다.

| finding | 고치기 전 | 제품 | test |
|---|---|---|---|
| R13-H1 거두다 멈춘 파일의 시각이 다르면 반쯤 적용된 것을 게시한다 | 게시되었다. 시각을 바꾼 판정의 표에서 그 줄만 틀렸다 | `39a09bf` (proposed) | `099f835`: `TestR13AFileToBeTakenBackThatMayBeAnotherIsMarked`, `TestR13JudgeTableWithOtherTimesOfMaking`(960칸) |
| R13-H2 runbook의 옛 build로 끝내는 길 | main의 code로 돌려 보았다: `.aeos-tmp`에 둔 파일이 사라지고, 이름을 바꾸거나 link하거나 복사한 반쯤 적용된 파일이 게시된다 | 글 `fe05ecf`, `fd9d5bf` | 없다(글이다) |
| R11-H1 열어 둔 파일에 쓴 것이 사라진다 | 바꿈, 지움, 거두기 모두 사라진다. main도 셋 다 잃는다 | 없음 | **열려 있다**: 경계 1a. `TestAWriteThroughADescriptorOpenedBeforeIsLost`는 잃는 것을 그대로 둔 test다 |
| R9-H2 내용 있는 directory가 옮겨진다 | 재현됨 | 표식의 이름만 `6441d31` (proposed) | 표식: `2c8d58e`. 나머지는 **열려 있다**: 경계 2 |
| R9-H3 증거가 모두 같은 것 | | 없음 | **열려 있다**: 경계 3 |
| R9-M3 읽은 것을 버린다 | 두 훑기의 앞의 것, 계획이 읽은 것, 둘 다 실패 | `6c2fedd` | `567ed2b`: `TestR13WhateverALookReadCountsForTheAge`. 이름의 대소문자만 바뀐 파일과, revision이 look마다 오는 동안에도 20초 안에 게시되는 것: `cd39dab` |
| R13-M1 수백 번 옮긴 뒤에 거절한다 | 256개를 옮겼다 되돌렸다 | `b5be25f` (proposed) | `cde5eec`: `TestR13TheWholePlanIsAskedBeforeAnythingIsMoved`, `TestR13WhatLosesItsTimeAfterThePlanWasAskedIsNotMoved` |
| R13-M2 묻기의 실패가 영영 "없다"가 된다 | 다시 띄울 때까지 거절했다 | `308cb66` (proposed) | `356de09`, `r13_statx_linux_test.go`(Linux에서 돌았다) |
| R13-M3 scope directory의 시각 없이 journal을 시작한다 | 시작했다 | `4c10ee6` (proposed) | `ec0925d` |
| R10-M3 정체만 보는 변형이 살아남는다 | 살아남았다 | 없음 | `f43bc90`(2026-12-27 고침. 앞서 있던 것과 견주어 세 경우다: 번호도 시각도 다르다, 번호는 다르고 시각이 같다, 번호는 같고 시각이 다르다) |
| R12-M1 runbook의 약속 | 글을 읽었고, 표식의 것은 돌려 보았다 | `0471cdc`, 글 `fe05ecf`, `19088f1` | `TestR13WhatTheStatusSaysOfADirectoryAtTheMarkWithAnApplicationLeft` |
| R10-H1(닫힘)의 돌리지 않았던 두 꼴 | | 없음 | `8e6194c`: 여덟 경우와 두 꼴, 지움의 게시 없음 |
| Claude L13-1, L13-3 test의 빈 곳 | 두 변형이 살아남았다 | 없음 | `a6114b1`, `c37cb26` |
| Claude L13-2 글 | 읽었다 | 글 `fd9d5bf` | 경계 1c |
| R9-M4 큰 revision의 시간 | | | **열려 있다**: merge된 code로 두 Mac에서 잰다 |

견주는 곳을 하나로 한 `0870795`(proposed)은 동작을 바꾸지 않는다: 그 앞과 뒤에 판정의 표와 matrix가 통과했다.

### main의 build와 (journal version 5)

[xbuild/run.sh](xbuild/run.sh)의 절 A, D, E, F, J다. main `7f88986`과 이 branch의 `8e6194c`를 각각 묶어 같은 directory에서 차례로 돌렸다(macOS, APFS).

- A(멈추지 않은 upgrade): 장부 version 2에서 3으로, 파일은 main이 이어 간 것과 같고 잃은 것이 없다.
- D, E, F(이 build가 쓴 것을 main이 만난다): 이 build가 적용의 단계 7–64에서 죽은 58가지에서 main은 아무것도 바꾸지 않고 게시하지 않으며, 다시 이 build가 그 적용을 끝낸다. 손으로 장부만 version 2로 되돌린 여섯에서도 main은 journal을 거절하고 아무것도 바꾸지 않는다. 장부를 지우고 main을 띄우면 `.aeos-tmp`에 둔 사용자의 파일을 잃는다(runbook이 적은 그대로다).
- J(main이 적용의 단계 7–17에서 죽었다): 열한 가지 모두 이 build는 거절하고 파일을 바꾸지 않는다. 여기서는 아무도 그 사이에 directory를 건드리지 않았고, 그때 main은 제 적용을 끝낸다. 옆으로 옮기고 새로 받는 셋과, 끝난 적용의 journal이 남은 하나도 전과 같다. 모두 게시 0이다.
- 절 B, C, G, H, I(전의 개발 build와, 멈춘 upgrade의 짝)는 version 5로 되풀이하지 않았다. B와 C는 이 build가 main의 journal을 이어받던 때의 것이고 J가 대신한다.

### Mutation

`go test -overlay`로 하나씩 넣었다(macOS). 새 결정마다 하나 이상, 모두 33개다. **처음 돌렸을 때 열이 살아남았다**(아래의 굵은 글). 둘은 test를 쓰던 때이고, 여덟은 그 뒤다. 그 자리마다 test를 더하거나 날카롭게 했고(여덟: `8e6194c`, `52e64c3`, `1ba2679`, `2936963`, `02f5666`, `426c155`) 이제 모두 잡힌다.

| 자리 | 변형 | 결과 |
|---|---|---|
| 나이(`aged`) | 앞의 훑기를 견주지 않는다 / 읽기가 실패해도 나이를 잇는다 | 둘 다 잡힘 |
| `judged`의 `draw` | 표시의 줄을 뺀다 | 잡힘 |
| 견줌(`who`) | 시각이 없으면 같다고 본다 / **둘 다 없으면 같다고 본다** / 내용을 보지 않는다 | 둘째가 살아남았고, 이제 잡힘 |
| 적기 | scope directory, 파일, directory의 "없다"를 거절하지 않는다 | 셋 다 잡힘 |
| 묻기 | 실패를 "없다"로 / 원인을 말하지 않는다 / 실패를 여느 변경으로 / **마지막 보기가 실패해도 옮긴다** / **마지막 보기가 시각을 묻는다** / **없어진 파일을 묻다 실패한 것을 다른 말로** / status가 말하지 않는다 / **사라진 파일을 실패로** / log가 말하지 않는다 | 넷이 살아남았고, 이제 잡힘 |
| 계획의 물음(`dated`) | 묻지 않는다 / 윗 directory를 뺀다 / 파일을 뺀다 / 제 차례에 다시 보지 않는다(둘) / **실패를 지나친다** | 하나가 살아남았고, 이제 잡힘 |
| 표식(`setMark`) | directory를 돌려 놓지 않는다 / 앞의 보기를 뺀다 / **남은 것을 세지 않는다**(둘) | 둘이 살아남았고, 이제 잡힘 |
| 그 밖 | L13-1의 기록을 내리지 않는다 / 계획이 읽은 것을 견주지 않는다 / **대소문자만 바뀐 것을 계획의 견줌에서 빼지 않는다** / 지울 directory의 번호를 보지 않는다 / **그 시각을 보지 않는다** | 둘이 살아남았고, 이제 잡힘 |

돌리지 못한 변형 하나: Linux에만 있는 `ENOSYS`의 갈래.

### 시간과 전체 실행

test를 다 더한 code `426c155`이다(그 뒤의 commit은 글뿐이다).

| 무엇 | `426c155` | `0870795`(제품의 마지막 큰 변경) |
|---|---|---|
| macOS 전체, 두 번째 Mac(10 core) | **통과, 276.0 s**(시작 때 load 17.9) | 통과, 248.0 s |
| 같은 Mac, `GOMAXPROCS=3` | **통과, 355.1 s**(시작 때 load 19.0) | 통과, 295.7 s(load 11.7) |
| Linux(arm64 container, ext4 volume) | **533 통과, 0 실패, 18 건너뜀, 60 s** | 526 통과, **1 실패**, 18 건너뜀, 62 s |
| `-race`, 같은 Mac | 이 회차의 test와 판정의 표만: 통과 | 전체: 통과, 416.5 s |

- `0870795`의 Linux 실패는 새 test `TestR13JudgeTableWithOtherTimesOfMaking`의 것이었다: ext4는 같은 tick에 만든 파일들에 같은 시각을 주어, 한 객체의 시각만 바꾸려던 seam이 둘을 바꾸었다. test를 고쳤고(`47f265a`) 제품은 그대로다. 고친 뒤 Linux에서 열 번 되풀이해 통과했다.
- `0870795`과 `426c155` 사이에서 제품이 바뀐 것은 status의 문장 하나(`0471cdc`)다. `-race` 전체를 `426c155`에서 되풀이하지 않았다.
- matrix는 34,710칸 가운데 25,200칸을 돌렸다. 리뷰 13차가 본 것과 같다.
- CI의 macOS: `be3d6b7`은 371.6 s였다(한도 600 s). 앞의 세 head에서 CI와 `GOMAXPROCS=3`의 비율이 1.11, 1.19, 1.25였으므로 이번은 330–445 s쯤이다: **추정이다.** 넓은 까닭은 `GOMAXPROCS=3`의 두 값이 load에 따라 갈렸기 때문이다.
- `internal/worker` 156.1 s, `cmd/worker` 0.6 s, `internal/telemetry` 0.9 s(`0870795`. 뒤의 둘은 `426c155`에서도 통과). gate의 smoke(`scripts/test-integration.sh -run TestP1GateSmoke`)는 `426c155`의 code로 첫 번째 Mac에서 통과했다(141.3 s). darwin, linux, windows, freebsd의 `go vet`, `gofmt`, `validate_bundle.py`, `git diff --check`는 깨끗하다. `adr_limits_check.py HEAD`는 전과 같다(같음 292, 고쳐짐 27).

### 확인하지 않은 것

- 시각을 말하지 않거나 묻기를 거절하는 실제 file system과 seccomp에서 돌리지 않았다: test의 seam과, Linux에서 닫힌 descriptor로 만든 `statx`의 오류로 했다.
- `make check`는 이 회차에 돌리지 않았다.
- 두 Mac 사이의 지연(R9-M4), 전원이 끊긴 뒤의 disk, Windows와 FreeBSD에서 돌리기, push 뒤의 CI.
## 리뷰 12차의 수정 (`8c88db3` 뒤의 commit, 2026-12-27)

구현한 agent(Claude Code)의 자체 검증이다: **독립 리뷰가 아니다.** finding을 닫는 것은 그것을 낸 reviewer다. 리뷰 12차(`8c88db3`, CI run 52011669391, 다섯 job 통과, macOS configsync 405.3 s): Codex FAIL, 새 문맥 Claude PASS와 낮은 것 셋. 결정과 한계는 [ADR-037](../../../docs/adr/ADR-037.md) "리뷰 12차의 수정", "제안: 소유자가 정할 경계 셋", "승인을 기다리는 것" 11–14다. **"(proposed)"가 붙은 commit은 소유자가 승인하지 않은 것에 기댄다.**

### finding마다: 고치기 전, commit, test

"고치기 전"은 그 test나 재현을 그 commit 앞의 code에서 돌려 본 것이다(macOS, APFS).

| finding | 고치기 전 | 제품 | 고친 뒤 |
|---|---|---|---|
| R12-H2 표식의 이름에 있던 directory를 옮긴다 | 재현됨 | `35d86c5` | 거절하고 그대로 둔다: `TestR12ADirectoryAtTheNameOfTheMarkRefusesTheScope` |
| R9-M3 다시 쓴 것을 보고도 나이를 잇는다 | 세 역사 모두 실패 | `e3c0c25` | `TestR12AFileSeenToBeWrittenBeginsItsAgeAnew`. 아무도 보지 못한 역사는 열려 있다: 경계 절의 4 |
| R12-M3 P9·P10 | 변형 둘이 살아남았다 | 없음 | `ddce8a8`: `TestR12AJournalWhoseLogCannotBeFlushedStays`, `TestR12AnApplicationIsUndoneFromItsEnd`. 둘 다 잡힌다 |
| R12-M2 disk의 digest에 시각과 link가 없다 | 만들어진 시각만 바꾼 disk의 digest가 같았다 | 없음 | `f627762`: 둘 다 든다. digest를 고친 것만으로는 matrix의 칸 수가 바뀌지 않았다(`7a3c63d`에서 35,526칸, 26,451 실행) |
| R12-M1 runbook의 약속 다섯 | 글을 읽었다 | 글 | `940e621` |
| R12-H1 main이 끝내지 못한 적용을 끝내며 옮겨진 반을 게시한다 | main의 실제 build로 재현됨: 게시 하나에 `other/e.md` | `f6dab3c` (proposed) | 거절한다. `TestR12AnApplicationMainDidNotEndIsLeftToMain`과 아래 "main의 build와" |
| R9-H3 시각이 없으면 남의 파일을 지운다 | Codex의 표: 없음/없음, 없음/있음, 있음/없음에서 다시 만든 파일이 사라졌다(`personal/`. `shared/`에서는 있음/없음에서 사라졌고 앞의 둘은 `.aeos-tmp`에 남아 기다렸다). 살아 있는 실행의 치움도 두 scope에서 지웠다 | `a7f0977` (proposed) | 기록에 시각이 없는 줄은 없어졌다(scope를 거절한다). 있음/없음: 두 scope에서 `.aeos-kept`에 있다. 치움: 그런 scope에서는 아무것도 꺼내지 않는다. `r12_born_test.go`의 넷 |
| R10-H1 되돌려 놓은 Worker의 파일이 지움을 게시한다 | 멈춤이 있는 꼴(`TestR11LimitAPlaceholderPutBackReadsAsAPathNotComeTo`가 그대로 통과했다)과 살아 있는 꼴(게시 하나에 `a.md`가 없고 표시도 없었다) | `980dcd2` (proposed) | 살아 있는 꼴: `a.md`가 표시되고 게시에서 빠지지 않는다. 멈춘 꼴: 되돌려 놓을 파일이 없다(Codex의 다른 두 꼴, log를 다 지닌 것과 시각을 바꾼 것은 그때 따로 돌리지 않았다. 2026-12-27에 test로 더해 돌렸다: "리뷰 13차의 수정"). 그 이름을 비우거나 다른 것을 둔 넷은 `TestR12NothingInTheStagingDirectoryMakesTheWorkersRemovalTheUsers` |
| R11-H1 마지막 순간에 그 이름에 놓이거나 쓰인 것이 사라진다 | 지움과 거두기에서 바꿔 놓은 것과 제자리에 쓴 것 넷 모두 사라졌다(rename 바로 앞에 임시 hook) | `980dcd2` (proposed) | 같은 넷 모두 `.aeos-kept`에 있다. (2026-12-27 고침, Claude L13-2) 그것은 Worker의 옮기기 **앞에** 그 이름에 놓인 것의 이야기다. 옮긴 바로 뒤 그 이름 위로 rename한 파일은 사용자의 경로에 놓이고 표시되며, Worker가 옮긴 파일은 disk에 없다(경계 1c). 남은 것은 경계 1의 셋이다 |
| R9-H2 내용 있는 directory가 옮겨진다 | 바꿈·되돌리기에서 재현됨 | 없음 | **열려 있다**: 경계 2. 이제 지움도 든다 |
| Claude L12-1 `came := x.o`가 살아남는다 | 읽었다 | `a7f0977` (proposed) | 가르던 경우(한쪽 시각이 없다)가 없다 |
| Claude L12-2 | 읽었다 | `980dcd2` (proposed) | 그 code를 지웠다 |
| Claude L12-3 되돌리는 값 | 글이 없었다 | 글 | `940e621` |
| R9-M4 큰 revision의 시간 | | | **열려 있다**: merge된 code로 두 Mac에서 잰다 |

### main의 build와

`xbuild/run.sh`의 새 절 J다. main `7f88986`과 이 branch의 build를 각각 묶어 같은 directory에서 차례로 돌렸다(macOS, APFS). 이 build는 `f6dab3c`와 `980dcd2`로 두 번 돌렸고 결과가 같았다.

- main이 적용의 단계 7–17에서 죽은 11가지: 이 build는 모두 거절하고 그 scope의 directory와 저장된 것을 바꾸지 않는다. 장부는 version 2로 남는다. main을 다시 띄우면 그 적용을 끝내고, 파일은 main 혼자 한 것과 같고, 게시는 0이다. (main은 이 build가 version 3으로 올려 쓴 **다른** scope는 따르지 못한다.) 다시 이 build를 띄우면 그 scope를 이어 따른다.
- 벗어나는 길(단계 10, 13, 16에서 죽고, `d`의 이름을 바꾸고, head가 돌아간 뒤): 거절, 게시 0. runbook대로 옆으로 옮기면 head의 파일로 새로 시작하고 게시 0이다. 같은 역사를 `8c88db3`에서 돌리면(단계 13, 16, 17) 게시가 하나 나가고 옮겨진 파일이 들어 있었다.
- 끝난 적용의 journal이 남은 경우(손으로 되돌려 놓았다: main에는 그 사이의 단계가 없다): 손을 대지 않아도 이어받고, 표시와 게시가 없다.

### Mutation

`go test -overlay`로 하나씩 넣었다(macOS).

| 자리 | 변형 | 결과 |
|---|---|---|
| main의 journal(`loadJournal`) | 끝나지 않은 것도 읽는다 / 끝난 것도 거절한다 | 둘 다 잡힘 |
| 시각의 물음(`tree.probe`, `refusalCode`) | 파일의 시각이 없어도 된다 / 0이어도 된다 / directory의 시각을 묻지 않는다 / 까닭의 낱말을 말하지 않는다 | 넷 다 잡힘 |
| `apply.no_birth_time` | 파일을 보지 않는다 / 윗 directory를 보지 않는다 / 그 규칙의 낱말로 말하지 않는다 | 셋 다 잡힘 |
| 시각의 견줌(`remade`, `uncertainly`, `ownJournal`) | 적힌 시각이 없으면 같다고 본다 / 시각만 다른 파일을 사용자의 것으로 본다 / 다시 mount된 directory의 시각을 거기서 보지 않는다 / scope directory의 시각을 보지 않는다 | 셋 잡힘. **셋째는 살아남았다**(뒤의 같은 물음이 막아 하는 일은 같고 말하는 까닭만 다르다): `TestR12ARemountedDirectoryMadeAtAnotherTimeWaitsAsRemounted`를 더했고 이제 잡힌다 |
| 꺼내기(`takeAway`, `tree.take`) | 마지막 보기를 뺀다 / 대신하는 rename을 쓴다 / 다른 이름을 적지 않는다 / 다른 이름으로 하지 않는다 | 셋 잡힘. **셋째는 살아남았다**: `TestR10NothingAtTheNameIsReplaced`에 옮긴 직후의 멈춤을 더했고 이제 잡힌다 |
| 판정(`judged`의 `take`·`draw`) | 살아 있을 때도 "하지 않았다" / 둘 다 비었으면 여느 변경 / 살아 있을 때도 여느 저장 / 저장의 줄을 뺀다 / 거두기에서 둘 다 빈 줄을 뺀다 / 표시하지 않는다 / 사용자의 것으로 적지 않는다 / 보관할 것으로 적지 않는다 / 돌려 놓은 것을 표시하지 않는다 | 아홉 다 잡힘 |

### 시간과 전체 실행

| 무엇 | 전(`f9c3b52`나 `8c88db3`) | `1e220b3`(물음 6까지) | `980dcd2`(모두) |
|---|---|---|---|
| macOS 전체, 두 번째 Mac(10 core) | 280.8 s | 259.3 s | **249.6 s** |
| 같은 Mac, `GOMAXPROCS=3` | 364.9 s | 310.1 s | **297.5 s** |
| Linux(arm64 container, ext4 volume) | 512 통과, 18 건너뜀 | 통과, 65 s | **514 통과, 18 건너뜀, 56 s** |
| `-race`, 같은 Mac | 479.5 s | 끝까지 돌리지 않았다 | **413.5 s** |

모두 실패 0이다. matrix는 34,710칸 가운데 25,200칸을 돌렸다(지움의 경계가 줄었다). CI는 `8c88db3`에서 405.3 s였다. 앞의 두 head에서 CI와 `GOMAXPROCS=3`의 비율이 1.11과 1.19였으므로 `980dcd2`는 330–355 s쯤이다: **추정이다.** `internal/worker` 156.4 s, `cmd/worker` 0.6 s, `internal/telemetry` 0.9 s(두 번째 Mac), gate의 smoke(`TestP1GateSmoke`) 159.8 s(첫 번째 Mac)도 통과했다. darwin, linux, windows, freebsd의 `go vet`은 깨끗하다.

첫 번째 Mac에서 다른 작업과 함께(load 25–37) 돌린 전체 실행 하나에서 `TestAnApplicationIsNoChangeOfTheDirectory`가 실패했다: 한 scope의 적용이 끝나기 전에 다른 scope의 파일만 보고 견주는 test였다(Claude 리뷰도 load 30–45에서 한 번 보았다). 두 적용의 끝을 기다리게 고쳤다(`d6af0e1`).

### 확인하지 않은 것

- 시각을 말하지 않는 실제 file system에서 돌리지 않았다: test의 seam으로 했다. 어느 file system이 그런지는 ADR-037의 14와 "남는 것" (나)에 돌려 본 것과 문서로만 아는 것을 갈라 적었다.
- 새 거절 때문에 지금 따르던 PC가 거절되는지는 모른다. Docker Desktop의 bind mount, XFS, btrfs, FUSE는 돌리지 않았다.
- 한 묶음의 지움에서 사용자의 삭제가 표시되는 일이 실제로 얼마나 잦은지 재지 않았다.
- 두 Mac 사이의 지연(R9-M4), push 뒤의 CI.

## 리뷰 11차의 수정 (`e15f562` 뒤의 commit, 2026-12-27)

구현한 agent(Claude Code)의 자체 검증이다: **독립 리뷰가 아니다.** finding을 닫는 것은 그것을 낸 reviewer다. 리뷰 11차(`e15f562`, CI run 51994314455, 다섯 job 통과, macOS configsync 571.9 s): Codex FAIL(닫힌 것 R9-H1, R9-H4, R9-M1, R10-M1), Claude PASS와 낮은 것 셋. 결정과 한계는 [ADR-037](../../../docs/adr/ADR-037.md) "리뷰 11차의 수정", "제안: 소유자가 정할 경계 셋", 결정 C의 2026-12-27 문단이다. 새 장치를 더하지 않고 원인을 뺐다: 이 회차에서 지운 것은 온전히 들어온 파일의 2초 길과 glance의 읽기, 복구의 표시(`markLeft`, `half`), journal을 손으로 지우는 길이다.

### finding마다: 고치기 전, commit, test

| finding | 고치기 전 | 제품 | test |
|---|---|---|---|
| R11-H3 git의 보고를 지우는 일이 옆 directory의 파일을 지운다 | 실패를 보았다 | `44ef1b6` | `TestR11OnlyGitsOwnReportOfItsEndIsRemoved` |
| R9-H3 `reborn`: 복구가 본 것을 증거로 적는다 | 여덟 경우 모두 다시 만든 파일을 지웠다 | `e5164a2` | `TestR11WhatARecoveryFindsIsNoEvidence`(제안된 칸에 기댄다) |
| R10-H3 표식의 꼴과 같은 남의 파일을 지운다 | 실패를 보았다 | `31b0c8b` | `TestR9WhatStandsAtTheNameOfTheMarkIsNotDeleted`, `TestR11MarkingLeavesNothingBeside`. main에서 올린 장부: `TestR11TheMarkTheRecordNamesStaysOverAnUpgrade` |
| R11-M1, R9-M3 attribute가 게시를 붙잡는다, 초안의 `half`가 2초에 나간다 | 다섯 경우 실패 | `7c32d36` | `TestR11AttributesDoNotHoldASavedFileBack`, `TestR11HalfADraftIsNotPublishedAfterItsMove`, `TestR11AFileMovedToItsPathWaitsAsAnyOther`, `TestR11AHalfThatWasReadAsSomethingElseDidNotStay`, `TestR11AnAgeIsNotKeptOverATimeNobodyWatched` |
| R11-M2 시각이 없는 `shared/`를 다시 mount하면 약속한 표시가 없다 | 표시를 더하지 않고 약속을 거두었다: 기다린다 | `9650b56` | `TestR11ASharedDirectoryRemountedWithNoBirthTimeWaits` |
| R11-M3 거절될 scope의 장부가 써진다 | 여섯 경우 가운데 넷에서 `state.json`이 써졌다 | `1110fa7` | `TestR11NothingStoredOfAScopeChangesOnceItIsRefused` |
| R11-H2 옛 build가 새 칸을 무시하고 읽는다 | version을 4로 두면 test가 실패한다 | `843e70c`(**제안, 승인되지 않았다**) | `TestStoredAJournalThisWorkerDoesNotReadIsRefusedAndNothingIsWritten`, `TestStoredNothingThisWorkerLeavesIsReadByMain` |
| R10-H2, R11-M4 손의 길이 반쯤 된 것을 게시한다 | Codex의 재현을 읽고 길을 바꾸었다(옛 길은 고치지 않고 없앴다) | `9650b56`, runbook `1959342` | `TestR11AScopeSetAsideComesAnewAndOnlyWhatIsCopiedBackIsPublished`(12칸), `TestR11WhatIsCopiedBackTooEarlyIsHeldAndNotLost`, `TestR11ARecoveryGoesOnPastAPathThatWaits` |
| R10-M3 정체만 뺀 변형이 살아남는다 | 변형이 살아남았다 | 없음 | `TestR10ARemovalIsOfTheDirectoryThatWasTold`(시각을 말하는 곳과 말하지 않는 곳) |
| R11-M5 살아남은 변형 둘, 잃은 것이 0 byte인 test | 둘 다 살아남았다 | 없음 | `TestR11ARecoveryGoesOnPastAPathThatWaits`, `TestR11AnUndoingWhoseFileIsNotWhereItTookItIsNotDone`, `TestR10ASaveTakenOutByAnUndoingGoesBackAfterTheLogLostItsEnd`(옮긴 뒤의 모든 기록에서 멈추고, 적어도 한 멈춤에서 실제로 byte를 잃었는지 본다) |
| Claude N1 저장의 표시(`half`의 한 갈래) | 그 code를 지웠다 | `9650b56` | 필요 없다 |
| Claude N2 Worker의 파일을 내리는 일 | 변형이 살아남았다 | 없음 | `TestR11TheWorkersOwnFilesAreFlushedBeforeTheyAreNamed` |
| Claude N3 CI의 시간 | 571.9 s | 없음 | 아래 "시간" |
| R10-H1(link), R11-H1, R9-H2, R9-H3의 남은 것 | **열려 있다**: 소유자가 정한다 | 없음 | `TestR11LimitAPlaceholderPutBackReadsAsAPathNotComeTo`, `TestR11LimitADirectoryWhosePlaceIsTakenIsKept`가 지금의 동작과 되찾는 길을 고정한다 |
| R9-M4 큰 revision의 시간 | **열려 있다**: merge된 code로 두 Mac에서 잰다 | 없음 | 없음 |

**다시 열어 둔 것 하나.** `TestAFileWrittenAgainWithItsTimeSetBackDidNotStay`가 고정하던 역사(R9-M3의 "repeat")의 한 부분은 이제 한계다: 12초 동안의 모든 look이 같은 쓰다 만 내용을 읽고 그 사이에 다른 내용이 있었으며 쓰는 쪽이 매번 수정 시각을 되돌리면 게시된다. 총괄 agent가 정한 규칙(내용을 다시 읽어 같으면 나이를 잇는다)의 값이고, ADR-037 결정 C에 적었다.

**log와 경로.** 총괄 agent는 status와 log가 기다리는 경로를 말하게 하라고 했다. log에는 경로를 적지 않았다: [ADR-024](../../../docs/adr/ADR-024.md)의 승인된 규칙이 막는다. log는 까닭의 낱말과 `see`(볼 곳)를 말하고 경로와 directory는 `config status`가 말한다.

### 시간: 같은 disk를 남기는 멈춤은 하나만 돌린다

다시 뜬 Worker가 아는 것은 disk뿐이다. 두 멈춤이 남긴 disk(모든 이름의 정체, mode, 내용)가 같으면 그 뒤의 시작도 같다. 그래서 disk의 digest(`onDisk`)를 경계마다 적고 같은 것은 하나만 돌린다(`79cc598`, `5296e1c`). 오류로 끊는 칸은 실행이 이어지므로 줄이지 않았다. 더 뺀 것:

- 장부의 기록이 실패하는 실행을 그 기록 **앞에서** 끝내는 칸(기록이 성공하는 실행의 칸과 같다). 읽어서만이 아니라 한 번 견주었다: 빼는 칸 852개 가운데 825개를 두 실행에서 모두 돌려 경계의 줄, 복구의 경계, 판정, 돌려준 오류, 할 수 있던 행동이 같았고 다른 것은 0이었다(경계의 이름에 든 시각만 지우고 견주었다). 나머지 27개는 하나씩 짝짓지 않았다(`f9c3b52`).
- 둘째 멈춤의 묶음 하나(겹친 directory의 묶음이 품는다), 거절된 scope의 칸 28 → 7.
- `TestARunThatDiedHoldsNoDescriptor`는 다른 test가 돌 수 없는 동안 30초를 썼다. 한 묶음의 실행을 나란히 돌리고 끝난 뒤에 센다. 잃은 것: 새는 실행을 하나로 짚지 못하고 묶음으로 짚는다. 적용의 끝에서 닫지 않는 변형을 여전히 잡는다(열린 것 178, 전 5).
- 다른 test와 함께 돌 수 있는 여느 test 열하나를 나란히 돌린다.

| test | 전 | 뒤 |
|---|---|---|
| `TestTheDirectoryProtocolEndsAfterASecondStop` | 멈춤 둘의 칸 5,857 | 725 |
| `TestTheDirectoryProtocolEndsByItself` | 경계마다 셋 | 장부가 써지는 실행은 다른 disk마다, 실패하는 실행은 기록 뒤만 |
| `TestPlacementInterleavings` | 41,558칸(31,459 실행) | 35,526칸(26,451 실행) |
| package 전체, 두 번째 Mac(10 core) | `34c65f2` 381.2 s, `79cc598` 299.3 s, `5a72cf1` 310.7 s(다른 작업의 test와 함께) | `f9c3b52` **280.8 s**(530 test) |
| package 전체, 같은 Mac에서 `GOMAXPROCS=3` | `e15f562` 479.2 s | `5a72cf1` 376.8 s, `f9c3b52` **364.9 s** |

CI의 macOS runner는 core가 셋이다. `e15f562`가 그 CI에서 571.9 s였고 이 Mac에서 `GOMAXPROCS=3`으로 479.2 s였다. 그 비율이면 `f9c3b52`는 CI에서 435 s쯤이다. **추정이다**: 이 Mac의 core는 열이고 file system 호출은 그 수에 묶이지 않는다. 이 묶음의 CI는 아직 없다.

### Mutation

`go test -overlay`로 하나씩 넣었다. 줄인 test가 잡던 것을 잃지 않았는지는 같은 변형을 줄이기 전의 test(`34c65f2`)와 줄인 뒤의 test에 대어 보았다.

| 자리 | 변형 | 줄이기 전의 sweep | 줄인 뒤의 sweep | package의 나머지 |
|---|---|---|---|---|
| directory의 기록(`owndirs.go`) | 지움 앞을 내리지 않는다, 지워진 것을 "안 했다"로, 안 한 것을 "지웠다"로 결론짓는다, 없어진 것을 말하지 않는다, 만든 것을 적지 않는다, 제 의도를 결론짓는다, `making`의 결론을 바꾼다(P2–P5, P7, P8, P11) | 일곱 다 잡힘 | 일곱 다 잡힘 | |
| 같은 자리 | 만들기 앞을 내리지 않는다(P1), 지운 것을 적지 않는다(P6) | 살아남음 | 살아남음 | 잡힘: `TestWhatIsOnTheDiskBeforeEachActOfTheProtocol`, `TestARemovalWithoutItsOutcomeUnderAnIdentityGivenAgain`와 `TestARunThatDiedHoldsNoDescriptor` |
| `conclude` | 끝내기 앞을 내리지 않는다(P9) | 살아남음 | 살아남음 | **살아남음** |
| 되돌리기 | 앞에서부터 되돌린다(P10) | 살아남음 | 살아남음 | **살아남음** |
| 옮기기의 판정(`placement.go`, X2–X4) | 셋 | 셋 다 잡힘 | 셋 다 잡힘(`TestPlacementInterleavings`) | |
| 같은 자리 | 되돌리기의 첫 오류를 버린다(X1) | 살아남음 | 살아남음 | 잡힘: `TestAFailedSettlingMarksWhatItFoundUncertain`, `TestR7NoRebindWhileAJournalExists` |
| 이 회차에 test가 없던 곳 | 정체를 견주지 않는다, 첫 오류에서 멈춘다, 다시 서 있을 때의 오류를 뺀다, 제 파일을 내리지 않는다, 옮기기의 기록을 내리지 않는다, journal을 version 4로 쓴다, 묻지 않고 장부를 쓴다 | | 일곱 다 잡힘(이름한 test) | |

줄인 sweep이 놓친 것은 줄이기 전에도 놓치던 것뿐이다. "줄인 뒤"의 P와 X는 `5a72cf1`의 sweep으로 돌렸다. `f9c3b52`의 sweep으로는 matrix를 가르는 X2–X4와 P3을 되풀이했고 넷 다 잡혔다. "나머지"는 긴 sweep 셋과 `TestTheProductsPaceAcrossTwoPCs`를 뺀 package 전체다. P9와 P10은 이번에 넣은 code가 아니다. 결과가 같다고 보인 것이 아니라 **가르는 test가 없었다**. (2026-12-27 고침, 리뷰 12차 R12-M3: 여기에 P9는 전원이 끊긴 때만, P10은 경로들이 서로 기대는 때만 다를 수 있다고 읽었다고 적었던 것은 틀렸다. log를 내리는 일이 실패하면 P9가, 서로 상관없는 두 경로의 되돌리기 사이에 멈추면 P10이 드러난다. 위 "리뷰 12차의 수정"의 두 test가 가른다.)

### 실행한 명령과 결과

code와 test는 `f9c3b52`가 마지막이다. 그 뒤의 commit은 문서와 기록뿐이다. 두 번째 Mac에서는 다른 작업도 돌고 있었다.

| 명령 | 어디서 | 결과 |
|---|---|---|
| `go test -count=1 ./internal/worker/configsync` | 두 번째 Mac, macOS arm64, APFS | 통과, 280.8 s. 시작할 때 load average 8.6 |
| 같은 것, `GOMAXPROCS=3` | 같은 Mac | 통과, 364.9 s |
| 같은 package(ext4 volume, superuser) | Linux arm64 container | 통과 512, 실패 0, 건너뜀 18, 72 s |
| `go test -race -count=1 -timeout 60m ./internal/worker/configsync` | 두 번째 Mac | 통과, 479.5 s |
| `go test ./internal/worker ./cmd/worker/... ./internal/telemetry` | 두 번째 Mac | 통과(158.5 s, 0.6 s, 1.0 s) |
| `go vet` (`internal/worker`, `cmd/worker`, `internal/telemetry`) | darwin, linux, windows, freebsd | 넷 다 0 |
| `make docs-check` | 첫 번째 Mac | 종료 code 0 |
| `adr_limits_check.py HEAD`, `registry_rules_check.py`, `instruction22_reach.py` | 첫 번째 Mac | 종료 code 0. 한계의 줄: 같음 292, 고쳐짐 27(덧붙음 21, 다시 씀 6), 더해짐 0, 없어짐 0. 규칙에 걸린 것 0 |
| `scripts/test-integration.sh -run TestP1GateSmoke` | 첫 번째 Mac | 종료 code 0 |

### 제안 commit을 뺄 수 있는가

**`git revert`만으로는 더 이상 빠지지 않는다**(2026-12-27, 사본에서 해 보았다). 새것부터 아홉(`0a37e4e`, `843e70c`, `7df1e40`과 10차의 test·글 여섯)은 충돌 없이 빠지고, 그 앞의 일곱(`3bf7479`, `2c1fed0`, `3308780`, `1295eed`, `ce74227`, `b077d75`, `2323c31`)은 충돌한다: 이 회차의 `e5164a2`가 적어 둔 시각 위에 서 있기 때문이다(code는 `placement.go`, `sync.go`, `apply.go`, `binding.go`, `owndirs.go`, `status.go`). 소유자가 저장하는 칸을 승인하지 않으면 손으로 빼야 하고, 그때 R9-H3와 R10-M3, R11-H2가 다시 열린다. 그렇게 빼 보지는 않았다. 앞 회차의 "뺄 수 있다"는 `03ad319`까지의 것이다.

### 하지 않은 것, 재지 않은 것

- `making`의 기록과 그 앞의 내림은 `e5164a2` 뒤로 결론을 바꾸지 않는다(결론이 언제나 `not`이다. code를 읽은 것이다). 지울 수 있을지 모르나 이번에 지우지 않았다: 기록의 순서를 바꾸는 일이라 따로 본다.

- 두 Mac 사이의 지연(모든 파일이 12초가 된 뒤와 큰 revision). 소유자 결정 29·30의 조건이다.
- version 5로 되풀이한 두 build의 교차 실행(저장 형식의 표). reader의 규칙은 test에 있다.
- 새 길을 두 Mac 사이에서 사람이 runbook만 보고 해 본 것. test가 같은 걸음을 한다.
- 전원이 끊긴 뒤의 disk, Windows와 FreeBSD에서 돌리기(`go vet`만 했다).
- CI: 이 묶음은 push 전이다.

## 리뷰 10차의 수정 (`dc5d200` 뒤의 commit, 2026-12-27)

구현한 agent(Claude Code)의 자체 검증이다: **독립 리뷰가 아니다.** finding을 닫는 것은 그것을 낸 reviewer다. 결정과 한계는 [ADR-037](../../../docs/adr/ADR-037.md) "리뷰 10차의 수정"(L–O), "만들어진 시각을 적어 두고 같은지로 견준다", 한계 22·23, "승인을 기다리는 것" 10–12다. 소유자 결정 30의 원문은 [context/audits/2026-12-27_OWNER_DECISION_30.md](../../audits/2026-12-27_OWNER_DECISION_30.md)다.

### finding마다: 고치기 전, commit, test

"전"은 이름한 test나 재현을 고치기 전의 code에서 돌린 것이다. Codex의 `TestZZ…`는 commit되지 않은 reviewer의 것이라 글로 적힌 순서대로 다시 지었다.

| finding | 고치기 전 | 제품 | test |
|---|---|---|---|
| R10-H1 결과를 잃은 지움이 삭제로 게시된다 | 재현됨: 꺼낸 파일이 지워진 꼴과 이름이 바뀐 꼴 둘 다 `b.md` 없이 게시했다 | `1f4966a` | `TestR10ARemovalWhoseOutcomeIsLostIsNoDeletionOfTheUsers` |
| R10-H2 runbook대로 journal을 지우면 반쯤 된 revision이 게시된다 | 재현됨: `personal/`의 38칸 가운데 30칸이 끊긴 revision의 파일이나 지움을 게시했다 | `1181dfb` | `TestR10TheWayOutPublishesNothingOfAnApplicationOfSeveralPaths`, `TestR10WhatIsHalfMadeIsMarkedOnlyWhileARecoveryWaitsForAPerson` |
| R10-H3 표식의 꼴을 닮은 파일을 지운다 | 재현됨: 여덟 꼴 가운데 여섯을 지웠다(짧은 것과 빈 것은 전에도 두었다) | `f59e8a3` | `TestR9WhatStandsAtTheNameOfTheMarkIsNotDeleted` |
| R9-H1 대소문자만 바꾼 이름이 표시를 벗어난다 | 넷 가운데 둘이 재현됨(파일 없이 head가 움직인 것, 윗 directory의 이름이 바뀐 것). 나머지 둘은 재현되지 않았고 회귀로 둔다 | `b931f54` | `TestR10AMarkCoversItsPathUnderAnotherSpelling` |
| R9-H2 내용 있는 directory가 제자리를 떠난다 | 재현됨: 지움, 바꿈, 새 파일의 되돌리기, 바꾼 파일의 되돌리기 | 지움 `1f4966a`, 새 파일의 되돌리기 `4144263`·`646e077` | `TestR10ADirectoryAtThePathOfAFileToBeTakenOutIsNeverMoved`, `TestR10ADirectoryAtThePathOfAFileTheWorkerTakesBackIsNeverMoved`. **바꿈과 바꾼 파일의 되돌리기는 열려 있다**(소유자 결정 30의 조건을 채우지 못한다) |
| R9-H3 만들어진 시각이 남의 directory를 막지 못한다 | 재현됨: 시각을 되돌린 꼴 8/8, Worker가 만든 directory가 다시 만들어진 꼴 4/4에서 사용자의 파일이 바뀌거나 사라졌다 | `2323c31`·`1295eed`(**제안, 승인되지 않았다**) | `TestR10ADirectoryMadeAnewIsToldWhateverItsBirthTimeSays`, `TestR10WhatIsMadeAnewWhereTheWorkerCreatedStays`(40칸, 뒤에 20칸) |
| R9-H4 앞 directory의 "예"가 남는다 | 재현됨: 정체가 같은 새 directory에 썼다 | `eb1b8dc` | `TestR10ADirectoryThatIsAnotherAndAnswersNoIsLeftAlone` 외 셋 |
| R9-M1 둘째 멈춤이 여느 저장을 표시한다 | 재현됨: 두 scope, 첫 멈춤의 세 자리 | `1f4966a` | `TestR10ASaveAtAPathTheWorkerHadNotComeToIsOrdinaryAfterASecondStop` |
| R9-M3 낡은 digest("rename") | 재현됨: glance만 있는 꼴과 look이 낀 꼴 | `a3e5f73` | `TestR10AGlancesReadingHoldsOnlyForTheStampItWasTakenWith` |
| R9-M3 되돌린 수정 시각("repeat") | 재현됨(앞 절 "원인 G의 둘째") | `79ecf22`. 소유자 결정 30이 조건부로 승인했다. 두 Mac의 측정이 남았다 | `TestAFileWrittenAgainWithItsTimeSetBackDidNotStay` |
| R10-M1 표시 아래의 파일이 나머지를 막는다 | 재현됨: 일곱 look 뒤에도 옆 파일이 옛 내용 | `b931f54` | `TestR10WhatIsBelowAMarkedPathDoesNotHoldUpTheRest` |
| R10-M2 status와 log가 까닭을 말하지 않는다 | 재현됨: 지나갈 수 없는 directory, log의 `internal` 하나 | `045585b`, `eb1b8dc` | `TestR10TheStatusSaysItDidNotAskWhereItCannotLook`, `TestR10TheLogNamesWhyARecoveryWaits`, `TestR10EveryCauseOfTheLogIsInTheRunbook` |
| R10-M3 m8을 가르는 test가 없다 | 제품은 옳았다. test가 없었다 | 없음 | `TestR10ARemovalIsOfTheDirectoryThatWasTold` |
| R9-M4 큰 revision의 시간 | **열려 있다**: merge된 code로 두 Mac에서 잰다 | 없음 | 없음 |
| low: 묶음 내리기, `emptyDirAt`, 물음의 셋째 답(Claude) | test가 없었다 | 이음매 `flushed`(`b0dfb64`) | `TestR10EveryGroupOfTheEndingIsFlushedAndItsFailureIsHeard`, `TestR10OnlyAnEmptyDirectoryIsTheOneMade`, `TestR10AQuestionThatWasDisturbedIsNoRefusal` |
| low: `fast_import_crash_*` | 재현됨: 죽은 명령마다 하나가 남았다 | `17a4462` | `TestR9AProposalHoldsOnlyWhatItsLookRead`의 "crash" |

같은 묶음에서 총괄 agent의 지시로 더 닫은 것: 되돌리기에서 남의 directory가 옮겨지지 않게 했고, 만들어진 시각이 어느 쪽에서든 없으면 identity와 내용만으로 지우지 않는다(두 scope). 사용자의 파일이 든 directory가 look 앞에 놓인 경우는 `TestAUsersFileInADirectoryPutThereBeforeTheWorkerLooksStays`가 고정한다.

### 없어진 code와 규칙

`refuses`와 기억한 "예", 표식을 읽을 때의 공백 지우기와 hex 풀기, `readAt`의 크기와 수정 시각, plan의 정확히 같은 이름만 보던 검사, `settleAll`의 "처음 적힌 옮기기" 규칙과 oracle의 `unmade`, `take`와 `tree.move`의 방향, `unspot`, `journal.since`와 clock을 견주던 규칙(뒤의 것은 제안 commit과 함께).

### Mutation

`go test -overlay`로 하나씩 넣고 그 자리에 닿는 test 묶음을 돌렸다(두 Mac). 처음에 살아남은 것은 test를 더하고 그 변형만 다시 돌렸다. package 전체를 변형마다 돌린 것은 아니다. 변형은 쉰하나이고 마흔여덟이 잡힌다. 남는 셋은 표에 적었다.

| 자리 | 변형 | 결과 |
|---|---|---|
| 지움이 Worker의 파일 위로 옮긴다(`onto`, `moveOnto`, `spot`, `judged`) | 빈 이름으로 옮긴다, 바로 앞에서 보지 않는다, stamp를 견주지 않는다, 쓰인 것을 그대로 받는다, "서 있으면 하지 않았다"를 뺀다, 기록하지 않는다, 내리지 않는다, Worker의 것으로 적지 않는다, 표시 없는 빈 파일로 만든다 | (2026-12-27 고침, 리뷰 11차) 여덟이 잡혔다. "내리지 않는다"는 잡히지 않고 있었다(Claude 리뷰의 S3, package 전체를 통과했다). 이제 `TestR11TheWorkersOwnFilesAreFlushedBeforeTheyAreNamed`가 잡는다 |
| 같은 자리, 처음에 살아남은 셋 | 마지막 보기(`still`)를 뺀다 / 둘째 시도에 첫 파일의 stamp를 쓴다 / 파일이 없어진 뒤 기록을 지우는 줄을 뺀다 | 앞의 둘은 `TestR10ASaveBeforeTheLastLookIsNeverMoved`와 `TestR10NothingIsMovedOverWhatIsNotTheWorkersOwnFile`의 더한 단언이 잡는다. 셋째는 같은 동작이라 **그 줄을 지웠다**(`3d39532`) |
| 새 파일의 되돌리기(`withdraw`) | 판정에서 뺀다, identity로 알아보지 않는다, directory를 사용자의 것으로 보지 않는다, 옮기기의 기록을 내리지 않는다 | 넷 다 잡힌다. 뒤의 둘은 test를 더한 뒤다(`TestR10ASaveTakenOutByAnUndoingGoesBackAfterTheLogLostItsEnd`) |
| 같은 자리 | Worker의 파일이 그 이름에 다시 서 있을 때의 오류를 뺀다 | (2026-12-27 고침, 리뷰 11차) 닿는 길이 있다. `TestR11AnUndoingWhoseFileIsNotWhereItTookItIsNotDone`이 잡는다 |
| 복구가 끝까지 판정하고 표시한다(M. (2026-12-27 고침, 리뷰 11차) 표시는 지웠다: 이 행의 code는 없다) | 반쯤 된 것을 표시하지 않는다, 이어 할 수 없는 journal의 경로를 표시하지 않는다, 언제나 표시한다, 표식을 보지 않는다 | 넷 다 잡혔다 |
| 같은 자리 | 첫 오류에서 되돌리기를 멈춘다 | (2026-12-27 고침, 리뷰 11차) "결과가 같다"는 **틀렸다**: 뒤의 경로가 되돌려지지 않은 채 남는다. 이제 `TestR11ARecoveryGoesOnPastAPathThatWaits`가 잡는다 |
| 만들어진 시각(제안. `binding.go`, `owndirs.go`, `placement.go`, `sync.go`, `ledger.go`) | 스물셋 | 스물셋 다 잡힌다. 처음에 살아남은 일곱(지운 것과 만든 것의 시각 둘, 저장을 되돌려 놓기, 치우기 둘, 표식 없는 remount, 다른 것으로 드러난 `shared/`)은 test를 더했다(`1d6d990`, `2f65ca0`, `e364409`, `97b9fb9`) |
| 앞 회차의 공백과 low | m8, a1b, a1c, 첫 묶음 뒤를 내리지 않는다, 방해받은 물음을 거절로 읽는다, 죽은 git의 보고를 지우지 않는다 | 여섯 다 잡혔다 |

앞의 네 원인(표식의 bytes, 물음, 표시의 경계, glance의 stamp)에는 이 회차의 변형을 따로 넣지 않았다: 고치기 전의 code에서 실패한 test가 그 몫이다.

### 잰 것

| 무엇 | 전 | 뒤 |
|---|---|---|
| 파일 1,990개를 지우는 revision(macOS 하나, disk로 내리는 것까지, 셋) | 1.49·1.70·1.62 s (`a058e8e`) | 1.98·2.05·1.98 s (`646e077`의 code) |
| 새 파일 1,990개의 되돌리기(적용이 실패할 때만) | 14.55·14.14·14.11 s | 13.66·14.01·14.02 s. 처음의 code(`4144263`)는 23.10·24.74·24.50 s였다: 경로마다 한 번 더 내렸다 |
| file system에 묻기 하나 | 없음 | 0.87 ms(2,000번의 평균, 임시 directory, APFS) |

이 표의 첫 시도(0.2 s)는 버렸다: 파일이 한도(2,000)를 넘어 revision이 거절된 것을 잰 것이었다.

**만들어진 시각을 주는 file system.** 재서 확인: APFS, ext4(Docker volume), overlay, tmpfs는 준다. HFS+와 exFAT는 주지만 원자적 교환이 없어 Worker가 거절한다. 재지 않았다: XFS, btrfs, f2fs, 다른 kernel. 문서로만 아는 없는 곳: inode가 128 byte인 ext4, ext4 driver로 붙인 ext3, XFS v4. 없는 곳에서의 비용(test의 이음매로): 여느 적용은 표시 0, 실패한 적용은 놓은 파일이 모두 표시로 남고(셋 가운데 셋), 멈춘 뒤에는 놓은 경로마다 `config resolve`가 하나씩 든다.

**inode 변경 시각(macOS).** 파일을 읽기, Quick Look의 작은 그림(`qlmanage -t`), `mdls`·`mdimport`는 바꾸지 않았다. extended attribute 쓰기와 mode 바꾸기는 바꾸었다. Finder나 편집기로 여는 것은 재지 않았다.

### 기록을 바로잡는다

- **`1723cd6`과 `16f1650`은 Windows와 FreeBSD에서 build되지 않는다**(2026-12-27). runbook의 commit이 `internal/worker/configsync/birth_other.go`를 함께 지웠다. `10c78ee`가 되돌려 놓았다. 앞의 commit은 고쳐 쓰지 않았다: bisect할 때 이 둘은 macOS와 Linux에서만 쓴다.
- `796b718`의 commit message에 틀린 것이 둘 있다: "fec3d7e's recovery"는 `fce56cd`의 것이고 "30 of the 40"은 38칸 가운데 30이다.
- 앞 절의 a1b·a1c("잡히지 않는다")와 m8("같은 동작")은 틀렸다. 셋 다 이제 test가 가른다. 그 줄에 날짜를 단 글을 달았다.
- 이름이 바뀐 test는 ADR-037 "없어진 것"에 짝지어 적었다. 앞 절들의 옛 이름은 그때의 것이다.

### 실행한 명령과 결과

마지막 code는 `03ad319`다. 그 뒤의 commit은 문서뿐이다. `cb28ccf`와 `03ad319`는 test의 칸 수만 다르다. 두 번째 Mac은 그때 다른 작업의 test도 돌고 있었다(load average는 시작할 때의 값).

| 명령 | 무엇의 | 결과 |
|---|---|---|
| package 전체, macOS native, `go test -count=1 -timeout 30m -json` | `cb28ccf`, 두 번째 Mac(load 8.9) | PASS, 346.6 s, top-level 534 |
| 같은 package의 test binary(차례로 하나씩) | 두 번째 Mac | `dc5d200` 329·319·331 s(load 7.1, 14.4, 14.4), `cb28ccf` 419 s(11.9), `03ad319` 376·326 s(5.9, 11.9). 모두 PASS. 처음 값의 시작은 binary를 만든 시각으로 잡았다 |
| package 전체, `-race` | `cb28ccf`, 두 번째 Mac | ok, 542.1 s |
| `./internal/worker ./cmd/worker/... ./internal/telemetry` | `cb28ccf`, 두 번째 Mac | ok, 157.5 s·0.5 s·0.8 s |
| package 전체, Linux arm64(Docker의 ext4 volume, root로) | `03ad319` | PASS, 102 s, top-level 통과 515, 건너뜀 19 |
| `scripts/test-integration.sh -run TestP1GateSmoke` | `cb28ccf` | ok, 133.2 s |
| `go vet` darwin·linux·windows·freebsd(`internal/worker`, `cmd/worker`, `internal/telemetry`) | `34bf197` | 넷 다 0 |
| `make docs-check`, `context/evidence/OPS-009/`의 세 검사 | 기록을 쓰는 tree | 0. 한계 줄의 다시 쓰임 6은 main과 같다 |

- **CI의 시간이 빠듯하다.** hosted macOS job은 `dc5d200`에서 534 s였고 한도는 600 s다. 이 회차의 test가 처음에 package를 크게 늘려(두 번째 Mac에서 한 번은 419 s) 칸을 줄였다(`8fcc47e`, `03ad319`). 줄인 뒤의 두 실행의 평균은 `dc5d200`보다 8% 길다: 같은 비율이면 약 575 s다. 이것은 셈이고 잰 것이 아니다.
- 앞선 Linux 실행 둘은 실패로 끝났다. 하나는 container에 저장소의 문서가 없어 runbook을 읽는 test가, 하나는 저장소를 통째로 붙여 git이 남의 소유라고 거절한 test 셋이 실패했다. 둘 다 돌리는 script의 일이었고, git 정보 없이 풀어 놓은 tree로 다시 돌린 것이 위의 값이다.
- 칸을 줄인 뒤 그 test가 잡던 변형 열다섯을 다시 돌렸다: 모두 잡힌다.

### 제안 commit을 뺄 수 있는가

사본에서 `git revert`로 "proposed"인 열셋을 새것부터 뺐다(2026-12-27). code는 충돌 없이 빠지고 `ce74227`만 ADR-037에서 글이 겹친다(승인 항목 11·12가 붙어 있다: 손으로 12를 뺀다). `r10_regress_test.go`의 한 test는 `emptyDirAt`의 전의 꼴로 두 줄을 맞춰야 한다. 그렇게 한 사본에서 `go vet` 넷이 깨끗하고 이름한 묶음(`TestR7`–`TestR10`, directory)이 통과했다(75.1 s).

### 하지 않은 것, 재지 않은 것

- 두 Mac 사이의 지연(12초 규칙의 수정 뒤와 큰 revision): 소유자 결정 30과 29의 조건이다.
- Linux에서 volume을 떼었다 붙이는 것과 기계의 재시작. macOS에서는 실제로 떼었다 붙여 복구를 보았다.
- 전원이 끊긴 뒤의 disk. test는 내리지 않은 끝을 잘라 흉내 낸다.
- Windows와 FreeBSD에서 돌리기(`go vet`만 했다).
- CI: 이 묶음은 push 전이다.

## package의 test 시간: 원인은 test의 도구였다 (2026-12-26)

구현한 agent의 자체 검증이다: **독립 리뷰가 아니다.** 바뀐 것은 test뿐이다(`9d85b4e`, `aab8830`, `bef9e8d`). test, 칸, 단언, 파일 수는 하나도 줄지 않았다. Makefile, workflow, 시간 한도는 건드리지 않았다.

**왜 보았나.** `52b8242`에서 package 전체가 hosted macOS runner에서 569.6초였다(한도 600초. 같은 commit이 두 번째 Mac에서는 340.4초: 약 1.7배). 이 묶음의 test가 더해진 `7b88566`은 두 번째 Mac에서 396.3초였다: 같은 비율이면 한도를 넘는다.

**무엇이 시간을 쓰나** (`go test -json`의 시각으로 본 것, 두 번째 Mac, 조용한 때).

- `t.Parallel`을 부르지 않는 test가 먼저 하나씩 돈다: `7b88566`에서 약 70초. 그 뒤 slot 열(이 기계의 `GOMAXPROCS`)이 끝까지 모두 차 있다: 잎 test의 시간을 더하면 3,340초다.
- "긴" test는 package 안에서만 길다. 같은 기계에서 하나씩 따로 돌리면: 파일 2,000개의 test 둘이 각각 42초(package 안에서는 179초, 171초), 멈춘 upgrade의 test 10초(320초), `TestPlacementInterleavings` 110초(243초), 옮기는 순간의 표 9초(118초). 기다리는 것은 slot이다.
- 파일 2,000개의 test 하나를 구간별로 쟀다(이 PC, 따로): 61초 가운데 Worker의 look은 4초다. 20초는 test의 Control Plane이 revision을 만드는 데(`spectest`의 `Commit`이 파일마다 `git hash-object`를 하나씩 띄운다), 18초씩 두 번은 보낸 것을 읽는 데(파일마다 `git cat-file` 하나) 갔다.
- **drive flush가 아니다.** 처음에는 scope 파일의 flush(macOS의 `F_FULLFSYNC`)로 짐작했다. Syncer의 tree가 내리지 않게 바꿔 끼워 같은 test를 돌리니 70.4초가 68.5초였다: 틀린 짐작이다.
- git process를 모두 받아 적는 wrapper로 package 전체를 한 번 돌려 세었다(`9d85b4e`, 두 번째 Mac. 이 실행의 시간은 측정이 아니다): **40,011개.** Go의 test process는 process를 하나씩 띄우고, macOS에서는 그것이 느리다. Linux에서는 같은 test가 몇 초다.

| 무엇 | 수 | 누가 띄우나 |
|---|---|---|
| `cat-file --batch` | 5,252 | 제품(읽기)과 test의 `sentFiles` |
| `mktree --missing` | 4,908 | test의 Control Plane(directory마다 하나) |
| `init --bare` | 2,761 | 제품과 test의 환경 |
| `cat-file --batch-check`, `ls-tree -r -z -l`, `show-index`, `rev-list --missing=print`, `index-pack` | 2,444–2,684씩 | 제품(revision을 받을 때) |
| `rev-list --objects --no-walk`, `pack-objects --stdout` | 2,382씩 | test의 Control Plane(revision을 내줄 때) |
| `hash-object --stdin-paths` | 1,977 | test의 Control Plane |
| `commit-tree` | 2,009 | test의 Control Plane |
| 그 밖 | 5,243 | |

**그래서 무엇을 줄였나: 도구가 띄우는 process.**

| commit | 바꾼 것 | package 전체(두 번째 Mac, macOS) |
|---|---|---|
| `7b88566` | (앞) | 396.3초. 직렬 구간 약 70초, 잎의 합 3,340초 |
| `9d85b4e` | `sentFiles`가 `git cat-file --batch` 하나로 읽는다. plane이 revision의 파일을 명령 하나로 쓴다 | 336.5초. 직렬 65.8초, 잎의 합 2,753초. 파일 2,000개의 test는 따로 61초 → 5.3초 |
| `aab8830` | `plane.commit`이 파일·tree·commit을 `git fast-import` 하나로 만든다(전에는 `hash-object` + directory마다 `mktree` + `commit-tree`: 40,011개 가운데 8,894개) | 아래 |
| `bef9e8d` | 제 환경 밖의 것을 쓰지 않는 직렬 test 셋이 `t.Parallel`을 부른다(`TestR6S7AFullDiskIsNoRefusalOfARevision`, `TestR6S7ABytesGitDoesNotTakeAreStillRefused`, `TestTheSyncerDoesNotWaitAfterItsOwnInterruptionInADirectoryMadeAgain`: 직렬 구간의 14.8초) | **300.0초**, PASS, 통과 1,783, 건너뜀 48, 실패 0. 직렬 50.3초, 잎의 합 2,518초 |
| `a375c28` | (아래 "도구를 바꾼 뒤의 mutant"의 새 칸 하나) | **300.2초**, PASS, 통과 1,784, 건너뜀 48, 실패 0. 직렬 50.6초, 잎의 합 2,519초 |

직렬로 남긴 것과 까닭: process의 descriptor를 세는 test들(다른 test가 여는 파일이 수를 바꾼다), 작업 directory를 바꾸는 둘, 그리고 일부러 병렬에서 뺀 시간 test(`TestAPublicationOnAMovedHeadIsTriedAgainSoon`: 그 주석의 까닭 그대로).

hosted runner에서의 시간은 재지 않았다. `52b8242`의 비율(1.7배)이면 약 510초다: 어림이고, CI가 말한다.

**긴 test마다, 파일이나 칸이 적으면 증명하지 못하는 것** (그래서 줄이지 않았다).

- `TestOfTwoAdditionsTheOneThatFitsGoes`, `TestAModificationIsNotHeldByAnAdditionThatDoesNotFit`, `TestAFileThatStaysGoesWhateverElseIsGoingOn`의 한 칸: "들어가지 않는다"는 revision의 한도(`configspec.MaxFiles`)에서만 있다. 파일이 적으면 그 규칙에 닿지 않는다.
- `TestStoredAStoppedUpgradeLeavesMainItsOwnStateOrARecordItDoesNotRead`: upgrade가 멈출 수 있는 경계마다 한 칸이다. 칸을 빼면 그 경계가 빠진다.
- `TestPlacementInterleavings`(41,114칸), `TestTheDirectoryProtocolEndsByItself`, `…AfterASecondStop`, `TestR9ADirectoryWithContentPutAtAFilesPathInTheInstantOfTheMove`: 경계 × 밖의 행동의 표다. 리뷰가 찾은 결함은 번번이 표의 한 칸이었다(`61f367b`의 Linux 실패도 한 칸이다).
- `TestTheProductsPaceAcrossTwoPCs`, `TestALookForAHintDoesNotPublishHalfAFile`: 제품의 시간(12초, 간격)을 실제 시계로 잰다. 그 시간은 줄이지 않는다.

**`plane.commit`이 `spectest`의 `Commit`과 같은 것을 만드는가.** scratch test로 견주었다(저장소에 넣지 않았다): 파일 1개, 6개(겹친 directory), 9개(공백, tab, backslash, 이름 안의 따옴표, 한글, 앞뒤 공백, `-`로 시작), 601개에서 tree의 id와 manifest의 hash가 같고, parent 위의 commit은 그 parent를 가리키며 준 파일만 가진다. 따옴표로 시작하거나 줄바꿈이 든 이름은 도구가 거절한다(`Commit`도 그런 이름을 쓰지 못한다: `mktree`가 "invalid quoting"으로 끝난다). `internal/configspec/spectest`는 건드리지 않았다.

### 도구를 바꾼 뒤의 mutant (총괄 agent의 지시)

보낸 것(`sentFiles`)이나 plane이 만든 revision을 거쳐 판정하는 test가 잡았던 mutant 21개를 `a375c28`의 앞(`bef9e8d`)의 tree에서 다시 돌렸다(`go test -overlay`, 이 PC, 각 원인의 test 묶음).

| 원인 | mutant | 결과 |
|---|---|---|
| G(glance가 읽은 내용) | g1–g5 | 다섯 다 검출(`TestAFileWrittenAgainRightAfterItsMoveDidNotArriveWhole`, `TestADraftSeenWhileItWasWrittenArrivesWholeOnceItIsMoved`, `TestAGlanceReadsAFileOnceUntilItIsWrittenAgain`, `TestADraftNoGlanceReadDidNotArriveWhole`) |
| K3(일부를 보낸 look) | a–f | b–f 검출(`TestWhatIsLeftWhenAPartIsSent`, f는 test 열둘). **a는 살아남았다**: 아래 |
| A1, A2, A3 | a1a, a2, a3a, a3b | 넷 다 검출(전과 같은 test) |
| D, E | d1, d2, e1, e2, e3 | 다섯 다 검출(전과 같은 test) |
| E2(기다리는 경로의 기록) | `p.rec(at, false)` | 검출(`TestAPathThatWaitsAfterAStopSaysSoOnTheDiskBeforeItsMark`) |

곧 21개 가운데 20개가 바뀐 도구로도 전과 같은 test에 잡힌다.

**K3의 a(한 look이 묻는 횟수의 한도를 없앤다)는 도구 때문이 아니다.** 옛 도구(`7b88566`의 `helpers_test.go`와 `run_test.go`)를 끼워도 살아남고, commit마다의 사본에 같은 변형을 넣어 보니 `06fa713`에서는 잡히고(`3 publications`) `0adda49`부터 잡히지 않는다. `0adda49`가 "look은 제가 처음 찾은 것을 보내지 않는다"를 넣은 뒤로, 그 칸의 셋째 게시(보내는 동안 저장된 파일)는 한도가 없어도 일어나지 않는다. 아래 "원인 K"의 Mutation에 적은 "셋 다 `TestWhatIsLeftWhenAPartIsSent`가 잡는다"는 `06fa713`에서 잰 것이고 `0adda49` 뒤로는 a에 대해 맞지 않았다: `61f367b`에 그 채로 들어갔다. `a375c28`이 칸을 더했다(`a rest that ripens while the second publication is sent waits for the next look`): 앞선 look들이 찾은 변경만으로, 제자리에 쓴 파일이 먼저 혼자 가고, 그것을 보내는 동안 혼자 갈 수 있게 된 지움이 둘째로 가고, 둘째를 보내는 동안 익은 지움은 다음 look을 기다린다. 제품에서는 한 look이 두 번 게시하고, 변형에서는 세 번 게시한다(`3 publications by one look`).

### 실행한 명령과 결과 (이 절)

| 무엇 | 어디서 | 결과 |
|---|---|---|
| package 전체, macOS native `go test -count=1 -timeout 30m -json .` | `9d85b4e`, 두 번째 Mac | PASS, 336.5초, 통과 1,782, 건너뜀 48, 실패 0 |
| 같은 것 | `bef9e8d`, 두 번째 Mac | PASS, 300.0초, 통과 1,783, 건너뜀 48, 실패 0 |
| 같은 것 | `a375c28`, 두 번째 Mac(시작할 때 load average 1.4) | PASS, 300.2초, 통과 1,784, 건너뜀 48, 실패 0 |
| package 전체, Linux container(`gradle:jdk25`, volume) | `a375c28`, 두 번째 Mac | exit 0, top-level 통과 494, 건너뜀 6, 실패 0 |
| mutant 21개, 각 원인의 test 묶음 | `bef9e8d`의 tree, 이 PC | 20개 검출, 1개(K3의 a)는 위에 적은 대로. 새 칸은 제품에서 통과하고 그 변형에서 실패한다 |
| 바꾼 test 셋을 세 번(`-count=3`), 따로 | `bef9e8d`의 tree, 이 PC | ok, 25.5초 |
| `go vet`(darwin, linux, windows, freebsd), `gofmt -l` | commit마다 | 깨끗하다 |

**돌리지 않은 것.** hosted runner(이 agent는 push하지 않는다). `-race` package, `make check`, `make test-integration`. Windows와 FreeBSD에서의 실행(vet만). `9d85b4e`·`bef9e8d`의 Linux 실행은 없다(Linux는 `7b88566`과 `a375c28`에서 돌렸다).

## `61f367b`의 Linux 실패: 결과 없는 지움의 결론 (2026-12-26)

구현한 agent의 자체 검증이다: **독립 리뷰가 아니다.** 결정과 남는 것은 [ADR-037](../../../docs/adr/ADR-037.md) "한 단계의 기록 규약"의 2026-12-26 추가("위 (나)는 시각의 증거가 있는 곳에서 가른다")와 한계 22, 운영자가 보는 것은 [RECOVERY](../../../docs/runbooks/RECOVERY.md) "만들어진 시각 때문에 기다린다"다.

**무엇이 실패했나.** `61f367b`(총괄 agent가 push한 것)의 Linux 실행 셋이 `TestPlacementInterleavings`의 41,114칸 가운데 한 칸에서 실패했다: 두 번째 Mac의 Linux container에서 `remove/fails=after/9 note d/crash, recovery 0 undo d/a.md/write in place`, hosted runner의 두 job(`linux amd64 (go, web, docs)`, `linux amd64 (integration)`)에서 `remove/fails=mid/16 note d/crash, recovery 2 undo d/a.md/save by rename`. 오류는 셋 다 `… d: the directory there was made after the application began, and not by the Worker: it is another directory under the same identity`이고 journal과 staging이 남았다. macOS의 실행에서는 나지 않았다.

**원인.** test의 짜임이 아니라 제품이다. Worker가 비운 directory를 지우고 그 결과(`removed`)를 쓰기 전에 멈추면 journal에는 의도(`removing`)만 남는다. 복구는 그것을 identity만으로 결론지었다: 그 이름에 그 번호의 directory가 있으면 "지우지 않았다". ext4는 지운 directory의 번호를 다시 주므로, 멈춘 뒤 누가 그 이름에 다시 만든 directory가 그 번호를 받으면 "Worker가 알던 directory가 그대로 있다"가 되고, 바로 다음에 묻는 시각의 증거(원인 B의 `placer.dated`)가 그것을 "journal보다 뒤에 만들어진 다른 directory"로 거절했다. 아무것도 불확실하지 않은데 그 경로가 사람을 기다렸다. APFS는 새 번호를 주어 같은 역사가 "다른 directory" 칸으로 가서 스스로 끝난다. 실제 Worker가 만나는 조건 셋은 ADR-037의 그 문단에 있다.

| commit | 무엇 |
|---|---|
| `83b7271` | `placer.settle`이 시각의 증거를 받는다: journal이 시작된 뒤 남이 만든 directory가 지움의 identity를 지니면 그 지움을 "했다"로 결론짓는다. 두 곳이 묻는 증거는 하나다(`placer.madeSince`) |
| `5b9a7b3` | test: `TestARemovalWithoutItsOutcomeUnderAnIdentityGivenAgain`(두 꼴), `TestR9ARemovalWithoutItsOutcomeIsConcludedWithTheEvidenceOfTime`(결론의 표) |
| `fb338d7` | test: `TestADirectoryReadAsRemovedThatWasNotKeepsWhatIsInIt`(한계 22), `TestADirectoryPutThereAfterTheJournalBeganIsNotOneTheWorkerRemoves`(그 한계가 좁은 까닭) |

**고치기 전에 실패한 것.**

- `TestARemovalWithoutItsOutcomeUnderAnIdentityGivenAgain/the_birth_told`: macOS에서 위 오류 글 그대로 실패. 이 PC의 Linux image에서 고치기 전의 binary로 `-test.count=20`: 20번 모두 실패.
- 같은 test의 `the_inode_given_again`(지운 뒤 멈추고 다시 만든다. 번호가 다시 올 때만 돈다): 같은 20번 가운데 번호가 다시 온 7번을 돌아 7번 모두 실패, 13번 skip. macOS에서는 늘 skip이다(번호가 다시 오지 않는다).
- 실패한 두 칸만 하나씩 차례로(scratch test, Linux image, 300번씩. "고치기 전"은 `settle`의 그 한 줄만 전의 것으로 되돌린 overlay다): 두 칸 다 300번에 300번 실패 → 고친 뒤 300번에 0번. 그 test가 적은 경계: `after`는 `… held d/a.md, note d, rmdir d, note d`(7·8·9), `mid`는 `stage z.md, journal z.md, commit d/a.md, place d/a.md, journal d/a.md, commit z.md, place z.md, swap z.md, exchange z.md, journal z.md, rename d/a.md, after d/a.md, journal d/a.md, held d/a.md, note d, rmdir d, note d`(14·15·16), `mid`의 복구는 `journal z.md, undo z.md, undo d/a.md, …`(0·1·2). 곧 두 칸은 같은 순간(`removed`의 기록 바로 앞)의 멈춤과 같은 순간(그 단계를 읽기 전)의 저장이다.
- matrix 전체를 20번씩, 두 번째 Mac의 Linux(Docker VM의 volume을 임시 directory로, `-test.count=20 -test.run '^TestPlacementInterleavings$'`): `61f367b`의 binary는 **20번 가운데 9번 실패**(7번은 한 칸, 2번은 두 칸. 서로 다른 여섯 칸: `after/9` × recovery 0 × `write in place`, `mid/16` × recovery 0·1·2 × `write in place`·`save by rename`. 열한 번 모두 위 오류), `5b9a7b3`의 binary는 **20번 가운데 20번 통과**(한 번에 10.2–10.5초).

**고친 뒤.** macOS: 위 test 넷과 `Level|Dated|Reborn|TestR9AJournal|TestR9WithNoBirth|TestR9Limit|TestSeveralIntents|Protocol|Way`에 맞는 test가 통과(61.2초). Linux image(`-test.count=20`): `the_birth_told` 20번 통과, `the_inode_given_again` 6번 통과·14번 skip, `TestADirectoryReadAsRemovedThatWasNotKeepsWhatIsInIt`·`TestADirectoryPutThereAfterTheJournalBeganIsNotOneTheWorkerRemoves`·`TestR9ARemovalWithoutItsOutcomeIsConcludedWithTheEvidenceOfTime` 각 20번 통과. `go vet`: darwin, linux, windows, freebsd에서 깨끗하다.

**Mutation**(`go test -overlay`로 `owndirs.go`를 한 곳씩 바꿨다).

| 바꾼 것 | 잡은 test |
|---|---|
| 결론에 시각의 증거를 쓰지 않는다(고치기 전의 것) | `TestR9ARemovalWithoutItsOutcomeIsConcludedWithTheEvidenceOfTime`, `…UnderAnIdentityGivenAgain/the_birth_told`, `TestADirectoryReadAsRemovedThatWasNotKeepsWhatIsInIt` |
| Worker가 만든 directory의 예외를 뺀다 | `TestR9AJournalIsNotActedOnWhereTheFileSystemGivesTheInodeAgain`(셋), `TestR9TheEvidenceOfTimeAtALevel`, 결론의 표 |
| 같은 stamp를 "앞"으로 센다 | 결론의 표, `TestR9TheEvidenceOfTimeAtALevel` |
| 판정 앞의 결론(`way`)에 시각을 넘기지 않는다 | `…UnderAnIdentityGivenAgain/the_birth_told` |
| 살아 있는 실행의 제 journal에는 시각을 묻지 않는다 | `TestADirectoryPutThereAfterTheJournalBeganIsNotOneTheWorkerRemoves`(Worker가 사용자의 directory를 지운다) |
| 처음 보는 look(`looked`)의 결론에 시각을 넘기지 않는다 | **잡는 test가 없다. 같은 동작으로 본다**: 그 look은 제 journal을 시작한 실행에서만 돌고, 거기서 결과 없는 지움의 의도는 그 실행이 지금 하고 있는 것(`acting`)이라 결론을 내지 않는다. 규칙을 한 가지로 두려고 그 자리도 시각을 넘긴다 |

마지막에서 둘째 줄의 test는 처음에 그 mutation을 잡지 못했다: file system이 시각을 주는지를 지워진 뒤의 directory에 물어 skip했다. 적용 전에 묻게 고쳤다(`fb338d7`에 든 것은 고친 것이다).

**총괄 agent에게 한 말 가운데 틀렸던 것.** "journal이 시작된 뒤 사용자가 바꿔 놓은 directory를 Worker가 지우려다 멈추면 복구가 '지웠다'로 읽는다"고 보고했다. 그런 directory에는 Worker가 지움을 시작하지 않는다(살아 있는 실행의 제 journal도 시각을 묻는다). 틀리게 읽히는 것은 Worker가 그 단계를 증명한 뒤에 만들어진 시각이 바뀐 directory뿐이다: 한계 22를 그렇게 적었다.

**돌리지 않은 것.** package 전체(이 절을 쓸 때까지. 이 PC는 다른 agent의 검증이 쓰고 있었다). hosted runner에서의 재현(push는 총괄 agent가 한다). 만들어진 시각을 실제 프로그램으로 뒤로 고친 directory(test는 file system의 답을 바꿔 끼운다).

## 리뷰 9차의 수정, 원인 A–J (`52b8242` 뒤의 commit, 2026-12-26)

구현한 agent의 자체 검증이다: **독립 리뷰가 아니다.** 결정과 한계는 [ADR-037](../../../docs/adr/ADR-037.md)의 "리뷰 9차의 수정: 원인 A·C·D·E·F·I·J"와 "같은 identity를 다시 받은 directory: 둘째 증거"다. G는 이 절 아래, K는 그 아래 절이다. 리뷰 9차는 `670fd6e`를 보았다(Codex CLI FAIL: high 여섯, medium 다섯. 새 문맥 Claude PASS: low 다섯).

| 원인 | finding | product | test | 지운 것 |
|---|---|---|---|---|
| D | R9-H6 | `ccc0c29` | `a44148a` | `setMark`의 `RemoveAll`. 뒤에 쓰이지 않던 `removeFile`(`219ec73`) |
| A2 | R9-H1(rename), R9-H2의 게시 | `8cbf8bf` | `03cbff7` | — |
| A3 | R9-H1(제자리 쓰기) | `01ebf91` | `03cbff7` | `judged`의 `proven`, matrix 판정의 `wroteOut` 예외 |
| E | R9-M1 A·B | `e5a2926`(A3의 주석 한 덩이가 실수로 여기 들어갔다: code는 아니다) | `03cbff7` | — |
| A1 | R9-H1(mkdir) | `5766588` | `03cbff7` | staged directory의 이름·되돌리기(`dirName`, `unmake`, `ownDir`), staging을 치울 때의 `rmdir`, `staging.rmdir`: product 53줄이 줄었다 |
| J | (리뷰의 것이 아니다) | `b9be096` | `2e5369a` | 뒤에 K2(`fdbd486`)가 이 장치 전체를 지웠다 |
| F | R9-M2 | `df5d8c3` | `079d99a`, `b923d77` | — |
| (규칙이 바뀐 test 셋) | | | `e8d5efe` | — |
| C | R9-H4, R9-H5, Claude R9-3 | `3785972`(이음매만), `0dbd56f` | `9a95400` | `errUnsafePath` 갈래, 물음이 staging을 쓰던 것, 명령이 `shared/`의 표식 이름의 파일을 읽던 것(Codex의 low) |
| B, `personal/` | R9-H3 | `c242fa1` | `1b0c34b` | "표식이 제자리에서 없어져도 root만으로 잇는다"는 규칙(이 branch가 R7-H1을 고치며 스스로 고른 것이었다: 그것을 요구한 리뷰는 없다) |
| B, `shared/`와 단계 | R9-H3 | `130633e`(이음매만), `983b784`, `2d4a68d`, `3ef2838` | `4f155a8`, `f6d2b69` | 시작을 거절하던 갈래(`3ef2838`: test가 없던 갈래다) |
| I | R9-H2 | (고친 것이 없다: 고정만 했다) | `03cbff7`의 `TestR9ADirectoryWithContentPutAtAFilesPathInTheInstantOfTheMove` | — |
| H | R9-M5, low | `219ec73`(부르는 곳이 없던 helper 둘: 동작은 그대로다) | `c587098` | `removeFile`(두 build), `madeDirs` |

### 고치기 전에 실패한 것

`52b8242`의 product에 test를 대어 본 것이다(C와 B는 이음매만 더한 commit에서).

| test | 고치기 전 |
|---|---|
| `TestR9WhatStandsAtTheNameOfTheMarkIsNotDeleted`(D) | 셋 다 지워졌다: 파일이 든 directory, 128 byte를 넘는 보통 파일, link |
| `TestR9NoDirectoryOfStagingBecomesADirectoryOfTheScope`(A1) | `d`가 staged directory 그것이고 `d/child.md`가 게시되었다 |
| `TestR9ADirectoryPutWhereTheStagedFileWasIsNotPublished`(A2) | 뒤의 revision에 `a.md`가 없어지자 `a.md/child.md`가 게시되었다 |
| `TestR9WhatWasWrittenThroughTheStagingNameIsNotPublished`(A3) | 세 줄 파일에서 남의 줄이 합쳐져 `ONE two FOREIGN`이 표시 없이 게시되었다 |
| `TestR9ADirectoryWithContentPutAtAFilesPathInTheInstantOfTheMove`(I, A2) | 지워지지 않음·돌아옴·표시는 전에도 섰다. 실패한 것은 표시된 경로 아래 `a.md/child.md`의 게시(A2)다 |
| `TestR9TheLastLookIsMadeBeforeEveryAttemptOfARemoval`, `TestR9ASaveWhileTheWorkerWasDownAtAPathItHadNotComeToIsOrdinary`(E) | 아래 mutation e1·e2가 고치기 전의 code 그것이다: 둘 다 실패한다 |
| `TestR9AnEndingHoldsFewDirectoriesOpen`(F) | 적용, 되돌리기, 복구 셋 다 "too many open files" |
| `TestR9AFileSystemThatExchangesNothingIsRefusedBeforeAnythingIsDone`, `TestR9NothingIsDoneWhereTheFileSystemCouldNotBeAsked`, `TestR9WhatIsWrittenIntoAFileOfTheQuestionIsNotDeleted`(C) | Codex가 적은 그대로: 파일이 `.aeos-kept`로 가고 `new.md`가 적용되고 status는 거절을 말한다 / `--theirs`가 파일을 바꾼다 / 물음의 파일에 쓴 byte가 지워진다 |
| `TestR9AMarkRemovedInPlaceLeavesTheJournalUntilItIsWrittenBack`, `TestR7NoRebindWhileAJournalExists`(B, `personal/`) | `c242fa1` 전에 실패 |
| `TestR9AJournalIsNotActedOnInADirectoryMadeAnewUnderTheSameIdentity`(B, 열 칸) | `130633e`에서 열 칸 모두 실패: `shared/` 넷, `personal/`의 윗 directory 둘, 표식을 복사한 `personal/` 둘이 바꿔 놓인 나무를 고쳤고, 표식이 지키는 `personal/` scope 둘은 status가 없어서만 실패했다 |
| 진짜 inode 재사용(Linux image: ext4 위의 overlay, kernel 6.12) | 네 칸이 고친 뒤 통과한다(차례로 돌렸다). APFS에서는 건너뛴다 |
| `TestAPathThatWaitsAfterAStopSaysSoOnTheDiskBeforeItsMark`(R9-M5) | E2의 mutation(기다린다는 기록을 내리지 않는다)에서 실패한다: 아래 "E2" |

J의 test(git을 감싼 script로: 512개 넘는 경로를 받은 명령은 끝나지 않는다 / 객체 120개를 쓰고 멈춘다)는 옛 `propose`와 mutation 둘에서 실패를 보았고, K2가 그 장치를 지울 때 함께 지웠다(`fdbd486`).

### Mutation

내 수정에 대한 것이다(`go test -overlay`, macOS arm64). A–F는 `7b88566`의 tree에서, 그 원인의 test 묶음에 대어 돌렸고(package 전체가 아니다), 살아남은 것은 더 넓은 묶음에 다시 대었다.

| | 바꾼 것 | 결과 |
|---|---|---|
| a1a | 만들 이름에 이미 directory가 있으면(`EEXIST`) Worker가 만든 것으로 적는다 | 잡힘: `TestADirectoryMadeThereInTheInstantOfItsMakingIsNotReplaced` |
| a1b | 만든 directory가 비어 있는지 보지 않는다(`emptyDirAt`) | **잡히지 않는다.** `mkdirat`과 그 directory를 여는 사이에 누가 그것을 내용 있는 directory로 바꾸는 순간을 지키는 검사다. 두 system call 사이에는 이음매가 없어 test가 그 순간을 만들지 못한다. 없으면: 바꿔 놓인 directory가 "Worker가 만든 것"으로 적힌다(그 뒤 Worker는 그것이 빌 때만 지운다) (2026-12-27 고침) 틀렸다: 그 함수를 바로 부르는 test가 가른다. `TestR10OnlyAnEmptyDirectoryIsTheOneMade` |
| a1c | 만든 directory를 link를 따라 연다 | **잡히지 않는다.** 같은 순간에 누가 그것을 link로 바꾸는 경우다. 같은 까닭으로 만들지 못한다. 없으면: link가 가리키는 directory의 identity가 적힌다(그 뒤의 단계는 link를 따르지 않고 열므로 그 경로로 아무것도 놓지 않는다: 읽은 것이다) (2026-12-27 고침) 틀렸다: 같은 test가 가른다 |
| a2 | 표시가 그 경로만 덮는다 | 잡힘: `TestR9AMarkCoversWhatIsBelowThePath`, `TestR9ADirectoryPutWhereTheStagedFileWasIsNotPublished`, `TestR9ADirectoryWithContentPutAtAFilesPathInTheInstantOfTheMove` |
| a3a | 같은 객체에 다른 내용을 "증명된 저장"으로 받는다(`proven`을 되살림) | 잡힘: `TestR9WhatWasWrittenThroughTheStagingNameIsNotPublished`, `TestD29ASaveInPlaceInTheInstantOfTheMoveGoesBackMarked`, `TestJudgeTable`, `TestAWriteThroughADescriptorBeforeTheCheckIsKept`, `TestR3CodexN1ASaveGivenBackIsAnOrdinaryChange`, `TestD29ACorrectionThatCannotBeMadeIsNotMadeAgain` |
| a3b | 마지막 보기가 쥔 객체의 stamp를 견주지 않는다 | 잡힘: `TestD29ASaveBeforeTheWorkersMoveMeetsTheRevisionAsEver` |
| d1 | 표식의 이름에 있는 것을 통째로 지운다 | 잡힘: `TestR9WhatStandsAtTheNameOfTheMarkIsNotDeleted` |
| d2 | 보통 파일이면 꼴을 보지 않고 표식으로 본다 | 잡힘: 같은 test |
| e1 | 이름이 겹쳐 다시 하는 시도 앞의 마지막 보기를 뺀다 | 잡힘: `TestR9TheLastLookIsMadeBeforeEveryAttemptOfARemoval` |
| e2 | 복구가 뒤의 경로를 "닿지 않았다"로 결론짓지 않는다 | 잡힘: `TestR9ASaveWhileTheWorkerWasDownAtAPathItHadNotComeToIsOrdinary` |
| e3 | 결과 없는 첫 경로도 "닿지 않았다"로 결론짓는다 | 잡힘: `TestCodexH1InterruptedRemovalIsNoDeletion`, `TestR3CodexH1ARemovalCutShortIsNoPublishedDeletion`, `TestR4WhatIsProposedAfterAnOutcome`(처음의 좁은 묶음에서는 살아남았다) |
| f1 | 묶음의 크기를 없앤다 | 잡힘: `TestR9AnEndingHoldsFewDirectoriesOpen` |
| f2 | 첫 묶음만 내리고 나머지를 버린다 | 처음에는 **잡히지 않았다**(기계를 멈추는 test가 없다). `TestAnEndingFlushesEveryDirectoryItChanged`(`b923d77`)를 더했고 그 mutation에서 directory 300개 가운데 174개가 빠져 실패한다 |

C(넷: 치울 때 내용을 보지 않는다 / 답 없이 look이 나아간다 / 답 없이 명령이 나아간다 / scan이 물음의 directory를 읽는다)와 B(여덟: root가 맞으면 표식을 묻지 않는다 / 같은 stamp를 앞으로 센다 / 단계의 시각을 보지 않는다 / root의 시각을 보지 않는다 / 시각이 없는 단계를 지나간다 / 모든 journal을 남겨진 것으로 본다 / 시각이 없는 `shared/` root를 지나간다 / 다른 directory의 만든 기록을 이것의 것으로 본다)는 그 commit 때 돌렸고 모두 잡혔다. 진짜 재사용의 Linux에서는 "단계의 시각을 보지 않는다"가 단계의 세 칸을, "root의 시각을 보지 않는다"가 scope의 칸을 실패시킨다. 벗어나는 길의 표(`r9_wayout_test.go` 36칸)는 "기다리는 경로를 표시하지 않는다"에서 실패한다: head가 되돌아간 칸에서 Worker의 B와 만든 파일이 사용자의 것으로 게시된다.

**`52b8242`의 mutation(줄인 test가 전처럼 잡는지).** `52b8242`의 tree에서 하나씩: 멈춘 upgrade의 test는 U1에서 75 가운데 62 subtest가 실패한다(`670fd6e`와 같다). D14b 15(전 15), D16 74(전 71). matrix는 D6 15칸, D2 84칸, D5 242칸(41,991칸 가운데: 전과 같은 15 / 84 / 242). 줄인 matrix는 온전한 것이 잡던 것을 그대로 잡는다.

### E2 (R9-M5): "같은 동작"이라는 말을 거둔다

2026-12-26 추가. 이 문서의 "`9a1f65f` 사전 검증의 수정"의 mutation 표는 E2(기다린다는 기록을 내리지 않는다)를 "잡지 못한다. 같은 동작으로 본다"고 적었고, 그 아래 문단은 잡히지 않는 여덟 가운데 E2를 "같은 동작"으로 세었다. **틀렸다.** Codex가 가르는 실행을 보였다(R9-M5): 옮긴 뒤 멈추고, 윗 directory가 바뀌어 있고, 복구(`settleAll`)가 그 경로를 기다린다고 적은 다음 그 기록이 내려가기 전에 기계가 멈추면, 그 mutation에서는 기다린다는 기록이 disk에 없다(내려간 log 942 byte, 쓴 log 1,548 byte). 그 표의 말("그 기록 뒤에 하는 모든 일이 제 기록을 먼저 내린다")은 복구가 표시를 쓰기 전에 돌아오는 그 길에서는 서지 않는다. `TestAPathThatWaitsAfterAStopSaysSoOnTheDiskBeforeItsMark`(`c587098`)가 그 실행을 고정하고 E2의 mutation에서 실패한다. product는 바꾸지 않았다(HEAD는 그 기록을 내린다). 그러므로 그 표의 셈은 "쉰셋 가운데 마흔다섯이 잡힌다"에서 마흔여섯이 되고, 수용 목록에서 "같은 동작"으로 남는 것은 L7 하나다. 그 표와 문단의 글은 그때의 기록으로 그대로 둔다.

### 고친 기록 둘

- **다른 journal의 log**(Codex의 low). "저장 형식의 표"의 5행은 "가운데가 상한 log와 다른 journal의 log는 거절한다"고 적는다. 정확히는: 처음부터 끝까지 다른 journal의 것인 log는 **읽지 않고 지나간다**(오류가 아니다: 그 journal에는 log가 없는 것으로 읽는다). 이 journal의 기록과 다른 journal의 기록이 섞인 log는 거절한다(`ledger.go`의 `replay`). 둘은 복구에서 뜻이 다르다: 앞의 것은 journal을 머리만으로 이어 하고, 뒤의 것은 사람을 기다린다.
- **`b9be096`의 commit message.** "받는 쪽의 git 명령이 파일 2,000개에 150 ms 이하"라고 적었으나 그때 명령마다 잰 것은 게시하는 look뿐이다(1,999개의 새 파일: look 2.7초, 그 가운데 `hash-object` 하나 1.1초, 그 look의 다른 git 명령은 150 ms 이하). 받는 쪽은 명령마다 재지 않았다. 받는 look 전체를 잰 값은 아래 원인 K의 표에 있다(`52b8242`에서 추가 2.46–2.74초, 수정 2.10–2.15초, 지움 2.01–2.05초). message는 고칠 수 없다(amend와 rebase는 이 작업의 규칙이 금한다).

### 실행한 명령과 결과

| 무엇 | 어디서 | 결과 |
|---|---|---|
| package 전체, `go test -count=1 -json -timeout 1500s ./internal/worker/configsync/` | `9a95400`(C까지), 이 PC, load average 17–49 | PASS, 581.2초, 통과 1,669, 건너뜀 43 |
| 같은 것 | `4f155a8`(B), 이 PC, load average 17–65 | 570.6초, 통과 1,688, 건너뜀 47, **실패 1**: `TestR8NoOtherNameForWhatTheChecksGuard`(journal의 파일 이름을 `ledger.go` 밖에서 불렀다). `2d4a68d`가 고쳤고 그 test와 구조 test 둘, 시각의 test를 다시 돌렸다. package 전체는 `2d4a68d`에서 다시 돌리지 않았다 |
| package 전체, macOS native `go test -count=1 -timeout 30m -json .` | `7b88566`, 두 번째 Mac(조용한 때: 시작할 때 load average 1.6) | PASS, 396.3초, 통과 1,782, 건너뜀 48, 실패 0 |
| package 전체, Linux container(`gradle:jdk25`, volume) | `7b88566`, 두 번째 Mac | exit 0, top-level 통과 493, 건너뜀 6, 실패 0 |
| `go vet`(darwin, linux, windows, freebsd), `gofmt -l` | `7b88566`과 그 뒤의 commit마다 | 깨끗하다 |

**돌리지 않은 것.** Windows와 FreeBSD에서의 실행(vet만). `-race` package, `make check`, `make test-integration`은 이 묶음에서 돌리지 않았다. 시각을 말하지 않는 file system(128 byte inode의 ext4, ext3, XFS v4)과 맞바꾸기가 실제로 없는 file system에서는 돌리지 않았다(test의 이음매로만). I의 순간은 진짜 경합이 아니라 이음매로 만든 것이다.

## 리뷰 9차의 수정, 원인 G의 첫째: glance가 읽은 내용 (Codex R9-M3의 "rename" 역사, 2026-12-26)

구현한 agent의 자체 검증이다: **독립 리뷰가 아니다.** 결정은 [ADR-037](../../../docs/adr/ADR-037.md) 결정 C 2의 2026-12-26 추가와 승인 목록 10, [ADR-034](../../../docs/adr/ADR-034.md) 결정 1의 2026-12-26 추가다. R9-M3의 둘째 역사("repeat")는 이 절의 것이 아니다.

**재현.** Codex의 역사 그대로를 test로 썼다(`TestAFileWrittenAgainRightAfterItsMoveDidNotArriveWhole`): glance가 초안을 본다 → 제자리로 옮긴다 → 다음 glance 전에 그 자리에서 같은 길이로 다시 쓰고 수정 시각을 되돌린다. 고치기 전: `published "half" 2 s after it was found`로 실패했다. glance가 ctime을 견주는데도 그런 까닭: 옮기기도 ctime을 바꾸므로, 옮긴 직후의 다시 쓰기는 읽지 않고 아는 값 어디에도 따로 남지 않는다.

**고친 것**(product `c85cace`, test `d7b8a79`). glance가 `personal/`의 파일을 처음 볼 때와 읽은 뒤 크기나 수정 시각이 달라져 보일 때 한 번 읽고(`Syncer.reading`, `readAt`), 온전히 들어온 것의 조건에 "앞의 glance가 q에서 읽었다"(`wholeAt`)와 "look이 읽은 내용이 그것과 같다"(`arrived`)를 더했다. 구현하다 고친 것 하나: 처음에는 `wholeAt`의 조건이 없었다. 그러면 glance가 q에서 읽지 못한 초안을 옮긴 뒤 다시 쓴 자리에서 읽고 그것을 온전한 것으로 받는다. 그 조건을 더하고 test(`TestADraftNoGlanceReadDidNotArriveWhole`)로 고정했다.

**Mutation**(`go test -overlay`).

| 바꾼 것 | 잡은 test |
|---|---|
| `arrived`가 내용이 같은지를 보지 않는다(읽었는지만 본다) | `TestAFileWrittenAgainRightAfterItsMoveDidNotArriveWhole` |
| `arrived`가 읽은 것을 아예 보지 않는다(고치기 전의 것) | 같은 test |
| glance가 한 번 읽은 파일을 크기·시각이 달라져도 다시 읽지 않는다 | `TestADraftSeenWhileItWasWrittenArrivesWholeOnceItIsMoved`, `TestAGlanceReadsAFileOnceUntilItIsWrittenAgain` |
| `wholeAt`이 q에서 읽었는지를 보지 않는다 | `TestADraftNoGlanceReadDidNotArriveWhole` |
| glance가 볼 때마다 다시 읽는다 | `TestAGlanceReadsAFileOnceUntilItIsWrittenAgain`(이 mutation 때문에 더한 test다) |
| glance의 크기 검사를 뺀다 | 잡는 test가 없었다: 그 검사는 죽은 code였다(`tree.measure`가 이미 revision이 받는 크기를 넘는 파일을 읽지 않는다). 검사를 지우고, 동작은 `TestAGlanceDoesNotReadAFileLargerThanARevisionTakes`로 고정했다 |

**비용**(scratch test, 이 PC, macOS arm64, load average 17, 조건마다 다섯 번. 새 파일을 directory 100개에 쓰고 glance를 잰다. "읽지 않는다"는 `run.go`·`sync.go`를 앞 commit의 것으로 바꾼 overlay다).

| 파일 | 처음 보는 glance: 읽는다 | 읽지 않는다 | 그 뒤의 glance: 읽는다 | 읽지 않는다 |
|---|---|---|---|---|
| 100 byte × 2,000 | 중앙값 111.1 ms, 최대 145.6 ms | 10.7 ms, 10.9 ms | 10.5 ms, 12.8 ms | 9.5 ms, 10.3 ms |
| 1 KB × 2,000 | 114.4 ms, 155.0 ms | 11.1 ms, 12.8 ms | 10.3 ms, 19.2 ms | 9.3 ms, 11.3 ms |
| 8 KB × 2,000 (16 MiB) | 118.0 ms, 118.3 ms | 10.5 ms, 17.0 ms | 10.1 ms, 11.2 ms | 9.3 ms, 12.0 ms |
| 1 MiB × 16 | 10.3 ms, 10.6 ms | 0.7 ms, 0.9 ms | 0.5 ms, 0.6 ms | 0.5 ms, 0.6 ms |

파일은 방금 쓴 것이라 OS의 cache에 있다. cache에 없는 파일(Worker를 막 띄웠을 때의 첫 glance)은 재지 않았다. 표의 가장 느린 줄에 더해지는 것은 ADR-037의 그 문단에 적었다(수정: 산수로 29.8–30.3초. 정해지지 않은 채다).

**실행한 명령과 결과**(`d7b8a79`의 tree, macOS arm64. package 전체는 이 commit까지 돌리지 않았다).

| 명령 | 결과 |
|---|---|
| `go test -count=1 -run 'Whole\|Arriv\|Glance\|Quiet\|Moved\|Rename\|TestAFileWrittenAgain\|TestTheProductsPace\|TestAWrite\|ZZ\|Age\|Ripe\|Unsure\|Draft\|Save\|TestR5S2\|TestR7Journal\|TestR8NoOther' .` | ok, 77.3초 |
| `go vet .` (darwin, linux, windows, freebsd) | 깨끗하다 |
| `gofmt -l .` | 없음 |

## 리뷰 9차의 수정, 원인 G의 둘째: inode 변경 시각만 바뀐 파일 (Codex R9-M3의 "repeat" 역사, 2026-12-26, 따로 둔 branch)

구현한 agent의 자체 검증이다: **독립 리뷰가 아니다. 소유자가 정하지 않았다**: 이 절의 code(`c762bba`), test(`a0cfb86`)와 기록은 `dc5d200` 위의 따로 둔 local branch에만 있고, push와 리뷰의 대상인 head(`dc5d200`)에는 없다. 결정과 치르는 값은 [ADR-037](../../../docs/adr/ADR-037.md) 결정 C 4의 2026-12-26 추가와 "열린 질문" Q-C다.

**역사.** look이 한 저장의 도중인 `half`를 찾는다. 8초 뒤 그 프로그램이 `done`을 쓰고, 다시 `half`를 쓰고, 수정 시각을 앞의 값으로 되돌린다. 크기, 수정 시각, 내용이 look이 읽은 그대로이고 inode 변경 시각만 다르다.

**왜 게시되었나.** `settled`는 stamp 둘을 지녔다: 전부(`all`: 파일, 크기, 수정 시각, inode 변경 시각)와 "쓰기가 바꾸는 것"(`written`: 파일, 크기, 수정 시각). `all`만 다르면 mode·소유자·link가 바뀐 것으로 보아 나이를 이었다. 수정 시각을 되돌린 쓰기가 남기는 것이 바로 그 꼴이다.

**고치기 전에 실패한 것** (`dc5d200`의 제품, `TestAFileWrittenAgainWithItsTimeSetBackDidNotStay`, test의 clock):

```
--- FAIL: TestAFileWrittenAgainWithItsTimeSetBackDidNotStay/no_look_until_the_quiet_time_is_over
    rewritten_test.go:72: 1 publications four seconds after the file was written again: "half\n"
--- FAIL: TestAFileWrittenAgainWithItsTimeSetBackDidNotStay/a_look_right_after_the_writing
    rewritten_test.go:72: 1 publications four seconds after the file was written again: "half\n"
```

**고친 것.** stamp가 달라졌으면 나이를 다시 센다. `fileStamp.written`과 그 갈래를 지웠다(`scan.go`와 `sync.go`: +16줄, −25줄, 대부분 주석). 두 칸 다 통과한다: 다시 쓰인 것을 찾은 look부터 12초 뒤에 `half`가 간다(12초 규칙 그대로).

**뒤집힌 test 둘** (규칙이 바뀐 것이다: 느슨하게 한 것이 아니다). 고친 뒤 glance·나이·게시의 test 묶음에서 실패한 것은 이 둘뿐이었다.

| test | 전 | 지금 |
|---|---|---|
| `TestTheAgeOfAFileThatWasOnlyTouched/mode` | 첫 quiet 뒤의 look에서 게시 1 | 거기서 0, 그 다음 quiet 뒤에 1(`times` 칸과 같다) |
| `TestTouchingAFileDoesNotPutItOff/mode` | mode를 쉬지 않고 바꾸는 동안 게시된다 | 몇 번 바꾸고 멈춘 뒤 게시된다(`times` 칸과 같다) |

`TestATouchedChangeKeepsItsAgeWhenItsFileHoldsTheSame`(glance가 나이를 버리지 않는다)은 그대로 통과한다: 주석만 고쳤다. 30초 표의 test(`TestTheProductsPace…`)와 수정 시각만 바꾸는 역사("touch")는 그대로다.

**무엇이 inode 변경 시각을 바꾸나** (macOS 26.5.2, APFS, 명령줄로만 쟀다. 수정 시각은 그대로인 채로):

- 바꾼다: extended attribute를 달거나 뗌, 다른 mode로의 `chmod`, `chflags`, hard link를 만들거나 지움, rename, `utimes`.
- 바꾸지 않는다: 읽기, `cp`·`ditto`·`tar`의 원본으로 쓰임, 쓰려고 열고 쓰지 않음, 저장 없이 끝낸 `vim`, 같은 mode로의 `chmod`, `mdls`, `mdimport`, 20초 그냥 둠.
- **재지 못한 것**: Finder로 열기와 Quick Look(연 프로그램이 attribute를 다는 일이 있는지), file provider(cloud drive)의 folder, backup 도구, Linux의 desktop 환경. 이것들이 저장이 끝난 파일의 attribute를 만지면 그 파일의 게시가 그때마다 늦는다: 그 크기를 모른다.

**남는 것.** inode 변경 시각의 한 틱 안에서 다시 쓰고 수정 시각을 되돌린 쓰기는 가를 수 없다(test는 그 시각이 달라질 때까지 쓰기를 되풀이한다). inode 변경 시각을 읽지 않는 OS에서는 달라지는 것이 없다.

**실행한 명령과 결과** (이 PC, 따로 둔 branch의 tree)

| 무엇 | 결과 |
|---|---|
| `go test -count=1 -run 'TestAFileWrittenAgainWithItsTimeSetBackDidNotStay'`, 고치기 전 | 두 칸 실패(위) |
| 같은 것과 뒤집은 test 둘, `TestATouchedChangeKeepsItsAge…`, `TestTheSameContent…`, 고친 뒤 | ok |
| glance·나이·게시의 test 묶음(`-run 'Touch\|Age\|Stay\|Glance\|Quiet\|Whole\|Draft\|Written\|Saves\|Ripe\|Alone\|Part\|Change\|Pace\|Hint\|Moved\|Arriv\|Link\|Mode\|Half\|Settle\|Publish\|TestR5S2\|TestR7Journal\|TestR8No'`: top-level 151개), 고친 뒤 test를 뒤집기 전 | 실패 2(위 표의 둘), 89.5초 |
| 같은 묶음, test를 뒤집은 뒤 | ok, 87.4초 |
| `go vet`(darwin, linux, windows, freebsd), `gofmt -l` | 깨끗하다 |

**돌리지 않은 것.** 이 branch의 package 전체(총괄 agent의 지시: 이 branch는 제 test와 glance·나이의 test만), Linux에서의 실행, 두 번째 Mac, `-race`.

## 리뷰 9차의 수정, 원인 K: 한도 크기의 revision (`f6d2b69` 뒤의 commit, 2026-12-26)

구현한 agent의 자체 검증이다: **독립 리뷰가 아니다.** 9차 묶음의 다른 원인(A–J)의 증거는 이 절에 없다(따로 적는다). 결정과 한계는 [ADR-037](../../../docs/adr/ADR-037.md)의 결정 C "표가 기대는 것"의 2026-12-26 추가와 한계 20·21이다. 총괄 agent가 두 Mac의 trace에서 찾은 것(파일 2,000개의 revision이 30초를 넘는다)의 Worker 쪽 원인 셋과 다시 잰 값이다.

| commit | 무엇 |
|---|---|
| `cc580c7` | K1: 한 묶음의 directory를 깊이마다 만들고 지운다(`placer.makeWays`, `placer.clearWays`) |
| `e65663c` | K1의 test: 규약 표의 묶음 셋, `k1_ways_test.go` |
| `fdbd486` | K2: 제안의 파일을 `git fast-import` 하나로(`repo.store`). 없앤 장치(256개 묶음, 남겨 두는 directory)의 test 둘을 함께 지웠다: 그 commit이 build되게 하려는 것이다 |
| `0a83e03` | K2의 test(`r9_propose_test.go`) |
| `cf25f49` | K1의 변형이 요구한 test 셋. `k1_ways_test.go`에 build 제약을 달았다(없어서 `e65663c`부터 windows·freebsd의 `go vet`이 실패했다) |
| `83e9331` | K3: 일부를 게시한 look이 남은 것을 한 번 더 묻는다 |
| `06fa713` | K3의 test |
| `0adda49`, `0827e88` | K3의 막음(다시 묻는 look은 제 자신의 다음 look이 아니다)과 그 test. 아래 "K3의 첫 commit에 있던 결함" |

`cc580c7`과 `e65663c`의 commit message는 제목 뒤에 빈 줄이 없다(쓴 agent의 실수다): `git log --oneline`이 첫 문단을 제목으로 보인다. 내용은 맞다. 고쳐 쓰지 않았다(amend와 rebase는 이 작업의 규칙이 금한다).

### 고치기 전에 실패한 것

| test | 고치기 전의 code에서 |
|---|---|
| `TestTheLogIsFlushedByTheDepthNotByTheDirectory` | directory 301개에 log의 내림이 만들기 608번·지우기 307번(상한 24). 지금은 12번·9번 |
| 규약 표의 새 묶음 셋(directory 셋을 만든다, 셋을 비운다, 둘을 비우고 둘을 만든다) | "기계가 멈추면 남을 수 있는 것"을 directory 하나로 둔 옛 규칙으로는 실패한다(예: `a`, `b`, `c`가 빈 채 남는다): 넓어진 읽기(ADR-037 한계 21)가 여기서 보인다 |
| `TestR9TheCommandsOfAProposalDoNotGrowWithItsFiles` | 게시하는 look의 `hash-object`가 파일 7개에 2번, 700개에 4번 |
| `TestR9AProposalHoldsOnlyWhatItsLookRead` | 파일을 쓰는 명령(`fast-import`)이 돌지 않는다("the test does not run what it names") |
| `TestWhatIsLeftWhenAPartIsSent` | "익은 나머지는 같은 look에서 간다"와 "look 하나는 두 번까지 게시한다"가 게시 1번으로 실패. 나머지 두 경우(아직 익지 않은 나머지, 받아들여지지 않은 일부)는 전에도 통과한다 |

`TestWhatIsLeftWhenAPartIsSent`는 `TestARestThatRipensWhileAPartIsSent`를 대신한다: 그 test는 K3이 없앤 기다림(일부를 보낸 look 뒤의 quiet와 look 하나)을 고정하고 있었다. test가 틀린 쪽이다.

**K3의 첫 commit(`83e9331`)에 있던 결함 하나와 test의 기대 하나**(package 전체를 돌려 찾았다. K3의 변형을 돌릴 때는 고른 test만 돌렸다: 그때 package 전체를 돌렸어야 했다).

| 실패한 test | 무엇이었나 | 고친 것 |
|---|---|---|
| `TestAFileThatStaysGoesWhateverElseIsGoingOn`의 "a revision at the file limit with an addition pending" | **제품의 결함.** 일부를 보내는 데 2초 넘게 걸리자(파일 2,000개, 바쁜 PC), 그 look이 처음 본 지움이 다시 묻는 때에 "익었다"로 읽혀 둘째 게시에 들었다: 한 look이 처음 찾은 변경을 그 look이 게시했다(ADR-034 결정 2·8의 "두 번"은 look 둘이다) | 제품: 나이마다 그것을 시작한 look을 적고(`pathAge.look`), 그 look에서는 익지 않는다. test: `TestWhatIsLeftWhenAPartIsSent`에 두 경우("found first by the look that sent the part", "found written again by the look that sent the part")를 더했다. 둘 다 `83e9331`의 제품에서 게시 2번으로 실패한다 |
| `TestAFailedPublicationIsRemembered`의 "another change"(두 원인 모두) | **test의 기대.** 보내지 못한 제안(v2)을 다시 보낸 look이, 앞의 look이 찾은 변경(v3)을 그 뒤에 따로 보내지 않는다고 적고 있었다(보내기 2번, 게시 1번). K3 뒤에는 같은 look이 v3을 그 revision 위에 보낸다(보내기 3번, 게시 2번) | test: 기대를 고치고 두 게시의 내용(v2, 그다음 v3)을 본다 |

막음을 넣자 `TestTheAgeOfChanges`와 `TestWhatIsRipeMayGoAlone`이 실패했다: 둘은 판단하는 함수(`settled`)를 look 하나마다 한 번씩 직접 부르는데 look의 번호는 `Once`가 매긴다. 부를 때마다 번호를 하나 매기게 했다(기대는 그대로다).

막음의 변형 셋: 다시 쓰인 것으로 찾은 변경에 look을 적지 않는다 → "found written again…"이 실패. 처음 찾은 변경에 look을 적지 않는다 → "found first…"가 실패. look의 번호가 늘 같다 → 어느 변경도 익지 않아 네 경우가 게시 0번으로 실패.

### Mutation (고친 code를 하나씩 되돌리거나 깨고, 이름한 test가 잡는지)

K1, 변형 열둘(`go test -overlay`, 고정한 package 사본에 대고).

| # | 변형 | 결과 |
|---|---|---|
| m1 | 만들기의 의도를 쓴 뒤 내리지 않는다 | 검출: `TestWhatIsOnTheDiskBeforeEachActOfTheProtocol` |
| m2 | 만들기의 결과를 쓴 뒤 내리지 않는다 | **처음의 test들은 놓쳤다.** 규약 표는 "남아도 되는 directory"를 실행의 내림 사건에서 계산해, 내림이 없어지면 허용도 같이 넓어졌다. `TestAStopAfterTheMakingsAreRecordedLeavesNoDirectory`를 더했다: 만들기와 그 기록이 끝난 뒤의 모든 경계에서 기계가 멈춰도 빈 directory가 남지 않는다. 변형에서는 파일을 준비하는 동안의 멈춤마다 그 깊이의 directory가 남는다 |
| m3 | 지우기의 의도를 쓴 뒤 내리지 않는다 | 검출: 같은 test와 `TestTheDirectoryProtocolEndsByItself`, `…AfterASecondStop` |
| m4 | `settle`이 지금 하는 일의 의도(`acting`)를 가리지 않는다 | 검출: test 일곱(`TestAnIntentOfTheBatchIsNotConcludedByItsOwnAct` 등) |
| m5 | 하지 못한 지우기를 `not`으로 적지 않는다 | 검출: `TestARemovalTheWorkerDidNotMakeIsNotBelieved`, `TestADirectoryMadeAnewBetweenTheLookAndTheRemovalStays`(처음 쓴 변형은 build되지 않았다: 고쳐 다시 돌렸다) |
| m6 | 파일을 놓는 변경 앞에서 지우지 않는다(묶음의 끝에서만) | 검출: test 다섯(`TestARecordOfADirectoryThatFailsStopsTheBatch` 등) |
| m7 | 하지 못한 만들기를 `not`으로 적지 않는다 | **살아남는다, 같은 동작이다**: 결과 없는 만들기의 의도는 그 단계를 지나는 다음 일이나 복구가 그 단계를 보고 똑같이 `not`으로 결론짓는다(`settle`, 규약 표의 4번 줄). 달라지는 것은 그 줄을 누가 쓰는가뿐이다(처음 쓴 변형은 build되지 않았다: 고쳐 다시 돌렸다) |
| m8 | 지우는 순간의 "본 그 directory인가"를 보지 않는다 | **살아남는다, 이 test들이 닿는 길에서는 같은 동작이다**: 그 단계로 가는 길을 지우기 전에 다시 증명하므로(`tree.dirAt` → `placer.level`), 사이에 바뀐 directory는 그 검사에 닿기 전에 거절된다. `TestADirectoryMadeAnewBetweenTheLookAndTheRemovalStays`가 그 경우를 고정한다(변형에서도 통과한다). 검사는 둘째 방어로 남겼다 (2026-12-27 고침) 같은 동작이 아니다: 지움의 의도를 적는 사이에 directory가 바뀌면 이 검사만 막는다(Codex R10-M3). `TestR10ARemovalIsOfTheDirectoryThatWasTold` |
| m9 | "Worker가 만든 것만 지운다"(`made`)를 보지 않는다 | 검출: test 넷(`TestAnEmptyDirectoryOfTheUsersStaysAfterTheUndoing` 등) |
| m10 | 증명하지 못한 경로를 알리지 않는다 | 검출: `TestAPathLeftWaitingByACommandEndsWhenItsWayIsBack` |
| m11 | 하지 못한 지우기의 `not`을 내리지 않는다 | 검출: `TestWhatIsOnTheDiskBeforeEachActOfTheProtocol` |
| m12 | 실패한 만들기가 묶음을 멈추지 않는다 | **처음의 test들은 놓쳤다**: 그 뒤에 경로마다의 만들기가 한 번 더 해 보아 성공했다. `TestAMakingThatFailsStopsTheBatch`를 더했다(변형에서는 한 적용이 같은 directory를 두 번 만들려 한다) |

곧 열둘 가운데 처음의 test가 잡은 것 여덟, 놓쳐서 test를 더한 것 둘(m2, m12), 같은 동작이라 남는 것 둘(m7, m8). (2026-12-27 고침) m8은 같은 동작이 아니라 test가 없던 것이다.

K2, 변형 셋: 제안을 만든 directory를 지우지 않는다 → `TestR9TheCommandsOfAProposal…`("7 files are left")와 `TestR9AProposalHoldsOnlyWhatItsLookRead`. `--local`을 뺀다 → 묶음의 객체가 하나 많다(바뀌지 않은 directory의 tree). 이름의 수를 세지 않는다 → 처음에는 살아남았고(그 뒤의 `mktree`가 빈 이름으로 실패해 게시는 어차피 없었다) `TestR9TheFilesOfAProposalAreNamedByGitOrNotAtAll`을 더해 잡았다.

K3, 변형 셋: 한 번이라는 한도를 없앤다 → 게시 3번. 받아들여지지 않은 일부 뒤에도 다시 묻는다 → 보내기 2번. 일부를 보낼 때 남겨 둔 "확인할 것"을 지우지 않는다 → 다 보냈는데 확인하는 look이 한 번 더 예약된다. 셋 다 `TestWhatIsLeftWhenAPartIsSent`가 잡는다. (2026-12-26 추가: 첫째 변형에 대해서는 `06fa713`에서만 맞았다. `0adda49` 뒤로는 그 test가 잡지 못했고, `a375c28`이 칸을 더해 다시 잡는다: 위 "도구를 바꾼 뒤의 mutant".)

### 잰 것

**Worker가 하는 일, 파일 2,000개**(ADR-037의 표의 원본). 저장소에 두지 않은 test(`TestZZK4`: 두 PC를 한 process에, 1 KB 파일 2,000개를 directory 100개에, 기록을 평소처럼 내리고, test의 Control Plane 안에서 쓴 시간을 `Source`를 감싸 뺀다)를 세 tree에서 돌렸다: 작업 tree, `git archive`로 푼 `f6d2b69`와 `52b8242`. 표본 5개. 이 PC(Apple M1 Max, APFS), 재는 동안의 load average(1분)는 17.8 → 13.9 → 10.2 → 9.6이었다(다른 agent의 작업이 있었다). 초, 중앙값 · 가장 작은 값 · 가장 큰 값.

| | `52b8242` | `f6d2b69` | 작업 tree(K1–K3) |
|---|---|---|---|
| 추가: 찾는 look | 0.33 · 0.32 · 0.34 | 0.33 · 0.33 · 0.34 | 0.33 · 0.32 · 0.46 |
| 추가: 게시하는 look, 묶음을 보내기까지 | 2.43 · 2.37 · 2.47 | 2.47 · 2.42 · 2.54 | 0.61 · 0.58 · 0.74 |
| 추가: 같은 look의 나머지(제 revision을 따르고 다시 읽는다) | 0.49 · 0.45 · 0.51 | 0.45 · 0.45 · 0.46 | 0.47 · 0.46 · 0.49 |
| 추가: 받는 look | 2.52 · 2.46 · 2.74 | 2.41 · 2.39 · 2.48 | 1.55 · 1.53 · 1.57 |
| 수정: 찾는 look | 0.34 · 0.33 · 0.37 | 0.33 · 0.33 · 0.37 | 0.33 · 0.33 · 0.38 |
| 수정: 게시하는 look, 묶음을 보내기까지 | 2.45 · 2.40 · 2.49 | 2.48 · 2.42 · 2.62 | 0.72 · 0.61 · 0.87 |
| 수정: 같은 look의 나머지 | 0.46 · 0.46 · 0.50 | 0.45 · 0.44 · 0.47 | 0.48 · 0.46 · 0.51 |
| 수정: 받는 look | 2.12 · 2.10 · 2.15 | 2.13 · 2.00 · 2.20 | 2.10 · 2.09 · 2.13 |
| 지움: 찾는 look | 0.11 · 0.11 · 0.11 | 0.11 · 0.11 · 0.13 | 0.24 · 0.11 · 0.24 |
| 지움: 게시하는 look, 묶음을 보내기까지 | 0.21 · 0.20 · 0.22 | 0.20 · 0.19 · 0.22 | 0.23 · 0.20 · 0.34 |
| 지움: 같은 look의 나머지 | 0.14 · 0.13 · 0.16 | 0.14 · 0.13 · 0.16 | 0.14 · 0.13 · 0.15 |
| 지움: 받는 look | 2.04 · 2.01 · 2.05 | 2.04 · 2.02 · 2.52 | 1.55 · 1.53 · 1.57 |

- 보내는 쪽의 2.4초가 0.6–0.7초가 된 것은 K2다. 받는 쪽의 추가와 지움이 줄어든 것(2.4–2.5초 → 1.55초, 2.04초 → 1.55초)은 K1이다(directory 100개). 수정은 directory를 만들지도 지우지도 않아 그대로다.
- `52b8242`와 `f6d2b69`가 거의 같다: 그 사이의 변경(9차 묶음의 A–J)은 이 크기의 시간을 바꾸지 않았다.
- 받는 look이 어디에 시간을 쓰는가(같은 tree, 표본 하나, fault 경계 사이의 시간을 경계의 이름으로 더했다). 추가 1.54초: 파일마다의 기록 0.23초(5,997줄), 놓기 0.23초, 놓은 뒤의 확인 0.20초, 이름을 다시 보는 일 0.16초, staging에 쓰기 0.16초, 옮기기 0.10초, log의 내림 29번 0.08초, directory 100개 만들기 0.06초, 마지막 경계 뒤(장부, 정리) 0.15초. 수정 2.15초: 옛 파일을 치우는 일 0.37초, 기록 0.33초, 이름 0.28초, 확인 0.25초, 놓기 0.22초, staging 0.17초, 옮기기 0.16초(3,998번), log의 내림 13번 0.07초, 마지막 경계 뒤 0.15초. 한 곳에 몰려 있지 않다.

**K2: 쓰는 명령**(이 PC, load average 14–21, git 2.56.1, 셋의 중앙값. 두 길의 객체 id는 같다). 쓰기 + `pack-objects`의 초, 보내는 크기.

| 내용 | `hash-object`(전) | `fast-import`(지금) |
|---|---|---|
| 작은 파일 2,000개 | 1.25 + 0.31, 585 KB | 0.09 + 0.02, 585 KB |
| 8 KB 글 2,000개(16 MiB) | 1.56 + 0.75, 4.70 MB | 0.68 + 0.03, 4.70 MB |
| 1 MiB 글 16개 | 0.22 + 2.12, 2.04 MB | 0.62 + 0.02, 2.46 MB |
| 1 MiB 임의 내용 16개 | 0.44 + 1.27, 16.78 MB | 0.76 + 0.06, 16.78 MB |
| 파일 하나 | 12.5 ms, 57 byte | 14.0 ms, 57 byte(`unpackLimit`을 두지 않으면 25.9 ms) |

압축을 낮추면(`core.compression` 1 또는 0) 쓰기는 0.4–0.5초로 줄지만 보내는 크기가 는다(8 KB 글: 5.02 MB, 16.8 MB). 기본값을 그대로 두었다.

**K2: 일부러 건 load 아래의 여유**(ADR-037 한계 20의 원본). 같은 PC(10 core). 돌기만 하는 process 80개와 64 KiB를 쓰고 내리는 process 8개를 띄우고 20초 뒤부터, 내용마다 다섯 번. 그동안 다른 agent의 test 고리 셋도 이 PC에서 돌고 있었다(그 agent의 측정 둘이 이 load와 겹쳐 버려졌다: 그쪽 기록에 있다). load average는 시작에 78, 끝에 219였다.

| 내용 | `fast-import` 중앙값 · 가장 느린 것 | `pack-objects` 중앙값 · 가장 느린 것 |
|---|---|---|
| 작은 파일 2,000개 | 1.66 · 1.93초 | 0.14 · 0.26초 |
| 8 KB 글 2,000개(16 MiB) | 12.94 · 14.52초 | 0.29 · 0.43초 |
| 1 MiB 임의 내용 16개 | 15.42 · 16.14초 | 0.87 · 1.13초 |

시한은 명령마다 30초다. 같은 load에서 전의 길을 재는 것은 첫 줄 뒤에 그만두었다(작은 파일 2,000개: 가장 느린 `hash-object` 묶음의 중앙값 2.00초·가장 느린 것 2.35초, `pack-objects` 2.15·2.93초). 그 견줌은 없다.

**한 번의 저장이 revision 둘로 갈린 표본**(총괄 agent의 두 Mac trace를 읽기만 했다. 파일 2,000개, 추가·수정 표본 60개).

| 보낸 쪽 · 변경 | 표본 | 갈린 것 | 갈린 표본의 저장 시간 |
|---|---|---|---|
| Mac 1 · 추가 | 15 | 3 | 1.25, 2.29, 2.68초 |
| Mac 1 · 수정 | 15 | 4 | 0.23, 1.98, 2.55, 3.17초 |
| Mac 2 · 추가 | 15 | 1 | 0.24초 |
| Mac 2 · 수정 | 15 | 0 | |

갈리지 않은 표본의 저장 시간은 중앙값 0.15–0.52초다. 줄마다 읽은 것은 넷이다(나머지 넷은 수만 셌다): 넷 모두 저장 동안 look의 전체 확인이 돌았고, 먼저 찾은 쪽을 보내는 look이 판단하는 순간에 나머지는 익기까지 0.06, 0.07, 0.11, 0.18초가 모자랐으며, 게시 뒤의 다시 판단은 넷 모두 "나머지가 갈 수 있다"였다(1,711개, 962개, 1,100개, 660개). K3이 쓰는 것이 그 답이다.

### 실행한 명령과 결과 (macOS arm64, 구현한 agent의 실행)

이 PC는 재는 동안 다른 agent의 작업으로 바빴다(load average를 줄마다 적었다): 시간은 이 PC의 그때 값이다.

| 명령 | 결과 |
|---|---|
| `go test -count=1 -run 'Protocol\|Way\|Level\|Director\|^TestR9\|^TestR8\|^TestR7\|Journal\|Propos\|Publi\|Bundle\|Quarantine\|Intent\|Flushed' .`(K1·K2의 commit 전) | 0, 통과 905(하위 test 포함), 185.7초 |
| `go test -count=1 -json .`(`06fa713`의 tree, load average 10 → 89) | **끝나지 못했다**: `go test`의 기본 시한 10분에 걸렸다(`panic: test timed out after 10m0s`). 그때까지 실패한 test는 없었다(통과 1,662). 이 package는 이 PC가 바쁠 때 10분을 넘는다: 아래의 실행은 `-timeout 30m`을 주었다(Makefile과 workflow는 건드리지 않았다. test 시간의 예산은 이 묶음에서 아직 맞추지 않았다) |
| `go test -count=1 -timeout 30m -json .`(같은 tree, load average 46 → 42) | **1(실패)**, 613초. test 둘이 실패: 위 "K3의 첫 commit에 있던 결함 하나와 test의 기대 하나" |
| 같은 명령(막음을 넣은 tree, load average 13 → 27) | **1(실패)**, 651초. `TestTheAgeOfChanges`와 `TestWhatIsRipeMayGoAlone`(위: 부를 때마다 look의 번호를 매기게 했다) |
| 같은 명령(`0827e88`, load average 13 → 27, 도중에 83) | **0**, 642초. test 489개 통과(하위 test까지 1,765), 건너뜀 47, 실패 0 |
| `GOOS=darwin\|linux\|windows\|freebsd go vet .`(`0827e88`) | 넷 다 0. `e65663c`부터 `cf25f49` 앞까지는 windows와 freebsd에서 실패했다(`k1_ways_test.go`에 build 제약이 없었다) |
| `gofmt -l .` | 출력 없음 |
| `make docs-check`(이 기록을 넣은 tree) | 0: `PASS: 30 policies / 30 trace rows / 30 acceptance cases`, `Ran 66 tests … OK` |
| `python3 context/evidence/OPS-009/registry_rules_check.py`, `conservation_check.py`, `adr_limits_check.py HEAD` | 셋 다 0(`total flagged: 0`, `flagged: 0`). 이 절의 commit은 승인된 ADR을 건드리지 않았다 |

K의 test가 package에 더한 시간(`0827e88`의 실행, 바쁜 PC에서의 값): `TestTheLogIsFlushedByTheDepthNotByTheDirectory` 55.8초, `TestR9TheCommandsOfAProposalDoNotGrowWithItsFiles` 20.2초. 둘 다 다른 test와 함께 돈다(`t.Parallel`). 조용한 장비에서의 값과 예산(두 번째 Mac 약 300초)에 대는 일은 하지 않았다.

### 하지 않은 것, 재지 않은 것

- 두 Mac의 측정(K1–K3 뒤)과 Linux image의 package 실행: 총괄 agent가 한다. 여기의 시간은 모두 한 PC의 것이다.
- "모자란 0.06–0.2초를 기다려 한 revision으로 보낸다": 규칙을 바꾸는 일이라 만들지 않았다(ADR-037).
- 받는 쪽의 수정 2.1초를 더 줄이는 것: 하지 않았다(위의 나눔: 한 곳에 몰려 있지 않다).
- **확인만 한 것**(총괄 agent가 본 log "a scope was not followed this time", `fs.not_found`): directory 여럿을 지우는 동안 전체 확인이 윗 directory를 나열한 뒤 그 아래 directory가 지워지면 그것을 나열하는 호출이 "없다"로 실패하고(`tree.walk`), 그 look은 그 scope를 따르지 않는다. 다음 look(glance가 그 변화를 보므로 quiet 뒤, 아니면 주기)이 다시 본다. 고치지 않았다: 사라진 directory를 "비어 있다"로 읽으면 전체 확인 도중에 이름이 바뀐 directory가 한 look에서는 지움으로, 다음 look에서는 추가로 찾아져 revision 둘로 갈린다. 지금은 그 look을 통째로 버려 그렇게 되지 않는다. 경고 수준의 log가 해롭지 않은 경합에 나오는 것은 backlog 후보다(낮음).

## `533f887`의 CI 실패 셋과 main `b329f7b`의 merge (2026-12-26)

구현한 agent가 적는다(독립 검증이 아니다). `533f887`의 CI(run 51889915694, pull request #50)는 job 셋이 실패했다(linux amd64의 go·web·docs와 integration, macos arm64 go. compose와 e2e는 통과). 조정 agent가 log 셋과 함께 넘겼고, 실패마다 원인을 먼저 찾았다. 이 절의 commit은 push되지 않았다: push와 CI는 조정 agent의 일이고, 고친 head의 run은 이 기록에 없다.

| 실패 | job | 원인 | 제품인가 test인가 | commit |
|---|---|---|---|---|
| `internal/telemetry`의 `TestNoLogCallCarriesAnError`(`sync.go:558`) | 셋 다 | 거절의 log 줄이 두 flag를 거절(`Unsupported`, 명령이 돌려주는 오류 type이다)에서 log 호출의 인자 안에서 읽었다: ADR-024 결정 7은 log 호출의 인자 어디에도 `error`인 값을 두지 않는다. 그 규칙은 main `14ac171`의 merge로 들어왔다 | 제품(log 호출의 꼴). 그 줄이 싣는 것은 바뀌지 않았다 | `4b389c9` |
| `TestR7PersonalMadeAnewIsReboundAndMarksFollow`(`r7_marks_test.go:153`) | Linux 둘 | 지우고 다시 만든 directory가 지운 것과 같은 device:inode를 받았다. test가 "새 directory의 identity는 옛것과 다르다"고 가정했다 | test의 가정. 제품은 두 경우 모두 옳다(아래) | `8c8dcbe` |
| `TestTheDirectoryProtocolEndsAfterASecondStop` 등의 "too many open files" | macOS | test가 process의 죽음으로 끝낸 실행(test가 받는 panic)이 쥐고 있던 staging directory의 handle이 그 test process에 닫히지 않고 남았다: package의 test가 끝날 때 12,084개 | test가 죽음을 흉내 내는 방식. 돌아오는 길에서는 제품이 descriptor를 남기지 않는다(test 둘). 고친 곳은 제품 세 군데의 `defer`(panic이 지나갈 때도 닫는다: 도는 Worker에는 달라지는 것이 없다)와 test의 장치 | test `054daa3`·`508a851`, 제품 `cce4993` |

### 1. log 호출 (ADR-024)

`Syncer.refuses`의 `s.log.Warn(..., "journalLeft", u.Journal, "stagingLeft", u.Staged)`에서 `u`가 `Unsupported`이고 그 type이 `Error()`를 가진다. test는 인자 안의 식마다 type을 보므로 `u`가 걸린다. 오류의 글은 그 줄에 실린 적이 없다(고정된 말, 고정 code `scope.unsupported_filesystem`, bool 둘). 고친 것: 두 값을 호출 전에 읽는다. 줄의 말과 속성 다섯은 그대로이고(`refuse_test.go`가 값으로 본다: `TestD29…` 통과), RECOVERY의 글도 그대로다. `851c537` 뒤에 이 branch가 더한 log 호출은 이것 하나다(`git diff 851c537..533f887`의 나머지 log 호출 셋은 main의 merge가 가져온 Control Plane의 것이다). 고치기 전 `go test -run TestNoLogCallCarriesAnError ./internal/telemetry/`는 CI와 같은 줄로 실패했고(26 packages, 120 log calls), 고친 뒤 `go test ./internal/telemetry/`는 ok다.

### 2. 다시 만든 directory가 같은 identity를 받을 때

**단언이 본 것.** `c.In != now || c.In == old`: 표시가 지금의 directory를 이름하고, 그것이 지운 directory가 아니어야 한다. Linux에서 둘의 identity가 같아 뒤의 절이 참이 되었다(그래서 실패의 글이 같은 두 값을 찍었다).

**`851c537`에서 왜 통과했는가.** 그 test는 `1cf52a9`부터 그대로 있었다. 지운 번호를 다음에 만드는 directory가 받는 것은 그 사이에 같은 file system에 다른 것이 만들어지지 않았을 때다: 나란히 도는 다른 test가 그 순간 파일을 만들면 번호가 달라진다. 통과는 그 우연이었다. 측정(Linux container, 아래 "Linux에서 돌린 것"):

| 실행 | `533f887`의 test와 제품(`4b389c9`의 binary) | `851c537` |
|---|---|---|
| 그 test만(`-test.run '^TestR7PersonalMadeAnewIsReboundAndMarksFollow$' -test.count=10`), 이 agent | 10번 가운데 10번 실패 | 10번 가운데 10번 실패 |
| `-test.run MadeAnew -test.count=10`(나란히 도는 `TestR6RSharedDirectoryMadeAnewUnderTheSameNameIsAnother`와 함께), 이 agent | 10번 가운데 5번 실패(한 실행), 다른 실행에서 10번 가운데 6번 통과 | 10번 가운데 2번 실패(한 실행), 다른 실행에서 7번 통과 |
| `-test.run MadeAnew -test.count=5`, 조정 agent(두 번째 Mac의 container, TMPDIR을 ext4 volume과 overlay에) | 5번 가운데 2번(ext4), 1번(overlay) 실패 | 재지 않았다 |

`8c8dcbe`의 commit message는 "by itself: every time … among the parallel tests: now and then"이라고 적었다. "by itself"는 첫 줄의 실행(그 test 하나만)이고 그 실행에서는 열 번에 열 번이다. 조정 agent의 실행은 둘째 줄의 꼴(나란히 도는 test가 하나 있다)이고 거기서는 열 번에 세 번이다. message만 읽으면 Linux에서 늘 실패한 것으로 읽힐 수 있다: 그렇지 않다는 것을 여기 적는다(commit은 고치지 않는다).

**같은 identity일 때 Worker가 내리는 결론.** 제품은 "지운 것을 다시 만들었는가"를 identity로 정하지 않는다.

- `personal/`(게시와 지움이 있는 scope): directory는 Worker가 그 안에 쓴 표식(`.aeos-dir`의 무작위 값)과 장부의 `Dir`로 안다(`sync.go`의 묶음, ADR-016 결정 11). 다시 만든 directory에는 표식이 없으므로 번호가 같아도 새 directory다: 장부를 다시 묶고(`rebind`: `Unplaced`에 revision의 파일 전부, `Surveyed`를 내린다), 거기 없는 파일을 지운 것으로 게시하지 않고, revision의 파일을 다시 놓고, 기다리는 경로의 표시는 남기되 그 경로에는 쓰지 않는다. 그 look 전에는 명령이 `ErrOtherDirectory`로 거절한다(`manage.go`의 표식 비교). 옛 directory가 "비워진 것"으로 읽히는 길은 없다: 그렇게 읽으려면 표식이 남아 있어야 한다.
- `shared/`(받기만 한다. 표식이 없다): 게시되는 것이 없고, look은 없는 파일을 다시 쓰되 기다리는 경로에는 쓰지 않는다. identity가 쓰이는 곳은 `config resolve`가 "표시가 찾은 그 directory인가"를 보는 한 곳(`foundHere`)이고, 번호가 같으면 그 비교가 가르지 못해 내용의 비교(`lastFound`)만 남는다. 그 경우에 명령이 할 수 있는 것과 결정 29의 1번 안이라고 본 까닭은 ADR-037 "남는 한계" 18에 적었다(수용된 한계가 아니다).

**재현.** identity를 바꿔 끼우는 seam은 없다(`tree.self`는 file system에 직접 묻는다). 대신 Linux에서 그 순서를 돌리면 같은 번호가 나온다. 새 test 셋(`madeanew_test.go`)은 어느 번호를 받든 통과하고 받은 쪽을 log에 적는다: Linux container에서 `-test.count=5`와 `-test.count=3`으로 돌렸을 때 매번 "has the identity of the one removed: true"였고(조정 agent의 두 번째 Mac의 container에서도 매번 true), macOS(APFS)에서는 false다.

| test | 보는 것 |
|---|---|
| `TestADirectoryMadeAnewIsANewOneWhateverItsIdentity` | `personal/`을 지우고 파일 하나만 넣어 다시 만든다. look 전의 `resolve` 둘이 `ErrOtherDirectory`. look 셋마다: 장부의 `Dir`이 새 표식이고 directory의 표식과 같다, 게시 0건(없는 `a.md`를 지운 것으로 내지 않는다), `b.md` 그대로, `a.md`는 기다리고 쓰이지 않으며 표시는 "파일 없음, 이 directory". 그 뒤 `resolve --theirs`가 revision의 파일을 쓴다 |
| `TestASharedDirectoryMadeAnewIsNotActedOnBeforeALook` | `shared/`를 지우고 빈 채로 다시 만든다. look 전의 `resolve` 둘이 거절하고 표시가 남고 directory는 빈 그대로. look 뒤: `b.md`가 다시 쓰이고 `a.md`는 쓰이지 않는다, 게시 0건 |
| `TestASharedDirectoryMadeAnewWithTheSameFileIsToldApartOnlyByItsIdentity` | 다시 만든 `shared/`의 그 경로에 마지막 look이 찾은 것과 같은 내용. 번호가 다르면 명령이 거절하고, 같으면 요청대로 한다(`--theirs`: 공유 설정의 파일, `--mine`: 그대로). 어느 쪽이든 그 밖의 것은 바뀌지 않고 게시 0건 |
| `TestR7PersonalMadeAnewIsReboundAndMarksFollow`(고친 것) | 지우는 directory를 test가 끝날 때까지 열어 둔다: 열려 있는 directory의 번호는 다시 나가지 않으므로 두 system 모두에서 새 directory의 identity가 다르고, 단언 둘이 그대로 뜻을 가진다(느슨하게 하지 않았다) |

test로 두지 않고 한 번 돌려 본 것(Linux container, 같은 번호): 다시 만든 `shared/`의 그 경로에 **다른** 내용의 파일이 있으면 `--theirs`는 거절하고, `--mine`은 표시를 끝내고 파일을 그대로 둔다(그 뒤 look 둘을 지나도 그 내용 그대로, 게시 0건). 빈 directory면 둘 다 거절한다.

### 3. descriptor

**잰 것**(macOS arm64. package의 test 전체를 도는 동안 process의 열린 descriptor를 20 ms마다 `/dev/fd`로 센 `TestMain`을 `-overlay`로 끼운 것이다: 저장소에 두지 않았다. 세는 쪽이 `/dev/fd`를 여는 순간이 이 절의 새 test 하나의 셈에 끼어들어 그 실행들에서는 그 test가 실패한다: 끼우지 않은 실행에서는 통과한다).

| tree | 가장 많을 때 | test가 다 끝났을 때 | 가장 많을 때의 내용 |
|---|---|---|---|
| `533f887`의 제품과 test(`8c8dcbe`의 tree) | 12,165 | 12,084 | staging directory(`.aeos-tmp`)의 handle 11,705 |
| 제품을 고친 것(`cce4993`의 제품, 장치는 전 그대로) | 2,295 | 130 | 규약의 칸(cell)이 test가 끝날 때까지 쥔 directory handle 2,090 |
| `cce4993`(장치도: 칸이 실행마다 directory를 열고 닫는다) | 646 | 54 | staging의 파일과 scope의 파일 574(`.aeos-tmp/gone` 239, `.aeos-tmp/<번호>` 181, `d/a.md` 154): 죽은 실행이 쥐고 있던 것으로 본다(이름이 칸의 것이다. 하나씩 따라가 확인하지는 않았다) |
| `508a851`(죽음 열여섯마다 수거) | 560 | 54 | 파일 1,999개의 revision을 적용하는 test 둘의 staging 파일 508 |
| `851c537`(CI가 통과한 commit. 견주려고 쟀다) | 5,919 | 5,840 | staging directory의 handle 5,622: 같은 쌓임이 그때도 있었다 |

이 Mac의 한도는 soft 245,760(Go의 runtime이 시작할 때 soft를 hard까지 올린다: shell의 soft를 256으로 두고 재도 같다)이라 `533f887`에서도 통과했다. hosted macOS runner의 한도는 재지 못했다(그 runner에서 실행해 보지 않았다). 그 runner에서 `851c537`은 통과했고 `533f887`은 실패했으므로, 거기서도 이 Mac과 같은 수가 열린다면 한도는 5,919와 12,165 사이다. 쌓임은 `851c537`에도 있었고, 그 뒤의 commit(결정 29의 구현과 그 test)이 죽음으로 끝나는 실행을 두 배쯤으로 늘려 한도를 넘겼다.

**새는 것인가.** 돌아오는 길에서는 아니다. `descriptors_test.go`의 둘이 고치기 전의 제품(`8c8dcbe`)에서 통과한다.

- `TestNoApplicationLeavesADescriptorOpen`: 묶음 열의 경계마다 오류로 끝난 적용 519개와 그 뒤의 시작들: 앞뒤의 수가 같다.
- `TestNoLookLeavesADescriptorOpen`: Worker의 look(revision 적용, 바뀐 것 없음, 다시 시작한 Worker의 첫 look, 거절된 scope, 여덟 걸음마다의 실패(그 look에서 되돌림 12, journal이 남음 10)와 그것을 이어받는 look): 내내 5개.
- 저장소에 두지 않은 전수 실행(같은 test의 처음 꼴): look의 모든 걸음에서 한 번 실패와 그 뒤 내내 실패, 두 scope로 181걸음(335 s), `personal/`만으로 89걸음(154 s): 수가 달라진 곳이 없다.

남는 것은 죽음의 흉내다. test는 seam에서 panic을 내고 받아 같은 process에서 이어 간다. 그때 실행이 쥔 것 가운데 staging directory의 handle(정수 descriptor)은 아무도 닫지 않고, 파일(`os.File`)은 runtime이 수거할 때 닫힌다. 죽음 하나가 남기는 것을 쟀다(묶음 열, 경계 345개): 고치기 전 2–7개, 수거 둘 뒤에도 모든 칸에서 1개. 고친 뒤 수거 뒤 0개.

**고친 것.**

- 제품(`cce4993`): 적용(`tree.apply`), 다시 쓰기(`Syncer.put`), 명령(`desk.resolve`)이 placer와 journal의 log를 전과 같은 자리에서 닫고, 같은 둘을 `defer`로도 닫는다. `tree.begin`은 넘겨주지 못한 placer를 닫는다. Worker는 panic을 받지 않으므로(`internal/worker`, `cmd/worker`에 `recover()`가 없다) 도는 Worker에서 달라지는 것은 없다. 두 번 닫는 것은 아무 일도 아니다(`placer.close`는 닫은 handle을 잊고, 닫힌 `os.File`은 다시 닫히지 않는다).
- test(`054daa3`): `TestARunThatDiedHoldsNoDescriptor`(죽음 1,175개: 적용, 명령의 실행, 죽음 뒤의 시작의 경계마다. 고치기 전의 제품에서 첫 죽음에 실패: "6 descriptors are open after it, 5 were before"). 규약의 칸은 실행마다 directory를 열고 닫는다(process가 그러듯이). 명령의 걸음을 옮겨 적은 장치도 제품처럼 `defer`로 닫는다.
- test(`508a851`): 죽음을 받는 두 장치(`wayCell.guarded`, matrix)가 열여섯 번마다 수거한다. 세는 test 둘은 세기 전에 한 번 수거한다.

**`ulimit -n 256`.** 조정 agent가 시킨 대로 그 한도에서 package를 돌렸다. `508a851`의 tree에서도 실패한다(top-level 73개, "too many open files" 198줄). 까닭은 넓이만이 아니다: 제품이 적용 하나에서 staging의 파일을 묶음(256개, `stageBatch`)만큼 한꺼번에 열어 둔다. 파일 1,999개의 revision을 적용하는 test는 혼자 돌아도 256을 넘는다. 이것은 제품의 설계 상수이고 이 차례에 바꾸지 않았다(ADR-037 "남는 한계" 19에 적었다). 한도 1,024(`ulimit -n 1024`, hard도 1,024)에서는 `508a851`의 package 전체가 PASS다("too many open files" 0줄): 한도 256에서의 실패는 그 묶음 크기와 나란히 도는 큰 revision의 test 때문이고, 쌓임 때문이 아니다.

### Linux에서 돌린 것

이 PC의 Docker(linux/arm64)에서, git 2.47.3이 든 Debian 13 image(이 PC에 이미 있던 것. 새로 받지 않았다)를 `--rm --network none`으로 띄우고, macOS에서 `GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go test -c`로 만든 package의 test binary를 읽기 전용으로 넣어 돌렸다. `/tmp`는 container의 overlay다(ext4 위). 이 agent가 띄운 container뿐이고 다른 container는 건드리지 않았다.

- 위 표의 실행들.
- package 전체(`8c8dcbe`의 tree): 첫 실행은 둘이 실패했다(`TestR3CodexM1AWriteOfTheSameLengthIsNotWhatArrivedWhole`: "published "half\n" within 5 s of the write", `TestR6S7AFaultOfGitIsNoVerdictOnARevision/ls-tree_-r_-z_-l`: "git was not asked"). 그때 같은 PC에서 이 agent가 build와 다른 test를 함께 돌리고 있었다. 둘만 따로 `-test.count=3`으로 돌리면 `851c537`과 이 tree 모두 통과하고, 다른 것을 돌리지 않으며 package 전체를 다시 돌린 것은 PASS다. 시간에 기대는 test가 load에서 실패한 것으로 보지만 원인을 확인한 것은 아니다. CI의 Linux job에서는 그 둘이 실패하지 않았다.
- `cce4993` 뒤의 tree는 Linux에서 돌리지 않았다(push 뒤 CI).

### main `b329f7b`의 merge (`830641b`)

조정 agent의 지시로 합쳤다(PR #58이 main에 들어온 뒤 #50이 CONFLICTING이었다). 겹친 파일은 `context/BACKLOG.yaml` 하나, 자리는 `incremental_checks`의 끝이다(양쪽이 같은 entry 뒤에 더했다). 둘 다 두었다: main의 여섯을 main의 순서로, 그 뒤에 이 branch의 하나(2026-12-26, main `14ac171`). 합친 결과를 양쪽·공통 조상과 JSON으로 견주었다:

| 본 것 | 결과 |
|---|---|
| 항목 | 284(공통 조상 280, 이 branch 280, main 284: BL-281–BL-284는 main의 것). 양쪽이 다 고친 항목 0. 한쪽만 고친 항목은 고친 쪽 그대로 |
| 이 branch가 고친 줄 번호 셋(BL-089, BL-090, BL-094의 `docs/adr/ADR-016.md:168`) | 그대로 |
| BL-086 | main의 것과 같다(`TestSavesThatGoOnDoNotPutOffLooksForGood/a_file_that_keeps_changing`의 member 줄 포함) |
| `incremental_checks` | 30(공통 조상 23 + 이 branch 1 + main 6). 어느 쪽의 entry도 빠지지 않았고 겹친 것이 없다 |
| `rules`, `exceptions`, `values`, `policy` 등 | 양쪽이 같다. `updated`는 main의 것 |
| `context/ACTIVE_TASKS.yaml`(자동으로 합쳐졌다) | task 66. 양쪽이 다 고친 task 0 |

### 실행한 명령과 결과 (이 기록의 tree, macOS arm64)

| 명령 | 종료 상태와 결과 |
|---|---|
| `gofmt -l internal cmd` | 출력 없음 |
| `GOOS={darwin,linux,windows,freebsd} GOARCH=arm64 go vet ./internal/worker/... ./cmd/worker/... ./internal/telemetry/` | 넷 다 0 |
| `go build ./...` | 0 |
| `go test -count=1 -timeout 60m ./internal/worker/... ./cmd/worker/... ./internal/telemetry/`(`508a851`의 code. 한도는 이 Mac의 것) | 0: `internal/worker` 178.6 s, `internal/worker/configsync` 581.7 s, `cmd/worker` 2.6 s, `internal/telemetry` 1.3 s |
| package의 test binary를 `bash -c 'ulimit -n 1024; …'`로(`508a851`) | 0, PASS |
| 같은 것을 `ulimit -n 256`으로(`508a851`의 code, commit 직전의 tree) | 1: top-level 73개 실패, "too many open files" 198줄. 까닭은 위 |
| CI에서 실패한 셋을 이름으로: `TestNoLogCallCarriesAnError`, `TestR7PersonalMadeAnewIsReboundAndMarksFollow`, `TestTheDirectoryProtocolEndsAfterASecondStop` | 통과(뒤의 것은 네 subtest, 칸 840·843개를 적은 줄이 보인다) |
| `go test -run Descriptor`를 고치기 전의 제품(`8c8dcbe`의 `sync.go`·`manage.go`·`placement.go`를 `-overlay`로)에 | `TestARunThatDiedHoldsNoDescriptor`만 실패, 나머지 둘 통과 |
| `python3 context/evidence/OPS-009/registry_rules_check.py`(합친 tree, `a23cfb7`) | 0, `total flagged: 0`, 항목 284, task 66. 출력: [`registry_rules_check_b329f7b.txt`](registry_rules_check_b329f7b.txt) |
| `python3 context/evidence/OPS-009/conservation_check.py` | 0, `flagged: 0`. 출력: [`conservation_check_b329f7b.txt`](conservation_check_b329f7b.txt) |
| `python3 context/evidence/OPS-009/adr_limits_check.py HEAD`(`a23cfb7`)와 `… b329f7b` | 둘 다 0. HEAD: same 292, edited 27(appended 21, rewritten 6). main `b329f7b`: same 296, edited 23(appended 17, rewritten 6). 다시 쓴 줄 여섯은 main의 것 그대로이고 이 branch의 것은 덧붙임 넷이다(전과 같다). 출력: [`adr_limits_check_head_b329f7b.txt`](adr_limits_check_head_b329f7b.txt) |
| `mise exec -- make docs-check` | 0: `validate_bundle.py` PASS, `scripts/test_pr_audit.py` 66 tests OK |
| `git diff --check`(작업 tree, 그리고 `b329f7b..HEAD`) | 0, 출력 없음 |

돌리지 않은 것: `-race`, `make check`, `make test-integration`(조정 agent가 두 번째 Mac에서 돌린다), `cce4993` 뒤의 tree의 Linux 실행, hosted macOS runner에서의 실행, Windows·FreeBSD(vet만), 한도 256인 Worker가 큰 revision을 만났을 때의 동작.

## main `14ac171`을 합친 뒤의 맞춤 (2026-12-26)

조정 agent가 후보 `14cfc0e` 위에 main `14ac171`을 합쳤다(merge commit `c0d28af`: 겹친 자리 없이 자동으로 합쳐졌다고 알려 왔다. 이 branch가 main과 갈라진 자리는 `b0eca3d`였다). 그 tree에서 조정 agent가 돌린 `context/evidence/OPS-009/registry_rules_check.py`가 스물셋을 냈다(R12 다섯, R17 셋, R23 열다섯). 아래는 그 맞춤이고 구현한 agent의 기록이다: **독립 검증이 아니다.** 제품 code와 test는 바꾸지 않았다.

| commit | 한 일 |
|---|---|
| `c6fc1ee` | 승인된 ADR의 한계 줄 둘을 승인된 글로 되돌리고 이 branch의 글을 그 뒤에 두었다(아래 "한계 줄") |
| 이 기록의 commit | registry의 자리 셋, task 기록의 첫 낱말 다섯, `incremental_checks`의 한 줄, 검사의 출력, 이 절 |

### registry와 task 기록

- **R17 셋, R23 열다섯.** BL-089, BL-090, BL-094의 `approval_basis`가 `docs/adr/ADR-016.md:167`의 글을 든다. 그 글("9. 한계들(특히 2번 줄 단위 병합, 14번 파일↔directory 전환, 16번 번갈아 게시, 19번 놓는 순간의 저장).")은 이 branch에서 168행에 있고 main의 167행과 byte까지 같다(`cmp`): 이 branch가 그 위, 한계 19 아래에 한 줄을 더해 한 줄 내려갔다. 세 곳의 `source`의 줄 번호만 고쳤다. `words`, `covers`, 항목의 내용·상태·줄·수는 그대로다. `updated`와 항목의 `updated_at`은 건드리지 않았다.
- **R12 다섯.** task P1-003J의 `delivery`의 다섯 칸이 ADR-029 결정 5의 네 낱말(`YES`·`NO`·`PENDING`·`N/A`)로 시작하지 않았다(`PARTIAL` 넷, `FAIL` 하나). 첫 낱말을 지금의 사실로 고쳤고 그 뒤의 글은 그대로 두었다: `implemented` PENDING(구현은 commit되어 있으나 리뷰 9차와 소유자가 정하지 않은 행이 남았다), `tested` PENDING(두 Mac의 재측정 전), `ci` PENDING(지금의 head의 run이 없다: push 전), `review` NO(8차까지 통과가 아니고 지금의 head는 리뷰되지 않았다), `approval` PENDING(merge의 명시 승인은 요청 전).
- registry의 `incremental_checks`에 한 줄을 더했다(ADR-036 적용 세부 9: registry나 task 목록을 고치는 변경의 작성자가 읽기만 하는 검사 둘을 돌려 그 출력을 둔다).
- **하지 않은 것.** 파일 시스템 호환성의 backlog 후보 여섯(결정 29의 4번)은 등록하지 않았다: 번호는 조정 agent가 merge의 차례에 준다. 아래 "덧붙인 줄"의 `covers`도 고치지 않았다.

### 한계 줄 (`c6fc1ee`)

`context/evidence/OPS-009/adr_limits_check.py`는 승인된 ADR의 한계 줄을 승인 commit의 것과 견준다. `c0d28af`에서 그것이 이 branch의 줄 둘을 "rewritten"(승인된 문장이 줄 안에 온전히 서 있지 않다)으로 읽었다: main에서는 아니다. 둘 다 이 PR의 앞선 회차의 commit이 줄 안을 고친 것이다(결정 29의 구현이 아니다).

- **ADR-015 한계 7**(`95de011`): 승인된 두 구절("임시 파일을 지운다.", "잘못된 내용이 자리에 남지는 않게 했다(놓기 직전과 직후에 hash를 확인하고, 다르면 되돌린다).")을 지금의 동작의 글로 바꿔 놓았었다. registry의 BL-089(받아들인 한계)의 줄 하나가 이 한계에 기댄다. main의 줄을 byte까지 그대로 되돌리고(script가 견주었다), 이 branch가 적던 두 사실을 그 뒤에 날짜 있는 주로 두었다(2026-12-24, P1-003J, ADR-037 A 5, 소유자 결정 28).
- **ADR-034 한계 2**(`8d91701`): 줄의 첫 문장 뒤에 ADR-037 결정 C의 문장을 끼워 넣었었다. 승인된 문장은 모두 있었으나 한 덩어리가 아니었다. 그 문장을 줄 끝으로 옮겼다. 낱말은 바뀌지 않았다.

조정 agent가 둘 다 그렇게 하라고 정했다(승인된 글을 승인된 꼴로 되돌리는 것이다). 고친 뒤 `adr_limits_check.py HEAD`가 이 branch가 건드린 한계마다 내는 줄(main `14ac171`의 출력과 다른 줄 전부):

| ADR | main `14ac171` | 이 branch (`c6fc1ee`) |
|---|---|---|
| ADR-015 | edited: 한계 3, 한계 7 (둘 다 appended) | edited: 한계 3, 한계 7, 한계 8 — 한계 7 appended(main과 같다), **한계 8 appended** |
| ADR-016 | edited: 한계 11, 한계 17 (둘 다 appended) | edited: 한계 7, 한계 11, 한계 17 — **한계 7 appended** |
| ADR-034 | edited: 한계 1 (appended) | edited: 한계 1, 한계 2, 한계 14 — **한계 2 appended, 한계 14 appended** |
| 합 | same 297, edited 22(appended 16, rewritten 6) | same 293, edited 26(appended 20, rewritten 6) |

이 branch가 더한 넷은 모두 appended다. rewritten 여섯은 main의 것 그대로이고 이 branch의 것이 아니다(두 출력에서 그 줄들이 같다).

### 덧붙인 줄: merge의 차례에 registry가 맞출 글 (고치지 않았다)

- **ADR-016 한계 7**(ADR-037 결정 B의 주가 덧붙었다). BL-094의 줄 "7"이 이 한계다. 그 항목의 `covers`는 "이 항목의 한계 줄은 승인이 가리키는 commit과 지금의 main에서 글자까지 같다 … (뒤에 고쳐진 줄은 한계 11이고 이 항목에 없다)"고 적는다: 이 branch가 main에 들어가면 한계 7도 뒤에 덧붙은 줄이다(승인된 문장은 온전하다).
- **ADR-015 한계 8**(ADR-037 A로 닫혔다는 글이 덧붙었다). BL-093의 줄(4·5·9·10·12·13·14·15)에 없다. BL-069(열린 항목, task P1-003J)가 이 한계를 든다: 닫는 변경에서 본다.
- **ADR-034 한계 2·14**(ADR-037 결정 C와 B의 글이 덧붙었다). 받아들인 한계의 항목이 드는 한계가 아니다(BL-099는 한계 4·5). 열린 BL-189(한계 2)와 BL-070(한계 14)이 든다.
- **ADR-015 한계 7**: main과 같이 appended이고 주가 하나 늘었다. BL-089의 줄의 근거(ADR-015 "승인받는 것" 5)는 그대로다.

### main의 기록과의 대조

main이 `b0eca3d` 뒤에 더한 글 가운데 P1-003J를 말하는 것(`context/HANDOFF.md`, `context/PROJECT_STATUS.md`, `context/gates/P1_GATE.md`, 감사 보고, 소유자 지시의 원문)을 읽었다. 그 글들은 날짜가 있는 그때의 기록이다(2026-12-24의 gate 보고서와 그 리뷰: P1-003J는 IN_PROGRESS, 그때 PR 없음, gate 전 필수). 이 branch의 기록과 어긋나는 사실을 찾지 못했다. 이 branch는 그 세 파일을 고치지 않는다(main과 같다). gate 보고서의 "P1-003J | 없음 | …"의 줄처럼 그때의 상태를 적은 줄은 gate의 재판정 때 다시 쓰인다(그 보고서가 그렇게 적는다).

### 실행한 명령과 결과 (이 기록의 tree, macOS arm64)

| 명령 | 종료 상태와 결과 |
|---|---|
| `python3 context/evidence/OPS-009/registry_rules_check.py` | 0, `total flagged: 0`, 항목 280, task 66, 쓰인 예외 넷. 출력: [`registry_rules_check.txt`](registry_rules_check.txt)(표준 출력 그대로) |
| `python3 context/evidence/OPS-009/conservation_check.py` | 0, `flagged: 0`. 출력: [`conservation_check.txt`](conservation_check.txt) |
| `python3 context/evidence/OPS-009/adr_limits_check.py HEAD`(`c6fc1ee`)와 `… origin/main`(`14ac171`) | 둘 다 0. 앞의 것의 출력: [`adr_limits_check_head.txt`](adr_limits_check_head.txt). 다른 줄은 위 표가 전부다 |
| `mise exec -- make docs-check` | 0: `validate_bundle.py` PASS, `scripts/test_pr_audit.py` 66 tests OK |
| `git diff --check`(작업 tree, 그리고 `14ac171..HEAD`) | 0, 출력 없음 |
| `go build ./...`, `go vet ./internal/worker/... ./cmd/worker/...` | 조정 agent가 `c0d28af`에서 돌렸다고 알려 왔다(통과). 이 agent는 이 차례에 code를 바꾸지 않았고 다시 돌리지 않았다 |

`context/evidence/OPS-009/`의 둔 출력(`registry_rules_check.txt`, `adr_limits_check.txt`)은 그 task 때의 것이고 다시 내지 않았다.

## 소유자 결정 29의 1·2·3·4·9번의 구현 (`130f7c7` 뒤의 commit, 9차 리뷰 전)

2026-12-26. 소유자 결정 29(글 셋: [기록](../../audits/2026-12-26_OWNER_DECISION_29.md))가 결함 모델의 행 5, 행 12(Q-A, Q-B), 행 14와 scope 안의 빈 directory를 정했다. 이 절은 그것을 구현한 agent의 기록이고 **독립 검증이 아니다.** 결정이 code에서 무엇이 되었는지의 원본은 ADR-037 "결함 모델"의 "(2026-12-26 추가) 행 5·12·14와 scope 안의 빈 directory"이고, 사용자가 보는 글과 할 일은 RECOVERY의 "`config status`가 `NOT SYNCED`를 말한다"와 "scope directory에 `.aeos-kept/`가 생겼다"다.

| commit | 한 일 |
|---|---|
| `c269355`, `418014e` | 결정의 글 셋과 표를 `context/audits/`에 그대로. **`418014e`에는 그때 index에 올라 있던 test 파일 열하나도 함께 들어갔다**(`decision29_test.go`, `judge_test.go`, `matrix_test.go`, `place_test.go`, `placement_test.go`, `review3_sync_test.go`, `review3_test.go`, `review4_sync_test.go`, `review4_test.go`, `taken_test.go`, `ways_test.go`): message가 그것을 말하지 않는다. 고쳐 쓰지 않았다(amend 금지) |
| `ee7089b` | test, 고치기 전: 평범한 저장 다섯(`ordinary_test.go`), matrix의 판정(`pending`), 재현의 주입 경계를 `rename`으로 |
| `5b85ce8` | 구현: 1번 `placer.judged`의 `proven`, 마지막 보기 `still`, 3번 한 번의 교정(`give`), 4번 맞바꾸기 없는 길을 지우고 scope를 거절(`tree.probe`, `Syncer.refuses`, `refusedDir`, `Unsupported`), status와 명령의 글 |
| `7be6e5a` | Syncer 쪽(`4730701`: 결정 29의 5–8번의 기록)을 합쳤다. 이 뒤로 이 branch의 구현자는 하나다 |
| `804a791` | 저장 형식의 표에 거절된 scope의 칸(`TestStoredWhatAnEarlierBuildLeftInARefusedScopeIsLeft`), 명령이 장부와 journal을 보기 전에 거절을 말한다(그 칸이 고치기 전에 실패했다) |
| `fa17235` | ADR-037(날짜 있는 추가만), RECOVERY |
| `1f799e1` | 하지 못한 교정의 test(`correction_test.go`: mutation 둘이 걸리지 않아 더했다) |
| `cc3300f` | 되돌리기의 옮기기 앞의 저장의 test(`ordinary_test.go`: mutation 둘이 걸리지 않아 더했다), test 주석 둘이 ADR의 문단을 제 이름으로 부른다 |
| 이 기록의 commit | 이 절, 저장 형식의 표의 행 11, task 기록 |

### 결정의 항목마다: code, test, 고치기 전

| 항목 | 지금의 code | 붙드는 test | 고치기 전(`130f7c7`의 제품 code에 오늘의 test, `go test -overlay`) |
|---|---|---|---|
| 1번(조건부): 확인된 저장만 일반 변경, 그 밖은 게시도 삭제도 않고 보존 | "확인"의 증명은 하나다: 옮기기로 나온 객체가 **Worker가 그 경로에서 읽어 쥐고 있던 바로 그 객체**(identity가 같다)이고 실행이 살아 있다(`placer.judged`의 `proven`). 그 객체에 제자리로 쓴 내용은 그 경로의 저장이다. 다른 객체가 나왔거나 멈춘 뒤에 찾은 것은 제자리로 돌려 놓거나 `.aeos-kept`에 두고 경로를 `uncertain`으로 표시한다(`Doubt`): 게시하지 않고 지우지 않는다. 한 곳(`judged`)이고, 살아 있는 실행·되돌리기·시작 뒤의 복구가 같은 곳을 지난다 | `TestJudgeTable`(표, 이름 여섯 칸), `TestD29WhatSomebodyPutInStagingAfterTheExchangeIsNeverPublished`, `TestCodexH2aSaveRightBeforeTheMove`, `TestR3CodexH2aASaveRightBeforeTheMoveEndsInPlace`, `TestR4CodexH3ASaveRightBeforeTheExchangeOfARecovery`, `TestR4CodexH3ADeletionAfterASaveCameOutIsNotUndoneAfterAStart`, matrix의 I3 줄 | 실패: 왼쪽의 여섯과 `TestPlacementInterleavings` 43,130칸 가운데 2,820칸 |
| 1번의 다른 반(셋째 글 1·3): 평범한 저장은 평범하다 | 옮기기 바로 앞의 마지막 보기(`still`): 그 경로에 Worker가 읽은 것이 아닌 객체가 있으면 옮기지 않는다(`errOther`). 놓기는 `apply.changed_meanwhile`로 거절되고 저장은 제 경로에 표시 없이 남아 전처럼 게시되거나 충돌 규칙으로 간다. 표시는 마지막 보기와 rename 사이의 저장에만 남는다 | 아래 "평범한 저장" | 앞의 다섯은 통과(바뀐 것이 없다는 뜻이다: 아래). 되돌리기의 것(`TestD29ASaveBeforeAMoveOfAnUndoingIsOrdinary`)은 뒤에 더한 것이라 옛 code에 돌리지 않았다 |
| 2번(조건부): `.aeos-tmp`·`.aeos-kept`는 Worker의 것, 기록이 아는 객체만 지운다 | 지우는 곳 다섯이 모두 `.aeos-tmp` 안이고 `.aeos-kept`에서는 아무것도 지우지 않는다: `placer.unlinkHeld`(이름을 지키고 handle에서 identity와 내용을 본 뒤), `clean`의 기록된 제 directory의 `rmdir`, `tree.makeLevel`의 `unmake`, `tree.removeStaging`(빈 `.aeos-tmp`), `tree.probe`의 제 파일 셋. 기록이 모르는 것은 `.aeos-kept`로 옮겨 둔다. 목록은 ADR-037의 그 문단 | `TestD29ANameOfStagingThatHoldsAnotherObjectIsNotDeleted`, `TestD29TheQuestionToTheFileSystemLeavesNothing`, 앞선 회차의 `TestH9AStagedNameTakenBeforeIsNotTheWorkers` | `TestD29ANameOf…`는 고치기 전에도 통과한다(4회차의 handle 검사가 이미 그 규칙이다): 달라진 것은 맞바꾸기 없는 길의 이름으로 지우던 곳(`unlinkSeen`, `asideUnswapped`)이 없어진 것이다 |
| 3번(승인): 한 번의 교정 뒤에는 강제하지 않는다 | `give`는 맞바꾸기를 한 번 한다. 그 한 번에서 다른 것이 나오면 그것을 `.aeos-kept`에 두고 경로를 표시한다(`judged`의 `moveGive`). 그 한 번을 하지 못하면(그 순간 경로나 저장이 바뀌었다) 다시 하지 않고 한 번 더 **보기만** 한다: 사용자가 그 뒤에 한 것이 있으면 그것이 남고(표시 없음, 앞의 저장은 보관), 경로가 그대로면 표시한다. 따라가던 loop(`correctTries` 64)와 그것만 쓰던 것은 없다 | `TestH2SavesAroundTheExchangeAreFollowedOnce`(전의 `TestH2ThreeSavesAroundTheExchange`: 아래 옛 절들은 옛 이름으로 적혀 있다), `TestR3CodexH2bACorrectiveExchangeCutShort`, `TestR3CodexH2bACommandStoppedBeforeASaveWentBack`, `TestD29ACorrectionThatCannotBeMadeIsNotMadeAgain`, `TestJudgeTable`의 `give` 줄 | 실패: 앞의 셋과 `TestJudgeTable`. `TestD29ACorrectionThatCannot…`은 뒤에 더한 것이라 옛 code에 돌리지 않았다(mutation 셋에서 실패한다: 아래) |
| 4번(대안 (a)): 맞바꾸기 없는 file system의 scope는 거절 | 맞바꾸기 없는 길을 지웠다(아래 "제품 code의 줄"). `tree.probe`가 scope directory의 `.aeos-tmp`에서 제 파일로 맞바꾸기와 대신하지 않는 rename을 한 번씩 해 본다: 시작한 뒤 scope마다 한 번, 그 directory가 다른 것이 되면 다시. 안 되면 그 scope에서 아무것도 하지 않는다(장부를 올려 쓰는 것보다 앞이다). 답은 memory에만 있고 저장하지 않는다. status와 명령은 같은 함수로 직접 묻는다(`refusedDir`) | `TestD29AScopeWithoutAnExchangeIsRefused`, `TestD29ARefusedDirectoryIsAskedAgainWhenItIsAnotherOne`, `TestD29WhatAnEarlierRunLeftInARefusedScopeIsUntouched`, `TestD29ACommandChangesNothingInARefusedScope`, `TestD29ARefusedScopeWithNoRecordIsSaid`, `TestD29TheStatusDoesNotAskWhileAWorkerLooks`, `TestD29TheQuestionToTheFileSystemLeavesNothing`, `TestD29TheQuestionIsNotAskedThroughALink`, `TestD29AMoveThatMeetsNoExchangeIsNotMade`, `TestStoredWhatAnEarlierBuildLeftInARefusedScopeIsLeft`(28칸), `cmd/worker`의 `TestDescribeConfigSaysARefusedScope` | 새 API라 옛 code에서는 compile되지 않는다(돌리지 못했다). `804a791`의 칸은 그 commit의 고침 앞에서 실패했다(명령이 "Worker를 돌리라"고 답했다) |
| 9번(조건부): 방법 (i), 내용이 있는 사용자의 directory는 지워지지도 옮겨지지도 않는다 | code는 그대로다(`tree.removeLevel`: 이름에 대고 `unlinkat(AT_REMOVEDIR)`, 비어 있지 않으면 kernel이 거절한다). 조건을 표의 불변식으로 만들었다: `ways_test.go`의 `usersDirectoryStands`가 모든 경쟁 칸의 끝에서 본다 | `TestD29AUsersDirectoryWithContentIsNeverRemovedOrMoved`, `TestTheWayInvariants`의 모든 칸 | 통과(code가 바뀌지 않았다). mutation 둘(D27·D28)에서 실패한다 |

**거절이 test에서 만들어지는 방법.** 이 PC의 file system(APFS)은 맞바꾸기를 한다. 거절하는 file system은 test가 만든다: `probeFaults`(scope directory마다 물음의 답을 정하는 test의 seam)와, 옮기기가 `ENOTSUP`을 받는 fault. **맞바꾸기가 실제로 없는 file system(FAT·exFAT, SMB, NFS)과 Windows에서는 돌리지 않았다.**

### 평범한 저장 (셋째 글 1·3: 수동 `config resolve`가 필요해지지 않는다)

| 경우 | test | 결과(표시가 없어야 한다) |
|---|---|---|
| 그 파일을 놓는 적용이 없다. 제자리 쓰기와 rename 저장, 두 scope | `TestD29AnOrdinarySaveIsPublishedAndWaitsForNobody` | `personal/`: 게시되고 표시 없음. `shared/`: 게시되지 않고 그대로 있으며 표시 없음(전과 같다: `shared/`는 PC에서 게시하지 않는다) |
| 같은 revision의 다른 경로를 놓는 동안의 저장 | `TestD29ASaveBesideAnApplicationIsOrdinary` | 표시 없음, 게시된다 |
| 같은 경로, Worker가 마지막으로 보기 전(경계 `commit`·`place`·`exchange`) | `TestD29ASaveBeforeTheWorkersMoveMeetsTheRevisionAsEver` | 놓지 않는다: revision은 `apply.changed_meanwhile`, 저장은 제 경로에 표시 없이 남고 여느 충돌 규칙으로 간다. `851c537`과 같다 |
| 같은 경로, 실패한 적용을 되돌리는 중: Worker가 제 파일을 읽은 뒤 그것을 옮기기 전(그 옮기기의 기록에서). 파일이 있던 경로와 없던 경로 | `TestD29ASaveBeforeAMoveOfAnUndoingIsOrdinary` | 옮기지 않는다: 저장은 제 경로에 표시 없이 남고 보관되는 것이 없다 |
| 같은 경로, Worker의 옮기기가 판정된 뒤 | `TestD29ASaveAfterTheWorkersMoveIsOrdinary` | 표시 없음, 게시된다 |
| Worker가 꺼져 있던 동안의 저장, 그 경로를 다루는 journal이 없다 | `TestD29ASaveWhileTheWorkerWasDownIsOrdinary` | 표시 없음, 게시된다 |
| 제자리 쓰기가 옮기기 바로 앞(마지막 보기와 rename 사이를 포함) | `TestD29ASaveInPlaceRightBeforeTheMoveIsOrdinary` | Worker가 읽은 바로 그 객체에 쓴 것이라 확인된 저장이다: 제자리로 돌아가고 표시 없음 |
| **rename 저장이 마지막 보기와 rename 사이**(좁은 경쟁) | `TestCodexH2aSaveRightBeforeTheMove`, `TestR3CodexH2aASaveRightBeforeTheMoveEndsInPlace` | 저장이 제자리에 돌아가고 경로가 표시된다. 결정의 셋째 글 2가 수용한 것이다 |

`ordinary_test.go`의 처음 다섯(`TestD29AnOrdinarySaveIsPublishedAndWaitsForNobody`부터 `TestD29ASaveWhileTheWorkerWasDownIsOrdinary`까지)은 세 code에서 통과한다: 지금, `130f7c7`(overlay), `851c537`(`git archive`로 푼 tree에 그 test 파일만 더해). 곧 이 회차가 평범한 저장에 표시를 더하지 않았다. 표시가 남는 창의 폭은 ADR-037의 그 문단에 있다(마지막 보기의 `fstatat`와 rename 사이: descriptor의 `close`, 단계마다 `openat` 한 번, rename의 호출). 이 PC에서 잰 값은 마지막 보기의 처음부터 맞바꾸기가 돌아올 때까지(창보다 넓다: 위쪽 한계) 중앙값 178–180 µs, 99번째 백분위 271–285 µs, 가장 긴 것 1.8 ms와 5.2 ms다(arm64, macOS 26.5.2, APFS, 두 단계 깊이의 경로, 5,000번씩 두 번. scratch의 test를 overlay로 돌린 지역 측정이고 저장소의 test가 아니며 다른 장비의 값이 아니다).

### reviewer의 finding마다: 무엇이 닫는가 (닫혔다는 판정은 reviewer의 것이다)

| finding | 닫는 것 |
|---|---|
| Codex R4-H1 (staging에 남이 둔 객체가 사용자의 저장으로 게시된다) | 1번의 규칙: 증명되지 않은 객체는 게시되지 않는다. `TestD29WhatSomebodyPutInStagingAfterTheExchangeIsNeverPublished`, matrix의 I3 줄(staging에 행동이 있는 칸에서도 본다), `TestJudgeTable` |
| Codex R4-M3의 첫째 관찰 (놓는 순간의 rename 저장이 충돌이 된다) | 반응이 정해졌다(셋째 글 2: 좁은 경쟁에서의 보존과 표시는 수용). 창은 마지막 보기로 좁혔다: 그 앞의 저장은 표시 없이 여느 길로 간다(`TestD29ASaveBeforeTheWorkersMoveMeetsTheRevisionAsEver`). 남는 창과 잰 값은 위 |
| Codex R4-H8의 마지막 걸음 (이름으로 지우는 마지막 unlink) | 2번: 기록이 아는 객체의 이름에 대한 마지막 unlink는 승인되었고, handle에서 identity와 내용을 본 바로 뒤다(`unlinkHeld`). 맞바꾸기 없는 길의 이름으로 지우던 곳은 길과 함께 없어졌다. 지우는 곳 다섯의 목록은 ADR-037 |
| Codex R5-H5, R5-H6 (맞바꾸기 없는 길의 결함 둘) | 4번: 그 길이 없다. 그런 file system의 scope는 거절되고 그 안에서 아무것도 하지 않는다(`TestD29AScopeWithoutAnExchangeIsRefused` 등 위의 열하나) |
| 행 5의 경계 (64번을 넘는 저장) | 3번: 교정은 한 번이고 그 뒤는 보존과 표시다. loop가 없으므로 넘을 수가 없다(`TestH2SavesAroundTheExchangeAreFollowedOnce`, `TestD29ACorrectionThatCannotBeMadeIsNotMadeAgain`) |

### matrix (`TestPlacementInterleavings`)

오늘의 판정을 고치기 전의 제품 code(`130f7c7`, overlay)에 대면 43,130칸 가운데 2,820칸이 실패한다. 지금의 code(`cc3300f`)에서는 41,991칸 가운데 29,144칸을 세고 12,847칸은 한 일이 없는 칸이다(한 번의 실행, 151 s). 실패 0, 멈춘 칸 0. 칸의 수는 제품 code가 지나는 경계의 수를 따른다.

판정에 더한 것: 증명되지 않은 객체가 나온 칸의 표시(`decided29`: 표시가 있어야 한다), 지움의 옮기기가 "되지 않았다"고 적히기 전의 멈춤(`pending`: journal의 그 경로의 마지막 기록이 할 옮기기일 때만 `unmade`), staging에 행동이 있는 칸의 게시(I3: 사용자가 그 경로에 두지 않은 내용은 게시되지 않는다). `TestTheMatrixJudgesTheMarkOfARemovalInterruptedBothWays`의 "rename 저장, 멈춤" 칸은 이제 표시를 기대한다: 멈춤이 "옮기지 않았다"는 기록에 떨어지고, 오류 뒤에는 disk가 정한다.

### Mutation (`go test -overlay`로 하나씩. 괄호는 실패한 test나 칸의 수)

서른둘이다. 첫 실행은 서른(D1–D28과 D14b·D14c)을 그 규칙의 이름한 test 묶음에 댔다: 스물일곱이 잡히고 셋(D8, D9, D23: 하지 못한 교정의 갈래)이 잡히지 않았다. 그 셋을 위해 `TestD29ACorrectionThatCannotBeMadeIsNotMadeAgain`을 더했다(`1f799e1`). 그 뒤 되돌리기의 두 옮기기 앞의 마지막 보기를 빼는 둘(D29, D30)을 더 만들었는데 이름한 test도 matrix의 41,991칸도 잡지 못했다: `TestD29ASaveBeforeAMoveOfAnUndoingIsOrdinary`를 더했다(`cc3300f`). 지금은 서른둘이 다 잡힌다. `TestJudgeTable`만 잡던 셋(D2, D5, D6)은 matrix에도 대 보았다. mutation은 `5b85ce8`–`cc3300f`의 제품 code(그 사이에 제품 code는 `804a791`의 `openLocked`만 바뀌었고 mutation은 모두 그 뒤의 code에 댔다)에 `go test -overlay`로 하나씩 넣었고 저장소의 파일은 바꾸지 않았다. 묶음: 엔진의 것(D1–D10, D23–D26, D29, D30)은 `TestJudgeTable|TestD29|TestCodexH|TestR3Codex|TestR4CodexH3|TestH2Saves|TestTheMatrix|TestR5CodexM1|TestR6Codex|TestH[0-9]`, 거절의 것(D11–D22)은 `TestD29|TestStored|TestR7|TestR8`, directory의 것(D27, D28)은 `TestD29AUsersDirectory|TestTheWayInvariants|TestADirectory`.

| | 결정의 항목 | 바꾼 것 | 결과 |
|---|---|---|---|
| D1 | 1번 | 나온 것을 늘 확인된 저장으로 본다(`proven`이 늘 참) | 잡힘 (14): `TestR3CodexH2bACommandStoppedBeforeASaveWentBack`, `TestR4CodexH3ADeletionAfterASaveCameOutIsNotUndoneAfterAStart`, `TestD29WhatSomebodyPutInStagingAfterTheExchangeIsNeverPublished` 등 |
| D2 | 1번 | 멈춘 뒤에 찾은 것도 identity가 맞으면 확인된 저장으로 본다(`live`를 뺀다) | 잡힘 (1): `TestJudgeTable`. matrix: 41,991칸 가운데 84칸 실패 |
| D3 | 1번 | 살아 있는 실행에서는 어떤 객체가 나와도 확인된 저장으로 본다 | 잡힘 (13): `TestR3CodexH2bACommandStoppedBeforeASaveWentBack`, `TestR4CodexH3ADeletionAfterASaveCameOutIsNotUndoneAfterAStart`, `TestD29WhatSomebodyPutInStagingAfterTheExchangeIsNeverPublished` 등 |
| D4 | 3번 | 한 번의 교정에서 다른 것이 나온 때의 줄을 뺀다(전처럼 이어 간다) | 잡힘 (6): `TestR4CodexH3ASaveRightBeforeTheExchangeOfARecovery`, `TestH2SavesAroundTheExchangeAreFollowedOnce`, `TestR3CodexH2bACorrectiveExchangeCutShort` 등 |
| D5 | 3번 | 그때 보관만 하고 경로를 표시하지 않는다 | 잡힘 (1): `TestJudgeTable`. matrix: 41,991칸 가운데 242칸 실패 |
| D6 | 1번 | 증명되지 않은 것을 보관하면서 `doubt`를 세우지 않는다 | 잡힘 (1): `TestJudgeTable`. matrix: 41,991칸 가운데 15칸 실패 |
| D7 | 1번(평범한 저장) | 마지막 보기가 늘 통과한다(`still`) | 잡힘 (5): `TestTheMatrixJudgesTheMarkOfARemovalInterruptedBothWays`, `TestD29ASaveBeforeTheWorkersMoveMeetsTheRevisionAsEver` |
| D8 | 3번 | 하지 못한 교정 뒤에 늘 표시한다 | 잡힘 (2): `TestD29ACorrectionThatCannotBeMadeIsNotMadeAgain`. **처음에는 잡히지 않았다**: 그 test는 그 뒤에 더한 것이다 |
| D9 | 3번 | 하지 못한 교정 뒤에 결코 표시하지 않는다 | 잡힘 (2): `TestD29ACorrectionThatCannotBeMadeIsNotMadeAgain`. **처음에는 잡히지 않았다**: 그 test는 그 뒤에 더한 것이다 |
| D10 | 2번 | unlink 앞의 handle 검사(identity와 내용)를 뺀다 | 잡힘 (1): `TestD29ANameOfStagingThatHoldsAnotherObjectIsNotDeleted` |
| D23 | 3번 | 교정의 맞바꾸기 앞의 마지막 보기를 뺀다 | 잡힘 (2): `TestD29ACorrectionThatCannotBeMadeIsNotMadeAgain`. **처음에는 잡히지 않았다**: 그 test는 그 뒤에 더한 것이다 |
| D24 | 1번(평범한 저장) | 놓기의 맞바꾸기 앞의 마지막 보기를 뺀다 | 잡힘 (3): `TestD29ASaveBeforeTheWorkersMoveMeetsTheRevisionAsEver` |
| D25 | 1번(평범한 저장) | 지움의 꺼내기 앞의 마지막 보기를 뺀다 | 잡힘 (2): `TestTheMatrixJudgesTheMarkOfARemovalInterruptedBothWays` |
| D26 | 1번(평범한 저장) | 마지막 보기가 다른 객체를 본 것을 여느 실패로 다룬다(`apply.changed_meanwhile`가 아니다) | 잡힘 (3): `TestD29ASaveBeforeTheWorkersMoveMeetsTheRevisionAsEver` |
| D29 | 1번(평범한 저장) | 되돌리기의 맞바꾸기 앞의 마지막 보기를 뺀다 | 잡힘 (2): `TestD29ASaveBeforeAMoveOfAnUndoingIsOrdinary`. matrix: 실패 0(잡지 못한다). **처음에는 잡히지 않았다**: 그 test는 그 뒤에 더한 것이다 |
| D30 | 1번(평범한 저장) | 되돌리기의 꺼내기 앞의 마지막 보기를 뺀다 | 잡힘 (2): `TestD29ASaveBeforeAMoveOfAnUndoingIsOrdinary`. matrix: 실패 0(잡지 못한다). **처음에는 잡히지 않았다**: 그 test는 그 뒤에 더한 것이다 |
| D11 | 4번 | 거절된 scope를 따른다 | 잡힘 (33): `TestD29ARefusedDirectoryIsAskedAgainWhenItIsAnotherOne`, `TestD29ARefusedScopeWithNoRecordIsSaid`, `TestD29WhatAnEarlierRunLeftInARefusedScopeIsUntouched` 등 |
| D12 | 4번 | 거절을 기억하지 않는다(look마다 묻고 log에 적는다) | 잡힘 (3): `TestD29ARefusedDirectoryIsAskedAgainWhenItIsAnotherOne`, `TestD29WhatAnEarlierRunLeftInARefusedScopeIsUntouched`, `TestD29AScopeWithoutAnExchangeIsRefused` |
| D13 | 4번 | 거절이 look의 실패가 된다 | 잡힘 (33): `TestD29ARefusedScopeWithNoRecordIsSaid`, `TestD29ARefusedDirectoryIsAskedAgainWhenItIsAnotherOne`, `TestD29WhatAnEarlierRunLeftInARefusedScopeIsUntouched` 등 |
| D14 | 4번 | 명령이 거절하지 않는다 | 잡힘 (30): `TestD29ACommandChangesNothingInARefusedScope`, `TestStoredWhatAnEarlierBuildLeftInARefusedScopeIsLeft` |
| D14b | 4번 | 명령이 장부의 version을 본 뒤에야 거절한다 | 잡힘 (15): `TestStoredWhatAnEarlierBuildLeftInARefusedScopeIsLeft` |
| D14c | 4번 | 명령이 journal을 본 뒤에야 거절한다 | 잡힘 (29): `TestStoredWhatAnEarlierBuildLeftInARefusedScopeIsLeft` |
| D15 | 4번 | status가 잠금 없이 묻는다 | 잡힘 (1): `TestD29TheStatusDoesNotAskWhileAWorkerLooks` |
| D16 | 4번·2번 | 물음이 제 파일을 남긴다 | 잡힘 (71): `TestR7H1StalledLookInACopyWithTheMark`, `TestR7H1SameRootPersonalMovedAsideWhileAJournalWaits`, `TestD29ACommandChangesNothingInARefusedScope` 등 |
| D17 | 4번 | 물음이 link인 `.aeos-tmp`를 따라간다 | 잡힘 (1): `TestD29TheQuestionIsNotAskedThroughALink` |
| D18 | 4번 | status의 물음이 없는 scope directory를 만든다 | 잡힘 (1): `TestD29ARefusedScopeWithNoRecordIsSaid` |
| D19 | 4번 | directory가 바뀌어도 다시 묻지 않는다 | 잡힘 (1): `TestD29ARefusedDirectoryIsAskedAgainWhenItIsAnotherOne` |
| D20 | 4번 | 거절보다 먼저 장부를 올려 쓴다 | 잡힘 (15): `TestStoredWhatAnEarlierBuildLeftInARefusedScopeIsLeft` |
| D21 | 4번 | 거절이 남은 journal을 말하지 않는다 | 잡힘 (30): `TestD29WhatAnEarlierRunLeftInARefusedScopeIsUntouched`, `TestStoredWhatAnEarlierBuildLeftInARefusedScopeIsLeft` |
| D22 | 4번 | 거절이 남은 staging을 말하지 않는다 | 잡힘 (30): `TestD29WhatAnEarlierRunLeftInARefusedScopeIsUntouched`, `TestStoredWhatAnEarlierBuildLeftInARefusedScopeIsLeft` |
| D27 | 9번 | 비어 있지 않은 directory를 안의 것과 함께 지운다 | 잡힘 (10): `TestADirectoryThatStayedIsNotOfTheWorkersMaking`, `TestADirectoryPutThereInTheInstantOfItsRemovalStays`, `TestD29AUsersDirectoryWithContentIsNeverRemovedOrMoved` |
| D28 | 9번 | directory를 staging으로 옮긴 뒤 지운다 | 잡힘 (10): `TestADirectoryPutThereInTheInstantOfItsRemovalStays`, `TestADirectoryThatStayedIsNotOfTheWorkersMaking`, `TestD29AUsersDirectoryWithContentIsNeverRemovedOrMoved` |

### 제품 code의 줄

같은 잣대(package의 `_test.go`가 아닌 `.go` 전부, `wc -l`과 빈 줄·주석만인 줄을 뺀 것). `130f7c7`: 12,727줄, 8,855줄. 이 회차의 끝: 12,253줄, 8,377줄(−474줄, 주석과 빈 줄을 빼면 −478줄). `git diff --numstat 130f7c7..`의 제품 파일(package와 `cmd/worker`): 더한 줄 644, 지운 줄 1,099. 지운 것의 대부분이 맞바꾸기 없는 길이다: `placement.go` −783 +243(`placeHeld`, `backHeld`, `keepByLink`, `asideUnswapped`, `unlinkSeen`, 새 파일의 link·배타적 복사, `correctTries`의 loop), `dirfd_unix.go` −145 +110(`unheld`·`unswapped`가 가고 `probe`가 왔다), `dirfd_other.go` −60 +11, `rename_unixother.go` −16 +4, `apply.go` −38 +24. 는 것: `status.go` +136(`Unsupported`, `refusedDir`, `refusalIn`, `AskFileSystems`), `sync.go` +67 −30(`refuses`), `cmd/worker/main.go` +19 −1. test는 +2,427 −538줄이다(없어진 길의 test 일곱과 helper `noSwap`이 갔다).

### 저장되는 것

새 저장 형식은 없다(셋째 글 4: `unsupported.json` 같은 것을 두지 않는다). 거절은 Worker의 memory에만 있고 status와 명령은 그때마다 묻는다. journal의 `doubt`(version 4에 이미 있던 칸)의 뜻이 넓어졌다: 전에는 "멈춘 뒤 찾아 돌려 놓은 저장", 이제는 "나온 것이 Worker가 읽은 그 객체로 증명되지 않았다". 옛 build가 쓴 `doubt`는 그대로 읽힌다(둘 다 경로를 표시한다). 저장 형식의 표(아래 절)에 행 11을 더했다.

### 남는 것 (수용된 한계가 아닌 것은 그렇게 적는다)

- **수용된 것**(결정 29의 9번, 그 범위만): 빈 directory를 지우는 순간 그 이름이 다른 **빈** directory로 바뀌면 그것이 지워질 수 있다. 내용이 있는 directory는 아니다(불변식). Windows와 NAS에서의 그 동작은 검증하지 않았고 검증한 것으로 적지 않는다.
- **수용된 것**(셋째 글 2): 마지막 보기와 rename 사이의 rename 저장은 보존되고 경로가 표시된다(`config resolve`로 푼다).
- 정해지지 않은 채인 것(이 회차가 정하지 않았다): 행 13의 확인, 행 15의 root gate, 행 22의 큰 revision(두 Mac의 측정), 쓰기가 실패한 길의 두 줄(권한 실패, 적용 때마다 그 파일을 쓰는 프로그램의 `apply.changed_meanwhile`), 저장 형식의 표 "찾은 것" 2(거절하는 journal 옆의 version 2 장부가 version 3으로 써진다: 그대로다. 거절된 **scope**에서는 장부도 쓰지 않는다: 행 11).
- 거절은 Control Plane에 보고되지 않는다(그 PC의 status와 log에만 있다). 보고하려면 계약에 칸이 필요하다: 만들지 않았다.
- status와 명령의 물음은 `.aeos-tmp`에 제 파일 셋을 만들었다 지운다(state directory의 잠금 아래). 잠금을 얻지 못하면 묻지 않고 그렇게 말한다. 묻다 죽으면 그 파일이 남고 Worker는 그것을 모르는 항목으로 보관한다.
- scope directory 안에 다른 volume을 mount한 곳은 scope의 거절이 아니라 그 revision의 실패다(`TestD29AMoveThatMeetsNoExchangeIsNotMade`: 옮기지 않고 되돌린다).
- 물음이 맞바꾸기 없음이 아닌 다른 오류로 끝나면 거절이 아니다: look은 그 오류로 실패하고, 명령은 제 길로 가서 제 오류를 낸다.
- 맞바꾸기를 Worker가 모르는 OS의 build에서는 모든 scope가 거절된다: Windows(`dirfd_other.go`의 `probe`가 늘 맞바꾸기 없음을 답한다)와 macOS·Linux가 아닌 unix(`rename_unixother.go`: FreeBSD 등). 그 build에서 package의 test는 돌리지 않았고(CI에 그 job이 없다) build tag가 없는 test 파일은 거기서 실패할 것이다: `go vet`만 했다. Windows를 지원 대상으로 만드는 일은 이 task의 것이 아니다(backlog).
- 교정의 한 번에도 마지막 보기와 rename 사이의 창이 있다: 거기 든 저장은 나와서 보관되고 경로가 표시된다(`judged`의 `moveGive`).

### 실행한 명령과 결과 (macOS arm64, 구현한 agent의 실행: 독립 검증이 아니다)

| 명령 | 결과 |
|---|---|
| 오늘의 test를 고치기 전의 제품 code에 (`go test -overlay`, `130f7c7`의 제품 파일. 새 API를 쓰는 `refuse_test.go`는 뺐다) | FAIL: top-level 열하나(위 표의 "고치기 전"), matrix 43,130칸 가운데 2,820칸 |
| 평범한 저장의 test 다섯을 `130f7c7`(overlay)과 `851c537`(`git archive`로 푼 tree)에 | 둘 다 ok |
| `gofmt -l internal cmd`, `go vet ./internal/worker/... ./cmd/worker/...` (darwin, linux, windows, freebsd), `go build ./...` (`cc3300f`) | 출력 없음, 넷 다 exit 0, build exit 0 |
| `go test -count=1 -timeout 60m ./internal/worker/... ./cmd/worker/...` (`cc3300f`) | ok: `internal/worker` 189.1 s, `internal/worker/configsync` 571.4 s, `cmd/worker` 1.0 s |
| `go test -count=1 -v -run 'TestPlacementInterleavings\|TestTheMatrix' ./internal/worker/configsync/` (`cc3300f`) | ok 151.2 s: 29,144칸을 세고 12,847칸은 한 일이 없는 칸, 실패 0 |
| mutation 서른둘 (`-overlay`, 위 표) | 서른둘 잡힘(다섯은 그것을 위해 더한 test 둘로) |
| 마지막 보기부터 맞바꾸기까지의 시간 (scratch의 test, overlay, 5,000번씩 두 번) | 중앙값 178–180 µs, 99번째 백분위 271–285 µs, 가장 긴 것 1.8 ms·5.2 ms(지역 측정) |
| `git diff --check`, 사적인 것의 검사(`130f7c7` 뒤에 더한 줄과 commit message), `python3 scripts/validate_bundle.py` | 출력 없음(exit 0), 걸린 것 없음, `PASS: 30 policies / 30 trace rows / 30 acceptance cases, all specs present; 8 phases; …`(그 줄의 앞부분. 기록을 고친 tree에서) |

돌리지 않은 것(이 PC에서): `-race`, `make check`, `make test-integration`, Linux에서의 실행(CI가 돈다), Windows·FreeBSD에서의 실행(vet만), 맞바꾸기가 실제로 없는 file system(FAT·exFAT, SMB, NFS)과 NAS, 전원을 끊는 내구성, 두 Mac의 측정. 총괄 agent가 `804a791`을 둘째 Mac(macOS arm64, 다른 일이 함께 돌던 중)에서 돌렸다고 알려 왔다: vet exit 0, unit ok(`internal/worker` 176.9 s, `configsync` 419.5 s, `cmd/worker` 0.7 s), `configsync`의 `-race` ok 675.1 s(data race 없음). 그쪽의 실행이고 이 agent가 본 출력이 아니다. `804a791` 뒤에 바뀐 것은 test 파일 넷(`correction_test.go`, `ordinary_test.go`, 주석 둘)과 문서다.

## `9a1f65f` 사전 검증의 수정: 한 단계의 기록 규약 (10회차 리뷰 전)

2026-12-26. 총괄 agent가 `9a1f65f`를 정식 리뷰 전에 미리 점검했다(네 관점의 점검과, finding마다 그것을 반박하려 한 둘째 agent의 재확인. 정식 리뷰가 아니고, 이 절도 판정이 아니다). directory 기록의 규약에서 결함이 확인되었다: B-1–B-4, FR-1–FR-5, PRE-1–PRE-12, PRE-COMPAT-1–4. 이 절은 구현자의 기록이고 독립 검증이 아니다. 먼저 Syncer 쪽을 합쳤다(`8c15c41`: `862c851`). 이 회차부터 이 branch의 구현자는 하나이고, Syncer 쪽의 파일(RECOVERY)도 여기서 고쳤다.

이 장치가 점 규칙으로 실패한 것이 네 번째라(R5-M2 → R7-M1 → R8-H1·H2 → 이번) 점을 고치지 않았다(소유자의 지시 v1.1 §5). code 전에 한 단계의 기록 규약을 상태 기계로 적었고(`0e04c00`: ADR-037 "한 단계의 기록 규약" — 기록의 다섯 상태, 전이, 내리는 순서 D1–D6, 복구가 (log × disk)의 모든 쌍에서 결론짓는 것의 표, Worker 혼자의 멈춤이 닿는 쌍), 그 표를 test로 썼고(`0cdbf7b`, 고치기 전에 실패), 그 다음에 code를 썼다.

| commit | 한 일 |
|---|---|
| `8c15c41` | Syncer 쪽(`862c851`)을 합쳤다 |
| `0e04c00` | ADR-037 "한 단계의 기록 규약"(code 전) |
| `0cdbf7b` | 규약의 test, 고치기 전: 묶음 × 모든 경계 × 죽음·오류·기계의 멈춤(`protocol_test.go`), 보고된 경우를 그것이 보고된 입구로(`protocol_cases_test.go`) |
| `b0e54ee` | 규약의 구현: 기록의 상태(`making`·`made`·`removing`·`removed`·`not`), 판정 `placer.level`, 의도의 결론 `placer.settle`, 지운 단계 밑의 옮기기 `placer.goneFor`, 이름에 대고 지우는 `tree.removeLevel`, 끝난 적용·명령의 journal에서 다시 증명하는 `placer.again`, 기다리는 경로의 기록 하나 `placer.told`, 놓지 못한 파일을 위해 만든 directory를 되돌리기가 치움. 쌍의 표 test(`level_test.go`), 내리는 순서의 test(`protocol_order_test.go`), 사전 검증이 없다고 한 칸들(`ways_test.go`) |
| `45948a0` | matrix의 판정이 멈춘 칸의 표시를 말한다(PRE-7) |
| 이 기록의 commit | ADR-037, RECOVERY, 이 절, task 기록 |

### finding마다: 닫은 곳, test, 고치기 전의 실패

"고치기 전"은 `0cdbf7b`의 제품 code다(= `9a1f65f`의 엔진에 Syncer 쪽을 합친 것). 새 test를 그 code에 `go test -overlay`로 대어 돌렸다(작업 tree는 건드리지 않았다).

| finding | 닫은 곳 (`b0e54ee`, 달리 적지 않으면) | test | 고치기 전 |
|---|---|---|---|
| **A.** B-1 (high), FR-1, PRE-1 (high), PRE-COMPAT-1: directory를 비우고 다시 채우는 revision에서 Worker 자신의 지움과 다시 만듦 사이의 멈춤이나 기록 실패 하나 뒤, 아무도 건드리지 않았는데 scope가 끝없이 기다린다 | 만들기와 지우기는 의도를 먼저 내리고 결과를 뒤에 쓴다. 결과가 없는 의도는 그 자리의 directory로 결론짓는다(`settle`). Worker 혼자의 멈춤이 닿는 쌍은 모두 결론이 있고 기다리지 않는다(ADR의 표) | `TestTheDirectoryProtocolEndsByItself`(2,634칸), `TestTheDirectoryProtocolEndsAfterASecondStop`(2,722칸), `TestTheSyncerDoesNotWaitAfterItsOwnInterruptionInADirectoryMadeAgain`(Syncer를 지나: 죽음·기록 실패·내리기 실패 × d의 기록 넷), `TestWhatTheJournalAndTheDiskSayOfALevel` | 실패: 152칸 "journal이 남는다", 212칸 "빈 directory가 남는다". Syncer의 test는 죽음/2, 기록 실패/2, 내리기 실패/1 |
| B-4, PRE-2: 다시 만든 directory의 `Made` 기록이 그 안으로 파일을 옮기기 전에 disk에 없다(한계 17과 `makeWay`의 주석은 있다고 했다) | `made`는 쓸 때 내린다(D2). `making`은 이름을 주기 전에 내린다(D1) | `TestWhatIsOnTheDiskBeforeEachActOfTheProtocol`(파일을 옮기는 순간마다 그 길의 모든 단계의 마지막 기록이 disk에 있다), 위 표의 "기계가 멈춤" 칸 | 그 test는 새 경계 `rmdir`와 `state`를 써서 옛 code에서 build되지 않는다. mutation P1·P2·P18이 실패시킨다(아래) |
| PRE-COMPAT-4: 실패의 표 두 줄과 한계 17 (가)가 code와 다르다 | `0e04c00`: 그 두 줄과 한계 17에 날짜 붙은 고침 | — | — |
| **B.** B-3, FR-2: "지웠다"를 지우기 전에 쓰고, 지우지 않았을 때도 그 단계의 마지막 말로 남는다: 되돌리기가 사용자가 옮겨 간 자리에 directory를 만들거나 남의 directory 안으로 되돌린다(기다림도 표시도 없이) | 지우기 전의 기록은 의도(`removing`)다. 지우지 않았으면 `not`을 내린다. 한 step이 아는 directory는 Worker가 **그 directory에** 한 일로만 바뀐다(`knows`) | `TestARemovalTheWorkerDidNotMakeIsNotBelieved`(옮겨 감, 다른 directory, 그 경로에 파일이 있는 다른 directory × 의도 전·의도와 지움 사이: 기다리고, 돌려주면 끝난다) | 실패: 여섯 모두 |
| FR-5: 그대로 있던 directory를 Worker가 만든 것으로 적는다 | 하지 못한 지움은 `not`이다: 사실을 더하지 않는다. Worker가 만든 것만 지우는 호출은 그 단계의 마지막 사실이 `made` 그 directory일 때만이다(`madeHere`) | `TestADirectoryThatStayedIsNotOfTheWorkersMaking` | 실패: 두 순간 모두 |
| **C.** B-2, FR-4: `removeLevel`이 그 단계의 이름을 staging으로 가져간다: 파일이 든 사용자의 directory가 scope 밖으로 나가고, 되돌릴 수 없으면 표시 없이 보관되며, 멈춘 뒤 그 경로가 더 옛 내용을 받는다 | 방법 (i): 증명한 윗 handle에서 그 이름에 `unlinkat(AT_REMOVEDIR)`. 사용자의 것은 제 이름을 떠나지 않는다. 두 방법의 견줌과 남는 것은 ADR-037(남는 것은 소유자에게 묻는 것으로 적었다) | `TestAFileSavedIntoADirectoryAboutToBeRemovedStaysAtItsName`(그 뒤의 모든 경계에서 죽음), `TestAFilePutIntoADirectoryAboutToBeRemovedIsNotTakenOutOfTheScope`(그 이름을 계속 만드는 프로그램, 20번) | 실패: 둘 다(첫째는 새 경계에 닿지 못해, 둘째는 파일이 없어져) |
| **D.** PRE-COMPAT-2, PRE-3: 명령의 journal(`kind` "put")에 `unproven`으로 남은 경로는 directory가 돌아와도 다시 증명되지 않는다 | `recover`의 끝난 적용 갈래가 기다리던 경로를 다시 증명한다(`placer.again`) | `TestAPathLeftWaitingByACommandEndsWhenItsWayIsBack`(실제 `desk.resolve`를 지나), `TestACommandsJournalEndsByItself`(두 묶음 × 모든 경계 × 셋) | 실패: 두 변경 모두 |
| **E.** PRE-4: 단계가 link나 파일로 바뀐 칸이 없다(mutation L3) | — (code는 옳았다) | `TestTheWayInvariants`에 바뀌는 방법 셋을 더했다(180칸 → 360칸) | 통과(고정하는 test다). L3가 72칸을 실패시킨다 |
| PRE-5: 사용자의 저장이 걸린 칸이 없다(L11) | — | `TestASaveToGoBackWaitsForItsWay`(24칸) | 통과. L11이 6칸을 실패시킨다 |
| PRE-6: R8-M1이 지움의 기록에만 고정되어 있다(H) | — | `TestARecordOfADirectoryThatFailsStopsTheBatch`(directory의 기록 여덟이 차례로 실패: 그 뒤에 만들기·지우기·옮기기가 없다) | H가 실패시킨다 |
| PRE-7: matrix의 판정이 멈춘 4,834칸에서 뒤집은 표시를 받아들인다(R5-M5 이어서) | `45948a0`: 아래 "matrix" | matrix가 칸마다 제 판정을 본다(표시를 뒤집은 같은 결과를 거절해야 한다) | 고치기 전의 판정은 그 확인에서 41,990칸 가운데 5,194칸이 실패한다 |
| PRE-8: 사용자의 빈 directory(L13) | — | `TestAnEmptyDirectoryOfTheUsersStaysAfterTheUndoing` | L13이 실패시킨다 |
| PRE-9: `judged`의 증명 방향(L7), 되돌린 뒤 이름으로 읽기(L18), W1의 줄이 단위 test 하나에만 있다 | — | `TestTheUndoingOfARemovalThatEmptiedItsDirectories`(Worker가 지운 directory 뒤의 되돌리기를 사용자가 보는 결과로), 표의 link 칸 | L6 19칸, L18 3칸. L7은 아래 |
| PRE-10: 내리지 않은 기록을 잃는 test가 없다(E2, E3, G4, N3) | — | 기계가 멈추는 칸(log를 마지막으로 내린 길이로 자른다), `TestWhatIsOnTheDiskBeforeEachActOfTheProtocol`, `TestAPathThatWaitsSaysSoOnTheDiskBeforeAnythingElse`, `TestTheNameOfAKeepingIsOnTheDiskBeforeTheKeeping` | 아래 mutation의 표 |
| PRE-11: 효과가 작거나 보이지 않은 mutation | 대상이 없어진 것(G6, L17의 옮기기)과 아래 표의 E8·L12·L14·L17 | — | — |
| PRE-12: `TestTheWayInvariants`가 보지 않는 것 | 위 PRE-4·5·9와 묶음의 표. 적용으로 적힌 칸에서 revision의 파일이 있는지를 더 본다 | — | — |
| **F.** FR-3: 기다리는 동안 복구마다 한 줄을 더 쓰고 내린다 | `placer.unproven`은 journal의 그 경로의 마지막 기록이 지금의 step과 같으면 쓰지 않는다(`told`) | `TestAPathThatWaitsAddsNothingToTheLogAtEachStart`(다섯 번의 시작에 log의 크기가 같다) | 실패 |
| PRE-COMPAT-3: 변경 없는 "put" journal이 다른 directory를 막는다 | 고치지 않았다. 까닭은 ADR-037 "구현하며 더 정한 것"(ㄷ): 그 journal이 빚진 일은 그것을 쓴 directory 안에서만 할 수 있고, journal을 directory에 묶는 규칙(R6-H1)을 한 경우에 풀지 않았다. RECOVERY에 그 경우를 적었다 | — | — |

### Mutation (이 절의 마지막 code에 하나씩, `go test -overlay`로. 괄호는 실패한 test나 칸의 수)

돌린 test: 표·규약·재현·순서의 test와 R7·R8의 이름한 test(matrix는 뺐다. D1·D2만 matrix에 대었다). 사전 검증이 "잡히지 않는다"고 한 것이 수용 목록이다.

| | mutation | 잡는가 |
|---|---|---|
| L3 (PRE-4) | link나 파일로 바뀐 단계를 증명 실패로 보지 않는다 | 잡는다(72): `TestTheWayInvariants`, `TestASaveToGoBackWaitsForItsWay` |
| L11 (PRE-5) | `give`가 경로를 이름으로 본다 | 잡는다(6): `TestASaveToGoBackWaitsForItsWay` |
| H (PRE-6) | directory의 기록이 실패한 뒤 `makeWay`가 이어 간다 | 잡는다(8): `TestARecordOfADirectoryThatFailsStopsTheBatch`, 묶음의 표 |
| L13 (PRE-8) | `clearWay`가 Worker가 만들지 않은 빈 directory를 지운다 | 잡는다(6): `TestADirectoryThatStayedIsNotOfTheWorkersMaking`, `TestAnEmptyDirectoryOfTheUsersStaysAfterTheUndoing` |
| L6 (PRE-9) | `judged`가 늘 적용의 방향으로 증명한다 | 잡는다(19): `TestTheUndoingOfARemovalThatEmptiedItsDirectories` |
| L7 (PRE-9) | `judged`가 늘 되돌리기의 방향으로 증명한다 | **잡지 못한다. 같은 동작으로 본다**(구현자의 판단): 방향이 뜻을 갖는 것은 step이 없어졌다고 아는 단계에 무엇이 있을 때뿐인데, 살아 있는 적용의 옮기기는 그 단계를 증명하고 지났으므로 그 단계는 없어진 것이 아니고, 멈춘 뒤의 것은 `goneFor`가 먼저 답한다(그것을 뺀 P7은 잡힌다) |
| L18 (PRE-9) | 되돌리는 옮기기 뒤 그 경로를 이름으로 읽는다 | 잡는다(3): `TestTheWayInvariants`의 link 칸 |
| E2 (PRE-10) | 기다린다는 기록을 내리지 않는다 | **잡지 못한다. 같은 동작으로 본다**: 그 기록 뒤에 하는 모든 일(옮기기, directory의 의도, 표시를 쓰기 전)이 제 기록을 먼저 내리고, log는 파일 하나라 그때 함께 내려간다. `TestAPathThatWaitsSaysSoOnTheDiskBeforeAnythingElse`는 그 뒤의 경계에서 그 기록이 disk에 있음을 보고, 이 mutation에서도 통과한다. "durable하게 적는다"(W4)는 그 호출 하나가 아니라 순서 전체가 지킨다 |
| E3 (PRE-10) | 기다린다는 기록을 쓰지 않는다 | 잡는다(3): `TestAPathLeftWaitingByACommandEndsWhenItsWayIsBack` |
| G4 (PRE-10) | 지움의 의도를 내리지 않는다 | 잡는다(36): `TestWhatIsOnTheDiskBeforeEachActOfTheProtocol`, 묶음의 표의 기계가 멈추는 칸 |
| N3 (PRE-10) | 보관의 기록 뒤에 내리지 않는다 | 잡는다(1): `TestTheNameOfAKeepingIsOnTheDiskBeforeTheKeeping`(이 mutation이 드러낸 빈 곳에 더한 test) |
| E8 (PRE-11) | `retire`가 `unproven`을 보지 않는다 | 잡지 못한다(사전 검증도 효과를 보이지 못했다) |
| L12 (PRE-11) | 치울 때 journal이 아는 directory를 따로 보지 않는다 | 잡지 못한다: 이름을 얻지 못한 Worker의 빈 directory가 지워지는 대신 보관된다. 묶음의 표는 보관된 것을 세지 않는다 |
| L14 (PRE-11) | `unmade`가 증명 실패에 기다린다 | 잡는다(2): `TestAJournalOfTheBuildBeforeTheStatesDoesNotWaitUnderADirectoryItRemoved` |
| L17 (PRE-11) | 지우기 전에 비었는지 보지 않는다 | 잡지 못한다. 결과는 같다: 빈 것이 아니면 지우는 호출이 실패하고 `not`이 적힌다. 그 확인이 아끼는 것은 기록 둘이다 |

8회차의 열여덟(`59d39c7`의 표)을 지금의 code에 다시 넣었다. M12는 그때 code를 지워 대상이 없다.

| | mutation | 잡는가 |
|---|---|---|
| M1b | 가장 깊은 단계만 판정한다 | 잡는다(19) |
| M2 | 반응이 기다리지 않는다 | 잡는다(263) |
| M3 | `untake`가 증명하지 못한 옮기기를 "되돌렸다"로 읽는다 | 잡는다(11) |
| M4 | Worker가 지운 것을 없어졌다고 알지 않는다 | 잡는다(45) |
| M5 | 증명하지 못한 길을 "안전하지 않은 객체"로 읽는다 | 잡는다(81) |
| M6 | 지우는 호출 바로 전에 그 이름을 다시 보지 않는다(8회차의 "staging으로 옮겨 온 것을 보지 않는다"의 지금 꼴) | 잡는다(2) |
| M7 | `clearWay`가 log의 오류를 삼킨다 | 잡는다(2) |
| M8 | `unfinished`가 `unproven`을 보지 않는다 | 잡는다(1) |
| M9 | 지움 뒤의 치우기가 증명하지 못한 단계를 지나친다 | 잡는다(7) |
| M10 | `makeLevel`이 그 이름에 있는 것을 대신한다 | 잡는다(2) |
| M11 | `seen`이 기다리던 경로를 풀지 않는다 | 잡는다(278) |
| M13 | `unplace`가 경로를 이름으로 읽는다 | 잡는다(32) |
| M14 | `prepare`가 이름으로 붙든다 | 잡지 못한다. 8회차와 같다(같은 동작으로 본다) |
| M15 | 없는 단계를 언제나 Worker가 지운 것으로 본다 | 잡는다(27) |
| M16 | 되돌리기가 아무 directory나 받는다 | 잡는다(25) |
| M17 | 지움을 하기 전에 적지 않는다 | 잡는다(54). 첫 실행에서는 test 하나(`TestAFilePutIntoADirectoryAboutToBeRemovedIsNotTakenOutOfTheScope`)가 실패하지 않고 멈춰 있었다: 지움의 첫 기록이 지움 뒤에 오면 기다리던 goroutine이 시작되지 않았다. 그 test를 실패하게 고쳤다 |
| M18 | `uncertainties`가 기다리는 경로를 빼놓는다 | 잡는다(278) |

규약의 것(이 회차에 든 code).

| | mutation | 잡는가 |
|---|---|---|
| P1 | `made`를 내리지 않는다 | 잡는다(7) |
| P2 | `making`을 내리지 않는다 | 잡는다(22) |
| P3 | 복구가 결론지은 `made`를 내리지 않는다 | 잡는다(1): 쌍의 표 |
| P4 | 결과 없는 `removing`을 그 directory가 있어도 "지웠다"로 읽는다 | 잡는다(5) |
| P5 | 복구가 결론지은 "지우지 않았다"를 내리지 않는다 | 잡는다(1): 쌍의 표 |
| P5b | 하지 못한 지움의 `not`을 내리지 않는다 | 잡는다(3): 순서의 test에 더한 칸(지우는 순간에 파일이 들어온 directory를 지나는 옮기기). 처음에는 잡히지 않았다 |
| P6 | 다른 directory의 `removed`도 그 step에게 "없어졌다"가 된다 | 잡는다(1): 쌍의 표 |
| P7 | 멈춘 뒤 지운 단계 밑의 적힌 옮기기를 log로 결론짓지 않는다 | 잡는다(3): `TestAJournalOfTheBuildBeforeTheStatesDoesNotWaitUnderADirectoryItRemoved`. 처음에는 잡히지 않았다: 이 규약대로 쓴 journal에서는 그 상태가 생기지 않고, 그 전 build의 journal에서만 생긴다. 그 journal을 만드는 test를 더했다 |
| P8 | 그 적용의 것이 없는 경로에서 Worker가 만든 directory를 치우지 않는다 | 잡는다(7) |
| P10 | 기다리는 경로가 시작마다 기록을 쓴다 | 잡는다(1) |
| P11 | 끝난 적용의 갈래가 다시 증명하지 않는다 | 잡는다(3) |
| P12 | `clearWay`가 없는 단계에서 멈춘다 | 잡는다(3) |
| P13 | 지우지 못해도 `removed`를 쓴다 | 잡는다(9) |
| P14 | 치울 때 journal이 말한 아무 directory나 Worker의 것으로 본다 | 잡지 못한다: 다른 프로그램이 scope의 directory를 staging 안으로 옮겨야 닿는다(행 12). 차이는 빈 directory 하나가 보관되는 대신 지워지는 것이다 |
| P15 | 결과 없는 `making`을 그 directory가 없어도 "만들었다"로 읽는다 | 잡는다(23) |
| P16 | 판정이 의도를 결론짓지 않는다 | 잡는다(26) |
| P17 | 의도 전에 그 이름을 보지 않는다 | 잡지 못한다. 결과는 같다: 의도 뒤의 확인이 같은 것을 본다. 앞의 확인이 아끼는 것은 기록 둘이다 |
| P18 | `made`를 이름을 주기 전에 쓴다(8회차가 스스로 찾은 결함의 꼴) | 잡는다(39) |
| P19 | 실패한 지움 뒤에 그 이름을 다시 보지 않는다 | 잡는다(2) |
| D1 | 엔진이 멈춘 뒤 찾은 저장을 표시하지 않는다 | matrix가 잡는다: 340칸(사전 검증이 "표시를 빼도 통과한다"고 센 바로 그 수) |
| D2 | 엔진이 멈추지 않고 찾은 저장도 표시한다 | matrix가 잡는다: 2,819칸 |

합쳐 쉰셋 가운데 마흔다섯이 잡힌다. 잡히지 않는 여덟(L7, E2, E8, L12, L17, M14, P14, P17) 가운데 수용 목록의 것은 L7과 E2 둘이고, 둘 다 위에 적은 까닭으로 같은 동작으로 본다: 그 판단은 구현자의 것이고 reviewer가 보아야 한다.

### matrix (`TestPlacementInterleavings`)

fault 경계 `rmdir`와 directory마다 는 기록(`note`)으로 칸은 38,084에서 41,990이 되었다. `45948a0`에서 29,560칸을 세고 12,430칸은 한 일이 없는 칸이다(한 번의 실행). 실패 0, 멈춘 칸 0.

판정(PRE-7). 전에는 멈춘 칸에서 "옮기기가 사용자의 행동 뒤에 왔다"(`displaced`)나 "행동이 옮기기 뒤에 왔다"(`unread`)면 표시가 있든 없든 받아들였고, 뒤의 것은 되돌리기의 옮기기 뒤에 꺼지지 않았다. 이제 staging에 한 일이 없는 칸에서는 판정이 표시를 **말한다**: 표시가 있어야 하는 것은 셋뿐이다 — 놓은 직후 Worker가 읽기 전에 사용자가 그 경로를 바꿨다(결정 28), 사용자의 것을 그 경로에서 꺼낸 옮기기가 journal에 판정되지 않은 채 실행이 멈췄다(`doubt`: 다음 시작이 그 저장을 찾아 되돌려 놓고 표시한다, J3), 지움의 옮기기가 적히고 되지 않았는데 disk가 그것을 말하지 못한다(`unmade`). 그 밖의 표시는 틀린 것이고, 있어야 할 표시가 없는 것도 틀린 것이다. `doubt`는 재서 세웠다: 멈춘 칸 13,397개에서(경계 `rmdir`를 옮기기 전의 tree에서 쟀다: 그 뒤의 칸 수는 조금 다르다) 엔진의 표시가 이 셋과 한 칸도 어긋나지 않았다. `doubt`의 줄은 지금의 code가 하는 것을 고정한다: 같은 저장을 멈춤 없이 찾으면 보통 변경이라는 것이 옳은가는 소유자에게 물은 Q-A이고, 주석이 그렇게 말한다.

matrix는 이제 제 판정을 칸마다 본다: staging에 한 일이 없는 모든 칸에서, 받아들인 결과의 표시만 뒤집어 다시 물어 거절하는지. 그 확인을 고치기 전의 판정에 넣으면 41,990칸 가운데 5,194칸이 실패한다("the oracle accepts this outcome with the mark of the path inverted"). 고친 판정에서는 0이다. staging에 행동이 있는 칸의 표시는 여전히 두 줄(결정 28이 정한 것)만 본다: 그 밖은 행 12의 답을 기다린다.

### 제품 code의 줄

같은 잣대(package의 `_test.go`가 아닌 `.go` 전부, `wc -l`과 빈 줄·주석만인 줄을 뺀 것). `9a1f65f`: 12,338줄, 8,617줄. Syncer 쪽을 합친 `0cdbf7b`: 12,384줄, 8,629줄. `45948a0`: 12,727줄, 8,855줄. **줄었다는 잣대는 이번에도 채우지 못했다**(+343줄, 주석과 빈 줄을 빼면 +226줄). 는 곳: `owndirs.go` 325 → 554줄(기록의 상태, 한 step이 아는 것, 의도의 결론, 판정의 표, 그리고 그것을 적은 주석), `placement.go` 2,780 → 2,840줄, `dirfd_unix.go` 711 → 731줄, `dirfd_other.go` 384 → 409줄, `sync.go` 2,921 → 2,931줄. 준 것: staging을 거치는 지우기와 `lastAt`(ADR-037 "지운 것"). test는 `0cdbf7b` 뒤 +1,111줄 −98줄이다.

### 사용자가 보는 것이 달라지는 점

ADR-037 "한 단계의 기록 규약"의 끝 두 문단이 원본이다. 줄이면: (1) Worker 혼자의 멈춤(죽음, 기록 실패, 기계의 멈춤)은 scope를 기다리게 하지 않는다. (2) 놓지 못한 파일을 위해 만든 빈 directory가 되돌린 뒤 남지 않는다. (3) Worker가 빈 directory를 지우는 바로 그 순간 남이 그것을 옮겨 가면 그 경로는 그 directory를 기다린다(전에는 지운 것으로 보았다). (4) 파일이 든 사용자의 directory가 제 이름을 떠나는 일이 없다. (5) 기다리는 경로는 log에 줄 하나다. (6) `config resolve`의 journal에서 기다리던 경로도 directory가 돌아오면 끝난다. (7) 비용: 만든 directory마다 log를 두 번, 지운 directory마다 한 번 더 내린다.

### 남는 것 (수용된 한계가 아니다)

- **소유자에게 물을 것**: 빈 directory를 지우는 순간 그 이름이 다른 **빈** directory로 바뀌면 그것이 지워진다(이어진 두 호출 사이). 행 12·Q-B와 같은 종류이고 scope 안의 일이다. ADR-037 "그 밖에 정해지지 않은 것"의 첫 항목. 정하지 않았다.
- matrix의 판정은 멈춘 뒤 찾은 저장의 표시(Q-A)를 지금의 code대로 고정한다. 소유자의 답이 다르면 그 줄과 code가 함께 바뀐다. staging에 행동이 있는 칸의 표시는 여전히 판정하지 않는다(행 12).
- identity를 곧 다시 쓰는 file system(ext4)에서 가를 수 없는 두 쌍(ADR-037 "멈춘 뒤에는 가를 수 없는 쌍").
- staging에 directory를 만든 것과 `making` 사이의 멈춤은 staging에 빈 directory를 남기고 끝에 통째로 보관된다(전과 같다. staging 안의 것을 Worker의 것으로 믿는 일은 행 12다).
- 명령의 journal이 비운 directory를 치우기 전에 멈추면 빈 directory가 남는다. 적용이 첫 기록을 내리지 못하면 빈 `.aeos-tmp`가 남는다(둘 다 전과 같다).
- PRE-COMPAT-3(위).
- handle이 없는 OS(Windows)의 길(`dirfd_other.go`)은 같은 규약을 이름으로 한다: vet만 했고 실행하지 않았다.

### 실행한 명령과 결과 (macOS arm64, 구현한 agent의 실행: 독립 검증이 아니다)

| 명령 | 결과 |
|---|---|
| 새 test를 고치기 전의 제품 code에 (`go test -overlay`, `0cdbf7b`의 제품 파일) | FAIL: 위 표의 "고치기 전". 묶음의 표 152칸·212칸, 이름한 재현 일곱 |
| `gofmt -l internal cmd`, `go vet ./internal/worker/... ./cmd/worker/...` (darwin, linux, windows, freebsd) | 출력 없음, 넷 다 exit 0 |
| `go test -count=1 -timeout 60m ./internal/worker/configsync/` | ok, 497 s (load 28–32) |
| `go test -count=1 -v -run 'TestPlacementInterleavings\|TestTheMatrix' ./internal/worker/configsync/` | ok 147 s: 29,560칸을 세고 12,430칸은 한 일이 없는 칸 |
| 같은 matrix, 고치기 전의 판정에 제 확인을 넣어 (`-overlay`) | FAIL: 41,990칸 가운데 5,194칸 |
| 표·규약·재현·순서의 test와 R7·R8의 이름한 test (`-v`) | ok 44 s, top-level 38개. `TestTheDirectoryProtocolEndsByItself` 2,634칸(스무 표: 묶음 열 × 기록의 성공·실패, 표마다 경계 25–78개 × 셋), 모든 칸에서 journal은 시작 0번이나 1번에 끝났다. `TestTheDirectoryProtocolEndsAfterASecondStop` 2,722칸. `TestTheWayInvariants` 360칸 가운데 348 통과, 12칸 건너뜀(지우기의 되돌리기는 `undo after` 경계를 지나지 않는다). `TestASaveToGoBackWaitsForItsWay` 24칸, `TestTheUndoingOfARemovalThatEmptiedItsDirectories` 30칸, `TestWhatIsOnTheDiskBeforeEachActOfTheProtocol` 22칸 |
| mutation 쉰셋 (`-overlay`, 위 표) | 마흔다섯 잡힘 |
| `git diff --check`, 사적인 것의 검사(더한 줄과 commit message), `python3 scripts/validate_bundle.py` | 출력 없음(exit 0), 걸린 것 없음, `PASS: 30 policies / 30 trace rows / 30 acceptance cases, all specs present; 8 phases` (기록을 고친 tree에서) |

돌리지 않은 것(이 PC에서): `-race`, `make check`, `make test-integration`, Linux·Windows·FreeBSD에서의 실행(vet만), 전원을 끊는 내구성. 총괄 agent가 `45948a0`을 둘째 Mac에서 돌린다(vet, unit, configsync의 `-race`): 그 결과는 그쪽의 기록이다.

## 리뷰 8차의 수정, 엔진 쪽 (9회차: `851c537` 뒤의 commit, 10회차 리뷰 전)

2026-12-26. 리뷰 8차는 `851c537`(CI run 51813334654, 다섯 job 통과)을 보았다. Codex CLI는 FAIL: 7차에 더한 윗 directory의 code에서 새 high 둘(R8-H1, R8-H2), medium은 R5-M2(이어서), R8-M1, R5-M1(이어서), R5-M5(이어서), R5-M6(이어서, Syncer 쪽). 새 문맥 Claude는 7차의 finding을 모두 닫고 low N11–N15를 냈다. 이 절은 엔진 쪽(Claude Code의 agent) 구현자의 기록이고 독립 검증이 아니다. finding을 닫는 것은 그것을 낸 reviewer다. R5-M6, N11, N14는 Syncer 쪽이 맡았고 이 절에 없다.

윗 directory의 장치가 세 회차를 이어 회귀를 냈으므로(R5-M2 → R7-M1 → R8-H1·H2), 이번에는 방법을 바꾸었다(소유자의 지시 "Review Efficiency & Defect Prevention v1.1"). code 전에 불변식과 실패의 표를 적고, 같은 판단을 하는 곳들을 한 함수로, 실패한 증명에 반응하는 곳들을 한 반응으로 모으고, reviewer가 이름한 경우가 아니라 불변식에 대해 표로 된 test를 썼다. 불변식 W1–W6, 지키는 곳, 실패의 표, 사용자가 보는 차이는 ADR-037 "윗 directory의 규칙 하나"에 있다.

| commit | 한 일 |
|---|---|
| `7f4abe2` | 불변식의 표 test(`ways_test.go`)와 R8-H1·R8-H2·R8-M1의 재현(`review8codex_test.go`), 고치기 전. 그 message의 "189칸"은 틀렸다: 180칸이다(41칸 실패, 133칸 통과, 6칸은 그 경계를 지나지 않아 건너뜀). amend는 금지라 여기서 바로잡는다 |
| `2164a11` | 규칙 하나: 판정 `placer.knows`, 연산의 순간의 증명 `tree.dirAt`(단계마다 handle), 반응 `placer.unproven`, 만들고 지우는 `tree.makeLevel`·`tree.removeLevel`. `owndirs.go`를 다시 썼다 |
| `f189fda` | 만든 directory의 기록을 그것이 제 이름을 얻은 뒤로(아래 "스스로 찾은 것" 1). fault 경계 `mkdir` |
| `59d39c7` | `seen`의 `Doubt` 바꾸기를 지움(아래 4), 만들기의 test를 빈 것·파일 있는 것으로, `TestAPathThatWaitsForItsWayKeepsTheJournal` |
| `511fe5b` | R5-M1(이어서)의 재현 셋, 고치기 전 |
| `972baaa` | 고침: version 1의 journal도 log를 읽는다, journal 없는 보관은 제 journal 아래에서(`tree.keepLeft`), 보관을 적은 뒤 실패한 시작은 journal을 남긴다 |
| `c6233b2` | R5-M5(이어서): 지움 × 사이의 행동 × 오류·죽음의 네 줄에서 뒤집은 표시를 거절하는지의 test, 고치기 전 |
| `e40dff7` | 판정 고침: `unmade`는 disk가 "하지 않았다"를 말하지 못하는 때만 |
| `d13e883`, `f27c430`, `397f4bd` | 제 이름을 얻는 것이 만든 그 directory인가(아래 2)와 그 test, `owndirs.go` 머리말 |
| `8b0ff78` | N15: 시계로 재는 게시 test를 package의 다른 parallel test와 나란히 돌리지 않는다(상한은 그대로) |
| `b445d7c` | staging을 이름 순으로 읽는다(아래 3). 순서로는 `397f4bd`의 앞이다 |

### finding마다: code, test, 고치기 전의 실패

| finding | code | test | 고치기 전의 실패 |
|---|---|---|---|
| R8-H1 (high) 장부의 기록 직전에 d를 치우고 새 d를 만들어 원래의 sub를 그 아래로 옮긴 뒤 기록이 실패하면, `unplace`·`withdraw`가 Worker가 놓은 객체를 `st.User`로 넘겼고 B가 사용자의 저장으로 게시되었다 | 증명이 실패한 길에서는 결론이 없다(W4, `placer.unproven`): `st.User`를 주던 두 곳을 지웠다. 그 경로는 `unproven`으로 journal에 남고 표시되며 적용은 `apply.not_undone` | `TestR8CodexH1AFailedApplicationDoesNotPublishTheWorkersFile`(바꾸기, 새 파일: 뒤의 look들이 B를 게시하지 않는다, journal이 남는다, directory가 돌아온 뒤 되돌려진다) | 보았다(`7f4abe2`, 둘 다) |
| R8-H2 (high) `untake`에서 되돌리는 옮기기의 `errUnsafePath`가 `fs.ErrExist` 갈래에서 `st.Back = true`가 되었다: 실패한 되돌리기가 지움이 되었다 | 그 갈래에서 `errUnsafePath`를 뺐다. 증명하지 못한 옮기기는 W4다 | `TestR8CodexH2ADirectoryChangedDuringTheUndoIsNoRestoration`(되돌리는 옮기기 바로 전(`rename`의 둘째), 그리고 `makeWay` 전(`undo`)을 따로) | 보았다(`7f4abe2`, 둘 다) |
| R5-M2 이어서 (medium) 옮기는 순간의 확인이 바로 위 directory만 견주었다. `makeWay`가 `makeDirAlone` 뒤 이름으로 identity를 읽었다. `ours`가 지운 뒤에도 옛 `Made` identity를 받았다. `clearWay`가 identity를 본 뒤 이름으로 지웠다 | W1(마지막 기록만), W2(모든 단계를 연산의 순간에 handle로), W5(만든 것을 쥔 채 옮기고, 지울 것을 staging으로 옮겨 쥔 그것일 때만 지운다). R7-M1의 다시 채우기는 그대로 선다 | `TestTheWayInvariants`(180칸), `TestTheLastRecordOfADirectoryDecides`, `TestADirectoryPutThereInTheInstantOfItsRemovalStays`, `TestADirectoryMadeThereInTheInstantOfItsMakingIsNotReplaced`, `TestR7CodexM1ANestedDirectoryEmptiedAndFilledAgainIsApplied`(전부터) | 보았다(`7f4abe2`: 표의 41칸). W5의 둘과 W1의 단위 test는 고친 commit에서 썼고 mutation이 실패시킨다(M4, M6, M10, M17) |
| R8-M1 (medium) 경로 없는 `way`·`kept` 기록의 덧붙이기 실패가 placer를 못 쓰게 하지만 `clearWay`가 그것을 `false`로 줄여 묶음이 이어졌다 | `clearWay`가 log의 오류를 돌려주고 `commitAll`·`cancel`이 받아 멈춘다. `placer.write`가 경로 없는 기록에 fault 경계 `note`를 묻는다 | `TestR8CodexM1AWayRecordThatFailsStopsTheBatch`(d의 `note` 기록이 실패한 뒤 z.md의 `rename`·`after`가 없다) | seam이 있어야만 실패할 수 있다: `851c537`에서는 그 경계가 없어 test의 guard에서 실패했다. seam이 든 뒤에는 그 오류를 삼키는 mutation(M7)이 실패시킨다 |
| R5-M1 이어서 (medium) version 1의 journal의 복구가 `kept` 기록을 쓰고 `marked`에서 끊기면 다음 복구는 "."만 내린다(loader가 지금 version의 journal에서만 log를 읽고, `openLog`가 그 기록을 잘랐다). 살펴 찾은 둘: journal 없는 sweep은 내릴 directory를 memory에만 둔다, `started`는 sweep이 이미 항목을 바꾼 뒤 `begin`이 실패하면 머리를 지운다 | `loadJournal`이 version과 상관없이 log를 읽는다. journal 없는 보관은 변경 없는 journal(`kind` "put") 아래에서 하고 `conclude`로 끝낸다(`tree.keepLeft`): `sweep`의 journal 없는 갈래를 지웠다. `started`는 `j.Kept`가 있으면 journal을 남기고(`*errJournalStays`) `apply`가 그것을 `stopped`로 이어 한다 | `TestR8CodexM1AVersionOneJournalKeepsItsFlushesOverAStop`, `TestR8CodexM1AKeepingWithoutAnApplicationIsFlushedAfterAFailedFlush`, `TestR8CodexM1AFailedBeginningKeepsTheJournalThatToldOfAKeeping`. `TestR7AStagingDirectoryKeptWithoutAJournalIsFlushed`는 `takeUp`을 지나게 바꾸었다(그 갈래가 없어졌다) | 보았다(`511fe5b`: 내린 것 `["."]`, `[]`, `[]`). 뒤의 둘은 flush의 실패를 만드는 seam(`flushdir`, `logSyncFaults`)이 있어야 한다 |
| R5-M5 이어서 (medium, 판정) 지움의 옮기기가 적힌 뒤 사용자가 지우거나 rename으로 저장하고 옮기기 직전에 끊긴 네 줄 가운데 셋에서 뒤집은 표시를 받아들였다 | `matrix_test.go`: `unmade`는 disk가 "그 옮기기를 하지 않았다"를 말하지 못하는 때만 선다: process가 죽었거나, 멈춤이 기록의 오류(log를 더 쓰지 못한다)이고, 그 옮기기 자신의 기록은 쓰였고, 그 지움의 옮기기(그 경로의 첫 옮기기)일 때. 그때는 사용자의 행동이 무엇이든 표시가 있어야 하고, 그 밖에서는 표시에 다른 까닭이 있어야 한다. 따로 있던 `unmadeGone`을 지웠다 | `TestTheMatrixJudgesTheMarkOfARemovalInterruptedBothWays`(지움·rename 저장 × 오류·죽음) | 보았다(`c6233b2`: 넷 가운데 셋, reviewer의 표와 같다) |
| Claude N12 (low) `unplace`의 `wayHolds`와 `prepare`의 붙든 뒤 다시 보기를 고정하는 test가 없다(W16, W14가 살아남았다) | 그 둘은 없어졌다. 대신 든 것을 mutation으로 보았다: `unplace`가 이름으로 읽으면(M13) 표의 13칸이 실패한다. `prepare`가 이름으로 붙들면(M14) 어느 test도 실패하지 않는다: 그 결론은 옮기기와 판정이 증명한 길로 다시 보므로 같은 동작으로 본다(구현자의 판단이다) | 아래 mutation의 표 | — |
| Claude N13 (low) `owndirs.go` 머리말과 `takeOut`의 주석이 test가 고정한 되돌리기와 어긋난다. ADR-037 J4가 `sameDir`를 이름한다 | 둘 다 다시 썼다. ADR-037 J4·J6·J7과 "6회차의 구조" 6, 한계 17, 행 18에 날짜 붙은 추가 | — | — |
| Claude N15 (low) `TestAPublicationOnAMovedHeadIsTriedAgainSoon`이 package 전체 `-race`에서 10초 상한에 10.65초로 실패한다(홀로는 약 3초) | 그 상한이 지키는 것: 이어지는 시도 전체가 주기 안에 끝난다(look 안의 기다림까지 포함해 "곧 다시"와 "주기에 다시"를 가른다). 상한은 그대로 두었다. test가 `t.Parallel`을 부르지 않게 해 package의 다른 parallel test(matrix)가 풀리기 전에 돈다(제 줄들은 서로 나란히 돈다) | 아래 명령의 표의 `-race` package | — |

살펴 찾았으나 고치지 않은 것(다른 쪽의 자리다): `started`가 `shared/`의 tree에서도 `.aeos-dir`을 읽는다(Codex §7의 low). journal을 directory에 묶는 자리는 Syncer 쪽의 것이라 바꾸지 않고 이 회차의 보고로 총괄 agent에게 알린다.

### 스스로 찾은 것 (reviewer가 낸 것이 아니다)

1. **만든 directory의 기록이 옮기기보다 앞이었다**(`2164a11`). matrix의 12칸이 실패했다(지우기 × 둘째 변경의 실패나 장부 기록의 실패 × `note d`에서의 행동 뒤 멈춤·죽음): `Made`를 적고 옮기기 전에 멈추면 journal의 마지막 말이 제 이름에 있어 본 적 없는 directory였고, 되돌리기가 끝없이 기다렸다. 고침(`f189fda`): 쥔 handle의 identity를 이름을 얻은 뒤에 적는다. 이름이 이미 차 있으면 staging의 것을 지우고 아무것도 적지 않는다.
2. **제 이름을 얻는 것이 만든 그것인가**(`d13e883`, 고쳐서 `397f4bd`). staging에 만든 directory와 그 옮기기 사이(`mkdir`)에 staging의 그 이름이 다른 directory로 바뀌면 그것이 scope의 directory가 되었다. 첫 고침(`d13e883`)은 옮긴 뒤 이름이 가진 것을 쥔 것과 견주어 아니면 staging으로 되돌렸다. 그것은 틀렸다: 옮긴 직후 그 이름에 있는 다른 directory는 그 순간 사용자가 둔 것일 수도 있고(행 18: 정해진 사건), 이름으로 되돌리면 사용자의 directory를 그 tree에서 꺼내 보관하게 된다. 둘째 고침(`397f4bd`): 옮기기 바로 전에 staging의 그 이름이 쥔 그것인지 보고 아니면 옮기지 않는다(그것은 staging에 남아 보관된다). 옮긴 뒤에는 그 이름이 쥔 그것일 때만 기록하고, 아니면 아무것도 되돌리지 않고 거기 있는 directory로 판정한다. test는 앞의 확인을 빼면 실패한다(`TestWhatGetsTheNameOfALevelIsTheDirectoryTheWorkerMade`). 옮긴 뒤의 갈래(사용자가 그 순간 바꿈)는 두 system call 사이라 test가 만들지 못한다: 읽어서 본 것이다. staging 안의 다른 프로그램은 결함 모델 행 12이고 답을 기다린다: 이것은 지금의 동작이지 그 행의 답이 아니다.
3. **치우는 순서가 실행마다 달랐다**(`b445d7c`). unix에서 staging을 file system이 주는 순서로 읽었고, 오가는 directory의 이름에 시각이 들어 있어 같은 멈춤의 두 복구가 같은 항목을 다른 순서로 지났다. matrix의 "한 일이 있는 칸"이 같은 tree의 여섯 실행에서 27,046–27,049였다(다른 것은 모두 `mkdir`에서 죽은 뒤의 복구 칸). 이름 순으로 읽게 한 뒤 두 실행이 칸마다 같다.
4. **`seen`이 기다리던 경로를 `Doubt`로 바꾸던 것**은 어느 test도 볼 수 없었고(mutation M12) 필요도 없었다: 기다리는 실행이 장부에 쓴 표시는 사용자가 풀 때까지 남는다. 지웠다(`59d39c7`).

### Mutation (`59d39c7`의 code에 하나씩 넣고 되돌렸다. 괄호는 실패한 test나 칸의 수)

| | mutation | 잡는가 |
|---|---|---|
| M1b | 가장 깊은 단계만 판정한다 | 잡는다(13) |
| M2 | 반응이 기다리지 않는다 | 잡는다(112) |
| M3 | `untake`가 증명하지 못한 옮기기를 "되돌렸다"로 읽는다 | 잡는다(6) |
| M4 | 지운 뒤의 옛 `Made` identity를 받는다 | 잡는다(1) |
| M5 | 증명하지 못한 길을 "안전하지 않은 객체"로 읽는다 | 잡는다(34) |
| M6 | staging으로 옮겨 온 것을 보지 않고 지운다 | 잡는다(2) |
| M7 | `clearWay`가 log의 오류를 삼킨다 | 잡는다(1) |
| M8 | `unfinished`가 `unproven`을 보지 않는다 | 잡는다(1) |
| M9 | 지움 뒤의 치우기가 증명하지 못한 단계를 지나친다 | 잡는다(2) |
| M10 | `makeLevel`이 그 이름에 있는 것을 대신한다 | 잡는다(2) |
| M11 | `seen`이 기다리던 경로를 풀지 않는다 | 잡는다(124) |
| M12 | `seen`의 `Doubt` 바꾸기를 뺀다 | 잡지 못했다 → 그 code를 지웠다(위 4) |
| M13 | `unplace`가 경로를 이름으로 읽는다 | 잡는다(13) |
| M14 | `prepare`가 이름으로 붙든다 | 잡지 못한다. 같은 동작으로 본다(위 N12) |
| M15 | 없는 단계를 언제나 Worker가 지운 것으로 본다 | 잡는다(16) |
| M16 | 되돌리기가 아무 directory나 받는다 | 잡는다(17) |
| M17 | 지움을 하기 전에 적지 않는다 | 잡는다(5) |
| M18 | `uncertainties`가 기다리는 경로를 빼놓는다 | 잡는다(124) |

M1의 첫 판(`dirAt` 안에서 `level == dir`)은 `looked`에서 panic해 mutation이 되지 못했고 `way.ok` 안의 M1b로 바꾸었다. 처음 실행에서 넷은 script의 따옴표 때문에 적용되지 않았다: 다시 돌린 것이 위 표다. 이 표는 `59d39c7`의 것이고 그 뒤의 commit(`d13e883`, `b445d7c`, `397f4bd`)에서는 다시 돌리지 않았다.

### matrix (`TestPlacementInterleavings`)

fault 경계 둘(`note`, `mkdir`)이 늘어 칸은 35,038에서 38,084가 되었다. `b445d7c`에서 26,829칸을 세고 11,255칸은 한 일이 없는 칸이다(두 실행이 칸마다 같다. `397f4bd`에서도 같은 수다). 이름 순으로 읽기 전(`59d39c7`–`f27c430`)에는 27,046–27,049칸과 11,035–11,038칸이었다(위 3): 한 일이 없는 칸이 는 것은 이제 `0`이 다른 항목보다 먼저 치워져, 치우기의 뒤 경계에서 그것에 하는 행동이 빈 이름을 만나기 때문이다. 칸의 수는 덮은 넓이가 아니다.

판정(R5-M5)을 고치는 동안 matrix가 거절한 것은 모두 판정 쪽이었고 엔진은 바꾸지 않았다. 첫 판("오류로 돌아온 멈춤은 언제나 안다")은 11칸을 거절했다: 지우기에서 "하지 않았다"의 기록을 쓰지 못한 칸은 Worker가 표시하고, 그것이 옳다(disk가 말하지 못한다). 둘째 판(기록의 오류를 "모른다"에 넣음)은 56칸을 거절했다: 그 경로의 뒤 옮기기(저장을 돌려 놓는 것)는 staged 파일이 제 이름에 있어 journal이 가른다. 셋째 판(그 지움의 옮기기만)이 통과했다.

### 제품 code의 줄

같은 잣대(package의 `_test.go`가 아닌 `.go` 전부, `wc -l`과 빈 줄·주석만인 줄을 뺀 것. `9342088`에서 11,698줄·8,241줄이 다시 나온다). `851c537`: 11,814줄, 8,293줄. `397f4bd`: 12,338줄, 8,617줄. **줄었다는 잣대는 이번에도 채우지 못했다.** 판단하는 곳과 반응은 줄었지만(ADR-037 "지운 것") 든 것이 더 길다: `dirfd_unix.go` 539 → 711줄(단계마다 여는 `dirAt`, 쥔 채 만들고 지우는 `makeLevel`·`removeLevel`), `dirfd_other.go` 259 → 384줄(handle이 없는 OS의 같은 interface), `owndirs.go` 225 → 325줄(절반은 규칙을 적은 주석), `placement.go` 2,725 → 2,780줄, `sync.go` 2,877 → 2,912줄(`keepLeft`). 는 까닭은 하나다: 이름으로 하던 일(directory를 만든다, 지운다, 윗 directory를 본다)을 handle로 하면 연산 하나가 system call 여럿이 된다.

### 남는 것 (수용된 한계가 아니다)

- 기다리는 경로("윗 directory가 Worker가 아는 것이 아니다")의 runbook 글이 필요하다: 그 directory를 돌려놓으면 다음 복구가 끝내고, 돌려놓을 수 없을 때의 절차. RECOVERY.md는 Syncer 쪽의 파일이라 이 절에서 쓰지 않았다.
- `started`를 부르는 다른 두 곳(`Syncer.put`, `desk.resolve`)은 시작이 실패했을 때의 오류를 그대로 돌려준다. 이제 보관을 적은 뒤의 실패에서는 journal이 남는다(전에는 지워졌다): 다음 look의 복구가 그것을 이어 끝낸다. `desk.resolve`는 Syncer 쪽의 파일이라 손대지 않았다.
- ADR-037 한계 17에 남긴 것과 W6(identity가 없는 OS, handle이 없는 OS, 옛 journal). Windows에서는 실행하지 않았다(vet만).
- Claude의 Y15, Z13, Z14는 그대로다. 소유자의 답을 기다리는 행(5, 12, 14, 16, 21, 22, 13의 확인)은 손대지 않았다.

### 실행한 명령과 결과 (code `397f4bd`, macOS arm64, 구현한 agent의 실행: 독립 검증이 아니다)

| 명령 | 결과 |
|---|---|
| 재현마다 `go test -count=1 -run <그 test> ./internal/worker/configsync/`, 고치기 전의 commit에서 | 모두 FAIL(위 표). R8-M1은 seam이 있어야만 실패한다(위) |
| `go test -count=1 -v -run 'TestTheWayInvariants' ./internal/worker/configsync/` | ok 1.4 s: 180칸 가운데 174칸 통과, 6칸은 건너뜀(지우기의 되돌리기는 `undo after` 경계를 지나지 않는다) |
| `go test -count=1 -v -run 'TestPlacementInterleavings\|TestTheMatrix' ./internal/worker/configsync/` | ok 137 s: 26,829칸을 세고 11,255칸은 한 일이 없는 칸 |
| 같은 matrix, `2164a11`(만든 directory의 기록이 옮기기 앞) | FAIL: 37,186칸 가운데 12칸(위 "스스로 찾은 것" 1) |
| 같은 matrix, 판정의 첫 판과 둘째 판(`e40dff7` 전의 작업 tree) | FAIL: 11칸, 56칸(위 matrix의 문단) |
| `gofmt -l internal cmd`, `go vet ./internal/worker/... ./cmd/worker/...`(darwin, linux, windows, freebsd) | 출력 없음, exit 0 |
| `go test -count=1 -timeout 60m ./internal/worker/configsync/` | exit 0, 413 s (load 24–28) |
| `go test -race -count=1 -timeout 90m ./internal/worker/configsync/` | exit 0, 581 s (load 17–25), DATA RACE 없음. `TestAPublicationOnAMovedHeadIsTriedAgainSoon`(N15)이 package 전체 `-race`에서 통과했다: 한 번의 실행이다 |
| `go test -count=1 -timeout 60m ./internal/worker/... ./cmd/worker/...` | exit 0, 421 s |
| `make check` | exit 0, 578 s (configsync ok 440.7 s) |
| `make test-integration` | exit 0, 1368 s (gatesmoke ok 129.6 s; configsync ok 416.5 s) |
| `git diff --check 851c537..HEAD`, 사적인 것의 검사(`git diff 851c537..HEAD`의 더한 줄과 commit message에서 홈 경로·계정·host·주소·scratch 경로), `python3 scripts/validate_bundle.py` | 깨끗, 없음, PASS (기록의 commit에서) |
| `gh run view`(읽기만): `ea32584` run 51784183588, `851c537` run 51813334654 | 둘 다 다섯 job success |

돌리지 않은 것: Windows와 FreeBSD에서의 실행(vet만), Linux에서의 실행(push 뒤 CI), mutation을 `59d39c7` 뒤의 commit에서 다시, 전원을 끊는 내구성. 두 Mac의 측정은 이 절의 범위가 아니다.

## 저장 형식의 표 (소유자 결정 29의 5번, Syncer 쪽, 2026-12-26)

소유자 결정 29의 5번: "장부 version 3, Journal version 4 및 이번 결정 표와 ADR에 명시된 관련 저장 형식 변경을 승인한다. 기존 데이터의 보존, 버전 호환성, 업그레이드 및 다운그레이드 시 안전한 동작을 필수 검증한다." 아래가 그 검증이다. 구현한 agent의 실행이고 **독립 검증이 아니다.**

**build.** "main"은 main의 Worker(`b0eca3d`: 장부 version 2, journal version 1)다. "이 build"는 이 branch(`f70a3ac`: 엔진 쪽 후보 `45948a0`을 합친 것. 장부 version 3, journal version 4)다. "개발 build"는 이 branch의 중간 commit 일곱이다: `86c0978`(journal 2, 장부 2), `d02c806`(journal 3, 장부 2), `a47726a`(journal 4, 장부 2: `root`도 `ways`도 없다), `ad319a7`(장부 3, 같은 journal), `ea32584`(`root`가 있다, 장부에 거둔 `bound`가 있다), `851c537`(`ways`가 있다, `unproven`이 없다), `9a1f65f`(`unproven`이 있다, directory 단계의 기록 규약 앞). 개발 build는 release된 적이 없다: 측정에 쓴 두 Mac에 그 상태가 남아 있을 수 있어 표에 넣었다.

**칸의 표시.** **[실행·교차]**는 두 build의 code를 같은 disk의 같은 directory에 차례로 실제로 돌린 것이다(아래 "교차 실행"). **[실행·test]**는 이 package의 test가 도는 것이다(이름을 적는다. `stored_test.go`의 것은 다른 build가 쓴 파일을 `testdata/stored`에 두고 읽는다). **[실행·규칙]**은 main의 code를 돌린 것이 아니라 main의 reader의 규칙 둘을 test에 옮겨(`mainReadsRecord`, `mainReadsJournal`) 이 build가 남긴 것에 댄 것이다. **[추론]**은 돌리지 않고 code를 읽어 적은 것이다. **[없음]**은 그 칸의 조합이 생기지 않는 것이다.

| # | 저장된 것 | 올림: 옛 build가 쓴 것을 이 build가 읽는다 | 내림: 이 build가 쓴 것을 main이 만난다 | 섞임: 옛 journal과 새 장부, 올리다 멈춤 |
|---|---|---|---|---|
| 1 | `state.json` version 2(main), version 1 | 전부 읽고 첫 look에 version 3으로 다시 쓴다: 모든 칸이 그대로이고 더해진 칸이 없으며 version만 다르다. 그 뒤 다섯 look이 `ok`, 보이는 파일과 두 scope의 head가 main이 제 사본에서 이어 간 것과 같고, 게시 1건도 같고, 사용자의 내용을 잃지 않았다. **[실행·교차 A]** **[실행·test]** `TestStoredARecordOfMainIsReadWholeAndWrittenForward`(main이 쓴 장부 둘), `TestR6S3ARecordOfBeforeIsWrittenForward`, `TestARecordOfTheVersionBefore`(version 1) | main은 version 3의 장부를 읽지 않는다: look마다 `the record of this scope is of another scope or another version`, state directory와 sync directory에 아무것도 쓰지 않고, 게시하지 않고, 명령은 `ErrNoOwnScope`의 글로 답한다. 이 build로 돌아오면 그대로 이어 간다. **[실행·교차 D, E]** **[실행·규칙]** `TestStoredNothingThisWorkerLeavesIsReadByMain`(일곱 상태), `TestR6S3AWorkerOfBeforeDoesNotReadWhatThisOneWrote` | 이 build의 첫 look을 모든 단계에서 죽였다. main이 아직 읽는 장부의 scope에는 이 build가 한 것이 없다(state도 directory도 main이 둔 그대로). 그 밖의 멈춤에서는 장부가 이미 version 3이라 main이 거절한다. **[실행·교차 G]**(57 멈춤) **[실행·test]** `TestStoredAStoppedUpgradeLeavesMainItsOwnStateOrARecordItDoesNotRead`(74 멈춤, 장부가 아직 main의 것인 경우 22) |
| 2 | `journal.json` version 1(main이 적용 중에 멈춘 것) | (2026-12-27 고침, 제안: ADR-037 "승인을 기다리는 것" 13) **끝나지 않은 것은 거절하고 아무것도 쓰지 않는다.** main(`7f88986`)의 적용 열한 단계에서: 이 build는 그 scope의 directory와 장부(version 2)와 journal을 그대로 두고, 다시 띄운 main이 스스로 끝내며 파일이 main만 돌린 것과 같고, 그 뒤 이 build가 넘겨받는다. 적용은 끝났고 journal만 남은 것은 스스로 넘겨받는다. **[실행·교차 J]** **[실행·test]** `TestR12AnApplicationMainDidNotEndIsLeftToMain`, `TestR12AnApplicationMainEndedIsTakenOver`, `TestStoredAJournalOfMainIsReadAsWritten`. 전의 칸(읽고 끝낸다: 22칸, 교차 B)은 R12-H1을 보지 못했다: 멈춘 뒤에 directory의 이름을 바꾸는 칸이 없었다 | **[없음]** 이 build는 version 1을 쓰지 않는다 | main의 journal(version 1)이 이 build가 올려 쓴 장부(version 3) 옆에 남은 멈춤 19곳: main은 장부로 거절하고 아무것도 바꾸지 않는다(제 journal을 이어 하지 않는다). 이 build가 돌아와 끝낸다. **[실행·교차 G, C]** (2026-12-27 고침) 이 조합은 이제 적용이 끝난 journal에서만 생긴다: 끝나지 않은 journal의 옆에서는 장부를 올려 쓰지 않는다 |
| 3 | journal version 2·3(개발 build `86c0978`, `d02c806`) | 읽지 않는다. look마다, 그리고 journal을 읽는 명령마다 `the journal is of version <n>, which this Worker does not read`로 거절하고 journal·log·scope directory에 아무것도 쓰지 않으며 게시하지 않는다. 다른 scope는 따른다. **옆의 장부가 version 2이면 그 장부만 version 3으로 다시 쓴다**(모든 칸 그대로: 아래 "찾은 것" 2). **[실행·교차 I]**(22 멈춤) **[실행·test]** `TestStoredAJournalThisWorkerDoesNotReadIsRefusedAndNothingIsWritten`(12칸: version 2, 3, 아직 없는 version × 두 scope × 장부 version 3·2) | **[추론]** 이 build는 쓰지 않는다. main이 그 journal을 만나면 제 규칙(version이 1이 아니면 `the journal is of another version`)으로 거절한다: 같은 code 길을 version 4의 journal로 돌린 것이 4행의 F다 | version 3의 장부 옆의 version 2·3 journal: 위 test의 여섯 칸. byte 그대로 거절한다. **[실행·test]** |
| 4 | journal version 4의 옛 꼴: `root`·`ways` 없음(`a47726a`, `ad319a7`), `ways` 없음(`ea32584`), `unproven` 없음(`851c537`), directory 단계의 기록 앞(`9a1f65f`). (2026-12-27 고침, 리뷰 11차) 이제 version 4는 어느 꼴이든 **거절된다**(version 5가 된 까닭: ADR-037). 이 행의 교차 실행은 그때의 build의 것이다. 지금의 답은 3행과 같다: `TestStoredAJournalThisWorkerDoesNotReadIsRefusedAndNothingIsWritten`(version 4의 견본을 이름으로) | 읽고 끝낸다: `a47726a` 32, `ad319a7` 38, `851c537` 110, `9a1f65f` 114 멈춤(그대로와 저장한 경우) 모두 journal이 없어지고 look이 `ok`이고 사용자의 내용을 잃지 않았다. `ea32584`의 38 멈춤은 journal이 아니라 **장부의 `bound`** 때문에 그 scope를 거절한다(7행): 아무것도 쓰지 않고 journal이 남는다. **[실행·교차 I]** **[실행·test]** `TestStoredJournalsOfEarlierBuildsOfThisBranchAreRead`(다섯 build의 journal과 log), ADR-037 W6의 test(`ways` 없는 step) | 이 build가 적용의 58 단계마다 멈춘 것을 main이 만난다: 58곳 모두 장부로 거절하고 아무것도 바꾸지 않고 게시하지 않는다. 이 build가 돌아와 끝낸다. **[실행·교차 E]** **[실행·규칙]** 위 `…IsReadByMain` | 이 build의 journal 옆 장부를 손으로 version 2로 되돌린 여섯 멈춤(생기지 않는 조합을 일부러 만든 것): main은 look과 모든 명령에서 `the journal is of another version`으로 거절하고 아무것도 바꾸지 않는다. **[실행·교차 F]** |
| 5 | `journal.log` | version 4의 log는 읽는다(4행). version 3의 log는 journal과 함께 거절된다(3행). 가운데가 상한 log와 다른 journal의 log는 거절한다. main의 journal(version 1) 옆에 이 build가 쓰는 log는 멈춤을 건너 남는다. **[실행·교차 I]** **[실행·test]** `TestR4CodexH10ALogDamagedInTheMiddleIsRefused`, `TestR4CodexH10TheLogOfAnotherJournalIsNotRead`, `TestR7CodexM1AVersionOneJournalFlushesWhatItKept`, `TestR8CodexM1AVersionOneJournalKeepsItsFlushesOverAStop` | main의 code에는 이 파일이 없다. 장부로 거절하므로 byte 그대로 남는다(E의 58곳에서 state directory가 바뀌지 않았다). **[실행·교차 E]** | 이 build가 main의 journal을 이어 하다 멈춘 곳(G에서 장부는 version 3이고 journal은 version 1인 19곳): main은 state directory에 아무것도 쓰지 않았다(log가 있든 없든). **[실행·교차 G]** |
| 6 | `sent.bundle`과 제안의 칸(`proposed.at`, `unanswered`) | main의 장부의 `proposed`(`commit`, `changes`: `at`도 bundle도 없다)는 그대로 읽히고, 이 build가 이어 가 게시가 1건이고 head가 main이 이어 간 것과 같다. 개발 build가 남긴 `proposed`와 `sent.bundle`(쉬는 상태 다섯 가운데 넷): 제안이 보내져 게시되고 bundle은 답 뒤에 없어지며 기다리는 표시는 남는다. **[실행·교차 A, I]** **[실행·test]** 위 `…OfMainIsReadWhole…`(`proposed`가 그대로), `TestUnansweredProposalsOfAnOlderLedgerAreBounded`, `TestR5S6…` 둘, `TestR6RAKeptBundleNeedNotBeOfAProposalThatWaits` | main이 장부를 읽지 않으므로 bundle과 제안의 기록이 byte 그대로 남는다. 이 build로 돌아오면 답을 받지 못한 제안을 보내 게시한다(1건). **[실행·교차 D]** | 답을 받지 못한 제안이 있는 채 장부를 손으로 버리고 main을 띄웠다: 아무도 그 제안을 다시 보내지 않고(게시 0), 게시되지 않은 지움은 head의 내용으로 다시 써진다. RECOVERY "맞춰 보기" 4·4a가 경고하는 그대로다. **[실행·교차 D]**(`nq3`) |
| 7 | 장부의 `uncertain`, `uncertain.<p>.in`, 거둔 `bound` | main의 장부에는 없다. 개발 build의 장부: `uncertain`만 있는 것(`a47726a`의 version 2, `.in` 없음)과 `.in`이 있는 것 모두 읽고 표시가 남는다. `bound`가 있는 장부(`ea32584`)는 `is not what this Worker wrote (json: unknown field "bound")`로 거절하고 아무것도 쓰지 않는다. **[실행·교차 I]** **[실행·test]** `TestR8ARecordWithTheWithdrawnEntryIsNotRead`, `r6s_record_test.go`의 모르는 칸의 줄들 | main이 읽지 않으므로 표시가 남는다(돌아온 뒤 두 scope의 표시가 그대로였다). main의 `config status`는 그 scope를 **기다리는 경로 없이** 보여 준다. **[실행·교차 D]** | **[없음]** 표시가 있는 version 3의 장부 옆에 main의 journal이 생기는 길이 없다(main은 그 scope에서 아무것도 하지 않는다) |
| 8 | 이 build만 쓰는 journal의 꼴: 머리의 `root`·`dir`, 변경이 없는 journal(`put`·명령·보관), `unproven`으로 기다리는 경로, directory 단계의 기록. (2026-12-27 고침, 리뷰 11차) version 5(제안)로 쓴다 | **[없음]** 옛 build는 쓰지 않는다(없는 채 읽는 것은 4행) | 적용이 멈춘 것, 윗 directory를 기다리는 경로, 변경이 없는 journal을 남긴 상태 각각에서 main의 두 규칙이 장부도 journal도 읽지 않는다. 적용이 멈춘 것은 main의 code로도 돌렸다(4행 E). **[실행·규칙]** `TestStoredNothingThisWorkerLeavesIsReadByMain` **[실행·교차 E]** | **[없음]** |
| 9 | scope directory의 `.aeos-tmp`, `.aeos-kept`(저장 형식은 아니다: 두 build가 서로의 것을 어떻게 다루는가) | main이 남긴 `.aeos-tmp`를 이 build는 지우지 않고 통째로 `.aeos-kept/<시각>-<번호>/.aeos-tmp`로 옮겨 둔다. **[실행·교차 B, G]** **[실행·test]** `…AStoppedUpgrade…`(main의 staging에 파일을 둔다) | 장부가 version 3이면 main은 둘 다 손대지 않는다(`nq2`). 제 장부가 있으면 `.aeos-kept`를 지우지 않고 그 안의 파일을 `path.hidden`으로 보여 준다(`mq6`). **장부 없이 시작하면** `.aeos-kept`는 남기고 `personal/`의 것을 보류(`held`)로 적지만(`nq5`), **`.aeos-tmp` 안의 것은 지운다**(`nq4`: 사용자의 내용을 잃었다. 아래 "찾은 것" 1). **[실행·교차 D, H]** | 이 build가 main의 `.aeos-tmp`를 옮기다 멈춘 곳(G의 단계 2–7): 장부가 이미 version 3이라 main은 손대지 않고, 이 build가 돌아와 마친다. **[실행·교차 G]** |
| 10 | `docs/runbooks/P1_GATE_SMOKE.md`의 23행·161행 | **[추론]** 저장되는 것이 아니다: 결정의 표 5번에 함께 든 gate 절차 문서의 두 곳이고, version 사이에 검증할 동작이 없다 | | |
| 11 | (2026-12-26 추가, 엔진 쪽) **거절된 scope**(결정 29의 4번: 그 directory의 file system에 맞바꾸기가 없다)에 앞선 build가 남긴 것: main과 개발 build의 journal 일곱(version 1 둘, 2, 3, version 4 셋)과 그 log, 옆의 장부(version 3, version 2), `.aeos-tmp`의 파일, 멈춘 뒤의 사용자의 저장 | 읽지도 올려 쓰지도 않는다. 세 look 뒤 그 scope의 state directory가 byte까지 그대로이고(journal을 집지 않고, version으로 거절하지도 않고, **version 2의 장부도 올려 쓰지 않는다**: 3행·"찾은 것" 2와 다른 점이다) scope directory의 모든 것이 그대로다. status가 거절과 함께 남은 것(journal, staging)을 말하고, `config resolve`·`add`·`diff`가 같은 글로 거절한다("Worker를 돌리라"가 아니다). 다른 scope는 따른다. **[실행·test]** `TestStoredWhatAnEarlierBuildLeftInARefusedScopeIsLeft` 28칸(journal 일곱 × `personal`·`shared` × 장부 둘). 거절하는 file system은 test의 seam이 만든다: 실제로 맞바꾸기가 없는 file system에서 돌린 것이 아니다 | **[없음]** 거절은 저장하지 않으므로 이 build가 그 scope에 남기는 것이 없다: main이 만나는 것은 거절 전의 것 그대로다 | **[추론]** 거절이 풀리면(sync directory를 옮겨 다시 띄운다) 남아 있던 journal은 2–4행의 길로 간다. 그 이음을 한 실행으로 돌린 test는 없다 |

(2026-12-27 고침, 리뷰 11차) 이 표의 교차 실행은 version 4를 쓰던 build로 한 것이다. version 5로 교차 실행을 되풀이하지 않았다: main과 version 4를 읽던 build의 reader의 규칙을 test에 옮겨 댔다(`TestStoredNothingThisWorkerLeavesIsReadByMain`). 9·11행의 칸 수는 줄었다(거절된 scope는 28에서 7: 장부와 journal의 조합이 같은 자리에서 거절된다).

**센 것.** 칸 28개(행 10은 한 칸) 가운데 실행 22(교차 실행이 든 것 21, package의 test만인 것 1), 추론 2(3행의 내림, 10행), 없음 4. (2026-12-26 추가) 행 11을 더하면 칸 31개 가운데 실행 23(package의 test만인 것 2), 추론 3, 없음 5다. 실행한 칸도 한 환경의 것이다: 아래 "실행하지 않은 것".

### 교차 실행 (macOS arm64, APFS. 한 번)

두 build의 test harness가 거의 같다는 것을 썼다: driver 하나(`xbuild/driver_test.go.txt`)를 build마다의 tree(`git archive`로 저장소 밖 scratch directory에 푼 것)의 package에 복사해 그 build의 test binary로 만들고, 같은 scenario directory(state, sync, test용 Control Plane의 저장소·pack·서명 key)를 두 binary가 차례로 쓴다. 한 실행은 하나를 한다: 쉬는 상태를 만든다, 적용의 n번째 단계에서 죽는다(멈춘 뒤 사용자의 저장을 더하기도 한다), 다섯 look을 돈다, n번째 단계에서 죽으며 돈다, 세 look과 명령 넷을 한다, 장부를 버리고 돈다. 결과는 look의 답, 명령의 답, log, 바뀐 파일, 게시, 장부와 journal, 그리고 `USER`로 시작하는 내용(사용자의 것) 가운데 사라진 것이다. 명령과 분석은 `xbuild/run.sh`, `xbuild/analyse_af.py`, `xbuild/analyse_gi.py`다(실행 때의 directory 이름을 환경 변수로 바꾼 사본이고, 그 꼴로는 A와 H만 다시 돌려 보았다).

| 절 | 무엇 | 실행 수 | 결과 |
|---|---|---|---|
| A | 쉬는 상태의 main → 이 build(main이 제 사본에서 이어 간 것과 견준다) | 4 | 1행·6행의 올림 |
| B | main이 적용의 11 단계마다 멈춤 × (그대로, 저장) → 이 build와 main | 88 | 2행의 올림. 22칸 모두 |
| C | 그 위에서 이 build의 첫 look이 실패 → main → 이 build | 12 | 2행의 섞임(G가 더 촘촘하다) |
| D | 쉬는 상태의 이 build(기다리는 경로 둘, 보류, 충돌, 답 없는 제안, bundle) → main(그대로, `.aeos-tmp`에 파일, 장부를 버림, 버리고 `.aeos-tmp`에 파일) → 이 build | 9 | 1·6·7·9행의 내림 |
| E | 이 build가 적용의 58 단계마다 멈춤 → main → 이 build | 174 | 4·5·8행의 내림. 58곳 모두 |
| F | 이 build의 journal 옆 장부를 손으로 version 2로 → main | 12 | 4행의 섞임. 6곳 모두 |
| G | main이 멈춘 것(두 곳) 위에서 이 build의 첫 look을 모든 단계에서 죽임 → main(look 셋, 명령 넷) → 이 build | 232 | 1·2·5·9행의 섞임. 57 멈춤 |
| H | `.aeos-kept`가 있는 채: 장부를 버린 main, 제 장부의 main, 이 build | 6 | 9행 |
| I | 개발 build 일곱이 멈춘 것과 쉬는 것 → 이 build | 760 | 3·4·5·6·7행의 올림 |

모두 1,297 실행이고 driver의 판정은 전부 PASS다(driver는 실행이 끝났는지만 본다: 위 결과는 분석이 결과 파일에서 읽은 것이다). 처음의 G는 shell 변수 이름이 겹쳐 20 실행이 틀린 directory에서 돌았다: 버리고 이름을 고쳐 다시 돌린 것이 위의 G다.

**G에서 장부가 아직 main의 것이던 두 멈춤**(이 build가 `shared/`를 보다 죽어 `personal/`에 닿지 않았다): main은 제 상태에서 이어 갔다. driver가 거기서 한 `config resolve --theirs a.md`가 main에서 성공해 사용자가 멈춘 뒤 저장한 `a.md`가 scope의 것으로 바뀌었다. 그 명령이 하는 일이고(main의 것이다), 이 build가 그 scope에 한 것은 없다(test가 그 불변식을 붙든다).

### 찾은 것

1. **main은 장부 없이 시작할 때 `.aeos-tmp` 안의 것을 지운다**(D의 `nq4`: `personal/.aeos-tmp`에 둔 사용자의 내용이 사라졌다). 이 build는 같은 때 통째로 `.aeos-kept`에 옮겨 둔다. 고칠 code는 이 branch에 없다(main의 동작이다): RECOVERY의 "Worker를 옛 build로 되돌린다"와 "Worker의 장부를 버린다"에 **장부 없이 옛 build를 띄우기 전에 `.aeos-tmp`가 없어야 한다**는 것을 적었다.
2. **거절하는 journal 옆의 version 2 장부는 version 3으로 다시 써진다**(I의 `86c0978`·`d02c806` 22 멈춤: 바뀐 것이 `state.json`뿐이고, 그 안에서 version뿐이다). "거절하면 아무것도 다시 쓰지 않는다"에서 벗어나는 한 곳이다. 고치지 않고 test에 붙들었다: 장부를 그대로 두게 고쳐 보았더니(journal을 읽을 수 없으면 올려 쓰지 않는다) journal을 `tree.ownJournal` 밖에서 읽게 되어 7차의 구조 test(`TestR7JournalIsJudgedInOnePlace`)가 막고, 명령이 journal을 이름하지 못하게 된다(version 2의 장부 옆에서 명령은 "Worker를 돌려 장부를 올리라"고 답하는데 Worker는 그 scope에서 아무것도 하지 않는다). 올려 쓴 장부가 있어야 명령이 원인을 말한다. 그 조합은 개발 build만 만들고, RECOVERY (가)는 그 build를 다시 띄우지 않고 맞춰 본 뒤 장부를 버리게 한다. 소유자나 reviewer가 "장부도 그대로"를 요구하면 구조(journal의 판정을 look의 맨 앞으로)를 바꾸는 일이다.
3. **`bound`가 있는 장부(`ea32584`) 옆에 journal이 남아 있어도 journal은 판정되지 않는다**: 장부에서 먼저 거절한다. 아무것도 쓰지 않고 잃지 않았다(38 멈춤). RECOVERY의 "Worker의 장부를 버린다"가 그 장부를 이미 다룬다.
4. **main이 적용하다 멈춘 PC를 올리면 옛 build가 놓았던 경로가 `uncertain`으로 남는다**(B: 많게는 네 경로). 잃는 것은 없고 `config resolve`를 기다린다. RECOVERY에 올리는 절차의 항목으로 적었다.
5. 엔진 쪽 파일에서 고칠 것은 찾지 못했다.

### 실행하지 않은 것

- 교차 실행은 macOS(APFS)의 한 PC에서 한 번이다. Linux에서는 `stored_test.go`가 CI의 package test로 돌 뿐이고 교차 실행은 하지 않았다. **Windows와 NAS(SMB·NFS)에서는 어느 것도 돌리지 않았다**: 이 표는 그곳의 동작을 말하지 않는다.
- 실제 두 Mac에서 build를 바꿔 보는 것은 하지 않았다(driver는 test용 Control Plane을 쓴다).
- main이 쓴 version 1의 장부는 없다(main은 2를 쓴다): version 1은 손으로 만든 장부의 test(`TestARecordOfTheVersionBefore`)다.
- 개발 build의 멈춤은 `a47726a`·`ad319a7`·`ea32584`에서 세 단계마다, `86c0978`·`d02c806`에서 네 단계마다 골랐다. `851c537`·`9a1f65f`와 main, 이 build는 모든 단계다.
- 3행의 내림(main이 version 2·3의 journal을 만난다)과 main에서 `.aeos-kept`의 보류 파일에 `config add`를 하는 것은 돌리지 않았다.

## 리뷰 8차의 수정, Syncer 쪽 (9회차: `851c537` 뒤의 commit, 10회차 리뷰 전)

2026-12-26. Syncer 쪽(Claude Code의 다른 agent) 구현자의 기록이고 독립 검증이 아니다. finding을 닫는 것은 그것을 낸 reviewer다. 엔진 쪽의 기록은 위 절이다. 이 절은 두 묶음이다: 리뷰 8차가 Syncer 쪽에 맡긴 것(`68301c4`–`3d88290`), 그리고 엔진의 9회차(`9a1f65f`)를 합친 뒤 총괄 agent가 맡긴 것(`2223fbc`–`16abeba`). 뒤의 묶음은 소유자의 지시 "Review Efficiency & Defect Prevention v1.1"대로 code를 고친 항목마다 불변식을 먼저 적고 정상·실패·다시 시작·복구의 길에서 test했다.

| commit | 한 일 |
|---|---|
| `68301c4` | `851c537`을 합쳤다(no-ff) |
| `1f7651f` | R5-M6(이어서, medium)·Claude N11: RECOVERY "맞춰 보기"의 네 곳. (가) version 1의 `.aeos-tmp/<i>`는 `changes[i]`의 `after`이고 번호로 안다, `.aeos-tmp/undo`. (나) version 4의 `kept` 줄은 옮기기 앞에 적는다(통째 보관 `…/.aeos-tmp/x` 포함, 한 객체에 여러 줄): 양쪽 끝을 항목마다 본다. (다) 정체는 `<device>:<inode>`이고 `ls -di`는 inode뿐이다(`stat -f '%d:%i'`는 이 PC의 실제 directory로 확인했다. Linux의 `stat -c '%d:%i'`와 Windows의 꼴은 돌려 보지 않았다); `way` 줄과 `step.ways`. (라) 같은 `sum`은 같은 객체도, 옮기기가 일어났다는 것도 증명하지 않는다. 복사본에는 정체가 없으므로 내용은 복사본에서, 정체는 원래 directory에서 읽기만 한다(앞의 글은 "모두 복사본에서"였고 그러면 정체를 견줄 수 없었다) |
| `264a8c0` | Claude N14(low): 정했다 — 거둔 `bound` 칸이 있는 장부는 계속 거절한다(strict한 version 3 reader). `bound`가 있는 개발 build의 장부는 이 build가 읽지 않는다: RECOVERY의 장부를 버리는 절차로 다룬다. `TestR8ARecordWithTheWithdrawnEntryIsNotRead`와 `invalidRecords`의 줄로 고정했다. 고치기 전에도 통과한다: 있는 동작을 고정한 것이고 고친 것이 아니다. 근거와 버린 대안(읽고 버리는 칸)은 ADR-037 "6회차: 승인을 기다리는 것" 7 |
| `3d88290` | Codex 8차 §8(low): `TestR8NoOtherNameForWhatTheChecksGuard`. 리뷰가 적은 세 꼴(표시의 map을 다른 이름·함수·주소로, `Dir`·`Unplaced`를 pointer로, journal 파일의 이름을 정해진 곳 밖에서)을 찾는다. 찾아야 하는 여덟 꼴이 줄로 있다. test뿐이다. 보지 않는 것: 부분으로 지은 파일 이름, 표시를 건네받은 `plan`이 하는 일 |
| `2223fbc` | 엔진의 `9a1f65f`를 합쳤다(no-ff) |
| `7e8a432` | Codex 8차 §7(low): 틀렸다고 보고 고쳤다. 아래 "Codex §7" |
| `37df7ec` | 시작이 실패했는데 journal이 남는 경우의 `put`과 `desk.resolve`. 아래 "남은 journal을 넘기지 않던 두 곳" |
| `a1186cc` | RECOVERY: 표시해 둔 문장을 W4의 기다리는 상태의 절차로 바꾸었다(항목 "윗 directory가 바뀌어 기다리는 경로"), 윗 directory의 규칙을 W1대로 다시 적었다, step의 `unproven`, 변경 없는 journal, version 1 옆의 `journal.log`, 쓰다가 실패한 명령의 말, 옛 build로 되돌리기 전의 조건. 그 항목을 붙드는 test 둘 |
| `230a313` | 변경 없는 journal이 Syncer 쪽의 모든 독자에게 journal인지의 test(`TestR8AJournalOfNoChangeIsAJournalToEveryReader`). 쓴 그대로 통과했다: 고친 것이 없다 |
| `16abeba` | `unresolved`의 말을 기다리지 않던 경로에도 참이게 고쳤다(`37df7ec`의 글은 "기다린다"고 했고, 표시 없는 경로의 `--theirs`에서는 틀렸다: 스스로 찾았다) |

### Codex §7: `started`가 `shared/`에서도 `.aeos-dir`을 읽었다 (`7e8a432`)

묶는 규칙(`ownJournal`/`owns`, ADR-037의 7차 문단 (2))에 대어 보면 틀렸다. 판정은 "`root`가 없으면 표식 `dir`로"인데, 쓰는 쪽이 Worker가 표시하지 않는 directory에서도 그 이름의 파일을 읽어 `dir`에 적었다. `root`가 있는 OS(macOS·Linux·Windows)에서는 `root`가 정하므로 결과가 같다. `root`가 없는 OS에서만 다르다: `shared/`에 남이 둔 `.aeos-dir`이 journal을 묶고, 그 파일이 지워지거나 바뀌면 journal이 거절되어 남는다.

- 불변식: journal을 묶는 것은 system이 주는 identity이거나 Worker가 스스로 쓴 표식뿐이다.
- 지키는 곳: `tree.bind`(`binding.go`) 하나가 머리의 `root`와 `dir`를 쓴다. 표식은 `ledger.marked`(소유자의 scope)일 때만 읽는다.
- 고치기 전의 실패(세 칸): `TestR8AJournalCarriesTheMarkOnlyWhereTheWorkerMarks/shared`("the journal of the shared directory carries a mark the Worker did not write"), `TestR8ASharedJournalIsNotBoundByAFileAtTheMarksName`의 "shared, the file removed"·"shared, the file changed"(journal이 남았다).
- 길: 정상(scope마다 쓰인 머리), 다시 시작과 복구(`root` 없는 journal을 그 파일이 그대로·바뀜·지워짐·새로 생김인 채 이어 한다; `personal/`은 표식이 그대로이면 이어 하고 다르면 거절한다). 실패의 길은 거절되는 `personal/`의 칸이다.
- seam: `root` 없는 journal은 이 PC에서 생기지 않는다. test가 머리에서 `root`를 지운다(파일에 그렇게 적었다). identity가 없는 OS에서 실제로 돌린 것이 아니다.
- 바뀐 기존 test: `review4_test.go`의 `started` 호출에 인자 하나(`false`: 표시하지 않는 tree). 단언은 그대로다. 구조 검사(`r7_struct_test.go`)가 허락하는 곳이 `sync.go started`에서 `binding.go bind`로 바뀌었고, 찾아야 하는 꼴 하나를 더했다.

### 남은 journal을 넘기지 않던 두 곳 (`37df7ec`, `16abeba`)

엔진의 8차 수정(`972baaa`)으로 `started`는 보관을 적은 뒤 실패한 시작의 journal을 남긴다. 적용(`apply`)은 그것을 `stopped`로 넘겼고, `Syncer.put`과 `desk.resolve`는 오류를 그대로 돌려주었다.

| 물은 것 | 본 것 |
|---|---|
| 사용자가 참인 말을 받는가 | 아니었다. flush 오류 한 줄뿐이었고, 남은 journal 때문에 다음 명령이 거절되는 까닭을 말하지 않았다. 이제 `unresolved`가 말한다: 풀리지 않았다, `config status`가 지금의 상태를 보인다, 그 자리에 있던 것은 그대로이거나 `.aeos-kept`에 있다, 남은 것은 Worker가 다음 look에 끝낸다, Worker를 돌리고 다시 한다 |
| 표시·제안·장부가 어긋나는가 | 명령: 어긋나지 않았다(표시는 남고, 장부는 쓰지 않고, `settled`는 쓰기 뒤에만 한다). look의 `put`: 오류가 `errStateReread`를 지니지 않아 look이 쥐고 있던 장부로 이어 갔다(journal이 있는 채). 이제 `stopped`가 장부를 다시 읽고 그렇게 말한다 |
| test가 있는가 | 엔진의 test는 적용의 길만 보았다. 두 길의 test를 더했다 |

- 불변식: journal의 머리를 쓴 실행은 journal을 끝내고 돌아오거나, 복구 하나(`stopped`)를 지나 장부를 다시 읽었다고 말하며 돌아온다.
- 지키는 곳: `tree.begun`(`sync.go`) — 적용, 파일 다시 쓰기, 명령의 `started`.
- 고치기 전의 실패(여섯 칸 모두): "came back with a journal it did not hand to the recovery: the log could not be flushed".
- 길: 실패(disk가 곧 되는 경우: 같은 실행의 복구가 journal을 끝낸다; 계속 실패하는 경우: `apply.not_undone`, journal이 남는다), 그 사이의 다른 명령(거절, 바뀐 것 없음), 다시 시작과 복구(Worker의 시작이 끝낸다), 정상(같은 명령이 푼다). `personal/`과 `shared/`.
- seam: 실패는 journal log의 flush에 넣는 test seam(`logSyncFaults`)과 경계 `note`로 만든다. `put`의 길은 `Syncer.settle`을 직접 부른다: look 안에서는 그 앞의 복구(`keepLeft`)가 남은 staging을 먼저 치우므로, 그 사이에 staging이 생기는 순간을 look으로는 만들 수 없다.

### RECOVERY의 새 항목을 붙드는 것 (`a1186cc`, `230a313`)

| 문장 | test |
|---|---|
| 기다리는 동안: `failed`·`apply.not_undone`, log의 세 줄과 `errorClass` `internal`, `config status`의 `uncertain`, journal의 그 경로 마지막 줄의 `unproven`, 명령의 거절, staging과 journal이 그대로, 게시 없음 | `TestR8WhatAnOperatorSeesOfAPathThatWaitsForItsWay`(directory를 바꾸는 두 가지) |
| 같은 directory를 돌려주면 다음 복구가 스스로 끝내고, 표시는 `config resolve`까지 남는다 | 같은 test |
| 돌려줄 수 없어 사람이 맞추고 journal의 두 파일을 지운 뒤: 남은 staging은 통째로 보관되고, 표시가 장부에 남아 그 경로는 올라가지도 덮어쓰이지도 않는다 | `TestR8AJournalDroppedByHandAfterAPathWaitedLosesNothingStaged` |
| 변경 없는 journal이 남으면: `apply.not_undone`, 명령은 거절, status는 읽힌다, 다음 시작이 끝낸다 | `TestR8AJournalOfNoChangeIsAJournalToEveryReader` |

이 셋은 쓴 그대로 통과했다. 합친 code가 하는 일을 고정한 것이다. 손으로 맞추는 절차 자체(사람이 `id`와 `sum`을 견주는 일)는 test가 아니다: 한 번도 사고에서 써 보지 않은 절차다.

### 엔진의 새 저장물과 Syncer 쪽 (총괄 agent의 항목 5)

- journal을 읽는 곳은 `loadJournal` 하나이고 step의 `unproven`을 아는 형으로 읽는다. 명령은 journal이 있으면 내용을 보지 않고 거절한다. 장부의 loader(`readLedger`)는 journal과 닿지 않는다. 고칠 것이 없었다.
- ADR-037 "6회차: 승인을 기다리는 것" 1의 2026-12-26 추가가 `unproven`, 변경 없는 `kind` `put` journal, version 1 머리의 `journal.log`를 적고 있음을 확인했다. 그 목록에 7을 더했다(N14, 이 확인, `shared/`의 journal에 `dir`가 없어진 것).
- 저장 형식의 변경(journal version 4, 장부 version 3)은 여전히 제안이고 소유자의 승인을 기다린다.

### 남는 것 (수용된 한계가 아니다)

- 다른 `--sync-dir`에서 모든 것을 멈추는 root gate: 승인된 ADR-016 결정 11을 고치는 것이라 소유자의 선택이다. journal 없이 X→Y→X에서 게시하지 않은 지움이 다시 써지는 것이 거기 걸려 있다.
- 범위를 적지 않은 `--theirs`가 `personal/`을 고르는 것: ADR-016 결정 7이 정한 것이라 바꾸지 않았다.
- 마지막 제안의 bundle만 보관한다(`sent.bundle`). 오래 offline이던 PC의 긴 조상 탐색은 재지 않았다.
- `TestR7WindowsSelfFromTheHeldHandle`은 Windows에서만 돌고, 돌린 적이 없다(Windows CI가 필요하다).
- commit message 가운데 `bcc51e7`(합치기)에는 Co-Authored-By 줄이 없고, `883ff76`·`25ede48`·`bd3202f`의 그 줄은 다른 model 이름이다(그때의 harness 안내대로 적었다). amend는 금지라 여기 적는다.

### 실행한 명령과 결과 (macOS arm64, 구현한 agent의 실행: 독립 검증이 아니다)

`3d88290`에서:

| 명령 | 결과 |
|---|---|
| `go test ./internal/worker/configsync/ -count=1` | ok, 401.6 s |
| `go test -race ./internal/worker/configsync/ -count=1` | **exit 1**, 727.6 s(끝날 때 load average 30–44). DATA RACE 없음. 시계로 재는 test 하나: `TestTheProductsPaceAcrossTwoPCs`의 한 줄이 27.85 s(상한 27.6 s) |
| 그 test만 `-race -count=1`로 다시 | ok, 36.7 s |
| `go test ./cmd/worker/ -count=1`, `go vet`(darwin·linux·windows·freebsd) | ok, exit 0 |

이 PC에서는 `3d88290`의 `-race` package가 한 번에 통과한 실행을 얻지 못했다. 총괄 agent가 두 번째 Mac에서 돌린 결과는 그 agent의 기록에 있다(이 절의 것이 아니다).

`16abeba`(code의 마지막 commit)에서. 총괄 agent의 지시대로 package 전체와 `-race` package는 이 PC에서 돌리지 않았다(부하가 높다): 그 둘은 이 표에 없고, 이 head에 대해 통과했다고 적지 않는다.

| 명령 | 결과 |
|---|---|
| `gofmt -l internal/worker cmd/worker` | 출력 없음 |
| `go vet ./internal/worker/configsync/ ./cmd/worker/` × `GOOS` darwin·linux·windows·freebsd | 넷 모두 exit 0 |
| `go test ./internal/worker/configsync/ -count=1 -run 'TestR8\|TestR7\|TestR6CodexH1\|TestR4\|TestTheWayInvariants\|TestAPathThatWaitsForItsWay\|TestR6S2\|TestR6S5\|TestR5S\|Resolve'` | ok(top-level test 91개) |
| `go test ./cmd/worker/ -count=1` | ok |
| `python3 scripts/validate_bundle.py` | PASS (기록의 commit에서) |
| `git diff --check 9a1f65f..HEAD`, 사적인 것의 검사(`git diff 9a1f65f..HEAD`의 더한 줄과 commit message에서 홈 경로·계정·host·주소·scratch 경로) | 깨끗, 없음 (기록의 commit에서) |

mutation은 따로 돌리지 않았다: `7e8a432`와 `37df7ec`의 test가 고치기 전에 실패한 것이 그 고침을 되돌린 mutation과 같다. 그 밖의 mutation(예: `ledger.marked`의 조건을 뒤집기)은 하지 않았다.

## 리뷰 7차의 수정, 엔진 쪽 (8회차: `ea32584` 뒤의 commit, 9회차 리뷰 전)

2026-12-25. 리뷰 7차는 `ea32584`(CI 다섯 job 통과)를 보았다. Codex CLI는 FAIL(새 high 둘 R7-H1·R7-H2, medium R7-M1과 이어진 medium 넷). 새 문맥 Claude는 소유자의 답을 기다리는 행 밖의 finding을 모두 닫았고 low N9·N10만 냈다. 이 절은 엔진 쪽(Claude Code의 agent) 구현자의 기록이고 독립 검증이 아니다. finding을 닫는 것은 그것을 낸 reviewer다. **R7-H1, R7-H2, N9, N10은 이 절에서 다루지 않았다**: 총괄 agent가 그 묶음(journal의 directory 묶음)을 따로 설계해 Syncer 쪽에 맡겼다. 그래서 아래 "열린 것"에 남는다.

| commit | 한 일 |
|---|---|
| `492bee9` | R7-M1과 R5-M2(이어서)의 재현 다섯, 고치기 전 |
| `f628396` | 고침: Worker가 그 적용에서 만들거나 지운 directory를 identity로 안다(`owndirs.go`) |
| `4fca7e3` | R5-M1(이어서)의 재현: version 1의 journal, 고치기 전 |
| `9342088` | 고침: staging directory를 통째로 남기는 일마다 기록하거나 내린다 |
| `167fac9` | R5-M5(이어서): matrix의 판정이 받아들이던 틀린 결과 셋의 test, 고치기 전 |
| `dd9b89a` | 판정 고침: 적고 하지 않은 옮기기(`unmade`)를 작업과 기록으로 가른다 |
| `6e63d6e` | 이 회차 엔진 쪽의 기록 |
| `bcc51e7` (Syncer 쪽) | `ea32584`를 합침(--no-ff. message에 Co-Authored-By 줄이 없다: git의 기본 message, amend 금지라 그대로) |
| `22c1d5a`, `d820682` (Syncer 쪽) | R5-M4 이어서: `pack.invalid`는 검증된 inflate 뒤에 닿은 git의 진단과 줄 전체가 맞을 때만 |
| `de8c0d6` (Syncer 쪽) | R5-M6 이어서(문서): RECOVERY 4a와 journal 읽기 |
| `747bac6` (Syncer 쪽) | R7-H1: journal의 판정 한 곳(`binding.go`의 `ownJournal`, 순수 함수 `owns`), `takeUp`과 멈춘 look의 갈래가 함께 쓴다. journal 머리의 `dir` |
| `8e7f51a` (Syncer 쪽) | `rebind`는 journal이 있으면 하지 않는다(`errUnfinished`) |
| `1cf52a9` (Syncer 쪽) | R7-H2: 표시마다 찾은 directory(`conflict.In`, `markUncertain`, `sees(found, in)`), `resolve`는 그 directory에서만(`foundHere`). `Bound`·`bindTo`·`boundHere` 지움 |
| `883ff76` (Syncer 쪽) | N10: Windows의 `self()`를 Worker가 연 handle에서 읽는다(`dirIdentity(*os.File)`) |
| `25ede48` (Syncer 쪽) | RECOVERY "journal이 다른 directory의 것이다"를 다시 씀, 충돌 5항, resolve 도움말 |
| `bd3202f` (Syncer 쪽) | test 하나 더(`TestR7H1StalledLookInACopyWithTheMark`) |
| `2ea1eab` | Syncer 쪽 `bd3202f`를 합침(--no-ff). 글의 충돌 없음. 뜻의 충돌 하나: `dirIdentity`가 이름 대신 연 directory를 받게 되어, 엔진의 `dirID`(Windows)가 root를 통해 열고 본 directory인지 확인한 handle로 부른다 |

| finding | code | test | 고치기 전의 실패 |
|---|---|---|---|
| R7-M1 (medium, 6회차 고침의 회귀) {d/a/x.md} 다음 {d/a/y.md, d/b.md}로 가는 revision이 적용되지 않는다: 6회차의 `remade`는 d/a만 기억해 d/b.md가 d의 옛 identity와 견주어졌다 | `remade`와 `sameDir`를 지우고 하나로: `prepare`가 경로의 윗 directory마다 identity를 step에 적고(`ways`), Worker가 이 적용에서 만들거나 지운 directory는 그때마다 log에 적는다(`record.Way`, `journal.Dirs`). 지나는 directory는 본 것이거나 Worker가 만든 것이어야 하고(`ours`), 없어진 단계는 Worker가 지운 곳에서만 다시 만든다(`makeWay`). 모든 단계다 | `TestR7CodexM1ANestedDirectoryEmptiedAndFilledAgainIsApplied` | 보았다 (`492bee9`: "not applied … apply.changed_meanwhile") |
| R5-M2 이어서 (medium) Codex의 넷: 새 파일의 `place`에서 d를 치우고 빈 d를 만들면 정리가 그것을 지운다. 지움의 `after`와 `held`에서 같게 하면 바꾼 d가 지워지고 revision은 적용으로 적힌다. 새 파일의 맞바꾸기에서 새 윗 directory를 치우면 Worker가 다시 만들고 성공으로 적는다. give·untake·unplace·withdraw도 윗 directory를 견주어야 한다 | 같은 고침. 빈 directory 지우기(`clearWay`)는 Worker의 것만 지우고, 아닌 것을 만나면 `apply.changed_meanwhile`. 취소와 거절된 판정의 정리도 Worker가 만든 것만 지운다. 되돌리기(untake, give)는 전의 것을 그 경로에 지금 있는 directory에 둔다(그 경로의 전 상태). 없어진 directory가 Worker가 지운 것이 아니면 다시 만들지 않고, 꺼낸 것을 남기고 그 경로를 불확실로 둔다. unplace·withdraw는 남의 directory 안의 Worker의 파일을 사용자의 것으로 본다. log를 쓸 수 없는 동안은 directory를 만들지도 지우지도 않는다 | `TestR7CodexM2ALaterParentSubstitutionIsNoActOfTheWorker`(네 줄: 새 파일 `place`, 지움 `after`, 지움 `held`, 새 파일 맞바꾸기에서 치움) | 보았다 (`492bee9`: 셋은 "recorded as applied", 하나는 "the directory the user made is gone or another (inode 0…)") |
| R5-M1 이어서 (medium) version 1의 journal을 `.aeos-tmp/0`에 staged 파일이 남은 채 이어 하면 staging이 `.aeos-kept`에 남지만, 내리는 목록은 "."뿐이다(`resume`이 `conclude`의 기록 hook보다 먼저 치운다) | 남긴 이름을 journal에 적는 hook을 `conclude`가 아니라 placer를 만들 때 단다(`newPlacer`, `begin`과 `resume`). 그래서 `resume`·`recheck`·`clean`의 모든 남기기가 쓰기 전에 기록되고 끝이 내린다. journal이 없는 길(`sweep`을 placer 없이)은 그 자리에서 내린다 | `TestR7CodexM1AVersionOneJournalFlushesWhatItKept`, `TestR7AStagingDirectoryKeptWithoutAJournalIsFlushed` | 보았다 (`4fca7e3`: 내린 directory `["."]`). journal 없는 길의 test는 `9342088`의 `placement.go`를 그 전 commit의 것으로 바꾸어 실패를 보았다. `flushdir` 경계의 seam(`fault`)이 있어야 둘 다 실패할 수 있다 |
| R5-M5 이어서 (medium) 판정의 `unmade` 예외가 셋을 받아들였다: (가) 바꾸기·새 파일, journal hook에서 rename 저장 뒤 옮기기 직전의 멈춤에 더한 표시, (나) 지움, journal hook에서 지운 뒤 옮기기 직전의 죽음에서 뺀 표시(두 끝이 다 비었다), (다) 맞바꾸기 직전 staging을 바꾼 칸(결정 28)의 장부를 revision으로 바꾼 것 | `matrix_test.go`: `unmade`는 경로의 파일을 staging으로 꺼내는 옮기기(지움, 새 파일의 되돌리기)가 적히고 아직 하지 않은 채 멈춘 때만이다: 놓는 옮기기는 staged 파일이 옮기기까지 제 이름에 있어 journal이 가른다. 더한 확인 둘: 그런 옮기기의 기록이 쓰인 뒤 process가 죽고 사용자가 파일을 지웠으면 표시가 있어야 한다(기록이 그 경로에 아무것도 없다고 말하면 빼고). 옮기기가 경로에 둔 것이 Worker가 만든 것이 아니었거나(결정 28) 옮긴 직후 사용자가 바꾸었으면 revision은 적용으로 적히지 않는다 | `TestTheMatrixRejectsAMarkWhereAMoveRecordedWasFoundNotMade`(바꾸기·새 파일 × 멈춤·죽음), `TestTheMatrixRejectsNoMarkWhereNeitherEndOfAMoveHoldsAnything`, `TestTheMatrixRejectsARevisionRecordedAppliedAfterOwnerDecision28` | 보았다 (`167fac9`: 다섯 모두 "… is accepted") |

reviewer가 말한 (나)의 칸은 "멈춤"이었지만, 옮기기 직전에 오류로 돌아오는 멈춤에서는 그 run이 옮기기를 하지 않았음을 알아 표시가 필요 없다(엔진도 하지 않는다). 그래서 그 test는 process의 죽음으로 했다.

판정을 고치는 동안 matrix가 거절한 것(모두 판정 쪽이었고 엔진은 바꾸지 않았다): 첫 판에서 새 파일의 되돌리기에서 사용자가 지운 25칸(기록이 그 경로에 아무것도 없다고 말해 두 읽기가 다 맞다), 둘째 판에서 지우기의 13칸(journal hook 자리의 죽음은 그 기록 전이다. 오류로 돌아온 멈춤은 그 run이 안다). `unmade`를 표시의 조건에서 뺀 판정(mutation)은 35칸을 거절하고 모두 지우기다: 6회차에 그 예외를 넣게 한 진짜 칸과 같은 수다.

### 6회차 기록 가운데 R7-H1이 틀렸다고 보인 것 (Codex §9)

- 6회차 절의 "사용자가 보는 것 (R6-H1)"과 RECOVERY.md 97행: 다른 directory의 journal은 이어 하지 않는다고 적었다. R7-H1은 멈춘 look의 갈래가 그 묶음을 지나친다는 것을 보였다. 그 말은 R7-H1의 고침(Syncer 쪽)까지 **닫힌 것이 아니다**. RECOVERY.md는 Syncer 쪽의 파일이라 이 회차에 고치지 않았다. (합친 뒤: Syncer 쪽 `747bac6`이 고치고 `25ede48`이 RECOVERY의 그 절을 다시 썼다. 6회차 절의 문단에 바로잡는 말을 붙였다.)
- 같은 절의 "(`config status`도 그 실패)"는 틀렸다: `config status`(`ReadStatus`)는 장부만 읽는다. journal을 이어 하지 못한 look의 실패는 장부에 쓰이지 않으므로 status에 나오지 않고, 그 look의 log에만 있다. 장부에 남는 거절(`refused`)과 그 look만의 실패는 다르다.

### 남는 것 (수용된 한계가 아니다)

- ADR-037 "남는 한계" 17(2026-12-25 추가): Worker의 directory 기록은 쓴 직후 내리지 않는다(그 사이의 멈춤은 빈 directory가 남거나 그 경로가 실패·대기가 되는 쪽이다). 빈 directory를 지우는 호출은 이름에 한다(행 12의 종류). identity를 다시 쓰는 file system. identity가 없는 OS.
- Claude N6 Y15(`conclude`가 남은 `Save`에서 끝내기를 거절하는 곳)는 여전히 하지 않았다: 새 seam이 있어야 한다.
- R7-H1, R7-H2, N9, N10: Syncer 쪽이 고쳤다(위 표, 그 쪽의 test와 mutation은 그 쪽의 보고). 이 절의 앞 문단은 합치기 전에 쓴 것이다. 고친 것도 reviewer가 닫기 전에는 닫힌 것이 아니다.
- 설계로 열어 둔 것(2026-12-25 추가, 합친 뒤): (가) journal 없이 X→Y→X(다른 directory로 갔다가 돌아옴)에서 X에서 아직 게시하지 않은 지움이 다시 써진다. ADR-016 결정 11이 두 번 다시 묶기 때문이다. 소유자의 선택지는 다른 `--sync-dir`면 모든 것을 멈추는 root gate이고, 승인된 결정 11을 고치는 일이라 정해지지 않았다. (나) N9, journal이 기다리는 동안 다시 mount해 device 번호가 바뀐 경우: Worker는 멈추고(fail-safe) 사람이 RECOVERY의 절차로 맞춘다. (다) identity가 없는 OS에서 `shared/`는 directory에 묶이지 않는다(`--theirs`의 내용 확인만).

### 제품 code의 줄

package의 `_test.go`가 아닌 `.go` 전부, `wc -l`과 빈 줄·주석만인 줄을 뺀 것. `ea32584`: 11,386줄, 8,039줄(Codex가 센 것과 같다). `9342088`(이 절의 마지막 제품 code, `dd9b89a`와 같다): 11,698줄, 8,241줄. 는 것은 `owndirs.go`(225줄)이고, `placement.go`에서 `remade`·`sameDir`와 한 단계짜리 확인이 빠졌다.

### 실행한 명령과 결과 (code `dd9b89a`, macOS arm64, 구현한 agent의 실행: 독립 검증이 아니다)

| 명령 | 결과 |
|---|---|
| 재현마다 `go test -count=1 -run <그 test> ./internal/worker/configsync/`, 고치기 전의 commit에서 | 모두 FAIL(위 표의 message) |
| `go test -count=1 -timeout 60m ./internal/worker/configsync/`, ownDirs의 첫 판(`f628396` 전의 작업 tree) | FAIL 620 s: matrix 101칸, 모두 되돌리기가 Worker의 것으로 보지 않은 directory를 거절해 남긴 표시. 되돌리기가 그 경로의 지금 directory에 두게 하고(위) log를 쓸 수 없을 때 directory를 바꾸지 않게 한 뒤 |
| 같은 것, `f628396`의 tree(아직 고치지 않은 재현을 뺀 실행) | ok 521.5 s |
| `go test -count=1 -timeout 60m -run 'TestPlacementInterleavings\|TestTheMatrix' -v` (`dd9b89a`) | ok 202 s: 24,879칸을 세고 10,159칸은 한 일이 없는 칸 |
| 같은 matrix, `unmade`를 표시의 조건에서 뺀 overlay | FAIL 122 s: 35칸, 모두 지우기 |
| `gofmt -l internal cmd`, `go vet ./internal/worker/... ./cmd/worker/...`(darwin, linux, windows, freebsd), `git diff --check ea32584..HEAD` | 깨끗, exit 0 |
| `go test -race -count=1 -timeout 90m ./internal/worker/configsync/` | exit 1, 637 s (load 15–46), DATA RACE 없음: `TestAPublicationOnAMovedHeadIsTriedAgainSoon/another_PC_published_three_times_in_a_row`("a.md went 11.01 s after the first attempt began"). 홀로 다시(`-race`, load 26–28): ok 15.3 s, 그 줄 3.58 s. 게시의 시간 test이고 이 절이 바꾼 곳을 지나지 않는다 |
| `go test -count=1 -timeout 60m ./internal/worker/... ./cmd/worker/...` | exit 0, 722 s |
| `make check` | 첫 실행 exit 2, 612 s (load 59–85): configsync가 `go test`의 기본 10분 한도에 걸렸다(그때 `TestPlacementInterleavings`가 7분 15초째). 홀로 다시(load 8–18): exit 0, 538 s (configsync ok 402.6 s) |
| `make test-integration` | exit 0, 1730 s (gatesmoke ok 130.2 s; configsync ok 420.6 s) |
| 사적인 것의 검사(`git diff ea32584..HEAD`와 commit message에서 홈 경로·계정·host·주소·scratch 경로) | 없음 |
| `python3 scripts/validate_bundle.py` | PASS |

### 합친 head에서 (code `2ea1eab`, 기록 `06ab43b`, macOS arm64, 구현한 agent의 실행)

| 명령 | 결과 |
|---|---|
| `gofmt -l internal cmd`, `go vet ./internal/worker/... ./cmd/worker/...`(darwin, linux, windows, freebsd), `git diff --check ea32584..HEAD` | 깨끗, exit 0. 합칠 때 windows의 vet이 처음에 실패했다(위 `2ea1eab`의 뜻의 충돌) |
| `go test -count=1 -timeout 60m ./internal/worker/configsync/` | exit 0, 401 s |
| `go test -race -count=1 -timeout 90m ./internal/worker/configsync/` | exit 0, 610 s (load 27–39), DATA RACE 없음 |
| `go test -count=1 -timeout 60m ./internal/worker/... ./cmd/worker/...` | exit 0, 405 s |
| `make check` | exit 0, 567 s |
| `make test-integration` | exit 0, 1342 s (gatesmoke ok, configsync ok) |
| 사적인 것의 검사(`git diff ea32584..HEAD`와 commit message), `python3 scripts/validate_bundle.py` | 없음, PASS |

Windows의 test(`TestR7WindowsSelfFromTheHeldHandle`)와 Windows에서의 `dirID`는 이 PC에서 돌지 않는다(vet만): Windows CI가 필요하다.

## 리뷰 6차의 수정 (7회차: `ad319a7` 뒤의 commit, 8회차 리뷰 전)

2026-12-25. 리뷰 6차는 `ad319a7`(CI run 51765112570, 다섯 job 통과)을 보았다. Codex CLI는 FAIL(새 high 둘, 이어진 medium 셋), 새 문맥 Claude는 소유자의 답을 기다리는 행 밖의 high·medium이 없고 low만이다. 이 절은 구현한 쪽(엔진, Claude Code의 agent)의 기록이고 독립 검증이 아니다: 아래의 "고쳤다"는 구현자의 말이고, finding을 닫는 것은 그것을 낸 reviewer다. reviewer가 쓴 test 파일은 지워져 있어 재현은 reviewer가 적은 걸음대로 새로 썼다.

| commit | 한 일 |
|---|---|
| `1f09751` | R6-H1의 재현, 고치기 전 |
| `db111c7` | R6-H1 고침: journal은 그 scope directory의 identity(`root`)를 지니고, 다른 directory에서는 이어 하지 않는다 |
| `ccfd234` | R6-H2의 재현(멈춤 없이, 멈추고 다시 시작), 고치기 전 |
| `7ecf815` | R6-H2 고침: 검증한 놓기는 그 `Unplaced`를 적용을 적는 같은 기록에서 지운다(복구도) |
| `ba4c05b` | R5-M2(이어서)의 재현 넷, 고치기 전 |
| `9d6c40b` | R5-M2 고침: 옮기기와 취소의 빈 directory 지우기가 본 directory를 지난다 |
| `cfc63db` | R5-M1(이어서)의 재현, 고치기 전 |
| `31b4f37` | R5-M1 고침: 보관 directory를 journal에 적고, 끝이 journal이 이름한 것을 모두 내린다 |
| `23d57c9` | `9d6c40b`가 만든 회귀의 재현(한 revision이 비우고 다시 채운 directory), 고치기 전 |
| `b32142e` | 그 고침: Worker가 그 run에서 다시 만든 directory는 그것이 지나는 directory다 |
| `4ca4eba` | R5-M5(이어서): matrix의 판정이 받아들이던 틀린 결과 둘의 test, 고치기 전 |
| `ed0d666` | 판정 고침, 죽은 칸에도 복구의 행동을 넣는다 |
| `aa9055d` | Claude N6의 Y14 test |
| `e815a73` | Codex §8의 단순화(쓰지 않던 field·wrapper·index), `errStateReread`의 주석 |
| `8957992` (Syncer 쪽) | R5-H7B 이어서: 기다리는 경로가 지닌다고 장부가 말하는 것을 찾은 directory에 묶는다(`bound`, `shared/`), `resolve`가 그 directory에서만 한다 (2026-12-25 추가, 리뷰 7차 뒤: Syncer 쪽 `1cf52a9`가 바꾸었다. `bound`·`bindTo`·`boundHere`를 지웠고, 표시마다 찾은 directory(`in`)를 지닌다.) |
| `6fb5c3d` (Syncer 쪽) | R5-M4 이어서: git이 그 pack의 데이터가 나쁘다고 말할 때만 거절한다(`badBytes`) |
| `b568ad5` (Syncer 쪽) | R5-M6 이어서(문서): RECOVERY의 맞춰 보기가 journal version마다의 꼴과 답을 받지 못한 제안 하나하나를 본다 |
| `9bbd3e2` (Syncer 쪽) | Codex §9: `--mine`이 보류된 파일은 `config add` 뒤에야 올라간다고 말한다 |
| `f30f9ca` (Syncer 쪽) | Claude N3, Codex §5: 지금 그대로 통과하는 특성 test 둘(고친 것 없음) |
| `45406c4` (Syncer 쪽) | 따르는 것도 표시도 없는 `shared/` 장부는 묶으려고 쓰지 않는다(`TestOneProcessAtATime`의 회귀) |
| `0c73510` | Syncer 쪽 `45406c4`를 합침(--no-ff). RECOVERY.md의 겹친 두 곳은 Syncer 쪽의 글(이 branch는 `ad319a7` 뒤 그 파일을 바꾸지 않았다) |
| `46af33b` | `personal/`의 묶음의 재현, 고치기 전 |
| `1ed3754` | `survey`가 `personal/` 장부를 본 directory에 묶는다(`bindTo`를 `sees` 바로 뒤, 찾은 것과 같은 저장) (2026-12-25 추가, 리뷰 7차 뒤: Syncer 쪽 `1cf52a9`가 바꾸었다. `bound`·`bindTo`·`boundHere`를 지웠고, 표시마다 찾은 directory(`in`)를 지닌다.) |
| `0f7d5a2` | RECOVERY: directory가 맞지 않아 남은 journal(R6-H1). 총괄 agent의 허락으로 합친 뒤 따로 더했다 |

| finding | 찾은 이 | code | test | 고치기 전의 실패 |
|---|---|---|---|---|
| R6-H1 (high) 끝나지 않은 journal이 다른 sync directory에서 이어져(같은 state directory, 다른 `--sync-dir`), 그 directory에 쓰고 장부를 거기서 쓴다 | Codex 6차 | journal 머리의 `root`(`tree.started`가 `tree.self()`로 적는다). `takeUp`은 그것이 지금의 directory의 identity가 아니면 `errOtherDirectory`: 아무것도 하지 않고(되돌리기·정리·끝내기 없음) journal을 두며, `follow`가 그 scope를 `apply.not_undone`으로 멈춘다(그 look에서 그 scope의 장부를 쓰는 일이 없다). identity는 unix에서 device:inode(그 tree의 handle에서), Windows에서 volume serial:file index(`self_windows.go`, `x/sys/windows`), 그 밖의 OS에서는 비어 있다(묶지 않는다) | `TestR6CodexH1AJournalIsTakenUpOnlyInItsOwnDirectory` | 보았다 (`1f09751`: "the journal of the first directory was taken up in another") |
| R6-H2 (high) 놓지 못했던 파일(`Unplaced`)을 놓고 검증한 뒤 사용자가 지우면, 다음 look이 그것을 다시 쓴다 | Codex 6차 | `conclude`의 `retire`: 놓기 journal에서 `Placed`가 있고 불확실도 의심도 아닌 경로의 `Unplaced`를 지운다. 적용을 적는 기록과 같은 장부 쓰기이고, 복구의 끝도 `conclude`이므로 같다 | `TestR6CodexH2ARemovalAfterAVerifiedPlacementStands`(두 줄) | 보았다 (`ccfd234`: 멈춤 없이 "still never placed: map[a.md:true]", 멈추고 다시 시작 "a.md was written again") |
| R5-M2 이어서 (medium; Claude N2와 같은 점) 성공한 옮기기(새 파일, 지움, 바꾸기)와 취소의 빈 directory 지우기가 본 뒤 바뀐 윗 directory를 지난다 | Codex 6차, Claude 6차 N2 | `prepare`가 모든 종류에서 윗 directory의 identity를 붙들기 전에 읽고 `place` 경계 뒤에 다시 본다. 옮기기는 `tree.through(pr.dir)`로 하고, unix의 `tree.move`가 옮기기 직전에 그 directory handle의 identity를 견준다(다르면 `apply.changed_meanwhile`). 취소는 같은 directory일 때만 빈 directory를 지운다(`sameDir`). 다른 OS에서는 옮기는 순간에 보지 않는다 | `TestR6CodexM2AMoveGoesThroughTheDirectoryLookedAt`(세 줄), `TestR6CodexM2CancellingLeavesADirectoryThatIsNotTheOneMade`, `TestR6CodexM2ADirectoryEmptiedAndFilledAgainIsApplied` | 보았다 (`ba4c05b`: 셋 다 "recorded as applied through another directory", 취소 "the directory the user made is gone") |
| 위 고침의 회귀 | package 실행(구현자) | `9d6c40b` 뒤 한 revision이 directory의 마지막 파일을 지우고 새 파일 둘을 넣으면 둘째가 `apply.changed_meanwhile`이었다(`TestMoreContentThanARevisionHolds`, `TestMoreFilesThanARevisionHolds`가 실패). `putNew`는 그 run에서 다시 만든 directory의 identity를 경로별로 기억하고 같은 directory면 그것을 지난다 | `TestR6CodexM2ADirectoryEmptiedAndFilledAgainIsApplied` | 보았다 (`23d57c9`: "not applied: … Reason:apply.changed_meanwhile") |
| R5-M1 이어서 (medium) 끝의 `.aeos-kept` 목록이 메모리에만 있어, 그것을 내리기 전에 멈추면 다음 끝이 내리지 않는다 | Codex 6차 | 보관 directory마다 옮기기 전에 `kept` 기록(`record.Kept`)을 log에 쓰고 flush한다. `replay`가 그것을 `journal.Kept`로 모으고, `conclude`의 `flushDirs`가 그것을 모두 내린다 | `TestR6CodexM1WhatWasKeptIsFlushedAfterAStop` | 보았다 (`cfc63db`: 내린 directory가 `["." ".aeos-tmp" "." "."]`, `.aeos-kept/…` 없음). 첫 `flushdir`에서 죽는 seam(`fault`)이 있어야 실패할 수 있다 |
| R5-M5 이어서 (medium) matrix의 판정이 틀린 결과 둘을 받아들였다: 늦은 죽음 뒤 제자리에 바르게 둔 저장에 붙은 까닭 없는 표시, 결정 28의 불일치 뒤 전의 파일을 되돌리고 표시를 지운 것 | Codex 6차 §3 | `matrix_test.go`: (가) `nothing`이 칸의 `acted`를 바꾸지 않고 그 판정에서만 없는 행동으로 본다. (나) 멈춘 칸의 표시는 Worker의 옮기기가 늦은 사용자의 행동을 밀어냈거나(`displaced`), 옮긴 뒤 읽기 전에 사용자가 바꿨거나(`unread`), 늦은 행동 뒤 적고 하지 않은 옮기기에서 멈췄거나(`unmade`: 꺼내기는 어느 쪽이든 staging에 아무것도 남기지 않아 journal이 순서를 가를 수 없다), staging에 무엇을 한 칸에서만 받아들인다. (다) 밖의 행동이 staging에 만든 객체가 옮기기로 경로에 가고 그 뒤 아무도 그 경로에서 행동하지 않았으면 그것이 표시와 함께 남아야 한다(결정 28). `decided28`의 staging 면제는 그대로다: 놓은 직후 staging에 남은 밀려난 저장은 정당하다. 죽은 칸에도 멈춘 칸처럼 복구의 모든 경계에 행동을 넣는다(작은 변경이었다: 한 줄) | `TestTheMatrixRejectsAMarkOnASaveNothingDisplacedAfterACrash`, `TestTheMatrixRejectsAnOutcomeOwnerDecision28Declined` | 보았다 (`4ca4eba`: 둘 다 "… is accepted") |
| R5-H7B 이어서, `personal/` (high의 이어짐) Syncer 쪽이 `shared/`에 둔 묶음을 `personal/`에도 | Codex 6차, Syncer 쪽의 요청 | `survey`가 `bindTo`를 부른다 (2026-12-25 추가: `1cf52a9` 뒤 이 test는 `uncertain.a.md.in`을 본다. 같은 동작이다) | `TestThePersonalRecordIsBoundToTheDirectoryLookedAt`(새로 만든 `personal/`에 표식과 같은 내용을 복사해 넣어도 다른 directory다) | 보았다 (`46af33b`: "the look did not bind the personal record to its directory") |
| N6 Y14 (low, test의 빈 곳) `settleAll`이 실패하면 표시를 하지 않아도 test가 통과했다 | Claude 6차 | 바꾸지 않았다 | `TestAFailedSettlingMarksWhatItFoundUncertain`(장부를 journal의 `Uncertain`과 견준다: 어느 줄이 불확실인지는 정하지 않는다) | mutation(`sync.go`의 `errors.Join(err, mark(…))`를 `err`로, overlay)에서 실패("a.md is uncertain in the journal and not marked in the ledger"), 없이 통과 |
| N6 Y15 (low, test의 빈 곳) `conclude`가 남은 `Save`가 있을 때 끝내기를 거절하는 곳 | Claude 6차 | 하지 않았다: 그곳에 닿으려면 `Save`가 남은 채 `conclude`를 부르는 seam이 새로 있어야 한다(싼 test가 아니다) | — | — |

중간의 판정 실행(`ed0d666`의 (나)에 `unmade`가 없던 판정)에서 matrix는 35칸을 거절했다. 모두 지우기 작업에서 "적고 하지 않은 꺼내기 + 사용자의 지움·저장 + 멈춤·죽음"이었다: 꺼내기가 됐는지 안 됐는지 두 끝에서 가를 수 없어(지웠으면 두 끝이 다 비었다) 표시가 맞다. 엔진을 고칠 것이 아니라 판정이 그 칸을 몰랐다. 그래서 (나)에 `unmade`를 넣었다.

Codex §6의 matrix 한계 2(옮긴 직후 staging의 바꿔치기는 Q-A의 답까지 넣지 않는다)와 3(윗 directory를 바꾸는 행동이 칸에 없다)은 그대로다. 3은 이름한 test가 본다(위 R5-M2의 넷).

### 사용자가 보는 것 (R6-H1)과 runbook이 말해야 하는 것

같은 state directory로 다른 `--sync-dir`을 주어 Worker를 띄우면, 끝나지 않은 journal이 있는 scope는 look마다 "a scope was not followed this time" log와 함께 `apply.not_undone`으로 보고되고(`config status`도 그 실패), 그 directory에는 아무것도 쓰이지 않으며 장부도 쓰이지 않는다. 원래 directory를 다시 주면 다음 look이 journal을 이어 끝낸다. RECOVERY.md(Syncer 쪽의 파일)가 말해야 하는 것: 원래 directory를 돌려주거나, 그럴 수 없으면 journal을 손으로 다룬다(그 절차는 RECOVERY의 거절된 journal의 것). 그 글은 합친 뒤 `0f7d5a2`로 RECOVERY.md의 "journal이 남았다, 거절되었다"에 더했다(그 파일의 나머지는 Syncer 쪽의 것이다). 명령은 그동안 `an application did not end`로 거절한다. (2026-12-25 추가, 리뷰 7차 뒤: 이 문단의 "아무것도 쓰이지 않으며"는 맞지 않았다. 바르게는: journal을 판정하기 전에 그 scope의 장부·journal과 scope directory 안의 것은 쓰이지 않는다. 다만 없는 scope directory를 만드는 `realDir`(mount되지 않은 자리에도), `where.json`, 옛 version 장부를 앞으로 옮겨 쓰는 저장은 그 판정보다 앞선다. 멈춘 look의 갈래가 판정을 지나친 것은 R7-H1이었고 Syncer 쪽 `747bac6`이 고쳤다. RECOVERY의 그 절은 `25ede48`이 다시 썼다.)

### 실행한 명령과 결과 (code `e815a73`)

| 명령 | 결과 |
|---|---|
| 재현마다 `go test -count=1 -run <그 test> ./internal/worker/configsync/`, 고치기 전의 commit에서 | 모두 FAIL(위 표의 message) |
| `go test -count=1 -run '^TestPlacementInterleavings$' -v` (`ed0d666`의 판정에서 `unmade` 없이, 중간) | FAIL 504 s: 35칸(위) |
| 같은 것, `ed0d666` | ok 345.7 s: 24,879칸을 세고 10,159칸은 한 일이 없는 칸 |
| `go test -count=1 -timeout 60m ./internal/worker/configsync/` (`31b4f37`의 tree, 회귀 고치기 전) | FAIL 701 s: `TestMoreContentThanARevisionHolds`, `TestMoreFilesThanARevisionHolds`. 홀로 다시: `TestMoreContent…` FAIL(같은 message), `TestMoreFiles…` ok — 시계가 아니라 위 회귀였다 |
| `go test -count=1 -timeout 60m ./internal/worker/configsync/` (`e815a73`) | ok 699 s |
| 합친 뒤의 head `1ed3754`(code)·`0f7d5a2`에서: `gofmt -l internal cmd`, `go vet ./internal/worker/... ./cmd/worker/...`(darwin, linux, windows, freebsd), `git diff --check ad319a7..HEAD` | 깨끗, exit 0 |
| `go test -race -count=1 -timeout 90m ./internal/worker/configsync/` | exit 0, 561 s (load 23–30), DATA RACE 없음 |
| `go test -count=1 -timeout 60m ./internal/worker/... ./cmd/worker/...` | exit 0, 393 s |
| `make check` | exit 0, 541 s |
| `make test-integration` | exit 0, 1364 s (gatesmoke ok 130.3 s; configsync ok 399.1 s) |
| 사적인 것의 검사(`git diff ad319a7..HEAD`에서 홈 경로·계정·host·주소·scratch 경로) | 없음 |

Syncer 쪽이 `45406c4`에서 돌린 것(그 보고): package exit 0 443 s, `-race` package exit 0 618 s(DATA RACE 없음), worker tests exit 0. `f30f9ca`의 첫 실행에서 `TestOneProcessAtATime`이 실패했고 `45406c4`가 고쳤다.

## 출시 전 점검의 수정 (6회차: `41885c7` 뒤의 commit, 7회차 리뷰 전)

2026-12-25. `41885c7`(CI의 다섯 job 통과)에 대해 리뷰 전 실패 시나리오 점검을 돌렸다. 점검한 agent 여덟은 **이 PR의 reviewer가 아니다**: 그들의 결과는 독립 리뷰가 아니고, 아래의 고친 것도 리뷰를 받지 않았다. 찾은 것마다 점검의 검증자가 `41885c7`에서 test로 재현했다. 엔진 쪽의 다섯과 Syncer 쪽의 둘(S7·S5, 그 구현자의 branch에서 와서 합쳤다)을 여기 적는다.

| commit | 한 일 |
|---|---|
| `427ede3` | F1의 재현(`TestR6F1…`), 고치기 전 |
| `e89765f` | F1 고침: 되돌리지 못한 적용은 그 scope의 look을 끝낸다 |
| `52b8209` | C1의 재현(`TestR6C1…`), 고치기 전 |
| `5f45063` | C1 고침: 지울 파일의 directory identity를 붙들기 전에 읽고 뒤에 본다 |
| `fb32ff8` | MUT-A의 test |
| `f2a6646` | MUT-H의 test |
| `a707451` | MUT-L의 seam(`logSyncFaults`)과 test |
| `a73ded6` | F1의 closure 이름(`halfLeft`): package 함수 `unfinished`를 가리지 않게 |
| `f593aa2` | 위 다섯의 기록 |
| `3a341fb` (Syncer 쪽) | S7: git이 이 PC의 고장을 이름한 index-pack의 실패는 `pack.invalid`가 아니다 |
| `0e55baf` (Syncer 쪽) | S5: `shared/`의 `resolve --mine`은 이 PC에 파일이 없고 설정에 있는 경로를 거절한다(도움말, RECOVERY.md resolve 5) |
| `89d8025` | Syncer 쪽 `0e55baf`를 합침(--no-ff, 겹침 없음) |

| finding | 찾은 이 | code | test | 고치기 전의 실패 |
|---|---|---|---|---|
| F1 (high) 적용이 실패하고 되돌리기도 실패하면(`apply.not_undone`, 장부는 다시 읽음) look이 이어져, survey가 반만 놓인 directory에서 찾은 것(`Unplaced`를 비움, 아무도 만들지 않은 충돌)을 장부에 쓰고, 뒤의 look이 사용자가 하지 않은 b.md의 지움을 게시한다. `a47726a`에서도 같은 test가 실패한다(이 회차 전부터) | 출시 전 점검(이 PR의 reviewer가 아니다) | `follow`의 `halfLeft`와 `leave`: 적용이나 쓰기가 `errNotUndone`이고 `reread`가 참이면 그 실패를 보고하고 기억한 뒤 look을 끝낸다. 네 곳(`advance`, 놓지 못한 파일, 게시한 revision, `settle`)이 같은 것을 부른다 | `TestR6F1AnApplicationNotUndoneWritesNothingFoundInTheDirectory` | 보았다 (`427ede3`: "what was never placed was written over from the half-applied directory: map[]") |
| C1 (medium) 지울 파일을 붙든 뒤에야 그 directory의 identity를 읽어서, 그 사이(`place` 경계)의 `mv d other; mkdir d`가 같은 것으로 보였다: 적용된 것으로 적히고 사용자의 새 빈 `d`가 지워진다 | 출시 전 점검(이 PR의 reviewer가 아니다) | `prepare`: identity를 `pin` 전에 읽고, `place` 경계와 `ensure` 뒤에 같은지 본다. 다르면 `apply.changed_meanwhile` | `TestR6C1AParentSwappedRightAfterThePinIsNoRemoval` | 보았다 (`52b8209`: "the directory the user made is gone") |
| MUT-A (low, test의 빈 곳) `commitAll`의 묶음 flush를 빼도 package가 통과했다(J1) | 출시 전 점검(이 PR의 reviewer가 아니다). test는 그 검증자의 것을 가져왔다 | 바꾸지 않았다 | `TestR6MutAEveryMoveFollowsAFlushOfItsRecord` | mutation을 넣으면 실패(a.md, gone.md, new.md 셋 다), 넣지 않으면 통과 |
| MUT-H (low, test의 빈 곳) `advance`의 `errStateReread` 갈래를 꺼도(`if false &&`) package가 통과했다(J5): R5-H4 A의 test는 다시 시작한 뒤에 본다 | 같다. test는 그 검증자의 것을 가져왔다 | 바꾸지 않았다 | `TestR6MutHARecordOnDiskThenAFlushFailedIsNoFailure` | mutation을 넣으면 실패("the scope is stalled after an applied revision", 보고 `Failed:true Reason:apply.failed`), 넣지 않으면 통과 |
| MUT-L (low, test의 빈 곳) log의 flush를 실패하게 할 seam이 없어 `placer.broken`(flush 뒤)을 아무 test도 지나지 않았다(J6) | 같다 | test seam `logSyncFaults`(`ledger.go`, Worker에서는 비어 있다) | `TestR6MutLAFailedFlushOfTheLogStopsTheMoves` | mutation(`p.broken`에 넣지 않음)을 넣으면 실패("recorded or moved after the log's flush failed: [journal b.md rename b.md …]"), 넣지 않으면 통과. seam이 있어야만 실패할 수 있다 |
| S7 (medium) 디스크가 찼거나(ENOSPC) 쓸 수 없을 때 index-pack의 실패를 그 pack의 거절(`pack.invalid`)로 기억해, 고장이 풀린 뒤에도 그 revision을 받지 않는다 | 출시 전 점검(이 PR의 reviewer가 아니다), Syncer 쪽이 고쳤다 | `repo.go`의 `faultOfThisPC`: git의 stderr(C locale)가 ENOSPC, EDQUOT(두 철자), EROFS, EIO, EACCES, EPERM, ENOMEM, git의 "out of memory", EMFILE/ENFILE, EFBIG를 이름하면 Worker의 저장소에서든 확인 저장소에서든 look의 오류(여느 retry)이고 기억하지 않는다 | `TestR6S7AFullDiskIsNoRefusalOfARevision`(다섯 줄, wrapper git `fullDiskGit`), 지킴: `TestR6S7ABytesGitDoesNotTakeAreStillRefused` | 그 구현자의 보고: 다섯 줄 모두 `d6e3586`에서 실패(`pack.invalid`를 기억). 실제 ENOSPC는 만들지 않았다: 그 문구는 git의 die_errno 꼴이고, 쓸 수 없는 objects/pack의 "Permission denied"는 이 PC의 git 2.56.1에서 보았다. Windows의 git 문구는 확인하지 않았다 |
| S5 (low) `shared/`에서 이 PC에 파일이 없고 설정에는 있는 경로에 `resolve --mine`이 받아들여졌다: 없는 공유 파일은 다시 쓰이므로 "내 것"(없음)이 지켜지지 않는다 | 같다, Syncer 쪽이 고쳤다 | `desk.resolve`의 `--mine`: 그 경우 거절하고 표시가 남는다(`--theirs`를 안내). 지키려면 새 장부 항목(저장 형식)이 필요해 버렸다 | `TestR6S5SharedMineOfAPathWithNoFileIsRefused`, 지킴: `TestR6S5SharedMineOfAFileLeavesIt` | 그 보고: `3a341fb`에서 실패(--mine을 받아들임) |

### F1을 고친 곳을 고른 까닭

점검은 두 길을 냈다: `errNotUndone`이면 `reread`와 상관없이 look을 끝내거나, journal이 disk에 있는 동안 survey·save·publish가 거절하는 것. `follow`를 골랐다. 그 오류를 아는 곳이고, 그 look이 다음에 무엇을 할지 정하는 곳이 그 하나다. 쓰는 곳마다 막으려면 look마다 journal을 다시 읽어야 하고, 쓰는 곳이 늘 때마다 빠뜨릴 자리가 생긴다. `reread`가 거짓인 경우(`stale`: 쥔 장부가 오류 전의 것)는 전처럼 아무것도 쓰지도 보고하지도 않는다. `reread`가 참이면 쥔 장부는 disk의 것이므로 그 장부로 실패를 보고하고(`AppliedRevisionID`, drift, 충돌은 장부의 것) 기억한다. `shared/`의 drift는 실패를 기억하는 look(`failedAsItIs`)처럼 세어 장부에 둔다: 수이고, 그것으로 게시하거나 놓는 것은 없다. 되돌린 실패(전부터의 test 열아홉이 기대하는 것)는 바뀌지 않았다: 보고되고 look이 이어진다. 그 scope는 기억한 실패대로 retry 시간을 기다리고, 다음 look은 먼저 disk의 journal로 복구를 돌린다(재현의 둘째 look: 되돌리기가 끝나고 장부의 `Unplaced`가 남아, 뒤에 그 revision이 다시 놓인다).

### C1을 고친 방법

부모의 handle 하나로 붙들고 identity를 읽는 길은 `pin`의 interface를 모든 platform에서 바꾼다. 붙들기 전에 읽고 뒤에 같은지 보는 것은 이미 쓰는 identity로 그 틈을 닫는다. 붙들기 전과 뒤 사이에 옮기고 되돌리는 것(같은 identity로 돌아옴)은 그 파일을 같은 directory에서 붙든 것과 같다.

### 실행한 명령과 결과 (code `a707451`)

| 명령 | 결과 |
|---|---|
| `go test -count=1 -run TestR6F1 ./internal/worker/configsync/` (`427ede3`) | FAIL: "what was never placed was written over from the half-applied directory: map[]" |
| 같은 test, 고친 뒤 | ok |
| `go test -count=1 -run TestR6C1 ./internal/worker/configsync/` (`52b8209`의 code) | FAIL: "the directory the user made is gone" |
| 같은 test, 고친 뒤 | ok |
| `go test -count=1 -overlay <mutation> -run '^TestR6Mut{A,H,L}'` (mutation 셋: `commitAll`의 flush를 `error(nil)`로, `advance`의 갈래를 `if false &&`로, `p.broken =`을 `_ =`로) | 셋 다 FAIL(위 표의 message), mutation 없이 `-run '^TestR6'` ok |
| `go test -count=1 -timeout 60m ./internal/worker/configsync/` (F1 고친 tree) | ok 495 s |
| `go test -race -count=1 -timeout 60m ./internal/worker/configsync/` (`a707451`) | FAIL 911 s, load 평균 77–127, DATA RACE 없음: 시계 test 셋(`TestAPublicationOnAMovedHeadIsTriedAgainSoon/another_PC_published_three_times_in_a_row` 17.4 s, `TestTheProductsPaceAcrossTwoPCs/a_glance_that_stops_first…` 28.41 s > 27.6 s, `TestAChangeSeenAfterALookThatWroteBeginsTheAgeAgain/B`·`/A,_and_B`) |
| 그 셋만 홀로 다시 `-race` | ok 42 s (load 24–31) |
| `go test -count=1 ./internal/worker/... ./cmd/worker/...` | exit 0, 473 s |
| `make check` | exit 0, 479 s |
| `make test-integration` | exit 0, 1308 s (gatesmoke ok 130.4 s, configsync ok 344.8 s) |
| `gofmt -l`, `go vet`(darwin, linux, windows, freebsd), `git diff --check 41885c7..HEAD` | 모두 깨끗, exit 0 |

합친 head `89d8025`(엔진의 위 commit + Syncer 쪽 `0e55baf`)에서:

| 명령 | 결과 |
|---|---|
| `gofmt -l internal cmd`, `go vet ./internal/worker/... ./cmd/worker/...`(darwin, linux, windows, freebsd), `git diff --check 41885c7..HEAD` | 깨끗, exit 0 |
| `go test -race -count=1 -timeout 90m ./internal/worker/configsync/` | exit 0, 510 s (load 7–28) |
| `go test -count=1 -timeout 60m ./internal/worker/... ./cmd/worker/...` | exit 0, 347 s |
| `make check` | exit 0, 490 s |
| `make test-integration` | exit 0, 1297 s (gatesmoke ok 129.7 s, `TestP1GateSmoke` 통과; configsync ok 332.3 s) |

Syncer 쪽이 `0e55baf`에서 돌린 것(그 보고): package exit 0 486 s; `-race`는 시계 test 넷이 load 48–96에서 실패하고 그 셋을 홀로 `-race -count=2`로 다시 돌려 통과(DATA RACE 없음).

줄 수(`41885c7..a707451`, `internal`): `sync.go` +43, `placement.go` +21 −5, `ledger.go` +14 −2(test seam), test 두 파일 +253. `a73ded6`은 F1의 closure 이름만 바꾸었다(`unfinished`가 package 함수를 가렸다). 고친 것은 이 PR의 독립 리뷰를 아직 받지 않았다.

## 리뷰 5차의 수정 (6회차 phase 1: `406bc0f` 뒤의 commit, 7회차 리뷰 전)

리뷰 5차는 `a47726a`를 보았고 둘 다 FAIL이다(판정과 원인은 위 "리뷰 5차(`a47726a`) 뒤에 더한 원인": `406bc0f`, 고치기 전에 commit했다). 이 절은 구현한 쪽의 기록이고 독립 검증이 아니다. finding을 닫는 것은 그것을 낸 reviewer다: 아래의 "고쳤다"는 구현자의 말이다. 소유자에게 물은 경계(ADR-037 "결함 모델")에 걸린 finding은 이 phase에서 손대지 않았다(아래 "답을 기다리는 것").

구현자가 둘이었다(둘 다 Claude Code의 agent). **엔진**(agent 1, 이 branch: `placement.go`, `ledger.go`의 journal 쪽, OS마다의 파일, matrix와 판정의 표, `sync.go`의 `tree.*`·`Syncer.put`의 끝·`advance`, `manage.go`의 명령의 끝, RECOVERY의 거절된 journal 절차, 기록 전부)와 **Syncer 쪽**(agent 2, branch `agent/P1-003J-1-syncer`: 장부의 loader와 version, `follow`, 명령의 나머지, `uncertain.go`, `status.go`, `repo.go`, `cmd/worker/config.go`, RECOVERY의 resolve 단계).

| commit | 무엇 | 누가 |
|---|---|---|
| `406bc0f` | 원인 기록 (고친 것 없음) | 엔진 |
| `12bd3ba`, `1c87466` | R5-H3·R5-H4의 재현과 test seam `syncFaults`(실패), 오류에서 멈추고 disk가 정한다 | 엔진 |
| `392b86a` | 끝 하나가 바꾼 directory를 내린다, `createLog`의 오류 (Codex R5-M1) | 엔진 |
| `41a06f2`, `ccfd3b6` | R5-H1의 재현(실패), 판정 하나와 그 표의 test | 엔진 |
| `2d8c611`, `ae17ff5` | R5-H2·Claude R5-L1의 재현(실패), 멈춘 뒤의 표시가 뒤의 멈춤을 견딘다 | 엔진 |
| `0076f8a` | 지울 것은 본 directory에서만 꺼낸다 (Codex R5-M2) | 엔진 |
| `a4acd4c` | RECOVERY: 거절된 journal의 절차를 경우마다 (Codex R5-M6) | 엔진 |
| `54d833f` | matrix의 판정이 표시를 양쪽으로 보고, 표시가 잃은 저장을 면해 주지 않는다 (Codex R5-M5) | 엔진 |
| `6b1cd07` … `789851d` (열) | S1–S9와 build 제약 하나 (아래 표) | Syncer 쪽 |
| `9a5d159`, `d6e3586` | S6의 뒤: 풀린 제안이 한도를 채우는 재현(실패), 한도는 bundle이 없을 때만 | Syncer 쪽 |
| `3a24d21` | 두 branch의 merge (git이 겹침 없이 합쳤다. 이 commit만으로는 엔진 test 넷이 실패한다: 다음 줄) | 엔진 |
| `377fe55` | 합친 곳의 첫 고침: 신호 뒤의 보고는 다시 읽은 장부의 것, test 장부가 revision을 이름한다 | 엔진 |
| `8bed5cd` | 합친 곳의 둘째 고침: 장부를 다시 읽지 못한 복구만 look을 끝낸다(아래 "합칠 때 정한 것") | 엔진 |
| `3cddeee` | Syncer 쪽의 둘째 merge(`d6e3586`, 겹침 없음) | 엔진 |
| `73d3d1b`, `0e7b706`, 이 기록의 commit들 | ADR-037, RECOVERY, 이 문서, task 기록 | 엔진 |

### finding마다: code, test, `a47726a`에서 실패를 보았는가

"보았다"는 그 test를 `a47726a`의 code(엔진 쪽은 `406bc0f` 또는 고치기 바로 전 commit의 code: 제품 code는 같거나 그 앞 수정만 있다)에서 돌려 실패를 보았다는 것이다.

| finding | 누가 | code | test | 고치기 전의 실패 |
|---|---|---|---|---|
| Codex R5-H1 비운 경로로의 옮기기에서 나온 것을 저장으로 읽는다 | 엔진 | `judged`의 줄 "`from`이 비었고 됨 → 이름에 있는 것은 보관"(판정 하나로 옮긴 결과) | `TestR5CodexH1NothingComesOutOfAMoveIntoAnEmptyPath`, `TestJudgeTable` | 보았다 (`392b86a`: 경로가 "foreign\n") |
| Codex R5-H2 = Claude R5-L1 둘째 멈춤이 표시를 떨어뜨린다 | 엔진 | `Doubt`를 바로잡는 옮기기 전에 journal에, 더하기만, 끝에서 `uncertainties` 한 곳이 표시 | `TestR5CodexH2ASecondStopKeepsTheMark`, `TestR5ADoubtfulSaveIsMarkedAfterASecondStop`(Claude의 X5A 둘, 복구의 경계마다 둘째 멈춤) | 보았다 (`ccfd3b6`: "marked: []"; 18개 실패). Codex의 "순번 4에 게시됨"은 재현하지 못했고 표시를 잃는 것만 보았다 |
| Claude R5-L2 멈춘 뒤의 표시를 보는 test가 없다 | 엔진 | — | 위 둘 | Claude의 Y1(표시하지 않음)을 위 둘이 잡는다. matrix는 Q-A의 줄을 판정하지 않아 잡지 못한다 |
| Codex R5-H3A 짧게 쓰인 덧붙이기 뒤에 덧붙인다 | 엔진 | `placer.write`가 덧붙이는 곳 하나, 실패하면 `broken`, 그 뒤는 `stopped` | `TestR5CodexH3AnAppendCutShortIsNotAppendedBehind` | 보았다 (경로가 "A\n"). 짧은 쓰기는 seam(`journal` 경계의 오류와 잘린 줄)으로 흉내 냈다 |
| Codex R5-H3B 다른 journal의 첫 기록이 이 journal의 기록을 감춘다 | 엔진 | `replay`: 다른 journal의 첫 기록 뒤의 이 journal의 기록은 손상 | `TestR5CodexH3BAForeignRecordBeforeThisJournalsIsDamage` | 보았다 |
| Codex R5-H4A 장부를 바꾼 뒤 flush가 실패하면 되돌린다 | 엔진 | `tree.stopped`·`takeUp`: disk의 장부가 정한다 | `TestR5CodexH4AARecordInstalledBeforeItsFlushFailedIsApplied` | 보았다 (`added.md` ""). seam `syncFaults`가 있어야 한다 |
| Codex R5-H4B journal을 지운 뒤 flush가 실패하면 옛 장부를 쓴다 | 엔진 | 같다, `advance`의 `errStateReread` 갈래 | `TestR5CodexH4BAnErrorAfterTheJournalWentWritesNoStaleRecord` | 보았다 (장부가 되돌아감, 게시 0이 "B\n"). seam이 있어야 한다 |
| Codex R5-H5 (셋) 복사 절차의 출처와 잘림 | — | **고치지 않았다**(행 14) | — | — |
| Codex R5-H6과 이름으로 지우는 둘 | — | **고치지 않았다**(행 14, 행 12) | — | — |
| Codex R5-H7A 뜻이 틀린 장부가 "장부 없음"이 된다 | Syncer 쪽 | `readLedger` 하나(`loadLedger`, `records`→`recordOf`·`scopeOf`, `ReadStatus`). 같은 종류의 장부 둘도 오류 | `TestR6S2AnInvalidRecordIsNotNoRecord`, `TestR6S2TwoRecordsOfOneKindAreNoRecordToPick` | 그 구현자의 보고: 네 경우 모두 보았다 |
| Codex R5-H7B `shared/`의 장부를 다른 directory에 쓴다 | Syncer 쪽 | `desk.resolve`: `--theirs`는 그 경로가 마지막 look이 찾은 것일 때만(`ledger.lastFound`). 저장 형식은 바꾸지 않았다 | `TestR6S4TheSharedRecordIsOfTheDirectoryLookedAt`, `TestR6S4TheirsReplacesOnlyWhatTheLastLookFound` | 그 보고: 보았다. 남는 것 둘(같은 bytes의 파일, look 뒤 새 directory로 옮겨진 표시)은 그 보고와 ADR-037 행 15 |
| Codex R5-H8 `resolve --mine`이 사용자의 해소를 되돌린다 | Syncer 쪽 | `ledger.settled`: 해소가 `Conflicts`·`Uncertain`·`Unplaced`를 한 곳에서 지운다(`Held`는 두었다: ADR-016의 동의) | `TestR6S5MineIsTheUsersAsItIsNow` | 그 보고: 보았다 |
| Codex R5-H9 downgrade가 보호를 지운다 | Syncer 쪽 | 장부 version 3 (**제안**, 승인 대기), version 1·2는 첫 look에 앞으로 쓴다 | `TestR6S3AWorkerOfBeforeDoesNotReadWhatThisOneWrote`, `TestR6S3ARecordOfBeforeIsWrittenForward`(새 동작을 지키는 것: 재현이 아니다) | 그 보고: 첫째는 보았다. 저장소 밖의 scratch에서 reviewer의 TestZZDown을 `b0eca3d`(main)에 돌렸다: version 2이면 main이 revision 1개를 게시하고 장부를 다시 썼고, version 3이면 look 넷 뒤에도 게시 0, 장부 byte 그대로, look마다 "the record of this scope is of another scope or another version", status는 기다리는 경로 없이 그 scope를 보였다 |
| Codex R5-M1 남은 durability 오류 | 엔진 | `conclude`가 경로들과 보관한 곳의 directory를 journal을 지우기 전에 flush, `createLog`의 가려진 오류 | `TestR5CodexM1ALogWhoseFlushFailedIsNoLog`, `TestR5CodexM1EveryEndingFlushesWhatItChangedBeforeTheJournalGoes` | 첫째는 보았다. 둘째는 새 seam(`"flushdir"`)이 있어야 하고, 끝의 flush를 건너뛰면 실패하는 것을 보았다 |
| Codex R5-M2 다시 만든 윗 directory가 지우기의 확인을 지난다 | 엔진 | `prepared.dir`: 본 때의 윗 directory identity를 `takeOut`의 "없다" 갈래에서 견준다(지우기만) | `TestR5CodexM2ARecreatedParentIsNoRemoval` | 보았다 (`ae17ff5`: "recorded as applied") |
| Codex R5-M3 기다리는 제안이 한도를 채운다 | Syncer 쪽 | 처음(S6, `71445eb`)은 다시 보내는 제안만 세었다(`awaited`). 그것이 풀린 경로의 제안을 다시 세어 막는 것을 제3의 공급자의 분석이 찾았고, 고침(`d6e3586`): 한도는 제안의 bundle이 하나도 없을 때만 쓰이고(`keptBundle`), 그 밖에는 새 제안 하나를 만들어 답이 올 때까지 다시 보낸다. `awaited`는 없앴다 | `TestR6S6ProposalsThatWaitDoNotFillTheLimit`, `TestR6S6ProposalsResolvedSinceDoNotFillTheLimit`, `TestR6S6AProposalRefusedLeavesNoneToSendAndNothingBlocked` | 그 보고: 첫째는 `a47726a`에서, 뒤의 둘은 `789851d`에서 보았다(`9a5d159`). 그런 일이 저절로 쌓이는 순서는 만들지 않았다 |
| Codex R5-M4 git exit 128이 거절이 된다 | Syncer 쪽 | `absent`(`cat-file --batch-check`), `missingOf`(`rev-list --missing=print`), `unheld`, `takenElsewhere` | `TestR6S7AFaultOfGitIsNoVerdictOnARevision`, `TestR6S7GitSaysMissingOfWhatItCannotRead` | 그 보고: 보았다 (네 줄 모두 거절, 둘 다 `revision.missing`) |
| Codex R5-M5 matrix가 계약 위반을 통과시킨다 | 엔진 | 판정이 표시를 양쪽으로 본다(멈춤도 staging 행동도 없는 칸의 표시는 실패), 결정 28의 면제는 그 경로의 마지막 옮기기 전의 저장뿐, 한 일 없는 칸은 세지 않는다 | `TestR5CodexM5TheOracleRejectsBothFalsePasses`, 아래 알려진 나쁜 엔진 | 보았다 (옛 판정이 둘을 통과시켰다) |
| Codex R5-M6 거절된 journal의 절차가 위험하다 | 엔진 | RECOVERY: journal을 읽는 명령을 scope마다, 경우 셋((가) version 2·3, (나) 상한 log, (다) 옛 build), 버리기 전의 "맞춰 보기" | — (문서) | — |
| Claude R5-M1 CI가 빨갛다(`TestP1GateSmoke`) | Syncer 쪽 | `config status`의 보통 충돌 줄을 main의 꼴로 되돌렸다: `conflict: <path> (…)`. 불확실한 줄은 `uncertain, in <scope>: …` 그대로 | `TestP1GateSmoke`(gate, 바꾸지 않았다), `cmd/worker` test | `a47726a`의 CI가 실패했다(아래 task 기록의 ci) |
| `errStateReread`를 받는 쪽 | Syncer 쪽, 합친 곳은 엔진 | `follow`의 `stale` | `TestR6S8ALookThatMustReReadWritesNothingItHeld` | seam으로만(그 보고: `e609c5c`에서 다섯 가운데 넷이 장부를 다시 썼고 다섯 모두 오류를 삼켰다) |
| 한 곳의 확인을 이름이 아니라 객체로 | Syncer 쪽 | `go/types`로 `Source.Publish`·`tree.plan`·`ledger.Uncertain`의 모든 선택을 찾는다 | `TestR6S9TheRecordIsAskedInOnePlaceByWhatItIs`, `TestR6S9TheCheckFindsWhatHidesUnderAnotherName` | 재현할 finding이 없다. 숨는 꼴 여섯을 하나씩 넣어 잡는 것을 보았다 |

**충돌 줄의 꼴**: 5회차에 `50e7a54`가 `conflict, in personal: …`로 바꾼 보통 충돌 줄은 main의 꼴(`conflict: <path> (…`)로 돌아갔다(Syncer 쪽 S1, `6b1cd07`). gate의 smoke test(`internal/gatesmoke`, 바꿀 수 없는 gate 자료)가 그 꼴을 읽는다. 위 5회차 절의 "바뀐 기존 test"에 적은 `cmd/worker/main_test.go`의 변경은 그래서 없어졌다(main과 같다).

**바뀐 reviewer의 test**: `TestR5S5AGitThatCouldNotBeHeardIsNoVerdictOnARevision`(R4-M9)의 한 줄이 `cat-file -t`에 걸려 있었다. 이 build는 그 명령을 더 돌리지 않으므로 그대로 두면 그 줄은 넣은 고장이 한 번도 주어지지 않은 채 통과한다. 같은 질문을 하는 명령 `cat-file --batch-check`에 걸었다. 의도와 단언은 그대로다(Syncer 쪽).

**바뀐 구현자의 test**: `TestR4CodexH7ACommandWhoseJournalFailsKeepsWhatIsUnfinished`, `TestR4CodexH7APutThatFailsMidwayKeepsItsJournal`: 중간의 "실패 바로 뒤에 journal이 남는다"를 "journal이 남거나 일이 끝났다"로 바꿨다(실패 뒤에 곧 복구가 돈다). 마지막 단언은 그대로다. matrix·review3·review4의 test 장부가 commit 옆에 revision id를 적는다: 합친 loader가 revision 없이 commit을 적은 장부를 거절한다(`377fe55`). `r6s_reread_test.go`의 머리 주석이 합친 엔진에서 그 test가 지나는 길을 말한다.

### 합칠 때 정한 것

- 두 쪽의 뜻을 다 둔다. 엔진의 `takeUp`은 부르는 쪽이 쥔 장부를 disk의 것으로 바꾸고(`*a.l = l`) 오류에 `errStateReread`를 싼다. Syncer 쪽의 `stale`은 그 신호를 만난 look이 그 전에 끌어낸 것을 아무것도 쓰지 않고 곧 끝나게 한다. 합친 그대로(`3a24d21`)는 모든 실패한 적용이 look을 오류로 끝내고 보고를 버렸다: Codex R4-M2·R5-M2의 재현이 `apply.changed_meanwhile`의 보고를 잃었고, 첫 고침(`377fe55`, 보고는 남기고 look은 끝냄) 뒤의 package 실행(-race)에서는 실패한 적용 뒤에도 look이 성공하기를 기대하는 전부터의 test 열아홉이 실패했다. 정한 것(그 다음 commit): 쥔 장부가 오류 전의 것인 경우는 하나뿐이다 — 복구가 장부를 다시 읽지 못한 것(`takeUp`의 읽기가 실패: `errNotUndone.reread`가 거짓). 그때만 `stale`이 look을 끝내고 쓰지도 보고하지도 않는다. 그 밖의 모든 멈춤은 장부를 다시 읽었으므로 그 실패는 전처럼 다룬다(`applyFailed`·`writeFailed`: 보고, 기억, look이 이어짐). 기억하는 실패의 사유는 부르는 곳의 규칙이다(적용은 `appliedRule`, 파일 놓기는 `apply.failed`). (2026-12-25 추가: 이 정한 것에 빈 곳이 있었다. 장부를 다시 읽었어도 되돌리기를 끝내지 못했으면(`apply.not_undone`, `reread` 참) journal이 남고 directory가 장부와 다르다: 그때 look이 이어져 survey가 그 directory에서 찾은 것을 장부에 썼다. 출시 전 점검의 F1이고 고친 것은 "출시 전 점검의 수정"에 있다.)
- **`conclude`는 신호 뒤에 돌지 않는다**: 끝내기는 오류 전의 살아 있는 실행에서만 돌고(`forward`, `put`, 명령), 오류 뒤에는 `stopped`의 복구만 돈다. 복구 안의 끝내기는 복구가 disk에서 다시 읽은 장부로 돈다. Syncer 쪽이 물은 것("`put`의 끝과 `tree.apply`의 실패 길이 신호 뒤에 쥔 `l`로 `conclude`를 돌리는가")의 답은 "아니다"다: 신호는 `stopped`만 만들고 그것은 끝내기 뒤에 온다.
- `desk.resolve`: 엔진의 `stopped` 반환이 장부 저장 앞이므로 신호 뒤에 `d.l`을 저장하지 않는다(Syncer 쪽이 요구한 차례 그대로).

### 제3의 공급자의 시간 분석 (리뷰가 아니다)

Antigravity가 `789851d`를 읽기만 하고 낸 분석(저장소 밖)의 셋째 주장: `errStateReread`로 끝난 look은 다시 해 보기까지 주기 하나(약 3.2–4.8초)를 더하고, 사이에 다른 look이 기억 안에 떨어지면 약 8초까지이며, ADR-037 C의 표가 그것을 세지 않는다. 합친 code에 대어 본 것: 맞다. `follow`는 실패를 `stall`로 실패한 look의 시작부터 `retryAfter`(3.2초) 동안 기억하고, 그 사이에 시작한 look은 그 scope에 쓰지 않으며, `nextLook`은 다음 주기를 **마지막 look의** 시작부터 잰다. 그래서 힌트나 `shared/`의 변화가 부른 look이 기억이 끝나기 직전에 시작하면 다시 해 보는 것은 3.2 + 4.8 = 약 8.0초다. 다만 이것은 `errStateReread`에 딸린 것이 아니라 실패한 쓰기 모두의 것이고 `a47726a`에도 있었다(ADR-034 결정 5). ADR-037 C에 결함 경로의 값으로 적었다("쓰는 일이 실패한 경우"). 그것이 30초 약속 밖인지는 정한 기록이 없어 "그 밖에 정해지지 않은 것"에 두었다. 재지는 않았다. 같은 분석의 넷째 주장(기다리던 제안들이 풀린 뒤 다시 보낼 것 없이 한도가 찬다)은 Syncer 쪽이 재현하고 고쳤다(`9a5d159`, `d6e3586`, 위 R5-M3의 줄).

### 알려진 나쁜 엔진 (판정이 거절해야 하는 것)

판정의 표의 줄을 하나씩 바꾼 엔진 열, Claude의 MX1·MX7·Y1, Codex의 꾸민 결과 둘. `go test -overlay …`로 matrix만 돌렸다(만드는 script는 저장소 밖).

| 엔진 | matrix (마지막 판정) | 그 밖에 잡는 test |
|---|---|---|
| J01 꺼내기가 됐는데 안 된 것으로 | 거절 (1977칸. 첫 판정 초안으로 돌렸고 그 초안의 잘못 24칸 밖에서 1953칸. 다시 돌리지 않았다) | — |
| J02 꺼내기가 안 됐는데 이름의 객체를 지움 | 거절 (6) | — |
| J03 꺼내기, 양쪽 끝이 비었는데 표시 안 함 | 거절 (15) | — |
| J04 꺼내기, 다른 객체가 나왔고 경로가 빔: 보관 | 거절 (1063. 첫 초안, 밖 1039) | — |
| J05 맞바꾸기 됨, 다른 것이 나옴: 보관 | 거절 (2133. 첫 초안, 밖 2059) | — |
| J06 맞바꾸기 됨, 멈춘 뒤 이름에 없음: 표시 안 함 | **거절하지 못함**: matrix에 staged 이름을 비우는 행동이 없다 | `TestJudgeTable` (세 줄) |
| J07 양쪽 끝에 없음: 표시 안 함 | 거절 (1565. 첫 초안, 밖 1479) | — |
| J08 멈춘 뒤 안 된 옮기기를 된 것으로 | **거절하지 못함** | `TestJudgeTable` (여덟 줄) |
| J09 R5-H1의 줄을 되돌림 | 거절 (66) | `TestR5CodexH1…`, `TestJudgeTable` (여섯 줄) |
| J10 맞바꾸기 됨, 나온 것을 무엇이든 지움 | 거절 (2205) | — |
| MX1 멈춘 뒤 나온 것을 돌려 놓지 않고 보관 | 거절 (274) | — |
| MX7 멈춘 뒤 안 된 옮기기를 표시 | 거절 (99) | — |
| Y1 `Doubt`를 표시하지 않음 | **거절하지 못함**: 판정이 Q-A의 줄을 판정하지 않는다 | `TestR5ADoubtfulSave…`, `TestR5CodexH2…` |
| Codex CE1 (꾸민 결과) | 거절 | `TestR5CodexM5…` |
| Codex CE2 (꾸민 결과) | 거절 | `TestR5CodexM5…` |

matrix는 **15개 가운데 12개**를 거절한다(엔진 13개 가운데 10개, 결과 둘). 15개 모두 commit한 어느 test가 잡는다. 잡는 test가 없는 mutation 하나: 뒤의 살아 있는 판단이 `Doubt`를 지우는 것(복구 자신의 바로잡기에서 둘째 저장이 나와야 한다).

### 제품 code의 줄

`git diff --numstat a47726a..HEAD -- internal cmd`(test 파일 제외): `cmd/worker/config.go` +11 −5, `apply.go` +3, `dirfd_unix.go` +7, `ledger.go` +127 −28, `manage.go` +100 −51, `placement.go` +424 −252, `repo.go` +184 −40, `reread.go` +10, `status.go` +8 −15, `sync.go` +239 −109, `uncertain.go` +22. 제품 **+1135 −500**, test +1825 −30. 이 package의 제품 code는 10,297줄에서 10,926줄(주석·빈 줄을 빼면 7,414줄에서 7,762줄)이다. **줄지 않았다**: 판정의 주석과 상태의 형(엔진), loader와 git의 확인(Syncer 쪽)이 늘었고, 가장 큰 지움(맞바꾸기가 없는 file system의 절차, 약 530줄)은 행 14의 답을 기다린다. 지운 것은 ADR-037 "지운 것".

### 실행한 명령과 결과 (합친 tree, macOS arm64, 구현한 agent의 실행: 독립 검증이 아니다)

code는 `3cddeee`(둘째 merge)의 것, 돌린 tree는 `95b0913`(그 위의 B5 기록). 이 PC의 load average는 하루 내내 다른 작업으로 6–86이었다: 시간에 기대는 test가 실패하면 그것만 따로 한 번 다시 돌리고 두 실행을 다 적는다.

| 명령 | 결과 |
|---|---|
| `gofmt -l cmd internal` | 출력 없음, exit 0 |
| `GOOS=darwin\|linux\|windows\|freebsd go vet ./internal/worker/... ./cmd/worker/...` | 넷 모두 exit 0 |
| `go test -race -count=1 -timeout 90m ./internal/worker/configsync/` | exit 0, 515초 |
| `go test -count=1 -timeout 90m ./internal/worker/... ./cmd/worker/...` | exit 0, 354초 |
| `make check` | exit 0, 474초 |
| `make test-integration` | exit 0, 1,351초: `go vet -tags integration`와 모든 package ok, `internal/gatesmoke` ok 130.231초(**`TestP1GateSmoke` 통과**), `internal/worker/configsync` ok 348.216초 |
| `git diff --check a47726a..HEAD` | exit 0 |
| 더한 줄과 commit message에서 사적인 정보(home 경로, 계정·host 이름, 주소, scratch 경로) 찾기 | `a47726a` 뒤에 더한 줄과 commit message: 찾은 것 없음(module 경로는 모든 Go 파일에 있는 것이라 뺐다) |
| 앞선 실행(합친 곳의 첫 고침 `377fe55`): `go test -race … configsync` | **exit 1**, 850초: 실패한 적용 뒤에 look이 성공하기를 기대하는 전부터의 test 열아홉. 그 고침이 틀렸다(위 "합칠 때 정한 것"). `8bed5cd`의 tree에서 `go test -count=1 ./internal/worker/configsync/`: exit 0, 408초 |

**`TestAPublicationOnAMovedHeadIsTriedAgainSoon`의 시간.** 이 test는 6회차의 양쪽에서 package 전체의 `-race` 실행 안에서 한 번씩 실패했고(10.49초, 11.36초: 한도 10초) 따로 돌리면 통과했다. 엔진의 E1이 그 test가 지나는 길(`advance`)을 바꿨으므로 잰 것: 그 test가 재는 구간(첫 시도의 시작부터 넷째 시도의 끝)을 overlay로 한 줄 `t.Logf`를 넣어 적고, `a47726a`(저장소 밖의 `git archive` 사본)와 합친 code를 번갈아 바로 이어 세 번씩 돌렸다(load average 6–8).

| 실행 | `a47726a` | 합친 code | `a47726a` -race | 합친 code -race |
|---|---|---|---|---|
| 1 | 1.350초 | 1.416초 | 1.516초 | 1.476초 |
| 2 | 1.345초 | 1.377초 | 1.496초 | 1.577초 |
| 3 | 1.389초 | 1.394초 | 1.496초 | 1.519초 |

합친 code는 그 길에서 느리지 않다(차이는 0.08초 이하이고 양쪽으로 난다). 실패한 두 번은 load average 40–55에서 package의 나란한 test와 함께 돌 때였고 따로 잰 값의 약 7배다: load로 본다. 이것은 판단이고, 조용한 기계나 CI에서 다시 보아야 한다.

### 답을 기다리는 것 (고치지 않았다: ADR-037 "결함 모델"의 물은 행)

| 행 | 걸린 finding | 지금의 code |
|---|---|---|
| 5 한 바로잡기 안의 저장 수 | 64번의 바로잡기 | 64번까지 따라간다 |
| 12 Worker의 두 directory 안의 다른 writer (Q-A, Q-B) | Codex R4-H1, R4-M3의 첫째 관찰, R4-H8의 마지막 걸음, R5-H6의 이름으로 지우는 둘. R5-H1·R5-H2는 답과 상관없는 만큼 고쳤다(위) | 리뷰 4차 때 그대로 |
| 14 맞바꾸기가 없는 file system의 범위 | Codex R5-H5(셋), R5-H6 | link·복사 절차 그대로 |
| 16 downgrade | Codex R5-H9 | 장부 version 3을 제안으로 담았다(승인 대기) |
| 21 시각만 바뀐 파일 (Q-C) | Codex R4-M5, R4-M6 | 리뷰 4차 때 그대로 (2026-12-26 추가) 소유자 결정 29의 6번이 정했다: 규칙과 12초를 유지하고, 쓰다 만 내용의 게시를 새로 허용하지 않는다. ADR-037 "결함 모델"의 2026-12-26 문단 |
| 22 재시작, 큰 revision (Q-D) | Codex R4-M8 | 리뷰 4차 때 그대로 (2026-12-26 추가) 소유자 결정 29의 7번: 재시작은 30초 약속의 밖으로 정해졌다. 큰 revision은 예외가 아니고 두 Mac의 측정으로 판단한다(gate 전). ADR-037 "결함 모델"의 2026-12-26 문단 |
| 13 상태 파일을 고침 (확인) | Codex R5-H3B, R5-H7A, R5-M3의 구성 | 답과 상관없이 싼 것을 했다(위의 `replay`, `readLedger`) |

그 밖에 열린 것(구현자의 말): 놓기와 되돌리기에서의 "본 그 윗 directory" 규칙(지우기만 했다). 위 mutation 하나(`Doubt`를 지우는 뒤의 판단). matrix가 Q-A의 줄을 판정하지 않는 것. Syncer 쪽의 남는 것(모든 저장소에서 망가진 git, git의 최소 version, 같은 bytes의 파일이 `--theirs`를 지나는 것, 기다리는 제안 여덟이 저절로 쌓이는 순서를 만들지 않은 것). 쓰는 일이 실패한 경우의 지연이 30초 약속 안인지(ADR-037 "그 밖에 정해지지 않은 것").

### 소유자의 승인이 필요한 것 (merge 전. 아직 승인된 것이 없다)

ADR-037 "6회차: 승인을 기다리는 것" 그대로다: journal version 4와 `journal.log`·장부의 `uncertain`·`sent.bundle`(5회차부터), **장부 version 3**(제안, ADR-018 결정 5), 새 test hook(`syncFaults`, `"flushdir"`)은 저장 형식이 아니다, `golang.org/x/sys`는 결정 27 질문 1이 이미 승인했다(새것이 아니다), 물은 경계의 답. 5회차의 `docs/runbooks/P1_GATE_SMOKE.md` 한 문장도 그대로 목록에 있다.

## 리뷰 4차의 수정 (5회차: `bf94345` 뒤의 commit, 6회차 리뷰 전)

리뷰 4차는 `d02c806`을 보았고 둘 다 FAIL이다(판정과 원인은 위 "리뷰 4차(`d02c806`) 뒤에 더한 원인": `bf94345`, 고치기 전에 commit했다). 이 절은 구현한 쪽의 기록이고 독립 검증이 아니다. finding을 닫는 것은 그것을 낸 reviewer다: 아래의 "고쳤다"는 구현자의 말이다.

구현자가 둘이었다. **엔진**(agent 1: `placement.go`, `ledger.go`, OS마다의 파일, matrix, 기록 전부, 그리고 `sync.go`의 `tree.apply`·`tree.started`·`tree.recover`·`Syncer.put`의 끝과 `manage.go`의 명령의 끝)과 **Syncer 쪽**(agent 2: 나머지 `sync.go`·`manage.go`, `uncertain.go`, `status.go`, `scan.go`, `repo.go`, `cmd/worker/config.go`). 아래 표의 "누가"가 그 구분이다.

| commit | 무엇 | 누가 |
|---|---|---|
| `bf94345` | 원인 기록 (고친 것 없음) | 엔진 |
| `b4c5996` | 엔진 쪽 재현 test와 matrix의 판정 (code는 그대로: 이 commit에서 새 test는 실패한다) | 엔진 |
| `8336f21` | 엔진: 돌려 놓는 절차 하나, 끝 하나, journal version 4 | 엔진 |
| `e92813d`, `43ab464` | Syncer 쪽 재현 test, 그 수정 | Syncer 쪽 |
| `5e53bea` | 두 branch의 merge (겹친 hunk 없음) | 엔진 |
| `50e7a54` | Syncer 쪽이 검증해 둔 patch 둘: 충돌 줄이 scope를 말한다, resolve의 scope flag test | Syncer 쪽이 쓰고 엔진이 적용 |
| `28e1452` | matrix의 판정을 직접 묻는 test 둘 | 엔진 |
| 이 기록의 commit | ADR-037, ADR-016의 주, RECOVERY, P1_GATE_SMOKE의 한 문장, 이 문서, task 기록 | 엔진 |

### finding마다: code, test, `d02c806`에서 실패를 보았는가

"보았다"는 그 test를 `d02c806`의 code에 넣어 돌려 reviewer가 말한 까닭으로 실패하는 것을 본 것이다(출력은 scratch의 `r5/out/before_d02c806*.out`). Syncer 쪽 줄의 "보았다"는 그 구현자의 보고이고, 이 구현자는 합친 tree에서 통과하는 것만 돌렸다. test의 자리는 `internal/worker/configsync/`다.

**Codex CLI의 finding**

| finding (reviewer의 심각도) | 누가 | code | test | `d02c806`에서 실패를 보았는가 |
|---|---|---|---|---|
| R4-H1 High: 옮긴 직후 staging에 심은 것이 사용자의 저장으로 게시된다 | 없음 | **고치지 않았다: 소유자에게 물은 Q-A.** code는 그대로다 | 두지 않았다 | 돌리지 않았다 |
| R4-H2 High: 적용 중의 지움에서 아무도 하지 않은 지움이 게시된다 | 엔진 | `takeOut`: 옮긴 뒤 staging의 그 이름이 비면 불확실(`uncertainNow`) | `TestR4CodexH2ARemovalWhoseFileIsGoneWhileApplyingIsNoDeletion` | 보았다 (지움 하나가 게시되었다) |
| R4-H3 High: 복구가 사용자의 지움을 되살리고 뒤의 저장을 밀어낸다 (순서 셋) | 엔진 | `correct`·`give`·`overIs`(돌려 놓는 절차 하나), `settle`(옮기지 않고 적는다), `tree.recover` | `TestR4CodexH3ADeletionAfterASaveCameOutIsNotUndoneAfterAStart`, `…ASaveRightBeforeTheExchangeOfARecovery`, `…ARecoveryStoppedBeforeItsExchangeIsTakenUp` | 셋 다 보았다 (지운 자리에 "one", "two"여야 할 자리에 "one", "one"이어야 할 자리에 "B") |
| R4-H4 High: 실패한 되돌리기가 revision의 내용을 게시될 수 있게 남긴다 | 엔진 | `unplace`: 맞바꾸기가 한 끝이 없다고 하면 다시 보고 앞 내용을 다시 만든다(`before`, 세 번까지). 못 만들면 오류이고 journal이 남는다 | `TestR4CodexH4AnUndoingWhoseStagedOriginalIsGone` | 보았다 (게시에 revision의 내용) |
| R4-H5 High: shared의 해소가 personal의 고친 파일을 덮는다 | Syncer 쪽 | `manage.go` `lockState`·`recordOf`·`ResolveIn`·`scopeOf`, `cmd/worker/config.go`의 `--personal`·`--shared` | `r5s_resolve_test.go`(다섯), `r5s_scope_test.go`(다섯), `cmd/worker/config_resolve_test.go` | 그 구현자의 보고: `r5s_resolve_test.go`의 다섯이 실패했다(20초 기다림, personal 파일이 바뀜) |
| R4-H6 High: 답 없는 제안이 불확실한 경로를 다시 보낸다 | Syncer 쪽 | `uncertain.go` `offer`·`planFor`·`waits`·`waitingAmong`·`noneWaits`, `sync.go` `publish`·`resend` | `r5s_unanswered_test.go`(둘), `r5s_onecheck_test.go` | 그 구현자의 보고: 둘이 실패했다 |
| R4-H7 High: 명령의 journal 오류가 끝나지 않은 돌려 놓기를 버린다 | 엔진 | `conclude`·`unfinished`(끝 하나: 남은 `Save`·`Moving`이 있으면 journal이 남는다), 명령과 `put`의 끝 | `TestR4CodexH7ACommandWhoseJournalFailsKeepsWhatIsUnfinished`, `TestR4CodexH7APutThatFailsMidwayKeepsItsJournal` | 둘 다 보았다 (journal이 없어졌다) |
| R4-H8 High: 마지막 치우기가 알아보지 못한 객체를 지운다 | 엔진 | `setAsidePath`(배타적 rename), `keptAlone`·`asideUnswapped`, `keepByLink`(확인한 이름만 지운다), `copyWhole`(자르지 않는다). **마지막 걸음(확인한 뒤 이름으로 지우는 순간)은 고치지 않았다: Q-B** | `TestR4CodexH8WhatIsKeptByACopyIsWhole`, `…ANameIsRemovedOnlyWhileItHoldsWhatWasKept`, `…WhatIsKeptReplacesNothing` | 첫째는 보았다. 둘째·셋째는 그 순간을 만드는 seam이 `d02c806`에 없어 거기서는 "그 경계를 지나지 않았다"로 실패한다: seam만 더한 사본(`d02c806`과 제품 code의 diff 11줄: `placement.go` 2, `dirfd_unix.go` 9)에서 결함으로 실패하는 것을 보았다 |
| R4-H9 High: 맞바꾸기 없는 되돌리기가 확인하지 않은 내용을 게시한다 | 엔진 | `backHeld`: 되돌려 놓은 뒤 읽어 본다. 다르면 불확실 | `TestR4CodexH9WhatAnUndoingWithoutAnExchangePutsBackIsReadBack` | 보았다 |
| R4-H10 High: 잘린 journal 기록이 그 뒤의 기록을 숨긴다 | 엔진 | `ledger.go`: journal version 4, `gen`·`g`, `replay`, `openLog`(자르고 덧붙인다), `createLog`, `removeJournal` | `TestR4CodexH10ARecordAfterATornLineIsRead`(둘), `…TheLogOfAnotherJournalIsNotRead`, `…ALogDamagedInTheMiddleIsRefused`, `TestR4WhatAStartReadsOfAJournalCutAnywhere` | 앞의 넷은 보았다. 마지막은 `d02c806`에서도 통과한다(지키는 test다: 고친 것이 온전한 log 읽기를 깨지 않는다) |
| R4-M1 Medium: 불확실이 보이지 않게 된 채 남는다 | Syncer 쪽 | `uncertain.go` `sees`·`seesWaiting`·`shown`·`reportable`, `scan.go`, `status.go` `ScopeStatus.Uncertain`, `cmd/worker/config.go` `describeChanges` | `r5s_uncertain_test.go`, `r5s_scope_test.go`의 `TestR5S3TheStatusNamesTheScopeOfWhatWaits` | 그 구현자의 보고: `r5s_uncertain_test.go`의 셋이 실패했다 |
| R4-M2 Medium: 윗 directory가 옮겨져도 지움이 성공으로 끝난다 | 엔진 | `takeOut`: 파일이 없을 때 그 directory가 있는지 본다. 없으면 `apply.changed_meanwhile` | `TestR4CodexM2AParentMovedAwayDuringARemovalIsNotApplied` | 보았다 (적용된 것으로 적혔다) |
| R4-M3 Medium: 보통 저장과 지움에 거짓 불확실 (관찰 둘) | 엔진 (둘째만) | 둘째 관찰: `unplace`·`withdraw`가 그 자리의 다른 것을 사용자의 것(`User`)으로 적는다. **첫째 관찰(멈춘 뒤 돌아온 저장의 표시)은 고치지 않았다: Q-A** | `TestR4CodexM3ADeletionAfterThePlacementIsAnOrdinaryChangeWhenUndone`(둘), 그리고 기대를 바꾼 `TestH3ARemovalBeforeTheUndoingIsNotUndone` | 둘째 관찰의 셋은 보았다. 첫째는 돌리지 않았다 |
| R4-M4 Medium: 맞바꾸기·배타적 rename·link가 없는 곳에서 치우기가 끝나지 않는다 | 엔진 | `unlinkHeld`→`unlinkSeen`, `clean`(하나씩 옮길 수 없으면 통째로 보관), `giveHeld` | `TestR4CodexM4CleaningEndsWhereNothingIsRenamedOrLinked` | `d02c806` 그대로에서는 통과한다(staging 안의 rename과 link를 막는 seam이 없어 아무것도 막지 못한다: 빈 통과). seam만 더한 사본에서 "look 2: unsupported operation"으로 실패하는 것을 보았다 |
| R4-M5 Medium: 조용한 시간의 두 순서가 쓰다 만 내용을 게시한다 | 없음 | **고치지 않았다: Q-C** (R4-M6과 함께 설 수 없다) | 두지 않았다 | 돌리지 않았다 (2026-12-26 추가) 결정 29의 6번 뒤에도 code는 그대로다. **닫힌 것으로 세지 않는다**: 두 재현이 전부터 승인된 12초 정책의 한계(ADR-037 "남는 한계" 3·4)에 드는 경우이면 그 한계로 닫히고, 아니면 새 허용이 없으므로 결함으로 남는다. 다시 돌리지 않았다: reviewer가 9차에서 판정한다 |
| R4-M6 Medium: 시각만 바뀌는 것이 끝난 저장을 한없이 늦춘다 | 없음 | **고치지 않았다: Q-C** | 두지 않았다 | 돌리지 않았다 (2026-12-26 추가) 결정 29의 6번이 그 규칙을 유지했다: 이 finding이 적은 동작은 이제 적힌 한계다(code의 변경이 아니라 결정이 닫는다). 규칙을 붙드는 test: `TestTheAgeOfAFileThatWasOnlyTouched`, `TestATouchedChangeKeepsItsAgeWhenItsFileHoldsTheSame`, `TestTouchingAFileDoesNotPutItOff` |
| R4-M7 Medium: 여느 forbidden 게시가 거절의 보류를 지나친다 | Syncer 쪽 | `sync.go` `heldBack`(`holdKey`를 대신한다), `statementOf` | `r5s_refused_test.go` | 그 구현자의 보고: 여섯 look에 다섯 번 보냈다(이제 한 번) |
| R4-M8 Medium: 30초 주장에 맞는 한계가 없다 | 없음 | **고치지 않았다: Q-D.** `P1_GATE_SMOKE.md`의 "모든 경우 28초"만 고쳤다(Claude R4-L2) | 두지 않았다 | 돌리지 않았다 (2026-12-26 추가) 결정 29의 7·8번: 재시작과, 실제 disk I/O 오류·연결 장애의 경우는 30초 약속의 밖으로 정해졌다(그 부분은 닫힌다). **큰 revision의 부분은 열려 있다**: 예외가 아니고, 두 Mac에서 파일 1,000개와 그 이상의 revision을 두 방향으로 재어 30초 안임을 보이거나 넘으면 고쳐야 닫힌다(task 기록의 수용 기준, gate 전) |
| R4-M9 Medium: `WaitDelay`가 git의 일시 실패를 한 시간 거절로 만든다 | Syncer 쪽 | `repo.go` `saidNo`(`has`·`ingest`·`whole`·`files`): 끝까지 돌아 0이 아닌 값으로 끝난 git만 답이다. `internal/gitexec`의 값은 건드리지 않았다(task 밖) | `r5s_git_test.go` | 그 구현자의 보고: 세 경우가 실패했다 |
| R4-M10 Medium: matrix의 판정이 계약 위반을 통과시킨다 | 엔진 | `matrix_test.go`의 판정과 칸(아래 "matrix") | `TestPlacementInterleavings`, `TestR4CodexM10TheOracleSeesAMarkThatIsMissing`, `TestR4CodexM10AStopRightBeforeAMoveEndsTheRun`, `TestR4WhatIsProposedAfterAnOutcome` | `…AStopRightBeforeAMove…`의 stop 셋은 보았다(멈춤이 버려졌다). 나머지는 판정 자체의 test이거나 `d02c806`에서도 통과한다: 판정이 세졌다는 근거는 mutation이다(아래) |
| "Durability" Medium: directory를 여는 오류를 지나친다, 새 윗 directory를 내리지 않는다, `keyfile.Replace` 뒤와 journal을 지운 뒤 directory를 내리지 않는다, `undo`가 `mark`보다 먼저 치운다 | 엔진 | `flushDirs`, `writeJSON`, `removeJournal`, `createLog`, `conclude` | `TestR4ADirectoryThatCannotBeFlushedIsAnError`, `TestR4TheMarkIsWrittenBeforeAnythingIsCleaned` | 둘 다 보았다. 윗 directory와 rename 뒤의 fsync는 **test가 없다**: 전원을 끊지 않고는 보이지 않는다(code만 있다) |
| §4 Version-1: `fromVersion1`이 읽기 오류를 지나친다 | 엔진 | `fromVersion1`이 오류를 돌려주고 `tree.recover`가 journal을 남긴다 | `TestR4AVersionOneJournalWhosePathCannotBeReadStays` | 보았다 |
| §4 Version-2 journal (Low) | 엔진 | 읽지 않고 거절한다(2와 3). 오류가 runbook을 가리킨다 | 없음 | 해당 없음. ADR-037 결정 A 6과 RECOVERY에 운영자의 절차를 적었다 |
| §4 "쥐고 있는 동안만 identity를 믿는다"는 말이 부정확하다 | 엔진 | code 변경 없음 | 없음 | ADR-037 결정 A의 "(ㄴ)·(ㄹ)이 실제로 뜻하는 것"에 견주는 곳 넷과 그 조건을 적었다 |
| §6 Low·Backlog: 설명되지 않은 시간 관찰 하나에 계측을 더한다 | 없음 | 하지 않았다 | 없음 | backlog 목록 |
| §7 Low·Backlog: 끝난 제안의 bundle이 남는다 | Syncer 쪽 | `sync.go` `follow`: 답을 기다리는 제안이 없으면 `sent.bundle`을 지운다 | `TestR5S6TheKeptBundleGoesWhenNothingWaitsForAnAnswer`, `…StaysWhileAProposalWaits` | 그 구현자의 보고에 없다 |
| §8 6 Low·Backlog: macOS의 묶음 `F_FULLFSYNC`를 실제 장비에서 확인한다 | 없음 | 하지 않았다 | 없음 | backlog 목록 |
| §9: ADR-037의 부정확한 문장, RECOVERY의 state directory 목록 | 엔진 | ADR-037(결정 A 1·2·4·5·6·8·10, 열린 질문, 검증), RECOVERY("journal이 남았다, 거절되었다") | 해당 없음 | 해당 없음 |
| §9: 저장 형식의 변경에 소유자의 명시 승인이 없다 | 없음 | 아래 "소유자의 승인이 필요한 것" | 해당 없음 | 해당 없음 |

**새 문맥 Claude의 finding**

| finding (reviewer의 심각도) | 누가 | code | test | `d02c806`에서 실패를 보았는가 |
|---|---|---|---|---|
| R4-M1 Medium: shared의 불확실을 풀 수 없다(자기 lock을 20초 기다린다) | Syncer 쪽 | Codex R4-H5의 줄 | 그 줄 | 그 줄 |
| R4-M2 Medium: 표시가 보이지 않은 채 게시와 적용을 막는다 | Syncer 쪽 | Codex R4-M1의 줄 | 그 줄 | 그 줄 |
| R4-L1 Low: forbidden으로 거절된 첫 제안을 look마다 다시 보낸다 | Syncer 쪽 | Codex R4-M7의 줄 | 그 줄 | 그 줄 |
| R4-L2 Low: `P1_GATE_SMOKE.md`의 "모든 경우 28초 이하" | 엔진 | `docs/runbooks/P1_GATE_SMOKE.md`의 그 문장: 표의 모든 줄이 28초이고, 표가 기대는 가정과 그 밖의 경우를 적었다 | 해당 없음 | 해당 없음. **gate 문서의 변경이다: 소유자의 승인 목록에 넣었다** |
| R4-L3 Low·Backlog: journal의 log가 머리에 묶여 있지 않다 | 엔진 | Codex R4-H10의 줄(기록마다 journal의 표) | `TestR4CodexH10TheLogOfAnotherJournalIsNotRead` | 보았다 |
| R4-L4 Low·Backlog: matrix와 fixture가 가르지 못하는 것 넷 | 엔진 (일부) | MX1·MX7: 이제 matrix가 잡는다(mutation N02·N03). `m.parent`를 켜는 행동은 칸에 넣지 **않았다**. 한 묶음 안에서 경로가 엇갈리는 칸은 넣지 **않았다**(`z.md`가 실제로 놓이는 것까지다). `run_test.go`의 `saved.stayed("")`는 건드리지 **않았다** | `TestPlacementInterleavings` | 해당 없음. 하지 않은 셋은 backlog 목록 |
| R4-L5 Low·Backlog: `internal/gitexec`의 `WaitDelay` 1초 | Syncer 쪽 (읽는 쪽만) | Codex R4-M9의 줄. 그 값 자체는 task 밖이라 그대로다 | 그 줄 | backlog 목록 |
| R4-L6 표현: 표시가 치우기보다 먼저라는 문장 | 엔진 | 순서를 고쳤다(`conclude`: 표시 뒤에 치운다. `undo`는 치우지 않는다) | `TestR4TheMarkIsWrittenBeforeAnythingIsCleaned` | 보았다 (첫 지움 때 표시가 없었다) |

### 불변식 × 들어가는 길

원인 기록이 약속한 표다(위 "이번에 바꾸는 방법" 2). 칸은 그 길에서 그 불변식을 보는 test이고, 없는 칸은 없다고 적는다. "matrix"는 `TestPlacementInterleavings`의 칸이 그 길을 지난다는 뜻이다(칸은 `tree.apply`·`tree.recover`까지다: 게시는 보지 않는다).

| 불변식 | 적용 중 | 되돌리기 | 명령 | 복구 |
|---|---|---|---|---|
| 나온 저장은 제자리에 간다 | `TestR3CodexH2aASaveRightBeforeTheMoveEndsInPlace`, `TestR3ClaudeASaveBetweenTheReadingAndTheMove`, matrix | `TestR3CodexH2bASaveRightBeforeTheWithdrawal`, matrix(되돌리는 맞바꾸기 바로 전의 저장) | `TestR4CodexH7ACommandWhoseJournalFailsKeepsWhatIsUnfinished`, `TestR3CodexH2bACommandStoppedBeforeASaveWentBack` | `TestR4CodexH3ASaveRightBeforeTheExchangeOfARecovery`, `…ARecoveryStoppedBeforeItsExchangeIsTakenUp`, `TestR3CodexH2bACorrectiveExchangeCutShort`, matrix |
| 뒤의 지움은 보통 변경이다 | matrix(저장이 나온 뒤 경계마다의 지움) | `TestR4CodexM3ADeletionAfterThePlacementIsAnOrdinaryChangeWhenUndone`, `TestH3ARemovalBeforeTheUndoingIsNotUndone` | **없다**: 명령은 한 경로만 놓고 다른 경로를 되돌리지 않는다. 같은 함수(`correct`)를 지나지만 명령으로 돌린 test는 없다 | `TestR4CodexH3ADeletionAfterASaveCameOutIsNotUndoneAfterAStart` |
| 두 끝이 다 비면 불확실이다 | `TestR4CodexH2ARemovalWhoseFileIsGoneWhileApplyingIsNoDeletion` | 이 길에서는 꼴이 다르다: 되돌려 놓을 것이 없어졌으면 앞 내용을 다시 만들고, 못 만들면 journal이 남는다. `TestR4CodexH4AnUndoingWhoseStagedOriginalIsGone`, `TestR3CodexH5aWhatGoesBackIsVerified` | **없다**: `resolve --theirs`의 지움도 `takeOut`을 지나지만 명령으로 돌린 test는 없다 | `TestR3CodexH1ARemovalCutShortIsNoPublishedDeletion`, `TestCodexH1InterruptedRemovalIsNoDeletion` |
| 확인하지 않은 것은 표시 없이 되돌려 놓이지 않는다 | **Q-A를 기다린다**(R4-H1: 지금은 표시 없이 돌려 놓는다). 놓기 전의 staged 파일은 `TestH5AStagedFileReplacedBeforeTheExchangeIsNotPlaced`, `TestH5AStagedFileChangedAfterItWasVerifiedIsAConflict` | `TestR4CodexH9WhatAnUndoingWithoutAnExchangePutsBackIsReadBack`, `TestR3CodexH5aWhatGoesBackIsVerified` | `TestR3CodexH5bACommandThatEndsUncertainIsMarked` | `TestR3CodexH2bACorrectiveExchangeCutShort`(멈춘 뒤 찾은 저장은 표시된다: 이것도 Q-A에 걸려 있다), `TestCodexH1VersionOneJournalStates` |
| 끝나지 않은 일이 있으면 journal은 남는다 | `TestR4CodexH7APutThatFailsMidwayKeepsItsJournal`, matrix(멈춘 칸은 journal을 남기고 복구가 끝낸다) | `TestR4CodexH4AnUndoingWhoseStagedOriginalIsGone` | `TestR4CodexH7ACommandWhoseJournalFailsKeepsWhatIsUnfinished` | `TestR4CodexH3ARecoveryStoppedBeforeItsExchangeIsTakenUp`, `TestR4AVersionOneJournalWhosePathCannotBeReadStays` |

### matrix (`TestPlacementInterleavings`): 판정과, 칸이 한 일

- **바꾼 것.** (1) 표시를 양쪽으로 본다: 옮긴 직후 Worker가 읽기 전에 사용자가 그 자리를 바꾼 칸은 표시가 **있어야** 하고, 멈춘 칸이라도 아무도 그 경로와 staging에 손대지 않았으면 표시가 **없어야** 한다. 멈춘 칸의 표시가 I1을 면하게 하는 것은 staging을 누가 건드렸을 때뿐이다(전에는 멈춤만으로 면했다). (2) 넣은 멈춤이 그 run을 끝냈는지 본다(run이 오류로 끝났거나 journal을 남겼다). 끝내지 못한 멈춤, 아무것도 바꾸지 않은 행동, 지나지 않은 경계는 그 칸을 "한 일이 없는 칸"으로 만든다: 따로 세고 종류별로 log에 적는다. (3) 실패하는 적용은 둘째 변경(`z.md`)을 옮긴 직후에 한 번 실패한다: 첫 변경은 놓여 있다. (4) 아무도 건드리지 않은 적용은 적용된 것으로 적혀야 하고, 실패한 revision의 파일(`z.md`)이 남으면 안 된다. (5) 실패한 칸은 그 run들이 돌려준 오류를 함께 적는다. (6) `tree.move`의 `rename` 경계가 `errNoSwap`만 듣던 것을 고쳐(엔진) 그 경계의 멈춤이 run을 끝낸다.
- **수.** macOS(APFS), 합친 tree: 26,934칸, 실패 0. 그 가운데 18,628칸은 넣은 행동이 모두 무엇인가를 했고, 8,306칸(31%)은 한 일이 없는 칸이다. 한 일이 없는 칸의 종류: 있는 자리에 만들기 2,435, staging에 없는 파일을 제자리에서 쓰기 2,772, 없는 것을 지우기 1,557, staging에 없는 파일을 rename으로 바꾸기 1,124·link로 바꾸기 984, staged 이름을 먼저 만들기(이미 있다) 294, staging이 없을 때 link로 바꾸기 148, 제자리 쓰기 10. 멈춤이 run을 끝내지 못한 칸은 0.
- **새 판정을 `d02c806`의 엔진에 대면.** 통과한다: 24,186칸, 실패 0, 한 일이 없는 칸 7,814(그 가운데 멈춤이 run을 끝내지 못한 것 49). 곧 **matrix만으로는 리뷰 4차의 결함을 하나도 찾지 못한다**: 그것들은 이름한 재현이 찾는다. 판정이 세졌다는 근거는 아래 mutation(N02·N03·N16·N21·N23)이고, 그 넷은 전의 판정이 통과시키던 것(Claude의 MX1·MX7)과 같은 종류다.
- **새 판정이 새 엔진에서 찾은 것.** 5회차의 엔진을 처음 돌렸을 때 39칸이 실패했다(`r5/out/pkg_1.out`): 새 파일을 놓다 실패한 뒤, 되돌리는 동안 누가 staging의 그 이름에 파일을 두면 `settle`이 그것을 "나온 저장"으로 읽어 그 자리에 놓았다. 아무것도 바꾸지 않는 옮기기(그 자리가 비어 있었다)에서는 나오는 것이 있을 수 없다: 그렇게 고쳤다(`settle`의 `from.ID == ""` 갈래). 3차의 재현 `TestCodexH1InterruptedRemovalIsNoDeletion`이 멈춤을 staging 행동보다 먼저 넣어 이름이 말하는 것을 돌리지 않고 있었던 것도 (2)가 찾았다.
- **보이지 못하는 것.** 옮긴 뒤 나온 것을 열기 전의 staging 행동(Q-A를 기다린다). 사건 넷 이상. 게시(칸은 엔진의 끝까지다: 끝난 꼴 뒤에 실제로 제안되는 것은 `TestR4WhatIsProposedAfterAnOutcome`과 재현들이 `personal/`에서 본다). 윗 directory를 바꾸는 행동, 한 묶음 안에서 엇갈리는 경로(Claude R4-L4). 전원이 끊기는 경우(칸은 fsync 없이 돈다). 한 일이 없는 칸이 셋에 하나쯤이므로 칸의 수는 덮은 넓이가 아니다. Linux의 실행은 CI가 한다: 이 PC에는 Linux의 Go 환경이 없다.

### Mutation (5회차에 더한 것을 하나씩 깨고, 이름한 test나 matrix가 잡는지)

scratch의 `r5/mutations5.py`와 `r5/out/mutations5.out`. 합친 tree(`50e7a54`의 code)에서 돌렸다. 파일을 고치고, 그 test를 돌리고, 읽어 둔 내용으로 되돌린다.

| | 깬 것 | 잡은 것 | 결과 |
|---|---|---|---|
| N01 | 저장을 그 자리에 무엇이 있든 돌려 놓는다 (R4-H3 첫 순서) | `TestR4CodexH3ADeletionAfterASaveCameOut…` | 잡았다 |
| N02 | 멈춘 뒤 나온 것을 돌려 놓지 않고 보관한다 (Claude MX1) | matrix. 이름한 test로도 따로(`…H3ARecoveryStopped…`, `…H7ACommand…`) | 둘 다 잡았다 |
| N03 | 멈춘 뒤 하지 않은 옮기기를 불확실로 표시한다 (Claude MX7) | matrix | 잡았다 |
| N04 | 두 끝에 다 없는 지움을 한 것으로 적는다 (R4-H2) | `TestR4CodexH2…` | 잡았다 |
| N05 | 한 끝이 없다는 맞바꾸기를 되돌린 것으로 끝낸다 (R4-H4) | `TestR4CodexH4…` | 잡았다 |
| N06 | 맞바꾸기 없이 되돌려 놓은 것을 읽어 보지 않는다 (R4-H9) | `TestR4CodexH9…` | 잡았다 |
| N07 | 남은 일이 있어도 journal을 지운다 (R4-H7) | `TestR4CodexH7…` 둘 | 잡았다 |
| N08 | 잘린 줄 뒤에 덧붙인다 (R4-H10) | `TestR4CodexH10ARecordAfterATornLineIsRead` | 잡았다 |
| N09 | 어느 journal의 기록이든 읽는다 (R4-H10, Claude R4-L3) | `TestR4CodexH10TheLogOfAnotherJournalIsNotRead` | 잡았다 |
| N10 | directory가 없는 파일을 남이 지운 것으로 본다 (R4-M2) | `TestR4CodexM2…` | 잡았다 |
| N11 | link로 보관한 뒤 이름을 확인 없이 지운다 (R4-H8) | `TestR4CodexH8ANameIsRemovedOnlyWhileItHoldsWhatWasKept` | 잡았다 (처음 쓴 꼴은 compile되지 않았다: 고쳐 다시 돌렸다) |
| N12 | 보관하는 복사를 revision 파일의 한도에서 자른다 (R4-H8) | `TestR4CodexH8WhatIsKeptByACopyIsWhole` | 잡았다 |
| N13 | 배타적 rename도 link도 없는 곳에서 지우지 않는다 (R4-M4) | `TestR4CodexM4…` | 잡았다 |
| N14 | 열지 못한 directory를 지나친다 (Durability) | `TestR4ADirectoryThatCannotBeFlushedIsAnError` | 잡았다 |
| N15 | 표시보다 먼저 치운다 (Claude R4-L6) | `TestR4TheMarkIsWrittenBeforeAnythingIsCleaned` | 잡았다 |
| N16 | 맞바꾼 직후 제자리에서 쓰인 파일을 놓인 것으로 센다 (있어야 할 표시) | matrix | 잡았다 |
| N17 | 놓인 뒤 사용자가 한 일을 되돌릴 때 불확실로 표시한다 (R4-M3 둘째) | `TestR4CodexM3…` | 잡았다 |
| N18 | version 1 journal의 읽지 못한 경로를 지나친다 | `TestR4AVersionOneJournalWhosePathCannotBeReadStays` | 잡았다 |
| N19 | staging 자리의 파일을 보관 이름에 무엇이 있든 rename한다 (R4-H8) | `TestR4CodexH8WhatIsKeptReplacesNothing` | 잡았다 |
| N20 | 첫 저장이 돌아갈 때 나온 둘째 저장을 보관한다 (R4-H3 둘째 순서) | `TestR4CodexH3ASaveRightBeforeTheExchangeOfARecovery`, `TestR3CodexH2bACorrectiveExchangeCutShort` | 잡았다 |
| N21 | 꺼낸 자리에서 멈춘 뒤 찾은 저장을 보관한다 | `TestR3CodexH2bASaveRightBeforeTheWithdrawal`, matrix | 잡았다 (matrix 42칸) |
| N22 | 가운데가 상한 log를 거기까지만 읽는다 (R4-H10) | `TestR4CodexH10ALogDamagedInTheMiddleIsRefused` | 잡았다 |
| N23 | 실패한 둘째 변경의 옮기기를 판단하지 않고 지나친다 (첫 변경이 놓인 채 실패하는 칸) | matrix | 잡았다 (4,328칸) |
| M25 | (4회차의 것) 볼 수 없는 경로가 옮기기 전의 확인을 지난다 | `TestR3CodexN2…`, `TestR4CodexM2…`, `TestCodexN2…`, matrix | **잡지 못했다.** 4회차에는 "같은 동작"이라고 적었다. 그 말을 거둔다: 이름한 실행에서 옮기기 자체가 거절하는 것만 보았고, 그 밖의 실행에서 같다는 것은 보이지 않았다(Codex). 읽은 것(돌리지 않았다): 확인과 옮기기 사이에 그 directory가 되돌아오면 깨진 쪽은 파일을 꺼냈다가 "나온 저장"으로 돌려 놓고 `apply.changed_meanwhile`로 끝난다. 끝은 같아 보이지만 그 사이의 옮기기가 다르다. 죽이는 test는 두지 않았다: backlog 목록 |

matrix가 잡은 것 가운데 N02·N03은 리뷰 4차의 Claude가 "matrix를 지나고 이름한 test만 잡는다"고 한 mutation과 같은 종류다(MX1·MX7).

### 바뀐 기존 test

- `TestH3ARemovalBeforeTheUndoingIsNotUndone`(`placement_test.go`): 놓인 뒤의 지움을 불확실로 기대하던 것을, 리뷰 4차(Codex R4-M3의 둘째 관찰)대로 표시 없음으로 바꿨다. 다른 PC가 그 파일을 바꿨으므로 뒤따르는 look에서 보통 충돌이 되고, 어느 쪽도 게시되거나 놓이지 않는다는 것을 본다. reviewer의 요구로 기대가 뒤집힌 test다.
- `TestR3CodexN5TheJournalIsNotWrittenAgainForEachFile`(`review3_sync_test.go`): log의 크기 한도를 파일마다 1,024 byte에서 2,048 byte로 올렸다. 기록마다 journal의 표(23 byte)가 붙어 400개의 log가 425,354 byte(파일마다 1,063)가 되었다. 이 test가 지키는 것은 "제곱으로 늘지 않는다"이고 그것은 그대로다(기록 수 ≤ 파일의 네 배, 머리를 다시 쓰지 않는다, fsync 횟수도 그대로 본다). **한도를 푼 것이므로 reviewer가 보아야 한다.**
- `TestCodexH1InterruptedRemovalIsNoDeletion`(`review3_test.go`): 멈춤이 staging 행동보다 먼저 와서 이름이 말하는 것을 돌리지 않고 있었다. 순서를 고치고 표시를 묻는다. `reproduce`는 이제 한 일이 없는 재현을 실패로 본다.
- `cmd/worker/main_test.go`: 충돌 줄의 꼴(`conflict, in personal: …`). (2026-12-25, 6회차: 그 꼴은 main의 것으로 돌아갔고 이 파일은 main과 같다. 위 "리뷰 5차의 수정".)

### 실행한 명령과 결과 (합친 tree `28e1452`의 code, macOS arm64, 구현한 agent의 실행: 독립 검증이 아니다)

| 명령 | 결과 |
|---|---|
| `go test -race -count=1 ./internal/worker/configsync/` | ok 481.437초 (`r5/out/final_race.out`) |
| 이름한 재현과 matrix: `go test -count=1 -v -run 'TestR4\|TestR5S\|TestR3\|TestCodex\|TestClaude\|TestH[0-9]\|TestM[0-9]\|TestDecision28\|TestPlacementInterleavings' ./internal/worker/configsync/` | ok 111.929초, top-level test 93개 통과·실패 0, matrix는 위의 수 (`r5/out/final_named.out`) |
| `go test -count=1 ./internal/worker/... ./cmd/worker/...` | ok: `internal/worker` 190.373초, `internal/worker/configsync` 314.699초, `cmd/worker` 1.523초 (`r5/out/final_pkgs.out`) |
| `GOOS=darwin\|linux\|windows\|freebsd go vet ./internal/worker/... ./cmd/worker/...` | 넷 모두 exit 0 (`r5/out/final_vet.out`) |
| `gofmt -l internal/ cmd/` | 출력 없음 |
| `scripts/validate_bundle.py` | exit 0 (`PASS: 30 policies / 30 trace rows / 30 acceptance cases`) |
| `git diff --check` | exit 0 |
| 더한 줄에서 사적인 정보(host 이름, IP, 계정, home 경로) 찾기 | `d02c806` 뒤에 더한 줄(4,131줄과 이 기록)에서 찾은 것 없음(걸린 것은 Go의 `go/token` package 이름 셋) |
| `d02c806`의 code에 새 test를 넣어 돌리기(고치기 전의 실패) | 위 표의 "보았다"들. `r5/out/before_d02c806.out`, `before_d02c806seam.out`, `before_d02c806_final.out`, `before_d02c806_m10.out` |
| mutation 24개 + M25 | 24개 잡음, M25 잡지 못함 (위) |
| 적용의 비용을 다시 재기 | 표본 둘만 쟀다(4회차는 다섯). 200개 0.29–0.31초·0.31–0.34초, 500개 0.45–0.51초·0.59–0.67초, 1,000개 0.78–0.83초·1.02–1.03초, 1,500개 1.02–1.06초·1.52–1.53초, 2,000개 1.34–1.39초·1.90–1.93초(처음 적용·전부 바꾸기). `r5/out/apply_r5.out` |

**깨끗이 나오지 않은 것, 하지 않은 것.**

- Linux·Windows·FreeBSD에서는 돌리지 않았다: 이 PC에 그 환경이 없다. `go vet`으로 build만 보았다. Linux의 실행은 CI다(이 commit들은 아직 push되지 않았다).
- `make check`는 돌리지 않았다(이 회차가 요구한 목록에 없다): 총괄 agent가 push한 뒤의 CI가 한다.
- 윗 directory의 fsync, rename 뒤의 directory fsync, journal을 지우는 순서의 fsync는 code로만 있다: 그것을 보이는 test가 없다(전원을 끊지 않고는 볼 수 없다).
- 5회차의 엔진은 적용마다 directory fsync가 몇 번 더 있다(머리 뒤, log를 만든 뒤, 지울 때 둘, 장부를 쓸 때마다, 끝에서 scope directory까지의 윗 directory). 같은 측정(4회차에 쓴 scratch의 test `TestZZMeasureApplication`: 저장소에 없다. 이 PC, 받는 쪽 `Once` 전체)을 합친 tree에서 표본 둘로 다시 쟀고(위 표), 4회차의 중앙값(200개 0.3초·0.4초, 1,500개 1.5초·2.1초, 2,000개 1.6초·2.3초)보다 느리지 않았다. 표본이 둘이고 그때와 PC의 부하가 달라 "느려지지 않았다"의 근거로는 약하다: ADR-037 결정 A 10의 값은 4회차의 것 그대로 두고 이 사실을 덧붙였다.
- M25는 잡히지 않는다(위).
- Syncer 쪽 구현자가 남긴 것(그 보고 그대로): (가) scope를 주지 않은 `--theirs`가 어느 scope에서도 기다리지 않는 경로면 `personal/`의 고친 파일을 버린다(문서대로의 명령이다). (나) git이 exit 128로 답하는 PC 쪽 고장은 여전히 `revision.missing`·`pack.incomplete`이다. (다) 가장 새 저장이 익기 전의 거절은 한 번 더 보내게 한다. `d02c806`이 쓴 옛 꼴의 거절 기록도 한 번 더 보내게 한다. (라) `config diff`는 `personal/`만 본다. (마) `r5s_unanswered_test.go`의 둘은 darwin과 linux에서만 build되고 `r5s_git_test.go`는 Windows에서 건너뛴다. (바) Control Plane의 보고에는 "사용자를 기다린다"는 칸이 없다(ADR-037 한계 12). 이것들은 ADR-037 "남는 한계"의 12–16에 닫히지 않은 것으로 적었다.

### 소유자의 답을 기다리는 것 (고치지 않았다)

| 질문 | 걸린 finding | 지금의 code |
|---|---|---|
| Q-A 맞바꿔 나온 것이 Worker가 쥐고 있던 객체가 아닌 경우 | Codex R4-H1, R4-M3의 첫째 관찰 | 적용 중: 제자리에 돌려 놓고 보통 변경. 멈춘 뒤: 제자리에 돌려 놓고 불확실 |
| Q-B 마지막 치우기의 순간에 Worker의 directory에 다른 프로그램이 두는 객체 | Codex R4-H8의 마지막 걸음 | 이름이 쥔 객체임을 확인한 직후 이름으로 지운다. 남은 곳 넷은 ADR-037 "열린 질문" Q-B |
| Q-C 시각·metadata만 바뀐 파일 | Codex R4-M5, R4-M6 | 수정 시각이 바뀌면 다시 세고, mode·소유자·link만이면 이어 센다 |
| Q-D N26·N27 밖의 시간 | Codex R4-M8 | process가 다시 시작하면 한 번 31–39초. 약 1,000개 이상의 revision은 2초를 넘을 수 있다 |

### 소유자의 승인이 필요한 것 (merge 전. 아직 승인된 것이 없다)

- **저장 형식의 변경**([ADR-018](../../../docs/adr/ADR-018.md) 결정 5: 두 reviewer가 모두 요구했다). journal version 4(총괄 agent의 목록에는 "version 3"으로 적혀 있다: 5회차에 기록마다 journal의 표를 넣으면서 4로 올렸다. 2와 3은 이 branch의 앞선 commit만 썼고 거절한다), 덧붙여 쓰는 log `journal.log`, 장부의 상태 `uncertain`, 보관하는 제안 bundle `sent.bundle`. **옛 Worker(main의 build)로 되돌리면**: version 4의 journal은 "the journal is of another version"으로 거절되어 그 scope에서 아무것도 하지 않는다. 장부는 version이 2 그대로라 읽히지만 그 Worker는 `uncertain`을 모르고, 장부를 다시 쓸 때 그 표시를 잃는다: 그 경로는 그 뒤 보통 변경으로 다뤄진다(`personal/`에서는 게시될 수 있다). `journal.log`와 `sent.bundle`은 모르는 파일로 남는다. 장부의 version을 3으로 올려 옛 Worker가 읽지 못하게 할지는 이 승인과 함께 정할 일이다: 이 회차는 바꾸지 않았다. 운영자의 절차는 RECOVERY "journal이 남았다, 거절되었다"에 있다.
- **`docs/runbooks/P1_GATE_SMOKE.md`의 한 문장**(Claude R4-L2): gate 절차 문서다. 바꾼 것은 "모든 경우 28초 이하다"를 ADR-037 결정 C가 세운 말로 고친 것 하나다.
- 앞선 회차부터의 것은 그대로다(`golang.org/x/sys`의 직접 의존성: 결정 27이 승인했다).
- Q-A–Q-D의 답 가운데 수용된 한계를 넓히거나, 시각 변경에 대한 보호를 약하게 하거나, 시간의 예외를 더하는 것은 그 자체가 소유자의 결정이다.

### backlog로 가는 것 (총괄 agent가 registry에 등록한다: 번호는 merge 때 받는다)

1. matrix: 윗 directory를 바꾸는 행동을 칸에 넣는다. 한 묶음 안에서 엇갈리는 경로의 칸. `run_test.go`의 `saved.stayed("")`가 그 저장이 아니라 run의 어느 저장이든 받아 주는 것(Claude R4-L4).
2. matrix: 한 일이 없는 칸을 만들지 않는다(행동이 할 수 있는 경계에만 넣는다). 지금은 세고 적기만 한다.
3. M25(볼 수 없는 경로가 옮기기 전의 확인을 지나는 mutation)를 죽이는 test, 또는 그 확인이 군더더기라는 증명.
4. `internal/gitexec`의 `WaitDelay` 1초(Claude R4-L5, Codex R4-M9의 뿌리. 이 task 밖의 파일이다)와, git의 exit 128을 PC 쪽 고장과 가르는 것.
5. 전원이 끊기는 경우의 내구성을 실제 장비에서 확인한다: macOS의 묶음 `F_FULLFSYNC`(Codex §8의 6), journal의 순서(ADR-037 결정 A 10의 표).
6. 설명되지 않은 시간 관찰 하나에 계측을 더한다(Codex §6).
7. Control Plane의 보고에 "사용자를 기다리는 경로"를 싣는 계약 칸(ADR-037 한계 12).
8. `config diff`가 `shared/`의 불확실한 경로를 보여 주게 한다. scope를 주지 않은 `--theirs`의 뜻(ADR-037 한계 13·16).
9. version 2·3의 journal: 운영된 Worker가 없어 옮기는 code를 두지 않았다(Codex: low, 배포 전의 조건).
10. Syncer 쪽의 test 둘이 darwin·linux에서만 build되는 것, git test가 Windows에서 건너뛰는 것(BL-035의 Windows 작업과 함께).

## 리뷰 3차의 수정 (`86c0978` 뒤의 commit `4481fbb`·`57780da`·`d1b48e7`와 이 기록의 commit, 4회차 리뷰 전)

리뷰 3차는 `b5593be`(`95de011`에 main `b0eca3d`를 merge한 것)를 보았다. 판정과 심각도는 reviewer의 것 그대로다.

- **Codex CLI: FAIL.** 닫힘: H4, H6, H7, H8(원래의 재현), M2, M4, M5, M6. 열림, 모두 "Required": high H1, H2a, H2b, H3, H5a, H5b, H9. medium N1, N2, M3, N3, M1, N4, N5, N6. low L1, L3(backlog), L2(일부). §7이 ADR-037의 틀린 주장 여덟을, §5가 회귀 test 몇의 한계를 적었다(M6 test가 옛 code에서도 통과한다, 세 저장의 H2 test, 검증 뒤의 H5 test).
- **새 문맥 Claude: FAIL.** 2차의 N1–N6은 닫힘. 열림: medium R3-M1(= Codex H2a. `0cc14e8`에 대한 **회귀**로 보고했다: 거기서는 그 저장이 제자리에 남았다), low R3-L1 … R3-L9.
- **CI, `b5593be`, job "linux amd64 (integration)" (run 51582396952): FAIL.** 나머지 job 넷은 통과. `TestPlacementInterleavings`가 Linux에서 "3 of 15780 cells failed".
- 두 reviewer가 같은 것을 다르게 매긴 것은 둘 다 적고 높은 쪽이 merge를 정한다: H2a high / R3-M1 medium. H5b high / R3-L1 low. N4 medium / R3-L8 low. N5 medium / R3-L2 low. N3 medium / R3-L7 low. N6 medium / R3-L4 low. H9의 sweep·symlink와 N2 / R3-L9 low.

원인의 기록(ADR-035 결정 7)은 위 "리뷰 3차(`b5593be`)와 CI 뒤에 더한 원인"이고 고치기 전에 commit했다(`86c0978`). 이 절의 작업은 두 agent가 했다: 앞의 agent가 엔진·journal·불확실의 상태·제안·matrix의 대부분을 작업 tree에 쓴 채 session이 끝났고, 뒤의 agent가 그 tree를 버리지 않고 이어받아 마쳤다(이어받을 때 빌드되지 않는 곳과 실패하는 test가 있었다: 아래 "이어받은 것"). 둘 다 구현한 쪽이다: 아래의 실행은 **독립 검증이 아니다.**

### 먼저 계약, 그 다음 code

명세를 계약 다섯(I1 자리, I2 상태, I3 게시, I4 소유, I5 기록)으로 ADR-037 결정 A에 적고, test가 그것으로 판정하게 했다. 고치기 전의 code(`b5593be`)가 그 판정에 실패하는 것을 두 가지로 보였다.

1. **`b5593be`의 matrix에 4회차의 판정(I1, I2)만 넣어 돌렸다**(칸과 엔진은 `b5593be`의 것 그대로, scratch의 사본에서. 넣은 것은 `oracle_on_b5593be.diff`): **15,780칸 가운데 784칸 실패** — I1(사용자의 가장 나중 행동이 그 경로에 없다: Codex H2a·Claude R3-M1의 꼴) 148칸, I2(사용자의 저장이 제자리에 있고 무엇도 불확실하게 만들 수 없었는데 충돌로 표시되었다: Codex N1의 꼴) 636칸. 출력은 scratch의 `oracle_on_b5593be.out`. 옮긴 판정은 I1과 I2뿐이다(그 code의 journal과 장부의 꼴이 달라 I3–I5의 판정은 옮기지 않았다). 통과하던 15,780칸이 같은 code에서 이렇게 실패한다: 전의 판정이 reviewer들이 찾은 경우를 볼 수 없었다는 것(원인 (가))의 증거다.
2. **reviewer의 재현마다 이름한 test**(`review3_sync_test.go`: `Syncer`와 test용 Control Plane을 지나 그 경로의 내용, 장부, 충돌·불확실의 상태, 게시를 함께 본다)를 `b5593be`에 그대로 얹어 돌렸다(그 code에 없는 단계 이름과 helper 넷만 shim으로 맞췄다): top-level test 15개 실패, 1개 통과(출력은 scratch의 `r3_on_b5593be.out`). 통과한 것과 돌릴 수 없는 것은 아래 표에 줄마다 적는다.

| 결함(판정·심각도는 reviewer의 것 그대로) | 고친 것 (code) | test | `b5593be`에서 |
|---|---|---|---|
| Codex H1 High·Required: 끊긴 지움이 게시되는 지움이 될 수 있다 (둘: version 3 전의 journal 꼴에서 지움이 끊김, 옛 Worker의 version 1 journal) | 복구가 "없음"에서 "하지 않았다"를 읽지 않는다: 적어 둔 옮기기의 두 끝 어디에도 그 객체가 없으면 불확실(`settle`). version 1 journal은 무엇을 했는지 세울 수 없으므로 어느 경로도 바꾸지 않고, 받을 내용이 있거나 있던 것이 없는 경로를 불확실로 둔다(`fromVersion1`) | `TestR3CodexH1ARemovalCutShortIsNoPublishedDeletion`, `TestR3CodexH1AVersionOneJournalWithTheFileGone`, `TestCodexH1VersionOneJournalStates`(상태 열둘) | 앞의 둘 실패("the Worker published 1 times"). 셋째는 엔진 안의 test라 거기서 돌릴 수 없다 |
| Codex H2a High·Required, Claude R3-M1 Medium(회귀): 옮기기 바로 전의 rename 저장이 `.aeos-kept`에만 남는다 | 나온 것이 읽은 것이 아니면 사용자의 저장이다: 맞바꿔 제자리에 돌려 놓고 Worker의 파일을 거둔다(`replace`·`giveWay`, 지움은 `takeOut`·`giveBack`, 되돌리기는 `unplace`·`withdraw`). 결정 28은 "그 자리가 검증한 것이 아닌" 경우만이다(ADR-037 A 1·2: A 2의 넓힘을 거두었다) | `TestR3CodexH2aASaveRightBeforeTheMoveEndsInPlace`(바꾸기, 지우기, 바꾸기의 되돌리기), `TestR3ClaudeASaveBetweenTheReadingAndTheMove`(Claude의 창 test 셋 × scope 둘) | H2a 세 줄 실패. Claude의 것은 rename 저장 네 줄 실패, 제자리 쓰기 두 줄은 거기서도 통과(reviewer도 그렇게 적었다) |
| Codex H2b High·Required: 끊긴 바로잡는 맞바꾸기가 틀린 저장을 그 자리에 남긴다 | 돌려 놓을 저장을 옮기기 전에 적고(`Save`, `Moving`의 `give`), 복구가 그 자리에 지금 있는 것으로 이어 한다(`settle`·`resumeGive`). 끝난 적용과 `put`의 복구도 남은 저장을 돌려 놓는다(`tree.recover`) | `TestR3CodexH2bACorrectiveExchangeCutShort`(두 줄: 나온 것을 적기 전에 멈춤, 첫 저장을 꺼내는 맞바꾸기 바로 뒤에 멈춤), `TestR3CodexH2bASaveRightBeforeTheWithdrawal`(멈춤 없음·있음), `TestR3CodexH2bACommandStoppedBeforeASaveWentBack`(명령의 길) | 첫째의 첫 줄 실패(`"one\n"; want "two\n"`). 첫째의 둘째 줄은 실패로 나오지만 재현이 아니다: 그 code는 그 맞바꾸기를 하지 않아 test가 멈출 자리에 닿지 못한다("the application did not stop where the test stops it (3 moves)"). 그 줄이 지키는 고침은 mutation M26이 보인다. 둘째는 멈춘 줄 실패(멈추지 않은 줄은 거기서도 통과). 셋째는 엔진 안의 test라 거기서 돌릴 수 없다: mutation M17 |
| Codex H3 High·Required: 결정 28의 충돌이 사용자의 해소 없이 사라질 수 있다 | 불확실은 장부의 제 상태다(`ledger.Uncertain`): 같음의 규칙으로 풀리지 않고, 다음 적용이 그 경로를 빼고 계획하며(`plan`), look이 변경으로 세지 않는다(`survey`). `config resolve`만 푼다(`manage.go`) | `TestR3CodexH3WhatIsUncertainWaitsForTheUser`(네 줄: 옛 내용을 되돌려 놓음, 그 뒤 멈춤, 새 내용의 다른 파일, 받은 새 파일을 지움) | 네 줄 모두 실패 |
| Codex H5a High·Required: 확인하지 않은 내용이 되돌려 놓이고 게시된다 | 되돌려 놓는 것은 그 객체를 열어 쥐고 적어 둔 identity와 내용일 때만 그것을 옮긴다. 아니면 그것은 보관하고 앞 revision의 내용으로 새로 만든다(`before`, `untake`, `unplace`). 복구에서 확인되지 않은 것이 제자리에 가면 불확실이다 | `TestR3CodexH5aWhatGoesBackIsVerified`(셋. 확인하지 않은 내용이 제자리에 있고 불확실로 표시된 끝은, Worker가 그 객체를 읽은 뒤 그 이름이 바뀐 한 줄에서만 받아들인다: ADR-037 "열린 질문" 1) | 셋 모두 실패 |
| Codex H5b High·Required, Claude R3-L1 Low: 충돌의 표시가 치우기와 명령의 복구에서 빠진다 | 불확실을 journal을 지우기 전에 장부에 쓴다(`mark`): 실패한 적용, 복구의 끝난 적용·`put` 갈래, 명령의 길(`desk.resolve`) | `TestR3ClaudeL1TheMarkIsWrittenBeforeTheJournalGoes`, `TestR3CodexH5bACommandThatEndsUncertainIsMarked`(세 줄: journal을 지우기 전에 멈춤, 뒤에 멈춤, 멈추지 않음) | 거기서 돌릴 수 없다(그 code에 그 사이에서 멈출 단계가 없고, 명령의 길에 fault를 넣을 자리가 없다): 아래 mutation M02·M08이 대신한다 |
| Codex H9 High·Required: 치우기가 제 것인지 알 수 없는 객체를 지운다 (재현 둘, code의 관찰 셋). Claude R3-L9 Low의 sweep·symlink | 지우는 것은 journal이 Worker의 것으로 적은 객체뿐이고(identity와 내용), 쥔 채 guard 이름으로 옮겨 그 객체일 때만 지운다(`clean`·`deletable`·`unlinkHeld`). journal이 말하지 않는 staging directory는 통째로 `.aeos-kept`로 옮긴다(`sweep`·`resume`: link도 그대로 옮기고 지우지 않는다). 맞바꾸기가 없는 길의 놓기·되돌려 놓기·보관은 link나 배타적 생성이다(`into`·`take`·`copyNew`) | `TestR3CodexH9ANameLikeTheWorkersIsNotTheWorkers`, `TestR3CodexH9AStagingDirectoryNotTheWorkersIsKept`, `TestR3CodexH9AStagingDirectoryTheJournalDoesNotTellOfIsKept`, matrix의 I4 | 첫째 실패. 둘째는 거기서도 통과(journal이 아예 없는 꼴: 그 code는 그때 항목을 하나씩 보관했다). 셋째(journal의 머리만 있는 꼴: Codex의 재현)는 journal의 형식이 달라 거기서 돌릴 수 없다: mutation M10 |
| Codex N1 Medium·Required: 바르게 돌려 놓은 저장에 거짓 충돌이 영구히 붙는다 | 돌려 놓은 저장은 보통 변경이다(`step.User`): 되돌리기가 그 경로를 건드리지 않고 불확실로 적지 않는다 | `TestR3CodexN1ASaveGivenBackIsAnOrdinaryChange`, matrix의 "표시할 까닭이 없는 칸에는 표시가 없다" | 실패 |
| Codex N2 Medium·Required: 바뀐 parent directory가 성공한 지움으로 받아들여진다 | 볼 수 없는 경로는 "없다"가 아니다: `apply.changed_meanwhile`(`prepare`) | `TestR3CodexN2AParentReplacedDuringARemovalIsNotApplied` | 실패("recorded as applied") |
| Codex M3 Medium·Required: 새로 만든 장부도 답 없는 제안의 한도에 영구히 닿을 수 있다 | bundle을 먼저 disk에 쓰고, 그 다음에 제안을 장부에 적고, 그 다음에 보낸다. 쓸 수 없으면 적지도 보내지도 않는다. 그 이름을 막은 directory는 옆으로 옮긴다(`keepSent`) | `TestR3CodexM3ABundleThatCannotBeWrittenDownFillsNoQueue` | 실패("1 proposals of 0 sendings") |
| Codex N3 Medium·Required, Claude R3-L7 Low: 권한 거절의 기다림이 다른 새 변경까지 막는다 | 기다림의 열쇠는 그 commit과 directory의 지금 변경이고(`holdKey`), 두 보내는 길이 같은 열쇠를 쓴다. 변경이 달라지면 곧 다시 보낸다 | `TestR3CodexN3ARefusedSendingDoesNotHoldBackOtherChanges` | 실패(열두 look 뒤에도 보냄 둘) |
| Codex M1 Medium·Required: 같은 길이의 제자리 쓰기가 짧은 기다림을 물려받는다 | "온전히 들어왔다"를 look이 읽은 파일의 stamp에 묶는다(`arrived`, `stampOf`: identity·크기·수정 시각·inode 변경 시각) | `TestR3CodexM1AWriteOfTheSameLengthIsNotWhatArrivedWhole` | 실패(쓰다 만 "half"가 게시됨) |
| Codex N4 Medium·Required, Claude R3-L8 Low: 안정화 도중 Syncer를 다시 만들면 30초를 넘는다 | 변경의 나이가 연결보다 오래 사는 `configsync.Memory`에 남는다(`internal/worker`의 session이 지닌다). disk의 형식은 그대로다 | `TestR3CodexN4TheNextSyncerOfTheProcessKeepsTheAges` | 거기서 돌릴 수 없다(`Memory`가 없다): mutation M01 |
| Codex N5 Medium·Required, Claude R3-L2 Low: 평범한 여러 파일의 revision 적용이 30초를 넘는다 | journal을 덧붙여 쓰고 fsync를 묶는다(ADR-037 A 10) | `TestR3CodexN5TheJournalIsNotWrittenAgainForEachFile`(머리가 한 번만 쓰이는가, log를 내린 횟수가 파일 수의 1/8을 넘지 않는가), 아래 "적용의 비용" | 실패(머리가 다시 쓰인다. 내린 횟수는 그 code에 셀 자리가 없어 거기서는 보지 않았다: mutation M20) |
| Codex N6 Medium·Required, Claude R3-L4 Low: matrix가 말한 불변식을 세우지 못한다 | 판정을 계약으로 바꿨다. 쓰이지 않던 scope 차원을 없앴다. 적용과 복구를 `tree.apply`·`tree.recover`로 disk의 journal과 장부를 지나 돌린다. 복구의 경계에도 밖의 행동을 넣는다. 게시와 두 scope는 위의 이름한 test가 본다 | `TestPlacementInterleavings` | 위 1 |
| Codex §5: M6 test가 옛 code에서도 통과한다 | 그 revision이 하는 일이 그 지움 하나뿐이게 좁혔다(바뀌지 않는 파일 하나를 둔다) | `TestM6APutBackWithNothingHeldIsWarned` | — |
| Codex §7: ADR-037의 틀린 주장 여덟. Claude R3-M1의 A 1·A 2·A 4 모순 | ADR-037을 고쳤다: 1·2 → A 1·A 2, 3 → A 2, 4 → A 5, 5 → A 6, 6 → B 5, 7 → B 7과 C "표가 기대는 것", 8 → 머리말("모두 닫혔다"를 거두었다) | — | — |
| Codex L2 Low(일부): 남은 기록 | ADR-016의 "보통 약 19초"를 ADR-037 C 3의 "약 14–15초(평소 한도 19초)"에 맞췄다. `run.go`의 옛 한계 번호. task 기록의 말(돌릴 수 없었던 것과 거기서도 통과한 것을 가른다, CI는 본 commit으로) | — | — |
| Claude R3-L3 Low: package test가 10분 한도에 닿는다 | 차례로 돌던 느린 test 33개를 나란히 돌게 했다(판정은 그대로). 값은 아래 "package의 시간" | — | — |
| Claude R3-L5 Low: unix가 아닌 build는 놓지 못한다 | ADR-037 A 7에 그대로 적었다(지원한다고 적지 않는다, P2의 BL-035) | — | — |
| Claude R3-L6 Low: 되돌리기에도 결정 28을 쓴다 | 바꾸지 않았다(reviewer: "No change") | — | — |
| Claude R3-L9 Low: 작은 것들 | `sent.bundle`을 쓰임이 끝나면 지운다(`dropSent`). `sweep`이 link를 지우지 않는다. `takeOut`이 볼 수 없는 parent를 "이미 지워졌다"로 읽지 않는다(N2). 남은 둘(되돌려 맞바꾼 symlink가 `.aeos-kept`에 둘째 이름과 틀린 경고를 남긴다, 모르는 journal version이 그 scope를 멈춘다)은 reviewer가 backlog로 보냈다 | — | — |

"거기서도 통과"와 "거기서 돌릴 수 없다"는 다른 것이다. 앞의 것은 그 test가 `b5593be`의 결함을 재현하지 못한다는 뜻이고(같은 표의 다른 줄이 재현한다), 뒤의 것은 그 code에 test가 서는 자리가 없다는 뜻이다(그때는 mutation이 그 test가 그 고침을 지키는지 보인다).

### 단계 경계 × 밖의 행동 (`TestPlacementInterleavings`)

**16,621칸, 실패 0**(PASS, 51.23초; 시작 때 load average 30.65). 출력은 scratch의 `matrix_final.out`.

- 무엇을 보이는가: 위 ADR-037 "검증"에 적은 판정(I1, I2·I3의 표시, I4, I5)이 그 칸들에서 선다. 판정이 4회차에 처음 본 것: 사용자의 가장 나중 행동이 **그 경로에** 있는가(전에는 scope 어디든 있으면 통과), 표시가 **있어야 할 때만** 있는가(전에는 어떤 충돌이든 통과), 멈춘 뒤 다시 시작한 Worker가 disk의 journal과 장부만으로 같은 끝에 닿는가.
- 무엇을 보이지 못하는가: 모든 엇갈림의 증명이 아니다. 경계는 엔진이 `fault`를 부르는 곳뿐이고 한 칸의 사건은 셋까지다(행동 하나, 이웃한 두 경계의 행동 둘, 멈춘 뒤 복구의 경계의 행동, 옮기기 바로 전의 저장 뒤 Worker가 돌려 놓는 동안의 경계마다 행동 하나, 그 위에 둘째 저장과 그 뒤 경계마다의 멈춤). 옮긴 system call과 나온 것을 여는 것 사이에는 밖의 행동을 넣지 않는다(ADR-037 "열린 질문" 1). 칸은 `unsynced`로 돈다: 전원이 나가는 것에 대한 내구성은 말하지 않는다(평소의 fsync 길은 `Syncer`를 지나는 test들이 돈다). `Syncer`·게시·두 scope를 지나지 않는다. 사용자가 만들었다가 지워 그 경로가 처음과 같아진 칸에서는 그 경로의 내용을 판정하지 않는다(표시와 기록만 본다).
- macOS(APFS)에서 돌렸다. **Linux에서는 이 장비에서 돌리지 못했다**: 저장소의 script가 쓰는 Go image가 이 PC에 없고, image를 받지 않는다는 제약이 있다. Linux의 실행은 push 뒤 CI의 "linux amd64 (integration)"이 한다. CI 실패의 원인(inode 번호의 재사용)을 고친 것은 엔진 전체에서 identity를 쥐고 있는 동안만 믿게 한 것이고, 그 원인을 흉내 낸 seam의 증거는 위 "원인" 절에 있다. 고친 뒤의 Linux 결과는 CI가 나와야 안다.

### Mutation (고친 code를 하나씩 되돌리거나 깨고, 이름한 test가 잡는지)

mutation 27개 가운데 26개 잡힘(scratch의 `mutations.py`가 하나씩 넣고, 이름한 test를 돌리고, 읽어 둔 내용으로 되돌린다. 출력은 `mutations.out`). 잡히지 않은 것은 표 아래에 적는다.

| | 되돌리거나 깬 것 | 파일 | 잡는 test | 결과 |
|---|---|---|---|---|
| M01 | the next Syncer of the process gets no ages (N4) | `sync.go` | `TestR3CodexN4TheNextSyncerOfTheProcessKeepsTheAges` | 잡힘 |
| M02 | a failed application removes the journal before it marks (R3-L1) | `sync.go` | `TestR3ClaudeL1TheMarkIsWrittenBeforeTheJournalGoes` | 잡힘 |
| M03 | what came out and is not what was read is uncertain, not put back (H2a, N1) | `placement.go` | `TestR3CodexH2aASaveRightBeforeTheMoveEndsInPlace`, `TestR3CodexN1ASaveGivenBackIsAnOrdinaryChange`, `TestR3ClaudeASaveBetweenTheReadingAndTheMove` | 잡힘 |
| M04 | a removal with nothing at either end is read as not made (H1) | `placement.go` | `TestR3CodexH1ARemovalCutShortIsNoPublishedDeletion` | 잡힘 |
| M05 | a journal of version 1 marks nothing (H1 b) | `placement.go` | `TestCodexH1VersionOneJournalStates`, `TestR3CodexH1AVersionOneJournalWithTheFileGone` | 잡힘 |
| M06 | an uncertain path is published like any change (H3) | `scan.go` | `TestR3CodexH3WhatIsUncertainWaitsForTheUser` | 잡힘 |
| M07 | what goes back is whatever stands at the name (H5a) | `placement.go` | `TestR3CodexH5aWhatGoesBackIsVerified` | 잡힘 |
| M08 | the command path does not mark what ended uncertain (H5b) | `manage.go` | `TestR3CodexH5bACommandThatEndsUncertainIsMarked` | 잡힘 |
| M09 | a file of the staging directory with the content the path held is deleted, whoever made it (H9) | `placement.go` | `TestR3CodexH9ANameLikeTheWorkersIsNotTheWorkers`, `TestH9AStagedNameTakenBeforeIsNotTheWorkers` | 잡힘 |
| M10 | a staging directory no journal tells of is removed, not kept (H9) | `placement.go` | `TestR3CodexH9AStagingDirectoryNotTheWorkersIsKept`, `TestR3CodexH9AStagingDirectoryTheJournalDoesNotTellOfIsKept` | 잡힘 |
| M11 | a path whose directory was replaced is taken for a file somebody removed (N2) | `placement.go` | `TestR3CodexN2AParentReplacedDuringARemovalIsNotApplied` | 잡힘 |
| M12 | the proposal is written down before its bundle, which is written as it was (M3: the order of b5593be) | `sync.go` | `TestR3CodexM3ABundleThatCannotBeWrittenDownFillsNoQueue` | 잡힘 |
| M13 | a refusal of who sends holds the commit whatever the directory holds (N3) | `sync.go` | `TestR3CodexN3ARefusedSendingDoesNotHoldBackOtherChanges` | 잡힘 |
| M14 | a file seen to arrive whole stays so whatever the look read (M1) | `sync.go` | `TestR3CodexM1AWriteOfTheSameLengthIsNotWhatArrivedWhole` | 잡힘 |
| M15 | the same content in a file written again keeps its age (I3, the two CI failures) | `sync.go` | `TestTheSameContentWrittenAgainDidNotStay`, `TestTheSameContentAGlanceSawWrittenAgainDidNotStay`, `TestTheAgeOfAFileThatWasOnlyTouched` | 잡힘 |
| M16 | the modification time is no part of what a write changes of a file: one written again with the same size keeps its age (I3) | `scan.go` | `TestTheSameContentWrittenAgainDidNotStay`, `TestTheSameContentAGlanceSawWrittenAgainDidNotStay`, `TestTheAgeOfAFileThatWasOnlyTouched` | 잡힘 |
| M17 | a recovery of an application that ended does not take up a save that was to go back (H2b) | `sync.go` | `TestR3CodexH2b` | 잡힘 |
| M18 | an earlier save of the user that an exchange after a stop takes out is deleted as the Worker's own (H2b) | `placement.go` | `TestR3CodexH2b`, `TestPlacementInterleavings` | 잡힘 |
| M19 | a file of the staging directory is deleted by its name, not as the object held (I4) | `placement.go` | `TestPlacementInterleavings` | 잡힘 |
| M20 | the log of the journal is flushed for every record (N5) | `placement.go` | `TestR3CodexN5TheJournalIsNotWrittenAgainForEachFile` | 잡힘 |
| M21 | a save goes back over the Worker's file though the user wrote into that file since (I1, I4) | `placement.go` | `TestPlacementInterleavings` | 잡힘 |
| M22 | at the undoing, a save that came out is recorded without what the Worker has at the path (I1 after a stop) | `placement.go` | `TestPlacementInterleavings` | 잡힘 |
| M23 | a removal the user made of the file the Worker put there is not recorded as the user's (I2: marked at the undoing) | `placement.go` | `TestPlacementInterleavings` | 잡힘 |
| M24 | the head of the journal is written again with every record (N5: the engine of b5593be) | `placement.go` | `TestR3CodexN5TheJournalIsNotWrittenAgainForEachFile` | 잡힘 |
| M25 | the mutation M11 had at first: a path that cannot be looked at passes the check before the move (N2; the move itself refuses it) | `placement.go` | `TestR3CodexN2AParentReplacedDuringARemovalIsNotApplied` | **잡히지 않음** |
| M26 | after a stop, an earlier save of the user's that a later save took the place of is the Worker's to delete (I4) | `placement.go` | `TestR3CodexH2bACorrectiveExchangeCutShort` | 잡힘 |
| M27 | a second save that came out of the exchange that gave the first its place back is not recorded as one to go back (I1) | `placement.go` | `TestPlacementInterleavings` | 잡힘 |

잡히지 않은 것과 그 까닭:
- M25는 M11의 처음 꼴이다: 옮기기 전의 판정을 풀어도 옮기기 자체가 볼 수 없는 경로를 거절해 결과가 같다(같은 결과의 mutation). M11을 옮기는 쪽(`takeOut`)의 것으로 바꿨고 그것은 잡힌다. M25는 그 사실의 기록으로 남긴다.
- 표는 **셋째 실행**이다(나이의 규칙을 마지막으로 고친 뒤 스물일곱을 모두 다시 돌렸다). 둘째 실행(`mutations_run2.out`)의 M16은 그때의 예외("glance가 같은 내용을 읽었으면 나이를 잇는다")를 빼는 mutation이었고, 그 예외가 틀렸음이 드러나 제품에서 없앴으므로(아래 "시간에 기대던 두 test" 1) M16을 다른 것으로 바꿨다(수정 시각을 stamp에서 뺀다). M15도 새 규칙의 test를 가리키게 했다.
- M01은 셋째 실행에서 처음에 **넣어지지 않았다**(mutation이 찾는 code가 그 고침으로 바뀌었다). 글을 맞춘 첫 시도는 빌드되지 않았고(쓰이지 않는 변수), 둘째 시도에서 잡혔다. 셋 다 `mutations.out`에 있고 표는 마지막 것이다.
- **첫 실행에서는 스물셋 가운데 일곱이 잡히지 않았다**(scratch의 `mutations_run1.out`: M07, M08, M11, M12, M16, M17, M20). 그 가운데 M11·M12는 mutation이 그 결함을 되살리지 못한 것이어서(위, 그리고 M12는 순서를 되돌리지 않고 오류만 무시했다) mutation을 고쳤다. 나머지 다섯은 **test가 약했던 것**이어서 test를 고쳤다: H5a의 test가 확인하지 않은 내용이 제자리에 가도 표시만 있으면 통과했다(이제 그 결과는 Worker가 읽은 뒤 이름이 바뀐 한 줄에서만 받아들인다). H5b의 test가 멈춘 경우만 보아 복구가 대신 표시했다(멈추지 않은 줄을 더했다). glance가 보증하는 나이를 보는 test가 없었다(`TestTheSameContentAGlanceSawWrittenAgainKeepsItsAge`). 끝난 적용의 복구가 저장을 돌려 놓는 것을 보는 test가 없었다(`TestR3CodexH2bACommandStoppedBeforeASaveWentBack`). N5의 test가 fsync의 수를 세지 않았다(log를 내릴 때마다 불리는 test용 자리 `Syncer.flushed`를 두고 센다).

### 적용의 비용 (Codex N5, Claude R3-L2)

받는 쪽 `Once` 한 번 전체(받기·검증·적용)를 쟀다: `shared/`, 작은 파일 n개(`dNN/fNNNN.md`, 한 줄), 처음 적용(모두 새 파일)과 전부 바꾸기. 평소의 fsync 길이다(`unsynced`가 아니다). 같은 측정 test(commit하지 않았다, scratch의 `measure/zz_measure_test.go`: Claude가 3차에 쓴 `xr3_cost_test.go`와 같은 꼴)를 세 tree에 넣어 차례로 돌렸다. 이 PC(macOS arm64, APFS) 한 대, 다른 작업이 함께 돌던 때다(load average를 함께 적는다). 두 Mac의 측정이 아니고 독립 검증이 아니다.

| tree | 200개 (처음 · 전부 바꾸기) | 1,500개 | 2,000개 | load average (시작 → 끝) |
|---|---|---|---|---|
| `0cc14e8` (리뷰 2차가 본 것) | 1.3초 · 1.4초 | 8.7초 · 9.3초 | 11.7초 · 12.9초 | 13.77 → 7.84 |
| `b5593be` (리뷰 3차가 본 것) | 4.8초 · 5.8초 | 42.8초 · 68.2초 | 70.6초 · 100.9초 | 7.84 → 12.98 |
| 작업 tree, 표본 1 (00:03:14) | 0.3초 · 0.4초 | 1.5초 · 1.8초 | 1.6초 · 2.3초 | 28.03 → 13.77 |
| 작업 tree, 표본 2 (00:13:32) | 0.3초 · 0.3초 | 1.5초 · 6.7초 | 5.3초 · 2.9초 | 12.98 → 27.17 |
| 작업 tree, 표본 3 (00:23:21) | 0.4초 · 0.5초 | 1.3초 · 2.1초 | 1.6초 · 2.7초 | 39.45 → 15.37 |
| 작업 tree, 표본 4 (00:25:59) | 0.3초 · 0.4초 | 3.9초 · 2.4초 | 1.6초 · 2.1초 | 15.37 → 29.86 |
| 작업 tree, 표본 5 (00:29:30) | 0.3초 · 0.3초 | 1.3초 · 1.6초 | 1.5초 · 2.2초 | 29.86 → 13.76 |

작업 tree의 표본을 크기마다 모으면(초; 최소 · 중앙 · 최대):

| 파일 수 | 표본 | 처음 적용 | 전부 바꾸기 | 2초 안 (처음 · 바꾸기) | 4.4초 안 (처음 · 바꾸기) |
|---|---|---|---|---|---|
| 200개 | 5 | 0.26 · 0.31 · 0.38 | 0.31 · 0.39 · 0.46 | 5/5 · 5/5 | 5/5 · 5/5 |
| 500개 | 3 | 0.48 · 0.51 · 0.60 | 0.57 · 0.83 · 0.98 | 3/3 · 3/3 | 3/3 · 3/3 |
| 1,000개 | 3 | 0.80 · 1.19 · 1.94 | 1.14 · 1.28 · 3.70 | 3/3 · 2/3 | 3/3 · 3/3 |
| 1,500개 | 5 | 1.28 · 1.46 · 3.91 | 1.56 · 2.06 · 6.70 | 4/5 · 2/5 | 5/5 · 4/5 |
| 2,000개 | 5 | 1.46 · 1.63 · 5.25 | 2.08 · 2.28 · 2.93 | 4/5 · 0/5 | 4/5 · 5/5 |

- `b5593be`의 값은 Claude가 3차에 잰 것(2,000개 69.2초·141.1초, 200개 5.6초·7.1초)과 같은 크기이고, `0cc14e8`의 값도 그렇다(16.1초·17.9초, 1.35초·1.32초).
- **남는 fsync와 그것으로 충분한 까닭은 ADR-037 A 10에 있다.** 줄어든 시간은 둘에서 나온다. (1) journal: 단계마다 전체를 새로 쓰고 fsync하던 것을, 한 줄씩 덧붙이고 변경 256개의 묶음마다 옮기기 전에 한 번 fsync한다. (2) staged 파일: macOS에서 파일마다 `F_FULLFSYNC`이던 것을, 파일마다 `fsync` 뒤 묶음에 `F_FULLFSYNC` 한 번으로 한다(Linux는 파일마다 `fsync`, 열여섯씩 함께). **(2)가 내구성을 약하게 하지 않는다는 판단은 `F_FULLFSYNC`가 drive가 지닌 것을 모두 내린다는 `fcntl(2)`의 글에 기댄다: 리뷰가 따로 보아야 한다.** 그 판단이 틀리면 macOS에서 파일마다 `F_FULLFSYNC`로 되돌리는 것은 `rename_darwin.go`의 `flushAll` 한 곳이다.
- 표의 "일" 2초에 대어: ADR-037 C "표가 기대는 것" 3.

### package의 시간 (Claude R3-L3, Codex §5)

이 PC(10 core)에서, 다른 agent들의 작업이 함께 돌던 때 쟀다(load average를 함께 적는다). 한 번에 test process 하나만 돌렸다.

| 무엇 | 결과 | `go test`가 말한 시간 | real · user · sys | load average (시작 → 끝) |
|---|---|---|---|---|
| 작업 tree, `go test -count=1 -v ./internal/worker/configsync/` | ok (top-level 268개 통과, 실패 0) | **275.765초** | 4m36.182s · 3m18.749s · 9m0.383s | 39.75 → 40.89 |
| 작업 tree, 같은 것에 `-race` | ok (top-level 268개 통과, 실패 0) | **413.458초** | 6m56.454s · 5m36.896s · 19m4.474s | 40.89 → 30.74 |
| `b5593be`(commit된 그대로), `-race` 없이, 같은 날 같은 PC | FAIL (top-level 237개 통과, 실패 1) | 427.153초 | 7m9.391s · 4m3.788s · 9m7.868s | 13.93 → 9.52 |

- 표의 `b5593be` 줄은 견줄 값으로만 쓴다: scratch에 꺼낸 사본(`go.mod`, `go.sum`, `internal`, `cmd`, `api`뿐)에서 돌렸고, test 하나(`TestTheStoreTakesWhatAWorkerSends`)가 시작하자마자 실패했다("gitleaks did not finish (exit status 1)": 저장소의 나머지 파일과 도구 설정이 없는 사본의 탓으로 보이나 따로 확인하지 않았다. 작업 tree에서는 그 test가 통과한다). 그 test는 평소 20초쯤 걸리므로 그 줄의 시간은 조금 작게 나온 것이다. 두 tree를 잰 때의 load average도 다르다: 이 표로 "몇 배 빨라졌다"를 말하지 않는다.
- **줄이기 전의 값(같은 code, test만 다르다)**: `-race` 없이 531.4초(load average 34.59 → 32.19), `-race`로 764.8초에 **실패 하나**(32.19 → 28.89. scratch의 `pkg_norace_before_parallel.out`, `pkg_race_before_parallel.out`: 그 두 출력 파일은 뒤의 실행이 덮어써서 session 기록에서 옮겨 적은 것이다). 앞서 load average가 60–75이던 때의 한 번은 927.3초였다(`pkg_run3.out`). 곧 `go test`의 기본 10분에 여유가 없었고 `-race`는 넘었다.
- **까닭과 고친 것.** 그 실행의 `-v` 출력에서 top-level test 265개 가운데 86개가 하나씩 차례로 돌았고 그 합이 691초였다(나란히 도는 179개의 구간은 236초). 차례로 도는 것 가운데 5초가 넘는 33개(`accept_test.go` 1, `apply_test.go` 2, `bound_test.go` 8, `link_test.go` 1, `own_test.go` 20, `sync_test.go` 1)에 `t.Parallel()`을 넣었다. 그 test들은 제 directory와 제 test용 Control Plane을 쓰고(`newEnv`·`twoPCs`: 이미 나란히 도는 `run_test.go`의 test들과 같은 helper), 시계가 아니라 `Once`를 손으로 불러 돈다. 작업 directory를 바꾸는 `relative_test.go`는 그대로 두었다. 지금은 차례로 도는 것이 55개에 합 44초다. 판정은 하나도 바꾸지 않았다. Makefile, CI workflow, script, 시간 한도는 바꾸지 않았다(gate 파일).
- **여유.** 10분(600초)에 대어 `-race` 없이 275.765초, `-race`로 413.458초다(표의 load average에서). 나이의 규칙을 마지막으로 고치기 전의 같은 실행은 335.4초·390.1초였다(load average 29 → 46, 46 → 25: `prev/`). 조용한 장비의 값은 재지 못했다(이 PC는 내내 다른 작업을 돌렸다). `b5593be`의 Linux CI(integration job)에서 이 package는 175.9초였다. 작업 tree의 Linux CI 값은 push 뒤에 나온다.
- **줄이기 전 `-race` 실행의 실패 하나의 분류**: `TestAnApplicationThatFailsIsTriedAtTheInterval`, "the looks saw 2 shared revisions while the application failed"(`run_test.go`, 이 task가 바꾸지 않은 판정). 부하로 가정하지 않고 보았다.
  - test가 묻는 것은 "개인 scope의 적용이 실패하는 동안에도 look이 공유 scope의 새 revision을 따라간다"이고, 그것을 **활동을 5초 돌린 뒤 look이 본 공유 revision이 셋 이상인가**로 물었다. 그 수는 그 동안 look이 몇 번 끝났고 그때마다 공유 scope가 나아갔는가에 달렸다.
  - 재현하려 한 것: 그 test만 혼자, `-race`, 다섯 번(작업 tree와 `b5593be`): 모두 통과. 사본 여덟을 `GOMAXPROCS=1`로 한꺼번에, 각 다섯 번(두 tree, 모두 80번): 모두 통과(활동 125–150걸음, 공유 revision 5–6개 게시). 쓰기가 많은 test들과 한 `-race` process에서 세 번(작업 tree): 모두 통과, 그때 5초 안에 끝난 look은 4–6개였다(scratch의 `exp_interval.out`, `exp_interval2.out`). **그 실패는 재현하지 못했다.**
  - 실패하는 적용이 정해진 만큼 더 걸리게 한 사본으로 look을 느리게도 해 보았다(scratch의 `exp_slow.sh`, 고치기 전의 test와 고친 test를 같은 지연으로). **그 문장은 이것으로도 나오지 않았다**: 1.5초까지는 둘 다 통과하고, 2초에서는 고치기 전의 test가 다른 문장("tried 2 times")으로 실패한다.

```
== head_instr (head_instr: the test as it was; head_fixed: as it is), the failing application 0 ms longer, -test.count=3, 03:57:49, load 9.08 10.55 13.50
--- PASS: TestAnApplicationThatFailsIsTriedAtTheInterval (7.22s)
--- PASS: TestAnApplicationThatFailsIsTriedAtTheInterval (7.18s)
--- PASS: TestAnApplicationThatFailsIsTriedAtTheInterval (7.24s)
== head_fixed (head_instr: the test as it was; head_fixed: as it is), the failing application 0 ms longer, -test.count=3, 03:58:11, load 9.45 10.54 13.43
--- PASS: TestAnApplicationThatFailsIsTriedAtTheInterval (7.15s)
--- PASS: TestAnApplicationThatFailsIsTriedAtTheInterval (7.15s)
--- PASS: TestAnApplicationThatFailsIsTriedAtTheInterval (7.25s)
== head_instr (head_instr: the test as it was; head_fixed: as it is), the failing application 1000 ms longer, -test.count=3, 03:58:33, load 9.19 10.36 13.28
--- PASS: TestAnApplicationThatFailsIsTriedAtTheInterval (9.29s)
--- PASS: TestAnApplicationThatFailsIsTriedAtTheInterval (9.38s)
--- PASS: TestAnApplicationThatFailsIsTriedAtTheInterval (9.43s)
== head_fixed (head_instr: the test as it was; head_fixed: as it is), the failing application 1000 ms longer, -test.count=3, 03:59:01, load 7.47 9.86 13.02
--- PASS: TestAnApplicationThatFailsIsTriedAtTheInterval (9.36s)
--- PASS: TestAnApplicationThatFailsIsTriedAtTheInterval (9.28s)
--- PASS: TestAnApplicationThatFailsIsTriedAtTheInterval (9.34s)
== head_instr (head_instr: the test as it was; head_fixed: as it is), the failing application 1500 ms longer, -test.count=3, 03:59:29, load 6.75 9.45 12.75
--- PASS: TestAnApplicationThatFailsIsTriedAtTheInterval (11.91s)
--- PASS: TestAnApplicationThatFailsIsTriedAtTheInterval (11.83s)
--- PASS: TestAnApplicationThatFailsIsTriedAtTheInterval (11.85s)
== head_fixed (head_instr: the test as it was; head_fixed: as it is), the failing application 1500 ms longer, -test.count=3, 04:00:05, load 6.02 8.99 12.46
--- PASS: TestAnApplicationThatFailsIsTriedAtTheInterval (11.82s)
--- PASS: TestAnApplicationThatFailsIsTriedAtTheInterval (11.99s)
--- PASS: TestAnApplicationThatFailsIsTriedAtTheInterval (11.81s)
== head_instr (head_instr: the test as it was; head_fixed: as it is), the failing application 2000 ms longer, -test.count=3, 04:00:41, load 5.89 8.64 12.19
    run_test.go:1904: tried 2 times in 7.188704s
--- FAIL: TestAnApplicationThatFailsIsTriedAtTheInterval (8.33s)
    run_test.go:1904: tried 2 times in 7.1897765s
--- FAIL: TestAnApplicationThatFailsIsTriedAtTheInterval (8.26s)
    run_test.go:1904: tried 2 times in 7.248419959s
--- FAIL: TestAnApplicationThatFailsIsTriedAtTheInterval (8.37s)
== head_fixed (head_instr: the test as it was; head_fixed: as it is), the failing application 2000 ms longer, -test.count=3, 04:01:06, load 5.31 8.29 11.96
--- PASS: TestAnApplicationThatFailsIsTriedAtTheInterval (14.27s)
--- PASS: TestAnApplicationThatFailsIsTriedAtTheInterval (14.35s)
--- PASS: TestAnApplicationThatFailsIsTriedAtTheInterval (14.33s)
== end 04:01:49, load 5.18 7.84 11.60
```

  - **그러므로 원인은 확인되지 않았다.** 남는 설명 둘: (1) 그 5초에 끝난 look이 셋에 못 미쳤다. (2) 그 사이의 look 가운데 일부가 다른 까닭으로 실패해 공유 scope를 따라가지 못했다(프로세서가 모자랄 때 git 호출이 `WaitDelay`로 실패하는 것을 아래 `GOMAXPROCS=1` 점검에서 보았다: 같은 일이 그 실행에서 있었다는 증거는 없다). 어느 쪽인지 가를 출력이 그 실행에는 남아 있지 않다(실패 줄과 시간뿐이다).
  - 바꾼 것은 test의 장치다: 활동을 5초 뒤에 끊지 않고, look이 공유 revision 셋을 볼 때까지(기다림의 한도 20초) 이어 간다. 판정("look이 본 공유 revision이 셋 이상", 시도는 간격을 지킨다, 주인의 변경이 매번 남는다)은 그대로다. look이 공유 scope를 끝내 따라가지 못하면 여전히 실패한다. 따라가기는 하되 느리거나 가끔 실패하는 것은 이 test가 이제 잡지 않는다: **그것이 제품의 결함일 가능성을 이 기록은 배제하지 못한다. 4차 리뷰에 그대로 넘긴다.** 고친 뒤: package `-race` 한 번, `-race -count=20`의 스무 번, `GOMAXPROCS=1` 사본 넷의 열여섯 번에서 이 test는 모두 통과했다.
- 3차에 Claude의 package 실행에서 한 번 실패한 `TestWhatDidNotStayIsNotPublished/the_shared_scope_moving_all_the_time`의 분류는 아래 "시간에 기대던 두 test"다(부하로 가정하지 않았다: 제품의 결함과 test의 장치, 둘 다 확인하고 고쳤다).

### 시간에 기대던 두 test (총괄 agent의 추가 지시)

main의 code(`b0eca3d`)로 다른 PR의 Linux CI에서 두 test가 한 번씩 실패했다: `TestSavesThatGoOnDoNotPutOffLooksForGood/a_file_that_keeps_changing`("a file that kept changing was published 1 times"), `TestWhatDidNotStayIsNotPublished/a_short_interval`("publication 0 has notes.md "", a version that was there 0s at the most"). 3차에 Claude의 package 실행에서도 뒤의 것의 다른 줄이 한 번 실패했다(`the_shared_scope_moving_all_the_time`, 같은 문장). 받은 log에는 그 실패 줄만 있다: 그것만으로는 아래 둘 가운데 어느 쪽이었는지 가를 수 없다. 그래서 둘 다 확인하고 둘 다 고쳤다.

1. **제품의 결함이 있었다** (계약 I3). look은 내용만 견주었다: 두 look 사이에 파일이 다시 쓰였어도 두 번 같은 내용이 읽히면 "그대로 있었다"로 보았다. 쓰는 쪽이 같은 내용을 되풀이해 쓰거나(잘라 내고 다시 쓰기), 두 내용을 오가면 어느 look도 그 사이를 보지 못한 채 게시된다. 정해진 순서로 재현하는 test `TestTheSameContentWrittenAgainDidNotStay`(`stayed_test.go`: sleep 없이, 첫 look이 읽은 stamp와 달라질 때까지 다시 쓴다)가 `b0eca3d`와 `b5593be`에서 실패한다(scratch의 `stayed_on_b0eca3d.out`, `stayed_on_b5593be.out`). 고친 것: ADR-037 결정 C 4(다시 쓰인 파일에서 다시 읽힌 같은 내용은 나이를 다시 센다).
   - **그 고침에 처음 둔 예외가 같은 결함을 남겼고, 마지막 점검이 그것을 찾았다.** 예외는 "그 사이 glance가 바뀜을 보고 같은 내용을 읽었으면 나이를 잇는다"였다(시각만 바뀐 파일을 늦추지 않으려는 것: 앞선 리뷰의 M3-C(a)). 아래 3의 점검(`GOMAXPROCS=1`, 사본 넷)에서 `TestWhatDidNotStayIsNotPublished/the_shared_scope_moving_all_the_time`이 빈 파일의 게시로 실패했다("publication 0 has notes.md "", a version that was there 5.6ms at the most": 열여섯 번 가운데 열한 번, scratch의 `prev/g1_timing_with_the_vouch.out`). 프로세서가 하나이면 쓰는 goroutine이 잘라 낸 뒤 쓰기 전에 기다리는 동안에만 Worker가 돌아서, look도 glance도 저장마다 빈 파일을 읽는다: glance가 "같은 내용을 읽었다"고 이어 준 나이로 그 빈 파일이 게시되었다. 그 예외 한 줄만 뺀 사본과 견주었다(scratch의 `exp_strict.sh`, 출력 그대로):

```
== working_tree, GOMAXPROCS=1, 4 copies at once, -test.count=4 of TestWhatDidNotStayIsNotPublished, 02:36:21, load 5.99 12.24 18.84
   8     --- FAIL: TestWhatDidNotStayIsNotPublished/the_shared_scope_moving_all_the_time
  16     --- PASS: TestWhatDidNotStayIsNotPublished/a_short_interval
  16     --- PASS: TestWhatDidNotStayIsNotPublished/glances
   8     --- PASS: TestWhatDidNotStayIsNotPublished/the_shared_scope_moving_all_the_time
   8     run_test.go: publication N has notes.md "", a version that was there T at the most
== without_the_vouch, GOMAXPROCS=1, 4 copies at once, -test.count=4 of TestWhatDidNotStayIsNotPublished, 02:38:03, load 17.06 14.22 18.86
  16     --- PASS: TestWhatDidNotStayIsNotPublished/a_short_interval
  16     --- PASS: TestWhatDidNotStayIsNotPublished/glances
  16     --- PASS: TestWhatDidNotStayIsNotPublished/the_shared_scope_moving_all_the_time
== working_tree_again, GOMAXPROCS=1, 4 copies at once, -test.count=4 of TestWhatDidNotStayIsNotPublished, 02:39:54, load 36.86 21.89 21.25
  10     --- FAIL: TestWhatDidNotStayIsNotPublished/the_shared_scope_moving_all_the_time
  16     --- PASS: TestWhatDidNotStayIsNotPublished/a_short_interval
  16     --- PASS: TestWhatDidNotStayIsNotPublished/glances
   6     --- PASS: TestWhatDidNotStayIsNotPublished/the_shared_scope_moving_all_the_time
  10     run_test.go: publication N has notes.md "", a version that was there T at the most
   1     run_test.go: publication N has notes.md "v25\n", a version that was there up to 424.967791ms (the machine was slow)
== without_the_vouch_again, GOMAXPROCS=1, 4 copies at once, -test.count=4 of TestWhatDidNotStayIsNotPublished, 02:41:32, load 16.71 19.97 20.64
  16     --- PASS: TestWhatDidNotStayIsNotPublished/a_short_interval
  16     --- PASS: TestWhatDidNotStayIsNotPublished/glances
  16     --- PASS: TestWhatDidNotStayIsNotPublished/the_shared_scope_moving_all_the_time
== the package without the vouch, no race, 02:43:10, load 12.21 17.75 19.71
--- FAIL: TestTheSameContentAGlanceSawWrittenAgainKeepsItsAge (0.28s)
--- FAIL: TestTouchingAFileDoesNotPutItOff (0.00s)
    --- FAIL: TestTouchingAFileDoesNotPutItOff/times (22.44s)
```

   - 그래서 예외를 없앴다: glance가 무엇을 읽었든, 다시 쓰인 파일의 나이는 그것을 찾은 look부터 다시 센다. **치르는 값**: 수정 시각만 바뀐 파일(`touch`)도 다시 센다(다시 쓴 것과 가를 수 없다). main의 test `TestTouchingAFileDoesNotPutItOff`의 "times" 줄은 그 반대를 요구했다(M3-C(a)). 둘은 함께 설 수 없어 I3을 따랐고, 그 줄을 "시각을 바꾸는 동안이 아니라 멈춘 뒤에 게시된다"로 바꿨다. mode만 바뀐 것은 전처럼 이어진다("mode" 줄은 그대로 통과). **이것은 앞선 리뷰가 닫은 요구를 좁힌 것이다: ADR-037 "열린 질문" 4로 소유자와 reviewer에게 묻는다.** 규칙 자체의 test는 test의 시계로 돈다(sleep 없음): `TestTheSameContentAGlanceSawWrittenAgainDidNotStay`, `TestTheAgeOfAFileThatWasOnlyTouched`.
2. **test의 장치도 schedule에 기댔다.** 두 test의 쓰는 goroutine은 `os.WriteFile`(잘라 내고 쓴다)로 저장했고, test는 "게시된 내용이 얼마나 오래 그 자리에 있었는가"를 저장의 끝 시각으로만 셌다. 쓰는 쪽이 잘라 낸 뒤 쓰기 전에 멈추면(부하, `GOMAXPROCS=1`) 빈 파일이 실제로 quiet 시간보다 오래 있을 수 있고, 그때 빈 내용의 게시는 제품의 규칙대로다(그 내용은 그대로 있었다). test는 빈 내용을 "0초 있었다"로 세어 실패했다. 고친 것: test가 저장마다 시작과 끝을 재어, 각 내용(빈 상태 포함)이 **가장 길게 잡아** 얼마나 있었을 수 있는지로 판정한다(`saved.stayed`): quiet보다 짧게 있은 내용이 게시되면 실패, 쓰는 쪽이 멈춰 실제로 오래 있은 내용이면 그 사실을 log에 적고 통과한다. 판정은 느슨해지지 않았다: 짧게 있은 내용의 게시는 여전히 실패다.
3. 부하 아래의 반복: `GOMAXPROCS=1`로, 같은 test binary의 사본 여럿을 한꺼번에 돌렸다(scratch의 `chain3.sh`, 출력은 `g1/`).
   - 두 test와 형제들(`TestSavesThatGoOn…`, `TestWhatDidNotStayIsNotPublished`, `TestTheSameContent…`, `TestWhatWasNotWatchedIsNotOld`, `TestAFileThatStaysGoesWhateverElseIsGoingOn`, `TestALookForAHintDoesNotPublishHalfAFile`, `TestTheAgeOfAFileThatWasOnlyTouched`, `TestTouchingAFileDoesNotPutItOff`, `TestAnApplicationThatFailsIsTriedAtTheInterval`), 사본 넷을 한꺼번에, 각각 `-test.count=4` (03:27:42 → 03:40:42, load average 11.68 → 7.26):
     - copy 1: 48 top-level PASS, 0 top-level FAIL, 96 subtest PASS, 0 subtest FAIL, 0 notes of a stalled writer; PASS
     - copy 2: 48 top-level PASS, 0 top-level FAIL, 96 subtest PASS, 0 subtest FAIL, 0 notes of a stalled writer; PASS
     - copy 3: 48 top-level PASS, 0 top-level FAIL, 96 subtest PASS, 0 subtest FAIL, 0 notes of a stalled writer; PASS
     - copy 4: 48 top-level PASS, 0 top-level FAIL, 96 subtest PASS, 0 subtest FAIL, 0 notes of a stalled writer; PASS
     - test마다 열여섯 번(사본 넷 × 네 번)씩이고 `TestWhatDidNotStayIsNotPublished`의 세 줄도 열여섯 번 모두 통과했다. 나이의 예외를 없애기 전의 같은 점검에서는 그 test가 열여섯 번 가운데 열한 번 실패했다(위 1)
   - package 전체, 사본 셋을 한꺼번에, `-test.parallel 4` (03:40:42 → 03:50:35, load average 7.26 → 13.93):
     - copy 1: 264 top-level PASS, 4 top-level FAIL, 0 SKIP; FAIL
     - copy 2: 265 top-level PASS, 3 top-level FAIL, 0 SKIP; FAIL
     - copy 3: 268 top-level PASS, 0 top-level FAIL, 0 SKIP; PASS
     - 실패한 test(TestAFailedPublicationWaitsForTheInterval, TestR3CodexH2bACommandStoppedBeforeASaveWentBack, TestR3CodexM3ABundleThatCannotBeWrittenDownFillsNoQueue, TestR3CodexN5TheJournalIsNotWrittenAgainForEachFile, TestTheWaitFollowsTheHeads)는 **모두 같은 오류 하나**다: `exec: WaitDelay expired before I/O complete`(일곱 번, 출력은 `g1/package.1.log`·`g1/package.2.log`). `internal/gitexec`가 git을 부를 때 두는 `cmd.WaitDelay = time.Second`(process가 끝난 뒤 그 출력을 다 읽기를 기다리는 한도)가 지난 것이다: 프로세서 하나에 package 사본 셋(각각 test 넷을 나란히)이 몰려 그 출력을 읽는 goroutine이 1초 안에 돌지 못했다고 본다(그 까닭은 추론이고, 오류 문장이 말하는 것은 한도가 지났다는 것까지다). 게시나 유실의 판정이 실패한 것은 없다. 시간에 기대는 test들은 세 사본 모두에서 통과했다. Worker에서 이 오류는 git 명령의 실패로 돌아가 그 look이 실패한다(읽어서 본 것이고, 그 뒤의 look이 바르게 잇는지를 이 오류로 따로 시험하지는 않았다). `internal/gitexec`는 이 task의 범위 밖이고 그 줄은 이 task가 바꾸지 않았다(P1-002·P1-003A의 commit에서 온 것이다): **고치지 않았고, 총괄 agent에게 넘긴다**(같은 조건의 `b5593be`는 돌려 보지 않았다). **이 점검의 package 전체 쪽은 통과가 아니다**: 사본 셋 가운데 둘이 이 오류로 실패했다.
   - "notes of a stalled writer"는 test가 "쓰는 쪽이 멈춰 그 내용이 실제로 오래 있었다"고 log에 적은 횟수다: 0이 아니면 그 실행에서 장치의 그 경우가 실제로 일어났고 test가 그것을 바르게 판정했다는 뜻이다.

### 이어받은 것 (session이 끊긴 자리)

앞의 agent의 tree(HEAD `86c0978`, 바뀐 파일 열일곱과 새 test 파일 둘, 모두 commit 전)는 엔진을 다시 쓴 가운데였다. 이어받을 때의 상태와 마친 것:
- **빌드는 되었고, 놓기·되돌리기·복구의 기존 test 스무 개쯤이 실패했다**(이어받아 처음 돌린 결과). 까닭은 둘이었다. 하나는 test다: 엔진의 fault 단계 `readback`이 `after`(확인 전)와 `held`(확인 뒤)로 갈렸는데 test 대부분이 옛 이름에 서 있었고, 한 번만 나야 하는 fault가 되돌리기에서 다시 났다. 옮기고 고쳤다. 다른 하나는 제품이다: 맞바꾸기도 link도 없는 길(`into`·`take`·`copyNew`·`placeHeld`)이 그 자리에 놓은 객체를 쥔 채 돌려주지 않아 놓은 뒤의 확인이 서지 않았고, 지운 것을 되살릴 앞 내용을 얻지 못한 경우를 오류가 아니라 불확실로 적었다. 고쳤다.
- **이어받은 엔진의 결함 넷을 기존 test가 찾았다**: 놓지 못한 새 파일의 빈 directory가 남았다(`cancel`). 같은 묶음의 지움이 비운 directory에 새 파일을 놓지 못했다(`putNew`). 멈춘 뒤의 맞바꾸기에서 나온 사용자의 앞 저장이 Worker의 것으로 적혀 지워질 수 있었다(`settle`). 끝난 적용의 복구가 돌려 놓을 저장을 그대로 두었다(`tree.recover`).
- **판정을 세게 하고 칸을 더하자 제품의 결함 다섯이 더 나왔다.** 옮기기 바로 전의 저장 뒤, Worker가 돌려 놓는 동안의 모든 경계에 사용자의 행동과 멈춤을 다시 넣은 칸(더한 첫 실행에서 15,569칸 가운데 68칸 실패: scratch의 `matrix_run6_before_fix.out`), 그 위에 둘째 저장과 멈춤을 넣은 세 사건의 칸(15,832칸 가운데 18칸 실패: `matrix_run9_before_fix.out`), 그리고 mutation이 잡히지 않아 줄을 더한 test 하나가 찾았다.
  1. 돌려 놓기 전에 사용자가 그 자리의 Worker 파일에 제자리 쓰기를 하면, 돌려 놓는 맞바꾸기가 그 쓰기를 Worker의 파일로 거두어 지웠다(34칸: 가장 나중 저장의 유실). `giveWay`가 그 자리를 identity로만 보고 내용을 보지 않았다.
  2. 그 사이 사용자가 그 자리를 지우면, 뒤따르는 되돌리기가 그 경로를 불확실로 표시했다(32칸: Codex N1과 같은 갈래의 거짓 표시).
  3. 되돌려 놓는 맞바꾸기에서 저장이 나온 뒤, 그것을 돌려 놓기 전에 멈추면 복구가 그 저장을 `.aeos-kept`에만 남겼다(2칸: journal이 "되돌려 놓았다"만 적고 그 자리에 Worker가 둔 객체를 적지 않았다).
  4. 저장을 돌려 놓는 맞바꾸기에서 둘째 저장이 나온 바로 뒤에 멈추거나 journal을 쓰지 못하면, 둘째 저장이 `.aeos-kept`에만 남고 첫 저장이 제자리에 남았다(18칸: 나온 것을 "돌려 놓을 저장"으로 적기 전에 다른 일을 했다).
  5. 둘째 저장이 첫 저장의 자리를 차지한 맞바꾸기 바로 뒤에 멈추면, 복구가 나온 첫 저장을 Worker의 파일로 적어 지웠다(`TestR3CodexH2bACorrectiveExchangeCutShort`의 둘째 줄: I4).

  다섯 다 고쳤고(ADR-037 A 1·A 6), mutation M21–M23·M26·M27이 그 칸과 test가 그 고침을 지키는 것을 보인다. **이 다섯은 reviewer가 찾은 것이 아니라 구현한 쪽이 찾은 것이다: 4차 리뷰가 따로 보아야 한다.** 같은 종류가 더 없다는 증거는 없다: matrix의 한 칸은 사건 셋까지다.
- **quiet time**: 앞의 agent의 stamp 규칙은 `touch`만 한 파일의 나이도 다시 셌다(기존 test `TestTouchingAFileDoesNotPutItOff`가 실패). 뒤의 agent는 그 test를 지키려고 사이에 "정해진 시간까지만 이어 준다"를 넣었다가 다른 test(`TestWhatWasNotWatchedIsNotOld`)가 그것이 틀렸음을 보여 버렸고, 다음에 glance의 보증(`pathAge.seen`)을 넣었다가 마지막 점검이 그것도 틀렸음을 보여 버렸다(위 "시간에 기대던 두 test" 1). **끝의 규칙은 앞의 agent의 것과 같다**: 다시 쓰였거나 시각이 바뀐 파일의 나이는 다시 센다. 달라진 것은 그 기존 test의 "times" 줄이다.
- **unix가 아닌 build가 깨져 있었다.** 마지막 점검의 `GOOS=windows go vet`이 찾았다: 엔진이 unix 쪽 파일에만 있는 `pathErr`를 불렀다(`placement.go`). unix가 아닌 쪽에 그대로 돌려주는 `pathErr`를 두었다(`dirfd_other.go`: 거기서는 `os.Root`가 scope 안의 link를 따르므로 그 오류로 읽을 것이 없다). 그 build가 놓기를 지원한다는 뜻이 아니다(ADR-037 A 7 그대로).
- **package test의 시간과 `-race` 실행의 실패 하나**: 위 "package의 시간".
- **Syncer를 지나는 재현 test**(`review3_sync_test.go`)와 R3-L1·H5b·H9(journal의 머리만 있는 꼴)·N4의 test, 시간에 기대던 두 test의 고침, 측정, mutation, 이 기록과 ADR은 뒤의 agent가 썼다. 앞의 agent의 엔진 안 test(`review3_test.go`)와 matrix는 남기고 더했다(돌려 놓는 맞바꾸기 동안의 칸, 판정 둘).

### 실행한 명령과 결과 (작업 tree, macOS arm64, 구현한 agent의 실행: 독립 검증이 아니다)

| 명령 | 결과 |
|---|---|
| `go test -count=1 -run 'TestR3\|TestCodex\|TestTheSameContent\|TestTheAgeOfAFileThatWasOnlyTouched' -v ./internal/worker/configsync/` | ok (top-level 30개와 subtest 48개 통과, 실패 0; 15.172초) |
| 같은 test 파일(`review3_sync_test.go`)을 `b5593be`의 사본에서 | top-level test 15개 실패, 1개 통과(출력은 scratch의 `r3_on_b5593be.out`). 통과한 것과 돌릴 수 없는 것은 아래 표에 줄마다 적는다 |
| `go test -count=1 -run TestPlacementInterleavings -v` (macOS) | 16,621칸, 실패 0 (51.23초) |
| `b5593be`의 matrix에 4회차의 판정을 넣어 | 위 "먼저 계약" 1 |
| mutation 27개 | 26개 잡힘 (위) |
| `go test -count=1 ./internal/worker/configsync/` | ok (275.765초) |
| `go test -race -count=1 ./internal/worker/configsync/` | ok (413.458초) |
| `go test -race -count=20 -run 'TestR3\|TestCodex\|TestTheSameContent\|TestWhatDidNotStayIsNotPublished\|TestSavesThatGoOnDoNotPutOffLooksForGood\|TestAnApplicationThatFailsIsTriedAtTheInterval\|TestTheAgeOfAFileThatWasOnlyTouched\|TestTouchingAFileDoesNotPutItOff' ./internal/worker/configsync/` | ok (461.079초) |
| `go test -race -count=1 ./internal/worker/ ./cmd/worker/...` | ok   internal/worker 170.390s; ok   cmd/worker 1.922s |
| `GOMAXPROCS=1` 사본 여럿 | 시간에 기대는 test: 사본 넷 모두 통과. package 전체: 사본 셋 가운데 **둘 실패**(git 호출의 `WaitDelay` 오류 일곱). 위 "시간에 기대던 두 test" 3 |
| `gofmt -l internal/worker cmd/worker` | 출력 없음 |
| `GOOS=darwin\|linux\|windows\|freebsd go vet ./internal/worker/... ./cmd/worker/...` | darwin: exit 0, linux: exit 0, windows: exit 0, freebsd: exit 0 |
| `mise exec -- make check` | exit 0 (web-check, go-check, docs-check, compose-check, contract-check. 그 안의 `go test`에서 configsync는 263.7초) |
| `python3 scripts/validate_bundle.py` | exit 0 (마지막 줄: `PASS: 30 policies / 30 trace rows / 30 acceptance cases, all specs present; 8 phases; structured document parse and API `) |
| `make docs-check` | exit 0 (마지막 줄: `OK`) |
| `git diff --check` | exit 0 (출력 없음) |
| Linux에서의 matrix와 package test | **돌리지 못했다**(이 PC에 Go image가 없고 받지 않는다): push 뒤 CI |

모든 `go` 명령은 `mise exec --`로 돌렸다. 점검은 commit하기 전의 작업 tree에서 돌렸다: 그 tree의 code와 test는 `d1b48e7`의 것과 같다(점검의 앞뒤와 commit 뒤에 `86c0978`에 대한 diff의 hash가 같음을 확인했다). `4481fbb`(test)와 `57780da`(엔진)는 그 사이의 단계다: `4481fbb`의 test는 그 다음 두 commit의 code가 있어야 build되고, `57780da`는 build만 확인했다(test는 `d1b48e7`에서 돈다).

### backlog로 가는 것 (총괄 agent가 registry에 등록한다)

| 출처 | 무엇 |
|---|---|
| Codex L1 (Low·Backlog), Claude N7 | identity가 없는 OS를 흉내 낸 test가 없다. 바깥 test의 `Fatal`을 subtest에서 쓰는 곳 |
| Codex L3 (Low·Backlog), Claude N7 | `unix.Linkat`이 없는 unix(AIX, Solaris·illumos)에서 build되지 않는다 |
| Codex §7 "Non-Unix staging identity and placement behavior" (Low·P2), Claude R3-L5 | unix가 아닌 OS의 identity와 놓기: P2의 BL-035(Windows native)와 함께 |
| Codex N8, Claude N8 (Low·Backlog) | 오래 떨어져 있던 뒤 조상을 찾는 fetch가 revision마다 한 번이다 |
| Claude R3-L9 (Low·Backlog) | 되돌려 맞바꾼 symlink가 `.aeos-kept`에 둘째 이름과 틀린 경고를 남긴다. 모르는 journal version이 그 scope를 멈춘다 |
| Claude R3-L2 (Low) | 적용 비용을 더 줄이는 것(이 회차에 줄인 뒤의 값은 위) |
| Claude R3-L7 (Low) | 권한 거절 뒤 같은 변경을 다시 보내기까지의 1시간을 줄이는 것 |
| Claude R3-L4 (Low)의 나머지 | matrix를 `Syncer`와 장부로 지나게 하는 것(이 회차에는 이름한 test가 그것을 본다) |

## 리뷰 2차의 수정 (`ee89b8f` 뒤의 commit, 3회차 리뷰 전)

리뷰 2차(`0cc14e8`)의 판정은 둘 다 FAIL이었다. Codex CLI: high 8(H1–H6, H8, H9), medium 5(M1, M2, M3, M5, M6), low 3(L1–L3). 새 문맥 Claude: medium 1(N1), low 7(N2–N8). 아래 표의 판정과 심각도는 reviewer의 것 그대로다. "0cc14e8에서"는 그 test를 `0cc14e8`의 code에 얹어 돌린 결과다(test가 부르는 helper만 `0cc14e8`의 이름에 맞춘 사본, scratch에서. 그 code에 없는 fault 단계는 가장 가까운 단계로 옮겼다).

| 결함(판정·심각도 그대로) | 고친 것 (code) | test | 0cc14e8에서 |
|---|---|---|---|
| Codex H1 High·Required: 실패한 되돌리기가 지움의 복구 증거를 없앤다 | 지움은 경로의 identity를 journal에 적은 뒤 비켜 둔다(`takeOut`의 `Taken`). 되돌리기는 경로 하나가 실패해도 나머지를 하고, 모두 끝났을 때만 staging을 치운다(`placer.undo`). 실패하면 journal과 staging을 남기고 다음 시작이 journal로 다시 한다 | `TestH1AFailedUndoingOfARemovalIsNeverPublished` | 실패 |
| Codex H2 High·Required: 맞바꾼 뒤의 저장이 지워지거나 밀려난다 | 맞바꾼 뒤 그 자리를 읽어 Worker가 검증한 객체·내용이 아니면 그대로 두고 충돌(결정 28, `exchange`·`uncertain`). 저장이 여럿이면 다시 맞바꾸기를 한도 없이 하고, 저장마다 다시 드러나기 전에 staging의 둘째 이름으로 잡아 journal에 적는다(`giveWay`·`keep`). 치우기는 그 경로의 앞·뒤 내용만 본다(`clean`) | `TestH2AWriteAfterTheExchangeStaysAsAConflict`(셋), `TestH2ThreeSavesAroundTheExchange` | 셋 모두 실패. 세 저장의 test는 0cc14e8에 그 자리의 fault 단계가 없어 그대로 옮길 수 없었다(`swap`·`rename`의 횟수로 시도했으나 한 번만 걸린다): 재현으로 세지 않는다 |
| Codex H3 High·Required, Claude N5 Low: 맞바꾼 뒤의 지움을 되돌리기가 되살린다 | 되돌리기는 그 자리가 Worker가 놓은 그 객체와 내용일 때만 옛 파일을 되돌려 놓는다. 비었으면 충돌(`unplace`) | `TestH3ARemovalAfterTheExchangeIsNotUndone` | 실패 |
| Codex H4 High·Required: staging 쓰기가 바뀐 directory link를 따른다 | staging은 `mkdirat`로 배타적으로 만든 directory를 handle로 쥐고 identity를 지닌다. 그 안의 파일은 그 handle로만 만들고 연다(`staging`, `dirfd_unix.go`). journal이 말하지 않는 staging이나 다른 객체로 바뀐 staging은 통째로 `.aeos-kept`로(`resume`·`recheck`·`sweep`) | `TestH4AStagingDirectoryReplacedByALinkIsNotWrittenThrough` | 실패 |
| Codex H5 High·Required, Claude N3 Low: 확인한 handle이 놓인 객체가 아닐 수 있다 | 맞바꾸기 바로 전에 그 이름의 객체가 Worker가 만든 identity와 내용인지 다시 본다(`verify`). 아니면 놓지 않고 `apply.failed`. 그 뒤(확인과 system call 사이)의 바뀜은 결정 28의 충돌 | `TestH5AStagedFileReplacedBeforeTheExchangeIsNotPlaced`(rename, link), `TestH5AStagedFileChangedAfterItWasVerifiedIsAConflict` | 앞의 것 실패. 뒤의 것은 0cc14e8에서도 통과한다: 0cc14e8도 그 bytes를 제자리에 두었고, 결정 28이 그 결과를 규칙으로 정했다(이 test는 회귀를 막는 것이다) |
| Codex H6 High·Required: 제안의 증거가 판단 전에 사라질 수 있다 | `rebind`가 제안을 지우지 않는다(`ledger.go`). `publish.forbidden`은 앞서 보낸 요청에 대해 아무것도 말하지 않으므로 제안을 남긴다(`publish`의 `refuseAll`, `resend`) | `TestH6AProposalOutlivesARebinding`, `TestH6ARefusalOfWhoSendsKeepsTheProposal` | 둘 다 실패 |
| Codex H8 High·Required: 하지 않은 작업을 복구가 덮어쓴다 | 복구는 계획을 다시 돌리지 않고 journal의 경로마다 사실과 지금 그 자리를 대어 본다(`settle`·`undo`). 내용이 `After`와 같아도 Worker의 객체가 아니면 사용자의 저장이다 | `TestH8SavesBeforeAnyExchangeAreNotUndoneAfterAStop` | 실패 |
| Codex H9 High·Required: Worker가 만들지 않은 staging 파일을 치우기가 지운다 | 배타적 만들기가 성공한 뒤에만, identity와 함께 journal에 적는다(`make`). 이름이 이미 있으면 Worker의 것이 아니다 | `TestH9AStagedNameTakenBeforeIsNotTheWorkers` | 실패 |
| 소유자 결정 28 (총괄 agent의 STEP 2) | 맞바꾼 뒤 그 자리가 검증한 것이 아니면 그대로 두고 충돌. 그 revision은 전부 아니면 전무로 실패하고 다른 경로는 되돌린다. `personal/`의 충돌은 장부(`Conflicts`)에 남아 다시 시작·look·glance·다시 시도에도 게시되지 않는다(`hold`). 맞바꾸기 전의 staging 손상은 `apply.failed`이고 아무것도 놓이지 않는다 | `TestDecision28ARevisionWithAPathNotAsPlaced`, 위 H5 둘 | 실패 |
| Codex M3 Medium·Required, Claude N1 Medium: 답 없는 제안 아홉이 새 저장을 막는다 | 답을 받지 못한 제안이 있으면 새 제안을 만들지 않고 look마다 마지막 제안을 같은 commit·같은 bundle(`sent.bundle`)로 다시 보낸다(`resend`). 내용 거절만 그 commit을 끝낸다(서버는 parent를 본 뒤에 내용을 본다: `internal/configrepo/worker.go` `WorkerPublish`). 한도(`maxUnanswered`, 마지막 포함 8)는 bundle이 없는 전의 장부에만 쓰인다 | `TestUnansweredProposalsAreSentAgainUntilAnswered`, `TestUnansweredProposalsOfAnOlderLedgerAreBounded`, `TestTheProductsPace`(상수 `maxUnanswered`·`refusalRetry`) | 첫째 실패 |
| Codex M1 Medium·Required: 알아본 rename이 뒤의 제자리 쓰기에 2초를 준다 | look이 찾은 파일이 glance가 본 그 파일(identity·크기·시각)인지 다시 재고서야 2초 쪽이다(`arrived`). 게시한 뒤 `whole`을 지운다 | `TestAWriteInPlaceAfterAWholeArrivalIsNotTakenAsWhole`, `TestWhatArrivedWholeIsForgottenOncePublished` | 앞의 것 실패 |
| Codex M2 Medium·Required: 뒤의 변경이 함께 찾은 파일을 가른다 | 혼자 가는 변경은 그것이 기다린 변경(그 groupWait 안에 찾은 것)을 데리고 간다(`ripe`의 `with`) | `TestALaterChangeDoesNotSplitWhatWasFoundTogether` | 실패 |
| Codex M5 Medium·Required: 맞바꾸기 없는 길이 치우는 동안 멈출 수 있다 | `.aeos-kept`의 이름은 경로마다 directory(`<시각>-<번호>/<경로>`)라 길어지지 않는다. 이름이 있으면 다음 번호(64까지), 그 밖의 오류는 오류다(`setAside`) | `TestM5ALongNameLeftInStagingIsKept` | 끝나지 않음(시간 초과) |
| Codex M6 Medium·Required: 손실이 있는 대체 작업 일부가 경고하지 않는다 | 잡아 둘 것 없이 되돌려 놓는 길도 경고하고, 명령(`resolve`)의 tree도 Worker와 같은 경고를 쓴다(`manage.go` `openDesk`) | `TestM6APutBackWithNothingHeldIsWarned`, `TestM6TheCommandsTreeWarns` | 뒤의 것 실패. 앞의 것은 0cc14e8에서 통과한다: Codex의 설정을 그대로 재현하지 못했다 |
| Claude N2 Low: 남긴 파일 이름이 어느 파일인지 말하지 않는다 | 이름을 `.aeos-kept/<시각>-<번호>/<그 경로>`로(`keptPath`), runbook을 맞췄다 | `taken_test.go`의 `keptFiles`를 쓰는 test들(경로로 본다) | — |
| Claude N3 Low: 맞바꾼 직후의 제자리 쓰기를 손상으로 본다 | 결정 28로 충돌이 되었다. 사용자가 보는 것은 ADR-037 한계 11 | `TestH2AWriteAfterTheExchangeStaysAsAConflict` | 위 |
| Claude N4 Low, Codex L2 Low·Backlog: 기록 | ADR-037 B 머리말과 ADR-016 결정 5의 기록(parent mismatch는 끝이 아니다), ADR-016 한계 7(보낸 내용은 base가 아니다: 충돌), ADR-037 64행 쪽(지움이 12초 쪽 변경과 함께 가는 경우), 옛 번호를 쓰던 code 주석, 아래 C 절의 주기 8초·"한계 12"·"한계 6", "모든 유실 경로를 닫았다"는 문장들, task 기록의 그때 상태 표시 | — | — |
| Claude N6 Low: test 공백 | 아래 mutation의 N6a–N6c와 T1 | `TestWhatArrivedWholeIsForgottenOncePublished`, `TestAProposalRefusedInPartIsNotKept`, `TestThePollIsOffWhenItIsNotShorterThanTheInterval`, `TestUnansweredProposalsAreSentAgainUntilAnswered`(한도 뒤) | — |
| Codex §7: moved-head test의 기다림이 진전 없이도 이어진다 | 기다림을 마지막 **시도**부터 재고, 시도한 look 뒤의 look이 시도 없이 끝나면 곧 실패한다 | `TestAPublicationOnAMovedHeadIsTriedAgainSoon` | — |

### 단계 경계 × 밖의 행동 (`TestPlacementInterleavings`, `matrix_test.go`)

작업 셋(바꾸기, 새 파일, 지우기) × 뒤의 변경이 실패하는지(z.md가 commit에서 거절된다) × scope 둘 × 그 적용이 지나는 단계 경계(fault 단계마다, 그 경로의 몇 번째인지까지) × 밖의 행동 열(제자리 쓰기, rename 저장, 지움, 만들기, staged 파일을 rename으로 바꿈, link로 바꿈, staging directory를 link로 바꿈, staged 이름을 먼저 만듦, 그 자리에서 멈춤, process가 죽음). 행동 하나와, 이어진 두 경계의 행동 둘. 멈추거나 죽은 칸은 다시 시작해 look을 둘까지 더 한다. 결과가 아니라 불변식을 본다(ADR-037 "검증").

| 돌린 때 | 칸 | 실패 | 실패한 칸의 종류 |
|---|---|---|---|
| 첫 실행(엔진의 첫 꼴) | 15240 | 1126 | 실패한 revision인데 그 자리에 새 내용이 충돌 없이 있다 486, 남의 내용이 충돌 없이 있다 164, 그 자리에 link 284(그 가운데 138은 경로도 없어짐), 경로가 없어짐 20, 그리고 test 쪽의 결함 172(밖의 행동이 staging link를 따라 victim directory에 썼다, other.md를 link로 바꿨다) |
| 고친 뒤(되돌리기의 불일치를 충돌로, 되돌리기의 새 이름, harness: 밖의 행동을 `O_NOFOLLOW`로) | 15240 | 180 | 남의 내용이 충돌 없이 84, 이어지는 look 뒤에도 되돌리지 못함 60, 새 내용이 충돌 없이 36 |
| 고친 뒤(끊긴 옮기기를 staging의 이름으로 정하기, 지움의 identity를 옮기기 전에 적기, 되돌린 뒤 읽어 보기) | 15240 | 20 | 남의 내용이 충돌 없이 20: 놓기 맞바꾸기 직후 staging에 나온 옛 파일을 rename으로 바꾼 뒤 멈춤·죽음, 되돌리기의 맞바꾸기에서 저장과 staging 바꿈이 겹침 |
| 고친 뒤(맞바꾼 뒤 나온 것이 그 자리에 있던 객체인지 identity로 보기) | 15240 | 4 | 같은 종류, 맞바꾼 직후 죽은 칸: 그 자리의 identity가 journal에 없었다 |
| 고친 뒤(맞바꾸기 바로 전 그 자리의 identity를 journal에 적기: `From`) | 15780 | 0 | (journal에 적는 일이 하나 늘어 경계가 540 늘었다) |

이 test는 다시 지은 엔진의 단계를 지난다: `0cc14e8`의 code에는 같은 단계가 없어 그대로 돌릴 수 없다. `0cc14e8`에서 실패한 것은 위 표의 재현 test들이다.

### Mutation (고친 code를 하나씩 되돌리거나 깨고, 이름한 test가 잡는지)

script는 scratch의 `mut4.py`(한 번에 하나를 바꾸고 이름한 test를 `-count=1`로 돌린 뒤 되돌린다). 첫 실행에서 잡히지 않은 다섯(E3, E6, E7, E9, E11)과 바꿀 글이 셋이던 E1, 대상이 맞지 않던 E10·E15는 test를 더하거나 mutation을 바로잡아 다시 돌렸다. 아래는 마지막 결과다.

| | 바꾼 것 | 잡은 test | 결과 |
|---|---|---|---|
| E1 | 맞바꾸기 바로 전의 확인(`verify`)을 건너뜀 | `TestH5AStagedFileReplacedBeforeTheExchangeIsNotPlaced` | 잡힘 |
| E2 | 맞바꿔 나온 것이 그 자리에 있던 객체인지 보지 않음(`From`) | `TestPlacementInterleavings/replace` | 잡힘 |
| E3 | 맞바꾼 뒤 그 자리를 읽어 보지 않음 | `TestPlacementInterleavings/replace`(재현 test들은 `readback`이 따로 잡아 첫 실행에서는 못 잡음) | 잡힘 |
| E4 | 그 자리가 놓은 것이 아니어도 충돌로 적지 않음 | `TestH2AWriteAfterTheExchangeStaysAsAConflict`, `TestDecision28…`, `TestH3…` | 잡힘 |
| E5 | staging의 모든 파일을 Worker의 것으로 봄 | `TestH9…`, `TestH2ThreeSavesAroundTheExchange` | 잡힘 |
| E6 | 실패한 되돌리기 뒤에도 staging을 치움 | `TestH1…`(더한 단언: 꺼낸 파일이 staging에 남는다) | 잡힘 |
| E7 | 사용자가 비운 자리에 옛 파일을 되돌려 놓으려 함 | `TestH3ARemovalBeforeTheUndoingIsNotUndone`(새 test) | 잡힘 |
| E8 | 바로잡는 맞바꾸기를 한 번만 | `TestH2ThreeSavesAroundTheExchange` | 잡힘 |
| E9 | journal이 말하지 않는 staging directory를 이어받음 | `TestH4AStagingDirectoryReplacedWhileStoppedIsKept`(새 test) | 잡힘 |
| E10 | 남길 이름을 2회차의 꼴(`<시각>-<번호>-<staging 이름>`)로 | `TestM5ALongNameLeftInStagingIsKept` | 잡힘 |
| E11 | 명령의 tree가 경고하지 않음 | `TestM6TheCommandsTreeWarns`(경고 셋을 실제로 부르게 고침) | 잡힘 |
| E12 | `rebind`가 제안을 지움 | `TestH6AProposalOutlivesARebinding` | 잡힘 |
| E13 | 권한 거절이 앞서 보낸 제안을 지움 | `TestH6ARefusalOfWhoSendsKeepsTheProposal` | 잡힘 |
| E14 | 마지막 제안을 다시 보내지 않음 | `TestUnansweredProposalsAreSentAgainUntilAnswered` | 잡힘 |
| E15 | 다시 보낸 제안이 내용으로 거절되어도 남김 | `TestAProposalSentAgainAndRefusedForWhatItHoldsIsOver`(새 test) | 잡힘 |
| N6a | 게시한 뒤에도 `whole`을 남김 | `TestWhatArrivedWholeIsForgottenOncePublished` | 잡힘 |
| N6b | 일부 거절된 제안을 남김 | `TestAProposalRefusedInPartIsNotKept` | 잡힘 |
| N6c | 기본 주기에서도 poll | `TestThePollIsOffWhenItIsNotShorterThanTheInterval` | 잡힘 |
| M1 | glance가 본 뒤의 제자리 쓰기도 온전한 것으로 | `TestAWriteInPlaceAfterAWholeArrivalIsNotTakenAsWhole` | 잡힘 |
| M2 | 혼자 가는 변경이 기다린 변경을 데려가지 않음 | `TestALaterChangeDoesNotSplitWhatWasFoundTogether` | 잡힘 |
| T1 | 움직인 head 위의 게시를 다음 look이 아니라 정해진 때에 | `TestAPublicationOnAMovedHeadIsTriedAgainSoon` | 잡힘(패키지 시간 초과가 아니라 그 test 안에서 32초에 끝남) |

스물한 개 모두 잡혔다. 첫 실행에서 못 잡은 다섯 가운데 E3은 같은 것을 다른 곳(`readback`)이 지키는 겹친 보호였고, 나머지 넷은 test가 그 경우를 지나지 않았다(E6: 실패한 되돌리기 뒤 staging을 보지 않았다, E7: 그 자리를 비운 때가 맞바꾸기 안이어서 되돌리기에 닿지 않았다, E9: 다른 directory로 바뀐 staging의 경우가 없었다, E11: 경고 함수가 있는지만 봤다).

### 실행한 명령과 결과 (code `2e77e77`, test `af2f789`, `5275c7e`(아래 "make check가 찾은 것"), macOS arm64, 구현한 agent의 실행: 독립 검증이 아니다)

| 명령 | 결과 |
|---|---|
| `gofmt -l ./internal ./cmd` | 출력 없음 |
| `GOOS={darwin,linux,windows,freebsd} go vet ./internal/worker/... ./cmd/worker/...` | 넷 모두 ok(windows는 `matrix_test.go`에 build 조건 `darwin \|\| linux`를 둔 뒤) |
| `go test -count=1 -run TestPlacementInterleavings -v ./internal/worker/configsync/` | 15780칸, 실패 0 (190.8초; fsync를 뺀 뒤 33.6초) |
| `go test -count=1 ./internal/worker/configsync/` | ok (630.7초, test commit 전의 tree. 그 뒤 더한 test는 아래 -race 실행에 든다) |
| `go test -race -count=20 -run '<바뀌고 새로 든 test 마흔여섯 남짓>' ./internal/worker/configsync/` (목록: scratch의 `race20_tests.txt`) | ok (424.7초) |
| `go test -race -count=20 -run 'TestUndoingDoesNotWaitForAFetchNobodyWaitsFor\|TestAFileThatIsNotWhatWasSentIsTakenBack\|TestUndoingPutsBackOnlyWhatTheRecordSays\|TestAStagedFileChangedBeforeItIsPlacedIsNotLeftInPlace'` | ok (92.3초) |
| `go test -race -count=3 ./internal/worker/configsync/` (matrix 포함, `af2f789`) | ok (2872.3초) |
| `go test -race -count=1 ./internal/worker/configsync/` (마지막 commit) | ok (1058.9초) |
| `go test -race -count=20 -run TestAPublicationOnAMovedHeadIsTriedAgainSoon` (마지막 commit) | ok (277.3초) |
| `make check` | 첫 두 번 실패, 고친 뒤 통과(608초, configsync 488.0초): 아래 |
| `go mod verify` | all modules verified |
| `make docs-check`(`validate_bundle.py`, `test_pr_audit.py`) | ok(66 tests, `make check` 안에서도) |
| `git diff --check` | 출력 없음 |
| mutation `mut4.py` | 스물한 개 모두 잡힘(위 표) |

**make check가 찾은 것.** (1) `make test`는 go test의 기본 시간 한도(10분)로 돈다. matrix가 더해진 configsync가 그 안에 끝나지 않았다(`TestPlacementInterleavings`가 6분 40초째에 시간 초과). 칸마다의 fsync(macOS에서 `F_FULLFSYNC`)가 시간의 대부분이었다: 칸을 여럿씩 함께 돌려도 빨라지지 않았다(243.6초). 그래서 tree에 test만 쓰는 `unsynced`(staging에 쓴 것을 disk로 flush하지 않는다)를 두고 matrix에서만 켰다: matrix는 단계의 순서를 보고 machine을 멈추지 않는다. 제품의 길은 그대로 flush한다. (2) `TestAPublicationOnAMovedHeadIsTriedAgainSoon`의 "always says the head moved"(dde676b의 test)가 make check의 부하에서 한 번 실패했다: 넷째 시도 뒤의 look이 7.696초 뒤에 시작했고 한도는 8 − 0.3초였다. 제품은 다음 look을 그 look이 **시작한** 때부터 잰다(`nextLook`). test가 look 하나의 시간을 quiet(0.3초)로 잡았던 것을 그 look이 실제로 걸린 시간으로 바꿨다. 단언의 뜻(주기만큼 기다린다)은 그대로다. configsync는 make check 안에서 488초였다: 기본 한도까지 약 110초가 남는다(CI의 Linux에서 잰 값은 아니다).

두 Mac에서는 이 commit으로 재지 않았다. 사전 측정(`5ec6230`)은 위 "리뷰 1차의 수정"의 것 그대로이고 gate 증거가 아니다.

### 정한 것 가운데 총괄 agent의 지시와 다르게 한 것

- (STEP 1 (c)) "그 밖의 것은 `.aeos-kept`로": 경로를 알 수 없는 staging 항목은 staging의 이름으로 남긴다(경로가 없다). journal이 말하지 않는 staging directory는 항목마다가 아니라 통째로 옮긴다: 그 안의 무엇도 Worker의 것이라고 할 증거가 없고, 하나씩 열면 그 directory를 따라가게 된다.
- (STEP 1 (f)) 한도 없는 다시 맞바꾸기는 그대로 했다. 다만 Worker가 놓은 것이 그 자리에서 사라지면(지움) 거기서 멈추고 그 지움이 남는다(되살리지 않는다: (g)).
- (STEP 3) "look마다 다시 보낸다": 지금의 변경이 마지막 제안과 같으면 다시 보내기 대신 전의 길로 같은 commit을 만든다(같은 commit이므로 결과는 같다). 권한 거절 뒤에는 그 commit을 `refusalRetry`(1시간) 동안 다시 보내지 않는다: 권한이 없는 동안 look마다 거절을 받는 것을 피한다. 그 사이 제안은 남는다.
- (STEP 6) backlog 항목은 registry에 등록하지 않고 아래에 적었다: OPS-013이 같은 registry를 고치는 중이라 이 PR에서 고치면 merge가 부딪힌다. ADR-036 결정 5는 merge 전 등록을 요구하므로 총괄 agent가 한다.

### backlog로 가는 것 (ADR-036 결정 5: 이 PR의 merge 전에 registry에 등록)

| 출처(판정·심각도 그대로) | 무엇 | 제안하는 분류 |
|---|---|---|
| Codex L1 Low·Backlog, Claude N7 Low(뒷부분) | identity가 없는 OS(`inode_other.go`, `dirfd_other.go`)를 흉내 낸 test가 없다. `TestWhatArrivesWholeWaitsTheQuietTime`은 그 길에서 실패하고 하위 closure가 바깥 test에 `Fatal`을 부른다. 그 OS에서 staging 파일의 identity가 맞지 않아 새 파일이 놓이지 않는다 | P2(Windows native, BL-035와 함께), `approval_required: no` |
| Codex L3 Low·Backlog, Claude N7 Low(앞부분) | `dirfd_unix.go`가 `unix.Linkat`이 없는 unix(solaris, illumos, aix)에도 build된다. `lock_unix.go`도 그 target에서 이미 build되지 않는다 | P2 OS adapter, `no` |
| Claude N8 Low | 조상을 찾는 fetch(`parentOf`)가 적용된 revision과 head 사이 revision마다 pack 하나를 받는다(답을 받지 못한 제안이 있을 때만). 오래 떨어져 있던 뒤에는 인증서마다 10초 40번 한도에 닿을 수 있다 | P2 성능, `no` |

## 리뷰 1차의 수정 (PR #50, `1f49f26` 뒤의 commit)

리뷰 1차(`1f49f26`): Codex CLI FAIL — high 7, medium 4, low 2. 새 문맥 Claude FAIL — medium 3, low 5. 1f49f26의 CI는 다섯 job 모두 통과했다. 아래는 결함마다 무엇이 닫는지다(판정과 심각도는 reviewer의 것 그대로이고, 닫혔는지는 다음 회차의 reviewer가 정한다).

**의존성.** `golang.org/x/sys` v0.51.0을 간접에서 직접 의존성으로 옮겼다([소유자 결정 27](../../audits/2026-12-24_OWNER_DECISION_27.md) 질문 1). `go.mod`의 한 줄만 바뀌고 `go.sum`은 바뀌지 않았다(`GOFLAGS=-mod=mod go mod tidy` 뒤 `git diff --stat go.sum`이 비었다). 다른 의존성은 없다.

| 결함 | 닫는 것 | test |
|---|---|---|
| Codex H1 (복구가 staging에 잡힌 저장을 지운다) | 치울 때 Worker가 쓴 것이나 그 적용이 아는 내용만 지우고 나머지는 `.aeos-kept`로(ADR-037 A 5), 되돌리기는 증거로(A 6) | `TestASaveTakenOutOfItsPlaceIsPutBack`(바꾸는·지우는 파일 × 오류·process 죽음) |
| Codex H2 (마지막 놓기와 되돌려 놓기의 틈) | 원자적 맞바꾸기, 되돌릴 때는 그 자리가 아직 Worker의 파일이고 내용 그대로일 때만(A 1) | `TestTheExchangeKeepsWhatLandsAroundIt`, `TestTheExchangeIsUsedWhereTheSystemHasIt` |
| Codex H3 (지움과 되돌리기가 사용자의 지움·파일을 바꾼다) | 이미 없는 파일은 사용자의 지움이고 되살리지 않는다, 빈 directory는 directory만 지우는 호출로(A 4) | `TestAnUndoingKeepsWhatSomebodyElseRemovedOrPut` |
| Codex H4 (상위 directory가 symlink로 바뀜) | 경로의 directory를 `O_NOFOLLOW`로 한 단계씩 연 handle(A 7) | `TestAParentSwappedForALinkLeadsNowhere`(다른 directory에 같은 내용의 파일이 있어도) |
| Codex H5 (staging의 파일이 바뀐 것을 사용자의 저장으로 본다) | 맞바꾼 뒤 같은 handle로 다시 확인, 다르면 되돌리고 `apply.failed`(A 2). (그 뒤 바뀜: 맞바꾸기 바로 전에 identity와 내용을 확인하고, 맞바꾼 뒤의 불일치는 소유자 결정 28의 충돌이다) | `TestAStagedFileChangedBeforeItIsPlacedIsNotLeftInPlace`(놓기 직전, 맞바꾸기 직전) |
| Codex H6 (답을 잃은 제안 위의 다른 PC의 변경이 되돌림을 지운다) | 제안이 head이거나 그 조상일 때만 기준, head가 제안 위에서 같은 경로를 바꾸었으면 충돌(B) | `TestASaveOnAPublicationsWayMeetsAnotherPCsChangeOfIt`(위에 revision 하나·둘) |
| Codex H7 (거절된 제안이 다른 PC의 지움을 되살린다) | 거절·낡은 parent의 제안은 그 자리에서 지우고, 조상이 아닌 제안은 기준이 아니다(B). (그 뒤 바뀜: 낡은 parent와 권한 거절은 제안을 끝내지 않는다, ADR-037 결정 B 3) | `TestARefusedProposalIsNoBaseline`(파일 일부 거절, 전체 거절, head가 움직임, 도착하지 않음) |
| Codex M1 (불완전한 glance가 hard link를 이동으로 본다) | glance가 그 경로나 옛 경로를 모르면 온전히 들어온 것이 아니다(C 2) | `TestAnUnknownPathIsNoEvidenceOfAMove`(지금 모름), `TestAPathNotKnownBeforeIsNoEvidenceOfAMove`(앞에서 모름) |
| Codex M2 (기다리던 파일이 묶음 규칙을 지나친다) | 혼자 가는 판단을 경로마다(C 6). s13이 갈린 까닭(다른 look에서 찾은 것은 "함께 찾은" 창 밖)을 ADR에 적고 창은 넓히지 않았다 | `TestAChangeFoundEarlierDoesNotTakeTheRestWithIt` |
| Codex M3, Claude M1·M2 (30초를 넘는 조합, 다시 저장한 기다리는 파일) | 주기 8초 → 4초, 다시 저장한 기다리는 경로를 곧 보는 look(`foundAt`), 표를 다시 셈(익기 +14/+16): 모든 줄 ≤ 28초, 가장 느린 줄 27.6초. ADR-034 결정 7의 "약속이 바뀐다"는 거두었다 | `TestTheProductsPace`(Run의 시각 함수로), `TestRunLooksAtASaveOfAWaitingFileSoon` |
| Codex M4 (시계가 적용 완료 전에 멈춘다) | 두 PC test의 시계는 받는 PC가 그 내용을 가진 revision을 적용했다고 보고하고(ledger와 보고) 파일이 그 내용일 때 멈춘다. jitter는 두 PC 다 가장 나쁜 값 | `TestTheProductsPaceAcrossTwoPCs` |
| Claude M3, Codex L2, Claude L5 (기록) | RECOVERY 83·94행(과 66·89–91행의 주기 값), P1_GATE_SMOKE 23·161행, ADR-015 73·74행과 한계 7·8, ADR-016 10행과 결정 4·답을 잃은 제안·한계 19, `DefaultInterval` 주석, 이 README 126행, task 기록 | — |
| Claude L1 (staging이 없으면 지움을 했다고 보고한다) | 그 자리에 파일이 있으면 오류(A 4) | `TestARemovalWithoutTheStagingDirectory`(지움만 있는 revision) |
| Claude L2 (`whole`이 지워지지 않는다) | 게시한 경로의 `whole`을 지운다 | (mutation 없음: 아래) |
| Claude L3 (`foundAt`이 빠져도 실패하는 test가 없다) | test를 더했다 | `TestRunLooksAtASaveOfAWaitingFileSoon` |
| Claude L4 (A의 적지 않은 한계) | 죽은 뒤의 복구는 H1로 닫혔다. 잡아 두기와 놓기 사이의 지움은 맞바꾸기로 닫혔다(맞바꾸기가 없는 환경은 수용된 한계 2). Linux의 `protected_hardlinks`는 맞바꾸기 길이 link를 쓰지 않아 상관없다(맞바꾸기가 없는 file system에서만 전과 같다) | — |
| Codex L1 (identity가 없는 OS에서 test가 2초를 기대한다) | backlog(reviewer의 분류 그대로). Windows native가 P2의 대상이 되었으므로(소유자 지시 29) 그 작업에서 다룬다 | — |

**바꾼 기존 test**: `TestWhatWasHeldIsNotLeftBehind`(맞바꾸기 있음·없음, 두 번 저장하면 앞의 저장은 `.aeos-kept`), `TestWhereNoLinkCanBeMade`(fault의 `rename` 단계로 맞바꾸기 없음을 흉내 내고 그 경고도 본다), "it is cut off"(`own_test.go`: staging은 남을 수 있다), 기록 실패의 두 test(`apply_test.go`, `memory_test.go`: staging도 지워 되돌리기가 증거 없이 하는 길을 본다), `TestEveryFailureOfAnApplicationIsHeldByOneMemory`(다시 하는 바닥 3.2초 전까지의 look만), 두 PC test(위). 단언을 약하게 한 것은 없다.

**Mutation** (`mut.py`: 하나씩 넣고 그 test를 돌리고 되돌림. 이 PC, `go test -count=1`):

| mutation | 결과 |
|---|---|
| A1 맞바꾸기 없음(모두 잡아 두는 길) | 잡힘: `TestTheExchangeIsUsedWhereTheSystemHasIt`, `TestTheExchangeKeepsWhatLandsAroundIt` |
| A2 맞바꾼 뒤 놓은 내용을 확인하지 않음 | 잡힘: `TestAStagedFileChangedBeforeItIsPlacedIsNotLeftInPlace` |
| A3 되돌려 맞바꿀 때 그 자리가 Worker의 파일인지 보지 않음 | **잡히지 않음**: 맞바꾼 뒤 나온 것이 Worker의 파일이 아니면 한 번 더 맞바꾸는 다음 확인이 같은 결과를 낸다. 앞의 확인은 맞바꾸기 한 번을 덜 하는 것이다 |
| A4 치울 때 모르는 내용도 지움 | 잡힘: `TestTheExchangeKeepsWhatLandsAroundIt` |
| A5 이미 없는 파일을 Worker가 지운 것으로 셈 | 잡힘: `TestAnUndoingKeepsWhatSomebodyElseRemovedOrPut` |
| A6 빈 directory를 파일도 지우는 호출로 | 잡힘: 같은 test의 "a file where the directory was" |
| A7 directory를 link를 따라 엶 | 잡힘: `TestAParentSwappedForALinkLeadsNowhere` |
| A8 staging이 없을 때 사용자의 지움으로 봄 | 잡힘: `TestARemovalWithoutTheStagingDirectory` |
| B1 어느 제안이든 기준 | 잡힘: `TestARefusedProposalIsNoBaseline`("it never arrived") |
| B2 거절된 제안을 남김 | **잡히지 않음**: 거절된 제안은 head의 조상이 될 수 없어 B1의 확인이 같은 결과를 낸다. 지우는 것은 ledger가 거절된 제안을 들고 있지 않게 하는 것이다 |
| B3 보낸 내용을 merge의 바탕으로 | 잡힘: `TestASaveOnAPublicationsWayMeetsAnotherPCsChangeOfIt` |
| C1 앞의 glance가 모르는 경로를 옮겨 온 증거로 | 잡힘: `TestAPathNotKnownBeforeIsNoEvidenceOfAMove` |
| C1b 지금의 glance가 모르는 옛 경로를 증거로 | 잡힘: `TestAnUnknownPathIsNoEvidenceOfAMove` |
| C2 먼저 찾은 변경이 나머지를 끌고 감 | 잡힘: `TestAChangeFoundEarlierDoesNotTakeTheRestWithIt` |
| C3 `foundAt`의 look 없음 | 잡힘: `TestRunLooksAtASaveOfAWaitingFileSoon` |
| C4 주기가 poll보다 길지 않아도 poll | **잡히지 않음**: 동작의 정확성이 아니라 `List` 호출 수의 문제다(주기의 look이 같은 빈도로 묻는다). 이 test들은 호출 수를 세지 않는다 |

Claude L2(게시한 경로의 `whole`을 지움)는 mutation을 돌리지 않았다: `whole`이 남아도 그 경로의 다음 변경은 glance가 다시 판단하므로(결정 C 5) 그 값을 보는 test를 만들지 않았다.

**1f49f26에서 실패하는가.** 새 test는 새 code의 이름(`asideDir`, fault 단계 `swap`·`rename`, `chanceOf`)을 써서 1f49f26에서는 build되지 않는다. 그래서 고친 것을 하나씩 되돌린 위 mutation이 그 증거다(A3, B2, C4는 위의 까닭으로 잡히지 않는다). B의 H6 test는 B의 다른 고침(조상 확인)을 넣은 code에서도 먼저 실패했고(충돌 없이 1 게시), 보낸 내용을 merge의 바탕으로 쓰지 않게 한 뒤 통과했다.

**Linux의 맞바꾸기.** CI의 Linux job은 package test를 돌리고, `TestTheExchangeIsUsedWhereTheSystemHasIt`가 Linux에서 `renameat2(RENAME_EXCHANGE)` 길을 쓰고 경고가 없는지 본다. Linux kernel의 원본으로 보면 ext4, tmpfs(shmem), overlayfs(`ovl_rename`)가 `RENAME_EXCHANGE`와 `RENAME_NOREPLACE`를 둘 다 받는다(어느 version부터인지는 확인하지 않았다). 받지 않는 file system이면 경고와 함께 잡아 두는 길로 가고, 그때 이 test가 실패해 알린다. GitHub의 hosted runner에서 test의 임시 directory(`t.TempDir`, `/tmp`)는 runner의 root file system(ext4)이다. 이것은 읽은 것이고 이 PC에서 Linux로 돌려 보지는 않았다: CI의 결과가 증거다.

**주기를 줄인 대가** (이 PC, in-process: fake Control Plane, 쉬는 Worker 하나, 120초; `zz_cost_scratch_test.go`, commit하지 않은 scratch test):

| directory | 받는 길 | 주기 | CPU(120초 중) | look | 읽은 양 | `List` / 10초 |
|---|---|---|---|---|---|---|
| 파일 240개, 0.6 MB | 알림 기다림 | 8초 | 0.93초 (0.78%) | 15 | 75 KB/s | 1.25 |
| 파일 240개, 0.6 MB | 알림 기다림 | 4초 | 1.60초 (1.33%) | 30 | 149 KB/s | 2.50 |
| 파일 1140개, 2.9 MB | 알림 기다림 | 8초 | 3.04초 (2.54%) | 15 | 358 KB/s | 1.25 |
| 파일 1140개, 2.9 MB | 알림 기다림 | 4초 | 5.29초 (4.40%) | 31 | 740 KB/s | 2.58 |
| 파일 240개, 0.6 MB | AwaitConfig 없음 | 8초 | 1.27초 (1.06%) | 15 | 75 KB/s | 2.92 |
| 파일 240개, 0.6 MB | AwaitConfig 없음 | 4초 | 1.67초 (1.39%) | 29 | 144 KB/s | 2.42 |

CPU는 process 전체(test의 fake Control Plane과 장치 포함)의 것이고, 읽은 양은 look마다 directory 전체를 읽는다고 보고 센 것이다(look 수 × 크기). 주기를 반으로 하면 look과 읽기는 두 배, CPU는 1.4–1.7배다.

**사전 측정(gate 증거 아님).** 두 Mac에서 `5ec6230`(주기 8초)으로 잰 것: 30초 초과 0(최대 21.15초), 정상 온라인 80건 3.18–19.49초, p5(5초 쉼) 반쪽 게시 0/4, 옛 Control Plane(AwaitConfig 없음) 13.6–18.2초, s13(다섯 파일 함께 저장)이 B>A 세 번 가운데 두 번 revision 둘로 갔다(파일 하나, 약 4초 뒤 넷: ADR-037 결정 C 6). P1-003E의 466건(기준)과 섞지 않는다. 4초 주기와 맞바꾸기로는 다시 재지 않았다.

## 실행한 명령과 결과: 리뷰 1차의 수정 (code는 commit `b534fda`, 문서는 그 뒤 commit)

| 명령 | 결과 |
|---|---|
| `gofmt -l internal cmd` | 출력 없음 |
| `mise exec -- make check` | exit 0 |
| `GOOS={darwin,linux,windows,freebsd} mise exec -- go vet ./internal/worker/... ./cmd/worker/...` | 넷 모두 ok |
| `mise exec -- go test -race -count=20 -timeout 120m -run '<새 test와 바꾼 test 스물하나>' ./internal/worker/configsync/` | ok (792.0 s) |
| `mise exec -- go test -race -count=3 -p 1 -timeout 120m ./internal/worker/configsync/` (첫 번째) | **FAIL** 한 번: `TestAPublicationOnAMovedHeadIsTriedAgainSoon`의 "at the product's pace" 하위 test가 "the look of the last attempt did not happen within 20s"(1305.9 s). 이번 회차에 바꾸지 않은 test다. 그 하위 test만 `-race -count=6`으로 돌리면 여섯 번 모두 통과했다(시도 아홉 번에 3.27–3.39 s, 한 번 약 8 s) |
| 같은 명령 (두 번째, 같은 code) | ok (1287.6 s) |
| `mise exec -- go test -race -count=1 -p 1 -timeout 90m ./internal/worker/... ./cmd/worker/... ./api/...` | 모두 ok (worker 170.1 s, configsync 424.3 s) |
| `mise exec -- go test -count=1 -v -run TestRunPassesASavedFileOnWithoutTheInterval ./internal/worker/` (e2e, 실제 gateway) | ok: 바뀐 파일 14.35/14.39 s, 새 파일 14.31/14.36 s, 지움 4.44/4.38 s (gRPC/WSS) |
| `mise exec -- go test -count=1 -race -run TestTheProductsPaceAcrossTwoPCs -v ./internal/worker/configsync/` | ok: 알림을 잃음 14.99 s(한도 22.8), AwaitConfig 없음 15.00 s(22.8), 다른 파일을 내내 저장 + 알림을 잃음 19.69 s(24.8), glance가 한도에서 멈춤 + 알림을 잃음 19.71 s(25.6), 그것에 익기 직전부터 다른 파일 저장 24.55 s(27.6) |
| `python3 mut.py` (위 mutation 표) | 열여섯 가운데 열셋 잡힘, 셋(A3, B2, C4)은 위의 까닭 |
| `mise exec -- go mod verify` | all modules verified |
| `git diff --stat 1f49f26 -- go.mod go.sum` | go.mod 한 줄 옮김(`golang.org/x/sys v0.51.0`이 직접 require로), go.sum 변경 없음 |
| `python3 scripts/validate_bundle.py` | PASS |
| `mise exec -- make docs-check` | OK (66 tests) |
| `git diff --check` | 출력 없음 |

돌리지 않은 것: `make test-integration`(Docker), Linux에서의 package test(CI가 돈다), Windows·FreeBSD에서의 실행(vet만), 두 Mac에서 4초 주기와 맞바꾸기로 다시 재기.

## 답을 받지 못한 제안과 한 test의 시간 초과 (`de2816a` 뒤의 commit)

**닫은 유실 경로 (B).** `de2816a`까지는 `Proposed`가 마지막 제안 하나였다. 이런 순서에서 사용자의 저장이 덮어쓰였다. (1) 제안 P1을 보냈으나 답이 오기 전에 요청이 끊긴다. (2) 다음 look에서 head는 아직 앞의 revision이다. (3) Worker가 다시 보내고(P2), `Proposed`가 P2로 바뀐다. (4) Control Plane이 P1을 늦게 받아 head가 된다. (5) P2는 parent mismatch다. 그 사이 사용자가 파일을 되돌린다. (6) Worker가 head(P1)를 적용할 때 P1은 기준이 아니어서, 되돌린 파일을 "바뀌지 않은 파일"로 보고 P1의 내용으로 덮어썼다. 이제 답을 받지 못한 제안은 모두 장부에 남고, 증거로만 끝난다(ADR-037 결정 B "답을 받지 못한 제안은 모두 남긴다"). 끝나는 경우는 셋이다. head이거나 head의 조상이면 그 제안이 기준이다. revision을 하나 적용하면 나머지는 더는 게시될 수 없다. Control Plane이 규칙으로 거절하면 그 제안이 끝난다. 시간 초과와 parent mismatch는 끝이 아니다.

**기댄 Control Plane의 성질** (code를 읽은 것). parent가 head가 아닌 commit은 게시되지 않는다. `internal/configrepo/service.go` 382행(scope의 advisory lock), 400–402행(`in.ExpectedParent != rev.ParentID`), 412–414행(commit의 parent가 head의 commit이 아님), 461행(같은 seq의 두 번째 행이 unique 위반이 되어 parent mismatch). `internal/configrepo/worker.go` 213행과 `store.go` 901행이 같은 확인을 하고, gateway `internal/gateway/config.go` 470–472행이 그것을 `ParentMismatch`로 답한다. rollback도 head 위의 새 revision이다(`service.go` 528행 이하, 588행). 그래서 한 revision 위의 제안은 많아야 하나가 게시되고, head가 움직인 뒤에는 그 revision 위의 어느 제안도 게시되지 않는다. 이미 head가 된 commit을 다시 보내도 parent mismatch이므로, "같은 commit을 다시 보낸다"(설계 (b))만으로는 그 답과 다른 PC의 게시를 가를 수 없다. 그래서 목록(설계 (a))으로 하고, 같은 변경은 같은 commit으로 만들어(제안의 시각을 다시 씀) 목록이 불어나지 않게 했다. 한도는 마지막 것 밖에 8개다. 차면 버리지 않고 새 변경을 보내지 않으며 log에 한 번 적는다. 장부는 보내기 전에 쓴다. 보낸 뒤 장부를 쓰기 전에 죽는 일은 없다(쓰기가 먼저다). 장부를 쓴 뒤 보내기 전에 죽으면, 보내지 않은 제안이 남았다가 다음에 revision을 적용할 때 끝난다. 이 기록 전의 `state.json`(main과 `1f49f26`이 쓴 것)은 `unanswered` 없이 읽히고, `proposed`가 있으면 그 하나가 남은 제안이다(`TestALedgerOfOneProposalLoads`).

**test** (`internal/worker/configsync/unanswered_test.go`. 가짜 Control Plane의 `delay`가 보낸 것을 게시하지 않고 오류로 답하며, test가 그것을 나중에 게시한다):

| test | 보는 것 |
|---|---|
| `TestASendingThatLandsLateIsWhatCameBefore` | 위 (1)–(6) 그대로, 되돌림은 P1이 게시되는 순간에 한다. 되돌린 내용이 남고 이 PC의 변경으로 게시된다. 경우는 셋이다: 같은 변경을 다시 보냄(같은 commit), 더한 변경을 다시 보냄, 둘 사이에 Worker를 다시 시작 |
| `TestTheSecondSendingLandsAndTheFirstNever` | 거울: P1은 끝내 오지 않고 P2가 게시되고 답을 잃는다. 다시 시작한 뒤 되돌림이 남고 P2의 다른 변경도 그대로다 |
| `TestTheSameChangesSentAgainAreOneProposal` | Control Plane에 닿지 못하는 동안 같은 변경을 열 번 넘게 보내도 같은 bundle이고 제안은 하나다 |
| `TestUnansweredProposalsAreBounded` | 서로 다른 변경이 아홉 번 답을 받지 못하면 열 번째부터는 보내지 않고, 아홉이 모두 남으며, log에 한 번 적는다. revision을 적용하면 풀린다 |
| `TestALedgerOfOneProposalLoads` | 전의 형식(`proposed`만, `at` 없음)과 제안이 없는 장부가 읽히고, 다시 쓸 때 `unanswered`를 더하지 않는다 |

**Mutation** (`mut.py`, 이 PC, `go test -count=1`):

| mutation | 결과 |
|---|---|
| U1 앞의 답을 받지 못한 제안을 남기지 않음(전의 동작) | 잡힘: `TestASendingThatLandsLateIsWhatCameBefore`, `TestTheSecondSendingLandsAndTheFirstNever`, `TestUnansweredProposalsAreBounded` |
| U2 parent mismatch가 보낸 제안을 지움(전의 동작) | 잡힘: `TestASendingThatLandsLateIsWhatCameBefore` |
| U3 head의 줄에서 마지막 제안만 찾음 | 잡힘: `TestASendingThatLandsLateIsWhatCameBefore` |
| U4 같은 변경을 다시 보내면 새 commit | 잡힘: `TestTheSameChangesSentAgainAreOneProposal`(이 test를 더하기 전에는 잡히지 않았다) |
| U5 한도에서 가장 오래된 것을 버리고 보냄 | 잡힘: `TestUnansweredProposalsAreBounded` |
| T1 moved head 뒤에 곧 다시 하지 않음(아래 test의 단언이 그대로인지) | 잡힘: `TestAPublicationOnAMovedHeadIsTriedAgainSoon` |

U1과 U2를 함께 넣은 것이 `de2816a`의 동작이다. 새 test는 새 이름(`delay`, `proposals`)을 써서 `de2816a`에서는 build되지 않으므로, 이 mutation이 고치기 전에 실패한다는 증거다.

**`TestAPublicationOnAMovedHeadIsTriedAgainSoon`의 시간 초과 ("at the product's pace").** 그 test가 시간이 다 되었을 때 본 것(look마다 시작·끝, 몇째 look이 게시했는지, log)을 출력하게 했다. 그 뒤 package 전체 `-race`를 `-count=3`으로 다섯 번, 모두 열다섯 번 돌렸을 때는 재현되지 않았다. 이 다섯 번의 출력은 실패 줄만 남겼고 "ok" 줄은 남기지 않았다. 다섯 번 모두 package 한 번에 약 7분이 걸렸다(build 실패라면 몇 초다). 그다음 package 전체 `-race -count=5`에서 한 번 재현되었다. a.md를 쓴 때부터: look 3–10이 시도 여덟 번을 했다. 각 look은 앞의 look이 끝난 뒤 17–41 ms 안에 시작했다(순서와 "곧"은 맞다). 그러나 look 하나가 1.0–2.6초 걸려(혼자 돌 때는 약 0.37초) 아홉째 시도 전에 20초가 지났다. **원인은 test의 시간 예산이다. 제품의 순서 문제가 아니다.** look이 걸리는 시간은 그 PC의 부하이고, 일정이 아니다. 그래서 test의 기다림이 시작에서 20초가 아니라 **마지막으로 look이 끝난 때부터** 20초가 되게 했다. 단언(시도마다 다음 look, 앞의 look이 끝나고 quiet/4 안에 시작, 마지막 게시의 내용)은 그대로다. T1(곧 다시 하지 않음)은 여전히 잡힌다.

### 실행한 명령과 결과 (이 절의 code)

| 명령 | 결과 |
|---|---|
| `gofmt -l internal cmd` | 출력 없음 |
| `mise exec -- make check` | exit 0 |
| `GOOS={darwin,linux,windows,freebsd} mise exec -- go vet ./internal/worker/... ./cmd/worker/...` | 넷 모두 ok |
| `mise exec -- go test -race -count=20 -timeout 120m -run '<새 test 다섯, B의 test 셋, TestAPublicationOnAMovedHeadIsTriedAgainSoon>' ./internal/worker/configsync/` | ok (278.6 s). 기다림을 고치기 전이다 |
| `mise exec -- go test -race -count=1 -p 1 -timeout 90m ./internal/worker/... ./cmd/worker/... ./api/...` | 모두 ok (worker 177.3 s, configsync 400.3 s). 기다림을 고치기 전이다 |
| `mise exec -- go test -race -count=5 -p 1 -timeout 180m ./internal/worker/configsync/` (기다림을 고치기 전) | **FAIL** 한 번: 위 시간 초과(2140.5 s) |
| `mise exec -- go test -race -count=3 -run TestAPublicationOnAMovedHeadIsTriedAgainSoon -v ./internal/worker/configsync/` (고친 뒤) | ok: 시도 아홉 번에 3.31–3.35 s |
| `mise exec -- go test -race -count=5 -p 1 -timeout 180m ./internal/worker/configsync/` (고친 뒤) | ok (2119.3 s) |
| `mise exec -- go test -count=1 -v -run TestRunPassesASavedFileOnWithoutTheInterval ./internal/worker/` (e2e) | ok: 바뀐 파일 14.4/14.4 s, 새 파일 14.35/14.35 s, 지움 4.36/4.37 s (gRPC/WSS) |
| `python3 mut.py` (모든 mutation) | 스물둘 가운데 열아홉 잡힘. 셋(A3, B2, C4)은 앞 회차의 까닭 그대로다. B1과 B3은 바뀐 code에 맞게 다시 적었다: B1은 head의 줄에 없는 마지막 제안을 기준으로 삼고, B3은 그 제안을 merge의 바탕으로 쓴다. 둘 다 잡힘 |
| `mise exec -- go mod verify` | all modules verified. `git diff --stat de2816a -- go.mod go.sum`: 변경 없음 |
| `python3 scripts/validate_bundle.py` | PASS |
| `mise exec -- make docs-check` | OK (66 tests) |
| `git diff --check` | 출력 없음 |

## 고치기 전에 실패한 것 (재현)

- A: `TestASaveWhileAFileIsPutInPlaceIsKept`를 먼저 쓰고, `apply.go`에 test가 그 순간에 쓸 수 있는 단계(`fault`의 `place`)만 더한 code(동작은 main과 같다)에서 돌렸다: **14경우 모두 실패**(두 scope × 일곱 순간: 다시 본 뒤 제자리 쓰기 → `a2`로 덮어쓰임, rename 저장 → 덮어쓰임, 새 파일 자리에 만든 것 → 덮어쓰임, 지울 파일에 쓴 것 → 지워짐, 놓은 뒤의 제자리 쓰기·rename 저장 → 되돌릴 때 `a1`로 치워짐, 되돌리는 사이의 쓰기 → `a1`로 덮어쓰임). 고친 뒤 14경우 통과.
- B: `TestASaveWhileAPublicationIsOnItsWayIsKept`를 main의 code에서 돌렸다: **6경우 모두 실패**(답이 옴·답을 잃음·답을 잃고 다시 시작 × 되돌린 변경 → `v1`로 덮어쓰임, 다시 만든 지움 → 지워짐). 고친 뒤 통과.
- 틈은 test가 정한 순간에 쓴다(`fault` 단계 `place`·`held`·`readback`, plane의 `onPublish`): sleep으로 맞추지 않는다.

## 바뀐 기존 test

- `TestAFileThatIsNotWhatWasSentIsTakenBack`의 경우 "the file was changed right after it was put in place"를 뺐다: 그 경우는 놓은 뒤의 저장을 되돌릴 때 치우는 것(ADR-016 한계 19의 잃음)을 기대했다. 이제 그 저장은 남고, 그것은 `TestASaveWhileAFileIsPutInPlaceIsKept`의 두 경우가 본다. 남은 경우(staging의 파일이 바뀜 → `apply.failed`, 이전 revision 그대로)는 그대로다.
- 그 밖의 기존 test는 고치지 않았고 모두 통과한다.

## Mutation (고친 code를 일부러 되돌려 test가 잡는지)

| mutation | 실패한 test |
|---|---|
| `placeOver`가 잡아 둔 것을 다시 보지 않는다 | A의 제자리 쓰기·rename 저장·되돌리는 사이(6), descriptor test |
| `placeNew`가 link 대신 rename | A의 새 파일 자리(2) |
| `takeAway`가 되돌려 놓지 않는다 | A의 지울 파일(2) |
| 다시 읽기가 다른 내용을 Worker의 것으로 삼는다(전의 동작) | A의 놓은 뒤(4) |
| 되돌리기가 그냥 rename으로 놓는다 | A의 되돌리는 사이(2) |
| `sentFrom`이 앞의 revision을 기준으로 둔다(전의 동작) | B 6경우 |
| `sentFrom`이 보낸 지움을 기준에 넣지 않는다 | B의 다시 만든 지움(3) |

## A의 뒤따른 수정 (link 오류의 구분, 잡아 둔 link의 정리)

orchestrator가 `832e1d4`를 읽고 낸 두 점이다.

1. 전에는 not-exist·exist가 아닌 모든 link 오류를 "link를 만들 수 없는 file system"으로 보아 아무것도 잡지 않고 조용히 놓았다. 이제 그렇게 보는 것은 지원하지 않음(`errors.ErrUnsupported`), device를 건넘(`EXDEV`), Worker 자기 파일로 다시 해 보아도 거절인 거절뿐이다. 그 밖(그 파일에만 거절, link 수 한도, disk 오류)은 그 적용을 `apply.failed`로 멈춘다. 보호 없이 놓을 때는 scope마다 한 번 경고한다(ADR-037 결정 A 7).
2. 되돌려 놓은 뒤와, 두 번 저장되어 앞의 저장을 놓아 줄 때, 잡아 둔 link를 바로 지운다(그때의 ADR-037 결정 A 8, 한계 3: 리뷰 1차 뒤 맞바꾸기와 `.aeos-kept`로 바뀌었다). code로 확인한 것: 전에도 그 적용이 멈추면 되돌리기가 `.aeos-tmp`를 통째로 지웠으므로 둘째 이름이 남는 것은 그 적용이 끝날 때까지였다(다음 staging까지는 아니다).

test: `TestWhereNoLinkCanBeMade`(네 경우, `fault`의 새 단계 `link`로 오류를 넣는다), `TestWhatWasHeldIsNotLeftBehind`(두 경우). mutation 다섯이 모두 잡혔다:

| mutation | 실패한 test |
|---|---|
| 모든 link 오류를 file system의 것으로 본다(`832e1d4`의 동작) | 그 파일에만 거절, 다른 오류 |
| 거절을 자기 파일로 다시 해 보지 않는다 | 자기 파일도 거절 |
| 보호 없이 놓아도 경고하지 않는다 | 지원하지 않음, 자기 파일도 거절 |
| 되돌려 놓은 link를 남긴다 | 지우는 파일의 되돌림 |
| 두 번 저장에서 앞의 저장을 남긴다 | 다시 저장된 바꾸는 파일 |

## C: 12초 안정화 (ADR-037 결정 C)

**이 규칙이 실제로 주는 것.** 대부분의 편집기는 숨김 이름의 임시 파일을 쓰고 몇 ms 안에 rename한다: glance는 그 임시 파일을 보지 못하므로 그 저장도 12초 쪽이다. 그래서 제자리 쓰기만이 아니라 **거의 모든 저장이** AwaitConfig가 있는 길에서 약 5초에서 약 14–15초가 된다. 2초가 남는 것은 지움, 따르던 파일의 이름 바꾸기·이동, glance가 다른 경로에서 먼저 본 파일뿐이다. 12초 대기만으로 모든 미완성 게시가 막히는 것은 아니다(그때의 ADR-037 한계 6–11, 지금의 한계 3–9).

**고치기 전에 실패한 것.** 새 test를 C 전의 code(`ca189ca`의 `run.go`·`sync.go`·`inode_*.go`·`helpers_test.go`, 그 code에 없는 필드를 쓰는 경우만 뺀 test)에 대어 돌렸다: `TestAFileWrittenInPlaceWithAPauseIsNotPublishedHalfWritten`의 5초·11초 쉼(쓰다 만 절반이 게시되었다), `TestANewFileWaitsTheUnsureTime`, `TestAChangeWaitsForTheRestAsLongAfterItIsRipeAsBefore`, `TestWhatArrivesWholeWaitsTheQuietTime`의 12초 쪽 여섯 경우(제자리, 지우고 다시 만듦, hard link, 복사, 보지 못한 임시 파일, 본 뒤 더 쓴 임시 파일)가 실패했다. 그 뒤 고친 code에서 모두 통과한다.

**기존 test가 잡은 것.** 선택 1(새 경로를 곧 본다)의 첫 구현은 기다리는 경로의 나이를 glance가 버린 뒤 그 경로를 "새 경로"로 보아, 한 파일을 계속 저장할 때 quiet마다 look했다: `TestSavesThatGoOnPutOffTheLook`(ADR-034의 경제)이 실패했다. 지난 look이 찾은 경로(`Syncer.found`)로 가르게 고쳤다.

**C를 고치며 기존 test가 잡은 둘째.** `make check`에서 `internal/worker`의 `TestRunPublishesWhatWasChanged`가 실패했다: 바꾸기·새 파일·지움을 함께 했는데 지움만 2초 뒤에 따로 revision이 되었고(나머지는 12초), 그 test의 기다림(10초)도 넘었다. 함께 찾은 변경이 익기 전에는 혼자 가지 않게 고쳤고(`aloneAt`, 새 test `TestARemovalGoesWithAFileSavedWithIt`; 그 부분을 되돌리면 두 test가 실패한다), `internal/worker` test의 `waitFor` 기다림을 10초에서 30초로 늘렸다(시간을 재는 단언이 아니라 기다림이다: 시간의 한계는 `TestRunPassesASavedFileOnWithoutTheInterval`이 30초로 본다. 늦춘 것을 여기 적는다). Run test `TestRunKeepsTheUnsureTime`은 "rename 저장이 먼저 따로 간다"에서 "함께 저장한 둘이 12초 뒤 한 revision으로 간다"로 바꾸었다(같은 까닭).

**Mutation** (고친 code를 일부러 되돌려 새 test와 관련 기존 test를 돌렸다; 스크립트는 scratchpad, 출력 보관):

| mutation | 잡은 test |
|---|---|
| 모든 변경이 quiet 뒤에 익는다(C 전의 code) | 쉼 5·11초, 새 파일, 재시작, groupWait, Worker가 놓은 파일, Run의 unsure |
| 지움도 12초 | 지움, 이동 |
| 다른 파일이 그 경로에 오면 모두 온전한 것 | 새 파일, 지우고 다시 만듦, 복사, inode 재사용, 본 뒤 더 쓴 임시 파일, Worker가 놓은 파일, groupWait |
| 다른 경로의 크기·시각을 대어 보지 않는다 | inode 재사용, 본 뒤 더 쓴 임시 파일 |
| 다른 경로에 그대로 있는 파일(hard link)도 온전하다 | hard link |
| 두 경로에서 본 파일을 가려내지 않는다 | `TestAFileSeenAtTwoPathsIsAtNone` |
| 제자리 쓰기를 본 glance가 "온전함"을 지우지 않는다 | 온전히 들어온 뒤의 제자리 쓰기 |
| 나이를 둔 변경이 glance가 본 것을 받지 않는다 | look이 먼저 찾은 rename |
| 익은 변경이 처음 찾은 때부터 groupWait만 기다린다(grace 없음) | groupWait |
| 12초에 groupWait를 더한다 | groupWait |
| Run이 제 unsure를 쓰지 않는다 | `TestRunKeepsTheUnsureTime` |
| 다른 파일이 계속 저장될 때 새 경로도 deferMost까지 미룬다 | `TestRunLooksAtANewSaveSoonWhileAnotherFileKeepsBeingSaved` |
| AwaitConfig 없을 때 heads를 묻지 않는다 | `TestRunAsksForTheHeadsAtThePollTimeWithoutAWait` |
| glance가 나이를 버린 기다리는 경로를 새 경로로 본다 | `TestSavesThatGoOnPutOffTheLook` |
| glance가 어느 파일인지 말하지 않는다 | 보고 rename한 저장, 온전한 뒤의 제자리 쓰기, look이 먼저 찾은 rename, Worker가 놓은 파일 |

열다섯이 모두 잡혔다. 그 뒤 더한 `aloneAt`의 mutation(함께 찾은 변경을 기다리지 않는다)은 `TestARemovalGoesWithAFileSavedWithIt`과 `TestRunPublishesWhatWasChanged`가 잡았다. ("기다리는 변경이 있으면 익을 때까지 미룬다"는 그 code가 선택 1로 바뀌어 대상이 없어졌다: 위 "deferMost까지 미룬다"가 그 자리다.)

**지연 한계 표**는 [ADR-037](../../../docs/adr/ADR-037.md) 결정 C에 있다(`TestTheProductsPace`가 상수로 계산한다). (이 문단의 값은 리뷰 1차 앞의 주기 8초의 것이었다: 다른 파일 계속 저장 21초, glance가 놓침 24.6초, AwaitConfig 없음 20.8초, 알림을 잃음 25.6초, 넘는 조합 33.2초·32.4초. 리뷰 1차가 그 표가 익기를 12초로 센 것과 다시 저장한 기다리는 파일을 빠뜨린 것을 찾았고, 주기를 4초로 줄인 뒤의 표는 모든 줄이 28초 이하다(가장 느린 줄 27.6초). 위 "리뷰 1차의 수정"과 ADR-037.)

**제품 상수로 두 PC** (`TestTheProductsPaceAcrossTwoPCs`, 실제 시간, 제자리 저장. 리뷰 1차 앞의 것: 시계가 파일만 보고 멈췄다. 리뷰 1차 뒤의 값은 아래 "실행한 명령"): 알림을 잃음 19.28초(한계 25.6), AwaitConfig 없음 14.41/15.23초(20.8), 다른 파일을 0.3초마다 저장하는 동안 15.23/14.41초(21). (두 하위 test가 함께 돌아 log 줄의 순서로는 어느 값이 어느 쪽인지 가를 수 없다.) e2e `TestRunPassesASavedFileOnWithoutTheInterval`: 바뀐 파일·새 파일 14.3초, 지움 4.3초(gRPC, WSS). 그 test는 제자리로 저장하므로 30초 단언은 그대로 두고 주석의 "약 5초"만 "약 15초, 지움 약 5초"로 고쳤다.

### 다시 잴 때의 예상 (harness를 읽기만 하고 정했다, 재지 않았다)

harness(`bench.py`, `agent.py`)가 쓰는 방식: `write`는 `open(path, "wb")`로 제자리에 쓴다(새 파일이면 처음 보는 경로). `atomic`(s7)은 숨김 이름의 임시 파일을 쓰고 rename한다(glance가 보지 않는다). `rename`(s4, s14)은 따르던 파일의 이름을 바꾼다. `delete`(s3)는 지운다. `partial`(p1, p5)은 절반을 쓰고 쉬었다 나머지를 쓴다(같은 descriptor, 제자리).

| 시나리오 | 쓰는 방식 | 12초/2초 | 예상(AwaitConfig, gRPC·WSS) | 예상(옛 Control Plane) |
|---|---|---|---|---|
| s1_create, s11_create_*wss | 새 파일 | 12초 | 13–17초 | 13–21초 |
| s2_modify, s11_modify_*wss | 제자리 | 12초 | 13–17초 | 13–21초 |
| s3_delete | 지움 | 2초 | 3–7초(지금과 같다) | 3–11초 |
| s4_rename | 이름 바꾸기 | 2초 | 3–7초(지금과 같다) | 3–11초 |
| s5_multi10 | 새 4·제자리 4·지움 2 | 12초 | 13–17초(한 revision) | 13–21초 |
| s6_burst5 | 0.3초 간격 제자리 5번 | 12초 | 마지막 저장부터 13–17초, 중간 내용 게시 없음 | 13–21초 |
| s7_atomic | 숨김 임시 파일 rename | 12초 | 13–17초 | 13–21초 |
| s12_keepsaving, s12_keepsaving_Bwss | 다른 파일을 1초마다 저장하는 동안 한 번 제자리 저장 | 12초 | 그 파일 14–21초, X의 마지막 저장부터 13–17초 | 14–25초 |
| s13_together5 | 0.1초 간격 새 파일 5 | 12초 | 13–17초, 한 revision | 13–21초 |
| s14_case_rename | 다른 파일 저장 뒤 이름의 대소문자 바꾸기 | 다른 파일이 12초 | 13–17초 | 13–21초 |
| p1_partial_1s | 절반, 1초 쉼, 나머지 | 12초 | 끝부터 13–17초, 절반 게시 없음 | 13–21초 |
| p5_partial_5s | 절반, 5초 쉼, 나머지 | 12초 | **합격 조건: 절반이 게시되지 않는다**(전에는 10/10 게시). 지연은 끝부터 13–17초 | 13–21초 |

알림을 잃은 run: 받는 Worker가 AwaitConfig의 답을 받지 못하면 주기(이 문단을 쓴 때 8초 ±20%, 지금 4초 ±20%)로 본다: 그때의 셈으로 12초 쪽 13–26초(지금의 값은 ADR-037의 표). 지금 harness와 제품 stack에는 그 상태를 만드는 스위치가 없다(Worker의 fault 스위치나 답하지 않는 gateway 설정이 필요하다). 그 전에는 `TestTheProductsPaceAcrossTwoPCs`의 "a lost word"가 대신한다. 변경 전의 466건(P1-003E)은 기준으로 그대로 두고 바뀐 구현의 결과와 섞지 않는다.

## 자기 점검 (ADR-035 결정 2, 구현 agent의 것: 독립 리뷰가 아니다)

| 항목 | 본 것과 결과 |
|---|---|
| 수용 기준 | task 기록의 acceptance를 줄마다 대었다: 셋 다 고치기 전에 실패하는 test가 있고, C는 "12초보다 짧은 쉼을 막는다"로 적었다(완전한 방지라고 하지 않는다). 두 Mac 재측정이 남았다 |
| 정상과 예외 처리 | 제자리·새 파일·rename·이동·지움·hard link·복사·재시작·파일을 가를 수 없는 OS(`TestWhatArrivesWholeWaitsTheQuietTime` 외). link 오류의 갈래(`TestWhereNoLinkCanBeMade`). 없다 |
| 경계값 | 11초 쉼은 막고 12초 쉼은 게시된다(ADR-037 한계 3), 정확히 12초째에 익는 것, groupWait grace의 끝(14초), poll의 ±20% 끝(4.8초), 표의 값(`TestTheProductsPace`). 없다 |
| 동시성과 경쟁 상태 | `-race -count=20`(새 test), `-race -count=3`(package). 새 test의 가짜 Control Plane에 있던 data race를 race detector가 잡아 고쳤다(`a7a9f52`, test만). 제품 code의 race는 없었다 |
| 데이터 유실과 중복 처리 | C는 게시를 늦출 뿐 내용을 버리지 않는다. 지움 뒤 늦게 다시 만드는 저장은 중간 상태(파일 없음)가 게시된다: ADR-037 한계 9, `TestARemovalAndALateRecreationGoApart`. 중복 게시는 없다(같은 변경은 한 revision) |
| 실패 뒤의 복구 | AwaitConfig 없는 Control Plane, 알림 누락에서 주기·poll로 따라잡는다(`TestTheProductsPaceAcrossTwoPCs`). 재시작 뒤의 첫 변경은 12초(`TestAfterARestartTheFirstChangeWaitsTheUnsureTime`). 없다 |
| 기존 기능의 회귀 | `make check`, 넓은 `-race`, e2e. 기존 test 셋을 바꾸었다: `TestRunPassesASavedFileOnWithoutTheInterval`의 주석(단언 그대로), `internal/worker`의 `waitFor` 기다림 10초 → 30초(**늦춘 것**: 단언이 아니라 기다림이고 30초 한계는 e2e가 본다), `TestRunKeepsTheUnsureTime`(이번 round에 쓴 test) |
| 빠진 test | `make test-integration`(Docker)을 이 PC에서 돌리지 않았다. 두 Mac 재측정과 알림 누락의 실제 run이 없다(harness와 stack에 스위치가 없다). Windows·FreeBSD는 `go vet`만 했다 |
| 기존 ADR과 계약 | ADR-034 결정 2·7과 한계 2를 바꾼 것을 ADR-034 안에 적었다(결정 7의 "바뀐 약속"은 리뷰 1차 뒤 거두었다: 주기 4초로 약속이 그대로다). ADR-015(73·74행, 한계 7·8)과 ADR-016(10행, 결정 4, 답을 잃은 제안, 한계 19)에도 ADR-037을 가리키는 주를 달았다. 의존성: `golang.org/x/sys`를 간접 → 직접(소유자 결정 27, go.sum 그대로). proto·REST 계약, migration, gate 파일 변경 없다 |

## 실행한 명령과 결과: A를 이어 고친 것과 C (commit `5ec6230`·`a7a9f52`, 문서는 작업 tree)

| 명령 | 결과 |
|---|---|
| `mise exec -- make check` (`5ec6230`) | exit 0 (348 s). 그 앞의 `e3362bd`에서는 `internal/worker`의 `TestRunPublishesWhatWasChanged`가 실패했다: 위 "둘째" |
| `mise exec -- go test -race -count=20 -run '<A를 이어 고친 것과 C의 새 test 열일곱>' ./internal/worker/configsync/` (`a7a9f52`) | ok (631.7 s) |
| `mise exec -- go test -race -count=3 -p 1 -timeout 90m ./internal/worker/configsync/` (`a7a9f52`) | ok (1139.3 s) |
| `mise exec -- go test -race -count=1 -p 1 -timeout 60m ./internal/worker/... ./cmd/worker/... ./api/...` (`a7a9f52`) | 모두 ok (configsync 373.3 s, worker 169.9 s) |
| `GOOS=linux\|windows\|freebsd mise exec -- go vet ./internal/worker/... ./cmd/worker/...` | 셋 다 exit 0 |
| `mise exec -- go test -race -count=1 -v -run TestRunPassesASavedFileOnWithoutTheInterval ./internal/worker/` | PASS (67.3 s): 바뀐 파일 14.51/14.43 s, 새 파일 14.41/14.39 s, 지움 4.36/4.38 s (gRPC/WSS) |

`5ec6230`에서 돌린 첫 race 묶음은 실패했다: 새 test `TestTheProductsPaceAcrossTwoPCs`의 두 PC가 test의 가짜 Control Plane을 서로 다른 lock으로 물어 race detector가 data race를 알렸다(제품 code가 아니라 test의 가짜다. 같은 package의 동시에 돈 test들도 그 때문에 실패로 표시되었다). 두 PC가 한 lock을 쓰게 고친 `a7a9f52`에서 세 race 단계를 다시 돌린 것이 위 결과다. 그 첫 묶음에서도 잰 시간은 모두 표의 한계 안이었다(알림을 잃음 최대 21.97 s/한계 25.6, 그 밖 최대 16.16 s/한계 21).

## 실행한 명령과 결과 (commit `25f5b62`, 문서는 작업 tree)

| 명령 | 결과 |
|---|---|
| `mise exec -- make check` | exit 0 (web, go, docs, compose, contract. `validate_bundle.py` PASS, `test_pr_audit.py` 66 OK, `compose_test.py` 67 OK) |
| `mise exec -- go test -race -count=20 -run 'TestASaveWhileAFileIsPutInPlaceIsKept\|TestAWriteThroughADescriptor\|TestASaveWhileAPublicationIsOnItsWayIsKept' ./internal/worker/configsync/` | ok (100.9 s) |
| `mise exec -- go test -race -count=1 -p 1 -timeout 30m ./internal/worker/... ./cmd/worker/... ./api/...` | 모두 ok (configsync 367.7 s) |
| `mise exec -- go test -race -count=3 -p 1 -timeout 60m ./internal/worker/configsync/` | ok (1152.3 s): 시간에 민감한 기존 test를 포함한 package 전체를 세 번 |
| `GOOS=linux\|windows\|freebsd mise exec -- go vet ./internal/worker/... ./cmd/worker/...` | 셋 다 exit 0 |
| `mise exec -- go test -race -count=1 -v -run TestRunPassesASavedFileOnWithoutTheInterval ./internal/worker/` | PASS (27.1 s) |
| `mise exec -- make docs-check` | exit 0 (기록을 쓴 뒤 작업 tree에서: `validate_bundle.py` PASS, `test_pr_audit.py` 66 OK) |

`make test-integration`(Docker)은 돌리지 않았다: package 밖의 code를 바꾸지 않았다(바뀐 것은 `internal/worker/configsync/`와 문서뿐이다).

## 측정에 미치는 영향 (예상, 재지 않았다)

- A·B는 저장부터 게시까지의 시간을 바꾸지 않는다. 적용할 때 바꾸는 파일마다 hard link 하나와 다시 읽기 하나가 더해진다(파일 크기만큼의 읽기). 놓은 파일의 link 수가 바뀌어 가벼운 확인이 그 파일을 바뀐 것으로 볼 수 있다: 적용 뒤의 전체 확인 한 번(ADR-034 한계 7에 이미 있다).
- B는 시나리오 8(충돌)의 결과를 바꾸지 않는다: 보낸 내용과 다른 revision의 경로는 지금과 같이 판단한다.
- C: 위 "다시 잴 때의 예상".
