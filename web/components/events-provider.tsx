"use client";

import { useQueryClient } from "@tanstack/react-query";
import { createContext, useContext, useEffect, useReducer, useRef, type ReactNode } from "react";

import { notSession, sessionKey, useDoubt, usePresence, useSessionWatch } from "@/app/providers";
import { api, type Session } from "@/lib/api";
import { browserSource, EventStream, type StreamState } from "@/lib/events";
import { reader, receiver, refresher, refreshEveryMs, refreshing, type ActivityItem, type LiveDeps, type Wide } from "@/lib/live";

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
// (lib/live.ts). Give it the person and the tenant as its key
// (app/(console)/layout.tsx): another tenant is another stream, and so
// is another person.
export function EventsProvider({ tenantId, children }: { tenantId: string; children: ReactNode }) {
  const client = useQueryClient();
  const presence = usePresence();
  const watch = useSessionWatch();
  const doubt = useDoubt();
  const [live, dispatch] = useReducer(reduce, initial);
  // What reads everything again, under the rule for every reading the
  // console does on its own. Set while the stream is held open.
  const reread = useRef<() => void>(() => {});
  const was = useRef(doubt);
  useEffect(() => {
    // The doubt about the session is over. If these are still the pages
    // of its tenant (and person: otherwise this is not drawn again), what
    // they were reading when it came up, and what
    // they were asked to read while it lasted, is read now. (If they are
    // not, they are about to be taken down: nothing is read for them.)
    const over = doubt === "none" && was.current !== "none";
    was.current = doubt;
    if (over && client.getQueryData<Session | null>(sessionKey)?.tenant.id === tenantId) reread.current();
  }, [client, doubt, tenantId]);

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
      // While the session is in doubt nothing is read for these pages:
      // the cookie may be another tenant's. It is read when the doubt is
      // over (above).
      held: () => !watch.sure(),
      old,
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
        if (scope === "session-pending") {
          watch.began();
          return;
        }
        if (scope === "session" || scope === "session-anew") {
          // Asked now, or when somebody is back (lib/doubt.ts).
          watch.wonder(scope === "session-anew");
          return;
        }
        if (now) queue.ask(scope);
        else old(scope);
      },
      deferred: behind,
      show: (item) => dispatch({ type: "add", item }),
      state: (state) => dispatch({ type: "state", state }),
    };
    reread.current = () => {
      if (presence.present()) dispatch({ type: "behind", behind: false });
      reader(deps)("all");
    };
    const stream = new EventStream("/v1/events", receiver(deps, tenantId), {
      source: browserSource,
      // Asked only when the stream was refused: is the session over? It
      // is asked through the session's own query: the answer is where
      // the console has its session from (no session: it goes to sign
      // in), and it is given up like any other when another tab says
      // the session changed. It is asked anew: a question on its way was
      // put before the stream was refused. No answer (the question has
      // its own limit, lib/api.ts): the stream goes on trying.
      signedIn: async () => {
        await client.cancelQueries({ queryKey: sessionKey });
        return client.fetchQuery({ queryKey: sessionKey, queryFn: () => api.session(), staleTime: 0, gcTime: Infinity }).then(
          (session) => session !== null,
          () => true,
        );
      },
      present: () => presence.present(),
      setTimeout: (fn, ms) => window.setTimeout(fn, ms),
      clearTimeout: (handle) => window.clearTimeout(handle as number),
    });
    const offReturn = presence.onReturn(() => {
      // The session is asked about as well (app/providers.tsx). While it
      // is in doubt the pages wait for its answer (the queue holds the
      // reading back), and are still behind.
      if (watch.sure()) dispatch({ type: "behind", behind: false });
      queue.ask("all");
    });
    const offInput = presence.onInput(() => stream.wake());
    const tick = window.setInterval(refresher(deps), refreshEveryMs);
    stream.open();
    return () => {
      window.clearInterval(tick);
      reread.current = () => {};
      queue.stop();
      offReturn();
      offInput();
      stream.close();
    };
  }, [client, presence, tenantId, watch]);

  return <LiveContext.Provider value={live}>{children}</LiveContext.Provider>;
}
