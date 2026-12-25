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
	for _, at := range notIn(c.uses(c.top(t, "loadJournal")),
		"binding.go ownJournal", "ledger.go openLog", "sync.go unfinished", "manage.go openLocked", "manage.go resolve") {
		wrong = append(wrong, "reads a journal without ownJournal: "+at)
	}
	for _, at := range notIn(c.uses(c.member(t, "journal", "Root"), c.member(t, "journal", "Dir")),
		"binding.go ownJournal", "sync.go started") {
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
		"a journal read by itself":       `func zz(dir string) { _, _ = loadJournal(dir) }`,
		"loadJournal as a value":         `var zz = loadJournal`,
		"the root of a journal compared": `func zz(j *journal, here string) bool { return j.Root == here }`,
		"the mark of a journal compared": `func zz(j *journal, mark string) bool { return j.Dir == mark }`,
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
