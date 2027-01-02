package configsync

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/heracles-jo/ai-engineering-os/internal/configspec"
	"github.com/heracles-jo/ai-engineering-os/internal/gitexec"
)

// repo is the Worker's copy of what it was sent for one scope: a bare
// repository that holds the packs of the revisions it needs. Nothing is
// ever checked out of it; files are read from it object by object.
type repo struct {
	git gitexec.Git
	dir string
}

// refusal is a revision the Worker will not apply, by the rule it breaks.
// It is the Worker's own judgement of what it was sent.
type refusal struct{ rule string }

func (r *refusal) Error() string { return "configsync: the revision breaks " + r.rule }

func refuse(rule string) error { return &refusal{rule: rule} }

// ruleOf returns the rule a refusal names, "" when err is none.
func ruleOf(err error) string {
	var r *refusal
	if errors.As(err, &r) {
		return r.rule
	}
	return ""
}

func (r repo) view() gitexec.View { return gitexec.View{GitDir: r.dir} }

// saidNo reports whether err is a git that ran to its end and ended with a
// status that is not success. That is not by itself git's answer to what
// it was asked: git ends with 128 for an object it does not have and for a
// fault of this PC alike (a directory it cannot read, an index it cannot
// parse: git help cat-file, rev-list and index-pack promise no status that
// tells them apart). So no verdict on a revision or a pack, and no refusal
// that is remembered (refusalRetry), is read from it alone (Codex R5-M4):
// what is missing is read from what git writes (absent, whole: "missing",
// "?<id>") and confirmed by what the repository holds (unheld); a pack
// git does not take is one it does not take in a new repository either
// (ingest).
//
// Any other failure says nothing at all of what git was asked about: git
// could not be started, was killed, the caller gave up, or git ended well
// and what it wrote could not be read to its end within the time gitexec
// gives it (exec.ErrWaitDelay, on a machine that is busy). It is an error
// of the look, which the ordinary retry takes up (Codex R4-M9).
func saidNo(ctx context.Context, err error) bool {
	var failed *gitexec.Error
	var exit *exec.ExitError
	return ctx.Err() == nil && errors.As(err, &failed) && errors.As(failed.Err, &exit) && exit.ExitCode() > 0
}

// there says whether there is a repository. One that cannot be looked at is an
// error, and never none.
func (r repo) there() (bool, error) {
	switch _, err := os.Stat(filepath.Join(r.dir, "HEAD")); {
	case err == nil:
		return true, nil
	case errors.Is(err, fs.ErrNotExist):
		return false, nil
	default:
		return false, fmt.Errorf("configsync: look at the repository: %w", err)
	}
}

// create makes the repository, which is not there.
func (r repo) create(ctx context.Context) error {
	tmp, err := os.MkdirTemp(filepath.Dir(r.dir), ".new-")
	if err != nil {
		return fmt.Errorf("configsync: create the repository: %w", err)
	}
	defer os.RemoveAll(tmp)
	if _, err := r.git.Run(ctx, gitexec.View{}, nil, "init", "--bare", "--quiet", tmp); err != nil {
		return err
	}
	if err := os.Rename(tmp, r.dir); err != nil {
		return fmt.Errorf("configsync: create the repository: %w", err)
	}
	return nil
}

// has reports whether the repository holds the object id: false when git
// said it does not (saidNo), an error when git could not be heard.
func (r repo) has(ctx context.Context, id string) (bool, error) {
	_, err := r.git.Run(ctx, r.view(), nil, "cat-file", "-e", id)
	switch {
	case err == nil:
		return true, nil
	case saidNo(ctx, err):
		return false, nil
	}
	return false, err
}

// ingest puts a pack into the repository and returns the name git gave
// it. The pack is read here first: what it may ask of git is limited
// before git sees it.
func (r repo) ingest(ctx context.Context, pack []byte) (string, error) {
	if rule := configspec.InspectPack(bufio.NewReader(bytes.NewReader(pack))); rule != "" {
		return "", refuse("pack." + strings.TrimPrefix(rule, "bundle."))
	}
	out, err := r.git.Run(ctx, r.view(), bytes.NewReader(pack), "index-pack", "--stdin", "--fsck-objects")
	if saidNo(ctx, err) && badBytes(err) {
		// git did not take it. That is its judgement of the pack only if
		// git said the bytes are bad (badBytes: any other failure, named
		// or not, is no evidence against them; a disk too full for the
		// pack has room for the probes below), if the repository
		// can be written, and if the same git does not take the same bytes
		// in a repository of nothing else either: what failed here may be
		// of this repository (Codex R5-M4). (A git that was killed, or
		// could not be heard, is no answer: saidNo.)
		if probeErr := r.writable(); probeErr != nil {
			return "", fmt.Errorf("configsync: the Worker's repository cannot be written: %w", probeErr)
		}
		if elsewhere := r.takenElsewhere(ctx, pack); elsewhere != nil {
			return "", errors.Join(err, elsewhere)
		}
		return "", refuse("pack.invalid")
	}
	if err != nil {
		return "", err
	}
	// "pack\t<name>" or "keep\t<name>".
	_, name, _ := strings.Cut(strings.TrimSpace(string(out)), "\t")
	if !gitexec.IsObjectID(name) {
		return "", errors.New("configsync: git did not name the pack it stored")
	}
	return name, nil
}

