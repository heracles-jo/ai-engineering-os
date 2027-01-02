package backup

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/configspec"
	"github.com/heracles-jo/ai-engineering-os/internal/gitexec"
	"github.com/heracles-jo/ai-engineering-os/internal/testprogram"
	"github.com/heracles-jo/ai-engineering-os/internal/version"
)

// A test binary is not built by the Makefile: it is told here what a
// built controlplane knows of itself.
func init() { version.Commit = "fixture" }

const (
	tenantID          = "018f0000-0000-7000-8000-000000000001"
	scopeID           = "018f0000-0000-7000-8000-000000000002"
	fixtureRevisionID = "018f0000-0000-7000-8000-000000000003"
)

// fixture is a configuration directory with one repository, one signed
// revision in it, and what a database would say of it. Only PostgreSQL is
// faked: the drill (make restore-test) uses the real one.
type fixture struct {
	t      *testing.T
	dir    string
	config string
	repo   string
	key    ed25519.PrivateKey
	spare  string // a public key no revision uses
	commit string
	notes  string // a blob of the commit other than the manifest
	inv    Inventory
	dump   string
}

func (f *fixture) git(stdin string, args ...string) string {
	f.t.Helper()
	g, err := gitexec.Find()
	if err != nil {
		f.t.Fatal(err)
	}
	args = append([]string{"-c", "user.name=fixture", "-c", "user.email=fixture@example.invalid"}, args...)
	out, err := g.Run(context.Background(), gitexec.View{GitDir: f.repo}, strings.NewReader(stdin), args...)
	if err != nil {
		f.t.Fatal(err)
	}
	return strings.TrimSpace(string(out))
}

func (f *fixture) write(name, body string) {
	f.t.Helper()
	if err := os.MkdirAll(filepath.Dir(name), 0700); err != nil {
		f.t.Fatal(err)
	}
	if err := os.WriteFile(name, []byte(body), 0600); err != nil {
		f.t.Fatal(err)
	}
}

// publicKey stores a public key under the name of an id and returns the id.
func (f *fixture) publicKey(pub ed25519.PublicKey, as ed25519.PublicKey) string {
	f.t.Helper()
	der, err := x509.MarshalPKIXPublicKey(pub)
	if err != nil {
		f.t.Fatal(err)
	}
	id := configspec.KeyID(as)
	f.write(filepath.Join(f.config, "keys", strings.TrimPrefix(id, "sha256:")+".pub"), string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der})))
	return id
}

// sign replaces the revision of the inventory by r, signed with the key.
func (f *fixture) sign(r configspec.Record) {
	f.inv.Revisions = []revision{{Record: r, KeyID: configspec.KeyID(f.key.Public().(ed25519.PublicKey)), Signature: ed25519.Sign(f.key, r.Bytes())}}
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	f := &fixture{t: t, dir: t.TempDir(), dump: "PGDMPfixture"}
	f.config = filepath.Join(f.dir, "config")
	f.repo = filepath.Join(f.config, "repos", tenantID, scopeID+".git")
	f.write(filepath.Join(f.config, "keys", "signing.pem"), "private fixture")
	f.write(filepath.Join(f.config, "staging", "unpublished"), "temporary")
	if err := os.MkdirAll(f.repo, 0700); err != nil {
		t.Fatal(err)
	}
	f.git("", "init", "--quiet", "--bare", f.repo)
	manifest := "{\"fixture\":true}\n"
	blob := f.git(manifest, "hash-object", "-w", "--stdin")
	f.notes = f.git("# Notes\n", "hash-object", "-w", "--stdin")
	sub := f.git("100644 blob "+blob+"\tmanifest.json\n", "mktree")
	tree := f.git("040000 tree "+sub+"\t.aeos\n100644 blob "+f.notes+"\tnotes.md\n", "mktree")
	f.commit = f.git("", "commit-tree", "-m", "fixture", tree)
	f.git("", "update-ref", "refs/heads/main", f.commit)

	var err error
	if _, f.key, err = ed25519.GenerateKey(rand.Reader); err != nil {
		t.Fatal(err)
	}
	pub := f.key.Public().(ed25519.PublicKey)
	f.publicKey(pub, pub)
	other, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	f.spare = strings.TrimPrefix(f.publicKey(other, other), "sha256:") + ".pub"
	f.inv = Inventory{Postgres: 180007, Schema: 11, Watermark: time.Date(2026, 12, 21, 1, 0, 0, 0, time.UTC),
		Tables:  map[string]string{`"public"."users"`: strings.Repeat("0", 64)},
		Catalog: map[string][]string{"roles": {"aeos_app superuser=f"}, "row security": {"public.users enabled=t forced=t"}}}
	f.sign(configspec.Record{TenantID: tenantID, ScopeID: scopeID, Kind: "user", RevisionID: fixtureRevisionID, Seq: 1,
		GitCommit: f.commit, ManifestHash: sha256.Sum256([]byte(manifest)), PolicyVersion: configspec.PolicyVersion})
	return f
}

func (f *fixture) capture(_ context.Context, dump io.Writer) (Inventory, error) {
	_, err := io.WriteString(dump, f.dump)
	return f.inv, err
}

// tools stands for pg_dump and pg_restore: it only says a version.
func tools(_ context.Context, _ io.Reader, stdout io.Writer, name string, args ...string) error {
	if name == "pg_dump" && len(args) == 1 && args[0] == "--version" {
		_, err := io.WriteString(stdout, "pg_dump (PostgreSQL) fixture\n")
		return err
	}
	return nil
}

func (f *fixture) seal(name string) (root, digest string, err error) {
	root = filepath.Join(f.dir, name)
	digest, err = Create(context.Background(), root, f.config, "the safe in the hall", f.capture, tools)
	return root, digest, err
}

func refused(t *testing.T, err error, reason string) {
	t.Helper()
	if strings.HasPrefix(reason, ErrInvalid.Error()+": ") {
		if !errors.Is(err, ErrInvalid) || err.Error() != reason {
			t.Fatalf("want exactly %q", reason)
		}
		return
	}
	if err == nil || !strings.Contains(err.Error(), reason) {
		t.Fatalf("want a refusal that says %q, got: %v", reason, err)
	}
}

