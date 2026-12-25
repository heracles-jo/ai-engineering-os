//go:build !unix && !windows

package configsync

// dirIdentity: these systems give no identity of a directory that the
// Worker reads; a journal is not bound to one.
func dirIdentity(string) (string, error) { return "", nil }
