//go:build integration

package gatesmoke_test

import (
	"context"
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

	"github.com/jackc/pgx/v5"

	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
	"github.com/heracles-jo/ai-engineering-os/internal/workerproto"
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
	l.checkRejections()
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

const connectRPC = "engineering.worker.v1.WorkerGateway/Connect"

func (l *lab) connectBoth() {
	defer scenario(l.t, "a: enroll and wait for both initial directory surveys")()
	l.a, l.b = l.enroll("gate-a"), l.enroll("gate-b")
	l.a.connect(connectRPC)
	l.b.connect("engineering.worker.v1.WorkerConfig/PublishConfig")
	l.waitFor("both active streams and initial personal reports", 45*time.Second, func() bool {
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
	l.waitFor(fmt.Sprintf("publication of revision %d", seq), 90*time.Second, func() bool {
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

func (c report) matches(head revision, conflicts int) bool {
	return c.Status == "applied" && c.AppliedRevisionID == head.ID && c.AppliedSeq == head.Seq &&
		c.ConflictCount == conflicts
}

func (l *lab) applied(head revision, conflicts int) report {
	var c report
	l.waitFor(fmt.Sprintf("both reports for revision %d (%d conflicts on B)", head.Seq, conflicts), 50*time.Second, func() bool {
		l.a.p.alive(l.t)
		l.b.p.alive(l.t)
		a, b := l.workers()
		left := a.personal()
		c = b.personal()
		if !a.Connected || !b.Connected || !left.matches(head, 0) || !c.matches(head, conflicts) {
			return false
		}
		if len(left.Conflicts) != 0 || len(c.Conflicts) != conflicts {
			l.t.Fatal("conflict lists disagree with the reported counts")
		}
		return true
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
	l.waitFor("B's first PublishConfig stream", 65*time.Second, func() bool {
		l.b.p.alive(t)
		return strings.Contains(l.b.p.events(), "prepared\n")
	})
	l.a.write("theme.txt", winner)
	second := l.published(2)
	_, err := fmt.Fprintln(l.b.p.in, first.ID)
	check(t, err)
	l.waitFor("B's stale expected_parent_id and ParentMismatch on that RPC", 15*time.Second, func() bool {
		return strings.Contains(l.b.p.events(), "parent_mismatch\n")
	})
	c = l.applied(second, 1)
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
	// Inspect the open conflict before resolve changes B's local state.
	status := run(t, l.command("worker", "config", "status", "--state-dir", l.b.state))
	if !strings.Contains(status, ", 1 in conflict") || !strings.Contains(status, "conflict: theme.txt (") {
		t.Fatal("B's config status did not report the theme.txt conflict")
	}
	diff := run(t, l.command("worker", "config", "diff", "theme.txt", "--state-dir", l.b.state))
	if !strings.Contains(diff, "\n-"+winner) || !strings.Contains(diff, "\n+"+local) {
		t.Fatal("B's config diff did not show both the applied and local edits")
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
	l.checkRejections()
	l.b.expect("safe.txt", "allowed\n")
	l.b.noSecrets()
}

// CLI status merges local exclusions and server refusals. In this fresh DB
// the server must have seen the synthetic scanner fixture, but never refused
// a secret name. Read only rule indicators, under the setup session's scope.
func (l *lab) checkRejections() {
	l.t.Helper()
	var scanner, secretName bool
	check(l.t, tenant.InScope(l.ctx, l.app, l.scope, func(tx pgx.Tx) error {
		return tx.QueryRow(l.ctx, `SELECT
			count(*) FILTER (WHERE strpos(target, 'secret.') > 0) > 0,
			count(*) FILTER (WHERE strpos(target, 'path.secret_name') > 0) > 0
			FROM audit_log WHERE tenant_id = $1 AND action = 'config.rejected'`,
			l.scope.TenantID).Scan(&scanner, &secretName)
	}))
	if secretName {
		l.t.Fatal("server refused path.secret_name: worker sent a locally excluded name")
	}
	if !scanner {
		l.t.Fatal("missing server audit for the synthetic scanner refusal")
	}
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
	l.waitFor("B offline", 30*time.Second, func() bool {
		a, b := l.workers()
		return a.Connected && !b.Connected && b.Status == "active"
	})
	l.a.write("offline.txt", "catch up\n")
	head := l.published(5)
	_, b := l.workers()
	if _, err := os.Lstat(l.b.file("offline.txt")); !errors.Is(err, os.ErrNotExist) || b.Connected || b.personal().AppliedSeq != 4 {
		t.Fatal("B did not remain offline at revision 4")
	}
	l.b.connect(connectRPC)
	l.applied(head, 0)
	l.b.expect("offline.txt", "catch up\n")
	l.b.expect("safe.txt", "allowed\n")
	l.b.expect("theme.txt", local)
	l.b.noSecrets()
	l.verifyStore()
}

func (l *lab) refused(retry bool, since time.Time, timeout time.Duration) {
	t, p := l.t, l.b.p
	t.Helper()
	ctx, cancel := context.WithDeadline(l.ctx, since.Add(timeout))
	defer cancel()
	select {
	case <-p.done:
	case <-ctx.Done():
		t.Fatal("revoked worker did not exit in time")
	}
	events, logs := p.events(), p.stderr.String()
	refused := false
	for line := range strings.Lines(logs) {
		var entry struct{ Msg, Code string }
		if json.Unmarshal([]byte(line), &entry) == nil && entry.Msg == "refused by the Control Plane" && entry.Code == "Unauthenticated" {
			refused = true
		}
	}
	if p.cmd.ProcessState.ExitCode() != 1 || !refused {
		t.Fatal("expected certificate refusal (Unauthenticated) and exit 1")
	}
	if strings.Count(events, "stream\n") != 1 || strings.Contains(logs, `"msg":"disconnected; connecting again"`) {
		t.Fatal("B reconnected before certificate refusal")
	}
	if retry {
		if strings.Contains(logs, `"msg":"connected"`) || strings.Contains(events, "heartbeat ") {
			t.Fatal("B's revoked certificate connected on retry")
		}
		return
	}
	// Earlier beats may have been acknowledged before revocation. The last
	// one must be the only unanswered beat on the original Connect RPC.
	var pending int64
	for line := range strings.Lines(events) {
		if raw, ok := strings.CutPrefix(line, "heartbeat "); ok {
			if pending != 0 {
				t.Fatal("B sent a second heartbeat before refusal")
			}
			ns, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
			check(t, err)
			pending = ns
		} else if strings.HasPrefix(line, "rtt ") {
			// A beat sent during the POST may still be acknowledged.
			if pending >= since.UnixNano() {
				t.Fatal("B's post-revocation heartbeat was acknowledged")
			}
			pending = 0
		}
	}
	// This pins the gateway's current next-heartbeat check. Revisit it if
	// revocation starts closing the stream immediately.
	if strings.Count(logs, `"msg":"connected"`) != 1 || pending == 0 {
		t.Fatal("expected refusal on B's next heartbeat")
	}
}

func (l *lab) revoke() {
	t := l.t
	defer scenario(t, "e: revoke connected B and try the same certificate again")()
	a, b := l.workers()
	if !a.Connected || !b.Connected {
		t.Fatal("lost a stream before revoke")
	}
	// Avoid revoking between certificate verification and the session update.
	// Require a new, acknowledged send with room before the next tick.
	start := time.Now()
	l.waitFor("B's fresh heartbeat ACK before revoke", 2*workerproto.HeartbeatInterval, func() bool {
		l.b.p.alive(t)
		events := l.b.p.events()
		i := strings.LastIndex(events, "heartbeat ")
		if i < 0 {
			return false
		}
		raw, ack, _ := strings.Cut(events[i+len("heartbeat "):], "\n")
		if !strings.HasPrefix(ack, "rtt ") || !strings.HasSuffix(ack, "\n") {
			return false
		}
		ns, err := strconv.ParseInt(raw, 10, 64)
		check(t, err)
		sent := time.Unix(0, ns)
		return sent.After(start) && time.Since(sent) < workerproto.HeartbeatInterval/2
	})
	var revoked worker
	l.request("POST", "/v1/workers/"+b.ID+"/revoke", nil, 200, &revoked)
	if revoked.ID != b.ID || revoked.Status != "revoked" || revoked.Connected {
		t.Fatal("revoke failed")
	}
	revokedAt := time.Now()
	baseline, _ := l.workers()
	if baseline.ID != a.ID || !baseline.Connected || baseline.LastSeenAt.IsZero() {
		t.Fatal("missing A's post-revocation heartbeat baseline")
	}
	l.refused(false, revokedAt, 2*workerproto.HeartbeatInterval)
	t.Logf("B refused on original stream, observed %s after revoke response", time.Since(revokedAt))
	l.b.connect(connectRPC)
	l.refused(true, time.Now(), 35*time.Second)
	l.waitFor("A's next heartbeat with B still revoked", 35*time.Second, func() bool {
		now, other := l.workers()
		if !now.Connected || now.ID != a.ID || other.ID != b.ID || other.Status != "revoked" || other.Connected {
			t.Fatal("wrong worker state after revocation")
		}
		return now.LastSeenAt.After(baseline.LastSeenAt)
	})
}

func (l *lab) rss(p *process) *int {
	t := l.t
	t.Helper()
	p.alive(t)
	ctx, cancel := context.WithTimeout(l.ctx, 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "ps", "-o", "rss=", "-p", strconv.Itoa(p.cmd.Process.Pid))
	cmd.WaitDelay = 2 * time.Second
	out, err := cmd.Output()
	check(t, l.ctx.Err())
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
	l.waitFor(fmt.Sprintf("%d heartbeat pairs", minPairs), timeout, func() bool {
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
		"controlplane_rss_kib":  l.rss(l.cp), "worker_a_rss_kib": l.rss(l.a.p),
	})
	check(t, err)
	t.Logf("P1_GATE_METRICS %s", data)
}
