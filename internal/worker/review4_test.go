package worker

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	workerv1 "github.com/heracles-jo/ai-engineering-os/api/gen/worker/v1"
)

// B-L10 of the fourth review: only an answer to a message sent and not
// answered yet keeps a stream alive. A gateway that says the answer to the
// Hello again and again, and answers no heartbeat, is silent: the Worker
// ends the stream and opens another.
func TestAnAnswerSaidAgainIsNoSignOfLife(t *testing.T) {
	p, script := startUpdateScript(t, nil)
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
			// To every heartbeat, the answer to the Hello again.
			if msg.GetHeartbeat() != nil {
				if err := stream.Send(ctlAck(helloSeq)); err != nil {
					return err
				}
			}
		}
	}
	r := start(t, p.enroll(), nil)
	waitFor(t, "a second stream", func() bool { hellos, _, _ := script.snapshot(); return len(hellos) >= 2 })
	r.stillRunning()
	r.stop()
}

// B-L10 of the fourth review: an answer to nothing the Worker sent is no
// progress. Streams that end at once after one are counted as quick.
func TestAnAnswerToNothingSentIsNoProgress(t *testing.T) {
	alternating(t, func(_ int, stream serverStream) error {
		return stream.Send(ctlAck(99))
	}, 4, time.Minute)
}

// B-L10 of the fourth review: an update kept already is no progress. The
// first stream's update is new; the next streams send it again.
func TestAnUpdateSentAgainIsNoProgress(t *testing.T) {
	alternating(t, func(_ int, stream serverStream) error {
		return stream.Send(&workerv1.ControlEnvelope{Seq: 8, Payload: &workerv1.ControlEnvelope_Update{Update: &workerv1.ControlUpdate{Seq: 1}}})
	}, 5, time.Minute)
}

// B-L10 of the fifth review: the gateway answers Hellos and heartbeats,
// not the Worker's acknowledgement of an update. An answer to that
// acknowledgement is no sign of life and no progress: streams that bring
// an update kept already, answer its acknowledgement and then change what
// the Worker trusts are quick, as in TestAnUpdateSentAgainIsNoProgress.
func TestAnAnswerToAnAcknowledgementIsNoProgress(t *testing.T) {
	alternating(t, func(_ int, stream serverStream) error {
		if err := stream.Send(&workerv1.ControlEnvelope{Seq: 8, Payload: &workerv1.ControlEnvelope_Update{Update: &workerv1.ControlUpdate{Seq: 1}}}); err != nil {
			return err
		}
		for {
			msg, err := stream.Recv()
			if err != nil {
				return err
			}
			if msg.GetAck() != nil {
				return stream.Send(ctlAck(msg.GetSeq()))
			}
		}
	}, 5, time.Minute)
}

// Claude's L1 of the fourth review: an update the Worker keeps is progress
// (ADR-031 decision 11). Every stream brings a new one: the Worker never
// waits.
func TestANewUpdateIsProgress(t *testing.T) {
	alternating(t, func(attempt int, stream serverStream) error {
		return stream.Send(&workerv1.ControlEnvelope{Seq: 8, Payload: &workerv1.ControlEnvelope_Update{Update: &workerv1.ControlUpdate{Seq: uint64(attempt)}}})
	}, 0, time.Minute)
}

// B-M13 of the fourth review (ADR-015): the directory configuration is
// applied to and the state directory are kept apart as the Worker was
// given them, as before this task. Here a link stands for macOS's /tmp,
// which the system takes to /private/tmp: the state directory under the
// directory to apply to, or this under that, each spelled through the
// link, is refused; the configuration is not followed and nothing is
// written to apply it.
func TestTheDirectoriesStayApart(t *testing.T) {
	for name, nested := range map[string]func(root string) (state, sync string){
		"the state directory under the other": func(root string) (string, string) {
			return filepath.Join(root, "demo", "personal", "state"), filepath.Join(root, "demo")
		},
		"the other under the state directory": func(root string) (string, string) {
			return filepath.Join(root, "demo"), filepath.Join(root, "demo", "apply")
		},
	} {
		t.Run(name, func(t *testing.T) {
			store := newConfigStore(t)
			p := startConfigPlane(t, store)
			store.publish("user", map[string]string{"notes.md": "v1\n"})
			base := t.TempDir()
			if err := os.MkdirAll(filepath.Join(base, "private-tmp"), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(filepath.Join(base, "private-tmp"), filepath.Join(base, "tmp")); err != nil {
				t.Fatal(err)
			}
			state, sync := nested(filepath.Join(base, "tmp"))
			if _, err := Enroll(ctx, EnrollOptions{StateDir: state, Server: p.addr, ServerPin: p.pin, Code: testCode, KeyStorage: StorageFile}); err != nil {
				t.Fatal(err)
			}
			r := start(t, state, followOptions(sync))
			waitFor(t, "the configuration to be refused", func() bool {
				return strings.Contains(r.logs.String(), "configuration is not followed")
			})
			r.stillRunning()
			r.stop()
			if _, err := os.Stat(filepath.Join(sync, "personal", "notes.md")); !os.IsNotExist(err) {
				t.Fatalf("applied: %v", err)
			}
		})
	}
}
