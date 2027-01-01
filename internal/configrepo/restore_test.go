package configrepo

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/testprogram"
)

// history publishes three revisions and returns their commits: the basic
// files, then one changed and one added, then one removed.
func history(t *testing.T, s *Store, c *client) (first, second, third Staged) {
	t.Helper()
	c.revision(basic)
	first = publish(t, s, c, "")
	c.revision(map[string]string{
		"claude/settings.json": "{\n  \"theme\": \"light\"\n}\n",
		"shared/notes.md":      "# Notes\n",
		"codex/config.toml":    "model = \"x\"\n",
	})
	second = publish(t, s, c, first.Commit)
	c.revision(map[string]string{
		"claude/settings.json": "{\n  \"theme\": \"light\"\n}\n",
		"codex/config.toml":    "model = \"x\"\n",
	})
	third = publish(t, s, c, second.Commit)
	return first, second, third
}

func (s *Store) treeOf(t *testing.T, v view, commit string) string {
	t.Helper()
	out, err := s.git.run(context.Background(), v, nil, "rev-parse", "--verify", commit+"^{tree}")
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(out))
}

func waiting(t *testing.T, s *Store) []string {
	t.Helper()
	entries, err := os.ReadDir(s.stagingDir(testKey))
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return names
}

// ADR-017, decision 1: a rollback is a commit the server makes: the tree of
// the revision to restore, on the head. It waits like an uploaded commit
// and is published like one.
func TestRestoreMakesACommitOfTheOldContent(t *testing.T) {
	t.Parallel()
	s, c := newStore(t), newClient(t)
	ctx := context.Background()
	first, _, third := history(t, s, c)
	at := time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)
	still(s).now = fixedClock(at)

	staged, err := s.Restore(ctx, testKey, third.Commit, first.Commit, "configuration restored to revision 1")
	if err != nil {
		t.Fatalf("Restore: %v (%+v)", err, violationsOf(err))
	}
	if staged.Parent != third.Commit || staged.ManifestHash != first.ManifestHash || staged.PolicyVersion != PolicyVersion ||
		staged.Files != len(basic) {
		t.Fatalf("staged %+v, the revision to restore %+v", staged, first)
	}
	if staged.Commit == first.Commit || staged.Commit == third.Commit || !isObjectID(staged.Commit) {
		t.Fatalf("the commit is %q", staged.Commit)
	}
	// It is outside the repository, and nothing of the check is left.
	if inRepo(t, s, staged.Commit) {
		t.Fatal("a commit that was only made is in the repository")
	}
	// It is its request's own, and does not wait under its name.
	if got, err := s.Staged(testKey, staged.Commit); !errors.Is(err, ErrUnknownCommit) {
		t.Fatalf("Staged = %+v, %v", got, err)
	}
	if left, _ := filepath.Glob(filepath.Join(s.stagingDir(testKey), "*", "scan-*")); len(left) != 0 {
		t.Fatalf("the scan's copies were left behind: %v", left)
	}
	if got := waiting(t, s); len(got) != 1 || got[0] != filepath.Base(staged.work) || !strings.HasPrefix(got[0], incomingPrefix) {
		t.Fatalf("staging holds %v", got)
	}

	if err := s.PromoteRestored(ctx, testKey, staged); err != nil {
		t.Fatal(err)
	}
	repo := view{gitDir: s.repoDir(testKey)}
	// The very tree of the revision, not a copy that could differ.
	if got, want := s.treeOf(t, repo, staged.Commit), s.treeOf(t, repo, first.Commit); got != want {
		t.Fatalf("tree %s, want that of the first revision %s", got, want)
	}
	raw, err := s.git.run(ctx, repo, nil, "cat-file", "commit", staged.Commit)
	if err != nil {
		t.Fatal(err)
	}
	// One parent, the head; the four headers every commit has; the
	// server named as who made it, at the store's time.
	_, parents, ok := commitLinks(raw)
	if !ok || len(parents) != 1 || parents[0] != third.Commit {
		t.Fatalf("parents %v (headers ok: %v)", parents, ok)
	}
	who := fmt.Sprintf("aeos-control-plane <control-plane@aeos.invalid> %d +0000", at.Unix())
	for _, want := range []string{"\nauthor " + who + "\n", "\ncommitter " + who + "\n", "\n\nconfiguration restored to revision 1\n"} {
		if !strings.Contains(string(raw), want) {
			t.Errorf("the commit lacks %q:\n%s", want, raw)
		}
	}
	// What a Worker is sent holds the files of the first revision.
	pack, err := s.Pack(ctx, testKey, staged.Commit)
	if err != nil || len(pack) == 0 {
		t.Fatalf("Pack: %d bytes, %v", len(pack), err)
	}
	// The history is as it was.
	for _, old := range []Staged{first, third} {
		if !inRepo(t, s, old.Commit) {
			t.Fatalf("the commit %s is gone", old.Commit)
		}
	}
	// Promote does not move the head.
	if head, _ := s.Head(ctx, testKey); head != third.Commit {
		t.Fatalf("head = %q after Promote", head)
	}
}

