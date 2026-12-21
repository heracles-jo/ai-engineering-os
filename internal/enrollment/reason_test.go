package enrollment

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"testing"
)

// ADR-024: why a certificate was refused goes into the gateway's log as it
// is. So it is one of the sentences this package wrote down, never
// something made of a certificate, the registry or an error. The type
// reason keeps a string put together at run time out of reject at compile
// time; this reads the source for the ways around the type: a conversion
// to reason, a rejection made without reject, a constant that is not a
// plain string.
func TestARefusalIsOneOfTheFixedSentences(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	sentences := map[string]bool{} // the constants of type reason
	used := map[string]bool{}
	made := 0 // rejection{...}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, e.Name(), nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(file, func(n ast.Node) bool {
			at := func(n ast.Node) string { return fset.Position(n.Pos()).String() }
			switch x := n.(type) {
			case *ast.ValueSpec:
				if typ, ok := x.Type.(*ast.Ident); ok && typ.Name == "reason" {
					for i, name := range x.Names {
						if lit, ok := x.Values[i].(*ast.BasicLit); !ok || lit.Kind != token.STRING {
							t.Errorf("%s: the reason %s is not a plain string", at(x), name.Name)
						}
						sentences[name.Name] = true
					}
				}
			case *ast.CompositeLit:
				if typ, ok := x.Type.(*ast.Ident); ok && typ.Name == "rejection" {
					made++
				}
			case *ast.CallExpr:
				fn, ok := x.Fun.(*ast.Ident)
				switch {
				case ok && fn.Name == "reason":
					t.Errorf("%s: something is converted to a reason", at(x))
				case ok && fn.Name == "reject":
					arg, ok := x.Args[0].(*ast.Ident)
					if !ok {
						t.Errorf("%s: reject is not given one of the reasons by name", at(x))
						break
					}
					used[arg.Name] = true
				}
			}
			return true
		})
	}
	if made != 1 {
		t.Errorf("a rejection is made in %d places; reject is the one", made)
	}
	if len(sentences) != 9 {
		t.Errorf("%d reasons; the runbook and ADR-024 say nine", len(sentences))
	}
	for name := range used {
		if !sentences[name] {
			t.Errorf("reject is given %s, which is not one of the reasons", name)
		}
	}
	for name := range sentences {
		if !used[name] {
			t.Errorf("the reason %s is given to no reject", name)
		}
	}
}
