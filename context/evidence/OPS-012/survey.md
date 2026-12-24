# OPS-012 조사 — "Phase 전환은 그때의 사람 승인이다"를 말하거나 그것에 기대는 문장

- 대상: main `cb37a8b`의 저장소 전체(문서, prompt, 정책, context, code, script, workflow). 행 번호는 모두 **그 commit의** 것이다(이 변경 뒤에는 몇 줄씩 밀린다).
- 근거: 소유자 지시 31 §7 "관련 문서를 전체 조사하여 기존 수동 Phase 전환 정책과 충돌하는 내용을 일관되게 변경한다 … 필요한 문서만 변경하고 기존 결정의 이력은 보존한다" ([원문](../../audits/2026-12-24_OWNER_INSTRUCTION_31.md)), [ADR-038](../../../docs/adr/ADR-038.md).
- 방법 (1) 넓은 검색: `raw_search.sh`(승인을 뜻하는 말과 Phase·gate를 뜻하는 말)의 출력 248줄([raw_matches_main_cb37a8b.txt](raw_matches_main_cb37a8b.txt))을 한 줄씩 읽고 아래 표의 어느 하나에 넣었다. 대부분은 수동 전환을 말하는 문장이 아니다("라").
- 방법 (2) 이름이 든 문서의 둘째 검색: 지시 31 §7이 이름을 든 문서와 그 문서가 가리키는 문서(AGENTS.md, CLAUDE.md, GEMINI.md, `prompts/` 전부, 헌법, 정책 registry, `docs/ROADMAP.md`와 ROADMAP·EVOLUTION·SDLC 명세, 개발 방식 전환 gate 문서, Multi-AI 개발 정책, 자체 개발 runbook, task catalog)에서 승인을 뜻하는 말이 든 줄 전부(`named_docs_search.sh`, 136줄: [named_docs_matches_main_cb37a8b.txt](named_docs_matches_main_cb37a8b.txt))를 뽑았다. 그 가운데 넓은 검색에 걸리지 않은 104줄을 읽었다. 수동 전환을 말하는 문장은 셋이었고 표에 "읽어서"로 적었다. 나머지는 다른 승인이다(승인된 provider·surface·ADR, 자기 변경의 승인 금지, high risk의 승인, 비용의 승인, 대체 표의 승인).
- 방법 (3) 따로 읽은 것: ADR-018·020·027·029·035, P1 gate 보고서의 "판정 요약"·"P2 진입 가능 여부"·"사람이 정할 것", `context/PROJECT_STATUS.md`, `context/HANDOFF.md`, `context/ACTIVE_TASKS.yaml`의 `gate`와 P1-GATE 기록.
- 한계: 검색은 말로 찾는다. 위의 말을 하나도 쓰지 않고 수동 전환에 기대는 문장이 (2)·(3) 밖의 문서에 있으면 이 조사에 없다. code, test, script, workflow에는 Phase 전환을 다루는 것이 없다(넓은 검색에 걸린 것은 `cmd/controlplane/runbook_test.go:51`과 `scripts/pr-audit.py`의 두 줄뿐이고 "라"에 있다).
- 한 일의 뜻: **고침**은 문장을 새 규칙으로 바꾸고 그 전의 문장을 같은 자리에 따옴표로 남긴 것, **주**는 문장을 그대로 두고 날짜가 있는 주를 붙인 것(승인된 ADR, 명세의 조항, 그때의 기록), **둠**은 건드리지 않은 것이다.
- 넓은 검색의 모든 줄이 아래 어느 표에 들어 있는지는 `check_survey.py`가 본다(출력은 [README](README.md)).

## 수

| | 자리 |
|---|---|
| 넓은 검색이 낸 줄 | 248 (파일 77개) |
| 읽어서 더 찾은 자리 (검색에 걸리지 않았다) | 3 |
| 가. 고침 | 23 |
| 나. 주 | 주 21개가 덮는 71줄 (P1 gate 보고서는 주 하나가 49줄, HANDOFF의 P1-GATE 절은 기록 하나가 3줄, 나머지 19줄은 줄마다 하나) |
| 다. 둠 — 수동 전환을 말하지만 이력, 원문 기록, 여섯 전환 밖 | 25줄, 그리고 directory 둘(`context/audits/` 31줄, `context/evidence/` 19줄) |
| 라. 둠 — 넓은 검색에 걸렸지만 수동 전환을 말하지 않는다 | 82 |
| 합 | 23 + 71 + 25 + 50 + 82 = 251 = 248 + 3 |

