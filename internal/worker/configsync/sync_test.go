package configsync

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"errors"
	"io/fs"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
	"testing"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/heracles-jo/ai-engineering-os/internal/configspec"
	"github.com/heracles-jo/ai-engineering-os/internal/configspec/spectest"
)

func TestAppliesTheHeadOfEachScope(t *testing.T) {
	e := newEnv(t)
	// Nothing published: nothing applied, and the Worker says so once.
	e.mustOnce()
	e.wantFiles(map[string]string{})
	e.wantReport(e.personal, Report{})
	e.wantReport(e.shared, Report{})
	if n := len(e.plane.reports); n != 2 {
		t.Fatalf("%d reports for two scopes with nothing in them", n)
	}
	e.mustOnce()
	if n := len(e.plane.reports); n != 2 {
		t.Fatalf("a look that changed nothing was reported: %d reports", n)
	}

	mine := e.plane.publish(e.personal, map[string]string{"claude/settings.json": "{\"a\":1}\n", "notes.md": "mine\n"})
	ours := e.plane.publish(e.shared, map[string]string{"codex/config.toml": "model = \"x\"\n"})
	e.mustOnce()
	e.wantFiles(map[string]string{
		"personal/claude/settings.json": "{\"a\":1}\n",
		"personal/notes.md":             "mine\n",
		"shared/codex/config.toml":      "model = \"x\"\n",
	})
	e.wantReport(e.personal, Report{AppliedRevisionID: mine.ID})
	e.wantReport(e.shared, Report{AppliedRevisionID: ours.ID})
	if l := e.ledger(e.personal); l.Seq != 1 || l.GitCommit != mine.GitCommit || len(l.Files) != 2 {
		t.Fatalf("the record of the personal scope: %+v", l)
	}
	// The manifest is the platform's and is not written to the directory.
	if _, err := os.Stat(e.path("personal/.aeos")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the manifest's directory was written: %v", err)
	}
	if _, err := os.Stat(e.path("personal/" + tmpDir)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the staging directory was left behind: %v", err)
	}

	// The next revision changes one file, removes one and adds one. A
	// directory that is left empty goes too.
	next := e.plane.publish(e.personal, map[string]string{"notes.md": "mine, again\n", "agents/review.md": "review\n"})
	e.mustOnce()
	e.wantFiles(map[string]string{
		"personal/notes.md":         "mine, again\n",
		"personal/agents/review.md": "review\n",
		"shared/codex/config.toml":  "model = \"x\"\n",
	})
	e.wantReport(e.personal, Report{AppliedRevisionID: next.ID})
	for _, dir := range e.dirs() {
		if dir == "personal/claude" {
			t.Fatal("the directory a removed file left empty is still there")
		}
	}
	// Each revision was fetched once.
	if len(e.plane.fetched) != 3 {
		t.Fatalf("fetched %d times for three revisions: %v", len(e.plane.fetched), e.plane.fetched)
	}

	// A Worker that starts again knows where it stands and fetches
	// nothing, and says where it stands to the stream it is on now.
	reports := len(e.plane.reports)
	e.syncer = e.newSyncer()
	e.mustOnce()
	if len(e.plane.fetched) != 3 {
		t.Fatal("a restart fetched a revision again")
	}
	if len(e.plane.reports) != reports+2 {
		t.Fatalf("a restart reported %d times, want once for each scope", len(e.plane.reports)-reports)
	}
	e.wantReport(e.personal, Report{AppliedRevisionID: next.ID})
}

// What a person changed in the directory, and what the platform did not
// put there, is never replaced or removed. In the shared scope that is
// all there is to it: it is only received (ADR-015). What the owner's own
// scope does with a change is in own_test.go.
func TestLeavesWhatWasChangedHere(t *testing.T) {
	e := newEnv(t)
	e.write("shared/local-only.md", "not the platform's\n")
	e.write("shared/taken.md", "was here before\n")
	first := e.plane.publish(e.shared, map[string]string{
		"keep.md": "v1\n", "edit.md": "v1\n", "gone.md": "v1\n", "gone-edited.md": "v1\n", "taken.md": "the platform's\n",
	})
	e.mustOnce()
	// A file that was there before the revision named it stays.
	e.wantFiles(map[string]string{
		"shared/local-only.md": "not the platform's\n", "shared/taken.md": "was here before\n",
		"shared/keep.md": "v1\n", "shared/edit.md": "v1\n", "shared/gone.md": "v1\n", "shared/gone-edited.md": "v1\n",
	})
	e.wantReport(e.shared, Report{AppliedRevisionID: first.ID, Drift: 1})

	e.write("shared/edit.md", "edited here\n")
	e.write("shared/gone-edited.md", "edited here\n")
	second := e.plane.publish(e.shared, map[string]string{
		"keep.md": "v2\n", "edit.md": "v2\n", "taken.md": "the platform's\n", "new.md": "v2\n",
	})
	e.mustOnce()
	e.wantFiles(map[string]string{
		"shared/local-only.md":  "not the platform's\n",
		"shared/taken.md":       "was here before\n",
		"shared/keep.md":        "v2\n",
		"shared/edit.md":        "edited here\n", // changed here: left
		"shared/gone-edited.md": "edited here\n", // removed by the revision, changed here: left, the user's now
		"shared/new.md":         "v2\n",
	})
	// taken.md and edit.md differ from the revision.
	e.wantReport(e.shared, Report{AppliedRevisionID: second.ID, Drift: 2})
	if l := e.ledger(e.shared); l.Drift != 2 {
		t.Fatalf("the record says %d files differ", l.Drift)
	}

	// The way to drop a difference is to remove the file: the revision's
	// is written at the next look.
	e.remove("shared/edit.md")
	e.remove("shared/taken.md")
	e.remove("shared/keep.md")
	e.mustOnce()
	e.wantFiles(map[string]string{
		"shared/local-only.md":  "not the platform's\n",
		"shared/taken.md":       "the platform's\n",
		"shared/keep.md":        "v2\n",
		"shared/edit.md":        "v2\n",
		"shared/gone-edited.md": "edited here\n",
		"shared/new.md":         "v2\n",
	})
	e.wantReport(e.shared, Report{AppliedRevisionID: second.ID})

	// A file the revision dropped and nobody changed goes with a later
	// revision; one that is the user's now is not looked at again.
	third := e.plane.publish(e.shared, map[string]string{"keep.md": "v2\n"})
	e.mustOnce()
	e.wantFiles(map[string]string{
		"shared/local-only.md": "not the platform's\n", "shared/gone-edited.md": "edited here\n", "shared/keep.md": "v2\n",
	})
	e.wantReport(e.shared, Report{AppliedRevisionID: third.ID})
}

