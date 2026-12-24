# OPS-015 증거 — Reference E(Claude Code Agent Monitor)의 추가와 소유자 지시 34의 기록

모두 작성한 세션(Claude Code, 조정 agent가 띄운 작성 agent)이 돌리고 적은 것이다. **작성자의 기록이고 독립 리뷰가 아니다.** 독립 리뷰의 결과는 PR에 적는다. 이 작업은 문서다: 제품 code, test, migration, 계약, workflow, 검증 script, 정책의 글, gate 파일을 바꾸지 않았다. **이 변경의 어느 문장도 Reference E나 E에서 본 것이 AEOS에 구현되어 있거나 지원된다는 뜻이 아니다.**

## 지시와 승인의 근거

- **소유자 지시 35**(2026-12-24, "AEOS Architecture Enhancement v1.4"). 원문의 기록은 [`context/audits/2026-12-24_OWNER_INSTRUCTION_35.md`](../../audits/2026-12-24_OWNER_INSTRUCTION_35.md)이고 이 branch가 더했다. Claude Code Agent Monitor를 다섯째 공식 Reference(E)로 더한다: "다음 프로젝트를 다섯 번째 Reference로 추가하는 것을 승인한다."
- 읽은 승인(지시 35 §7): "이번 지시 범위의 Reference E 추가, 기술 분석, 기존 설계 구체화, 관련 문서 및 Task 반영, Commit, Push, PR 생성과 기존 검증 조건 충족 후 Merge를 명시적으로 승인한다." 남는 것: "기존 Q1~Q30 변경, 새로운 외부 의존성 도입, 보안 경계 변경, 신규 과금 및 Breaking Change는 기존 별도 승인 정책을 유지한다." 이 변경에는 그 다섯에 드는 것이 없다고 작성자는 본다(문서뿐이고, 결정 1–8과 "별도 승인으로 남는 것"의 글을 고치지 않았다): 판단은 reviewer와 조정 agent가 한다.
- **소유자 지시 34**(2026-12-24, 개발 진행과 요구사항 반영의 점검). 원문의 기록은 [`context/audits/2026-12-24_OWNER_INSTRUCTION_34.md`](../../audits/2026-12-24_OWNER_INSTRUCTION_34.md)이고 이 branch가 더했다. 점검과 보고의 요청이다: "이번 요청은 기존 개발 목표나 우선순위를 변경하는 지시가 아니다." 정책을 바꾸는 글이 없어서 원문만 기록했다. 그 지시가 요청한 점검과 보고는 이 task의 일이 아니다.
- 지시 35 §7 "기존 PR #52 및 이후 변경사항의 실제 main 반영 여부를 확인한 후 기존 정책과 문서를 재사용한다.": 이 branch의 base는 origin/main `b0eca3d`이고 그 commit이 PR #52(OPS-013)의 squash merge다. 이 변경이 고친 문서(ADR-039, Reference 분석, 차이 분석, task catalog의 "Reference 기반 구현" 문단)는 그 commit에 있는 것이다. 그 뒤에 main이 움직였는지는 작성자가 보지 않았다: 조정 agent가 올릴 때 본다.
- 지시 35 §8 "이번 작업을 독립적인 대규모 분석 프로젝트로 확대하지 않는다.": 분석은 조사 agent가 한 번 한 것을 그대로 옮겼고 이 task에서 다시 하지 않았다. 새 ADR, 새 task, 새 요구사항 id를 만들지 않았다.

## commit

| commit | 내용 |
|---|---|
| `01e5329` | 소유자 지시 34·35의 원문 기록 |
| `7bc856a` | Reference 분석에 5절(Reference E)과 그 문서의 수 |
| `90a1668` | ADR-039에 "Reference E의 추가"와 날짜가 있는 주 셋 |
| `5cd6593` | 차이 분석에 6절 |
| `15930be` | task catalog의 "Reference 기반 구현" 문단에 Reference의 이름 하나, 그 아래에 "Reference E" 문단 |
| `66e1383` | ADR-039 "Reference E의 추가" 3의 읽기 (다)와 "바꾼 문서"의 한 구절(`90a1668`이 더한 줄 둘을 고쳤다) |
| 그 뒤의 commit(이 줄을 담았다) | 이 README, [`checks.py`](checks.py), [`checks_output.txt`](checks_output.txt) |

## 바꾼 파일과 까닭

base(`b0eca3d`)와의 차이다. 지운 줄은 Reference 분석의 여섯과 task catalog의 하나뿐이다: 수와 이름을 맞췄거나 E에 대한 문장을 이어 붙인 줄이다.

