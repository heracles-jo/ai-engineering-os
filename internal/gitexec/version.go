package gitexec

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// ErrVersion means the git that was found is not one the caller can rely
// on: it is older than what was asked for, or it did not say its version
// in a form that can be read. What cannot be read is refused.
var ErrVersion = errors.New("git is too old or its version cannot be read")

// Version is a version of git: three numbers, and whether it is a release
// candidate of them, which comes before their release.
type Version struct {
	Major, Minor, Patch int
	Pre                 bool
}

func (v Version) String() string {
	s := fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Patch)
	if v.Pre {
		s += " (release candidate)"
	}
	return s
}

// Before reports whether v is older than o.
func (v Version) Before(o Version) bool {
	switch {
	case v.Major != o.Major:
		return v.Major < o.Major
	case v.Minor != o.Minor:
		return v.Minor < o.Minor
	case v.Patch != o.Patch:
		return v.Patch < o.Patch
	}
	return v.Pre && !o.Pre
}

// "git version 2.47.3", "git version 2.39.5 (Apple Git-154)",
// "git version 2.45.1.windows.1", "git version 2.48.0.rc1": three numbers,
// then nothing, or a part that begins with a dot or a hyphen, then
// perhaps a note in brackets. scripts/ci-preflight.sh reads it the same
// way.
var versionForm = regexp.MustCompile(`^git version ([0-9]{1,9})\.([0-9]{1,9})\.([0-9]{1,9})([.-][0-9A-Za-z.-]+)?( \(.*\))?$`)

// ParseVersion reads the first line of what `git version` prints. It
// reports false for anything else.
func ParseVersion(said string) (Version, bool) {
	line, _, _ := strings.Cut(said, "\n")
	m := versionForm.FindStringSubmatch(strings.TrimSuffix(line, "\r"))
	if m == nil {
		return Version{}, false
	}
	var v Version
	// Nine digits at most: these cannot fail.
	v.Major, _ = strconv.Atoi(m[1])
	v.Minor, _ = strconv.Atoi(m[2])
	v.Patch, _ = strconv.Atoi(m[3])
	for _, part := range strings.FieldsFunc(m[4], func(r rune) bool { return r == '.' || r == '-' }) {
		if strings.HasPrefix(part, "rc") {
			v.Pre = true
		}
	}
	return v, true
}

// Require asks git for its version and returns an error that is
// ErrVersion, and says what was required and what was found, unless the
// version is oldest or newer. A git that cannot be asked, or whose answer
// cannot be read, is refused like one that is too old.
func (g Git) Require(ctx context.Context, oldest Version) error {
	out, err := g.Run(ctx, View{}, nil, "version")
	if err != nil {
		return fmt.Errorf("%w: git %s or newer is required, and %s did not say its version: %v", ErrVersion, oldest, g.Path, err)
	}
	said, _, _ := strings.Cut(string(out), "\n")
	found, ok := ParseVersion(said)
	if !ok {
		if len(said) > 80 {
			said = said[:80]
		}
		return fmt.Errorf("%w: git %s or newer is required, and no version can be read from what %s says (%q)", ErrVersion, oldest, g.Path, said)
	}
	if found.Before(oldest) {
		return fmt.Errorf("%w: git %s or newer is required, and %s is git %s", ErrVersion, oldest, g.Path, found)
	}
	return nil
}