// takenElsewhere is nil when git does not take pack in a new, empty
// repository beside this one either: then the pack is what git refuses.
// It is an error when git takes it there (what failed is of this
// repository), or when that cannot be found out.
func (r repo) takenElsewhere(ctx context.Context, pack []byte) error {
	tmp, err := os.MkdirTemp(filepath.Dir(r.dir), ".check-")
	if err != nil {
		return fmt.Errorf("configsync: check a pack git did not take: %w", err)
	}
	defer os.RemoveAll(tmp)
	if _, err := r.git.Run(ctx, gitexec.View{}, nil, "init", "--bare", "--quiet", tmp); err != nil {
		return err
	}
	_, err = r.git.Run(ctx, gitexec.View{GitDir: tmp}, bytes.NewReader(pack), "index-pack", "--stdin", "--fsck-objects")
	switch {
	case err == nil:
		return errors.New("configsync: git took the pack in a new repository and not in the Worker's: the fault is of the Worker's repository, not of the revision")
	case saidNo(ctx, err) && badBytes(err):
		return nil
	}
	return err
}

// badBytes reports whether git, ending with a status that is not
// success, said that the bytes it received are bad: only then is its
// failure a judgement of the pack (Codex rounds 6 and 7, R5-M4). A line
// of what git wrote must be, whole, one of git index-pack's own
// diagnostics in the form git dies with ("fatal: " and the message's
// fixed words, in the C locale gitexec sets): words of a message inside
// a path git quotes, or on a line of another kind, are no diagnostic.
//
// Kept are the diagnostics that index-pack gives about the bytes it
// was given (builtin/index-pack.c of git 2.56.1; each message also
// checked in the installed binary): those of its first pass over its
// input (fill and use, parse_pack_header, unpack_raw_entry and
// unpack_entry_data, and the trailer check of parse_pack_objects), and
// those of its second pass that come after the data was read again from
// the pack it wrote and inflated with its zlib checksum (Adler-32)
// verified (unpack_data dies unless the stream ends whole and as long as
// before): a delta that does not apply, the fsck of objects, unresolved
// deltas. What that reading again says when it fails is not kept, for
// it may be of this PC's file and not of the bytes: "premature end of
// pack file" (pread found less), "serious inflate inconsistency" (the
// bytes read again did not inflate as before); "cannot pread pack file"
// names its reason (faultOfThisPC or none: an error of the look). Nor
// are messages about the repository's own objects ("SHA1 COLLISION"),
// the platform ("off_t", "object size too large for this platform") or
// a file given as input ("junk at the end": the input here is a pipe).
//
// Anything else (a fault of this PC, whether git names it or not, a
// message of another git, none at all) is no evidence against the pack:
// an error of the look, which the ordinary retry takes up, and never a
// refusal that is remembered. A line that names a fault of this PC
// vetoes it as well (faultOfThisPC).
func badBytes(err error) bool {
	var failed *gitexec.Error
	if !errors.As(err, &failed) || faultOfThisPC(err) {
		return false
	}
	for _, line := range strings.Split(failed.Stderr, "\n") {
		if receivedBad.MatchString(strings.TrimRight(line, "\r")) {
			return true
		}
	}
	return false
}

// receivedBad is a whole line of git index-pack's diagnostics about the
// bytes on its input (badBytes).
var receivedBad = regexp.MustCompile(`^fatal: (` +
	`early EOF` +
	`|used more bytes than were available` +
	`|pack signature mismatch` +
	`|pack version [0-9]+ unsupported` +
	`|pack is corrupted \(SHA1 mismatch\)` +
	`|pack has bad object at offset [0-9]+: (` +
	`inflate returned -?[0-9]+` +
	`|offset value overflow for delta base object` +
	`|delta base offset is out of bound` +
	`|unknown object type -?[0-9]+` +
	`|failed to apply delta)` +
	`|pack has [0-9]+ unresolved deltas?` +
	`|fsck error in packed object` +
	`|invalid blob object [0-9a-f]+` +
	`|invalid (commit|tree|tag)` +
	`|Not all child objects of [0-9a-f]+ are reachable)$`)

