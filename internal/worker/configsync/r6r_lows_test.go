//go:build darwin || linux

package configsync

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/heracles-jo/ai-engineering-os/internal/keyfile"
)

// Claude round 6 N3: after an upgrade and before the Worker's first look,
// the record of a scope is still of version 2. A command must not write
// into it (a mark written there would be dropped by a Worker of before,
// which reads version 2): every command refuses such a record and leaves
// it byte for byte as it was. The Worker brings it forward at its first
// look (forward), and commands work from then on.
func TestR6RACommandDoesNotWriteARecordOfBefore(t *testing.T) {
	t.Parallel()
	e := r5Both(t)
	e.write("personal/a.md", "mine\n")
	for _, sc := range []*Scope{e.personal, e.shared} {
		path := filepath.Join(e.stateDir, ledgerDir, sc.ID, ledgerFile)
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var record map[string]any
		if err := json.Unmarshal(raw, &record); err != nil {
			t.Fatal(err)
		}
		record["version"] = 2
		old, err := json.Marshal(record)
		if err != nil {
			t.Fatal(err)
		}
		if err := keyfile.Replace(path, old); err != nil {
			t.Fatal(err)
		}
	}
	ctx := context.Background()
	for _, c := range []struct {
		name string
		run  func() error
	}{
		{"resolve --personal --theirs", func() error { _, err := ResolveIn(ctx, e.stateDir, ScopePersonal, "a.md", false); return err }},
		{"resolve --personal --mine", func() error { _, err := ResolveIn(ctx, e.stateDir, ScopePersonal, "a.md", true); return err }},
		{"resolve --shared --theirs", func() error { _, err := ResolveIn(ctx, e.stateDir, ScopeShared, "a.md", false); return err }},
		{"resolve --shared --mine", func() error { _, err := ResolveIn(ctx, e.stateDir, ScopeShared, "a.md", true); return err }},
		{"add", func() error { _, err := Add(ctx, e.stateDir, []string{"a.md"}, false); return err }},
		{"add --all", func() error { _, err := Add(ctx, e.stateDir, nil, true); return err }},
	} {
		before := e.records()
		err := c.run()
		if err == nil {
			t.Errorf("%s: a record of version 2 was worked on", c.name)
		}
		t.Logf("%s: %v", c.name, err)
		if after := e.records(); !bytes.Equal(before, after) {
			t.Errorf("%s: a record of version 2 was written", c.name)
		}
	}
	e.holds("personal/a.md", "mine\n")
	e.mustOnce()
	for _, sc := range []*Scope{e.personal, e.shared} {
		if l := e.ledger(sc); l.Version != ledgerVersion {
			t.Fatalf("the look did not bring %s forward: version %d", sc.Kind, l.Version)
		}
	}
}

// records is the bytes of every scope's record, one after the other.
func (e *env) records() []byte {
	e.t.Helper()
	var all []byte
	for _, sc := range []*Scope{e.personal, e.shared} {
		raw, err := os.ReadFile(filepath.Join(e.stateDir, ledgerDir, sc.ID, ledgerFile))
		if err != nil {
			e.t.Fatal(err)
		}
		all = append(all, raw...)
	}
	return all
}

// Codex round 6 §5, the proposal queue's residual: a bundle kept in
// sentFile need not be the bundle of a proposal still waiting. A later
// proposal's bundle stays after that proposal was refused, and names a
// commit no proposal of the record holds. keptBundle (the proposal limit
// is not used) and sentBundle (the last proposal is sent again) answer
// two questions, and here they answer differently: the limit does not
// stop a new proposal, and the last is not sent again. What then holds
// the queue to one new proposal per event is publish, as
// TestR6S6AProposalRefusedLeavesNoneToSendAndNothingBlocked shows; the
// proposals before the last are never sent again and are dropped when a
// revision is applied (ledger.Unanswered). This pins the distinction.
func TestR6RAKeptBundleNeedNotBeOfAProposalThatWaits(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	waiting := "1111111111111111111111111111111111111111"
	refused := "2222222222222222222222222222222222222222"
	if err := keyfile.Replace(filepath.Join(dir, sentFile), []byte(refused+" refs/heads/main\n\nPACK")); err != nil {
		t.Fatal(err)
	}
	if !keptBundle(dir) {
		t.Fatal("a bundle is kept, but keptBundle says none is")
	}
	if _, ok := sentBundle(dir, waiting); ok {
		t.Fatal("the bundle of another commit was taken for the waiting proposal's")
	}
	if _, ok := sentBundle(dir, refused); !ok {
		t.Fatal("the kept bundle is not found by its own commit")
	}
}
