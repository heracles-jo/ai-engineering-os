package controlplane

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/configrepo"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

// lasting is a service whose publications and rollbacks take a while, or end
// when their request does. It tells which.
type lasting struct {
	*fakeConfig
	entered chan struct{}
	ended   chan error
	takes   time.Duration
}

func (l *lasting) work(ctx context.Context) error {
	l.entered <- struct{}{}
	select {
	case <-ctx.Done():
		l.ended <- ctx.Err()
		return ctx.Err()
	case <-time.After(l.takes):
		l.ended <- nil
		return nil
	}
}

func (l *lasting) Publish(ctx context.Context, s tenant.Scope, m tenant.Mutation, in configrepo.PublishInput) (configrepo.Revision, bool, error) {
	if err := l.work(ctx); err != nil {
		return configrepo.Revision{}, false, err
	}
	return l.fakeConfig.Publish(ctx, s, m, in)
}

func (l *lasting) Rollback(ctx context.Context, s tenant.Scope, m tenant.Mutation, in configrepo.RollbackInput) (configrepo.Revision, bool, error) {
	if err := l.work(ctx); err != nil {
		return configrepo.Revision{}, false, err
	}
	return l.fakeConfig.Rollback(ctx, s, m, in)
}

// sooner has the time of an answer end after a moment, where the handler gives
// it minutes.
type sooner struct{ http.ResponseWriter }

func (s sooner) Unwrap() http.ResponseWriter { return s.ResponseWriter }

func (s sooner) SetWriteDeadline(until time.Time) error {
	if time.Until(until) > time.Minute {
		until = time.Now().Add(300 * time.Millisecond)
	}
	return http.NewResponseController(s.ResponseWriter).SetWriteDeadline(until)
}

// What a publication or a rollback over REST does when its client leaves, and
// when the time of its answer is over. A client that leaves ends it. The time of
// the answer ends it over HTTP/2; over HTTP/1 it goes on and nobody hears the
// answer. In every case the client has none, and asks again with its key: what
// comes of that is TestARequestThatIsGivenUp of configrepo.
func TestAPublicationWithoutItsClient(t *testing.T) {
	for _, proto := range []string{"HTTP/1.1", "HTTP/2.0"} {
		for path, body := range map[string]string{
			"/v1/config/revisions":                           publishBody,
			"/v1/config/scopes/" + testScopeID + "/rollback": rollbackBody,
		} {
			for _, leaves := range []bool{true, false} {
				how := "the time of the answer is over"
				if leaves {
					how = "the client leaves"
				}
				t.Run(proto+path+"/"+how, func(t *testing.T) {
					fake := newFakeIdentity()
					fake.put(testToken, fake.principal(), true)
					service := &lasting{fakeConfig: &fakeConfig{}, entered: make(chan struct{}, 1), ended: make(chan error, 1), takes: 20 * time.Second}
					if !leaves {
						service.takes = time.Second
					}
					router := NewRouter(Options{Identity: fake, Config: service})
					srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
						TrackWriteLimit(w, r, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
							if !leaves {
								w = sooner{w}
							}
							router.ServeHTTP(w, r)
						}))
					}))
					// The browser listener's limits, shorter: neither ends such a request.
					srv.Config.ReadTimeout, srv.Config.WriteTimeout = 200*time.Millisecond, 250*time.Millisecond
					srv.EnableHTTP2 = proto == "HTTP/2.0"
					srv.StartTLS()
					defer srv.Close()

					ctx, leave := context.WithCancel(t.Context())
					defer leave()
					r, err := http.NewRequestWithContext(ctx, http.MethodPost, srv.URL+path, strings.NewReader(body))
					if err != nil {
						t.Fatal(err)
					}
					r.Header.Set("Content-Type", "application/json")
					r.Header.Set("Idempotency-Key", testKey)
					r.AddCookie(&http.Cookie{Name: loopbackCookieName, Value: testToken})
					heard := make(chan error, 1)
					go func() {
						res, err := srv.Client().Do(r)
						if err == nil {
							if res.Proto != proto {
								t.Errorf("over %s", res.Proto)
							}
							var said []byte
							said, err = io.ReadAll(res.Body)
							res.Body.Close()
							if err == nil {
								t.Errorf("answered %s %s", res.Status, said)
							}
						}
						heard <- err
					}()
					select {
					case <-service.entered:
					case err := <-heard:
						t.Fatalf("the service was not asked: %v", err)
					}
					if leaves {
						time.Sleep(400 * time.Millisecond) // the server's own limits passed
						leave()
					}
					ended := <-service.ended
					if goesOn := !leaves && proto == "HTTP/1.1"; goesOn != (ended == nil) || ended != nil && !errors.Is(ended, context.Canceled) {
						t.Errorf("what the service did ended with %v", ended)
					}
					if err := <-heard; err == nil {
						t.Error("the client had an answer")
					}
				})
			}
		}
	}
}
