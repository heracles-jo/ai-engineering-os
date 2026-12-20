//go:build integration

package configrepo

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/heracles-jo/ai-engineering-os/internal/events"
	"github.com/heracles-jo/ai-engineering-os/internal/events/eventstest"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

// Two first reports of a Worker on a scope, at once (it has two streams
// for a moment when one replaces the other): the second is told as what
// follows the first, not as another first. Before the first report there
// is no row to lock, so the reports wait on a lock of their own.
func TestTwoFirstReportsAreToldInOrder(t *testing.T) {
	f := setup(t)
	bob := f.user("bob")
	bobOwn, _ := f.scopes(bob)
	c := newClient(t)
	c.revision(basic)
	first := f.publish(bob, bobOwn.ID, c, nil) // 1
	worker := f.worker(bob, "bob's laptop")
	id, own := tenant.FormatID(worker.WorkerID), tenant.FormatID(bobOwn.ID)

	h := func(c string) string { return strings.Repeat(c, 64) }
	conflicting := WorkerState{WorkerID: worker.WorkerID, ScopeID: bobOwn.ID, Status: StateApplied, AppliedRevisionID: first.ID,
		ConflictCount: 2, Conflicts: []Conflict{
			{Path: "claude/settings.json", Base: h("1"), Mine: h("2"), Theirs: h("3")},
			{Path: "notes.md", Mine: h("2"), Theirs: h("3")},
		}}
	settled := WorkerState{WorkerID: worker.WorkerID, ScopeID: bobOwn.ID, Status: StateApplied, AppliedRevisionID: first.ID}

	// The first report is stopped where it tells of itself, with its row
	// written and not committed; the second arrives while it waits.
	release := eventstest.HoldStream(t, f.db.Owner, bob.TenantID)
	done := make(chan error, 2)
	go func() { done <- f.svc.ReportWorker(ctx, worker, conflicting) }()
	eventstest.Waiting(t, f.db.Owner, 1)
	go func() { done <- f.svc.ReportWorker(ctx, worker, settled) }()
	eventstest.Waiting(t, f.db.Owner, 2)
	release()
	for i := 0; i < 2; i++ {
		if err := <-done; err != nil {
			t.Fatalf("ReportWorker: %v", err)
		}
	}

	event := func(seq int64, kind string, data map[string]any) told {
		data["workerId"], data["scopeId"] = id, own
		return told{Seq: seq, Type: kind, Aggregate: "worker:" + id, Data: data}
	}
	want := []told{
		event(2, events.ConfigConflict, map[string]any{"conflicts": float64(2)}),
		event(3, events.ConfigApplied, map[string]any{"revisionId": tenant.FormatID(first.ID)}),
		// The second report: the conflicts are gone, and the revision is
		// not applied a second time.
		event(4, events.ConfigConflictResolved, map[string]any{"conflicts": float64(0)}),
	}
	got := f.told(bob, true)
	if len(got) != 4 || !reflect.DeepEqual(got[1:], want) {
		t.Fatalf("told\n got %s\nwant %s", seqs(got), seqs(want))
	}
	if got := f.states(bob, worker)[worker.WorkerID]; len(got) != 1 || got[0].ConflictCount != 0 {
		t.Fatalf("the state after both reports: %+v", got)
	}
	for action, n := range map[string]int{"config.conflict": 1, "config.conflict_resolved": 1, "config.applied": 1} {
		if got := f.audits(bob, action); len(got) != n {
			t.Errorf("%d audit records of %s, want %d: %v", len(got), action, n, got)
		}
	}
}

// told is an event as a reader gets it, without what the database chose.
type told struct {
	Seq       int64
	Type      string
	Aggregate string
	Data      map[string]any
}

func (f *fixture) told(s tenant.Scope, managers bool) []told {
	f.t.Helper()
	got, _, err := events.NewStore(f.db.App).Read(ctx, s, managers, 0, events.MaxRead)
	if err != nil {
		f.t.Fatalf("read events: %v", err)
	}
	out := make([]told, len(got))
	for i, e := range got {
		envelope, err := e.Envelope()
		if err != nil {
			f.t.Fatal(err)
		}
		eventstest.Valid(f.t, envelope)
		out[i] = told{Seq: e.Seq, Type: e.Type, Aggregate: e.AggregateID}
		if err := json.Unmarshal(e.Data, &out[i].Data); err != nil {
			f.t.Fatalf("event %d: %v", e.Seq, err)
		}
	}
	return out
}

