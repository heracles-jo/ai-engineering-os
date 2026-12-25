package backup

import (
	"bytes"
	"context"
	_ "embed"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/heracles-jo/ai-engineering-os/internal/configspec"
)

//go:embed catalog.sql
var catalogSQL string

type revision struct {
	configspec.Record
	KeyID     string
	Signature []byte
}

// Inventory is what one database held at one snapshot: the rows of every
// table, the objects and roles that keep tenants apart, and the signed
// revisions. A restored database must yield the same one.
type Inventory struct {
	Postgres  int       // server_version_num
	Schema    int64     // the last applied migration
	Watermark time.Time // start of the transaction that read all of this
	// Tables is the SHA-256 over the rows of each ordinary table outside
	// the system schemas, by its quoted name.
	Tables map[string]string
	// Catalog is sorted lines of text by section (catalog.sql, and
	// "sequences" with their state). The value of a custom setting
	// (a name with a dot) is there as its SHA-256 only.
	Catalog   map[string][]string
	Revisions []revision
}

// Run starts pg_dump or pg_restore and waits for it. Only how the program
// of that name is reached is the caller's: the arguments are decided here.
type Run func(ctx context.Context, stdin io.Reader, stdout io.Writer, name string, args ...string) error

// Capture reads one state of a database: its inventory and, when dump is
// not nil, the pg_dump archive of the same state.
type Capture func(ctx context.Context, dump io.Writer) (Inventory, error)

// Both sessions print values the same way. row_security = off makes
// PostgreSQL refuse a query that row security would filter: a filtered
// inventory is incomplete and none is returned (pg_dump does the same).
// jit = off is for speed alone: compiling the catalog query takes a
// hundred times what running it does.
var session = []string{
	"SET LOCAL row_security = off",
	"SET LOCAL jit = off",
	"SET LOCAL search_path = pg_catalog",
	"SET LOCAL quote_all_identifiers = off", // quote_ident must quote only names that need it.
	"SET LOCAL timezone = 'UTC'",
	"SET LOCAL bytea_output = 'hex'",
	"SET LOCAL datestyle = 'ISO, YMD'",
	"SET LOCAL intervalstyle = 'postgres'",
	"SET LOCAL extra_float_digits = 1",
}

const (
	userSchema   = `n.nspname <> 'information_schema' AND n.nspname !~ '^pg_'`
	tablesSQL    = `SELECT n.nspname, c.relname FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace WHERE c.relkind = 'r' AND ` + userSchema
	sequencesSQL = `SELECT n.nspname, c.relname, format('type=%s start=%s increment=%s max=%s min=%s cache=%s cycle=%s',
    format_type(s.seqtypid, NULL), s.seqstart, s.seqincrement, s.seqmax, s.seqmin, s.seqcache, s.seqcycle)
  FROM pg_sequence s JOIN pg_class c ON c.oid = s.seqrelid JOIN pg_namespace n ON n.oid = c.relnamespace WHERE ` + userSchema
	// Every revision, also one whose scope is gone: a join that dropped it
	// would seal a set that does not know the revision.
	revisionsSQL = `SELECT r.tenant_id::text, r.scope_id::text, coalesce(s.kind::text, ''), r.id::text, r.seq, coalesce(p.id::text, ''),
    r.git_commit, r.manifest_hash, r.policy_version, r.key_id, r.signature
  FROM public.config_revisions r LEFT JOIN public.config_scopes s ON (r.tenant_id, r.scope_id) = (s.tenant_id, s.id)
  LEFT JOIN public.config_revisions p ON (r.tenant_id, r.scope_id, r.parent_seq) = (p.tenant_id, p.scope_id, p.seq)
  ORDER BY r.tenant_id, r.scope_id, r.seq`
)