// The same rollback asked twice within a second is the same commit: the
// one that waits stays.
func TestRestoreTwice(t *testing.T) {
	t.Parallel()
	s, c := newStore(t), newClient(t)
	ctx := context.Background()
	first, second, third := history(t, s, c)
	still(s).now = fixedClock(time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC))
	one, err := s.Restore(ctx, testKey, third.Commit, first.Commit, "configuration restored to revision 1")
	if err != nil {
		t.Fatal(err)
	}
	two, err := s.Restore(ctx, testKey, third.Commit, first.Commit, "configuration restored to revision 1")
	if err != nil || two.Staged != one.Staged || two.work == one.work {
		t.Fatalf("the same again: %+v, %v; first %+v", two, err, one)
	}
	// Another revision to restore is another commit.
	other, err := s.Restore(ctx, testKey, third.Commit, second.Commit, "configuration restored to revision 2")
	if err != nil || other.Commit == one.Commit || other.ManifestHash != second.ManifestHash {
		t.Fatalf("another revision: %+v, %v", other, err)
	}
	// Each has its own, and drops that and no other.
	if got := waiting(t, s); len(got) != 3 {
		t.Fatalf("staging holds %v", got)
	}
	s.Drop(one)
	s.Drop(other)
	s.Drop(Restored{})
	if got := waiting(t, s); len(got) != 1 {
		t.Fatalf("staging holds %v", got)
	}
	if err := s.PromoteRestored(ctx, testKey, two); err != nil {
		t.Fatal(err)
	}
}

// ADR-017, decision 1: a revision that holds what the head holds is not
// restored: the head itself, or an older one with the same files.
func TestRestoreOfWhatTheHeadHolds(t *testing.T) {
	t.Parallel()
	s, c := newStore(t), newClient(t)
	ctx := context.Background()
	first, _, third := history(t, s, c)
	if _, err := s.Restore(ctx, testKey, third.Commit, third.Commit, "m"); !errors.Is(err, ErrNothingToRestore) {
		t.Fatalf("the head itself: %v", err)
	}
	// A fourth revision with the files of the first.
	c.revision(basic)
	fourth := publish(t, s, c, third.Commit)
	if fourth.Commit == first.Commit {
		t.Fatal("the test made the same commit twice")
	}
	if _, err := s.Restore(ctx, testKey, fourth.Commit, first.Commit, "m"); !errors.Is(err, ErrNothingToRestore) {
		t.Fatalf("an older revision with the files of the head: %v", err)
	}
	if got := waiting(t, s); len(got) != 0 {
		t.Fatalf("staging holds %v", got)
	}
}

// laterScanner is the fake scanner with a rule that is added later: a
// content it let through is refused once strict is set.
type laterScanner struct {
	fakeScanner
	strict atomic.Bool
}

const laterMarker = "internal-codename"

func (l *laterScanner) scan(ctx context.Context, dir, rules string) ([]finding, error) {
	out, err := l.fakeScanner.scan(ctx, dir, rules)
	if err != nil || !l.strict.Load() {
		return out, err
	}
	err = filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for i, line := range strings.Split(string(raw), "\n") {
			if strings.Contains(line, laterMarker) {
				rel, _ := filepath.Rel(dir, path)
				out = append(out, finding{Rule: "later-rule", File: filepath.ToSlash(rel), Line: i + 1})
			}
		}
		return nil
	})
	return out, err
}