func seqs(got []told) string {
	out := make([]string, len(got))
	for i, e := range got {
		out[i] = fmt.Sprintf("%d:%s", e.Seq, e.Type)
	}
	return strings.Join(out, " ")
}

// AT-023: a revision that is published is told to those who follow the
// scope: every member for the shared one, the owner alone for their own.
// A rollback is a publication that says what it restores.
func TestPublicationsAreTold(t *testing.T) {
	f := setup(t)
	alice, bobHome, carolHome := f.user("alice"), f.user("bob"), f.user("carol")
	org := f.org(alice, "acme")
	bob, carol := f.join(org, bobHome, "member"), f.join(org, carolHome, "admin")
	_, shared := f.scopes(org)
	bobOwn, _ := f.scopes(bob)
	bc, sc := newClient(t), newClient(t)

	bc.revision(basic)
	first := f.publish(bob, bobOwn.ID, bc, nil) // 1: bob's own
	// Published, and asked again under the same key: answered, not done
	// again, not told again.
	bc.revision(map[string]string{"claude/settings.json": "{\"theme\": \"light\"}\n"})
	staged, err := f.upload(bob, bobOwn.ID, bc, &first)
	if err != nil {
		t.Fatal(err)
	}
	in := PublishInput{ScopeID: bobOwn.ID, ExpectedParent: first.ID, ManifestHash: staged.ManifestHash, GitCommit: staged.Commit}
	key := mutation(in)
	second, replayed, err := f.svc.Publish(ctx, bob, key, in) // 2
	if err != nil || replayed {
		t.Fatalf("Publish: replayed=%v, %v", replayed, err)
	}
	if _, replayed, err := f.svc.Publish(ctx, bob, key, in); err != nil || !replayed {
		t.Fatalf("the publication again: replayed=%v, %v", replayed, err)
	}
	// A publication that is refused is not told: the same commit, under
	// another key, on a head that is no longer the head.
	if _, _, err := f.svc.Publish(ctx, bob, mutation(in), in); err == nil {
		t.Fatal("a commit was published twice")
	}
	sc.revision(map[string]string{"shared.md": "ours\n"})
	sharedRev := f.publish(org, shared.ID, sc, nil) // 3: shared

	// A rollback of bob's own scope to its first revision, and the same
	// request again.
	back := RollbackInput{ScopeID: bobOwn.ID, ExpectedParent: second.ID, TargetSeq: 1}
	backKey := rollbackMutation(back)
	restored, replayed, err := f.svc.Rollback(ctx, bob, backKey, back) // 4
	if err != nil || replayed || restored.Seq != 3 || restored.RestoresSeq != 1 {
		t.Fatalf("Rollback: %+v, replayed=%v, %v", restored, replayed, err)
	}
	if _, replayed, err := f.svc.Rollback(ctx, bob, backKey, back); err != nil || !replayed {
		t.Fatalf("the rollback again: replayed=%v, %v", replayed, err)
	}

	// A Worker publishes to its owner's own scope: told to the owner, and
	// which Worker it was.
	worker := f.worker(bob, "bob's laptop")
	// The client continues from what the rollback made.
	f.follow(bc, bob, bobOwn.ID, restored)
	bc.revision(map[string]string{"claude/settings.json": "{\"theme\": \"dark\"}\n", "notes.md": "mine\n"})
	byWorker, err := f.svc.WorkerPublish(ctx, worker, bobOwn.ID, restored.ID, bytes.NewReader(bc.bundle(restored.GitCommit))) // 5
	if err != nil {
		t.Fatalf("WorkerPublish: %v (%+v)", err, violationsOf(err))
	}

	own, sharedID := tenant.FormatID(bobOwn.ID), tenant.FormatID(shared.ID)
	publication := func(seq int64, scope, kind string, rev Revision, more map[string]any) told {
		data := map[string]any{"scopeId": scope, "scopeKind": kind, "revisionId": tenant.FormatID(rev.ID), "seq": float64(rev.Seq)}
		for k, v := range more {
			data[k] = v
		}
		return told{Seq: seq, Type: events.ConfigPublished, Aggregate: "config_scope:" + scope, Data: data}
	}
	want := []told{
		publication(1, own, KindUser, first, nil),
		publication(2, own, KindUser, second, nil),
		publication(3, sharedID, KindTenant, sharedRev, nil),
		publication(4, own, KindUser, restored, map[string]any{"restoresSeq": float64(1)}),
		publication(5, own, KindUser, byWorker, map[string]any{"workerId": tenant.FormatID(worker.WorkerID)}),
	}
	all := f.told(bob, false)
	if !reflect.DeepEqual(all, want) {
		t.Fatalf("bob is told\n got  %+v\n want %+v", all, want)
	}
	// What is bob's own is told to bob. Nobody else: not the owner of
	// the tenant, not an admin.
	for who, s := range map[string]tenant.Scope{"the owner of the tenant": org, "an admin": carol} {
		if got := f.told(s, true); seqs(got) != "3:config.published" || !reflect.DeepEqual(got[0], want[2]) {
			t.Fatalf("%s is told %+v", who, got)
		}
	}
	// No event says what is in a revision or where.
	for _, e := range all {
		raw, _ := json.Marshal(e.Data)
		for _, word := range []string{"claude/", "settings", "notes.md", "theme", ".json", ".md"} {
			if strings.Contains(string(raw), word) {
				t.Fatalf("event %d carries %q: %s", e.Seq, word, raw)
			}
		}
	}
	// Each publication stands beside its audit record.
	if audited := len(f.audits(org, "config.published")) + len(f.audits(org, "config.rolled_back")); audited != len(want) {
		t.Fatalf("%d audit records of publications, want %d", audited, len(want))
	}
}

