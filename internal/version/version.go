// Package version exposes build metadata injected at link time via -ldflags.
package version

import "fmt"

var (
	// Version is the release version. Overridden by the build.
	Version = "0.0.0-dev"
	// Commit is the source revision. Overridden by the build.
	Commit = "unknown"
)

// String returns a one-line description for the named binary.
func String(binary string) string {
	return fmt.Sprintf("%s %s (commit %s)", binary, Version, Commit)
}
