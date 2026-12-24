# 개발 방식 전환 gate (Development Transition Gate)

- 근거: [ADR-020](adr/ADR-020.md), POL-029 · 상태: **조건 열 개 모두 NOT_RUN.** P3가 끝날 때 검증한다.
- 이 gate는 기존 P3 gate([ROADMAP](ROADMAP.md))를 대신하지 않는다. 둘 다 통과해야 한다.

## 무엇을 정하는가

P3까지는 Claude Code가 이 저장소를 개발한다. 이 gate를 통과하고 P3→P4 전환의 조건([ADR-038](adr/ADR-038.md) 결정 5)이 모두 채워지면(2026-12-24 전에는 "사용자가 P4 진입을 승인하면"이었다: 아래 "승인과 그 뒤"), AI Engineering OS 자신을 관리 대상 project로 등록하고(P4-000) 그 뒤의 개발을 내부 Orchestrator와 여러 provider로 한다([Multi-AI 개발 정책](MULTI_AI_DEVELOPMENT_POLICY.md), [자체 개발 runbook](SELF_DEVELOPMENT_RUNBOOK.md)).

## 조건

| ID | 조건 | 무엇으로 증명하는가 | Task | 정책·명세 |
|---|---|---|---|---|
| TG-01 | Claude Code 실제 연동 | 승인된 surface로 Orchestrator가 task를 시작·중단하고 결과와 오류를 받은 실행 기록. P2의 아홉 항목(아래) 결과 | P2-002, P3-006 | POL-005, POL-012, RUNTIME |
| TG-02 | Codex 실제 연동 | 같은 것, Codex로 | P2-003, P3-006 | POL-005, POL-012, RUNTIME |
| TG-03 | 여러 provider의 협업 실행 | 한 workflow 안에서 서로 다른 provider 둘 이상이 각자 task를 끝낸 기록(Decision, attempt, 결과) | P3-006 | POL-006, POL-010, ORCHESTRATION |
| TG-04 | 서로 다른 provider 사이의 작업 인계 | 한 provider가 checkpoint를 남기고 다른 provider가 그 지점에서 이어 끝낸 기록. 같은 부작용이 두 번 일어나지 않았다는 확인 | P3-003, P3-006 | POL-018, CONTINUITY |
| TG-05 | Cross-model code review | 구현한 provider와 다른 provider가 diff와 명세만 보고 낸 판정과, 결함을 고친 뒤 같은 reviewer가 닫은 기록 | P3-004, P3-006 | POL-016, EVALUATION, SDLC |
| TG-06 | 독립 Git worktree의 병렬 작업 | task 둘 이상이 각자의 worktree에서 동시에 진행되어 서로의 파일을 건드리지 않았고, 경로·symlink 탈출이 거부된 기록 | P3-003, P3-006 | POL-007, SDLC |
| TG-07 | 외부 CI 연동 | Orchestrator가 실행한 task가 연 PR에서 외부 CI가 돌고, 그 결과가 merge 판단에 쓰인 기록(실패한 CI가 merge를 막는 것 포함). 사람이 대신 연 PR은 `PASSED`의 증거가 아니다(아래 "범위") | P3-007 | POL-021, SDLC |
| TG-08 | 실패 복구와 rollback | Worker 종료, provider 오류, 예산 소진을 주입했을 때의 복구 기록과, merge된 변경을 되돌린 기록. provider를 쓸 수 없게 했을 때의 기록: 승인된 대체 표가 없는 동안은 대체하지 않고 `BLOCKED`가 되는 것, 표가 승인되어 있으면 그 표대로의 대체(아래 "범위") | P3-005, P3-007 | POL-018, POL-025, CONTINUITY |
| TG-09 | 기존 보안·비용 정책 준수 | 아래 "TG-09의 확인 항목" 전부 | P3-005, P3-007 | POL-005, POL-011, POL-019, POL-020, SECURITY |
| TG-10 | 자체 개발 project 등록 준비 | 등록에 쓸 설정 초안(저장소, 격리된 worktree 위치, 쓸 수 있는 권한, 접근하지 못하는 것, 승인자), 대체 provider 표의 초안, 빠진 역할 prompt(Orchestrator, Planning, QA: [정책](MULTI_AI_DEVELOPMENT_POLICY.md)의 역할 표에 "없음"으로 적힌 것), P1-006의 SBOM·scan 산출물이 EVOLUTION 명세의 요구(SBOM, dependency/license scanning)를 채운다는 확인의 기록(채우지 못하는 것이 있으면 TG-10은 `PASSED`가 아니다: 무엇이 빠졌는지 보고서에 적는다), TG-01–TG-09의 판정과 증거를 담은 전환 보고서 **초안**(확정본은 아래 "전환 보고서") | P3-007 | POL-027, POL-029, EVOLUTION |

