package identity

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/argon2"
	"golang.org/x/text/unicode/norm"
)

// Passphrase length limits, in characters after normalization. There are no
// composition rules.
const (
	MinPassphraseLength = 12
	MaxPassphraseLength = 256
)

// HashParams are argon2id cost parameters. Memory is in KiB.
type HashParams struct {
	Memory      uint32
	Time        uint32
	Parallelism uint8
}

// DefaultHashParams is the second recommended option of RFC 9106:
// 64 MiB, 3 passes, 4 lanes.
var DefaultHashParams = HashParams{Memory: 64 * 1024, Time: 3, Parallelism: 4}

const (
	saltLength = 16
	keyLength  = 32

	// Upper bounds accepted when parsing a stored verifier, so that a
	// corrupted row cannot make verification allocate without limit.
	maxMemory = 256 * 1024 // 256 MiB
	maxTime   = 10
)

var errMalformedHash = errors.New("identity: malformed passphrase hash")

// normalizePassphrase applies NFKC so that the same passphrase typed on
// different keyboards or platforms produces the same bytes.
func normalizePassphrase(passphrase string) string {
	return norm.NFKC.String(passphrase)
}

// checkPassphrase reports whether passphrase is acceptable as a new one.
func checkPassphrase(passphrase string) error {
	if !utf8.ValidString(passphrase) {
		return invalid("passphrase", "must be valid text")
	}
	n := utf8.RuneCountInString(normalizePassphrase(passphrase))
	if n < MinPassphraseLength || n > MaxPassphraseLength {
		return invalid("passphrase", fmt.Sprintf("must be %d to %d characters", MinPassphraseLength, MaxPassphraseLength))
	}
	return nil
}

// hashPassphrase returns an argon2id verifier in PHC string format.
func hashPassphrase(passphrase string, p HashParams) (string, error) {
	salt := make([]byte, saltLength)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("identity: salt: %w", err)
	}
	key := argon2.IDKey([]byte(normalizePassphrase(passphrase)), salt, p.Time, p.Memory, p.Parallelism, keyLength)
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s", argon2.Version, p.Memory, p.Time, p.Parallelism,
		base64.RawStdEncoding.EncodeToString(salt), base64.RawStdEncoding.EncodeToString(key)), nil
}

// verifyPassphrase reports whether passphrase matches the stored verifier.
func verifyPassphrase(passphrase, encoded string) (bool, error) {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[0] != "" || parts[1] != "argon2id" {
		return false, errMalformedHash
	}
	var version int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil || version != argon2.Version {
		return false, errMalformedHash
	}
	var p HashParams
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &p.Memory, &p.Time, &p.Parallelism); err != nil {
		return false, errMalformedHash
	}
	if p.Memory == 0 || p.Memory > maxMemory || p.Time == 0 || p.Time > maxTime || p.Parallelism == 0 {
		return false, errMalformedHash
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil || len(salt) < 8 || len(salt) > 64 {
		return false, errMalformedHash
	}
	want, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil || len(want) < 16 || len(want) > 64 {
		return false, errMalformedHash
	}
	got := argon2.IDKey([]byte(normalizePassphrase(passphrase)), salt, p.Time, p.Memory, p.Parallelism, uint32(len(want)))
	return subtle.ConstantTimeCompare(got, want) == 1, nil
}
