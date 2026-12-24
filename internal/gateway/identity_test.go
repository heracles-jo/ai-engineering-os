package gateway

import (
	"context"
	"crypto"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/dirlock"
	"github.com/heracles-jo/ai-engineering-os/internal/keyfile"
)

func caDir(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "ca")
	if err := keyfile.MakeDir(dir); err != nil {
		t.Fatal(err)
	}
	return dir
}

// ADR-013: the gateway's own certificate is a server certificate that
// vouches for nothing, in a file only its owner can read, and a Worker
// trusts it by its fingerprint.
func TestInitIdentity(t *testing.T) {
	dir := caDir(t)
	id, err := InitIdentity(dir, testNow)
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, IdentityFile)
	if info, err := os.Stat(file); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("%s: %v, mode %v; want 0600", IdentityFile, err, info.Mode().Perm())
	}
	leaf := id.leaf
	if leaf.IsCA || leaf.KeyUsage&x509.KeyUsageCertSign != 0 {
		t.Error("the gateway certificate can sign certificates")
	}
	if len(leaf.ExtKeyUsage) != 1 || leaf.ExtKeyUsage[0] != x509.ExtKeyUsageServerAuth {
		t.Errorf("extended key usage = %v, want server authentication only", leaf.ExtKeyUsage)
	}
	// A certificate keeps whole seconds.
	if life := leaf.NotAfter.Sub(testNow); !leaf.NotBefore.Before(testNow) || life > identityLifetime || life < identityLifetime-time.Second {
		t.Errorf("validity %s to %s", leaf.NotBefore, leaf.NotAfter)
	}
	pin := id.Pin()
	if pin != "sha256:"+id.Fingerprint() || len(pin) != len("sha256:")+64 || pin != Pin(leaf) {
		t.Errorf("Pin = %q, Fingerprint = %q", pin, id.Fingerprint())
	}
	if !id.NotAfter().Equal(leaf.NotAfter) {
		t.Error("NotAfter is not the certificate's")
	}

	// The listener: TLS 1.3, its own certificate, and a client certificate
	// that is optional but must chain to the Worker CA when given.
	ca := newTestCA(t)
	cfg := id.TLSConfig(ca.pool())
	if cfg.MinVersion != tls.VersionTLS13 || cfg.ClientAuth != tls.VerifyClientCertIfGiven || cfg.ClientCAs == nil {
		t.Errorf("TLS config: min version %x, client auth %v", cfg.MinVersion, cfg.ClientAuth)
	}
	if len(cfg.Certificates) != 1 || cfg.Certificates[0].Leaf != leaf {
		t.Error("the listener does not present the gateway certificate")
	}

	// A second init refuses and leaves the certificate alone.
	if _, err := InitIdentity(dir, testNow); err != ErrIdentityExists {
		t.Fatalf("a second init: %v, want ErrIdentityExists", err)
	}
	again, err := LoadIdentity(dir, testNow)
	if err != nil || again.Pin() != pin {
		t.Fatalf("after a refused init: %v, pin %q", err, again.Pin())
	}

	// Rotation gives another certificate and another key.
	rotated, prepared, err := RotateIdentity(dir, at(testNow.Add(time.Hour)))
	if err != nil || prepared {
		t.Fatalf("rotate: prepared=%v, %v", prepared, err)
	}
	if rotated.Pin() == pin || rotated.leaf.PublicKey.(interface{ Equal(crypto.PublicKey) bool }).Equal(leaf.PublicKey) {
		t.Error("rotation kept the certificate or the key")
	}
	if info, _ := os.Stat(file); info.Mode().Perm() != 0o600 {
		t.Errorf("after rotation the file has mode %v", info.Mode().Perm())
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 1 {
		t.Errorf("the directory holds %d entries, want only %s", len(entries), IdentityFile)
	}
}

