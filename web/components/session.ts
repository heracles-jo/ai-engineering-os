"use client";

import { useQuery, type QueryClient } from "@tanstack/react-query";

import { sessionKey } from "@/app/providers";
import { api, type Session } from "@/lib/api";
import type { SessionDoubt } from "@/lib/doubt";
import type { Tabs } from "@/lib/tabs";

// The session's query, as everything that asks about the session puts it.
const question = { queryKey: sessionKey, queryFn: () => api.session(), staleTime: 0, gcTime: Infinity };

// setSession writes what a sign-in, a sign-out or a tenant switch has
// just made of the session, tells the other tabs, and returns what the
// session is now. A reading of the session that is still on its way was
// asked with the cookie this replaces: it is dropped first, so that its
// answer is not written over this one. (What else the console holds
// goes when the session is somebody else's: app/providers.tsx.)
//
// at is the mark (lib/doubt.ts) taken before the call was sent. If a
// reason to doubt the session has come since (another tab changed it
// too), what the call answered is not written: which of the two was
// last is not known. The session is asked about, and what is returned is
// the answer: whoever called goes by that, not by what its own call
// said. No answer: this fails, and the caller says so.
export async function setSession(
  client: QueryClient,
  tabs: Tabs,
  watch: SessionDoubt,
  at: number,
  next: Session | null,
): Promise<Session | null> {
  await client.cancelQueries({ queryKey: sessionKey });
  // From here to the writing nothing is waited for: no reason to doubt
  // can come in between.
  if (watch.changed(at)) {
    client.setQueryData(sessionKey, next);
    tabs.announce();
    return next;
  }
  tabs.announce();
  // The question the doubt has just put, or one put here if it put none
  // (it puts none for a tab nobody is at: but somebody has just done
  // this).
  return client.fetchQuery<Session | null>(question);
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
