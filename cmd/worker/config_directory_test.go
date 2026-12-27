package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Where a link or a file stands in the place of a scope's directory,
// 'config status' says so after the scope's own line, as it says of any other
// scope the Worker does nothing in. 'status' prints the same (describeConfig
// of askFileSystems).
func TestTheStatusSaysThatNoDirectoryStandsThere(t *testing.T) {
	state, sync := t.TempDir(), t.TempDir()
	if err := os.Mkdir(filepath.Join(state, "config"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(state, "config", "where.json"), fmt.Appendf(nil, "{\"syncDir\": %q}", sync), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(t.TempDir(), filepath.Join(sync, "personal")); err != nil {
		t.Skip("no links here:", err)
	}
	if err := os.WriteFile(filepath.Join(sync, "shared"), []byte("a file\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	root := newRootCmd()
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetArgs([]string{"config", "status", "--state-dir", state})
	if err := root.Execute(); err != nil {
		t.Fatalf("%v\n%s", err, out.String())
	}
	for _, want := range []string{
		"Configuration, personal scope: NOT SYNCED. " + filepath.Join(sync, "personal") + " is not synced: a link stands there",
		"Configuration, shared scope: NOT SYNCED. " + filepath.Join(sync, "shared") + " is not synced: a file stands there",
	} {
		if strings.Count(out.String(), want) != 1 {
			t.Errorf("the status says:\n%s\nwithout %q or not once", out.String(), want)
		}
	}
}
