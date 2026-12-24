package tenant

import (
	"context"
	"errors"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/heracles-jo/ai-engineering-os/internal/authz"
)

// lockTx stands in for a database that blocks or grants the lock and stops at the next query.
type lockTx struct {
	pgx.Tx
	rolledBack         bool
	grant              bool
	begin, wait, after context.Context
}

func (b *lockTx) Begin(ctx context.Context) (pgx.Tx, error) {
	b.begin = ctx
	return b, nil
}
func (b *lockTx) Rollback(context.Context) error {
	b.rolledBack = true
	return nil
}

func (b *lockTx) Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	if strings.Contains(sql, "set_config") {
		return pgconn.CommandTag{}, nil
	}
	if !strings.Contains(sql, "pg_advisory_xact_lock") {
		return pgconn.CommandTag{}, errors.New("expected advisory lock")
	}
	b.wait = ctx
	if b.grant {
		return pgconn.CommandTag{}, nil
	}
	if _, bounded := ctx.Deadline(); !bounded {
		return pgconn.CommandTag{}, errors.New("expected a bounded advisory lock")
	}
	<-ctx.Done()
	return pgconn.CommandTag{}, errors.New("interrupted lock request")
}

func TestAdvisoryLockDeadline(t *testing.T) {
	for name, run := range map[string]func(context.Context, Beginner) error{
		"idempotency": func(ctx context.Context, db Beginner) error {
			m := Mutation{Method: "POST", Path: "/v1/tenants", Key: strings.Repeat("k", 16)}
			_, _, err := NewService(db, nil).CreateOrganization(ctx, Scope{}, m, "org")
			return err
		},
		"membership": func(ctx context.Context, db Beginner) error {
			return RemoveMember(ctx, db, Scope{}, nil, ID{})
		},
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				for _, limit := range []time.Duration{3 * time.Second, time.Second} {
					ctx := context.Background()
					if limit < 3*time.Second {
						var cancel context.CancelFunc
						ctx, cancel = context.WithTimeout(ctx, limit)
						defer cancel()
					}
					db := &lockTx{}
					start := time.Now()
					err := run(ctx, db)
					if !errors.Is(err, context.DeadlineExceeded) || !db.rolledBack || time.Since(start) != limit {
						t.Fatalf("expected rollback at %v with DeadlineExceeded, got %v after %v", limit, err, time.Since(start))
					}
				}
			})
		})
	}
}

type lockRow struct{ role bool }

var errAfterLock = errors.New("stop at the read after the lock")

func (r lockRow) Scan(dest ...any) error {
	if r.role {
		*dest[0].(*string) = authz.Owner
		return nil
	}
	return errAfterLock
}

func (b *lockTx) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	if strings.Contains(sql, "FROM memberships") {
		return lockRow{role: true}
	}
	b.after = ctx
	return lockRow{}
}

func TestKeyLockContext(t *testing.T) {
	m := Mutation{Method: "POST", Path: "/v1/projects", Key: strings.Repeat("k", 16)}
	for _, name := range []string{"createTenant", "createProject", "Idempotent"} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				for _, bounded := range []bool{false, true} {
					ctx := context.Background()
					if bounded {
						var cancel context.CancelFunc
						ctx, cancel = context.WithTimeout(ctx, time.Minute)
						defer cancel()
					}
					db := &lockTx{grant: true}
					svc := NewService(db, authz.RolePolicy{})
					var err error
					switch name {
					case "createTenant":
						req := m
						req.Path = "/v1/tenants"
						_, _, err = svc.CreateOrganization(ctx, Scope{}, req, "org")
					case "createProject":
						_, _, err = svc.CreateProject(ctx, Scope{}, m, "project", "")
					case "Idempotent":
						_, _, err = Idempotent(ctx, db, Scope{}, m, nil, func(pgx.Tx) (int, error) { return 0, nil })
					}
					if !errors.Is(err, errAfterLock) || db.wait == nil {
						t.Fatalf("expected lock and subsequent read, got %v", err)
					}
					want, limited := ctx.Deadline()
					if name != "Idempotent" {
						want, limited = time.Now().Add(3*time.Second), true
					}
					if got, ok := db.wait.Deadline(); ok != limited || !got.Equal(want) {
						t.Fatalf("lock deadline = %v, want %v", got, want)
					}
					if db.begin != ctx || db.after != ctx {
						t.Fatal("transaction and post-lock read must use the caller's context")
					}
				}
			})
		})
	}
}
