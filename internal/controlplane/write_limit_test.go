package controlplane

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/configrepo"
	"github.com/heracles-jo/ai-engineering-os/internal/identity"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

type recordingDeadlines struct {
	*httptest.ResponseRecorder
	deadlines []time.Time
}

func (w *recordingDeadlines) SetWriteDeadline(d time.Time) error {
	w.deadlines = append(w.deadlines, d)
	return nil
}

func TestWriteLimitOnReturn(t *testing.T) {
	for _, end := range []string{"live", "peer reset", "shutdown"} {
		t.Run(end, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx, cancel := context.WithCancelCause(t.Context())
				defer cancel(nil)
				ctx = context.WithValue(ctx, http.ServerContextKey, &http.Server{WriteTimeout: 30 * time.Second})
				r := httptest.NewRequestWithContext(ctx, "GET", "/", nil)
				r.ProtoMajor = 2
				w := &recordingDeadlines{ResponseRecorder: httptest.NewRecorder()}
				want := []time.Time{{}, time.Now().Add(30 * time.Second)}
				TrackWriteLimit(w, r, http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
					time.Sleep(time.Second)
					switch end {
					case "peer reset":
						cancel(nil) // net/http cancels the stream before closing it
						want = want[:1]
					case "shutdown":
						cancel(http.ErrServerClosed) // the response can still reach the peer
					}
				}))
				if !slices.Equal(w.deadlines, want) {
					t.Errorf("deadlines on return: %v, want %v", w.deadlines, want)
				}
			})
		})
	}
}

type heldReset struct {
	*httptest.ResponseRecorder
	entered, release chan struct{}
}

func (w heldReset) SetWriteDeadline(d time.Time) error {
	if !d.IsZero() && d.Before(time.Now()) {
		close(w.entered)
		<-w.release
	}
	return nil
}

func TestWriteLimitJoinsReset(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := heldReset{httptest.NewRecorder(), make(chan struct{}), make(chan struct{})}
		limit := &writeLimit{ctx: t.Context(), rc: http.NewResponseController(w)}
		if err := limit.SetWriteDeadline(time.Now().Add(time.Second)); err != nil {
			t.Fatal(err)
		}
		<-w.entered
		if !limit.expired.Load() {
			t.Error("reset began before marking the request")
		}
		finished := make(chan struct{})
		go func() {
			limit.finish()
			close(finished)
		}()
		synctest.Wait()
		select {
		case <-finished:
			t.Error("finish returned while the reset still held the writer")
		default:
		}
		close(w.release)
		<-finished
	})
}

// The transport tests cover expiry. Here inspect the deadlines handed
// back to net/http on a successful response, including each SSE write.
func TestWriteLimitHandoff(t *testing.T) {
	for _, path := range []string{"/v1/events", "/v1/config/revisions"} {
		t.Run(path, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				start := time.Now()
				ctx := context.WithValue(context.Background(), http.ServerContextKey, &http.Server{WriteTimeout: 30 * time.Second})
				r := httptest.NewRequestWithContext(ctx, "GET", path, nil)
				r.ProtoMajor = 2
				w := &recordingDeadlines{ResponseRecorder: httptest.NewRecorder()}
				if path == "/v1/events" {
					fake := newFakeIdentity()
					fake.put(testToken, fake.principal(), true)
					fake.checked = func(n int64) {
						if n == 3 {
							fake.put(testToken, identity.Principal{}, false)
						}
					}
					r.AddCookie(&http.Cookie{Name: loopbackCookieName, Value: testToken})
					router := NewRouter(Options{Identity: fake, Events: newFakeEvents(fake.principal().TenantID)})
					TrackWriteLimit(w, r, router)
					if strings.Count(w.Body.String(), "event: keepalive\n") != 2 || time.Since(start) != 45*time.Second {
						t.Fatalf("stream after %s: %s", time.Since(start), w.Body)
					}
					// TrackWriteLimit takes over at entry and hands the
					// remaining limit back at headers. Each frame replaces
					// it, then leaves no timer running between writes.
					want := []time.Time{
						{}, start.Add(30 * time.Second),
						start.Add(10 * time.Second), {}, // ready
						start.Add(25 * time.Second), {}, // keepalive at 15s
						start.Add(40 * time.Second), {}, // keepalive at 30s
					}
					if !slices.Equal(w.deadlines, want) {
						t.Errorf("stream deadlines: %v, want %v", w.deadlines, want)
					}
					return
				}
				// Configuration operations can move the limit before headers.
				until := start.Add(bundleTimeout)
				TrackWriteLimit(w, r, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if err := http.NewResponseController(w).SetWriteDeadline(until); err != nil {
						t.Fatal(err)
					}
					<-time.After(time.Minute)
					w.WriteHeader(http.StatusOK)
				}))
				if len(w.deadlines) != 2 || !w.deadlines[0].IsZero() || w.deadlines[1] != until {
					t.Fatalf("extended deadlines: %v", w.deadlines)
				}
			})
		})
	}
}

