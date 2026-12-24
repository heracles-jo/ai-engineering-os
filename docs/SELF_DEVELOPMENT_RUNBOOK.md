# 자체 개발 runbook

- 근거: [ADR-020](adr/ADR-020.md), POL-027, POL-029, [EVOLUTION 명세](specifications/EVOLUTION.md) · 상태: **비활성.** P4-000이 끝나야 쓴다. 지금은 절차의 기준일 뿐이고 이 절차를 실행하는 기능은 없다.
- 대상: AI Engineering OS가 자기 저장소를 관리 대상 project로 두고 하는 개발. 누가 무슨 역할을 맡는지는 [Multi-AI 개발 정책](MULTI_AI_DEVELOPMENT_POLICY.md).

## 전제

- [전환 gate](DEVELOPMENT_TRANSITION.md)의 조건 열 개가 PASSED이고 P3→P4 전환의 조건([ADR-038](adr/ADR-038.md) 결정 5)이 모두 채워졌다(소유자가 그 전환을 2026-12-24에 미리, 조건부로 승인했다. 그 전의 문장은 "조건 열 개가 PASSED이고 사용자가 P4 진입을 승인했다."였다).
- [ADR-020](adr/ADR-020.md)의 C3, C7, C8에 사용자의 답이 있고 그 답이 요구하는 것이 채워져 있다([전환 gate](DEVELOPMENT_TRANSITION.md) "승인과 그 뒤"). 아니면 P4-000을 시작하지 않는다.
- 자체 개발 project가 등록되어 있다(P4-000): 저장소, 격리된 worktree의 위치, 쓸 수 있는 권한, 승인자.
- 자체 개발 작업은 운영 중인 Control Plane의 자격증명·설정·DB에 닿지 않는다. 변경은 PR로만 들어간다.
- `main`에 필수 CI와 독립 승인이 원격 저장소에서 강제된다(독립 승인을 무엇으로 강제할지는 [ADR-020](adr/ADR-020.md) C5).

## 절차

| # | 단계 | 맡는 역할 | 남기는 것 | 멈추는 경우 |
|---|---|---|---|---|
| 1 | 요구사항과 task 분석 | Planning | task ID, 요구사항·수용 기준, 위험 등급 | 정책 변경·새 비용·명세 모순이면 사용자에게 |
| 2 | 하위 작업 분해 | Orchestrator, Planning | 하위 task와 각자의 수용 기준 | |
| 3 | 의존성과 DAG | Orchestrator | DAG와 validator의 결과(cycle, 크기, 위험, 예산) | validator 실패 |
| 4 | provider와 역할 배정 | Orchestrator | Decision(후보, 점수, 고른 것, 예산 추정) | 후보 없음 → 대체 또는 BLOCKED |
| 5 | 독립 worktree 생성 | Orchestrator | branch `agent/<task-id>-<attempt>`, base SHA | |
| 6 | 병렬 또는 순차 개발 | Coding | commit, test, checkpoint | 예산 소진, 권한 밖의 작업 |
| 7 | 독립 cross-model code review | Code Review (구현과 다른 provider), 그리고 새 문맥의 reviewer | reviewer마다 판정, 결함 목록, 본 commit | high·medium 결함이 남음 |
| 8 | 단위 test와 통합 test | QA | 실행한 명령과 결과 | 실패 |
| 9 | 보안 test와 회귀 test | Security Audit, QA | 점검 결과 | 실패, high risk 발견 |
| 10 | 독립 평가 | Evaluation | EvaluationRecord(판정, 근거, 비용) | FAIL, INCONCLUSIVE |
| 11 | PR 생성 | Documentation, Orchestrator | PR(무엇을, 왜, 검증 결과, 위험) | |
| 12 | 외부 CI 검증 | (외부 CI) | 최신 commit의 CI 결과 | 실패 |
| 13 | 기존 정책에 따른 승인과 merge | 사람 또는 조건부 merge | 누가 승인했는지, merge commit | high risk는 사람 승인 전까지 대기 |
| 14 | 개발 결과와 실행 이력 기록 | Documentation | context 문서, 추적표, 증거, 인계 | |
| 15 | 다음 승인된 task | Orchestrator | | Phase의 끝이면 gate 보고서와 보고: Orchestrator는 gate를 판정하지 않는다. [ADR-038](adr/ADR-038.md)의 조건이 채워졌는지는 gate 보고서를 독립 reviewer 둘이 보고 판정한다. 둘 다 통과이면 Orchestrator는 결과를 보고하고 답을 기다리지 않고 다음 Phase의 첫 task를 시작하고, 아니면 원인을 고쳐 다시 판정을 받는다(2026-12-24 전에는 "Phase의 끝이면 gate 보고와 사람 승인"이었다). P7 뒤의 release는 사람 승인 |

## 지키는 것

