"use client";

import { useRouter } from "next/navigation";
import { useEffect, type ReactNode } from "react";

import { ErrorNote } from "@/components/error-note";
import { EventsProvider } from "@/components/events-provider";
import { useSession } from "@/components/session";
import { Shell } from "@/components/shell";
import { m } from "@/lib/messages";

// The pages of the console proper: they need a session. Who has none is
// sent to sign in. This is where the person is sent, not what keeps the
// data: every call is refused by the server without a session.
export default function ConsoleLayout({ children }: { children: ReactNode }) {
  const session = useSession();
  const router = useRouter();
  const signedOut = session.data === null;
  useEffect(() => {
    if (signedOut) router.replace("/login");
  }, [signedOut, router]);

  if (session.data) {
    return (
      // Another person, or another tenant, is another console: nothing
      // that the one before had on its pages (a list, an enrollment code
      // that was made, what was typed) is carried over.
      <EventsProvider key={`${session.data.user.id}:${session.data.tenant.id}`} tenantId={session.data.tenant.id}>
        <Shell session={session.data}>{children}</Shell>
      </EventsProvider>
    );
  }
  return (
    <main className="mx-auto max-w-md px-6 py-16 text-slate-700">
      {session.isError ? (
        <div className="flex flex-col gap-3">
          <ErrorNote error={session.error} />
          <button type="button" className="self-start rounded border border-slate-300 px-3 py-1.5 text-sm" onClick={() => void session.refetch()}>
            {m.common.retry}
          </button>
        </div>
      ) : (
        <p role="status">{m.common.loading}</p>
      )}
    </main>
  );
}
