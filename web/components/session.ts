"use client";

import { useQuery, type QueryClient } from "@tanstack/react-query";

import { sessionKey } from "@/app/providers";
import { api, type Session } from "@/lib/api";
import type { Tabs } from "@/lib/tabs";

// setSession writes what a sign-in, a sign-out or a tenant switch has
// just made of the session, and tells the other tabs. A reading of the
// session that is still on its way was asked with the cookie this
// replaces: it is dropped first, so that its answer is not written over
// this one. With fresh, everything else the console holds goes too: it
// was read for another session.
export async function setSession(client: QueryClient, tabs: Tabs, next: Session | null, fresh: boolean): Promise<void> {
  await client.cancelQueries({ queryKey: sessionKey });
  if (fresh) client.clear();
  client.setQueryData(sessionKey, next);
  tabs.announce();
}

// useSession is the session: undefined while it is being asked, null when
// there is none. It is asked once and again only when something says it
// may have changed: asking is a use of the session.
export function useSession() {
  return useQuery({
    queryKey: sessionKey,
    queryFn: () => api.session(),
    staleTime: Infinity,
    gcTime: Infinity,
    refetchOnWindowFocus: false,
  });
}
