"use client";

import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useLayoutEffect, useRef, useState, type FormEvent } from "react";

import { useDoubt, useSessionWatch } from "@/app/providers";
import { fieldClass, labelClass, primaryButton } from "@/components/auth-frame";
import { ErrorNote } from "@/components/error-note";
import { formatDate, formatDateTime } from "@/components/format";
import { useSession } from "@/components/session";
import { mayRevoke, presenceOf, useWorkers } from "@/components/workers";
import { api, newKey, type EnrollmentCode, type Session, type Worker, type WorkerConfigState } from "@/lib/api";
import { m } from "@/lib/messages";

const badge: Record<string, string> = {
  connected: "bg-emerald-100 text-emerald-900",
  offline: "bg-amber-100 text-amber-900",
  never: "bg-slate-100 text-slate-800",
  revoked: "bg-slate-200 text-slate-700",
};
const presenceLabel: Record<string, string> = {
  connected: m.workers.connected,
  offline: m.workers.offline,
  never: m.workers.never,
  revoked: m.workers.revoked,
};

function ConfigCell({ states }: { states: WorkerConfigState[] }) {
  if (states.length === 0) return <span className="text-slate-600">{m.workers.configNone}</span>;
  return (
    <ul className="flex flex-col gap-1">
      {states.map((s) => (
        <li key={s.scopeId}>
          <span className="text-slate-600">{s.kind === "tenant" ? m.workers.scopeTenant : m.workers.scopeUser}: </span>
          {s.status === "failed" ? (
            <span className="text-red-800">
              {m.workers.configFailed}
              {s.reasonCode ? ` (${s.reasonCode})` : ""}
            </span>
          ) : (
            <span>
              {m.workers.configApplied}
              {s.appliedSeq ? ` #${s.appliedSeq}` : ""}
            </span>
          )}
          {s.conflictCount > 0 ? <span className="text-red-800"> · {m.workers.conflicts} {s.conflictCount}</span> : null}
          {s.unsyncedCount > 0 ? <span className="text-amber-800"> · {m.workers.unsynced} {s.unsyncedCount}</span> : null}
        </li>
      ))}
    </ul>
  );
}

// One intent to revoke: the Worker and the key every sending of it carries.
interface Revocation {
  worker: Worker;
  key: string;
}

// The dialog a revocation is confirmed in. onClose puts it away: with a
// key, only if it is still open for that revocation (an answer that
// comes late does not put away the dialog of another).
function RevokeDialog({ target, session, onClose }: { target: Revocation | null; session: Session; onClose: (key?: string) => void }) {
  const ref = useRef<HTMLDialogElement>(null);
  const client = useQueryClient();
  const watch = useSessionWatch();
  // The revocations that failed. One is said in the dialog while the
  // dialog is open for it, and on the page otherwise: the dialog may be
  // gone when the answer comes (the session came into doubt, Esc), or be
  // open for another Worker. Which of the two is decided when the page
  // is drawn, from what is open then. One stays until the person puts
  // it away, or sends that revocation again.
  const [failed, setFailed] = useState<{ key: string; name: string; error: unknown }[]>([]);
  const forget = (key: string) => setFailed((all) => all.filter((f) => f.key !== key));
  const revoke = useMutation({
    mutationFn: (r: Revocation) => api.revokeWorker(r.worker.id, r.key),
    onMutate: (r) => forget(r.key),
    onSuccess: (_done, r) => {
      // While the session is in doubt the list is not read (it is read
      // when the doubt is over, components/events-provider.tsx).
      void client.invalidateQueries({ queryKey: ["workers", session.tenant.id], refetchType: watch.sure() ? "active" : "none" });
      onClose(r.key);
    },
    onError: (error, r) => setFailed((all) => [...all.filter((f) => f.key !== r.key), { key: r.key, name: r.worker.name, error }]),
  });
  const { reset } = revoke;
  // Before anything else of the browser has its turn: the dialog is open
  // exactly while there is something to confirm.
  useLayoutEffect(() => {
    const dialog = ref.current;
    if (!dialog) return;
    if (target && !dialog.open) {
      reset();
      dialog.showModal();
    }
    if (!target && dialog.open) dialog.close();
  }, [target, reset]);
  // The person puts the dialog away (Cancel, Esc): what it said of a
  // failure they have seen.
  const dismiss = () => {
    if (target) forget(target.key);
    onClose();
  };
  const here = failed.find((f) => f.key === target?.key);
  return (
    <>
    {failed
      .filter((f) => f !== here)
      .map((f) => (
        <div key={f.key} className="mt-6" data-testid="revoke-failed">
          <p className="text-sm font-medium text-slate-900">
            {m.workers.revokeFailed}: {f.name}
          </p>
          <div className="mt-2">
            <ErrorNote error={f.error} />
          </div>
          <button type="button" className="mt-2 rounded border border-slate-300 px-3 py-1 text-sm" onClick={() => forget(f.key)}>
            {m.common.close}
          </button>
        </div>
      ))}
    <dialog
      ref={ref}
      aria-labelledby="revoke-title"
      onCancel={dismiss}
      onClose={() => {
        // The browser says later that the dialog was closed. If it is
        // open by then, it is open for another revocation: that one is
        // not put away for this.
        if (!ref.current?.open) onClose();
      }}
      className="m-auto w-full max-w-md rounded-lg border border-slate-200 p-6 shadow-lg backdrop:bg-slate-900/40"
    >
      <h2 id="revoke-title" className="text-lg font-semibold">
        {m.workers.revokeTitle}: {target?.worker.name}
      </h2>
      <p className="mt-3 text-sm text-slate-700">{m.workers.revokeBody}</p>
      <div className="mt-3">
        <ErrorNote error={here?.error} />
      </div>
      <div className="mt-5 flex justify-end gap-2">
        <button type="button" className="rounded border border-slate-300 px-3 py-1.5 text-sm" onClick={dismiss} disabled={revoke.isPending}>
          {m.common.cancel}
        </button>
        <button
          type="button"
          className="rounded bg-red-700 px-3 py-1.5 text-sm font-medium text-white hover:bg-red-800 disabled:opacity-60"
          onClick={() => target && revoke.mutate(target)}
          disabled={revoke.isPending}
        >
          {revoke.isPending ? m.workers.revoking : m.workers.revokeConfirm}
        </button>
      </div>
    </dialog>
    </>
  );
}

