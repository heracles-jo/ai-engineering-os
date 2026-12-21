"use client";

import Link from "next/link";

import { ErrorNote } from "@/components/error-note";
import { useLive, type ActivityItem } from "@/components/events-provider";
import { formatDateTime } from "@/components/format";
import { useSession } from "@/components/session";
import { useWorkers } from "@/components/workers";
import type { Session, Worker } from "@/lib/api";
import { m } from "@/lib/messages";

function Count({ label, value, testId }: { label: string; value: number; testId: string }) {
  return (
    <div>
      <dt className="text-xs font-medium text-slate-600">{label}</dt>
      <dd className="text-2xl font-semibold tabular-nums" data-testid={testId}>
        {value}
      </dd>
    </div>
  );
}

const card = "rounded-lg border border-slate-200 bg-white p-5 shadow-sm";

function WorkersCard({ workers }: { workers: Worker[] }) {
  const active = workers.filter((w) => w.status === "active");
  return (
    <section aria-labelledby="card-workers" className={card}>
      <h2 id="card-workers" className="text-base font-semibold">
        {m.overview.workers}
      </h2>
      {workers.length === 0 ? (
        <p className="mt-3 text-sm text-slate-700">{m.overview.noWorkers}</p>
      ) : (
        <dl className="mt-3 flex gap-8">
          <Count label={m.overview.connected} value={active.filter((w) => w.connected).length} testId="count-connected" />
          <Count label={m.overview.active} value={active.length} testId="count-active" />
          <Count label={m.overview.revoked} value={workers.length - active.length} testId="count-revoked" />
        </dl>
      )}
      <p className="mt-4 text-sm">
        <Link href="/workers" className="text-blue-700 underline">
          {m.overview.toWorkers}
        </Link>
      </p>
    </section>
  );
}

function ConfigCard({ workers }: { workers: Worker[] }) {
  const states = workers.filter((w) => w.status === "active").flatMap((w) => w.config ?? []);
  const failed = states.filter((s) => s.status === "failed").length;
  const conflicts = states.reduce((n, s) => n + s.conflictCount, 0);
  const unsynced = states.reduce((n, s) => n + s.unsyncedCount, 0);
  return (
    <section aria-labelledby="card-config" className={card}>
      <h2 id="card-config" className="text-base font-semibold">
        {m.overview.config}
      </h2>
      {states.length === 0 ? (
        <p className="mt-3 text-sm text-slate-700">{m.overview.configNone}</p>
      ) : failed + conflicts + unsynced === 0 ? (
        <p className="mt-3 text-sm text-slate-700">{m.overview.configOk}</p>
      ) : (
        <dl className="mt-3 flex gap-8">
          <Count label={m.overview.configFailed} value={failed} testId="count-config-failed" />
          <Count label={m.overview.configConflicts} value={conflicts} testId="count-config-conflicts" />
          <Count label={m.overview.configUnsynced} value={unsynced} testId="count-config-unsynced" />
        </dl>
      )}
    </section>
  );
}

function subject(item: Extract<ActivityItem, { kind: "event" }>, names: Map<string, string>): string {
  const id = item.event.data.workerId;
  if (typeof id !== "string") return "";
  return names.get(id) ?? id.slice(0, 8);
}

function Activity({ workers }: { workers: Worker[] }) {
  const { activity } = useLive();
  const names = new Map(workers.map((w) => [w.id, w.name]));
  return (
    <section aria-labelledby="activity" className={`${card} md:col-span-2`}>
      <h2 id="activity" className="text-base font-semibold">
        {m.overview.activity}
      </h2>
      <p className="mt-1 text-sm text-slate-600">{m.overview.activityLead}</p>
      {activity.length === 0 ? (
        <p className="mt-4 text-sm text-slate-700">{m.overview.activityEmpty}</p>
      ) : (
        <ol className="mt-4 flex flex-col divide-y divide-slate-100" data-testid="activity">
          {activity.map((item) =>
            item.kind === "event" ? (
              <li key={item.key} className="flex flex-wrap gap-x-4 py-2 text-sm" data-testid="activity-event" data-type={item.event.type} data-sequence={item.event.sequence}>
                <time dateTime={item.event.occurredAt} className="w-48 shrink-0 tabular-nums text-slate-600">
                  {formatDateTime(item.event.occurredAt)}
                </time>
                <span className="font-medium">{m.events[item.event.type] ?? item.event.type}</span>
                <span className="text-slate-700">{subject(item, names)}</span>
              </li>
            ) : (
              <li key={item.key} className="py-2 text-sm text-amber-800" data-testid={`activity-${item.kind}`}>
                {item.kind === "gap" ? m.overview.gap : m.overview.resync}
              </li>
            ),
          )}
        </ol>
      )}
    </section>
  );
}

function Overview({ session }: { session: Session }) {
  const workers = useWorkers(session);
  const list = workers.data?.items ?? [];
  return (
    <>
      <h1 className="text-2xl font-semibold">{m.overview.title}</h1>
      <p className="mt-1 text-sm text-slate-600">
        {session.tenant.name} · {m.tenantType[session.tenant.type] ?? session.tenant.type}
      </p>
      <div className="mt-4">
        <ErrorNote error={workers.error} />
      </div>
      {workers.isPending ? (
        <p role="status" className="mt-6 text-sm text-slate-700">
          {m.common.loading}
        </p>
      ) : workers.data ? (
        <div className="mt-6 grid gap-4 md:grid-cols-2">
          <WorkersCard workers={list} />
          <ConfigCard workers={list} />
          <Activity workers={list} />
        </div>
      ) : null}
      {workers.data?.more ? (
        <p role="status" className="mt-3 text-sm text-slate-700">
          {m.workers.more}
        </p>
      ) : null}
      <p className="mt-6 text-sm text-slate-600">{m.overview.later}</p>
    </>
  );
}

export default function OverviewPage() {
  const session = useSession();
  return session.data ? <Overview session={session.data} /> : null;
}
