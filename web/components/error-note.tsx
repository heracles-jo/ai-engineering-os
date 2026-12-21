import { ApiError, isSessionMoved } from "@/lib/api";
import { m } from "@/lib/messages";

// describe turns an error into what the person is told. Texts for codes
// the console knows; the server's own message otherwise (it is written for
// people and holds no secrets).
export function describe(err: unknown, known: Record<string, string> = {}): string {
  if (!(err instanceof ApiError)) return m.errors.generic;
  if (known[err.code]) return known[err.code];
  if (isSessionMoved(err)) return m.errors.sessionMoved;
  if (err.status === 0) return m.errors.unreachable;
  if (err.status === 403) return m.errors.forbidden;
  if (err.status === 404) return m.errors.notFound;
  if (err.status === 429) return m.errors.tooMany;
  if (err.status >= 500) return m.errors.unavailable;
  if (err.status === 400) return `${m.errors.invalid} (${err.message})`;
  return err.message || m.errors.generic;
}

export function ErrorNote({ error, known }: { error: unknown; known?: Record<string, string> }) {
  if (!error) return null;
  const traceId = error instanceof ApiError ? error.traceId : "";
  return (
    <div role="alert" className="rounded border border-red-300 bg-red-50 px-3 py-2 text-sm text-red-900">
      <p>{describe(error, known)}</p>
      {traceId ? (
        <p className="mt-1 text-xs text-red-700">
          {m.common.traceId}: <code>{traceId}</code>
        </p>
      ) : null}
    </div>
  );
}