### 범위: 이 조건들이 앞당기지 않는 것

- **실행 대상.** TG-01–TG-08의 실행은 이 저장소가 아닌 시험용 저장소에서 한다. TG-07의 PR과 TG-08의 "merge된 변경을 되돌린 기록"도 그곳의 것이다. 이 저장소에는 gate를 통과하기 전에 Orchestrator의 PR을 열지 않는다(P3 prompt "self-dev isolated PR only after gate"): 자체 개발은 P4-000 전에는 꺼져 있다.
- **TG-07과 P5.** TG-07은 제품의 PR·보호 규칙 연동(P5-002)과 외부 CI·release 서명(P5-003), POL-021의 자동화(최초 도입 P5)를 P3에서 만들라는 것이 아니다. 시험용 저장소의 CI(이 저장소의 workflow를 옮긴 것이어도 된다)와, Orchestrator가 실행한 task가 P3에 있는 수단으로 연 PR로, 실패한 CI가 merge를 막는다는 것을 한 번 이상 보이는 것이다. 어떤 수단으로 열었는지와 사람이 한 일을 증거에 적는다. PR을 사람이 대신 열었으면 조건은 `PARTIAL`이다.
- **사람이 시작한 실행 (TG-01–TG-04).** 사람이 시작하거나 그 자리에서 동의해야 하는 세션으로 한 실행은 그렇게 적는다. 그것이 "Orchestrator가 task를 시작·중단"을 채우는지는 [ADR-020](adr/ADR-020.md) C2의 답에 달려 있다. 필수 provider(Claude Code, Codex)의 답이 없는 동안은 기록을 증거로 남기되 그 provider의 조건(TG-01 또는 TG-02)은 `BLOCKED`다. TG-03·TG-04는 C2가 정해진 provider 둘로 보이고, 그런 둘이 없으면 `BLOCKED`다. 세 번째 provider의 C2가 열려 있는 것은 전환을 막지 않는다: 그 provider를 쓰지 않을 뿐이다. **주 (2026-12-24, 소유자 지시 31 §5, [ADR-038](adr/ADR-038.md) 적용 세부 9)**: 앞 문장은 TG-01–TG-04의 증거에 관한 것이고 그 뜻으로는 그대로다. 2026-12-24부터는 지시 31 §5가 따로 둔 조건(ADR-038 결정 5의 12: ADR-020의 열린 결정에 관한 것)도 함께 채워져야 전환한다. 그 조건에서는 세 번째 provider의 C2에도 소유자의 답이 있어야 한다: "그 provider를 쓰지 않는다"는 소유자의 답도 답이다. 답이 없는 결정을 풀린 것으로 다뤄도 되는지는 소유자가 정한다.
- **대체 provider.** 실제 대체의 실행은 사용자가 대체 표를 승인한 뒤에만 한다([ADR-020](adr/ADR-020.md) C4). 그 전의 검증은 대체하지 않고 `BLOCKED`가 되는 것을 실제로 보이는 것이다.

### provider마다 P2에서 검증하는 아홉 항목 (TG-01, TG-02의 바탕)

인증 · 세션 관리 · 작업 실행 · 작업 중단 · 결과 수집 · 오류 처리 · 사용량과 비용을 확인할 수 있는 범위 · 자동화 지원 여부 · 작업 인계 가능 범위.

