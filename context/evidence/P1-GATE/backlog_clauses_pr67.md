# PR #67이 고친 backlog 항목: 앞의 구절이 간 곳 (2026-12-30)

독립 리뷰 3차의 Codex CLI M10 뒤에 만들었다. BL-055를 닫으며 "없앴으면 같은 명령으로 다시 잰 수"가 BL-322로 옮겨지지 않았다. 항목을 좁히거나 나누거나 닫으며 요구를 잃은 것이 이 PR에서 세 번째여서, 한 줄을 고치는 대신 바뀐 항목을 모두 대어 보았다.

- **대상**: `main` a4ff399와 이 branch의 registry에서 상태, 승인 구분, 수용 기준, 실은 글, `dependencies`, 시작 조건, 줄, 목표 가운데 하나라도 다른 항목 12개. 설명, 위험, note, 읽기만 바뀐 다섯(BL-088, BL-118, BL-123, BL-139, BL-210)은 요구가 바뀌지 않아 표가 없다. 새 항목(BL-322–BL-327)은 앞의 구절이 없다.
- **방법**: 그 자리들의 a4ff399의 글을 문장으로 갈랐다(148구절). 글자 그대로 같은 자리에 있는 것은 도구로 찾았고(68), 나머지 80는 작성 agent가 하나씩 읽어 자리를 적었다. 이 표는 작성자의 주장이다: 독립 리뷰가 아니다.
- **찾은 것**: 잃은 요구 하나(BL-055의 4번: M10이 든 것), 기록이 모자란 것 하나(BL-055의 27번: 이 대조가 찾았다). 둘 다 고쳤다. 그 밖에 갈 곳이 없는 구절은 찾지 못했다.

## 보존 검사가 왜 보지 못했나

`context/evidence/OPS-009/conservation_check.py`는 닫힌 항목을 "verification_evidence에 기댄다"(A)와 "the item is closed now"(C)로 지나간다. 구절이 어디로 갔는지는 열린 항목에서만 좇는다. BL-055는 VERIFIED_DONE이 되면서 그 대상에서 빠졌고, 옮긴 자리를 적는 `moved`는 실은 글(후보의 글)만 덮었지 `acceptance_criteria`의 구절은 덮지 않았다. 검사는 이 PR에서 고치지 않았다: BL-326이 잡는다.

## 항목마다

이 표가 "결정 35 ■ 3"처럼 짧게 가리키는 소유자의 결정은 자리를 찾기 위한 것이다. 조건은 그 결정의 기록의 원문에 있고 모두 붙는다: 결정 34 ■ 1은 19–44행, ■ 2는 54–68행, ■ 3은 72–90행. 결정 35 ■ 3의 가는 72–83행, 나는 87–108행. 결정 37은 17–89행. 지시 41의 2항은 24–30행. 결정 40 ■ 다는 97–122행.

### BL-029

| # | 자리 | main(a4ff399)의 구절 | 지금 |
|---|---|---|---|
| 1 | 수용 기준 | 두 개발 장비 모두에서 셋(alias 정의, 실행 설정, 도는 session)이 모두 없다고 다시 확인해 날짜와 함께 적은 뒤에 닫는다. | BL-029 수용 기준 (1)과 (3). 셋이라는 범위는 소유자 결정 37 ■ 1의 일곱과 ■ 3(설정의 이름이 아니라 실제 모드)이 바꿨다. 두 장비와 날짜는 그대로다 |
| 2 | 수용 기준 | 셋 가운데 하나라도 있거나 확인하지 못했으면 닫지 않는다. | BL-029 수용 기준 (3)의 "보지 못한 것이 있으면 닫지 않는다"와 끝 문장 "실제 우회가 나오면 닫지 않는다". "실행 설정이 있으면"은 결정 37 ■ 3이 실제 모드로 바꿨다 |
| 3 | 수용 기준 | 소유자의 확인이 기록되고 threat model의 열린 위험 1과 T-20의 '미해결'이 닫힌다. | "소유자의 확인"은 결정 37 ■ 4와 ■ 5가 답했다(BL-029의 source_acceptance). 위협 모델의 T-20과 열린 위험 1은 (가)만 닫힌다: 수용 기준 (4) |
| 4 | dependencies | 소유자의 조치(두 장비에서 우회 방식에 딸린 설정을 지우고, 우회 option으로 시작한 session을 끝내고 그 option 없이 다시 시작하는 것)와 그 뒤 두 개발 장비의 재확인 | 설정을 지운다는 부분은 소유자 결정 37 ■ 3이 바꿨다: 설정의 이름이 아니라 실제 모드를 본다(지웠다는 기록은 없다). session을 다시 시작한 것은 했다: 2026-12-28 16:32 KST부터 우회 모드가 아니다(결정 37의 기록). 두 장비의 재확인은 BL-029의 dependencies 둘째에 있다 |
| 5 | 시작 조건 | 소유자가 그 설정을 지우고 그 session들을 끝냈다고 알릴 때 다시 확인한다 | 같다: 지금은 결정 37의 기록이 main에 들어간 뒤의 확인을 기다린다(BL-029의 dependencies) |
| 6 | 줄 `alias` | claude에 권한 우회 option을 붙이는 alias. 2026-12-28 확인: 그 정의가 두 장비 모두에 없다. | 같은 줄. 2026-12-30의 확인을 더했다 |
| 7 | 줄 `alias` | option을 직접 준 session은 남아 있다 | 풀렸다: AEOS의 session은 같은 날 끝났다(결정 37의 기록). 수용 기준 (1)이 다시 본다 |
| 8 | 줄 `실행 설정` | 우회 option에 딸린 실행 설정. 2026-12-28 확인: 두 장비 모두에 있다 | 같은 자리에 그대로 |
| 9 | 줄 `PATH의 node` | Hermes 번들의 v22.22.3으로 풀린다. | BL-325의 줄 "PATH의 node" |
| 10 | 줄 `PATH의 node` | 프로젝트는 mise의 26.15.1을 쓴다 | BL-325의 줄 "PATH의 node" |

### BL-055