// A revision is applied only as the Control Plane signed it.
func TestRefusesWhatIsNotSigned(t *testing.T) {
	other := spectest.NewAuthor(t)
	for name, tt := range map[string]struct {
		change func(e *env, head *Revision)
		rule   string
	}{
		"another number": {func(_ *env, h *Revision) { h.Seq = 9; h.ParentID = spectest.ID('r', 77) }, "signature.invalid"},
		"another commit": {func(e *env, h *Revision) {
			h.GitCommit, _ = e.plane.author.Commit("", map[string]string{"x.md": "x\n"})
		}, "signature.invalid"},
		"another manifest hash":  {func(_ *env, h *Revision) { h.ManifestHash = strings.Repeat("ab", 32) }, "signature.invalid"},
		"another revision id":    {func(_ *env, h *Revision) { h.ID = spectest.ID('r', 99) }, "signature.invalid"},
		"another policy version": {func(_ *env, h *Revision) { h.PolicyVersion = "2" }, "signature.invalid"},
		"a signature cut short":  {func(_ *env, h *Revision) { h.Signature = h.Signature[:32] }, "signature.invalid"},
		"no signature":           {func(_ *env, h *Revision) { h.Signature = nil }, "signature.invalid"},
		"a key that is not the Control Plane's": {func(e *env, h *Revision) {
			h.KeyID = other.KeyID
			h.Signature = other.Sign(e.plane.record(e.personal, *h))
		}, "signature.unknown_key"},
		"a key under another key's name": {func(e *env, h *Revision) {
			e.plane.keys[h.KeyID] = other.Public()
			h.Signature = other.Sign(e.plane.record(e.personal, *h))
		}, "signature.unknown_key"},
		"signed for another scope": {func(e *env, h *Revision) {
			rec := e.plane.record(e.personal, *h)
			rec.ScopeID = e.shared.ID
			h.Signature = e.plane.author.Sign(rec)
		}, "signature.invalid"},
		"signed for a scope of the other kind": {func(e *env, h *Revision) {
			rec := e.plane.record(e.personal, *h)
			rec.Kind = "tenant"
			h.Signature = e.plane.author.Sign(rec)
		}, "signature.invalid"},
		"signed without the kind of the scope, as the text was before": {func(e *env, h *Revision) {
			rec := e.plane.record(e.personal, *h)
			old := strings.Replace(string(rec.Bytes()), "-v2\n", "-v1\n", 1)
			old = strings.Replace(old, "kind:user\n", "", 1)
			h.Signature = ed25519.Sign(e.plane.author.Key, []byte(old))
		}, "signature.invalid"},
		"signed for another tenant": {func(e *env, h *Revision) {
			rec := e.plane.record(e.personal, *h)
			rec.TenantID = spectest.ID('t', 2)
			h.Signature = e.plane.author.Sign(rec)
		}, "signature.invalid"},
		"a field with a line break in it": {func(e *env, h *Revision) {
			h.PolicyVersion = "1\nseq:2"
			e.plane.resign(e.personal)
		}, "revision.malformed"},
		"a commit id that is none": {func(e *env, h *Revision) {
			h.GitCommit = "HEAD"
			e.plane.resign(e.personal)
		}, "revision.malformed"},
		"a manifest hash in capitals": {func(e *env, h *Revision) {
			h.ManifestHash = strings.ToUpper(h.ManifestHash)
		}, "revision.malformed"},
		"a first revision with a parent": {func(e *env, h *Revision) {
			h.ParentID = spectest.ID('r', 5)
			e.plane.resign(e.personal)
		}, "revision.malformed"},
	} {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t)
			head := e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n"})
			tt.change(e, head)
			if got := e.reason(e.personal); got != tt.rule {
				t.Fatalf("refused for %q, want %s", got, tt.rule)
			}
			e.wantFiles(map[string]string{})
			e.wantReport(e.personal, Report{Failed: true, FailedRevisionID: head.ID, Reason: tt.rule})
			if len(e.plane.fetched) != 0 {
				t.Fatal("a revision that is not signed was fetched")
			}
			// The refusal is remembered: the same head is not judged
			// again, also after a restart.
			e.syncer = e.newSyncer()
			if got := e.reason(e.personal); got != tt.rule {
				t.Fatalf("second look: refused for %q", got)
			}
			if len(e.plane.fetched) != 0 {
				t.Fatal("a refused revision was fetched after a restart")
			}
			if l := e.ledger(e.personal); l.Refused == nil || l.Refused.RevisionID != head.ID || l.Refused.Reason != tt.rule {
				t.Fatalf("the refusal is not in the record: %+v", l.Refused)
			}
		})
	}
}

// ADR-016: the signature names the kind of the scope. A Worker that is
// shown the shared scope as its owner's own (the kind was changed in the
// database) does not put the shared files into the owner's directory, from
// where it would publish them, and the other way round.
func TestAScopeShownAsAnotherKind(t *testing.T) {
	for _, tt := range []struct {
		name string
		real func(e *env) *Scope
		as   string
	}{
		{"the shared scope as the owner's own", func(e *env) *Scope { return e.shared }, "user"},
		{"the owner's own scope as the shared one", func(e *env) *Scope { return e.personal }, "tenant"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			e := newEnv(t)
			sc := tt.real(e)
			head := e.plane.publish(sc, map[string]string{"notes.md": "v1\n"})
			// The scope is shown as the other kind, alone: a Worker
			// follows one scope of a kind.
			shown := *sc
			shown.Kind = tt.as
			e.plane.scopes = []*Scope{&shown}
			if got := e.reason(&shown); got != "signature.invalid" {
				t.Fatalf("refused for %q, want signature.invalid", got)
			}
			e.wantFiles(map[string]string{})
			e.wantReport(&shown, Report{Failed: true, FailedRevisionID: head.ID, Reason: "signature.invalid"})
			if len(e.plane.fetched) != 0 || len(e.plane.published) != 0 {
				t.Fatal("a scope shown as another kind was fetched or published to")
			}
			// Files that are in the directory are not sent to it either.
			e.write(kindDirs[tt.as]+"/mine.md", "mine\n")
			e.looks(3)
			if len(e.plane.published) != 0 {
				t.Fatal("a Worker published to a scope whose head it refuses")
			}
		})
	}
}