func TestLoadIdentityRefusals(t *testing.T) {
	dir := caDir(t)
	if _, err := LoadIdentity(dir, testNow); err == nil || !strings.Contains(err.Error(), "gateway init") {
		t.Fatalf("no certificate: %v", err)
	}
	if _, _, err := RotateIdentity(dir, at(testNow)); err == nil {
		t.Fatal("rotating a certificate that does not exist succeeded")
	}
	if _, err := InitIdentity(dir, testNow); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, IdentityFile)

	// Outside its validity period it is refused, and rotation is the way out.
	for name, at := range map[string]time.Time{
		"expired":       testNow.Add(identityLifetime),
		"not yet valid": testNow.Add(-time.Hour),
	} {
		if _, err := LoadIdentity(dir, at); err == nil || !strings.Contains(err.Error(), "not valid now") {
			t.Errorf("%s: %v", name, err)
		}
	}
	if fresh, _, err := RotateIdentity(dir, at(testNow.Add(identityLifetime+time.Hour))); err != nil {
		t.Errorf("rotating an expired certificate: %v", err)
	} else if _, err := LoadIdentity(dir, fresh.NotAfter().Add(-time.Hour)); err != nil {
		t.Errorf("the certificate after rotating an expired one: %v", err)
	}

	// A file others can read is refused, by load and by rotate.
	if err := os.Chmod(file, 0o640); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadIdentity(dir, testNow); err == nil || !strings.Contains(err.Error(), "0600") {
		t.Errorf("an exposed file: %v", err)
	}
	if _, _, err := RotateIdentity(dir, at(testNow)); err == nil {
		t.Error("an exposed file was rotated")
	}

	// What is in the file must be what init writes.
	ca := newTestCA(t)
	certPEM, keyPEM := ca.server(t)
	_, clientPEM, clientKey := ca.issue(t, &x509.Certificate{
		Subject: pkix.Name{CommonName: "client"}, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
	})
	_, _, otherKey := ca.issue(t, &x509.Certificate{Subject: pkix.Name{CommonName: "other"}})
	own, err := newIdentity(testNow)
	if err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string][]byte{
		"a certificate an authority signed": append(append([]byte{}, certPEM...), keyPEM...),
		"a client certificate":              append(append([]byte{}, clientPEM...), clientKey...),
		"a key of another certificate":      append(append([]byte{}, certPEM...), otherKey...),
		"no key":                            certPEM,
		"not PEM":                           []byte("gateway"),
		"two certificates":                  append(append([]byte{}, certPEM...), own...),
	} {
		if err := keyfile.Replace(file, content); err != nil {
			t.Fatal(err)
		}
		if _, err := LoadIdentity(dir, testNow); err == nil {
			t.Errorf("%s: loaded", name)
		} else if strings.Contains(err.Error(), "PRIVATE KEY") || strings.Contains(err.Error(), "BEGIN") {
			t.Errorf("%s: the error quotes the file: %v", name, err)
		}
	}
}

