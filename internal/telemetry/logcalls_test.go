package telemetry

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
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// ADR-024, limit 7: what keeps the text of an error out of the log is the
// way each call is written, and nothing at run time. This reads the calls,
// with their types (go/types over what `go list -export` built).
//
// In the program's own code (cmd, internal; not the tests) no call into
// log/slog or the standard log package has, anywhere among its arguments,
// a value that is an error: not the error itself, and so not err.Error()
// either, whatever the variable or the logger is called. The one way an
// error goes in is through a function that answers with a fixed word, named
// below by its package and name.
//
// A call is read where the function is named. So that none goes round the
// reading, a function or method of those two packages is not used as a
// value either (say := logger.Error, and then say(...)): it is called where
// it is named, or the test fails.
//
// What this does not see: text that was taken out of an error before the
// call (text := err.Error(), and then text), a value that is no error (what
// a request, a file or another program said), output that is not a log
// call (fmt to standard error, what cobra prints of a command's error), and
// a call through a type or an interface of the program's own that has a
// logger behind it.
const module = "github.com/heracles-jo/ai-engineering-os"

// These take an error and answer with a class (Class), a gRPC code
// (status.Code) or one of a few fixed sentences.
var fixedWords = map[string]bool{
	module + "/internal/telemetry.Class":           true,
	"google.golang.org/grpc/status.Code":           true,
	module + "/internal/worker.describe":           true,
	module + "/internal/gateway.certificateReason": true,
	module + "/internal/configrepo.auditFailure":   true,
}

var errorType = types.Universe.Lookup("error").Type().Underlying().(*types.Interface)

// function returns the function or method a call calls, when it is one
// that was declared (not a conversion, a builtin or a value).
func function(info *types.Info, call *ast.CallExpr) *types.Func {
	var id *ast.Ident
	switch f := ast.Unparen(call.Fun).(type) {
	case *ast.Ident:
		id = f
	case *ast.SelectorExpr:
		id = f.Sel
	default:
		return nil
	}
	fn, _ := info.Uses[id].(*types.Func)
	return fn
}

func name(fn *types.Func) string {
	if fn == nil || fn.Pkg() == nil {
		return ""
	}
	if recv := fn.Type().(*types.Signature).Recv(); recv != nil {
		return "" // a method: none is in fixedWords
	}
	return fn.Pkg().Path() + "." + fn.Name()
}

func logs(fn *types.Func) bool {
	return fn != nil && fn.Pkg() != nil && (fn.Pkg().Path() == "log/slog" || fn.Pkg().Path() == "log")
}

// errorsInLogCalls returns the number of log calls in the files, the
// positions of those that carry an error, and the positions where a
// function of the log is not called but used as a value.
func errorsInLogCalls(fset *token.FileSet, info *types.Info, files []*ast.File) (calls int, at, values []token.Position) {
	for _, file := range files {
		called := map[*ast.Ident]bool{}
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			fn := function(info, call)
			if !logs(fn) {
				return true
			}
			switch f := ast.Unparen(call.Fun).(type) {
			case *ast.Ident:
				called[f] = true
			case *ast.SelectorExpr:
				called[f.Sel] = true
			}
			calls++
			carries := false
			for _, arg := range call.Args {
				ast.Inspect(arg, func(n ast.Node) bool {
					expr, ok := n.(ast.Expr)
					if !ok {
						return true
					}
					if inner, ok := expr.(*ast.CallExpr); ok && fixedWords[name(function(info, inner))] {
						return false
					}
					if tv, ok := info.Types[expr]; ok && tv.IsValue() && tv.Type != nil && types.Implements(tv.Type, errorType) {
						carries = true
					}
					return true
				})
			}
			if carries {
				at = append(at, fset.Position(call.Pos()))
			}
			return true
		})
		// Every other place one of those functions is named: it is a
		// value there, and what is later given to it is not read above.
		ast.Inspect(file, func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok && !called[id] {
				if fn, _ := info.Uses[id].(*types.Func); logs(fn) {
					values = append(values, fset.Position(id.Pos()))
				}
			}
			return true
		})
	}
	return calls, at, values
}

type listed struct {
	ImportPath string
	Dir        string
	GoFiles    []string
	Export     string
	Standard   bool
}

