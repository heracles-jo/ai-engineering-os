package configsync

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// The cause the fourth review named for Codex R4-H6, R4-M1 and Claude
// R4-M2 (cause C2 of the fifth correction): each consumer of the record
// asked for itself whether a path waits for the user, and the ones that
// did not ask were the findings. The consumers ask in one place now
// (uncertain.go). This test reads the package as it is written and fails
// when one is added that does not: a second place that sends, a second
// place that plans, or a place that reads the map of what waits for
// itself.

// sources parses the files of the package that are no tests.
func sources(t *testing.T) (*token.FileSet, map[string]*ast.File) {
	t.Helper()
	names, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	files := map[string]*ast.File{}
	for _, name := range names {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		src, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		f, err := parser.ParseFile(fset, name, src, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		files[name] = f
	}
	if len(files) == 0 {
		t.Fatal("no source of the package was found")
	}
	return fset, files
}

// selects says whether e is a selection of the field or method name.
func selects(e ast.Expr, name string) bool {
	sel, ok := e.(*ast.SelectorExpr)
	return ok && sel.Sel.Name == name
}

func TestR5S2TheRecordIsAskedInOnePlace(t *testing.T) {
	t.Parallel()
	_, files := sources(t)
	// Where each thing is done: "file func".
	var sends, plans, reads []string
	for name, f := range files {
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			at := name + " " + fn.Name.Name
			note := func(list *[]string) {
				if len(*list) == 0 || (*list)[len(*list)-1] != at {
					*list = append(*list, at)
				}
			}
			// The map of what waits, used as a map: indexed, ranged
			// over, measured, deleted from, or handed to a function.
			// (A journal's step has a field of the same name, which is
			// no map and is used in none of these ways.)
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.CallExpr:
					if sel, ok := n.Fun.(*ast.SelectorExpr); ok {
						if sel.Sel.Name == "Publish" && selects(sel.X, "Source") {
							note(&sends)
						}
						if sel.Sel.Name == "plan" {
							note(&plans)
						}
					}
					for _, arg := range n.Args {
						if selects(arg, "Uncertain") {
							note(&reads)
						}
					}
				case *ast.IndexExpr:
					if selects(n.X, "Uncertain") {
						note(&reads)
					}
				case *ast.RangeStmt:
					if selects(n.X, "Uncertain") {
						note(&reads)
					}
				}
				return true
			})
		}
	}
	for _, list := range []*[]string{&sends, &plans, &reads} {
		sort.Strings(*list)
	}
	if want := []string{"uncertain.go offer"}; !equalStrings(sends, want) {
		t.Errorf("content is sent to the Control Plane in %v; want it sent in %v alone, which sends nothing for a path that waits for the user", sends, want)
	}
	if want := []string{"uncertain.go planFor"}; !equalStrings(plans, want) {
		t.Errorf("tree.plan is called in %v; want it called in %v alone, which leaves the paths that wait for the user as they are", plans, want)
	}
	// Besides uncertain.go: mark writes the marks, and the command that
	// resolves a path ends one (the user's decision).
	allowed := map[string]bool{"sync.go mark": true, "manage.go resolve": true}
	for _, at := range reads {
		if !strings.HasPrefix(at, "uncertain.go ") && !allowed[at] {
			t.Errorf("%s reads the map of what waits for the user for itself; ask ledger.waits, waiting, waitingAmong or noneWaits (uncertain.go)", at)
		}
	}
	if len(reads) == 0 {
		t.Error("no use of the map of what waits was found: this test no longer reads the package as it is written")
	}
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// The check that stops a consumer that did not leave such a path out: the
// Syncer does not write the files of a revision at a path that waits, and
// does not send a commit that changes one.
func TestR5S2WhatDidNotAskIsStopped(t *testing.T) {
	t.Parallel()
	l := ledger{Uncertain: map[string]conflict{"a.md": {}}}
	if err := l.noneWaits("write", "b.md", "c.md"); err != nil {
		t.Fatalf("paths that do not wait were stopped: %v", err)
	}
	if err := l.noneWaits("write", "b.md", "a.md"); err == nil {
		t.Fatal("a path that waits was let through")
	}
	if got := l.waitingAmong(map[string]string{"a.md": "x", "b.md": "y"}); len(got) != 1 || got[0] != "a.md" {
		t.Fatalf("waitingAmong: %v", got)
	}

	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, map[string]string{"a.md": "A\n"})
	e.looks(2)
	e.uncertainAt(e.personal, "a.md", "unknown\n")
	rec := e.ledger(e.personal)
	attempts := e.plane.attempts
	if _, err := e.syncer.offer(t.Context(), &rec, proposed{Changes: map[string]string{"a.md": sha256Hex([]byte("unknown\n"))}}, []byte("a bundle")); err == nil {
		t.Fatal("a commit that changes a path that waits for the user was sent")
	}
	if e.plane.attempts != attempts {
		t.Fatal("the Control Plane was asked")
	}
	e.holds("personal/a.md", "unknown\n")
}
