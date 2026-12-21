package telemetry

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

// ADR-024, limit 7: what keeps the text of an error out of the log is the
// way each call is written, and nothing at run time. This reads the calls.
// In the program's own code a call on a logger has no error and no error's
// text among its arguments, other than inside a function that answers with
// a fixed word.
//
// It reads names, not types: an error held in a variable of another name,
// or text copied out of an error before the call, passes.
var (
	logMethods = map[string]bool{
		"Debug": true, "Info": true, "Warn": true, "Error": true, "Log": true, "LogAttrs": true, "With": true,
		"DebugContext": true, "InfoContext": true, "WarnContext": true, "ErrorContext": true,
	}
	loggerName = regexp.MustCompile(`(?i)^(s?log|logger)$`)
	errorName  = regexp.MustCompile(`^(err|\w*Err)$`)
	// These take an error and answer with a class (Class), a gRPC code
	// (status.Code) or a fixed sentence (describe in worker,
	// certificateReason in gateway).
	fixedWords = map[string]bool{"telemetry.Class": true, "Class": true, "status.Code": true, "describe": true, "certificateReason": true}
)

func isLogger(e ast.Expr) bool {
	switch x := e.(type) {
	case *ast.Ident:
		return loggerName.MatchString(x.Name)
	case *ast.SelectorExpr:
		return loggerName.MatchString(x.Sel.Name)
	case *ast.CallExpr: // log.With(...).Info(...)
		sel, ok := x.Fun.(*ast.SelectorExpr)
		return ok && logMethods[sel.Sel.Name] && isLogger(sel.X)
	}
	return false
}

func callee(c *ast.CallExpr) string {
	switch f := c.Fun.(type) {
	case *ast.Ident:
		return f.Name
	case *ast.SelectorExpr:
		if pkg, ok := f.X.(*ast.Ident); ok {
			return pkg.Name + "." + f.Sel.Name
		}
	}
	return ""
}

// errorsInLogCalls returns the number of calls on a logger in file and the
// lines of those that carry an error.
func errorsInLogCalls(fset *token.FileSet, file *ast.File) (calls int, lines []int) {
	ast.Inspect(file, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || !logMethods[sel.Sel.Name] || !isLogger(sel.X) {
			return true
		}
		calls++
		carries := false
		for _, arg := range call.Args {
			ast.Inspect(arg, func(n ast.Node) bool {
				switch x := n.(type) {
				case *ast.CallExpr:
					if fixedWords[callee(x)] {
						return false
					}
					if s, ok := x.Fun.(*ast.SelectorExpr); ok && s.Sel.Name == "Error" && len(x.Args) == 0 {
						carries = true
					}
				case *ast.Ident:
					if errorName.MatchString(x.Name) {
						carries = true
					}
				}
				return true
			})
		}
		if carries {
			lines = append(lines, fset.Position(call.Pos()).Line)
		}
		return true
	})
	return calls, lines
}

func TestNoLogCallCarriesAnError(t *testing.T) {
	// The reading itself: what it must find and what it must let pass.
	const sample = `package p
func f() {
	log.Warn("a", "errorClass", telemetry.Class(err))
	s.log.Error("b", "error", describe(err))
	log.Info("c", "n", len(errs), "epoch", epoch, "code", status.Code(err).String())
	log.Warn("d", "error", err.Error())
	h.log.Error("e", "error", err)
	logger.Info("f", "why", fmt.Sprintf("%v", undoErr))
	o.Logger.With("cause", ctx.Err()).Info("g")
	s.log.Debug("h", slog.Any("error", readErr))
	c.gateway.log.Error(what, "reason", failure.Error())
	t.Error(err)
	return fmt.Errorf("x: %w", err)
}`
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "sample.go", sample, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	if calls, lines := errorsInLogCalls(fset, file); calls != 10 || !reflect.DeepEqual(lines, []int{6, 7, 8, 9, 10, 11}) {
		t.Fatalf("the sample: %d calls, errors on lines %v", calls, lines)
	}

	total := 0
	for _, root := range []string{"../../cmd", "../../internal"} {
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return err
			}
			fset := token.NewFileSet()
			file, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
			if err != nil {
				return err
			}
			calls, lines := errorsInLogCalls(fset, file)
			total += calls
			for _, line := range lines {
				t.Errorf("%s:%d: a log call carries an error or its text; say telemetry.Class(err) (ADR-024)", path, line)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	// A reading that finds no calls holds nothing.
	if total < 50 {
		t.Errorf("only %d log calls were read under cmd and internal", total)
	}
	t.Logf("%d log calls read", total)
}