function WorkerTable({ workers, session, onRevoke }: { workers: Worker[]; session: Session; onRevoke: (w: Worker) => void }) {
  // A narrow screen scrolls the table sideways instead of breaking words.
  const th = "whitespace-nowrap px-3 py-2 text-left text-xs font-semibold text-slate-600";
  const td = "whitespace-nowrap px-3 py-3 align-top text-sm";
  return (
    <div className="overflow-x-auto rounded-lg border border-slate-200 bg-white shadow-sm">
      <table className="w-full border-collapse" data-testid="workers">
        <caption className="sr-only">{m.workers.title}</caption>
        <thead className="border-b border-slate-200 bg-slate-50">
          <tr>
            <th scope="col" className={th}>{m.workers.name}</th>
            <th scope="col" className={th}>{m.workers.state}</th>
            <th scope="col" className={th}>{m.workers.lastSeen}</th>
            <th scope="col" className={th}>{m.workers.version}</th>
            <th scope="col" className={th}>{m.workers.certExpires}</th>
            <th scope="col" className={th}>{m.workers.config}</th>
            <th scope="col" className={th}>{m.workers.actions}</th>
          </tr>
        </thead>
        <tbody className="divide-y divide-slate-100">
          {workers.map((w) => {
            const presence = presenceOf(w);
            return (
              <tr key={w.id} data-testid="worker" data-name={w.name} data-presence={presence}>
                <th scope="row" className={`${td} text-left font-medium`}>
                  {w.name}
                  {w.ownerUserId === session.user.id ? <span className="ml-2 text-xs font-normal text-slate-600">{m.workers.mine}</span> : null}
                </th>
                <td className={td}>
                  <span className={`rounded px-2 py-0.5 text-xs font-medium ${badge[presence]}`}>{presenceLabel[presence]}</span>
                </td>
                <td className={`${td} tabular-nums`}>{formatDateTime(w.lastSeenAt) || "-"}</td>
                <td className={td}>
                  {w.workerVersion || "-"}
                  {w.osArch ? <span className="block text-xs text-slate-600">{w.osArch}</span> : null}
                </td>
                <td className={`${td} tabular-nums`}>{formatDate(w.certExpiresAt) || "-"}</td>
                <td className={td}>{w.status === "active" ? <ConfigCell states={w.config ?? []} /> : "-"}</td>
                <td className={td}>
                  {mayRevoke(w, session) ? (
                    <button
                      type="button"
                      className="rounded border border-red-300 px-2 py-1 text-xs font-medium text-red-800 hover:bg-red-50"
                      onClick={() => onRevoke(w)}
                      aria-label={`${m.workers.revoke}: ${w.name}`}
                    >
                      {m.workers.revoke}
                    </button>
                  ) : null}
                </td>
              </tr>
            );
          })}
        </tbody>
      </table>
    </div>
  );
}

function Copy({ text }: { text: string }) {
  const [copied, setCopied] = useState(false);
  if (typeof navigator === "undefined" || !navigator.clipboard) return null;
  return (
    <button
      type="button"
      className="shrink-0 whitespace-nowrap rounded border border-slate-300 px-2 py-1 text-xs"
      onClick={() => void navigator.clipboard.writeText(text).then(() => setCopied(true), () => setCopied(false))}
    >
      {copied ? m.common.copied : m.common.copy}
    </button>
  );
}

