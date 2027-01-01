package configsync

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// mayFail are the calls that can fail in a function that has no error to
// return, by file, function ("·" for a function in it) and call, each with
// why its answer without the error loses nothing.
var mayFail = map[string]string{
	// The error is not lost: the function hands it on another way.
	"apply.go syncEach· f.Sync":                           "sent to the caller, which returns it",
	"sync.go follow· s.send":                              "joined to the error the look returns",
	"sync.go undo· s.contentOf":                           "kept, and returned by undo",
	"run.go await· a.Await":                               "sent to Run",
	"run.go Run s.Once":                                   "decides when Run looks again; Once logged it",
	"run.go Run s.headsMoved":                             "a look follows either way",
	"status.go waitingCopy keptContent":                   "is the answer: which copy waits, and why",
	"status.go journalIn loadJournal":                     "is the answer: the journal is there, and why it is not read",
	"status_kept.go keptIn d.Info":                        "said: what cannot be asked is an item, what is gone is none",
	"status_kept.go keptIn os.Lstat":                      "said: the directory itself is an item",
	"status_kept.go keptIn os.ReadDir":                    "said: the directory itself is an item",
	"status_kept.go keptIn· filepath.WalkDir":             "its function returns none: a directory that cannot be read is an item",
	"status_kept.go keptIn· os.ReadDir":                   "said: the directory itself is an item",
	"status_kept.go keptIn· d.Info":                       "it is an item all the same",
	"status_kept.go waitingItems t.lstat":                 "it went in that instant, or the Worker says at its next look what it cannot look at",
	"status_kept.go hindered t.lstat":                     "said: no directory the Worker can use",
	"status_kept.go hindered t.openStaging":               "is the answer: what stands there cannot be used",
	"status_kept.go hindered t.nameless":                  "is the answer: nobody can tell, and why",
	"elsewhere.go whoWaits· t.identity":                   "said to who asks: what is not found may be it (waiting)",
	"placement.go apart p.t.object":                       "the change is judged in its batch, as any (prepare)",
	"manage.go release· d.t.read":                         "no content: the command fails (stage), and nothing is changed",
	"manage.go shared d.t.besides":                        "is the answer: the path is not added, and why",
	"manage.go shared d.t.here":                           "is the answer: the path is not added, and why",
	"cmd/worker main newRootCmd().ExecuteContext":         "ends the program",
	"cmd/worker askFileSystems configsync.AskFileSystems": "said to the person (notAsked)",
	"cmd/worker appliedHere configsync.ReadStatus":        "said to the person",
	// A failure is the answer that does nothing, or does it later.
	"status.go refusalIn t.lstat":                 "only 'not there' is nothing left; anything else asks first",
	"sync.go saw t.lstat":                         "any failure ends the age",
	"sync.go saw t.spellings().of":                "any failure ends the age",
	"sync.go holds openReal":                      "no: the look is made, not spared",
	"sync.go holds t.measure":                     "no: the look is made, not spared",
	"sync.go holds s.fault":                       "of the tests",
	"sync.go stamp t.lstat":                       "\"\", which equals nothing (holds)",
	"run.go glance openReal":                      "a glance only says when to look",
	"run.go glanceScope openReal":                 "a glance only says when to look",
	"run.go glanceScope· tree{…}.list":            "a glance only says when to look",
	"run.go glanceScope· e.Info":                  "a glance only says when to look",
	"scan.go made t.entry":                        "no: the file is not known to be the one that was there, nor to be no copy, and the removal waits",
	"ledger.go before strconv.ParseInt":           "no: a time that cannot be read is not before the date, and the removal waits",
	"scan.go touched· t.lstat":                    "yes: what cannot be asked may have come since the record was written, and the removal waits",
	"dirfd_unix.go removeLevel· unix.Fstatat":     "no: the directory is not removed",
	"dirfd_unix.go probe· at":                     "no: what is not seen to be the question's own stays",
	"dirfd_unix.go probe· unix.Fstatat":           "no: the directory of the question stays",
	"dirfd_unix.go probe· unix.Unlinkat":          "what stays of the question is found by the next",
	"dirfd_unix.go probe· d.unlink":               "what stays of the question is found by the next",
	"dirfd_unix.go probe· t.removeStaging":        "what stays there is kept by the next look",
	"ledger.go replay· json.Unmarshal":            "no record: the log ends there, or is damaged (replay returns it)",
	"placement.go told json.Marshal":              "no: it is written once more",
	"placement.go newPlacer json.Marshal":         "no: it is written once more",
	"sync.go unfinished loadJournal":              "names the revision of a failure that is returned already",
	"sync.go within filepath.Rel":                 "no: refused",
	"lock_unix.go lockDir· syscall.Flock":         "closing the file, which follows, ends the lock",
	"cmd/worker defaultStateDir os.UserConfigDir": "no default: the flag is asked for",
	// The Worker's own copies of what the Control Plane or git has.
	"propose.go dropKept os.RemoveAll":       "a copy that stays is read by its digest, and goes with the next journal",
	"propose.go dropCrashReports os.ReadDir": "a report that stays is found by the next look",
	"propose.go dropCrashReports os.Remove":  "a report that stays is found by the next look",
	"repo.go keepOnly os.ReadDir":            "a pack that stays is found by the next",
	"repo.go keepOnly os.Remove":             "a pack that stays is found by the next",
}

