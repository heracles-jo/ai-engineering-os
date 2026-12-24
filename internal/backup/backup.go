// Package backup seals one snapshot of a PostgreSQL database, as a custom
// dump and an inventory read under the same snapshot, with the published
// Git history. It reads the database in a read-only transaction and never
// opens private keys.
package backup

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/heracles-jo/ai-engineering-os/internal/configspec"
	"github.com/heracles-jo/ai-engineering-os/internal/gitexec"
	"github.com/heracles-jo/ai-engineering-os/internal/version"
)

type manifest struct {
	Format  int
	Created time.Time
	Restore string
	// KeyRef says where the private keys (CA, signing, gateway, web) are
	// kept. It is the operator's note, never a key.
	KeyRef    string
	Versions  map[string]string
	Inventory Inventory
	Files     map[string]string
}

// ErrInvalid is every refusal of a set or of a database that is not the
// one sealed. The text after it says which check refused. It names files,
// tables and catalog lines, never row content.
var ErrInvalid = errors.New("backup: invalid or inconsistent snapshot")
var publicName = regexp.MustCompile(`^[0-9a-f]{64}\.pub$`)

func invalid(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrInvalid, fmt.Sprintf(format, args...))
}

func sum(data []byte) string {
	d := sha256.Sum256(data)
	return hex.EncodeToString(d[:])
}

