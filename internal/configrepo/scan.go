package configrepo

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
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

// maxEnds is how many ends of copies are read from one report: more than
// there can be copies in one directory.
const maxEnds = 3 * (maxFiles + maxTotalBytes/(pieceBytes-pieceOverlap-2*pieceSeek))

// finding is one secret the scanner saw: which rule, in which file of the
// scanned directory, from which line to which. Never the secret.
type finding struct {
	Rule string
	File string
	Line int
	End  int
}

// scanner looks for secrets in the files of a directory, by the rules in
// the file rules (scanWhole).
type scanner interface {
	scan(ctx context.Context, dir, rules string) ([]finding, error)
	// passesOver returns the files of a flat directory that the scanner
	// says it passes over for what they are called.
	passesOver(ctx context.Context, dir, rules string) ([]string, error)
}

// gitleaks runs the gitleaks executable (ADR-009, ADR-014).
//
// Three things in what is scanned could switch the scan off, and each is
// closed here: a .gitleaks.toml (the rules are given with --config, which
// wins), a .gitleaksignore (the ignore path points at an empty
// directory of the server's), and a "gitleaks:allow" comment on the line
// (--ignore-gitleaks-allow).
type gitleaks struct {
	path string
	// ignoreDir is an empty directory.
	ignoreDir string
}

// findGitleaks locates the executable and makes the directory it runs in
// under dir.
func findGitleaks(dir string) (*gitleaks, error) {
	path, err := exec.LookPath("gitleaks")
	if err != nil {
		return nil, errors.New("configrepo: gitleaks is not installed or not in PATH")
	}
	if path, err = filepath.Abs(path); err != nil {
		return nil, fmt.Errorf("configrepo: locate gitleaks: %w", err)
	}
	g := &gitleaks{path: path, ignoreDir: filepath.Join(dir, "ignore")}
	if err := os.MkdirAll(g.ignoreDir, 0o700); err != nil {
		return nil, fmt.Errorf("configrepo: prepare the scanner: %w", err)
	}
	return g, nil
}

type leak struct {
	RuleID    string
	File      string
	StartLine int
	EndLine   int
}

// command is gitleaks on the files of dir. What it says on its standard
// error is not read, unless the caller asks for it.
func (g *gitleaks) command(ctx context.Context, dir, rules, logLevel string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, g.path, "dir",
		"--no-banner", "--no-color", "--log-level", logLevel,
		"--config", rules,
		"--gitleaks-ignore-path", g.ignoreDir,
		"--ignore-gitleaks-allow",
		"--redact=100",
		"--exit-code", fmt.Sprint(leaksFound),
		"--report-format", "json", "--report-path", "-",
		dir)
	cmd.Env = []string{"PATH=" + filepath.Dir(g.path), "LC_ALL=C", "HOME=" + g.ignoreDir}
	cmd.Dir = g.ignoreDir
	cmd.WaitDelay = time.Second
	return cmd
}

// notStarted is the error of a gitleaks that did not start.
func notStarted(ctx context.Context, err error) error {
	failed := fmt.Errorf("%w: gitleaks did not start (%v)", ErrScanner, err)
	// Out of time before it started is out of time all the same (the
	// seventh review's B-L18).
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return telemetry.WithCode(failed, telemetry.CodeScanTimeout)
	}
	return failed
}

// notFinished is the error of a gitleaks that did not end well. What it
// wrote is not repeated: it may quote what it read.
func notFinished(ctx context.Context, err error) error {
	failed := fmt.Errorf("%w: gitleaks did not finish (%v)", ErrScanner, firstNonNil(ctx.Err(), err))
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return telemetry.WithCode(failed, telemetry.CodeScanTimeout)
	}
	return failed
}

// passedOverLine is what gitleaks 8.30.1 says at the level "trace" of a file
// it passes over for its name: by the default rules' list, or because it
// takes it for an archive. Another version may say it otherwise. Then no
// file is taken for passed over, and what this one passes over is refused:
// the self-test has such a file.
var passedOverLine = regexp.MustCompile(`^\S+ [A-Z]+ skipping (?:file: global allowlist|archive: exceeds max archive depth) .*?\bpath=(.+)$`)

// passesOver has gitleaks say what it does with each file. It is only used
// on files the server wrote itself, that hold nothing of the revision: at
// this level gitleaks may quote what it reads.
func (g *gitleaks) passesOver(ctx context.Context, dir, rules string) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, scanTimeout)
	defer cancel()
	cmd := g.command(ctx, dir, rules, "trace")
	said, err := cmd.StderrPipe()
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrScanner, err)
	}
	if err := cmd.Start(); err != nil {
		return nil, notStarted(ctx, err)
	}
	var passed []leak
	lines := bufio.NewScanner(said)
	for lines.Scan() {
		if m := passedOverLine.FindStringSubmatch(lines.Text()); m != nil {
			// A path with a space or a backslash in it is quoted.
			file, err := strconv.Unquote(m[1])
			if err != nil {
				file = m[1]
			}
			passed = append(passed, leak{RuleID: "passed over", File: file})
		}
	}
	_, _ = io.Copy(io.Discard, said)
	err = cmd.Wait()
	var exit *exec.ExitError
	if ctx.Err() != nil || err != nil && !(errors.As(err, &exit) && exit.ExitCode() == leaksFound) {
		return nil, notFinished(ctx, err)
	}
	if lines.Err() != nil {
		return nil, fmt.Errorf("%w: gitleaks wrote a log that cannot be read", ErrScanner)
	}
	at, err := located(dir, passed)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(at))
	for _, f := range at {
		names = append(names, f.File)
	}
	return names, nil
}

