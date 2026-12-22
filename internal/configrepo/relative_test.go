package configrepo

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// The store takes its directory as the server was given it, which may be
// relative to where the server was started (P1-003D). git and gitleaks are
// run from elsewhere: the store makes the directory absolute before
// anything is set up in it. The real gitleaks is used, as the server does:
// the scanner's own files are set up under the directory too.

// A plain relative directory, with no link on the way, through the public
// entry point with the real scanner (review M2: the scanner's files were
// set up under the relative name and then named to gitleaks, which is run
// from elsewhere).
func TestTheStoreTakesAPlainRelativeDirectory(t *testing.T) {
	base := t.TempDir()
	if err := os.Mkdir(filepath.Join(base, "plain"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Chdir(base)
	ctx := context.Background()
	s, err := Open(ctx, "plain")
	if err != nil {
		t.Fatalf("open with a plain relative directory: %v", err)
	}
	c := newClient(t)
	c.revision(basic)
	if staged := publish(t, s, c, ""); !inRepo(t, s, staged.Commit) {
		t.Fatal("the published commit is not in the repository")
	}
}

// names returns what is in dir, for a store that must not have been
// touched.
func names(t *testing.T, dir string) string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range entries {
		out = append(out, e.Name())
	}
	return strings.Join(out, " ")
}

// A relative directory that the system reads as one store and that names
// another once ".." in its text is folded is refused before anything is
// made in either (review H2). The server loads the signer by the folded
// text (LoadSigner joins the path, which folds it) and then opens the
// store with the same argument (cmd/controlplane/main.go, run: LoadSigner
// then Open): a store that read the path as the system does would pair one
// installation's signer with another's repositories.
func TestTheStoreRefusesARelativeDirectoryReadTwoWays(t *testing.T) {
	base := t.TempDir()
	real := filepath.Join(base, "real")
	folded, read := filepath.Join(base, "store"), filepath.Join(real, "store")
	for _, dir := range []string{filepath.Join(real, "child"), folded, read} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(filepath.Join(real, "child"), filepath.Join(base, "link")); err != nil {
		t.Fatal(err)
	}
	// Two installations, each with its own signing key.
	a, err := InitKeys(folded)
	if err != nil {
		t.Fatal(err)
	}
	b, err := InitKeys(read)
	if err != nil {
		t.Fatal(err)
	}
	if a.KeyID() == b.KeyID() {
		t.Fatal("the two signers are the same")
	}
	ctx := context.Background()
	sep := string(filepath.Separator)
	for _, c := range []struct {
		wd, rel string
		signer  *Signer
	}{
		// "link/../store" from base: the system reads base/real/store;
		// the text folded names base/store, and that is where the server
		// finds its signer.
		{base, "link" + sep + ".." + sep + "store", a},
		// "../store" from the linked directory: the system reads
		// base/real/store, and so does the server for its signer (nothing
		// folds); the folded text names base/store.
		{filepath.Join(base, "link"), ".." + sep + "store", b},
	} {
		t.Chdir(c.wd)
		signer, err := LoadSigner(c.rel)
		if err != nil {
			t.Fatalf("the signer by %q: %v", c.rel, err)
		}
		if signer.KeyID() != c.signer.KeyID() {
			t.Fatalf("the signer by %q is not the one of the installation the text leads to", c.rel)
		}
		if _, err := Open(ctx, c.rel); !errors.Is(err, errOtherReading) {
			t.Fatalf("open by %q: %v", c.rel, err)
		}
		for _, dir := range []string{folded, read} {
			if got := names(t, dir); got != "keys" {
				t.Fatalf("after open by %q, %s holds: %s", c.rel, dir, got)
			}
		}
	}
	// The system reads nothing at "missing/../store"; folded, it names
	// base/store. Refused as the missing directory it is, as on main
	// (review H3).
	t.Chdir(base)
	if _, err := Open(ctx, "missing"+sep+".."+sep+"store"); err == nil || !strings.Contains(err.Error(), "does not exist") {
		t.Fatalf("open by a path with a missing element: %v", err)
	}
	if got := names(t, folded); got != "keys" {
		t.Fatalf("the folded directory holds: %s", got)
	}
}

// The server reads its directory a third way (round three's review, M1):
// LoadSigner joins the text, which cleans it, and the cleaned text is read
// from the real working directory. A relative directory whose cleaned text
// reads elsewhere than the path as written and the folded path do is
// refused before anything is made: otherwise the server would sign with
// one installation's key for another installation's store.
func TestTheStoreRefusesADirectoryWhoseCleanedTextReadsElsewhere(t *testing.T) {
	base := t.TempDir()
	real := filepath.Join(base, "real")
	folded, read := filepath.Join(base, "store"), filepath.Join(real, "store")
	for _, dir := range []string{filepath.Join(real, "child"), filepath.Join(base, "zzz"), folded, read} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	// The working directory is reached through alias; link2 is a link
	// inside real, so that real/link2/.. is base for the system while
	// "link2/.." vanishes from the cleaned text.
	if err := os.Symlink(filepath.Join(real, "child"), filepath.Join(base, "alias")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(base, "zzz"), filepath.Join(real, "link2")); err != nil {
		t.Fatal(err)
	}
	a, err := InitKeys(folded)
	if err != nil {
		t.Fatal(err)
	}
	b, err := InitKeys(read)
	if err != nil {
		t.Fatal(err)
	}
	if a.KeyID() == b.KeyID() {
		t.Fatal("the two signers are the same")
	}
	// "../link2/../store" from the alias: the system reads
	// real/child/../link2/.. = base, so base/store; folded on the logical
	// working directory base/alias it is base/store too. Cleaned it is
	// "../store", which from real/child is real/store: the signer the
	// server would load is b's, of the other store.
	t.Chdir(filepath.Join(base, "alias"))
	sep := string(filepath.Separator)
	rel := ".." + sep + "link2" + sep + ".." + sep + "store"
	signer, err := LoadSigner(rel)
	if err != nil {
		t.Fatal(err)
	}
	if signer.KeyID() != b.KeyID() {
		t.Fatalf("the signer by %q is not the one the cleaned text leads to", rel)
	}
	if _, err := Open(context.Background(), rel); !errors.Is(err, errOtherReading) {
		t.Fatalf("open by %q: %v", rel, err)
	}
	for _, dir := range []string{folded, read} {
		if got := names(t, dir); got != "keys" {
			t.Fatalf("after open by %q, %s holds: %s", rel, dir, got)
		}
	}
}

// A relative root the system reads nothing at when Open first looks is
// refused then and there, with the refusal a missing root gets. Open does
// not go on to look again: a directory that appears in the meantime (here
// at the moment of the first look, by the test's own reader) would be used
// under a path that was never compared, and the folded text would get the
// repositories while the signer came from elsewhere (round four's review,
// M6). Nothing is made in either directory.
func TestTheStoreStopsWhenTheDirectoryAppearsWhileOpening(t *testing.T) {
	base := t.TempDir()
	real := filepath.Join(base, "real")
	folded, read := filepath.Join(base, "store"), filepath.Join(real, "store")
	for _, dir := range []string{filepath.Join(real, "child"), folded} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(filepath.Join(real, "child"), filepath.Join(base, "link")); err != nil {
		t.Fatal(err)
	}
	if _, err := InitKeys(folded); err != nil {
		t.Fatal(err)
	}
	// "link/../store" from base: the system reads base/real/store, which
	// is not there when Open first looks; the folded text names base/store,
	// where the server's signer is.
	t.Chdir(base)
	sep := string(filepath.Separator)
	rel := "link" + sep + ".." + sep + "store"
	if _, err := LoadSigner(rel); err != nil {
		t.Fatalf("the signer by the folded text: %v", err)
	}
	looks := 0
	statRoot = func(name string) (fs.FileInfo, error) {
		info, err := os.Stat(name)
		if looks++; looks == 1 {
			if !errors.Is(err, fs.ErrNotExist) {
				t.Fatalf("the first look found something: %v, %v", info, err)
			}
			// The directory appears the moment after the first look.
			if err := os.Mkdir(read, 0o700); err != nil {
				t.Fatal(err)
			}
		}
		return info, err
	}
	t.Cleanup(func() { statRoot = os.Stat })
	_, err := Open(context.Background(), rel)
	if err == nil {
		t.Fatal("the store opened under a path that was never compared")
	}
	if looks != 1 {
		t.Fatalf("the root was looked at %d times", looks)
	}
	if got := names(t, folded); got != "keys" {
		t.Fatalf("the folded directory holds: %s", got)
	}
	if got := names(t, read); got != "" {
		t.Fatalf("the directory that appeared holds: %s", got)
	}
	t.Logf("refused with: %v", err)
}

// A second or third reading that cannot be made at all (the folded or the
// cleaned text runs through a file, here) is told apart from one that
// names another directory: the refusal says the directory could not be
// read that way and carries the cause, not a path (round four's review,
// L7). Nothing is made.
func TestTheStoreTellsAnUnreadablePathFromAnotherDirectory(t *testing.T) {
	base := t.TempDir()
	real := filepath.Join(base, "real")
	for _, dir := range []string{filepath.Join(real, "child"), filepath.Join(real, "file", "store"), filepath.Join(base, "zzz"), filepath.Join(base, "file2", "store")} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(filepath.Join(real, "child"), filepath.Join(base, "link")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(base, "zzz"), filepath.Join(real, "link2")); err != nil {
		t.Fatal(err)
	}
	// base/file is a file: the folded text of the first case runs through
	// it. real/file2 is a file: the cleaned text of the second case does.
	for _, f := range []string{filepath.Join(base, "file"), filepath.Join(real, "file2")} {
		if err := os.WriteFile(f, []byte("not a directory\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	sep := string(filepath.Separator)
	for _, c := range []struct{ wd, rel, store string }{
		// As written: base/real/file/store. Folded: base/file/store, and
		// base/file is a file.
		{base, "link" + sep + ".." + sep + "file" + sep + "store", filepath.Join(real, "file", "store")},
		// As written and folded: base/file2/store. Cleaned: "../file2/store"
		// from base/real/child, and base/real/file2 is a file.
		{filepath.Join(base, "link"), ".." + sep + "link2" + sep + ".." + sep + "file2" + sep + "store", filepath.Join(base, "file2", "store")},
	} {
		t.Chdir(c.wd)
		_, err := absRoot(c.rel)
		if err == nil || errors.Is(err, errOtherReading) || !errors.Is(err, syscall.ENOTDIR) {
			t.Fatalf("%q: %v", c.rel, err)
		}
		if strings.Contains(err.Error(), base) || strings.Contains(err.Error(), c.rel) {
			t.Fatalf("%q: the refusal names a path: %v", c.rel, err)
		}
		if _, err := Open(context.Background(), c.rel); err == nil || !errors.Is(err, syscall.ENOTDIR) {
			t.Fatalf("open by %q: %v", c.rel, err)
		}
		if got := names(t, c.store); got != "" {
			t.Fatalf("after open by %q, the store holds: %s", c.rel, got)
		}
	}
}

// An absolute directory is taken as given: nothing is read at the path
// before the root is checked, so a spelling with a missing element before
// ".." is refused as the missing directory it is for the system, and the
// directory the folded text names is left alone (review H3).
func TestTheStoreTakesAnAbsoluteDirectoryAsGiven(t *testing.T) {
	base := t.TempDir()
	store := filepath.Join(base, "store")
	if err := os.Mkdir(store, 0o700); err != nil {
		t.Fatal(err)
	}
	sep := string(filepath.Separator)
	spelled := base + sep + "absent" + sep + ".." + sep + "store"
	if filepath.Clean(spelled) != store {
		t.Fatal(spelled)
	}
	_, err := Open(context.Background(), spelled)
	if err == nil || !strings.Contains(err.Error(), "does not exist") {
		t.Fatalf("open by the absolute spelling: %v", err)
	}
	if got := names(t, store); got != "" {
		t.Fatalf("the folded directory holds: %s", got)
	}
}
