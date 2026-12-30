package configrepo

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/heracles-jo/ai-engineering-os/internal/telemetry"
)

// These tests are of the scan of whole files. Those with a real store run
// the real gitleaks.

// k8sSecret is found only by a rule that looks at the name of the file too,
// on its second line. What it holds is the word "plainwords".
const k8sSecret = "apiVersion: v1\nkind: Secret\nmetadata:\n  name: x\ndata:\n  x: cGxhaW53b3Jkcw==\n"

func receive(t *testing.T, s *Store, files map[string]string) (string, error) {
	t.Helper()
	c := newClient(t)
	commit := c.revision(files)
	_, err := s.Receive(context.Background(), testKey, "", bytes.NewReader(c.bundle("")))
	return commit, err
}

// says is the violations of a rejection, as "rule path:line".
func says(err error) []string {
	var out []string
	for _, v := range violationsOf(err) {
		out = append(out, fmt.Sprintf("%s %s:%d", v.Rule, v.Path, v.Line))
	}
	slices.Sort(out)
	return out
}

func wantOnly(t *testing.T, err error, want ...string) {
	t.Helper()
	if got := says(err); !slices.Equal(got, want) {
		t.Errorf("got %v (%v), want %v", got, err, want)
	}
}

// A text is scanned to its end, whatever is in it.
func TestATextIsScannedToItsEnd(t *testing.T) {
	s := newRealStore(t)
	token := "token = \"" + fakeToken() + "\"\n"
	files, want := map[string]string{}, []string{}
	for i, begins := range []string{"MZ", "%PDF-1.4", "%!PS", "BZh9", "{\\rtf1", "FWS", "CWS", "Cr24", "SQLi", "!<arch>", "MSCF", "LZIP", "\x7fELF" + strings.Repeat("x", 60), "PK\x03\x04", "plain"} {
		name := fmt.Sprintf("f%02d.txt", i)
		files[name] = begins + "\n" + token
		want = append(want, "secret.github-pat "+name+":2")
	}
	_, err := receive(t, s, files)
	wantOnly(t, err, want...)
}

// A text that was not scanned to its end is not accepted.
func TestATextThatIsNotScannedIsNotAccepted(t *testing.T) {
	t.Parallel()
	s := newRealStore(t)
	files := notScanned()
	commit, err := receive(t, s, files)
	var e *NotScannedError
	if !errors.As(err, &e) || !errors.Is(err, ErrScanner) || telemetry.Class(err) != telemetry.CodeScanFailed || e.Missed == 0 || e.Files != len(files)+1 {
		t.Fatalf("got %v", err)
	}
	if _, err := s.Staged(testKey, commit); !errors.Is(err, ErrUnknownCommit) {
		t.Fatalf("the commit waits: %v", err)
	}
}

// Files that need a second look are not refused, though there are many.
func TestManySuchFilesAreNotRefused(t *testing.T) {
	t.Parallel()
	s := newRealStore(t)
	files := map[string]string{}
	for at := 257 - maxLead; at <= 257; at++ {
		for _, ending := range []string{".txt", ".svg"} {
			files[fmt.Sprintf("a%d%s", at, ending)] = strings.Repeat("x", at) + "ustar\n"
		}
	}
	if _, err := receive(t, s, files); err != nil {
		t.Errorf("got %v (%v)", err, says(err))
	}
	files["a200.txt"] += "token = \"" + fakeToken() + "\"\n"
	_, err := receive(t, s, files)
	wantOnly(t, err, "secret.github-pat a200.txt:2")
}

// notScanned is files of which one at least is not scanned to its end, at
// the second look either.
func notScanned() map[string]string {
	files := map[string]string{}
	for one := range 5 {
		for other := range one {
			text := bytes.Repeat([]byte("x"), 33_000)
			for at := 257 - one; at >= 257-maxLead; at -= 5 {
				copy(text[at:], "ustar")
			}
			for at := 32769 - other; at >= 32769-maxLead; at -= 5 {
				copy(text[at:], "CD001")
			}
			files[fmt.Sprintf("a%d%d.txt", one, other)] = string(text) + "\n"
		}
	}
	return files
}

