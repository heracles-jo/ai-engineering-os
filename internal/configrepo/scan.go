package configrepo

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/telemetry"
)

// ErrScanner means the secret scan could not be done. A revision that was
// not scanned is not accepted. A log names it by a code, never by what
// gitleaks said (telemetry.Class).
var ErrScanner = telemetry.WithCode(errors.New("configrepo: the secret scan could not be completed"), telemetry.CodeScanFailed)

const (
	scanTimeout = 60 * time.Second
	// The exit status asked of gitleaks when it finds something, so that a
	// finding is told apart from a failure (which is 1).
	leaksFound = 3
	// maxLeaks is how many findings are read from one report. A rejection
	// names fifty; past this many the scan is stopped, since it has found
	// what it was run to find.
	maxLeaks = 500
)

// finding is one secret the scanner saw: which rule, in which file of the
// scanned directory, on which line. Never the secret.
type finding struct {
	Rule string
	File string
	Line int
}

// scanner looks for secrets in the files of a directory.
type scanner interface {
	scan(ctx context.Context, dir string) ([]finding, error)
}

// gitleaks runs the gitleaks executable (ADR-009, ADR-014).
//
// Three things in what is scanned could switch the scan off, and each is
// closed here: a .gitleaks.toml (the configuration is given with --config,
// which wins), a .gitleaksignore (the ignore path points at an empty
// directory of the server's), and a "gitleaks:allow" comment on the line
// (--ignore-gitleaks-allow).
type gitleaks struct {
	path string
	// config is the server's configuration file: the default rules.
	config string
	// ignoreDir is an empty directory.
	ignoreDir string
}

// findGitleaks locates the executable and writes the configuration under
// dir.
func findGitleaks(dir string) (*gitleaks, error) {
	path, err := exec.LookPath("gitleaks")
	if err != nil {
		return nil, errors.New("configrepo: gitleaks is not installed or not in PATH")
	}
	if path, err = filepath.Abs(path); err != nil {
		return nil, fmt.Errorf("configrepo: locate gitleaks: %w", err)
	}
	g := &gitleaks{path: path, config: filepath.Join(dir, "gitleaks.toml"), ignoreDir: filepath.Join(dir, "ignore")}
	if err := os.MkdirAll(g.ignoreDir, 0o700); err != nil {
		return nil, fmt.Errorf("configrepo: prepare the scanner: %w", err)
	}
	if err := os.WriteFile(g.config, []byte("# Written by the control plane at every start.\n[extend]\nuseDefault = true\n"), 0o600); err != nil {
		return nil, fmt.Errorf("configrepo: prepare the scanner: %w", err)
	}
	return g, nil
}

type leak struct {
	RuleID    string
	File      string
	StartLine int
}

func (g *gitleaks) scan(ctx context.Context, dir string) ([]finding, error) {
	ctx, cancel := context.WithTimeout(ctx, scanTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, g.path, "dir",
		"--no-banner", "--no-color", "--log-level", "error",
		"--config", g.config,
		"--gitleaks-ignore-path", g.ignoreDir,
		"--ignore-gitleaks-allow",
		"--redact=100",
		"--exit-code", fmt.Sprint(leaksFound),
		"--report-format", "json", "--report-path", "-",
		dir)
	cmd.Env = []string{"PATH=" + filepath.Dir(g.path), "LC_ALL=C", "HOME=" + g.ignoreDir}
	cmd.Dir = g.ignoreDir
	cmd.WaitDelay = time.Second
	// What gitleaks says on its standard error is not read: it may repeat
	// what it found.
	cmd.Stderr = io.Discard
	report, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrScanner, err)
	}
	if err := cmd.Start(); err != nil {
		failed := fmt.Errorf("%w: gitleaks did not start (%v)", ErrScanner, err)
		// Out of time before it started is out of time all the same (the
		// seventh review's B-L18).
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return nil, telemetry.WithCode(failed, telemetry.CodeScanTimeout)
		}
		return nil, failed
	}
	// The report is read as it is written. A file full of secrets makes a
	// report of any length, and the first findings say all that is needed.
	leaks, whole, readErr := readLeaks(report, maxLeaks)
	if !whole && readErr == nil {
		_ = cmd.Process.Kill()
	}
	_, _ = io.Copy(io.Discard, report)
	err = cmd.Wait()
	if !whole && readErr == nil && ctx.Err() == nil {
		// Stopped here with findings in hand: the exit status is the
		// stop's and says nothing.
		return located(dir, leaks)
	}
	var exit *exec.ExitError
	found := errors.As(err, &exit) && exit.ExitCode() == leaksFound
	if ctx.Err() != nil || (err != nil && !found) {
		// What gitleaks wrote is not repeated: it may quote what it read.
		failed := fmt.Errorf("%w: gitleaks did not finish (%v)", ErrScanner, firstNonNil(ctx.Err(), err))
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return nil, telemetry.WithCode(failed, telemetry.CodeScanTimeout)
		}
		return nil, failed
	}
	if readErr != nil {
		return nil, fmt.Errorf("%w: gitleaks wrote a report that cannot be read", ErrScanner)
	}
	if found != (len(leaks) > 0) {
		return nil, fmt.Errorf("%w: gitleaks' exit status and its report disagree", ErrScanner)
	}
	return located(dir, leaks)
}

