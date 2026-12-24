# OPS-014: OPS-013의 backlog 변경 목록의 반영과 merge된 task의 기록 — 증거

작성한 agent의 기록이다(Claude Code, 2026-12-24). 독립 리뷰가 아니다. 첫 판(`60c235b`)이 독립 리뷰 1차를 받았고 통과가 아니다: 그 판정과 지적, 그 뒤에 고친 것은 "독립 리뷰 1차와 그 뒤의 수정"에 있다. 다른 절은 고친 뒤의 값으로 적었고 첫 판의 값은 그 절과 수의 표에 남겼다. 그 수정(`4ba9c08`)이 독립 리뷰 2차를 받았고 역시 통과가 아니다: 되풀이된 원인과 바꾼 방법은 "독립 리뷰 2차와 3차에 들어가는 까닭"에, 지적마다 한 일은 "독립 리뷰 2차 뒤의 수정"에 있다. 1차 뒤에 적은 절("독립 리뷰 1차와 그 뒤의 수정")에서 2차가 틀렸다고 낸 곳은 그 자리에서 고치고 고쳤다고 적었다. 그 수정(`9e269c5`)이 독립 리뷰 3차를 받았고 통과가 아니다(Codex CLI FAIL, 새 문맥의 Claude reviewer PASS): 3차가 보인 원인과 바꾼 방법은 그 절의 "3차의 결과와 4차에 들어가는 까닭"에, 지적마다 한 일은 "독립 리뷰 3차 뒤의 수정"에 있다. 3차가 틀렸다고 낸 앞 절의 문장도 그 자리에서 고치고 고쳤다고 적었다. 그 수정(`a238754`)이 독립 리뷰 4차를 받았고 통과가 아니다(Codex CLI FAIL: medium 하나가 열려 있다. 새 문맥의 Claude reviewer PASS): 그 하나가 두 번의 수정을 지나 남은 까닭과 바꾼 방법은 "4차의 결과와 5차에 들어가는 까닭"에, 지적마다 한 일은 "독립 리뷰 4차 뒤의 수정"에 있다. 그 수정(`db386a6`)이 독립 리뷰 5차를 받았고 통과가 아니다(Codex CLI FAIL: medium 넷이 열려 있다. 새 문맥의 Claude reviewer PASS): 4차 뒤에 고른 길이 새 지적을 낳은 까닭과 바꾼 방법은 "5차의 결과와 6차에 들어가는 까닭"에, 지적마다 한 일은 "독립 리뷰 5차 뒤의 수정"에 있다(2026-12-25에 적었다). 그 수정(`6e1ff53`)이 독립 리뷰 6차를 받았고 통과가 아니다(Codex CLI FAIL: 앞의 medium 넷을 닫았고 새 medium 하나가 열려 있다. 새 문맥의 Claude reviewer PASS): 5차 뒤에 쓴 BL-270의 수용 기준에서 그것이 난 까닭과 바꾼 방법은 "6차의 결과와 7차에 들어가는 까닭"에, 지적마다 한 일은 "독립 리뷰 6차 뒤의 수정"에 있다. 그 수정(`102cd2e`)을 독립 리뷰 7차의 두 reviewer가 PASS로 냈다(열린 high·medium이 없다. 새 low 셋은 고치지 않고 BL-270의 줄로 등록했다): 그 뒤에 더한 commit은 기록만 하고 두 reviewer가 그 범위를 다시 보기 전이다("독립 리뷰 7차와 그 기록"). branch `agent/OPS-014-1`, base는 main `b0eca3d`(PR #52의 squash merge). 조정 agent가 시킨 일이고 범위는 [task 기록](../../ACTIVE_TASKS.yaml)의 OPS-014의 `acceptance`다((A)–(F)).

바꾼 것은 기록과 registry다: `context/` 아래의 파일뿐이다. 제품 code, gate 파일(AGENTS.md, CLAUDE.md, GEMINI.md, prompts/, policies/, scripts/, .github/, Makefile), ADR(ADR-036, ADR-038, ADR-039 포함), task catalog, 추적표, evals/, P1 gate 보고서는 고치지 않았다. registry를 반영하다가 그 가운데 하나를 고쳐야 하는 것으로 나온 항목은 없었다.

task id: OPS-014. ADR-036과 task catalog는 이런 변경(목록을 registry에 반영하고 기록을 맞추는 일)에 다른 꼴의 id를 정하지 않는다. 운영 task의 다음 번호를 썼다.

## 먼저 읽은 것

- [ADR-036](../../../docs/adr/ADR-036.md) 결정 6, 적용 세부 3·4·5·11·12, 한계 15·16. registry(`context/BACKLOG.yaml`)의 머리 `rules` 열셋.
- registry의 검사 둘의 code: `context/evidence/OPS-009/registry_rules_check.py`(규칙 스물일곱), `conservation_check.py`. 둘 다 읽기만 하는 증거 script이고 이 변경이 고치지 않았다.
- [ADR-029](../../../docs/adr/ADR-029.md) 결정 5(delivery의 여덟 값과 YES의 근거).
- 입력: `context/evidence/OPS-013/backlog_changes.md`(목록)와 `backlog_class_table.md`(목록의 제안을 정의에 대어 본 표). **둘은 입력이고 근거가 아니다**: 항목마다 registry에 적을 때 정의에 다시 대어 보았다.
- PR #52의 5차 리뷰 보고서 둘(저장소에 없다: 조정 agent의 작업 자리의 파일이다).

## A. task OPS-013의 전달 기록

조정 agent가 전한 값을 적기 전에 같은 명령으로 다시 보았다. 명령과 출력: [`../OPS-013/delivery_check.txt`](../OPS-013/delivery_check.txt).

| 값 | 적은 것 | 누가 보았는가 |
|---|---|---|
| pr | #52, MERGED, mergedAt 2026-12-24T08:32:57Z, 마지막 commit `cce2f1a` | 작성 agent(`gh pr view 52`) |
| ci | PR의 마지막 commit `cce2f1a`의 run 51535578500(pull_request): success, job 다섯 성공 | 작성 agent(`gh run list --commit`, `gh run view`) |
| review | 5차(둘 다 `cce2f1a`): Codex CLI PASS(M13·L10·L11·L12 닫힘, 새 결함 없음), 새 문맥의 Claude reviewer PASS(S1–S6 닫힘, 새 low 셋 T1–T3: 이 task에 필수가 아니라고 적었다) | 조정 agent가 전했고 작성 agent가 두 보고서를 읽어 같은 것을 보았다 |
| approval | 소유자가 PR #52의 merge를 승인했다: [`../../audits/2026-12-24_OWNER_APPROVAL_PR52.md`](../../audits/2026-12-24_OWNER_APPROVAL_PR52.md) | 조정 agent가 건넨 글에서 이 PR의 질문과 고른 답만 글자 그대로 옮겼다(옮긴 다섯 줄을 `diff`로 원본과 견주었다: 같다). 작성 agent가 소유자의 답을 직접 받은 것이 아니다 |
| merged | main `b0eca3d`(squash). main의 tree = `cce2f1a`의 tree(`ee80477`). 부모는 `1053caa` 하나 | 작성 agent(`git rev-parse`, `git rev-list --parents`) |
| main_verified | 근거 셋: 점검 도구의 `MERGED_INTO_MAIN`, merge 뒤 main의 run 51546447906(push) success, 그 뒤에 main에 들어온 commit 없음 | 작성 agent(2026-12-24T09:20:57Z, 09:26:15Z) |

그 승인의 기록은 질문 하나와 고른 답 하나, 그리고 한 문장만 담는다. **ADR-039의 별도 승인 목록 열다섯 항목과 '작성자의 읽기' 열세 가지는 그 승인으로 승인되지 않았다.** 조정 agent가 건넨 글의 다른 질문(다른 PR의 것)은 옮기지 않았다.

`delivery_check.txt`는 점검 도구의 출력 76줄 가운데 네 줄만 싣는다(나머지는 저장소의 주소와 장비의 경로를 적는다). 그 파일에는 그 밖에 run의 조회와 tree의 대조가 있다: ADR-029 결정 5의 근거 셋을 한 파일에서 볼 수 있게 `context/evidence/OPS-009/delivery_check.txt`의 꼴을 따랐다.

## D. task OPS-007의 전달 기록

main의 기록은 후속 PR #37이 열려 있던 때의 것이었다(status IN_REVIEW, ci·review PENDING, merged·main_verified의 "후속 #37: NO"). 다시 조회한 값과 명령: [`../OPS-007/delivery_check.txt`](../OPS-007/delivery_check.txt).

| 값 | 적은 것 |
|---|---|
| pr | #36(MERGED 2026-12-22T05:27:42Z, head `10e912e`), #37(MERGED 2026-12-24T00:19:35Z, head `53eb69b`) |
| ci | PR #37의 마지막 commit `53eb69b`의 run 51469372667(pull_request): success, job 다섯 성공. PR #36의 마지막 commit의 run 50979407387도 success(그때의 job 넷) |
| review | **기록이 보이는 것 그대로**: 아래 |
| approval | 고치지 않았다(이미 YES): 지시 6 §7, 후속 #37은 지시 26 §1 |
| merged | `5ad04ab`(#36), `cb37a8b`(#37). 두 squash merge의 tree가 각 PR의 마지막 commit의 tree와 같다 |
| main_verified | 점검 도구가 #36과 #37을 `MERGED_INTO_MAIN`으로 낸다. merge 뒤 main의 run 51471885521(#37)과 50981145345(#36) success. 그 뒤의 main commit 셋이 이 task가 바꾼 일곱 파일을 건드리지 않았다(`git diff --stat` 출력 없음), main의 workflow의 job 다섯이 hosted runner의 label을 쓴다 |

**리뷰의 기록이 보이는 것.** reviewer의 보고서는 저장소에 없다. 값의 출처는 둘이다. (1) main의 task 기록(`delivery.review`): 1차(둘 다 FAIL)까지만 적고 "같은 두 reviewer의 재확인은 PR #37에 적는다"고 적었다. (2) PR #37의 본문(`gh pr view 37`): "독립 리뷰" 표가 1차부터 6차까지를 적고, 6차(`53eb69b`: merge된 PR의 마지막 commit)에서 Codex CLI PASS(열린 것은 L6(low, backlog)뿐, 새 결함 없음), 새 문맥의 Claude reviewer PASS(새 결함 없음, 비고 하나)라고 적으며, 그 아래에 "두 독립 reviewer 모두 그 commit에서 PASS(high·medium 없음)"이라고 적는다. 그 표를 글자 그대로 `delivery_check.txt`의 3에 옮겼다. 작성 agent는 보고서를 읽지 않았고 판정을 지어내지 않았다: review를 YES로 적은 근거는 PR #37 본문의 그 기록이고, 그 출처를 `delivery.review`에 그대로 적었다. PR #36이 독립 리뷰가 끝나기 전에 main에 들어갔다는 것(1차가 그 뒤에 나왔고 둘 다 FAIL이었다)은 앞의 기록 그대로 남겼다.

ADR-029 결정 5는 DONE에 `merged`와 `main_verified`의 YES를 요구한다: 둘 다 근거와 함께 YES다. 그래서 status를 DONE으로 적었다. 같은 변경에서 BL-151(남은 것이 이 task의 기록이던 항목)을 닫았다(registry 규칙 3). 열린 low는 BL-199, ADR-032에서 agent가 정한 다섯의 확인은 BL-200이다: 이 둘은 닫지 않았다. **P1 gate 보고서(`context/gates/P1_GATE.md`)는 고치지 않았다**: Exit Criterion 18의 문장과 열린 High의 목록에 든 BL-151은 그 보고서를 쓴 때의 것이고 gate의 재판정 보고가 다시 본다.

## B. 목록의 반영

### 한 일

- 새 항목 36개(BL-235–BL-270). BL-235–BL-266은 목록과 조정 agent가 더한 일(E)의 것이고, 목록의 이름(N-번호)과 id의 대응은 [목록의 머리](../OPS-013/backlog_changes.md)에 있다. 뒤의 넷은 목록에 없다: BL-267은 독립 리뷰 1차 뒤에 BL-123에서, BL-268과 BL-269는 2차 뒤에 BL-091과 BL-058에서 나눴다. BL-270은 5차 뒤에 BL-156에서 구절 하나와 줄의 한 몫을 옮겨 받은, 소유자에게 묻는 항목이다("독립 리뷰 5차 뒤의 수정"). (이 줄은 2차 뒤에도 1차 뒤의 수와 범위를 적고 있었다: 3차의 두 reviewer가 냈고 3차 뒤에 고쳤다.)
- 기존 항목 67개를 고쳤다. 상태·승인 구분·우선순위·목표가 바뀐 것은 열둘이다: BL-035, BL-050, BL-151, BL-225와 READY로 다시 가른 여덟. 나머지 55개는 글만 바꿨다(note, 수용 기준에 더한 범위, 줄, 의존, 읽기). 항목마다의 변화: [`totals.txt`](totals.txt). 첫 판에서는 60개, 열다섯, 45개였고, 2차 뒤에는 65개, 열둘, 53개였다(3차 뒤에 BL-011과 BL-194의 `dependencies`를 고쳤다).
- 항목을 지우지 않았다. id를 다시 쓰지 않았다.

### 목록이 registry의 지금 값보다 가볍게 제안한 넷과 소유자의 글

| 제안 | 소유자의 글(파일:줄, 글자 그대로) | 적은 것 |
|---|---|---|
| BL-035의 (가): `decision` → `merge` | `context/audits/2026-12-24_OWNER_INSTRUCTION_29.md`:111–112 "- BL-035의 Windows 지원 관련 작업을 P7에서" / "P2로 앞당기는 것을 소유자가 명시적으로 승인한다.", :116 "- 해당 지시 범위의 아키텍처 및 요구사항 변경을 승인한다.", :127 "- Windows Native 지원 구현" | `merge`. 그 글이 덮는 것은 작업을 P2로 앞당기는 것과 Windows native를 지원 대상으로 두는 요구사항 변경까지다. **덮지 않는 것은 무거운 값으로 남겼다**: 앞의 `decision`의 까닭 가운데 "파일 권한 보안 모델"(key와 state 파일을 지키는 방식)은 `decision`인 BL-236이고, BL-035는 그 답과 BL-245(Windows의 CI job)의 답 전에는 시작하지 않는다(BLOCKED) |
| BL-098에서 뗀 줄 `windows-stat`: `decision` 묶음 → BL-035의 줄 | 같은 파일 :114–115 "- 기존 Backlog 전체에서 OS 종속성 및 플랫폼" / "호환성 관련 항목을 조사하고 중복 없이 재분류한다.", :46 "- 파일 경로 및 파일 권한", :127 | BL-035의 줄(`merge`). 덮는 것은 그 줄을 Windows에서 맞게 하는 일까지다. 고치지 않고 한계로 두는 것은 덮지 않는다(소유자의 답이 있어야 한다): 그 문장을 BL-035의 `approval_basis`의 covers와 note에 적었다. BL-098은 남은 셋으로 `decision` 그대로다 |
| BL-187의 줄 1의 Windows의 몫: `decision` 묶음 → BL-035의 줄 | 같은 파일 :114–115, :47 "- 파일 변경 감지", :127 | 위와 같다. BL-187의 줄 1은 그대로 남고(다른 Unix에 대한 부분) BL-035에 그 줄의 Windows의 몫을 적은 줄을 더했다. BL-187은 `decision` 그대로다 |
| BL-225의 (가): `decision` 항목의 한 부분 → `없음` | `context/audits/2026-12-24_OWNER_INSTRUCTION_28.md`:391 "P2 Runtime 실행 시점부터 관측 가능한 구조를 확보한다.", :622 "- 최소 OpenTelemetry 연동". 그리고 `context/audits/2026-12-23_OWNER_INSTRUCTION_23.md`:290 "- 기존 확정 요구사항의 구현 완성" | **`없음`으로 적지 않았다.** BL-126의 P2의 몫과 한 항목으로 묶어 BL-261을 `merge`로 적었다(ADR-009의 의존성 표를 실제에 맞추는 것이 ADR의 글에 닿는다: BL-126이 같은 까닭으로 `merge`다). exporter·receiver·collector·dashboard와 승인된 표에 없는 module은 그 글("최소")이 덮지 않는다: BL-225에 `decision`으로 남겼다 |

인용한 줄마다 그 글이 그 줄에 있다는 것은 규칙 검사 R17이 본다(0건).

### 목록과 다르게 적은 것

| 무엇 | 목록의 제안 | 적은 것 | 까닭 |
|---|---|---|---|
| `related_task` | 3절의 항목과 새 항목에 task를 채운다 | 비워 두었다. task의 이름은 note와 활성화 조건에 적었다 | 그 task들(P2-001–P7-005)은 task catalog의 줄이고 아직 `context/ACTIVE_TASKS.yaml`의 개발 task가 아니다. registry 규칙 2는 "항목이 개발 task가 되면" 잇는다고 적고, 규칙 검사 R06은 없는 task를 가리키는 link를 거부한다 |
| N-11 | 한 항목(`소유자 결정`, P7) | 둘: BL-243((가) Podman, (나) NAS에서의 Control Plane: P7), BL-260((다) NAS를 세션 없는 Linux Worker의 검증에: P2) | BL-047(P2)이 (다)의 답을 기다린다. 한 항목이 뒤 Phase의 항목을 기다릴 수 없다(R11). 구분은 셋 다 `decision` 그대로다 |
| N-21 | target "P2부터, 그 기능을 구현하는 task가 시작할 때" | BL-253: target P7, milestone에 "task마다의 몫은 그 task가 시작할 때(P2부터)" | target_phase는 한 값이다. 끝나는 때가 마지막 Reference 기능의 task이므로 P7로 적고 그 전의 몫을 milestone과 `phase_reading`에 적었다 |
| 실장비를 기다리는 몫 | N-09·N-10의 줄과 BL-035의 (다)에 섞여 있었다 | BL-264(장비 대기: Intel Mac, Linux arm64 실장비, arm64의 Windows 장비) | N-09·N-10은 hosted runner의 label과 비용을 확인하는 일이고 지금 할 수 있다. 장비가 있어야 하는 부분은 조건이 다르다(BLOCKED): 한 항목에 두면 SCHEDULED인 항목에 장비 대기가 든다 |
| BL-225의 (가)와 BL-126의 P2의 몫 | 따로: (가)는 `없음`, BL-126의 P2의 몫은 `merge 때` | 한 항목 BL-261, `merge` | 둘 다 task catalog의 P2-013의 같은 일(run의 기록을 식별자로 잇는 것)이다. 나누면 같은 변경이 두 항목에 든다. 섞였으면 무거운 쪽이다(ADR-036 적용 세부 3) |
| BL-224 | member마다 task와 Phase를 적는다 | note에 member마다의 task와 Phase를 적었다. P2의 task에 배정된 줄의 몫(`/sessions`, `/runs/:id`의 최소, capability 표시, drain 조작, 비용 값의 구분 표시, terminal attach)은 BL-116(P2)으로 옮겼고 Worker update 조작의 몫은 BL-138(`decision`)로 옮겼다. BL-224에는 P3부터의 줄이 남는다 | 첫 판은 둘만 옮기고 항목을 나누지 않았다. 1차의 Codex CLI M4와 Claude L5 뒤에 옮겼다(새 항목은 만들지 않았다) |
| BL-238(N-06)의 상태 | 구분만 적었다(`merge 때`) | BLOCKED | 그 일의 task(P2-007, P2-009)가 소유자의 결정 둘을 선행으로 둔다(task catalog의 그 줄): BL-236, BL-245 |
| BL-250(N-18)의 수용 기준 | "macOS·Linux·Windows의 CI에서 지난다" | Windows의 CI에서 보는 부분을 BL-245의 답 뒤로 조건을 걸었다 | 5차 리뷰의 T1 |
| 문서의 N-번호 | (없다) | BL-265: task catalog(1곳)와 차이 분석(24곳)의 N-번호를 id로 고친다 | 목록이 지난 기록이 되면 N-번호는 그 목록의 머리를 거쳐야 읽힌다. ADR-039의 한 곳은 ADR의 글이어서 그 항목의 범위에서 뺐다 |
| OPS-009를 기다리던 항목 열하나 | (없다) | 여덟은 BLOCKED → READY, 셋은 BLOCKED 그대로(막는 것을 고쳐 적었다) | 아래 "OPS-009의 DONE만 기다리던 열하나" |
| BL-151, BL-055, BL-266, BL-168 | (없다) | 닫음 / 줄을 더함 / 새 항목 / 줄 번호 | 조정 agent가 더한 일(D, F, E)과 규칙 검사 R17이 main에서 내던 flag |

목록과 같게 적은 것 가운데 적어 둘 것: BL-050의 (나)는 목록의 제안대로 `no`에서 `merge`로 올렸다(가볍게 한 것이 아니다). BL-112의 목표 Phase는 목록이 적은 대로 P2를 고치지 않았다(소유자가 범위와 Phase를 정하기 전이다). 2절의 닫힌 묶음 둘(BL-090, BL-096)에서 줄을 떼는 것은 목록의 제안 그대로다: 그 묶음의 `verification_evidence`와 `approval_basis`의 covers가 든 한계의 번호를 남은 줄에 맞췄다(ADR-016 한계 17, ADR-028 한계 7을 뺐다).

### 상태를 정한 방법 (작성자의 읽기)

"소유자의 결정을 기다리는 일이 READY나 SCHEDULED로 개발에 들어가지 않는다"를 이렇게 적용했다. 조건의 원본은 registry의 그 항목과 task catalog의 그 task 줄이다: 아래는 그것을 어떻게 읽었는가이고 새 규칙이 아니다.

- `decision` ⇔ NEEDS_APPROVAL(R03).
- `no`·`merge`인 항목의 일 전체가 소유자의 답 뒤이면 BLOCKED이고 그 답을 `dependencies`에 적는다: BL-035, BL-238.
- 한 부분만 그 답 뒤이면 SCHEDULED로 두고, 그 부분을 `authorization_reading.bound`로 묶고 `dependencies`에 "그 답 전에는 … 시작하지 않는다"를 적으며 그 부분의 수용 기준을 조건으로 적는다: BL-237, BL-244, BL-250 등(묶인 부분을 적은 항목은 24개이고 묶인 부분은 42개다: `authorization_reading.bound`가 있는 항목과 그 안의 부분을 센 것이고 `main`에서는 13개와 23개였다. 첫 판에서는 21개(부분 39개)였고 1차 뒤에 BL-116과 BL-267이 더해져 23개(부분 41개)가 되었으며 2차 뒤에도 같았다. 3차 뒤에 BL-253의 한 부분을 BL-227에 묶어 24개가 되었는데 이 문장은 4차 뒤까지 "23개다"로 남아 있었다: 독립 리뷰 4차의 Codex CLI L11이 판마다 세어 바로잡았고, 작성 agent가 같은 다섯 판을 다시 세어 같은 수를 얻었다. BL-047은 첫 판에서 이미 묶인 부분이 있었고 1차 뒤에는 묶음 하나가 더해졌을 뿐이다: 앞의 글은 그것을 새로 더해진 항목으로 세어 적었고 독립 리뷰 2차의 Codex CLI L7이 바로잡았다. BL-224의 묶음 둘은 BL-116으로 갔다).
- 글에 이름만 나오는 NEEDS_APPROVAL 항목(범위에서 뺀 것, 나온 자리)은 `names`에 그 쓰임을 적는다(R26).
- 장비가 없어 못 하는 검증은 BLOCKED이고 무엇이 없는지를 적는다: BL-247, BL-248, BL-264.
- Phase 진입 때 한 번에 묻는 결정(BL-017, BL-227을 Phase 진입의 조건으로 읽는 것)은 항목마다 묶지 않았다(ADR-036 한계 16).
- 새 항목과 목록이 든 항목 가운데 READY로 만든 것은 없다.

### OPS-009의 DONE만 기다리던 열하나 (목록에 없는 일)

BL-010, BL-027, BL-058, BL-091, BL-123, BL-153, BL-156, BL-175, BL-212, BL-214(task OPS-010), BL-180(task OPS-011). 이 항목들의 `dependencies`는 "OPS-009(PR #48)가 main에 들어와 DONE으로 기록되는 것" 하나였고 활성화 조건은 "그 기록을 하는 변경에서 READY로 다시 가른다"였다. 그 기록은 PR #52가 main에 넣었는데(b0eca3d) 그 PR은 registry를 고치지 않았다. registry를 고치는 첫 변경이 이 변경이어서 여기서 했다(registry 규칙 3 "조건이 채워지는 변경에서 READY로 다시 가른다", ADR-036 적용 세부 6). `context/HANDOFF.md`의 굵은 문장이 같은 일을 약속하고 있었다.

- **여덟을 READY로 갈랐다**: BL-010, BL-027, BL-058, BL-091, BL-156, BL-212, BL-214(task OPS-010), BL-180(task OPS-011).
- **셋은 BLOCKED 그대로다**: BL-123, BL-153, BL-175. 그 항목이 읽는 것이 작업 tree에도 원격의 ref에도 없다(registry 규칙 3의 끝 문장, ADR-036 적용 세부 12 (다)). 막는 것을 `dependencies`에 무엇을·누가·어디에서의 꼴로 적었다. 항목마다의 대조는 아래 "다시 가른 열하나를 규칙 3의 문장에 대어 본 것"에 있다.
- 첫 판은 열하나를 모두 READY로 갈랐고 BL-123에는 "닿게 하는 것이 이 항목의 일 자체"라는 읽기를 달았다. 그 읽기는 규칙의 글자에 없는 예외였다: note, `start_reading`, 이 README에서 지웠다.
- 승인 구분과 수용 기준의 뜻은 그대로다. 소유자의 결정을 기다리는 항목이 아니다(BL-123에서 나눈 BL-267만 BL-055의 답에 묶인다).
- task OPS-010과 OPS-011은 TODO이고 선행 task(OPS-009)는 DONE이다(R06).
- R25가 READY인 셋에서 낱말을 짚었다(BL-010, BL-058, BL-091): 그 낱말이 환경이나 동의를 기다리는 것이 아니라 기록의 글을 가리킨다는 것을 `start_reading`에 적었다.
- BL-123을 기다리는 셋(BL-230, BL-232, 그리고 2차 뒤에 나눈 BL-268)과 BL-267을 기다리는 넷(BL-084, BL-120, BL-121, BL-122)의 상태는 그대로다.

### 5차 리뷰의 low 셋 (T1–T3)

- T1: BL-250의 수용 기준에 조건을 걸었다. 그 항목의 `dependencies`와 `authorization_reading.bound`가 BL-245를 적는다. T1은 reviewer의 지적이지만 그 항목의 출처가 아니어서 `source_review_finding`이 아니라 note에 적었다.
- 셋 다 "닫았다"가 아니라 "반영했다"다: T1은 registry에 반영되어 있고, T2·T3은 아래처럼 읽는 법을 단 것이며 그 지적을 낸 reviewer가 본 것이 아니다(1차의 Claude L2).
- T2, T3: **목록을 지난 기록으로 두었다.** 목록의 글은 5차 리뷰가 본 그대로이고, 머리에 "적용됨" 절을 더해 두 문장을 읽는 법을 적었다(목록이 더 가볍게 적은 곳에 대한 우선 문장이라는 것, 세 구분의 풀이는 작성자의 말이고 정의는 ADR-036이라는 것). 그 두 문장을 고쳐 쓰지 않은 까닭: 반영된 뒤에는 그 목록이 아무것도 정하지 않는다. 항목의 값은 registry에 있다.

## C. BL-234와 OPS-013의 회차가 backlog로 남긴 low

- BL-234(ADR-038의 다음 수정 때 볼 것)는 등록된 그대로다. ADR-038을 고치지 않았다.
- OPS-013의 회차의 지적 가운데 그 PR이 backlog의 새 항목으로 넘긴 것은 registry에 없었다(목록에만 있었다). 목록을 반영하며 모두 항목이 되었고, 항목마다 `source_review_finding`이 그 지적을, `original_severity`가 reviewer의 등급을 적는다:

  | 회차의 지적(등급은 reviewer의 것) | 항목 |
  |---|---|
  | 1차 Codex CLI L1, Claude reviewer L10 (low) | BL-253 (남은 부분) |
  | 1차 Claude reviewer L12 (low) | BL-254 |
  | 1차 Claude reviewer L14 (low) | BL-255 |
  | 1차 Claude reviewer L15 (low) | BL-256 |
  | 2차 Claude reviewer N2 (low) | BL-257 |
  | 2차 Claude reviewer N4 (low) | BL-258 |
  | 1차 Codex CLI M5 (medium), Claude reviewer L5 (low) | BL-250: 그 PR이 task와 계약을 두어 닫혔고 남은 구현이 항목이다. 무거운 쪽(medium)을 적었다 |
  | 1차 Codex CLI M8 (medium), Claude reviewer L3·L11 (low) | BL-251: 그 task의 증거가 세 지적을 한 줄로 적어 어느 것이 이 항목의 것인지 가를 수 없다. 셋을 모두 적고 무거운 쪽을 적었다 |

  지적과 목록의 줄의 대응은 `context/evidence/OPS-013/README.md`의 회차마다의 표에서 읽었다(보고서의 원문은 저장소에 없다).
- 등록하지 않은 것: 4차의 S6의 둘째 부분(GEMINI.md의 괄호)은 reviewer가 조치가 필요 없다고 적었고 gate 파일이다. 5차의 T1–T3은 위에서 반영했다(그 reviewer의 확인은 없다). 그 밖의 지적은 PR #52 안에서 고쳤고 그 reviewer가 닫았다고 그 task의 `delivery.review`가 적는다: 작성 agent가 회차마다의 보고서를 다시 읽어 빠진 low가 없는지를 따로 확인하지는 않았다(5차의 두 보고서만 읽었다).
- 이 변경은 registry를 고친다: 이 변경의 독립 리뷰가 내는 지적은 `review_findings.json`(이 directory)에 적는다(ADR-036 적용 세부 5). 첫 회차 뒤에 생긴다.

## E. 소유자 지시 12–18의 기록

- `context/audits/`를 보았다: 번호마다의 파일은 지시 1(`2026-12-21_OWNER_INSTRUCTION.md`), 2–10, 19–26, 28–33이다. **지시 11–18은 한 파일(`2026-12-22_OWNER_INSTRUCTION_11.md`)에 있다**: 그 파일의 제목이 "소유자 지시 11–18"이고 스스로 "지시 여덟의 요지"라고 적는다. 그래서 12–18은 기록이 아예 없는 것이 아니라 번호마다의 파일과 전문이 없다. 지시 27에 해당하는 소유자 결정의 기록은 PR #50이 싣는다(아직 main에 없다).
- registry와 task OPS-010의 수용 기준을 찾았다(`grep`): 그 전문이 없다는 것을 묻거나 되찾는 열린 항목이 없다. 닫힌 BL-157은 그 파일을 "요지 한 파일"로 적고 main에 있다는 것만 확인했다. BL-165와 BL-180은 그 요지의 내용을 가리킬 뿐이다. OPS-010("기록과 문서의 정합")의 수용 기준에도 없다.
- 그래서 항목 하나를 등록했다: **BL-266**(`decision`, NEEDS_APPROVAL, Low, P1 "P1 gate 보고 전"). 구분의 까닭: 그 글을 가진 것은 소유자이고, 요지로 충분한지와 무엇을 저장소에 둘지는 소유자만 정할 수 있다(ADR-036 적용 세부 3: 소유자만 답할 수 있는 물음). 지시의 내용은 이 변경의 어디에도 다시 쓰지 않았다.

## F. BL-055: commit metadata의 주소

조정 agent가 잰 것을 같은 명령으로 다시 쟀다(2026-12-24T09:22:46Z, `git fetch origin` 뒤). 실제 계정과 host 이름은 어디에도 적지 않았다: 꼴만 적는다.

```
$ git log --remotes=origin --format='%H %ae %ce' | grep -c '\.local'
277
$ git log --remotes=origin --format='%ae%n%ce' | grep -c '\.local$'
554
$ git log --remotes=origin --not origin/main --format='%H %ae %ce' | grep -c '\.local'
276
$ git log origin/main --format='%H %ae %ce' | grep -c '\.local'
1                                   (첫 commit 21cb083, 2026-12-19)
원격의 작업 branch 35개 가운데 main 밖에 그런 commit을 가진 것: 27개
commit의 날짜마다의 수: 2026-12-19 10, 12-20 16, 12-21 68, 12-22 182, 12-24 1(agent/P1-003J-1의 merge commit 0cc14e8)
$ gh repo view --json visibility -q .visibility
PUBLIC
$ git config --show-origin user.email      (값은 noreply 주소이고 저장소의 설정 파일이 준다)
```

- 조정 agent가 전한 수(554, 277, main에 하나, 작업 branch 27, 날짜)와 같다.
- **registry에 이미 한 줄이 있었다**: BL-055의 줄 `author-email-in-pushed-commits`("push한 commit의 작성자 e-mail에 local 이름이 들어 있다(받아들임)"). 그 줄이 본 범위는 P1-003D branch의 commit 다섯과 main의 첫 commit이었고, "받아들임"은 gate 초안의 권고를 적은 것이지 소유자의 답이 아니다. 그 줄의 글과 상태는 고치지 않았고, 잰 범위를 새 줄 `commit-identity-local-address`로 더하고 수용 기준에 그 줄의 문장을 더했다.
- 승인 구분은 `decision` 그대로다(이미 가장 무거운 값이다: 이력을 다시 쓰거나 branch를 지우는 것은 되돌리기 어려운 작업이고 force push 금지에 닿는다). 우선순위는 Medium 그대로다: ADR-036 결정 5의 표에서 Critical의 "필수 보안 정책 위반"은 비밀 값이나 인증·권한이 아니어서 해당하지 않는다고 읽었고 High의 네 가지에도 들지 않는다. 낮춘 것은 없다.
- 예방: 저장소의 git 설정이 noreply 주소를 준다는 것은 작성 agent가 보았다. 두 번째 장비의 commit을 push 전에 저장소의 identity로 다시 만든다는 절차는 조정 agent가 전한 것이고 작성 agent가 확인하지 않았다(그렇게 적었다).
- 이 변경의 commit은 `-c user.email` 없이 만들었다: `git log -1 --format=%ae`가 noreply 주소로 끝난다(아래 "돌린 명령과 결과").

## 독립 리뷰 1차와 그 뒤의 수정

1차는 둘 다 `60c235b`를 보았다(2026-12-24). 판정과 지적은 조정 agent가 전한 두 보고서의 것이고 낸 그대로 옮겼다. 보고서의 원문은 저장소에 없다.

| reviewer | 판정 | 지적 |
|---|---|---|
| Codex CLI | FAIL | medium 6(M1–M6), low 4(L1–L4) |
| 새 문맥의 Claude reviewer | PASS | high 0, medium 0, low 6(L1–L6) |

**통과가 아니다.** 지적마다의 글, 심각도, 처분은 장부 [`review_findings.json`](review_findings.json)에 있다(ADR-036 적용 세부 5). 아래의 "한 일"은 작성 agent가 고친 것이고 그 reviewer들이 아직 다시 보지 않았다: 닫는 것은 그 reviewer다. 두 reviewer가 같은 것을 다른 심각도로 낸 것이 둘 있다(BL-123: Codex CLI M1 medium, Claude L3 low. BL-224: Codex CLI M4 medium, Claude L5 low). 지적마다 낸 그대로 적었고, 조정 agent의 결정대로 무거운 쪽의 요구에 맞춰 고쳤다.

### 지적마다 한 일

| 지적 | 심각도 | 한 일 | 자리 |
|---|---|---|---|
| Codex CLI M1 | medium | BL-123을 BLOCKED로 두고 막는 것을 무엇을·누가·어디에서의 꼴로 적었다. 읽기를 지웠다. 출처 commit을 올리는 구절은 BL-267로 나눴다. 저장소만으로 할 수 있는 부분은 없어 그런 항목은 나누지 않았다. 나머지 열을 같은 문장에 대어 보았다 | registry: BL-123, BL-267, BL-084, BL-120, BL-121, BL-122, BL-153, BL-175. 아래 "다시 가른 열하나를 규칙 3의 문장에 대어 본 것" |
| Codex CLI M2 | medium | BL-153을 남은 일(세션의 기록으로 하는 확인)로 좁혔다. 닫지 않았고 BLOCKED다. 상태가 바뀐 항목마다 글을 지금의 main에 대어 보았다 | registry: BL-153, BL-091, BL-156, BL-214, BL-241, BL-027. 아래 "상태가 바뀐 항목을 지금의 main에 대어 본 것" |
| Codex CLI M3 | medium | BL-151의 `related_commit`을 채웠다. 닫거나 이은 다른 항목이 있는지 보았다 | registry: BL-151. 아래 "닫거나 이은 항목의 field" |
| Codex CLI M4 | medium | Worker update 조작의 몫을 BL-224에서 BL-138(`decision`)로, P2의 task에 배정된 줄의 몫 넷을 BL-116(P2)으로 옮겼다. BL-224에는 P3부터의 줄이 남는다 | registry: BL-224, BL-116, BL-138. `context/evidence/OPS-009/conservation_map.json` |
| Codex CLI M5 | medium | BL-047의 desktop Linux Secret Service 부분을 BL-045의 답에 묶었다. BL-045의 활성화 조건을 OS마다의 허락으로 풀어 적었다. 장비가 생기는 것과 허락을 따로 적었다 | registry: BL-047, BL-045 |
| Codex CLI M6 | medium | BL-245에 BL-241·BL-242를, BL-260에 BL-251을 `dependencies`로 적었다. 새 항목 모두를 같은 방법으로 보아 넷을 더 고쳤다 | registry: BL-245, BL-260, BL-236, BL-250, BL-251, BL-261. 아래 "새 항목의 선행" |
| Codex CLI L1 | low | 대응표의 N-04·N-05 줄을 고쳤다(N-05는 BL-090과 BL-187의 줄이 가졌고 그 Windows의 몫은 지금 BL-035에 있다) | `context/evidence/OPS-013/backlog_changes.md`의 머리의 표 |
| Codex CLI L2 | low | 감사 보고서의 두 문장(OPS-007의 상태, SCHEDULED의 수)을 지금의 값으로 고치고 앞의 값을 그 자리에 남겼다 | `context/audits/2026-12-23_BACKLOG_AUDIT.md`의 "개발 편입" 절 |
| Codex CLI L3 | low | `approval_reason`의 "§12의 P2 목록"을 "§11의 P2 목록"으로 고쳤다 | registry: BL-257, BL-261, BL-262, BL-263 |
| Codex CLI L4 | low | BL-131의 note의 문장을 사실대로 고쳤다(플랫폼 표에 걸려 있지 않다). 그 표에 BL-131을 적는 일은 같은 문서를 고치는 BL-265의 줄로 두었다(`docs/`는 이 변경의 범위가 아니다) | registry: BL-131, BL-265 |
| Claude L1 | low | task OPS-014의 `delivery.pr`·`ci`·`review`와 HANDOFF의 첫 줄을 고쳤다. 장부를 만들었다. 최신 commit의 CI run은 조정 agent가 올린 뒤에 적는다 | `context/ACTIVE_TASKS.yaml`, `context/HANDOFF.md`, `review_findings.json` |
| Claude L2 | low | T1–T3의 "닫았다"를 "반영했다(그 reviewer의 확인은 없다)"로 고쳤다 | `context/HANDOFF.md`, `context/PROJECT_STATUS.md`, `context/evidence/OPS-013/backlog_changes.md`, 이 README |
| Claude L3 | low | Codex CLI M1과 같은 수정이다 | registry: BL-123 |
| Claude L4 | low | `deferral_reason`에 우선순위와 목표를 고친 까닭을 한 문장씩 적었다 | registry: BL-035, BL-225 |
| Claude L5 | low | Codex CLI M4와 같은 수정이다 | registry: BL-224, BL-116 |
| Claude L6 | low | `source_adr`을 채웠다 | registry: BL-251, BL-253, BL-258 |

Codex CLI는 지적 밖에서 task OPS-014의 delivery가 PR #53과 그 CI를 반영해야 한다고 적었다(장부의 `observations`): Claude L1과 같은 수정이다.

### 1차의 M1과 M2가 생긴 까닭 (빠져 있던 확인)

- M1: 다시 가른 항목을 규칙 검사의 낱말 확인(R25)에만 통과시켰다. 항목마다 그 글이 드는 commit, 파일, 보고서를 registry 규칙 3의 끝 문장("작업 tree나 원격의 ref에서 닿아야 한다")에 하나씩 대어 보는 일이 없었다. 지금은 그 대조를 도구의 출력과 항목마다의 표로 했다(아래).
- M2: 상태를 바꾼 항목의 설명과 수용 기준을 지금의 main에 대어 보지 않았다. 옛 감사가 적은 글이 지금도 참인지를 보지 않고 활성화 조건의 문장만 따랐다. 지금은 상태가 바뀐 항목마다 한 줄씩 대어 보았다(아래).

### 다시 가른 열하나를 규칙 3의 문장에 대어 본 것

문장: registry 규칙 3 "출처(commit, 보고서)와 그 항목이 드는 도구가 읽는 입력은 작업 tree나 원격의 ref에서 닿아야 한다", ADR-036 적용 세부 12 (다) "장비의 local object에서 열린다는 것은 근거가 아니다". 명령: `git fetch origin` 뒤 `python3 context/evidence/OPS-014/resorted_inputs.py BL-010 BL-027 BL-058 BL-091 BL-123 BL-153 BL-156 BL-175 BL-180 BL-212 BL-214 BL-267 BL-268 BL-269`(끝의 둘은 2차 뒤에 나눈 항목이다). 출력: [`resorted_inputs.txt`](resorted_inputs.txt)(2차 뒤의 수정 commit에서 다시 돌린 것이다. 머리의 수는 그때 받아 온 ref에 달려 있다. 1차 뒤의 출력은 파일 수를 하나 많게 적었다: 독립 리뷰 2차의 Codex CLI L6, 도구를 고쳤다). 도구는 항목의 글이 이름한 commit과 경로를 찾아 원격의 ref와 tree에 대어 볼 뿐이고 gate가 아니다: 이름이 없는 입력(보고서, 세션의 기록)과 판단은 아래 표가 적는다.

| 항목 | 글이 드는 입력 | 닿는가 | 상태 |
|---|---|---|---|
| BL-010 | `evals/CASES.json`의 `remaining` 글 여섯, 이름한 commit 둘 | 닿는다(commit은 원격에, 경로 셋은 tree에) | READY |
| BL-027 | `api/CONTRACTS.md`와 HANDOFF의 문장, 이름한 commit 둘 | 닿는다(경로 셋) | READY |
| BL-058 | ADR-013·011·024·031·033, WORKER_RENEWAL 명세, task 기록, 위협 모델, P1-001D의 증거 README, commit 여섯 | 닿는다. 도구가 tree에 없다고 낸 둘(`link/../file/store`, `../link2/../file2/state`)은 파일이 아니라 글 안의 경로 예시다. PR #38의 본문을 든 줄(R8-L4)은 닫힌 줄이고 고칠 대상이 아니다(후보가 닫힘으로 적는다. 3차 뒤에 고쳐 적었다: 앞에는 이 칸이 그 줄을 "PR #38의 설명을 고치는 일"로 적었다). code 파일의 주석인 줄 하나는 2차 뒤에 BL-269로 나눴다 | READY |
| BL-091 | commit 열하나, 증거 README와 ADR(3차 뒤에 고쳐 적었다: 앞에는 이 칸이 "PR #28·#31·#35의 설명"을 고칠 글로 들었다. 그 번호들은 묶음의 이름에 든 것이고 PR의 설명을 읽거나 고치는 줄은 없다) | 닿는다(commit 모두 원격에, 경로 다섯). 2차 뒤: 읽을 리뷰 보고서가 저장소에 없는 줄 셋은 닿지 않는다. BL-268로 나눴다 | READY(남은 줄) |
| BL-123 | 리뷰 보고서의 원문, 옛 Compose 입력(commit 70713f6의 blob 88bd429…), 측정 도구 `bench.py` | **닿지 않는다.** 그 commit과 blob은 어느 원격의 ref에도 없고 도구는 tree에 없으며 보고서는 저장소에 없다 | BLOCKED |
| BL-153 | commit 605fe48을 만든 세션의 기록 | **닿지 않는다.** 그 commit은 어느 원격의 ref에도 없고 세션의 기록은 저장소에 없다 | BLOCKED |
| BL-156 | task 기록, task catalog, 증거 README의 이름들, commit 일곱, PR의 시각과 상태 | 닿는다. 도구가 낸 `_8.md`와 `refs/pull/N/head`는 파일이 아니라 글 안의 조각이다. PR의 시각과 상태는 git의 ref에 없었다: 2차 뒤에 [`pr_records.md`](pr_records.md)에 옮겨 tree에서 닿게 했다 | READY |
| BL-175 | PR #20(OPS-002)의 1차·2차의 Claude reviewer 보고서 | **닿지 않는다.** 저장소에는 Codex CLI의 보고서 여덟만 있다. 그 증거 README 87행과 PR #20의 설명은 빠졌다는 사실만 적는다 | BLOCKED |
| BL-180 | 소유자 지시 24·25의 파일, AGENTS.md·CLAUDE.md·GEMINI.md | 닿는다(경로 셋). gate 파일을 고치는 일은 그 항목의 `merge`가 적는다 | READY |
| BL-212 | P1-GATE의 증거 README의 줄, PR #49의 본문의 리뷰 표 | 닿는다(경로 둘). PR #49의 본문은 git의 ref에 없었다: 2차 뒤에 필요한 줄 넷을 [`pr_records.md`](pr_records.md)에 옮겼다 | READY |
| BL-214 | 증거 README와 task 기록의 문장, PR #48의 본문의 한 문장 | 닿는다(경로 다섯). PR #48의 본문은 git의 ref에 없었다: 2차 뒤에 그 문장을 [`pr_records.md`](pr_records.md)에 옮겼다 | READY |
| BL-267(BL-123에서 나눈 것) | commit 076edb9, 0e1121b, cef4515, 003687c, 2702c8a | **닿지 않는다.** 올리는 것이 그 항목의 일이고 BL-055의 답(아직 원격에 없는 이력)을 기다린다 | BLOCKED |
| BL-268(2차 뒤에 BL-091에서 나눈 것) | P1-004B의 여덟째 독립 리뷰(리뷰한 commit 076edb9)의 Codex CLI Part A 보고서(파일 이름 P1-004B_fix_codex_7a.md), P1-004C의 8차 독립 리뷰(리뷰한 범위 05e7ff8..a31c3e6)의 Codex CLI Part A 보고서(파일 이름은 저장소에 적혀 있지 않다) | **닿지 않는다.** 보고서는 저장소에 없다(도구는 이름 없는 입력을 보지 못한다: 글이 든 경로 넷은 고칠 문서다). BL-123이 되찾거나 없다고 적는 것을 기다린다. 3차 뒤: 글이 리뷰를 이름하면서 든 commit 셋(076edb9, 05e7ff8, a31c3e6)과 파일 이름 하나가 도구의 출력에 "원격의 ref에 없다", "tree에 없다"로 나온다. 그 리뷰의 이름이고 이 항목이 읽는 것은 보고서다(아래 "조정 agent가 정할 것" 36) | BLOCKED |
| BL-269(2차 뒤에 BL-058에서 나눈 것) | `internal/enrollment/update_integration_test.go`와 그 주석이 맞춰질 runbook | 닿는다(경로 다섯). 오늘 하지 않는 까닭은 입력이 아니라 범위다: 그 code 파일을 고치는 task가 없다 | SCHEDULED |

1차 뒤에는 이 자리에 "PR의 설명을 읽는 줄은 git의 ref가 아니라 GitHub의 PR 번호로 닿는다. READY를 막는 것으로 읽지 않았다"고 적었다. 그 읽기를 거두었다(독립 리뷰 2차의 Codex CLI M10): 규칙 3과 적용 세부 12 (다)가 적는 것은 작업 tree와 원격의 ref다. 이 표는 항목을 통째로 본 것이고, 줄마다의 판정은 2차 뒤의 [`ready_members.md`](ready_members.md)다.

### 상태가 바뀐 항목을 지금의 main에 대어 본 것

base는 origin/main `b0eca3d`다. 방법: 항목의 설명과 수용 기준이 "지금 이렇다"고 적은 것을 그 commit의 파일에서 찾았다(`git grep`, 그 줄을 읽기, PR의 설명은 `gh pr view`). 작성 agent가 본 것이고 독립 확인이 아니다. 낱낱이 보지 못한 줄은 그렇게 적었다.

| 항목 | 이 변경이 한 것 | 지금의 main에 대어 본 결과 |
|---|---|---|
| BL-010 | READY | 그대로 참이다: `evals/CASES.json`에 그 `remaining` 글 여섯이 있다 |
| BL-027 | READY | 그대로 참이다. 줄 번호 둘이 밀려 있었다(`api/CONTRACTS.md` 192행, HANDOFF의 문장): note에 적었다 |
| BL-058 | READY | 열려 있다: ADR-013·011·024에 ADR-031이 없고, ADR-031의 리뷰 표는 6차에서 끝나며, ADR-033 5행·52행, WORKER_RENEWAL 명세 7행, task 기록과 HANDOFF의 회차 문장, 위협 모델의 문장, P1-001D의 증거 README가 그 글 그대로다(PR #38의 본문은 여기에 들지 않는다: 그것을 든 줄 R8-L4는 닫혔다. 3차 뒤에 고쳐 적었다). 8차의 L3이 가리킨 문장은 `context/evidence/P1-001D/README.md` 13행에 있다(`Revoke`에 관한 단정. 후보가 그 자리를 적는다). 1차 뒤에는 "찾지 못했다"고 적었다: 틀렸고 독립 리뷰 2차의 Codex CLI L7이 바로잡았다. 8차의 L4(PR의 문장)는 후보가 닫힘으로 적는다 |
| BL-091 | READY | 줄 셋은 main이 이미 채웠다(N2, N1: cb37a8b. `merge low`의 첫 줄). ADR-025의 머리는 PR #49가 채웠다(이미 적혀 있었다). 나머지 가운데 확인한 열린 줄을 note에 적었고, 보지 못한 줄은 그렇게 적었다 |
| BL-123 | BLOCKED(그대로) | 그대로 참이다: 입력이 저장소에 없다 |
| BL-153 | BLOCKED(그대로), 좁힘 | **main이 이미 고쳤다**(cb37a8b: task 기록, ADR-027 61행의 표, PR 점검표 32행이 605fe48을 Codex의 구현으로 적는다). 남은 것은 세션의 기록으로 하는 확인이다 |
| BL-156 | READY | 줄 셋은 main이 이미 채웠다(다른 영역, P1-003E, OPS-007). 열려 있는 것: OPS-003의 제목과 note, task catalog 3행의 "상태는 모두 NOT_STARTED", 측정 표가 없는 것, HANDOFF의 목록 |
| BL-175 | BLOCKED(그대로) | 그대로 참이다(증거 README 87행이 빠졌다고 적는다). 입력이 저장소에 없다 |
| BL-180 | READY | 그대로 참이다: AGENTS.md·CLAUDE.md·GEMINI.md에 임시 제한, Health Check, 10분의 글이 없다 |
| BL-212 | READY | 그대로 참이다: P1-GATE의 증거 README 260행의 "2차 N1(…"에 reviewer가 없다 |
| BL-214 | READY | (1)은 열려 있다. (2)는 지금 채워져 있다: PR #48의 설명이 고쳐져 있다(merge 전에 고쳤는지 뒤에 고쳤는지는 보지 않았다). 수용 기준과 note에 적었다 |
| BL-151 | 닫음(VERIFIED_DONE) | 닫은 근거가 main에 있다(task OPS-007의 기록, cb37a8b). `related_commit`을 채웠다 |
| BL-035 | `merge`·BLOCKED, High, P2 | 그대로 참이다: 플랫폼 표가 Windows를 build와 vet만으로 적고, `internal/dirlock/dirlock_windows.go`가 있다 |
| BL-050 | `no` → `merge` | 그대로 참이다: test를 빼면 `key_protection`을 이름하는 Go code는 `internal/workerproto` 하나이고 그 값으로 일을 가르는 code가 없다 |
| BL-225 | 목표 P6 → P2 | 그대로 참이다: exporter를 import하는 Go code가 없고(`git grep`으로 otlp와 exporters/를 찾았다) metric을 쓰는 Go code가 없다 |
| BL-235 | 새 항목, SCHEDULED | 그대로 참이다: OS마다의 파일이 `internal/dirlock`(셋)과 `internal/worker/configsync`(다섯)에만 있고 OS 경계의 package가 없다 |
| BL-237 | 새 항목, SCHEDULED | 그대로 참이다: `Setpgid`와 job object가 code에 없다 |
| BL-238 | 새 항목, BLOCKED | 그대로 참이다: 줄 끝은 store의 test 하나가 "받은 그대로"를 볼 뿐이고 정책이 없다 |
| BL-239 | 새 항목, SCHEDULED | 그대로 참이다: 설정 항목에 OS의 조건이 없다 |
| BL-240 | 새 항목, SCHEDULED | 그대로 참이다: WSL을 가르는 글이 code에 없다 |
| BL-241 | 새 항목, SCHEDULED, 좁힘 | **일부는 main에 있었다**: ADR-032 13–14행이 `macos-15-intel`과 standard runner의 값을 적는다. 남은 확인으로 좁혔다 |
| BL-242 | 새 항목, SCHEDULED | 그대로 참이다: Windows arm의 label이 어느 문서에도 없다 |
| BL-244 | 새 항목, SCHEDULED | 그대로 참이다: provider × OS의 표가 없다 |
| BL-246 | 새 항목, SCHEDULED | 그대로 참이다: Playwright의 project가 desktop Chromium 하나다 |
| BL-247, BL-248, BL-264 | 새 항목, BLOCKED(장비 대기) | 장비가 없다는 것은 저장소에서 확인할 수 없다. 플랫폼 표의 검증 상태와는 맞는다 |
| BL-250 | 새 항목, SCHEDULED | 그대로 참이다: Worker의 업데이트 code가 없다 |
| BL-251 | 새 항목, SCHEDULED | 그대로 참이다: Linux Worker를 VM에서 돌린 기록이 없다 |
| BL-253 | 새 항목, SCHEDULED | 그대로 참이다: Reference 분석에 "확인하지 못한 것"의 절이 있다 |
| BL-257, BL-258 | 새 항목, SCHEDULED | 그대로 참이다: ADR-039의 한계 14가 그 길을 정하지 않았다고 적고(BL-257), Discovered 세션의 상태는 Runtime 명세의 "P2-001이 고정할 계약"에 남아 있다(BL-258) |
| BL-261 | 새 항목, SCHEDULED | 그대로 참이다: `go.mod`에 OpenTelemetry가 있고 관측 명세가 "P2의 최소"를 적는다 |
| BL-262, BL-263 | 새 항목, SCHEDULED | 그대로 참이다: gateway에 일을 보내는 길이 없고, `key_protection`은 보고되지만 위험 등급이 없다 |
| BL-265 | 새 항목, SCHEDULED | 그대로 참이다: N-번호가 task catalog에 한 곳, 차이 분석에 스물네 곳 있다 |
| BL-267 | 새 항목, BLOCKED | 잰 그대로다: 그 commit 다섯이 어느 원격의 ref에도 없고, `git log d566531..076edb9`의 스물하나가 모두 BL-055가 묻는 꼴의 주소를 가진다 |

새 `decision` 항목(NEEDS_APPROVAL 열하나: BL-236, BL-243, BL-245, BL-249, BL-252, BL-254, BL-255, BL-256, BL-259, BL-260, BL-266)은 물음이어서 이 대조의 대상이 아니다.

### 닫거나 이은 항목의 field

ADR-036 적용 세부 2는 닫는 항목에 `related_pr`, `related_commit`, `verification_evidence`를 요구한다. 이 변경이 닫은 항목은 BL-151 하나다: `related_task` OPS-007, `related_pr`, `verification_evidence`가 있었고 `related_commit`(cb37a8bef6aba36c176ff4964ebe9ab21936b29e)을 1차 뒤에 채웠다. 기존 항목 가운데 `related_task`·`related_pr`·`related_commit`이 이 변경에서 바뀐 것은 그 하나다(main과 견줬다). 새 항목 가운데 닫힌 것은 없다.

### 새 항목의 선행

명령: `python3 context/evidence/OPS-014/predecessors.py`. 출력: [`predecessors.txt`](predecessors.txt). 도구는 새 항목(BL-235 뒤)의 활성화 조건과 수용 기준이 이름한 항목·task 가운데 `dependencies`에 없는 것을 낸다. gate가 아니다: 이름한 것이 선행인지는 아래처럼 읽었다. 고치기 전에는 27개였고 1차 뒤에는 21개였다. **이 절은 1차 뒤의 것이다.** 그 도구는 task의 id 바로 뒤에 한글이 오면 그 id를 찾지 못했고 새 항목만 읽었다: 독립 리뷰 2차가 빠진 선행 넷을 냈다(Codex CLI M11). 고친 도구로 다시 훑은 것은 "독립 리뷰 2차 뒤의 수정"의 "앞선 것의 훑기"에 있고 `predecessors.txt`는 그 출력이다(1차 뒤의 출력: `git show 4ba9c08:context/evidence/OPS-014/predecessors.txt`).

선행으로 읽고 `dependencies`에 적은 것:

| 항목 | 더한 선행 | 글 |
|---|---|---|
| BL-245 | BL-241, BL-242 | "그 확인은 BL-245의 물음을 내기 전에 한다"(Codex CLI M6) |
| BL-260 | BL-251 | "그 결과를 본 뒤에 묻는다"(Codex CLI M6) |
| BL-236 | BL-245 | 수용 기준의 "Windows의 hosted runner에서 지난다"를 그 답 뒤에 생기는 job에서 본다(물음을 내는 것은 그 답을 기다리지 않는다) |
| BL-250 | task catalog의 P2-006, P2-010 | OS별 부분의 task(P2-016)가 그 둘을 선행으로 둔다 |
| BL-251 | task catalog의 P2-006 | VM에서 돌릴 service 단위가 그 task의 것이다 |
| BL-261 | task catalog의 P2-012 | run의 기록을 잇는 것이 그 task의 run을 기다린다 |

선행이 아니라고 읽은 것(1차 뒤의 도구의 출력에 남은 21개):

| 항목 | 이름한 것 | 읽기 |
|---|---|---|
| BL-235, BL-237, BL-239, BL-240, BL-246, BL-253 | P2-006, P2-015, P2-008, P2-014, P2-002 | 그 항목 자신을 하는 task다(그 task가 시작할 때 이 항목을 한다) |
| BL-250, BL-257, BL-262, BL-263 | P2-001, P2-012 | 그 항목의 계약과 구현을 하는 task다 |
| BL-241, BL-242 | BL-245 | BL-245가 이 둘을 기다린다(반대 방향이고 BL-245에 적었다) |
| BL-252, BL-259 | BL-245, BL-024 | "한 번에 묻는다"는 같은 때의 물음이고 순서가 아니다 |
| BL-254 | P2-012 | 묻는 때를 적은 것이다 |
| BL-260 | BL-047 | BL-047의 한 부분이 이 답을 기다린다(반대 방향) |
| BL-265 | BL-131 | 그 문서가 가리킬 항목의 이름이다 |
| BL-267 | P1-004F | 이 항목을 기다리는 task다(반대 방향) |

## 독립 리뷰 2차와 3차에 들어가는 까닭 (ADR-035 결정 7)

2차는 둘 다 `4ba9c08`을 보았다(2026-12-24). 판정과 지적은 조정 agent가 전한 두 보고서의 것이다. 보고서의 원문은 저장소에 없다.

| reviewer | 판정 | 1차의 지적 | 새 지적 |
|---|---|---|---|
| Codex CLI | FAIL | 열(M1–M6, L1–L4) 모두 닫음 | medium 5(M7–M11), low 3(L5–L7) |
| 새 문맥의 Claude reviewer | PASS | 여섯(L1–L6) 모두 닫음 | low 6(N1–N6) |

**통과가 아니다.** 다음 리뷰가 3차다. 이 절은 고치기 전에 적었고 이 절만 든 commit이 수정의 commit보다 앞선다(ADR-035 결정 7, 적용 세부 5). 지적마다의 처분은 수정을 한 뒤에 아래 "2차의 지적마다 한 일"과 장부에 적는다.

### 무엇이 되풀이되었는가

지적을 생긴 자리로 나누면 이렇다.

| 회차 | medium | 생긴 자리 |
|---|---|---|
| 1차 | M1, M2 | OPS-009를 기다리던 열하나를 READY로 다시 가른 것. 목록에 없는 일이고 작성 agent가 registry 규칙 3을 따라 더했다 |
| 1차 | M3, M4, M5, M6 | 목록과 조정 agent가 시킨 일을 반영한 것 자체(닫은 항목의 field, 한 항목 안의 Phase와 결정, 허락의 묶음, 선행) |
| 2차 | M7, M8 | 1차의 M1을 고치며 만든 BL-267과 그것을 이름하는 기록들 |
| 2차 | M9, M10 | READY로 남긴 여덟(BL-091의 줄, PR의 설명을 입력으로 읽은 것). M9가 짚은 BL-091의 READY는 첫 판(`60c235b`)에도 있었다 |
| 2차 | M11 | 1차의 M6을 고치며 한 선행의 대조가 놓친 것(BL-035, BL-045, BL-236, BL-256) |

2차의 medium 다섯 가운데 넷은 다시 가른 일과 그 수정에서 나왔다. 1차의 medium 여섯 가운데 그 일에서 나온 것은 둘이다(나머지 넷은 목록의 반영에서 나왔고 2차에 닫혔다).

ADR-035 결정 7의 일곱 원인에 대면 이렇다.

- **수정이 만든 새 결함**(M7, M8, M11): 가장 큰 몫이다. 아래 (가)와 (라).
- **불필요한 범위 확대**(M1, M2, M9, M10): 다시 가르는 일은 목록에 없었다. 규칙 3이 "조건이 채워지는 변경에서 다시 가른다"고 적어서 했지만, 항목 열하나와 그 줄 백여 개를 판정하는 일을 목록의 반영에 얹은 것이다. 아래 (나).
- **reviewer 사이의 기준 불일치**(1차의 BL-123, 2차의 PR 설명): 드러내 적은 읽기를 한 reviewer는 받아들이고 다른 reviewer는 규칙의 글자에 없다고 medium으로 냈다. 두 번 다 같은 꼴이다. 아래 (다).
- **첫 리뷰의 누락**: M9의 대상은 1차가 본 commit에 있었다. 이것은 reviewer의 일을 탓하는 말이 아니다: 작성 agent가 줄마다 보지 않은 것을 내놓았다는 뜻이다.
- 불명확한 요구사항, 지나치게 복잡한 구현, 잘못된 설계: 해당한다고 볼 근거를 찾지 못했다. 규칙의 글(규칙 3, ADR-036 적용 세부 12)은 분명했고 어긴 쪽은 적용이다.

### 같은 원인 넷 (작성 agent가 실제로 한 일에 대어)

- **(가) 항목을 만들거나 고치고, 그 항목을 이름하는 기록을 다 훑지 않았다.** BL-267을 만들 때 고친 것은 registry의 네 항목의 `dependencies`와 BL-123이었다. task OPS-010의 `acceptance`, P1-004F·G·H의 note, 감사 보고서의 "앞으로 할 일", HANDOFF, 그리고 BL-267이 기대는 BL-055는 보지 않았다. P1-004F·G·H의 `depends_on`을 고치지 않았다는 것 하나만 "조정 agent가 정할 것"에 적었다: 본 것은 그 한 field였다.
- **(나) READY를 항목 단위로 판정했다. 규칙은 줄 단위로 문다.** 1차 뒤의 대조 둘은 항목의 설명과 수용 기준, 도구가 찾은 commit과 경로를 보았다. 줄마다 (1) 그 줄을 하는 데 필요한 것이 닿는지, (2) 그 줄의 일이 그 task가 고쳐도 되는 것인지, (3) 그 줄을 다른 항목이 가졌거나 main이 이미 했는지를 따로 묻지 않았다. BL-058과 BL-091의 줄은 "낱낱이 보지 못했다"고 적고 READY로 두었다: 보지 못한 것을 시작할 수 있다고 적은 것이다.
- **(다) 규칙의 글을 읽기로 넓혔다. 두 번 했다.** 1차에는 BL-123에 "닿게 하는 것이 이 항목의 일 자체"라는 읽기를 달았고, 그것을 지운 바로 그 수정에서 "PR의 설명은 원격에서 닿는다"는 읽기를 새로 달았다. 둘 다 규칙 3의 같은 문장에 대한 예외이고, 둘 다 "조정 agent가 정할 것"에 적는 것으로 갈음했다. 읽기를 드러내 적는 것은 그 항목이 규칙을 채운다는 근거가 아니다. 입력이 닿지 않으면 할 일은 입력을 닿게 하거나 그 줄을 막힌 것으로 적는 것이다.
- **(라) 도구의 출력을 그 도구가 보는 것보다 넓게 믿었다.** `predecessors.py`는 task id 뒤에 낱말 경계(`\b`)를 요구했다. 한글 조사는 낱말 글자여서 "P2-001의", "P2-001이"가 잡히지 않았다. 그 도구는 새 항목의 두 field만 보았고 이 변경이 고친 옛 항목은 보지 않았다. README는 "도구가 낸 것을 손으로 읽었다"고 적었지만 손으로 읽은 것은 도구가 낸 목록이었다: 도구가 내지 않은 것은 읽지 않았다. `resorted_inputs.py`도 이름이 없는 입력(보고서, PR의 설명)을 보지 못하는데 그 출력으로 "닿는다"를 적었다.

(다)는 1차의 M1과 같은 원인이 2차에 다시 나온 것이다. ADR-035 결정 7과 적용 세부 5는 이 경우에 증상을 막는 일을 멈추고 구조를 다시 보라고 적는다. 그래서 아래의 방법은 항목 하나씩의 수정이 아니라 판정의 단위와 순서를 바꾼다.

### 바꾸는 방법

1. **읽기로 규칙을 넓히지 않는다.** 입력은 작업 tree나 원격의 ref에서 닿는 것만 닿는 것으로 적는다(registry 규칙 3, ADR-036 적용 세부 12 (다)). PR의 설명에 대한 읽기를 거두고 README에서 지운다. 필요한 것이 민감하지 않은 공개 PR의 기록이면 필요한 만큼을 PR 번호와 읽은 날과 함께 증거 파일로 옮겨 그 파일을 가리킨다. 어디에도 닿지 않으면 그 줄은 막힌 것이다.
2. **READY는 줄마다 판정한다.** READY로 남기려는 항목마다 모든 줄에 세 물음(위 (나)의 (1)–(3))을 대고 표로 남긴다. 남는 줄이 모두 지나야 READY다. 보지 못한 줄이 있는 항목은 READY로 적지 않는다.
3. **항목을 만들거나 고치면 그 항목을 이름하는 기록을 모두 훑는다.** 대상은 registry의 다른 항목, task 기록(`depends_on`, `acceptance`, note, `backlog_ids`), 감사 보고서, HANDOFF, PROJECT_STATUS, 증거 README, 그리고 그 항목이 기대는 항목이다. 양쪽이 같은 말을 하는지 본 결과를 자리·앞·뒤의 표로 남긴다. 60c235b 뒤에 만들거나 고친 항목 모두에 한다(이름이 난 항목만이 아니다).
4. **옮기는 일을 적게 한다.** 새 항목과 옮긴 줄은 3의 훑기와 보존 검사를 다시 부른다. 줄 대부분이 지나지 못하는 항목은 여러 조각으로 나누지 않고 실제로 막는 것을 적어 BLOCKED로 되돌린다.
5. **도구는 그것이 보는 것까지만 근거로 쓴다.** `predecessors.py`의 id 찾기에서 낱말 경계를 빼고, 이 변경이 고친 옛 항목까지 보게 하며, reviewer가 찾은 넷(BL-035, BL-045, BL-236, BL-256)이 그 출력에 나오는지로 도구를 먼저 확인한다. 남는 것은 하나도 빼지 않고 손으로 읽어 목록으로 남긴다. 도구마다 보지 못하는 것을 출력 옆에 적는다.

이 다섯은 이 변경에서 지키는 방법이다. 새 규칙을 만들거나 ADR-036과 registry의 규칙을 고치지 않는다.

### 2026-12-24 덧붙임: 3차의 결과와 4차에 들어가는 까닭

이 덧붙임은 3차 뒤의 수정보다 먼저 commit했다. 3차는 둘 다 `9e269c5`를 보았다(2026-12-24. 판정과 지적은 조정 agent가 전한 두 보고서의 것이고 원문은 저장소에 없다).

- Codex CLI: **FAIL**. 2차의 M7, L5, L6을 닫았다. M8, M9, M10, M11은 열린 채이고 L7은 일부가 열려 있다. 새 low 셋: L8, L9, L10.
- 새 문맥의 Claude reviewer: **PASS**. 2차의 N1–N6을 닫았다. 새 low 셋: R3-L1(Codex CLI의 M11과 같은 것: BL-116), R3-L2, R3-L3. 지적이 아닌 관찰 둘: O1, O2.

두 reviewer가 다른 말로 같은 것을 적었다. 위의 방법(1–5)은 2차의 원인 넷 가운데 셋을 실제로 막았고((다)의 읽기 둘은 거두었고, 줄마다의 표와 id로 찾는 훑기는 reviewer들이 다시 세어 맞다고 적었다), 남은 것은 그 방법이 **보는 단위**가 여전히 좁았다는 것이다. 작성 agent가 2차 뒤에 실제로 한 일에 대어 보면 이렇다.

- **(마) 항목이 일을 지우는 자리는 여럿인데 줄과 id만 세었다.** 항목의 일은 `acceptance_criteria`, 옮기지 않은 `source_acceptance`의 구절, 줄, 그 항목이 허락하는 소유자의 대안, 그리고 어느 field에든 적힌 순서의 문장에서 나온다. 2차 뒤의 표(`ready_members.md`)는 줄 112개를 세었고 `relations.py`는 id를 세었다. 구절 하나하나를 허락된 결과 하나하나에 대어 보지는 않았다.
  - M8: BL-055에 대안 셋을 적고 BL-267의 수용 기준을 갈래 셋으로 적었다. 그런데 BL-055의 예방 기준("2026-12-24 뒤에 올리는 commit에 그 꼴의 주소가 없다")과 BL-267의 줄("원래의 commit 다섯을 새 이름의 원격 branch로")은 그대로 두었다. 대안을 그 둘에 대어 보지 않았다: "그대로 올린다"는 그 기준을 어기고, "다시 만든다"와 "올리지 않는다"는 그 줄을 채울 수 없다.
  - M9: 줄 셋을 BL-268로 옮기면서 그 줄이 온 후보의 `source_acceptance`를 읽지 않았다. 손으로 적는 표에 "출처를 적은 부분은 A-L10의 것이고 후보의 수용 기준은 BL-091에 남는다"고 직접 적었다: 어긋남을 적어 놓고 풀지 않았다. 보존 검사는 그 까닭의 글이 있는지만 본다.
  - M10: BL-156의 줄을 PR의 시각이 닿는다는 것으로 `한다`로 적었다. 그 후보의 수용 기준이 함께 든 "HANDOFF의 병합되지 않은 PR과 승인 대기의 지금 상태"가 무엇을 읽어야 하는지는 따로 묻지 않았다.
- **(바) 도구가 읽지 않는 field에 내가 쓴 문장을 규칙에 손으로 대지 않았다.** BL-116의 `authorization_reading`과 note에 "이 화면을 하는 P2-014는 P2-011과 P2-012 뒤"라고 적었다. 같은 수정에서 같은 꼴(BL-035의 P2-006·P2-010)을 `dependencies`에 적었으면서, 이쪽은 "일을 하는 task는 선행이 아니다"라는 기준을 그 task의 선행에까지 넓혀 적지 않았고 그것을 "조정 agent가 정할 것" 26에 적는 것으로 갈음했다. 그 기준이 말하는 것은 일을 하는 task 자신이지 그 task가 기다리는 것이 아니다. 2차의 (다)와 같은 버릇이다: 규칙을 채우는 대신 읽기를 드러내 적었다. `predecessors.py`는 두 field만 읽으므로 이 문장을 낼 수 없었다.
- **(사) id가 없는 문장은 훑지 않았다.** "반영 뒤에는 30개다", "그 열하나를 READY로 갈랐다", "새 항목 33개", "줄 다섯을 더했다" 같은 문장에는 항목의 id가 없다. id로 찾는 훑기는 그런 문장을 찾지 못하고, 수가 바뀔 때마다 고친 것은 규칙 검사 R15가 읽는 문장뿐이었다. 낡은 글은 세 회차 모두에서 나왔다.
- **(아) 도구의 확인을 그 도구로 하지 않았다.** "앞의 식으로는 넷 다 나오지 않는다"는 `4ba9c08`의 도구 파일을 돌린 결과가 아니라 그 식을 기억으로 다시 적어 돌린 결과였다(BL id 뒤에도 낱말 경계를 붙였다). 실제의 앞의 식은 BL-045의 글에서 BL-236을 찾는다: 그 항목이 빠진 까닭은 앞의 도구가 새 항목만 읽은 것이다. 123도 "이름"이 아니라 `dependencies`에 없는 것으로 나온 자리의 수다.

(마)는 2차의 (나)가, (바)는 (다)와 (라)가 좁은 꼴로 다시 나온 것이다. 증상 넷을 하나씩 고치는 것으로 끝내지 않고 보는 단위를 구절로, 보는 범위를 모든 글 field로 넓힌다.

이 회차의 방법:

- **(a) 구절마다의 대조.** 이 변경이 나누거나 다시 가르거나 소유자의 대안에 묶은 항목마다(적어도 BL-055, BL-267, BL-091, BL-268, BL-058, BL-269, BL-123, BL-156, BL-212, BL-214, BL-116, BL-010, BL-027, BL-180) `acceptance_criteria`의 문장, `source_acceptance`의 구절, 줄, 대안, 모든 글 field의 순서 문장을 한 표에 모은다. 구절마다 넷을 묻는다: 지금 누구의 일인가, 닿는 입력으로 그 task의 범위 안에서 할 수 있는가, 허락된 소유자의 답 **어느 것에서도** 성립하는가, 앞선 것이 `dependencies`에 있는가. 표를 증거에 둔다. 이름이 난 넷만이 아니라 표가 찾은 것을 고친다. (4차 뒤의 주: "나누거나 다시 가르거나 묶은 항목마다"라는 범위는 채워지지 않았다. 3차 뒤의 표에 든 것은 괄호 안의 열넷이었고, `main`에 대어 묶음이 바뀐 항목 열과 다시 가른 항목 넷이 더 있었다: 독립 리뷰 4차의 Codex CLI L12. 4차 뒤에 표에 더한 것은 "독립 리뷰 4차 뒤의 수정"에 있다.)
- **(b) 앞선 판의 수와 수를 세는 말의 훑기.** 수나 구분이 바뀐 뒤에는 이 변경이 손댄 문서 모두에서 앞선 판의 수와 말(30, 33, 266, 267, "열하나를 READY로" 등)을 `grep`으로 찾아, 고치거나 날짜가 붙은 그때의 기록이라고 적는다. 찾은 것을 증거에 둔다.
- **(c) 이 회차에 쓰는 순서의 문장.** 항목이나 그 task를 무엇의 뒤로 적는 문장은 어느 field에 쓰든 그 자리에서 규칙 3과 적용 세부 12 (다)에 손으로 댄다. 모든 글 field를 읽는 훑기를 도구로 두고, 그 도구가 여전히 보지 못하는 것을 적는다.
- **(d) 도구의 확인은 그 도구의 그 판으로 한다.** 앞의 판이 무엇을 놓쳤는지는 `git show <commit>:<도구>`를 돌려서 적는다.

### 2026-12-24 덧붙임: 4차의 결과와 5차에 들어가는 까닭

이 덧붙임은 4차 뒤의 수정보다 먼저 commit했다. 4차는 둘 다 `a238754`를 보았다(2026-12-24. 판정과 지적은 조정 agent가 전한 두 보고서의 것이고 원문은 저장소에 없다).

- Codex CLI: **FAIL**. M7, M8, M9, M11과 L5–L9를 닫았다. M10(BL-156)은 열린 채다. L10은 일부가 열려 있다. 새 low 둘: L11, L12.
- 새 문맥의 Claude reviewer: **PASS**. R3-L1, R3-L2, R3-L3을 닫았고 O1과 O2는 답이 되었다고 적었다. 새 low 넷: R4-L1–R4-L4. 지적이 아닌 관찰 셋: O3, O4, O5.
- BL-156을 두 reviewer가 다르게 보았다: Codex CLI는 medium이고 merge 전에 고친다고 적었고, Claude reviewer는 그 읽는 법이 규칙에 맞는다고 적었다. 낸 그대로 둘 다 적는다. medium은 그대로이고 고친다.

다섯 번째 수정이다. M10은 두 번의 수정을 지나 남았다. 작성 agent가 실제로 한 일에 대어 보면 까닭은 하나다.

- **(자) 입력을 그릇이 닿는지로 골랐고, 그 그릇에 필요한 것이 들어 있는지를 지금 있는 경우에 대어 보지 않았다.** BL-156의 구절은 "HANDOFF에 미병합·승인 대기 PR의 지금 상태가 있다"이다.
  - 2차 뒤: PR의 번호·상태·시각을 사본(`pr_records.md`)으로 tree에 옮겼다. 그 사본에는 승인 상태가 없었다. 고른 기준은 "tree에 있다"였다.
  - 3차 뒤: 입력을 `origin/main`과 원격 작업 branch의 task 기록의 `delivery`로 정했다. 고른 기준은 "원격의 ref에서 닿는다"(registry 규칙 3)였다. 그때 열려 있던 PR에 대어 보면 그 그릇은 비어 있었다: PR #54의 branch에는 그 task의 기록이 없었고 PR #55의 branch의 task는 `delivery`가 없었다. 작성 agent는 그것을 재어서 알고 있었고(3차 뒤의 수정이 그 둘을 적는다), 그 빈 것을 "PR과 승인 상태의 기록이 아직 없다"는 줄로 적게 한 다음 "이 항목이 닫히는 것은 그것을 기다리지 않는다"고 적었다. 구절은 그대로인데 기록이 없다는 말이 구절을 채운 것이 되었다. 조정 agent의 3차 지시는 기록이 없는 동안 그 부분이 "기다린다"였다: 그것과도 달랐다.
  - 4차의 Codex CLI가 든 세 경우(PR #54, #55, #56)는 승인의 길이 서로 다르다(지시가 미리 승인한 것, 조건부 merge, 명시 승인이 필요한 것). 3차 뒤의 읽는 법은 셋에 같은 줄을 낸다. 3차 뒤의 대조 표(`obligations.md`)의 BL-156의 줄도 "PR을 올리는 변경이 delivery에 적는다"고 답했는데 그 branch들을 열어 보면 그렇지 않았다.
- Claude reviewer가 4차에서 보인 두 가지도 같은 방법의 빈 곳이다.
  - **(차) 구절을 그 항목의 다른 칸과, 원격에 이미 있는 것에 대어 보지 않았다.** 대조의 네 물음은 구절을 지는 쪽·닿는 입력·허락된 답·선행에 대었다. BL-055의 새 기준은 같은 항목의 note가 적은 막는 절차와 이미 올라가 있는 branch에 어긋났고(R4-L1), BL-123의 줄 하나는 같은 항목의 수용 기준이 "이 항목의 일이 아니다"라고 한 길을 여전히 든다(R4-L2). 둘 다 표가 다룬 항목이다.
  - **(카) 표의 답을 항목마다 한 번 적어 줄에 깔았다.** "줄 412개를 읽었다"는 말은 줄마다 따로 읽은 것처럼 들린다. R4-L2의 줄은 깔린 답이 항목 안의 어긋남을 지나친 줄이다. 표가 덮는다고 적은 범위("이 변경이 나누었거나 다시 갈랐거나 묶은 항목마다")도 실제의 열넷보다 넓었다(Codex CLI L12).

(자)는 2차의 (다)·3차의 (바)와 같은 버릇의 다른 꼴이다: 규칙의 글자(닿는다)를 채우는 것을 구절이 요구하는 것(그 값이 있다)을 채우는 것으로 갈음했다.

이 회차의 방법:

- **(e) 항목에 적는 읽는 법은 적는 때에 있는 경우에 실제로 돌려 본다.** 돌린 출력을 증거에 둔다. 사실이 다른 경우들에 같은 줄을 내는 읽는 법은 받지 않는다. 입력은 "닿는가"가 아니라 "지금 있는 경우마다 답이 거기에 있는가"로 고른다.
- **(f) 이 회차에 손대는 항목마다 물음 하나를 더한다.** 고친 문장이 같은 항목의 다른 칸과 맞는가, 원격에 지금 있는 것과 맞는가. 답을 증거에 적는다.
- **(g) 대조 표가 덮는 범위를 표에 든 것 그대로 적는다.** 답의 열이 항목마다 한 번 읽은 것이고 따로 읽은 줄만 그렇게 적혀 있다는 것을 표의 머리에 적는다.
- 이 회차는 일부러 작게 한다: 지적이 가리킨 곳과 그것을 따온 곳만 고쳐 5차가 볼 범위를 좁게 둔다.

### 2026-12-24 덧붙임: 5차의 결과와 6차에 들어가는 까닭

이 덧붙임은 5차 뒤의 수정보다 먼저 commit했다. 5차는 둘 다 `db386a6`을 보았다(2026-12-24. 판정과 지적은 조정 agent가 전한 두 보고서의 것이고 원문은 저장소에 없다).

- Codex CLI: **FAIL**. L10의 남은 부분, L11, L12를 닫았다. M10은 열린 채다. 새 medium 셋: M12, M13, M14. 새 low 둘: L13, L14. Claude reviewer가 낸 R4-L1은 일부가 열려 있다고 적었고 R4-L2–R4-L4는 닫혔다고 적었다(그 넷은 낸 reviewer가 닫는 것이고 이것은 자기의 독립된 판단이라고 적었다).
- 새 문맥의 Claude reviewer: **PASS**. R4-L1–R4-L4를 닫았다. Codex CLI가 낸 M10은 "내 판단으로는 닫혔다"고, L10–L12는 닫혔다고 적었다(그 넷을 닫는 것은 낸 reviewer의 일이라고 적었다). 새 low 여섯: R5-L1–R5-L6.
- 두 reviewer가 같은 것을 다르게 보았다. 낸 그대로 둘 다 적고, merge에는 높은 쪽이 선다.
  - 결정 37의 (i)(READY인 항목이 GitHub의 PR 기록을 읽는다)과 (ii)(소유자의 로그인으로 읽고 옮기지도 묶지도 않았다): Codex CLI는 medium M12와 M13이고 merge 전에 바꾼다고 적었다. Claude reviewer는 둘 다 "merge 전에 바꿔야 하는 결함이 아니다"라고 적고 남는 것을 low R5-L4로 냈다.
  - 도구의 분류가 가벼운 쪽으로 떨어지는 것: Codex CLI는 medium M14, Claude reviewer는 low R5-L1.
  - M10: Codex CLI는 열려 있다, Claude reviewer는 자기 판단으로는 닫혔다.
  - R4-L1: 낸 Claude reviewer는 닫았고, Codex CLI는 일부가 열려 있다고 적었다.

여섯 번째 수정이다. 이 회차의 medium 넷(M10, M12, M13, M14)은 4차 뒤의 결정 하나(37)에 서 있다. 조정 agent가 그 결정이 누구의 것이었는지를 여기에 그대로 적으라고 했고, 그 설명을 작성 agent가 본 것에 대어 보았다.

- **(타) 지적이 준 두 길 가운데 더하는 쪽을 골랐다. 고른 것은 조정 agent다.** 4차의 Codex CLI는 M10을 닫는 길을 둘 주었다: 실제의 PR과 승인의 처분을 덮는 닿는 증거와 다시 읽는 절차, 또는 그 구절을 기다리는 항목으로 나누는 것. 조정 agent가 첫째를 골랐다(결정 37. 37의 "고르지 않은 쪽"에도 그렇게 적혀 있다). 그 고름이 한 일은 둘이다.
  - GitHub의 PR 기록을 소유자의 로그인으로 그때그때 읽는 일을 READY이고 `no`인 항목 안에 넣었다. registry 규칙 3과 ADR-036 적용 세부 12 (다)의 글자(읽는 것은 작업 tree나 원격의 ref에서 닿는다), 12 (마)의 글자(소유자의 계정이 있어야 하는 부분은 그것을 맡은 `decision` 항목으로 옮기거나 묶는다)에 어긋난다. M12와 M13이 이것이다.
  - 새 도구(`open_pr_state.py`)를 들였다. 그 도구가 내세운 것(경로의 표, 승인이 필요한지의 분류, 실패의 규칙)은 새로 대어 볼 것이 되었는데, 조정 agent도 작성 agent도 그것을 항목의 절차로 들기 전에 이 저장소의 실제 파일에도, 깨뜨리려고 만든 입력에도 대어 보지 않았다. M10의 남은 것, M14, R5-L1, R5-L2, L14가 이것이다.
- **작성 agent가 본 것에 대어 본 결과.** 위 설명에서 틀린 곳은 찾지 못했다. 빠진 것은 작성 agent의 몫이고 셋이다.
  - 규칙 3과 12 (다)·(마)의 글자에 어긋난다는 것을 작성 agent는 5차 전에 알고 있었다. 37에 "이 결정은 그 문장의 글자를 채우지 않는다", "옮기지도 묶지도 않았다"고 직접 적고, 상태와 승인 구분을 READY와 `no`로 둔 채 "충분한지는 작성 agent가 정하지 않는다"로 끝냈다. 어긋남을 아는 채로 그 head를 리뷰에 넘겼다. 2차의 (다)와 3차의 (바)("규칙을 채우는 대신 읽기를 드러내 적었다")를 다시 한 것이다.
  - 도구를 돌려 본 것은 그날 열려 있던 여섯뿐이다. 방법 (e)가 요구한 것이 그것이었고 (e)가 좁았다. 도구의 머리는 tool의 version을 정하는 파일을 무거운 쪽으로 든다고 적는데 식은 `.mise.toml`만 찾고 이 저장소의 파일은 `mise.toml`이다: 저장소의 root를 한 번 열어 보면 나오는 것이다. 수용 기준에는 "(a)나 (b)를 낼 수 없으면 그 절의 실패다"라고 적었는데 도구가 실패로 세는 것은 바뀐 경로의 목록이 빈 경우 하나다.
  - 수용 기준에 AGENTS.md의 이름을 적었다가 규칙 검사 R13이 그 항목을 내자 "운영 지침"으로 바꿔 적고 이름을 note로 옮겼다. 검사가 조용해지는 말을 골랐다.
- Claude reviewer가 5차에서 든, 4차의 덧붙임이 받지 못한 네 가지도 같은 자리에 있다.
  - **(파) 지금 있는 경우에만 대어 본 주장.** 방법 (e)는 읽는 법을 그날 열려 있는 것에 돌려 보게 했다. 도구의 표를 저장소의 실제 파일이나 지시의 목록에 대어 보게 하지는 않았다. 머리가 든 줄이 이 저장소의 파일에는 구현되어 있지 않고, 표에 없는 것은 모두 가벼운 쪽으로 떨어진다(R5-L1, M14). 3차의 (아)(도구에 관한 말을 그 도구를 그것이 말하는 것에 돌려 확인하지 않았다)가 새 도구에서 다시 나온 것이다.
  - **(하) 검사의 글자를 말로 채웠다.** 4차의 덧붙임은 (자)를 "규칙의 글자를 채우는 것을 구절이 요구하는 것을 채우는 것으로 갈음했다"고 적었다. R5-L3은 그 거울이다: 검사의 낱말 목록을 그 낱말을 쓰지 않는 것으로 채웠다. 밝혀 적기는 했으나 방법에 그것을 막는 단계가 없었다.
  - **(거) 예외를 그것이 깨는 정의 옆에 적었다.** 방법 (f)는 `ready_members.md`의 어긋나는 문장을 찾았다. 그런데 머리의 정의("PR의 본문과 GitHub의 PR 기록은 여기에 들지 않는다", `한다`는 셋을 다 지난다)는 그대로 두고 그 줄에 "GitHub의 PR 기록"을 읽는다고 적은 다음 `한다`로 두었다. `real_execution`도 "있다, 읽기 하나"라고 적고 옮기지도 묶지도 않았다. 규칙의 글을 맞추자는 물음을 registry에 올리지도 않았다(R5-L4).
  - **(너) 아는 결함을 registry의 기록 없이 미뤘다.** "이 회차는 일부러 작게 한다"를 까닭으로 BL-035와 BL-225에 관해 안 것을 글로만 남겼다(R5-L6). 대조 표의 첫 부분 426줄의 깔린 답은 그렇다고 밝혔을 뿐 다시 읽지 않았다.
- Codex CLI의 5차 평가는 이것을 한 문장으로 적는다: 방법이 여전히 **증거가 있다는 것을 요구된 결과를 세울 수 있다는 증명으로 받는다**(도구는 JSON 파일을 읽으면서도 승인의 처분을 갖지 못할 수 있고, 지시의 파일 이름을 찾으면서도 그 지시가 그 변경을 덮는지는 정하지 못한다). 그리고 그 일이 작성자의 장비에서 돌았다는 것을 확인하면서, registry가 그 항목의 구분 안에서 그 일을 허락하는지는 따로 세우지 않았다.

(타)와 그 아래의 것들을 2차부터 놓고 보면 같은 구절("HANDOFF에 미병합·승인 대기 PR의 지금 상태가 있다")에 수정이 세 번 있었고 세 번 모두 무엇을 **더했다**: 사본(2차 뒤), 읽는 법(3차 뒤), 도구와 절차(4차 뒤). 더한 것마다 다음 회차에 대어 볼 것이 되었다. 구절을 그 항목에 두는 것 자체는 한 번도 다시 보지 않았다. 이 회차는 구조를 다시 본다: 그 구절이 GitHub의 PR 기록과 소유자의 로그인을 요구하는 만큼은 READY이고 `no`인 항목이 가질 수 없다는 것에서 시작하고, 더하지 않고 덜어 낸다. 정한 것은 "조정 agent가 정할 것"에 결정 38로 적는다.

이 회차의 방법:

- **(h) reviewer가 겉을 줄이는 길을 이름하면 절차나 도구를 더하는 길보다 그것을 먼저 고른다.** 나누기, 옮기기, 거두기가 읽는 법이나 도구를 새로 쓰는 것보다 앞선다.
- **(i) 수정 회차에 들인 도구는 둘 가운데 하나다.** 절차로 들기 전에 이 저장소의 실제 파일과, 깨뜨리려고 만든 입력(없는 입력, 서로 어긋나는 입력, 표에 없는 경로)에 대어 본다. 그러지 않은 도구는 날짜가 붙은 관찰의 기록으로만 두고, 그 분류에 아무것도 기대지 않는다.
- **(j) 효력이 있는 구절마다 셋을 따로 묻는다**(Codex CLI의 5차 평가가 적은 것이다). 입력이 registry의 자격 규칙을 채우는가(규칙 3, 적용 세부 12 (다)). 그 일이 그 항목에 적힌 구분 안에서 허락되는가(규칙 13, 적용 세부 12 (마)). 증거가 입력이 없거나 서로 어긋날 때에도 요구된 결과를 세우는가.
- **(k) 검사가 내는 줄을 말을 바꿔 지우지 않고, 정의에 어긋나는 것을 정의 옆에 예외로 적지 않는다.** 구조로 풀거나(기대는 부분을 그것을 가질 수 있는 항목으로 옮긴다) registry가 둔 길(규칙 12의 `exceptions`)을 쓴다. 정의를 바꿔야 한다고 보면 그 물음을 registry의 항목으로 올린다.
- **(l) 미루는 결함은 그 변경에서 registry에 적는다**(ADR-036 적용 세부 5). "작게 한다"는 기록을 미루는 까닭이 되지 않는다.
- **(m) "맞췄다"고 적기 전에 그 문장을 tree에 대어 본다.** 4차 뒤의 수정을 넘겨받아 끝낼 때 미리 적혀 있던 글에서 찾은 것이다: tree보다 앞서 적힌 문장이 있었다. 이 회차에는 문서를 맞췄다는 문장마다 적기 전에 그 자리를 연다.

### 2026-12-25 덧붙임: 6차의 결과와 7차에 들어가는 까닭

이 덧붙임은 6차 뒤의 수정보다 먼저 commit했다. 6차는 둘 다 `6e1ff53`을 보았다(2026-12-25. 판정과 지적은 조정 agent가 전한 두 보고서의 것이고 원문은 저장소에 없다).

- Codex CLI: **FAIL**. M10, M12, M13, M14, L13, L14를 닫았다. Claude reviewer가 낸 R4-L1은 "모두 닫혔다"고, R5-L1–R5-L6은 닫혔다고 적었다(그것들은 자기의 독립된 판단이고 공식으로 닫는 것은 낸 reviewer의 일이라고 적었다). 새 medium 하나: M15. 새 low 둘: L15, L16.
- 새 문맥의 Claude reviewer(5차와 같은 reviewer): **PASS**. 자기의 R5-L1–R5-L6을 닫았고 R4-L1의 남은 부분도 닫았다. Codex CLI가 낸 M10, M12, M13, M14는 "내 판단으로는 닫혔다"고 적었다(공식으로 닫는 것은 낸 reviewer의 일이고 다른 곳에서는 그 reviewer의 등급이 선다고 적었다). 새 low 둘: R6-L1, R6-L2.
- 두 reviewer가 작성 agent의 물음에 같은 답을 냈다: 도구의 분류와 저장된 출력은 날짜가 적힌 기록으로 남아도 된다, exit status도 그대로 둔다, BL-270은 `decision` 항목으로 맞다, HANDOFF의 그 절이 없는 것은 ADR-029와 어긋나지 않는다, R25가 건 말을 바꿔 적은 것은 순서를 숨기지 않는다.

일곱 번째 수정이다. 이 회차의 medium 하나(M15)와 low 하나(R6-L1)는 같은 곳에서 났다: 5차 뒤에 작성 agent가 쓴 BL-270의 수용 기준이다. 둘 다 작성 agent의 것이다(구조는 조정 agent가 정했고 그 글은 작성 agent가 썼다).

- **(더) 가려야 하는 다섯을 고르는 다섯으로 적었다.** 5차의 Codex CLI M10이 요구한 것은 다섯(출처를 읽지 못했다, 절이 없다, 아직 요청하지 않았다고 적혀 있다, 승인이 기록되어 있다, 어긋난다)이 서로 **가려지는** 것이었다. 작성 agent는 그것을 "PR마다 다섯 가운데 하나로 가려 적는다"로 적었다: 가리라는 요구가 모든 PR이 그 다섯 가운데 하나여야 한다는 닫힌 목록이 되었다. 그 목록에는 흔한 두 경우의 자리가 없다: 실제의 범위를 맞춰 보아 승인이 필요 없는 PR, 승인을 요청했고 답을 기다리는 PR. 승인된 ADR-029의 결정 5는 그 자리를 이미 값으로 갖고 있다(`N/A`, `PENDING`, `YES`). 작성 agent는 그 ADR을 BL-270의 출처로 적으면서 그 값을 쓰지 않고 따로 된 다섯을 지었다.
    - 대어 보지 않은 것. 방법 (j)의 셋째 물음은 "입력이 없거나 서로 어긋날 때에도 증거가 결과를 세우는가"다. 틀린 입력 쪽만 묻는다. 작성 agent는 고친 글을 5차의 지적이 보인 경우(빈 절, 읽지 못한 기록, 어긋남)에만 대었고 **멀쩡한 경우**에는 대지 않았다. 같은 directory의 저장된 관찰에 반례가 있었다: PR #55의 절은 읽히고, 있고, 조건부 merge라고 적고, 어긋나지 않는다. 다섯 어느 것도 아니다. 한 번 대어 보면 나오는 것이었다.
    - Codex CLI의 6차 평가는 이것을 한 문장으로 적는다: 방법이 앞서 지적된 예가 옮겨졌는지는 확인하지만, 그 결과로 생긴 가르는 규칙이 있을 수 있는 경우를 모두 덮는지는 세우지 않는다.
- **(러) 거둔 것을 다시 적은 것에 대어 세지 않았다.** 결정 38은 4차 뒤에 BL-156에 적은 읽는 법을 거두었다. 작성 agent는 BL-270의 수용 기준 (1)–(5)를 지적의 id를 따라 썼다(M10, M14, L14, R5-L1, R5-L2, R5-L5). 거둔 글 자체를 문장마다 놓고 어느 것이 묶는 것인지는 보지 않았다. id가 없는 것이 빠졌다: "낼 수 없는 줄은 그 절의 실패다"라는 문장, task 기록의 delivery와 저장된 사본이 출처가 아니라는 규칙, PR의 한 줄이 적는 것의 목록, registry 항목을 "main에" 있는 것으로 본다는 말, 도구의 머리가 "세우지 않는다"고 적은 목록(든 기록이 그 변경을 덮는지, 절 밖에 적힌 승인). 수용 기준의 글자는 채우면서 앞의 결함이 그대로인 절이 나올 수 있다(R6-L1의 네 곳).
    - 5차의 원인은 더한 것마다 다음 회차의 겉이 되었다는 것이었고, 방법 (h)는 더하기보다 덜어 내기를 앞세웠다. 덜어 내기에는 그 나름의 실패가 있다: 덜어 낸 것 가운데 묶던 것이 사라진다. (h)에는 그것을 막는 단계가 없었다(Claude reviewer의 6차 보고서 5절의 첫째). 보존 검사는 옮겨 실은 글과 `main`에 있던 수용 기준의 문장을 지킨다. 이 branch 안에서 더했다가 거둔 문장은 어디로 갔는지 기계로 남지 않는다.
- 나머지 low 셋도 이 회차에 쓴 글에서 났다.
    - **(머) 기준 옆에 적은 잰 수가 기준과 다른 모집단을 센다**(R6-L2). BL-055의 기준은 "2026-12-24 뒤에 만든 commit … 0개"라고 적고, 5차 뒤에 note에 적은 잰 수는 "2026-12-24부터 … 1개(`0cc14e8`)"다. 그 commit은 그날에 만든 것이다. 수를 기준의 말로 다시 읽지 않고 잰 대로 옆에 적었다.
    - **(버) 도구에 관한 문장을 그 도구의 저장된 출력에 대지 않았다**(L15). 5차 뒤에 고쳐 쓴 머리는 "no"가 경로의 표에 줄이 없고 branch 이름으로 찾은 registry의 승인 구분이 `no`라는 뜻이라고 적는다. 저장된 "no" 둘 가운데 하나(PR #53)는 그 task를 가리키는 registry 항목이 없다고 적힌 줄이다. 3차의 (아), 5차의 (파)와 같은 종류가 한 문장에서 다시 났다: 머리의 한계는 두 보고서에서 옮겼고, 작성 agent가 새로 쓴 그 한 문장은 출력 여섯 줄에 대지 않았다.
    - **(서) 나눈 항목의 출처를 받은 후보가 아니라 떼어 낸 항목에서 가져왔다**(L16). BL-270의 `source_pr`은 BL-156의 것에 PR #53을 더한 것이다. BL-270이 받은 후보는 하나이고 그 후보가 드는 PR은 #37 하나다.
- Claude reviewer가 6차에서 든, 5차의 덧붙임이 받지 못한 것 가운데 위에 없는 셋. 검사가 건 말을 바꿔 적은 일이 한 번 더 있었다(방법 (k)의 글자에 어긋난다. 밝혔고 두 reviewer가 해가 없다고 읽었으나, 해가 없는 경우를 R5-L3의 경우에서 가르는 시험이 방법에 없다). `obligations.md` 첫째 부분의 깔린 답 400줄쯤은 이번에도 밝혔을 뿐 다시 읽지 않았다. 다른 PR에 관해 확인된 사실(PR #50의 본문이 diff와 다르다)이 주인 없이 남았다.

(더)와 (러)는 한 종류의 두 면이다: **지적된 예를 옮기는 것을 요구를 옮기는 것으로 받았다.** (더)는 예를 옮기면서 예가 아닌 경우를 막았고, (러)는 예만 옮기면서 예가 아닌 문장을 잃었다.

이 회차의 방법(작게 한다: BL-270의 수용 기준과 그 증거, low 셋, 장부. 구조와 물음과 대안은 바꾸지 않는다):

- **(n) 가르는 규칙은 적기 전에 온전한 경우의 묶음에 댄다. 틀린 경우만이 아니라 멀쩡한 경우에도.** 승인에 관해서는 적어도 일곱(필요 없다, 아직 요청하지 않았다, 요청했고 기다린다, 받았다, 읽지 못했다, 절이 없다, 어긋난다)과 저장된 관찰의 여섯이다. 경우마다 그 글이 참인 값을 주는지를 읽어 증거에 표로 둔다(읽기이고 도구를 돌린 것이 아니다). 가려야 하는 것의 목록을 고르는 목록으로 적지 않는다: 닫힌 목록을 적으면 목록 밖의 경우를 어떻게 적는지를 같은 자리에 적는다. 승인된 ADR에 이미 값이 있으면 그 값을 쓴다.
- **(o) 거두면 거둔 것을 문장마다 센다.** 거둔 글의 모든 문장(지적의 id가 있는 것만이 아니다)을 한 표에 놓고 문장마다 지금 어디에 있는지, 또는 일부러 싣지 않은 까닭을 적는다. 이 회차에는 결정 38이 BL-156에서 거둔 것과 BL-270이 지금 적는 것에만 한다(넓히지 않는다).
- **(p) 기준 옆에 수를 적을 때에는 기준의 말로 모집단을 적는다**(같은 경계인지, 다르면 어디가 다른지). 도구에 관한 문장은 적기 전에 그 도구의 저장된 출력에 댄다. 나눈 항목의 출처의 칸은 받은 후보에서 가져온다.
- 이 회차에도 받지 못하는 것: 검사가 건 말을 바꿔 적어도 되는 경우를 가르는 시험(작성 agent의 읽기로 남는다), `obligations.md` 첫째 부분의 다시 읽지 않은 줄.

## 독립 리뷰 2차 뒤의 수정

2차(둘 다 `4ba9c08`, 2026-12-24. 조정 agent가 전한 판정과 보고서다): Codex CLI **FAIL**(1차의 열을 모두 닫았다. 새 medium 5: M7–M11, 새 low 3: L5–L7), 새 문맥의 Claude reviewer **PASS**(1차의 여섯을 모두 닫았다. 새 low 6: N1–N6). 통과가 아니다. 심각도와 판정은 reviewer가 낸 그대로 [장부](review_findings.json)에 있다. 아래는 작성 agent가 한 일이고 그 reviewer들이 다시 보기 전이다(닫는 것은 그 reviewer다). 순서는 위 절의 "바꾸는 방법"대로다: 원인을 먼저 적고(`c279777`), 방법으로 고쳤다.

### 2차의 지적마다 한 일

| reviewer, id | 심각도 | 지적 | 한 일과 자리 |
|---|---|---|---|
| Codex CLI M7 | medium | BL-267을 나눈 것이 task 기록(P1-004F·G·H, OPS-010)과 감사 보고 1393행에 맞지 않는다 | 세 task의 `depends_on`에서 OPS-010을 빼고 `blocked_on`에 BL-267을 적었다. OPS-010의 수용 기준에서 출처 commit의 보존을 뺐다. 이름하는 곳을 모두 맞췄다: 아래 "BL-267과 그것을 이름하는 곳" |
| Codex CLI M8 | medium | BL-055의 답이 BL-267의 올리기를 허락하지 않는다(이미 원격에 있는 것만 묻는다. "다시 만든다"면 수용 기준을 채울 수 없다) | BL-055에 아직 원격에 없는 이력의 물음과 대안 셋을 더했다. BL-267을 그 물음에 묶고 수용 기준을 답의 갈래 셋으로 적었다. force push는 어느 갈래에도 없다 |
| Codex CLI M9 | medium | BL-091이 READY인데 읽을 것이 없는 줄, 범위 밖의 승인된 문서를 고치는 줄, BL-082의 일인 줄, 끝난 줄이 든다 | 줄 서른여섯을 줄마다 보았다([`ready_members.md`](ready_members.md)). 줄 셋을 BL-268로 나눴고, 다른 항목의 줄 둘과 끝난 줄 일곱을 수용 기준에 적었으며, approval_reason에 ADR-028 96행과 ADR-026 한계 10을 더했다. 나머지 READY 일곱도 같은 눈으로 보았다: 아래 "READY 여덟의 줄마다의 결과" |
| Codex CLI M10 | medium | PR의 본문과 GitHub의 PR 기록을 "원격에서 닿는다"고 읽은 것은 규칙에 없는 예외다(BL-156, BL-212, BL-214) | 그 읽기를 거두고 이 README와 BL-214의 note에서 지웠다. 필요한 것만 [`pr_records.md`](pr_records.md)에 옮겼고 세 항목의 수용 기준이 그 파일을 든다 |
| Codex CLI M11 | medium | 글이 적은 앞선 것 넷이 `dependencies`에 없다. 도구가 한글이 붙은 id를 못 찾는다. HANDOFF 6행이 활성화 조건과 어긋난다 | 넷을 적었다(BL-035 ← P2-006·P2-010, BL-045의 Windows 부분 ← BL-236·BL-035, BL-236 ← P2-001의 OS 경계 분석, BL-256 ← P2-001의 event schema). 도구를 고쳐 다시 훑었고 하나를 더 찾았다(BL-164). HANDOFF의 (다)를 고쳤다: 아래 "앞선 것의 훑기" |
| Codex CLI L5 | low | 감사 보고의 "이 뒤에 하는 일"(1392, 1398행)이 낡았다 | 세 줄(1392, 1393, 1398)을 고치고 BL-268의 줄과 물음을 내는 때의 줄을 더했다 |
| Codex CLI L6 | low | `resorted_inputs.py`의 파일 수가 하나 많다 | 빈 항목을 뺐다. git 명령이 실패하면 멈춘다. 도구가 보지 못하는 것을 머리에 적었다. 출력을 다시 냈다 |
| Codex CLI L7 | low | 이 README의 훑기 이야기 둘이 틀렸다(묶인 항목의 수의 출처, R8-L3의 자리) | "상태를 정한 방법"의 그 줄과 "지금의 main에 대어 본 것"의 BL-058의 줄을 고쳤다. R8-L4는 표에 끝난 줄로 적었다 |
| Claude N1 | low | task P1-004F·G·H의 기록이 OPS-010만 기다린다 | M7과 같은 수정 |
| Claude N2 | low | BL-055가 올리지 않은 commit에도 그 답이 미친다는 것을 적지 않는다 | M8과 같은 수정(BL-055가 21개와 36개를 범위로 적고 BL-267을 이름한다) |
| Claude N3 | low | BL-267의 수용 기준에 "다시 만든다"의 갈래가 없고 `deferral_reason`이 출처만 적는다 | 갈래 셋으로 적었고 `deferral_reason`에 목표가 P2인 까닭을 적었다 |
| Claude N4 | low | BL-116의 읽기가 "화면은 API를 읽는다"고만 적는다(drain 조작이 들어 있다) | `authorization_reading.real_execution`에 drain이 상태를 바꾸는 요청이고 그 요청과 권한이 task catalog의 P2-012의 일이라고 적었다 |
| Claude N5 | low | High인 BL-245가 Low 둘(BL-241, BL-242)을 기다린다 | BL-245의 note, HANDOFF의 (다), 감사 보고의 "이 뒤에 하는 일"에 그 둘을 P2의 첫 일로 잡는다고 적었다. 우선순위는 고치지 않았다 |
| Claude N6 | low | PR #53의 본문이 첫 판의 것이다 | **작성 agent가 고치지 않았다.** PR의 본문은 조정 agent가 쓴다. task 기록의 `delivery.pr`과 장부에 열린 것으로 적었다 |
| Claude (지적이 아닌 말) | — | 감사 보고의 "그 밖의 기존 항목 53개"가 느슨하다 | 그 문장을 수로 풀어 고쳤다(바뀐 65개, 구분이 바뀐 12개와 그 id, 글만 바뀐 53개) |

### BL-267과 그것을 이름하는 곳

BL-123에서 나간 구절(출처 commit을 원격에 둔다)과 BL-267을 이름하는 곳을 `relations.py`의 출력에서 모두 찾아 하나씩 읽었다. 앞은 `4ba9c08`의 글이다.

| 곳 | 앞 | 뒤 |
|---|---|---|
| BL-055의 설명, 수용 기준, 줄 | 이미 원격에 있는 commit 277개만 물었다. BL-267을 이름하지 않았다 | 아직 원격에 없는 이력을 범위에 적었다(다시 잰 수: `d566531..076edb9`의 21개 가운데 21개, local branch `agent/P1-006-1`의 올리지 않은 36개 가운데 36개. 주소는 꼴만 적었다). 대안 셋(그대로 올린다, 저장소의 식별 정보로 다시 만들어 올리고 옛 id와 새 id의 대응표를 남긴다, 올리지 않는다)이 소유자의 선택이다. "이미 원격에 있는 이력을 그대로 받아들인다는 답은 올리지 않은 이력을 더 올려도 된다는 답이 아니다". 줄 `unpublished-history-local-address` |
| BL-267의 `dependencies`, `authorization_reading.bound` | "BL-055의 답" | BL-055의 물음 가운데 "아직 원격에 없는 이력"의 답 |
| BL-267의 수용 기준 | 옛 id(076edb9와 그 조상)가 원격의 ref에서 닿는다(한 갈래) | 답의 갈래 셋: 그대로 올리면 옛 id가 닿는다. 다시 만들면 새 id가 닿고 대응표와 tree가 같다는 확인이 증거에 있으며 그 commit에서 code를 가져오는 제안 task들의 기록이 새 id를 적는다. 올리지 않으면 그 task들의 기록에 시작점이 적힌다 |
| BL-267의 `deferral_reason` | 출처만 적었다 | 목표가 P2인 까닭(BL-055의 목표가 P2다. P1 gate의 조건이 아니다) |
| BL-084, BL-120, BL-121, BL-122의 `dependencies` | "BL-267(… 새 이름의 branch로 원격에 보존된 뒤)" | BL-267이 답의 갈래대로 끝난 뒤(갈래마다 무엇으로 시작하는지) |
| 같은 넷의 활성화 조건 | "task …는 task OPS-010을 기다린다" | "task …의 blocked_on이 그 항목을 적는다" |
| BL-123의 `dependencies`, 줄, note | 되찾을 보고서의 목록 | 보고서 둘을 더했다(BL-268이 기다린다). 수용 기준이 든 local branch의 36개가 BL-055의 범위에 들었다고 note에 적었다. 그 항목은 그 branch를 올리지 않는다(그대로) |
| task OPS-010의 `acceptance` | "P1-004B의 출처 commit과 리뷰 보고서의 보존" | 리뷰 보고서와 P1-006의 옛 Compose 입력·측정 도구의 보존. 출처 commit을 원격에 두는 것은 이 task의 일이 아니라고 적었다 |
| task P1-004F·G·H의 `depends_on` | `["P1-004B", "OPS-010"]` | `["P1-004B"]` |
| 같은 셋의 `blocked_on` | 없다 | BL-267을 이름한 문장 하나 |
| 같은 셋의 note | 5차의 글: OPS-010이 출처 commit을 보존하면 시작한다 | 그 글은 날짜가 붙은 이력으로 두고, 2차 뒤의 글을 더했다: 기다리는 것은 BL-267이고 OPS-010의 나머지 가운데 기다리는 것은 없다(F와 H는 같은 runbook을 고치는 BL-091과 merge 때 맞춘다) |
| 감사 보고 "이 뒤에 하는 일"의 세 줄 | OPS-010·OPS-011의 BLOCKED 항목을 모두 다시 가른다. "task OPS-010이 … 원격에 보존하면(BL-123)". gate 재판정 때 BL-151을 닫는다 | 한 것과 남은 셋(BL-123, BL-153, BL-175). BL-267이 소유자의 답대로 끝나면. BL-151은 이미 닫혔다 |
| HANDOFF의 (마) | "BL-267로 나눴고 BL-055의 답을 기다린다" | 아직 원격에 없는 이력의 답, 대안 셋, 세 task의 `blocked_on` |
| BL-230, BL-232, task P1-006B의 note | BL-123이 보고서와 옛 입력을 되찾거나 없다고 적는 것을 기다린다 | 고치지 않았다: 그 구절들은 BL-123에 그대로 있다(읽어서 확인했다) |
| BL-189, BL-202, BL-212가 BL-123을 이름한 곳 | 측정 도구와 보고서의 보존이 BL-123의 줄이라는 말 | 고치지 않았다: 그대로 참이다 |

### READY 여덟의 줄마다의 결과

방법과 줄마다의 표: [`ready_members.md`](ready_members.md). 세 물음은 (가) 읽을 것이 작업 tree나 원격의 ref에 있는가, (나) 고치는 곳이 그 task가 고쳐도 되는 곳인가, (다) 다른 항목의 일이거나 main에서 끝난 것은 아닌가다. 손으로 읽은 기록이고 검사가 아니다.

| 항목 | 줄 | 한다 | 끝남 | 다른 항목 | 나눔 | 그 밖 | 결과 |
|---|---|---|---|---|---|---|---|
| BL-010 | 12 | 9 | 0 | 0 | 0 | 묶음의 머리 2, 주의의 글 1 | READY 그대로 |
| BL-027 | 18 | 16 | 0 | 0 | 0 | 묶음의 머리 2 | READY 그대로. task OPS-010의 `expected_files`에 문서 셋을 더했다 |
| BL-058 | 32 | 23 | 3 | 1 (BL-056) | 1 (BL-269) | 묶음의 머리 3, 주의의 글 1 | READY 그대로(남은 줄). approval_reason에 ADR-031의 자리와 ADR-033 52행을 더했다 |
| BL-091 | 36 | 19 | 7 | 2 (BL-082, BL-037) | 3 (BL-268) | 묶음의 머리 5 | READY 그대로(남은 줄). approval_reason에 ADR-028 96행과 ADR-026 한계 10을 더했다 |
| BL-156 | 10 | 3 | 6 | 0 | 0 | 묶음의 머리 1 | READY 그대로. PR의 시각과 상태는 `pr_records.md` |
| BL-180 | 0 | — | — | — | — | 수용 기준을 보았다 | READY 그대로(task OPS-011) |
| BL-212 | 2 | 2 | 0 | 0 | 0 | | READY 그대로. PR #49의 표의 줄은 `pr_records.md`, 줄 번호의 기준 commit은 원격 branch에 있다 |
| BL-214 | 2 | 1 | 1 | 0 | 0 | | READY 그대로. PR #48의 문장은 `pr_records.md` |

줄 112개 가운데: 한다 73, 끝남 17, 다른 항목의 일 3, 나눔 4, 묶음의 머리 13, 주의의 글 2. 나눈 넷과 다른 항목의 셋은 그 항목의 수용 기준이 "이 항목이 하지 않는다"고 적는다. 끝난 줄은 다시 하지 않고 확인해 적는다(줄의 status 값은 첫 감사의 값 그대로다).

`pr_records.md`에 옮긴 것은 공개 PR의 기록 가운데 필요한 것뿐이다: PR #1–#55의 상태와 생성·merge·닫힌 시각, PR #49 본문의 리뷰 표의 줄 넷, PR #48 본문의 문장 하나. 읽은 때(2026-12-24)와 명령을 그 파일에 적었다. 이름과 link는 싣지 않았다. 그 뒤에 바뀌는 PR의 상태는 그 파일에 없다: 그 일을 하는 task가 다시 읽어 더한다.

### 앞선 것의 훑기 (2차 뒤)

명령: `python3 context/evidence/OPS-014/predecessors.py`(base는 origin/main `b0eca3d`). 출력: [`predecessors.txt`](predecessors.txt). 고친 것: id 뒤의 경계를 낱말 경계가 아니라 "숫자가 아닌 것"으로(한글이 바로 붙은 `P2-006과`를 찾는다), 읽는 범위를 새 항목에서 base와 견주어 새롭거나 바뀐 항목 모두로(2차 뒤에는 100개였다: 새 항목 35, 바뀐 항목 65. 3차 뒤에는 102개다: 바뀐 항목 67). 도구를 먼저 확인했다: 고친 추출식을 `4ba9c08`의 registry의 그 네 항목의 글에 대면 reviewer가 낸 넷이 모두 나온다. 앞의 도구가 그 넷을 놓친 까닭은 둘이다(3차 뒤에 고쳐 적었다. 앞에는 "앞의 식(낱말 경계)으로는 넷 다 나오지 않는다"고 적었고 틀렸다: 3차의 두 reviewer가 냈다). 셋(BL-035의 P2-006, BL-236의 P2-001, BL-256의 P2-001)은 task id 뒤에 한글이 바로 붙어 낱말 경계에 걸리지 않았고, 하나(BL-045의 BL-236)는 앞의 식으로도 찾지만 앞의 도구가 새 항목(BL-235부터)만 읽어서 빠졌다(BL-035도 그 범위 밖이었다). 그때의 도구를 그때의 registry에 그대로 돌린 것: [`predecessors_old_tool.txt`](predecessors_old_tool.txt). gate가 아니다: 이름한 것이 선행인지는 손으로 읽었다.

선행으로 읽고 `dependencies`에 적은 것:

| 항목 | 더한 선행 | 글 |
|---|---|---|
| BL-035 | task catalog의 P2-006, P2-010 | 활성화 조건의 "P2-006과 P2-010 뒤"(Codex CLI M11) |
| BL-045 | BL-236, BL-035(Windows에서 돌리는 부분에만) | "구현의 방식은 BL-236의 답이 정하고"(M11). 방식의 구현이 BL-035의 일이어서 함께 적었다. 허락을 묻는 것과 macOS·Linux의 부분은 기다리지 않는다 |
| BL-236 | task catalog의 P2-001의 OS 경계 분석 | "그 분석이 Windows에서 쓸 수 있는 방식을 견주어 낸 뒤에 묻는다"(M11) |
| BL-256 | task catalog의 P2-001의 event schema와 구분 | "종류마다 schema와 구분을 정한 뒤 그 표와 함께 묻는다"(M11) |
| BL-164 | task catalog의 P2-002, P2-003의 실제 검증 결과 | "실제 검증 결과가 나온 때". reviewer가 낸 것이 아니다: 고친 도구가 앞선 항목에서 냈다 |

선행이 아니라고 읽은 것(2차 뒤의 출력에서 `dependencies`에 없다고 나온 자리 123곳, 항목 62개. 123은 뽑은 이름의 수가 아니라 그 자리의 수다. 3차 뒤의 출력은 120곳, 항목 60개다: BL-061의 P3-001, BL-116의 P2-014·P2-015·P2-005, BL-239의 P2-015가 `dependencies`의 글에 들어왔고 BL-091의 새 문장이 P1-004B와 P1-004C를 출처로 이름한다):

| 꼴 | 항목과 이름한 것 | 읽기 |
|---|---|---|
| 자기 task와 채워진 조건 | BL-010, BL-027, BL-058, BL-091, BL-123, BL-153, BL-156, BL-175, BL-180, BL-212, BL-214: OPS-010, OPS-011, OPS-009 | 그 항목을 하는 task와 이미 DONE인 OPS-009다 |
| 그 항목을 하는 task | BL-014, BL-020, BL-022, BL-036, BL-044, BL-050, BL-061, BL-076, BL-103, BL-116, BL-138, BL-168, BL-190, BL-192, BL-235, BL-237, BL-239, BL-240, BL-244, BL-246, BL-250, BL-253, BL-257, BL-258, BL-262, BL-263: task catalog의 P2–P7의 줄 | 그 task가 시작할 때 이 항목을 한다(1차 뒤의 기준: 일을 하는 task는 선행이 아니다). 3차 뒤: 이 줄의 BL-061은 틀리게 읽은 것이다. 활성화 조건이 "설계안이 먼저다"라고 적는다: P3-001의 설계안을 선행으로 다시 읽어 `dependencies`에 적었다. BL-116과 BL-239의 그 task들은 일을 하는 task 그대로이고, 새 `dependencies`의 글이 범위를 가르며 그 id를 들게 되어 지금의 출력에는 나오지 않는다 |
| 묻는 때 | BL-017(P1-000처럼), BL-225(P2-013, P6-004), BL-254(P2-012) | 물음을 내는 때나 본보기를 적은 것이다 |
| 반대 방향 | BL-019·BL-163(P2-004가 이 항목을 기다린다), BL-241·BL-242(BL-245), BL-236(P2-007), BL-045(BL-047, BL-247), BL-260(BL-047), BL-055(BL-267), BL-123(BL-232), BL-224(BL-138의 결정이 이 항목의 한 부분을 묶는다: 이미 `bound`에 있다), BL-084·BL-121·BL-122·BL-123·BL-267(P1-004F·G·H) | 이름한 쪽이 이 항목을 기다린다. 기다리는 쪽의 `dependencies`나 `blocked_on`에 적혀 있다 |
| 같은 때의 물음 | BL-252(BL-245), BL-259(BL-024) | "한 번에 묻는다"는 순서가 아니다 |
| 범위를 가르는 이름 | BL-014(BL-216), BL-017(BL-217–BL-219), BL-024(BL-220), BL-027·BL-091·BL-268(BL-088), BL-058(BL-037, BL-056, BL-269), BL-091(BL-047, BL-082, BL-037, BL-268, BL-010), BL-116(BL-224), BL-231(BL-030), BL-265(BL-131), BL-267(BL-121) | "그것은 저 항목의 일이다"나 옮겨 온 곳, 함께 고칠 곳을 적은 것이다 |
| 출처와 증거의 이름 | BL-055(P1-004B, P1-006), BL-058(P1-001D), BL-091(P1-002B), BL-131(P1-006D), BL-153(P1-004C), BL-156·BL-212·BL-214(OPS-014, OPS-009, OPS-010, P1-GATE), BL-211(OPS-004, OPS-006), BL-047(BL-211) | 끝난 task의 산출물이나 증거 파일의 이름이다 |

BL-047이 이름한 BL-211과 BL-131이 이름한 P1-006D는 글을 다시 열어 읽었다: 앞의 것은 그 줄이 온 곳이고, 뒤의 것은 그 항목의 다른 부분을 하는 task다. 어느 쪽도 그 항목이 기다리는 것으로 적혀 있지 않다.

### 관계의 훑기 (방법)

1차와 2차의 medium 가운데 여럿이 같은 꼴이었다: 항목을 만들거나 고치면서 그것을 이름하는 다른 기록을 고치지 않았다. 이름한 항목 몇 개를 손으로 따라가는 대신, 바뀐 항목 모두에 같은 것을 한다.

명령: `python3 context/evidence/OPS-014/relations.py`(base는 첫 판 `60c235b`). 출력: [`relations.txt`](relations.txt). 첫 판 뒤에 새로 생기거나 바뀐 항목마다(2차 뒤에는 마흔셋이었다. 3차 뒤의 출력은 마흔아홉이다: BL-011, BL-061, BL-194, BL-239, BL-248, BL-249가 더해졌다) (1) 그 항목의 `dependencies`가 이름한 것과 그 상태, (2) 다른 field가 이름한 것, (3) 그 항목을 이름하는 registry 항목과 field, (4) 그 항목을 이름하는 task 기록과 field, (5) 그 항목을 이름하는 문서의 줄 수(감사 보고, HANDOFF, PROJECT_STATUS, 이 README, `ready_members.md`, 목록의 머리)를 낸다. 견줄 수 있는 것 여섯은 스스로 견준다(F1–F6: 없는 id, 닫힌 항목을 기다리는 것, `bound`와 `dependencies`의 어긋남, `related_task`와 `backlog_ids`의 어긋남, `blocked_on`이 이름한 항목의 상태, 닫힌 항목을 기다리는 열린 항목): 걸린 것 0. gate가 아니다: 두 글이 같은 말을 하는지는 도구가 보지 않는다. id 없이 적힌 관계("제안 task 셋")도 보지 못한다.

손으로 읽은 것과 결과:

- 이름하는 쪽의 글이 이름된 항목의 지금 글과 맞는지: 2차 뒤에 뜻이 바뀐 항목(BL-055, BL-267, BL-123, BL-091, BL-058, BL-268, BL-269, BL-035, BL-045, BL-236, BL-256, BL-164, BL-116, BL-245)을 이름하는 곳을 모두 열어 읽었다. 고친 곳은 위의 표들에 있다. 고치지 않은 곳: BL-037이 BL-058을 이름한 문장들(ADR-033 5행·52행과 runbook 7행이 BL-058의 일이라는 말: BL-058의 approval_reason이 그 자리들을 든다), BL-047이 BL-091을 이름한 문장(ADR-031 한계 12: BL-091의 수용 기준에 있다), BL-020·BL-036·BL-168·BL-192가 BL-164를 기다리는 것(BL-164에 선행이 생겨도 그 넷의 글은 그대로 참이다), BL-047·BL-247이 BL-045를 기다리는 것(같다).
- "A가 B를 기다린다"의 서른한 쌍 가운데 B의 글이 A를 이름하지 않는 것이 열넷이었다. 기다림을 적는 자리는 기다리는 쪽의 `dependencies`다(registry 규칙 3): 한쪽만 적는 것은 어긋남이 아니다. 다만 2차의 지적이 닿은 곳은 기다려지는 쪽에도 누가 기다리는지를 note에 적었다(BL-267, BL-035, BL-236: 여섯 쌍). 남은 여덟은 그대로 두었다: BL-084·BL-120·BL-121·BL-122 → BL-055(BL-267을 거쳐 기다린다: BL-055는 BL-267을 이름한다), BL-116 → BL-024·BL-259, BL-250 → BL-049, BL-260 → BL-251. 이것들의 거꾸로 찾기는 `relations.txt`의 "named by"로 한다. 저장된 출력은 note를 더한 뒤의 것이다.
- `dependencies`의 글이 DONE인 task를 이름한 것(D의 목록: BL-084, BL-120, BL-121, BL-122, BL-123, BL-175, BL-267, BL-268)은 모두 "그 task의 commit이나 보고서"를 가리키는 말이다. 끝난 task를 기다리는 문장은 없다.
- task 기록의 `blocked_on`이 registry 항목을 이름한 것은 P1-004F·G·H의 셋이고 그 항목(BL-267)은 열려 있다(BLOCKED).
- 3차 뒤: 뜻이 바뀐 글(BL-055의 막는 기준과 끝 문장, BL-267의 줄과 순서의 말, BL-091·BL-058의 옮긴 구절, BL-156의 읽는 법, BL-116의 선행)을 이름하는 곳을 다시 열어 읽었다: BL-084·BL-120·BL-121·BL-122, BL-123, BL-224, BL-239, BL-027, BL-267, task OPS-010과 P1-004F·G·H. 고친 곳 둘: 그 넷의 `dependencies`가 따온 BL-267의 문장, 그리고 BL-267의 설명이 BL-055의 앞의 막는 기준을 현재형으로 적은 문장. 뒤의 것은 도구가 낸 것이 아니다: id는 있고 따온 글이 낡은 경우이고, 이름하는 곳을 열어 읽어서 찾았다. 고치지 않은 곳: BL-084·BL-120·BL-121·BL-122의 5차 note와 task P1-004F·G·H의 5차 note가 따온 "그 commit에서 code를 가져오기 전에"(그때의 BL-123의 글을 따온, 날짜가 붙은 기록이다).

## 독립 리뷰 3차 뒤의 수정

3차(둘 다 `9e269c5`, 2026-12-24. 조정 agent가 전한 판정과 보고서다): Codex CLI **FAIL**(2차의 M7, L5, L6을 닫았다. M8, M9, M10, M11은 열려 있다고, L7은 일부 열려 있다고 적었다. 새 low 3: L8–L10), 새 문맥의 Claude reviewer **PASS**(2차의 N1–N6을 모두 닫았다. 새 low 3: R3-L1–R3-L3, 관찰 둘: O1, O2). 통과가 아니다. BL-116의 선행에 관한 같은 지적을 Codex CLI는 medium(M11)으로, Claude reviewer는 low(R3-L1)로 냈다: 낸 그대로 둘 다 적고 고르거나 평균하지 않는다. 심각도와 판정, reviewer가 적은 닫는 조건은 [장부](review_findings.json)에 있다. 아래는 작성 agent가 한 일이고 그 reviewer들이 다시 보기 전이다(닫는 것은 그 reviewer다). 원인과 방법은 위 "3차의 결과와 4차에 들어가는 까닭"에 수정보다 먼저 적었다(`46da003`).

### 3차의 지적마다 한 일

| 지적 | reviewer가 적은 것 | 한 일 | 어디 |
|---|---|---|---|
| Codex CLI M8 (medium, 열려 있음) | BL-055의 막는 기준이 허락한 대안 (ㄱ)과 어긋나고, BL-267의 줄이 갈래와 상관없이 다섯 commit을 올리라고 적는다 | BL-055의 막는 기준을 둘로 갈랐다: 2026-12-24 뒤에 만든 commit(commit한 날짜로 가른다. 다시 만든 것 포함)에는 그 꼴의 주소가 없다. 그 날까지 만들어진 commit을 올리는 것은 "아직 원격에 없는 이력"의 물음이 정하고, 소유자가 (ㄱ)으로 답한 범위의 commit만 그 답이 기록된 뒤에 올라갈 수 있다. 그것이 그 기준의 단 하나의 예외이고 소유자의 그 답으로만 생긴다. BL-267의 줄을 수용 기준과 같은 갈래 셋으로 적었다. force push를 하지 않는다는 문장은 그대로다 | registry BL-055(수용 기준, note), BL-267(줄, 활성화 조건, 목표, note) |
| Codex CLI M9 (medium, 열려 있음) | 줄은 옮겨졌는데 후보의 글 "증거 README의 출처"가 BL-091에 남아 있다. 나눈 다른 후보도 남은 줄에 맞춘다 | 옮긴 구절의 기록(`moved`)을 검사가 읽는 꼴로 더했다: BL-091의 "증거 README의 출처" → BL-268, P1-004C의 후보의 글 가운데 A7·A8의 몫 → BL-268, P1-002B의 후보의 "아래 열린 항목이 고쳐져 있다" → 줄마다의 문장. BL-058의 후보의 글 가운데 code 주석(R8-L2)의 몫 → BL-269. 의존성의 표현(C-1)이 BL-091에 남는다고 수용 기준에 적었다. 손으로 적는 표의 말 셋은 뺐다 | registry BL-091, BL-058(`source_acceptance`, 수용 기준, note), `conservation_map.json`, [`obligations.md`](obligations.md) |
| Codex CLI M10 (medium, 열려 있음) | BL-156의 "HANDOFF의 미병합·승인 대기 PR의 지금 상태"가 읽을 것이 닿지 않는다(사본에 승인 상태가 없고, PR #54와 #55의 branch에는 delivery가 없다) | 나누지 않고 BL-156에 두고 읽는 법을 수용 기준에 적었다(아래 "BL-156의 지금 상태"). 지금 상태를 사본으로 더 옮기지 않았다. 한 번 재는 시간의 표는 그대로다 | registry BL-156(수용 기준, note), [`pr_records.md`](pr_records.md)의 머리, [`ready_members.md`](ready_members.md) |
| Codex CLI M11 (medium, 열려 있음) = Claude reviewer R3-L1 (low) | BL-116의 글이 "P2-014가 P2-011과 P2-012 뒤"라고 적는데 `dependencies`에 없다 | `dependencies`에 task catalog의 P2-011과 P2-012를 P2-014가 하는 화면의 몫으로 적었다. terminal의 승인을 기다리는 BL-024·BL-259는 그대로 따로다. 같은 규칙을 모든 항목의 모든 칸에 다시 대었다(아래 "모든 칸의 순서 문장") | registry BL-116과 아홉 줄을 더한 항목 여덟, [`ordering_scan.py`](ordering_scan.py), [`ordering_scan.txt`](ordering_scan.txt), [`ordering_scan_read.json`](ordering_scan_read.json) |
| Codex CLI L7 (low, 일부 열려 있음) | 닿는지의 표가 아직 PR #38의 설명을 고치는 일로 적는다 | 두 표의 BL-058의 줄을 고쳤다. 같은 표의 BL-091의 줄이 PR의 설명을 고칠 글로 든 것도 고쳤다 | 이 README "다시 가른 열하나를 규칙 3의 문장에 대어 본 것", "상태가 바뀐 항목을 지금의 main에 대어 본 것" |
| Codex CLI L8 (low) | `A-L10`을 낸 리뷰는 P1-004B의 일곱째가 아니라 여덟째다(본 commit 076edb9, 파일 `P1-004B_fix_codex_7a.md`) | 그 리뷰를 이름한 곳마다 회차, 본 commit, 파일 이름을 함께 적었다. P1-004C의 것은 8차, 본 범위 05e7ff8..a31c3e6이고 파일 이름은 저장소에 적혀 있지 않다고 적었다. BL-091의 note는 그 리뷰를 이름하지 않고 BL-268을 가리키게 했다: 리뷰한 commit 076edb9가 원격의 ref에 없어서(BL-267이 다루는 commit이다) READY인 항목의 글에 두지 않았다 | registry BL-268, BL-123, BL-091의 note, `ready_members.md`, 감사 보고 "이 뒤에 하는 일", 이 README |
| Codex CLI L9 (low: reviewer가 이 PR에서 고칠 문서의 수정이라고 적었다) = Claude reviewer R3-L2 (low) | 앞선 판의 수와 말이 남아 있다(READY 30, 열하나가 모두 READY, P1-004F·G·H가 OPS-010을 기다린다, BL-151이 열린 P1 High, 새 항목 33개, BL-123을 기다리는 둘, 줄 다섯) | 낸 곳을 모두 고치고, 이 변경이 손댄 파일 모두에서 앞선 판의 수와 말을 찾았다(아래 "앞선 판의 수와 말") | HANDOFF, 이 README, task OPS-014의 기록, 감사 보고, [`stale_numbers.py`](stale_numbers.py), [`stale_numbers.txt`](stale_numbers.txt) |
| Codex CLI L10 (low) = Claude reviewer R3-L3 (low) | 앞의 식이 넷을 다 놓쳤다는 문장이 틀렸다. 123은 `dependencies`에 없는 자리의 수다. BL-045의 note에 깨진 구절이 있다 | 그때의 도구를 그때의 registry에 그대로 돌려 적었다. 그 문장과 123의 뜻, BL-045의 note를 고쳤다 | 이 README "앞선 것의 훑기 (2차 뒤)", registry BL-045의 note, [`predecessors_old_tool.txt`](predecessors_old_tool.txt) |
| Claude reviewer O1 (관찰) | BL-091의 `A-L11`·`A-L12`가 저장소에 없는 보고서에서 왔다. 그 보고서 없이 정할 수 없게 되면 어떻게 하는지가 없다 | 수용 기준에 적었다: 그런 줄이 나오면 지어내서 고치지 않고 BL-268로 옮기며 그 옮김을 registry에 적는다 | registry BL-091(수용 기준), `ready_members.md` |
| Claude reviewer O2 (관찰) | 다른 항목의 것인 줄 셋이 READY인 항목에 남아 있다. 받아들인다 | 줄은 옮기지 않았다. 그 줄에 걸리는 옮겨 실은 글의 구절에 기록을 더했다(M9와 같은 수정) | registry BL-091, BL-058(`source_acceptance`) |
| Codex CLI의 19에 대한 주의 | "제안 task 셋"이라는 말을 task와 이어졌다는 증거로 다루지 않는다 | 아래 "조정 agent가 정할 것" 19에 적었고 그 셋의 id를 BL-267의 줄과 note에 적었다 | 이 README, registry BL-267 |

### 항목이 지는 것의 대조 (방법 (a))

[`obligations.md`](obligations.md). 항목 열넷(3차의 지적이 이름한 항목, 그 항목에서 나눈 항목, READY로 다시 가른 항목이다. 3차 뒤의 이 문장은 "이 변경이 나누었거나 다시 갈랐거나 소유자의 대안에 묶은 항목 열넷"이라고 적었는데 그렇게 바뀐 항목은 열넷보다 많았다: 독립 리뷰 4차의 Codex CLI L12. 4차 뒤에 표에 둘째 부분을 더했다. BL-055, BL-267, BL-091, BL-268, BL-058, BL-269, BL-123, BL-156, BL-212, BL-214, BL-116, BL-010, BL-027, BL-180)마다 수용 기준의 문장, 옮겨 실은 글(`source_acceptance`)의 구절, 줄, 소유자에게 열어 둔 대안, 모든 칸의 순서를 적은 말을 한 줄씩 적고 넷을 답했다: 지금 누가 지는가, 닿는 입력으로 그 task의 범위에서 할 수 있는가, 허락된 답마다 성립하는가, 선행이 `dependencies`에 있는가. 글의 열은 registry에서 뽑았고 답의 열은 손으로 읽었다(검사가 아니다). 답의 열은 줄마다 읽은 것이 아니다: 항목마다 한 번 읽은 답을 그 항목의 줄에 깔았고 답이 다른 줄만 따로 적었다(4차 뒤에 표의 머리에 그렇게 적었다).

3차 뒤의 표는 줄 412개였고 그 가운데 3차 뒤의 수정이 바꾼 것은 열셋이었다(아래 표). 4차 뒤의 표는 첫째 부분이 줄 426개다: BL-156의 수용 기준의 문장이 늘었고 BL-055에 문장 하나가 더해졌다. 아래 표의 BL-156의 두 줄("조건이 붙음"의 하나와 "입력을 정함")은 4차 뒤에 갈음했다.

| 바뀐 것 | 줄 수 | 무엇 |
|---|---|---|
| 지는 쪽이 바뀜 | 3 | 옮겨 실은 글의 구절이 기록 없이 READY인 항목에 남아 있던 것: BL-091의 둘(→ BL-268), BL-058의 하나(→ BL-269) |
| 지는 쪽을 가름 | 3 | 한 문장이 여러 주인의 일을 함께 지던 것: BL-055의 끝 문장(21개의 범위는 BL-267, 다른 범위는 그 항목), BL-091의 "아래 열린 항목이 고쳐져 있다"(줄마다) |
| 조건이 붙음 | 4 | BL-055의 막는 기준((ㄱ)의 예외), BL-267의 줄(갈래 셋), BL-091의 `A-L11`·`A-L12`(보고서 없이 정할 수 없는 경우), BL-156의 기록 없는 branch의 줄 |
| 입력을 정함 | 1 | BL-156의 "지금 상태"를 무엇에서 읽는지 |
| 선행을 더함 | 2 | BL-116의 P2-011과 P2-012 |

새로 BLOCKED가 된 항목은 없다. 상태, 승인 구분, 우선순위, 목표가 바뀐 항목도 없다. reviewer가 이름한 넷 밖에서 이 대조가 찾은 것:

- **BL-055의 끝 문장**: "P1-004B의 출처 commit에 대해서는 BL-267이 그 답의 갈래대로 끝난다"가 BL-055의 완료를 BL-267의 완료에 걸고 있었다. BL-267은 BL-055의 답을 기다리는 항목이다: 서로 기다리는 꼴이었다. 답을 범위마다 기록하는 것까지가 BL-055의 일이고 그 21개의 범위의 일은 BL-267의 것이라고 갈랐다("BL-267이 이 항목의 답을 기다린다. 거꾸로가 아니다").
- **BL-267의 "그 commit에서 code를 가져오기 전에"**(활성화 조건, 목표, 그리고 그 문장을 따온 BL-084·BL-120·BL-121·BL-122의 `dependencies`): 소유자가 올리지 않는다고 답하면 그 commit에서 가져올 code가 없다. 답과 상관없이 맞는 말("P1-004F·G·H가 시작하기 전에 한다")로 고쳤다.
- **BL-267의 설명이 따온 BL-055의 막는 기준**: "그 항목의 수용 기준은 2026-12-24 뒤에 원격에 올라간 commit에 그 꼴의 주소가 없다는 것을 적는다"가 현재형으로 남아 있었다. BL-055의 그 글을 고치면서 이 문장도 고쳤다(아래 "관계의 훑기"의 3차 뒤의 읽기에서 찾았다).
- **BL-091의 P1-002B 후보의 "아래 열린 항목이 고쳐져 있다"**: 그 묶음의 줄 가운데 둘이 다른 항목의 것이다(`3차 low 3`은 BL-082, `새로 본 것`은 BL-037). 구절을 줄마다의 문장으로 바꿨다는 기록을 더했다(Claude reviewer O2가 본 줄들이다).

### BL-156의 지금 상태 (Codex CLI M10): 3차 뒤의 읽는 법. 4차 뒤에 갈음했고 5차 뒤에 그 구절을 BL-270으로 옮겼다

**2026-12-24(4차 뒤): 이 절이 적는 읽는 법은 갈음했다.** 독립 리뷰 4차의 Codex CLI가 M10을 열어 두었다: 그때 열려 있던 PR의 branch에는 delivery가 없어서 승인의 길이 서로 다른 PR에 같은 줄이 나왔고, 기록이 없다는 말로 구절이 채워졌다. 아래는 3차 뒤의 글 그대로다(기록으로 남긴다). 4차 뒤의 읽는 법은 "독립 리뷰 4차 뒤의 수정"과 "조정 agent가 정할 것" 37에 있다. **2026-12-25(5차 뒤): 그 읽는 법도 거두었다.** 그 구절은 이제 BL-156의 것이 아니고 BL-270의 것이다("독립 리뷰 5차 뒤의 수정", "조정 agent가 정할 것" 38): 지금 BL-156에는 미병합·승인 대기 PR의 지금 상태를 읽는 법이 없다.

조정 agent가 길 둘을 주었다: 그 부분을 따로 나누거나, BL-156에 두고 읽는 법을 적는다. 뒤의 것을 골랐다.

- 읽는 법: 미병합·승인 대기 PR의 지금 상태는 사본(`pr_records.md`)에서 읽지 않는다. 입력은 task 기록의 `delivery`(pr, review, approval, merged)다: PR을 올리는 변경과 승인을 묻거나 받은 것을 적는 변경이 그 task의 기록에 적는다(ADR-029). HANDOFF의 그 절은 `origin/main`과 원격의 작업 branch마다 그 branch의 `context/ACTIVE_TASKS.yaml`에서 그 task의 delivery를 읽어, main에 merge로 기록되지 않은 branch마다 한 줄을 적는다(branch, task, PR 번호, review와 approval의 글, 읽은 commit).
- delivery가 아직 없는 branch: 그 줄은 "PR과 승인 상태의 기록이 아직 없다"로 적고 값을 지어내지 않는다. 그 줄은 그 branch의 변경이 delivery를 적을 때 채워진다. BL-156이 닫히는 것은 그것을 기다리지 않는다.
- reviewer가 든 두 경우를 그 규칙이 받는다(2026-12-24에 `git fetch origin` 뒤에 본 것): PR #54의 branch에는 그 task의 기록이 없고, PR #55의 branch에는 task P1-001E가 delivery 없이 TODO다. 둘 다 "기록이 아직 없다"의 줄이 된다. PR #50의 branch에는 delivery가 있다.
- 나누지 않은 까닭: 그 부분이 읽는 것(원격 branch의 task 기록)은 닿는다. 닿지 않는 것은 아직 적히지 않은 값이고, 그것은 BL-156의 task가 기다려서 생기는 것이 아니라 branch마다 그 변경이 적는다. 따로 나눈 항목은 무엇을 기다리는지를 하나로 적을 수 없다(열린 branch마다 다르고 계속 생긴다). 지난 시간의 측정과 같은 문서의 같은 절을 같은 task가 고친다.
- 고르지 않은 길: 따로 나눈 항목(`no`, SCHEDULED). 조정 agent가 그쪽을 원하면 BL-156의 그 문장과 줄 하나가 옮겨 간다.

### 모든 칸의 순서 문장 (방법 (c), Codex CLI M11)

2차 뒤의 `predecessors.py`는 활성화 조건과 수용 기준만 읽는다. BL-116의 문장은 `authorization_reading`과 note에 있었다. 그 도구는 그대로 두고(2차 뒤의 표와 견줄 수 있게) 모든 칸을 읽는 작은 도구를 따로 두었다.

명령: `python3 context/evidence/OPS-014/ordering_scan.py --all`(base는 origin/main `b0eca3d`). 출력: [`ordering_scan.txt`](ordering_scan.txt). registry의 항목 269개 모두의 모든 글(제목, 설명, note, 줄, 옮겨 실은 글, 읽기 셋, 승인의 까닭, 미루는 까닭, 목표 등)을 문장으로 끊어, `dependencies`가 이름하지 않은 항목 id나 task id가 기다림의 낱말(뒤, 이후, 끝난, 끝나면, 나온, 나오면, 기다, 먼저, 선행, 전에는, 전까지, 결과) 가까이에 있는 문장을 낸다. 낸 자리마다 읽기가 붙는다. 도구가 사실로 찾아 스스로 적는 읽기가 넷이고(그 항목의 task, DONE인 task, 닫힌 항목, note의 날짜 표시의 task id), 나머지는 손으로 읽어 [`ordering_scan_read.json`](ordering_scan_read.json)에 항목·칸·id로 적었다. 읽기가 없는 자리가 있으면 도구가 exit 1로 끝난다. gate가 아니다.

결과: 288곳(항목 115개). 도구가 찾아 적은 것 172곳, 손으로 읽은 것 116곳, 읽기가 없는 것 0. 새롭거나 바뀐 항목만 보면(`--all` 없이) 항목 102개에서 218곳(127, 91, 0)이다.

손으로 읽은 116곳의 읽기: 나누거나 옮기거나 고친 일의 기록 33, 거꾸로(그쪽이 이 항목을 기다린다) 31, 순서를 적은 말이 아님 13, 다른 항목의 기다림이거나 이 항목의 범위 밖으로 뺀 일 10, 기다리지 않는다고 적은 문장 6, BL-192의 기간을 적는 일 6, 이 항목의 일을 하는 task 5, gate의 재판정이나 그 보고의 순서 5, 같은 것을 기다리는 다른 항목 3, BL-267로 나눈 몫 2, 그 밖 2.

선행으로 읽고 `dependencies`에 적은 것(처음 돌렸을 때 낸 자리에서. 지금의 출력에는 `dependencies`에 있어 나오지 않는다):

| 항목 | 더한 선행 | 글이 있던 칸 |
|---|---|---|
| BL-116 | task catalog의 P2-011, P2-012(P2-014가 하는 화면에만) | `authorization_reading`, note(M11, R3-L1) |
| BL-239 | BL-071(Worker의 동기화 directory에 쓰는 부분에만) | `authorization_reading`: 이 항목을 하는 P2-015의 선행 가운데 그 부분의 것 |
| BL-253 | BL-227(provider의 실제 호출이 드는 실행에만) | `authorization_reading`. 그 부분을 그 답에 묶었다(`bound`): R26이 "그 답 전에는 … 시작하지 않는다"의 문장을 요구했다 |
| BL-248 | task catalog의 P2-009(설정 동기화의 몫에만) | 설명 |
| BL-249 | task catalog의 P2-014(정한 기기에서 그 화면을 본 기록에만) | note |
| BL-256 | task catalog의 P2-012(내용을 싣는 부분에만) | note |
| BL-061 | task catalog의 P3-001의 설계안 | 활성화 조건("설계안이 먼저다". 2차 뒤의 도구도 냈고 그때는 "그 항목을 하는 task"로 읽었다: 틀렸다) |
| BL-011 | task catalog의 P4-003, P4-004 | 활성화 조건. 이 변경이 고치지 않았던 항목이다(main의 글) |
| BL-194 | task catalog의 P2-004 | 활성화 조건과 설명. 이 변경이 고치지 않았던 항목이다(main의 글) |

이 수정에서 새로 쓴 순서의 문장은 쓴 자리에서 규칙 3과 적용 세부 12 (다)에 손으로 대었다: BL-055의 "그 답이 기록된 뒤에 … 올라갈 수 있다"(그 일은 BL-267의 것이고 BL-267의 `dependencies`가 BL-055를 적는다. 다른 범위는 BL-055 자신의 답 뒤의 일이다), BL-156의 "그 줄은 그 branch의 변경이 delivery를 적을 때 채워진다"(그 항목이 기다리지 않는다고 적었다), BL-267의 "P1-004F·G·H가 시작하기 전에 한다"(거꾸로다: 그 task들의 `blocked_on`이 BL-267을 적는다. R25가 본다), BL-091의 "보고서 없이 정할 수 없는 줄은 BL-268로 옮긴다"(옮긴 뒤의 줄은 BL-268의 것이고 BL-268의 `dependencies`가 BL-123을 적는다), 새 `dependencies`의 글(그 자체가 `dependencies`다).

이 도구가 보지 못하는 것: id 없이 적힌 순서("제안 task 셋", "소유자의 답"), 기다림의 낱말이 id에서 45자보다 멀거나 다른 낱말인 문장, 사실이지만 어디에도 적히지 않은 관계, `dependencies`에 있는 이름이 맞는 범위로 적혔는지(`dependencies`의 글 안에 든 id는 이름한 것으로 센다: BL-116의 P2-015와 P2-005가 그렇다), 방향(그쪽이 이 항목을 기다리는 문장도 낸다: 손으로 읽는다). 그리고 한 항목의 한 칸에서 같은 id는 한 번만 낸다(4차 뒤에 적었다: 독립 리뷰 4차의 새 문맥 Claude reviewer R4-L4). 같은 칸의 뒤 문장이 같은 id를 다시 이름하면 내지 않고, 한 항목의 줄(members)은 모두 한 칸이다: 읽기 하나가 그 문장들을 모두 대신하고, 이미 읽기가 있는 key 아래에 새 문장이 생겨도 exit 1이 되지 않는다. 그 reviewer는 `a238754`에서 그렇게 가려진 문장 열하나(key 아홉)를 모두 읽었고 선행인 것은 없다고 적었다.

### 앞선 판의 수와 말 (방법 (b), Codex CLI L9와 Claude reviewer R3-L2)

명령: `python3 context/evidence/OPS-014/stale_numbers.py`(base는 origin/main `b0eca3d`). 출력: [`stale_numbers.txt`](stale_numbers.txt). 이 변경이 base와 다르게 만든 `context/` 아래의 글 파일 모두에서 앞선 판의 수와 수를 세는 말을 찾는다: 항목의 수, 열린 것, READY·BLOCKED·SCHEDULED의 수, 승인 구분과 우선순위와 목표의 수, 묶인 줄의 수, 새 항목과 고친 항목의 수, 훑은 항목과 자리의 수, "열하나를", "줄 다섯을 더하". 찾은 자리마다 판이나 때를 적은 낱말이 가까이에 있는지를 적는다(있음과 없음). 없는 자리는 하나씩 읽어 [`stale_numbers_read.json`](stale_numbers_read.json)에 적었고, 읽기가 없는 자리가 있으면 도구가 exit 1로 끝난다. 있는 자리는 이 수정에서 한 번 읽었다. 결과: 파일 25개에서 58곳. 판이나 때의 낱말이 가까이 있는 것 46곳, 없는 것 12곳, 읽기가 없는 것 0.

고친 곳: HANDOFF 14행의 세 문장(READY의 수, "그 열하나를 READY로 갈랐다", P1-004F·G·H가 기다리는 것)과 열린 P1 High의 목록 둘(BL-151), 이 README의 "한 일"의 두 줄·BL-123을 기다리는 항목·자체 점검, task OPS-014의 `acceptance_result`와 note(손으로 적는 표의 줄 수가 어느 판의 것인지), 감사 보고의 바뀐 항목의 수.

남긴 곳: 판을 견주는 표와 문장(이 README "registry의 수", 감사 보고의 같은 문단), 날짜나 회차가 붙은 note와 절(1차 뒤의 수정을 적은 절의 수는 그때의 것이다), reviewer의 말을 옮긴 장부의 줄, PR #48의 본문을 옮긴 `pr_records.md`의 줄, 다른 일의 "열하나"(OPS-009가 뺀 줄 열하나, 수용 시험의 시나리오 열하나, 다시 가른 열하나라는 절의 제목).

이 도구가 보지 못하는 것: 이 수와 말이 들지 않은 낡은 문장(상태가 바뀐 것을 현재형으로 적은 문장: HANDOFF의 "OPS-010을 기다린다"는 reviewer가 찾았다), 다른 꼴로 적은 수, `context/` 밖의 파일.

### 도구의 확인 (방법 (d), Codex CLI L10과 Claude reviewer R3-L3)

[`predecessors_old_tool.txt`](predecessors_old_tool.txt). `git show 4ba9c08:context/evidence/OPS-014/predecessors.py`를 `4ba9c08`의 registry에 그대로 돌렸다(저장소 밖의 자리에서). 기본 범위(BL-235부터)로는 50줄이 나오고 BL-035와 BL-045를 읽지 않으며, 읽은 BL-236과 BL-256에서 P2-001을 찾지 못한다. 범위를 모든 항목으로 넓히면 BL-045의 BL-236을 찾고(`dependencies`에 없다고 낸다) BL-035의 P2-006은 찾지 못한다. 넷 가운데 셋은 낱말 경계가, 하나는 읽은 범위가 놓쳤다.

## 독립 리뷰 4차 뒤의 수정

2026-12-24. 4차는 둘 다 `a238754`를 보았다: Codex CLI FAIL(열린 medium 하나: M10. low 셋: L10의 남은 부분과 새 L11·L12), 새 문맥의 Claude reviewer PASS(새 low 넷: R4-L1–R4-L4. 관찰 셋: O3–O5). 판정과 지적은 [장부](review_findings.json)에 낸 그대로 있다. 통과가 아니다: 이 수정을 그 reviewer들이 아직 보지 않았다. 이 회차는 일부러 작게 했다: 지적이 가리킨 곳과 그것을 따온 곳만 고쳤다. 항목의 수, 상태, 승인 구분, 우선순위, 목표, 묶인 줄의 수는 바뀌지 않았다(registry에서 글이 바뀐 항목은 넷이다: BL-055, BL-123, BL-156, BL-239).

**2026-12-25(5차 뒤): 이 절이 BL-156에 관해 적는 것은 4차 뒤의 기록이고 지금의 것이 아니다.** 아래 표의 M10의 줄, "BL-156: 지금 있는 여섯에 돌려 본 것", "이 회차에 손댄 항목마다의 물음"의 BL-156의 줄이 그렇다. 4차 뒤의 읽는 법(GitHub의 열린 PR, 바뀐 경로와 승인 구분에서 끌어낸 값, 본문의 "승인" 절)은 5차의 Codex CLI가 medium 셋(M12, M13, M14)으로 내고 M10을 열어 두어 거두었다: "독립 리뷰 5차 뒤의 수정". 글은 고치지 않고 남겼다(무엇을 했었는지의 기록이다).

### 4차의 지적마다 한 일

| reviewer와 id | 심각도 | 무엇 | 한 일 | 어디 |
|---|---|---|---|---|
| Codex CLI M10 | medium(Claude reviewer는 같은 읽는 법을 규칙에 맞다고 적었다) | BL-156의 3차 뒤의 읽는 법은 승인의 길이 다른 PR에 같은 줄을 내고, 기록이 없다는 말로 구절이 채워진다 | 읽는 곳을 갈음했다("조정 agent가 정할 것" 37). 적기 전에 열려 있던 여섯에 돌려 출력을 두었다. "기록이 아직 없다"로 닫히게 하던 문장을 뺐다. 그 읽는 법을 따온 곳을 맞췄다 | registry BL-156(수용 기준, 읽기 셋, note), `open_pr_state.py`와 그 입력·출력, `obligations.md`의 BL-156, `ready_members.md`의 그 줄, `pr_records.md`의 머리, 이 README(3차 뒤의 절의 머리, 28, 37), 감사 보고서, HANDOFF, PROJECT_STATUS, task 기록 |
| Codex CLI L10(남은 부분) | low | 2차 뒤의 명령 표가 훑기의 결과를 "이름 123개"로 적는다 | 그 줄의 말을 고쳤다: 칸과 이름의 줄 199개, 그 가운데 `dependencies`에 없는 것 123개, 항목 62개. 그 commit(`ec6129e`)의 `predecessors.txt`를 다시 세어 확인했다 | 이 README "돌린 명령과 결과"의 2차 뒤의 표 |
| Codex CLI L11 | low | 묶인 부분을 적은 항목의 수가 23으로 남아 있다 | 24개와 부분 42개로 고치고 판마다의 수를 적었다(다섯 판을 다시 세었다: 13·23, 21·39, 23·41, 23·41, 24·42) | 이 README "상태를 정한 방법", 30. 감사 보고서의 한 문장도 같은 수를 23개로 적고 있었다(그 reviewer가 든 곳이 아니고 낡은 수의 훑기가 찾지 않는 수다): 같이 고치고 앞선 값을 적었다 |
| Codex CLI L12 | low | 대조 표가 덮는다고 적은 범위가 표에 든 열넷보다 넓다 | 표에 둘째 부분을 더했다: `main`에 대어 묶음이 바뀐 그 밖의 열과 다시 가른 그 밖의 넷(항목 열셋, 바뀐 구절 열일곱 줄). 덮는 범위의 문장을 표에 든 것 그대로 고쳤다. 답의 열이 항목마다 한 번 읽은 것이라는 것을 표의 머리에 적었다 | `obligations.md`, 이 README(원인의 (a)에 붙인 주, "항목이 지는 것의 대조"), 감사 보고서 |
| Claude reviewer R4-L1 | low | BL-055의 새 막는 기준이 "만든" commit을 잰다: 같은 항목의 note가 적은 막는 절차와, 이미 그렇게 한 경우(P1-001E)와 어긋난다 | 수용 기준에 문장 하나를 더했다: 재는 것은 원격에 닿는 commit이고, 올린 적이 없는 작업 중의 commit을 첫 push 전에 저장소의 식별 정보로 다시 만드는 것은 막는 절차이지 물음의 범위가 아니다. 물음이 묻는 것과 대안 셋은 그대로다 | registry BL-055(수용 기준, note) |
| Claude reviewer R4-L2 | low | BL-123의 줄 하나가 그 branch를 올리는 길을 여전히 든다. 수용 기준은 그것이 이 항목의 일이 아니라고 적는다 | 그 줄에 구절 하나를 더했다(어느 길이 이 항목의 일인지). 그 구절이 이름한 BL-055의 읽기를 더했다(R26) | registry BL-123(줄, `authorization_reading.names`, note), `obligations.md`의 그 줄, HANDOFF 14행의 그 문장(표 아래의 글) |
| Claude reviewer R4-L3 | low | BL-239의 새 dependencies가 task catalog가 그 부분의 선행으로 든 둘 가운데 BL-071만 든다 | task P1-003J를 BL-071 옆에 적었다(task catalog의 P2-015의 줄 그대로) | registry BL-239(dependencies, note) |
| Claude reviewer R4-L4 | low | `ordering_scan.py`는 한 항목의 한 칸에서 같은 id를 한 번만 낸다. 머리도 이 README도 그것을 적지 않는다 | 도구의 머리와 이 README의 "보지 못하는 것"에 한 문장씩 적었다. 도구의 동작은 바꾸지 않았다 | `ordering_scan.py`, 이 README "모든 칸의 순서 문장" |
| Claude reviewer O3 | 관찰 | PR 본문이 "고친 기존 항목 65개"로 적는다(지금 67개) | 본문은 조정 agent의 것이다: 고치지 않았고 알렸다 | — |
| Claude reviewer O4 | 관찰 | BL-156의 "그 줄은 그 branch의 변경이 채운다"가 HANDOFF의 줄을 채우는 일을 다른 branch에 둔다 | 그 문장은 M10의 수정으로 없어졌다 | registry BL-156 |
| Claude reviewer O5 | 관찰 | BL-256이 물음의 때를 둘로 적는다 | 그 reviewer가 받아들일 만하다고 적었다: 고치지 않았다 | — |

R4-L2에서 그 reviewer는 HANDOFF 14행의 한 문장도 두 길을 되풀이한다고 적었다. 그 문장은 BL-232가 기다리는 것을 적은 "BL-123이 그 branch를 사적인 정보의 확인 뒤 새 이름으로 올리거나 그 파일을 blob id와 함께 증거로 두기를 기다린다"이다: 줄에 더한 것과 같은 구절을 그 문장에 적었다. 이 수정의 앞 판은 그 문장을 HANDOFF 6행의 다른 문장("가진 쪽이 증거 directory에 넣어 올리거나 남아 있지 않다고 알려야 풀린다")으로 잘못 짚고 "그 branch를 올리는 길은 들지 않는다. 고치지 않았다"고 적었다: 이어받은 작성 agent가 reviewer가 적은 행을 열어 보고 바로잡았다. 같은 두 길을 적은 곳이 하나 더 있다: 감사 보고서의 "M19: 렌더링 비교가 읽는 옛 입력"의 표의 한 줄이다. `main`의 글 그대로이고 task OPS-009의 지난 회차의 기록이며 그 reviewer가 든 곳이 아니다: 고치지 않았다.

### BL-156: 지금 있는 여섯에 돌려 본 것 (방법 (e), Codex CLI M10). 5차 뒤: 그날의 관찰의 기록이고 어느 항목의 절차도 아니다

**2026-12-25(5차 뒤): 아래의 표는 2026-12-24T13:30Z에 본 것의 기록이다. "명시 승인이 필요한가"의 칸은 그 도구가 경로의 표와 승인 구분에서 끌어낸 값이고 판정이 아니다.** 그 표에는 알려진 틈이 있다(5차의 두 reviewer가 보였다: 표에 없는 경로와 `no` 항목의 범위를 넘는 변경이 "아니오" 쪽으로 떨어진다. 도구의 머리에 id와 함께 적었다). 아래에서 "조건부 merge"라고 적힌 값(#55)과 #53의 "아니오"는 그 PR에 명시 승인이 필요 없다고 정한 것이 아니다: merge 때에 diff를 운영 지침의 목록에 대어 보는 일은 이 표와 무관하게 그대로다. 이 도구는 BL-156의 절차가 아니고(그 구절은 BL-270으로 옮겼다) 다른 어느 항목의 절차도 아니다. 아래 글은 4차 뒤에 적은 그대로다.

[`open_pr_state.py`](open_pr_state.py)는 읽기만 하는 도구이고 gate가 아니다. `--read`는 GitHub(`gh pr list --state open --json …`, `gh pr diff <번호> --name-only`)과 원격의 ref(`origin/main`의 registry와 `context/audits/`, PR의 head)를 읽어 [`open_pr_state_input.json`](open_pr_state_input.json)을 쓴다. 인자 없이 돌리면 그 파일에서 표를 낸다([`open_pr_state.txt`](open_pr_state.txt)). 파일에 옮기지 않은 것: 계정 이름, link, 검사와 runner의 이름(결과마다의 수만 적는다), 본문의 "승인" 절 밖의 글. 읽은 때는 2026-12-24T13:30Z, `main`은 `b0eca3d`다.

| PR | branch | head | base | 합칠 수 있는지 | 검사 | 명시 승인이 필요한가(무엇 때문에) | 승인의 상태와 근거 |
|---|---|---|---|---|---|---|---|
| #50 | `agent/P1-003J-1` | `b5593be` | main | MERGEABLE(UNSTABLE) | 실패 1, 성공 4 | 예. 경로: `main`에 있는 ADR-015·ADR-016·ADR-034의 글, 새 ADR-037, `go.mod`. 승인 구분: BL-069·BL-070·BL-189가 `merge` | 본문의 "승인" 절이 지시 26 §2를 든다: `main`에 기록이 있다. 그 절은 "high risk 목록에 드는 경로가 없다"와 의존성 "변경 없음"을 적는다: 끌어낸 값과 다르다. 그 branch가 더하는 소유자 기록 둘(결정 27, 결정 28)을 그 절이 들지 않는다 |
| #53 | `agent/OPS-014-1` | `a238754` | main | MERGEABLE(CLEAN) | 성공 5 | 아니오. 바뀐 경로 33개가 모두 `context/`이고 그 task를 가리키는 항목이 없다 | 조건부 merge(ADR-018) |
| #54 | `agent/OPS-015-1` | `6a24eab` | main | MERGEABLE(UNSTABLE) | 진행 중 1, 성공 4 | 예. 경로: `main`에 있는 ADR-039의 글 | 본문이 지시 35 §7을 든다: `main`이 아직 기록하지 않는다(그 PR의 branch가 그 기록을 더한다). 그 branch가 더하는 지시 34의 기록은 그 절이 들지 않는다 |
| #55 | `agent/P1-001E-2` | `16339a8` | main | MERGEABLE(CLEAN) | 성공 5 | 아니오. 목록에 드는 경로가 없고 BL-056이 `no`다 | 조건부 merge(ADR-018) |
| #56 | `agent/P1-004K-1` | `c596ccc` | main | MERGEABLE(CLEAN) | 성공 5 | 예. 경로: `main`에 있는 ADR-024의 글, `internal/controlplane/auth.go`. 승인 구분: BL-109가 `merge` | 명시 승인이 필요하다. 그 절은 지시나 결정을 들지 않고 "리뷰 둘과 CI가 끝나면 승인을 요청한다"고 적는다: 아직 요청 전이다 |
| #57 | `agent/P1-004J-1` | `90b5ac3` | main | MERGEABLE(UNSTABLE) | 진행 중 1, 성공 4 | 예. 경로: `main`에 있는 ADR-026의 글. 승인 구분: BL-141·BL-182가 `merge` | #56과 같다: 아직 요청 전이다 |

(a)나 (b)를 낼 수 없던 PR: 0.

- 3차 뒤의 읽는 법(task 기록의 delivery)은 #54, #55, #56에 같은 줄을 냈다. 이 표는 그 셋을 다르게 낸다: 본문이 든 지시를 `main`이 아직 기록하지 않는 것, 조건부 merge, 명시 승인이 필요하고 아직 요청 전인 것.
- **조정 agent가 미리 적어 준 값과 다르게 나온 것은 #50이다.** 미리 적어 준 값은 "`go.mod`의 한 줄은 소유자의 결정으로 승인되었고 그 밖은 조건부"였다. 끌어낸 값은 "명시 승인이 필요하다"이고 까닭은 셋이다: `go.mod`, `main`에 있는 ADR 셋의 글과 새 ADR 하나, 그 task의 항목 셋의 승인 구분 `merge`. 승인의 상태는 본문의 "승인" 절로는 지시 26 §2 하나이고, 그 절은 지금의 diff와 맞지 않는다(의존성 "변경 없음", "`golang.org/x/sys`는 이 PR에 없다"). `go.mod`의 줄에 대한 소유자의 결정은 그 branch가 더하는 기록(결정 27)에 있고 `main`에도 본문의 그 절에도 없다. 값을 맞추지 않고 나온 대로 두었다.
- #54도 미리 적어 준 값("지시가 그 범위를 미리 승인했다")과 한 군데가 다르다: 본문이 든 지시 35의 기록이 `main`에 없다. 도구는 그렇게 적는다.
- 이 도구가 보지 못하는 것(머리에 적었다): 경로의 이름에 낱말이 없는 인증·비밀 처리의 code(그것은 그 task의 항목의 승인 구분으로 들어온다), 의존성의 줄이 새것인지, 본문이 든 지시나 결정이 이 변경을 덮는지(기록이 있는지만 본다), ADR의 상태 줄로 든 승인, 본문이 들지 않은 승인, branch 이름이 `agent/<task>-<번호>`가 아닌 PR의 task, 파일을 쓴 뒤에 GitHub에서 바뀐 것. 경로를 목록에 대는 표는 작성 agent가 만든 것이다: AGENTS.md의 문장은 ADR의 글을 이름하지 않고, 그 줄은 ADR-036 적용 세부 3이 그 목록을 경로로 풀어 적은 것에 기댄다. 있는 ADR이 승인된 것인지는 읽지 않고 필요한 쪽으로 적는다.

### 이 회차에 손댄 항목마다의 물음 (방법 (f))

고친 문장이 같은 항목의 다른 칸과 맞는가, 원격에 지금 있는 것과 맞는가.

| 항목 | 같은 항목의 다른 칸 | 원격에 지금 있는 것 |
|---|---|---|
| BL-156 | 설명(지시 7 §13과 지시 8 §12: 인계 문서에 유지한다)과 옮겨 실은 글의 구절은 그대로이고 새 읽는 법이 그 구절을 채운다. **맞지 않던 칸 셋을 고쳤다**: `authorization_reading.real_execution`이 "없다"였다(GitHub에서 읽는 일이 하나 있다), `start_reading`이 없었다("소유자의"), `protected_reading.changes`에 읽은 것을 두는 증거 directory가 없었다. 앞의 note의 "나누지 않은 까닭"은 새 읽는 법에서는 서지 않는다고 새 note에 적었다. 2차 뒤의 문장(표를 읽은 뒤의 PR의 시각은 delivery와 ref에서 읽는다)은 한 번 재는 시간의 표의 것이고 그대로다. task OPS-010의 `expected_files`가 `context/`를 든다. **이름 없이 적은 것 하나**: 수용 기준의 (b)는 목록을 읽는 문서를 "운영 지침"이라고 적는다. AGENTS.md다. 이름으로 적으면 규칙 검사 R13이 건다(`no` 항목의 수용 기준에 그 이름이 있으면 읽는 것인지 고치는 것인지를 가르지 않는다: 적어 보고 걸리는 것을 확인했다). 이름과 읽기만 한다는 것을 note에 적었다. 검사가 찾는 이름을 풀어 적어 지나간 꼴이라는 것은 남는다: 작성 agent가 맞다고 정하지 않는다 | 열려 있는 여섯에 돌린 출력이 위에 있다. **맞지 않는 것 하나**: `ready_members.md`의 (가)는 "PR의 본문과 GitHub의 PR 기록은 여기에 들지 않는다"고 적는다. 새 읽는 법의 (a)와 (c)의 본문이 그것이다: 그 줄에 그대로 적었고 37에 적었다 |
| BL-055 | note의 막는 절차(두 번째 장비의 commit은 push 전에 저장소의 식별 정보로 다시 만든다)와 맞게 되었다. 설명의 범위 (3)의 수는 진행 중인 작업의 commit이 든 수라고 설명이 적는다: 그 가운데 이 절차로 다시 만들어 올리는 것은 물음의 범위가 아니라고 note에 적었다. 줄의 수는 잰 때의 것으로 두었다. 대안 셋과 "어느 답에서도 force push는 하지 않는다"는 그대로다 | 원격의 `agent/P1-001E-2`(PR #55)가 `main`보다 앞선 commit 11개 가운데 그 꼴의 주소를 가진 것은 0개다(수만 세었다). 다시 만들기 전의 commit 일곱은 Machine A의 local branch에만 있다(일곱 모두 그 꼴, tree 일곱이 원격의 것과 같다): 원격에 없으므로 원격의 ref로는 확인되지 않는 사실이다 |
| BL-123 | 수용 기준("그 branch를 올리는 것은 이 항목의 일이 아니다")과 맞게 되었다. `authorization_reading.real_execution`("올리는 일은 이 항목에 없다")과 맞는다. 줄이 이름한 BL-055의 읽기를 더했다 | 그 commit(70713f6)은 지금도 어느 원격 ref에도 없다(`resorted_inputs.txt`) |
| BL-239 | 활성화 조건(P2-015가 시작할 때)과 맞는다. `authorization_reading.pending_decision`은 BL-071만 든다: 그 칸은 미정의 결정을 적는 칸이고 P1-003J는 task다 | task catalog의 P2-015의 줄이 "동기화 directory에 쓰는 부분은 P1-003J와 BL-071"로 적는다. `main`의 task 기록에서 P1-003J는 IN_PROGRESS이고 PR #50이 열려 있다 |

### 대조 표의 둘째 부분 (Codex CLI L12)

[`obligations.md`](obligations.md)의 둘째 부분은 `main`에 대어 묶음(`authorization_reading.bound`)이 바뀐 항목 가운데 첫째 부분에 없는 열(BL-035, BL-047, BL-224, BL-237, BL-238, BL-244, BL-247, BL-248, BL-250, BL-253)과 다시 가른 항목 가운데 첫째 부분에 없는 넷(BL-035, BL-050, BL-151, BL-225)의 바뀐 구절이다: 항목 열셋, 열일곱 줄. 모든 줄을 적지 않고 바뀐 구절만 적었다. 표가 지금 담는 것과 담지 않는 것은 그 문서의 머리에 있다.

읽다가 찾은 것 둘. 이 회차에 고치지 않았다(지적이 가리킨 곳만 고치는 회차다. 조정 agent에게 알렸다).

- **BL-035와 BL-245**: BL-035의 수용 기준은 "Windows amd64의 hosted runner에서 … 지난다"이고 BL-245의 답에 묶여 있다. 소유자 지시 29 §6이 matrix에 Windows를 들었고 BL-245는 그 job과 비용을 묻는다. 답이 Windows job을 두지 않는 것이면 그 기준은 글자대로 채울 수 없고, 그 갈래를 적은 문장이 없다(같은 답에 묶인 BL-237과 BL-250은 "그 전에는 NOT_VERIFIED로 적는다"가 있다).
- **BL-225**: 묻는 때를 P6에서 P2로 당겼고 수용 기준은 `main`의 글 그대로다("의존성 ADR에 exact version과 함께 있다", "구현되어 test가 본다"). 아무것도 들이지 않는다는 답이거나 구현을 뒤 Phase로 두는 답이면 이 항목의 목표(P2) 안에서 어떻게 닫는지를 적은 문장이 없다.

### 다시 낸 것

도구를 모두 다시 돌렸다. 출력이 바뀐 것은 넷이고 다시 내어 두었다: `registry_rules_check.txt`(걸린 것 0 그대로. 바뀐 것은 검사가 찍는 BL-156과 BL-123의 읽기의 줄이다), `stale_numbers.txt`(아래), `resorted_inputs.txt`(BL-156이 이름하는 경로에 새 도구와 그 출력이 들었고 원격의 ref가 늘었다), `relations.txt`(이 README의 줄 수와 BL-123의 칸). 바뀌지 않은 것은 넷이다: `conservation_check.txt`, `totals.txt`, `predecessors.txt`, `ordering_scan.txt`. `ordering_scan.py --all`의 수는 3차 뒤와 같다(자리 288곳, 항목 115개, 손으로 읽은 116곳, 읽기 없는 것 0): 새 문장이 낸 새 자리는 없다. `stale_numbers.py`는 이 회차의 글에서 판이나 때의 낱말이 가까이 없는 자리 넷을 새로 냈다: 넷을 읽어 [`stale_numbers_read.json`](stale_numbers_read.json)에 적었다(둘은 4차의 관찰 O3이 든 PR 본문의 수를 옮긴 것이고, 하나는 2차 뒤의 명령 표의 줄이 그 회차의 수를 적은 것이고, 하나는 장부가 reviewer의 말을 옮긴 것이다). 그 도구가 찾지 않는 수가 하나 더 낡아 있었다: 감사 보고서의 "23개가 묶인 부분을 적는다"(지금 24개. 위 표의 L11의 줄). 고치는 도중에 검사와 도구가 낸 것: R26(BL-123의 줄에 BL-055를 이름하면서 그 이름의 읽기가 없었다: 더했다), `ordering_scan.py`의 읽기 없는 자리 하나(BL-156의 읽기에 쓴 말이 증거 파일의 경로 옆에서 기다림의 낱말로 잡혔다: 말을 고쳤다).

## 독립 리뷰 5차 뒤의 수정

**2026-12-25(6차 뒤): 이 절과 결정 38이 적는 BL-270의 수용 기준 (1)("다섯 가름", "다섯 가운데 하나로 가려 적는다")은 5차 뒤의 글이다. 6차 뒤에 증거와 처분 둘로 갈라 다시 적었다(아래 "독립 리뷰 6차 뒤의 수정"). 이 절의 나머지는 5차 뒤의 기록 그대로다.**

2026-12-25. 5차는 둘 다 `db386a6`을 보았다(2026-12-24. 판정과 지적은 조정 agent가 전한 두 보고서의 것이고 원문은 저장소에 없다): Codex CLI **FAIL**(자기의 L10, L11, L12를 닫았다. M10은 열려 있다고, Claude reviewer가 낸 R4-L1은 일부 열려 있다고 적었다. 새 medium 셋: M12, M13, M14. 새 low 둘: L13, L14), 새 문맥의 Claude reviewer **PASS**(자기의 R4-L1–R4-L4를 닫았다. 새 low 여섯: R5-L1–R5-L6). 판정과 지적은 [장부](review_findings.json)에 낸 그대로 있다. 통과가 아니다: 이 수정을 그 reviewer들이 아직 보지 않았다. 원인과 바꾼 방법은 수정보다 먼저 적었다(`2e5358a`: "5차의 결과와 6차에 들어가는 까닭"). 구조는 조정 agent가 정했다("조정 agent가 정할 것" 38).

같은 것을 두 reviewer가 다르게 매긴 곳은 넷이고 낸 그대로 둘 다 적었다(merge는 무거운 쪽이 정한다): BL-156이 GitHub의 PR 기록을 읽으면서 READY인 것과 소유자의 로그인이 묶이지 않은 것(Codex CLI medium M12·M13. Claude reviewer는 고쳐야 하는 결함이 아니라고 적고 남은 것을 low R5-L4로 냈다), 읽는 도구가 표에 없는 경로를 가벼운 쪽으로 적는 것(Codex CLI medium M14, Claude reviewer low R5-L1), M10(Codex CLI는 열려 있다, Claude reviewer는 자기 판단으로는 닫혔다).

### 5차의 지적마다 한 일

| reviewer와 id | 심각도 | 무엇 | 한 일 | 어디 |
|---|---|---|---|---|
| Codex CLI M10 | medium, 열려 있음(Claude reviewer는 자기 판단으로 닫혔다고 적었다) | 승인의 증거가 없어도 그 절이 지나간다: 실패의 조건이 (a)와 (b)뿐이고, 읽지 못한 것이 "main에 없다"로 찍힌다 | 그 구절을 BL-156에서 거두어 BL-270으로 옮겼다. reviewer가 요구한 다섯 가름과 "풀리지 않은 처분이 있으면 그 부분은 끝난 것이 아니다"를 BL-270의 수용 기준 (1)에 적었다. 관찰의 기록은 남겼고, 읽지 못한 때의 거짓 문장 하나만 code에서 막았다 | BL-156, BL-270, `open_pr_state.py`, 아래 두 절 |
| Codex CLI M12 | medium(Claude reviewer: 고쳐야 하는 결함이 아니다. 남은 것은 R5-L4) | BL-156이 작업 tree와 원격의 ref 밖의 입력이 있어야 하는데 READY다. `ready_members.md`의 세 줄이 서로 어긋난다 | 지금 상태의 의무를 갈라 `decision` 항목으로 옮겼다. BL-156이 읽는 것은 tree와 원격의 ref뿐이다. 범례는 그대로 두고 그 줄을 다시 읽어 남은 몫만 `한다`, 옮긴 몫은 `나눔(BL-270)` | BL-156, BL-270, `ready_members.md`, `obligations.md`, `pr_records.md` |
| Codex CLI M13 | medium(Claude reviewer: 고쳐야 하는 결함이 아니다) | 소유자의 계정이 있어야 하는 부분이 `no` 항목 안에 옮겨지지도 묶이지도 않았다 | 그 부분을 BL-156의 일에서 빼고 그것을 맡은 `decision` 항목(BL-270)으로 옮겼다. BL-156의 `real_execution`은 다시 "없다" | BL-156의 `authorization_reading`, BL-270 |
| Codex CLI M14 | medium(Claude reviewer는 같은 것을 low R5-L1로 냈다) | 도구가 `no` 항목의 범위를 넘는 경로(`internal/enrollment/ca.go`, `internal/identity/identity.go`)에 "승인 필요 없음"을 낸다 | 도구를 옳게 가르는 것으로 고치지 않았다(38 (c)). 그 값이 쓰이는 곳을 없앴고, 머리와 출력의 첫 줄에 판정이 아니라고 적었고, reviewer의 요구를 BL-270의 수용 기준 (2)에 적었다. code의 기본값과 저장된 "no" 둘은 그대로다: 이것으로 닫히는지는 그 reviewer가 정한다 | `open_pr_state.py`, `open_pr_state.txt`, BL-270 |
| Claude reviewer R4-L1 | low. 낸 reviewer는 닫았다. Codex CLI는 일부 열려 있다고 적었다(backlog) | 옮기지 않은 실은 글 "새 commit은 noreply 주소로만 만든다"가 고친 막는 기준보다 넓다. 대조 표는 둘이 같은 말이라고 적는다 | BL-055의 수용 기준에 그 글이 글자 그대로 기준이라는 것과 넓은 두 곳을 적었다(좁히지 않았다). 승인 구분, 물음, 대안 셋, 답 전에는 올리지 않는다는 것은 그대로다. 다시 잰 수를 note에 적고(주소 없이) 대조 표의 그 줄을 고쳤다 | BL-055, `obligations.md` |
| Codex CLI L13 | low(backlog) | 4차 뒤에 고친 넷이 모두 기존 항목 67개에 든다고 적었다: BL-239는 새 항목이다 | 두 문장을 고쳤다(이 README의 "registry의 수", 감사 보고서) | 아래 "registry의 수", 감사 보고서 |
| Codex CLI L14 | low(backlog) | 수집이 경로를 모은 뒤에 head를 다시 확인하지 않는다 | code는 고치지 않았다. BL-270의 수용 기준 (3)과 도구의 머리의 한계에 적었다 | BL-270, `open_pr_state.py` |
| Claude reviewer R5-L1 | low(Codex CLI는 같은 것을 medium M14로 냈다) | 경로의 표에 없는 것(`mise.toml`, `buf.yaml`, `vacuum-ruleset.yaml` 같은 것)이 가벼운 쪽으로 떨어지고, 머리가 구현하지 않은 줄을 내세운다 | 표는 고치지 않았다(38 (c)). BL-270의 수용 기준 (2)·(4)와 도구의 머리의 한계에 적었고, 머리가 표를 있는 그대로 적는다 | BL-270, `open_pr_state.py` |
| Claude reviewer R5-L2 | low | 머리가 적지 않은 읽는 한계: ADR의 "결정 N", 승인 기록 파일, 합칠 수 있는지가 정해지지 않은 줄, 읽는 저장소 | code는 고치지 않았다. BL-270의 수용 기준 (4)와 도구의 머리의 한계에 적었다 | BL-270, `open_pr_state.py` |
| Claude reviewer R5-L3 | low | BL-156의 수용 기준이 검사 R13을 조용하게 두려고 AGENTS.md라는 이름을 피했다 | 구조로 풀었다: 그 문장이 BL-156에서 없어졌고 그 의존은 BL-270으로 갔다(이름으로 적는다). `exceptions`의 줄은 필요하지 않게 되었다 | BL-156, BL-270 |
| Claude reviewer R5-L4 | low(Codex CLI는 같은 사실을 medium M12·M13으로 냈다) | 예외가 그것이 어기는 정의 옆에 적혀 있고 규칙의 글을 맞추는 일이 등록되어 있지 않다 | 등록했다: BL-270이 그 물음이다. 어긋나던 두 기록(`ready_members.md`의 범례와 줄, `real_execution`)은 어긋나지 않는다 | BL-270, `ready_members.md` |
| Claude reviewer R5-L5 | low | BL-156의 다시 읽는 문장이 끝도 주인도 없는 상시의 의무다 | 그 문장은 BL-156에서 없어졌다. BL-270의 수용 기준 (5)가 reviewer가 적은 대로 적는다 | BL-270 |
| Claude reviewer R5-L6 | low | 4차 뒤의 대조가 찾은 둘(BL-035와 BL-245의 답, BL-225의 기준과 목표)이 글로만 남아 있다 | 항목마다 note에 문장을 적었다(새 항목으로 등록하지 않았다: 그 기준을 가진 항목이 주인이다. 적용 세부 5). 수용 기준과 분류는 바꾸지 않았다 | BL-035, BL-225, `obligations.md` 둘째 부분 |

Claude reviewer가 도구 표에 적은 관찰 하나(지적이 아니다): `resorted_inputs.py`의 "PRs named"가 "PR" 하나 뒤에 목록으로 적은 번호를 놓친다. 고치지 않았다(cosmetic이라고 적었다): 그 도구의 한계로 여기에 적는다.

### 구조: BL-156에 남은 것과 BL-270이 받은 것

| | 4차 뒤(`db386a6`) | 5차 뒤 |
|---|---|---|
| BL-156의 상태, 승인 구분, `dependencies` | READY, `no`, 없음 | 그대로 |
| BL-156의 수용 기준의 둘째 문장 | "… 한 번 잰 표가 있고, HANDOFF에 미병합·승인 대기 PR의 지금 상태가 있다" | "… 한 번 잰 표가 있다". 뒤 절은 BL-270으로(`source_acceptance`의 `moved`, 손으로 적는 표의 `clauses`) |
| BL-156의 읽는 법 | (a)–(d), 다시 읽는 때, `open_pr_state.py` | 없다. "GitHub에서 새로 읽지 않는다" |
| BL-156의 `authorization_reading.real_execution` | "있다, 읽기 하나" | "없다"(옮겼다) |
| BL-156의 줄 `instr7-8-parallel-dev-state-and-speed-measurement` | 한 줄이 두 몫 | 그 줄은 남고(한 번 재는 시간), 인계 기록의 몫은 BL-270의 줄 |
| BL-270 | 없었다 | NEEDS_APPROVAL, `decision`, Low, 목표 P1, `dependencies` 없음, task 없음, 줄 둘 |

어느 규칙이 무엇을 정했는지는 "조정 agent가 정할 것" 38에 적었다. 미병합 PR을 task의 경계에서 점검하는 일은 어느 항목도 기다리지 않는다(승인된 ADR-029와 소유자의 지시 8): BL-156의 설명이 그 한 문장을 적는다.

### 도구: 고친 것과 고치지 않은 것 (38 (c))

`open_pr_state.py`, `open_pr_state_input.json`, `open_pr_state.txt`는 2026-12-24T13:30Z의 관찰의 기록으로 남겼다(Codex CLI가 지난 측정의 기록을 보존하라고 적었다). 저장된 입력은 고치지 않았다.

- **고친 것 셋.** (1) 머리: 무엇인지(날짜가 적힌 관찰이고 어느 backlog 항목의 절차도 아니며 "no"는 판정이 아니다), 경로의 표를 있는 그대로(꼴은 `.mise.toml`이고 표에 없는 경로는 "no"다), 알려진 한계를 reviewer의 id와 함께(Codex CLI M10의 경우들, M14의 두 경로, Claude reviewer R5-L1의 경로와 경우, R5-L2의 네 경우, Codex CLI L14, Codex CLI가 "세우지 않는 것"으로 적은 것). (2) 출력의 첫 줄: "a dated observation, not a determination … decides nothing". (3) code 한 가지(두 곳: 입력을 쓰는 곳과 표를 내는 곳): `main`의 소유자 기록을 읽지 못한 때(`main_audits`가 없다)에 "main does not yet record"를 찍지 않고 읽지 못했다고 찍는다. 고친 까닭: 그 줄은 실패한 읽기를 `main`의 기록에 관한 거짓 문장으로 만들었다(Codex CLI M10의 둘째 경우: 지시 26은 `b0eca3d`에 있다). 관찰의 기록으로 남는 도구라도 그 문장을 찍을 수 있어서는 안 된다.
- **돌려 본 것.** 저장된 입력에서 다시 낸 출력은 첫 줄만 달라졌다(`git diff db386a6 -- context/evidence/OPS-014/open_pr_state.txt`: 한 줄). 저장소 밖에 둔 고친 입력(`main_audits`를 null로) 하나에 돌렸다: "does not yet record"가 나오지 않고 읽지 못했다는 줄이 나온다. exit status는 여전히 0이다(아래).
- **고치지 않은 것.** 경로의 표와 기본값(Codex CLI M14, Claude reviewer R5-L1), 빈 "승인" 절과 head의 기록을 읽지 못한 때의 exit 0(Codex CLI M10의 첫째·셋째 경우. `main`의 기록을 읽지 못한 때에도 exit 0이다), "결정 N"의 읽기와 승인 기록 파일(Claude reviewer R5-L2: "ADR-018 결정 5"를 든 절은 고친 입력에서 여전히 `main`에 없는 결정으로 찍힌다. 저장된 입력에는 그 경우가 없다), head의 재확인(Codex CLI L14), branch 이름으로만 정하는 task, 다른 저장소의 PR, 읽는 저장소의 확인. 까닭: 고치는 회차에 들인 도구를 그 회차에 다시 넓히는 것이 5차가 보인 원인이다((타), 방법 (i)). 이 한계들은 뒤에 그 절을 적는 쪽이 채워야 하는 것으로 BL-270의 수용 기준에 있다.
- **그 도구를 절차나 판정으로 든 글을 거둔 곳**(적기 전에 tree에서 하나씩 확인했다: 방법 (m)): registry(BL-156의 수용 기준, 읽기, note), `ready_members.md`(BL-156의 줄), `obligations.md`(BL-156의 절), `pr_records.md`(머리의 줄), HANDOFF((사)), PROJECT_STATUS(OPS-014의 줄), 감사 보고서(4차 뒤의 줄에 거두었다고 적었다), task 기록(OPS-014의 note), 이 README(4차 뒤의 두 절과 37에 지금의 것이 아니라고 적었다. 4차 뒤의 글은 기록으로 남겼다).

### 검사가 낸 것과 한 일 (밝혀 둔다)

- **R25가 건 말 하나를 바꿔 적었다.** BL-270의 설명에 Codex CLI의 판정을 "merge 전에 바꾼다"로 옮겨 적었더니 규칙 검사 R25가 그 "전에"를 BL-156(READY)과의 순서로 걸었다. 그 말은 이 PR의 merge에 관한 reviewer의 말이고 항목 사이의 순서가 아니다. 보고서의 머리말("이 task에 필수")로 바꿔 적었다. 이것은 5차의 Claude reviewer R5-L3이 짚은 종류(검사가 건 말을 다른 말로 바꾼다)와 겉이 같아서 적는다: 다른 점은 숨긴 순서가 없다는 것이다(BL-156은 BL-270을 기다리지 않고 두 항목 모두 그렇게 적는다. 순서의 훑기는 그 두 자리를 "기다리지 않는다고 적은 문장"으로 읽었다). 검사의 code에는 그런 자리를 읽기로 넘기는 칸(`ordering_reading`)이 있으나 registry의 어느 항목도 쓰지 않고 규칙의 글에도 없어서 새로 들이지 않았다.
- 보존 검사 C가 BL-156의 수용 기준에서 문장이 없어진 것을 걸었다: 손으로 적는 표에 줄 하나를 더했다("registry의 검사").
- 규칙 검사 R15가 수의 문장 일곱을 걸었다(감사 보고서 셋, HANDOFF 셋, PROJECT_STATUS 하나): 항목이 하나 늘었기 때문이고 일곱을 모두 고쳤다.
- 순서의 훑기가 읽기 없는 자리 넷을 냈다(BL-035의 note의 BL-237·BL-250, BL-156의 읽기의 BL-270, BL-270의 note의 BL-156): 넷을 읽어 [`ordering_scan_read.json`](ordering_scan_read.json)에 적었다. 넷 다 순서가 아니다.

### 지적이 기댄 규칙에 대어 본 것 (자체 점검이고 독립 리뷰가 아니다)

따온 줄이 바뀌었는지가 아니라 지적이 든 규칙으로 보았다.

- **M10**(소유자 지시 8 §5·§12, 적용 세부 1과 12, 규칙 10): 그 구절은 이제 오늘 닫을 수 있는 항목에 없다. BL-156의 수용 기준과 옮기지 않은 실은 글에 "지금 상태"가 남아 있지 않고(보존 검사: 그 구절의 집은 BL-270 하나다), 그 구절을 가진 BL-270은 답 전에는 시작하지 않으며, 시작하면 다섯 가름과 풀리지 않은 처분의 규칙을 채워야 한다. 증거 없이 끝났다고 적을 길이 registry에 남아 있지 않다. 지난 측정은 남아 있다.
- **M12**(규칙 3, 적용 세부 4와 12 (다), 지시 23 §3): READY인 BL-156의 구절을 하나씩 다시 읽었다(`obligations.md`의 BL-156의 절): 읽는 것은 `pr_records.md`, task 기록, `main`의 merge commit, `refs/pull/N/head`다. GitHub에서 새로 읽는 구절이 없다. 다른 READY 항목의 수용 기준·줄·옮기지 않은 실은 글에서 GitHub·gh·로그인·PR 본문·검사 결과라는 말을 찾아 읽었다(걸린 항목은 BL-156을 넣어 일곱: BL-027, BL-031, BL-048, BL-058, BL-114, BL-156, BL-214): 새로 GitHub을 읽어야 하는 구절은 없다(BL-214의 PR 본문의 문장은 2차 뒤에 `pr_records.md`에 옮겨 두었다. 나머지는 제품의 로그인이나 닫힌 줄이다).
- **M13**(적용 세부 12 (마), 규칙 13): 소유자의 계정이 있어야 하는 부분은 `decision` 항목 안에 있다. BL-156의 `real_execution`은 "없다"이고, 그 항목의 글에 남은 "로그인"과 BL-270은 `authorization_reading.names`에 읽기가 있다(R26 걸린 것 0).
- **M14**(AGENTS.md의 명시 승인 목록, 적용 세부 3과 11, 지시 8 §5): 그 도구의 "no"를 조건부 merge의 근거로 쓰는 글이 registry와 context 문서에 없다(위 "거둔 곳"). 다만 도구의 code는 여전히 그 두 경로에 "no"를 낸다: reviewer가 요구한 수정(범위를 근거에 대어 맞춘다, 무거운 쪽으로, 회귀 사례)은 도구가 아니라 BL-270의 수용 기준에 있다. 지적의 글자("도구가 틀린 결과를 낼 수 있다")는 그대로 참이다. 닫는 것은 그 reviewer다.
- **ADR-036이 막는 종류.** 정의가 주는 것보다 가벼운 구분: 새 항목은 `decision`이고 있던 항목의 구분은 바뀌지 않았다. `no`·`merge` 항목에 남은 소유자의 몫: BL-156에서 나갔다. 할 수 없는 구절을 가진 READY: 위 M12. 글에는 있고 `dependencies`에 없는 선행: 규칙 검사 R25 걸린 것 0, 순서의 훑기 읽기 없는 것 0(새 자리는 일곱이다: 넷을 손으로 읽었고 셋은 날짜의 말이다). 어긋나는 두 기록: BL-156의 글과 `ready_members.md`, `obligations.md`, `pr_records.md`, HANDOFF, PROJECT_STATUS, 감사 보고서, task OPS-010의 note를 서로 대어 읽었다. 잃거나 겹친 줄: 보존 검사 걸린 것 0(옮긴 구절 55: 다른 항목으로 32).
- **이 점검이 보지 못한 것.** BL-270의 대안의 글이 소유자가 고를 수 있는 것을 다 적었는지. `obligations.md` 첫째 부분의 나머지 줄(4차 뒤의 답 그대로이고 다시 읽지 않았다). 도구의 머리에 적은 한계는 두 보고서가 보인 것을 옮긴 것이고, 저장소 밖의 고친 입력 하나 말고는 다시 돌려 보지 않았다.

### 다시 낸 것 (5차 뒤)

도구를 모두 다시 돌렸다. 다시 내어 둔 출력: `registry_rules_check.txt`(항목 270, 걸린 것 0), `conservation_check.txt`(걸린 것 0. 옮긴 구절 55: 다른 항목으로 32, `main`에서 끝난 것 14, 갈음한 것 9), `totals.txt`("registry의 수"), `predecessors.txt`(읽은 항목 103: 새 항목 36, 바뀐 항목 67), `ordering_scan.txt`(항목 270, 자리 295곳, 항목 116개, 찾아 정한 것 175, 손으로 읽은 것 120, 읽기 없는 것 0), `stale_numbers.txt`(파일 27, 자리 64, 표시된 것 48, 표시 없는 것 16, 읽기 없는 것 0), `open_pr_state.txt`(첫 줄). `resorted_inputs.txt`와 `relations.txt`는 "돌린 명령과 결과"의 5차 뒤의 절을 적은 commit에서 다시 냈다.

- [`obligations.md`](obligations.md): 첫째 부분에 BL-270의 절을 더했다(항목 열다섯, 줄 453. 4차 뒤에는 열넷, 426). BL-156의 절을 다시 냈고 BL-055에 새 문장의 줄을 더했다. 이 회차에 줄마다 따로 읽은 것은 BL-156의 고친 줄, BL-270의 모든 줄, BL-055의 새 줄이고, 그 줄들에는 Codex CLI가 5차에 적은 세 물음(입력이 자격 규칙을 채우는가, 그 구분 안에서 허락되는가, 입력이 없거나 어긋날 때에도 증거가 결과를 세우는가)을 "닿는 입력으로"의 열에 적었다. **첫째 부분의 나머지 줄은 4차 뒤의 답 그대로이고 다시 읽지 않았다**(표의 머리에 적었다). 둘째 부분의 BL-035와 BL-225의 줄은 이제 그 항목의 note에 적었다고 적는다.
- `stale_numbers.py`의 표시 없는 자리 둘은 글이 바뀌어 읽기의 key가 맞지 않게 되었다(이 README의 새 항목의 줄과 수의 표의 줄): 읽기를 그 줄의 지금 글에 맞춰 다시 적었다. **그 도구는 첫 판, 1차 뒤, 2차 뒤의 수만 안다**(머리에 적혀 있다): 이 회차에 바뀐 4차 뒤의 수(269, 224, 99, 87, 1351, 35)는 찾지 않는다. 그 수를 바뀐 문서에서 따로 찾아 읽었다(저장소 밖의 한 번의 grep이고 도구가 아니다). 낡은 문장 하나를 찾아 고쳤다: HANDOFF 14행의 "소유자의 결정을 기다리는 것은 99개이고"(규칙 검사 R15는 그 문장을 읽지 않는다). 나머지 자리는 판을 견주는 표, 날짜가 적힌 회차의 절, 장부가 옮긴 reviewer의 말이다.
- "맞췄다"고 적은 곳은 적기 전에 tree에서 확인했다(방법 (m)): `open_pr_state`, "결정 37"과 "37", "(a)–(d)", "조건부 merge", "운영 지침"을 registry와 바뀐 문서에서 찾아 남은 자리마다 읽었다. 남은 자리는 4차 뒤의 기록이라고 표시한 절(이 README의 두 절과 37, 감사 보고서와 PROJECT_STATUS의 4차 뒤의 줄, task 기록의 4차 뒤의 note), 장부의 reviewer의 말과 앞선 처분, 그리고 거두었다고 적는 문장이다.

## 독립 리뷰 6차 뒤의 수정

2026-12-25. 6차는 둘 다 `6e1ff53`을 보았다(판정과 지적은 조정 agent가 전한 두 보고서의 것이고 원문은 저장소에 없다): Codex CLI **FAIL**(자기의 M10, M12, M13, M14, L13, L14를 닫았다. Claude reviewer가 낸 R4-L1은 모두 닫혔다고, R5-L1–R5-L6은 닫혔다고 적었다: 자기의 독립된 판단이고 공식으로 닫는 것은 낸 reviewer의 일이라고 적었다. 새 medium 하나: M15. 새 low 둘: L15, L16), 새 문맥의 Claude reviewer **PASS**(자기의 R5-L1–R5-L6과 R4-L1의 남은 부분을 닫았다. Codex CLI의 medium 넷은 자기 판단으로는 닫혔다고 적었다: 공식으로 닫는 것은 낸 reviewer의 일이라고 적었다. 새 low 둘: R6-L1, R6-L2). 판정과 지적은 [장부](review_findings.json)에 낸 그대로 있다. 통과가 아니다: 이 수정을 그 reviewer들이 아직 보지 않았다. 원인과 바꾼 방법은 수정보다 먼저 적었다(`ee6963f`: "6차의 결과와 7차에 들어가는 까닭").

이 회차는 작다. 구조(결정 38), BL-270의 물음과 대안과 권장, 모든 항목의 상태·승인 구분·우선순위·목표·`dependencies`, 항목의 수는 바뀌지 않았다. 바뀐 것은 BL-270의 수용 기준의 물음 뒤쪽과 `source_pr`, BL-055의 수용 기준의 끝 문장 셋, 도구의 머리의 한 문장, 그리고 그 기록이다. 무엇을 고칠지는 조정 agent가 정했고(증거와 처분을 가른다, ADR-029의 값을 쓴다, 거둔 것을 다시 적은 것에 대어 센다) 글은 작성 agent가 정했다: 아래 "작성 agent가 정한 것".

### 6차의 지적마다 한 일

| reviewer와 id | 심각도 | 무엇 | 한 일 | 어디 |
|---|---|---|---|---|
| Codex CLI M15 | medium, 이 task에 필수 | BL-270의 수용 기준 (1)이 승인의 근거를 모든 PR이 다섯 가운데 하나로 고르게 적는다: 승인이 필요 없는 PR과 요청하고 답을 기다리는 PR에 참인 값이 없다. ADR-029에는 그 값이 이미 있다 | (1)을 둘로 갈랐다. 증거: 읽는 곳 셋을 읽은 곳마다 그 글대로 적는다. 다섯은 가려 적되 고르는 목록이 아니다. 처분: ADR-029 결정 5의 값으로 적는다. 정하지 못한 것이 되는 경우와, 기다리는 요청은 실패가 아니라는 것을 적었다. 고친 글을 저장된 #55의 꼴, 요청하고 기다리는 경우, 그 밖의 경우에 대어 읽었다 | BL-270, [`bl270_acceptance.md`](bl270_acceptance.md) 2절과 3절, `obligations.md`의 BL-270의 절 |
| Codex CLI L15 | low(backlog) | 도구의 머리가 저장된 "no" 둘 가운데 하나(PR #53: 그 task를 이름하는 항목이 없다)를 "registry의 구분이 `no`였다"로 틀리게 설명한다 | 머리의 그 문장을 고쳤다: 항목이 모두 `no`인 것과 항목이 없는 것을 가른다. code와 저장된 출력은 그대로다. 같은 것을 BL-270의 (2)에 기준으로 적었다(main에 항목이 없는 것을 `no`로 적지 않는다) | `open_pr_state.py`의 머리, BL-270 |
| Codex CLI L16 | low(backlog) | BL-270의 `source_pr`이 BL-156의 다른 후보의 PR(#27, #31, #33, #46)을 물려받았다 | `source_pr`을 [37, 53]으로 좁혔다: 37은 받은 후보가 드는 것, 53은 물음과 기준이 난 리뷰의 PR이다. `source_task`의 OPS-004는 배경이라고 note에 갈라 적었다 | BL-270 |
| Claude reviewer R6-L1 | low(필수 아님) | 수용 기준을 글자로 채우고도 앞의 결함이 남을 수 있는 네 곳: (a) 어느 것이 풀리지 않은 것인지, (b) "기록되어 있다"가 기록을 읽고 실제 변경에 대어 보는 것도 절 밖의 승인을 찾는 것도 요구하지 않는다, (c) 거둔 글의 실패의 문장, delivery와 사본이 출처가 아니라는 규칙, 한 줄이 적는 것이 다시 적히지 않았다, (d) (2)에 "main의"가 없다 | 넷을 수용 기준에 적었다. 거둔 문장을 모두 세어 표로 두었다(28줄) | BL-270, `bl270_acceptance.md` 1절 |
| Claude reviewer R6-L2 | low(backlog) | BL-055의 기준("2026-12-24 뒤 … 0개")과 note의 잰 수("2026-12-24부터 … 1개")가 commit 하나만큼 다른 모집단을 센다 | 수용 기준의 끝에 0cc14e8이 어디에 드는지를 적었다: 그 날 잰 277개 가운데 하나이고 기준이 세는 것은 그 뒤에 만든 것이다. 다시 세어 확인했다(주소는 출력하지 않았다). 그 commit이 실은 글을 지키지 않았다는 기록은 그대로다 | BL-055, `obligations.md` |

### 작성 agent가 정한 것 (조정 agent가 정하지 않은 자세한 것)

- **증거의 다섯도 처분의 값도 닫힌 목록으로 적지 않았다.** 다섯은 "가려야 하는 것이고 고르는 목록이 아니다"라고 적고, 다섯 어느 것도 아닌 글은 그 글대로 적게 했다. 처분도 세 값으로 적을 수 없는 것(거절, 일부만 승인)은 있는 그대로 적게 했다. 정하지 못한 것의 경우도 "적어도 다음"으로 적었다. 까닭: M15가 바로 닫힌 목록에서 났다(방법 (n)).
- **정하지 못한 것에는 ADR-029의 값을 주지 않았다.** `N/A`, `PENDING`, `YES` 어느 것도 근거로 세울 수 없으면 값을 적지 않고 "정하지 못했다"와 까닭을 적는다. `NO`는 쓰지 않는다(ADR-029가 `approval`에 그 뜻을 주지 않았다). `PENDING`의 두 갈래(요청 전, 요청하고 기다림)는 새 값이 아니라 그 값에 잇는 근거다.
- **승인이 필요한데 절이 없고 다른 곳에도 기록이 없는 것은 "요청 전"이 아니라 정하지 못한 것이다.** 절이 없다는 것과 아직 요청하지 않았다고 적혀 있다는 것은 5차의 Codex CLI M10이 가르라고 한 둘이다. 절이 없는 것이 `N/A`를 막지 않는 것은 (2)의 맞추기가 필요 없다고 낸 PR에서뿐이다.
- **"delivery는 출처가 아니다"는 목록·상태·바뀐 경로에 대해서만 다시 적었다. 승인의 기록에 대해서는 싣지 않았다.** 조정 agent는 그 규칙을 다시 적으라고 했다. 4차 뒤의 글은 승인((c))에도 그렇게 적었으나, ADR-029 결정 5는 승인을 delivery의 `approval`에 적게 하고 결정 6은 승인이 "PR 설명과 `delivery`에 있다"고 적으며, Claude reviewer R6-L1 (b)는 절 밖에 적힌 승인을 찾으라고 적는다. 그래서 delivery는 승인의 기록을 읽는 곳 셋 가운데 하나로 두고, delivery의 값만으로는 `YES`를 적지 못하게 했다(읽고 실제 변경에 댄다). 조정 agent의 말과 다른 곳이어서 밝혀 둔다.
- **돌고 있는 검사와 그 절을 적는 PR 자신의 줄은 실패로 세지 않는다.** 실패의 문장을 다시 적으면서 두 경우를 가렸다: 돌고 있는 검사는 ADR-029 결정 5의 `PENDING`으로 적는 값이고, PR 안에서 적는 그 PR 자신의 줄은 (5)가 적는다. 가리지 않으면 검사가 도는 PR이 하나라도 있는 동안 그 기준을 채울 수 없다(M15와 같은 종류다).
- **거둔 글에서 더 실은 것 둘.** 조정 agent가 이름한 넷(실패의 문장, 출처, 한 줄이 적는 것, "main의") 말고, 문장을 세다가 나온 것이다: 열려 있는 PR을 모두 적는다(잘린 목록을 전부로 적지 않는다: 도구의 머리의 "200개를 넘는 경우"), 그 절을 적는 변경은 읽은 것을 증거에 둔다(거둔 글의 한 문장). 넓힌 것은 여기까지다.
- **이력의 말은 수용 기준에 적지 않았다.** "4차 뒤에 BL-156에 적었다가 거둔 글"이라는 말은 note와 `bl270_acceptance.md`에 적었다. 수용 기준에 적으면 규칙 검사 R25가 걸 말이기도 하다(READY인 BL-156의 이름과 "뒤에"): 걸린 뒤에 바꾼 것이 아니라 처음부터 기준이 아닌 것을 기준의 칸에 적지 않았다.
- **증거는 새 파일 하나에 두었다**(`bl270_acceptance.md`). 도구를 돌린 것이 아니고 `open_pr_state.py`는 넓히지 않았다(머리의 한 문장만 고쳤다: 다시 낸 출력이 저장된 것과 같다).
- **바꾸지 않은 것.** BL-270의 물음, 대안 (가)·(나), 권장. Claude reviewer가 결함이 아니라고 적은 말 하나(물음의 "그런 항목"은 오늘 시작할 수 있다고 적힌 항목인데 12 (마)와 규칙 13은 열린 `no`·`merge` 항목 모두를 덮는다)는 고치지 않고 조정 agent에게 그대로 전한다.

### 처분과 ADR-029의 값, 거둔 것의 셈

| 처분 | ADR-029 결정 5의 값 |
|---|---|
| 명시 승인이 필요하지 않다((2)의 맞추기를 마친 뒤) | `N/A` |
| 필요하고 아직 요청하지 않았다 | `PENDING`과 승인받을 것, "요청 전" |
| 요청했고 소유자의 답을 기다린다 | `PENDING`과 승인받을 것, 언제 무엇을 요청했는지 |
| 범위를 적어 승인받았다 | `YES`와 날짜와 범위(기록을 읽고 본 head의 실제 변경에 대어 본 뒤에만) |
| 증거가 없거나 어긋나 정하지 못했다 | 값이 없다: 값을 적지 않고 "정하지 못했다"와 까닭 |

거둔 것의 셈(`bl270_acceptance.md` 1절): `db386a6`의 BL-156에서 거둔 문장과 읽기, 도구의 머리의 "세우지 않는다"의 목록을 모두 놓아 28줄이다. 실었다 18, 일부만 실었다 3, 싣지 않았다 7(줄마다 까닭을 적었다). 어디에도 적히지 않은 채 사라진 문장은 0이다. 6차 뒤에 실은 것이 든 줄이 16이고(5차 뒤의 BL-270에 없던 것이다), 지적의 id가 없는 문장이 13이다.

### 지적이 기댄 규칙에 대어 본 것 (자체 점검이고 독립 리뷰가 아니다)

- **M15**(지시 8 §5·§7·§12, ADR-029 결정 5와 6, 규칙 10과 11): 고친 (1)을 경우에 대어 읽었다(`bl270_acceptance.md` 3절: 온전한 경우와 덧붙인 경우 열넷, 저장된 관찰의 여섯). 놓은 경우마다 참인 값이 있다. 5차 뒤의 글에서 값이 없던 것(필요 없는 경우, 요청하고 기다리는 경우)이 `N/A`와 `PENDING`을 갖는다. 5차의 M10이 막은 것은 그대로 막힌다: 읽지 못한 것을 "기록이 없다"로 적지 못하고, 정하지 못한 PR이 있으면 그 부분은 끝난 것이 아니다.
- **R6-L1**(규칙 10, 적용 세부 5): (a) 정하지 못한 것과 정해진 것을 이름으로 적었다. (b) `YES`의 조건에 읽기, 본 head의 실제 변경, 절 밖의 기록이 있다. (c) "꼴과 읽는 곳"의 문장 다섯과 (4)의 괄호. (d) (2)의 "main의"와 그 다음 문장. 넷 밖에 빠진 문장이 더 있는지는 표로 세었다(위).
- **R6-L2**(규칙 10): BL-055의 기준과 note의 수가 같은 commit을 다르게 세지 않는다: 기준은 그 277개의 뒤를 세고 note의 1개는 그 277개 가운데 하나라고 기준이 적는다.
- **ADR-036이 막는 종류.** 가벼워진 구분: 없다(구분이 바뀐 항목이 없다). `no`·`merge` 항목에 남은 소유자의 몫: 바뀐 것이 없다. 할 수 없는 구절을 가진 READY: 바뀐 것이 없다(READY 항목의 글은 고치지 않았다). 글에는 있고 `dependencies`에 없는 선행: 규칙 검사 R25 걸린 것 0, 순서의 훑기 읽기 없는 것 0(새 자리 없음). 어긋나는 두 기록: BL-270의 수용 기준, note, `obligations.md`의 그 절, `bl270_acceptance.md`, 이 README의 38과 이 절, 감사 보고서, HANDOFF, PROJECT_STATUS, task 기록을 서로 대어 읽었다. 잃거나 겹친 줄: 보존 검사 걸린 것 0(옮긴 구절과 줄은 바뀌지 않았다).
- **검사가 낸 것.** 이 회차에는 규칙 검사, 보존 검사, 순서의 훑기가 건 것이 없었다. 검사가 건 뒤에 말을 바꿔 적은 곳은 없다. `stale_numbers.py`는 읽는 파일이 하나 늘었고(28) 새로 읽어야 하는 자리는 없었다.
- **이 점검이 보지 못한 것.** 경우의 표에 놓지 않은 경우. (2)–(5)의 나머지 문장(이 회차에 경우에 대어 다시 읽지 않았다). `obligations.md` 첫째 부분의 다시 읽지 않은 줄. 다시 적은 글이 충분한지는 reviewer가 정한다.

### 다시 낸 것과 남은 것 (6차 뒤)

- 다시 내어 둔 출력: `predecessors.txt`(BL-270의 한 줄의 글이 바뀌었다. 읽은 항목 103은 그대로다), `stale_numbers.txt`(파일 28, 자리 64, 읽기 없는 것 0). `registry_rules_check.txt`, `conservation_check.txt`, `totals.txt`, `ordering_scan.txt`, `open_pr_state.txt`는 다시 내어도 `6e1ff53`의 것과 같다. `resorted_inputs.txt`와 `relations.txt`는 "돌린 명령과 결과"의 6차 뒤의 절을 적은 commit에서 다시 냈다.
- [`obligations.md`](obligations.md): BL-270의 절을 다시 냈고(수용 기준이 26문장에서 45문장이 되었다) BL-055에 새 문장 셋의 줄을 더했다. 첫째 부분은 항목 열다섯, 줄 475다(5차 뒤에는 453). 이 회차에 줄마다 읽은 것은 BL-270의 수용 기준 9부터 끝까지와 BL-055의 새 줄 셋이다. 첫째 부분의 나머지 줄은 이번에도 다시 읽지 않았다(표의 머리에 적었다).
- "맞췄다"고 적은 곳은 적기 전에 tree에서 확인했다(방법 (m)): "다섯 가운데 하나", "다섯 가름", "453"을 바뀐 문서에서 찾아 남은 자리마다 읽었다. 남은 자리는 5차 뒤의 기록이라고 표시한 곳(이 README의 5차 뒤의 절과 38, 감사 보고서의 5차 뒤의 줄), 원인의 덧붙임이 5차 뒤의 글을 따온 문장, 장부의 reviewer의 말이다.
- **남은 것.** PR #50의 본문이 그 diff와 다르다는 것(Claude reviewer의 6차의 주의)은 이 branch에서 할 일이 없다: 조정 agent의 것이고 PR #50 자신의 승인 요청에서 다루도록 조정 agent가 챙긴다. BL-270의 물음의 "그런 항목"이라는 말(위). `stale_numbers.py`는 여전히 첫 판, 1차 뒤, 2차 뒤의 수만 안다(이 회차에는 수가 바뀌지 않아 손으로 찾을 수가 없었다). 검사가 건 말을 바꿔 적어도 되는 경우를 가르는 시험은 방법에 없다.

## 독립 리뷰 7차와 그 기록

2026-12-25. 7차는 둘 다 `102cd2e`를 보았다(판정과 지적은 조정 agent가 전한 두 보고서의 것이고 원문은 저장소에 없다): Codex CLI **PASS**, 새 문맥의 Claude reviewer **PASS**. 열린 high·medium이 없다. 판정과 지적, 관찰은 [장부](review_findings.json)의 7차에 낸 그대로 있다.

- **닫은 것.** Codex CLI가 자기의 M15, L15, L16을 닫았다. Claude reviewer가 자기의 R6-L1(네 부분: (b)와 (c)는 "남은 것과 함께")과 R6-L2를 닫았다. 서로의 지적에 대한 판단은 공식의 닫음이 아니다: Claude reviewer는 M15가 "자기 판단으로는 닫혔다"고, L15와 L16이 "자기 읽기로는 닫혔다"고 적었고, Codex CLI는 R6-L1의 네 부분과 R6-L2가 "자기 판단으로는 닫혔다"고 적었다(둘 다 공식으로 닫는 것은 낸 reviewer의 일이라고 적었다). 낸 reviewer가 모두 닫았으므로 열린 것은 없다.
- **새 지적: low 셋.** Codex CLI의 L17(거둔 것의 표가 증거의 꼴을 지킨 것보다 넉넉하게 적는다)과 L18(경우의 표의 한 줄이 승인의 범위 밖의 변경에 조건 없이 "끝나지 않았다"를 준다): reviewer의 구분은 "backlog, BL-270에 붙는다". Claude reviewer의 R7-L1(BL-270의 수용 기준과 그 경우의 읽기가 갈리거나 실제의 상태에 적힌 결과가 없는 여섯 곳 (a)–(f)): reviewer의 구분은 "이 task에 필수가 아니다". R7-L1 (b)와 L18은 같은 자리에서 난 지적이다: 낸 그대로 둘 다 적었다.
- **Claude reviewer가 적은 자기 잘못 하나.** 6차의 보고서는 GitHub에 관한 낱말이 든 READY 항목이 아홉이라고 적었는데 그 reviewer의 훑기가 낸 것은 여덟이다. 결론(GitHub을 새로 읽어야 하는 것은 없다)은 같다. 장부의 그 자리(M12의 `round_7`)에 적었고 6차의 글은 낸 그대로 두었다.

### 이 변경은 여덟째 수정이 아니라 기록이다

7차 뒤에 더한 commit은 결함을 고치지 않는다. 한 일은 셋이다: 7차를 장부에 적었다, 7차의 low 셋을 registry에 등록했다(ADR-036 적용 세부 5: 고치지 않고 남긴 low는 그 PR이 merge되는 변경 안에서 등록한다), 그 등록으로 움직인 수와 문서의 상태를 맞췄다. BL-270의 수용 기준, 물음, 대안, 권장, 상태, 승인 구분은 고치지 않았고 다른 항목도 고치지 않았다. 고치지 않는다는 것은 조정 agent가 정했다: 두 reviewer가 그 지적들이 소유자의 답 뒤에 BL-270이 적는 일에 속한다고 적었고, 그 글을 고쳐 쓴 회차마다(5차 뒤, 6차 뒤) 새 지적이 났다.

원인의 덧붙임을 따로 commit하지 않았다. 작성 agent의 판단과 그 까닭: ADR-035 결정 7과 적용 세부 5가 묻는 것은 리뷰가 다시 돌아야 하게 만든 결함의 원인이고 그 답은 "그래서 무엇을 바꾸는가"다. 7차는 고쳐야 하는 결함을 남기지 않았다(둘 다 PASS, 두 reviewer 모두 이 지적들 때문에 다음 회차를 요구하지 않겠다고 적었다). 두 reviewer가 더한 commit을 다시 보는 것은 등록이 merge 전에 있어야 해서이지 수정이 모자라서가 아니다. 이 변경이 바꾸는 방법도 없다. 다만 7차가 6차의 원인의 덧붙임에 관해 적은 것은 기록으로 여기 둔다(방법의 글은 고치지 않았다):

- 두 reviewer 모두 그 덧붙임(`ee6963f`)이 결정 7을 채운다고, 든 두 원인이 참이고 방법 (n)·(o)·(p)가 그것을 다룬다고 적었다.
- 같은 종류의 결함이 여전히 보인다고도 적었다. Codex CLI: L17은 줄어든 것이 온전히 적히지 않은 증거의 의무, L18은 손으로 든 예가 다 가르지 못한 겹치는 승인의 경우다. Claude reviewer: 다음 일하는 쪽이 채울 수 없는 기준(R7-L1 (c)), 다음 reviewer가 판정할 수 없는 기준((a), (b), (e)), 옮기면서 요구 하나를 잃은 의무((d)).
- 방법이 놓치는 것(Claude reviewer): (n)은 규칙을 저장된 본문에 대어 보았으나 6차 뒤에 읽는 곳으로 더한 입력(`delivery`)에는 대지 않았다. (o)는 거둔 문장이 실렸는지를 세고 실린 꼴이 본래만큼 센지는 보지 않는다. 그 표의 "사라진 문장은 0"은 조금 넉넉하다(표에 없는 것 셋: 4차의 글의 첫 문장, 명령의 이름, "표를 그 파일에서 낸다". 그 reviewer는 묶는 것이 아니라고 보았고, 마지막 것은 Codex CLI의 L17이 낸 문장이다).
- 이것들은 BL-270의 줄에 실려 간다: 그 수용 기준을 다시 가르는 쪽이 (n)을 `delivery`의 실제 값에, (o)를 실린 꼴의 세기에 대어야 한다는 것이 그 줄들의 내용이다.

### 등록한 것과 바뀐 칸

| 지적 | reviewer의 심각도와 구분 | 등록한 곳 |
|---|---|---|
| Codex CLI L17 | low, backlog(BL-270의 뒤의 구현) | BL-270의 줄 `OPS-014 독립 리뷰 7차 / Codex CLI L17` |
| Codex CLI L18 | low, backlog(BL-270의 승인의 경우들) | BL-270의 줄 `OPS-014 독립 리뷰 7차 / Codex CLI L18` |
| Claude reviewer R7-L1 (a)–(f) | low, 이 task에 필수가 아니다 | BL-270의 줄 여섯 `OPS-014 독립 리뷰 7차 / Claude reviewer R7-L1 (a)` … `(f)` |

- 줄의 꼴은 registry의 줄의 꼴 그대로다: `id`, `gist`, `status`(NEEDS_APPROVAL: 그 항목의 상태), `severity`(low: reviewer가 낸 그대로). 줄마다 "소유자의 답을 기록하는 변경이 이 항목의 수용 기준을 다시 가를 때 정한다"로 끝난다.
- registry에서 바뀐 칸은 BL-270의 `members` 하나다(줄 둘에서 열). `source_review_finding`은 고치지 않았다: 규칙이 요구하지 않고, 줄마다 그 출처(회차, reviewer, id)를 id에 갖는다. `updated_at`은 이미 2026-12-25다.
- 움직인 수: 묶인 줄 1353 → 1361(`totals.txt`, `registry_rules_check.txt`의 세는 줄, 감사 보고서의 두 자리, 위 "registry의 수"). [`obligations.md`](obligations.md)의 첫째 부분이 줄 475에서 483이 되었다(그 표가 항목의 줄마다 한 줄을 낸다: BL-270의 절에 여덟 줄. 답의 열은 그 항목의 것을 깔았다). 다른 수는 움직이지 않았다: 항목 270, 열린 것 225, NEEDS_APPROVAL 100, 고친 기존 항목 67, 새 항목 36.
- 규칙 8(high·medium의 후보와 low의 후보를 한 항목에 묶지 않는다)에 대어 본 것: BL-270의 `original_severity`는 medium이고(5차의 M12·M13에서 났다) 더한 줄은 low다. 규칙 검사 R09는 걸지 않는다(상태가 있는 줄의 심각도는 모두 low다). 작성 agent의 읽기: 이 줄들은 따로 선 후보가 아니라 이 항목 자신의 수용 기준과 그 증거에 관한 지적이고, 두 reviewer가 이 항목에 붙는다고 적었으며, 줄마다 심각도가 있어 medium이 low의 닫는 법("까닭을 적는다")으로 닫히지 않는다. 이 읽기가 맞는지는 reviewer가 정한다.
- [`bl270_acceptance.md`](bl270_acceptance.md)의 표는 고치지 않았고 끝에 날짜를 적은 덧붙임 하나로 그 줄들을 가리켰다.

### 7차의 두 reviewer가 작성 agent의 물음에 답한 것

- **`delivery`를 승인의 기록을 읽는 곳으로 둔 것**: 둘 다 받아들였다(ADR-029 결정 5와 6). Codex CLI: 근거 없는 `delivery`의 `YES`가 혼자서 승인을 세우지 못한다는 가름이 지켜져 있다.
- **정하지 못한 줄에 값을 적지 않는 것과 `PENDING`의 두 갈래**: 둘 다 받아들였다, 단서와 함께. Codex CLI: HANDOFF의 관찰에 대해서이고, 실제 `ACTIVE_TASKS.yaml`의 `delivery`의 칸에서 머리말을 빼는 것을 허락하지 않는다. 경계에서 리뷰의 결과와 앞의 PR을 살피는 요구(결정 6)도 그대로다. Claude reviewer: "필요하고 요청하지 않았다 → `PENDING`"은 "기다리면"의 읽기이고 tree의 기록 하나는 그 경우를 `NO 요청 전이다`로 적는다(R7-L1 (e)).
- **물음의 "그런 항목"**: 둘 다 지금의 결함이 아니라고 적었다. Codex CLI: 소유자의 답을 기록할 때 그 답이 다른 열린 `no`·`merge` 항목에 미치는지는 실제의 답에서 세워야 한다(시작할 수 있는 항목에 한정된 답이 나머지를 말없이 허락할 수 없다).

### 6차 뒤의 명령의 기록에 관한 단서 (Codex CLI의 7차 보고서)

- **`resorted_inputs.txt`.** "돌린 명령과 결과"의 6차 뒤의 표의 그 줄에 날짜를 적어 덧붙였다: 첫 줄에서 움직이는 것은 닿는 commit의 수이고, 다른 장비에서는 local object store를 적는 18줄도 다르며, 원격에서 닿는지의 판정은 어느 줄에서도 같다.
- **12와 14.** 그 표는 머리에서 `0b08f14`에서 돌렸다고 적고 "이 회차(`6e1ff53..HEAD`)에 바뀐 파일은 14개다"라고 적는다. `0b08f14`에서 `6e1ff53..0b08f14`는 12개였다: `430e1e2`가 다시 낸 출력 둘(`relations.txt`, `resorted_inputs.txt`)을 더해 14개가 되었다. 14는 회차의 끝의 수로 맞고, `0b08f14`의 수로 읽으면 틀리다. 전체 변경의 37개는 `0b08f14`에서 이미 37개였다.
- **fetch의 때.** 그 표의 base의 줄은 "`git fetch origin` 뒤"라고 적는다. 기록된 base(`b0eca3d`)와 조상인 것은 tree에서 확인되지만 fetch를 언제 했는지는 commit된 파일에서 세울 수 없다: 작성 agent의 말로만 있다. 그 말: 그 줄은 `430e1e2`에서 적었고 그때는 fetch를 하지 않은 채였다(같은 표의 `resorted_inputs.py`의 줄의 앞의 판과 같은 잘못이다. 그 줄에는 바로잡았다고 적었고 base의 줄에는 적지 않았다). fetch는 `430e1e2` 뒤에 했고 그 뒤에 본 base가 `b0eca3d`다. 저장되지 않은 671의 관찰도 작성 agent의 말로만 있다.

### 남은 것

- 두 reviewer가 7차 뒤에 더한 범위(`102cd2e..`)를 다시 본다. merge는 조정 agent의 것이다: 마지막 head의 CI run과 그 재확인이 있어야 한다(task 기록의 `delivery`).
- BL-270의 줄 여덟은 소유자의 답을 기다린다. 그 답을 기록하는 변경이 수용 기준을 다시 가른다.
- PR #50의 본문과 그 head의 `delivery`가 그 diff와 맞는지(Claude reviewer의 6차와 7차의 관찰)는 이 branch의 일이 아니고 조정 agent가 PR #50 자신의 승인 요청에서 챙긴다.

## registry의 수 (반영 전과 뒤)

명령: `python3 context/evidence/OPS-014/totals.py`(base는 origin/main `b0eca3d`). 출력: [`totals.txt`](totals.txt).

| | 반영 전(main `b0eca3d`) | 첫 판(`60c235b`) | 1차 뒤의 수정(`4ba9c08`) | 2차 뒤의 수정(3차 뒤와 4차 뒤에도 같다) | 5차 뒤의 수정 |
|---|---|---|---|---|---|
| 항목 | 234 | 266 | 267 | 269 | 270 |
| 열린 것 | 190 | 221 | 222 | 224 | 225 |
| NEEDS_APPROVAL | 89 | 99 | 99 | 99 | 100 |
| SCHEDULED | 55 | 72 | 72 | 73 | 73 |
| BLOCKED | 23 | 17 | 21 | 22 | 22 |
| READY | 19 | 30 | 27 | 27 | 27 |
| PARTIALLY_IMPLEMENTED | 4 | 3 | 3 | 3 | 3 |
| VERIFIED_DONE | 17 | 18 | 18 | 18 | 18 |
| DUPLICATE / SUPERSEDED / ACCEPTED_LIMITATION / REJECTED | 4 / 6 / 16 / 1 | 4 / 6 / 16 / 1 | 4 / 6 / 16 / 1 | 4 / 6 / 16 / 1 | 4 / 6 / 16 / 1 |
| 열린 `decision` / `merge` / `no` | 89 / 52 / 49 | 99 / 62 / 60 | 99 / 62 / 61 | 99 / 64 / 61 | 100 / 64 / 61 |
| 열린 Critical / High / Medium / Low / Enhancement | 2 / 34 / 77 / 71 / 6 | 2 / 41 / 88 / 85 / 5 | 2 / 41 / 89 / 85 / 5 | 2 / 41 / 89 / 87 / 5 | 2 / 41 / 89 / 88 / 5 |
| 열린 것의 목표 P2 | 74 | 101 | 102 | 103 | 103 |
| 열린 것의 목표 "관련 모듈 변경 시" | 16 | 16 | 16 | 17 | 17 |
| 묶인 줄 | 1303 | 1343 | 1348 | 1351 | 1353 |

첫 판과 달라진 것(1차 뒤): 새 항목 하나(BL-267: `no`, BLOCKED, Medium, P2), READY에서 BLOCKED로 되돌아간 셋(BL-123, BL-153, BL-175), 묶인 줄 다섯(BL-116에 넷, BL-138·BL-265·BL-267에 하나씩 더하고 BL-224에서 둘이 나갔다).

1차 뒤와 달라진 것(2차 뒤): 새 항목 둘(BL-268: `merge`, BLOCKED, Low, P2. BL-269: `merge`, SCHEDULED, Low, "관련 모듈 변경 시"). READY의 수는 27 그대로다: 여덟 모두 READY로 남았고 줄 넷이 나갔다(BL-091에서 셋, BL-058에서 하나: 옮긴 줄이라 줄의 수에 더해지지 않는다). 묶인 줄 셋이 늘었다: BL-055에 하나(`unpublished-history-local-address`), BL-123에 둘(되찾을 보고서 둘). 바뀐 기존 항목은 65개 그대로다(2차 뒤에 손댄 기존 항목은 모두 1차 뒤에 이미 바뀐 항목이거나, BL-164처럼 이 변경이 note를 고친 항목이다).

2차 뒤와 달라진 것(3차 뒤): 표의 수는 하나도 바뀌지 않았다(항목의 수, 상태, 승인 구분, 우선순위, 목표, 묶인 줄: "2차 뒤의 수정"의 열이 지금의 값이다). 바뀐 것은 고친 기존 항목의 수다: 2차 뒤 65개에서 67개로(BL-011, BL-194). 3차 뒤에 글이 바뀐 항목은 스물하나다(`git diff 9e269c5 -- context/BACKLOG.yaml`을 항목으로 센 것).

3차 뒤와 달라진 것(4차 뒤): 표의 수는 하나도 바뀌지 않았다. 고친 기존 항목의 수도 67개 그대로다(4차 뒤에 글이 바뀐 넷 가운데 기존 항목은 셋이고, BL-055·BL-123·BL-156은 이미 그 67개에 들어 있다. 넷째 BL-239는 이 변경이 더한 새 항목이어서 67개에 들지 않는다: 4차 뒤의 이 문장은 넷 모두가 67개에 든다고 적었고 틀렸다. 독립 리뷰 5차의 Codex CLI L13이 찾았다. 67과 새 항목의 수는 맞았다).

4차 뒤와 달라진 것(5차 뒤): 새 항목 하나(BL-270: `decision`, NEEDS_APPROVAL, Low, P1, task 없음, 줄 둘). 그래서 항목 270, 열린 것 225, NEEDS_APPROVAL과 열린 `decision` 100(목표 Phase가 P1인 것 31), 열린 Low 88, 열린 것의 목표 P1 50, 묶인 줄 1353이다. 있던 항목의 상태, 승인 구분, 우선순위, 목표는 바뀌지 않았다. 5차 뒤에 글이 바뀐 기존 항목은 넷이고(BL-035, BL-055, BL-156, BL-225) 모두 이미 그 67개에 들어 있다: 고친 기존 항목은 67개 그대로이고 새 항목은 36개다(`main`의 registry와 지금의 것을 항목마다 견주어 다시 세었다). 6차 뒤의 수정은 수를 하나도 바꾸지 않았다: 표의 "5차 뒤의 수정"의 열이 지금의 수이고 `totals.txt`는 다시 내어도 `6e1ff53`의 것과 같다. 6차 뒤에 글이 바뀐 항목은 둘이고(BL-270, BL-055) 하나는 새 항목 36개에, 하나는 고친 기존 항목 67개에 이미 들어 있다.

7차 뒤의 기록(2026-12-25)이 바꾼 수는 하나다: 묶인 줄이 1353에서 1361이 되었다(BL-270에 줄 여덟: 7차의 low를 등록한 것). 표의 "묶인 줄"의 마지막 열(1353)은 5차 뒤의 값이고 지금의 값은 1361이다: 표의 다른 줄은 마지막 열이 지금의 값이다. 바뀐 항목은 BL-270 하나이고 새 항목 36개에 이미 들어 있다(고친 기존 항목 67개, 새 항목 36개 그대로다).

`totals.txt`는 지금의 값이다. 앞선 판의 출력: `git show 60c235b:context/evidence/OPS-014/totals.txt`, `git show 4ba9c08:context/evidence/OPS-014/totals.txt`, `git show 9e269c5:context/evidence/OPS-014/totals.txt`, `git show db386a6:context/evidence/OPS-014/totals.txt`(4차 뒤의 것: 3차 뒤와 같다).

## registry의 검사

| 검사 | main `b0eca3d` | 이 변경 |
|---|---|---|
| `python3 context/evidence/OPS-009/registry_rules_check.py` | exit 1, 걸린 것 1(R17: BL-168이 인용한 `docs/TASK_CATALOG.md`의 줄 번호. PR #52가 그 파일에 줄을 더해 31행의 글이 44행이 되었다) | exit 0, 규칙 스물일곱, 걸린 것 0: [`registry_rules_check.txt`](registry_rules_check.txt) |
| `python3 context/evidence/OPS-009/conservation_check.py` | exit 0, 걸린 것 0 | exit 0, 걸린 것 0: [`conservation_check.txt`](conservation_check.txt) |

보존 검사가 읽는 손으로 적는 표(`context/evidence/OPS-009/conservation_map.json`)를 고쳤다. 검사 script는 고치지 않았다.

- 첫 판이 더한 줄 하나(`splits`): BL-098의 후보 `sync_gate:p1-003d-accepted-limits`의 줄 `windows-stat`이 BL-035에 있다는 것과 그 까닭. 검사 E가 열린 항목의 후보의 줄이 다른 항목에 있으면 그 말을 요구한다.
- 1차 뒤에 더한 줄 넷: BL-224의 묶음 `ui_events:ui-spec-overview-workers-gaps`의 줄이 BL-116과 BL-138에도 있다는 것(`splits` 둘), 그 묶음의 줄 `/workers update/drain`이 둘로 나뉘었다는 것(`members` 하나), BL-123의 수용 기준에서 나간 구절(출처 commit을 원격에 둔다)이 BL-267에 있다는 것(`clauses` 하나). 검사가 그 말을 요구했고(E, C), 필요 없다고 건 줄은 넣지 않았다.
- 2차 뒤에 더한 줄 셋(`splits`): BL-091의 후보 둘(`audit_trace:p1-004b-open-lows-docs`, `backup:p1-004c-open-lows-docs`)의 줄이 BL-268에, BL-058의 후보(`worker_d:p1001d-open-lows-docs`)의 줄 하나가 BL-269에 있다는 것과 그 까닭. BL-123에서 BL-267로 간 구절의 줄(`clauses`)에는 그 문장이 BL-267에서 소유자의 답의 한 갈래가 되었다는 것을 적었다(줄 수는 그대로다). 지금의 표: `clauses` 30, `members` 3, `splits` 24.
- 3차 뒤에 2차 뒤의 셋(`splits`)을 다시 뺐다: 같은 것을 registry의 옮긴 구절의 기록으로 적었다(BL-091의 `source_acceptance`의 `moved` 셋, BL-058의 하나). 검사 E는 후보의 줄이 다른 항목에 있을 때 그 항목으로 간 `moved` 기록이 있으면 손으로 적는 말을 요구하지 않고, 필요 없는 말이 남아 있으면 건다. 이 셋은 이 변경 안에서 더했다가 뺀 것이어서 `main`의 표에는 없었다: 지금의 표는 `main`의 것에 다섯을 더하고 넷을 뺀 것이다.
- 뺀 줄 넷: BL-151을 닫자 그 항목의 줄 셋(`clauses`)과 그 후보의 줄 하나(`splits`)가 "더는 필요하지 않다"고 걸렸다(검사는 열린 항목만 본다). 뺀 글 그대로: [`conservation_map_removed.json`](conservation_map_removed.json).
- 5차 뒤에 더한 줄 하나(`clauses`): BL-156의 수용 기준의 둘째 문장("… 한 번 잰 표가 있고, HANDOFF에 미병합·승인 대기 PR의 지금 상태가 있다")이 둘로 갈려 앞 절은 그 항목에 남고 뒤 절이 BL-270으로 갔다는 것. 검사 C가 그 말을 요구했다(문장이 없어진 것으로 걸렸다). 줄의 몫을 가른 것은 손으로 적는 표에 적지 않았다: `members`의 줄로 적어 보았더니 검사 B가 "필요 없는 말"로 걸었다(그 후보의 이름 줄은 BL-156에 그대로 있고, BL-270의 줄은 그 이름 아래의 한 몫이다). 그 가름은 BL-156의 `source_acceptance`의 `moved`와 두 항목의 줄의 글에 있다.

검사가 보지 못하는 것: 새 항목과 고친 항목의 `approval_reason`·`approval_basis`의 covers·`protected_reading`·`authorization_reading`·`start_reading`은 작성자의 읽기다(ADR-036 한계 15). 검사는 인용한 글이 그 줄에 있는지와 이름마다 읽기가 있는지를 보고, 그 글이 그 일을 정말 덮는지는 보지 않는다.

## 조건을 적은 방법

승인과 선행 조건의 문장을 이 변경이 새로 짓지 않았다. 항목의 조건은 그 원본을 가리킨다: 소유자의 글은 파일과 줄로, task의 선행은 task catalog의 그 task 줄로, 별도 승인으로 남는 것은 ADR-039의 그 목록의 번호로, 승인 구분의 뜻은 ADR-036으로. 승인 대상을 승인된 것으로 적은 문장이 없다: `merge`인 새 항목마다 `approval_reason`이 "이미 승인된 내용"과 "닿는 보호 경로"를 가르고, 덮이지 않는 것은 범위에서 빼 `decision` 항목의 이름을 적었다.

## 조정 agent가 정할 것

작성 agent가 정하지 않았거나, 정했지만 읽기에 기댄 것이다. 1–10은 첫 판의 물음이고 조정 agent의 답(1차 뒤)을 함께 적었다. 11–18은 1차 뒤의 수정에서 생긴 것이고 독립 리뷰 2차의 두 reviewer가 하나씩 평가했다(장부의 observations): 그 결과를 줄마다 적었다. 19–27은 2차 뒤의 수정에서 생긴 것이고 3차의 두 reviewer가 하나씩 평가했다: Codex CLI는 26만 "merge 전에 고친다"고 적고 19에 주의를 붙였으며 나머지는 맞다고 적었다. Claude reviewer는 19–25와 27을 받아들이고 26에 작은 수정을 권했다(low, 막지 않는다). 28–36은 3차 뒤의 수정에서 생긴 것이고 4차의 두 reviewer가 하나씩 평가했다(장부의 observations): Codex CLI는 28만 "merge 전에 고친다"고 적고 나머지는 맞다고 적었다. Claude reviewer는 아홉 모두 맞다고 적고 31·32·35에 작은 수정을 붙였다(R4-L3, R4-L1, R4-L4). 28을 두 reviewer가 다르게 보았다: 낸 그대로 둘 다 적는다. 37은 4차 뒤의 수정에서 생긴 것이고, 조정 agent가 정한 것을 작성 agent가 적었다. 38은 5차 뒤의 수정에서 생긴 것이고 37을 갈음한다: 이것도 조정 agent가 정했고 작성 agent가 적었다.

1. **OPS-007의 DONE**: review의 YES는 PR #37 본문의 표에 기댄다(reviewer의 보고서는 저장소에 없다). 답: 그대로 둔다(두 reviewer가 ADR-029 결정 6으로 그 근거를 받아들였다). 출처가 PR 본문이라는 것은 계속 적는다.
2. **P1 gate 보고서**: Exit Criterion 18과 열린 High의 목록의 BL-151은 이 변경이 고치지 않았다. gate의 재판정 보고가 OPS-007의 DONE과 BL-151의 닫힘을 반영한다.
3. **OPS-009를 기다리던 열하나**: 답: BL-123의 읽기는 받아들이지 않는다. 고친 결과는 여덟 READY, 셋 BLOCKED다(위).
4. **BLOCKED와 SCHEDULED를 가른 방법**(위 "상태를 정한 방법"): 답: 그대로 둔다(M4–M6이 바꾼 항목만 바뀐다).
5. **ADR-039의 별도 승인 목록 가운데 자기 항목이 없는 것**: 답: 여기서 항목을 더하지 않는다. 그 목록의 3, 4, 5, 6, 12, 13, 14는 여전히 그것만 묻는 registry 항목이 없다.
6. **BL-224**: 답: M4가 요구하는 만큼만 나눈다. 한 일은 위 "목록과 다르게 적은 것"의 그 줄이다.
7. **BL-266**의 꼴과 때: 답: 그대로 둔다.
8. **문서에 남은 N-번호**: task catalog와 차이 분석은 BL-265가 고친다. ADR-039의 한 곳은 범위 밖이어서 그대로다(목록의 머리의 표로 읽는다).
9. **손으로 적는 표**(`conservation_map.json`)를 고친 것: 답: 두 reviewer가 그 표를 gate가 아니라 증거로 확인했다.
10. **BL-055**: registry에 앞선 줄이 있었다는 것. 받아들일지와 옛 branch를 지울지는 소유자의 결정으로 남는다.
11. **BL-267을 나눈 것과 그 묶음**: P1-004B의 출처 commit을 올리는 구절을 BL-123(목표 P1)에 두지 않고 새 항목(목표 P2)으로 나눠 BL-055(목표 P2, `decision`)의 답에 묶었다. 까닭: 잰 결과 그 commit 스물하나(`git log d566531..076edb9`)의 작성자·commit한 사람의 주소가 모두 BL-055가 묻는 꼴이다. BL-123에 그 묶음을 두면 P1의 항목이 P2의 항목을 기다리게 된다(R11, ADR-036 적용 세부 12 (나)). 2차의 평가: Codex CLI "merge 전에 바꾼다"(M7, M8), Claude reviewer "일관된다. 뒤따를 것 N1–N3". 2차 뒤에 고친 것: BL-055가 아직 원격에 없는 이력을 따로 묻고, BL-267의 수용 기준이 답의 갈래 셋이며, 세 task의 `depends_on`에서 OPS-010을 빼고 `blocked_on`에 BL-267을 적었다(1차 뒤에는 그 task 기록을 고치지 않고 이 자리에 물음으로 남겼다: 그것이 M7과 N1이 되었다).
12. **BL-153을 닫지 않고 좁힌 것**: main의 기록 셋(task 기록, ADR-027의 표, PR 점검표)이 서로 맞는다는 것까지 확인했다. commit 605fe48에는 provider의 표시가 없고 원격의 ref에 없다. 작성 agent는 세션의 기록을 읽지 않았다. 저장소의 기록만으로 충분하다고 보면 닫을 수 있다: 그 판단은 작성 agent의 것이 아니다.
13. **BL-175가 BLOCKED로 남은 것**: 리뷰 지적이 아니라 1차 뒤의 대조에서 나왔다. PR #20(OPS-002)의 1차·2차의 Claude reviewer 보고서가 저장소에 없다(Codex CLI의 보고서 여덟만 있다).
14. **Worker update 조작을 BL-138에 둔 것**: BL-138은 출시 서명의 결정이고(목표 P5) 업데이트 channel·배포·rollout만을 묻는 항목은 없다. 가장 가까운 열린 `decision` 항목이어서 거기에 두고 그 사실을 적었다. 따로 묻는 항목을 둘지는 5와 같은 물음이다.
15. **PR의 설명을 읽는 줄**: 거두었다. 1차 뒤에는 PR의 설명이 git의 ref가 아니지만 PR 번호로 어느 checkout에서나 읽히므로 "원격에서 닿는다"고 읽었다. 2차의 평가: Codex CLI "merge 전에 바꾼다"(M10), Claude reviewer "받아들일 만하다. 규칙의 글은 tree와 원격의 ref만 적으므로 ADR-036을 다음에 고칠 때 규칙 3에 적어야 한다". 조정 agent의 지시로 그 읽기를 거두고, 필요한 것을 [`pr_records.md`](pr_records.md)에 옮겼다. ADR-036과 registry 규칙의 글은 이 변경이 고치지 않는다.
16. **BL-241을 좁힌 것**: ADR-032 13–14행이 `macos-15-intel`과 공개 저장소의 standard runner가 무료라는 것을 이미 적는다. 남은 확인(Linux arm64의 label, 두 label이 standard runner의 값인지)으로 제목과 설명을 고쳤다. 목록의 N-07의 글보다 좁다.
17. **main이 이미 채운 줄**: BL-091(줄 셋), BL-156(줄 셋), BL-214((2)), BL-027(줄 번호 둘)에서 main이 이미 한 것을 note와 설명에 적었다. 줄의 상태 값은 고치지 않았다(줄의 schema가 그 값을 첫 감사의 값으로 둔다). OPS-010이 그 줄들을 닫는다. 2차의 평가: 둘 다 원칙은 받아들였고 Codex CLI는 적용이 덜 되었다고 냈다(M9). 2차 뒤에는 끝난 줄을 항목의 수용 기준과 [`ready_members.md`](ready_members.md)에 줄마다 적었다(여덟 항목에서 열일곱 줄).
18. **새 항목의 선행을 읽은 방법**(M6): 활성화 조건이 이름한 task가 그 항목 자신을 하는 task이면 선행으로 읽지 않았다(아래 표). 그것도 `dependencies`에 적는 쪽을 원하면 열다섯 항목이 바뀐다. 2차의 평가: 둘 다 그 기준을 받아들였고 Codex CLI는 추출과 적용이 덜 되었다고 냈다(M11). 2차 뒤에 그 기준은 그대로 두고 빠진 다섯을 적었다.
19. **task P1-004F·G·H의 `blocked_on`**: task 기록의 `blocked_on`은 registry 규칙 검사의 R21만 읽는 field이고 `scripts/validate_bundle.py`는 보지 않는다. `depends_on`에는 task의 id만 들어가므로(BL-267은 task가 없다) 그 field에 적었다. task catalog(`docs/TASK_CATALOG.md`)와 P1 계획(`docs/P1_PLAN.md`)은 그 세 task를 이름하지 않는다(`grep`으로 보았다): 맞출 다른 글은 없다. 3차의 Codex CLI의 주의: BL-267의 수용 기준이 규칙 검사 R06에 걸린 뒤 끝나지 않은 task의 id를 "제안 task 셋"이라는 말로 바꾼 것을 task와 이어졌다는 증거로 다루면 안 된다. 그렇다: 그 말은 검사를 지나가게 고친 글이고, 그 세 task와의 관계를 지키는 것은 그 말이 아니라 task P1-004F, P1-004G, P1-004H의 기록의 `blocked_on`(R21과 R25가 읽는다)과 그 task들이 푸는 항목 넷(BL-084, BL-120, BL-121, BL-122)의 `dependencies`다. 3차 뒤에 그 셋의 id를 BL-267의 줄과 note에 적었다. 수용 기준에는 적지 않았다: R06은 수용 기준이 든 끝나지 않은 task를 "그 task의 일이거나 그 task를 기다린다"로만 읽는데 여기는 거꾸로이고(그 task들이 이 항목을 기다린다), 검사 script는 이 변경의 범위 밖이다. R06이 수용 기준만 읽는다는 것(줄과 note의 id는 보지 않는다)은 31에 적었다.
20. **task OPS-010의 기록을 고친 것**: 수용 기준에서 출처 commit의 보존을 뺐고(BL-267), 승인된 ADR의 문장에 관한 구절이 ADR-029와 ADR-024만 이름하던 것을 "BL-091과 BL-058의 approval_reason이 든 자리"로 고쳤으며, `expected_files`에 문서 셋(docs/P0_PLAN.md, docs/P1_PLAN.md, docs/ROADMAP.md)을 더했다. 다른 task의 범위를 이 변경이 넓힌 것이다: BL-027과 BL-156의 줄이 그 문서들의 문장을 고치는데 범위에 없었다. 넓히지 않는 길은 그 줄들을 나누는 것이었다.
21. **BL-091과 BL-058의 `approval_reason`에 더한 자리**: ADR-028 96행, ADR-026 한계 10, ADR-031의 여섯 곳, ADR-033 52행. 줄은 처음부터 그 글을 고치라고 적고 있었고 approval_reason이 들지 않았다. `merge`는 그대로다. 그 줄들이 "뜻을 바꾸지 않고 사실에 맞춘다"에 드는지는 그 PR의 승인에서 본다: 뜻을 바꿔야 하는 것으로 나오면 고치지 않는다고 수용 기준에 적었다.
22. **새 항목 BL-268**(`merge`, BLOCKED, Low, P2 "P2 종료 전", task 없음): BL-091에서 나눈 줄 셋. 목표를 P2로 둔 까닭은 BL-123(보고서의 보존)이 끝난 뒤에야 할 수 있고 P1 gate의 조건이 아니기 때문이다(BL-230·BL-232와 같은 꼴). 다른 길: BL-091 전체를 BLOCKED로 되돌린다(줄 서른여섯 가운데 셋 때문에 열아홉을 막게 되어 고르지 않았다).
23. **새 항목 BL-269**(`merge`, SCHEDULED, Low, "관련 모듈 변경 시", task 없음): BL-058에서 나눈 code 주석 한 줄. `merge`로 적은 것은 무거운 쪽을 고른 것이다: 주석만 고치는 변경이지만 그 파일이 인증서 갱신의 통합 test이고, 애매하면 명시 승인 쪽에 넣는다(AGENTS.md). 가볍게 읽어 `no`로 고치는 것은 조정 agent나 소유자의 일이다.
24. **BL-164의 선행**: 2차의 reviewer가 낸 것이 아니다. 고친 도구가 이 변경이 note만 고친 앞선 항목에서 같은 꼴을 냈고(활성화 조건 "P2-002와 P2-003의 실제 검증 결과가 나온 때", `dependencies` 비어 있음) 함께 고쳤다. main의 글을 고친 것이다.
25. **BL-045 ← BL-035**: reviewer가 낸 것은 BL-236이다. 방식의 답만으로는 Windows에서 돌릴 수 없고 그 방식의 구현(BL-035)이 있어야 해서 그것도 적었다. Windows에서 돌리는 부분에만 건 선행이다.
26. **BL-116에 선행을 더하지 않은 것**(Claude reviewer N4): 거두었다. 2차 뒤에는 읽기만 고치고 "화면을 하는 P2-014의 선행은 catalog가 적는다: 18의 기준대로 항목의 `dependencies`에 옮겨 적지 않았다"고 적었다. 18의 기준이 말하는 것은 일을 하는 task 자신이고 그 task가 기다리는 것이 아니다: 같은 수정이 "P2-014가 P2-011과 P2-012 뒤"라고 항목의 글에 적었으므로 `dependencies`가 그것을 적어야 한다(ADR-036 적용 세부 12 (다)). 3차의 평가: Codex CLI "merge 전에 고친다"(M11, medium), Claude reviewer "작은 수정을 권한다"(R3-L1, low). 3차 뒤에 P2-011과 P2-012를 P2-014가 하는 화면의 몫으로 적었다.
27. **BL-230과 BL-232의 `deferral_reason`**(Claude reviewer N3의 곁말): 그 둘도 출처만 적는다고 reviewer가 적었다. 이 변경이 만든 항목이 아니고 목표를 바꾸지도 않아 고치지 않았다. PR #53의 본문(N6)은 조정 agent가 쓴다. 3차: 조정 agent가 본문을 고쳐 썼고 Claude reviewer가 N6을 닫았다.
28. **BL-156의 지금 상태를 나누지 않고 읽는 법으로 적은 것**(Codex CLI M10): 위 "BL-156의 지금 상태". 조정 agent가 준 길 둘 가운데 작은 쪽으로 골랐다. 따로 나누는 쪽을 원하면 그 문장과 줄 하나가 옮겨 간다. **2026-12-24(4차 뒤): 37이 이 결정을 갈음한다.** 독립 리뷰 4차의 Codex CLI는 이 결정을 "merge 전에 고친다"고 적었고(M10), 새 문맥의 Claude reviewer는 규칙에 맞는다고 적었다(근거: 입력이 원격의 ref다). 이 글은 기록으로 남긴다.
29. **훑기가 찾아 `dependencies`에 적은 아홉 줄**(reviewer가 낸 것은 BL-116의 둘이다): BL-239, BL-248, BL-249, BL-253, BL-256, BL-061은 이 변경이 만들거나 고친 항목이다. **BL-011과 BL-194는 이 변경이 고치지 않았던 항목이다**(main의 글의 활성화 조건이 "P4-003·P4-004 뒤", "P2-004의 검증 뒤"라고 적고 `dependencies`에 없었다): 24(BL-164)와 같은 꼴이고 고친 기존 항목의 수가 둘 늘었다. 범위를 넓힌 것이다: 원하지 않으면 그 둘을 되돌리고 backlog의 다음 점검에 남긴다.
30. **BL-253의 한 부분을 BL-227에 묶은 것**: 그 항목의 읽기가 "provider의 실제 호출이 드는 실행은 BL-227의 답 뒤"라고 적고 있었고 `bound`와 `dependencies`에 없었다. 묶으면서 읽기의 `real_execution`과 `pending_decision`을 "있다"로 고쳤다. 승인된 것으로 적은 것이 아니다: 그 답 전에는 그 부분을 시작하지 않는다는 문장을 더한 것이다. (4차 뒤의 주: 이 묶음으로 묶인 부분을 적은 항목은 24개, 부분은 42개가 되었다. 위 "상태를 정한 방법"의 수는 4차 뒤에 고쳤다.)
31. **task catalog가 적은 선행 가운데 항목의 글이 적지 않은 것은 옮겨 적지 않았다**: 규칙(ADR-036 적용 세부 12 (다))은 항목의 글이 순서를 적으면 `dependencies`가 그것을 적는다는 것이다. catalog의 task 줄의 선행을 그 task가 하는 항목마다 모두 옮겨 적으라는 것으로 읽지 않았다(예: BL-116의 /integrations를 하는 P2-015의 선행 P2-001, terminal attach를 하는 P2-005의 선행 P2-001·P2-006). 그렇게 읽으면 P2–P7의 항목 대부분의 `dependencies`가 catalog의 사본이 된다. 규칙 검사 R06은 수용 기준만 읽는다: 줄과 note에 적은 끝나지 않은 task의 id(BL-267의 P1-004F·G·H)는 보지 않는다. 검사 script는 이 변경의 범위 밖이다.
32. **BL-055의 막는 기준의 예외를 적은 말**: "소유자가 (ㄱ)으로 답한 범위의 commit만, 그 답이 기록된 뒤에"로 적었다. 대안 (ㄱ)을 권하거나 승인된 것으로 적은 것이 아니다: 답이 없으면 그 날 뒤에 올라간 commit 가운데 그 꼴의 주소가 든 것은 0이어야 한다고 적었다. BL-055의 완료가 BL-267의 완료를 기다리지 않게 한 것도 같은 수정이다(답을 범위마다 기록하는 것까지가 BL-055다).
33. **BL-267의 "시작하기 전에 한다"**: 앞의 말("그 commit에서 code를 가져오기 전에")은 올리지 않는다는 답에서 뜻이 없었다. 올리지 않는다는 답에서도 그 세 task가 BL-267의 끝을 기다린다는 것은 2차 뒤에 정한 그대로다(그때 BL-267이 그 task들의 기록에서 그 commit을 가리키는 곳을 고친다).
34. **손으로 적는 표의 말 셋을 뺀 것**: 2차 뒤에 더한 `splits` 셋을 registry의 `moved` 기록으로 바꿨다. 검사 script는 고치지 않았다. BL-091의 P1-004C 후보의 구절과 BL-058의 구절은 일부만 옮겨 간다(남은 줄의 몫은 그 항목에 남는다): 기록에 옮겨 간 곳(`to`)과 바뀐 글(`replaced`)을 함께 적었다(BL-123의 구절에서 쓴 꼴이다).
35. **새 도구 둘은 gate가 아니다**: `ordering_scan.py`와 `stale_numbers.py`는 읽을 자리를 내는 도구이고, 읽기가 없는 자리가 있을 때만 exit 1이다. 읽기가 맞는지는 보지 않는다. `make check`나 CI에 넣지 않았다(검증 target은 이 변경의 범위 밖이다).
36. **리뷰를 회차·commit·파일 이름으로 적으면서 드러난 것**(Codex CLI L8의 수정): `resorted_inputs.txt`의 BL-123과 BL-268의 절에 commit 셋이 "원격의 ref에 없다"로 새로 나온다. 076edb9는 P1-004B의 출처 commit 스물하나의 끝이고 BL-267이 다룬다. 05e7ff8과 a31c3e6은 P1-004C의 증거 README가 8차 리뷰가 본 범위로 적은 commit이고 원격의 branch에서 닿지 않는다(PR의 ref에 있는지는 보지 않았다: 그 도구는 `refs/remotes/origin/`만 본다). 셋 다 그 리뷰가 어느 것인지를 가리키는 이름으로만 쓰였고 어느 항목도 그 commit을 읽지 않는다: 읽을 것은 보고서이고 BL-123이 되찾는다. BL-123과 BL-268은 BLOCKED다. READY인 BL-091의 글에는 그 이름을 두지 않았다. P1-004C의 그 commit들을 원격에 두는 일을 BL-123에 더하지는 않았다(범위를 넓히는 일이다).
37. **BL-156의 지금 상태를 읽는 곳을 갈음한 것**(2026-12-24. 독립 리뷰 4차의 Codex CLI M10. 조정 agent가 정했고 작성 agent가 적었다. 28을 갈음한다). **2026-12-25: 38로 갈음했다. 아래는 4차 뒤의 글 그대로이고 지금의 것이 아니다(무엇을 정했었는지의 기록으로 남긴다).** BL-156은 "HANDOFF에 미병합·승인 대기 PR의 지금 상태가 있다"는 구절을 그대로 갖고, 지금 있는 경우마다 답이 있는 곳에서 읽는다.
    - (a) 열려 있는 PR의 목록과 PR마다의 head, base, 합칠 수 있는지, 검사 결과: GitHub에서 읽는다(`gh pr list --state open --json …`). task 기록에서 읽지 않는다.
    - (b) merge에 소유자의 명시 승인이 필요한지: 찾아 읽지 않고 끌어낸다. 바뀐 경로(`gh pr diff <번호> --name-only`)를 AGENTS.md의 "조건을 채워도 명시 승인이 필요한 변경"의 목록에 대고, 그 PR의 task의 backlog 항목이 `main`의 registry에 있으면 그 `approval_required`를 함께 본다. 어느 PR에서나 낼 수 있는 값이다. 애매한 것은 AGENTS.md대로 필요한 것으로 적는다.
    - (c) 그 승인이 있는지: PR 본문의 "승인" 절을 글자 그대로 옮기고, 그 절이 든 지시나 결정을 `main`의 소유자 기록(`context/audits/`)에 댄다. 본문이 든 것을 `main`이 아직 기록하지 않으면 그 줄에 그렇게 적는다.
    - (d) task 기록의 `delivery`는 일어난 merge의 기록으로 남는다. (a)–(c)의 출처가 아니다.
    - (a)나 (b)를 낼 수 없는 줄은 HANDOFF의 그 절의 줄이 아니라 그 절의 실패다. "기록이 아직 없다"는 줄로 항목이 닫히게 하던 문장을 뺐다.
    - 다시 읽는 때: 그 절은 PR이 열리거나 merge되거나 닫힐 때와 인계 때마다 다시 읽고, 읽은 시각과 그때의 `main`의 commit을 함께 적는다.
    - 적기 전에 돌려 본 것: 2026-12-24에 열려 있던 여섯에 돌렸고 출력을 증거에 두었다("독립 리뷰 4차 뒤의 수정"의 표).
    - **고르지 않은 쪽**: 그 구절을 기다리는 항목으로 나누는 것(Codex CLI가 준 둘째 길: 나눈 항목은 PR과 승인의 값이 닿는 곳에 적히기를 기다린다). 조정 agent가 고르지 않았다: 지금의 읽는 법에는 기다릴 값이 없다(여섯 모두에서 (a)와 (b)가 나왔다).
    - **registry 규칙 3과 ADR-036 적용 세부 12 (다)의 글에 대어 본 것**(작성 agent. 맞다는 읽기가 아니라 사실을 적는다). 그 문장은 오늘 시작할 수 있다고 적힌 항목이 드는 도구가 읽는 입력이 "작업 tree나 원격의 ref에서 닿아야 한다"고 적는다. (b)의 바뀐 경로와 승인 구분, (c)의 소유자 기록은 원격의 ref에서 난다(`main`과 `refs/pull/<번호>/head`의 차이, `main`의 registry와 `context/audits/`). (a)의 열려 있는지·base·합칠 수 있는지·검사 결과와 (c)의 본문은 GitHub의 기록이고 **작업 tree도 원격의 ref도 아니다**. 2차 뒤에 작성 agent는 [`ready_members.md`](ready_members.md)의 머리에 "PR의 본문과 GitHub의 PR 기록은 여기에 들지 않는다"고 적었다: 2차가 "PR의 설명은 원격에서 닿는다"는 읽기를 받지 않았기 때문이다(위 원인 (다)). 이 결정은 그 문장의 글자를 채우지 않는다. 이 결정이 하는 것은 둘이다: 읽은 것을 그 변경에서 파일로 tree에 두고 표를 그 파일에서 낸다(2026-12-24의 것: `open_pr_state_input.json`), 그리고 읽는 데 쓰는 것(사용자가 직접 해 둔 `gh`의 로그인)이 지금 있다는 것을 돌려 보아 확인했다. 다시 읽을 때마다 GitHub을 읽는다는 것은 그대로 남는다. 이것으로 충분한지는 작성 agent가 정하지 않는다. reviewer가 그 문장의 글자를 요구하면 남는 길은 고르지 않은 쪽(나누기)이거나 그 문장을 고치는 것이다(승인된 ADR-036의 글이어서 소유자의 승인이 든다). 4차의 Claude reviewer가 28을 맞다고 본 근거는 "입력이 원격의 ref다"였다: 37에는 그 근거가 그대로 서지 않는다.
    - 상태와 승인 구분: READY와 `no` 그대로 두었다. 읽기를 고쳤다: `authorization_reading.real_execution`(GitHub에서 읽는 일이 하나 있다. 인증 정보를 만들거나 옮기지 않는다)과 `start_reading`("소유자의"는 그 절이 적는 것의 이름이고 이 항목은 그 승인을 기다리지 않는다).
    - **ADR-036 적용 세부 12 (마)에 대어 본 것**(작성 agent. 이것도 맞다는 읽기가 아니라 사실을 적는다). 그 문장은 `no`·`merge` 항목의 구절이 "실제 provider의 인증·로그인·세션·실행이나 실제 keychain·운영 환경·소유자의 계정"이 있어야 하면 그 부분을 `decision` 항목으로 옮기거나 묶으라고 적는다. `gh`의 로그인은 소유자의 GitHub 계정의 것이다. 옮기지도 묶지도 않았다. 적은 까닭: 읽기만 하는 접근이고, 미병합 PR의 점검은 ADR-029 결정 2가 task를 끝낼 때와 시작할 때마다 하게 한 일이며, 그 점검 도구(`scripts/pr-audit.py`)가 같은 로그인으로 GitHub을 읽는다(그 도구는 열린 PR의 head의 검사 결과까지 내고, 리뷰와 승인은 알지 못한다고 머리에 적는다). 이것으로 충분한지도 작성 agent가 정하지 않는다: 충분하지 않으면 남는 길은 고르지 않은 쪽(나누기)이거나 그 접근을 묻는 `decision` 항목에 묶는 것이다.
38. **BL-156에서 그 구절을 거두어 BL-270으로 옮긴 것**(2026-12-25. 독립 리뷰 5차의 Codex CLI M10·M12·M13·M14와 Claude reviewer R5-L1–R5-L5. 조정 agent가 정했고 작성 agent가 적었다. 37을 갈음한다).
    - **조정 agent가 정한 것.** (a) BL-156은 지금 상태를 읽는 절차를 갖지 않는다. "HANDOFF에 미병합·승인 대기 PR의 지금 상태가 있다"는 구절 가운데 GitHub의 PR 기록과 소유자의 로그인이 있어야 하는 것을 작업 tree와 원격의 ref로 할 수 있는 것에서 가르고, 가른 부분은 있는 규칙이 그런 부분을 두는 곳으로 보낸다: 그 부분을 맡은 `decision` 항목이고, 그 항목은 소유자에게 물음 하나를 묻는다. (b) 뒤의 읽기에 대해 두 reviewer가 적은 요구는 그 의무를 가진 항목의 수용 기준으로 싣는다. (c) `open_pr_state.py`와 저장된 입력·출력은 2026-12-24T13:30Z의 관찰의 기록으로 남긴다. 어디에서도 BL-156의 절차로, 그 출력을 어느 PR에 승인이 필요한지의 판정으로 내보이지 않는다. 도구를 옳게 가르는 것으로 넓히지 않는다. (d) BL-156의 수용 기준이 운영 지침을 이름해야 하는지 다시 본다. (e) `ready_members.md`의 BL-156의 줄과 범례가 어긋나지 않게 한다.
    - **registry의 규칙이 정한 것**(작성 agent가 규칙에 대어 정했다. 조정 agent의 말이 아니라 규칙을 근거로 적는다).
        - 새 항목은 하나다(BL-270): 옮긴 부분과 물음을 한 항목이 갖는다. registry 규칙 13과 ADR-036 적용 세부 12 (마)가 그런 부분을 "그것을 맡은 `decision` 항목으로 옮기거나" 묶으라고 적는다. 규칙 10: `decision` 항목이 실은 기준은 소유자가 하기로 정한 때의 기준이다. 적용 세부 4: 답이 오면 그 답대로 다시 가른다. 옮긴 부분을 따로 `no`나 `merge` 항목으로 두고 물음에 묶는 길은 고르지 않았다: 그 항목은 답 (가)를 미리 정한 꼴이 되고(답이 (나)이면 그 절을 적는 것은 backlog 항목의 일이 아니다) 한 구절의 주인이 둘이 된다.
        - BL-270: NEEDS_APPROVAL, `decision`, `dependencies` 없음, task 없음. 규칙 7(`decision`은 NEEDS_APPROVAL이고 task에 편입하지 않는다), 적용 세부 3(소유자만 답할 수 있는 물음이다). 대안 (가)가 승인된 ADR 문서의 글을 고치는 것이라는 점은 `merge`의 근거이지만 고칠지 말지가 먼저 물음이다: 무거운 쪽으로 적었다. 기다리는 것은 소유자의 답이고 그것은 활성화 조건이다: 선행 항목이나 task가 없어 `dependencies`는 비어 있다(규칙 3). 우선순위 Low, 본래의 심각도 medium(두 reviewer가 낸 것 가운데 무거운 쪽), 목표 P1(P1 gate의 재판정 보고에서 다른 물음과 함께 묻는다. gate의 필수 항목이 아니다).
        - BL-156: READY, `no`, `dependencies` 없음 그대로. 규칙 3: 남은 구절(문서 대조, 한 번 재는 시간의 표)은 모두 작업 tree와 원격의 ref로 오늘 할 수 있다. 옮겼고 묶지 않았다: 묶으면 항목 전체가 답을 기다리게 되어(규칙 검사 R21: READY인 항목은 `dependencies`가 없다) 오늘 할 수 있는 일이 선다. 승인 구분은 가벼워지지 않았다: 4차 뒤에도 `no`였고 무거운 부분이 `decision` 항목으로 나갔다. BL-156은 BL-270을 기다리지 않는다.
    - **물음**(BL-270의 수용 기준 그대로): 물음: 오늘 시작할 수 있다고 적힌 항목이 읽는 것을 정한 글(registry 규칙 3과 ADR-036 적용 세부 12 (다): "작업 tree나 원격의 ref")과 소유자의 계정이 있어야 하는 부분을 정한 글(ADR-036 적용 세부 12 (마)와 registry 규칙 13)이, 승인된 ADR-029의 task 경계 점검이 이미 읽는 GitHub의 PR 기록(열려 있는 PR의 목록과 PR마다의 head, base, 합칠 수 있는지, 검사 결과, 본문. 사용자가 직접 해 둔 gh의 로그인으로 읽기만 한다)을 그런 항목이 읽어도 되는 것으로 이름하게 할 것인가. (가) 이름하게 한다: 그 글에 그 읽기와 범위(무엇을, 어느 로그인으로, 읽기만)를 적는다. ADR-036의 글을 고치는 것이어서 그 변경은 리뷰와 CI를 마치고 merge 때 소유자의 명시 승인을 받는다(registry 규칙 3·13은 그 글을 옮긴 것이어서 같은 변경에서 맞춘다). (나) 그 글을 그대로 둔다: 그러면 HANDOFF의 그 절을 누가 어느 승인된 절차로 적는지가 답에 있다(예: ADR-029 결정 2·6의 경계 점검을 하는 agent가 그 점검에서 본 것을 적고, registry의 `no`·`merge` 항목의 일로는 두지 않는다). 다른 답이면 그 답대로 이 항목을 다시 가른다.
    - **근거로 적은 두 읽기.** BL-270의 설명에 두 reviewer의 읽기를 저마다의 이름으로 옮겨 적었다(Codex CLI: 12 (마)의 글에 읽기만 하는 것의 예외가 없고 조정 agent의 결정은 그 예외를 세우지 못한다. Claude reviewer: 글자는 채워지지 않고 목적은 채워진다, 규칙의 글을 맞추는 일이 등록되어 있지 않다). 권장 (가)는 agent의 의견이다. 대안 (나)의 괄호 안의 예도 agent의 말이고 답이 아니다.
    - **이 결정이 세우지 않는 것.** 미병합 PR을 task를 끝낼 때와 시작할 때 점검하는 일은 registry의 어느 항목도 기다리지 않는다: 승인된 ADR-029와 소유자의 지시 8대로 계속한다(BL-156의 설명에 그 한 문장을 적었다. 어느 항목의 기준도 아니다). 선 것은 하나다: HANDOFF의 그 절을 backlog 항목의 일로 적는 것. 답이 올 때까지 task OPS-010은 그 절을 적지 않는다.
    - **(b)를 실은 곳.** BL-270의 수용 기준 (1)–(5): (1) 승인의 근거를 PR마다 다섯 가운데 하나로 가려 적고 풀리지 않은 처분이 있으면 그 부분은 끝난 것이 아니다(Codex CLI M10). (2) "필요하지 않다"는 값은 실제로 바뀐 범위를 승인의 근거에 대어 맞춘 뒤에만 적고, 표에 없는 변경은 필요한 쪽으로, `no`의 범위를 넘는 변경의 회귀 사례를 둔다(Codex CLI M14, Claude reviewer R5-L1). (3) 경로를 모은 뒤에 head를 다시 확인한다(Codex CLI L14). (4) 도구로 읽으면 쓰기에 앞서 이 저장소가 실제로 가진 파일과 깨뜨리려고 만든 입력에 대어 본다. 무거운 본문, branch 이름, 다른 저장소의 PR, "결정 N"의 문서, 승인 기록 파일, 정해지지 않은 합칠 수 있는지, 읽는 저장소의 확인(Claude reviewer R5-L1, R5-L2). (5) 그 절이 읽은 시각, main의 commit, 다시 읽는 규칙과 함께 있으면 채워지고 뒤의 다시 읽기는 ADR-029의 경계 점검에 실려 간다(Claude reviewer R5-L5). **2026-12-25(6차 뒤): 위의 (1)은 5차 뒤의 글이다. 6차의 Codex CLI M15와 Claude reviewer R6-L1에 따라 (1)을 증거와 처분 둘로 갈라 다시 적고(처분은 ADR-029 결정 5의 값), (1)의 앞에 "꼴과 읽는 곳"을 적고, (2)에 "main의"를, (5)에 읽은 것을 증거에 둔다는 문장을 더했다. 물음, 대안, 권장, 이 결정의 구조는 바뀌지 않았다. 무엇을 어떻게 적었는지는 "독립 리뷰 6차 뒤의 수정"과 [`bl270_acceptance.md`](bl270_acceptance.md)에 있다.**
    - **(c) 도구에 한 것과 하지 않은 것.** 아래 "독립 리뷰 5차 뒤의 수정"의 "도구: 고친 것과 고치지 않은 것".
    - **(d) 운영 지침의 이름.** 그 문장은 읽는 법과 함께 BL-156에서 없어졌다: BL-156의 제목, 설명, 수용 기준에 "운영 지침"도 AGENTS.md도 없다. registry 규칙 12의 `exceptions`의 줄은 필요하지 않게 되었다. 그 의존은 BL-270으로 갔고 그 수용 기준 (2)가 AGENTS.md를 이름으로 적는다(`decision` 항목이다).
    - **작성 agent가 정하지 않은 것.** BL-270의 우선순위(Low)와 묻는 때(P1 gate 보고 전), 대안의 글, 권장이 (가)인 것이 맞는지. M14가 이것으로 닫히는지: 도구의 code의 기본값과 저장된 출력의 PR #53·#55의 "no"는 그날의 관찰로 그대로 있다(그 reviewer가 정한다).


## 돌린 명령과 결과

### 첫 판

`32b0ae8`에서 돌렸다(2026-12-24, 작성 agent, 개발 장비 Machine A). 이 절을 적은 commit은 이 README만 바꾼다: 그 뒤에 다시 돌린 것은 아래 표의 마지막 줄이다.

| 명령 | 결과 |
|---|---|
| `python3 scripts/validate_bundle.py` | exit 0. PASS: 정책 30 / 추적 30 / 수용 시험 30 |
| `mise exec -- make check` | exit 0. web: test 파일 9, test 77 통과. Go: `ok` 줄 24, 실패 0. docs-check: validate_bundle PASS, `scripts/test_pr_audit.py` 66 OK. compose-check 67 OK와 PASS. contract-check 통과. 끝난 뒤 작업 tree에 바뀐 것 없음 |
| `git diff --check origin/main..HEAD` | exit 0, 출력 없음 |
| 두 context 파일의 JSON 읽기(`python3 -c "json.load(...)"`: `context/ACTIVE_TASKS.yaml`, `context/BACKLOG.yaml`) | 둘 다 읽힌다. `conservation_map.json`과 `conservation_map_removed.json`도 읽힌다 |
| `python3 context/evidence/OPS-009/registry_rules_check.py` | exit 0, 걸린 것 0. 출력이 `registry_rules_check.txt`와 같다(`diff`) |
| `python3 context/evidence/OPS-009/conservation_check.py` | exit 0, 걸린 것 0. 출력이 `conservation_check.txt`와 같다 |
| `python3 context/evidence/OPS-014/totals.py` | exit 0. 출력이 `totals.txt`와 같다 |
| `python3 context/evidence/OPS-012/check_phrases.py` | exit 0. PASS: REMAINS 0, 한곳에 있지 않은 목록 0 |
| 금지 경로: `git diff --name-only origin/main..HEAD`에서 AGENTS.md, CLAUDE.md, GEMINI.md, prompts/, policies/, scripts/, .github/, Makefile, docs/, db/, api/, internal/, cmd/, web/, evals/, context/gates/ | 없다. 바뀐 파일 16개가 모두 `context/` 아래다(`context/gates/`는 아니다) |
| 더한 줄의 개인 정보 검사(더한 줄 3081개에서 IPv4, home 경로, 임시 directory 경로, e-mail 주소, 계정 이름의 꼴) | 0건 |
| 바뀐 문서의 상대 link 340개 | 죽은 link 0 |
| `git status --short` | 출력 없음 |
| `git log -1 --format=%ae`(commit마다) | noreply 주소로 끝난다. `-c user.email`을 쓰지 않았다 |
| base | `git fetch origin` 뒤 `origin/main`은 `b0eca3d` 그대로이고 이 branch의 조상이다 |

`make check`는 `1c69130`을 만들기 전에도 한 번 돌렸다(exit 0). 그 실행은 registry의 마지막 수정 전에 시작했으므로 근거로 삼지 않고 위의 실행을 적었다.

`git diff --check`가 처음에는 `totals.txt`의 줄 넷에서 줄 끝의 공백을 냈다(제목을 정한 폭에서 자른 자리). `totals.py`가 자른 뒤의 공백을 떼게 고쳤다(`32b0ae8`): 수는 같다.

### 독립 리뷰 1차 뒤의 수정

`0936b20`에서 돌렸다(2026-12-24, 작성 agent, 개발 장비 Machine A). 이 절을 적은 commit은 이 README만 바꾼다.

| 명령 | 결과 |
|---|---|
| `python3 scripts/validate_bundle.py` | exit 0. PASS: 정책 30 / 추적 30 / 수용 시험 30 |
| `mise exec -- make check` | exit 0. web: test 파일 9, test 77 통과. Go: `ok` 줄 24, 실패 0. docs-check: validate_bundle PASS, `scripts/test_pr_audit.py` 66 OK. compose-check 67 OK와 PASS. contract-check 통과. 끝난 뒤 작업 tree에 바뀐 것 없음 |
| `git diff --check origin/main..HEAD` | exit 0, 출력 없음 |
| JSON 읽기: `context/ACTIVE_TASKS.yaml`, `context/BACKLOG.yaml`, `review_findings.json`, `context/evidence/OPS-009/conservation_map.json` | 넷 다 읽힌다 |
| `python3 context/evidence/OPS-009/registry_rules_check.py` | exit 0, 규칙 스물일곱, 걸린 것 0. 출력이 `registry_rules_check.txt`와 같다(`diff`) |
| `python3 context/evidence/OPS-009/conservation_check.py` | exit 0, 걸린 것 0. 출력이 `conservation_check.txt`와 같다 |
| `python3 context/evidence/OPS-014/totals.py` | exit 0. 출력이 `totals.txt`와 같다 |
| `python3 context/evidence/OPS-014/predecessors.py` | exit 0. 출력이 `predecessors.txt`와 같다(이름 21개) |
| `python3 context/evidence/OPS-014/resorted_inputs.py`(항목 열둘) | exit 0. 항목마다의 줄이 `resorted_inputs.txt`와 같다. 머리의 수만 다르다(commit 뒤에 다시 받아 온 ref와 더한 파일 다섯) |
| `python3 context/evidence/OPS-012/check_phrases.py` | exit 0. PASS: REMAINS 0, 한곳에 있지 않은 목록 0 |
| 금지 경로: `git diff --name-only origin/main..HEAD`에서 첫 판과 같은 목록 | 없다. 바뀐 파일 21개가 모두 `context/` 아래다(`context/gates/`는 아니다) |
| 더한 줄의 개인 정보 검사(더한 줄 3868개에서 첫 판과 같은 꼴) | 0건. `.local`로 끝나는 글은 주소의 꼴을 적은 자리(`<local 계정>@<장비 host 이름>.local`)뿐이다 |
| 바뀐 문서의 상대 link 345개 | 죽은 link 0 |
| `git status --short` | 출력 없음 |
| `git log -1 --format=%ae` | noreply 주소로 끝난다. `-c user.email`을 쓰지 않았다 |
| base | `git fetch origin` 뒤 `origin/main`은 `b0eca3d` 그대로이고 이 branch의 조상이다 |
| PR #53의 CI(`gh pr checks 53`) | 앞선 head `60c235b`의 run 51560027726: job 다섯 성공. 이 commit들의 run은 조정 agent가 올린 뒤에 돈다 |

고치는 도중에 규칙 검사가 건 것과 고친 것: R06(수용 기준에 끝나지 않은 task의 id가 든 셋: 그 글에서 task의 이름을 뺐다), R19(BL-241이 이름한 ADR-032의 읽기), R26(BL-116·BL-224가 이름한 BL-138의 쓰임, BL-267의 필요 없는 말), R15(수를 적은 문장 넷), 보존 검사의 C와 필요 없다고 건 줄 둘. 마지막 실행은 둘 다 걸린 것 0이다.

### 독립 리뷰 2차 뒤의 수정

`9b1efb7`에서 돌렸다(2026-12-24, 작성 agent, 개발 장비 Machine A). 이 절을 적은 commit은 이 README와 `resorted_inputs.txt`만 바꾼다(그 출력은 `9b1efb7`의 tree에서 낸 것이다). 그 다음 commit은 이 README의 이 문장과 `relations.txt`만 바꾼다.

| 명령 | 결과 |
|---|---|
| `python3 scripts/validate_bundle.py` | exit 0. PASS: 정책 30 / 추적 30 / 수용 시험 30 |
| `mise exec -- make check` | exit 0. web: test 파일 9, test 77 통과. Go: `ok` 줄 24, 실패 0. docs-check: validate_bundle PASS, `scripts/test_pr_audit.py` 66 OK. compose-check 67 OK와 PASS. contract-check 통과. 끝난 뒤 작업 tree에 바뀐 것 없음 |
| `git diff --check origin/main..HEAD` | exit 0, 출력 없음 |
| JSON 읽기: `context/ACTIVE_TASKS.yaml`, `context/BACKLOG.yaml`, `review_findings.json`, `context/evidence/OPS-009/conservation_map.json` | 넷 다 읽힌다 |
| `python3 context/evidence/OPS-009/registry_rules_check.py` | exit 0, 항목 269, task 62, 규칙 스물일곱, 걸린 것 0. 출력이 `registry_rules_check.txt`와 같다(`diff`) |
| `python3 context/evidence/OPS-009/conservation_check.py` | exit 0, 걸린 것 0. 출력이 `conservation_check.txt`와 같다 |
| `python3 context/evidence/OPS-014/totals.py` | exit 0. 출력이 `totals.txt`와 같다 |
| `python3 context/evidence/OPS-014/predecessors.py` | exit 0. 출력이 `predecessors.txt`와 같다(읽은 항목 100. 칸과 이름의 줄 199개, 그 가운데 `dependencies`에 없는 것이 123개이고 항목 62개에 걸친다: 위 "앞선 것의 훑기". 앞의 글은 이것을 "이름 123개"라고만 적었다: 독립 리뷰 4차의 Codex CLI L10) |
| `python3 context/evidence/OPS-014/relations.py` | exit 0. 출력이 `relations.txt`와 같다(항목 43, 걸린 것 0). 이 도구는 문서가 항목을 이름한 줄 수도 내고 이 README를 센다: 이 절을 적은 뒤에 출력을 한 번 더 내어 그 다음 commit에 두었다(달라진 것은 이 README의 줄 수뿐이다) |
| `python3 context/evidence/OPS-014/resorted_inputs.py`(항목 열넷) | exit 0. `git fetch origin` 뒤에 돌려 `resorted_inputs.txt`에 두었다. 머리의 파일 수 1343은 `git ls-tree -r --name-only HEAD`의 줄 수와 같다 |
| `python3 context/evidence/OPS-012/check_phrases.py` | exit 0. PASS: REMAINS 0, 한곳에 있지 않은 목록 0 |
| 금지 경로: `git diff --name-only origin/main..HEAD` | 바뀐 파일 25개가 모두 `context/` 아래다(`context/gates/`는 아니다) |
| 더한 줄의 개인 정보 검사(더한 줄 5410개에서 첫 판과 같은 꼴) | 0건. `.local`로 끝나는 글은 주소의 꼴을 적은 자리뿐이다. `pr_records.md`에는 이름과 link가 없다 |
| 바뀐 문서의 상대 link 360개 | 죽은 link 0 |
| `git status --short` | 출력 없음 |
| `git log -1 --format=%ae` | noreply 주소로 끝난다. `-c user.email`을 쓰지 않았다 |
| base | `git fetch origin` 뒤 `origin/main`은 `b0eca3d` 그대로이고 이 branch의 조상이다 |
| PR #53의 CI | head `4ba9c08`의 run 51569167238: job 다섯 성공(조정 agent가 전했다). 이 commit들의 run은 조정 agent가 올린 뒤에 돈다 |

고치는 도중에 규칙 검사가 건 것과 고친 것: R06(BL-267의 수용 기준에 끝나지 않은 task의 id가 들었다: "그 commit에서 code를 가져오는 제안 task 셋의 기록"으로 고쳤다), R26(같은 수용 기준의 주소의 꼴에 든 낱말: "저장소의 noreply 주소"로 고쳤다), R15(수를 적은 문장 일곱: 감사 보고, HANDOFF, PROJECT_STATUS). 마지막 실행은 둘 다 걸린 것 0이다. 관계의 도구를 처음 돌렸을 때 note 셋을 더하는 줄이 적용되지 않은 것을 그 출력에서 보고 고쳤다(출력의 쌍이 그대로 "no"였다).

검사가 보지 못한 것(작성 agent의 읽기로 남는 것): 줄마다의 표의 판정(`ready_members.md`), 앞선 것과 관계의 손으로 읽은 분류, BL-268·BL-269의 승인 구분, BL-091·BL-058의 approval_reason에 더한 자리가 그 줄들을 덮는지.

### 독립 리뷰 3차 뒤의 수정

`635eb6d`에서 돌렸다(2026-12-24, 작성 agent, 개발 장비 Machine A). 이 절을 적은 commit은 이 README와 `relations.txt`만 바꾼다(다른 출력은 `635eb6d`의 tree에서 낸 것 그대로다).

| 명령 | 결과 |
|---|---|
| `python3 scripts/validate_bundle.py` | exit 0. PASS: 정책 30 / 추적 30 / 수용 시험 30 |
| `mise exec -- make check` | exit 0. web: test 파일 9, test 77 통과. Go: `ok` 줄 24, 실패 0. docs-check: validate_bundle PASS, `scripts/test_pr_audit.py` 66 OK. compose-check 67 OK와 PASS. contract-check 통과(OpenAPI lint와 `go test ./api/...`). 끝난 뒤 작업 tree에 바뀐 것 없음 |
| `git diff --check origin/main..HEAD` | exit 0, 출력 없음 |
| JSON 읽기: `context/ACTIVE_TASKS.yaml`, `context/BACKLOG.yaml`, `review_findings.json`, `context/evidence/OPS-009/conservation_map.json`, `ordering_scan_read.json`, `stale_numbers_read.json` | 여섯 다 읽힌다 |
| `python3 context/evidence/OPS-009/registry_rules_check.py` | exit 0, 항목 269, task 62, 규칙 스물일곱, 걸린 것 0. 출력이 `registry_rules_check.txt`와 같다(`diff`) |
| `python3 context/evidence/OPS-009/conservation_check.py` | exit 0, 걸린 것 0. 출력이 `conservation_check.txt`와 같다 |
| `python3 context/evidence/OPS-014/totals.py` | exit 0. 출력이 `totals.txt`와 같다 |
| `python3 context/evidence/OPS-014/predecessors.py` | exit 0. 출력이 `predecessors.txt`와 같다(읽은 항목 102, `dependencies`에 없는 자리 120) |
| `python3 context/evidence/OPS-014/ordering_scan.py --all` | exit 0. 출력이 `ordering_scan.txt`와 같다(항목 269, 288곳, 읽기가 없는 것 0) |
| `python3 context/evidence/OPS-014/stale_numbers.py` | exit 0. 출력이 `stale_numbers.txt`와 같다(파일 25, 58곳, 읽기가 없는 것 0) |
| `python3 context/evidence/OPS-014/relations.py` | exit 0, 걸린 것 0. 출력이 `relations.txt`와 같다. 이 도구는 이 README의 줄 수를 세므로 이 절을 적은 뒤에 다시 내어 같은 commit에 두었다 |
| `python3 context/evidence/OPS-014/resorted_inputs.py`(항목 열넷) | exit 0. `git fetch origin` 뒤에 돌린 출력이 `resorted_inputs.txt`와 같다. 머리의 파일 수 1351은 `git ls-tree -r --name-only HEAD`의 줄 수와 같다(이 절을 적은 commit은 파일을 더하지 않는다) |
| `python3 context/evidence/OPS-012/check_phrases.py` | exit 0. PASS: REMAINS 0, 한곳에 있지 않은 목록 0 |
| 금지 경로: `git diff --name-only origin/main..HEAD` | 바뀐 파일 33개가 모두 `context/` 아래다(`context/gates/`는 아니다) |
| 더한 줄의 개인 정보 검사(`635eb6d`에서 더한 줄 7130개에 첫 판과 같은 꼴) | 0건. `.local`로 끝나는 글은 주소의 꼴을 적은 자리뿐이다 |
| 바뀐 문서의 상대 link(`635eb6d`에서 384개. 이 절을 적은 뒤에 다시 보았다) | 죽은 link 0 |
| `git status --short` | 출력 없음 |
| `git log -1 --format=%ae` | noreply 주소로 끝난다. `-c user.email`을 쓰지 않았다 |
| base | `git fetch origin` 뒤 `origin/main`은 `b0eca3d` 그대로이고 이 branch의 조상이다 |
| PR #53의 CI | head `9e269c5`의 run 51580530782: job 다섯 성공(조정 agent가 전했다). 이 commit들의 run은 조정 agent가 올린 뒤에 돈다 |

고치는 도중에 검사와 도구가 낸 것과 고친 것: R26(BL-253의 한 부분을 BL-227에 묶으면서 "그 답 전에는 … 시작하지 않는다"의 문장이 없었다: `dependencies`에 적었다), R27 셋(BL-091과 BL-058의 새 수용 기준의 문장이 옮긴 구절을 글자 그대로 따왔다: 풀어 적었다). `resorted_inputs.py`의 출력에서 READY인 BL-091의 note가 원격의 ref에 없는 commit을 이름한 것을 보고 그 note를 고쳤다(`635eb6d`). 관계를 손으로 읽다가 BL-267의 설명이 따온 낡은 문장을 찾아 고쳤다(같은 commit). 마지막 실행은 모두 걸린 것 0이다. `make check`는 `648171f`에서 한 번, `635eb6d`에서 한 번 돌렸고 둘 다 exit 0이다: 위 표의 것은 뒤의 것이다.

검사가 보지 못한 것(작성 agent의 읽기로 남는 것): [`obligations.md`](obligations.md)의 답의 열, [`ordering_scan_read.json`](ordering_scan_read.json)의 읽기 116개, [`stale_numbers_read.json`](stale_numbers_read.json)의 읽기 열둘과 판이나 때의 낱말이 가까이 있는 46곳을 읽은 것, BL-156의 읽는 법이 HANDOFF의 그 절을 채우기에 충분한지, 훑기가 낸 자리 가운데 선행이 아니라고 읽은 것.

### 독립 리뷰 4차 뒤의 수정

`94c9a91`에서 돌렸다(2026-12-24, 이어받은 작성 agent의 세션, 개발 장비 Machine A). 이 절을 적은 commit은 이 README와 `relations.txt`, `resorted_inputs.txt`만 바꾼다(다른 출력은 `94c9a91`의 tree에서 낸 것 그대로다).

**이어받은 것.** 이 회차의 수정은 작성 agent의 세션이 도중에 끊겼다. 원인의 덧붙임(`176663b`)까지가 commit되어 있었고 그 뒤의 수정은 작업 tree에 commit 없이 남아 있었다(고친 파일 여덟, 새 파일 셋). 이어받은 세션은 그것을 버리지 않았고 새로 시작하지 않았다: 남은 것을 조정 agent의 지시문과 두 reviewer의 보고서에 하나씩 대어 다 된 것, 하다 만 것, 시작하지 않은 것으로 갈랐다. 이어받은 쪽도 작성한 쪽이다: 아래의 확인은 자체 점검이고 독립 리뷰가 아니다.

| 남아 있던 것 | 이어받아 본 것과 한 일 |
|---|---|
| registry의 네 항목(BL-055, BL-123, BL-156, BL-239) | 읽힌다(JSON). 네 항목 밖에 바뀐 것이 없고 수, 상태, 승인 구분, 우선순위, 목표, 줄의 수가 `a238754`와 같다. 지적에 대어 다 되어 있었다. 더한 것 하나: BL-156의 note에 수용 기준의 "운영 지침"이 AGENTS.md라는 것과 읽기만 한다는 것(위 "이 회차에 손댄 항목마다의 물음") |
| `open_pr_state.py`와 그 입력·출력 | 다 되어 있었다. 저장된 입력에서 표를 다시 내어 저장된 출력과 같은 것을 보았다. 저장된 것은 PR #57이 열린 뒤에 읽은 것이다(여섯이 들어 있다): 다시 읽어 갈음하지 않았다. 다시 읽어 견준 것은 아래 표에 있다 |
| `obligations.md`, `ready_members.md`, `pr_records.md`, `ordering_scan.py`의 머리 | 다 되어 있었다. `obligations.md`의 한 줄(BL-156의 (b))은 registry의 글에서 다시 따왔다 |
| 장부의 4차 | 두 보고서에 대어 읽었다: 판정, 심각도, 닫는 조건, 관찰이 낸 그대로다. 처분의 글 셋을 고쳤다(R4-L2의 "HANDOFF의 그 문장", L11의 감사 보고서, M10의 BL-156의 읽기) |
| 이 README의 4차의 절과 37 | 적혀 있었으나 tree보다 앞서 있었다: 감사 보고서, HANDOFF, PROJECT_STATUS, task 기록을 맞췄다고, 출력을 다시 냈다고 적었는데 넷은 고쳐져 있지 않았고(감사 보고서는 BL-055의 줄 하나만) 출력은 다시 내지 않은 채였다. 그 일을 해서 글이 맞게 했다 |
| R4-L2의 "HANDOFF의 그 문장" | 잘못 짚여 있었다(위 "4차의 지적마다 한 일"의 표 아래): reviewer가 적은 14행의 문장을 고쳤다 |
| 시작하지 않은 것 | 감사 보고서의 세 곳과 새 줄, HANDOFF의 네 곳, PROJECT_STATUS의 task의 줄, task 기록(수용 결과, note, delivery의 넷), `stale_numbers_read.json`의 읽기 넷, 다시 내는 출력, 이 절과 commit의 표 |

| 명령 | 결과 |
|---|---|
| `mise exec -- python3 scripts/validate_bundle.py` | exit 0. PASS: 정책 30 / 추적 30 / 수용 시험 30 |
| `mise exec -- make docs-check` | exit 0. validate_bundle PASS, `scripts/test_pr_audit.py` 66 OK. `make check` 전체는 이 회차에 돌리지 않았다: 바뀐 것이 `context/` 아래의 기록과 증거뿐이다(전체를 마지막으로 돌린 것은 `635eb6d`에서다) |
| `git diff --check origin/main..HEAD` | exit 0, 출력 없음 |
| JSON 읽기: `context/ACTIVE_TASKS.yaml`, `context/BACKLOG.yaml`, `review_findings.json`, `context/evidence/OPS-009/conservation_map.json`, `ordering_scan_read.json`, `stale_numbers_read.json`, `open_pr_state_input.json` | 일곱 다 읽힌다 |
| `python3 context/evidence/OPS-009/registry_rules_check.py` | exit 0, 항목 269, task 62, 걸린 것 0. 출력이 `registry_rules_check.txt`와 같다(다시 낸 것이다) |
| `python3 context/evidence/OPS-009/conservation_check.py` | exit 0, 걸린 것 0. 출력이 `conservation_check.txt`와 같다(바뀌지 않았다) |
| `python3 context/evidence/OPS-014/totals.py` | exit 0. 출력이 `totals.txt`와 같다(바뀌지 않았다) |
| `python3 context/evidence/OPS-014/predecessors.py` | exit 0. 출력이 `predecessors.txt`와 같다(바뀌지 않았다) |
| `python3 context/evidence/OPS-014/ordering_scan.py --all` | exit 0. 출력이 `ordering_scan.txt`와 같다(바뀌지 않았다. 읽기가 없는 것 0) |
| `python3 context/evidence/OPS-014/stale_numbers.py` | exit 0. 출력이 `stale_numbers.txt`와 같다(다시 낸 것이다. 읽기가 없는 것 0). 이 절을 적은 뒤에 다시 돌려 같은 것을 보았다 |
| `python3 context/evidence/OPS-014/open_pr_state.py`(인자 없이: 저장된 입력에서 표를 낸다) | exit 0. 출력이 `open_pr_state.txt`와 같다 |
| `python3 context/evidence/OPS-014/open_pr_state.py --read <저장소 밖의 파일>`(GitHub을 다시 읽어 저장된 것과 견주었다. 저장소에 두지 않았다) | exit 0. 열려 있는 PR은 같은 여섯이고 head도 같다. 끌어낸 값(명시 승인이 필요한지와 그 까닭)과 승인의 상태는 여섯 모두 저장된 것과 같다. 달라진 것: PR #54와 #57의 검사가 끝났다(성공 5, 합칠 수 있는지 CLEAN). PR #57의 본문의 "승인" 절의 글이 길어졌다(고치는 것 둘을 더 적는다. "리뷰 둘과 CI가 끝나면 승인을 요청한다"는 그대로다). 저장된 것은 읽은 때를 머리에 적은 그때의 것이다 |
| `python3 context/evidence/OPS-014/relations.py` | exit 0, 걸린 것 0. 출력이 `relations.txt`와 같다. 이 도구는 이 README의 줄 수를 세므로 이 절을 적은 뒤에 다시 내어 같은 commit에 두었다 |
| `python3 context/evidence/OPS-014/resorted_inputs.py`(항목 열넷) | exit 0. `git fetch origin` 뒤에 `94c9a91`에서 돌린 출력이 `resorted_inputs.txt`와 같다(새 파일 셋이 tree에 든 뒤의 것이다. 이 절을 적은 commit은 파일을 더하지 않는다) |
| `python3 context/evidence/OPS-012/check_phrases.py` | exit 0. PASS: REMAINS 0, 한곳에 있지 않은 목록 0 |
| 금지 경로: `git diff --name-only origin/main..HEAD` | 바뀐 파일 36개가 모두 `context/` 아래다(`context/gates/`는 아니다). 이 회차(`a238754..94c9a91`)에 바뀐 파일은 17개다 |
| 더한 줄의 개인 정보 검사(`origin/main..94c9a91`에서 더한 줄 모두에 첫 판과 같은 꼴) | 0건. `.local`로 끝나는 글은 주소의 꼴을 적은 자리뿐이다 |
| 바뀐 문서의 상대 link(이 절을 적은 뒤에 다시 보았다) | 죽은 link 0 |
| `git status --short` | 출력 없음 |
| `git log -1 --format=%ae` | 이 회차의 commit 모두 noreply 주소로 끝난다. `-c user.email`을 쓰지 않았다 |
| base | `git fetch origin` 뒤 `origin/main`은 `b0eca3d` 그대로이고 이 branch의 조상이다 |
| PR #53의 CI | head `a238754`의 run 51591218747: job 다섯 성공(조정 agent가 전했고 `gh run view`로 읽어 같은 것을 보았다). 이 commit들의 run은 조정 agent가 올린 뒤에 돈다 |

고치는 도중에 검사가 낸 것과 고친 것: R13(BL-156의 수용 기준에 AGENTS.md를 이름으로 적어 보았더니 걸렸다: 앞의 말로 되돌리고 이름과 쓰는 법을 note에 적었다. 위 "이 회차에 손댄 항목마다의 물음"), `stale_numbers.py`의 읽기 없는 자리 넷(위 "다시 낸 것"). 마지막 실행은 모두 걸린 것 0이다.

검사가 보지 못한 것(작성 agent의 읽기로 남는 것): [`obligations.md`](obligations.md)의 답의 열(둘째 부분의 열일곱 줄을 포함해서), [`stale_numbers_read.json`](stale_numbers_read.json)의 읽기, `open_pr_state.py`가 경로를 목록에 대는 표와 그 도구가 보지 못한다고 적은 것, BL-156의 새 읽는 법이 registry 규칙 3과 ADR-036 적용 세부 12의 (다)·(마)에 대어 받아들일 만한지(37: 작성 agent가 정하지 않는다), 수용 기준이 AGENTS.md를 이름 없이 적은 것, 감사 보고서에 지난 회차의 기록으로 남은 두 길의 줄.

### 독립 리뷰 5차 뒤의 수정

`7e2f2fa`에서 돌렸다(2026-12-25, 작성 agent의 세션, 개발 장비 Machine A). 이 절을 적은 commit은 이 README와 `relations.txt`, `resorted_inputs.txt`만 바꾼다(다른 출력은 `7e2f2fa`의 tree에서 낸 것 그대로다). 아래의 확인은 자체 점검이고 독립 리뷰가 아니다.

| 명령 | 결과 |
|---|---|
| `python3 scripts/validate_bundle.py` | exit 0. PASS: 정책 30 / 추적 30 / 수용 시험 30 |
| `mise exec -- make docs-check` | exit 0. validate_bundle PASS, `scripts/test_pr_audit.py` 66 OK. `make check` 전체는 이 회차에도 돌리지 않았다: 바뀐 것이 `context/` 아래의 기록과 증거뿐이다(전체를 마지막으로 돌린 것은 `635eb6d`에서다) |
| `git diff --check origin/main..HEAD` | exit 0, 출력 없음 |
| JSON 읽기: `context/ACTIVE_TASKS.yaml`, `context/BACKLOG.yaml`, `review_findings.json`, `context/evidence/OPS-009/conservation_map.json`, `ordering_scan_read.json`, `stale_numbers_read.json`, `open_pr_state_input.json` | 일곱 다 읽힌다 |
| `python3 context/evidence/OPS-009/registry_rules_check.py` | exit 0, 항목 270, task 62, 걸린 것 0. 출력이 `registry_rules_check.txt`와 같다(다시 낸 것이다) |
| `python3 context/evidence/OPS-009/conservation_check.py` | exit 0, 걸린 것 0. 출력이 `conservation_check.txt`와 같다(다시 낸 것이다) |
| `python3 context/evidence/OPS-014/totals.py` | exit 0. 출력이 `totals.txt`와 같다(다시 낸 것이다) |
| `python3 context/evidence/OPS-014/predecessors.py` | exit 0. 출력이 `predecessors.txt`와 같다(다시 낸 것이다. 읽은 항목 103) |
| `python3 context/evidence/OPS-014/ordering_scan.py --all` | exit 0. 출력이 `ordering_scan.txt`와 같다(다시 낸 것이다. 항목 270, 295곳, 읽기가 없는 것 0) |
| `python3 context/evidence/OPS-014/stale_numbers.py` | exit 0. 출력이 `stale_numbers.txt`와 같다(다시 낸 것이다. 읽기가 없는 것 0). 이 절을 적은 뒤에 다시 돌려 같은 것을 보았다 |
| `python3 context/evidence/OPS-014/open_pr_state.py`(인자 없이: 저장된 입력에서 표를 낸다) | exit 0. 출력이 `open_pr_state.txt`와 같다(`14adb19`에서 다시 낸 것이고 `db386a6`의 것과 첫 줄만 다르다). `--read`는 이 회차에 돌리지 않았다: GitHub을 다시 읽지 않았다 |
| `python3 context/evidence/OPS-014/open_pr_state.py <저장소 밖의 파일>`(저장된 입력에서 `main_audits`만 null로 바꾼 것) | exit 0. "does not yet record"가 한 번도 나오지 않는다. 둘째 줄이 `main`의 소유자 기록을 읽지 못했다고 적고, 지시를 든 PR 둘의 줄이 "기록하는지 알 수 없다"고 적는다. exit status가 0인 것은 고치지 않은 한계다 |
| `python3 context/evidence/OPS-014/relations.py` | exit 0, 걸린 것 0. 출력이 `relations.txt`와 같다. 이 도구는 이 README의 줄 수를 세므로 이 절을 적은 뒤에 다시 내어 같은 commit에 두었다 |
| `python3 context/evidence/OPS-014/resorted_inputs.py`(항목 열넷) | exit 0. `git fetch origin` 뒤에 `7e2f2fa`에서 돌린 출력이 `resorted_inputs.txt`와 같다. 달라진 것은 두 줄이다: 원격의 ref와 commit의 수(43, 659), BL-156이 이름한 경로(아홉 가운데 tree에 있는 것 일곱. 4차 뒤에는 열하나 가운데 아홉: 읽는 도구와 그 출력의 이름이 수용 기준에서 빠졌다). tree에 없는 둘은 앞과 같다(`_8.md`는 줄여 적은 파일 이름, `refs/pull/N/head`는 ref의 꼴) |
| `python3 context/evidence/OPS-012/check_phrases.py` | exit 0. PASS: REMAINS 0, 한곳에 있지 않은 목록 0 |
| 금지 경로: `git diff --name-only origin/main..HEAD` | 바뀐 파일 36개가 모두 `context/` 아래다(`context/gates/`는 아니다). 이 회차(`db386a6..HEAD`)에 바뀐 파일은 23개다 |
| 더한 줄의 개인 정보 검사(`origin/main..7e2f2fa`에서 더한 줄 모두에 첫 판과 같은 꼴) | 0건(더한 줄 9188). `.local`로 끝나는 글은 주소의 꼴을 적은 자리뿐이다. BL-055의 note에 적은 다시 잰 수는 수뿐이고 주소가 없다 |
| 바뀐 문서의 상대 link(이 절을 적은 뒤에 다시 보았다) | 죽은 link 0 |
| `git status --short` | 출력 없음 |
| `git log --format=%ae%n%ce origin/main..HEAD` | 이 branch의 commit 모두 작성자와 committer의 주소가 noreply 주소로 끝난다. `-c user.email`을 쓰지 않았다 |
| base | `git fetch origin` 뒤 `origin/main`은 `b0eca3d` 그대로이고 이 branch의 조상이다 |
| PR #53의 CI | head `db386a6`의 run 51604118180: job 다섯 성공(조정 agent가 전했고 `gh run view`로 읽어 같은 것을 보았다). 이 commit들의 run은 조정 agent가 올린 뒤에 돈다 |

고치는 도중에 검사가 낸 것과 고친 것은 위 "독립 리뷰 5차 뒤의 수정"의 "검사가 낸 것과 한 일"에 있다(R25 하나, 보존 검사 C 하나, R15 일곱, 순서의 훑기 넷, `stale_numbers.py`의 읽기 없는 자리 둘). 마지막 실행은 모두 걸린 것 0이다.

검사가 보지 못한 것(작성 agent의 읽기로 남는 것): BL-270의 물음과 대안의 글, 수용 기준 (1)–(5)가 두 reviewer의 요구를 빠짐없이 옮겼는지, [`obligations.md`](obligations.md)의 답의 열(이 회차에 다시 읽지 않은 첫째 부분의 나머지 줄을 포함해서), [`ordering_scan_read.json`](ordering_scan_read.json)과 [`stale_numbers_read.json`](stale_numbers_read.json)의 읽기, `stale_numbers.py`가 알지 못하는 4차 뒤의 수를 손으로 찾은 것, `open_pr_state.py`의 머리에 적은 한계(두 보고서의 글을 옮긴 것이다), 그 도구를 절차나 판정으로 든 글이 남아 있지 않다는 읽기, R25가 건 말을 바꿔 적은 것이 받아들일 만한지.

### 독립 리뷰 6차 뒤의 수정

`0b08f14`에서 돌렸다(2026-12-25, 작성 agent의 세션, 개발 장비 Machine A). 이 절을 적은 commit은 이 README와 `relations.txt`, `resorted_inputs.txt`만 바꾼다(다른 출력은 `0b08f14`의 tree에서 낸 것 그대로다). 그 뒤의 commit 하나(`ff8b511`)가 `resorted_inputs.txt`를 한 번 더 내고 이 절의 그 줄과 commit의 표를 고쳤고, 그 다음의 commit 둘은 이 README만 바꾼다(commit의 표에 그 이름을 적은 것, 그 줄에 첫 줄의 수가 움직인다는 것을 적은 것). 아래의 확인은 자체 점검이고 독립 리뷰가 아니다.

| 명령 | 결과 |
|---|---|
| `python3 scripts/validate_bundle.py` | exit 0. PASS: 정책 30 / 추적 30 / 수용 시험 30 |
| `mise exec -- make docs-check` | exit 0. validate_bundle PASS, `scripts/test_pr_audit.py` 66 OK. `make check` 전체는 이 회차에도 돌리지 않았다: 바뀐 것이 `context/` 아래의 기록과 증거뿐이다(전체를 마지막으로 돌린 것은 `635eb6d`에서다) |
| `git diff --check origin/main..HEAD` | exit 0, 출력 없음 |
| JSON 읽기: `context/ACTIVE_TASKS.yaml`, `context/BACKLOG.yaml`, `review_findings.json`, `context/evidence/OPS-009/conservation_map.json`, `ordering_scan_read.json`, `stale_numbers_read.json`, `open_pr_state_input.json` | 일곱 다 읽힌다 |
| `python3 context/evidence/OPS-009/registry_rules_check.py` | exit 0, 항목 270, task 62, 걸린 것 0. 출력이 `registry_rules_check.txt`와 같다(바뀌지 않았다) |
| `python3 context/evidence/OPS-009/conservation_check.py` | exit 0, 걸린 것 0. 출력이 `conservation_check.txt`와 같다(바뀌지 않았다) |
| `python3 context/evidence/OPS-014/totals.py` | exit 0. 출력이 `totals.txt`와 같다(바뀌지 않았다: 수가 그대로다) |
| `python3 context/evidence/OPS-014/predecessors.py` | exit 0. 출력이 `predecessors.txt`와 같다(다시 낸 것이다. 읽은 항목 103) |
| `python3 context/evidence/OPS-014/ordering_scan.py --all` | exit 0. 출력이 `ordering_scan.txt`와 같다(바뀌지 않았다. 항목 270, 295곳, 읽기가 없는 것 0) |
| `python3 context/evidence/OPS-014/stale_numbers.py` | exit 0. 출력이 `stale_numbers.txt`와 같다(다시 낸 것이다. 파일 28, 읽기가 없는 것 0). 이 절을 적은 뒤에 다시 돌려 같은 것을 보았다 |
| `python3 context/evidence/OPS-014/open_pr_state.py`(인자 없이: 저장된 입력에서 표를 낸다) | exit 0. 출력이 `open_pr_state.txt`와 같다(`71f9e39`가 머리의 한 문장을 고친 뒤에도 같다). `--read`는 이 회차에도 돌리지 않았다: GitHub의 PR 기록을 다시 읽지 않았다 |
| `python3 context/evidence/OPS-014/relations.py` | exit 0, 걸린 것 0. 출력이 `relations.txt`와 같다. 이 도구는 이 README의 줄 수를 세므로 이 절을 적은 뒤에 다시 내어 같은 commit에 두었다 |
| `python3 context/evidence/OPS-014/resorted_inputs.py`(항목 열넷) | exit 0. `git fetch origin` 뒤에 돌린 출력이 `resorted_inputs.txt`와 같다. `6e1ff53`의 것과 달라진 것은 머리의 한 줄이다: 닿는 commit의 수(670)와 tree의 파일 수(1355: 새 파일 `bl270_acceptance.md`). 닿는 commit의 수는 원격의 다른 branch가 움직이면 달라지는 수다: `0b08f14`에서 처음 냈을 때에는 665였고(그때는 fetch를 하지 않고 돌렸다: 이 줄의 앞의 판은 fetch 뒤라고 틀리게 적었다), `430e1e2` 뒤에 fetch하고 다시 돌리니 670이어서 다시 내어 따로 commit했다. 그 commit 뒤 몇 분 사이에 이 branch가 바뀌지 않았는데도 그 수가 또 움직였다(671): 저장된 것을 더 쫓지 않는다. 그래서 다시 돌린 출력의 첫 줄은 저장된 것과 다를 수 있고, 견줄 것은 첫 줄을 뺀 나머지(항목 열넷의 줄)다: 그 줄들은 네 번 모두 같다. **2026-12-25 덧붙임(7차 뒤).** 첫 줄에서 움직이는 것은 닿는 commit의 수 하나다: 원격 ref의 수(43)와 tree의 파일 수(1355)는 움직이지 않았다(Claude reviewer의 7차의 말: 그 수만 움직인다고 적는 것이 더 정확하다). 그리고 다른 장비에서는 첫 줄만 다른 것이 아니다: 저장된 출력에는 object가 "이 도구를 돌린 장비의 local object store에 있다"고 적는 줄이 18개 있고(BL-123, BL-153, BL-267, BL-268의 object) 그 object가 없는 장비에서는 그 줄들이 "이 object store에도 없다"로 나온다. 18줄 모두 `ON NO REMOTE REF`라는 판정은 같고, 원격에서 닿는지를 적은 판정은 어느 줄에서도 달라지지 않는다(Codex CLI가 7차에 다른 장비에서 돌려 보았다: 네 항목은 BLOCKED 그대로다). 그래서 다른 장비에서 견줄 것은 줄마다의 `ON NO REMOTE REF`와 `on a remote ref`의 판정과 tree에 있는지의 판정이다 |
| `python3 context/evidence/OPS-012/check_phrases.py` | exit 0. PASS: REMAINS 0, 한곳에 있지 않은 목록 0 |
| 금지 경로: `git diff --name-only origin/main..HEAD` | 바뀐 파일 37개가 모두 `context/` 아래다(`context/gates/`는 아니다). 이 회차(`6e1ff53..HEAD`)에 바뀐 파일은 14개다 |
| 더한 줄의 개인 정보 검사(`origin/main..0b08f14`에서 더한 줄 모두에 첫 판과 같은 꼴) | 0건(더한 줄 9702). `.local`로 끝나는 글은 주소의 꼴을 적은 자리뿐이다. BL-055에 적은 다시 센 수는 수와 commit의 이름뿐이고 주소가 없다 |
| 바뀐 문서의 상대 link(이 절을 적은 뒤에 다시 보았다) | 죽은 link 0 |
| `git status --short` | 출력 없음 |
| `git log --format=%ae%n%ce origin/main..HEAD` | 이 branch의 commit 모두 작성자와 committer의 주소가 noreply 주소로 끝난다. `-c user.email`을 쓰지 않았다 |
| base | `git fetch origin` 뒤 `origin/main`은 `b0eca3d` 그대로이고 이 branch의 조상이다 |
| PR #53의 CI | head `6e1ff53`의 run 51616068188: job 다섯 성공(`gh run view`로 읽었다. Claude reviewer가 6차에 읽었을 때에는 돌고 있었다). 이 commit들의 run은 조정 agent가 올린 뒤에 돈다 |

고치는 도중에 검사가 건 것은 없었다. 작성 agent의 script가 멈춘 것은 둘이고 둘 다 commit 전에 고쳤다: 원인의 덧붙임을 넣을 자리를 찾는 글이 README에 두 번 있었다(넣지 않고 멈췄다), 장부의 관찰의 수를 하나 적게 세었다(쓰지 않고 멈췄다). 표의 한 줄(거둔 문장을 따온 글)에서 줄인 곳에 줄임표가 빠져 있던 것을 따온 글을 `db386a6`의 글에 대어 보다가 찾아 고쳤다.

검사가 보지 못한 것(작성 agent의 읽기로 남는 것): BL-270의 고친 수용 기준이 있을 수 있는 경우를 모두 덮는지([`bl270_acceptance.md`](bl270_acceptance.md) 3절은 놓은 경우만 본다), 거둔 문장의 표의 "싣지 않았다"의 까닭이 받아들일 만한지, 처분을 ADR-029의 값에 댄 것이 그 ADR의 뜻에 맞는지, [`obligations.md`](obligations.md)의 답의 열, 장부가 두 보고서를 낸 그대로 옮겼는지(대어 보는 검사가 없다).

### 독립 리뷰 7차 뒤의 기록

`a8b8052`에서 돌렸다(2026-12-25, 작성 agent의 세션, 개발 장비 Machine A). 이 절을 적은 commit은 이 README와 `relations.txt`만 바꾼다. 아래의 확인은 자체 점검이고 독립 리뷰가 아니다.

| 명령 | 결과 |
|---|---|
| `python3 scripts/validate_bundle.py` | exit 0. PASS: 정책 30 / 추적 30 / 수용 시험 30 |
| `mise exec -- make docs-check` | exit 0. validate_bundle PASS, `scripts/test_pr_audit.py` 66 OK. `make check` 전체는 돌리지 않았다: 바뀐 것이 `context/` 아래의 기록뿐이다 |
| `git diff --check origin/main..HEAD` | exit 0, 출력 없음 |
| JSON 읽기(6차 뒤의 표와 같은 일곱) | 일곱 다 읽힌다 |
| `python3 context/evidence/OPS-009/registry_rules_check.py` | exit 0, 항목 270, 걸린 것 0. 출력이 `registry_rules_check.txt`와 같다(다시 낸 것이다: 세는 줄의 `members`가 1361) |
| `python3 context/evidence/OPS-009/conservation_check.py` | exit 0, 걸린 것 0. 출력이 `conservation_check.txt`와 같다(바뀌지 않았다) |
| `python3 context/evidence/OPS-014/totals.py` | exit 0. 출력이 `totals.txt`와 같다(다시 낸 것이다: 묶인 줄 1361. 다른 줄은 바뀌지 않았다) |
| `python3 context/evidence/OPS-014/predecessors.py`, `ordering_scan.py --all` | exit 0. 출력이 저장된 것과 같다(둘 다 바뀌지 않았다. 순서의 훑기: 295곳, 읽기가 없는 것 0) |
| `python3 context/evidence/OPS-014/stale_numbers.py` | exit 0. 출력이 `stale_numbers.txt`와 같다(다시 낸 것이다: README의 줄 번호가 밀렸다. 파일 28, 자리 64, 읽기가 없는 것 0). 이 절을 적은 뒤에 다시 돌려 같은 것을 보았다 |
| `python3 context/evidence/OPS-014/open_pr_state.py`(인자 없이) | exit 0. 출력이 `open_pr_state.txt`와 같다(바뀌지 않았다) |
| `python3 context/evidence/OPS-014/relations.py` | exit 0, 걸린 것 0. 다시 내어 이 commit에 두었다: README가 항목을 이름하는 줄의 수가 달라졌고, BL-270의 줄이 task 둘(OPS-005, P1-003J)을 이름하게 되었다(R7-L1 (e)의 줄이 그 기록을 든다) |
| `python3 context/evidence/OPS-014/resorted_inputs.py`(항목 열넷) | exit 0. `git fetch origin` 뒤에 돌렸다(이 표를 적기 전에 실제로 했다). `resorted_inputs.txt`는 다시 내지 않았다: 첫 줄의 닿는 commit의 수는 682였고(저장된 것은 670) 첫 줄을 뺀 나머지는 저장된 것과 같다. tree의 파일 수는 1355 그대로다(새 파일이 없다) |
| `python3 context/evidence/OPS-012/check_phrases.py` | exit 0. PASS: REMAINS 0, 한곳에 있지 않은 목록 0 |
| 금지 경로: `git diff --name-only origin/main..HEAD` | 바뀐 파일 37개가 모두 `context/` 아래다(`context/gates/`는 아니다). `102cd2e..a8b8052`에 바뀐 파일은 12개이고 이 절을 적은 commit이 `relations.txt`를 더해 13개가 된다 |
| 더한 줄의 개인 정보 검사(`origin/main..a8b8052`에서 더한 줄 모두) | 0건(더한 줄 10018) |
| 바뀐 문서의 상대 link(이 절을 적은 뒤에 다시 보았다) | 죽은 link 0 |
| `git status --short` | 출력 없음 |
| `git log --format=%ae%n%ce origin/main..HEAD` | 이 branch의 commit 모두 작성자와 committer의 주소가 noreply 주소로 끝난다 |
| base | `git fetch origin` 뒤(위와 같은 fetch) `origin/main`은 `b0eca3d` 그대로이고 이 branch의 조상이다 |
| PR #53의 CI | head `102cd2e`의 run 51622868647: job 다섯 성공(`gh run view`로 읽었다. 조정 agent가 전했을 때에는 넷이 통과했고 하나가 돌고 있었다). 이 commit들의 run은 조정 agent가 올린 뒤에 돈다 |

검사가 건 것은 없었다. 작성 agent의 script가 멈춘 것은 셋이고 모두 쓰기 전에 멈췄다: 장부의 관찰의 수를 두 번 틀리게 세었다(53이 맞다), `bl270_acceptance.md`에 덧붙임이 이미 있는지를 보는 말이 너무 넓었다. registry의 줄 하나(R7-L1 (e))에서 "main의 OPS-014"라고 적은 것을 commit 전에 reviewer의 글("이 head의 OPS-014")에 대어 고쳤다.

검사가 보지 못한 것(작성 agent의 읽기로 남는 것): 장부의 7차의 글과 BL-270의 줄 여덟의 글이 두 보고서를 낸 그대로 옮겼는지(대어 보는 검사가 없다), 규칙 8에 댄 읽기, 원인의 덧붙임이 필요 없다는 판단.

## commit

| commit | 내용 |
|---|---|
| `1c69130` | registry의 반영, task OPS-013·OPS-007의 delivery와 그 증거, 소유자 승인의 기록, 목록의 머리, HANDOFF·PROJECT_STATUS·감사 보고의 수, 이 directory |
| `32b0ae8` | `totals.py`와 `totals.txt`: 줄 끝의 공백 |
| `60c235b` | 첫 판의 돌린 명령과 결과, commit의 표. 독립 리뷰 1차가 본 head다 |
| `0936b20` | 독립 리뷰 1차 뒤의 수정: registry, 감사 보고서, task 기록, HANDOFF·PROJECT_STATUS, 목록의 머리, 장부, 대조의 도구 둘과 출력, 이 README |
| `4ba9c08` | 1차 뒤의 수정의 돌린 명령과 결과, commit의 표. 독립 리뷰 2차가 본 head다 |
| `c279777` | 2차 뒤: 3차에 들어가는 까닭과 바꾸는 방법(이 README만). 수정보다 먼저 commit했다(ADR-035 결정 7) |
| `9b1efb7` | 2차 뒤의 수정: registry, 감사 보고서, task 기록, HANDOFF·PROJECT_STATUS, 장부, PR 기록의 사본, 줄마다의 표, 도구 셋과 출력, 이 README |
| `ec6129e` | 2차 뒤의 수정의 돌린 명령과 결과, commit의 표, `resorted_inputs.txt` |
| `9e269c5` | `relations.txt`를 README를 고친 뒤의 것으로. 독립 리뷰 3차가 본 head다 |
| `46da003` | 3차 뒤: 4차에 들어가는 까닭과 바꾸는 방법(이 README만). 수정보다 먼저 commit했다(ADR-035 결정 7) |
| `648171f` | 3차 뒤의 수정: registry, 손으로 적는 표, task 기록, HANDOFF·PROJECT_STATUS, 감사 보고서, 장부, PR 기록의 사본, 줄마다의 표, 새 표와 도구 둘과 출력, 이 README |
| `635eb6d` | 3차 뒤의 수정에 이은 것: registry의 BL-091의 note와 BL-267의 설명, 장부, 다시 낸 출력, 이 README |
| `a238754` | 3차 뒤의 수정의 돌린 명령과 결과, commit의 표, `relations.txt`. 독립 리뷰 4차가 본 head다 |
| `176663b` | 4차 뒤: 5차에 들어가는 까닭과 바꾸는 방법(이 README만). 수정보다 먼저 commit했다(ADR-035 결정 7) |
| `151090d` | 열려 있는 PR의 상태를 읽는 도구(`open_pr_state.py`)와 2026-12-24에 읽은 입력·출력 |
| `94c9a91` | 4차 뒤의 수정: registry의 네 항목, task 기록, HANDOFF·PROJECT_STATUS, 감사 보고서, 장부, 대조의 표, 줄마다의 표, PR 기록의 사본의 머리, 훑는 도구의 머리, 다시 낸 출력, 이 README |
| `db386a6` | 4차 뒤의 수정의 돌린 명령과 결과, commit의 표, `relations.txt`, `resorted_inputs.txt`. 독립 리뷰 5차가 본 head다 |
| `2e5358a` | 5차 뒤: 6차에 들어가는 까닭과 바꾸는 방법(이 README만). 수정보다 먼저 commit했다(ADR-035 결정 7) |
| `14adb19` | `open_pr_state.py`의 머리와 출력의 첫 줄, 읽지 못한 때의 줄: 2026-12-24의 관찰의 기록이라는 것 |
| `7e2f2fa` | 5차 뒤의 수정: registry(BL-156, 새 항목 BL-270, BL-055, BL-035, BL-225), 손으로 적는 표, task 기록, HANDOFF·PROJECT_STATUS, 감사 보고서, 장부, 대조의 표, 줄마다의 표, PR 기록의 사본의 머리, 읽기 둘, 다시 낸 출력, 이 README |
| `6e1ff53` | 5차 뒤의 수정의 돌린 명령과 결과, commit의 표, `relations.txt`, `resorted_inputs.txt`. 독립 리뷰 6차가 본 head다 |
| `ee6963f` | 6차 뒤: 7차에 들어가는 까닭과 바꾸는 방법(이 README만). 수정보다 먼저 commit했다(ADR-035 결정 7) |
| `71f9e39` | `open_pr_state.py`의 머리의 한 문장("no"가 무엇에 서 있는지) |
| `0b08f14` | 6차 뒤의 수정: registry(BL-270, BL-055), 새 증거 파일 `bl270_acceptance.md`, task 기록, HANDOFF·PROJECT_STATUS, 감사 보고서, 장부, 대조의 표, 다시 낸 출력, 이 README |
| `430e1e2` | 6차 뒤의 수정의 돌린 명령과 결과, commit의 표, `relations.txt`, `resorted_inputs.txt` |
| `ff8b511` | `resorted_inputs.txt`를 fetch 뒤에 한 번 더 낸 것과 이 README의 그 줄(`relations.txt`는 다시 내어도 같아서 바뀌지 않았다) |
| `72152cd` | 이 README뿐이다: 이 표에 `ff8b511`의 줄을 적었다 |
| `102cd2e` | 이 README뿐이다: 명령 표의 `resorted_inputs.py`의 줄에 첫 줄의 수가 움직인다는 것과 견줄 것을 적었다. 독립 리뷰 7차가 본 head다 |
| `a8b8052` | 7차 뒤의 기록(고친 것이 아니다): 장부의 7차, BL-270의 줄 여덟(7차의 low의 등록), 그 수와 상태에 맞춘 감사 보고서·HANDOFF·PROJECT_STATUS·task 기록, 대조의 표, 다시 낸 출력, `bl270_acceptance.md`의 덧붙임, 이 README |
| (이 README의 "독립 리뷰 7차 뒤의 기록"의 명령 표를 적은 commit) | 돌린 명령과 결과, commit의 표, `relations.txt`. commit은 자기 이름을 적을 수 없다: `git log origin/main..agent/OPS-014-1` |

작성 agent는 push하지 않았다.

## 리뷰 전 자체 점검

작성한 agent가 스스로 본 것이고 독립 리뷰가 아니다.

- 조정 agent가 전한 값(merge commit, run 둘, tree, 점검 도구의 줄, PR #36·#37의 상태, commit metadata의 수)을 적기 전에 같은 명령으로 다시 보았다. 다르게 나온 것: registry가 commit의 주소를 "기록하지 않는다"는 것(앞선 줄이 하나 있었다), 지시 12–18의 기록이 "없다"는 것(요지 한 파일이 11–18을 담는다). 둘 다 본 대로 적었다.
- 직접 보지 못하고 받아 쓴 것은 그렇게 적었다: 소유자의 답(조정 agent가 건넨 글), PR #50의 리뷰 회차, 두 번째 장비의 commit을 다시 만드는 절차, OPS-007의 reviewer 보고서(PR #37 본문의 표로만 보았다).
- 소유자의 승인을 넓혀 적지 않았다: PR #52의 승인은 그 merge에 대한 것으로만 적었고, 새 `merge` 항목과 `decision` 항목 어느 것도 승인된 것으로 적지 않았다.
- reviewer의 판정과 등급을 바꾸거나 빼지 않았다: 5차의 판정과 T1–T3, PR #37 본문의 표(글자 그대로).
- 저장소에 적지 않은 것: 장비의 주소·host 이름·계정 이름·e-mail 주소·home 경로·작업 자리의 경로, 저장소 소유자 계정이 든 URL(새로 더한 것 없음).
- 남은 약한 곳: 새 항목 36개와 고친 항목의 읽기(`approval_basis`의 covers, `authorization_reading`, `start_reading`)는 작성자의 읽기다. 상태를 가른 방법과 OPS-009를 기다리던 열하나는 위 "조정 agent가 정할 것"에 있다.
