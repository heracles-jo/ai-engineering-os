// The browser API of the Control Plane (api/openapi/openapi.yaml), as far
// as the console uses it. The console is served from the same origin: the
// session is a cookie the browser sends by itself, and nothing here holds
// or reads a credential.

export type Role = "owner" | "admin" | "member";
export type TenantType = "personal" | "organization";

export interface Session {
  user: { id: string; loginName?: string; displayName: string };
  tenant: { id: string; name: string; type: TenantType };
  role: Role;
  expiresAt: string;
}

export interface Tenant {
  id: string;
  name: string;
  type: TenantType;
  role: Role;
}

export interface ConfigRevision {
  id: string;
  seq: number;
  createdAt: string;
  restoresSeq?: number;
  scopeId: string;
  tenantId: string;
}

export interface ConfigScope {
  id: string;
  kind: "user" | "tenant";
  canPublish: boolean;
  head?: ConfigRevision;
}

export interface ConfigFile { path: string; sha256: string }

export interface WorkerConfigState {
  scopeId: string;
  kind: "user" | "tenant";
  status: "applied" | "failed";
  appliedSeq?: number;
  reasonCode?: string;
  driftCount: number;
  pendingCount: number;
  conflictCount: number;
  conflicts?: { path: string; baseSha256: string; mineSha256: string; theirsSha256: string }[];
  unsyncedCount: number;
  reportedAt: string;
}

export interface Worker {
  id: string;
  tenantId: string;
  name: string;
  status: "active" | "revoked";
  ownerUserId: string;
  connected: boolean;
  createdAt: string;
  revokedAt?: string;
  lastSeenAt?: string;
  certExpiresAt?: string;
  workerVersion?: string;
  osArch?: string;
  config?: WorkerConfigState[];
}

export interface WorkerList {
  items: Worker[];
  nextCursor?: string;
}

export interface EnrollmentCode {
  code: string;
  expiresAt: string;
  serverFingerprint?: string;
}

// The fields above, by schema, for the test that holds them against the
// contract (lib/contract.test.ts).
export const usedFields = {
  Session: ["user", "tenant", "role", "expiresAt"],
  SessionUser: ["id", "loginName", "displayName"],
  SessionTenant: ["id", "name", "type"],
  Tenant: ["id", "name", "type", "role"],
  TenantList: ["items"],
  Worker: [
    "id", "tenantId", "name", "status", "ownerUserId", "connected", "createdAt", "revokedAt",
    "lastSeenAt", "certExpiresAt", "workerVersion", "osArch", "config",
  ],
  WorkerConfigState: [
    "scopeId", "kind", "status", "appliedSeq", "reasonCode", "driftCount", "pendingCount",
    "conflictCount", "conflicts", "unsyncedCount", "reportedAt",
  ],
  WorkerConfigConflict: ["path", "baseSha256", "mineSha256", "theirsSha256"],
  ConfigScopeList: ["items", "tenantId", "userId"],
  ConfigScope: ["id", "kind", "head", "canPublish"],
  ConfigRevisionList: ["items", "nextCursor"],
  ConfigRevision: ["id", "seq", "createdAt", "restoresSeq", "scopeId", "tenantId"],
  ConfigFileList: ["items"],
  ConfigFile: ["path", "sha256"],
  ConfigRollback: ["expectedParent", "targetRevisionId"],
  ConfigPublishResult: ["revision"],
  WorkerList: ["items", "nextCursor"],
  WorkerEnrollmentCode: ["code", "expiresAt", "serverFingerprint"],
  WorkerEnrollmentCodeCreate: ["name"],
  LocalLogin: ["loginName", "passphrase"],
  LocalSetup: ["code", "loginName", "displayName", "passphrase"],
  Error: ["code", "message", "traceId", "retryable"],
} as const;

// The operations the console calls, for the same test.
export const usedOperations = [
  "redeemSetupCode", "signIn", "signOut", "getSession", "switchTenant", "listTenants",
  "listConfigScopes", "listRevisions", "listRevisionFiles", "rollbackConfig",
  "listWorkers", "createWorkerEnrollmentCode", "revokeWorker", "streamEvents",
] as const;

// ApiError is an answer that is not the one asked for. status 0 means no
// answer came: the server could not be reached.
export class ApiError extends Error {
  constructor(
    readonly status: number,
    readonly code: string,
    message: string,
    readonly traceId: string = "",
    readonly retryAfterSeconds?: number,
    // What the server said of asking again, when it said anything.
    readonly retryable?: boolean,
  ) {
    super(message);
    this.name = "ApiError";
  }
}