| 파일 | 더한 줄 / 지운 줄 | 한 일 | 까닭 |
|---|---|---|---|
| `context/audits/2026-12-24_OWNER_INSTRUCTION_34.md` | 175 / 0 | 원문의 기록(새 파일) | 소유자 지시의 원문은 그 directory에 글자 그대로 둔다(지시 33의 기록과 같은 꼴) |
| `context/audits/2026-12-24_OWNER_INSTRUCTION_35.md` | 435 / 0 | 원문의 기록(새 파일) | 같다 |
| `docs/architecture/REFERENCE_ANALYSIS.md` | 320 / 6 | 5절(5.1–5.9)을 더했다. 머리의 "Reference E의 추가"와 "읽는 법"의 "5절(Reference E)", "한눈에"의 E 줄, "8–9항의 수"의 E 줄과 합, "옮기면서 바꾼 것"의 E 목록, 부록의 한 줄. 고친 줄 여섯: 제목(이름 하나), "확인하지 못한 것 (넷에 공통)" → "(다섯에 공통)"과 그 아래 두 항목("네 프로젝트" → "다섯 프로젝트", 그리고 E에 대한 문장을 이어 붙였다), "한눈에" 아래의 문장(E가 차이 분석의 열에 없다는 것), 합의 줄(80 → 105) | 지시 35 §3 "분석 결과에는 다음 근거를 기록한다", §7의 문서 목록 |
| `docs/adr/ADR-039.md` | 62 / 0 | 절 "Reference E의 추가"(Reference 다섯의 표, 같은 정책, 지시 35 §6과 그 절의 대응, 가져오지 않는 기술과 걸리는 결정, 요구사항을 넘는 것, 바뀌지 않는 것). 날짜가 있는 주 셋("Reference 기반 구현 정책" 1항, 한계 16, "바꾼 문서")과 머리의 보완 한 줄 | 지시 35 §1·§4·§6·§7. 앞의 글을 고치지 않고 날짜와 함께 더했다 |
| `docs/architecture/COMMAND_CENTER_GAP.md` | 48 / 0 | 6절(E의 commit과 license, 2절의 줄 여덟에 E가 보태는 것과 빈 곳, 5절의 "넷을 함께 보아 얻은 것"에 E를 댄 것, 확인된 것이 아닌 것)과 머리의 한 줄 | 지시 35 §7. 1–3절과 5절은 시점 기록이어서 고치지 않았다. **어느 줄의 상태도 바꾸지 않았다** |
| `docs/TASK_CATALOG.md` | 3 / 1 | "Reference 기반 구현" 문단의 Reference 이름 목록에 E를 더했다(지운 한 줄이 이것이다). 그 아래에 "Reference E" 문단 하나 | 지시 35 §5 "다음 Task에 Reference E의 관련 분석을 연결한다". task를 더하지 않았고 표의 칸을 바꾸지 않았다 |
| `context/evidence/OPS-015/` | 새 directory | 이 README, 검사 script와 그 출력 | 증거 |

## 지시 35의 절과 바꾼 곳

| 지시 35 | 한 일과 그 자리 |
|---|---|
| §0 기존 개발 작업의 연속성 유지 | 문서만 바꿨다. P1의 범위, 진행 중인 task, gate, backlog registry, task 목록을 건드리지 않았다 |
| §1 공식 Reference E 추가 | ADR-039 "Reference E의 추가" 1(Reference 다섯의 표, E의 저장소·commit·license). Reference 분석의 제목, "한눈에", 5.1 |
| §2 주요 분석 대상 | Reference 분석 5.4(영역별로 E가 실제로 하는 것과 하지 않는 것). 그 목록은 볼 것의 목록이고 요구사항이 아니다(ADR-039 "Reference E의 추가" 5). 요구사항 id를 더하지 않았다 |
| §3 실제 Source Code 분석 의무 | Reference 분석 5.1(URL, commit), 5.2(확인한 파일과 깊이), 5.3(module, interface, function), 5.4(내부 동작), 5.5(장점과 한계: 관점 열), 5.6·5.8(AEOS와의 차이, 채택·바꿔서 채택·채택하지 않음과 근거), 5.9(ADR, Requirement ID, Task ID), 5.7(확인하지 못한 것: "실제로 확인하지 않은 구현이나 동작을 확인한 것으로 기록하지 않는다.") |
| §4 통합 원칙 | ADR-039 "Reference E의 추가" 4(가져오지 않는 기술 여덟과 걸리는 결정). 새 원칙을 적지 않았다: 지시가 든 원칙은 결정 2–8과 명세에 이미 있다(아래 "작성자의 읽기" 8) |
| §5 Phase별 task 연계 | Reference 분석 5.9의 "관련 task" 표, task catalog의 "Reference E" 문단, ADR-039 "Reference 기반 구현 정책" 1항의 주. 지시가 든 열두 id는 모두 catalog에 있다(번호는 같고 이름이 다르다). P2-004와 P3-003에는 E에 대응하는 구현이 없다고 적었다. "P4 이후"의 일곱 항목은 Reference 분석 5.9의 끝 문단에 가장 가까운 자리만 적었다 |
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
| 관련 Backlog | **적용하지 않았다.** 제안만 적었다 | 아래 "backlog 후보". registry(`context/BACKLOG.yaml`)는 이 task가 고치지 않는다: 열려 있는 다른 변경이 그 파일을 고치고 있어서 조정 agent가 그 뒤에 적용한다 |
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

