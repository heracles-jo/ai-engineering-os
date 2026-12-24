package worker

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/zalando/go-keyring"

	workerv1 "github.com/heracles-jo/ai-engineering-os/api/gen/worker/v1"
)

// memKeychain is an OS keychain in memory whose reads and deletions can
// be made to fail, key by key, as a locked keychain or one without
// permission does.
type memKeychain struct {
	mu        sync.Mutex
	keys      map[string][]byte
	getErr    func(id string) error
	deleteErr func(id string) error
}

func useKeychain(t *testing.T) *memKeychain {
	t.Helper()
	k := &memKeychain{keys: map[string][]byte{}}
	keychain = k
	t.Cleanup(func() { keychain = osKeyStore{} })
	return k
}

func (*memKeychain) Kind() string { return StorageOS }

func (k *memKeychain) Put(id string, pkcs8 []byte) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.keys[id] = append([]byte(nil), pkcs8...)
	return nil
}

func (k *memKeychain) Get(id string) ([]byte, error) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.getErr != nil {
		if err := k.getErr(id); err != nil {
			return nil, err
		}
	}
	v, ok := k.keys[id]
	if !ok {
		return nil, fmt.Errorf("worker: the OS keychain did not return the key: %w", keyring.ErrNotFound)
	}
	return v, nil
}

func (k *memKeychain) Delete(id string) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.deleteErr != nil {
		if err := k.deleteErr(id); err != nil {
			return err
		}
	}
	delete(k.keys, id)
	return nil
}

func (k *memKeychain) has(id string) bool {
	k.mu.Lock()
	defer k.mu.Unlock()
	_, ok := k.keys[id]
	return ok
}

func (k *memKeychain) set(fn func(k *memKeychain)) {
	k.mu.Lock()
	defer k.mu.Unlock()
	fn(k)
}

var errLocked = errors.New("the keychain is locked")

// enrollOS enrolls a Worker of p with its key in the keychain in memory.
func enrollOS(t *testing.T, p *plane) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "state")
	if _, err := Enroll(ctx, EnrollOptions{StateDir: dir, Server: p.addr, ServerPin: p.pin, Code: testCode, KeyStorage: StorageOS}); err != nil {
		t.Fatal(err)
	}
	return dir
}

