//go:build integration

package migrations

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"net/url"
	"os"
	"testing"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

// Up, down to zero and up again: a rollback must leave nothing behind.
func TestUpDownUp(t *testing.T) {
	ctx := context.Background()
	adminURL := os.Getenv("AEOS_TEST_DATABASE_URL")
	if adminURL == "" {
		t.Fatal("AEOS_TEST_DATABASE_URL is required; run `make test-integration`")
	}
	admin, err := sql.Open("pgx", adminURL)
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close()

	suffix := make([]byte, 6)
	if _, err := rand.Read(suffix); err != nil {
		t.Fatal(err)
	}
	name := "aeos_mig_" + hex.EncodeToString(suffix)
	if _, err := admin.ExecContext(ctx, "CREATE DATABASE "+name); err != nil {
		t.Fatalf("create database: %v", err)
	}
	u, err := url.Parse(adminURL)
	if err != nil {
		t.Fatal(err)
	}
	u.Path = "/" + name
	db, err := sql.Open("pgx", u.String())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	if err := Up(ctx, db); err != nil {
		t.Fatalf("up: %v", err)
	}
	provider, err := goose.NewProvider(goose.DialectPostgres, db, files)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := provider.DownTo(ctx, 0); err != nil {
		t.Fatalf("down: %v", err)
	}
	var tables, functions int
	if err := db.QueryRowContext(ctx, `
		SELECT (SELECT count(*) FROM pg_class
		         WHERE relnamespace = 'public'::regnamespace AND relkind = 'r' AND relname <> 'goose_db_version'),
		       (SELECT count(*) FROM pg_proc WHERE pronamespace = 'public'::regnamespace)`).
		Scan(&tables, &functions); err != nil {
		t.Fatal(err)
	}
	if tables != 0 || functions != 0 {
		t.Fatalf("after down: %d tables and %d functions left in public, want 0", tables, functions)
	}
	if err := Up(ctx, db); err != nil {
		t.Fatalf("second up: %v", err)
	}
}
