"use client";

import { useRouter } from "next/navigation";
import { useEffect } from "react";

import { ErrorNote } from "@/components/error-note";
import { useSession } from "@/components/session";
import { m } from "@/lib/messages";

// "/" is not a page of its own: it sends the person to the overview, or to
// sign in.
export default function Home() {
  const session = useSession();
  const router = useRouter();
  const target = session.data === undefined ? null : session.data ? "/overview" : "/login";
  useEffect(() => {
    if (target) router.replace(target);
  }, [target, router]);
  return (
    <main className="mx-auto max-w-md px-6 py-16 text-slate-700">
      {session.isError ? <ErrorNote error={session.error} /> : <p role="status">{m.common.loading}</p>}
    </main>
  );
}
