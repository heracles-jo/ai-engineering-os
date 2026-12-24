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
)

// blockedLock stands in for a database that never grants the advisory lock.
type blockedLock struct {
	pgx.Tx
	rolledBack bool
}

func (b *blockedLock) Begin(context.Context) (pgx.Tx, error) { return b, nil }
func (b *blockedLock) Rollback(context.Context) error {
	b.rolledBack = true
	return nil
}

func (b *blockedLock) Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	if strings.Contains(sql, "set_config") {
		return pgconn.CommandTag{}, nil
	}
	if _, bounded := ctx.Deadline(); !bounded || !strings.Contains(sql, "pg_advisory_xact_lock") {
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
					db := &blockedLock{}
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
