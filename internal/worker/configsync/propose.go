package configsync

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/heracles-jo/ai-engineering-os/internal/configspec"
	"github.com/heracles-jo/ai-engineering-os/internal/gitexec"
	"github.com/heracles-jo/ai-engineering-os/internal/keyfile"
)

// maxBundleBytes is the largest bundle the Control Plane takes (ADR-014).
const maxBundleBytes = 16 << 20

// Who a commit of a Worker says wrote it. It is the same on every PC:
// neither the name of the machine nor of its user, nor its time zone, is
// in a commit.
const committer = "aeos-worker <worker@aeos.invalid>"

// proposal is a commit the Worker built on the revision it follows, as
// the bundle the Control Plane takes.
type proposal struct {
	commit string
	bundle []byte
	at     int64 // the time the commit says it was made
}

// tree returns the files of a commit by path with the blob each is, the
// manifest left out.
func (r repo) tree(ctx context.Context, commit string) (map[string]string, error) {
	listing, err := r.git.Run(ctx, r.view(), nil, "ls-tree", "-r", "-z", commit)
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	for _, item := range splitNul(listing) {
		meta, path, found := cutTab(item)
		if fields := fieldsOf(meta); found && len(fields) == 3 && fields[1] == "blob" && path != configspec.ManifestPath {
			out[path] = fields[2]
		}
	}
	return out, nil
}

