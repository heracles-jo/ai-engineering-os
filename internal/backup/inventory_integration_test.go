//go:build integration

package backup

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/heracles-jo/ai-engineering-os/internal/testdb"
)

// Driver errors may contain connection details and inventory refusals
// may name roles or show catalog lines. Report only fixed reasons, even
// for errors from the separately compiled baseline package.
func inventoryTestError(err error) string {
	for _, reason := range []string{
		"the name of this role needs quotes in SQL",
		"the database is not the one that was sealed",
		"the inventory is incomplete",
		"the manifest is of another format",
		"a sequence moved while pg_dump ran",
		"context deadline exceeded",
		"context canceled",
	} {
		if strings.Contains(err.Error(), reason) {
			return reason
		}
	}
	for errors.Unwrap(err) != nil {
		err = errors.Unwrap(err)
	}
	return fmt.Sprintf("%T (details withheld)", err)
}

func TestInventoryErrorFilter(t *testing.T) {
	for _, reason := range []string{"the name of this role needs quotes in SQL", "the database is not the one that was sealed"} {
		if inventoryTestError(invalid("marker: %s: marker", reason)) != reason {
			t.Fatal("expected only the fixed reason")
		}
	}
	if strings.Contains(inventoryTestError(errors.New("marker")), "marker") {
		t.Fatal("unexpected error text")
	}
}

// Only the archive tools are stand-ins. Database reads every table,
// sequence and catalog line of a migrated database, including the login
// setting itself. The restore drill exercises the real archive tools.
func TestInventoryQuoteAllIdentifiers(t *testing.T) {
	ctx := t.Context()
	db := testdb.New(t)
	cfg, err := pgx.ParseConfig(os.Getenv("AEOS_TEST_DATABASE_URL"))
	if err != nil {
		t.Fatal("cannot read the integration database configuration", inventoryTestError(err))
	}
	cfg.Database = db.Owner.Config().ConnConfig.Database
	connect := func() *pgx.Conn {
		t.Helper()
		c, err := pgx.ConnectConfig(ctx, cfg)
		if err != nil {
			t.Fatal("cannot connect to the disposable database", inventoryTestError(err))
		}
		t.Cleanup(func() { c.Close(context.Background()) })
		return c
	}
	// Only this disposable database. Both captures must see the same
	// pg_db_role_setting row, even when the first session overrides it.
	before := connect()
	if _, err := before.Exec(ctx, "ALTER ROLE CURRENT_USER IN DATABASE "+pgx.Identifier{cfg.Database}.Sanitize()+" SET quote_all_identifiers = on"); err != nil {
		t.Fatal("cannot set the login default", inventoryTestError(err))
	}
	if _, err := before.Exec(ctx, "SET quote_all_identifiers = off"); err != nil {
		t.Fatal("cannot set the baseline session", inventoryTestError(err))
	}
	conn := connect()
	checkLogin := func() {
		t.Helper()
		var value string
		if err := conn.QueryRow(ctx, "SHOW quote_all_identifiers").Scan(&value); err != nil {
			t.Fatal("cannot read the login setting", inventoryTestError(err))
		}
		if value != "on" {
			t.Fatal("the login must have quote_all_identifiers on outside the capture")
		}
	}
	checkLogin()
	dir := t.TempDir()
	config := filepath.Join(dir, "config")
	for _, name := range []string{"repos", "keys"} {
		if err := os.MkdirAll(filepath.Join(config, name), 0700); err != nil {
			t.Fatal(err)
		}
	}
	run := func(ctx context.Context, in io.Reader, out io.Writer, name string, args ...string) error {
		if name == "pg_dump" && args[0] != "--version" {
			_, err := io.WriteString(out, "PGDMPfixture")
			return err
		}
		return tools(ctx, in, out, name, args...)
	}
	// The baseline calls can also be built against b0eca3d (P1-004J evidence).
	old := filepath.Join(dir, "before")
	digest, err := Create(ctx, old, config, "", Database(before, cfg.User, run), run)
	if err != nil {
		t.Fatal("cannot seal the baseline", inventoryTestError(err))
	}
	current := filepath.Join(dir, "current")
	currentDigest, err := Create(ctx, current, config, "", Database(conn, cfg.User, run), run)
	if err != nil {
		t.Fatal("cannot seal with quoting on", inventoryTestError(err))
	}
	checkLogin()
	restored, err := Database(conn, cfg.User, nil)(ctx, nil)
	if err != nil {
		t.Fatal("cannot read the inventory with quoting on", inventoryTestError(err))
	}
	checkLogin()
	sealed, err := verify(ctx, old, digest, &restored)
	if err != nil {
		t.Fatal("the previous set no longer verifies", inventoryTestError(err))
	}
	if err := Verify(ctx, current, currentDigest, &sealed); err != nil {
		t.Fatal("the new set differs from the baseline", inventoryTestError(err))
	}
	// Transaction start is the only field that may differ.
	sealed.Watermark = restored.Watermark
	if !reflect.DeepEqual(sealed, restored) {
		t.Fatal("the inventory changed with quote_all_identifiers")
	}
}
