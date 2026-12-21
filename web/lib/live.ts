// What the console does with what the stream of events says: what it
// shows, and when it reads the state again. Kept apart from the page so
// that the rule about a console nobody is at can be tested without one.

import type { Envelope, StreamMessage, StreamState } from "./events";

export type ActivityItem =
  | { kind: "event"; key: string; event: Envelope }
  // The stream started anew: what happened in between may be missing.
  | { kind: "gap"; key: string }
  // The server could not replay what was missed.
  | { kind: "resync"; key: string };

// What is read again: the list of Workers, everything a page shows but
// the session, or the session itself. "session" asks about it, and takes
// a question that is already on its way for the answer. "session-anew"
// asks, and puts such a question again. "session-pending" does not ask:
// it only puts again a question that is on its way.
export type Scope = "workers" | "all" | "session" | "session-anew" | "session-pending";

// The scopes that are about the session.
export type Asked = "session" | "session-anew" | "session-pending";

export interface LiveDeps {
  // present: is a person at the console (lib/presence.ts)?
  present(): boolean;
  // read has the console read state again. now is false when nobody is
  // there: what was read is then only marked as old, and deferred() is
  // called so that it is read when somebody is back.
  read(scope: Scope, now: boolean): void;
  deferred(): void;
  show(item: ActivityItem): void;
  state(state: StreamState): void;
}

export type Reading = Pick<LiveDeps, "present" | "read" | "deferred">;

// reader is the one rule for everything the console reads on its own.
export function reader(deps: Reading): (scope: Scope) => void {
  return (scope) => {
    if (deps.present()) {
      deps.read(scope, true);
      return;
    }
    // Reading is a use of the session. A tab nobody is at does not use
    // it: the server's idle timeout is for exactly that tab.
    deps.read(scope, false);
    deps.deferred();
  };
}

// Not everything that changes is told by an event: a Worker whose
// gateway died is not said to have disconnected, its `connected` just
// stops being true once its heartbeat is old (ADR-019, limit 1). So the
// list of Workers is read again this often, under the same rule as any
// other reading: only while a person is there.
export const refreshEveryMs = 30_000;

// refresher returns what the console does every refreshEveryMs.
export function refresher(deps: Reading): () => void {
  const read = reader(deps);
  return () => read("workers");
}

// What the pages show and is read again as a whole: the list of Workers,
// or everything but the session.
export type Wide = Exclude<Scope, Asked>;

export interface RefreshDeps {
  present(): boolean;
  // held: nothing is to be read for the pages now (the session is in
  // doubt, lib/doubt.ts). old marks the scope as old and no more: who
  // holds the readings back has them read when it no longer does.
  held(): boolean;
  old(scope: Wide): void;
  // fetch drops what is being read of the scope and reads it anew.
  fetch(scope: Wide): Promise<unknown>;
  // later marks the scope as old, to be read when somebody is back.
  later(scope: Wide): void;
}

export interface Refreshing {
  ask(scope: Wide): void;
  stop(): void;
}

// refreshing has the pages' state read again, one reading at a time. What
// is asked for while a reading is under way is answered by one more
// reading after it, however often it was asked: of everything if any of
// them asked for everything. So what the last one wanted read is read
// after it was asked for, a reading is never cut short by the next, and
// a burst of events is two readings. The reading that follows is a
// reading like any other: it is not made for somebody who has left
// meanwhile, not while readings are held back, and not at all once this
// is stopped.
export function refreshing(deps: RefreshDeps): Refreshing {
  let running = false;
  let next: Wide | null = null;
  let stopped = false;
  const done = () => {
    running = false;
    const scope = next;
    next = null;
    if (scope === null) return;
    if (deps.held()) {
      deps.old(scope);
      return;
    }
    if (!deps.present()) {
      deps.later(scope);
      return;
    }
    go(scope);
  };
  const go = (scope: Wide) => {
    running = true;
    void deps.fetch(scope).then(done, done);
  };
  return {
    ask(scope) {
      if (stopped) return;
      if (deps.held()) {
        deps.old(scope);
        return;
      }
      if (!running) {
        go(scope);
        return;
      }
      next = next === "all" || scope === "all" ? "all" : "workers";
    },
    stop() {
      stopped = true;
      next = null;
    },
  };
}

// receiver returns what takes the messages of one stream: the stream of
// the tenant the pages were read for.
export function receiver(deps: LiveDeps, tenantId: string): (message: StreamMessage) => void {
  let marks = 0;
  let started = false;
  const read = reader(deps);
  return (message) => {
    switch (message.kind) {
      case "state":
        // That the session is over is not taken from here: the stream
        // found it out by asking about the session, and that answer is
        // where the console has it from (components/events-provider.tsx).
        deps.state(message.state);
        return;
      case "ready":
        // Whatever was read before this may be older than the stream.
        read("all");
        // The stream began again. Whether the session is still the one
        // these pages were read for is not known (another tab may have
        // signed in anew or moved to another tenant): it is asked, and
        // not answered by a question put before the stream began again.
        // At its first start nothing is asked (the session was read to
        // show these pages), but a question that happens to be on its
        // way is put again for the same reason.
        read(started ? "session-anew" : "session-pending");
        // The first ready of a stream is its start. A later one that does
        // not resume is a new start: the events in between were not sent.
        if (started && !message.resumed) deps.show({ kind: "gap", key: `gap-${++marks}` });
        started = true;
        return;
      case "resync":
        read("all");
        read(started ? "session-anew" : "session-pending");
        if (started) deps.show({ kind: "resync", key: `resync-${++marks}` });
        started = true;
        return;
      case "event":
        if (message.event.tenantId !== tenantId) {
          // Not of the tenant these pages show: the cookie this tab sends
          // is no longer the one they were read with. Nothing of it is
          // shown, and the session is asked again.
          read("session");
          return;
        }
        deps.show({ kind: "event", key: message.event.eventId, event: message.event });
        // A publication also changes the scope head and revision history.
        if (message.event.type === "config.published") read("all");
        else if (message.event.type.startsWith("worker.") || message.event.type.startsWith("config.")) read("workers");
        return;
    }
  };
}
