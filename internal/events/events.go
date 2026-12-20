// Package events records what changed in a tenant and serves it to the
// members who may know (ADR-019).
//
// An event is a notice, written in the transaction that makes the change
// it speaks of: it exists exactly when the change does. The database
// numbers the events of a tenant in the order they commit, without a gap,
// and keeps the newest ones. A reader holds the number of the last event
// it saw and asks for what came after.
//
// Events carry references and counts. They carry no content of a
// configuration, no path and no secret: whoever is told of an event reads
// the thing itself through the API, under that API's rules.
package events

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

// The types of event written so far. Each is in the enum of
// api/events/event.schema.json.
const (
	WorkerEnrolled         = "worker.enrolled"
	WorkerRevoked          = "worker.revoked"
	WorkerConnected        = "worker.connected"
	WorkerDisconnected     = "worker.disconnected"
	ConfigPublished        = "config.published"
	ConfigApplied          = "config.applied"
	ConfigApplyFailed      = "config.apply_failed"
	ConfigConflict         = "config.conflict"
	ConfigConflictResolved = "config.conflict_resolved"
)

// Types lists the types Emit accepts.
func Types() []string {
	return []string{
		WorkerEnrolled, WorkerRevoked, WorkerConnected, WorkerDisconnected,
		ConfigPublished, ConfigApplied, ConfigApplyFailed, ConfigConflict, ConfigConflictResolved,
	}
}

// SchemaVersion is the version of the envelope (event.schema.json).
const SchemaVersion = 1

// MaxDataBytes bounds the data of one event, as compact JSON. The bound of
// the database is wider (migration 00010): it measures jsonb as text, which
// is longer than the compact form. Ids, counts and short words, which is
// what events carry, pass there when they pass here; data that the database
// spells much longer (a number written with a large exponent) is refused
// there, and the transaction with it.
const MaxDataBytes = 2048

const (
	audienceMembers         = "members"
	audienceUser            = "user"
	audienceUserAndManagers = "user_and_managers"
)

// Audience says who is told of an event.
type Audience struct {
	kind string
	user tenant.ID
}

// ToMembers addresses every member of the tenant.
func ToMembers() Audience { return Audience{kind: audienceMembers} }

// ToUser addresses one member and nobody else, whatever their role: what
// happens in a member's own configuration scope is that member's.
func ToUser(id tenant.ID) Audience { return Audience{kind: audienceUser, user: id} }

// ToUserAndManagers addresses one member and the members whose role
// manages the Workers of the tenant: the people who see a Worker in the
// list of Workers.
func ToUserAndManagers(id tenant.ID) Audience {
	return Audience{kind: audienceUserAndManagers, user: id}
}

// Event is what a change says about itself.
type Event struct {
	Type string
	// AggregateID names what the event is about: Worker(id) or
	// ConfigScope(id).
	AggregateID string
	Audience    Audience
	// Data holds references and counts. It must not hold content, a path
	// or a secret.
	Data map[string]any
}

// Worker is the aggregate id of a Worker.
func Worker(id tenant.ID) string { return "worker:" + tenant.FormatID(id) }

// ConfigScope is the aggregate id of a configuration scope.
func ConfigScope(id tenant.ID) string { return "config_scope:" + tenant.FormatID(id) }

type traceKey struct{}

// WithTraceID returns a context whose events carry id as their trace id.
func WithTraceID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, traceKey{}, id)
}

// Emit writes e for tenantID in tx, the transaction of the change e speaks
// of. The database decides whether tx may: a member in the scope of the
// tenant, or the certificate of the Worker that connected or disconnected
// (migration 00010).
//
// Emit takes the lock of the tenant's stream until tx ends. A transaction
// takes no lock on a row after it: what follows an Emit only reads, or
// writes a row no other transaction waits for (ADR-019 decision 2), so
// that two transactions never wait for each other with this lock held.
func Emit(ctx context.Context, tx pgx.Tx, tenantID tenant.ID, e Event) error {
	if !known(e.Type) {
		return fmt.Errorf("events: unknown type %q", e.Type)
	}
	if e.Audience.kind == "" || (e.Audience.kind == audienceMembers) != (e.Audience.user == tenant.ID{}) {
		return errors.New("events: the event has no audience")
	}
	data := e.Data
	if data == nil {
		data = map[string]any{}
	}
	raw, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("events: encode data: %w", err)
	}
	if len(raw) > MaxDataBytes {
		return fmt.Errorf("events: the data of a %s event is %d bytes, more than %d", e.Type, len(raw), MaxDataBytes)
	}
	var user any
	if e.Audience.user != (tenant.ID{}) {
		user = e.Audience.user
	}
	traceID, _ := ctx.Value(traceKey{}).(string)
	if _, err := tx.Exec(ctx,
		`INSERT INTO events (tenant_id, type, aggregate_id, audience, audience_user_id, trace_id, data)
		 VALUES ($1, $2, $3, $4, $5, $6, $7::jsonb)`,
		tenantID, e.Type, e.AggregateID, e.Audience.kind, user, traceID, string(raw)); err != nil {
		return fmt.Errorf("events: record %s: %w", e.Type, err)
	}
	return nil
}

func known(t string) bool {
	for _, k := range Types() {
		if k == t {
			return true
		}
	}
	return false
}

// Stored is an event as the database holds it.
type Stored struct {
	Seq         int64
	ID          tenant.ID
	TenantID    tenant.ID
	Type        string
	AggregateID string
	TraceID     string
	OccurredAt  time.Time
	Data        json.RawMessage
}

