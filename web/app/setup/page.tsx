"use client";

import { useMutation, useQueryClient } from "@tanstack/react-query";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useState, type FormEvent } from "react";

import { useSessionWatch, useTabs } from "@/app/providers";
import { AuthFrame, fieldClass, labelClass, primaryButton } from "@/components/auth-frame";
import { ErrorNote } from "@/components/error-note";
import { setSession } from "@/components/session";
import { api, type Session } from "@/lib/api";
import { m } from "@/lib/messages";

export default function SetupPage() {
  const client = useQueryClient();
  const router = useRouter();
  const tabs = useTabs();
  const watch = useSessionWatch();
  const [problem, setProblem] = useState("");
  const setup = useMutation({
    // What it ends with is the session there is then: null if another
    // tab has changed it meanwhile and it is not there any longer (the
    // account is made all the same).
    mutationFn: async (input: Parameters<typeof api.setup>[0]) => {
      const at = watch.mark();
      let session: Session;
      try {
        session = await api.setup(input);
      } finally {
        // The call has its answer. What was typed is not kept by this
        // mutation after that: it may wait for the session a long time
        // (for somebody to be back at the tab).
        input.code = "";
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
    const passphrase = String(form.get("passphrase") ?? "");
    // The server decides what a passphrase may be. These two are said
    // here because the server cannot know the second field.
    if (passphrase.length < 12) return setProblem(m.auth.passphraseTooShort);
    if (passphrase !== String(form.get("passphraseAgain") ?? "")) return setProblem(m.auth.passphraseMismatch);
    setProblem("");
    setup.mutate({
      code: String(form.get("code") ?? ""),
      loginName: String(form.get("loginName") ?? ""),
      displayName: String(form.get("displayName") ?? ""),
      passphrase,
    });
  };
  return (
    <AuthFrame title={m.auth.setupTitle}>
      <p className="text-sm text-slate-700">{m.auth.setupLead}</p>
      <form method="post" onSubmit={submit} className="mt-4 flex flex-col gap-4">
        <div>
          <label htmlFor="code" className={labelClass}>
            {m.auth.setupCode}
          </label>
          <input id="code" name="code" className={fieldClass} autoComplete="off" autoCapitalize="none" spellCheck={false} maxLength={64} required />
        </div>
        <div>
          <label htmlFor="loginName" className={labelClass}>
            {m.auth.loginName}
          </label>
          <input id="loginName" name="loginName" className={fieldClass} autoComplete="username" autoCapitalize="none" spellCheck={false} maxLength={63} required />
        </div>
        <div>
          <label htmlFor="displayName" className={labelClass}>
            {m.auth.displayName}
          </label>
          <input id="displayName" name="displayName" className={fieldClass} autoComplete="name" maxLength={200} required />
        </div>
        <div>
          <label htmlFor="passphrase" className={labelClass}>
            {m.auth.passphrase}
          </label>
          <input id="passphrase" name="passphrase" type="password" className={fieldClass} autoComplete="new-password" maxLength={256} aria-describedby="passphrase-hint" required />
          <p id="passphrase-hint" className="mt-1 text-xs text-slate-600">
            {m.auth.passphraseHint}
          </p>
        </div>
        <div>
          <label htmlFor="passphraseAgain" className={labelClass}>
            {m.auth.passphraseAgain}
          </label>
          <input id="passphraseAgain" name="passphraseAgain" type="password" className={fieldClass} autoComplete="new-password" maxLength={256} required />
        </div>
        {problem ? (
          <p role="alert" className="rounded border border-red-300 bg-red-50 px-3 py-2 text-sm text-red-900">
            {problem}
          </p>
        ) : (
          <ErrorNote error={setup.error} known={{ invalid_setup_code: m.auth.invalidSetupCode }} />
        )}
        {setup.isSuccess && setup.data === null ? (
          <p role="alert" className="rounded border border-amber-300 bg-amber-50 px-3 py-2 text-sm text-amber-900">
            {m.auth.overtakenSetup}
          </p>
        ) : null}
        <button type="submit" className={primaryButton} disabled={setup.isPending}>
          {setup.isPending ? m.auth.creating : m.auth.createAccount}
        </button>
      </form>
      <p className="mt-6 text-sm">
        <Link href="/login" className="text-blue-700 underline">
          {m.auth.toLogin}
        </Link>
      </p>
    </AuthFrame>
  );
}
