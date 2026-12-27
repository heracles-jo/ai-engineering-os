package configsync

import (
	"go/ast"
	"go/types"
	"maps"
	"slices"
	"strings"
	"testing"
)

// rawLooks are the calls that tell what stands at a name, or what a file is:
// what a stamp is taken from, and what says that a file is gone.
var rawLooks = func() map[string]bool {
	out := map[string]bool{}
	for of, names := range map[string]string{
		"(*os.Root).":            "Lstat Stat Open OpenFile OpenRoot ReadFile Readlink FS",
		"(*os.File).":            "Stat ReadDir Readdir Readdirnames",
		"(io/fs.DirEntry).":      "Info",
		"(io/fs.FileInfo).":      "Sys",
		"io/fs.":                 "Stat ReadDir ReadFile WalkDir Glob",
		"os.":                    "Lstat Stat Open OpenFile OpenRoot OpenInRoot ReadDir ReadFile Readlink DirFS",
		"path/filepath.":         "Walk WalkDir Glob EvalSymlinks",
		"golang.org/x/sys/unix.": "Stat Lstat Fstat Fstatat Open Openat Readlink Readlinkat Getdents ReadDirent Getattrlist Getattrlistat Statx",
		"syscall.":               "Stat Lstat Fstat Open ReadDirent",
	} {
		for _, name := range strings.Fields(names) {
			out[of+name] = true
		}
	}
	return out
}()

// looksThatTell are the functions with a call of rawLooks in them, by why no
// age of a change can rest on something they see and keep to themselves.
var looksThatTell = func() map[string]string {
	out := map[string]string{}
	for why, at := range map[string][]string{
		"it tells (sighted)":           {"apply.go lstat", "apply.go stat", "apply.go open", "dirfd_unix.go object", "dirfd_unix.go openFile"},
		"it tells, or is what is told": {"sync.go tree tree", "sync.go saw saw", "sync.go holds tree"},
		"what was looked at is given to it": {"inode_darwin.go fileID", "inode_darwin.go inode", "inode_darwin.go touched",
			"inode_linux.go fileID", "inode_linux.go inode", "inode_linux.go touched"},
		"it is asked of what was just looked at, and object tells what is gone by then; else of a handle, or of the staging directory": {"birth_linux.go bornOf"},
		"the glance: all of it is held against the ages (observed, unwatched)":                                                         {"run.go glanceScope"},
		"what it lists it tells before it comes to a name (Syncer.listed), and what it found aged is given":                            {"scan.go walk"},
		"a listing: what is made of a name follows a look at it":                                                                       {"apply.go list", "elsewhere.go elsewhere", "elsewhere.go sharing"},
		"a file open already, which readOpen read and told of":                                                                         {"dirfd_unix.go objectOf", "dirfd_unix.go identityOf", "placement.go like"},
		"a file that a merge took away, held open: what it says ends the age here":                                                     {"sync.go askTaken"},
		"a directory, or the way to one": {"dirfd_unix.go dirAt", "dirfd_unix.go emptyDirAt", "dirfd_unix.go identity", "dirfd_unix.go makeDirs",
			"dirfd_unix.go names", "dirfd_unix.go removeLevel", "dirfd_unix.go selfBorn", "run.go openReal", "sync.go realDir", "sync.go follow"},
		"the staging directory, or a new file": {"dirfd_unix.go create", "dirfd_unix.go entryOf", "dirfd_unix.go open", "dirfd_unix.go probe",
			"dirfd_unix.go stagingAt", "apply.go write"},
		"a command, which has no ages": {"manage.go absStateDir", "manage.go lockState", "manage.go openLocked", "manage.go openLocked tree",
			"manage.go records", "status.go refusedDir", "status.go refusedRoot tree", "status.go waitingIn tree",
			"status_kept.go hindered", "status_kept.go keptIn", "status_kept.go keptOf", "status_kept.go keptOf tree"},
		"the Worker's records and its repository": {"ledger.go createLog", "ledger.go loadJournal", "ledger.go openLog", "ledger.go rebind",
			"ledger.go syncDir", "lock_unix.go lockDir", "propose.go dropCrashReports", "propose.go keptContent", "propose.go store",
			"repo.go indexed", "repo.go keepOnly", "repo.go there", "repo.go unheld", "repo.go whole", "sync.go keepSent", "sync.go sentLeft"},
	} {
		for _, at := range at {
			out[at] = why
		}
	}
	return out
}()

// A place that sees a file as another, or sees it gone, and keeps that to
// itself lets half a file go out before its time: eight of them were found one
// by one (Codex R9-M3, rounds 9 to 16, and the search after that). So there is
// one way to look at a path of the scope, which tells it before anybody makes
// anything of it (tree.sighted); this test finds whatever looks by another, a
// tree that tells nobody, and a look that is told to nobody.
func TestR21WhatIsLookedAtIsTold(t *testing.T) {
	t.Parallel()
	found := map[string]bool{}
	const sample = `
func (t tree) zzLstat(p string) (fs.FileInfo, error) { return t.root.Lstat(p) }
func zzStat(f *os.File) (fs.FileInfo, error) { return f.Stat() }
func zzAt(fd int, st *unix.Stat_t) error { return unix.Fstatat(fd, "a", st, 0) }
func zzValue(t tree) any { return t.root.Lstat }
func (s *Syncer) zzTree(r *os.Root) (string, error) { return tree{root: r}.look("a.md") }
func (s *Syncer) zzQuiet(t tree) (string, error) { t.saw = nil; return t.look("a.md") }
`
	for _, p := range typed(t, `import ("io/fs"; "os"; "golang.org/x/sys/unix")
`+sample) {
		if p.command {
			continue // it looks at nothing itself
		}
		p.each(func(file string, fn *ast.FuncDecl) {
			at := file + " " + fn.Name.Name
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.Ident:
					if f, ok := p.info.Uses[n].(*types.Func); ok && rawLooks[f.FullName()] {
						found[at] = true
					}
				case *ast.SelectorExpr: // a call that this system does not have
					if x, ok := n.X.(*ast.Ident); ok {
						if of, ok := p.info.Uses[x].(*types.PkgName); ok && rawLooks[of.Imported().Path()+"."+n.Sel.Name] {
							found[at] = true
						}
					}
				case *ast.CompositeLit:
					if x, ok := n.Type.(*ast.Ident); ok && x.Name == "tree" {
						found[at+" tree"] = true
					}
				case *ast.AssignStmt:
					for _, l := range n.Lhs {
						if x, ok := l.(*ast.SelectorExpr); ok && x.Sel.Name == "saw" {
							found[at+" saw"] = true
						}
					}
				}
				return true
			})
		})
	}
	for _, at := range []string{"zzLstat", "zzStat", "zzAt", "zzValue", "zzTree tree", "zzQuiet saw"} {
		if !found["sample.go "+at] {
			t.Errorf("the form %s is not found", at)
		}
		delete(found, "sample.go "+at)
	}
	for _, at := range slices.Sorted(maps.Keys(found)) {
		if looksThatTell[at] == "" {
			t.Errorf("%s looks at a file and tells nobody: go by lstat, stat, open, entry or openFile of a tree of Syncer.tree, or say in looksThatTell why no age can rest on it", at)
		}
	}
	for at := range looksThatTell {
		if !found[at] {
			t.Errorf("looksThatTell names %q, which is not there", at)
		}
	}
}
