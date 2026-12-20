import { describe, expect, it } from "vitest";

import type { Envelope, StreamMessage } from "./events";
import { receiver, refresher, refreshEveryMs, type ActivityItem } from "./live";
import { Presence, presentForMs } from "./presence";

function harness() {
  const world = { now: 0, visible: true };
  const presence = new Presence({ now: () => world.now, visible: () => world.visible });
  const reads: string[] = [];
  const shown: ActivityItem[] = [];
  const states: string[] = [];
  let signedOut = 0;
  let returned = 0;
  presence.onReturn(() => returned++);
  const deps = {
    present: () => presence.present(),
    read: (scope: "workers" | "all", now: boolean) => reads.push(`${scope}:${now ? "now" : "later"}`),
    deferred: () => presence.defer(),
    show: (item: ActivityItem) => shown.push(item),
    state: (s: string) => states.push(s),
    signedOut: () => signedOut++,
  };
  const receive = receiver(deps);
  const tick = refresher(deps);
  return { world, presence, reads, shown, states, receive, tick, signedOut: () => signedOut, returned: () => returned };
}

const event = (id: string, type: string): StreamMessage => ({
  kind: "event",
  id: `t:e:${id}`,
  event: { eventId: id, type, tenantId: "t", aggregateId: "", sequence: 1, occurredAt: "", traceId: "", data: {} } as Envelope,
});

describe("what the console does with the stream", () => {
  it("reads everything again at ready and at resync, and the Workers at an event about one", () => {
    const h = harness();
    h.receive({ kind: "ready", resumed: false });
    h.receive(event("a", "worker.connected"));
    h.receive(event("b", "config.applied"));
    h.receive({ kind: "resync", reason: "gap" });
    expect(h.reads).toEqual(["all:now", "workers:now", "workers:now", "all:now"]);
  });

  it("shows an event it does not know and reads nothing for it", () => {
    const h = harness();
    h.receive({ kind: "ready", resumed: false });
    h.receive(event("a", "task.created"));
    expect(h.reads).toEqual(["all:now"]);
    expect(h.shown.map((i) => i.key)).toEqual(["a"]);
  });

  it("reads nothing while nobody is there, and has it read when somebody is back", () => {
    const h = harness();
    h.receive({ kind: "ready", resumed: false });
    h.world.now += presentForMs;
    h.receive(event("a", "worker.connected"));
    h.receive({ kind: "ready", resumed: true });
    h.receive({ kind: "resync", reason: "gap" });
    expect(h.reads).toEqual(["all:now", "workers:later", "all:later", "all:later"]);
    // It is still shown: the stream is not a use of the session.
    expect(h.shown.filter((i) => i.kind === "event")).toHaveLength(1);
    expect(h.returned()).toBe(0);
    h.presence.input();
    expect(h.returned()).toBe(1);
    h.receive(event("b", "worker.disconnected"));
    expect(h.reads[h.reads.length - 1]).toBe("workers:now");
  });

  it("reads nothing for a hidden page, however lately it was used", () => {
    const h = harness();
    h.world.visible = false;
    h.receive({ kind: "ready", resumed: false });
    h.receive(event("a", "worker.connected"));
    expect(h.reads).toEqual(["all:later", "workers:later"]);
  });

  it("reads the Workers again on the tick only while somebody is there", () => {
    const h = harness();
    // Often enough that a person who is there sees a Worker go, and that
    // the last reading is within the time a person counts as there.
    expect(refreshEveryMs).toBeGreaterThanOrEqual(10_000);
    expect(refreshEveryMs).toBeLessThanOrEqual(60_000);
    h.tick();
    expect(h.reads).toEqual(["workers:now"]);
    h.world.now += presentForMs;
    h.tick();
    h.tick();
    expect(h.reads).toEqual(["workers:now", "workers:later", "workers:later"]);
    expect(h.returned()).toBe(0);
    // What the tick could not read is read when somebody is back, once.
    h.presence.input();
    expect(h.returned()).toBe(1);
    h.tick();
    expect(h.reads[h.reads.length - 1]).toBe("workers:now");
  });

  it("says that events may be missing only when a stream that had started starts anew", () => {
    const h = harness();
    h.receive({ kind: "ready", resumed: false });
    expect(h.shown).toEqual([]);
    h.receive({ kind: "ready", resumed: true });
    expect(h.shown).toEqual([]);
    h.receive({ kind: "ready", resumed: false });
    h.receive({ kind: "resync", reason: "gap" });
    h.receive({ kind: "ready", resumed: false });
    expect(h.shown.map((i) => i.kind)).toEqual(["gap", "resync", "gap"]);
    expect(new Set(h.shown.map((i) => i.key)).size).toBe(3);
  });

  it("does not call a first resync a loss: nothing had been shown", () => {
    const h = harness();
    h.receive({ kind: "resync", reason: "scope" });
    expect(h.shown).toEqual([]);
    expect(h.reads).toEqual(["all:now"]);
    h.receive({ kind: "resync", reason: "gap" });
    expect(h.shown.map((i) => i.kind)).toEqual(["resync"]);
  });

  it("passes the state on, and the end of the session once", () => {
    const h = harness();
    h.receive({ kind: "state", state: "connecting" });
    h.receive({ kind: "state", state: "live" });
    expect(h.signedOut()).toBe(0);
    h.receive({ kind: "state", state: "signed-out" });
    expect(h.states).toEqual(["connecting", "live", "signed-out"]);
    expect(h.signedOut()).toBe(1);
  });
});
