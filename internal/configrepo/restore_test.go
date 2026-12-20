package configrepo

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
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
	s, c := newStore(t), newClient(t)
	ctx := context.Background()
	first, _, third := history(t, s, c)
	at := time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)
	s.now = fixedClock(at)

	staged, err := s.Restore(ctx, testKey, third.Commit, first.Commit, "configuration restored to revision 1")
	if err != nil {
		t.Fatalf("Restore: %v (%+v)", err, violationsOf(err))
	}
	if staged.Parent != third.Commit || staged.ManifestHash != first.ManifestHash || staged.PolicyVersion != PolicyVersion ||
		staged.Files != len(basic) || !staged.StagedAt.Equal(at) {
		t.Fatalf("staged %+v, the revision to restore %+v", staged, first)
	}
	if staged.Commit == first.Commit || staged.Commit == third.Commit || !isObjectID(staged.Commit) {
		t.Fatalf("the commit is %q", staged.Commit)
	}
	// It waits outside the repository, and nothing of the check is left.
	if inRepo(t, s, staged.Commit) {
		t.Fatal("a commit that was only made is in the repository")
	}
	if got, err := s.Staged(testKey, staged.Commit); err != nil || got != staged {
		t.Fatalf("Staged = %+v, %v", got, err)
	}
	if left, _ := filepath.Glob(filepath.Join(s.stagingDir(testKey), "*", "scan-*")); len(left) != 0 {
		t.Fatalf("the scan's copies were left behind: %v", left)
	}
	if got := waiting(t, s); len(got) != 1 || got[0] != staged.Commit {
		t.Fatalf("staging holds %v", got)
	}

	if err := s.Promote(ctx, testKey, staged); err != nil {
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
	parents, ok := commitParents(raw)
	if !ok || len(parents) != 1 || parents[0] != third.Commit {
		t.Fatalf("parents %v (headers ok: %v)", parents, ok)
	}
	who := fmt.Sprintf("%s %d +0000", restorer, at.Unix())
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
	s, c := newStore(t), newClient(t)
	ctx := context.Background()
	first, second, third := history(t, s, c)
	s.now = fixedClock(time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC))
	one, err := s.Restore(ctx, testKey, third.Commit, first.Commit, "configuration restored to revision 1")
	if err != nil {
		t.Fatal(err)
	}
	two, err := s.Restore(ctx, testKey, third.Commit, first.Commit, "configuration restored to revision 1")
	if err != nil || two != one {
		t.Fatalf("the same again: %+v, %v; first %+v", two, err, one)
	}
	// Another revision to restore is another commit.
	other, err := s.Restore(ctx, testKey, third.Commit, second.Commit, "configuration restored to revision 2")
	if err != nil || other.Commit == one.Commit || other.ManifestHash != second.ManifestHash {
		t.Fatalf("another revision: %+v, %v", other, err)
	}
	if got := waiting(t, s); len(got) != 2 {
		t.Fatalf("staging holds %v", got)
	}
}

// ADR-017, decision 1: a revision that holds what the head holds is not
// restored: the head itself, or an older one with the same files.
func TestRestoreOfWhatTheHeadHolds(t *testing.T) {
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

func (l *laterScanner) scan(ctx context.Context, dir string) ([]finding, error) {
	out, err := l.fakeScanner.scan(ctx, dir)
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
	if _, err := s.Restore(ctx, testKey, third.Commit, first.Commit, "configuration restored to revision 1"); err != nil {
		t.Fatalf("under the old rules: %v", err)
	}
	for _, name := range waiting(t, s) {
		s.Discard(testKey, name)
	}

	scan.strict.Store(true)
	calls := scan.calls
	_, err := s.Restore(ctx, testKey, third.Commit, first.Commit, "configuration restored to revision 1")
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
	s, c := newStore(t), newClient(t)
	first, _, third := history(t, s, c)
	_, err := s.Restore(context.Background(), testKey, third.Commit, first.Commit, "see "+fakeMarker+"0123456789")
	got := violationsOf(err)
	if len(got) == 0 || got[0].Path != commitName {
		t.Fatalf("a message the rules refuse: %v, violations %+v", err, got)
	}
}

func TestRestoreNeedsCommitsOfTheRepository(t *testing.T) {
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
	s.turnWait = 100 * time.Millisecond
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
