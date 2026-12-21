"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { useLayoutEffect, useRef, type ReactNode } from "react";

import { notSession, useDoubt, useSessionWatch, useTabs } from "@/app/providers";
import { ErrorNote } from "@/components/error-note";
import { useLive } from "@/components/events-provider";
import { setSession } from "@/components/session";
import { api, type Session } from "@/lib/api";
import { m } from "@/lib/messages";

const nav = [
  { href: "/overview", label: m.nav.overview },
  { href: "/workers", label: m.nav.workers },
  { href: "/settings/sync", label: m.nav.sync },
] as const;

const streamColor: Record<string, string> = {
  live: "bg-emerald-500",
  connecting: "bg-amber-500",
  reconnecting: "bg-amber-500",
  closed: "bg-slate-400",
  "signed-out": "bg-slate-400",
};

function StreamStatus() {
  const { stream } = useLive();
  return (
    <p className="flex items-center gap-2 text-sm text-slate-700" aria-live="polite" data-testid="stream-status" data-state={stream}>
      <span aria-hidden="true" className={`inline-block h-2 w-2 rounded-full ${streamColor[stream] ?? "bg-slate-400"}`} />
      <span>
        {m.stream.label}: {m.stream[stream] ?? stream}
      </span>
    </p>
  );
}

// Shown when something changed while nobody was at the console: what is
// on the page was not read again, so that an unattended tab does not keep
// its session alive. Doing anything in the page reads it.
function Behind() {
  const { behind } = useLive();
  if (!behind) return null;
  return (
    <p role="status" data-testid="behind" className="mb-6 rounded border border-amber-300 bg-amber-50 px-3 py-2 text-sm text-amber-900">
      {m.shell.behind}
    </p>
  );
}

// Shown while the session is in doubt (app/providers.tsx). It stands
// outside what is disabled: asking again must stay possible.
function Unsure() {
  const doubt = useDoubt();
  const watch = useSessionWatch();
  if (doubt === "none") return null;
  return (
    <div role="status" data-testid="session-unsure" data-doubt={doubt} className="flex flex-wrap items-center gap-3 border-b border-amber-300 bg-amber-50 px-6 py-2 text-sm text-amber-900">
      <p>{doubt === "failed" ? m.shell.unsureFailed : m.shell.unsure}</p>
      {doubt === "failed" ? (
        <button type="button" className="rounded border border-amber-400 bg-white px-3 py-1 text-sm" onClick={() => watch.returned()}>
          {m.common.retry}
        </button>
      ) : null}
    </div>
  );
}

function TenantSwitcher({ session }: { session: Session }) {
  const client = useQueryClient();
  const tabs = useTabs();
  const watch = useSessionWatch();
  const tenants = useQuery({ queryKey: ["tenants"], queryFn: ({ signal }) => api.tenants(undefined, signal) });
  const change = useMutation({
    mutationFn: async (id: string) => {
      const at = watch.mark();
      // What is in flight was asked with the cookie this replaces: the
      // question about the session too.
      await client.cancelQueries();
      return setSession(client, tabs, watch, at, await api.switchTenant(id));
    },
    // What was given up for the switch is read again, the session too.
    // If the session has come into doubt meanwhile, nothing is read: the
    // pages are read when the doubt is over (components/events-provider.tsx).
    onError: () => void (watch.sure() ? client.invalidateQueries() : client.invalidateQueries({ predicate: notSession, refetchType: "none" })),
  });
  const items = tenants.data?.items ?? [];
  const known = items.some((t) => t.id === session.tenant.id);
  return (
    <div className="flex flex-col gap-1">
      <label htmlFor="tenant" className="text-xs font-medium text-slate-600">
        {m.shell.tenant}
      </label>
      <select
        id="tenant"
        className="rounded border border-slate-300 bg-white px-2 py-1 text-sm"
        value={session.tenant.id}
        disabled={change.isPending}
        onChange={(e) => change.mutate(e.target.value)}
      >
        {known ? null : <option value={session.tenant.id}>{session.tenant.name}</option>}
        {items.map((t) => (
          <option key={t.id} value={t.id}>
            {t.name} ({m.tenantType[t.type] ?? t.type} · {m.role[t.role] ?? t.role})
          </option>
        ))}
      </select>
      {change.isPending ? <p className="text-xs text-slate-600">{m.shell.switching}</p> : null}
      <ErrorNote error={change.error ?? tenants.error} />
    </div>
  );
}