func fileDigest(path string, dst io.Writer) (string, error) {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
		return "", invalid("%s is not a regular file", displayPath(path))
	}
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err = io.Copy(io.MultiWriter(dst, h), f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// syncFile is f.Sync. A test replaces it to fail at a chosen file.
var syncFile = func(f *os.File) error { return f.Sync() }

func syncPath(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return syncFile(f)
}

// Keep entry names recognizable without letting them add lines to a refusal.
func displayPath(rel string) string {
	if !utf8.ValidString(rel) {
		return strconv.Quote(rel)
	}
	for _, r := range rel {
		if !strconv.IsPrint(r) {
			return strconv.Quote(rel)
		}
	}
	return rel
}

// Like syncFile, a test can stop a particular command without a timer.
var runGit = gitexec.Git.Run

// Even a permitted key can have a value that git repeats on stderr.
// Never format the error. Keep the reason gitexec stopped the command.
func gitStopReason(err error) string {
	var failed *gitexec.Error
	switch {
	case errors.As(err, &failed):
		// Git may receive a terminal signal before the caller cancels
		// its context. Run has already waited for the child.
		var exit *exec.ExitError
		if errors.As(failed.Err, &exit) && exit.ExitCode() == -1 {
			return "was stopped by a signal"
		}
		return ""
	case errors.Is(err, gitexec.ErrOutputLimit):
		return "produced more output than the limit"
	case errors.Is(err, context.DeadlineExceeded):
		return "timed out"
	default:
		return "was interrupted"
	}
}

func gitRefusal(err error, rel, check, failure string) error {
	path := displayPath(rel)
	if reason := gitStopReason(err); reason != "" {
		return invalid("%s: git %s %s", path, check, reason)
	}
	return invalid("%s%s", path, failure)
}

// foreign says why an entry below repos/ would leave a repository of the
// set depending on storage outside it. git follows each of these to another
// directory, so fsck and cat-file succeed there while the set holds none of
// the objects (gitrepository-layout(5)). A file system that ignores case
// opens CommonDir when git asks for commondir, so names are compared as
// such a file system compares them, wherever the set is made or read.
func foreign(rel string, dir bool) error {
	parts := strings.Split(filepath.ToSlash(rel), "/")
	if len(parts) < 2 || parts[0] != "repos" {
		return nil
	}
	if len(parts) <= 3 {
		// repos/<tenant>/<scope>.git is a directory. A file of that name
		// ("gitdir: elsewhere") sends git to the directory it names.
		if !dir {
			return invalid("%s is a file where a repository directory belongs: git would read another directory", displayPath(rel))
		}
		return nil
	}
	// Upper, then lower: the long s and the Kelvin sign fold to s and k.
	switch inside := strings.ToLower(strings.ToUpper(strings.Join(parts[3:], "/"))); {
	case inside == "commondir":
		return invalid("%s takes the objects and refs of the repository from another directory", displayPath(rel))
	case inside == "objects/info/alternates" || inside == "objects/info/http-alternates":
		return invalid("%s borrows objects from another repository", displayPath(rel))
	case inside == "shallow":
		return invalid("%s cuts the history: the repository is not whole", displayPath(rel))
	case inside == "info/grafts":
		return invalid("%s gives commits other parents than they name: the history is not the stored one", displayPath(rel))
	case strings.HasPrefix(inside, "objects/pack/") && strings.HasSuffix(inside, ".promisor"):
		return invalid("%s leaves objects to a remote: the repository is not whole", displayPath(rel))
	}
	return nil
}

// Incomplete is a Create that failed after it made its directory: Dir
// holds what was written. Any other failure of Create wrote nothing, and a
// directory that was there before is as it was.
//
// Manifest is the rare failure after the manifest was written (a sync of
// it or of a directory failed) whose manifest could not be removed: Dir
// holds one, yet no digest was given for it, so it is no set either.
type Incomplete struct {
	Dir      string
	Manifest bool
	Err      error
}

func (e *Incomplete) Error() string { return e.Err.Error() }
func (e *Incomplete) Unwrap() error { return e.Err }

func (m *manifest) add(root, name, src string) error {
	out := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(out), 0700); err != nil {
		return err
	}
	f, err := os.OpenFile(out, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	digest, err := fileDigest(src, f)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	m.Files[filepath.ToSlash(name)] = digest
	return closeErr
}

// within reports whether dir is base or below it. Directories are compared
// by identity, not by spelling: on a file system that ignores case another
// spelling of the same path is the same directory.
func within(dir, base string) (bool, error) {
	target, err := os.Stat(base)
	if err != nil {
		return false, err
	}
	for {
		info, err := os.Stat(dir)
		if err != nil {
			return false, err
		}
		if os.SameFile(info, target) {
			return true, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return false, nil
		}
		dir = parent
	}
}

// Create writes into a new, private directory. The dump and the inventory
// come from capture, that is, from one snapshot. The manifest comes last.
// Separately protect the returned digest. Never restore an incomplete set.
func Create(ctx context.Context, root, config, keyRef string, capture Capture, run Run) (digest string, err error) {
	if root, err = filepath.Abs(root); err != nil {
		return "", err
	}
	config, err = filepath.EvalSymlinks(config)
	if err != nil {
		return "", err
	}
	config, err = filepath.Abs(config)
	if err != nil {
		return "", err
	}
	parent, err := filepath.EvalSymlinks(filepath.Dir(root))
	if err != nil {
		return "", err
	}
	root = filepath.Join(parent, filepath.Base(root))
	// Before anything is written: a set inside the directory it copies
	// would copy itself.
	if inside, err := within(parent, config); err != nil {
		return "", err
	} else if inside {
		return "", invalid("the new directory is inside the configuration directory")
	}
	if capture == nil || run == nil {
		return "", errors.New("backup: no database or no PostgreSQL tools")
	}
	g, err := gitexec.Find()
	if err != nil {
		return "", err
	}
	// Whoever restores needs the same tools: a set that cannot say which
	// they were is not made. Nor is one of a binary that does not know the
	// source it was built from (the Makefile tells it).
	if version.Commit == "" || version.Commit == "unknown" {
		return "", errors.New("backup: this controlplane does not know the revision it was built from (build it with make build): a set says what made it")
	}
	git, err := runGit(g, ctx, gitexec.View{}, nil, "version")
	if err != nil {
		if reason := gitStopReason(err); reason != "" {
			return "", fmt.Errorf("backup: git version %s", reason)
		}
		return "", errors.New("backup: git version failed")
	}
	var pgDump bytes.Buffer
	if err = run(ctx, nil, &pgDump, "pg_dump", "--version"); err != nil {
		return "", fmt.Errorf("backup: pg_dump --version: %w", err)
	}
	m := manifest{Format: manifestFormat, Created: time.Now().UTC(), Restore: "docs/runbooks/RECOVERY.md", KeyRef: keyRef, Files: map[string]string{},
		Versions: map[string]string{"controlplane": version.Version + " " + version.Commit, "git": strings.TrimSpace(string(git)), "pg_dump": strings.TrimSpace(pgDump.String())}}
	for tool, v := range m.Versions {
		if v == "" {
			return "", fmt.Errorf("backup: %s does not say its version", tool)
		}
	}
	if err = os.Mkdir(root, 0700); err != nil {
		if os.IsExist(err) {
			return "", fmt.Errorf("backup: %s exists already: name a directory that does not exist", root)
		}
		return "", err
	}
	manifestLeft := false
	defer func() {
		if err != nil {
			err = &Incomplete{Dir: root, Manifest: manifestLeft, Err: err}
		}
	}()
	name := filepath.Join(root, "database.dump")
	dump, err := os.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return "", err
	}
	m.Inventory, err = capture(ctx, dump)
	closeErr := dump.Close()
	if err != nil {
		return "", err
	}
	if closeErr != nil {
		return "", closeErr
	}
	if err = m.Inventory.valid(); err != nil {
		return "", err
	}
	if m.Files["database.dump"], err = fileDigest(name, io.Discard); err != nil {
		return "", err
	}
	archive, err := os.Open(name)
	if err != nil {
		return "", err
	}
	defer archive.Close()
	// No database argument: pg_restore parses and decompresses the whole
	// archive, and what it prints is discarded.
	if err = run(ctx, archive, nil, "pg_restore", "--exit-on-error", "--file=-"); err != nil {
		return "", fmt.Errorf("backup: pg_restore cannot read the whole archive: %w", err)
	}
	for _, dir := range []string{"repos", "keys"} {
		base := filepath.Join(config, dir)
		err = filepath.WalkDir(base, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(config, path)
			if err != nil {
				return err
			}
			if d.Type()&os.ModeSymlink != 0 {
				return invalid("%s is a symbolic link", displayPath(rel))
			}
			if err = foreign(rel, d.IsDir()); err != nil {
				return err
			}
			if d.IsDir() {
				return os.Mkdir(filepath.Join(root, rel), 0700)
			}
			if dir == "keys" {
				if filepath.Dir(path) != base || !publicName.MatchString(d.Name()) {
					return nil
				}
				raw, err := os.ReadFile(path)
				if err != nil {
					return err
				}
				if _, err = readPublic(d.Name(), raw); err != nil {
					return err
				}
				if err = os.WriteFile(filepath.Join(root, rel), raw, 0600); err != nil {
					return err
				}
				m.Files[filepath.ToSlash(rel)] = sum(raw)
				return nil
			}
			return m.add(root, rel, path)
		})
		if err != nil {
			return "", err
		}
	}
	if err = check(ctx, root, m.Inventory); err != nil {
		return "", err
	}
	raw, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return "", err
	}
	// The digest is the promise that the set exists: everything reaches the
	// disk first, the manifest last, then the names (the directory of the
	// set and the one that holds it). A set that failed here gets no digest,
	// so it is no set; its manifest is removed, and when even that fails the
	// error says so (Incomplete.Manifest). A manifest alone does not make a
	// set: the digest kept apart does.
	err = filepath.WalkDir(root, func(path string, _ fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		return syncPath(path)
	})
	if err != nil {
		return "", err
	}
	name = filepath.Join(root, "manifest.json")
	if err = os.WriteFile(name, raw, 0600); err == nil {
		for _, path := range []string{name, root, parent} {
			if err = syncPath(path); err != nil {
				break
			}
		}
	}
	if err != nil {
		if removeErr := os.Remove(name); removeErr != nil && !os.IsNotExist(removeErr) {
			manifestLeft = true
			return "", fmt.Errorf("%w (and the manifest of the failed set is still there: %v)", err, removeErr)
		}
		return "", err
	}
	return sum(raw), nil
}

