"use client";

import { useMutation, useQueryClient } from "@tanstack/react-query";
import Link from "next/link";
import { useRouter } from "next/navigation";
import type { FormEvent } from "react";

import { useSessionWatch, useTabs } from "@/app/providers";
import { AuthFrame, fieldClass, labelClass, primaryButton } from "@/components/auth-frame";
import { ErrorNote } from "@/components/error-note";
import { setSession } from "@/components/session";
import { api, type Session } from "@/lib/api";
import { m } from "@/lib/messages";

export default function LoginPage() {
  const client = useQueryClient();
  const router = useRouter();
  const tabs = useTabs();
  const watch = useSessionWatch();
  const signIn = useMutation({
    // What it ends with is the session there is then: null if another
    // tab has changed it meanwhile and it is not there any longer.
    mutationFn: async (input: { loginName: string; passphrase: string }) => {
      const at = watch.mark();
      let session: Session;
      try {
        session = await api.signIn(input.loginName, input.passphrase);
      } finally {
        // The call has its answer. What was typed is not kept by this
        // mutation after that: it may wait for the session a long time
        // (for somebody to be back at the tab).
        input.passphrase = "";
      }
      return setSession(client, tabs, watch, at, session);
    },
    onSuccess: (session) => {
      if (session) router.replace("/overview");
    },
  });
  const submit = (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    const form = new FormData(e.currentTarget);
    signIn.mutate({ loginName: String(form.get("loginName") ?? ""), passphrase: String(form.get("passphrase") ?? "") });
  };
  return (
    <AuthFrame title={m.auth.loginTitle}>
      <form method="post" onSubmit={submit} className="flex flex-col gap-4">
        <div>
          <label htmlFor="loginName" className={labelClass}>
            {m.auth.loginName}
          </label>
          <input id="loginName" name="loginName" className={fieldClass} autoComplete="username" autoCapitalize="none" spellCheck={false} maxLength={63} required />
        </div>
        <div>
          <label htmlFor="passphrase" className={labelClass}>
            {m.auth.passphrase}
          </label>
          <input id="passphrase" name="passphrase" type="password" className={fieldClass} autoComplete="current-password" maxLength={1024} required />
        </div>
        <ErrorNote error={signIn.error} known={{ invalid_credentials: m.auth.invalidCredentials }} />
        {signIn.isSuccess && signIn.data === null ? (
          <p role="alert" className="rounded border border-amber-300 bg-amber-50 px-3 py-2 text-sm text-amber-900">
            {m.auth.overtaken}
          </p>
        ) : null}
        <button type="submit" className={primaryButton} disabled={signIn.isPending}>
          {signIn.isPending ? m.auth.signingIn : m.auth.signIn}
        </button>
      </form>
      <p className="mt-6 text-sm">
        <Link href="/setup" className="text-blue-700 underline">
          {m.auth.toSetup}
        </Link>
      </p>
    </AuthFrame>
  );
}
