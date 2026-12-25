//go:build !unix && !windows

package configsync

import "os"

// dirIdentity: these systems give no identity of a directory that the
// Worker reads; a journal is not bound to one.
func dirIdentity(*os.File) (string, error) { return "", nil }
