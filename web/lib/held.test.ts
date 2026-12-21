import { describe, expect, it } from "vitest";

import { Held } from "./held";

describe("what the console holds", () => {
  it("is kept while the session is the same person's, whatever the tenant", () => {
    const held = new Held();
    // The first answer: nothing is held yet.
    expect(held.seen("u1")).toBe(false);
    expect(held.seen("u1")).toBe(false);
    expect(held.seen("u1")).toBe(false);
  });

  it("goes when the session ends", () => {
    const held = new Held();
    held.seen("u1");
    expect(held.seen(null)).toBe(true);
    // Nobody still: nothing more to take away.
    expect(held.seen(null)).toBe(false);
  });

  it("goes when the session is another person's, also when this tab never saw it end", () => {
    const held = new Held();
    held.seen("u1");
    expect(held.seen("u2")).toBe(true);
    expect(held.seen("u2")).toBe(false);
    expect(held.seen("u1")).toBe(true);
  });

  it("has nothing to take away when the first answer is that nobody is signed in", () => {
    const held = new Held();
    expect(held.seen(null)).toBe(false);
    // What was read on the pages without a session, if anything, was not
    // read for this person.
    expect(held.seen("u1")).toBe(true);
  });
});
