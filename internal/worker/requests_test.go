package worker

import (
	"fmt"
	"sync"
	"testing"
	"time"

	workerv1 "github.com/heracles-jo/ai-engineering-os/api/gen/worker/v1"
)

// lateGateway answers every heartbeat, in order, late by delay: the
// answers to the next heartbeats come after them. answer says what the
// answer to a heartbeat is; it may be more than one message. The answer
// to the Hello is said again every half interval meanwhile, so that the
// stream is never silent.
func (s *updateScript) lateGateway(stream serverStream, delay, interval time.Duration, answer func(msg *workerv1.WorkerEnvelope) []*workerv1.ControlEnvelope) error {
	var mu sync.Mutex
	send := func(env *workerv1.ControlEnvelope) error {
		mu.Lock()
		defer mu.Unlock()
		return stream.Send(env)
	}
	if err := send(ctlAck(helloSeq)); err != nil {
		return err
	}
	done := make(chan struct{})
	defer close(done)
	go func() {
		tick := time.NewTicker(interval / 2)
		defer tick.Stop()
		for {
			select {
			case <-done:
				return
			case <-tick.C:
				if send(ctlAck(helloSeq)) != nil {
					return
				}
			}
		}
	}()
	type due struct {
		at  time.Time
		out []*workerv1.ControlEnvelope
	}
	queue := make(chan due, 1024)
	go func() {
		for {
			select {
			case <-done:
				return
			case d := <-queue:
				select {
				case <-done:
					return
				case <-time.After(time.Until(d.at)):
				}
				for _, env := range d.out {
					if send(env) != nil {
						return
					}
				}
			}
		}
	}()
	for {
		msg, err := stream.Recv()
		if err != nil {
			return nil
		}
		s.record(msg)
		if msg.GetHeartbeat() != nil {
			queue <- due{time.Now().Add(delay), answer(msg)}
		}
	}
}

// B-M3 and A-N3 of the third review: the gateway's answers come late, in
// order, after the next heartbeats were sent. One renewal request is out
// at a time, so the late answer that says its key is spent is the answer
// to the request out, and the Worker drops the key: it does not ask again
// with the key before the answer, and does not lose the answer to a newer
// request for the same key.
func TestALateAnswerToTheRequestOut(t *testing.T) {
	// The answers come 16, 22 and 29 seconds after heartbeats sent every
	// 15 (here in testInterval for 15 seconds).
	for _, late := range []int{16, 22, 29} {
		t.Run(fmt.Sprintf("%ds", late), func(t *testing.T) {
			lateAnswer(t, testInterval*time.Duration(late)/15)
		})
	}
}

func lateAnswer(t *testing.T, delay time.Duration) {
	p, script := startUpdateScript(t, nil)
	p.set(func(p *plane) { p.lifetime = 30 * time.Minute })
	dir := p.enroll()
	var mu sync.Mutex
	first := ""
	script.serve = func(_ int, stream serverStream, _ *workerv1.Hello) error {
		return script.lateGateway(stream, delay, testInterval, func(msg *workerv1.WorkerEnvelope) []*workerv1.ControlEnvelope {
			csr := msg.GetHeartbeat().GetRenewalCsr()
			if csr == "" {
				return []*workerv1.ControlEnvelope{ctlAck(msg.GetSeq())}
			}
			key := keyIDOf(csrKey(t, csr))
			mu.Lock()
			defer mu.Unlock()
			if first == "" {
				first = key
			}
			if key == first {
				return []*workerv1.ControlEnvelope{spentAck(msg.GetSeq())}
			}
			return []*workerv1.ControlEnvelope{ctlAck(msg.GetSeq())}
		})
	}
	r := start(t, dir, nil)
	waitFor(t, "a request for another key", func() bool {
		_, _, got := script.snapshot()
		all := csrs(got)
		return len(all) > 0 && keyIDOf(csrKey(t, all[len(all)-1])) != keyIDOf(csrKey(t, all[0]))
	})
	r.stillRunning()
	r.stop()
	_, _, got := script.snapshot()
	asked := 0
	for _, csr := range csrs(got) {
		if keyIDOf(csrKey(t, csr)) == first {
			asked++
		}
	}
	if asked != 1 {
		t.Fatalf("the spent key was asked for %d times; one request is out at a time", asked)
	}
}

// The answer to a request is taken once: a word that comes again for the
// same heartbeat, saying otherwise, changes nothing.
func TestAnAnswerIsTakenOnce(t *testing.T) {
	p, script := startUpdateScript(t, nil)
	p.set(func(p *plane) { p.lifetime = 30 * time.Minute })
	dir := p.enroll()
	script.serve = func(_ int, stream serverStream, _ *workerv1.Hello) error {
		return script.serveAcks(stream, ctlAck(helloSeq), func(msg *workerv1.WorkerEnvelope) []*workerv1.ControlEnvelope {
			if msg.GetHeartbeat().GetRenewalCsr() == "" {
				return []*workerv1.ControlEnvelope{ctlAck(msg.GetSeq())}
			}
			// Not spent; and then, for the same heartbeat, spent.
			return []*workerv1.ControlEnvelope{ctlAck(msg.GetSeq()), spentAck(msg.GetSeq()), spentAck(msg.GetSeq())}
		})
	}
	r := start(t, dir, nil)
	waitFor(t, "four requests", func() bool { _, _, got := script.snapshot(); return len(csrs(got)) >= 4 })
	r.stillRunning()
	r.stop()
	_, _, got := script.snapshot()
	all := csrs(got)
	key := keyIDOf(csrKey(t, all[0]))
	for i, csr := range all {
		if got := keyIDOf(csrKey(t, csr)); got != key {
			t.Fatalf("request %d is for %s, the first for %s: a word that came again dropped the key", i+1, got, key)
		}
	}
	if st := loadedState(t, dir); st.PendingKeyID != key {
		t.Fatalf("worker.json: %+v", st)
	}
}