// ADR-017, decision 3 (the user's decision D24): what a revision holds is
// checked again by the rules of now. A content that was accepted then and
// is refused today cannot be restored, and nothing of the attempt is kept.
func TestRestoreChecksTheContentAgain(t *testing.T) {
	t.Parallel()
	scan := &laterScanner{}
	s, c := newStoreWith(t, scan), newClient(t)
	ctx := context.Background()
	c.revision(map[string]string{"a.md": "one\nthe " + laterMarker + " project\n", "b.md": "b\n"})
	first := publish(t, s, c, "")
	c.revision(map[string]string{"b.md": "b\n"})
	second := publish(t, s, c, first.Commit)
	c.revision(map[string]string{"b.md": "b\nmore\n"})
	third := publish(t, s, c, second.Commit)

	// Under the rules it was accepted by, it is restored.
	made, err := s.Restore(ctx, testKey, third.Commit, first.Commit, "configuration restored to revision 1")
	if err != nil {
		t.Fatalf("under the old rules: %v", err)
	}
	s.Drop(made)

	scan.strict.Store(true)
	calls := scan.calls
	_, err = s.Restore(ctx, testKey, third.Commit, first.Commit, "configuration restored to revision 1")
	got := violationsOf(err)
	if len(got) != 1 || got[0] != (Violation{Rule: "secret.later-rule", Path: "a.md", Line: 2}) {
		t.Fatalf("under the new rules: %v, violations %+v", err, got)
	}
	// Both scans ran: under neutral names and under the real ones.
	if scan.calls != calls+2 {
		t.Fatalf("%d scans, want 2", scan.calls-calls)
	}
	if left := waiting(t, s); len(left) != 0 {
		t.Fatalf("staging holds %v after a refusal", left)
	}
	// A revision without that content is restored under the new rules.
	if _, err := s.Restore(ctx, testKey, third.Commit, second.Commit, "configuration restored to revision 2"); err != nil {
		t.Fatalf("a revision the new rules allow: %v", err)
	}
	// A scan that fails restores nothing.
	scan.err = errors.New("the scanner is gone")
	if _, err := s.Restore(ctx, testKey, third.Commit, first.Commit, "m"); err == nil || len(violationsOf(err)) != 0 {
		t.Fatalf("with a scan that fails: %v", err)
	}
}

// The commit object itself is checked like an uploaded one: the message is
// part of what is published.
func TestRestoreChecksItsOwnCommit(t *testing.T) {
	t.Parallel()
	s, c := newStore(t), newClient(t)
	first, _, third := history(t, s, c)
	_, err := s.Restore(context.Background(), testKey, third.Commit, first.Commit, "see "+fakeMarker+"0123456789")
	got := violationsOf(err)
	if len(got) == 0 || got[0].Path != commitName {
		t.Fatalf("a message the rules refuse: %v, violations %+v", err, got)
	}
}

func TestRestoreNeedsCommitsOfTheRepository(t *testing.T) {
	t.Parallel()
	s, c := newStore(t), newClient(t)
	ctx := context.Background()
	first, _, third := history(t, s, c)
	unknown := strings.Repeat("ab", 20)
	for name, pair := range map[string][2]string{
		"an unknown head":      {unknown, first.Commit},
		"an unknown target":    {third.Commit, unknown},
		"no head":              {"", first.Commit},
		"a target that is not": {third.Commit, "main"},
		"a tree as the target": {third.Commit, s.treeOf(t, view{gitDir: s.repoDir(testKey)}, first.Commit)},
	} {
		_, err := s.Restore(ctx, testKey, pair[0], pair[1], "m")
		if err == nil || errors.Is(err, ErrNothingToRestore) || len(violationsOf(err)) != 0 {
			t.Errorf("%s: %v", name, err)
		}
	}
	if got := waiting(t, s); len(got) != 0 {
		t.Fatalf("staging holds %v", got)
	}
}

