import { describe, expect, it } from "vitest";

import type { Envelope, StreamMessage } from "./events";
import { receiver, refresher, refreshEveryMs, refreshing, type ActivityItem, type Scope } from "./live";
import { Presence, presentForMs } from "./presence";

function harness() {
  const world = { now: 0, visible: true };
  const presence = new Presence({ now: () => world.now, visible: () => world.visible });
  const reads: string[] = [];
  const shown: ActivityItem[] = [];
  const states: string[] = [];
  let returned = 0;
  presence.onReturn(() => returned++);
  const deps = {
    present: () => presence.present(),
    read: (scope: Scope, now: boolean) => reads.push(`${scope}:${now ? "now" : "later"}`),
    deferred: () => presence.defer(),
    show: (item: ActivityItem) => shown.push(item),
    state: (s: string) => states.push(s),
  };
  const receive = receiver(deps, "t");
  const tick = refresher(deps);
  return { world, presence, reads, shown, states, receive, tick, returned: () => returned };
}

const event = (id: string, type: string): StreamMessage => ({
  kind: "event",
  id: `t:e:${id}`,
  event: { eventId: id, type, tenantId: "t", aggregateId: "", sequence: 1, occurredAt: "", traceId: "", data: {} } as Envelope,
});

describe("a reading that is asked for while one is under way", () => {
  function queue(fails = false) {
    const world = { present: true, held: false };
    const ends: Array<() => void> = [];
    const fetched: string[] = [];
    const later: string[] = [];
    const olds: string[] = [];
    const q = refreshing({
      present: () => world.present,
      held: () => world.held,
      old: (scope) => olds.push(scope),
      fetch: (scope) => {
        fetched.push(scope);
        return new Promise<void>((resolve, reject) => ends.push(fails ? () => reject(new Error("failed")) : resolve));
      },
      later: (scope) => later.push(scope),
    });
    return { q, world, ends, fetched, later, olds };
  }
  const turn = () => new Promise<void>((resolve) => setTimeout(resolve, 0));

  it("is done once more after it, and no reading is cut short", async () => {
    const { q, ends, fetched } = queue();
    q.ask("workers");
    expect(fetched).toEqual(["workers"]);
    // Three more are asked for while the first is under way: one follows.
    q.ask("workers");
    q.ask("workers");
    q.ask("workers");
    expect(fetched).toHaveLength(1);
    ends[0]();
    await turn();
    expect(fetched).toEqual(["workers", "workers"]);
    ends[1]();
    await turn();
    expect(fetched).toHaveLength(2);
    // Idle again: the next one starts at once.
    q.ask("all");
    expect(fetched).toEqual(["workers", "workers", "all"]);
  });

  it("reads everything after it if any of them asked for everything, and no more than was asked", async () => {
    const { q, ends, fetched } = queue();
    q.ask("workers");
    q.ask("workers");
    q.ask("all");
    q.ask("workers");
    ends[0]();
    await turn();
    expect(fetched).toEqual(["workers", "all"]);
    q.ask("workers");
    ends[1]();
    await turn();
    expect(fetched).toEqual(["workers", "all", "workers"]);
  });

  it("goes on after a reading that failed", async () => {
    const { q, ends, fetched } = queue(true);
    q.ask("workers");
    q.ask("workers");
    ends[0]();
    await turn();
    expect(fetched).toHaveLength(2);
    ends[1]();
    await turn();
    q.ask("workers");
    expect(fetched).toHaveLength(3);
  });

  it("does not read for somebody who has left meanwhile: that waits like any other reading", async () => {
    const { q, world, ends, fetched, later } = queue();
    q.ask("workers");
    q.ask("all");
    world.present = false;
    ends[0]();
    await turn();
    expect(fetched).toEqual(["workers"]);
    expect(later).toEqual(["all"]);
    // Nothing of it is left over for the next one.
    world.present = true;
    q.ask("workers");
    expect(fetched).toEqual(["workers", "workers"]);
    ends[1]();
    await turn();
    expect(fetched).toHaveLength(2);
    expect(later).toHaveLength(1);
  });

  it("reads nothing while readings are held back, neither at once nor after the one under way", async () => {
    const { q, world, ends, fetched, later, olds } = queue();
    world.held = true;
    q.ask("workers");
    expect(fetched).toEqual([]);
    expect(olds).toEqual(["workers"]);
    world.held = false;
    q.ask("workers");
    q.ask("all");
    expect(fetched).toEqual(["workers"]);
    // Held back while the first is under way: the one that would follow
    // is not made, whoever is there. It is not put off either: who holds
    // the readings back reads when it no longer does.
    world.held = true;
    ends[0]();
    await turn();
    expect(fetched).toEqual(["workers"]);
    expect(olds).toEqual(["workers", "all"]);
    expect(later).toEqual([]);
    // Nothing of it is left over for the next one.
    world.held = false;
    q.ask("workers");
    expect(fetched).toEqual(["workers", "workers"]);
    ends[1]();
    await turn();
    expect(fetched).toHaveLength(2);
  });

  it("reads nothing more once it is stopped", async () => {
    const { q, ends, fetched, later } = queue();
    q.ask("workers");
    q.ask("all");
    q.stop();
    ends[0]();
    await turn();
    q.ask("workers");
    expect(fetched).toEqual(["workers"]);
    expect(later).toEqual([]);
  });
});

