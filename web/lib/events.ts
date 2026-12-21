// The stream of events (GET /v1/events, ADR-019), read with the browser's
// EventSource.
//
// What the browser does by itself: when the connection is lost, or the
// server ends the stream, it connects again and sends the id of the last
// message it got (Last-Event-ID), and the server sends what was missed
// after it. What it does not do: connect again after the server refused it
// (401, 429, 5xx). Then this opens a new EventSource, which starts from
// now: a new EventSource cannot name a place (ADR-021, limit 2). The
// console does not depend on the replay to be right: after every `ready`
// and `resync` it reads the state again through the API.

export interface Envelope {
  eventId: string;
  tenantId: string;
  type: string;
  aggregateId: string;
  sequence: number;
  occurredAt: string;
  traceId: string;
  data: Record<string, unknown>;
}

export type StreamState =
  // not open, or closed by the console
  | "closed"
  // the first connection of this stream is being made
  | "connecting"
  // the server said `ready` or `resync` and the stream is open
  | "live"
  // the connection was lost and is being made again
  | "reconnecting"
  // the session ended: the stream stays closed
  | "signed-out";

export type StreamMessage =
  | { kind: "state"; state: StreamState }
  // resumed: the stream goes on after the last message the browser had.
  // Not resumed: it starts from now, and what happened before is not sent.
  | { kind: "ready"; resumed: boolean }
  | { kind: "resync"; reason: string }
  | { kind: "event"; id: string; event: Envelope };

export interface SourceMessage {
  data: string;
  lastEventId: string;
}

// What an EventSource is to this file: the browser's, or a test's.
export interface Source {
  readonly readyState: number;
  onopen: (() => void) | null;
  onerror: (() => void) | null;
  onmessage: ((e: SourceMessage) => void) | null;
  addEventListener(name: string, listener: (e: SourceMessage) => void): void;
  close(): void;
}

export const sourceClosed = 2; // EventSource.CLOSED

// browserSource is the browser's EventSource. The session cookie goes with
// it because the stream is of the same origin.
export function browserSource(url: string): Source {
  const es = new EventSource(url);
  const source: Source = {
    get readyState() {
      return es.readyState;
    },
    onopen: null,
    onerror: null,
    onmessage: null,
    addEventListener: (name, listener) => es.addEventListener(name, (e) => listener(e as MessageEvent<string>)),
    close: () => es.close(),
  };
  es.onopen = () => source.onopen?.();
  es.onerror = () => source.onerror?.();
  es.onmessage = (e: MessageEvent<string>) => source.onmessage?.(e);
  return source;
}

export interface StreamDeps {
  source(url: string): Source;
  // signedIn asks the server whether there is a session: false when it
  // says there is none, true when it says there is one or cannot be asked.
  signedIn(): Promise<boolean>;
  // present says whether a person is at the console now (lib/presence.ts).
  // Asking about the session is a use of it, so it is not asked for a tab
  // nobody is at: that would keep the session of an absent person alive.
  present(): boolean;
  setTimeout(fn: () => void, ms: number): unknown;
  clearTimeout(handle: unknown): void;
}

// The server speaks about every 15 seconds on an idle stream, and a
// browser that is connecting again says so every time an attempt of its
// fails (an error event; it tries about every 3 seconds). A source from
// which nothing of either kind has come for this long is taken for dead
// and replaced: an open connection that went silent, or an attempt that
// neither succeeds nor fails. A source whose attempts keep failing is
// left alone however long that goes on: only it knows where the stream
// was (Last-Event-ID).
export const silenceLimitMs = 50_000;
// Opening again after a refusal waits, longer each time, up to this.
export const maxRetryMs = 30_000;
// The first wait is the server's Retry-After for a full house (429,
// ADR-019): the browser's EventSource does not tell why it was refused.
export const firstRetryMs = 5_000;
// The question about the session is not waited on longer than this.
export const probeLimitMs = 8_000;
// Events the stream has shown, to drop one that arrives twice.
const rememberedEvents = 2_000;

function parse(data: string): Record<string, unknown> | null {
  try {
    const v: unknown = JSON.parse(data);
    return v && typeof v === "object" && !Array.isArray(v) ? (v as Record<string, unknown>) : null;
  } catch {
    return null;
  }
}

// The fields of an event the console reads (held against the contract in
// contract.test.ts).
export const envelopeFields = ["eventId", "tenantId", "type", "aggregateId", "sequence", "occurredAt", "traceId", "data"] as const;

function envelope(data: string): Envelope | null {
  const v = parse(data);
  if (!v) return null;
  if (typeof v.eventId !== "string" || typeof v.type !== "string" || typeof v.occurredAt !== "string") return null;
  const d = v.data && typeof v.data === "object" && !Array.isArray(v.data) ? (v.data as Record<string, unknown>) : {};
  return {
    eventId: v.eventId,
    tenantId: typeof v.tenantId === "string" ? v.tenantId : "",
    type: v.type,
    aggregateId: typeof v.aggregateId === "string" ? v.aggregateId : "",
    sequence: typeof v.sequence === "number" ? v.sequence : 0,
    occurredAt: v.occurredAt,
    traceId: typeof v.traceId === "string" ? v.traceId : "",
    data: d,
  };
}