// The line of a scope only grows: an older revision shown again, or
// another under the applied number, is refused though it is signed.
func TestRefusesToGoBack(t *testing.T) {
	e := newEnv(t)
	first := *e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n"})
	second := e.plane.publish(e.personal, map[string]string{"notes.md": "v2\n"})
	e.mustOnce()
	e.wantFiles(map[string]string{"personal/notes.md": "v2\n"})

	e.personal.Head = &first
	e.mustOnce()
	e.wantFiles(map[string]string{"personal/notes.md": "v2\n"})
	e.wantReport(e.personal, Report{AppliedRevisionID: second.ID, Failed: true, FailedRevisionID: first.ID, Reason: "revision.older_than_applied"})

	// Another revision under the number that is applied.
	commit, hash := e.plane.author.Commit(first.GitCommit, map[string]string{"notes.md": "another v2\n"})
	e.personal.Head = &first
	fork := e.plane.head(e.personal, commit, hash)
	if fork.Seq != second.Seq {
		t.Fatalf("the test's fork has number %d", fork.Seq)
	}
	e.mustOnce()
	e.wantFiles(map[string]string{"personal/notes.md": "v2\n"})
	e.wantReport(e.personal, Report{AppliedRevisionID: second.ID, Failed: true, FailedRevisionID: fork.ID, Reason: "revision.replaced"})

	// The line goes on from what is applied: that is taken.
	e.personal.Head = second
	third := e.plane.publish(e.personal, map[string]string{"notes.md": "v3\n"})
	e.mustOnce()
	e.wantFiles(map[string]string{"personal/notes.md": "v3\n"})
	e.wantReport(e.personal, Report{AppliedRevisionID: third.ID})
}

// A revision does not change. The applied revision shown with another
// commit is somebody changing what is said of it: nothing is fetched and
// the directory stays as it is, and when the head is as it was the Worker
// says so again.
func TestTheAppliedRevisionShownWithAnotherCommit(t *testing.T) {
	e := newEnv(t)
	first := *e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n"})
	second := *e.plane.publish(e.personal, map[string]string{"notes.md": "v2\n"})
	e.mustOnce()
	fetched := len(e.plane.fetched)

	changed := second
	changed.GitCommit = first.GitCommit
	e.personal.Head = &changed
	e.mustOnce()
	e.wantFiles(map[string]string{"personal/notes.md": "v2\n"})
	e.wantReport(e.personal, Report{AppliedRevisionID: second.ID, Failed: true, FailedRevisionID: second.ID, Reason: "revision.replaced"})
	if len(e.plane.fetched) != fetched {
		t.Fatal("the changed head was fetched")
	}
	// Signed anew for the other commit, it is still another revision
	// under the applied number.
	e.plane.resign(e.personal)
	e.mustOnce()
	e.wantFiles(map[string]string{"personal/notes.md": "v2\n"})
	e.wantReport(e.personal, Report{AppliedRevisionID: second.ID, Failed: true, FailedRevisionID: second.ID, Reason: "revision.replaced"})

	e.personal.Head = &second
	e.mustOnce()
	e.wantReport(e.personal, Report{AppliedRevisionID: second.ID})
	if l := e.ledger(e.personal); l.Refused != nil {
		t.Fatalf("the refusal of a head that is no longer shown is still in the record: %+v", l.Refused)
	}
}

// A refusal is remembered for what the head said. A head that says
// something else is judged anew, and after a while so is the same one.
func TestARefusalIsOfWhatTheHeadSaid(t *testing.T) {
	e := newEnv(t)
	now := time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)
	e.syncer.now = func() time.Time { return now }
	head := e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n"})
	good := e.plane.packs[head.GitCommit]
	other, _ := e.plane.author.Commit("", map[string]string{"other.md": "other\n"})
	e.plane.packs[head.GitCommit] = e.plane.author.Pack(other)
	if got := e.reason(e.personal); got != "revision.missing" {
		t.Fatalf("refused for %q", got)
	}
	// The Control Plane's repository is repaired. The Worker does not
	// ask again at once, nor just short of the wait; then it does.
	e.plane.packs[head.GitCommit] = good
	for _, later := range []time.Duration{0, refusalRetry - time.Second} {
		now = now.Add(later)
		e.mustOnce()
		if len(e.plane.fetched) != 1 {
			t.Fatalf("after %s the refused head was fetched again", later)
		}
	}
	now = now.Add(time.Second)
	e.mustOnce()
	e.wantFiles(map[string]string{"personal/notes.md": "v1\n"})
	e.wantReport(e.personal, Report{AppliedRevisionID: head.ID})

	// A clock that went back does not hold a refusal for longer: a
	// refusal from what is now the future is not waited out.
	bad := e.plane.publish(e.personal, map[string]string{"notes.md": "v1b\n"})
	sound := e.plane.packs[bad.GitCommit]
	e.plane.packs[bad.GitCommit] = e.plane.author.Pack(other)
	if got := e.reason(e.personal); got != "revision.missing" {
		t.Fatalf("refused for %q", got)
	}
	e.plane.packs[bad.GitCommit] = sound
	now = now.Add(-24 * time.Hour)
	e.mustOnce()
	e.wantFiles(map[string]string{"personal/notes.md": "v1b\n"})
	e.wantReport(e.personal, Report{AppliedRevisionID: bad.ID})

	// A head refused for its signature, shown again with the right one.
	next := e.plane.publish(e.personal, map[string]string{"notes.md": "v2\n"})
	signature := next.Signature
	next.Signature = append([]byte(nil), signature...)
	next.Signature[0] ^= 1
	if got := e.reason(e.personal); got != "signature.invalid" {
		t.Fatalf("refused for %q", got)
	}
	next.Signature = signature
	e.mustOnce()
	e.wantFiles(map[string]string{"personal/notes.md": "v2\n"})
	e.wantReport(e.personal, Report{AppliedRevisionID: next.ID})
	if l := e.ledger(e.personal); l.Refused != nil {
		t.Fatalf("the record still holds a refusal: %+v", l.Refused)
	}
}

func TestStatement(t *testing.T) {
	base := Revision{ID: "a", Seq: 1, ParentID: "b", GitCommit: "c", ManifestHash: "d", PolicyVersion: "e", KeyID: "f", Signature: []byte("g")}
	key := ed25519.PublicKey("k")
	statement := func(r Revision) string { return statement(r, key) }
	seen := map[string]string{statement(base): "the same"}
	for name, change := range map[string]func(r *Revision){
		"id": func(r *Revision) { r.ID = "x" }, "seq": func(r *Revision) { r.Seq = 2 }, "parent": func(r *Revision) { r.ParentID = "x" },
		"commit": func(r *Revision) { r.GitCommit = "x" }, "manifest": func(r *Revision) { r.ManifestHash = "x" },
		"policy": func(r *Revision) { r.PolicyVersion = "x" }, "key": func(r *Revision) { r.KeyID = "x" },
		"signature": func(r *Revision) { r.Signature = []byte("x") },
		// Fields that run into each other must not read the same.
		"a field moved into the next": func(r *Revision) { r.ID, r.ParentID = "a\n1:b", "" },
		"the id and the seq swapped":  func(r *Revision) { r.ID, r.ParentID = "", "ab" },
	} {
		r := base
		change(&r)
		if other, dup := seen[statement(r)]; dup {
			t.Errorf("a head with another %s says the same as %s", name, other)
		}
		seen[statement(r)] = name
	}
	if statement(base) != statement(base) {
		t.Fatal("the statement of a head is not stable")
	}
	// The key shown for the head is part of what a judgement rests on.
	for name, other := range map[string]ed25519.PublicKey{"no key": nil, "another key": ed25519.PublicKey("x")} {
		if got := statementWith(base, other); seen[got] != "" {
			t.Errorf("a head shown with %s says the same as %s", name, seen[got])
		} else {
			seen[got] = name
		}
	}
	moved := base
	moved.Signature, key = []byte("g\n1:k"), nil
	if got := statement(moved); seen[got] != "" {
		t.Errorf("a signature that runs into the key says the same as %s", seen[got])
	}
}

