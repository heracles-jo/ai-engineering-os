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

## 이 증거가 보이지 않는 것

- 규칙 검사와 보존 대조는 꼴과 글의 일치를 본다. `approval_basis`의 글이 그 줄에 있는지는 보지만 그 글이 정말 이 항목의 내용을 덮는지는 보지 못한다. 보호 경로와 "까닭을 적는 갈래"는 낱말의 pattern으로 찾는다: 다르게 쓴 문장은 놓친다. 보존 대조에서 글이 달라진 구절은 손으로 적은 표에 기댄다. 무엇을 기계로 보지 않았는지는 규칙 검사의 출력 끝("not checked by a program")에도 있다.
- `related_requirements`의 ID는 유효하지만 거칠다(물려받은 ID여서 넓게 잡힌 항목이 있다: ADR-036 한계 12).

- 분류가 옳은지. 제안한 검사도 기록의 꼴과 두 파일의 어긋남만 본다. `decision`과 `merge`의 경계, 승인이 어느 한계까지 덮는지는 판단이고 항목의 `approval_reason`과 `verification_evidence`에 근거를 적었을 뿐이다.
- 영역 조사는 읽기만 했다(code와 기록의 읽기, 검색, 읽기 전용 git·gh 명령). test, build, 변형 검사를 돌려 확인한 항목은 없다. `VERIFIED_DONE`의 근거는 code와 test의 읽기, 그리고 `main` 끝의 CI run이다.
- 조사하지 못한 범위는 감사 보고의 같은 이름의 절에 있다.
