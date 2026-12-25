package configsync

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/heracles-jo/ai-engineering-os/internal/configspec/spectest"
)

// The fifth review of P1-003J (of a47726a) on the records of the scopes:
// a record that is not valid is not "no record" (Codex R5-H7A), and a
// Worker of before does not read a record this one wrote (Codex R5-H9).
// These tests read and write state.json as the file it is, so that they
// say the same of any reader.

// recordFile is the path of the record of sc.
func (e *env) recordFile(sc *Scope) string {
	return filepath.Join(e.stateDir, ledgerDir, sc.ID, ledgerFile)
}

// rawRecord returns the record of sc as it is on the disk.
func (e *env) rawRecord(sc *Scope) []byte {
	e.t.Helper()
	raw, err := os.ReadFile(e.recordFile(sc))
	if err != nil {
		e.t.Fatal(err)
	}
	return raw
}

// editRecord rewrites the record of sc after edit changed its entries, and
// returns what it wrote.
func (e *env) editRecord(sc *Scope, edit func(entries map[string]any)) []byte {
	e.t.Helper()
	var entries map[string]any
	if err := json.Unmarshal(e.rawRecord(sc), &entries); err != nil {
		e.t.Fatal(err)
	}
	edit(entries)
	raw, err := json.MarshalIndent(entries, "", "  ")
	if err != nil {
		e.t.Fatal(err)
	}
	if err := os.WriteFile(e.recordFile(sc), raw, 0o600); err != nil {
		e.t.Fatal(err)
	}
	return raw
}

// versionOf is the version the record of sc says on the disk.
func (e *env) versionOf(sc *Scope) int {
	e.t.Helper()
	var head struct {
		Version int `json:"version"`
	}
	if err := json.Unmarshal(e.rawRecord(sc), &head); err != nil {
		e.t.Fatal(err)
	}
	return head.Version
}

// invalidRecords are the three records of the reviewer's reproduction
// (Codex R5-H7A, TestZZScope): each is JSON a Worker could have written,
// and is not the valid record of the scope its directory is of.
var invalidRecords = map[string]func(entries map[string]any){
	"another scope id":    func(m map[string]any) { m["scopeId"] = spectest.ID('s', 9) },
	"a kind that is none": func(m map[string]any) { m["kind"] = "group" },
	"an entry this Worker does not know, under its version": func(m map[string]any) {
		m["waitingPaths"] = map[string]any{"a.md": map[string]any{}}
	},
	"a version not read with no entry known to wait": func(m map[string]any) {
		m["version"] = 9
		m["waitingPaths"] = m["uncertain"]
		delete(m, "uncertain")
	},
}

// Codex R5-H7A: a.md waits in the shared scope, and the personal file of
// the same name holds an edit that conflicts with nothing. The shared
// record is then one that is not valid. A path given without its scope
// must not be taken for one of the personal directory: the command ends
// in an error and changes nothing, in either directory or record. Naming
// the shared scope fails too. (At a47726a the command without a scope
// answered with success and replaced the personal edit.)
func TestR6S2AnInvalidRecordIsNotNoRecord(t *testing.T) {
	t.Parallel()
	for name, edit := range invalidRecords {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			e := r5Both(t)
			e.uncertainAt(e.shared, "a.md", "unknown\n")
			e.write("personal/a.md", "precious\n")
			shared := e.editRecord(e.shared, edit)
			personal := e.rawRecord(e.personal)
			unchanged := func(after string) {
				t.Helper()
				e.holds("personal/a.md", "precious\n")
				e.holds("shared/a.md", "unknown\n")
				if !bytes.Equal(e.rawRecord(e.shared), shared) || !bytes.Equal(e.rawRecord(e.personal), personal) {
					t.Fatalf("%s: a record was rewritten", after)
				}
			}
			for _, mine := range []bool{false, true} {
				if err := Resolve(context.Background(), e.stateDir, "a.md", mine); err == nil {
					t.Fatalf("mine=%v: the command went on though the shared record is not valid", mine)
				}
				unchanged("resolve without a scope")
				if in, err := ResolveIn(context.Background(), e.stateDir, ScopeShared, "a.md", mine); err == nil {
					t.Fatalf("mine=%v: the command resolved in %q with a shared record that is not valid", mine, in)
				}
				unchanged("resolve --shared")
			}
			// The status does not leave the scope out as if nothing waited
			// there.
			if st, err := ReadStatus(e.stateDir); err == nil {
				t.Fatalf("the status was read as whole: %+v", st)
			}
			// And the Worker does nothing in that scope: the look says so,
			// and the personal scope is followed all the same.
			e.restart()
			if err := e.once(); err == nil {
				t.Fatal("the look said nothing of the record that is not valid")
			}
			e.holds("shared/a.md", "unknown\n")
			if !bytes.Equal(e.rawRecord(e.shared), shared) {
				t.Fatal("the Worker rewrote the record that is not valid")
			}
		})
	}
}

