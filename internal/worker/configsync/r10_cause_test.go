//go:build darwin || linux

package configsync

import (
	"log/slog"
	"os"
	"path"
	"strings"
	"testing"
)

// Codex round 10, R10-M2: what the status and the log tell of a scope
// that is not followed.

// said returns, of the lines the Worker logged with the message msg, the
// value of the attribute key of each.
func (s *logSink) said(msg, key string) []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []string
	for _, r := range s.recs {
		if r.Message != msg {
			continue
		}
		value := "(none)"
		r.Attrs(func(a slog.Attr) bool {
			if a.Key == key {
				value = a.Value.String()
			}
			return true
		})
		out = append(out, value)
	}
	return out
}

// The first case: the sync directory may not be passed. The status could
// not look at the directories of the scopes, and says that it did not ask
// (before, it took them for directories that are not there, and said
// nothing: a scope in which the Worker does nothing looked followed).
func TestR10TheStatusSaysItDidNotAskWhereItCannotLook(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("as root every directory can be passed")
	}
	e := newEnv(t)
	e.plane.publish(e.personal, map[string]string{"a.md": "A\n"})
	e.plane.publish(e.shared, map[string]string{"s.md": "S\n"})
	e.looks(3)
	if err := os.Chmod(e.syncDir, 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(e.syncDir, 0o755) })
	for _, sc := range []*Scope{e.personal, e.shared} {
		if st := e.asked(sc); !st.Unasked || st.Unsupported != nil {
			t.Errorf("the status of the %s scope, whose directory cannot be looked at: unasked %v, refused %v; want not asked", sc.Kind, st.Unasked, st.Unsupported != nil)
		}
	}
	// A directory that is not there is still not asked and not refused.
	if err := os.Chmod(e.syncDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(e.path("shared"), e.path("shared-away")); err != nil {
		t.Fatal(err)
	}
	if st := e.asked(e.shared); st.Unasked || st.Unsupported != nil {
		t.Errorf("the status of a scope whose directory is not there: unasked %v, refused %v", st.Unasked, st.Unsupported != nil)
	}
}

// The third case: a recovery that waits because the file system gives no
// birth time. The status says that it waits and that the log says why;
// the log's line named only the class "internal". It now names the cause
// by a fixed word: of the scope's directory itself, or of a directory
// above a path.
func TestR10TheLogNamesWhyARecoveryWaits(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ kind, level, want string }{
		// The shared directory has no mark: a journal left there is not
		// acted on at all, whatever the level of its paths.
		{"shared", "", CauseRootUndated},
		{"shared", "d", CauseRootUndated},
		{"personal", "d", CausePathUndated},
	} {
		t.Run(c.kind+", level "+c.level, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			sc := e.shared
			if c.kind == "personal" {
				sc = e.personal
			}
			e.plane.scopes = []*Scope{sc}
			e.without(c.kind)
			at := path.Join(c.level, "a.md")
			e.plane.publish(sc, map[string]string{at: "A\n"})
			e.looks(2)
			e.plane.publish(sc, map[string]string{at: "B\n"})
			if !e.crashAt("record", "") || !e.journalLeft(sc) {
				t.Fatal("the Worker did not stop with a journal: the test does not run what it names")
			}
			e.restart()
			sink := &logSink{}
			e.syncer.log = slog.New(sink)
			e.someLooks(3)
			if !e.journalLeft(sc) {
				t.Fatal("the journal was taken up: the test does not run what it names")
			}
			got := sink.said("a scope was not followed this time", "cause")
			if len(got) == 0 {
				t.Fatal("no line says that the scope was not followed")
			}
			for _, cause := range got {
				if cause != c.want {
					t.Errorf("the log names the cause %q; want %q (all: %q)", cause, c.want, got)
					break
				}
			}
			// The log and the status point to the same way out, and the
			// status names the path where one waits.
			for _, see := range sink.said("a scope was not followed this time", "see") {
				if !strings.Contains(see, wayOut) {
					t.Errorf("the log does not say where the way out is: %q", see)
				}
			}
			if st := e.asked(sc); !strings.Contains(st.Waiting, wayOut) || (c.kind == "personal" && !strings.Contains(st.Waiting, at)) {
				t.Errorf("the status does not name the path and the way out: %q", st.Waiting)
			}
		})
	}
}

// Every cause the log names is in the runbook, with what a person does.
func TestR10EveryCauseOfTheLogIsInTheRunbook(t *testing.T) {
	t.Parallel()
	text, err := os.ReadFile("../../../docs/runbooks/RECOVERY.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, cause := range []string{CauseUnasked, CauseOlderBuild, CauseOtherDirectory, CauseRootMadeAnew, CauseRootUndated, CausePathMadeAnew, CausePathUndated, CausePathUnproven, CauseUnfinished, CauseOther} {
		if !strings.Contains(string(text), "`"+cause+"`") {
			t.Errorf("docs/runbooks/RECOVERY.md does not name the cause %s", cause)
		}
	}
}
