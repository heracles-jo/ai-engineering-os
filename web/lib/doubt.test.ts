import { describe, expect, it } from "vitest";

import { SessionDoubt, type Doubt } from "./doubt";

function harness(present = true) {
  const world = { present };
  const did: string[] = [];
  const shown: Doubt[] = [];
  const doubt = new SessionDoubt({
    present: () => world.present,
    defer: () => did.push("defer"),
    show: (d) => shown.push(d),
    drop: (what) => did.push(`drop ${what}`),
    question: (fresh) => did.push(fresh ? "ask anew" : "ask"),
  });
  return { world, did, shown, doubt };
}

describe("a session that may have changed", () => {
  it("is in doubt from the moment another tab says so until it has answered", () => {
    const h = harness();
    expect(h.doubt.sure()).toBe(true);
    h.doubt.told();
    expect(h.doubt.sure()).toBe(false);
    expect(h.shown).toEqual(["asking"]);
    // What was under way is given up before the session is asked about
    // anew: an answer already on its way was to the cookie that is gone.
    expect(h.did).toEqual(["drop readings", "drop question", "ask anew"]);
    h.doubt.asking();
    expect(h.shown).toEqual(["asking"]);
    h.doubt.answered();
    expect(h.shown).toEqual(["asking", "none"]);
  });

  it("is not asked about for a tab nobody is at, which stays in doubt until somebody is back", () => {
    const h = harness(false);
    h.doubt.told();
    expect(h.shown).toEqual(["asking"]);
    expect(h.did).toEqual(["drop readings", "drop question", "defer"]);
    // Told again: still nothing is asked.
    h.doubt.told();
    expect(h.did.filter((d) => d.startsWith("ask"))).toEqual([]);
    h.world.present = true;
    h.doubt.returned();
    expect(h.did.at(-1)).toBe("ask anew");
    expect(h.shown).toEqual(["asking"]);
    h.doubt.answered();
    expect(h.shown).toEqual(["asking", "none"]);
  });

  it("stays in doubt when the question gets no answer, and says so", () => {
    const h = harness();
    h.doubt.told();
    h.doubt.failed();
    expect(h.shown).toEqual(["asking", "failed"]);
    expect(h.doubt.sure()).toBe(false);
    // Asked again.
    h.doubt.returned();
    h.doubt.asking();
    expect(h.shown).toEqual(["asking", "failed", "asking"]);
    h.doubt.answered();
    expect(h.shown.at(-1)).toBe("none");
    expect(h.doubt.sure()).toBe(true);
  });

  it("is asked about, with no doubt, when the stream gives a reason and somebody is there", () => {
    const h = harness();
    h.doubt.wonder();
    h.doubt.wonder();
    // An answer on its way is good enough: a burst of reasons is not a
    // burst of questions cutting each other short.
    expect(h.did).toEqual(["ask", "ask"]);
    expect(h.shown).toEqual([]);
    // A question that fails then does not lock a console that was not in
    // doubt, and an answer shows nothing new.
    h.doubt.failed();
    h.doubt.answered();
    expect(h.shown).toEqual([]);
  });

  it("is in doubt, and not asked about, when the stream gives a reason and nobody is there", () => {
    const h = harness(false);
    h.doubt.wonder();
    expect(h.shown).toEqual(["asking"]);
    expect(h.did).toEqual(["drop question", "defer"]);
  });
});
