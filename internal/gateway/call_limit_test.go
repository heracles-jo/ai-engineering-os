package gateway

import (
	"context"
	"errors"
	"io"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	workerv1 "github.com/heracles-jo/ai-engineering-os/api/gen/worker/v1"
	"github.com/heracles-jo/ai-engineering-os/internal/configrepo"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

// holding is a store whose publications and rollbacks last until their call
// ends, which it tells. reads: a publication is entered when its bundle is being
// read, and not when it was.
type holding struct {
	*fakeConfigStore
	reads   bool
	entered chan struct{}
	ended   chan error
}

func (h *holding) wait(ctx context.Context) error {
	h.entered <- struct{}{}
	select {
	case <-ctx.Done():
		h.ended <- ctx.Err()
		return ctx.Err()
	case <-time.After(20 * time.Second):
		h.ended <- nil
		return nil
	}
}

func (h *holding) WorkerPublish(ctx context.Context, _ configrepo.WorkerPeer, _, _ tenant.ID, bundle io.Reader) (configrepo.Revision, error) {
	if h.reads {
		h.entered <- struct{}{}
	}
	if _, err := io.Copy(io.Discard, bundle); err != nil || h.reads {
		h.ended <- err
		return configrepo.Revision{}, err
	}
	return configrepo.Revision{}, h.wait(ctx)
}

func (h *holding) WorkerRollback(ctx context.Context, _ configrepo.WorkerPeer, _, _ tenant.ID, _ int64) (configrepo.Revision, error) {
	return configrepo.Revision{}, h.wait(ctx)
}

// uploads sends the start of a publication and a piece of its bundle.
func uploads(ctx context.Context, c workerv1.WorkerConfigClient) (grpc.ClientStreamingClient[workerv1.PublishConfigRequest, workerv1.PublishConfigResponse], error) {
	stream, err := c.PublishConfig(ctx)
	if err == nil {
		err = stream.Send(&workerv1.PublishConfigRequest{Start: startOf(testScope)})
	}
	if err == nil {
		err = stream.Send(&workerv1.PublishConfigRequest{Bundle: []byte("B")})
	}
	return stream, err
}

// A publication or a rollback of a Worker lasts no longer than a call may, or
// than the Worker stays: then what the store does for it is ended too, and does
// not go on for the rest of the longer time the store would give it. The Worker
// is told that the call failed, and nothing that it takes for a refusal. Its
// next call is served.
func TestTheStoreStopsWithTheCall(t *testing.T) {
	bothTransports(t, func(t *testing.T, wss bool) {
		calls := map[string]func(context.Context, workerv1.WorkerConfigClient) error{
			"publication": func(ctx context.Context, c workerv1.WorkerConfigClient) error {
				_, err := publish(ctx, c, startOf(testScope), []byte("B"))
				return err
			},
			"upload": func(ctx context.Context, c workerv1.WorkerConfigClient) error { // which does not come to its end
				stream, err := uploads(ctx, c)
				if err == nil || errors.Is(err, io.EOF) {
					err = stream.RecvMsg(new(workerv1.PublishConfigResponse))
				}
				return err
			},
			"rollback": func(ctx context.Context, c workerv1.WorkerConfigClient) error {
				_, err := c.RollbackConfig(ctx, rollbackOf(testScope))
				return err
			},
		}
		for name, call := range calls {
			for _, leaves := range []bool{false, true} {
				how := "its time is over"
				if leaves {
					how = "the Worker leaves"
				}
				t.Run(name+"/"+how, func(t *testing.T) {
					store := &holding{fakeConfigStore: &fakeConfigStore{}, reads: name == "upload", entered: make(chan struct{}, 4), ended: make(chan error, 4)}
					h := startConfig(t, nil, time.Nanosecond, store)
					h.wss = wss
					if !leaves {
						h.gw.configTimeout.Store(int64(700 * time.Millisecond))
					}
					cert := h.ca.client(t)
					for range 2 { // the second finds the place of the first free
						c, ctx := h.configClient(&cert)
						ctx, leave := context.WithCancel(ctx)
						defer leave()
						answered := make(chan error, 1)
						ask := func() { answered <- call(ctx, c) }
						go ask()
						for in := false; !in; {
							select {
							case <-store.entered:
								in = true
							case err := <-answered:
								// A place is free once the gateway saw that the one before left.
								if status.Code(err) != codes.ResourceExhausted {
									t.Fatalf("answered before the store was asked: %v", err)
								}
								time.Sleep(10 * time.Millisecond)
								go ask()
							}
						}
						if leaves {
							leave()
						}
						if err := <-store.ended; err == nil {
							t.Error("the store went on")
						}
						err := <-answered
						switch status.Code(err) {
						case codes.OK, codes.NotFound, codes.PermissionDenied, codes.InvalidArgument, codes.Unimplemented, codes.Unauthenticated:
							t.Errorf("the Worker was told %v", err)
						}
					}
				})
			}
		}
	})
}

// The time of a publication begins again when all of the bundle is there: it is
// as long for the upload, and once more for the check.
func TestTheCheckHasItsOwnTime(t *testing.T) {
	bothTransports(t, func(t *testing.T, wss bool) {
		const limit = 2 * time.Second
		store := &holding{fakeConfigStore: &fakeConfigStore{}, entered: make(chan struct{}, 1), ended: make(chan error, 1)}
		h := startConfig(t, nil, time.Nanosecond, store)
		h.wss = wss
		h.gw.configTimeout.Store(int64(limit))
		cert := h.ca.client(t)
		c, ctx := h.configClient(&cert)
		stream, err := uploads(ctx, c)
		if err != nil {
			t.Fatal(err)
		}
		time.Sleep(limit * 3 / 4)
		sent := time.Now()
		if _, err := stream.CloseAndRecv(); err == nil {
			t.Error("the call did not end")
		}
		if had := time.Since(sent); had < limit*3/4 {
			t.Errorf("the check had %s, of %s", had, limit)
		}
		if err := <-store.ended; err == nil {
			t.Error("the store went on")
		}
	})
}
