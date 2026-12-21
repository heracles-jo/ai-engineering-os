//go:build integration

package identity_test

import (
	"testing"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/identity"
	"github.com/heracles-jo/ai-engineering-os/internal/testdb"
)

// Check answers like Authenticate and is not use: a connection that asks
// by itself (the event stream, ADR-019) does not keep a session alive that
// nobody uses.
func TestCheckDoesNotUseTheSession(t *testing.T) {
	db := testdb.New(t)
	svc := newService(t, db)
	user := bootstrap(t, db, svc).UserID
	s := login(t, svc)
	recent := func() int {
		t.Helper()
		return count(t, db.App, s.Scope(), `SELECT count(*) FROM sessions WHERE id = $1 AND last_seen_at > now() - interval '10 seconds'`, s.SessionID)
	}
	age := func(d time.Duration) {
		t.Helper()
		asOwner(t, db, user, `UPDATE sessions SET last_seen_at = now() - make_interval(secs => $2) WHERE id = $1`, s.SessionID, d.Seconds())
	}

	want, err := svc.Authenticate(ctx, s.Token)
	if err != nil {
		t.Fatal(err)
	}
	got, err := svc.Check(ctx, s.Token)
	if err != nil || got != want {
		t.Fatalf("Check = %+v, %v; Authenticate = %+v", got, err, want)
	}

	// One minute before the idle timeout: valid, and still one minute
	// before it however often it is looked at.
	age(identity.IdleTimeout - time.Minute)
	for i := 0; i < 3; i++ {
		if _, err := svc.Check(ctx, s.Token); err != nil {
			t.Fatalf("one minute before the idle timeout: %v", err)
		}
	}
	if recent() != 0 {
		t.Fatal("Check renewed the idle clock")
	}
	// Use does renew it.
	if _, err := svc.Authenticate(ctx, s.Token); err != nil || recent() != 1 {
		t.Fatalf("Authenticate did not renew the idle clock: %v", err)
	}

	// Whatever ends a session for Authenticate ends it for Check.
	age(identity.IdleTimeout + time.Second)
	_, err = svc.Check(ctx, s.Token)
	wantErr(t, "past the idle timeout", err, identity.ErrUnauthenticated)

	s = login(t, svc)
	asOwner(t, db, user, `UPDATE sessions SET expires_at = now() - interval '1 second' WHERE id = $1`, s.SessionID)
	_, err = svc.Check(ctx, s.Token)
	wantErr(t, "past the absolute timeout", err, identity.ErrUnauthenticated)

	s = login(t, svc)
	if err := svc.Logout(ctx, s.Token); err != nil {
		t.Fatal(err)
	}
	_, err = svc.Check(ctx, s.Token)
	wantErr(t, "signed out", err, identity.ErrUnauthenticated)

	for name, token := range map[string]string{"empty": "", "garbage": "garbage", "sql": "' OR 1=1 --"} {
		_, err := svc.Check(ctx, token)
		wantErr(t, name, err, identity.ErrUnauthenticated)
	}
}
