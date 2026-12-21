package configrepo

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/gitexec"
)

const (
	// A git command that takes longer is killed. Reading a pack is the
	// slowest thing asked of git here.
	gitTimeout = 30 * time.Second
	// What a git command may write to its standard output before it is
	// stopped. The largest honest output is a pack of maxTotalBytes.
	gitOutputLimit = 2 * maxTotalBytes
)

// errOutputLimit means a command wrote more than it was allowed to.
var errOutputLimit = gitexec.ErrOutputLimit

// gitError is a git command that ran and failed.
type gitError = gitexec.Error

// git runs the git executable the way gitexec does, with this package's
// limits. A Worker runs it the same way (ADR-015).
type git struct {
	exec gitexec.Git
}

// view is what one command sees: a repository, and for a quarantined
// commit the directory its objects are in.
type view struct {
	gitDir string
	// quarantine, when set, is where new objects are written. The
	// repository's own objects are then readable and nothing else.
	quarantine string
}

func (v view) of() gitexec.View { return gitexec.View{GitDir: v.gitDir, Quarantine: v.quarantine} }

// MinGitVersion is the oldest git the store runs with (ADR-028). Before
// 2.38 git reads the modes of a tree already tidied, so index-pack never
// sees a mode like 100664 and strictObjects refuses none: the store would
// accept such a tree and sign it.
var MinGitVersion = gitexec.Version{Major: 2, Minor: 38}

// CheckGit reports whether the store could run with the git in PATH. An
// error that is gitexec.ErrNotInstalled says there is none; one that is
// gitexec.ErrVersion says it is older than MinGitVersion, or that its
// version cannot be read, and what was found.
func CheckGit(ctx context.Context) error {
	g, err := findGit()
	if err != nil {
		return err
	}
	return g.checkVersion(ctx)
}

func (g git) checkVersion(ctx context.Context) error {
	if err := g.exec.Require(ctx, MinGitVersion); err != nil {
		return fmt.Errorf("configrepo: %w; an older git accepts a file mode that is not canonical", err)
	}
	return nil
}

func findGit() (git, error) {
	g, err := gitexec.Find()
	if errors.Is(err, gitexec.ErrNotInstalled) {
		return git{}, fmt.Errorf("configrepo: %w", err)
	}
	if err != nil {
		return git{}, err
	}
	g.Timeout, g.OutputLimit = gitTimeout, gitOutputLimit
	return git{exec: g}, nil
}

func (g git) command(ctx context.Context, v view, args ...string) *exec.Cmd {
	return g.exec.Command(ctx, v.of(), args...)
}

// run executes one git command and returns its standard output.
func (g git) run(ctx context.Context, v view, stdin io.Reader, args ...string) ([]byte, error) {
	return g.exec.Run(ctx, v.of(), stdin, args...)
}

// ok reports whether a git command succeeded: true, false when git ran and
// said no, and an error when it could not be asked.
func (g git) ok(ctx context.Context, v view, args ...string) (bool, error) {
	return g.exec.OK(ctx, v.of(), args...)
}

func isObjectID(s string) bool { return gitexec.IsObjectID(s) }
