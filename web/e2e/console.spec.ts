import { execFile, spawn, type ChildProcess } from "node:child_process";
import http from "node:http";
import { createHash } from "node:crypto";
import { mkdirSync, readFileSync, writeFileSync } from "node:fs";
import path from "node:path";
import { promisify } from "node:util";

import { expect, request, test, type APIRequestContext, type BrowserContext, type Page, type Request, type Response } from "@playwright/test";

import { Link } from "./link";

// The console in a real browser, against the real Control Plane with the
// console in it, a real PostgreSQL and real Workers (scripts/test-e2e.sh
// starts them and says where they are). The tests are one story and run
// in order: each goes on from where the one before left the server.

const env = (name: string): string => {
  const v = process.env[name];
  if (!v) throw new Error(`${name} is not set: run scripts/test-e2e.sh`);
  return v;
};
const serverPort = Number(env("AEOS_E2E_PORT"));
const direct = `http://127.0.0.1:${serverPort}`;
const passphrase = env("AEOS_E2E_PASSPHRASE");
const workerBinary = env("AEOS_E2E_WORKER");
const gateway = env("AEOS_E2E_GATEWAY");
const work = env("AEOS_E2E_WORK");
const loginName = "e2e";
const displayName = "E2E 사용자";
const workerName = "pc-e2e";
const stateDir = path.join(work, "pc1", "state");

const run = promisify(execFile);

test.describe.configure({ mode: "serial" });

let link: Link;
let context: BrowserContext;
let page: Page;
let worker: ChildProcess | null = null;
// What the browser itself complained about: a script or style its policy
// refused, or an error nothing caught.
const complaints: string[] = [];

// newWindow opens another window of the same browser (the same cookie),
// whose complaints are collected like the first one's.
async function newWindow(): Promise<Page> {
  const opened = await context.newPage();
  opened.on("console", (message) => {
    const text = message.text();
    if (/Content Security Policy|Refused to/i.test(text)) complaints.push(text);
  });
  opened.on("pageerror", (err) => complaints.push(String(err)));
  return opened;
}

function startWorker(): void {
  worker = spawn(workerBinary, ["run", "--state-dir", stateDir], { stdio: "ignore" });
}

async function stopWorker(): Promise<void> {
  const w = worker;
  worker = null;
  if (!w || w.exitCode !== null) return;
  const gone = new Promise<void>((resolve) => w.once("exit", () => resolve()));
  w.kill("SIGTERM");
  await gone;
}

// api is the Control Plane asked directly, past the link, as the person
// signed in to the browser.
async function api(): Promise<APIRequestContext> {
  return request.newContext({ baseURL: direct, storageState: await context.storageState() });
}

// The console's own alerts: the framework keeps one of its own outside main.
const alert = () => page.getByRole("main").getByRole("alert");
const stream = () => page.getByTestId("stream-status");
const row = () => page.locator(`[data-testid="worker"][data-name="${workerName}"]`);
const activity = () => page.getByTestId("activity-event");

test.beforeAll(async ({ browser }) => {
  link = new Link(serverPort);
  await link.up();
  context = await browser.newContext({ baseURL: `http://127.0.0.1:${link.port}`, locale: "ko-KR" });
  page = await newWindow();
});

test.afterAll(async () => {
  await stopWorker();
  await context?.close();
  await link?.down();
});

test("the console comes from the Control Plane, under a policy that allows only its own scripts", async () => {
  const response = await page.goto("/login");
  expect(response?.status()).toBe(200);
  const policy = response?.headers()["content-security-policy"] ?? "";
  expect(policy).toContain("default-src 'self'");
  expect(policy).toMatch(/script-src 'self'( 'sha256-[A-Za-z0-9+/=]+')+;/);
  expect(policy).toContain("frame-ancestors 'none'");
  expect(policy).not.toContain("unsafe");
  expect(response?.headers()["x-content-type-options"]).toBe("nosniff");
  await expect(page.getByRole("heading", { name: "로그인" })).toBeVisible();

  // A page of the console proper sends who has no session to sign in. It
  // is the page's script that does: this is also what shows that the
  // scripts ran under the policy, and not only the first HTML was shown.
  await page.goto("/overview");
  await expect(page).toHaveURL(/\/login$/);
  await page.goto("/");
  await expect(page).toHaveURL(/\/login$/);

  // What is not a page is 404 with the console's own page; the API is
  // not the console's.
  const missing = await page.goto("/no-such-page");
  expect(missing?.status()).toBe(404);
  await expect(page.getByRole("heading", { name: "없는 화면입니다" })).toBeVisible();
  const session = await page.request.get("/v1/session");
  expect(session.status()).toBe(401);
  expect(session.headers()["content-type"]).toContain("application/json");
});

test("a form sent before the console's script runs does not put what was typed in the address", async ({ browser }) => {
  // A browser that runs no script stands for the moment before the
  // page's script has taken the form over: the browser then sends the
  // form itself. It must go in the body, where it is refused, and not
  // into the address, where a passphrase would stay in the history and
  // in the logs of whatever stands in between.
  const plain = await browser.newContext({ baseURL: `http://127.0.0.1:${link.port}`, locale: "ko-KR", javaScriptEnabled: false });
  const bare = await plain.newPage();
  for (const path of ["/login", "/setup"]) {
    await bare.goto(path);
    const inputs = await bare.locator("form input").all();
    expect(inputs.length).toBeGreaterThan(1);
    for (const input of inputs) await input.fill("typed-and-not-for-the-address");
    const answered = bare.waitForResponse((r) => r.request().isNavigationRequest());
    await bare.locator('form button[type="submit"]').click();
    const response = await answered;
    expect(response.request().method()).toBe("POST");
    expect(response.status()).toBe(405);
    expect(new URL(bare.url()).search).toBe("");
    expect(bare.url()).not.toContain("typed");
  }
  await plain.close();
});

test("the first person sets up their account with the one-time code", async () => {
  await page.goto("/setup");
  await page.getByLabel("설정 code").fill(env("AEOS_E2E_SETUP_CODE"));
  await page.getByLabel("로그인 이름").fill(loginName);
  await page.getByLabel("표시 이름").fill(displayName);
  await page.getByLabel("암호문", { exact: true }).fill(passphrase);
  await page.getByLabel("암호문 다시 입력").fill(`${passphrase} x`);
  await page.getByRole("button", { name: "계정 만들기" }).click();
  await expect(alert()).toHaveText("두 암호문이 다릅니다.");
  await expect(page).toHaveURL(/\/setup$/);

  await page.getByLabel("암호문 다시 입력").fill(passphrase);
  await page.getByRole("button", { name: "계정 만들기" }).click();
  await expect(page).toHaveURL(/\/overview$/);
  await expect(page.getByTestId("signed-in-as")).toHaveText(`${displayName} · 소유자`);
  await expect(page.getByRole("heading", { name: "개요", level: 1 })).toBeVisible();
  await expect(stream()).toHaveAttribute("data-state", "live");
  await expect(page.getByText("등록된 Worker가 없습니다.")).toBeVisible();

  // The code was for once: a second account cannot be made with it.
  const again = await (await api()).post("/v1/auth/setup", {
    data: { code: env("AEOS_E2E_SETUP_CODE"), loginName: "second", displayName: "Second", passphrase },
  });
  expect(again.status()).toBe(401);
});

