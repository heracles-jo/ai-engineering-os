//go:build darwin || linux

package configsync

import (
	"errors"
	"maps"
	"os"
	"strings"
	"testing"
	"time"
)

// What this build still does that it should not, one row for each history: forms of limits 28, 39
// and 41 of ADR-037. The owner accepts each for a time, in its exact form, in places of development
// with data that can be thrown away: "by" says by which decision, and by which row of the table
// that decision 39 answers. Each row names the backlog entry that is to end it: there it fails,
// and its want is turned round. A row that is "closed" demands the protection: also the first and
// the fourth of that table, which decision 39 does not accept (limit 28 (d), (h) and (i)).
//
// Of every row: what the user has is on this PC, by the name it has now.
func TestTheLimitsOfDecision38AsTheyAre(t *testing.T) {
	t.Parallel()
	const (
		renamed1 = "decision 38, 2 (1)"                   // a waiting file has a wholly different name: it goes out as a new one
		item20   = "decision 36, 2-2"                     // moved to a name that is in conflict: the same
		case20   = "decision 42, 4 (walk 762280)"         // the name is another PC's in another case: the same on main
		theirs3  = "decision 38, 2 (3)"                   // both changed it, its case is changed, --theirs, another PC removes it: it goes out
		copied2  = "decision 39, row 2"                   // copied over a waiting name, and removed: the removal goes out
		here5    = "decision 39 and its amendment, row 5" // as theirs3, and it is removed on this PC
		mine6    = "decision 39's amendment, row 6"
		link7    = "decision 39's amendment, row 7"
		dir8     = "decision 39's amendment, row 8"
		dark9    = "decision 39's amendment, row 9"
		second10 = "decision 39's amendment, row 10"
		below11  = "decision 39's amendment, row 11"
		closed   = "closed"
		closed38 = closed + "; decision 38, 2 (2), and 39, 1, accepted for a time that the removal went out"
		// Accepted for a time too (decision 38, 2 (2); 39, row 3; 42, 2), and closed by decision 44: moved while the
		// Worker is off, the removal went out.
		closed44 = closed + "; decision 44"
	)
	type files = map[string]string
	held := func(r *row23) { r.wr("h.md", "HELD\n"); r.peer("q.md", "Q\n"); r.looks(3) }
	appendTo := func(r *row23, p, more string) {
		f, err := os.OpenFile(r.path("personal/"+p), os.O_APPEND|os.O_WRONLY, 0)
		must23(r.t, err)
		_, err = f.WriteString(more)
		must23(r.t, errors.Join(err, f.Close()))
	}
	rm := func(r *row23, p string) { r.t.Helper(); must23(r.t, os.Remove(r.path("personal/"+p))) }
	link := func(r *row23, p, to string) {
		r.t.Helper()
		must23(r.t, os.Link(r.path("personal/"+p), r.path("personal/"+to)))
	}
	below := func(r *row23) { // u/ is to be looked at, with what is in it
		r.wr("u/x.md", "HELD\n")
		r.peer("q.md", "Q\n")
		r.looks(2)
		l := r.ledger(r.personal)
		must23(r.t, r.mark(r.personal, map[string]conflict{"u": {}}, &l))
		r.looks(2)
	}
	opened := func(r *row23, looks int, at string) { // m is shut, and opened when q.md is there and was saved
		r.wr("m/s.md", "HELD\n")
		r.peer("q.md", "Q\n")
		r.looks(3)
		r.sh("m", 0o300)
		r.looks(looks)
		r.mv("q.md", at)
		saveByRename(r.t, r.path("personal/"+at), "Q\nmore\n")
		r.sh("m", 0o755)
	}
	away := func(r *row23) { // m is outside as a look comes by, and a file is at its name; it is back when q.md is moved
		r.wr("m/s.md", "HELD\n")
		r.peer("q.md", "Q\n")
		r.looks(3)
		r.mv("m", "../x")
		r.wr("m", "A FILE\n")
		r.looks(1)
		rm(r, "m")
		r.mv("../x", "m")
		r.mv("q.md", "m/s.md")
		saveByRename(r.t, r.path("personal/m/s.md"), "Q\nmore\n")
	}
	both := func(r *row23) { // both changed a.md, and here it is A.md by now
		r.peer("a.md", "BASE\n")
		r.looks(3)
		r.wr("a.md", "MINE\n")
		r.peer("a.md", "THEIRS\n")
		r.looks(2)
		r.conflicting(r.personal, "a.md")
		r.mv("a.md", "A.md")
		r.looks(2)
	}
	waited := func(r *row23) { // what waits at a.md met one of a revision, and it is A.md by now
		r.held("a.md")
		r.peer("a.md", "THEIRS\n")
		r.looks(3)
		r.mv("a.md", "A.md")
		r.looks(2)
	}
	inside := func(r *row23) { // d/h.md waits, and so does h.md; what waited at d/h.md is outside, and a directory is there
		r.wr("h.md", "HELD\n")
		r.wr("d/h.md", "HELD 2\n")
		r.peer("q.md", "Q\n")
		r.looks(3)
		r.mv("d/h.md", "../x")
		r.mkdir("d/h.md")
	}
	cased := func(r *row23, m os.FileMode) { // the same, and it is at D/H.md as a look comes by
		inside(r)
		r.mkdir("D")
		r.mv("../x", "D/H.md")
		r.sh("D", m)
		r.looks(1)
		r.mv("D/H.md", "d/h.md/s.md")
		r.sh("D", 0o755)
	}
	for _, c := range []struct {
		name, by, backlog string
		apart             bool // a volume that tells cases apart
		do                func(r *row23)
		sent              files // but for z.md; nil: nothing was
		here              files
	}{
		// (1)
		{"h.md is renamed", renamed1, "BL-296", false, func(r *row23) { held(r); r.mv("h.md", "x.md") }, files{"q.md": "Q\n", "x.md": "HELD\n"}, files{"x.md": "HELD\n"}},
		{"h.md is renamed while the Worker is off", renamed1, "BL-296", false, func(r *row23) { held(r); r.mv("h.md", "x.md"); r.restart() }, files{"q.md": "Q\n", "x.md": "HELD\n"}, files{"x.md": "HELD\n"}},
		{"the directory of h.md is renamed", dir8, "BL-296", false, func(r *row23) { r.wr("d/h.md", "HELD\n"); r.peer("q.md", "Q\n"); r.looks(3); r.mv("d", "e") }, files{"q.md": "Q\n", "e/h.md": "HELD\n"}, files{"e/h.md": "HELD\n"}},
		{"a directory nobody can list is renamed, and can be listed then", dark9, "BL-296", false, func(r *row23) {
			r.wr("m/s.md", "HELD\n")
			r.sh("m", 0o300)
			r.peer("q.md", "Q\n")
			r.looks(3)
			r.mv("m", "e")
			r.looks(2)
			r.sh("e", 0o755)
		}, files{"q.md": "Q\n", "e/s.md": "HELD\n"}, files{"e/s.md": "HELD\n"}},
		{"h.md gets a second name, and another file is put at the first", second10, "BL-296", false, func(r *row23) { held(r); link(r, "h.md", "x.md"); rm(r, "h.md"); r.wr("h.md", "ANOTHER\n") }, files{"q.md": "Q\n", "x.md": "HELD\n"}, files{"x.md": "HELD\n", "h.md": "ANOTHER\n"}},
		{"h.md gets a second name, and is removed", second10, "BL-296", false, func(r *row23) { held(r); link(r, "h.md", "x.md"); rm(r, "h.md") }, files{"q.md": "Q\n", "x.md": "HELD\n"}, files{"x.md": "HELD\n"}},
		{"h.md gets a second name, and is renamed", second10, "BL-296", false, func(r *row23) { held(r); link(r, "h.md", "x.md"); r.mv("h.md", "y.md") }, files{"q.md": "Q\n", "x.md": "HELD\n", "y.md": "HELD\n"}, files{"x.md": "HELD\n", "y.md": "HELD\n"}},
		{"h.md gets a second name, and another file is put at the first when a look saw both", closed, "", false, func(r *row23) {
			held(r)
			link(r, "h.md", "x.md")
			r.looks(2)
			rm(r, "h.md")
			r.wr("h.md", "ANOTHER\n")
		}, nil, files{"x.md": "HELD\n", "h.md": "ANOTHER\n"}},
		{"d/h.md is outside while a look lists the directory that is there now, and gets a name in it", renamed1, "BL-296", false, func(r *row23) { inside(r); r.looks(1); r.mv("../x", "d/h.md/s.md") }, files{"q.md": "Q\n", "d/h.md/s.md": "HELD 2\n"}, files{"h.md": "HELD\n", "d/h.md/s.md": "HELD 2\n"}},
		{"the same, and no look came by", closed, "", false, func(r *row23) { inside(r); r.mv("../x", "d/h.md/s.md") }, nil, files{"h.md": "HELD\n", "d/h.md/s.md": "HELD 2\n"}},
		{"h.md is renamed into the directory that is at d/h.md now, and a look has listed that", renamed1, "BL-296", false, func(r *row23) { inside(r); r.looks(1); r.mv("h.md", "d/h.md/s.md") }, files{"q.md": "Q\n", "d/h.md/s.md": "HELD\n"}, files{"d/h.md/s.md": "HELD\n"}},
		{"the same, and no look has", closed, "", false, func(r *row23) { inside(r); r.mv("h.md", "d/h.md/s.md") }, nil, files{"d/h.md/s.md": "HELD\n"}},
		{"d/h.md is renamed to D/H.md, where nobody can list D as a look comes by, and into the directory that is at d/h.md now", below11, "BL-296", true, func(r *row23) { cased(r, 0o300) }, files{"q.md": "Q\n", "d/h.md/s.md": "HELD 2\n"}, files{"h.md": "HELD\n", "d/h.md/s.md": "HELD 2\n"}},
		{"the same, and D can be listed", closed, "", true, func(r *row23) { cased(r, 0o755) }, nil, files{"h.md": "HELD\n", "d/h.md/s.md": "HELD 2\n"}},

		// (2), limit 28. Which file the Worker cannot tell: it was off and remembers none, or it has just put
		// the file and no look saw it at the old name (the last (f)). Of each it asks: what waits and is a file
		// that its last look did not see, or that was touched since the record was written, may be the one that is gone.
		{"28 (a): moved and saved by a rename, between two looks", closed38, "", false, func(r *row23) {
			held(r)
			r.mv("q.md", "h.md")
			saveByRename(r.t, r.path("personal/h.md"), "Q\nmore\n")
		}, nil, files{"h.md": "Q\nmore\n"}},
		{"28 (a), (h): the same, and a file that is too large was at q.md when a look came by", closed, "", false, func(r *row23) {
			held(r)
			r.mv("q.md", "h.md")
			saveByRename(r.t, r.path("personal/h.md"), "Q\nmore\n")
			must23(r.t, os.WriteFile(r.path("personal/q.md"), make([]byte, 3<<20), 0o644))
			r.looks(1)
			rm(r, "q.md")
		}, nil, files{"h.md": "Q\nmore\n"}},
		{"28 (a): the same, all of it while the Worker is off", closed44, "", false, func(r *row23) {
			held(r)
			r.mv("q.md", "h.md")
			saveByRename(r.t, r.path("personal/h.md"), "Q\nmore\n")
			must23(r.t, os.WriteFile(r.path("personal/q.md"), make([]byte, 3<<20), 0o644))
			r.restart()
			r.looks(1)
			rm(r, "q.md")
		}, nil, files{"h.md": "Q\nmore\n"}},
		{"28 (a): moved to another case of a waiting name whose file is taken away, and saved by a rename", closed, "", true, func(r *row23) {
			r.held("k.md")
			r.peer("q.md", "Q\n")
			r.looks(3)
			rm(r, "k.md")
			r.mv("q.md", "K.md")
			saveByRename(r.t, r.path("personal/K.md"), "Q\nmore\n")
		}, nil, files{"K.md": "Q\nmore\n"}},
		{"28 (a): moved to another case of a name that is to be looked at, and saved by a rename", closed, "", true, func(r *row23) {
			r.peer("q.md", "Q\n", "u.md", "U\n")
			r.looks(3)
			l := r.ledger(r.personal)
			l.mark(map[string]conflict{"u.md": {Base: l.Files["u.md"], Mine: absent, Theirs: l.Files["u.md"]}}, "")
			must23(r.t, l.forged(r.recordsOf(r.personal)))
			rm(r, "u.md")
			r.looks(2)
			r.mv("q.md", "U.md")
			saveByRename(r.t, r.path("personal/U.md"), "Q\nmore\n")
		}, nil, files{"U.md": "Q\nmore\n"}},
		{"28 (a): moved and written in place, between two looks", closed, "", false, func(r *row23) { held(r); r.mv("q.md", "h.md"); appendTo(r, "h.md", "more\n") }, nil, files{"h.md": "Q\nmore\n"}},
		{"28 (a): moved and written, while the Worker is off", closed44, "", false, func(r *row23) { held(r); r.mv("q.md", "h.md"); appendTo(r, "h.md", "more\n"); r.restart() }, nil, files{"h.md": "Q\nmore\n"}},
		{"28 (b): moved to a name that waited before, while the Worker is off", closed44, "", false, func(r *row23) { held(r); r.mv("q.md", "h.md"); r.restart() }, nil, files{"h.md": "Q\n"}},
		{"28 (b): the same while it runs", closed, "", false, func(r *row23) { held(r); r.mv("q.md", "h.md") }, nil, files{"h.md": "Q\n"}},
		{"28 (c): saved by a rename and moved, between two looks", closed38, "", false, func(r *row23) {
			held(r)
			saveByRename(r.t, r.path("personal/q.md"), "Q\nmore\n")
			r.mv("q.md", "h.md")
		}, nil, files{"h.md": "Q\nmore\n"}},
		{"28 (f): moved right after --theirs put it, before any look saw it", closed38, "", false, func(r *row23) {
			held(r)
			r.wr("q.md", "MINE\n")
			r.peer("q.md", "THEIRS\n")
			r.looks(2)
			r.cmd("theirs", "q.md")
			r.mv("q.md", "h.md")
		}, nil, files{"h.md": "THEIRS\n"}},
		{"28 (f): moved right after --mine made it a file of its own, before any look saw that", closed38, "", false, func(r *row23) {
			r.wr("h2.md", "HELD 2\n")
			held(r)
			rm(r, "q.md")
			link(r, "h2.md", "q.md")
			r.looks(2)
			r.cmd("mine", "q.md")
			r.mv("q.md", "h.md")
		}, nil, files{"h.md": "HELD 2\n", "h2.md": "HELD 2\n"}},
		{"28 (g): moved below a marked directory and written, while the Worker is off", closed44, "", false, func(r *row23) {
			below(r)
			r.mv("q.md", "u/q.md")
			appendTo(r, "u/q.md", "more\n")
			r.restart()
		}, nil, files{"u/q.md": "Q\nmore\n", "u/x.md": "HELD\n"}},
		{"28 (g): moved there while it is off, and not written", closed, "", false, func(r *row23) { below(r); r.mv("q.md", "u/q.md"); r.restart() }, nil, files{"u/q.md": "Q\n"}},
		{"28 (g): moved there and saved by a rename, while it runs", closed, "", false, func(r *row23) {
			below(r)
			r.mv("q.md", "u/q.md")
			saveByRename(r.t, r.path("personal/u/q.md"), "Q\nmore\n")
		}, nil, files{"u/q.md": "Q\nmore\n"}},
		{"28 (h): moved over h.md, and a file that is too large was at q.md when looks came by", closed, "", false, func(r *row23) {
			held(r)
			r.mv("q.md", "h.md")
			must23(r.t, os.WriteFile(r.path("personal/q.md"), make([]byte, 3<<20), 0o644))
			r.looks(2)
			rm(r, "q.md")
		}, nil, files{"h.md": "Q\n"}},
		{"28 (h): the same, and that file could not be read", closed, "", false, func(r *row23) {
			held(r)
			r.mv("q.md", "h.md")
			r.wr("q.md", "OTHER\n")
			must23(r.t, os.Chmod(r.path("personal/q.md"), 0))
			r.looks(2)
			rm(r, "q.md")
		}, nil, files{"h.md": "Q\n"}},
		{"28 (h): the same, and that file was removed before it had settled", closed, "", false, func(r *row23) {
			held(r)
			r.mv("q.md", "h.md")
			r.wr("q.md", "OTHER\n")
			r.looks(1)
			rm(r, "q.md")
		}, nil, files{"h.md": "Q\n"}},
		{"28 (i): moved over h.md, a directory was at q.md when a look came by, and h.md was saved by a rename", closed, "", false, func(r *row23) {
			held(r)
			r.mv("q.md", "h.md")
			r.mkdir("q.md")
			r.looks(1)
			saveByRename(r.t, r.path("personal/h.md"), "Q\nmore\n")
			r.looks(1)
			rm(r, "q.md")
		}, nil, files{"h.md": "Q\nmore\n"}},
		{"28 (i): the same, not saved, and the Worker was started anew", closed, "", false, func(r *row23) {
			held(r)
			r.mv("q.md", "h.md")
			r.mkdir("q.md")
			r.looks(1)
			r.restart()
			rm(r, "q.md")
		}, nil, files{"h.md": "Q\n"}},
		{"28 (h): moved to another case of h.md, and a file that is no text was at q.md when looks came by", closed, "", true, func(r *row23) {
			held(r)
			r.mv("q.md", "H.md")
			r.wr("q.md", "\x00bin\n")
			r.looks(2)
			rm(r, "q.md")
		}, nil, files{"h.md": "HELD\n", "H.md": "Q\n"}},
		{"28 (h): moved into a directory that can be listed again, and the same", closed, "", false, func(r *row23) {
			r.wr("m/s.md", "HELD\n")
			r.sh("m", 0o300)
			r.peer("q.md", "Q\n")
			r.looks(3)
			r.sh("m", 0o755)
			r.mv("q.md", "m/q.md")
			r.wr("q.md", "\x00bin\n")
			r.looks(2)
			rm(r, "q.md")
		}, nil, files{"m/s.md": "HELD\n", "m/q.md": "Q\n"}},
		{"28: moved over h.md, and a directory was at q.md when a look came by", closed, "", false, func(r *row23) {
			held(r)
			r.mv("q.md", "h.md")
			r.mkdir("q.md")
			r.looks(1)
			rm(r, "q.md")
		}, nil, files{"h.md": "Q\n"}},
		{"28: moved over h.md, and another file was at q.md, but no look came by", closed, "", false, func(r *row23) {
			held(r)
			r.mv("q.md", "h.md")
			r.wr("q.md", "OTHER\n")
			rm(r, "q.md")
		}, nil, files{"h.md": "Q\n"}},
		{"28: moved over h.md and asked about, and then another file was at q.md", closed, "", false, func(r *row23) {
			held(r)
			r.mv("q.md", "h.md")
			r.looks(2)
			r.wr("q.md", "OTHER\n")
			r.looks(1)
			rm(r, "q.md")
		}, nil, files{"h.md": "Q\n"}},
		{"28: moved into a directory that can be listed again and saved by a rename, between two looks", closed, "", false, func(r *row23) {
			r.wr("m/s.md", "HELD\n")
			r.sh("m", 0o300)
			r.peer("q.md", "Q\n")
			r.looks(3)
			r.sh("m", 0o755)
			r.mv("q.md", "m/q.md")
			saveByRename(r.t, r.path("personal/m/q.md"), "Q\nmore\n")
		}, nil, files{"m/q.md": "Q\nmore\n", "m/s.md": "HELD\n"}},
		{"28 (d): moved into a directory that waits, for nobody can list it", closed, "", false, func(r *row23) {
			r.wr("m/s.md", "HELD\n")
			r.sh("m", 0o300)
			r.peer("q.md", "Q\n")
			r.looks(3)
			r.mv("q.md", "m/q.md")
		}, nil, files{"m/q.md": "Q\n", "m/s.md": "HELD\n"}},
		{"28 (d): moved into a directory that nobody can list and that does not wait", closed, "", false, func(r *row23) {
			r.peer("q.md", "Q\n", "m/k.md", "K\n")
			r.looks(3)
			r.sh("m", 0o300)
			r.looks(2)
			r.mv("q.md", "m/q.md")
		}, nil, files{"m/q.md": "Q\n", "m/k.md": "K\n"}},
		{"28 (j): moved over what waits in a directory that no look could list, saved by a rename, and it can be listed (850823)", closed, "", false, func(r *row23) { opened(r, 2, "m/s.md") }, nil, files{"m/s.md": "Q\nmore\n"}},
		{"28 (j): the same, and the Worker was started anew", closed, "", false, func(r *row23) { opened(r, 2, "m/s.md"); r.restart() }, nil, files{"m/s.md": "Q\nmore\n"}},
		{"28 (j): it was shut and opened between two looks (841903, 865460)", closed, "", false, func(r *row23) { opened(r, 0, "m/s.md") }, nil, files{"m/s.md": "Q\nmore\n"}},
		{"28 (j): it was elsewhere as a look came by, and a file stood at its name (866927)", closed, "", false, func(r *row23) { away(r) }, nil, files{"m/s.md": "Q\nmore\n"}},
		{"28 (j): that, and the Worker was started anew", closed, "", false, func(r *row23) { away(r); r.restart() }, nil, files{"m/s.md": "Q\nmore\n"}},
		{"28 (j): the same, over another case of what waits", closed, "", true, func(r *row23) { r.wr("m/S.md", "HELD 2\n"); opened(r, 0, "m/S.md") }, nil, files{"m/S.md": "Q\nmore\n", "m/s.md": "HELD\n"}},
		{"28 (k): moved over another case of what waits, while the Worker is off", closed44, "", true, func(r *row23) {
			held(r)
			r.wr("H.md", "HELD 2\n")
			r.looks(2)
			r.mv("q.md", "H.md")
			r.restart()
		}, nil, files{"h.md": "HELD\n", "H.md": "Q\n"}},
		{"28 (k): the same while it runs", closed, "", true, func(r *row23) { held(r); r.wr("H.md", "HELD 2\n"); r.looks(2); r.mv("q.md", "H.md") }, nil, files{"h.md": "HELD\n", "H.md": "Q\n"}},
		{"28 (l): a new file, moved over what waits before it could be sent, and the Worker was started anew", closed, "", false, func(r *row23) {
			held(r)
			r.wr("n.md", "N\n")
			r.plane.publishErr = errors.New("this PC is offline")
			r.looks(2)
			r.mv("n.md", "h.md")
			r.plane.publishErr = nil
			r.restart()
		}, nil, files{"q.md": "Q\n", "h.md": "N\n"}},
		{"28 (e): copied over h.md, and then removed", copied2, "BL-318", false, func(r *row23) { held(r); r.wr("h.md", "Q\n"); rm(r, "q.md") }, files{}, files{"h.md": "Q\n"}},
		{"28 (f): moved right after the Worker put it, before any look saw it", closed38, "", false, func(r *row23) {
			r.wr("h.md", "HELD\n")
			r.peer()
			r.looks(3)
			moved := false
			r.syncer.fault = func(step, _ string) error {
				if step == "recorded" && !moved {
					moved = true
					r.mv("q.md", "h.md")
				}
				return nil
			}
			r.peer("q.md", "Q\n")
			r.looks(1)
			if !moved {
				r.t.Error("the moment was not met")
			}
		}, nil, files{"h.md": "Q\n"}},

		// Item 20
		{"20: moved to a name at which another PC made a file too", item20, "BL-318", false, func(r *row23) {
			r.peer("q.md", "Q\n")
			r.looks(3)
			r.mv("q.md", "n.md")
			r.peer("q.md", "Q\n", "n.md", "PEER\n")
		}, files{"n.md": "PEER\n"}, files{"n.md": "Q\n"}},
		{"20: moved over a file that another PC removed and this one changed", item20, "BL-318", false, func(r *row23) {
			r.peer("q.md", "Q\n", "c.md", "BASE\n")
			r.looks(3)
			r.wr("c.md", "MINE\n")
			r.peer("q.md", "Q\n")
			r.looks(2)
			r.conflicting(r.personal, "c.md")
			r.mv("q.md", "c.md")
		}, files{}, files{"c.md": "Q\n"}},
		{"20: the same below a name that is to be looked at", closed, "", false, func(r *row23) {
			r.peer("q.md", "Q\n", "d/c.md", "BASE\n")
			r.looks(3)
			r.wr("d/c.md", "MINE\n")
			r.peer("q.md", "Q\n")
			r.looks(2)
			r.conflicting(r.personal, "d/c.md")
			l := r.ledger(r.personal)
			l.mark(map[string]conflict{"d": {Theirs: sha256Hex([]byte("a file\n"))}}, "")
			must23(r.t, l.forged(r.recordsOf(r.personal)))
			r.looks(2)
			r.mv("q.md", "d/c.md")
		}, nil, files{"d/c.md": "Q\n"}},
		{"20: moved to another case of a file that both changed", item20, "BL-318", true, func(r *row23) {
			r.peer("q.md", "Q\n", "c.md", "BASE\n")
			r.looks(3)
			r.wr("c.md", "MINE\n")
			r.peer("q.md", "Q\n", "c.md", "THEIRS\n")
			r.looks(2)
			r.conflicting(r.personal, "c.md")
			r.mv("q.md", "C.md")
		}, files{"c.md": "THEIRS\n"}, files{"C.md": "Q\n", "c.md": "MINE\n"}},

		{"20: moved to a name that another PC has in another case", case20, "BL-318", false, func(r *row23) {
			r.peer("q.md", "Q\n", "d/k.md", "K\n")
			r.looks(3)
			r.peer("q.md", "Q\n", "d/k.md", "K\n", "d/H.md", "PEER\n")
			r.mv("q.md", "d/h.md")
		}, files{"d/k.md": "K\n", "d/H.md": "PEER\n"}, files{"d/h.md": "Q\n"}},

		// (3), limit 39
		{"39: both changed it, A.md, --theirs, another PC removes it", theirs3, "BL-296", true, func(r *row23) { both(r); r.cmd("theirs", "a.md"); r.looks(3); r.peer() }, files{"A.md": "MINE\n"}, files{"A.md": "MINE\n"}},
		{"39: the same, and it is removed on this PC", here5, "BL-296", true, func(r *row23) { both(r); r.cmd("theirs", "a.md"); r.looks(3); rm(r, "a.md") }, files{"A.md": "MINE\n"}, files{"A.md": "MINE\n"}},
		{"39: both changed it, A.md, --mine of the old name", mine6, "BL-296", true, func(r *row23) { both(r); r.cmd("mine", "a.md") }, files{"A.md": "MINE\n"}, files{"A.md": "MINE\n"}},
		{"39: both changed it, A.md, and that gets a second name", link7, "BL-296", true, func(r *row23) { both(r); link(r, "A.md", "l.md") }, files{"a.md": "THEIRS\n", "l.md": "MINE\n"}, files{"A.md": "MINE\n", "l.md": "MINE\n"}},
		{"39: both changed it, A.md, another PC removes it", closed, "", true, func(r *row23) { both(r); r.peer() }, nil, files{"A.md": "MINE\n"}},
		{"39: what waited met theirs, A.md, --theirs, another PC removes it", closed, "", true, func(r *row23) { waited(r); r.cmd("theirs", "a.md"); r.looks(3); r.peer() }, nil, files{"A.md": "SECRET\n"}},
		{"39: what waited met theirs, A.md, --mine of the old name", closed, "", true, func(r *row23) { waited(r); r.cmd("mine", "a.md") }, nil, files{"A.md": "SECRET\n"}},
		{"39: what waited met theirs, A.md, and that gets a second name", closed, "", true, func(r *row23) { waited(r); link(r, "A.md", "l.md") }, nil, files{"A.md": "SECRET\n", "l.md": "SECRET\n"}},
		{"h.md gets a second name, and is renamed when a look saw both", closed, "", false, func(r *row23) { held(r); link(r, "h.md", "x.md"); r.looks(2); r.mv("h.md", "y.md") }, nil, files{"x.md": "HELD\n", "y.md": "HELD\n"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			mayListAll(t)
			if c.apart {
				caseCounts(t)
			}
			if c.by == "" || strings.HasPrefix(c.by, closed) != (c.backlog == "") {
				t.Fatal("a row that is open names its decision and its entry in the backlog")
			}
			r := &row23{env: newEnv(t)}
			r.plane.scopes = []*Scope{r.personal}
			t.Cleanup(func() { _ = os.Chmod(r.path("personal/m"), 0o755) })
			c.do(r)
			r.syncer.fault = nil
			r.someLooks(6)
			status := r.statusLines()
			sent := r.sentOf()
			delete(sent, "z.md")
			if (sent == nil) != (c.sent == nil) || !maps.Equal(sent, c.sent) {
				t.Errorf("(%s, %s) sent %v, not %v; %v; %s", c.by, c.backlog, sent, c.sent, r.errs, status)
			}
			_ = os.Chmod(r.path("personal/m"), 0o755)
			here := filesBelow(t, r.path("personal"))
			for p, text := range c.here {
				if here[p] != text {
					t.Errorf("%s holds %q here, not %q", p, here[p], text)
				}
			}
		})
	}
}

