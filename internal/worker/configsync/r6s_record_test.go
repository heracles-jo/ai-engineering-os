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
// a record that is not valid is not "no record" (Codex R5-H7A).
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