// retries: is a reading that failed made once more? Once, when no answer
// came or the server failed. Not when the server said that asking again
// will not help (`retryable: false`): the answer would be the same.
export function retries(failures: number, err: unknown): boolean {
  return failures < 1 && err instanceof ApiError && (err.status === 0 || (err.status >= 500 && err.retryable !== false));
}

export function isUnauthenticated(err: unknown): boolean {
  return err instanceof ApiError && err.status === 401 && err.code === "unauthenticated";
}

type Fetch = typeof fetch;

// 100 a page: the console lists up to 2000 Workers of a tenant.
const maxWorkerPages = 20;

// A call that gets no answer in this long has failed: a page is not left
// waiting for ever on a connection that hangs.
export const requestLimitMs = 30_000;

// A question about the session has a shorter limit. Its answer says what
// the session was when the server gave it, and the console acts on it
// when it arrives: one that was this long on its way is not acted on.
export const sessionLimitMs = 8_000;

// either is a signal that fires when one of the two does. given is the
// one of whoever asked, if there is one.
export function either(given: AbortSignal | undefined, limit: AbortSignal): AbortSignal {
  if (!given) return limit;
  if (typeof AbortSignal.any === "function") return AbortSignal.any([given, limit]);
  // A browser without AbortSignal.any.
  const both = new AbortController();
  if (given.aborted || limit.aborted) {
    both.abort();
    return both.signal;
  }
  // Whichever fires, neither is listened to any longer. (If neither
  // does, the listeners go with the two signals: the limit is of this
  // call alone, the other of one reading.)
  const fire = () => {
    given.removeEventListener("abort", fire);
    limit.removeEventListener("abort", fire);
    both.abort();
  };
  given.addEventListener("abort", fire);
  limit.addEventListener("abort", fire);
  return both.signal;
}

async function request<T>(
  method: string,
  path: string,
  options: { body?: unknown; headers?: Record<string, string>; fetch?: Fetch; signal?: AbortSignal; limitMs?: number } = {},
): Promise<T> {
  const headers: Record<string, string> = { Accept: "application/json", ...options.headers };
  let body: string | undefined;
  if (options.body !== undefined) {
    headers["Content-Type"] = "application/json";
    body = JSON.stringify(options.body);
  }
  // The call ends at its limit, or when whoever asked gives it up.
  const signal = either(options.signal, AbortSignal.timeout(options.limitMs ?? requestLimitMs));
  let res: Response;
  try {
    res = await (options.fetch ?? fetch)(path, {
      method,
      headers,
      body,
      credentials: "same-origin",
      cache: "no-store",
      redirect: "error",
      signal,
    });
  } catch {
    throw new ApiError(0, "unreachable", "The server could not be reached.");
  }
  if (res.ok) {
    if (res.status === 204) return undefined as T;
    try {
      return (await res.json()) as T;
    } catch {
      throw new ApiError(res.status, "bad_response", "The server's answer could not be read.");
    }
  }
  const retryAfter = Number(res.headers.get("Retry-After"));
  const retryAfterSeconds = Number.isFinite(retryAfter) && retryAfter > 0 ? retryAfter : undefined;
  let code = `http_${res.status}`;
  let message = `The request failed (${res.status}).`;
  let traceId = "";
  let retryable: boolean | undefined;
  try {
    const problem: unknown = await res.json();
    if (problem && typeof problem === "object") {
      const p = problem as Record<string, unknown>;
      if (typeof p.code === "string") code = p.code;
      if (typeof p.message === "string") message = p.message;
      if (typeof p.traceId === "string") traceId = p.traceId;
      if (typeof p.retryable === "boolean") retryable = p.retryable;
    }
  } catch {
    // Not the API's error body: a proxy's page, or nothing.
  }
  throw new ApiError(res.status, code, message, traceId, retryAfterSeconds, retryable);
}

// What the console read, as far as it reads.
export interface Workers {
  items: Worker[];
  more: boolean;
}

// An answer that was for another tenant than the page asked for: the
// session has moved since the page asked about it.
const sessionMovedCode = "session_moved";

export function isSessionMoved(err: unknown): boolean {
  return err instanceof ApiError && err.code === sessionMovedCode;
}

// newKey makes an Idempotency-Key: one per thing the person asked for, the
// same for every sending of it.
export function newKey(): string {
  return crypto.randomUUID();
}