test("signing out ends the session, and signing in needs the passphrase", async () => {
  // Once signed out the console asks for nothing that needs a session.
  const refused: string[] = [];
  const note = (response: Response) => {
    if (response.status() === 401) refused.push(new URL(response.url()).pathname);
  };
  page.on("response", note);
  await page.getByRole("button", { name: "로그아웃" }).click();
  await expect(page).toHaveURL(/\/login$/);
  await expect(page.getByRole("heading", { name: "로그인" })).toBeVisible();
  await page.waitForTimeout(500);
  page.off("response", note);
  expect(refused).toEqual([]);
  // Who has no session is sent to sign in. (Seen in another window: this
  // one is not loaded anew, so that it keeps what it has in memory for
  // what is looked at below.)
  const elsewhere = await newWindow();
  await elsewhere.goto("/workers");
  await expect(elsewhere).toHaveURL(/\/login$/);
  await elsewhere.close();

  await page.getByLabel("로그인 이름").fill(loginName);
  await page.getByLabel("암호문").fill(`${passphrase} wrong`);
  await page.getByRole("button", { name: "로그인" }).click();
  await expect(alert()).toContainText("로그인 이름이나 암호문이 맞지 않습니다.");
  await expect(page).toHaveURL(/\/login$/);

  // While the sign-in is on its way, another tab says that the session
  // changed. What the sign-in answers is then not taken for the session
  // (which of the two came last is not known): the tab asks, and goes by
  // the answer. Every question about the session is held back here until
  // the test lets it go.
  // Each is answered as the test says: with what the server answers, or
  // with "no session" (what a question that was asked too early might
  // have been answered).
  const questions: Array<(how: "server" | "none") => void> = [];
  await page.route("**/v1/session", async (route) => {
    const how = await new Promise<"server" | "none">((resolve) => questions.push(resolve));
    const answer =
      how === "server"
        ? route.continue()
        : route.fulfill({ status: 401, contentType: "application/json", body: JSON.stringify({ code: "unauthenticated", message: "no session" }) });
    // (The page may have let go of one that it gave up.)
    await answer.catch(() => {});
  });
  let arrived!: () => void;
  const answered = new Promise<void>((resolve) => (arrived = resolve));
  let release!: () => void;
  const held = new Promise<void>((resolve) => (release = resolve));
  await page.route("**/v1/auth/login", async (route) => {
    const response = await route.fetch();
    arrived();
    await held;
    await route.fulfill({ response });
  });
  // The list of Workers is held back, to see what the console shows
  // before it has read it.
  let show!: () => void;
  const listHeld = new Promise<void>((resolve) => (show = resolve));
  await page.route("**/v1/workers*", async (route) => {
    await listHeld;
    await route.continue().catch(() => {});
  });
  const announce = () =>
    page.evaluate(() => {
      const channel = new BroadcastChannel("aeos-session");
      channel.postMessage("changed");
      channel.close();
    });
  const signingIn = page.getByRole("button", { name: "로그인하는 중…" });
  await page.getByLabel("암호문").fill(passphrase);
  await page.getByRole("button", { name: "로그인" }).click();
  await answered;
  // Told, the tab asks (somebody is at it).
  await announce();
  await expect.poll(() => questions.length).toBe(1);
  // The sign-in answers. That is not written: the question under way is
  // given up (it was asked before) and the session is asked about again.
  release();
  await expect.poll(() => questions.length).toBe(2);
  await page.waitForTimeout(300);
  await expect(page).toHaveURL(/\/login$/);
  await expect(signingIn).toBeDisabled();
  // Another change is announced before that is answered. The question is
  // given up once more; what it is given up with (what was known before:
  // no session) is not taken for the answer.
  await announce();
  await expect.poll(() => questions.length).toBe(3);
  await page.waitForTimeout(300);
  await expect(page).toHaveURL(/\/login$/);
  await expect(signingIn).toBeDisabled();
  expect(questions).toHaveLength(3);
  // The two questions that were given up are answered now, with "no
  // session". Nothing is made of that: the sign-in is neither over nor
  // said to have ended without a session.
  questions[0]("none");
  questions[1]("none");
  await page.waitForTimeout(500);
  await expect(page).toHaveURL(/\/login$/);
  await expect(signingIn).toBeDisabled();
  await expect(page.getByText("지금은 세션이 없습니다")).toHaveCount(0);
  // The last one is answered by the server: there is a session, and
  // the page goes on.
  questions[2]("server");
  await expect(page).toHaveURL(/\/overview$/);
  expect(questions).toHaveLength(3);
  await page.unroute("**/v1/session");
  await page.unroute("**/v1/auth/login");
  // What this window had read for the session that ended went with it:
  // the list is being read, and the one read before is not shown
  // meanwhile.
  await expect(page.getByText("불러오는 중…").first()).toBeVisible();
  await expect(page.getByText("등록된 Worker가 없습니다.")).toHaveCount(0);
  show();
  await expect(page.getByText("등록된 Worker가 없습니다.")).toBeVisible();
  await page.unroute("**/v1/workers*");
  await expect(stream()).toHaveAttribute("data-state", "live");
  await expect(page.getByTestId("session-unsure")).toHaveCount(0);
  // Who is signed in is not shown the sign-in page.
  await page.goto("/login");
  await expect(page).toHaveURL(/\/overview$/);
});

