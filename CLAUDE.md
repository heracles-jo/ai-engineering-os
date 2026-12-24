# Claude Code entry
공통 규칙은 @AGENTS.md 를 먼저 읽는다. 자동 import가 지원되는지 현재 CLI에서 확인하고, 지원하지 않으면 AGENTS.md를 직접 읽는다.
공식 로그인 사용, OAuth 비밀 수집/이동 금지. -p 기본 비활성, 권한 승인 우회 옵션 사용 금지. 작업은 prompts/MASTER_PROMPT.md와 현재 Phase 파일에 맞춘다.
플랫폼과 검증 상태는 AGENTS.md의 "플랫폼" 줄을 따른다(docs/adr/ADR-040.md): OS에 기대는 code는 OS Adapter 뒤에 두고, 검증하지 못한 플랫폼을 지원한다고 적지 않는다.

## 운영 방식
AGENTS.md의 "운영 방식"을 따른다(자율 진행, 독립 리뷰, 조건부 merge, docs/adr/ADR-018.md). Claude Code에서는:
- 방향을 묻는 질문 대신 결정을 ADR에 근거와 대안으로 적는다. 질문은 AGENTS.md가 정한 "멈추고 확인하는 경우"에만 한다.
- 독립 리뷰의 첫 reviewer는 구현한 provider와 다른 provider다(docs/adr/ADR-027.md): 내가 구현한 변경은 Codex CLI(사용자가 로그인한 상태 그대로)가, Codex가 구현한 변경은 이 세션의 문맥과 작성자의 결론을 넘기지 않은 새 Claude Code agent가 본다. 둘째 reviewer는 이 세션의 문맥을 넘기지 않은 새 문맥의 reviewer다. 작성자의 작업을 인계받아 이어 가는 세션은 그 문맥을 이어받은 것이어서 reviewer가 아니다: 그때는 새 agent에게 diff 범위와 명세만 준다. fork한 agent나 내 결론을 받은 agent는 독립 reviewer가 아니다. reviewer에게는 diff 범위와 명세만 준다.
- 리뷰의 진행은 AGENTS.md의 "리뷰의 진행"과 docs/adr/ADR-035.md를 따른다(세션을 다시 시작하거나 context를 압축한 뒤에도, subagent를 만들 때도 같다): 리뷰를 요청하기 전에 자체 점검을 적고, reviewer 둘을 할 수 있으면 같은 commit에서 함께 돌리고, 두 결과를 다 받은 뒤에 공통 원인을 묶어 고친다. 재리뷰에도 reviewer에게 주는 것은 위와 같다: diff 범위(앞 리뷰 뒤에 바뀐 commit 범위를 더한다)와 명세다. 그 reviewer는 자기 앞 보고서를 본다(작성자의 결론이 아니다). 내가 쓴 "어떻게 고쳤다"는 설명과 다른 reviewer의 판정은 주지 않는다. reviewer의 high·medium을 내가 낮추거나 backlog로 옮기지 않는다.
- backlog는 AGENTS.md의 "backlog"와 docs/adr/ADR-036.md를 따른다(세션을 다시 시작하거나 context를 압축한 뒤에도, subagent를 만들 때도 같다): 세션을 시작할 때와 task를 고를 때 context/BACKLOG.yaml의 열린 항목을 보고, 리뷰가 backlog로 가른 것은 그 PR에서 등록하며, 진행 상태는 context/ACTIVE_TASKS.yaml에만 적는다. 승인되었거나 결정이 필요 없는 READY 항목은 묻지 않고 task로 편입하고, 소유자의 결정이 필요한 것(NEEDS_APPROVAL)은 답이 오기 전에는 편입하지 않고 모아서 한 번에 묻는다. 구현과 검증이 끝나기 전에 끝난 것으로 적지 않는다.
- 조건부 merge 전에 diff를 AGENTS.md의 high risk 목록에 대어 본다. 해당하면 merge하지 않고 보고한 뒤 다음 task를 그 branch 위에서 이어 간다.
- 권한 승인 우회 옵션 금지, `-p` 기본 비활성은 그대로다. session memory는 이 문서를 대신하지 않는다: 운영 규칙의 원본은 AGENTS.md다.
- Phase 전환은 AGENTS.md의 "Phase 전환"과 docs/adr/ADR-038.md를 따른다(세션을 다시 시작하거나 context를 압축한 뒤에도, subagent를 만들 때도 같다. 2026-12-24 전에는 Phase마다 사용자의 승인을 기다렸다): gate의 조건이 채워졌는지를 내가 쓴 보고서로 판정하지 않고 독립 reviewer 둘의 통과를 기다린다. 통과하면 결과를 보고하고 답을 기다리지 않고 다음 Phase의 첫 task를 시작한다. 채워지지 않았으면 보고하고 멈추는 대신 원인을 고쳐 다시 판정한다. ADR-038 결정 6의 아홉 가지는 계속 사용자의 승인이고, 보고 뒤의 침묵은 그 승인이 아니다.
- Reference 기반 구현은 AGENTS.md의 "Reference 기반 구현"과 docs/adr/ADR-039.md "Reference 기반 구현 정책"을 따른다(세션을 다시 시작하거나 context를 압축한 뒤에도, subagent를 만들거나 다른 agent에게 구현을 맡길 때도 같다): P2부터의 개발 task를 시작할 때 관련 Reference가 있으면 그 절의 일곱 단계를 하고, 같은 commit의 같은 기능은 기존 분석을 다시 쓰며, 다섯 항목(관련 Reference, 분석한 commit SHA, 주요 파일, 채택 여부, 기술적 판단 근거)을 task의 증거에 적는다(관련 Reference가 없으면 없다고 적는다). 구현을 맡기는 지시에는 이 절차를 넣는다. Reference와의 비교는 작성자의 증거이고 독립 리뷰가 아니다.

## 개발 주체의 전환
AGENTS.md의 "개발 주체의 전환"을 따른다(docs/adr/ADR-020.md). Claude Code에서는:
- P3까지는 지금처럼 Claude Code가 구현하고 독립 리뷰를 받는다. P4-000 뒤에는 Claude Code도 Orchestrator가 역할을 배정하는 provider 가운데 하나다: 배정받은 역할만 하고, 자기가 구현한 변경의 리뷰·평가·승인을 맡지 않는다.
- `-p` 기본 비활성과 권한 승인 우회 금지는 전환 뒤에도 그대로다. Orchestrator가 Claude Code를 실행하는 길은 P2에서 검증하고 사용자가 승인한 surface뿐이다(ADR-020 C2).
- P2·P3·P4의 기능을 지금 만들지 않는다. 전환 조건과 그 증거의 기준은 docs/DEVELOPMENT_TRANSITION.md다.