// stored says how many times each object is kept in the repository: once
// for each pack that holds it.
func stored(t *testing.T, s *Store) map[string]int {
	t.Helper()
	objects := filepath.Join(s.repoDir(testKey), "objects")
	if loose, _ := filepath.Glob(filepath.Join(objects, "[0-9a-f][0-9a-f]", "*")); len(loose) != 0 {
		t.Fatalf("the repository holds objects outside its packs: %v", loose)
	}
	indexes, err := filepath.Glob(filepath.Join(objects, "pack", "*.idx"))
	if err != nil || len(indexes) == 0 {
		t.Fatalf("the packs of the repository: %v, %v", indexes, err)
	}
	out := map[string]int{}
	for _, name := range indexes {
		index, err := os.Open(name)
		if err != nil {
			t.Fatal(err)
		}
		listing, err := s.git.run(context.Background(), view{gitDir: s.repoDir(testKey)}, index, "show-index")
		_ = index.Close()
		if err != nil {
			t.Fatal(err)
		}
		for _, line := range strings.Split(strings.TrimSpace(string(listing)), "\n") {
			fields := strings.Fields(line)
			if len(fields) < 2 || !isObjectID(fields[1]) {
				t.Fatalf("show-index said %q", line)
			}
			out[fields[1]]++
		}
	}
	return out
}

func twice(objects map[string]int) []string {
	var out []string
	for id, n := range objects {
		if n > 1 {
			out = append(out, id)
		}
	}
	return out
}

// A rollback is asked with a few bytes, so it must not cost the server the
// size of a revision: what it adds to the disk is the commit, and not a
// second copy of the files the commit brings back. (Found in review: the
// pack of "the commit, less its parent" holds every file the parent does
// not, although the repository has them from the revision restored.)
func TestARestoredCommitAddsOnlyItself(t *testing.T) {
	t.Parallel()
	s, c := newStore(t), newClient(t)
	ctx := context.Background()
	first, _, third := history(t, s, c)
	before := stored(t, s)
	if again := twice(before); len(again) != 0 {
		t.Fatalf("before any rollback %v are stored twice", again)
	}

	staged, err := s.Restore(ctx, testKey, third.Commit, first.Commit, "configuration restored to revision 1")
	if err != nil {
		t.Fatal(err)
	}
	// What was made is one object.
	var kept []string
	root := filepath.Join(staged.work, "objects")
	err = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			kept = append(kept, strings.TrimPrefix(path, root))
		}
		return err
	})
	if want := string(filepath.Separator) + filepath.Join(staged.Commit[:2], staged.Commit[2:]); err != nil || len(kept) != 1 || kept[0] != want {
		t.Fatalf("what waits: %v, %v; want the commit %s alone", kept, err, want)
	}
	if err := s.PromoteRestored(ctx, testKey, staged); err != nil {
		t.Fatal(err)
	}
	after := stored(t, s)
	if len(after) != len(before)+1 || after[staged.Commit] != 1 {
		t.Fatalf("the rollback added %d objects to the %d there were", len(after)-len(before), len(before))
	}
	if again := twice(after); len(again) != 0 {
		t.Fatalf("after the rollback %v are stored twice", again)
	}
	// A Worker that has nothing still gets the revision whole.
	if pack, err := s.Pack(ctx, testKey, staged.Commit); err != nil || len(pack) == 0 {
		t.Fatalf("Pack: %d bytes, %v", len(pack), err)
	}
	// Promoted again, as after a publication whose transaction failed: the
	// repository has it all, and nothing is written.
	if err := s.PromoteRestored(ctx, testKey, staged); err != nil {
		t.Fatalf("Promote of a commit the repository has: %v", err)
	}
	if again := stored(t, s); len(again) != len(after) || len(twice(again)) != 0 {
		t.Fatalf("promoted twice: %d objects, twice %v", len(again), twice(again))
	}
	if err := s.SetHead(ctx, testKey, staged.Commit); err != nil {
		t.Fatal(err)
	}
	s.Drop(staged)

	// An uploaded commit that brings a file of an earlier revision back
	// does not store that file a second time either. The client builds
	// on the head, which it fetches: the server made that commit.
	c.git("fetch", "--quiet", s.repoDir(testKey), "main")
	c.git("reset", "--quiet", "--hard", staged.Commit)
	c.revision(map[string]string{
		"claude/settings.json": basic["claude/settings.json"],
		"shared/notes.md":      basic["shared/notes.md"],
		"codex/config.toml":    "model = \"x\"\n",
	})
	publish(t, s, c, staged.Commit)
	if again := twice(stored(t, s)); len(again) != 0 {
		t.Fatalf("after an upload that brings a file back %v are stored twice", again)
	}
	if problems, err := s.git.run(ctx, view{gitDir: s.repoDir(testKey)}, nil, "fsck", "--strict", "--no-dangling"); err != nil {
		t.Fatalf("git fsck: %v\n%s", err, problems)
	}
}