test("a Worker is enrolled with a code from the console and shows up as it happens", async () => {
  await page.getByRole("navigation").getByRole("link", { name: "Worker" }).click();
  await expect(page).toHaveURL(/\/workers$/);
  await expect(page.getByTestId("no-workers")).toBeVisible();
  await expect(stream()).toHaveAttribute("data-state", "live");

  await page.getByLabel("Worker 이름").fill(workerName);
  await page.getByRole("button", { name: "등록 code 만들기" }).click();
  const panel = page.getByTestId("enrollment-code");
  await expect(panel).toBeVisible();
  const code = (await panel.getByTestId("code").textContent()) ?? "";
  const fingerprint = (await panel.getByTestId("fingerprint").textContent()) ?? "";
  expect(code.length).toBeGreaterThan(8);
  expect(fingerprint).toMatch(/^sha256:[0-9a-f]{64}$/);

  // The real Worker enrolls with what the console showed. The page is
  // not reloaded: the row appears because the event arrived.
  mkdirSync(path.join(work, "pc1"), { recursive: true });
  await run(
    workerBinary,
    ["enroll", "--state-dir", stateDir, "--server", gateway, "--server-fingerprint", fingerprint, "--key-storage", "file"],
    { env: { ...process.env, AEOS_ENROLLMENT_CODE: code } },
  );
  await expect(row()).toHaveAttribute("data-presence", "never");
  await expect(row()).toContainText("내 Worker");

  await panel.getByRole("button", { name: "code를 화면에서 지웁니다" }).click();
  await expect(panel).toHaveCount(0);
  await expect(page.getByText(code)).toHaveCount(0);

  startWorker();
  await expect(row()).toHaveAttribute("data-presence", "connected");
  await expect(row()).toContainText("접속 중");
  await stopWorker();
  await expect(row()).toHaveAttribute("data-presence", "offline");
});

test("what happened while the connection was cut is replayed when it is back", async () => {
  await page.goto("/overview");
  await expect(stream()).toHaveAttribute("data-state", "live");
  await expect(page.getByText("아직 일어난 일이 없습니다.")).toBeVisible();
  // A second window of the same session, with a clock the test can move:
  // for it the connection will have been away for more than a minute.
  const long = await newWindow();
  await long.clock.install();
  await long.goto("/overview");
  await expect(long.getByTestId("stream-status")).toHaveAttribute("data-state", "live");

  startWorker();
  await expect(activity()).toHaveCount(1);
  await expect(activity().first()).toHaveAttribute("data-type", "worker.connected");
  await expect(page.getByTestId("count-connected")).toHaveText("1");
  await expect(long.getByTestId("activity-event")).toHaveCount(1);
  const streamsBefore = link.streams.length;

  // The connection is cut. The browser keeps trying by itself.
  await link.down();
  await expect(stream()).toHaveAttribute("data-state", "reconnecting");

  // Meanwhile the Worker goes and comes back: two events the page cannot
  // get. The server is asked directly until both have happened.
  const server = await api();
  const connected = async () => {
    const list = await (await server.get("/v1/workers")).json();
    return list.items[0].connected as boolean;
  };
  await stopWorker();
  await expect.poll(connected).toBe(false);
  startWorker();
  await expect.poll(connected).toBe(true);
  await expect(activity()).toHaveCount(1);
  await expect(stream()).toHaveAttribute("data-state", "reconnecting");
  // In the second window a minute passes meanwhile: longer than the
  // console waits for a sign of life from a stream. The browser is still
  // trying, and says so each time an attempt fails (about every three
  // seconds): that is a sign of life, and its connection, the only one
  // that knows where the stream was, is not given up for a new one. The
  // window's clock is moved in steps with real seconds in between, in
  // which the browser tries again.
  await expect(long.getByTestId("stream-status")).toHaveAttribute("data-state", "reconnecting");
  for (let step = 0; step < 4; step++) {
    await new Promise((resolve) => setTimeout(resolve, 4_000));
    await long.clock.fastForward(15_000);
  }
  await expect(long.getByTestId("stream-status")).toHaveAttribute("data-state", "reconnecting");

  await link.up();
  await expect(stream()).toHaveAttribute("data-state", "live");
  await expect(activity()).toHaveCount(3);
  await expect(long.getByTestId("stream-status")).toHaveAttribute("data-state", "live");
  await expect(long.getByTestId("activity-event")).toHaveCount(3);
  await expect(long.getByTestId("activity-gap")).toHaveCount(0);
  await expect(long.getByTestId("activity-resync")).toHaveCount(0);
  await long.close();
  // Newest first: connected, disconnected, and the one from before.
  expect(await activity().evaluateAll((items) => items.map((i) => i.getAttribute("data-type")))).toEqual([
    "worker.connected",
    "worker.disconnected",
    "worker.connected",
  ]);
  const sequences = await activity().evaluateAll((items) => items.map((i) => Number(i.getAttribute("data-sequence"))));
  expect(sequences[0]).toBeGreaterThan(sequences[1]);
  expect(sequences[1]).toBeGreaterThan(sequences[2]);
  // It was a replay and not a fresh start: nothing says events may be
  // missing, and the browser asked from the place it had.
  await expect(page.getByTestId("activity-gap")).toHaveCount(0);
  await expect(page.getByTestId("activity-resync")).toHaveCount(0);
  // Both windows came back, and each named its place.
  const resumed = link.streams.slice(streamsBefore);
  expect(resumed.length).toBeGreaterThan(1);
  for (const place of resumed) expect(place).toMatch(/^[0-9a-f-]{36}:[0-9a-f-]{36}:\d+$/);
  // The state was read again, too.
  await expect(page.getByTestId("count-connected")).toHaveText("1");
  await server.dispose();
});

// open asks for a stream of events as the signed-in person and keeps it
// when it is given one.
function open(cookie: string): Promise<{ status: number; req: http.ClientRequest }> {
  return new Promise((resolve) => {
    const req = http.get({ host: "127.0.0.1", port: serverPort, path: "/v1/events", headers: { Cookie: cookie } }, (res) => {
      res.on("data", () => {});
      res.on("error", () => {});
      resolve({ status: res.statusCode ?? 0, req });
    });
    req.on("error", () => {});
  });
}

// hold opens n streams and keeps them. The server may not have noticed yet
// that the page's own stream is gone: a refusal is tried again for a while.
async function hold(cookie: string, n: number): Promise<http.ClientRequest[]> {
  const held: http.ClientRequest[] = [];
  for (let tries = 0; held.length < n; tries++) {
    const { status, req } = await open(cookie);
    if (status === 200) {
      held.push(req);
      continue;
    }
    req.destroy();
    if (status !== 429 || tries > 100) throw new Error(`a held stream was answered ${status}`);
    await new Promise((resolve) => setTimeout(resolve, 200));
  }
  return held;
}

test("a stream that was refused starts anew, reads the state again and says that events may be missing", async () => {
  // What follows is what the console does while a person is at it (it
  // asks about the session after a refusal, and reads the state): a key
  // is pressed, so that it does not depend on how long ago the page was
  // opened.
  await page.keyboard.press("Shift");
  await expect(stream()).toHaveAttribute("data-state", "live");
  const cookies = (await context.cookies()).map((c) => `${c.name}=${c.value}`).join("; ");
  // One person may hold 8 streams. The page holds one: with 8 more the
  // page's next connection is refused (429), which a browser's
  // EventSource does not get over by itself.
  await link.down();
  await expect(stream()).toHaveAttribute("data-state", "reconnecting");
  const held = await hold(cookies, 8);
  expect((await open(cookies)).status).toBe(429);
  const refused = page.waitForResponse((r) => r.url().endsWith("/v1/events") && r.status() === 429);
  await link.up();
  await refused;
  await expect(stream()).toHaveAttribute("data-state", "reconnecting");

  // Something happens while the page has no stream.
  await stopWorker();
  for (const req of held) req.destroy();
  await expect(stream()).toHaveAttribute("data-state", "live", { timeout: 40_000 });
  await expect(page.getByTestId("activity-gap")).toHaveCount(1);
  await expect(page.getByTestId("count-connected")).toHaveText("0");
});

