//go:build darwin || linux

package configsync

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// The order of the record protocol of a directory level (ADR-037 "한
// 단계의 기록 규약", D1–D4): what is on the disk before each act.

// protoWays reads the records of the directories from a log, the first n
// bytes of it; the last of each level.
func protoWays(t *testing.T, logAt string, n int64) map[string]dirEvent {
	t.Helper()
	raw, err := os.ReadFile(logAt)
	if err != nil {
		t.Fatal(err)
	}
	if n >= 0 && n < int64(len(raw)) {
		raw = raw[:n]
	}
	out := map[string]dirEvent{}
	sc := bufio.NewScanner(bytes.NewReader(raw))
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		var r record
		if json.Unmarshal(sc.Bytes(), &r) == nil && r.Way != nil {
			out[r.Way.Path] = *r.Way
		}
	}
	return out
}

// TestWhatIsOnTheDiskBeforeEachActOfTheProtocol: the order the protocol
// states (D1–D4), read at every boundary of every batch, from the log as
// it is on the disk then. A directory is given its name only when its
// making is on the disk; it is removed only when its removal is; and a
// file is moved at a path only when the last the journal tells of each
// directory on its way is on the disk (so: nothing is moved into a
// directory before the record that it was made).
func TestWhatIsOnTheDiskBeforeEachActOfTheProtocol(t *testing.T) {
	t.Parallel()
	type variant struct {
		b     protoBatch
		fails bool
		// put says a file is put into the directory e in the instant of
		// its removal: the removal is not made, and the record of that
		// (D4) is on the disk before the next file is moved through e.
		put bool
	}
	var variants []variant
	for _, b := range protoBatches {
		variants = append(variants, variant{b, false, false}, variant{b, true, false})
	}
	variants = append(variants, variant{protoBatches[0], false, true}, variant{protoBatches[0], true, true})
	for _, v := range variants {
		b, fails := v.b, v.fails
		{
			name := b.name
			if fails {
				name += ", the record fails"
			}
			if v.put {
				name += ", a file put into the directory in the instant of its removal"
			}
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				c := newProtoCell(t, b, fails, false)
				logAt := filepath.Join(c.state, logFile)
				var durable int64
				acts := map[string]int{}
				failed := false
				seam := func(step, p string) error {
					if step == "record" && fails && !failed {
						failed = true
						return errors.New("the record could not be written")
					}
					if v.put && step == "rmdir" && p == "e" && acts["put"] == 0 {
						acts["put"]++
						if err := os.WriteFile(filepath.Join(c.dir, "e", "user.md"), []byte("u\n"), 0o644); err != nil {
							t.Fatal(err)
						}
					}
					switch step {
					case "mkdir", "rmdir":
						acts[step]++
						want := map[string]string{"mkdir": dirMaking, "rmdir": dirRemoving}[step]
						if got := protoWays(t, logAt, durable)[p]; got.State != want {
							t.Errorf("at %s %s the log on the disk tells %q of the level; want %q", step, p, got.State, want)
						}
					case "rename", "link":
						if strings.HasPrefix(p, tmpDir+"/") || strings.HasPrefix(p, asideDir+"/") {
							return nil
						}
						acts["move"]++
						on, all := protoWays(t, logAt, durable), protoWays(t, logAt, -1)
						if v.put && p == "e/y.md" && acts["through"] == 0 {
							acts["through"]++
							if got := all["e"].State; got != dirNot {
								t.Errorf("a file is moved through the directory a file was put into, and the last the journal tells of it is %q; want %q", got, dirNot)
							}
						}
						for dir := path.Dir(p); dir != "."; dir = path.Dir(dir) {
							if on[dir] != all[dir] {
								t.Errorf("a file is moved at %s, and the last the journal tells of %s is %q, which is not on the disk (there: %q)", p, dir, all[dir].State, on[dir].State)
							}
							if s := all[dir].State; s == dirMaking || s == dirRemoving || s == dirRemoved {
								t.Errorf("a file is moved at %s, and the last the journal tells of %s is %q", p, dir, s)
							}
						}
					}
					return nil
				}
				logSyncFaults.Store(c.state, func() error {
					if info, err := os.Stat(logAt); err == nil {
						durable = info.Size()
					}
					return nil
				})
				defer logSyncFaults.Delete(c.state)
				l := c.record()
				root, err := os.OpenRoot(c.dir)
				if err != nil {
					t.Fatal(err)
				}
				defer root.Close()
				tr := tree{root: root, fault: seam, unsynced: true}
				_ = c.guarded(func() error {
					j := &journal{Version: journalVersion, FromCommit: "from", ToCommit: "to", Changes: c.changes}
					return tr.apply(c.app(&l), j)
				})
				if acts["move"] == 0 {
					t.Fatalf("no file was moved: the test does not run what it names (%v)", acts)
				}
				if v.put {
					if acts["put"] == 0 || acts["through"] == 0 {
						t.Fatalf("no removal of the directory was begun, or no file was moved through it after: the test does not run what it names (%v)", acts)
					}
				}
				kinds := make([]string, 0, len(acts))
				for k, n := range acts {
					kinds = append(kinds, fmt.Sprintf("%s %d", k, n))
				}
				sort.Strings(kinds)
				t.Logf("acts: %s", strings.Join(kinds, ", "))
			})
		}
	}
}

// protoRecords reads the records of a log, the first n bytes of it (all
// of it for n < 0); none where there is no log.
func protoRecords(t *testing.T, logAt string, n int64) []record {
	t.Helper()
	raw, err := os.ReadFile(logAt)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	if n >= 0 && n < int64(len(raw)) {
		raw = raw[:n]
	}
	var out []record
	sc := bufio.NewScanner(bytes.NewReader(raw))
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		var r record
		if json.Unmarshal(sc.Bytes(), &r) == nil {
			out = append(out, r)
		}
	}
	return out
}