// The objects a rollback reads are the repository's own. If one is gone,
// that is a fault of the server, not a content that breaks the rules: the
// caller is not told that the revision cannot be restored, and no refusal
// is recorded. (Found in review.)
func TestRestoreFromARepositoryThatLostAnObject(t *testing.T) {
	t.Parallel()
	s, c := newStore(t), newClient(t)
	ctx := context.Background()
	first, _, third := history(t, s, c)
	repo := view{gitDir: s.repoDir(testKey)}
	// The packs become single files, so that one object can be taken away.
	packs, err := filepath.Glob(filepath.Join(repo.gitDir, "objects", "pack", "*"))
	if err != nil || len(packs) == 0 {
		t.Fatalf("the packs: %v, %v", packs, err)
	}
	var contents [][]byte
	for _, name := range packs {
		if strings.HasSuffix(name, ".pack") {
			raw, err := os.ReadFile(name)
			if err != nil {
				t.Fatal(err)
			}
			contents = append(contents, raw)
		}
		if err := os.Remove(name); err != nil {
			t.Fatal(err)
		}
	}
	for _, raw := range contents {
		if _, err := s.git.run(ctx, repo, strings.NewReader(string(raw)), "unpack-objects", "-q"); err != nil {
			t.Fatal(err)
		}
	}
	out, err := s.git.run(ctx, repo, nil, "rev-parse", "--verify", first.Commit+":claude/settings.json")
	if err != nil {
		t.Fatal(err)
	}
	blob := strings.TrimSpace(string(out))
	if err := os.Remove(filepath.Join(repo.gitDir, "objects", blob[:2], blob[2:])); err != nil {
		t.Fatalf("take the file of the first revision away: %v", err)
	}

	_, err = s.Restore(ctx, testKey, third.Commit, first.Commit, "configuration restored to revision 1")
	if err == nil || len(violationsOf(err)) != 0 || errors.Is(err, ErrNothingToRestore) || errors.Is(err, ErrBusy) {
		t.Fatalf("a revision with a file that is gone: %v (%+v)", err, violationsOf(err))
	}
	if !strings.Contains(err.Error(), first.Commit) {
		t.Errorf("the error does not name the commit that is not whole: %v", err)
	}
	if got := waiting(t, s); len(got) != 0 {
		t.Fatalf("staging holds %v", got)
	}
}

// A rollback is a check like any other: it takes a turn, and gives up as
// an upload does.
func TestRestoreWaitsItsTurn(t *testing.T) {
	s, c := newStore(t), newClient(t)
	first, _, third := history(t, s, c)
	for range maxChecks {
		s.checks <- struct{}{}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	if _, err := s.Restore(ctx, testKey, third.Commit, first.Commit, "m"); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("with every place taken: %v", err)
	}
	still(s).turnWait = 100 * time.Millisecond
	if _, err := s.Restore(context.Background(), testKey, third.Commit, first.Commit, "m"); !errors.Is(err, ErrBusy) {
		t.Fatalf("with every place taken and the wait over: %v", err)
	}
	if got := waiting(t, s); len(got) != 0 {
		t.Fatalf("staging holds %v", got)
	}
	<-s.checks
	if _, err := s.Restore(context.Background(), testKey, third.Commit, first.Commit, "m"); err != nil {
		t.Fatalf("with a place free: %v", err)
	}
}

