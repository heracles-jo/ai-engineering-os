"use client";

import { MutationCache, QueryCache, QueryClient, QueryClientProvider, type Query } from "@tanstack/react-query";
import { createContext, useContext, useEffect, useState, type ReactNode } from "react";

import { ApiError, isSessionMoved, isUnauthenticated } from "@/lib/api";
import { reader } from "@/lib/live";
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
  useEffect(() => {
    const input = () => presence.input();
    const events = ["pointerdown", "keydown", "focus", "visibilitychange"] as const;
    for (const name of events) window.addEventListener(name, input, { passive: true, capture: true });
    return () => {
      for (const name of events) window.removeEventListener(name, input, { capture: true });
    };
  }, [presence]);
  useEffect(() => {
    // Asking about the session is a use of it: like every reading the
    // console does on its own, only while a person is there.
    const ask = reader({
      present: () => presence.present(),
      read: (_scope, now) => {
        if (now) void client.invalidateQueries({ queryKey: sessionKey });
      },
      deferred: () => presence.defer(),
    });
    // Another tab changed the session: what this tab has under way was
    // asked with a cookie that is gone, and what it shows may be of a
    // tenant the session is no longer in.
    const stop = tabs.listen(() => {
      void client.cancelQueries({ predicate: notSession });
      ask("session");
    });
    // Whoever comes back to something that waited has the session asked
    // about first of all.
    const offReturn = presence.onReturn(() => void client.invalidateQueries({ queryKey: sessionKey }));
    return () => {
      stop();
      offReturn();
    };
  }, [client, presence, tabs]);
  return (
    <QueryClientProvider client={client}>
      <PresenceContext.Provider value={presence}>
        <TabsContext.Provider value={tabs}>{children}</TabsContext.Provider>
      </PresenceContext.Provider>
    </QueryClientProvider>
  );
}