- 단계 7·8·9·10을 맡는 agent는 단계 6을 맡은 agent가 아니다. 실질적인 구현 task에서는 단계 7의 cross-model reviewer가 단계 6과 다른 provider다(새 문맥의 reviewer에 대한 조건은 ADR-018 결정 3 그대로다).
- 단계 6의 agent는 단계 7을 요청하기 전에 자체 점검을 하고, 단계 7의 reviewer 둘은 할 수 있으면 같은 commit에서 범위 전체를 보며, 수정은 두 결과를 모은 뒤에 하고, 재리뷰는 바뀐 범위를 본다([ADR-035](adr/ADR-035.md)). Orchestrator는 reviewer의 high·medium을 낮추지 않는다.
- 단계 7은 ADR-018 결정 3의 독립 리뷰 둘을 줄이지 않는다: 다른 공급자의 model, 그리고 작성자의 문맥과 결론을 받지 않은 새 문맥의 reviewer(Codex가 구현한 변경의 경우는 [ADR-020](adr/ADR-020.md) C7). 한 provider로 해도 되는 경미한 task에도 merge의 조건은 같다([정책](MULTI_AI_DEVELOPMENT_POLICY.md) "두 provider 규칙").
- 단계 13의 규칙은 AGENTS.md의 "운영 방식" 그대로다: 조건을 다 채운 low risk만 사람 확인 없이 merge하고, AGENTS.md가 명시 승인이 필요하다고 적은 것 전부(migration과 되돌리기 어려운 data 변경, 인증·세션·권한·RLS·인증서·서명·비밀 처리, 운영 배포, 승인된 ADR에 없는 새 의존성·기술 stack과 공개 계약의 breaking change, gate 자체)는 사람의 명시 승인이다. **변경을 만든 agent는 그 변경을 승인하지 않는다.** merge를 누가 실행하든 그것을 허락하는 것은 독립 리뷰와 CI, 사람의 승인이고, 변경을 만든 agent의 판단이 아니다. 조건부 merge를 실행하는 주체는 P4-000에서 정해 적는다.
- backlog는 [ADR-036](adr/ADR-036.md)을 따른다: 단계 1에서 task를 고를 때와 단계 15에서 다음 task로 갈 때 [`context/BACKLOG.yaml`](../context/BACKLOG.yaml)의 관련 항목을 확인하고, 단계 7의 리뷰가 backlog로 가른 것은 그 task의 PR에 넣어 단계 13의 merge 전에 그 파일에 등록하고(ADR-036 적용 세부 5), 단계 13에서 끝난 항목은 단계 14에서 끝난 것으로 고친다. 승인되었거나 결정이 필요 없는 항목만 묻지 않고 task로 편입한다: 소유자의 결정이 필요한 항목(`NEEDS_APPROVAL`)은 답을 받기 전에는 편입하지 않는다. Orchestrator는 구현과 검증이 끝나기 전에 항목을 끝난 것으로 적지 않고, 사용자의 결정 없이 항목을 지우거나 하지 않기로 닫지 않는다.
- Reference 기반 구현은 [ADR-039](adr/ADR-039.md) "Reference 기반 구현 정책"을 따른다(소유자 지시 32·33, 2026-12-24. P2부터 P7까지의 개발 task에 적용한다): 단계 1에서 그 task의 기능에 관련된 Reference가 있는지를 확인하고, 있으면 그때 그 절의 절차를 시작한다(같은 commit의 같은 기능은 기존 분석을 다시 쓴다). 그 절의 1–5단계(소스코드 확인부터 채택과 개선 방향의 결정까지)는 단계 6의 구현의 근거가 되고, 그 절의 6·7단계(독립 구현, 테스트와 결과 검증)는 위 "절차" 표의 단계 6의 구현과 단계 6·8·9의 test로 한다: 일곱 단계를 모두 구현 전에 하는 것이 아니다. 구현하는 agent가 관련 Reference, 분석한 commit SHA, 주요 파일, 채택 여부, 기술적 판단 근거를 task의 증거에 적는다(관련 Reference가 없으면 없다는 한 줄). 그 기록이 빠진 것은 단계 7의 리뷰가 제기한다. 단계 7의 독립 리뷰는 이것으로 줄지 않고, 이 절차는 단계 13의 조건을 더하지도 줄이지도 않는다.
- 실패하면 실패로 적는다. test나 리뷰가 통과하지 못한 task는 끝난 것으로 표시하지 않는다.
- 멈춘 task는 상태(`BLOCKED`, `FAILED`)와 이유, 푸는 방법을 적고 사용자에게 보고한다.
- 되돌리기: merge한 변경이 main의 CI를 깨거나 문제를 일으키면 되돌리는 PR을 만든다. force push는 하지 않는다. 배포의 canary와 rollback은 P5의 일이다.
- 자기 개선(prompt, Skill, routing 가중치 등)은 이 절차가 아니라 EVOLUTION 명세의 version 상태(PROPOSED → SANDBOX → EVALUATED → APPROVED → CANARY → ACTIVE)를 따른다. 평가·검증·rollback이 가능해야 한다.

## Phase별로 더해지는 것

- P4 Memory & Knowledge: 단계 14의 기록이 기억과 지식으로 쌓인다 — 개발 경험, 실패 사례와 해결 방법, project 지식, 검증된 절차의 재사용, 승인된 범위의 agent 간 지식 공유.
- P5 Autonomous SDLC: 단계 1·8·11·12가 자동화된다 — 요구사항 기반 개발, test 자동화, PR/MR 자동 생성, CI/CD, canary와 rollback 검증. backlog의 자동 선정과 실행도 여기의 자동화 요구사항이다([ADR-036](adr/ADR-036.md) 결정 7·8·10, 적용 세부 10: Phase 진입 때의 조회, `READY` 항목의 선정과 실행, gate 보고서의 수). 그 전에는 사람이 읽는 registry와 절차로 한다. 그 전(P4)의 단계 11·12는 저장소에 이미 있는 CI와 그때 있는 수단으로 한다: P5의 연동(P5-002, P5-003)을 앞당겨 만들지 않는다.
- P6 Collective Evolution: 기록을 평가해 고친다 — provider·agent별 성공률, prompt와 Skill 개선, routing과 비용 최적화, 실패 pattern 분석, 검증된 개선안의 version 관리와 승격.