// Verify rejects substitutions, missing and extra files, and, given the
// inventory of the restored database, anything in which that database is
// not the sealed one.
func Verify(ctx context.Context, root, digest string, restored *Inventory) error {
	_, err := verify(ctx, root, digest, restored)
	return err
}

// Roles returns what the set says of the roles a cluster must have before
// the dump is restored into it, and only after the set has been verified
// against the trusted digest: roles made from a manifest nobody checked
// are whatever the one who changed it wanted.
//
// The grants of server parameters come with them: they are of the cluster
// as the roles are, and no dump carries them. They come in the order in
// which they can be made again: a grant comes after the one that let its
// grantor give it (RECOVERY.md, "P1-004C" step 5).
func Roles(ctx context.Context, root, digest string) ([]string, error) {
	inv, err := verify(ctx, root, digest, nil)
	lines := slices.Clone(inv.Catalog["roles"])
	var parameters []string
	for _, line := range inv.Catalog["privileges"] {
		if strings.HasPrefix(line, "parameter ") {
			parameters = append(parameters, line)
		}
	}
	return append(lines, inGrantOrder(parameters)...), err
}

// roleName is a name of a role as PostgreSQL writes it without quotes
// (quote_ident leaves it as it is): no space, no separator of a line of the
// inventory. Inventory.valid refuses a role whose name is another (5th
// review M13, B-M2), so a line names its roles in one way only.
const roleName = `[a-z_][a-z0-9_]*`

