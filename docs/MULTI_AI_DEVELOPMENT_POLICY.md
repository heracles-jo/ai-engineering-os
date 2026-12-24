# Multi-AI 개발 정책

- 근거: [ADR-020](adr/ADR-020.md), POL-006, POL-010, POL-012, POL-016, POL-020, POL-022 · 상태: **아직 적용하지 않는다.** [전환 gate](DEVELOPMENT_TRANSITION.md)를 포함한 P3→P4 전환의 조건([ADR-038](adr/ADR-038.md) 결정 5)이 모두 채워지고 P4-000이 끝난 뒤부터다: P4-000 자체는 전환 전의 방식(AGENTS.md "운영 방식")으로 한다(소유자의 사전 조건부 승인, 2026-12-24. 그 전에는 "전환 gate와 사용자의 P4 승인 뒤, P4-000부터다"였다).
- 그 전(P0–P3)의 개발 방식은 AGENTS.md의 "운영 방식"과 [ADR-018](adr/ADR-018.md)이다: Claude Code가 구현하고 Codex CLI와 새 문맥의 reviewer가 독립 리뷰한다. Codex가 구현한 변경은 Claude Code와 새 문맥의 reviewer가 독립 리뷰한다([ADR-027](adr/ADR-027.md)). 리뷰를 어떻게 진행하는지(자체 점검, 같은 commit의 reviewer 둘, 결함을 모아 수정, 바뀐 범위의 재리뷰, 반복될 때 하는 일)는 전환 전에도 뒤에도 [ADR-035](adr/ADR-035.md)다.

## Provider

- 기본 협업 provider: Claude Code, OpenAI Codex.
- 더 쓸 수 있는 것: Google 계열 CLI(ADR-005에 따라 Antigravity CLI, [ADR-020](adr/ADR-020.md) C1), 그 밖에 승인된 상용 provider.
- 상용 AI만이다. local LLM은 쓰지 않는다. provider를 쓰는 길은 P2에서 검증하고 승인된 surface와 인증 profile뿐이다([RUNTIME 명세](specifications/RUNTIME.md), ADR-002).
- 새 provider는 adapter 계약 test와 실제 검증(아홉 항목)을 통과하고 사용자가 승인한 뒤에 후보가 된다.

## 역할

역할은 일의 종류이고 provider가 아니다. 한 task에서 한 agent가 여러 역할을 맡을 수 있지만, **구현한 agent는 그 변경의 Code Review·QA·Security Audit·Evaluation을 맡지 않는다.**

| 역할 | 하는 일 | 기존 role prompt |
|---|---|---|
| Orchestrator Agent | task 분해, DAG, 역할·provider 배정, 진행과 예산 관리, 실패 때의 재계획 | 없음 (P3에서 만든다) |
| Architecture Agent | 구조 결정, ADR 초안, 계약의 변경 | `prompts/roles/architecture.md` |
| Planning Agent | 요구사항 분석, 수용 기준, 하위 task와 의존성 | 없음 (P3) |
| Coding Agent | 구현과 그 test | `prompts/roles/coding.md` |
| Code Review Agent | diff와 명세만 보고 결함을 찾는다 | `prompts/roles/review.md` |
| QA Agent | 독립 test, 회귀, 수용 기준의 확인 | 없음 (P3) |
| Security Audit Agent | 권한·격리·비밀·공급망 점검 | `prompts/roles/security.md` |
| Evaluation Agent | 결과와 과정의 평가, 기록 | `prompts/roles/evaluation.md` |
| Documentation Agent | 명세·추적표·context·인계의 갱신 | `prompts/roles/handoff.md` (인계 부분) |

기본 조합의 예(고정이 아니다): Claude Code 구현 → Codex 독립 리뷰. Codex 구현 → Claude Code 독립 리뷰. 세 번째 provider → 요구사항 분석과 검증. 독립 QA agent → test와 품질 평가.

## 배정 기준

역할을 누구에게 줄지는 task마다 정한다. 순서는 [ORCHESTRATION 명세](specifications/ORCHESTRATION.md)의 선택 알고리즘 그대로다: **정책 filter가 먼저**(tenant·data 등급, 승인된 surface와 인증, 예산, 동시 실행 한도), 그다음 점수.

- task 유형, task 난이도
- provider capability(검증된 것만)
- 모델별 성능, 과거 평가 결과
- 사용량과 비용(알 수 없는 값은 알 수 없다고 두고 불확실 penalty)
- 가용성, Worker 부하

배정마다 Decision을 남긴다: 후보와 점수·탈락 이유, 고른 provider·모델·effort·인증·Worker, 예산 추정. 코드와 설정에 "이 역할은 이 provider"를 적어 두지 않는다.

## 두 provider 규칙