// A rule that looks at a file's name finds what it is for wherever the file
// is, also where gitleaks passes over the directory or the look of the name.
func TestARuleAboutNamesIsAskedOfEveryFile(t *testing.T) {
	t.Parallel()
	s := newRealStore(t)
	files, want := map[string]string{"logo.svg": "<svg/>\n", "go.sum": "x\n", "d/a.zip": "x\n", "node_modules/LICENSE": "x\n"}, []string{}
	for _, path := range []string{"a.yaml", "node_modules/a.yaml", "node_modules/x/b.yml", "vendor/bundle/a.yaml", "pnpm-lock.yaml", "a.zip.yaml", "a.tar.yaml", "x/a.gz.yaml", "gitleaks.toml.yaml"} {
		files[path] = k8sSecret
		want = append(want, "secret.kubernetes-secret-yaml "+path+":2")
	}
	slices.Sort(want)
	_, err := receive(t, s, files)
	wantOnly(t, err, want...)
	// And the ordinary files among them are no reason to refuse anything.
	if _, err := receive(t, s, map[string]string{"logo.svg": "<svg/>\n", "go.sum": "x\n", "d/a.zip": "x\n", "node_modules/LICENSE": "x\n", "node_modules/a.yaml": "a: 1\n"}); err != nil {
		t.Errorf("ordinary files: %v (%v)", err, says(err))
	}
}

// What was not scanned to its end is an error however the scanner says it:
// for every directory it is given, for the first file, the last and the
// commit. The number of the file is in the error, its path is not.
func TestAFileWithoutItsEndFailsTheScan(t *testing.T) {
	files := map[string]string{"a-private-name.txt": "a\n", "b-private-name.svg": "b\n", "c-private-name.txt": "c\n"}
	// In the order of their paths: the manifest, a, b, c.
	const manifest, a, b, c = 1, 2, 3, 4
	tempPlace(t)
	leaves := func(string, string) bool { return false }
	sc := &without{not: func(dir string, f finding) bool {
		return dir != scanNeutral && strings.HasSuffix(f.File, ".svg") || leaves(dir, f.File)
	}}
	s := newStoreWith(t, sc)
	from := newClient(t)
	made := from.revision(files)
	raw := from.bundle("")
	// skipping is gitleaks as it is, but for the files left out, and those
	// whose name ends in .svg, wherever they are.
	i := 0
	for name, tt := range map[string]struct {
		leaves func(dir, file string) bool
		first  int // -1 when all is well
		missed int
		commit bool
	}{
		"none":                   {func(string, string) bool { return false }, -1, 0, false},
		"a neutral copy":         {func(dir, f string) bool { return dir == scanNeutral && strings.HasPrefix(f, "000003-") }, c, 1, false},
		"the first neutral copy": {func(dir, f string) bool { return dir == scanNeutral && strings.HasPrefix(f, "000000-") }, manifest, 1, false},
		"two":                    {func(dir, f string) bool { return dir == scanNeutral && f > "000001" && f < "000003" }, a, 2, false},
		"the commit":             {func(dir, f string) bool { return dir == scanNeutral && strings.HasPrefix(f, "000004-") }, 0, 0, true},
		"every neutral copy":     {func(dir, _ string) bool { return dir == scanNeutral }, manifest, 4, true},
		"a named copy and the one after": {func(dir, f string) bool {
			return dir != scanNeutral && strings.Contains(f, "a-private")
		}, a, 1, false},
		"a named copy, not the one after": {func(dir, f string) bool { return dir == scanNamed && strings.Contains(f, "a-private") }, -1, 0, false},
		// The one with the ending alone is made when the scanner says it
		// passes over the other.
		"the copy that has only the ending": {func(dir, f string) bool { return dir == scanNamed || dir == scanEndings && f == "000002-00.svg" }, b, 1, false},
		"what the scanner passes over":      {func(dir, _ string) bool { return dir == scanNamed }, -1, 0, false},
	} {
		t.Run(name, func(t *testing.T) {
			leaves = tt.leaves
			sc.looks = func(f string) bool {
				return name == "the copy that has only the ending" && strings.HasSuffix(f, "-00.svg")
			}
			// A scope of its own: what one case accepted waits.
			key := testKey
			key.ScopeID[15] = byte(10 + i)
			_, err := s.Receive(context.Background(), key, "", bytes.NewReader(raw))
			if tt.first < 0 {
				if err != nil {
					t.Fatalf("refused: %v (%v)", err, says(err))
				}
				return
			}
			var e *NotScannedError
			if !errors.As(err, &e) || !errors.Is(err, ErrScanner) || telemetry.Class(err) != telemetry.CodeScanFailed {
				t.Fatalf("got %v", err)
			}
			if e.First != tt.first || e.Missed != tt.missed || e.Commit != tt.commit || e.Files != 4 {
				t.Errorf("got %+v", e)
			}
			var want []any
			if tt.missed > 0 {
				want = []any{"notScanned", tt.missed, "files", 4, "firstNotScanned", tt.first}
			}
			if tt.commit {
				want = append(want, "commitNotScanned", true)
			}
			if got := NotScanned(err); strings.Contains(err.Error(), "private") || strings.Contains(err.Error(), "number 0") || !slices.Equal(got, want) {
				t.Errorf("said: %v; %v, want %v", err, got, want)
			}
			if _, err := s.Staged(key, made); !errors.Is(err, ErrUnknownCommit) {
				t.Errorf("the commit waits: %v", err)
			}
		})
		i++
	}
	if len(NotScanned(ErrScanner)) != 0 {
		t.Error("an error that is not about files has numbers")
	}
}