// TestTheNameOfAKeepingIsOnTheDiskBeforeTheKeeping: what the Worker keeps
// aside is told in the journal, on the disk, before it is moved there
// (Codex R5-M1): a stop of the machine right after the move leaves a
// journal that tells whose names are still to be flushed.
func TestTheNameOfAKeepingIsOnTheDiskBeforeTheKeeping(t *testing.T) {
	t.Parallel()
	_, state, l, tr := keptScope(t)
	logAt := filepath.Join(state, logFile)
	var durable int64
	logSyncFaults.Store(state, func() error {
		if info, err := os.Stat(logAt); err == nil {
			durable = info.Size()
		}
		return nil
	})
	t.Cleanup(func() { logSyncFaults.Delete(state) })
	moves := 0
	a := application{dir: state, l: l, undo: func(p *placer) error { return p.undo() }}
	err := tr(func(step, p string) error {
		if step != "rename" || !strings.HasPrefix(p, asideDir+"/") {
			return nil
		}
		moves++
		told := false
		for _, r := range protoRecords(t, logAt, durable) {
			if r.Kept != "" && strings.HasPrefix(r.Kept, p) {
				told = true
			}
		}
		if !told {
			t.Errorf("at the move to %s the log on the disk does not tell of the keeping", p)
		}
		return nil
	}).takeUp(a)
	if err != nil {
		t.Fatal(err)
	}
	if moves == 0 {
		t.Fatal("nothing was kept: the test does not run what it names")
	}
}

// TestAPathThatWaitsSaysSoOnTheDiskBeforeAnythingElse: W4's record. Once
// the log tells that a path waits for its way, that record is on the
// disk at every boundary after it: before the mark is made in the record
// of the scope, and before anything else is moved.
func TestAPathThatWaitsSaysSoOnTheDiskBeforeAnythingElse(t *testing.T) {
	t.Parallel()
	c := newWayCell(t, wayOps[0])
	change := wayChanges[0]
	logAt := filepath.Join(c.state, logFile)
	var durable int64
	logSyncFaults.Store(c.state, func() error {
		if info, err := os.Stat(logAt); err == nil {
			durable = info.Size()
		}
		return nil
	})
	t.Cleanup(func() { logSyncFaults.Delete(c.state) })
	waits := func(n int64) bool {
		last := false
		for _, r := range protoRecords(t, logAt, n) {
			if r.Path == wayPath && r.Step != nil {
				last = r.Step.Unproven
			}
		}
		return last
	}
	done, after := false, []string{}
	_ = c.apply(func(step, p string) error {
		if waits(-1) {
			after = append(after, strings.TrimSpace(step+" "+p))
			if !waits(durable) {
				t.Errorf("at %s %s the log tells that the path waits, and that is not on the disk", step, p)
			}
		}
		if step != "record" || done {
			return nil
		}
		done = true
		if err := change.do(c.dir); err != nil {
			t.Fatal(err)
		}
		return errors.New("the record could not be written")
	})
	if !done || len(after) == 0 {
		t.Fatalf("no boundary came after the record that the path waits (the record's boundary reached: %v): the test does not run what it names", done)
	}
	t.Logf("boundaries after the record that the path waits: %q", after)
}

// The same where no boundary follows the record (Codex R9-M5). The Worker
// stopped after its move; a directory on the way was replaced while it
// was down; the recovery finds the way not proven, records that the path
// waits and marks the path in the record of the scope. Nothing it does
// after that record would flush the log for it: the record is flushed
// for its own sake. Once the record of the scope holds the mark, the log
// as a stop of the machine would leave it tells that the path waits.
func TestAPathThatWaitsAfterAStopSaysSoOnTheDiskBeforeItsMark(t *testing.T) {
	t.Parallel()
	for _, change := range wayChanges {
		t.Run(change.name, func(t *testing.T) {
			t.Parallel()
			c := newWayCell(t, wayOps[0])
			logAt := filepath.Join(c.state, logFile)
			var durable int64
			logSyncFaults.Store(c.state, func() error {
				if info, err := os.Stat(logAt); err == nil {
					durable = info.Size()
				}
				return nil
			})
			t.Cleanup(func() { logSyncFaults.Delete(c.state) })
			waits := func(n int64) bool {
				last := false
				for _, r := range protoRecords(t, logAt, n) {
					if r.Path == wayPath && r.Step != nil {
						last = r.Step.Unproven
					}
				}
				return last
			}
			_ = c.apply(func(step, p string) error {
				if step == "after" && p == wayPath {
					panic(crash{})
				}
				return nil
			})
			if got := fileHoldsOrNone(c.dir, wayPath); got != wayOps[0].after {
				t.Fatalf("the Worker did not stop after its move (the path holds %q): the test does not run what it names", got)
			}
			if err := change.do(c.dir); err != nil {
				t.Fatal(err)
			}
			if _, err := c.restart(nil); err == nil {
				t.Fatal("the recovery ended though a directory on the way was replaced")
			}
			if _, marked := c.record().Uncertain[wayPath]; !marked {
				t.Fatal("the path is not marked in the record of the scope: the test does not run what it names")
			}
			if !waits(-1) {
				t.Fatal("the log does not tell that the path waits")
			}
			if !waits(durable) {
				info, _ := os.Stat(logAt)
				t.Fatalf("the record of the scope holds the mark, and the log on the disk (%d of %d bytes) does not tell that the path waits", durable, info.Size())
			}
		})
	}
}