// olderGit makes the store run git as a release before 2.37.3 did for the
// door: one that reads the modes of a tree already tidied, so that its
// index-pack refuses no file mode. The stand-in is the same git with the
// --strict option left out of every command. It returns what undoes it.
func olderGit(t *testing.T, s *Store) (undo func()) {
	t.Helper()
	real := s.git.exec.Path
	quoted := "'" + strings.ReplaceAll(real, "'", `'\''`) + "'"
	script := "#!/bin/sh\nfor a do\n  shift\n  case $a in\n    --strict*) ;;\n    *) set -- \"$@\" \"$a\" ;;\n  esac\ndone\n" +
		"exec " + quoted + " \"$@\"\n"
	path := filepath.Join(t.TempDir(), "git")
	testprogram.Write(t, path, script)
	still(s).git.exec.Path = path
	return func() { still(s).git.exec.Path = real }
}

// oddRevision makes the client's next commit of files one whose tree gives
// the file odd the mode 100664: git reads it as 100644 everywhere but in
// the raw tree, and the door refuses it
// (TestReceiveRefusesAFileModeGitWouldTidy). odd is at the top or one
// directory down.
func oddRevision(c *client, files map[string]string, odd string) string {
	c.t.Helper()
	c.revision(files)
	// entries lists a tree of the client, the entry named name with the
	// mode 100664 and the one named dir with the tree sub.
	entries := func(treeish, name, dir, sub string) string {
		var out [][2]string
		for _, line := range strings.Split(c.git("ls-tree", treeish), "\n") {
			meta, path, _ := strings.Cut(line, "\t")
			fields := strings.Fields(meta)
			mode, id := strings.TrimPrefix(fields[0], "0"), fields[2]
			if path == name {
				mode = "100664"
			}
			if path == dir {
				id = sub
			}
			out = append(out, [2]string{mode + " " + path, id})
		}
		sortTree(out)
		return c.treeOf(out...)
	}
	dir, name, nested := strings.Cut(odd, "/")
	if !nested {
		return c.commitOf(entries("main", odd, "", ""))
	}
	return c.commitOf(entries("main", "", dir, entries("main:"+dir, name, "", "")))
}

// door lists what is left of the strict check's directory in staging.
func door(t *testing.T, s *Store) []string {
	t.Helper()
	left, err := filepath.Glob(filepath.Join(s.stagingDir(testKey), "*", "door"))
	if err != nil {
		t.Fatal(err)
	}
	return left
}