// connected waits until the Control Plane itself says that the Worker is
// connected, or that it is not.
async function connected(want: boolean): Promise<void> {
  const server = await api();
  await expect
    .poll(
      async () => {
        const list = (await (await server.get("/v1/workers")).json()) as { items: Array<{ name: string; connected: boolean }> };
        return list.items.some((w) => w.name === workerName && w.connected);
      },
      { timeout: 20_000 },
    )
    .toBe(want);
  await server.dispose();
}

test("what was being read when the stream began is read again, and the older answer is not shown", async () => {
  await connected(false);
  // The page's first reading of the Workers is taken now, while the Worker
  // is away, and its answer is held back. The stream is held back too.
  let releaseList = () => {};
  const listHeld = new Promise<void>((resolve) => (releaseList = resolve));
  let releaseStream = () => {};
  const streamHeld = new Promise<void>((resolve) => (releaseStream = resolve));
  let taken = () => {};
  const listTaken = new Promise<void>((resolve) => (taken = resolve));
  // The page of the test before is put away first: a reading of its own
  // must not be the one that is held.
  await page.goto("about:blank");
  let first = true;
  await page.route("**/v1/workers*", async (route) => {
    if (!first) return route.continue();
    first = false;
    const old = await route.fetch();
    taken();
    await listHeld;
    await route.fulfill({ response: old });
  });
  await page.route("**/v1/events", async (route) => {
    await streamHeld;
    await route.continue();
  });
  const cut: string[] = [];
  const noteCut = (r: Request) => {
    const path = new URL(r.url()).pathname;
    if (path === "/v1/workers") cut.push(path);
  };
  page.on("requestfailed", noteCut);
  const opened = Date.now();
  await page.goto("/overview");
  await listTaken;

  // The Worker connects after that reading and before the stream begins:
  // no event will tell the page of it.
  startWorker();
  await connected(true);
  releaseStream();
  await expect(stream()).toHaveAttribute("data-state", "live");
  // The stream is ready: whatever was read before may be older than it,
  // so the page reads again and shows that.
  await expect(page.getByTestId("count-connected")).toHaveText("1");
  // It was the stream that had it read, and not the reading the page
  // makes every half minute: that one was not due yet.
  expect(Date.now() - opened).toBeLessThan(25_000);
  // The reading that was under way was given up: its request was cut.
  // Its answer, let go now, has nowhere to arrive.
  expect(cut).toEqual(["/v1/workers"]);
  page.off("requestfailed", noteCut);
  releaseList();
  await page.waitForTimeout(1_000);
  await expect(page.getByTestId("count-connected")).toHaveText("1");
  await page.unroute("**/v1/workers*");
  await page.unroute("**/v1/events");

  await stopWorker();
  await expect(page.getByTestId("count-connected")).toHaveText("0");
});