func TestOfflineBackup(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	failing := func(ctx context.Context, stdin io.Reader, stdout io.Writer, name string, args ...string) error {
		if name == "pg_restore" {
			return io.ErrUnexpectedEOF
		}
		return tools(ctx, stdin, stdout, name, args...)
	}
	_, err := Create(ctx, filepath.Join(f.dir, "truncated"), f.config, "", f.capture, failing)
	refused(t, err, "pg_restore cannot read the whole archive")
	// It made its directory: the error says which one is to be removed.
	var left *Incomplete
	if !errors.As(err, &left) || filepath.Base(left.Dir) != "truncated" {
		t.Fatalf("a failure after the directory was made does not name it: %v", err)
	}
	if _, err = os.Stat(filepath.Join(left.Dir, "database.dump")); err != nil {
		t.Fatalf("the directory that is named is not the one that was written: %v", err)
	}
	// A set that cannot say which tools made it is not made at all.
	for reason, run := range map[string]Run{
		"pg_dump --version":                func(context.Context, io.Reader, io.Writer, string, ...string) error { return io.ErrUnexpectedEOF },
		"pg_dump does not say its version": func(context.Context, io.Reader, io.Writer, string, ...string) error { return nil },
	} {
		_, err = Create(ctx, filepath.Join(f.dir, "unversioned"), f.config, "", f.capture, run)
		refused(t, err, reason)
		if errors.As(err, &left) {
			t.Fatalf("a failure before anything was written names a directory to remove: %v", err)
		}
		if _, err = os.Stat(filepath.Join(f.dir, "unversioned")); !os.IsNotExist(err) {
			t.Fatal("a set without versions left a directory")
		}
	}
	// The same of a controlplane that was not told its revision.
	for _, commit := range []string{"unknown", ""} {
		version.Commit = commit
		_, err = Create(ctx, filepath.Join(f.dir, "unversioned"), f.config, "", f.capture, tools)
		version.Commit = "fixture"
		refused(t, err, "does not know the revision it was built from")
		if _, err = os.Stat(filepath.Join(f.dir, "unversioned")); !os.IsNotExist(err) {
			t.Fatal("a set of a binary without a revision left a directory")
		}
	}
	// The same of a git that fails when asked.
	broken := filepath.Join(f.dir, "broken")
	if err = os.MkdirAll(broken, 0700); err != nil {
		t.Fatal(err)
	}
	testprogram.Write(t, filepath.Join(broken, "git"), "#!/bin/sh\necho 'fixture: git is broken' >&2\nexit 1\n")
	path := os.Getenv("PATH")
	t.Setenv("PATH", broken+string(os.PathListSeparator)+path)
	_, err = Create(ctx, filepath.Join(f.dir, "unversioned"), f.config, "", f.capture, tools)
	t.Setenv("PATH", path)
	if err == nil || err.Error() != "backup: git version failed" {
		t.Fatal("the failure to read the git version must not repeat stderr")
	}
	if _, err = os.Stat(filepath.Join(f.dir, "unversioned")); !os.IsNotExist(err) {
		t.Fatal("a set made by a git that fails left a directory")
	}

	// Of the cluster, as the roles are: what Roles gives besides them.
	parameter := "parameter log_min_duration_statement: SET to aeos_app by postgres grantable=f"
	// A grant made by a role with the grant option sorts before the grant
	// of that option: it is listed after it, as it can only be made then.
	delegated := "parameter log_lock_waits: SET to aeos_app by drill_operator grantable=f"
	option := "parameter log_lock_waits: SET to drill_operator by postgres grantable=t"
	f.inv.Catalog["privileges"] = []string{delegated, option, parameter, "relation public.users: SELECT to aeos_app by aeos_owner grantable=f"}
	root, d, err := f.seal("sealed")
	if err != nil {
		t.Fatal(err)
	}
	same := f.inv
	for _, digest := range []string{d, " " + strings.ToUpper(d) + "\n"} {
		if err = Verify(ctx, root, digest, &same); err != nil {
			t.Fatal(err)
		}
	}
	// A destination that exists is not written to, and the refusal does
	// not call it the remains of this run: it may be an earlier set.
	before := tree(t, root)
	_, _, err = f.seal("sealed")
	refused(t, err, "exists already")
	if errors.As(err, &left) {
		t.Fatalf("an existing directory is named as one to remove: %v", err)
	}
	if after := tree(t, root); after != before {
		t.Fatalf("the refused run changed the existing set:\n%s", after)
	}
	if err = Verify(ctx, root, d, &same); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"keys/signing.pem", "staging"} {
		if _, err := os.Stat(filepath.Join(root, name)); !os.IsNotExist(err) {
			t.Fatal("unexpected private data")
		}
	}
	raw, err := os.ReadFile(filepath.Join(root, "manifest.json"))
	if err != nil || !bytes.Contains(raw, []byte("the safe in the hall")) || !bytes.Contains(raw, []byte("git version")) || !bytes.Contains(raw, []byte("pg_dump (PostgreSQL) fixture")) {
		t.Fatalf("the manifest lacks the key reference or the versions: %v", err)
	}
	// The roles to make before a restore come from a verified set only.
	if lines, err := Roles(ctx, root, d); err != nil || !slices.Equal(lines, append(slices.Clone(f.inv.Catalog["roles"]), option, parameter, delegated)) {
		t.Fatalf("the roles and parameter grants of the set: %v, %v", lines, err)
	}
	f.write(filepath.Join(root, "manifest.json"), strings.Replace(string(raw), "aeos_app superuser=f", "aeos_app superuser=t", 1))
	lines, err := Roles(ctx, root, d)
	refused(t, err, "not the one of the trusted digest")
	if len(lines) != 0 {
		t.Fatalf("roles of a manifest that is not the trusted one: %v", lines)
	}
	f.write(filepath.Join(root, "manifest.json"), string(raw))

	refused(t, Verify(ctx, root, strings.Repeat("0", 64), nil), "not the one of the trusted digest")
	refused(t, Verify(ctx, root, "0", nil), "64 hexadecimal digits")
	refused(t, Verify(ctx, root, d, &Inventory{}), "version 18")
	// A restored database that differs: the refusal says in what.
	for reason, change := range map[string]func(*Inventory){
		"schema version: sealed 11, database 12": func(inv *Inventory) { inv.Schema = 12 },
		"PostgreSQL version":                     func(inv *Inventory) { inv.Postgres = 180008 },
		`rows of "public"."users"`:               func(inv *Inventory) { inv.Tables = map[string]string{`"public"."users"`: strings.Repeat("1", 64)} },
		`rows of "shadow"."users"`: func(inv *Inventory) {
			inv.Tables = map[string]string{`"public"."users"`: strings.Repeat("0", 64), `"shadow"."users"`: strings.Repeat("0", 64)}
		},
		"row security: only in the sealed set: public.users enabled=t forced=t; only in the database: public.users enabled=f": func(inv *Inventory) {
			inv.Catalog = map[string][]string{"roles": {"aeos_app superuser=f"}, "row security": {"public.users enabled=f forced=t"}}
		},
		"roles: only in the database: evil superuser=t": func(inv *Inventory) {
			inv.Catalog = map[string][]string{"roles": {"aeos_app superuser=f", "evil superuser=t"}, "row security": {"public.users enabled=t forced=t"}}
		},
		"triggers: only in the database": func(inv *Inventory) {
			inv.Catalog = map[string][]string{"roles": {"aeos_app superuser=f"}, "row security": {"public.users enabled=t forced=t"}, "triggers": {"x"}}
		},
		"signed revisions": func(inv *Inventory) { inv.Revisions = []revision{} },
	} {
		other := f.inv
		change(&other)
		refused(t, Verify(ctx, root, d, &other), reason)
	}

	extra := filepath.Join(root, "extra")
	f.write(extra, "extra")
	refused(t, Verify(ctx, root, d, nil), "extra is not in the manifest")
	if err = os.Remove(extra); err != nil {
		t.Fatal(err)
	}
	f.write(filepath.Join(root, "database.dump"), "PGDMPchanged")
	refused(t, Verify(ctx, root, d, nil), "database.dump is not the file that was sealed")
	f.write(filepath.Join(root, "database.dump"), "PGDMPfixture")
	if err = Verify(ctx, root, d, nil); err != nil {
		t.Fatal(err)
	}
	// A copy made by a tool that widens modes: named as such.
	if err = os.Chmod(root, 0755); err != nil {
		t.Fatal(err)
	}
	refused(t, Verify(ctx, root, d, nil), "open to others (mode 0755")
	if err = os.Chmod(root, 0700); err != nil {
		t.Fatal(err)
	}
	// A file the manifest lists and nothing else needs.
	if err = os.Remove(filepath.Join(root, "keys", f.spare)); err != nil {
		t.Fatal(err)
	}
	refused(t, Verify(ctx, root, d, nil), "1 sealed files are missing, among them keys/"+f.spare)
	f.write(filepath.Join(root, "manifest.json"), "{}")
	refused(t, Verify(ctx, root, d, nil), "not the one of the trusted digest")
}

type refusal struct {
	reason string
	break_ func(f *fixture)
}

var (
	fixturePath     = filepath.Join("repos", tenantID, scopeID+".git")
	fsckFailure     = ErrInvalid.Error() + ": " + fixturePath + ": git fsck --strict failed"
	revListFailure  = ErrInvalid.Error() + ": " + fixturePath + " does not hold every object of the signed revisions: git rev-list failed"
	unpublishedPath = filepath.Join("repos", tenantID, "018f0000-0000-7000-8000-000000000009.git")
)

