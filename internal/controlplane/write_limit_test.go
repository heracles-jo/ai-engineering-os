package controlplane

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/identity"
)

type recordingDeadlines struct {
	*httptest.ResponseRecorder
	deadlines []time.Time
}

func (w *recordingDeadlines) SetWriteDeadline(d time.Time) error {
	w.deadlines = append(w.deadlines, d)
	return nil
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
					// Clear, restore at headers, then the 10s write limit at 0, 15 and 30s.
					if len(w.deadlines) != 5 || !w.deadlines[0].IsZero() || w.deadlines[1] != start.Add(30*time.Second) {
						t.Fatalf("stream deadlines: %v", w.deadlines)
					}
					for i, d := range w.deadlines[2:] {
						if d.Sub(start) != time.Duration(10+15*i)*time.Second {
							t.Errorf("stream write %d: deadline %s", i, d.Sub(start))
						}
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