// faultOfThisPC reports whether git, ending with a status that is not
// success, said that a call to the system failed for a reason of this PC
// (pre-review S7-ENOSPC). git says so on the line it dies with: it ends
// with the system's reason (die_errno: "fatal: write error: No space left
// on device", "fatal: Unable to create temporary file '...': Read-only
// file system"), in the C locale. It vetoes badBytes: a line that names
// such a reason is not taken as git's judgement of the bytes.
func faultOfThisPC(err error) bool {
	var failed *gitexec.Error
	if !errors.As(err, &failed) {
		return false
	}
	said := strings.ToLower(failed.Stderr)
	for _, reason := range []string{
		"no space left on device", // ENOSPC
		"disk quota exceeded",     // EDQUOT (glibc)
		"disc quota exceeded",     // EDQUOT (BSD, macOS)
		"read-only file system",   // EROFS
		"input/output error",      // EIO
		"permission denied",       // EACCES
		"operation not permitted", // EPERM
		"cannot allocate memory",  // ENOMEM
		"out of memory",           // git's own allocation failure
		"too many open files",     // EMFILE, ENFILE ("... in system")
		"file too large",          // EFBIG
	} {
		if strings.Contains(said, reason) {
			return true
		}
	}
	return false
}

// absent reports whether the repository does not hold the object id, as
// git writes it (cat-file --batch-check: "<id> missing") and as the
// repository confirms it (unheld). Whatever else (git failed, or said
// missing of an object the repository holds) is an error: no verdict.
// When the object is held, kind is its type.
func (r repo) absent(ctx context.Context, id string) (missing bool, kind string, err error) {
	if !gitexec.IsObjectID(id) {
		return false, "", errors.New("configsync: not an object id")
	}
	out, err := r.git.Run(ctx, r.view(), strings.NewReader(id+"\n"), "cat-file", "--batch-check")
	if err != nil {
		return false, "", err
	}
	fields := strings.Fields(string(out))
	switch {
	case len(fields) == 2 && fields[0] == id && fields[1] == "missing":
		if err := r.unheld(ctx, id); err != nil {
			return false, "", err
		}
		return true, "", nil
	case len(fields) == 3 && fields[0] == id:
		return false, fields[1], nil
	}
	return false, "", errors.New("configsync: git answered out of form")
}

// unheld is nil when the repository holds none of ids: no index of a pack
// lists one, and none is a loose object. It is read from the files
// themselves, apart from what git said of the objects. Where a pack's
// index or the directory cannot be read, or one of ids is held, it is an
// error: git said "missing" of what it could not read (an unreadable
// pack directory and a damaged index are both "missing" to cat-file and
// rev-list, with exit status 0).
func (r repo) unheld(ctx context.Context, ids ...string) error {
	held := func(id string) error {
		return fmt.Errorf("configsync: git said the object %s is missing, and the repository holds it: the repository cannot be read whole", id)
	}
	objects := filepath.Join(r.dir, "objects")
	for _, id := range ids {
		if !gitexec.IsObjectID(id) {
			return errors.New("configsync: not an object id")
		}
		switch _, err := os.Lstat(filepath.Join(objects, id[:2], id[2:])); {
		case err == nil:
			return held(id)
		case !errors.Is(err, os.ErrNotExist):
			return fmt.Errorf("configsync: read the repository: %w", err)
		}
	}
	entries, err := os.ReadDir(filepath.Join(objects, "pack"))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("configsync: read the repository: %w", err)
	}
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".idx") {
			continue
		}
		in, err := r.indexed(ctx, filepath.Join(objects, "pack", e.Name()))
		if err != nil {
			return err
		}
		for _, id := range ids {
			if in[id] {
				return held(id)
			}
		}
	}
	return nil
}

// indexed returns the objects the pack index at path lists.
func (r repo) indexed(ctx context.Context, path string) (map[string]bool, error) {
	idx, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("configsync: read the index of a pack: %w", err)
	}
	defer idx.Close()
	listing, err := r.git.Run(ctx, r.view(), idx, "show-index")
	if err != nil {
		return nil, err
	}
	in := map[string]bool{}
	for _, line := range strings.Split(string(listing), "\n") {
		// "<offset> <object id> (<crc>)"
		if fields := strings.Fields(line); len(fields) >= 2 {
			in[fields[1]] = true
		}
	}
	return in, nil
}

