package gateway

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	workerv1 "github.com/heracles-jo/ai-engineering-os/api/gen/worker/v1"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

func TestAwaitConfig(t *testing.T) {
	bothTransports(t, func(t *testing.T, wss bool) {
		shared := tenant.ID{4}
		want := map[tenant.ID]tenant.ID{testConfigScope: testRevision, shared: {}}
		store := &fakeConfigStore{await: func(_ context.Context, seen map[tenant.ID]tenant.ID) (bool, error) {
			if !reflect.DeepEqual(seen, want) {
				t.Errorf("seen %v, want %v", seen, want)
			}
			return true, nil
		}}
		h := startConfig(t, nil, time.Nanosecond, store)
		h.wss = wss
		cert := h.ca.client(t)
		c, ctx := h.configClient(&cert)
		id := tenant.FormatID(testConfigScope)
		for _, bad := range [][]*workerv1.ConfigSeenHead{
			{{ScopeId: "bad"}}, {{ScopeId: id, RevisionId: "bad"}}, {{ScopeId: id}, {ScopeId: id}},
		} {
			if _, err := c.AwaitConfig(ctx, &workerv1.AwaitConfigRequest{Scope: testScope, Seen: bad}); status.Code(err) != codes.InvalidArgument {
				t.Fatalf("seen %v: %v", bad, err)
			}
		}
		req := &workerv1.AwaitConfigRequest{Scope: testScope, Seen: []*workerv1.ConfigSeenHead{
			{ScopeId: id, RevisionId: tenant.FormatID(testRevision)}, {ScopeId: tenant.FormatID(shared)},
		}}
		store.set(func(f *fakeConfigStore) { f.failure = errors.New("database away") })
		if _, err := c.AwaitConfig(ctx, req); status.Code(err) != codes.Unavailable {
			t.Fatalf("store failure: %v", err)
		}
		store.set(func(f *fakeConfigStore) { f.failure = nil })
		for range 5 {
			res, err := c.AwaitConfig(ctx, req)
			if err != nil || !res.GetChanged() {
				t.Fatalf("hint %v, error %v", res, err)
			}
			if _, err := c.ListConfig(ctx, &workerv1.ListConfigRequest{Scope: testScope}); err != nil {
				t.Fatal(err)
			}
		}
	})
}

func TestAwaitConfigHeldAcrossTransports(t *testing.T) {
	bothTransports(t, func(t *testing.T, wss bool) {
		t.Parallel()
		started := make(chan struct{})
		store := &fakeConfigStore{await: func(ctx context.Context, _ map[tenant.ID]tenant.ID) (bool, error) {
			close(started)
			select {
			case <-ctx.Done():
				return false, ctx.Err()
			case <-time.After(20 * time.Second):
				return false, nil
			}
		}}
		h := startConfig(t, nil, time.Nanosecond, store)
		// The tunnel is idle only without streams. Its write progress
		// timeout (two test leases) applies only while writing.
		h.gw.wssIdle.Store(int64(time.Second))
		cert := h.ca.client(t)
		h.wss = wss
		c, _ := h.configClient(&cert)
		h.wss = !wss
		other, _ := h.configClient(&cert)
		ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
		defer cancel()
		req := &workerv1.AwaitConfigRequest{Scope: testScope}
		done := make(chan error, 1)
		go func() {
			res, err := c.AwaitConfig(ctx, req)
			if res.GetChanged() {
				t.Error("a timeout was reported as a change")
			}
			done <- err
		}()
		select {
		case <-started:
		case err := <-done:
			t.Fatalf("wait ended before reaching the store: %v", err)
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
		store.set(func(f *fakeConfigStore) { f.await = nil })
		if _, err := other.AwaitConfig(ctx, req); status.Code(err) != codes.ResourceExhausted {
			t.Fatalf("second wait: %v", err)
		}
		// An older client can still list while the wait is held.
		if _, err := other.ListConfig(ctx, &workerv1.ListConfigRequest{Scope: testScope}); err != nil {
			t.Fatal(err)
		}
		another := h.ca.client(t)
		independent, _ := h.configClient(&another)
		if _, err := independent.AwaitConfig(ctx, req); err != nil {
			t.Fatalf("another certificate: %v", err)
		}
		if err := <-done; err != nil {
			t.Fatalf("held wait: %v", err)
		}
		if _, err := other.AwaitConfig(ctx, req); err != nil {
			t.Fatalf("next wait: %v", err)
		}
	})
}

func TestImmediateAwaitConfigIsLimited(t *testing.T) {
	store := &fakeConfigStore{await: func(context.Context, map[tenant.ID]tenant.ID) (bool, error) {
		return true, nil
	}}
	h := startConfig(t, nil, time.Nanosecond, store)
	cert := h.ca.client(t)
	c, ctx := h.configClient(&cert)
	req := &workerv1.AwaitConfigRequest{Scope: testScope}
	for range configCalls {
		if _, err := c.AwaitConfig(ctx, req); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := c.AwaitConfig(ctx, req); status.Code(err) != codes.ResourceExhausted {
		t.Fatalf("call over the limit: %v", err)
	}
}