// envelope is the event envelope of api/events/event.schema.json.
type envelope struct {
	EventID       string          `json:"eventId"`
	TenantID      string          `json:"tenantId"`
	Type          string          `json:"type"`
	SchemaVersion int             `json:"schemaVersion"`
	AggregateID   string          `json:"aggregateId"`
	Sequence      int64           `json:"sequence"`
	OccurredAt    time.Time       `json:"occurredAt"`
	TraceID       string          `json:"traceId"`
	Data          json.RawMessage `json:"data"`
}

// Envelope renders the event as the contract's envelope, on one line.
func (s Stored) Envelope() ([]byte, error) {
	return json.Marshal(envelope{
		EventID: tenant.FormatID(s.ID), TenantID: tenant.FormatID(s.TenantID), Type: s.Type,
		SchemaVersion: SchemaVersion, AggregateID: s.AggregateID, Sequence: s.Seq,
		OccurredAt: s.OccurredAt.UTC(), TraceID: s.TraceID, Data: s.Data,
	})
}

// Position is where the stream of a tenant stands.
type Position struct {
	// Epoch names the run of numbers Head and Floor are of: one name for
	// every tenant of the database. It changes when the numbers cannot be
	// trusted to go on from where a reader left them (migration 00010): a
	// number of another run says nothing about this one.
	Epoch tenant.ID
	// Head is the number of the newest event. Zero: there was none yet.
	Head int64
	// Floor is the highest number that is no longer kept. A reader whose
	// last event is below it has missed events that cannot be replayed.
	Floor int64
}

// MaxRead bounds how many events one Read returns.
const MaxRead = 500

// Store reads events. db must be a connection pool of the application
// role.
type Store struct {
	db tenant.Beginner
}

// NewStore returns a Store on db.
func NewStore(db tenant.Beginner) *Store { return &Store{db: db} }

// Read returns the events of the tenant of scope numbered above after, in
// order, that the member of scope may be told of, at most limit of them,
// and where the stream stood when they were read. managers says the
// member's role manages the Workers of the tenant; the caller decides it
// from the role, as for the list of Workers.
//
// The events and the position come from one statement, so they are of one
// moment: no event numbered Head or lower is missing from the answer
// except those beyond limit, those at or below Floor and those addressed
// to someone else. Events addressed to someone else are why the numbers a
// reader sees have gaps; a reader that got fewer than limit events has
// seen everything up to Head.
func (s *Store) Read(ctx context.Context, scope tenant.Scope, managers bool, after int64, limit int) ([]Stored, Position, error) {
	if after < 0 || limit < 1 || limit > MaxRead {
		return nil, Position{}, errors.New("events: read: bad range")
	}
	var out []Stored
	var pos Position
	err := tenant.InScope(ctx, s.db, scope, func(tx pgx.Tx) error {
		out, pos = nil, Position{}
		rows, err := tx.Query(ctx,
			`SELECT p.id, COALESCE(s.last_seq, 0), COALESCE(s.floor_seq, 0),
			        e.seq, e.id, e.type, e.aggregate_id, e.trace_id, e.occurred_at, e.data
			 FROM event_epoch p
			 LEFT JOIN event_streams s ON s.tenant_id = $1
			 LEFT JOIN events e ON e.tenant_id = s.tenant_id AND e.seq > $2 AND e.seq <= s.last_seq
			   AND (e.audience = 'members' OR e.audience_user_id = $3 OR (e.audience = 'user_and_managers' AND $4))
			 ORDER BY e.seq LIMIT $5`,
			scope.TenantID, after, scope.UserID, managers, limit)
		if err != nil {
			return fmt.Errorf("events: read: %w", err)
		}
		defer rows.Close()
		named := false
		for rows.Next() {
			named = true
			var seq *int64
			var id *tenant.ID
			var typ, aggregate, trace *string
			var at *time.Time
			var data []byte
			if err := rows.Scan(&pos.Epoch, &pos.Head, &pos.Floor, &seq, &id, &typ, &aggregate, &trace, &at, &data); err != nil {
				return fmt.Errorf("events: read: %w", err)
			}
			if seq == nil {
				continue // the stream has nothing for this reader after `after`
			}
			out = append(out, Stored{
				Seq: *seq, ID: *id, TenantID: scope.TenantID, Type: *typ, AggregateID: *aggregate,
				TraceID: *trace, OccurredAt: *at, Data: json.RawMessage(data),
			})
		}
		if err := rows.Err(); err != nil {
			return err
		}
		if !named {
			return errNoEpoch
		}
		return nil
	})
	if err != nil {
		return nil, Position{}, err
	}
	return out, pos, nil
}

// errNoEpoch: the run of numbers has no name (the row of migration 00010 is
// gone). No place can be told then, so nothing is.
var errNoEpoch = errors.New("events: the run of event numbers has no name")

// Position returns where the stream of the tenant of scope stands. A
// tenant that never had an event stands at zero of the run.
func (s *Store) Position(ctx context.Context, scope tenant.Scope) (Position, error) {
	var pos Position
	err := tenant.InScope(ctx, s.db, scope, func(tx pgx.Tx) error {
		pos = Position{}
		err := tx.QueryRow(ctx,
			`SELECT p.id, COALESCE(s.last_seq, 0), COALESCE(s.floor_seq, 0)
			 FROM event_epoch p LEFT JOIN event_streams s ON s.tenant_id = $1`, scope.TenantID).
			Scan(&pos.Epoch, &pos.Head, &pos.Floor)
		if errors.Is(err, pgx.ErrNoRows) {
			return errNoEpoch
		}
		return err
	})
	if err != nil {
		return Position{}, fmt.Errorf("events: position: %w", err)
	}
	return pos, nil
}
