import { describe, expect, it } from "vitest";

import { SessionDoubt, type Doubt } from "./doubt";

function harness(present = true) {
  const world = { present, pending: false };
  const did: string[] = [];
  const shown: Doubt[] = [];
  const doubt = new SessionDoubt({
    present: () => world.present,
    defer: () => did.push("defer"),
    show: (d) => shown.push(d),
    drop: (what) => did.push(`drop ${what}`),
    question: (fresh) => did.push(fresh ? "ask anew" : "ask"),
    pending: () => world.pending,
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
      // What was being read for the pages is given up too: it would be
      // read to its end, or taken up again, while the session is in doubt.
      expect(h.did).toEqual(["drop readings", "drop question", "defer"]);
    }
  });

  it("has a question that was on its way put again when the stream first begins, and asks nothing otherwise", () => {
    const h = harness();
    h.doubt.began();
    expect(h.did).toEqual([]);
    expect(h.doubt.mark()).toBe(0);
    h.world.pending = true;
    h.doubt.began();
    expect(h.did).toEqual(["ask anew"]);
    // What becomes of the question that was on its way no longer counts.
    expect(h.doubt.mark()).toBe(1);
    // Nobody there: the question is given up and waits.
    const a = harness(false);
    a.world.pending = true;
    a.doubt.began();
    expect(a.did).toEqual(["drop readings", "drop question", "defer"]);
    expect(a.shown).toEqual(["asking"]);
  });

  it("takes what this tab made of the session for the session, unless there was a reason to doubt since it set out to", () => {
    const h = harness();
    const sent = h.doubt.mark();
    expect(h.doubt.changed(sent)).toBe(true);
    expect(h.did).toEqual([]);
    expect(h.shown).toEqual([]);
    // Another tab changed the session while this tab's own change was
    // on its way: which was last is not known. The tab asks, as when it
    // is told.
    h.doubt.told();
    h.did.length = 0;
    expect(h.doubt.changed(sent)).toBe(false);
    expect(h.did).toEqual(["drop readings", "drop question", "ask anew"]);
    expect(h.doubt.sure()).toBe(false);
    // The same when the reason came from the stream, and the tab was not
    // in doubt for it.
    const w = harness();
    const before = w.doubt.mark();
    w.doubt.wonder(true);
    expect(w.doubt.sure()).toBe(true);
    expect(w.doubt.changed(before)).toBe(false);
    expect(w.shown).toEqual(["asking"]);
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

  it("tells whoever waits how the doubt ended: by the answer to the last reason, not by one before it", async () => {
    const h = harness();
    expect(await h.doubt.settled()).toBe(true);
    h.doubt.told();
    const heard: boolean[] = [];
    void h.doubt.settled().then((answered) => heard.push(answered));
    const first = h.doubt.mark();
    // Another reason comes before the first question is answered: its
    // answer is not the one waited for.
    h.doubt.told();
    h.doubt.answered(first);
    await Promise.resolve();
    expect(heard).toEqual([]);
    h.doubt.answered(h.doubt.mark());
    await Promise.resolve();
    expect(heard).toEqual([true]);
    // Told once.
    h.doubt.told();
    h.doubt.answered(h.doubt.mark());
    await Promise.resolve();
    expect(heard).toEqual([true]);
  });

  it("tells whoever waits that no answer came, and waits on while the question is put again", async () => {
    const h = harness();
    h.doubt.told();
    const heard: boolean[] = [];
    void h.doubt.settled().then((answered) => heard.push(answered));
    h.doubt.asking(h.doubt.mark());
    await Promise.resolve();
    expect(heard).toEqual([]);
    h.doubt.failed(h.doubt.mark());
    await Promise.resolve();
    expect(heard).toEqual([false]);
    // Asked again after the failure: whoever waits from now on hears of
    // that question.
    const later: boolean[] = [];
    void h.doubt.settled().then((answered) => later.push(answered));
    h.doubt.returned();
    h.doubt.asking(h.doubt.mark());
    await Promise.resolve();
    expect(later).toEqual([]);
    h.doubt.answered(h.doubt.mark());
    await Promise.resolve();
    expect(later).toEqual([true]);
  });

  it("keeps whoever waits waiting while nobody is at the tab", async () => {
    const h = harness(false);
    h.doubt.told();
    const heard: boolean[] = [];
    void h.doubt.settled().then((answered) => heard.push(answered));
    await Promise.resolve();
    expect(heard).toEqual([]);
    expect(h.did).toEqual(["drop readings", "drop question", "defer"]);
    h.world.present = true;
    h.doubt.returned();
    h.doubt.answered(h.doubt.mark());
    await Promise.resolve();
    expect(heard).toEqual([true]);
  });
});
