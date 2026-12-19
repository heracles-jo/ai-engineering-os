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
