import { describe, expect, it } from "vitest";

import { Tabs, type Channel } from "./tabs";

// A stand-in for BroadcastChannel: what one posts, the others of the same
// room get, and not itself.
function room() {
  const members = new Set<Channel>();
  const posted: unknown[] = [];
  const join = (): Channel => {
    const channel: Channel = {
      onmessage: null,
      postMessage: (message) => {
        posted.push(message);
        for (const other of members) if (other !== channel) other.onmessage?.({ data: message });
      },
      close: () => {
        members.delete(channel);
      },
    };
    members.add(channel);
    return channel;
  };
  return { join, posted, size: () => members.size };
}

describe("the tabs of one browser", () => {
  it("tells the others that the session changed, and not itself, and nothing of the session", () => {
    const r = room();
    const one = new Tabs(r.join);
    const two = new Tabs(r.join);
    let heardByOne = 0;
    let heardByTwo = 0;
    one.listen(() => heardByOne++);
    two.listen(() => heardByTwo++);
    one.announce();
    expect([heardByOne, heardByTwo]).toEqual([0, 1]);
    expect(r.posted).toEqual(["changed"]);
  });

  it("hears nothing and says nothing once it has stopped", () => {
    const r = room();
    const one = new Tabs(r.join);
    const two = new Tabs(r.join);
    let heard = 0;
    const stop = two.listen(() => heard++);
    one.listen(() => {});
    stop();
    expect(r.size()).toBe(1);
    one.announce();
    two.announce();
    expect(heard).toBe(0);
    expect(r.posted).toEqual(["changed"]);
  });

  it("does nothing where the browser has no such channel", () => {
    const tabs = new Tabs(() => null);
    const stop = tabs.listen(() => {
      throw new Error("heard something");
    });
    tabs.announce();
    stop();
  });
});
