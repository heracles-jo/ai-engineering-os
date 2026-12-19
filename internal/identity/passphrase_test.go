package identity

import (
	"errors"
	"strings"
	"testing"

	"golang.org/x/text/unicode/norm"
)

// Cheap parameters keep the tests fast. The format and the code path are the
// same as with DefaultHashParams.
var testParams = HashParams{Memory: 64, Time: 1, Parallelism: 1}

func TestHashAndVerify(t *testing.T) {
	const passphrase = "correct horse battery staple"
	first, err := hashPassphrase(passphrase, testParams)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(first, "$argon2id$v=19$m=64,t=1,p=1$") {
		t.Fatalf("unexpected format: %q", first)
	}
	if strings.Contains(first, passphrase) {
		t.Fatal("verifier contains the passphrase")
	}
	second, err := hashPassphrase(passphrase, testParams)
	if err != nil {
		t.Fatal(err)
	}
	if first == second {
		t.Fatal("two hashes of the same passphrase are equal: the salt is not random")
	}
	for name, tc := range map[string]struct {
		passphrase string
		want       bool
	}{
		"same":           {passphrase, true},
		"different":      {"correct horse battery stapler", false},
		"case differs":   {"Correct horse battery staple", false},
		"trailing space": {passphrase + " ", false},
		"empty":          {"", false},
	} {
		got, err := verifyPassphrase(tc.passphrase, first)
		if err != nil || got != tc.want {
			t.Errorf("%s: verify = %v, %v; want %v", name, got, err, tc.want)
		}
	}
}

// The same Hangul passphrase can arrive composed (NFC) or decomposed (NFD)
// depending on the platform. Both must verify.
func TestVerifyNormalizesUnicode(t *testing.T) {
	composed := norm.NFC.String("한글로 쓴 비밀 문구 열두 자")
	decomposed := norm.NFD.String(composed)
	if composed == decomposed {
		t.Fatal("test input does not differ between NFC and NFD")
	}
	hash, err := hashPassphrase(composed, testParams)
	if err != nil {
		t.Fatal(err)
	}
	if ok, err := verifyPassphrase(decomposed, hash); err != nil || !ok {
		t.Fatalf("decomposed form did not verify: %v, %v", ok, err)
	}
}

func TestVerifyRejectsMalformedHash(t *testing.T) {
	valid, err := hashPassphrase("correct horse battery staple", testParams)
	if err != nil {
		t.Fatal(err)
	}
	parts := strings.Split(valid, "$")
	rebuild := func(i int, value string) string {
		p := append([]string(nil), parts...)
		p[i] = value
		return strings.Join(p, "$")
	}
	for name, encoded := range map[string]string{
		"empty":             "",
		"not phc":           "plaintext",
		"other algorithm":   rebuild(1, "argon2i"),
		"other version":     rebuild(2, "v=16"),
		"zero memory":       rebuild(3, "m=0,t=1,p=1"),
		"memory over limit": rebuild(3, "m=4294967295,t=1,p=1"),
		"memory just over":  rebuild(3, "m=262145,t=1,p=1"), // 256 MiB + 1 KiB
		"time over limit":   rebuild(3, "m=64,t=4000000,p=1"),
		"zero parallelism":  rebuild(3, "m=64,t=1,p=0"),
		"bad salt":          rebuild(4, "!!!"),
		"short salt":        rebuild(4, "AAAA"),
		"bad key":           rebuild(5, "!!!"),
		"short key":         rebuild(5, "AAAA"),
		"extra field":       valid + "$x",
	} {
		if ok, err := verifyPassphrase("correct horse battery staple", encoded); ok || !errors.Is(err, errMalformedHash) {
			t.Errorf("%s: verify = %v, %v; want false, errMalformedHash", name, ok, err)
		}
	}
}

func TestCheckPassphrase(t *testing.T) {
	for name, tc := range map[string]struct {
		passphrase string
		ok         bool
	}{
		"too short":       {strings.Repeat("a", MinPassphraseLength-1), false},
		"minimum":         {strings.Repeat("a", MinPassphraseLength), true},
		"hangul minimum":  {strings.Repeat("가", MinPassphraseLength), true},
		"hangul short":    {strings.Repeat("가", MinPassphraseLength-1), false},
		"maximum":         {strings.Repeat("a", MaxPassphraseLength), true},
		"too long":        {strings.Repeat("a", MaxPassphraseLength+1), false},
		"invalid utf-8":   {strings.Repeat("a", MinPassphraseLength) + "\xff", false},
		"no composition":  {"aaaaaaaaaaaa", true},
		"spaces are kept": {"a b c d e f g", true},
	} {
		err := checkPassphrase(tc.passphrase)
		var input *InputError
		if tc.ok != (err == nil) || (err != nil && !errors.As(err, &input)) {
			t.Errorf("%s: err = %v, want ok=%v", name, err, tc.ok)
		}
		if input != nil && strings.Contains(input.Reason, tc.passphrase) {
			t.Errorf("%s: the reason repeats the passphrase", name)
		}
	}
}

func TestDefaultHashParams(t *testing.T) {
	// RFC 9106, second recommended option.
	if want := (HashParams{Memory: 64 * 1024, Time: 3, Parallelism: 4}); DefaultHashParams != want {
		t.Fatalf("DefaultHashParams = %+v, want %+v", DefaultHashParams, want)
	}
	hash, err := hashPassphrase("correct horse battery staple", DefaultHashParams)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(hash, "$argon2id$v=19$m=65536,t=3,p=4$") {
		t.Fatalf("unexpected format: %q", hash)
	}
	if ok, err := verifyPassphrase("correct horse battery staple", hash); err != nil || !ok {
		t.Fatalf("verify = %v, %v", ok, err)
	}
}
