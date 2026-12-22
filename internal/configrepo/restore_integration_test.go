//go:build integration

package configrepo

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/heracles-jo/ai-engineering-os/internal/audit"
	"github.com/heracles-jo/ai-engineering-os/internal/backup"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
	"github.com/heracles-jo/ai-engineering-os/internal/version"
)

// The roles of the drill, the same in both clusters. The backup role
// cannot log in and reads every row; the operator is the audited login
// that may take that role. idle is a login that holds nothing in the
// database but its membership in aeos_app: what it may do is part of the
// set all the same. settingOnly has nothing but a setting made for it in
// the database, which the dump carries. None exists outside these
// containers.
const (
	backupRole  = "drill_backup"
	operator    = "drill_operator"
	idle        = "drill_idle"
	settingOnly = "drill_setting"
)

// What RECOVERY.md, "P1-004C", gives to run, as it is written there (<login>
// is the operator, NEW_DIR the set, WORK the directory of step 5): the drill
// runs these, and fails when the runbook no longer gives one of them, gives
// it in another order, or adds to it (see runbookGives).
const (
	// Step 3, and step 6 in the new cluster: what the administrator of the
	// cluster runs when the operator is done, however it ended. NOLOGIN
	// stops new sessions; one that is open goes on reading.
	endSessions = `ALTER ROLE <login> NOLOGIN;
SELECT pid, pg_terminate_backend(pid, 5000) AS ended FROM pg_stat_activity WHERE usename = '<login>';
SELECT count(*) FROM pg_stat_activity WHERE usename = '<login>';`
	// Step 5, once, in the shell of the administrator: every command of the
	// step runs after it. It decides at once every place a secret of this
	// step may pass (5th review M21, B-M3, B-M4): no service of the backup
	// is followed; what the step writes is 0600; no session of this shell
	// writes to the log of the server below PANIC: no error, no statement
	// that failed, and no statement logged at LOG (log_statement, which the
	// new cluster of the drill sets to all).
	session = `unset PGSERVICE PGSERVICEFILE PGHOSTADDR; umask 077; export PGOPTIONS='-c log_min_messages=panic'`
	// Step 5, before anything is written: which server and database answer.
	// PGDATABASE may still name the database of the backup, which the new
	// cluster has not got before pg_restore --create makes it.
	whereAmI = `psql -X -d postgres -Atc "SELECT current_database(), inet_server_addr(), inet_server_port(), (SELECT system_identifier FROM pg_control_system())"`
	// Step 5: a directory of its own, new: mkdir fails where anything is.
	makeWork = `mkdir -m 700 WORK && cd WORK`
	// Step 5: the roles, written to roles.sql in WORK and made in one
	// transaction, by a psql that reads a file and keeps no history. What it
	// reports goes to a file; what may be shown are its lines of psql.
	provision     = `psql -X -n -1 -v ON_ERROR_STOP=1 -d postgres -f roles.sql 2> roles-errors.txt`
	provisionSaid = `grep '^psql:' roles-errors.txt`
	// Step 5: what pg_restore reports goes to a file of its own (a statement
	// that failed holds the values of the settings of the database). What
	// may be shown of the file are the lines pg_restore begins with its name.
	restoreDump  = `pg_restore --exit-on-error --create -d postgres NEW_DIR/database.dump 2> restore-errors.txt`
	restoreSaid  = `grep '^pg_restore: ' restore-errors.txt`
	dropDatabase = `psql -X -d postgres -c 'DROP DATABASE <이름>'`
	// Step 6: the operator of the new cluster is made NOLOGIN in step 5 and
	// may log in from here on, until endSessions.
	enableLogin = `ALTER ROLE <login> LOGIN;`
	// Step 6, in the shell of step 5: the PGOPTIONS of step 5 sets what only
	// a superuser may set, and the server refuses a login that is not one
	// (6th review R1, M22, B-M3). The drill runs the verification of step 6
	// in the environment of step 5 and this line.
	leaveSession = `unset PGOPTIONS`
	// Step 5: what the drill follows when it writes roles.sql from the lines
	// of backup roles.
	madeNologin   = "**운영자 login은 `NOLOGIN`으로 만든다**"
	givenPassword = `ALTER ROLE <login> PASSWORD '<비밀번호>';`
	asGrantor     = `SET ROLE <준 role>; GRANT … ; RESET ROLE;`
	// Step 5: how a value or a password with a ' is written, as the drill
	// writes the value of the custom setting (7th review, a recommendation).
	doubledQuote = "**값과 비밀번호 안의 `'`는 `''`로 적는다**"
)

// runbookGives fails unless the section "P1-004C" of the runbook gives
// each of these, in this order: a statement of a block as a line of its
// own, a command as a code span of its own (so nothing is added to it, as
// a 2>&1 that undoes 2> would be), a rule as it is written.
func runbookGives(t *testing.T, runbook string) {
	t.Helper()
	at := strings.Index(runbook, "## P1-004C")
	if at < 0 {
		t.Fatal("RECOVERY.md has no section P1-004C")
	}
	type given struct{ text, as string }
	var steps []given
	for _, line := range strings.Split(endSessions, "\n") {
		steps = append(steps, given{line, "line"})
	}
	for _, code := range []string{session, whereAmI, makeWork} {
		steps = append(steps, given{code, "code"})
	}
	steps = append(steps, given{madeNologin, "rule"}, given{doubledQuote, "rule"})
	for _, code := range []string{givenPassword, asGrantor, provision, provisionSaid, restoreDump, restoreSaid, dropDatabase, enableLogin, leaveSession} {
		steps = append(steps, given{code, "code"})
	}
	for _, step := range steps {
		found := -1
		switch step.as {
		case "line":
			for i := at; i < len(runbook); {
				end := strings.IndexByte(runbook[i:], '\n')
				if end < 0 {
					end = len(runbook) - i
				}
				if strings.TrimSpace(runbook[i:i+end]) == step.text {
					found = i + end
					break
				}
				i += end + 1
			}
		case "code":
			if i := strings.Index(runbook[at:], "`"+step.text+"`"); i >= 0 {
				found = at + i + len(step.text) + 2
			}
		default:
			if i := strings.Index(runbook[at:], step.text); i >= 0 {
				found = at + i + len(step.text)
			}
		}
		if found < 0 {
			t.Fatalf("RECOVERY.md does not give %q where the drill runs it (after what comes before it): the drill runs what the runbook gives", step.text)
		}
		at = found
	}
}

// login puts the operator of the drill where the runbook says <login>.
func login(statements string) string { return strings.ReplaceAll(statements, "<login>", operator) }

// cluster is a PostgreSQL of the pinned image in a container of its own.
type cluster struct {
	t        *testing.T
	id       string
	port     uint16
	password string // of the operator
	super    string // password of the superuser
	admin    string // connection URL of the superuser, for the fixture
}

