package configrepo

import (
	"bufio"

	"github.com/heracles-jo/ai-engineering-os/internal/configspec"
)

// What a pack may ask of the server before git is given it (configspec).
const (
	maxObjectBytes   = configspec.MaxObjectBytes
	maxUnpackedBytes = configspec.MaxUnpackedBytes
	maxPackObjects   = configspec.MaxPackObjects
)

const (
	packCommit   = configspec.PackCommit
	packTree     = configspec.PackTree
	packBlob     = configspec.PackBlob
	packTag      = configspec.PackTag
	packOfsDelta = configspec.PackOfsDelta
	packRefDelta = configspec.PackRefDelta
)

// inspectPack reads a version 2 pack from r to its end and returns the
// rule it breaks, "" for none. A Worker reads a pack the same way before
// its own git does.
func inspectPack(r *bufio.Reader) string { return configspec.InspectPack(r) }
