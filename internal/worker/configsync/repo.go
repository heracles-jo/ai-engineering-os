package configsync

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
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

// saidNo reports whether err is git's own answer to what it was asked: git
// ran to its end and ended with a status that says no (an object it does
// not have, a pack it does not take). Only that may become a verdict on a
// revision or a pack, and a refusal that is remembered (refusalRetry).
//
// Any other failure says nothing of what git was asked about: git could
// not be started, was killed, the caller gave up, or git ended well and
// what it wrote could not be read to its end within the time gitexec gives
// it (exec.ErrWaitDelay, on a machine that is busy). It is an error of the
// look, which the ordinary retry takes up (Codex R4-M9). Every place of
// this package that reads a judgement out of a failed git command asks
// here (has, ingest, whole, files).
func saidNo(ctx context.Context, err error) bool {
	var failed *gitexec.Error
	var exit *exec.ExitError
	return ctx.Err() == nil && errors.As(err, &failed) && errors.As(failed.Err, &exit) && exit.ExitCode() > 0
}

// ensure creates the repository when it is not there.
func (r repo) ensure(ctx context.Context) error {
	if _, err := os.Stat(filepath.Join(r.dir, "HEAD")); err == nil {
		return nil
	}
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
	if saidNo(ctx, err) {
		// git said no. That is its judgement of the pack only if the
		// repository can be written: a full or read-only disk fails the
		// same way and says nothing about the pack. (A git that was
		// killed, or could not be heard, is no answer: saidNo.)
		if probeErr := r.writable(); probeErr != nil {
			return "", fmt.Errorf("configsync: the Worker's repository cannot be written: %w", probeErr)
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
	idx, err := os.Open(filepath.Join(r.dir, "objects", "pack", "pack-"+name+".idx"))
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("configsync: read the index of a pack: %w", err)
	}
	defer idx.Close()
	listing, err := r.git.Run(ctx, r.view(), idx, "show-index")
	if err != nil {
		return false, err
	}
	in := map[string]bool{}
	for _, line := range strings.Split(string(listing), "\n") {
		// "<offset> <object id> (<crc>)"
		if fields := strings.Fields(line); len(fields) >= 2 {
			in[fields[1]] = true
		}
	}
	if !in[commit] {
		return false, nil
	}
	objects, err := r.git.Run(ctx, r.view(), nil, "rev-list", "--objects", "--no-walk", commit)
	if saidNo(ctx, err) {
		return false, nil // a tree of it is in no pack at all
	}
	if err != nil {
		return false, err
	}
	for _, line := range strings.Split(strings.TrimSpace(string(objects)), "\n") {
		// "<object id>" or "<object id> <path>"
		if id, _, _ := strings.Cut(line, " "); !in[id] {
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
	kind, err := r.git.Run(ctx, r.view(), nil, "cat-file", "-t", commit)
	switch {
	case saidNo(ctx, err):
		return nil, refuse("revision.missing")
	case err != nil:
		return nil, err
	case strings.TrimSpace(string(kind)) != "commit":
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