// AT-023: what a Worker does with a revision is told once, when it changes:
// to the Worker's owner for the owner's own scope, and for the shared scope
// to the managers too.
func TestWhatAWorkerReportsIsTold(t *testing.T) {
	f := setup(t)
	alice, bobHome, carolHome, daveHome := f.user("alice"), f.user("bob"), f.user("carol"), f.user("dave")
	org := f.org(alice, "acme")
	bob, carol, dave := f.join(org, bobHome, "member"), f.join(org, carolHome, "admin"), f.join(org, daveHome, "member")
	_, shared := f.scopes(org)
	bobOwn, _ := f.scopes(bob)
	bc, sc := newClient(t), newClient(t)
	bc.revision(basic)
	first := f.publish(bob, bobOwn.ID, bc, nil) // 1
	bc.revision(map[string]string{"claude/settings.json": "{\"theme\": \"light\"}\n"})
	second := f.publish(bob, bobOwn.ID, bc, &first) // 2
	sc.revision(map[string]string{"shared.md": "ours\n"})
	sharedRev := f.publish(org, shared.ID, sc, nil) // 3
	worker := f.worker(bob, "bob's laptop")
	id, own, sharedID := tenant.FormatID(worker.WorkerID), tenant.FormatID(bobOwn.ID), tenant.FormatID(shared.ID)

	must := func(st WorkerState) {
		t.Helper()
		st.WorkerID = worker.WorkerID
		if err := f.svc.ReportWorker(ctx, worker, st); err != nil {
			t.Fatalf("ReportWorker(%+v): %v", st, err)
		}
	}
	event := func(seq int64, kind, scope string, data map[string]any) told {
		data["workerId"], data["scopeId"] = id, scope
		return told{Seq: seq, Type: kind, Aggregate: "worker:" + id, Data: data}
	}

	// Nothing applied yet, said for the first time: a state, not news.
	must(WorkerState{ScopeID: bobOwn.ID, Status: StateApplied})
	must(WorkerState{ScopeID: bobOwn.ID, Status: StateApplied, AppliedRevisionID: first.ID}) // 4
	// Said again, and with other counts: not news.
	must(WorkerState{ScopeID: bobOwn.ID, Status: StateApplied, AppliedRevisionID: first.ID})
	must(WorkerState{ScopeID: bobOwn.ID, Status: StateApplied, AppliedRevisionID: first.ID, DriftCount: 2, PendingCount: 1})
	refusal := WorkerState{ScopeID: bobOwn.ID, Status: StateFailed, AppliedRevisionID: first.ID, FailedRevisionID: second.ID, ReasonCode: "signature.invalid"}
	must(refusal) // 5
	must(refusal)
	// Files begin to conflict while the refusal stands: one event, by the
	// count. Then they no longer do.
	h := func(c string) string { return strings.Repeat(c, 64) }
	conflicting := refusal
	conflicting.ConflictCount, conflicting.Conflicts = 2, []Conflict{
		{Path: "claude/settings.json", Base: h("1"), Mine: h("2"), Theirs: h("3")},
		{Path: "secret-plans.md", Mine: h("2"), Theirs: h("3")},
	}
	must(conflicting) // 6
	must(conflicting)
	must(refusal) // 7
	// The shared scope, applied: the managers see this Worker's state of
	// it, so they are told.
	must(WorkerState{ScopeID: shared.ID, Status: StateApplied, AppliedRevisionID: sharedRev.ID}) // 8
	// Two things at once: files conflict and the revision is applied.
	both := WorkerState{ScopeID: bobOwn.ID, Status: StateApplied, AppliedRevisionID: second.ID, ConflictCount: 1,
		Conflicts: []Conflict{{Path: "claude/settings.json", Base: h("1"), Mine: h("2"), Theirs: h("3")}}}
	must(both) // 9 and 10
	// A report that is refused tells nothing.
	bad := WorkerState{WorkerID: worker.WorkerID, ScopeID: bobOwn.ID, Status: StateApplied, AppliedRevisionID: tenant.ID{0xdd}}
	if err := f.svc.ReportWorker(ctx, worker, bad); !errors.Is(err, ErrUnknownRevision) {
		t.Fatalf("a report of an unknown revision: %v", err)
	}

	want := []told{
		event(4, events.ConfigApplied, own, map[string]any{"revisionId": tenant.FormatID(first.ID)}),
		event(5, events.ConfigApplyFailed, own, map[string]any{"revisionId": tenant.FormatID(second.ID)}),
		event(6, events.ConfigConflict, own, map[string]any{"conflicts": float64(2)}),
		event(7, events.ConfigConflictResolved, own, map[string]any{"conflicts": float64(0)}),
		event(8, events.ConfigApplied, sharedID, map[string]any{"revisionId": tenant.FormatID(sharedRev.ID)}),
		event(9, events.ConfigConflict, own, map[string]any{"conflicts": float64(1)}),
		event(10, events.ConfigApplied, own, map[string]any{"revisionId": tenant.FormatID(second.ID)}),
	}
	got := f.told(bob, false)
	if len(got) != 10 || !reflect.DeepEqual(got[3:], want) {
		t.Fatalf("the Worker's owner is told\n got  %+v\n want %+v", got, want)
	}
	// The managers are told of the shared scope only; another member of
	// nothing a Worker does.
	for who, s := range map[string]tenant.Scope{"the owner of the tenant": org, "an admin": carol} {
		if got := f.told(s, true); seqs(got) != "3:config.published 8:config.applied" || !reflect.DeepEqual(got[1], want[4]) {
			t.Fatalf("%s is told %+v", who, got)
		}
	}
	if got := f.told(dave, false); seqs(got) != "3:config.published" {
		t.Fatalf("another member is told %s", seqs(got))
	}
	// The paths of what conflicts are in no event.
	var leaked int
	if err := eventstest.AllRows(ctx, f.db.Owner, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT count(*) FROM events WHERE data::text ~ 'secret-plans|settings\.json|[0-9]{64}'`).Scan(&leaked)
	}); err != nil || leaked != 0 {
		t.Fatalf("%d events carry a path or a hash: %v", leaked, err)
	}
	// Each event stands beside its audit record: as many of one as of the
	// other.
	for action, n := range map[string]int{"config.applied": 3, "config.apply_failed": 1, "config.conflict": 2, "config.conflict_resolved": 1} {
		var rows int
		if err := eventstest.AllRows(ctx, f.db.Owner, func(tx pgx.Tx) error {
			return tx.QueryRow(ctx, `SELECT count(*) FROM events WHERE type = $1`, action).Scan(&rows)
		}); err != nil || rows != n {
			t.Fatalf("%d %s events, want %d: %v", rows, action, n, err)
		}
		if audits := f.audits(org, action); len(audits) != n {
			t.Fatalf("%d %s audit records, want %d", len(audits), action, n)
		}
	}
}
