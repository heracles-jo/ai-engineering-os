"use client";

import { isCancelledError, MutationCache, QueryCache, QueryClient, QueryClientProvider, type Query } from "@tanstack/react-query";
import { createContext, useContext, useEffect, useMemo, useRef, useState, type ReactNode } from "react";

import { ApiError, isSessionMoved, isUnauthenticated } from "@/lib/api";
import { SessionDoubt, type Doubt } from "@/lib/doubt";
import { Presence } from "@/lib/presence";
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

export interface SessionCheck {
  // Whether the session is in doubt (lib/doubt.ts).
  doubt: Doubt;
  // check asks about the session anew.
  check(): void;
  // wonder is for what gives a reason to think the session changed.
  wonder(): void;
}

const CheckContext = createContext<SessionCheck>({ doubt: "none", check: () => {}, wonder: () => {} });

export function useSessionCheck(): SessionCheck {
  return useContext(CheckContext);
}

export function useTabs(): Tabs {
  const tabs = useContext(TabsContext);
  if (!tabs) throw new Error("useTabs outside Providers");
  return tabs;
}

function makeClient(): QueryClient {
  // A 401 on any call may be the end of the session, or an answer to a
  // cookie that a tenant switch has since replaced. An answer for another
  // tenant than the page asked for says the session has moved. Either
  // way the session is asked again: it says what is so.
  const unauthenticated = (err: unknown) => {
    if (isUnauthenticated(err) || isSessionMoved(err)) void client.invalidateQueries({ queryKey: sessionKey });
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
  const [client] = useState(makeClient);
  const [presence] = useState(
    () => new Presence({ now: () => Date.now(), visible: () => document.visibilityState === "visible" }),
  );
  const [tabs] = useState(() => new Tabs());
  const [doubt, setDoubt] = useState<Doubt>("none");
  const [watch] = useState(
    () =>
      new SessionDoubt({
        present: () => presence.present(),
        defer: () => presence.defer(),
        show: (next) => setDoubt(next),
        drop: (what) => void client.cancelQueries(what === "question" ? { queryKey: sessionKey } : { predicate: notSession }),
        question: (fresh) => void client.refetchQueries({ queryKey: sessionKey }, { cancelRefetch: fresh }),
      }),
  );
  useEffect(
    () =>
      // What becomes of a question about the session, whoever put it: an
      // answer ends the doubt, and so does what this tab itself makes of
      // the session (components/session.ts).
      client.getQueryCache().subscribe((event) => {
        if (event.type !== "updated" || event.query.queryKey[0] !== sessionKey[0]) return;
        const action = event.action;
        if (action.type === "fetch") watch.asking();
        else if (action.type === "success") watch.answered();
        else if (action.type === "error" && !isCancelledError(action.error)) watch.failed();
      }),
    [client, watch],
  );
  const was = useRef<Doubt>("none");
  useEffect(() => {
    // What the pages were reading when the doubt came up was given up.
    // The session has answered: the pages, by now those of the session
    // that is, read again.
    if (doubt === "none" && was.current !== "none" && client.getQueryData(sessionKey)) {
      void client.invalidateQueries({ predicate: notSession });
    }
    was.current = doubt;
  }, [client, doubt]);
  useEffect(() => {
    const input = () => presence.input();
    const events = ["pointerdown", "keydown", "focus", "visibilitychange"] as const;
    for (const name of events) window.addEventListener(name, input, { passive: true, capture: true });
    return () => {
      for (const name of events) window.removeEventListener(name, input, { capture: true });
    };
  }, [presence]);
  useEffect(() => {
    // Another tab changed the session (lib/doubt.ts).
    const stop = tabs.listen(() => watch.told());
    // Whoever comes back to something that waited has the session asked
    // about first of all.
    const offReturn = presence.onReturn(() => watch.returned());
    return () => {
      stop();
      offReturn();
    };
  }, [presence, tabs, watch]);
  const sessionCheck = useMemo(() => ({ doubt, check: () => watch.returned(), wonder: () => watch.wonder() }), [doubt, watch]);
  return (
    <QueryClientProvider client={client}>
      <PresenceContext.Provider value={presence}>
        <TabsContext.Provider value={tabs}>
          <CheckContext.Provider value={sessionCheck}>{children}</CheckContext.Provider>
        </TabsContext.Provider>
      </PresenceContext.Provider>
    </QueryClientProvider>
  );
}
