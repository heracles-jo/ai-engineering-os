<!-- 새 문맥의 Claude reviewer의 보고서를 그대로 옮긴 것이다. 저장소 밖의 경로만 지웠고 link는 글로 바꿨다. -->
# Independent review — P1-004D (console served by the Control Plane)

- **Task / policy:** P1-004D · POL-023 · AT-023
- **Commit reviewed:** `734a4f8c5ce298e668060202f1ed2cb1523c07bd`, diff `7d3a2c9..HEAD` (one commit, 49 files)
- **Worktree:** `<review worktree>` — all paths below are relative to it. Nothing was modified; `git status` was clean after the commands.

**What I ran**

| Command | Result |
|---|---|
| `go build ./...` | exit 0 |
| `go vet ./internal/webui/ ./internal/controlplane/ ./cmd/controlplane/` | no output |
| `go test -count=1 ./internal/webui/ ./internal/controlplane/` | both `ok` |
| `go test -v -run 'TestTheBuiltConsole\|TestTheHash' ./internal/webui/` | `TestTheBuiltConsole` SKIPPED (no `dist` in this checkout) |

**What I did not run:** `tsc`, `eslint`, `vitest`, `next build`, and the Playwright tests (`web/node_modules` is absent and `make test-e2e` was excluded). Everything about the TypeScript and about browser behaviour is from reading, not observation.

## Findings

### MEDIUM-1 — A tenant switch (or new sign-in) in another tab leaves this tab labelled with the old tenant while it reads and writes in the new one

**Where**
- `web/components/session.ts:11-19` — session query has `staleTime: Infinity` and `refetchOnWindowFocus: false`.
- `web/components/events-provider.tsx:44, 58-61, 82-85` — every "read again" excludes the session (`notSession`).
- `web/lib/live.ts:67-79` — the `resync` reason is dropped.
- `web/components/workers.ts:10` — the key carries the tenant id of the cached session, not of the cookie.

**What is wrong.** The session cookie is browser-wide, but each tab's idea of which tenant it is in is fixed at load. It is re-asked only after a 401. A tenant switch elsewhere produces no 401, because the new cookie is valid. The server does tell the console: the reconnecting stream gets `resync {"reason":"scope"}` (`internal/controlplane/events.go:250-251`). The console only shows a "may be missing" line and re-reads everything except the session.

**Scenario**
1. Tab A is on `/workers` in tenant T1. In tab B the same person switches to T2.
2. `identity.SwitchTenant` revokes the old session and sets a new cookie.
3. Within 15 s the server ends A's stream. A's EventSource reconnects with the new cookie and gets `resync(scope)` for T2. T2's events now flow into A's "recent activity".
4. The person returns to A. Both `onReturn` and react-query's focus refetch re-read `["workers", T1]` with the T2 cookie.
5. A now shows T2's Workers under T1's name in the header, the tenant selector and the overview subtitle, with T1's role deciding which revoke buttons appear.
6. "Create enrollment code" in A mints a code in T2 while the page says T1. A PC can be enrolled into the wrong tenant.

A sign-out followed by a different user's sign-in in tab B gives the same result with the user label: A's `wake()` probe gets 200 for the other user's session and carries on.

**Record.** ADR-021 decision 4 (line 50) says a tenant switch never shows another tenant's list "even for a moment". That holds only for a switch made in the same tab, which is all the e2e test covers.

**Confidence.** High on the code path; not run in a browser.

**Fix direction.** Re-ask the session on `resync` (at least on reason `scope`) and when a person returns, or compare `Worker.tenantId` / `Envelope.tenantId` with the session's tenant.

### MEDIUM-2 — The silence watchdog discards the browser's reconnecting EventSource, so replay only works for cuts shorter than about 35–50 s

**Where**
- `web/lib/events.ts:214-220` — `heard()` arms the 50 s timer.
- `web/lib/events.ts:256-262` — `onerror` with `readyState !== CLOSED` neither re-arms nor suspends it.
- `web/lib/messages.ts:86` — the user-facing text.

