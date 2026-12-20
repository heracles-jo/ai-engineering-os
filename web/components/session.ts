"use client";

import { useQuery, type QueryClient } from "@tanstack/react-query";

import { notSession, sessionKey } from "@/app/providers";
import { api, type Session } from "@/lib/api";
import type { SessionDoubt } from "@/lib/doubt";
import type { Tabs } from "@/lib/tabs";

// setSession writes what a sign-in, a sign-out or a tenant switch has
// just made of the session, and tells the other tabs. A reading of the
// session that is still on its way was asked with the cookie this
// replaces: it is dropped first, so that its answer is not written over
// this one. With fresh, everything else the console holds goes too: it
// was read for another session. It goes after the session is written, so
// that what showed it is taken down and does not read it again.
//
// at is the mark (lib/doubt.ts) taken before the call was sent. If a
// reason to doubt the session has come since (another tab changed it
// too), what the call answered is not written: which of the two was
// last is not known, and the session is asked about instead.
export async function setSession(
  client: QueryClient,
  tabs: Tabs,
  watch: SessionDoubt,
  at: number,
  next: Session | null,
  fresh: boolean,
): Promise<void> {
  if (!watch.changed(at)) {
    tabs.announce();
    return;
  }
  await client.cancelQueries({ queryKey: sessionKey });
  client.setQueryData(sessionKey, next);
  if (fresh) client.removeQueries({ predicate: notSession });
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
