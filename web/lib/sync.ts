import type { ConfigFile, ConfigRevision } from "./api";

export function changes(before: ConfigFile[], after: ConfigFile[]) {
  const left = new Map(before.map((f) => [f.path, f.sha256]));
  const right = new Map(after.map((f) => [f.path, f.sha256]));
  return [...new Set([...left.keys(), ...right.keys()])].sort().flatMap((path) => {
    const from = left.get(path);
    const to = right.get(path);
    const kind = !from ? "added" : !to ? "removed" : "changed";
    return from === to ? [] : [{ path, from, to, kind } as const];
  });
}

// A publication resets pagination. Retain explicit selections even if
// they fall outside the currently loaded pages.
export function selection(rows: ConfigRevision[], base?: ConfigRevision, compare?: ConfigRevision) {
  const choices = new Map(rows.map((r) => [r.id, r]));
  if (base) choices.set(base.id, base);
  if (compare) choices.set(compare.id, compare);
  return { choices, from: base ?? rows[1], to: compare ?? rows[0] };
}