// neverAsked are calls whose error is no answer about anything: closing what
// was read, printing to the person, a context that ended, and what makes an
// error instead of meeting one.
func neverAsked(call string) bool {
	name := call[strings.LastIndex(call, ".")+1:]
	return name == "Close" || call == "ctx.Err" || strings.HasPrefix(call, "fmt.Fprint") ||
		slices.Contains([]string{"fmt.Errorf", "errors.New", "errors.Join", "refuse"}, call)
}

// The class of Codex round 15 (R14-H3, H3, H8 and what the sweep found
// beside them): a function that answers a look at the file system with a
// yes, a no or a value, and has no error to return, turns a look that failed
// into one of these. In the package and in the command, a function without
// an error result holds no call that can fail, but for mayFail. (Only by the
// functions' results: an "err == nil" written inline, whose other branch says
// nothing, is not seen. About fifty places have that form, and nearly all of
// them return the error a line below.)
func TestR15AFunctionThatCannotFailAsksNothingThatCan(t *testing.T) {
	t.Parallel()
	found := map[string]bool{}
	// The form it is to find is in the sample.
	for _, p := range typed(t, "func (t tree) zz(p string) bool { _, err := t.lstat(p); return err == nil }\n"+
		"func (t tree) zzz() int { files, _, _, _ := t.names(); return len(files) }\n"+
		"type zz struct { of []zz; in map[string]struct{ of []zz; why error } }\n"+
		"func (t tree) zzzz() (n int) { n, _ = len(zzOf().of), 0; return n }\nfunc zzOf() zz { return zz{} }") {
		p.each(func(at string, fn *ast.FuncDecl) {
			if p.command {
				at = "cmd/worker"
			}
			for _, call := range askedInVain(p.info, fn.Body, fn.Name.Name, p.info.Defs[fn.Name].Type()) {
				found[at+" "+call] = true
			}
		})
	}
	for _, form := range []string{"sample.go zz t.lstat", "sample.go zzz t.names", "sample.go zzzz zzOf"} {
		if !found[form] {
			t.Errorf("the form it is to find is not found: %s", form)
		}
		delete(found, form)
	}
	for _, at := range slices.Sorted(maps.Keys(found)) {
		if mayFail[at] == "" {
			t.Errorf("%s: it can fail, and the function has no error to return: return it, or say in mayFail why nothing is lost", at)
		}
	}
	for at := range mayFail {
		if !found[at] {
			t.Errorf("mayFail names %q, which is not there", at)
		}
	}
}

