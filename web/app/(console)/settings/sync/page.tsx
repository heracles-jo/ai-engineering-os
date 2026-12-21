"use client";

import { useIsMutating, useInfiniteQuery, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useId, useLayoutEffect, useRef, useState } from "react";

import { useDoubt, useSessionWatch } from "@/app/providers";
import { fieldClass, primaryButton } from "@/components/auth-frame";
import { ErrorNote } from "@/components/error-note";
import { formatDateTime } from "@/components/format";
import { useSession } from "@/components/session";
import { useWorkers } from "@/components/workers";
import { api, newKey, type ConfigRevision, type ConfigScope, type Session } from "@/lib/api";
import { m } from "@/lib/messages";
import { changes, selection } from "@/lib/sync";

const text = m.sync;
const panel = "min-w-0 space-y-4 rounded-lg border border-slate-200 bg-white p-5 shadow-sm";
const scopeName = { user: m.workers.scopeUser, tenant: m.workers.scopeTenant };

function Hash({ label, value }: { label: string; value?: string }) {
  return <p className="mt-1 text-xs text-slate-600">{label} · <code className="break-all">{value || text.absent}</code></p>;
}

function Conflicts({ session, scope }: { session: Session; scope: ConfigScope }) {
  const workers = useWorkers(session);
  const reports = (workers.data?.items ?? []).filter((w) => w.status === "active").flatMap((w) =>
    (w.config ?? []).filter((state) => state.scopeId === scope.id).map((state) => ({ w, state })),
  );
  return (
    <section className={panel}>
      <h2 className="font-semibold">{text.worker}</h2>
      <ErrorNote error={workers.error} />
      {workers.isPending && <p>{m.common.loading}</p>}
      {workers.data?.more && <p>{m.workers.more}</p>}
      {workers.isSuccess && !reports.length && <p>{text.noReport}</p>}
      {reports.some(({ state }) => state.conflictCount > 0) && <p className="text-amber-900">{text.guide}</p>}
      {reports.map(({ w, state }) => (
        <article className="border-t border-slate-200 pt-3" key={w.id}>
          <h3 className="break-all font-medium">{w.name} · {m.workers.conflicts} {state.conflictCount}</h3>
          <p className="text-xs text-slate-600">{formatDateTime(state.reportedAt)}</p>
          {state.conflicts?.map((c) => (
            <div key={c.path} className="mt-3">
              <code className="break-all">{c.path}</code>
              <Hash label={text.base} value={c.baseSha256} />
              <Hash label={text.mine} value={c.mineSha256} />
              <Hash label={text.theirs} value={c.theirsSha256} />
            </div>
          ))}
          {(state.conflicts?.length ?? 0) < state.conflictCount && <p>{text.incomplete}</p>}
        </article>
      ))}
    </section>
  );
}

function useFiles(tenant: string, scope: string, revision: ConfigRevision) {
  const doubt = useDoubt();
  return useQuery({
    queryKey: ["files", tenant, scope, revision.id],
    queryFn: ({ signal }) => api.files(scope, revision.id, signal),
    enabled: doubt === "none",
    staleTime: Infinity,
  });
}

type Restore = { head: ConfigRevision; target: ConfigRevision; key: string };