// A certificate from an authority Workers trust is verified by name, so it
// has no pin and must be one a Worker can verify.
func TestLoadOperatorIdentity(t *testing.T) {
	dir := caDir(t)
	ca := newTestCA(t)
	certPEM, keyPEM := ca.server(t)
	certFile, keyFile := filepath.Join(dir, "tls.crt"), filepath.Join(dir, "tls.key")
	write := func(cert, key []byte) {
		t.Helper()
		// The certificate is public and may be readable by anyone.
		if err := os.WriteFile(certFile, cert, 0o644); err != nil {
			t.Fatal(err)
		}
		if err := keyfile.Replace(keyFile, key); err != nil {
			t.Fatal(err)
		}
	}
	write(certPEM, keyPEM)
	id, err := LoadOperatorIdentity(certFile, keyFile, testNow)
	if err != nil {
		t.Fatal(err)
	}
	if id.Pin() != "" {
		t.Errorf("an operator's certificate has pin %q, want none", id.Pin())
	}
	if id.Fingerprint() == "" || id.TLSConfig(ca.pool()).Certificates[0].Leaf.Subject.CommonName != "gateway.test" {
		t.Error("the identity is not the operator's certificate")
	}

	if err := os.Chmod(keyFile, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadOperatorIdentity(certFile, keyFile, testNow); err == nil || !strings.Contains(err.Error(), "0600") {
		t.Errorf("a key file others can read: %v", err)
	}
	if _, err := LoadOperatorIdentity(certFile, filepath.Join(dir, "none.key"), testNow); err == nil {
		t.Error("a missing key file was accepted")
	}
	if _, err := LoadOperatorIdentity(filepath.Join(dir, "none.crt"), keyFile, testNow); err == nil {
		t.Error("a missing certificate file was accepted")
	}

	own, err := newIdentity(testNow)
	if err != nil {
		t.Fatal(err)
	}
	_, clientPEM, clientKey := ca.issue(t, &x509.Certificate{
		Subject: pkix.Name{CommonName: "client"}, DNSNames: []string{"gateway.test"},
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
	})
	_, namelessPEM, namelessKey := ca.issue(t, &x509.Certificate{
		Subject: pkix.Name{CommonName: "gateway.test"}, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	})
	_, expiredPEM, expiredKey := ca.issue(t, &x509.Certificate{
		Subject: pkix.Name{CommonName: "gateway.test"}, DNSNames: []string{"gateway.test"},
		NotBefore: testNow.Add(-2 * time.Hour), NotAfter: testNow.Add(-time.Hour),
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	})
	_, _, otherKey := ca.issue(t, &x509.Certificate{Subject: pkix.Name{CommonName: "other"}})
	for name, files := range map[string][2][]byte{
		"a self-signed certificate":        {own, own},
		"a client certificate":             {clientPEM, clientKey},
		"a certificate that names no host": {namelessPEM, namelessKey},
		"an expired certificate":           {expiredPEM, expiredKey},
		"a key of another certificate":     {certPEM, otherKey},
	} {
		write(files[0], files[1])
		if _, err := LoadOperatorIdentity(certFile, keyFile, testNow); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

// A rotation prepared ahead (ADR-031): the next certificate waits beside
// the one in use, its pin is known before the switch, and rotate puts that
// very certificate in place.
func TestPreparedRotation(t *testing.T) {
	dir := caDir(t)
	if _, err := PrepareIdentity(dir, at(testNow)); err == nil {
		t.Fatal("prepared a rotation with no certificate in use")
	}
	current, err := InitIdentity(dir, testNow)
	if err != nil {
		t.Fatal(err)
	}
	if next, err := LoadNextIdentity(dir, testNow); err != nil || next != nil {
		t.Fatalf("no rotation prepared: %v, %v", next, err)
	}
	next, err := PrepareIdentity(dir, at(testNow))
	if err != nil {
		t.Fatal(err)
	}
	if next.Pin() == "" || next.Pin() == current.Pin() {
		t.Fatalf("the prepared pin %q", next.Pin())
	}
	if info, err := os.Stat(filepath.Join(dir, NextIdentityFile)); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("the prepared file: %v, %v", info, err)
	}
	if _, err := PrepareIdentity(dir, at(testNow)); err != ErrNextExists {
		t.Fatalf("a second prepare: %v", err)
	}
	if again, err := LoadNextIdentity(dir, testNow); err != nil || again.Pin() != next.Pin() {
		t.Fatalf("loading the prepared one: %v", err)
	}
	// The one in use is untouched until the rotation.
	if still, err := LoadIdentity(dir, testNow); err != nil || still.Pin() != current.Pin() {
		t.Fatalf("the certificate in use after prepare: %v", err)
	}
	// Exposed, it is refused.
	if err := os.Chmod(filepath.Join(dir, NextIdentityFile), 0o640); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadNextIdentity(dir, testNow); err == nil {
		t.Fatal("an exposed prepared file was loaded")
	}
	if _, _, err := RotateIdentity(dir, at(testNow)); err == nil {
		t.Fatal("rotated to an exposed prepared file")
	}
	if err := os.Chmod(filepath.Join(dir, NextIdentityFile), 0o600); err != nil {
		t.Fatal(err)
	}
	// Outside its validity it is refused too.
	if _, err := LoadNextIdentity(dir, testNow.Add(identityLifetime)); err == nil {
		t.Fatal("an expired prepared certificate was loaded")
	}
	if _, _, err := RotateIdentity(dir, at(testNow.Add(identityLifetime))); err == nil {
		t.Fatal("rotated to an expired prepared certificate")
	}
	if still, err := LoadIdentity(dir, testNow); err != nil || still.Pin() != current.Pin() {
		t.Fatalf("a refused rotation changed the certificate in use: %v", err)
	}
	rotated, prepared, err := RotateIdentity(dir, at(testNow.Add(time.Hour)))
	if err != nil || !prepared || rotated.Pin() != next.Pin() {
		t.Fatalf("rotate: prepared=%v same=%v %v", prepared, rotated != nil && rotated.Pin() == next.Pin(), err)
	}
	if _, err := os.Stat(filepath.Join(dir, NextIdentityFile)); !os.IsNotExist(err) {
		t.Fatalf("the prepared file stays after the rotation: %v", err)
	}
	// With nothing prepared, rotate makes a new one as before.
	fresh, prepared, err := RotateIdentity(dir, at(testNow.Add(2*time.Hour)))
	if err != nil || prepared || fresh.Pin() == next.Pin() {
		t.Fatalf("rotate with nothing prepared: prepared=%v %v", prepared, err)
	}
}

// What prepare returns is the certificate it wrote, though a rotation may
// take the file before prepare returns (B-L1): it is never nil without an
// error.
func TestPrepareReturnsWhatItWrote(t *testing.T) {
	dir := caDir(t)
	if _, err := InitIdentity(dir, testNow); err != nil {
		t.Fatal(err)
	}
	next, err := PrepareIdentity(dir, at(testNow))
	if err != nil || next == nil {
		t.Fatalf("prepare: %v, %v", next, err)
	}
	// The rotation that took it presents what prepare said.
	rotated, prepared, err := RotateIdentity(dir, at(testNow))
	if err != nil || !prepared || rotated.Pin() != next.Pin() {
		t.Fatalf("rotate: %v, %v", prepared, err)
	}
	// And an expired prepared certificate cannot be loaded, though it
	// was written.
	if _, err := PrepareIdentity(dir, at(testNow.Add(-identityLifetime-time.Hour))); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadNextIdentity(dir, testNow); err == nil {
		t.Fatal("an expired prepared certificate was loaded")
	}
}

// B-L5 of the second review and of the third (A-N9): a rotation removes
// the prepared certificate it read and put in place, and no other. A
// rotation and a preparation started while it runs, after it read the
// prepared certificate or just before it removes it, wait for it; the
// preparation that follows stays, for the rotation after.
func TestRotationRemovesOnlyWhatItRead(t *testing.T) {
	for name, hook := range map[string]*func(){
		"after the reading":  &rotationRead,
		"before the removal": &rotationRemoving,
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				dir := caDir(t)
				if _, err := InitIdentity(dir, testNow); err != nil {
					t.Fatal(err)
				}
				first, err := PrepareIdentity(dir, at(testNow))
				if err != nil {
					t.Fatal(err)
				}
				var second *Identity
				others := make(chan error, 1)
				*hook = func() {
					*hook = func() {}
					reached := observeIdentityWait(t)
					// Meanwhile: another rotation, and another preparation.
					go func() {
						if _, _, err := RotateIdentity(dir, at(testNow)); err != nil {
							others <- err
							return
						}
						var err error
						second, err = PrepareIdentity(dir, at(testNow))
						others <- err
					}()
					checkIdentityWait(t, reached, others)
				}
				t.Cleanup(func() { *hook = func() {} })
				rotated, prepared, err := RotateIdentity(dir, at(testNow))
				if err != nil || !prepared || rotated.Pin() != first.Pin() {
					t.Fatalf("rotate: prepared=%v, the first=%v, %v", prepared, rotated != nil && rotated.Pin() == first.Pin(), err)
				}
				if err := <-others; err != nil {
					t.Fatalf("the others: %v", err)
				}
				next, err := LoadNextIdentity(dir, testNow)
				if err != nil || next == nil || second == nil || next.Pin() != second.Pin() {
					t.Fatalf("the certificate prepared meanwhile: %v, %v", next, err)
				}
			})
		})
	}
}

