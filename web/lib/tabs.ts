// The tabs of one browser share the session cookie, and each tab keeps
// what it read with it. When one tab signs in or out, or moves to another
// tenant, the cookie the others send is no longer the one their pages
// were read with: a tab that went on as before would show one tenant's
// data under another's name. So the tab that changes the session says so
// to the others, and each of them asks about its session again
// (ADR-021, decision 4).
//
// Nothing of the session is sent: only that it changed.

const channelName = "aeos-session";

export interface Channel {
  postMessage(message: unknown): void;
  close(): void;
  onmessage: ((event: unknown) => void) | null;
}

// The browser's BroadcastChannel, or nothing where there is none: the
// console then finds out from its event stream, later (lib/live.ts).
function browserChannel(): Channel | null {
  if (typeof BroadcastChannel === "undefined") return null;
  const broadcast = new BroadcastChannel(channelName);
  const channel: Channel = {
    onmessage: null,
    postMessage: (message) => broadcast.postMessage(message),
    close: () => broadcast.close(),
  };
  broadcast.onmessage = (event) => channel.onmessage?.(event);
  return channel;
}

export class Tabs {
  private channel: Channel | null = null;

  constructor(private readonly open: () => Channel | null = browserChannel) {}

  // listen has fn called when another tab says the session changed. It
  // returns what stops it. Only a tab that listens can announce.
  listen(fn: () => void): () => void {
    const channel = this.open();
    this.channel = channel;
    if (channel) channel.onmessage = () => fn();
    return () => {
      if (this.channel === channel) this.channel = null;
      channel?.close();
    };
  }

  // announce tells the other tabs that this one changed the session.
  announce(): void {
    this.channel?.postMessage("changed");
  }
}