// Two names that differ in their letters' case only are two names, also on
// a file system that takes them for one (macOS): neither excuses the other.
func TestNamesThatDifferInCaseAreAskedForApart(t *testing.T) {
	tempPlace(t)
	opened := false
	s := newStoreWith(t, &without{not: func(dir string, f finding) bool { return opened && dir != scanNeutral }})
	opened = true
	_, err := receive(t, s, map[string]string{"x/LOGO.SVG": "a\n", "y/logo.svg": "b\n"})
	var e *NotScannedError
	// The scanner passes over the one, and says so. That is no word about
	// the other, nor about the manifest.
	if !errors.As(err, &e) || e.Missed != 2 {
		t.Fatalf("got %v", err)
	}
}

// A secret that is found refuses the revision for it, though another file
// was not scanned: the one who sent it can do something about it.
func TestASecretIsSaidThoughAnotherFileWasNotScanned(t *testing.T) {
	tempPlace(t)
	opened := false
	s := newStoreWith(t, &without{not: func(_ string, f finding) bool { return opened && strings.Contains(f.File, "000001-") }})
	opened = true
	_, err := receive(t, s, map[string]string{"a.txt": "a\n", "b.txt": "b\n" + fakeMarker + "x\n"})
	wantOnly(t, err, "secret.fake-token b.txt:2")
}

// The place of a secret is the file's own, however the file is written.
func TestTheLineIsTheLineOfTheFile(t *testing.T) {
	t.Parallel()
	s := newRealStore(t)
	token := "token = \"" + fakeToken() + "\""
	filler := strings.Repeat(strings.Repeat("word ", 15)+"\n", 5000) // 380,000 bytes
	key := strings.TrimSuffix(fakeKey(), "\n")
	_, err := receive(t, s, map[string]string{
		"lf.txt":           "one\n\n" + token + "\nfour\n",
		"crlf.txt":         "one\r\n\r\n" + token + "\r\nfour\r\n",
		"no-end.txt":       "one\n" + token,
		"crlf-no-end.txt":  "one\r\n" + token,
		"first.txt":        token,
		"empty.txt":        "",
		"one-line-end.txt": "\n",
		"lines.txt":        "\n\n\n" + token + "\n\n\n",
		"one-line.txt":     strings.Repeat("word ", 60_000) + token + strings.Repeat(" word", 60_000),
		"long-first.txt":   token + "\n" + filler,
		"long-last.txt":    filler + token,
		"long-crlf.txt":    strings.ReplaceAll(filler, "\n", "\r\n") + token + "\r\n",
		"key.txt":          "one\n" + key,
		"long-key.txt":     filler + "\n" + key + "\n" + filler,
	})
	wantOnly(t, err,
		"secret.github-pat crlf-no-end.txt:2",
		"secret.github-pat crlf.txt:3",
		"secret.github-pat first.txt:1",
		"secret.github-pat lf.txt:3",
		"secret.github-pat lines.txt:4",
		"secret.github-pat long-crlf.txt:5001",
		"secret.github-pat long-first.txt:1",
		"secret.github-pat long-last.txt:5001",
		"secret.github-pat no-end.txt:2",
		"secret.github-pat one-line.txt:1",
		"secret.private-key key.txt:2",
		"secret.private-key long-key.txt:5002",
	)
	// What is no text is refused for that, and scanned all the same.
	_, err = receive(t, s, map[string]string{"latin1.txt": "caf\xe9\n" + token + "\n", "nul.txt": "a\x00b\n" + token + "\n"})
	got := says(err)
	for _, want := range []string{"secret.github-pat latin1.txt:2", "secret.github-pat nul.txt:2"} {
		if !slices.Contains(got, want) {
			t.Errorf("got %v, want %s", got, want)
		}
	}
	if !slices.ContainsFunc(got, func(s string) bool { return strings.HasPrefix(s, "file.") }) && !slices.ContainsFunc(got, func(s string) bool { return strings.HasPrefix(s, "content.") }) {
		t.Errorf("not refused for what they are: %v", got)
	}
}