"자리"는 main의 한 줄이다. 한 줄에 그런 문장이 둘 있어도 하나로 셌다. 수동 전환을 말하거나 그것에 기대는 문장은 가·나·다에 있다: 고친 23줄, 주가 덮는 71줄(그 가운데 P1 gate 보고서의 49줄은 스무 줄만 그런 문장이고 나머지는 조건부 승인의 조건과 사실의 기록이다), 둔 25줄과 두 directory.

## 가. 고침 (23)

| 자리 | 그 전의 문장 | 한 일 |
|---|---|---|
| `AGENTS.md:8` | "다음 Phase 진입은 사람 gate 승인." | 그 Phase의 필수 gate 조건이 모두 채워졌을 때만 진입한다로 고치고 "Phase 전환" 항목과 ADR-038을 가리켰다. 그 전의 문장을 남겼다 |
| `AGENTS.md:21` | "정책 변경과 Phase 전환은 사람 승인이다." ("금지 그대로"의 마지막 문장) | "정책 변경은 사람 승인이다. Phase 전환은 아래 "Phase 전환"을 따른다"로 나눴다. 금지 일곱은 글자 그대로다. 그 전의 문장과 "소유자가 지시 31로 그 가운데 Phase 전환만 바꿨다"를 남겼다 |
| `AGENTS.md:27` | "사용자가 P4 진입을 승인하기 전에는 넘어가지 않는다." | P3→P4도 사전 조건부 승인에 든다, ADR-038 결정 5의 조건이 모두 채워지면 추가 승인 요청 없이 P4-000, 하나라도 아니면 넘어가지 않는다 |
| `prompts/MASTER_PROMPT.md:7` | "phase gate를 사람에게 보고하고 다음 단계는 승인 후 수행한다." | 결과를 보고한다, 다음 Phase는 ADR-038의 조건이 모두 채워졌을 때만 답을 기다리지 않고 시작한다 |
| `prompts/MASTER_PROMPT.md:9` | "… 사용자의 P4 승인 뒤에는 P4-000으로 …" | P3→P4 전환의 조건(ADR-038 결정 5)이 모두 채워진 뒤에는 |
| `prompts/phases/P1.md:12` `prompts/phases/P2.md:12` `prompts/phases/P3.md:12` `prompts/phases/P4.md:12` `prompts/phases/P5.md:12` `prompts/phases/P6.md:12` | "다음 P<n+1>로 자동 진입 금지." | 다음 Phase 진입은 ADR-038의 조건이 모두 채워졌을 때만 한다: 채워지면 보고하고 답을 기다리지 않고 시작, 아니면 진입하지 않고 원인을 고쳐 다시 판정(P3은 결정 2와 결정 5) |
| `prompts/phases/P3.md:29` | "사용자가 P4 진입을 승인하기 전에는 P4-000을 시작하지 않는다." | 조건이 모두 채워지면 추가 승인 요청 없이 P4-000, 하나라도 아니면 시작하지 않는다 |
| `prompts/phases/P4.md:24` (읽어서) | "전제는 P3 gate, Development Transition Gate, 사용자의 P4 승인이다." | 전제는 그 둘을 포함한 P3→P4 전환의 조건(ADR-038 결정 5)이 모두 채워진 것이다 |
| `docs/ROADMAP.md:29` | "통과와 사용자 승인 전에는 P4로 가지 않는다" | 둘을 포함한 전환의 조건이 모두 채워지기 전에는 P4로 가지 않는다 |
| `docs/ROADMAP.md:68` (읽어서) | "전환은 P3 gate와 전환 gate의 조건 열 개, 사용자의 P4 승인이 모두 있어야 한다." | 조건이 모두 채워져야 하고, 채워지면 전환 보고서 뒤 추가 승인 요청 없이 P4-000 |
| `docs/specifications/EVOLUTION.md:5` | "… + 사용자의 P4 승인 뒤 P4-000에서 …" | "…를 포함한 P3→P4 전환의 조건(ADR-038 결정 5 …)이 모두 채워진 뒤 P4-000에서". ADR-020이 더한 "Development transition" 문단의 한 구절이다(명세의 원래 조항은 건드리지 않았다) |
| `docs/DEVELOPMENT_TRANSITION.md:8` | "이 gate를 통과하고 사용자가 P4 진입을 승인하면" | 이 gate를 통과하고 P3→P4 전환의 조건이 모두 채워지면 |
| `docs/DEVELOPMENT_TRANSITION.md:72` | "P4 진입은 사용자의 승인이다. 조건을 다 채워도 자동으로 넘어가지 않는다." | 소유자가 미리, 조건부로 승인했다, 조건이 모두 채워지면 전환 보고서 뒤 추가 승인 요청 없이 P4-000, 판정은 독립 reviewer 둘, 하나라도 아니면 넘어가지 않는다 |
| `docs/DEVELOPMENT_TRANSITION.md:74` (읽어서) | "승인 뒤의 첫 task는 P4-000이다." | "전환의 조건이 채워진 뒤의 첫 task는 P4-000이다" |
| `docs/MULTI_AI_DEVELOPMENT_POLICY.md:3` | "전환 gate와 사용자의 P4 승인 뒤, P4-000부터다." | 전환 gate를 포함한 P3→P4 전환의 조건이 모두 채워진 뒤, P4-000부터다 |
| `docs/SELF_DEVELOPMENT_RUNBOOK.md:8` | "조건 열 개가 PASSED이고 사용자가 P4 진입을 승인했다." | 조건 열 개가 PASSED이고 P3→P4 전환의 조건이 모두 채워졌다 |
| `docs/SELF_DEVELOPMENT_RUNBOOK.md:32` | "Phase의 끝이면 gate 보고와 사람 승인" (절차표 15단계) | Phase의 끝이면 gate의 판정과 보고: 조건이 모두 채워지면 답을 기다리지 않고 다음 Phase의 첫 task, 아니면 원인을 고쳐 다시 판정. P7 뒤의 release는 사람 승인 |
| `docs/TASK_CATALOG.md:31` | "P3 gate·전환 gate·사용자 승인 뒤" (P4-000) | P3 gate·전환 gate를 포함한 ADR-038 결정 5의 조건이 모두 채워진 뒤 |

