# OPS-015 증거 — Reference E(Claude Code Agent Monitor)의 추가와 소유자 지시 34의 기록

모두 작성한 세션(Claude Code, 조정 agent가 띄운 작성 agent)이 돌리고 적은 것이다. **작성자의 기록이고 독립 리뷰가 아니다.** 독립 리뷰의 결과는 PR에 적는다. 이 작업은 문서다: 제품 code, test, migration, 계약, workflow, 검증 script, 정책의 글, gate 파일을 바꾸지 않았다. **이 변경의 어느 문장도 Reference E나 E에서 본 것이 AEOS에 구현되어 있거나 지원된다는 뜻이 아니다.** 독립 리뷰 1차의 판정과 그 뒤에 고친 것은 아래 "독립 리뷰 1차와 그 뒤의 수정"에 있다: 그 절보다 앞서 쓴 글 가운데 그 수정으로 달라진 곳은 고쳐 적었다. 그 수정(`857d687`)이 독립 리뷰 2차를 받았고 역시 통과가 아니다: "독립 리뷰 2차와 3차에 들어가는 까닭"에 있다. 2차 뒤에 고친 것은 그 절의 "2차 뒤에 고친 것"에 있다: 닫는 것은 그 reviewer다. 그 수정(`6a24eab`)이 독립 리뷰 3차를 받았고 판정이 갈렸다(Codex CLI는 FAIL, Claude reviewer는 PASS). 까닭과 바꾼 방법은 "독립 리뷰 3차 뒤: 네 번째 수정에 들어가는 까닭"에, 고친 것은 그 절의 "3차 뒤에 고친 것"에 있다. 그 수정(`720a888`)이 독립 리뷰 4차를 받았고 판정이 다시 갈렸다(Codex CLI는 FAIL, Claude reviewer는 PASS). 까닭과 바꾸는 방법은 "독립 리뷰 4차 뒤: 다섯 번째 수정에 들어가는 까닭"에, 고친 것은 그 절의 "4차 뒤에 고친 것"에 있다: 닫는 것은 그 reviewer다. 그 수정(`c035415`)이 독립 리뷰 5차를 받았고 판정이 갈렸다(Codex CLI는 FAIL, Claude reviewer는 PASS): 까닭과 바꾼 방법과 고친 것은 "독립 리뷰 5차 뒤: 여섯 번째 수정에 들어가는 까닭"에 있다. 그 수정(`07d32a6`)이 독립 리뷰 6차를 받았고 판정이 갈렸다(Codex CLI는 FAIL, Claude reviewer는 PASS). 두 reviewer 모두 분석을 또 한 번 통째로 고치는 회차를 요구하지 않았다: 든 자리의 수정과 기록의 반영은 "독립 리뷰 6차 뒤: 든 자리의 수정과 기록의 반영"에 있다. 그 수정과 기록의 반영(`743d07a`)이 독립 리뷰 7차를 받았고 두 reviewer가 PASS를 냈다. 그 뒤에 main `b02e29b`를 합치고 registry의 항목의 번호를 하나씩 옮겼으며 7차의 low와 관찰이 든 자리를 고쳤다: "독립 리뷰 7차 뒤: main의 병합, 번호를 옮긴 것, 든 자리의 수정"에 있다. 그 commit들과 이 branch가 실은 task P1-001E의 merge 기록은 독립 리뷰 8차가 `b1daf78`에서 읽었다(Codex CLI는 FAIL, Claude reviewer는 PASS. Codex CLI의 medium 하나는 그 merge 기록에 낸 것이다): "독립 리뷰 8차 뒤: 든 자리의 수정과 다시 낸 출력"에 있다. 8차 뒤의 commit은 reviewer가 읽은 것이 아니다.

**어느 글이 기준인가.** E가 무엇을 하는지의 기준은 Reference 분석 5.3–5.5의 번호가 붙은 항(동-n)이다. 이 README의 회차마다의 표("문장 재확인 표", "2차 뒤에 고친 것"부터 "7차 뒤에 고친 것"까지)와 `conclusions.tsv`의 앞의 아홉 칸은 그때 한 일의 기록이다: **기록의 문장이 항보다 짧거나 항과 다르면 항이 맞다.** 그 기록을 항에 어디까지 대어 보았는지는 "5차 뒤에 고친 것"의 "앞선 회차의 기록"에 있다.

## 지시와 승인의 근거

- **소유자 지시 35**(2026-12-24, "AEOS Architecture Enhancement v1.4"). 원문의 기록은 [`context/audits/2026-12-24_OWNER_INSTRUCTION_35.md`](../../audits/2026-12-24_OWNER_INSTRUCTION_35.md)이고 이 branch가 더했다. Claude Code Agent Monitor를 다섯째 공식 Reference(E)로 더한다: "다음 프로젝트를 다섯 번째 Reference로 추가하는 것을 승인한다."
- 읽은 승인(지시 35 §7): "이번 지시 범위의 Reference E 추가, 기술 분석, 기존 설계 구체화, 관련 문서 및 Task 반영, Commit, Push, PR 생성과 기존 검증 조건 충족 후 Merge를 명시적으로 승인한다." 남는 것: "기존 Q1~Q30 변경, 새로운 외부 의존성 도입, 보안 경계 변경, 신규 과금 및 Breaking Change는 기존 별도 승인 정책을 유지한다." 이 변경에는 그 다섯에 드는 것이 없다고 작성자는 본다(문서뿐이고, 결정 1–8과 "별도 승인으로 남는 것"의 글을 고치지 않았다): 판단은 reviewer와 조정 agent가 한다.
- **소유자 지시 34**(2026-12-24, 개발 진행과 요구사항 반영의 점검). 원문의 기록은 [`context/audits/2026-12-24_OWNER_INSTRUCTION_34.md`](../../audits/2026-12-24_OWNER_INSTRUCTION_34.md)이고 이 branch가 더했다. 점검과 보고의 요청이다: "이번 요청은 기존 개발 목표나 우선순위를 변경하는 지시가 아니다." 정책을 바꾸는 글이 없어서 원문만 기록했다. 그 지시가 요청한 점검과 보고는 이 task의 일이 아니다.
- 지시 35 §7 "기존 PR #52 및 이후 변경사항의 실제 main 반영 여부를 확인한 후 기존 정책과 문서를 재사용한다.": 이 branch의 base는 origin/main `b0eca3d`이고 그 commit이 PR #52(OPS-013)의 squash merge다. 이 변경이 고친 문서(ADR-039, Reference 분석, 차이 분석, task catalog의 "Reference 기반 구현" 문단)는 그 commit에 있는 것이다. 그 뒤에 main이 움직였는지는 작성자가 보지 않았다: 조정 agent가 올릴 때 본다.
- 지시 35 §8 "이번 작업을 독립적인 대규모 분석 프로젝트로 확대하지 않는다.": 분석은 조사 agent가 한 번 한 것을 옮겼다. 1차 독립 리뷰 뒤에 판정이 기대는 문장의 source와 리뷰가 든 파일만 다시 읽어 고쳤다: E 전체를 다시 분석하지 않았다. 새 ADR, 새 task, 새 요구사항 id를 만들지 않았다.

## commit

| commit | 내용 |
|---|---|
| `01e5329` | 소유자 지시 34·35의 원문 기록 |
| `7bc856a` | Reference 분석에 5절(Reference E)과 그 문서의 수 |
| `90a1668` | ADR-039에 "Reference E의 추가"와 날짜가 있는 주 셋 |
| `5cd6593` | 차이 분석에 6절 |
| `15930be` | task catalog의 "Reference 기반 구현" 문단에 Reference의 이름 하나, 그 아래에 "Reference E" 문단 |
| `66e1383` | ADR-039 "Reference E의 추가" 3의 읽기 (다)와 "바꾼 문서"의 한 구절(`90a1668`이 더한 줄 둘을 고쳤다) |
| `04806ee` | 이 README, [`checks.py`](checks.py), [`checks_output.txt`](checks_output.txt). **독립 리뷰 1차가 본 commit이다** |
| `7ffbef0` | 1차 리뷰 뒤: Reference 분석 5절을 다시 읽은 source에 맞게 고침(머리, "읽는 법", 5.2–5.9, "8–9항의 수"의 문단, "옮기면서 바꾼 것") |
| `c0f4447` | 1차 리뷰 뒤: 차이 분석 6절 |
| `515c97b` | 1차 리뷰 뒤: ADR-039 "Reference E의 추가"와 주, task catalog의 "Reference E" 문단 |
| `857d687` | 1차 리뷰 뒤: [`review_findings.json`](review_findings.json), 이 README, `checks.py`, `checks_output.txt`. **독립 리뷰 2차가 본 commit이다** |
| `7ad94eb` | 2차 리뷰 뒤: 이 README에 되풀이된 원인과 바꾸는 방법(ADR-035 결정 7). 수정의 commit보다 앞선다 |
| `51a9a91` | 2차 리뷰 뒤: Reference 분석 5절(5.2의 범위, 5.3–5.9, "8–9항의 수"의 문단, "옮기면서 바꾼 것") |
| `eb4b161` | 2차 리뷰 뒤: 차이 분석 6절 |
| `4f1a10d` | 2차 리뷰 뒤: ADR-039 "Reference E의 추가"와 주, task catalog의 "Reference E" 문단 |
| `959e32d` | 2차 리뷰 뒤: Reference 분석 "읽는 법"의 한 문장(훑기에서 고쳤다) |
| `6a24eab` | 2차 리뷰 뒤: 이 README, `review_findings.json`, 훑기의 script와 결과([`sweep.py`](sweep.py), [`sweep_results.tsv`](sweep_results.tsv), 목록 둘, 출력), 인용의 대조([`cite_ranges.py`](cite_ranges.py)와 출력), `checks.py`, `checks_output.txt`. **독립 리뷰 3차가 본 commit이다** |
| `1fb1f19` | 3차 리뷰 뒤: 이 README에 네 번째 수정에 들어가는 까닭과 바꾸는 방법(ADR-035 결정 7). 수정의 commit보다 앞선다 |
| `f5c2ad6` | 3차 리뷰 뒤: Reference 분석 5절(머리, 5.2의 범위, 5.3–5.5를 다시 적었다, 5.7–5.9의 해당 줄, "8–9항의 수"의 문단의 한 문장, "옮기면서 바꾼 것") |
| `f5b6ed9` | 3차 리뷰 뒤: 차이 분석 6절과 ADR-039 "Reference E의 추가" |
| `720a888` | 3차 리뷰 뒤: 이 README, `review_findings.json`, 표 셋([`load_bearing.tsv`](load_bearing.tsv), [`branches.tsv`](branches.tsv), [`flows.tsv`](flows.tsv)), 훑기의 script와 결과와 목록 셋과 출력, 인용의 대조의 script와 출력, `checks.py`, `checks_output.txt`. **독립 리뷰 4차가 본 commit이다** |
| `d68a84b` | 4차 리뷰 뒤: 이 README에 다섯 번째 수정에 들어가는 까닭과 바꾸는 방법(ADR-035 결정 7). 수정의 commit보다 앞선다 |
| `4659cf2` | 4차 리뷰 뒤: Reference 분석 5절("읽는 법"의 (b)의 뜻, 5.2의 범위, 5.4와 5.5의 해당 문단, 5.7, 5.8의 줄 여덟과 그 위의 글, "8–9항의 수"의 문단의 한 문장, "옮기면서 바꾼 것") |
| `92cf431` | 4차 리뷰 뒤: 차이 분석 6절과 ADR-039 "Reference E의 추가"(1, 3의 (다), 한계 16) |
| `d36678f` | 4차 리뷰 뒤: 결론의 표를 채우다가 되살린 한정(Reference 분석 5.4 (라)의 알림 줄, 5.8의 참-5와 참-15, 5.9의 P3-003 줄, 차이 분석 6절의 Lifecycle 줄) |
| `c035415` | 4차 리뷰 뒤: 이 README, `review_findings.json`, 결론의 표([`conclusions.tsv`](conclusions.tsv)), 갈래의 표의 세 줄과 기대는 줄의 목록의 두 줄, 훑기의 결과와 목록 넷과 출력, 인용의 대조의 script와 출력, `checks.py`, `checks_output.txt`. **독립 리뷰 5차가 본 commit이다** |
| `74fa8c4` | 5차 리뷰 뒤: 이 README에 여섯 번째 수정에 들어가는 까닭과 바꾸는 방법(ADR-035 결정 7). 수정의 commit보다 앞선다 |
| `5996197` | 5차 리뷰 뒤: Reference 분석 5절(5.4와 5.5의 항의 번호와 좁힌 글, 5.6의 이름에 붙인 항과 참-4의 이름, 5.8의 줄 열과 그 위의 글, 5.9의 줄 넷, "옮기면서 바꾼 것") |
| `7e6ff45` | 5차 리뷰 뒤: 차이 분석 6절과 ADR-039 "Reference E의 추가"(E의 기전을 다시 적던 글을 항의 번호를 가리키는 글로) |
| `07d32a6` | 5차 리뷰 뒤: 이 README, `review_findings.json`, 항의 표([`e_statements.tsv`](e_statements.tsv))와 (b)의 쓰임의 표([`b_uses.tsv`](b_uses.tsv)), 결론의 표의 두 칸, 훑기의 script와 결과와 목록 다섯과 출력, 인용의 대조의 출력, `checks.py`, `checks_output.txt`. **독립 리뷰 6차가 본 commit이다** |
| `dc0b2ba` | 6차 리뷰 뒤: `review_findings.json`에 6차, 두 reviewer가 든 자리의 수정(Reference 분석 5절, 차이 분석 6절의 두 줄, ADR-039 "Reference E의 추가"의 두 줄, task catalog의 "Reference E" 문단의 세 문장), 이 README, 항의 표의 세 줄과 (b)의 쓰임의 표의 네 줄과 결론의 표의 머리 줄, 훑기의 결과와 목록과 출력, 인용의 대조의 출력, `checks.py`, `checks_output.txt` |
| `cd4df0d` | main `e0dfb15`(PR #53, OPS-014)를 들인 merge commit이다(`git merge --no-edit origin/main`). 충돌은 없었다: 그 main이 `b0eca3d`에서 바꾼 것은 `context/` 아래의 파일 서른일곱이고 이 branch는 그때까지 그 파일들을 고치지 않았다 |
| `743d07a` | 6차 리뷰 뒤의 기록의 반영: registry의 항목 셋(그 commit에서의 번호는 BL-271, BL-272, BL-273이다)과 `incremental_checks`의 한 줄, `context/ACTIVE_TASKS.yaml`의 OPS-015, `context/HANDOFF.md`, `context/PROJECT_STATUS.md`, 감사 보고의 절과 수, ADR-039 "Reference E의 추가" 5와 차이 분석 6절의 화면 줄(그 번호를 가리킨다), `checks.py`(금지 경로 목록과 14), 장부의 처분 넷, 이 README, 훑기의 결과와 목록과 다시 만든 출력. **독립 리뷰 7차가 본 commit이다** |
| `3a83c29` | main `b02e29b`(PR #55, task P1-001E)를 들인 merge commit이다(`git merge --no-edit origin/main`). `context/` 아래의 파일 넷에서 충돌이 났다: 푼 방법은 "main의 병합과 충돌 (7차 뒤)"에 있다. 그 main이 BL-271을 써서 이 task의 항목의 번호를 그 파일들에서 옮겼다 |
| `8a73436` | 7차 리뷰 뒤: `review_findings.json`에 7차, 충돌이 난 파일 밖의 자리의 번호(task 기록, ADR-039 "Reference E의 추가" 5, 차이 분석 6절의 화면 줄, 이 README, 장부, `checks.py`), 7차의 low 셋과 관찰 둘이 든 자리의 수정(registry의 항목 셋의 `source_adr`과 둘의 `description`, 감사 보고의 절, Reference 분석 5.4 (자)의 한 구절, task 기록의 `approval`, `checks.py`의 14절), task 기록과 HANDOFF와 PROJECT_STATUS의 7차의 기록, 훑기의 결과와 목록(`743d07a`의 것을 더했다)과 다시 만든 출력, registry의 검사 둘의 출력 |
| `5248481` | task P1-001E의 merge 기록이다. 다른 기록 agent의 commit이고 이 task의 것이 아니다: 그 task를 DONE으로, BL-056을 READY에서 PARTIALLY_IMPLEMENTED로 적었다. 이 task의 파일은 고치지 않았다 |
| `b1daf78` | `5248481`의 tree에 맞춰 다시 낸 출력(`checks_output.txt`, `registry_rules_check.txt`, 훑기의 결과와 목록과 출력), 감사 보고의 "task OPS-015의 반영"의 표의 머리와 세 군데의 글, 이 README의 "task P1-001E의 merge 기록 뒤". **독립 리뷰 8차가 본 commit이다** |
| `b5cc64e` | task P1-001E의 merge 기록의 독립 리뷰 뒤의 수정이다. 다른 기록 agent의 commit이고 이 task의 것이 아니다: 새 task P1-001H가 BL-056의 남은 몫을 맡는다. 이 task의 파일은 고치지 않았다 |
| 그 뒤의 commit(이 줄을 담았다) | 8차 리뷰 뒤: `review_findings.json`에 8차, R8-L1이 든 두 자리(이 README), task 기록과 HANDOFF와 PROJECT_STATUS에서 오늘 거짓이 된 문장, `b5cc64e`의 tree에 맞춰 다시 낸 출력(`checks_output.txt`, `registry_rules_check.txt`, 훑기의 결과와 목록과 출력), 이 README의 "독립 리뷰 8차 뒤" |

## 독립 리뷰 1차와 그 뒤의 수정

- **본 commit과 판정.** `04806ee`. Codex CLI: **FAIL**(medium 12, low 3). 새 문맥의 Claude reviewer: **FAIL**(medium 1, low 10, 관찰 5). 지적과 처리의 장부는 [`review_findings.json`](review_findings.json)이다: 심각도와 id는 reviewer가 낸 그대로이고, 두 reviewer는 번호를 따로 매긴다(둘 다 M1과 L1이 있다). **"고쳤다"는 작성자의 기록이다. 닫는 것은 그 reviewer다.**
- **까닭.** 지적의 대부분은 E에 대한 서술이 source가 받치지 않는다는 것이었다. 까닭은 하나다: 조사 기록은 여러 파일을 일부만 읽은 것인데, 옮긴 문장이 읽은 줄이 허락하는 것보다 단정적이거나 넓었다. reviewer는 표본을 본 것이므로 지적된 문장만 고쳐서는 닫히지 않는다.
- **한 일.** (ㄱ) Reference 분석 5.8의 판정, 차이 분석 6절의 줄, ADR-039 "Reference E의 추가"의 줄과 문장이 기대는 5절의 서술마다 E의 source를 다시 열었다. 인용한 줄을 함수나 주석 블록 단위로 읽었고, 주석과 code가 다를 수 있는 곳은 code를 읽었다. 문장과 인용 범위를 읽은 것에 맞췄고, 충분히 읽지 못한 곳은 주장을 낮추거나 읽은 범위를 적었다. (ㄴ) 리뷰가 든 파일을 한정해서 더 읽었다(아래 "더 읽은 것"). (ㄷ) 고친 서술에 기대는 것을 다시 냈다: 판정의 줄, 수, 차이 분석 6절, ADR-039의 그 절, task의 표. **읽기만 했다. E의 어느 것도 실행하지 않았고 E의 test를 돌리지 않았다.** clone은 조사 때와 같은 commit이고 작업 tree에 바뀐 것이 없다(아래 "돌린 검사").

### 문장 재확인 표

Reference 분석 5.3–5.5의 서술 가운데 판정이나 다른 문서의 줄이 기대는 것이다. "04806ee의 줄"은 1차 리뷰가 본 commit에서의 그 문서의 줄 번호다(지금의 줄 번호가 아니다). "다시 읽은 줄"은 그 commit의 E의 줄이다. 결과는 넷 가운데 하나다: 그대로다(서술이 읽은 것과 맞는다. 표현을 정확히 한 것은 옆에 적었다), 고쳤다(서술이나 인용이 틀렸다), 주장을 낮췄다(읽은 것이 그 서술을 다 받치지 않아 범위나 출처를 적었다), 다시 읽지 않았다(읽은 깊이의 표시를 그대로 두었다).

**문장 78개: 그대로다 36, 고쳤다 36, 주장을 낮췄다 4, 다시 읽지 않았다 2.**

이 표는 1차 뒤의 기록이다. 2차 리뷰가 이 표의 줄 여럿을 지적했다: 그 줄의 "결과" 칸 끝에 **2차 뒤:**로 시작하는 말을 더했다(열일곱 줄). 앞의 말은 1차 뒤에 적은 그대로 두었고 위의 수는 그 말로 센 것이다.

3차 리뷰 뒤에 Reference 분석 5.3–5.5를 다시 적었다. 이 표의 "서술"과 "결과"는 1차와 2차 뒤의 글에 대한 기록이어서 지금의 글과 줄마다 맞지 않는다: 지금의 글의 문장마다의 기록은 아래 "3차 뒤에 고친 것"이 드는 표 셋이다. 이 표에는 3차의 수정으로 "결과" 칸의 말이 지금의 글과 달라진 줄의 끝에 **3차 뒤:** 로 시작하는 말을 더했다(서른한 줄). 앞의 말과 위의 수는 그대로다. 표시를 붙이지 않은 줄이 지금의 글과 맞다는 뜻이 아니다: 그 줄들을 이 표의 꼴로 다시 확인하지 않았다.

| 문장 | 04806ee의 줄 | 서술 | 다시 읽은 줄 | 결과 |
|---|---|---|---|---|
| S-01 | 782 | 설치 도구가 "자기 항목만 찾아 바꾼다" | `scripts/install-hooks.js` 1–232 | 고쳤다: 자기 항목은 명령 문자열에 handler 파일의 이름이 든 항목이다(소유의 표시가 아니다). 종류마다 그 첫째를 통째로 바꾼다 |
| S-02 | 783 | 전달은 응답을 기다리지 않는다 | `scripts/hook-transport.js` 전체, `scripts/hook-handler.js` 전체 | 그대로다: 요청의 본문을 내보내면 끝난다. 원격 목적지를 정하는 함수를 표에 더했다 |
| S-03 | 784–786 | `processEvent`가 한 transaction이고 guard와 종류 값의 분류가 그 자리에 있다 | `server/routes/hooks.js` 84–275, 536 | 그대로다 |
| S-04 | 787 | hook이 오지 않는 경우를 보정하는 함수들 | `server/routes/hooks.js` 241–263, 1686–2139 | 그대로다: 비동기 판을 표에 더했다 |
| S-05 | 788 | process 목록과 작업 directory 조회로 살아 있는 CLI를 모은다 | `server/lib/session-liveness.js` 전체 | 그대로다: 비동기 판을 표에 더했다 |
| S-06 | 789 | `token-usage.js`의 식별자와 줄 | `server/lib/token-usage.js` 전체 | 고쳤다: 줄 번호를 선언의 줄로 맞췄다. **2차 뒤:** `bucketKey`의 선언은 40째 줄이다. 39는 그 주석의 줄이었다(Claude reviewer의 N1) |
| S-07 | 790 | `replaceTokenUsage`가 줄어든 만큼을 baseline에 남긴다 | `server/db.js` 2095–2175 | 고쳤다: "지금 값 + baseline"이 그때까지의 최댓값 아래로 내려가지 않게 한다(high-water mark) |
| S-08 | 791 | `findDeepestWorkingAgent`가 가장 깊은 working subagent를 고른다 | `server/db.js` 1950–2035 | 그대로다: "가장 깊고 가장 늦게 시작한"으로 정확히 적었다 |
| S-09 | 792 | 알림 규칙을 event마다, 60초마다 평가한다 | `server/lib/alerts.js` 전체 | 그대로다 |
| S-10 | 793 | `broadcast`의 자리 | `server/websocket.js` 전체 | 고쳤다: 줄 번호(61). **2차 뒤:** 선언은 62째 줄이다. 61은 빈 줄이었다(Claude reviewer의 N1) |
| S-11 | 794 | 분석 화면의 집계 함수들 | `server/routes/workflows.js` 95–130, 360–472, 544–600, 675–727, 771–863 | 그대로다: 함수의 범위를 305–831로 적었다. **2차 뒤:** 범위 하나로 적지 않고 읽은 함수 여덟의 선언 줄로 적었다. 읽지 않은 함수의 이름 하나를 뺐다 |
| S-12 | 796 | table 넷의 정의 | `server/db.js` 158–250, 1228–1266 | 고쳤다: 줄 범위(163–242). `events`에 순번·멱등 key·장비 id의 column이 없다는 것을 더했다. **2차 뒤:** `events`의 column에 대한 문장을 그 table의 정의(`server/db.js` 196–207)에 한정했다 |
| S-13 | 804 | hook 여덟, handler가 없으면 무동작, 자기 항목만 바꾼다, container 안에서는 거절 | `scripts/install-hooks.js` 1–232 | 고쳤다: 항목을 알아보는 방식과 통째로 바꾸는 것, 읽지 못하면 쓰지 않는 것, 덮어쓰기, container 거절을 뒤집는 환경 변수를 적었다. handler가 없으면 무동작이라는 것은 그대로다. **3차 뒤:** 설치 함수의 갈래를 세어 적었다(갈래의 표 B02). 자동 설치를 끄는 환경 변수는 값이 정해 둔 넷 가운데 하나일 때 켜진 것이다(B51). 설정 파일을 쓰는 방식과 같은 이름이 든 둘째 항목의 처리는 "더 분석하지 않았다"로 줄였다 |
| S-14 | 805 | 보내고 잊는다. loopback의 dashboard로 보낸다. 재시도·보관·순번이 없다 | `scripts/hook-handler.js` 전체, `scripts/hook-transport.js` 전체 | 고쳤다: 목적지는 기본이 같은 기계이고 환경 변수로 원격을 줄 수 있다(HTTPS와 hook token). 재시도·보관·순번이 없다는 것은 "그 두 파일에"로 범위를 적었다. **2차 뒤:** 원격 주소로 가는 hook은 같은 경로로 가고, 그 payload는 받는 쪽 dashboard의 DB에 저장된다는 것을 적었다(Codex CLI의 M4). **3차 뒤:** 안전장치의 시간 값을 뺐다(기대는 줄이 없다). 원격 주소의 갈래가 주소 뒤에 경로를 붙인다는 것을 더했다 |
| S-15 | 806 | payload를 통째로 저장한다. prompt 앞 500자와 최근 prompt 둘 | `server/routes/hooks.js` 528–539, 710–720, 1414–1420; `server/db.js` 173–176; `server/lib/transcript-cache.js` 74–75 | 그대로다: 쓰는 줄을 인용에 더했다 |
| S-16 | 807 | Claude hook에는 중복 제거가 없다. transcript에서 온 것은 자연 key로 거른다 | `server/routes/hooks.js` 567–577, 1086–1092, 1146–1153, 1290–1305, 1411–1422 | 고쳤다: API 오류의 key는 요약 문장뿐이다: 주석은 시각도 든다고 적는다(주석과 code가 다르다). **3차 뒤:** transcript에서 온 기록의 중복 제거는 "더 분석하지 않았다"로 줄였고, 주석과 code의 차이를 적은 문장은 뺐다(기대는 줄이 없다) |
| S-17 | 808 | "DB를 다 쓴 뒤 한 번만 내보낸다"가 규칙이다 | `server/routes/hooks.js` 536–1440(갈래 전부) | 고쳤다: 그 규칙은 갈래 셋의 주석이 적은 것이다. 다른 갈래는 처리 도중에 내보내고, 내보내기는 모두 transaction 안이다. **2차 뒤:** "내보내기는 모두 transaction 안이다"는 틀린 말이었다. commit 전에 내보내는 것은 `processEvent` 안의 내보내기다. 그 밖에서 내보내는 길 일곱을 따로 적었고 순서가 다르다(Codex CLI의 M5). **3차 뒤:** 쓰기와 내보내기의 순서(`processEvent` 밖의 길 일곱을 넣어)는 어느 판정의 줄도 기대지 않아 "더 분석하지 않았다"로 줄였다 |
| S-18 | 809 | E가 등록하지 않는 hook 넷 | `scripts/install-hooks.js` 88–96 | 그대로다 |
| S-19 | 815 | `UserPromptSubmit`이 기다림을 지운다 | `server/routes/hooks.js` 991–1006; `scripts/install-hooks.js` 89–94 | 그대로다: 까닭은 E의 주석의 것으로 적었다 |
| S-20 | 816 | tool event가 기다림을 지운다. subagent가 actor이고 이유가 `notification`이면 지우지 않는다 | `server/routes/hooks.js` 190–233, 666–681, 752–767 | 그대로다 |
| S-21 | 817 | `Agent`의 `PreToolUse`가 subagent의 행을 만들고 부모를 추론한다 | `server/routes/hooks.js` 684–724; `server/db.js` 2006–2026 | 그대로다: 조건을 code대로 풀어 적었다 |
| S-22 | 818 | `Stop`의 규칙과 `stop_reason` | `server/routes/hooks.js` 790–837 | 그대로다 |
| S-23 | 819 | `SubagentStop`에서 맞는 것이 없으면 가장 오래된 working subagent를 고른다 | `server/routes/hooks.js` 839–895; `server/db.js` 1962–1965 | 고쳤다: 목록은 마지막 활동이 늦은 순서여서 고르는 것은 가장 최근에 활동한 것이다. 주석은 "가장 오래된 것"이라고 적는다: 둘 다 적었다. **3차 뒤:** 주석과 code의 차이를 적은 문장은 뺐다(기대는 줄이 없다). 고르는 순서 넷과 목록의 순서는 남겼다 |
| S-24 | 820 | `SessionStart`: `compact`면 상태를 바꾸지 않는다. 180분 조용한 session을 abandoned로 둔다 | `server/routes/hooks.js` 94–97, 897–957 | 그대로다: "실행 중에 올 수 있다"는 E의 주석의 것으로 적었다. **3차 뒤:** abandoned로 두는 대상을 "질의가 돌려준 session"으로 적었다. 고르는 질의는 읽지 않았다고 적었고 시간의 값은 E의 주석의 것으로 두었다. **5차 뒤:** `compact`의 예외를 그 갈래가 하는 둘(main을 working으로 올리는 것과 기다림을 두는 것)에 대한 것으로 좁혔다: `SessionStart`는 `source`를 가리지 않고 그 앞의 공통 처리를 지난다(Reference 분석의 동-12, 동-15. Codex CLI의 R5-M2) |
| S-25 | 821 | `SessionEnd`의 규칙 | `server/routes/hooks.js` 959–989 | 그대로다 |
| S-26 | 822 | `Notification`: 종류 값과 문장의 정규식 | `server/routes/hooks.js` 103–141, 1008–1039 | 그대로다: "막는 종류"는 E가 그렇게 적어 둔 값이라고 적었다 |
| S-27 | 823 | 끝난 session에 늦게 온 event가 되살린다(조건부) | `server/routes/hooks.js` 623–650 | 고쳤다: 조건을 code대로 적고 줄 범위를 고쳤다 |
| S-28 | 825 | 입력 대기와 승인 대기는 이유로 갈리고 허락 요청과 질문은 한 이유다 | `server/routes/hooks.js` 117–125, 1029–1035 | 그대로다: 묶인 값이 다섯임을 적었다. **2차 뒤:** 다섯 가운데 `quota_auto_resume_stale`의 뜻은 E의 주석과 공식 문서의 요약이 다르게 적는다(S-50) |
| S-29 | 826 | model 대기와 tool 대기의 상태가 따로 없다 | `server/routes/hooks.js` 741–748, 781–786 | 그대로다 |
| S-30 | 827 | 상태의 복원은 "다음 event가 오면 되살린다"뿐이다 | `server/index.js` 500–548, 649–661, 1232–1250; `server/lib/dashboard-runs.js` 110–144; `server/lib/codex-ingest.js` 1657–1755 | 고쳤다: dashboard가 다시 뜰 때 맞춰 보는 것이 셋 있다. checkpoint의 인계는 읽은 범위에 없다. **3차 뒤:** 그 셋을 "dashboard가 뜰 때의 둘과 Codex 수집의 sweep마다의 하나"로 적었고, 뜰 때 하는 일을 다 센 것이 아니라고 적었다. `resume`의 처리는 "더 분석하지 않았다"로 줄였다 |
| S-31 | 832 | agent의 관측에 있는 것(마지막 활동을 `updated_at`으로 적었다) | `server/db.js` 1725–1745, 1973–1975; `server/routes/agents.js` 10–70; `server/lib/alerts.js` 194–199, 284–298 | 고쳤다: 마지막 활동(가장 늦은 event)과 관리용 시각(`updated_at`)은 다른 값이다. **3차 뒤:** `updated_at`을 "관리용 시각"이라고 부른 설명은 뺐다. 두 값이 다르다는 것과 알림 규칙이 `updated_at`을 쓴다는 것은 남겼다 |
| S-32 | 833 | awaiting-subagent guard와 그 회귀 test 넷 | `server/routes/hooks.js` 190–233; `server/__tests__/awaiting-subagent-guard.test.js` 전체(단언 포함) | 그대로다: test의 payload가 지어 만든 것임을 더했다 |
| S-33 | 834 | 귀속이 추론이다. E는 agent의 id가 없다고 본다 | `server/routes/hooks.js` 695–701, 726–740, 839–895 | 고쳤다: E의 주석 하나는 `SubagentStop`의 payload에 `agent_id`가 있다고 적고 code는 쓰지 않는다는 것을 더했다 |
| S-34 | 835 | subagent의 tool 기록은 JSONL에서 온다 | `server/routes/hooks.js` 1568–1624; `server/__tests__/subagent-attribution.test.js` 1–14 | 그대로다: 전제는 E의 주석과 test 머리말의 것으로 적었다 |
| S-35 | 836 | 동시 실행은 평균 구간이고 잰 값이 아니다 | `server/routes/workflows.js` 675–727 | 그대로다 |
| S-36 | 837 | subagent의 model을 session의 model로 대신한다 | `server/routes/workflows.js` 544–600 | 그대로다: 집계에서 그렇다고 범위를 적었다. **3차 뒤:** "더 분석하지 않았다"로 줄였다(기대는 줄이 없다) |
| S-37 | 838 | `Stop`이 와도 subagent를 끝내지 않는다 | `server/routes/hooks.js` 790–837 | 고쳤다: 인용한 줄(798–801) |
| S-38 | 844 | watchdog이 15초마다 transcript를 다시 읽어 오류를 찾는다 | `server/routes/hooks.js` 1653–1758; `server/lib/transcript-cache.js` 510–615 | 그대로다 |
| S-39 | 845 | 오류는 끝에 남아 있을 때만 error다 | `server/routes/hooks.js` 1686–1702, 1174–1224, 1777–1792 | 그대로다: 조건을 code대로 적었다(시각의 비교). **3차 뒤:** "그대로다"는 틀렸다. 그 함수에는 갈래가 더 있다: 시각이 있는 오류가 있고 마지막 turn의 시각이 없으면 참이다. 돌려주는 값의 갈래와 부르는 자리 다섯의 조건으로 다시 적었다(Codex CLI의 R3-M3. 갈래의 표 B26, 흐름과 단언의 표 F08) |
| S-40 | 846 | 같은 오류의 반복을 서로 다른 요약 문장으로 "센다" | `server/routes/hooks.js` 1146–1153, 1849–1909 | 고쳤다: 세는 것이 아니다: 기록을 하나만 남긴다. **3차 뒤:** 규칙은 남겼고 주석이 적은 까닭은 뺐다 |
| S-41 | 847 | 취소를 transcript의 표지로 안다 | `server/lib/transcript-cache.js` 19–76; `server/routes/hooks.js` 1794–1817 | 그대로다 |
| S-42 | 848 | 2분 조용하면 기다림으로 옮긴다(도는 tool이 있으면 뺀다) | `server/routes/hooks.js` 1661–1672, 1819–1847 | 그대로다. **2차 뒤:** 2분은 기본값이고 환경 변수로 바꿀 수 있다(S-43의 60초도 그렇다. Claude reviewer의 관찰 D) |
| S-43 | 849 | `SessionEnd`의 유실: process가 없고 60초 조용하면 닫는다 | `server/routes/hooks.js` 1674–1684, 1912–2139; `server/index.js` 500–548 | 고쳤다: "조용함"은 transcript 파일의 수정 시각으로 잰다(주석은 둘 다라고 적는다). 뜬 직후의 두 번은 그 조건을 건너뛴다 |
| S-44 | 850 | 180분 조용한 session을 abandoned로 둔다 | `server/routes/hooks.js` 935–955 | 고쳤다: 인용한 줄. **3차 뒤:** S-24의 말과 같다 |
| S-45 | 851 | 알림 규칙의 종류 | `server/lib/alerts.js` 전체 | 고쳤다: 규칙은 넷이다(event의 횟수 창과 token의 수를 더 적었다) |
| S-46 | 853 | 생존과 진행의 근거는 따로이나 상태는 하나다 | `server/routes/hooks.js` 1713–1936 | 그대로다 |
| S-47 | 854 | 모르면 아무것도 하지 않는다 | `server/lib/session-liveness.js` 전체; `server/routes/hooks.js` 1987–2040 | 고쳤다: probe가 둘이고 엄격함이 다르다는 것을 더했다. test의 이름만 읽은 것은 그렇게 적었다. **3차 뒤:** "잘못 끝낸 session은 다음 hook이 되살린다"의 근거로 든 test의 이름을 빼고, 5.4 (나)의 조건에서 따라 나오는 말로 적었다(흐름과 단언의 표 F14). probe 둘의 차이는 읽지 못한 process를 다루는 방식의 차이로 적었다 |
| S-48 | 855 | 알림은 수집의 transaction 뒤에 돌고 실패해도 수집을 실패시키지 않는다 | `server/routes/hooks.js` 1536–1543 | 그대로다 |
| S-49 | 856 | 없는 것(재시도를 세는 것이 없다) | `server/index.js` 940–990, 1055–1095, 1130–1145; `server/__tests__/codex-ingest-retry-budget.test.js` 1–40 | 고쳤다: 셋을 갈랐다: 기록을 줄이는 것, 되풀이를 세는 것(없다), 수집기의 재시도 한도(있다). **2차 뒤:** 한도는 첫 시도를 넣은 다섯 번이고 환경 변수로 바꿀 수 있는 기본값이다. test의 앞부분이 쓰는 한도는 셋이고, 기본값 다섯의 단언은 72–77이다(Codex CLI의 R2-L1). **3차 뒤:** 한도의 횟수와 환경 변수, test의 단언을 적은 문장은 뺐다(기대는 줄이 없다). 남긴 것은 수집기가 실패를 세는 자리와 한도에 이른 파일을 건너뛰는 줄이다 |
| S-50 | 860 | `quota_auto_resume_*`는 Claude Code의 값이다 | `server/routes/hooks.js` 103–141 | 주장을 낮췄다: E의 code가 읽는 값의 이름이고 E의 주석이 hook 문서를 출처로 든다고 적었다. provider가 내는지는 확인되지 않았다. **2차 뒤:** 세 값을 "한도가 풀린 뒤"의 값으로 묶어 적었던 것을 고쳤다. `quota_auto_resume_stale`은 E의 code에서 막는 값이고 E의 주석은 한도가 아직 걸려 있다고 적는다. 공식 문서의 요약은 다르게 적는다. 둘 다 적었고 어느 쪽으로도 정하지 않았다(Codex CLI의 M10) |
| S-51 | 861 | 그 밖에 사용량 한도의 모델이 없다 | server와 scripts의 source 검색(다시 했다) | 그대로다: 검색의 범위를 적었다. **3차 뒤:** 사용량 한도에 걸려 기다리는 상태, 초기화 시각, 재개의 성공과 실패를 E가 따로 나타내는가는 "더 분석하지 않았다"로 줄였다 |
| S-52 | 862 | 한도와 장애를 가르는 규칙이 없다 | `server/routes/hooks.js` 1141–1196 | 그대로다 |
| S-53 | 866 | token 사용량은 "모두" transcript에서 온다. hook은 usage를 주지 않는다 | `server/routes/hooks.js` 1046–1057, 2436–2462 | 주장을 낮췄다: "모두"를 뺐다. hook이 주지 않는다는 것은 E의 주장으로 적었다 |
| S-54 | 867 | 중복 제거의 key와 창 | `server/lib/token-usage.js` 전체; `server/lib/transcript-cache.js` 390–410, 510–615; `server/__tests__/usage-dedup.test.js`(단언 122–136, 210–258, 292–349) | 고쳤다: 창의 크기(기본 1000, 실시간 쪽은 바꿀 수 있는 값). 전제는 E의 주석과 test 머리말의 것으로 적었다. **2차 뒤:** 창에 한도가 있다는 것을 쌓이는 오차의 한도처럼 적은 문장을 뺐다. 적은 것은 셋이다: E의 주석이 든 측정, test가 단언하는 경계의 한 경우, 창에서 밀려난 몫은 되돌리지 못한다는 한계(Codex CLI의 R2-M1) |
| S-55 | 868 | 줄어드는 총량의 처리와 약 11배의 사고, "한 값에 writer 하나" | `server/db.js` 2095–2175; `server/routes/hooks.js` 1355–1382, 1568–1624, 2436–2462; `server/lib/workflow-ingest.js` 722–727 | 고쳤다: 지금의 식은 high-water mark다. 약 11배는 예전 식의 사고다. writer는 지금도 여럿이다. **3차 뒤:** "E가 고친 것은 식이다"를 뺐다. 읽은 범위에서 본 것은 둘이라고 적었다: 식을 바꾼 것과, 한 자리에서 같은 bucket에 겹쳐 쓰지 않게 한 것. 쓰는 자리가 여럿이라는 것은 그대로다. **4차 뒤:** "한 자리에서 같은 bucket에 겹쳐 쓰지 않게 한 것"은 읽은 줄보다 센 말이었고 자리의 수도 틀렸다(Codex CLI의 R4-M1, Claude reviewer의 N6). scan의 본문(`scripts/import-history.js` 2876–2967)을 읽었다: 지금의 글은 넘기는 자리가 둘이라는 것, scan이 model로 거른다는 것과 그 한계를 적고, 겹쳐 쓰는 일이 없다고는 적지 않는다 |
| S-56 | 869 | 비용은 모두 계산한 값이다 | `server/routes/pricing.js` 194–204; `server/lib/token-usage.js` 전체 | 주장을 낮췄다: 가격을 곱하는 것은 조사가 적은 것으로 두고 작성 agent가 다시 본 범위를 적었다 |
| S-57 | 870 | 실시간 전달: 순번·재전송이 없다. 다시 붙으면 다시 읽는다 | `server/websocket.js` 전체; `client/src/hooks/useWebSocket.ts` 173–328; `client/src/pages/KanbanBoard.tsx` 330–490 | 고쳤다: 다시 붙는 것 자체는 그 화면을 다시 읽게 하지 않는다. 순번·재전송이 없다는 것은 그대로다. **3차 뒤:** 지금의 글은 "다시 붙는 것에 맞춰 다시 읽는 code를 그 범위에서 보지 못했다"로 적는다. Kanban 화면이 다시 읽는 계기에 board를 바꾸는 것과 자료의 범위가 바뀌는 것을 더했다. 다시 붙는 간격의 값은 "더 분석하지 않았다"로 줄였다 |
| S-58 | 871 | 분석 집계. tool의 실행 시간이 turn 길이에서 온다 | `server/routes/workflows.js` 95–130, 360–472, 771–863; `server/lib/transcript-cache.js` 510–540 | 고쳤다: tool 하나의 실행 시간을 재는 값은 읽은 범위에 없다. tool의 흐름은 전이 횟수다. **3차 뒤:** 남긴 것은 tool의 흐름이 전이 횟수라는 것과 동시 실행의 값이다. 나머지 집계가 무엇을 세는지는 "더 분석하지 않았다"로 줄였다 |
| S-59 | 872 | OpenTelemetry가 없다 | server와 scripts의 source 검색(다시 했다) | 그대로다 |
| S-60 | 874 | CLI를 띄우는 기능: 동시 실행의 한도 10, 기본 권한 mode | `server/lib/run-spawner.js` 1–36, 58–84, 108–140, 294–304, 400–420; `server/routes/run.js` 1–30, 100–106, 376–392 | 고쳤다: 기본 한도는 10,000이다(머리말은 10이라고 적는다). 허용 목록에 권한 확인을 끄는 값이 있다. **3차 뒤:** 동시 실행의 한도와 끝내기는 "더 분석하지 않았다"로 줄였다(머리말과 code의 차이를 적은 문장은 뺐다). 권한 mode는 E의 code가 쓰는 값의 이름으로 적었고, 그 값들의 CLI에서의 뜻은 확인하지 않았다고 적었다 |
| S-61 | 878 | 화면과 Workflows component의 목록 | 다시 읽지 않았다 | 다시 읽지 않았다: "이름과 import만 확인했다(조사)"는 표시를 두었다 |
| S-62 | 879 | Kanban의 waiting 열은 저장된 status가 아니다 | `client/src/pages/KanbanBoard.tsx` 262–292, 330–490 | 고쳤다: Sessions board만 그렇다. Agents board는 저장된 status도 쓴다. **3차 뒤:** Agents board의 waiting 열은 기다림 표시가 있어도 completed나 error인 agent를 담지 않는다는 조건을 더했다(갈래의 표 B50) |
| S-63 | 880 | 장비별·사용자별 filter: source와 provider뿐이다 | `client/src/pages/Sessions.tsx` 330–350, 430–440, 466–476, 655–680 | 고쳤다: 작업 directory(프로젝트) filter가 있다. **2차 뒤:** 기계의 구분은 source의 id를 하나씩 고르는 것이다(local과 remote의 둘로 적었던 것을 고쳤다). filter의 구현 파일을 읽었다(Codex CLI의 M9). **3차 뒤:** Sessions 화면의 filter는 "더 분석하지 않았다"로 줄였다(기대는 줄이 없다. Codex CLI의 M9에 한 일과 같다) |
| S-64 | 881 | 반응형: 이름에 responsive가 든 test 파일이 있다 | `server/__tests__/stats-responsive.test.js` 1–12, `events-responsive.test.js` 1–12; `client/src/pages/Sessions.tsx` 655–680; `client/src/pages/SessionDetail.tsx` 866–876 | 고쳤다: 그 test는 server의 응답성에 대한 것이다. 화면 폭에 따른 class를 두 곳에서 본 것만 적었다. **3차 뒤:** 화면 폭에 따른 표시는 "더 분석하지 않았다"로 줄였고, test 파일의 이름에 대한 문장은 뺐다 |
| S-65 | 883–900 | 공식 hook 문서와의 대조표 | 가운데 열은 위의 줄들. 오른쪽 열은 다시 받지 않았다 | 다시 읽지 않았다: [요약]의 표시를 두었다. subagent의 줄에 E의 주석을 더했다 |
| S-66 | 902 | Codex: hook은 깨우는 신호로만 쓴다 | `server/routes/hooks.js` 1444–1500; `server/lib/codex-ingest.js` 1–24, 1455–1836; `server/__tests__/codex-ingest.test.js` 815–842, 900–912, 965–975, 1000–1010 | 고쳤다: 길이 둘이다. hook만으로 하는 길은 (b)가 아니다. **2차 뒤:** "길이 둘"을 값이 오는 곳 넷으로 고쳤다: event의 내용, session의 파일을 찾는 것, 제목, 수명을 맞추는 것. (b)가 아닌 것은 payload에서 event를 만드는 부분이다. 제목은 Codex home의 색인 파일에서 온다(상태 DB라고 적은 것은 틀렸다). `Stop` 뒤의 규칙은 그것이 든 함수 안의 것이고 process 목록으로 끝내는 길이 따로 있다(Codex CLI의 M1). **3차 뒤:** "뒤에 rollout이 생기면 그 행들을 지우고 다시 만든다"와 "test가 이 처리를 단언한다"를 뺐다. 인용한 것이 지우는 helper의 정의와 다른 case였다(Codex CLI의 R3-M2). 부르는 자리와 그 회귀 test는 읽지 않았다고 적었다. 값이 오는 곳 넷은 그대로다. prompt의 갈래가 session의 이름도 둔다는 것을 더했다(Claude reviewer의 관찰 F) |
| S-67 | 908 | 수집의 길은 셋이다 | `server/routes/hooks.js` 2141–2170, 2265–2292; `server/lib/remote-sync.js` 1–28 | 고쳤다: 넷이다(원격에서 밀어 넣는 길을 더했다). **2차 뒤:** 읽은 범위에서 다섯으로 적었다: 원격 주소로 가는 hook의 POST를 따로 셌다(Codex CLI의 M4). **3차 뒤:** 수집의 길을 세는 문장은 두지 않는다. 자료가 들어오는 경우 넷으로 적는다(5.5 "권한과 범위"): 첫째는 다른 기계가 끼지 않는 경우다(Claude reviewer의 관찰 E) |
| S-68 | 909 | event는 붙이기 전용이다 | `server/routes/hooks.js` 1226–1320; `server/lib/codex-ingest.js` 1570–1584 | 고쳤다: 지우고 다시 만드는 자리가 둘 있다. **3차 뒤:** 그 문장은 뺐다(기대는 줄이 없다. Codex의 부분은 R3-M2의 것이다) |
| S-69 | 910 | 단일 thread다 | `server/db.js` 484–492; `server/lib/readonly-query.js` 1–32; `server/lib/cursor-store-compactor.js`(검색에 걸린 줄) | 고쳤다: worker thread가 있다. hook의 처리가 main thread의 동기 transaction이라는 것은 그대로다. **3차 뒤:** thread의 쓰임은 "더 분석하지 않았다"로 줄였다 |
| S-70 | 911 | 성능: 증분 읽기와 상한 | `server/lib/task-progress.js` 1–60; `server/lib/transcript-cache.js` 19–76 | 그대로다: 상한의 값과 자리를 적었다. **3차 뒤:** 증분 읽기, cache의 상한, 주기의 값은 "더 분석하지 않았다"로 줄였다 |
| S-71 | 912 | 복구가 없다 | `server/routes/hooks.js` 1713–2139 | 그대로다: 다시 뜰 때 맞춰 보는 것을 가리켰다 |
| S-72 | 913 | CI의 세 OS matrix는 test 한 벌뿐이다 | `.github/workflows/ci.yml` 94–108, 168–176, 288–296과 `runs-on`의 줄 목록 | 그대로다. **3차 뒤:** 세 OS의 matrix로 도는 job 하나를 본 것으로 적었다. 다른 job이 어느 OS에서 도는지는 "더 분석하지 않았다"로 줄였다 |
| S-73 | 914 | 공통 adapter의 계약과 capability의 표시가 없다. Codex는 rollout으로 모은다 | `server/lib/codex-ingest.js` 1–24, 1455–1836 | 주장을 낮췄다: "읽은 범위에서 보지 못했다"로 적었다. Codex는 hook과 rollout이다 |
| S-74 | 915 | 정합성의 장치("DB를 다 쓰고 한 번 내보낸다", baseline, writer) | S-17, S-55의 줄 | 고쳤다: 갈래별 규칙으로 적고, 주석과 code가 다른 자리 다섯을 적었다. **2차 뒤:** "쓴 뒤에 내보낸다"는 갈래별 규칙으로 적은 것은 그대로이고, 내보내는 순서는 S-17의 말대로 길마다 적었다. **3차 뒤:** 내보내는 순서는 S-17의 말대로 줄였다. 주석과 code가 다른 자리를 모아 적은 문장은 뺐다 |
| S-75 | 916 | Claude hook에는 중복 제거와 순번이 없다 | `server/routes/hooks.js` 567–577, 1411–1422 | 그대로다 |
| S-76 | 917 | test 파일 123개, 회귀 test가 많고 주석에 issue 번호가 있다 | `server/__tests__`의 파일 목록; `awaiting-subagent-guard.test.js` 전체; `server/routes/hooks.js` 1106–1110; `scripts/install-hooks.js` 184 | 고쳤다: `*.test.js` 122개와 helper directory 하나. 읽은 회귀 test는 둘이라고 적었다. issue 번호가 있는 자리를 고쳤다. **2차 뒤:** 읽은 회귀 test 둘은 꼴이 다르다. 임시 DB로 server를 띄워 hook을 POST하는 것은 guard의 test이고, 사용량 중복 제거의 test는 transcript 파일을 적고 cache를 직접 부른다(Codex CLI의 M9). **3차 뒤:** test 둘의 꼴은 "더 분석하지 않았다"로 줄였고, issue 번호에 대한 문장은 뺐다(기대는 줄이 없다. Codex CLI의 M9에 한 일과 같다) |
| S-77 | 918 | 인증·권한·tenant의 모델이 없다 | `server/lib/security.js` 1–60, 125–260; `server/index.js` 95–120; `server/websocket.js` 전체; `scripts/hook-transport.js` 전체; `server/lib/remote-sync.js` 1–28 | 고쳤다: network 노출을 막는 기본값과 선택인 공유 token 셋이 있다. 사용자·역할·tenant·장비별 신원·감사는 읽은 범위에 없다. **2차 뒤:** 다른 기계의 자료가 들어오는 경우를 넷으로 가르고 경우마다 저장되는 곳을 적었다(Codex CLI의 M4). **3차 뒤:** 전용 경로를 둘로 갈랐다: 묶음은 DB에 쓰고, transcript의 조각은 받는 기계의 파일에 덧붙이며, DB의 파생 자료는 그 뒤의 동기화가 맞춘다. "경우마다 저장되는 곳"을 DB 하나로 적은 것이 틀렸다(Codex CLI의 M4). **5차 뒤:** 그 동기화가 보는 것은 받은 파일이 아니라 그 session의 main transcript이고, main의 파일이 없으면 아무것도 하지 않는다(Reference 분석의 동-61의 (ㄷ). Codex CLI의 R5-M1). "장비별 신원"은 인증된 신원을 말한다(동-58) |
| S-78 | 919 | A–D와 다른 점 | 위의 줄들 | 그대로다: "hook이 주지 않는다고 E가 본 것"으로 적었다 |

주석과 code가 다른 자리는 다섯이고 둘 다 적었다(code를 실제 동작으로 따랐다): API 오류 기록의 key(S-16), `SubagentStop`에서 고르는 것(S-23), liveness의 "조용함"(S-43), 실시간 writer가 쓰는 범위(S-55), 동시 실행의 기본 한도(S-60).

5.8의 "AEOS의 근거와 다른 점" 열, 차이 분석 6절, ADR-039의 그 절에서 E에 대해 말하는 문장은 이 표의 문장을 다시 적은 것이다. 대응: 차이 분석 6절의 E의 표는 S-55·S-66·S-77, 사용량 줄은 S-54·S-55, Lifecycle 줄 둘은 S-27·S-30·S-40·S-49·S-50, 생존 줄은 S-47, Hook 줄은 S-13, 화면 줄은 S-57·S-58·S-62. ADR-039 "Reference E의 추가" 1은 S-77, 4의 표는 S-13·S-26·S-33·S-55·S-60·S-66·S-77이다.

### 더 읽은 것

Codex CLI의 M9와 다른 지적이 든 것이다. 줄 범위는 Reference 분석 5.2의 셋째 열에 있다. "3차 뒤"의 줄은 네 번째 수정에서 5.2에 더한 범위다(`6a24eab`의 5.2와 지금의 5.2를 script로 견준 차이다). 앞의 줄들이 든 범위 가운데 3차 뒤에 "더 분석하지 않았다"로 줄인 주제의 것은 5.2에 읽은 범위로 남아 있다: 읽었다는 기록이고, 그 주제를 이 문서가 분석했다는 뜻이 아니다.

| 무엇 | 읽은 것 | 적은 자리 |
|---|---|---|
| owner별 task 진행 | `server/lib/task-progress.js`의 머리와 935–1187(snapshot, 수, 확신의 표시), `server/routes/sessions.js`의 해당 줄. 59–934의 parse 함수들은 읽지 않았다 | Reference 분석 5.3, 5.4 (다) |
| workflow 수집 | `server/lib/workflow-ingest.js`의 journal·live 수집과 합치는 순서, 한도 | 5.3, 5.4 (다) |
| tool의 시간과 turn의 길이 | `server/routes/workflows.js`의 tool 흐름 집계, `server/lib/transcript-cache.js`의 turn 길이 기록 | 5.4 (바) |
| 프로젝트 filter와 반응형 | `client/src/pages/Sessions.tsx`, `SessionDetail.tsx`의 해당 줄. `*-responsive.test.js` 둘의 머리말 | 5.4 (아) |
| 회귀 test의 단언 | `awaiting-subagent-guard.test.js` 전체, `usage-dedup.test.js`의 단언 세 범위 | 5.4 (다), (바) |
| Codex의 hook 처리(1차 뒤에는 이 줄을 "hook만으로 하는 길"이라고 불렀다: 그 이름이 읽은 것보다 넓었다) | `server/lib/codex-ingest.js` 1455–1836과 그 test의 해당 줄. 2차 뒤: 같은 파일의 280–302·664–700·725–792, `server/lib/codex-home.js` 25–104, `server/routes/hooks.js`의 liveness reap | 5.4 (자) |
| 접근 통제와 원격 수집 | `server/lib/security.js`, `server/index.js`의 guard, `scripts/hook-transport.js`. `server/lib/remote-sync.js`는 머리말만 | 5.5 |
| 내보내기의 시점, event를 고쳐 쓰는 자리, worker thread | `server/routes/hooks.js` 520–1700 전문, `server/lib/readonly-query.js`의 머리 | 5.4 (가), 5.5 |
| 수집기의 재시도 한도 | `server/index.js`의 해당 줄과 그 test의 머리 | 5.3, 5.4 (라) |
| 다시 뜰 때 맞춰 보는 것 | `server/index.js`, `server/lib/dashboard-runs.js`, `server/lib/codex-ingest.js`의 해당 줄 | 5.4 (나) |
| 2차 뒤: 내보내는 자리 | `server/routes/hooks.js`의 `processEvent` 밖에서 내보내는 길 일곱과 알림의 평가(1487–1650, 1784–1906, 2098–2134, 2540–2556, 2668–2696) | 5.4 (가), 5.5 |
| 2차 뒤: 기계의 filter | `client/src/pages/Sessions.tsx` 330–356·404–440, `client/src/lib/api.ts` 838–856, `server/lib/source-filter.js` 1–50 | 5.4 (아) |
| 2차 뒤: task 진행의 상한과 표시, workflow의 label | `server/lib/task-progress.js` 26–30·1056–1113, `server/lib/workflow-ingest.js` 400–745 | 5.4 (다) |
| 2차 뒤: 사용량 중복 제거의 창과 수집기의 시도 한도 | `server/lib/token-usage.js` 전체, `server/__tests__/usage-dedup.test.js` 288–350, `server/__tests__/codex-ingest-retry-budget.test.js` 전체(78줄) | 5.4 (라), (바) |
| 3차 뒤: 새로 만드는 session의 소유 표시를 정하는 줄과 live token을 합치는 함수 | `server/routes/hooks.js` 54–83·276–302 | 5.4 (가), (바) |
| 3차 뒤: 전용 경로 둘의 구현과 그 뒤의 동기화 | `server/routes/hooks.js` 2293–2345·2557–2667·2697–2865 | 5.5 "권한과 범위" |
| 3차 뒤: 취소의 표지를 정하는 줄과 사용량을 세는 갈래, 그 test의 helper | `server/lib/transcript-cache.js` 203–208·474–494·684–689, `server/__tests__/usage-dedup.test.js` 191–208 | 5.4 (라), (바) |
| 3차 뒤: Codex의 hook이 session의 id와 상태를 정하는 함수 | `server/lib/codex-ingest.js` 820–916 | 5.4 (자) |
| 3차 뒤: 수집기가 실패와 성공을 세는 자리, sweep의 주기 | `server/index.js` 1146–1182·1251–1266 | 5.4 (나), (라) |
| 3차 뒤: CLI를 띄우는 자리와 권한 mode를 넘기는 자리 | `server/lib/run-spawner.js` 305–318, `server/routes/run.js` 412–426 | 5.4 (사) |
| 3차 뒤: 설치 함수의 끝, Kanban의 열을 가르는 함수, 가격 route가 값을 돌려주는 자리의 나머지 줄 | `scripts/install-hooks.js` 233–262, `client/src/lib/types.ts` 1354–1373, `server/routes/pricing.js` 190–193·205–206 | 5.4 (가), (아), (바) |

### 달라진 판정과 수

- **판정 열의 낱말과 수는 달라지지 않았다**: E의 생각 25개 가운데 채택 0, 바꿔서 채택 1, 채택하지 않음 7, 대응하는 결정 없음 6, 갈림 11. 합 105 = 13 + 11 + 38 + 25 + 18. 줄마다 다시 셌고 `checks.py`가 절마다의 수를 그 절의 줄과 견준다.
- **참-11**: 갈림 그대로이고 안의 내용이 달라졌다. 전에는 "되풀이되는 오류를 한 번으로 세는 것은 바꿔서 채택"이라고 적었다. Runtime 명세의 장애 표는 "같은 분류의 오류가 되풀이된 횟수"를 근거로 쓴다: AEOS는 되풀이를 세고, E는 기록을 하나로 줄여 세지 않는다. 그래서 그 부분은 **채택하지 않음**이다. 지나간 오류가 상태를 붙잡지 않는다는 규칙은 대응하는 결정 없음 그대로다. 알림의 중복을 줄이는 것은 참-15의 줄이고, E의 수집기의 재시도 한도는 그 장애의 줄에 대응하지 않는다고 적었다.
- **참-12**: 갈림 그대로다. "얼마를 오래로 볼지"가 정해져 있지 않다는 것이 그 줄에 있었으므로 "일부에 대응하는 결정이 없다"의 묶음으로 옮겼다(그 묶음 열, 다른 묶음은 참-13 하나).
- **이름을 고친 줄 여섯**: 참-7, 참-9, 참-11, 참-17, 피-4, 피-6(아래 "조사 기록의 번호와 참-n·피-n"). 피-4와 피-6의 이름은 2차 뒤에 다시 고쳤다.
- **근거를 고친 줄**: 참-2(E의 주석이 적은 `agent_id`), 참-3·참-4·피-3·피-7(provider의 동작과 확인의 시제), 참-5·참-14(다시 뜰 때의 것, task에 P3-003), 참-7(hook을 받는 길은 정해진 것도 승인된 것도 없다. task에 P2-001·P2-002·P2-003), 참-9, 참-13(probe 둘), 참-15, 참-16(다시 붙을 때), 참-17(Kanban의 두 board, backlog 후보), 참-18(tool의 흐름은 전이 횟수다), 피-1·피-2(유추인 부분), 피-4(Codex의 hook만으로 하는 길은 이 줄이 아니다), 피-6(E의 접근 통제를 있는 그대로).
- **task의 표**: P3-003을 더해 열여섯이다. ADR-039의 주, task catalog의 문단, Reference 분석 5.9가 같은 열여섯을 든다(`checks.py`의 6).

### checks.py가 보지 않는 것

[`checks.py`](checks.py)는 문서의 꼴과 수를 본다. **PASS는 다음을 뜻하지 않는다**(두 reviewer가 든 것이다).

- **E의 clone을 열지 않는다.** E에 대한 어느 서술도, 어느 인용도, 어느 식별자도 이 script가 보지 않는다. 인용한 자리가 있는지와 그 자리에 그 말이 있는지는 작성 agent가 저장소 밖의 script로 대었고(아래 "돌린 검사"), 그것은 저장소에서 다시 돌릴 수 없다: clone이 저장소에 없다.
- 원문 기록의 검사는 기록의 블록을 작성 agent가 받은 글에서 잰 크기와 SHA-256에 견준다. 뒤에 기록이 바뀌면 잡지만, 기록이 소유자가 보낸 글과 같다는 것을 보이지 못한다(받은 글은 저장소에 없다).
- 판정: 낱말과 수만 본다. 판정이 결정 문서와 맞는지, "조사의 판정" 열의 수는 보지 않는다.
- 인용: 지시 34·35에서 인용한 문장 가운데 script에 적어 둔 것만 본다. 명세와 ADR에서 인용한 문장은 보지 않는다. link는 상대 경로의 대상이 있는지만 본다(anchor와 밖의 URL은 보지 않는다).
- 개인 정보와 저장소 밖의 경로, 남은 "넷"·A–D의 글, 차이 분석 6절이 인용한 2절의 줄, ADR-039의 기존 글이 그대로인지는 보지 않는다(작성 agent가 따로 보았다: 아래 "돌린 검사").
- task와 요구사항의 id가 catalog와 PRD에 있는지는 보지 않는다(5.8과 5.9가 서로 맞는지만 본다).
- 읽은 깊이, 승인의 경계, backlog의 분류, 지시의 절을 다 다뤘는지는 기계로 볼 수 없다.

2차 리뷰 뒤에 더한 script 둘도 E의 clone을 열지 않는다. [`sweep.py`](sweep.py)는 단정하는 낱말이 든 문장을 뽑고 문장마다 결과가 적혀 있는지를 본다: 적힌 결과가 옳은지는 보지 않는다(결과는 작성 agent가 적었다). [`cite_ranges.py`](cite_ranges.py)는 `파일:줄`의 꼴로 적은 인용이 Reference 분석 5.2가 읽었다고 적은 범위 안인지를 본다: 5.2가 적은 범위를 실제로 읽었는지, 그 줄에 그 내용이 있는지는 보지 않는다. 이 저장소의 문서(`.md`)를 가리키는 인용과, 위 문장 재확인 표처럼 경로와 범위를 따로 적은 것은 그 script가 세지 않는다.

3차 리뷰 뒤에 `checks.py`에 11을 더했다. 표 셋([`load_bearing.tsv`](load_bearing.tsv), [`branches.tsv`](branches.tsv), [`flows.tsv`](flows.tsv))의 꼴을 본다: 기대는 줄의 목록의 id가 `6a24eab`의 5.3–5.5의 문장과 하나씩 맞는가, 뺐거나 줄인 줄의 기대는 줄이 "없다"인가, 표의 수가 이 README의 요약 줄과 같은가, Reference 분석 5.4와 5.5의 항목마다 **[기대는 줄: …]** 이나 "더 분석하지 않았다"가 붙어 있는가. **이것도 E의 clone을 열지 않는다.** 표에 적힌 갈래가 그 함수의 갈래와 같은지, 기대는 줄이라고 적은 판정이 실제로 그 문장에 기대는지는 보지 않는다. 훑기의 검사는 대상을 셋으로 늘렸다(`857d687`, `6a24eab`, 작업 tree).

4차 리뷰 뒤에 `checks.py`에 12를 더했고 10의 훑기에 `720a888`의 목록을 넣었다. 12는 결론의 표([`conclusions.tsv`](conclusions.tsv))의 꼴을 본다: 칸이 아홉인가, 번호가 겹치지 않고 다섯 묶음(V 스물다섯, S, G, A, K)인가, "가르는 줄을 읽었는가"와 "한 일"의 값이 정해 둔 낱말인가, 둘이 서로 맞는가(효과가 읽지 않은 곳에 있던 결론을 그대로 둔 줄이 없는가, 한 일이 있는 줄에 그 내용이 적혀 있는가), 수가 이 README의 요약 줄 둘과 같은가. **결론을 맞게 뽑았는지, 두 물음의 답이 맞는지, 읽었다고 적은 줄을 읽었는지는 보지 않는다.** 장부의 검사(7)는 그대로다: 4차의 상태가 앞선 지적마다 하나씩 있는지를 본다.

1차 리뷰 뒤에 더한 검사(값이 싸고 속이지 않는 것만): 절마다의 판정 수를 그 절의 줄과 견주는 것(전에는 합만 견줬다), 5.8 아래 문장의 목록이 그 판정의 줄과 같은지, E의 task 목록이 ADR-039의 주·task catalog·5.9에서 같은지, 리뷰 장부의 꼴, 위 문장 재확인 표의 수.

## 독립 리뷰 2차와 3차에 들어가는 까닭 (ADR-035 결정 7)

2차는 둘 다 `857d687`을 보았다(2026-12-24). 판정과 지적은 조정 agent가 전한 두 보고서의 것이다. 보고서의 원문은 저장소에 없다. 지적마다의 상태는 reviewer가 낸 그대로 [`review_findings.json`](review_findings.json)에 적는다(수정의 commit에서 적는다).

| reviewer | 판정 | 1차의 지적 | 새 지적 |
|---|---|---|---|
| Codex CLI | FAIL | 닫음: M2, M3, M6, M7, M8, M11, L1, L2, L3. 열려 있음(모두 medium): M1, M4, M5, M9, M10, M12 | medium 1(R2-M1), low 2(R2-L1, R2-L2) |
| 새 문맥의 Claude reviewer | PASS | 닫음: M1, L1–L8, L10. 열려 있음: L9(글은 닫혔고 registry와 task 기록의 반영이 남았다) | low 3(N1, N2, N3), 관찰 넷(A–D) |

**통과가 아니다.** 다음 리뷰가 3차다. 이 절은 고치기 전에 적었고, 이 절만 든 commit이 수정의 commit보다 앞선다(ADR-035 결정 7, 적용 세부 5). 지적마다 한 일은 수정을 한 뒤에 이 절의 아래와 장부에 적는다.

### 무엇이 되풀이되었는가

1차의 medium은 거의 다 "E에 대한 서술이 source와 맞지 않는다"였다. 2차에 열려 있는 medium 일곱(Codex CLI의 M1, M4, M5, M9, M10, M12, R2-M1)도 같은 종류다. 지적된 문장이 어디에서 생겼는지를 `04806ee`(1차가 본 글)와 `857d687`(2차가 본 글)에 낱말로 검색해 대어 보았다.

| 지적 | 지적된 문장(`857d687`의 글) | 생긴 자리 |
|---|---|---|
| M1 | "rollout 파일이 없는 session은 hook의 payload만으로 다룬다", "`Stop`이 온 뒤 정해 둔 시간 동안 `SessionEnd`가 오지 않은 것만 끝낸다" | 1차 뒤의 수정이 쓴 문장 |
| M4 | "E는 같은 기계의 DB에 저장한다"(ADR-039), "원격 수집의 길이 둘이다"(차이 분석), 수집의 길 넷을 든 문장(Reference 분석 5.5) | 1차 뒤의 수정이 쓴 문장 |
| M5 | "내보내기는 모두 transaction이 commit되기 전에 일어난다" | 1차 뒤의 수정이 쓴 문장 |
| M9 | "임시 DB로 server를 띄워 hook을 POST하는 회귀 test를 둘 읽었다", "값의 대부분이 transcript에서 온다", "phase와 label은 그때 알 수 없다" | 1차 뒤의 수정이 쓴 문장(더 읽은 것을 옮긴 문장이다) |
| M9 | "장비는 source(local, remote)의 범위로만 있다" | 첫 판에 있던 문장. 1차 뒤의 재확인(S-63)은 같은 줄의 다른 부분(프로젝트 filter)만 고쳤다 |
| M10 | "한도가 풀린 뒤의 대기"(Reference 분석 5.4 (나)) | 1차 뒤의 수정이 쓴 문장 |
| M10 | "한도가 풀린 뒤의 자동 재개에 대한 값 셋"(차이 분석 6절, 이 README) | 첫 판에 있던 구절. 재확인(S-50)은 값의 출처만 낮추고 셋을 묶는 말은 그대로 두었다 |
| M12 | "받은 event의 내용을 장비 밖으로 싣는 것은 목록 15(밖에서 시작된 세션이면 목록 6)" | 1차 뒤의 수정이 쓴 문장. 틀린 대응이다: 목록 6은 Discovered 세션의 metadata에 대한 항목이고 그 세션의 내용에는 승인의 길이 없다(이 말은 고친 뒤에 더했다) |
| R2-M1 | "창 밖으로 나간 message는 한 줄만큼 더 세어질 수 있다: 한없이 어긋나지는 않는다" | 첫 판에 있던 문장. 재확인(S-54)은 같은 줄의 창의 크기만 고쳤다 |
| R2-L1(low) | "다섯 번까지만 다시 해 보고" | 1차 뒤의 수정이 쓴 문장 |

조정 agent가 전한 정리는 "2차의 medium은 거의 다 1차의 수정이 쓴 문장에 있다"였다. 대어 본 결과 맞다. 고쳐 적을 것이 하나 있다: 위 표의 셋(M9의 장비 filter, M10의 묶는 구절, R2-M1)은 수정이 쓴 문장이 아니라 첫 판의 문장이다. 그 셋은 1차 뒤의 문장 재확인 표가 "고쳤다"나 "주장을 낮췄다"로 적은 줄 안에 있었다: 줄의 한 부분을 고치고, 같은 줄에서 단정하는 낱말은 그대로 두고 넘어갔다.

꼴은 둘이다.

- **(가) 고친 문장을 읽은 줄 너머로 다시 넓혔다.** 읽은 것은 함수 하나, 갈래 하나, test의 case 하나였는데 문장은 "~만으로", "~것만", "모두", "대부분", "둘"로 닫았다. "hook의 payload만으로", "오지 않은 것만 끝낸다", "모두 commit되기 전에", "대부분이 transcript에서", "회귀 test를 둘", "다섯 번까지만", "한없이 어긋나지는 않는다"가 그것이다.
- **(나) 같은 일을 하는 이웃한 경로를 빠뜨렸다.** 고친 문장이 E의 한 경로를 맞게 적었어도, 같은 일을 하는 다른 경로를 찾아보지 않고 그 하나를 전부처럼 적었다. 원격 dashboard로 보내는 보통의 hook POST를 빼고 전용 push 경로만 "HTTPS의 길"로 적은 것, Discovered 세션의 metadata에 대한 승인 항목을 내용에 댄 것, `quota_auto_resume_stale`을 막는 종류로 적은 바로 그 블록의 주석(한도가 아직 걸려 있다고 적는다)을 옮기지 않은 것이 그것이다.

1차에 적은 까닭("옮긴 문장이 읽은 줄이 허락하는 것보다 단정적이거나 넓었다")과 같은 까닭이다. 1차의 방법은 판정이 기대는 문장마다 인용한 줄을 다시 읽는 것이었다. 그 방법은 문장이 인용한 줄과 어긋나는지를 보았고, **문장의 낱말이 그 줄보다 넓은 범위를 말하는지**와 **같은 일을 하는 다른 경로가 있는지**는 보지 않았다. 그래서 고친 문장이 같은 결함을 다시 만들었다.

### ADR-035 결정 7의 일곱 원인에 대면

- **수정이 만든 새 결함**: M1, M4, M5, M9의 셋, M10의 한 문장, M12, R2-L1. 가장 큰 몫이다.
- **첫 리뷰의 누락**: R2-M1, M10의 묶는 구절, M9의 장비 filter. reviewer를 탓하는 말이 아니다: 작성 agent의 재확인이 그 줄을 "다시 읽었다"고 적고 넘어갔다는 뜻이다.
- **지나치게 복잡한 구현**(문서에 대면 지나치게 자세한 서술이다): 5절은 판정도, 차이 분석의 줄도, ADR-039의 줄도 기대지 않는 세부(횟수, 상한, test의 구조, 값의 출처의 비율)를 여럿 싣는다. 세부 하나하나가 틀릴 수 있는 자리다. M9의 넷과 R2-L1이 그런 세부에서 나왔다.
- **reviewer 사이의 기준 불일치**: 판정이 갈렸다(FAIL과 PASS). 기준이 달랐다고 볼 근거는 찾지 못했다. 두 보고서가 적은 방법이 다르다: Claude reviewer는 재확인 표의 서른 줄쯤을 인용한 자리에 대어 보았고, Codex CLI는 인용한 범위만으로 모자란 곳에서 이웃한 구현 경로를 더 읽었다. 열려 있는 medium은 인용한 줄 밖의 이웃한 경로나 같은 블록의 다른 줄에서 나왔다. 아래 (iii)을 두는 까닭이다.
- **불필요한 범위 확대**: 1차 뒤의 "더 읽은 것"은 조정 agent가 한정해 준 읽기였고 그 범위를 넘지 않았다. 넘은 것은 읽은 것을 옮긴 문장의 폭이다(위 (가)).
- 불명확한 요구사항, 잘못된 설계: 해당한다고 볼 근거를 찾지 못했다.

### 바꾸는 방법

같은 원인이 두 회차에 나왔으므로 지적된 문장을 하나씩 고치는 일을 멈추고, 문장을 쓰는 방법과 그것을 보는 검사를 바꾼다(결정 7).

- **(i) 본 자리를 적는 꼴.** E에 대한 문장은 인용한 줄이 하는 일을 적는다("`파일:줄`에서 …한다"). 단정하는 낱말은 둘 가운데 하나일 때만 쓴다: 그 낱말이 덮는 범위를 다 읽었고 그 범위를 인용했다, 또는 한정하는 꼴로 바꿨다("읽은 범위에서", "이 갈래는", "이 함수 안에서", "test가 보이는 것은 한 경우다"). 단정하는 낱말로 보는 것: 유일, 전부, 모두, 모든, 전체, 통째, 항상, 언제나, 늘, 결코, 절대, 반드시, "~만", "~뿐", "없다"와 그 활용, "~할 수 없다"와 "~하지 못한다", "~하지 않는다"로 닫는 현재형의 부정, 대부분, 거의, 같은 기계, "어느 …도", 하나도.
- **(ii) 낱말의 훑기.** Reference 분석, 차이 분석, ADR-039, task catalog에 이 변경이 더한 줄 전부와 이 README에서 그 낱말이 든 문장을 script로 뽑는다. 뽑힌 문장 가운데 E에 대한 것마다 결과를 적는다: 줄로 받쳐진다(어느 줄인지), 한정했다, 뺐다. 목록과 결과를 이 directory에 둔다. 이것은 이 회차의 훑기이고 문장 재확인 표를 다시 하는 것이 아니다.
- **(iii) 이웃의 확인.** 고친 문장마다 E에서 같은 일을 하는 다른 경로(다른 전달의 길, 다른 writer, 다른 내보내는 자리, 다른 끝내는 규칙)를 찾아본다. 있으면 이름을 적고, 찾아보지 못했으면 문장을 그 한 경로에 한정한다.
- **(iv) 인용과 읽은 범위.** Reference 분석 5.3–5.9의 인용이 모두 5.2가 읽었다고 적은 범위 안에 있어야 한다: script로 대고 출력을 이 directory에 둔다(밖에 있는 것 0). 식별자에 붙인 줄 번호는 선언의 줄이다.
- **(v) 세부를 줄인다.** 판정, 차이 분석의 줄, ADR-039의 줄이 기대지 않는 세부는 고쳐서 맞추기보다 빼거나 낮춘다.

지킬 것을 검사로 고정한다(결정 7 "지켜야 할 동작과 불변조건을 test로 고정한다"): (ii)와 (iv)의 script가 이 directory에 있고 `checks.py`가 그 결과를 본다. 뽑힌 문장 가운데 결과가 적히지 않은 것이 0이고, 읽은 범위 밖의 인용이 0이어야 한다. **이 검사가 보지 못하는 것**: 문장이 그 줄과 맞는지 자체다(script는 E의 clone을 열지 않는다). 그것은 작성자의 읽기와 독립 reviewer의 대조에 달려 있다.

### 2차 뒤에 고친 것

고친 commit은 `51a9a91`과 `959e32d`(Reference 분석), `eb4b161`(차이 분석), `4f1a10d`(ADR-039와 task catalog), 그리고 이 README를 담은 commit이다. 아래는 지적마다 한 일이다. **"고쳤다"는 작성자의 기록이고 닫는 것은 그 reviewer다.** "RA"는 Reference 분석, "GAP"은 차이 분석 6절, "ADR"은 ADR-039 "Reference E의 추가"다.

| reviewer와 id | 한 일 | 자리 |
|---|---|---|
| Codex CLI M1 | Codex의 hook 처리를 "길 둘"로 적던 것을 값이 오는 곳 넷으로 갈랐다. (1) event의 내용: rollout 파일을 찾지 못한 session에서는 payload에서 만든다. (b)가 아니라고 적는 것은 이 부분이다. (2) session의 파일을 찾는 것: 파일 system과 상태 DB. (3) 제목: Codex home의 색인 파일(상태 DB라고 적은 것을 고쳤다). (4) 수명을 맞추는 것: `Stop` 뒤의 규칙은 그것이 든 함수 안의 것으로 적고, process 목록으로 끝내는 길을 따로 적었다. "hook만으로 하는 길"이라는 이름을 뺐다. **5차 뒤:** 이 줄은 그때 고친 것의 기록이고 조건을 줄여 적었다. payload에서 event를 만드는 조건(session에 rollout의 경로가 없고 hook이 `SessionStart`가 아닐 때)과 나머지 셋의 갈래는 Reference 분석의 동-48–동-51에 있다 | RA 5.3의 Codex 줄, 5.4 (자), 5.6·5.8의 피-4, 5.9의 P2-003. GAP의 E의 표와 "넷을 함께 보아 얻은 것"에 대는 2. ADR 4의 표 첫 줄과 표 아래 문단. 이 README의 S-66, "더 읽은 것", "확인하지 못한 것", "보고 일곱 항목" 2 |
| Codex CLI M4 | 다른 기계의 자료가 들어오는 경우를 넷으로 갈랐다: local hook의 POST, 원격 주소로 가는 hook의 POST(같은 경로), 전용 경로로 밀어 넣기(따로 둔 token), SSH로 끌어오기. 경우마다 받은 것이 저장되는 곳을 적었다. ADR의 "같은 기계의 DB에 저장한다"를 "hook을 받은 dashboard의 DB"로 고쳤다. AEOS의 제한(결정 3, 결정 8)은 그대로다. **3차 뒤:** "경우마다 받은 것이 저장되는 곳"에서 전용 경로를 틀리게 적었다: 그 경로가 받은 transcript는 DB가 아니라 받는 기계의 파일로 놓인다(아래 "3차 뒤에 고친 것") | RA 5.4 (가), 5.5의 "구조"와 "권한과 범위", 5.8의 피-6. GAP의 E의 표. ADR 1과 4의 표의 payload 줄. 이 README의 S-14, S-67, S-77 |
| Codex CLI M5 | "commit 전에 내보낸다"를 `processEvent` 안의 내보내기에 한정했다. 그 밖에서 내보내는 길 일곱과 알림의 평가를 길마다 순서와 함께 적었다. 그 일곱은 읽은 범위에서 본 것이라고 적었다 | RA 5.4 (가), 5.5의 "동시성", "옮기면서 바꾼 것". 이 README의 S-17, S-74 |
| Codex CLI M9 | 넷을 고쳤다. 회귀 test 둘의 꼴이 다르다는 것(server를 띄우는 것은 guard의 test다). task 진행의 수가 상한으로 자른 목록을 센 것이라는 것과 출처의 표시가 정해지는 방식("값의 대부분이 transcript에서 온다"를 뺐다). workflow에서 도는 중의 label은 task의 글에서 만들고 대기 중의 것은 비어 있다는 것. 기계의 filter가 source의 id를 하나씩 고르는 것이라는 것. 인용과 5.2의 범위를 맞췄다(Claude reviewer의 N2와 같은 일이다). **3차 뒤:** 둘째의 것(task 진행의 수와 출처의 표시)은 인용한 줄보다 넓었다: 세는 일이 셋으로 따로 있고 표시의 조건은 둘이 함께여야 한다고 두 reviewer가 보였다. 그 문장들을 뺐다. 셋째와 넷째의 것도 기대는 줄이 없어 줄였다(아래 "3차 뒤에 고친 것") | RA 5.2, 5.4 (다)와 (아), 5.5의 "test", 5.7. GAP의 "확인된 것이 아닌 것". 이 README의 S-63, S-76, "더 읽은 것", "확인하지 못한 것" |
| Codex CLI M10 | `quota_auto_resume_stale`에 대해 셋을 따로 적었다: code의 분류(막는 값의 묶음에 든다), E의 주석이 적은 뜻(한도가 아직 걸려 있다), 공식 문서의 요약이 적은 뜻. 뒤의 둘이 다르다는 것을 적고 어느 쪽으로도 정하지 않았다. 세 값을 "한도가 풀린 뒤"로 묶은 말을 뺐다 | RA 5.4 (나), (마), (자)의 표, 5.8의 참-3. GAP의 Lifecycle 줄. 이 README의 S-28, S-50, "보고 일곱 항목" 1 |
| Codex CLI M12(글의 부분) | 밖에서 시작된 세션의 내용을 목록 6에 대던 문장을 모두 뺐다. 적은 것: 목록 6은 Discovered 세션의 metadata에 대한 항목이다. 그 세션의 내용에는 승인의 길이 없다(결정 4). 목록 15는 Managed run의 event 내용에 대한 항목이다. registry에 적는 부분은 이 회차의 것이 아니다(아래) | RA 5.8의 참-7, "8–9항의 수"의 문단. GAP의 Hook 줄. ADR 4의 표 아래 문단. 이 README의 "backlog 후보"의 둘째 표 |
| Codex CLI R2-M1 | 중복 제거의 창에 한도가 있다는 것에서 쌓이는 오차에 한도가 있다고 적은 문장을 뺐다. 적은 것은 셋이다: E의 주석이 든 측정(transcript 295개의 중복 13,115개), test가 단언하는 경계의 한 경우와 창 안의 경우, 창에서 밀려난 몫은 되돌리지 못한다는 한계. 그 한계가 총량에 얼마나 쌓이는지는 읽은 근거로 말하지 못한다고 적었다 | RA 5.4 (바). GAP의 사용량 줄. 이 README의 S-54 |
| Codex CLI R2-L1 | 수집기의 한도를 첫 시도를 넣은 다섯 번으로, 환경 변수로 바꾸는 기본값으로 적었다. test의 앞부분은 한도 셋을 쓰고 기본값 다섯의 단언은 따로 있다는 것을 그 줄과 함께 적었다. 그 test 파일을 끝까지 읽었다 | RA 5.2, 5.3, 5.4 (라). 이 README의 S-49 |
| Codex CLI R2-L2 | 이 회차에 하지 않는다(아래) | — |
| Claude reviewer N1 | `broadcast`의 줄을 62로, `bucketKey`의 줄을 40으로, 파일의 줄 수 셋을 169·35·529로 고쳤다. 5.3의 식별자 59개와 5.2의 줄 수 21개를 저장소 밖의 script로 clone에 대었다(어긋난 것 0) | RA 5.2, 5.3, 5.4 (바). 이 README의 S-06, S-10 |
| Claude reviewer N2 | 인용이 5.2의 범위 안인지를 대는 script를 두고 그 출력을 이 directory에 두었다. 든 셋(`workflow-ingest.js` 533–541, `server/index.js` 649–661, `server/db.js` 919–925)은 그 줄을 읽은 것이어서 5.2에 넣었다. 그 밖에 걸린 것도 고쳤다(아래) | RA 5.2, [`cite_ranges.py`](cite_ranges.py) |
| Claude reviewer N3, L9 | 이 회차에 하지 않는다(아래) | — |
| Claude reviewer 관찰 A | ADR 4의 표에서 추론에 의한 귀속의 줄이 든 근거를 작성자의 읽기(유추)로 표시했다 | ADR 4의 표 |
| Claude reviewer 관찰 B | 피-6의 줄이 "제어 요청은 Control Plane의 권한 검사와 감사를 거친다"의 자리로 ADR-039의 요구사항 9를 들게 했다. main의 Agent Dashboard 피-7의 줄은 이 변경의 것이 아니어서 두었다 | RA 5.8의 피-6 |
| Claude reviewer 관찰 C | (라)의 머리 문장을 "hook이 주지 않는다고 E가 본 것"으로 고쳤다 | RA 5.4 (라) |
| Claude reviewer 관찰 D | 2분과 60초가 기본값이고 환경 변수로 바꾼다는 것을 적었다 | RA 5.4 (라), 5.8의 참-12. 이 README의 S-42 |

**판정 열의 낱말과 수는 달라지지 않았다.** 다시 셌다: E의 생각 25개 가운데 채택 0, 바꿔서 채택 1, 채택하지 않음 7, 대응하는 결정 없음 6, 갈림 11. 합 105 = 13 + 11 + 38 + 25 + 18. task의 표는 열여섯 그대로다. 피-4의 판정은 채택하지 않음 그대로이고 그 줄이 가르는 것이 달라졌다: 전에는 "Codex의 hook만으로 하는 길은 이 줄이 아니다"였고, 지금은 "payload에서 event를 만드는 부분은 이 줄이 아니고, 그 session의 파일을 찾는 것·제목·수명을 맞추는 것은 이 줄이다"다.

### 훑기와 대조의 결과

**낱말의 훑기((ii)).** [`sweep.py`](sweep.py)가 뽑은 문장의 목록은 둘이다: 2차가 본 `857d687`의 것([`sweep_list_857d687.tsv`](sweep_list_857d687.tsv))과 이 README를 담은 commit 직전의 tree의 것([`sweep_list_final.tsv`](sweep_list_final.tsv)). 문장마다의 결과는 [`sweep_results.tsv`](sweep_results.tsv)에 있고 두 목록의 넷째와 다섯째 칸에 함께 적혀 있다. 검사의 출력은 [`sweep_check_output.txt`](sweep_check_output.txt)다.

| 목록 | 뽑은 문장 | E에 대한 문장 | 줄로 받쳐진다 | 한정하는 꼴이다 | 뺐다 | E에 대한 문장이 아닌 것 |
|---|---|---|---|---|---|---|
| `857d687` | 714 | 294 | 136 | 156 | 2 | 420 |
| 이 commit 직전의 tree | 760 | 260 | 213 | 47 | 0 | 500 |

**3차 뒤:** 이 절의 표와 수는 2차 뒤의 것이다(뽑은 문장과 결과의 수, 인용 828개). 위 표의 둘째 줄의 tree는 `6a24eab`이고 그 목록은 지금 [`sweep_list_6a24eab.tsv`](sweep_list_6a24eab.tsv)에 있다: `sweep_list_final.tsv`는 3차 뒤의 tree의 목록으로 바뀌었다. 결과 파일을 3차 뒤에 고쳤으므로 같은 commit의 결과의 수도 지금은 이 표와 다르다. 지금의 수는 아래 "훑기와 대조의 결과 (3차 뒤)"에 있다.

결과를 적은 방법은 이렇다. 저장소 밖의 script가 문장 안의 인용과 한정하는 말, 문장이 놓인 절을 보고 초안을 냈고, 작성 agent가 줄을 하나씩 보고 고쳤다. "줄로 받쳐진다"의 근거 칸은 그 문장이나 그 문장이 든 표의 줄이 인용한 E의 줄이다. 인용을 문장 안에 두지 않은 곳(Reference 분석 5.6·5.8, 차이 분석 6절, ADR-039)은 그 문장이 다시 적는 5.4·5.5의 서술이 인용한 줄을 적었다. "한정하는 꼴이다"의 근거 칸은 그 문장을 한정하는 말이다("읽은 범위에서", "그 함수에서", "[요약]", "주석이 적는다"). `857d687`의 목록에만 있는 문장(지금은 글자가 달라진 문장)의 결과는 그 문장이 어떻게 되었는가다: 고쳐 적었으면 "한정하는 꼴이다"에 고친 뒤의 꼴을 적었고, 뺐으면 "뺐다"다. 그래서 `857d687`의 줄의 "한정하는 꼴이다"에는 틀려서 고친 문장도 들어 있다. **이 분류는 작성 agent의 판단이다**: script는 결과가 적혀 있는지를 볼 뿐이고 E의 clone을 열지 않는다.

reviewer가 지적하지 않았으나 이 훑기에서 고친 문장도 있다. Reference 분석 5.4 (다)의 동시 실행 문장을 그 함수가 내는 값에 대한 말로 고쳤다. "읽는 법"의 "조사 agent가 모든 파일을 직접 열었다"를 5.2에 적은 파일에 대한 말로 고쳤다. ADR-039의 주, task catalog의 문단, 이 README의 "보고 일곱 항목" 5에서 "인계에 해당하는 것은 E에 없다"를 "E의 읽은 범위에서 보지 못했다"로 고쳤다. Reference 분석 5.3–5.5와 5.8, 차이 분석 6절에서 "없다", "뿐이다", "모두"로 닫던 문장을 읽은 범위의 말로 고쳤다("옮기면서 바꾼 것"의 "독립 리뷰 2차 뒤에 5절을 고친 것"이 절마다 적는다).

**이웃의 확인((iii)).** 고친 문장이 다루는 것의 옆에 같은 일을 하는 다른 길이 있는지를 본 것이다. 보지 못한 곳은 문장을 그 한 길에 한정했다.

| 고친 것 | 옆에서 찾아본 것 | 적은 것 |
|---|---|---|
| hook의 payload가 저장되는 곳 | 전달하는 쪽의 목적지 설정, 받는 쪽의 경로와 guard, 전용 경로, SSH로 끌어오는 쪽의 머리말 | 경우 넷과 저장되는 곳. SSH 쪽은 머리말에서 읽은 것이라고 적었다 |
| 내보내는 순서 | `server/routes/hooks.js`의 읽은 범위에서 `broadcast`를 부르는 자리 | `processEvent` 안과 그 밖의 길 일곱. 그 파일의 읽지 않은 범위와 다른 파일의 내보내기는 세지 않았다고 적었다 |
| Codex의 rollout이 없는 session을 끝내는 규칙 | 같은 파일의 다른 끝내는 길, watchdog의 liveness reap | 그 규칙은 그것이 든 함수 안의 것이고, process 목록으로 끝내는 길이 따로 있다 |
| Codex session의 제목 | 제목을 읽는 함수와 그것이 부르는 Codex home의 함수, 상태 DB를 읽는 함수 | 제목은 색인 파일, 상태 DB는 session의 자리를 만드는 길 |
| 사용량 중복 제거의 한계 | 창의 크기와 밀어내는 code, 그 test의 경계 case | 측정, test의 경우, 한계. 총량에 쌓이는 크기는 적지 않았다 |
| 수집기의 시도 한도 | 한도의 정의, 세는 자리, 환경 변수, test의 단언 둘 | 첫 시도를 넣은 다섯, 기본값, test가 쓰는 값. Codex의 rollout 수집기에 한정했다: 다른 수집기의 재시도는 보지 않았다 |
| 기계의 filter | 화면의 선택, API의 인자, server의 filter 구현 | source의 id마다 고른다. 사용자별 filter는 읽은 범위에서 보지 못했다 |
| watchdog이 보는 대상 | tick의 질의, liveness reap의 질의와 건너뛰는 조건 | 끌어온 session은 빠진다고 적었다. **3차 뒤:** 이 칸에 함께 적었던 "hook이 보낸 다른 기계의 session"에 대한 말은 틀렸다(Codex CLI의 R3-M1, Claude reviewer의 N4의 (b)): session을 만들 때 소유의 표시를 정하는 줄을 읽지 않고 적은 것이었다. Reference 분석에서 그 문장을 뺐고, 대상이 session의 소유에 따라 어떻게 갈리는가를 그 문서는 적지 않는다(5.4 (라)) |

**인용과 읽은 범위((iv)).** [`cite_ranges.py`](cite_ranges.py)의 출력은 [`cite_ranges_output.txt`](cite_ranges_output.txt)다. `파일:줄`의 꼴로 적은 인용 828개(Reference 분석 427, 훑기의 결과 파일 401) 가운데 Reference 분석 5.2가 읽었다고 적은 범위 밖의 것은 **0**이다. 그 꼴의 인용은 Reference 분석과 훑기의 결과 파일에 있다: 차이 분석 6절과 ADR-039의 그 절은 E의 줄을 직접 인용하지 않고 Reference 분석의 절을 가리킨다. 처음 돌렸을 때는 42가 걸렸다. 5.2가 test 파일을 짧은 이름으로 적었거나 범위를 괄호 안에 적어 script가 읽지 못한 것이 있었고, 실제로 범위 밖이던 인용이 있었다(Claude reviewer가 든 셋과 `server/routes/workflows.js`, test 파일, CI의 workflow 파일, worker thread의 두 파일의 줄). 그 줄들은 읽은 것이어서 5.2에 범위를 적었고, 읽지 않은 함수의 이름 하나는 문서에서 뺐다. 식별자에 붙인 줄 번호가 선언의 줄인지는 저장소 밖의 script로 clone에 대었다(위 표의 N1).

**세부를 줄인 것((v)).** 뺀 것: "hook만으로 하는 길"이라는 이름, "값의 대부분이 transcript에서 온다", "한없이 어긋나지는 않는다", 세 값을 "한도가 풀린 뒤"로 묶은 말, 분석 집계의 읽지 않은 함수의 이름, 밖에서 시작된 세션의 내용을 목록 6에 댄 문장.

### 이 회차에 하지 않는 것

Codex CLI의 R2-L2, Claude reviewer의 N3와 L9, Codex CLI의 M12 가운데 registry에 적는 부분은 이 회차의 수정에 넣지 않는다(조정 agent의 결정). 후보 셋을 `context/BACKLOG.yaml`에 적고 task 기록 셋에 OPS-015를 더하는 일은 같은 파일을 고치는 다른 변경이 끝난 뒤에 따로 하는 commit의 것이고, `checks.py`의 금지 경로 목록과 이 README의 해당 문장도 그 commit에서 함께 고친다. 장부에서 그 지적들의 남은 일은 그대로 둔다.

## 독립 리뷰 3차 뒤: 네 번째 수정에 들어가는 까닭 (ADR-035 결정 7)

2026-12-24에 더했다. **이 절을 담은 commit은 고치는 commit들보다 앞이다**: 이 절을 쓸 때 Reference 분석, 차이 분석, ADR-039, task catalog는 3차가 본 `6a24eab` 그대로다. 이 절이 더한 문장의 훑기 결과는 [`sweep_results.tsv`](sweep_results.tsv)에 함께 넣었고, 이 README의 수를 적은 표와 저장해 둔 목록·출력은 고친 뒤의 증거 commit에서 다시 만든다.

3차는 `6a24eab`을 보았고 판정이 갈렸다: Codex CLI는 FAIL, Claude reviewer는 PASS다. 지적과 상태는 장부([`review_findings.json`](review_findings.json))에 reviewer가 준 그대로 적는다. 이번이 네 번째 수정이다(첫 판, 1차 뒤, 2차 뒤, 3차 뒤).

### 무엇이 되풀이되었는가 (3차)

수정이 세 번 잇달아 E에 대해 source가 받치지 않는 문장을 새로 만들었고, 2차 뒤에 둔 도구(낱말의 훑기, 인용과 읽은 범위의 대조)는 그것을 잡지 못했다. 3차의 새 지적과 열려 있는 지적의 문장이 언제 쓰였는지를 `git log -S`로 대어 보았다.

| 지적 | 문장 | 쓴 때 | 2차 뒤의 도구가 그 문장에 낸 것 |
|---|---|---|---|
| Codex CLI R3-M1, Claude reviewer N4의 (b) | "다른 기계의 hook이 보낸 session은 `source`로 걸러지지 않는다" | 2차 뒤의 수정(`51a9a91`). "이웃의 확인"이 더한 문장이다 | 훑기는 "줄로 받쳐진다"로 적었다(RA-76807711, 이 README의 EV-4e99ff3b). 인용은 범위 안이었다. 그 문장이 맞는지를 가르는 줄(session을 만들 때 소유의 표시를 정하는 자리)은 5.2의 범위 밖이었고 작성 agent가 읽지 않았다 |
| Codex CLI R3-M2 | "뒤에 rollout이 생기면 그 행들을 지우고 rollout에서 다시 만든다", "test가 이 처리를 단언한다" | 2차 뒤의 수정 | 훑기의 낱말이 들어 있지 않아 뽑히지 않았다. 인용은 범위 안이었다. 인용한 것은 지우는 helper의 정의와 test의 다른 case, case의 이름이었다. 그 helper를 부르는 자리는 5.2가 읽지 않았다고 적은 범위에 있었고, 그 처리를 단언하는 줄은 읽지 않았다 |
| Codex CLI R3-M3 | "가장 늦은 오류의 시각이 마지막 turn의 시각보다 늦거나 같을 때만 error다" | 1차 뒤의 수정(`7ffbef0`) | 훑기는 "줄로 받쳐진다"로 적었다(RA-997db9ff). 인용은 범위 안이었다. 인용한 함수의 줄 안에 그 문장이 빠뜨린 갈래가 있다(마지막 turn의 시각이 없을 때) |
| Codex CLI M9(열려 있다), Claude reviewer N4의 (a) | task 진행의 "그 수는 상한으로 자른 목록을 센 것이다", "event에서 온 관찰이 들어 있으면 `mixed`" | 2차 뒤의 수정 | 두 문장은 훑기의 낱말이 들어 있지 않아 뽑히지 않았다. 그 수정을 적은 이 README의 문장(EV-c1cb51de)은 "줄로 받쳐진다"였다. 인용한 줄에는 세는 일이 셋으로 따로 있고, 표시의 조건은 둘이 함께여야 한다. 관찰의 종류를 정하는 줄은 5.2가 읽지 않았다고 적은 범위에 있다 |
| Codex CLI M4(열려 있다) | 전용 경로에 대한 "받은 것은 받는 dashboard의 DB에 저장된다" | 2차 뒤의 수정 | 훑기의 낱말이 들어 있지 않아 뽑히지 않았다. 그 문장에는 인용이 붙어 있지 않아 인용 대조의 대상이 아니었다. transcript를 받는 구현은 5.2가 적은 범위가 끝나는 줄 뒤에 있다 |

새 지적 셋 가운데 둘(R3-M1, R3-M3)이 훑기가 "줄로 받쳐진다"로 적은 문장이다. 넷째 칸에서 E의 줄이 무엇을 하는지에 대한 말은 두 reviewer의 보고서가 적은 것을 옮긴 것이다: 작성 agent는 이 절을 쓴 뒤에 그 줄을 읽고, 읽은 것은 고친 뒤의 절에 적는다.

### 조정 agent가 든 원인 다섯에 대면

조정 agent가 원인의 후보 다섯을 주었다. 한 일에 하나씩 대어 보았다. 다섯 모두 맞다. 셋에는 더 적을 것이 있다.

- **(a) 훑기는 낱말을 보고 인용 대조는 5.2가 적은 범위를 본다. 어느 것도 인용한 줄이 그 주장을 싣는지를 보지 않는다.** 맞다. 그것을 보는 길은 읽는 것뿐이라는 말도 맞다. 더 적을 것: "줄로 받쳐진다"의 초안은 저장소 밖의 script가 냈다. 그 script는 문장이나 그 문장이 든 표의 줄에 5.2의 범위 안의 인용이 있으면 그 결과를 냈다. 작성 agent는 결과 파일의 줄을 보고 고쳤으나, "줄로 받쳐진다"로 남긴 줄마다 인용한 줄을 다시 열어 문장과 견주지 않았다. 그래서 그 결과가 실제로 뜻한 것은 "이 문장에는 작성 agent가 앞선 회차에 읽은 범위 안의 인용이 붙어 있다"였다. 이름은 검증처럼 읽힌다. R3-M3의 문장은 인용한 줄을 문장 옆에 놓고 다시 읽었으면 걸렸을 것이다.
- **(b) 분석이 E의 내부에 대한 자세한 문장(규칙, 조건, 흐름)을 많이 싣고, 그 가운데 판정도 차이 분석의 줄도 ADR-039의 줄도 기대지 않는 것이 많다. 문장 하나하나가 틀릴 수 있는 자리이고, 리뷰는 회차마다 다른 부분을 보므로 지적의 수가 줄지 않는다.** 맞다. 더 적을 것: 이것은 2차 뒤의 까닭에도 적었다("지나치게 자세한 서술", 방법의 (v)). 그때는 지적된 문장 둘레의 세부 여섯을 빼는 데 그쳤고 5절 전체에 대지 않았다. 2차 뒤의 "이웃의 확인"은 이웃한 길을 찾을 때마다 그 길에 대한 문장을 새로 더했다: R3-M1의 문장이 그렇게 생겼다. 서술을 좁히려던 방법이 서술을 넓혔다.
- **(c) 규칙을 적은 문장을 함수의 주된 갈래에서 쓰고 나머지 갈래를 세지 않았다.** 맞다. R3-M3(돌려주는 값이 셋으로 갈리는 함수를 견주는 갈래 하나로 적었다), `mixed`의 조건(두 조건의 하나만 적었다), owner별 수(세는 일 셋을 하나로 적었다), watchdog의 대상(저장된 `source`의 값에 따라 갈리는 것을 보낸 길 하나로 적었다)이 그렇다.
- **(d) 흐름을 적은 문장이 부르는 자리와 단언의 줄이 아니라 helper의 정의나 test의 이름을 인용했다.** 맞다. R3-M2가 그렇다. 같은 꼴이 하나 더 남아 있다: 5.4 (라)의 "잘못 끝낸 session은 다음 hook이 되살린다고 test의 이름이 적는다"다. 이번에 함께 고친다.
- **(e) 5.2가 적은 범위 밖의 줄에 기대는 주장을 남겨 두었다.** 맞다. M4(전용 경로가 transcript를 두는 곳), R3-M1(소유의 표시를 정하는 줄), R3-M2(부르는 자리)가 그렇다. 더 적을 것: 2차 뒤의 인용 대조는 `파일:줄`의 꼴로 적힌 인용이 범위 안인지를 본다. 인용을 붙이지 않은 주장과, 인용은 범위 안인데 주장을 가르는 줄이 범위 밖인 문장은 그 대조를 지난다.

ADR-035 결정 7의 일곱 원인에 대면 이번에도 "수정이 만든 새 결함"과 "지나치게 복잡한 구현(문서에서는 지나치게 자세한 서술)"이다. 불명확한 요구사항, 잘못된 설계, 범위의 확대, reviewer 사이의 기준 불일치에 해당한다고 볼 근거는 찾지 못했다. 두 reviewer의 판정이 갈린 것은 같은 두 문장을 한쪽은 medium으로, 한쪽은 low로 본 데서 왔고(R3-M1과 N4의 (b), M9와 N4의 (a)), 장부에는 둘 다 적는다.

### 바꾸는 방법 (3차 뒤)

지적된 다섯 문장만 고치지 않는다. Reference 분석 5절 전체와, 그것에 기대는 차이 분석 6절, ADR-039 "Reference E의 추가", task catalog의 문단, 이 README에 아래를 한다(조정 agent가 정한 방법이다).

1. **기대는 것이 있는가.** 5절에서 E가 어떻게 동작하는지를 적은 문장(규칙, 조건, 수, 흐름, 저장되는 곳, 순서)마다 묻는다: 5.6·5.8의 판정의 줄, 차이 분석 6절의 줄, ADR-039의 그 절의 줄이나 문단, 5.9의 task의 줄 가운데 이 문장에 기대는 것이 있는가. 없으면 뺀다. 지시 35 §2가 볼 것으로 든 주제이면 "여기서 더 분석하지 않는다. 그 일을 시작하는 task가 그 파일을 읽는다(ADR-039 'Reference 기반 구현 정책')"로 줄인다. 지시 35가 구한 것은 AEOS가 무엇을 가져오고 바꾸고 가져오지 않는지에 대한 source 수준의 분석이고, E의 내부를 그 자체로 적는 것이 아니다. 필요 없는 문장은 한정하는 말을 붙여 남기지 않고 뺀다. 문장마다 기대는 줄이나 "없다 → 뺐다/줄였다"를 적은 목록을 이 directory에 둔다. reviewer가 확인했고 기대는 줄이 있는 문장은 빼지 않는다. 이 일로 판정의 낱말이나 수를 바꾸지 않는다: 판정이 기댈 곳을 잃으면 판정을 고쳐 쓰지 않고 멈추어 보고한다.
2. **규칙과 조건의 문장.** 남는 문장이 규칙이나 조건을 적으면 그 함수를 열어, 인용한 범위의 갈래와 돌려주는 자리를 다 센다. 문장은 갈래마다 적거나, 적지 않는 갈래를 밝힌다("읽은 줄에는 … 의 갈래도 있다. 여기 적지 않는다"). 문장마다 함수, 줄의 범위, 찾은 갈래, 문장이 적은 갈래를 이 directory의 목록에 둔다.
3. **흐름과 test의 문장.** 남는 문장이 흐름이나 "test가 단언한다"를 적으면 부르는 자리와 단언의 줄 자체를 읽고 인용하고 5.2에 넣는다. helper의 정의나 test의 이름은 흐름의 근거가 아니다.
4. **범위 밖의 줄.** 5.2의 범위 밖의 줄에 기대는 문장은 지금 그 줄을 읽고 5.2를 넓히거나, 뺀다. 그 밖의 길은 두지 않는다.
5. **이 방법이 보장하지 못하는 것**을 고친 뒤에 이 README에 적는다.

"줄로 받쳐진다"는 작성 agent의 읽기이고 검증이 아니다. 고친 뒤의 결과 파일과 이 README에 그렇게 적는다.

### 3차 뒤에 고친 것

고친 commit은 `f5c2ad6`(Reference 분석), `f5b6ed9`(차이 분석 6절과 ADR-039 "Reference E의 추가"), 그리고 이 README를 담은 commit이다. task catalog의 문단은 이 회차에 손대지 않았다(task 열여섯과 E의 표를 가리키는 말이 그대로다). **"고쳤다"와 "뺐다"는 작성자의 기록이고 닫는 것은 그 reviewer다.** 이 수정의 도중에 작성 agent가 바뀌었다: 뒤의 작성 agent는 앞의 작성 agent가 commit하지 않고 둔 변경(Reference 분석, 차이 분석, ADR-039와 아래 표 셋의 초안)을 이어받아, tree와 clone에 대어 본 뒤 마쳤다. 둘 다 작성 쪽이고 어느 쪽의 확인도 독립 리뷰가 아니다.

**지적마다 한 일.** "한 일의 종류"는 둘이다. *고쳐 적었다*는 판정의 줄이 기대는 서술이어서 읽은 줄에 맞게 다시 적은 것이다. *뺐다*는 어느 판정의 줄도 기대지 않는 서술이어서 고쳐 적지 않고 빼거나 "여기서 더 분석하지 않았다"로 줄인 것이다: **reviewer가 "필요한 수정"으로 적은 글자 그대로가 아니다. 그 reviewer가 받아들이는지를 본다**(장부의 `remaining`에 같은 말을 적었다).

| reviewer와 id | 한 일의 종류 | 한 일 | 자리 |
|---|---|---|---|
| Codex CLI M4(3차에 열려 있다) | 고쳐 적었다 | 전용 경로를 둘로 갈라 적었다. 묶음을 받는 경로는 transaction 하나로 DB에 쓴다. transcript의 조각을 받는 경로는 받는 기계의 파일에 덧붙인다: 그 route의 읽은 줄에 조각을 DB의 행으로 넣는 문장이 없다. DB의 파생 자료는 요청이 `sync`를 주었을 때 응답 뒤의 동기화가 맞춘다(**5차 뒤:** 이 말은 줄보다 셌다. 동기화가 보는 것은 받은 파일이 아니라 그 session의 main transcript이고, main의 파일이 없으면 아무것도 하지 않는다: Reference 분석의 동-61의 (ㄷ). Codex CLI의 R5-M1). hook token이 정해져 있으면 두 경로가 그 guard도 지난다. 그 구현을 읽고 5.2에 넣었다(`server/routes/hooks.js:2540–2865`). 덧붙이는 함수가 든 module은 읽지 않았다고 적었다. 받은 transcript가 놓이는 곳은 피-6의 줄이 기대는 서술이어서 빼지 않았다 | RA 5.2, 5.5 "권한과 범위", 5.7, 5.8의 피-6. GAP의 E의 표. ADR 1. 갈래의 표 B46–B48, 흐름과 단언의 표 F21·F22 |
| Codex CLI M9(3차에 열려 있다), Claude reviewer N4의 (a) | 뺐다 | task 진행의 수, 상한, 출처의 표시(`mixed`)를 적은 문장을 뺐다. 남긴 것은 그 값이 transcript와 저장된 event에서 온다는 갈래와, "수를 세는 방식, 상한, 출처의 표시는 여기서 더 분석하지 않았다"는 말이다. 관찰을 만드는 자리(`server/lib/task-progress.js`의 59–934)는 읽지 않은 범위로 두었다. 2차에 고쳐 reviewer가 맞다고 본 문장 가운데 workflow의 label, Sessions 화면의 filter, test 둘의 꼴도 기대는 줄이 없어 같은 꼴로 줄였다 | RA 5.3, 5.4 (다)와 (아), 5.5의 "test", 5.7. 기대는 줄의 목록, 갈래의 표 B24 |
| Codex CLI R3-M1, Claude reviewer N4의 (b) | 뺐다 | "다른 기계의 hook이 보낸 session은 `source`로 걸러지지 않는다"와 그 둘레의 문장을 뺐다. 남긴 것은 대상을 저장된 소유 표시와 provider로 거르는 질의가 정하고 그 표시는 session을 만든 길이 정한다는 말, 저마다 어떻게 걸리는가를 이 문서가 적지 않는다는 말, P2-012가 읽을 자리다. 새로 만드는 session의 소유 표시를 정하는 줄을 읽어 5.2에 넣고 5.4 (가)에 적었다(`server/routes/hooks.js:274–301`) | RA 5.2, 5.4 (가)와 (라), 5.7, 5.9의 P2-012 줄. 이 README의 "이웃의 확인"의 끝 줄. 훑기의 두 줄 |
| Codex CLI R3-M2 | 뺐다 | "뒤에 rollout이 생기면 그 행들을 지우고 rollout에서 다시 만든다"와 "test가 이 처리를 단언한다"를 뺐다. 남긴 것은 그 일이 어떻게 되는가를 여기서 더 분석하지 않았다는 말, 지우는 helper의 정의가 읽은 범위에 있다는 말, 그것을 부르는 자리와 그 회귀 test는 읽지 않았고 P2-003이 읽는다는 말이다. reviewer가 따로 읽어 맞다고 본 내용을 이 문서는 적지 않는다. 값이 오는 곳 넷의 구분은 그대로다 | RA 5.4 (자), 5.7, 5.9의 P2-003 줄. 흐름과 단언의 표 F20. 이 README의 S-66 |
| Codex CLI R3-M3 | 고쳐 적었다 | 오류가 끝에 있는가를 판정하는 함수가 돌려주는 값을 갈래마다 적었다: 시각이 있는 오류가 없으면 거짓, 그런 오류가 있고 마지막 turn의 시각이 없으면 참, 둘 다 있으면 시각의 비교다. 판정과 저장된 상태를 바꾸는 조건을 갈라 적었다: 그 함수의 이름을 server와 scripts의 source에서 검색해 부르는 자리 다섯을 읽고 자리마다의 조건을 적었다. 참-11의 줄이 기대는 서술이어서 빼지 않았다 | RA 5.4 (라)의 표, (나)의 `SessionEnd` 줄. 갈래의 표 B26, 흐름과 단언의 표 F08. 훑기의 한 줄. 이 README의 S-39 |
| Codex CLI M12(3차에 열려 있다) | — | 글의 부분은 3차에서 그 reviewer가 닫혔다고 적었다. registry에 적는 부분은 이 회차의 것이 아니다(아래) | — |
| Codex CLI R2-L2, Claude reviewer L9와 N3(3차에 열려 있다) | — | 이 회차에 하지 않는다(아래) | — |
| Claude reviewer 관찰 E | 고쳐 적었다 | "다른 기계의 자료가 들어오는 경우는 넷"을 "자료가 들어오는 경우는 넷이고 뒤의 셋이 다른 기계의 자료가 들어오는 경우"로 고쳤다 | RA 5.5 "권한과 범위", 5.8의 피-6. GAP의 E의 표. ADR 1 |
| Claude reviewer 관찰 F | 고쳐 적었다 | Codex의 hook의 prompt 갈래가 session의 이름이 비었거나 기본 이름이면 그 이름도 prompt로 바꾼다는 것과, 그것이 payload에서 온 값이라는 것을 적었다 | RA 5.4 (자) |
| Claude reviewer 관찰 G | — | CI의 상태에 대한 것이다. 작성 agent가 할 일이 아니다 | — |

두 reviewer가 같은 점을 다른 심각도로 냈다: R3-M1(medium)과 N4의 (b)(low), M9의 남은 부분(medium)과 N4의 (a)(low). 장부는 둘을 합치지 않고 저마다의 심각도로 적으며 `same_point`로 잇는다.

**5절 전체에 한 것.** 지적된 문장만이 아니라 Reference 분석 5.3–5.5의 문장마다 "바꾸는 방법 (3차 뒤)"의 1–4를 했다. 표 셋이 그 기록이다.

- [`load_bearing.tsv`](load_bearing.tsv): `6a24eab`의 5.3–5.5의 문장마다(sweep.py와 같은 방식으로 자른 문장이고 id도 같은 꼴이다) 한 일과 그 문장에 기대는 줄을 적는다.

**기대는 줄의 목록: 550문장. 그대로 두었다 202, 고쳐 적어 남겼다 229, 한 곳으로 모았다 20, 뺐다 33, "더 분석하지 않았다"로 줄였다 66.**

"그대로 두었다" 202 가운데 89는 E의 동작을 적은 문장이 아니다(제목과 머리말 14, 표의 머리 칸 39, 5.3의 이름과 위치의 칸 36). 그래서 E의 동작을 적은 문장으로 그대로 남은 것은 113이다: 그 가운데 51은 5.4 (자)의 공식 hook 문서와의 대조표의 칸이고 [요약]의 표시를 그대로 두었다. "뺐다"와 "줄였다"의 99에는 기대는 줄이 "없다"로 적혀 있다. 지금의 5.3–5.5는 같은 방식으로 자르면 688문장이고 그 가운데 485가 `6a24eab`에 없던 글자다: 고쳐 적은 문장과 새로 적은 문장이다.

- [`branches.tsv`](branches.tsv): 규칙이나 조건을 적은 문장마다 함수와 읽은 범위, 그 범위에서 본 갈래, 문장이 적은 갈래, 적지 않는다고 밝힌 갈래를 적는다.

**갈래의 표: 51줄. 고치기 전의 문장에 알리지 않고 빠진 갈래가 있던 것 39, 없던 것 10, 새 문장인 것 2. 작성 쪽의 재확인에서 더 고친 것 26.**

- [`flows.tsv`](flows.tsv): 흐름이나 test의 단언을 적은 문장마다 읽은 호출 자리와 단언의 줄을 적는다.

**흐름과 단언의 표: 31줄. 인용을 부르는 자리로 옮긴 것 5, 부르는 자리를 더한 것 10, 그대로인 것 9, 뺀 것 7.**

`checks.py`의 11이 이 세 표의 꼴과 위 세 줄의 수를 본다. 표의 내용이 E의 source와 맞는지는 보지 않는다.

**작성 쪽의 재확인.** 고쳐 적은 5.3–5.5를 구역 다섯으로 나누고, 구역마다 그 글과 clone만 받은 읽는 agent 하나가 글과 source가 어긋나는 곳을 적어 냈다. 낸 것은 쉰일곱 곳이다(구역마다 11, 9, 12, 17, 8). 작성 agent가 그 하나하나를 source에서 다시 읽은 뒤 Reference 분석을 고쳤다. 고친 것은 갈래의 표의 끝 열과 흐름과 단언의 표의 "덧붙임" 칸에 있다. 이것은 작성 agent가 띄운 agent의 읽기다: **작성 쪽의 검증이고 독립 리뷰가 아니다.** 이 일이 보인 것이 하나 있다: 갈래를 세어 고쳐 적은 뒤의 글에서도 어긋난 곳이 쉰 넘게 나왔다. 재확인이 낸 것에는 이런 꼴이 있었다: 값이 "있으면"으로 적은 조건이 실제로는 정해 둔 값일 때인 것, 대상을 넓게 적었는데 실제로는 질의가 돌려준 것에 한정되는 것, 정의를 인용하고 부르는 자리를 적지 않은 것, E의 머리말이나 주석이 적은 것을 code가 하는 일로 적은 것.

**5.8과 5.9에서 달라진 것.** 판정 열의 낱말과 수는 달라지지 않았다. 다시 셌다: E의 생각 25개 가운데 채택 0, 바꿔서 채택 1, 채택하지 않음 7, 대응하는 결정 없음 6, 갈림 11. 합 105 = 13 + 11 + 38 + 25 + 18. task의 표는 열여섯 그대로다. "AEOS의 근거와 다른 점" 칸에서 E에 대한 말을 고친 줄은 일곱이다(참-5, 참-9, 참-13, 참-15, 참-18, 피-6, 피-7). 판정이 기댈 곳을 잃은 줄은 없다고 작성 agent는 본다. 근거의 말이 달라진 것은 이렇다.

| 줄 | 달라진 말 | 판정이 기대는 것 |
|---|---|---|
| 참-5, 5.9의 P3-003 | "다시 뜰 때 맞춰 보는 것 셋"을 "dashboard가 뜰 때의 둘과 Codex 수집의 sweep마다의 하나"로 적었다 | 그대로다: 늦게 온 event가 끝난 session을 되살리는 규칙 |
| 참-9 | "여러 writer가 같은 bucket에 쓴다"를 "같은 식으로 쓰는 자리가 여럿이다"로 적고, 그 가운데 한 자리에서는 E가 같은 bucket에 겹쳐 쓰지 않게 한다는 것을 더했다. "E 자신의 수리용 writer"는 "E의 주석이 수리용이라고 적은 writer"로 낮췄다(부르는 자리를 읽지 않았다). **4차 뒤:** 이 줄이 적은 "한 자리에서는 E가 같은 bucket에 겹쳐 쓰지 않게 한다"는 읽은 줄보다 센 말이었고 자리의 수도 틀렸다(Codex CLI의 R4-M1, Claude reviewer의 N6). 지금의 글은 아래 "4차 뒤에 고친 것"에 있다 | "E는 값마다 writer를 하나로 두지 않는다"가 조금 좁아졌다: 읽은 범위에서 쓰는 자리가 둘 이상이라는 것은 그대로이고, E가 한 자리에서 겹침을 막는다는 것이 더해졌다 |
| 참-13 | probe가 둘이고 엄격함이 다르다는 말을 "읽지 못한 process를 다루는 것이 다르다. 덜 엄격한 쪽을 쓰게 되는 호출은 읽은 범위에서 보지 못했다"로 적었다 | 그대로다: 세 값과 "알 수 없으면 바꾸지 않는다" |
| 참-15 | "관리용 시각"을 "행의 `updated_at`"으로 적었다 | 그대로다 |
| 참-18 | "E의 값 가운데 여럿이 (b)에서 온다"와 그 예를 "token에서 온 것과 workflow의 값은 (b)에서 온다"로 좁혀 적었다(5.4 (바)와 (다)가 적는 것까지다). **4차 뒤:** 좁혀 적은 그 말도 읽은 것보다 넓었다(Codex CLI의 R4-M2): 집계가 읽는 table에 쓰는 길이 여럿이다. 지금의 글은 길마다 갈라 적는다(아래 "4차 뒤에 고친 것") | 그대로다: 요구사항과 UI 명세에 그 화면들이 없다 |
| 피-6 | 자료가 들어오는 경우 넷 가운데 뒤의 셋이 다른 기계의 것이라고 적었다. 전용 경로는 묶음을 DB에 쓰고 transcript의 조각을 받는 기계의 파일에 덧붙인다고 적었다. SSH의 길은 E의 머리말이 원격의 파일을 자기 쪽에 복사한다고 적는다는 것을 더했다. transcript를 다른 기계로 옮겨 놓는 것을 가져오지 않는다는 말을 더했다(피-2, 피-4와 같은 규칙) | 그대로다: 사용자·역할·장비의 신원 없이 공유 token으로 막는 접근 통제 |
| 피-7 | 권한 mode를 풀어 적던 말("편집을 묻지 않고 받는 mode", "권한 확인을 통째로 끄는 값")을 E의 code가 쓰는 값의 이름으로 바꾸고, 그 값들의 CLI에서의 뜻은 확인하지 않았다고 적었다 | 조금 좁아졌다: `-p`와 stream-json으로 띄운다는 것은 그대로이고(인자를 만드는 함수와 띄우는 자리를 읽었다), "느슨한 기본 권한 mode"는 E의 code가 기본으로 넣는 값의 이름까지다 |

**이 README의 앞선 표에 붙인 말.** 문장 재확인 표의 서른한 줄에 **3차 뒤:** 를, "2차 뒤에 고친 것"의 M4와 M9의 줄과 "이웃의 확인"의 끝 줄에 같은 표시를 붙였다. "더 읽은 것"에 3차 뒤의 줄을 더했다.

### 훑기와 대조의 결과 (3차 뒤)

**"줄로 받쳐진다"는 작성 agent의 읽기이고 검증이 아니다.** 3차의 새 지적 셋 가운데 둘이 그 결과가 붙은 문장이었다. [`sweep.py`](sweep.py)의 머리와 [`sweep_results.tsv`](sweep_results.tsv)의 첫 줄에 그렇게 적었다. 그 결과가 뜻하는 것은 "작성 agent가 그 문장을 그 줄과 나란히 읽고 맞다고 보았다"까지다.

목록은 이제 셋이다: `857d687`([`sweep_list_857d687.tsv`](sweep_list_857d687.tsv)), `6a24eab`([`sweep_list_6a24eab.tsv`](sweep_list_6a24eab.tsv)), 이 README를 담은 commit 직전의 tree([`sweep_list_final.tsv`](sweep_list_final.tsv)). 검사의 출력은 [`sweep_check_output.txt`](sweep_check_output.txt)다.

| 목록 | 뽑은 문장 | E에 대한 문장 | 줄로 받쳐진다 | 한정하는 꼴이다 | 지금의 글에 없다 | E에 대한 문장이 아닌 것 |
|---|---|---|---|---|---|---|
| `857d687` | 714 | 294 | 60 | 26 | 208 | 420 |
| `6a24eab` | 760 | 260 | 93 | 46 | 121 | 500 |
| 이 commit 직전의 tree | 955 | 344 | 231 | 113 | 0 | 611 |

앞의 표("훑기와 대조의 결과")의 두 줄은 2차 뒤의 수다. 같은 `857d687`의 줄이 위에서 다른 것은 결과를 고쳤기 때문이다. 고친 방법은 이렇다.

- **지금의 글에 없는 문장.** `857d687`이나 `6a24eab`의 목록에 있고 지금의 tree에 그 글자 그대로 없는 E에 대한 문장은, 전에 적은 결과가 무엇이었든 "지금의 글에 없다"로 고쳤다(결과 파일의 `R`. 2차 뒤에는 이 표시를 "뺐다"의 둘에만 썼고, 고쳐 적은 문장은 "한정하는 꼴이다"에 넣었다: 그래서 앞의 표의 `857d687`의 줄에는 "한정하는 꼴이다"가 많았다). 근거 칸에는 그 문장이 어떻게 되었는가를 적었다: 5.3–5.5의 문장은 기대는 줄의 목록이 적은 것(뺐다, 줄였다, 고쳐 적었다, 모았다)을 옮겼다. 없어진 문장에 "줄로 받쳐진다"를 남겨 두지 않으려는 것이다.
- **reviewer가 틀렸다고 보인 줄.** RA-76807711과 EV-4e99ff3b(R3-M1, N4의 (b)), RA-997db9ff(R3-M3)는 "줄로 받쳐진다"였다. 셋 다 지금의 글에 없는 문장이고, 근거 칸에 그 결과가 틀렸다는 것과 지적의 id를 적었다. EV-c1cb51de(M9, N4의 (a))는 이 README의 "2차 뒤에 고친 것"에 남아 있는 2차 때의 기록이다: "줄로 받쳐진다"를 거두고 "한정하는 꼴이다"로 옮겼으며, 근거 칸에 그 서술이 인용한 줄보다 넓었다는 것을 적었다.
- **지금의 글에 새로 생긴 문장.** 새로 뽑힌 문장마다 작성 agent가 결과를 적었다. "줄로 받쳐진다"로 적은 것은 그 문장이나 그 문장이 든 문단이 인용한 줄을 3차 수정에서 읽은 것이다(갈래의 표와 흐름과 단언의 표에 그 문장의 줄이 있거나, 재확인에서 읽었다). 근거 칸이 표의 줄 번호를 들면 그 줄의 함수와 범위를 대괄호 안에 함께 적었다. "더 분석하지 않았다"의 꼴과 "읽은 범위에서", "E의 주석은"으로 한정한 문장은 "한정하는 꼴이다"다.
- **글자가 달라지지 않은 문장.** 지금의 tree의 "줄로 받쳐진다" 가운데 93은 2차 뒤에 적은 결과를 그대로 둔 것이다(`6a24eab`의 줄의 93이 그것이다). 그 가운데 Reference 분석 5.3–5.5의 11은 3차의 문장마다의 점검에서 "그대로 두었다"로 적은 문장이다. 나머지 82(5.6과 5.8의 줄, 차이 분석 6절, ADR-039, 이 README의 문장)는 3차에서 그 줄을 문장 옆에 놓고 다시 읽은 것이 아니다: 2차 때의 읽기 그대로다.
- **문장 재확인 표의 앞선 문장.** 그 표에서 **3차 뒤:** 를 붙인 줄의 앞선 문장 가운데 "줄로 받쳐진다"였던 13은 "한정하는 꼴이다"로 옮겼다(근거 칸: 앞선 회차에 적은 말이고 같은 칸의 "3차 뒤"가 지금의 글을 적는다). 그 줄들에 마침표를 붙여 말을 이었으므로 칸의 끝 문장 8개는 id가 달라졌다: 앞의 id는 "지금의 글에 없다"로 두고 근거 칸에 지금의 id를 적었다.

**인용과 읽은 범위.** [`cite_ranges.py`](cite_ranges.py)는 이제 갈래의 표와 흐름과 단언의 표의 인용도 본다. `파일:줄`의 꼴로 적은 인용 1039개(Reference 분석 366, 이 README 2, 훑기의 결과 파일 506, 갈래의 표 108, 흐름과 단언의 표 57) 가운데 Reference 분석 5.2가 읽었다고 적은 범위 밖의 것은 **0**이다. 출력은 [`cite_ranges_output.txt`](cite_ranges_output.txt)다. 3차 수정에서 5.2에 더한 범위는 위 "더 읽은 것"의 끝 줄들에 있다. 이 대조가 보는 것은 전과 같다: 인용이 적어 둔 범위 안이라는 것뿐이고, 그 줄에 그 내용이 있는지는 보지 않는다.

### 이 방법이 보장하지 못하는 것 (3차 뒤)

"바꾸는 방법 (3차 뒤)"의 5다. 네 번째 수정의 결과가 맞다는 보장은 아래의 어느 것에서도 나오지 않는다.

1. **갈래를 세고 문장과 견준 것은 작성 agent다.** 갈래의 표의 "그 범위에서 본 갈래" 칸은 작성 agent가 그 함수를 읽고 적은 것이다. script는 E의 clone을 열지 않는다. 표의 꼴과 수를 볼 뿐이다. 갈래를 잘못 세었으면 문장도 표도 함께 틀리고 어느 검사도 그것을 잡지 않는다.
2. **재확인이 그것을 보였다.** 갈래마다 읽어 고쳐 적은 글에서 읽는 agent들이 어긋난 곳을 쉰일곱 곳 냈다. 그것을 고친 뒤의 글을 다시 재확인하지 않았다. 남은 글에 같은 꼴의 어긋남이 더 있을 수 있다. 독립 reviewer가 표본을 보면 새 지적이 나올 수 있다.
3. **센 것은 인용한 범위 안의 갈래다.** 그 함수가 부르는 다른 함수의 안, 그 함수를 부르는 쪽의 조건, 같은 일을 하는 다른 길은 그 범위에 적은 만큼만 읽었다. Reference 분석이 "읽지 않았다"고 적은 함수가 여럿이다(5.7). "읽은 범위에서 보지 못했다"는 E에 그것이 없다는 뜻이 아니다.
4. **"기대는 줄"은 작성 agent의 판단이다.** 어느 문장이 어느 판정의 근거인가를 잘못 보았으면, 남겨야 할 서술을 줄였거나 줄여도 되는 서술을 남긴 것이다. 줄인 것에 대해 이 문서는 아무것도 주장하지 않는다: 그 주제에서 시작하는 task는 이 문서가 아니라 E의 파일을 읽어야 한다.
5. **기대는 줄의 목록은 `6a24eab`의 문장을 센다.** 지금의 글에서 새로 적은 문장은 갈래의 표와 흐름과 단언의 표에 줄이 있는 만큼만 따로 기록되어 있다. 5.6–5.9, 차이 분석 6절, ADR-039의 그 절은 5.4와 5.5를 다시 적는 글이고, 그 둘이 맞는지는 작성 agent가 읽어 맞췄다.
6. **훑기의 결과는 분류다.** "줄로 받쳐진다"는 작성 agent의 읽기다. 훑기는 낱말이 든 문장만 뽑으므로 그 낱말이 없는 틀린 문장은 뽑히지 않는다(3차의 지적 가운데 셋이 그랬다).
7. **실행하지 않았다.** E를 띄우지 않았고 E의 test를 돌리지 않았다. 문장은 모두 code를 읽은 것이다. provider가 무엇을 내는지는 어느 것도 확인하지 않았다.
8. **빼는 것으로 닫으려 한 지적이 있다.** M9의 남은 부분, R3-M1, R3-M2, N4는 reviewer가 적은 수정 대신 그 서술을 뺐다. reviewer가 그것을 받아들이지 않으면 그 지적은 열린 채다.

### 이 회차에 하지 않는 것 (3차 뒤)

3차 뒤에도 같다: Codex CLI의 M12 가운데 registry에 적는 부분, Codex CLI의 R2-L2, Claude reviewer의 L9와 N3는 네 번째 수정에 넣지 않았다(조정 agent의 결정). 네 지적은 3차에서 reviewer가 열어 둔 그대로이고 장부의 `remaining`도 그대로다. `checks.py`의 금지 경로 목록은 이 회차에도 바꾸지 않았다.

## 독립 리뷰 4차 뒤: 다섯 번째 수정에 들어가는 까닭 (ADR-035 결정 7)

2026-12-25에 더했다. **이 절을 담은 commit은 고치는 commit들보다 앞이다**: 이 절을 쓸 때 Reference 분석, 차이 분석, ADR-039, task catalog는 4차가 본 `720a888` 그대로다. 이 절이 더한 문장의 훑기 결과는 [`sweep_results.tsv`](sweep_results.tsv)에 함께 넣었고, 이 README의 수를 적은 표와 저장해 둔 목록·출력은 고친 뒤의 증거 commit에서 다시 만든다.

4차는 `720a888`을 보았고 판정이 다시 갈렸다: Codex CLI는 FAIL, Claude reviewer는 PASS다. 지적과 상태는 장부([`review_findings.json`](review_findings.json))에 reviewer가 준 그대로 적는다(고친 뒤의 증거 commit에서). 이번이 다섯 번째 수정이다(첫 판, 1차 뒤, 2차 뒤, 3차 뒤, 4차 뒤). 3차 뒤에 빼는 것으로 답한 지적 셋(M9의 남은 부분, R3-M1, R3-M2와 Claude reviewer의 N4)은 두 reviewer가 닫았다. 새 지적은 Codex CLI가 medium 둘(R4-M1, R4-M2)과 low 셋(R4-L1, R4-L2, R4-L3), Claude reviewer가 low 셋(N5, N6, N7)이다. N6은 R4-M1과 같은 점이고 심각도가 다르다: 장부에는 둘 다 적는다.

### 무엇이 되풀이되었는가 (4차)

네 번째 수정이 E에 대해 읽은 줄보다 센 문장을 다시 만들었고, 3차 뒤에 둔 방법(기대는 줄의 목록, 갈래의 표, 흐름과 단언의 표)은 그것을 잡지 못했다. medium인 두 지적의 문장이 언제 쓰였고 3차 뒤의 방법이 그 문장에 무엇을 냈는지를 `git log -S`와 표 셋으로 대어 보았다.

| 지적 | 문장 | 쓴 때 | 3차 뒤의 방법이 그 문장에 낸 것 |
|---|---|---|---|
| Codex CLI R4-M1, Claude reviewer N6 | Reference 분석 5.4 (바)의 "E가 한 일로 읽은 범위에서 본 것은 둘이다: 식을 바꾼 것, 그리고 이 한 자리에서 scan이 같은 bucket에 쓰지 않게 한 것", 그것을 옮겨 적은 5.5 "정합성", 5.8의 참-9, 차이 분석 6절의 관측 줄 | 3차 뒤의 수정(`f5c2ad6`). 작성 쪽의 재확인에서 고친 문장이다 | 기대는 줄의 목록은 "고쳐 적어 남겼다"(RA-6d7b13ce: 덧붙임 칸에 "재확인에서 고쳤다")였다. 갈래의 표 B35는 bucket에 쓰는 식의 갈래를 "모두"로 적었고, 끝 열에 이 문장을 재확인의 수정으로 적었다. 훑기는 셋을 "줄로 받쳐진다"로 적었다(RA-70fec02d, RA-0d4906f4, 이 README의 EV-f3af7465). 인용은 범위 안이었다. 인용한 줄은 건너뛰어야 한다는 주석과, model의 목록을 만들어 scan에 넘기는 호출이다. 건너뛰는 일 자체는 scan의 본문이 하고, 같은 문단이 그 본문을 읽지 않았다고 적고 있었다. 넘기는 자리는 읽은 범위에 하나 더 있었다 |
| Codex CLI R4-M2 | 5.8의 참-18의 "E의 값 가운데 token에서 온 것과 workflow의 값은 (b)에서 온다", 이 README의 backlog 후보의 같은 말, 5.4 (라)의 알림 줄의 "token은 (b)" | 앞의 둘은 3차 뒤의 수정(`f5c2ad6`과 `720a888`)에서 "여럿이 (b)에서 온다"를 좁혀 적은 것이다. 알림 줄의 말은 1차 뒤의 수정(`7ffbef0`)의 것이다 | 참-18의 줄과 후보의 문장은 기대는 줄의 목록의 대상이 아니었다(그 목록은 5.3–5.5의 문장을 센다). 훑기는 후보의 문장을 "줄로 받쳐진다"로 적었다(EV-09f98003: 근거 칸은 Claude Code의 transcript를 읽는 줄과 workflow 수집의 머리말이다). 분석 집계가 읽는 것은 사용량 table의 합이고, 5.4 (바)의 첫 문단은 그 table에 쓰는 길이 여럿이라고 이미 적고 있었다 |

두 문장 모두 3차 뒤의 수정이 쓴 것이다. 표의 넷째 칸에서 E의 줄이 무엇을 하는지에 대한 말 가운데 scan의 본문에 대한 것은 두 reviewer의 보고서가 적은 것을 옮긴 것이다: 작성 agent는 이 절을 쓴 뒤에 그 줄을 읽고, 읽은 것은 고친 뒤의 절에 적는다.

### 작성 agent가 보는 원인 (4차)

두 reviewer가 원인을 적어 주었다(읽은 자리의 동작 하나로 그보다 넓은 끝에서 끝까지의 결론을 세운다. 가르는 줄이 읽지 않은 callee에 있는 주장이 아래로 옮겨 적히면서 한정하는 말을 잃는다). 맞다. 아래는 그 말을 되풀이한 것이 아니라, 작성 agent가 자기가 한 일에 대어 본 것이다.

- **(가) 3차 뒤의 방법은 "그 줄이 있는가"를 물었고 "그 효과가 어디서 나는가"를 묻지 않았다.** 갈래의 표는 인용한 함수의 갈래를 세고, 흐름과 단언의 표는 부르는 자리가 있는지를 본다. 둘 다 인용한 줄에 그 동작이 실제로 있으면 지난다. R4-M1의 문장이 인용한 줄에는 주석과 호출이 실제로 있다. 그 문장이 말한 것은 호출이 아니라 호출된 쪽이 하는 일(쓰지 않게 한다)이었다. 방법의 4("범위 밖의 줄에 기대는 문장은 읽거나 뺀다")는 인용이 범위 밖인 문장에 댔고, 인용은 범위 안인데 효과가 범위 밖에서 나는 문장에는 대지 않았다.
- **(나) 그 문장은 재확인이 만든 것이다.** 재확인의 읽는 agent가 "E가 고친 것은 writer의 수가 아니라 식이다"가 틀렸다고 냈다(scan에 건너뛸 목록을 넘기는 자리가 있다). 작성 agent는 그 문장을 빼고 같은 줄에서 반대쪽으로 센 문장을 적었다. 어긋남을 고친 문장에는 방법의 1–4를 다시 대지 않았다: 3차 뒤의 "보장하지 못하는 것"의 2가 적은 그대로다. 같은 문단에 "그 둘의 code는 읽지 않았다"가 있었는데도 그 둘 가운데 하나의 효과를 적었다.
- **(다) "한 자리"는 세지 않고 적은 수다.** scan을 부르는 자리를 이름으로 검색하지 않았다. 둘째 자리(원격 transcript의 동기화)는 M4를 고치면서 읽은 범위 안에 있었고, 흐름과 단언의 표는 `processEvent`를 부르는 자리가 둘이라고 적고 있었다. 자리의 수를 적는 문장에 대한 기록이 없었다.
- **(라) 옮겨 적은 글은 문장마다 견주지 않았다.** 5.5, 5.8, 차이 분석 6절, ADR-039의 그 절, 이 README는 5.4를 다시 적는 글이고, 3차 뒤에는 "작성 agent가 읽어 맞췄다"("보장하지 못하는 것"의 5). 5.4의 문장에 붙어 있던 "읽은 범위에서 본 것은"이 5.5와 참-9와 차이 분석의 줄에서는 E가 하는 일로 적혔다. 방법이 문장에서 시작해 위로 올라갔기 때문에, 결론이 5.4의 어느 문장의 어느 한정까지를 지니는가는 어느 표에도 없었다.
- **(마) (b)를 값에 붙였다.** (b)는 E가 CLI의 파일이나 process 목록을 읽는 일에 대한 표시다. 작성 agent는 그것을 값의 이름표로 썼고("token은 (b)"), 그래서 그 값이 여러 길이 쓰는 table을 거쳐 집계에 이르러도 표시가 따라갔다. 3차 뒤에 "여럿이"를 "token에서 온 것과 workflow의 값"으로 좁힌 것은 낱말을 좁힌 것이고, 집계가 무엇을 읽는지를 다시 본 것이 아니었다.
- **(바) 판정의 줄만을 이 분석을 쓰는 쪽으로 보았다.** 기대는 줄이 없으면 줄였다. 지시 35 §3의 관점 열도 이 분석을 쓰는 쪽인데, 그 가운데 "동시성"이 비었고(N5), 관점 열로 분석했다고 적은 두 문장은 그대로 남았다. 문서가 자기에 대해 한 말(5.7의 "주석과 code가 다른 자리에서는 둘을 다 적었다")도 뺀 뒤에 다시 읽지 않았다(N7).

ADR-035 결정 7의 일곱 원인에 대면 이번에도 "수정이 만든 새 결함"이다: 두 medium의 문장이 모두 3차 뒤의 수정에서 쓰였다. 불명확한 요구사항, 잘못된 설계, 범위의 확대, reviewer 사이의 기준 불일치에 해당한다고 볼 근거는 찾지 못했다. 두 reviewer의 판정이 갈린 것은 같은 문장을 한쪽은 medium으로, 한쪽은 low로 본 데서 왔다(R4-M1과 N6).

### 바꾸는 방법 (4차 뒤)

조정 agent가 방향을 정했다: 문장 전체의 목록을 또 만들지 않고, 결론에서 바깥으로 나아가며, 결론마다 두 가지를 묻는다. 세부는 작성 agent가 아래와 같이 정했다.

1. **새 목록을 만들지 않는다.** 3차 뒤의 표 셋은 그 회차의 기록으로 두고, reviewer가 든 줄(갈래의 표 B22, B31, B35와 기대는 줄의 목록의 두 줄)만 고친다.
2. **결론의 표 하나를 둔다**(이 directory의 `conclusions.tsv`: 고친 뒤의 증거 commit에 담는다). 줄의 단위는 결론이다: Reference 분석 5.8의 판정의 줄 스물다섯, 5.5의 항, 차이 분석 6절의 줄, ADR-039 "Reference E의 추가"의 항과 4항의 표의 줄, backlog 후보 셋. 결론마다 그것이 E에 대해 말하는 것을 적고 두 가지를 묻는다.
   - **첫째 물음: 인용한 줄이 그 효과를 보이는가.** 답은 넷 가운데 하나로 적는다. *효과*(그 일을 하는 줄을 읽었다), *넘긴 인자*(부르는 줄을 읽었고 그 일은 읽지 않은 callee나 보내는 쪽이 한다), *주석이나 머리말의 말*(E가 그렇게 적는다), *여러 writer의 하나*(같은 값에 쓰는 다른 길이 있다). "읽은 범위에서 보지 못했다"는 꼴의 결론은 그 범위를 적는다.
   - **둘째 물음: 아래로 옮겨 적은 자리마다 5.4의 문장이 지닌 한정과 자리의 수가 그대로인가.** 옮겨 적은 자리는 5.5, 5.6, 5.8, 5.9, 차이 분석 6절, ADR-039의 그 절, backlog 후보, 이 README다. 한정을 잃었다고 보는 기준: 그 말이 빠져서 옮겨 적은 문장이 더 세게나 더 넓게 읽히는 것이다(누가 그렇게 적는가, "읽은 범위에서", 조건, 자리의 수). 요약이어서 줄어든 것은 세지 않는다. 자리의 수를 적는 문장은 그 이름을 server와 scripts의 source에서 검색해 세고 표에 적는다.
3. **읽을 것인가 좁힐 것인가.** 가르는 줄을 읽지 않은 결론은 그 줄을 읽거나, 보인 만큼으로 좁힌다. 읽는 쪽을 고르는 것은 두 조건이 함께일 때다: 판정의 줄의 이름이나 근거, ADR-039의 표의 줄, backlog 후보가 그 효과를 말하고 있어서 의도로 좁히면 그 줄이 말하는 것이 달라진다. 그리고 가르는 줄이 함수 하나나 문장 하나로 끝난다. 그 밖에는 좁힌다. 읽을 때는 그 줄만 읽고, 5.2에 범위와 "5차 수정에서 읽었다"를 적으며, 그 함수가 다시 부르는 함수는 읽지 않았다고 적는다. R4-M1의 scan에 대해서는 읽는 쪽을 골랐다: 판정(참-9)은 그것에 기대지 않으나, 두 reviewer가 그 본문을 읽고 같은 것을 적었고(model로 거른다, bucket의 key보다 거칠다), 한 값을 여러 출처가 쓸 때의 규칙을 볼 task(P2-013)에 쓸모가 있는 것은 "막는다"가 아니라 그 한계다.
4. **(b)는 읽는 일에 붙인다.** E가 CLI의 파일이나 process 목록을 읽는 줄을 이 문서가 본 자리에만 붙인다. 저장된 table을 읽는 집계와, 다른 기계가 보낸 값처럼 어디서 왔는지를 읽은 범위로 말할 수 없는 것은 그 table과 거기에 쓰는 길로 적는다. 공식 출처로만 채우고 채울 수 없는 값은 UNSUPPORTED라는 요구는 그대로다.
5. **이번에 고쳐 적는 문장에도 같은 두 물음을 댄다.** (나)의 되풀이를 막으려는 것이다. 고친 문장이 든 결론의 줄에 고친 뒤의 답을 적는다.
6. **지시가 든 관점과 문서가 자기에 대해 한 말.** 5.5의 "동시성"은 5.2에 이미 있는 줄이 보이는 것만으로 짧게 되살린다. ADR-039의 그 절과 이 README가 "관점 열로 분석했다"고 적은 두 곳은 어느 관점에 분석이 있고 어느 관점을 줄였는지로 고쳐 적는다. 5.7의 문장은 지금의 글에 맞게 고친다.
7. **이 방법이 보장하지 못하는 것**을 고친 뒤에 적는다. 두 reviewer가 든 것 가운데 맞는 것을 "이 방법이 보장하지 못하는 것 (3차 뒤)"에 이어 적는다.

판정의 낱말과 수는 바꾸지 않는다. 고치는 일이 판정의 낱말을 바꾸게 하면 고쳐 쓰지 않고 멈추어 보고한다.

### 4차 뒤에 고친 것

고친 commit은 `4659cf2`(Reference 분석), `92cf431`(차이 분석 6절과 ADR-039 "Reference E의 추가"), `d36678f`(Reference 분석과 차이 분석: 결론의 표를 채우다가 되살린 한정), 그리고 이 README를 담은 commit이다. `d36678f`의 제목은 "한정 넷"이라고 적었으나 고친 자리는 다섯이다(Reference 분석 5.4 (라)의 알림 줄, 5.8의 참-5와 참-15, 5.9의 P3-003 줄, 차이 분석 6절의 Lifecycle 줄): 그 제목의 수는 세지 않고 적은 것이고, commit을 고쳐 쓰지 않으므로 여기에 적는다. task catalog의 문단은 이 회차에도 손대지 않았다. **"고쳤다"는 작성자의 기록이고 닫는 것은 그 reviewer다.**

**결론의 표.** [`conclusions.tsv`](conclusions.tsv)의 줄은 결론이다: Reference 분석 5.8의 판정의 줄 스물다섯(V01–V25), 5.5의 항 열여섯(S01–S16: "권한과 범위"는 머리와 경우 넷으로 갈랐다), 차이 분석 6절의 줄 열둘(G01–G12), ADR-039 "Reference E의 추가"의 항과 4항의 표의 줄 열넷(A01–A14), backlog 후보 셋(K01–K03). 칸은 아홉이다: 번호, 결론의 자리, 그 결론이 E에 대해 말하는 것, 가르는 줄, 4차가 본 글에서 그 줄이 보인 것(첫째 물음의 답), 가르는 줄을 읽었는가, 옮겨 적은 자리의 한정과 자리의 수(둘째 물음의 답), 한 일, 한 일의 내용(그대로 둔 줄에 덧붙일 말이 없으면 "없다"). **두 물음에 답한 것은 작성 agent다.**

**결론의 표: 70줄. 가르는 줄을 읽었다 41, 효과가 읽지 않은 곳에 있었다 23, 읽지 않았다고 적혀 있었다 2, 해당 없음 4. 한 일: 그대로 두었다 39, 읽었다 9, 좁혔다 8, 읽고 좁혔다 7, 한정을 되살렸다 6, 항을 되살렸다 1.**

**효과가 읽지 않은 곳에 있던 결론 23 가운데: 읽었다 8, 읽고 좁혔다 7, 좁혔다 8.**

- "효과가 읽지 않은 곳에 있었다"는 4차가 본 글(`720a888`)에서 그 결론이 말한 일을 하는 줄이 5.2의 범위 밖이었거나, 부르는 줄만 범위 안이었거나, 여러 writer 가운데 하나만 본 것이었다는 뜻이다. 스물셋은 서로 다른 스물셋이 아니다: 4차가 본 글이 E에 대해 한 말 여덟 가지가 옮겨 적힌 자리들이다(아래 표. 첫 칸은 그때의 말이고 지금의 글이 아니다: 지금의 글은 끝 칸에 있다).
- "읽지 않았다고 적혀 있었다"의 둘은 그 글이 이미 머리말의 말로 한정하고 있던 것이다(loopback의 기본값, SSH로 끌어오는 길). 앞의 것은 아래로 옮겨 적은 자리들이 사실로 적고 있어서 읽었고(한 일이 "읽었다"인 아홉 가운데 하나가 이것이고, 나머지 여덟은 위의 스물셋에 든다), 뒤의 것은 그대로 두었다.
- "해당 없음"의 넷은 E에 대한 말이 없는 줄이다(5.5 "동시성"의 빈 항, ADR-039의 그 절의 2·3·6).
- "한정을 되살렸다"의 여섯은 가르는 줄은 읽은 것이었고 옮겨 적으면서 한정이나 조건을 잃은 것이다(V05, V08, V14, S05, G05, A03).

| 4차가 본 글이 E에 대해 한 말 | 그 말을 지닌 결론 | 한 일 | 읽은 줄(5.2에 "5차 수정에서 읽었다"로 넣었다)과 지금의 글 |
|---|---|---|---|
| subagent 파일의 scan이 실시간 writer와 같은 bucket에 쓰지 않게 한다 | V09, S08, G03 | 읽고 좁혔다 | `scripts/import-history.js` 2876–2967. 넘겨받은 목록과 저장된 session의 model에 든 model의 bucket과 model이 없는 bucket을 빼고 나머지를 쓰는 함수에 넘긴다. 거르는 단위가 model이어서 bucket의 key보다 거칠다. 넘기는 자리는 둘이다. 겹쳐 쓰는 일이 없다고는 적지 않는다(R4-M1, N6) |
| hook의 전달이 CLI를 막지 않는다 | V06, G04 | 좁혔다 | 가르는 줄을 읽지 않았다(CLI가 hook의 명령이 끝나기를 기다리는가는 provider의 것이다: P2-002가 본다). "막지 않는다"는 E의 주석의 말로 적고, 줄이 보이는 것(handler가 응답을 기다리지 않고 끝나고 늦어도 2.5초 뒤에 스스로 끝낸다)을 적었다 |
| 받은 payload를 저장한다 | V23, S12, S13, A07 | 읽었다 | `server/db.js` 2075–2080(event를 넣는 문장). 부르는 줄만 범위 안이었다. 글은 그대로이고 인용을 더했다 |
| 기본으로 loopback에만 연다, transcript의 조각을 파일에 덧붙인다, 원격의 묶음에 hook token이 걸린다 | V24, S14, G01, A01 | 읽었다 | `server/index.js` 262–290, `server/lib/remote-transcript.js` 1–14·111–145·151–208. hook token은 설정되어 있을 때 걸린다는 조건을 옮겨 적은 자리에 되살렸다 |
| subagent의 tool 기록과 task의 진행을 CLI의 파일에서 읽는다 | V22, S16, G11, A04 | 읽고 좁혔다 | task의 진행: `server/lib/task-progress.js` 525–600·634–724(파일을 열어 줄마다 읽는다). subagent의 기록: `scripts/import-history.js` 2889–2914(directory를 훑어 파일 이름을 모은다)까지이고, 그 파일의 내용을 읽는 함수는 읽지 않았다고 적었다 |
| 분석 집계의 값 가운데 token에서 온 것은 (b)에서 온다 | V18, K01 | 좁혔다 | 집계가 읽는 것은 사용량 table의 합이고 그 table에 쓰는 길은 여럿이다. 길마다 갈라 적었고 (b)는 transcript를 읽는 길에만 붙였다(R4-M2). 집계의 두 질의(`server/routes/workflows.js` 567–579, 779–786)는 이미 범위 안이었다 |
| 알림 규칙을 사용자가 만들고 webhook으로 전달한다 | V15, A13, K02 | 좁혔다 | 읽은 것은 규칙을 평가하는 module이다. 규칙을 사용자가 정한다는 것은 그 머리말의 말로 적었고, 규칙을 만드는 route와 화면, webhook으로 보내는 module은 읽지 않았다고 적었다 |
| 계산한 금액을 표시 없이 저장하고 보인다 | V10 | 좁혔다 | "표시 없이 낸다"로 좁혔다: 읽은 것은 합과 내역을 돌려주는 줄(`server/routes/pricing.js` 178–206: 178–189를 이번에 더 읽었다)과 사용량 table의 정의다. 저장하는 자리와 화면은 읽지 않았다 |

**좁힌 결론 가운데 글을 고치지 않은 자리가 둘 있다**(A04, A13). ADR-039 "Reference E의 추가" 4의 표의 첫 줄과 5항의 글은 그대로다: 앞의 것은 그 항의 머리가 E가 하는 일의 기준을 Reference 분석 5.4와 5.5로 들고, 뒤의 것은 후보의 이름을 드는 문장이다. 읽은 것과 읽지 않은 것은 Reference 분석과 아래 후보의 글이 적는다. 그 둘이 이것으로 되는지는 reviewer가 본다.

**지적마다 한 일.**

| reviewer와 id | 한 일 | 자리 |
|---|---|---|
| Codex CLI R4-M1(medium), Claude reviewer N6(low). 같은 점이다 | scan의 본문을 읽어 5.2에 넣고, 그것이 보이는 것과 한계를 적었다(위 표의 첫 줄). "한 자리"를 넘기는 자리 둘로 고쳤다(`server/routes/hooks.js` 1581–1599, 2734–2748: 그 이름을 server와 scripts의 source에서 검색해 셌다). 목록을 만들다 예외가 나면 빈 목록이 넘어간다는 것(1594–1596, 2745–2747)과 E의 주석이 적은 적게 세기를 적었다(**5차 뒤:** 이 말은 줄보다 셌다. catch는 목록을 비우지 않고 그때까지의 목록을 그대로 두며, 목록이 비었을 때 model의 이름으로 걸러지는 것은 저장된 model이 있으면 하나이고 없으면 없다: 지금의 글은 Reference 분석의 동-41이다. Codex CLI의 R4-M1의 열린 부분). **"scan이 실시간 writer와 같은 bucket에 쓰는 일이 없다"고는 어디에도 적지 않는다** | Reference 분석 5.2, 5.4 (바), 5.5 "정합성", 5.7, 5.8의 참-9. 차이 분석 6절의 사용량 줄. 이 README의 S-55와 "3차 뒤에 고친 것"의 참-9 줄에 붙인 말. 갈래의 표 B35, 기대는 줄의 목록의 RA-6d7b13ce와 RA-7f404c9e, 훑기의 RA-70fec02d·RA-0d4906f4·EV-f3af7465 |
| Codex CLI R4-M2(medium) | (b)를 값이 아니라 읽는 일에 붙였다(문서 머리 "읽는 법"). 사용량의 값이 들어오는 길을 넷으로 갈라 적었다: Claude Code의 hook의 처리가 transcript에서 읽은 값((b)), Cursor의 hook(payload를 읽지 않은 함수에 넘긴다), 원격의 묶음(보내는 쪽이 어디서 얻는지 말할 수 없다), scan과 workflow 수집과 import. 분석 집계는 그 table의 합을 읽는 것으로 적고 표시를 붙이지 않았다. 알림 줄의 "token은 (b)"를 사용량 table의 지금 값의 합으로 고쳤다(`server/lib/alerts.js` 237–250, `server/db.js` 2500–2508을 읽었다). 공식 출처와 UNSUPPORTED의 요구는 그대로다 | Reference 분석 "읽는 법", 5.2, 5.4 (다)·(라)·(바)·(자)의 Cursor 문단, 5.8의 참-18. 차이 분석 6절의 사용량 줄. 이 README의 분석 화면 후보와 "3차 뒤에 고친 것"의 참-18 줄에 붙인 말. 훑기의 EV-09f98003 |
| Codex CLI R4-L1(low) | 갈래의 표 B22를 다시 적었다: 귀속은 main으로 시작하고, `PreToolUse`의 `Agent`는 새 subagent를 만들어 그 id를 주며, 그 밖의 tool event는 main이 waiting이고 working subagent가 있고 tool이 `Agent`가 아닐 때 그 가운데 가장 깊은 것에 붙고, 그 조건이 아니면 main에 남는다(**5차 뒤:** 앞의 글은 조건 없이 "가장 깊은 working subagent에 붙고"였다. 갈래의 표 B22가 적는 조건을 되살렸다: Codex CLI의 R5-L3. **6차 뒤:** 5차 뒤의 글에는 tool이 `Agent`가 아닐 때라는 조건이 빠져 있었다: 그 지적의 남은 부분이다. 기준은 갈래의 표 B22와 Reference 분석의 동-22다). 범위에 655와 684–724를 넣었다 | 갈래의 표 B22 |
| Codex CLI R4-L2(low) | probe의 문장과 B31에 빠졌던 갈래를 적었다: 동기 판은 조회가 실패로 끝나도 출력이 있으면 그 출력을 쓰고(`server/lib/session-liveness.js` 107–117), 비동기 판은 조건 셋으로 쓸 수 없음을 돌려준다(293–314). **5차 뒤:** 출력을 쓰는 갈래는 Linux가 아닌 OS에서 작업 directory를 묻는 조회가 실패로 끝났을 때의 것이다(Reference 분석의 동-34) | Reference 분석 5.4 (라), 갈래의 표 B31 |
| Codex CLI R4-L3(low) | 훑기의 RA-906f5574를 "한정하는 꼴이다"로 옮기고 근거를 다시 적었다: 그 문장은 [요약]의 말이고, 앞서 근거로 든 E의 줄은 E의 code가 그 field를 읽는다는 것을 받칠 뿐이다 | [`sweep_results.tsv`](sweep_results.tsv) |
| Claude reviewer N5(low) | 5.5 "동시성"을 5.2에 있던 줄이 보이는 것만으로 되살렸다(`processEvent`가 transaction으로 감싼 함수라는 것, 읽기 전용 worker의 module, 응답 뒤에 하는 일 둘). 5.5의 머리에 줄인 관점을 적었다. ADR-039의 읽기 (다)와 이 README의 지시 35 §3의 줄을 어느 관점을 줄였는지로 고쳐 적었다. 소유자에게 묻는 읽기를 더하지 않았다(조정 agent의 결정). §2의 대상 가운데 줄인 것은 되살리지 않았고, 아래 "지시 35의 절과 바꾼 곳"의 §2의 줄에 그것을 적었다 | Reference 분석 5.5의 머리와 "동시성". ADR-039 "Reference E의 추가" 3의 (다). 이 README의 "지시 35의 절과 바꾼 곳" |
| Claude reviewer N7(low) | 5.7의 문장을 지금의 글에 맞게 고쳤다: 동작은 code를 따라 적었고, 주석과 code가 다른 자리를 모두 적은 것이 아니며, 둘을 함께 적은 자리는 그렇게 밝힌 곳뿐이다 | Reference 분석 5.7, "옮기면서 바꾼 것"의 1차 뒤의 기록에 붙인 말 |
| Claude reviewer의 관찰 O1 | 인용한 범위 안의 쓰기 둘을 적었다: 묶음의 경로가 이미 있는 session 행에 저장소 주소를 두는 문장을 부른다는 것(그 문장은 읽지 않았다), 응답 뒤의 동기화가 저장된 transcript 경로를 바꾼다는 것(`server/db.js` 1898을 읽었다) | Reference 분석 5.5 "권한과 범위" |
| 관찰 O2 | 소유자에게 하는 보고의 2항의 그 문장에 말을 붙였다(아래 "보고 일곱 항목") | 이 README |
| 관찰 O3 | [`cite_ranges.py`](cite_ranges.py)가 조사 agent의 열을 빼고 모은 범위 밖에 있는 인용의 수를 따로 낸다(실패가 아니라 알리는 수다). 지금 그 수는 0이다 | `cite_ranges.py`, [`cite_ranges_output.txt`](cite_ranges_output.txt) |
| 관찰 O4 | 작성 agent가 할 일이 없다(`720a888`의 CI에 대한 기록이다) | — |

**판정의 근거가 달라진 줄.** 5.8의 줄 열의 "AEOS의 근거와 다른 점" 칸을 고쳤다. **판정 열의 낱말과 수는 그대로다**(E: 25 = 0 + 1 + 7 + 6 + 11, 합 105 = 13 + 11 + 38 + 25 + 18, task 열여섯). 고친 말에 기대어 정해진 판정이 없다.

| 줄 | 달라진 것 | 판정 |
|---|---|---|
| 참-5 | E가 저장된 상태를 실제에 맞춰 보는 것의 수(둘과 하나)를 "읽은 범위에서 본 것"으로 적었다 | 그대로다(대응하는 결정 없음) |
| 참-6 | 이름의 "CLI를 막지 않는다"가 E의 주석의 말이라는 것과 읽은 줄이 보이는 것을 적었다 | 그대로다(바꿔서 채택) |
| 참-8 | "E의 값의 출처"를 "이 중복 제거가 걸리는 값"으로 적었다 | 그대로다(대응하는 결정 없음) |
| 참-9 | "한 자리에서는 E가 겹쳐 쓰지 않게 한다"를 scan의 본문이 보이는 것과 그 한계로 고쳤다 | 그대로다(대응하는 결정 없음) |
| 참-10 | "채택하지 않는다"가 걸리는 것을 "계산한 금액을 계산한 값이라는 표시 없이 내는 부분"으로 좁혔다(앞의 글은 "저장하고 보이는"이었다) | 그대로다(갈림). 갈림의 근거는 AEOS의 결정 6이다 |
| 참-14 | 조용한 시간의 갈래를 건너뛰는 것이고 다른 갈래는 그대로 걸린다고 적었다 | 그대로다 |
| 참-15 | E에서 읽은 것이 규칙을 평가하는 module이라는 것과 읽지 않은 것을 적었다 | 그대로다 |
| 참-18 | "token에서 온 것과 workflow의 값은 (b)에서 온다"를 길마다 갈라 적었다 | 그대로다(대응하는 결정 없음) |
| 피-4 | subagent의 기록과 task의 진행에 대해 읽은 줄과 읽지 않은 것을 적었다 | 그대로다 |
| 피-6 | hook token이 설정되어 있을 때 걸린다는 조건, loopback의 기본값과 덧붙이는 함수를 읽은 줄을 적었다 | 그대로다 |

### 훑기와 대조의 결과 (4차 뒤)

목록은 이제 넷이다: `857d687`([`sweep_list_857d687.tsv`](sweep_list_857d687.tsv)), `6a24eab`([`sweep_list_6a24eab.tsv`](sweep_list_6a24eab.tsv)), `720a888`([`sweep_list_720a888.tsv`](sweep_list_720a888.tsv)), 이 README를 담은 commit 직전의 tree([`sweep_list_final.tsv`](sweep_list_final.tsv)). 검사의 출력은 [`sweep_check_output.txt`](sweep_check_output.txt)다. 앞의 두 표("훑기와 대조의 결과", "훑기와 대조의 결과 (3차 뒤)")는 그때의 수다. **"줄로 받쳐진다"는 여전히 작성 agent의 읽기이고 검증이 아니다**: 4차의 두 medium이 그 결과가 붙은 문장이었다.

| 목록 | 뽑은 문장 | E에 대한 문장 | 줄로 받쳐진다 | 한정하는 꼴이다 | 지금의 글에 없다 | E에 대한 문장이 아닌 것 |
|---|---|---|---|---|---|---|
| `857d687` | 714 | 294 | 55 | 27 | 212 | 420 |
| `6a24eab` | 760 | 260 | 88 | 46 | 126 | 500 |
| `720a888` | 955 | 344 | 211 | 108 | 25 | 611 |
| 이 commit 직전의 tree | 1122 | 382 | 237 | 145 | 0 | 740 |

같은 목록의 수가 앞의 표와 다른 것은 결과를 고쳤기 때문이다. 고친 방법은 이렇다.

- **reviewer가 틀렸다고 보인 줄.** RA-70fec02d, RA-0d4906f4, EV-f3af7465(R4-M1, N6)와 EV-09f98003(R4-M2)은 "줄로 받쳐진다"였다. 그 가운데 셋(RA-70fec02d, RA-0d4906f4, EV-09f98003)은 고쳐 적어서 지금의 글에 그 글자 그대로 없다: "지금의 글에 없다"로 두고, 근거 칸에 앞의 결과가 틀렸다는 것과 지적의 id를 적었다. EV-f3af7465는 이 README의 "3차 뒤에 고친 것"에 남아 있는 3차 때의 기록이다: "줄로 받쳐진다"를 거두고 "한정하는 꼴이다"로 옮겼으며, 근거 칸에 그 서술이 인용한 줄보다 셌다는 것을 적었다(3차 뒤에 EV-c1cb51de에 한 것과 같다). RA-906f5574(R4-L3)는 "한정하는 꼴이다"로 옮겼다. 4차 뒤의 수정이 고쳐 적은 문장 가운데 앞의 결과가 "줄로 받쳐진다"였고 그 결과가 고친 점에 대해 틀렸던 것은 근거 칸에 그렇게 적었다(GAP-777ea611, RA-0ee26053, RA-41635940, RA-77e332d2, RA-95690134).
- **지금의 글에 없는 문장.** `720a888`의 목록에 있고 지금의 tree에 그 글자 그대로 없는 E에 대한 문장은 "지금의 글에 없다"로 고치고 근거 칸에 그 문장이 어떻게 되었는가를 적었다. 3차 뒤와 같은 규칙이다.
- **지금의 글에 새로 생긴 문장.** 4차 뒤에 새로 뽑힌 문장마다 작성 agent가 결과를 적었다. "줄로 받쳐진다"로 적은 것은 그 문장이 인용한 줄을 이번에 읽었거나 앞서 읽은 줄이고, **그 문장이 말하는 일을 그 줄이 하는 것**이다(부르는 줄만 본 문장, 주석이나 머리말의 말을 옮긴 문장, 읽지 않은 것을 적는 문장은 "한정하는 꼴이다"다). 이 구분도 작성 agent의 읽기다.
- **글자가 달라지지 않은 문장.** 앞선 회차의 결과를 그대로 두었다. 결론의 표가 다시 본 것은 결론 일흔이고, 훑기의 "줄로 받쳐진다" 하나하나를 다시 읽은 것이 아니다.

**인용과 읽은 범위.** [`cite_ranges.py`](cite_ranges.py)는 이제 결론의 표의 인용도 본다. `파일:줄`의 꼴로 적은 인용 1220개(Reference 분석 413, 이 README 2, 훑기의 결과 파일 522, 갈래의 표 113, 흐름과 단언의 표 57, 결론의 표 113) 가운데 Reference 분석 5.2가 읽었다고 적은 범위 밖의 것은 **0**이다. 그 script가 "읽었다고 적은 범위"로 삼는 것은 5.2의 표의 세 열(조사 agent가 읽은 것, 작성 agent가 다시 읽은 것, test)과 표 아래의 목록을 합친 것이다: 조사 agent만 읽은 범위에 기대는 인용도 지난다. 그래서 조사 agent의 열을 빼고 모은 범위 밖에 있는 인용을 따로 센다(Claude reviewer의 관찰 O3). 지금 그 수는 **0**이다. test의 열과 표 아래의 목록은 누가 읽었는지로 가르지 않았으므로 그 둘에 든 조사 agent의 범위는 이 수에 잡히지 않는다. 5.2가 "전체"라고 적은 파일은 끝이 없는 범위로 다룬다: 파일의 길이는 이 script가 보지 않는다(저장소 밖의 script가 clone에 대어 본다: 아래 "돌린 검사").

### 이 방법이 보장하지 못하는 것 (4차 뒤)

"바꾸는 방법 (4차 뒤)"의 7이다. "이 방법이 보장하지 못하는 것 (3차 뒤)"의 여덟은 그대로 맞다. 두 reviewer가 그 여덟에 더해 든 것 가운데 맞는 것을 아래에 적는다(둘 다 든 것은 하나로 적었다). 든 것은 모두 맞았다.

9. **부르는 줄은 불린 쪽이 하는 일을 보이지 않는다.** 인자를 넘기는 줄을 읽은 것은 그 인자를 받은 함수가 무엇을 하는지를 세우지 못한다. script 가운데 이것을 보는 것은 없다. 결론의 표의 첫째 물음이 이것을 묻지만 답한 것은 작성 agent다. 이번에 읽은 함수도 다시 다른 함수를 부른다: 그 함수들은 읽지 않았고 읽지 않았다고 적었다(scan이 부르는 모으는 함수와 쓰는 함수, 묶음의 경로가 부르는 저장소 주소의 문장, Cursor의 사용량을 다루는 함수).
10. **한 길로 들어온 값을 본 것은 여러 길이 쓰는 table에서 읽은 값의 출처를 세우지 못한다.** 집계의 질의를 읽으면 어느 table의 합인지를 알 뿐이다. 그 table에 쓰는 길을 모두 찾았는지는 어느 검사도 보지 않는다: 이 문서가 적은 길은 읽은 범위에서 본 것이다.
11. **옮겨 적은 문장이 더 세졌는지를 견주는 도구가 없다.** 5.4의 한정이 5.5, 5.8, 차이 분석, ADR-039, backlog 후보에서 남아 있는지는 결론의 표의 둘째 물음이고, 작성 agent가 읽어 적었다. 표에 없는 옮겨 적음(이 README의 앞선 절의 문장, "옮기면서 바꾼 것"의 기록)은 reviewer가 든 줄만 고쳤다.
12. **자리의 수.** "둘", "하나", "넷" 같은 수를 적은 문장의 표는 없다. 이번에 이름으로 검색해 센 것은 scan을 부르는 자리 하나뿐이다. 다른 문장의 수는 그 문장을 쓸 때의 읽기 그대로다.
13. **증거의 표의 뜻.** id가 이어지는지, 칸의 수, 합이 맞는지는 그 표의 내용이 맞다는 것을 세우지 못한다. `checks.py`는 칸이 모자란 줄을 빈 칸으로 채워 읽고, 칸마다 내용이 있는지를 모두 보지는 않는다. 갈래의 표가 "모두"라고 적은 줄 둘(B22, B31)이 틀렸었다.
14. **지금의 글의 문장을 모두 본 것이 아니다.** 기대는 줄의 목록은 `6a24eab`의 문장 550이다. 결론의 표는 결론 일흔이다. 그 사이의 문장(5.4의 서술 가운데 어느 결론도 가르지 않는 것)은 이번에 다시 읽지 않았다. 기대는 줄의 목록이 문장마다 든 줄을 그 줄이 실제로 쓰는지, 그 서술을 쓰는 쪽이 판정의 줄이 아니라 소유자의 지시인지는 어느 검사도 보지 않는다.
15. **지시 35 §2와 §3을 다 다뤘는지는 기계로 볼 수 없다.** 줄인 뒤에 어느 대상과 관점에 분석이 남았는지는 Reference 분석 5.5의 머리와 5.7, 아래 "지시 35의 절과 바꾼 곳"에 작성 agent가 적은 것이다.
16. **문서가 자기에 대해 한 말.** 5.7과 "옮기면서 바꾼 것"의 문장은 뺀 뒤에 다시 읽어야 맞는다. 이번에 다시 읽은 것은 reviewer가 든 문장과 4차 뒤의 수정이 닿은 문단이다.
17. **훑기의 근거의 종류.** E의 줄은 E가 무엇을 하는지를 받칠 수 있고, 따로 얻은 공급자 문서의 요약에 무엇이 있었는지를 받치지 못한다. 훑기의 근거 칸이 그런 종류의 어긋남을 더 지니고 있는지는 모두 다시 보지 않았다.
18. **보고서와 그 뒤의 일.** script는 reviewer의 보고서 원문, 승인의 이력, registry에 실제로 적혔는지, CI, merge, main의 확인을 세우지 못한다. 장부는 작성 agent가 보고서를 옮겨 적은 것이다.
19. **인용의 대조.** `cite_ranges.py`는 clone을 열지 않고, 조사 agent의 범위도 읽은 것으로 세며(위에 적은 수는 그 일부만 잡는다), "전체"라고 적은 파일의 길이를 보지 않는다.

### 이 회차에 하지 않는 것 (4차 뒤)

4차 뒤에도 같다: Codex CLI의 M12 가운데 registry에 적는 부분, Codex CLI의 R2-L2, Claude reviewer의 L9와 N3는 다섯 번째 수정에 넣지 않았다(조정 agent의 결정: 네 기록 파일에 적는 것은 조정 agent의 뒤의 commit이다). 네 지적은 4차에서 reviewer가 열어 둔 그대로이고 장부의 `remaining`도 그대로다. 두 reviewer가 그 commit이 담을 것을 적어 주었다(장부의 4차의 상태에 옮겼다). `checks.py`의 금지 경로 목록은 이 회차에도 바꾸지 않았다.

## 독립 리뷰 5차 뒤: 여섯 번째 수정에 들어가는 까닭 (ADR-035 결정 7)

2026-12-25에 더했다. **이 절을 담은 commit은 고치는 commit들보다 앞이다**: 이 절을 쓸 때 Reference 분석, 차이 분석, ADR-039, task catalog는 5차가 본 `c035415` 그대로다. 이 절이 더한 문장의 훑기 결과는 [`sweep_results.tsv`](sweep_results.tsv)에 함께 넣었고, 이 README의 수를 적은 표와 저장해 둔 목록·출력은 고친 뒤의 증거 commit에서 다시 만든다.

5차는 `c035415`를 보았고 판정이 다시 갈렸다: Codex CLI는 FAIL, Claude reviewer는 PASS다. 지적과 상태는 장부([`review_findings.json`](review_findings.json))에 reviewer가 준 그대로 적는다(고친 뒤의 증거 commit에서). 이번이 여섯 번째 수정이다. 4차의 지적 가운데 Codex CLI는 R4-L1, R4-L2, R4-L3을 닫았고 R4-M1과 R4-M2를 "일부가 열려 있다"로 두었다. Claude reviewer는 N5, N6, N7을 닫았다. 새 지적은 Codex CLI가 medium 둘(R5-M1, R5-M2)과 low 셋(R5-L1, R5-L2, R5-L3), Claude reviewer가 low 둘(N8, N9)이다. N8은 R4-M2의 열린 부분과 같은 점이고 심각도가 다르다(medium과 low): 장부에는 둘 다 적고 높은 쪽을 따른다. Claude reviewer는 N6을 닫았고 Codex CLI는 같은 점인 R4-M1의 일부를 열어 두었다: 그것도 둘 다 적는다.

### 무엇이 되풀이되었는가 (5차)

다섯 번째 수정이 E에 대해 읽은 줄보다 센 문장을 또 만들었고, 4차 뒤에 둔 방법(결론의 표와 두 물음)은 그것을 잡지 못했다. 지적마다 그 문장이 언제 쓰였는지(`git log -S`)와 결론의 표가 그 문장에 무엇을 적었는지를 대어 보았다. 넷째 칸에서 E의 줄이 무엇을 하는지에 대한 말은 두 reviewer의 보고서가 적은 것을 옮긴 것이다: 작성 agent는 이 절을 쓴 뒤에 그 줄을 다시 읽고, 읽은 것은 고친 뒤의 절에 적는다.

| 지적 | 문장 | 쓴 때 | 4차 뒤의 방법이 그 문장에 낸 것 | reviewer가 보인 것 |
|---|---|---|---|---|
| Codex CLI R4-M1의 열린 부분 | Reference 분석 5.4 (바)의 "넘겨받은 목록이 비었을 때 model로 걸러지는 것은 저장된 session의 model 하나뿐이고", 5.8의 참-9의 같은 말 | 다섯 번째 수정(`4659cf2`). scan의 본문을 읽은 바로 그 commit이다 | 결론의 표 V09: "효과가 읽지 않은 곳에 있었다", 한 일은 "읽고 좁혔다" | 저장된 model은 그 행과 값이 있을 때만 더해진다: 걸러지는 것은 하나이거나 없다. 목록을 만드는 자리의 예외는 그때까지의 목록을 그대로 둔다 |
| Codex CLI R4-M2의 열린 부분, Claude reviewer N8. 같은 점이다 | 5.8의 참-18과 이 README의 분석 화면 후보의 "workflow의 수집은 disk의 run journal과 inner agent의 파일을 읽는다" | 다섯 번째 수정(`4659cf2`, `c035415`) | V18, K01: 한 일은 "좁혔다". 훑기는 후보의 문장을 "줄로 받쳐진다"로 적었다(EV-3550deb8: 근거 칸은 journal을 읽는 줄과 파일 이름을 모으는 줄이다) | 같은 commit의 5.4 (다)는 파일 이름을 모으는 줄까지만 적는다. 내용을 읽는 함수는 5.7이 읽지 않았다고 적은 것이다 |
| Codex CLI R5-M1 | 5.5 "권한과 범위"의 (ㄷ) "먼저 그 session의 저장된 transcript 경로를 받은 파일의 경로로 바꾸고" | 다섯 번째 수정(`4659cf2`). Claude reviewer의 관찰 O1에 답하면서 더한 문장이다 | S14: 한 일은 "읽었다". 훑기는 "줄로 받쳐진다"(RA-32970321) | 경로를 정하는 함수는 조각을 덧붙일 경로와 그 session의 main transcript의 경로를 따로 낸다. 동기화가 보고 저장하는 것은 뒤의 것이다. main의 파일이 없으면 조각은 덧붙여지고 동기화는 아무것도 하지 않는다 |
| Codex CLI R5-M2 | 5.6과 5.8의 참-4의 이름 "`SessionStart`의 `source`가 `compact`면 상태를 바꾸지 않는 것" | 첫 판(`7bc856a`). 다섯 번째 수정은 글자를 바꾸지 않았고 결론의 표에 새로 적었다 | V04: "효과", "읽었다", "그대로다", "그대로 두었다" | 그 갈래의 앞에 있는 공통 처리가 끝난 session과 main을 되살릴 수 있다. 5.4 (나)의 표는 두 줄(`SessionStart`, 늦게 온 event)에 그것을 따로 적고 있었다 |
| Codex CLI R5-L1 | 결론의 표 V17과 S01의 "가르는 줄" | 다섯 번째 수정(`c035415`): 그 표를 만든 commit이다 | 두 줄 다 "효과", "읽었다" | V17이 든 줄은 agent의 목록을 읽는 질의이고 tree를 만드는 줄이 아니다. S01이 든 줄은 의존성과 Node의 version이다 |
| Codex CLI R5-L2 | 5.4 (다)의 task 진행의 "파일을 읽지 못하면 빈 목록이고" | 다섯 번째 수정(`4659cf2`) | V22: "읽고 좁혔다". 훑기는 "줄로 받쳐진다"(RA-17779793) | 읽은 줄이 보이는 것은 파일의 정보를 얻지 못했을 때다. 읽다가 실패했을 때의 갈래는 읽었다고 적은 범위의 뒤에 있다 |
| Codex CLI R5-L3 | 이 README의 "4차 뒤에 고친 것"의 R4-L1 줄의 "그 밖의 tool event는 가장 깊은 working subagent에 붙고" | 다섯 번째 수정(`c035415`) | 결론의 표의 줄이 아니다. 훑기는 "줄로 받쳐진다"(EV-ae9b4c63) | 갈래의 표 B22는 조건(main이 기다리는 중이고 맞는 working subagent가 있다)을 적는다. 옮겨 적은 문장에 그 조건이 없다 |
| Claude reviewer N9 | 5.4 (자)의 표 아래 "E가 (b)로 메운 것 가운데 취소, API 오류, subagent의 귀속, model, compaction은" | 첫 판(`7bc856a`). 다섯 번째 수정은 "읽는 법"에서 (b)의 뜻을 좁혔고 이 문장은 그대로 두었다 | 결론의 표의 줄이 아니다 | 같은 문서가 귀속은 추론이라고 적고, compaction은 알림 문장의 정규식이라고 적는다: 좁힌 뜻의 (b)가 아니다 |

여덟 가운데 여섯은 다섯 번째 수정이 쓴 문장이나 표다. 둘은 첫 판의 문장이다: 하나는 다섯 번째 수정이 결론의 표에 "효과, 읽었다"로 새로 적었고(R5-M2), 하나는 다섯 번째 수정이 표시의 뜻을 바꾸면서 그 문장을 다시 읽지 않았다(N9).

### 작성 agent가 보는 원인 (5차)

두 reviewer가 원인을 적어 주었다. Codex CLI: 일(operation)이 있다는 것은 확인하면서 그 일이 닿는 대상, 그 일이 일어나는 조건, 있어도 없어도 되는 값이 없을 때, 앞뒤의 처리가 결과를 바꾸는지를 정해 두지 않는다. Claude reviewer: 좁힌 표시를 그 표시의 이미 있는 쓰임에 대어 보지 않았다, 옮겨 적은 문장이 5.4보다 한 걸음 세다. 아래는 그 말을 옮긴 것이 아니라 작성 agent가 자기가 한 일에 대어 본 것이다.

- **(가) 첫째 물음은 "그 일을 하는 줄을 읽었는가"였고, 답은 그 일이 어디에 있는가의 넷 가운데 하나였다**(효과, 넘긴 인자, 주석이나 머리말의 말, 여러 writer의 하나). R4-M1의 열린 부분, R5-M1, R5-L2의 문장은 셋 다 다섯 번째 수정이 그 일을 하는 줄을 읽고 쓴 것이다. 셋 다 일은 맞게 적었고 다른 하나가 틀렸다: 값이 없을 때(저장된 model이 없으면 걸러지는 것이 없다), 대상(저장하는 경로가 받은 파일의 것이 아니라 main의 것이다), 조건(빈 목록이 되는 것은 파일의 정보를 얻지 못했을 때다). 줄을 읽었으니 첫째 물음의 답은 "효과"였고 표는 "읽었다"가 되었다. Codex CLI가 든 종류가 이 셋에 그대로 맞는다. 4차의 원인 (가)("그 줄이 있는가"를 물었다)에서 한 칸 나아간 물음("그 일이 어디서 나는가")이 다시 한 칸 모자랐다.
- **(나) "그대로 두었다"의 서른아홉 줄은 다섯 번째 수정에서 줄에 대어 보지 않았다.** 결론의 표의 "가르는 줄" 칸은 그 줄들에 대해서는 5.6의 이름이나 5.5의 항이 인용한 줄을 옮겨 적은 것이고, "효과", "읽었다"는 그 줄이 5.2의 범위 안이고 앞선 리뷰가 그 결론을 들지 않았다는 데서 적은 것이다. 그 줄을 다시 열어 그 결론이 말하는 것 전체에 대어 본 것이 아니다. 표의 이름은 4차 뒤의 물음이었고 그 서른아홉 줄에 한 일은 3차 뒤의 물음("그 줄이 있는가")이었다. R5-M2의 V04와 R5-L1의 V17, S01이 그 서른아홉에 든다. V04는 갈래 하나의 줄이 그 event의 처리 전체에 대한 말("상태를 바꾸지 않는다")을 받치는 것으로 적혔다: 같은 표가 앞의 공통 처리를 다른 줄(V05)에 적고 있었다. 이것은 Codex CLI가 든 종류의 넷째(앞뒤의 처리)이면서, 그보다 먼저 표가 하지 않은 일을 한 것으로 적은 것이다.
- **(다) E의 기전 하나를 적는 자리가 여럿이고, 5.4를 고칠 때마다 그 자리들을 손으로 다시 쓴다.** 같은 기전이 5.4, 5.5, 5.6의 이름, 5.8의 근거 칸, 차이 분석 6절의 E의 표와 줄, ADR-039의 그 절, backlog 후보의 글, 이 README의 회차마다의 표, 결론의 표의 셋째 칸에 저마다 다른 줄임말로 적혀 있다. N8과 R5-L3은 5.4와 갈래의 표가 맞는데 옮겨 적은 글이 틀린 경우다. 둘째 물음(옮겨 적은 자리에 한정이 남아 있는가)은 reviewer가 든 한정에 대해서만 댔다: 참-18에서는 길을 갈라 적는 것(R4-M2가 든 것)을 보았고, 그러면서 새로 쓴 workflow의 구절은 5.4 (다)의 문장이 아니라 기억으로 적었다. "바꾸는 방법 (4차 뒤)"의 5(고쳐 적는 문장에도 같은 물음을 댄다)를 그 구절에 대지 않았다. 옮겨 적은 글이 5.4보다 세다는 것은 처음 난 일이 아니다: 3차 뒤의 "보장하지 못하는 것"의 5가 그 위험을 적었고, 4차의 원인 (라)가 R4-M1과 R4-M2에 대해 그것을 적었으며(5.5, 참-9, 차이 분석의 줄, 참-18, 후보의 글), 5차에 N8과 R5-L3으로 다시 났다. 문장을 고치는 것으로는 다음에 5.4를 고칠 때 같은 일이 다시 난다. Claude reviewer가 든 둘째 종류가 맞고, 작성 agent는 그 원인을 문장 하나의 부주의가 아니라 자리의 수로 본다.
- **(라) 표시의 뜻을 바꾸고 그 표시의 쓰임을 세지 않았다.** (b)의 뜻을 "읽는 법"에서 좁히면서 5절의 (b)를 모두 찾아 새 뜻에 대어 보지 않았다. 고친 것은 reviewer가 든 줄(알림, 참-18)과 그 둘레였다. Claude reviewer가 든 첫째 종류가 맞다. N9의 문장은 결론의 표의 줄이 아니어서 4차 뒤의 방법의 어느 단계도 그 문장을 지나지 않았다.
- **(마) 증거의 표를 만드는 일이 새 문장을 만든다.** 결론의 표의 셋째 칸과 "가르는 줄" 칸, 이 README의 "고친 것"의 표는 E를 다시 적는 글이다. 다섯 번째 수정은 그 글을 일흔 줄과 표 여럿으로 늘렸고, 그 가운데 셋이 지적되었다(R5-L1의 둘, R5-L3).

ADR-035 결정 7의 일곱 원인에 대면 여섯은 "수정이 만든 새 결함"이고 둘(R5-M2, N9)은 "첫 리뷰의 누락"에 가깝다: 첫 판의 문장이고 다섯 번의 리뷰와 작성 agent의 점검이 지나쳤다. 같은 원인((다))이 다섯 회차에 걸쳐 되풀이되었으므로 결정 7의 뒤의 문장이 걸린다: 증상을 막는 일을 멈추고 구조를 다시 본다. 불명확한 요구사항, 잘못된 설계, 범위의 확대, reviewer 사이의 기준 불일치에 해당한다고 볼 근거는 찾지 못했다. 두 reviewer의 판정이 갈린 것은 같은 문장을 한쪽은 medium으로, 한쪽은 low로 본 데서 왔다(R4-M2의 열린 부분과 N8).

### 바꾸는 방법 (5차 뒤)

조정 agent가 방향 둘을 들고 고르거나 합치라고 했다. (1) E가 무엇을 하는지를 한 자리에서만 적고, 아래의 자리는 그 항을 가리킨다. (2) 남는 문장마다 Codex CLI의 다섯 물음(무슨 일인가, 어느 대상이나 값인가, 어느 조건에서인가, 있어도 없어도 되는 값이 없으면 어떻게 되는가, 앞뒤의 어떤 처리가 결과를 바꿀 수 있는가)을 대고 답을 표에 적는다.

**결정: 둘을 합치고 순서를 둔다.** 먼저 (1)로 E를 적는 자리를 줄이고, 남은 한 자리의 항에 (2)를 댄다. 버린 대안은 셋이다.

- **(2)만 하는 것**(글의 구조는 그대로 두고 결론 일흔 줄마다 다섯 물음에 답한다). 버린 까닭: 원인 (다)가 그대로 남는다. N8과 R5-L3은 5.4가 맞는데 옮겨 적은 글이 틀린 것이어서, 다섯 물음을 5.4에 대어도 잡히지 않는다. 일흔 줄에 대면 같은 기전에 대한 답을 자리마다 다른 줄임말로 여러 번 적게 되고(원인 (마)), 다음에 5.4를 고치면 그 자리들을 다시 손으로 맞춰야 한다.
- **(1)만 하는 것.** 버린 까닭: R4-M1의 열린 부분, R5-M1, R5-L2는 5.4와 5.5의 문장 자체가 틀린 것이다. 가리키는 글로 바꾸면 틀린 문장을 가리키게 된다. 원인 (가)와 (나)가 남는다.
- **문장 전체를 다시 훑는 것.** 버린 까닭: 지시 35 §8이 이 일을 따로 떨어진 분석 작업으로 키우지 말라고 했고 두 reviewer도 그렇게 적었다. 3차 뒤의 문장 550의 목록이 그 방법이었고 4차와 5차의 지적을 막지 못했다.

세부는 이렇다.

1. **E가 무엇을 하는지를 적는 자리는 Reference 분석 5.3, 5.4, 5.5다.** 5.5 가운데 5.4를 다시 적은 구절은 그 항을 가리키는 글로 바꾼다. 그 밖의 자리(5.6의 이름, 5.8의 "AEOS의 근거와 다른 점", 5.9, 차이 분석 6절, ADR-039 "Reference E의 추가", backlog 후보의 글)에서는 이렇게 한다. E의 기전을 배경으로만 쓰는 문장은 빼고 그 항을 가리킨다(항이 있는 자리와 그 항의 머리말을 적는다: 한정은 그 항에 있다). 그 칸에는 AEOS가 무엇을 정했는지와 어느 글에 근거하는지를 남긴다. 판정이나 "가져오지 않는다"가 E의 어느 점에 걸리는지를 말해야 하는 문장은 남기되, 그 항을 가리키고 그 항보다 세지 않게 적는다. 5.6의 이름은 이름으로 둔다: 지적이 든 이름(참-4)을 고친다. 이 README의 앞선 회차의 표는 그 회차에 한 일의 기록이어서 다시 쓰지 않는다: reviewer가 든 문장(R5-L3)을 고친다.
2. **가리키는 글이 닿는 항에 번호를 붙여 표로 둔다**(이 directory의 `e_statements.tsv`: 고친 뒤의 증거 commit에 담는다). 줄은 5.4와 5.5의 항이고, 칸은 항의 자리, 인용한 줄, 다섯 물음의 답, 그리고 그 답을 어떻게 얻었는가다: *읽은 줄로 답했다*, *좁혔다*(읽은 줄이 답하지 않아 문장을 줄이 보이는 만큼으로 줄였다), *더 읽었다*. 결론의 표에는 줄마다 그것이 기대는 항의 번호를 적는 칸을 더한다. 결론의 표의 줄 가운데 E에 대해 말하는 것은 모두 그 칸을 채운다("그대로 두었다"의 서른아홉도: 원인 (나)).
3. **읽을 것인가 좁힐 것인가.** 읽은 줄이 물음에 답하지 않으면 좁힌다. 더 읽는 것은 좁히면 판정의 줄이 근거를 잃는 경우뿐이다(조정 agent가 정한 한도다). 더 읽으면 5.2에 범위와 "6차 수정에서 읽었다"를 적는다.
4. **(b)의 쓰임을 모두 센다.** 5절의 (b)를 낱낱이 찾아 "읽는 법"의 좁힌 뜻(읽는 줄을 본 자리, E의 머리말이 그렇게 읽는다고 적은 자리)에 대어 보고, 맞지 않는 쓰임은 고친다. 센 수와 고친 자리를 고친 뒤의 절에 적는다.
5. **훑기의 "줄로 받쳐진다"는 E를 적는 한 자리의 문장에만 붙인다.** 그 밖의 자리에 있는 E에 대한 문장에는 새 종류를 둔다: "항을 가리킨다"(그 문장을 source가 아니라 5.4나 5.5의 그 항에 대어 보았다는 뜻이고, 근거 칸은 항의 번호다). 가리킬 항이 없으면 "한정하는 꼴이다"이거나 고쳐야 하는 문장이다. `checks.py`가 그 꼴을 본다: 한 자리 밖의 문장에 "줄로 받쳐진다"가 있거나 가리킨 번호가 표에 없으면 실패한다. 부르는 줄이나 목록을 얻는 줄만으로 받쳐지는 문장에 "줄로 받쳐진다"가 붙는 일(N8)은 그 문장이 한 자리 밖에 있는 한 꼴로 막힌다. 한 자리 안의 문장에 대해서는 다섯 물음의 표가 그 일을 한다.
6. **이번에 고쳐 적는 문장에도 다섯 물음을 댄다.** 고친 문장이 든 항의 줄에 고친 뒤의 답을 적는다.
7. **이 방법이 보장하지 못하는 것**을 고친 뒤에 적는다. 두 reviewer가 든 것(Codex CLI의 보고서 10절의 여덟, Claude reviewer의 보고서 4절의 둘)을 대어 본다.

판정의 낱말과 수, 생각과 task의 대응, 별도 승인의 경계는 바꾸지 않는다. 가리키는 글로 바꾸는 일이 그 가운데 하나를 바꾸게 하면 바꾸지 않고 멈추어 보고한다.

### 5차 뒤에 고친 것

고친 commit은 `5996197`(Reference 분석), `7e6ff45`(차이 분석 6절과 ADR-039 "Reference E의 추가"), 그리고 이 README를 담은 commit이다. 까닭을 적은 commit(`74fa8c4`)이 그보다 앞선다.

**구조를 바꾼 것**("바꾸는 방법 (5차 뒤)"의 1). E가 무엇을 하는지를 적는 자리를 Reference 분석 5.3–5.5로 하고, 5.4와 5.5의 줄과 항 예순넷에 번호를 붙였다(동-1–동-64). 그 밖의 자리에서 E의 기전을 다시 적던 글을 그 번호를 가리키는 글로 바꿨다. 그 자리에 남긴 것은 AEOS가 무엇을 정했는지와 어느 글에 근거하는지, 그리고 판정이 E의 어느 점에 걸리는지다.

| 자리 | 바꾼 것 |
|---|---|
| Reference 분석 5.6 | 이름 스물다섯마다 그 생각이 가리키는 항의 번호를 붙였다. 참-4의 이름을 고쳤다 |
| Reference 분석 5.8 | "AEOS의 근거와 다른 점" 칸 스물다섯에 항의 번호를 적고, E의 기전을 다시 적던 구절을 가리키는 글로 바꿨다. 판정 열, 요구사항 열, task 열은 글자 그대로다(`c035415`와 칸마다 견주었다) |
| Reference 분석 5.9 | task의 줄 넷(P2-002, P2-003, P2-008, P3-003)의 E에 대한 구절. 생각과 task의 대응은 그대로다 |
| Reference 분석 5.5 | 5.4를 다시 적던 항 여섯(자료와 상태, 성능, 장애의 감지와 복구, 정합성, event와 중복, A–D와 다른 점)을 가리키는 글로 바꿨다 |
| 차이 분석 6절 | E의 표의 "실제로 있는 것" 칸(항의 색인으로 바꿨다), 줄 여덟의 "E에서 본 것" 칸, "E를 대어 보면"의 1·2·3·5. 첫 칸과 끝 칸(상태와 빈 곳의 판정)은 글자 그대로다 |
| ADR-039 "Reference E의 추가" | 1의 접근 통제의 서술, 4의 머리와 표의 줄 넷(둘째, 넷째, 다섯째, 여덟째)과 그 아래 문단, 한계 16, 2026-12-24의 주. 지운 줄은 0이다(이 task가 더한 줄 안에서 고쳤다) |
| 이 README | backlog 후보 셋의 글, "4차 뒤에 고친 것"의 두 줄(R4-M1, R4-L1)에 붙인 말, 보고 일곱 항목의 2, "확인하지 못한 것"의 (b)의 줄, 앞선 회차의 기록 가운데 항보다 짧게 적힌 다섯 자리에 붙인 말(아래) |

**까닭을 적은 글(`74fa8c4`)과 달라진 것.** 셋이다. (가) 그 글의 2는 항의 표에 인용한 줄의 칸을 둔다고 적었다: 두지 않았다. 인용은 항에 있고 표에 옮겨 적으면 E를 적는 자리가 하나 더 생긴다. (나) 그 글의 1은 이 README의 앞선 회차의 표에서 reviewer가 든 문장만 고친다고 적었다: 그 표들의 문장을 항에 대어 보다가 같은 종류를 다섯 자리에서 더 보아 말을 붙였다(아래). (다) 그 글의 1은 E를 적는 자리를 5.3–5.5로 적었다: 훑기의 꼴에서는 5.1, 5.2, 5.7의 문장도 그 자리 안으로 친다. 그 세 절은 commit, 읽은 범위, 확인하지 못한 것을 적는 자리이고 5.4를 줄여 다시 적는 자리가 아니다. 항의 번호는 5.4와 5.5에만 있다.

**앞선 회차의 기록.** 이 README의 "다시 읽은 것"의 표와 "1차 뒤에 고친 것"–"4차 뒤에 고친 것"의 표는 그때 고친 것의 기록이다. E가 무엇을 하는지의 기준은 Reference 분석의 항이고, 기록의 문장이 항보다 짧으면 항이 맞다. 그 표들에서 E의 기전을 적는 문장을 항에 대어 보았고(훑기의 "항을 가리킨다"), 조건이나 대상이 빠져 항보다 세게 읽히는 다섯 자리에는 "5차 뒤"의 말을 붙였다: S-24(`compact`의 예외), S-77과 "3차 뒤에 고친 것"의 M4 줄(밀어 넣은 transcript의 동기화), "1차 뒤에 고친 것"의 M1 줄(Codex의 hook에서 event를 만드는 조건), "4차 뒤에 고친 것"의 R4-L2 줄(probe가 출력을 쓰는 갈래의 조건). 대어 본 것은 훑기가 뽑는 문장(정해 둔 낱말이 든 문장)과 5차의 지적이 닿는 낱말로 검색한 자리다: 그 표들의 모든 문장을 대어 본 것이 아니다.

**훑기의 수로 본 것.** `c035415`의 목록에서 E를 적는 한 자리(Reference 분석 5.1–5.5와 5.7)의 밖에 있으면서 결과가 "줄로 받쳐진다"였던 문장은 97개였다. 지금의 tree의 목록에서 그런 문장은 0개다(**6차 뒤:** 이 0은 그 표시를 한 자리 밖에서 쓰지 않는다는 수다. 한 자리 밖에서 E를 다시 적은 글이 없다는 수가 아니다: "이 방법이 보장하지 못하는 것 (6차 뒤)"의 32): 그 97개 가운데 41개는 고쳐 적어 지금의 글에 없고, 55개는 "항을 가리킨다"로, 1개는 "한정하는 꼴이다"로 옮겼다. 지금의 tree에서 "항을 가리킨다"는 모두 121개다.

**항의 표.** [`e_statements.tsv`](e_statements.tsv)의 줄은 번호가 붙은 항 예순넷이다. 칸은 열하나다: 번호, 항의 자리, 항의 머리말, 다섯 물음의 답(무슨 일인가, 어느 대상이나 값인가, 어느 조건에서인가, 있어도 없어도 되는 값이 없으면 어떻게 되는가, 앞뒤의 어떤 처리가 결과를 바꿀 수 있는가), 답을 얻은 방법, 좁힌 것, 그 항에 기대는 결론이다. 인용한 줄은 이 표에 다시 적지 않았다: 항에 있고, 한 자리에만 둔다.

**항의 표: 64줄. 읽은 줄로 답했다 32, 좁혔다 32, 더 읽었다 0.**

- **답의 글은 항의 글을 물음별로 갈라 놓은 색인이다.** E에 대한 새 주장이 아니고 항의 글보다 세게 읽지 않는다. 항이 그 물음에 답하지 않으면 "항이 적지 않는다"로 적었다(다섯 물음의 순서로 0, 0, 12, 30, 19칸). 그 칸은 읽은 줄이 답하지 않거나 그 항에 그런 값이나 처리가 없는 자리다: 둘을 가르지 않았다.
- **"좁혔다"**는 이 회차에 그 항의 글을 읽은 줄이 보이는 만큼으로 줄였거나 조건을 더 적었다는 뜻이다(`c035415`의 그 줄과 글자가 다른 항과, 5.4의 머리에 더한 주가 걸리는 항이다). 무엇을 좁혔는지는 그 줄의 "좁힌 것" 칸에 있다. **"읽은 줄로 답했다"**는 글을 바꾸지 않았다는 뜻이다.
- **"더 읽었다"는 0이다.** 좁혀서 근거를 잃는 판정이 없었다: 5.2의 범위는 `c035415`와 같다. 이 회차에 새로 인용한 줄은 모두 5.2가 이미 읽었다고 적은 범위 안이다(`cite_ranges.py`).
- **누가 읽었는가.** 작성 agent가 `c035415`의 5.4와 5.5를 구역 넷으로 나눠, 그 글과 clone의 5.2 범위만 받은 읽는 agent 넷에게 항마다 다섯 물음을 대게 했다(작성 agent가 띄운 agent다). 그 넷이 "글이 줄보다 세다"고 적은 곳은 스물아홉이다. 작성 agent가 그 하나하나를 clone의 그 줄에서 확인하고 고쳤다(줄로 가를 수 없는 범위의 말은 글을 그 범위로 좁혔다). 고친 뒤의 글에서 답을 뽑은 것은 다섯째 읽는 agent이고(clone을 열지 않고 항의 글만 받았다), 작성 agent가 꼴과 좁힌 항의 답을 보았다. **작성 쪽의 읽기이고 독립 리뷰가 아니다.** 읽는 agent 하나가 5.2의 범위 밖의 줄 하나를 열어 보았다고 알렸다: 그 줄은 쓰지 않았다.

**(b)의 쓰임을 센 것**("바꾸는 방법 (5차 뒤)"의 4). Reference 분석 5절에서 (b)를 쓴 자리를 모두 찾아 [`b_uses.tsv`](b_uses.tsv)에 적고, 하나씩 "읽는 법"의 뜻(E가 CLI의 파일이나 process 목록을 읽는 일에 붙인다. 읽는 줄을 본 자리와 E의 머리말이 그렇게 적은 자리에만 쓴다)에 대었다.

**(b)의 쓰임: 33곳. 읽는 일에 붙였다 22, 표시의 뜻을 적거나 붙이지 않는다고 적은 자리 11. 그 가운데 이번에 쓰임을 고친 곳 9.**

`c035415`에서는 서른두 곳이었다. 고쳐 적은 요약 문장에서 둘이 늘었고(고치기 전의 글을 옮겨 적은 자리와 "읽어서이고"에 붙인 자리), 5.5의 "A–D와 다른 점"을 가리키는 글로 바꾸면서 하나가 생겼으며, 5.8의 참-18의 칸에서 값에 붙여 쓰던 둘은 그 칸을 가리키는 글로 바꾸면서 없어졌다.

고친 자리는 값이나 결과에 붙여 쓴 것이다: 5.4 (자)의 표의 세 줄(사용자의 취소, API 오류, token과 비용)과 그 아래의 요약 문장(Claude reviewer의 N9), 동-23, 동-24, 동-51. 요약 문장은 "E가 (b)로 메운 것 가운데"를 "E가 hook의 payload에서 얻지 않는 것 가운데"로 고치고, 그 다섯이 모두 (b)인 것은 아니라고 적었다(귀속은 추론이고 compaction은 문장의 정규식이다). **6차 뒤:** 그렇게 바꿔 적은 묶음도 맞지 않았다(Codex CLI의 R6-L1). 묶은 말을 거두고 표의 줄과 그 줄이 가리키는 항이 저마다 적는다고 고쳤다. (b)의 자리의 수와 종류의 수는 그대로이고, 그 문장의 세 자리의 차례가 바뀌어 `b_uses.tsv`의 그 세 줄을 다시 적었다(R6-L2로 글이 달라진 5.5의 한 줄은 옮겨 적은 글만 맞췄다).

**결론의 표에 더한 칸**("바꾸는 방법 (5차 뒤)"의 2). [`conclusions.tsv`](conclusions.tsv)에 칸 둘을 더했다: 그 결론이 기대는 항의 번호, 5차 뒤에 한 일. 앞의 아홉 칸은 4차 뒤의 기록이다: 그 가운데 reviewer가 든 줄 셋(V04, V17, S01)의 "가르는 줄", V04와 S01의 "E에 대해 말하는 것", V09의 "한 일의 내용"만 고쳤다. **6차 뒤:** 그 표의 머리 줄에도 그 칸들이 4차 뒤의 기록이라는 것을 적었다(Claude reviewer의 O-g: 표만 읽으면 지나간 말을 지금의 것으로 받아들일 수 있다). 읽을 칸은 "기대는 항"이다.

**결론이 기대는 항: 결론 70줄 가운데 67줄에 항의 번호를 적었다. 나머지 3줄은 E의 기전에 대한 말이 없는 줄이다. 이 회차에 한 일: 가리키는 글로 바꿨다 16, 가리키는 글로 바꾸고 항을 좁혔다 36, 항을 좁혔다 11, 그대로 두었다 7.**

"그대로 두었다"는 그 자리의 글도, 그것이 기대는 항의 글도 이 회차에 바뀌지 않았다는 뜻이다. 4차 뒤에 "그대로 두었다"였던 서른아홉 줄에도 항의 번호를 적었다(원인 (나)): 그 줄들이 기대는 항이 이번에 다섯 물음을 댄 항이다.

**지적마다 한 일.**

| reviewer와 id | 한 일 | 자리 |
|---|---|---|
| Codex CLI R4-M1(medium)의 열린 부분 | 넘겨받은 목록이 비었을 때를 고쳤다: model의 이름으로 걸러지는 것은 그 session의 저장된 model이 있으면 그것 하나이고, 그 행이나 값이 없으면 하나도 없다(model이 없는 bucket이 빠지는 것은 다른 조건이다). 목록을 만들다 난 예외는 목록을 비우는 것이 아니라 그때까지의 목록을 그대로 넘긴다고 고쳤다(채우는 줄보다 앞에서 나면 빈 목록이다). bucket을 고르는 것과 쓰는 함수가 실제로 무엇을 남기는가를 따로 적은 것은 그대로다 | Reference 분석의 동-41. 5.8의 참-9는 그 항을 가리킨다. 이 README의 "4차 뒤에 고친 것"의 R4-M1 줄에 붙인 말, 결론의 표 V09 |
| Codex CLI R4-M2(medium)의 열린 부분, Claude reviewer N8(low). 같은 점이다 | workflow의 수집에 대해 5.4의 구분을 아래로 가져가는 대신, 아래의 자리가 그 항을 가리키게 했다: 참-18과 분석 화면의 후보는 동-25, 동-39, 동-44를 가리키고 workflow의 수집을 다시 적지 않는다. 동-25에는 inner agent의 파일의 내용을 읽는 줄이 그 셋에 없다는 것과, 이름마다 읽지 않은 함수에 넘기는 줄이 있다는 것을 적었다. 훑기의 EV-3550deb8은 고쳐 적어 지금의 글에 없다: 근거 칸에 앞의 결과("줄로 받쳐진다")가 틀렸다는 것을 적었다 | Reference 분석의 동-25, 5.8의 참-18. 이 README의 backlog 후보. [`sweep_results.tsv`](sweep_results.tsv) |
| Codex CLI R5-M1(medium) | 밀어 넣은 transcript의 동기화를 다시 적었다: 경로를 정하는 함수가 덧붙일 경로와 그 session의 main transcript의 경로를 따로 돌려주고, main 파일의 배치일 때만 둘이 같다. route는 앞의 경로에 덧붙이고, 동기화는 뒤의 경로를 보고 그 경로를 저장하고 그 경로로 `processEvent`와 subagent 파일의 scan을 부른다. main의 파일이 없으면 동기화는 아무것도 하지 않는다는 갈래를 적었다 | Reference 분석의 동-61의 (ㄷ). 결론의 표 S14. 훑기의 RA-32970321 |
| Codex CLI R5-M2(medium) | 참-4의 이름을 그 갈래의 예외로 좁혔다. 동-12에 그 예외가 그 갈래가 하는 둘에 대한 것이고 `SessionStart`는 `source`를 가리지 않고 그 앞의 공통 처리(동-15)를 지난다는 것을 적었다. 5.8의 그 줄은 두 항을 가리킨다. **판정은 그대로다**(대응하는 결정 없음) | Reference 분석의 동-12, 동-15, 5.6과 5.8의 참-4. 아래 "조사 기록의 번호와 참-n·피-n"의 5번 줄. 결론의 표 V04 |
| Codex CLI R5-L1(low) | 결론의 표의 "가르는 줄"을 고쳤다. V17: tree와 구간을 만드는 route의 줄과 Kanban의 줄. S01: 의존성의 목록은 process의 수를 보이지 않으므로 항을 좁히고(동-53: process가 몇 개로 도는지는 말하지 않는다) 그 칸에 줄이 보이는 것을 적었다 | 결론의 표 V17, S01. Reference 분석의 동-53, 동-19 |
| Codex CLI R5-L2(low) | task 진행이 "파일을 읽지 못하면 빈 목록"이라는 말을 파일의 정보를 얻지 못할 때와 압축된 파일의 길이를 얻지 못할 때로 좁혔다. 열거나 읽다가 난 실패의 갈래는 읽은 범위의 뒤에 있어 적지 않는다고 적었다. 더 읽지 않았다 | Reference 분석의 동-24. 훑기의 RA-17779793 |
| Codex CLI R5-L3(low) | "4차 뒤에 고친 것"의 R4-L1 줄에 조건을 되살렸다(main이 waiting이고 working subagent가 있을 때. **6차 뒤:** tool이 `Agent`가 아닐 때라는 조건이 빠져 있어 넣었다. 기준은 갈래의 표 B22와 Reference 분석의 동-22다) | 이 README |
| Claude reviewer N9(low) | 위 "(b)의 쓰임을 센 것" | Reference 분석 5.4 (자) |
| Claude reviewer의 관찰 O-a | scan을 부르는 줄이 둘이라는 말에 "test가 아닌 source 가운데"를 붙였다 | Reference 분석의 동-41 |
| 관찰 O-b, O-c | 글을 바꾸지 않았다. 읽지 않은 범위에 token을 더하는 집계가 하나 더 있다는 것과, Cursor의 길이 baseline을 0으로 쓰는 변형을 쓴다는 것은 reviewer가 본 것이고 작성 agent는 그 줄을 읽지 않았다: 장부에 reviewer의 말로 적었다. 동-44와 동-41은 "읽은 것은 둘"과 "부르는 자리는 읽지 않았다"로 한정되어 있다 | [`review_findings.json`](review_findings.json) |
| 관찰 O-d | 글을 바꾸지 않았다(5.2의 그 범위가 머리말보다 넉 줄 앞에서 시작한다: 해가 없다고 reviewer가 적었다) | — |
| 관찰 O-e | 작성 agent가 할 일이 없다(`c035415`의 CI에 대한 기록이다) | — |

**작성 쪽의 읽기가 찾아 좁힌 것**은 Reference 분석 "옮기면서 바꾼 것"의 5차 뒤의 기록이 항의 번호로 든다(항 스물과 5.4의 머리의 주 하나다). 수는 항의 표의 "좁혔다"에 들어 있다.

**판정 열의 낱말과 수는 그대로다**(E: 25 = 0 + 1 + 7 + 6 + 11, 합 105 = 13 + 11 + 38 + 25 + 18, task 열여섯, 생각과 task의 대응 쉰넷). 별도 승인의 경계에 대한 글은 바꾸지 않았다. 가리키는 글로 바꾸는 일이 판정이나 대응을 바꾸게 한 자리는 없었다.

### 훑기와 대조의 결과 (5차 뒤)

목록은 이제 다섯이다: `857d687`, `6a24eab`, `720a888`, `c035415`([`sweep_list_c035415.tsv`](sweep_list_c035415.tsv)), 이 README를 담은 commit 직전의 tree([`sweep_list_final.tsv`](sweep_list_final.tsv)). 검사의 출력은 [`sweep_check_output.txt`](sweep_check_output.txt)다. 앞의 세 표는 그때의 수다. **결과의 종류가 하나 늘었다**: "항을 가리킨다"(그 문장을 source가 아니라 Reference 분석의 번호가 붙은 항에 대어 보았다는 뜻이고, 근거 칸은 항의 번호다).

| 목록 | 뽑은 문장 | E에 대한 문장 | 줄로 받쳐진다 | 한정하는 꼴이다 | 항을 가리킨다 | 지금의 글에 없다 | E에 대한 문장이 아닌 것 |
|---|---|---|---|---|---|---|---|
| `857d687` | 714 | 294 | 6 | 24 | 30 | 234 | 420 |
| `6a24eab` | 760 | 260 | 9 | 37 | 46 | 168 | 500 |
| `720a888` | 955 | 344 | 105 | 92 | 54 | 93 | 611 |
| `c035415` | 1122 | 382 | 116 | 106 | 55 | 105 | 740 |
| 이 commit 직전의 tree | 1263 | 413 | 146 | 146 | 121 | 0 | 850 |

- **앞선 목록의 수가 앞의 표와 다르다.** 같은 문장의 결과를 고쳤기 때문이다: 한 자리 밖에 있는 문장의 "줄로 받쳐진다"를 "항을 가리킨다"나 "한정하는 꼴이다"로 옮겼고, 지금의 글에 없는 문장은 "지금의 글에 없다"로 고쳤다.
- **"줄로 받쳐진다"는 E를 적는 한 자리의 문장에만 붙는다.** `checks.py`의 13이 그 꼴을 본다: 지금의 tree의 목록에서 Reference 분석 5.1–5.5와 5.7의 밖에 있는 문장에 "줄로 받쳐진다"가 있으면 실패하고, "항을 가리킨다"의 근거 칸에 없는 번호가 있으면 실패한다. 부르는 줄이나 목록을 얻는 줄만으로 받쳐지는 문장에 "줄로 받쳐진다"가 붙는 일(Claude reviewer가 든 둘째)은 그 문장이 한 자리 밖에 있는 한 이 꼴로 막힌다. **한 자리 안의 문장에서는 막히지 않는다**: 거기서는 항의 표가 그 일을 하고, 그것은 작성 쪽의 읽기다. (**6차 뒤:** 한 자리 밖에서도 이 꼴이 막는 것은 그 표시의 쓰임뿐이다. 다른 결과로 적힌 문장과 뽑히지 않는 문장은 이 꼴의 밖이다: "이 방법이 보장하지 못하는 것 (6차 뒤)"의 32.)
- **reviewer가 틀렸다고 보인 줄.** EV-3550deb8(N8, R4-M2), RA-5b6a226f(R4-M1의 열린 부분: 목록을 만들다 예외가 나면 빈 목록을 넘긴다는 문장), RA-32970321(R5-M1), RA-17779793(R5-L2), EV-ae9b4c63(R5-L3), 참-4의 이름의 줄 셋(RA-58b242f8, RA-b9961087, EV-1ab106c6: R5-M2)은 "줄로 받쳐진다"였다. 모두 고쳐 적어 지금의 글에 그 글자 그대로 없다: "지금의 글에 없다"로 두고 근거 칸에 앞의 결과가 틀렸다는 것과 지적의 id를 적었다.
- **글자가 달라지지 않은 한 자리 안의 문장**은 앞선 회차의 결과 그대로다. 항의 표가 다시 본 것은 항 예순넷이고, 훑기의 "줄로 받쳐진다" 하나하나를 다시 읽은 것이 아니다.

**인용과 읽은 범위.** `파일:줄`의 꼴로 적은 인용 1097개 가운데 Reference 분석 5.2가 읽었다고 적은 범위 밖의 것은 **0**이다. 조사 agent의 열에만 있는 범위에 기대는 인용 0. 인용의 수가 앞의 표의 1220개보다 적은 것은 훑기의 결과 파일 때문이다: "항을 가리킨다"와 "지금의 글에 없다"로 옮긴 줄의 근거 칸에는 인용이 아니라 항의 번호나 글이 있다(그 파일의 인용이 522개에서 354개가 되었다. Reference 분석은 413개에서 455개, 결론의 표는 113개에서 116개다).

### 이 방법이 보장하지 못하는 것 (5차 뒤)

"바꾸는 방법 (5차 뒤)"의 7이다. 앞의 열아홉은 그대로 맞다. 두 reviewer가 5차에 든 것(Codex CLI의 보고서 10절의 여덟, Claude reviewer의 보고서 4절의 둘)을 대어 본다. 든 것은 모두 맞다.

20. **일이 닿는 대상.** 읽은 줄의 일이 실제로 있어도 다른 경로나 다른 행에 닿을 수 있다(R5-M1). 항의 표의 둘째 물음이 이것을 묻지만, 답한 것은 작성 쪽이고 답의 글은 항의 글에서 뽑았다: 항이 대상을 틀리게 적었으면 표도 틀린다.
21. **상태 전이의 합성.** 갈래 하나를 읽은 것은 그 앞뒤의 공통 처리와 합친 전이를 세우지 못한다(R5-M2). 다섯째 물음이 이것을 묻지만, 항마다 "앞뒤"에 적은 것은 읽은 범위에서 본 처리뿐이다: 적지 않은 처리가 없다는 뜻이 아니다. 이번에 "여기서 더 분석하지 않았다"로 적은 자리도 있다(`SessionEnd`의 뒤에 지나는 transcript의 갈래).
22. **있어도 없어도 되는 값.** 값을 찾아보는 줄은 그 값이 있다는 것을 세우지 못한다(R4-M1). 넷째 물음의 답이 "항이 적지 않는다"인 칸이 그런 자리를 모두 가려낸 것은 아니다.
23. **가르는 인용의 뜻.** 범위 안에 관련된 일이 있어도 그 범위가 결론 전체를 받치지 않을 수 있다(R4-M2, R5-L1). 결론의 표의 "가르는 줄"은 reviewer가 든 셋만 고쳤다. 나머지 줄의 그 칸은 4차 뒤의 기록 그대로다.
24. **결론의 표와 항의 표가 덮는 것.** `checks.py`는 꼴과 낱말과 합, 번호가 이어지는지를 본다. 결론 일흔이 맞게 뽑혔는지, 결론마다 적은 항이 그 결론을 실제로 받치는 항인지, 항의 답이 맞는지는 보지 않는다.
25. **문장의 선택과 결과.** 훑기는 정해 둔 낱말이 든 문장을 더한 줄에서 뽑고, 결과가 적혀 있는지를 본다. "줄로 받쳐진다"가 문장의 일부만 받치는 근거로 적혀 있을 수 있다. "항을 가리킨다"는 그 문장이 그 항보다 세지 않다는 작성 agent의 읽기이고, script는 번호가 있는지만 본다.
26. **인용의 출처.** `cite_ranges.py`는 누가 그 줄을 실제로 읽었는지를 세우지 못하고, "전체"라고 적은 파일의 안쪽을 가르지 않는다.
27. **밖의 사실.** script는 reviewer의 보고서, 소유자의 원문, 공급자의 문서, registry에 실제로 적혔는지, CI, branch 보호, merge를 세우지 못한다.
28. **표시의 뜻을 좁힌 뒤의 쓰임.** 이번에 (b)의 쓰임을 모두 세어 대었다. 다른 표시((a), [요약])와 낱말("읽은 범위에서")의 쓰임은 그렇게 세지 않았다. 5절 밖의 (b)(차이 분석, ADR-039, 이 README)는 가리키는 글로 바꾼 자리와 이 README의 "확인하지 못한 것"의 한 줄에서만 다시 보았다.
29. **한 자리 안의 훑기 결과.** 한 자리 밖의 "줄로 받쳐진다"는 꼴로 막았다. 한 자리 안의 문장 가운데 글자가 바뀌지 않은 것의 결과는 다시 읽지 않았다.
30. **가리키는 글 자체.** 가리키는 글은 항의 번호를 든다. 번호가 그 문장이 말하려는 항인지, 항의 글이 바뀐 뒤에도 가리키는 문장이 그 항과 맞는지는 `checks.py`가 보지 않는다(번호가 있는지와 항마다 표의 줄이 있는지를 본다). 항을 고치는 task는 그 번호를 가리키는 자리를 검색해 함께 본다.
31. **읽는 agent의 읽기.** 다섯 물음을 댄 넷과 답을 뽑은 하나는 작성 agent가 띄웠고 작성 agent가 준 글과 범위를 받았다. 그 넷이 "맞다"고 적은 항은 작성 agent가 다시 source에 대지 않았다.

### 이 회차에 하지 않는 것 (5차 뒤)

5차 뒤에도 같다: Codex CLI의 M12 가운데 registry에 적는 부분, Codex CLI의 R2-L2, Claude reviewer의 L9와 N3는 여섯 번째 수정에 넣지 않았다(조정 agent의 결정: 네 기록 파일에 적는 것은 조정 agent의 뒤의 commit이다). 네 지적은 5차에서 reviewer가 열어 둔 그대로이고 장부의 `remaining`도 그대로다. `checks.py`의 금지 경로 목록은 이 회차에도 바꾸지 않았다. task catalog는 이 회차에 고칠 수 있는 파일이 아니어서 그대로 두었다: 그 문단의 E에 대한 문장 둘은 항의 번호를 가리키지 않는다(훑기에서 "한정하는 꼴이다"로 보았다). (**6차 뒤:** 그 문단의 E에 대한 문장은 셋이었다. 훑기가 뽑지 않는 셋째가 P3-003의 문장이다: Claude reviewer의 N11. 셋 모두 가리키는 자리를 붙여 고쳤다.)

## 독립 리뷰 6차 뒤: 든 자리의 수정과 기록의 반영

6차는 `07d32a6`을 보았다. 판정은 낸 그대로다: Codex CLI는 FAIL, Claude reviewer(새 문맥)는 PASS. 장부([`review_findings.json`](review_findings.json))에 두 보고서를 그대로 적었다: 지적마다의 심각도와 처분은 그 reviewer가 낸 것이고, 닫힌 것으로 적은 것은 그 지적을 낸 reviewer가 닫았다고 적은 것뿐이다.

- **Codex CLI.** 5차의 source 분석의 medium 넷(R4-M1, R4-M2, R5-M1, R5-M2)과 low 둘(R5-L1, R5-L2)을 닫았다. 새 high와 medium은 없다. M12(medium)는 registry에 적는 일이 그 commit의 밖이어서 정해 둔 대로 열려 있고, 그 보고서는 판정의 규칙에 따라 그 하나가 전체를 FAIL로 둔다고 적는다. R2-L2(low)도 정해 둔 대로 열려 있다. R5-L3(low)은 일부가 열려 있다. 새 low가 다섯이다(R6-L1–R6-L5).
- **Claude reviewer.** N8과 N9를 닫았다. L9와 N3(low)은 정해 둔 대로 열려 있다. 새 low가 셋이다(N10, N11, N12: N10은 Codex CLI의 R6-L3과 같은 점이고 둘 다 low다). 관찰이 여섯이다(O-f–O-k).
- 두 reviewer 모두 분석을 또 한 번 통째로 고치는 회차를 요구하지 않았고, 든 자리의 작은 수정은 이 PR의 기록 commit에 실으면 된다고 적었다. Codex CLI는 되풀이되는 결함이 여전히 보인다고도 적었다: 줄인 글이 요약, 이름, 정책의 예, 증거의 기록으로 옮겨질 때 말이 더해질 수 있고, 번호는 그 기회를 줄일 뿐 같은 말임을 세우지 않는다. 그 말은 맞다: 아래 "이 방법이 보장하지 못하는 것 (6차 뒤)"에 적었다.

**이번 수정의 범위.** 조정 agent의 지시대로 든 자리에만 했다. Reference 분석 5.2의 범위를 넓히지 않았고(더 읽은 줄이 없다), 훑기를 다시 하지 않았으며(글자가 바뀐 문장과 새 문장의 결과만 적었다), 5차 뒤의 구조를 바꾸지 않았다. 판정 열의 낱말과 수, task의 대응, 승인의 경계는 달라지지 않았다.

### 6차 뒤에 고친 것

| 지적 | 고친 것 | 자리 |
|---|---|---|
| Codex CLI R5-L3(low)의 남은 부분 | "4차 뒤에 고친 것"의 R4-L1 줄에 tool이 `Agent`가 아닐 때라는 조건을 넣고, 그 줄과 "5차 뒤에 고친 것"의 R5-L3 줄에 기준이 갈래의 표 B22와 Reference 분석의 동-22라는 것을 적었다. 훑기의 EV-c6c10138은 지금의 글에 없는 문장으로 두었다: 앞의 결과는 그 조건이 빠진 글을 B22와 같다고 적었다 | 이 README, `sweep_results.tsv` |
| Codex CLI R6-L1(low) | 5.4 (자)의 표 아래의 요약 문장에서 묶은 말을 거뒀다: 그 다섯을 E가 어디서 얻는지는 표의 줄과 그 줄이 가리키는 항(동-22, 동-14)이 저마다 적는다. 표의 `Stop`의 줄에 main agent에 대한 조건을 넣고 동-10을 가리키게 했다. 아래 "(b)의 쓰임을 센 것"의 글과 `b_uses.tsv`의 20–22째 줄을 지금의 글에 맞췄다(자리의 수 서른셋과 종류의 수는 그대로다. 29째 줄은 R6-L2로 달라진 글을 옮겨 적은 칸만 맞췄다) | Reference 분석 5.4 (자), 이 README, `b_uses.tsv`, `sweep_results.tsv` |
| Codex CLI R6-L2(low) | 전달하는 두 파일에 없던 것을 가리키는 세 자리가 동-6이 아니라 동-3을 가리키게 했다. 받는 쪽의 순서와 중복은 동-6이다 | Reference 분석 5.5의 "장애의 감지와 복구", 5.8의 참-6의 줄, 차이 분석 6절의 "수집 시스템이 멈춰도" 줄 |
| Codex CLI R6-L3(low), Claude reviewer N10(low). 같은 점이다 | 쓰는 범위는 읽지 않았다: 읽은 줄이 보이는 만큼으로 적었다. 세 자리가 동-63을 들고 그 항의 말(hook 종류의 이름 여섯을 든 상수와 그것으로 설치된 상태를 확인하는 줄)로 적는다. 동-63의 글은 그대로 두었다(Codex CLI가 맞게 한정한다고 적었다) | Reference 분석 5.9의 P2-003 줄, 차이 분석 6절의 Hook 줄, ADR-039 "Reference E의 추가" 4의 표 아래 문단 |
| Codex CLI R6-L4(low) | 읽은 범위에 대한 말 셋을 5.2와 맞췄다. 5.2는 고치지 않았다. 5.4의 머리: 읽은 범위에 없는 것을 status를 고치는 문장과 되살리는 문장의 SQL 정의로 한정했다. 동-5: 그 함수의 줄을 다 읽지 않았다는 말을 거뒀다. 동-43: 다른 화면에 대한 말을 frame을 받아 다시 읽는 자리로 한정했다 | Reference 분석 5.4의 머리, 동-5, 동-43, `e_statements.tsv`의 두 줄 |
| Codex CLI R6-L5(low) | 동-61에 조각의 길이가 0일 때의 갈래를 적었다(읽은 범위 안의 줄이다). 그 조각이 route의 검사를 지나는가를 가르는 함수는 읽은 범위의 밖이어서 reviewer가 본 것으로 적었다 | Reference 분석 동-61, `e_statements.tsv`의 한 줄 |
| Claude reviewer N11(low) | task catalog의 "Reference E" 문단의 P3-003의 문장이 E의 그 부분을 다시 적지 않고 동-18과 동-15를 가리킨다. 훑기가 뽑는 두 문장에도 가리키는 자리를 붙였다(Reference 분석 5.9, 5.4 (자)) | `docs/TASK_CATALOG.md` |
| Claude reviewer N12(low) | 5.4의 머리에 적었다: 번호는 다시 매기지 않고, 항을 고치는 task는 그 번호를 가리키는 자리를 함께 본다 | Reference 분석 5.4의 머리 |
| Claude reviewer의 관찰 O-g | `conclusions.tsv`의 머리 줄의 셋째 칸의 이름에 그 칸부터 아홉째 칸까지가 4차 뒤의 기록이라는 것을 적었다. 줄의 글은 바꾸지 않았다 | `conclusions.tsv` |
| Claude reviewer의 관찰 O-h | 가리키는 것이 없어진 "두 값"을 동-45가 적는 두 값으로 고쳐 적었다 | Reference 분석 5.8의 피-7의 줄, ADR-039 "Reference E의 추가" 4의 표의 한 줄 |
| 두 reviewer가 한계의 목록에 더하라고 적은 것 | 아래 "이 방법이 보장하지 못하는 것 (6차 뒤)"의 32와 33. "5차 뒤에 고친 것"의 "훑기의 수로 본 것"과 "훑기와 대조의 결과 (5차 뒤)"의 둘째 항에 그 0이 무엇의 수인지를 붙였다 | 이 README |
| Claude reviewer의 물음 (e)의 답 | 어느 글이 기준인가를 이 README의 머리에 적었다 | 이 README |

ADR-039의 고친 두 줄과 차이 분석의 고친 두 줄은 이 task가 더한 줄이다: 두 문서의 원래 줄은 그대로다(`b0eca3d`에 대어 지운 줄 0).

### 작성 agent의 물음 다섯과 두 reviewer의 답

5차 뒤의 수정을 올리면서 물은 다섯이다. 답은 장부의 `questions`에 reviewer의 말대로 있다.

| 물음 | 답 | 한 일 |
|---|---|---|
| (a) 가리키는 글만 남긴 칸과 이름으로 둔 생각의 이름으로 충분한가 | 둘 다 그렇다고 적었다(Codex CLI는 R6-L2와 R6-L3을, Claude reviewer는 N10을 예외로 들었다). Codex CLI는 설명하는 글이 모두 가리키는 글이 되었다는 주장은 너무 세다고 적었다. Claude reviewer는 ADR-039 4항의 표의 첫 줄의 첫 열에 항의 번호를 붙이면 고르게 된다고 적고 그것을 선호이고 지적이 아니라고 적었다 | 든 예외를 고쳤다. ADR-039의 그 줄은 바꾸지 않았다(선호라고 적었다) |
| (b) task catalog의 문장을 기록 commit까지 두어도 되는가 | 둘 다 그렇다고 적었다. 그 commit에서 항을 가리키게 하라고 적었다 | N11로 고쳤다 |
| (c) 5.4의 머리의 SQL에 대한 말이 받아들일 수 있는 좁힘인가 | 둘 다 그렇다고 적었다. Codex CLI는 그 말이 실제로 뺀 것보다 넓다고 적었다(R6-L4). Claude reviewer는 그 두 문장의 정의를 읽었고 좁힌 문장이 source에서도 참이라고 적었다(O-k) | R6-L4로 한정했다. reviewer가 읽은 줄은 5.2에 넣지 않았다 |
| (d) O-b와 O-c의 줄을 작성 agent가 읽어야 하는가 | 둘 다 아니라고 적었다. Codex CLI는 그 단서를 P6-004와 P2-013이 지녀야 한다고 적었다 | 읽지 않았다. 장부의 O-b와 O-c에 그 두 task가 볼 것으로 남아 있다 |
| (e) 앞선 회차의 기록을 훑기가 뽑는 문장과 낱말의 검색으로만 대어 본 것이 받아들일 수 있는 범위인가 | 둘 다 그렇다고 적었다. Claude reviewer는 앞서는 문장을 이 README의 머리에도 두고 `conclusions.tsv`의 앞의 칸이 4차의 기록임을 적으라고 했다 | 둘 다 했다 |

할 일이 없다고 적힌 관찰은 그대로 두었다: O-d(읽은 범위의 앞머리 넉 줄), O-i(5.6의 항의 목록과 5.8의 가리킴이 같은 집합이 아닌 것: 모순이 없다고 적었다). O-f와 O-k의 줄은 reviewer가 본 것이고 작성 agent는 읽지 않았다.

### 이 방법이 보장하지 못하는 것 (6차 뒤)

앞의 서른하나는 그대로 맞다. 두 reviewer가 6차에 더하라고 적은 둘이다.

32. **"항을 가리킨다"가 보는 것은 근거 칸이다.** `checks.py`의 13은 결과가 "항을 가리킨다"인 줄의 근거 칸(작성 agent가 적은 결과 파일의 셋째 칸)에 있는 번호가 있는 항인지만 본다. 뽑힌 문장에 번호가 글자로 있는지도, 문장이 그 항과 같은 말을 하는지도 보지 않는다. 한 자리 밖에서 E의 기전을 다시 적는 문장이 꼴의 검사를 지나는 길은 넷이다. (1) "항을 가리킨다"로 적히고 근거 칸에 번호가 있다. (2) "한정하는 꼴이다"나 "E에 대한 문장이 아니다"로 적힌다. (3) 정해 둔 낱말이 없어 뽑히지 않는다. (4) 5.1, 5.2, 5.7의 문장은 번호가 붙은 항이 없어도 한 자리 안으로 친다. **그래서 "한 자리 밖에서 줄로 받쳐진다 0개"는 그 표시를 거기서 쓰지 않는다는 수이고, E에 대한 말을 거기서 다시 적지 않았다는 수가 아니다.** 6차의 지적 가운데 R5-L3의 남은 부분과 R6-L2의 두 줄(Reference 분석 5.8의 줄, 차이 분석의 줄)은 (1)로, N10과 N11은 (3)으로 지나간 것이다. R6-L1의 문장은 한 자리 안에 있고 결과가 "한정하는 꼴이다"였다: 한정하는 말("조사의")이 그 문장의 다른 부분(E에 대해 묶어 적은 말)을 받치지 않았다. 한 자리 안에서는 꼴의 검사가 막는 것이 없다(29). Codex CLI가 6차에 센 수(`07d32a6`의 것이고 reviewer가 센 것이다): "항을 가리킨다"인 문장 121개 가운데 70개는 문장에 번호가 글자로 없다.
33. **번호는 자리의 것이다.** 번호는 글의 차례로 붙였고 뜻이 없다. 가리키는 글이 유효하려면 번호를 다시 매기지 않아야 하고 항을 고칠 때 가리키는 자리를 함께 보아야 한다. 그 규칙은 6차 뒤에 Reference 분석 5.4의 머리에 적었다(그 전에는 이 README의 30에만 있었다). 지키게 하는 gate는 없다: `checks.py`는 든 번호가 있는지만 보고, 이 task의 증거 script여서 뒤의 task가 돌리지 않는다.

### 이 회차에 하지 않은 것 (6차 뒤)

- **더 읽지 않았다.** 6차의 reviewer가 본 줄 가운데 작성 agent의 읽은 범위의 밖인 것은 읽지 않았고 5.2에 넣지 않았다: Codex용 설치 도구가 hooks 파일에 쓰는 범위, 밀어 넣은 조각의 base64를 푸는 함수, session의 status를 고치는 문장과 되살리는 문장의 SQL 정의, O-b·O-c·O-f의 줄. 그 줄에 대한 말은 장부에 reviewer가 본 것으로 적혀 있다.
- **훑기를 다시 하지 않았다.** 글자가 바뀌어 id가 달라진 문장과 새 문장에 결과를 적었고, 고쳐 적어 지금의 글에 없는 문장은 "지금의 글에 없다"로 옮겼다. 글자가 그대로인 문장의 결과는 5차 뒤의 것 그대로다.
- **항의 표를 다시 만들지 않았다.** 글을 고친 세 항(동-5, 동-43, 동-61)의 칸만 고쳤다. 방법의 수는 그대로다(세 항은 이미 "좁혔다"였다).

### 기록의 반영 (6차 뒤)

Codex CLI의 M12(medium) 가운데 registry에 적는 부분과 R2-L2(low), Claude reviewer의 L9와 N3(low)이 기다리던 일이다. 든 자리의 수정(`dc0b2ba`)과 따로 된 commit에 담았다. **이 절은 그 지적들을 닫지 않는다**: 닫는 것은 그 지적을 낸 reviewer이고, 이 commit은 두 reviewer가 아직 보지 않았다. (**7차 뒤:** 두 reviewer가 그 commit `743d07a`를 보았고, 그 넷을 그 지적을 낸 reviewer가 닫았다. 이 절의 항목의 번호는 7차 뒤에 옮긴 지금의 번호로 고쳐 적었다: 그 commit에서의 번호는 아래 "번호를 옮긴 기록 (7차 뒤)"에 있다.) 아래는 작성 agent가 한 일의 기록이고 독립 리뷰가 아니다.

**합친 main.** `git fetch origin` 뒤의 `origin/main`은 `e0dfb15`(PR #53, OPS-014)였다. `git merge --no-edit origin/main`으로 합쳤다(merge commit `cd4df0d`). 충돌은 없었다. rebase도 force push도 하지 않았다. 그 main이 `b0eca3d`에서 바꾼 것은 `context/` 아래의 기록뿐이다: 이 task의 문서 넷(Reference 분석, ADR-039, 차이 분석, task catalog)은 두 commit에서 같은 글이다(`git diff b0eca3d e0dfb15 -- docs/`의 출력이 없다).

**registry의 항목 셋.** 후보 셋("backlog 후보")을 `context/BACKLOG.yaml`에 항목으로 적었다. 기존 항목은 하나도 고치지 않았다.

| 번호 | 후보 | 값 | 목표 Phase와 묻는 때 |
|---|---|---|---|
| **BL-272** | 분석 화면 일곱 | `feature`, `Enhancement`, NEEDS_APPROVAL, `approval_required: decision`, `approval_status: pending`, `related_task` 없음 | P6: task catalog의 P6-004를 계획할 때. 소유자가 그보다 일찍 답하면 그때 |
| **BL-273** | 사용자가 만드는 알림 규칙과 webhook 전달 | 같다 | P3: task catalog의 P3-005를 계획할 때 |
| **BL-274** | Kanban 꼴의 화면 | 같다 | P2: task catalog의 P2-014를 계획할 때 |

- **번호는 합친 main의 registry의 다음 번호다.** 처음 적은 때(main `e0dfb15`, BL-001–BL-270)에는 BL-271, BL-272, BL-273이었고, 7차 뒤에 main `b02e29b`(BL-001–BL-271)를 합쳐 지금의 번호가 되었다. registry의 규칙은 번호가 자리의 차례대로 이어질 것을 요구한다. 다른 열린 PR도 항목을 더한다: 그 PR이 먼저 main에 들어와 같은 번호를 쓰면 조정 agent가 이 셋의 번호를 옮긴다. 그때 함께 고칠 곳: registry(항목 셋과 `incremental_checks`의 줄), task 기록의 note와 `delivery`, HANDOFF의 "OPS-015 인계"와 수의 문장, PROJECT_STATUS의 2026-12-25의 줄, 감사 보고의 "task OPS-015의 반영"과 표 둘의 줄 여섯, ADR-039 "Reference E의 추가" 5, 차이 분석 6절의 화면 줄, 이 README, 장부의 처분 넷, `checks.py`의 `REGISTRY_ITEMS`. (**7차 뒤:** 이 목록은 `checks.py`의 14절에 따로 적혀 있던 쌍을 빠뜨렸다: Codex CLI의 R7-L3. 그 쌍을 `REGISTRY_ITEMS`에서 얻게 고쳐, 그 script에서 고칠 곳은 그 하나다.)
- **목표 Phase는 작성 agent가 정했다.** 후보의 표는 "target은 소유자의 답에 달렸다"고 적고 가장 가까운 자리를 들었다. registry는 열린 항목마다 목표 Phase와 활성화 조건을 적게 한다. 그래서 가까운 자리 가운데 물음을 낼 task가 있는 Phase를 "묻는 때의 목표"로 적었고, 항목의 note가 그렇게 적는다. 분석 화면은 Reference 분석 5.8의 참-18이 드는 쪽(P6), 알림 규칙은 하나뿐인 가까운 자리(P3), Kanban은 세션의 목록 화면이 먼저 생기는 쪽(P2)이다. 작성자의 읽기다: 소유자가 다르게 정하면 그때 고친다.
- **관련 요구사항의 칸에는 정책·요구사항·수용 시험의 id만 적었다**(registry의 다른 항목이 그렇게 한다). 후보의 표가 든 CC-08과 CC-07은 항목의 description에 "가장 가까운 요구사항이고 그 요구사항에 이 기능은 없다"는 말과 함께 있다.
- **항목이 승인하지 않는 것.** 셋 다 물음이다: 들일지 말지를 소유자가 정한다. 항목의 글은 E의 어떤 것도 AEOS에 구현되어 있거나 지원된다고 적지 않고, Worker가 provider의 hook을 받는 길도 ADR-039 "별도 승인으로 남는 것"의 어느 항목도 승인하지 않는다고 적는다. hook을 받는 길은 항목으로 만들지 않았다("backlog 후보"의 둘째 표 그대로다).
- 감사 보고(`context/audits/2026-12-23_BACKLOG_AUDIT.md`)에 "task OPS-015의 반영"을 더하고 수의 문장과 표 둘("시작하기 전에 결정이 필요한 것", "전체 표")을 지금의 registry에 맞췄다. registry의 `incremental_checks`에 한 줄을 더했다. 앞선 반영(OPS-014)이 한 방식 그대로다.

**task 기록.** `context/ACTIVE_TASKS.yaml`에 OPS-015를 더했다. status는 IN_REVIEW다(PR이 열려 있고 리뷰를 받았으며 merge되지 않았다). `delivery`의 여덟 값: `implemented` YES, `tested` YES, `pr` YES, `ci` PENDING(지금의 head의 run은 올린 뒤에 돈다. 리뷰가 본 head 여섯의 run은 성공이다), `review` PENDING(회차 여섯의 commit과 reviewer와 판정을 낸 그대로 적었다. 통과가 아니다), `approval` YES(소유자 지시 35 §7의 그 문장을 줄 번호와 함께 옮겼고, 그 문장이 든 것까지라고 적었다: 새 항목 셋의 내용도 hook을 받는 길도 그 승인의 것이 아니다), `merged` NO, `main_verified` NO. `backlog_ids`는 없다: 새 항목 셋은 소유자의 결정을 기다리는 항목이어서 개발 task를 가리키지 않는다(registry 규칙 7). `context/HANDOFF.md`에 "OPS-015 인계"를, `context/PROJECT_STATUS.md`에 2026-12-25의 줄을 더했다.

**`checks.py`.** 금지 경로 목록에서 기록 파일 넷(`context/BACKLOG.yaml`, `context/ACTIVE_TASKS.yaml`, `context/HANDOFF.md`, `context/PROJECT_STATUS.md`)을 빼고 `RECORDS`로 적었다(감사 보고를 더해 다섯). 8은 바뀐 경로 가운데 그 다섯을 기록 파일로 표시한다. 그 다섯을 `CHANGED`에 넣지 않은 까닭: 3–5는 이 task의 문서를 읽는 검사이고(표의 열 수, link, 인용한 지시의 문장), 그 다섯에는 다른 task의 글이 있다. 새 14가 기록의 꼴을 본다: 두 파일이 겹친 key 없이 읽히는가, 항목 셋이 있고 `source_task`가 OPS-015인 항목이 그 셋뿐이며 소유자의 결정을 기다리는 값인가, task 기록이 하나이고 `delivery`의 여덟 값이 있으며 `review`가 장부의 회차마다의 head를 드는가, 기록 파일 다섯이 task를 이름하는가, ADR-039와 이 README가 번호 셋을, 차이 분석이 그 줄이 말하는 둘을 드는가. **14는 분류가 맞는지와 registry의 규칙을 보지 않는다**: 규칙은 `context/evidence/OPS-009/registry_rules_check.py`가 읽고(걸린 것 0), 분류와 목표 Phase와 글은 작성자의 읽기다.

**base를 바꿨다.** `checks.py`와 `sweep.py`에 주는 base가 이제 합친 main `e0dfb15`다(**7차 뒤:** main `b02e29b`를 합쳐 base도 `b02e29b`다. 까닭은 같다). 까닭: main을 합친 뒤에는 `b0eca3d`에 대어 바뀐 경로에 다른 task(OPS-014)의 파일이 섞인다. `e0dfb15`에 대면 8이 이 PR의 경로만 보인다. 문서 넷은 두 commit에서 같은 글이어서 훑기가 뽑는 문장과 더한 줄의 수는 어느 base로도 같다: 리뷰가 본 commit 다섯의 목록을 두 base로 만들어 견주었고 byte까지 같았다. ADR-039와 차이 분석의 지운 줄 0은 이 task의 시작 base `b0eca3d`에 대어 본다(아래 표).

**ADR-039와 차이 분석이 번호를 가리킨다.** ADR-039 "Reference E의 추가" 5는 후보 셋을 merge 전에 registry에 적는다고 적었다. 그 문장을 적은 일의 기록으로 고쳐 번호 셋을 들었다(이 task가 더한 줄이다: `b0eca3d`에 대어 지운 줄 0). 차이 분석 6절의 화면 줄은 BL-274와 BL-272를 든다. Reference 분석의 5.8은 고치지 않았다: 그 줄들은 ADR-039의 그 항을 가리킨다.

**장부.** M12, L9의 처분에 이 commit을 적고 앞의 `where`와 `remaining`을 `earlier`로 옮겼다. R2-L2와 N3의 처분을 "이 회차에 넣지 않았다"에서 "고쳤다"로 고쳤다. 넷 모두 reviewer의 상태는 6차에 낸 그대로(열려 있다)이고 `remaining`은 닫는 것이 그 reviewer라는 것이다.

### 훑기와 대조의 결과 (6차 뒤)

목록은 여섯이다: `857d687`, `6a24eab`, `720a888`, `c035415`, `07d32a6`([`sweep_list_07d32a6.tsv`](sweep_list_07d32a6.tsv)), 이 README를 담은 commit 직전의 tree([`sweep_list_final.tsv`](sweep_list_final.tsv)). 앞의 표들은 그때의 수다. 훑기를 다시 하지 않았다: 글자가 바뀐 문장과 새 문장에 결과를 적었다.

| 목록 | 뽑은 문장 | E에 대한 문장 | 줄로 받쳐진다 | 한정하는 꼴이다 | 항을 가리킨다 | 지금의 글에 없다 | E에 대한 문장이 아닌 것 |
|---|---|---|---|---|---|---|---|
| `857d687` | 714 | 294 | 6 | 22 | 30 | 236 | 420 |
| `6a24eab` | 760 | 260 | 9 | 35 | 46 | 170 | 500 |
| `720a888` | 955 | 344 | 105 | 90 | 54 | 95 | 611 |
| `c035415` | 1122 | 382 | 116 | 104 | 55 | 107 | 740 |
| `07d32a6` | 1263 | 413 | 146 | 139 | 117 | 11 | 850 |
| 이 commit 직전의 tree | 1349 | 421 | 147 | 146 | 128 | 0 | 928 |

- **6차의 지적으로 "지금의 글에 없다"가 된 줄.** 든 자리의 수정에서 열하나였다: 앞의 결과가 그 문장을 받치지 못했다고 reviewer가 보인 것 다섯(EV-c6c10138, RA-8432d31f, GAP-e331a538은 "항을 가리킨다"였고 RA-90e7ebc3과 RA-26a53cfe는 "한정하는 꼴이다"였다)과 고쳐 적어 글자가 달라진 것 여섯이다. 근거 칸에 지적의 id와 지금의 줄을 적었다.
- **기록의 반영에서 달라진 줄.** ADR-039 "Reference E의 추가" 5의 문장과 차이 분석의 화면 줄, 이 README의 "backlog 후보"의 머리와 "알려진 한계"의 한 줄이 고쳐졌다. 새 문장은 registry와 이 작업에 대한 말이어서 대부분 "E에 대한 문장이 아니다"다.
- **이 수가 말하지 않는 것**은 위 "이 방법이 보장하지 못하는 것 (6차 뒤)"의 32 그대로다.

**인용과 읽은 범위.** `파일:줄`의 꼴로 적은 인용 1100개 가운데 Reference 분석 5.2가 읽었다고 적은 범위 밖의 것은 **0**이다(Reference 분석 458, 이 README 2, 훑기의 결과 파일 354, 갈래의 표 113, 흐름과 단언의 표 57, 결론의 표 116). 조사 agent의 열에만 있는 범위에 기대는 인용 0. 5.2의 범위는 `07d32a6`과 같다(더 읽은 줄이 없다). Reference 분석의 인용이 5차 뒤의 455개에서 458개가 되었다: 동-61에 셋을 더했고(길이 0인 조각의 갈래, route의 검사, sync를 거는 줄), 5.4 (자)의 표의 `Stop`의 줄은 범위 하나를 넓혀 적었다. 넷 모두 5.2가 읽었다고 적은 범위 안이다.

## 독립 리뷰 7차 뒤: main의 병합, 번호를 옮긴 것, 든 자리의 수정

7차는 바뀐 범위(`07d32a6..743d07a`)의 재확인이었고 두 reviewer가 `743d07a`를 PASS로 냈다(Codex CLI와 새 문맥의 Claude reviewer. 조정 agent가 두 보고서를 전했다). Codex CLI는 앞선 리뷰에서 열려 있던 자기의 지적 여덟을 닫았고(M12, R2-L2, R5-L3, R6-L1–R6-L5) 새 low 셋을 냈다(R7-L1, R7-L2, R7-L3). Claude reviewer는 열려 있던 자기의 지적 다섯을 닫았고(L9, N3, N10, N11, N12) 새 관찰 둘을 냈다(O-l, O-m). 장부([`review_findings.json`](review_findings.json))에 7차를 낸 그대로 적었다: 지적 62, 관찰 29. **이 절이 적는 commit들은 어느 reviewer도 읽지 않았다.** 새 low 셋은 "고쳤다"이고 닫힌 것이 아니다: 닫는 것은 그 지적을 낸 reviewer다. (**8차 뒤:** 두 reviewer가 그 commit들을 `b1daf78`에서 읽었고 Codex CLI가 그 셋을 닫았다.) 그 확인은 조정 agent가 PR에 적는다. 아래는 작성 agent가 한 일의 기록이고 독립 리뷰가 아니다.

### main의 병합과 충돌 (7차 뒤)

`git fetch origin` 뒤의 `origin/main`은 `b02e29b`(PR #55, task P1-001E)였다. `git merge --no-edit origin/main`이 `context/` 아래의 파일 넷에서 충돌을 냈다: `context/BACKLOG.yaml`, `context/HANDOFF.md`, `context/PROJECT_STATUS.md`, `context/audits/2026-12-23_BACKLOG_AUDIT.md`. 두 쪽이 같은 자리에 항목과 절과 수의 문장을 더했기 때문이다. `context/ACTIVE_TASKS.yaml`은 충돌 없이 합쳐졌다. rebase도 force push도 하지 않았다. merge commit은 `3a83c29`다.

**푼 방법.** 네 파일 모두 main의 글을 그대로 두고 그 위에 이 task가 `743d07a`에서 더한 것을 다시 놓았다. main의 글은 한 글자도 고쳐 적지 않았다. 예외는 registry의 수를 적는 문장이다: 그 문장들은 합친 registry에서 다시 센 수여야 해서(규칙 검사의 R15) 수를 고쳤고, HANDOFF의 감사 이력의 문장에는 이 task의 반영을 이어 붙였다.

| 파일 | main의 것 | 이 task의 것을 놓은 자리 |
|---|---|---|
| `context/BACKLOG.yaml` | BL-271(task P1-001E의 항목)과 `incremental_checks`의 줄 | 그 항목 뒤에 항목 셋(번호를 옮겼다), 그 줄 뒤에 이 task의 줄 |
| `context/HANDOFF.md` | "P1-001E 인계"와 그 수의 문장 | "OPS-015 인계"를 그 절 앞에. 수의 문장은 다시 센 수 |
| `context/PROJECT_STATUS.md` | 2026-12-25의 줄 셋 | 그 뒤에 이 task의 줄 |
| 감사 보고 | "task P1-001E의 기록", 머리의 수, 표 둘의 줄 | 그 절 뒤에 "task OPS-015의 반영", 표 둘에 줄 여섯, 머리의 수는 다시 센 수 |

견준 것: 합친 registry의 앞의 항목 271개가 main `b02e29b`의 것과 칸마다 같다. 이 task의 항목 셋은 `743d07a`의 것과 id 밖의 칸이 모두 같았다(merge commit에서. 그 뒤의 commit이 고친 칸은 아래에 있다). task 목록의 main의 task 62개가 그대로다. merge commit은 충돌이 난 파일의 번호만 옮겼고, 다른 자리의 번호와 글은 그 뒤의 commit이 고쳤다.

task P1-001E의 기록과 BL-056은 main의 것 그대로 두었다: 그 task의 merge의 기록은 이 task의 일이 아니다.

### 번호를 옮긴 기록 (7차 뒤)

PR #55가 먼저 main에 들어와 BL-271이 task P1-001E의 항목의 번호가 되었다. 조정 agent의 지시로 이 task의 항목 셋을 하나씩 뒤로 옮겼다. **내용, 분류, 우선순위, 수용 기준, 활성화 조건은 그대로다.**

| 앞의 번호(`743d07a`와 7차의 두 보고서) | 지금의 번호 | 항목 |
|---|---|---|
| BL-271 | **BL-272** | 분석 화면 일곱 |
| BL-272 | **BL-273** | 사용자가 만드는 알림 규칙과 webhook 전달 |
| BL-273 | **BL-274** | Kanban 꼴의 화면 |

- **읽을 때.** `743d07a`와 그 제목, 7차의 두 보고서, 장부의 reviewer의 글은 앞의 번호로 적혀 있다. 지금의 BL-271은 task P1-001E의 항목이다. 이 README에서 6차 뒤에 쓴 글(위 "기록의 반영 (6차 뒤)", "backlog 후보")의 번호는 지금의 번호로 고쳐 적었다.
- **고친 자리.** registry의 항목 셋의 `id`와 `note`(옮긴 것을 적었다), `incremental_checks`의 줄, task 기록(`note`, `delivery`), HANDOFF의 "OPS-015 인계"와 감사 이력의 문장, PROJECT_STATUS의 2026-12-25의 줄, 감사 보고의 "task OPS-015의 반영"과 표 둘의 줄 여섯, ADR-039 "Reference E의 추가" 5(이 task가 더한 줄이다: `b0eca3d`에 대어 지운 줄 0), 차이 분석 6절의 화면 줄, 이 README, 장부(작성 agent의 처분 둘과 `record_application`, 새 `id_moves`), `checks.py`의 `REGISTRY_ITEMS`.
- **빠뜨렸던 자리.** 위 "기록의 반영 (6차 뒤)"의 고칠 곳의 목록은 `checks.py`의 14절에 따로 적힌 쌍(차이 분석이 드는 둘)을 빠뜨렸다(Codex CLI의 R7-L3). 목록에 더하지 않고 그 쌍을 `REGISTRY_ITEMS`에서 얻게 고쳤다: 그 script에서 id를 적는 곳이 하나다.
- **번호가 다시 옮겨질 수 있다.** 이 PR이 merge되기 전에 다른 PR이 또 먼저 들어와 같은 번호를 쓰면 같은 자리들을 다시 고친다.
- **남은 앞의 번호.** 이 task의 글에 BL-271, BL-272, BL-273이 앞의 번호의 뜻으로 남은 곳은 옮긴 것을 적는 문장들뿐이다(이 절, registry의 `note`와 `incremental_checks`, task 기록, HANDOFF, PROJECT_STATUS, 감사 보고, ADR-039의 그 줄, 장부, `checks.py`의 주석). main의 글의 BL-271은 task P1-001E의 항목이다.

### 7차 뒤에 고친 것

| 지적 | 고친 것 | 고친 곳 |
|---|---|---|
| Codex CLI R7-L1(low): 기존 요구사항을 넘는 기능의 분류에 대한 문장을 지시 35 §6의 것으로 적었다. 그 문장은 §5에 있다(원문 기록의 340–341행) | 절 번호를 §5로 고쳤다. 옮긴 글과 분류는 그대로다 | registry의 항목 셋의 `source_adr`, 감사 보고의 "task OPS-015의 반영"의 첫 문단, 이 README의 "바꾼 파일과 까닭"의 `context/BACKLOG.yaml` 줄 |
| Codex CLI R7-L2(low): 항목 둘의 description의 첫머리가 E에 그 화면과 기능이 "있다"고 적어, 읽은 줄이 세우는 것보다 셌다 | 첫머리를 읽은 것의 세기로 고쳐 적었다. 분석 화면의 항목(BL-272): 읽은 것은 저장된 event와 사용량의 table을 집계해 돌려주는 함수들(동-44)과, 그 집계의 이름을 단 component의 이름과 import(동-46)다. 화면이 무엇을 어떻게 보이는지는 읽지 않았다. 알림 규칙의 항목(BL-273): 읽은 것은 규칙을 평가하는 module이고(동-32), 그 머리말이 규칙을 사용자가 정하는 것이라고 적으며 알림을 낼 때 webhook으로 보내는 함수를 부른다. 규칙을 만드는 route와 화면, 보내는 module은 읽지 않았다. 후보의 이름(title)과 물음(수용 기준), 활성화 조건, 분류는 그대로다 | registry의 그 두 항목의 `description`. Kanban 꼴의 화면의 항목과 `conclusions.tsv`의 앞 칸은 reviewer가 필요한 수정으로 들지 않아 그대로다 |
| Codex CLI R7-L3(low): 번호를 옮기는 목록이 `checks.py`의 둘째로 적힌 id의 쌍을 빠뜨렸다 | 그 쌍을 `REGISTRY_ITEMS`에서 얻게 했다(`REGISTRY_ITEMS_IN_GAP`). 번호를 옮긴 뒤 증거의 출력을 다시 냈다 | `checks.py`의 14절과 머리의 글 |
| Claude reviewer O-l(관찰): Reference 분석 5.4 (자)의 표 아래의 요약이 model의 줄의 조건 "session의 행을 만들 때"를 뺐다 | 그 구절에 조건을 넣었다: "model은 session의 행을 만들 때 payload에 있으면 그 값을 적고(위 표의 그 줄)" | Reference 분석 5.4 (자). 그 구절은 훑기가 뽑은 문장과 (b)의 쓰임의 표가 옮긴 글의 밖이어서 증거의 표는 바뀌지 않았다 |
| Claude reviewer O-m(관찰): task 기록의 `approval`에 날짜가 말로 없다(ADR-029 결정 5는 "`YES`와 날짜") | 값의 머리를 "YES 2026-12-24(소유자 지시 35의 날짜다: 그 기록의 제목과 파일 이름)"로 적었다 | `context/ACTIVE_TASKS.yaml`의 OPS-015의 `delivery.approval` |

**"고쳤다"는 작성자의 기록이다.** 7차의 관찰 가운데 Claude reviewer가 할 일이 없다고 적은 것(O-f, O-i, O-k)과 지나간 것(O-j)은 장부에 그 reviewer의 말로 적고 글을 바꾸지 않았다.

**task 기록과 인계.** task 기록의 `review`는 PENDING이다: 7차의 두 판정(PASS)을 낸 그대로 적고, 7차 뒤의 commit을 어느 reviewer도 읽지 않았다는 것을 그 까닭으로 적었다(main의 task P1-001E의 기록이 같은 경우에 한 방식이다). `ci`는 PENDING이다: `743d07a`의 run 51644192917은 성공이고(job 다섯) 지금의 head의 run은 올린 뒤에 돈다. HANDOFF와 PROJECT_STATUS에 7차와 그 뒤의 일을 적었다.

### 훑기와 대조의 결과 (7차 뒤)

목록은 일곱이다: 앞의 다섯, `743d07a`([`sweep_list_743d07a.tsv`](sweep_list_743d07a.tsv)), commit `8a73436`의 tree(그때의 [`sweep_list_final.tsv`](sweep_list_final.tsv): 그 파일은 그 뒤에 지금의 tree에서 다시 냈다). 훑기를 다시 하지 않았다: 글자가 바뀐 문장과 새 문장에 결과를 적었다. base는 `b02e29b`다(문서 넷은 그 commit에서도 `b0eca3d`와 같은 글이어서 목록은 base에 달라지지 않는다: 일곱 목록을 두 base로 만들어 견주었고 byte까지 같았다).

| 목록 | 뽑은 문장 | E에 대한 문장 | 줄로 받쳐진다 | 한정하는 꼴이다 | 항을 가리킨다 | 지금의 글에 없다 | E에 대한 문장이 아닌 것 |
|---|---|---|---|---|---|---|---|
| `857d687` | 714 | 294 | 6 | 22 | 30 | 236 | 420 |
| `6a24eab` | 760 | 260 | 9 | 35 | 46 | 170 | 500 |
| `720a888` | 955 | 344 | 105 | 90 | 54 | 95 | 611 |
| `c035415` | 1122 | 382 | 116 | 104 | 55 | 107 | 740 |
| `07d32a6` | 1263 | 413 | 146 | 139 | 117 | 11 | 850 |
| `743d07a` | 1349 | 421 | 147 | 146 | 128 | 0 | 928 |
| `8a73436`의 tree | 1378 | 421 | 147 | 146 | 128 | 0 | 957 |

- **번호가 든 문장.** 항목의 번호를 고친 문장(ADR-039의 그 줄, 차이 분석의 화면 줄, 이 README의 줄들)은 훑기의 낱말이 든 문장이 아니어서 `743d07a`의 목록에도 지금의 목록에도 뽑히지 않았다: 번호를 옮긴 것으로 결과가 달라진 문장은 0이다.
- **새 문장.** 새로 뽑힌 문장은 30개이고 모두 이 README의 문장이다: registry와 이 작업에 대한 말이어서 "E에 대한 문장이 아니다"로 적었다. `743d07a`의 목록의 문장 가운데 글자가 달라져 지금의 목록에서 빠진 것은 1개다(이 README의 문장이고 E에 대한 문장으로 적은 것이 아니었다). 7차 뒤에 "줄로 받쳐진다", "한정하는 꼴이다", "항을 가리킨다"의 수는 `743d07a`의 목록과 tree의 목록에서 같다.
- **이 수가 말하지 않는 것**은 "이 방법이 보장하지 못하는 것 (6차 뒤)"의 32 그대로다.

**인용과 읽은 범위.** `파일:줄`의 꼴로 적은 인용 1100개 가운데 Reference 분석 5.2가 읽었다고 적은 범위 밖의 것은 **0**이다. 5.2의 범위와 인용은 `743d07a`와 같다: 7차 뒤에 E의 줄을 더 읽지 않았고 인용을 더하지 않았다.

### task P1-001E의 merge 기록 뒤 (`8a73436` 뒤)

`8a73436` 뒤에 다른 기록 agent가 task P1-001E의 merge 기록을 이 branch에 commit했다(`5248481`. 조정 agent가 전했다). 그 commit은 이 task의 파일을 고치지 않았다(`git diff --name-only 8a73436 5248481`에 이 directory와 문서 넷의 파일이 0개다). 그러나 이 directory에 둔 출력 둘과 이 task의 수의 표 하나가 그 뒤의 tree와 어긋났다. 조정 agent의 지시로 그것을 맞췄다. **이 절을 담은 commit도 reviewer가 읽은 것이 아니다.** (**8차 뒤:** 그 commit `b1daf78`을 8차가 읽었다.)

- **`5248481`이 바꾼 것**(이 task의 일이 아니다): task P1-001E의 기록(DONE), BL-056의 상태(READY → PARTIALLY_IMPLEMENTED)와 칸 넷(`activation_condition`, `note`, `related_commit`, `verification_evidence`), `incremental_checks`의 한 줄, HANDOFF·PROJECT_STATUS·감사 보고의 그 task의 글, `context/evidence/P1-001E/` 아래의 파일 다섯.
- **다시 낸 출력.** `checks_output.txt`: 8의 경로 목록에 그 directory의 파일 다섯이 늘었고 기록 파일 다섯의 줄 수가 달라졌다. 결과는 `RESULT: PASS` 그대로다. `registry_rules_check.txt`: 상태의 수의 두 줄이 달라졌다(READY 26, PARTIALLY_IMPLEMENTED 4). `conservation_check.txt`는 다시 낸 출력이 둔 것과 byte까지 같아 그대로다. 훑기의 결과와 `sweep_list_final.tsv`와 `sweep_check_output.txt`는 이 절의 문장이 늘어 다시 냈다.
- **고친 수의 글.** 감사 보고의 "task OPS-015의 반영"의 "수의 변화"의 표는 오른쪽 칸의 머리가 "지금"이었다. 그 칸은 `8a73436`의 수여서 머리를 그렇게 고쳤고, READY와 PARTIALLY_IMPLEMENTED가 그 뒤에 달라졌다는 문단을 표 아래에 더했다. 같은 절의 기존 항목을 견준 문장과 첫 문단에도 그 commit을 적었다. 낱말 READY와 PARTIALLY_IMPLEMENTED를 commit `5248481`의 tree에서 찾았다(이 절을 쓰기 전이고, 그 tree의 이 README는 `8a73436`의 것이다): 그 tree의 이 README, ADR-039, HANDOFF의 "OPS-015 인계", PROJECT_STATUS의 이 task의 줄, task 기록에 그 낱말은 0번 나온다. 이 절과 아래 표는 그 뒤에 쓴 것이고 두 수를 적는다(위 "다시 낸 출력"의 줄, 표의 registry의 줄). 8차 뒤에 고쳐 적었다: 앞의 글은 찾은 범위를 적지 않고 0개라고 했다(Codex CLI의 R8-L1). HANDOFF와 PROJECT_STATUS가 registry에 대해 적는 수는 registry의 규칙 검사(R15)가 지금의 registry에서 다시 센 수와 대어 본다: 걸린 것 0이다.
- **`checks.py`는 고치지 않았다.** `5248481`이 바꾼 것을 그 script가 적어 두고 있는 곳을 찾지 못했다: 8은 base에 대어 바뀐 경로를 늘어놓고 금지 목록에 대는데, 그 directory의 파일은 그 목록의 것이 아니다. 고치지 않은 script의 출력이 PASS다.
- **task 기록은 고치지 않았다.** 그 기록의 "이 기록의 commit"과 "7차 뒤의 commit"은 `8a73436`이다. `delivery.ci`가 적는 "지금의 head"는 그 commit을 뜻했고, 지금의 head는 이 절을 담은 commit이다: 그 head의 run이 아직 없다는 것은 그대로 맞다. (**8차 뒤:** 그 기록에서 오늘 거짓이 된 문장을 고쳤다: "독립 리뷰 8차 뒤"의 O-n.)
- **앞의 표의 읽기.** "7차 리뷰 뒤에 다시 돌린 것"의 표는 `8a73436`의 tree의 것이다. 그 표의 registry의 대조, 기록 파일의 줄 수, 바뀐 경로, 더한 줄의 수는 그 tree에서 맞고, 지금의 tree의 것은 아래 표다.

**task P1-001E의 merge 기록 뒤에 다시 돌린 것**(2026-12-25. commit `b1daf78`의 tree다. 그 뒤의 tree의 것은 "8차 리뷰 뒤에 다시 돌린 것"에 있다. `make check`와 Go의 test는 돌리지 않았다).

| 검사 | 결과 |
|---|---|
| `python3 scripts/validate_bundle.py` | `PASS: …`의 한 줄, exit 0 |
| `mise exec -- make docs-check` | exit 0(`scripts/test_pr_audit.py` 66개 OK) |
| `python3 context/evidence/OPS-015/checks.py b02e29b` | `RESULT: PASS`. 다시 돌린 출력이 [`checks_output.txt`](checks_output.txt)와 byte까지 같다. 장부의 수는 "7차 리뷰 뒤에 다시 돌린 것"의 것 그대로다(장부를 고치지 않았다) |
| `python3 context/evidence/OPS-015/cite_ranges.py` | `RESULT: PASS`. 인용 1100개 가운데 5.2의 범위 밖 0. 출력은 둔 것과 같다 |
| `python3 context/evidence/OPS-015/sweep.py check b02e29b`(리뷰가 본 commit 여섯과 tree) | 일곱 다 `RESULT: PASS`. 여섯 commit의 수는 위 "훑기와 대조의 결과 (7차 뒤)"의 표와 같다. tree: 뽑은 문장 1381, E에 대한 문장 421, 줄로 받쳐진다 147, 한정하는 꼴이다 146, 항을 가리킨다 128, 지금의 글에 없다 0, E에 대한 문장이 아닌 것 960. 늘어난 문장은 이 절과 그 표의 것이고 E에 대한 문장으로 적은 것은 0개다 |
| `python3 context/evidence/OPS-009/registry_rules_check.py` | exit 0, `total flagged: 0`(항목 274, task 63. READY 26, PARTIALLY_IMPLEMENTED 4. 쓰인 예외 4). 다시 돌린 출력이 [`registry_rules_check.txt`](registry_rules_check.txt)와 byte까지 같다 |
| `python3 context/evidence/OPS-009/conservation_check.py` | exit 0, `flagged: 0`. 다시 돌린 출력이 [`conservation_check.txt`](conservation_check.txt)와 byte까지 같다 |
| registry의 대조(main `b02e29b`의 registry에 항목마다, 칸마다) | 기존 항목 271개 가운데 270개가 같고 BL-056 하나가 다르다(`5248481`: 칸 다섯). 더한 항목 셋(BL-272, BL-273, BL-274)은 `8a73436`의 것과 칸마다 같다. `incremental_checks`는 앞의 열두 줄이 같고 두 줄이 늘었다(이 task의 한 줄은 `8a73436`의 것과 같고, 다른 한 줄은 `5248481`의 것이다). task 목록: 기존 task 62개 가운데 61개가 같고 P1-001E 하나가 다르다(`5248481`). OPS-015의 기록은 `8a73436`의 것과 같다 |
| `git diff --check b02e29b`, `git diff --check b0eca3d` | 둘 다 출력 없음 |
| 시작 base와의 차이(`git diff --numstat b0eca3d -- docs/`) | Reference 분석 433 / 6, ADR-039 62 / 0, 차이 분석 48 / 0, task catalog 3 / 1. `8a73436`과 같다: **ADR-039에서 지운 줄은 0이다** |
| 합친 main과의 차이 가운데 기록 파일(`git diff --numstat b02e29b`) | `context/BACKLOG.yaml` 128 / 5, `context/ACTIVE_TASKS.yaml` 68 / 8, `context/HANDOFF.md` 10 / 3, `context/PROJECT_STATUS.md` 2 / 0, 감사 보고 84 / 12(더한 줄 / 지운 줄). `5248481`의 줄이 함께 들어 있다 |
| 금지된 경로(`checks.py`의 8) | 걸린 것 0. `b02e29b`에 대어 바뀐 경로는 이 task의 것과 `context/evidence/P1-001E/` 아래의 파일 다섯(`5248481`)이다 |
| 더한 줄 18613개의 개인 정보 검사(합친 main `b02e29b`에 대어 더한 줄이다. `5248481`의 줄이 함께 들어 있다) | 걸린 것 22. "7차 리뷰 뒤에 다시 돌린 것"의 표와 같은 것들이다: 개인 정보는 0개다 |

## 독립 리뷰 8차 뒤: 든 자리의 수정과 다시 낸 출력

8차는 7차 뒤의 commit들의 좁은 확인이었다(둘 다 `b1daf78`, 범위 `743d07a..b1daf78`. 조정 agent가 두 보고서를 전했다). 판정은 낸 그대로다: Codex CLI는 FAIL, 새 문맥의 Claude reviewer는 PASS. 장부([`review_findings.json`](review_findings.json))에 8차를 낸 그대로 적었다: 지적 65, 관찰 30. 아래는 작성 agent가 한 일의 기록이고 독립 리뷰가 아니다. **이 절을 담은 commit과 그 앞의 `b5cc64e`는 reviewer가 읽은 것이 아니다.**

| 지적 | 낸 reviewer와 심각도 | 무엇에 낸 것인가 | 지금의 상태 |
|---|---|---|---|
| R7-L1, R7-L2, R7-L3 | Codex CLI, low | 이 task | 그 reviewer가 8차에 닫았다 |
| R8-M1 | Codex CLI, medium | 이 branch가 실은 task P1-001E의 merge 기록(`5248481`): BL-056의 남은 몫을 맡은 task가 정해져 있지 않았다 | 그 기록의 작성 agent가 `b5cc64e`에서 답했다(새 task P1-001H). 그 reviewer가 아직 보지 않았다: 닫힌 것이 아니다. 이 지적이 그 reviewer의 판정을 FAIL로 둔다 |
| N13 | Claude reviewer, low | 같은 점 | 같다. 그 reviewer는 이 PR에서 필요한 것이 아니라고 적었다 |
| R8-L1 | Codex CLI, low | 이 task: 이 README의 수의 글 | 아래에서 고쳤다. 그 reviewer가 아직 보지 않았다 |
| O-l, O-m | Claude reviewer, 관찰 | 이 task | 뜻한 대로 답해졌다고 그 reviewer가 적었다 |
| O-n | Claude reviewer, 관찰 | 이 task의 task 기록 | 아래 |

- **R8-M1과 N13은 이 task의 작성 agent가 고친 것이 아니다.** 장부에는 낸 그대로 적고 처분의 kind를 `not_in_this_batch`로 두었다. 그 답이 지적을 채우는지는 그 지적을 낸 reviewer가 본다. 같은 점을 두 reviewer가 medium과 low로 매겼다: 둘 다 낸 그대로 있고 merge는 무거운 쪽이 정한다.
- **R8-L1 (1).** "task P1-001E의 merge 기록 뒤"의 "고친 수의 글"은 이 README에 READY나 PARTIALLY_IMPLEMENTED의 수를 적은 문장이 0개라고 적었는데, 그 절 자신이 두 수를 적었다. 찾은 것은 `5248481`의 tree였다: 그 범위를 적어 고쳤다.
- **R8-L1 (2).** "바꾼 파일과 까닭"의 기록 파일 다섯의 줄은 `b02e29b`에서 `8a73436`까지의 수인데 머리 글이 그 끝을 밝히지 않았다. 끝을 적었다. 수는 그대로 두었다: `git diff --numstat b02e29b 8a73436`이 그 수를 낸다(다시 돌려 대었다).
- **O-n.** 조정 agent의 지시로 task 기록의 `delivery`를 한 번 읽어 오늘 거짓인 문장을 고쳤다. `review`는 7차 뒤의 commit을 reviewer가 읽지 않았고 8차는 없다고 적고 있었다: 8차를 낸 그대로 적었다. `ci`에는 `b1daf78`의 run 51655049629(성공, job 다섯: `gh run view`로 읽었다)를 더했다. 나머지 여섯 값은 그대로다: 날짜를 붙인 말이거나 지금도 참이다. 같은 거짓 문장이 `acceptance_result`와 HANDOFF의 "OPS-015 인계"와 PROJECT_STATUS의 이 task의 줄에도 있어 함께 고쳤다. `review`와 `ci`는 PENDING 그대로다.
- **`b5cc64e`가 바꾼 것**(이 task의 일이 아니다): 새 task P1-001H, BL-056의 `related_task`와 활성화 조건과 `note`, task P1-001E의 `backlog_ids`, 그 task의 글과 증거. task는 63개에서 64개가 되었고 registry의 수는 그대로다. 이 task의 파일은 고치지 않았다(`git diff --name-only b1daf78 b5cc64e`에 이 directory와 문서 넷의 파일이 0개다).
- **다시 낸 출력.** `checks_output.txt`(7의 장부의 수, 8의 기록 파일의 줄 수, 14의 회차), `registry_rules_check.txt`(task 64). `conservation_check.txt`는 다시 낸 출력이 둔 것과 byte까지 같아 그대로다. 훑기의 결과와 `sweep_list_final.tsv`와 `sweep_check_output.txt`는 이 README의 문장이 늘어 다시 냈다. 감사 보고의 "이 표의 뒤에 달라진 수"는 고치지 않았다: 그 문단이 적는 수(READY 26, PARTIALLY_IMPLEMENTED 4, 표의 다른 줄)를 `b5cc64e`가 바꾸지 않았다.
- **`checks.py`는 고치지 않았다.** 그 script의 10은 리뷰가 본 commit을 2차부터 7차까지 적어 두고 그 목록들을 돈다. 8차가 본 `b1daf78`은 거기에 들어 있지 않고 그 commit의 목록도 두지 않았다. 14는 장부의 회차의 head를 task 기록의 `review`에서 찾고, 여덟을 다 찾는다. 그 script를 고치는 일은 조정 agent에게 먼저 알릴 일이어서 하지 않았다.

**8차 리뷰 뒤에 다시 돌린 것**(2026-12-25. 이 README를 담은 commit 직전의 tree다. `make check`와 Go의 test는 돌리지 않았다).

| 검사 | 결과 |
|---|---|
| `python3 scripts/validate_bundle.py` | `PASS: …`의 한 줄, exit 0 |
| `mise exec -- make docs-check` | exit 0(`scripts/test_pr_audit.py` 66개 OK) |
| `python3 context/evidence/OPS-015/checks.py b02e29b` | `RESULT: PASS`. 다시 돌린 출력이 [`checks_output.txt`](checks_output.txt)와 byte까지 같다. 리뷰 장부: 1차–8차, 지적 65(1차 26, 2차 6, 3차 4, 4차 8, 5차 7, 6차 8, 7차 3, 8차 3: Codex CLI medium 21·low 20, Claude reviewer medium 1·low 23), 관찰 30. 8차에서 reviewer가 앞선 지적에 낸 상태: Codex CLI는 닫힘 39, Claude reviewer는 닫힘 23, 열림 0. 작성 agent의 처분: reviewer가 닫은 것 62, 고쳤다 1(R8-L1), 이 task의 작성 agent의 것이 아닌 것 2(R8-M1, N13). 뒤의 셋은 닫힌 것이 아니다 |
| `python3 context/evidence/OPS-015/cite_ranges.py` | `RESULT: PASS`. 인용 1100개 가운데 5.2의 범위 밖 0. 출력은 둔 것과 같다 |
| `python3 context/evidence/OPS-015/sweep.py check b02e29b`(2차부터 7차까지 리뷰가 본 commit 여섯과 tree) | 일곱 다 `RESULT: PASS`. 여섯 commit의 수는 "훑기와 대조의 결과 (7차 뒤)"의 표와 같다. tree: 뽑은 문장 1384, E에 대한 문장 421, 줄로 받쳐진다 147, 한정하는 꼴이다 146, 항을 가리킨다 128, 지금의 글에 없다 0, E에 대한 문장이 아닌 것 963. `b1daf78` 뒤에 E에 대한 문장으로 적은 것은 0개 늘었다 |
| `python3 context/evidence/OPS-009/registry_rules_check.py` | exit 0, `total flagged: 0`(항목 274, task 64. READY 26, PARTIALLY_IMPLEMENTED 4. 쓰인 예외 4). 다시 돌린 출력이 [`registry_rules_check.txt`](registry_rules_check.txt)와 byte까지 같다 |
| `python3 context/evidence/OPS-009/conservation_check.py` | exit 0, `flagged: 0`. 다시 돌린 출력이 [`conservation_check.txt`](conservation_check.txt)와 byte까지 같다 |
| registry의 대조(main `b02e29b`의 registry에 항목마다, 칸마다) | 기존 항목 271개 가운데 270개가 같고 BL-056 하나가 다르다(`5248481`과 `b5cc64e`: 칸 여섯). 더한 항목 셋(BL-272, BL-273, BL-274)은 `8a73436`의 것과 칸마다 같다. `incremental_checks`는 앞의 열두 줄이 같고 두 줄이 늘었다(이 task의 한 줄은 `8a73436`의 것과 같다). task 목록: 기존 task 62개 가운데 61개가 같고 P1-001E 하나가 다르다. 는 task는 둘이다(OPS-015, 그리고 `b5cc64e`의 P1-001H). OPS-015의 기록이 `8a73436`의 것과 다른 칸은 `acceptance_result`, `delivery.ci`, `delivery.review` 셋이다(이 commit) |
| `git diff --check b02e29b`, `git diff --check b0eca3d` | 둘 다 출력 없음 |
| 시작 base와의 차이(`git diff --numstat b0eca3d -- docs/`) | Reference 분석 433 / 6, ADR-039 62 / 0, 차이 분석 48 / 0, task catalog 3 / 1. `8a73436`과 같다: **ADR-039에서 지운 줄은 0이다** |
| 합친 main과의 차이 가운데 기록 파일(`git diff --numstat b02e29b`, HEAD까지) | `context/BACKLOG.yaml` 129 / 6, `context/ACTIVE_TASKS.yaml` 91 / 9, `context/HANDOFF.md` 12 / 4, `context/PROJECT_STATUS.md` 3 / 0, 감사 보고 102 / 14(더한 줄 / 지운 줄). `5248481`과 `b5cc64e`의 줄이 함께 들어 있다 |
| 금지된 경로(`checks.py`의 8) | 걸린 것 0. `b02e29b`에 대어 바뀐 경로는 이 task의 것과 `context/evidence/P1-001E/` 아래의 파일 다섯(`5248481`, `b5cc64e`)이다 |
| 더한 줄 19153개의 개인 정보 검사(합친 main `b02e29b`에 대어 더한 줄이다. 다른 task의 두 commit의 줄이 함께 들어 있다) | 걸린 것 22. "7차 리뷰 뒤에 다시 돌린 것"의 표와 같은 것들이다: 개인 정보는 0개다 |

## merge 뒤의 기록 (2026-12-25, `main` 61699d7)

PR #54가 2026-12-25 05:42 +09:00에 `main`에 들어왔다(squash merge `61699d7`. UTC로는 2026-12-24T20:42:35Z). 이 절은 그 뒤에 merge되는 PR #56의 branch(`agent/P1-004K-1`)에서 이 task의 작성 agent가 적었다: PR은 자기의 `merged`와 `main_verified`를 채울 수 없다. 작성자의 기록이고 독립 리뷰가 아니다. **이 절을 담은 commit은 어느 reviewer도 읽지 않았다.**

- **merge의 사실.** `61699d7`의 tree가 리뷰와 CI를 지난 `cbfa420`의 tree와 같고 부모는 `b02e29b` 하나다. `cbfa420`의 CI run 51661541015는 job 다섯이 성공이다. merge 뒤 `main`의 CI run 51663670329는 성공이고 linux amd64의 job 넷이 돌았다: macos arm64 (go)는 그 run에서 skipped다(돌지 않은 것이다. workflow가 그 job을 pull_request에서만 돌린다). 감사 도구는 `MERGED_INTO_MAIN`을 낸다. 명령과 출력은 [`delivery_check.txt`](delivery_check.txt)에 있다.
- **마지막 commit의 확인(독립 리뷰 9차).** 두 reviewer가 `cbfa420`을 읽었고(범위 `b1daf78..cbfa420`) 판정은 낸 그대로다: Codex CLI PASS, 새 문맥의 Claude reviewer PASS. 조정 agent가 두 보고서를 전했고 PR의 댓글에 적었다. 장부([`review_findings.json`](review_findings.json))에 9차와 `last_confirmation`을 적었다: 지적 66, 관찰 31. 낸 reviewer가 닫은 것이 65이고 닫히지 않은 것은 R9-L1 하나다.

| 지적 | 낸 reviewer와 심각도 | 9차 뒤의 상태 |
|---|---|---|
| R8-M1 | Codex CLI, medium | 그 reviewer가 닫았다(`b5cc64e`에서). 이 task의 작성 agent가 고친 것이 아니다 |
| R8-L1 | Codex CLI, low | 그 reviewer가 닫았다(`cbfa420`에서) |
| N13 | Claude reviewer, low | 그 reviewer가 닫았다 |
| O-n | Claude reviewer, 관찰 | 뜻한 대로 답해졌다고 그 reviewer가 적었다 |
| R9-L1 | Codex CLI, low(9차의 새 지적) | task P1-001H의 `delivery.review`의 문장에 낸 것이다. 이 절을 담은 commit이 고쳤다. 그 reviewer가 아직 보지 않았다: 닫힌 것이 아니다 |
| O-o | Claude reviewer, 관찰(9차의 새 관찰) | 결함이 아니라고 적었다. 지금 고친 것이 없다 |

- **R9-L1.** task P1-001H의 `delivery.review`는 "구현한 provider가 아닌 reviewer 둘이 한다(ADR-027)"고 적고 있었다. ADR-027은 첫 reviewer에게만 다른 provider를 구하고, 둘째 reviewer는 작성자의 문맥과 결론을 받지 않은 새 문맥의 reviewer다. 그 문장은 task P1-001E의 기록 작성 agent의 글이다(`b5cc64e`): 조정 agent의 지시로 그 reviewer가 든 예문으로 고쳐 적고, 고친 날짜와 앞의 글을 그 값의 뒤에 적었다. 그 task의 다른 값은 고치지 않았다.
- **O-o.** task P1-001H는 TODO인데 `delivery`를 가졌고 그 `approval`이 `NO`로 시작한다. ADR-029 결정 5는 여덟 값의 첫 낱말로 `NO`를 받고 `approval`을 `N/A`, `PENDING`, `YES`로 푼다. diff가 없는 지금은 그 셋 가운데 참인 것이 없고, 검사 R12는 TODO인 task를 보지 않는다: 지금 고치라는 규칙을 찾지 못해 고치지 않았다. reviewer가 든 때는 그 task에 diff가 생길 때다(HANDOFF의 "OPS-015 인계"에 적어 두었다). PR의 댓글은 O-o도 merge 기록에서 고친다고 적는다: 그 문장과 다르다는 것을 이 기록의 보고에서 조정 agent에게 알린다.
- **task 기록.** status는 DONE이다. `delivery`의 `implemented`, `tested`, `pr`, `ci`, `review`, `merged`, `main_verified`에 새 값을 적고 앞의 글을 그 뒤에 두었다. `approval`은 그대로다. 위 "기록의 반영 (6차 뒤)"의 "status는 IN_REVIEW다"는 그때의 글이다.
- **registry의 항목 셋(BL-272, BL-273, BL-274)은 고치지 않았다.** 이 merge는 그 셋을 승인하지도 끝내지도 않는다: 소유자의 결정을 기다리는 그대로다. ADR-036 적용 세부 2가 task가 DONE이 되는 변경에서 채우라는 칸(`related_pr`, `related_commit`, `verification_evidence`)은 그 task가 맡았던 항목의 것이고, 이 task는 맡은 항목이 없다(`backlog_ids` 없음). `incremental_checks`에 이 merge의 한 줄을 더했다. 감사 보고의 "task OPS-015의 반영"에 "merge 뒤의 기록 (OPS-015: 2026-12-25, `main` 61699d7)"을 더했다.
- **task P1-001E의 장부.** R8-M1과 N13은 그 task의 merge 기록에 낸 것이어서 그 task의 장부(`context/evidence/P1-001E/review_findings.json`)에도 있다. 조정 agent의 지시로 그 둘을 낸 reviewer가 닫은 것으로 고쳐 적고 9차의 두 보고서를 출처로 적었다. 그 장부의 다른 지적은 건드리지 않았다.

**이 directory의 둔 출력은 `cbfa420`의 것이다. merge 뒤에 다시 내지 않았다.** `checks_output.txt`, `cite_ranges_output.txt`, `sweep_check_output.txt`, `sweep_results.tsv`, `sweep_list_final.tsv`, `registry_rules_check.txt`, `conservation_check.txt`가 그렇다.

- `checks.py b02e29b`는 `b02e29b`에 대어 바뀐 경로를 모두 읽는다. `main`에 들어간 뒤의 tree에는 다른 task의 변경이 함께 있다: 이 절을 담은 commit의 tree(PR #56의 branch다)에서 돌리면 8이 task P1-004K가 바꾼 제품 code와 test의 파일 열여섯을 금지된 경로로 낸다. 이 task의 변경 때문이 아니다. 그 script는 고치지 않았다(검증 script를 고치는 일은 조정 agent에게 먼저 알릴 일이다).
- 그 tree에서 `checks.py b02e29b`를 한 번 돌려 본 결과는 아래 표에 있다. 그 출력은 두지 않았다.
- 두 registry 검사의 둔 출력도 `cbfa420`의 것이다(항목 274, task 64). 이 절을 담은 commit의 tree의 수(항목 277, task 66)에는 task P1-004K의 기록의 것이 함께 들어 있다.
- 이 절의 문장은 훑기의 결과(`sweep_results.tsv`)에 없다: 훑기의 목록과 결과를 다시 내지 않았다.

**merge 기록의 commit 직전의 tree에서 돌린 것**(2026-12-25. `make check`와 Go의 test는 돌리지 않았다).

| 검사 | 결과 |
|---|---|
| `python3 scripts/validate_bundle.py` | `PASS: …`의 한 줄, exit 0 |
| `python3 context/evidence/OPS-009/registry_rules_check.py` | exit 0, `total flagged: 0`(항목 277, task 66) |
| `python3 context/evidence/OPS-009/conservation_check.py` | exit 0, `flagged: 0` |
| `mise exec -- make docs-check` | exit 0 |
| `git diff --check` | 출력 없음 |
| 두 context 파일(`context/BACKLOG.yaml`, `context/ACTIVE_TASKS.yaml`)과 두 장부의 JSON 읽기 | 겹친 key 없음 |
| registry의 대조(이 변경의 앞 commit `0476706`의 registry에 항목마다, 칸마다) | 항목 277개가 모두 같다. `incremental_checks`는 앞의 열아홉 줄이 같고 한 줄이 늘었다 |
| task 목록의 대조(`0476706`에 대어) | task 66개 가운데 다른 것은 둘이다: OPS-015(`status`, `acceptance_result`, `note`, `delivery`의 일곱 값)와 P1-001H(`delivery.review`) |
| `python3 context/evidence/OPS-015/checks.py b02e29b` | exit 1, `RESULT: FAIL (17)`. 열여섯은 8의 금지된 경로다(task P1-004K가 바꾼 `cmd/controlplane/`의 여덟, `internal/controlplane/`의 일곱, `internal/events/`의 하나: 이 task의 변경이 아니다). 하나는 10의 작업 tree의 훑기다: 이 절의 문장 17개에 결과가 적혀 있지 않다(훑기의 결과를 다시 내지 않았다). 리뷰가 본 commit 여섯의 훑기와 9의 인용의 검사는 `RESULT: PASS`다. 7: 1차–9차, 지적 66, 관찰 31, `well formed`. 9차에서 reviewer가 앞선 지적에 낸 상태는 Codex CLI 닫힘 41, Claude reviewer 닫힘 24다. 작성 agent의 처분: reviewer가 닫은 것 65, 고쳤다 1(R9-L1). 14: status DONE, `delivery`의 여덟 값이 모두 YES로 시작하고 `review`가 회차 아홉의 head를 든다 |
| 더한 줄의 개인 정보 검사(`0476706`에 대어 더한 줄) | 더한 줄 637개에서 걸린 것 0 |
| ADR-039 | 건드리지 않았다(`git diff --stat 0476706 -- docs/`의 출력이 없다) |

## 바꾼 파일과 까닭

이 task의 시작 base(`b0eca3d`)와의 차이다. 문서에서 지운 줄은 Reference 분석의 여섯과 task catalog의 하나뿐이다: 수와 이름을 맞췄거나 E에 대한 문장을 이어 붙인 줄이다. 아래의 기록 파일 다섯의 줄은 마지막에 합친 main `b02e29b`에서 commit `8a73436`까지의 차이다(`git diff --numstat b02e29b 8a73436`): 이 task가 그 commit까지 그 파일들에 한 일의 수다. 그 뒤의 commit들(task P1-001E의 기록인 `5248481`과 `b5cc64e`, 이 task의 그 뒤의 commit)을 넣어 HEAD를 `b02e29b`에 댄 수는 가장 뒤의 "다시 돌린 것"의 표에 있다. 8차 뒤에 고쳐 적었다: 앞의 글은 그 끝을 밝히지 않았다(Codex CLI의 R8-L1). 6차 뒤에 합친 main `e0dfb15`와의 차이는 "6차 리뷰 뒤에 다시 돌린 것"의 표에 있다.

| 파일 | 더한 줄 / 지운 줄 | 한 일 | 까닭 |
|---|---|---|---|
| `context/audits/2026-12-24_OWNER_INSTRUCTION_34.md` | 175 / 0 | 원문의 기록(새 파일) | 소유자 지시의 원문은 그 directory에 글자 그대로 둔다(지시 33의 기록과 같은 꼴) |
| `context/audits/2026-12-24_OWNER_INSTRUCTION_35.md` | 435 / 0 | 원문의 기록(새 파일) | 같다 |
| `docs/architecture/REFERENCE_ANALYSIS.md` | 433 / 6 | 5절(5.1–5.9)을 더했다(더한 줄은 처음에 320, 1차 리뷰 뒤에 355, 2차 리뷰 뒤에 383, 3차 리뷰 뒤에 396, 4차 리뷰 뒤에 410, 5차 리뷰 뒤에 424, 6차 리뷰 뒤에 433이다). 머리의 "Reference E의 추가"와 "읽는 법"의 "5절(Reference E)", "한눈에"의 E 줄, "8–9항의 수"의 E 줄과 합, "옮기면서 바꾼 것"의 E 목록, 부록의 한 줄. 고친 줄 여섯: 제목(이름 하나), "확인하지 못한 것 (넷에 공통)" → "(다섯에 공통)"과 그 아래 두 항목("네 프로젝트" → "다섯 프로젝트", 그리고 E에 대한 문장을 이어 붙였다), "한눈에" 아래의 문장(E가 차이 분석의 열에 없다는 것), 합의 줄(80 → 105) | 지시 35 §3 "분석 결과에는 다음 근거를 기록한다", §7의 문서 목록 |
| `docs/adr/ADR-039.md` | 62 / 0 | 절 "Reference E의 추가"(Reference 다섯의 표, 같은 정책, 지시 35 §6과 그 절의 대응, 가져오지 않는 기술과 걸리는 결정, 요구사항을 넘는 것, 바뀌지 않는 것). 날짜가 있는 주 셋("Reference 기반 구현 정책" 1항, 한계 16, "바꾼 문서")과 머리의 보완 한 줄 | 지시 35 §1·§4·§6·§7. 앞의 글을 고치지 않고 날짜와 함께 더했다 |
| `docs/architecture/COMMAND_CENTER_GAP.md` | 48 / 0 | 6절(E의 commit과 license, 2절의 줄 여덟에 E가 보태는 것과 빈 곳, 5절의 "넷을 함께 보아 얻은 것"에 E를 댄 것, 확인된 것이 아닌 것)과 머리의 한 줄 | 지시 35 §7. 1–3절과 5절은 시점 기록이어서 고치지 않았다. **어느 줄의 상태도 바꾸지 않았다** |
| `docs/TASK_CATALOG.md` | 3 / 1 | "Reference 기반 구현" 문단의 Reference 이름 목록에 E를 더했다(지운 한 줄이 이것이다). 그 아래에 "Reference E" 문단 하나 | 지시 35 §5 "다음 Task에 Reference E의 관련 분석을 연결한다". task를 더하지 않았고 표의 칸을 바꾸지 않았다 |
| `context/evidence/OPS-015/` | 새 directory | 이 README, 검사 script와 그 출력, 독립 리뷰의 지적과 처리의 장부(`review_findings.json`), 2차 리뷰 뒤의 훑기와 인용 대조의 script·결과·출력, 3차 리뷰 뒤의 표 셋(기대는 줄의 목록, 갈래의 표, 흐름과 단언의 표), 4차 리뷰 뒤의 결론의 표, 5차 리뷰 뒤의 항의 표와 (b)의 쓰임의 표 | 증거 |
| `context/BACKLOG.yaml` | 117 / 0 | 6차 리뷰 뒤: 항목 셋(BL-272, BL-273, BL-274)과 `incremental_checks`의 한 줄. 7차 뒤: 번호를 옮겼고, 셋의 `source_adr`의 절 번호와 둘의 `description`의 첫머리를 고쳤다 | ADR-039 "Reference E의 추가" 5, 지시 35 §5와 §7("관련 Backlog"). 7차 뒤에 절 번호를 고쳤다: 앞의 글은 §6이었다(Codex CLI의 R7-L1) |
| `context/ACTIVE_TASKS.yaml` | 60 / 0 | 6차 리뷰 뒤: task OPS-015의 기록. 7차 뒤: 7차의 기록, 항목의 번호, `approval`의 날짜 | ADR-029 결정 5(`delivery`의 여덟 값) |
| `context/HANDOFF.md` | 8 / 2 | 6차 리뷰 뒤: "OPS-015 인계"와 registry의 수의 문장. 7차 뒤: main의 글 위에 다시 놓았고 7차의 기록과 번호를 적었다 | AGENTS.md(context의 갱신). 수의 문장은 registry에서 다시 센 수와 같아야 한다(규칙 검사의 R15) |
| `context/PROJECT_STATUS.md` | 1 / 0 | 6차 리뷰 뒤: 2026-12-25의 줄. 7차 뒤: main의 줄 뒤에 다시 놓았고 7차의 기록과 번호를 적었다 | 같다 |
| `context/audits/2026-12-23_BACKLOG_AUDIT.md` | 66 / 9 | 6차 리뷰 뒤: "task OPS-015의 반영", 수의 문장, 표 둘의 줄 여섯. 7차 뒤: main의 글 위에 다시 놓았고 수를 다시 셌으며, 절에 번호를 옮긴 것과 절 번호의 고침을 적었다 | 앞선 반영(OPS-014)이 한 방식 그대로다. 규칙 검사의 R15 |

## 지시 35의 절과 바꾼 곳

| 지시 35 | 한 일과 그 자리 |
|---|---|
| §0 기존 개발 작업의 연속성 유지 | 문서만 바꿨다. P1의 범위, 진행 중인 task, gate, backlog registry, task 목록을 건드리지 않았다 |
| §1 공식 Reference E 추가 | ADR-039 "Reference E의 추가" 1(Reference 다섯의 표, E의 저장소·commit·license). Reference 분석의 제목, "한눈에", 5.1 |
| §2 주요 분석 대상 | Reference 분석 5.4(영역별로 E가 실제로 하는 것과 하지 않는 것). 그 목록은 볼 것의 목록이고 요구사항이 아니다(ADR-039 "Reference E의 추가" 5). 요구사항 id를 더하지 않았다. **4차 뒤:** 5.4가 그 목록의 대상을 모두 같은 깊이로 적는 것이 아니다. 3차 뒤에 "여기서 더 분석하지 않았다"로 줄인 대상이 있다(Reference 분석 5.7의 목록: resume과 재연결, agent별 model과 background agent의 표시, 사용량 한도의 상태와 초기화 시각, Sessions 화면의 filter와 화면 폭이 그 가운데 있다). 그 대상에 대해 이 저장소의 문서는 E가 어떻게 하는지를 말하지 않는다. 4차 뒤에 되살리지 않았다(Claude reviewer의 N5) |
| §3 실제 Source Code 분석 의무 | Reference 분석 5.1(URL, commit), 5.2(확인한 파일과 깊이), 5.3(module, interface, function), 5.4(내부 동작), 5.5(장점과 한계. **4차 뒤:** 지시가 든 관점 열을 틀로 썼고 열을 모두 같은 깊이로 분석한 것이 아니다. 3차 뒤에 줄인 관점은 셋째(동시성 및 병렬 처리), 넷째(성능 및 자원 사용), 열째(테스트 전략 및 회귀 방지)이고, 여섯째(플랫폼 호환성)는 CI의 job 하나와 process probe만 적는다. 셋째는 4차 뒤에 5.2에 있던 줄이 보이는 것만 짧게 되살렸다. 나머지 여섯에는 판정이 기대는 서술이 남아 있다. 앞의 글은 "관점 열"이라고만 적어 열을 다 분석한 것으로 읽혔다: Claude reviewer의 N5), 5.6·5.8(AEOS와의 차이, 채택·바꿔서 채택·채택하지 않음과 근거), 5.9(ADR, Requirement ID, Task ID), 5.7(확인하지 못한 것: "실제로 확인하지 않은 구현이나 동작을 확인한 것으로 기록하지 않는다.") |
| §4 통합 원칙 | ADR-039 "Reference E의 추가" 4(가져오지 않는 기술 여덟과 그 근거의 종류). 새 원칙을 적지 않았다: 지시가 든 원칙은 결정 2–8과 명세에 이미 있다(아래 "작성자의 읽기" 8) |
| §5 Phase별 task 연계 | Reference 분석 5.9의 "관련 task" 표, task catalog의 "Reference E" 문단, ADR-039 "Reference 기반 구현 정책" 1항의 주. 지시가 든 열두 id는 모두 catalog에 있다(번호는 같고 이름이 다르다). P3-003은 1차 리뷰 뒤에 E의 관련 task에 넣었다(dashboard가 다시 뜰 때 맞춰 보는 것과 늦게 온 event의 처리. 인계에 해당하는 것은 E의 읽은 범위에서 보지 못했다). P2-004는 지금의 분석이 대응하는 구현을 찾지 못했다는 기록으로 두었고, 그 task가 시작할 때 확인한다. "P4 이후"의 일곱 항목은 Reference 분석 5.9의 끝 문단에 가장 가까운 자리만 적었다 |
| §6 구현 단계에서의 Reference 활용 | ADR-039 "Reference E의 추가" 2·3(순서 여덟과 "Reference 기반 구현 정책"의 항의 대응). 새 절차를 적지 않았다 |
| §7 프로젝트 영구 반영 | 아래 표 |
| §8 개발 생산성과 보고 | 보고 일곱 항목은 아래 "보고 일곱 항목"에 있다. 일정에 더하는 것이 없다 |

## 지시 35 §7의 문서 목록

"필요한 범위에서 다음 문서를 갱신한다."의 아홉 줄이다. "기존 문서의 공통 정책이 Reference E를 이미 포괄한다면 정책을 중복 작성하지 않고 해당 정책을 참조한다"에 따라, 이미 E를 포함하는 글은 고치지 않았다.

| 지시의 줄 | 판단 | 자리 |
|---|---|---|
| REFERENCE_ANALYSIS.md | **바꿨다** | 5절과 그 문서의 수 |
| COMMAND_CENTER_GAP.md | **바꿨다** | 6절과 머리의 한 줄 |
| ADR-039 관련 Reference 목록 | **바꿨다** | "Reference E의 추가" 1의 표, "Reference 기반 구현 정책" 1항의 주 |
| 관련 Architecture 및 Specification | 이미 포함한다. 바꾸지 않았다 | `docs/specifications/`와 `docs/architecture/ARCHITECTURE.md`, PRD, 로드맵에 Reference를 수나 이름으로 드는 문장이 없다(검색: 아래 "돌린 검사"). UI 명세의 한 줄은 "Reference 프로젝트의 화면을 본뜨지 않는다"이고 E에도 그대로다 |
| TASK_CATALOG.md | **바꿨다** | "Reference 기반 구현" 문단의 이름 하나와 "Reference E" 문단 |
| 관련 Phase Prompt | 이미 포함한다. 바꾸지 않았다 | `prompts/phases/P2.md`–`P7.md`는 "그 기능에 관련된 Reference가 있으면"이라고만 적는다(아래 "gate 파일에서 바꾼 줄") |
| 관련 Backlog | registry에 항목 셋을 적었다(6차 리뷰 뒤. 지금의 번호는 BL-272, BL-273, BL-274이고 7차 뒤에 옮긴 것이다) | 아래 "backlog 후보"와 "기록의 반영 (6차 뒤)". 적는 자리는 registry(`context/BACKLOG.yaml`) 하나다. 6차 리뷰까지는 열려 있는 다른 변경이 그 파일을 고치고 있어서 적지 않았다(ADR-039 "Reference E의 추가" 5) |
| 구현 및 검증 절차 | 이미 포함한다. 바꾸지 않았다 | `prompts/roles/coding.md`와 [자체 개발 runbook](../../../docs/SELF_DEVELOPMENT_RUNBOOK.md)의 줄은 "관련 Reference"라고만 적고 절차는 ADR-039의 그 절을 가리킨다 |
| 필요한 Agent 공통 지침 | 이미 포함한다. 바꾸지 않았다 | AGENTS.md "Reference 기반 구현", CLAUDE.md의 그 줄, `prompts/MASTER_PROMPT.md`의 10. 세션 재시작, context 압축, agent와 provider의 교체, 장비 사이의 인계, P4부터의 내부 Orchestrator에도 유지된다는 것은 그 줄들과 ADR-039의 그 절이 이미 적는다 |

## Reference 기반 구현 정책의 기록

이 task는 문서와 기록만 바꾸는 task여서 그 정책의 대상이 아니다(ADR-039 "Reference 기반 구현 정책" 1항). 그래도 그 절 4항이 적으라고 한 다섯을 적는다.

- 관련 Reference: E. Claude Code Agent Monitor, https://github.com/hoangsonww/Claude-Code-Agent-Monitor
- 분석한 commit SHA: `d0af34a68472921bd7e1689a67d2e2a1702800aa`(commit 날짜 2026-12-07T08:31:26-08:00, release v2.5.1을 합친 commit). license는 MIT다(그 commit의 `LICENSE` 파일이 적은 것).
- 주요 파일: 아래 "읽은 깊이"와 Reference 분석 5.2.
- 채택 여부: Reference 분석 5.8의 "판정" 열. 생각 25개 가운데 채택 0, 바꿔서 채택 1, 채택하지 않음 7, 대응하는 결정 없음 6, 갈림 11. **"채택"과 "바꿔서 채택"은 AEOS의 결정 문서에 같은 쪽의 결정이 있다는 뜻이고 구현되어 있다는 뜻이 아니다**(그 문서의 "판정의 뜻").
- 기술적 판단 근거: 같은 표의 "AEOS의 근거와 다른 점" 열과 ADR-039 "Reference E의 추가" 4.
- E의 code, test의 본문, schema, 화면의 글과 asset을 이 저장소에 넣지 않았다. E를 설치·build·실행하지 않았고 E의 script를 실행하지 않았다.

## 조사 기록에서 옮겨 온 것

E의 분석은 조사 agent가 이 task 전에 한 번 한 것이다. 그 기록은 이 저장소에 파일로 넣지 않았고, 저장소에 필요한 것을 Reference 분석 5절과 이 README에 옮겼다. 처음 넣을 때(`04806ee`까지) 작성 agent는 그 분석을 다시 하지 않았다: clone에서 한 것은 아래 "돌린 검사"의 셋(clone의 상태, 인용한 자리의 대조, 식별자의 대조)과 줄 번호 넷의 확인뿐이었다. **1차 독립 리뷰 뒤에는 판정이 기대는 문장의 source를 같은 commit의 clone에서 다시 읽었다**(아래 "독립 리뷰 1차와 그 뒤의 수정"). 읽기만 했고 아무것도 실행하지 않았다.

### 읽은 깊이

조사 agent의 표와 작성 agent가 다시 읽은 범위는 Reference 분석 5.2에 한 표로 있다: 둘째 열이 조사 agent의 기록 그대로이고, 셋째 열이 1차 리뷰 뒤에 작성 agent가 다시 읽은 범위, 넷째 열이 test를 읽은 깊이다. 같은 표를 여기에 다시 적지 않는다(두 곳이 어긋나지 않게 하려는 것이다. `04806ee`의 이 README에는 조사 agent의 표가 그대로 있었다). 그 표에 적힌 범위 밖은 읽지 않은 것이다.

### 확인하지 못한 것

Reference 분석 5.7이 기준이다. 1차 리뷰 뒤에 고쳤다: 다시 읽은 뒤에도 읽지 않은 범위를 줄 번호로 적고, provider의 동작에 대한 문장이 E의 code와 주석에서 온 것임을 적는다. **그 목록의 어느 것도 저장소의 어느 문서에 확인된 것으로 적지 않았다.** 같은 목록을 여기에 다시 적지 않는다.

이 가운데 저장소의 글에 표시를 붙여 둔 것:

- **공식 hook 문서와의 대조.** 조사 agent는 그 문서를 요약하는 도구를 거쳐 읽었다(page의 글자 308,565 가운데 앞 300,000이 그 도구에 들어갔고 끝 8,565는 읽지 않았다). Reference 분석은 그 대조에서 온 문장마다 **[요약]**을 붙였고(5.4 (자), 5.7, 5.8), ADR-039 한계 16과 차이 분석 6절의 "확인된 것이 아닌 것"이 같은 것을 적는다. **P2-002가 공식 문서의 원문과 실제 CLI로 다시 확인한다.** 그 전에는 그 대조의 어느 줄도 설계의 근거가 아니다.
- **E의 test.** 실행하지 않았다. 단언까지 읽은 test 파일은 넷이다(`awaiting-subagent-guard.test.js`와 `codex-ingest-retry-budget.test.js`는 전체, `usage-dedup.test.js`와 `codex-ingest.test.js`는 일부: Reference 분석 5.2). 나머지는 머리말과 case의 이름까지만 읽었다. 저장소의 어느 문장도 E의 test가 지난다고 적지 않는다.
- **provider의 동작.** "hook이 usage를 주지 않는다", `notification_type`의 값과 뜻, `SubagentStop`의 payload에 `agent_id`가 있다는 것처럼 provider가 무엇을 내는지에 대한 문장은 E의 code와 주석이 그렇게 다룬다는 뜻으로만 적었다. 공식 문서와 실제 CLI로 확인하는 것은 P2-002, P2-003, P2-004가 앞으로 할 일이다.
- **(b)의 표시.** E가 CLI의 transcript·session·rollout 파일, Codex home의 색인 파일, 상태 DB, process 목록을 읽는 일을 Reference 분석 5절에서 (b)로 표시했다(**5차 뒤에 고쳤다**: 앞의 글은 "…에서 온 값은"이었다. 표시의 뜻은 그 문서의 "읽는 법"에 있다). AEOS는 그 출처를 쓰지 않는다(지시 35 §4). (b)는 확인을 기다리는 표시가 아니다. Codex의 처리에서 (b)를 붙인 자리와 붙이지 않은 자리는 Reference 분석의 동-48–동-51에 있다.

### 조사 기록의 번호와 참-n·피-n

조사 기록은 E의 기술 스물다섯에 1–25의 번호를 붙였다. Reference 분석 5.6과 5.8은 1–4절의 꼴에 맞춰 다시 붙였다: 조사가 "채택하지 않음"으로 적은 일곱이 피-n이고 그 밖의 열여덟이 참-n이다. "조사의 판정"은 조사 기록의 글 그대로이고, "판정"은 작성 agent가 Reference 분석의 "판정의 뜻"에 따라 AEOS의 결정 문서에 대어 적은 것이다. 둘이 다르면 "판정"이 기준이다(Reference 분석 5.8). **아래 표의 이름 여섯(8, 11, 14, 20, 22, 24번)은 1차 리뷰 뒤에 고친 이름이다**: 조사 기록이 붙인 이름이 source가 보이는 것보다 넓거나 달랐다. 조사의 이름은 Reference 분석 5.8의 "조사의 판정" 칸에 함께 적었다. 번호와 판정 열의 낱말은 달라지지 않았다. **5번(참-4)의 이름은 5차 리뷰 뒤에 고쳤다**: 앞의 이름은 "…`compact`면 상태를 바꾸지 않는 것"이었고 그 갈래 하나의 예외를 그 event 전체의 것으로 읽게 했다(Codex CLI의 R5-M2). **아래 표의 "생각"은 이름이고 E가 하는 일의 서술이 아니다**: 한정과 조건은 Reference 분석 5.6이 이름마다 든 항에 있다.

| 조사 기록의 번호 | Reference 분석의 줄 | 생각 | 조사의 판정 | 판정 |
|---|---|---|---|---|
| 1 | 참-1 | 기다림에 이유를 붙이고, 어느 event가 어느 기다림을 풀 수 있는가를 규칙으로 두는 것 | 바꿔서 채택 | 갈림 |
| 2 | 참-2 | main이 사용자를 기다리는 동안 subagent의 활동이 그 표시를 지우지 못하게 하는 guard | 바꿔서 채택 | 갈림 |
| 3 | 참-3 | `notification_type`으로 사용자가 해야 하는 일인가를 가르는 것(`quota_auto_resume_*` 포함) | 채택(규칙) | 갈림 |
| 4 | 피-1 | 모르는 `Notification`을 message 문장의 정규식으로 판정하는 것 | 채택하지 않음 | 채택하지 않음 |
| 5 | 참-4 | `SessionStart`의 `source`가 `compact`일 때 그 갈래가 main을 working으로 올리지도 기다림을 두지도 않는 것(그 갈래의 예외다) | 채택(규칙) | 대응하는 결정 없음 |
| 6 | 참-5 | 끝난 session에 늦게 온 event가 그 session을 되살리는 것 | 바꿔서 채택 | 대응하는 결정 없음 |
| 7 | 참-6 | hook의 전달이 CLI를 막지 않는 것(보내고 잊기) | 바꿔서 채택 | 바꿔서 채택 |
| 8 | 참-7 | hook 설치 도구의 동작 셋(명령 문자열로 자기 항목을 알아보고 그 항목을 통째로 바꾼다, handler 파일이 없으면 아무 일도 하지 않는다, container 안에서는 거절한다) | 대응하는 결정 없음 → 결정 대기 | 대응하는 결정 없음 |
| 9 | 피-2 | transcript에서 token 사용량을 읽는 것 | 채택하지 않음 | 채택하지 않음 |
| 10 | 참-8 | 사용량 중복 제거(key는 provider의 message id, 마지막 기록이 맞다, 한정된 창) | 바꿔서 채택 | 대응하는 결정 없음 |
| 11 | 참-9 | 누적 총량을 high-water mark로 두는 것(새 값이 작으면 모자란 만큼을 baseline에 둔다)과, 범위가 다른 writer가 한 bucket에 쓸 때 예전 식이 부푼 사고의 기록 | 바꿔서 채택 | 대응하는 결정 없음 |
| 12 | 참-10 | 가격 bucket(model·speed·geo·tier)과 계산한 비용 | 바꿔서 채택 | 갈림 |
| 13 | 피-3 | transcript를 다시 읽어 오류와 취소를 아는 watchdog | 채택하지 않음 | 채택하지 않음 |
| 14 | 참-11 | 오류는 끝에 남아 있을 때만 오류로 두는 것과, 같은 오류의 기록을 요약 문장마다 하나만 남기는 것(되풀이를 세지 않는다) | 채택(규칙) | 갈림 |
| 15 | 참-12 | working인데 오래 조용할 때의 판정에서 빼는 조건 | 바꿔서 채택 | 갈림 |
| 16 | 참-13 | probe의 세 값("알 수 없으면 아무것도 바꾸지 않는다")과, process 목록으로 생존을 판정하는 방법 | 채택(원칙) / 채택하지 않음(방법) | 갈림 |
| 17 | 참-14 | 종료의 유실을 watchdog이 닫고 "만들어 낸 종료"로 남기는 것, 잘못 닫으면 다음 event가 되살리는 것 | 바꿔서 채택 | 갈림 |
| 18 | 참-15 | 알림 규칙과 범위별 cooldown, 수집의 길 밖에서 하는 평가 | 바꿔서 채택 | 갈림 |
| 19 | 참-16 | frame은 신호이고 자료는 다시 읽는 것, 화면이 짧은 창으로 묶어 다시 읽는 것 | 이미 있음 + 채택(묶음) | 갈림 |
| 20 | 참-17 | agent의 tree, session의 drill-down, Kanban(Sessions board의 waiting 열은 기다림 표시에서 만든다) | 바꿔서 채택 | 갈림 |
| 21 | 참-18 | 분석 화면(tool의 흐름, model의 위임, 오류의 전파, subagent의 효과, compaction의 영향, 동시 실행, 협업 network) | 대응하는 결정 없음 | 대응하는 결정 없음 |
| 22 | 피-4 | subagent의 JSONL, workflow journal, Codex의 rollout·session 색인 파일·상태 DB·process 목록, Cursor의 상태 DB를 읽는 것 | 채택하지 않음 | 채택하지 않음 |
| 23 | 피-5 | hook payload 전체와 prompt의 앞부분을 저장하는 것 | 채택하지 않음 | 채택하지 않음 |
| 24 | 피-6 | 사용자·역할·장비의 신원 없이 공유 token으로 막는 접근 통제(기본은 token 없이 loopback), 그 token이나 SSH로 하는 원격 수집 | 채택하지 않음 | 채택하지 않음 |
| 25 | 피-7 | CLI를 `-p`와 stream-json으로 띄우는 기능과 느슨한 기본 권한 mode | 채택하지 않음(새것 없음) | 채택하지 않음 |

### 보고 일곱 항목 (지시 35 §8)

조사 agent의 기록을 옮긴 것이다(1차 리뷰 뒤에 1, 2, 5, 6, 7을 고친 source의 서술에 맞췄다). 번호는 지시 35 §8의 순서다. 작성 agent가 더한 것: 1과 4의 끝 문장, 5의 P3-002(조사 기록의 표에는 있고 그 항에서 빠져 있었다), 6의 끝 항목(조사 기록의 표가 "채택하지 않음"으로 적은 것이다)과 가리키는 자리. 3의 "AEOS에 이미 구현된 부분"은 조사 agent가 base의 tree에서 읽은 것이고 작성 agent가 다시 검증하지 않았다. **5차 뒤:** 1, 2, 6이 드는 E의 기술은 이름이다. 한정과 조건은 Reference 분석 5.6이 이름마다 든 항에 있다.

1. **추가로 발견한 유용한 기술.** 기다림의 이유를 싣고 "어느 event가 어느 기다림을 풀 수 있는가"를 actor로 가르는 guard, hook이 준 종류 값(`quota_auto_resume_*`의 값 셋 포함: 그 가운데 하나의 뜻은 E의 주석과 공식 문서의 요약이 다르게 적는다)에 의한 분류, 실행 중 compaction의 예외, provider의 message id를 key로 한 사용량 중복 제거와 그때까지의 최댓값을 지키는 총량, "알 수 없으면 바꾸지 않는다"는 probe의 세 값, 지나간 오류가 상태를 붙잡지 않는 규칙. 어느 것도 AEOS에 구현된 것이 아니다: 판정은 Reference 분석 5.8에 있다.
2. **A–D와의 차별점.** A–C는 CLI를 직접 띄워 구조화된 stream으로 몰고, D는 terminal과 telemetry 수신이다. E의 중심은 사용자가 따로 돌리는 CLI를 hook으로 관측하는 것이다(직접 띄우는 기능도 있고 일부만 읽었다: Reference 분석의 동-45). 상태 규칙의 사고 이력이 주석과 회귀 test에 남아 있다(**4차 뒤:** 이 문장은 조사 agent의 기록의 말이다. Reference 분석에서 그 서술은 3차 뒤에 기대는 줄이 없어 뺐고, 지금의 분석이 받치는 말이 아니다: Claude reviewer의 관찰 O2). 반면 hook이 주지 않는다고 E가 본 것을 CLI의 파일과 process 목록에서 얻는 자리가 있다: Reference 분석이 (b)로 적은 항이다(동-39의 (1), 동-26, 동-29, 동-23: 항마다 읽은 줄이 어디까지인가가 그 항에 있다). Codex의 처리에서 값이 오는 곳은 동-63과 동-48–동-51에 있다(**5차 뒤:** 이 두 문장을 그 항을 가리키는 글로 바꿨다).
3. **AEOS에 이미 구현된 부분.** event의 순번, 변경과 같은 transaction에서의 기록, 이어 받기, resync, 느린 reader 끊기(조사는 이 부분이 E보다 강하다고 적었다). 계약의 글로는 세션 상태 열일곱, 생존과 진행의 분리, SUSPECTED_STALL, 값 구분 넷이 이미 있다. **세션·run·hook·사용량의 code는 아직 없다(P2).**
4. **추가로 반영할 설계·개발 사항.** 새 요구사항이 아니라 기존 task가 계약을 정할 때 볼 것이다: event 종류와 actor id의 자리(P2-001), 기다림을 푸는 규칙과 되살리는 규칙(P2-012), 사용량 중복 제거의 key와 baseline(P2-013), 정체 표시에서 빼는 조건과 알림의 cooldown(P3-005). Reference 분석 5.8이 "대응하는 결정 없음"으로 적은 자리들이고, 이 변경은 그것을 요구사항이나 수용 기준으로 만들지 않았다.
5. **관련 task와 Phase.** 지시의 열두 id가 모두 catalog에 있다. 더 닿는 것은 P2-005, P2-006, P2-008, P3-002, P6-004다. P3-003에 닿는 것은 dashboard가 다시 뜰 때 상태를 맞춰 보는 것과 늦게 온 event의 처리다(인계에 해당하는 것은 E의 읽은 범위에서 보지 못했다). P2-004에 대응하는 구현은 지금의 분석이 찾지 못했다: 그 task가 시작할 때 확인한다. 표는 Reference 분석 5.9다.
6. **채택하지 않는 기술과 사유.** transcript·rollout·색인 파일·상태 DB·process 목록 읽기(공개 계약이 아닌 자료), 문장 정규식에 의한 상태 판정, hook payload 전체와 prompt의 저장, 추론에 의한 subagent 귀속, 공유 token과 SSH에 기대는 접근 통제와 원격 수집(E에 인증이 없어서가 아니라 AEOS의 신원과 권한의 구조가 다르다), Node·SQLite·express의 stack, CLI를 `-p`로 띄우는 기능. 근거와 그 종류는 ADR-039 "Reference E의 추가" 4의 표다.
7. **일정에 미치는 영향.** 없다. P1의 범위에 더하는 것이 없고 새 task도 없다. P2-002가 시작할 때 볼 공식 hook의 확인 목록(Reference 분석 5.4 (자))이 생겼을 뿐이다. 소유자의 결정이 필요한 것은 아래 backlog 후보 셋이고 모두 뒤 Phase의 것이다. Worker가 hook을 받는 길은 정해진 것도 승인된 것도 없는 설계의 질문이다(아래 "backlog 후보"의 둘째 표): `04806ee`의 이 README가 "이미 BL-077·BL-227의 답을 기다리고 있다"고 적은 것은 틀린 말이었다.

## gate 파일에서 바꾼 줄

**없다.** AGENTS.md, CLAUDE.md, GEMINI.md, `prompts/` 아래의 어느 파일도, `policies/`, `.github/`, `scripts/`, Makefile도 바꾸지 않았다(`git diff --numstat`의 출력에 그 경로가 없다: 아래 "돌린 검사").

바꾸지 않은 까닭: 그 글들은 Reference를 수나 이름으로 들지 않고 "관련 Reference"라고만 적는다. E가 더해져도 거짓이 되는 문장이 없고 E를 빼는 문장이 없다. base에서 그 낱말이 있는 줄은 다음이다(프로젝트의 이름, "A–D", "넷"으로 검색한 결과는 이 파일들에서 0줄이다).

| 파일과 줄 | 글 |
|---|---|
| `AGENTS.md:25` | "개발 task를 시작할 때 그 기능에 관련된 Reference가 있으면 일곱 단계를 한다 …" |
| `CLAUDE.md:15` | "P2부터의 개발 task를 시작할 때 관련 Reference가 있으면 그 절의 일곱 단계를 하고 …" |
| `prompts/MASTER_PROMPT.md:12` | "그 기능에 관련된 Reference가 있으면 일곱 단계 …" |
| `prompts/phases/P2.md:31`, `P3.md:25`, `P4.md:32`, `P5.md:29`, `P6.md:28`, `P7.md:24` | "이 Phase의 개발 task는 시작할 때 그 기능에 관련된 Reference가 있으면 일곱 단계를 한다 …"(P2는 같은 뜻의 문장이 그 줄의 뒤쪽에 있다) |
| `prompts/roles/coding.md:4` | "그 기능에 관련된 Reference가 있는지를 먼저 확인한다 …" |
| `docs/SELF_DEVELOPMENT_RUNBOOK.md:41`(gate 파일은 아니다) | "그 task의 기능에 관련된 Reference가 있는지를 확인하고 …" |

기준 문서인 ADR-039 "Reference 기반 구현 정책" 1항이 Reference를 "지시 28이 든 넷(Overseer, Trizano, Paseo, Agent Dashboard)과 소유자가 뒤에 더하는 것"이라고 이미 적는다. GEMINI.md에는 Reference에 관한 줄이 없다(base에서도 없었다).

## backlog 후보 (registry에 적었다: BL-272, BL-273, BL-274. 번호는 7차 뒤에 옮긴 것이다)

**후보는 셋이고 registry(`context/BACKLOG.yaml`)에 항목으로 적었다(6차 리뷰 뒤, 2026-12-25): 분석 화면 일곱은 BL-272, 사용자가 만드는 알림 규칙과 webhook 전달은 BL-273, Kanban 꼴의 화면은 BL-274다.** 적은 뒤에는 그 항목이 기준이다: 아래 표는 분류의 근거를 적어 둔 기록이고, 표의 글은 적기 전의 것 그대로 두었다. 표와 항목이 다른 곳은 둘이다(7차 뒤: 셋째가 생겼다. 분석 화면의 항목과 알림 규칙의 항목의 description의 첫머리는 E에서 읽은 것의 세기로 고쳐 적었다: Codex CLI의 R7-L2. 표의 글은 그대로다). 표는 "target은 소유자의 답에 달렸다"고 적고 항목은 묻는 때의 목표로 Phase 하나를 적는다. 표는 관련 요구사항으로 CC-08과 CC-07을 들고 항목은 그것을 description에 적는다. 까닭은 위 "기록의 반영 (6차 뒤)"에 있다. 분류는 ADR-036 결정 6과 적용 세부 3에 대어 본 작성 agent의 읽기이고(조사 agent의 읽기와 같다), 적을 때 다시 보았다: 셋 다 그대로 `decision`이다. 6차 리뷰까지 이 문단은 "아직 적지 않았다"였다: 그 파일을 고치는 다른 변경이 열려 있었다.

| 후보 | 제안하는 값 | 까닭 |
|---|---|---|
| **분석 화면 일곱**: tool event 사이의 전이, model의 위임, 오류의 전파, subagent의 효과, compaction의 영향, 동시 실행의 평균 구간, 협업 network | category `feature`, priority `Enhancement`, status `NEEDS_APPROVAL`, `approval_required: decision`, target은 소유자의 답에 달렸다(가장 가까운 자리는 P6-004와 P3-008). 근거: 지시 35 §2의 "Observability 및 Analytics"·"Command Center 및 UI/UX", Reference 분석 5.8의 참-18. 관련 요구사항: CC-08(가장 가까운 것이고 그 요구사항에 이 화면들은 없다) | 새 제품 요구사항이다(적용 세부 3: 새 제품 요구사항이 들어 있으면 `decision`). 하위 요구사항과 UI 명세의 화면 열아홉에 없다. 물을 것: 이 화면들을 요구사항으로 들일지, 들인다면 어느 Phase에. 답 전에 볼 것: E의 그 집계가 무엇을 읽고 그 값이 어느 길로 들어오는지는 Reference 분석의 동-44(집계), 동-39(사용량이 들어오는 길), 동-25(workflow의 수집)가 적는다. 그 가운데 CLI의 파일을 읽어 얻는다고 그 항이 적은 것은 AEOS가 쓰지 않는 출처다. **5차 뒤에 이 자리를 그 항을 가리키는 글로 바꿨다**: 4차 뒤의 글은 workflow의 수집이 inner agent의 파일을 읽는다고 적었고 그 항보다 셌다(Codex CLI의 R4-M2의 열린 부분, Claude reviewer의 N8). 그 앞의 글은 "E의 값 가운데 token에서 온 것과 workflow의 값"을 통틀어 한 출처로 적었다(R4-M2). 공식 event만으로 그 값을 채울 수 있는지가 먼저이고, 채울 수 없는 값은 UNSUPPORTED다 |
| **사용자가 만드는 알림 규칙과 webhook 전달** | category `feature`, priority `Enhancement`, status `NEEDS_APPROVAL`, `approval_required: decision`, target은 소유자의 답에 달렸다(가장 가까운 자리는 P3-005). 근거: Reference 분석 5.8의 참-15. 관련 요구사항: CC-07(가장 가까운 것이고 그 요구사항에 이 기능은 없다) | 새 제품 요구사항이고, webhook으로 밖에 보내는 것은 외부 전송이다(AGENTS.md: 권한·승인 없이 금지). 알림이 watchdog의 기본 조치라는 것과 알림의 중복을 줄이는 것은 이미 명세에 있고 이 후보의 범위가 아니다. **4차 뒤에 더했고 5차 뒤에 가리키는 글로 바꿨다**: E에서 읽은 것과 읽지 않은 것은 Reference 분석의 동-32가 적는다. 이 후보는 E에 그 기능이 어떻게 구현되어 있는지에 기대지 않는다: 들일지 말지를 묻는 것이다 |
| **Kanban 꼴의 화면**(session이나 agent를 상태의 열로 나누어 보는 board). 1차 리뷰 뒤에 더했다: 차이 분석 6절과 Reference 분석 5.8의 참-17은 처음부터 이것을 후보로 적었는데 이 표에 빠져 있었다 | category `feature`, priority `Enhancement`, status `NEEDS_APPROVAL`, `approval_required: decision`, target은 소유자의 답에 달렸다(가장 가까운 자리는 P2-014와 P3-008). 근거: 지시 35 §2의 "Command Center 및 UI/UX", Reference 분석 5.8의 참-17. 관련 요구사항: CC-08(가장 가까운 것이다. 세션과 Agent의 목록과 상태를 보이는 것은 그 요구사항과 UI 명세에 있고, board의 꼴은 없다) | UI 명세의 화면 열아홉에 그 꼴의 화면이 없다. 새 화면을 들이는 것이어서 `decision`으로 읽었다. 물을 것: 기존 화면(`/sessions`, `/agents`)의 보기 방식 하나로 둘지, 새 화면으로 둘지, 두지 않을지. 기존 화면의 보기 방식으로 정해지면 새 요구사항이 아니라 그 화면의 task(P2-014, P3-008)의 설계다. E의 그 화면에서 읽은 것은 Reference 분석의 동-47이 적는다. E의 화면을 본뜨지 않는다(UI 명세 "UI original design") |

새 항목으로 제안하지 않는 것:

| 것 | 까닭 |
|---|---|
| Worker가 provider의 hook을 받는 길(사용자의 CLI 설정에 hook을 적어 넣는 설치 포함) | **정해진 것도 승인된 것도 없는 설계의 질문이다.** `04806ee`의 이 README는 "BL-077과 BL-227이 그 결정을 이미 가지고 있다"고 적었다. 틀린 말이어서 거둔다: BL-077은 승인된 실행 파일(Skill·MCP·hook)의 동기화가 승인 절차가 생긴 뒤라는 항목이고, BL-227은 실제 provider를 부르기 전의 소유자의 인증과 승인(실제 CLI의 smoke와 소유자의 실제 Runtime 설정에 쓰는 검증)이다. **어느 쪽도 hook을 받는 길을 승인하지 않는다.** 답이 나는 자리: hook이 그 provider의 공식 surface인지와 무엇을 싣는지는 P2-002(Claude Code)와 P2-003(Codex)이 확인할 것이고, event가 어느 출처에서 들어오는가는 P2-001이 고정하는 adapter 계약의 것이다. 그 길에 걸리는 별도 승인은 ADR-039 목록 7의 (ㄴ)(검증을 위해 소유자의 실제 설정에 쓰는 것), 목록 8(실행되는 hook의 배포), 목록 15(Managed run의 event 내용을 장비 밖으로 싣는 것)다. **AEOS 밖에서 시작된 세션(Discovered)의 내용에는 승인의 길이 없다**: 결정 4가 그 세션을 metadata로 한정하고, 목록 6은 그 metadata 가운데 장비 밖으로 나가도 되는 것에 대한 항목이다(1차 뒤의 글은 목록 6을 내용에도 걸었다: 틀렸다. Codex CLI의 M12). 새 backlog 항목으로 제안하지 않는 까닭: 그 질문은 P2-001–P2-003의 범위 안에서 먼저 답이 나고(공식 surface가 아니면 질문이 없어진다), 받는 길을 두기로 하면 그때의 별도 승인은 위의 목록이 이미 가진다. 조정 agent가 따로 항목으로 두는 것이 낫다고 보면 `decision`이다 |
| 공식 hook event의 종류를 capability snapshot에 싣는 것 | P2-001과 P2-002의 범위 안이다(`no`). 새 항목이 필요 없다. 어느 종류가 있는지는 P2-002가 공식 문서의 원문으로 확인할 것이다 |
| Reference 분석 5.8이 "대응하는 결정 없음"으로 적은 규칙들(기다림을 푸는 규칙, 사용량 중복 제거의 key, 끝난 세션을 되살리는 규칙 등) | 기존 요구사항(CC-06, CC-07) 안에서 그 task가 계약을 정할 때 보는 것이다. 새 기능이 아니어서 항목으로 만들지 않았다. Reference 분석 5.9의 표가 그 task를 든다 |

## 돌린 검사와 결과

모두 이 branch의 작업 tree에서 작성 agent가 돌렸다. **아래 첫 표는 `04806ee`까지의 것이다**(1차 리뷰가 본 상태. 그때의 수 그대로 둔다). 1차 리뷰 뒤에 다시 돌린 것은 둘째 표이고, 2차 리뷰 뒤에 다시 돌린 것은 셋째 표, 3차 리뷰 뒤에 다시 돌린 것은 넷째 표, 4차 리뷰 뒤에 다시 돌린 것은 다섯째 표, 5차 리뷰 뒤에 다시 돌린 것은 여섯째 표, 6차 리뷰 뒤에 다시 돌린 것은 일곱째 표, 7차 리뷰 뒤에 다시 돌린 것은 여덟째 표, task P1-001E의 merge 기록 뒤에 다시 돌린 것은 아홉째 표, 8차 리뷰 뒤에 다시 돌린 것은 열째 표다(아홉째는 "독립 리뷰 7차 뒤"의 절 끝에, 열째는 "독립 리뷰 8차 뒤"의 절 끝에 있다). 앞의 아홉 표는 그때의 수 그대로 둔다: 지금의 수는 열째 표다(6차 뒤에 고쳐 적었다: 앞의 글은 다섯째 표까지만 들었다).

| 검사 | 결과 |
|---|---|
| 시작 전의 상태 | `git status --short` 출력 없음, HEAD `b0eca3d`(origin/main과 같다) |
| 원문 기록이 받은 글과 byte까지 같은가(script: 기록의 `text` 블록 안의 byte를 받은 파일의 byte와 견준다) | 지시 34: 블록 6018 byte, 받은 글 6018 byte, SHA-256 `ab550664da37be5e…`가 같다. 지시 35: 14747 byte, 14747 byte, `728cebb98d9b1f9f…`가 같다. 받은 파일은 저장소에 없다: [`checks.py`](checks.py)의 1이 그때 잰 크기와 SHA-256을 기록의 블록에서 다시 계산해 견준다 |
| 첫 commit 뒤 `git log -1 --format=%ae` | `users.noreply.github.com`으로 끝난다. `-c user.email`을 쓰지 않았다 |
| E의 clone의 상태(읽기만) | `git rev-parse HEAD` = `d0af34a68472921bd7e1689a67d2e2a1702800aa`, `git status --porcelain` 출력 없음, 추적 파일 1249. `LICENSE`는 MIT 본문, `package.json`의 version은 2.5.1 |
| 인용한 `파일:줄`이 그 commit에 있는 파일이고 줄이 파일의 길이 안인가(script) | 조사 기록: 인용 87개, 어긋난 것 0. Reference 분석 5절: 인용 111개, 어긋난 것 0. **이것은 서술이 맞다는 확인이 아니다**: 가리키는 자리가 있다는 것뿐이다 |
| Reference 분석 5절의 backtick 안 식별자가 그 clone의 source에 있는가(script) | 156개를 대었다. clone에 없는 것은 AEOS의 낱말 셋(`EventSink`, `RunSpec`, `IMPLEMENTED_AND_VERIFIED`), 공식 문서의 [요약]에서 온 이름 여덟(E가 쓰지 않는 hook 종류와 값), commit의 hash, 검색한 경로 밖의 root 파일 이름 하나, 점으로 이은 표기 하나뿐이다. 조사 기록이 줄을 적은 식별자는 그 줄에 있었다(파일 아홉에서 골라 대었다) |
| `python3 context/evidence/OPS-015/checks.py b0eca3d` | `RESULT: PASS`. 출력은 [`checks_output.txt`](checks_output.txt). Reference 분석: 표 22개에 열 수가 어긋난 줄 0, 절마다의 판정 수 Overseer 20, Trizano 21, Paseo 20, Agent Dashboard 19, E 25, 합 105 = 13 + 11 + 38 + 25 + 18이 "8–9항의 수"의 표와 같다. 5.6의 생각 25개가 5.8의 줄과 같고, 5.9의 task 표가 5.8의 task 열과 같다. 바꾼 다른 문서의 표에 열 수가 어긋난 줄 0. 상대 link 112개 가운데 끊긴 것 0. 지시 34·35에서 인용한 문장 34개가 모두 기록의 글에 있다 |
| `python3 scripts/validate_bundle.py` | `PASS: 30 policies / 30 trace rows / 30 acceptance cases, all specs present; 8 phases; …`의 한 줄, exit 0 |
| `mise exec -- make docs-check` | exit 0(`validate_bundle.py` PASS, `scripts/test_pr_audit.py` 66개 OK) |
| `mise exec -- make check` (`15930be`의 tree에서 시작한 한 번. 그 뒤의 commit은 ADR-039의 두 줄과 이 directory뿐이다) | exit 0. web: lint, test 77개 통과(파일 9), build. Go: `go vet`, `go test`(실패 0), build. `validate_bundle.py` PASS, `test_pr_audit.py` 66개 OK, `compose_test.py` 67개 OK, `compose.py check` PASS, `buf`의 generate·format·lint·build, `go test ./api/...` ok |
| `python3 context/evidence/OPS-012/check_phrases.py` | `PASS: REMAINS 0, lists not in one place 0` |
| `git diff --check b0eca3d` | 출력 없음 |
| 지운 줄(`git diff --numstat b0eca3d`) | Reference 분석 6, task catalog 1, 나머지 0. 위 "바꾼 파일과 까닭"이 일곱 줄을 모두 적는다. 차이 분석에서 지운 줄이 0이므로 2절과 4절의 상태 칸은 그대로다 |
| 금지된 경로(`checks.py`의 6) | 바뀐 경로는 위 표의 것뿐이다. `context/BACKLOG.yaml`, `context/ACTIVE_TASKS.yaml`, `context/HANDOFF.md`, `context/PROJECT_STATUS.md`, `docs/TRACEABILITY.csv`, `docs/specifications/`, ADR-036, ADR-038, code와 계약, gate 파일에 닿지 않았다 |
| 더한 줄 1625개의 개인 정보 검사(IPv4 꼴, 홈 directory와 임시 작업 경로, e-mail 꼴, 계정·host 이름, 장비의 기종 이름, GitHub의 계정 경로) | 걸린 것 20, 개인 정보는 없다. 열다섯은 Reference 저장소의 공개 URL이다(지시 35의 원문에 여섯, ADR-039에 다섯, Reference 분석에 둘, 차이 분석에 하나, 이 README에 하나). 다섯은 소유자의 원문에 있는 장비의 기종 이름이다(지시 34에 셋, 지시 35에 둘): 원문을 글자 그대로 둔 것이고 앞선 지시의 기록에도 같은 낱말이 있다. IPv4 꼴, 홈 directory와 임시 작업 경로, e-mail 꼴, 계정·host 이름은 0이다 |
| Reference의 수와 열거가 남은 곳의 검색 | 아래 "남은 '넷'과 A–D" |
| 마지막 `git status --short` | PR에 적는다(이 README를 담은 commit 뒤의 것이어서 여기에 적을 수 없다) |

**1차 리뷰 뒤에 다시 돌린 것**(2026-12-24. commit을 적지 않은 줄은 이 README를 담은 commit 직전의 tree다).

| 검사 | 결과 |
|---|---|
| E의 clone의 상태(읽기만) | `git rev-parse HEAD` = `d0af34a68472921bd7e1689a67d2e2a1702800aa`, `git status --porcelain` 출력 없음, 추적 파일 1249. 조사 때와 같다. clone에서 아무것도 실행하지 않았다 |
| 인용한 `파일:줄`이 그 commit에 있는 파일이고 줄이 파일의 길이 안인가(저장소 밖의 script) | 고친 Reference 분석 5절: 인용 209개, 어긋난 것 0. 자리가 있다는 것뿐이다 |
| 인용한 자리에 그 서술이 기대는 식별자나 낱말이 있는가(저장소 밖의 script. 자리 243곳마다 찾을 말을 정해 대었다) | 처음 돌렸을 때 어긋난 것 12. 아홉은 인용한 줄이 한두 줄 어긋났거나 범위가 달라 문서를 고쳤다(`alerts.js` 둘, `token-usage.js` 다섯, `codex-ingest.js` 하나, `workflow-ingest.js` 하나). 셋은 찾을 말을 좁게 정한 것이어서 그 말을 고쳤다(문서는 맞았다). 다시 돌려 어긋난 것 0. **이것도 서술 전체가 맞다는 확인이 아니다**: 서술은 그 줄들을 읽어 적었고(위 "문장 재확인 표"), 이 대조는 줄 번호의 실수를 잡는 것이다 |
| 사용량 한도와 OpenTelemetry의 검색(server와 scripts의 test가 아닌 `.js`) | `quota`가 든 식별자는 `quota_auto_resume_*` 셋과 낱말 `quota` 넷뿐이고 `rate_limit`·초기화 시각의 이름은 0건이다. OpenTelemetry의 이름은 0건이다. Google 계열 CLI의 이름이 걸린 파일은 `server/db.js` 하나다(가격표의 model 이름). 조사 agent의 검색과 같은 결과다 |
| `python3 context/evidence/OPS-015/checks.py b0eca3d` | `RESULT: PASS`. 출력은 [`checks_output.txt`](checks_output.txt). 절마다의 판정 수가 그 절의 줄과 같다(E: 25 = 0 + 1 + 7 + 6 + 11, 합 105 = 13 + 11 + 38 + 25 + 18). 5.8 아래 문장의 목록이 그 판정의 줄과 같다(대응하는 결정 없음 6, 갈림 11). 5.9의 task 열여섯이 5.8의 task 열, ADR-039의 주, task catalog의 문단과 같다. 인용한 소유자의 문장 36개가 기록의 글에 있다. 리뷰 장부: 1차, 지적 26(Codex CLI medium 12·low 3, Claude medium 1·low 10), 관찰 5. 문장 재확인 표의 수가 그 요약 줄과 같다 |
| `python3 scripts/validate_bundle.py` | `PASS: 30 policies / 30 trace rows / 30 acceptance cases, all specs present; 8 phases; …`의 한 줄, exit 0 |
| `mise exec -- make docs-check` | exit 0(`validate_bundle.py` PASS, `scripts/test_pr_audit.py` 66개 OK) |
| `mise exec -- make check` (`515c97b`의 tree에서 한 번. 그 뒤의 변경은 이 directory뿐이다) | exit 0. web: lint, test 77개 통과(파일 9), build. Go: `go vet`, `go test`(실패 0), build. `validate_bundle.py` PASS, `test_pr_audit.py` 66개 OK, `compose_test.py` 67개 OK, `buf`의 generate·format·lint·build, `go test ./api/...` ok |
| `python3 context/evidence/OPS-012/check_phrases.py` | `PASS: REMAINS 0, lists not in one place 0` |
| `git diff --check b0eca3d` | 출력 없음 |
| base와의 차이(`git diff --numstat b0eca3d`) | Reference 분석 355 / 6, ADR-039 62 / 0, 차이 분석 48 / 0, task catalog 3 / 1. **ADR-039에서 지운 줄이 0이다**: 결정 1–8, "별도 승인으로 남는 것", "Reference 기반 구현 정책"의 기존 글은 그대로다. 차이 분석에서 지운 줄이 0이므로 2절과 4절의 상태 칸은 그대로다 |
| 금지된 경로(`checks.py`의 8) | 바뀐 경로는 "바꾼 파일과 까닭"의 것과 `review_findings.json`뿐이다. `context/BACKLOG.yaml`, `context/ACTIVE_TASKS.yaml`, `context/HANDOFF.md`, `context/PROJECT_STATUS.md`, `docs/TRACEABILITY.csv`, `docs/specifications/`, ADR-036, ADR-038, code와 계약, gate 파일에 닿지 않았다 |
| 더한 줄 2226개의 개인 정보 검사(첫 표와 같은 꼴들) | 걸린 것 20, 개인 정보는 없다. 첫 표와 같은 스물이다: Reference 저장소의 공개 URL 열다섯, 소유자의 원문에 있는 장비의 기종 이름 다섯. IPv4 꼴, 홈 directory와 임시 작업 경로, e-mail 꼴, 계정·host 이름은 0이다. E의 source의 저자 표기 줄은 옮기지 않았다 |
| Reference의 수와 열거가 남은 곳 | 1차 리뷰 뒤에 더한 글에서 A–D를 드는 곳은 A–D의 표나 A–D와의 관계를 가리키는 문장뿐이다("A–D의 표가 그대로다", "A–D와의 관계는 전과 같다"). 아래 표에 더할 자리가 없다 |
| 마지막 `git status --short` | PR에 적는다 |

**2차 리뷰 뒤에 다시 돌린 것**(2026-12-24. commit을 적지 않은 줄은 이 README를 담은 commit 직전의 tree다).

| 검사 | 결과 |
|---|---|
| E의 clone의 상태(읽기만) | `git rev-parse HEAD` = `d0af34a68472921bd7e1689a67d2e2a1702800aa`, `git status --porcelain` 출력 없음, 추적 파일 1249. clone에서 아무것도 실행하지 않았다 |
| `python3 context/evidence/OPS-015/cite_ranges.py` | `RESULT: PASS`. 출력은 [`cite_ranges_output.txt`](cite_ranges_output.txt). 인용 828개(Reference 분석 427, 훑기의 결과 파일 401) 가운데 5.2의 범위 밖 0. 처음 돌렸을 때는 42가 걸렸다: 고친 것은 아래 "훑기와 대조의 결과"에 있다 |
| `python3 context/evidence/OPS-015/sweep.py check b0eca3d 857d687`과 `… check b0eca3d` | 둘 다 `RESULT: PASS`(결과가 적히지 않은 문장 0). 출력은 [`sweep_check_output.txt`](sweep_check_output.txt), 수는 아래 "훑기와 대조의 결과"에 있다 |
| 인용한 `파일:줄`이 그 commit에 있는 파일이고 줄이 파일의 길이 안인가(저장소 밖의 script. `cite_ranges.py`가 읽는 인용과 5.2의 범위를 clone에 대었다) | Reference 분석의 인용 427개(파일 45개)에 어긋난 것 0, 5.2의 범위 143개에 어긋난 것 0. 자리가 있다는 것뿐이다 |
| Reference 분석 5.3의 식별자에 붙인 줄이 선언의 줄인가, 5.2에 적은 파일의 줄 수가 맞는가(저장소 밖의 script) | 식별자 59개에 어긋난 것 0, 줄 수 21개에 어긋난 것 0. 고치기 전에는 식별자 둘과 줄 수 셋이 어긋나 있었다(Claude reviewer의 N1) |
| 지시 35 §3이 든 경로 13개가 clone에 있는가 | 13개 다 있다 |
| `python3 context/evidence/OPS-015/checks.py b0eca3d` | `RESULT: PASS`. 출력은 [`checks_output.txt`](checks_output.txt). 절마다의 판정 수가 그 절의 줄과 같다(E: 25 = 0 + 1 + 7 + 6 + 11, 합 105 = 13 + 11 + 38 + 25 + 18). 5.9의 task 열여섯이 5.8의 task 열, ADR-039의 주, task catalog의 문단과 같다. 리뷰 장부: 1차와 2차, 지적 32(1차 26, 2차 6: Codex CLI medium 13·low 5, Claude reviewer medium 1·low 13), 관찰 9. 위 두 script의 결과를 함께 본다 |
| `python3 scripts/validate_bundle.py` | `PASS: 30 policies / 30 trace rows / 30 acceptance cases, all specs present; 8 phases; …`의 한 줄, exit 0 |
| `mise exec -- make docs-check` | exit 0(`validate_bundle.py` PASS, `scripts/test_pr_audit.py` 66개 OK) |
| `mise exec -- make check` (`4f1a10d`의 tree에 이 directory의 변경을 얹은 작업 tree에서 한 번. 그 뒤의 변경은 Reference 분석의 한 문장(`959e32d`)과 이 directory뿐이다) | exit 0. web: lint, test 77개 통과(파일 9), build. Go: `go vet`, `go test`(실패 0), build. `validate_bundle.py` PASS, `test_pr_audit.py` 66개 OK, `compose_test.py` 67개 OK, `compose.py check` PASS, `buf`의 generate·format·lint·build, `go test ./api/...` ok |
| `python3 context/evidence/OPS-012/check_phrases.py` | `PASS: REMAINS 0, lists not in one place 0` |
| `git diff --check b0eca3d` | 출력 없음 |
| base와의 차이(`git diff --numstat b0eca3d`) | Reference 분석 383 / 6, ADR-039 62 / 0, 차이 분석 48 / 0, task catalog 3 / 1. ADR-039와 차이 분석에서 지운 줄은 0이다. ADR-039와 차이 분석의 더한 줄 수가 1차 뒤와 같은 것은 같은 줄을 고쳐 적었기 때문이다 |
| 금지된 경로(`checks.py`의 8) | 바뀐 경로는 "바꾼 파일과 까닭"의 것뿐이다. `context/BACKLOG.yaml`, `context/ACTIVE_TASKS.yaml`, `context/HANDOFF.md`, `context/PROJECT_STATUS.md`, `docs/TRACEABILITY.csv`, `docs/specifications/`, ADR-036, ADR-038, code와 계약, gate 파일에 닿지 않았다. `checks.py`의 금지 경로 목록은 이 회차에 바꾸지 않았다 |
| 더한 줄 5717개의 개인 정보 검사(첫 표와 같은 꼴들) | 걸린 것 20, 개인 정보는 없다. 첫 표와 같은 스물이다: Reference 저장소의 공개 URL 열다섯, 소유자의 원문에 있는 장비의 기종 이름 다섯. IPv4 꼴, 홈 directory와 임시 작업 경로, e-mail 꼴, 계정·host 이름은 0이다. 더한 줄이 는 것은 훑기의 결과 파일과 목록 둘이 들어서다. E의 source의 저자 표기 줄은 옮기지 않았다 |
| 마지막 `git status --short` | PR에 적는다 |

**3차 리뷰 뒤에 다시 돌린 것**(2026-12-24. commit을 적지 않은 줄은 이 README를 담은 commit 직전의 tree다).

| 검사 | 결과 |
|---|---|
| E의 clone의 상태(읽기만) | `git rev-parse HEAD` = `d0af34a68472921bd7e1689a67d2e2a1702800aa`, `git status --porcelain` 출력 없음, 추적 파일 1249. clone에서 아무것도 실행하지 않았다 |
| `python3 context/evidence/OPS-015/cite_ranges.py` | `RESULT: PASS`. 출력은 [`cite_ranges_output.txt`](cite_ranges_output.txt). 인용 1039개(Reference 분석 366, 이 README 2, 훑기의 결과 파일 506, 갈래의 표 108, 흐름과 단언의 표 57) 가운데 5.2의 범위 밖 0 |
| `python3 context/evidence/OPS-015/sweep.py check b0eca3d 857d687`, `… check b0eca3d 6a24eab`, `… check b0eca3d` | 셋 다 `RESULT: PASS`(결과가 적히지 않은 문장 0). 출력은 [`sweep_check_output.txt`](sweep_check_output.txt), 수는 위 "훑기와 대조의 결과 (3차 뒤)"에 있다 |
| 인용한 `파일:줄`이 그 commit에 있는 파일이고 줄이 파일의 길이 안인가(저장소 밖의 script. `cite_ranges.py`가 읽는 인용과 5.2의 범위를 clone에 대었다) | 인용 1039개(파일 30개)에 어긋난 것 0, 5.2의 범위 149개(파일 59개)에 어긋난 것 0. 자리가 있다는 것뿐이다 |
| Reference 분석 5.3의 식별자에 붙인 줄에 그 이름이 있는가(저장소 밖의 script) | 식별자 59개에 어긋난 것 0. 이름이 그 줄에 있다는 것까지다 |
| `python3 context/evidence/OPS-015/checks.py b0eca3d` | `RESULT: PASS`. 출력은 [`checks_output.txt`](checks_output.txt). 절마다의 판정 수가 그 절의 줄과 같다(E: 25 = 0 + 1 + 7 + 6 + 11, 합 105 = 13 + 11 + 38 + 25 + 18). 5.9의 task 열여섯이 5.8의 task 열, ADR-039의 주, task catalog의 문단과 같다. 리뷰 장부: 1차·2차·3차, 지적 36(1차 26, 2차 6, 3차 4: Codex CLI medium 16·low 5, Claude reviewer medium 1·low 14), 관찰 12. 3차에서 reviewer가 앞선 지적에 낸 상태: Codex CLI는 닫음 14·열림 4, Claude reviewer는 닫음 12·열림 2. 표 셋의 꼴과 수(위 "3차 뒤에 고친 것"의 요약 줄 셋)를 본다 |
| `python3 scripts/validate_bundle.py` | `PASS: 30 policies / 30 trace rows / 30 acceptance cases, all specs present; 8 phases; …`의 한 줄, exit 0 |
| `mise exec -- make docs-check` | exit 0(`validate_bundle.py` PASS, `scripts/test_pr_audit.py` 66개 OK). 이 README의 3차 뒤의 절을 다 쓰기 전의 tree에서 돌렸다. 같은 둘이 아래 `make check` 안에서 다시 돌았고, `validate_bundle.py`는 마지막 tree에서 한 번 더 돌렸다(위 줄) |
| `mise exec -- make check` (이 README의 마지막 손질 전의 작업 tree에서 한 번. 그 뒤의 변경은 이 README의 한 문단("훑기와 대조의 결과"의 표 아래의 **3차 뒤:**)과 이 표의 두 줄, 그에 따라 다시 만든 목록과 출력뿐이다) | exit 0. web: lint, test 77개 통과(파일 9), build. Go: `go vet`, `go test`(실패 0), build. `validate_bundle.py` PASS, `test_pr_audit.py` 66개 OK, `compose_test.py` 67개 OK, `compose.py check` PASS, `buf`의 generate·format·lint·build, `go test ./api/...` ok |
| `python3 context/evidence/OPS-012/check_phrases.py` | `PASS: REMAINS 0, lists not in one place 0` |
| `git diff --check b0eca3d` | 출력 없음 |
| base와의 차이(`git diff --numstat b0eca3d`) | Reference 분석 396 / 6, ADR-039 62 / 0, 차이 분석 48 / 0, task catalog 3 / 1. ADR-039와 차이 분석에서 지운 줄은 0이다: ADR-039의 앞선 글은 그대로다. 3차 뒤의 수정은 Reference 분석에서 151줄을 더하고 138줄을 지웠고(`6a24eab`과의 차이), 차이 분석에서 7줄, ADR-039에서 3줄을 같은 자리에 고쳐 적었다. task catalog는 그대로다 |
| 금지된 경로(`checks.py`의 8) | 바뀐 경로는 "바꾼 파일과 까닭"의 것뿐이다. `context/BACKLOG.yaml`, `context/ACTIVE_TASKS.yaml`, `context/HANDOFF.md`, `context/PROJECT_STATUS.md`, `docs/TRACEABILITY.csv`, `docs/specifications/`, ADR-036, ADR-038, code와 계약, gate 파일에 닿지 않았다. `checks.py`의 금지 경로 목록은 이 회차에도 바꾸지 않았다 |
| 더한 줄 8286개의 개인 정보 검사(첫 표와 같은 꼴들. 저장소 밖의 script) | 걸린 것 20, 개인 정보는 없다. 첫 표와 같은 스물이다: Reference 저장소의 공개 URL 열다섯, 소유자의 원문에 있는 장비의 기종 이름 다섯. IPv4 꼴, 홈 directory와 임시 작업 경로, e-mail 꼴, 계정·host 이름은 0이다. 더한 줄이 는 것은 3차 뒤의 표 셋과 `6a24eab`의 목록이 들어서다. E의 source의 저자 표기 줄은 옮기지 않았다 |
| 마지막 `git status --short` | PR에 적는다 |

**4차 리뷰 뒤에 다시 돌린 것**(2026-12-25. commit을 적지 않은 줄은 이 README를 담은 commit 직전의 tree다. 이 machine에서 다른 작업이 돌고 있어 `make check`와 Go의 test는 이 회차에 돌리지 않았다(조정 agent의 지시): 이 회차의 변경은 문서와 이 directory뿐이다).

| 검사 | 결과 |
|---|---|
| E의 clone의 상태(읽기만) | `git rev-parse HEAD` = `d0af34a68472921bd7e1689a67d2e2a1702800aa`, `git status --porcelain` 출력 없음. clone에서 아무것도 실행하지 않았다 |
| `python3 context/evidence/OPS-015/cite_ranges.py` | `RESULT: PASS`. 출력은 [`cite_ranges_output.txt`](cite_ranges_output.txt). 인용 1220개(Reference 분석 413, 이 README 2, 훑기의 결과 파일 522, 갈래의 표 113, 흐름과 단언의 표 57, 결론의 표 113) 가운데 5.2의 범위 밖 0. 조사 agent의 열에만 있는 범위에 기대는 인용 0 |
| `python3 context/evidence/OPS-015/sweep.py check b0eca3d 857d687`, `… 6a24eab`, `… 720a888`, `… check b0eca3d` | 넷 다 `RESULT: PASS`(결과가 적히지 않은 문장 0). 출력은 [`sweep_check_output.txt`](sweep_check_output.txt), 수는 위 "훑기와 대조의 결과 (4차 뒤)"에 있다 |
| 인용한 `파일:줄`이 그 commit에 있는 파일이고 줄이 파일의 길이 안인가(저장소 밖의 script. `cite_ranges.py`가 읽는 인용과 5.2의 범위를 clone에 대었다) | 인용 1220개(파일 35개)에 어긋난 것 0, 5.2의 범위 161개(파일 61개)에 어긋난 것 0. 자리가 있다는 것뿐이다 |
| Reference 분석 5.3의 식별자에 붙인 줄에 그 이름이 있는가(저장소 밖의 script) | 식별자 59개에 어긋난 것 0. 이름이 그 줄에 있다는 것까지다 |
| `python3 context/evidence/OPS-015/checks.py b0eca3d` | `RESULT: PASS`. 출력은 [`checks_output.txt`](checks_output.txt). 절마다의 판정 수가 그 절의 줄과 같다(E: 25 = 0 + 1 + 7 + 6 + 11, 합 105 = 13 + 11 + 38 + 25 + 18). 5.9의 task 열여섯이 5.8의 task 열, ADR-039의 주, task catalog의 문단과 같다. 리뷰 장부: 1차·2차·3차·4차, 지적 44(1차 26, 2차 6, 3차 4, 4차 8: Codex CLI medium 18·low 8, Claude reviewer medium 1·low 17), 관찰 16. 4차에서 reviewer가 앞선 지적에 낸 상태: Codex CLI는 닫음 19·열림 2(M12의 registry 부분, R2-L2), Claude reviewer는 닫음 13·열림 2(L9, N3). 결론의 표: 70줄(위 "4차 뒤에 고친 것"의 요약 줄 둘과 같다) |
| `python3 scripts/validate_bundle.py` | `PASS: 30 policies / 30 trace rows / 30 acceptance cases, all specs present; 8 phases; …`의 한 줄, exit 0 |
| `mise exec -- make docs-check` | exit 0(`validate_bundle.py` PASS, `scripts/test_pr_audit.py` 66개 OK). 이 README를 담은 commit 직전의 tree에서 돌렸다 |
| `python3 context/evidence/OPS-012/check_phrases.py` | `PASS: REMAINS 0, lists not in one place 0` |
| `git diff --check b0eca3d` | 출력 없음 |
| base와의 차이(`git diff --numstat b0eca3d`) | Reference 분석 410 / 6, ADR-039 62 / 0, 차이 분석 48 / 0, task catalog 3 / 1. ADR-039와 차이 분석에서 지운 줄은 0이다: ADR-039의 앞선 글은 그대로다. 4차 뒤의 수정은 `720a888`과의 차이로 Reference 분석에서 58줄 / 44줄, 차이 분석에서 6줄 / 6줄, ADR-039에서 3줄 / 3줄을 고쳤다(더한 줄 / 지운 줄. ADR-039의 세 줄은 모두 이 task가 더한 절과 주 안의 줄이다). task catalog는 그대로다 |
| 금지된 경로(`checks.py`의 8) | 바뀐 경로는 "바꾼 파일과 까닭"의 것뿐이다. `context/BACKLOG.yaml`, `context/ACTIVE_TASKS.yaml`, `context/HANDOFF.md`, `context/PROJECT_STATUS.md`, `docs/TRACEABILITY.csv`, `docs/specifications/`, ADR-036, ADR-038, code와 계약, gate 파일에 닿지 않았다. `checks.py`의 금지 경로 목록은 이 회차에도 바꾸지 않았다 |
| 더한 줄 10319개의 개인 정보 검사(첫 표와 같은 꼴들. 저장소 밖의 script) | 걸린 것 20, 개인 정보는 없다. 첫 표와 같은 스물이다: Reference 저장소의 공개 URL 열다섯, 소유자의 원문에 있는 장비의 기종 이름 다섯. 더한 줄이 는 것은 결론의 표와 `720a888`의 목록이 들어서다. IPv4 꼴, 홈 directory와 임시 작업 경로, e-mail 꼴, 계정·host 이름은 0이다. E의 source의 저자 표기 줄은 옮기지 않았다 |
| 마지막 `git status --short` | PR에 적는다 |

**5차 리뷰 뒤에 다시 돌린 것**(2026-12-25. commit을 적지 않은 줄은 이 README를 담은 commit 직전의 tree다. `make check`와 Go의 test는 이 회차에도 돌리지 않았다(조정 agent의 지시): 이 회차의 변경은 문서와 이 directory뿐이다).

| 검사 | 결과 |
|---|---|
| E의 clone의 상태(읽기만) | `git rev-parse HEAD` = `d0af34a68472921bd7e1689a67d2e2a1702800aa`, `git status --porcelain` 출력 없음. clone에서 아무것도 실행하지 않았다 |
| `python3 context/evidence/OPS-015/cite_ranges.py` | `RESULT: PASS`. 출력은 [`cite_ranges_output.txt`](cite_ranges_output.txt). 인용 1097개(Reference 분석 455, 이 README 2, 훑기의 결과 파일 354, 갈래의 표 113, 흐름과 단언의 표 57, 결론의 표 116) 가운데 5.2의 범위 밖 0. 조사 agent의 열에만 있는 범위에 기대는 인용 0. 5.2의 범위는 `c035415`와 같다 |
| `python3 context/evidence/OPS-015/sweep.py check b0eca3d 857d687`, `… 6a24eab`, `… 720a888`, `… c035415`, `… check b0eca3d` | 다섯 다 `RESULT: PASS`(결과가 적히지 않은 문장 0). 출력은 [`sweep_check_output.txt`](sweep_check_output.txt), 수는 위 "훑기와 대조의 결과 (5차 뒤)"에 있다 |
| 인용한 `파일:줄`이 그 commit에 있는 파일이고 줄이 파일의 길이 안인가(저장소 밖의 script. `cite_ranges.py`가 읽는 인용과 5.2의 범위를 clone에 대었다) | 인용 1097개(파일 34개)에 어긋난 것 0, 5.2의 범위 161개(파일 61개)에 어긋난 것 0. 자리가 있다는 것뿐이다 |
| Reference 분석 5.3의 식별자에 붙인 줄에 그 이름이 있는가(저장소 밖의 script) | 식별자 59개에 어긋난 것 0. 이름이 그 줄에 있다는 것까지다 |
| `python3 context/evidence/OPS-015/checks.py b0eca3d` | `RESULT: PASS`. 출력은 [`checks_output.txt`](checks_output.txt). 절마다의 판정 수가 그 절의 줄과 같다(E: 25 = 0 + 1 + 7 + 6 + 11, 합 105 = 13 + 11 + 38 + 25 + 18). 5.9의 task 열여섯이 5.8의 task 열, ADR-039의 주, task catalog의 문단과 같다. 리뷰 장부: 1차–5차, 지적 51(1차 26, 2차 6, 3차 4, 4차 8, 5차 7: Codex CLI medium 20·low 11, Claude reviewer medium 1·low 19), 관찰 21. 5차에서 reviewer가 앞선 지적에 낸 상태: Codex CLI는 닫음 22·열림 4(R4-M1과 R4-M2의 열린 부분, M12의 registry 부분, R2-L2), Claude reviewer는 닫음 16·열림 2(L9, N3). 13(새 검사): 항의 번호 64가 Reference 분석에 하나씩 있고 항의 표의 줄과 같다, 가리키는 번호가 모두 있는 번호다, 지금의 tree의 목록에서 한 자리 밖의 "줄로 받쳐진다" 0, (b)의 쓰임의 표의 줄 수가 5절의 (b)의 수와 같다, 위 "5차 뒤에 고친 것"의 요약 줄 셋과 같다 |
| `python3 scripts/validate_bundle.py` | `PASS: 30 policies / 30 trace rows / 30 acceptance cases, all specs present; 8 phases; …`의 한 줄, exit 0 |
| `mise exec -- make docs-check` | exit 0(`validate_bundle.py` PASS, `scripts/test_pr_audit.py` 66개 OK). 이 README를 담은 commit 직전의 tree에서 돌렸다 |
| `python3 context/evidence/OPS-012/check_phrases.py` | `PASS: REMAINS 0, lists not in one place 0` |
| `git diff --check b0eca3d` | 출력 없음 |
| base와의 차이(`git diff --numstat b0eca3d`) | Reference 분석 424 / 6, ADR-039 62 / 0, 차이 분석 48 / 0, task catalog 3 / 1. ADR-039와 차이 분석에서 지운 줄은 0이다: ADR-039의 앞선 글은 그대로다. 5차 뒤의 수정은 `c035415`와의 차이로 Reference 분석에서 148줄 / 134줄, 차이 분석에서 15줄 / 15줄, ADR-039에서 9줄 / 9줄을 고쳤다(더한 줄 / 지운 줄. ADR-039의 줄은 모두 이 task가 더한 절과 주 안의 줄이다). task catalog는 그대로다 |
| 판정 열과 대응이 그대로인가(저장소 밖의 script. `c035415`의 5.8과 5.9에 칸마다 대었다) | 5.8의 스물다섯 줄에서 "판정", "요구사항", "task" 칸은 글자 그대로다. 달라진 칸은 "AEOS의 근거와 다른 점" 스물다섯, 참-4의 이름, 참-4의 "조사의 판정" 칸에 붙인 말(낱말 "채택(규칙)"은 그대로이고 이름을 고쳤다는 것을 적었다)이다. 5.9: task 16, 생각과 task의 대응 54, `c035415`와 같다 |
| 금지된 경로(`checks.py`의 8) | 바뀐 경로는 "바꾼 파일과 까닭"의 것뿐이다. `context/BACKLOG.yaml`, `context/ACTIVE_TASKS.yaml`, `context/HANDOFF.md`, `context/PROJECT_STATUS.md`, `docs/TRACEABILITY.csv`, `docs/specifications/`, ADR-036, ADR-038, code와 계약, gate 파일에 닿지 않았다. task catalog는 `c035415`와 같다. `checks.py`의 금지 경로 목록은 이 회차에도 바꾸지 않았다 |
| 더한 줄 12873개의 개인 정보 검사(첫 표와 같은 꼴들. 저장소 밖의 script) | 걸린 것 20, 개인 정보는 없다. 첫 표와 같은 스물이다: Reference 저장소의 공개 URL 열다섯, 소유자의 원문에 있는 장비의 기종 이름 다섯. 더한 줄이 는 것은 항의 표, (b)의 쓰임의 표, `c035415`의 목록이 들어서다. IPv4 꼴, 홈 directory와 임시 작업 경로, e-mail 꼴, 계정·host 이름은 0이다. E의 source의 저자 표기 줄은 옮기지 않았다 |
| 마지막 `git status --short` | PR에 적는다 |

돌리지 않은 것(4차 뒤와 5차 뒤): `mise exec -- make check`(web의 lint·test·build, Go의 vet·test·build, compose, buf). 이 회차의 변경이 닿는 검사는 위의 것들이다. CI가 올린 뒤에 그것들을 돈다: 그 결과는 조정 agent가 본다.

하지 않은 것: E를 실행하지 않았고 E의 test를 돌리지 않았다. 공식 문서를 다시 읽지 않았다(P2-002의 일이다). 독립 리뷰는 작성자가 하지 않는다.

**6차 리뷰 뒤에 다시 돌린 것**(2026-12-25. commit을 적지 않은 줄은 이 README를 담은 commit 직전의 tree다: main `e0dfb15`를 합치고 기록을 반영한 뒤다. `make check`와 Go의 test는 이 회차에도 돌리지 않았다(조정 agent의 지시): 이 회차의 변경은 문서와 `context/` 아래의 기록뿐이다).

| 검사 | 결과 |
|---|---|
| E의 clone의 상태(읽기만) | `git rev-parse HEAD` = `d0af34a68472921bd7e1689a67d2e2a1702800aa`, `git status --porcelain` 출력 없음. clone에서 아무것도 실행하지 않았다 |
| `python3 scripts/validate_bundle.py` | `PASS: 30 policies / 30 trace rows / 30 acceptance cases, all specs present; 8 phases; …`의 한 줄, exit 0 |
| `mise exec -- make docs-check` | exit 0(`validate_bundle.py` PASS, `scripts/test_pr_audit.py` 66개 OK). 이 README를 담은 commit 직전의 tree에서 돌렸다 |
| `python3 context/evidence/OPS-015/checks.py e0dfb15` | `RESULT: PASS`. 출력은 [`checks_output.txt`](checks_output.txt). base는 합친 main이다(위 "기록의 반영 (6차 뒤)"). 절마다의 판정 수가 그 절의 줄과 같다(E: 25 = 0 + 1 + 7 + 6 + 11, 합 105 = 13 + 11 + 38 + 25 + 18). 5.9의 task 열여섯이 5.8의 task 열, ADR-039의 주, task catalog의 문단과 같다. 리뷰 장부: 1차–6차, 지적 59(1차 26, 2차 6, 3차 4, 4차 8, 5차 7, 6차 8: Codex CLI medium 20·low 16, Claude reviewer medium 1·low 22), 관찰 27. 6차에서 reviewer가 앞선 지적에 낸 상태: Codex CLI는 닫힘 28·열림 3, Claude reviewer는 닫힘 18·열림 2. 작성 agent의 처분: reviewer가 닫은 것 46, 고쳤다 13(6차의 새 지적 여덟과 열려 있는 다섯: 닫힌 것이 아니다). 14: 항목 셋과 task 기록과 가리키는 번호가 적은 대로다 |
| `python3 context/evidence/OPS-015/cite_ranges.py` | `RESULT: PASS`. 출력은 [`cite_ranges_output.txt`](cite_ranges_output.txt). 인용 1100개 가운데 5.2의 범위 밖 0 |
| `python3 context/evidence/OPS-015/sweep.py check e0dfb15 857d687`, `… 6a24eab`, `… 720a888`, `… c035415`, `… 07d32a6`, `… check e0dfb15` | 여섯 다 `RESULT: PASS`(결과가 적히지 않은 문장 0). 출력은 [`sweep_check_output.txt`](sweep_check_output.txt), 수는 위 "훑기와 대조의 결과 (6차 뒤)"에 있다. 리뷰가 본 commit 다섯의 목록은 base `b0eca3d`로 만든 것과 byte까지 같다 |
| 인용한 `파일:줄`이 그 commit에 있는 파일이고 줄이 파일의 길이 안인가(저장소 밖의 script. `cite_ranges.py`가 읽는 인용과 5.2의 범위를 clone에 대었다) | 인용 1100개(파일 34개)에 어긋난 것 0, 5.2의 범위 161개(파일 61개)에 어긋난 것 0. 자리가 있다는 것뿐이다 |
| `python3 context/evidence/OPS-009/registry_rules_check.py` | exit 0, `total flagged: 0`(규칙 스물일곱. 쓰인 예외 4는 main의 것 그대로다). script와 예외의 목록을 고치지 않았다. 항목을 더한 직후에는 R15만 일곱 곳에서 걸렸다(감사 보고와 HANDOFF의 수의 문장이 앞의 수였다): 그 문장들을 고친 뒤 0이다. 합친 main의 tree에서도 0이었다 |
| `python3 context/evidence/OPS-009/conservation_check.py` | exit 0, `flagged: 0`. script와 손으로 적는 표를 고치지 않았다 |
| 두 기록 파일의 JSON 읽기(겹친 key를 거부하는 읽기) | `context/BACKLOG.yaml`: 항목 273, 겹친 key 0. `context/ACTIVE_TASKS.yaml`: task 63, 겹친 key 0 |
| registry의 대조(합친 main `e0dfb15`의 registry에 항목마다, 칸마다) | 기존 항목 270개가 모두 같다(달라진 칸 0). 더한 항목 셋(그때의 번호로 BL-271, BL-272, BL-273). 머리의 칸 가운데 달라진 것은 `incremental_checks`뿐이고 앞의 열한 줄은 같으며 한 줄이 늘었다. task 목록: 기존 task 62개가 모두 같고 OPS-015 하나가 늘었다 |
| `python3 context/evidence/OPS-012/check_phrases.py` | `PASS: REMAINS 0, lists not in one place 0` |
| `git diff --check e0dfb15`, `git diff --check b0eca3d` | 둘 다 출력 없음 |
| 시작 base와의 차이(`git diff --numstat b0eca3d -- docs/`) | Reference 분석 433 / 6, ADR-039 62 / 0, 차이 분석 48 / 0, task catalog 3 / 1. **ADR-039와 차이 분석에서 지운 줄은 0이다**: ADR-039의 앞선 글은 그대로다. 6차 뒤의 두 commit은 `07d32a6`과의 차이로 Reference 분석에서 19줄 / 10줄, 차이 분석에서 3줄 / 3줄, ADR-039에서 3줄 / 3줄, task catalog에서 1줄 / 1줄을 고쳤다(더한 줄 / 지운 줄. ADR-039와 차이 분석의 줄은 모두 이 task가 더한 줄이다) |
| 합친 main과의 차이 가운데 기록 파일(`git diff --numstat e0dfb15`) | `context/BACKLOG.yaml` 117 / 0, `context/ACTIVE_TASKS.yaml` 60 / 0, `context/HANDOFF.md` 8 / 2, `context/PROJECT_STATUS.md` 1 / 0, 감사 보고 64 / 9(더한 줄 / 지운 줄). 지운 줄은 수의 문장을 지금의 수로 고친 줄과, 그 뒤에 새 줄을 이어 붙인 표의 줄이다 |
| 판정 열과 대응이 그대로인가(저장소 밖의 script. `07d32a6`과 `c035415`의 5.8과 5.9에 칸마다 대었다) | 5.8의 스물다섯 줄에서 `07d32a6`과 다른 칸은 "AEOS의 근거와 다른 점"의 둘뿐이다(참-6과 피-7의 줄: 6차의 지적으로 고친 자리다). "판정", "요구사항", "task" 칸은 `c035415`와도 글자 그대로다. 판정의 수는 채택 0, 바꿔서 채택 1, 채택하지 않음 7, 대응하는 결정 없음 6, 갈림 11이다. 5.9: task 16, 생각과 task의 대응 54, 두 commit과 같다. 번호가 붙은 항 예순넷 |
| 금지된 경로(`checks.py`의 8) | 걸린 것 0. 바뀐 경로는 "바꾼 파일과 까닭"의 것이다. 기록 파일 다섯은 이 회차에 바꿨고 8이 기록 파일로 표시한다. `docs/TRACEABILITY.csv`, `docs/specifications/`, ADR-036, ADR-038, code와 계약, gate 파일에 닿지 않았다 |
| 더한 줄 15551개의 개인 정보 검사(첫 표와 같은 꼴들. 저장소 밖의 script. 합친 main `e0dfb15`에 대어 더한 줄이다) | 걸린 것 20, 개인 정보는 없다. 첫 표와 같은 스물이다: Reference 저장소의 공개 URL 열다섯, 소유자의 원문에 있는 장비의 기종 이름 다섯. IPv4 꼴, 홈 directory와 임시 작업 경로, e-mail 꼴, 계정·host 이름은 0이다. E의 source의 저자 표기 줄은 옮기지 않았다 |
| 마지막 `git status --short` | PR에 적는다 |

돌리지 않은 것(6차 뒤): `mise exec -- make check`(web의 lint·test·build, Go의 vet·test·build, compose, buf). CI가 올린 뒤에 그것들을 돈다: 그 결과는 조정 agent가 본다.

**7차 리뷰 뒤에 다시 돌린 것**(2026-12-25. commit을 적지 않은 줄은 commit `8a73436`의 tree다. 그 뒤의 tree의 것은 "task P1-001E의 merge 기록 뒤에 다시 돌린 것"에 있다. 그 tree는 main `b02e29b`를 합치고 번호를 옮기고 7차의 low와 관찰이 든 자리를 고친 뒤다. `make check`와 Go의 test는 이 회차에도 돌리지 않았다: 이 task의 변경은 문서와 `context/` 아래의 기록뿐이다. main에서 들어온 test의 변경은 그 PR의 것이고 CI가 올린 뒤에 돈다).

| 검사 | 결과 |
|---|---|
| E의 clone의 상태(읽기만) | `git rev-parse HEAD` = `d0af34a68472921bd7e1689a67d2e2a1702800aa`, `git status --porcelain` 출력 없음. 7차 뒤에 clone을 읽지 않았다(아래의 자리의 대조만 했다) |
| `python3 scripts/validate_bundle.py` | `PASS: 30 policies / 30 trace rows / 30 acceptance cases, all specs present; 8 phases; …`의 한 줄, exit 0 |
| `mise exec -- make docs-check` | exit 0(`validate_bundle.py` PASS, `scripts/test_pr_audit.py` 66개 OK) |
| `python3 context/evidence/OPS-015/checks.py b02e29b` | `RESULT: PASS`. 출력은 [`checks_output.txt`](checks_output.txt). base는 마지막에 합친 main이다. 판정의 수는 그대로다(E: 25 = 0 + 1 + 7 + 6 + 11, 합 105 = 13 + 11 + 38 + 25 + 18. 5.9의 task 열여섯). 리뷰 장부: 1차–7차, 지적 62(1차 26, 2차 6, 3차 4, 4차 8, 5차 7, 6차 8, 7차 3: Codex CLI medium 20·low 19, Claude reviewer medium 1·low 22), 관찰 29. 7차에서 reviewer가 앞선 지적에 낸 상태: Codex CLI는 닫힘 36, Claude reviewer는 닫힘 23, 열림 0. 작성 agent의 처분: reviewer가 닫은 것 59, 고쳤다 3(7차의 새 지적 셋: 닫힌 것이 아니다). 14: 항목 셋(BL-272, BL-273, BL-274)과 task 기록과 가리키는 번호가 적은 대로다 |
| `python3 context/evidence/OPS-015/cite_ranges.py` | `RESULT: PASS`. 출력은 [`cite_ranges_output.txt`](cite_ranges_output.txt). 인용 1100개 가운데 5.2의 범위 밖 0 |
| `python3 context/evidence/OPS-015/sweep.py check b02e29b 857d687`, `… 6a24eab`, `… 720a888`, `… c035415`, `… 07d32a6`, `… 743d07a`, `… check b02e29b` | 일곱 다 `RESULT: PASS`(결과가 적히지 않은 문장 0). 출력은 [`sweep_check_output.txt`](sweep_check_output.txt), 수는 위 "훑기와 대조의 결과 (7차 뒤)"에 있다 |
| 인용한 `파일:줄`이 그 commit에 있는 파일이고 줄이 파일의 길이 안인가(저장소 밖의 script) | 인용 1100개(파일 34개)에 어긋난 것 0, 5.2의 범위 161개(파일 61개)에 어긋난 것 0. 자리가 있다는 것뿐이다 |
| `python3 context/evidence/OPS-009/registry_rules_check.py` | exit 0, `total flagged: 0`(항목 274, task 63, 규칙 스물일곱. 쓰인 예외 4는 main의 것 그대로다). script와 예외의 목록을 고치지 않았다. 출력은 [`registry_rules_check.txt`](registry_rules_check.txt)에 두었다. main `b02e29b`의 따로 낸 checkout에서도 0이었다(항목 271, task 62) |
| `python3 context/evidence/OPS-009/conservation_check.py` | exit 0, `flagged: 0`. script와 손으로 적는 표를 고치지 않았다. 출력은 [`conservation_check.txt`](conservation_check.txt)에 두었다 |
| 두 기록 파일의 JSON 읽기(겹친 key를 거부하는 읽기) | `context/BACKLOG.yaml`: 항목 274, 겹친 key 0. `context/ACTIVE_TASKS.yaml`: task 63, 겹친 key 0 |
| registry의 대조(합친 main `b02e29b`의 registry에 항목마다, 칸마다) | 기존 항목 271개가 모두 같다(달라진 칸 0). 더한 항목 셋(BL-272, BL-273, BL-274). 머리의 칸 가운데 달라진 것은 `incremental_checks`뿐이고 앞의 열두 줄은 같으며 한 줄이 늘었다. task 목록: 기존 task 62개가 모두 같고 OPS-015 하나가 늘었다 |
| 옮긴 항목의 대조(`743d07a`의 registry의 그 셋에 칸마다) | 달라진 칸은 `id`(셋), `note`(셋: 옮긴 것과 고친 것을 이어 붙였다), `source_adr`(셋: R7-L1), `description`(둘: R7-L2)뿐이다. title, 분류, 우선순위, 상태, 목표 Phase, 수용 기준, 활성화 조건, 승인의 칸, 관련 요구사항, 묶인 줄은 같다 |
| `python3 context/evidence/OPS-012/check_phrases.py` | `PASS: REMAINS 0, lists not in one place 0` |
| `git diff --check b02e29b`, `git diff --check b0eca3d` | 둘 다 출력 없음 |
| 시작 base와의 차이(`git diff --numstat b0eca3d -- docs/`) | Reference 분석 433 / 6, ADR-039 62 / 0, 차이 분석 48 / 0, task catalog 3 / 1. **ADR-039와 차이 분석에서 지운 줄은 0이다.** 7차 뒤의 commit은 `743d07a`와의 차이로 Reference 분석, 차이 분석, ADR-039에서 한 줄씩을 고쳤다(모두 이 task가 더한 줄이다). task catalog는 고치지 않았다 |
| 합친 main과의 차이 가운데 기록 파일(`git diff --numstat b02e29b`) | `context/BACKLOG.yaml` 117 / 0, `context/ACTIVE_TASKS.yaml` 60 / 0, `context/HANDOFF.md` 8 / 2, `context/PROJECT_STATUS.md` 1 / 0, 감사 보고 66 / 9(더한 줄 / 지운 줄). 지운 줄은 수의 문장을 지금의 수로 고친 줄과, 그 뒤에 새 줄을 이어 붙인 줄이다 |
| 판정 열과 대응이 그대로인가(저장소 밖의 script. `743d07a`의 5.8과 5.9에 칸마다 대었다) | 5.8의 스물다섯 줄과 5.9의 줄이 모두 글자 그대로다. 판정의 수는 채택 0, 바꿔서 채택 1, 채택하지 않음 7, 대응하는 결정 없음 6, 갈림 11이다. 5.9: task 16, 생각과 task의 대응 54. 번호가 붙은 항 예순넷 |
| 금지된 경로(`checks.py`의 8) | 걸린 것 0. `b02e29b`에 대어 바뀐 경로는 이 task의 것뿐이다: 문서 넷, 지시의 원문 기록 둘, 이 증거 directory, 기록 파일 다섯. main에서 들어온 code와 test의 파일은 이 task가 고친 것이 아니다 |
| 더한 줄 18389개의 개인 정보 검사(첫 표와 같은 꼴들. 저장소 밖의 script. 합친 main `b02e29b`에 대어 더한 줄이다) | 걸린 것 22, 개인 정보는 없다. 첫 표와 같은 스물에 둘이 늘었다. 스물: Reference 저장소의 공개 URL 열다섯, 소유자의 원문에 있는 장비의 기종 이름 다섯. 늘어난 둘: 이번에 둔 `registry_rules_check.txt`의 한 줄이 registry의 BL-076(main의 항목이다)의 글을 옮기고, 그 글에 CLI의 설정 directory의 일반적인 이름 둘이 물결표로 시작하는 꼴로 있다. 계정 이름이 든 경로가 아니다. IPv4 꼴, 계정 이름이 든 홈 directory와 임시 작업 경로, e-mail 꼴, 계정·host 이름은 0이다 |
| 마지막 `git status --short` | PR에 적는다 |

## 남은 "넷"과 A–D

Reference를 넷으로 세거나 A–D로 드는 글을 저장소 전체에서 검색했다("Reference A–D", "A~D", "네 Reference", "Reference 넷", "네 프로젝트", "네 저장소", "넷에 공통", "넷 가운데", "넷 어디", "넷을 함께", 네 프로젝트의 이름을 나란히 적은 것). Reference에 대한 것으로 남은 곳과 그대로 둔 까닭이다. 같은 낱말이 다른 것을 세는 줄(backlog의 "결정 넷 가운데", runbook의 환경 변수 넷 같은 것)은 Reference와 무관해서 적지 않는다.

| 자리 | 남은 글 | 그대로 둔 까닭 |
|---|---|---|
| `context/audits/`의 지시 28·32·34·35의 기록 | 소유자의 글(지시 28의 목록, 지시 32의 "Overseer, Trizano, Paseo, Agent Dashboard 각각에 대해", 지시 34 §3의 "다음 네 프로젝트", 지시 35의 "기존 A~D") | 원문이다. 지시 34는 지시 35 전에 쓰인 글이다 |
| `context/evidence/OPS-013/`(README, `backlog_changes.md`) | "네 저장소" | 다른 task의 그때의 증거다 |
| ADR-039 배경, 대안 1, 한계 13 | "공개된 네 프로젝트", "넷 가운데", "네 프로젝트" | 지시 28 때의 결정 기록이다. "Reference E의 추가" 1과 한계 16이 그 "넷"이 A–D이고 E에도 같다는 것을 적는다 |
| ADR-039 "Reference 기반 구현 정책" 1항 | "지시 28이 든 넷(…)과 소유자가 뒤에 더하는 것" | 지금도 참이다. 바로 아래에 날짜가 있는 주를 달았다 |
| 차이 분석 1–3절, 5절 | "네 저장소", "넷 어디에서도", "넷 다", "넷을 함께 보아 얻은 것", "Reference" 열의 A–D | 그 문서의 머리가 `cb37a8b` 시점의 기록이라고 적은 절이다. 머리의 새 줄과 6절이 그것이 A–D에 대한 것임을 적는다. 4절(살아 있는 표)에는 Reference가 없다 |
| Reference 분석 "읽는 법"의 "네 저장소의 clone", "네 clone" | A–D의 조사 방식 | 바로 아래의 "5절(Reference E)" 항목이 그 낱말이 A–D의 것이고 E는 어떻게 다른지를 적는다 |
| Reference 분석 "한눈에" 아래 "글자 A–D는 …" | A–D와 차이 분석의 열 | 고친 문장이다: E가 그 열에 없고 6절에 있다는 것을 더했다 |
| `context/HANDOFF.md`, `context/PROJECT_STATUS.md`, `context/ACTIVE_TASKS.yaml`, `context/BACKLOG.yaml`, PRD, 로드맵 | Reference를 넷으로 세거나 A–D로 드는 문장이 없다 | 고칠 것이 없다. **OPS-015의 기록은 앞의 세 파일에 아직 없다**: 이 task는 그 파일들을 고치지 않고 조정 agent가 더한다 |

고친 곳: Reference 분석의 제목과 "확인하지 못한 것 (다섯에 공통)", task catalog의 이름 목록.

## 작성자의 읽기 (reviewer와 소유자가 본다)

지시와 명세가 글자로 정하지 않아 작성 agent가 정한 것이다. 틀렸으면 고친다. **2와 3은 소유자의 글의 뜻에 대한 읽기여서 소유자의 확인을 구한다**(ADR-039 "Reference E의 추가" 3의 (나)와 (다)). 작성자의 읽기이고 소유자가 확인한 것이 아니다: **확인 전에는 소유자의 문장이 기준이다.** 1은 거두었다.

1. **거두었다(1차 리뷰 뒤, 조정 agent의 결정).** 처음에는 지시 35 §6의 7 "단위, 통합, 회귀 및 장애 상황 테스트"의 "장애 상황 테스트"를 그 기능에 장애의 처리가 있는 task가 하는 것으로 좁혀 읽었다. 소유자의 단계를 좁히는 읽기여서 두지 않는다: 그 문장이 적힌 그대로 걸린다.
2. **"Test Code 확인"**(§6의 3). Reference의 test를 읽는 것으로 읽었다: 실행하지 않는다.
3. **관점 열**(§3 "다음 관점에서 기술적으로 분석한다"). 지시 32의 일곱에 "데이터 정합성", "Event 처리 및 중복 방지", "테스트 전략 및 회귀 방지"가 더해진 것이다. E의 분석에 대한 것으로 읽었다: task가 E의 그 기능을 더 분석할 때에도 E에 대해서는 그 열로 본다. 정책의 일곱 관점과 네 기준의 글은 고치지 않았고, A–D를 열 관점으로 다시 분석하라는 뜻으로 읽지 않았다.
4. **판정의 열 둘.** 조사 기록의 판정("그 기술이 AEOS에 쓸 만한가")과 Reference 분석의 "판정의 뜻"("AEOS의 결정 문서에 같은 쪽의 결정이 있는가")은 같은 낱말을 쓰지만 뜻이 다르다. 조사의 글을 고치지 않고 "조사의 판정" 열에 두고, 문서의 뜻에 따른 "판정" 열을 작성 agent가 따로 적었다. 수는 "판정" 열로 센다. 조사가 "채택"으로 적은 넷이 "판정" 열에서 채택이 아닌 것은 AEOS에 그 결정이 아직 없거나 한 줄에 여러 판정이 섞여서다.
5. **번호를 다시 붙인 것.** 조사 기록의 1–25를 참-1–18과 피-1–7로 옮겼다(1–4절의 꼴). 대응은 위 표다.
6. **ADR-039에 더한 방식.** 결정과 정책의 글을 고치지 않고 날짜가 있는 절 하나와 주 셋을 더했다. 배경, 대안 1, 한계 13의 "넷"은 이력으로 두었다. "Reference E의 추가"에서 따옴표 안은 소유자의 글이고 밖은 작성 agent의 읽기다. E의 기술을 기존 결정에 대어 놓은 표(4)는 새 결정이 아니다.
7. **지시 35 §6의 "아직 그 절에 없는 것"이 있는가.** 순서 여덟은 그 절의 항과 단계에 하나씩 대응하고, "재사용", "다섯 전체를 반복 분석하지 않는다", "검토만으로 완료하지 않는다"는 3항, 1항·5항, 2항의 7단계·6항에 이미 있다고 읽었다. 그래서 정책에 항을 더하지 않고 소유자의 문장과 대응만 남겼다.
8. **지시 35 §4의 원칙 열하나.** 새 규칙으로 적지 않았다. 넷은 "Reference E의 추가"가 기존 결정에 대어 인용했다("CLI 내부 비공개 데이터 및 세션 파일 직접 분석 금지", "전체 대화 및 민감한 Prompt의 기본 수집 금지", "Terminal 출력 문자열만으로 실행 상태 확정 금지", "검증되지 않은 외부 설치 Script 실행 금지"). 나머지 일곱(공식 CLI·SDK·Hook·API 우선, credential 수집 금지, 지원 여부를 capability로 구분, 공식으로 지원되지 않는 제어 방식 금지, 경과 시간이나 CPU 사용량만으로 강제 종료 금지, license 정책 준수, source code와 UI asset의 복사 금지)은 ADR-039 결정 2·4–7이 이미 적는 것으로 읽었다. 문장마다의 대조표는 만들지 않았다.
9. **task catalog.** 그 문서에는 task마다 Reference를 적는 칸이 없다: Reference와 task의 색인은 Reference 분석의 "관련 task" 표가 가진다(1–4절의 9항). 그래서 표에 칸을 더하지 않고 문단 하나로 E의 표를 가리켰다. P3-003은 1차 리뷰 뒤에 E의 표에 넣었다. P2-004는 지시가 든 id이고 지금의 분석이 E에서 대응하는 구현을 찾지 못했다: "관련 Reference가 아니다"라고 적었던 것은 정책의 말보다 세서 거두었고, 그 task가 시작할 때 확인하고 한 줄로 적는다고 적었다(정책 1항의 (ㄴ), 4항). P3-002는 지시가 들지 않았으나 E의 표에 있다(가격 bucket과 budget).
10. **차이 분석.** 1–3절과 5절은 시점 기록이어서 고치지 않고 6절을 더했다. 2절의 "Reference" 열의 글자는 A–D 그대로다. "빈 곳"이라고 적은 것은 Reference 분석 5.8의 "대응하는 결정 없음"이고 상태가 아니다.
11. **"한눈에"의 E 줄.** A–D의 줄은 조사가 연 파일의 수를 적는다. E의 조사 기록은 수를 세지 않고 영역별 표를 주었다: 수를 지어내지 않고 "수를 센 기록이 없다"고 적었다.
12. **그 프로젝트의 글자 그대로의 문구.** 주석의 짧은 인용 둘, CI job의 이름 하나, 값의 이름에 붙은 말 하나를 설명으로 바꿨고, process를 찾는 OS 명령의 표기를 "process 목록"으로 바꿨다(Reference 분석 "옮기면서 바꾼 것"). 식별자와 `파일:줄`은 남겼다.
13. **backlog 후보의 분류.** 셋 다 `decision`으로 읽었다(새 제품 요구사항. 하나는 외부 전송도 든다. Kanban 꼴의 화면은 기존 화면의 보기 방식으로 정해지면 새 요구사항이 아니다). hook을 받는 길은 정해진 것도 승인된 것도 없는 설계의 질문으로 읽었다: BL-077·BL-227의 자료로 읽었던 것은 거두었다.
14. **요구사항 id.** 새 id를 만들지 않았다. Reference 분석 5.8이 쓰는 id는 PRD의 CC-01–CC-08과 XP-02다. `docs/TRACEABILITY.csv`에 줄을 더하지 않았다: 요구사항이 늘지 않았고 어느 검사도 그 줄을 요구하지 않았다.

## 알려진 한계

- **공식 hook 문서와의 대조는 확인된 것이 아니다**(위 "확인하지 못한 것"). P2-002가 다시 확인한다.
- E를 실행하지 않았고 E의 test를 돌리지 않았다. 동작에 대한 문장은 조사가 code에서 읽은 것이다.
- 작성 agent가 다시 읽은 것은 판정이 기대는 문장의 자리와 리뷰가 든 파일까지다(Reference 분석 5.2의 셋째 열). 그 밖의 서술이 맞는지는 조사 agent의 읽기에 달려 있다. 다시 읽은 것도 작성자의 읽기다: 독립 reviewer가 본다.
- provider가 무엇을 내는지는 어느 것도 확인하지 않았다. 공식 문서를 받아 보지 않았다.
- "판정" 열은 작성 agent가 AEOS의 결정 문서를 읽어 적은 것이다: 독립 reviewer가 그 열을 결정 문서에 대어 보아야 한다.
- 2차 리뷰 뒤의 훑기에서 문장마다 적은 결과(줄로 받쳐진다, 한정하는 꼴이다, E에 대한 문장이 아니다)는 작성 agent의 판단이다. script는 결과가 적혀 있는지를 볼 뿐이다. 3차 뒤에도 같다: "줄로 받쳐진다"는 작성 agent의 읽기이고 검증이 아니다.
- 3차 리뷰 뒤의 수정이 맞다는 보장은 없다: 위 "이 방법이 보장하지 못하는 것 (3차 뒤)"의 여덟 항이 그 한계다. 갈래를 센 것도, 기대는 줄을 정한 것도, 고쳐 적은 글을 다시 source에 댄 것도 작성 쪽이다.
- 3차 리뷰 뒤에 "더 분석하지 않았다"로 줄인 주제(Reference 분석 5.7의 목록)에 대해 이 저장소의 문서는 E가 어떻게 하는지를 말하지 않는다. 그 주제에서 시작하는 task가 E의 파일을 읽어야 한다.
- 4차 리뷰 뒤의 수정이 맞다는 보장도 없다: 위 "이 방법이 보장하지 못하는 것 (4차 뒤)"의 9–19가 그 한계다. 결론을 뽑은 것도, 두 물음에 답한 것도, 가르는 줄을 읽은 것도 작성 쪽이다. 이번에 읽은 함수가 다시 부르는 함수는 읽지 않았다.
- 5차 리뷰 뒤의 수정이 맞다는 보장도 없다: 위 "이 방법이 보장하지 못하는 것 (5차 뒤)"의 20–31이 그 한계다. 항에 번호를 붙인 것도, 다섯 물음에 답한 것도, 가리키는 글이 그 항보다 세지 않다고 본 것도 작성 쪽이다. 5.6의 이름은 참-4만 고쳤다: 나머지 이름은 이름으로 두고 한정은 항에 있다고 적었다.
- backlog 후보 셋은 registry의 항목이 되었고(BL-272, BL-273, BL-274) `context/ACTIVE_TASKS.yaml`, `context/HANDOFF.md`, `context/PROJECT_STATUS.md`에 OPS-015의 기록이 있다(6차 리뷰 뒤의 기록의 commit: 위 "기록의 반영 (6차 뒤)"). 7차에 그 지적을 낸 reviewer들이 그 넷을 닫았다(Claude reviewer의 L9와 N3, Codex CLI의 M12와 R2-L2). 항목의 번호는 7차 뒤에 한 번 옮겼고, 이 PR이 merge되기 전에 다른 PR이 또 먼저 들어오면 다시 옮겨질 수 있다. 8차에 두 reviewer가 7차 뒤의 commit들을 읽었고 Codex CLI가 R7-L1, R7-L2, R7-L3을 닫았다. **8차 뒤의 commit은 reviewer가 읽은 것이 아니다**: Codex CLI의 R8-L1은 고쳤다고 적었을 뿐이고 닫힌 것이 아니며, task P1-001E의 merge 기록에 낸 R8-M1과 N13도 닫힌 것이 아니다. 항목의 목표 Phase와 관련 요구사항의 id는 작성자의 읽기다.
- 받은 원문 파일과 조사 기록은 저장소에 없다. 원문은 기록의 `text` 블록이 그 글이고, 조사 기록에서 저장소에 필요한 것은 Reference 분석 5절과 이 README에 있다.
- 이 README는 자체 검증의 기록이다. 독립 리뷰가 아니다.