// Wherever in a long file a secret is, it is found, once, on its line: a
// token, a key of many lines, and what a rule knows by the words around it
// and the file's name.
func TestASecretOverTheEndOfAPieceIsFoundOnce(t *testing.T) {
	t.Parallel()
	s := newRealStore(t)
	line := strings.Repeat("w", 79) + "\n"
	const lines = 1600 // two pieces
	type kind struct{ rule, ext, text string }
	kinds := []kind{
		{"github-pat", ".txt", "token = \"" + fakeToken() + "\"\n"},
		{"private-key", ".txt", fakeKey()},
		{"private-key", ".txt", "-----BEGIN " + "RSA PRIVATE KEY-----\n" + strings.Repeat(fakeToken()[4:]+fakeToken()[4:32]+"\n", 195) + "-----END " + "RSA PRIVATE KEY-----\n"},
		{"kubernetes-secret-yaml", ".yaml", k8sSecret[strings.Index(k8sSecret, "kind"):]},
	}
	pieces := inPieces(0, []byte(strings.Repeat(line, lines)))
	if len(pieces) != 2 {
		t.Fatalf("%d pieces", len(pieces))
	}
	// Where the first ends and the second begins, and where gitleaks itself
	// would have cut.
	cuts := []int{len(pieces[0].data), (pieces[1].line - 1) * 80, 100_000, 125_000}
	files, want := map[string]string{}, []string{}
	for n, k := range kinds {
		for i, cut := range cuts {
			for j := range 3 {
				before := (cut - len(k.text)*(j+1)/4) / 80
				name := fmt.Sprintf("%d-%d-%d%s", n, i, j, k.ext)
				files[name] = strings.Repeat(line, before) + k.text + strings.Repeat(line, lines-before)
				want = append(want, fmt.Sprintf("secret.%s %s:%d", k.rule, name, before+1))
			}
		}
	}
	// 48: a rejection names fifty.
	_, err := receive(t, s, files)
	slices.Sort(want)
	wantOnly(t, err, want...)
}

// What gitleaks finds in a file as it is, it finds here as well: also what
// is longer than two pieces ever overlap (35,000 bytes) and lies over the end of one.
func TestWhatIsFoundInAFileAsItIsIsNotLost(t *testing.T) {
	t.Parallel()
	s := newRealStore(t)
	line := strings.Repeat("w", 79) + "\n"
	key := "-----BEGIN " + "PGP PRIVATE KEY BLOCK-----\n" + strings.Repeat(fakeToken()[4:]+fakeToken()[4:32]+"\n", 40_000/65) + "-----END " + "PGP PRIVATE KEY BLOCK-----\n"
	// Found only by a rule that looks at the file's name.
	named := "<add key=\"Password\" value=\"" + strings.Repeat("some words ", 3700) + "\" />\n"
	files, want := map[string]string{}, []string{}
	for name, text := range map[string]string{"a.txt": key, "nuget.config": named} {
		before := (95_000 - len(text)) / 80
		files[name] = strings.Repeat(line, before) + text + strings.Repeat(line, 800)
		rule := map[string]string{"a.txt": "private-key", "nuget.config": "nuget-config-password"}[name]
		want = append(want, fmt.Sprintf("secret.%s %s:%d", rule, name, before+1))
	}
	slices.Sort(want)
	_, err := receive(t, s, files)
	wantOnly(t, err, want...)
}

