package configsync

import "errors"

// errStateReread ends a look. An application met an error after its
// journal's head was written: the live run was dropped and the one
// recovery ran from what is on the disk. Whatever a caller held of this
// scope's ledger from before that error is stale and must not be written;
// the next look reads the ledger again.
var errStateReread = errors.New("configsync: state must be re-read from the disk")
