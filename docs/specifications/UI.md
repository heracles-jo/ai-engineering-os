# AI Command Center 화면 설계
UI original design, responsive desktop-first, Korean default + translation ready. Top tenant/project switcher, user profile; visible active scope and provider cost status. Permission-aware nav (backend authorization independent).
| Route | Core interaction | Empty/error/loading |
|---|---|---|
| /overview | worker, workflow, alerts, costs cards; graph drilldown | show not connected, unknown costs |
| /workers | enroll code, health, capability, cert revoke, update/drain | offline, stale, handshake mismatch |
| /settings/sync | manifest revision, diff, conflict resolver, dry-run/rollback | empty target, conflict, unsupported field |
| /providers | adapter versions, credential reference, model effort options, entitlement verification | expired/unknown, manual login instructions |
| /agents | template CRUD, instance state, skill/permission versions | draft/unverified states |
| /projects/:id/tasks | plan DAG, assignment, attempts, tests, PR, cancel | blocked policy/budget/auth, waiting approval |
| /runs/:id | timeline stream, decision candidates, checkpoint, terminal attach | gap/reconnect/read-only, redacted, raw disabled |
| /knowledge | source import/consent, graph, wiki, citation, correction/delete | missing source/conflict/no evidence |
| /evaluation | dataset, run, pass/fail, candidate diff | insufficient samples, inconclusive |
| /evolution | version diff, approve, canary, rollback | rejected candidate, hard gate |
| /security | decisions, approvals, audits, tenant settings | expired approval, unauthorized |
| /resources | reservations/usage/budget/quota known vs estimated | explicit unknown; cost confirmation |
| /integrations | plugin manifest and approval | unsupported versions/quarantine |
Natural language creates proposed command, preview exact scope/action/cost, execute through normal API policy; never unrestricted shell. Live SSE cursor and bounded replay; worker stream separated. PTY WebSocket per short-lived authorized attach, redact transcripts default off, terminal escape sequences sanitized and clipboard/file transfer disabled unless permitted. No approval from untrusted terminal text. Accessibility keyboard/focus/labels and table alternatives graph; actual Korean text checked on mobile/desktop.

## Command Center의 화면 열아홉 (2026-12-24, [ADR-039](../adr/ADR-039.md))
위의 표는 그대로다. 소유자 지시 28 §9의 화면 열아홉을 위의 route에 먼저 대고, 없는 것만 더한다. 새 route는 `/sessions` 하나다.

| 화면 | route | 있는 것과 더할 것 | task |
|---|---|---|---|
| Overview | `/overview` (있다) | 장비와 설정의 수, 실시간 활동이 있다. provider·세션의 card는 P2, workflow·비용의 card는 P3 | P2-014, P3-008 |
| Machines / Workers | `/workers` (있다) | 이름·상태·마지막 신호·version·OS·인증서·설정 상태·폐기가 있다. 더할 것: capability와 provider inventory, health, 세션 수, drain과 사용 중지(P2), CPU·memory·disk와 그룹·tag(P3) | P2-014, P2-012, P3-008 |
| AI Providers | `/providers` | 장비별 설치·version·실행 가능 여부·인증 상태·model과 effort·capability마다의 지원 상태. 로그인은 화면에서 하지 않는다: 그 장비에서 하는 방법을 안내한다 | P2-014 |
| Agents | `/agents` | template, instance의 상태 | P3-008 |
| Active Sessions | `/sessions` (새 route) | 모든 장비의 세션 목록. 장비·사용자·project·provider·상태로 거른다. Managed와 Discovered를 구분해 보인다. Discovered 세션의 줄에는 run도 제어도 없다: P2에서 그 세션에 대한 제어 요청은 서버가 모두 거절하고, 화면은 그 단추를 두지 않는다(조건부로 켜지는 제어도 없다) | P2-014 |
| Projects | project switcher, `/projects/:id/tasks` | API는 있다. 화면이 없다 | P3-008 |
| Tasks | `/projects/:id/tasks` | | P3-008 |
| Runs | `/runs/:id` | 한 run의 timeline과 상태는 P2, 판단 후보와 checkpoint는 P3 | P2-014, P3-008 |
| Terminal | `/runs/:id`의 attach (독립 route가 아니다) | 사람의 attach만. Control Plane의 인증·권한·정책·감사를 거친다(브라우저가 Worker에 직접 붙지 않는다). 계약은 별도 명세와 승인 | P2-005 |
| Git / Worktrees | `/projects/:id/tasks`와 `/runs/:id`의 일부 | branch, worktree, patch | P3-008 |
| Skills, MCP Servers, Plugins | `/integrations`의 tab | 종류별 목록, 범위, version, 켜고 끄기, 호환되지 않는 설정. Prompt·Rule·Hook도 같은 곳의 tab이다. Hook은 목록만 보이고 배포할 수 없다. Subagent template의 tab은 그 registry가 생기는 P3다 | P2-015. Subagent template은 P3-003 |
| Configuration Sync | `/settings/sync` (있다) | 범위, revision, diff, 충돌, 되돌리기가 있다 | — |
| Approvals | `/security`의 승인, 세션 화면의 승인 대기 표시 | 대기의 표시는 P2, 승인 결정은 P3 | P2-014, P3-008 |
| Resources & Usage | `/resources` | 세션별 사용량의 표시는 P2(세션 화면), 예약·budget은 P3 | P2-014, P3-008 |
| Observability | `/runs/:id`의 timeline과 trace id | 독립 화면은 P6 | P2-013, P2-014, P6-004 |
| Audit | `/security`의 감사 | 읽는 API와 화면 | P3-008 |
| Administration | `/security`의 tenant 설정 | 구성원과 조직 | P7-001 |

- **한 화면에서 알 수 있어야 하는 것**: 어느 장비에서, 어떤 AI와 model이, 어떤 project와 task를, 얼마나 오래 돌리는 중이며, 나아가고 있는지, 승인을 기다리는지, 오류나 정체인지, 무엇을 만들었는지. P2의 `/sessions`가 task를 뺀 나머지에 답한다(Task는 P3).
- **탐색**: 장비 → Agent → 세션 → Task → Trace. P2는 장비 → 세션 → run까지, Agent·Task·Trace는 P3.
- **모든 제어는 Control Plane을 거친다.** 브라우저는 Worker에 직접 명령하지 않는다. 시작·취소·drain·승인은 REST의 변경 요청이고 역할 검사, idempotency key, 감사 기록이 있다(지금의 폐기·되돌리기와 같은 꼴).
- **값이 없을 때**: 지원 상태가 SUPPORTED가 아닌 것은 그 상태의 이름으로 보인다. 사용량과 비용은 ACTUAL·ESTIMATED·UNKNOWN·UNSUPPORTED를 함께 보이고, 추정 금액을 청구액처럼 보이지 않는다. 읽지 못한 값을 0으로 보이지 않는다.
- **언어와 화면 크기**: 한국어가 기본이고 글은 한 catalogue에 둔다(둘째 언어는 같은 꼴의 다른 catalogue). desktop이 먼저이되 새 화면은 tablet과 mobile 브라우저의 viewport에서도 test한다([ADR-040](../adr/ADR-040.md) 결정 1: mobile은 responsive web의 원격 관제 대상이다).
- Reference 프로젝트의 화면을 본뜨지 않는다. 위의 "UI original design" 그대로다.