// outside is what makes git read something else than the objects a
// repository holds: storage in another directory, a history that is cut
// or rewritten, objects that stand in for others. fsck and cat-file
// succeed on each. f.repo is the repository that is changed; the last
// cases change a repository beside it that no revision names.
var outside = map[string]refusal{
	"alternates": {"borrows objects from another repository", func(f *fixture) {
		f.write(filepath.Join(f.repo, "objects", "info", "alternates"), "")
	}},
	"http-alternates": {"borrows objects from another repository", func(f *fixture) {
		f.write(filepath.Join(f.repo, "objects", "info", "http-alternates"), "")
	}},
	"a file that sends git to a repository elsewhere": {"is a file where a repository directory belongs", func(f *fixture) {
		f.pointer(f.repo)
	}},
	"commondir": {"takes the objects and refs of the repository from another directory", func(f *fixture) { f.common("commondir") }},
	"a shallow repository": {"cuts the history", func(f *fixture) {
		f.write(filepath.Join(f.repo, "shallow"), f.commit+"\n")
	}},
	"grafts": {"gives commits other parents than they name", func(f *fixture) {
		f.write(filepath.Join(f.repo, "info", "grafts"), f.commit+"\n")
	}},
	"a pack that leaves objects to a remote": {"leaves objects to a remote", func(f *fixture) {
		f.write(filepath.Join(f.repo, "objects", "pack", "pack-"+strings.Repeat("0", 40)+".promisor"), "")
	}},
	"a remote that supplies missing objects": {refusedSetting, func(f *fixture) {
		f.git("", "config", "remote.origin.promisor", "true")
	}},
	// Each of these alone is enough to fetch what the set lacks.
	"a partial clone": {refusedSetting, func(f *fixture) {
		f.git("", "config", "extensions.partialclone", "origin")
	}},
	"a filter of a partial clone": {refusedSetting, func(f *fixture) {
		f.git("", "config", "remote.origin.partialclonefilter", "blob:none")
	}},
	// The configuration of the repository reads another file: one outside
	// the set, and one that only counts once the repository is where it is
	// restored to (5th review B-M1, N3). At the place of sealing neither
	// changes what git reads, so only a list of the keys allowed sees them.
	"a configuration that includes a file outside the set": {refusedSetting, func(f *fixture) {
		f.git("", "config", "include.path", filepath.Join(f.dir, "not-yet-there.gitconfig"))
	}},
	"a configuration that includes a file where the repository is restored": {refusedSetting, func(f *fixture) {
		included := filepath.Join(f.dir, "promisor.gitconfig")
		f.write(included, "[remote \"origin\"]\n\turl = "+f.dir+"\n\tpromisor = true\n[extensions]\n\tpartialclone = origin\n")
		f.git("", "config", "includeIf.gitdir:"+filepath.Join(f.dir, "restored")+"/**.path", included)
	}},
	// Each alone: a second forbidden key would hide a hole in the list.
	"remote.origin.url": {refusedSetting, func(f *fixture) {
		f.git("", "config", "remote.origin.url", "elsewhere")
	}},
	"extensions.worktreeconfig": {refusedSetting, func(f *fixture) {
		f.git("", "config", "extensions.worktreeconfig", "true")
	}},
	"core.hookspath": {refusedSetting, func(f *fixture) {
		f.git("", "config", "core.hookspath", "hooks")
	}},
	"core.sshcommand": {refusedSetting, func(f *fixture) {
		f.git("", "config", "core.sshcommand", "unused")
	}},
	"core.attributesfile": {refusedSetting, func(f *fixture) {
		f.git("", "config", "core.attributesfile", "attributes")
	}},
	// A setting that has git run a command of the host.
	"a command of the host": {refusedSetting, func(f *fixture) {
		f.git("", "config", "core.fsmonitor", filepath.Join(f.dir, "monitor"))
	}},
	// The same names as a file system that ignores case opens them: git
	// asks for commondir and is given CommonDir.
	"commondir in another case": {"takes the objects and refs of the repository from another directory", func(f *fixture) { f.common("CommonDir") }},
	"alternates in another case": {"borrows objects from another repository", func(f *fixture) {
		f.write(filepath.Join(f.repo, "objects", "info", "ALTERNATES"), "")
	}},
	"http-alternates in another case": {"borrows objects from another repository", func(f *fixture) {
		f.write(filepath.Join(f.repo, "objects", "info", "Http-Alternates"), "")
	}},
	"shallow in another case": {"cuts the history", func(f *fixture) {
		f.write(filepath.Join(f.repo, "SHALLOW"), f.commit+"\n")
	}},
	"shallow with a long s": {"cuts the history", func(f *fixture) {
		f.write(filepath.Join(f.repo, "\u017fhallow"), f.commit+"\n")
	}},
	"grafts in another case": {"gives commits other parents than they name", func(f *fixture) {
		f.write(filepath.Join(f.repo, "info", "Grafts"), f.commit+"\n")
	}},
	"a promisor pack in another case": {"leaves objects to a remote", func(f *fixture) {
		f.write(filepath.Join(f.repo, "objects", "pack", "pack-"+strings.Repeat("0", 40)+".PROMISOR"), "")
	}},
	// fsck starts from the refs: it does not look at a commit none of
	// them reaches, and the manifest of this one is still readable.
	"a signed commit no ref reaches, a blob of it gone": {revListFailure, func(f *fixture) {
		f.git("", "update-ref", "-d", "refs/heads/main")
		if err := os.Remove(filepath.Join(f.repo, "objects", f.notes[:2], f.notes[2:])); err != nil {
			f.t.Fatal(err)
		}
	}},
	// The signed commit is gone and another, with the same manifest,
	// answers to its name.
	"a commit that stands in for the signed one": {"replaces objects by others", func(f *fixture) {
		manifest := f.git("{\"fixture\":true}\n", "hash-object", "-w", "--stdin")
		sub := f.git("100644 blob "+manifest+"\tmanifest.json\n", "mktree")
		other := f.git("", "commit-tree", "-m", "another", f.git("040000 tree "+sub+"\t.aeos\n", "mktree"))
		f.git("", "update-ref", "refs/replace/"+f.commit, other)
		f.git("", "update-ref", "-d", "refs/heads/main")
		if err := os.Remove(filepath.Join(f.repo, "objects", f.commit[:2], f.commit[2:])); err != nil {
			f.t.Fatal(err)
		}
	}},
	// A repository no signed revision names is in the set all the same,
	// and a restored store opens it as it is when a revision is published
	// to it: the same checks hold for it (4th review M19).
	"a repository no revision names, that leaves objects to a remote": {refusedSetting, func(f *fixture) {
		u := f.unpublished()
		u.git("", "config", "remote.origin.promisor", "true")
	}},
	"a repository no revision names, that replaces objects": {"replaces objects by others", func(f *fixture) {
		u := f.unpublished()
		other := u.git("", "commit-tree", "-m", "another", u.git("", "mktree"))
		u.git("", "update-ref", "refs/replace/"+u.commit, other)
	}},
	"a repository no revision names, with an object that is not what its name says": {ErrInvalid.Error() + ": " + unpublishedPath + ": git fsck --strict failed", func(f *fixture) {
		u := f.unpublished()
		u.damage(u.notes)
	}},
}

// unpublished makes a repository beside f.repo, of one commit, that no
// revision names, and returns a fixture whose repo, commit and notes are
// that repository's.
func (f *fixture) unpublished() *fixture {
	f.t.Helper()
	u := *f
	u.repo = filepath.Join(filepath.Dir(f.repo), filepath.Base(unpublishedPath))
	if err := os.MkdirAll(u.repo, 0700); err != nil {
		f.t.Fatal(err)
	}
	u.git("", "init", "--quiet", "--bare", u.repo)
	u.notes = u.git("unpublished\n", "hash-object", "-w", "--stdin")
	u.commit = u.git("", "commit-tree", "-m", "unpublished", u.git("100644 blob "+u.notes+"\tnotes.md\n", "mktree"))
	u.git("", "update-ref", "refs/heads/main", u.commit)
	return &u
}

