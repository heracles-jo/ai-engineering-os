// Whether a person is at the console.
//
// The server ends a session that has not been used for 30 minutes, and an
// open event stream does not count as use (ADR-019). The console keeps to
// that: what it reads because an event arrived, it reads only while a
// person is there. Otherwise a tab left open in a busy tenant would read
// on every event and its session would never end. What arrives while
// nobody is there is read when they are back (ADR-021, decision 6).

// A person is there while the page is visible and they did something in
// it this recently.
export const presentForMs = 2 * 60_000;

// isInput: is this event of the window something a person did? A
// pointer, a key, a click (which is all that some ways of working a page
// send: a screen reader, a voice) and the tab being shown are. Focus is
// when it is the window's own (the person came back to the window): an
// element of the page is given focus by the page itself as well
// (components/shell.tsx).
//
// trusted: the browser made the event for something the person did. A
// key, a pointer or a focus that a script made is not that. Two are
// taken as they come. The tab being shown: the page does not make that
// event, and whether the tab is visible is read from the document
// (Presence, visible). And a click: when a screen reader or a voice
// presses something, the browser may make the click without marking it
// as the person's. So that this does not let the console take itself
// for a person, the console's own code never clicks anything
// (presence.test.ts holds it to that).
export function isInput(type: string, onWindow: boolean, trusted: boolean): boolean {
  if (type === "visibilitychange" || type === "click") return true;
  if (type === "focus" && !onWindow) return false;
  return trusted;
}

export interface PresenceDeps {
  now(): number;
  visible(): boolean;
}

export class Presence {
  private lastInput: number;
  private owed = false;
  private listeners = new Set<() => void>();
  private inputs = new Set<() => void>();

  constructor(private readonly deps: PresenceDeps) {
    // Opening the page is something a person did.
    this.lastInput = deps.now();
  }

  present(): boolean {
    return this.deps.visible() && this.deps.now() - this.lastInput < presentForMs;
  }

  // defer notes that something is to be read when a person is back.
  defer(): void {
    this.owed = true;
  }

  // onReturn calls fn when a person is back and something was deferred.
  onReturn(fn: () => void): () => void {
    this.listeners.add(fn);
    return () => this.listeners.delete(fn);
  }

  // onInput calls fn whenever a person does something.
  onInput(fn: () => void): () => void {
    this.inputs.add(fn);
    return () => this.inputs.delete(fn);
  }

  // input is called for what a person does: a key, a pointer, coming back
  // to the tab.
  input(): void {
    if (!this.deps.visible()) return;
    this.lastInput = this.deps.now();
    for (const fn of [...this.inputs]) fn();
    if (!this.owed) return;
    this.owed = false;
    for (const fn of [...this.listeners]) fn();
  }
}
