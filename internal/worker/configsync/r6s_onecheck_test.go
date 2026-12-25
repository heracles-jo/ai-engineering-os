package configsync

import (
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"go/types"
	"path"
	"slices"
	"sort"
	"strings"
	"testing"
)

// TestR5S2TheRecordIsAskedInOnePlace finds the three things by their names
// (Claude R5, the lows of the fifth review): a Source held in a variable
// before Publish is called on it, tree.plan taken as a method value, or
// the map of what waits held under another name, is not seen. Here they
// are found by what they are: the type checker says which object each
// selection is (the method Publish of Source, the method plan of tree,
// the field Uncertain of ledger), whatever names lead to it. The package
// is checked as it is built for each system, with a stand-in for every
// package it imports: only objects of this package are asked about.

// stubs stands in for the packages this one imports: empty, so that the
// check needs no other package built. What is used of them does not
// type-check, and is not asked about.
type stubs map[string]*types.Package

func (s stubs) Import(p string) (*types.Package, error) {
	if pkg, ok := s[p]; ok {
		return pkg, nil
	}
	pkg := types.NewPackage(p, path.Base(p))
	pkg.MarkComplete()
	s[p] = pkg
	return pkg, nil
}

// sourcesFor parses the files of the package built for goos, tests left
// out.
func sourcesFor(t *testing.T, goos string) (*token.FileSet, []*ast.File) {
	t.Helper()
	ctx := build.Default
	ctx.GOOS = goos
	bp, err := ctx.ImportDir(".", 0)
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	var files []*ast.File
	for _, name := range append(bp.GoFiles, bp.CgoFiles...) {
		f, err := parser.ParseFile(fset, name, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, f)
	}
	if len(files) == 0 {
		t.Fatalf("no source of the package was found for %s", goos)
	}
	return fset, files
}

// whereDone says where ("file func") the package made of files sends
// content (Source.Publish), plans (tree.plan) and reads the map of what
// waits for the user (ledger.Uncertain): every selection of one of those
// objects, called or not.
func whereDone(t *testing.T, fset *token.FileSet, files []*ast.File) (sends, plans, reads []string) {
	t.Helper()
	info := &types.Info{Selections: map[*ast.SelectorExpr]*types.Selection{}}
	conf := types.Config{Importer: stubs{}, Error: func(error) {}}
	pkg, _ := conf.Check("configsync", fset, files, info)
	if pkg == nil {
		t.Fatal("the package could not be checked")
	}
	object := func(typeName, name string) types.Object {
		t.Helper()
		tn := pkg.Scope().Lookup(typeName)
		if tn == nil {
			t.Fatalf("no type %s in the package", typeName)
		}
		obj, _, _ := types.LookupFieldOrMethod(tn.Type(), true, pkg, name)
		if obj == nil {
			t.Fatalf("no %s.%s in the package", typeName, name)
		}
		return obj
	}
	publish, plan, uncertain := object("Source", "Publish"), object("tree", "plan"), object("ledger", "Uncertain")
	for _, f := range files {
		name := fset.Position(f.Pos()).Filename
		for _, decl := range f.Decls {
			at := name + " (package level)"
			if fn, ok := decl.(*ast.FuncDecl); ok {
				at = name + " " + fn.Name.Name
			}
			ast.Inspect(decl, func(n ast.Node) bool {
				sel, ok := n.(*ast.SelectorExpr)
				if !ok {
					return true
				}
				s, ok := info.Selections[sel]
				if !ok {
					return true
				}
				switch s.Obj() {
				case publish:
					sends = append(sends, at)
				case plan:
					plans = append(plans, at)
				case uncertain:
					reads = append(reads, at)
				}
				return true
			})
		}
	}
	for _, list := range []*[]string{&sends, &plans, &reads} {
		sort.Strings(*list)
		*list = slices.Compact(*list)
	}
	return sends, plans, reads
}

// outOfPlace returns what whereDone found where it may not be done.
// Besides uncertain.go, the map is read by mark (which writes the marks),
// by the command that resolves a path (the user's decision; the engine's
// placement block there marks what ended uncertain), and by carry, which
// hands it on to the record of the next revision as it is.
func outOfPlace(sends, plans, reads []string) []string {
	var out []string
	for _, at := range sends {
		if at != "uncertain.go offer" {
			out = append(out, "sends content: "+at)
		}
	}
	for _, at := range plans {
		if at != "uncertain.go planFor" {
			out = append(out, "plans: "+at)
		}
	}
	allowed := map[string]bool{"sync.go mark": true, "manage.go resolve": true, "ledger.go carry": true}
	for _, at := range reads {
		if !strings.HasPrefix(at, "uncertain.go ") && !allowed[at] {
			out = append(out, "reads the map of what waits: "+at)
		}
	}
	return out
}

func TestR6S9TheRecordIsAskedInOnePlaceByWhatItIs(t *testing.T) {
	t.Parallel()
	for _, goos := range []string{"darwin", "linux", "windows", "freebsd"} {
		fset, files := sourcesFor(t, goos)
		sends, plans, reads := whereDone(t, fset, files)
		for _, wrong := range outOfPlace(sends, plans, reads) {
			t.Errorf("%s: %s; ask uncertain.go (offer, planFor, waits, waiting, waitingAmong, noneWaits, lastFound, settled)", goos, wrong)
		}
		// What the check is to find is found where it is: else it no
		// longer reads the package as it is written.
		if !slices.Equal(sends, []string{"uncertain.go offer"}) || !slices.Equal(plans, []string{"uncertain.go planFor"}) || !slices.Contains(reads, "uncertain.go waits") {
			t.Errorf("%s: sends %v, plans %v, reads %v: the check does not find what is there", goos, sends, plans, reads)
		}
	}
}

// Each of these, added to the package, is found: the ways round the
// check by names that the fifth review named, and two more.
func TestR6S9TheCheckFindsWhatHidesUnderAnotherName(t *testing.T) {
	t.Parallel()
	for name, src := range map[string]string{
		"a Source held in a variable":       `func zz(s *Syncer) { src := s.o.Source; _, _ = src.Publish(nil, "", "", nil) }`,
		"Publish taken as a method value":   `func zz(s *Syncer) { send := s.o.Source.Publish; _ = send }`,
		"tree.plan taken as a method value": `func zz(t tree) { p := t.plan; _ = p }`,
		"a method expression of plan":       `var zz = tree.plan`,
		"an alias of the map":               `func zz(l ledger) bool { u := l.Uncertain; _, ok := u["a.md"]; return ok }`,
		"the map handed on in a struct":     `func zz(l ledger) any { return struct{ m map[string]conflict }{l.Uncertain} }`,
	} {
		fset, files := sourcesFor(t, "linux")
		bad, err := parser.ParseFile(fset, "zz_bad.go", "package configsync\n"+src+"\n", parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		if wrong := outOfPlace(whereDone(t, fset, append(files, bad))); len(wrong) != 1 || !strings.Contains(wrong[0], "zz_bad.go") {
			t.Errorf("%s: found %v, want the one in zz_bad.go", name, wrong)
		}
	}
}