// damage puts another object where the loose object of the blob is: the
// object is there, under its name, with the content of another. Only fsck
// reads it (rev-list --objects does not read blobs).
func (f *fixture) damage(blob string) {
	f.t.Helper()
	other := f.git("not the notes\n", "hash-object", "-w", "--stdin")
	raw, err := os.ReadFile(filepath.Join(f.repo, "objects", other[:2], other[2:]))
	if err != nil {
		f.t.Fatal(err)
	}
	path := filepath.Join(f.repo, "objects", blob[:2], blob[2:])
	if err = os.Remove(path); err != nil {
		f.t.Fatal(err)
	}
	f.write(path, string(raw))
}

// common makes the repository one that keeps its objects and refs in
// another directory, named in a file of the given spelling.
func (f *fixture) common(name string) {
	f.t.Helper()
	repo := f.repo
	elsewhere := f.elsewhere(repo)
	head, err := os.ReadFile(filepath.Join(elsewhere, "HEAD"))
	if err != nil {
		f.t.Fatal(err)
	}
	f.write(filepath.Join(repo, "HEAD"), string(head))
	f.write(filepath.Join(repo, name), elsewhere+"\n")
}

// Each case removes one thing a set needs. Create must say which.
func TestCreateRefuses(t *testing.T) {
	record := func(f *fixture) configspec.Record { return f.inv.Revisions[0].Record }
	missing := strings.Repeat("0", 40)
	missingCommit := ErrInvalid.Error() + ": revision " + fixtureRevisionID + ": commit " + missing + " is not in " + fixturePath
	cases := map[string]refusal{
		"signature": {"the signature is not of key", func(f *fixture) {
			f.inv.Revisions[0].Signature[0] ^= 1
		}},
		"signed by another key than the one named": {"the signature is not of key", func(f *fixture) {
			f.inv.Revisions[0].KeyID = "sha256:" + strings.TrimSuffix(f.spare, ".pub")
		}},
		// Whoever can replace a key file and the signature in the database
		// signs with a key of their own under the id of the real one.
		"a key stored under the id of another": {"is not the Ed25519 key of that id", func(f *fixture) {
			other, private, err := ed25519.GenerateKey(rand.Reader)
			if err != nil {
				f.t.Fatal(err)
			}
			f.publicKey(other, f.key.Public().(ed25519.PublicKey))
			f.inv.Revisions[0].Signature = ed25519.Sign(private, f.inv.Revisions[0].Record.Bytes())
		}},
		"a file that is not a key": {"is not one public key", func(f *fixture) {
			f.write(filepath.Join(f.config, "keys", strings.Repeat("0", 64)+".pub"), "invalid private data")
		}},
		"no public key of the revision": {"the set has no public key", func(f *fixture) {
			id := strings.TrimPrefix(f.inv.Revisions[0].KeyID, "sha256:")
			if err := os.Remove(filepath.Join(f.config, "keys", id+".pub")); err != nil {
				f.t.Fatal(err)
			}
		}},
		"git fsck": {fsckFailure, func(f *fixture) {
			// The manifest of the commit is still readable: only fsck sees it.
			if err := os.Remove(filepath.Join(f.repo, "objects", f.notes[:2], f.notes[2:])); err != nil {
				f.t.Fatal(err)
			}
		}},
		// The object is there under its name and holds another: rev-list
		// does not read blobs, only fsck finds it (4th review F1).
		"an object whose content is not its name": {fsckFailure, func(f *fixture) {
			f.damage(f.notes)
		}},
		// An object only fsck --strict refuses (git fsck warns and goes on):
		// a tree that writes a file mode with a leading zero (5th review
		// B-L3). The signed commit is whole; another ref reaches this one.
		"a tree only a strict fsck refuses": {fsckFailure, func(f *fixture) {
			blob, err := hex.DecodeString(f.notes)
			if err != nil {
				f.t.Fatal(err)
			}
			tree := f.git("0100644 notes.md\x00"+string(blob), "hash-object", "-t", "tree", "-w", "--literally", "--stdin")
			f.git("", "update-ref", "refs/heads/odd", f.git("", "commit-tree", "-m", "odd", tree))
		}},
		// The repository a signed revision names is not in the set at all
		// (5th review B-L3): named as such, not as a commit it lacks.
		"a signed revision whose repository the set lacks": {"the set has no repository repos/", func(f *fixture) {
			if err := os.RemoveAll(f.repo); err != nil {
				f.t.Fatal(err)
			}
		}},
		// No revision at all: the repositories are checked all the same.
		"no signed revision, a repository that leaves objects to a remote": {refusedSetting, func(f *fixture) {
			f.inv.Revisions = []revision{}
			f.git("", "config", "remote.origin.url", f.dir)
			f.git("", "config", "remote.origin.promisor", "true")
		}},
		"a signed revision whose commit the repository lacks": {missingCommit, func(f *fixture) {
			r := record(f)
			r.GitCommit = missing
			f.sign(r)
		}},
		"a signed revision with another manifest hash": {"is not the signed one", func(f *fixture) {
			r := record(f)
			r.ManifestHash[0] ^= 1
			f.sign(r)
		}},
		"not an archive": {"not a pg_dump custom archive", func(f *fixture) { f.dump = "NOTADUMPfixture" }},
		"a symbolic link": {"is a symbolic link", func(f *fixture) {
			if err := os.Symlink(f.dir, filepath.Join(f.config, "repos", "link")); err != nil {
				f.t.Fatal(err)
			}
		}},
		"an incomplete inventory": {"the inventory is incomplete", func(f *fixture) { f.inv.Tables = nil }},
	}
	for name, tc := range outside {
		cases[name] = tc
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t)
			if _, _, err := f.seal("intact"); err != nil {
				t.Fatalf("the fixture itself is refused: %v", err)
			}
			tc.break_(f)
			_, _, err := f.seal("broken")
			refused(t, err, tc.reason)
			var left *Incomplete
			if !errors.As(err, &left) || filepath.Base(left.Dir) != "broken" {
				t.Fatalf("the refusal does not name the directory it left: %v", err)
			}
			if _, err = os.Stat(filepath.Join(f.dir, "broken", "manifest.json")); !os.IsNotExist(err) {
				t.Fatal("a refused set has a manifest")
			}
		})
	}
}

// Verify refuses the same in a set that is already sealed: one made
// before these were looked at, or by something else than Create. The
// manifest lists the changed files and the digest is of that manifest,
// so nothing but the check of the repository can refuse.
func TestVerifyRefusesWhatReadsOutsideTheSet(t *testing.T) {
	for name, tc := range outside {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t)
			root, d, err := f.seal("sealed")
			if err != nil {
				t.Fatal(err)
			}
			if err = os.RemoveAll(f.config); err != nil {
				t.Fatal(err)
			}
			if err = Verify(context.Background(), root, d, &f.inv); err != nil {
				t.Fatalf("the fixture itself is refused: %v", err)
			}
			f.repo = filepath.Join(root, "repos", tenantID, scopeID+".git")
			tc.break_(f)
			refused(t, Verify(context.Background(), root, f.relist(root), &f.inv), tc.reason)
			// With the storage elsewhere gone as well: the reason is the same.
			if err = os.RemoveAll(filepath.Join(f.dir, "elsewhere.git")); err != nil {
				t.Fatal(err)
			}
			refused(t, Verify(context.Background(), root, f.relist(root), &f.inv), tc.reason)
		})
	}
}

