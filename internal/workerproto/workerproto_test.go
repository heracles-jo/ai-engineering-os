package workerproto

import (
	"strings"
	"testing"
	"time"
)

// The timing the two sides share (ADR-013): a Worker that misses heartbeats
// is given up on only after several of them could have arrived.
func TestTiming(t *testing.T) {
	if HeartbeatInterval != 15*time.Second || Lease != 60*time.Second || HelloTimeout != 10*time.Second {
		t.Fatalf("heartbeat %s, lease %s, hello %s", HeartbeatInterval, Lease, HelloTimeout)
	}
	if Lease < 3*HeartbeatInterval {
		t.Fatal("the lease does not span three heartbeats")
	}
	if MinHeartbeatInterval != 5*time.Second || MinHeartbeatInterval > HeartbeatInterval/2 {
		t.Fatalf("the least time between heartbeats is %s; a Worker on time must stay well clear of it", MinHeartbeatInterval)
	}
}

func TestSupported(t *testing.T) {
	for v, want := range map[string]bool{Version: true, "": false, "2": false, "1.0": false, " 1": false, "v1": false} {
		if Supported(v) != want {
			t.Errorf("Supported(%q) = %v", v, !want)
		}
	}
}

func TestLabels(t *testing.T) {
	for s, want := range map[string]bool{
		"1": true, "1.2.3": true, "0.0.0-dev+abc123": true, "linux/amd64": true, "darwin/arm64": true, "unknown": true,
		"": false, " 1": false, "1 2": false, "-1": false, "a\nb": false, "é": false, `a"b`: false, "a;b": false,
		strings.Repeat("v", MaxVersionLength): true, strings.Repeat("v", MaxVersionLength+1): false,
	} {
		if ValidLabel(s) != want {
			t.Errorf("ValidLabel(%q) = %v", s, !want)
		}
	}
	for s, want := range map[string]bool{
		CapabilityKeyOS: true, CapabilityKeyWeak: true, "provider.claude/1": true, "a": true,
		"": false, "Upper": false, ".a": false, "a b": false, "a\n": false,
		strings.Repeat("c", MaxCapabilityLength): true, strings.Repeat("c", MaxCapabilityLength+1): false,
	} {
		if ValidCapability(s) != want {
			t.Errorf("ValidCapability(%q) = %v", s, !want)
		}
	}
}

func TestRenewalDue(t *testing.T) {
	issued := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	notBefore, notAfter := issued.Add(-5*time.Minute), issued.Add(7*24*time.Hour)
	window := notAfter.Sub(notBefore) / 3
	for _, c := range []struct {
		at   time.Time
		want bool
	}{
		{issued, false},
		{issued.Add(4 * 24 * time.Hour), false},
		{notAfter.Add(-window - time.Second), false},
		{notAfter.Add(-window), true},
		{issued.Add(5 * 24 * time.Hour), true},
		{notAfter, true},
		{notAfter.Add(time.Hour), true},
	} {
		if got := RenewalDue(notBefore, notAfter, c.at); got != c.want {
			t.Errorf("RenewalDue at %s = %v, want %v", c.at, got, c.want)
		}
	}
	if RenewalDue(notAfter, notBefore, notAfter) || RenewalDue(issued, issued, issued) {
		t.Error("a certificate without a validity period is never due")
	}
}
