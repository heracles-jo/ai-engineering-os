package configsync

import (
	"bytes"
	"context"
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
	return keyfile.Replace(filepath.Join(dir, keptDir, sum), data)
}

// keptContent returns content keep wrote down, if it still is that.
func keptContent(dir, sum string) ([]byte, bool) {
	if len(sum) != 64 || strings.ContainsAny(sum, "/.\\") {
		return nil, false
	}
	data, err := keyfile.Read(filepath.Join(dir, keptDir, sum))
	if err != nil || sha256Hex(data) != sum {
		return nil, false
	}
	return data, true
}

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

// proposeGroup is how many files one git command is handed to write as
// objects. Every command has its own deadline (gitexec.Git.Timeout), so
// the time one may take does not grow with the number of files changed:
// with one command for all of them, a publication of two thousand new
// files on a busy PC met the deadline at every look, and was never made.
const proposeGroup = 256

// propose builds the commit that holds the revision l follows with the
// changes of lc made to it, on that revision's commit, and returns it as a
// bundle (ADR-016, decision 5). The objects are made in a directory of
// their own that is removed again: the Worker's repository holds what it
// was sent and nothing it made. at is the time the commit says it was
// made, 0 for now: the same changes on the same revision at the same time
// are the same commit.
//
// That directory stays in one case: a git command met its deadline. The
// objects written until then are whole (git gives an object its name
// when it is written out), and the next proposal of this process finds
// them there and does not write them again: looks that are each too slow
// to write everything end all the same. Nothing of an earlier look gets
// into a proposal by that: what is sent is the objects this look named,
// each by the name git gave the content this look read (sent). It is
// removed when a proposal is made, on any other error, and before the
// first proposal a process makes there.
func (s *Syncer) propose(ctx context.Context, dir string, r repo, l ledger, lc local, at int64) (made proposal, err error) {
	out := filepath.Join(dir, outgoingDir)
	objects, files := filepath.Join(out, "objects"), filepath.Join(out, "files")
	stale := out
	if s.outgoing[dir] {
		// The files handed to git by name are written anew by every
		// look.
		stale = files
	}
	if err := os.RemoveAll(stale); err != nil {
		return proposal{}, fmt.Errorf("configsync: prepare a proposal: %w", err)
	}
	defer func() {
		if errors.Is(err, context.DeadlineExceeded) {
			if s.outgoing == nil {
				s.outgoing = map[string]bool{}
			}
			s.outgoing[dir] = true
			os.RemoveAll(files)
			return
		}
		delete(s.outgoing, dir)
		os.RemoveAll(out)
	}()
	for _, d := range []string{out, objects, files} {
		if err := keyfile.MakeDir(d); err != nil {
			return proposal{}, err
		}
	}
	view := gitexec.View{GitDir: r.dir, Quarantine: objects}
	// sent are the objects this look named: the content it read, the
	// directories of that, and the commit.
	sent := map[string]bool{}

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

	// The new content, written once and handed to git by name, a group
	// of files to a command.
	contents := append(contentsOf(lc, fresh), manifest)
	ids := make([]string, 0, len(contents))
	for from := 0; from < len(contents); from += proposeGroup {
		var names bytes.Buffer
		group := contents[from:min(from+proposeGroup, len(contents))]
		for i, data := range group {
			name := filepath.Join(files, strconv.Itoa(from+i))
			if err := os.WriteFile(name, data, 0o600); err != nil {
				return proposal{}, fmt.Errorf("configsync: prepare a proposal: %w", err)
			}
			names.WriteString(name + "\n")
		}
		written, err := r.git.Run(ctx, view, &names, "hash-object", "-w", "--no-filters", "--stdin-paths")
		if err != nil {
			return proposal{}, err
		}
		wrote := strings.Fields(string(written))
		if len(wrote) != len(group) {
			return proposal{}, errors.New("configsync: git did not write every file of the proposal")
		}
		ids = append(ids, wrote...)
	}
	for _, id := range ids {
		sent[id] = true
	}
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
			sent[trees[i]] = true
		}
	}

	var commit bytes.Buffer
	fmt.Fprintf(&commit, "tree %s\n", root.id)
	if l.GitCommit != "" {
		fmt.Fprintf(&commit, "parent %s\n", l.GitCommit)
	}
	if at == 0 {
		at = s.now().UTC().Unix()
	}
	fmt.Fprintf(&commit, "author %s %d +0000\ncommitter %s %d +0000\n\nconfiguration changed on a PC\n", committer, at, committer, at)
	named, err := r.git.Run(ctx, view, &commit, "hash-object", "-t", "commit", "-w", "--stdin")
	if err != nil {
		return proposal{}, err
	}
	id := strings.TrimSpace(string(named))
	if !gitexec.IsObjectID(id) {
		return proposal{}, errors.New("configsync: git did not name the commit it wrote")
	}
	sent[id] = true

	// What was written, of what this look named, is what is sent: the
	// Control Plane has the rest. (An object an earlier look left here
	// and this one did not name is not sent.)
	var send bytes.Buffer
	fans, err := os.ReadDir(objects)
	if err != nil {
		return proposal{}, fmt.Errorf("configsync: read the proposal: %w", err)
	}
	for _, fan := range fans {
		if !fan.IsDir() || len(fan.Name()) != 2 {
			continue
		}
		loose, err := os.ReadDir(filepath.Join(objects, fan.Name()))
		if err != nil {
			return proposal{}, fmt.Errorf("configsync: read the proposal: %w", err)
		}
		for _, o := range loose {
			if object := fan.Name() + o.Name(); sent[object] {
				send.WriteString(object + "\n")
			}
		}
	}
	pack, err := r.git.Run(ctx, view, &send, "pack-objects", "--stdout", "-q")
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
