"use client";

import { MutationCache, QueryCache, QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { createContext, useContext, useEffect, useState, type ReactNode } from "react";

import { ApiError, isUnauthenticated } from "@/lib/api";
import { Presence } from "@/lib/presence";

export const sessionKey = ["session"] as const;

const PresenceContext = createContext<Presence | null>(null);

export function usePresence(): Presence {
  const presence = useContext(PresenceContext);
  if (!presence) throw new Error("usePresence outside Providers");
  return presence;
}

function makeClient(): QueryClient {
  // A 401 on any call may be the end of the session, or an answer to a
  // cookie that a tenant switch has since replaced. The session is asked
  // again: it says which.
  const unauthenticated = (err: unknown) => {
    if (isUnauthenticated(err)) void client.invalidateQueries({ queryKey: sessionKey });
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
        retry: (failures, err) =>
          failures < 1 && err instanceof ApiError && (err.status === 0 || err.status >= 500),
      },
      mutations: { retry: false },
    },
  });
  return client;
}

export function Providers({ children }: { children: ReactNode }) {
  const [client] = useState(makeClient);
  const [presence] = useState(
    () => new Presence({ now: () => Date.now(), visible: () => document.visibilityState === "visible" }),
  );
  useEffect(() => {
    const input = () => presence.input();
    const events = ["pointerdown", "keydown", "focus", "visibilitychange"] as const;
    for (const name of events) window.addEventListener(name, input, { passive: true, capture: true });
    return () => {
      for (const name of events) window.removeEventListener(name, input, { capture: true });
    };
  }, [presence]);
  return (
    <QueryClientProvider client={client}>
      <PresenceContext.Provider value={presence}>{children}</PresenceContext.Provider>
    </QueryClientProvider>
  );
}