고친 자리는 모두 그 전의 문장을 "2026-12-24 전의 문장은 …"로 남겼다.

## 나. 주 (문장은 그대로)

| 자리 | 문장 | 붙인 주 | 고치지 않은 까닭 |
|---|---|---|---|
| `docs/DEVELOPMENT_TRANSITION.md:73` | "P4-000은 ADR-020의 C3, C7, C8에 사용자의 답이 있고 그 답이 요구하는 것이 채워져 있어야 시작한다 … P4 진입의 승인만으로는 그 답이 되지 않는다." | 2026-12-24의 사전 조건부 승인도 같다: 열린 결정(C1–C6, C8)의 답이 아니고 그 해결이 전환의 조건 가운데 하나다 | 문장은 지금도 맞다(지시 31 §5의 마지막 문장과 같은 뜻) |
| `docs/specifications/ROADMAP.md:2` | "Phase gates: … operator review; fail closed on critical tests." | 바로 아래 줄에 "운영 기준 (소유자 지시 31, 2026-12-24)": operator review는 gate 결과의 보고이고 여섯 전환은 그 답을 기다리지 않는다 | 명세의 조항이다. SDLC 명세가 ADR-018 때 한 것처럼 조항은 두고 운영 기준 줄을 더했다 |
| `docs/P1_PLAN.md:8` | "P2로 자동 진입하지 않는다." | 지시 31과 ADR-038: 적용된 뒤에는 gate의 조건이 모두 채워지면 보고하고 답을 기다리지 않고 P2를 시작한다 | P1의 계획 문서다(계획을 세울 때의 원칙). 고쳐 쓰지 않고 주를 붙였다 |
| `docs/P1_PLAN.md:60` | 표 12행의 "사람 승인" | 적용된 뒤에는 ADR-038 결정 2의 조건과 gate 보고서의 독립 리뷰 둘의 통과 | 같다 |
| `docs/adr/ADR-018.md:22` | "다음 Phase로 가기 전에는 gate 검증 결과와 미해결 사항을 보고하고 사람의 승인을 받는다(POL-029 그대로)." | "**바뀜 (사용자 결정 2026-12-24, ADR-038)**" | 승인된 ADR이다: 문장을 두고 날짜가 있는 주를 붙인다(ADR-027이 결정 3에 한 방식) |
| `docs/adr/ADR-018.md:38` | "기존 승인 절차를 유지하는 것: 정책 변경, 보호 규칙 변경, force push, 필수 검증 실패, 운영 배포, Phase 전환." | 이 목록에서 Phase 전환만 ADR-038을 따른다, 나머지는 그대로 | 같다 |
| `docs/adr/ADR-018.md:59` | 대조표 POL-029 행 "Phase 전환은 사람 승인 그대로" | gate가 채워졌을 때의 전환은 소유자의 사전 조건부 승인이다, 미충족이면 착수하지 않는 것은 그대로 | 같다 |
| `docs/adr/ADR-018.md:64` | 대조표 AGENTS.md 행 ""다음 Phase 진입은 사람 gate 승인" … 그대로다" | AGENTS.md의 그 Phase 문장은 ADR-038로 바뀌었다, 금지들은 그대로 | 같다 |
| `docs/adr/ADR-020.md:17` | "사용자가 P4 진입을 승인하기 전에는 다음 Phase로 가지 않는다." | "**바뀜 (사용자 결정 2026-12-24, ADR-038 결정 5)**" | 승인된 ADR |
| `docs/adr/ADR-020.md:18` | "P3 gate와 사용자 승인 뒤에 … 등록한다(P4-000)." | 이 "사용자 승인"은 ADR-038 결정 5의 사전 조건부 승인이다 | 같다 |
| `docs/adr/ADR-020.md:40` | 대조표 "P4 진입은 사용자 승인 … 일치" | P4 진입은 조건이 채워졌을 때 유효한 사전 승인이고 phase prompt의 그 문장도 고쳤다, POL-029의 검증은 그대로 | 같다 |
| `docs/adr/ADR-020.md:52` | C6의 "지금의 해석" 끝 "Phase 전환은 사람 승인" | Phase 전환은 사전 조건부 승인이다, C6은 여전히 사용자의 답을 기다린다(그 승인은 C6의 답이 아니다) | 같다. C6을 답한 것으로 만들지 않았다 |
| `docs/adr/ADR-029.md:67` | "7. Phase gate 전의 검증(결정 3)은 도구 하나로 끝나지 않는다. gate 보고서에 다음을 모두 적는다." | 보탬: (가)–(라)는 ADR-038 결정 2의 조건 2–5를 보이는 방법이고 판정·전환·미충족 때의 일은 ADR-038이 정한다 | 수동 승인을 말하는 문장은 아니다. gate 검증 절차(지시 31 §7 "Gate 검증 절차")와 새 규칙을 잇는 주다 |
| `docs/adr/ADR-035.md:38` | "Phase 전환이 사람의 승인이라는 것은 그대로다: AGENTS.md" | 2026-12-24에 바뀌었다: 소유자가 지시 31로 그 조건부 승인을 인정하고 Phase 전환을 미리, 조건부로 승인했다 | 승인된 ADR |
| `context/gates/P1_GATE.md:3,5,7,18,50,118,326,337,338,340,341,350,356,358,359,360,365,367,370,371,372,378,379,381,384,385,386,387,388,389,390,391,392,393,397,398,399,401,402,404,406,408,411,419,441,490,528,530,532` | "P1에서 P2로 가는 것은 사람의 승인이다", "답이 오기 전에는 P2를 시작하지 않는다", "조건부 승인이 이 저장소의 정책에서 인정되는지는 이 보고서가 정하지 않는다", "어느 쪽인지는 소유자가 정한다", 정책 문서의 문장을 옮긴 표, "사람이 정할 것" 7 | "P2 진입 가능 여부"의 판정 문단 바로 아래에 "**2026-12-24 뒤의 주 (OPS-012. 이 보고서의 판정을 바꾸지 않는다)**" 하나 | gate 보고서는 두 독립 reviewer가 본 판정의 기록이다. 다시 판정하지 않고 주 하나만 달았다: 판정(통과가 아니다), "빠진 것" 1–4-1, 소유자에게 묻는 다른 결정은 그대로다. 49줄 가운데 수동 전환을 말하는 문장은 스무 줄이고(`check_phrases.py -v`의 `[4]`) 나머지는 조건부 승인의 조건과 "P2에 들어가지 않았다"는 사실의 기록이다 |
| `context/ACTIVE_TASKS.yaml:1274` | P1-GATE의 `acceptance` "… 측정의 증거와 사람 승인" | 적용된 뒤에는 "사람 승인" 대신 ADR-038 결정 2의 조건과 gate 보고서의 독립 리뷰 둘의 통과, 증거의 요구는 그대로 | task 기록의 수용 기준이다: 그 전의 글을 남기고 주를 붙였다. `status`는 `BLOCKED` 그대로 |
| `context/ACTIVE_TASKS.yaml:1277` | P1-GATE의 `note` "gate 보고서와 사람 승인이 남았다", "답 전에는 P2의 어떤 것도 시작하지 않는다", 막는 것 (4) "소유자의 답" | note의 끝에 2026-12-24 OPS-012의 문장: 그것들은 그 전의 규칙 아래의 기록이고, 적용된 뒤에는 (4)가 P2 진입의 조건이 아니다. 상태와 (1)–(3)은 그대로 | 같다 |
| `context/HANDOFF.md:43,48,51` | "답 전에는 P2의 어떤 것도 시작하지 않는다", "gate 보고서와 사람 승인이 남았다. P2로 넘어가지 않는다", "남은 것은 gate 보고서와 사람의 승인이다" ("P1-GATE와 P1-003D 인계" 절의 날짜가 있는 기록) | 그 절의 머리에 "**2026-12-24 (소유자 지시 31 뒤, OPS-012)**" 기록 하나 | 날짜가 있는 기록들이다. P1-GATE가 아직 열려 있어 다음 세션이 이 절을 읽으므로 절의 머리에 지금의 규칙을 적었다 |
| `context/HANDOFF.md:97` | "다음 Phase 진입은 사람 승인이다." ("사용자의 요청을 받는 방식" 절) | 2026-12-24에 바뀌었다(ADR-038, 위 "OPS-012 인계") | 날짜가 없는 지금의 규칙 서술이라 그대로 두면 어긋난다. 그 절은 지시 5의 기록이라 문장을 두고 주를 붙였다 |
| `context/HANDOFF.md:127` | "… 조건 열 개, 사용자의 P4 승인 뒤에 P4-000으로 …" ("지금 상태" 절) | ADR-038 결정 5: 조건이 모두 채워지면 추가 승인 요청 없이 P4-000 | 같다 |
| `context/HANDOFF.md:129` | "Phase 전환은 사람 승인이다." ("지금 상태" 절) | 2026-12-24에 바뀌었다(ADR-038) | 같다 |