export class EventStream {
  private source: Source | null = null;
  private state: StreamState = "closed";
  private wasLive = false;
  private refusals = 0;
  private retry: unknown = null;
  private probe: unknown = null;
  // Refused while nobody was there: wake() goes on from here.
  private waiting = false;
  private silence: unknown = null;
  private seen = new Set<string>();
  private order: string[] = [];
  // Every open() and close() starts a new generation: what an older one
  // still has in flight (a timer, the question about the session) is void.
  private generation = 0;

  constructor(
    private readonly url: string,
    private readonly deliver: (m: StreamMessage) => void,
    private readonly deps: StreamDeps,
  ) {}

  open(): void {
    this.close();
    this.generation++;
    this.wasLive = false;
    this.refusals = 0;
    this.connect();
  }

  close(): void {
    this.generation++;
    this.waiting = false;
    this.drop();
    this.setState("closed");
  }

  // wake is called when a person is at the console again.
  wake(): void {
    if (!this.waiting) return;
    this.waiting = false;
    this.ask(this.generation);
  }

  // ask finds out whether the refusal was the end of the session, and if
  // it was not, opens the stream again after a wait.
  private ask(generation: number): void {
    const delay = Math.min(maxRetryMs, firstRetryMs * 2 ** this.refusals);
    this.refusals++;
    let answered = false;
    const go = (signedIn: boolean) => {
      if (answered) return;
      answered = true;
      if (generation !== this.generation) return;
      if (this.probe !== null) this.deps.clearTimeout(this.probe);
      this.probe = null;
      if (!signedIn) {
        this.setState("signed-out");
        return;
      }
      this.retry = this.deps.setTimeout(() => {
        this.retry = null;
        if (generation === this.generation) this.connect();
      }, delay);
    };
    // A question that gets no answer is not waited on for ever: the stream
    // goes on as it does when the server cannot be asked.
    this.probe = this.deps.setTimeout(() => go(true), probeLimitMs);
    void this.deps.signedIn().then(go, () => go(true));
  }

  private drop(): void {
    if (this.retry !== null) this.deps.clearTimeout(this.retry);
    if (this.probe !== null) this.deps.clearTimeout(this.probe);
    if (this.silence !== null) this.deps.clearTimeout(this.silence);
    this.retry = this.probe = this.silence = null;
    if (this.source) {
      this.source.onopen = this.source.onerror = this.source.onmessage = null;
      this.source.close();
      this.source = null;
    }
  }

  private setState(state: StreamState): void {
    if (this.state === state) return;
    this.state = state;
    this.deliver({ kind: "state", state });
  }

  private connect(): void {
    this.drop();
    const generation = this.generation;
    const source = this.deps.source(this.url);
    this.source = source;
    this.setState(this.wasLive ? "reconnecting" : "connecting");
    const current = () => generation === this.generation && this.source === source;
    const heard = () => {
      if (this.silence !== null) this.deps.clearTimeout(this.silence);
      this.silence = this.deps.setTimeout(() => {
        // Not a sign of life for too long: the source is taken for dead.
        if (current()) this.connect();
      }, silenceLimitMs);
    };
    const live = () => {
      this.wasLive = true;
      this.refusals = 0;
      this.setState("live");
    };
    heard();
    source.onopen = () => {
      if (current()) heard();
    };
    source.addEventListener("ready", (e) => {
      if (!current()) return;
      heard();
      live();
      this.deliver({ kind: "ready", resumed: parse(e.data)?.resumed === true });
    });
    source.addEventListener("resync", (e) => {
      if (!current()) return;
      heard();
      live();
      const reason = parse(e.data)?.reason;
      this.deliver({ kind: "resync", reason: typeof reason === "string" ? reason : "unknown" });
    });
    source.addEventListener("keepalive", () => {
      if (current()) heard();
    });
    source.onmessage = (e) => {
      if (!current()) return;
      heard();
      const event = envelope(e.data);
      if (!event || this.seen.has(event.eventId)) return;
      this.seen.add(event.eventId);
      this.order.push(event.eventId);
      if (this.order.length > rememberedEvents) this.seen.delete(this.order.shift()!);
      this.deliver({ kind: "event", id: e.lastEventId, event });
    };
    source.onerror = () => {
      if (!current()) return;
      if (source.readyState !== sourceClosed) {
        // The browser is connecting again by itself, from where it was.
        // That it says so is a sign of life.
        heard();
        this.setState(this.wasLive ? "reconnecting" : "connecting");
        return;
      }
      // Refused, or never reached: the browser has given up.
      this.drop();
      this.setState(this.wasLive ? "reconnecting" : "connecting");
      if (!this.deps.present()) {
        this.waiting = true;
        return;
      }
      this.ask(generation);
    };
  }
}
