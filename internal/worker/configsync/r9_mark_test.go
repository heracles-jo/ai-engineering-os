//go:build darwin || linux

package configsync

import (
	"os"
	"strings"
	"testing"
)

// Codex R9-H6: something that is no mark stands at the name of the mark of
// the owner's own directory before the first look: a directory with a file
// of the user's, a file that is no mark, a link. It is not removed: what
// it was is somewhere under the directory after, and the directory is
// marked and followed.
func TestR9WhatStandsAtTheNameOfTheMarkIsNotDeleted(t *testing.T) {
	t.Parallel()
	for _, what := range []string{"a directory with a file", "a file too large for a mark", "a link"} {
		t.Run(what, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.personal}
			at := e.path("personal/" + markFile)
			var err error
			switch what {
			case "a directory with a file":
				e.write("personal/"+markFile+"/b.md", "the user's\n")
			case "a file too large for a mark":
				e.write("personal/"+markFile, strings.Repeat("the user's\n", 40))
			default:
				e.write("personal/elsewhere.txt", "the user's\n")
				err = os.Symlink("elsewhere.txt", at)
			}
			if err != nil {
				t.Fatal(err)
			}
			was := everything(t, e.path("personal"))
			e.plane.publish(e.personal, map[string]string{"a.md": "A\n"})
			e.someLooks(3)
			is := everything(t, e.path("personal"))
			if id := strings.TrimSpace(is[markFile]); len(id) != 32 || is["a.md"] != "A\n" {
				t.Errorf("the directory is not marked and followed: mark %q, a.md %q", is[markFile], is["a.md"])
			}
			for p, c := range was {
				if c == "/" {
					continue
				}
				found := false
				for _, got := range is {
					found = found || got == c
				}
				if !found {
					t.Errorf("%s (%q) is nowhere under the directory after the looks: %v", p, c, is)
				}
			}
		})
	}
}

