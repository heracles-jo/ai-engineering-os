package worker

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/heracles-jo/ai-engineering-os/internal/configrepo"
)

func TestTransportPolicy(t *testing.T) {
	for _, policy := range []Transport{"", Auto, GRPC, WSS} {
		first, err := policy.first()
		if err != nil || (policy == WSS && first != WSS) || (policy != WSS && first != GRPC) {
			t.Fatalf("first(%q) = %s, %v", policy, first, err)
		}
		for _, attempt := range []Transport{GRPC, WSS} {
			for code := codes.OK; code <= codes.Unauthenticated; code++ {
				want := (policy == "" || policy == Auto) && attempt == GRPC && (code == codes.Unavailable || code == codes.DeadlineExceeded)
				if policy.fallback(attempt, status.Error(code, "test")) != want {
					t.Errorf("policy %q after %s %v: want fallback %t", policy, attempt, code, want)
				}
			}
		}
	}
}

// Reject even a ClientHello offering h2, from before enrollment until the
// first reconnect. WSS must not itself offer h2.
func TestBlockedHTTP2(t *testing.T) {
	store := newConfigStore(t)
	p := startConfigPlane(t, store)
	p.set(func(p *plane) { p.blockH2 = true })
	dir := p.enroll()
	store.publish(configrepo.KindUser, map[string]string{"notes.md": "one\n"})
	store.publish(configrepo.KindUser, map[string]string{"notes.md": "two\n"})
	if _, err := GRPC.ReadConfigHistory(ctx, dir, false, 10); err == nil {
		t.Fatal("forced gRPC fell back")
	}
	if h, err := ReadConfigHistory(ctx, dir, false, 10); err != nil || len(h.Revisions) != 2 {
		t.Fatalf("history: %+v, %v", h, err)
	}
	if r, err := RollbackConfig(ctx, dir, 1); err != nil || r.Revision == nil || r.Revision.Seq != 3 {
		t.Fatalf("rollback: %+v, %v", r, err)
	}
	syncDir := filepath.Join(t.TempDir(), "sync")
	r := start(t, dir, followOptions(syncDir))
	waitFor(t, "WSS follower", holds(syncDir, "personal/notes.md", "one\n"))
	waitFor(t, "WSS heartbeat", func() bool { _, _, beats, _ := p.reg.counts(); return beats > 0 })
	if !strings.Contains(r.logs.String(), "next attempt uses WSS") || !strings.Contains(r.logs.String(), `"transport":"wss"`) {
		t.Fatalf("did not fall back: %s", r.logs)
	}
	p.stop()
	p.set(func(p *plane) { p.blockH2 = false })
	p.serveSame()
	waitFor(t, "return to direct gRPC", func() bool {
		for _, line := range strings.Split(r.logs.String(), "\n") {
			if strings.Contains(line, `"msg":"connected"`) && strings.Contains(line, `"transport":"grpc"`) {
				return true
			}
		}
		return false
	})
	r.stop()
}

func TestForcedWSS(t *testing.T) {
	store := newConfigStore(t)
	p := startConfigPlane(t, store)
	dir := p.enroll()
	if _, err := WSS.ReadConfigHistory(ctx, dir, false, 10); err != nil {
		t.Fatal(err)
	}
	r := start(t, dir, func(o *RunOptions) { o.Transport = WSS })
	waitFor(t, "WSS heartbeat", func() bool { _, _, n, _ := p.reg.counts(); return n > 0 })
	p.reg.set(func(f *fakeRegistry) { f.verifyErr = rejected("revoked") })
	if err := r.wait(); !errors.Is(err, ErrRefused) {
		t.Fatalf("revoked: %v", err)
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.h2Attempts != 0 || p.http1Attempts < 3 {
		t.Fatalf("h2 %d, HTTP/1.1 %d", p.h2Attempts, p.http1Attempts)
	}
}

func TestRollbackUnavailableIsNotRetried(t *testing.T) {
	store := newConfigStore(t)
	p := startConfigPlane(t, store)
	dir := p.enroll()
	store.publish(configrepo.KindUser, map[string]string{"notes.md": "one\n"})
	store.publish(configrepo.KindUser, map[string]string{"notes.md": "two\n"})
	store.mu.Lock()
	store.refuse = errors.New("store unavailable")
	store.mu.Unlock()
	if _, err := RollbackConfig(ctx, dir, 1); err == nil || !strings.Contains(err.Error(), "Unavailable") {
		t.Fatalf("want Unavailable, got %v", err)
	}
	if n, _ := store.asked(); n != 1 {
		t.Fatalf("rollback attempted %d times", n)
	}
}

// A gateway that is not the one this Worker trusts is told apart in the
// log on either transport (RECOVERY.md: `fingerprint mismatch`), and is
// tried again, not trusted.
func TestPinMismatchIsSaidOnEitherTransport(t *testing.T) {
	for _, tr := range []Transport{GRPC, WSS} {
		t.Run(string(tr), func(t *testing.T) {
			p := startPlane(t)
			dir := p.enroll()
			if _, err := TrustServer(dir, "sha256:"+strings.Repeat("c", 64)); err != nil {
				t.Fatal(err)
			}
			r := start(t, dir, func(o *RunOptions) { o.Transport = tr })
			waitFor(t, "the mismatch in the log", func() bool {
				return strings.Contains(r.logs.String(), `"error":"fingerprint mismatch"`)
			})
			r.stillRunning()
			r.stop()
			if n, _, _, _ := p.reg.counts(); n != 0 {
				t.Fatalf("the registry was asked %d times through an untrusted gateway", n)
			}
		})
	}
}