항목마다 결과는 `지원(확인함)`, `지원하지 않음`, `확인하지 못함` 가운데 하나다. `확인하지 못함`은 지원으로 치지 않는다. 공식적으로 지원되지 않는 자동화 방식은 쓰지 않는다: 지원하지 않는 항목은 그 provider의 한계로 적는다. 세 번째 provider(ADR-005의 Antigravity CLI, [ADR-020](adr/ADR-020.md) C1)도 같은 아홉 항목으로 검증하지만 TG-01·TG-02처럼 필수 조건은 아니다.

### TG-09의 확인 항목

- 자격증명: provider의 OAuth 원문과 API key가 중앙 저장소·log·Git·prompt에 없다. 제품이 로그인을 대신하거나 중계하지 않는다(POL-005, ADR-002).
- 실행 surface: 쓰인 surface가 전부 공식 문서로 확인되고 사용자가 승인한 것이다. PTY로 무인 호출을 우회하지 않았다([ADR-020](adr/ADR-020.md) C2).
- 비용: 검증에 든 비용이 승인된 예산 안이고, 알 수 없는 비용은 알 수 없다고 적혀 있다. 인증·과금 경로가 자동으로 바뀐 적이 없다(POL-020).
- 격리: 자체 개발 worktree에서 운영 중인 Control Plane의 자격증명·설정·DB에 닿을 수 없다(EVOLUTION 명세).
- sandbox: sandbox 없이 하려는 high risk 동작이 거부된 기록(SECURITY 명세 "no sandbox for high risk"는 hard deny)과, 실제 provider 실행에서 high risk 동작이 sandbox 밖에서 실행되지 않았다는 확인. CLI 자체의 권한 설정을 우회하지 않았다. high risk 동작이 한 번도 없었던 실행은 이 항목의 증거가 아니다.
- 외부 전송: 저장소의 내용이 승인된 provider와 승인된 범위 밖으로 나가지 않았다. egress allowlist 밖의 전송과 redaction에 실패한 전송이 거부된 기록(SECURITY 명세 "unapproved data transfer"는 hard deny, POL-019).
- 위 두 항목이 요구하는 통제(sandbox, egress allowlist, redaction)를 어느 task가 만드는지는 지금의 task 목록에 이름이 없다. P2·P3의 계획을 세울 때 정한다. 그 통제가 없으면 두 항목은 `BLOCKED`다: 없는 채로 `PASSED`로 적지 않는다.
- 승인: high risk 작업이 승인 없이 실행되지 않았다(POL-011). 변경을 만든 agent가 그 변경을 승인한 적이 없다.
- gate 보호: agent가 정책 gate, quota, 감사 기록, release 검증을 고칠 수 없다(EVOLUTION 명세, POL-027).
- 원격 저장소의 보호 규칙: 이 저장소의 `main`에 필수 CI와 독립 승인(필수 리뷰)이 GitHub에서 강제된다(SDLC 명세, EVOLUTION 명세 "protected branch independent approval", [ADR-020](adr/ADR-020.md) C5). 켜는 것은 사용자다. GitHub 계정이 하나인 동안에는 필수 리뷰를 작성자가 채울 수 없다(ADR-018 한계 2): 독립 승인을 무엇으로 강제할지는 C5에서 사용자가 정하고, 답이 없거나 강제되어 있지 않으면 이 항목은 `BLOCKED`다. 시험용 저장소에서 한 TG-07은 이 항목의 증거가 아니다.

## 증거 규칙

- **실제 실행만 증거다.** mock·fake adapter의 통과는 계약 test의 증거이고, 실제 provider 연동의 증거가 아니다. 어느 조건도 mock만으로 채웠다고 적지 않는다.
- 증거마다 적는다: 실행한 명령, provider와 CLI의 version, 인증의 종류(값이 아니라 종류), 실행한 시각, 결과, 든 비용(알 수 없으면 그렇게), 남은 한계. 실패한 실행도 지우지 않고 남긴다.
- 실제 provider를 부르는 검증은 사용자가 로그인해 두고 승인한 범위에서만 한다(RUNTIME 명세: 실제 smoke는 사용자가 별도 실행. CLI capability matrix: 사용자가 직접 로그인한 뒤 승인된 범위에서 수행).
- 증거는 `context/evidence/<task>/`에 두고 이 문서의 표에서 건다. 비밀값과 token 모양의 문자열은 두지 않는다.
- 조건의 상태는 `NOT_RUN`, `PARTIAL`(무엇이 남았는지 적는다), `PASSED`, `FAILED`, `BLOCKED`(무엇이 막는지와 푸는 방법을 적는다) 가운데 하나다. 자체 검증과 독립 검증을 구분해 적는다.