// The last row of item 20 above, and how its user ends it: the status names the file, and a name
// that is free brings it to the other PCs, with no command.
func TestAFreeNameEndsTheHalfOfAMove(t *testing.T) {
	t.Parallel()
	for _, to := range []string{"q.md", "o.md"} {
		r := &row23{env: newEnv(t)}
		r.plane.scopes = []*Scope{r.personal}
		r.peer("q.md", "Q\n", "d/k.md", "K\n")
		r.looks(3)
		r.peer("q.md", "Q\n", "d/k.md", "K\n", "d/H.md", "PEER\n")
		r.mv("q.md", "d/h.md")
		r.looks(4)
		if why := r.statusOf(r.personal).Unsynced["d/h.md"]; why != whyCase {
			t.Errorf("the status says %q of d/h.md; %s", why, r.statusLines())
		}
		r.mv("d/h.md", to)
		r.looks(4)
		if sent := r.sentOf(); sent[to] != "Q\n" || sent["d/H.md"] != "PEER\n" || len(r.statusOf(r.personal).Unsynced) > 0 {
			t.Errorf("back at %s: sent %v; %s", to, sent, r.statusLines())
		}
		if text := filesBelow(t, r.path("personal"))["d/H.md"]; text != "PEER\n" {
			t.Errorf("the other PC's file is %q here", text)
		}
	}
}