E의 분석은 조사 agent가 이 task 전에 한 번 한 것이다. 그 기록은 이 저장소에 파일로 넣지 않았고, 저장소에 필요한 것을 Reference 분석 5절과 이 README에 옮겼다. **작성 agent는 그 분석을 다시 하지 않았다.** 작성 agent가 E의 clone에서 한 것은 아래 "돌린 검사"의 셋(clone의 상태, 인용한 자리의 대조, 식별자의 대조)과 Reference 분석 "옮기면서 바꾼 것"이 적은 줄 번호 넷의 확인뿐이다(읽기만 했다).

### 읽은 깊이

조사 agent의 표 그대로다(Reference 분석 5.2와 같다). 깊이가 `머리`, `목록`, `grep`, `이름만`인 것은 그만큼만 본 것이다.

| 영역 | 읽은 것 | 깊이 |
|---|---|---|
| hook 설치·전달 | `scripts/install-hooks.js` 1–226, `scripts/hook-handler.js` 전체, `scripts/hook-transport.js` 전체 | source + test(`hook-handler.test.js`·`hook-transport.test.js`의 case 이름. `install-hooks.test.js`는 describe 이름만) |
| hook 처리와 상태 규칙 | `server/routes/hooks.js` 86–274, 536–1110 전문, 1110–1440 주석·호출, 1502–1700 | source + test(`awaiting-subagent-guard.test.js` 머리와 case 넷, `api.test.js` grep 1건) |
| watchdog·liveness | `server/routes/hooks.js` 1658–2165의 상수·주석·분기, `server/lib/session-liveness.js` 1–75와 함수 목록 | source 일부 + test(`session-liveness.test.js` 머리와 case 이름). census·async test는 읽지 않았다 |
| 사용량 중복 제거 | `server/lib/token-usage.js` 1–160, `server/lib/transcript-cache.js` 1–40·528–566·grep, `server/db.js` 2128–2166 | source + test(`usage-dedup.test.js` 머리와 case 열하나). `usage-dedup-import`·`token-baseline`의 test는 이름만 |
| subagent 귀속 | `server/routes/hooks.js` 684–748·839–895·1572–1625, `server/db.js` 2005–2026 | source + test(`subagent-attribution.test.js` 머리와 describe) |
| 알림 규칙 | `server/lib/alerts.js` 1–60, 105–146, 262–311 | source 일부. test는 describe 이름만 |
| task 진행 | `server/lib/task-progress.js` 1–58과 함수 목록 | 머리와 목록만. test는 읽지 않았다 |
| workflow 수집·분석 | `server/lib/workflow-ingest.js` 1–50과 함수 목록, `server/routes/workflows.js` 함수 목록과 544–560·584–600·675–726 | 머리·목록·함수 셋. test는 읽지 않았다 |
| 저장소 | `server/db.js` 135–137, 160–244, index 목록(grep) | table 넷의 정의. migration은 읽지 않았다 |
| 실시간 전달 | `server/websocket.js` 전체, `client/src/hooks/useWebSocket.ts` grep | source |
| 접근 통제 | `server/lib/security.js` 1–40과 함수 목록 | 머리와 목록만 |
| Codex·Cursor | `scripts/install-codex-hooks.js` 13–60, `scripts/codex-hook-handler.js` 전체, `server/routes/hooks.js` 1436–1500, `server/lib/codex-ingest.js`·`codex-process-overlay.js`·`cursor-state-db.js`의 머리, `scripts/install-cursor-hooks.js` grep | 머리만 |
| CLI를 띄우는 기능 | `server/routes/run.js` 1–30과 route 목록, `server/lib/run-spawner.js` 1–34와 grep, `server/lib/codex-app-server.js` 1–26 | 머리와 grep만 |
| client 화면 | `client/src/pages/KanbanBoard.tsx` 1–30·278–290·400–445, `SessionDetail.tsx`·`Workflows.tsx` grep, `client/src/components/workflows/`의 파일 이름 | 일부. component 본문은 읽지 않았다 |
| README·docs·wiki | 없다 | 읽지 않았다 |

### 확인하지 못한 것

조사 agent의 목록 그대로다(Reference 분석 5.7과 같다). **이 목록의 어느 것도 저장소의 어느 문서에 확인된 것으로 적지 않았다.**