// B-M16 of the fourth review: a server that starts reads the certificate
// in use and the one prepared at one moment. A rotation that runs while it
// reads waits for it: the server does not present the old certificate
// while telling Workers that none is prepared.
func TestAServerReadsTheCertificatesOfOneMoment(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		dir := caDir(t)
		old, err := InitIdentity(dir, testNow)
		if err != nil {
			t.Fatal(err)
		}
		prepared, err := PrepareIdentity(dir, at(testNow))
		if err != nil {
			t.Fatal(err)
		}
		rotated := make(chan error, 1)
		identitiesRead = func() {
			identitiesRead = func() {}
			reached := observeIdentityWait(t)
			go func() { _, _, err := RotateIdentity(dir, at(testNow)); rotated <- err }()

			checkIdentityWait(t, reached, rotated)
		}
		t.Cleanup(func() { identitiesRead = func() {} })
		current, next, err := LoadIdentities(dir, at(testNow))
		if err != nil {
			t.Fatal(err)
		}
		if current.Pin() != old.Pin() || next == nil || next.Pin() != prepared.Pin() {
			t.Fatalf("read: the old one %v, the prepared one %v", current.Pin() == old.Pin(), next != nil && next.Pin() == prepared.Pin())
		}
		if err := <-rotated; err != nil {
			t.Fatal(err)
		}
		if current, next, err := LoadIdentities(dir, at(testNow)); err != nil || current.Pin() != prepared.Pin() || next != nil {
			t.Fatalf("after the rotation: %v, %v, %v", current, next, err)
		}
	})
}

