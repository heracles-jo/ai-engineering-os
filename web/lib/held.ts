// Whose is what the console holds? Everything it has read but the
// session (the list of tenants, the Workers) was read for the person
// whose session it was. When the session becomes another person's, or
// nobody's, all of it goes: whoever comes next is not shown, even for a
// moment, what the one before could see.
//
// This goes by every answer about the session, whoever asked: this tab
// signing out or in, another tab doing so (lib/tabs.ts), a session that
// ended elsewhere. The tenant is not looked at: what is read of a tenant
// is kept under that tenant (components/workers.ts), and the list of
// tenants is the person's.
export class Held {
  // undefined: the session has not been heard of yet, and nothing is
  // held.
  private whose: string | null | undefined = undefined;

  // seen is told who the session is now (null: nobody). It says whether
  // what is held was read for somebody else and has to go.
  seen(user: string | null): boolean {
    const other = this.whose !== undefined && this.whose !== user;
    this.whose = user;
    return other;
  }
}
