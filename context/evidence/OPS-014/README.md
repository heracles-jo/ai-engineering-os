# OPS-014: OPS-013의 backlog 변경 목록의 반영과 merge된 task의 기록 — 증거

작성한 agent의 기록이다(Claude Code, 2026-12-24). 독립 리뷰가 아니다. branch `agent/OPS-014-1`, base는 main `b0eca3d`(PR #52의 squash merge). 조정 agent가 시킨 일이고 범위는 [task 기록](../../ACTIVE_TASKS.yaml)의 OPS-014의 `acceptance`다((A)–(F)).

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

- 새 항목 32개(BL-235–BL-266). 목록의 이름(N-번호)과 id의 대응: [목록의 머리](../OPS-013/backlog_changes.md).
- 기존 항목 60개를 고쳤다. 상태·승인 구분·우선순위·목표가 바뀐 것은 열다섯이다: BL-035, BL-050, BL-151, BL-225와 READY로 다시 가른 열하나. 나머지 45개는 글만 바꿨다(note, 수용 기준에 더한 범위, 줄, 의존, 읽기). 항목마다의 변화: [`totals.txt`](totals.txt).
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
| BL-224 | member마다 task와 Phase를 적는다 | note에 member마다의 task와 Phase를 적었다. 항목을 Phase로 나누지 않았다. P2로 앞당긴 둘(`/sessions`, `/runs/:id`의 최소)은 BL-116(P2)에 더했다 | 항목을 나누는 것은 목록이 제안하지 않았다. 나눌지는 조정 agent가 정한다(아래) |
| BL-238(N-06)의 상태 | 구분만 적었다(`merge 때`) | BLOCKED | 그 일의 task(P2-007, P2-009)가 소유자의 결정 둘을 선행으로 둔다(task catalog의 그 줄): BL-236, BL-245 |
| BL-250(N-18)의 수용 기준 | "macOS·Linux·Windows의 CI에서 지난다" | Windows의 CI에서 보는 부분을 BL-245의 답 뒤로 조건을 걸었다 | 5차 리뷰의 T1 |
| 문서의 N-번호 | (없다) | BL-265: task catalog(1곳)와 차이 분석(24곳)의 N-번호를 id로 고친다 | 목록이 지난 기록이 되면 N-번호는 그 목록의 머리를 거쳐야 읽힌다. ADR-039의 한 곳은 ADR의 글이어서 그 항목의 범위에서 뺐다 |
| OPS-009를 기다리던 항목 열하나 | (없다) | BLOCKED → READY | 아래 "READY로 다시 가른 열하나" |
| BL-151, BL-055, BL-266, BL-168 | (없다) | 닫음 / 줄을 더함 / 새 항목 / 줄 번호 | 조정 agent가 더한 일(D, F, E)과 규칙 검사 R17이 main에서 내던 flag |

목록과 같게 적은 것 가운데 적어 둘 것: BL-050의 (나)는 목록의 제안대로 `no`에서 `merge`로 올렸다(가볍게 한 것이 아니다). BL-112의 목표 Phase는 목록이 적은 대로 P2를 고치지 않았다(소유자가 범위와 Phase를 정하기 전이다). 2절의 닫힌 묶음 둘(BL-090, BL-096)에서 줄을 떼는 것은 목록의 제안 그대로다: 그 묶음의 `verification_evidence`와 `approval_basis`의 covers가 든 한계의 번호를 남은 줄에 맞췄다(ADR-016 한계 17, ADR-028 한계 7을 뺐다).

### 상태를 정한 방법 (작성자의 읽기)

"소유자의 결정을 기다리는 일이 READY나 SCHEDULED로 개발에 들어가지 않는다"를 이렇게 적용했다. 조건의 원본은 registry의 그 항목과 task catalog의 그 task 줄이다: 아래는 그것을 어떻게 읽었는가이고 새 규칙이 아니다.

- `decision` ⇔ NEEDS_APPROVAL(R03).
- `no`·`merge`인 항목의 일 전체가 소유자의 답 뒤이면 BLOCKED이고 그 답을 `dependencies`에 적는다: BL-035, BL-238.
- 한 부분만 그 답 뒤이면 SCHEDULED로 두고, 그 부분을 `authorization_reading.bound`로 묶고 `dependencies`에 "그 답 전에는 … 시작하지 않는다"를 적으며 그 부분의 수용 기준을 조건으로 적는다: BL-237, BL-244, BL-250 등(묶인 부분을 적은 항목은 21개다).
- 글에 이름만 나오는 NEEDS_APPROVAL 항목(범위에서 뺀 것, 나온 자리)은 `names`에 그 쓰임을 적는다(R26).
- 장비가 없어 못 하는 검증은 BLOCKED이고 무엇이 없는지를 적는다: BL-247, BL-248, BL-264.
- Phase 진입 때 한 번에 묻는 결정(BL-017, BL-227을 Phase 진입의 조건으로 읽는 것)은 항목마다 묶지 않았다(ADR-036 한계 16).
- 새 항목과 목록이 든 항목 가운데 READY로 만든 것은 없다.

### READY로 다시 가른 열하나 (목록에 없는 일)

BL-010, BL-027, BL-058, BL-091, BL-123, BL-153, BL-156, BL-175, BL-212, BL-214(task OPS-010), BL-180(task OPS-011). 이 항목들의 `dependencies`는 "OPS-009(PR #48)가 main에 들어와 DONE으로 기록되는 것" 하나였고 활성화 조건은 "그 기록을 하는 변경에서 READY로 다시 가른다"였다. 그 기록은 PR #52가 main에 넣었는데(b0eca3d) 그 PR은 registry를 고치지 않았다. registry를 고치는 첫 변경이 이 변경이어서 여기서 했다(registry 규칙 3 "조건이 채워지는 변경에서 READY로 다시 가른다", ADR-036 적용 세부 6). `context/HANDOFF.md`의 굵은 문장이 같은 일을 약속하고 있었다.

- 승인 구분과 수용 기준은 그대로다. 소유자의 결정을 기다리는 항목이 아니다.
- task OPS-010과 OPS-011은 TODO이고 선행 task(OPS-009)는 DONE이다(R06).
- R25가 넷에서 낱말을 짚었다(BL-010, BL-058, BL-091, BL-123): 그 낱말이 환경이나 동의를 기다리는 것이 아니라 기록의 글을 가리킨다는 것을 `start_reading`에 적었다.
- **BL-123은 읽기가 필요했다**: registry 규칙 3은 오늘 시작할 수 있다고 적힌 항목이 드는 출처와 도구의 입력이 작업 tree나 원격의 ref에서 닿아야 한다고 적는다. BL-123은 원격에 없는 것(올리지 않은 local branch, 리뷰 보고서, 측정 도구)을 원격이나 증거에 닿게 하는 일이다: 그 규칙이 옮기라고 하는 구절이 이 항목에서는 일 전체다. READY로 적고 그 읽기를 note에 적었다. 맞지 않으면 BLOCKED로 되돌린다(아래 "조정 agent가 정할 것").
- BL-123을 기다리는 다섯(BL-084, BL-121, BL-122, BL-230, BL-232)은 BLOCKED 그대로다.

### 5차 리뷰의 low 셋 (T1–T3)

- T1: BL-250의 수용 기준에 조건을 걸었다. 그 항목의 `dependencies`와 `authorization_reading.bound`가 BL-245를 적는다. T1은 reviewer의 지적이지만 그 항목의 출처가 아니어서 `source_review_finding`이 아니라 note에 적었다.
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
- 등록하지 않은 것: 4차의 S6의 둘째 부분(GEMINI.md의 괄호)은 reviewer가 조치가 필요 없다고 적었고 gate 파일이다. 5차의 T1–T3은 위에서 닫았다. 그 밖의 지적은 PR #52 안에서 고쳤고 그 reviewer가 닫았다고 그 task의 `delivery.review`가 적는다: 작성 agent가 회차마다의 보고서를 다시 읽어 빠진 low가 없는지를 따로 확인하지는 않았다(5차의 두 보고서만 읽었다).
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

## registry의 수 (반영 전과 뒤)

명령: `python3 context/evidence/OPS-014/totals.py`(base는 origin/main `b0eca3d`). 출력: [`totals.txt`](totals.txt).

| | 반영 전 | 뒤 |
|---|---|---|
| 항목 | 234 | 266 |
| 열린 것 | 190 | 221 |
| NEEDS_APPROVAL | 89 | 99 |
| SCHEDULED | 55 | 72 |
| BLOCKED | 23 | 17 |
| READY | 19 | 30 |
| PARTIALLY_IMPLEMENTED | 4 | 3 |
| VERIFIED_DONE | 17 | 18 |
| DUPLICATE / SUPERSEDED / ACCEPTED_LIMITATION / REJECTED | 4 / 6 / 16 / 1 | 4 / 6 / 16 / 1 |
| 열린 `decision` / `merge` / `no` | 89 / 52 / 49 | 99 / 62 / 60 |
| 열린 Critical / High / Medium / Low / Enhancement | 2 / 34 / 77 / 71 / 6 | 2 / 41 / 88 / 85 / 5 |

## registry의 검사

| 검사 | main `b0eca3d` | 이 변경 |
|---|---|---|
| `python3 context/evidence/OPS-009/registry_rules_check.py` | exit 1, 걸린 것 1(R17: BL-168이 인용한 `docs/TASK_CATALOG.md`의 줄 번호. PR #52가 그 파일에 줄을 더해 31행의 글이 44행이 되었다) | exit 0, 규칙 스물일곱, 걸린 것 0: [`registry_rules_check.txt`](registry_rules_check.txt) |
| `python3 context/evidence/OPS-009/conservation_check.py` | exit 0, 걸린 것 0 | exit 0, 걸린 것 0: [`conservation_check.txt`](conservation_check.txt) |

보존 검사가 읽는 손으로 적는 표(`context/evidence/OPS-009/conservation_map.json`)를 고쳤다. 검사 script는 고치지 않았다.

- 더한 줄 하나(`splits`): BL-098의 후보 `sync_gate:p1-003d-accepted-limits`의 줄 `windows-stat`이 BL-035에 있다는 것과 그 까닭. 검사 E가 열린 항목의 후보의 줄이 다른 항목에 있으면 그 말을 요구한다.
- 뺀 줄 넷: BL-151을 닫자 그 항목의 줄 셋(`clauses`)과 그 후보의 줄 하나(`splits`)가 "더는 필요하지 않다"고 걸렸다(검사는 열린 항목만 본다). 뺀 글 그대로: [`conservation_map_removed.json`](conservation_map_removed.json).

검사가 보지 못하는 것: 새 항목과 고친 항목의 `approval_reason`·`approval_basis`의 covers·`protected_reading`·`authorization_reading`·`start_reading`은 작성자의 읽기다(ADR-036 한계 15). 검사는 인용한 글이 그 줄에 있는지와 이름마다 읽기가 있는지를 보고, 그 글이 그 일을 정말 덮는지는 보지 않는다.

## 조건을 적은 방법

승인과 선행 조건의 문장을 이 변경이 새로 짓지 않았다. 항목의 조건은 그 원본을 가리킨다: 소유자의 글은 파일과 줄로, task의 선행은 task catalog의 그 task 줄로, 별도 승인으로 남는 것은 ADR-039의 그 목록의 번호로, 승인 구분의 뜻은 ADR-036으로. 승인 대상을 승인된 것으로 적은 문장이 없다: `merge`인 새 항목마다 `approval_reason`이 "이미 승인된 내용"과 "닿는 보호 경로"를 가르고, 덮이지 않는 것은 범위에서 빼 `decision` 항목의 이름을 적었다.

## 조정 agent가 정할 것

작성 agent가 정하지 않았거나, 정했지만 읽기에 기댄 것이다.

1. **OPS-007의 DONE**: review의 YES는 PR #37 본문의 표에 기댄다(reviewer의 보고서는 저장소에 없다). 그 근거로 충분하지 않다고 보면 status를 되돌린다: 그러면 BL-151도 다시 연다.
2. **P1 gate 보고서**: Exit Criterion 18과 열린 High의 목록의 BL-151은 이 변경이 고치지 않았다. gate의 재판정 보고가 OPS-007의 DONE과 BL-151의 닫힘을 반영한다.
3. **READY로 가른 열하나**: 목록에 없는 일을 registry의 규칙을 따라 했다. 원하지 않으면 그 열하나를 되돌린다(한 묶음으로 되돌릴 수 있다). BL-123의 읽기(입력이 장비에만 있는 항목이 READY인가)는 따로 본다.
4. **BLOCKED와 SCHEDULED를 가른 방법**(위 "상태를 정한 방법"): 일 전체가 답 뒤이면 BLOCKED, 한 부분이면 SCHEDULED와 묶음. 한 부분이라도 답을 기다리면 BLOCKED로 두는 쪽을 원하면 BL-237, BL-244, BL-250 등이 바뀐다.
5. **ADR-039의 별도 승인 목록 가운데 자기 항목이 없는 것**: 그 목록의 3, 4, 5, 6, 12, 13, 14는 그것만 묻는 registry 항목이 없다(목록이 제안하지 않았다). 관련 항목이 "필요하다고 나오면 `decision` 항목으로 따로 올린다"고 적는 꼴이다. 지금 항목으로 둘지는 조정 agent가 정한다.
6. **BL-224**를 Phase로 나눌지.
7. **BL-266**의 꼴과 때: 기록이 없는 것이 아니라 요지 한 파일이라는 것을 적었고, 묻는 때를 "P1 gate 보고 전"으로 적었다(gate의 조건이 아니다).
8. **문서에 남은 N-번호**: task catalog와 차이 분석은 BL-265가 고친다. ADR-039의 한 곳은 범위 밖이어서 그대로다(목록의 머리의 표로 읽는다).
9. **손으로 적는 표**(`conservation_map.json`)를 고친 것: `context/evidence/` 아래의 입력 파일이고 gate 파일의 목록에 없다고 읽었다.
10. **BL-055**: registry에 앞선 줄이 있었다는 것. 받아들일지와 옛 branch를 지울지는 소유자의 결정으로 남는다.

## 돌린 명령과 결과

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

## commit

| commit | 내용 |
|---|---|
| `1c69130` | registry의 반영, task OPS-013·OPS-007의 delivery와 그 증거, 소유자 승인의 기록, 목록의 머리, HANDOFF·PROJECT_STATUS·감사 보고의 수, 이 directory |
| `32b0ae8` | `totals.py`와 `totals.txt`: 줄 끝의 공백 |
| (이 README의 이 두 절을 적은 commit) | 돌린 명령과 결과, commit의 표. commit은 자기 이름을 적을 수 없다: `git log origin/main..agent/OPS-014-1` |

작성 agent는 push하지 않았다.

## 리뷰 전 자체 점검

작성한 agent가 스스로 본 것이고 독립 리뷰가 아니다.

- 조정 agent가 전한 값(merge commit, run 둘, tree, 점검 도구의 줄, PR #36·#37의 상태, commit metadata의 수)을 적기 전에 같은 명령으로 다시 보았다. 다르게 나온 것: registry가 commit의 주소를 "기록하지 않는다"는 것(앞선 줄이 하나 있었다), 지시 12–18의 기록이 "없다"는 것(요지 한 파일이 11–18을 담는다). 둘 다 본 대로 적었다.
- 직접 보지 못하고 받아 쓴 것은 그렇게 적었다: 소유자의 답(조정 agent가 건넨 글), PR #50의 리뷰 회차, 두 번째 장비의 commit을 다시 만드는 절차, OPS-007의 reviewer 보고서(PR #37 본문의 표로만 보았다).
- 소유자의 승인을 넓혀 적지 않았다: PR #52의 승인은 그 merge에 대한 것으로만 적었고, 새 `merge` 항목과 `decision` 항목 어느 것도 승인된 것으로 적지 않았다.
- reviewer의 판정과 등급을 바꾸거나 빼지 않았다: 5차의 판정과 T1–T3, PR #37 본문의 표(글자 그대로).
- 저장소에 적지 않은 것: 장비의 주소·host 이름·계정 이름·e-mail 주소·home 경로·작업 자리의 경로, 저장소 소유자 계정이 든 URL(새로 더한 것 없음).
- 남은 약한 곳: 새 항목 32개와 고친 항목의 읽기(`approval_basis`의 covers, `authorization_reading`, `start_reading`)는 작성자의 읽기다. 상태를 가른 방법과 READY로 가른 열하나는 위 "조정 agent가 정할 것"에 있다.