// ADR-017, decision 3 (D24) and ADR-030: a tree with a file mode that is
// not canonical, which a store run with a git before 2.37.3 let into the
// repository, is not restored, whether the file is at the top or in a
// directory. The answer is the one an upload of that tree gets today, and
// nothing changes: not the head, not the repository, not what waits.
// (Found in the review of P1-002B: ADR-028, limit 3.)
func TestRestoreChecksTheRawTreeAsTheDoorDoes(t *testing.T) {
	t.Parallel()
	for _, odd := range []string{"odd.md", "sub/odd.md"} {
		t.Run(odd, func(t *testing.T) {
			s, c := newStore(t), newClient(t)
			ctx := context.Background()
			repo := view{gitDir: s.repoDir(testKey)}
			made := oddRevision(c, map[string]string{"notes.md": "# Notes\n", odd: "x\n"}, odd)

			// Today's door refuses it.
			_, refused := s.Receive(ctx, testKey, "", bytes.NewReader(c.bundle("")))
			if got := rulesOrNil(refused); len(got) != 1 || got[0] != "bundle.invalid" {
				t.Fatalf("the upload of the tree: %v", refused)
			}
			// A store with an older git let it in, and it was published.
			undo := olderGit(t, s)
			oddStaged := publish(t, s, c, "")
			undo()
			if oddStaged.Commit != made {
				t.Fatalf("published %s, made %s", oddStaged.Commit, made)
			}
			if out, err := s.git.run(ctx, repo, nil, "-c", "fsck.badFilemode=error", "fsck", "--strict", "--no-dangling"); err == nil ||
				!strings.Contains(err.Error(), "badFilemode") {
				t.Fatalf("the repository does not hold the tree as an older git left it: %v %s", err, out)
			}
			// Later revisions, through today's door.
			c.revision(map[string]string{"notes.md": "# Notes\n\nmore\n"})
			second := publish(t, s, c, made)
			c.revision(map[string]string{"notes.md": "# Notes\n\nmore\n", "other.md": "o\n"})
			third := publish(t, s, c, second.Commit)

			before, was := stored(t, s), looksLike(s.root)
			_, err := s.Restore(ctx, testKey, third.Commit, made, "configuration restored to revision 1")
			if !reflect.DeepEqual(violationsOf(err), violationsOf(refused)) {
				t.Fatalf("the rollback to the tree: %v (%+v); the upload of it: %+v", err, violationsOf(err), violationsOf(refused))
			}
			if head, err := s.Head(ctx, testKey); err != nil || head != third.Commit {
				t.Fatalf("the head: %q, %v", head, err)
			}
			if got := waiting(t, s); len(got) != 0 {
				t.Fatalf("staging holds %v", got)
			}
			if after := stored(t, s); !reflect.DeepEqual(after, before) {
				t.Fatalf("the repository held %d objects and holds %d", len(before), len(after))
			}
			if fmt.Sprint(looksLike(s.root)) != fmt.Sprint(was) {
				t.Fatal("something of the check is left, or was changed")
			}

			// A revision whose tree is canonical is restored as before, also
			// in a repository that holds the other tree, and what waits holds
			// nothing of the check.
			staged, err := s.Restore(ctx, testKey, third.Commit, second.Commit, "configuration restored to revision 2")
			if err != nil {
				t.Fatalf("Restore of an ordinary revision: %v (%+v)", err, violationsOf(err))
			}
			if left := door(t, s); len(left) != 0 {
				t.Fatalf("the check's directory was left behind: %v", left)
			}
			if err := s.PromoteRestored(ctx, testKey, staged); err != nil {
				t.Fatal(err)
			}
			if err := s.SetHead(ctx, testKey, staged.Commit); err != nil {
				t.Fatal(err)
			}
			if got, want := s.treeOf(t, repo, staged.Commit), s.treeOf(t, repo, second.Commit); got != want {
				t.Fatalf("tree %s, want %s", got, want)
			}
		})
	}
}

// ADR-030, decision 2: the strict check is the first, as at the door, and
// it takes a turn like every check. A tree that both breaks a rule of
// today's check and has a mode that is not canonical gets the answer the
// door gives it; with every place taken it gets ErrBusy and no check.
func TestRestoreChecksTheRawTreeFirstAndInTurn(t *testing.T) {
	scan := &laterScanner{}
	s, c := newStoreWith(t, scan), newClient(t)
	ctx := context.Background()
	made := oddRevision(c, map[string]string{"notes.md": "the " + laterMarker + " project\n", "odd.md": "x\n"}, "odd.md")
	undo := olderGit(t, s)
	publish(t, s, c, "")
	undo()
	c.revision(map[string]string{"notes.md": "# Notes\n"})
	second := publish(t, s, c, made)
	scan.strict.Store(true)

	// The whole tree sent today: refused at the door.
	c.git("update-ref", "refs/heads/main", made)
	_, refused := s.Receive(ctx, testKey, "", bytes.NewReader(c.bundle("")))
	if got := rulesOrNil(refused); len(got) != 1 || got[0] != "bundle.invalid" {
		t.Fatalf("the upload of the tree: %v (%+v)", refused, violationsOf(refused))
	}
	_, err := s.Restore(ctx, testKey, second.Commit, made, "m")
	if !reflect.DeepEqual(violationsOf(err), violationsOf(refused)) {
		t.Fatalf("the rollback to the tree: %v (%+v)", err, violationsOf(err))
	}

	for range maxChecks {
		s.checks <- struct{}{}
	}
	still(s).turnWait = 100 * time.Millisecond
	if _, err := s.Restore(ctx, testKey, second.Commit, made, "m"); !errors.Is(err, ErrBusy) {
		t.Fatalf("with every place taken: %v (%+v)", err, violationsOf(err))
	}
	if left := waiting(t, s); len(left) != 0 {
		t.Fatalf("staging holds %v", left)
	}
}