- **공식 hook 문서는 요약하는 도구를 거쳐 읽었고 끝의 8,565자를 읽지 않았다.** field의 이름과 version의 조건은 원문과 실제 CLI로 다시 확인해야 한다(P2-002). `Stop`의 `stop_reason`은 요약에서 찾지 못했다.
- **E의 test는 머리말과 case의 이름을 읽었고 본문의 단언은 읽지 않았다. test를 실행하지 않았다**: 이 절의 어느 문장도 test가 지난다는 뜻이 아니다.
- CLI를 띄우는 기능(5.4 (사))은 머리말과 grep으로만 보았다: `server/lib/run-spawner.js`·`codex-run-spawner.js`·`server/routes/run.js`의 본문, 권한 mode가 실제로 어떻게 정해지는지, 취소의 동작을 확인하지 않았다.
- 읽지 않은 source: `server/lib/task-progress.js`·`workflow-ingest.js`의 본문, `server/routes/workflows.js`의 대부분, `server/lib/codex-ingest.js`(1836줄)·`cursor-ingest.js`·`remote-sync.js`의 본문, `server/index.js`, `server/routes/sessions.js`, `cc-discovery.js`·`cc-mutate.js`(설정 화면의 server 쪽), client component의 본문, `mcp/`, `plugins/`, `statusline/`, `vscode-extension/`, `desktop/`, `monitoring/`.
- `server/routes/hooks.js`의 1110–1440과 1700–2165는 주석과 분기만 읽었다. 줄 번호에 "부근"이라고 적은 곳은 그 범위 안이라는 뜻이다.
- E의 README와 문서가 주장하는 기능의 목록을 읽지 않았다. "주장하지만 없는 기능"을 가려내지 않았다.
- Codex와 Google 계열 CLI의 공식 hook·event 지원은 조사하지 않았다(P2-003, P2-004).
- AEOS 쪽: Worker의 heartbeat와 재접속은 파일이 있는 것만 보았다. 차이 분석의 `IMPLEMENTED_AND_VERIFIED` 표시를 조사 agent가 다시 검증한 것이 아니다.
- 실행하지 않았으므로 실제 동작은 모른다. 주기, 상한, 창의 크기는 code에 적힌 값이다.
- agent에게 하는 지시로 읽히는 글: root의 `AGENTS.md`, `CLAUDE.md`, `llms.txt`는 열지 않았다. 읽은 파일의 주석 가운데 지시로 읽히는 것은 없었다고 조사 agent가 적었다.

이 가운데 저장소의 글에 표시를 붙여 둔 것:

- **공식 hook 문서와의 대조.** 조사 agent는 그 문서를 요약하는 도구를 거쳐 읽었다(page의 글자 308,565 가운데 앞 300,000이 그 도구에 들어갔고 끝 8,565는 읽지 않았다). Reference 분석은 그 대조에서 온 문장마다 **[요약]**을 붙였고(5.4 (자), 5.7, 5.8), ADR-039 한계 16과 차이 분석 6절의 "확인된 것이 아닌 것"이 같은 것을 적는다. **P2-002가 공식 문서의 원문과 실제 CLI로 다시 확인한다.** 그 전에는 그 대조의 어느 줄도 설계의 근거가 아니다.
- **E의 test.** 실행하지 않았다. 머리말과 case의 이름까지만 읽었다. 저장소의 어느 문장도 E의 test가 지난다고 적지 않는다.
- **(b)의 표시.** CLI의 transcript·session·rollout 파일, 상태 DB, process 목록에서 온 값은 Reference 분석 5절에서 (b)로 표시했다. AEOS는 그 출처를 쓰지 않는다(ADR-039 결정 4).

### 조사 기록의 번호와 참-n·피-n

조사 기록은 E의 기술 스물다섯에 1–25의 번호를 붙였다. Reference 분석 5.6과 5.8은 1–4절의 꼴에 맞춰 다시 붙였다: 조사가 "채택하지 않음"으로 적은 일곱이 피-n이고 그 밖의 열여덟이 참-n이다. "조사의 판정"은 조사 기록의 글 그대로이고, "판정"은 작성 agent가 Reference 분석의 "판정의 뜻"에 따라 AEOS의 결정 문서에 대어 적은 것이다. 둘이 다르면 "판정"이 기준이다(Reference 분석 5.8).

