//go:build darwin || linux

package configsync

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Codex R9-H3 in round 11 ("reborn"): what the Worker may delete is what
// it made or placed itself, by the evidence written down when it did. A
// recovery that finds a file where a move of its own ended compares it
// with that evidence and never writes down what it found instead: a file
// made anew in the staging directory while the Worker was down, under the
// identity and with the content of the one that was there, was taken for
// the Worker's with its own time of making, and deleted by it.
//
// The Worker stops right after each of the moves that bring a file out of
// a path, before their outcome is in the journal; that file is made anew;
// and after the next looks the new file is still there, kept.
func TestR11WhatARecoveryFindsIsNoEvidence(t *testing.T) {
	t.Parallel()
	was, next := map[string]string{"k.md": "k\n", "a.md": "A\n"}, map[string]string{"k.md": "k\n", "a.md": "B\n"}
	none := map[string]string{"k.md": "k\n"}
	for _, c := range []struct {
		name     string
		from, to map[string]string
		undone   bool   // the move is one of the undoing
		out      string // what came out of the path
	}{
		{"a removal took the file out", was, none, false, "A\n"},
		{"the file was replaced", was, next, false, "A\n"},
		{"the undoing took the new file back", none, next, true, "B\n"},
		{"the undoing put the old file back", was, next, true, "B\n"},
	} {
		for _, kind := range []string{"personal", "shared"} {
			t.Run(c.name+", "+kind, func(t *testing.T) {
				t.Parallel()
				e := newEnv(t)
				sc := e.shared
				if kind == "personal" {
					sc = e.personal
				}
				e.plane.scopes = []*Scope{sc}
				e.plane.publish(sc, c.from)
				e.looks(2)
				e.plane.publish(sc, c.to)
				if c.undone {
					if !e.crashAt("record", "") {
						t.Fatal("the Worker did not stop before the record")
					}
					e.restart()
				}
				if !e.crashAt("after", "a.md") {
					t.Fatal("the Worker did not stop right after the move")
				}
				e.syncer.fault = nil
				var at string
				for p, held := range everything(t, e.path(kind+"/"+tmpDir)) {
					if held == c.out {
						at = e.path(kind + "/" + tmpDir + "/" + p)
					}
				}
				if at == "" {
					t.Fatalf("what came out of the path is not in the staging directory: %v", everything(t, e.path(kind)))
				}
				id := trueID(t, at)
				time.Sleep(20 * time.Millisecond)
				anew := at + ".new"
				if err := os.WriteFile(anew, []byte(c.out), 0o644); err != nil {
					t.Fatal(err)
				}
				if err := os.Rename(anew, at); err != nil {
					t.Fatal(err)
				}
				readAs(t, at, id)
				mine := trueID(t, at)
				e.restart()
				e.someLooks(4)
				found := ""
				_ = filepath.WalkDir(e.path(kind), func(p string, d os.DirEntry, err error) error {
					if err == nil && !d.IsDir() && trueID(t, p) == mine {
						found, _ = filepath.Rel(e.path(kind), p)
					}
					return nil
				})
				if !strings.HasPrefix(found, asideDir+"/") && found != "a.md" {
					t.Errorf("the file made anew is at %q, want it kept; the directory holds %v", found, everything(t, e.path(kind)))
				}
				e.nothingPublished()
			})
		}
	}
}