test("another tenant is another console: nothing of the first is shown in it", async () => {
  const server = await api();
  const made = await server.post("/v1/tenants", { data: { name: "E2E 조직" }, headers: { "Idempotency-Key": "e2e-tenant-0000000001" } });
  expect(made.status()).toBe(201);
  await server.dispose();

  await page.goto("/workers");
  await expect(row()).toBeVisible();
  // Another tab of the same browser, on the same tenant. It shares the
  // session cookie with the first.
  const other = await newWindow();
  // What the other tab's stream of events is sent, as the browser has it.
  const wire = await other.context().newCDPSession(other);
  await wire.send("Network.enable");
  const sent: string[] = [];
  wire.on("Network.eventSourceMessageReceived", (message) => sent.push(message.data));
  await other.goto("/workers");
  await expect(other.locator(`[data-testid="worker"][data-name="${workerName}"]`)).toBeVisible();
  await expect(other.getByLabel("Worker 이름")).toBeEnabled();
  await expect(other.getByTestId("stream-status")).toHaveAttribute("data-state", "live");
  // The other tab is told that the session changed when nothing did (the
  // word carries nothing: this is all another tab ever says; the first
  // tab, from which it is sent here, hears it too). It asks about its
  // session, finds it as it was, reads its pages again, and goes on with
  // the stream it had: a doubt that comes and goes does not start the
  // stream anew, which would lose its place.
  const streams: string[] = [];
  const sessions: string[] = [];
  // What it reads for its pages.
  const lists: string[] = [];
  const noteRequest = (r: Request) => {
    const path = new URL(r.url()).pathname;
    if (path === "/v1/events") streams.push(path);
    else if (path === "/v1/session") sessions.push(path);
    else if (path.startsWith("/v1/")) lists.push(path);
  };
  other.on("request", noteRequest);
  // The person was typing in the other tab, and went to the first: the
  // other is hidden when it is told.
  await other.getByLabel("Worker 이름").focus();
  const show = (state: "visible" | "hidden") =>
    other.evaluate((to) => {
      Object.defineProperty(document, "visibilityState", { value: to, configurable: true });
      Object.defineProperty(document, "hidden", { value: to === "hidden", configurable: true });
      document.dispatchEvent(new Event("visibilitychange", { bubbles: true }));
    }, state);
  await show("hidden");
  let find = () => {};
  const unfound = new Promise<void>((resolve) => (find = resolve));
  await other.route("**/v1/session", async (route) => {
    await unfound;
    await route.continue();
  });
  await page.evaluate(() => {
    const channel = new BroadcastChannel("aeos-session");
    channel.postMessage("changed");
    channel.close();
  });
  // Nobody is at it: it is in doubt, and asks nothing.
  await expect(other.getByTestId("session-unsure")).toHaveAttribute("data-doubt", "asking");
  await other.waitForTimeout(1_000);
  expect(sessions).toEqual([]);
  expect(lists).toEqual([]);
  // The Worker (which was stopped) connects, and the tab's stream says
  // so: nothing is read for that either.
  startWorker();
  await connected(true);
  await expect.poll(() => sent.some((data) => data.includes('"worker.connected"'))).toBe(true);
  await other.waitForTimeout(500);
  expect(sessions).toEqual([]);
  expect(lists).toEqual([]);
  // The person comes back to it. Coming back to a window is a reason to
  // read what is old: but the session is asked about first, and until it
  // has answered nothing else is read.
  await show("visible");
  await expect.poll(() => sessions.length).toBe(1);
  await other.waitForTimeout(500);
  expect(lists).toEqual([]);
  // What had the keyboard does not have it while the console is out of
  // use.
  await expect(other.getByLabel("Worker 이름")).not.toBeFocused();
  // Nor is anything read for what happens while the question is on its
  // way, with somebody there: the Worker goes away, the tab's stream
  // says so, and the tab, which reads its list at such an event, does
  // not. (The question has eight seconds: the Worker is stopped here,
  // and not started, because that takes no time.)
  await stopWorker();
  await expect.poll(() => sent.some((data) => data.includes('"worker.disconnected"'))).toBe(true);
  await other.waitForTimeout(500);
  expect(lists).toEqual([]);
  expect(sessions).toHaveLength(1);
  await expect(other.getByTestId("session-unsure")).toHaveAttribute("data-doubt", "asking");
  // The session answers as it was: now the tab reads. What had the
  // keyboard has it again.
  find();
  await expect(other.getByTestId("session-unsure")).toHaveCount(0);
  await expect.poll(() => lists.length).toBeGreaterThan(0);
  await expect(other.locator(`[data-testid="worker"][data-name="${workerName}"]`)).toHaveAttribute("data-presence", "offline");
  await expect(other.getByLabel("Worker 이름")).toBeFocused();
  expect(sessions).toHaveLength(1);
  await other.unroute("**/v1/session");
  await wire.detach();
  await connected(false);
  await expect(other.locator(`[data-testid="worker"][data-name="${workerName}"]`)).toBeVisible();
  await expect(other.getByLabel("Worker 이름")).toBeEnabled();
  await other.waitForTimeout(1_000);
  other.off("request", noteRequest);
  expect(streams).toEqual([]);
  await expect(other.getByTestId("stream-status")).toHaveAttribute("data-state", "live");
  // What the other tab will be told about its session is held back.
  let answer = () => {};
  const unanswered = new Promise<void>((resolve) => (answer = resolve));
  await other.route("**/v1/session", async (route) => {
    await unanswered;
    await route.continue();
  });
  const switcher = page.getByLabel("Tenant");
  await expect(switcher.locator("option")).toHaveCount(2);
  // The list of the new tenant is held back. Until it arrives the page
  // shows no list at all: not the one it has of the first tenant.
  let release = () => {};
  const held = new Promise<void>((resolve) => (release = resolve));
  await page.route("**/v1/workers*", async (route) => {
    await held;
    await route.continue();
  });
  const switched = page.waitForResponse((r) => new URL(r.url()).pathname.startsWith("/v1/session/tenant/") && r.request().method() === "PUT");
  await switcher.selectOption({ label: "E2E 조직 (조직 · 소유자)" });
  expect((await switched).status()).toBe(200);
  await expect(row()).toHaveCount(0);
  await expect(page.getByTestId("no-workers")).toHaveCount(0);
  release();
  await expect(page.getByTestId("no-workers")).toBeVisible();
  await expect(row()).toHaveCount(0);
  await page.unroute("**/v1/workers*");
  // The other tab was told that the session changed, and nothing but
  // that. Until it knows what its session is now, nothing in it can be
  // used: what it shows is of the first tenant, and what it would do
  // would be done in the second. (Only being told puts it in this state:
  // what its stream may tell it later does not.)
  const org = await switcher.locator("option", { hasText: "E2E 조직" }).getAttribute("value");
  const personalBefore = await other.getByLabel("Tenant").inputValue();
  expect(personalBefore).not.toBe(org);
  await expect(other.getByTestId("session-unsure")).toBeVisible({ timeout: 5_000 });
  await expect(other.getByTestId("session-unsure")).toHaveAttribute("data-doubt", "asking");
  await expect(other.getByLabel("Tenant")).toBeDisabled();
  await expect(other.getByLabel("Tenant")).toHaveValue(personalBefore);
  await expect(other.getByLabel("Worker 이름")).toBeDisabled();
  await expect(other.getByRole("button", { name: "등록 code 만들기" })).toBeDisabled();
  await expect(other.getByRole("button", { name: "로그아웃" })).toBeDisabled();
  // No link of it can be followed either: a click where the link is goes
  // nowhere.
  await expect(other.locator("fieldset[inert]")).toHaveCount(1);
  const link = await other.getByRole("navigation").getByRole("link", { name: "개요" }).boundingBox();
  expect(link).not.toBeNull();
  await other.mouse.click(link!.x + link!.width / 2, link!.y + link!.height / 2);
  await other.waitForTimeout(500);
  expect(new URL(other.url()).pathname).toBe("/workers");
  // Its session answers. Nobody touched the tab: it is in the new tenant
  // too, shows that tenant's data under that tenant's name, and can be
  // used again.
  answer();
  await expect(other.getByLabel("Tenant")).toHaveValue(org ?? "", { timeout: 5_000 });
  await expect(other.getByTestId("session-unsure")).toHaveCount(0);
  await expect(other.getByTestId("no-workers")).toBeVisible({ timeout: 5_000 });
  await expect(other.getByLabel("Worker 이름")).toBeEnabled();
  await other.unroute("**/v1/session");
  await other.close();
  await expect(stream()).toHaveAttribute("data-state", "live");
  await page.getByRole("navigation").getByRole("link", { name: "개요" }).click();
  await expect(page.getByText("E2E 조직 · 조직")).toBeVisible();
  await expect(page.getByText("아직 일어난 일이 없습니다.")).toBeVisible();

  // What happens in the first tenant does not arrive here.
  startWorker();
  await page.waitForTimeout(4_000);
  await expect(activity()).toHaveCount(0);

  const personal = await switcher.locator("option", { hasText: "개인" }).getAttribute("value");
  await switcher.selectOption(personal);
  await expect(page.getByTestId("signed-in-as")).toHaveText(`${displayName} · 소유자`);
  await expect(page.getByTestId("count-active")).toHaveText("1");
  await expect(stream()).toHaveAttribute("data-state", "live");
});