// Database reads the database of conn as role, in one read-only
// transaction with one snapshot. The archive comes from pg_dump under that
// same snapshot (pg_export_snapshot, pg_dump --snapshot), so a write that
// commits while this runs is in neither or, were it to reach one of them,
// in both. pg_dump connects on its own: it must reach the same database,
// or PostgreSQL does not know the snapshot and the dump fails. Sequences
// are not part of a snapshot: they are read before and after the dump and
// must not have moved.
func Database(conn *pgx.Conn, role string, run Run) Capture {
	return func(ctx context.Context, dump io.Writer) (inv Inventory, err error) {
		tx, err := conn.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
		if err != nil {
			return inv, fmt.Errorf("backup: begin: %w", err)
		}
		// Read only: there is nothing to commit.
		defer tx.Rollback(context.WithoutCancel(ctx))
		for _, stmt := range append([]string{"SET LOCAL ROLE " + pgx.Identifier{role}.Sanitize()}, session...) {
			if _, err = tx.Exec(ctx, stmt); err != nil {
				return inv, fmt.Errorf("backup: %s: %w", strings.SplitN(stmt, " =", 2)[0], err)
			}
		}
		var snapshot string
		err = tx.QueryRow(ctx, `SELECT pg_export_snapshot(), current_setting('server_version_num')::int, transaction_timestamp(),
			(SELECT version_id FROM public.goose_db_version WHERE is_applied ORDER BY id DESC LIMIT 1)`).
			Scan(&snapshot, &inv.Postgres, &inv.Watermark, &inv.Schema)
		if err != nil {
			return inv, fmt.Errorf("backup: read the schema version: %w", err)
		}
		inv.Watermark = inv.Watermark.UTC()

		names, err := pairs(ctx, tx, tablesSQL)
		if err != nil {
			return inv, err
		}
		inv.Tables = map[string]string{}
		for _, name := range names {
			var digest string
			err = tx.QueryRow(ctx, `SELECT encode(sha256(coalesce(string_agg(h, ''::bytea ORDER BY h), ''::bytea)), 'hex')
				FROM (SELECT sha256(convert_to(to_jsonb(t)::text, 'UTF8')) AS h FROM `+name[0]+` AS t) AS hashed`).Scan(&digest)
			if err != nil {
				return inv, fmt.Errorf("backup: read table %s: %w", name[0], err)
			}
			inv.Tables[name[0]] = digest
		}

		inv.Catalog = map[string][]string{}
		rows, err := tx.Query(ctx, catalogSQL)
		if err != nil {
			return inv, fmt.Errorf("backup: read the catalog: %w", err)
		}
		var section, line string
		_, err = pgx.ForEachRow(rows, []any{&section, &line}, func() error {
			inv.Catalog[section] = append(inv.Catalog[section], line)
			return nil
		})
		if err != nil {
			return inv, fmt.Errorf("backup: read the catalog: %w", err)
		}
		for _, lines := range inv.Catalog {
			slices.Sort(lines)
		}
		if inv.Catalog["sequences"], err = sequences(ctx, tx); err != nil {
			return inv, err
		}

		inv.Revisions = []revision{}
		rows, err = tx.Query(ctx, revisionsSQL)
		if err != nil {
			return inv, fmt.Errorf("backup: read the revisions: %w", err)
		}
		var r revision
		var hash []byte
		_, err = pgx.ForEachRow(rows, []any{&r.TenantID, &r.ScopeID, &r.Kind, &r.RevisionID, &r.Seq, &r.ParentID,
			&r.GitCommit, &hash, &r.PolicyVersion, &r.KeyID, &r.Signature}, func() error {
			if r.Kind == "" {
				return invalid("revision %s has no scope: the database is damaged", r.RevisionID)
			}
			if copy(r.ManifestHash[:], hash) != len(r.ManifestHash) || len(hash) != len(r.ManifestHash) {
				return invalid("revision %s has no SHA-256 of its manifest", r.RevisionID)
			}
			r.Signature = bytes.Clone(r.Signature)
			inv.Revisions = append(inv.Revisions, r)
			return nil
		})
		if err != nil {
			return inv, fmt.Errorf("backup: read the revisions: %w", err)
		}

		if dump != nil {
			if run == nil {
				return inv, errors.New("backup: no pg_dump")
			}
			if err = run(ctx, nil, dump, "pg_dump", dumpArgs(role, snapshot)...); err != nil {
				return inv, fmt.Errorf("backup: pg_dump: %w", err)
			}
			after, err := sequences(ctx, tx)
			if err != nil {
				return inv, err
			}
			if !slices.Equal(after, inv.Catalog["sequences"]) {
				return inv, invalid("a sequence moved while pg_dump ran: something still writes to the database")
			}
		}
		return inv, inv.valid()
	}
}

// dumpArgs never holds a password and never lets pg_dump ask for one: the
// connection comes from the environment (PGHOST, PGPASSFILE, PGSERVICE).
func dumpArgs(role, snapshot string) []string {
	return []string{"--format=custom", "--no-password", "--role=" + role, "--snapshot=" + snapshot}
}

// pairs returns the quoted schema-qualified names a query lists, and what
// else it says of each.
func pairs(ctx context.Context, tx pgx.Tx, query string) ([][2]string, error) {
	rows, err := tx.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("backup: list relations: %w", err)
	}
	defer rows.Close()
	var out [][2]string
	for rows.Next() {
		values, err := rows.Values()
		if err != nil {
			return nil, fmt.Errorf("backup: list relations: %w", err)
		}
		item := [2]string{pgx.Identifier{values[0].(string), values[1].(string)}.Sanitize()}
		if len(values) > 2 {
			item[1] = values[2].(string)
		}
		out = append(out, item)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("backup: list relations: %w", err)
	}
	return out, nil
}

