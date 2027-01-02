//go:build darwin || linux

package configsync

import (
	"fmt"
	"io/fs"
	"os"
	"strings"
	"testing"
)

// The file at a path is closed, by its user, in the instant of the Worker's exchange
// to whatever: also to one nobody may read. And whatever comes after that, the file is
// written where it is now, or closed once more, or replaced: what is judged of it does
// not say who may read it (Codex R9-H3 in round 18). Forward, and when an application is
// undone, in the move that puts the revision's file there and in the one that puts the
// user's back; and after a stop right at the exchange. The file at the path has no bit
// in the end that the user took away; a file the user puts there instead has what the
// user gave it.
func TestR25WhatTheUserClosesStaysClosedWhateverComesAfter(t *testing.T) {
	t.Parallel()
	tos := []fs.FileMode{0o640, 0o600, 0o400, 0o200, 0}
	thens := []string{"nothing", "written in place", "closed more", "replaced"}
	type cell struct {
		p, then string
		to      fs.FileMode
	}
	// A file that is written then, or that nobody may read, ends the application, so
	// each of those is by itself.
	var closed, alone []cell
	for _, to := range tos {
		for _, then := range thens {
			switch c := (cell{fmt.Sprintf("%o-%s.md", to, strings.ReplaceAll(then, " ", "-")), then, to}); {
			case then == "nothing" && to >= 0o400:
				closed = append(closed, c)
			case to != 0o640 && to != 0o400:
				alone = append(alone, c)
			}
		}
	}
	run := func(t *testing.T, cells []cell, nth int, undone, stop bool) {
		e := newEnv(t)
		e.plane.scopes = []*Scope{e.personal}
		base, next := map[string]string{"zz/a.md": "a\n"}, map[string]string{"zz/a.md": "a\n"}
		at := map[string]cell{}
		for _, c := range cells {
			base[c.p], next[c.p], at[c.p] = "before\n", "after\n", c
		}
		e.plane.publish(e.personal, base)
		e.looks(2)
		for _, c := range cells {
			if err := os.Chmod(e.path("personal/"+c.p), 0o666); err != nil {
				t.Fatal(err)
			}
		}
		end := func() {}
		if undone {
			end = e.failing("personal")
			next["zz/new.md"] = "n\n"
		}
		n, closed, want := map[string]int{}, 0, map[string]fs.FileMode{}
		fault := func(step, p string) error {
			c, ours := at[p]
			if !ours {
				return nil
			}
			full := e.path("personal/" + p)
			if step == "rename" {
				n[p]++
			}
			switch {
			case n[p] != nth:
			case step == "rename":
				closed++
				want[p] = c.to
				return os.Chmod(full, c.to)
			case step == "after":
				switch c.then {
				case "written in place":
					// (What is at the path now is the file that was moved there.)
					if f, err := os.OpenFile(full, os.O_WRONLY|os.O_TRUNC, 0); err != nil {
						return err
					} else if _, err := f.WriteString("the user's\n"); err != nil {
						return err
					} else if err := f.Close(); err != nil {
						return err
					}
				case "closed more":
					want[p] &= 0o400
					if err := os.Chmod(full, 0o400); err != nil {
						return err
					}
				case "replaced":
					want[p] = 0o644
					saveByRename(t, full, "the user's\n")
					if err := os.Chmod(full, 0o644); err != nil {
						return err
					}
				}
				if stop {
					panic(crash{})
				}
			}
			return nil
		}
		e.plane.publish(e.personal, next)
		if stop {
			if !e.stopAt(fault) {
				t.Fatal("not stopped: the test does not run what it names")
			}
			e.restart()
		} else {
			e.syncer.fault = fault
			_ = e.once()
		}
		e.syncer.fault = nil
		end()
		if closed != len(cells) {
			t.Fatalf("%d of %d files were closed: the test does not run what it names", closed, len(cells))
		}
		for looks := range 4 {
			for _, c := range cells {
				info, err := os.Lstat(e.path("personal/" + c.p))
				if err != nil {
					t.Fatal(err)
				}
				if got := info.Mode().Perm(); got&^want[c.p] != 0 && (looks > 0 || !stop) {
					t.Errorf("after %d looks, %s has the mode %o, closed to %o; marked %v", looks, c.p, got, want[c.p], e.unsure(e.personal))
				}
			}
			_ = e.once()
		}
	}
	for _, way := range []struct {
		name   string
		nth    int
		undone bool
	}{{"forward", 1, false}, {"undone, the first exchange", 1, true}, {"undone, the second exchange", 2, true}} {
		t.Run(way.name, func(t *testing.T) {
			t.Parallel()
			run(t, closed, way.nth, way.undone, false)
		})
		for _, stop := range []bool{false, true} {
			for _, c := range alone {
				t.Run(fmt.Sprintf("%s, %s, stopped %v", way.name, c.p, stop), func(t *testing.T) {
					t.Parallel()
					run(t, []cell{c}, way.nth, way.undone, stop)
				})
			}
		}
	}
}
