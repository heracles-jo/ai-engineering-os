# OPS-009의 증거 — backlog의 소급 감사

기준 문서는 [ADR-036](../../../docs/adr/ADR-036.md), 결과는 [`context/BACKLOG.yaml`](../../BACKLOG.yaml)과 [감사 보고](../../audits/2026-12-23_BACKLOG_AUDIT.md)다. 감사는 2026-12-23에 `main` 06ebcd3을 보고 했고, 2026-12-24에 PR #45가 들어온 `main` dde676b에 대어 바뀐 것만 다시 보았다(첫 증분 확인). 같은 날 이 변경의 독립 리뷰 둘이 낸 지적에 따라 분류를 다시 보았다(감사 보고의 "독립 리뷰 뒤의 재분류").

이것은 작성한 agent의 기록이다. 독립 리뷰의 결과가 아니다.

## 파일

| 파일 | 무엇인가 |
|---|---|
| `candidates/<영역>.json` (열 개) | 영역 조사가 낸 후보 388개. 후보마다 출처(`source`), 기록이 말한 것(`record_says`), `main`에 대어 본 명령과 결과(`main_check`), 조사가 낸 분류(`status`), 그리고 registry의 어느 항목이 되었는지(`registered_as`: 재분류에서 항목을 나눈 뒤의 ID다)가 있다. 파일 머리의 `sources_read`는 그 조사가 읽은 것, `not_examined`는 읽지 못한 것이다 |
| `not_registered.json` | registry에 넣지 않은 후보 9개와 까닭. `title`은 최초 감사 때의 문장이고 `now`가 2026-12-24의 상태다 |
| `named_checks.txt` | 지시 23 §2가 이름한 항목마다 `main`에서 돌린 명령과 출력, GitHub의 지금 상태(runner 등록, 공개 여부, `main`의 보호 규칙, ruleset, fork run의 승인 설정), `main` 끝의 CI run. 끝의 "증분 확인" 절은 2026-12-24에 `main` dde676b에서 돌린 것이다 |
| `instruction22_reach.py`, `instruction22_reach.txt` | 소유자 지시 22 §2가 backlog마다 적으라고 한 것이 registry의 모든 항목에 있는지(관련 요구사항의 ID는 `docs/TRACEABILITY.csv`에 있는 것인지, 없으면 까닭이 있는지), task와 항목이 서로를 가리키는지 보는 작은 확인과 그 출력. 값이 옳은지는 보지 않는다. 처음에는 P1-003F·G·H만 보았다(그 출력은 `named_checks.txt`의 끝) |
| `adr_limits_check.py`, `adr_limits_check.txt` | ACCEPTED_LIMITATION으로 닫은 ADR마다, 승인이 가리키는 commit과 지금의 `main`에서 한계의 줄이 같은지(뒤에 더해진 줄이 없는지) 본 것과 그 출력. 줄의 첫머리를 견준 것이고, 승인이 한계 하나하나를 덮는지를 판단하지 않는다 |
| `checks.txt` | 끝내기 전에 돌린 검사의 명령과 종료 code. registry와 task 목록의 어긋남을 거부하는 검사는 이 변경에 없다(검증 script의 변경이라 따로 제안했다: ADR-036 적용 세부 9, registry의 BL-181, branch `agent/OPS-009-2`). 그 검사를 이 변경의 두 파일에 한 번 돌린 결과가 이 파일에 있다. 그 검사가 무엇을 거부하는지 보이는 변형 실행(`backlog_check_mutations.py`와 그 출력)은 그 제안의 증거로 옮겼다 |

영역 조사의 분류와 registry의 분류가 다른 곳이 있다. 조사의 분류는 `candidates/`의 `status`에 그대로 남겼고, 달리 정한 까닭은 감사 보고의 "판단이 갈린 것"과 항목의 `note`에 있다.

`candidates/`의 글에서 개인 장비의 home directory 경로는 `<home directory>/`로 바꿨다. 그 밖에는 조사가 낸 그대로다.

## 다시 해 보기

```
python3 scripts/validate_bundle.py
python3 context/evidence/OPS-009/instruction22_reach.py
python3 context/evidence/OPS-009/adr_limits_check.py origin/main
```

앞의 것은 main의 검사 그대로다(registry를 JSON으로 읽고 겹친 key를 거부하는 것까지). registry와 task 목록의 맞물림을 보는 검사는 제안 branch의 `scripts/validate_bundle.py`로 돌린다(`checks.txt`에 그렇게 돌린 명령이 있다).

## 이 증거가 보이지 않는 것

- 분류가 옳은지. 제안한 검사도 기록의 꼴과 두 파일의 어긋남만 본다. `decision`과 `merge`의 경계, 승인이 어느 한계까지 덮는지는 판단이고 항목의 `approval_reason`과 `verification_evidence`에 근거를 적었을 뿐이다.
- 영역 조사는 읽기만 했다(code와 기록의 읽기, 검색, 읽기 전용 git·gh 명령). test, build, 변형 검사를 돌려 확인한 항목은 없다. `VERIFIED_DONE`의 근거는 code와 test의 읽기, 그리고 `main` 끝의 CI run이다.
- 조사하지 못한 범위는 감사 보고의 같은 이름의 절에 있다.
