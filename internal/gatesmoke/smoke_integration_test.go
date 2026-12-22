//go:build integration

package gatesmoke_test

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestP1GateSmoke(t *testing.T) {
	started := time.Now()
	l := newLab(t)
	t.Logf("setup: long=%t elapsed=%s", l.long, time.Since(started))
	l.connectBoth()
	delay := l.publishAndConflict()
	l.excludeSecrets()
	l.offline()
	l.revoke()
	l.measure(delay)
}

// Defer the elapsed log so a failed scenario also records its duration.
func scenario(t *testing.T, name string) func() {
	t.Helper()
	t.Log(name)
	started := time.Now()
	return func() {
		t.Helper()
		t.Logf("%s elapsed=%s", name, time.Since(started))
	}
}

type report struct {
	Kind, Status, AppliedRevisionID          string
	AppliedSeq, UnsyncedCount, ConflictCount int
	ReportedAt                               time.Time
	Conflicts                                []struct{ Path, BaseSHA256, MineSHA256, TheirsSHA256 string }
}

type worker struct {
	ID, Name, Status string
	Connected        bool
	LastSeenAt       time.Time
	Config           []report
}

func (w worker) personal() report {
	for _, c := range w.Config {
		if c.Kind == "user" {
			return c
		}
	}
	return report{}
}

func (l *lab) workers() (worker, worker) {
	var list struct{ Items []worker }
	l.request("GET", "/v1/workers", nil, 200, &list)
	var a, b worker
	for _, w := range list.Items {
		switch w.Name {
		case "gate-a":
			a = w
		case "gate-b":
			b = w
		}
	}
	if len(list.Items) != 2 || a.ID == "" || b.ID == "" || a.ID == b.ID {
		l.t.Fatal("expected two distinct enrolled workers")
	}
	return a, b
}

func (l *lab) connectBoth() {
	defer scenario(l.t, "a: enroll and wait for both initial directory surveys")()
	l.a, l.b = l.enroll("gate-a"), l.enroll("gate-b")
	l.a.connect("engineering.worker.v1.WorkerGateway/Connect")
	l.b.connect("engineering.worker.v1.WorkerConfig/PublishConfig")
	waitFor(l.t, "both active streams and initial personal reports", 45*time.Second, func() bool {
		l.a.p.alive(l.t)
		l.b.p.alive(l.t)
		a, b := l.workers()
		return a.Connected && b.Connected && a.Status == "active" && b.Status == "active" &&
			a.personal().Status == "applied" && b.personal().Status == "applied"
	})
}

type revision struct {
	ID, ScopeID, Parent, GitCommit, ManifestHash string
	Seq                                          int
	CreatedAt                                    time.Time
}

func (l *lab) history() []revision {
	var list struct{ Items []revision }
	l.request("GET", "/v1/config/revisions", nil, 200, &list)
	return list.Items
}

func (l *lab) published(seq int) revision {
	var head revision
	waitFor(l.t, fmt.Sprintf("publication of revision %d", seq), 90*time.Second, func() bool {
		l.a.p.alive(l.t)
		h := l.history()
		if len(h) < seq {
			return false
		}
		head = h[0]
		if len(h) != seq || head.Seq != seq || head.ID == "" || head.CreatedAt.IsZero() {
			l.t.Fatal("unexpected revision history")
		}
		return true
	})
	return head
}

func (l *lab) applied(head revision, conflicts int) report {
	var c report
	waitFor(l.t, fmt.Sprintf("both reports for revision %d (%d conflicts on B)", head.Seq, conflicts), 50*time.Second, func() bool {
		l.a.p.alive(l.t)
		l.b.p.alive(l.t)
		a, b := l.workers()
		c = b.personal()
		return a.Connected && b.Connected && a.personal().Status == "applied" && c.Status == "applied" &&
			a.personal().AppliedRevisionID == head.ID && c.AppliedRevisionID == head.ID && c.AppliedSeq == head.Seq && c.ConflictCount == conflicts
	})
	return c
}

func digest(text string) string {
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:])
}

const (
	base   = "initial\n"
	winner = "from A\n"
	local  = "from B\n"
)

type firstChange struct {
	publishToReport time.Duration
	editToObserved  time.Duration
}

