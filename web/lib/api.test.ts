import { describe, expect, it, vi } from "vitest";

import { api, ApiError, either, isSessionMoved, isUnauthenticated, requestLimitMs, retries, sessionLimitMs } from "./api";

interface Call {
  url: string;
  init: RequestInit;
}

function server(...answers: (Response | Error)[]) {
  const calls: Call[] = [];
  const f = ((url: string, init: RequestInit) => {
    calls.push({ url, init });
    const answer = answers.shift();
    if (!answer) throw new Error("no answer left");
    return answer instanceof Error ? Promise.reject(answer) : Promise.resolve(answer);
  }) as unknown as typeof fetch;
  return { f, calls };
}

const json = (status: number, body: unknown, headers: Record<string, string> = {}) =>
  new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json", ...headers } });

async function failure(p: Promise<unknown>): Promise<ApiError> {
  try {
    await p;
  } catch (err) {
    if (err instanceof ApiError) return err;
    throw err;
  }
  throw new Error("the call did not fail");
}

describe("the API client", () => {
  it("sends the cookie of this origin only, and never follows a redirect or keeps an answer", async () => {
    const { f, calls } = server(json(200, { items: [] }));
    await api.tenants(f);
    expect(calls[0].url).toBe("/v1/tenants");
    expect(calls[0].init).toMatchObject({ method: "GET", credentials: "same-origin", cache: "no-store", redirect: "error" });
    expect(calls[0].init.body).toBeUndefined();
  });

  it("gives every call a limit, and says a call that ran into it could not reach the server", async () => {
    const { f, calls } = server(json(200, { items: [] }));
    await api.tenants(f);
    expect(calls[0].init.signal).toBeInstanceOf(AbortSignal);
    expect(calls[0].init.signal?.aborted).toBe(false);
    const hung: typeof fetch = (_url, init) =>
      new Promise((_resolve, reject) => {
        expect(init?.signal).toBeInstanceOf(AbortSignal);
        reject(new DOMException("The operation timed out.", "TimeoutError"));
      });
    await expect(api.tenants(hung)).rejects.toMatchObject({ status: 0, code: "unreachable" });
  });

  it("says there is no session as null, and anything else as an error", async () => {
    const none = server(json(401, { code: "unauthenticated", message: "Sign in to continue.", traceId: "t1" }));
    expect(await api.session(none.f)).toBeNull();
    const down = server(json(503, { code: "unavailable", message: "x", traceId: "t2", retryable: true }));
    const err = await failure(api.session(down.f));
    expect([err.status, err.code, err.traceId]).toEqual([503, "unavailable", "t2"]);
    expect(isUnauthenticated(err)).toBe(false);
    // A wrong passphrase is 401 too, and is not the end of a session.
    const wrong = server(json(401, { code: "invalid_credentials", message: "x", traceId: "t3" }));
    expect(isUnauthenticated(await failure(api.signIn("a", "b", wrong.f)))).toBe(false);
  });

  it("carries the body as JSON and the key of a revocation as a header", async () => {
    const { f, calls } = server(json(200, {}), json(200, {}), json(201, { code: "c", expiresAt: "x" }));
    await api.signIn("alice", "a passphrase", f);
    expect(calls[0].init.body).toBe(JSON.stringify({ loginName: "alice", passphrase: "a passphrase" }));
    expect((calls[0].init.headers as Record<string, string>)["Content-Type"]).toBe("application/json");
    await api.revokeWorker("id/../x", "key-0123456789abcdef", f);
    expect(calls[1].url).toBe("/v1/workers/id%2F..%2Fx/revoke");
    expect(calls[1].init.method).toBe("POST");
    expect((calls[1].init.headers as Record<string, string>)["Idempotency-Key"]).toBe("key-0123456789abcdef");
    await api.createEnrollmentCode("pc", f);
    expect((calls[2].init.headers as Record<string, string>)["Idempotency-Key"]).toBeUndefined();
  });

  it("reads the list of Workers to its end, and not forever", async () => {
    const two = server(json(200, { items: [{ id: "a" }], nextCursor: "n1" }), json(200, { items: [{ id: "b" }] }));
    const whole = await api.allWorkers(two.f);
    expect([whole.items.map((w) => w.id), whole.more]).toEqual([["a", "b"], false]);
    expect(two.calls.map((c) => c.url)).toEqual(["/v1/workers?limit=100", "/v1/workers?limit=100&cursor=n1"]);
    // A list that goes on: what was read is shown, and that there is more.
    const endless = server(...Array.from({ length: 25 }, (_, i) => json(200, { items: [{ id: `w${i}` }], nextCursor: "again" })));
    const part = await api.allWorkers(endless.f);
    expect([part.items.length, part.more]).toEqual([20, true]);
    expect(endless.calls).toHaveLength(20);
  });

  it("has a signal for two that fires when either does, with or without the browser's own", () => {
    const any = AbortSignal.any;
    for (const own of [true, false]) {
      // A browser that has no AbortSignal.any.
      if (!own) (AbortSignal as { any?: unknown }).any = undefined;
      try {
        const limit = new AbortController();
        expect(either(undefined, limit.signal)).toBe(limit.signal);
        for (const which of ["given", "limit"] as const) {
          const given = new AbortController();
          const other = new AbortController();
          const both = either(given.signal, other.signal);
          expect(both.aborted, `${own} ${which}`).toBe(false);
          (which === "given" ? given : other).abort();
          expect(both.aborted, `${own} ${which}`).toBe(true);
        }
        const gone = new AbortController();
        gone.abort();
        expect(either(gone.signal, limit.signal).aborted).toBe(true);
        expect(either(new AbortController().signal, AbortSignal.abort()).aborted).toBe(true);
      } finally {
        AbortSignal.any = any;
      }
    }
  });

  it("does not go on listening to the one signal once the other has fired, where the browser has no signal for two", () => {
    const any = AbortSignal.any;
    (AbortSignal as { any?: unknown }).any = undefined;
    try {
      // Who listens to a signal, counted.
      const counted = () => {
        const c = new AbortController();
        let listeners = 0;
        const add = c.signal.addEventListener.bind(c.signal);
        const remove = c.signal.removeEventListener.bind(c.signal);
        c.signal.addEventListener = ((...args: Parameters<typeof add>) => {
          listeners++;
          add(...args);
        }) as typeof add;
        c.signal.removeEventListener = ((...args: Parameters<typeof remove>) => {
          listeners--;
          remove(...args);
        }) as typeof remove;
        return { c, listeners: () => listeners };
      };
      // One reading asks for many pages: each call has its own limit,
      // all have the reading's signal.
      const given = counted();
      for (let page = 0; page < 3; page++) {
        const limit = counted();
        const both = either(given.c.signal, limit.c.signal);
        expect(given.listeners()).toBe(1);
        limit.c.abort();
        expect(both.aborted).toBe(true);
        expect(given.listeners()).toBe(0);
        expect(limit.listeners()).toBe(0);
      }
      const limit = counted();
      either(given.c.signal, limit.c.signal);
      given.c.abort();
      expect(limit.listeners()).toBe(0);
      // One that has fired already is not listened to at all.
      const late = counted();
      expect(either(given.c.signal, late.c.signal).aborted).toBe(true);
      expect(late.listeners()).toBe(0);
    } finally {
      AbortSignal.any = any;
    }
  });

  it("gives a question about the session less time than any other call", async () => {
    const limits: number[] = [];
    const timeout = vi.spyOn(AbortSignal, "timeout").mockImplementation((ms: number) => {
      limits.push(ms);
      return new AbortController().signal;
    });
    try {
      const { f } = server(new Response(JSON.stringify({ items: [] }), { status: 200 }), new Response("{}", { status: 200 }));
      await api.tenants(f);
      await api.session(f);
      expect(limits).toEqual([requestLimitMs, sessionLimitMs]);
      expect(sessionLimitMs).toBeLessThan(requestLimitMs);
    } finally {
      timeout.mockRestore();
    }
  });

  it("asks for no further page of a list once the reading is given up", async () => {
    const given = new AbortController();
    const urls: string[] = [];
    const f = ((url: string, init: RequestInit) => {
      urls.push(url);
      // What the call goes by is not only the signal it was given: it has
      // its own limit as well.
      expect(init.signal).toBeInstanceOf(AbortSignal);
      expect(init.signal).not.toBe(given.signal);
      // As a browser does: a call whose signal has fired fails.
      if (init.signal?.aborted) return Promise.reject(new DOMException("Aborted.", "AbortError"));
      // The one who asked gives up while the first page is on its way.
      given.abort();
      return Promise.resolve(json(200, { items: [{ id: "a", tenantId: "t1" }], nextCursor: "c1" }));
    }) as unknown as typeof fetch;
    const err = await failure(api.workersOf("t1", f, given.signal));
    expect(err.code).toBe("unreachable");
    expect(urls).toHaveLength(2);
    // Without anybody to give it up, a call still has its own limit.
    const alone = server(json(200, { items: [] }));
    await api.workersOf("t1", alone.f);
    expect(alone.calls[0].init.signal?.aborted).toBe(false);
  });

  it("does not take the list of another tenant for the one it asked for", async () => {
    const own = server(json(200, { items: [{ id: "a", tenantId: "t1" }] }));
    expect((await api.workersOf("t1", own.f)).items).toHaveLength(1);
    const none = server(json(200, { items: [] }));
    expect((await api.workersOf("t1", none.f)).items).toEqual([]);
    const moved = server(json(200, { items: [{ id: "a", tenantId: "t1" }, { id: "b", tenantId: "t2" }] }));
    const err = await failure(api.workersOf("t1", moved.f));
    expect(isSessionMoved(err)).toBe(true);
    expect(isUnauthenticated(err)).toBe(false);
  });

  it("makes an error of what is not the API's answer", async () => {
    const unreachable = server(new TypeError("failed to fetch"));
    expect((await failure(api.tenants(unreachable.f))).status).toBe(0);
    const page = server(new Response("<html>bad gateway</html>", { status: 502 }));
    const err = await failure(api.tenants(page.f));
    expect([err.status, err.code]).toEqual([502, "http_502"]);
    const garbled = server(new Response("not json", { status: 200 }));
    expect((await failure(api.tenants(garbled.f))).code).toBe("bad_response");
    const limited = server(json(429, { code: "too_many_enrollment_codes", message: "x", traceId: "t" }, { "Retry-After": "7" }));
    expect((await failure(api.createEnrollmentCode("pc", limited.f))).retryAfterSeconds).toBe(7);
    const empty = server(new Response(null, { status: 204 }));
    expect(await api.signOut(empty.f)).toBeUndefined();
  });
});

