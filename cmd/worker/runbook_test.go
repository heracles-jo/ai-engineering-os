package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/heracles-jo/ai-engineering-os/internal/testprogram"
	"github.com/heracles-jo/ai-engineering-os/internal/worker/configsync"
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

// What the runbook has its reader type where many files were removed and each is asked
// about, run as it is written there: the list is of those that are not here, in the
// personal directory, and each of them gets its command, whatever is in its name.
func TestTheRunbooksWayOutOfManyRemovals(t *testing.T) {
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("no sh here")
	}
	raw, err := os.ReadFile("../../docs/runbooks/RECOVERY.md")
	if err != nil {
		t.Fatal(err)
	}
	block := func(name string) string {
		_, after, found := strings.Cut(string(raw), "```sh\n# "+name+"\n")
		code, _, ends := strings.Cut(after, "```")
		if !found || !ends {
			t.Fatalf("the runbook has no %s", name)
		}
		return code
	}
	const sum = "5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a"
	gone := []string{"-n.md", "a b/1 (2).md", `a/$(x) "y" \n '*'.md`, "a/한글.md"}
	personal := configsync.ScopeStatus{Name: configsync.ScopePersonal, Unsynced: map[string]string{"h.md": configsync.Held}}
	for _, p := range append(gone, "here.md", "another.md") {
		c := configsync.Conflict{Path: p, Base: sum, Theirs: sum}
		switch p {
		case "here.md":
			c.Mine = strings.Repeat("b", 64)
		case "another.md": // the configuration has a file there that was never here
			c.Theirs = strings.Repeat("c", 64)
		}
		personal.Conflicts = append(personal.Conflicts, c)
		personal.Uncertain = append(personal.Uncertain, configsync.UncertainPath{Path: p})
	}
	shared := configsync.ScopeStatus{Name: configsync.ScopeShared, Conflicts: []configsync.Conflict{{Path: "s.md", Base: sum, Theirs: sum}}, Uncertain: []configsync.UncertainPath{{Path: "s.md"}}}
	var status bytes.Buffer
	describeChanges(&status, []configsync.ScopeStatus{personal, shared})

	bin, dir := t.TempDir(), t.TempDir()
	worker := "#!" + sh + "\nif [ \"$2\" = status ]; then cat \"$TOLD\"; else printf '%s|' \"$@\" >> \"$GIVEN\"; echo >> \"$GIVEN\"; cat > /dev/null; fi\n"
	testprogram.Write(t, filepath.Join(bin, "aeos-worker"), worker)
	told, given := filepath.Join(bin, "told"), filepath.Join(bin, "given")
	if err := os.WriteFile(told, status.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"aeos-removed-list", "aeos-removed-send"} {
		c := exec.Command(sh, "-c", block(name))
		c.Dir = dir
		c.Env = append(os.Environ(), "PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"), "TOLD="+told, "GIVEN="+given)
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("%s: %v\n%s", name, err, out)
		}
	}
	want := ""
	for _, p := range gone {
		want += "config|resolve|--personal|--mine|--|" + p + "|\n"
	}
	if got, err := os.ReadFile(given); err != nil || string(got) != want {
		t.Errorf("given (%v):\n%s\nwant:\n%s\nthe status:\n%s", err, got, want, status.String())
	}
}

// Owner decision 42, 1: --theirs replaces a file of the user's, so no command that the runbook gives to be run as it
// stands does it. It is named in sentences only, for one path the user has looked at.
func TestNoCommandOfTheRunbookRunsTheirs(t *testing.T) {
	raw, err := os.ReadFile("../../docs/runbooks/RECOVERY.md")
	if err != nil {
		t.Fatal(err)
	}
	blocks := strings.Split(string(raw), "```")
	if len(blocks) < 5 || len(blocks)%2 == 0 {
		t.Fatalf("%d parts between the marks of a block", len(blocks))
	}
	for i := 1; i < len(blocks); i += 2 {
		if strings.Contains(blocks[i], "--theirs") {
			t.Errorf("a block of commands runs --theirs:\n%s", blocks[i])
		}
	}
}