func statementWith(r Revision, key ed25519.PublicKey) string { return statement(r, key) }

// A head refused because its key was not shown is judged again as soon as
// the key is: the Worker does not wait out the refusal.
func TestARefusalForAKeyThatWasNotShown(t *testing.T) {
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	head := e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n"})
	keys := e.plane.keys
	e.plane.keys = map[string]ed25519.PublicKey{}
	if got := e.reason(e.personal); got != "signature.unknown_key" {
		t.Fatalf("refused for %q", got)
	}
	e.mustOnce()
	if l := e.ledger(e.personal); l.Refused == nil || len(e.plane.reports) != 1 {
		t.Fatalf("the refusal was not remembered: %+v, %d reports", l.Refused, len(e.plane.reports))
	}
	e.plane.keys = keys
	e.mustOnce()
	e.wantFiles(map[string]string{"personal/notes.md": "v1\n"})
	e.wantReport(e.personal, Report{AppliedRevisionID: head.ID})
}

// A revision is sent whole. A pack that leaves out what the Worker has of
// an older revision reads well enough while the older pack is there; it is
// refused, because that pack goes when the revision is applied.
func TestAPackMustHoldTheRevisionWhole(t *testing.T) {
	e := newEnv(t)
	now := time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)
	e.syncer.now = func() time.Time { return now }
	e.plane.scopes = []*Scope{e.shared}
	first := e.plane.publish(e.shared, map[string]string{"a.md": "a1\n", "b.md": "b1\n"})
	e.mustOnce()
	second := e.plane.publish(e.shared, map[string]string{"a.md": "a2\n", "b.md": "b1\n"})
	whole := e.plane.packs[second.GitCommit]
	e.plane.packs[second.GitCommit] = e.plane.author.PackWithout(second.GitCommit, "b.md")
	if got := e.reason(e.shared); got != "pack.incomplete" {
		t.Fatalf("refused for %q", got)
	}
	e.wantFiles(map[string]string{"shared/a.md": "a1\n", "shared/b.md": "b1\n"})
	e.wantReport(e.shared, Report{AppliedRevisionID: first.ID, Failed: true, FailedRevisionID: second.ID, Reason: "pack.incomplete"})
	if n := e.packs(e.shared); n != 1 {
		t.Fatalf("the Worker's repository holds %d packs, want that of the applied revision", n)
	}
	// The applied revision is still all there: a file that goes missing
	// is written again from it.
	e.remove("shared/b.md")
	e.mustOnce()
	e.wantFiles(map[string]string{"shared/a.md": "a1\n", "shared/b.md": "b1\n"})

	// Sent whole, it is applied, and what it shares with the first
	// revision is in its own pack: the first one's is gone.
	e.plane.packs[second.GitCommit] = whole
	now = now.Add(refusalRetry)
	e.mustOnce()
	e.wantReport(e.shared, Report{AppliedRevisionID: second.ID})
	e.remove("shared/b.md")
	e.mustOnce()
	e.wantFiles(map[string]string{"shared/a.md": "a2\n", "shared/b.md": "b1\n"})
	if n := e.packs(e.shared); n != 1 {
		t.Fatalf("the Worker's repository holds %d packs", n)
	}

	// A Worker that has nothing cannot read such a revision at all: the
	// tree names a file that is nowhere.
	fresh := newEnv(t)
	head := fresh.plane.publish(fresh.personal, map[string]string{"a.md": "a1\n", "b.md": "b1\n"})
	fresh.plane.packs[head.GitCommit] = fresh.plane.author.PackWithout(head.GitCommit, "b.md")
	if got := fresh.reason(fresh.personal); got != "tree.invalid" {
		t.Fatalf("a Worker with nothing refused for %q", got)
	}
	fresh.wantFiles(map[string]string{})
}

// git is asked to check every object of a pack, not only to store it. A
// commit git calls broken is refused, though its tree and its manifest are
// in order and it is signed.
func TestRefusesObjectsGitCallsBroken(t *testing.T) {
	e := newEnv(t)
	sound, hash := e.plane.author.Commit("", map[string]string{"notes.md": "v1\n"})
	head := e.plane.head(e.personal, e.plane.author.CommitWithoutAuthor(sound), hash)
	if got := e.reason(e.personal); got != "pack.invalid" {
		t.Fatalf("refused for %q", got)
	}
	e.wantFiles(map[string]string{})
	e.wantReport(e.personal, Report{Failed: true, FailedRevisionID: head.ID, Reason: "pack.invalid"})
}

// A repository the Worker cannot write to fails git as a bad pack does. It
// is not the revision's fault: nothing is said against the revision, and
// it is applied when the repository can be written again.
func TestARepositoryThatCannotBeWrittenIsNotTheRevisionsFault(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root writes where it is not allowed to")
	}
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	first := e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n"})
	e.mustOnce()
	packs := filepath.Join(e.stateDir, ledgerDir, e.personal.ID, repoDir, "objects", "pack")
	if err := os.Chmod(packs, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(packs, 0o700) })
	second := e.plane.publish(e.personal, map[string]string{"notes.md": "v2\n"})
	e.mustOnce()
	e.wantReport(e.personal, Report{AppliedRevisionID: first.ID, Failed: true, FailedRevisionID: second.ID, Reason: "apply.failed"})
	if l := e.ledger(e.personal); l.Refused != nil {
		t.Fatalf("the revision was refused: %+v", l.Refused)
	}
	if err := os.Chmod(packs, 0o700); err != nil {
		t.Fatal(err)
	}
	e.mustOnce()
	e.wantFiles(map[string]string{"personal/notes.md": "v2\n"})
	e.wantReport(e.personal, Report{AppliedRevisionID: second.ID})
}

