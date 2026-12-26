package configsync

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os/exec"
	"strings"
	"testing"

	"github.com/heracles-jo/ai-engineering-os/internal/configrepo"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

// What a Worker builds is judged by the Control Plane's own check here:
// the store that receives every upload, with gitleaks, as the server runs
// it. The other tests of this package take a bundle as git reads it; this
// one says the commit, its manifest and the bundle are what the store
// accepts, and that what the store refuses comes back as the Worker
// expects it.
func TestTheStoreTakesWhatAWorkerSends(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("gitleaks"); err != nil {
		t.Skip("gitleaks is not installed")
	}
	ctx := context.Background()
	store, err := configrepo.Open(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	id := func(text string) (out tenant.ID) {
		t.Helper()
		raw, err := hex.DecodeString(strings.ReplaceAll(text, "-", ""))
		if err != nil || len(raw) != len(out) {
			t.Fatalf("%q is no id", text)
		}
		copy(out[:], raw)
		return out
	}
	key := configrepo.RepoKey{TenantID: id(e.plane.tenant), ScopeID: id(e.personal.ID)}
	var taken []configrepo.Staged
	e.plane.receive = func(head string, bundle []byte) *Published {
		staged, err := store.Receive(ctx, key, head, bytes.NewReader(bundle))
		var rejection *configrepo.RejectedError
		if errors.As(err, &rejection) {
			out := &Published{}
			for _, v := range rejection.Violations {
				out.Violations = append(out.Violations, Violation{Rule: v.Rule, Path: v.Path})
			}
			return out
		}
		if err != nil {
			t.Fatalf("the store: %v", err)
		}
		if err := store.Promote(ctx, key, staged); err != nil {
			t.Fatal(err)
		}
		if err := store.SetHead(ctx, key, staged.Commit); err != nil {
			t.Fatal(err)
		}
		taken = append(taken, staged)
		return nil
	}
	want := func(n, files int) configrepo.Staged {
		t.Helper()
		if len(taken) != n {
			t.Fatalf("the store took %d commits, want %d", len(taken), n)
		}
		last, head := taken[n-1], e.personal.Head
		if last.Commit != head.GitCommit || last.ManifestHash != head.ManifestHash || last.Files != files {
			t.Fatalf("the store took %+v; the head is %+v", last, head)
		}
		return last
	}

	// The first revision of a scope: no parent, directories in
	// directories.
	e.mustOnce()
	e.write("personal/claude/settings.json", "{\"theme\": \"dark\"}\n")
	e.write("personal/claude/agents/review.md", "# review\n")
	e.write("personal/codex/config.toml", "model = \"x\"\n")
	e.write("personal/notes.md", "one\ntwo\n")
	e.looks(2)
	first := want(1, 4)
	if first.Parent != "" {
		t.Fatalf("the first commit has the parent %s", first.Parent)
	}

	// On a revision: a change, a new directory, a removal that empties a
	// directory.
	e.write("personal/notes.md", "one\ntwo\nthree\n")
	e.write("personal/gemini/a/b/c.md", "deep\n")
	e.remove("personal/codex/config.toml")
	e.looks(2)
	if second := want(2, 4); second.Parent != first.Commit {
		t.Fatalf("the second commit is on %s", second.Parent)
	}
	// Only removals.
	e.remove("personal/gemini/a/b/c.md")
	e.remove("personal/claude/agents/review.md")
	e.looks(2)
	want(3, 2)

	// A secret is found by the store, not by the Worker: the file comes
	// back by name, is left out, and the rest goes through.
	const alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	raw := make([]byte, 36)
	if _, err := rand.Read(raw); err != nil {
		t.Fatal(err)
	}
	for i, b := range raw {
		raw[i] = alphabet[int(b)%len(alphabet)]
	}
	// Made here so that no file of the repository holds something of the
	// shape of a credential.
	token := "gh" + "p_" + string(raw)
	e.write("personal/codex/auth.toml", "token = \""+token+"\"\n")
	e.write("personal/codex/config.toml", "model = \"y\"\n")
	e.looks(4)
	want(4, 3)
	st, err := ReadStatus(e.stateDir)
	if err != nil || len(st[0].Unsynced) != 1 || st[0].Unsynced["codex/auth.toml"] == "" {
		t.Fatalf("status: %+v, %v", st, err)
	}
	if len(e.plane.published) != 5 {
		t.Fatalf("sent %d times: four that were taken and one that was refused", len(e.plane.published))
	}
	// What the store keeps is what another PC is sent.
	pack, err := store.Pack(ctx, key, e.personal.Head.GitCommit)
	if err != nil {
		t.Fatal(err)
	}
	e.plane.packs[e.personal.Head.GitCommit] = pack
	other := e.peer()
	other.mustOnce()
	other.wantFiles(map[string]string{
		"personal/claude/settings.json": "{\"theme\": \"dark\"}\n", "personal/notes.md": "one\ntwo\nthree\n",
		"personal/codex/config.toml": "model = \"y\"\n",
	})
}
