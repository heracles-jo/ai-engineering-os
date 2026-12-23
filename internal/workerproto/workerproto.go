// Package workerproto holds what the Control Plane and the Worker must agree
// on besides the generated messages (api/gen/worker/v1): the protocol
// version, the timing of heartbeats and the capability ids of P1 (ADR-013).
//
// It imports nothing of either side, so both binaries can use it.
package workerproto

import (
	"regexp"
	"time"
)

const (
	// Version is the protocol version this build speaks, sent in
	// Hello.protocol_version. The gateway closes a stream whose version it
	// does not support.
	Version = "1"

	// HeartbeatInterval is how often a Worker sends a Heartbeat.
	HeartbeatInterval = 15 * time.Second
	// Lease is how long the gateway waits for a Heartbeat before it closes
	// the stream and the Worker counts as disconnected.
	Lease = 60 * time.Second
	// MinHeartbeatInterval is the least time between two Heartbeats of one
	// stream. The gateway ends a stream that sends them faster: each one
	// costs it a look at the registry.
	MinHeartbeatInterval = HeartbeatInterval / 3
	// HelloTimeout is how long the gateway waits for the first message.
	HelloTimeout = 10 * time.Second

	// Where the Worker keeps the private key of its certificate. A Worker
	// reports exactly one of the two (ADR-009 C-3, ADR-011).
	CapabilityKeyOS   = "key_protection.os"   // the OS keychain
	CapabilityKeyWeak = "key_protection.weak" // a file only its owner can read

	// Bounds on what a Hello may carry. The gateway refuses more.
	MaxVersionLength    = 64
	MaxCapabilities     = 32
	MaxCapabilityLength = 64
)

// RenewalDue reports whether a certificate valid from notBefore to
// notAfter is in its renewal window at now: the last third of its
// validity (ADR-031). For a Worker certificate of seven days that is about
// the last 56 hours. Both sides judge it: the Worker to ask, the Control
// Plane to grant.
func RenewalDue(notBefore, notAfter, now time.Time) bool {
	if !notBefore.Before(notAfter) {
		return false
	}
	return !now.Before(notAfter.Add(-notAfter.Sub(notBefore) / 3))
}

// Supported reports whether the gateway of this build accepts a Worker that
// speaks protocol version v.
func Supported(v string) bool { return v == Version }

var (
	capabilityPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9._/-]*$`)
	// A version or platform string: printable ASCII without spaces or
	// anything that would need escaping in a log line.
	labelPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._+/-]*$`)
)

// ValidCapability reports whether id may be stored as a capability id.
func ValidCapability(id string) bool {
	return len(id) <= MaxCapabilityLength && capabilityPattern.MatchString(id)
}

// ValidLabel reports whether s may be stored as a worker version or an
// OS/architecture string.
func ValidLabel(s string) bool {
	return len(s) <= MaxVersionLength && labelPattern.MatchString(s)
}
