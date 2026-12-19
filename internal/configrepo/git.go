package configrepo

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const (
	// A git command that takes longer is killed. Reading a pack is the
	// slowest thing asked of git here.
	gitTimeout = 30 * time.Second
	// What a git command may write to its standard output before it is
	// stopped. The largest honest output is a pack of maxTotalBytes.
	gitOutputLimit = 2 * maxTotalBytes
	gitStderrLimit = 4 << 10
)

// errOutputLimit means a command wrote more than it was allowed to.
var errOutputLimit = errors.New("configrepo: the command wrote more than the limit")

// gitError is a git command that ran and failed.
type gitError struct {
	command string
	stderr  string
	err     error
}

func (e *gitError) Error() string {
	return fmt.Sprintf("configrepo: git %s: %v: %s", e.command, e.err, e.stderr)
}

func (e *gitError) Unwrap() error { return e.err }

// git runs the git executable. Arguments are always an array: nothing goes
// through a shell. The environment is built here and nothing of the
// server's own environment reaches git except PATH, so a GIT_DIR or a
// GIT_CONFIG_* the server was started with cannot point git elsewhere, and
// neither the system's nor a user's git configuration is read. Hooks are
// off.
type git struct {
	path string
}

// view is what one command sees: a repository, and for a quarantined
// commit the directory its objects are in.
type view struct {
	gitDir string
	// quarantine, when set, is where new objects are written. The
	// repository's own objects are then readable and nothing else.
	quarantine string
}

func findGit() (git, error) {
	path, err := exec.LookPath("git")
	if err != nil {
		return git{}, errors.New("configrepo: git is not installed or not in PATH")
	}
	if path, err = filepath.Abs(path); err != nil {
		return git{}, fmt.Errorf("configrepo: locate git: %w", err)
	}
	return git{path: path}, nil
}

func (g git) env(v view) []string {
	env := []string{
		"PATH=" + filepath.Dir(g.path) + string(os.PathListSeparator) + "/usr/bin" + string(os.PathListSeparator) + "/bin",
		"LC_ALL=C",
		"GIT_CONFIG_NOSYSTEM=1",
		"GIT_CONFIG_GLOBAL=" + os.DevNull,
		"GIT_ATTR_NOSYSTEM=1",
		"GIT_TERMINAL_PROMPT=0",
		"GIT_OPTIONAL_LOCKS=0",
	}
	if v.gitDir != "" {
		env = append(env, "GIT_DIR="+v.gitDir)
	}
	if v.quarantine != "" {
		env = append(env,
			"GIT_OBJECT_DIRECTORY="+v.quarantine,
			"GIT_ALTERNATE_OBJECT_DIRECTORIES="+filepath.Join(v.gitDir, "objects"))
	}
	return env
}

func (g git) command(ctx context.Context, v view, args ...string) *exec.Cmd {
	full := append([]string{"-c", "core.hooksPath=" + os.DevNull, "-c", "gc.auto=0"}, args...)
	cmd := exec.CommandContext(ctx, g.path, full...)
	cmd.Env = g.env(v)
	cmd.Dir = os.TempDir()
	// A killed command must not leave the caller waiting for its pipes.
	cmd.WaitDelay = time.Second
	return cmd
}

// run executes one git command and returns its standard output.
func (g git) run(ctx context.Context, v view, stdin io.Reader, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, gitTimeout)
	defer cancel()
	cmd := g.command(ctx, v, args...)
	cmd.Stdin = stdin
	stdout := &capped{limit: gitOutputLimit}
	stderr := &capped{limit: gitStderrLimit, quiet: true}
	cmd.Stdout, cmd.Stderr = stdout, stderr
	err := cmd.Run()
	switch {
	case stdout.over:
		return nil, errOutputLimit
	case ctx.Err() != nil:
		return nil, fmt.Errorf("configrepo: git %s: %w", args[0], ctx.Err())
	case err != nil:
		return nil, &gitError{command: args[0], stderr: strings.TrimSpace(stderr.buf.String()), err: err}
	}
	return stdout.buf.Bytes(), nil
}

// ok reports whether a git command succeeded: true, false when git ran and
// said no, and an error when it could not be asked.
func (g git) ok(ctx context.Context, v view, args ...string) (bool, error) {
	_, err := g.run(ctx, v, nil, args...)
	var failed *gitError
	var exit *exec.ExitError
	switch {
	case err == nil:
		return true, nil
	case errors.As(err, &failed) && errors.As(failed.err, &exit):
		return false, nil
	default:
		return false, err
	}
}

// capped keeps what is written to it up to a limit. Past the limit a quiet
// one drops the rest; the other fails the write, which stops the command.
type capped struct {
	buf   bytes.Buffer
	limit int
	quiet bool
	over  bool
}

func (c *capped) Write(p []byte) (int, error) {
	room := c.limit - c.buf.Len()
	if len(p) <= room {
		return c.buf.Write(p)
	}
	c.buf.Write(p[:room])
	if c.quiet {
		return len(p), nil
	}
	c.over = true
	return room, errOutputLimit
}

// isObjectID reports whether s is a SHA-1 object id as git prints it.
func isObjectID(s string) bool {
	if len(s) != 40 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if c := s[i]; (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}
