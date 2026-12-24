# 항목이 지는 것의 대조: 구절, 옮겨 실은 글, 줄, 대안, 순서의 문장 (OPS-014, 독립 리뷰 3차 뒤. 4차 뒤, 5차 뒤, 6차 뒤에 고쳤다)

독립 리뷰 2차 뒤의 대조는 줄(members)과 id가 나오는 자리를 세었다. 3차의 두 reviewer가 본 것은 그것이 놓친 것이다: 한 항목이 지는 것은 여러 자리에 적혀 있고(수용 기준, 옮기지 않은 `source_acceptance`, 줄, 소유자에게 열어 둔 대안, 어느 칸에든 적힌 순서), 그 하나하나를 허락된 답마다 대어 보아야 한다(증거 README "3차의 결과와 4차에 들어가는 까닭").

이 표가 담는 것은 둘이다(2026-12-24, 이 변경의 작업 tree와 `git fetch origin` 뒤의 원격 ref. 5차 뒤에 고친 줄은 2026-12-25에 읽었다).

- **첫째 부분: 항목 열다섯의 모든 자리.** BL-055, BL-267, BL-091, BL-268, BL-058, BL-269, BL-123, BL-156, BL-270, BL-212, BL-214, BL-116, BL-010, BL-027, BL-180. BL-270은 5차 뒤에 더했다: BL-156에서 구절 하나와 줄의 한 몫을 옮겨 받은 새 항목이다. 나머지 열넷은 3차 뒤의 수정이 고른 것이다: 3차의 지적이 이름한 항목, 그 항목에서 나눈 항목, READY로 다시 가른 항목. 수용 기준의 문장, 옮겨 실은 글, 줄, 순서를 적은 말을 한 줄씩 적었다.
- **둘째 부분: 그 밖에 `main`에 대어 묶음(`authorization_reading.bound`)이나 분류가 바뀐 항목 열셋의 바뀐 구절.** 4차 뒤에 더했다(독립 리뷰 4차의 Codex CLI L12). 이 항목들은 모든 줄을 적지 않고 바뀐 구절만 적었다.

3차 뒤의 이 문서는 덮는 범위를 "이 변경이 나누었거나, 다시 갈랐거나, 소유자의 대안에 묶은 항목"이라고 적었다. 표에 든 것은 열넷이었고 그 말보다 좁았다. 지금 표에 든 것을 `main`의 registry에 대어 세면: `bound`가 바뀐 항목 열둘 모두(둘은 첫째 부분, 열은 둘째 부분), 상태·승인 구분·우선순위·목표 Phase 가운데 하나라도 바뀐 기존 항목 열둘 모두(여덟은 첫째 부분, 넷은 둘째 부분). 이 표에 없는 것: 글만 바뀐 나머지 기존 항목과, 묶음이 없는 새 항목. 그 항목들에는 네 물음을 한 줄씩 적은 기록이 없다(순서의 문장은 [ordering_scan.txt](ordering_scan.txt)가 모든 항목에서 본다).

- **지는 쪽**: 그 글을 지금 누가 채우는가(task, 다른 항목, 소유자, 조정 agent).
- **닿는 입력으로 그 task의 범위에서**: 채우는 데 읽을 것이 작업 tree나 원격의 ref에 있고, 고치는 곳이 그 task가 고쳐도 되는 곳인가(registry 규칙 3, ADR-036 적용 세부 12 (다)).
- **허락된 답마다**: 소유자에게 열어 둔 대안이 있으면 어느 답에서도 그 글을 글자대로 채울 수 있는가(적용 세부 12 (마), 규칙 10·13).
- **선행과 dependencies**: 그 글이 무엇의 뒤라면 그것이 dependencies에 있는가(적용 세부 12 (다)).
- **이 수정에서**: 3차 뒤의 수정이 그 줄에서 바꾼 것. `4차:`로 시작하는 것은 4차 뒤의 수정이, `5차:`로 시작하는 것은 5차 뒤의 수정이, `6차:`로 시작하는 것은 6차 뒤의 수정이 바꾼 것이다. `—`는 바꾸지 않았다는 뜻이다.

만든 방법: 글의 열은 registry에서 뽑았다(수용 기준은 문장으로 끊었다: 괄호 안의 마침표에서도 끊겨 한 문장이 두 줄이 된 곳이 있다. 옮겨 실은 글은 옮긴 구절(`moved`)과 남은 구절로 갈랐다. 순서를 적은 말은 [ordering_scan.py](ordering_scan.py)와 같은 식으로 모든 칸에서 뽑았고 dependencies에 있는 것도 적었다). 답의 열은 손으로 읽어 적었다. **첫째 부분의 답의 열은 줄마다 읽은 것이 아니다: 항목마다 한 번 읽은 답을 그 항목의 모든 줄에 깔았고, 답이 다른 줄만 따로 적었다.** 줄 수는 표의 줄 수이고 따로 읽은 횟수가 아니다(독립 리뷰 4차의 새 문맥 Claude reviewer가 짚었다: 깔린 답이 BL-123의 줄 하나의 어긋남을 지나쳤다). 4차 뒤에 따로 읽은 줄은 답에 "따로 읽었다(4차 뒤)"라고 적었다. 둘째 부분은 줄마다 읽어 적었다. 5차 뒤에 줄마다 읽은 것은 셋이다: BL-156의 고친 줄, BL-270의 모든 줄, BL-055의 새 줄. 그 줄들에는 "닿는 입력으로"의 열에 셋을 따로 물었다(Codex CLI의 5차 평가가 적은 것이다): 입력이 registry의 자격 규칙을 채우는가, 그 일이 그 항목의 구분 안에서 허락되는가, 입력이 없거나 어긋날 때에도 증거가 결과를 세우는가. **첫째 부분의 나머지 줄은 4차 뒤의 답 그대로이고 5차 뒤에도 6차 뒤에도 다시 읽지 않았다**(Claude reviewer의 5차와 6차의 관찰: 깔린 답은 밝혔을 뿐 남아 있다). 6차 뒤에 줄마다 읽은 것은 BL-270의 수용 기준 9부터 끝까지(물음의 뒤쪽을 다시 적었다)와 BL-055의 새 문장 셋이다(2026-12-25). BL-270의 그 줄들이 어느 경우에 어떤 값을 주는지, 거둔 글의 어느 문장을 다시 적은 것인지는 [bl270_acceptance.md](bl270_acceptance.md)에 있다. READY인 항목의 줄(members)의 답은 [ready_members.md](ready_members.md)의 줄마다의 대조에서 왔다. 이 표는 읽은 기록이고 검사가 아니다: 답이 맞는지는 프로그램이 보지 않는다.

## BL-055 — NEEDS_APPROVAL, `decision`, task 없음, 목표 P2

공개 저장소에 남은 개인 경로: main의 증거 파일 30개에 home directory의 절대 경로가 있고, 원격 branch의 앞선 commit에는 가리기 전의 파일이 있다. commit의 작성자·commit한 이의 주소에도 같은 종류의 정보가 있다(2026-12-24에 잰 범위) 아직 원격에 올리지 않은 이력에도 같은 꼴이 있다: 그것을 올릴지도 묻는다

dependencies: 없다

