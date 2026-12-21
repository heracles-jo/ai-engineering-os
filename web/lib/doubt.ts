// When the console can no longer take its session for the one its pages
// were read for. The cookie is the browser's, one for all its tabs: a
// sign-in, a sign-out or a tenant switch in another tab changes what this
// tab sends, while this tab still shows the tenant it was in. Kept apart
// from the page so that the rule can be tested without one.

// "asking": the session is being asked about, or will be once somebody
// is at the console. "failed": it was asked about and no answer came.
// While either is so nothing in the console can be used
// (components/shell.tsx): what it shows was read for the session that
// was, and what it would do would be done in the session that is.
export type Doubt = "none" | "asking" | "failed";

export interface DoubtDeps {
  // present: is a person at the console (lib/presence.ts)?
  present(): boolean;
  // defer has returned() called when somebody is at the console again.
  defer(): void;
  show(doubt: Doubt): void;
  // drop gives up what is under way: everything the pages are reading,
  // or the question about the session.
  drop(what: "readings" | "question"): void;
  // question asks about the session. With fresh, an answer that is on
  // its way is not waited for; without, it is taken as the answer.
  question(fresh: boolean): void;
  // pending: is a question about the session on its way?
  pending(): boolean;
}

export class SessionDoubt {
  private doubt: Doubt = "none";
  // How many reasons to doubt there have been.
  private reasons = 0;
  // Who waits to hear how the doubt ends.
  private waiting: Array<(answered: boolean) => void> = [];

  constructor(private readonly deps: DoubtDeps) {}

  // mark is taken when something becomes of a question (below). What
  // became of it counts only if no reason to doubt has come since: an
  // answer that was given before the reason says nothing about it, even
  // when this tab hears of that answer after it.
  mark(): number {
    return this.reasons;
  }

  // sure: is the session taken for what this tab knows of it?
  sure(): boolean {
    return this.doubt === "none";
  }

  private set(doubt: Doubt): void {
    if (this.doubt === doubt) return;
    this.doubt = doubt;
    this.deps.show(doubt);
    if (doubt === "asking") return;
    const waiting = this.waiting;
    this.waiting = [];
    for (const tell of waiting) tell(doubt === "none");
  }

  // settled: how the doubt ends. True: the session has answered, and what
  // is known of it is the answer. False: it was asked about and no answer
  // came. At once when there is no doubt. An answer that a later reason
  // overtook does not end the doubt (below), and so is not told here:
  // whoever waits is told of the answer to the last reason, however many
  // came. For a tab nobody is at that is when somebody is back.
  settled(): Promise<boolean> {
    if (this.doubt === "none") return Promise.resolve(true);
    return new Promise((resolve) => this.waiting.push(resolve));
  }

  // told: another tab says that it changed the session. What this tab
  // has under way was asked with a cookie that is gone, an answer about
  // the session too.
  told(): void {
    this.reasons++;
    this.set("asking");
    this.deps.drop("readings");
    this.deps.drop("question");
    // Asking is a use of the session: not for a tab nobody is at.
    if (this.deps.present()) this.deps.question(true);
    else this.deps.defer();
  }

  // wonder: something says that the session may have changed (the stream
  // of events began again, an event of another tenant arrived). With
  // anew, a question that is on its way was put before there was this
  // reason for it, and is not waited for (the stream began again).
  // Without, it is taken as the answer (events of another tenant come as
  // fast as they happen there: each putting the question anew, none of
  // them might ever be answered).
  wonder(anew: boolean): void {
    this.reasons++;
    if (this.deps.present()) {
      this.deps.question(anew);
      return;
    }
    // The question waits for somebody to be there. Whoever that is must
    // not act on what the console shows before it is answered. Nor is
    // anything that is being read for the pages read to its end.
    this.set("asking");
    this.deps.drop("readings");
    this.deps.drop("question");
    this.deps.defer();
  }

  // began: the stream of events has begun for the first time. That alone
  // is no reason to doubt: the session was read to show these pages. But
  // a question that is on its way was put before the stream began, and
  // what it answers may be older than the session the stream was let in
  // with (a stream that was refused, and let in after a sign-in in
  // another tab): it is put again.
  began(): void {
    if (this.deps.pending()) this.wonder(true);
  }

  // changed: this tab has changed the session itself (a sign-in, a
  // sign-out, a tenant switch), with a call it sent at the mark at. If no
  // reason to doubt has come since, what the call answered is the
  // session, and that is said (true). If one has, it is not known which
  // was last, this tab's change or the other: the tab asks, as when it
  // is told.
  changed(at: number): boolean {
    if (at === this.reasons) return true;
    this.told();
    return false;
  }

  // returned: somebody is at the console again after something waited,
  // or asks for the question to be put again.
  returned(): void {
    this.deps.question(true);
  }

  // What becomes of a question about the session, whoever put it. at is
  // the mark taken when it became so.
  asking(at: number): void {
    if (at !== this.reasons) return;
    if (this.doubt === "failed") this.set("asking");
  }

  answered(at: number): void {
    if (at !== this.reasons) return;
    this.set("none");
  }

  failed(at: number): void {
    if (at !== this.reasons) return;
    // A session that was not in doubt is not put in doubt by a question
    // that got no answer.
    if (this.doubt !== "none") this.set("failed");
  }
}
