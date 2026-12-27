//go:build darwin || linux

package configsync

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// The record has a word of d/x.md, and what stands at d now is no directory: a
// file, or a link, wherever it leads (a directory kept elsewhere and linked
// into its place is a usual thing). Nothing can be said of d/x.md then, so its
// word stays, and the look goes on. It failed at every look instead, and the
// whole scope with it, since the survey asks whether a directory took the
// place of a file.
func TestR17AKnownNameBelowWhatIsNoDirectory(t *testing.T) {
	t.Parallel()
	const p, holds = "d/x.md", "mine\n"
	words := map[string]func(l *ledger){
		"held":             func(l *ledger) { l.Held, l.Why = map[string]bool{p: true}, map[string]string{p: whyHeld} },
		"held, never read": func(l *ledger) { l.Held, l.Why = map[string]bool{p: true}, map[string]string{p: whyUnsafe} },
		"refused": func(l *ledger) {
			l.RefusedFiles = map[string]refusedFile{p: {SHA256: sha256Hex([]byte(holds)), Rule: "content.secret"}}
		},
	}
	stands := map[string]func(e *env, d string) error{
		"a file":           func(_ *env, d string) error { return os.WriteFile(d, []byte("a file\n"), 0o644) },
		"a link to a file": func(_ *env, d string) error { return os.Symlink("z.md", d) },
		"a link to nothing": func(_ *env, d string) error {
			return os.Symlink("nowhere", d)
		},
		"a link to a directory here that has a directory of that name": func(e *env, d string) error {
			return errors.Join(os.MkdirAll(e.path("personal/e/x.md"), 0o755), os.Symlink("e", d))
		},
		"a link to where the directory is now, out of the scope": func(e *env, d string) error {
			return os.Symlink(e.path("aside"), d)
		},
	}
	for word, say := range words {
		for what, put := range stands {
			t.Run(word+", "+what, func(t *testing.T) {
				t.Parallel()
				e := newEnv(t)
				e.plane.scopes = []*Scope{e.personal}
				e.plane.publish(e.personal, map[string]string{"z.md": "z\n"})
				e.looks(2)
				e.write("personal/"+p, holds)
				l := e.ledger(e.personal)
				say(&l)
				d := e.path("personal/d")
				if err := errors.Join(l.save(e.recordsOf(e.personal)), os.Rename(d, e.path("aside")), put(e, d)); err != nil {
					t.Fatal(err)
				}
				e.restart()
				for i := range 4 {
					if err := e.syncer.Once(context.Background()); err != nil {
						t.Fatalf("look %d: %v", i+1, err)
					}
				}
				if l := e.ledger(e.personal); !l.Held[p] && l.RefusedFiles[p].Rule == "" || l.Why[p] != whyUnsafe {
					t.Errorf("held %v, refused %v, and the status says %v; want what the record said of %s, and that it cannot be seen", l.Held, l.RefusedFiles, l.Why, p)
				}
				// The directory back in its place: the word is of the file still.
				if err := errors.Join(os.Remove(d), os.Rename(e.path("aside"), d)); err != nil {
					t.Fatal(err)
				}
				e.looks(4)
				for i := range e.plane.published {
					if _, sent := e.plane.sentFiles(t, i)[filepath.ToSlash(p)]; sent {
						t.Errorf("%s was published, and nobody asked for it", p)
					}
				}
				if l := e.ledger(e.personal); !l.Held[p] && l.RefusedFiles[p].Rule == "" {
					t.Errorf("held %v, refused %v once the file is back", l.Held, l.RefusedFiles)
				}
			})
		}
	}
}