test("a console nobody is at reads nothing, and reads again when somebody is back", async ({ browser }) => {
  // Another window of the same session, with a clock the test can move.
  const idle = await browser.newContext({
    baseURL: `http://127.0.0.1:${link.port}`,
    locale: "ko-KR",
    storageState: await context.storageState(),
  });
  const window = await idle.newPage();
  await window.clock.install();
  // The readings of the list of Workers: how many were begun, how many
  // are over.
  const list = { begun: 0, over: 0, read: 0 };
  const answers = new Map<Request, number>();
  window.on("response", (r) => void answers.set(r.request(), r.status()));
  const ofList = (r: Request) => new URL(r.url()).pathname === "/v1/workers";
  window.on("request", (r) => void (ofList(r) && list.begun++));
  // read: answered in full, with the list. A reading that failed or was
  // refused is over too, and is made again a second later: it is not
  // one to go on after.
  window.on("requestfinished", (r) => void (ofList(r) && (list.over++, answers.get(r) === 200 && list.read++)));
  window.on("requestfailed", (r) => void (ofList(r) && list.over++));
  await window.goto("/overview");
  await expect(window.getByTestId("stream-status")).toHaveAttribute("data-state", "live");
  await expect(window.getByTestId("count-connected")).toHaveText("1");
  // The window read the list when it opened and again when its stream
  // began. Both are over before the clock is moved: a call that is under
  // way when half a minute passes at once is past its limit (the test's
  // clock moves AbortSignal.timeout too), fails, and is made again,
  // which is not what is looked at here.
  await expect.poll(() => list.begun >= 2 && list.over === list.begun).toBe(true);

  // While somebody is there the list of Workers is read again every half
  // minute, event or no event: not every change is told by one.
  // That reading is over, too, before the clock is moved again.
  const before = { ...list };
  await window.clock.fastForward(31_000);
  await expect.poll(() => list.read > before.read && list.over === list.begun).toBe(true);
  const reads: string[] = [];
  window.on("request", (r) => {
    const pathname = new URL(r.url()).pathname;
    if (pathname.startsWith("/v1/") && pathname !== "/v1/events") reads.push(pathname);
  });

  // Nobody touches it for three minutes. In that time the stream was
  // silent for the window's clock, so the window opened it again: it is
  // waited for, so that what happens next happens on the new stream.
  await window.clock.fastForward("03:00");
  await expect(window.getByTestId("activity-gap")).toHaveCount(1);
  await expect(window.getByTestId("stream-status")).toHaveAttribute("data-state", "live");
  await expect(window.getByTestId("behind")).toBeVisible();
  // A stream that began again is a reason to ask about the session. For
  // a window nobody is at the question waits, and until it is answered
  // nothing in the window can be used.
  await expect(window.getByTestId("session-unsure")).toHaveAttribute("data-doubt", "asking");
  await expect(window.getByRole("button", { name: "로그아웃" })).toBeDisabled();
  await stopWorker();
  // The event arrives all the same: the stream is not a use of the
  // session. The state is not read: that would be one.
  await expect(window.getByTestId("activity-event").first()).toHaveAttribute("data-type", "worker.disconnected");
  await expect(window.getByTestId("behind")).toBeVisible();
  await window.waitForTimeout(2_000);
  expect(reads).toEqual([]);
  await expect(window.getByTestId("count-connected")).toHaveText("1");

  // Somebody is back (a click anywhere in the window): the session is
  // asked about first, and once it has answered the state is read.
  let tell = () => {};
  const untold = new Promise<void>((resolve) => (tell = resolve));
  await window.route("**/v1/session", async (route) => {
    await untold;
    await route.continue();
  });
  await window.mouse.click(20, 20);
  await expect.poll(() => reads).toEqual(["/v1/session"]);
  await window.waitForTimeout(1_000);
  expect(reads).toEqual(["/v1/session"]);
  await expect(window.getByTestId("count-connected")).toHaveText("1");
  tell();
  await expect(window.getByTestId("count-connected")).toHaveText("0");
  await expect(window.getByTestId("behind")).toHaveCount(0);
  await expect(window.getByTestId("session-unsure")).toHaveCount(0);
  await expect(window.getByRole("button", { name: "로그아웃" })).toBeEnabled();
  expect(reads[0]).toBe("/v1/session");
  expect(reads).toContain("/v1/workers");
  await idle.close();
  startWorker();
});

test("compare published revisions and confirm a rollback to make a new head", async () => {
  await page.goto("/settings/sync");
  await expect(page.getByText(/아직 게시한 설정/)).toBeVisible();
  await expect(stream()).toHaveAttribute("data-state", "live");
  const server = await api();
  const dir = path.join(work, "publisher");
  const bundle = path.join(work, "changes.bundle");
  mkdirSync(path.join(dir, ".aeos"), { recursive: true });
  mkdirSync(path.join(dir, "shared"));
  const git = (...args: string[]) => run("git", args, {
    cwd: dir, env: { ...process.env, GIT_CONFIG_NOSYSTEM: "1", GIT_CONFIG_GLOBAL: "/dev/null" },
  });
  try {
    await git("init", "-b", "main", "--object-format=sha1");
    const scopes = await (await server.get("/v1/config/scopes")).json();
    const scopeId = scopes.items.find((s: { kind: string }) => s.kind === "user").id;
    let parent = "";
    let expectedParent = "";
    for (const body of ["first version\n", "second version\n"]) {
      const file = "shared/notes.md";
      writeFileSync(path.join(dir, file), body);
      const sha256 = createHash("sha256").update(body).digest("hex");
      writeFileSync(path.join(dir, ".aeos/manifest.json"), JSON.stringify({
        schemaVersion: 1, policyVersion: "1", entries: [{ path: file, sha256, type: "file", mode: "0644" }],
      }));
      await git("add", ".");
      await git("-c", "user.name=E2E", "-c", "user.email=e2e@example.invalid", "commit", "-m", "publish");
      await git("bundle", "create", bundle, "main", ...(parent ? ["^" + parent] : []));
      const receipt = await server.post(`/v1/config/scopes/${scopeId}/bundles`, {
        data: readFileSync(bundle), headers: { "Content-Type": "application/octet-stream" },
      });
      expect(receipt.status()).toBe(201);
      const { gitCommit, manifestHash } = await receipt.json();
      const publication = await server.post("/v1/config/revisions", {
        headers: { "Idempotency-Key": "e2e-publish-" + gitCommit },
        data: { scopeId, gitCommit, manifestHash, expectedParent },
      });
      expect(publication.status()).toBe(202);
      expectedParent = (await publication.json()).revision.id;
      parent = gitCommit;
    }
    await expect(page.getByText("shared/notes.md")).toBeVisible();
    await expect(page.getByText("수정", { exact: true })).toBeVisible();
    const restore = page.getByRole("button", { name: "기준 버전으로 복원" });
    const confirm = page.getByRole("button", { name: "복원 확인" });
    await restore.click();
    await page.getByRole("button", { name: "취소", exact: true }).click();
    await restore.click();
    await expect(confirm).toBeVisible();
    await page.evaluate(() => {
      const channel = new BroadcastChannel("aeos-session");
      channel.postMessage("changed");
      channel.close();
    });
    await expect(confirm).toHaveCount(0);
    await restore.click();
    await confirm.click();
    await expect(page.getByRole("status").filter({ hasText: "#3" })).toBeVisible();
    await expect(page.getByText("복원 원본 #1")).toBeVisible();
    await page.getByRole("button", { name: "공용", exact: true }).click();
    await expect(page.getByText(/아직 게시한 설정/)).toBeVisible();
    await expect(page.getByText("shared/notes.md")).toHaveCount(0);
  } finally {
    await server.dispose();
  }
});