상태와 분류: `status` NEEDS_APPROVAL → VERIFIED_DONE, `approval_required` decision → merge, `approval_status` pending → approved, `priority` Medium → None, `target_phase` P2 → None, `related_task` None → OPS-018. 가리기가 main에 들어왔다(PR #66). 닫힌 항목이어서 우선순위와 목표는 비운다(registry 규칙).

| # | 자리 | main(a4ff399)의 구절 | 지금 |
|---|---|---|---|
| 1 | 수용 기준 | 소유자가 정한다: main의 증거 파일에서 home 경로를 가린 commit을 더할지(이력에는 남는다), 원격의 옛 branch를 지울지(지워도 GitHub의 PR ref에는 남는다), 그대로 받아들일지. commit 작성자 e-mail의 local 이름은 받아들인 것으로 기록되어 있다. | 소유자 결정 35 ■ 3의 가가 답했다. 가리기: 끝났다(PR #66). 옛 branch: P1에서는 지우지 않는다, 뒤의 결정은 BL-322 |
| 2 | 수용 기준 | 실은 글의 구절마다 소유자가 그 일을 하기로 정한 때의 기준이다(가리기로 하면 `<home>` 꼴과 빈 grep, 지우기로 하면 남는 범위의 기록): 그대로 받아들이기로 하면 그 답을 근거로 적는 것으로 끝난다. | 가리기의 기준: 끝났다(BL-055의 source_acceptance에 grep의 결과). 지우기의 기준(남는 범위의 기록): BL-322의 수용 기준과 source_acceptance |
| 3 | 수용 기준 | 2026-12-24에 잰 범위(줄 `commit-identity-local-address`: 원격 branch에서 닿는 commit 277개의 주소가 `<local 계정>@<장비 host 이름>.local` 꼴이다)도 소유자가 정한다: 이력을 다시 쓰거나 그 branch를 지워 없앨지(force push와 branch 삭제는 소유자의 승인 없이 하지 않는다. | P1에서는 다시 쓰거나 지우지 않는다(결정 35 ■ 3의 가). 뒤의 결정과 "승인 없이 하지 않는다"는 BL-322의 수용 기준 |
| 4 | 수용 기준 | 지워도 GitHub의 PR ref에는 남는다), 그대로 받아들일지. 답과 그에 따라 한 일(없앴으면 같은 명령으로 다시 잰 수, 받아들였으면 그 답을 근거로 적은 것)이 기록되어 있다. | **여기서 빠져 있었다(Codex CLI M10).** 2026-12-30에 BL-322의 수용 기준에 되돌렸다: 없애면 한 일을 적고 같은 명령으로 다시 재어 앞의 값(commit 277개, 주소 554개) 옆에 적는다. 받아들이면 그 답을 근거로 적는 것도 거기에 있다 |
| 5 | 수용 기준 | 앞의 "받아들인 것으로 기록되어 있다"는 이 범위에서는 소유자의 그 답이 적힌 때에 채워진다. | BL-322: 아직 채워지지 않았다. 소유자의 답은 P1의 한시적인 처리다 |
| 6 | 수용 기준 | 새로 만드는 commit이 그 꼴의 주소를 갖지 않게 하는 것은 결정 없이 하는 일이다: 2026-12-24 뒤에 만든 commit(commit한 날짜로 가른다. | 끝났다: 2026-12-25부터 원격에 닿는 commit 765개에 0개(BL-055의 source_acceptance) |
| 7 | 수용 기준 | 다시 만든 commit도 새로 만든 것이다)에는 그 꼴의 주소가 없다. | 끝났다: 위와 같다 |
| 8 | 수용 기준 | 2026-12-24(독립 리뷰 4차 뒤의 수정): 앞 문장이 재는 것은 원격에 닿는 commit이고(만든 날이 그 뒤이고 원격에 올라간 commit에 그 꼴의 주소가 없다), 한 번도 올리지 않은 작업 중의 commit을 첫 push 전에 저장소의 식별 정보로 다시 만들어 올리는 것은 이 막는 절차이지 아래의 "아직 원격에 없는 이력"의 물음의 범위가 아니다: 그 물음이 묻는 것과 대안 셋은 그대로다. | 끝났다: 같은 수. 올리지 않은 commit은 아래의 27번째 줄 |
| 9 | 수용 기준 | 그 날까지 만들어져 아직 원격에 없는 commit을 올리는 것은 새로 만드는 것이 아니다: 아래의 "아직 원격에 없는 이력"의 물음이 정한다. | 결정 35 ■ 3의 나가 답했다: 21개는 다시 만들어 올리고 나머지는 올리지 않는다 |
| 10 | 수용 기준 | 소유자가 (ㄱ)으로 답한 범위의 commit만, 그 답이 기록된 뒤에, 그 꼴의 주소를 가진 채 원격에 올라갈 수 있다: 이것이 이 기준의 단 하나의 예외이고 소유자의 그 답으로만 생긴다(그 답이 있으면 기준을 어긴 것이 아니다). | 쓰이지 않았다: (ㄱ)으로 답한 범위가 없다 |
| 11 | 수용 기준 | 같은 명령으로 잰 기록에, 2026-12-24 뒤에 원격에 올라간 commit 가운데 그 꼴의 주소를 가진 것은 (ㄱ)으로 답한 범위의 commit뿐이라는 것이 있다((ㄱ)의 답이 없으면 0개다). | 끝났다: 0개다. (ㄱ)의 답이 없으므로 0이어야 한다 |
| 12 | 수용 기준 | 2026-12-24(독립 리뷰 2차 뒤의 수정): 아직 원격에 없는 이력(줄 `unpublished-history-local-address`)은 따로 답한다. | 결정 35 ■ 3의 나가 따로 답했다 |
| 13 | 수용 기준 | 이미 원격에 있는 이력을 그대로 받아들인다는 답은 올리지 않은 이력을 더 올려도 된다는 답이 아니다. | 지켰다: 두 답을 따로 받았다(결정 35 ■ 3의 가와 나) |
| 14 | 수용 기준 | 소유자가 셋 가운데 고른다: (ㄱ) 지금의 commit 그대로 새 이름의 branch로 올린다(그 꼴의 주소가 그만큼 더 공개된다). | 고르지 않았다 |
| 15 | 수용 기준 | (ㄴ) 저장소의 식별 정보(noreply 주소)로 commit을 다시 만들어 올린다: commit id가 바뀌므로 옛 id와 새 id의 대응표를 기록해 증거 문서가 옛 id로 가리킨 것을 잇는다. | 골랐다(21개): 대응표는 context/evidence/P1-004B/commit_map.tsv, 남은 것은 BL-267 |
| 16 | 수용 기준 | (ㄷ) 올리지 않는다: 그 이력은 원격에 두지 않는다. | 골랐다(36개와 그 밖) |
| 17 | 수용 기준 | 답은 범위마다 달라도 된다(P1-004B의 출처 commit이 있는 21개, P1-006의 local branch의 36개, 그 밖의 local branch). | 결정 35 ■ 3의 나가 범위마다 답했다 |
| 18 | 수용 기준 | 어느 답에서도 force push는 하지 않는다. | 지켰다. BL-322와 BL-267의 수용 기준에도 있다 |
| 19 | 수용 기준 | 답이 범위마다 기록되어 있다. | 끝났다: 소유자 결정 35의 기록과 BL-055의 verification_evidence |
| 20 | 수용 기준 | 그 답에 따라 하는 일 가운데 P1-004B의 출처 commit이 있는 21개의 것은 BL-267의 일이다: 그 항목이 답의 갈래대로 끝내고, 이 항목이 닫히는 것은 그것이 끝나기를 기다리지 않는다(BL-267이 이 항목의 답을 기다린다. | BL-267 |
| 21 | 수용 기준 | 거꾸로가 아니다). | 이제 뜻이 없다: 답이 왔다 |
| 22 | 수용 기준 | 다른 범위(P1-006의 local branch의 36개, 그 밖의 local branch)에 대해 답에 따라 한 일은 이 항목에 기록되어 있다: (ㄱ)이면 올린 ref의 이름, (ㄴ)이면 올린 ref의 이름과 옛 id와 새 id의 대응표, (ㄷ)이면 올리지 않았다는 것. 올리는 것은 그 이력이 있는 개발 장비(Machine A)에서 조정 agent가 한다. | 끝났다: BL-055의 verification_evidence (3). 올리지 않았다 |
| 23 | 수용 기준 | 답이 기록되기 전에는 어느 범위의 것도 올리지 않는다. | 지켰다: 올린 것(2026-12-28 15:38:57 KST)은 답(15:31:27)과 그 기록의 commit(15:35:31) 뒤다 |
| 24 | 수용 기준 | 2026-12-25(독립 리뷰 5차 뒤의 수정): 옮겨 실은 글 "새 commit은 noreply 주소로만 만든다"는 위의 막는 기준보다 넓고, 글자 그대로 이 항목의 기준이다: 위의 문장들이 그것을 좁히지 않는다. | 끝났다: BL-055의 source_acceptance가 글자 그대로의 기준으로 잰 수를 적는다 |
| 25 | 수용 기준 | 넓은 곳은 둘이다. | 머리말이다 |
| 26 | 수용 기준 | 첫째, 그 글은 만드는 것을 잰다: 다른 주소로 만든 작업 중의 commit은 올리지 않고 다시 만들었어도 그 글을 어긴 commit이다. | 아래 줄의 기록으로 남는다 |
| 27 | 수용 기준 | 첫 push에 앞서 다시 만드는 것은 그 commit을 공개하지 않게 하는 조치이고 그 글을 채운 것이 아니다: 그런 commit이 있었으면 그 수와 한 조치를 같은 명령으로 잰 기록에 적는다(주소는 적지 않는다). | **기록이 모자랐다: 이번 대조에서 찾았다.** 2026-12-30에 쟀다: 올리지 않은 commit 162개 가운데 7개이고 모두 P1-001E의 다시 만들기 전의 것이다. BL-055의 verification_evidence에 수와 조치를 적었다. 둘째 장비의 저장소는 보지 않았다 |
| 28 | 수용 기준 | 둘째, 그 글은 noreply 주소를 요구한다: 2026-12-24 뒤에 만들어 원격에 올라간 commit의 작성자와 commit한 이의 주소는 그 꼴이 아니라는 것으로는 모자라고 noreply 주소다(저장소의 식별 정보의 것이거나, GitHub이 merge commit의 commit한 이로 적는 것). | 끝났다: 765개 모두 noreply 주소다 |
| 29 | 수용 기준 | (ㄱ)으로 답한 범위의 옛 commit은 새로 만든 것이 아니다: 위의 단 하나의 예외 그대로다. | 쓰이지 않았다: (ㄱ)의 범위가 없다 |
| 30 | 수용 기준 | 승인 구분, 물음과 대안 셋, 답이 기록되기까지 어느 범위의 것도 올리지 않는다는 것은 그대로다. | 답이 와서 끝났다 |
| 31 | 수용 기준 | 2026-12-25(독립 리뷰 6차 뒤의 수정): 위의 "2026-12-24 뒤에 만든 commit"과 "2026-12-24 뒤에 만들어 원격에 올라간 commit"은 그 날 잰 277개(줄 `commit-identity-local-address`)의 뒤에 만든 것을 가리킨다: 그 날에 만든 commit 0cc14e8은 그 277개 가운데 하나이고 여기에 들지 않는다. | BL-055의 verification_evidence(0cc14e8은 277개에 든다) |
| 32 | 수용 기준 | 그 commit은 이미 원격에 있는 이력의 범위에 들고 그 범위에 대한 소유자의 답이 그것을 덮는다. | BL-322: 그 답은 P1의 것이고 뒤의 정리는 열려 있다 |
| 33 | 수용 기준 | note의 다시 잰 수(그 꼴의 주소 1개)는 commit한 날짜가 2026-12-24부터인 commit을 세어 그 하나를 넣은 것이다: 277개의 뒤에 만든 것만 세면 0개다. | BL-055의 verification_evidence(936개 가운데 하나) |
| 34 | 실은 글 `worker_abc:p1-001c-unmasked-paths-branch` | 소유자가 그대로 둔다고 정하거나, merge된 agent/P1-001C-1 branch를 지우고 남는 범위를 기록한다. | 같은 자리에 그대로 |
| 35 | 실은 글 `sync_gate:gate-row-evidence-home-paths` | 증거의 절대 home 경로가 `<home>` 꼴로 바뀌고 `grep -rl '<home directory>/' context/evidence`가 비어 있다. | 같은 자리에 그대로 |
| 36 | 실은 글 `sync_gate:author-email-in-pushed-commits` | 새 commit은 noreply 주소로만 만든다. | 같은 자리에 그대로 |
| 37 | 실은 글 `sync_gate:author-email-in-pushed-commits` | 옛 기록은 받아들인 것으로 적혀 있다. | 같은 자리에 그대로 |
| 38 | 시작 조건 | 소유자의 결정 | 왔다(결정 35 ■ 3) |
| 39 | 줄 `p1-001c-unmasked-paths-branch` | P1-001C branch의 앞선 commit에 home 경로(계정 이름)가 든 증거 파일이 남아 있다 | BL-322의 같은 이름의 줄. 상태는 NEEDS_APPROVAL 그대로다 |
| 40 | 줄 `gate-row-evidence-home-paths` | 증거 파일에 home directory의 절대 경로가 남아 있다(초안: 22개 파일, main에서 세면 30개) | 같은 자리에 그대로 |
| 41 | 줄 `author-email-in-pushed-commits` | push한 commit의 작성자 e-mail에 local 이름이 들어 있다(받아들임) | BL-322의 같은 이름의 줄. ACCEPTED_LIMITATION에서 NEEDS_APPROVAL로: 그 "받아들임"은 소유자의 답이 아니었다 |
| 42 | 줄 `commit-identity-local-address` | 원격 branch에서 닿는 commit 277개(작성자·commit한 이의 주소 554개)가 `<local 계정>@<장비 host 이름>.local` 꼴의 주소를 갖는다: main에는 첫 commit 하나, 나머지는 원격의 작업 branch 27개(2026-12-24에 잰 값). | BL-322의 같은 이름의 줄 |
| 43 | 줄 `commit-identity-local-address` | 없애려면 이력을 다시 쓰거나 branch를 지워야 한다 | BL-322의 같은 이름의 줄 |
| 44 | 줄 `unpublished-history-local-address` | 아직 원격에 없는 commit의 작성자·commit한 이의 주소가 `<local 계정>@<장비 host 이름>.local` 꼴이다(2026-12-24, Machine A의 저장소): agent/P1-004B-1의 `d566531..076edb9` 21개 모두, agent/P1-006-1의 올리지 않은 36개 모두, local branch 전체의 올리지 않은 171개 가운데 163개. 올릴지, 다시 만들어 올릴지, 올리지 않을지를 묻는다 | 같은 자리에 그대로 |
| 45 | 목표 | P2 종료 전 | 닫혔다. 남은 몫의 목표는 BL-322에 같은 말로 있다 |

### BL-084

상태와 분류: `status` BLOCKED → READY. 기다리던 commit이 원격에 있다.

| # | 자리 | main(a4ff399)의 구절 | 지금 |
|---|---|---|---|
| 1 | dependencies | BL-267(P1-004B의 출처 commit을 원격에 두는 일이 BL-055의 답대로 끝난 뒤. 그대로 올렸거나 다시 만들어 올렸으면 그 ref에서 code를 가져오고(다시 만들었으면 옛 id와 새 id의 대응표로 찾는다), 올리지 않는다는 답이면 그 항목이 task 기록에 적은 시작점에서 한다. | commit이 원격에 있는 것으로 채워졌다: ref와 대응표를 activation_condition이 든다. BL-267은 지켜지지 않은 구절 하나의 물음으로 열려 있고 그것은 이 일의 선행이 아니다(소유자 결정 35 ■ 3이 의존성의 정리를 지시했다) |
| 2 | dependencies | 그 항목이 "P1-004F·G·H가 시작하기 전에 한다"고 적는다. | 지금은 막지 않는다: 위와 같다 |
| 3 | dependencies | 2026-12-24에 BL-123에서 나눈 항목이다) | 경위다. note에 있다 |
| 4 | 시작 조건 | BL-267이 끝난 뒤에 시작한다(task P1-004H의 blocked_on이 그 항목을 적는다. | 위와 같다. task의 blocked_on도 비웠다 |
| 5 | 시작 조건 | BL-267은 BL-055의 답을 기다린다: 아직 원격에 없는 이력을 그대로 올릴지, 다시 만들어 올릴지, 올리지 않을지). | 왔다(결정 35 ■ 3의 나: 다시 만들어 올린다) |
| 6 | 시작 조건 | 그 task의 수용 기준에 들어 있다 | 같은 자리에 그대로 |

### BL-102

줄의 상태: `p1-gate-prd-targets-not-measured`, `p1-gate-prd27-combined-idle-memory`, `gate-row-p1-004b-approval-reading`이 NEEDS_APPROVAL에서 SCHEDULED가 되었다(소유자 지시 41). 재는 일은 BL-210에 있고 기준은 줄이지 않는다. `p1-gate-known-limits-pending-acceptance`는 NEEDS_APPROVAL 그대로다.

| # | 자리 | main(a4ff399)의 구절 | 지금 |
|---|---|---|---|
| 1 | 줄 `p1-gate-prd-targets-not-measured` | PRD 20행의 목표(제어 API p95 500ms, 이벤트 반영 p95 2초)와 CPU를 재지 않았다 | 같은 자리에 그대로 |
| 2 | 줄 `p1-gate-known-limits-pending-acceptance` | gate 초안의 알려진 제한사항(망, 장비·OS, 시간, 규모, 복구, 화면): 받아들일지는 소유자가 정한다(2026-12-24 전의 글은 "gate 승인 때 받아들일지 정한다"였다. | 같은 자리에 그대로 |
| 3 | 줄 `p1-gate-known-limits-pending-acceptance` | 소유자 지시 31 뒤에는 gate의 통과에 소유자의 승인이 따로 없다, ADR-038: gate의 재판정 보고와 함께 묻고, 소유자의 글이 있는 줄만 받아들인 한계로 닫는다. | 같은 자리에 그대로 |
| 4 | 줄 `p1-gate-known-limits-pending-acceptance` | 답이 없는 줄은 열린 채로 남는다) | 같은 자리에 그대로 |
| 5 | 줄 `p1-gate-known-limits-pending-acceptance / network` | 실제 NAT·LAN·방화벽, HTTP/2를 막는 실제 중간 장비 | 같은 자리에 그대로 |
| 6 | 줄 `p1-gate-known-limits-pending-acceptance / os-devices` | Linux 실제 장비, Windows, 실제 Keychain·Secret Service, 실제 home directory | 같은 자리에 그대로 |
| 7 | 줄 `p1-gate-known-limits-pending-acceptance / time` | 장시간 실행, 실제 시계의 7일 인증서 갱신, 부하 아래의 장기 안정성 | 같은 자리에 그대로 |
| 8 | 줄 `p1-gate-known-limits-pending-acceptance / size` | 큰 revision·많은 파일, Worker 셋 이상 | 같은 자리에 그대로 |
| 9 | 줄 `p1-gate-known-limits-pending-acceptance / recovery` | RPO 비교 불가, tenant export, offsite, AT-025·026 | 같은 자리에 그대로 |
| 10 | 줄 `p1-gate-known-limits-pending-acceptance / screen` | 화면은 curl로만, AT-023은 Chromium만 | 같은 자리에 그대로 |
| 11 | 줄 `p1-gate-known-limits-pending-acceptance / reproducibility` | smoke 실행 1의 test가 어느 commit에도 없다 | 같은 자리에 그대로 |
| 12 | 줄 `p1-gate-known-limits-pending-acceptance / independence` | P1-000–P1-003C는 독립 리뷰가 없었고 수용 시험은 `verified_by: self`다 | 같은 자리에 그대로 |
| 13 | 줄 `p1-gate-prd27-combined-idle-memory` | PRD의 메모리 목표(초안의 '27행', main에서는 26행: Control Plane·DB·Web 합산 idle 4GB 이하)를 재지 않았다 — 초안 권고: 지시 19 §5의 측정 때 Compose 합산 idle을 잰다 | 같은 자리에 그대로 |
| 14 | 줄 `p1-gate-control-plane-rss-second-mac` | 둘째 Mac에서 Control Plane RSS가 157.0·88.6 MiB였다(첫 Mac의 3–6배): 원인을 보지 않았다 — 초안 권고: backlog | 같은 자리에 그대로 |
| 15 | 줄 `p1-gate-at004-nat-path` | '실제 두 PC'의 연결이 SSH 역방향 tunnel이었다: AT-004의 'NAT 뒤 연결'을 대신하는가 — 초안 권고: 아니다(AT-004는 PARTIAL로 둔다) | 같은 자리에 그대로 |
| 16 | 줄 `p1-gate-conditional-approval-in-policy` | 지시 19 §8의 조건부 승인을 정책이 인정하는가 — 소유자가 2026-12-24에 지시 31 §1로 정했다: 인정한다("기존 사용자 지시 19 §8의 조건부 승인도 인정하며, BL-102에 해당하는 조건부 승인 정책의 결정을 이번 지시로 확정한다": context/audits/2026-12-24_OWNER_INSTRUCTION_31.md 31–33행, ADR-038). | 같은 자리에 그대로 |
| 17 | 줄 `p1-gate-conditional-approval-in-policy` | 조건이 채워졌는지는 독립 reviewer 둘이 판정한다(ADR-038 결정 2, 적용 세부 1). | 같은 자리에 그대로 |
| 18 | 줄 `p1-gate-conditional-approval-in-policy` | 남은 것은 소유자의 결정이 아니라 기록이다: gate가 통과할 때 통과한 gate, 판정의 근거, 근거가 된 승인을 ACTIVE_TASKS의 `gate`에 적는다(ADR-038 적용 세부 6의 (4)). | 같은 자리에 그대로 |
| 19 | 줄 `p1-gate-conditional-approval-in-policy` | 2026-12-24 전의 글은 "지시 19 §8의 조건부 승인을 정책이 인정하는가 — 소유자가 정한다"였다 | 같은 자리에 그대로 |
| 20 | 줄 `gate-row-p1-004b-approval-reading` | P1-004B(#30)의 승인을 어떻게 읽었는지 gate에서 소유자가 확인한다(초안 5-1) | 같은 자리에 그대로 |
| 21 | 줄 `gate-row-ops-004-006-done-reading` | OPS-004·OPS-006을 DONE으로 읽을지(초안 5-6)와 pr-audit의 NOT_VERIFIED를 기록으로 닫는 길 | 같은 자리에 그대로 |

### BL-113

상태와 분류: `status` NEEDS_APPROVAL → SCHEDULED, `approval_required` decision → merge, `priority` Medium → High. 소유자 결정 34 ■ 2.

| # | 자리 | main(a4ff399)의 구절 | 지금 |
|---|---|---|---|
| 1 | 수용 기준 | 상태를 바꾸는 browser API 요청이 기대하는 user와 tenant를 싣고, 세션과 다르면 서버가 409로 거부한다. | 같은 자리에 그대로 |
| 2 | 수용 기준 | 계약에 선택 header로 적히고 e2e가 탭 둘로 본다. | 같은 자리에 그대로 |
| 3 | 시작 조건 | 화면에 상태를 바꾸는 조작이 늘기 전(P2의 provider·credential 화면 전). | target_milestone과 activation_condition("provider와 인증정보 관리 화면이 이 항목을 기다린다"), 그리고 BL-116의 dependencies |
| 4 | 목표 | P2 종료 전 | 더 이르게 고쳤다: "P2의 provider와 인증정보 관리 화면을 만들기 전"(소유자 결정 34 ■ 2) |

더한 것이 있다: 소유자 결정 34 ■ 2의 기준과 회귀 시험.

### BL-116

| # | 자리 | main(a4ff399)의 구절 | 지금 |
|---|---|---|---|
| 1 | dependencies | BL-024(WS terminal 계약: 소유자의 답 전에는 terminal attach의 화면을 시작하지 않는다) | 같은 자리에 그대로 |
| 2 | dependencies | BL-259(terminal의 library: 그 답 전에는 브라우저의 terminal 화면을 시작하지 않는다) | 같은 자리에 그대로 |
| 3 | dependencies | task catalog의 P2-011(Worker의 inventory 보고와 provider 목록 API: /providers의 화면과 /workers의 capability 표시가 그 API를 부른다. | 같은 자리에 그대로 |
| 4 | dependencies | task catalog의 P2-014가 하는 화면에만 걸린다: 그 API가 나온 뒤에 그 화면을 시작한다) | 같은 자리에 그대로 |
| 5 | dependencies | task catalog의 P2-012(세션과 run의 기록·상태, 시작·취소의 REST, 장비의 drain: /sessions, /runs/:id의 최소, drain 조작, 비용 값의 구분 표시의 화면이 그 API를 부른다. | 같은 자리에 그대로 |
| 6 | dependencies | task catalog의 P2-014가 하는 화면에만 걸린다: 그 API가 나온 뒤에 그 화면을 시작한다. | 같은 자리에 그대로 |
| 7 | dependencies | /integrations의 화면(P2-015)과 terminal attach의 화면(P2-005)에는 걸리지 않는다: terminal attach는 위의 BL-024와 BL-259를 따로 기다린다) | 같은 자리에 그대로 |

더한 것이 있다: BL-113의 선행.

### BL-120

| # | 자리 | main(a4ff399)의 구절 | 지금 |
|---|---|---|---|
| 1 | dependencies | BL-267(P1-004B의 출처 commit을 원격에 두는 일이 BL-055의 답대로 끝난 뒤. 그대로 올렸거나 다시 만들어 올렸으면 그 ref에서 code를 가져오고(다시 만들었으면 옛 id와 새 id의 대응표로 찾는다), 올리지 않는다는 답이면 그 항목이 task 기록에 적은 시작점에서 한다. | commit이 원격에 있는 것으로 채워졌다: ref와 대응표를 activation_condition이 든다. BL-267은 지켜지지 않은 구절 하나의 물음으로 열려 있고 그것은 이 일의 선행이 아니다(소유자 결정 35 ■ 3이 의존성의 정리를 지시했다) |
| 2 | dependencies | 그 항목이 "P1-004F·G·H가 시작하기 전에 한다"고 적는다. | 지금은 막지 않는다: 위와 같다 |
| 3 | dependencies | 2026-12-24에 BL-123에서 나눈 항목이다) | 경위다. note에 있다 |
| 4 | 시작 조건 | BL-267이 끝난 뒤에 시작한다(task P1-004F의 blocked_on이 그 항목을 적는다. | 위와 같다. task의 blocked_on도 비웠다 |
| 5 | 시작 조건 | BL-267은 BL-055의 답을 기다린다: 아직 원격에 없는 이력을 그대로 올릴지, 다시 만들어 올릴지, 올리지 않을지). | 왔다(결정 35 ■ 3의 나: 다시 만들어 올린다) |
| 6 | 시작 조건 | 남은 절(자격 증명 지우기의 보고, keychain 사본)은 비밀 처리의 code라 그 PR의 merge는 승인 뒤다. | 같은 자리에 그대로 |
| 7 | 시작 조건 | runbook 절(절 4와 짧은 재등록 명령)은 문서 변경이다. | 같은 자리에 그대로 |
| 8 | 시작 조건 | 시작할 때 ACTIVE_TASKS의 acceptance를 남은 절로 고쳐 적는다. | 같은 자리에 그대로 |

### BL-121

상태와 분류: `status` BLOCKED → READY. 기다리던 commit이 원격에 있다.

| # | 자리 | main(a4ff399)의 구절 | 지금 |
|---|---|---|---|
| 1 | dependencies | BL-267(P1-004B의 출처 commit을 원격에 두는 일이 BL-055의 답대로 끝난 뒤. 그대로 올렸거나 다시 만들어 올렸으면 그 ref에서 code를 가져오고(다시 만들었으면 옛 id와 새 id의 대응표로 찾는다), 올리지 않는다는 답이면 그 항목이 task 기록에 적은 시작점에서 한다. | commit이 원격에 있는 것으로 채워졌다: ref와 대응표를 activation_condition이 든다. BL-267은 지켜지지 않은 구절 하나의 물음으로 열려 있고 그것은 이 일의 선행이 아니다(소유자 결정 35 ■ 3이 의존성의 정리를 지시했다) |
| 2 | dependencies | 그 항목이 "P1-004F·G·H가 시작하기 전에 한다"고 적는다. | 지금은 막지 않는다: 위와 같다 |
| 3 | dependencies | 2026-12-24에 BL-123에서 나눈 항목이다) | 경위다. note에 있다 |
| 4 | 시작 조건 | BL-267이 끝난 뒤에 시작한다(task P1-004G의 blocked_on이 그 항목을 적는다. | 위와 같다. task의 blocked_on도 비웠다 |
| 5 | 시작 조건 | BL-267은 BL-055의 답을 기다린다: 아직 원격에 없는 이력을 그대로 올릴지, 다시 만들어 올릴지, 올리지 않을지). | 왔다(결정 35 ■ 3의 나: 다시 만들어 올린다) |
| 6 | 시작 조건 | 절 1–4·6은 인증서·비밀 처리의 code라 그 PR의 merge는 승인 뒤다. | 같은 자리에 그대로 |
| 7 | 시작 조건 | 절 5(cmd/worker/config.go와 internal/worker/config.go의 출력)는 자격 증명을 건드리지 않아 따로 떼면 승인 없이 merge할 수 있다. | 같은 자리에 그대로 |
| 8 | 시작 조건 | 가져올 code는 local branch agent/P1-004B-1의 0e1121b·cef4515에 있다(후보 p1-004b-history-outside-remote). | activation_condition이 옛 id와 새 id를 함께 든다 |
| 9 | 시작 조건 | 다시 만들어 올린다는 답이면 그 둘의 새 id는 BL-267이 적는 대응표에 있다. | 같다: 새 id를 activation_condition에 적었다 |

### BL-122

상태와 분류: `status` BLOCKED → READY. 기다리던 commit이 원격에 있다.

| # | 자리 | main(a4ff399)의 구절 | 지금 |
|---|---|---|---|
| 1 | dependencies | BL-267(P1-004B의 출처 commit을 원격에 두는 일이 BL-055의 답대로 끝난 뒤. 그대로 올렸거나 다시 만들어 올렸으면 그 ref에서 code를 가져오고(다시 만들었으면 옛 id와 새 id의 대응표로 찾는다), 올리지 않는다는 답이면 그 항목이 task 기록에 적은 시작점에서 한다. | commit이 원격에 있는 것으로 채워졌다: ref와 대응표를 activation_condition이 든다. BL-267은 지켜지지 않은 구절 하나의 물음으로 열려 있고 그것은 이 일의 선행이 아니다(소유자 결정 35 ■ 3이 의존성의 정리를 지시했다) |
| 2 | dependencies | 그 항목이 "P1-004F·G·H가 시작하기 전에 한다"고 적는다. | 지금은 막지 않는다: 위와 같다 |
| 3 | dependencies | 2026-12-24에 BL-123에서 나눈 항목이다) | 경위다. note에 있다 |
| 4 | 시작 조건 | BL-267이 끝난 뒤에 시작한다(task P1-004H의 blocked_on이 그 항목을 적는다. | 위와 같다. task의 blocked_on도 비웠다 |
| 5 | 시작 조건 | BL-267은 BL-055의 답을 기다린다: 아직 원격에 없는 이력을 그대로 올릴지, 다시 만들어 올릴지, 올리지 않을지). | 왔다(결정 35 ■ 3의 나: 다시 만들어 올린다) |
| 6 | 시작 조건 | 의존(P1-004B)은 main에 있고 제품 code를 바꾸지 않는 runbook과 test다. | 같은 자리에 그대로 |
| 7 | 시작 조건 | 저장소의 파일을 넣고 옮기는 운영 절차 문서는 P1-004B 7차 증거가 "명시 승인에 닿는 곳"으로 적은 선례가 있다: merge 때 그 판단을 다시 한다. | 같은 자리에 그대로 |

### BL-183

| # | 자리 | main(a4ff399)의 구절 | 지금 |
|---|---|---|---|
| 1 | 수용 기준 | 소유자가 형식을 어떻게 바꿀지 고르면(형식 version을 올리고 옛 세트는 옛 규칙으로 읽는다 / 옛 세트를 거부한다 / 그대로 둔다) 그 결정이 ADR-026에 적히고, 고치기로 한 경우 pg_default_acl 항목마다 있음과 범위의 줄이 나오며 빈 항목을 지운 사본을 훈련이 거부하고, 옛 세트의 처리가 test로 고정된다. | 같은 자리에 그대로 |
| 2 | 수용 기준 | 실은 글(role·schema·객체 종류의 줄, 빈 항목을 지우거나 더한 사본의 거부)은 고치기로 한 경우의 기준이다: 그대로 두기로 하면 그 답과 까닭이 ADR-026에 적힌 것으로 이 항목이 끝난다. | 같은 자리에 그대로 |

더한 것이 있다: "그대로 둔다"로는 끝내지 않는다(소유자 결정 34).

### BL-231

| # | 자리 | main(a4ff399)의 구절 | 지금 |
|---|---|---|---|
| 1 | 수용 기준 | 게시된 revision의 파일 목록 읽기에 사람·tenant별 요청 수 제한을 둘지 소유자가 정한 기록이 있다. | 같은 자리에 그대로 |
| 2 | 수용 기준 | (가) 둔다: 한도와 넘었을 때의 답을 ADR로 정해 승인받는 일과 그 구현은 개발 항목으로 나눈다(올리기와 rollback의 한도를 묻는 BL-030과 한 ADR로 내도 된다). | 같은 자리에 그대로 |
| 3 | 수용 기준 | 그 항목의 기준은 한도를 보는 test와, 넘은 요청의 답이 계약에 있는 것이다. | 같은 자리에 그대로 |
| 4 | 수용 기준 | (나) 두지 않는다: 그 답을 근거로 받아들인 한계로 닫는다. | 같은 자리에 그대로 |
| 5 | 수용 기준 | 어느 것이든 위협 모델의 열린 위험 58의 "요청 수 제한이 없다"가 그 답대로 고쳐진다(그 항목이 남는 것으로 적은 (가)·(나)·(다)를 받아들이는지도 그 답에 든다). | 같은 자리에 그대로 |

더한 것이 있다: (나)로는 닫지 않는다(소유자 결정 34).

### BL-267

상태와 분류: `status` BLOCKED → NEEDS_APPROVAL, `approval_required` no → decision, `approval_status` not_required → pending. 답이 와서 일을 했고, 지켜지지 않은 구절 하나의 물음이 소유자의 것으로 남았다.

| # | 자리 | main(a4ff399)의 구절 | 지금 |
|---|---|---|---|
| 1 | 수용 기준 | BL-055의 물음 가운데 아직 원격에 없는 이력의 답에 따라 셋 가운데 하나로 끝난다. | 같은 자리에 그대로 |
| 2 | 수용 기준 | (ㄱ) 그대로 올린다는 답이면: 076edb9와 그 조상 0e1121b·cef4515·003687c·2702c8a가 원격의 ref에서 닿고, 증거 README(context/evidence/P1-004B/README.md)가 그 ref의 이름을 적는다. | 같은 자리에 그대로 |
| 3 | 수용 기준 | 새 이름의 branch로 올린다(같은 이름은 갈라져 있어 force push가 된다: 하지 않는다). | 같은 자리에 그대로 |
| 4 | 수용 기준 | (ㄴ) 다시 만들어 올린다는 답이면: 저장소의 식별 정보로 다시 만든 commit들이 새 이름의 branch로 원격의 ref에서 닿고, 증거 README가 그 ref의 이름과 다섯 commit(076edb9, 0e1121b, cef4515, 003687c, 2702c8a)의 옛 id와 새 id의 대응표를 적으며, 대응하는 commit마다 tree가 같다는 것(`git rev-parse <id>^{tree}`의 값)이 그 표에 있다. | 같은 자리에 그대로 |
| 5 | 수용 기준 | 옛 id를 적은 기록(그 증거 README, 그 commit에서 code를 가져오는 제안 task 셋의 기록, BL-121의 글)은 그 표를 가리킨다. | 같은 자리에 그대로 |
| 6 | 수용 기준 | 올린 commit의 작성자와 commit한 이의 주소는 저장소의 noreply 주소다. | 같은 자리에 그대로 |
| 7 | 수용 기준 | (ㄷ) 올리지 않는다는 답이면: 증거 README가 그 답과 그 commit들이 원격에 없다는 것을 적고, 제안 task 셋의 기록이 그 code를 그 commit에서 가져오지 않는다는 것과 무엇에서 시작하는지를 적는다. | 같은 자리에 그대로 |
| 8 | 수용 기준 | 어느 갈래에서도 force push는 하지 않는다. | 같은 자리에 그대로 |
| 9 | 수용 기준 | 답이 기록되기 전에는 어느 갈래도 시작하지 않는다. | 같은 자리에 그대로 |
| 10 | dependencies | BL-055(그 항목의 물음 가운데 "아직 원격에 없는 이력"의 답: 그대로 올린다, 다시 만들어 올린다, 올리지 않는다 가운데 소유자가 고른 것. 이미 원격에 있는 이력에 대한 답은 이 답이 아니다. | 왔다: (ㄴ) 다시 만들어 올린다(결정 35 ■ 3의 나). 이미 원격에 있는 이력의 답과 갈랐다 |
| 11 | dependencies | 그 답 전에는 이 commit들을 원격에 올리는 것도, 다시 만드는 것도 시작하지 않는다) | 지켰다: 다시 만들기(2026-12-28 15:37:03 KST)와 올리기(15:38:57)는 답(15:31:27)과 그 기록의 commit(15:35:31) 뒤에 시작했다. 원본을 읽고 검사한 것(준비, 15:33:27)은 답이 온 뒤이고 기록되기 전에 시작했다 |
| 12 | dependencies | 그 commit들은 개발 장비(Machine A)의 저장소의 올리지 않은 local branch agent/P1-004B-1에만 있다: 작업 tree와 원격의 ref에서 닿지 않는다. | 풀렸다: 다시 만든 21개가 원격의 agent/P1-004B-1-public에 있다 |
| 13 | dependencies | 그 장비의 저장소에서 새 이름의 branch로 올리는 것은 조정 agent가 한다(작성 agent는 push하지 않는다) | 그렇게 했다. 올리기 전에 찾은 것을 소유자에게 먼저 묻지 않은 것은 BL-267의 기록에 있다 |
| 14 | 시작 조건 | BL-055의 물음 가운데 아직 원격에 없는 이력의 답 뒤. P1-004F·G·H가 시작하기 전에 한다(그 task들의 blocked_on이 이 항목을 적는다. | 앞 절: 왔다. 뒤 절(세 task보다 먼저): 그 task들이 기다리던 commit이 원격에 있어 blocked_on을 비웠다. BL-267 자체는 끝나지 않았다 |
| 15 | 시작 조건 | 그대로 올렸거나 다시 만들어 올렸으면 그 task들이 그 ref에서 code를 가져오고, 올리지 않는다는 답이면 이 항목이 적은 시작점에서 한다). | 세 task의 note와 BL-084, BL-120, BL-121, BL-122의 activation_condition이 원격의 ref와 대응표를 든다 |
| 16 | 시작 조건 | 올리거나 다시 만드는 것은 그 commit들이 있는 개발 장비(Machine A)의 저장소에서 조정 agent가 한다 | 끝났다 |
| 17 | 줄 `p1-004b-history-outside-remote / 출처 commit과 리뷰받은 head를 원격에` | 소유자가 BL-055의 "아직 원격에 없는 이력"에 답한 갈래대로 한다(수용 기준의 셋과 같다). | 같은 자리에 그대로 |
| 18 | 줄 `p1-004b-history-outside-remote / 출처 commit과 리뷰받은 head를 원격에` | (ㄱ) 그대로 올린다는 답이면: 076edb9와 그 조상 넷(0e1121b·cef4515·003687c·2702c8a)을 새 이름의 branch로 원격에 둔다. | 같은 자리에 그대로 |
| 19 | 줄 `p1-004b-history-outside-remote / 출처 commit과 리뷰받은 head를 원격에` | (ㄴ) 다시 만들어 올린다는 답이면: 저장소의 식별 정보로 다시 만든 commit들을 새 이름의 branch로 원격에 두고 옛 id와 새 id의 대응표를 적는다(원래의 다섯 commit은 올리지 않는다). | 같은 자리에 그대로 |
| 20 | 줄 `p1-004b-history-outside-remote / 출처 commit과 리뷰받은 head를 원격에` | (ㄷ) 올리지 않는다는 답이면: 어느 것도 올리지 않고, 그 답과 제안 task 셋(P1-004F, P1-004G, P1-004H)이 무엇에서 시작하는지를 기록에 적는다. | 같은 자리에 그대로 |
| 21 | 줄 `p1-004b-history-outside-remote / 출처 commit과 리뷰받은 head를 원격에` | 어느 갈래에서도 force push는 하지 않는다. | 같은 자리에 그대로 |
| 22 | 줄 `p1-004b-history-outside-remote / 출처 commit과 리뷰받은 head를 원격에` | 답이 기록되기 전에는 어느 것도 하지 않는다. | 같은 자리에 그대로 |
| 23 | 줄 `p1-004b-history-outside-remote / 출처 commit과 리뷰받은 head를 원격에` | 줄의 이름("원격에")은 2026-12-24에 BL-123의 줄 `p1-004b-history-outside-remote`에서 이 몫을 나눌 때의 것이다: 그때는 올리는 길만 적혀 있었다 | 같은 자리에 그대로 |
| 24 | 목표 | BL-055의 답(아직 원격에 없는 이력) 뒤, P1-004F·G·H가 시작하기 전 | P2 종료 전으로 고쳤다. 앞의 순서는 commit이 원격에 놓여 채워졌다 |

## task의 기록

| task | main(a4ff399)의 구절 | 지금 |
|---|---|---|
| P1-004F, P1-004G, P1-004H의 `blocked_on` | BL-267이 답의 갈래대로 끝난 기록이 있기까지 이 task를 시작하지 않는다 | 비웠다. 세 task가 기다린 것은 출처 commit이고 그것은 원격에 있다. BL-267은 닫히지 않았다: 남은 물음은 이 task들의 선행이 아니다 |
| OPS-010의 `acceptance` | P1-004B의 출처 commit을 원격에 두는 것은 이 task의 일이 아니다: BL-267로 나뉘었고 소유자의 답을 기다린다 | 같은 자리. "그 항목이 따로 했다"로 고쳤다 |