// One process follows with a state directory at a time.
func TestOneProcessAtATime(t *testing.T) {
	e := newEnv(t)
	head := e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n"})
	unlock, err := lockDir(filepath.Join(e.stateDir, ledgerDir))
	if err != nil {
		t.Fatal(err)
	}
	if err := e.once(); !errors.Is(err, ErrBusy) {
		t.Fatalf("a look while another holds the lock: %v", err)
	}
	e.wantFiles(map[string]string{})
	if len(e.plane.reports) != 0 || len(e.plane.fetched) != 0 {
		t.Fatal("a Worker that did not have the lock asked or reported")
	}
	unlock()
	e.mustOnce()
	e.wantFiles(map[string]string{"personal/notes.md": "v1\n"})
	e.wantReport(e.personal, Report{AppliedRevisionID: head.ID})
	// The lock is no scope: the status does not trip over it.
	if st, err := ReadStatus(e.stateDir); err != nil || len(st) != 1 {
		t.Fatalf("status: %+v, %v", st, err)
	}
}

// A Worker checks what a revision holds itself: it does not count on the
// Control Plane having done so.
func TestRefusesContentThatBreaksTheRules(t *testing.T) {
	manifestOf := func(files map[string]string) spectest.Entry {
		contents := map[string][]byte{}
		for p, c := range files {
			contents[p] = []byte(c)
		}
		raw, _ := configspec.BuildManifest(contents)
		return spectest.Entry{Path: configspec.ManifestPath, Content: string(raw)}
	}
	plain := map[string]string{"notes.md": "v1\n"}
	for name, tt := range map[string]struct {
		entries []spectest.Entry
		rule    string
	}{
		"a link":        {[]spectest.Entry{manifestOf(plain), {Path: "notes.md", Mode: "120000", Content: "/etc/passwd"}}, "tree.mode"},
		"an executable": {[]spectest.Entry{manifestOf(plain), {Path: "notes.md", Mode: "100755", Content: "v1\n"}}, "tree.mode"},
		"a submodule":   {[]spectest.Entry{manifestOf(plain), {Path: "notes.md", Mode: "160000"}}, "tree.mode"},
		"a hidden file": {[]spectest.Entry{manifestOf(map[string]string{".ssh/config": "x\n"}), {Path: ".ssh/config", Content: "x\n"}}, "path.hidden"},
		"a second file in the platform's directory": {[]spectest.Entry{manifestOf(plain), {Path: "notes.md", Content: "v1\n"}, {Path: ".aeos/other.json", Content: "{}\n"}}, "path.hidden"},
		"a name with a space":                       {[]spectest.Entry{manifestOf(map[string]string{"my notes.md": "x\n"}), {Path: "my notes.md", Content: "x\n"}}, "path.charset"},
		"a name Windows keeps":                      {[]spectest.Entry{manifestOf(map[string]string{"NUL.txt": "x\n"}), {Path: "NUL.txt", Content: "x\n"}}, "path.reserved"},
		"a credential by its name":                  {[]spectest.Entry{manifestOf(map[string]string{"codex/auth.json": "{}\n"}), {Path: "codex/auth.json", Content: "{}\n"}}, "path.secret_name"},
		"names that differ in case only": {[]spectest.Entry{
			manifestOf(map[string]string{"Notes.md": "a\n", "notes.md": "b\n"}), {Path: "Notes.md", Content: "a\n"}, {Path: "notes.md", Content: "b\n"}}, "path.case_conflict"},
		"no manifest":                               {[]spectest.Entry{{Path: "notes.md", Content: "v1\n"}}, "manifest.missing"},
		"a file the manifest does not name":         {[]spectest.Entry{manifestOf(plain), {Path: "notes.md", Content: "v1\n"}, {Path: "extra.md", Content: "x\n"}}, "manifest.entries"},
		"a file the manifest names is not there":    {[]spectest.Entry{manifestOf(map[string]string{"notes.md": "v1\n", "more.md": "x\n"}), {Path: "notes.md", Content: "v1\n"}}, "manifest.entries"},
		"a file that is not what the manifest says": {[]spectest.Entry{manifestOf(plain), {Path: "notes.md", Content: "something else\n"}}, "manifest.hash_mismatch"},
		"a manifest that is not JSON":               {[]spectest.Entry{{Path: configspec.ManifestPath, Content: "not json"}, {Path: "notes.md", Content: "v1\n"}}, "manifest.invalid"},
		"a file larger than a file may be": {[]spectest.Entry{
			manifestOf(map[string]string{"big.md": strings.Repeat("x", configspec.MaxFileBytes+1)}), {Path: "big.md", Content: strings.Repeat("x", configspec.MaxFileBytes+1)}}, "file.too_large"},
	} {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t)
			good := e.plane.publish(e.personal, map[string]string{"notes.md": "good\n"})
			e.mustOnce()

			commit := e.plane.author.CommitEntries(good.GitCommit, tt.entries)
			// The Control Plane signs the hash of whatever manifest the
			// commit has, so that only the content is at fault.
			var hash [32]byte
			for _, entry := range tt.entries {
				if entry.Path == configspec.ManifestPath {
					hash = sha256Sum(entry.Content)
				}
			}
			bad := e.plane.head(e.personal, commit, hash)
			if got := e.reason(e.personal); got != tt.rule {
				t.Fatalf("refused for %q, want %s", got, tt.rule)
			}
			e.wantFiles(map[string]string{"personal/notes.md": "good\n"})
			e.wantReport(e.personal, Report{AppliedRevisionID: good.ID, Failed: true, FailedRevisionID: bad.ID, Reason: tt.rule})
			fetched := len(e.plane.fetched)
			if got := e.reason(e.personal); got != tt.rule || len(e.plane.fetched) != fetched {
				t.Fatalf("second look: refused for %q, fetched %d more times", got, len(e.plane.fetched)-fetched)
			}

			// A sound revision after it is applied.
			next := e.plane.publish(e.personal, map[string]string{"notes.md": "good again\n"})
			e.mustOnce()
			e.wantFiles(map[string]string{"personal/notes.md": "good again\n"})
			e.wantReport(e.personal, Report{AppliedRevisionID: next.ID})
		})
	}
}

// A revision checked under rules this build does not know is not applied,
// though it is signed: the Worker cannot check it itself.
func TestRefusesAPolicyVersionItDoesNotKnow(t *testing.T) {
	e := newEnv(t)
	head := e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n"})
	head.PolicyVersion = "2"
	e.plane.resign(e.personal)
	if got := e.reason(e.personal); got != "policy.unknown_version" {
		t.Fatalf("refused for %q", got)
	}
	e.wantFiles(map[string]string{})
}

func TestRefusesAManifestThatIsNotTheSignedOne(t *testing.T) {
	e := newEnv(t)
	commit, _ := e.plane.author.Commit("", map[string]string{"notes.md": "v1\n"})
	head := e.plane.head(e.personal, commit, sha256Sum("another manifest"))
	e.mustOnce()
	e.wantFiles(map[string]string{})
	e.wantReport(e.personal, Report{Failed: true, FailedRevisionID: head.ID, Reason: "manifest.not_the_signed_one"})
}

