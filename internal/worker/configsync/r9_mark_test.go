//go:build darwin || linux

package configsync

import (
	"fmt"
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
	// (Codex round 10, R10-H3: and a short file that looks like a mark and
	// is none the Worker writes. It writes 32 lower-case hexadecimal
	// digits and a line feed, and nothing else is its mark.)
	notWritten := map[string]string{
		"upper case between spaces":     "  ABCDEF0123456789ABCDEF0123456789  ",
		"no line feed":                  "abcdef0123456789abcdef0123456789",
		"a carriage return":             "abcdef0123456789abcdef0123456789\r\n",
		"two line feeds":                "abcdef0123456789abcdef0123456789\n\n",
		"a space before the line feed":  "abcdef0123456789abcdef0123456789 \n",
		"upper case with the line feed": "ABCDEF0123456789ABCDEF0123456789\n",
		"a digit short":                 "abcdef0123456789abcdef012345678\n",
		"empty":                         "",
		// The very form of a mark, and no mark this record knows of: a
		// person's file, or the mark of another record (Codex R10-H3 in
		// round 11: it was deleted for its form).
		"the form of a mark": "00000000000000000000000000000000\n",
	}
	cases := []string{"a directory with a file", "a file too large for a mark", "a link"}
	for what := range notWritten {
		cases = append(cases, what)
	}
	for _, what := range cases {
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
			case "a link":
				e.write("personal/elsewhere.txt", "the user's\n")
				err = os.Symlink("elsewhere.txt", at)
			default:
				e.write("personal/"+markFile, notWritten[what])
			}
			if err != nil {
				t.Fatal(err)
			}
			was := everything(t, e.path("personal"))
			e.plane.publish(e.personal, map[string]string{"a.md": "A\n"})
			e.someLooks(3)
			is := everything(t, e.path("personal"))
			if id := strings.TrimSuffix(is[markFile], "\n"); len(id) != 32 || id == strings.TrimSuffix(was[markFile], "\n") || is["a.md"] != "A\n" {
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

// An ordinary upgrade: the mark main wrote and its record names is the
// record's here too. The scope is followed as before, the mark is the same
// file, nothing is kept aside and nothing published. So it is with the
// record of this version.
func TestR11TheMarkTheRecordNamesStaysOverAnUpgrade(t *testing.T) {
	t.Parallel()
	for _, version := range []int{2, ledgerVersion} {
		t.Run(fmt.Sprintf("a record of version %d", version), func(t *testing.T) {
			t.Parallel()
			e, _ := twoPCs(t, map[string]string{"a.md": "a\n"})
			at := e.path("personal/" + markFile)
			mark, id := fileHolds(t, at), trueID(t, at)
			e.editRecord(e.personal, func(m map[string]any) { m["version"] = version })
			e.restart()
			e.plane.publish(e.personal, map[string]string{"a.md": "a2\n"})
			e.looks(3)
			e.wantFiles(map[string]string{"personal/a.md": "a2\n"})
			e.nothingPublished()
			if got := fileHolds(t, at); got != mark || trueID(t, at) != id || strings.TrimSpace(mark) != e.ledger(e.personal).Dir {
				t.Errorf("the mark is %q, was %q; the record names %q", got, mark, e.ledger(e.personal).Dir)
			}
			if kept := e.keptOf("personal"); len(kept) != 0 {
				t.Errorf("kept aside: %v", kept)
			}
		})
	}
}

// A directory with nothing at the name of the mark is marked, and nothing
// is made in it to keep anything in.
func TestR11MarkingLeavesNothingBeside(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, map[string]string{"a.md": "A\n"})
	e.looks(2)
	if is := everything(t, e.path("personal")); len(is) != 3 || is[markFile] == "" || is["a.md"] != "A\n" {
		t.Errorf("the directory holds %v, want the mark and the file", is)
	}
}