## 다. 둠 — 수동 전환을 말하지만 이력이거나 여섯 전환 밖이다

| 자리 | 문장 | 까닭 (확인하는 법) |
|---|---|---|
| `prompts/phases/P0.md:12` | "다음 P1로 자동 진입 금지." | P0→P1은 지시 31 §1의 여섯 전환에 없다. 이미 2026-12-19에 사람의 승인으로 지났다(`context/gates/P0_GATE.md` "사용자 결정") |
| `prompts/phases/P7.md:12` | "enterprise deployment requires operator acceptance … 다음 release로 자동 진입 금지." | 지시 31 §6: "운영 환경 배포", "P7 완료 후 정식 Release 및 운영 배포"는 승인을 유지한다 |
| `docs/ROADMAP.md:56` | "제한: enterprise deployment requires operator acceptance" (P7) | 같다 |
| `docs/P0_PLAN.md:4,48` | "P1 자동 진입 금지", "승인 전 P1 착수 금지" | 끝난 Phase의 계획이고 P0→P1이다 |
| `context/gates/P0_GATE.md:28,51,65` | "task마다 PR과 사람 승인을 거쳤고 P1은 시작하지 않았다", "P0 gate 승인 여부", "P0 gate 승인" | 지난 gate의 보고서와 그때의 사용자 결정이다 |
| `context/PROJECT_STATUS.md:12,13,57,108,109,114,117,118,119,120,121,122` | 날짜가 있는 기록: "P0 gate 보고 제출, 사람 승인 대기", "P0 gate 승인 (사용자)", "사용자의 P4 승인 뒤 자체 개발로 전환", "gate 보고서와 사람 승인이 남았다", "조건부 승인의 네 조건 …", "답 전에는 P2 …" | 그날의 상태를 적은 기록이다(줄마다 날짜로 시작한다). 고치면 이력이 사라진다. 2026-12-24의 OPS-012 줄을 끝에 더해 무엇이 바뀌었는지 적었다 |
| `context/HANDOFF.md:47,62,153,480,498` | "조건부 승인이 인정되는지는 소유자가 정한다"(2026-12-23의 기록), "P2는 사용자의 gate 승인 전에는 시작하지 않는다"("2026-12-22의 기록이다" 절), "P2는 사용자 승인 전 진입하지 않는다"("Codex 인계 … 때의 기록이다" 절), "gate 승인 … 모두 답을 받았다"("P0 gate (승인됨)" 절), "P1은 사람 승인 전 착수하지 않는다"("다음: P0 gate 보고" 절) | 절의 제목이나 줄의 머리가 그때의 기록임을 적고 있다. 47은 "P1-GATE와 P1-003D 인계" 절이고 그 절 머리의 2026-12-24 기록이 덮는다. 새 "OPS-012 인계" 절이 "아래쪽의 옛 날짜 기록에 남은 것은 그때의 기록이다"라고 적는다 |
| `context/audits/` | 소유자 지시의 원문과 그때의 감사 기록 31줄. 예: 지시 11 기록 40행 "P2 진입은 여전히 사람의 gate 승인이다", 지시 19 §8 "프로젝트 정책상 사전 조건부 승인이 인정되는 경우" | 원문 기록은 고치지 않는다. 지시 31이 그 뒤의 글이다(ADR-038 "앞선 지시와의 관계") |
| `context/evidence/` | 다른 task의 증거 19줄. 예: P1-GATE 증거 README의 276행 "gate 판정(통과가 아니다, 답 전에는 P2 없음)"과 296행 | 그 task가 그때 본 것의 기록이다 |

