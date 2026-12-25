package configsync

import "errors"

// errStateReread says an application, a writing of files or a command met
// an error after its journal's head was written: the live run was dropped
// and the one recovery ran from what is on the disk (tree.stopped). The
// recovery read the scope's ledger back into the caller's where it could
// (takeUp). Whatever the caller derived from the ledger before the error
// is stale and is not written. What the look does next depends on what
// the recovery left (follow):
//   - the ledger read back and the undoing ended: the failure is handled
//     as any (reported, remembered) and the look goes on from the ledger
//     read back;
//   - the ledger read back and the undoing not ended (errNotUndone, the
//     journal stays): the look of the scope ends (halfLeft);
//   - the ledger not read back (errNotUndone.reread false): the look of
//     the scope ends, and nothing of the old ledger is written or
//     reported (stale);
//   - the ledger read back names the head being applied: no failure
//     (advance).
var errStateReread = errors.New("configsync: state must be re-read from the disk")