| 조사 기록의 번호 | Reference 분석의 줄 | 생각 | 조사의 판정 | 판정 |
|---|---|---|---|---|
| 1 | 참-1 | 기다림에 이유를 붙이고, 어느 event가 어느 기다림을 풀 수 있는가를 규칙으로 두는 것 | 바꿔서 채택 | 갈림 |
| 2 | 참-2 | main이 사용자를 기다리는 동안 subagent의 활동이 그 표시를 지우지 못하게 하는 guard | 바꿔서 채택 | 갈림 |
| 3 | 참-3 | `notification_type`으로 사용자가 해야 하는 일인가를 가르는 것(`quota_auto_resume_*` 포함) | 채택(규칙) | 갈림 |
| 4 | 피-1 | 모르는 `Notification`을 message 문장의 정규식으로 판정하는 것 | 채택하지 않음 | 채택하지 않음 |
| 5 | 참-4 | `SessionStart`의 `source`가 `compact`면 상태를 바꾸지 않는 것 | 채택(규칙) | 대응하는 결정 없음 |
| 6 | 참-5 | 끝난 session에 늦게 온 event가 그 session을 되살리는 것 | 바꿔서 채택 | 대응하는 결정 없음 |
| 7 | 참-6 | hook의 전달이 CLI를 막지 않는 것(보내고 잊기) | 바꿔서 채택 | 바꿔서 채택 |
| 8 | 참-7 | hook 설치의 안전 규칙 셋(자기 항목만 바꾼다, handler가 없으면 무동작, container 안에서는 거절) | 대응하는 결정 없음 → 결정 대기 | 대응하는 결정 없음 |
| 9 | 피-2 | transcript에서 token 사용량을 읽는 것 | 채택하지 않음 | 채택하지 않음 |
| 10 | 참-8 | 사용량 중복 제거(key는 provider의 message id, 마지막 기록이 맞다, 한정된 창) | 바꿔서 채택 | 대응하는 결정 없음 |
| 11 | 참-9 | 줄어든 총량을 baseline으로 보존하는 것, "한 값에 writer 하나" | 바꿔서 채택 | 대응하는 결정 없음 |
| 12 | 참-10 | 가격 bucket(model·speed·geo·tier)과 계산한 비용 | 바꿔서 채택 | 갈림 |
| 13 | 피-3 | transcript를 다시 읽어 오류와 취소를 아는 watchdog | 채택하지 않음 | 채택하지 않음 |
| 14 | 참-11 | 오류는 끝에 남아 있을 때만 오류로 두고, 같은 오류는 내용으로 한 번만 세는 것 | 채택(규칙) | 갈림 |
| 15 | 참-12 | working인데 오래 조용할 때의 판정에서 빼는 조건 | 바꿔서 채택 | 갈림 |
| 16 | 참-13 | probe의 세 값("알 수 없으면 아무것도 바꾸지 않는다")과, process 목록으로 생존을 판정하는 방법 | 채택(원칙) / 채택하지 않음(방법) | 갈림 |
| 17 | 참-14 | 종료의 유실을 watchdog이 닫고 "만들어 낸 종료"로 남기는 것, 잘못 닫으면 다음 event가 되살리는 것 | 바꿔서 채택 | 갈림 |
| 18 | 참-15 | 알림 규칙과 범위별 cooldown, 수집의 길 밖에서 하는 평가 | 바꿔서 채택 | 갈림 |
| 19 | 참-16 | frame은 신호이고 자료는 다시 읽는 것, 화면이 짧은 창으로 묶어 다시 읽는 것 | 이미 있음 + 채택(묶음) | 갈림 |
| 20 | 참-17 | agent의 tree, session의 drill-down, agent별 Kanban | 바꿔서 채택 | 갈림 |
| 21 | 참-18 | 분석 화면(tool의 흐름, model의 위임, 오류의 전파, subagent의 효과, compaction의 영향, 동시 실행, 협업 network) | 대응하는 결정 없음 | 대응하는 결정 없음 |
| 22 | 피-4 | subagent의 JSONL, workflow journal, Codex의 rollout과 상태 DB, Cursor의 상태 DB를 읽는 것 | 채택하지 않음 | 채택하지 않음 |
| 23 | 피-5 | hook payload 전체와 prompt의 앞부분을 저장하는 것 | 채택하지 않음 | 채택하지 않음 |
| 24 | 피-6 | 인증이 없는 기본값, 공유 token 하나로 하는 원격 수집(SSH로 끌어오는 길 포함) | 채택하지 않음 | 채택하지 않음 |
| 25 | 피-7 | CLI를 `-p`와 stream-json으로 띄우는 기능과 느슨한 기본 권한 mode | 채택하지 않음(새것 없음) | 채택하지 않음 |

### 보고 일곱 항목 (지시 35 §8)

조사 agent의 기록을 옮긴 것이다. 번호는 지시 35 §8의 순서다. 작성 agent가 더한 것: 1과 4의 끝 문장, 5의 P3-002(조사 기록의 표에는 있고 그 항에서 빠져 있었다), 6의 끝 항목(조사 기록의 표가 "채택하지 않음"으로 적은 것이다)과 가리키는 자리. 3의 "AEOS에 이미 구현된 부분"은 조사 agent가 base의 tree에서 읽은 것이고 작성 agent가 다시 검증하지 않았다.