describe("what the console does with the stream", () => {
  it("reads everything again at ready and at resync, and the Workers at an event about one", () => {
    const h = harness();
    h.receive({ kind: "ready", resumed: false });
    h.receive(event("a", "worker.connected"));
    h.receive(event("b", "config.applied"));
    h.receive(event("c", "config.published"));
    h.receive({ kind: "resync", reason: "gap" });
    expect(h.reads).toEqual(["all:now", "session-pending:now", "workers:now", "workers:now", "all:now", "all:now", "session-anew:now"]);
  });

  it("shows an event it does not know and reads nothing for it", () => {
    const h = harness();
    h.receive({ kind: "ready", resumed: false });
    h.receive(event("a", "task.created"));
    expect(h.reads).toEqual(["all:now", "session-pending:now"]);
    expect(h.shown.map((i) => i.key)).toEqual(["a"]);
  });

  it("reads nothing while nobody is there, and has it read when somebody is back", () => {
    const h = harness();
    h.receive({ kind: "ready", resumed: false });
    h.world.now += presentForMs;
    h.receive(event("a", "worker.connected"));
    h.receive({ kind: "ready", resumed: true });
    h.receive({ kind: "resync", reason: "gap" });
    expect(h.reads).toEqual(["all:now", "session-pending:now", "workers:later", "all:later", "session-anew:later", "all:later", "session-anew:later"]);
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
    expect(h.reads).toEqual(["all:later", "session-pending:later", "workers:later"]);
  });

  it("shows nothing of another tenant, and asks about the session instead", () => {
    const h = harness();
    h.receive({ kind: "ready", resumed: false });
    const stray = event("a", "worker.connected");
    if (stray.kind === "event") stray.event.tenantId = "another";
    h.receive(stray);
    expect(h.shown).toEqual([]);
    expect(h.reads).toEqual(["all:now", "session-pending:now", "session:now"]);
    // Nobody there: the question waits like any other reading.
    h.world.now += presentForMs;
    h.receive(stray);
    expect(h.reads[h.reads.length - 1]).toBe("session:later");
    expect(h.shown).toEqual([]);
  });

  it("asks about the session whenever the stream begins again, and not at its first start", () => {
    for (const first of [{ kind: "ready", resumed: false }, { kind: "resync", reason: "unknown" }] as const) {
      const h = harness();
      h.receive(first);
      // At its first start it asks nothing: it only has a question that
      // is on its way put again.
      expect(h.reads).toEqual(["all:now", "session-pending:now"]);
      h.receive({ kind: "ready", resumed: true });
      h.receive({ kind: "ready", resumed: false });
      h.receive({ kind: "resync", reason: "scope" });
      expect(h.reads.filter((r) => r.startsWith("session")).slice(1)).toEqual(["session-anew:now", "session-anew:now", "session-anew:now"]);
      // An event of this tenant is no reason to ask.
      h.receive(event("a", "worker.connected"));
      expect(h.reads.filter((r) => r.startsWith("session"))).toHaveLength(4);
    }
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
    h.receive({ kind: "resync", reason: "unknown" });
    expect(h.shown).toEqual([]);
    expect(h.reads).toEqual(["all:now", "session-pending:now"]);
    h.receive({ kind: "resync", reason: "gap" });
    expect(h.shown.map((i) => i.kind)).toEqual(["resync"]);
  });

  it("passes the state on, and reads nothing for it", () => {
    const h = harness();
    h.receive({ kind: "state", state: "connecting" });
    h.receive({ kind: "state", state: "live" });
    h.receive({ kind: "state", state: "signed-out" });
    expect(h.states).toEqual(["connecting", "live", "signed-out"]);
    expect(h.reads).toEqual([]);
  });
});