export const api = {
  // session is the session, or null when there is none.
  async session(f?: Fetch): Promise<Session | null> {
    try {
      return await request<Session>("GET", "/v1/session", { fetch: f, limitMs: sessionLimitMs });
    } catch (err) {
      if (isUnauthenticated(err)) return null;
      throw err;
    }
  },
  signIn(loginName: string, passphrase: string, f?: Fetch) {
    return request<Session>("POST", "/v1/auth/login", { body: { loginName, passphrase }, fetch: f });
  },
  setup(input: { code: string; loginName: string; displayName: string; passphrase: string }, f?: Fetch) {
    return request<Session>("POST", "/v1/auth/setup", { body: input, fetch: f });
  },
  signOut(f?: Fetch) {
    return request<void>("POST", "/v1/auth/logout", { fetch: f });
  },
  tenants(f?: Fetch, signal?: AbortSignal) {
    return request<{ items: Tenant[] }>("GET", "/v1/tenants", { fetch: f, signal });
  },
  switchTenant(id: string, f?: Fetch) {
    return request<Session>("PUT", `/v1/session/tenant/${encodeURIComponent(id)}`, { fetch: f });
  },
  async scopes(session: Session, signal?: AbortSignal, f?: Fetch) {
    const list = await request<{ items: ConfigScope[]; tenantId: string; userId: string }>(
      "GET", "/v1/config/scopes", { signal, fetch: f },
    );
    if (list.tenantId !== session.tenant.id || list.userId !== session.user.id) {
      throw new ApiError(409, sessionMovedCode, "The session has changed.");
    }
    return list.items;
  },
  async revisions(tenantId: string, scopeId: string, cursor: string, signal?: AbortSignal) {
    const query = new URLSearchParams({ scopeId, limit: "30" });
    if (cursor) query.set("cursor", cursor);
    const list = await request<{ items: ConfigRevision[]; nextCursor?: string }>("GET", `/v1/config/revisions?${query}`, { signal });
    if (list.items.some((r) => r.tenantId !== tenantId || r.scopeId !== scopeId)) {
      throw new ApiError(409, sessionMovedCode, "The session has changed.");
    }
    return list;
  },
  files(scopeId: string, id: string, signal?: AbortSignal) {
    return request<{ items: ConfigFile[] }>("GET",
      `/v1/config/revisions/${encodeURIComponent(id)}/files?${new URLSearchParams({ scopeId })}`, { signal });
  },
  rollback(scopeId: string, expectedParent: string, targetRevisionId: string, key: string, userId: string, f?: Fetch) {
    return request<{ revision: ConfigRevision }>("POST", `/v1/config/scopes/${encodeURIComponent(scopeId)}/rollback`, {
      body: { expectedParent, targetRevisionId }, headers: { "Idempotency-Key": key, "X-Expected-User-Id": userId }, fetch: f,
    });
  },
  workers(cursor?: string, f?: Fetch, signal?: AbortSignal) {
    const query = new URLSearchParams({ limit: "100" });
    if (cursor) query.set("cursor", cursor);
    return request<WorkerList>("GET", `/v1/workers?${query}`, { fetch: f, signal });
  },
  // allWorkers reads the list to its end, or as far as the console goes:
  // the pages are bounded so that a list without an end cannot keep the
  // console reading. more says that the list went on. signal is how the
  // one who asked gives the reading up: no further page is asked for.
  async allWorkers(f?: Fetch, signal?: AbortSignal): Promise<Workers> {
    const items: Worker[] = [];
    let cursor: string | undefined;
    for (let page = 0; page < maxWorkerPages; page++) {
      const list = await api.workers(cursor, f, signal);
      items.push(...list.items);
      cursor = list.nextCursor;
      if (!cursor) return { items, more: false };
    }
    return { items, more: true };
  },
  // workersOf is the list for the pages of one tenant. The server answers
  // for the tenant of the cookie, which another tab may have changed
  // since this one asked about its session: a list of another tenant is
  // not taken for this one's.
  async workersOf(tenantId: string, f?: Fetch, signal?: AbortSignal): Promise<Workers> {
    const list = await api.allWorkers(f, signal);
    if (list.items.some((w) => w.tenantId !== tenantId)) {
      throw new ApiError(409, sessionMovedCode, "The session is in another tenant now.");
    }
    return list;
  },
  createEnrollmentCode(name: string, f?: Fetch) {
    return request<EnrollmentCode>("POST", "/v1/workers/enrollment-codes", { body: { name }, fetch: f });
  },
  revokeWorker(id: string, key: string, f?: Fetch) {
    return request<Worker>("POST", `/v1/workers/${encodeURIComponent(id)}/revoke`, {
      headers: { "Idempotency-Key": key },
      fetch: f,
    });
  },
};
