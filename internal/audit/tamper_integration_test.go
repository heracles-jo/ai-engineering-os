//go:build integration

package audit

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
	"github.com/heracles-jo/ai-engineering-os/internal/testdb"
)

// These tests change the audit tables as the role that owns them, which is
// what a database administrator can do and the application role cannot
// (TestTheApplicationRoleCannotReachTheChain). Each kind of change is one
// the verification must refuse (ADR-024, AT-019): if a protection is taken
// out of the row hash or out of Export, one of them fails. Which change
// holds which protection is in context/evidence/P1-004B/README.md.

// seeded makes a tenant with n records after the one its creation wrote.
func seeded(t *testing.T, db *testdb.DB, subject string, n int) tenant.Scope {
	t.Helper()
	ctx := context.Background()
	s, err := tenant.EnsurePersonalTenant(ctx, db.App, subject, subject)
	if err != nil {
		t.Fatal(err)
	}
	appendRecords(t, db, s, n)
	return s
}

func appendRecords(t *testing.T, db *testdb.DB, s tenant.Scope, n int) {
	t.Helper()
	ctx := context.Background()
	for i := range n {
		err := tenant.InScope(ctx, db.App, s, func(tx pgx.Tx) error {
			return tenant.Audit(ctx, tx, s, "audit.test", fmt.Sprintf("record:%d", i))
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

var chainTables = []string{"audit_log", "audit_links", "audit_heads"}

// asOwner runs fn as the owner of the tables, with every row of the three
// audit tables open to it for the length of the transaction.
func asOwner(t *testing.T, db *testdb.DB, s tenant.Scope, fn func(ctx context.Context, tx pgx.Tx) error) {
	t.Helper()
	ctx := context.Background()
	err := tenant.InScope(ctx, db.Owner, s, func(tx pgx.Tx) error {
		for _, table := range chainTables {
			if _, err := tx.Exec(ctx, "CREATE POLICY test_damage ON "+table+" FOR ALL TO CURRENT_USER USING (true) WITH CHECK (true)"); err != nil {
				return err
			}
		}
		if err := fn(ctx, tx); err != nil {
			return err
		}
		for _, table := range chainTables {
			if _, err := tx.Exec(ctx, "DROP POLICY test_damage ON "+table); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// damage is one change. s is the tenant it is done to, other a user and
// tenant that have nothing to do with it.
type damage func(ctx context.Context, tx pgx.Tx, s, other tenant.Scope) error

// statements runs SQL in which $1, where it appears, is the tenant.
func statements(stmts ...string) damage {
	return func(ctx context.Context, tx pgx.Tx, s, _ tenant.Scope) error {
		for _, stmt := range stmts {
			var args []any
			if strings.Contains(stmt, "$1") {
				args = append(args, s.TenantID)
			}
			if _, err := tx.Exec(ctx, stmt, args...); err != nil {
				return fmt.Errorf("%s: %w", stmt, err)
			}
		}
		return nil
	}
}

const (
	// The third record of the tenant: neither the first nor the last.
	third = `tenant_id=$1 AND id=(SELECT id FROM audit_links WHERE tenant_id=$1 AND seq=3)`
	// Records whose link was removed.
	unlinked = `DELETE FROM audit_log a WHERE a.tenant_id=$1 AND NOT EXISTS
		(SELECT 1 FROM audit_links l WHERE l.tenant_id=a.tenant_id AND l.id=a.id)`
	lastLink = `tenant_id=$1 AND seq=(SELECT max(seq) FROM audit_links WHERE tenant_id=$1)`
)

// rechain computes the chain again from the records as they are now, in the
// order of their stored numbers, and writes it over the stored one: what
// someone who can write the tables and knows how a link is made would do to
// hide a change. With links it writes every link's digest, and always the
// head. The stored numbers are left as they are.
func rechain(ctx context.Context, tx pgx.Tx, s tenant.Scope, links bool) error {
	rows, err := tx.Query(ctx, `SELECT l.seq, public.audit_row_hash(a) FROM public.audit_log a
		JOIN public.audit_links l USING (tenant_id,id) WHERE a.tenant_id=$1 ORDER BY l.seq`, s.TenantID)
	if err != nil {
		return err
	}
	type record struct {
		stored int64
		hash   []byte
	}
	records, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (record, error) {
		var r record
		return r, row.Scan(&r.stored, &r.hash)
	})
	if err != nil {
		return err
	}
	var prev [32]byte
	var n int64
	for _, r := range records {
		n++
		prev = next(prev, n, r.hash)
		if links {
			if _, err := tx.Exec(ctx, `UPDATE audit_links SET digest=$3 WHERE tenant_id=$1 AND seq=$2`, s.TenantID, r.stored, prev[:]); err != nil {
				return err
			}
		}
	}
	_, err = tx.Exec(ctx, `UPDATE audit_heads SET seq=$2, digest=$3 WHERE tenant_id=$1`, s.TenantID, n, prev[:])
	return err
}

// AT-019, 감사 행을 고치면 검증 실패: every field of a record, the order and
// the number of the records, the links and the head.
func TestAuditChainRefusesEveryKindOfChange(t *testing.T) {
	ctx := context.Background()
	db := testdb.New(t)
	bystander := seeded(t, db, "bystander", 2)
	const newID = "0190a1b2-0000-7000-8000-0000000000aa"
	cases := []struct {
		name string
		do   damage
	}{
		// The fields the hash of a record is made of (migration 00011).
		{"the target of a record is changed", statements(`UPDATE audit_log SET target='altered' WHERE ` + third)},
		{"the action of a record is changed", statements(`UPDATE audit_log SET action='altered.action' WHERE ` + third)},
		{"the time of a record is moved by a microsecond", statements(`UPDATE audit_log SET created_at=created_at + interval '1 microsecond' WHERE ` + third)},
		{"the actor of a record is taken away", statements(`UPDATE audit_log SET actor_user_id=NULL WHERE ` + third)},
		{"the actor of a record becomes another user", func(ctx context.Context, tx pgx.Tx, s, other tenant.Scope) error {
			tag, err := tx.Exec(ctx, `UPDATE audit_log SET actor_user_id=$2 WHERE `+third, s.TenantID, other.UserID)
			if err == nil && tag.RowsAffected() != 1 {
				err = errors.New("no record was changed")
			}
			return err
		}},
		{"the id of a record is changed and its link follows", func(ctx context.Context, tx pgx.Tx, s, _ tenant.Scope) error {
			var old tenant.ID
			var digest []byte
			if err := tx.QueryRow(ctx, `DELETE FROM audit_links WHERE tenant_id=$1 AND seq=3 RETURNING id, digest`, s.TenantID).Scan(&old, &digest); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `UPDATE audit_log SET id=$3 WHERE tenant_id=$1 AND id=$2`, s.TenantID, old, newID); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, `INSERT INTO audit_links (tenant_id,id,seq,digest) VALUES ($1,$2,3,$3)`, s.TenantID, newID, digest)
			return err
		}},

		// Records taken out, put in or put in another order.
		{"a record in the middle is removed with its link", statements(`DELETE FROM audit_links WHERE tenant_id=$1 AND seq=3`, unlinked)},
		{"the last record is removed with its link and the head is left alone", statements(`DELETE FROM audit_links WHERE `+lastLink, unlinked)},
		{"two records change places", statements(
			`UPDATE audit_links SET seq=1000 WHERE tenant_id=$1 AND seq=3`,
			`UPDATE audit_links SET seq=3 WHERE tenant_id=$1 AND seq=4`,
			`UPDATE audit_links SET seq=4 WHERE tenant_id=$1 AND seq=1000`)},
		{"a record is put in with the trigger off", statements(
			`ALTER TABLE audit_log DISABLE TRIGGER audit_inserted`,
			`INSERT INTO audit_log (tenant_id,action,target) VALUES ($1,'forged.record','x')`,
			`ALTER TABLE audit_log ENABLE TRIGGER audit_inserted`)},
		{"every record is removed and the head says there were none", statements(
			`DELETE FROM audit_links WHERE tenant_id=$1`, `DELETE FROM audit_log WHERE tenant_id=$1`,
			`UPDATE audit_heads SET seq=0, digest=decode(repeat('00',32),'hex') WHERE tenant_id=$1`)},
		{"every record is removed, and the links and the head with them", statements(
			`DELETE FROM audit_links WHERE tenant_id=$1`, `DELETE FROM audit_log WHERE tenant_id=$1`, `DELETE FROM audit_heads WHERE tenant_id=$1`)},

		// The links and the head themselves.
		{"a link in the middle is removed", statements(`DELETE FROM audit_links WHERE tenant_id=$1 AND seq=3`)},
		{"the last link is removed", statements(`DELETE FROM audit_links WHERE ` + lastLink)},
		{"the digest of a link is changed", statements(`UPDATE audit_links SET digest=sha256('x') WHERE tenant_id=$1 AND seq=3`)},
		{"the digest of the head is changed", statements(`UPDATE audit_heads SET digest=sha256('x') WHERE tenant_id=$1`)},
		{"the count of the head is changed", statements(`UPDATE audit_heads SET seq=seq+1 WHERE tenant_id=$1`)},
		{"the head is removed", statements(`DELETE FROM audit_heads WHERE tenant_id=$1`)},

		// A change someone tried to hide by computing part of the chain again.
		{"a record is changed and the head is made to match, the links left", func(ctx context.Context, tx pgx.Tx, s, _ tenant.Scope) error {
			if _, err := tx.Exec(ctx, `UPDATE audit_log SET target='altered' WHERE `+third, s.TenantID); err != nil {
				return err
			}
			return rechain(ctx, tx, s, false)
		}},
		{"a record is removed and every digest is made to match, the numbers left with a gap", func(ctx context.Context, tx pgx.Tx, s, other tenant.Scope) error {
			if err := statements(`DELETE FROM audit_links WHERE tenant_id=$1 AND seq=3`, unlinked)(ctx, tx, s, other); err != nil {
				return err
			}
			return rechain(ctx, tx, s, true)
		}},
	}
	for i, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := seeded(t, db, fmt.Sprintf("tenant-%d", i), 5)
			if cp, err := Export(ctx, db.Owner, s.TenantID, nil); err != nil || cp.Count != 6 {
				t.Fatalf("before the change: %+v %v", cp, err)
			}
			asOwner(t, db, s, func(ctx context.Context, tx pgx.Tx) error { return c.do(ctx, tx, s, bystander) })
			var out bytes.Buffer
			cp, err := Export(ctx, db.Owner, s.TenantID, &out)
			if !errors.Is(err, ErrIntegrity) {
				t.Fatalf("the chain was taken as whole: %+v, %v", cp, err)
			}
			if out.Len() != 0 || cp != (Checkpoint{}) {
				t.Errorf("a chain that does not verify was exported: %+v, %d bytes", cp, out.Len())
			}
			if _, err := Export(ctx, db.Owner, s.TenantID, nil); !errors.Is(err, ErrIntegrity) {
				t.Errorf("verify without export: %v", err)
			}
			// What is wrong in one tenant says nothing of another.
			if cp, err := Export(ctx, db.Owner, bystander.TenantID, nil); err != nil || cp.Count != 3 {
				t.Errorf("another tenant: %+v %v", cp, err)
			}
		})
	}
}

// The hash of a record names its tenant: the records of one tenant, with
// their links and their head, are not a chain of another.
func TestAuditChainIsBoundToItsTenant(t *testing.T) {
	ctx := context.Background()
	db := testdb.New(t)
	alice, bob := seeded(t, db, "alice", 3), seeded(t, db, "bob", 5)
	for _, s := range []tenant.Scope{alice, bob} {
		if _, err := Export(ctx, db.Owner, s.TenantID, nil); err != nil {
			t.Fatal(err)
		}
	}
	// The two tenants change places in all three tables. Every digest
	// stays what it was.
	const swapped = `CASE WHEN tenant_id=$1 THEN $2::uuid ELSE $1::uuid END`
	var moved [4]int64
	asOwner(t, db, alice, func(ctx context.Context, tx pgx.Tx) error {
		for _, stmt := range []string{
			`CREATE TEMP TABLE kept_links ON COMMIT DROP AS SELECT * FROM audit_links`,
			`CREATE TEMP TABLE kept_heads ON COMMIT DROP AS SELECT * FROM audit_heads`,
		} {
			if _, err := tx.Exec(ctx, stmt); err != nil {
				return err
			}
		}
		for _, stmt := range []string{
			`DELETE FROM audit_links WHERE tenant_id IN ($1,$2)`,
			`DELETE FROM audit_heads WHERE tenant_id IN ($1,$2)`,
			`UPDATE audit_log SET tenant_id=` + swapped + ` WHERE tenant_id IN ($1,$2)`,
			`INSERT INTO audit_heads (tenant_id,seq,digest) SELECT ` + swapped + `,seq,digest FROM kept_heads WHERE tenant_id IN ($1,$2)`,
			`INSERT INTO audit_links (tenant_id,id,seq,digest) SELECT ` + swapped + `,id,seq,digest FROM kept_links WHERE tenant_id IN ($1,$2)`,
		} {
			if _, err := tx.Exec(ctx, stmt, alice.TenantID, bob.TenantID); err != nil {
				return fmt.Errorf("%s: %w", stmt, err)
			}
		}
		// Each tenant now holds the other's records, links and head.
		return tx.QueryRow(ctx, `SELECT
			(SELECT seq FROM audit_heads WHERE tenant_id=$1), (SELECT count(*) FROM audit_log WHERE tenant_id=$1),
			(SELECT seq FROM audit_heads WHERE tenant_id=$2), (SELECT count(*) FROM audit_links WHERE tenant_id=$2)`,
			alice.TenantID, bob.TenantID).Scan(&moved[0], &moved[1], &moved[2], &moved[3])
	})
	if moved != [4]int64{6, 6, 4, 4} {
		t.Fatalf("the test did not move the chains: %v", moved)
	}
	for name, s := range map[string]tenant.Scope{"alice": alice, "bob": bob} {
		if cp, err := Export(ctx, db.Owner, s.TenantID, nil); !errors.Is(err, ErrIntegrity) {
			t.Errorf("%s: the chain of another tenant was taken as whole: %+v, %v", name, cp, err)
		}
	}
}

// covers reports whether an export still holds the chain as a checkpoint
// kept from before recorded it: the link at the checkpoint's count has the
// checkpoint's head as its digest (docs/runbooks/RECOVERY.md).
func covers(t *testing.T, export []byte, cp Checkpoint) bool {
	t.Helper()
	lines := bufio.NewScanner(bytes.NewReader(export))
	for lines.Scan() {
		var l link
		if err := json.Unmarshal(lines.Bytes(), &l); err != nil {
			t.Fatal(err)
		}
		if l.Sequence == cp.Count {
			return l.Digest == cp.Head
		}
	}
	return false
}

// ADR-024, 감사 4: someone who can write all three tables can compute the
// whole chain again, or cut its end off and set the head back, and the
// chain in the database then verifies. This test holds that limit as it is
// written, and holds what the ADR and the runbook give the operator
// against it: a checkpoint kept outside the database no longer matches.
func TestACheckpointKeptOutsideShowsWhatTheChainAloneCannot(t *testing.T) {
	ctx := context.Background()
	db := testdb.New(t)
	export := func(s tenant.Scope) (Checkpoint, []byte) {
		t.Helper()
		var out bytes.Buffer
		cp, err := Export(ctx, db.Owner, s.TenantID, &out)
		if err != nil {
			t.Fatalf("export: %v", err)
		}
		return cp, out.Bytes()
	}

	// Records that are only added leave every earlier checkpoint in place.
	honest := seeded(t, db, "honest", 4)
	kept, _ := export(honest)
	appendRecords(t, db, honest, 3)
	if now, out := export(honest); now.Count != kept.Count+3 || !covers(t, out, kept) || !covers(t, out, now) {
		t.Fatalf("an earlier checkpoint is not in the export of a chain that only grew: %+v then %+v", kept, now)
	}

	// The end is cut off behind the checkpoint and the head is set back.
	cut := seeded(t, db, "cut", 4)
	kept, _ = export(cut)
	asOwner(t, db, cut, func(ctx context.Context, tx pgx.Tx) error {
		return statements(`DELETE FROM audit_links WHERE tenant_id=$1 AND seq>3`, unlinked,
			`UPDATE audit_heads h SET seq=l.seq, digest=l.digest FROM audit_links l WHERE h.tenant_id=$1 AND l.tenant_id=$1 AND l.seq=3`)(ctx, tx, cut, cut)
	})
	if now, out := export(cut); now.Count != 3 || covers(t, out, kept) {
		t.Fatalf("a chain cut short still holds the checkpoint %+v: %+v", kept, now)
	}

	// A record before the checkpoint is changed and the whole chain is
	// computed again.
	rewritten := seeded(t, db, "rewritten", 4)
	kept, _ = export(rewritten)
	asOwner(t, db, rewritten, func(ctx context.Context, tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `UPDATE audit_log SET target='altered' WHERE `+third, rewritten.TenantID); err != nil {
			return err
		}
		return rechain(ctx, tx, rewritten, true)
	})
	if now, out := export(rewritten); now.Count != kept.Count || now.Head == kept.Head || covers(t, out, kept) {
		t.Fatalf("a chain computed again still holds the checkpoint %+v: %+v", kept, now)
	}
}

// The chain is written by the trigger and read by the owner. The
// application role, which writes the records, can do neither with SQL of
// its own.
func TestTheApplicationRoleCannotReachTheChain(t *testing.T) {
	ctx := context.Background()
	db := testdb.New(t)
	alice := seeded(t, db, "alice", 2)
	for what, stmt := range map[string]string{
		"reading the heads":             `SELECT * FROM audit_heads`,
		"reading the links":             `SELECT * FROM audit_links`,
		"writing a head":                `UPDATE audit_heads SET seq = 0`,
		"removing links":                `DELETE FROM audit_links`,
		"computing the hash of a row":   `SELECT public.audit_row_hash(a) FROM audit_log a`,
		"appending to the chain":        `SELECT public.audit_append(a) FROM audit_log a`,
		"turning the trigger off":       `ALTER TABLE audit_log DISABLE TRIGGER audit_inserted`,
		"changing a record":             `UPDATE audit_log SET target = 'x'`,
		"removing a record":             `DELETE FROM audit_log`,
		"writing as a replication peer": `SET LOCAL session_replication_role = replica`,
	} {
		err := tenant.InScope(ctx, db.App, alice, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, stmt)
			return err
		})
		var pg *pgconn.PgError
		if !errors.As(err, &pg) || pg.Code != "42501" {
			t.Errorf("%s: %v, want SQLSTATE 42501", what, err)
		}
	}
	if cp, err := Export(ctx, db.Owner, alice.TenantID, nil); err != nil || cp.Count != 3 {
		t.Fatalf("after the attempts: %+v %v", cp, err)
	}

	// What it can do is add records, and it chooses what they say: a time,
	// another user as the actor (ADR-024, limit 3). The chain takes such a
	// record like any other. It shows that a record was not changed after
	// it was written, not that what it says is so.
	bob := seeded(t, db, "bob", 0)
	err := tenant.InScope(ctx, db.App, alice, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO audit_log (tenant_id, actor_user_id, action, target, created_at)
			VALUES ($1, $2, 'backdated.record', 'x', '2001-01-01')`, alice.TenantID, bob.UserID)
		return err
	})
	if err != nil {
		t.Fatalf("the limit as the ADR records it no longer holds: %v", err)
	}
	if cp, err := Export(ctx, db.Owner, alice.TenantID, nil); err != nil || cp.Count != 4 {
		t.Fatalf("after a record of the application's own making: %+v %v", cp, err)
	}
}

// Export is for the role that owns the tables and for a tenant that is
// there. Anything else is an error that is not ErrIntegrity: "could not be
// checked" is told apart from "does not verify".
func TestAuditExportNeedsTheOwnerAndATenant(t *testing.T) {
	ctx := context.Background()
	db := testdb.New(t)
	alice := seeded(t, db, "alice", 2)
	// A superuser that is not the owner: it would read every row.
	admin, err := pgx.ParseConfig(os.Getenv("AEOS_TEST_DATABASE_URL"))
	if err != nil {
		t.Fatal("parse AEOS_TEST_DATABASE_URL")
	}
	admin.Database = db.Owner.Config().ConnConfig.Database
	super, err := pgx.ConnectConfig(ctx, admin)
	if err != nil {
		t.Fatal("connect as the superuser")
	}
	defer super.Close(ctx)
	for what, try := range map[string]func() (Checkpoint, error){
		"a superuser that is not the owner": func() (Checkpoint, error) { return Export(ctx, super, alice.TenantID, nil) },
		"the application role":              func() (Checkpoint, error) { return Export(ctx, db.App, alice.TenantID, nil) },
		"a tenant that is not there":        func() (Checkpoint, error) { return Export(ctx, db.Owner, tenant.ID{1}, nil) },
	} {
		cp, err := try()
		if err == nil || errors.Is(err, ErrIntegrity) || cp != (Checkpoint{}) {
			t.Errorf("%s: %+v, %v; want an error that is not ErrIntegrity", what, cp, err)
		}
	}
}

// ADR-024, 감사 2: the hash of a record and the digest of a link are what
// the ADR says they are, so that an export can be checked by someone who
// has the records and no access to this database's functions. Computed
// here from the columns, without audit_row_hash.
func TestTheHashesAreWhatTheADRSays(t *testing.T) {
	ctx := context.Background()
	db := testdb.New(t)
	alice := seeded(t, db, "alice", 2)
	err := tenant.InScope(ctx, db.App, alice, func(tx pgx.Tx) error {
		// No actor, and text that is not ASCII.
		_, err := tx.Exec(ctx, `INSERT INTO audit_log (tenant_id, action, target) VALUES ($1, 'audit.test', '기존 기록 — ✓')`, alice.TenantID)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	cp, err := Export(ctx, db.Owner, alice.TenantID, &out)
	if err != nil || cp.Count != 4 {
		t.Fatalf("export: %+v %v", cp, err)
	}
	type record struct {
		tenant, id tenant.ID
		actor      *tenant.ID
		at         time.Time
		action     string
		target     string
	}
	var records []record
	asOwner(t, db, alice, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT a.tenant_id, a.id, a.actor_user_id, a.created_at, a.action, a.target
			FROM audit_log a JOIN audit_links l USING (tenant_id,id) WHERE a.tenant_id=$1 ORDER BY l.seq`, alice.TenantID)
		if err != nil {
			return err
		}
		records, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (record, error) {
			var r record
			return r, row.Scan(&r.tenant, &r.id, &r.actor, &r.at, &r.action, &r.target)
		})
		return err
	})
	if len(records) != 4 || records[3].actor != nil || records[1].actor == nil {
		t.Fatalf("the records: %+v", records)
	}
	epoch := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	lines := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
	var prev [32]byte
	for i, r := range records {
		// tenant, id, whether there is an actor and who, the time as
		// PostgreSQL sends it (microseconds since 2000, big endian), the
		// SHA-256 of the action and of the target.
		data := append(append([]byte{}, r.tenant[:]...), r.id[:]...)
		if r.actor == nil {
			data = append(data, 0)
		} else {
			data = append(append(data, 1), r.actor[:]...)
		}
		data = binary.BigEndian.AppendUint64(data, uint64(r.at.Sub(epoch).Microseconds()))
		action, target := sha256.Sum256([]byte(r.action)), sha256.Sum256([]byte(r.target))
		row := sha256.Sum256(append(append(data, action[:]...), target[:]...))
		// The link: the digest before it (zeros at first), the number
		// as eight bytes big endian, the hash of the record.
		seq := int64(i + 1)
		prev = sha256.Sum256(append(binary.BigEndian.AppendUint64(append([]byte{}, prev[:]...), uint64(seq)), row[:]...))
		var l link
		if err := json.Unmarshal([]byte(lines[i]), &l); err != nil {
			t.Fatal(err)
		}
		if l.Sequence != seq || l.Row != hex.EncodeToString(row[:]) || l.Digest != hex.EncodeToString(prev[:]) {
			t.Fatalf("record %d: the export says %+v, the columns give row %x and digest %x", seq, l, row, prev)
		}
	}
	if cp.Head != hex.EncodeToString(prev[:]) {
		t.Fatalf("the head %s is not the last digest %x", cp.Head, prev)
	}
}

