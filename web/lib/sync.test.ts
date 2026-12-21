import { expect, it } from "vitest";

import { changes, selection } from "./sync";

it("orders additions, removals and edits by path and ignores unchanged files", () => {
  const file = (path: string, sha256 = "a") => ({ path, sha256 });
  expect(changes([file("z"), file("x"), file("a")], [file("b"), file("x"), file("z", "b")])).toEqual([
    { path: "a", kind: "removed", from: "a" },
    { path: "b", kind: "added", to: "a" },
    { path: "z", kind: "changed", from: "a", to: "b" },
  ]);
  expect(changes([], [])).toEqual([]);
});

it("retains explicit choices outside the first page when a new head arrives", () => {
  const revision = (seq: number) => ({ seq, id: String(seq), tenantId: "a", scopeId: "s", createdAt: "" });
  const rows = Array.from({ length: 30 }, (_, i) => revision(32 - i));
  const { from, to, choices } = selection(rows, revision(1));
  expect(from.seq).toBe(1);
  expect(to.seq).toBe(32);
  expect(choices.has("1")).toBe(true);
  expect(selection(rows, from, revision(2)).to.seq).toBe(2);
});