// relist makes the manifest of a set list what is below repos/ now, and
// returns the digest of that manifest.
func (f *fixture) relist(root string) string {
	f.t.Helper()
	raw, err := os.ReadFile(filepath.Join(root, "manifest.json"))
	if err != nil {
		f.t.Fatal(err)
	}
	var m manifest
	if err = json.Unmarshal(raw, &m); err != nil {
		f.t.Fatal(err)
	}
	for name := range m.Files {
		if strings.HasPrefix(name, "repos/") {
			delete(m.Files, name)
		}
	}
	err = filepath.WalkDir(filepath.Join(root, "repos"), func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		m.Files[filepath.ToSlash(rel)], err = fileDigest(path, io.Discard)
		return err
	})
	if err != nil {
		f.t.Fatal(err)
	}
	if raw, err = json.MarshalIndent(m, "", "  "); err != nil {
		f.t.Fatal(err)
	}
	f.write(filepath.Join(root, "manifest.json"), string(raw))
	return sum(raw)
}

// elsewhere moves a repository out of where it is and returns the new place.
func (f *fixture) elsewhere(repo string) string {
	f.t.Helper()
	moved := filepath.Join(f.dir, "elsewhere.git")
	if err := os.Rename(repo, moved); err != nil {
		f.t.Fatal(err)
	}
	return moved
}

// pointer replaces a repository by the file git reads as "the repository
// is in that other directory".
func (f *fixture) pointer(repo string) {
	f.t.Helper()
	f.write(repo, "gitdir: "+f.elsewhere(repo)+"\n")
}

