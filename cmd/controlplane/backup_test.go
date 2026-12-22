package main

import (
	"crypto/rand"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/heracles-jo/ai-engineering-os/internal/backup"
)

// isolate takes the libpq variables of whoever runs the tests (a PGSERVICE
// of their own) out of the environment of the test, and gives them back
// when it ends. Each test then sets the ones it means.
func isolate(t *testing.T) {
	t.Helper()
	for _, entry := range os.Environ() {
		if name, value, _ := strings.Cut(entry, "="); strings.HasPrefix(name, "PG") {
			t.Setenv(name, value)
			os.Unsetenv(name)
		}
	}
}

// What the commands refuse before they reach a database. The whole path,
// with PostgreSQL, is the drill: mise exec -- make restore-test.
func TestBackupArguments(t *testing.T) {
	isolate(t)
	dir := t.TempDir()
	set := filepath.Join(dir, "set")
	for want, args := range map[string][]string{
		"--key-ref is required":                    {"backup", "create", set, dir, "--role", "r"},
		"--role is required":                       {"backup", "create", set, dir, "--key-ref", "the safe"},
		"accepts 2 arg(s), received 4":             {"backup", "create", set, "db.dump", dir, "inventory.json"},
		"the trusted digest is not 64 hexadecimal": {"backup", "verify", set, "0"},
		"is not a directory":                       {"backup", "verify", set, strings.Repeat("0", 64)},
		// An empty variable in a script: not "the files alone, verified".
		"--role is empty":    {"backup", "verify", set, strings.Repeat("0", 64), "--role", ""},
		"not 64 hexadecimal": {"backup", "roles", set, "0"},
	} {
		out, err := run(t, args...)
		if err == nil || !strings.Contains(out, want) {
			t.Fatalf("%v: want %q, got %v:\n%s", args, want, err, out)
		}
	}
}

// One server, named in one way. A service wins over PGHOST and the like,
// and with a list of hosts nobody knows which one answered: neither is
// asked. A failed create says whether it left anything.
func TestBackupRefusesAnAmbiguousTarget(t *testing.T) {
	isolate(t)
	dir := t.TempDir()
	set, zeros := filepath.Join(dir, "set"), strings.Repeat("0", 64)
	service := filepath.Join(dir, "pg_service.conf")
	if err := os.WriteFile(service, []byte("[retained]\nhost="+dir+"\nport=5432\ndbname=source\nuser=operator\n"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"PGHOST", "PGPORT", "PGDATABASE", "PGUSER", "PGSERVICE"} {
		t.Setenv(name, "")
	}
	t.Setenv("PGSSLMODE", "disable")
	t.Setenv("PGSERVICEFILE", service)
	check := func(want string, args ...string) {
		t.Helper()
		out, err := run(t, args...)
		if err == nil || !strings.Contains(out, want) {
			t.Fatalf("%v: want %q, got %v:\n%s", args, want, err, out)
		}
	}
	verify := []string{"backup", "verify", set, zeros, "--role", "r"}
	create := []string{"backup", "create", set, dir, "--role", "r", "--key-ref", "the safe"}
	// The service alone is one way to name a server: it is asked (none listens).
	t.Setenv("PGSERVICE", "retained")
	check("connect to the database of the libpq environment: no server answers", verify...)
	for name, value := range map[string]string{"PGHOST": "127.0.0.1", "PGPORT": "1", "PGDATABASE": "restored", "PGUSER": "operator"} {
		t.Setenv(name, value)
		check("PGSERVICE is set together with "+name, verify...)
		check("PGSERVICE is set together with "+name, create...)
		t.Setenv(name, "")
	}
	t.Setenv("PGSERVICE", "")
	t.Setenv("PGHOST", dir+","+filepath.Join(dir, "other"))
	check("names more than one server", verify...)
	check("names more than one server", create...)
	// Nothing was made: the operator is not told to remove anything.
	check("nothing was written: this command made no directory and changed none", create...)
	if _, err := os.Stat(set); !os.IsNotExist(err) {
		t.Fatalf("a create that was refused left %s", set)
	}
}

// What the environment holds is not repeated in what the command reports:
// not by the error of the connection (pgx names the user and the database
// it was given), and not by a message that happens to hold the password.
func TestBackupDoesNotPrintTheEnvironment(t *testing.T) {
	isolate(t)
	dir := t.TempDir()
	password, inURI, user := rand.Text(), rand.Text(), "login"+strings.ToLower(rand.Text())
	// No server listens in dir. A connection URI where a database name
	// belongs is an operator's mistake that pgx repeats whole.
	t.Setenv("PGHOST", dir)
	t.Setenv("PGPORT", "5432")
	t.Setenv("PGUSER", user)
	t.Setenv("PGPASSWORD", password)
	t.Setenv("PGDATABASE", "postgres://"+user+":"+inURI+"@127.0.0.1:1/db")
	t.Setenv("PGSSLMODE", "disable")
	out, err := run(t, "backup", "verify", filepath.Join(dir, "set"), strings.Repeat("0", 64), "--role", "r")
	// Before anything of it is shown: a failure that prints the report
	// to say that it holds a password has printed the password.
	for name, value := range map[string]string{"PGPASSWORD": password, "the password in PGDATABASE": inURI, "PGUSER": user, "the form of PGDATABASE": "postgres://"} {
		if strings.Contains(out, value) || err != nil && strings.Contains(err.Error(), value) {
			t.Fatalf("the report of a failed connection repeats %s (%d bytes, not shown)", name, len(out))
		}
	}
	if err == nil || !strings.Contains(out, "connect to the database of the libpq environment: no server answers at PGHOST and PGPORT") {
		t.Fatalf("want the reason of the failed connection, got %v (%d bytes)", err, len(out))
	}
	// A path that holds the password, in a message that repeats the path.
	out, err = run(t, "backup", "verify", filepath.Join(dir, password), strings.Repeat("0", 64))
	if strings.Contains(out, password) || err != nil && strings.Contains(err.Error(), password) {
		t.Fatalf("a refusal that names a path repeats the password in it (%d bytes, not shown)", len(out))
	}
	if err == nil || !strings.Contains(out, "[redacted] is not a directory") {
		t.Fatalf("want the refusal without the password, got %v (%d bytes)", err, len(out))
	}
}

// The last line of a failed create says what to remove, and the three
// cases are told apart: nothing made, a directory without a manifest, and
// a directory whose manifest could not be removed (no digest was printed,
// so it is no set). Reaching the last needs a disk that fails twice; the
// unit test of internal/backup makes it, this one the words.
func TestBackupSaysWhatAFailedCreateLeft(t *testing.T) {
	reason := errors.New("backup: the disk is gone")
	for want, err := range map[string]error{
		"nothing was written: this command made no directory and changed none":                                                                                                      reason,
		"an incomplete set without a manifest is left in /sets/new: this command made that directory, remove it":                                                                    &backup.Incomplete{Dir: "/sets/new", Err: reason},
		"an incomplete set is left in /sets/new: its manifest could not be removed, and no digest was printed for it, so it is no set: this command made that directory, remove it": &backup.Incomplete{Dir: "/sets/new", Manifest: true, Err: reason},
	} {
		said := createFailed(err).Error()
		if lines := strings.Split(said, "\n"); len(lines) != 2 || lines[0] != reason.Error() || lines[1] != want {
			t.Fatalf("want the reason and then %q, got %q", want, said)
		}
	}
}