// gitleaks passes over files for what they are called. One name for each
// pattern of the default rules that is about names, and for what it takes
// for an archive: all are ordinary files and accepted, and where a rule about
// names is for one of them, it is asked.
func TestNoOrdinaryNameIsRefused(t *testing.T) {
	t.Parallel()
	s := newRealStore(t)
	files := map[string]string{}
	for _, path := range []string{
		"gitleaks.toml", "x.gitleaks.toml.txt", "a.png", "A.SVG", "a.woff2", "a.otf", "a.pdf", "a.v2", "a.bin", "xadll",
		"go.mod", "go.sum", "go.work.sum", "x-go.sum", "vendor/modules.txt", "vendor/github.com/a/b.go", "vendor/k8s.io", "gradlew", "gradlew.bat",
		"gradle.lockfile", "mvnw", "mvnw.cmd", "node_modules/a/b.js", "x/node_modules", "deno.lock", "npm-shrinkwrap.json", "package-lock.json",
		"pnpm-lock.yaml", "yarn.lock", "bower_components/a.js", "angular.min.js", "jquery-ui.js.map", "swagger-ui.js", "bootstrap-5.0.js", "javascript.json",
		"Pipfile.lock", "poetry.lock", "venv/lib/a.py", "env/lib64/x", "virtualenv/lib", "lib/python3.11/a.py", "lib64/python3.9", "python/3.11/lib/a",
		"foo-1.0.dist-info", "node_modules/x.dist-info", "x.dist-info", "1-2.dist-info", "b/bar-2.1.dist-info/METADATA", "vendor/bundle/a.rb", "vendor/ruby",
		"a.gem", "verification-metadata.xml", "x-verification-metadata.xml.txt", "Database.refactorlog", "DatabaseXrefactorlog.txt",
		"a.bb", "a.bbappend", "a.bbclass", "a.inc", "auth-token/README.md", "a.php", "a.tf", "a.hcl", "a.yml", "nuget.config", "x/nuget.config",
		"a.zip", "a.tar.gz", "a.tgz", "a.gz", "a.7z", "a.rar", "a.zip.txt", "a.tar", "a.xz", "a.br", "a.zst", "a.bz2", "a.lz4", "a.sz", "a.zz", "a.mz", "a.lz",
		"000001-00.dist-info", "000001-00-1.dist-info", "no-ending", "LICENSE", "a-1.dist-info.yaml",
	} {
		files[path] = "nothing: " + path + "\n"
	}
	if _, err := receive(t, s, files); err != nil {
		t.Errorf("got %v (%v)", err, says(err))
	}
	files, want := map[string]string{}, []string{}
	for _, path := range []string{"node_modules/a-1.0.dist-info.yaml", "gitleaks.toml.yml", "a.zip.yaml", "vendor/ruby/x.yaml", "pnpm-lock.yaml", "verification-metadata.xml.yaml"} {
		files[path] = k8sSecret
		want = append(want, "secret.kubernetes-secret-yaml "+path+":2")
	}
	slices.Sort(want)
	_, err := receive(t, s, files)
	wantOnly(t, err, want...)
}