이번에 더한 원문 기록에도 같은 문장이 있다(main `cb37a8b`에는 없던 파일이라 위 행 번호에 없다): 지시 28 §0 "P2 기능 구현은 기존 P1 Gate 통과 및 승인 후 시작한다", §11 "기존 Phase 순서와 Gate 정책은 유지한다", 지시 29 §8 "기존 Phase 전환 승인 정책을 유지한다", 지시 30 9항 "기존 Phase 승인 절차에 따라 다음 단계로 진행한다". 원문이라 고치지 않았고, 지시 31과의 앞뒤는 ADR-038 "앞선 지시와의 관계"에 적었다.

## 라. 둠 — 넓은 검색에 걸렸지만 수동 전환을 말하지 않는다 (82)

| 자리 | 무엇인가 | 까닭 |
|---|---|---|
| `AGENTS.md:9` | 출력 항목의 "다음 단계" | Phase가 아니다 |
| `AGENTS.md:12,24` | "정책 30개, Phase gate, 보안 경계는 바뀌지 않는다", "… Phase gate는 바뀌지 않는다" | gate(조건)가 그대로라는 말이고 지금도 맞다: 지시 31은 gate의 조건을 바꾸지 않았고 §6이 "Gate 조건의 완화 또는 삭제"를 승인 대상으로 둔다 |
| `AGENTS.md:20` | "Phase gate에 들어가기 전에 그 Phase의 모든 필수 task가 main에 실제로 반영되었는지 검증한다" | gate 전의 검증(ADR-029)이다. 지시 31 §2의 조건 2·3과 같은 방향이다 |
| `context/ACTIVE_TASKS.yaml:490,521,576,672` | "P2 진입"(P1-003F의 시작 조건), "Phase gate 보고서마다 미해결로 적는다", 끝난 task(OPS-001, OPS-004)의 수용 기준 "Phase gate 유지", "Phase gate 전 main 반영 검증" | 시점과 gate의 유지·검증이다. 승인을 말하지 않는다 |
| `context/HANDOFF.md:7,42,44,45,46,126,157,169` | "P2에 들어가면 P1-003F가 자동 편입 대상이다", "gate는 통과가 아니고 P2에 들어가지 않았다", "Phase gate 전에 … 검증한다", "workflow·검증 script 변경은 사람 승인 대상이다", "ADR-028 … 사용자 승인 전" | 사실의 기록(지금도 맞다: P2에 들어가지 않았다)과 다른 종류의 승인(gate 자체의 변경, ADR의 승인)이다 |
| `context/PROJECT_STATUS.md:9,70,75` | "사용자 승인 후 merge", "사람 승인 대기"(PR), "Phase gate 전에 main 반영을 검증한다" | PR의 merge 승인과 gate 전의 검증이다 |
| `context/gates/P0_GATE.md:62` | "S23, S29 재검증(P1 진입 시)" | 재검증의 시점이다 |
| `docs/CLI_CAPABILITY_MATRIX.md:6,61` | "P2 진입 시 각 CLI를 다시 probe", "비-TTY 자동 진입" | 시점, CLI의 동작 |
| `docs/P0_PLAN.md:23` | "ADR-004 승인은 사람 gate" | ADR의 승인이다 |
| `docs/PRD.md:30` | "각 Phase gate에서 … 제출. 실패 시 다음 Phase 진입 금지." | 실패하면 가지 않는다는 말이고 지금도 맞다(지시 31 §1 "모든 필수 Gate 조건이 충족되면"). 제출은 gate 보고서와 보고다 |
| `docs/PROJECT_CONSTITUTION.md:146,147` `policies/POLICY_REGISTRY.yaml:285,288` `docs/TRACEABILITY.csv:30` `evals/CASES.json:327` | POL-029 "P0–P7 수직 slice, P3 후 제한된 self-development, 진입 gate", "Phase gate 미충족 시 다음 단계 착수 금지" | 사람의 승인을 말하지 않는다. 미충족이면 착수하지 않는다는 것은 새 규칙에서도 그대로다. 지시 31 §7은 "필요한 문서만 변경"이다: 헌법과 registry에는 충돌하는 문장이 없어 고치지 않았다(정책은 서른 개 그대로다) |
| `docs/ROADMAP.md:69` | "전환 뒤에도 자기 변경의 최종 승인 금지, high risk의 사람 승인, Phase gate는 그대로다." | 지금도 맞다 |
| `docs/SELF_DEVELOPMENT_RUNBOOK.md:30,39` | "high risk는 사람 승인 전까지 대기", merge를 허락하는 것은 "독립 리뷰와 CI, 사람의 승인" | high risk와 merge의 승인이다(지시 31 §6의 6) |
| `docs/SOURCE_VALIDATION.md:63,65,73,79` | "P<n> 진입 시" | 재검증의 시점 |
| `docs/TASK_CATALOG.md:3,15` | "해당 Phase gate 및 정책 추적표", "P1 진입 시 세분화" | 승인을 말하지 않는다 |
| `docs/adr/ADR-004.md:11,94` | "해당 Phase 진입 task에서 재확인", "재검증 주기: 각 Phase 진입 시" | 시점 |
| `docs/adr/ADR-018.md:6,13,105` | "범위 밖: … Phase gate", "기존 Phase gate를 유지하고", "Phase gate는 바꾸지 않았다" | gate(조건)의 유지다. ADR-018이 한 일의 기록으로 지금도 맞다 |
| `docs/adr/ADR-020.md:9,31,48,76,78` | "Phase gate는 그대로다", POL-029의 인용, C2·한계의 다른 승인("high risk의 사람 승인을 대신하지 않는다") | gate의 유지, 열린 결정, high risk의 승인이다. C1–C8의 "사용자가 정한다"는 그대로다(지시 31 §5 "아직 결정되지 않은 별도 정책이나 권한") |
| `docs/adr/ADR-021.md:66` `docs/adr/ADR-031.md:31,152,241` `docs/security/THREAT_MODEL.md:76` | "답이 오기 전에는", "답 전에는", "승인 전에는 ADR-011 본문을 고치지 않는다" | 제품의 동작(요청과 답)과 ADR의 승인이다 |
| `docs/adr/ADR-024.md:3,74` `docs/adr/ADR-025.md:3` `docs/adr/ADR-032.md:125` | "사용자 승인 뒤 병합", "사람의 승인을 받은 뒤에 한다"(migration 되돌리기), "주인이 승인하기 전에는 외부의 pull request에서 어떤 job도 돌지 않는다" | high risk 변경, 데이터 변경, fork PR의 승인이다(지시 31 §6) |
| `docs/adr/ADR-029.md:16,27,55` | "Phase gate에 들어가기 전에 … 검증한다", "Phase gate를 바꾸거나 건너뛰지 않는다", "gate 전에 `merged`와 `main_verified` 둘을 채운다" | gate 전의 검증이다. 지금도 맞다 |
| `docs/runbooks/P1_GATE_SMOKE.md:3,161` | "이 절차로 Phase 전환을 승인하지 않는다", "다음 단계 전에" | 앞은 지금도 맞다: smoke 절차는 증거를 모으는 것이고 그것만으로 gate가 통과되지 않는다(ADR-038 결정 2의 마지막 문장). 뒤는 절차의 단계다 |
| `docs/runbooks/RECOVERY.md:114` `cmd/controlplane/runbook_test.go:51` | migration 00011을 되돌리는 것은 "사람의 승인"을 받은 뒤 | 되돌리기 어려운 데이터 변경이다(지시 31 §6의 5). test가 이 말을 고정한다: 건드리지 않았다 |
| `docs/security/THREAT_MODEL.md:5,53,54` | "각 phase gate에서 … 고친다", T-19 "사람 gate"(자체 진화가 보안 설정을 바꾼다), T-20 "PR과 사람 승인" | 갱신의 시점, 보안 설정 변경과 개발 agent의 통제다(지시 31 §6의 2) |
| `docs/specifications/SECURITY.md:4` | "개인은 사람 승인 가능" | 제품의 승인 정책이다 |
| `prompts/phases/P0.md:2` `prompts/phases/P1.md:2` `prompts/phases/P2.md:2` `prompts/phases/P3.md:2` `prompts/phases/P4.md:2` `prompts/phases/P5.md:2` `prompts/phases/P6.md:2` `prompts/phases/P7.md:2` | "이전 phase gate 기록 확인" | 기록의 확인이다 |
| `prompts/phases/P3.md:27` `prompts/phases/P4.md:26` `prompts/phases/P5.md:25` | "사용자가 대체 표를 승인하기 전에는 대체하지 않고"(ADR-020 C4), "high risk의 사람 승인", "승인 규칙은 그대로다 … gate를 스스로 고치지 않음" | 열린 결정과 high risk의 승인이다(지시 31 §5의 마지막 문장, §6) |
| `scripts/pr-audit.py:18,396` | "phase gate" (주석과 출력) | 감사 도구의 말이다. script는 건드리지 않았다 |

