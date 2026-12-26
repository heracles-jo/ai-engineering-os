package configsync

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"slices"
	"sort"
	"strings"
	"testing"
)

// The three structural tests of the binding (ADR-037 J5/J7/J8): each
// finds what it looks for by what it is (the type checker's objects), as
// TestR6S9TheRecordIsAskedInOnePlaceByWhatItIs does, for each system the
// package is built for.

var r7Systems = []string{"darwin", "linux", "windows", "freebsd"}

// checked is the package of files, type-checked with stand-ins for what
// it imports.
type checked struct {
	fset  *token.FileSet
	files []*ast.File
	pkg   *types.Package
	info  *types.Info
}

func checkPackage(t *testing.T, fset *token.FileSet, files []*ast.File) checked {
	t.Helper()
	info := &types.Info{
		Selections: map[*ast.SelectorExpr]*types.Selection{},
		Uses:       map[*ast.Ident]types.Object{},
		Defs:       map[*ast.Ident]types.Object{},
	}
	conf := types.Config{Importer: stubs{}, Error: func(error) {}}
	pkg, _ := conf.Check("configsync", fset, files, info)
	if pkg == nil {
		t.Fatal("the package could not be checked")
	}
	return checked{fset, files, pkg, info}
}

func (c checked) member(t *testing.T, typeName, name string) types.Object {
	t.Helper()
	tn := c.pkg.Scope().Lookup(typeName)
	if tn == nil {
		t.Fatalf("no type %s in the package", typeName)
	}
	obj, _, _ := types.LookupFieldOrMethod(tn.Type(), true, c.pkg, name)
	if obj == nil {
		t.Fatalf("no %s.%s in the package", typeName, name)
	}
	return obj
}

func (c checked) top(t *testing.T, name string) types.Object {
	t.Helper()
	obj := c.pkg.Scope().Lookup(name)
	if obj == nil {
		t.Fatalf("no %s in the package", name)
	}
	return obj
}

// each calls visit for every node of every declaration, with where it is
// ("file func").
func (c checked) each(visit func(at string, decl ast.Decl, n ast.Node)) {
	for _, f := range c.files {
		name := c.fset.Position(f.Pos()).Filename
		for _, decl := range f.Decls {
			at := name + " (package level)"
			if fn, ok := decl.(*ast.FuncDecl); ok {
				at = name + " " + fn.Name.Name
			}
			ast.Inspect(decl, func(n ast.Node) bool {
				if n != nil {
					visit(at, decl, n)
				}
				return true
			})
		}
	}
}

// uses says where any of objs is named (a use of an identifier, or a
// selection), sorted and without repeats.
func (c checked) uses(objs ...types.Object) []string {
	var out []string
	c.each(func(at string, _ ast.Decl, n ast.Node) {
		switch n := n.(type) {
		case *ast.Ident:
			if slices.Contains(objs, c.info.Uses[n]) {
				out = append(out, at)
			}
		case *ast.SelectorExpr:
			if s, ok := c.info.Selections[n]; ok && slices.Contains(objs, s.Obj()) {
				out = append(out, at)
			}
		}
	})
	sort.Strings(out)
	return slices.Compact(out)
}

func notIn(found []string, allowed ...string) []string {
	var out []string
	for _, at := range found {
		if !slices.Contains(allowed, at) {
			out = append(out, at)
		}
	}
	return out
}