// What arrives as the pack is read before git reads it, and must hold the
// commit that was asked for.
func TestRefusesAPackThatIsNotTheRevision(t *testing.T) {
	for name, tt := range map[string]struct {
		pack func(e *env, good []byte) []byte
		rule string
	}{
		"not a pack":         {func(*env, []byte) []byte { return []byte("not a pack at all") }, "pack.invalid"},
		"nothing":            {func(*env, []byte) []byte { return nil }, "pack.invalid"},
		"a pack cut short":   {func(_ *env, good []byte) []byte { return good[:len(good)-7] }, "pack.invalid"},
		"bytes after a pack": {func(_ *env, good []byte) []byte { return append(append([]byte(nil), good...), "more"...) }, "pack.invalid"},
		"a byte changed":     {func(_ *env, good []byte) []byte { b := append([]byte(nil), good...); b[len(b)/2] ^= 0x40; return b }, "pack.invalid"},
		"the pack of another commit": {func(e *env, _ []byte) []byte {
			other, _ := e.plane.author.Commit("", map[string]string{"other.md": "other\n"})
			return e.plane.author.Pack(other)
		}, "revision.missing"},
		// Refused by the Worker's own reading of the pack, before git
		// unpacks anything: git would take it.
		"an object larger than an object may be": {func(e *env, _ []byte) []byte {
			big, _ := e.plane.author.Commit("", map[string]string{"big.md": strings.Repeat("x", configspec.MaxObjectBytes+1)})
			return e.plane.author.Pack(big)
		}, "pack.object_too_large"},
		"a tag in the pack": {func(e *env, good []byte) []byte {
			commit, _ := e.plane.author.Commit("", map[string]string{"notes.md": "v1\n"})
			return e.plane.author.PackWithTag(commit)
		}, "pack.invalid"},
	} {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t)
			head := e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n"})
			e.plane.packs[head.GitCommit] = tt.pack(e, e.plane.packs[head.GitCommit])
			if got := e.reason(e.personal); got != tt.rule {
				t.Fatalf("refused for %q, want %s", got, tt.rule)
			}
			e.wantFiles(map[string]string{})
			e.wantReport(e.personal, Report{Failed: true, FailedRevisionID: head.ID, Reason: tt.rule})
		})
	}
}

// A revision that cannot be fetched now is not refused for good: the
// Worker asks again.
func TestAFetchThatFailsIsTriedAgain(t *testing.T) {
	e := newEnv(t)
	head := e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n"})
	var logs bytes.Buffer
	e.syncer.log = slog.New(slog.NewJSONHandler(&logs, nil))
	// Neither the report nor the log should include the upstream message.
	// The log says what kind of failure it was: docs/runbooks/RECOVERY.md
	// sends the operator to this line for the cause of apply.failed. It is
	// written once for as long as the cause is the same, and again when
	// the cause is another: the last line is the cause there is now.
	const said = "private-fixture"
	notApplied := func() []string {
		var lines []string
		for _, line := range strings.Split(logs.String(), "\n") {
			if strings.Contains(line, `"msg":"a revision was not applied"`) {
				lines = append(lines, line)
			}
		}
		return lines
	}
	for i, look := range []struct {
		err   error
		class string
		lines int
	}{
		{status.Error(codes.NotFound, said), "rpc.NotFound", 1},
		{status.Error(codes.NotFound, said), "rpc.NotFound", 1}, // the same cause: not again
		{errors.New(said), "internal", 2},
		{&fs.PathError{Op: "write", Path: "/" + said, Err: syscall.ENOSPC}, "fs.no_space", 3},
		{status.Error(codes.NotFound, said), "rpc.NotFound", 4}, // a cause that was there before
	} {
		e.plane.fetchErr = look.err
		e.mustOnce()
		lines := notApplied()
		if len(lines) != look.lines || !strings.Contains(lines[len(lines)-1], `"errorClass":"`+look.class+`"`) || strings.Contains(logs.String(), said) {
			t.Fatalf("look %d: expected %d lines, the last of the class %s, and nothing of the error's text:\n%s", i+1, look.lines, look.class, logs.String())
		}
	}
	e.wantReport(e.personal, Report{Failed: true, FailedRevisionID: head.ID, Reason: "apply.failed"})
	if l := e.ledger(e.personal); l.Refused != nil {
		t.Fatalf("a failure of the network was remembered as a refusal: %+v", l.Refused)
	}
	e.plane.fetchErr = nil
	e.mustOnce()
	e.wantFiles(map[string]string{"personal/notes.md": "v1\n"})
	e.wantReport(e.personal, Report{AppliedRevisionID: head.ID})
}

// The line of a failure does not wait for the report of it (the third
// review's L-13). With the network down the report does not arrive, and
// the failure is still logged once and not at every look. A failure that
// was over and is there again is another, and is logged again.
func TestAFailureIsLoggedOnceWhateverBecomesOfItsReport(t *testing.T) {
	e := newEnv(t)
	first := *e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n"})
	second := *e.plane.publish(e.personal, map[string]string{"notes.md": "v2\n"})
	e.mustOnce()
	var logs bytes.Buffer
	e.syncer.log = slog.New(slog.NewJSONHandler(&logs, nil))
	lines := func(message string) int { return strings.Count(logs.String(), `"msg":"`+message+`"`) }
	down := errors.New("the network is down")

	// A refusal: the older revision is shown again.
	e.personal.Head = &first
	e.plane.reportErr = down
	for look := 1; look <= 3; look++ {
		if err := e.once(); err == nil {
			t.Fatal("a look whose report failed returned no error")
		}
		if got := lines("a revision was refused"); got != 1 {
			t.Fatalf("look %d without the report arriving: the refusal is logged %d times:\n%s", look, got, logs.String())
		}
	}
	e.plane.reportErr = nil
	e.mustOnce()
	e.wantReport(e.personal, Report{AppliedRevisionID: second.ID, Failed: true, FailedRevisionID: first.ID, Reason: "revision.older_than_applied"})
	if got := lines("a revision was refused"); got != 1 {
		t.Fatalf("the report arrived: the refusal is logged %d times:\n%s", got, logs.String())
	}
	// It is over, and then it is there again.
	e.personal.Head = &second
	e.mustOnce()
	e.wantReport(e.personal, Report{AppliedRevisionID: second.ID})
	e.personal.Head = &first
	e.looks(2)
	if got := lines("a revision was refused"); got != 2 {
		t.Fatalf("the same refusal after it was over: logged %d times in all, want 2:\n%s", got, logs.String())
	}

	// A failure that is no judgement of the revision: the same.
	e.personal.Head = &second
	e.mustOnce()
	third := e.plane.publish(e.personal, map[string]string{"notes.md": "v3\n"})
	e.plane.fetchErr, e.plane.reportErr = status.Error(codes.NotFound, "gone"), down
	for look := 1; look <= 3; look++ {
		if err := e.once(); err == nil {
			t.Fatal("a look whose report failed returned no error")
		}
		if got := lines("a revision was not applied"); got != 1 {
			t.Fatalf("look %d without the report arriving: the failure is logged %d times:\n%s", look, got, logs.String())
		}
	}
	e.plane.reportErr = nil
	e.mustOnce()
	e.wantReport(e.personal, Report{AppliedRevisionID: second.ID, Failed: true, FailedRevisionID: third.ID, Reason: "apply.failed"})
	if got := lines("a revision was not applied"); got != 1 {
		t.Fatalf("the report arrived: the failure is logged %d times:\n%s", got, logs.String())
	}
	// The next revision fails the same way: that is another failure.
	fourth := e.plane.publish(e.personal, map[string]string{"notes.md": "v4\n"})
	e.looks(2)
	if got := lines("a revision was not applied"); got != 2 {
		t.Fatalf("another revision that fails the same way: logged %d times in all, want 2:\n%s", got, logs.String())
	}

	// One revision refused by one rule and then by another: two lines.
	e.plane.fetchErr = nil
	keys := e.plane.keys
	e.plane.keys = map[string]ed25519.PublicKey{}
	e.looks(2)
	e.wantReport(e.personal, Report{AppliedRevisionID: second.ID, Failed: true, FailedRevisionID: fourth.ID, Reason: "signature.unknown_key"})
	e.plane.keys = keys
	fourth.Signature = fourth.Signature[:32]
	e.looks(2)
	e.wantReport(e.personal, Report{AppliedRevisionID: second.ID, Failed: true, FailedRevisionID: fourth.ID, Reason: "signature.invalid"})
	if got := lines("a revision was refused"); got != 4 {
		t.Fatalf("one revision refused by two rules, one after the other: logged %d times in all, want 4:\n%s", got, logs.String())
	}
}

