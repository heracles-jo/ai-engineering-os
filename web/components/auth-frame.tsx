"use client";

import { useRouter } from "next/navigation";
import { useEffect, type ReactNode } from "react";

import { useSession } from "@/components/session";
import { m } from "@/lib/messages";

// The frame of the two pages without a session. Who has one is sent on.
export function AuthFrame({ title, children }: { title: string; children: ReactNode }) {
  const session = useSession();
  const router = useRouter();
  const signedIn = Boolean(session.data);
  useEffect(() => {
    if (signedIn) router.replace("/overview");
  }, [signedIn, router]);
  return (
    <div className="min-h-screen bg-slate-50 text-slate-900">
      <main className="mx-auto max-w-md px-6 py-16">
        <p className="text-sm font-medium text-slate-600">{m.product}</p>
        <h1 className="mt-1 text-2xl font-semibold">{title}</h1>
        <div className="mt-6 rounded-lg border border-slate-200 bg-white p-6 shadow-sm">{children}</div>
      </main>
    </div>
  );
}

export const fieldClass = "mt-1 w-full rounded border border-slate-300 px-3 py-2 text-sm";
export const labelClass = "block text-sm font-medium text-slate-800";
export const primaryButton =
  "rounded bg-slate-900 px-4 py-2 text-sm font-medium text-white hover:bg-slate-700 disabled:opacity-60";