function Confirm({ scope, head, target, restore }: RestoreProps) {
  const watch = useSessionWatch();
  const [mark, setMark] = useState<number>();
  const [expired, setExpired] = useState(false);
  // The button that had the keyboard is gone each time the question is
  // opened or put away. The keyboard goes with what the person did: to
  // the question (not to the button that confirms: a key held down would
  // press it), and back to the button that opens it. Not when this is
  // first drawn, and not when the restore is sent (History).
  const id = useId();
  const opener = useRef<HTMLButtonElement>(null);
  const question = useRef<HTMLDivElement>(null);
  const moved = useRef(false);
  useLayoutEffect(() => {
    if (!moved.current) return;
    moved.current = false;
    (mark === undefined ? opener : question).current?.focus();
  }, [mark]);
  if (mark === undefined) {
    return (
      <>
        {expired && <p role="alert">{text.expired}</p>}
        <button ref={opener} className={primaryButton} type="button" onClick={() => {
          moved.current = true;
          setExpired(false);
          setMark(watch.mark());
        }}>{text.rollback}</button>
      </>
    );
  }
  return (
    <div ref={question} tabIndex={-1} role="group" aria-labelledby={id} className="space-y-3 rounded border border-amber-300 bg-amber-50 p-4">
      <p id={id}>{text.confirm(scopeName[scope.kind], head.seq, target.seq)}</p>
      <button type="button" className={primaryButton} onClick={() => {
        setMark(undefined);
        if (watch.sure() && watch.mark() === mark) restore({ head, target, key: newKey() });
        else {
          moved.current = true;
          setExpired(true);
        }
      }}>{text.accept}</button>
      <button type="button" className="ml-4 underline" onClick={() => {
        moved.current = true;
        setMark(undefined);
      }}>{m.common.cancel}</button>
    </div>
  );
}

type RestoreProps = Omit<Restore, "key"> & { scope: ConfigScope; restore: (request: Restore) => void };

function Compare({ scope, from, to, restore, pending }: {
  scope: ConfigScope; from: ConfigRevision; to: ConfigRevision;
  restore: (request: Restore) => void; pending: boolean;
}) {
  const doubt = useDoubt();
  const left = useFiles(from.tenantId, scope.id, from);
  const right = useFiles(to.tenantId, scope.id, to);
  if (left.error || right.error) return <ErrorNote error={left.error ?? right.error} known={text.unreadable} />;
  if (!left.data || !right.data) return <p>{m.common.loading}</p>;
  const diff = changes(left.data.items, right.data.items);
  if (!diff.length) return <p>{text.same}</p>;
  return (
    <>
      <ul className="divide-y divide-slate-200">
        {diff.map((file) => (
          <li key={file.path} className="py-3">
            <span className="mr-2 rounded bg-slate-100 px-2 py-1 text-xs font-semibold">{text[file.kind]}</span>
            <code className="break-all">{file.path}</code>
            <Hash label={`#${from.seq}`} value={file.from} />
            <Hash label={`#${to.seq}`} value={file.to} />
          </li>
        ))}
      </ul>
      {!scope.canPublish ? <p>{text.readOnly}</p> : to.id !== scope.head?.id ? <p>{text.compareHead}</p> : (
        pending ? <p>{text.pending}</p> : doubt === "none" &&
          <Confirm key={from.id + to.id} scope={scope} head={to} target={from} restore={restore} />
      )}
    </>
  );
}

