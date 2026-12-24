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