func (l *lab) publishAndConflict() firstChange {
	t := l.t
	defer scenario(t, "b: publish, apply, then race two edits on the same base")()
	edit := time.Now()
	l.a.write("theme.txt", base)
	first := l.published(1)
	c := l.applied(first, 0)
	l.b.expect("theme.txt", base)
	delay := firstChange{
		// PostgreSQL transaction timestamps, independent of REST polling.
		publishToReport: c.ReportedAt.Sub(first.CreatedAt),
		// Local upper bound including both reports, REST polling and file check.
		editToObserved: time.Since(edit),
	}
	if delay.publishToReport <= 0 {
		t.Fatal("missing or invalid publish-to-report duration")
	}

	l.b.write("theme.txt", local)
	waitFor(t, "B's first PublishConfig stream", 65*time.Second, func() bool {
		l.b.p.alive(t)
		return strings.Contains(l.b.p.events(), "prepared\n")
	})
	l.a.write("theme.txt", winner)
	second := l.published(2)
	_, err := fmt.Fprintln(l.b.p.in, first.ID)
	check(t, err)
	waitFor(t, "B's stale expected_parent_id and ParentMismatch on that RPC", 15*time.Second, func() bool {
		return strings.Contains(l.b.p.events(), "parent_mismatch\n")
	})
	c = l.applied(second, 1)
	if len(c.Conflicts) != 1 {
		t.Fatal("missing reported conflict")
	}
	x := c.Conflicts[0]
	if x.Path != "theme.txt" || x.BaseSHA256 != digest(base) || x.MineSHA256 != digest(local) || x.TheirsSHA256 != digest(winner) {
		t.Fatal("conflict does not preserve all three versions")
	}
	l.a.expect("theme.txt", winner)
	l.b.expect("theme.txt", local)
	// Also check the signed-in caller's equivalent CAS failure.
	var result struct{ Code string }
	l.request("POST", "/v1/config/revisions", map[string]string{
		"scopeId": second.ScopeID, "expectedParent": first.ID, "gitCommit": second.GitCommit, "manifestHash": second.ManifestHash,
	}, 409, &result)
	h := l.history()
	if result.Code != "parent_mismatch" || len(h) != 2 || h[0].ID != second.ID || h[0].Parent != first.ID || h[1].ID != first.ID {
		t.Fatal("stale CAS did not preserve history")
	}
	// Explicitly choose B. Both edits must now be recoverable in history.
	run(t, l.command("worker", "config", "resolve", "--state-dir", l.b.state, "--mine", "theme.txt"))
	l.applied(l.published(3), 0)
	l.a.expect("theme.txt", local)
	l.b.expect("theme.txt", local)
	return delay
}

func (m machine) noSecrets() {
	m.t.Helper()
	for _, name := range []string{"auth.json", "sample.toml"} {
		if _, err := os.Lstat(m.file(name)); !errors.Is(err, os.ErrNotExist) {
			m.t.Fatalf("%s not confirmed absent on B", name)
		}
	}
}

func (l *lab) excludeSecrets() {
	t := l.t
	defer scenario(t, "c: exercise both path exclusion and server scanning alongside a publishable change")()
	l.a.write("auth.json", "{}\n")
	// Synthetic only, shaped like the scanner's startup self-test.
	l.a.write("sample.toml", "token = \"ghp_"+(rand.Text() + rand.Text())[:36]+"\"\n")
	l.a.write("safe.txt", "allowed\n")
	head := l.published(4)
	l.applied(head, 0)
	a, _ := l.workers()
	status := run(t, l.command("worker", "config", "status", "--state-dir", l.a.state))
	if a.personal().UnsyncedCount != 2 || !strings.Contains(status, "not sent: auth.json (path.secret_name)") ||
		!strings.Contains(status, "not sent: sample.toml (secret.") {
		t.Fatal("expected separate path and secret scanner refusals")
	}
	l.b.expect("safe.txt", "allowed\n")
	l.b.noSecrets()
}

// The public store view lists the paths and hashes in every published tree.
// Check the whole chain, including revisions superseded while B was away.
func (l *lab) verifyStore() {
	h := l.history()
	if len(h) != 5 {
		l.t.Fatal("expected exactly five published revisions")
	}
	for i, r := range h {
		if r.Seq != 5-i || (i+1 < len(h) && r.Parent != h[i+1].ID) {
			l.t.Fatal("revision chain changed")
		}
		want := map[string]string{"theme.txt": winner}
		if r.Seq == 1 {
			want["theme.txt"] = base
		}
		if r.Seq >= 3 {
			want["theme.txt"] = local
		}
		if r.Seq >= 4 {
			want["safe.txt"] = "allowed\n"
		}
		if r.Seq == 5 {
			want["offline.txt"] = "catch up\n"
		}
		var files struct {
			Items []struct{ Path, SHA256 string }
		}
		l.request("GET", "/v1/config/revisions/"+r.ID+"/files?scopeId="+r.ScopeID, nil, 200, &files)
		for _, f := range files.Items {
			if data, ok := want[f.Path]; !ok || digest(data) != f.SHA256 {
				l.t.Fatalf("unexpected file or content in revision %d", r.Seq)
			}
			delete(want, f.Path)
		}
		if len(want) != 0 {
			l.t.Fatalf("missing files in revision %d", r.Seq)
		}
	}
}