**What is wrong.** The timer is re-armed only by `onopen` or a message. While the connection is cut, the browser's own EventSource (the only holder of `Last-Event-ID`) keeps retrying. When the timer fires, 50 s after the last message (35–50 s after the cut, given 15 s keepalives), `connect()` closes that EventSource and opens a new one that cannot name a place. Every later one is replaced after another 50 s.

**Scenario.** Wi-Fi drops for 60–90 s, or the server or a proxy takes a minute to restart. When the network is back the console gets `ready {resumed:false}`, shows the "gap" line, and the events in between are not replayed. The server still holds them (1000 per tenant), and the browser alone would have asked for them.

**Why medium, and the caveat.** State stays correct: it is re-read and the gap is announced. This is a judgment call on severity. What tips it:
- ADR-019 decision 3 chose a count-based window so that a quiet tenant gets even days-old events replayed. This client can never present a place older than about 50 s of silence.
- The page text promises replay after a cut without qualification.
- ADR-021 limit 2 does say a reconnect "after silence" loses the place, but not that every ordinary cut over about 35 s is such a silence.
- The e2e replay test cuts for a few seconds only, and would itself show a gap if the cut ran past about 35 s. No vitest covers "silent while the browser is reconnecting".

If the intent is that replay covers only short cuts, this becomes a wording fix in the ADR and `messages.ts` (low).

**Fix direction.** Do not replace a source whose `readyState` is CONNECTING, or give that case a much longer limit.

### LOW-1 — `/404.html`, `/index.html` and `/_not-found.html` are served with 200

**Where:** `internal/webui/webui.go:201-203` (exact-name lookup) runs before the exclusion at `:211`.

`GET /404.html` returns the not-found page with status 200, `Cache-Control: no-cache` and an ETag. `GET /index.html` is a second address of the index. ADR-021 decision 2 (line 32) and the code comment at `webui.go:208-210` say the opposite. `TestWhatIsNotThereIsNotFound` checks `/index`, `/404` and `/_not-found` but not the `.html` spellings. No security effect.

### LOW-2 — The enrollment code and typed passphrases outlive what the record says

**Where:** `web/app/(console)/workers/page.tsx:230, 257`; `web/app/login/page.tsx:17-24`; `web/app/setup/page.tsx:18-25`.

`create.reset()` and unmounting only detach the observer. By react-query v5 defaults (from memory; `node_modules` is absent) the mutation stays in the app-wide `MutationCache` for `gcTime` = 5 minutes, with `state.data.code` intact. The cache lives in `Providers` and survives page changes. A failed sign-in or setup keeps `{loginName, passphrase}` in `state.variables` the same way; only a successful sign-in clears it (`client.clear()`).

ADR-021 decision 4 (line 52) and open risk 53 say the code is gone when the person presses "clear" or leaves the page. It is memory only, never storage, and the code is single-use with a 10-minute life. `gcTime: 0` on these three mutations would make the record true. The "copy" button also puts the code on the clipboard, which the record does not mention.

### LOW-3 — More than 2000 Workers shows none, with the wrong message; a failed first load shows "no Workers"

**Where:** `web/lib/api.ts:206-216`; `web/app/(console)/workers/page.tsx:265, 274-284`; `web/app/(console)/overview/page.tsx:118, 128-138`.

- `allWorkers` throws `ApiError(0, "too_many_workers")` after 20 pages. Status 0 makes `describe()` say "could not reach the server" and makes the retry rule read all 20 pages a second time.
- With no earlier data, `list` is `[]`, so the page shows that error next to "no Workers are registered".
- The same empty-state text appears beside the error for any failed first load (500, network).

ADR-021 limit 7 says up to 2000 are shown; with 2001 none are.

### LOW-4 — Narrow races around a same-tab tenant switch (not sure they can be hit in practice)

**Where:** `web/app/providers.tsx:23-25`; `web/components/shell.tsx:56-61`; `web/lib/events.ts:174-187`.

