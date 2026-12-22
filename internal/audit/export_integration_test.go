//go:build integration

package audit

import (
	"bytes"
	"context"
	"errors"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/heracles-jo/ai-engineering-os/db/migrations"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
	"github.com/heracles-jo/ai-engineering-os/internal/testdb"
)

func TestAuditChain(t *testing.T) {
	ctx := context.Background()
	db := testdb.New(t)
	alice, err := tenant.EnsurePersonalTenant(ctx, db.App, "alice", "Alice")
	if err != nil {
		t.Fatal(err)
	}
	bob, err := tenant.EnsurePersonalTenant(ctx, db.App, "bob", "Bob")
	if err != nil {
		t.Fatal(err)
	}
	before, err := Export(ctx, db.Owner, alice.TenantID, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = Export(ctx, db.App, alice.TenantID, nil); err == nil {
		t.Fatal("app exported audit")
	}
	add := func() error {
		return tenant.InScope(ctx, db.App, alice, func(tx pgx.Tx) error {
			return tenant.Audit(ctx, tx, alice, "audit.test", "private-fixture")
		})
	}
	done := make(chan error, 4)
	for range 4 {
		go func() { done <- add() }()
	}
	for range 4 {
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
	var out bytes.Buffer
	cp, err := Export(ctx, db.Owner, alice.TenantID, &out)
	if err != nil || cp.Count != before.Count+4 || cp.Head == before.Head || bytes.Contains(out.Bytes(), []byte("private-fixture")) || int64(bytes.Count(out.Bytes(), []byte("\n"))) != cp.Count+1 {
		t.Fatalf("export: %+v %v", cp, err)
	}
	// The test owner simulates corruption in this throwaway database.
	err = tenant.InScope(ctx, db.Owner, alice, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "CREATE POLICY simulate_damage ON audit_log FOR UPDATE TO CURRENT_USER USING(true)"); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, "UPDATE audit_log SET target='altered' WHERE tenant_id=$1", alice.TenantID)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if _, err = Export(ctx, db.Owner, alice.TenantID, &out); !errors.Is(err, ErrIntegrity) || out.Len() != 0 {
		t.Fatalf("corruption: %v", err)
	}
	if _, err = Export(ctx, db.Owner, bob.TenantID, nil); err != nil {
		t.Fatal(err)
	}
}

// Reproduce an upgrade of a populated database with the non-superuser
// migration owner. No data is copied from an installation.
func TestAuditBackfill(t *testing.T) {
	ctx := context.Background()
	db := testdb.New(t)
	sqlDB := stdlib.OpenDB(*db.Owner.Config().ConnConfig)
	defer sqlDB.Close()
	provider, err := goose.NewProvider(goose.DialectPostgres, sqlDB, os.DirFS("../../db/migrations"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = provider.DownTo(ctx, 10); err != nil {
		t.Fatal(err)
	}
	alice, err := tenant.EnsurePersonalTenant(ctx, db.App, "old", "Old")
	if err != nil {
		t.Fatal(err)
	}
	err = tenant.InScope(ctx, db.App, alice, func(tx pgx.Tx) error {
		return tenant.Audit(ctx, tx, alice, "before.upgrade", "기존 기록")
	})
	if err != nil {
		t.Fatal(err)
	}
	if err = migrations.Up(ctx, sqlDB); err != nil {
		t.Fatal(err)
	}
	before, err := Export(ctx, db.Owner, alice.TenantID, nil)
	if err != nil || before.Count != 2 {
		t.Fatalf("backfill: %+v %v", before, err)
	}
	var visible int
	if err := db.Owner.QueryRow(ctx, "SELECT count(*) FROM audit_log").Scan(&visible); err != nil || visible != 0 {
		t.Fatalf("unscoped owner read %d: %v", visible, err)
	}
	err = tenant.InScope(ctx, db.App, alice, func(tx pgx.Tx) error {
		return tenant.Audit(ctx, tx, alice, "after.upgrade", "새 기록")
	})
	if err != nil {
		t.Fatal(err)
	}
	after, err := Export(ctx, db.Owner, alice.TenantID, nil)
	if err != nil || after.Count != 3 {
		t.Fatalf("append: %+v %v", after, err)
	}
}