// missingOf returns the objects of commit that the repository does not
// hold, as git writes them (rev-list --missing=print: "?<id>") and as the
// repository confirms (unheld), and the other objects git listed. A git
// that failed, or "missing" of an object that is held, is an error.
func (r repo) missingOf(ctx context.Context, commit string) (missing, listed []string, err error) {
	out, err := r.git.Run(ctx, r.view(), nil, "rev-list", "--objects", "--no-walk", "--missing=print", commit)
	if err != nil {
		return nil, nil, err
	}
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		// "?<object id>", "<object id>" or "<object id> <path>"
		id, _, _ := strings.Cut(line, " ")
		if gone, ok := strings.CutPrefix(id, "?"); ok {
			missing = append(missing, gone)
		} else if id != "" {
			listed = append(listed, id)
		}
	}
	if len(missing) > 0 {
		if err := r.unheld(ctx, missing...); err != nil {
			return nil, nil, err
		}
	}
	return missing, listed, nil
}

// writable reports whether a pack could be written to the repository now.
func (r repo) writable() error {
	f, err := os.CreateTemp(filepath.Join(r.dir, "objects", "pack"), ".probe-")
	if err != nil {
		return err
	}
	_, err = f.Write(make([]byte, 4096))
	if err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if removeErr := os.Remove(f.Name()); err == nil {
		err = removeErr
	}
	return err
}

// whole reports whether the pack named name holds all of commit by
// itself: the commit, its trees and its files. A revision is sent whole.
// A pack that leaves out what the Worker already has would be accepted by
// git, and the revision would be lost in part when the older packs go.
func (r repo) whole(ctx context.Context, commit, name string) (bool, error) {
	if !gitexec.IsObjectID(commit) || !gitexec.IsObjectID(name) {
		return false, nil
	}
	path := filepath.Join(r.dir, "objects", "pack", "pack-"+name+".idx")
	if _, err := os.Lstat(path); errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	in, err := r.indexed(ctx, path)
	if err != nil {
		return false, err
	}
	if !in[commit] {
		return false, nil
	}
	missing, listed, err := r.missingOf(ctx, commit)
	if err != nil {
		return false, err
	}
	if len(missing) > 0 {
		return false, nil // a tree or a file of it is in no pack at all
	}
	for _, id := range listed {
		if !in[id] {
			return false, nil
		}
	}
	return true, nil
}

// keepOnly removes every pack but the named ones. A pack holds one
// revision whole, so the packs of the revisions in use are all the
// repository needs.
func (r repo) keepOnly(names ...string) {
	dir := filepath.Join(r.dir, "objects", "pack")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	keep := map[string]bool{}
	for _, n := range names {
		if n != "" {
			keep["pack-"+n] = true
		}
	}
	for _, e := range entries {
		stem, _, _ := strings.Cut(e.Name(), ".")
		if strings.HasPrefix(stem, "pack-") && !keep[stem] {
			_ = os.Remove(filepath.Join(dir, e.Name()))
		}
	}
}

// file is one file of a revision.
type file struct {
	blob   string
	sha256 string
}