// typedPackage is this package or the command as it is built on one system,
// type-checked with what it imports.
type typedPackage struct {
	command bool
	fset    *token.FileSet
	files   []*ast.File
	info    *types.Info
}

// each calls visit for every function with a body, and the file it is in.
func (p typedPackage) each(visit func(file string, fn *ast.FuncDecl)) {
	for _, f := range p.files {
		at := filepath.Base(p.fset.Position(f.Pos()).Filename)
		for _, d := range f.Decls {
			if fn, ok := d.(*ast.FuncDecl); ok && fn.Body != nil {
				visit(at, fn)
			}
		}
	}
}

// typed is this package, with sample in it as a file of its own (sample.go),
// and the command, as they are built here and on the other system the Worker
// runs on: what is wrong in a file of that one is found here as well. Its files
// are checked with what this system's packages export, for what they import is
// not built for it here: what they name of another system's is not known then
// (notHere), and is told by its name.
func typed(t *testing.T, sample string) (out []typedPackage) {
	t.Helper()
	type listed struct {
		ImportPath, Dir, Export string
		GoFiles                 []string
	}
	exports := map[string]string{}
	list := func(system string, args ...string) (own []listed) {
		list := exec.Command("go", append(append([]string{"list"}, args...), ".", "../../../cmd/worker")...)
		if list.Env = os.Environ(); system != runtime.GOOS {
			list.Env = append(list.Env, "GOOS="+system, "CGO_ENABLED=0")
		}
		raw, err := list.Output()
		if err != nil {
			t.Fatalf("go list, for %s: %v", system, err)
		}
		for dec := json.NewDecoder(bytes.NewReader(raw)); ; {
			var p listed
			if err := dec.Decode(&p); errors.Is(err, io.EOF) {
				break
			} else if err != nil {
				t.Fatal(err)
			}
			if p.Export != "" {
				exports[p.ImportPath] = p.Export
			}
			if strings.HasSuffix(p.ImportPath, "/internal/worker/configsync") || strings.HasSuffix(p.ImportPath, "/cmd/worker") {
				own = append(own, p)
			}
		}
		if len(own) != 2 {
			t.Fatalf("%d packages, want this one and the command", len(own))
		}
		return own
	}
	own := list(runtime.GOOS, "-export", "-deps", "-json=ImportPath,Dir,GoFiles,Export")
	here := len(own)
	for _, system := range []string{"darwin", "linux"} {
		if system != runtime.GOOS {
			own = append(own, list(system, "-json=ImportPath,Dir,GoFiles")...)
		}
	}
	fset := token.NewFileSet()
	imports := importer.ForCompiler(fset, "gc", func(path string) (io.ReadCloser, error) {
		if exports[path] == "" {
			return nil, fmt.Errorf("no export data for %s", path)
		}
		return os.Open(exports[path])
	})
	for i, p := range own {
		var files []*ast.File
		for _, name := range p.GoFiles {
			f, err := parser.ParseFile(fset, filepath.Join(p.Dir, name), nil, 0)
			if err != nil {
				t.Fatal(err)
			}
			files = append(files, f)
		}
		if strings.HasSuffix(p.ImportPath, "/configsync") {
			f, err := parser.ParseFile(fset, "sample.go", "package configsync\n"+sample, 0)
			if err != nil {
				t.Fatal(err)
			}
			files = append(files, f)
		}
		info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{}}
		check := &types.Config{Importer: imports}
		if i >= here {
			check.Error = func(error) {} // it goes on after what is not known here
		}
		if _, err := check.Check(p.ImportPath, fset, files, info); err != nil && i < here {
			t.Fatal(err)
		}
		out = append(out, typedPackage{strings.HasSuffix(p.ImportPath, "/cmd/worker"), fset, files, info})
	}
	return out
}