1. **추가로 발견한 유용한 기술.** 기다림의 이유를 싣고 "어느 event가 어느 기다림을 풀 수 있는가"를 actor로 가르는 guard, hook이 준 종류 값(한도가 풀린 뒤의 자동 재개에 대한 값 셋 포함)에 의한 분류, 실행 중 compaction의 예외, provider의 message id를 key로 한 사용량 중복 제거와 줄지 않는 총량, "알 수 없으면 바꾸지 않는다"는 probe의 세 값, 지나간 오류가 상태를 붙잡지 않는 규칙. 어느 것도 AEOS에 구현된 것이 아니다: 판정은 Reference 분석 5.8에 있다.
2. **A–D와의 차별점.** A–C는 CLI를 직접 띄워 구조화된 stream으로 몰고, D는 terminal과 telemetry 수신이다. E의 중심은 사용자가 따로 돌리는 CLI를 hook으로 관측하는 것이다(직접 띄우는 기능도 있으나 A–C와 같은 방식이고 조사는 머리말과 검색에 걸린 줄로만 보았다). 상태 규칙의 사고 이력이 주석과 회귀 test에 남아 있다. 반면 hook이 주지 않는 것(사용량, 취소, 오류, subagent의 tool)은 transcript와 process 목록으로 메운다.
3. **AEOS에 이미 구현된 부분.** event의 순번, 변경과 같은 transaction에서의 기록, 이어 받기, resync, 느린 reader 끊기(조사는 이 부분이 E보다 강하다고 적었다). 계약의 글로는 세션 상태 열일곱, 생존과 진행의 분리, SUSPECTED_STALL, 값 구분 넷이 이미 있다. **세션·run·hook·사용량의 code는 아직 없다(P2).**
4. **추가로 반영할 설계·개발 사항.** 새 요구사항이 아니라 기존 task가 계약을 정할 때 볼 것이다: event 종류와 actor id의 자리(P2-001), 기다림을 푸는 규칙과 되살리는 규칙(P2-012), 사용량 중복 제거의 key와 baseline(P2-013), 정체 표시에서 빼는 조건과 알림의 cooldown(P3-005). Reference 분석 5.8이 "대응하는 결정 없음"으로 적은 자리들이고, 이 변경은 그것을 요구사항이나 수용 기준으로 만들지 않았다.
5. **관련 task와 Phase.** 지시의 열두 id가 모두 catalog에 있다. 더 닿는 것은 P2-005, P2-006, P2-008, P3-002, P6-004다. P2-004와 P3-003에는 E에 대응하는 구현이 없다. 표는 Reference 분석 5.9다.
6. **채택하지 않는 기술과 사유.** transcript·rollout·상태 DB·process 목록 읽기(공개 계약이 아닌 자료), 문장 정규식에 의한 상태 판정, hook payload 전체와 prompt의 저장, 추론에 의한 subagent 귀속, 인증 없는 기본과 공유 token의 원격 수집, Node·SQLite·express의 stack, CLI를 `-p`로 띄우는 기능. 걸리는 결정은 ADR-039 "Reference E의 추가" 4의 표다.
7. **일정에 미치는 영향.** 없다. P1의 범위에 더하는 것이 없고 새 task도 없다. P2-002가 시작할 때 볼 공식 hook의 확인 목록(Reference 분석 5.4 (자))이 생겼을 뿐이다. 소유자의 결정이 필요한 것은 아래 backlog 후보 둘이고 둘 다 뒤 Phase의 것이다. hook을 받는 길은 이미 BL-077·BL-227의 답을 기다리고 있다.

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

## backlog 후보 (적용하지 않았다)

**아래는 제안이다. registry(`context/BACKLOG.yaml`)에 적용하지 않았고, 이 task는 그 파일을 고치지 않는다.** 적용은 조정 agent가 ADR-036의 절차로 따로 한다. 분류는 ADR-036 결정 6과 적용 세부 3에 대어 본 작성 agent의 읽기이고(조사 agent의 읽기와 같다), 적용할 때 다시 본다. 항목의 번호는 적용할 때 붙는다.

| 후보 | 제안하는 값 | 까닭 |
|---|---|---|
| **분석 화면 일곱**: tool의 흐름, model의 위임, 오류의 전파, subagent의 효과, compaction의 영향, 동시 실행의 timeline, 협업 network | category `feature`, priority `Enhancement`, status `NEEDS_APPROVAL`, `approval_required: decision`, target은 소유자의 답에 달렸다(가장 가까운 자리는 P6-004와 P3-008). 근거: 지시 35 §2의 "Observability 및 Analytics"·"Command Center 및 UI/UX", Reference 분석 5.8의 참-18. 관련 요구사항: CC-08(가장 가까운 것이고 그 요구사항에 이 화면들은 없다) | 새 제품 요구사항이다(적용 세부 3: 새 제품 요구사항이 들어 있으면 `decision`). 하위 요구사항과 UI 명세의 화면 열아홉에 없다. 물을 것: 이 화면들을 요구사항으로 들일지, 들인다면 어느 Phase에. 답 전에 볼 것: E의 값 가운데 여럿이 CLI의 transcript에서 온다(AEOS가 쓰지 않는 출처다). 공식 event만으로 그 값을 채울 수 있는지가 먼저이고, 채울 수 없는 값은 UNSUPPORTED다 |
| **사용자가 만드는 알림 규칙과 webhook 전달** | category `feature`, priority `Enhancement`, status `NEEDS_APPROVAL`, `approval_required: decision`, target은 소유자의 답에 달렸다(가장 가까운 자리는 P3-005). 근거: Reference 분석 5.8의 참-15. 관련 요구사항: CC-07(가장 가까운 것이고 그 요구사항에 이 기능은 없다) | 새 제품 요구사항이고, webhook으로 밖에 보내는 것은 외부 전송이다(AGENTS.md: 권한·승인 없이 금지). 알림이 watchdog의 기본 조치라는 것과 알림의 중복을 줄이는 것은 이미 명세에 있고 이 후보의 범위가 아니다 |

