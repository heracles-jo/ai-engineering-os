//go:build darwin || linux

package configsync

import (
	"context"
	"errors"
	"go/ast"
	"go/types"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

// To open a pipe is to wait until somebody opens its other end. The Worker looks at names that
// anybody may give to a pipe, also in the moment after it looked: the scope it waits in is
// followed no more, and nothing says so. (The pushed state of rounds 23 and 24 did that where a
// directory had been renamed by case and a pipe was at its old name; no review had seen it.)

// letGo opens the pipes for a moment, so that nobody waits for them any more.
func letGo(pipes ...string) {
	for _, p := range pipes {
		if info, err := os.Lstat(p); err != nil || info.Mode().Type() != fs.ModeNamedPipe {
			continue
		}
		if f, err := os.OpenFile(p, os.O_RDWR|syscall.O_NONBLOCK, 0); err == nil {
			time.Sleep(50 * time.Millisecond)
			_ = f.Close()
		}
	}
}

// ends does something that is not to wait for the pipes: when it does, that is the failure, and
// the other tests go on.
func ends(t *testing.T, what string, do func(), pipes ...string) {
	t.Helper()
	done := make(chan struct{})
	go func() { defer close(done); do() }()
	for late := time.After(30 * time.Second); ; late = time.After(time.Second) {
		select {
		case <-done:
			return
		case <-late:
			t.Errorf("%s waits for a pipe", what)
			letGo(pipes...)
		}
	}
}

// A listing is of a directory by its name in the scope, and of nothing that leads out of it. It
// looks and changes nothing: the way of an application is not asked, which writes what it finds.
func TestReport25AListingIsOfTheScopeAndAsksNobody(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	must23(t, errors.Join(os.MkdirAll(filepath.Join(dir, "scope/d/e"), 0o755), os.Mkdir(filepath.Join(dir, "scope/a"), 0o755)))
	root, err := openRoot(filepath.Join(dir, "scope"))
	must23(t, err)
	defer root.Close()
	for _, at := range []string{"", "/", "..", "../scope", "d/..", "d/../d", "./d", "d/", "d//e"} {
		if names, err := (tree{root: root}).list(at); !errors.Is(err, fs.ErrInvalid) || names != nil {
			t.Errorf("list(%q) is %v, %v", at, names, err)
		}
	}
	way := &way{dir: "d/e", at: func(_ int, level, _ string, _ bool, _ string) error {
		t.Errorf("the way is asked about %s", level)
		return errUnproven
	}}
	names, err := (tree{root: root}).through(way).list("d")
	if err != nil || len(names) != 1 || names[0].Name() != "e" {
		t.Errorf("list is %v, %v", names, err)
	}
}

// Whatever opens a name opens a pipe without waiting, also when nobody looked at the name
// before: between a look and the opening it may have come.
func TestReport25NothingWaitsToOpenAPipe(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	at := filepath.Join(dir, "pipe")
	must23(t, errors.Join(syscall.Mkfifo(at, 0o600), os.Mkdir(filepath.Join(dir, "d"), 0o755), os.Symlink("d", filepath.Join(dir, "link"))))
	root, err := openRoot(dir)
	must23(t, err)
	defer root.Close()
	if got := rootName(root); got != dir {
		t.Errorf("the root of %s is called %s", dir, got)
	}
	tr := tree{root: root}
	for name, open := range map[string]func() error{
		"list":        func() error { _, err := tr.list("pipe"); return err },
		"list below":  func() error { _, err := tr.list("pipe/d"); return err },
		"list a link": func() error { _, err := tr.list("link"); return err },
		"open": func() error {
			f, err := tr.open("pipe")
			if err != nil {
				return nil // (as good: only that it waits is not)
			}
			defer f.Close()
			r, err := tr.readOpen("pipe", f, nil)
			if err == nil && r.sum == unsafe {
				return errUnsafePath
			}
			return err
		},
		"openFile": func() error {
			f, err := tr.openFile("pipe")
			if err == nil {
				defer f.Close()
				err = errUnsafePath
			}
			return err
		},
		"openRoot": func() error {
			_, err := openRoot(at)
			return map[bool]error{true: errUnsafePath, false: err}[errors.Is(err, syscall.ENOTDIR)]
		},
		"openReal": func() error { _, err := openReal(root, "pipe"); return map[bool]error{true: errUnsafePath}[err != nil] },
		"dirAt":    func() error { _, err := tr.dirAt("pipe"); return err },
		"the spelling below it": func() error {
			how, err := tr.spelling().of("pipe/q.md")
			if err == nil && how == unlisted {
				return errUnsafePath
			}
			return err
		},
	} {
		var got error
		if ends(t, name, func() { got = open() }, at); !errors.Is(got, errUnsafePath) {
			t.Errorf("%s: %v", name, got)
		}
	}
}

// A pipe at every kind of name that a look or a command comes by: none of them waits for it,
// nothing that waits goes out, and when it is gone the Worker goes on.
func TestReport25APipeKeepsNoLookAndNoCommand(t *testing.T) {
	t.Parallel()
	for kind, at := range map[string]string{
		"a file of the revision":           "q.md",
		"a directory of the revision":      "d",
		"a file in a directory":            "d/k.md",
		"a name that waits":                "h.md",
		"a directory of what waits":        "w",
		"a name that waits in a directory": "w/s.md",
		"the mark of the directory":        markFile,
		"the staging directory":            tmpDir,
		"the kept directory":               asideDir,
		"a directory of the kept":          removedDir,
		"another of the kept":              withdrawnDir,
		"the directory itself":             ".",
	} {
		for _, first := range []string{"looks", "commands"} {
			t.Run(kind+", "+first+" first", func(t *testing.T) {
				t.Parallel()
				r := &row23{env: newEnv(t)}
				r.plane.scopes = []*Scope{r.personal}
				r.wr("h.md", "SECRET 1\n")
				r.wr("w/s.md", "SECRET 2\n")
				r.peer("q.md", "Q\n", "d/k.md", "K\n")
				r.looks(3)
				name, was := r.path("personal/"+at), r.path("was")
				must23(t, os.MkdirAll(filepath.Dir(name), 0o755))
				if err := os.Rename(name, was); err != nil && !errors.Is(err, fs.ErrNotExist) {
					t.Fatal(err)
				}
				must23(t, syscall.Mkfifo(name, 0o600))
				do := func(what string, act func() error) {
					t.Helper()
					ends(t, what, func() {
						if err := act(); err != nil {
							t.Logf("%s: %s", what, strings.ReplaceAll(err.Error(), r.syncDir, ""))
						}
					}, name)
				}
				ctx := context.Background()
				looks := func() {
					do("a look", r.once)
					do("the second look", r.once)
					do("a glance", func() error { r.syncer.glance(); return nil })
					r.peer("q.md", "Q2\n", "d/k.md", "K2\n", "d/new.md", "N\n", "w/new.md", "N\n")
					do("a look with a revision", r.once)
					do("the look after it", r.once)
					r.restart()
					do("the first look of a Worker", r.once)
				}
				commands := func() {
					do("status", func() error {
						st, err := ReadStatus(r.stateDir)
						if err == nil {
							_, err = AskFileSystems(ctx, r.stateDir, st)
						}
						return err
					})
					for _, p := range []string{"q.md", "d/k.md", "h.md", "w/s.md"} {
						do("diff "+p, func() error { _, err := Diff(ctx, r.stateDir, p); return err })
						do("--theirs "+p, func() error { return Resolve(ctx, r.stateDir, p, false) })
						do("--mine "+p, func() error { return Resolve(ctx, r.stateDir, p, true) })
					}
				}
				if first == "looks" {
					looks()
				}
				commands()
				if first == "commands" {
					looks()
				}
				if n := len(r.sentWith("SECRET")); n > 0 {
					t.Errorf("%d files that wait went out", n)
				}
				for _, what := range []string{"add", "all"} {
					do("config add ("+what+")", func() error {
						_, err := Add(ctx, r.stateDir, map[string][]string{"add": {"h.md"}}[what], what == "all")
						return err
					})
				}
				if info, err := os.Lstat(name); err == nil && info.Mode().Type() == fs.ModeNamedPipe {
					must23(t, os.Remove(name))
					_ = os.Rename(was, name)
				}
				for range 5 {
					do("a look without it", r.once)
				}
				if err := r.once(); err != nil {
					t.Errorf("without the pipe the look fails: %v", err)
				}
			})
		}
	}
}

// Every place of the package that opens or lists a name, by why it does not wait for a pipe there,
// also for one that came after a look at the name. One that is new has to say so here.
func TestReport25WhateverOpensANameSaysWhyItDoesNotWait(t *testing.T) {
	t.Parallel()
	opens := map[string]bool{}
	for of, names := range map[string]string{
		"(*os.Root).":            "Open OpenFile OpenRoot ReadFile FS",
		"io/fs.":                 "ReadDir ReadFile WalkDir Glob",
		"os.":                    "Open OpenFile OpenRoot OpenInRoot ReadDir ReadFile DirFS CopyFS",
		"path/filepath.":         "Walk WalkDir Glob",
		"golang.org/x/sys/unix.": "Open Openat Openat2",
		"syscall.":               "Open Openat",
	} {
		for _, name := range strings.Fields(names) {
			opens[of+name] = true
		}
	}
	why := map[string]string{}
	for reason, places := range map[string][]string{
		"opened with noWait, by no link, and judged by the handle (readOpen, objectOf)": {"apply.go open", "dirfd_unix.go openFile", "dirfd_unix.go open"},
		"opened with O_DIRECTORY and O_NOFOLLOW from the handle of the directory above": {"dirfd_unix.go dirAt", "dirfd_unix.go emptyDirAt",
			"dirfd_unix.go makeDirs", "dirfd_unix.go probe", "dirfd_unix.go stagingAt"},
		"the handle itself (\".\")":                                          {"dirfd_unix.go names"},
		"a name that ends in a slash is one of a directory only":             {"dirfd_unix.go openRoot"},
		"O_EXCL: it opens what it has just made, and nothing that was there": {"apply.go write", "dirfd_unix.go create"},
		"fs.WalkDir lists by tree.list (scopeFS), and opens nothing":         {"elsewhere.go nameless", "elsewhere.go names"},
		"os.ReadDir and filepath.WalkDir open with O_DIRECTORY":              {"status_kept.go keptIn", "manage.go records", "propose.go dropCrashReports", "repo.go keepOnly", "repo.go unheld"},
		"the Worker's own directory of records (0700), and git's below it: only the Worker makes names there": {"ledger.go createLog", "ledger.go loadJournal",
			"ledger.go openLog", "ledger.go syncDir", "lock_unix.go lockDir", "propose.go store", "repo.go indexed"},
	} {
		for _, at := range places {
			why[at] = reason
		}
	}
	found := map[string]bool{}
	for _, p := range typed(t, "") {
		p.each(func(file string, fn *ast.FuncDecl) {
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				if n, ok := n.(*ast.Ident); ok {
					if f, ok := p.info.Uses[n].(*types.Func); ok && opens[f.FullName()] {
						found[file+" "+fn.Name.Name] = true
					}
				}
				return true
			})
		})
	}
	for _, at := range slices.Sorted(maps.Keys(found)) {
		if why[at] == "" {
			t.Errorf("%s opens a name: why does it not wait for a pipe there?", at)
		}
	}
	for at := range why {
		if !found[at] {
			t.Errorf("%s opens nothing", at)
		}
	}
}
