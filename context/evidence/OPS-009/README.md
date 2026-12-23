# OPS-009의 증거 — backlog의 소급 감사

기준 문서는 [ADR-036](../../../docs/adr/ADR-036.md), 결과는 [`context/BACKLOG.yaml`](../../BACKLOG.yaml)과 [감사 보고](../../audits/2026-12-23_BACKLOG_AUDIT.md)다. 감사는 2026-12-23에 `main` 06ebcd3을 보고 했고, 2026-12-24에 PR #45가 들어온 `main` dde676b에 대어 바뀐 것만 다시 보았다(첫 증분 확인). 같은 날 이 변경의 독립 리뷰 둘이 낸 지적에 따라 분류를 다시 보았다(감사 보고의 "독립 리뷰 뒤의 재분류"). 그 뒤 PR #49가 들어온 `main` 124cfa4를 합치고 둘째 독립 리뷰의 지적을 고쳤으며(감사 보고의 "3차 수정", 아래 "3차: 원인과 바꾼 방법"), 같은 회차에 소유자 지시 26을 반영했다(runner 등록과 PR #37의 지금 상태를 읽은 조회는 `named_checks.txt`의 끝).

이것은 작성한 agent의 기록이다. 독립 리뷰의 결과가 아니다.

## 파일

| 파일 | 무엇인가 |
|---|---|
| `candidates/<영역>.json` (열 개) | 영역 조사가 낸 후보 388개. 후보마다 출처(`source`), 기록이 말한 것(`record_says`), `main`에 대어 본 명령과 결과(`main_check`), 조사가 낸 분류(`status`), 그리고 registry의 어느 항목이 되었는지(`registered_as`: 재분류에서 항목을 나눈 뒤의 ID다)가 있다. 파일 머리의 `sources_read`는 그 조사가 읽은 것, `not_examined`는 읽지 못한 것이다 |
| `not_registered.json` | registry에 넣지 않은 후보 9개와 까닭. `title`은 최초 감사 때의 문장이고 `now`가 2026-12-24(`main` 124cfa4)의 상태다 |
| `named_checks.txt` | 지시 23 §2가 이름한 항목마다 `main`에서 돌린 명령과 출력, GitHub의 지금 상태(runner 등록, 공개 여부, `main`의 보호 규칙, ruleset, fork run의 승인 설정), `main` 끝의 CI run. 끝의 "증분 확인" 절은 2026-12-24에 `main` dde676b에서 돌린 것이다 |
| `instruction22_reach.py`, `instruction22_reach.txt` | 소유자 지시 22 §2가 backlog마다 적으라고 한 것이 registry의 모든 항목에 있는지(관련 요구사항의 ID는 `docs/TRACEABILITY.csv`에 있는 것인지, 없으면 까닭이 있는지), task와 항목이 서로를 가리키는지 보는 작은 확인과 그 출력. 값이 옳은지는 보지 않는다. 처음에는 P1-003F·G·H만 보았다(그 출력은 `named_checks.txt`의 끝) |
| `adr_limits_check.py`, `adr_limits_check.txt` | ADR마다 승인이 가리키는 commit과 지금의 `main`에서 한계·위험·미검증의 줄을 **줄의 글 전체로** 견준 것과 그 출력: 같다, 고쳐졌다(같은 번호, 다른 글), 더해졌다, 없어졌다. ref나 파일을 읽지 못하면 종료 code 2로 멈춘다. 보이는 것은 줄의 글이 승인 commit과 같은지까지다: 승인이 그 한계를 덮는지, 고쳐진 글이 뜻을 바꿨는지는 보지 않는다(앞의 판은 줄의 첫 25자만 견주고 git의 실패를 넘겼다: 독립 리뷰 2차의 L5) |
| `registry_rules_check.py`, `registry_rules_check_before.txt`, `registry_rules_check.txt` | registry의 `rules`와 ADR-036 적용 세부 가운데 기계로 볼 수 있는 것 열여덟(R01–R18)을 모든 항목과 task에 대어 본다. 읽기만 한다. `_before.txt`는 고치기 전(commit a7925df의 두 파일과 문서)에 그때의 script로 돌린 출력이고 `.txt`는 고친 뒤의 출력이다. 감사 보고·HANDOFF·PROJECT_STATUS가 적는 registry의 수도 여기서 다시 세어 견준다(R15). 규칙에 어긋나는 기록을 그대로 두는 경우는 registry 머리의 `exceptions`에 있어야 하고 출력에 그대로 나온다 |
| `conservation_check.py`, `conservation_map.json`, `conservation_check.txt`, `conservation_table.json` | 보존 대조. A: 후보의 수용 기준이 항목의 `acceptance_criteria`에 글자 그대로 있거나 `source_acceptance`에 실려 있는가. B: 후보의 줄(`members`)이 어느 항목에 있는가. C: 앞의 세 상태(최초 감사 8fcc080, 1차 리뷰가 읽은 0788a4f, 2차 리뷰가 읽은 a7925df)의 수용 기준의 구절이 지금 어디에 있는가. D: 제목이 바뀐 항목. `conservation_map.json`은 글이 달라져 손으로 적은 자리이고, `conservation_table.json`이 전체 표다 |
| `pr_audit_124cfa4.txt` | `scripts/pr-audit.py`(ADR-029 결정 6의 감사 도구)를 `main` 124cfa4에서 읽기 전용으로 돌린 출력. P1-006E의 `main_verified`가 가리킨다(PR #34 `MERGED_INTO_MAIN`). 저장소의 주소는 `<repository>`로 가렸다 |
| `checks.txt` | 끝내기 전에 돌린 검사의 명령과 종료 code. registry와 task 목록의 어긋남을 거부하는 검사는 이 변경에 없다(검증 script의 변경이라 따로 제안했다: ADR-036 적용 세부 9, registry의 BL-181, branch `agent/OPS-009-2`). 그 검사를 이 변경의 두 파일에 한 번 돌린 결과가 이 파일에 있다. 그 검사가 무엇을 거부하는지 보이는 변형 실행(`backlog_check_mutations.py`와 그 출력)은 그 제안의 증거로 옮겼다 |

영역 조사의 분류와 registry의 분류가 다른 곳이 있다. 조사의 분류는 `candidates/`의 `status`에 그대로 남겼고, 달리 정한 까닭은 감사 보고의 "판단이 갈린 것"과 항목의 `note`에 있다.

`candidates/`의 글에서 개인 장비의 home directory 경로는 `<home directory>/`로 바꿨다. 그 밖에는 조사가 낸 그대로다.

## 다시 해 보기

```
python3 scripts/validate_bundle.py
python3 context/evidence/OPS-009/instruction22_reach.py
python3 context/evidence/OPS-009/adr_limits_check.py origin/main
python3 context/evidence/OPS-009/registry_rules_check.py
python3 context/evidence/OPS-009/conservation_check.py --table /tmp/conservation_table.json
```

앞의 것은 main의 검사 그대로다(registry를 JSON으로 읽고 겹친 key를 거부하는 것까지). registry와 task 목록의 맞물림을 보는 검사는 제안 branch의 `scripts/validate_bundle.py`로 돌린다(`checks.txt`에 그렇게 돌린 명령이 있다).

뒤의 둘은 registry나 task 목록을 고칠 때마다 작성자가 돌린다(ADR-036 적용 세부 9). 증거 script이고 gate가 아니다: `scripts/`에 있지 않고 `make`와 CI가 돌리지 않으며 어떤 변경도 거부하지 않는다.

## 3차: 원인과 바꾼 방법

이 변경의 독립 리뷰는 두 회차를 통과하지 못했다(1차 0788a4f, 2차 a7925df). 세 번째 회차 앞에서 지적 하나하나를 고치기 전에 원인을 보았다(ADR-035 결정 7, 적용 세부 5). 분류: **수정이 만든 새 결함**과 **잘못된 설계**. reviewer가 기준을 옮긴 것은 아니다: 두 회차 모두 소유자의 지시와 이 변경이 스스로 적은 규칙에 대어 본 것이다.

| 원인 | 그 증거 | 바꾼 방법 |
|---|---|---|
| (가) 규칙을 ADR-036과 registry의 `rules`에 글로 적고, 모든 기록이 그것을 지키는지 대어 보는 검사가 없었다. 규칙을 더할 때마다 지적된 기록만 고쳤다 | 규칙 검사를 처음 돌렸을 때(a7925df) 86건이 걸렸다. reviewer가 이름한 것은 그 일부였다(1차 M1·M9, 2차 M11·M15·M16, N2·N3, L4) | 기계로 볼 수 있는 규칙마다 검사를 쓰고(`registry_rules_check.py`), 전체에 돌려 걸린 기록을 모두 고쳤다. 문서의 수는 검사가 registry에서 다시 센다 |
| (나) 항목을 묶고 나누고 좁힐 때, 앞의 수용 기준과 줄이 뒤의 항목들에 다 있는지 대어 보지 않았다. 최초 감사에서 후보를 묶을 때부터 그랬다: 묶음의 수용 기준을 대표 후보의 글이나 요약으로 적었다 | 2차 리뷰가 읽은 상태(a7925df)에서 열린 항목의 후보 285개 가운데 202개의 수용 기준이 항목에 글자 그대로 있지 않았다. 빠진 의무 넷(2차 M12·M13·M14, N4)과 note에만 있던 약속 여섯 | 후보의 수용 기준을 항목에 글자 그대로 싣고(`source_acceptance`), 옮긴 구절은 간 곳을 적는다(`moved`). 나누고 좁힌 항목은 보존 대조(`conservation_check.py`)로 본다. 갈 곳이 없던 것은 항목이 되었다(BL-203–BL-206) |
| (다) "이미 승인되었다"를 ADR의 상태 줄이나 가까운 지시에서 읽고, 그 승인의 기록이 스스로 적는 대상을 읽지 않았다. 그것을 받치던 script는 줄의 첫 25자만 견주고 git의 실패를 넘겼다 | ADR-029의 상태 줄은 결정 10을 승인 밖으로 적는데 BL-155가 `merge`였다(2차 M2). ADR-035의 승인은 결정 1–9다(2차 M5). 줄 전체로 견주니 승인 뒤에 고쳐진 한계 줄이 열둘이었다(앞의 출력은 0, L5) | 닫힌 한계와 `merge` 항목마다 기대는 글을 자리와 함께 글자 그대로 옮기고 그 글이 미치는 범위를 적었다(`approval_basis`). 글이 닿지 않는 여섯을 다시 열었다. `adr_limits_check.py`를 다시 썼다 |
| (라) task의 전달 기록을 지적의 글에 맞춰 필드 하나씩 고쳤다 | P1-006E의 `main_verified`가 두 번 지적되었다(1차·2차 M10) | 전달 기록을 고칠 때에는 ADR-029 결정 5의 글 전체를 읽고 여덟 key를 다 본다. 규칙 검사의 R12가 모든 task의 꼴을 본다 |

규칙 검사가 고치기 전에 건 것(`registry_rules_check_before.txt`, 86건): R17 근거의 글을 옮겨 적지 않은 닫힌 한계·제외·`merge` 56, R08 닫힌 묶음의 후보 줄에 `evidence`가 없는 것 17, R12 `delivery`가 없거나 꼴이 틀린 task 4, R15 registry와 다른 문서의 수 3, R11 조건과 맞지 않는 일정 2, R13 `no`인데 보호 경로에 닿는 것 2, R05 `NEEDS_APPROVAL`인데 task를 가리키는 것 1, R14 지켜야 하는 보호에 까닭을 적는 갈래 1. 고치는 동안 검사를 넓혔고(R13·R14가 `source_acceptance`도 보고, 이름으로 든 ADR에 적는다는 문장도 찾는다) 그것이 더 찾은 것이 BL-086, BL-091, BL-179(`merge`로 고쳤다)와 BL-037, BL-151의 구절이다. 고친 뒤(`registry_rules_check.txt`): 0건, 예외 넷(R05의 BL-073과 BL-155, R12의 P1-003D와 P1-GATE: 까닭은 registry의 `exceptions`).

보존 대조가 찾은 것(`conservation_check.txt`): 후보 379개 가운데 열린 항목의 210개는 실어서, 82개는 원래 글자 그대로 있어서 보존되고 87개는 닫힌 항목의 것이다. 옮겼다고 적은 구절 18(다른 항목으로 6, `main`에서 끝난 것 9, 바뀐 것 3). 후보의 줄 978개는 모두 어느 항목에 있다(손으로 나눈 줄 하나). 앞의 세 상태의 수용 기준 구절 267개 가운데 253개는 같은 항목에, 1개는 다른 열린 항목에 글자 그대로 있고, 3개는 닫힌 항목의 것이며, 10개는 글이 달라져 손으로 적었다. 처음 돌렸을 때 실리지 않은 후보가 하나 걸렸다(BL-055: 증거 파일의 사본과 글이 달랐다)가 고쳐져 지금은 0건이다.

## 4차: 원인과 바꾼 방법

3차 수정(4bad3f6)의 독립 리뷰도 통과가 아니었다: Codex CLI FAIL(1차의 M2·M5가 일부 열림, 새 medium M17–M20, low L7–L12), 새 문맥 Claude PASS(low R3-1–R3-10). 네 번째 회차 앞에서 고치기 전에 원인을 다시 보았다(ADR-035 결정 7). 이 절의 "고치기 전"의 수는 4bad3f6의 registry에 새 검사를 돌린 것이다(`registry_rules_check_before4.txt`, `conservation_check_before4.txt`: commit 8983973). 총괄 agent가 낸 원인의 읽기 여섯을 지적과 그 출력에 대어 보았다: 여섯 모두 맞고, 셋은 범위가 더 넓었다(아래 "읽기와 달랐던 것").

분류(결정 7의 일곱 가운데): **수정이 만든 새 결함**(가·나·다: 3차가 규칙을 검사로 옮기고 `source_acceptance`를 지켜야 하는 글로 만들면서 생긴 것), **잘못된 설계**(공통 원인), **첫 리뷰의 누락**(마·바: 작성 쪽이 자기 규칙을 자기 변경에 대지 않았다. 3차의 원인 (나)도 최초 감사에서 후보를 묶을 때부터의 누락이었는데 그때의 분류에 이 이름을 적지 않았다: 새 문맥 Claude의 3차 관찰). reviewer가 기준을 옮긴 것은 아니다.

**공통 원인.** 이 변경은 항목 207개마다 분류(승인 등급, 상태, 닫은 근거)를 적는다. 독립 리뷰는 그 가운데 일부를 읽는다. 3차는 규칙을 "모든 기록의 검사"로 옮겼지만 검사 가운데 둘(R13·R14)은 낱말의 pattern이었고, 나머지 분류는 손으로 읽은 것이었다. pattern이 아는 낱말과 reviewer가 이름한 기록에서만 닫혔고, 표본을 바꿀 때마다 같은 종류가 새로 나왔다. 같은 원인이 3차에 이어 되풀이되었으므로(3차의 원인 (가)) 결정 7대로 구조를 바꾼다: 종류마다 **모든 기록에 거는 불변조건**을 두고, 기계가 뜻을 볼 수 없는 곳은 **항목마다 적은 글**을 검사가 요구하고 그대로 출력한다. 말없이 지나가는 기록을 두지 않는다. 그리고 `no`라는 분류가 스스로 아무것도 허락하지 않게 한다(아래 사).

| 원인 | 그 증거 (고치기 전, 4bad3f6) | 바꾼 방법 |
|---|---|---|
| (가) 보호되는 글과 경로를 낱말의 pattern(R13)으로 찾았다. "승인된 ADR에 적는다"는 의무가 pattern이 아는 말투에서만 닫혔다 | Codex M2(BL-047, BL-178, BL-057, BL-142), Claude R3-4(BL-109, BL-178). R19(이름이 나오기만 하면 건다): 열린 `no` 60개 가운데 39개가 ADR·정책·gate 파일·검증 target과 script·migration·공개 계약을 이름하고 그 쓰임을 적은 글이 없다. `merge` 30개 가운데 10개는 `approval_reason`이 들지 않은 이름을 수용 기준이나 줄에 둔다 | R19: `decision`이 아닌 열린 항목은 이름마다 쓰임을 적는다. `no`는 그 일이 무엇을 고치는지(`protected_reading.changes`)와 이름마다 그것을 읽기만 하는지(`mentions`)를 적고, 고치는 것이면 `merge`나 `decision`으로 올리거나 그 구절을 주인 항목으로 옮긴다(`moved`). 검사가 그 글을 그대로 출력한다 |
| (나) `source_acceptance`를 지켜야 하는 글로 만들면서 생긴 불변조건 — 나눈 후보의 구절은 한 항목의 일이다 — 을 보는 검사가 없었다. 실은 글이 항목의 수용 기준과 어긋나는데 `moved`가 없는 구절도 같다 | Codex M17(BL-192가 P4-000의 구절을 그대로 싣는다). 보존 대조 E: 줄이 다른 항목에도 있는 열린 후보 9쌍 가운데 5쌍에 어느 구절이 어느 항목의 일인지 기록이 없다. B: member id를 source 없이 견주어(L7) 9줄은 집을 가릴 수 없다(N46의 `task` 줄은 실제로 없었다). 읽어서 찾은 것: BL-010("AT-001은 PASSED로 올릴지 … 정한다"), BL-047(구절 둘), BL-069와 BL-150의 갈래(R14를 넓히니 걸렸다) | 보존 대조에 E(나눈 후보: 옮긴 구절이나 손으로 적은 글)를 더하고 B를 source로 견준다. R14의 갈래 pattern을 넓혔다. `decision`이 아닌 열린 항목 90개의 실은 글을 이번에 모두 읽어 수용 기준과 어긋나는 구절에 `moved`를 적는다 |
| (다) READY를 "task가 있다"로 검사했고(R06) "지금 시작할 수 있다"로 보지 않았다 | Codex M19(BL-037, BL-202). R21: READY 36개 가운데 23개가 걸린다 — task가 BLOCKED인 것 3(P1-GATE), task가 끝나지 않은 task를 기다리는 것 9(OPS-010·OPS-011이 OPS-009를 기다린다), 조건의 글이 지금이 아닌 것 11 | R21: READY는 task가 막혀 있지 않고, 그 task가 기다리는 task가 모두 DONE이고, 항목이 의존을 이름하지 않고, 시작 조건이 "지금 할 수 있다"나 "시작했다"로 시작하는 것이다. 아니면 SCHEDULED나 BLOCKED이고 조건을 `dependencies`에 적는다. 일부만 지금 할 수 있으면 나눈다 |
| (라) "gate에 닿는 항목은 다섯뿐이다"라는 요약을 gate 보고서에서 뽑지 않고 task P1-GATE의 막힌 까닭에서 옮겨 적었다 | Codex M18, Claude R3-6. main의 `context/gates/P1_GATE.md` "사람이 정할 것"의 표는 Exit Criterion 17의 재측정, P1-004B 승인의 읽기(Criterion 13, ADR-029 결정 7 (가)), 조건부 승인의 판정을 gate에 닿는 것으로 적는다. BL-102는 그 셋을 닿지 않는 조사와 한 항목에 묶고 초안 때의 문장을 그대로 두었다 | 다섯이라는 문장을 지운다. gate에 닿는 항목의 목록은 gate 보고서의 표를 줄마다 읽어 만들고 그 줄을 가리킨다. BL-101·BL-102를 main의 보고서에 맞추고 gate가 요구하는 것과 그렇지 않은 것을 나눈다 |
| (마) registry의 등록 규칙(리뷰가 남긴 것은 등록한다)을 이 변경의 리뷰가 남긴 것에 대지 않았다 | Codex M20(N6은 ADR-036 한계 12에만 있었다). R22: 세 회차의 지적 58개 가운데 23개에 처리가 적혀 있지 않다(1차부터 열린 M2·M5, 2차 N6, 3차의 20개) | 지적의 장부(`review_findings.json`)를 두고 R22가 지적마다 처리(그 reviewer가 닫았다, 고쳤고 확인을 기다린다, 등록했다)를 요구한다. 고치지 않는 low는 항목이 된다 |
| (바) 닫은 근거의 규칙(rule 4: 상태 줄만으로는 근거가 아니다)을 적고도 그 규칙에 걸리는 닫힘을 "약한 근거"라고 적은 채 닫아 두었다 | Codex M5, Claude R3-5. R20: 닫힌 한계·제외 24개 가운데 6개 — 상태 줄뿐인 것 3(BL-003, BL-004, BL-005), 인용한 글이 소유자가 이름으로 고르지 않았다고 적는 것 1(BL-062), ADR의 상태 줄이 항목별 답이 없었다고 적는 것 1(BL-104), ADR이 아직 "제안"인 것 1(BL-105). BL-171은 검사가 걸지 못하고 읽어서 찾는다(상태 줄이 명시 승인을 결정 7·8로 적는다) | R20을 두고 걸리는 것과 BL-171을 `NEEDS_APPROVAL`로 다시 연다(BL-088과 한 번에 묻는다). 규칙의 글은 그대로다: 문서 전체의 승인을 받아 주는 예외를 두지 않는다 |
| (사) `approval_required`를 등록 때 한 번 정한 값으로 두고, 그 값이 뒤의 일을 허락하는 것처럼 읽히게 했다 | 위 (가)·(나)의 사례 모두가 "`no`이니 그대로 간다"로 읽힐 때 문제가 된다 | ADR-036 적용 세부와 registry의 규칙에 더한다: `approval_required`는 등록 때의 판단이다. 항목을 task로 편입하거나 시작하기 전에 실은 글까지 모두 지시 23 §6의 목록에 다시 대어 보고 그 결과를 task 기록에 적는다. merge 때 실제 diff를 AGENTS.md의 목록에 대는 것이 마지막 통제다. `no`는 스스로 아무것도 허락하지 않는다 |

**읽기와 달랐던 것.** (가) pattern의 말투만이 아니었다: 3차의 검사는 수용 기준의 글만 보았고 묶음의 줄(members)을 보지 않았다. "묶음의 문장마다 고친다"는 항목에서는 줄이 곧 할 일이다(BL-027의 줄에 ADR-009·ADR-001·ADR-002의 상태 줄이, BL-037의 줄에 ADR-024의 머리말이 있었다). R19는 줄도 본다. (다) 걸린 것은 reviewer가 든 둘이 아니라 23개다. OPS-010·OPS-011의 아홉은 이 변경(OPS-009)이 main에 들어가 DONE이 되어야 시작할 수 있다: 그 전에는 READY가 아니다. (바) BL-104는 지적에 없었고 검사가 찾았다.

**읽은 범위.** 이번에 작성 쪽이 글 전체를 읽은 것: 열린 `no` 60개와 `merge` 30개의 제목·설명·수용 기준·실은 글·줄, 닫힌 한계·제외 24개의 근거. 읽지 않은 것: `decision` 68개의 실은 글(가장 무거운 등급이고 소유자의 답 전에는 시작하지 않는다)과 닫힌 항목의 나머지. 검사가 보지 못하는 것은 아래 "이 증거가 보이지 않는 것"과 규칙 검사 출력의 끝에 있다.

**기록.** 새 검사와 고치기 전의 출력은 commit 8983973에 들어갔고, 이 절은 바로 다음 commit에 들어갔다(그 commit의 글은 이 절이 함께 들어간 것처럼 적었다: 이 절을 넣는 명령이 실패한 것을 commit 뒤에 알았다. amend하지 않는다). 수정은 그 뒤의 commit이다.

## 이 증거가 보이지 않는 것

- 규칙 검사와 보존 대조는 꼴과 글의 일치를 본다. `approval_basis`의 글이 그 줄에 있는지는 보지만 그 글이 정말 이 항목의 내용을 덮는지는 보지 못한다. 보호 경로와 "까닭을 적는 갈래"는 낱말의 pattern으로 찾는다: 다르게 쓴 문장은 놓친다. 보존 대조에서 글이 달라진 구절은 손으로 적은 표에 기댄다. 무엇을 기계로 보지 않았는지는 규칙 검사의 출력 끝("not checked by a program")에도 있다.
- `related_requirements`의 ID는 유효하지만 거칠다(물려받은 ID여서 넓게 잡힌 항목이 있다: ADR-036 한계 12).

- 분류가 옳은지. 제안한 검사도 기록의 꼴과 두 파일의 어긋남만 본다. `decision`과 `merge`의 경계, 승인이 어느 한계까지 덮는지는 판단이고 항목의 `approval_reason`과 `verification_evidence`에 근거를 적었을 뿐이다.
- 영역 조사는 읽기만 했다(code와 기록의 읽기, 검색, 읽기 전용 git·gh 명령). test, build, 변형 검사를 돌려 확인한 항목은 없다. `VERIFIED_DONE`의 근거는 code와 test의 읽기, 그리고 `main` 끝의 CI run이다.
- 조사하지 못한 범위는 감사 보고의 같은 이름의 절에 있다.