func TestNoLogCallCarriesAnError(t *testing.T) {
	// Everything cmd and internal are made of, compiled: the types of what
	// they import are read from there.
	list := exec.Command("go", "list", "-export", "-deps", "-json=ImportPath,Dir,GoFiles,Export,Standard", "./cmd/...", "./internal/...")
	list.Dir = filepath.Join("..", "..")
	var stderr bytes.Buffer
	list.Stderr = &stderr
	raw, err := list.Output()
	if err != nil {
		t.Fatalf("go list: %v\n%s", err, stderr.String())
	}
	exports := map[string]string{}
	var own []listed
	for dec := json.NewDecoder(bytes.NewReader(raw)); ; {
		var p listed
		if err := dec.Decode(&p); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			t.Fatal(err)
		}
		exports[p.ImportPath] = p.Export
		if strings.HasPrefix(p.ImportPath, module+"/cmd/") || strings.HasPrefix(p.ImportPath, module+"/internal/") {
			own = append(own, p)
		}
	}
	fset := token.NewFileSet()
	imports := importer.ForCompiler(fset, "gc", func(path string) (io.ReadCloser, error) {
		if exports[path] == "" {
			return nil, fmt.Errorf("no export data for %s", path)
		}
		return os.Open(exports[path])
	})
	check := func(path string, files []*ast.File) *types.Info {
		t.Helper()
		info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Uses: map[*ast.Ident]types.Object{}}
		if _, err := (&types.Config{Importer: imports}).Check(path, fset, files, info); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		return info
	}

	// The reading itself: what it must find and what it must let pass.
	// Class here is the sample's own function, which says what it likes:
	// only the functions of fixedWords are let through, by package.
	const sample = `package sample

import (
	"context"
	"errors"
	"fmt"
	"log"
	"log/slog"
)

type failure struct{}

func (*failure) Error() string { return "" }

func Class(err error) string { return err.Error() }

func f(ctx context.Context, l *slog.Logger, err error, failed *failure, n int) error {
	l.Info("a", "n", n, "text", fmt.Sprint(n))
	slog.Default().Warn("b", "known", errors.Is(nil, nil))
	l.Warn("c", "error", err.Error())
	l.Error("d", "error", err)
	l.Error("e", "error", failed)
	slog.Default().Warn("f", "why", fmt.Sprintf("%v", err))
	l.With("cause", ctx.Err()).Info("g")
	l.Debug("h", slog.Any("error", err))
	slog.Warn("i", "error", Class(err))
	log.Printf("j %v", err)
	say := l.Error
	say("k", "error", err)
	warn, printf := slog.Warn, log.Printf
	warn("l", "error", err)
	printf("m %v", err)
	func(to func(*slog.Logger, string, ...any)) { to(l, "n", "error", err) }((*slog.Logger).Info)
	func(to func(string, ...any)) { to("o", "error", err) }(l.Warn)
	return fmt.Errorf("x: %w", err)
}
`
	file, err := parser.ParseFile(fset, "sample.go", sample, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	calls, at, values := errorsInLogCalls(fset, check("sample", []*ast.File{file}), []*ast.File{file})
	lineOf := func(at []token.Position) []int {
		var lines []int
		for _, p := range at {
			lines = append(lines, p.Line)
		}
		return lines
	}
	// Lines 18 and 19 pass. l.With(...).Info, slog.Default().Warn and a
	// call with slog.Any in it are two calls each; of the last, both carry
	// the error.
	if lines, want := lineOf(at), []int{20, 21, 22, 23, 24, 25, 25, 26, 27}; calls != 14 || !reflect.DeepEqual(lines, want) {
		t.Fatalf("the sample: %d calls, errors on lines %v, want %v", calls, lines, want)
	}
	// From line 28 on the error goes to a function of the log that was
	// made a value first: a method of a logger, the functions of the two
	// packages, a method named by its type, and a method handed to another
	// function. None of the calls is read; each of the values is found.
	if lines, want := lineOf(values), []int{28, 30, 30, 33, 34}; !reflect.DeepEqual(lines, want) {
		t.Fatalf("the sample: a function of the log is a value on lines %v, want %v", lines, want)
	}

	total := 0
	for _, p := range own {
		var files []*ast.File
		for _, name := range p.GoFiles {
			file, err := parser.ParseFile(fset, filepath.Join(p.Dir, name), nil, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			files = append(files, file)
		}
		calls, at, values := errorsInLogCalls(fset, check(p.ImportPath, files), files)
		total += calls
		for _, pos := range at {
			t.Errorf("%s: a log call carries an error or its text; say telemetry.Class(err) (ADR-024)", pos)
		}
		for _, pos := range values {
			t.Errorf("%s: a function of the log is used as a value; call it where it is named, so that what it is given is read (ADR-024)", pos)
		}
	}
	// A reading that finds no calls holds nothing.
	if total < 50 {
		t.Errorf("only %d log calls were read under cmd and internal", total)
	}
	t.Logf("%d packages, %d log calls read", len(own), total)
}