export function Shell({ session, children }: { session: Session; children: ReactNode }) {
  const pathname = usePathname();
  const router = useRouter();
  const client = useQueryClient();
  const tabs = useTabs();
  const unsure = useDoubt() !== "none";
  // What had the keyboard when the console was taken out of use (below)
  // has it again when the console is back in use: if it is still there,
  // and nothing else has it by then.
  const area = useRef<HTMLFieldSetElement>(null);
  const focused = useRef<HTMLElement | null>(null);
  useLayoutEffect(() => {
    if (unsure) {
      const active = document.activeElement;
      focused.current = active instanceof HTMLElement && area.current?.contains(active) ? active : null;
      return;
    }
    const was = focused.current;
    focused.current = null;
    if (was?.isConnected && (document.activeElement === null || document.activeElement === document.body)) was.focus({ preventScroll: true });
  }, [unsure]);
  const watch = useSessionWatch();
  const signOut = useMutation({
    // What it ends with is the session there is then: not null if
    // another tab has signed in meanwhile.
    mutationFn: async () => {
      const at = watch.mark();
      await api.signOut();
      return setSession(client, tabs, watch, at, null);
    },
    onSuccess: (session) => {
      if (session === null) router.replace("/login");
    },
  });
  return (
    <div className="min-h-screen bg-slate-50 text-slate-900">
      {/* Where it leads cannot be used while the session is in doubt. */}
      {unsure ? null : (
        <a href="#main" className="sr-only focus:not-sr-only focus:absolute focus:left-2 focus:top-2 focus:rounded focus:bg-white focus:px-3 focus:py-2 focus:shadow">
          {m.shell.skip}
        </a>
      )}
      <Unsure />
      {/* Everything of the console is in here: while the session is in
          doubt no control of it can be used and no link followed. */}
      <fieldset ref={area} disabled={unsure} inert={unsure} aria-label={m.shell.console} className="m-0 min-w-0 border-0 p-0">
      <header className="border-b border-slate-200 bg-white">
        <div className="mx-auto flex max-w-6xl flex-wrap items-end gap-x-8 gap-y-3 px-6 py-3">
          <p className="pb-1 text-base font-semibold">{m.product}</p>
          <nav aria-label={m.product} className="flex gap-1 pb-0.5">
            {nav.map((item) => {
              const current = pathname === item.href;
              return (
                <Link
                  key={item.href}
                  href={item.href}
                  aria-current={current ? "page" : undefined}
                  className={`rounded px-3 py-1.5 text-sm ${current ? "bg-slate-900 text-white" : "text-slate-700 hover:bg-slate-100"}`}
                >
                  {item.label}
                </Link>
              );
            })}
          </nav>
          <div className="ml-auto flex flex-wrap items-end gap-x-6 gap-y-3">
            <StreamStatus />
            <TenantSwitcher session={session} />
            <div className="text-sm">
              <p className="text-xs font-medium text-slate-600">{m.shell.signedInAs}</p>
              <p data-testid="signed-in-as">
                {session.user.displayName} · {m.role[session.role] ?? session.role}
              </p>
            </div>
            <button
              type="button"
              className="rounded border border-slate-300 bg-white px-3 py-1.5 text-sm hover:bg-slate-100 disabled:opacity-60"
              onClick={() => signOut.mutate()}
              disabled={signOut.isPending}
            >
              {m.auth.signOut}
            </button>
          </div>
        </div>
        {signOut.error ? (
          <div className="mx-auto max-w-6xl px-6 pb-3">
            <ErrorNote error={signOut.error} />
          </div>
        ) : null}
      </header>
      <main id="main" className="mx-auto max-w-6xl px-6 py-8">
        <Behind />
        {children}
      </main>
      </fieldset>
    </div>
  );
}
