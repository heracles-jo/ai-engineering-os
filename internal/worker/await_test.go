package worker

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/configrepo"
)

// AT-008, ADR-034: a file saved on one PC is published and applied on the
// other without either Worker waiting for its interval, over the real
// gateway and over each transport. The interval is an hour here, so that
// only the glances of the PC that saved and the held call of the PC that
// receives can have brought the file across. The pace is the product's
// own: a glance a second and two seconds of quiet.
func TestRunPassesASavedFileOnWithoutTheInterval(t *testing.T) {
	for _, tr := range []Transport{GRPC, WSS} {
		t.Run(string(tr), func(t *testing.T) {
			store := newConfigStore(t)
			p := startConfigPlane(t, store)
			store.publish(configrepo.KindUser, map[string]string{"notes.md": "v1\n"})
			laptop, desktop := filepath.Join(t.TempDir(), "sync"), filepath.Join(t.TempDir(), "sync")
			follow := func(dir string) func(*RunOptions) {
				return func(o *RunOptions) { o.SyncDir, o.SyncInterval, o.Transport = dir, time.Hour, tr }
			}
			first := start(t, p.enroll(), follow(laptop))
			second := start(t, p.enroll(), follow(desktop))
			waitFor(t, "the laptop to apply the first revision", holds(laptop, "personal/notes.md", "v1\n"))
			waitFor(t, "the desktop to apply the first revision", holds(desktop, "personal/notes.md", "v1\n"))

			// The limit is the requirement itself (PRD line 22: thirty
			// seconds from the save to the other PC). It is far above what
			// it takes here (about five seconds), so a slow machine does
			// not fail this; a Worker that waits for its interval does.
			within := func(what string, ok func() bool) {
				t.Helper()
				deadline := time.Now().Add(30 * time.Second)
				for !ok() {
					if time.Now().After(deadline) {
						t.Fatalf("timed out waiting for %s", what)
					}
					time.Sleep(5 * time.Millisecond)
				}
			}
			saved := time.Now()
			if err := os.WriteFile(filepath.Join(laptop, "personal", "notes.md"), []byte("v2, saved on the laptop\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			within("the desktop to hold what the laptop saved", holds(desktop, "personal/notes.md", "v2, saved on the laptop\n"))
			t.Logf("%s: saved to applied on the other PC in %s", tr, time.Since(saved).Round(10*time.Millisecond))

			// And back, with a new file and a removed one.
			if err := os.WriteFile(filepath.Join(desktop, "personal", "from-desktop.md"), []byte("new\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			within("the laptop to hold the desktop's new file", holds(laptop, "personal/from-desktop.md", "new\n"))
			if err := os.Remove(filepath.Join(laptop, "personal", "notes.md")); err != nil {
				t.Fatal(err)
			}
			within("the desktop to lose the file the laptop removed", gone(desktop, "personal/notes.md"))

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