var parameterGrant = regexp.MustCompile(`^parameter ([a-z0-9_.$]+): (SET|ALTER SYSTEM) to (` + roleName + `|PUBLIC) by (` + roleName + `) grantable=([tf])$`)

// inGrantOrder orders lines of parameter grants so that a grant made by a
// role that holds the grant option comes after the line that gives it that
// option. PostgreSQL records a grant a superuser makes as made by the owner
// of the parameter (the bootstrap superuser): the delegated one is made
// again by taking the role of its grantor, which must hold the option by
// then. Lines that cannot be ordered (a cycle, a line of another form) keep
// their place after the others.
func inGrantOrder(lines []string) []string {
	type grant struct {
		line, privilege, grantee, grantor string
		option                            bool
	}
	var pending []grant
	var rest []string
	holds := map[string]bool{} // privilege and grantee of a grant option still to be given
	for _, line := range lines {
		m := parameterGrant.FindStringSubmatch(line)
		if m == nil {
			rest = append(rest, line)
			continue
		}
		g := grant{line: line, privilege: m[1] + "\x00" + m[2], grantee: m[3], grantor: m[4], option: m[5] == "t"}
		pending = append(pending, g)
		if g.option {
			holds[g.privilege+"\x00"+g.grantee] = true
		}
	}
	var ordered []string
	for progress := true; progress && len(pending) > 0; {
		progress = false
		var later []grant
		for _, g := range pending {
			if holds[g.privilege+"\x00"+g.grantor] && g.grantor != g.grantee {
				later = append(later, g)
				continue
			}
			ordered = append(ordered, g.line)
			if g.option {
				delete(holds, g.privilege+"\x00"+g.grantee)
			}
			progress = true
		}
		pending = later
	}
	for _, g := range pending {
		ordered = append(ordered, g.line)
	}
	return append(ordered, rest...)
}

func verify(ctx context.Context, root, digest string, restored *Inventory) (Inventory, error) {
	var m manifest
	digest = strings.ToLower(strings.TrimSpace(digest))
	if !publicName.MatchString(digest + ".pub") {
		return Inventory{}, invalid("the trusted digest is not 64 hexadecimal digits")
	}
	root, err := filepath.Abs(root)
	if err != nil {
		return Inventory{}, err
	}
	info, err := os.Lstat(root)
	if err != nil || !info.IsDir() {
		return Inventory{}, invalid("%s is not a directory", root)
	}
	if mode := info.Mode().Perm(); mode&0077 != 0 {
		return Inventory{}, invalid("the directory is open to others (mode %04o, need 0700)", mode)
	}
	name := filepath.Join(root, "manifest.json")
	info, err = os.Lstat(name)
	if err != nil || !info.Mode().IsRegular() {
		return Inventory{}, invalid("there is no manifest: the set is incomplete")
	}
	raw, err := os.ReadFile(name)
	if err != nil {
		return Inventory{}, err
	}
	if digest != sum(raw) {
		return Inventory{}, invalid("the manifest is not the one of the trusted digest")
	}
	if json.Unmarshal(raw, &m) != nil || m.Format != manifestFormat || len(m.Files) == 0 {
		return Inventory{}, invalid("the manifest is of another format (this binary reads format %d only: seal the installation again with it)", manifestFormat)
	}
	// What Create refuses to seal is refused in a set as well: backup roles
	// gives nothing of it.
	if err = m.Inventory.valid(); err != nil {
		return Inventory{}, err
	}
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if d.Type()&os.ModeSymlink != 0 {
			return invalid("%s is a symbolic link", displayPath(rel))
		}
		if err = foreign(rel, d.IsDir()); err != nil {
			return err
		}
		if d.IsDir() || path == name {
			return nil
		}
		want, listed := m.Files[rel]
		if !listed {
			return invalid("%s is not in the manifest", displayPath(rel))
		}
		got, err := fileDigest(path, io.Discard)
		if err != nil {
			return err
		}
		if got != want {
			return invalid("%s is not the file that was sealed", displayPath(rel))
		}
		delete(m.Files, rel)
		return nil
	})
	if err != nil {
		return Inventory{}, err
	}
	for rel := range m.Files {
		return Inventory{}, invalid("%d sealed files are missing, among them %s", len(m.Files), displayPath(rel))
	}
	if restored != nil {
		if err = restored.valid(); err != nil {
			return Inventory{}, err
		}
		if d := m.Inventory.differences(*restored); len(d) != 0 {
			return Inventory{}, invalid("the database is not the one that was sealed:\n  %s", strings.Join(d, "\n  "))
		}
	}
	if err = check(ctx, root, m.Inventory); err != nil {
		return Inventory{}, err
	}
	return m.Inventory, nil
}

