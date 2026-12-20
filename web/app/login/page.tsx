"use client";

import { useMutation, useQueryClient } from "@tanstack/react-query";
import Link from "next/link";
import { useRouter } from "next/navigation";
import type { FormEvent } from "react";

import { useSessionWatch, useTabs } from "@/app/providers";
import { AuthFrame, fieldClass, labelClass, primaryButton } from "@/components/auth-frame";
import { ErrorNote } from "@/components/error-note";
import { setSession } from "@/components/session";
import { api } from "@/lib/api";
import { m } from "@/lib/messages";

export default function LoginPage() {
  const client = useQueryClient();
  const router = useRouter();
  const tabs = useTabs();
  const watch = useSessionWatch();
  const signIn = useMutation({
    mutationFn: async (input: { loginName: string; passphrase: string }) => {
      const at = watch.mark();
      return { at, session: await api.signIn(input.loginName, input.passphrase) };
    },
    onSuccess: async ({ at, session }) => {
      // Signed in: unless another tab has changed the session meanwhile
      // and it is not so any longer.
      if (await setSession(client, tabs, watch, at, session)) router.replace("/overview");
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