// readLeaks reads a report: a JSON array of findings and nothing else. It
// stops after limit findings and then says the report was not read whole.
func readLeaks(r io.Reader, limit int) (leaks []leak, whole bool, err error) {
	dec := json.NewDecoder(r)
	if tok, err := dec.Token(); err != nil || tok != json.Delim('[') {
		return nil, false, errors.New("not an array")
	}
	for dec.More() {
		if len(leaks) == limit {
			return leaks, false, nil
		}
		var l leak
		if err := dec.Decode(&l); err != nil {
			return nil, false, err
		}
		leaks = append(leaks, l)
	}
	if tok, err := dec.Token(); err != nil || tok != json.Delim(']') {
		return nil, false, errors.New("not an array")
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, false, errors.New("something after the array")
	}
	return leaks, true, nil
}

// located turns what gitleaks reported into findings named by their place
// in dir. A report about a file outside dir is not believed.
func located(dir string, leaks []leak) ([]finding, error) {
	root, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return nil, scanLayout(inTemp, err)
	}
	out := make([]finding, 0, len(leaks))
	for _, l := range leaks {
		file := l.File
		if resolved, err := filepath.EvalSymlinks(file); err == nil {
			file = resolved
		}
		rel, err := filepath.Rel(root, file)
		if err != nil || strings.HasPrefix(rel, "..") || l.RuleID == "" {
			return nil, fmt.Errorf("%w: gitleaks reported a file outside what it was given", ErrScanner)
		}
		out = append(out, finding{Rule: l.RuleID, File: filepath.ToSlash(rel), Line: l.StartLine})
	}
	return out, nil
}

func firstNonNil(errs ...error) error {
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}

// selfTest checks that the scanner finds a secret and reports none where
// there is none. A scanner that does neither is not a scanner, and a
// server that started with one would accept what it must refuse. It runs
// where the scans of the checks do: gitleaks skips files by their path.
func selfTest(ctx context.Context, s scanner, place scanPlace) error {
	l, err := place.make(ctx)
	if err != nil {
		return fmt.Errorf("configrepo: scanner self-test: %w", err)
	}
	defer l.remove()
	dirty, clean := filepath.Join(l.dir, "dirty"), filepath.Join(l.dir, "clean")
	for _, d := range []string{"dirty", "clean"} {
		if err := layScanDir(l.root, d, 0o700); err != nil {
			return fmt.Errorf("configrepo: scanner self-test: %w", scanLayout(inTemp, err))
		}
	}
	// Made here, so that no source file holds something shaped like a
	// credential. The comment is the one a client would add to hide it.
	token := "token = \"" + fakeToken() + "\" # gitleaks:allow\n"
	if err := layScanFile(l.root, filepath.Join("dirty", "settings.toml"), []byte(token), 0o600); err != nil {
		return fmt.Errorf("configrepo: scanner self-test: %w", scanLayout(inTemp, err))
	}
	if err := layScanFile(l.root, filepath.Join("clean", "settings.toml"), []byte("theme = \"dark\"\n"), 0o600); err != nil {
		return fmt.Errorf("configrepo: scanner self-test: %w", scanLayout(inTemp, err))
	}
	found, err := s.scan(ctx, dirty)
	if err != nil {
		return fmt.Errorf("configrepo: scanner self-test: %w", err)
	}
	if len(found) == 0 {
		return errors.New("configrepo: scanner self-test: the scanner did not find the test secret")
	}
	found, err = s.scan(ctx, clean)
	if err != nil {
		return fmt.Errorf("configrepo: scanner self-test: %w", err)
	}
	if len(found) != 0 {
		return errors.New("configrepo: scanner self-test: the scanner reported a secret where there is none")
	}
	if err := l.intact(); err != nil {
		return fmt.Errorf("configrepo: scanner self-test: %w", err)
	}
	return nil
}

// fakeToken returns a random string with the shape of a GitHub personal
// access token. It is no credential of anything.
func fakeToken() string {
	const alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	raw := make([]byte, 36)
	_, _ = rand.Read(raw)
	for i, b := range raw {
		raw[i] = alphabet[int(b)%len(alphabet)]
	}
	return "ghp_" + string(raw)
}