// A drill takes a whole installation back: its own source cluster, so
// that the roles are those of one installation, and a second, empty one
// to restore into. No HTTP or Worker listener is open.
func TestBackupRestore(t *testing.T) {
	image := os.Getenv("AEOS_TEST_POSTGRES_IMAGE")
	if image == "" {
		t.Skip("needs Docker and the pinned PostgreSQL image: mise exec -- make restore-test")
	}
	if !regexp.MustCompile(`^postgres:18[.]7@sha256:[a-f0-9]{64}$`).MatchString(image) {
		t.Fatal("no pinned database")
	}
	// The libpq variables of whoever runs this (a PGSERVICE of a database
	// of their own) reach neither the sessions of the drill nor the
	// commands it runs.
	for _, entry := range os.Environ() {
		if name, value, _ := strings.Cut(entry, "="); strings.HasPrefix(name, "PG") {
			t.Setenv(name, value)
			os.Unsetenv(name)
		}
	}
	runbook, err := os.ReadFile(filepath.Join("..", "..", "docs", "runbooks", "RECOVERY.md"))
	if err != nil {
		t.Fatal(err)
	}
	runbookGives(t, string(runbook))
	dir := t.TempDir()
	bin := filepath.Join(dir, "controlplane")
	// Built as the Makefile builds it: the manifest names the binary and
	// the revision of its source. The sets this process seals say the same.
	const module = "github.com/heracles-jo/ai-engineering-os"
	rev, revErr := exec.CommandContext(ctx, "git", "rev-parse", "--short", "HEAD").Output()
	commit := strings.TrimSpace(string(rev))
	if revErr != nil || commit == "" {
		t.Fatalf("the drill runs in a checkout, which says the revision that is built: %v", revErr)
	}
	t.Cleanup(func(was string) func() { return func() { version.Commit = was } }(version.Commit))
	version.Commit = commit
	flags := "-X " + module + "/internal/version.Version=0.0.0-dev -X " + module + "/internal/version.Commit=" + commit
	if out, err := exec.CommandContext(ctx, "go", "build", "-ldflags", flags, "-o", bin, module+"/cmd/controlplane").CombinedOutput(); err != nil {
		t.Fatalf("build the CLI: %v\n%s", err, out)
	}
	// The host has no PostgreSQL client: the CLI finds these in PATH, and
	// they run the tools of the pinned image. The login comes from the
	// environment, as it does for an operator.
	shims := filepath.Join(dir, "bin")
	if err := os.Mkdir(shims, 0700); err != nil {
		t.Fatal(err)
	}
	// leaky is a PATH whose pg_dump fails and repeats the password in what
	// it reports (from the environment or from the password file), as no
	// real one does.
	leaky := filepath.Join(dir, "leaky")
	if err := os.Mkdir(leaky, 0700); err != nil {
		t.Fatal(err)
	}
	for name, env := range map[string]string{"pg_dump": "-e PGHOST=127.0.0.1 -e PGUSER -e PGPASSWORD -e PGDATABASE", "pg_restore": ""} {
		script := "#!/bin/sh\nexec docker exec -i " + env + " \"$AEOS_DRILL_CONTAINER\" " + name + " \"$@\"\n"
		if err := os.WriteFile(filepath.Join(shims, name), []byte(script), 0700); err != nil {
			t.Fatal(err)
		}
		if name == "pg_dump" {
			script = "#!/bin/sh\nif [ \"$1\" = --version ]; then exec " + filepath.Join(shims, name) + " \"$@\"; fi\necho \"pg_dump: the fixture repeats the password: $PGPASSWORD$(cut -d: -f5 \"$PGPASSFILE\" 2>/dev/null)\" >&2\nexit 1\n"
		}
		if err := os.WriteFile(filepath.Join(leaky, name), []byte(script), 0700); err != nil {
			t.Fatal(err)
		}
	}

	source := startCluster(t, image, "")
	source.provision()
	t.Setenv("AEOS_TEST_DATABASE_URL", source.admin)
	f := setup(t)
	alice, bob := f.user("alice"), f.user("bob")
	a, _ := f.scopes(alice)
	b, _ := f.scopes(bob)
	c := newClient(t)
	c.revision(basic)
	first := f.publish(alice, a.ID, c, nil)
	c.revision(map[string]string{"shared/notes.md": "# Notes\n"})
	last := f.publish(alice, a.ID, c, &first)
	other := newClient(t)
	other.revision(basic)
	third := f.publish(bob, b.ID, other, nil)
	appCfg, ownerCfg := f.db.App.Config().ConnConfig, f.db.Owner.Config().ConnConfig
	original := appCfg.Database
	// marker is a value an operator keeps in a custom setting of a role,
	// inDump one in a setting of the database (the dump carries that one),
	// changed is what either becomes in a database that was tampered with,
	// inURI is a password written where a database name belongs. None of
	// them, and no password, may be in a manifest or in what a command
	// reports.
	marker, inDump, changed, inURI := rand.Text(), rand.Text(), rand.Text(), rand.Text()
	hide := []string{source.password, source.super, ownerCfg.Password, appCfg.Password, marker, inDump, changed, inURI}
	clean := func(text string) bool {
		return !slices.ContainsFunc(hide, func(secret string) bool { return strings.Contains(text, secret) })
	}
	// shown is an error as a failure of this test may print it.
	shown := func(err error) string {
		if err != nil && !clean(err.Error()) {
			return fmt.Sprintf("(%d bytes that repeat a password or a marker, not shown)", len(err.Error()))
		}
		return fmt.Sprint(err)
	}
	// RECOVERY.md: only the logins that need it may connect to the database
	// (LISTEN tells of every tenant). The operator of the backup is one.
	// What a restore has to bring back besides: settings made for the
	// database and for a role in it (the dump has them, and the role must
	// be there first), and grants on server parameters (no dump has them):
	// one of the bootstrap superuser, and one a role made with the grant
	// option it was given, which PostgreSQL records as that role's.
	source.sql(original, fmt.Sprintf(`GRANT SELECT ON ALL TABLES IN SCHEMA public TO %[1]s; GRANT SELECT ON ALL SEQUENCES IN SCHEMA public TO %[1]s;
		REVOKE CONNECT ON DATABASE %[2]s FROM PUBLIC; GRANT CONNECT ON DATABASE %[2]s TO %[3]s, %[4]s, %[5]s;
		ALTER ROLE aeos_app SET app.drill_marker = '%[6]s'; CREATE ROLE %[7]s LOGIN IN ROLE aeos_app;
		CREATE ROLE %[8]s NOLOGIN; ALTER ROLE %[8]s IN DATABASE %[2]s SET statement_timeout = '30s';
		ALTER DATABASE %[2]s SET app.drill_sealed = '%[9]s'; GRANT SET ON PARAMETER log_min_duration_statement TO %[5]s;
		GRANT SET ON PARAMETER log_lock_waits TO %[5]s WITH GRANT OPTION; SET ROLE %[5]s; GRANT SET ON PARAMETER log_lock_waits TO %[7]s; RESET ROLE;`,
		backupRole, original, ownerCfg.User, appCfg.User, operator, marker, idle, settingOnly, inDump))
	count := func(cl *cluster, database, table string) int {
		t.Helper()
		n, err := strconv.Atoi(cl.sql(database, "SELECT count(*) FROM "+table))
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	// cliIn runs the built binary as an operator does: the login in the
	// environment, the tools in PATH. env changes that environment; a shell
	// script, if one is given, runs before the binary in the same shell.
	cliIn := func(cl *cluster, database string, env []string, shell string, args ...string) (string, error) {
		t.Helper()
		cmd := exec.CommandContext(ctx, bin, append([]string{"backup"}, args...)...)
		if shell != "" {
			cmd = exec.CommandContext(ctx, "sh", append([]string{"-c", shell + "\nexec \"$@\"", "sh", bin, "backup"}, args...)...)
		}
		// os.Environ holds no libpq variable: see the top of the test.
		cmd.Env = append(append(os.Environ(), "PATH="+shims+string(os.PathListSeparator)+os.Getenv("PATH"), "AEOS_DRILL_CONTAINER="+cl.id,
			"PGHOST=127.0.0.1", "PGPORT="+strconv.Itoa(int(cl.port)), "PGDATABASE="+database, "PGUSER="+operator, "PGPASSWORD="+cl.password, "PGSSLMODE=disable"), env...)
		var stdout, stderr bytes.Buffer
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		err := cmd.Run()
		// Before anything is logged: a log that shows the secret to say
		// that it was printed has printed it again.
		if !clean(stdout.String() + stderr.String()) {
			t.Fatalf("controlplane backup %s printed a password or a marker (%d bytes, not shown)", args[0], stdout.Len()+stderr.Len())
		}
		shown := "PGDATABASE=" + database
		if !clean(database) {
			shown = "PGDATABASE=(a connection URI that holds a password)"
		}
		for _, e := range env {
			shown += " " + strings.SplitN(e, "=", 2)[0] + "=(changed)"
		}
		t.Logf("$ %s controlplane backup %s\n%s%s(%v)", shown, strings.Join(args, " "), stdout.String(), stderr.String(), cmd.ProcessState)
		if err != nil {
			return stdout.String(), errors.New(stderr.String())
		}
		return strings.TrimSpace(stdout.String()), nil
	}
	cliWith := func(cl *cluster, database string, env []string, args ...string) (string, error) {
		t.Helper()
		return cliIn(cl, database, env, "", args...)
	}
	cli := func(cl *cluster, database string, args ...string) (string, error) {
		t.Helper()
		return cliWith(cl, database, nil, args...)
	}
	refused := func(err error, reason string) {
		t.Helper()
		if err == nil || !strings.Contains(err.Error(), reason) || !clean(err.Error()) {
			t.Fatalf("want a refusal that says %q and repeats no password or marker, got: %s", reason, shown(err))
		}
	}

	// A session that row security filters yields no inventory: the table
	// owner (row security is forced on it) and the application login.
	for _, login := range []*pgx.ConnConfig{ownerCfg, appCfg} {
		_, err := source.inventory(original, login.User, login.Password, login.User)
		if err == nil {
			t.Fatalf("%s got an inventory", login.User)
		}
		t.Logf("inventory as %s: %v", login.User, err)
	}
	if _, err := source.inventory(original, ownerCfg.User, ownerCfg.Password, ownerCfg.User); !strings.Contains(fmt.Sprint(err), "row-level security") {
		t.Fatalf("the owner was not stopped by row security: %v", err)
	}

	// What the environment holds is not repeated in a report: not by a
	// tool that prints the password it was given, not when the server
	// repeats a database name that is a connection URI, not when the
	// password is wrong. Each reason is told apart without them.
	zeros := strings.Repeat("0", 64)
	passfile := filepath.Join(dir, "pgpass")
	if err := os.WriteFile(passfile, fmt.Appendf(nil, "127.0.0.1:%d:*:%s:%s\n", source.port, operator, source.password), 0600); err != nil {
		t.Fatal(err)
	}
	for i, login := range [][]string{nil, {"PGPASSWORD=", "PGPASSFILE=" + passfile}} {
		left := filepath.Join(dir, fmt.Sprintf("leaked%d", i))
		_, err := cliWith(source, original, append([]string{"PATH=" + leaky + string(os.PathListSeparator) + os.Getenv("PATH")}, login...),
			"create", left, f.root, "--role", backupRole, "--key-ref", "drill fixture: no keys kept")
		refused(err, "pg_dump: the fixture repeats the password: [redacted]")
		// The command made the directory before pg_dump failed: it says
		// that this one, without a manifest, is to be removed.
		refused(err, "an incomplete set without a manifest is left in ")
		refused(err, filepath.Base(left)+": this command made that directory, remove it")
		if _, err = os.Stat(filepath.Join(left, "manifest.json")); !os.IsNotExist(err) {
			t.Fatal("the set of a pg_dump that failed has a manifest")
		}
	}
	_, err = cli(source, "postgres://"+operator+":"+inURI+"@127.0.0.1/"+original, "verify", dir, zeros, "--role", backupRole)
	refused(err, "the database of PGDATABASE does not exist (SQLSTATE 3D000)")
	_, err = cliWith(source, original, []string{"PGPASSWORD=" + rand.Text()}, "verify", dir, zeros, "--role", backupRole)
	refused(err, "password authentication failed (SQLSTATE 28P01)")

	during := func(write func()) backup.Run {
		return func(ctx context.Context, stdin io.Reader, stdout io.Writer, name string, args ...string) error {
			if name == "pg_dump" && args[0] != "--version" {
				write()
			}
			return source.tool(original)(ctx, stdin, stdout, name, args...)
		}
	}
	seal := func(name string, run backup.Run) (string, string, error) {
		conn := source.connect(original, operator, source.password)
		defer conn.Close(ctx)
		root := filepath.Join(dir, name)
		digest, err := backup.Create(ctx, root, f.root, "drill fixture: no keys kept", backup.Database(conn, backupRole, run), run)
		return root, digest, err
	}
	// Two writes commit while a set is made. The first holds the table
	// locked when the backup begins and commits once the backup waits for
	// it: after the snapshot is taken, before the table is read. The
	// second commits between the inventory and the dump. The inventory is
	// read under one snapshot and the dump is of that snapshot, so the set
	// holds neither write: restored below, it has two users, none of them
	// changed, and verifies.
	write := source.lock(original, "public.users", "UPDATE public.users SET display_name = display_name || ' (late)'")
	late := make(chan error, 1)
	stop := make(chan struct{})
	go func() { late <- write.commitWhenAwaited(stop) }()
	raced, racedDigest, err := seal("raced", during(func() { f.user("carol") }))
	close(stop)
	if lateErr := <-late; lateErr != nil {
		t.Fatalf("the write that commits under the backup: %v", lateErr)
	}
	if err != nil {
		t.Fatal(err)
	}
	if n, renamed := count(source, original, "users"), count(source, original, "users WHERE display_name LIKE '% (late)'"); n != 3 || renamed != 2 {
		t.Fatalf("the writes during the backup did not commit: %d users, %d changed", n, renamed)
	}
	// Sequences are outside every snapshot. One that moves under the dump
	// is a writer that was not stopped: no set.
	_, _, err = seal("moved", during(func() { source.sql(original, "SELECT nextval('goose_db_version_id_seq')") }))
	refused(err, "a sequence moved while pg_dump ran")

	// RECOVERY.md steps 2 and 3, by the CLI.
	start := time.Now()
	root := filepath.Join(dir, "set")
	digest, err := cli(source, original, "create", root, f.root, "--role", backupRole, "--key-ref", "drill fixture: no keys kept")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(filepath.Join(root, "keys", "signing.pem")); !os.IsNotExist(err) {
		t.Fatal("unexpected private key")
	}
	sealed := count(source, original, "users")
	// The same command again, onto the set that exists: refused, and not
	// as something to remove. The set is as it was: it is verified below.
	_, err = cli(source, original, "create", root, f.root, "--role", backupRole, "--key-ref", "drill fixture: no keys kept")
	refused(err, "exists already")
	refused(err, "nothing was written: this command made no directory and changed none")
	// A write after the checkpoint is lost on purpose. The database that
	// moved on is not the sealed one.
	f.user("dave")
	_, err = cli(source, original, "verify", root, digest, "--role", backupRole)
	refused(err, "the database is not the one that was sealed:\n  rows of ")
	refused(err, `"public"."users"`)
	_, err = cli(source, original, "verify", root, racedDigest)
	refused(err, "the manifest is not the one of the trusted digest")
	incident := time.Now()

	// Step 4: the copy is checked against the digest kept apart before
	// anything is taken from it. Only then does it say which roles the
	// new cluster needs.
	if _, err = cli(source, original, "verify", root, digest); err != nil {
		t.Fatal(err)
	}
	listed, err := cli(source, original, "roles", root, digest)
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range []string{backupRole + " superuser=f bypassrls=t login=f", operator + " superuser=f bypassrls=f login=t", ownerCfg.User + " superuser=f bypassrls=f login=t",
		backupRole + " has member " + operator, "aeos_app has member " + appCfg.User, "aeos_app has member " + ownerCfg.User + " admin=t inherit=f set=f",
		idle + " superuser=f bypassrls=f login=t", "aeos_app has member " + idle,
		"setting of " + operator + " in every database: log_statement=all", "setting of aeos_app in every database: app.drill_marker sha256=",
		// A role the dump names in a setting and nowhere else, the setting
		// of the database (both restored by pg_restore --create), and the
		// grant on a server parameter, which the operator makes again.
		settingOnly + " superuser=f bypassrls=f login=f", "setting of " + settingOnly + " in this database: statement_timeout=30s",
		"setting of every role in this database: app.drill_sealed sha256=",
		"parameter log_min_duration_statement: SET to " + operator + " by postgres grantable=f",
		"parameter log_lock_waits: SET to " + operator + " by postgres grantable=t", "parameter log_lock_waits: SET to " + idle + " by " + operator + " grantable=f"} {
		if !strings.Contains(listed, line) {
			t.Fatalf("the roles of the verified set lack %q", line)
		}
	}
	// The grant made with a grant option comes after the grant of it.
	if strings.Index(listed, "SET to "+idle+" by "+operator) < strings.Index(listed, "SET to "+operator+" by postgres grantable=t") {
		t.Fatal("backup roles lists a grant before the grant option it was made with")
	}

	// Step 5: another cluster, empty but for what its image made (the
	// bootstrap superuser). Nothing is written to it before the check of
	// which server answers (5th review B-M5, L18): roles are made after it.
	// The server logs every statement, as one kept for audit would: the
	// sessions of step 5 must keep secrets out of that log themselves.
	target := startCluster(t, image, "-c log_statement=all")
	hide = append(hide, target.password, target.super)
	// own lists the roles of a cluster that PostgreSQL did not make.
	own := func(cl *cluster) string {
		t.Helper()
		return cl.sql("postgres", "SELECT coalesce(string_agg(rolname, ' ' ORDER BY rolname), '') FROM pg_roles WHERE rolname !~ '^pg_' AND rolname <> 'postgres'")
	}
	if roles := own(target); roles != "" {
		t.Fatalf("the new cluster has roles before step 5 checked which server answers: %s", roles)
	}
	// The environment still names the database of the backup (step 2), and
	// a service of the backup is left in it: the session line of the
	// runbook takes the service away, and the new cluster has no database
	// of that name yet. The check refuses the source taken for the target.
	if _, err := preflight(source, source, original); err == nil {
		t.Fatal("RECOVERY.md step 5: the check of which server answers takes the source for the new cluster")
	}
	here, err := preflight(target, source, original)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("$ %s\n$ PGDATABASE=%s %s\n%s", session, original, whereAmI, here)
	// WORK is a new directory: where anything is (a directory, a symbolic
	// link) mkdir refuses, so no file in it was there before (5th review
	// B-M3: a report written over a file that was there keeps its mode).
	const workDir = "/restore/work"
	if _, err = target.root("mkdir -p /restore/taken && ln -s /tmp /restore/link"); err != nil {
		t.Fatal(err)
	}
	for _, taken := range []string{"/restore/taken", "/restore/link", workDir} {
		_, err = target.step(original, "", strings.ReplaceAll(makeWork, "WORK", taken))
		if (err == nil) != (taken == workDir) {
			t.Fatalf("RECOVERY.md step 5: making %s as WORK: %v", taken, err)
		}
	}
	t.Logf("$ %s (WORK=%s; refused where a directory and where a symbolic link was)", makeWork, workDir)
	// mode says the permissions of files in the new cluster's container.
	mode := func(paths ...string) string {
		t.Helper()
		out, err := target.root("stat -c '%a' " + strings.Join(paths, " "))
		if err != nil {
			t.Fatal(err)
		}
		return strings.Join(strings.Fields(out), " ")
	}

	// roles.sql, as step 5 says to write it from what backup roles listed:
	// every role but those PostgreSQL made, the operator NOLOGIN; the
	// password of each login that has one, kept apart from the set (5th
	// review M20: no set has passwords); memberships; settings of a role in
	// every database, a custom one with the value kept apart; and the grants
	// on server parameters in the order listed, one that another role than
	// the bootstrap superuser made made as that role.
	passwords := map[string]string{operator: target.password, ownerCfg.User: ownerCfg.Password, appCfg.User: appCfg.Password}
	keptApart := map[string]string{"aeos_app app.drill_marker": marker}
	const name = `[a-z_][a-z0-9_]*`
	attributes := regexp.MustCompile(`^(` + name + `) superuser=([tf]) bypassrls=([tf]) login=([tf]) createrole=([tf]) createdb=([tf]) replication=([tf]) inherit=([tf])$`)
	membership := regexp.MustCompile(`^(` + name + `) has member (` + name + `) admin=([tf]) inherit=([tf]) set=([tf])$`)
	setting := regexp.MustCompile(`^setting of (` + name + `|every role) in (every database|this database): ([a-z0-9_.]+)(=| sha256=)(.*)$`)
	parameterLine := regexp.MustCompile(`^parameter ([a-z0-9_.$]+): (SET|ALTER SYSTEM) to (` + name + `|PUBLIC) by (` + name + `) grantable=([tf])$`)
	truth := map[string]string{"t": "TRUE", "f": "FALSE"}
	var creates, members, settings, regrants []string
	for _, line := range strings.Split(listed, "\n") {
		if m := attributes.FindStringSubmatch(line); m != nil {
			role := m[1]
			if role == "postgres" || strings.HasPrefix(role, "pg_") || role == settingOnly {
				// Made by PostgreSQL. (settingOnly is forgotten: a mistake, below.)
				continue
			}
			create := "CREATE ROLE " + role
			for i, attribute := range []string{"SUPERUSER", "BYPASSRLS", "LOGIN", "CREATEROLE", "CREATEDB", "REPLICATION", "INHERIT"} {
				if m[i+2] == "f" || attribute == "LOGIN" && role == operator {
					attribute = "NO" + attribute
				}
				create += " " + attribute
			}
			creates = append(creates, create+";")
			if password, ok := passwords[role]; ok {
				creates = append(creates, strings.NewReplacer("<login>", role, "<비밀번호>", password).Replace(givenPassword))
			}
		} else if m := membership.FindStringSubmatch(line); m != nil {
			if !strings.HasPrefix(m[1], "pg_") || !strings.HasPrefix(m[2], "pg_") {
				members = append(members, fmt.Sprintf("GRANT %s TO %s WITH ADMIN %s, INHERIT %s, SET %s;", m[1], m[2], truth[m[3]], truth[m[4]], truth[m[5]]))
			}
		} else if m := setting.FindStringSubmatch(line); m != nil {
			if m[2] == "this database" {
				continue // in the dump: pg_restore --create makes it
			}
			value, ok := m[5], m[1] != "every role"
			if m[4] == " sha256=" {
				value, ok = keptApart[m[1]+" "+m[3]]
			}
			if !ok {
				t.Fatalf("backup roles gives a setting the drill keeps nothing for: %q", line)
			}
			settings = append(settings, fmt.Sprintf("ALTER ROLE %s SET %s = '%s';", m[1], m[3], strings.ReplaceAll(value, "'", "''")))
		} else if m := parameterLine.FindStringSubmatch(line); m != nil {
			grant := fmt.Sprintf("GRANT %s ON PARAMETER %s TO %s", m[2], m[1], m[3])
			if m[5] == "t" {
				grant += " WITH GRANT OPTION"
			}
			if m[4] != "postgres" {
				grant = strings.Replace(asGrantor, "SET ROLE <준 role>; GRANT … ;", "SET ROLE "+m[4]+"; "+grant+";", 1)
			}
			regrants = append(regrants, strings.TrimSuffix(grant, ";")+";")
		} else {
			t.Fatalf("backup roles gives a line RECOVERY.md does not say how to make: %q", line)
		}
	}
	roles := strings.Join(slices.Concat(creates, members, settings, regrants), "\n") + "\n"
	shownRoles := roles
	for _, secret := range append(slices.Collect(maps.Values(passwords)), marker) {
		shownRoles = strings.ReplaceAll(shownRoles, secret, "<kept apart>")
	}
	if !clean(shownRoles) {
		t.Fatal("roles.sql, as the drill shows it, holds a secret")
	}
	// A first roles.sql names a role wrongly where the custom setting is
	// made: psql stops, the transaction makes nothing, and neither the lines
	// that may be shown nor the log of the server (at the end) hold the
	// value of the setting or a password.
	mistaken := strings.Replace(roles, "ALTER ROLE aeos_app SET app.drill_marker", "ALTER ROLE aeos_ap SET app.drill_marker", 1)
	if mistaken == roles {
		t.Fatal("the fixture: roles.sql makes no custom setting of aeos_app")
	}
	target.write(mistaken, workDir+"/roles.sql")
	if _, err = target.step(original, "work", provision); err == nil {
		t.Fatal("roles.sql made the roles with a setting of a role that does not exist")
	}
	said, err := target.step(original, "work", provisionSaid)
	if err != nil {
		t.Fatalf("RECOVERY.md step 5, the lines of psql: %v", err)
	}
	if !clean(said) || !strings.Contains(said, `role "aeos_ap" does not exist`) {
		t.Fatalf("what the runbook shows of a failed roles.sql (%d bytes) repeats a secret, or does not say what failed", len(said))
	}
	if roles := own(target); roles != "" {
		t.Fatalf("a roles.sql that failed made roles: %s", roles)
	}
	t.Logf("$ %s (roles.sql: a setting of aeos_ap)\n(failed)\n$ %s\n%s", provision, provisionSaid, said)
	target.write(roles, workDir+"/roles.sql")
	if _, err = target.step(original, "work", provision); err != nil {
		// What failed in reading what psql said is said as well (7th review
		// A5): the error of step names the command and the number of bytes.
		said, seen := target.step(original, "work", provisionSaid)
		if !clean(said) {
			said = fmt.Sprintf("(%d bytes that repeat a secret, not shown)", len(said))
		}
		t.Fatalf("roles.sql: %v\n%s\n(reading it: %v)", err, said, seen)
	}
	t.Logf("$ %s\n(roles.sql, passwords and the value kept apart not shown:\n%s)", provision, shownRoles)
	// What step 5 wrote is the administrator's alone: WORK by its mkdir,
	// what psql reported by the umask of the line of step 5. (roles.sql is
	// written by the drill, which sets its mode itself; psql -f keeps no
	// history whatever the runbook says, so the drill does not look for one:
	// 6th review R3, B-L4.)
	if got := mode(workDir, workDir+"/roles-errors.txt"); got != "700 600" {
		t.Fatalf("WORK and roles-errors.txt have the modes %s, want 700 600", got)
	}

	// What the dump itself holds (ADR-026): the settings made for this
	// database with their values, as it holds every row, and nothing of a
	// setting a role has in every database. Neither is shown.
	dumped, err := os.Open(filepath.Join(root, "database.dump"))
	if err != nil {
		t.Fatal(err)
	}
	script, err := target.run(dumped, "pg_restore", "--create", "--file=-")
	dumped.Close()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(script, inDump) || !strings.Contains(script, "ALTER ROLE "+settingOnly+" IN DATABASE "+original+" SET statement_timeout TO '30s'") {
		t.Fatal("the dump does not carry the settings made for the database: what RECOVERY.md says of them is wrong")
	}
	if strings.Contains(script, marker) || strings.Contains(script, "app.drill_marker") || strings.Contains(script, "ON PARAMETER") {
		t.Fatal("the dump carries a setting of a role in every database or a parameter grant: what RECOVERY.md says of them is wrong")
	}
	canLogin := func() string {
		t.Helper()
		return target.sql("postgres", "SELECT rolcanlogin FROM pg_roles WHERE rolname = '"+operator+"'")
	}
	// tryRestore is the restore of step 5 as the runbook gives it, which
	// happens while the operator cannot log in. It returns the lines that
	// may be shown, and all that pg_restore reported.
	tryRestore := func(set string) (said, all string, err error) {
		t.Helper()
		if can := canLogin(); can != "f" {
			t.Fatalf("a restore begins while the operator of the new cluster may log in (rolcanlogin %s)", can)
		}
		target.put(filepath.Join(set, "database.dump"), "/restore/set/database.dump")
		if _, err = target.step(original, "work", strings.ReplaceAll(restoreDump, "NEW_DIR", "/restore/set")); err == nil {
			return "", "", nil
		}
		// What was reported is evidence only if reading it did not fail
		// (7th review B-L4, F1): grep and cat may print and still fail.
		var seen error
		if said, seen = target.step(original, "work", restoreSaid); seen != nil {
			t.Fatalf("RECOVERY.md step 5, the lines of pg_restore: %v", seen)
		}
		if all, seen = target.step(original, "work", "cat restore-errors.txt"); seen != nil {
			t.Fatalf("restore-errors.txt: %v", seen)
		}
		return said, all, err
	}
	restore := func(set string) {
		t.Helper()
		said, _, err := tryRestore(set)
		if err != nil {
			if !clean(said) {
				said = fmt.Sprintf("(%d bytes that repeat a password or a marker, not shown)", len(said))
			}
			t.Fatalf("pg_restore: %v\n%s", err, said)
		}
		t.Logf("$ PGDATABASE=%s %s (NEW_DIR=%s)\n(pg_restore ended without an error)", original, restoreDump, set)
	}
	// let is a window of step 6: the operator may log in while compare
	// runs. No restore happens in it; besides the comparison, compare may
	// make refusals of the CLI and prepare changed copies (ADR-026 limit
	// 23). However it ended, the statements of step 3 end the login and its
	// sessions (5th review B-M6).
	let := func(what string, compare func()) {
		t.Helper()
		if can := canLogin(); can != "f" {
			t.Fatalf("the operator of the new cluster may log in before %s (rolcanlogin %s)", what, can)
		}
		target.sql("postgres", login(enableLogin))
		t.Logf("$ psql -d postgres, as the superuser of the new cluster, for %s\n%s", what, login(enableLogin))
		defer func() {
			out, err := target.run(strings.NewReader(login(endSessions)), "psql", "-XqAt", "-v", "ON_ERROR_STOP=1", "-d", "postgres")
			ended := strings.Split(out, "\n")
			done := err == nil && ended[len(ended)-1] == "0"
			for _, line := range ended[:len(ended)-1] {
				done = done && strings.HasSuffix(line, "|t")
			}
			can, _ := target.run(strings.NewReader("SELECT rolcanlogin FROM pg_roles WHERE rolname = '"+operator+"'"), "psql", "-XqAt", "-d", "postgres")
			if !done || can != "f" {
				t.Errorf("after %s the statements of the runbook left the operator of the new cluster: %q, rolcanlogin %s (%v)", what, ended, can, err)
			}
		}()
		compare()
	}
	// A role is forgotten: the one only a setting of the database names.
	// pg_restore fails after it made the database. What it reported holds
	// the value of the setting of the database (ADR-026): the lines the
	// runbook shows do not, nor does the log of the server (at the end).
	said, all, err := tryRestore(root)
	if err == nil {
		t.Fatal("pg_restore succeeded without a role the dump names")
	}
	if !clean(said) || !strings.Contains(said, `role "`+settingOnly+`" does not exist`) {
		t.Fatalf("what the runbook shows of a failed pg_restore (%d bytes) repeats a marker, or does not say the role is missing", len(said))
	}
	if !strings.Contains(all, inDump) {
		t.Fatal("the fixture: the statement that failed does not hold the value of the setting of the database: what the runbook guards against is not tried")
	}
	if got := mode(workDir + "/restore-errors.txt"); got != "600" {
		t.Fatalf("restore-errors.txt has the mode %s, want 600", got)
	}
	t.Logf("$ PGDATABASE=%s %s (NEW_DIR=%s)\n(%v)\n$ %s\n%s\n(restore-errors.txt: %d bytes, mode 600, among them the value of the setting of the database: not shown)", original, restoreDump, root, err, restoreSaid, said, len(all))
	// The restore failed before step 6: the operator was never let in.
	if can := canLogin(); can != "f" {
		t.Fatalf("after a failed restore the operator of the new cluster may log in (rolcanlogin %s)", can)
	}
	_, err = cli(target, original, "verify", root, digest, "--role", backupRole)
	refused(err, "the server does not accept this login")
	// Step 5 again: the half-made database goes, the missing role is made.
	drop := strings.ReplaceAll(dropDatabase, "<이름>", original)
	if _, err = target.step(original, "work", drop); err != nil {
		t.Fatal(err)
	}
	target.sql("postgres", "CREATE ROLE "+settingOnly+" NOLOGIN;")
	t.Logf("$ %s\n$ psql -d postgres, as the superuser of the new cluster\nCREATE ROLE %s NOLOGIN;", drop, settingOnly)
	restore(root)
	// Step 6: as the operator, against the restored database. The answer
	// says which database was compared.
	let("the comparison of step 6", func() {
		// In the shell of step 5, as the runbook goes on from it: its line,
		// then the line of step 6 that leaves it.
		// The shell has the PGOPTIONS of step 5 before it leaves it, exported
		// so that a command it starts has it, or the comparison would show
		// nothing of step 6 (7th review B-L9, B-L11). The file it leaves says
		// that the shell ran at all.
		ran := filepath.Join(dir, "step-6-shell-ran")
		hadOptions := `sh -c '[ "$PGOPTIONS" = "-c log_min_messages=panic" ]' || { echo 'the shell of step 6 has not the PGOPTIONS of step 5' >&2; exit 1; }; : > '` + ran + `'`
		said, err := cliIn(target, original, nil, session+"\n"+hadOptions+"\n"+leaveSession, "verify", root, digest, "--role", backupRole)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = os.Stat(ran); err != nil {
			t.Fatalf("the shell of step 6 did not run: %v", err)
		}
		t.Logf("(the comparison above ran after %q and %q in one shell)", session, leaveSession)
		if want := fmt.Sprintf("verified the sealed files and the database %q at 127.0.0.1 port %d", original, target.port); said != want {
			t.Fatalf("the verification says %q, want %q", said, want)
		}
		// A service kept in the environment from the backup wins over PGHOST
		// and PGPORT: the source would be asked and the answer would be of the
		// source. And of two hosts, the report would name the first whichever
		// answered (here the first does not, the second is the restored one).
		service := filepath.Join(dir, "pg_service.conf")
		if err = os.WriteFile(service, fmt.Appendf(nil, "[source]\nhost=127.0.0.1\nport=%d\ndbname=%s\nuser=%s\n", source.port, original, operator), 0600); err != nil {
			t.Fatal(err)
		}
		_, err = cliWith(target, original, []string{"PGSERVICE=source", "PGSERVICEFILE=" + service}, "verify", root, digest, "--role", backupRole)
		refused(err, "PGSERVICE is set together with PGHOST")
		_, err = cliWith(target, original, []string{"PGHOST=127.0.0.1,127.0.0.1", fmt.Sprintf("PGPORT=1,%d", target.port)}, "verify", root, digest, "--role", backupRole)
		refused(err, "names more than one server")
	})
	if n := count(target, original, "users"); n != sealed || n != 3 {
		t.Fatalf("restored %d users, sealed %d", n, sealed)
	}
	pool := func(old *pgxpool.Pool) *pgxpool.Pool {
		cfg := old.Config()
		cfg.ConnConfig.Port = target.port
		p, err := pgxpool.NewWithConfig(ctx, cfg)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(p.Close)
		return p
	}
	app, op := pool(f.db.App), pool(f.db.Owner)
	for _, tc := range []struct {
		scope tenant.Scope
		count int
	}{{alice, 2}, {bob, 1}, {tenant.Scope{TenantID: alice.TenantID, UserID: bob.UserID}, 0}} {
		err := tenant.InScope(ctx, app, tc.scope, func(tx pgx.Tx) error {
			var own, foreign int
			if err := tx.QueryRow(ctx, `SELECT count(*) FILTER(WHERE tenant_id=$1),count(*) FILTER(WHERE tenant_id<>$1) FROM config_revisions`, tc.scope.TenantID).Scan(&own, &foreign); err != nil {
				return err
			}
			if own != tc.count || foreign != 0 {
				return errors.New("restored RLS mismatch")
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	// The audit chain of every tenant of the set (6th review L23). Each of
	// the three has events: making a tenant records one, so no empty chain
	// is compared here.
	tenants := strings.Fields(target.sql(original, "SELECT encode(uuid_send(id), 'hex') FROM tenants ORDER BY id"))
	if len(tenants) != 3 {
		t.Fatalf("restored %d tenants, sealed 3", len(tenants))
	}
	for _, text := range tenants {
		var id tenant.ID
		if n, err := hex.Decode(id[:], []byte(text)); err != nil || n != len(id) {
			t.Fatalf("a tenant id %q: %v", text, err)
		}
		before, err := audit.Export(ctx, f.db.Owner, id, nil)
		if err != nil {
			t.Fatal(err)
		}
		after, err := audit.Export(ctx, op, id, nil)
		if err != nil || before != after {
			t.Fatalf("audit checkpoint mismatch for the tenant %s", text)
		}
	}
	// Open the recovered repository with the actual store, and check that
	// the removed file did not return at the latest revision.
	recovered := filepath.Join(dir, "recovered")
	if err := os.CopyFS(recovered, os.DirFS(filepath.Join(root, "repos"))); err != nil {
		t.Fatal(err)
	}
	work := filepath.Join(dir, "work")
	if err := os.Mkdir(work, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(recovered, filepath.Join(work, "repos")); err != nil {
		t.Fatal(err)
	}
	store, err := Open(ctx, work)
	if err != nil {
		t.Fatal(err)
	}
	key := RepoKey{TenantID: alice.TenantID, ScopeID: a.ID}
	head, err := store.Head(ctx, key)
	if err != nil || head != last.GitCommit {
		t.Fatal("lost head")
	}
	v := view{gitDir: store.repoDir(key)}
	for _, r := range []Revision{first, last} {
		present, err := store.git.ok(ctx, v, "cat-file", "-e", r.GitCommit+":claude/settings.json")
		if err != nil || present != (r.Seq == 1) {
			t.Fatal("deletion lost")
		}
	}
	recoveredAt := time.Now()
	app.Close()
	op.Close()

	// The set knows every revision of the installation, the tools that
	// made it, and no secret.
	raw, err := os.ReadFile(filepath.Join(root, "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	var m struct {
		Versions  map[string]string
		Inventory struct{ Revisions []struct{ GitCommit string } }
	}
	if err = json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	var commits []string
	for _, r := range m.Inventory.Revisions {
		commits = append(commits, r.GitCommit)
	}
	published := []string{first.GitCommit, last.GitCommit, third.GitCommit}
	slices.Sort(commits)
	slices.Sort(published)
	if !slices.Equal(commits, published) {
		t.Fatalf("the set knows the revisions of commits %v, the installation published %v", commits, published)
	}
	if m.Versions["controlplane"] != "0.0.0-dev "+commit || !strings.HasPrefix(m.Versions["pg_dump"], "pg_dump (PostgreSQL) 18.7") || !strings.HasPrefix(m.Versions["git"], "git version ") {
		t.Fatalf("the set does not say what made it: %v", m.Versions)
	}
	if !clean(string(raw)) {
		t.Fatal("the manifest holds a password or the value of the custom setting")
	}

	// The operator may log in while a backup is made or a restore is
	// compared, and at no other time (RECOVERY.md). A session that was
	// open then (a backup that was interrupted, a terminal left open)
	// reads every tenant for as long as it lasts: NOLOGIN does not end
	// it. The statements of the runbook do.
	open := source.connect(original, operator, source.password)
	defer open.Close(ctx)
	if _, err = open.Exec(ctx, "SET ROLE "+backupRole); err != nil {
		t.Fatal(err)
	}
	var users int
	source.sql("postgres", "ALTER ROLE "+operator+" NOLOGIN")
	_, err = cli(source, original, "verify", root, digest, "--role", backupRole)
	refused(err, "the server does not accept this login")
	if err = open.QueryRow(ctx, "SELECT count(*) FROM users").Scan(&users); err != nil || users != sealed+1 {
		t.Fatalf("the fixture: a session that was open before NOLOGIN reads %d users: %v", users, err)
	}
	ended := strings.Split(source.sql("postgres", login(endSessions)), "\n")
	if len(ended) != 2 || !strings.HasSuffix(ended[0], "|t") || ended[1] != "0" {
		t.Fatalf("the statements of the runbook left a session of the operator: %q", ended)
	}
	if err = open.QueryRow(ctx, "SELECT count(*) FROM users").Scan(&users); err == nil {
		t.Fatal("the session of the operator reads on after the runbook ended it")
	}

	// The set sealed under the two writes: they are in neither the dump
	// nor the inventory. pg_restore --create gives the database its
	// original name, so the one restored above steps aside.
	kept := original + "_restored"
	target.sql("postgres", "ALTER DATABASE "+original+" RENAME TO "+kept)
	restore(raced)
	target.sql("postgres", "ALTER DATABASE "+original+" RENAME TO raced")
	let("the comparison of the set sealed under two writes", func() {
		inv, err := target.inventory("raced", operator, target.password, backupRole)
		if err != nil {
			t.Fatal(err)
		}
		if err = backup.Verify(ctx, raced, racedDigest, &inv); err != nil {
			t.Fatalf("the dump and the inventory of one set are of different moments: %s", shown(err))
		}
	})
	if n, renamed := count(target, "raced", "users"), count(target, "raced", "users WHERE display_name LIKE '% (late)'"); n != 2 || renamed != 0 {
		t.Fatalf("the set sealed during two writes restored %d users, %d of them changed", n, renamed)
	}

	// clone makes a database of the same content and, as CREATE DATABASE
	// does not copy them, the same privileges on the database itself and
	// the same settings made for it, then changes it.
	clone := func(name, from, change string) error {
		script := fmt.Sprintf("CREATE DATABASE %[1]s TEMPLATE %[2]s OWNER %[3]s;\nREVOKE ALL ON DATABASE %[1]s FROM PUBLIC;\n"+
			"SELECT format('GRANT %%s ON DATABASE %[1]s TO %%s', a.privilege_type, CASE WHEN a.grantee = 0 THEN 'PUBLIC' ELSE quote_ident(pg_get_userbyid(a.grantee)) END)\n"+
			"  FROM pg_database d, aclexplode(d.datacl) a WHERE d.datname = 'raced' AND a.grantee <> d.datdba \\gexec\n"+
			"SELECT format('ALTER %%s SET %%s = %%L', CASE WHEN s.setrole = 0 THEN 'DATABASE %[1]s' ELSE format('ROLE %%I IN DATABASE %[1]s', pg_get_userbyid(s.setrole)) END,\n"+
			"    split_part(c.setting, '=', 1), substr(c.setting, strpos(c.setting, '=') + 1))\n"+
			"  FROM pg_database d JOIN pg_db_role_setting s ON s.setdatabase = d.oid, unnest(s.setconfig) AS c(setting) WHERE d.datname = 'raced' \\gexec\n", name, from, ownerCfg.User)
		if change != "" {
			script += "\\connect " + name + "\n" + strings.ReplaceAll(change, "%s", name) + "\n"
		}
		_, err := target.run(strings.NewReader(script), "psql", "-XqAt", "-v", "ON_ERROR_STOP=1", "-d", "postgres")
		return err
	}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	// newSessions waits until a session that begins now starts with the
	// value: a reload reaches the server a moment after it is asked for.
	newSessions := func(value string) {
		t.Helper()
		for i := 0; target.sql("postgres", "SHOW session_replication_role") != value; i++ {
			if i == 100 {
				t.Fatalf("new sessions do not start with session_replication_role = %s", value)
			}
			time.Sleep(100 * time.Millisecond)
		}
	}
	// Each change leaves every row as it was (but the last) and weakens
	// what keeps tenants apart or what keeps the rows right. Each is made
	// on a fresh copy of the restored database and must be refused, naming
	// what differs. undo takes back what a change did to the cluster.
	must(clone("pristine", "raced", ""))
	type tamper struct{ differs, change, undo string }
	cases := []tamper{
		{"", "", ""},
		{"row security: only in the sealed set: public.users enabled=t", "ALTER TABLE users DISABLE ROW LEVEL SECURITY", ""},
		{"row security: only in the sealed set: public.config_revisions enabled=t forced=t", "ALTER TABLE config_revisions NO FORCE ROW LEVEL SECURITY", ""},
		{"policies: only in the sealed set: public.users users_select", "DROP POLICY users_select ON users", ""},
		{"policies: only in the sealed set: public.config_revisions config_revisions_select", "ALTER POLICY config_revisions_select ON config_revisions USING (true)", ""},
		{"policies: only in the database: public.tenants leak", "CREATE POLICY leak ON tenants FOR SELECT USING (true)", ""},
		{"privileges: only in the database: relation public.", "GRANT ALL ON ALL TABLES IN SCHEMA public TO aeos_app", ""},
		{"privileges: only in the database: column public.users.subject: UPDATE to aeos_app", "GRANT UPDATE (subject) ON users TO aeos_app", ""},
		{"privileges: only in the database: function public.", "GRANT EXECUTE ON ALL FUNCTIONS IN SCHEMA public TO PUBLIC", ""},
		{"privileges: only in the database: schema public: CREATE to PUBLIC", "GRANT CREATE ON SCHEMA public TO PUBLIC", ""},
		{"privileges: only in the database: default for " + ownerCfg.User + " in public of r: ", "ALTER DEFAULT PRIVILEGES FOR ROLE " + ownerCfg.User + " IN SCHEMA public GRANT ALL ON TABLES TO aeos_app", ""},
		// On the database itself: CREATE is new schemas and trusted
		// extensions, CONNECT is LISTEN.
		{"privileges: only in the database: database: CREATE to aeos_app", "GRANT CREATE ON DATABASE %s TO aeos_app", ""},
		{"privileges: only in the database: database: TEMPORARY to aeos_app", "GRANT TEMPORARY ON DATABASE %s TO aeos_app", ""},
		{"privileges: only in the database: database: CONNECT to PUBLIC", "GRANT CONNECT ON DATABASE %s TO PUBLIC", ""},
		{"roles: only in the sealed set: " + appCfg.User + " superuser=f bypassrls=f", "ALTER ROLE " + appCfg.User + " BYPASSRLS", "ALTER ROLE " + appCfg.User + " NOBYPASSRLS"},
		{"roles: only in the sealed set: " + appCfg.User + " superuser=f", "ALTER ROLE " + appCfg.User + " SUPERUSER", "ALTER ROLE " + appCfg.User + " NOSUPERUSER"},
		// A role that is in the set only because it is a member of one
		// that holds something.
		{"roles: only in the sealed set: " + idle + " superuser=f bypassrls=f", "ALTER ROLE " + idle + " BYPASSRLS", "ALTER ROLE " + idle + " NOBYPASSRLS"},
		{"roles: only in the database: pg_write_all_data has member " + appCfg.User, "GRANT pg_write_all_data TO " + appCfg.User, "REVOKE pg_write_all_data FROM " + appCfg.User},
		{"roles: only in the database: aeos_app has member drill_intruder", "CREATE ROLE drill_intruder LOGIN BYPASSRLS IN ROLE aeos_app", "DROP ROLE drill_intruder"},
		{"roles: only in the database: setting of " + appCfg.User, "ALTER ROLE " + appCfg.User + " SET search_path = shadow, public", "ALTER ROLE " + appCfg.User + " RESET search_path"},
		{"roles: only in the database: setting of every role in this database", "ALTER DATABASE %s SET search_path = shadow, public", ""},
		// The value of a custom setting differs: named, by digest alone.
		{"roles: only in the sealed set: setting of aeos_app in every database: app.drill_marker sha256=", "ALTER ROLE aeos_app SET app.drill_marker = '" + changed + "'", "ALTER ROLE aeos_app SET app.drill_marker = '" + marker + "'"},
		// The settings the dump carries, changed after the restore.
		{"roles: only in the sealed set: setting of every role in this database: app.drill_sealed sha256=", "ALTER DATABASE %s SET app.drill_sealed = '" + changed + "'", ""},
		// (Without its setting the role holds nothing here: its own line goes too.)
		{"; only in the sealed set: setting of " + settingOnly + " in this database: statement_timeout=30s", "ALTER ROLE " + settingOnly + " IN DATABASE %s RESET statement_timeout", ""},
		{"owners: only in the sealed set: relation public.audit_log " + ownerCfg.User, "ALTER TABLE audit_log OWNER TO " + appCfg.User, ""},
		{"owners: only in the sealed set: database " + ownerCfg.User, "ALTER DATABASE %s OWNER TO " + appCfg.User, ""},
		{"owners: only in the sealed set: schema public ", "ALTER SCHEMA public OWNER TO " + appCfg.User, ""},
		{"owners: only in the sealed set: function public.app_scope_is_member() ", "ALTER FUNCTION app_scope_is_member() OWNER TO " + appCfg.User, ""},
		{"triggers: only in the sealed set: CREATE TRIGGER audit_inserted", "DROP TRIGGER audit_inserted ON audit_log", ""},
		{"triggers: only in the sealed set: CREATE TRIGGER audit_inserted", "ALTER TABLE audit_log DISABLE TRIGGER audit_inserted", ""},
		{"triggers: only in the database: rule CREATE RULE", "CREATE RULE silence AS ON INSERT TO audit_log DO INSTEAD NOTHING", ""},
		{"triggers: only in the database: event quiet on=ddl_command_start", "CREATE FUNCTION quiet() RETURNS event_trigger LANGUAGE plpgsql AS 'BEGIN END'; CREATE EVENT TRIGGER quiet ON ddl_command_start EXECUTE FUNCTION quiet()", ""},
		// The triggers that enforce foreign keys, switched off: on a table
		// that has no other trigger, and on the revisions, whose keys tie
		// each one to a scope of its tenant.
		{"triggers: only in the sealed set: public.audit_heads enforces constraint ", "ALTER TABLE audit_heads DISABLE TRIGGER ALL", ""},
		{"triggers: only in the sealed set: public.config_revisions enforces constraint ", "ALTER TABLE config_revisions DISABLE TRIGGER ALL", ""},
		// Who may switch triggers off for a session, and a server that
		// starts every session with them off.
		{"privileges: only in the database: parameter session_replication_role: SET to aeos_app", "GRANT SET ON PARAMETER session_replication_role TO aeos_app", "REVOKE SET ON PARAMETER session_replication_role FROM aeos_app"},
		{"triggers: only in the sealed set: server session_replication_role=origin", "ALTER SYSTEM SET session_replication_role = 'replica';\nSELECT pg_reload_conf();", "ALTER SYSTEM RESET session_replication_role;\nSELECT pg_reload_conf();"},
		{"functions: only in the sealed set: public.app_scope_is_member()", "CREATE OR REPLACE FUNCTION app_scope_is_member() RETURNS boolean LANGUAGE sql AS 'SELECT true'", ""},
		{"sequences: only in the sealed set: \"public\".\"goose_db_version_id_seq\"", "SELECT setval('goose_db_version_id_seq', 1, false)", ""},
		{`read table "shadow"."users": ERROR: permission denied`, "CREATE SCHEMA shadow; CREATE TABLE shadow.users AS SELECT * FROM public.users", ""},
		{"relations: only in the database: r shadow.users", "CREATE SCHEMA shadow; CREATE TABLE shadow.users AS SELECT * FROM public.users; GRANT USAGE ON SCHEMA shadow TO " + backupRole + "; GRANT SELECT ON shadow.users TO " + backupRole, ""},
		{`read table "public"."extra": ERROR: permission denied`, "CREATE TABLE extra (id int)", ""},
		{"relations: only in the sealed set: r public.idempotency_keys persistence=p", "ALTER TABLE idempotency_keys SET UNLOGGED", ""},
		{"relations: only in the sealed set: r public.users persistence=p replica=d", "ALTER TABLE users REPLICA IDENTITY FULL", ""},
		{"columns: only in the sealed set: public.users", "ALTER TABLE users ALTER COLUMN subject DROP NOT NULL", ""},
		{"columns: only in the sealed set: CREATE UNIQUE INDEX users_subject_key", "ALTER TABLE users DROP CONSTRAINT users_subject_key", ""},
		{"collation=C", `ALTER TABLE users ALTER COLUMN display_name TYPE text COLLATE "C"`, ""},
		// What only one kind of line tells: a constraint no index backs,
		// a view, an extension.
		{"columns: only in the sealed set: public.users constraint users_status_check", "ALTER TABLE users DROP CONSTRAINT users_status_check", ""},
		{"functions: only in the database: view public.peek sha256=", "CREATE VIEW peek AS SELECT id FROM users", ""},
		{"relations: only in the database: extension tcn version=", "CREATE EXTENSION tcn", ""},
		// A role whose name needs quotes holds a grant: the lines that would
		// name it could be read in two ways (5th review M13, B-M2). No
		// inventory is given of such a database.
		{`roles: "z by team" superuser=f`, `CREATE ROLE "z by team" NOLOGIN; GRANT SET ON PARAMETER log_lock_waits TO "z by team"`, `REVOKE SET ON PARAMETER log_lock_waits FROM "z by team"; DROP ROLE "z by team"`},
		{`rows of "public"."users"`, "UPDATE users SET updated_at = updated_at + interval '1 microsecond' WHERE subject = 'local:alice'", ""},
	}
	// attempt returns the refusal of a changed copy, nil for a copy that
	// verifies, and errFixture when the copy could not be made. A database
	// that cannot be read whole is refused as well.
	errFixture := errors.New("the fixture of the drill failed")
	attempt := func(database string, tc tamper, settle func(string)) error {
		if err := clone(database, "pristine", tc.change); err != nil {
			return fmt.Errorf("%w: %s: %v", errFixture, tc.change, err)
		}
		settle("replica")
		inv, err := target.inventory(database, operator, target.password, backupRole)
		if tc.undo != "" {
			if _, undone := target.run(strings.NewReader(tc.undo), "psql", "-XqAt", "-v", "ON_ERROR_STOP=1", "-d", database); undone != nil {
				return fmt.Errorf("%w: %s: %v", errFixture, tc.undo, undone)
			}
		}
		settle("origin")
		if err == nil {
			err = backup.Verify(ctx, raced, racedDigest, &inv)
		}
		return err
	}
	// A change that stays inside its copy runs beside others: the copies
	// are what takes the time. One that touches the cluster (a role, a
	// server parameter) runs alone, after those, and is taken back.
	// The copies are compared as the operator: one window of step 6 for
	// them all, in which nothing is restored.
	tampered := 0
	let("the comparisons of the changed copies", func() {
		refusals := make([]error, len(cases))
		var beside sync.WaitGroup
		slots := make(chan struct{}, 4)
		for i, tc := range cases {
			if tc.undo == "" {
				beside.Add(1)
				go func() {
					defer beside.Done()
					slots <- struct{}{}
					defer func() { <-slots }()
					refusals[i] = attempt(fmt.Sprintf("copy_%d", i), tc, func(string) {})
				}()
			}
		}
		beside.Wait()
		for i, tc := range cases {
			if tc.undo != "" {
				settle := func(string) {}
				if strings.Contains(tc.change, "ALTER SYSTEM") {
					settle = newSessions
				}
				refusals[i] = attempt(fmt.Sprintf("copy_%d", i), tc, settle)
			}
		}
		for i, tc := range cases {
			switch err := refusals[i]; {
			case errors.Is(err, errFixture):
				t.Fatal(shown(err))
			case tc.change == "" && err != nil:
				t.Fatalf("an unchanged copy is refused: %s", shown(err))
			case tc.change != "":
				tampered++
				refused(err, tc.differs)
			}
		}

		// In a real database: a revision whose signature is not of its key
		// makes no set, and a revision whose scope is gone is not left out of
		// the inventory in silence.
		must(clone("forged", "pristine", "SET session_replication_role = replica; UPDATE config_revisions SET signature = set_byte(signature, 0, get_byte(signature, 0) # 1) WHERE seq = 2"))
		conn := target.connect("forged", operator, target.password)
		_, err := backup.Create(ctx, filepath.Join(dir, "forged"), f.root, "drill fixture: no keys kept", backup.Database(conn, backupRole, target.tool("forged")), target.tool("forged"))
		conn.Close(ctx)
		refused(err, "the signature is not of key")
		must(clone("orphaned", "pristine", "SET session_replication_role = replica; DELETE FROM config_scopes"))
		_, err = target.inventory("orphaned", operator, target.password, backupRole)
		refused(err, "has no scope: the database is damaged")
	})

	// Every window of step 6 ended with the statements of the runbook.
	if can := canLogin(); can != "f" {
		t.Fatalf("the operator of the new cluster may log in after the drill (rolcanlogin %s)", can)
	}

	// ADR-026: what the operator's sessions did is in the log of each
	// server, and no password is. (The log of the source does hold the
	// database name it was asked for above: that is the server's doing.)
	for name, cl := range map[string]*cluster{"source": source, "target": target} {
		logs := cl.logs()
		statements := []string{"begin isolation level repeatable read read only", "SET LOCAL ROLE \"" + backupRole + "\"", "pg_export_snapshot()"}
		if cl == source {
			statements = append(statements, "SET TRANSACTION SNAPSHOT", "COPY public.users ")
		} else {
			// The application login has no setting of its own: its
			// statement is logged only because the server logs every one,
			// as a server kept for audit does. That is what the secrets
			// above are looked for against (6th review B-L7).
			statements = append(statements, "count(*) FILTER(WHERE tenant_id=$1)")
		}
		for _, statement := range statements {
			if !strings.Contains(logs, statement) {
				t.Fatalf("the log of the %s server lacks the statement %q", name, statement)
			}
		}
		for _, secret := range hide {
			if secret != inURI && strings.Contains(logs, secret) {
				t.Fatalf("a password or the value of the custom setting is in the log of the %s server", name)
			}
		}
	}
	manifest, err := os.Stat(filepath.Join(root, "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	archive, err := os.Stat(filepath.Join(root, "database.dump"))
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("restore drill: %d tenants, %d revisions and %d users sealed (manifest %d bytes, dump %d bytes), %d later user excluded, %d changes of the restored database refused, RPO upper bound %s, RTO %s",
		count(target, kept, "tenants"), count(target, kept, "config_revisions"), sealed, manifest.Size(), archive.Size(),
		count(source, original, "users")-sealed, tampered, incident.Sub(start), recoveredAt.Sub(incident))
}

// A fresh container is necessary: a new database in the source cluster
// would silently reuse roles, passwords and grants from the source. The
// container removes itself when it stops, and stops after twenty minutes
// whatever became of this process: the command it is created with says
// so, so there is no moment at which it runs without that. The cluster has
// nothing but what its image makes (the bootstrap superuser): the source is
// given its roles by provision, the new cluster by step 5 of the runbook.
// options are given to the server (the new cluster logs every statement).
func startCluster(t *testing.T, image, options string) *cluster {
	t.Helper()
	label := os.Getenv("AEOS_TEST_OWNER")
	if label == "" {
		label = "local"
	}
	admin := rand.Text()
	create := exec.CommandContext(ctx, "docker", "create", "--rm", "--label", "aeos.owner="+label, "-p", "127.0.0.1::5432", "-e", "POSTGRES_PASSWORD",
		"--entrypoint", "sh", image, "-c", "(sleep 1200; kill -INT 1) & exec docker-entrypoint.sh postgres "+options)
	create.Env = append(os.Environ(), "POSTGRES_PASSWORD="+admin)
	out, err := create.Output()
	if err != nil {
		t.Fatal(err)
	}
	c := &cluster{t: t, id: strings.TrimSpace(string(out)), password: rand.Text(), super: admin}
	if !regexp.MustCompile("^[0-9a-f]{64}$").MatchString(c.id) {
		t.Fatal("invalid container id")
	}
	t.Cleanup(func() {
		if out, err := exec.Command("docker", "rm", "-f", "-v", c.id).CombinedOutput(); err != nil && !bytes.Contains(out, []byte("No such container")) {
			t.Errorf("remove the container %s: %v", c.id, err)
		}
	})
	if err := exec.CommandContext(ctx, "docker", "start", c.id).Run(); err != nil {
		t.Fatal(err)
	}
	out, err = exec.CommandContext(ctx, "docker", "port", c.id, "5432/tcp").Output()
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.ParseUint(strings.TrimPrefix(strings.Split(string(out), "\n")[0], "127.0.0.1:"), 10, 16)
	if err != nil {
		t.Fatal(err)
	}
	c.port = uint16(port)
	for i := 0; ; i++ {
		if exec.CommandContext(ctx, "docker", "exec", c.id, "pg_isready", "-q", "-h", "127.0.0.1", "-U", "postgres").Run() == nil {
			break
		}
		if i == 60 {
			t.Fatal("the database did not start")
		}
		time.Sleep(time.Second)
	}
	c.admin = fmt.Sprintf("postgres://postgres:%s@127.0.0.1:%d/postgres?sslmode=disable", admin, port)
	return c
}

// provision gives the source cluster the roles of a backup: the role that
// cannot log in and reads every row, and the operator, a login whose
// statements are logged, whatever the session asks for. Passwords travel
// on standard input, in sessions of the superuser, which are not logged.
func (c *cluster) provision() {
	c.t.Helper()
	c.sql("postgres", fmt.Sprintf(`CREATE ROLE %[1]s NOLOGIN NOSUPERUSER BYPASSRLS; CREATE ROLE %[2]s LOGIN PASSWORD '%[3]s';
		GRANT %[1]s TO %[2]s; ALTER ROLE %[2]s SET log_statement = 'all';`, backupRole, operator, c.password))
}

// preflight is the check of RECOVERY.md step 5 before anything is written
// to the new cluster: which server answers, asked of the maintenance
// database while PGDATABASE names the database of the backup. The new
// cluster answers on its own address and port (the drill asks inside its
// container) and is not the source: the system identifiers differ.
func preflight(target, source *cluster, database string) (string, error) {
	said, err := target.step(database, "", whereAmI)
	if err != nil {
		return "", fmt.Errorf("RECOVERY.md step 5, which server answers: %v", err)
	}
	theirs, err := source.step(database, "", whereAmI)
	if err != nil {
		return "", fmt.Errorf("RECOVERY.md step 5, which server answers in the source: %v", err)
	}
	here, there := strings.Split(said, "|"), strings.Split(theirs, "|")
	if len(here) != 4 || len(there) != 4 || here[0] != "postgres" || here[1] != "127.0.0.1" || here[2] != "5432" || here[3] == there[3] {
		return "", fmt.Errorf("RECOVERY.md step 5: the new cluster says %q, the source %q", here, there)
	}
	return said + "\n(the same in the source cluster: system identifier " + there[3] + ")", nil
}

// exec runs a program of the image in the container, as the superuser of
// the cluster over its local socket, and returns what it printed.
func (c *cluster) exec(stdin io.Reader, args ...string) string {
	c.t.Helper()
	out, err := c.run(stdin, args...)
	if err != nil {
		c.t.Fatal(err)
	}
	return out
}

// run is exec for a goroutine that is not the test's: it reports. These
// sessions are the drill's, not the runbook's: they log no statement (some
// hold the values of settings the drill changes).
func (c *cluster) run(stdin io.Reader, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "docker", append([]string{"exec", "-i", "-u", "postgres", "-e", "PGOPTIONS=-c log_statement=none", c.id}, args...)...)
	cmd.Stdin = stdin
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		// Not the text: a statement that failed may hold a password.
		return "", fmt.Errorf("%s failed: %v (stderr bytes %d)", args[0], err, stderr.Len())
	}
	return strings.TrimSpace(string(out)), nil
}

func (c *cluster) sql(database, statements string) string {
	c.t.Helper()
	return c.exec(strings.NewReader(statements), "psql", "-XqAt", "-v", "ON_ERROR_STOP=1", "-d", database)
}

// step runs a command of RECOVERY.md step 5 in the container, as the
// administrator of the cluster runs it from a shell: over TCP, with the
// password in the environment, with PGDATABASE as step 2 left it and a
// service of the backup left as well (one that only names a server the
// container has not got: a command that follows it fails). Each shell
// begins with the session line of the runbook, as the administrator's one
// shell did, and works in /restore/dir. It returns what the command
// printed on standard output; of its standard error only the size (a
// statement that failed may hold a value of the dump).
func (c *cluster) step(database, dir, command string) (string, error) {
	cmd := exec.CommandContext(ctx, "docker", "exec", "-i", "-e", "PGHOST=127.0.0.1", "-e", "PGUSER=postgres", "-e", "PGPASSWORD", "-e", "PGDATABASE="+database,
		"-e", "PGSERVICE=drill_kept_from_the_backup", c.id, "sh", "-c", session+"\nmkdir -p /restore && cd /restore/"+dir+" && "+command)
	cmd.Env = append(os.Environ(), "PGPASSWORD="+c.super)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return strings.TrimSpace(string(out)), fmt.Errorf("%s failed: %v (stderr bytes %d)", strings.Fields(command)[0], err, stderr.Len())
	}
	return strings.TrimSpace(string(out)), nil
}

// root runs a script of the drill's own (not of the runbook) in the
// container as root, and returns what it printed.
func (c *cluster) root(script string) (string, error) {
	out, err := exec.CommandContext(ctx, "docker", "exec", c.id, "sh", "-c", script).Output()
	if err != nil {
		return "", fmt.Errorf("%s: %v", strings.Fields(script)[0], err)
	}
	return strings.TrimSpace(string(out)), nil
}

// put copies a file of the host into the container, readable by root alone.
func (c *cluster) put(from, to string) {
	c.t.Helper()
	f, err := os.Open(from)
	if err != nil {
		c.t.Fatal(err)
	}
	defer f.Close()
	c.copyIn(f, from, to)
}

// write is the administrator's editor: text, which may hold passwords,
// goes over standard input into a file of the container that root alone
// may read.
func (c *cluster) write(text, to string) {
	c.t.Helper()
	c.copyIn(strings.NewReader(text), "a text", to)
}

func (c *cluster) copyIn(from io.Reader, what, to string) {
	c.t.Helper()
	cmd := exec.CommandContext(ctx, "docker", "exec", "-i", c.id, "sh", "-c", `umask 077 && mkdir -p "$(dirname "$1")" && cat > "$1"`, "put", to)
	cmd.Stdin = from
	if out, err := cmd.CombinedOutput(); err != nil {
		c.t.Fatalf("copy %s into the container: %v\n%s", what, err, out)
	}
}

// held is a change to a table in a transaction that keeps the table
// locked against every reader.
type held struct{ writer, monitor *pgx.Conn }

func (c *cluster) lock(database, table, change string) *held {
	c.t.Helper()
	cfg, err := pgx.ParseConfig(c.admin)
	if err != nil {
		c.t.Fatal("invalid connection settings")
	}
	cfg.Database = database
	h := &held{}
	for _, conn := range []**pgx.Conn{&h.writer, &h.monitor} {
		if *conn, err = pgx.ConnectConfig(ctx, cfg); err != nil {
			c.t.Fatal("connect as the superuser of the cluster")
		}
	}
	for _, stmt := range []string{"BEGIN", "LOCK TABLE " + table + " IN ACCESS EXCLUSIVE MODE", change} {
		if _, err = h.writer.Exec(ctx, stmt); err != nil {
			c.t.Fatalf("%s: %v", stmt, err)
		}
	}
	return h
}

// commitWhenAwaited commits once a session of the operator waits for the
// lock: that session then has its snapshot and has not read the table.
// It is for another goroutine than the test's: it reports, and gives the
// lock up whatever happens. Activity is read on a second connection, as a
// transaction sees the activity of its own beginning.
func (h *held) commitWhenAwaited(stop <-chan struct{}) error {
	defer h.writer.Close(ctx)
	defer h.monitor.Close(ctx)
	for awaited := 0; awaited == 0; {
		select {
		case <-stop:
			return errors.New("the backup ended without waiting for the locked table")
		case <-time.After(100 * time.Millisecond):
		}
		err := h.monitor.QueryRow(ctx, "SELECT count(*) FROM pg_stat_activity WHERE wait_event_type = 'Lock' AND usename = $1", operator).Scan(&awaited)
		if err != nil {
			return err
		}
	}
	_, err := h.writer.Exec(ctx, "COMMIT")
	return err
}

func (c *cluster) logs() string {
	c.t.Helper()
	out, err := exec.CommandContext(ctx, "docker", "logs", c.id).CombinedOutput()
	if err != nil {
		c.t.Fatal(err)
	}
	return string(out)
}

func (c *cluster) connect(database, user, password string) *pgx.Conn {
	c.t.Helper()
	conn, err := c.open(database, user, password)
	if err != nil {
		c.t.Fatal(err)
	}
	return conn
}

func (c *cluster) open(database, user, password string) (*pgx.Conn, error) {
	cfg, err := pgx.ParseConfig(fmt.Sprintf("postgres://%s@127.0.0.1:%d/%s?sslmode=disable", user, c.port, database))
	if err != nil {
		return nil, errors.New("invalid connection settings")
	}
	cfg.Password = password
	conn, err := pgx.ConnectConfig(ctx, cfg)
	if err != nil {
		// Not the text: pgx repeats what it was given.
		return nil, fmt.Errorf("connect to %s as %s failed", database, user)
	}
	return conn, nil
}

// inventory is safe in a goroutine that is not the test's.
func (c *cluster) inventory(database, user, password, role string) (backup.Inventory, error) {
	conn, err := c.open(database, user, password)
	if err != nil {
		return backup.Inventory{}, err
	}
	defer conn.Close(ctx)
	return backup.Database(conn, role, nil)(ctx, nil)
}

// tool reaches pg_dump and pg_restore of the image. pg_dump logs in as
// the operator, with the password in the environment.
func (c *cluster) tool(database string) backup.Run {
	return func(ctx context.Context, stdin io.Reader, stdout io.Writer, name string, args ...string) error {
		cmd := exec.CommandContext(ctx, "docker", append([]string{"exec", "-i", "-e", "PGHOST=127.0.0.1", "-e", "PGUSER=" + operator, "-e", "PGPASSWORD", "-e", "PGDATABASE=" + database, c.id, name}, args...)...)
		cmd.Env = append(os.Environ(), "PGPASSWORD="+c.password)
		cmd.Stdin, cmd.Stdout = stdin, stdout
		return cmd.Run()
	}
}
