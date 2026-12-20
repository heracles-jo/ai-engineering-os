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
    h.doubt.asking(h.doubt.mark());
    expect(h.shown).toEqual(["asking"]);
    h.doubt.answered(h.doubt.mark());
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
    h.doubt.answered(h.doubt.mark());
    expect(h.shown).toEqual(["asking", "none"]);
  });

  it("stays in doubt when the question gets no answer, and says so", () => {
    const h = harness();
    h.doubt.told();
    h.doubt.failed(h.doubt.mark());
    expect(h.shown).toEqual(["asking", "failed"]);
    expect(h.doubt.sure()).toBe(false);
    // Asked again.
    h.doubt.returned();
    h.doubt.asking(h.doubt.mark());
    expect(h.shown).toEqual(["asking", "failed", "asking"]);
    h.doubt.answered(h.doubt.mark());
    expect(h.shown.at(-1)).toBe("none");
    expect(h.doubt.sure()).toBe(true);
  });

  it("is asked about, with no doubt, when the stream gives a reason and somebody is there", () => {
    const h = harness();
    h.doubt.wonder(false);
    h.doubt.wonder(false);
    // An answer on its way is good enough: a burst of reasons is not a
    // burst of questions cutting each other short.
    expect(h.did).toEqual(["ask", "ask"]);
    // Unless the reason is one that a question put before it cannot
    // answer.
    h.doubt.wonder(true);
    expect(h.did.at(-1)).toBe("ask anew");
    expect(h.shown).toEqual([]);
    // A question that fails then does not lock a console that was not in
    // doubt, and an answer shows nothing new.
    h.doubt.failed(h.doubt.mark());
    h.doubt.answered(h.doubt.mark());
    expect(h.shown).toEqual([]);
  });

  it("is in doubt, and not asked about, when the stream gives a reason and nobody is there", () => {
    for (const anew of [false, true]) {
      const h = harness(false);
      h.doubt.wonder(anew);
      expect(h.shown).toEqual(["asking"]);
      expect(h.did).toEqual(["drop question", "defer"]);
    }
  });

  it("is not answered by what became of a question before there was the reason to doubt", () => {
    // An answer was given; before this tab hears of it, another tab says
    // that the session changed.
    const h = harness();
    const before = h.doubt.mark();
    h.doubt.told();
    h.doubt.answered(before);
    expect(h.doubt.sure()).toBe(false);
    h.doubt.failed(before);
    expect(h.shown).toEqual(["asking"]);
    h.doubt.answered(h.doubt.mark());
    expect(h.doubt.sure()).toBe(true);

    // The same for a reason the stream gives, somebody there or not.
    for (const present of [true, false]) {
      const w = harness(present);
      w.doubt.told();
      w.doubt.failed(w.doubt.mark());
      expect(w.shown).toEqual(["asking", "failed"]);
      const earlier = w.doubt.mark();
      w.doubt.wonder(false);
      w.doubt.asking(earlier);
      w.doubt.answered(earlier);
      expect(w.shown.at(-1), `${present}`).toBe(present ? "failed" : "asking");
      expect(w.doubt.sure(), `${present}`).toBe(false);
      w.doubt.answered(w.doubt.mark());
      expect(w.doubt.sure(), `${present}`).toBe(true);
    }
  });
});