describe("configuration", () => {
  it("drops scopes from another tenant or user even without a head", async () => {
    const session = { user: { id: "me" }, tenant: { id: "a" } } as import("./api").Session;
    for (const [userId, tenantId] of [["other", "a"], ["me", "b"]]) {
      const { f } = server(json(200, { userId, tenantId, items: [] }));
      await expect(api.scopes(session, undefined, f)).rejects.toMatchObject({ code: "session_moved" });
    }
  });

  it("does not take the history of another tenant or scope for the one it asked for", async () => {
    // These two calls take no fetch of their own: the browser's is put in its place.
    const revision = (tenantId: string, scopeId: string) => ({ id: "r", seq: 1, createdAt: "", tenantId, scopeId });
    try {
      const own = server(json(200, { items: [revision("a", "s"), revision("a", "s")], nextCursor: "next" }));
      vi.stubGlobal("fetch", own.f);
      expect(await api.revisions("a", "s", "")).toMatchObject({ nextCursor: "next" });
      expect(own.calls[0].url).toBe("/v1/config/revisions?scopeId=s&limit=30");
      const more = server(json(200, { items: [] }));
      vi.stubGlobal("fetch", more.f);
      expect((await api.revisions("a", "s", "next")).items).toEqual([]);
      expect(more.calls[0].url).toBe("/v1/config/revisions?scopeId=s&limit=30&cursor=next");
      for (const [tenantId, scopeId] of [["b", "s"], ["a", "other"]]) {
        const moved = server(json(200, { items: [revision("a", "s"), revision(tenantId, scopeId)] }));
        vi.stubGlobal("fetch", moved.f);
        expect(isSessionMoved(await failure(api.revisions("a", "s", "")))).toBe(true);
      }
    } finally {
      vi.unstubAllGlobals();
    }
  });

  it("asks for the files of one revision of one scope, with both ids as data", async () => {
    const { f, calls } = server(json(200, { items: [{ path: "a.md", sha256: "0" }] }));
    vi.stubGlobal("fetch", f);
    try {
      expect((await api.files("scope&x=1", "id/../x")).items).toHaveLength(1);
    } finally {
      vi.unstubAllGlobals();
    }
    expect(calls[0].url).toBe("/v1/config/revisions/id%2F..%2Fx/files?scopeId=scope%26x%3D1");
    expect(calls[0].init.method).toBe("GET");
  });

  it("reads once more what may have failed by chance, and not what the server says will fail again", async () => {
    const answer = (status: number, body: unknown) => failure(api.tenants(server(json(status, body)).f));
    const unverified = await answer(503, { code: "revision_unverified", message: "x", traceId: "t", retryable: false });
    expect([unverified.code, unverified.retryable]).toEqual(["revision_unverified", false]);
    expect(retries(0, unverified)).toBe(false);
    const busy = await answer(503, { code: "unavailable", message: "x", traceId: "t", retryable: true });
    expect(busy.retryable).toBe(true);
    expect(retries(0, busy)).toBe(true);
    // Once.
    expect(retries(1, busy)).toBe(false);
    // An answer that says nothing of it (a proxy's page), and no answer at all.
    const page = await failure(api.tenants(server(new Response("<html>bad gateway</html>", { status: 502 })).f));
    expect(page.retryable).toBeUndefined();
    expect(retries(0, page)).toBe(true);
    expect(retries(0, await failure(api.tenants(server(new TypeError("failed to fetch")).f)))).toBe(true);
    // What the person asked for was refused: asking again is theirs to do.
    expect(retries(0, await answer(404, { code: "not_found", message: "x", traceId: "t", retryable: false }))).toBe(false);
    expect(retries(0, await answer(429, { code: "too_many", message: "x", traceId: "t", retryable: true }))).toBe(false);
    expect(retries(0, new Error("not the API's"))).toBe(false);
  });

  it("binds a rollback to the chosen head, target and idempotency key", async () => {
    const { f, calls } = server(json(202, { revision: { seq: 3 } }));
    await api.rollback("test", "two", "one", "test-key", "me", f);
    expect(calls[0].url).toBe("/v1/config/scopes/test/rollback");
    expect(new Headers(calls[0].init.headers).get("Idempotency-Key")).toBe("test-key");
    expect(new Headers(calls[0].init.headers).get("X-Expected-User-Id")).toBe("me");
    expect(JSON.parse(String(calls[0].init.body))).toEqual({ expectedParent: "two", targetRevisionId: "one" });
  });
});
