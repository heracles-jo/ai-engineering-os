import { describe, expect, it } from "vitest";

import {
  EventStream,
  firstRetryMs,
  maxRetryMs,
  probeLimitMs,
  silenceLimitMs,
  sourceClosed,
  type Source,
  type SourceMessage,
  type StreamMessage,
} from "./events";

// A stand-in for the browser's EventSource: the test says what arrives.
class FakeSource implements Source {
  readyState = 0;
  onopen: (() => void) | null = null;
  onerror: (() => void) | null = null;
  onmessage: ((e: SourceMessage) => void) | null = null;
  closed = false;
  private named = new Map<string, (e: SourceMessage) => void>();
  constructor(readonly url: string) {}
  addEventListener(name: string, listener: (e: SourceMessage) => void) {
    this.named.set(name, listener);
  }
  close() {
    this.closed = true;
    this.readyState = sourceClosed;
  }
  // What the server sends. It arrives on an open connection.
  send(name: string, data: unknown, id = "") {
    if (!this.closed) this.readyState = 1;
    const e = { data: typeof data === "string" ? data : JSON.stringify(data), lastEventId: id };
    if (name === "message") this.onmessage?.(e);
    else this.named.get(name)?.(e);
  }
  // The connection is lost and the browser connects again by itself.
  lose() {
    this.readyState = 0;
    this.onerror?.();
  }
  // The server refuses: the browser gives up.
  refuse() {
    this.readyState = sourceClosed;
    this.onerror?.();
  }
}

function harness(options: { signedIn?: () => Promise<boolean>; present?: () => boolean } = {}) {
  const sources: FakeSource[] = [];
  const got: StreamMessage[] = [];
  const timers = new Map<number, { fn: () => void; ms: number }>();
  let next = 0;
  let asked = 0;
  const stream = new EventStream("/v1/events", (m) => got.push(m), {
    source: (url) => {
      const s = new FakeSource(url);
      sources.push(s);
      return s;
    },
    signedIn: () => {
      asked++;
      return (options.signedIn ?? (() => Promise.resolve(true)))();
    },
    present: options.present ?? (() => true),
    setTimeout: (fn, ms) => {
      timers.set(++next, { fn, ms });
      return next;
    },
    clearTimeout: (handle) => {
      timers.delete(handle as number);
    },
  });
  return {
    stream,
    sources,
    got,
    asked: () => asked,
    last: () => sources[sources.length - 1],
    states: () => got.filter((m) => m.kind === "state").map((m) => (m.kind === "state" ? m.state : "")),
    events: () => got.filter((m) => m.kind === "event").map((m) => (m.kind === "event" ? m.event.eventId : "")),
    // The timers that are waiting, each by a number of its own.
    timers: () => [...timers.keys()],
    // The timers that are waiting, by how long they wait.
    waiting: () => [...timers.values()].map((t) => t.ms),
    // fire runs the timer that waits ms, as if the time had passed.
    fire: (ms: number) => {
      for (const [id, t] of timers) {
        if (t.ms === ms) {
          timers.delete(id);
          t.fn();
          return true;
        }
      }
      return false;
    },
  };
}

const settle = () => new Promise<void>((resolve) => setTimeout(resolve, 0));

function event(id: string, type = "worker.connected") {
  return {
    eventId: id,
    tenantId: "t",
    type,
    schemaVersion: 1,
    aggregateId: "worker:w",
    sequence: 1,
    occurredAt: "2026-12-20T00:00:00Z",
    traceId: "",
    data: { workerId: "w" },
  };
}