// journalJudgedOutOfPlace is what TestR7JournalIsJudgedInOnePlace finds.
func journalJudgedOutOfPlace(t *testing.T, c checked) []string {
	t.Helper()
	var wrong []string
	// (status.go refusalIn, owner decision 29, item 4: it says only that
	// a journal is there in a scope the Worker refuses, where nothing is
	// done with it. It reads neither Root nor Dir: the next check.)
	for _, at := range notIn(c.uses(c.top(t, "loadJournal")),
		"binding.go ownJournal", "ledger.go openLog", "sync.go unfinished", "manage.go openLocked", "manage.go resolve", "status.go refusalIn") {
		wrong = append(wrong, "reads a journal without ownJournal: "+at)
	}
	for _, at := range notIn(c.uses(c.member(t, "journal", "Root"), c.member(t, "journal", "Dir")),
		"binding.go ownJournal", "binding.go bind") {
		wrong = append(wrong, "reads the directory a journal is of: "+at)
	}
	// The commands refuse any journal: "if j, err := loadJournal(..);
	// err != nil { .. } else if j != nil { return .. }".
	c.each(func(at string, _ ast.Decl, n ast.Node) {
		if at != "manage.go openLocked" && at != "manage.go resolve" {
			return
		}
		is, ok := n.(*ast.IfStmt)
		if !ok || is.Init == nil || len(c.uses(c.top(t, "loadJournal"))) == 0 {
			return
		}
		calls := false
		ast.Inspect(is.Init, func(m ast.Node) bool {
			if id, ok := m.(*ast.Ident); ok && c.info.Uses[id] == c.top(t, "loadJournal") {
				calls = true
			}
			return true
		})
		if !calls {
			return
		}
		next, ok := is.Else.(*ast.IfStmt)
		refuses := ok && len(next.Body.List) > 0
		if refuses {
			_, refuses = next.Body.List[len(next.Body.List)-1].(*ast.ReturnStmt)
		}
		if !refuses {
			wrong = append(wrong, "a command reads a journal and does not refuse it: "+at)
		}
	})
	return wrong
}

func TestR7JournalIsJudgedInOnePlace(t *testing.T) {
	t.Parallel()
	for _, goos := range r7Systems {
		fset, files := sourcesFor(t, goos)
		c := checkPackage(t, fset, files)
		for _, wrong := range journalJudgedOutOfPlace(t, c) {
			t.Errorf("%s: %s", goos, wrong)
		}
		if got := c.uses(c.top(t, "loadJournal")); !slices.Contains(got, "binding.go ownJournal") || !slices.Contains(got, "manage.go openLocked") {
			t.Errorf("%s: loadJournal is read at %v: the check does not find what is there", goos, got)
		}
	}
}