func check(ctx context.Context, root string, inv Inventory) error {
	f, err := os.Open(filepath.Join(root, "database.dump"))
	if err != nil {
		return err
	}
	defer f.Close()
	var magic [5]byte
	if _, err = io.ReadFull(f, magic[:]); err != nil || string(magic[:]) != "PGDMP" {
		return invalid("database.dump is not a pg_dump custom archive")
	}
	g, err := gitexec.Find()
	if err != nil {
		return err
	}
	// fsck reads every object. The default limit is for one small command.
	g.Timeout = 10 * time.Minute
	// Every repository the set holds, whether a signed revision names it or
	// not: one that no revision names yet (a first publication that failed
	// leaves one) is opened as it is once a revision is published to it.
	repos, err := repositories(root)
	if err != nil {
		return err
	}
	for _, rel := range repos {
		v := gitexec.View{GitDir: filepath.Join(root, rel)}
		if err = ownConfig(ctx, g, root, rel); err != nil {
			return err
		}
		// A replacement makes git read another object where one is
		// named: here, and in the store that is opened after a restore.
		replaced, err := runGit(g, ctx, v, nil, "for-each-ref", "--count=1", "refs/replace/")
		if err != nil {
			return gitRefusal(err, rel, "for-each-ref", " is not a repository git can read: check its configuration (git for-each-ref failed)")
		}
		if len(replaced) != 0 {
			return invalid("%s replaces objects by others (refs/replace): git would not read what the revisions name", displayPath(rel))
		}
		if _, err = runGit(g, ctx, v, nil, "fsck", "--strict", "--no-progress"); err != nil {
			return gitRefusal(err, rel, "fsck --strict", ": git fsck --strict failed")
		}
	}
	// By repository: the commits the signed revisions name, one a line.
	signed := map[string]string{}
	for _, r := range inv.Revisions {
		key := strings.TrimPrefix(r.KeyID, "sha256:") + ".pub"
		if !publicName.MatchString(key) || !r.Valid() {
			return invalid("revision %s is malformed", r.RevisionID)
		}
		raw, err := os.ReadFile(filepath.Join(root, "keys", key))
		if err != nil {
			return invalid("revision %s: the set has no public key %s", r.RevisionID, r.KeyID)
		}
		// readPublic ties the key to the id in the file name.
		k, err := readPublic(key, raw)
		if err != nil {
			return err
		}
		if !configspec.Verify(k, r.Record, r.Signature) {
			return invalid("revision %s: the signature is not of key %s", r.RevisionID, r.KeyID)
		}
		rel := filepath.Join("repos", r.TenantID, r.ScopeID+".git")
		v := gitexec.View{GitDir: filepath.Join(root, rel)}
		if !slices.Contains(repos, rel) {
			return invalid("revision %s: the set has no repository %s", r.RevisionID, rel)
		}
		data, err := runGit(g, ctx, v, nil, "cat-file", "blob", r.GitCommit+":"+configspec.ManifestPath)
		if err != nil {
			if reason := gitStopReason(err); reason != "" {
				return invalid("%s: git cat-file %s", displayPath(rel), reason)
			}
			return invalid("revision %s: commit %s is not in %s", r.RevisionID, r.GitCommit, rel)
		}
		if sha256.Sum256(data) != r.ManifestHash {
			return invalid("revision %s: the manifest of commit %s is not the signed one", r.RevisionID, r.GitCommit)
		}
		signed[rel] += r.GitCommit + "\n"
	}
	// fsck starts from the refs. A signed commit no ref reaches is checked
	// by none of the above but for its manifest: every tree and blob of
	// every signed commit and of its history must be in the set.
	for rel, commits := range signed {
		v := gitexec.View{GitDir: filepath.Join(root, rel)}
		if _, err = runGit(g, ctx, v, strings.NewReader(commits), "rev-list", "--quiet", "--objects", "--stdin"); err != nil {
			return gitRefusal(err, rel, "rev-list", " does not hold every object of the signed revisions: git rev-list failed")
		}
	}
	return nil
}

