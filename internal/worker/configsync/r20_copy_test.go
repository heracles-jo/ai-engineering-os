//go:build darwin || linux

package configsync

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Codex R14-H3 in round 16: the copy the Worker wrote down of an edit nobody
// has published is there and is not what was written (the disk gave other
// bytes). That is neither the edit nor that there is none: it was taken for
// the second, and the edit went with the staging directory. Where the file
// itself still is there, as it was taken out, it is kept; where it is not
// either, nothing is cleaned up and nothing dropped, the status and the log
// say why, and the edit is kept once the copy is right again.
func TestR20ACopyThatIsNotWhatWasWrittenIsNotNone(t *testing.T) {
	t.Parallel()
	text := func(first, last string) string { return first + "\n2\n3\n4\n5\n6\n" + last + "\n" }
	mine := text("1", "SEVEN")
	for _, c := range []struct {
		name       string
		gone       bool // the file taken out is gone from the staging directory
		stop       bool
		unreadable bool // the copy cannot be read, and is right
	}{
		{"the file itself is there", false, false, false},
		{"the file itself is there, after a stop", false, true, false},
		{"the file itself is there, the copy cannot be read", false, false, true},
		{"the file itself is gone", true, false, false},
		{"the file itself is gone, after a stop", true, true, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			if c.unreadable && os.Geteuid() == 0 {
				t.Skip("as root every file can be read")
			}
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.personal}
			e.plane.publish(e.personal, map[string]string{"m.md": text("1", "7")})
			e.looks(2)
			e.write("personal/m.md", mine)
			e.plane.publish(e.personal, map[string]string{"m.md": text("ONE", "7")})
			copyOf := filepath.Join(e.recordsOf(e.personal), keptDir, sha256Hex([]byte(mine)))
			over := func(at string) {
				x := filepath.Join(t.TempDir(), "x")
				if err := errors.Join(os.WriteFile(x, []byte("another\n"), 0o644), os.Rename(x, at)); err != nil {
					t.Fatal(err)
				}
			}
			came := false
			if e.stopAt(func(step, p string) error {
				if step != "after" || p != "m.md" || came {
					return nil
				}
				came = true
				if c.gone {
					over(e.path("personal/" + tmpDir + "/0"))
				} else {
					over(e.path("personal/m.md"))
				}
				if err := os.WriteFile(copyOf, []byte("not what was written\n"), 0o600); err != nil {
					t.Fatal(err)
				}
				if c.unreadable {
					if err := errors.Join(os.WriteFile(copyOf, []byte(mine), 0o600), os.Chmod(copyOf, 0)); err != nil {
						t.Fatal(err)
					}
				}
				if c.stop {
					panic(crash{})
				}
				return nil
			}) != c.stop || !came {
				t.Fatal("the merge was not put in place, or not stopped")
			}
			e.syncer.fault = nil
			if c.stop {
				e.restart()
			}
			e.someLooks(2)
			kept := func() (n int) {
				for _, k := range e.keptOf("personal") {
					if k.path == "m.md" && k.content == mine {
						n++
					}
				}
				return n
			}
			if c.gone {
				if _, err := os.Lstat(copyOf); err != nil || !e.journalLeft(e.personal) || kept() != 0 {
					t.Fatalf("the copy: %v; the journal is left: %v; kept %v", err, e.journalLeft(e.personal), e.keptOf("personal"))
				}
				if said := e.asked(e.personal).Waiting; !strings.Contains(said, "m.md") || !strings.Contains(said, copyOf) || !strings.Contains(said, wayOut) {
					t.Errorf("the status says %q; want the path, the copy and the way out", said)
				}
				e.restart()
				if err := e.once(); causeOf(err) != "kept.unreadable" {
					t.Errorf("the look says %v (%s)", err, causeOf(err))
				}
				if err := os.WriteFile(copyOf, []byte(mine), 0o600); err != nil {
					t.Fatal(err)
				}
				e.restart()
				e.someLooks(2)
			}
			if kept() != 1 {
				t.Errorf("the edit is kept %d times: %v; the path holds %q", kept(), e.keptOf("personal"), fileHolds(t, e.path("personal/m.md")))
			}
			if e.journalLeft(e.personal) {
				t.Error("the journal is left")
			}
			e.neverPublished("m.md", text("ONE", "SEVEN"))
		})
	}
}