// structuralBad adds src to the package built for linux and returns what
// check finds.
func structuralBad(t *testing.T, src string, check func(*testing.T, checked) []string) []string {
	t.Helper()
	fset, files := sourcesFor(t, "linux")
	bad, err := parser.ParseFile(fset, "zz_bad.go", "package configsync\n"+src+"\n", parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	return check(t, checkPackage(t, fset, append(files, bad)))
}

func TestR7TheJournalCheckFindsWhatIsAdded(t *testing.T) {
	t.Parallel()
	for name, src := range map[string]string{
		"a journal read by itself":                `func zz(dir string) { _, _ = loadJournal(dir) }`,
		"loadJournal as a value":                  `var zz = loadJournal`,
		"the root of a journal compared":          `func zz(j *journal, here string) bool { return j.Root == here }`,
		"the mark of a journal compared":          `func zz(j *journal, mark string) bool { return j.Dir == mark }`,
		"the mark of a journal written by itself": `func zz(j *journal, t tree) { j.Dir, _ = t.mark() }`,
	} {
		wrong := structuralBad(t, src, journalJudgedOutOfPlace)
		if len(wrong) != 1 || !strings.Contains(wrong[0], "zz_bad.go") {
			t.Errorf("%s: found %v, want the one in zz_bad.go", name, wrong)
		}
	}
}

// dirChangedOutOfPlace is what TestR7DirChangesOnlyInRebind finds: where
// the record's directory (ledger.Dir) is assigned, or what it says of the
// files never placed (ledger.Unplaced) is replaced whole, other than in
// rebind; and whether rebind asks for the journal. Two more places are
// not a rebind and are allowed: carry copies Dir into the record of the
// next revision, and apply starts that record's Unplaced empty.
func dirChangedOutOfPlace(t *testing.T, c checked) []string {
	t.Helper()
	dir, unplaced := c.member(t, "ledger", "Dir"), c.member(t, "ledger", "Unplaced")
	var wrong []string
	c.each(func(at string, _ ast.Decl, n ast.Node) {
		switch n := n.(type) {
		case *ast.AssignStmt:
			for _, lhs := range n.Lhs {
				sel, ok := lhs.(*ast.SelectorExpr)
				if !ok {
					continue
				}
				s, ok := c.info.Selections[sel]
				if !ok {
					continue
				}
				switch {
				case s.Obj() == dir && at != "ledger.go rebind":
					wrong = append(wrong, "assigns the record's directory: "+at)
				case s.Obj() == unplaced && at != "ledger.go rebind" && at != "sync.go apply":
					wrong = append(wrong, "replaces the files never placed: "+at)
				}
			}
		case *ast.KeyValueExpr:
			if id, ok := n.Key.(*ast.Ident); ok && c.info.Uses[id] == dir && at != "ledger.go carry" {
				wrong = append(wrong, "makes a record with a directory: "+at)
			}
		}
	})
	asks := false
	journalName := c.top(t, "journalFile")
	c.each(func(at string, _ ast.Decl, n ast.Node) {
		if id, ok := n.(*ast.Ident); ok && at == "ledger.go rebind" && c.info.Uses[id] == journalName {
			asks = true
		}
	})
	if !asks {
		wrong = append(wrong, "rebind does not ask whether a journal is left")
	}
	return wrong
}

func TestR7DirChangesOnlyInRebind(t *testing.T) {
	t.Parallel()
	for _, goos := range r7Systems {
		fset, files := sourcesFor(t, goos)
		for _, wrong := range dirChangedOutOfPlace(t, checkPackage(t, fset, files)) {
			t.Errorf("%s: %s", goos, wrong)
		}
	}
	for name, src := range map[string]string{
		"the directory assigned":          `func zz(l *ledger) { l.Dir = "x" }`,
		"the directory in a new record":   `func zz() ledger { return ledger{Dir: "x"} }`,
		"the files never placed replaced": `func zz(l *ledger) { l.Unplaced = nil }`,
	} {
		wrong := structuralBad(t, src, dirChangedOutOfPlace)
		if len(wrong) != 1 || !strings.Contains(wrong[0], "zz_bad.go") {
			t.Errorf("%s: found %v, want the one in zz_bad.go", name, wrong)
		}
	}
}

// marksOutOfPlace is what TestR7EveryMarkCarriesItsDirectory finds: a
// mark written (an element of ledger.Uncertain assigned) other than in
// markUncertain and sees, or in one of them without the directory it was
// found in (conflict.In assigned in the same function); a record made
// with marks other than by carry, which copies them as they are; and the
// map of marks replaced whole.
func marksOutOfPlace(t *testing.T, c checked) []string {
	t.Helper()
	uncertain, in := c.member(t, "ledger", "Uncertain"), c.member(t, "conflict", "In")
	writers := map[string]bool{"uncertain.go markUncertain": true, "uncertain.go sees": true}
	var wrong []string
	setsIn := map[string]bool{}
	c.each(func(at string, _ ast.Decl, n ast.Node) {
		switch n := n.(type) {
		case *ast.AssignStmt:
			for _, lhs := range n.Lhs {
				switch lhs := lhs.(type) {
				case *ast.IndexExpr:
					sel, ok := lhs.X.(*ast.SelectorExpr)
					if !ok {
						continue
					}
					if s, ok := c.info.Selections[sel]; ok && s.Obj() == uncertain && !writers[at] {
						wrong = append(wrong, "writes a mark: "+at)
					}
				case *ast.SelectorExpr:
					s, ok := c.info.Selections[lhs]
					if !ok {
						continue
					}
					if s.Obj() == in {
						setsIn[at] = true
					}
					if s.Obj() == uncertain && n.Tok == token.ASSIGN {
						if _, made := n.Rhs[0].(*ast.CompositeLit); !made || len(n.Rhs) != 1 || len(n.Lhs) != 1 {
							wrong = append(wrong, "replaces the marks: "+at)
						} else if lit := n.Rhs[0].(*ast.CompositeLit); len(lit.Elts) > 0 {
							wrong = append(wrong, "replaces the marks: "+at)
						}
					}
				}
			}
		case *ast.KeyValueExpr:
			if id, ok := n.Key.(*ast.Ident); ok && c.info.Uses[id] == uncertain && at != "ledger.go carry" {
				wrong = append(wrong, "makes a record with marks: "+at)
			}
		}
	})
	for at := range writers {
		if !setsIn[at] {
			wrong = append(wrong, "writes a mark without the directory it was found in: "+at)
		}
	}
	sort.Strings(wrong)
	return wrong
}

func TestR7EveryMarkCarriesItsDirectory(t *testing.T) {
	t.Parallel()
	for _, goos := range r7Systems {
		fset, files := sourcesFor(t, goos)
		for _, wrong := range marksOutOfPlace(t, checkPackage(t, fset, files)) {
			t.Errorf("%s: %s", goos, wrong)
		}
	}
	for name, src := range map[string]string{
		"a mark written by itself":    `func zz(l *ledger) { l.Uncertain["a.md"] = conflict{Mine: "x"} }`,
		"a record made with marks":    `func zz() ledger { return ledger{Uncertain: map[string]conflict{"a.md": {}}} }`,
		"the marks replaced":          `func zz(l *ledger, m map[string]conflict) { l.Uncertain = m }`,
		"a mark through another name": `func zz(l *ledger) { u := l; u.Uncertain["a.md"] = conflict{} }`,
	} {
		wrong := structuralBad(t, src, marksOutOfPlace)
		if len(wrong) != 1 || !strings.Contains(wrong[0], "zz_bad.go") {
			t.Errorf("%s: found %v, want the one in zz_bad.go", name, wrong)
		}
	}
}

// Codex review 8, section 8 (low): three constructions the checks above
// did not find. Each is found now, by what it is. What stays outside: a
// file name spelled without the package's constant and without the
// literal (built from parts), and what a function does with a map of
// marks handed to it (planFor hands it to plan to read). The checks hold
// the source to a shape; they are no proof that no other way exists.

// bare calls visit for every use of obj through a selector that is
// neither indexed, ranged over, measured, deleted from, compared, nor
// assigned to: the value handed on under another name (an alias, an
// argument, a result) or its address taken.
func (c checked) bare(obj types.Object, visit func(at string)) {
	for _, f := range c.files {
		name := c.fset.Position(f.Pos()).Filename
		for _, decl := range f.Decls {
			at := name + " (package level)"
			if fn, ok := decl.(*ast.FuncDecl); ok {
				at = name + " " + fn.Name.Name
			}
			var stack []ast.Node
			ast.Inspect(decl, func(n ast.Node) bool {
				if n == nil {
					stack = stack[:len(stack)-1]
					return true
				}
				stack = append(stack, n)
				sel, ok := n.(*ast.SelectorExpr)
				if !ok || len(stack) < 2 {
					return true
				}
				if s, ok := c.info.Selections[sel]; !ok || s.Obj() != obj {
					return true
				}
				switch parent := stack[len(stack)-2].(type) {
				case *ast.IndexExpr:
					if parent.X == sel {
						return true
					}
				case *ast.RangeStmt:
					if parent.X == sel {
						return true
					}
				case *ast.BinaryExpr:
					return true
				case *ast.AssignStmt:
					if slices.Contains(parent.Lhs, ast.Expr(sel)) {
						return true
					}
				case *ast.CallExpr:
					if fun, ok := parent.Fun.(*ast.Ident); ok && (fun.Name == "len" || fun.Name == "delete") && c.info.Uses[fun] == types.Universe.Lookup(fun.Name) {
						return true
					}
				}
				visit(at)
				return true
			})
		}
	}
}

// aliasesOutOfPlace is what TestR8NoOtherNameForWhatTheChecksGuard finds.
func aliasesOutOfPlace(t *testing.T, c checked) []string {
	t.Helper()
	var wrong []string
	// The marks under another name: carry copies the map into the next
	// record, waiting lists its paths, planFor hands it to plan to read.
	c.bare(c.member(t, "ledger", "Uncertain"), func(at string) {
		if at != "ledger.go carry" && at != "uncertain.go waiting" && at != "uncertain.go planFor" {
			wrong = append(wrong, "hands the marks on under another name: "+at)
		}
	})
	// The record's directory, and its files never placed, by address or
	// under another name: carry copies them into the next record, and
	// the survey reads the files never placed.
	for _, field := range []string{"Dir", "Unplaced"} {
		obj := c.member(t, "ledger", field)
		c.each(func(at string, _ ast.Decl, n ast.Node) {
			u, ok := n.(*ast.UnaryExpr)
			if !ok || u.Op != token.AND {
				return
			}
			if sel, ok := u.X.(*ast.SelectorExpr); ok {
				if s, ok := c.info.Selections[sel]; ok && s.Obj() == obj {
					wrong = append(wrong, "takes the address of the record's "+field+": "+at)
				}
			}
		})
	}
	// The journal's files by name: only where the package reads, writes
	// and removes them, and the guard of rebind.
	for name, allowed := range map[string][]string{
		"journalFile": {"ledger.go rebind", "ledger.go loadJournal", "ledger.go save", "ledger.go removeJournal"},
		"logFile":     {"ledger.go createLog", "ledger.go openLog", "ledger.go loadJournal", "ledger.go removeJournal"},
	} {
		for _, at := range notIn(c.uses(c.top(t, name)), allowed...) {
			wrong = append(wrong, "names a file of the journal ("+name+"): "+at)
		}
	}
	c.each(func(at string, decl ast.Decl, n ast.Node) {
		lit, ok := n.(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			return
		}
		if gen, ok := decl.(*ast.GenDecl); ok && gen.Tok == token.CONST {
			return
		}
		if strings.Contains(lit.Value, "journal.json") || strings.Contains(lit.Value, "journal.log") {
			wrong = append(wrong, "spells a file of the journal: "+at)
		}
	})
	sort.Strings(wrong)
	return slices.Compact(wrong)
}

func TestR8NoOtherNameForWhatTheChecksGuard(t *testing.T) {
	t.Parallel()
	for _, goos := range r7Systems {
		fset, files := sourcesFor(t, goos)
		for _, wrong := range aliasesOutOfPlace(t, checkPackage(t, fset, files)) {
			t.Errorf("%s: %s", goos, wrong)
		}
	}
	for name, src := range map[string]string{
		"the marks through a map alias":            `func zz(l *ledger) { m := l.Uncertain; m["a.md"] = conflict{} }`,
		"the marks handed to a function":           `func zz(l *ledger) { zzw(l.Uncertain) }; func zzw(m map[string]conflict) { m["a.md"] = conflict{} }`,
		"the marks by address":                     `func zz(l *ledger) { m := &l.Uncertain; (*m)["a.md"] = conflict{} }`,
		"the directory through a pointer":          `func zz(l *ledger) { d := &l.Dir; *d = "x" }`,
		"the files never placed through a pointer": `func zz(l *ledger) { u := &l.Unplaced; *u = nil }`,
		"a journal read by its file":               `func zz(dir string) { var j journal; _, _ = readJSON(dir+"/"+journalFile, &j) }`,
		"a journal read by its name spelled out":   `func zz(dir string) { var j journal; _, _ = readJSON(dir+"/journal.json", &j) }`,
		"the log read by its file":                 `func zz(dir string) string { return dir + "/" + logFile }`,
	} {
		wrong := structuralBad(t, src, aliasesOutOfPlace)
		if len(wrong) != 1 || !strings.Contains(wrong[0], "zz_bad.go") {
			t.Errorf("%s: found %v, want the one in zz_bad.go", name, wrong)
		}
	}
}
