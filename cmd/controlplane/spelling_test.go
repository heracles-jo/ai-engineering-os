package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/dirlock"
	"github.com/heracles-jo/ai-engineering-os/internal/enrollment"
	"github.com/heracles-jo/ai-engineering-os/internal/gateway"
)

// The fourth review's A-N14 and B-M15 (ADR-031): ca init, gateway init,
// prepare and rotate, and serve decide the CA directory once, the same
// way (dirlock.Dir), whatever the spelling. "c/alias/.." is c for every
// one of them, though the system takes it to f, where a gateway
// certificate no command may read as c's lies.
func TestEveryCommandTakesTheCADirectoryAsSpelled(t *testing.T) {
	t.Setenv(envCADir, "")
	sep := string(filepath.Separator)
	for name, spell := range map[string]func(base, c string) string{
		"a link and ..":        func(_, c string) string { return c + sep + "alias" + sep + ".." },
		"a trailing separator": func(_, c string) string { return c + sep },
		"relative":             func(_, _ string) string { return "c" + sep + "alias" + sep + ".." },
		"a link to it":         func(base, _ string) string { return filepath.Join(base, "link") },
	} {
		t.Run(name, func(t *testing.T) {
			base := t.TempDir()
			c, f := filepath.Join(base, "c"), filepath.Join(base, "f")
			if err := os.MkdirAll(filepath.Join(f, "sub"), 0o700); err != nil {
				t.Fatal(err)
			}
			// ca init makes c where the spelling says it is.
			if _, err := run(t, "ca", "init", "--ca-dir", filepath.Join(base, "c")); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(filepath.Join(f, "sub"), filepath.Join(c, "alias")); err != nil {
				t.Skipf("no symbolic links here: %v", err)
			}
			if err := os.Symlink(c, filepath.Join(base, "link")); err != nil {
				t.Fatal(err)
			}
			if _, err := gateway.InitIdentity(f, time.Now()); err != nil {
				t.Fatal(err)
			}
			fRaw, err := os.ReadFile(filepath.Join(f, gateway.IdentityFile))
			if err != nil {
				t.Fatal(err)
			}
			t.Chdir(base)
			spelled := spell(base, c)
			for _, step := range [][]string{{"gateway", "init"}, {"gateway", "prepare"}} {
				if out, err := run(t, append(step, "--ca-dir", spelled)...); err != nil {
					t.Fatalf("%v by %q: %v\n%s", step, spelled, err, out)
				}
			}
			current, err := gateway.LoadIdentity(c, time.Now())
			if err != nil {
				t.Fatal(err)
			}
			next, err := gateway.LoadNextIdentity(c, time.Now())
			if err != nil || next == nil {
				t.Fatalf("c holds no prepared certificate: %v", err)
			}
			// serve decides the directory at its command, and reads c (the
			// fifth review's B-L17: through the command, not beside it).
			o := servedWith(t, "--ca-dir", spelled, "--gateway-addr", "127.0.0.1:0")
			// It serves with the directory as dirlock.Dir decides it: the
			// CA files it reads beside the gateway's (LoadAuthority, which
			// also looks at the directory itself) are c's too.
			if o.caDir != filepath.Clean(spelled) {
				t.Fatalf("serve by %q takes %q", spelled, o.caDir)
			}
			if id, pin, nextPin, err := o.gatewayIdentity(time.Now()); err != nil || id.Pin() != current.Pin() || pin != current.Pin() || nextPin != next.Pin() {
				t.Fatalf("serve by %q: %q %q %v", spelled, pin, nextPin, err)
			}
			if out, err := run(t, "gateway", "rotate", "--ca-dir", spelled); err != nil {
				t.Fatalf("rotate by %q: %v\n%s", spelled, err, out)
			}
			if rotated, err := gateway.LoadIdentity(c, time.Now()); err != nil || rotated.Pin() != next.Pin() {
				t.Fatalf("c after the rotation: %v", err)
			}
			if raw, err := os.ReadFile(filepath.Join(f, gateway.IdentityFile)); err != nil || string(raw) != string(fRaw) {
				t.Fatalf("f's certificate changed: %v", err)
			}
			if _, err := os.Stat(filepath.Join(f, gateway.NextIdentityFile)); !os.IsNotExist(err) {
				t.Fatalf("f holds a prepared certificate: %v", err)
			}
		})
	}
}

// ca init makes a CA directory that does not exist yet where the spelling
// says, as the commands after it find it.
func TestCAInitMakesTheDirectoryAsSpelled(t *testing.T) {
	t.Setenv(envCADir, "")
	base := t.TempDir()
	c, f := filepath.Join(base, "c"), filepath.Join(base, "f")
	for _, dir := range []string{c, filepath.Join(f, "sub")} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(filepath.Join(f, "sub"), filepath.Join(c, "alias")); err != nil {
		t.Skipf("no symbolic links here: %v", err)
	}
	sep := string(filepath.Separator)
	spelled := c + sep + "alias" + sep + ".." + sep + "new"
	if out, err := run(t, "ca", "init", "--ca-dir", spelled); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if _, err := os.Stat(filepath.Join(c, "new", "ca.pem")); err != nil {
		t.Fatalf("c/new: %v", err)
	}
	if _, err := os.Stat(filepath.Join(f, "new")); !os.IsNotExist(err) {
		t.Fatalf("f/new: %v", err)
	}
	if out, err := run(t, "gateway", "init", "--ca-dir", spelled); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if _, err := os.Stat(filepath.Join(c, "new", gateway.IdentityFile)); err != nil {
		t.Fatalf("c/new: %v", err)
	}
}

// B-M16 of the fourth review: serve reads its certificates under the lock
// prepare and rotate take, so it waits while one of them runs.
func TestServeWaitsForTheCertificateCommands(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "ca")
	if _, err := enrollment.InitAuthority(dir, time.Now()); err != nil {
		t.Fatal(err)
	}
	if _, err := gateway.InitIdentity(dir, time.Now()); err != nil {
		t.Fatal(err)
	}
	unlock, err := dirlock.Lock(context.Background(), dir, "gateway.lock")
	if err != nil {
		t.Fatal(err)
	}
	read := make(chan error, 1)
	go func() {
		o := serveOptions{caDir: dir, gatewayAddr: "127.0.0.1:0"}
		_, _, _, err := o.gatewayIdentity(time.Now())
		read <- err
	}()
	// A server that does not wait reads well within this.
	select {
	case err := <-read:
		unlock()
		t.Fatalf("serve read the certificates while the lock was held: %v", err)
	case <-time.After(300 * time.Millisecond):
	}
	unlock()
	select {
	case err := <-read:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(30 * time.Second):
		t.Fatal("serve did not read once the lock was free")
	}
}

// servedWith runs serve's command with args and returns the options it
// would serve with; nothing is served.
func servedWith(t *testing.T, args ...string) serveOptions {
	t.Helper()
	var got serveOptions
	saved := serveWith
	serveWith = func(_ context.Context, o serveOptions) error { got = o; return nil }
	t.Cleanup(func() { serveWith = saved })
	if out, err := run(t, append([]string{"serve"}, args...)...); err != nil {
		t.Fatalf("serve %v: %v\n%s", args, err, out)
	}
	return got
}
