<!-- Codex CLI의 보고서를 그대로 옮긴 것이다. 저장소 밖의 경로만 지웠고 link는 글로 바꿨다. -->
## A. Rebase

I reviewed P1-004A against POL-023, REQ-023, AT-023, ADR-019, and threat-model controls T-16 and T-41.

All six patches are identical. `git range-diff` reported six `=` entries, and the full-index binary diff for each old commit matched its new counterpart byte for byte. The tree delta from the old tip to `199bfac` also matched the delta from `ac5f9d1` to `ffd1b29`.

The two bases have no file overlap with the six rebased patches. In the full range through `9d8e276`, the records commit touches three files also changed on main: `context/ACTIVE_TASKS.yaml`, `context/HANDOFF.md`, and `context/PROJECT_STATUS.md`. That overlap concerns task status and handoff. I found no interaction with the event store, SSE route, migration, or tests.

## B. Fifth-round fixes

| Fifth-round item | Disposition |
|---|---|
| Reads could suppress keepalives indefinitely | **Resolved.** After a read crosses the deadline and returns no visible events, the successful session check sets `owed` and the handler sends a keepalive before waiting again. `internal/controlplane/events.go:220–224, 353–361, 388–405` |
| Idle stream’s first recheck test | **Partly resolved, low.** Revocation now happens inside the opening check, removing the race with the test client after `ready`. The test still measures from before the HTTP connection until the client sees EOF. A correct server can fail if the client is delayed more than the 750 ms allowance. A slow run that returns 401 can also pass without exercising an idle stream. `internal/controlplane/events_test.go:1027–1058` |
| Repeated-check cadence test | **Partly resolved, low.** It samples check starts and avoids counting from HTTP startup. Its upper bound catches scheduling from the end of each check. Its lower bound accepts checks that restart immediately: two serial 500 ms fake checks already exceed the 600 ms minimum. `internal/controlplane/events_test.go:1065–1093` |
| Busy-stream test’s first wait | **Resolved.** A stream sending only keepalives can no longer keep `next()` waiting until the suite timeout. The elapsed-time check runs after each keepalive, with up to one additional two-second receive wait. `internal/controlplane/events_test.go:287–302, 887–897` |
| Removal test has no witness that the second stream reread | **Recorded, low.** The silence window is now one second. If the notification is missed or the read finishes later, the test still passes without witnessing it. The archived mutation run shows that one run reached the path. `internal/controlplane/events_integration_test.go:510–526`, `docs/adr/ADR-019.md:180`, `context/evidence/P1-004A/mutation_check_db.txt:1` |
| Fallback polling and epoch-discovery wording | **Resolved.** The ADR and runbook now account for a slow read delaying the next check and poll. `docs/adr/ADR-019.md:64`, `docs/runbooks/RECOVERY.md:115–117` |
| First message during shutdown | **Partly resolved, low.** The main shutdown paragraph now allows `ready`, `resync`, or a pre-frame 401. The preceding paragraph still says the exception lets the opener send `ready`. An old-epoch cursor can send `resync`. `docs/adr/ADR-019.md:108–110` |
| Five-second query limit and pending evidence | **Resolved.** The test pins the limit to five seconds, T-41 cites the new regression test, and the evidence and traceability records exist. The separate `TO CURRENT_USER` test gap remains documented. `internal/controlplane/events_test.go:1251–1269`, `docs/security/THREAT_MODEL.md:75`, `docs/TRACEABILITY.csv:24`, `docs/adr/ADR-019.md:166` |

The handler goroutine alone reads and writes `owed`. `look` sets it, and `send` clears it after a successful write. The Hub watcher cancels the context, and the cancellation callback updates write state under a mutex. Neither accesses `owed`. A `resync` or an event batch clears the flag, so it cannot insert a keepalive between a `resync` and the next replay batch on the same check. Consecutive keepalives can follow separate checks. I found no duplicate from a single check, replay loss, or `owed` data race. `internal/controlplane/events.go:208–224, 282–315, 329–424`

