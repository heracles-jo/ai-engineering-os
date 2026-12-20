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
// the session, or the session itself.
export type Scope = "workers" | "all" | "session";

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
  signedOut(): void;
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

// coalesced returns a function that has run() run, one run at a time. A
// call while it runs is answered by one more run after it, however many
// such calls there were: what the last call wanted read is read after
// it was asked for, and a run is never cut short by the next call.
export function coalesced(run: () => Promise<unknown>): () => void {
  let running = false;
  let again = false;
  const done = () => {
    running = false;
    if (again) go();
  };
  const go = () => {
    running = true;
    again = false;
    void run().then(done, done);
  };
  return () => {
    if (running) again = true;
    else go();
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
        deps.state(message.state);
        if (message.state === "signed-out") deps.signedOut();
        return;
      case "ready":
        // Whatever was read before this may be older than the stream.
        read("all");
        // The stream began again. Whether the session is still the one
        // these pages were read for is not known (another tab may have
        // signed in anew or moved to another tenant): it is asked.
        if (started) read("session");
        // The first ready of a stream is its start. A later one that does
        // not resume is a new start: the events in between were not sent.
        if (started && !message.resumed) deps.show({ kind: "gap", key: `gap-${++marks}` });
        started = true;
        return;
      case "resync":
        read("all");
        if (started) read("session");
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
        // Every event of this phase is about a Worker or its
        // configuration, which the list of Workers shows.
        if (message.event.type.startsWith("worker.") || message.event.type.startsWith("config.")) read("workers");
        return;
    }
  };
}