// merge joins what two sides made of base, line by line. clean is false
// when both changed the same lines: there is no merged content then.
func (r repo) merge(ctx context.Context, work string, mine, base, theirs []byte) (merged []byte, clean bool, err error) {
	tmp, err := os.MkdirTemp(work, ".merge-")
	if err != nil {
		return nil, false, fmt.Errorf("configsync: prepare a merge: %w", err)
	}
	defer os.RemoveAll(tmp)
	names := []string{"mine", "base", "theirs"}
	for i, data := range [][]byte{mine, base, theirs} {
		names[i] = filepath.Join(tmp, names[i])
		if err := os.WriteFile(names[i], data, 0o600); err != nil {
			return nil, false, fmt.Errorf("configsync: prepare a merge: %w", err)
		}
	}
	out, err := r.git.Run(ctx, r.view(), nil, "merge-file", "-p", names[0], names[1], names[2])
	var failed *gitexec.Error
	var exit *exec.ExitError
	if errors.As(err, &failed) && errors.As(failed.Err, &exit) && exit.ExitCode() > 0 && exit.ExitCode() < 128 {
		// git counts the places where both sides changed the same lines.
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return out, true, nil
}

// keep writes down content a merge is about to replace, by its SHA-256,
// so that undoing can put it back.
func keep(dir, sum string, data []byte) error {
	if err := keyfile.MakeDir(filepath.Join(dir, keptDir)); err != nil {
		return err
	}
	return keyfile.Replace(copyAt(dir, sum), data)
}

// errCopyUnread: a copy keep wrote down is there, and cannot be read or is
// not what was written.
var errCopyUnread = errors.New("configsync: the copy written down of a file changed here cannot be read, or is not what was written")

// keptContent returns content keep wrote down. It has three answers: the
// content; false, that none is written down, and only where nothing is there;
// and errCopyUnread, which is neither, for the copy may be the only one there
// is of an edit (Codex R14-H3).
func keptContent(dir, sum string) ([]byte, bool, error) {
	if len(sum) != 64 || strings.ContainsAny(sum, "/.\\") {
		return nil, false, nil
	}
	at := copyAt(dir, sum)
	if _, err := os.Lstat(at); errors.Is(err, fs.ErrNotExist) {
		return nil, false, nil
	}
	data, err := keyfile.Read(at)
	if err != nil {
		return nil, false, fmt.Errorf("%w: %w", errCopyUnread, err)
	}
	if sha256Hex(data) != sum {
		return nil, false, fmt.Errorf("%w: its checksum is another", errCopyUnread)
	}
	return data, true, nil
}

// copyAt is where keep writes the content sum down.
func copyAt(dir, sum string) string { return filepath.Join(dir, keptDir, sum) }

func dropKept(dir string) { _ = os.RemoveAll(filepath.Join(dir, keptDir)) }

// node is a directory of the tree to build.
type node struct {
	files map[string]string // name to blob id
	dirs  map[string]*node
	id    string
}

func (n *node) at(names []string) *node {
	for _, name := range names {
		if n.dirs == nil {
			n.dirs = map[string]*node{}
		}
		next := n.dirs[name]
		if next == nil {
			next = &node{}
			n.dirs[name] = next
		}
		n = next
	}
	return n
}

func (n *node) put(path, blob string) {
	names := strings.Split(path, "/")
	dir := n.at(names[:len(names)-1])
	if dir.files == nil {
		dir.files = map[string]string{}
	}
	dir.files[names[len(names)-1]] = blob
}

// levels returns the directories under n by depth, n itself first.
func (n *node) levels() [][]*node {
	out := [][]*node{{n}}
	for {
		var next []*node
		for _, dir := range out[len(out)-1] {
			names := make([]string, 0, len(dir.dirs))
			for name := range dir.dirs {
				names = append(names, name)
			}
			sort.Strings(names)
			for _, name := range names {
				next = append(next, dir.dirs[name])
			}
		}
		if len(next) == 0 {
			return out
		}
		out = append(out, next)
	}
}

// store writes contents as objects where view writes them, and returns
// the name git gave each, in their order. One command writes all of them
// into one pack (git fast-import): what it costs grows with the bytes,
// which a revision bounds (configspec.MaxTotalBytes), and hardly with the
// number of files. (With a command that writes each file as an object of
// its own, two thousand new files on a busy PC took longer than the
// deadline every git command has, at every look, and were never
// published.) The pack is kept as a pack whatever its size: the objects
// are sent as it holds them (propose).
//
// The names are read from what git wrote when it ended (its marks). A
// command that did not end, or ended without a name for every content,
// is an error: nothing is concluded from part of it.
func (r repo) store(ctx context.Context, view gitexec.View, work string, contents [][]byte) ([]string, error) {
	var stream bytes.Buffer
	for i, data := range contents {
		fmt.Fprintf(&stream, "blob\nmark :%d\ndata %d\n", i+1, len(data))
		stream.Write(data)
		stream.WriteByte('\n')
	}
	marks := filepath.Join(work, "marks")
	if _, err := r.git.Run(ctx, view, &stream, "-c", "fastimport.unpackLimit=0", "fast-import", "--quiet", "--export-marks="+marks); err != nil {
		r.dropCrashReports()
		return nil, err
	}
	listed, err := os.ReadFile(marks)
	if err != nil {
		return nil, fmt.Errorf("configsync: read what git wrote of the proposal: %w", err)
	}
	ids := make([]string, len(contents))
	named := 0
	for _, line := range strings.Split(strings.TrimSpace(string(listed)), "\n") {
		mark, id, found := strings.Cut(line, " ")
		n, err := strconv.Atoi(strings.TrimPrefix(mark, ":"))
		if !found || err != nil || !strings.HasPrefix(mark, ":") || n < 1 || n > len(ids) || ids[n-1] != "" || !gitexec.IsObjectID(id) {
			return nil, errors.New("configsync: git did not name the files of the proposal as it was asked to")
		}
		ids[n-1] = id
		named++
	}
	if named != len(ids) {
		return nil, errors.New("configsync: git did not write every file of the proposal")
	}
	return ids, nil
}

// dropCrashReports removes what a command that died (a full disk) left of
// itself in the repository, one report for every look: the repository
// holds nothing the Worker made, and the error says what was wrong. The
// repository's own directory is read, and only an ordinary file of the
// exact name git gives a report goes: fast_import_crash_ and the number of
// the process. (Asked of the path as a pattern, the reports of another
// directory were named and removed: Codex R11-H3.)
func (r repo) dropCrashReports() {
	entries, err := os.ReadDir(r.dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		pid, report := strings.CutPrefix(e.Name(), "fast_import_crash_")
		if report && pid != "" && strings.Trim(pid, "0123456789") == "" && e.Type().IsRegular() {
			_ = os.Remove(filepath.Join(r.dir, e.Name()))
		}
	}
}

// propose builds the commit that holds the revision l follows with the
// changes of lc made to it, on that revision's commit, and returns it as a
// bundle (ADR-016, decision 5). The objects are made in a directory of
// their own that is removed again, whatever comes of it: the Worker's
// repository holds what it was sent and nothing it made, and a proposal
// holds nothing but what this look read (every look builds its objects
// anew, in a directory that was empty). at is the time the commit says it
// was made, 0 for now: the same changes on the same revision at the same
// time are the same commit.
func (s *Syncer) propose(ctx context.Context, dir string, r repo, l ledger, lc local, at int64) (made proposal, err error) {
	out := filepath.Join(dir, outgoingDir)
	objects := filepath.Join(out, "objects")
	if err := os.RemoveAll(out); err != nil {
		return proposal{}, fmt.Errorf("configsync: prepare a proposal: %w", err)
	}
	defer os.RemoveAll(out)
	for _, d := range []string{out, objects} {
		if err := keyfile.MakeDir(d); err != nil {
			return proposal{}, err
		}
	}
	view := gitexec.View{GitDir: r.dir, Quarantine: objects}
	// named are the objects of the commit this look made: the content it
	// read, the directories of that, and the commit.
	var named []string

	// The files the commit holds: those of the revision, by the blobs it
	// has for them, with the changes made.
	blobOf := map[string]string{}
	if l.GitCommit != "" {
		if err := s.ensureApplied(ctx, ctx, r, l); err != nil {
			return proposal{}, err
		}
		base, err := r.tree(ctx, l.GitCommit)
		if err != nil {
			return proposal{}, err
		}
		for path := range l.Files {
			blob, known := base[path]
			if !known {
				return proposal{}, errors.New("configsync: the applied revision does not hold a file the record says it does")
			}
			blobOf[path] = blob
		}
	}
	sums := make(map[string]string, len(l.Files)+len(lc.changes))
	for path, sum := range l.Files {
		sums[path] = sum
	}
	var fresh []string // the paths whose content is new, in the order it is written
	for path, sum := range lc.changes {
		if sum == "" {
			delete(sums, path)
			delete(blobOf, path)
			continue
		}
		sums[path] = sum
		fresh = append(fresh, path)
	}
	sort.Strings(fresh)
	manifest, _ := configspec.BuildManifestOfSums(sums)

	// The new content, and the manifest of the whole.
	ids, err := r.store(ctx, view, out, append(contentsOf(lc, fresh), manifest))
	if err != nil {
		return proposal{}, err
	}
	named = append(named, ids...)
	for i, path := range fresh {
		blobOf[path] = ids[i]
	}
	root := &node{}
	for path, blob := range blobOf {
		root.put(path, blob)
	}
	root.put(configspec.ManifestPath, ids[len(fresh)])

	// The trees, the deepest first: a directory names the trees under it.
	levels := root.levels()
	for depth := len(levels) - 1; depth >= 0; depth-- {
		var input bytes.Buffer
		for i, dir := range levels[depth] {
			if i > 0 {
				input.WriteByte('\n')
			}
			for name, blob := range dir.files {
				fmt.Fprintf(&input, "100644 blob %s\t%s\n", blob, name)
			}
			for name, sub := range dir.dirs {
				fmt.Fprintf(&input, "040000 tree %s\t%s\n", sub.id, name)
			}
		}
		made, err := r.git.Run(ctx, view, &input, "mktree", "--batch")
		if err != nil {
			return proposal{}, err
		}
		trees := strings.Fields(string(made))
		if len(trees) != len(levels[depth]) {
			return proposal{}, errors.New("configsync: git did not write every directory of the proposal")
		}
		for i, dir := range levels[depth] {
			dir.id = trees[i]
		}
		named = append(named, trees...)
	}

	var commit bytes.Buffer
	fmt.Fprintf(&commit, "tree %s\n", root.id)
	if l.GitCommit != "" {
		fmt.Fprintf(&commit, "parent %s\n", l.GitCommit)
	}
	if at == 0 {
		at = s.firstTry(l.ScopeID).Unix()
	}
	fmt.Fprintf(&commit, "author %s %d +0000\ncommitter %s %d +0000\n\nconfiguration changed on a PC\n", committer, at, committer, at)
	wrote, err := r.git.Run(ctx, view, &commit, "hash-object", "-t", "commit", "-w", "--stdin")
	if err != nil {
		return proposal{}, err
	}
	id := strings.TrimSpace(string(wrote))
	if !gitexec.IsObjectID(id) {
		return proposal{}, errors.New("configsync: git did not name the commit it wrote")
	}
	named = append(named, id)

	// What is sent is what was written here, of what the commit names:
	// the Control Plane has the rest, which git did not write again or
	// which is in the Worker's repository as well (--local).
	pack, err := r.git.Run(ctx, view, strings.NewReader(strings.Join(named, "\n")+"\n"), "pack-objects", "--stdout", "-q", "--local")
	if err != nil {
		return proposal{}, err
	}
	var bundle bytes.Buffer
	bundle.WriteString("# v2 git bundle\n")
	if l.GitCommit != "" {
		bundle.WriteString("-" + l.GitCommit + " the revision it is made on\n")
	}
	bundle.WriteString(id + " refs/heads/main\n\n")
	bundle.Write(pack)
	if bundle.Len() > s.maxBundle {
		return proposal{}, refuse("publish.too_large")
	}
	return proposal{commit: id, bundle: bundle.Bytes(), at: at}, nil
}

func contentsOf(lc local, paths []string) [][]byte {
	out := make([][]byte, 0, len(paths)+1)
	for _, path := range paths {
		out = append(out, lc.content[path])
	}
	return out
}
