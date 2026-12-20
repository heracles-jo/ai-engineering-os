import { describe, expect, it } from "vitest";

import { isInput, Presence, presentForMs } from "./presence";

function harness() {
  const world = { now: 1_000_000, visible: true };
  const presence = new Presence({ now: () => world.now, visible: () => world.visible });
  return { world, presence };
}

describe("presence", () => {
  it("holds for a while after the page is opened or something is done, and no longer", () => {
    const { world, presence } = harness();
    expect(presence.present()).toBe(true);
    world.now += presentForMs - 1;
    expect(presence.present()).toBe(true);
    world.now += 1;
    expect(presence.present()).toBe(false);
    presence.input();
    expect(presence.present()).toBe(true);
    world.now += presentForMs;
    expect(presence.present()).toBe(false);
  });

  it("is not there while the page is hidden, whatever was done", () => {
    const { world, presence } = harness();
    world.visible = false;
    expect(presence.present()).toBe(false);
    // What reaches a hidden page is not a person at it.
    world.now += presentForMs;
    presence.input();
    world.visible = true;
    expect(presence.present()).toBe(false);
  });

  it("calls back once when somebody returns to something deferred", () => {
    const { world, presence } = harness();
    let returned = 0;
    let inputs = 0;
    presence.onReturn(() => returned++);
    const off = presence.onInput(() => inputs++);
    presence.input();
    expect([returned, inputs]).toEqual([0, 1]);
    world.now += presentForMs;
    presence.defer();
    presence.defer();
    expect(returned).toBe(0);
    presence.input();
    presence.input();
    expect([returned, inputs]).toEqual([1, 3]);
    off();
    presence.defer();
    world.visible = false;
    presence.input();
    expect([returned, inputs]).toEqual([1, 3]);
    world.visible = true;
    presence.input();
    expect([returned, inputs]).toEqual([2, 3]);
  });

  it("takes the window's focus for something a person did, and not the focus of an element in it", () => {
    for (const type of ["pointerdown", "keydown", "click", "visibilitychange"]) {
      expect(isInput(type, false, true), type).toBe(true);
      expect(isInput(type, true, true), type).toBe(true);
    }
    // The person came back to the window.
    expect(isInput("focus", true, true)).toBe(true);
    // The page gave an element focus (it does so itself when the console
    // is back in use): nobody need be there.
    expect(isInput("focus", false, true)).toBe(false);
  });

  it("does not take what a script made for something a person did", () => {
    for (const type of ["pointerdown", "keydown", "click"]) expect(isInput(type, false, false), type).toBe(false);
    expect(isInput("focus", true, false)).toBe(false);
    // The tab being shown is not something the page makes.
    expect(isInput("visibilitychange", false, false)).toBe(true);
  });
});
