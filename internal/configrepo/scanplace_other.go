//go:build !unix

package configrepo

import "io/fs"

// The mode says nothing of who can write here: the temporary directory is
// the user's own by the system's rules (%LocalAppData%\Temp).
func namesAreSafe(fs.FileInfo) bool { return true }

func isOwn(fs.FileInfo) bool { return true }
