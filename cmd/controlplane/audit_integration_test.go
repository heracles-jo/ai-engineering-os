//go:build integration

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/heracles-jo/ai-engineering-os/internal/audit"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
	"github.com/heracles-jo/ai-engineering-os/internal/testdb"
)

// The test binary started with this set is the command itself: main() with
// the arguments it was given. That is how a test sees what an operator's
// script sees, the status the process ends with.
const envRunMain = "AEOS_TEST_RUN_MAIN"

func TestMain(m *testing.M) {
	if os.Getenv(envRunMain) == "1" {
		main()
		return
	}
	os.Exit(m.Run())
}

// command runs the control plane's command line in a process of its own.
func command(t *testing.T, ownerURL string, args ...string) (stdout, stderr string, status int) {
	t.Helper()
	cmd := exec.Command(os.Args[0], args...)
	cmd.Env = append(os.Environ(), envRunMain+"=1", envOwnerDatabaseURL+"="+ownerURL)
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	err := cmd.Run()
	var exit *exec.ExitError
	switch {
	case err == nil:
	case errors.As(err, &exit):
		status = exit.ExitCode()
	default:
		t.Fatalf("%v: %v", args, err)
	}
	return out.String(), errOut.String(), status
}

// AT-019, ADR-024: what the operator runs. A chain that verifies ends with
// 0 and a checkpoint; one that was changed ends with 3 and writes nothing
// to standard output; a check that could not be done ends with 1.
func TestAuditCommandOnARealDatabase(t *testing.T) {
	ctx := context.Background()
	db := testdb.New(t)
	ownerURL := db.Owner.Config().ConnString()
	alice, err := tenant.EnsurePersonalTenant(ctx, db.App, "alice", "Alice")
	if err != nil {
		t.Fatal(err)
	}
	bob, err := tenant.EnsurePersonalTenant(ctx, db.App, "bob", "Bob")
	if err != nil {
		t.Fatal(err)
	}
	for i := range 3 {
		err := tenant.InScope(ctx, db.App, alice, func(tx pgx.Tx) error {
			return tenant.Audit(ctx, tx, alice, "audit.test", fmt.Sprintf("private-fixture:%d", i))
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	id, other := tenant.FormatID(alice.TenantID), tenant.FormatID(bob.TenantID)
	want, err := audit.Export(ctx, db.Owner, alice.TenantID, nil)
	if err != nil || want.Count != 4 {
		t.Fatalf("the chain before: %+v %v", want, err)
	}

	// verify: the checkpoint and nothing else.
	stdout, stderr, status := command(t, ownerURL, "audit", "verify", "--tenant", id)
	var got audit.Checkpoint
	if err := json.Unmarshal([]byte(stdout), &got); err != nil || status != 0 || stderr != "" || got != want || got.Tenant != id {
		t.Fatalf("verify: status %d, %q, %q", status, stdout, stderr)
	}
	// export: a line for each record, numbered from 1, then the checkpoint.
	// The runbook's check of a kept checkpoint reads these lines.
	stdout, stderr, status = command(t, ownerURL, "audit", "export", "--tenant", id)
	lines := strings.Split(strings.TrimSuffix(stdout, "\n"), "\n")
	if status != 0 || stderr != "" || len(lines) != 5 || strings.Contains(stdout, "private-fixture") || strings.Contains(stdout, "audit.test") {
		t.Fatalf("export: status %d, %q, %q", status, stdout, stderr)
	}
	for i, line := range lines[:4] {
		if !strings.HasPrefix(line, fmt.Sprintf(`{"sequence":%d,"rowHash":"`, i+1)) {
			t.Errorf("line %d of the export: %s", i+1, line)
		}
	}
	if !strings.HasSuffix(lines[3], `"digest":"`+want.Head+`"}`) || lines[4] != strings.TrimSuffix(mustJSON(t, want), "\n") {
		t.Errorf("the export does not end with the head and the checkpoint:\n%s", stdout)
	}

	// A check that could not be done is not a chain that does not verify.
	for what, tt := range map[string]struct {
		url  string
		args []string
		say  string
	}{
		"a tenant that is not there": {ownerURL, []string{"audit", "verify", "--tenant", "0190a1b2-0000-7000-8000-0000000000ff"}, "audit unavailable"},
		"the application role":       {db.App.Config().ConnString(), []string{"audit", "verify", "--tenant", id}, "audit unavailable"},
		"no database":                {"postgres://nobody@127.0.0.1:1/none?sslmode=disable&connect_timeout=2", []string{"audit", "export", "--tenant", id}, "cannot connect"},
		"no tenant":                  {ownerURL, []string{"audit", "verify"}, "canonical --tenant UUID"},
	} {
		stdout, stderr, status := command(t, tt.url, tt.args...)
		if status != exitFailed || stdout != "" || !strings.Contains(stderr, tt.say) || strings.Contains(stderr, "verification failed") {
			t.Errorf("%s: status %d, %q, %q; want %d and %q", what, status, stdout, stderr, exitFailed, tt.say)
		}
		if strings.Contains(stderr, "postgres://") || strings.Contains(stderr, "password") {
			t.Errorf("%s: the message repeats the connection: %q", what, stderr)
		}
	}

	// Someone with the owner's role changes one record.
	err = tenant.InScope(ctx, db.Owner, alice, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "CREATE POLICY test_damage ON audit_log FOR UPDATE TO CURRENT_USER USING (true)"); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `UPDATE audit_log SET target='altered' WHERE tenant_id=$1 AND target='private-fixture:1'`, alice.TenantID)
		if err == nil && tag.RowsAffected() != 1 {
			err = errors.New("no record was changed")
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, sub := range []string{"verify", "export"} {
		stdout, stderr, status := command(t, ownerURL, "audit", sub, "--tenant", id)
		if status != exitIntegrity || stdout != "" || !strings.Contains(stderr, "chain verification failed") {
			t.Errorf("%s of a changed chain: status %d, %q, %q; want %d and nothing on standard output", sub, status, stdout, stderr, exitIntegrity)
		}
	}
	// Another tenant's chain is not touched by it.
	if stdout, stderr, status := command(t, ownerURL, "audit", "verify", "--tenant", other); status != 0 || !strings.Contains(stdout, `"count":1`) {
		t.Errorf("verify of another tenant: status %d, %q, %q", status, stdout, stderr)
	}
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}
