const dateTime = new Intl.DateTimeFormat("ko-KR", { dateStyle: "medium", timeStyle: "medium" });
const date = new Intl.DateTimeFormat("ko-KR", { dateStyle: "medium" });

function parse(value: string | undefined): Date | null {
  if (!value) return null;
  const d = new Date(value);
  return Number.isNaN(d.getTime()) ? null : d;
}

export function formatDateTime(value: string | undefined): string {
  const d = parse(value);
  return d ? dateTime.format(d) : "";
}

export function formatDate(value: string | undefined): string {
  const d = parse(value);
  return d ? date.format(d) : "";
}
