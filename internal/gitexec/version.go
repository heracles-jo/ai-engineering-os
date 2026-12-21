package gitexec

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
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
// "git version 2.45.1.windows.1", "git version 2.48.0.rc1",
// "git version 2.47.0.123.g1234abc": three numbers, then a tail of parts
// that each begin with a dot or a hyphen and hold letters and digits, at
// least one, then perhaps a note in brackets. A part that is empty
// ("2.38.0..", "2.38.0.windows.") or holds anything else is not a
// version. scripts/ci-preflight.sh reads nearly the same form (ADR-028
// says where the two differ).
var versionForm = regexp.MustCompile(`^git version ([0-9]{1,9})\.([0-9]{1,9})\.([0-9]{1,9})((?:[.-][0-9A-Za-z]+)*)( \(.*\))?$`)

// ParseVersion reads the first line of what `git version` prints. It
// reports false for anything else.
//
// A part of the tail that begins with "rc", in any case, makes it a
// release candidate. Every other part is taken for the mark of a build of
// that release (a vendor's name, a count of commits, a commit id): git
// itself names nothing but release candidates before a release.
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
		if strings.HasPrefix(strings.ToLower(part), "rc") {
			v.Pre = true
		}
	}
	return v, true
}

// versionOutputLimit is what `git version` may write. A version is a line.
const versionOutputLimit = 4 << 10

// Require asks git for its version and returns an error that is
// ErrVersion unless the version is oldest or newer. A git that cannot be
// asked, or whose answer cannot be read, is refused like one that is too
// old.
//
// The error says which version is required, which executable was asked
// (its path, quoted), and either the version that was read or which of a
// fixed set of things went wrong. Nothing git wrote is repeated, on its
// standard output or its standard error: the numbers come from the version
// that was read, so what an executable in PATH chooses to print reaches no
// error and no log.
func (g Git) Require(ctx context.Context, oldest Version) error {
	refuse := func(what string) error {
		return fmt.Errorf("%w: git %s or newer is required, and %q %s", ErrVersion, oldest, g.Path, what)
	}
	g.OutputLimit = versionOutputLimit
	out, err := g.Run(ctx, View{}, nil, "version")
	var failed *Error
	var exit *exec.ExitError
	switch {
	case errors.Is(err, ErrOutputLimit):
		return refuse("wrote more than a version")
	case errors.Is(err, context.DeadlineExceeded):
		return refuse("did not say its version in time")
	case errors.Is(err, context.Canceled):
		return refuse("was not asked to its end")
	case errors.As(err, &failed) && errors.As(failed.Err, &exit):
		return refuse("failed when asked for its version")
	case err != nil:
		return refuse("could not be run")
	}
	found, ok := ParseVersion(string(out))
	if !ok {
		return refuse("said no version that can be read")
	}
	if found.Before(oldest) {
		return refuse("is git " + found.String())
	}
	return nil
}