| 어디 | 글 | 지는 쪽 | 닿는 입력으로 그 task의 범위에서 | 허락된 답마다 | 선행과 dependencies | 이 수정에서 |
|---|---|---|---|---|---|---|
| 수용 기준 1 | 소유자가 정한다: main의 증거 파일에서 home 경로를 가린 commit을 더할지(이력에는 남는다), 원격의 옛 branch를 지울지(지워도 GitHub의 PR ref에는 남는다), 그대로 받아들일지 | 소유자가 답한다. 답 뒤의 일은 조정 agent | 답이 입력이다(NEEDS_APPROVAL) | 가린다, 지운다, 받아들인다의 어느 답에서도 끝난다: 수용 기준 3이 답마다의 기준을 적는다 | 선행 없음(dependencies 비어 있다): 소유자의 결정이 조건이다 | — |
| 수용 기준 2 | commit 작성자 e-mail의 local 이름은 받아들인 것으로 기록되어 있다 | 소유자가 답한다. 답 뒤의 일은 조정 agent | 답이 입력이다(NEEDS_APPROVAL) | 받아들인 범위에만 걸린다: 2026-12-24에 잰 범위는 답이 적힌 때에 채워진다(수용 기준 7) | 선행 없음(dependencies 비어 있다): 소유자의 결정이 조건이다 | — |
| 수용 기준 3 | 실은 글의 구절마다 소유자가 그 일을 하기로 정한 때의 기준이다(가리기로 하면 `<home>` 꼴과 빈 grep, 지우기로 하면 남는 범위의 기록): 그대로 받아들이기로 하면 그 답을 근거로 적는 것으로 끝난다 | 소유자가 답한다. 답 뒤의 일은 조정 agent | 답이 입력이다(NEEDS_APPROVAL) | — | 선행 없음(dependencies 비어 있다): 소유자의 결정이 조건이다 | — |
| 수용 기준 4 | 2026-12-24에 잰 범위(줄 `commit-identity-local-address`: 원격 branch에서 닿는 commit 277개의 주소가 `<local 계정>@<장비 host 이름>.local` 꼴이다)… | 소유자가 답한다. 답 뒤의 일은 조정 agent | 답이 입력이다(NEEDS_APPROVAL) | 없앤다, 받아들인다의 어느 답에서도 끝난다(수용 기준 6) | 선행 없음(dependencies 비어 있다): 소유자의 결정이 조건이다 | — |
| 수용 기준 5 | 지워도 GitHub의 PR ref에는 남는다), 그대로 받아들일지 | 소유자가 답한다. 답 뒤의 일은 조정 agent | 답이 입력이다(NEEDS_APPROVAL) | — | 선행 없음(dependencies 비어 있다): 소유자의 결정이 조건이다 | — |
| 수용 기준 6 | 답과 그에 따라 한 일(없앴으면 같은 명령으로 다시 잰 수, 받아들였으면 그 답을 근거로 적은 것)이 기록되어 있다 | 소유자가 답한다. 답 뒤의 일은 조정 agent | 답이 입력이다(NEEDS_APPROVAL) | — | 선행 없음(dependencies 비어 있다): 소유자의 결정이 조건이다 | — |
| 수용 기준 7 | 앞의 "받아들인 것으로 기록되어 있다"는 이 범위에서는 소유자의 그 답이 적힌 때에 채워진다 | 소유자가 답한다. 답 뒤의 일은 조정 agent | 답이 입력이다(NEEDS_APPROVAL) | — | 선행 없음(dependencies 비어 있다): 소유자의 결정이 조건이다 | — |
| 수용 기준 8 | 새로 만드는 commit이 그 꼴의 주소를 갖지 않게 하는 것은 결정 없이 하는 일이다: 2026-12-24 뒤에 만든 commit(commit한 날짜로 가른다 | commit을 만드는 모든 agent(결정 없이 한다) | 예: `git log --format`으로 잰다(주소는 출력하지 않는다) | 예, 3차 뒤에 고쳤다. (ㄱ)이면 그 범위의 옛 commit만 예외로 올라간다. (ㄴ)이면 다시 만든 commit에 그 꼴이 없다. (ㄷ)이면 아무것도 올라가지 않는다. 앞의 글은 (ㄱ)에서 채울 수 없었다 | 선행 없음(dependencies 비어 있다): 소유자의 결정이 조건이다 | — |
| 수용 기준 9 | 다시 만든 commit도 새로 만든 것이다)에는 그 꼴의 주소가 없다 | commit을 만드는 모든 agent(결정 없이 한다) | 예: `git log --format`으로 잰다(주소는 출력하지 않는다) | 예, 3차 뒤에 고쳤다. (ㄱ)이면 그 범위의 옛 commit만 예외로 올라간다. (ㄴ)이면 다시 만든 commit에 그 꼴이 없다. (ㄷ)이면 아무것도 올라가지 않는다. 앞의 글은 (ㄱ)에서 채울 수 없었다 | 선행 없음(dependencies 비어 있다): 소유자의 결정이 조건이다 | — |
| 수용 기준 10 | 2026-12-24(독립 리뷰 4차 뒤의 수정): 앞 문장이 재는 것은 원격에 닿는 commit이고(만든 날이 그 뒤이고 원격에 올라간 commit에 그 꼴의 주소가 없다), 한 번도 올리지 않은 작업 중의 comm… | commit을 만드는 모든 agent(결정 없이 한다) | 예: 원격의 ref에서 `git log --format`으로 잰다(주소는 출력하지 않는다) | 따로 읽었다(4차 뒤). 어느 답에서도: 올린 적이 없는 작업 중의 commit을 첫 push 전에 다시 만드는 것은 물음의 범위가 아니어서 답을 기다리지 않는다. (ㄱ)의 예외와 물음의 대안 셋은 그대로다 | 같은 항목의 다른 칸에 대어 본 것: note의 막는 절차(두 번째 장비의 commit은 push 전에 다시 만든다)와 맞는다. 설명의 범위 (3)의 수는 진행 중인 작업의 commit이 든 수다(note에 적었다). 원격에 대어 본 것: agent/P1-001E-2의 앞선 commit 11개 가운데 그 꼴 0개 | 4차: 재는 것을 가름 |
| 수용 기준 11 | 그 날까지 만들어져 아직 원격에 없는 commit을 올리는 것은 새로 만드는 것이 아니다: 아래의 "아직 원격에 없는 이력"의 물음이 정한다 | 소유자가 답한다. 답 뒤의 일은 조정 agent | 답이 입력이다(NEEDS_APPROVAL) | 예, 3차 뒤에 고쳤다. (ㄱ)이면 그 범위의 옛 commit만 예외로 올라간다. (ㄴ)이면 다시 만든 commit에 그 꼴이 없다. (ㄷ)이면 아무것도 올라가지 않는다. 앞의 글은 (ㄱ)에서 채울 수 없었다 | 선행 없음(dependencies 비어 있다): 소유자의 결정이 조건이다 | — |
| 수용 기준 12 | 소유자가 (ㄱ)으로 답한 범위의 commit만, 그 답이 기록된 뒤에, 그 꼴의 주소를 가진 채 원격에 올라갈 수 있다: 이것이 이 기준의 단 하나의 예외이고 소유자의 그 답으로만 생긴다(그 답이 있으면 기준을 어긴… | 소유자가 답한다. 답 뒤의 일은 조정 agent | 답이 입력이다(NEEDS_APPROVAL) | 예, 3차 뒤에 고쳤다. (ㄱ)이면 그 범위의 옛 commit만 예외로 올라간다. (ㄴ)이면 다시 만든 commit에 그 꼴이 없다. (ㄷ)이면 아무것도 올라가지 않는다. 앞의 글은 (ㄱ)에서 채울 수 없었다 | 선행 없음(dependencies 비어 있다): 소유자의 결정이 조건이다 | 조건이 붙음 |
| 수용 기준 13 | 같은 명령으로 잰 기록에, 2026-12-24 뒤에 원격에 올라간 commit 가운데 그 꼴의 주소를 가진 것은 (ㄱ)으로 답한 범위의 commit뿐이라는 것이 있다((ㄱ)의 답이 없으면 0개다) | 소유자가 답한다. 답 뒤의 일은 조정 agent | 예: 같은 명령으로 잰다 | 예, 3차 뒤에 고쳤다. (ㄱ)이면 그 범위의 옛 commit만 예외로 올라간다. (ㄴ)이면 다시 만든 commit에 그 꼴이 없다. (ㄷ)이면 아무것도 올라가지 않는다. 앞의 글은 (ㄱ)에서 채울 수 없었다 | 선행 없음(dependencies 비어 있다): 소유자의 결정이 조건이다 | — |
| 수용 기준 14 | 2026-12-24(독립 리뷰 2차 뒤의 수정): 아직 원격에 없는 이력(줄 `unpublished-history-local-address`)은 따로 답한다 | 소유자가 답한다. 답 뒤의 일은 조정 agent | 답이 입력이다(NEEDS_APPROVAL) | — | 선행 없음(dependencies 비어 있다): 소유자의 결정이 조건이다 | — |
| 수용 기준 15 | 이미 원격에 있는 이력을 그대로 받아들인다는 답은 올리지 않은 이력을 더 올려도 된다는 답이 아니다 | 소유자가 답한다. 답 뒤의 일은 조정 agent | 답이 입력이다(NEEDS_APPROVAL) | — | 선행 없음(dependencies 비어 있다): 소유자의 결정이 조건이다 | — |
| 수용 기준 16 | 소유자가 셋 가운데 고른다: (ㄱ) 지금의 commit 그대로 새 이름의 branch로 올린다(그 꼴의 주소가 그만큼 더 공개된다) | 소유자가 답한다. 답 뒤의 일은 조정 agent | 답이 입력이다(NEEDS_APPROVAL) | (ㄱ): 막는 기준의 단 하나의 예외로 적혀 있다(수용 기준 11). BL-267의 (ㄱ) 갈래와 줄이 받는다 | 선행 없음(dependencies 비어 있다): 소유자의 결정이 조건이다 | — |
| 수용 기준 17 | (ㄴ) 저장소의 식별 정보(noreply 주소)로 commit을 다시 만들어 올린다: commit id가 바뀌므로 옛 id와 새 id의 대응표를 기록해 증거 문서가 옛 id로 가리킨 것을 잇는다 | 소유자가 답한다. 답 뒤의 일은 조정 agent | 답이 입력이다(NEEDS_APPROVAL) | (ㄴ): BL-267의 (ㄴ) 갈래와 줄이 대응표와 tree의 같음을 적는다 | 선행 없음(dependencies 비어 있다): 소유자의 결정이 조건이다 | — |
| 수용 기준 18 | (ㄷ) 올리지 않는다: 그 이력은 원격에 두지 않는다 | 소유자가 답한다. 답 뒤의 일은 조정 agent | 답이 입력이다(NEEDS_APPROVAL) | (ㄷ): BL-267의 (ㄷ) 갈래와 줄이 답과 시작점을 적는다 | 선행 없음(dependencies 비어 있다): 소유자의 결정이 조건이다 | — |
| 수용 기준 19 | 답은 범위마다 달라도 된다(P1-004B의 출처 commit이 있는 21개, P1-006의 local branch의 36개, 그 밖의 local branch) | 소유자가 답한다. 답 뒤의 일은 조정 agent | 답이 입력이다(NEEDS_APPROVAL) | — | 선행 없음(dependencies 비어 있다): 소유자의 결정이 조건이다 | — |
| 수용 기준 20 | 어느 답에서도 force push는 하지 않는다 | 소유자가 답한다. 답 뒤의 일은 조정 agent | 답이 입력이다(NEEDS_APPROVAL) | 예: 어느 답에서도 | 선행 없음(dependencies 비어 있다): 소유자의 결정이 조건이다 | — |
| 수용 기준 21 | 답이 범위마다 기록되어 있다 | 소유자가 답한다. 답 뒤의 일은 조정 agent | 답이 입력이다(NEEDS_APPROVAL) | 예: 범위마다 | 선행 없음(dependencies 비어 있다): 소유자의 결정이 조건이다 | — |
| 수용 기준 22 | 그 답에 따라 하는 일 가운데 P1-004B의 출처 commit이 있는 21개의 것은 BL-267의 일이다: 그 항목이 답의 갈래대로 끝내고, 이 항목이 닫히는 것은 그것이 끝나기를 기다리지 않는다(BL-267이 이… | BL-267(21개의 범위) | 아니다: BL-267은 BLOCKED다 | 예: BL-267의 갈래 셋 | BL-267이 이 항목의 답을 기다린다(BL-267의 dependencies). 이 항목은 BL-267을 기다리지 않는다: 3차 뒤에 고쳤다(앞의 글은 서로를 기다렸다) | 지는 쪽을 가름 |
| 수용 기준 23 | 거꾸로가 아니다) | 소유자가 답한다. 답 뒤의 일은 조정 agent | 답이 입력이다(NEEDS_APPROVAL) | — | 선행 없음(dependencies 비어 있다): 소유자의 결정이 조건이다 | — |
| 수용 기준 24 | 다른 범위(P1-006의 local branch의 36개, 그 밖의 local branch)에 대해 답에 따라 한 일은 이 항목에 기록되어 있다: (ㄱ)이면 올린 ref의 이름, (ㄴ)이면 올린 ref의 이름과 옛 … | 이 항목(조정 agent가 Machine A에서) | 답 뒤에: 그 이력은 Machine A의 local branch에만 있다 | 예: 답마다 적을 것이 있다 | 선행 없음(dependencies 비어 있다): 소유자의 결정이 조건이다 | 지는 쪽을 가름 |
| 수용 기준 25 | 올리는 것은 그 이력이 있는 개발 장비(Machine A)에서 조정 agent가 한다 | 소유자가 답한다. 답 뒤의 일은 조정 agent | 답이 입력이다(NEEDS_APPROVAL) | — | 선행 없음(dependencies 비어 있다): 소유자의 결정이 조건이다 | — |
| 수용 기준 26 | 답이 기록되기 전에는 어느 범위의 것도 올리지 않는다 | 소유자가 답한다. 답 뒤의 일은 조정 agent | 답이 입력이다(NEEDS_APPROVAL) | 예: 어느 답에서도 | 선행 없음(dependencies 비어 있다): 소유자의 결정이 조건이다 | — |
| 수용 기준 27 | 2026-12-25(독립 리뷰 5차 뒤의 수정): 옮겨 실은 글 "새 commit은 noreply 주소로만 만든다"는 위의 막는 기준보다 넓고, 글자 그대로 이 항목의 기준이다: 위의 문장들이 그것을 좁히지 않는다 | commit을 만드는 모든 agent(결정 없이 한다) | 예: 원격의 ref와, commit을 만든 장비의 저장소에서 `git log --format`으로 잰다(주소는 출력하지 않는다) | 따로 읽었다(5차 뒤). 어느 답에서도 같다: 물음의 답은 이미 있는 이력을 올릴지를 정하고, 새로 만드는 commit의 기준은 답을 기다리지 않는다 | 선행 없음(dependencies 비어 있다): 소유자의 결정이 조건이다 | 5차: 실은 글에 맞춤 |
| 수용 기준 28 | 넓은 곳은 둘이다 | commit을 만드는 모든 agent(결정 없이 한다) | 위 줄에 딸린 문장이다 | 따로 읽었다(5차 뒤). 어느 답에서도 같다: 물음의 답은 이미 있는 이력을 올릴지를 정하고, 새로 만드는 commit의 기준은 답을 기다리지 않는다 | 선행 없음(dependencies 비어 있다): 소유자의 결정이 조건이다 | — |
| 수용 기준 29 | 첫째, 그 글은 만드는 것을 잰다: 다른 주소로 만든 작업 중의 commit은 올리지 않고 다시 만들었어도 그 글을 어긴 commit이다 | commit을 만드는 모든 agent(결정 없이 한다) | 아는 경우 둘(note): 0cc14e8(올라갔다), P1-001E의 다시 만들기 전의 commit 일곱(올라가지 않았다) | 따로 읽었다(5차 뒤). 어느 답에서도 같다: 물음의 답은 이미 있는 이력을 올릴지를 정하고, 새로 만드는 commit의 기준은 답을 기다리지 않는다 | 선행 없음(dependencies 비어 있다): 소유자의 결정이 조건이다 | — |
| 수용 기준 30 | 첫 push에 앞서 다시 만드는 것은 그 commit을 공개하지 않게 하는 조치이고 그 글을 채운 것이 아니다: 그런 commit이 있었으면 그 수와 한 조치를 같은 명령으로 잰 기록에 적는다(주소는 적지 않는다) | commit을 만드는 모든 agent(결정 없이 한다) | 예: 수와 조치를 적는다. 올리지 않은 commit은 그것이 있는 장비의 저장소에서만 셀 수 있다(그 일곱은 Machine A의 local branch에 있다) | 따로 읽었다(5차 뒤). 어느 답에서도 같다: 물음의 답은 이미 있는 이력을 올릴지를 정하고, 새로 만드는 commit의 기준은 답을 기다리지 않는다 | 선행 없음(dependencies 비어 있다): 소유자의 결정이 조건이다 | — |
| 수용 기준 31 | 둘째, 그 글은 noreply 주소를 요구한다: 2026-12-24 뒤에 만들어 원격에 올라간 commit의 작성자와 commit한 이의 주소는 그 꼴이 아니라는 것으로는 모자라고 noreply 주소다(저장소의 식별… | commit을 만드는 모든 agent(결정 없이 한다) | 예(원격의 ref). 5차 뒤에 잰 것: commit한 날짜가 2026-12-24부터인 169개 가운데 저장소의 noreply 주소 162, GitHub이 merge commit에 적는 noreply 주소 6, 그 꼴 1(0cc14e8), 다른 주소 0 | 따로 읽었다(5차 뒤). 어느 답에서도 같다: 물음의 답은 이미 있는 이력을 올릴지를 정하고, 새로 만드는 commit의 기준은 답을 기다리지 않는다 | 선행 없음(dependencies 비어 있다): 소유자의 결정이 조건이다 | — |
| 수용 기준 32 | (ㄱ)으로 답한 범위의 옛 commit은 새로 만든 것이 아니다: 위의 단 하나의 예외 그대로다 | commit을 만드는 모든 agent(결정 없이 한다) | 예: 수용 기준 12의 예외 그대로다 | (ㄱ)이면 그 범위의 옛 commit만 예외다. (ㄴ)·(ㄷ)이면 예외가 없다 | 선행 없음(dependencies 비어 있다): 소유자의 결정이 조건이다 | — |
| 수용 기준 33 | 승인 구분, 물음과 대안 셋, 답이 기록되기까지 어느 범위의 것도 올리지 않는다는 것은 그대로다 | 소유자가 답한다. 답 뒤의 일은 조정 agent | 답이 입력이다(NEEDS_APPROVAL) | 예: 어느 답에서도 | 선행 없음(dependencies 비어 있다): 소유자의 결정이 조건이다 | — |
| 수용 기준 34 | 2026-12-25(독립 리뷰 6차 뒤의 수정): 위의 "2026-12-24 뒤에 만든 commit"과 "2026-12-24 뒤에 만들어 원격에 올라간 commit"은 그 날 잰 277개(줄 `commit-ident… | 이 항목을 닫는 쪽(소유자의 답 뒤) | 예: 원격의 ref에서 `git log --format`으로 센다(주소는 출력하지 않는다). 2026-12-25에 다시 세었다: 그 꼴의 주소를 가진 것은 277개이고 0cc14e8이 그 안에 있다 | 어느 답에서도: 기준이 세는 것은 그 277개의 뒤에 만든 commit이다. 0cc14e8은 이미 원격에 있는 이력의 범위이고 그 범위의 답이 덮는다 | 선행 없음 | 6차: 모집단을 적음 |
| 수용 기준 35 | 그 commit은 이미 원격에 있는 이력의 범위에 들고 그 범위에 대한 소유자의 답이 그것을 덮는다 | 이 항목을 닫는 쪽(소유자의 답 뒤) | 예: 원격의 ref에서 `git log --format`으로 센다(주소는 출력하지 않는다). 2026-12-25에 다시 세었다: 그 꼴의 주소를 가진 것은 277개이고 0cc14e8이 그 안에 있다 | 어느 답에서도: 기준이 세는 것은 그 277개의 뒤에 만든 commit이다. 0cc14e8은 이미 원격에 있는 이력의 범위이고 그 범위의 답이 덮는다 | 선행 없음 | 6차: 모집단을 적음 |
| 수용 기준 36 | note의 다시 잰 수(그 꼴의 주소 1개)는 commit한 날짜가 2026-12-24부터인 commit을 세어 그 하나를 넣은 것이다: 277개의 뒤에 만든 것만 세면 0개다. | 이 항목을 닫는 쪽(소유자의 답 뒤) | 예: 원격의 ref에서 `git log --format`으로 센다(주소는 출력하지 않는다). 2026-12-25에 다시 세었다: 그 꼴의 주소를 가진 것은 277개이고 0cc14e8이 그 안에 있다 | 어느 답에서도: 기준이 세는 것은 그 277개의 뒤에 만든 commit이다. 0cc14e8은 이미 원격에 있는 이력의 범위이고 그 범위의 답이 덮는다 | 선행 없음 | 6차: 모집단을 적음 |
| 옮겨 실은 글 `p1-001c-unmasked-paths-branch`(남은 구절) | 소유자가 그대로 둔다고 정하거나, merge된 agent/P1-001C-1 branch를 지우고 남는 범위를 기록한다 | 소유자가 답한다. 답 뒤의 일은 조정 agent | 답이 입력이다(NEEDS_APPROVAL) | 예: 두 갈래를 글이 든다 | 선행 없음(dependencies 비어 있다): 소유자의 결정이 조건이다 | — |
| 옮겨 실은 글 `gate-row-evidence-home-paths`(남은 구절) | 증거의 절대 home 경로가 `<home>` 꼴로 바뀌고 `grep -rl '<home directory>/' context/evidence`가 비어 있다 | 소유자가 답한다. 답 뒤의 일은 조정 agent | 답이 입력이다(NEEDS_APPROVAL) | 가린다는 답일 때의 기준이다(수용 기준 3). 다른 답이면 그 답을 근거로 적는 것으로 끝난다 | 선행 없음(dependencies 비어 있다): 소유자의 결정이 조건이다 | — |
| 옮겨 실은 글 `author-email-in-pushed-commits`(남은 구절) | 새 commit은 noreply 주소로만 만든다. 옛 기록은 받아들인 것으로 적혀 있다 | commit을 만드는 모든 agent. "옛 기록"은 소유자의 답 | 답이 입력이다(NEEDS_APPROVAL) | 4차 뒤의 이 줄은 "새로 만드는 commit의 기준(수용 기준 8–12)과 같은 말이다"라고 적었다: 틀렸다(독립 리뷰 5차의 Codex CLI). 이 글이 두 곳에서 넓다: 만드는 것을 재고, noreply 주소를 요구한다. 5차 뒤에 수용 기준 27–33이 이 글을 글자 그대로 기준으로 적었다: 좁히지 않았고 둘은 이제 한 기준이다. (ㄱ)으로 올리는 옛 commit은 새로 만드는 것이 아니다 | 선행 없음(dependencies 비어 있다): 소유자의 결정이 조건이다 | 5차: 실은 글에 맞춤 |
| 줄 `p1-001c-unmasked-paths-branch` | P1-001C branch의 앞선 commit에 home 경로(계정 이름)가 든 증거 파일이 남아 있다 | 소유자가 답한다. 답 뒤의 일은 조정 agent | 답이 입력이다(NEEDS_APPROVAL) | — | 선행 없음(dependencies 비어 있다): 소유자의 결정이 조건이다 | — |
| 줄 `gate-row-evidence-home-paths` | 증거 파일에 home directory의 절대 경로가 남아 있다(초안: 22개 파일, main에서 세면 30개) | 소유자가 답한다. 답 뒤의 일은 조정 agent | 답이 입력이다(NEEDS_APPROVAL) | — | 선행 없음(dependencies 비어 있다): 소유자의 결정이 조건이다 | — |
| 줄 `author-email-in-pushed-commits` | push한 commit의 작성자 e-mail에 local 이름이 들어 있다(받아들임) | 소유자가 답한다. 답 뒤의 일은 조정 agent | 답이 입력이다(NEEDS_APPROVAL) | — | 선행 없음(dependencies 비어 있다): 소유자의 결정이 조건이다 | — |
| 줄 `commit-identity-local-address` | 원격 branch에서 닿는 commit 277개(작성자·commit한 이의 주소 554개)가 `<local 계정>@<장비 host 이름>.local` 꼴의 주소를 갖는다: main에는 첫 commit 하나, 나머지는… | 소유자가 답한다. 답 뒤의 일은 조정 agent | 답이 입력이다(NEEDS_APPROVAL) | — | 선행 없음(dependencies 비어 있다): 소유자의 결정이 조건이다 | — |
| 줄 `unpublished-history-local-address` | 아직 원격에 없는 commit의 작성자·commit한 이의 주소가 `<local 계정>@<장비 host 이름>.local` 꼴이다(2026-12-24, Machine A의 저장소): agent/P1-004B-1의 `… | 소유자가 답한다. 답 뒤의 일은 조정 agent | 답이 입력이다(NEEDS_APPROVAL) | (ㄱ)·(ㄴ)·(ㄷ): 수용 기준 15–17 | 선행 없음(dependencies 비어 있다): 소유자의 결정이 조건이다 | — |
| 순서를 적은 말(`description`, OPS-014) | 2026-12-24(OPS-014, 독립 리뷰 2차 뒤): 아직 원격에 없는 이력에도 같은 꼴의 주소가 있다(줄 `unpublished-hi | — | — | — | note의 날짜 표시다 | — |
| 순서를 적은 말(`acceptance_criteria`, BL-267) | 답의 갈래대로 끝내고, 이 항목이 닫히는 것은 그것이 끝나기를 기다리지 않는다(BL-267이 이 항목의 답을 기다린다 | — | — | — | dependencies에 없다. 읽은 것: 거꾸로다: 그 task나 항목이 이 항목(의 답·결과)을 기다린다. 이 항목이 선행이다 | — |
| 순서를 적은 말(`note`, OPS-014) | 2026-12-24(OPS-014, 독립 리뷰 2차 뒤): 이 물음에 아직 원격에 없는 이력을 더했다(독립 리뷰 2차의 Codex CLI M | — | — | — | note의 날짜 표시다 | — |
| 순서를 적은 말(`note`, BL-267) | (2) 끝 문장이 이 항목의 완료를 BL-267의 완료에 걸고 있었다: BL-267은 이 항목의 답을 기다리므로 두 항목이 서로를 기다리는 글이 된다 | — | — | — | dependencies에 없다. 읽은 것: 거꾸로다: 그 task나 항목이 이 항목(의 답·결과)을 기다린다. 이 항목이 선행이다 | — |

## BL-267 — BLOCKED, `no`, task 없음, 목표 P2

P1-004B의 리뷰받은 head와 제안 task의 출처 commit을 원격에 두는 것: 그 commit들의 주소가 BL-055가 묻는 꼴이어서, 아직 원격에 없는 이력을 어떻게 할지에 대한 그 답을 기다린다

dependencies: 2개 — BL-055(그 항목의 물음 가운데 "아직 원격에 없는 이력"의 답: 그대로 올린다, 다시 만들어 올린다, 올리지 않는다 가운… / 그 commit들은 개발 장비(Machine A)의 저장소의 올리지 않은 local branch agent/P1-004B-1에…

| 어디 | 글 | 지는 쪽 | 닿는 입력으로 그 task의 범위에서 | 허락된 답마다 | 선행과 dependencies | 이 수정에서 |
|---|---|---|---|---|---|---|
| 수용 기준 1 | BL-055의 물음 가운데 아직 원격에 없는 이력의 답에 따라 셋 가운데 하나로 끝난다 | 조정 agent(Machine A의 저장소에서: 작성 agent는 push하지 않는다) | 아니다: 그 commit들이 Machine A의 local branch에만 있다(BLOCKED) | (ㄱ)·(ㄴ)·(ㄷ)마다 글이 있다 | BL-055의 답: dependencies에 있다 | — |
| 수용 기준 2 | (ㄱ) 그대로 올린다는 답이면: 076edb9와 그 조상 0e1121b·cef4515·003687c·2702c8a가 원격의 ref에서 닿고, 증거 README(context/evidence/P1-004B/README… | 조정 agent(Machine A의 저장소에서: 작성 agent는 push하지 않는다) | 아니다: 그 commit들이 Machine A의 local branch에만 있다(BLOCKED) | (ㄱ)에만 걸린다 | BL-055의 답: dependencies에 있다 | — |
| 수용 기준 3 | 새 이름의 branch로 올린다(같은 이름은 갈라져 있어 force push가 된다: 하지 않는다) | 조정 agent(Machine A의 저장소에서: 작성 agent는 push하지 않는다) | 아니다: 그 commit들이 Machine A의 local branch에만 있다(BLOCKED) | (ㄱ)에만 걸린다 | BL-055의 답: dependencies에 있다 | — |
| 수용 기준 4 | (ㄴ) 다시 만들어 올린다는 답이면: 저장소의 식별 정보로 다시 만든 commit들이 새 이름의 branch로 원격의 ref에서 닿고, 증거 README가 그 ref의 이름과 다섯 commit(076edb9, 0e1… | 조정 agent(Machine A의 저장소에서: 작성 agent는 push하지 않는다) | 아니다: 그 commit들이 Machine A의 local branch에만 있다(BLOCKED) | (ㄴ)에만 걸린다 | BL-055의 답: dependencies에 있다 | — |
| 수용 기준 5 | 옛 id를 적은 기록(그 증거 README, 그 commit에서 code를 가져오는 제안 task 셋의 기록, BL-121의 글)은 그 표를 가리킨다 | 조정 agent(Machine A의 저장소에서: 작성 agent는 push하지 않는다) | 아니다: 그 commit들이 Machine A의 local branch에만 있다(BLOCKED) | (ㄴ)에만 걸린다. "제안 task 셋"은 P1-004F·G·H다(줄과 note에 적었다. 수용 기준에 id를 적지 않은 까닭: note) | BL-055의 답: dependencies에 있다 | — |
| 수용 기준 6 | 올린 commit의 작성자와 commit한 이의 주소는 저장소의 noreply 주소다 | 조정 agent(Machine A의 저장소에서: 작성 agent는 push하지 않는다) | 아니다: 그 commit들이 Machine A의 local branch에만 있다(BLOCKED) | (ㄴ)에만 걸린다 | BL-055의 답: dependencies에 있다 | — |
| 수용 기준 7 | (ㄷ) 올리지 않는다는 답이면: 증거 README가 그 답과 그 commit들이 원격에 없다는 것을 적고, 제안 task 셋의 기록이 그 code를 그 commit에서 가져오지 않는다는 것과 무엇에서 시작하는지를 적… | 조정 agent(Machine A의 저장소에서: 작성 agent는 push하지 않는다) | 아니다: 그 commit들이 Machine A의 local branch에만 있다(BLOCKED) | (ㄷ)에만 걸린다 | BL-055의 답: dependencies에 있다 | — |
| 수용 기준 8 | 어느 갈래에서도 force push는 하지 않는다 | 조정 agent(Machine A의 저장소에서: 작성 agent는 push하지 않는다) | 아니다: 그 commit들이 Machine A의 local branch에만 있다(BLOCKED) | 예: 어느 갈래에서도 | BL-055의 답: dependencies에 있다 | — |
| 수용 기준 9 | 답이 기록되기 전에는 어느 갈래도 시작하지 않는다. | 조정 agent(Machine A의 저장소에서: 작성 agent는 push하지 않는다) | 아니다: 그 commit들이 Machine A의 local branch에만 있다(BLOCKED) | 예: 어느 갈래에서도 | BL-055의 답: dependencies에 있다 | — |
| 줄 `p1-004b-history-outside-remote / 출처 commit과 리뷰받은 head를 원격에` | 소유자가 BL-055의 "아직 원격에 없는 이력"에 답한 갈래대로 한다(수용 기준의 셋과 같다). (ㄱ) 그대로 올린다는 답이면: 076edb9와 그 조상 넷(0e1121b·cef4515·003687c·2702c8a… | 조정 agent(Machine A의 저장소에서: 작성 agent는 push하지 않는다) | 아니다: 그 commit들이 Machine A의 local branch에만 있다(BLOCKED) | 예, 3차 뒤에 고쳤다: 줄이 갈래 셋을 적는다. 앞의 글("다섯 commit을 새 이름의 branch로 원격에 둔다")은 (ㄴ)과 (ㄷ)에서 채울 수 없었다 | BL-055의 답: dependencies에 있다 | 조건이 붙음 |
| 순서를 적은 말(`title`, BL-055) | 제안 task의 출처 commit을 원격에 두는 것: 그 commit들의 주소가 BL-055가 묻는 꼴이어서, 아직 원격에 없는 이력을 어떻게 할지에 대한 그 답을 기다린다 | — | — | — | dependencies에 있다 | — |
| 순서를 적은 말(`description`, BL-055) | -12-24 뒤에 원격에 올라간 commit에 그 꼴의 주소가 없다"로 적었다: BL-055의 그 글이 3차 뒤에 바뀌었다) | — | — | — | dependencies에 있다 | — |
| 순서를 적은 말(`description`, OPS-014) | 2026-12-24(OPS-014, 독립 리뷰 2차 뒤): 기다리는 것은 BL-055의 물음 가운데 "아직 원격에 없는 이력"의 답이다(그 | — | — | — | note의 날짜 표시다 | — |
| 순서를 적은 말(`target_milestone`, BL-055) | BL-055의 답(아직 원격에 없는 이력) 뒤, P1-004F·G·H가 시작하기 전 | — | — | — | dependencies에 있다 | — |
| 순서를 적은 말(`activation_condition`, BL-055) | BL-055의 물음 가운데 아직 원격에 없는 이력의 답 뒤 | — | — | — | dependencies에 있다 | — |
| 순서를 적은 말(`acceptance_criteria`, BL-055) | BL-055의 물음 가운데 아직 원격에 없는 이력의 답에 따라 셋 가운데 하나로 끝난다 | — | — | — | dependencies에 있다 | — |
| 순서를 적은 말(`deferral_reason`, BL-055) | 그 commit들의 주소가 BL-055가 묻는 꼴이어서 원격에 두는 일이 그 항목(목표 P2)의 답을 기다린다: 목표가 P1인 항목 안에서는 채울 | — | — | — | dependencies에 있다 | — |
| 순서를 적은 말(`note`, OPS-014) | 2026-12-24(OPS-014, 독립 리뷰 1차 뒤): BL-123에서 나눴다 | — | — | — | note의 날짜 표시다 | — |
| 순서를 적은 말(`note`, BL-055) | 나눈 까닭: 이 구절은 BL-055(목표 P2)의 답을 기다려서 목표가 P1인 BL-123 안에서 채울 수 없다(ADR-036 적용 세부 12 | — | — | — | dependencies에 있다 | — |
| 순서를 적은 말(`note`, BL-123) | 나눈 까닭: 이 구절은 BL-055(목표 P2)의 답을 기다려서 목표가 P1인 BL-123 안에서 채울 수 없다(ADR-036 적용 세부 12 (나)·(다), registry 규칙 13) | — | — | — | dependencies에 없다. 읽은 것: 나누거나 옮기거나 고친 일의 기록이다(앞의 글을 따온 것 포함): 지금의 순서가 아니다 | — |
| 순서를 적은 말(`note`, OPS-010) | task P1-004F·G·H의 depends_on(OPS-010)은 이 구절이 BL-123에 있던 때에 적은 것이다(1차 뒤에는 그대로 두었고 2차 뒤에 고쳤다: 아래) | — | — | — | dependencies에 없다. 읽은 것: 나누거나 옮기거나 고친 일의 기록이다(앞의 글을 따온 것 포함): 지금의 순서가 아니다 | — |
| 순서를 적은 말(`note`, P1-004F) | , BL-120, BL-121, BL-122의 dependencies와 task P1-004F·G·H의 blocked_on. 이 항목이 끝나면 그 넷을 다시 가르고 그 task들의 blocked_on을 | — | — | — | dependencies에 없다. 읽은 것: 거꾸로다: 그 task나 항목이 이 항목(의 답·결과)을 기다린다. 이 항목이 선행이다 | — |

## BL-091 — READY, `merge`, task OPS-010, 목표 P1

열린 low — 문서와 증거의 문장 (P1-002B, P1-004B, P1-004C, P1-006, OPS-006: "merge 뒤의 문서 commit에서 고친다"고 한 것 포함)

dependencies: 없다

| 어디 | 글 | 지는 쪽 | 닿는 입력으로 그 task의 범위에서 | 허락된 답마다 | 선행과 dependencies | 이 수정에서 |
|---|---|---|---|---|---|---|
| 수용 기준 1 | 묶음의 문장마다 고쳐져 있다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 수용 기준 2 | 승인된 ADR의 글에서는 낡은 문장을 사실에 맞추는 것까지다: 결정과 한계의 뜻을 바꿔야 하는 문장은 이 항목에서 고치지 않고 BL-088의 물음에 더한 기록이 있다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | BL-088의 물음에 더하는 것은 기록이다: 그 답을 기다리지 않는다 | 선행 없음(dependencies 비어 있다) | — |
| 수용 기준 3 | `make docs-check` 통과 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 수용 기준 4 | ADR-031 한계 12가 "Linux는 CI에서 단위·통합 test가 돈다, Windows는 vet만"으로 고쳐져 있다(BL-047에서 옮겨 온 구절: 낡은 문장을 사실에 맞추는 것이고 한계의 뜻은 바꾸지 않는다) | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 수용 기준 5 | 2026-12-24(독립 리뷰 2차 뒤의 수정): 묶음의 줄 가운데 이 항목이 하지 않는 것을 갈랐다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 수용 기준 6 | (1) 다른 항목의 일: `3차 low 3`(ci-preflight.sh의 주석과 진단 문구)은 BL-082의 일이고 검증 script는 이 항목의 task가 건드리지 않는다 | BL-082 | 이 항목이 하지 않는다: 검증 script는 task OPS-010의 범위 밖이다 | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 수용 기준 7 | `새로 본 것`(context/evidence/P1-002B/README.md 3행의 "(제안, 사용자 승인 전)")은 BL-037의 줄이다 | BL-037 | 이 항목이 하지 않는다 | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 수용 기준 8 | (2) 읽을 것이 저장소와 원격의 ref에 없는 줄: `A-L10`, `A7`, `A8`은 BL-268로 나눴다 | BL-268 | 아니다: 읽을 보고서가 저장소에 없다(그래서 나눴다) | 소유자의 대안이 없다 | BL-268의 dependencies에 BL-123 | — |
| 수용 기준 9 | (3) main이 이미 채웠거나 닫힌 줄은 다시 하지 않고 확인해 적는다: `3차 low 2`, `merge low`의 첫 줄, `기록 low`의 둘째 줄(ADR-028의 상태 줄이 든 원문은 main에 있다), `… | main에서 끝났거나 닫혔다: 확인해 적는다 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 수용 기준 10 | (4) evals/CASES.json의 줄 둘(`AT-002 remaining`, `AT-028 remaining`)은 같은 task의 BL-010이 고치는 문장과 같다: 한 번 고치고 두 항목의 수용 기준을 함께 … | task OPS-010(BL-010과 한 번에) | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 수용 기준 11 | 남은 줄이 이 항목의 일이다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 수용 기준 12 | 2026-12-24(독립 리뷰 3차 뒤의 수정): 옮겨 실은 후보의 글을 위에 가른 줄에 맞췄다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 수용 기준 13 | P1-004B의 후보의 글 가운데 증거 README가 출처를 맞게 적는다는 몫(`A-L10`)은 BL-268의 것이고, 의존성의 표현이 맞다는 몫(`C-1`)은 이 항목에 남는다 | `A-L10`의 몫은 BL-268, `C-1`의 몫은 이 항목 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 수용 기준 14 | P1-004C의 후보의 글 가운데 열린 문장이 사실과 맞는다는 구절과 P1-002B의 후보의 글("아래 열린 항목이 고쳐져 있다")은 위에 가른 줄을 뺀 남은 줄에만 걸린다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 수용 기준 15 | `A-L11`과 `A-L12`는 `A-L10`과 같은 리뷰 보고서의 줄이나, 한 줄의 요약과 그 문장과 대어 볼 code가 tree에 있어 이 항목이 한다 | task OPS-010 | 예: 요약, 그 문장, 대어 볼 code가 tree에 있다 | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 수용 기준 16 | 고치다가 그 보고서 없이는 무엇을 고칠지 정할 수 없는 줄이 나오면 그 줄은 지어내서 고치지 않는다: BL-268로 옮기고 그 옮김을 registry에 적는다. | 그 경우의 줄은 BL-268 | 그 보고서 없이 정할 수 없는 줄이 나오면 지어내지 않고 옮긴다(3차 뒤에 적었다) | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | 조건이 붙음 |
| 옮겨 실은 글 `p1-002b-open-lows-docs`의 옮긴 구절 → 바뀐 글 | 아래 열린 항목이 고쳐져 있다. | 줄마다: `3차 low 3`은 BL-082, `새로 본 것`은 BL-037, 나머지는 이 항목 | 남은 줄은 예. 두 줄은 이 항목이 하지 않는다 | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | 지는 쪽을 가름 |
| 옮겨 실은 글 `p1-004b-open-lows-docs`(남은 구절) | runbook과 한계 24의 글이 code가 실제로 확인하는 것만 말하고, 와 의존성의 표현이 맞다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 옮겨 실은 글 `p1-004b-open-lows-docs`의 옮긴 구절 → BL-268 | 증거 README의 출처 | BL-268(3차 뒤에 옮긴 기록을 더했다: 앞에는 기록 없이 이 항목에 남아 있었다) | 아니다: 보고서가 저장소에 없다. BL-268은 BLOCKED다 | BL-268의 두 갈래 | BL-268의 dependencies에 BL-123 | 지는 쪽이 바뀜 |
| 옮겨 실은 글 `p1-004c-open-lows-docs`(남은 구절) | 열린 low 표에 B-L19의 code 문장이 있다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 옮겨 실은 글 `p1-004c-open-lows-docs`의 옮긴 구절 → BL-268 | members의 열린 문장이 지금의 사실과 맞고 | `A7`·`A8`의 몫은 BL-268(3차 뒤에 옮긴 기록을 더했다), 나머지 줄은 이 항목 | `A7`·`A8`: 아니다(보고서가 없다). 나머지 줄: 예 | BL-268의 두 갈래 | BL-268의 dependencies에 BL-123 | 지는 쪽이 바뀜 |
| 옮겨 실은 글 `ops006-open-lows-adr029-text`(남은 구절) | 여섯 문장이 고쳐지고 같은 reviewer가 닫았다고 PR에 적힌다 | task OPS-010 | 예: 문장은 tree에 있다. "같은 reviewer가 닫았다"는 그 task의 독립 리뷰에서 채운다 | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 옮겨 실은 글 `p1-006-records-not-covered-by-pr37`(남은 구절) | AT-002·AT-028의 remaining이 hosted CI의 run과 P1-GATE의 실기 실행을 가리키며 정말 남은 것만 적는다. make docs-check가 통과한다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 옮겨 실은 글 `p1-006-records-not-covered-by-pr37`의 옮긴 구절 → main에서 끝남 | ADR-025 머리줄에 승인 일자와 근거(지시 9의 3절, PR #34)가 있고 | main에서 끝났다(PR #49) | 예(tree) | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `p1-002b-open-lows-docs` | P1-002B 열린 low — 문서와 증거 (PR #28) | — | 묶음의 이름 줄이다: 아래 줄들이 일이다 | — | — | — |
| 줄 `p1-002b-open-lows-docs / 3차 low 1` | serve_warning_count50.txt의 세는 명령이 그대로는 돌지 않는다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `p1-002b-open-lows-docs / 3차 low 2` | 증거 README가 test가 'listen에 성공한 것'을 본다고 적는다 | main에서 끝났거나 닫혔다: 그 task가 확인해 적는다 | 예(tree) | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `p1-002b-open-lows-docs / 3차 low 3` | ci-preflight.sh의 주석과 진단 문구 | BL-082(그 항목이 자기 줄로 든다) | 이 항목이 하지 않는다고 수용 기준에 적혀 있다 | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `p1-002b-open-lows-docs / 3차 low 4` | ADR-028:96의 표현 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `p1-002b-open-lows-docs / merge low` | ACTIVE_TASKS의 P1-004A·D·E가 IN_REVIEW, P1-002B base_sha가 e996a77 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `p1-002b-open-lows-docs / merge low` | HANDOFF '이 PR은 P1-002B의 절만 고쳤다', 절을 '아래'라고 가리킴 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `p1-002b-open-lows-docs / 기록 low` | 증거 README의 색인에 merge_90ec39f.txt가 없다 | main에서 끝났거나 닫혔다: 그 task가 확인해 적는다 | 예(tree) | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `p1-002b-open-lows-docs / 기록 low` | ADR-028 상태 줄이 승인 원문이 PR #27로 들어온다고 적는다 | main에서 끝났거나 닫혔다: 그 task가 확인해 적는다 | 예(tree) | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `p1-002b-open-lows-docs / 새로 본 것` | 증거 README:3이 'ADR-028 (제안, 사용자 승인 전)' | BL-037(그 항목이 자기 줄로 든다) | 이 항목이 하지 않는다고 수용 기준에 적혀 있다 | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `p1-004b-open-lows-docs` | P1-004B의 열린 low: 문서와 증거 (A-L10, A-L11, A-L12, C-1) | — | 묶음의 이름 줄이다: 아래 줄들이 일이다 | — | — | — |
| 줄 `p1-004b-open-lows-docs / A-L11` | runbook이 head_missing·commit_missing이 확인해 주는 것을 넘치게 적는다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `p1-004b-open-lows-docs / A-L12` | 한계 24가 fingerprint runbook의 안전장치를 넘치게 적는다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `p1-004b-open-lows-docs / C-1` | task 기록이 OpenTelemetry를 '승인된 ADR에 없는 새 의존성'이라 적는다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `p1-004c-open-lows-docs` | P1-004C 열린 low — 문서(RECOVERY.md, ADR-026, 증거 README) | — | 묶음의 이름 줄이다: 아래 줄들이 일이다 | — | — | — |
| 줄 `p1-004c-open-lows-docs / N2 (새 문맥 reviewer, 6dd8947..0d001d1, low)` | RECOVERY.md가 'CI와 같이 GOFLAGS=-timeout=20m'이라고 한다 | main에서 끝났거나 닫혔다: 그 task가 확인해 적는다 | 예(tree) | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `p1-004c-open-lows-docs / N1 (두 reviewer, low)` | ADR-026이 runbook이 PASS 줄을 읽는다고 하나 RECOVERY.md에 그 말이 없다 | main에서 끝났거나 닫혔다: 그 task가 확인해 적는다 | 예(tree) | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `p1-004c-open-lows-docs / L1의 나머지 (Codex, low)` | ACTIVE_TASKS의 base 설명 | main에서 끝났거나 닫혔다: 그 task가 확인해 적는다 | 예(tree) | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `p1-004c-open-lows-docs / A16 = M-1 (Codex·새 문맥, 0c15eaa..abb23fd, low)` | 증거가 B-L19를 '고침(문서)'으로만 적고 code 문장이 열려 있다고 표에 적지 않았다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `p1-004c-open-lows-docs / B-L20 (Codex, low)` | runbook이 GIT_CONFIG_*만 비우라고 한다: GIT_DIR이 있으면 저장소 밖에서도 include가 처리된다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `p1-004c-open-lows-docs / A10 (Codex 8차 Part A, low)` | ADR 한계 10이 실패의 결과가 둘이라고 한다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `p1-004c-open-lows-docs / A11 (Codex 8차 Part A, low)` | 6단계가 PGSERVICE 거부를 실제보다 크게 적는다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `ops006-open-lows-adr029-text` | OPS-006 열린 low — ADR-029 한계 8·10과 감사 문서의 문장 (merge 뒤의 문서 commit에서 고친다고 한 여섯) | — | 묶음의 이름 줄이다: 아래 줄들이 일이다 | — | — | — |
| 줄 `ops006-open-lows-adr029-text / A14-L1` | 한계 8의 'zero-width 문자는 거부': Python이 출력되는 글자로 보는 보이지 않는 문자가 있다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `ops006-open-lows-adr029-text / A14-L2` | 'U+0080–U+009F를 통과시켰다'에서 U+0085는 빠진다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `ops006-open-lows-adr029-text / A14-L3` | 한계 10이 실행기가 stderr를 strip한 뒤 마지막 줄을 본다는 것을 적지 않는다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `ops006-open-lows-adr029-text / A14-L4` | 옛 감사 문서의 '그 전 commit'이 어느 commit인지 모호하다(16f1391) | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `ops006-open-lows-adr029-text / A14-L5` | 증거 파일 첫 줄의 '열다섯과 셋'이 정의가 바뀐 변형의 수와 다르다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `ops006-open-lows-adr029-text / B14-L1` | ZWJ·ZWNJ나 새 Unicode 문자의 branch 이름이 있으면 감사 전체가 exit 2로 멈춘다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `p1-006-records-not-covered-by-pr37` | PR #37이 다루지 않는 P1-006의 낡은 기록: ADR-025의 "제안이다", AT-002·AT-028의 remaining | — | 묶음의 이름 줄이다: 아래 줄들이 일이다 | — | — | — |
| 줄 `p1-006-records-not-covered-by-pr37 / ADR-025 3행` | "제안이다"가 승인·merge 뒤에도 그대로다 | main에서 끝났거나 닫혔다: 그 task가 확인해 적는다 | 예(tree) | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `p1-006-records-not-covered-by-pr37 / AT-002 remaining` | self-hosted CI와 2대 검증 "대기" | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `p1-006-records-not-covered-by-pr37 / AT-028 remaining` | "이 branch의 최신 commit에서 CI의 Linux amd64 실행 확인" | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 순서를 적은 말(`title`, P1-002B) | 열린 low — 문서와 증거의 문장 (P1-002B, P1-004B, P1-004C, P1-006, OPS-006: "merge 뒤의 문서 commit에서 고 | — | — | — | 끝난 task다(DONE) | — |
| 순서를 적은 말(`title`, P1-004B) | 열린 low — 문서와 증거의 문장 (P1-002B, P1-004B, P1-004C, P1-006, OPS-006: "merge 뒤의 문서 commit에서 고친다"고 한 것 | — | — | — | 끝난 task다(DONE) | — |
| 순서를 적은 말(`title`, P1-004C) | 열린 low — 문서와 증거의 문장 (P1-002B, P1-004B, P1-004C, P1-006, OPS-006: "merge 뒤의 문서 commit에서 고친다"고 한 것 포함) | — | — | — | 끝난 task다(DONE) | — |
| 순서를 적은 말(`title`, P1-006) | low — 문서와 증거의 문장 (P1-002B, P1-004B, P1-004C, P1-006, OPS-006: "merge 뒤의 문서 commit에서 고친다"고 한 것 포함) | — | — | — | 끝난 task다(DONE) | — |
| 순서를 적은 말(`title`, OPS-006) | 와 증거의 문장 (P1-002B, P1-004B, P1-004C, P1-006, OPS-006: "merge 뒤의 문서 commit에서 고친다"고 한 것 포함) | — | — | — | 끝난 task다(DONE) | — |
| 순서를 적은 말(`description`, OPS-014) | 2026-12-24(OPS-014, 독립 리뷰 1차 뒤: 지금의 main과 대조): 이 글이 "가장 눈에 띄는 것"으로 든 둘 가운데 run | — | — | — | note의 날짜 표시다 | — |
| 순서를 적은 말(`target_milestone`, OPS-009) | OPS-009(PR #48)가 main에 들어온 뒤, P1 gate의 재판정 보고 전 | — | — | — | 끝난 task다(DONE) | — |
| 순서를 적은 말(`activation_condition`, OPS-010) | 지금 할 수 있다(task OPS-010: TODO이고 선행 task OPS-009는 DONE이다) | — | — | — | 이 항목의 task다 | — |
| 순서를 적은 말(`activation_condition`, OPS-009) | 지금 할 수 있다(task OPS-010: TODO이고 선행 task OPS-009는 DONE이다) | — | — | — | 끝난 task다(DONE) | — |
| 순서를 적은 말(`note`, OPS-009) | 기다리던 것은 "OPS-009(PR #48)가 main에 들어와 DONE으로 기록되는 것" 하나였고 그것은 main b0eca3d에서 채 | — | — | — | 끝난 task다(DONE) | — |
| 순서를 적은 말(`note`, OPS-014) | 2026-12-24(OPS-014, 독립 리뷰 1차 뒤): 상태가 바뀐 항목마다 글을 지금의 main(b0eca3d)에 대어 보았다(독립 리 | — | — | — | note의 날짜 표시다 | — |
| 순서를 적은 말(`note`, OPS-010) | 물었다: 읽을 것이 작업 tree나 원격의 ref에 있는가, 그 일이 task OPS-010이 고쳐도 되는 것인가, 다른 항목의 일이거나 main에서 이미 끝난 것은 아닌가(줄마다의 결과: conte | — | — | — | 이 항목의 task다 | — |
| 순서를 적은 말(`members.gist`, OPS-006) | OPS-006 열린 low — ADR-029 한계 8·10과 감사 문서의 문장 (merge 뒤의 문서 commit에서 고 | — | — | — | 끝난 task다(DONE) | — |

## BL-268 — BLOCKED, `merge`, task 없음, 목표 P2

P1-004B·P1-004C의 열린 low 가운데 읽을 리뷰 보고서가 저장소에 없는 셋: 증거 README의 일곱째 round 출처(A-L10), ADR-026 한계 26의 fixture 비밀번호(A7), 복구 runbook 5단계의 단서 둘(A8) — 보고서 원문을 되찾은 뒤에 한다

dependencies: 1개 — BL-123(리뷰 보고서 원문의 보존: P1-004B의 여덟째 독립 리뷰(리뷰한 commit 076edb9)의 Codex CL…

| 어디 | 글 | 지는 쪽 | 닿는 입력으로 그 task의 범위에서 | 허락된 답마다 | 선행과 dependencies | 이 수정에서 |
|---|---|---|---|---|---|---|
| 수용 기준 1 | BL-123이 그 보고서를 되찾으면: 세 줄이 가리킨 문장이 보고서가 적은 것에 대어 사실에 맞게 고쳐져 있다 — context/evidence/P1-004B/README.md의 일곱째 round 검증의 출처(A-L… | 아직 task가 없다(BLOCKED): BL-123 뒤의 문서 변경 | 아니다: 두 보고서가 저장소와 원격의 ref에 없다 | 되찾음, 남아 있지 않음의 두 갈래마다 글이 있다 | BL-123: dependencies에 있다 | — |
| 수용 기준 2 | 승인된 ADR의 글에서는 낡은 문장을 사실에 맞추는 것까지다: 한계의 뜻을 바꿔야 하는 문장은 고치지 않고 BL-088의 물음에 더한 기록이 있다 | 아직 task가 없다(BLOCKED): BL-123 뒤의 문서 변경 | 아니다: 두 보고서가 저장소와 원격의 ref에 없다 | BL-088의 물음에 더하는 것은 기록이다 | BL-123: dependencies에 있다 | — |
| 수용 기준 3 | `make docs-check` 통과 | 아직 task가 없다(BLOCKED): BL-123 뒤의 문서 변경 | 아니다: 두 보고서가 저장소와 원격의 ref에 없다 | 되찾음, 남아 있지 않음의 두 갈래마다 글이 있다 | BL-123: dependencies에 있다 | — |
| 수용 기준 4 | BL-123이 그 보고서가 남아 있지 않다고 적으면: 지적의 내용을 새로 지어내지 않는다 | 아직 task가 없다(BLOCKED): BL-123 뒤의 문서 변경 | 아니다: 두 보고서가 저장소와 원격의 ref에 없다 | 남아 있지 않은 갈래 | BL-123: dependencies에 있다 | — |
| 수용 기준 5 | 되찾을 수 없다는 것을 두 증거 README(context/evidence/P1-004B/README.md, context/evidence/P1-004C/README.md)의 그 줄에 적고, 이 줄들을 닫을지는 소유… | 아직 task가 없다(BLOCKED): BL-123 뒤의 문서 변경 | 아니다: 두 보고서가 저장소와 원격의 ref에 없다 | 남아 있지 않은 갈래: 닫을지는 소유자에게 묻는다(소유자의 글 없이 닫지 않는다) | BL-123: dependencies에 있다 | — |
| 줄 `p1-004b-open-lows-docs / A-L10` | 증거 README가 일곱째 round 검증의 출처를 틀리게 적었다 | 아직 task가 없다(BLOCKED): BL-123 뒤의 문서 변경 | 아니다: 두 보고서가 저장소와 원격의 ref에 없다 | 되찾음, 남아 있지 않음의 두 갈래마다 글이 있다 | BL-123: dependencies에 있다 | — |
| 줄 `p1-004c-open-lows-docs / A7 (Codex 8차 Part A, low)` | 한계 26이 fixture의 비밀번호를 틀리게 적는다 | 아직 task가 없다(BLOCKED): BL-123 뒤의 문서 변경 | 아니다: 두 보고서가 저장소와 원격의 ref에 없다 | 되찾음, 남아 있지 않음의 두 갈래마다 글이 있다 | BL-123: dependencies에 있다 | — |
| 줄 `p1-004c-open-lows-docs / A8 (Codex 8차 Part A, low)` | 5단계의 실행 대응에 단서 둘이 필요하다 | 아직 task가 없다(BLOCKED): BL-123 뒤의 문서 변경 | 아니다: 두 보고서가 저장소와 원격의 ref에 없다 | 되찾음, 남아 있지 않음의 두 갈래마다 글이 있다 | BL-123: dependencies에 있다 | — |
| 순서를 적은 말(`deferral_reason`, BL-123) | 읽을 보고서가 저장소와 원격의 ref에 없어 BL-123이 그것을 되찾거나 없다고 적는 것을 기다린다: 그때가 언제인지를 이 항목이 정하지 못한다 | — | — | — | dependencies에 있다 | — |
| 순서를 적은 말(`deferral_reason`, BL-230) | 같은 꼴로 같은 것을 기다리는 BL-230과 같은 목표로 두었다. | — | — | — | dependencies에 없다. 읽은 것: 같은 것을 기다리는 다른 항목을 든 말이다: 서로 기다리지 않는다 | — |
| 순서를 적은 말(`note`, OPS-014) | 2026-12-24(OPS-014, 독립 리뷰 2차 뒤): BL-091에서 줄 셋을 나눴다(독립 리뷰 2차의 Codex CLI M9) | — | — | — | note의 날짜 표시다 | — |
| 순서를 적은 말(`note`, BL-230) | 같은 꼴의 앞선 항목이 BL-230이다(P1-006의 줄, 같은 BL-123을 기다린다): 수용 기준의 두 갈래를 그 항목과 같게 적었다 | — | — | — | dependencies에 없다. 읽은 것: 같은 것을 기다리는 다른 항목을 든 말이다: 서로 기다리지 않는다 | — |
| 순서를 적은 말(`note`, P1-006) | 같은 꼴의 앞선 항목이 BL-230이다(P1-006의 줄, 같은 BL-123을 기다린다): 수용 기준의 두 갈래를 그 항목과 같게 적었다 | — | — | — | 끝난 task다(DONE) | — |
| 순서를 적은 말(`note`, BL-123) | 같은 꼴의 앞선 항목이 BL-230이다(P1-006의 줄, 같은 BL-123을 기다린다): 수용 기준의 두 갈래를 그 항목과 같게 적었다 | — | — | — | dependencies에 있다 | — |

## BL-058 — READY, `merge`, task OPS-010, 목표 P1

P1-001C·D의 열린 low(문서와 기록)와, ADR-031이 승인되면 더하기로 한 문장이 ADR-013·011·024에 없다

dependencies: 없다

| 어디 | 글 | 지는 쪽 | 닿는 입력으로 그 task의 범위에서 | 허락된 답마다 | 선행과 dependencies | 이 수정에서 |
|---|---|---|---|---|---|---|
| 수용 기준 1 | ADR-013·ADR-011·ADR-024에 ADR-031 "승인받는 것" 3·4·12·13의 더할 문장이 승인된 글 그대로 들어간다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 수용 기준 2 | 글자를 바꿔야 하는 문장은 넣지 않고 승인을 다시 받는다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 글자를 바꿔야 하는 문장은 넣지 않고 승인을 다시 받는다: 그 문장은 묻는 것으로 넘어간다 | 선행 없음(dependencies 비어 있다) | — |
| 수용 기준 3 | 다른 문서의 "ADR-031(제안)"이 지워지고 묶음의 문장 low가 고쳐진다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 수용 기준 4 | `make docs-check` 통과 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 수용 기준 5 | 그 가운데 하나가 승인된 ADR-033의 근거 줄(5행)이 ADR-031을 "제안"으로 적은 낱말이다(BL-037에서 옮겨 온 줄) | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 수용 기준 6 | 승인된 ADR-033의 리뷰 기록 아래 문장(52행)이 3차의 리뷰를 "아직이다"로 적은 것과 docs/runbooks/WORKER_RENEWAL.md 7행의 "ADR-033(제안)"이 사실에 맞게 고쳐진다(BL-0… | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 수용 기준 7 | 2026-12-24(독립 리뷰 2차 뒤의 수정): 묶음의 줄 가운데 이 항목이 하지 않는 것을 갈랐다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 수용 기준 8 | `R8-L2 (code 주석)`은 code 파일(internal/enrollment의 통합 test)의 주석이어서 BL-269로 나눴다: 이 항목의 task는 문서와 기록만 고친다 | BL-269 | 이 항목이 하지 않는다: code 파일이다 | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 수용 기준 9 | `A-N29`(stress 실패의 원인)는 BL-056의 줄이다 | BL-056 | 이 항목이 하지 않는다 | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 수용 기준 10 | main이 이미 채웠거나 닫힌 줄은 다시 하지 않고 확인해 적는다: `Claude 5f52ad9 관찰`(task 기록의 tested에 그 commit의 확인이 있다), `저장하지 않은 실행`(표현을 낮춰 닫혔다), … | main에서 끝났거나 닫혔다: 확인해 적는다 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 수용 기준 11 | 승인된 ADR-031의 글을 고치는 줄(41·152·155·181·246행과 리뷰 기록의 표)은 낡거나 정밀하지 않은 낱말을 사실에 맞추는 것까지다: 결정, 한계, "승인받는 것"의 뜻을 바꿔야 하는 문장은 고치지 … | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 뜻을 바꿔야 하는 문장은 고치지 않고 승인을 다시 받는다 | 선행 없음(dependencies 비어 있다) | — |
| 수용 기준 12 | 리뷰 기록의 표에 더할 7·8·9차의 판정은 task P1-001D의 기록(delivery.review)과 context/PROJECT_STATUS.md의 그 날의 줄에 있는 것만 옮긴다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 수용 기준 13 | 2026-12-24(독립 리뷰 3차 뒤의 수정): 옮겨 실은 P1-001D의 후보의 글 가운데 줄들이 지금의 설계와 기록에 맞게 고쳐진다는 구절은 위에 가른 줄(`R8-L2 (code 주석)`, `A-N29`, `R… | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 옮겨 실은 글 `p1-001c-open-lows-records`(남은 구절) | 아래 문장들이 증거가 받치는 만큼만 말하거나, 그대로 두는 까닭이 그 PR에 적힌다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 옮겨 실은 글 `p1001d-open-lows-docs`(남은 구절) | `make docs-check`가 통과한다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 옮겨 실은 글 `p1001d-open-lows-docs`의 옮긴 구절 → BL-269 | 아래 줄들이 지금의 설계(분류하지 않고 폐기·재등록)와 기록에 맞게 고쳐지고 | `R8-L2 (code 주석)`의 몫은 BL-269(3차 뒤에 옮긴 기록을 더했다), `A-N29`는 BL-056, `R8-L4`는 닫힘, 나머지 줄은 이 항목 | 남은 줄은 예. BL-269는 그 파일을 고치는 변경을 기다린다 | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | 지는 쪽이 바뀜 |
| 옮겨 실은 글 `p1001d-approved-adr-sentences-not-applied`(남은 구절) | ADR-013·ADR-011·ADR-024에 "승인받는 것" 3·4·12·13의 더할 문장이 들어가며, 다른 문서의 "(제안)"이 지워진다. `make docs-check` 통과 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 옮겨 실은 글 `p1001d-approved-adr-sentences-not-applied`의 옮긴 구절 → main에서 끝남 | ADR-031의 상태 줄이 승인(날짜, PR #38, main 8c99c90)이고 | main에서 끝났다(PR #49) | 예(tree) | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 옮겨 실은 글 `adr-024-stale-after-adr-031`(남은 구절) | ADR-024와 ADR-013의 해당 결정·한계에 ADR-031이 적은 보탬 문장이 있고 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 옮겨 실은 글 `adr-024-stale-after-adr-031`의 옮긴 구절 → BL-088 | ADR-031·ADR-024의 상태 줄이 승인과 merge를 적는다 | ADR-024의 상태 줄은 BL-088, ADR-031의 것은 main에서 끝났다 | BL-088: 소유자의 확인이 먼저다 | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `p1-001c-open-lows-records` | P1-001C 열린 low — 기록과 증거의 문장 (PR #42 "남은 low") | — | 묶음의 이름 줄이다: 아래 줄들이 일이다 | — | — | — |
| 줄 `p1-001c-open-lows-records / Codex 5f52ad9 L1` | 재현에서 끊김 줄은 "닫은 뒤"가 아니라 "닫는 동안 또는 직후"다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `p1-001c-open-lows-records / Codex 5f52ad9 L2 / Claude 관찰` | 세 번 돌렸다는 출력이 한 번치만 저장됨 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `p1-001c-open-lows-records / Claude 5f52ad9 관찰` | 작업 기록의 tested에 이 commit의 확인이 없다 | main에서 끝났거나 닫혔다: 그 task가 확인해 적는다 | 예(tree) | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `p1-001c-open-lows-records / Claude b4e6832 관찰` | HANDOFF 요약에 ssh 터널로 붙었다는 말이 없다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `p1-001c-open-lows-records / Claude b4e6832 관찰` | 옛 한도 값(0.1 s·0.05 s)은 commit된 code로 확인할 수 없다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `p1-001c-open-lows-records / 저장하지 않은 실행` | 부하 아래 gateway -count=5, TestRunBacksOff -count=10 등은 출력 없이 "관찰"로만 남음 | main에서 끝났거나 닫혔다: 그 task가 확인해 적는다 | 예(tree) | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `p1001d-open-lows-docs` | P1-001D 열린 low — 문서와 기록 (8차·9차의 문구, N23·N29) | — | 묶음의 이름 줄이다: 아래 줄들이 일이다 | — | — | — |
| 줄 `p1001d-open-lows-docs / Claude8-L1 / R8-L2` | ADR-031 "5차 뒤에 바뀐 설계" 표가 없앤 rollback 분류를 설계로 적는다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `p1001d-open-lows-docs / Claude8-L2` | 증거 README가 7차 새 문맥 Claude 판정을 "도는 중"으로 적는다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `p1001d-open-lows-docs / R8-L1` | "끝날 때까지 유효"에 "그 Worker를 폐기하지 않는 한"이 빠진 곳 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `p1001d-open-lows-docs / R8-L3` | 증거가 Revoke가 쓰는 표를 workers·worker_certificates 둘뿐이라고 적는다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `p1001d-open-lows-docs / R8-L4` | PR #38 본문의 "열두 군데" | main에서 끝났거나 닫혔다: 그 task가 확인해 적는다 | 예(tree) | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `p1001d-open-lows-docs / 9차 문구 1` | "승인받는 것" 8 (나)의 "PR #43 전의 main과 같은 답"은 고르는 directory에만 맞다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `p1001d-open-lows-docs / 9차 문구 2` | 결정 8 "받은 경로를 그대로 쓴다"는 등록·인증서 directory에 대한 말이고 설정 follower는 절대 경로로 바꾼다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `p1001d-open-lows-docs / 9차 문구 3` | 한계 18의 "key"는 파일 보관 key다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `p1001d-open-lows-docs / 9차 문구 4` | P1-003D 증거의 새 표에 두 줄(link/../file/store, ../link2/../file2/state)이 빠졌다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `p1001d-open-lows-docs / 9차 문구 5 / A-N23` | ACTIVE_TASKS의 P1-001D review 첫머리와 note 끝이 옛 문장("8차 리뷰는 아직", "7차 리뷰와 CI가 남았다") | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `p1001d-open-lows-docs / A-N23 (HANDOFF)` | HANDOFF의 P1-001D 인계가 merge 전의 "IN_PROGRESS"·"다음: 6차 독립 리뷰"를 그대로 둔다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `p1001d-open-lows-docs / A-N29` | stress-7 실패 다섯의 귀속: 둘은 원인을 밝히지 못했다 | BL-056(그 항목이 자기 줄로 든다) | 이 항목이 하지 않는다고 수용 기준에 적혀 있다 | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `p1001d-open-lows-docs / THREAT_MODEL 22` | "15초 수명으로 보였다": 6차부터 30초다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `p1001d-approved-adr-sentences-not-applied` | ADR-031은 승인·merge됐는데 상태가 "제안"이고, 승인되면 더하기로 한 문장이 ADR-013·ADR-011·ADR-024에 없다 | — | 묶음의 이름 줄이다: 아래 줄들이 일이다 | — | — | — |
| 줄 `p1001d-approved-adr-sentences-not-applied / ADR-013` | 결정 1·2·4·5·6, 요약, 한계 1·2·3·10·19·23, 승인받는 것에 대한 보탬 열네 문장 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `p1001d-approved-adr-sentences-not-applied / ADR-011` | 결정 2의 '최대 7일', 56행·한계 10, DB column 목록의 보탬 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `p1001d-approved-adr-sentences-not-applied / ADR-024` | 결정 3·4(거절 log 세 곳), 결정 14·17, 한계 17, 뒤로 미룬 결정 23·24의 보탬 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `p1001d-approved-adr-sentences-not-applied / ADR-031 리뷰 표` | "리뷰 기록과 계획"의 표가 6차에서 끝나고 7·8·9차가 없다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `p1001d-approved-adr-sentences-not-applied / 민감한 곳` | 문서만 고친다. 더할 문장은 소유자가 승인한 글이라 새 승인이 필요 없다 | — | 일이 아니다(주의의 글) | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `adr-024-stale-after-adr-031` | ADR-024의 결정 23·24·한계 17 등이 P1-001D 뒤의 main과 다르다: ADR-031이 약속한 '보탬' 문장이 없다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `p1-001c-status-docs-stale / ADR-033 5행` | 근거에 "ADR-031 제안" | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `p1-001c-status-docs-stale / ADR-033 52행` | 리뷰 표에 3차와 그 뒤 확인이 없고 "아직이다" | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `p1-001c-status-docs-stale / docs/runbooks/WORKER_RENEWAL.md 7행` | "ADR-033(제안)을 적용한 서버" | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 순서를 적은 말(`target_milestone`, OPS-009) | OPS-009(PR #48)가 main에 들어온 뒤, P1 gate의 재판정 보고 전 | — | — | — | 끝난 task다(DONE) | — |
| 순서를 적은 말(`activation_condition`, OPS-010) | 지금 할 수 있다(task OPS-010: TODO이고 선행 task OPS-009는 DONE이다) | — | — | — | 이 항목의 task다 | — |
| 순서를 적은 말(`activation_condition`, OPS-009) | 지금 할 수 있다(task OPS-010: TODO이고 선행 task OPS-009는 DONE이다) | — | — | — | 끝난 task다(DONE) | — |
| 순서를 적은 말(`note`, OPS-009) | 기다리던 것은 "OPS-009(PR #48)가 main에 들어와 DONE으로 기록되는 것" 하나였고 그것은 main b0eca3d에서 채 | — | — | — | 끝난 task다(DONE) | — |
| 순서를 적은 말(`note`, OPS-014) | 2026-12-24(OPS-014, 독립 리뷰 2차 뒤): READY를 줄마다 다시 보았다(독립 리뷰 2차의 Codex CLI M9·M10과 | — | — | — | note의 날짜 표시다 | — |
| 순서를 적은 말(`members.gist`, P1-001D) | ADR-024의 결정 23·24·한계 17 등이 P1-001D 뒤의 main과 다르다: ADR-031이 약속한 '보탬' 문장이 없다 | — | — | — | 끝난 task다(DONE) | — |

## BL-269 — SCHEDULED, `merge`, task 없음, 목표 관련 모듈 변경 시

internal/enrollment의 통합 test의 주석 둘이 없앤 rollback 분류를 가리킨다 (P1-001D 8차의 low R8-L2 가운데 code 주석의 몫)

dependencies: 없다

| 어디 | 글 | 지는 쪽 | 닿는 입력으로 그 task의 범위에서 | 허락된 답마다 | 선행과 dependencies | 이 수정에서 |
|---|---|---|---|---|---|---|
| 수용 기준 1 | internal/enrollment/update_integration_test.go의 그 주석 둘이 지금의 runbook(docs/runbooks/WORKER_RENEWAL.md)이 적는 것만 가리킨다: 없앤 분류(… | 그 파일을 다음에 고치는 변경(SCHEDULED) | 예: 주석과 runbook이 tree에 있다 | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 수용 기준 2 | test의 동작은 바꾸지 않는다. | 그 파일을 다음에 고치는 변경(SCHEDULED) | 예: 주석과 runbook이 tree에 있다 | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `p1001d-open-lows-docs / R8-L2 (code 주석)` | 통합 test의 주석 둘이 없앤 분류를 가리킨다 | 그 파일을 다음에 고치는 변경(SCHEDULED) | 예: 주석과 runbook이 tree에 있다 | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 순서를 적은 말(`description`, P1-001D) | ind it", 734행의 "the runbook's second case")이 P1-001D의 7차 뒤에 없앤 rollback 뒤의 분류를 아직 가리킨다(같은 지적의 문서 쪽은 BL-058의 줄 `C | — | — | — | 끝난 task다(DONE) | — |
| 순서를 적은 말(`source_review_finding`, BL-058) | BL-058에서 나눈 것은 OPS-014 독립 리뷰 2차 뒤의 줄마다의 대조다 | — | — | — | dependencies에 없다. 읽은 것: 나누거나 옮기거나 고친 일의 기록이다(앞의 글을 따온 것 포함): 지금의 순서가 아니다 | — |
| 순서를 적은 말(`source_review_finding`, OPS-014) | BL-058에서 나눈 것은 OPS-014 독립 리뷰 2차 뒤의 줄마다의 대조다 | — | — | — | note의 날짜 표시다 | — |
| 순서를 적은 말(`note`, OPS-014) | 2026-12-24(OPS-014, 독립 리뷰 2차 뒤): BL-058에서 줄 하나를 나눴다 | — | — | — | note의 날짜 표시다 | — |

## BL-123 — BLOCKED, `no`, task OPS-010, 목표 P1

기록의 보존: 독립 리뷰 보고서 원문 가운데 저장소에 없는 것이 있다. P1-006의 렌더링 비교가 읽는 옛 입력과 두 Mac 측정의 도구가 개발 장비에만 있다 (P1-004B의 출처 commit을 원격에 두는 것은 BL-267로 나눴다)

dependencies: 2개 — 리뷰 보고서의 원문(묶음의 줄이 든 것: P1-004D·P1-004A·P1-004E, PR #49의 4차, PR #48의 1–… / 옛 Compose 입력(commit 70713f6의 deploy/compose/compose.yaml, blob 88bd429…

| 어디 | 글 | 지는 쪽 | 닿는 입력으로 그 task의 범위에서 | 허락된 답마다 | 선행과 dependencies | 이 수정에서 |
|---|---|---|---|---|---|---|
| 수용 기준 1 | 남아 있는 리뷰 보고서는 증거 directory에 들어가고 없는 것은 없다고 README에 적힌다 | task OPS-010(BLOCKED). 입력은 조정 agent와 Machine A의 세션이 넣는다 | 아니다: 보고서의 원문, 옛 Compose 입력, bench.py가 저장소와 원격의 ref에 없다 | 되찾음, 남아 있지 않음의 두 갈래마다 글이 있다 | 입력 둘: dependencies에 있다 | — |
| 수용 기준 2 | P1-006의 렌더링 비교가 읽는 옛 입력(commit 70713f6의 deploy/compose/compose.yaml, 2,874 bytes, blob 88bd429b144b185423a8491ae80c74f04… | task OPS-010(BLOCKED). 입력은 조정 agent와 Machine A의 세션이 넣는다 | 아니다: 보고서의 원문, 옛 Compose 입력, bench.py가 저장소와 원격의 ref에 없다 | BL-055의 답과 무관하다: 그 branch를 올리는 것은 이 항목의 일이 아니고(수용 기준 6) blob id를 적은 증거 파일의 길로 한다. (ㄴ)으로 다시 만들어도 blob id는 같다 | 입력 둘: dependencies에 있다 | — |
| 수용 기준 3 | 두 Mac 동기화 측정의 도구(bench.py)는 장비의 주소·이름·경로를 가린 사본이 증거 directory에 들어가거나, 남아 있지 않으면 그렇게 README에 적힌다 | task OPS-010(BLOCKED). 입력은 조정 agent와 Machine A의 세션이 넣는다 | 아니다: 보고서의 원문, 옛 Compose 입력, bench.py가 저장소와 원격의 ref에 없다 | 되찾음, 남아 있지 않음의 두 갈래마다 글이 있다 | 입력 둘: dependencies에 있다 | — |
| 수용 기준 4 | 그 옛 입력이 남아 있지 않으면(그 local branch와 blob을 찾을 수 없으면) 그렇게 context/evidence/P1-006/README.md에 적히고, 그 비교를 닫을지는 소유자에게 묻는다(BL-23… | task OPS-010(BLOCKED). 입력은 조정 agent와 Machine A의 세션이 넣는다 | 아니다: 보고서의 원문, 옛 Compose 입력, bench.py가 저장소와 원격의 ref에 없다 | 남아 있지 않은 갈래: 닫을지는 소유자에게 묻는다(BL-232) | 입력 둘: dependencies에 있다 | — |
| 수용 기준 5 | 2026-12-24(독립 리뷰 1차 뒤의 수정): 그 local branch(agent/P1-006-1)의 이력을 확인했다 | task OPS-010(BLOCKED). 입력은 조정 agent와 Machine A의 세션이 넣는다 | 아니다: 보고서의 원문, 옛 Compose 입력, bench.py가 저장소와 원격의 ref에 없다 | 되찾음, 남아 있지 않음의 두 갈래마다 글이 있다 | 입력 둘: dependencies에 있다 | — |
| 수용 기준 6 | 올리지 않은 commit 36개의 작성자와 commit한 이의 주소가 모두 `<local 계정>@<장비 host 이름>.local` 꼴이다: 이 항목이 하는 것은 blob id를 적은 증거 파일의 길이고, 그 bra… | task OPS-010(BLOCKED). 입력은 조정 agent와 Machine A의 세션이 넣는다 | 아니다: 보고서의 원문, 옛 Compose 입력, bench.py가 저장소와 원격의 ref에 없다 | BL-055의 어느 답에서도: 그 branch를 올리는 것은 이 항목의 일이 아니다 | 입력 둘: dependencies에 있다 | — |
| 옮겨 실은 글 `p1-004b-history-outside-remote`(남은 구절) | reviewer 보고서의 보관 여부가 기록에 있다 | task OPS-010(BLOCKED). 입력은 조정 agent와 Machine A의 세션이 넣는다 | 아니다: 보고서의 원문, 옛 Compose 입력, bench.py가 저장소와 원격의 ref에 없다 | 되찾음, 남아 있지 않음의 두 갈래마다 글이 있다 | 입력 둘: dependencies에 있다 | — |
| 옮겨 실은 글 `p1-004b-history-outside-remote`의 옮긴 구절 → BL-267 | 076edb9(와 그 조상 0e1121b·cef4515·003687c·2702c8a)가 원격의 ref에서 닿고, 증거 README가 그 ref의 이름을 적으며 | BL-267 | 아니다(BL-267은 BLOCKED) | BL-267의 갈래 셋 | BL-267의 dependencies에 BL-055 | — |
| 옮겨 실은 글 `review-reports-not-in-repo`(남은 구절) | 남아 있는 보고서는 증거 directory에 들어가고, 없는 것은 없다고 README에 적힌다. P1-004E README에 마지막 round의 판정과 열린 low가 적힌다 | task OPS-010(BLOCKED). 입력은 조정 agent와 Machine A의 세션이 넣는다 | 아니다: 보고서의 원문, 옛 Compose 입력, bench.py가 저장소와 원격의 ref에 없다 | 되찾음, 남아 있지 않음의 두 갈래마다 글이 있다 | 입력 둘: dependencies에 있다 | — |
| 줄 `p1-004b-history-outside-remote` | P1-004B의 리뷰받은 head와 제안 task의 출처 code가 원격에 없고, reviewer 보고서는 저장소에 없다 (출처 code와 리뷰받은 head를 원격에 두는 몫은 BL-267의 줄이다) | task OPS-010(BLOCKED). 입력은 조정 agent와 Machine A의 세션이 넣는다 | 아니다: 보고서의 원문, 옛 Compose 입력, bench.py가 저장소와 원격의 ref에 없다 | 되찾음, 남아 있지 않음의 두 갈래마다 글이 있다 | 입력 둘: dependencies에 있다 | — |
| 줄 `review-reports-not-in-repo` | 독립 리뷰 보고서 가운데 저장소에 없는 것들 | task OPS-010(BLOCKED). 입력은 조정 agent와 Machine A의 세션이 넣는다 | 아니다: 보고서의 원문, 옛 Compose 입력, bench.py가 저장소와 원격의 ref에 없다 | 되찾음, 남아 있지 않음의 두 갈래마다 글이 있다 | 입력 둘: dependencies에 있다 | — |
| 줄 `review-reports-not-in-repo / P1-004D (나)(다)` | 통합 commit c6a5392·69f3aa2와 merge commit f82acae의 리뷰 보고서 넷 | task OPS-010(BLOCKED). 입력은 조정 agent와 Machine A의 세션이 넣는다 | 아니다: 보고서의 원문, 옛 Compose 입력, bench.py가 저장소와 원격의 ref에 없다 | 되찾음, 남아 있지 않음의 두 갈래마다 글이 있다 | 입력 둘: dependencies에 있다 | — |
| 줄 `review-reports-not-in-repo / P1-004D 마지막 확인` | e4f5219·59b3280·c51b2dd의 보고서 여섯(PR #23의 표가 기록) | task OPS-010(BLOCKED). 입력은 조정 agent와 Machine A의 세션이 넣는다 | 아니다: 보고서의 원문, 옛 Compose 입력, bench.py가 저장소와 원격의 ref에 없다 | 되찾음, 남아 있지 않음의 두 갈래마다 글이 있다 | 입력 둘: dependencies에 있다 | — |
| 줄 `review-reports-not-in-repo / P1-004A 8·9차` | 28289e1·7d3a2c9의 보고서(PR #21의 표가 기록) | task OPS-010(BLOCKED). 입력은 조정 agent와 Machine A의 세션이 넣는다 | 아니다: 보고서의 원문, 옛 Compose 입력, bench.py가 저장소와 원격의 ref에 없다 | 되찾음, 남아 있지 않음의 두 갈래마다 글이 있다 | 입력 둘: dependencies에 있다 | — |
| 줄 `review-reports-not-in-repo / P1-004E 전부` | Claude Code 1차(M-1, L-1–7), Codex 2–4차(M-2–4, L-8–16), 새 문맥 reviewer의 보고서 | task OPS-010(BLOCKED). 입력은 조정 agent와 Machine A의 세션이 넣는다 | 아니다: 보고서의 원문, 옛 Compose 입력, bench.py가 저장소와 원격의 ref에 없다 | 되찾음, 남아 있지 않음의 두 갈래마다 글이 있다 | 입력 둘: dependencies에 있다 | — |
| 줄 `PR #49 독립 리뷰 4차의 보고서` | BL-202와 그것에서 나눈 항목의 출처다. 총괄 agent가 전한 요약만 있고 원문은 저장소에 없다(PR #48 독립 리뷰 3차의 low R3-10) | task OPS-010(BLOCKED). 입력은 조정 agent와 Machine A의 세션이 넣는다 | 아니다: 보고서의 원문, 옛 Compose 입력, bench.py가 저장소와 원격의 ref에 없다 | 되찾음, 남아 있지 않음의 두 갈래마다 글이 있다 | 입력 둘: dependencies에 있다 | — |
| 줄 `PR #48 독립 리뷰 1–3차의 보고서` | OPS-009의 리뷰 보고서 여섯. 지적의 id·심각도·처분은 context/evidence/OPS-009/review_findings.json에 있고 원문은 저장소에 없다(계정 이름이 든 link가 있어 그대로 싣… | task OPS-010(BLOCKED). 입력은 조정 agent와 Machine A의 세션이 넣는다 | 아니다: 보고서의 원문, 옛 Compose 입력, bench.py가 저장소와 원격의 ref에 없다 | 되찾음, 남아 있지 않음의 두 갈래마다 글이 있다 | 입력 둘: dependencies에 있다 | — |
| 줄 `P1-006 독립 리뷰 6차·8차의 Claude 보고서` | Y14·Y21·Y24·Y25(6차 D7)와 N29·N24·N24b(8차 F2)의 정의가 있던 원문이다. 저장소에는 번호만 있다(context/evidence/P1-006/README.md 258·302·357·399… | task OPS-010(BLOCKED). 입력은 조정 agent와 Machine A의 세션이 넣는다 | 아니다: 보고서의 원문, 옛 Compose 입력, bench.py가 저장소와 원격의 ref에 없다 | 되찾음, 남아 있지 않음의 두 갈래마다 글이 있다 | 입력 둘: dependencies에 있다 | — |
| 줄 `P1-006의 렌더링 비교가 읽는 옛 Compose 입력(commit 70713f6)` | context/evidence/P1-006/rendering_before_after.py가 `git show`로 읽는 deploy/compose/compose.yaml이다(2,874 bytes, blob 88bd42… | task OPS-010(BLOCKED). 입력은 조정 agent와 Machine A의 세션이 넣는다 | 아니다: 보고서의 원문, 옛 Compose 입력, bench.py가 저장소와 원격의 ref에 없다 | 따로 읽었다(4차 뒤). 줄이 길 둘을 나란히 적고 있었다: 그 branch를 올리는 길은 이 항목의 일이 아니고 BL-055의 답이 정한다고 줄에 적었다. 증거 파일의 길은 BL-055의 어느 답에서도 같다 | 같은 항목의 다른 칸에 대어 본 것: 수용 기준("그 branch를 올리는 것은 이 항목의 일이 아니다")과 맞는다. 원격에 대어 본 것: 그 commit은 지금도 어느 원격 ref에도 없다 | 4차: 줄에 구절 |
| 줄 `두 Mac 동기화 측정의 도구(bench.py)` | P1-003E와 P1 gate의 두 Mac 동기화 측정을 돌린 도구다(s11·s12의 변형을 포함한 시나리오). 저장소와 원격 ref에 없다: context/evidence/P1-GATE/README.md 217행이… | task OPS-010(BLOCKED). 입력은 조정 agent와 Machine A의 세션이 넣는다 | 아니다: 보고서의 원문, 옛 Compose 입력, bench.py가 저장소와 원격의 ref에 없다 | 되찾음, 남아 있지 않음의 두 갈래마다 글이 있다 | 입력 둘: dependencies에 있다 | — |
| 줄 `P1-004B 여덟째 독립 리뷰의 Codex CLI Part A 보고서(commit 076edb9, P1-004B_fix_codex_7a.md)` | A-L10("증거 README가 일곱째 round 검증의 출처를 잘못 적었다: 재현 가능한 어긋남 둘")의 어긋남 둘이 무엇인지가 있던 원문이다. 저장소에는 한 줄의 요약만 있다(context/evidence/P1-… | task OPS-010(BLOCKED). 입력은 조정 agent와 Machine A의 세션이 넣는다 | 아니다: 보고서의 원문, 옛 Compose 입력, bench.py가 저장소와 원격의 ref에 없다 | 되찾음, 남아 있지 않음의 두 갈래마다 글이 있다 | 입력 둘: dependencies에 있다 | — |
| 줄 `P1-004C 독립 리뷰 8차의 Codex 보고서(Part A)` | A7(한계 26이 fixture의 비밀번호를 틀리게 적는다)과 A8(5단계의 실행 대응에 단서 둘이 필요하다)의 내용이 있던 원문이다. 저장소에는 한 줄의 요약만 있다(context/evidence/P1-004C/R… | task OPS-010(BLOCKED). 입력은 조정 agent와 Machine A의 세션이 넣는다 | 아니다: 보고서의 원문, 옛 Compose 입력, bench.py가 저장소와 원격의 ref에 없다 | 되찾음, 남아 있지 않음의 두 갈래마다 글이 있다 | 입력 둘: dependencies에 있다 | — |
| 순서를 적은 말(`description`, OPS-014) | 2026-12-24(OPS-014, 독립 리뷰 1차 뒤): 이 글의 첫 부분(P1-004B의 출처 commit과 리뷰받은 head가 원격에 | — | — | — | note의 날짜 표시다 | — |
| 순서를 적은 말(`description`, BL-055) | d566531..076edb9`의 commit 21개 모두) 그대로 올리는 것이 BL-055의 답을 기다린다 | — | — | — | dependencies에 없다. 읽은 것: BL-267로 나눈 몫이 기다리는 것을 적은 말이다: 이 항목에 남은 일은 그 답을 기다리지 않는다 | — |
| 순서를 적은 말(`target_milestone`, OPS-009) | OPS-009(PR #48)가 main에 들어온 뒤, P1 gate의 재판정 보고 전 | — | — | — | 끝난 task다(DONE) | — |
| 순서를 적은 말(`activation_condition`, OPS-009) | 기다리던 OPS-009의 기록은 2026-12-24에 채워졌다(main b0eca3d): 남은 것은 입력이다 | — | — | — | 끝난 task다(DONE) | — |
| 순서를 적은 말(`activation_condition`, OPS-010) | 들어와 task OPS-009가 DONE으로 기록되면 시작할 수 있다(task OPS-010은 OPS-009를 기다린다: 이 항목을 등록한 registry가 main에 있어야 그 task가 그것을 가 | — | — | — | 이 항목의 task다 | — |
| 순서를 적은 말(`acceptance_criteria`, P1-006) | 에 있다: 그 commit이 있는 올리지 않은 local branch(agent/P1-006-1)는 이력에 사적인 정보가 없는지 확인한 뒤에만 새 이름으로 올리고, 다른 revision의 파일을 그 | — | — | — | dependencies에 있다 | — |
| 순서를 적은 말(`note`, BL-230) | BL-230이 그 원문의 정의를 기다린다(독립 리뷰 5차의 M19) | — | — | — | dependencies에 없다. 읽은 것: 거꾸로다: 그 task나 항목이 이 항목(의 답·결과)을 기다린다. 이 항목이 선행이다 | — |
| 순서를 적은 말(`note`, BL-232) | 06의 렌더링 비교가 읽는 옛 Compose 입력(commit 70713f6): BL-232가 기다린다(독립 리뷰 6차의 M19) | — | — | — | dependencies에 없다. 읽은 것: 거꾸로다: 그 task나 항목이 이 항목(의 답·결과)을 기다린다. 이 항목이 선행이다 | — |
| 순서를 적은 말(`note`, OPS-014) | 2026-12-24(OPS-014, 독립 리뷰 1차 뒤): BLOCKED 그대로다 | — | — | — | note의 날짜 표시다 | — |
| 순서를 적은 말(`note`, OPS-009) | 기다리던 "OPS-009가 main에서 DONE으로 기록되는 것"은 채워졌으나(main b0eca3d) 이 항목은 오늘 시작할 수 | — | — | — | 끝난 task다(DONE) | — |
| 순서를 적은 말(`note`, BL-055) | ocal 계정>@<장비 host 이름>.local` 꼴이어서 그대로 올리는 것이 BL-055의 답을 기다리고, BL-055의 목표는 P2다(이 항목의 목표 P1 안에서 채울 수 없는 구절: 적용 세부 | — | — | — | dependencies에 없다. 읽은 것: BL-267로 나눈 몫이 기다리는 것을 적은 말이다: 이 항목에 남은 일은 그 답을 기다리지 않는다 | — |
| 순서를 적은 말(`note`, BL-084) | BL-084·BL-120·BL-121·BL-122가 기다리는 것도 그 구절이어서 그 넷의 dependencies를 BL | — | — | — | dependencies에 없다. 읽은 것: 나누거나 옮기거나 고친 일의 기록이다(앞의 글을 따온 것 포함): 지금의 순서가 아니다 | — |
| 순서를 적은 말(`note`, BL-120) | BL-084·BL-120·BL-121·BL-122가 기다리는 것도 그 구절이어서 그 넷의 dependencies를 BL-267로 고 | — | — | — | dependencies에 없다. 읽은 것: 나누거나 옮기거나 고친 일의 기록이다(앞의 글을 따온 것 포함): 지금의 순서가 아니다 | — |
| 순서를 적은 말(`note`, BL-121) | BL-084·BL-120·BL-121·BL-122가 기다리는 것도 그 구절이어서 그 넷의 dependencies를 BL-267로 고쳤다 | — | — | — | dependencies에 없다. 읽은 것: 나누거나 옮기거나 고친 일의 기록이다(앞의 글을 따온 것 포함): 지금의 순서가 아니다 | — |
| 순서를 적은 말(`note`, BL-122) | BL-084·BL-120·BL-121·BL-122가 기다리는 것도 그 구절이어서 그 넷의 dependencies를 BL-267로 고쳤다 | — | — | — | dependencies에 없다. 읽은 것: 나누거나 옮기거나 고친 일의 기록이다(앞의 글을 따온 것 포함): 지금의 순서가 아니다 | — |
| 순서를 적은 말(`note`, BL-268) | 줄 셋(A-L10, A7, A8)이 그 원문 없이는 무엇을 고칠지 정할 수 없어 BL-268로 나뉘었고 그 항목이 이 보존을 기다린다(독립 리뷰 2차의 Codex CLI M9) | — | — | — | dependencies에 없다. 읽은 것: 거꾸로다: 그 task나 항목이 이 항목(의 답·결과)을 기다린다. 이 항목이 선행이다 | — |
| 순서를 적은 말(`note`, BL-267) | P1-004B의 출처 commit을 원격에 두는 일(BL-267)은 이제 BL-055의 "아직 원격에 없는 이력"의 답을 기다린다: 이 항목의 수용 기준이 든 local | — | — | — | dependencies에 없다. 읽은 것: 나누거나 옮기거나 고친 일의 기록이다(앞의 글을 따온 것 포함): 지금의 순서가 아니다 | — |
| 순서를 적은 말(`members.gist`, P1-006) | 되찾으면 context/evidence/P1-006/에 넣고, 남아 있지 않으면 그렇게 적는다: BL-230이 기다린다(독립 리뷰 5차의 M19) | — | — | — | dependencies에 있다 | — |
| 순서를 적은 말(`members.gist`, BL-230) | ext/evidence/P1-006/에 넣고, 남아 있지 않으면 그렇게 적는다: BL-230이 기다린다(독립 리뷰 5차의 M19) | — | — | — | dependencies에 없다. 읽은 것: 거꾸로다: 그 task나 항목이 이 항목(의 답·결과)을 기다린다. 이 항목이 선행이다 | — |
| 순서를 적은 말(`members.gist`, BL-232) | BL-232가 기다린다(독립 리뷰 6차의 M19) | — | — | — | dependencies에 없다. 읽은 것: 거꾸로다: 그 task나 항목이 이 항목(의 답·결과)을 기다린다. 이 항목이 선행이다 | — |
| 순서를 적은 말(`members.gist`, P1-004B) | 되찾으면 context/evidence/P1-004B/에 넣고, 남아 있지 않으면 그렇게 적는다: BL-268이 기다린다(OPS-014 독립 리뷰 2차의 Cod | — | — | — | dependencies에 있다 | — |
| 순서를 적은 말(`members.gist`, BL-268) | xt/evidence/P1-004B/에 넣고, 남아 있지 않으면 그렇게 적는다: BL-268이 기다린다(OPS-014 독립 리뷰 2차의 Codex CLI M9) | — | — | — | dependencies에 없다. 읽은 것: 거꾸로다: 그 task나 항목이 이 항목(의 답·결과)을 기다린다. 이 항목이 선행이다 | — |
| 순서를 적은 말(`members.gist`, OPS-014) | 1-004B/에 넣고, 남아 있지 않으면 그렇게 적는다: BL-268이 기다린다(OPS-014 독립 리뷰 2차의 Codex CLI M9) | — | — | — | note의 날짜 표시다 | — |
| 순서를 적은 말(`members.gist`, P1-004C) | 되찾으면 context/evidence/P1-004C/에 넣고, 남아 있지 않으면 그렇게 적는다: BL-268이 기다린다(OPS-014 독립 리뷰 2차의 Cod | — | — | — | dependencies에 있다 | — |

## BL-156 — READY, `no`, task OPS-010, 목표 P1

운영 기록의 남은 것: 첫 지시 §7의 문서 대조(TASK_CATALOG·TRACEABILITY·ROADMAP)가 끝나지 않았고, 지시 7·8의 한 번 하는 일(개발 속도의 측정, 병렬 개발 상태의 인계)이 main에 없다 (병렬 개발 상태의 인계, 곧 HANDOFF의 미병합·승인 대기 PR의 절은 BL-270으로 옮겼다)

dependencies: 없다

| 어디 | 글 | 지는 쪽 | 닿는 입력으로 그 task의 범위에서 | 허락된 답마다 | 선행과 dependencies | 이 수정에서 |
|---|---|---|---|---|---|---|
| 수용 기준 1 | 세 문서를 실제와 대조한 결과가 감사 기록에 적히고 TASK_CATALOG의 상태 문장이 맞는다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 수용 기준 2 | task별 PR 생성부터 merge까지의 시간과 리뷰 회차를 기존 기록으로 한 번 잰 표가 있다 | task OPS-010 | 따로 읽었다(5차 뒤). 예(tree와 원격의 ref): 시각과 상태는 pr_records.md, 리뷰 회차는 task 기록의 delivery.review와 증거 README. 이 문장의 뒤 절(HANDOFF의 지금 상태)은 BL-270으로 옮겼다 | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | 5차: 구절을 옮김 |
| 수용 기준 3 | 2026-12-24(독립 리뷰 2차 뒤의 수정): 읽을 것을 적는다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 수용 기준 4 | PR마다의 생성·merge 시각과 상태는 context/evidence/OPS-014/pr_records.md에 옮겨 두었다(PR #1–#55, 2026-12-24에 읽은 것) | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 수용 기준 5 | 리뷰 회차는 task 기록의 delivery.review와 증거 README에 있다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 수용 기준 6 | 그 표를 읽은 뒤에 생기거나 바뀐 PR의 것은 task 기록(delivery)과 원격의 ref(main의 merge commit, refs/pull/N/head)에서 읽어 적고, 거기에 없는 값은 지어내지 않고 "그… | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 수용 기준 7 | 2026-12-25(독립 리뷰 5차 뒤의 수정): 4차 뒤에 여기에 적었던 읽는 법 (a)–(d)와 읽는 도구를 거두었다 | task OPS-010 | 거둔 것의 기록이다: 지금의 기준은 아래 세 문장이다 | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 수용 기준 8 | 미병합·승인 대기 PR의 지금 상태를 HANDOFF에 적는 것은 이 항목의 일이 아니다 | BL-270(소유자의 답 뒤) | 이 항목이 하지 않는다 | BL-270의 (가)·(나) 어느 답에서도 이 항목의 일이 아니다 | 이 항목은 BL-270을 기다리지 않는다(dependencies 비어 있다) | 5차: 구절을 옮김 |
| 수용 기준 9 | 그 구절은 BL-270으로 옮겼다(GitHub의 PR 기록을 소유자의 로그인으로 읽어야 적을 수 있다: 오늘 시작할 수 있다고 적힌 `no` 항목이 가질 수 없는 구절이다) | BL-270(소유자의 답 뒤) | 이 항목이 하지 않는다: 그 절은 GitHub의 PR 기록과 소유자의 로그인이 있어야 한다(registry 규칙 3·13) | BL-270의 (가)·(나) 어느 답에서도 이 항목의 일이 아니다 | 이 항목은 BL-270을 기다리지 않는다(dependencies 비어 있다) | — |
| 수용 기준 10 | 이 항목이 PR에 관해 읽는 것은 한 번 재는 시간의 표에 쓰는 것뿐이고 위에 적은 곳에서 읽는다: GitHub에서 새로 읽지 않는다. | task OPS-010 | 따로 읽었다(5차 뒤). 입력: tree와 원격의 ref뿐이다(GitHub을 새로 읽지 않는다). 구분: `no` 안의 일이다(문서와 기록). 입력이 없을 때: 값이 없는 PR은 "그 표를 읽은 때까지"로 적는다(수용 기준 6) | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 옮겨 실은 글 `ops-task-records-stale-on-main`(남은 구절) | OPS-003의 제목이나 note가 대체를 말한다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 옮겨 실은 글 `ops-task-records-stale-on-main`의 옮긴 구절 → main에서 끝남 | OPS-004·006·008이 DONE이고 `delivery`의 merged·main_verified가 merge commit과 main의 CI run을 적는다. | main에서 끝났다(PR #49) | 예(tree) | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 옮겨 실은 글 `instr1-sec7-doc-reconciliation-unfinished`(남은 구절) | 세 문서를 실제와 대조한 결과가 감사 기록에 적히고, TASK_CATALOG의 상태 문장과 운영 task의 자리가 정해진다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 옮겨 실은 글 `instr7-8-parallel-dev-state-and-speed-measurement`(남은 구절) | task별 PR 생성부터 merge까지의 시간과 리뷰 회차 수를 기존 기록으로 잰 표가 한 번 적히고 | task OPS-010 | 예(tree와 원격의 ref): 수용 기준 2와 같다. 남은 구절은 한 번 재는 표뿐이다 | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 옮겨 실은 글 `instr7-8-parallel-dev-state-and-speed-measurement`의 옮긴 구절 → BL-270 | HANDOFF에 미병합·승인 대기 PR의 지금 상태가 있다 | BL-270(소유자가 답한다. 답 뒤의 일은 그 답이 정한 쪽) | 아니다: GitHub의 PR 기록과 소유자의 로그인이 있어야 한다. 그래서 옮겼다 | BL-270의 수용 기준이 (가)·(나)를 적는다 | BL-270의 활성화 조건(소유자의 답). 이 항목은 BL-270을 기다리지 않는다(dependencies 비어 있다) | 5차: 구절을 옮김 |
| 줄 `ops-task-records-stale-on-main` | main의 task 기록이 실제와 다르다: OPS-004·OPS-006·OPS-008이 IN_REVIEW, OPS-006·OPS-008은 merged NO | — | 묶음의 이름 줄이다: 아래 줄들이 일이다 | — | — | — |
| 줄 `ops-task-records-stale-on-main / OPS-004` | IN_REVIEW → DONE (B11-M1은 #31에서 닫혔다) | main에서 끝났거나 닫혔다: 그 task가 확인해 적는다 | 예(tree) | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `ops-task-records-stale-on-main / OPS-006` | IN_REVIEW, merged NO → DONE a444915 | main에서 끝났거나 닫혔다: 그 task가 확인해 적는다 | 예(tree) | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `ops-task-records-stale-on-main / OPS-008` | IN_REVIEW, merged NO → DONE 0d20e58, 3차 둘 다 PASS | main에서 끝났거나 닫혔다: 그 task가 확인해 적는다 | 예(tree) | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `ops-task-records-stale-on-main / OPS-003` | 제목 'CI를 self-hosted runner로 전환': OPS-007이 대체했다는 말이 없다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `ops-task-records-stale-on-main / OPS-007` | 항목 없음 | main에서 끝났거나 닫혔다: 그 task가 확인해 적는다 | 예(tree) | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `ops-task-records-stale-on-main / 다른 영역` | P1-002C·P1-004B·P1-004C·P1-006도 main에서 IN_REVIEW·merged NO다 | main에서 끝났거나 닫혔다: 그 task가 확인해 적는다 | 예(tree) | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `instr1-sec7-doc-reconciliation-unfinished` | 첫 지시 7절의 문서 대조(TASK_CATALOG·TRACEABILITY·ROADMAP)가 끝나지 않았다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `instr7-8-parallel-dev-state-and-speed-measurement` | 지시 7·8의 한 번 하는 일 가운데 main에 기록이 없는 것: 개발 속도의 측정, 병렬 개발 상태의 인계 기록 (병렬 개발 상태의 인계 기록, 곧 HANDOFF의 미병합·승인 대기 PR의 절은 BL-270의 줄이… | task OPS-010(한 번 재는 시간). 인계 기록의 몫은 BL-270 | ready_members.md의 그 줄: 남은 몫은 `한다`, 옮긴 몫은 `나눔(BL-270)` | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | 5차: 구절을 옮김 |
| 줄 `ops-task-records-stale-on-main / P1-003E (2026-12-24)` | PR #45는 2026-12-23T16:00:54Z에 main에 들어왔는데(dde676b) task 기록은 IN_REVIEW, merged NO, ci·review PENDING이다: merge 뒤의 기록(조건부 m… | main에서 끝났거나 닫혔다: 그 task가 확인해 적는다 | 예(tree) | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 순서를 적은 말(`description`, OPS-014) | 2026-12-25(OPS-014, 독립 리뷰 5차 뒤): HANDOFF의 그 절은 이 항목의 일이 아니다: BL-270으로 옮겼다(GitH | — | — | — | note의 날짜 표시다 | — |
| 순서를 적은 말(`target_milestone`, OPS-009) | OPS-009(PR #48)가 main에 들어온 뒤, P1 gate의 재판정 보고 전 | — | — | — | 끝난 task다(DONE) | — |
| 순서를 적은 말(`activation_condition`, OPS-010) | 지금 할 수 있다(task OPS-010: TODO이고 선행 task OPS-009는 DONE이다) | — | — | — | 이 항목의 task다 | — |
| 순서를 적은 말(`activation_condition`, OPS-009) | 지금 할 수 있다(task OPS-010: TODO이고 선행 task OPS-009는 DONE이다) | — | — | — | 끝난 task다(DONE) | — |
| 순서를 적은 말(`deferral_reason`, OPS-006) | OPS-006이 main에 들어가고 그 reviewer가 B11-M1을 닫았다고 한 뒤에 DONE으로 바꾼다 / 아직 고 | — | — | — | 끝난 task다(DONE) | — |
| 순서를 적은 말(`authorization_reading.pending_decision`, BL-270) | 없다: 남은 구절과 줄은 BL-270의 답을 기다리지 않는다(그 항목으로 옮긴 구절만 그 답을 기다린다) | — | — | — | dependencies에 없다. 읽은 것: 기다리지 않는다고 적은 문장이다 | — |
| 순서를 적은 말(`note`, OPS-009) | 기다리던 것은 "OPS-009(PR #48)가 main에 들어와 DONE으로 기록되는 것" 하나였고 그것은 main b0eca3d에서 채 | — | — | — | 끝난 task다(DONE) | — |
| 순서를 적은 말(`note`, OPS-014) | 2026-12-24(OPS-014, 독립 리뷰 1차 뒤): 글을 지금의 main(b0eca3d)에 대어 보았다 | — | — | — | note의 날짜 표시다 | — |

## BL-270 — NEEDS_APPROVAL, `decision`, task 없음, 목표 P1

HANDOFF의 미병합·승인 대기 PR의 지금 상태(BL-156에서 옮겼다)는 GitHub의 PR 기록을 소유자의 로그인으로 읽어야 적을 수 있다: 오늘 시작할 수 있는 항목이 읽는 것을 정한 글(registry 규칙 3, ADR-036 적용 세부 12 (다)·(마))이 그 읽기를 이름하게 할지 묻는다

dependencies: 없다

| 어디 | 글 | 지는 쪽 | 닿는 입력으로 그 task의 범위에서 | 허락된 답마다 | 선행과 dependencies | 이 수정에서 |
|---|---|---|---|---|---|---|
| 수용 기준 1 | 소유자의 답이 기록되어 있다 | 소유자가 답한다. 답 뒤의 일은 그 답이 정한 쪽 | 답이 입력이다(NEEDS_APPROVAL) | (가), (나), 다른 답: 수용 기준 4–7이 답마다 적는다 | 선행 없음(dependencies 비어 있다): 소유자의 답이 조건이다 | — |
| 수용 기준 2 | 물음: 오늘 시작할 수 있다고 적힌 항목이 읽는 것을 정한 글(registry 규칙 3과 ADR-036 적용 세부 12 (다): "작업 tree나 원격의 ref")과 소유자의 계정이 있어야 하는 부분을 정한 글(AD… | 소유자가 답한다. 답 뒤의 일은 그 답이 정한 쪽 | 답이 입력이다(NEEDS_APPROVAL) | 물음이다: 답이 채운다 | 선행 없음(dependencies 비어 있다): 소유자의 답이 조건이다 | — |
| 수용 기준 3 | 사용자가 직접 해 둔 gh의 로그인으로 읽기만 한다)을 그런 항목이 읽어도 되는 것으로 이름하게 할 것인가 | 소유자가 답한다. 답 뒤의 일은 그 답이 정한 쪽 | 답이 입력이다(NEEDS_APPROVAL) | 물음이다: 답이 채운다 | 선행 없음(dependencies 비어 있다): 소유자의 답이 조건이다 | — |
| 수용 기준 4 | (가) 이름하게 한다: 그 글에 그 읽기와 범위(무엇을, 어느 로그인으로, 읽기만)를 적는다 | 소유자가 답한다. 답 뒤의 일은 그 답이 정한 쪽 | 답이 입력이다(NEEDS_APPROVAL) | (가): 그 글을 고치는 변경이 따로 있고 merge 때 명시 승인을 받는다(수용 기준 5). 그 승인을 받은 것으로 적지 않았다 | 선행 없음(dependencies 비어 있다): 소유자의 답이 조건이다 | — |
| 수용 기준 5 | ADR-036의 글을 고치는 것이어서 그 변경은 리뷰와 CI를 마치고 merge 때 소유자의 명시 승인을 받는다(registry 규칙 3·13은 그 글을 옮긴 것이어서 같은 변경에서 맞춘다) | 답 뒤에 그 글을 고치는 변경(승인된 ADR 문서의 글: merge 때 명시 승인) | 답 뒤 | (가)에만 걸린다 | 선행 없음(dependencies 비어 있다): 소유자의 답이 조건이다 | — |
| 수용 기준 6 | (나) 그 글을 그대로 둔다: 그러면 HANDOFF의 그 절을 누가 어느 승인된 절차로 적는지가 답에 있다(예: ADR-029 결정 2·6의 경계 점검을 하는 agent가 그 점검에서 본 것을 적고, registry… | 소유자가 답한다. 답 뒤의 일은 그 답이 정한 쪽 | 답이 입력이다(NEEDS_APPROVAL) | (나): 그 절을 적는 쪽과 절차가 답에 있어야 한다. 괄호 안의 예는 agent의 말이고 답이 아니다 | 선행 없음(dependencies 비어 있다): 소유자의 답이 조건이다 | — |
| 수용 기준 7 | 다른 답이면 그 답대로 이 항목을 다시 가른다 | 소유자가 답한다. 답 뒤의 일은 그 답이 정한 쪽 | 답이 입력이다(NEEDS_APPROVAL) | 다른 답: 그 답대로 다시 가른다(ADR-036 적용 세부 4) | 선행 없음(dependencies 비어 있다): 소유자의 답이 조건이다 | — |
| 수용 기준 8 | 답에 따라 그 절을 적기로 한 때의 기준: HANDOFF에 미병합·승인 대기 PR의 지금 상태가 있다 | 답이 정한 쪽((가): 그 읽기를 가질 수 있게 된 항목의 task. (나): 답이 이름한 쪽) | 지금은 아니다: GitHub의 PR 기록과 소유자의 로그인이 있어야 하고, backlog 항목이 그것을 읽어도 되는지가 이 항목의 물음이다 | (가)·(나)에서 그 절을 적는다. 적지 않기로 하는 답이면 이 기준은 걸리지 않고 그 답대로 다시 가른다(registry 규칙 10: `decision` 항목이 실은 기준은 하기로 정한 때의 것이다) | 소유자의 답: 활성화 조건이다(dependencies는 비어 있다: 다른 항목이나 task의 뒤가 아니다) | 5차: 구절을 옮김 |
| 수용 기준 9 | 그 절을 적는 일은 답이 기록된 뒤에 시작하고, 아래의 꼴과 다섯을 채운다(다섯은 OPS-014의 독립 리뷰 5차에서 두 reviewer가 앞으로의 읽기에 요구한 것이다) | 그 절을 적는 쪽 | 답 뒤 | (가)·(나) 어느 답에서도 걸린다 | 선행 없음(dependencies 비어 있다): 소유자의 답이 조건이다 | — |
| 수용 기준 10 | 꼴과 읽는 곳: 그 절은 열려 있는 PR마다 한 줄이고 열려 있는 PR을 모두 적는다(읽는 수단의 한도에서 잘린 목록을 전부로 적지 않는다) | 그 절을 적는 쪽 | 답 뒤: GitHub의 PR 기록을 읽어야 한다(이 항목의 물음). 거둔 글의 어느 문장인지: bl270_acceptance.md 1절 | (가)·(나) 어느 답에서도 걸린다 | 선행 없음(dependencies 비어 있다): 소유자의 답이 조건이다 | 6차: 거둔 글을 다시 적음 |
| 수용 기준 11 | 한 줄은 번호, branch, head, base, 합칠 수 있는지, 검사 결과, 명시 승인이 필요한지와 그것이 어느 경로나 승인 구분에서 오는지, 승인의 증거, 승인의 처분을 적는다 | 그 절을 적는 쪽 | 답 뒤: GitHub의 PR 기록을 읽어야 한다(이 항목의 물음). 거둔 글의 어느 문장인지: bl270_acceptance.md 1절 | (가)·(나) 어느 답에서도 걸린다 | 선행 없음(dependencies 비어 있다): 소유자의 답이 조건이다 | 6차: 거둔 글을 다시 적음 |
| 수용 기준 12 | 목록과 head, base, 합칠 수 있는지, 검사 결과, 바뀐 경로의 출처는 GitHub의 PR 기록이다: task 기록의 delivery와 저장된 사본(context/evidence/OPS-014/pr_recor… | 그 절을 적는 쪽 | 답 뒤: GitHub의 PR 기록을 읽어야 한다(이 항목의 물음). 거둔 글의 어느 문장인지: bl270_acceptance.md 1절 | (가)·(나) 어느 답에서도 걸린다 | 선행 없음(dependencies 비어 있다): 소유자의 답이 조건이다 | 6차: 거둔 글을 다시 적음 |
| 수용 기준 13 | 이 값들 가운데 하나라도 낼 수 없는 줄, 합칠 수 있는지가 정해지지 않은 줄, 검사 결과가 없는 줄은 그 절의 줄이 아니라 그 절의 실패다: 그런 PR이 하나라도 있으면 이 기준은 채워지지 않은 것이다((5)의 끝… | 그 절을 적는 쪽 | 답 뒤: GitHub의 PR 기록을 읽어야 한다(이 항목의 물음). 거둔 글의 어느 문장인지: bl270_acceptance.md 1절 | (가)·(나) 어느 답에서도 걸린다 | 선행 없음(dependencies 비어 있다): 소유자의 답이 조건이다 | 6차: 거둔 글을 다시 적음 |
| 수용 기준 14 | 돌고 있는 검사는 없는 것이 아니다: ADR-029 결정 5의 값대로 `PENDING`으로 적는다 | 그 절을 적는 쪽 | 답 뒤. 돌고 있는 검사를 실패로 세면 검사가 도는 PR이 있는 동안 이 기준을 채울 수 없다: ADR-029 결정 5의 값으로 적는다. 경우에 대어 읽은 것: bl270_acceptance.md 3절 | (가)·(나) 어느 답에서도 걸린다 | 선행 없음(dependencies 비어 있다): 소유자의 답이 조건이다 | 6차: 거둔 글을 다시 적음 |
| 수용 기준 15 | (1) 승인에 관해서는 PR마다 둘을 따로 적는다: 승인의 증거(읽은 곳이 무엇을 적는가)와 승인의 처분(그 PR의 승인이 지금 어떤 상태인가) | 그 절을 적는 쪽 | 답 뒤. 2026-12-24의 관찰의 도구는 이것을 채우지 못한다: 증거와 처분을 따로 적지 않고 빈 절을 낸 것으로 센다(Codex CLI M10). 경우에 대어 읽은 것: bl270_acceptance.md 3절 | (가)·(나) 어느 답에서도 걸린다. 처분의 값은 ADR-029 결정 5의 것이다(bl270_acceptance.md 2절) | 선행 없음(dependencies 비어 있다): 소유자의 답이 조건이다 | 6차: 증거와 처분을 가름 |
| 수용 기준 16 | 증거는 승인의 기록이 있을 수 있는 곳을 모두 읽어 읽은 곳마다 그 글이 적는 대로 적는다: PR 본문의 "승인" 절, 그 task의 delivery의 approval(main의 것과 그 PR의 head의 것: AD… | 그 절을 적는 쪽 | 답 뒤. 2026-12-24의 관찰의 도구는 이것을 채우지 못한다: 증거와 처분을 따로 적지 않고 빈 절을 낸 것으로 센다(Codex CLI M10). 경우에 대어 읽은 것: bl270_acceptance.md 3절 | (가)·(나) 어느 답에서도 걸린다. 처분의 값은 ADR-029 결정 5의 것이다(bl270_acceptance.md 2절) | 선행 없음(dependencies 비어 있다): 소유자의 답이 조건이다 | 6차: 증거와 처분을 가름 |
| 수용 기준 17 | 다음 다섯은 서로, 그리고 다른 어느 글과도 가려 적는다: 출처를 읽지 못했다, 승인을 적은 절이 없다, 승인을 아직 요청하지 않았다고 분명히 적혀 있다, 승인이 기록되어 있다, 서로 어긋나 맞춰야 한다 | 그 절을 적는 쪽 | 답 뒤. 2026-12-24의 관찰의 도구는 이것을 채우지 못한다: 증거와 처분을 따로 적지 않고 빈 절을 낸 것으로 센다(Codex CLI M10). 경우에 대어 읽은 것: bl270_acceptance.md 3절 | (가)·(나) 어느 답에서도 걸린다. 처분의 값은 ADR-029 결정 5의 것이다(bl270_acceptance.md 2절) | 선행 없음(dependencies 비어 있다): 소유자의 답이 조건이다 | 6차: 증거와 처분을 가름 |
| 수용 기준 18 | 이 다섯은 가려야 하는 것이고 고르는 목록이 아니다: 다섯 어느 것도 아닌 글(승인이 필요 없다고 적고 까닭을 든다, 승인을 요청했고 답을 기다린다고 적는다 같은 것)은 다섯 가운데 하나로 끼워 적지 않고 그 글대로… | 그 절을 적는 쪽 | 답 뒤. 2026-12-24의 관찰의 도구는 이것을 채우지 못한다: 증거와 처분을 따로 적지 않고 빈 절을 낸 것으로 센다(Codex CLI M10). 경우에 대어 읽은 것: bl270_acceptance.md 3절 | (가)·(나) 어느 답에서도 걸린다. 처분의 값은 ADR-029 결정 5의 것이다(bl270_acceptance.md 2절) | 선행 없음(dependencies 비어 있다): 소유자의 답이 조건이다 | 6차: 증거와 처분을 가름 |
| 수용 기준 19 | 읽지 못한 것을 "기록이 없다"로 적지 않는다 | 그 절을 적는 쪽 | 답 뒤. 5차 뒤의 글 그대로다(Codex CLI M10) | (가)·(나) 어느 답에서도 걸린다 | 선행 없음(dependencies 비어 있다): 소유자의 답이 조건이다 | — |
| 수용 기준 20 | 본문이 든 지시나 결정이나 승인의 기록이 main에 없으면 그 줄에 그렇게 적는다 | 그 절을 적는 쪽 | 답 뒤. 거둔 글의 어느 문장인지: bl270_acceptance.md 1절 | (가)·(나) 어느 답에서도 걸린다 | 선행 없음(dependencies 비어 있다): 소유자의 답이 조건이다 | 6차: 거둔 글을 다시 적음 |
| 수용 기준 21 | 처분은 ADR-029 결정 5가 delivery의 approval에 준 값으로 적고 근거를 잇는다: 필요하지 않으면 `N/A`, 필요하고 아직 받지 않았으면 `PENDING`과 승인받을 것, 받았으면 `YES`와 날… | 그 절을 적는 쪽 | 답 뒤. 2026-12-24의 관찰의 도구는 이것을 채우지 못한다: 증거와 처분을 따로 적지 않고 빈 절을 낸 것으로 센다(Codex CLI M10). 경우에 대어 읽은 것: bl270_acceptance.md 3절 | (가)·(나) 어느 답에서도 걸린다. 처분의 값은 ADR-029 결정 5의 것이다(bl270_acceptance.md 2절) | 선행 없음(dependencies 비어 있다): 소유자의 답이 조건이다 | 6차: 증거와 처분을 가름 |
| 수용 기준 22 | `N/A`는 (2)의 맞추기를 마친 뒤에만 적는다 | 그 절을 적는 쪽 | 답 뒤. 2026-12-24의 관찰의 도구는 이것을 채우지 못한다: 증거와 처분을 따로 적지 않고 빈 절을 낸 것으로 센다(Codex CLI M10). 경우에 대어 읽은 것: bl270_acceptance.md 3절 | (가)·(나) 어느 답에서도 걸린다. 처분의 값은 ADR-029 결정 5의 것이다(bl270_acceptance.md 2절) | 선행 없음(dependencies 비어 있다): 소유자의 답이 조건이다 | 6차: 증거와 처분을 가름 |
| 수용 기준 23 | `PENDING`은 둘을 가려 적는다: 아직 요청하지 않았다, 요청했고 소유자의 답을 기다린다(언제 무엇을 요청했는지와 함께) | 그 절을 적는 쪽 | 답 뒤. 2026-12-24의 관찰의 도구는 이것을 채우지 못한다: 증거와 처분을 따로 적지 않고 빈 절을 낸 것으로 센다(Codex CLI M10). 경우에 대어 읽은 것: bl270_acceptance.md 3절 | (가)·(나) 어느 답에서도 걸린다. 처분의 값은 ADR-029 결정 5의 것이다(bl270_acceptance.md 2절) | 선행 없음(dependencies 비어 있다): 소유자의 답이 조건이다 | 6차: 증거와 처분을 가름 |
| 수용 기준 24 | `YES`는 승인의 기록을 읽고(파일 이름으로 찾은 것만으로는 아니다) 본 head에서 그 PR이 실제로 바꾼 것에 대어 그 기록의 범위가 덮는 것을 본 뒤에만 적는다: 그 기록이 본문의 절 밖에 있어도(delive… | 그 절을 적는 쪽 | 답 뒤. 그 도구는 채우지 못한다: 기록을 파일 이름으로 찾고 읽지 않으며 고른 절 밖의 승인을 보지 않는다(도구의 머리, Claude reviewer R6-L1 (b)). 경우에 대어 읽은 것: bl270_acceptance.md 3절 | (가)·(나) 어느 답에서도 걸린다. `YES`는 ADR-029 결정 5의 값이고 "근거 없는 `YES`는 없다" | 선행 없음(dependencies 비어 있다): 소유자의 답이 조건이다 | 6차: 증거와 처분을 가름 |
| 수용 기준 25 | 세 값 어느 것도 근거로 세울 수 없으면 값을 적지 않고 "정하지 못했다"와 까닭을 적는다(ADR-029에는 그 값이 없다: 근거 없는 값을 적지 않는다는 그 결정의 문장대로다) | 그 절을 적는 쪽 | 답 뒤. 2026-12-24의 관찰의 도구는 이것을 채우지 못한다: 증거와 처분을 따로 적지 않고 빈 절을 낸 것으로 센다(Codex CLI M10). 경우에 대어 읽은 것: bl270_acceptance.md 3절 | (가)·(나) 어느 답에서도 걸린다. 처분의 값은 ADR-029 결정 5의 것이다(bl270_acceptance.md 2절) | 선행 없음(dependencies 비어 있다): 소유자의 답이 조건이다 | 6차: 증거와 처분을 가름 |
| 수용 기준 26 | 세 값으로 적을 수 없는 다른 처분(소유자가 거절했다, 범위의 일부만 승인했다 같은 것)은 세 값에 끼워 맞추지 않고 읽은 근거와 함께 있는 그대로 적는다 | 그 절을 적는 쪽 | 답 뒤. 2026-12-24의 관찰의 도구는 이것을 채우지 못한다: 증거와 처분을 따로 적지 않고 빈 절을 낸 것으로 센다(Codex CLI M10). 경우에 대어 읽은 것: bl270_acceptance.md 3절 | (가)·(나) 어느 답에서도 걸린다. 처분의 값은 ADR-029 결정 5의 것이다(bl270_acceptance.md 2절) | 선행 없음(dependencies 비어 있다): 소유자의 답이 조건이다 | 6차: 증거와 처분을 가름 |
| 수용 기준 27 | 정하지 못한 것은 적어도 다음이다: 읽어야 하는 곳 가운데 읽지 못한 곳이 있다(나머지가 무엇을 적든), 증거가 서로 어긋나거나 증거와 (2)의 값이 어긋난다(맞출 때까지), 승인이 필요한데 승인을 적은 절이 없고 … | 그 절을 적는 쪽 | 답 뒤. 2026-12-24의 관찰의 도구는 이것을 채우지 못한다: 증거와 처분을 따로 적지 않고 빈 절을 낸 것으로 센다(Codex CLI M10). 경우에 대어 읽은 것: bl270_acceptance.md 3절 | (가)·(나) 어느 답에서도 걸린다. 처분의 값은 ADR-029 결정 5의 것이다(bl270_acceptance.md 2절) | 선행 없음(dependencies 비어 있다): 소유자의 답이 조건이다 | 6차: 증거와 처분을 가름 |
| 수용 기준 28 | 정하지 못한 PR이 하나라도 있으면 그 절의 그 부분은 끝난 것이 아니다 | 그 절을 적는 쪽 | 답 뒤. 2026-12-24의 관찰의 도구는 이것을 채우지 못한다: 증거와 처분을 따로 적지 않고 빈 절을 낸 것으로 센다(Codex CLI M10). 경우에 대어 읽은 것: bl270_acceptance.md 3절 | (가)·(나) 어느 답에서도 걸린다. 처분의 값은 ADR-029 결정 5의 것이다(bl270_acceptance.md 2절) | 선행 없음(dependencies 비어 있다): 소유자의 답이 조건이다 | 6차: 증거와 처분을 가름 |
| 수용 기준 29 | 근거가 있는 `N/A`, `PENDING`(두 갈래 모두), `YES`, 있는 그대로 적은 다른 처분은 정해진 것이다: 기다리는 요청을 기다린다고 적은 것은 그 절의 실패가 아니고, 승인을 적은 절이 없는 것은 (2… | 그 절을 적는 쪽 | 답 뒤. 2026-12-24의 관찰의 도구는 이것을 채우지 못한다: 증거와 처분을 따로 적지 않고 빈 절을 낸 것으로 센다(Codex CLI M10). 경우에 대어 읽은 것: bl270_acceptance.md 3절 | (가)·(나) 어느 답에서도 걸린다. 처분의 값은 ADR-029 결정 5의 것이다(bl270_acceptance.md 2절) | 선행 없음(dependencies 비어 있다): 소유자의 답이 조건이다 | 6차: 증거와 처분을 가름 |
| 수용 기준 30 | (2) "명시 승인이 필요하지 않다"는 값은 그 PR이 실제로 바꾼 범위를 승인의 근거(그 task를 가리키는 main의 registry 항목의 승인 구분과 수용 기준, AGENTS.md의 "조건을 채워도 명시 승인… | 그 절을 적는 쪽 | 답 뒤. 그 도구는 채우지 못한다: 바뀐 범위를 승인의 근거에 대지 않고, 표에 없는 경로를 가벼운 쪽으로 적는다(Codex CLI M14, Claude reviewer R5-L1). "main의"를 다시 적었다(Claude reviewer R6-L1 (d)) | (가)·(나) 어느 답에서도 걸린다 | 선행 없음(dependencies 비어 있다): 소유자의 답이 조건이다 | 6차: 거둔 글을 다시 적음 |
| 수용 기준 31 | registry의 근거는 main의 것이다: 그 PR이 자기 항목을 고치거나 더해도 그 PR의 것에 대지 않고, main에 그 task를 가리키는 항목이 없으면 registry에서 오는 근거가 없다고 적는다(항목이 … | 그 절을 적는 쪽 | 답 뒤. 그 도구는 채우지 못한다: main에 그 task를 가리키는 항목이 없어도 "no"를 낸다(저장된 PR #53의 줄. Codex CLI L15) | (가)·(나) 어느 답에서도 걸린다 | 선행 없음(dependencies 비어 있다): 소유자의 답이 조건이다 | 6차: 거둔 글을 다시 적음 |
| 수용 기준 32 | 가르지 못했거나 표에 없는 변경은 필요한 쪽으로 적는다 | 그 절을 적는 쪽 | 답 뒤. 그 도구는 채우지 못한다(Codex CLI M14, Claude reviewer R5-L1). 5차 뒤의 글 그대로다 | (가)·(나) 어느 답에서도 걸린다 | 선행 없음(dependencies 비어 있다): 소유자의 답이 조건이다 | — |
| 수용 기준 33 | task의 항목이 `no`로 적은 범위를 넘는 변경(인증·인증서·식별의 code 같은 것)이 든 경우를 회귀 사례로 두고, 그 사례들에 돌린 결과가 증거에 있다 | 그 절을 적는 쪽 | 답 뒤. 그 도구는 채우지 못한다(Codex CLI M14, Claude reviewer R5-L1). 5차 뒤의 글 그대로다 | (가)·(나) 어느 답에서도 걸린다 | 선행 없음(dependencies 비어 있다): 소유자의 답이 조건이다 | — |
| 수용 기준 34 | (3) 바뀐 경로는 본 head의 것이다: 경로를 모은 뒤에 head를 다시 확인해 바뀌었으면 다시 읽거나, 본 revision에 대어 경로를 낸다 | 그 절을 적는 쪽 | 답 뒤. 그 도구는 채우지 못한다: 경로를 모은 뒤에 head를 다시 보지 않는다(Codex CLI L14). 5차 뒤의 글 그대로다 | (가)·(나) 어느 답에서도 걸린다 | 선행 없음(dependencies 비어 있다): 소유자의 답이 조건이다 | — |
| 수용 기준 35 | (4) 도구로 읽으면, 그 도구를 이 절에 쓰기에 앞서 이 저장소가 실제로 가진 파일(mise.toml, buf.yaml, buf.gen.yaml, vacuum-ruleset.yaml, lint와 검사의 설정, co… | 그 절을 적는 쪽 | 답 뒤. 그 도구는 채우지 못한다(Claude reviewer R5-L1·R5-L2가 보인 것이다). 5차 뒤의 글 그대로다 | (가)·(나) 어느 답에서도 걸린다 | 선행 없음(dependencies 비어 있다): 소유자의 답이 조건이다 | — |
| 수용 기준 36 | 본문이 끌어낸 값보다 무겁게 적은 것도 어긋남으로 적는다 | 그 절을 적는 쪽 | 답 뒤. 그 도구는 채우지 못한다(Claude reviewer R5-L1·R5-L2가 보인 것이다). 5차 뒤의 글 그대로다 | (가)·(나) 어느 답에서도 걸린다 | 선행 없음(dependencies 비어 있다): 소유자의 답이 조건이다 | — |
| 수용 기준 37 | PR의 task를 head branch의 이름만으로 정하지 않고, 다른 저장소에서 온 PR을 가린다 | 그 절을 적는 쪽 | 답 뒤. 그 도구는 채우지 못한다(Claude reviewer R5-L1·R5-L2가 보인 것이다). 5차 뒤의 글 그대로다 | (가)·(나) 어느 답에서도 걸린다 | 선행 없음(dependencies 비어 있다): 소유자의 답이 조건이다 | — |
| 수용 기준 38 | 본문이 든 "결정 N"이 어느 문서의 결정인지를 가리고, ADR의 결정을 main의 소유자 기록에 없는 것이라고 적지 않는다 | 그 절을 적는 쪽 | 답 뒤. 그 도구는 채우지 못한다(Claude reviewer R5-L1·R5-L2가 보인 것이다). 5차 뒤의 글 그대로다 | (가)·(나) 어느 답에서도 걸린다 | 선행 없음(dependencies 비어 있다): 소유자의 답이 조건이다 | — |
| 수용 기준 39 | 승인 기록 파일(이름에 OWNER_APPROVAL이 든 것)을 든 본문을 지시를 들지 않은 것으로 적지 않는다 | 그 절을 적는 쪽 | 답 뒤. 그 도구는 채우지 못한다(Claude reviewer R5-L1·R5-L2가 보인 것이다). 5차 뒤의 글 그대로다 | (가)·(나) 어느 답에서도 걸린다 | 선행 없음(dependencies 비어 있다): 소유자의 답이 조건이다 | — |
| 수용 기준 40 | 합칠 수 있는지가 정해지지 않았거나 검사 결과가 없는 줄은 낸 것으로 세지 않는다(위 꼴의 실패의 문장대로이고, 도구로 읽지 않아도 같다) | 그 절을 적는 쪽 | 답 뒤. 괄호를 더했다: 실패의 문장은 도구로 읽지 않아도 같다(Claude reviewer R6-L1 (c)). 거둔 글의 어느 문장인지: bl270_acceptance.md 1절 | (가)·(나) 어느 답에서도 걸린다 | 선행 없음(dependencies 비어 있다): 소유자의 답이 조건이다 | 6차: 거둔 글을 다시 적음 |
| 수용 기준 41 | 읽는 저장소가 이 저장소인지 확인한다(scripts/pr-audit.py가 origin으로 확인하는 것과 같이) | 그 절을 적는 쪽 | 답 뒤. 그 도구는 채우지 못한다(Claude reviewer R5-L1·R5-L2가 보인 것이다). 5차 뒤의 글 그대로다 | (가)·(나) 어느 답에서도 걸린다 | 선행 없음(dependencies 비어 있다): 소유자의 답이 조건이다 | — |
| 수용 기준 42 | (5) 이 항목은 그 절이 읽은 시각, 그때의 main의 commit, 다시 읽는 규칙과 함께 HANDOFF에 있는 때에 채워진다 | 그 절을 적는 쪽 | 답 뒤. 5차 뒤의 글 그대로다 | 어느 답에서도: 그 절이 읽은 시각, main의 commit, 다시 읽는 규칙과 함께 있으면 끝난다. 그 뒤의 다시 읽기는 이 항목의 일이 아니다(Claude reviewer R5-L5) | 선행 없음(dependencies 비어 있다): 소유자의 답이 조건이다 | — |
| 수용 기준 43 | 그 절을 적는 변경은 읽은 것을 증거에 함께 둔다(개인 정보는 빼고) | 그 절을 적는 쪽 | 답 뒤. 거둔 글의 어느 문장인지: bl270_acceptance.md 1절 | (가)·(나) 어느 답에서도 걸린다 | 선행 없음(dependencies 비어 있다): 소유자의 답이 조건이다 | 6차: 거둔 글을 다시 적음 |
| 수용 기준 44 | 그 뒤에 다시 읽는 것은 ADR-029의 경계 점검에 실려 가고, 닫힌 이 항목의 일이 아니다 | 그 절을 적는 쪽 | 답 뒤. 5차 뒤의 글 그대로다 | 어느 답에서도: 그 절이 읽은 시각, main의 commit, 다시 읽는 규칙과 함께 있으면 끝난다. 그 뒤의 다시 읽기는 이 항목의 일이 아니다(Claude reviewer R5-L5) | 선행 없음(dependencies 비어 있다): 소유자의 답이 조건이다 | — |
| 수용 기준 45 | PR 안에서 적는 그 절은 그 PR 자신의 head와 검사 결과를 적지 못한다는 것을 그 절에 적는다. | 그 절을 적는 쪽 | 답 뒤. 5차 뒤의 글 그대로다 | 어느 답에서도: 그 절이 읽은 시각, main의 commit, 다시 읽는 규칙과 함께 있으면 끝난다. 그 뒤의 다시 읽기는 이 항목의 일이 아니다(Claude reviewer R5-L5) | 선행 없음(dependencies 비어 있다): 소유자의 답이 조건이다 | — |
| 줄 `instr7-8-parallel-dev-state-and-speed-measurement / 병렬 개발 상태의 인계 기록` | HANDOFF에 미병합·승인 대기 PR의 지금 상태를 적는다(후보 `ops:instr7-8-parallel-dev-state-and-speed-measurement`의 수용 기준의 뒤 구절). 2026-12-25에 … | 답이 정한 쪽((가): 그 읽기를 가질 수 있게 된 항목의 task. (나): 답이 이름한 쪽) | 지금은 아니다: GitHub의 PR 기록과 소유자의 로그인이 있어야 하고, backlog 항목이 그것을 읽어도 되는지가 이 항목의 물음이다 | (가)·(나)에서 그 절을 적는다. 적지 않기로 하는 답이면 이 기준은 걸리지 않고 그 답대로 다시 가른다(registry 규칙 10: `decision` 항목이 실은 기준은 하기로 정한 때의 것이다) | 소유자의 답: 활성화 조건이다(dependencies는 비어 있다: 다른 항목이나 task의 뒤가 아니다) | 5차: 구절을 옮김 |
| 줄 `물음: 규칙의 글과 GitHub의 PR 기록` | registry 규칙 3과 ADR-036 적용 세부 12 (다)·(마)가 ADR-029의 경계 점검이 이미 읽는 GitHub의 PR 기록을 이름하게 할지: (가) 이름하게 한다(ADR의 글을 고치는 변경: merge… | 소유자가 답한다. 답 뒤의 일은 그 답이 정한 쪽 | 답이 입력이다(NEEDS_APPROVAL) | (가)·(나): 수용 기준 4–6 | 선행 없음(dependencies 비어 있다): 소유자의 답이 조건이다 | — |
| 줄 `OPS-014 독립 리뷰 7차 / Codex CLI L17` | 거둔 글의 표(context/evidence/OPS-014/bl270_acceptance.md 1절의 15·16째 줄)가 증거의 꼴을 지킨 것보다 넉넉하게 적는다(low). 앞의 BL-156은 모은 입력을 tree에… | 소유자가 답한다. 답 뒤의 일은 그 답이 정한 쪽 | 답이 입력이다(NEEDS_APPROVAL) | — | 선행 없음(dependencies 비어 있다): 소유자의 답이 조건이다 | — |
| 줄 `OPS-014 독립 리뷰 7차 / Codex CLI L18` | 경우의 표(context/evidence/OPS-014/bl270_acceptance.md 3절)의 한 줄이 받은 승인의 범위 밖의 변경을 읽지 않은 승인과 한데 묶어 조건 없이 "끝나지 않았다"로 적는다(low).… | 소유자가 답한다. 답 뒤의 일은 그 답이 정한 쪽 | 답이 입력이다(NEEDS_APPROVAL) | — | 선행 없음(dependencies 비어 있다): 소유자의 답이 조건이다 | — |
| 줄 `OPS-014 독립 리뷰 7차 / Claude reviewer R7-L1 (a)` | 소유자의 기록이 그 PR의 head에만 있는 경우(low). 읽는 곳은 본문의 절, task의 delivery의 approval(main의 것과 PR의 head의 것), main의 소유자 기록이다. 경우의 표(con… | 소유자가 답한다. 답 뒤의 일은 그 답이 정한 쪽 | 답이 입력이다(NEEDS_APPROVAL) | — | 선행 없음(dependencies 비어 있다): 소유자의 답이 조건이다 | — |
| 줄 `OPS-014 독립 리뷰 7차 / Claude reviewer R7-L1 (b)` | 읽은 승인이 덮지 않는 변경(low). 수용 기준은 그 변경이 `YES`가 아니라고만 적고 경우의 표(context/evidence/OPS-014/bl270_acceptance.md 3절)는 "끝나지 않았다"로 적는… | 소유자가 답한다. 답 뒤의 일은 그 답이 정한 쪽 | 답이 입력이다(NEEDS_APPROVAL) | — | 선행 없음(dependencies 비어 있다): 소유자의 답이 조건이다 | — |
| 줄 `OPS-014 독립 리뷰 7차 / Claude reviewer R7-L1 (c)` | 검사가 시작되지 않은 head(low). "검사 결과가 없는 줄"은 그 기준 전체의 실패이고 돌고 있는 검사만 뺀다. 돌고 있는 검사 없이 검사 결과가 없는 head가 있을 수 있다: CI를 건너뛰게 적은 commi… | 소유자가 답한다. 답 뒤의 일은 그 답이 정한 쪽 | 답이 입력이다(NEEDS_APPROVAL) | — | 선행 없음(dependencies 비어 있다): 소유자의 답이 조건이다 | — |
| 줄 `OPS-014 독립 리뷰 7차 / Claude reviewer R7-L1 (d)` | 본문의 출처(low). 출처가 GitHub의 PR 기록이라고 적은 값은 목록, head, base, 합칠 수 있는지, 검사 결과, 바뀐 경로다. 본문은 그 목록에 없고 저장된 사본은 그 값들에 대해서만 빠진다. 거둔… | 소유자가 답한다. 답 뒤의 일은 그 답이 정한 쪽 | 답이 입력이다(NEEDS_APPROVAL) | — | 선행 없음(dependencies 비어 있다): 소유자의 답이 조건이다 | — |
| 줄 `OPS-014 독립 리뷰 7차 / Claude reviewer R7-L1 (e)` | tree에 있는 delivery의 값(low). delivery가 읽는 곳이 되었는데 경우의 표는 저장된 본문만 썼다. 기록에는 값의 대응이 내다보지 않은 것이 셋 있다: main의 OPS-005의 `NO 요청 전이… | 소유자가 답한다. 답 뒤의 일은 그 답이 정한 쪽 | 답이 입력이다(NEEDS_APPROVAL) | — | 선행 없음(dependencies 비어 있다): 소유자의 답이 조건이다 | — |
| 줄 `OPS-014 독립 리뷰 7차 / Claude reviewer R7-L1 (f)` | 절이 승인이 필요하다고 적고 요청에 관해서는 아무것도 적지 않으며 다른 곳에도 기록이 없는 경우(low). `PENDING`은 근거를 댈 수 있으나 두 갈래(요청하지 않았다, 요청하고 기다린다) 어느 쪽도 근거를 댈… | 소유자가 답한다. 답 뒤의 일은 그 답이 정한 쪽 | 답이 입력이다(NEEDS_APPROVAL) | — | 선행 없음(dependencies 비어 있다): 소유자의 답이 조건이다 | — |
| 순서를 적은 말(`note`, OPS-014) | 2026-12-25: 등록했다(OPS-014, 독립 리뷰 5차 뒤 | — | — | — | note의 날짜 표시다 | — |
| 순서를 적은 말(`note`, BL-156) | BL-156은 이 항목을 기다리지 않는다 | — | — | — | dependencies에 없다. 읽은 것: 기다리지 않는다고 적은 문장이다 | — |

## BL-212 — READY, `no`, task OPS-010, 목표 P1

P1 gate 보고서(PR #49)의 독립 리뷰 4차가 남긴 low 가운데 재판정 없이 고칠 수 있는 둘: 증거 README 일관성 표의 줄 번호 셋, reviewer를 적지 않은 인용

dependencies: 없다

| 어디 | 글 | 지는 쪽 | 닿는 입력으로 그 task의 범위에서 | 허락된 답마다 | 선행과 dependencies | 이 수정에서 |
|---|---|---|---|---|---|---|
| 수용 기준 1 | context/evidence/P1-GATE/README.md의 일관성 표에서 틀린 줄 번호 셋이 맞는 줄을 가리킨다 | task OPS-010 | 예: pr_records.md와 원격 branch agent/P1-GATE-4의 f98066e | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 수용 기준 2 | 원인 분석의 "2차 N1·N2"가 어느 reviewer의 것인지 적는다 | task OPS-010 | 예: pr_records.md와 원격 branch agent/P1-GATE-4의 f98066e | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 수용 기준 3 | 2026-12-24(독립 리뷰 2차 뒤의 수정): 읽을 것을 적는다 | task OPS-010 | 예: pr_records.md와 원격 branch agent/P1-GATE-4의 f98066e | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 수용 기준 4 | "2차 N1·N2"가 어느 reviewer의 것인지를 가르는 문장은 PR #49의 리뷰 기록에 있었고 context/evidence/OPS-014/pr_records.md에 옮겨 두었다(2026-12-24에 읽은 것… | task OPS-010 | 예: pr_records.md와 원격 branch agent/P1-GATE-4의 f98066e | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 수용 기준 5 | 줄 번호는 그 점검표가 적은 대로 3차 수정 commit(f98066e)의 것이다: 그 commit은 원격 branch agent/P1-GATE-4에 있다 | task OPS-010 | 예: pr_records.md와 원격 branch agent/P1-GATE-4의 f98066e | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 수용 기준 6 | reviewer가 든 셋이 어느 줄인지는 4차 보고서에 있었고 그 원문은 저장소에 없어, 표의 줄 번호를 모두 그 commit의 파일에 대어 보고 틀린 것을 고친다. | task OPS-010 | 예: pr_records.md와 원격 branch agent/P1-GATE-4의 f98066e | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `일관성 표의 줄 번호` | P1-GATE 증거 README의 일관성 표에서 줄 번호 셋이 틀렸다 | task OPS-010 | 예: pr_records.md와 원격 branch agent/P1-GATE-4의 f98066e | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `reviewer 없는 인용` | 원인 분석이 "2차 N1·N2"를 어느 reviewer의 것인지 없이 든다 | task OPS-010 | 예: pr_records.md와 원격 branch agent/P1-GATE-4의 f98066e | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 순서를 적은 말(`description`, BL-202) | 긴 low 넷 가운데 문장만 고치면 되는 둘이다(나머지 둘은 재판정을 기다린다: BL-202) | — | — | — | dependencies에 없다. 읽은 것: 다른 항목의 기다림이나 이 항목의 범위 밖으로 뺀 일을 적은 말이다: 이 항목의 일은 그것을 기다리지 않는다 | — |
| 순서를 적은 말(`target_milestone`, OPS-009) | OPS-009(PR #48)가 main에 들어온 뒤, P1 gate의 재판정 보고 전 | — | — | — | 끝난 task다(DONE) | — |
| 순서를 적은 말(`activation_condition`, OPS-010) | 지금 할 수 있다(task OPS-010: TODO이고 선행 task OPS-009는 DONE이다) | — | — | — | 이 항목의 task다 | — |
| 순서를 적은 말(`activation_condition`, OPS-009) | 지금 할 수 있다(task OPS-010: TODO이고 선행 task OPS-009는 DONE이다) | — | — | — | 끝난 task다(DONE) | — |
| 순서를 적은 말(`deferral_reason`, OPS-010) | task OPS-010이 OPS-009를 기다린다 | — | — | — | 이 항목의 task다 | — |
| 순서를 적은 말(`deferral_reason`, OPS-009) | task OPS-010이 OPS-009를 기다린다 | — | — | — | 끝난 task다(DONE) | — |
| 순서를 적은 말(`note`, OPS-009) | 기다리던 것은 "OPS-009(PR #48)가 main에 들어와 DONE으로 기록되는 것" 하나였고 그것은 main b0eca3d에서 채 | — | — | — | 끝난 task다(DONE) | — |
| 순서를 적은 말(`note`, OPS-014) | 2026-12-24(OPS-014, 독립 리뷰 2차 뒤): READY를 줄마다 다시 보았다(독립 리뷰 2차의 Codex CLI M10: 줄마 | — | — | — | note의 날짜 표시다 | — |

## BL-214 — READY, `no`, task OPS-010, 목표 P1

PR #48(OPS-009) 독립 리뷰 3차의 low 가운데 이 변경에서 고치지 않은 둘: approval_basis의 파일:줄 인용은 그 파일이 바뀌면 낡는다, PR #48의 본문이 옛 수를 적는다

dependencies: 없다

| 어디 | 글 | 지는 쪽 | 닿는 입력으로 그 task의 범위에서 | 허락된 답마다 | 선행과 dependencies | 이 수정에서 |
|---|---|---|---|---|---|---|
| 수용 기준 1 | (1) task OPS-010의 변경이 registry가 인용하는 파일을 고친 뒤 `context/evidence/OPS-009/registry_rules_check.py`의 R17이 0건이고 그 출력이 그 변경의 … | task OPS-010 | 예: registry_rules_check.py와 pr_records.md | 소유자의 대안이 없다 | 같은 task(OPS-010)의 변경 안의 순서다: 다른 항목을 기다리지 않는다 | — |
| 수용 기준 2 | 그 뒤로 registry가 인용하는 파일을 고치는 변경이 R17을 돌린다는 것이 ADR-036 적용 세부 9의 절차대로 그 변경의 기록에 있다 | task OPS-010 | 예: registry_rules_check.py와 pr_records.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 수용 기준 3 | (2) PR #48의 본문이 그때의 registry의 수를 적는다: merge 전에 고쳐졌으면 이 줄은 채워진 것이고 OPS-010이 그것을 확인해 적는다 | task OPS-010 | 예: registry_rules_check.py와 pr_records.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 수용 기준 4 | 2026-12-24(독립 리뷰 1차 뒤의 수정: 지금의 main과 대조): (2)는 채워져 있다 | task OPS-010 | 예: registry_rules_check.py와 pr_records.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 수용 기준 5 | PR #48의 본문은 지금 "처음 올린 commit에서는 181항목(열린 것 125, 열린 High 23, Critical 0)이었고, `880a61b`에서는 229항목 …"으로 그때의 수와 뒤의 수를 갈라 적는다(… | task OPS-010 | 예: registry_rules_check.py와 pr_records.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 수용 기준 6 | 그 PR은 2026-12-24T06:09:16Z에 merge되었고, 본문이 고쳐진 때가 그 앞인지 뒤인지는 확인하지 않았다) | task OPS-010 | 예: registry_rules_check.py와 pr_records.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 수용 기준 7 | 남은 것은 (1)과, 이 확인을 OPS-010의 기록에 적는 것이다 | task OPS-010 | 예: registry_rules_check.py와 pr_records.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 수용 기준 8 | 2026-12-24(독립 리뷰 2차 뒤의 수정): 위에 따온 PR #48 본문의 문장은 context/evidence/OPS-014/pr_records.md에 옮겨 두었다: (2)를 확인해 적는 데 읽을 것은 그 파… | task OPS-010 | 예: registry_rules_check.py와 pr_records.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `R3-9` | approval_basis가 곧 바뀔 파일의 파일:줄을 인용한다(예: BL-105 → context/ACTIVE_TASKS.yaml, BL-039·044·051·185 → ADR-013). 3차, 새 문맥 Claud… | task OPS-010 | 예: registry_rules_check.py와 pr_records.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `L12 (PR 본문)` | PR #48의 본문이 181 항목·Critical 0을 적는다. 3차, Codex CLI. 같은 지적의 다른 부분(BL-199가 PR #37을 충돌 상태와 승인 대기로 적던 것)은 이 변경에서 고쳤다 | main에서 끝났거나 닫혔다: 그 task가 확인해 적는다 | 예(tree) | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 순서를 적은 말(`target_milestone`, OPS-009) | OPS-009(PR #48)가 main에 들어온 뒤, P1 gate의 재판정 보고 전 | — | — | — | 끝난 task다(DONE) | — |
| 순서를 적은 말(`activation_condition`, OPS-010) | 지금 할 수 있다(task OPS-010: TODO이고 선행 task OPS-009는 DONE이다) | — | — | — | 이 항목의 task다 | — |
| 순서를 적은 말(`activation_condition`, OPS-009) | 지금 할 수 있다(task OPS-010: TODO이고 선행 task OPS-009는 DONE이다) | — | — | — | 끝난 task다(DONE) | — |
| 순서를 적은 말(`acceptance_criteria`, OPS-010) | (1) task OPS-010의 변경이 registry가 인용하는 파일을 고친 뒤 `context/evidence/OPS-009/regi | — | — | — | 이 항목의 task다 | — |
| 순서를 적은 말(`deferral_reason`, OPS-010) | task OPS-010이 OPS-009를 기다린다 | — | — | — | 이 항목의 task다 | — |
| 순서를 적은 말(`deferral_reason`, OPS-009) | task OPS-010이 OPS-009를 기다린다 | — | — | — | 끝난 task다(DONE) | — |
| 순서를 적은 말(`note`, OPS-009) | 기다리던 것은 "OPS-009(PR #48)가 main에 들어와 DONE으로 기록되는 것" 하나였고 그것은 main b0eca3d에서 채 | — | — | — | 끝난 task다(DONE) | — |
| 순서를 적은 말(`note`, OPS-010) | 이 항목의 (1)이 적은 것(task OPS-010의 변경이 인용된 파일을 고친 뒤의 확인)은 그대로 그 task의 일이다 | — | — | — | 이 항목의 task다 | — |
| 순서를 적은 말(`note`, OPS-014) | 2026-12-24(OPS-014, 독립 리뷰 1차 뒤): (2)(PR #48의 본문의 옛 수)는 지금 고쳐져 있다: 수용 기준에 그 사실을 | — | — | — | note의 날짜 표시다 | — |

## BL-116 — SCHEDULED, `no`, task 없음, 목표 P2

UI 명세 가운데 P2의 화면: /providers, /integrations, /sessions와 /runs/:id의 최소 (나머지 화면은 그 data가 생기는 Phase의 항목으로 나눴다)

dependencies: 4개 — BL-024(WS terminal 계약: 소유자의 답 전에는 terminal attach의 화면을 시작하지 않는다) / BL-259(terminal의 library: 그 답 전에는 브라우저의 terminal 화면을 시작하지 않는다) / task catalog의 P2-011(Worker의 inventory 보고와 provider 목록 API: /providers… / task catalog의 P2-012(세션과 run의 기록·상태, 시작·취소의 REST, 장비의 drain: /sessions…

| 어디 | 글 | 지는 쪽 | 닿는 입력으로 그 task의 범위에서 | 허락된 답마다 | 선행과 dependencies | 이 수정에서 |
|---|---|---|---|---|---|---|
| 수용 기준 1 | 항목마다 실제 API의 data로 card나 열이 보이고, 없는 값은 명세대로 "not connected / unknown"으로 보인다 | task catalog의 P2-014(화면). /integrations는 P2-015, terminal attach는 P2-005 | P2의 일이다(SCHEDULED): 화면이 부르는 API가 먼저다 | terminal attach만 BL-024·BL-259의 답에 묶여 있다 | P2-011·P2-012(P2-014의 화면), BL-024·BL-259(terminal attach): dependencies에 있다 | — |
| 수용 기준 2 | P2의 계획 문서에 P2의 route(/providers, /integrations)가 task로 있고 실제 API로 동작한다 | task catalog의 P2-014(화면). /integrations는 P2-015, terminal attach는 P2-005 | P2의 일이다(SCHEDULED): 화면이 부르는 API가 먼저다 | terminal attach만 BL-024·BL-259의 답에 묶여 있다 | /providers의 화면: P2-011(3차 뒤에 dependencies에 적었다). /integrations는 P2-015가 한다 | 선행을 더함 |
| 수용 기준 3 | 2026-12-24에 더한 범위: `/sessions`(P2에 더한 route)와 `/runs/:id`의 최소(한 run의 상태와 event)도 같은 기준이다 | task catalog의 P2-014(화면). /integrations는 P2-015, terminal attach는 P2-005 | P2의 일이다(SCHEDULED): 화면이 부르는 API가 먼저다 | terminal attach만 BL-024·BL-259의 답에 묶여 있다 | /sessions와 /runs/:id의 최소: P2-012(3차 뒤에 dependencies에 적었다) | 선행을 더함 |
| 수용 기준 4 | Discovered 세션의 줄에는 제어가 없다 | task catalog의 P2-014(화면). /integrations는 P2-015, terminal attach는 P2-005 | P2의 일이다(SCHEDULED): 화면이 부르는 API가 먼저다 | terminal attach만 BL-024·BL-259의 답에 묶여 있다 | P2-011·P2-012(P2-014의 화면), BL-024·BL-259(terminal attach): dependencies에 있다 | — |
| 수용 기준 5 | 2026-12-24(독립 리뷰 1차 뒤의 수정): BL-224에서 옮겨 온 P2의 줄(Worker의 capability 표시, Worker drain 조작, 비용 값의 구분 표시, 짧은 수명의 terminal att… | task catalog의 P2-014(화면). /integrations는 P2-015, terminal attach는 P2-005 | P2의 일이다(SCHEDULED): 화면이 부르는 API가 먼저다 | terminal attach만 BL-024·BL-259의 답에 묶여 있다 | capability 표시는 P2-011, drain 조작과 비용 값의 구분은 P2-012, terminal attach는 BL-024·BL-259: dependencies에 있다 | — |
| 수용 기준 6 | terminal attach의 화면은 BL-024와 BL-259의 답 뒤에만 시작한다. | task catalog의 P2-014(화면). /integrations는 P2-015, terminal attach는 P2-005 | P2의 일이다(SCHEDULED): 화면이 부르는 API가 먼저다 | 그 두 답 전에는 terminal attach의 화면을 시작하지 않는다 | BL-024, BL-259: dependencies에 있다 | — |
| 옮겨 실은 글 `ui-remaining-routes`의 옮긴 구절 → BL-224 | 각 Phase의 계획 문서에 그 Phase의 route가 task로 있고 실제 API로 동작한다. | BL-224(P2 뒤의 route). P2의 route는 수용 기준 2가 적는다 | P2의 일이다(SCHEDULED): 화면이 부르는 API가 먼저다 | terminal attach만 BL-024·BL-259의 답에 묶여 있다 | P2-011·P2-012(P2-014의 화면), BL-024·BL-259(terminal attach): dependencies에 있다 | — |
| 줄 `ui-remaining-routes` | UI 명세의 나머지 화면 열 개와 자연어 명령·terminal attach는 뒤 Phase다 | task catalog의 P2-014(화면). /integrations는 P2-015, terminal attach는 P2-005 | P2의 일이다(SCHEDULED): 화면이 부르는 API가 먼저다 | terminal attach만 BL-024·BL-259의 답에 묶여 있다 | P2-011·P2-012(P2-014의 화면), BL-024·BL-259(terminal attach): dependencies에 있다 | — |
| 줄 `ui-remaining-routes / /providers, /integrations` | adapter·credential reference·plugin 승인 | task catalog의 P2-014(화면). /integrations는 P2-015, terminal attach는 P2-005 | P2의 일이다(SCHEDULED): 화면이 부르는 API가 먼저다 | terminal attach만 BL-024·BL-259의 답에 묶여 있다 | P2-011·P2-012(P2-014의 화면), BL-024·BL-259(terminal attach): dependencies에 있다 | — |
| 줄 `/sessions` | 세션의 목록과 상태(Managed와 Discovered). 2026-12-24에 더했다(소유자 지시 28 §9) | task catalog의 P2-014(화면). /integrations는 P2-015, terminal attach는 P2-005 | P2의 일이다(SCHEDULED): 화면이 부르는 API가 먼저다 | terminal attach만 BL-024·BL-259의 답에 묶여 있다 | P2-011·P2-012(P2-014의 화면), BL-024·BL-259(terminal attach): dependencies에 있다 | — |
| 줄 `/runs/:id의 최소` | 한 run의 상태와 event. timeline stream 등 나머지는 BL-224의 줄에 남는다 | task catalog의 P2-014(화면). /integrations는 P2-015, terminal attach는 P2-005 | P2의 일이다(SCHEDULED): 화면이 부르는 API가 먼저다 | terminal attach만 BL-024·BL-259의 답에 묶여 있다 | P2-011·P2-012(P2-014의 화면), BL-024·BL-259(terminal attach): dependencies에 있다 | — |
| 줄 `ui-spec-overview-workers-gaps / /workers capability` | Worker의 capability 표시 | task catalog의 P2-014(화면). /integrations는 P2-015, terminal attach는 P2-005 | P2의 일이다(SCHEDULED): 화면이 부르는 API가 먼저다 | terminal attach만 BL-024·BL-259의 답에 묶여 있다 | P2-011·P2-012(P2-014의 화면), BL-024·BL-259(terminal attach): dependencies에 있다 | — |
| 줄 `ui-spec-overview-workers-gaps / /workers update/drain (drain의 몫)` | Worker drain 조작. update 조작의 몫은 BL-138의 줄이다 | task catalog의 P2-014(화면). /integrations는 P2-015, terminal attach는 P2-005 | P2의 일이다(SCHEDULED): 화면이 부르는 API가 먼저다 | terminal attach만 BL-024·BL-259의 답에 묶여 있다 | P2-011·P2-012(P2-014의 화면), BL-024·BL-259(terminal attach): dependencies에 있다 | — |
| 줄 `ui-spec-overview-workers-gaps / /overview costs, header의 provider cost status (값 구분의 몫)` | 비용 값의 구분(잰 값, 추정, 모름)을 보이는 것. 비용 card와 상단의 비용 상태는 BL-224의 줄이다 | task catalog의 P2-014(화면). /integrations는 P2-015, terminal attach는 P2-005 | P2의 일이다(SCHEDULED): 화면이 부르는 API가 먼저다 | terminal attach만 BL-024·BL-259의 답에 묶여 있다 | P2-011·P2-012(P2-014의 화면), BL-024·BL-259(terminal attach): dependencies에 있다 | — |
| 줄 `ui-remaining-routes / 자연어 명령, PTY attach (terminal attach의 몫)` | 짧은 수명의 terminal attach. 제안 명령의 미리보기는 BL-224의 줄이다 | task catalog의 P2-014(화면). /integrations는 P2-015, terminal attach는 P2-005 | P2의 일이다(SCHEDULED): 화면이 부르는 API가 먼저다 | terminal attach만 BL-024·BL-259의 답에 묶여 있다 | P2-011·P2-012(P2-014의 화면), BL-024·BL-259(terminal attach): dependencies에 있다 | — |
| 순서를 적은 말(`activation_condition`, P2-015) | id의 최소는 task catalog의 P2-014, /integrations는 P2-015. roadmap의 범위다 2026-12-24(독립 리뷰 1차 뒤의 수정): BL-224에서 옮겨 온 줄 가 | — | — | — | dependencies에 있다 | — |
| 순서를 적은 말(`acceptance_criteria`, BL-024) | terminal attach의 화면은 BL-024와 BL-259의 답 뒤에만 시작한다. | — | — | — | dependencies에 있다 | — |
| 순서를 적은 말(`acceptance_criteria`, BL-259) | terminal attach의 화면은 BL-024와 BL-259의 답 뒤에만 시작한다. | — | — | — | dependencies에 있다 | — |
| 순서를 적은 말(`authorization_reading.real_execution`, P2-014) | 이 항목은 그 API를 부르는 화면이다(이 화면을 하는 P2-014는 P2-011과 P2-012 뒤다: task catalog의 그 줄이 적고, 이 항목의 dependenci | — | — | — | dependencies에 있다 | — |
| 순서를 적은 말(`authorization_reading.real_execution`, P2-011) | 이 항목은 그 API를 부르는 화면이다(이 화면을 하는 P2-014는 P2-011과 P2-012 뒤다: task catalog의 그 줄이 적고, 이 항목의 dependencies에도 그 화 | — | — | — | dependencies에 있다 | — |
| 순서를 적은 말(`authorization_reading.real_execution`, P2-012) | 항목은 그 API를 부르는 화면이다(이 화면을 하는 P2-014는 P2-011과 P2-012 뒤다: task catalog의 그 줄이 적고, 이 항목의 dependencies에도 그 화면의 몫으로 적 | — | — | — | dependencies에 있다 | — |
| 순서를 적은 말(`authorization_reading.pending_decision`, BL-024) | minal attach의 몫)는 WS terminal 계약이 먼저이고 그 계약은 BL-024가 묻는다 | — | — | — | dependencies에 있다 | — |
| 순서를 적은 말(`note`, BL-224) | 2026-12-24(5차): P2 뒤의 data가 있어야 하는 줄 열셋을 BL-224로 나눴다: 목표가 P2인 항목이 뒤 Phase의 화면을 줄로 들고 있었다(독립 리뷰 4차의 M17, 규칙 | — | — | — | dependencies에 없다. 읽은 것: 나누거나 옮기거나 고친 일의 기록이다(앞의 글을 따온 것 포함): 지금의 순서가 아니다 | — |
| 순서를 적은 말(`note`, OPS-014) | 2026-12-24(OPS-014, 독립 리뷰 1차 뒤): BL-224에서 P2의 줄 넷을 옮겨 왔다(독립 리뷰 1차의 Codex CLI M | — | — | — | note의 날짜 표시다 | — |
| 순서를 적은 말(`note`, BL-024) | terminal attach의 화면만 소유자의 두 답(BL-024, BL-259)을 기다리고 그것을 dependencies에 적었다: 다른 줄은 그 답을 기다리지 않는다 | — | — | — | dependencies에 있다 | — |
| 순서를 적은 말(`note`, BL-259) | terminal attach의 화면만 소유자의 두 답(BL-024, BL-259)을 기다리고 그것을 dependencies에 적었다: 다른 줄은 그 답을 기다리지 않는다 | — | — | — | dependencies에 있다 | — |
| 순서를 적은 말(`note`, P2-014) | 앞선 것으로 적는 것은 BL-024와 BL-259이고, 이 화면을 하는 task P2-014의 선행(P2-011, P2-012)은 task catalog가 적는다(일을 하는 task와 그 task의 | — | — | — | dependencies에 있다 | — |
| 순서를 적은 말(`note`, P2-011) | 은 BL-024와 BL-259이고, 이 화면을 하는 task P2-014의 선행(P2-011, P2-012)은 task catalog가 적는다(일을 하는 task와 그 task의 선행을 항목의 선행으 | — | — | — | dependencies에 있다 | — |
| 순서를 적은 말(`note`, P2-012) | 와 BL-259이고, 이 화면을 하는 task P2-014의 선행(P2-011, P2-012)은 task catalog가 적는다(일을 하는 task와 그 task의 선행을 항목의 선행으로 옮겨 적지 | — | — | — | dependencies에 있다 | — |
| 순서를 적은 말(`note`, BL-035) | 아니나, 그 task의 선행을 이 항목의 글이 들면 그것은 이 항목의 선행이다(BL-035에 P2-006과 P2-010을 적은 것과 같다) | — | — | — | dependencies에 없다. 읽은 것: 순서를 적은 말이 아니다(다른 항목을 예나 목록으로 든 말이거나 낱말만 걸렸다) | — |
| 순서를 적은 말(`note`, P2-006) | task의 선행을 이 항목의 글이 들면 그것은 이 항목의 선행이다(BL-035에 P2-006과 P2-010을 적은 것과 같다) | — | — | — | dependencies에 없다. 읽은 것: 순서를 적은 말이 아니다(다른 항목을 예나 목록으로 든 말이거나 낱말만 걸렸다) | — |
| 순서를 적은 말(`note`, P2-010) | 을 이 항목의 글이 들면 그것은 이 항목의 선행이다(BL-035에 P2-006과 P2-010을 적은 것과 같다) | — | — | — | dependencies에 없다. 읽은 것: 순서를 적은 말이 아니다(다른 항목을 예나 목록으로 든 말이거나 낱말만 걸렸다) | — |

## BL-010 — READY, `no`, task OPS-010, 목표 P1

evals/CASES.json의 remaining이 끝난 일을 남은 것으로 적는다 (AT-001, 002, 004, 008, 026, 028)

dependencies: 없다

| 어디 | 글 | 지는 쪽 | 닿는 입력으로 그 task의 범위에서 | 허락된 답마다 | 선행과 dependencies | 이 수정에서 |
|---|---|---|---|---|---|---|
| 수용 기준 1 | AT-001·002·004·008·026·028의 `remaining`이 main의 증거와 맞고 `docs/TRACEABILITY.csv`와 상태가 같다(validator 통과) | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 수용 기준 2 | 상태(PARTIAL)를 올리는 것은 이 일이 아니다. | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 옮겨 실은 글 `cases-records-stale`(남은 구절) | 세 케이스의 evidence와 remaining이 main의 증거와 맞고 validator가 통과한다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 옮겨 실은 글 `cases-records-stale`의 옮긴 구절 → BL-211 | AT-001은 PASSED로 올릴지 판정 근거와 함께 정한다. | BL-211(소유자에게 묻는다) | 이 항목이 하지 않는다(수용 기준 2) | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 옮겨 실은 글 `doc-cases-json-stale-remaining`(남은 구절) | 네 `remaining`이 실제로 남은 것(NAT 뒤 연결, Linux 실제 장비, P2 adapter, 독립 검증)만 적는다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 옮겨 실은 글 `p1001d-at004-case-not-updated`(남은 구절) | AT-004의 evidence에 P1-001D(와 P1-001C) 증거가 들어가고 remaining이 실제로 남은 것(NAT·두 PC에서의 갱신, 실제 keychain, Linux binary)만 적는다. 상태는 P… | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 옮겨 실은 글 `at008-remaining-stale`(남은 구절) | AT-008의 remaining과 evidence가 실제 두 대 실행을 가리키고 남은 것이 P2 adapter와 독립 검증으로 적혀 있다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `cases-records-stale` | evals/CASES.json의 P0 정책 수용시험 기록이 main의 증거보다 뒤처져 있다 (AT-001, AT-026, AT-028) | — | 묶음의 이름 줄이다: 아래 줄들이 일이다 | — | — | — |
| 줄 `cases-records-stale / AT-001` | remaining '설치와 UI 경로' | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `cases-records-stale / AT-026` | remaining 'API 경로의 접근 테스트(DB 계층만 있다)' | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `cases-records-stale / AT-028` | remaining '이 branch의 최신 commit에서 CI의 Linux amd64 실행 확인' | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `doc-cases-json-stale-remaining` | evals/CASES.json의 AT-002·AT-004·AT-008·AT-028의 remaining이 끝난 일을 남은 것으로 적는다 | — | 묶음의 이름 줄이다: 아래 줄들이 일이다 | — | — | — |
| 줄 `doc-cases-json-stale-remaining / AT-002` | 'self-hosted CI … 대기'가 남아 있다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `doc-cases-json-stale-remaining / AT-028` | 'CI의 Linux amd64 실행 확인'이 남아 있다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `doc-cases-json-stale-remaining / AT-004` | P1-001D·P1-001C를 남은 것으로 적는다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `doc-cases-json-stale-remaining / AT-008` | '실제 두 PC에서의 실행'을 남은 것으로 적는다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `p1001d-at004-case-not-updated` | evals/CASES.json의 AT-004가 P1-001D를 아직 "남은 것"으로 적는다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `p1001d-at004-case-not-updated / 민감한 곳` | evals/CASES.json은 validate_bundle이 읽는 자료다. 상태 값(PARTIAL)과 검사 script는 바꾸지 않는다 | — | 일이 아니다(판정 값과 검사 script를 바꾸지 않는다는 주의의 글) | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `at008-remaining-stale` | evals/CASES.json의 AT-008 'remaining'이 실제 두 PC 실행 전의 문장이다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 순서를 적은 말(`target_milestone`, OPS-009) | OPS-009(PR #48)가 main에 들어온 뒤, P1 gate의 재판정 보고 전 | — | — | — | 끝난 task다(DONE) | — |
| 순서를 적은 말(`activation_condition`, OPS-010) | 지금 할 수 있다(task OPS-010: TODO이고 선행 task OPS-009는 DONE이다) | — | — | — | 이 항목의 task다 | — |
| 순서를 적은 말(`activation_condition`, OPS-009) | 지금 할 수 있다(task OPS-010: TODO이고 선행 task OPS-009는 DONE이다) | — | — | — | 끝난 task다(DONE) | — |
| 순서를 적은 말(`note`, OPS-009) | 기다리던 것은 "OPS-009(PR #48)가 main에 들어와 DONE으로 기록되는 것" 하나였고 그것은 main b0eca3d에서 채 | — | — | — | 끝난 task다(DONE) | — |
| 순서를 적은 말(`note`, OPS-014) | 2026-12-24(OPS-014, 독립 리뷰 2차 뒤): READY를 다시 보았다(줄마다의 결과: context/evidence/OPS-0 | — | — | — | note의 날짜 표시다 | — |

## BL-027 — READY, `merge`, task OPS-010, 목표 P1

P0·P1 초기 문서의 낡은 문장 (ADR 상태 줄, 결정 기록의 "미정", 계획의 "다음", 위협 모델의 낡은 문장과 겹친 번호, 없는 task P1-007)

dependencies: 없다

| 어디 | 글 | 지는 쪽 | 닿는 입력으로 그 task의 범위에서 | 허락된 답마다 | 선행과 dependencies | 이 수정에서 |
|---|---|---|---|---|---|---|
| 수용 기준 1 | 아래 문장들이 지금의 결정과 main을 가리키고 make docs-check가 통과한다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 수용 기준 2 | ADR의 상태 줄은 이 항목에서 고치지 않는다(BL-088). | ADR의 상태 줄은 BL-088 | 이 항목이 하지 않는다 | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 옮겨 실은 글 `threat-model-stale`(남은 구절) | 머리말, 대응표의 '남은 것', 위험 11·23·34가 main과 맞고 상태를 '구현'으로 적은 줄마다 통과한 test가 있다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 옮겨 실은 글 `p1-001ab-records-stale`(남은 구절) | decisions의 D5·C-3이 결정과 ADR을 가리키고 HANDOFF 310행이 지금의 gateway를 말한다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `p0-doc-mismatches` | P0·P1 초기 문서의 낡은 문장 (상태 줄, 결정 기록, 계획의 '다음') | — | 묶음의 이름 줄이다: 아래 줄들이 일이다 | — | — | — |
| 줄 `p0-doc-mismatches / ACTIVE_TASKS decisions.D5_ca_key` | '미정'으로 남았다. 2026-12-19에 결정됐다(ADR-011) | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `p0-doc-mismatches / ACTIVE_TASKS decisions.C3_linux_worker_key` | 'ADR-011에 기록 예정' | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `p0-doc-mismatches / P1_PLAN '사용자 결정이 필요한 것'` | '남은 것은 D3이다', ADR-015 '(제안)' | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `p0-doc-mismatches / P1_PLAN '다음'` | P1-004D에서 멈췄다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `p0-doc-mismatches / TASK_CATALOG 3행` | '상태는 모두 NOT_STARTED' | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `p0-doc-mismatches / api/CONTRACTS.md 189행` | 'P0 task에서 typed schema로 확장해야 한다' | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `p0-doc-mismatches / P0_PLAN·ACTIVE_TASKS P0-002의 .node-version` | 예상 파일에 있지만 만들지 않았다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `p0-doc-mismatches / ROADMAP 기간 추정` | 'P0 후 실제 throughput으로 갱신'이 이루어지지 않았다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `p0-doc-mismatches / context/evidence/P1-005B/README.md 머리말` | ADR-012 '(제안)' | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `threat-model-stale` | threat model의 낡은 문장과 번호 | — | 묶음의 이름 줄이다: 아래 줄들이 일이다 | — | — | — |
| 줄 `threat-model-stale / 머리말 3–4행` | 검증된 통제를 셋으로 적는다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `threat-model-stale / 대응표 '권한 위조'의 남은 것` | 'Worker 인증서를 검사하는 gateway가 없다' | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `threat-model-stale / 열린 위험 11` | 로그인 화면과 브라우저 확인 없음 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `threat-model-stale / 열린 위험 번호 23` | 같은 번호가 둘 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `threat-model-stale / 열린 위험 34의 P1-007` | 없는 task를 가리킨다 | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `threat-model-stale / T-08 검증 열` | 'Worker 실행 통제는 P1, P2' | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 줄 `p1-001ab-records-stale` | P1-001A·B 기록의 낡은 문장 (ACTIVE_TASKS의 D5 "미정", HANDOFF의 "보내는 것은 Ack뿐") | task OPS-010 | 예: 줄마다의 대조는 ready_members.md | 소유자의 대안이 없다 | 선행 없음(dependencies 비어 있다) | — |
| 순서를 적은 말(`description`, P1-001D) | HANDOFF 310행은 gateway가 Ack만 보낸다고 하지만 P1-001D 뒤로 pin과 update를 보낸다. | — | — | — | 끝난 task다(DONE) | — |
| 순서를 적은 말(`target_milestone`, OPS-009) | OPS-009(PR #48)가 main에 들어온 뒤, P1 gate의 재판정 보고 전 | — | — | — | 끝난 task다(DONE) | — |
| 순서를 적은 말(`activation_condition`, OPS-010) | 지금 할 수 있다(task OPS-010: TODO이고 선행 task OPS-009는 DONE이다) | — | — | — | 이 항목의 task다 | — |
| 순서를 적은 말(`activation_condition`, OPS-009) | 지금 할 수 있다(task OPS-010: TODO이고 선행 task OPS-009는 DONE이다) | — | — | — | 끝난 task다(DONE) | — |
| 순서를 적은 말(`note`, BL-088) | 상태 줄의 두 줄은 BL-088로 옮겼다(ADR의 승인 상태를 적는 것은 소유자의 확인이 먼저다) | — | — | — | dependencies에 없다. 읽은 것: 나누거나 옮기거나 고친 일의 기록이다(앞의 글을 따온 것 포함): 지금의 순서가 아니다 | — |
| 순서를 적은 말(`note`, OPS-009) | 기다리던 것은 "OPS-009(PR #48)가 main에 들어와 DONE으로 기록되는 것" 하나였고 그것은 main b0eca3d에서 채 | — | — | — | 끝난 task다(DONE) | — |
| 순서를 적은 말(`note`, OPS-014) | 2026-12-24(OPS-014, 독립 리뷰 1차 뒤): 글을 지금의 main(b0eca3d)에 대어 보았다 | — | — | — | note의 날짜 표시다 | — |

## BL-180 — READY, `merge`, task OPS-011, 목표 P1

Agent 점검·복구 절차와 agent가 만든 임시 실행 제한의 추적·해제(지시 11–18의 16절, 지시 24·25)가 공통 지침 문서에 없다

dependencies: 없다

| 어디 | 글 | 지는 쪽 | 닿는 입력으로 그 task의 범위에서 | 허락된 답마다 | 선행과 dependencies | 이 수정에서 |
|---|---|---|---|---|---|---|
| 수용 기준 1 | AGENTS.md "운영 방식"의 요약 한 항목과 그것을 가리키는 문장에: 실행한 agent와 장시간 명령을 진행의 증거로 점검하는 것(10분·20분), 작업 특성에 맞는 timeout과 종료 조건, agent가 만… | task OPS-011(AGENTS.md는 gate 파일: merge 때 명시 승인) | 예: 지시 24·25의 원문과 AGENTS.md가 tree에 있다 | 소유자의 대안이 없다(merge의 승인은 따로다) | 선행 없음(dependencies 비어 있다) | — |
| 수용 기준 2 | 새 watchdog, dashboard, 관리 시스템을 만들지 않는다. | task OPS-011(AGENTS.md는 gate 파일: merge 때 명시 승인) | 예: 지시 24·25의 원문과 AGENTS.md가 tree에 있다 | 소유자의 대안이 없다(merge의 승인은 따로다) | 선행 없음(dependencies 비어 있다) | — |
| 순서를 적은 말(`target_milestone`, OPS-009) | OPS-009(PR #48)가 main에 들어온 뒤, P1 gate의 재판정 보고 전 | — | — | — | 끝난 task다(DONE) | — |
| 순서를 적은 말(`activation_condition`, OPS-011) | 지금 할 수 있다(task OPS-011: TODO이고 선행 task OPS-009는 DONE이다) | — | — | — | 이 항목의 task다 | — |
| 순서를 적은 말(`activation_condition`, OPS-009) | 지금 할 수 있다(task OPS-011: TODO이고 선행 task OPS-009는 DONE이다) | — | — | — | 끝난 task다(DONE) | — |
| 순서를 적은 말(`note`, P1-GATE) | 뒤, gate의 재판정 보고 전"으로 고쳤다: gate는 통과가 아니고(task P1-GATE는 BLOCKED) P1-003J 뒤에 다시 판정한다 | — | — | — | dependencies에 없다. 읽은 것: gate의 재판정이나 그 보고의 순서를 적은 말이다: 이 항목은 그 보고 전에 하는 일이고 그것을 기다리지 않는다 | — |
| 순서를 적은 말(`note`, P1-003J) | 으로 고쳤다: gate는 통과가 아니고(task P1-GATE는 BLOCKED) P1-003J 뒤에 다시 판정한다 | — | — | — | dependencies에 없다. 읽은 것: gate의 재판정이나 그 보고의 순서를 적은 말이다: 이 항목은 그 보고 전에 하는 일이고 그것을 기다리지 않는다 | — |
| 순서를 적은 말(`note`, OPS-009) | 기다리던 것은 "OPS-009(PR #48)가 main에 들어와 DONE으로 기록되는 것" 하나였고 그것은 main b0eca3d에서 채 | — | — | — | 끝난 task다(DONE) | — |
| 순서를 적은 말(`note`, OPS-014) | 2026-12-24(OPS-014, 독립 리뷰 2차 뒤): READY를 다시 보았다(줄마다의 결과: context/evidence/OPS-0 | — | — | — | note의 날짜 표시다 | — |

## 둘째 부분: `main`에 대어 묶음이나 분류가 바뀐 그 밖의 항목 열셋 (4차 뒤에 더했다)

바뀐 구절마다 네 물음을 적었다. 묶음(`bound`)의 줄은 `main`에 없거나 `main`과 다른 것이다. 굵게 적은 둘은 4차 뒤에 읽다가 찾은 것이다. 그때는 이 표에만 적었다(독립 리뷰 5차의 Claude reviewer R5-L6: 아는 결함을 registry의 기록 없이 미뤘다). 5차 뒤에 두 항목(BL-035, BL-225)의 note에 적었다.

| 항목 | 바뀐 것 | 지는 쪽 | 닿는 입력으로 | 허락된 답마다 | 선행과 dependencies |
|---|---|---|---|---|---|
| BL-035 — BLOCKED, `merge`, 목표 P2 | 다시 가름: NEEDS_APPROVAL·`decision`·P7 → BLOCKED·`merge`·P2(소유자 지시 29 §5) | task catalog의 P2-007(task 기록은 아직 없다) | 아니다(BLOCKED로 적혀 있다): 답 둘과 Windows의 hosted runner job이 없다 | 아래 두 줄 | BL-236, BL-245, task catalog의 P2-006·P2-010: dependencies에 있다 |
| BL-035 | 묶음 → BL-236: 항목 전체(P2-007의 선행) | 같다 | 아니다: BL-236의 답이 없다 | 수용 기준은 지키는 방식을 이름하지 않는다(hosted runner에서 test가 지난다): 어느 방식의 답에서도 같다 | BL-236: dependencies에 "그 답 전에는 이 항목을 시작하지 않는다" |
| BL-035 | 묶음 → BL-245: 항목 전체(Windows의 hosted runner job이 있어야 본다) | 같다 | 아니다: Windows의 job이 없다 | job을 더하는 답(소유자 지시 29 §6이 matrix에 Windows를 들었고 BL-245는 그 job과 비용을 묻는다): 채워진다. **Windows job을 두지 않는 답이면 "hosted runner에서 지난다"는 글자대로 채울 수 없다: 그 갈래를 적은 문장이 없다.** 4차 뒤에는 이 표에만 적었다. 5차 뒤에 그 항목의 note에 적었다(그 답이 기록되는 변경에서 다시 가른다): 수용 기준은 바꾸지 않았다 | BL-245: dependencies에 있다 |
| BL-047 — BLOCKED, `no`, 목표 P2 | 묶음 → BL-260: 세션 없는 Linux의 부분을 기록된 NAS에서 하는 것 | 아직 task가 없다(BLOCKED). 그 장비에서 돌리는 것은 장비가 있는 쪽 | 아니다: 쓸 수 있는 Linux 기기와 BL-260의 답 | 써도 되고 맞으면 그 장비에서 한다. 쓰지 않는다는 답이거나 맞지 않으면 그 부분은 장비 대기로 적힌다(BL-260의 수용 기준이 두 갈래를 적는다) | BL-260: dependencies에 있다 |
| BL-047 | 묶음 → BL-045: desktop Linux의 Secret Service를 실제로 쓰는 검증 | 같다 | 아니다: desktop이 있는 Linux 실장비와 BL-045의 답 | 수용 기준이 "BL-045의 허락이 있는 범위에서만 한다"고 적는다: 허락이 없으면 그 부분은 하지 않는다. 그때 첫 문장("Secret Service를 쓰고 … 기록한다")을 어떻게 닫는지는 글에 없다(BL-045의 답이 정할 일이다) | BL-045: dependencies에 있다 |
| BL-224 — SCHEDULED, `no`, 목표 P7 | 묶음 → BL-059: `/security`의 감사를 읽는 화면(`main`의 묶음 terminal attach → BL-024는 그 줄과 함께 BL-116으로 갔다) | P3부터의 화면 task(task 기록은 아직 없다) | 뒤 Phase의 일이다(SCHEDULED): 감사 행을 읽는 길이 없다 | 한다는 답: 그 길로 화면을 만든다. 하지 않는다는 답: 수용 기준의 "없는 값은 명세대로 not connected / unknown으로 보인다"가 그 칸에 걸린다. 두 답에서 채워진다 | BL-059, BL-116: dependencies에 있다 |
| BL-237 — SCHEDULED, `merge`, 목표 P2(새 항목) | 묶음 → BL-236: Windows의 job object 구현. 묶음 → BL-245: Windows에서 돌리는 test를 CI의 필수 검사로 두는 것 | Unix는 task catalog의 P2-006, Windows는 P2-007 | Unix: P2에 들어간 뒤. Windows: 아니다(답 둘) | 수용 기준이 "그 전에는 Windows의 칸을 NOT_VERIFIED로 적는다"고 적는다: 답이 늦거나 Windows job을 두지 않는 답이어도 macOS·Linux의 기준은 채워지고 Windows의 칸은 NOT_VERIFIED로 남는다 | BL-236, BL-245: dependencies에 있다 |
| BL-238 — BLOCKED, `merge`, 목표 P2(새 항목) | 묶음 → BL-236: 항목 전체(P2-007의 일). 묶음 → BL-245: 세 OS에서 돌리는 test(P2-009의 일) | task catalog의 P2-007(정책)과 P2-009(test) | 아니다(BLOCKED): 답 둘 | 수용 기준은 "test가 있고 정책이 ADR에 적혀 있다"이고 지키는 방식도, 도는 OS도 이름하지 않는다: BL-236의 어느 방식에서도, BL-245가 어느 job을 두어도 채워진다(Windows에서 돌렸다고 적는 것은 그 job이 있을 때뿐이다) | BL-236, BL-245: dependencies에 있다 |
| BL-244 — SCHEDULED, `no`, 목표 P2(새 항목) | 묶음 → BL-227: 실제 provider 호출로 채우는 칸 | task catalog의 P2-008 | 공식 문서와 fake로 채우는 칸: P2에 들어간 뒤. 실제 호출의 칸: 아니다(BL-227의 답) | 수용 기준이 "그 전에는 UNVERIFIED로 적혀 있다"고 적는다: 답이 없거나 허락하지 않는 답이어도 그 칸은 UNVERIFIED로 남고 기준은 채워진다 | BL-227: dependencies에 있다 |
| BL-247 — BLOCKED, `no`, 목표 P7(새 항목) | 묶음 → BL-227: provider CLI의 실제 로그인과 실행. 묶음 → BL-045: Windows Credential Manager를 실제로 쓰는 검증 | 아직 task가 없다(장비 대기) | 아니다: Windows amd64 장비가 없다 | 수용 기준이 "그 허락이 있는 범위에서만 한다"고 적는다: 허락이 없으면 그 둘은 하지 않고, 나머지(등록·접속·설정 동기화, WSL2, Docker Desktop)는 장비가 생기면 한다 | 장비, BL-227, BL-045: dependencies에 있다 |
| BL-248 — BLOCKED, `no`, 목표 P7(새 항목) | 묶음 → BL-227: 실제 provider 실행이 드는 부분 | 아직 task가 없다(장비 대기) | 아니다: macOS와 다른 desktop OS의 실장비가 없다 | 수용 기준이 "그 허락이 있는 범위에서만 한다"고 적는다: 허락이 없으면 그 부분은 하지 않는다 | 장비, BL-227, task catalog의 P2-009(설정 동기화의 몫): dependencies에 있다 |
| BL-250 — SCHEDULED, `merge`, 목표 P2(새 항목) | 묶음 → BL-236: Windows에서의 교체·재시작·되돌리기의 구현. 묶음 → BL-245: Windows에서 돌리는 test를 CI의 필수 검사로 두는 것 | interface는 task catalog의 P2-001, OS별 부분은 P2-016 | macOS·Linux: P2에 들어간 뒤. Windows: 아니다(답 둘) | 수용 기준이 "그 전에는 Windows의 칸을 NOT_VERIFIED로 적는다"고 적는다: BL-237과 같다 | BL-236, BL-245, task catalog의 P2-006·P2-010(P2-007은 그 줄의 글에 있다): dependencies에 있다 |
| BL-250 | 묶음 → BL-049: service 관리자를 거치는 재시작 | 같다 | 아니다: BL-049의 답 | 수용 기준이 "BL-049의 답 뒤에만 만든다: 그 전에는 service 없이 다시 시작하는 길만 있다"고 적는다: (가)면 만들고, (나)(뒤 Phase로 옮긴다)면 service 없는 길만 남아 기준은 채워진다 | BL-049: dependencies에 있다 |
| BL-253 — SCHEDULED, `no`, 목표 P7(새 항목) | 묶음 → BL-227: Reference를 실행해 보는 일 가운데 provider의 실제 호출이 드는 부분(3차 뒤에 묶었다) | 그 기능을 구현하는 task(P2부터) | 읽고 확인하는 일과 공식 문서: P2부터. 실제 호출이 드는 실행: 아니다(BL-227의 답) | 수용 기준은 실행을 요구하지 않는다(읽은 commit과 파일, 직접 읽어 확인한 기록, 공식 문서의 위치): 답이 없어도 채워진다. 묶인 것은 실행해 보기로 한 경우뿐이다 | BL-227: dependencies에 있다(그 경우에만 기다린다고 적혀 있다) |
| BL-050 — SCHEDULED, `merge`, 목표 P3 | 다시 가름: 승인 구분 `no` → `merge`(목록의 제안. 수용 기준과 활성화 조건은 `main`의 글 그대로다) | task catalog의 P3-002 | P3의 일이다(SCHEDULED) | 소유자의 대안이 없다. merge 때의 명시 승인은 따로이고 지금 승인된 것으로 적지 않았다 | 선행으로 적은 것이 없다(dependencies 비어 있다): 활성화 조건의 P3-002는 이 일을 하는 task다 |
| BL-151 — VERIFIED_DONE(닫았다) | 다시 가름: PARTIALLY_IMPLEMENTED → VERIFIED_DONE(task OPS-007이 DONE이 되는 변경에서) | 끝났다: PR #36과 PR #37이 `main`에 있다 | 예(tree): context/evidence/OPS-007/delivery_check.txt | — | 남은 것은 열린 항목에 있다: BL-199(low), BL-200(ADR-032에서 agent가 정한 다섯). 이 항목을 닫은 것이 그 둘을 닫지 않는다 |
| BL-225 — NEEDS_APPROVAL, `decision`, 목표 P2 | 다시 가름: 목표 P6 → P2(묻는 때를 당겼다: 소유자 지시 28 §7. 수용 기준은 `main`의 글 그대로다) | 소유자가 답한다 | 답이 입력이다(NEEDS_APPROVAL) | 들인다는 답: 글자대로. **아무것도 들이지 않는다는 답이거나 구현을 뒤 Phase로 두는 답이면 "의존성 ADR에 exact version과 함께 있다"와 "구현되어 test가 본다"를 이 항목의 목표(P2) 안에서 어떻게 닫는지를 적은 문장이 없다.** 답 전에는 들이지 않는다는 것과 새 의존성 없이 하는 P2의 최소 관측(BL-261)은 적혀 있다. 4차 뒤에는 이 표에만 적었다. 5차 뒤에 그 항목의 note에 적었다(그 답이 기록되는 변경에서 다시 가른다): 수용 기준은 바꾸지 않았다 | 선행으로 적은 것이 없다: 소유자의 결정이 조건이다 |

## 모은 수

첫째 부분: 항목 15개, 줄 483개(표의 줄 수다: 답은 항목마다 한 번 읽어 깔았고, 따로 읽은 줄만 그렇게 적혀 있다). 둘째 부분: 항목 13개, 바뀐 구절 17줄(줄마다 읽었다).

| 이 수정에서 | 줄 수 | 무엇 |
|---|---|---|
| 지는 쪽이 바뀜 | 3 | 옮겨 실은 글의 구절이 기록 없이 READY인 항목에 남아 있던 것: BL-091의 둘(→ BL-268), BL-058의 하나(→ BL-269). `moved` 기록을 더했다 |
| 지는 쪽을 가름 | 3 | 한 문장이 여러 주인의 일을 함께 지던 것: BL-055의 끝 문장(21개의 범위는 BL-267, 다른 범위는 그 항목), BL-091의 "아래 열린 항목이 고쳐져 있다"(줄마다) |
| 조건이 붙음 | 3 | 허락된 답이나 경우에 따라 달라지게 적은 것: BL-055의 막는 기준((ㄱ)의 예외), BL-267의 줄(갈래 셋), BL-091의 `A-L11`·`A-L12`(보고서 없이 정할 수 없는 경우) |
| 4차: 입력을 갈음 | 0 | (4차 뒤에는 넷이었다. 5차 뒤에 그 읽는 법을 거두어 그 줄들이 없어졌다) BL-156의 "지금 상태"를 읽는 곳: GitHub의 열린 PR, 바뀐 경로와 승인 구분에서 끌어낸 값, 본문의 "승인" 절과 main의 소유자 기록(3차 뒤의 "입력을 정함" 한 줄과 "조건이 붙음" 한 줄을 갈음했다: 그 둘은 task 기록의 delivery를 읽는 것과 기록 없는 PR의 줄이었다) |
| 4차: 조건을 뺌 | 0 | (4차 뒤에는 하나였다. 5차 뒤에 그 문장이 그 읽는 법과 함께 없어졌다) BL-156: "기록이 아직 없다"로 닫히게 하던 문장을 뺐다. (a)나 (b)를 낼 수 없으면 그 절의 실패다 |
| 4차: 재는 것을 가름 | 1 | BL-055의 막는 기준: 재는 것은 원격에 닿는 commit이고, 올린 적이 없는 작업 중의 commit을 첫 push 전에 다시 만드는 것은 막는 절차다 |
| 4차: 줄에 구절 | 1 | BL-123의 줄 하나: 두 길 가운데 이 항목의 일이 아닌 쪽을 줄에 적었다 |
| 5차: 구절을 옮김 | 6 | BL-156의 "HANDOFF에 미병합·승인 대기 PR의 지금 상태가 있다"와 줄의 그 몫을 BL-270으로 옮겼다(GitHub의 PR 기록과 소유자의 로그인이 있어야 하는 구절이다): BL-156의 문장 둘과 옮긴 구절의 기록과 줄, BL-270이 받은 구절과 줄 |
| 5차: 실은 글에 맞춤 | 2 | BL-055: 옮기지 않은 실은 글 "새 commit은 noreply 주소로만 만든다"가 막는 기준보다 넓다는 것을 수용 기준에 적어 한 기준으로 맞췄다. 4차 뒤의 표가 둘을 "같은 말"이라고 적은 줄을 고쳤다 |
| 6차: 증거와 처분을 가름 | 13 | BL-270의 수용 기준 (1): 가려야 하는 다섯을 모든 PR이 고르는 다섯으로 적었던 것을 증거와 처분 둘로 갈랐다. 처분은 ADR-029 결정 5의 값(`N/A`, `PENDING`, `YES`)으로 적는다 |
| 6차: 거둔 글을 다시 적음 | 10 | BL-270의 수용 기준: 4차 뒤에 BL-156에 적었다가 거둔 글 가운데 묶는 문장을 다시 적었다(한 줄이 적는 것, 출처, 실패의 문장, "main의", 읽은 것을 증거에 둔다) |
| 6차: 모집단을 적음 | 3 | BL-055: 기준의 "2026-12-24 뒤"가 그 날 잰 277개의 뒤라는 것과 0cc14e8이 그 277개 가운데 하나라는 것을 적었다 |
| 선행을 더함 | 2 | BL-116의 P2-011과 P2-012(P2-014가 하는 화면) |

3차 뒤의 수정과 4차 뒤의 수정에서 새로 막힌(BLOCKED가 된) 항목은 없다: 상태, 승인 구분, 우선순위, 목표가 바뀐 항목이 없다. 5차 뒤의 수정에서도 있던 항목의 상태, 승인 구분, 우선순위, 목표는 바뀌지 않았다: 새 항목 하나(BL-270: NEEDS_APPROVAL, `decision`)가 BL-156의 구절 하나와 줄의 한 몫을 받았다. 6차 뒤의 수정에서도 상태, 승인 구분, 우선순위, 목표, dependencies가 바뀐 항목은 없다. 표 밖에서 고친 것(다른 항목 여덟의 dependencies 아홉 줄)은 [ordering_scan.txt](ordering_scan.txt)와 증거 README "독립 리뷰 3차 뒤의 수정"에 있다.