새 항목으로 제안하지 않는 것:

| 것 | 까닭 |
|---|---|
| Worker가 Claude Code의 hook을 받는 길(사용자의 CLI 설정에 hook을 적어 넣는 설치 포함) | 새 항목이 아니다. BL-077(승인된 실행 파일의 동기화는 승인 절차가 생긴 뒤)과 BL-227(실제 provider를 부르기 전의 소유자의 인증과 승인, 소유자의 실제 Runtime 설정에 쓰는 검증)이 그 결정을 이미 가지고 있다. 제안: 두 항목의 `note`에 Reference 분석 5.8의 참-7을 자료로 잇는 한 줄. 두 항목의 상태와 구분은 그대로다 |
| 공식 hook event의 종류를 capability snapshot에 싣는 것 | P2-001과 P2-002의 범위 안이다(`no`). 새 항목이 필요 없다. 어느 종류가 있는지는 P2-002가 공식 문서의 원문으로 확인한다 |
| Reference 분석 5.8이 "대응하는 결정 없음"으로 적은 규칙들(기다림을 푸는 규칙, 사용량 중복 제거의 key, 끝난 세션을 되살리는 규칙 등) | 기존 요구사항(CC-06, CC-07) 안에서 그 task가 계약을 정할 때 보는 것이다. 새 기능이 아니어서 항목으로 만들지 않았다. Reference 분석 5.9의 표가 그 task를 든다 |

## 돌린 검사와 결과

모두 이 branch의 작업 tree에서 작성 agent가 돌렸다. commit을 적지 않은 줄은 이 README를 담은 commit 직전의 tree다.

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

하지 않은 것: E를 실행하지 않았고 E의 test를 돌리지 않았다. 공식 문서를 다시 읽지 않았다(P2-002의 일이다). 독립 리뷰는 작성자가 하지 않는다.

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

지시와 명세가 글자로 정하지 않아 작성 agent가 정한 것이다. 틀렸으면 고친다. **1–3은 소유자의 글의 뜻에 대한 읽기여서 소유자의 확인을 구한다**(ADR-039 "Reference E의 추가" 3에도 적었다).

