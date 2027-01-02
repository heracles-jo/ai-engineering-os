//go:build darwin || linux

package configsync

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// The table of judge (ADR-037, "판정의 표"): every operation × what the
// path holds × what the staging name holds, after a stop and live, with
// the state the path ends in and what becomes of the object at the
// staging name. The objects are W (the Worker's file), F (what the path
// held, as it was read), U (a save that is to go back), nothing (∅) and
// another object (o), each at the path and at the name by a link of the
// one recorded, so that identity and content are the recorded ones. The
// name may also hold f: the object the path held before the move (From:
// F, or W for a move that undoes), written since it was read (the
// identity recorded, another content); nothing, where the path held
// nothing.
//
// A cell is two letters. The state: D done (the forward move verified,
// or, for an undoing not made, the forward move as it was), S a save that
// is to go back, U the user's (an ordinary change of this PC), B back as
// before, W waits (uncertain, marked), - not made (as before the move).
// What becomes of the object at the name: d deletable (the Worker's own,
// or what the path held), k kept, s the save to go back, - nothing
// recorded. A third letter, ?, says the path is marked for what came out
// of it: what is not the object read there with the content read is not
// proven to be a save made at the path, the object read with other
// content (f) included, which may have been written through its name in
// the staging directory (step.Doubt; owner decision 29, items 1 and 3;
// Codex R9-H1).

var judgeObjects = []string{"W", "F", "U", "∅", "o"}

// judgeNames are what the staging name may hold.
var judgeNames = []string{"W", "F", "U", "∅", "o", "f"}

// judgeOps: the move, the object moved and what the path held before
// (From), as each live site records them.
var judgeOps = []struct{ name, kind, moving, from string }{
	{"place", movePlace, "W", "F"},
	{"new", movePlace, "W", "∅"},
	{"take", moveTake, "F", "F"},
	{"give", moveGive, "U", "W"},
	{"give-into-empty", moveGive, "U", "∅"},
	{"back", moveBack, "F", "W"},
	{"draw", moveDraw, "W", "W"},
	{"put-back", moveBack, "F", "∅"},
}