// A failure is over when a look finds none, whether or not anything was
// sent at that look (the fourth review's Q-2): a failure whose report never
// arrived leaves, when it ends, a report that is the one last sent, and
// nothing is sent. The same failure, back again, is logged again.
//
// What was logged is the memory of one Syncer, and a Worker makes a Syncer
// for every stream it opens (the fourth review's L-14): after connecting
// again a failure that still lasts is logged once more, and once only.
func TestAFailureIsForgottenWhenItIsOverAndByANewSyncer(t *testing.T) {
	e := newEnv(t)
	first := *e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n"})
	second := *e.plane.publish(e.personal, map[string]string{"notes.md": "v2\n"})
	e.mustOnce()
	var logs bytes.Buffer
	e.syncer.log = slog.New(slog.NewJSONHandler(&logs, nil))
	refused := func() int { return strings.Count(logs.String(), `"msg":"a revision was refused"`) }

	// Refused, and the report of it does not arrive.
	e.personal.Head = &first
	e.plane.reportErr = errors.New("the network is down")
	if err := e.once(); err == nil {
		t.Fatal("a look whose report failed returned no error")
	}
	// Over: the report is the one that arrived last, and nothing is sent.
	// With the network still down, a look that sent one would fail.
	e.personal.Head = &second
	if err := e.once(); err != nil {
		t.Fatalf("the look that found the failure over: %v; this case is the one that sends nothing", err)
	}
	// Back.
	e.personal.Head = &first
	for look := 1; look <= 2; look++ {
		if err := e.once(); err == nil {
			t.Fatal("a look whose report failed returned no error")
		}
		if got := refused(); got != 2 {
			t.Fatalf("look %d of a refusal that was over, unreported, and is back: logged %d times in all, want 2:\n%s", look, got, logs.String())
		}
	}

	// Another stream: another Syncer on the same directories.
	e.syncer = e.newSyncer()
	e.syncer.log = slog.New(slog.NewJSONHandler(&logs, nil))
	for look := 1; look <= 2; look++ {
		if err := e.once(); err == nil {
			t.Fatal("a look whose report failed returned no error")
		}
		if got := refused(); got != 3 {
			t.Fatalf("look %d of a new Syncer at a refusal that lasts: logged %d times in all, want 3:\n%s", look, got, logs.String())
		}
	}
}

func TestAReportThatFailsIsSentAgain(t *testing.T) {
	e := newEnv(t)
	head := e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n"})
	e.plane.reportErr = errors.New("the network is down")
	if err := e.once(); err == nil {
		t.Fatal("a look whose report failed returned no error")
	}
	// The revision is applied all the same.
	e.wantFiles(map[string]string{"personal/notes.md": "v1\n"})
	e.plane.reportErr = nil
	e.mustOnce()
	e.wantReport(e.personal, Report{AppliedRevisionID: head.ID})
}

func TestWithoutAConfigurationStore(t *testing.T) {
	e := newEnv(t)
	e.plane.listErr = ErrUnavailable
	if err := e.once(); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("look: %v", err)
	}
	e.wantFiles(map[string]string{})
}

// A scope the Worker cannot place is not followed, and its id never
// becomes a path.
func TestScopesThatAreNotFollowed(t *testing.T) {
	e := newEnv(t)
	e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n"})
	unknown := &Scope{ID: spectest.ID('s', 3), Kind: "project"}
	e.plane.publish(unknown, map[string]string{"x.md": "x\n"})
	second := &Scope{ID: spectest.ID('s', 4), Kind: "user"}
	e.plane.publish(second, map[string]string{"second.md": "x\n"})
	// Under the state directory this would name a directory next to it.
	escaping := &Scope{ID: "../../escape", Kind: "tenant"}
	e.plane.publish(escaping, map[string]string{"escaped.md": "x\n"})
	e.plane.scopes = []*Scope{escaping, unknown, e.personal, second}
	e.mustOnce()
	e.wantFiles(map[string]string{"personal/notes.md": "v1\n"})
	entries, err := os.ReadDir(filepath.Join(e.stateDir, ledgerDir))
	if err != nil {
		t.Fatal(err)
	}
	var records []string
	for _, entry := range entries {
		if entry.Name() != lockFile && entry.Name() != whereFile {
			records = append(records, entry.Name())
		}
	}
	if len(records) != 1 || records[0] != e.personal.ID {
		t.Fatalf("records were made for %v", records)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(e.stateDir), "escape")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("a scope id was used as a path: %v", err)
	}
	if len(e.plane.fetched) != 1 {
		t.Fatalf("fetched %d revisions for one scope that is followed", len(e.plane.fetched))
	}
}