## 읽었지만 고칠 문장이 없던 문서 (지시 31 §7이 이름을 든 것)

| 문서 | 본 것 | 한 일 |
|---|---|---|
| CLAUDE.md | 수동 전환을 말하는 문장이 없다("운영 방식"과 "개발 주체의 전환"은 AGENTS.md를 따른다고 적는다) | "운영 방식"의 끝에 AGENTS.md "Phase 전환"과 ADR-038을 가리키는 항목 하나를 더했다: Claude Code가 gate 보고서를 쓰는 쪽이므로 "내가 쓴 보고서로 판정하지 않는다"를 그 자리에 적었다 |
| GEMINI.md | 수동 전환을 말하는 문장이 없다. 4행이 "운영 방식 … 은 AGENTS.md의 "운영 방식" … 을 따른다"이고 새 "Phase 전환" 항목은 그 "운영 방식" 안에 있다 | 고치지 않았다. 가리키는 줄을 더하려면 4행에 붙여야 하는데 그 줄은 열려 있는 PR #48이 고치고 있다(scratch에서 `git merge-file`로 확인: 끝에 한 줄을 더하면 충돌한다). 두 PR 가운데 뒤에 들어가는 쪽이 4행의 괄호에 "Phase 전환"과 ADR-038을 더하면 된다 |
| 헌법, 정책 registry, `docs/TRACEABILITY.csv`, `evals/CASES.json` | 위 "라"의 POL-029 행 | 고치지 않았다 |
| SDLC 명세 | "운영 기준 (ADR-018 …): 위 조항을 어떻게 적용하는지는 AGENTS.md의 "운영 방식"에 있다"로 AGENTS.md를 가리킨다. Phase 전환의 승인을 말하지 않는다 | 고치지 않았다 |
| `prompts/roles/` | Phase 전환의 승인을 말하지 않는다 | 고치지 않았다 |
| ADR-027 | 첫 reviewer의 규칙이다. Phase 전환의 승인을 말하지 않는다 | 고치지 않았다 |
| backlog와 task 관리 정책 | backlog registry와 그 규칙(ADR-036, AGENTS.md "backlog")은 PR #48에 있고 main에 없다 | 만들지 않았다. ADR-038 결정 4·적용 세부 4와 조건 11이 그 규칙을 가리키고, BL-102의 갱신은 그 PR에서나 그 뒤에 한다(ADR-038 "앞선 지시와의 관계") |
| gate 검증 절차 | 따로 선 절차 문서는 없다: ADR-029 결정 7과 gate 보고서다 | ADR-029 결정 7에 보탬 주를 달았고(위 "나"), 판정·순서·미충족 때의 일은 ADR-038 "적용 세부"에 적었다 |