// A move whose new name no revision can have beside what it has: the removal goes out alone, and the new name does not
// (ADR-037, what awaits approval, 20). Two of these were accepted for a time by owner decisions 36 and 42, and the other
// seven by decision 46, 5: in the isolated environment alone, until P2. None is right: this says what happens, and that what the user has is here, is told of, and goes out from
// a name that is free, with no command. main does the same.
func TestDecision46AMoveToANameOfAnotherCase(t *testing.T) {
	t.Parallel()
	folds := insensitive(t)
	for _, c := range []struct {
		name string
		two  bool // it takes a volume that tells case
		do   func(r *row23)
		at   string
	}{
		{"a file of the revision", true, func(r *row23) { r.peer("q.md", "Q\n", "d/k.md", "K\n"); r.looks(3); r.mv("q.md", "d/K.md") }, "d/K.md"},
		{"a file of the revision, changed here and there", true, func(r *row23) {
			r.peer("q.md", "Q\n", "d/k.md", "K\n")
			r.looks(3)
			r.wr("d/k.md", "MINE\n")
			r.peer("q.md", "Q\n", "d/k.md", "THEIRS\n")
			r.looks(2)
			r.mv("q.md", "d/K.md")
		}, "d/K.md"},
		{"a file of the revision, come since", false, func(r *row23) { // 762280, owner decision 42, 4
			r.peer("q.md", "Q\n", "d/k.md", "K\n")
			r.looks(3)
			r.peer("q.md", "Q\n", "d/k.md", "K\n", "d/H.md", "PEER\n")
			r.mv("q.md", "d/h.md")
		}, "d/h.md"},
		{"a directory of the revision", true, func(r *row23) { // owner decision 36, 2-2: 20 (2)
			r.peer("q.md", "Q\n", "d/k.md", "K\n")
			r.looks(3)
			r.mkdir("D")
			r.mv("q.md", "D/q.md")
		}, "D/q.md"},
		{"a directory of the revision, come since", false, func(r *row23) { // 936607
			r.peer("q.md", "Q\n")
			r.looks(3)
			r.mkdir("d")
			r.mv("q.md", "d/q.md")
			r.peer("q.md", "Q\n", "D/k.md", "K\n")
		}, "d/q.md"},
		{"its directory is a file of the revision", true, func(r *row23) {
			r.peer("q.md", "Q\n", "k.md", "K\n")
			r.looks(3)
			r.mkdir("K.md")
			r.mv("q.md", "K.md/q.md")
		}, "K.md/q.md"},
		{"its directory is a file of the revision, come since, in the same case", false, func(r *row23) {
			r.peer("q.md", "Q\n")
			r.looks(3)
			r.mkdir("k.md")
			r.mv("q.md", "k.md/q.md")
			r.peer("q.md", "Q\n", "k.md", "K\n")
		}, "k.md/q.md"},
		{"a new file of this PC", true, func(r *row23) { r.peer("q.md", "Q\n"); r.looks(3); r.wr("N.md", "NEW\n"); r.mv("q.md", "n.md") }, "n.md"},
		{"a new directory of this PC", true, func(r *row23) {
			r.peer("q.md", "Q\n")
			r.looks(3)
			r.wr("M/x.md", "NEW\n")
			r.mkdir("m")
			r.mv("q.md", "m/q.md")
		}, "m/q.md"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			if folds && c.two {
				t.Skip("the two names are one here")
			}
			r := &row23{env: newEnv(t)}
			r.plane.scopes = []*Scope{r.personal}
			c.do(r)
			r.looks(6)
			if sent, here, why := r.sentOf(), filesBelow(t, r.path("personal")), r.statusOf(r.personal).Unsynced[c.at]; sent["q.md"] != "" || sent[c.at] != "" || here[c.at] != "Q\n" || why != whyCase {
				t.Fatalf("it is not as ADR-037 says: the others have %v, here is %v; %s", sent, here, r.statusLines())
			}
			r.mv(c.at, "free.md")
			r.looks(6)
			if sent := r.sentOf(); sent["free.md"] != "Q\n" || len(r.ledger(r.personal).Uncertain) > 0 {
				t.Errorf("from a name that is free: the others have %v; %s", sent, r.statusLines())
			}
		})
	}
}