// Codex R5-H7A ("first-matching-record behavior"): two records of one
// kind. Which of them the directory follows is not known, so no command
// picks one: not by a path without a scope, and not with the scope named.
func TestR6S2TwoRecordsOfOneKindAreNoRecordToPick(t *testing.T) {
	t.Parallel()
	e := r5Both(t)
	e.write("personal/b.md", "precious\n")
	// A second record of the owner's own scope, valid in itself: as one
	// left by an enrollment before.
	other := spectest.ID('s', 7)
	raw := e.editRecord(e.personal, func(map[string]any) {})
	var entries map[string]any
	if err := json.Unmarshal(raw, &entries); err != nil {
		t.Fatal(err)
	}
	entries["scopeId"] = other
	second, _ := json.Marshal(entries)
	if err := os.MkdirAll(filepath.Join(e.stateDir, ledgerDir, other), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(e.stateDir, ledgerDir, other, ledgerFile), second, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, scope := range []string{"", ScopePersonal} {
		in, err := ResolveIn(context.Background(), e.stateDir, scope, "b.md", false)
		if err == nil {
			t.Fatalf("scope %q: the command picked one of two records and resolved in %q", scope, in)
		}
		if !strings.Contains(err.Error(), "two records") {
			t.Fatalf("scope %q: %v", scope, err)
		}
		e.holds("personal/b.md", "precious\n")
	}
	// The shared scope has one record: named, it is worked on.
	e.uncertainAt(e.shared, "a.md", "unknown\n")
	if _, err := ResolveIn(context.Background(), e.stateDir, ScopeShared, "a.md", true); err != nil {
		t.Fatal(err)
	}
}

// mainReads is the rule by which the Worker of main (b0eca3d) takes a
// record, quoted from its loader (internal/worker/configsync/ledger.go,
// lines 36 and 232 there):
//
//	ledgerVersion = 2
//	if (l.Version != ledgerVersion && l.Version != 1) || l.ScopeID != scopeID || l.Kind != kind {
//		return ledger{}, errors.New("configsync: the record of this scope is of another scope or another version")
//	}
//
// A record it takes, it rewrites with the entries it knows; "uncertain"
// and "unanswered" are not among them.
func mainReads(version int) bool { return version == 2 || version == 1 }

// Codex R5-H9 (TestZZDown, run by the reviewer against b0eca3d): a record
// that holds a path that waits for the user, or a proposal not answered,
// must not be one the Worker of main reads: it would rewrite it without
// them, and publish the path. Every way this Worker comes to write such a
// record is asked here: the mark of a path, the command that leaves one
// marked beside it, and the look that keeps a proposal.
func TestR6S3AWorkerOfBeforeDoesNotReadWhatThisOneWrote(t *testing.T) {
	t.Parallel()
	holds := func(e *env, sc *Scope, entry string) {
		t.Helper()
		var entries map[string]any
		if err := json.Unmarshal(e.rawRecord(sc), &entries); err != nil {
			t.Fatal(err)
		}
		if _, there := entries[entry]; !there {
			t.Fatalf("the %s record holds no %q: the test did not come to what it asks about", sc.Kind, entry)
		}
		if v := e.versionOf(sc); mainReads(v) {
			t.Fatalf("the %s record holds %q under version %d, which the Worker of main reads and rewrites without it", sc.Kind, entry, v)
		}
	}
	e := r5Both(t)
	for _, sc := range []*Scope{e.shared, e.personal} {
		e.uncertainAt(sc, "a.md", "unknown\n")
		holds(e, sc, "uncertain")
	}
	// The command ends one mark and leaves the other: the record it writes
	// still holds one.
	e.uncertainAt(e.personal, "b.md", "also unknown\n")
	if _, err := ResolveIn(context.Background(), e.stateDir, ScopePersonal, "a.md", true); err != nil {
		t.Fatal(err)
	}
	holds(e, e.personal, "uncertain")
	// A look, and a proposal whose answer does not come.
	e.plane.delay = func([]byte) bool { return true }
	e.restart()
	for look := 0; look < 4 && len(e.plane.delayed) == 0; look++ {
		_ = e.once()
	}
	if len(e.plane.delayed) == 0 {
		t.Fatal("nothing was sent")
	}
	holds(e, e.personal, "proposed")
	holds(e, e.personal, "uncertain")
	holds(e, e.shared, "uncertain")
}

// A record of version 1 or 2 is read and written forward at the first look
// of this Worker, before anything else is done in the scope: from then on
// a Worker of before leaves the scope alone (ledgerVersion), whatever this
// one comes to leave in it.
func TestR6S3ARecordOfBeforeIsWrittenForward(t *testing.T) {
	t.Parallel()
	for _, version := range []int{1, 2} {
		e := r5Both(t)
		for _, sc := range []*Scope{e.personal, e.shared} {
			e.editRecord(sc, func(m map[string]any) { m["version"] = version })
		}
		e.restart()
		if err := e.once(); err != nil {
			t.Fatalf("version %d: %v", version, err)
		}
		for _, sc := range []*Scope{e.personal, e.shared} {
			if v := e.versionOf(sc); v != ledgerVersion {
				t.Fatalf("version %d: the %s record is of version %d after a look", version, sc.Kind, v)
			}
		}
	}
}
