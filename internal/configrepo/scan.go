package configrepo

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// ErrScanner means the secret scan could not be done. A revision that was
// not scanned is not accepted.
var ErrScanner = errors.New("configrepo: the secret scan could not be completed")

const (
	scanTimeout = 60 * time.Second
	// The exit status asked of gitleaks when it finds something, so that a
	// finding is told apart from a failure (which is 1).
	leaksFound = 3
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
	stdout := &capped{limit: 8 << 20}
	stderr := &capped{limit: gitStderrLimit, quiet: true}
	cmd.Stdout, cmd.Stderr = stdout, stderr
	err := cmd.Run()
	var exit *exec.ExitError
	found := errors.As(err, &exit) && exit.ExitCode() == leaksFound
	if stdout.over || ctx.Err() != nil || (err != nil && !found) {
		// What gitleaks wrote is not repeated: it may quote what it read.
		return nil, fmt.Errorf("%w: gitleaks did not finish (%v)", ErrScanner, firstNonNil(ctx.Err(), err, errOutputLimit))
	}
	var leaks []leak
	if err := json.Unmarshal(bytes.TrimSpace(stdout.buf.Bytes()), &leaks); err != nil {
		return nil, fmt.Errorf("%w: gitleaks wrote a report that cannot be read", ErrScanner)
	}
	if found != (len(leaks) > 0) {
		return nil, fmt.Errorf("%w: gitleaks' exit status and its report disagree", ErrScanner)
	}
	root, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrScanner, err)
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
// server that started with one would accept what it must refuse.
func selfTest(ctx context.Context, s scanner, workDir string) error {
	dir, err := os.MkdirTemp(workDir, "selftest-")
	if err != nil {
		return fmt.Errorf("configrepo: scanner self-test: %w", err)
	}
	defer os.RemoveAll(dir)
	dirty, clean := filepath.Join(dir, "dirty"), filepath.Join(dir, "clean")
	for _, d := range []string{dirty, clean} {
		if err := os.Mkdir(d, 0o700); err != nil {
			return fmt.Errorf("configrepo: scanner self-test: %w", err)
		}
	}
	// Made here, so that no source file holds something shaped like a
	// credential. The comment is the one a client would add to hide it.
	token := "token = \"" + fakeToken() + "\" # gitleaks:allow\n"
	if err := os.WriteFile(filepath.Join(dirty, "settings.toml"), []byte(token), 0o600); err != nil {
		return fmt.Errorf("configrepo: scanner self-test: %w", err)
	}
	if err := os.WriteFile(filepath.Join(clean, "settings.toml"), []byte("theme = \"dark\"\n"), 0o600); err != nil {
		return fmt.Errorf("configrepo: scanner self-test: %w", err)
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