// Every record that is written joins the chain, whatever it says and
// however it is written: the trigger has no condition, and it counts the
// rows that were inserted, not the statements.
func TestEveryRecordThatIsWrittenJoinsTheChain(t *testing.T) {
	ctx := context.Background()
	db := testdb.New(t)
	alice := seeded(t, db, "alice", 0)
	var enabled string
	var unconditional bool
	var kind int16
	err := db.Owner.QueryRow(ctx, `SELECT tgenabled::text, tgqual IS NULL, tgtype FROM pg_trigger
		WHERE tgrelid = 'public.audit_log'::regclass AND tgname = 'audit_inserted'`).Scan(&enabled, &unconditional, &kind)
	// tgtype 5: for each row (1), after, on insert (4) and on nothing else.
	if err != nil || enabled != "O" || !unconditional || kind != 5 {
		t.Fatalf("the trigger: enabled %q, unconditional %v, type %d, %v", enabled, unconditional, kind, err)
	}
	const fixed = "0190a1b2-0000-7000-8000-0000000000bb"
	for what, stmt := range map[string]string{
		"three records in one statement": `INSERT INTO audit_log (tenant_id, action, target)
			SELECT $1, 'audit.test.' || n, 'x' FROM generate_series(1, 3) n`,
		"a record with an id of the caller's": `INSERT INTO audit_log (tenant_id, id, action, target) VALUES ($1, '` + fixed + `', 'session.revoked', 'x')`,
	} {
		err := tenant.InScope(ctx, db.App, alice, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, stmt, alice.TenantID)
			return err
		})
		if err != nil {
			t.Fatalf("%s: %v", what, err)
		}
	}
	// The same id again, told to do nothing: no record, and no link.
	err = tenant.InScope(ctx, db.App, alice, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `INSERT INTO audit_log (tenant_id, id, action, target) VALUES ($1, '`+fixed+`', 'audit.test', 'again')
			ON CONFLICT DO NOTHING`, alice.TenantID)
		if err == nil && tag.RowsAffected() != 0 {
			err = errors.New("a second record with the same id was written")
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if cp, err := Export(ctx, db.Owner, alice.TenantID, nil); err != nil || cp.Count != 5 {
		t.Fatalf("the chain after five records: %+v %v", cp, err)
	}
}