- **Old-cookie probe.** The 401 defence re-asks the session. If that `GET /v1/session` leaves with the old cookie (the 401 overtook the PUT's `Set-Cookie`) and its answer lands after `onSuccess`, the session becomes `null` and the person is on `/login` holding a valid cookie. The same shape exists via the stream's `signedIn()` probe if the EventSource was mid-reconnect at the switch.
- **Poisoned old key.** A read triggered between the browser storing the new cookie and `onSuccess` running is filed under `["workers", oldTenant]` with the new tenant's data. Switching back within the 5-minute gc shows it until the refetch lands.

Both windows are milliseconds wide and need a coincident event, tick or focus. `cancelQueries` covers only what was in flight before the PUT.

### LOW-5 — Event bursts are not coalesced and superseded reads are not aborted

**Where:** `web/lib/live.ts:80-85`; `web/components/events-provider.tsx:58-61`; `web/lib/api.ts:117-137` (no `AbortSignal`).

Each event calls `invalidateQueries`, which starts a new `allWorkers()`. The superseded one keeps paging because the fetch takes no signal. A replay of N events (up to 1000), or a gateway restart with W Workers (2W events), fires N full list reads from every attended tab. ADR-021 limit 7 records "the whole list on every event" but not the multiplication.

The missing signal also means no request has a timeout. A `signedIn()` probe that never answers leaves the stream at "reconnecting" until the browser gives up.

### LOW-6 — Tests that say more than they show, and timing assumptions

- **`web/e2e/console.spec.ts:98`.** "The page ran its scripts" is asserted by the sign-in button being enabled, which is already true of the prerendered HTML. Later steps (the `/overview` to `/login` redirect) do need scripts, so the suite as a whole still fails if scripts are blocked.
- **`web/e2e/console.spec.ts:200-304`.** The replay and refusal tests need `present()` to be true: no input for under 2 real minutes since the `page.goto` at line 201. Otherwise the refused stream waits for a person and the state is not re-read. Nothing in the tests says so. Typical run is well under that, but a slow runner or an added step fails it obscurely. The replay test also needs the cut to stay under about 35 s (MEDIUM-2).
- **`web/e2e/link.ts:33-39`.** A stream is recorded only if the whole request head arrives in one TCP chunk. Otherwise `resumed.length &gt; 0` fails. This is a false failure, not a false pass.
- **`web/lib/contract.test.ts:16-22` with `web/lib/api.ts:65-85`.** The test holds the hand-kept `usedFields` list against the contract, not the interfaces the pages use. A field added to `Worker` but not to the list passes. `Envelope`'s fields are not held against `event.schema.json` at all.
- **`internal/webui/webui_test.go:264-271`.** `TestTheBuiltConsole` is the only Go check of real Next.js output and is skipped without `dist`. CI's Linux job builds `dist` first, so it runs there. It does not run on the macOS job or in a plain `go test`.

### LOW-7 — Build ordering and stale build output

**Where:** `Makefile:63-65, 72, 107`.

- "The console is built first" rests on prerequisite order. Under `make -j`, `go vet`/`go test`/`go build` can run while `web-dist` is deleting and copying `internal/webui/dist`.
- `build` does not depend on `web-dist`, and `dist` is gitignored, so it survives branch switches. `make build` after a checkout silently embeds whatever console was last built, and the binary logs "console ready". `TestTheBuiltConsole` then runs against that stale output.
- ADR-021 limit 5 mentions only the no-console case.

### LOW-8 — Record wording: percent-encoded `/v1` and probe paths do reach the console handler

**Where:** `internal/controlplane/router.go:111-115`; `docs/security/THREAT_MODEL.md` T-42.

chi routes on `URL.RawPath` when it is set. `/%76%31/session`, `/v1%2Fsession` and `/%68ealthz` match no route and go to `NotFound`, which is the console. The console looks up the decoded path, finds no such file, and answers its 404 page. No effect today. The statement holds only while the export has nothing named `v1/…`, `healthz` or `readyz`. The `/v1` sub-router also inherits the console as its `NotFound` (chi `Mount`); it is unreachable only because of the catch-all at `router.go:159`.

## Areas checked with nothing found

**A. Serving.**
- *Paths:* map lookup only, no file system at request time; `..`, encoded dots, `//` and directories all give 404. The placeholder is not served. Routes win over the console, so the console cannot shadow `/v1`, `/healthz` or `/readyz`. The gateway listener forwards only `POST` enroll to the API (`internal/gateway/server.go:150-169`), so the console is not exposed there.
- *CSP hashes:* the tokenizer returns script text raw, with CR LF normalized and NUL replaced, which is what a browser hashes. Scripts with `src` are skipped, duplicates collapsed, self-closing or odd forms fail closed.
- *CSP coverage:* no `unsafe-*`. The policy is on every HTML answer including the 404 page. Non-page files get `default-src 'none'`. Plain 404 and 405 are `text/plain` with `nosniff`. `/v1` JSON carries `nosniff`, so `'self'` cannot load it as script.
- *Caching:* immutable only under `_next/static/`; `no-cache` plus a strong content ETag elsewhere; `no-store` on 404; a 304 repeats the CSP.
- *Methods:* GET and HEAD only, with `Allow` on 405.

**B. Unattended tab.** I found no path by which an honest unattended tab calls a session-renewing endpoint repeatedly.
- `refetchInterval` is off and `refetchOnReconnect` is off.
- Focus refetch needs `visibilitychange`.
- The 30 s tick and every event-driven read are gated by `present()`.
- The refused-stream probe is gated, and re-gated on each retry.
- The retry and silence timers only open `/v1/events`, which does not renew.
- The 401 handler fires only after a read a person caused.
- One bounded exception: a fetch paused offline (react-query `networkMode: online`) resumes once when the network returns.

Same-tab sign-in, sign-out and tenant switch are otherwise sound: `client.clear()` on sign-in and setup, the tenant in the Workers key, and `EventsProvider` keyed by tenant so stream and activity reset.

**C. Stream client.** The generation and source-identity guards cover late callbacks, the in-flight probe and both timers. `close()` clears both timers. Dedupe is bounded at 2000 and activity at 100. Backoff is 1, 2, 4, 8, 16, 30, 30 s and resets on live. `wake()` is a no-op unless waiting. The one "stuck" state (refused while nobody is there shows "reconnecting" until input) is the documented design.

**D. XSS and data.** No `dangerouslySetInnerHTML`, `innerHTML`, `eval`, storage, `document.cookie` or `NEXT_PUBLIC_*`. All API and event values render as text. URL parts use `encodeURIComponent`. The post-sign-in target is fixed. The `aeos-worker enroll --server … --server-fingerprint …` command and the `AEOS_ENROLLMENT_CODE` variable match `cmd/worker/main.go`.

**F. CI.** Steps are in a workable order. `test-e2e.sh` pins PostgreSQL by digest, generates secrets per run without printing them, and refuses a binary with no console. Playwright keeps no trace, video or screenshot. The macOS job compiles with the placeholder alone (`all:dist`).

**G. Records.** Dependency versions, `go.sum` unchanged, the eleven e2e tests, and every test name cited in T-42 and T-43 match the code.

## Not verified

- The build figures in ADR-021 (7 pages, 47 inline scripts, 47 files, byte totals, 103 MiB).
- That `next build` emits only names `go:embed` accepts. Bad names are skipped silently.
- That the e2e suite and `make check` pass.
- Chromium's actual CSP and EventSource behaviour.

RECORD: inaccurate (ADR-021 decision 2: `/404.html` and `/index.html` answer 200; decision 4 and risk 53: the enrollment code stays in the mutation cache up to 5 minutes after "clear" or leaving; decision 4: "another tenant's list is never shown" fails after a switch in another tab; limit 7: over 2000 Workers shows none, not 2000; decision 5, limit 2 and the page text do not say that any cut over about 35–50 s loses the replay; T-42: percent-encoded `/v1` and probe paths do reach the console handler)
VERDICT: defects found (0 high, 2 medium)