// manifestFormat is the format of the manifests this binary writes and the
// only one it reads. Format 3 writes the name of a role as quote_ident gives
// it, which is how the refusal of names that need quotes sees them; a
// format 2 manifest wrote the name as it is, which that refusal does not see
// (6th review M23, B-M1). No format 2 set was made outside this task's
// tests: it is refused, not read in a second way.
const manifestFormat = 3

// sealedConfig is every key the configuration of a repository of a set may
// have: what git init writes, on any system. Anything else is refused,
// whatever it does (5th review B-M1, N3): a remote or a promisor fetches
// what the set lacks, include.path and includeIf read a file outside the
// set (includeIf only once the repository is where its condition holds,
// which may be the directory it is restored to), extensions.worktreeConfig
// reads another file, and core.* settings beyond these run commands or
// read paths of the host (core.fsmonitor, core.sshCommand, core.hooksPath,
// core.attributesFile). A list of what is allowed does not need to know
// each of them.
var sealedConfig = map[string]bool{
	"core.repositoryformatversion": true,
	"core.filemode":                true,
	"core.bare":                    true,
	"core.ignorecase":              true,
	"core.precomposeunicode":       true,
	"core.symlinks":                true,
	"core.logallrefupdates":        true,
	"extensions.objectformat":      true,
	"extensions.refstorage":        true,
}

// ownConfig refuses a repository whose own configuration file has a key
// that is not in sealedConfig. The file is read as a file, includes not
// followed: what it says, not what the host it is read on adds to it.
//
// The refusal says no text of the key that git gives, not even its
// section: git gives a key cut at a NUL in a quoted subsection, with a
// password of a URL where the name would be, and no check of the form of
// a key tells such a key from one of the form section.name (6th review
// B-M2, 7th review B-M2, 8th review A1, B-M2, R5). Read only the names,
// outside any repository: git may follow includes at startup (B-L19).
func ownConfig(ctx context.Context, g gitexec.Git, root, rel string) error {
	out, err := runGit(g, ctx, gitexec.View{}, nil, "config", "--file", filepath.Join(root, rel, "config"), "--no-includes", "--name-only", "--list")
	if err != nil {
		return gitRefusal(err, rel, "config", " has no configuration git can read")
	}
	for _, key := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if key != "" && !sealedConfig[strings.ToLower(key)] {
			return invalid("%s has a git setting that no repository of a set may have (only what git init writes): from outside any repository, use git config --file /absolute/path/to/config --no-includes --name-only --list (RECOVERY.md step 3, do not share the output)", displayPath(rel))
		}
	}
	return nil
}

// repositories lists repos/<tenant>/<scope> of a set, each a directory
// (foreign has refused anything else at those places).
func repositories(root string) ([]string, error) {
	var rels []string
	tenants, err := os.ReadDir(filepath.Join(root, "repos"))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	for _, t := range tenants {
		rel := filepath.Join("repos", t.Name())
		if !t.IsDir() {
			return nil, invalid("%s is not a directory", displayPath(rel))
		}
		scopes, err := os.ReadDir(filepath.Join(root, rel))
		if err != nil {
			return nil, err
		}
		for _, s := range scopes {
			if !s.IsDir() {
				return nil, invalid("%s is a file where a repository directory belongs: git would read another directory", displayPath(filepath.Join(rel, s.Name())))
			}
			rels = append(rels, filepath.Join(rel, s.Name()))
		}
	}
	return rels, nil
}

func readPublic(name string, raw []byte) (ed25519.PublicKey, error) {
	block, _ := pem.Decode(raw)
	if block == nil || block.Type != "PUBLIC KEY" || len(block.Headers) != 0 || !bytes.Equal(raw, pem.EncodeToMemory(block)) {
		return nil, invalid("keys/%s is not one public key", name)
	}
	pub, err := x509.ParsePKIXPublicKey(block.Bytes)
	key, ok := pub.(ed25519.PublicKey)
	if err != nil || !ok || strings.TrimPrefix(configspec.KeyID(key), "sha256:")+".pub" != name {
		return nil, invalid("keys/%s is not the Ed25519 key of that id", name)
	}
	return key, nil
}
