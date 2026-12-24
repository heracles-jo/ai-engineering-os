package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// The seventh review's A-L1: docs/runbooks/RECOVERY.md tells the operator
// whose worker.json holds an id that is not one to enroll again with
// --replace. The command it gives is one this binary takes: it gets past
// its arguments and past the record it cannot load, and fails only where
// nothing listens. Without --replace the same record stops it first.
// (That Enroll with Replace then replaces such a record is
// internal/worker's TestReplacingAnEnrollmentThatCannotBeLoaded.)
func TestTheRunbooksReenrollmentIsACommandThatRuns(t *testing.T) {
	raw, err := os.ReadFile("../../docs/runbooks/RECOVERY.md")
	if err != nil {
		t.Fatal(err)
	}
	var line string
	for _, l := range strings.Split(string(raw), "\n") {
		if strings.Contains(l, "holds a tenant or a worker id that is not an id") {
			line = l
		}
	}
	command := regexp.MustCompile("`aeos-worker (enroll --replace [^`]*)`").FindStringSubmatch(line)
	if command == nil {
		t.Fatalf("the runbook gives no command for a worker.json it cannot load:\n%s", line)
	}
	base := t.TempDir()
	t.Setenv(envStateDir, filepath.Join(base, "unused default"))
	t.Setenv(envSyncDir, "")
	dir := filepath.Join(base, "worker state")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	record := `{"version":1,"server":"127.0.0.1:1","tenantId":"/srv/private-fixture","workerId":"/srv/private-fixture","name":"x","keyStorage":"file","keyId":"` + strings.Repeat("ab", 16) + `"}`
	if err := os.WriteFile(filepath.Join(dir, "worker.json"), []byte(record), 0o600); err != nil {
		t.Fatal(err)
	}
	args := strings.Fields(command[1])
	replace := strings.NewReplacer(
		"<host:port>", "127.0.0.1:1",
		"<fingerprint>", "sha256:"+strings.Repeat("ab", 32),
		"<dir>", dir,
	)
	for i, arg := range args {
		args[i] = replace.Replace(arg)
	}
	t.Setenv(envEnrollmentCode, testCode)
	out, err := run(t, "", args...)
	if err == nil || !strings.Contains(out, "could not be reached") {
		t.Errorf("%v: %v, want it to fail only on the server\n%s", args, err, out)
	}
	without := make([]string, 0, len(args))
	for _, a := range args {
		if a != "--replace" {
			without = append(without, a)
		}
	}
	if out, err := run(t, "", without...); err == nil || strings.Contains(out, "could not be reached") || !strings.Contains(out, "not an id") {
		t.Errorf("%v: %v, want the record to stop it\n%s", without, err, out)
	}
	if got, err := os.ReadFile(filepath.Join(dir, "worker.json")); err != nil || string(got) != record {
		t.Errorf("worker.json after both: %q, %v", got, err)
	}
}