function History({ session, scope }: { session: Session; scope: ConfigScope }) {
  const client = useQueryClient();
  const watch = useSessionWatch();
  const doubt = useDoubt();
  const [base, setBase] = useState<ConfigRevision>();
  const [compare, setCompare] = useState<ConfigRevision>();
  const prefix = ["sync", session.tenant.id, session.user.id];
  const list = useInfiniteQuery({
    queryKey: [...prefix, scope.id, scope.head?.id],
    queryFn: ({ signal, pageParam }) => api.revisions(session.tenant.id, scope.id, pageParam, signal),
    initialPageParam: "",
    getNextPageParam: (page) => page.nextCursor,
    enabled: doubt === "none" && !!scope.head,
  });
  const rollback = useMutation({
    mutationKey: ["rollback"],
    mutationFn: ({ head, target, key }: Restore) => api.rollback(scope.id, head.id, target.id, key, session.user.id),
    onSettled: () => {
      void client.invalidateQueries({ queryKey: prefix, refetchType: watch.sure() ? "active" : "none" });
    },
  });
  // The question goes from the page when its restore is sent, and what
  // had the keyboard with it: the heading of this part takes it. What
  // became of the restore is said right under it.
  const heading = useRef<HTMLHeadingElement>(null);
  const send = (request: Restore) => {
    heading.current?.focus();
    rollback.mutate(request);
  };
  const rows = list.data?.pages.flatMap((page) => page.items) ?? [];
  const { choices, from, to } = selection(rows, base, compare);
  const options = [...choices.values()].map((r) => (
    <option key={r.id} value={r.id}>#{r.seq} · {formatDateTime(r.createdAt)}</option>
  ));
  return (
    <div className="min-w-0 space-y-5">
      <section className={panel}>
        <h2 className="font-semibold">{text.history}</h2>
        <ErrorNote error={list.error} />
        {!scope.head ? <p>{text.empty}</p> : list.isPending && <p>{m.common.loading}</p>}
        <ol className="max-h-60 divide-y divide-slate-100 overflow-auto">
          {rows.map((r) => (
            <li key={r.id} className="flex flex-wrap items-center gap-2 py-2">
              <strong>#{r.seq}</strong>
              <time className="text-slate-600" dateTime={r.createdAt}>{formatDateTime(r.createdAt)}</time>
              {r.id === scope.head?.id && <span className="rounded bg-emerald-100 px-2 text-emerald-900">{text.latest}</span>}
              {r.restoresSeq && <span>{text.restored} #{r.restoresSeq}</span>}
            </li>
          ))}
        </ol>
        {list.hasNextPage && (
          <button className="text-blue-700 underline" disabled={list.isFetching} onClick={() => void list.fetchNextPage()}>{text.older}</button>
        )}
      </section>
      <section className={panel}>
        <h2 ref={heading} tabIndex={-1} className="font-semibold">{text.diff}</h2>
        {rollback.data && <p role="status" className="text-emerald-900">{text.done(rollback.data.revision.seq)}</p>}
        <ErrorNote error={rollback.error} known={text.failures} />
        {choices.size === 1 && <p>{text.single}</p>}
        {from && to && (
          <>
            <p>{text.hint}</p>
            <div className="grid gap-3 sm:grid-cols-2">
              <label className="min-w-0">{text.from}
                <select className={fieldClass} value={from.id} onChange={(e) => setBase(choices.get(e.target.value))}>{options}</select>
              </label>
              <label className="min-w-0">{text.to}
                <select className={fieldClass} value={to.id} onChange={(e) => setCompare(choices.get(e.target.value))}>{options}</select>
              </label>
            </div>
            <Compare scope={scope} from={from} to={to} pending={rollback.isPending} restore={send} />
          </>
        )}
      </section>
    </div>
  );
}

function Sync({ session }: { session: Session }) {
  const [kind, setKind] = useState<ConfigScope["kind"]>("user");
  const doubt = useDoubt();
  const restoring = useIsMutating({ mutationKey: ["rollback"] }) > 0;
  const scopes = useQuery({
    queryKey: ["sync", session.tenant.id, session.user.id],
    queryFn: ({ signal }) => api.scopes(session, signal),
    enabled: doubt === "none",
  });
  const scope = scopes.data?.find((s) => s.kind === kind);
  return (
    <div className="space-y-5 text-sm">
      <h1 className="text-2xl font-semibold">{m.nav.sync}</h1>
      <ErrorNote error={scopes.error} />
      {scopes.isPending && <p>{m.common.loading}</p>}
      <div className="flex gap-2" role="group" aria-label={text.scope}>
        {scopes.data?.map((s) => (
          <button key={s.id} disabled={restoring} type="button" aria-pressed={s.kind === kind} onClick={() => setKind(s.kind)}
            className="rounded border border-slate-300 bg-white px-4 py-2 aria-pressed:bg-slate-900 aria-pressed:text-white">
            {scopeName[s.kind]}
          </button>
        ))}
      </div>
      {scope && !scopes.error && (
        <div className="grid items-start gap-5 lg:grid-cols-[3fr_2fr]">
          <History key={scope.id} session={session} scope={scope} />
          <Conflicts session={session} scope={scope} />
        </div>
      )}
    </div>
  );
}

export default function SyncPage() {
  const session = useSession();
  return session.data ? <Sync session={session.data} /> : null;
}