// Out of time while the copies are written is out of time (scan.timeout),
// and not a temporary directory without room.
func TestOutOfTimeWhileFilesAreWritten(t *testing.T) {
	tempPlace(t)
	s := newStore(t)
	var sources []source
	for i := range 20 {
		sources = append(sources, source{fmt.Sprintf("d%d/f.txt", i), []byte("a\n")})
	}
	for name, tt := range map[string]struct {
		done  error
		class string
	}{"out of time": {context.DeadlineExceeded, telemetry.CodeScanTimeout}, "given up": {context.Canceled, telemetry.CodeScanFailed}} {
		t.Run(name, func(t *testing.T) {
			ctx := &endsLater{Context: context.Background(), done: make(chan struct{}), err: tt.done}
			written := 0
			scanStep = func(step, _ string) {
				if written++; step == "written" && written > 9 && ctx.ended.CompareAndSwap(false, true) {
					close(ctx.done)
				}
			}
			t.Cleanup(func() { scanStep = func(string, string) {} })
			l, err := s.scans.make(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			defer l.remove()
			// The context itself, and none made from it: such a one ends a
			// moment later.
			if _, err = scanWhole(ctx, s.scanner, l, sources, true); !errors.Is(err, ErrScanner) || telemetry.Class(err) != tt.class {
				t.Errorf("got %v, %s", err, telemetry.Class(err))
			}
		})
	}
}

// endsLater is a context that ends when a test says so.
type endsLater struct {
	context.Context
	ended atomic.Bool
	done  chan struct{}
	err   error
}

func (e *endsLater) Done() <-chan struct{} { return e.done }

func (e *endsLater) Err() error {
	if e.ended.Load() {
		return e.err
	}
	return nil
}

// Pieces are the content, whole, each in the size gitleaks reads at once,
// and what is no longer than 25,000 bytes is whole in one of them (ADR-014).
func TestPiecesAreTheContent(t *testing.T) {
	// Numbers, so that every part of it is somewhere once.
	numbers := func(size int, between string) []byte {
		var out []byte
		for i := 0; len(out) < size; i++ {
			out = fmt.Appendf(out, "%07d%s", i, between)
			if between == "\n" && i%7 == 0 {
				out = append(out, '\n')
			}
		}
		return out[:size]
	}
	for name, content := range map[string][]byte{
		"empty": {}, "one byte": []byte("x"), "one line end": []byte("\n"),
		"as much as fits": numbers(pieceBytes, "\n"), "a byte more": numbers(pieceBytes+1, "\n"),
		"lines": numbers(maxFileBytes, "\n"), "long lines": numbers(maxFileBytes, strings.Repeat(" ", 9000)+"\n"),
		"longer ones": numbers(maxFileBytes, strings.Repeat("-", 50_000)+"\n"),
		"one line":    numbers(maxFileBytes, ""), "words": numbers(maxFileBytes, " "),
	} {
		pieces, from, end := inPieces(7, content), 0, 0
		for i, p := range pieces {
			at := bytes.Index(content, p.data)
			if p.source != 7 || p.number != i || len(p.data) > pieceBytes || at < from || i > 0 && at > end-25_000 {
				t.Fatalf("%s: piece %d of source %d is %d bytes from %d, after one from %d to %d", name, p.number, p.source, len(p.data), at, from, end)
			}
			lines := bytes.Count(p.data, []byte("\n"))
			if n := len(p.data); n > 0 && p.data[n-1] != '\n' {
				lines++
			}
			if p.line != 1+bytes.Count(content[:at], []byte("\n")) || p.lines != lines {
				t.Fatalf("%s: piece %d is said to have %d lines from %d", name, i, p.lines, p.line)
			}
			from, end = at, at+len(p.data)
		}
		if end != len(content) || len(pieces) > 24 || len(content) <= pieceBytes && len(pieces) != 1 {
			t.Errorf("%s: %d pieces to %d of %d", name, len(pieces), end, len(content))
		}
	}
	// A cut is at a line's end where one is near, else in no word.
	for _, tt := range []struct{ content, before string }{
		{strings.Repeat("x", 89_000) + "\n" + strings.Repeat("y z", 9000), "\n"},
		{strings.Repeat("x", 89_000) + "," + strings.Repeat("y", 27_000), ","},
	} {
		if first := inPieces(0, []byte(tt.content))[0].data; !bytes.HasSuffix(first, []byte(tt.before)) {
			t.Errorf("cut after %q", first[len(first)-5:])
		}
	}
}

// The line that ends a copy is the scan's own: nothing that is said or kept
// has it, and one that a file brings is a line like any other.
func TestTheEndOfACopyIsSaidNowhere(t *testing.T) {
	temp := tempPlace(t)
	s := newRealStore(t)
	var ends []string
	was := layScanFile
	defer func() { layScanFile = was }()
	layScanFile = func(root *os.Root, name string, data []byte, mode fs.FileMode) error {
		if name == scanRules {
			_, rest, _ := strings.Cut(string(data), "#"+endRule+"-")
			end, _, _ := strings.Cut(rest, "#")
			ends = append(ends, end)
		}
		return was(root, name, data, mode)
	}
	forged := "#" + endRule + "-" + strings.Repeat("b", 32) + "#"
	accepted, err := receive(t, s, map[string]string{"a.txt": forged + "\n"})
	if err != nil {
		t.Fatalf("a line like the last one is refused: %v (%v)", err, says(err))
	}
	said := ""
	for _, files := range []map[string]string{
		{"a.txt": "token = \"" + fakeToken() + "\"\n" + forged + "\n"},
		{"a.txt": strings.Repeat("token = \""+fakeToken()+"\"\n", 3000)},
	} {
		_, err := receive(t, s, files)
		if !isRejected(err) {
			t.Fatalf("got %v", err)
		}
		all, _ := json.Marshal(violationsOf(err))
		said += err.Error() + string(all)
	}
	// A scan that fails.
	if _, err := receive(t, s, notScanned()); !errors.Is(err, ErrScanner) {
		t.Fatalf("got %v", err)
	} else {
		said += err.Error()
	}
	if len(ends) != 4 || len(ends[0]) != 32 || len(slices.Compact(slices.Sorted(slices.Values(ends)))) != 4 {
		t.Fatalf("the scans ended their copies in %q", ends)
	}
	if strings.Contains(said, endRule) {
		t.Errorf("said: %.300s", said)
	}
	if _, err := s.Staged(testKey, accepted); err != nil {
		t.Fatal(err)
	}
	err = filepath.WalkDir(s.root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return err
		}
		raw, err := os.ReadFile(path)
		for _, end := range ends {
			if bytes.Contains(raw, []byte(end)) {
				t.Errorf("%s has it", path)
			}
			said += path
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, end := range ends {
		if strings.Contains(said, end) {
			t.Error("it was said")
		}
	}
	if left := listed(t, temp); len(left) != 0 {
		t.Errorf("left: %v", left)
	}
}

// The store does not open with a scanner that does not come to the end of
// every file, does not look at a text for what it begins with, or cuts a
// long file where a secret lies.
func TestOpenNeedsAScannerThatSeesTheWholeOfAFile(t *testing.T) {
	g, err := findGit()
	if err != nil {
		t.Fatal(err)
	}
	keys := 0
	for name, tt := range map[string]struct {
		not  func(dir string, f finding) bool
		says string
	}{
		"as it is":              {func(string, finding) bool { return false }, ""},
		"no end is found":       {func(_ string, f finding) bool { return f.Rule == endRule }, "to the end of every test file"},
		"the end of one is not": {func(_ string, f finding) bool { return f.Rule == endRule && strings.HasPrefix(f.File, "000003-") }, "to the end of every test file"},
		"one that begins like another": {func(_ string, f finding) bool {
			return f.Rule != endRule && strings.HasPrefix(f.File, "000001-") || strings.HasSuffix(f.File, "begins.txt") && f.Rule != endRule
		}, "in the second text"},
		"a key in the middle of a long one": {func(_ string, f finding) bool {
			if f.Rule == endRule || f.Line < 700 || f.Line > 800 {
				return false
			}
			keys++
			return true
		}, "every test key of a long file"},
	} {
		t.Run(name, func(t *testing.T) {
			tempPlace(t)
			root := t.TempDir()
			if err := prepareRoot(root); err != nil {
				t.Fatal(err)
			}
			_, err := open(context.Background(), root, g, &without{not: tt.not})
			if tt.says == "" && err != nil || tt.says != "" && (err == nil || !strings.Contains(err.Error(), tt.says)) {
				t.Errorf("got %v, want %q", err, tt.says)
			}
		})
	}
	if keys == 0 {
		t.Error("there was no key in the middle")
	}
}

// What the scanner says of a place is made the file's: a line is one the
// file has, and what two pieces found of the same place is one finding,
// though one of them saw only the end of it.
func TestAPlaceIsOneOfTheFile(t *testing.T) {
	w := &wholeScan{lead: []byte("\n\n\n"), said: map[int][]span{}}
	first, second := piece{source: 0, number: 0, line: 1, lines: 100}, piece{source: 0, number: 1, line: 60, lines: 50}
	for _, f := range []struct {
		p         piece
		rule      string
		line, end int // of the copy
	}{
		{first, "key", 3 + 70, 3 + 90},         // lines 70 to 90
		{second, "key", 3 + 16, 3 + 31},        // 75 to 90, the same
		{second, "other", 3 + 16, 3 + 31},      // another rule
		{second, "key", 3 + 36, 3 + 36},        // 95, another place
		{first, "key", 3 + 71, 3 + 71},         // 71, in the same piece: another
		{first, "before", 1, 1},                // in what is before the piece
		{second, "after", 3 + 51, 3 + 52},      // in the line that is the end
		{piece{source: 1, line: 1}, "x", 9, 9}, // an empty file has a line 1
	} {
		w.note(named{piece: f.p}, finding{Rule: f.rule, Line: f.line, End: f.end})
	}
	want := []hit{{0, 70, "key"}, {0, 75, "other"}, {0, 95, "key"}, {0, 71, "key"}, {0, 1, "before"}, {0, 109, "after"}, {1, 1, "x"}}
	if !slices.Equal(w.hits, want) {
		t.Errorf("got %v, want %v", w.hits, want)
	}
}

// A report about a file the scanner was not given is not of this scan.
func TestAFileTheScannerWasNotGivenFailsTheScan(t *testing.T) {
	for _, rule := range []string{endRule, "fake-token"} {
		tempPlace(t)
		opened := false
		s := newStoreWith(t, &with{more: func() []finding {
			if !opened {
				return nil
			}
			return []finding{{Rule: rule, File: "999999-00.txt", Line: 1, End: 1}}
		}})
		opened = true
		if _, err := receive(t, s, map[string]string{"a.txt": "a\n"}); !errors.Is(err, ErrScanner) || telemetry.Class(err) != telemetry.CodeScanFailed {
			t.Errorf("%s: got %v", rule, err)
		}
	}
}

// with is the fake scanner with something more in what it finds.
type with struct {
	fakeScanner
	more func() []finding
}

func (w *with) scan(ctx context.Context, dir, rules string) ([]finding, error) {
	found, err := w.fakeScanner.scan(ctx, dir, rules)
	return append(found, w.more()...), err
}

// The ends of copies are not findings: there are as many as copies, and
// they leave the limit of the findings alone. More than there can be is no
// report of this scan.
func TestTheEndsAreNotCountedAsFindings(t *testing.T) {
	report := func(ends, secrets int) string {
		one := func(rule string, n int) string {
			return strings.Repeat(`{"RuleID":"`+rule+`","File":"f","StartLine":1,"EndLine":1},`, n)
		}
		return "[" + strings.TrimSuffix(one(endRule, ends)+one("secret", secrets), ",") + "]"
	}
	for _, tt := range []struct {
		ends, secrets, leaks int
		whole, bad           bool
	}{
		{10, 3, 13, true, false}, {10, 4, 13, false, false}, {maxEnds, 0, maxEnds, true, false}, {maxEnds + 1, 0, 0, false, true},
	} {
		leaks, whole, err := readLeaks(strings.NewReader(report(tt.ends, tt.secrets)), 3)
		if len(leaks) != tt.leaks || whole != tt.whole || (err != nil) != tt.bad {
			t.Errorf("%d ends, %d secrets: %d read, whole %v, %v", tt.ends, tt.secrets, len(leaks), whole, err)
		}
	}
}

// Each directory goes when it was scanned: the next takes its room.
func TestWhatWasScannedGoesBeforeTheNext(t *testing.T) {
	tempPlace(t)
	s := newStore(t)
	scans := 0
	scanStep = func(step, dir string) {
		if step == "laid out" {
			scans++
			// Where a directory cannot be locked itself its lock is a file.
			here := slices.DeleteFunc(listed(t, dir), func(name string) bool { return name == scanLockFile })
			if len(here) != 2 || !slices.Contains(here, scanRules) {
				t.Errorf("before scan %d there are %v", scans, here)
			}
		}
	}
	t.Cleanup(func() { scanStep = func(string, string) {} })
	if _, err := receive(t, s, map[string]string{"a.txt": "a\n"}); err != nil || scans != 2 {
		t.Fatalf("%d scans, %v", scans, err)
	}
}

// without is the fake scanner without some of what it finds.
type without struct {
	fakeScanner
	not func(dir string, f finding) bool
	// looks is what it does look at of what it would say it passes over.
	looks func(name string) bool
}

func (w *without) passesOver(ctx context.Context, dir, rules string) ([]string, error) {
	names, err := w.fakeScanner.passesOver(ctx, dir, rules)
	return slices.DeleteFunc(names, func(name string) bool { return w.looks != nil && w.looks(name) }), err
}

func (w *without) scan(ctx context.Context, dir, rules string) ([]finding, error) {
	found, err := w.fakeScanner.scan(ctx, dir, rules)
	return slices.DeleteFunc(found, func(f finding) bool { return w.not(filepath.Base(dir), f) }), err
}