func TestNewRequiresItsDirectories(t *testing.T) {
	e := newEnv(t)
	for name, o := range map[string]Options{
		"no source":              {StateDir: e.stateDir, SyncDir: e.syncDir, TenantID: e.plane.tenant},
		"no state directory":     {SyncDir: e.syncDir, TenantID: e.plane.tenant, Source: e.plane},
		"no directory":           {StateDir: e.stateDir, TenantID: e.plane.tenant, Source: e.plane},
		"a tenant that is no id": {StateDir: e.stateDir, SyncDir: e.syncDir, TenantID: "tenant", Source: e.plane},
	} {
		if _, err := New(o); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	// The Worker's own directory and the one it writes to are apart.
	for name, sync := range map[string]string{
		"the state directory itself": e.stateDir,
		"inside the state directory": filepath.Join(e.stateDir, "sync"),
		"around the state directory": filepath.Dir(e.stateDir),
	} {
		if _, err := New(Options{StateDir: e.stateDir, SyncDir: sync, TenantID: e.plane.tenant, Source: e.plane}); err == nil {
			t.Errorf("%s was accepted as the directory to apply to", name)
		}
	}
	if _, err := os.Stat(filepath.Join(e.stateDir, "sync")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a directory that was refused was made: %v", err)
	}
	// The directory to apply to may not be a link.
	real := t.TempDir()
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(real, link); err != nil {
		t.Skip("no symbolic links here")
	}
	if _, err := New(Options{StateDir: e.stateDir, SyncDir: link, TenantID: e.plane.tenant, Source: e.plane}); err == nil {
		t.Error("a link was accepted as the directory to apply to")
	}
}

func TestReadStatus(t *testing.T) {
	e := newEnv(t)
	if got, err := ReadStatus(t.TempDir()); err != nil || got != nil {
		t.Fatalf("a Worker that never followed anything: %v, %v", got, err)
	}
	e.plane.publish(e.personal, map[string]string{"a.md": "a\n", "b.md": "b\n"})
	e.plane.publish(e.shared, map[string]string{"c.md": "c\n"})
	e.mustOnce()
	e.write("personal/a.md", "changed here\n")
	commit, _ := e.plane.author.Commit(e.shared.Head.GitCommit, map[string]string{"c.md": "c2\n"})
	e.plane.head(e.shared, commit, sha256Sum("not its manifest"))
	_ = e.once()
	got, err := ReadStatus(e.stateDir)
	if err != nil {
		t.Fatal(err)
	}
	want := []ScopeStatus{
		// What was changed here waits to be published.
		{ScopeID: e.personal.ID, Name: "personal", Seq: 1, Files: 2, Drift: 1, Pending: 1},
		{ScopeID: e.shared.ID, Name: "shared", Seq: 1, Files: 1, RefusedReason: "manifest.not_the_signed_one"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("status:\n got  %+v\n want %+v", got, want)
	}
}

func TestRunStopsWithItsContext(t *testing.T) {
	e := newEnv(t)
	e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n"})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		e.syncer.Run(ctx)
	}()
	deadline := make(chan struct{})
	go func() {
		defer close(deadline)
		for i := 0; i < 500; i++ {
			if _, err := os.Stat(e.path("personal/notes.md")); err == nil {
				return
			}
			sleep()
		}
	}()
	<-deadline
	cancel()
	<-done
	e.wantFiles(map[string]string{"personal/notes.md": "v1\n"})
}

// docs/runbooks/RECOVERY.md, "DB는 복원했는데 저장소가 더 옛것이다": a commit
// the Control Plane lost is taken out of the repository of a Worker that
// applied it. That repository holds the revision's commit and what it
// holds, without its parents and without a branch, so the commands must
// not walk: `git bundle create` cannot do it (the review's M-5). The
// runbook's own commands are run here on what a Worker really keeps.
func TestARevisionCanBeTakenOutOfAWorkersRepositoryAsTheRunbookSays(t *testing.T) {
	e := newEnv(t)
	first := e.plane.publish(e.personal, map[string]string{"notes.md": "v1\n"})
	e.mustOnce()
	head := e.plane.publish(e.personal, map[string]string{"notes.md": "v2\n", "d/more.md": "more\n"})
	e.mustOnce()
	e.wantReport(e.personal, Report{AppliedRevisionID: head.ID})
	workers := filepath.Join(e.stateDir, ledgerDir, e.personal.ID, repoDir)

	git := func(dir string, args ...string) (string, error) {
		cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
		cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + t.TempDir(), "LC_ALL=C", "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=" + os.DevNull}
		out, err := cmd.CombinedOutput()
		return strings.TrimSpace(string(out)), err
	}
	// What the Worker keeps: the head, built on a commit it does not keep.
	if kind, err := git(workers, "cat-file", "-t", head.GitCommit); err != nil || kind != "commit" {
		t.Fatalf("the Worker's repository does not hold the revision it applied: %s %v", kind, err)
	}
	if text, err := git(workers, "cat-file", "commit", head.GitCommit); err != nil || !strings.Contains(text, "parent "+first.GitCommit) {
		t.Fatalf("the head is not built on the first revision: %s %v", text, err)
	}
	if _, err := git(workers, "cat-file", "-e", first.GitCommit); err == nil {
		t.Fatal("the Worker's repository holds the commit the head was built on: this test is of one that does not")
	}
	// What the runbook said before does not work there: neither by the
	// commit's id nor by a name given to it.
	bundle := filepath.Join(t.TempDir(), "x.bundle")
	if out, err := git(workers, "bundle", "create", bundle, head.GitCommit); err == nil {
		t.Fatalf("git bundle took a commit by its id: %s", out)
	}
	if _, err := git(workers, "update-ref", "refs/heads/recovery", head.GitCommit); err != nil {
		t.Fatal(err)
	}
	if out, err := git(workers, "bundle", "create", bundle, "refs/heads/recovery"); err == nil {
		t.Fatalf("git bundle made a bundle of a commit whose parent is not there: %s", out)
	}
	if _, err := git(workers, "update-ref", "-d", "refs/heads/recovery"); err != nil {
		t.Fatal(err)
	}

	// The repository of a Control Plane that was restored to before the
	// head: it holds nothing of it.
	planes := filepath.Join(t.TempDir(), "scope.git")
	if out, err := git(t.TempDir(), "init", "--bare", "--quiet", planes); err != nil {
		t.Fatalf("%s %v", out, err)
	}
	got := spectest.Recover(t, workers, planes, head.GitCommit)
	want := e.plane.author.Git(nil, "rev-list", "--objects", "--no-walk", head.GitCommit)
	if got != want || !strings.Contains(got, "d/more.md") {
		t.Fatalf("what was put into the Control Plane's repository:\n%s\nwhat the revision holds:\n%s", got, want)
	}
	// The files are the revision's, byte for byte.
	if content, err := git(planes, "cat-file", "blob", head.GitCommit+":notes.md"); err != nil || content != "v2" {
		t.Fatalf("notes.md of the revision: %q %v", content, err)
	}
}
