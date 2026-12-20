"use client";

import { isCancelledError, MutationCache, notifyManager, QueryCache, QueryClient, QueryClientProvider, type Query } from "@tanstack/react-query";
import { createContext, useContext, useEffect, useState, type ReactNode } from "react";

import { ApiError, isSessionMoved, isUnauthenticated, type Session } from "@/lib/api";
import { SessionDoubt, type Doubt } from "@/lib/doubt";
import { Held } from "@/lib/held";
import { isInput, Presence } from "@/lib/presence";
import { Tabs } from "@/lib/tabs";

export const sessionKey = ["session"] as const;
export const notSession = (q: Query) => q.queryKey[0] !== sessionKey[0];

const PresenceContext = createContext<Presence | null>(null);
const TabsContext = createContext<Tabs | null>(null);

export function usePresence(): Presence {
  const presence = useContext(PresenceContext);
  if (!presence) throw new Error("usePresence outside Providers");
  return presence;
}

// Whether the session is in doubt (lib/doubt.ts), and the one that keeps
// track of it. Two contexts: the first changes, the second never does,
// so that what holds the stream of events open is not started anew when
// the doubt comes and goes.
const DoubtContext = createContext<Doubt>("none");
const WatchContext = createContext<SessionDoubt | null>(null);

export function useDoubt(): Doubt {
  return useContext(DoubtContext);
}

export function useSessionWatch(): SessionDoubt {
  const watch = useContext(WatchContext);
  if (!watch) throw new Error("useSessionWatch outside Providers");
  return watch;
}

export function useTabs(): Tabs {
  const tabs = useContext(TabsContext);
  if (!tabs) throw new Error("useTabs outside Providers");
  return tabs;
}

// sure: is the session taken for what this tab knows of it (lib/doubt.ts)?
// wonder: something says that it may have changed.
function makeClient(sure: () => boolean, wonder: () => void): QueryClient {
  // A 401 on any call may be the end of the session, or an answer to a
  // cookie that a tenant switch has since replaced. An answer for another
  // tenant than the page asked for says the session has moved. Either
  // way the session is asked again: it says what is so. It is asked as
  // for any reason to doubt: when somebody is there, and an answer that
  // is on its way is the answer.
  const unauthenticated = (err: unknown) => {
    if (isUnauthenticated(err) || isSessionMoved(err)) wonder();
  };
  const client: QueryClient = new QueryClient({
    queryCache: new QueryCache({ onError: unauthenticated }),
    mutationCache: new MutationCache({ onError: unauthenticated }),
    defaultOptions: {
      queries: {
        // The console reads when a person does something, when an event
        // says to, and every half minute (lib/live.ts): the last two only
        // while a person is there (lib/presence.ts). It keeps no timer of
        // its own here, and does not read by itself when the network is
        // back.
        refetchOnReconnect: false,
        refetchInterval: false,
        // Coming back to the window is something a person did, and what
        // is old is read then: but not while the session is in doubt
        // (it is read when the doubt is over, components/events-provider.tsx).
        refetchOnWindowFocus: () => sure(),
        // A call is made when it is asked for, network or no network: one
        // that waited for the network would be made whenever it is back,
        // with nobody there.
        networkMode: "always",
        retry: (failures, err) =>
          failures < 1 && err instanceof ApiError && (err.status === 0 || err.status >= 500),
      },
      // What a mutation was given and what it got (a passphrase, an
      // enrollment code) is dropped as soon as nothing shows it.
      mutations: { retry: false, networkMode: "always", gcTime: 0 },
    },
  });
  return client;
}

export function Providers({ children }: { children: ReactNode }) {
  const [presence] = useState(
    () => new Presence({ now: () => Date.now(), visible: () => document.visibilityState === "visible" }),
  );
  const [tabs] = useState(() => new Tabs());
  const [doubt, setDoubt] = useState<Doubt>("none");
  const [held] = useState(() => new Held());
  const [{ client, watch }] = useState(() => {
    // The client asks the watch whether the session is in doubt, and the
    // watch is made with the client.
    const made: { watch?: SessionDoubt } = {};
    const client = makeClient(
      () => made.watch?.sure() ?? true,
      () => made.watch?.wonder(false),
    );
    const watch = new SessionDoubt({
      present: () => presence.present(),
      defer: () => presence.defer(),
      show: (next) => setDoubt(next),
      drop: (what) => void client.cancelQueries(what === "question" ? { queryKey: sessionKey } : { predicate: notSession }),
      question: (fresh) => void client.refetchQueries({ queryKey: sessionKey }, { cancelRefetch: fresh }),
      pending: () => client.isFetching({ queryKey: sessionKey }) > 0,
    });
    made.watch = watch;
    return { client, watch };
  });
  useEffect(
    () =>
      // What becomes of a question about the session, whoever put it: an
      // answer ends the doubt, and so does what this tab itself makes of
      // the session (components/session.ts). Every question goes through
      // this one query, so that being told of a change (lib/doubt.ts,
      // told) can give up every answer that was asked for before it.
      client.getQueryCache().subscribe((event) => {
        if (event.type !== "updated" || event.query.queryKey[0] !== sessionKey[0]) return;
        const action = event.action;
        // Another person's session, or nobody's: what was read for the
        // one before goes (lib/held.ts). It goes now, before the pages
        // hear of the session: what showed it is taken down then, and
        // does not read it again.
        if (action.type === "success") {
          const now = action.data as Session | null | undefined;
          if (now !== undefined && held.seen(now?.user.id ?? null)) client.removeQueries({ predicate: notSession });
        }
        // Said together with what the pages hear of the same answer, so
        // that the doubt does not end one rendering before the pages
        // have the session it ended with. That is later than now: a
        // reason to doubt that comes in between is not answered by this
        // (the mark).
        const at = watch.mark();
        notifyManager.schedule(() => {
          if (action.type === "fetch") watch.asking(at);
          else if (action.type === "success") watch.answered(at);
          else if (action.type === "error" && !isCancelledError(action.error)) watch.failed(at);
        });
      }),
    [client, held, watch],
  );
  useEffect(() => {
    // What a person does (lib/presence.ts, isInput).
    const input = (e: Event) => {
      if (isInput(e.type, e.target === window, e.isTrusted)) presence.input();
    };
    const events = ["pointerdown", "keydown", "click", "focus", "visibilitychange"] as const;
    for (const name of events) window.addEventListener(name, input, { passive: true, capture: true });
    return () => {
      for (const name of events) window.removeEventListener(name, input, { capture: true });
    };
  }, [presence]);
  useEffect(() => {
    // Another tab changed the session (lib/doubt.ts).
    const stop = tabs.listen(() => watch.told());
    // Whoever comes back to something that waited has the session asked
    // about. If it is in doubt, nothing else is read before the answer
    // (components/events-provider.tsx).
    const offReturn = presence.onReturn(() => watch.returned());
    return () => {
      stop();
      offReturn();
    };
  }, [presence, tabs, watch]);
  return (
    <QueryClientProvider client={client}>
      <PresenceContext.Provider value={presence}>
        <TabsContext.Provider value={tabs}>
          <WatchContext.Provider value={watch}>
            <DoubtContext.Provider value={doubt}>{children}</DoubtContext.Provider>
          </WatchContext.Provider>
        </TabsContext.Provider>
      </PresenceContext.Provider>
    </QueryClientProvider>
  );
}