- **실질적인 구현 task**에는 서로 다른 provider가 적어도 둘 참여한다: 하나가 구현하고 다른 하나가 독립 검토한다.
- 실질적인 구현 task는 다음 가운데 하나라도 바꾸는 것이다: 제품 code, DB schema와 migration, 공개 계약(API·event·protobuf), test, CI와 build, 배포 설정, 보안 설정. 그리고 gate 자체(policies/, 헌법, AGENTS.md·CLAUDE.md·GEMINI.md, prompts/, 검증 script).
- **한 provider로 해도 되는 것**: 위에 들지 않는 단순한 문서 수정(오탈자, 문장, link), context 상태 문서의 갱신, 형식만 바꾸는 변경. 애매하면 실질적인 것으로 본다.
- 이 예외가 없애는 것은 Orchestrator가 그 task에 두 provider를 배정할 의무뿐이다. merge의 조건은 줄지 않는다: 한 provider로 한 변경도 agent가 merge하려면 AGENTS.md "운영 방식"의 조건 전부(CI, 독립 리뷰 둘, high risk면 사람의 명시 승인)를 채워야 한다. 독립 리뷰가 필요 없는 종류의 변경은 없다. 그래서 agent가 merge하는 변경에서는 이 예외로 리뷰의 비용이 줄지 않는다: 줄이려면 ADR-018을 고쳐야 하고 사용자의 승인이 필요하다([ADR-020](adr/ADR-020.md) C8).
- **전환 뒤의 독립 리뷰.** ADR-018 결정 3의 reviewer 둘은 그대로다: 다른 공급자의 model과, 작성자의 문맥과 결론을 받지 않은 새 문맥의 reviewer. 두 provider 규칙의 "독립 검토"는 앞의 것이고 뒤의 것을 대신하지 않는다. 앞의 reviewer는 구현한 provider와 다른 공급자의 model이다. 뒤의 reviewer(새 문맥)의 조건은 ADR-018 그대로여서 작성자와 같은 model이어도 된다. 통과와 기록의 기준도 ADR-018 결정 3 그대로다. ADR-018은 앞의 reviewer를 Codex CLI로 적었고, Codex가 구현한 변경에서 그것이 누구인지는 사용자가 2026-12-21에 정했다([ADR-027](adr/ADR-027.md), [ADR-020](adr/ADR-020.md) C7의 답). Claude Code가 구현하면 Codex가, Codex가 구현하면 Claude Code가, 그 밖의 승인된 provider가 구현하면 그와 다른 승인된 provider가 앞의 reviewer다. 그 provider를 쓸 수 없을 때는 아래 "Provider를 쓸 수 없을 때" 그대로이고, 대체 reviewer도 구현한 provider와 다른 승인된 provider여야 한다: 구현한 provider의 새 문맥 리뷰는 앞의 reviewer를 대신하지 않는다. 이름으로 정한 짝(Claude Code ↔ Codex)을 다른 provider로 바꾸는 대체는 그 예외를 명시한 승인이 필요하다(ADR-027 적용 세부 4).
- 같은 provider의 다른 모델, 같은 provider의 새 세션은 "서로 다른 provider"가 아니다.

## Provider를 쓸 수 없을 때

1. 필수 provider를 쓸 수 없으면(인증 만료, quota 소진, 장애, surface 미지원) 승인된 대체 표를 본다.
2. 대체는 **미리 승인된 provider가 자기의 승인된 인증 profile과 예산으로** 같은 역할을 맡는 것이다. 인증 방식이나 과금 경로를 바꾸는 것(구독 → API key)은 대체가 아니다: 비용 승인이 필요하다(POL-005, POL-020).
3. 대체한 뒤에도 두 provider 규칙은 지킨다. 구현과, 그 규칙의 독립 검토(위 "전환 뒤의 독립 리뷰"의 앞의 reviewer)가 같은 provider가 되면 대체가 아니다. 새 문맥의 reviewer에는 이 항목이 조건을 더하지 않는다: ADR-018 결정 3 그대로다.
4. 대체할 수 없으면 task를 `BLOCKED`로 기록하고 사용자에게 원인과 해결 방법을 보고한다.
5. 승인 없이 한 provider의 단독 개발로 돌아가지 않는다.

대체 표(무엇을 무엇으로, 어떤 조건에서)는 P3-007에서 초안을 내고 사용자가 승인한다. 승인된 표가 없는 동안은 4번이다([ADR-020](adr/ADR-020.md) C4).

## 금지

- 자기가 만든 변경의 승인(최종이든 아니든: AGENTS.md "운영 방식"의 금지를 좁히지 않는다). reviewer 판정의 변경·누락.
- 공식적으로 지원되지 않는 자동화 방식, 로그인의 대행·중계, PTY 우회.
- 승인 없는 유료 전환, 계정·과금의 자동 순환.
- 정책 gate, quota, 감사 기록, release 검증을 agent가 고치는 것.
- mock의 결과를 실제 provider의 결과로 적는 것.

## 기록

task마다 남긴다: 누가(provider, 모델, effort, 인증의 종류) 무슨 역할을 했는지, 어느 commit을 누가 검토해 무엇을 냈는지, 든 비용, 대체나 BLOCKED가 있었으면 그 이유. 이 기록이 P6의 provider·agent 평가의 입력이다.
