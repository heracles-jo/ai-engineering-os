package identity

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"regexp"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/jackc/pgx/v5"
)

func TestSetupCodeFormatAndHash(t *testing.T) {
	code, hash, err := newSetupCode()
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`^[a-z2-7]{4}(-[a-z2-7]{4}){7}$`).MatchString(code) {
		t.Fatalf("unexpected code format: %q", code)
	}
	for name, typed := range map[string]string{
		"as printed":         code,
		"upper case":         strings.ToUpper(code),
		"without separators": strings.ReplaceAll(code, "-", ""),
		"spaces":             "  " + strings.ReplaceAll(code, "-", " ") + " ",
	} {
		got, ok := setupCodeHash(typed)
		if !ok || !bytes.Equal(got, hash) {
			t.Errorf("%s: hash mismatch (ok=%v)", name, ok)
		}
	}
	other, otherHash, err := newSetupCode()
	if err != nil {
		t.Fatal(err)
	}
	if other == code || bytes.Equal(otherHash, hash) {
		t.Fatal("two codes are equal")
	}
	for name, typed := range map[string]string{
		"empty":       "",
		"too short":   code[:len(code)-5],
		"too long":    code + "-aaaa",
		"not base32":  strings.Repeat("1", 32),
		"one changed": flip(code),
	} {
		got, ok := setupCodeHash(typed)
		if ok && bytes.Equal(got, hash) {
			t.Errorf("%s: accepted as the same code", name)
		}
	}
}

// flip changes the first character of a code to another valid one.
func flip(code string) string {
	if code[0] == 'a' {
		return "b" + code[1:]
	}
	return "a" + code[1:]
}

func TestTokenRoundTrip(t *testing.T) {
	token, hash, err := newToken()
	if err != nil {
		t.Fatal(err)
	}
	if len(token) != 43 {
		t.Fatalf("token length = %d, want 43 (256 bits, base64url)", len(token))
	}
	got, ok := tokenHash(token)
	if !ok || !bytes.Equal(got, hash) {
		t.Fatal("hash of the issued token does not match")
	}
	if bytes.Contains(hash, []byte(token)) {
		t.Fatal("the stored hash contains the token")
	}
	for _, bad := range []string{"", "short", token + "A", token[:42], strings.Repeat("!", 43)} {
		if _, ok := tokenHash(bad); ok {
			t.Errorf("tokenHash(%q) accepted a malformed token", bad)
		}
	}
}

func TestLockDuration(t *testing.T) {
	for failed, want := range map[int]time.Duration{
		0: 0, 1: 0, 4: 0,
		5: time.Minute, 6: 2 * time.Minute, 7: 4 * time.Minute, 8: 8 * time.Minute,
		9: 15 * time.Minute, 10: 15 * time.Minute, 1000: 15 * time.Minute,
	} {
		if got := lockDuration(failed); got != want {
			t.Errorf("lockDuration(%d) = %v, want %v", failed, got, want)
		}
	}
}

func TestNormalizeLoginName(t *testing.T) {
	for in, want := range map[string]string{
		"alice":                 "alice",
		"  Alice  ":             "alice",
		"a.b_c-d":               "a.b_c-d",
		"0day":                  "0day",
		"":                      "",
		".hidden":               "",
		"has space":             "",
		"local:alice":           "",
		"한글":                    "",
		"a/b":                   "",
		"a' OR '1'='1":          "",
		strings.Repeat("a", 63): strings.Repeat("a", 63),
		strings.Repeat("a", 64): "",
	} {
		got, err := normalizeLoginName(in)
		var input *InputError
		if got != want || (want == "") != errors.As(err, &input) {
			t.Errorf("normalizeLoginName(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
}

func TestNormalizeDisplayName(t *testing.T) {
	for in, want := range map[string]string{
		"  Alice Kim ":           "Alice Kim",
		"김앨리스":                   "김앨리스",
		"":                       "",
		"   ":                    "",
		strings.Repeat("가", 200): strings.Repeat("가", 200),
		strings.Repeat("가", 201): "",
		"bad\xff":                "",
	} {
		got, err := normalizeDisplayName(in)
		if got != want || (want == "") != (err != nil) {
			t.Errorf("normalizeDisplayName(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
}

// A sign-in that cannot get a hash slot gives up after a bounded wait
// instead of queueing for as long as the client stays connected.
func TestAcquireWaitIsBounded(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := &Service{slots: make(chan struct{}, 1), wait: 20 * time.Millisecond}
		release, err := s.acquire(context.Background())
		if err != nil {
			t.Fatalf("first acquire: %v", err)
		}

		start := time.Now()
		ctx, stop := context.WithTimeout(context.Background(), time.Minute)
		defer stop()
		if _, err := s.acquire(ctx); !errors.Is(err, ErrBusy) {
			t.Fatalf("acquire with no free slot: err = %v, want ErrBusy", err)
		}
		if waited := time.Since(start); waited != s.wait {
			t.Fatalf("waited %v, want about %v", waited, s.wait)
		}

		s.wait = time.Minute
		canceled, cancel := context.WithCancel(context.Background())
		cancel()
		if _, err := s.acquire(canceled); !errors.Is(err, ErrBusy) {
			t.Fatalf("acquire with a canceled request: err = %v, want ErrBusy", err)
		}

		release()
		again, err := s.acquire(context.Background())
		if err != nil {
			t.Fatalf("acquire after release: %v", err)
		}
		again()
	})
}

// Report the no-row outcome of a subject lookup without a database.
type missingSubject struct{}

func (missingSubject) Begin(context.Context) (pgx.Tx, error) { return nil, pgx.ErrNoRows }

func TestUnknownLoginChecksDummy(t *testing.T) {
	svc, err := NewService(missingSubject{}, HashParams{Memory: 64, Time: 1, Parallelism: 1})
	if err != nil {
		t.Fatal(err)
	}
	name, input := strings.ToLower(rand.Text()), rand.Text()
	if _, err := svc.Login(t.Context(), name, input); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatal("expected the ordinary sign-in refusal")
	}
	// A malformed dummy makes verification observable without timing it.
	svc.dummy = ""
	if _, err := svc.Login(t.Context(), name, input); !errors.Is(err, errMalformedHash) {
		t.Fatal("unknown login skipped dummy verification")
	}
}
