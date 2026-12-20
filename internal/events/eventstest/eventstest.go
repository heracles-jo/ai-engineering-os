// Package eventstest checks events against the contract in tests.
package eventstest

import (
	"bytes"
	"context"
	"path/filepath"
	"runtime"
	"sync"
	"testing"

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