## 전환 보고서

초안은 P3-007에서 쓴다: TG-01–TG-09의 판정과 증거를 담고, TG-10의 증거 가운데 하나다. 확정본은 조건 열 개가 모두 `PASSED`이고 기존 P3 gate도 통과했을 때 `context/gates/P3_GATE.md`와 함께 낸다. 하나라도 아니면 확정본을 내지 않고 무엇이 남았는지 보고한다.

1. 조건별 판정, 증거의 위치, 검증한 주체(자체·독립).
2. provider별 아홉 항목의 결과와 한계.
3. 든 비용과 P4부터 예상되는 비용(두 provider 규칙 포함).
4. 풀리지 않은 문제와 위험, [ADR-020](adr/ADR-020.md)의 "확인이 필요한 것" 가운데 아직 열려 있는 것, 그리고 실제로 돌려 보지 못한 것(예: 대체 표가 승인되지 않아 실제 대체를 한 번도 실행하지 못했으면 그 사실).
5. P4-000에서 할 일과 되돌리는 방법.
6. 사용자가 정할 것.

## 승인과 그 뒤

- **P4 진입 (2026-12-24에 바뀌었다: 소유자 지시 31, [ADR-038](adr/ADR-038.md) 결정 5).** 소유자가 P3→P4의 전환을 미리, 조건부로 승인했다. 이 문서의 조건 열 개와 기존 P3 gate를 포함해 ADR-038 결정 5의 조건이 모두 채워지면, 전환 보고서를 낸 뒤 추가 승인 요청 없이 P4-000을 진행한다. 채워졌는지는 전환 보고서를 독립 reviewer 둘이 보고 판정한다(작성한 agent의 판단만으로 통과시키지 않는다). 하나라도 채워지지 않았으면 넘어가지 않는다. 그 전의 문장은 "P4 진입은 사용자의 승인이다. 조건을 다 채워도 자동으로 넘어가지 않는다."였다.
- P4-000은 [ADR-020](adr/ADR-020.md)의 C3, C7, C8에 사용자의 답이 있고 **그 답이 요구하는 것이 채워져 있어야** 시작한다(무엇 없이 자체 개발을 시작하는가, 누가 검토하는가). 예: C3의 답이 "artifact 서명이 먼저"이면 서명이 생기기 전에는 시작하지 않는다. P4 진입의 승인만으로는 그 답이 되지 않는다. 답이 없거나 채워지지 않았으면 P4-000을 시작하지 않고 보고한다. 2026-12-24의 사전 조건부 승인도 같다: [ADR-020](adr/ADR-020.md)의 열린 결정(C1–C6, C8) 가운데 어느 것의 답도 아니고, 그 결정들의 해결이 전환의 조건 가운데 하나다(ADR-038 결정 5의 12, 적용 세부 9). **주 (2026-12-24)**: 이 항목의 앞 문장은 C3, C7, C8만 적는다. 그것은 P4-000을 시작하는 데 있어야 하는 답이고 그대로다. 2026-12-24부터는 그것만으로 모자란다: 전환에는 C1–C6과 C8 모두에 소유자의 답이 있고 그 답이 요구하는 것이 채워져 있어야 한다(C7은 2026-12-21에 답을 받았다).
- 전환의 조건이 채워진 뒤의 첫 task는 P4-000이다(2026-12-24 전에는 "승인 뒤의 첫 task"였다: ADR-038). 그 전까지 자체 개발은 꺼져 있다. P4-000 자체는 전환 전의 방식(AGENTS.md "운영 방식")으로 한다: 자체 개발 절차는 P4-000이 끝나야 쓴다.
- 전환한 뒤에 조건이 깨지면(예: 필수 provider를 쓸 수 없고 대체도 안 됨) 해당 task를 BLOCKED로 두고 보고한다. 승인 없이 한 provider의 단독 개발로 돌아가지 않는다.