func sequences(ctx context.Context, tx pgx.Tx) ([]string, error) {
	names, err := pairs(ctx, tx, sequencesSQL)
	if err != nil {
		return nil, err
	}
	lines := []string{}
	for _, name := range names {
		var last int64
		var called bool
		if err = tx.QueryRow(ctx, "SELECT last_value, is_called FROM "+name[0]).Scan(&last, &called); err != nil {
			return nil, fmt.Errorf("backup: read sequence %s: %w", name[0], err)
		}
		lines = append(lines, fmt.Sprintf("%s %s last=%d called=%t", name[0], name[1], last, called))
	}
	slices.Sort(lines)
	return lines, nil
}

func (inv Inventory) valid() error {
	switch {
	case inv.Postgres/10000 != 18:
		return invalid("PostgreSQL %d is not version 18", inv.Postgres)
	case inv.Schema < 6 || inv.Watermark.IsZero() || len(inv.Tables) == 0 || len(inv.Catalog) == 0 || inv.Revisions == nil:
		return invalid("the inventory is incomplete")
	}
	for _, r := range inv.Revisions {
		if !r.Valid() || !publicName.MatchString(strings.TrimPrefix(r.KeyID, "sha256:")+".pub") || !strings.HasPrefix(r.KeyID, "sha256:") {
			return invalid("revision %s is malformed", r.RevisionID)
		}
	}
	// Every role a line of the catalog names has a line of its own in
	// "roles", which begins with its name as quote_ident gives it
	// (catalog.sql): one that needs quotes begins with a quote. Such a name
	// may hold a space or " by ", and a line that names it may be read in two
	// ways, by backup roles and by whoever makes it again (5th review M13,
	// B-M2). Only names that need no quotes are sealed.
	for _, line := range inv.Catalog["roles"] {
		if strings.HasPrefix(line, `"`) {
			return invalid("roles: %s: the name of this role needs quotes in SQL, and RECOVERY.md makes again only roles whose names need none (lowercase letters, digits and _, no keyword): rename the role before the backup", abbreviate(line))
		}
	}
	for _, line := range inv.Catalog["privileges"] {
		if strings.HasPrefix(line, "parameter ") && !parameterGrant.MatchString(line) {
			return invalid("privileges: %s: not a grant on a server parameter that RECOVERY.md can make again", abbreviate(line))
		}
	}
	return nil
}

// differences says in which respects a database is not the one that was
// sealed: names of tables, lines of the catalog. No row content.
func (inv Inventory) differences(restored Inventory) []string {
	var out []string
	if inv.Postgres != restored.Postgres {
		out = append(out, fmt.Sprintf("PostgreSQL version: sealed %d, database %d", inv.Postgres, restored.Postgres))
	}
	if inv.Schema != restored.Schema {
		out = append(out, fmt.Sprintf("schema version: sealed %d, database %d", inv.Schema, restored.Schema))
	}
	var tables []string
	for name, digest := range inv.Tables {
		if got, ok := restored.Tables[name]; !ok || got != digest {
			tables = append(tables, name)
		}
	}
	for name := range restored.Tables {
		if _, ok := inv.Tables[name]; !ok {
			tables = append(tables, name)
		}
	}
	slices.Sort(tables)
	if len(tables) != 0 {
		out = append(out, "rows of "+strings.Join(tables, ", "))
	}
	var sections []string
	for name := range inv.Catalog {
		sections = append(sections, name)
	}
	for name := range restored.Catalog {
		if _, ok := inv.Catalog[name]; !ok {
			sections = append(sections, name)
		}
	}
	slices.Sort(sections)
	for _, name := range sections {
		sealed, got := inv.Catalog[name], restored.Catalog[name]
		if slices.Equal(sealed, got) {
			continue
		}
		var lines []string
		for _, side := range []struct {
			label    string
			a, b     []string
			possible int
		}{{"only in the sealed set: ", sealed, got, 3}, {"only in the database: ", got, sealed, 3}} {
			for _, line := range side.a {
				if _, found := slices.BinarySearch(side.b, line); !found && side.possible > 0 {
					side.possible--
					lines = append(lines, side.label+abbreviate(line))
				}
			}
		}
		out = append(out, name+": "+strings.Join(lines, "; "))
	}
	if !slices.EqualFunc(inv.Revisions, restored.Revisions, func(a, b revision) bool {
		return a.Record == b.Record && a.KeyID == b.KeyID && bytes.Equal(a.Signature, b.Signature)
	}) {
		out = append(out, "signed revisions")
	}
	return out
}

func abbreviate(line string) string {
	line = strings.Join(strings.Fields(line), " ")
	if len(line) > 200 {
		line = line[:200] + "…"
	}
	return line
}