describe("the event stream", () => {
  it("is live once the server says ready, and delivers events in order", () => {
    const h = harness();
    h.stream.open();
    expect(h.states()).toEqual(["connecting"]);
    h.last().send("ready", { resumed: false }, "t:e:0");
    h.last().send("message", event("a"), "t:e:1");
    h.last().send("message", event("b"), "t:e:2");
    expect(h.states()).toEqual(["connecting", "live"]);
    expect(h.got.filter((m) => m.kind === "ready")).toEqual([{ kind: "ready", resumed: false }]);
    expect(h.events()).toEqual(["a", "b"]);
    expect(h.got.find((m) => m.kind === "event")).toMatchObject({ id: "t:e:1", event: { type: "worker.connected", data: { workerId: "w" } } });
  });

  it("leaves reconnecting to the browser when the connection is lost, and keeps the same source", () => {
    const h = harness();
    h.stream.open();
    h.last().send("ready", { resumed: false });
    h.last().lose();
    expect(h.states()).toEqual(["connecting", "live", "reconnecting"]);
    expect(h.sources).toHaveLength(1);
    expect(h.last().closed).toBe(false);
    expect(h.asked()).toBe(0);
    // The browser is back with its Last-Event-ID: the server resumes.
    h.last().send("ready", { resumed: true });
    h.last().send("message", event("missed"), "t:e:5");
    expect(h.states()).toEqual(["connecting", "live", "reconnecting", "live"]);
    expect(h.got.filter((m) => m.kind === "ready")).toEqual([
      { kind: "ready", resumed: false },
      { kind: "ready", resumed: true },
    ]);
    expect(h.events()).toEqual(["missed"]);
  });

  it("does not deliver an event twice", () => {
    const h = harness();
    h.stream.open();
    h.last().send("ready", { resumed: false });
    h.last().send("message", event("a"));
    h.last().send("message", event("a"));
    h.last().send("message", event("b"));
    expect(h.events()).toEqual(["a", "b"]);
  });

  it("drops what is not an event, and goes on", () => {
    const h = harness();
    h.stream.open();
    h.last().send("ready", "not json");
    h.last().send("message", "not json");
    h.last().send("message", "[1]");
    h.last().send("message", { type: "worker.connected" });
    h.last().send("message", event("ok"));
    h.last().send("unknown-name", {});
    expect(h.got.filter((m) => m.kind === "ready")).toEqual([{ kind: "ready", resumed: false }]);
    expect(h.events()).toEqual(["ok"]);
  });

  it("passes a resync on with its reason", () => {
    const h = harness();
    h.stream.open();
    h.last().send("resync", { reason: "gap" });
    h.last().send("resync", {});
    expect(h.states()).toEqual(["connecting", "live"]);
    expect(h.got.filter((m) => m.kind === "resync")).toEqual([
      { kind: "resync", reason: "gap" },
      { kind: "resync", reason: "unknown" },
    ]);
  });

  it("opens a new source after a refusal when the session is still there, waiting longer each time", async () => {
    const h = harness();
    h.stream.open();
    h.last().send("ready", { resumed: false });
    const waits: number[] = [];
    for (let i = 0; i < 7; i++) {
      h.last().refuse();
      await settle();
      const wait = h.waiting().find((ms) => ms !== silenceLimitMs)!;
      waits.push(wait);
      expect(h.sources).toHaveLength(i + 1);
      expect(h.fire(wait)).toBe(true);
      expect(h.sources).toHaveLength(i + 2);
    }
    // The first wait is what the server asks of a refused stream (Retry-After: 5).
    expect(firstRetryMs).toBe(5000);
    expect(waits).toEqual([5000, 10000, 20000, maxRetryMs, maxRetryMs, maxRetryMs, maxRetryMs]);
    expect(h.asked()).toBe(7);
    expect(h.states()).toEqual(["connecting", "live", "reconnecting"]);
    // Once it is live again the waits start over.
    h.last().send("ready", { resumed: false });
    h.last().refuse();
    await settle();
    expect(h.waiting().filter((ms) => ms !== silenceLimitMs)).toEqual([firstRetryMs]);
  });

  it("goes on when the question about the session gets no answer", async () => {
    const h = harness({ signedIn: () => new Promise<boolean>(() => {}) });
    h.stream.open();
    h.last().send("ready", { resumed: false });
    h.last().refuse();
    await settle();
    expect(h.waiting()).toEqual([probeLimitMs]);
    expect(h.fire(probeLimitMs)).toBe(true);
    expect(h.waiting()).toEqual([firstRetryMs]);
    expect(h.fire(firstRetryMs)).toBe(true);
    expect(h.sources).toHaveLength(2);
    expect(h.states()).toEqual(["connecting", "live", "reconnecting"]);
  });

  it("goes on when the question about the session fails", async () => {
    const h = harness({ signedIn: () => Promise.reject(new Error("no answer")) });
    h.stream.open();
    h.last().refuse();
    await settle();
    expect(h.waiting()).toEqual([firstRetryMs]);
  });

  it("stays closed when the refusal was the end of the session", async () => {
    const h = harness({ signedIn: () => Promise.resolve(false) });
    h.stream.open();
    h.last().send("ready", { resumed: false });
    h.last().refuse();
    await settle();
    expect(h.states()).toEqual(["connecting", "live", "reconnecting", "signed-out"]);
    expect(h.waiting()).toEqual([]);
    expect(h.sources).toHaveLength(1);
    expect(h.last().closed).toBe(true);
  });

  it("does not ask about the session for a tab nobody is at, until somebody is", async () => {
    let present = false;
    const h = harness({ present: () => present });
    h.stream.open();
    h.last().refuse();
    await settle();
    expect(h.asked()).toBe(0);
    expect(h.waiting()).toEqual([]);
    expect(h.sources).toHaveLength(1);
    // Waking it while it is not waiting for anybody does nothing.
    present = true;
    h.stream.wake();
    await settle();
    expect(h.asked()).toBe(1);
    expect(h.fire(firstRetryMs)).toBe(true);
    expect(h.sources).toHaveLength(2);
    h.stream.wake();
    await settle();
    expect(h.asked()).toBe(1);
  });

  it("opens the stream again when it has been silent too long", () => {
    const h = harness();
    h.stream.open();
    h.last().send("ready", { resumed: false });
    // Whatever the server says starts the wait over: a keepalive too.
    for (const said of ["keepalive", "message", "ready", "resync"]) {
      const before = h.timers();
      h.last().send(said, said === "message" ? event(`e-${said}`) : {});
      expect(h.timers(), said).not.toEqual(before);
      expect(h.waiting()).toEqual([silenceLimitMs]);
    }
    expect(h.fire(silenceLimitMs)).toBe(true);
    expect(h.sources).toHaveLength(2);
    expect(h.sources[0].closed).toBe(true);
    expect(h.states()).toEqual(["connecting", "live", "reconnecting"]);
    expect(h.asked()).toBe(0);
  });

  it("leaves a source whose attempts to connect again keep failing, however long that goes on", () => {
    const h = harness();
    h.stream.open();
    h.last().send("ready", { resumed: false });
    h.last().send("message", event("a"), "t:e:1");
    // The browser tries again and again and says so each time. Each time
    // the wait starts over: the source, the only one that knows where the
    // stream was, is not replaced.
    for (let i = 0; i < 100; i++) {
      const before = h.timers();
      h.last().lose();
      expect(h.timers()).not.toEqual(before);
      expect(h.waiting()).toEqual([silenceLimitMs]);
    }
    expect(h.sources).toHaveLength(1);
    expect(h.last().closed).toBe(false);
    // The connection is back, on the same source: the server replays.
    h.last().send("ready", { resumed: true });
    h.last().send("message", event("b"), "t:e:2");
    expect(h.events()).toEqual(["a", "b"]);
    expect(h.states()).toEqual(["connecting", "live", "reconnecting", "live"]);
    expect(h.asked()).toBe(0);
  });

  it("replaces a source whose attempt to connect neither succeeds nor fails", () => {
    // The first connection: the request is taken and never answered.
    const first = harness();
    first.stream.open();
    expect(first.waiting()).toEqual([silenceLimitMs]);
    expect(first.fire(silenceLimitMs)).toBe(true);
    expect(first.sources).toHaveLength(2);
    expect(first.sources[0].closed).toBe(true);
    expect(first.states()).toEqual(["connecting"]);
    // A later one: after the last failure nothing more is heard.
    const later = harness();
    later.stream.open();
    later.last().send("ready", { resumed: false });
    later.last().lose();
    expect(later.fire(silenceLimitMs)).toBe(true);
    expect(later.sources).toHaveLength(2);
    expect(later.sources[0].closed).toBe(true);
    expect(later.states()).toEqual(["connecting", "live", "reconnecting"]);
    expect(later.asked()).toBe(0);
  });

  it("hears nothing from a source it has left", async () => {
    const h = harness();
    h.stream.open();
    const first = h.last();
    first.send("ready", { resumed: false });
    h.stream.open();
    first.send("message", event("late"));
    first.send("ready", { resumed: true });
    expect(first.closed).toBe(true);
    expect(h.events()).toEqual([]);
    h.stream.close();
    expect(h.last().closed).toBe(true);
    expect(h.waiting()).toEqual([]);
    expect(h.states()).toEqual(["connecting", "live", "closed", "connecting", "closed"]);
  });

  it("does not come back after it was closed while the session was being asked about", async () => {
    let answer: (v: boolean) => void = () => {};
    const h = harness({ signedIn: () => new Promise<boolean>((resolve) => (answer = resolve)) });
    h.stream.open();
    h.last().refuse();
    h.stream.close();
    answer(true);
    await settle();
    expect(h.waiting()).toEqual([]);
    expect(h.sources).toHaveLength(1);
    expect(h.states()).toEqual(["connecting", "closed"]);
  });
});