// Only the competing rotation runs in the background. Once it has
// entered lockIdentitiesAt, its only durable block before returning
// is the retry timer in dirlock.Lock. Wait does not advance that timer.
func observeIdentityWait(t *testing.T) *atomic.Bool {
	var reached atomic.Bool
	identitiesLocking = func() { reached.Store(true) }
	t.Cleanup(func() { identitiesLocking = func() {} })
	return &reached
}

func checkIdentityWait(t *testing.T, reached *atomic.Bool, result chan error) {
	t.Helper()
	synctest.Wait()
	if !reached.Load() {
		t.Error("rotation did not try the directory lock")
	}
	select {
	case err := <-result:
		t.Errorf("rotation returned while the lock was held: %v", err)
		result <- err
	default:
	}
}

// Claude's L1 of the fourth review: prepare, rotate and a server that
// starts each take the lock of the CA directory, and say so when another
// holds it for longer than they wait. A preparation that does not wait
// writes nothing.
func TestTheCertificateCommandsTakeTheLock(t *testing.T) {
	dir := caDir(t)
	if _, err := InitIdentity(dir, testNow); err != nil {
		t.Fatal(err)
	}
	unlock, err := dirlock.Lock(context.Background(), dir, "gateway.lock")
	if err != nil {
		t.Fatal(err)
	}
	defer unlock()
	wait := identityLockWait
	identityLockWait = 50 * time.Millisecond
	t.Cleanup(func() { identityLockWait = wait })
	if _, err := PrepareIdentity(dir, at(testNow)); !errors.Is(err, ErrIdentityBusy) {
		t.Errorf("prepare: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, NextIdentityFile)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("prepare wrote without the lock: %v", err)
	}
	if _, _, err := RotateIdentity(dir, at(testNow)); !errors.Is(err, ErrIdentityBusy) {
		t.Errorf("rotate: %v", err)
	}
	if _, _, err := LoadIdentities(dir, at(testNow)); !errors.Is(err, ErrIdentityBusy) {
		t.Errorf("a server that starts: %v", err)
	}
}

// B-L18 of the fifth and sixth reviews: an operation that waited for the
// lock checks validity by the clock read once it holds the lock, not by a
// time read before. The clock here stands before the certificate expires
// while the operation waits for the lock, and after once it is known to
// wait: a rotation then refuses the prepared certificate, which expired
// meanwhile, and keeps the one in use; a server that starts refuses the
// one in use, which expired meanwhile. Nothing here waits for a set time.
func TestAnOperationThatWaitedChecksTheTimeItGotTheLock(t *testing.T) {
	for name, tt := range map[string]struct {
		expires func(current, prepared *Identity) time.Time
		op      func(dir string, clock func() time.Time) error
	}{
		"rotate": {
			expires: func(_, prepared *Identity) time.Time { return prepared.NotAfter() },
			op: func(dir string, clock func() time.Time) error {
				_, _, err := RotateIdentity(dir, clock)
				return err
			},
		},
		"a server that starts": {
			expires: func(current, _ *Identity) time.Time { return current.NotAfter() },
			op: func(dir string, clock func() time.Time) error {
				_, _, err := LoadIdentities(dir, clock)
				return err
			},
		},
	} {
		t.Run(name, func(t *testing.T) {
			dir := caDir(t)
			current, err := InitIdentity(dir, testNow)
			if err != nil {
				t.Fatal(err)
			}
			// Prepared later than the one in use: it expires later too.
			prepared, err := PrepareIdentity(dir, at(testNow.Add(time.Hour)))
			if err != nil {
				t.Fatal(err)
			}
			expires := tt.expires(current, prepared)
			var now atomic.Pointer[time.Time]
			before, after := expires.Add(-time.Minute), expires.Add(time.Minute)
			now.Store(&before)
			clock := func() time.Time { return *now.Load() }
			unlock, err := dirlock.Lock(context.Background(), dir, "gateway.lock")
			if err != nil {
				t.Fatal(err)
			}
			waiting := make(chan struct{})
			identitiesLocking = func() { close(waiting) }
			done := make(chan error, 1)
			go func() { done <- tt.op(dir, clock) }()
			<-waiting
			identitiesLocking = func() {}
			now.Store(&after)
			unlock()
			if err := <-done; err == nil || !strings.Contains(err.Error(), "not valid now") {
				t.Fatalf("checked by a time read before the lock: %v", err)
			}
			if got, err := LoadIdentity(dir, testNow); err != nil || got.Pin() != current.Pin() {
				t.Fatalf("the certificate in use changed: %v", err)
			}
		})
	}
	t.Cleanup(func() { identitiesLocking = func() {} })
}