// Fail the first frame at each step. The transport may already have a
// deadline (including the one handed back at headers) when setting it fails.
type failingEventWriter struct {
	http.ResponseWriter
	fail  string
	steps []string
}

func (w *failingEventWriter) step(name string) error {
	w.steps = append(w.steps, name)
	if w.fail == name {
		return http.ErrAbortHandler
	}
	return nil
}

func (w *failingEventWriter) SetWriteDeadline(d time.Time) error {
	if d.IsZero() {
		return w.step("clear")
	}
	return w.step("set")
}

func (w *failingEventWriter) Write(p []byte) (int, error) {
	if err := w.step("write"); err != nil {
		return 0, err
	}
	return len(p), nil
}

func (w *failingEventWriter) FlushError() error { return w.step("flush") }

func TestEventWriteFailureClearsDeadline(t *testing.T) {
	steps := []string{"set", "write", "flush"}
	for i, fail := range steps {
		t.Run(fail, func(t *testing.T) {
			fake := newFakeIdentity()
			fake.put(testToken, fake.principal(), true)
			ev := newFakeEvents(fake.principal().TenantID)
			ev.Close() // even during shutdown the first frame is attempted
			router := NewRouter(Options{Identity: fake, Events: ev})
			r := httptest.NewRequest("GET", "/v1/events", nil)
			r.AddCookie(&http.Cookie{Name: loopbackCookieName, Value: testToken})
			w := &failingEventWriter{ResponseWriter: httptest.NewRecorder(), fail: fail}
			router.ServeHTTP(w, r)
			// Clear the frame deadline, then bound HTTP/1's final flush.
			if want := append(slices.Clone(steps[:i+1]), "clear", "set"); !slices.Equal(w.steps, want) {
				t.Errorf("got %v, want %v", w.steps, want)
			}
		})
	}
}

// checking is the configuration service while a publication or a rollback
// waits as long as a check may: for its place, and then for the check.
type checking struct{ *fakeConfig }

func (c checking) Publish(ctx context.Context, s tenant.Scope, m tenant.Mutation, in configrepo.PublishInput) (configrepo.Revision, bool, error) {
	time.Sleep(2*configrepo.CheckTimeout - time.Second)
	return c.fakeConfig.Publish(ctx, s, m, in)
}

func (c checking) Rollback(ctx context.Context, s tenant.Scope, m tenant.Mutation, in configrepo.RollbackInput) (configrepo.Revision, bool, error) {
	time.Sleep(2*configrepo.CheckTimeout - time.Second)
	return c.fakeConfig.Rollback(ctx, s, m, in)
}

// The answer to a request that has a commit checked is still sent when the
// check took all the time it has.
func TestTheAnswerWaitsForTheCheck(t *testing.T) {
	for path, body := range map[string]string{
		"/v1/config/revisions":                           publishBody,
		"/v1/config/scopes/" + testScopeID + "/rollback": rollbackBody,
	} {
		t.Run(path, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				start := time.Now()
				fake := newFakeIdentity()
				fake.put(testToken, fake.principal(), true)
				router := NewRouter(Options{Identity: fake, Config: checking{&fakeConfig{}}})
				ctx := context.WithValue(context.Background(), http.ServerContextKey, &http.Server{WriteTimeout: 30 * time.Second})
				r := httptest.NewRequestWithContext(ctx, "POST", path, strings.NewReader(body))
				r.ProtoMajor = 2
				r.Header.Set("Content-Type", "application/json")
				r.Header.Set("Idempotency-Key", testKey)
				r.AddCookie(&http.Cookie{Name: loopbackCookieName, Value: testToken})
				w := &recordingDeadlines{ResponseRecorder: httptest.NewRecorder()}
				TrackWriteLimit(w, r, router)
				if w.Code != http.StatusAccepted || !slices.Equal(w.deadlines, []time.Time{{}, start.Add(answerTimeout)}) {
					t.Errorf("%d after %s, deadlines %v: %s", w.Code, time.Since(start), w.deadlines, w.Body)
				}
			})
		})
	}
}
