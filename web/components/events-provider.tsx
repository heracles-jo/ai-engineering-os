"use client";

import { useQueryClient } from "@tanstack/react-query";
import { createContext, useContext, useEffect, useReducer, type ReactNode } from "react";

import { notSession, sessionKey, usePresence } from "@/app/providers";
import { api } from "@/lib/api";
import { browserSource, EventStream, type StreamState } from "@/lib/events";
import { coalesced, receiver, refresher, refreshEveryMs, type ActivityItem, type LiveDeps } from "@/lib/live";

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
  const [live, dispatch] = useReducer(reduce, initial);

  useEffect(() => {
    // A reading that began before the event that asks for this one may
    // hold what was so before it: it is dropped, not waited for, and the
    // state is read anew. One such reading runs at a time (coalesced).
    const again = (filter: typeof workers | typeof everything) =>
      coalesced(async () => {
        await client.cancelQueries(filter);
        await client.invalidateQueries(filter);
      });
    const readWorkers = again(workers);
    const readEverything = again(everything);
    const deps: LiveDeps = {
      present: () => presence.present(),
      read: (scope, now) => {
        if (scope === "session") {
          // When nobody is there it waits: whoever is back has the
          // session asked about (app/providers.tsx).
          if (now) void client.invalidateQueries({ queryKey: sessionKey });
          return;
        }
        if (!now) {
          void client.invalidateQueries({ ...(scope === "workers" ? workers : everything), refetchType: "none" });
          return;
        }
        (scope === "workers" ? readWorkers : readEverything)();
      },
      deferred: () => {
        presence.defer();
        dispatch({ type: "behind", behind: true });
      },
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
      offReturn();
      offInput();
      stream.close();
    };
  }, [client, presence, tenantId]);

  return <LiveContext.Provider value={live}>{children}</LiveContext.Provider>;
}