// Whatever waits beside it, a file that is saved goes out at the very look it goes out at with
// nothing beside it: after the twelve seconds, and a removal after the two (owner decision 38,
// 1, the conditions on ordinary saves and on time). But for one, since what waits and was saved by a
// rename may be the file that is gone: of a removal between the same two looks the user is asked. That is a
// price of the rule, accepted for a time (owner decision 42, 1; BL-296). Before, it went out at the look at
// which it goes out alone, as the others here do.
func TestDecision38WhatWaitsCostsAnOrdinarySaveNothing(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	when := func(beside bool, act func(q *quietEnv)) (looks int) {
		q := newQuietEnv(t)
		if beside {
			l := q.ledger(q.personal)
			l.Conflicts = map[string]conflict{"c.md": {Base: sha256Hex([]byte("WAS\n")), Mine: sha256Hex([]byte("C\n"))}}
			l.hold("h.md")
			l.hold("d/h.md")
			l.hold("m")
			must23(t, l.forged(q.recordsOf(q.personal)))
			for _, p := range []string{"c.md", "h.md", "d/h.md", "m/s.md"} {
				q.write("personal/"+p, strings.ToUpper(p[:1])+"\n")
			}
			q.does(q.shuts("m", 0o300))
			t.Cleanup(func() { _ = os.Chmod(q.path("personal/m"), 0o755) })
			q.after(time.Second)
			q.after(time.Second) // two looks found m so (one: TestReport25WhatElseMayComeBetween, the prices)
		}
		act(q)
		for looks = 1; looks < 60 && len(q.plane.published) == 0; looks++ {
			q.after(time.Second)
		}
		if held := q.heldNow(); beside && len(held) != 3 {
			t.Errorf("held are %v", held)
		}
		return looks
	}
	waiting := func(q *quietEnv) { // what waits, where something does, is saved by a rename between the same two looks
		if _, err := os.Lstat(q.path("personal/h.md")); err == nil {
			saveByRename(t, q.path("personal/h.md"), "H2\n")
		}
	}
	const asked = "a removal, and h.md saved by a rename"
	for name, act := range map[string]func(q *quietEnv){
		"a save in place":                      func(q *quietEnv) { q.write("personal/notes.md", "v2\n") },
		"a save by a rename":                   func(q *quietEnv) { saveByRename(t, q.path("personal/notes.md"), "v2\n") },
		"a new file":                           func(q *quietEnv) { q.write("personal/new.md", "new\n") },
		"a new file beside h.md":               func(q *quietEnv) { q.write("personal/d/new.md", "new\n") },
		"a rename":                             func(q *quietEnv) { q.does(renamed("notes.md", "other.md")) },
		"a removal":                            func(q *quietEnv) { q.remove("personal/notes.md") },
		"both saved by a rename":               func(q *quietEnv) { waiting(q); saveByRename(t, q.path("personal/notes.md"), "v2\n") },
		asked:                                  func(q *quietEnv) { waiting(q); q.remove("personal/notes.md") },
		"a rename, and h.md saved by a rename": func(q *quietEnv) { waiting(q); q.does(renamed("notes.md", "other.md")) },
	} {
		alone, with := when(false, act), when(true, act)
		t.Logf("%s: at look %d, one a second; with much that waits at %d", name, alone, with)
		if name == asked {
			if alone != 4 || with != 60 {
				t.Errorf("%s goes out at look %d, and at look %d where something waits", name, alone, with)
			}
			continue
		}
		if alone != with || alone >= 30 {
			t.Errorf("%s goes out at look %d, and at look %d where something waits", name, alone, with)
		}
	}
}