// askedInVain are the calls that can fail in the function name with the body
// and the type given, where it has no error to return, and in the functions
// within it by the same rule, as "name call" ("name· call").
func askedInVain(info *types.Info, body *ast.BlockStmt, name string, of types.Type) []string {
	var out []string
	returns := fails(of.(*types.Signature).Results())
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			out = append(out, askedInVain(info, n.Body, strings.TrimSuffix(name, "·")+"·", info.Types[n].Type)...)
			return false
		case *ast.CallExpr:
			if call := types.ExprString(n.Fun); !returns && !neverAsked(call) && (fails(info.Types[n].Type) || notHere(info, n.Fun)) {
				out = append(out, name+" "+call)
			}
		}
		return true
	})
	return out
}

// notHere says of what is called that it is of a package, and that the package
// has no such name on this system (typed): whether it can fail is not known.
func notHere(info *types.Info, call ast.Expr) bool {
	f, ok := call.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	x, ok := f.X.(*ast.Ident)
	if !ok {
		return false
	}
	_, of := info.Uses[x].(*types.PkgName)
	return of && info.Uses[f.Sel] == nil
}

// fails says whether an error is among the results of, or in one: as what a map or a list
// holds, or as a field (R21-M1). A type that holds itself is asked once.
func fails(of types.Type) bool {
	asked := map[types.Type]bool{}
	var in func(of types.Type) bool
	one := func(v *types.Var) bool { return in(v.Type()) }
	in = func(of types.Type) bool {
		if of == nil || asked[of] {
			return false
		}
		asked[of] = true
		if tuple, ok := of.(*types.Tuple); ok {
			return slices.ContainsFunc(slices.Collect(tuple.Variables()), one)
		}
		if types.Identical(of, types.Universe.Lookup("error").Type()) {
			return true
		}
		switch t := of.Underlying().(type) {
		case *types.Map:
			return in(t.Elem())
		case *types.Slice:
			return in(t.Elem())
		case *types.Struct:
			return slices.ContainsFunc(slices.Collect(t.Fields()), one)
		}
		return false
	}
	return in(of)
}

// The tests leave out the drive for a directory by naming it in unsyncedDirs,
// or in tree.unsynced (helpers_test.go, unflushed). No code of the Worker does:
// nothing but a test ever puts a name into the one or sets the other, so that
// in every build of it each flush is made.
func TestNoCodeOfTheWorkerLeavesOutAFlush(t *testing.T) {
	t.Parallel()
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	seen := 0
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		// What is read: unsyncedDirs.Load, and tree.unsynced in a condition.
		read := map[ast.Node]bool{}
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.SelectorExpr:
				if x, ok := n.X.(*ast.Ident); ok && x.Name == "unsyncedDirs" && n.Sel.Name == "Load" {
					read[x] = true
					seen++
				}
			case *ast.ValueSpec:
				for _, x := range n.Names {
					read[x] = n.Values == nil
				}
			case *ast.Ident:
				if n.Name == "unsyncedDirs" && !read[n] {
					t.Errorf("%s uses unsyncedDirs for more than to look a directory up", name)
				}
			case *ast.KeyValueExpr:
				if x, ok := n.Key.(*ast.Ident); ok && x.Name == "unsynced" {
					if v, ok := n.Value.(*ast.CompositeLit); !ok || v.Type == nil { // (local.unsynced is a map)
						t.Errorf("%s sets unsynced", name)
					}
				}
			case *ast.AssignStmt:
				for _, x := range n.Lhs {
					if x, ok := x.(*ast.SelectorExpr); ok && x.Sel.Name == "unsynced" {
						t.Errorf("%s sets unsynced", name)
					}
				}
			}
			return true
		})
	}
	if seen != 1 {
		t.Errorf("unsyncedDirs is looked up at %d places, want one (synced)", seen)
	}
}