func (l *lab) offline() {
	t := l.t
	defer scenario(t, "d: disconnect B, publish while it is stopped and resume with the same state")()
	l.b.p.stop(t)
	if !l.b.p.cmd.ProcessState.Success() {
		t.Fatal("B did not stop cleanly")
	}
	waitFor(t, "B offline", 30*time.Second, func() bool {
		a, b := l.workers()
		return a.Connected && !b.Connected && b.Status == "active"
	})
	l.a.write("offline.txt", "catch up\n")
	head := l.published(5)
	_, b := l.workers()
	if _, err := os.Lstat(l.b.file("offline.txt")); !errors.Is(err, os.ErrNotExist) || b.Connected || b.personal().AppliedSeq != 4 {
		t.Fatal("B did not remain offline at revision 4")
	}
	l.b.connect("")
	l.applied(head, 0)
	l.b.expect("offline.txt", "catch up\n")
	l.b.expect("safe.txt", "allowed\n")
	l.b.expect("theme.txt", local)
	l.b.noSecrets()
	l.verifyStore()
}

func (p *process) refused(t *testing.T, retry bool) {
	t.Helper()
	select {
	case <-p.done:
		if p.cmd.ProcessState.ExitCode() != 1 || !strings.Contains(p.stderr.String(), `"msg":"refused by the Control Plane"`) ||
			(retry && strings.Contains(p.stderr.String(), `"msg":"connected"`)) {
			t.Fatal("expected certificate refusal and exit 1")
		}
	case <-time.After(35 * time.Second):
		t.Fatal("revoked worker did not exit")
	}
}

func (l *lab) revoke() {
	t := l.t
	defer scenario(t, "e: revoke connected B and try the same certificate again")()
	a, b := l.workers()
	if !a.Connected || !b.Connected {
		t.Fatal("lost a stream before revoke")
	}
	var revoked worker
	l.request("POST", "/v1/workers/"+b.ID+"/revoke", nil, 200, &revoked)
	if revoked.ID != b.ID || revoked.Status != "revoked" || revoked.Connected {
		t.Fatal("revoke failed")
	}
	l.b.p.refused(t, false)
	l.b.connect("")
	l.b.p.refused(t, true)
	waitFor(t, "A's next heartbeat with B still revoked", 35*time.Second, func() bool {
		now, other := l.workers()
		if !now.Connected || now.ID != a.ID || other.ID != b.ID || other.Status != "revoked" || other.Connected {
			t.Fatal("wrong worker state after revocation")
		}
		return now.LastSeenAt.After(a.LastSeenAt)
	})
}

func rss(t *testing.T, p *process) *int {
	t.Helper()
	p.alive(t)
	out, err := exec.CommandContext(t.Context(), "ps", "-o", "rss=", "-p", strconv.Itoa(p.cmd.Process.Pid)).Output()
	p.alive(t)
	if err != nil {
		t.Logf("SKIP RSS %s: ps -o rss= unavailable on %s (%v)", filepath.Base(p.cmd.Path), runtime.GOOS, err)
		return nil
	}
	n, err := strconv.Atoi(strings.TrimSpace(string(out)))
	if err != nil || n <= 0 {
		t.Fatal("invalid ps RSS")
	}
	return &n
}

func (l *lab) measure(delay firstChange) {
	t := l.t
	defer scenario(t, "f: sample heartbeat/ack pairs from A and live RSS")()
	minPairs, timeout := 1, 35*time.Second
	if l.long {
		minPairs, timeout = 20, 330*time.Second
	}
	// The probe has been recording since A connected in scenario a.
	var events string
	waitFor(t, fmt.Sprintf("%d heartbeat pairs", minPairs), timeout, func() bool {
		l.a.p.alive(t)
		events = l.a.p.events()
		return strings.Count(events, "rtt ") >= minPairs
	})
	var ns []int64
	if strings.Count(events, "stream\n") != 1 {
		t.Fatal("A did not keep its original stream")
	}
	for line := range strings.Lines(events) {
		if raw, ok := strings.CutPrefix(line, "rtt "); ok {
			n, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
			if err != nil || n <= 0 {
				t.Fatal("invalid heartbeat RTT")
			}
			ns = append(ns, n)
		}
	}
	slices.Sort(ns)
	n := len(ns)
	if n < minPairs {
		t.Fatal("too few heartbeat pairs")
	}
	data, err := json.Marshal(map[string]any{
		"heartbeat_rtt_ns":      map[string]int64{"count": int64(n), "min": ns[0], "median": (ns[(n-1)/2] + ns[n/2]) / 2, "p95": ns[(95*n-1)/100], "max": ns[n-1]},
		"long":                  l.long,
		"publish_to_applied_ns": delay.publishToReport.Nanoseconds(),
		"edit_to_observed_ns":   delay.editToObserved.Nanoseconds(),
		"controlplane_rss_kib":  rss(t, l.cp), "worker_a_rss_kib": rss(t, l.a.p),
	})
	check(t, err)
	t.Logf("P1_GATE_METRICS %s", data)
}
