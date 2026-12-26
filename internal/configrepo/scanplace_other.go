//go:build !unix

package configrepo

import "io/fs"

// lockIsAFile: the lock of a layout is that of a file in it (dirlock), which
// may not go while it is open.
const lockIsAFile = true

// The mode says nothing of who can write here: the temporary directory is
// the user's own by the system's rules (%LocalAppData%\Temp).
func namesAreSafe(fs.FileInfo) bool { return true }

func isOwn(fs.FileInfo) bool { return true }