- **Low — A final keepalive can race with shutdown.** If the Hub closes after a successful post-read check, `send` can begin before the cancellation callback sets `ended`. A writable connection can receive one final control frame. The callback interrupts a blocked write, and the normal cancellation path then ends the stream. `internal/controlplane/events.go:282–301, 335–341, 397–413`
- **Low — The advertised 15-second cadence is still approximate.** An empty read starting at 14.9 seconds and finishing at 19 seconds delays the keepalive until after the subsequent check. The fix removes indefinite suppression. The contract and OpenAPI still say every 15 seconds. `internal/controlplane/events.go:346–361, 397–405`, `api/CONTRACTS.md:140`, `api/openapi/openapi.yaml:1393`
- **Low — The new regression test can fail on a slow startup.** Blocking check three isolates the post-read keepalive on the intended path. If startup reaches the first-frame guard after 300 ms, check two is spent before `ready`. Check three is then the post-read check and is held by the test, so a correct handler times out in the assertion. `internal/controlplane/events_test.go:1100–1132`, `internal/controlplane/events.go:264–274`

## C. Evidence and records

The five ranges and ten verdicts in the README match the archived reports. The round-five Codex text matches the supplied original after link and path normalization. I checked rounds one through four for consistency with their follow-up reports and the README, but had no separate originals for a verbatim comparison. The round-four correction is consistent with both archived reports, and the Claude probe supports **zero keepalives in 30 intervals** at its 100 ms test cadence. `context/evidence/P1-004A/README.md:71–90`, `context/evidence/P1-004A/claude_review_5.md:44–51,85`

The logs support 17 integration packages and 18 in the reported race run, with `api` accounting for the extra package. They support 40 non-DB mutations detected across two runs, including two initial setup failures that were rerun, and 36 DB mutations detected. The archived contract check passed. The bundle validator independently reported 21 `NOT_RUN`, 8 `PARTIAL`, and 1 `PASSED`. `AT-023 PARTIAL` is fair: the server evidence covers Worker and configuration events, replay, `resync`, and tenant isolation. Browser reconnect, task/attempt/approval events, and the approval/stop UI remain listed as pending. `evals/CASES.json:232–241`, `docs/TRACEABILITY.csv:24`

- **Low — Smoke step 7 gives the retry interval as the measured recovery time.** The README says the listener was back after one second. The smoke output says two seconds. `context/evidence/P1-004A/README.md:50`, `context/evidence/P1-004A/smoke_local.txt:84–88`
- **Low — The archive supports only part of the shutdown detail.** The output shows both waiting requests were cut off and the process exited after 15 seconds. The second 10-second process exit, the precise 10.5-second `503` log entries, and the old binary still running after 40 seconds are author-reported observations without corresponding output in the archive. Step 11 likewise prints the two-error count without the error entries. The user’s brief confirms the second measurement. I found no claim of independent reproduction or approval. `context/evidence/P1-004A/README.md:54–55,87–90`, `context/evidence/P1-004A/smoke_local.txt:106–118`

The other smoke steps match the retained output, including two keepalives after 36 seconds, ordered replay, epoch renewal, the ninth-stream 429, logout closure, and prompt exit with an ordinary open stream. The standalone build and the race run’s timezone have no separate captured command output. Gitleaks found no leaks in the records commit or evidence directory. A separate pattern check found no token-shaped credentials or local user paths in the added material.

## D. Whole-change verdict

The earlier blocking findings remain closed by inspection. Session checks guard both startup and replay, an authorization change causes a reread before delivery, forced shutdown cancels a request waiting in opening authentication, and the database-wide epoch covers cursors issued before a tenant has any events. The transaction protections for Worker revocation and concurrent first reports also remain in place. I found no new high or medium defect. `internal/controlplane/events.go:239–274, 343–395`, `cmd/controlplane/main.go:498–505, 552–565`, `internal/events/events.go:239–249, 293–304`

The earlier `NOTIFY` finding remains conditional on deployment. If another login can connect to this database, it can receive tenant IDs and event timing. The migration leaves that connection restriction to the deployment runbook. I could not verify deployed grants. `db/migrations/00010_events.sql:60–67`, `docs/adr/ADR-019.md:143`, `docs/runbooks/RECOVERY.md:116`

The worktree stayed clean. `git diff --check` passed for the code-fix range and flagged trailing whitespace in the records commit at `smoke_local.txt:79`. Go tests stopped before compilation because the sandbox denied creation of a temporary build directory, and escalation was rejected. I did not independently run the PostgreSQL, mutation, or binary smoke tests.

READ: 9d8e276d8ec50b6d3ced7aeea14a94b7742cea38
RECORD: inaccurate (listener recovery timing and incomplete output for the shutdown measurements)
VERDICT: no high or medium defects
