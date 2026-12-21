<!-- Codex CLI의 보고서를 그대로 옮긴 것이다. 저장소 밖의 경로만 지웠고 link는 글로 바꿨다. -->
Independent review of **P1-004D** at `734a4f8`, covering POL-023, REQ-023, and AT-023.

## Findings

1. **High — Login and setup can put credentials in the URL.** login/page.tsx (web/app/login/page.tsx:32) and setup/page.tsx (web/app/setup/page.tsx:45) render enabled forms with named secret fields and no `method`. They rely on the hydrated React handler to prevent native submission. If JavaScript is disabled, blocked, or still loading when a user submits, the browser defaults to GET. The passphrase and, on setup, the one-time setup code go into the request URL and can remain in browser history or proxy access logs.

2. **Medium — Switching tenant in one tab leaves another tab reading under the wrong tenant label.** session.ts (web/components/session.ts:12), workers.ts (web/components/workers.ts:9), and events-provider.tsx (web/components/events-provider.tsx:58). Open tenant A in two tabs, switch the first tab to B, then return to the second. Its session query still says A, but the shared cookie now authorizes B. The Worker refresh can store B’s rows under A’s query key, and the reconnecting stream can deliver B’s activity into the provider still labeled A. An enrollment code created from that tab is also issued in B.

3. **Medium — An in-flight session read can overwrite a successful tenant switch or logout.** shell.tsx (web/components/shell.tsx:55) explicitly excludes the session query from cancellation, and providers.tsx (web/app/providers.tsx:23) can start that query on a 401. If a session read using the old cookie returns `null` after a successful switch writes the new session, it sends the user to `/login` with a valid new cookie. Conversely, a delayed successful read can restore the old cached session after logout writes `null`.

4. **Medium — The first `ready` can fail to refresh an older Worker snapshot.** workers.ts (web/components/workers.ts:9) starts the initial query before the stream is ready. The `ready` handler invalidates it through events-provider.tsx (web/components/events-provider.tsx:58), but React Query reuses an in-flight initial fetch while the query has no data. If the initial read captures an offline Worker, the Worker connects before the stream chooses its starting cursor, and the REST response completes after `ready`, the console displays the offline snapshot until another refresh. The new stream starts beyond the connect event, so it cannot repair that snapshot.

5. **Medium — A stalled session probe can leave the stream disconnected indefinitely.** events.ts (web/lib/events.ts:174) schedules the next connection only after the probe settles. A refused stream clears the silence watchdog, and api.ts (web/lib/api.ts:130) gives the probe no timeout or abort signal. If a proxy holds that response open, subsequent interaction cannot recover the stream because `waiting` is already false.

6. **Medium — The serial browser suite stops before the replay test.** console.spec.ts (web/e2e/console.spec.ts:158) expects an authenticated direct navigation to `/login` to redirect to `/overview`. login/page.tsx (web/app/login/page.tsx:14) redirects only after submitting the login form successfully. A signed-in user opening `/login` stays there, so this assertion fails and the later serial replay case is skipped.

7. **Low — Mutation state retains secrets after they leave the UI.** workers/page.tsx (web/app/%28console%29/workers/page.tsx:227) stores the issued code as React Query mutation data. Resetting or unmounting detaches the observer while the mutation cache still retains the result until garbage collection. login/page.tsx (web/app/login/page.tsx:17) and setup/page.tsx (web/app/setup/page.tsx:18) likewise retain failed submissions’ credentials as mutation variables.

8. **Low — A paused retry can read after the presence window closes.** providers.tsx (web/app/providers.tsx:36) disables reconnect refetches, but its retry policy does not check presence. If a refresh fails as the network goes offline, a paused retry can continue when the network returns to a visible tab that has been unattended for over two minutes. This is a late read. I found no periodic path that keeps issuing session-renewing requests indefinitely after presence expires.

9. **Low — Parallel Make can embed a missing or stale export.** Makefile (Makefile:67), Makefile (Makefile:72), and Makefile (Makefile:107) list prerequisites without dependencies enforcing their order. On a clean `make -j check`, Go can build from the placeholder and skip `TestTheBuiltConsole` before the export is copied. On a repeat build it can embed the previous export. The checked-in CI invokes Make serially.

10. **Low — The replay test’s header capture depends on TCP chunk boundaries.** link.ts (web/e2e/link.ts:33) searches each `data` chunk for a complete request header block. If the reconnect headers arrive in two chunks, the relay still forwards them and the server can replay correctly, but the test can fail because the observer missed `Last-Event-ID`.

11. **Low — Refusal backoff retries sooner than the event contract specifies.** events.ts (web/lib/events.ts:175) can retry after one second. The server sends `Retry-After: 5` when stream slots are full, and ADR-019 says the console waits that long. A ninth stream can therefore make repeated requests while all eight slots are still occupied. events.go (internal/controlplane/events.go:170) · ADR-019 (docs/adr/ADR-019.md:145)

## Checks and limits

- I found no filesystem escape or collision with `/v1`, `/healthz`, or `/readyz` in the serving path. The HTML 404 receives a page CSP, exported non-HTML assets receive the restrictive file CSP, and the ETag revalidation path showed no defect by inspection. The generated HTML and its actual browser hash behavior remain unverified.
- I found no raw HTML rendering, data-derived navigation URL, or application writes to local or session storage. Stream callback cleanup and the bounded deduplication and activity buffers showed no further defects by inspection.
- The Go and Vitest assertions generally exercise the behavior they name. The contract test checks a hand-maintained inventory, so it cannot detect a request path or field changing independently of that inventory. The browser test’s enabled login button also cannot establish hydration because the static HTML already enables it.
- `go build ./...`, `go vet ./...`, and `go test ./internal/webui/ ./internal/controlplane/` each exited 1 because the sandbox denied access to Go’s temp or cache directories. The export and `web/node_modules` were absent. TypeScript, Vitest, and browser tests were not run. The worktree remained clean.

RECORD: inaccurate (tenant isolation, secret lifetime, unattended retry behavior, initial refresh ordering, and build ordering are overstated. The committed serial browser suite cannot reach the replay case.)
VERDICT: defects found (1 high, 5 medium)
