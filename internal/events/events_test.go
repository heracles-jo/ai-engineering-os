package events

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/santhosh-tekuri/jsonschema/v6"

	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

const schemaPath = "../../api/events/event.schema.json"

// sample is data each type may carry (ADR-019, decision 9).
func sample(kind string) string {
	const id = `"0190a1b2-0000-7000-8000-000000000001"`
	switch kind {
	case ConfigPublished:
		return `{"scopeId":` + id + `,"scopeKind":"user","revisionId":` + id + `,"seq":3,"restoresSeq":1,"workerId":` + id + `}`
	case ConfigApplied:
		return `{"workerId":` + id + `,"scopeId":` + id + `,"revisionId":""}`
	case ConfigApplyFailed:
		return `{"workerId":` + id + `,"scopeId":` + id + `,"revisionId":` + id + `}`
	case ConfigConflict, ConfigConflictResolved:
		return `{"workerId":` + id + `,"scopeId":` + id + `,"conflicts":0}`
	default:
		return `{"workerId":` + id + `}`
	}
}

// What this package may emit is what the contract names: a type that is
// not in the schema's enum would reach a client as an envelope it must
// refuse.
func TestEveryTypeIsInTheContract(t *testing.T) {
	raw, err := os.ReadFile(schemaPath)
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Properties struct {
			Type struct {
				Enum []string `json:"enum"`
			} `json:"type"`
		} `json:"properties"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	declared := map[string]bool{}
	for _, name := range doc.Properties.Type.Enum {
		declared[name] = true
	}
	seen := map[string]bool{}
	for _, name := range Types() {
		if !declared[name] {
			t.Errorf("%s is emitted but is not in %s", name, schemaPath)
		}
		if seen[name] {
			t.Errorf("%s is listed twice", name)
		}
		seen[name] = true
		// The database holds the same rule on the name (migration 00010).
		kind, what, ok := strings.Cut(name, ".")
		if !ok || kind == "" || what == "" || len(name) > 64 || strings.ToLower(name) != name {
			t.Errorf("%s is not <kind>.<what>", name)
		}
	}
	if len(seen) == 0 {
		t.Fatal("no type is emitted")
	}
}

// What is sent for an event is an envelope of the contract, whatever the
// zone of the time the database returned.
func TestAnEnvelopeMatchesTheContract(t *testing.T) {
	compiler := jsonschema.NewCompiler()
	compiler.AssertFormat()
	schema, err := compiler.Compile(schemaPath)
	if err != nil {
		t.Fatal(err)
	}
	seoul := time.FixedZone("KST", 9*60*60)
	for i, name := range Types() {
		stored := Stored{
			Seq: int64(i + 1), ID: tenant.ID{1, byte(i)}, TenantID: tenant.ID{2}, Type: name,
			AggregateID: Worker(tenant.ID{3}), TraceID: "4bf92f3577b34da6a3ce929d0e0e4736",
			OccurredAt: time.Date(2026, 12, 20, 9, 0, 0, 123456000, seoul), Data: json.RawMessage(sample(name)),
		}
		raw, err := stored.Envelope()
		if err != nil {
			t.Fatal(err)
		}
		instance, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
		if err != nil {
			t.Fatal(err)
		}
		if err := schema.Validate(instance); err != nil {
			t.Errorf("%s: %v\n%s", name, err, raw)
		}
		if !bytes.Contains(raw, []byte(`"occurredAt":"2026-12-20T00:00:00.123456Z"`)) {
			t.Errorf("%s: the time is not in UTC: %s", name, raw)
		}
		// The data a type always has is part of the contract too.
		stored.Data = json.RawMessage(`{}`)
		bare, err := stored.Envelope()
		if err != nil {
			t.Fatal(err)
		}
		if instance, err = jsonschema.UnmarshalJSON(bytes.NewReader(bare)); err != nil {
			t.Fatal(err)
		}
		if schema.Validate(instance) == nil {
			t.Errorf("%s: the contract accepts it without data", name)
		}
		if bytes.ContainsAny(raw, "\n\r") {
			t.Errorf("%s: an envelope must be one line of a stream: %q", name, raw)
		}
	}
	if got := Worker(tenant.ID{3}); got != "worker:"+tenant.FormatID(tenant.ID{3}) {
		t.Errorf("Worker = %q", got)
	}
	if got := ConfigScope(tenant.ID{4}); got != "config_scope:"+tenant.FormatID(tenant.ID{4}) {
		t.Errorf("ConfigScope = %q", got)
	}
}

// Emit refuses what the database would refuse, before it writes: nothing
// below reaches the transaction (it is nil).
func TestEmitRefusesWhatIsNotAnEvent(t *testing.T) {
	ctx := context.Background()
	someone := tenant.ID{5}
	for name, e := range map[string]Event{
		"unknown type":        {Type: "task.created", AggregateID: Worker(someone), Audience: ToMembers()},
		"empty type":          {AggregateID: Worker(someone), Audience: ToMembers()},
		"no audience":         {Type: WorkerEnrolled, AggregateID: Worker(someone)},
		"a user that is none": {Type: WorkerEnrolled, AggregateID: Worker(someone), Audience: ToUser(tenant.ID{})},
		"managers of nobody":  {Type: WorkerEnrolled, AggregateID: Worker(someone), Audience: ToUserAndManagers(tenant.ID{})},
		"too much data": {Type: WorkerEnrolled, AggregateID: Worker(someone), Audience: ToMembers(),
			Data: map[string]any{"note": strings.Repeat("x", MaxDataBytes)}},
		"data that is not JSON": {Type: WorkerEnrolled, AggregateID: Worker(someone), Audience: ToMembers(),
			Data: map[string]any{"f": func() {}}},
	} {
		if err := Emit(ctx, nil, tenant.ID{2}, e); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

// Grants may reject an application write even when an assignment policy
// was accidentally opened to all roles. Check the policy targets directly.
func TestAssignmentPoliciesNameOnlyTheMigrationOwner(t *testing.T) {
	raw, err := os.ReadFile("../../db/migrations/00010_events.sql")
	if err != nil {
		t.Fatal(err)
	}
	sql := strings.Join(strings.Fields(string(raw)), " ")
	for _, table := range []string{"event_streams", "events", "event_epoch"} {
		want := "CREATE POLICY " + table + "_assign ON " + table + " FOR ALL TO CURRENT_USER USING ("
		if !strings.Contains(sql, want) {
			t.Errorf("missing owner-only policy: %s", want)
		}
	}
}
