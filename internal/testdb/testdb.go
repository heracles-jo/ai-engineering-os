//go:build integration

// Package testdb provisions a throwaway database with the role layout a
// deployment must use (ADR-006): a superuser only creates roles and the
// database, a non-superuser owner runs migrations, and the application
// connects as a separate login role in aeos_app. Test use only.
package testdb

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"net/url"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/heracles-jo/ai-engineering-os/db/migrations"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

// DB is one migrated database with its two connection pools.
type DB struct {
	App   *pgxpool.Pool // application login role: not owner, not superuser, no BYPASSRLS
	Owner *pgxpool.Pool // migration owner role: owns the tables
}

// New creates a fresh database for t. Each call is isolated from every other,
// so a test that creates the first identity does not affect the next one.
func New(t testing.TB) *DB {
	t.Helper()
	return NewContext(t, t.Context())
}

// NewContext limits all provisioning steps to the caller's remaining
// budget, including role creation and migrations.
func NewContext(t testing.TB, parent context.Context) *DB {
	t.Helper()
	ctx, cancel := setupContext(t, parent)
	defer cancel()
	if err := ctx.Err(); err != nil {
		t.Fatalf("before database setup: %v", err)
	}
	adminURL := os.Getenv("AEOS_TEST_DATABASE_URL")
	if adminURL == "" {
		t.Fatal("AEOS_TEST_DATABASE_URL is required; run `make test-integration`")
	}

	suffix := randHex(t, 6)
	database := "aeos_it_" + suffix
	owner, ownerPassword := "aeos_migrator_"+suffix, randHex(t, 16)
	app, appPassword := "aeos_app_login_"+suffix, randHex(t, 16)

	admin, err := pgx.Connect(ctx, adminURL)
	if err != nil {
		t.Fatalf("connect admin: %v", err)
	}
	defer admin.Close(ctx)
	mustExec(ctx, t, admin, fmt.Sprintf(`CREATE ROLE %s LOGIN CREATEROLE PASSWORD '%s'`, owner, ownerPassword))
	mustExec(ctx, t, admin, fmt.Sprintf(`CREATE DATABASE %s OWNER %s`, database, owner))

	ownerURL := withCredentials(t, adminURL, owner, ownerPassword, database)
	migrationDB, err := sql.Open("pgx", ownerURL)
	if err != nil {
		t.Fatalf("open owner: %v", err)
	}
	err = migrations.Up(ctx, migrationDB)
	migrationDB.Close()
	if err != nil {
		t.Fatalf("migrate: %v", err)
	}
	mustExec(ctx, t, admin, fmt.Sprintf(`CREATE ROLE %s LOGIN PASSWORD '%s' IN ROLE aeos_app`, app, appPassword))

	db := &DB{}
	if db.App, err = pgxpool.New(ctx, withCredentials(t, adminURL, app, appPassword, database)); err != nil {
		t.Fatalf("app pool: %v", err)
	}
	t.Cleanup(db.App.Close)
	if db.Owner, err = pgxpool.New(ctx, ownerURL); err != nil {
		t.Fatalf("owner pool: %v", err)
	}
	t.Cleanup(db.Owner.Close)
	if err := db.App.Ping(ctx); err != nil {
		t.Fatalf("ping as application role: %v", err)
	}
	return db
}

// AddLocalUser creates a second local identity that signs in with the same
// passphrase as the user like. The product creates exactly one identity
// (ADR-010), so tests that need two people seed the second one here; it then
// signs in through the real sign-in path.
func AddLocalUser(t testing.TB, db *DB, loginName, displayName string, like tenant.ID) tenant.Scope {
	t.Helper()
	ctx := context.Background()
	scope, err := tenant.EnsurePersonalTenant(ctx, db.App, "local:"+loginName, displayName)
	if err != nil {
		t.Fatalf("add local user %s: %v", loginName, err)
	}
	var verifier string
	err = tenant.InScope(ctx, db.App, tenant.Scope{UserID: like}, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT passphrase_hash FROM local_credentials WHERE user_id = $1`, like).Scan(&verifier)
	})
	if err != nil {
		t.Fatalf("read the verifier to copy: %v", err)
	}
	err = tenant.InScope(ctx, db.App, scope, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO local_credentials (user_id, passphrase_hash) VALUES ($1, $2)`, scope.UserID, verifier)
		return err
	})
	if err != nil {
		t.Fatalf("add local credential for %s: %v", loginName, err)
	}
	return scope
}

func mustExec(ctx context.Context, t testing.TB, conn *pgx.Conn, stmt string) {
	t.Helper()
	if _, err := conn.Exec(ctx, stmt); err != nil {
		t.Fatalf("provision database: %v", err)
	}
}

func withCredentials(t testing.TB, rawURL, user, password, database string) string {
	t.Helper()
	u, err := url.Parse(rawURL)
	if err != nil {
		t.Fatal("parse AEOS_TEST_DATABASE_URL")
	}
	u.User = url.UserPassword(user, password)
	u.Path = "/" + database
	return u.String()
}

func randHex(t testing.TB, n int) string {
	t.Helper()
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		t.Fatal(err)
	}
	return hex.EncodeToString(b)
}