// A set is whole by itself: it verifies in another place, with the
// configuration it was made from gone. A set that reaches its objects
// through a pointer is refused even when its manifest lists the pointer
// (one sealed before such files were refused).
func TestASetStandsAlone(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	root, d, err := f.seal("sealed")
	if err != nil {
		t.Fatal(err)
	}
	if err = os.RemoveAll(f.config); err != nil {
		t.Fatal(err)
	}
	moved := filepath.Join(t.TempDir(), "moved")
	if err = os.Rename(root, moved); err != nil {
		t.Fatal(err)
	}
	if err = Verify(ctx, moved, d, &f.inv); err != nil {
		t.Fatalf("the set does not verify away from where it was made: %v", err)
	}

	raw, err := os.ReadFile(filepath.Join(moved, "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	var m manifest
	if err = json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	rel := "repos/" + tenantID + "/" + scopeID + ".git"
	for name := range m.Files {
		if strings.HasPrefix(name, rel+"/") {
			delete(m.Files, name)
		}
	}
	pointer := filepath.Join(moved, filepath.FromSlash(rel))
	f.pointer(pointer)
	if m.Files[rel], err = fileDigest(pointer, io.Discard); err != nil {
		t.Fatal(err)
	}
	if raw, err = json.MarshalIndent(m, "", "  "); err != nil {
		t.Fatal(err)
	}
	f.write(filepath.Join(moved, "manifest.json"), string(raw))
	refused(t, Verify(ctx, moved, sum(raw), nil), "is a file where a repository directory belongs")
}

// The manifest is what makes a directory a set. When the last writes do
// not reach the disk there is none.
func TestCreateThatCannotReachTheDisk(t *testing.T) {
	f := newFixture(t)
	sync := syncFile
	t.Cleanup(func() { syncFile = sync })
	var order []string
	syncFile = func(file *os.File) error {
		order = append(order, file.Name())
		return sync(file)
	}
	root, _, err := f.seal("synced")
	if err != nil {
		t.Fatal(err)
	}
	// The order: all that the set holds, then the manifest, then the
	// names (the directory of the set and the one that holds it).
	dir, err := filepath.EvalSymlinks(f.dir)
	if err != nil {
		t.Fatal(err)
	}
	root = filepath.Join(dir, filepath.Base(root))
	last := []string{filepath.Join(root, "manifest.json"), root, dir}
	n := len(order) - len(last)
	if n < 0 || !slices.Equal(order[n:], last) {
		t.Fatalf("the manifest and the names are not what reaches the disk last: %v", order)
	}
	for _, path := range strings.Split(tree(t, root), "\n") {
		if path != last[0] && !slices.Contains(order[:n], path) {
			t.Fatalf("%s did not reach the disk before the manifest was written", path)
		}
	}
	// A failure at any of the three leaves no manifest: the set says of
	// itself that it is incomplete.
	for i, step := range []string{"the manifest", "the directory of the set", "the directory that holds it"} {
		calls := 0
		syncFile = func(file *os.File) error {
			if calls++; calls == n+1+i {
				return errors.New("fixture: the disk is gone at " + step)
			}
			return sync(file)
		}
		unsynced, _, err := f.seal("unsynced" + string(rune('0'+i)))
		refused(t, err, "the disk is gone at "+step)
		var left *Incomplete
		if !errors.As(err, &left) || left.Manifest {
			t.Fatalf("a set whose manifest was removed is not told as one without a manifest: %v", err)
		}
		if _, err = os.Stat(filepath.Join(unsynced, "manifest.json")); !os.IsNotExist(err) {
			t.Fatalf("a set that did not reach the disk (%s) has a manifest", step)
		}
	}
	// And when the manifest cannot be removed either: the failure says that
	// the directory holds one (4th review L14). It is no set: no digest.
	if os.Geteuid() == 0 {
		t.Log("root removes files from a directory it may not write: the manifest that stays is not tried")
		return
	}
	var stuck string
	syncFile = func(file *os.File) error {
		if filepath.Base(file.Name()) == "manifest.json" {
			stuck = filepath.Dir(file.Name())
			if err := os.Chmod(stuck, 0500); err != nil {
				return err
			}
			return errors.New("fixture: the disk is gone at the manifest")
		}
		return sync(file)
	}
	_, digest, err := f.seal("stuck")
	if stuck != "" {
		t.Cleanup(func() { os.Chmod(stuck, 0700) })
	}
	refused(t, err, "the manifest of the failed set is still there")
	var left *Incomplete
	if !errors.As(err, &left) || !left.Manifest || digest != "" {
		t.Fatalf("a set whose manifest stayed is not told as one with a manifest: %v", err)
	}
	if _, err = os.Stat(filepath.Join(stuck, "manifest.json")); err != nil {
		t.Fatalf("the fixture: the manifest was removed after all: %v", err)
	}
}

// A set inside the directory it copies would copy itself. The refusal
// comes before anything is written, under any spelling of the path.
func TestCreateInsideTheConfiguration(t *testing.T) {
	f := newFixture(t)
	spellings := map[string]string{"as written": f.config}
	upper := filepath.Join(filepath.Dir(f.config), "CONFIG")
	if a, err := os.Stat(upper); err == nil {
		if b, _ := os.Stat(f.config); !os.SameFile(a, b) {
			t.Fatal("CONFIG is another directory")
		}
		spellings["in another case"] = upper
	} else {
		t.Log("this file system tells CONFIG from config: one spelling only")
	}
	if err := os.Symlink(f.config, filepath.Join(f.dir, "alias")); err != nil {
		t.Fatal(err)
	}
	spellings["through a symbolic link"] = filepath.Join(f.dir, "alias")
	before := tree(t, f.config)
	for name, config := range spellings {
		for _, root := range []string{filepath.Join(config, "repos", "nested"), filepath.Join(config, "set")} {
			_, err := Create(context.Background(), root, f.config, "", f.capture, tools)
			refused(t, err, "inside the configuration directory")
			if after := tree(t, f.config); after != before {
				t.Fatalf("%s: the refused run left something in the configuration directory:\n%s", name, after)
			}
		}
	}
}

func tree(t *testing.T, dir string) string {
	t.Helper()
	var names []string
	err := filepath.WalkDir(dir, func(path string, _ os.DirEntry, err error) error {
		names = append(names, path)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return strings.Join(names, "\n")
}

// A role whose name needs quotes may hold a space or " by ": a line that
// names it could be read in two ways, by backup roles, by whoever makes
// the role again, and by the comparison (5th review M13, B-M2). catalog.sql
// begins its line with the name as quote_ident gives it; such a set is not
// sealed, and a set or a database that has one is refused.
func TestRoleNamesThatNeedQuotes(t *testing.T) {
	ctx := context.Background()
	quoted := `"z by team" superuser=f bypassrls=f login=t createrole=f createdb=f replication=f inherit=t`
	for name, change := range map[string]func(*Inventory){
		"a role": func(inv *Inventory) { inv.Catalog["roles"] = append(inv.Catalog["roles"], quoted) },
		"a grant to a role": func(inv *Inventory) {
			inv.Catalog["privileges"] = []string{"parameter log_lock_waits: SET to a by z by team grantable=f"}
		},
	} {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)
			root, d, err := f.seal("sealed")
			if err != nil {
				t.Fatal(err)
			}
			changed := f.inv
			changed.Catalog = map[string][]string{}
			for section, lines := range f.inv.Catalog {
				changed.Catalog[section] = slices.Clone(lines)
			}
			change(&changed)
			// A database that has one is not compared: it is refused.
			reason := "RECOVERY.md can make again"
			if name == "a role" {
				reason = `roles: "z by team" superuser=f`
			}
			refused(t, Verify(ctx, root, d, &changed), reason)
			// Nor is a set made of it.
			f.inv = changed
			_, _, err = f.seal("quoted")
			refused(t, err, reason)
			// Nor does a manifest that holds one give its roles: one of
			// this format, as catalog.sql writes the name, and one of the
			// format before, which wrote the name as it is (6th review M23,
			// B-M1): that format is not read at all.
			raw, err := os.ReadFile(filepath.Join(root, "manifest.json"))
			if err != nil {
				t.Fatal(err)
			}
			// The number this binary writes is 3, and 3 is the only one it
			// reads (7th review B-L8): 1, 2 and 4 are refused before the
			// inventory is looked at.
			var sealedAs manifest
			if err = json.Unmarshal(raw, &sealedAs); err != nil || sealedAs.Format != 3 {
				t.Fatalf("the manifest says format %d, want 3 (%v)", sealedAs.Format, err)
			}
			other := "the manifest is of another format"
			for format, why := range map[int]string{3: reason, 1: other, 2: other, 4: other} {
				var m manifest
				if err = json.Unmarshal(raw, &m); err != nil {
					t.Fatal(err)
				}
				// 1 and 4 keep the inventory as sealed: nothing but the number
				// is wrong in them.
				m.Format = format
				if format == 2 || format == 3 {
					m.Inventory = changed
				}
				if format == 2 {
					m.Inventory.Catalog = maps.Clone(changed.Catalog)
					m.Inventory.Catalog["roles"] = slices.Clone(changed.Catalog["roles"])
					for i, line := range m.Inventory.Catalog["roles"] {
						m.Inventory.Catalog["roles"][i] = strings.Replace(line, `"z by team"`, "z by team", 1)
					}
				}
				rewritten, err := json.MarshalIndent(m, "", "  ")
				if err != nil {
					t.Fatal(err)
				}
				f.write(filepath.Join(root, "manifest.json"), string(rewritten))
				lines, err := Roles(ctx, root, sum(rewritten))
				refused(t, err, why)
				if len(lines) != 0 {
					t.Fatalf("roles of a format %d set that names a role that needs quotes: %v", format, lines)
				}
			}
			// A manifest without a format, of format 0, that is not JSON or
			// that lists no file is refused as well, its digest the trusted
			// one (7th review B-L12).
			var fields map[string]json.RawMessage
			if err = json.Unmarshal(raw, &fields); err != nil {
				t.Fatal(err)
			}
			variant := func(key string, value json.RawMessage) []byte {
				changedFields := maps.Clone(fields)
				if value == nil {
					delete(changedFields, key)
				} else {
					changedFields[key] = value
				}
				body, err := json.Marshal(changedFields)
				if err != nil {
					t.Fatal(err)
				}
				return body
			}
			for what, body := range map[string][]byte{
				"no format": variant("Format", nil),
				"format 0":  variant("Format", json.RawMessage("0")),
				"not JSON":  raw[:len(raw)/2],
				"no file":   variant("Files", json.RawMessage("{}")),
				// Unmarshal still fills Format, Files and Inventory on this error.
				"boolean Restore": variant("Restore", json.RawMessage("true")),
			} {
				f.write(filepath.Join(root, "manifest.json"), string(body))
				lines, err := Roles(ctx, root, sum(body))
				refused(t, err, other)
				if len(lines) != 0 {
					t.Fatalf("roles of a manifest with %s: %v", what, lines)
				}
				refused(t, Verify(ctx, root, sum(body), &f.inv), other)
			}
		})
	}
}

// refusedSetting is the refusal of a key of a git configuration that is
// not in sealedConfig. It says no text of the key: git may give a key cut
// at a NUL, or with a password where the name would be (6th review B-M2,
// 7th review B-M2, 8th review A1, B-M2, R5).
const refusedSetting = "has a git setting that no repository of a set may have (only what git init writes): from outside any repository, use git config --file /absolute/path/to/config --no-includes --name-only --list (RECOVERY.md step 3, do not share the output)"

// A refusal of a git setting repeats no part of the key, the section
// included, in Create and in Verify: keys git cuts at a NUL in a quoted
// subsection, a URL with a password, and a key of the form section.name.
func TestGitSettingNotRepeated(t *testing.T) {
	for name, tc := range map[string]struct {
		lines string
		words []string
	}{
		"a NUL after the subsection": {"[url \"DemoSecret-123\x00\"]\n\tinsteadOf = test:\n",
			[]string{"url", "DemoSecret", "Secret-123", "insteadof"}},
		"a NUL in a URL with a password": {"[url \"https://user:prefix.DemoSecret-123\x00@localhost/\"]\n\tinsteadOf = test:\n",
			[]string{"url", "https", "user:", "prefix", "DemoSecret", "localhost", "insteadof"}},
		"a URL with a password": {"[url \"https://user:DEMO@host.example\"]\n\tinsteadOf = test:\n",
			[]string{"url", "https", "user:", "DEMO", "host.example", "example", "insteadof"}},
		"a key of the form section.name": {"[core]\n\thooksPath = /elsewhere\n",
			[]string{"core", "hookspath", "elsewhere"}},
	} {
		says := func(t *testing.T, err error) {
			t.Helper()
			want := ErrInvalid.Error() + ": " + filepath.Join("repos", tenantID, scopeID+".git") + " " + refusedSetting
			if !errors.Is(err, ErrInvalid) || err.Error() != want {
				t.Fatal("the refusal must give just the repository and the fixed message")
			}
			for _, word := range tc.words {
				if strings.Contains(strings.ToLower(err.Error()), strings.ToLower(word)) {
					t.Fatalf("the refusal repeats %q of the key: %v", word, err)
				}
			}
		}
		add := func(f *fixture) {
			config, err := os.ReadFile(filepath.Join(f.repo, "config"))
			if err != nil {
				t.Fatal(err)
			}
			f.write(filepath.Join(f.repo, "config"), string(config)+tc.lines)
		}
		t.Run(name+", sealed", func(t *testing.T) {
			t.Parallel()
			f := newFixture(t)
			add(f)
			_, _, err := f.seal("sealed")
			says(t, err)
		})
		t.Run(name+", verified", func(t *testing.T) {
			t.Parallel()
			f := newFixture(t)
			root, d, err := f.seal("sealed")
			if err != nil {
				t.Fatal(err)
			}
			if err = Verify(context.Background(), root, d, &f.inv); err != nil {
				t.Fatalf("the fixture itself is refused: %v", err)
			}
			f.repo = filepath.Join(root, "repos", tenantID, scopeID+".git")
			add(f)
			says(t, Verify(context.Background(), root, f.relist(root), &f.inv))
		})
	}
	// A line break in a quoted subsection: git reads no configuration.
	h := newFixture(t)
	secret := "DemoSecret-123"
	config, err := os.ReadFile(filepath.Join(h.repo, "config"))
	if err != nil {
		t.Fatal(err)
	}
	h.write(filepath.Join(h.repo, "config"), string(config)+"[url \"https://user:"+secret+"@localhost/\n\"]\n\tinsteadOf = test:\n")
	_, _, err = h.seal("sealed")
	if err == nil || err.Error() != ErrInvalid.Error()+": "+filepath.Join("repos", tenantID, scopeID+".git")+" has no configuration git can read" {
		t.Fatal("the refusal of an unreadable configuration must not repeat stderr")
	}
}

// A grant made with a grant option comes after the grant of that option,
// however deep the delegation goes and in whatever order the lines come
// (5th review B-L2). A grant option of one privilege does not hold back a
// grant of another. Lines that cannot be ordered keep their order, after
// those that can, and lines of another form come last.
func TestParameterGrantOrder(t *testing.T) {
	line := func(privilege, grantee, grantor string, option bool) string {
		g := "f"
		if option {
			g = "t"
		}
		return "parameter log_lock_waits: " + privilege + " to " + grantee + " by " + grantor + " grantable=" + g
	}
	// postgres gives z the option, z gives y the option, y gives x: sorted
	// by name, the lines come the other way round. z also holds the option
	// of SET only, so its grant of ALTER SYSTEM (made by the bootstrap
	// superuser's grant, below) waits for nothing.
	x, y, z := line("SET", "x", "y", false), line("SET", "y", "z", true), line("SET", "z", "postgres", true)
	system := line("ALTER SYSTEM", "w", "z", false)
	// a and b give each other an option neither holds otherwise: a cycle.
	a, b := line("SET", "a", "b", true), line("SET", "b", "a", true)
	other := "parameter of another form"
	got := inGrantOrder([]string{a, b, system, x, y, z, other})
	want := []string{system, z, y, x, a, b, other}
	if !slices.Equal(got, want) {
		t.Fatalf("the grants in the order\n  %s\nwant\n  %s", strings.Join(got, "\n  "), strings.Join(want, "\n  "))
	}
}

// Both grants to a sort before their options. Issuing the first option
// must not release the second grant, even for the same role and privilege.
func TestGrantOrderAcrossParameters(t *testing.T) {
	first := "parameter log_lock_waits: SET to a by z grantable=f"
	firstOption := "parameter log_lock_waits: SET to z by owner grantable=t"
	second := "parameter log_min_duration_statement: SET to a by z grantable=f"
	secondOption := "parameter log_min_duration_statement: SET to z by owner grantable=t"
	got := inGrantOrder([]string{first, firstOption, second, secondOption})
	if !slices.Equal(got, []string{firstOption, secondOption, first, second}) {
		t.Fatalf("the grants of one parameter affected the other: %v", got)
	}
}

// git config --name-only reads the key. The next command reads the
// value too, and may repeat it on stderr when it is not a boolean.
func TestGitSettingValueNotRepeated(t *testing.T) {
	f := newFixture(t)
	root, _, err := f.seal("sealed")
	if err != nil {
		t.Fatal(err)
	}
	rel := filepath.Join("repos", tenantID, scopeID+".git")
	want := ErrInvalid.Error() + ": " + rel + " is not a repository git can read: check its configuration (git for-each-ref failed)"
	f.git("", "config", "core.bare", "odd-marker")
	_, _, err = f.seal("broken")
	if !errors.Is(err, ErrInvalid) || err.Error() != want {
		t.Error("Create must refuse the odd value without git's stderr")
	}
	f.repo = filepath.Join(root, rel)
	f.git("", "config", "core.bare", "odd-marker")
	err = Verify(t.Context(), root, f.relist(root), &f.inv)
	if !errors.Is(err, ErrInvalid) || err.Error() != want {
		t.Error("Verify must refuse the odd value without git's stderr")
	}
}

// Fail just the selected Run in Create. The preceding checks still run.
// cat-file and rev-list need a signed record, whose path must consist of UUIDs.
func TestGitFailures(t *testing.T) {
	real := runGit
	// Asking for an absent key gives a real exit status of 1.
	g, err := gitexec.Find()
	if err != nil {
		t.Fatal(err)
	}
	_, err = g.Run(t.Context(), gitexec.View{}, nil, "config", "--file", os.DevNull, "--get", "fixture.absent")
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 1 {
		t.Fatal("expected git config to exit with status 1")
	}
	for _, check := range []struct{ command, label, failure string }{
		{"version", "git version", "backup: git version failed"},
		{"config", "git config", " has no configuration git can read"},
		{"for-each-ref", "git for-each-ref", " is not a repository git can read: check its configuration (git for-each-ref failed)"},
		{"fsck", "git fsck --strict", ": git fsck --strict failed"},
		{"cat-file", "git cat-file", ""},
		{"rev-list", "git rev-list", " does not hold every object of the signed revisions: git rev-list failed"},
	} {
		t.Run(check.command, func(t *testing.T) {
			f := newFixture(t)
			path := fixturePath
			if check.command != "cat-file" && check.command != "rev-list" && check.command != "version" {
				rel := filepath.Join("repos", tenantID, "first\nsecond.git")
				if err := os.Rename(f.repo, filepath.Join(f.config, rel)); err != nil {
					t.Fatal(err)
				}
				path = strconv.Quote(rel)
			}
			invalidSet := check.command != "version"
			prefix, failure := "backup: ", check.failure
			if invalidSet {
				failure = ErrInvalid.Error() + ": " + path + failure
				prefix = ErrInvalid.Error() + ": " + path + ": "
			}
			if check.command == "cat-file" {
				r := f.inv.Revisions[0]
				failure = ErrInvalid.Error() + ": revision " + r.RevisionID + ": commit " + r.GitCommit + " is not in " + path
			}
			for _, tc := range []struct {
				name string
				err  error
				want string
			}{
				{"failed", &gitexec.Error{Command: check.command, Stderr: "marker", Err: errors.New("exit")}, failure},
				{"exit1", &gitexec.Error{Command: check.command, Stderr: "marker", Err: exit}, failure},
				{"signal", nil, prefix + check.label + " was stopped by a signal"},
				{"deadline", fmt.Errorf("git %s: %w", check.command, context.DeadlineExceeded), prefix + check.label + " timed out"},
				{"cancel", fmt.Errorf("git %s: %w", check.command, context.Canceled), prefix + check.label + " was interrupted"},
				{"limit", gitexec.ErrOutputLimit, prefix + check.label + " produced more output than the limit"},
			} {
				t.Run(tc.name, func(t *testing.T) {
					if tc.name == "signal" {
						if runtime.GOOS == "windows" {
							t.Skip("Windows has no POSIX shell signal termination status")
						}
						err := exec.Command("/bin/sh", "-c", "kill -KILL $$").Run()
						var killed *exec.ExitError
						if !errors.As(err, &killed) || killed.ExitCode() != -1 {
							t.Fatal("expected the child to die by signal")
						}
						tc.err = &gitexec.Error{Command: check.command, Stderr: "marker", Err: killed}
					}
					t.Cleanup(func() { runGit = real })
					runGit = func(g gitexec.Git, ctx context.Context, v gitexec.View, in io.Reader, args ...string) ([]byte, error) {
						if args[0] == check.command {
							return nil, tc.err
						}
						return real(g, ctx, v, in, args...)
					}
					_, _, err := f.seal(tc.name)
					var failed *gitexec.Error
					if err == nil || errors.Is(err, ErrInvalid) != invalidSet || err.Error() != tc.want || errors.As(err, &failed) {
						t.Fatalf("want exactly %q, ErrInvalid=%t and no git error", tc.want, invalidSet)
					}
				})
			}
		})
	}
}

func TestDisplayPathBytes(t *testing.T) {
	for path, want := range map[string]string{
		"경로\ufffd": "경로\ufffd",
		"a\xffb":   "\"a\\xffb\"",
		"a\x9b31m": "\"a\\x9b31m\"",
		"a\x85b":   "\"a\\x85b\"",
		"a\u0085b": "\"a\\u0085b\"",
	} {
		if got := displayPath(path); got != want {
			t.Errorf("%q: got %q, want %q", path, got, want)
		}
	}
}

func TestRefusalPaths(t *testing.T) {
	f := newFixture(t)
	const entry = "first\nsecond"
	repo := filepath.Join("repos", entry, "scope.git")
	prefix := ErrInvalid.Error() + ": "
	for _, tc := range []struct{ suffix, reason string }{
		{"", "is a file where a repository directory belongs: git would read another directory"},
		{"commondir", "takes the objects and refs of the repository from another directory"},
		{"objects/info/alternates", "borrows objects from another repository"},
		{"shallow", "cuts the history: the repository is not whole"},
		{"info/grafts", "gives commits other parents than they name: the history is not the stored one"},
		{"objects/pack/a.promisor", "leaves objects to a remote: the repository is not whole"},
	} {
		rel := filepath.Join(repo, tc.suffix)
		refused(t, foreign(rel, false), prefix+strconv.Quote(rel)+" "+tc.reason)
	}
	for _, tc := range []struct{ rel, reason string }{
		{filepath.Join("repos", entry), "is not a directory"},
		{repo, "is a file where a repository directory belongs: git would read another directory"},
	} {
		root := t.TempDir()
		f.write(filepath.Join(root, tc.rel), "")
		_, err := repositories(root)
		refused(t, err, prefix+strconv.Quote(tc.rel)+" "+tc.reason)
	}
	dir := filepath.Join(t.TempDir(), entry)
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	_, err := fileDigest(dir, io.Discard)
	refused(t, err, prefix+strconv.Quote(dir)+" is not a regular file")

	// No signed record could supply this name to rev-list.
	refused(t, gitRefusal(gitexec.ErrOutputLimit, repo, "rev-list", ""), prefix+strconv.Quote(repo)+": git rev-list produced more output than the limit")

	link := filepath.Join("repos", entry)
	if err = os.Symlink(f.repo, filepath.Join(f.config, link)); err != nil {
		t.Fatal(err)
	}
	_, _, err = f.seal("linked")
	refused(t, err, prefix+strconv.Quote(link)+" is a symbolic link")

	for _, tc := range []struct{ name, reason string }{
		{"link", strconv.Quote(entry) + " is a symbolic link"},
		{"extra", strconv.Quote(entry) + " is not in the manifest"},
		{"changed", strconv.Quote(entry) + " is not the file that was sealed"},
		{"missing", "1 sealed files are missing, among them " + strconv.Quote(entry)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := filepath.Join(t.TempDir(), "set")
			if err := os.Mkdir(root, 0700); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(root, entry)
			files := map[string]string{entry: sum(nil)}
			switch tc.name {
			case "link":
				if err := os.Symlink(f.repo, path); err != nil {
					t.Fatal(err)
				}
			case "extra":
				files = map[string]string{"other": sum(nil)}
				f.write(path, "")
			case "changed":
				f.write(path, "changed")
			}
			raw, err := json.Marshal(manifest{Format: manifestFormat, Files: files, Inventory: f.inv})
			if err != nil {
				t.Fatal(err)
			}
			f.write(filepath.Join(root, "manifest.json"), string(raw))
			refused(t, Verify(t.Context(), root, sum(raw), nil), prefix+tc.reason)
		})
	}
	root := t.TempDir()
	f.write(filepath.Join(root, "database.dump"), "PGDMP")
	f.write(filepath.Join(root, repo, "config"), "")
	// The directory has only a config, so git cannot list its refs.
	real := runGit
	t.Cleanup(func() { runGit = real })
	runGit = func(g gitexec.Git, ctx context.Context, v gitexec.View, in io.Reader, args ...string) ([]byte, error) {
		if args[0] == "for-each-ref" {
			return []byte("replacement"), nil
		}
		return real(g, ctx, v, in, args...)
	}
	refused(t, check(t.Context(), root, Inventory{}), prefix+strconv.Quote(repo)+" replaces objects by others (refs/replace): git would not read what the revisions name")
}

