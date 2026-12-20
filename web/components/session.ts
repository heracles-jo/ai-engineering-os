"use client";

import { useQuery } from "@tanstack/react-query";

import { sessionKey } from "@/app/providers";
import { api } from "@/lib/api";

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