// judgeCell runs judge once: op, the path holding p, the name holding s. The
// object who ("": none) is told to have been made at the time as, which is
// not the one recorded ("": nothing says when).
func judgeCell(t *testing.T, opIndex int, p, s string, live bool, who, as string) string {
	t.Helper()
	op := judgeOps[opIndex]
	dir := t.TempDir()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	tr := tree{root: root, unsynced: true}
	d, err := tr.makeStaging()
	if err != nil {
		t.Fatal(err)
	}
	pl := &placer{t: tr, d: d, j: &journal{Changes: []change{{Path: "a.md"}}, Steps: map[string]*step{}}}
	defer pl.close()
	obj := map[string]object{"∅": {}}
	for _, name := range []string{"W", "F", "U"} {
		for {
			at := filepath.Join(dir, tmpDir, "obj-"+name)
			if err := os.WriteFile(at, []byte(strings.ToLower(name)+"\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			h, err := pl.pin("obj-" + name)
			if err != nil {
				t.Fatal(err)
			}
			h.close()
			alone := true
			for _, o := range obj {
				alone = alone && o.Born != h.o.Born
			}
			if who == "" || alone {
				obj[name] = h.o
				break
			}
			// The seam below knows who by its time: no other object has
			// it. (A file system that tells times by the tick of the
			// clock, as ext4, gives several files one.)
			if err := os.Remove(at); err != nil {
				t.Fatal(err)
			}
			time.Sleep(time.Millisecond)
		}
	}
	put := func(what, at string) {
		switch what {
		case "∅":
		case "o":
			if err := os.WriteFile(at, []byte("other\n"), 0o644); err != nil {
				t.Fatal(err)
			}
		case "f":
			if op.from == "∅" {
				return
			}
			if err := os.Link(filepath.Join(dir, tmpDir, "obj-"+op.from), at); err != nil {
				t.Fatal(err)
			}
			writeInPlace(t, at, "written since\n")
		default:
			if err := os.Link(filepath.Join(dir, tmpDir, "obj-"+what), at); err != nil {
				t.Fatal(err)
			}
		}
	}
	put(p, filepath.Join(dir, "a.md"))
	put(s, filepath.Join(dir, tmpDir, "n"))
	named := func(name string) *object {
		o := obj[name]
		if name != "∅" && o.ID != "" {
			o.Name = "n"
		}
		return &o
	}
	at := func(name string) *object { o := obj[name]; o.Name = ""; return &o }
	st := &step{I: 0, To: "n", Kind: op.kind, Moving: named(op.moving), From: at(op.from)}
	if op.from == "∅" {
		st.From = &object{}
	}
	switch op.name {
	case "place", "new":
		st.Staged = named("W")
	case "give":
		st.Save, st.Over, st.OverOwn = named("U"), at("W"), true
	case "give-into-empty":
		st.Save, st.Over, st.OverOwn = named("U"), &object{}, false
	case "back", "draw":
		st.Placed = at("W")
	case "put-back":
		st.Out, st.Taken = named("F"), true
	}
	pl.j.Steps["a.md"] = st
	if who != "" {
		bornOther.Store(dir, func(born string) string {
			if born == obj[who].Born {
				return as
			}
			return born
		})
		defer bornOther.Delete(dir)
	}
	if err := pl.judge("a.md", st, live); err != nil {
		t.Fatalf("%s p=%s s=%s live=%v: %v", op.name, p, s, live, err)
	}
	return judgeCode(st, op.name)
}

// judgeCode is the cell of the state st ended in.
func judgeCode(st *step, op string) string {
	state := map[pathState]string{
		stateNone: "-", stateMoving: "?", stateWaits: "W", stateSave: "S",
		stateUsers: "U", stateBack: "B", stateTaken: "D", statePlaced: "D",
	}[st.state()]
	name := "-"
	in := func(list []object) bool {
		for _, o := range list {
			if o.Name == "n" {
				return true
			}
		}
		return false
	}
	switch {
	case st.Save != nil && st.Save.Name == "n":
		name = "s"
	case st.Out != nil && st.Out.Name == "n" && op != "put-back", in(st.Own):
		name = "d"
	case in(st.Kept):
		name = "k"
	}
	if st.Doubt {
		return state + name + "?"
	}
	return state + name
}

// judgeTable is the expected table: for each operation, after a stop and
// live, a row per what the path holds (W F U ∅ o), a cell per what the
// staging name holds (W F U ∅ o f). It is the table of ADR-037 ("판정의
// 표"), line by line.
var judgeTable = map[string][5]string{
	"place stop": {
		"Ss? Dd Ss? W- Ss? Ss?", // p W
		"-- Wk Wk W- Wk Wk",     // p F
		"-- Wk Wk W- Wk Wk",     // p U
		"-- Wk Wk W- Wk Wk",     // p ∅
		"-- Wk Wk W- Wk Wk",     // p o
	},
	"place live": {
		"Ss? Dd Ss? D- Ss? Ss?", // p W
		"Wk Wd Wk W- Wk Wk",     // p F
		"Wk Wd Wk W- Wk Wk",     // p U
		"Wk Wd Wk W- Wk Wk",     // p ∅
		"Wk Wd Wk W- Wk Wk",     // p o
	},
	"new stop": {
		"Dk Dk Dk D- Dk D-", // p W
		"-- Wk Wk W- Wk W-", // p F
		"-- Wk Wk W- Wk W-", // p U
		"-- Wk Wk W- Wk W-", // p ∅
		"-- Wk Wk W- Wk W-", // p o
	},
	"new live": {
		"Dk Dk Dk D- Dk D-", // p W
		"Wk Wk Wk W- Wk W-", // p F
		"Wk Wk Wk W- Wk W-", // p U
		"Wk Wk Wk W- Wk W-", // p ∅
		"Wk Wk Wk W- Wk W-", // p o
	},
	"take stop": {
		"Wk Dd Wk -- Wk Wk",     // p W
		"-k -k -k -- -k Wk",     // p F
		"Wk Dd Wk -- Wk Wk",     // p U
		"Ss? Dd Ss? W- Ss? Ss?", // p ∅
		"Wk Dd Wk -- Wk Wk",     // p o
	},
	"take live": {
		"Uk? Dd Uk? W- Uk? Uk?", // p W
		"Wk Wk Wk W- Wk Uk?",    // p F
		"Uk? Dd Uk? W- Uk? Uk?", // p U
		"Ss? Dd Ss? W- Ss? Ss?", // p ∅
		"Uk? Dd Uk? W- Uk? Uk?", // p o
	},
	"give stop": {
		"Wk Wk Ss W- Wk Wk", // p W
		"Wk Wk Ss W- Wk Wk", // p F
		"Ud Wk Wk W- Wk Wk", // p U
		"Wk Wk Ss W- Wk Wk", // p ∅
		"Wk Wk Ss W- Wk Wk", // p o
	},
	"give live": {
		"Wd Wk Wk W- Wk Wk", // p W
		"Wd Wk Wk W- Wk Wk", // p F
		"Ud Wk Wk U- Wk Wk", // p U
		"Wd Wk Wk W- Wk Wk", // p ∅
		"Wd Wk Wk W- Wk Wk", // p o
	},
	"give-into-empty stop": {
		"Wk Wk Ss W- Wk W-", // p W
		"Wk Wk Ss W- Wk W-", // p F
		"Uk Uk Uk U- Uk U-", // p U
		"Wk Wk Ss W- Wk W-", // p ∅
		"Wk Wk Ss W- Wk W-", // p o
	},
	"give-into-empty live": {
		"Wk Wk Wk W- Wk W-", // p W
		"Wk Wk Wk W- Wk W-", // p F
		"Uk Uk Uk U- Uk U-", // p U
		"Wk Wk Wk W- Wk W-", // p ∅
		"Wk Wk Wk W- Wk W-", // p o
	},
	"back stop": {
		"Wk D- Wk W- Wk Wk",     // p W
		"Bd Ss? Ss? W- Ss? Ss?", // p F
		"Wk D- Wk W- Wk Wk",     // p U
		"Wk D- Wk W- Wk Wk",     // p ∅
		"Wk D- Wk W- Wk Wk",     // p o
	},
	"back live": {
		"Wd Wk Wk W- Wk Wk",     // p W
		"Bd Ss? Ss? B- Ss? Ss?", // p F
		"Wd Wk Wk W- Wk Wk",     // p U
		"Wd Wk Wk W- Wk Wk",     // p ∅
		"Wd Wk Wk W- Wk Wk",     // p o
	},
	"draw stop": {
		"Dk Dk Dk D- Dk Uk?",    // p W
		"Bd Uk? Uk? U- Uk? Uk?", // p F
		"Bd Uk? Uk? U- Uk? Uk?", // p U
		"Bd Ss? Ss? B- Ss? Ss?", // p ∅
		"Bd Uk? Uk? U- Uk? Uk?", // p o
	},
	"draw live": {
		"Wk Wk Wk W- Wk Uk?",    // p W
		"Bd Uk? Uk? W- Uk? Uk?", // p F
		"Bd Uk? Uk? W- Uk? Uk?", // p U
		"Bd Ss? Ss? B- Ss? Ss?", // p ∅
		"Bd Uk? Uk? W- Uk? Uk?", // p o
	},
	"put-back stop": {
		"Wk D- Wk W- Wk W-", // p W
		"Bk Bk Bk B- Bk B-", // p F
		"Wk D- Wk W- Wk W-", // p U
		"Wk D- Wk W- Wk W-", // p ∅
		"Wk D- Wk W- Wk W-", // p o
	},
	"put-back live": {
		"Wk Wk Wk W- Wk W-", // p W
		"Bk Bk Bk B- Bk B-", // p F
		"Wk Wk Wk W- Wk W-", // p U
		"Wk Wk Wk W- Wk W-", // p ∅
		"Wk Wk Wk W- Wk W-", // p o
	},
}

func TestJudgeTable(t *testing.T) {
	t.Parallel()
	var got strings.Builder
	bad := 0
	for i, op := range judgeOps {
		for m, live := range []bool{false, true} {
			fmt.Fprintf(&got, "\t%q: {\n", op.name+[]string{" stop", " live"}[m])
			for r, p := range judgeObjects {
				var cells []string
				for _, s := range judgeNames {
					cells = append(cells, judgeCell(t, i, p, s, live, "", ""))
				}
				row := strings.Join(cells, " ")
				fmt.Fprintf(&got, "\t\t%q, // p %s\n", row, p)
				key := op.name + []string{" stop", " live"}[m]
				if want, ok := judgeTable[key]; !ok || want[r] != row {
					bad++
					t.Errorf("%s, the path holding %s: %s; want %s", key, p, row, want[r])
				}
			}
			fmt.Fprintf(&got, "\t},\n")
		}
	}
	if bad > 0 {
		t.Logf("the table as judged:\n%s", got.String())
	}
}

// The table with one object told to have been made at another time than the
// one recorded, or at a time nothing says, in every cell that holds it. What
// has the identity and the content recorded is not shown to be the object
// recorded then: the cell is that of another object. But for one, which would
// take it for the user's without a word: the file the Worker is to take back
// still at its path, with nothing at the name, waits (Codex R13-H1).
func TestR13JudgeTableWithOtherTimesOfMaking(t *testing.T) {
	t.Parallel()
	cells := 0
	for i, op := range judgeOps {
		for m, live := range []bool{false, true} {
			key := op.name + []string{" stop", " live"}[m]
			for _, p := range judgeObjects {
				for _, s := range judgeNames {
					for _, who := range []string{"W", "F", "U"} {
						if p != who && s != who {
							continue
						}
						other := func(what string) string {
							if what == who {
								return "o"
							}
							return what
						}
						r, c := slices.Index(judgeObjects, other(p)), slices.Index(judgeNames, other(s))
						want := strings.Fields(judgeTable[key][r])[c]
						if key == "draw stop" && p == "W" && s == "∅" {
							want = "W-"
						}
						for _, as := range []string{"", bornText(1234, 0)} {
							cells++
							if got := judgeCell(t, i, p, s, live, who, as); got != want {
								t.Errorf("%s, the path holding %s, the name %s, %s made at %q: %s; want %s", key, p, s, who, as, got, want)
							}
						}
					}
				}
			}
		}
	}
	if cells != 960 {
		t.Errorf("%d cells, want 960", cells)
	}
}
