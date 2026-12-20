"use client";

import { useQuery } from "@tanstack/react-query";

import { api, type Session, type Worker } from "@/lib/api";

// The Workers of the tenant the session is in, as the caller may see
// them. The tenant is part of the key: another tenant is another list. A
// reading that is dropped (cancelQueries) stops asking for further pages.
export function useWorkers(session: Session) {
  return useQuery({ queryKey: ["workers", session.tenant.id], queryFn: ({ signal }) => api.workersOf(session.tenant.id, undefined, signal) });
}

export type Presence = "revoked" | "connected" | "offline" | "never";

// presenceOf is what the list says about a Worker now. It is taken from
// `connected`, which the server works out, and not from events: an event
// says that something happened, not what is so (ADR-019, limits 1 and 2).
export function presenceOf(w: Worker): Presence {
  if (w.status === "revoked") return "revoked";
  if (w.connected) return "connected";
  return w.lastSeenAt ? "offline" : "never";
}

export function mayRevoke(w: Worker, session: Session): boolean {
  if (w.status !== "active") return false;
  return session.role === "owner" || session.role === "admin" || w.ownerUserId === session.user.id;
}
