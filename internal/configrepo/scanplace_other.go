//go:build !unix

package configrepo

import (
	"io/fs"
	"os"
)

// lockIsAFile: the lock of a layout is that of a file in it (dirlock), which
// may not go while it is open.
const lockIsAFile = true

// The mode says nothing of who can write here: the temporary directory is
// the user's own by the system's rules (%LocalAppData%\Temp).
func namesAreSafe(fs.FileInfo) bool { return true }

// openDir opens the directory of that name to hold it.
func openDir(name string) (*os.File, error) { return os.Open(name) }

func isOwn(fs.FileInfo) bool { return true }

// writable does nothing: no mode keeps a directory from being renamed here.
func writable(string) {}