// during is a transaction that tells before each query it sends, so that a
// test can put something of its own between two reads of a verification.
type during struct {
	pgx.Tx
	before func(sql string)
}

func (d during) Begin(ctx context.Context) (pgx.Tx, error) {
	tx, err := d.Tx.Begin(ctx)
	return during{tx, d.before}, err
}

func (d during) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	d.before(sql)
	return d.Tx.Query(ctx, sql, args...)
}

type watched struct {
	db     tenant.Beginner
	before func(sql string)
}

func (w watched) Begin(ctx context.Context) (pgx.Tx, error) {
	tx, err := w.db.Begin(ctx)
	return during{tx, w.before}, err
}

// The runbook says the chain may be verified while the server writes
// (docs/runbooks/RECOVERY.md), and the exit status 3 means "changed". So a
// record that is written while a verification reads must not look like a
// change: everything is read in one snapshot (ADR-024, 감사 3). Here a record
// is committed after the head was read and before the records are, and
// another before the lines of the export are read.
func TestVerificationReadsOneSnapshot(t *testing.T) {
	ctx := context.Background()
	db := testdb.New(t)
	alice := seeded(t, db, "alice", 3)
	queries := 0
	owner := watched{db.Owner, func(sql string) {
		if strings.Contains(sql, "audit_links") {
			queries++
			appendRecords(t, db, alice, 1)
		}
	}}
	var out bytes.Buffer
	cp, err := Export(ctx, owner, alice.TenantID, &out)
	if err != nil {
		t.Fatalf("a record written during the verification was taken for a change: %v", err)
	}
	// One read to verify, one to export: a record went in before each.
	if queries != 2 {
		t.Fatalf("%d reads of the links were watched; the test puts a record before each of two", queries)
	}
	lines := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
	if cp.Count != 4 || len(lines) != 5 || !covers(t, out.Bytes(), cp) {
		t.Fatalf("the export is not of the chain as it was when the verification began: %+v, %d lines", cp, len(lines))
	}
	// Both records are there afterwards, and the chain with them verifies.
	if after, err := Export(ctx, db.Owner, alice.TenantID, nil); err != nil || after.Count != 6 {
		t.Fatalf("afterwards: %+v %v", after, err)
	}
}
