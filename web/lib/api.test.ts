import { describe, expect, it } from "vitest";

import { api, ApiError, isUnauthenticated } from "./api";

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
    expect((await api.allWorkers(two.f)).map((w) => w.id)).toEqual(["a", "b"]);
    expect(two.calls.map((c) => c.url)).toEqual(["/v1/workers?limit=100", "/v1/workers?limit=100&cursor=n1"]);
    const endless = server(...Array.from({ length: 25 }, () => json(200, { items: [], nextCursor: "again" })));
    const err = await failure(api.allWorkers(endless.f));
    expect(err.code).toBe("too_many_workers");
    expect(endless.calls).toHaveLength(20);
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