function CodePanel({ issued, onDone }: { issued: EnrollmentCode; onDone: () => void }) {
  const command =
    `AEOS_ENROLLMENT_CODE='${issued.code}' aeos-worker enroll --server <gateway 주소>` +
    (issued.serverFingerprint ? ` --server-fingerprint ${issued.serverFingerprint}` : "");
  return (
    <div className="mt-4 rounded border border-amber-300 bg-amber-50 p-4" data-testid="enrollment-code">
      <h3 className="text-sm font-semibold">{m.workers.codeTitle}</h3>
      <p className="mt-1 text-sm text-slate-800">{m.workers.codeLead}</p>
      <dl className="mt-3 flex flex-col gap-3 text-sm">
        <div>
          <dt className="text-xs font-medium text-slate-600">{m.workers.codeTitle}</dt>
          <dd className="mt-1 flex items-center gap-2">
            <code className="break-all rounded bg-white px-2 py-1" data-testid="code">{issued.code}</code>
            <Copy text={issued.code} />
          </dd>
        </div>
        <div>
          <dt className="text-xs font-medium text-slate-600">{m.workers.codeExpires}</dt>
          <dd className="mt-1 tabular-nums">{formatDateTime(issued.expiresAt)}</dd>
        </div>
        {issued.serverFingerprint ? (
          <div>
            <dt className="text-xs font-medium text-slate-600">{m.workers.fingerprint}</dt>
            <dd className="mt-1">
              <code className="break-all rounded bg-white px-2 py-1" data-testid="fingerprint">{issued.serverFingerprint}</code>
            </dd>
          </div>
        ) : null}
        <div>
          <dt className="text-xs font-medium text-slate-600">{m.workers.command}</dt>
          <dd className="mt-1 flex items-start gap-2">
            <code className="break-all rounded bg-white px-2 py-1">{command}</code>
            <Copy text={command} />
          </dd>
          <dd className="mt-1 text-xs text-slate-600">{m.workers.commandNote}</dd>
        </div>
      </dl>
      <button type="button" className="mt-4 rounded border border-slate-300 bg-white px-3 py-1.5 text-sm" onClick={onDone}>
        {m.workers.codeDone}
      </button>
    </div>
  );
}

function Enroll() {
  // The code is kept in this component's memory only, until the person
  // says they are done with it or leaves the page.
  const create = useMutation({ mutationFn: (name: string) => api.createEnrollmentCode(name) });
  const submit = (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    const name = String(new FormData(e.currentTarget).get("name") ?? "").trim();
    if (name) create.mutate(name);
  };
  return (
    <section aria-labelledby="enroll" className="mt-8 rounded-lg border border-slate-200 bg-white p-5 shadow-sm">
      <h2 id="enroll" className="text-base font-semibold">
        {m.workers.enrollTitle}
      </h2>
      <p className="mt-1 text-sm text-slate-600">{m.workers.enrollLead}</p>
      <form method="post" onSubmit={submit} className="mt-4 flex flex-wrap items-end gap-3">
        <div className="min-w-64 flex-1">
          <label htmlFor="worker-name" className={labelClass}>
            {m.workers.enrollName}
          </label>
          <input id="worker-name" name="name" className={fieldClass} maxLength={100} autoComplete="off" aria-describedby="worker-name-hint" required />
          <p id="worker-name-hint" className="mt-1 text-xs text-slate-600">
            {m.workers.enrollNameHint}
          </p>
        </div>
        <button type="submit" className={`${primaryButton} mb-6`} disabled={create.isPending}>
          {create.isPending ? m.workers.enrollCreating : m.workers.enrollCreate}
        </button>
      </form>
      <ErrorNote error={create.error} known={{ too_many_enrollment_codes: m.workers.tooManyCodes }} />
      {create.data ? <CodePanel issued={create.data} onDone={() => create.reset()} /> : null}
    </section>
  );
}

function Workers({ session }: { session: Session }) {
  const workers = useWorkers(session);
  const [target, setTarget] = useState<Revocation | null>(null);
  const unsure = useDoubt() !== "none";
  // A revocation that was being confirmed is put away when the session
  // comes into doubt, and for good: it was for a Worker of the session
  // that was, and the open dialog would stand in front of everything
  // else. It does not come back when the doubt is over.
  if (unsure && target) setTarget(null);
  const list = workers.data?.items ?? [];
  return (
    <>
      <h1 className="text-2xl font-semibold">{m.workers.title}</h1>
      <p className="mt-1 text-sm text-slate-600">{m.workers.lead}</p>
      <div className="mt-4">
        <ErrorNote error={workers.error} />
      </div>
      <div className="mt-6">
        {workers.isPending ? (
          <p role="status" className="text-sm text-slate-700">
            {m.common.loading}
          </p>
        ) : !workers.data ? null : list.length === 0 ? (
          <p className="rounded-lg border border-dashed border-slate-300 bg-white p-6 text-sm text-slate-700" data-testid="no-workers">
            {m.workers.empty}
          </p>
        ) : (
          <WorkerTable workers={list} session={session} onRevoke={(worker) => setTarget({ worker, key: newKey() })} />
        )}
        {workers.data?.more ? (
          <p role="status" className="mt-3 text-sm text-slate-700" data-testid="more-workers">
            {m.workers.more}
          </p>
        ) : null}
      </div>
      <Enroll />
      <RevokeDialog
        target={target}
        session={session}
        onClose={(key) => setTarget((open) => (key === undefined || open?.key === key ? null : open))}
      />
    </>
  );
}

export default function WorkersPage() {
  const session = useSession();
  return session.data ? <Workers session={session.data} /> : null;
}
