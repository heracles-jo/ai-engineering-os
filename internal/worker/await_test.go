package worker

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/configrepo"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

// AT-008, ADR-034: a file saved on one PC is published and applied on the
// other without either Worker waiting for its interval, over the real
// gateway and over each transport. The interval is an hour here, so that
// only the glances of the PC that saved and the held call of the PC that
// receives can have brought the file across. The pace is the product's
// own: a glance a second and two seconds of quiet. The connection stays: the
// heartbeats of the other tests, ten in a second, would cut it on a busy machine.
// When it is cut while a file is sent, the next try comes after a wait that is as
// long as the interval asks for. That has tests of its own, at the product's
// interval: TestRunTriesAgainWhenTheWaitIsOver, and in configsync
// TestThreeLostConnectionsKeepAChangeForThreeWaits.
func TestRunPassesASavedFileOnWithoutTheInterval(t *testing.T) {
	for _, tr := range []Transport{GRPC, WSS} {
		t.Run(string(tr), func(t *testing.T) {
			store := newConfigStore(t)
			p := startConfigPlaneWithLease(t, store, 2*time.Minute)
			store.publish(configrepo.KindUser, map[string]string{"notes.md": "v1\n"})
			laptop, desktop := filepath.Join(t.TempDir(), "sync"), filepath.Join(t.TempDir(), "sync")
			follow := func(dir string) func(*RunOptions) {
				return func(o *RunOptions) {
					followWithoutHeartbeats(dir, time.Hour)(o)
					o.Transport = tr
				}
			}
			first := start(t, p.enroll(), follow(laptop))
			second := start(t, p.enroll(), follow(desktop))
			// head is the newest revision of the owner's own scope, and
			// bothApplied says that both Workers reported having applied
			// it. A file that appears says less than that report: the
			// Worker may still be at work on the revision (ADR-015,
			// limit 8).
			head := func() (id, scope tenant.ID) {
				store.mu.Lock()
				defer store.mu.Unlock()
				for _, sc := range store.scopes {
					if sc.Kind == configrepo.KindUser && sc.Head != nil {
						return sc.Head.ID, sc.ID
					}
				}
				return id, scope
			}
			bothApplied := func() bool {
				id, scope := head()
				return store.saidBy(func(st configrepo.WorkerState) bool {
					return st.ScopeID == scope && st.AppliedRevisionID == id && st.Status == configrepo.StateApplied
				}) == 2
			}
			waitFor(t, "both Workers to report the first revision", bothApplied)
			for name, dir := range map[string]string{"the laptop": laptop, "the desktop": desktop} {
				if !holds(dir, "personal/notes.md", "v1\n")() {
					t.Fatalf("%s reported the first revision without its file", name)
				}
			}

			// crosses makes one change on one PC and waits for it on the
			// other. The time runs from the moment the save has returned
			// to the moment the other PC has finished applying it: the
			// file is there and both Workers have reported the revision
			// the change became (a file that is there is not yet a
			// revision applied: the readback and the ledger come after
			// it). Its limit is the requirement itself (PRD line 22:
			// thirty seconds). The changed file and the new one are saved
			// in place, as most programs save, and wait the unsure time
			// (twelve seconds, ADR-037 C): they take about fifteen seconds
			// here; the removal, about five. A Worker that waits for its
			// interval, an hour, fails this.
			crosses := func(what string, save func() error, there func() bool) {
				t.Helper()
				before, _ := head()
				if err := save(); err != nil {
					t.Fatal(err)
				}
				saved := time.Now()
				applied := func() bool {
					now, _ := head()
					return there() && now != before && bothApplied()
				}
				for !applied() {
					if time.Since(saved) > 30*time.Second {
						t.Fatalf("%s: not applied on the other PC thirty seconds after the save (the file there: %v)", what, there())
					}
					time.Sleep(5 * time.Millisecond)
				}
				took := time.Since(saved)
				t.Logf("%s over %s: saved to applied on the other PC in %s", what, tr, took.Round(10*time.Millisecond))
				if took > 30*time.Second {
					t.Fatalf("%s: %s from the save to the other PC", what, took)
				}
			}
			crosses("a changed file",
				func() error {
					return os.WriteFile(filepath.Join(laptop, "personal", "notes.md"), []byte("v2, saved on the laptop\n"), 0o644)
				},
				holds(desktop, "personal/notes.md", "v2, saved on the laptop\n"))
			// And back, with a new file; then a removed one.
			crosses("a new file",
				func() error {
					return os.WriteFile(filepath.Join(desktop, "personal", "from-desktop.md"), []byte("new\n"), 0o644)
				},
				holds(laptop, "personal/from-desktop.md", "new\n"))
			crosses("a removed file",
				func() error { return os.Remove(filepath.Join(laptop, "personal", "notes.md")) },
				gone(desktop, "personal/notes.md"))
			if !holds(laptop, "personal/from-desktop.md", "new\n")() || !holds(desktop, "personal/from-desktop.md", "new\n")() || !gone(laptop, "personal/notes.md")() {
				t.Fatal("the two PCs do not hold the same files at the end")
			}

			store.mu.Lock()
			sent, awaits := len(store.publications), store.awaits
			store.mu.Unlock()
			if sent != 3 {
				t.Errorf("%d publications for three saves", sent)
			}
			if awaits == 0 {
				t.Error("no Worker waited for the Control Plane's word")
			}
			// Every stream was of the transport asked for: the calls that
			// carried the file went the same way.
			for _, got := range p.transportsSeen() {
				if got != tr {
					t.Errorf("a stream over %s in a run over %s", got, tr)
				}
			}
			for _, r := range []*running{first, second} {
				r.stillRunning()
				r.stop()
			}
		})
	}
}