func TestGitSettingPathOnOneLine(t *testing.T) {
	f := newFixture(t)
	root, _, err := f.seal("sealed")
	if err != nil {
		t.Fatal(err)
	}
	rel := filepath.Join("repos", tenantID, "first\nsecond.git")
	for _, base := range []string{f.config, root} {
		f.repo = filepath.Join(base, rel)
		if err := os.Rename(filepath.Join(base, "repos", tenantID, scopeID+".git"), f.repo); err != nil {
			t.Fatal(err)
		}
		f.git("", "config", "core.hookspath", "hooks")
	}
	want := ErrInvalid.Error() + ": " + strconv.Quote(rel) + " " + refusedSetting
	_, _, err = f.seal("broken")
	if !errors.Is(err, ErrInvalid) || err.Error() != want {
		t.Error("Create must give the repository on one line")
	}
	err = Verify(t.Context(), root, f.relist(root), &f.inv)
	if !errors.Is(err, ErrInvalid) || err.Error() != want {
		t.Error("Verify must give the repository on one line")
	}
}

// Create at b0eca3d, with the fixture's dump, no repositories or keys
// and no signed revisions. Keep the original bytes and the digest it
// returned: sealing again with this binary would test only a round trip.
func TestSetSealedBeforeQuoteSetting(t *testing.T) {
	const digest = "3646debafe3fa82269a3164ec4e6cc4bde97b3acb3131d6a003ccbf76eead760"
	const raw = `{
  "Format": 3,
  "Created": "2026-12-24T12:30:12.218373Z",
  "Restore": "docs/runbooks/RECOVERY.md",
  "KeyRef": "the safe in the hall",
  "Versions": {
    "controlplane": "0.0.0-dev fixture",
    "git": "git version 2.54.0 (Apple Git-157)",
    "pg_dump": "pg_dump (PostgreSQL) fixture"
  },
  "Inventory": {
    "Postgres": 180007,
    "Schema": 11,
    "Watermark": "2026-12-21T01:00:00Z",
    "Tables": {
      "\"public\".\"users\"": "0000000000000000000000000000000000000000000000000000000000000000"
    },
    "Catalog": {
      "relations": [
        "r public.users persistence=p replica=d",
        "schema public"
      ],
      "row security": [
        "public.users enabled=t forced=t"
      ]
    },
    "Revisions": []
  },
  "Files": {
    "database.dump": "d3f6f2a2fda39b3e845c096384e9854aac323b2ed8e847de65332ed32b3532be"
  }
}`
	root := filepath.Join(t.TempDir(), "sealed")
	f := fixture{t: t}
	f.write(filepath.Join(root, "database.dump"), "PGDMPfixture")
	f.write(filepath.Join(root, "manifest.json"), raw)
	restored := Inventory{
		Postgres: 180007, Schema: 11, Watermark: time.Now(),
		Tables: map[string]string{`"public"."users"`: strings.Repeat("0", 64)},
		Catalog: map[string][]string{
			"relations":    {"r public.users persistence=p replica=d", "schema public"},
			"row security": {"public.users enabled=t forced=t"},
		},
		Revisions: []revision{},
	}
	if err := Verify(t.Context(), root, digest, &restored); err != nil {
		t.Fatal(err)
	}
}
