"use client";

import { useQueryClient } from "@tanstack/react-query";
import { createContext, useContext, useEffect, useReducer, type ReactNode } from "react";

import { notSession, sessionKey, usePresence, useSessionCheck } from "@/app/providers";
import { api } from "@/lib/api";
import { browserSource, EventStream, type StreamState } from "@/lib/events";
import { receiver, refresher, refreshEveryMs, refreshing, type ActivityItem, type LiveDeps, type Wide } from "@/lib/live";

export type { ActivityItem };

interface Live {
  stream: StreamState;
  // Newest first.
  activity: ActivityItem[];
  // Something changed while nobody was at the console and has not been
  // read yet: what the pages show may be old.
  behind: boolean;
}

const keptActivity = 100;
const initial: Live = { stream: "closed", activity: [], behind: false };

type Action = { type: "state"; state: StreamState } | { type: "add"; item: ActivityItem } | { type: "behind"; behind: boolean };

function reduce(live: Live, action: Action): Live {
  switch (action.type) {
    case "state":
      return { ...live, stream: action.state };
    case "add":
      return { ...live, activity: [action.item, ...live.activity].slice(0, keptActivity) };
    case "behind":
      return live.behind === action.behind ? live : { ...live, behind: action.behind };
  }
}

const LiveContext = createContext<Live>(initial);

export function useLive(): Live {
  return useContext(LiveContext);
}

const workers = { queryKey: ["workers"] };
const everything = { predicate: notSession };

// EventsProvider holds the stream of one tenant open while the console is
// shown, and has the console read again what an event says has changed
// (lib/live.ts). Give it the tenant as its key too: another tenant is
// another stream.
export function EventsProvider({ tenantId, children }: { tenantId: string; children: ReactNode }) {
  const client = useQueryClient();
  const presence = usePresence();
  const { wonder } = useSessionCheck();
  const [live, dispatch] = useReducer(reduce, initial);

  useEffect(() => {
    const filter = (scope: Wide) => (scope === "workers" ? workers : everything);
    // What is on the pages is marked as old and not read: nobody is there.
    const old = (scope: Wide) => void client.invalidateQueries({ ...filter(scope), refetchType: "none" });
    const behind = () => {
      presence.defer();
      dispatch({ type: "behind", behind: true });
    };
    // A reading that began before the event that asks for this one may
    // hold what was so before it: it is dropped (its requests are cut),
    // not waited for, and the state is read anew. One such reading runs
    // at a time (lib/live.ts, refreshing).
    const queue = refreshing({
      present: () => presence.present(),
      fetch: async (scope) => {
        await client.cancelQueries(filter(scope));
        await client.invalidateQueries(filter(scope));
      },
      later: (scope) => {
        old(scope);
        behind();
      },
    });
    const deps: LiveDeps = {
      present: () => presence.present(),
      read: (scope, now) => {
        if (scope === "session") {
          // Asked now, or when somebody is back (lib/doubt.ts).
          wonder();
          return;
        }
        if (now) queue.ask(scope);
        else old(scope);
      },
      deferred: behind,
      show: (item) => dispatch({ type: "add", item }),
      state: (state) => dispatch({ type: "state", state }),
      signedOut: () => client.setQueryData(sessionKey, null),
    };
    const stream = new EventStream("/v1/events", receiver(deps, tenantId), {
      source: browserSource,
      // Asked only when the stream was refused: is the session over?
      signedIn: () =>
        api.session().then(
          (session) => session !== null,
          () => true,
        ),
      present: () => presence.present(),
      setTimeout: (fn, ms) => window.setTimeout(fn, ms),
      clearTimeout: (handle) => window.clearTimeout(handle as number),
    });
    const offReturn = presence.onReturn(() => {
      dispatch({ type: "behind", behind: false });
      void client.invalidateQueries({ predicate: notSession });
    });
    const offInput = presence.onInput(() => stream.wake());
    const tick = window.setInterval(refresher(deps), refreshEveryMs);
    stream.open();
    return () => {
      window.clearInterval(tick);
      queue.stop();
      offReturn();
      offInput();
      stream.close();
    };
  }, [client, presence, tenantId, wonder]);

  return <LiveContext.Provider value={live}>{children}</LiveContext.Provider>;
}