1. **"장애 상황 테스트"**(지시 35 §6의 7 "단위, 통합, 회귀 및 장애 상황 테스트"). 그 기능에 장애의 처리가 있는 task가 하는 것으로 읽었다. 이 문장이 gate 조건이나 merge 조건을 더하지 않는다고 읽었다(ADR-039 "Reference 기반 구현 정책" 6항).
2. **"Test Code 확인"**(§6의 3). Reference의 test를 읽는 것으로 읽었다: 실행하지 않는다.
3. **관점 열**(§3 "다음 관점에서 기술적으로 분석한다"). 지시 32의 일곱에 "데이터 정합성", "Event 처리 및 중복 방지", "테스트 전략 및 회귀 방지"가 더해진 것이다. E의 분석에 대한 것으로 읽었다: task가 E의 그 기능을 더 분석할 때에도 E에 대해서는 그 열로 본다. 정책의 일곱 관점과 네 기준의 글은 고치지 않았고, A–D를 열 관점으로 다시 분석하라는 뜻으로 읽지 않았다.
4. **판정의 열 둘.** 조사 기록의 판정("그 기술이 AEOS에 쓸 만한가")과 Reference 분석의 "판정의 뜻"("AEOS의 결정 문서에 같은 쪽의 결정이 있는가")은 같은 낱말을 쓰지만 뜻이 다르다. 조사의 글을 고치지 않고 "조사의 판정" 열에 두고, 문서의 뜻에 따른 "판정" 열을 작성 agent가 따로 적었다. 수는 "판정" 열로 센다. 조사가 "채택"으로 적은 넷이 "판정" 열에서 채택이 아닌 것은 AEOS에 그 결정이 아직 없거나 한 줄에 여러 판정이 섞여서다.
5. **번호를 다시 붙인 것.** 조사 기록의 1–25를 참-1–18과 피-1–7로 옮겼다(1–4절의 꼴). 대응은 위 표다.
6. **ADR-039에 더한 방식.** 결정과 정책의 글을 고치지 않고 날짜가 있는 절 하나와 주 셋을 더했다. 배경, 대안 1, 한계 13의 "넷"은 이력으로 두었다. "Reference E의 추가"에서 따옴표 안은 소유자의 글이고 밖은 작성 agent의 읽기다. E의 기술을 기존 결정에 대어 놓은 표(4)는 새 결정이 아니다.
7. **지시 35 §6의 "아직 그 절에 없는 것"이 있는가.** 순서 여덟은 그 절의 항과 단계에 하나씩 대응하고, "재사용", "다섯 전체를 반복 분석하지 않는다", "검토만으로 완료하지 않는다"는 3항, 1항·5항, 2항의 7단계·6항에 이미 있다고 읽었다. 그래서 정책에 항을 더하지 않고 소유자의 문장과 대응만 남겼다.
8. **지시 35 §4의 원칙 열하나.** 새 규칙으로 적지 않았다. 넷은 "Reference E의 추가"가 기존 결정에 대어 인용했다("CLI 내부 비공개 데이터 및 세션 파일 직접 분석 금지", "전체 대화 및 민감한 Prompt의 기본 수집 금지", "Terminal 출력 문자열만으로 실행 상태 확정 금지", "검증되지 않은 외부 설치 Script 실행 금지"). 나머지 일곱(공식 CLI·SDK·Hook·API 우선, credential 수집 금지, 지원 여부를 capability로 구분, 공식으로 지원되지 않는 제어 방식 금지, 경과 시간이나 CPU 사용량만으로 강제 종료 금지, license 정책 준수, source code와 UI asset의 복사 금지)은 ADR-039 결정 2·4–7이 이미 적는 것으로 읽었다. 문장마다의 대조표는 만들지 않았다.
9. **task catalog.** 그 문서에는 task마다 Reference를 적는 칸이 없다: Reference와 task의 색인은 Reference 분석의 "관련 task" 표가 가진다(1–4절의 9항). 그래서 표에 칸을 더하지 않고 문단 하나로 E의 표를 가리켰다. P2-004와 P3-003은 지시가 든 id이지만 E에 대응하는 구현이 없어 "E는 그 둘의 관련 Reference가 아니다"라고 적었다. P3-002는 지시가 들지 않았으나 E의 표에 있다(가격 bucket과 budget).
10. **차이 분석.** 1–3절과 5절은 시점 기록이어서 고치지 않고 6절을 더했다. 2절의 "Reference" 열의 글자는 A–D 그대로다. "빈 곳"이라고 적은 것은 Reference 분석 5.8의 "대응하는 결정 없음"이고 상태가 아니다.
11. **"한눈에"의 E 줄.** A–D의 줄은 조사가 연 파일의 수를 적는다. E의 조사 기록은 수를 세지 않고 영역별 표를 주었다: 수를 지어내지 않고 "수를 센 기록이 없다"고 적었다.
12. **그 프로젝트의 글자 그대로의 문구.** 주석의 짧은 인용 둘, CI job의 이름 하나, 값의 이름에 붙은 말 하나를 설명으로 바꿨고, process를 찾는 OS 명령의 표기를 "process 목록"으로 바꿨다(Reference 분석 "옮기면서 바꾼 것"). 식별자와 `파일:줄`은 남겼다.
13. **backlog 후보의 분류.** 둘 다 `decision`으로 읽었다(새 제품 요구사항. 하나는 외부 전송도 든다). hook을 받는 길은 새 항목이 아니라 BL-077·BL-227의 자료로 읽었다.
14. **요구사항 id.** 새 id를 만들지 않았다. Reference 분석 5.8이 쓰는 id는 PRD의 CC-01–CC-08과 XP-02다. `docs/TRACEABILITY.csv`에 줄을 더하지 않았다: 요구사항이 늘지 않았고 어느 검사도 그 줄을 요구하지 않았다.

## 알려진 한계

- **공식 hook 문서와의 대조는 확인된 것이 아니다**(위 "확인하지 못한 것"). P2-002가 다시 확인한다.
- E를 실행하지 않았고 E의 test를 돌리지 않았다. 동작에 대한 문장은 조사가 code에서 읽은 것이다.
- 작성 agent는 E의 분석을 다시 하지 않았다. Reference 분석 5절의 서술이 맞는지는 조사 agent의 읽기에 달려 있고, 작성 agent의 대조는 인용한 자리와 식별자가 있다는 것까지다.
- "판정" 열은 작성 agent가 AEOS의 결정 문서를 읽어 적은 것이다: 독립 reviewer가 그 열을 결정 문서에 대어 보아야 한다.
- backlog 후보는 적용되지 않았다. `context/ACTIVE_TASKS.yaml`, `context/HANDOFF.md`, `context/PROJECT_STATUS.md`에 OPS-015의 기록이 없다: 조정 agent가 더한다.
- 받은 원문 파일과 조사 기록은 저장소에 없다. 원문은 기록의 `text` 블록이 그 글이고, 조사 기록에서 저장소에 필요한 것은 Reference 분석 5절과 이 README에 있다.
- 이 README는 자체 검증의 기록이다. 독립 리뷰가 아니다.