// files reads the commit and returns what it holds, by path, the
// manifest's own entry left out. Everything a Worker requires of a
// revision's content is checked here (ADR-015, decision 4): the tree holds
// plain files only, under names the rules allow, and the manifest, whose
// hash the Control Plane signed, describes them exactly.
func (r repo) files(ctx context.Context, commit string, manifestHash [32]byte, policyVersion string) (map[string]file, error) {
	missing, kind, err := r.absent(ctx, commit)
	switch {
	case err != nil:
		return nil, err
	case missing:
		return nil, refuse("revision.missing")
	case kind != "commit":
		return nil, refuse("revision.not_a_commit")
	}
	if policyVersion != configspec.PolicyVersion {
		return nil, refuse("policy.unknown_version")
	}
	listing, err := r.git.Run(ctx, r.view(), nil, "ls-tree", "-r", "-z", "-l", commit)
	if errors.Is(err, gitexec.ErrOutputLimit) {
		return nil, refuse("tree.too_many_files")
	}
	if saidNo(ctx, err) {
		// The commit is there (absent): its tree, or a tree under it, is
		// missing, or what failed is of this PC. Only the former, as
		// rev-list writes it and the repository confirms it, is a verdict.
		if missing, _, lerr := r.missingOf(ctx, commit); lerr != nil || len(missing) == 0 {
			return nil, errors.Join(err, lerr)
		}
		return nil, refuse("revision.missing")
	}
	if err != nil {
		return nil, err
	}
	out := map[string]file{}
	var paths []string
	var manifestBlob string
	var total int64
	for _, item := range bytes.Split(bytes.TrimSuffix(listing, []byte{0}), []byte{0}) {
		if len(item) == 0 {
			continue
		}
		meta, path, found := strings.Cut(string(item), "\t")
		fields := strings.Fields(meta)
		if !found || len(fields) != 4 {
			return nil, refuse("tree.invalid")
		}
		// A link, a submodule or an executable: nothing but a plain
		// file is ever written to the directory.
		if fields[0] != "100644" || fields[1] != "blob" || !gitexec.IsObjectID(fields[2]) {
			return nil, refuse("tree.mode")
		}
		size, err := strconv.ParseInt(fields[3], 10, 64)
		if err != nil || size < 0 {
			return nil, refuse("tree.invalid")
		}
		if size > configspec.MaxFileBytes {
			return nil, refuse("file.too_large")
		}
		if total += size; total > configspec.MaxTotalBytes {
			return nil, refuse("tree.too_large")
		}
		if path == configspec.ManifestPath {
			manifestBlob = fields[2]
			continue
		}
		if rule := configspec.CheckPath(path); rule != "" {
			return nil, refuse(rule)
		}
		if len(out) >= configspec.MaxFiles {
			return nil, refuse("tree.too_many_files")
		}
		if _, twice := out[path]; twice {
			return nil, refuse("tree.invalid")
		}
		out[path] = file{blob: fields[2]}
		paths = append(paths, path)
	}
	sort.Strings(paths)
	if len(configspec.CaseConflicts(append([]string(nil), paths...))) > 0 {
		return nil, refuse("path.case_conflict")
	}
	if manifestBlob == "" {
		return nil, refuse("manifest.missing")
	}
	ids := []string{manifestBlob}
	for _, path := range paths {
		ids = append(ids, out[path].blob)
	}
	contents, err := r.blobs(ctx, ids)
	if err != nil {
		return nil, err
	}
	raw := contents[manifestBlob]
	if sha256.Sum256(raw) != manifestHash {
		return nil, refuse("manifest.not_the_signed_one")
	}
	m, ok := configspec.ParseManifest(raw)
	if !ok || m.SchemaVersion != configspec.ManifestSchema || m.PolicyVersion != policyVersion {
		return nil, refuse("manifest.invalid")
	}
	if len(m.Entries) != len(out) {
		return nil, refuse("manifest.entries")
	}
	seen := map[string]bool{}
	for _, e := range m.Entries {
		f, known := out[e.Path]
		if !known || seen[e.Path] || e.Type != configspec.EntryTypeFile || e.Mode != configspec.EntryModeFile {
			return nil, refuse("manifest.entries")
		}
		seen[e.Path] = true
		sum := sha256.Sum256(contents[f.blob])
		if hex.EncodeToString(sum[:]) != e.SHA256 {
			return nil, refuse("manifest.hash_mismatch")
		}
		f.sha256 = e.SHA256
		out[e.Path] = f
	}
	return out, nil
}

// blobs returns the content of each blob, by id. An id that is not a
// blob of the repository is an error: the caller asks only for what a tree
// it read names.
func (r repo) blobs(ctx context.Context, ids []string) (map[string][]byte, error) {
	out := make(map[string][]byte, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	var ask bytes.Buffer
	for _, id := range ids {
		if !gitexec.IsObjectID(id) {
			return nil, errors.New("configsync: not an object id")
		}
		ask.WriteString(id + "\n")
	}
	answer, err := r.git.Run(ctx, r.view(), &ask, "cat-file", "--batch")
	if err != nil {
		return nil, err
	}
	for _, id := range ids {
		head, rest, found := bytes.Cut(answer, []byte{'\n'})
		fields := strings.Fields(string(head))
		if !found || len(fields) != 3 || fields[0] != id || fields[1] != "blob" {
			return nil, errors.New("configsync: an object is not the file the tree said")
		}
		size, err := strconv.Atoi(fields[2])
		if err != nil || size < 0 || size >= len(rest) || rest[size] != '\n' {
			return nil, errors.New("configsync: git answered out of form")
		}
		out[id] = rest[:size]
		answer = rest[size+1:]
	}
	return out, nil
}
