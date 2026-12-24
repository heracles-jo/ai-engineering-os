//go:build integration && unix

package main

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"testing"

	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
	"github.com/heracles-jo/ai-engineering-os/internal/testdb"
)

// Accept the first record, then fail the next write, like a full disk.
type fullDisk struct {
	first  bytes.Buffer
	failed bool
}

func (d *fullDisk) Write(b []byte) (int, error) {
	if d.first.Len() == 0 {
		return d.first.Write(b)
	}
	d.failed = true
	return 0, syscall.ENOSPC
}

func TestAuditExportOutputFailures(t *testing.T) {
	db := testdb.New(t)
	scope, err := tenant.EnsurePersonalTenant(t.Context(), db.App, "alice", "Alice")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv(envOwnerDatabaseURL, db.Owner.Config().ConnString())
	args := []string{"audit", "export", "--tenant", tenant.FormatID(scope.TenantID)}
	t.Run("full disk", func(t *testing.T) {
		var disk fullDisk
		root := newRootCmd()
		root.SetArgs(args)
		root.SetOut(&disk)
		var stderr bytes.Buffer
		root.SetErr(&stderr)
		status := exitCode(root.ExecuteContext(t.Context()))
		if status != 1 || !disk.failed || !strings.HasPrefix(disk.first.String(), `{"sequence":1,`) || strings.Contains(disk.first.String(), `"head"`) {
			t.Fatalf("partial export: status %d, failed write %t, output %q", status, disk.failed, disk.first.String())
		}
	})
	t.Run("closed pipe", func(t *testing.T) {
		r, w, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		defer w.Close()
		if err := r.Close(); err != nil {
			t.Fatal(err)
		}
		// Close the only reader before starting main, so even a one-line
		// write encounters the broken pipe, regardless of buffer capacity.
		cmd := exec.CommandContext(t.Context(), os.Args[0], args...)
		cmd.Env = append(os.Environ(), envRunMain+"=1")
		cmd.Stdout = w
		err = cmd.Run()
		var exit *exec.ExitError
		if !errors.As(err, &exit) || exit.Sys().(syscall.WaitStatus).Signal() != syscall.SIGPIPE {
			t.Fatalf("closed pipe: %v, want SIGPIPE", err)
		}
	})
}
