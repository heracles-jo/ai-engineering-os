// Package eventstest checks events against the contract in tests.
package eventstest

import (
	"bytes"
	"context"
	"fmt"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

// AllRows runs fn as the owner of the event tables with the setting under
// which the owner's policies hold (migration 00010): the one way to see
// the events of every tenant and every audience at once. A test uses it to
// count what was written. owner must be a pool of the role that owns the
// tables.
func AllRows(ctx context.Context, owner *pgxpool.Pool, fn func(tx pgx.Tx) error) error {
	return pgx.BeginFunc(ctx, owner, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT set_config('app.events_assign', 'on', true)`); err != nil {
			return err
		}
		return fn(tx)
	})
}

// RenewEpoch gives the run of event numbers another name, with the
// statement docs/runbooks/RECOVERY.md says to run after a restore. owner
// must be a pool of the role that owns the tables.
func RenewEpoch(ctx context.Context, owner *pgxpool.Pool) error {
	return AllRows(ctx, owner, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE event_epoch SET id = gen_random_uuid()`)
		if err == nil && tag.RowsAffected() != 1 {
			err = fmt.Errorf("the run of numbers was renamed in %d rows, want 1", tag.RowsAffected())
		}
		return err
	})
}

// HoldStream takes the lock of the stream of events of tenantID, as a
// transaction that has written an event and has not committed holds it,
// and returns the function that lets it go. Until then every transaction
// that writes an event of the tenant waits where it writes it: a test
// uses that to stop two of them at a known place. The tenant must have
// had an event. owner must be a pool of the role that owns the tables.
func HoldStream(t testing.TB, owner *pgxpool.Pool, tenantID [16]byte) (release func()) {
	t.Helper()
	ctx := context.Background()
	tx, err := owner.Begin(ctx)
	if err != nil {
		t.Fatalf("hold the stream: %v", err)
	}
	var held bool
	if _, err = tx.Exec(ctx, `SELECT set_config('app.events_assign', 'on', true)`); err == nil {
		err = tx.QueryRow(ctx, `SELECT true FROM event_streams WHERE tenant_id = $1 FOR UPDATE`, tenantID).Scan(&held)
	}
	if err != nil {
		_ = tx.Rollback(ctx)
		t.Fatalf("hold the stream: %v", err)
	}
	var let sync.Once
	release = func() { let.Do(func() { _ = tx.Rollback(ctx) }) }
	t.Cleanup(release)
	return release
}

// Waiting returns once n transactions of this database wait for a lock.
func Waiting(t testing.TB, db *pgxpool.Pool, n int) {
	t.Helper()
	ctx := context.Background()
	deadline := time.Now().Add(10 * time.Second)
	for {
		var waiting int
		if err := db.QueryRow(ctx,
			`SELECT count(DISTINCT l.pid) FROM pg_locks l JOIN pg_stat_activity a ON a.pid = l.pid
			 WHERE NOT l.granted AND a.datname = current_database()`).Scan(&waiting); err != nil {
			t.Fatalf("count the waiting transactions: %v", err)
		}
		if waiting >= n {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("%d transactions wait for a lock, want %d", waiting, n)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

var (
	once   sync.Once
	schema *jsonschema.Schema
	failed error
)

// SchemaPath is the path of api/events/event.schema.json, wherever the
// test runs.
func SchemaPath() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..", "..", "api", "events", "event.schema.json")
}

// Valid fails the test unless envelope is an event of the contract: a
// complete envelope, of a known type, with the data that type always has.
func Valid(t testing.TB, envelope []byte) {
	t.Helper()
	once.Do(func() {
		compiler := jsonschema.NewCompiler()
		compiler.AssertFormat()
		schema, failed = compiler.Compile(SchemaPath())
	})
	if failed != nil {
		t.Fatalf("the event schema does not compile: %v", failed)
	}
	instance, err := jsonschema.UnmarshalJSON(bytes.NewReader(envelope))
	if err != nil {
		t.Fatalf("an event is not JSON: %v\n%s", err, envelope)
	}
	if err := schema.Validate(instance); err != nil {
		t.Errorf("an event does not match the contract: %v\n%s", err, envelope)
	}
}
