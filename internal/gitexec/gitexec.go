// Package gitexec runs the git executable for the Control Plane's
// configuration store and for a Worker's copy of it (ADR-014, ADR-015).
// Both hand git data that came from somewhere else, so both run it the
// same way.
package gitexec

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

// ErrOutputLimit means a command wrote more than it was allowed to.
var ErrOutputLimit = errors.New("gitexec: the command wrote more than the limit")

// Error is a git command that ran and failed.
type Error struct {
	Command string
	Stderr  string
	Err     error
}

// Refused reports whether git ended by itself and said no, as it does (128):
// it was not killed, and it started.
func (e *Error) Refused() bool {
	var exit *exec.ExitError
	return errors.As(e.Err, &exit) && exit.ExitCode() == 128
}

func (e *Error) Error() string {
	return fmt.Sprintf("git %s: %v: %s", e.Command, e.Err, e.Stderr)
}

func (e *Error) Unwrap() error { return e.Err }

// LogCode is what a log says of this error in place of its text, which
// repeats what git wrote (telemetry.Class, ADR-024).
func (e *Error) LogCode() string { return "git.failed" }

// ErrNotInstalled means there is no git executable in PATH.
var ErrNotInstalled = errors.New("git is not installed or not in PATH")

// Git runs the git executable. Arguments are always an array: nothing goes
// through a shell. The environment is built here and nothing of the
// process's own environment reaches git except PATH, so a GIT_DIR or a
// GIT_CONFIG_* the process was started with cannot point git elsewhere,
// and neither the system's nor a user's git configuration is read. Hooks
// are off.
type Git struct {
	// Path is the executable, absolute.
	Path string
	// Timeout is how long one command may take before it is killed.
	// Zero means DefaultTimeout.
	Timeout time.Duration
	// OutputLimit is what one command may write to its standard output
	// before it is stopped. Zero means DefaultOutputLimit.
	OutputLimit int
}

const (
	DefaultTimeout     = 30 * time.Second
	DefaultOutputLimit = 32 << 20
	stderrLimit        = 4 << 10
)

// View is what one command sees: a repository, and for a quarantined
// commit the directory its objects are in.
type View struct {
	GitDir string
	// Quarantine, when set, is where new objects are written. The
	// repository's own objects are then readable and nothing else.
	Quarantine string
}

// Find locates git in PATH.
func Find() (Git, error) {
	path, err := exec.LookPath("git")
	if err != nil {
		return Git{}, ErrNotInstalled
	}
	if path, err = filepath.Abs(path); err != nil {
		return Git{}, fmt.Errorf("gitexec: locate git: %w", err)
	}
	return Git{Path: path}, nil
}

// Env is the whole environment of a command that sees v.
func (g Git) Env(v View) []string {
	env := []string{
		"PATH=" + filepath.Dir(g.Path) + string(os.PathListSeparator) + "/usr/bin" + string(os.PathListSeparator) + "/bin",
		"LC_ALL=C",
		"GIT_CONFIG_NOSYSTEM=1",
		"GIT_CONFIG_GLOBAL=" + os.DevNull,
		"GIT_ATTR_NOSYSTEM=1",
		"GIT_TERMINAL_PROMPT=0",
		"GIT_OPTIONAL_LOCKS=0",
	}
	if v.GitDir != "" {
		env = append(env, "GIT_DIR="+v.GitDir)
	}
	if v.Quarantine != "" {
		env = append(env,
			"GIT_OBJECT_DIRECTORY="+v.Quarantine,
			"GIT_ALTERNATE_OBJECT_DIRECTORIES="+filepath.Join(v.GitDir, "objects"))
	}
	return env
}

// Command returns a git command that is not started yet, for a caller
// that reads its output as it comes.
func (g Git) Command(ctx context.Context, v View, args ...string) *exec.Cmd {
	full := append([]string{"-c", "core.hooksPath=" + os.DevNull, "-c", "gc.auto=0"}, args...)
	cmd := exec.CommandContext(ctx, g.Path, full...)
	cmd.Env = g.Env(v)
	cmd.Dir = os.TempDir()
	// A killed command must not leave the caller waiting for its pipes.
	cmd.WaitDelay = time.Second
	return cmd
}

// Run executes one git command and returns its standard output.
func (g Git) Run(ctx context.Context, v View, stdin io.Reader, args ...string) ([]byte, error) {
	out, _, err := g.RunHeeding(ctx, v, stdin, args...)
	return out, err
}

// RunHeeding is Run for a caller to whom it matters that git ended well
// and yet complained: complained reports that git wrote to its standard
// error. git ends well and answers "missing" for an object in a pack it
// found damaged, and says so only there. What it wrote is not returned:
// it is git's text, with paths in it.
func (g Git) RunHeeding(ctx context.Context, v View, stdin io.Reader, args ...string) (out []byte, complained bool, err error) {
	timeout, limit := g.Timeout, g.OutputLimit
	if timeout <= 0 {
		timeout = DefaultTimeout
	}
	if limit <= 0 {
		limit = DefaultOutputLimit
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cmd := g.Command(ctx, v, args...)
	cmd.Stdin = stdin
	stdout := &capped{limit: limit}
	stderr := &capped{limit: stderrLimit, quiet: true}
	cmd.Stdout, cmd.Stderr = stdout, stderr
	err = cmd.Run()
	switch {
	case stdout.over:
		return nil, false, ErrOutputLimit
	case ctx.Err() != nil:
		return nil, false, fmt.Errorf("git %s: %w", args[0], ctx.Err())
	case err != nil:
		return nil, false, &Error{Command: args[0], Stderr: strings.TrimSpace(stderr.buf.String()), Err: err}
	}
	return stdout.buf.Bytes(), stderr.buf.Len() > 0, nil
}

// OK reports whether a git command succeeded: true, false when git ended by
// itself and said no, and an error when it could not be asked or was killed.
func (g Git) OK(ctx context.Context, v View, args ...string) (bool, error) {
	_, err := g.Run(ctx, v, nil, args...)
	var failed *Error
	var exit *exec.ExitError
	switch {
	case err == nil:
		return true, nil
	case errors.As(err, &failed) && errors.As(failed.Err, &exit) && exit.Exited():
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
	return room, ErrOutputLimit
}

// IsObjectID reports whether s is a SHA-1 object id as git prints it.
func IsObjectID(s string) bool {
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