// pendingKey makes a key, keeps it in storage and names it in worker.json
// as the key made for the next certificate.
func pendingKey(t *testing.T, dir string) (State, string) {
	t.Helper()
	st := loadedState(t, dir)
	_, pkcs8, id, err := makeKey()
	if err != nil {
		t.Fatal(err)
	}
	store, err := openKeyStore(st.KeyStorage, dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Put(id, pkcs8); err != nil {
		t.Fatal(err)
	}
	st.PendingKeyID = id
	if err := saveState(dir, st); err != nil {
		t.Fatal(err)
	}
	return st, id
}

// serveAcks answers the Hello with ack, and every heartbeat with what
// answer makes of it, keeping what the Worker sends.
func (s *updateScript) serveAcks(stream serverStream, hello *workerv1.ControlEnvelope, answer func(msg *workerv1.WorkerEnvelope) []*workerv1.ControlEnvelope) error {
	if hello != nil {
		if err := stream.Send(hello); err != nil {
			return err
		}
	}
	for {
		msg, err := stream.Recv()
		if err != nil {
			return nil
		}
		s.record(msg)
		if msg.GetHeartbeat() == nil {
			continue
		}
		for _, out := range answer(msg) {
			if err := stream.Send(out); err != nil {
				return err
			}
		}
	}
}

// firstKeyOnly says whether csr is a request with the key of the first
// request the gateway got. The key is said to be spent at every such
// request, not once: a stream that ends before the Worker read the word
// (on a loaded host, the 200 ms silence of the test interval) would
// otherwise leave the Worker asking with that key for ever (the sixth
// review's B-M17, the same shape: something done once on whatever stream).
func firstKeyOnly(script *updateScript) func(csr string) bool {
	var mu sync.Mutex
	var first string
	return func(csr string) bool {
		if csr == "" {
			return false
		}
		key, err := parseCSR(csr)
		if err != nil {
			_ = script.fail(err)
			return false
		}
		id := keyIDOf(key)
		mu.Lock()
		defer mu.Unlock()
		if first == "" {
			first = id
		}
		return id == first
	}
}

func spentAck(seq uint64) *workerv1.ControlEnvelope {
	a := ctlAck(seq)
	a.GetAck().RenewalKeySpent = true
	return a
}

// B-M3 and A-N3 of the second review: the registry certifies a key once.
// When it says the key a request was for has a certificate that no update
// carries any more, in its answer to that request's heartbeat, the Worker
// drops that key and asks with a new one. The same word in the answer to
// another heartbeat changes nothing; nor does a refusal that may pass,
// which is not that word (TestRenewalWaitsForTheWindow).
func TestASpentKeyIsDropped(t *testing.T) {
	for name, answerSeq := range map[string]func(heartbeat uint64) uint64{
		"in the answer to the request":     func(seq uint64) uint64 { return seq },
		"in the answer to another message": func(seq uint64) uint64 { return seq - 1 },
	} {
		t.Run(name, func(t *testing.T) {
			dropped := answerSeq(10) == 10
			p, script := startUpdateScript(t, nil)
			spentFor := firstKeyOnly(script)
			p.set(func(p *plane) { p.lifetime = 30 * time.Minute })
			dir := p.enroll()
			script.serve = func(_ int, stream serverStream, _ *workerv1.Hello) error {
				return script.serveAcks(stream, ctlAck(helloSeq), func(msg *workerv1.WorkerEnvelope) []*workerv1.ControlEnvelope {
					if !spentFor(msg.GetHeartbeat().GetRenewalCsr()) {
						return []*workerv1.ControlEnvelope{ctlAck(msg.GetSeq())}
					}
					if seq := answerSeq(msg.GetSeq()); seq != msg.GetSeq() {
						return []*workerv1.ControlEnvelope{spentAck(seq), ctlAck(msg.GetSeq())}
					}
					return []*workerv1.ControlEnvelope{spentAck(msg.GetSeq())}
				})
			}
			r := start(t, dir, nil)
			waitFor(t, "three requests and the pending key recorded", func() bool {
				_, _, got := script.snapshot()
				all := csrs(got)
				if len(all) < 3 {
					return false
				}
				first, last := keyIDOf(csrKey(t, all[0])), keyIDOf(csrKey(t, all[len(all)-1]))
				return (first != last) == dropped && loadedState(t, dir).PendingKeyID == last
			})
			r.stillRunning()
			r.stop()
			_, _, got := script.snapshot()
			all := csrs(got)
			first := keyIDOf(csrKey(t, all[0]))
			last := keyIDOf(csrKey(t, all[len(all)-1]))
			st := loadedState(t, dir)
			_, err := os.Stat(filepath.Join(dir, first+keyFileSuffix))
			if dropped {
				if last == first || st.PendingKeyID != last || !os.IsNotExist(err) {
					t.Fatalf("a spent key: asked for %s then %s, worker.json %+v, its file: %v", first, last, st, err)
				}
				return
			}
			if last != first || st.PendingKeyID != first || err != nil {
				t.Fatalf("a word not for the request: asked for %s then %s, worker.json %+v, its file: %v", first, last, st, err)
			}
		})
	}
}

// The word is for the key of the request it answers: a Worker that waits
// for another key by then (it dropped the first meanwhile) keeps waiting.
func TestASpentWordForAnotherKeyKeepsThePendingKey(t *testing.T) {
	p := startPlane(t)
	dir := p.enroll()
	st, waiting := pendingKey(t, dir)
	s := &session{log: slog.New(slog.DiscardHandler), stateDir: dir, state: st, now: time.Now}
	if err := s.spent(strings.Repeat("e", 32)); err != nil {
		t.Fatal(err)
	}
	if got := loadedState(t, dir); got.PendingKeyID != waiting {
		t.Fatalf("a word about another key dropped the one waited for: %+v", got)
	}
	if _, err := os.Stat(filepath.Join(dir, waiting+keyFileSuffix)); err != nil {
		t.Fatalf("its file: %v", err)
	}
	if err := s.spent(waiting); err != nil {
		t.Fatal(err)
	}
	if got := loadedState(t, dir); got.PendingKeyID != "" {
		t.Fatalf("the word about the key waited for: %+v", got)
	}
}

// B-M8 of the second review: a key made for the next certificate that is
// gone or damaged (not PKCS#8, not ECDSA, another key under its id) is
// lost: the Worker drops it and makes another, before it was certified
// and when its certificate arrives. One that the store cannot give now is
// asked for again: the key stays, and the update is not acknowledged.
func TestALostPendingKey(t *testing.T) {
	damage := map[string][]byte{
		"not PKCS#8":       []byte("not a key"),
		"not an ECDSA key": mustPKCS8Ed25519(t),
		"another key":      mustOtherKey(t),
	}
	for name, content := range damage {
		t.Run(name+", before it was certified", func(t *testing.T) {
			p, script := startUpdateScript(t, nil)
			script.serve = func(_ int, stream serverStream, _ *workerv1.Hello) error { return script.answer(stream, nil) }
			p.set(func(p *plane) { p.lifetime = 30 * time.Minute })
			dir := p.enroll()
			_, id := pendingKey(t, dir)
			if err := os.WriteFile(filepath.Join(dir, id+keyFileSuffix), content, 0o600); err != nil {
				t.Fatal(err)
			}
			r := start(t, dir, nil)
			waitFor(t, "a request", func() bool { _, _, got := script.snapshot(); return len(csrs(got)) >= 1 })
			r.stop()
			_, _, got := script.snapshot()
			if asked := keyIDOf(csrKey(t, csrs(got)[0])); asked == id || loadedState(t, dir).PendingKeyID != asked {
				t.Fatalf("asked for %s with %s damaged; worker.json %+v", asked, id, loadedState(t, dir))
			}
			if _, err := os.Stat(filepath.Join(dir, id+keyFileSuffix)); !os.IsNotExist(err) {
				t.Errorf("the damaged key stays: %v", err)
			}
		})
		t.Run(name+", when its certificate arrives", func(t *testing.T) {
			p, script := startUpdateScript(t, nil)
			p.set(func(p *plane) { p.lifetime = 30 * time.Minute })
			dir := p.enroll()
			_, id := pendingKey(t, dir)
			key, err := loadKey(StorageFile, dir, id)
			if err != nil {
				t.Fatal(err)
			}
			old := loadedState(t, dir)
			oldCert, err := loadCertificate(dir, old.KeyID)
			if err != nil {
				t.Fatal(err)
			}
			der, err := signForKey(p, key, oldCert, 2*time.Hour)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, id+keyFileSuffix), content, 0o600); err != nil {
				t.Fatal(err)
			}
			script.serve = func(_ int, stream serverStream, _ *workerv1.Hello) error {
				if err := stream.Send(ctlAck(helloSeq)); err != nil {
					return err
				}
				if err := stream.Send(renewal(1, der)); err != nil {
					return err
				}
				return script.answer(stream, nil)
			}
			r := start(t, dir, nil)
			waitFor(t, "the update kept", func() bool { return loadedState(t, dir).ControlSeq == 1 })
			waitFor(t, "a request for another key", func() bool {
				_, _, got := script.snapshot()
				all := csrs(got)
				return len(all) > 0 && keyIDOf(csrKey(t, all[len(all)-1])) != id
			})
			r.stop()
			if st := loadedState(t, dir); st.KeyID != old.KeyID || st.PendingKeyID == id {
				t.Fatalf("after the certificate of a damaged key: %+v", st)
			}
		})
	}

	t.Run("a keychain that cannot give it now", func(t *testing.T) {
		chain := useKeychain(t)
		p, script := startUpdateScript(t, nil)
		p.set(func(p *plane) { p.lifetime = 30 * time.Minute })
		dir := enrollOS(t, p)
		_, id := pendingKey(t, dir)
		key, err := loadKey(StorageOS, dir, id)
		if err != nil {
			t.Fatal(err)
		}
		oldCert, err := loadCertificate(dir, loadedState(t, dir).KeyID)
		if err != nil {
			t.Fatal(err)
		}
		der, err := signForKey(p, key, oldCert, 2*time.Hour)
		if err != nil {
			t.Fatal(err)
		}
		chain.set(func(k *memKeychain) {
			k.getErr = func(got string) error {
				if got == id {
					return errLocked
				}
				return nil
			}
		})
		script.serve = func(_ int, stream serverStream, _ *workerv1.Hello) error {
			if err := stream.Send(ctlAck(helloSeq)); err != nil {
				return err
			}
			if err := stream.Send(renewal(1, der)); err != nil {
				return err
			}
			return script.answer(stream, nil)
		}
		r := start(t, dir, nil)
		waitFor(t, "three streams", func() bool { hellos, _, _ := script.snapshot(); return len(hellos) >= 3 })
		r.stillRunning()
		r.stop()
		if st := loadedState(t, dir); st.ControlSeq != 0 || st.PendingKeyID != id || !chain.has(id) {
			t.Fatalf("after a keychain that could not give the key: %+v, kept %v", st, chain.has(id))
		}

		// Neither key can be read now: the Worker cannot connect with
		// the key in use and stops, as at its start (fail-closed).
		chain.set(func(k *memKeychain) { k.getErr = func(string) error { return errLocked } })
		r = start(t, dir, nil)
		if err := r.wait(); err == nil || !strings.Contains(err.Error(), errLocked.Error()) {
			t.Fatalf("Run with no key to read: %v", err)
		}
	})
}

