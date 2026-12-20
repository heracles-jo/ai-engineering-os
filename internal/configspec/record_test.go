package configspec_test

import (
	"crypto/ed25519"
	"strings"
	"testing"

	"github.com/heracles-jo/ai-engineering-os/internal/configspec"
	"github.com/heracles-jo/ai-engineering-os/internal/configspec/spectest"
)

func record() configspec.Record {
	return configspec.Record{
		TenantID: spectest.ID('t', 1), ScopeID: spectest.ID('s', 1), Kind: "user", RevisionID: spectest.ID('r', 2), Seq: 2,
		ParentID: spectest.ID('r', 1), GitCommit: strings.Repeat("ab", 20), ManifestHash: [32]byte{1, 2, 3}, PolicyVersion: "1",
	}
}

// The signed text has one field to a line. A field that could hold a line
// break, or that has not the form of what it names, makes a record that
// nobody should sign or accept.
func TestRecordValid(t *testing.T) {
	if !record().Valid() {
		t.Fatal("a well-formed record is not valid")
	}
	first := record()
	first.Seq, first.ParentID = 1, ""
	if !first.Valid() {
		t.Fatal("a first revision without a parent is not valid")
	}
	id := spectest.ID('x', 9)
	for name, change := range map[string]func(r *configspec.Record){
		"a tenant with a line after it":   func(r *configspec.Record) { r.TenantID += "\nseq:9" },
		"a tenant with a line break":      func(r *configspec.Record) { r.TenantID += "\n" },
		"a tenant in capitals":            func(r *configspec.Record) { r.TenantID = "ABCDEF00-0000-7000-8000-000000000001" },
		"no tenant":                       func(r *configspec.Record) { r.TenantID = "" },
		"a scope without its dashes":      func(r *configspec.Record) { r.ScopeID = strings.ReplaceAll(r.ScopeID, "-", "") },
		"a scope with a path in it":       func(r *configspec.Record) { r.ScopeID = "../" + r.ScopeID[3:] },
		"no kind of scope":                func(r *configspec.Record) { r.Kind = "" },
		"a kind nobody knows":             func(r *configspec.Record) { r.Kind = "project" },
		"a kind with a line after it":     func(r *configspec.Record) { r.Kind = "user\nkind:tenant" },
		"a kind in capitals":              func(r *configspec.Record) { r.Kind = "User" },
		"a revision that is a word":       func(r *configspec.Record) { r.RevisionID = "head" },
		"number zero":                     func(r *configspec.Record) { r.Seq = 0 },
		"a negative number":               func(r *configspec.Record) { r.Seq = -1 },
		"a first revision with a parent":  func(r *configspec.Record) { r.Seq = 1 },
		"a later revision without one":    func(r *configspec.Record) { r.ParentID = "" },
		"a parent that is no id":          func(r *configspec.Record) { r.ParentID = "none" },
		"a parent with a line after it":   func(r *configspec.Record) { r.ParentID = id + "\ncommit:" + strings.Repeat("cd", 20) },
		"a short commit":                  func(r *configspec.Record) { r.GitCommit = r.GitCommit[:39] },
		"a commit in capitals":            func(r *configspec.Record) { r.GitCommit = strings.ToUpper(r.GitCommit) },
		"a ref for a commit":              func(r *configspec.Record) { r.GitCommit = "refs/heads/main" },
		"a SHA-256 commit id":             func(r *configspec.Record) { r.GitCommit = strings.Repeat("ab", 32) },
		"no policy version":               func(r *configspec.Record) { r.PolicyVersion = "" },
		"a policy version with a break":   func(r *configspec.Record) { r.PolicyVersion = "1\npolicy:2" },
		"a policy version with a space":   func(r *configspec.Record) { r.PolicyVersion = "1 2" },
		"a policy version that is a book": func(r *configspec.Record) { r.PolicyVersion = strings.Repeat("1", 33) },
	} {
		r := record()
		change(&r)
		if r.Valid() {
			t.Errorf("%s: valid", name)
		}
	}
}

// The text is fixed: a Worker and a Control Plane of different builds
// must read the same bytes.
func TestRecordBytes(t *testing.T) {
	want := "aeos-config-revision-v2\n" +
		"tenant:74000000-0000-7000-8000-000000000001\n" +
		"scope:73000000-0000-7000-8000-000000000001\n" +
		"kind:user\n" +
		"revision:72000000-0000-7000-8000-000000000002\n" +
		"seq:2\n" +
		"parent:72000000-0000-7000-8000-000000000001\n" +
		"commit:" + strings.Repeat("ab", 20) + "\n" +
		"manifest-sha256:010203" + strings.Repeat("00", 29) + "\n" +
		"policy:1\n"
	if got := string(record().Bytes()); got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
	first := record()
	first.Seq, first.ParentID = 1, ""
	if !strings.Contains(string(first.Bytes()), "\nseq:1\nparent:\ncommit:") {
		t.Fatalf("a first revision:\n%s", first.Bytes())
	}
}

func TestVerifyAndKeyID(t *testing.T) {
	a, b := spectest.NewAuthor(t), spectest.NewAuthor(t)
	r := record()
	sig := a.Sign(r)
	if !configspec.Verify(a.Public(), r, sig) {
		t.Fatal("the signature does not verify with its key")
	}
	changed, shared := r, r
	changed.Seq++
	shared.Kind = "tenant"
	if !shared.Valid() {
		t.Fatal("a record of the shared scope is not valid")
	}
	for name, ok := range map[string]bool{
		"another key":         configspec.Verify(b.Public(), r, sig),
		"another record":      configspec.Verify(a.Public(), changed, sig),
		"another kind":        configspec.Verify(a.Public(), shared, sig),
		"a signature cut":     configspec.Verify(a.Public(), r, sig[:63]),
		"no signature":        configspec.Verify(a.Public(), r, nil),
		"a key cut short":     configspec.Verify(a.Public()[:31], r, sig),
		"no key":              configspec.Verify(nil, r, sig),
		"a key of zero bytes": configspec.Verify(make(ed25519.PublicKey, 32), r, make([]byte, 64)),
	} {
		if ok {
			t.Errorf("%s: verified", name)
		}
	}
	if id := configspec.KeyID(a.Public()); id != a.KeyID || len(id) != len("sha256:")+64 || id == configspec.KeyID(b.Public()) {
		t.Fatalf("key id = %q", id)
	}
}