test("a restore is offered against the head to who may publish, and a confirmation does not outlive what it was opened for", async () => {
  const server = await api();
  // Every rollback this page sends.
  const sent: string[] = [];
  const note = (r: Request) => {
    if (r.method() === "POST" && new URL(r.url()).pathname.endsWith("/rollback")) sent.push(r.url());
  };
  page.on("request", note);
  const scopesPath = "**/v1/config/scopes";
  const unverifiedPath = "**/v1/config/revisions/*/files*";
  let releaseStream = () => {};
  const streamHeld = new Promise<void>((resolve) => {
    releaseStream = resolve;
  });
  try {
    const session = await (await server.get("/v1/session")).json();
    const scopes = await (await server.get("/v1/config/scopes")).json();
    const scope = scopes.items.find((s: { kind: string }) => s.kind === "user");
    const history = await (await server.get(`/v1/config/revisions?scopeId=${scope.id}`)).json();
    const id = new Map<number, string>(history.items.map((r: { seq: number; id: string }) => [r.seq, r.id]));
    expect(scope.head.seq).toBe(3);
    // A fourth revision, with what the second held: the head now differs
    // from the first and from the third. It is asked for as the console
    // asks, naming the person of the session.
    const made = await server.post(`/v1/config/scopes/${scope.id}/rollback`, {
      headers: { "Idempotency-Key": "e2e-rollback-0000000004", "X-Expected-User-Id": session.user.id },
      data: { expectedParent: scope.head.id, targetRevisionId: id.get(2) },
    });
    expect(made.status()).toBe(202);
    const head = (await made.json()).revision;
    expect([head.seq, head.restoresSeq]).toEqual([4, 2]);

    await page.goto("/settings/sync");
    // The two lists to choose from (the text of a label that holds a
    // list goes on with the list's choices).
    const base = page.getByLabel("기준 버전");
    const compare = page.getByLabel("비교 버전");
    const restore = page.getByRole("button", { name: "기준 버전으로 복원" });
    const confirm = page.getByRole("button", { name: "복원 확인" });
    const cancel = page.getByRole("button", { name: "취소", exact: true });
    // The hash of a changed file in one of the two revisions compared.
    const hash = (seq: number) => page.getByRole("listitem").locator("p").filter({ hasText: `#${seq} ·` });
    await expect(base).toHaveValue(id.get(3)!);
    await expect(compare).toHaveValue(head.id);
    await expect(restore).toBeVisible();

    // The keyboard goes where the person is taken: to the question when
    // it opens (not to the button that confirms), on to its two buttons,
    // and back to the button that opened it when it is put away.
    await restore.focus();
    await page.keyboard.press("Enter");
    await expect(page.getByRole("group", { name: /#4에서 #3의 파일로/ })).toBeFocused();
    await page.keyboard.press("Tab");
    await expect(confirm).toBeFocused();
    await page.keyboard.press("Tab");
    await expect(cancel).toBeFocused();
    await page.keyboard.press("Enter");
    await expect(confirm).toHaveCount(0);
    await expect(restore).toBeFocused();

    // Another pair is another question. The files of both pairs have
    // been read by now: nothing but the pair itself changes on the page.
    await base.selectOption(id.get(1)!);
    await expect(hash(1)).toBeVisible();
    await base.selectOption(id.get(3)!);
    await expect(hash(3)).toBeVisible();
    await restore.click();
    await expect(page.getByRole("group", { name: /#4에서 #3의 파일로/ })).toBeVisible();
    await base.selectOption(id.get(1)!);
    await expect(hash(1)).toBeVisible();
    await expect(restore).toBeVisible();
    await expect(confirm).toHaveCount(0);
    await expect(page.getByRole("group", { name: /#4에서/ })).toHaveCount(0);

    // Only what is compared with the head can be restored: the first and
    // the second differ, and neither is the head.
    await compare.selectOption(id.get(2)!);
    await expect(hash(2)).toBeVisible();
    await expect(page.getByText("복원하려면 비교 버전에서 최신 버전을 선택하세요.")).toBeVisible();
    await expect(restore).toHaveCount(0);
    await compare.selectOption(head.id);
    await expect(restore).toBeVisible();

    // The stream of events begins again while the question is open: the
    // session is being asked about, and it is not known that it is still
    // the one the question was opened in. What is confirmed then is not
    // sent, and the person is told and is back at the button.
    await restore.click();
    await expect(confirm).toBeVisible();
    await link.down();
    await expect(stream()).toHaveAttribute("data-state", "reconnecting");
    await link.up();
    await expect(stream()).toHaveAttribute("data-state", "live");
    await expect(confirm).toBeVisible();
    await confirm.click();
    await expect(alert().filter({ hasText: "요청이 만료됐습니다" })).toBeVisible();
    await expect(restore).toBeFocused();
    await page.waitForTimeout(500);
    expect(sent).toEqual([]);

    // One that is confirmed in the session it was opened in is sent, once,
    // and the keyboard is at the heading the outcome is said under.
    await restore.click();
    await confirm.click();
    await expect(page.getByRole("status").filter({ hasText: "#5" })).toBeVisible();
    await expect(page.getByRole("heading", { name: "파일 변경 내역" })).toBeFocused();
    await expect(page.getByText("복원 원본 #1")).toHaveCount(2);
    expect(sent).toHaveLength(1);

    // Who may not publish to the scope is not offered a restore. (The
    // first person of a tenant may publish to both scopes: what the
    // server says of the scope is changed on its way here. The server
    // refuses such a rollback itself, whatever the page shows.)
    await page.route(scopesPath, async (route) => {
      const response = await route.fetch();
      const list = await response.json();
      for (const s of list.items) s.canPublish = false;
      await route.fulfill({ response, json: list });
    });
    await page.goto("/settings/sync");
    await expect(page.getByText("공용 설정은 소유자와 관리자만 복원할 수 있습니다.")).toBeVisible();
    await expect(page.getByText("shared/notes.md")).toBeVisible();
    await expect(restore).toHaveCount(0);
    await page.unroute(scopesPath);

    // A revision the server cannot verify is said to be that, with the
    // id to give the operator, and is not asked for a second time (a
    // reading that failed by chance is, a second later). The stream is
    // held back while that is counted: when it begins the page reads
    // everything again, and that is not a second try.
    await page.route("**/v1/events", async (route) => {
      await streamHeld;
      await route.continue();
    });
    const asked: string[] = [];
    await page.route(unverifiedPath, async (route) => {
      asked.push(new URL(route.request().url()).pathname);
      await route.fulfill({
        status: 503, contentType: "application/json",
        body: JSON.stringify({ code: "revision_unverified", message: "x", traceId: "e2e-unverified", retryable: false }),
      });
    });
    await page.goto("/settings/sync");
    const refusal = alert().filter({ hasText: "확인하지 못해 보여 주지 않습니다" });
    await expect(refusal).toBeVisible();
    await expect(refusal).toContainText("e2e-unverified");
    await expect(restore).toHaveCount(0);
    await page.waitForTimeout(2_500);
    expect([asked.length, new Set(asked).size]).toEqual([2, 2]);
    // The stream begins: what was read before it may be older than it,
    // so the two are asked again (ADR-023, limit 1). How often is not
    // counted from here on: whatever the stream says next may have them
    // asked once more, and that is not a second try either.
    releaseStream();
    await expect(stream()).toHaveAttribute("data-state", "live");
    await expect.poll(() => asked.length).toBeGreaterThanOrEqual(4);
    expect(new Set(asked).size).toBe(2);
  } finally {
    page.off("request", note);
    releaseStream();
    await page.unroute("**/v1/events");
    await page.unroute(scopesPath);
    await page.unroute(unverifiedPath);
    await server.dispose();
  }
});

test("a reported conflict stays with the Worker and scope that reported it", async () => {
  const server = await api();
  try {
    const scopes = await (await server.get("/v1/config/scopes")).json();
    const scopeId = scopes.items.find((s: { kind: string }) => s.kind === "user").id;
    // Use the enrolled Worker's real row, with a synthetic report. The server never receives file contents.
    await page.route("**/v1/workers*", async (route) => {
      const response = await route.fetch();
      const list = await response.json();
      list.items[0].config = [{
        scopeId, kind: "user", status: "applied", reportedAt: new Date().toISOString(),
        driftCount: 0, pendingCount: 0, conflictCount: 1, unsyncedCount: 1,
        conflicts: [{ path: "shared/clash.md", baseSha256: "a".repeat(64), mineSha256: "", theirsSha256: "b".repeat(64) }],
      }];
      await route.fulfill({ response, json: list });
    });
    await page.goto("/settings/sync");
    const report = page.getByRole("article").filter({ hasText: workerName });
    await expect(report.getByText("shared/clash.md")).toBeVisible();
    await expect(report.getByText("파일 없음")).toBeVisible();
    await expect(report.getByText("b".repeat(64))).toBeVisible();
    await page.getByRole("button", { name: "공용", exact: true }).click();
    await expect(report).toHaveCount(0);
  } finally {
    await page.unroute("**/v1/workers*");
    await server.dispose();
  }
});

test("a Worker is revoked from the console, after the person confirms", async () => {
  await page.goto("/workers");
  await expect(row()).toHaveAttribute("data-presence", "connected");
  await row().getByRole("button", { name: `폐기: ${workerName}` }).click();
  const dialog = page.getByRole("dialog");
  await expect(dialog).toContainText("되돌릴 수 없습니다");
  await dialog.getByRole("button", { name: "취소" }).click();
  await expect(dialog).toBeHidden();
  await expect(row()).toHaveAttribute("data-presence", "connected");

  // A revocation that fails says so where the person is: in the dialog
  // while it is open for that revocation, on the page otherwise.
  const keys: string[] = [];
  let fail!: () => void;
  const failing = new Promise<void>((resolve) => (fail = resolve));
  await page.route("**/v1/workers/*/revoke", async (route) => {
    keys.push(route.request().headers()["idempotency-key"] ?? "");
    // The first is answered at once, the second when the test says.
    if (keys.length > 1) await failing;
    await route.fulfill({ status: 503, contentType: "application/json", body: "{}" });
  });
  const note = page.getByTestId("revoke-failed");
  await row().getByRole("button", { name: `폐기: ${workerName}` }).click();
  await dialog.getByRole("button", { name: "폐기합니다" }).click();
  await expect(dialog.getByRole("alert")).toBeVisible();
  await expect(note).toHaveCount(0);
  // The person has seen it and puts the dialog away: it is not said
  // again on the page.
  await dialog.getByRole("button", { name: "취소" }).click();
  await expect(dialog).toBeHidden();
  await expect(note).toHaveCount(0);
  // The dialog is gone before the answer comes (Esc): the failure is
  // said on the page, with the Worker's name.
  await row().getByRole("button", { name: `폐기: ${workerName}` }).click();
  await expect(dialog.getByRole("alert")).toHaveCount(0);
  await dialog.getByRole("button", { name: "폐기합니다" }).click();
  await expect.poll(() => keys.length).toBe(2);
  // Another intent, another key.
  expect(keys[1]).not.toBe(keys[0]);
  await page.keyboard.press("Escape");
  await expect(dialog).toBeHidden();
  await expect(note).toHaveCount(0);
  fail();
  await expect(note).toContainText(workerName);
  await expect(note.getByRole("alert")).toBeVisible();
  // It is not the failure of the revocation the dialog is opened for
  // next, and stays where it is until the person closes it.
  await row().getByRole("button", { name: `폐기: ${workerName}` }).click();
  await expect(dialog.getByRole("alert")).toHaveCount(0);
  await expect(note).toHaveCount(1);
  await dialog.getByRole("button", { name: "취소" }).click();
  await expect(dialog).toBeHidden();
  await page.unroute("**/v1/workers/*/revoke");
  await expect(row()).toHaveAttribute("data-presence", "connected");

  // The revocation that goes through is another intent: sending it does
  // not put the note of the one that failed away. The person does.
  await row().getByRole("button", { name: `폐기: ${workerName}` }).click();
  await dialog.getByRole("button", { name: "폐기합니다" }).click();
  await expect(dialog).toBeHidden();
  await expect(row()).toHaveAttribute("data-presence", "revoked");
  await expect(note).toHaveCount(1);
  await note.getByRole("button", { name: "닫기" }).click();
  await expect(note).toHaveCount(0);
  await expect(row().getByRole("button")).toHaveCount(0);
  await stopWorker();
});

test("when the session ends elsewhere the open console goes to sign in", async () => {
  await page.goto("/overview");
  await expect(stream()).toHaveAttribute("data-state", "live");
  // The same session is ended from somewhere else. The page is not
  // touched: the server ends its stream, and the console finds out. The
  // list cannot be read meanwhile, so that it is the stream that tells
  // and not a reading that was refused.
  await page.route("**/v1/workers*", (route) => route.abort());
  const elsewhere = await api();
  expect((await elsewhere.post("/v1/auth/logout")).status()).toBe(204);
  await elsewhere.dispose();
  await expect(page).toHaveURL(/\/login$/, { timeout: 40_000 });
  await page.unroute("**/v1/workers*");
});

test("the browser refused nothing of the console and nothing in it failed", async () => {
  expect(complaints).toEqual([]);
});