func (g *gitleaks) scan(ctx context.Context, dir, rules string) ([]finding, error) {
	ctx, cancel := context.WithTimeout(ctx, scanTimeout)
	defer cancel()
	cmd := g.command(ctx, dir, rules, "error")
	report, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrScanner, err)
	}
	if err := cmd.Start(); err != nil {
		return nil, notStarted(ctx, err)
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
		return nil, notFinished(ctx, err)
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
// The ends of copies are not findings and are not counted as such.
func readLeaks(r io.Reader, limit int) (leaks []leak, whole bool, err error) {
	dec := json.NewDecoder(r)
	if tok, err := dec.Token(); err != nil || tok != json.Delim('[') {
		return nil, false, errors.New("not an array")
	}
	for ends := 0; dec.More(); {
		if len(leaks)-ends == limit {
			return leaks, false, nil
		}
		var l leak
		if err := dec.Decode(&l); err != nil {
			return nil, false, err
		}
		if l.RuleID == endRule {
			if ends++; ends > maxEnds {
				return nil, false, errors.New("more ends than copies")
			}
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
		out = append(out, finding{Rule: l.RuleID, File: filepath.ToSlash(rel), Line: l.StartLine, End: l.EndLine})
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
// server that started with one would accept what it must refuse. It scans
// as the checks do, in the same place: gitleaks skips files by their path.
func selfTest(ctx context.Context, s scanner, place scanPlace) error {
	l, err := place.make(ctx)
	if err != nil {
		return fmt.Errorf("configrepo: scanner self-test: %w", err)
	}
	defer l.remove()
	// Made here, so that no source file holds something shaped like a
	// credential. The comment is the one a client would add to hide it.
	token := "token = \"" + fakeToken() + "\" # gitleaks:allow\n"
	keys, lines := selfTestKeys()
	// Only a rule that looks at the file's name finds this one.
	byName := "apiVersion: v1\nkind: Secret\ndata:\n  x: " + fakeToken()[4:] + "\n"
	const secret, begins, long, clean, passed, own, ending = 0, 1, 2, 3, 4, 5, 6
	found, err := scanWhole(ctx, s, l, []source{
		secret: {"dirty/settings.toml", []byte(token)},
		// It has to be scanned as every other text is.
		begins: {"dirty/begins.txt", []byte("%PDF-1.4\n" + token)},
		long:   {"dirty/keys.txt", keys},
		clean:  {"clean/settings.toml", []byte("theme = \"dark\"\n")},
		// The scanner passes over it, and has to say so.
		passed: {"clean/picture.svg", []byte("nothing\n")},
		own:    {"dirty/own.yaml", []byte(byName)},
		// It passes over the directory, so this one is looked at again.
		ending: {"node_modules/ending.yaml", []byte(byName)},
	}, true)
	if notWhole := (*NotScannedError)(nil); errors.As(err, &notWhole) {
		return errors.New("configrepo: scanner self-test: the scanner did not come to the end of every test file")
	}
	if err != nil {
		return fmt.Errorf("configrepo: scanner self-test: %w", err)
	}
	at, in := map[[2]int]bool{}, map[int]bool{}
	for _, h := range found {
		if h.source == clean || h.source == passed {
			return errors.New("configrepo: scanner self-test: the scanner reported a secret where there is none")
		}
		at[[2]int{h.source, h.line}], in[h.source] = true, true
	}
	if !at[[2]int{secret, 1}] {
		return errors.New("configrepo: scanner self-test: the scanner did not find the test secret")
	}
	if !at[[2]int{begins, 2}] {
		return errors.New("configrepo: scanner self-test: the scanner did not find the test secret in the second text")
	}
	for _, line := range lines {
		if !at[[2]int{long, line}] {
			return errors.New("configrepo: scanner self-test: the scanner did not find every test key of a long file")
		}
	}
	if !in[own] || !in[ending] {
		return errors.New("configrepo: scanner self-test: the scanner did not find a test secret that is one by the file's name")
	}
	if err := l.intact(); err != nil {
		return fmt.Errorf("configrepo: scanner self-test: %w", err)
	}
	return nil
}

// fakeToken returns a random string with the shape of a GitHub personal
// access token. It is no credential of anything.
func fakeToken() string {
	// No vowels: random letters make a word now and then, and the scanner
	// has rules about words. The self-test draws thousands at every start.
	const alphabet = "bcdfghjklmnpqrstvwxzBCDFGHJKLMNPQRSTVWXZ0123456789"
	raw := make([]byte, 36)
	_, _ = rand.Read(raw)
	for i, b := range raw {
		raw[i] = alphabet[int(b)%len(alphabet)]
	}
	return "ghp_" + string(raw)
}