// signForKey is signFor for a key the test holds.
func signForKey(p *plane, key any, in *x509.Certificate, lifetime time.Duration) ([]byte, error) {
	csr, err := x509.CreateCertificateRequest(rand.Reader, &x509.CertificateRequest{}, key)
	if err != nil {
		return nil, err
	}
	return signFor(p, string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE REQUEST", Bytes: csr})), in, lifetime)
}

// mustOtherKey is an ECDSA key in PKCS#8 that is not the one its id names.
func mustOtherKey(t *testing.T) []byte {
	t.Helper()
	_, pkcs8, _, err := makeKey()
	if err != nil {
		t.Fatal(err)
	}
	return pkcs8
}

func mustPKCS8Ed25519(t *testing.T) []byte {
	t.Helper()
	_, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	return der
}

// B-M6 of the second review: a key this enrollment no longer uses that
// cannot be removed stays named in worker.json, and goes when a stream
// opens and the store lets it. An enrollment that replaced another and
// could not remove all of its keys says so.
func TestUndeletableKeysAreKept(t *testing.T) {
	t.Run("the key a renewal replaced", func(t *testing.T) {
		chain := useKeychain(t)
		p := startPlane(t)
		dir := enrollOS(t, p)
		st, id := pendingKey(t, dir)
		st.RetiredKeyID, st.PendingKeyID = id, ""
		if err := saveState(dir, st); err != nil {
			t.Fatal(err)
		}
		chain.set(func(k *memKeychain) { k.deleteErr = func(string) error { return errLocked } })
		r := start(t, dir, nil)
		waitFor(t, "the key kept as one to remove", func() bool {
			got := loadedState(t, dir)
			return got.RetiredKeyID == "" && slices.Equal(got.StaleKeyIDs, []string{id})
		})
		r.stop()
		if !chain.has(id) {
			t.Fatal("the key went though it could not be deleted")
		}
		chain.set(func(k *memKeychain) { k.deleteErr = nil })
		r = start(t, dir, nil)
		waitFor(t, "the key to go", func() bool { return len(loadedState(t, dir).StaleKeyIDs) == 0 })
		r.stop()
		if chain.has(id) {
			t.Fatal("the key stayed")
		}
	})

	t.Run("a pending key dropped", func(t *testing.T) {
		chain := useKeychain(t)
		p, script := startUpdateScript(t, nil)
		p.set(func(p *plane) { p.lifetime = 30 * time.Minute })
		dir := enrollOS(t, p)
		spentFor := firstKeyOnly(script)
		// A stream can end before it carries a request. Cut on
		// the first CSR itself, then answer retries of that key.
		var cut sync.Once
		script.serve = func(_ int, stream serverStream, _ *workerv1.Hello) error {
			if err := stream.Send(ctlAck(helloSeq)); err != nil {
				return err
			}
			for {
				msg, err := stream.Recv()
				if err != nil {
					return nil
				}
				script.record(msg)
				if msg.GetHeartbeat() == nil {
					continue
				}
				answer := ctlAck(msg.GetSeq())
				if spentFor(msg.GetHeartbeat().GetRenewalCsr()) {
					first := false
					cut.Do(func() { first = true })
					if first {
						return nil
					}
					answer = spentAck(msg.GetSeq())
				}
				if err := stream.Send(answer); err != nil {
					return err
				}
			}
		}
		chain.set(func(k *memKeychain) { k.deleteErr = func(string) error { return errLocked } })
		r := start(t, dir, nil)
		defer r.stop()
		waitFor(t, "a new request and the spent key recorded as stale", func() bool {
			_, _, got := script.snapshot()
			all := csrs(got)
			if len(all) < 3 {
				return false
			}
			first := keyIDOf(csrKey(t, all[0]))
			st := loadedState(t, dir)
			return st.PendingKeyID != "" && st.PendingKeyID != first && slices.Contains(st.StaleKeyIDs, first) && st.PendingKeyID == keyIDOf(csrKey(t, all[len(all)-1]))
		})
		_, _, got := script.snapshot()
		all := csrs(got)
		first := keyIDOf(csrKey(t, all[0]))
		if keyIDOf(csrKey(t, all[1])) != first {
			t.Fatal("the pending key changed before the spent reply")
		}
		if st := loadedState(t, dir); st.PendingKeyID == first || !slices.Contains(st.StaleKeyIDs, first) || !chain.has(first) {
			t.Fatalf("a spent key that could not be deleted: %+v", st)
		}
	})

	t.Run("enroll --replace", func(t *testing.T) {
		chain := useKeychain(t)
		p := startPlane(t)
		dir := enrollOS(t, p)
		old, pending := pendingKey(t, dir)
		chain.set(func(k *memKeychain) {
			k.deleteErr = func(id string) error {
				if id == pending {
					return errLocked
				}
				return nil
			}
		})
		state, err := Enroll(ctx, EnrollOptions{StateDir: dir, Server: p.addr, ServerPin: p.pin, Code: testCode, KeyStorage: StorageOS, Replace: true})
		var left *KeysLeftError
		if !errors.As(err, &left) || !left.Kept || !slices.Equal(left.KeyIDs, []string{pending}) {
			t.Fatalf("Enroll --replace that could not remove a key: %v", err)
		}
		if got := loadedState(t, dir); !got.equal(state) || !slices.Equal(got.StaleKeyIDs, []string{pending}) || chain.has(old.KeyID) {
			t.Fatalf("after it: %+v; the old key in use kept %v", got, chain.has(old.KeyID))
		}
		chain.set(func(k *memKeychain) { k.deleteErr = nil })
		r := start(t, dir, nil)
		waitFor(t, "the key to go", func() bool { return len(loadedState(t, dir).StaleKeyIDs) == 0 })
		r.stop()
		if chain.has(pending) {
			t.Fatal("the key stayed")
		}
	})

	t.Run("a damaged field of the replaced record", func(t *testing.T) {
		key := strings.Repeat("a", 32)
		other := strings.Repeat("b", 32)
		for name, record := range map[string]string{
			"a pending key id that is a number":  `{"keyStorage":"file","keyId":"` + key + `","pendingKeyId":7,"retiredKeyId":"` + other + `"}`,
			"stale key ids that are not a list":  `{"keyStorage":"file","keyId":"` + key + `","staleKeyIds":"x","retiredKeyId":"` + other + `"}`,
			"a stale key id that is not a text":  `{"keyStorage":"file","keyId":"` + key + `","staleKeyIds":[1,"` + other + `"]}`,
			"a retired key id that is an object": `{"keyStorage":"file","keyId":"` + key + `","retiredKeyId":{},"pendingKeyId":"` + other + `"}`,
			// The fourth review's B-M6: names in another case, which the
			// Worker reads as these.
			"names in other cases": `{"KeyStorage":"file","KEYID":"` + key + `","PendingKeyId":"` + other + `"}`,
		} {
			if storage, ids := replacedKeys([]byte(record), true); storage != StorageFile || !slices.Equal(ids, []string{key, other}) {
				t.Errorf("%s: %q, %v", name, storage, ids)
			}
		}
		// The fifth review's B-M6: a record the Worker reads is read as the
		// Worker reads it. A name given again in another case as null
		// leaves the Worker's value as it was, and the replacement's too.
		valid := `{"version":1,"server":"127.0.0.1:1","tenantId":"0a5e3f4a-1c2d-4e5f-8a9b-0c1d2e3f4a5b","workerId":"0b5e3f4a-1c2d-4e5f-8a9b-0c1d2e3f4a5b","name":"w",` +
			`"keyStorage":"os","keyId":"` + key + `","pendingKeyId":"` + other + `","retiredKeyId":"` + strings.Repeat("c", 32) + `","staleKeyIds":["` + strings.Repeat("d", 32) + `"],` +
			`"KeyStorage":null,"KeyId":null,"PendingKeyId":null,"RetiredKeyId":null,"StaleKeyIds":null}`
		if _, err := decodeState([]byte(valid)); err != nil {
			t.Fatalf("the Worker does not read the record: %v", err)
		}
		// A record the Worker reads with stale keys: those go too (the
		// sixth review's Claude L2: every record above had none).
		stale := `{"version":1,"server":"127.0.0.1:1","tenantId":"0a5e3f4a-1c2d-4e5f-8a9b-0c1d2e3f4a5b","workerId":"0b5e3f4a-1c2d-4e5f-8a9b-0c1d2e3f4a5b","name":"w",` +
			`"keyStorage":"os","keyId":"` + key + `","staleKeyIds":["` + strings.Repeat("d", 32) + `","` + strings.Repeat("e", 32) + `"]}`
		if st, err := decodeState([]byte(stale)); err != nil || len(st.StaleKeyIDs) != 2 {
			t.Fatalf("the Worker does not read the record with stale keys: %+v, %v", st, err)
		}
		if storage, ids := replacedKeys([]byte(stale), true); storage != StorageOS || !slices.Equal(ids, []string{key, strings.Repeat("d", 32), strings.Repeat("e", 32)}) {
			t.Errorf("a readable record with stale keys: %q, %v", storage, ids)
		}
		// A list given again as null is no list, for the Worker as for
		// encoding/json: the stale key is not the Worker's either.
		if storage, ids := replacedKeys([]byte(valid), true); storage != StorageOS || !slices.Equal(ids, []string{key, other, strings.Repeat("c", 32)}) {
			t.Errorf("names again as null: %q, %v", storage, ids)
		}
		// A record the Worker reads may name a key in use by what is no key
		// id (the Worker then cannot find it); that is no key to remove.
		path := strings.Replace(valid, `"keyId":"`+key+`"`, `"keyId":"../`+key+`"`, 1)
		if _, err := decodeState([]byte(path)); err != nil {
			t.Fatalf("the Worker does not read the record: %v", err)
		}
		if storage, ids := replacedKeys([]byte(path), true); storage != StorageOS || !slices.Equal(ids, []string{other, strings.Repeat("c", 32)}) {
			t.Errorf("a key id in use that is a path: %q, %v", storage, ids)
		}
		// The third review's A-N8 and B-M6: a damaged key in use does not
		// keep the keys of a renewal; an unknown store keeps all.
		third, fourth := strings.Repeat("c", 32), strings.Repeat("d", 32)
		for name, tt := range map[string]struct {
			record  string
			storage string
			ids     []string
		}{
			"a key id in use that is a number": {`{"keyStorage":"file","keyId":7,"pendingKeyId":"` + other + `","retiredKeyId":"` + third + `","staleKeyIds":["` + fourth + `"]}`, StorageFile, []string{other, third, fourth}},
			"no key id in use":                 {`{"keyStorage":"os","pendingKeyId":"` + other + `"}`, StorageOS, []string{other}},
			"a key id in use that is a path":   {`{"keyStorage":"file","keyId":"../x","retiredKeyId":"` + third + `"}`, StorageFile, []string{third}},
			"an unknown store":                 {`{"keyStorage":"cloud","keyId":"` + key + `","pendingKeyId":"` + other + `"}`, "", nil},
		} {
			if storage, ids := replacedKeys([]byte(tt.record), true); storage != tt.storage || !slices.Equal(ids, tt.ids) {
				t.Errorf("%s: %q, %v; want %q, %v", name, storage, ids, tt.storage, tt.ids)
			}
		}
	})
}

// B-M9 of the second review: only the answer to the Hello opens a stream,
// and only an opened stream settles what the gateway's answer settles.
func TestOnlyTheAnswerToTheHelloOpensTheStream(t *testing.T) {
	for name, first := range map[string]*workerv1.ControlEnvelope{
		"an ack of another seq": ctlAck(99),
		"an ack of no seq":      ctlAck(0),
		"no ack":                nil,
	} {
		t.Run(name, func(t *testing.T) {
			p, script := startUpdateScript(t, nil)
			script.serve = func(_ int, stream serverStream, _ *workerv1.Hello) error {
				return script.serveAcks(stream, first, func(msg *workerv1.WorkerEnvelope) []*workerv1.ControlEnvelope {
					return []*workerv1.ControlEnvelope{ctlAck(msg.GetSeq())}
				})
			}
			dir := p.enroll()
			st, id := pendingKey(t, dir)
			st.RetiredKeyID, st.PendingKeyID = id, ""
			if err := saveState(dir, st); err != nil {
				t.Fatal(err)
			}
			r := start(t, dir, nil)
			waitFor(t, "two streams", func() bool { hellos, _, _ := script.snapshot(); return len(hellos) >= 2 })
			r.stop()
			if got := loadedState(t, dir); got.RetiredKeyID != id {
				t.Fatalf("a stream the gateway did not open settled: %+v", got)
			}
			if _, err := os.Stat(filepath.Join(dir, id+keyFileSuffix)); err != nil {
				t.Fatalf("the replaced key went: %v", err)
			}
			if strings.Contains(r.logs.String(), `"msg":"connected"`) {
				t.Fatalf("connected without the answer to the Hello:\n%s", r.logs)
			}
		})
	}
}

// A-N1 of the second review: a Worker whose stream is quiet reads
// worker.json at every heartbeat, and a change trust-server made ends the
// stream within an interval; the next one opens with what it says.
func TestAQuietWorkerNoticesTrustServer(t *testing.T) {
	p, script := startUpdateScript(t, nil)
	script.serve = func(_ int, stream serverStream, _ *workerv1.Hello) error { return script.answer(stream, nil) }
	dir := p.enroll()
	r := start(t, dir, nil)
	waitFor(t, "a heartbeat", func() bool { _, _, got := script.snapshot(); return len(got) >= 1 })
	operator := "sha256:" + strings.Repeat("c", 64)
	if _, err := TrustServer(dir, operator); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "the Worker to read worker.json again", func() bool { return strings.Contains(r.logs.String(), "changed by another command") })
	waitFor(t, "a refusal of the gateway it no longer trusts", func() bool { return strings.Contains(r.logs.String(), "fingerprint mismatch") })
	r.stop()
	if got := loadedState(t, dir); got.ServerPin != operator {
		t.Fatalf("worker.json after trust-server: %+v", got)
	}
}
