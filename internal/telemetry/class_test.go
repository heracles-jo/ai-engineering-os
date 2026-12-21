package telemetry

import (
	"context"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"io/fs"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"testing"

	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// What the text of a failure may hold: a path, a statement, a credential.
const private = "private-fixture /srv/aeos/config passphrase"

type sqlError struct{ state string }

func (e sqlError) Error() string    { return private + " (SQLSTATE " + e.state + ")" }
func (e sqlError) SQLState() string { return e.state }

type selfNamed struct{ code string }

func (e selfNamed) Error() string   { return private }
func (e selfNamed) LogCode() string { return e.code }

// ADR-024, M-2 of the review: a log tells the known causes apart, and says
// nothing of an error's own text.
func TestClass(t *testing.T) {
	_, missing := os.Open(filepath.Join(t.TempDir(), "none"))
	for name, tt := range map[string]struct {
		err  error
		want string
	}{
		"the head is not in the repository": {WithCode(errors.New(private), CodeHeadMissing), "store.head_missing"},
		"a commit of a rollback is missing": {WithCode(errors.New(private), CodeCommitMissing), "store.commit_missing"},
		"the scan failed":                   {fmt.Errorf("%w: gitleaks said %s", WithCode(errors.New("scan"), CodeScanFailed), private), "scan.failed"},
		"the scan ran out of time":          {WithCode(fmt.Errorf("%w: late", WithCode(errors.New("scan"), CodeScanFailed)), CodeScanTimeout), "scan.timeout"},
		"a named cause, joined":             {errors.Join(WithCode(errors.New("scan"), CodeScanFailed), errors.New(private)), "scan.failed"},
		"a named cause that was cancelled":  {WithCode(fmt.Errorf("git: %w", context.Canceled), CodeGitFailed), "git.failed"},
		"cancelled":                         {fmt.Errorf("%s: %w", private, context.Canceled), "cancelled"},
		"out of time":                       {fmt.Errorf("%s: %w", private, context.DeadlineExceeded), "timeout"},
		"the end of a stream":               {fmt.Errorf("%s: %w", private, io.EOF), "eof"},
		"too many connections":              {fmt.Errorf("%s: %w", private, sqlError{"53300"}), "db.53300"},
		"a deadlock":                        {sqlError{"40P01"}, "db.40P01"},
		"an SQLSTATE that is none":          {sqlError{"x y'z"}, "db"},
		"an SQLSTATE that is too long":      {sqlError{"53300" + private}, "db"},
		"the gateway has no such revision":  {status.Error(codes.NotFound, private), "rpc.NotFound"},
		"the gateway is not there":          {fmt.Errorf("fetch: %w", status.Error(codes.Unavailable, private)), "rpc.Unavailable"},
		"a gRPC code that is none":          {status.Error(codes.Code(99), private), "rpc"},
		"no connection":                     {&net.OpError{Op: "dial", Net: "tcp", Err: errors.New(private)}, "net"},
		"no such host":                      {&net.DNSError{Err: private, Name: private}, "net"},
		"no permission":                     {&fs.PathError{Op: "open", Path: private, Err: syscall.EACCES}, "fs.permission"},
		"not there":                         {missing, "fs.not_found"},
		"the disk is full":                  {&fs.PathError{Op: "write", Path: private, Err: syscall.ENOSPC}, "fs.no_space"},
		"a rename onto a full disk":         {&os.LinkError{Op: "rename", Old: private, New: private, Err: syscall.ENOSPC}, "fs.no_space"},
		"a read-only volume":                {&fs.PathError{Op: "mkdir", Path: private, Err: syscall.EROFS}, "fs.read_only"},
		"another fault of a file":           {&fs.PathError{Op: "read", Path: private, Err: syscall.EIO}, "fs.other"},
		"anything else":                     {errors.New(private), "internal"},
		"a code that is not in the list":    {WithCode(errors.New("x"), private), "internal"},
		"an error that names itself":        {selfNamed{private}, "internal"},
		"an unknown name over a known kind": {WithCode(sqlError{"53300"}, "db.made_up"), "db.53300"},
	} {
		got := Class(tt.err)
		if got != tt.want {
			t.Errorf("%s: Class = %q, want %q", name, got, tt.want)
		}
		if !classForm.MatchString(got) {
			t.Errorf("%s: %q is not in the form of a class", name, got)
		}
	}
}

func discard() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

var classForm = regexp.MustCompile(`^[a-z]+(\.[A-Za-z0-9_]{1,24})?$`)

// A code changes what the log says and nothing else.
func TestWithCode(t *testing.T) {
	if WithCode(nil, CodeScanFailed) != nil {
		t.Fatal("no error became one")
	}
	sentinel := errors.New("the sentinel")
	err := WithCode(fmt.Errorf("wrapped: %w", sentinel), CodeHeadMissing)
	if err.Error() != "wrapped: the sentinel" || !errors.Is(err, sentinel) {
		t.Fatalf("the error changed: %v", err)
	}
	// A coded sentinel is still found by errors.Is, through a wrap and a join.
	coded := WithCode(sentinel, CodeScanFailed)
	if !errors.Is(fmt.Errorf("%w: more", coded), coded) || !errors.Is(errors.Join(coded, io.EOF), coded) {
		t.Fatal("a coded sentinel is not found")
	}
}

// once answers with an allowed code the first time it is asked and with
// its text after that.
type once struct{ asked *int }

func (e once) Error() string { return private }
func (e once) LogCode() string {
	*e.asked++
	if *e.asked == 1 {
		return CodeGitFailed
	}
	return private
}

// What Class checked is what it returns: the code is asked for once.
func TestClassAsksForTheCodeOnce(t *testing.T) {
	asked := 0
	if got := Class(once{&asked}); got != CodeGitFailed || asked != 1 {
		t.Fatalf("Class asked %d times and says %q", asked, got)
	}
}

// docs/runbooks/RECOVERY.md tells the operator what each class means. A
// class the runbook does not name is one the operator cannot act on.
//
// The classes are read from class.go (every string constant of the file),
// not listed here again, and are held against the first column of the
// table under "log의 오류 분류": a class without a row fails, and so does a
// row without a class. What the rows say of each class is not checked.
func TestTheRunbookNamesEveryClass(t *testing.T) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "class.go", nil, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	classes := map[string]bool{}
	ast.Inspect(file, func(n ast.Node) bool {
		decl, ok := n.(*ast.GenDecl)
		if !ok || decl.Tok != token.CONST {
			return true
		}
		for _, spec := range decl.Specs {
			for _, value := range spec.(*ast.ValueSpec).Values {
				lit, ok := value.(*ast.BasicLit)
				if !ok || lit.Kind != token.STRING {
					t.Fatalf("%s: a constant of class.go is not a plain string", fset.Position(value.Pos()))
				}
				class, err := strconv.Unquote(lit.Value)
				if err != nil {
					t.Fatal(err)
				}
				classes[class] = true
			}
		}
		return false
	})
	// The two that carry a checked value are written with what follows.
	for short, long := range map[string]string{classDB: classDB + ".<SQLSTATE>", classRPC: classRPC + ".<code>"} {
		if !classes[short] {
			t.Fatalf("class.go has no class %q", short)
		}
		delete(classes, short)
		classes[long] = true
	}
	for code := range named {
		if !classes[code] {
			t.Errorf("the named cause %q is not a constant of class.go", code)
		}
	}
	if len(classes) != len(named)+12 {
		t.Errorf("class.go has %d classes: %d named causes and 12 by the kind of the error are expected", len(classes), len(named))
	}

	raw, err := os.ReadFile(filepath.Join("..", "..", "docs", "runbooks", "RECOVERY.md"))
	if err != nil {
		t.Fatal(err)
	}
	_, section, found := strings.Cut(string(raw), "\n## log의 오류 분류")
	if !found {
		t.Fatal("the runbook has no section on the classes")
	}
	section, _, _ = strings.Cut(section, "\n## ")
	if !strings.Contains(section, "`errorClass`") {
		t.Error("the runbook does not say where a class is found")
	}
	rows := map[string]bool{}
	for _, line := range strings.Split(section, "\n") {
		cells := strings.Split(line, "|")
		if len(cells) < 4 || !strings.HasPrefix(line, "| `") {
			continue
		}
		class := strings.Trim(strings.TrimSpace(cells[1]), "`")
		if rows[class] {
			t.Errorf("the runbook's table has two rows for `%s`", class)
		}
		rows[class] = true
	}
	for class := range classes {
		if !rows[class] {
			t.Errorf("the runbook's table has no row for the class `%s`", class)
		}
	}
	for class := range rows {
		if class != "errorClass" && !classes[class] {
			t.Errorf("the runbook's table has a row for `%s`, which is not a class", class)
		}
	}
}

// A request never continues a trace it was handed: the server makes its own.
func TestRequestStartsItsOwnTrace(t *testing.T) {
	log := discard()
	outer, end := Request(context.Background(), log)
	defer end()
	inner, finish := Request(outer, log)
	defer finish()
	if ID(inner) == ID(outer) || ID(inner) == "" {
		t.Fatalf("a request continued the trace it was given: %s", ID(inner))
	}
	remote := trace.ContextWithRemoteSpanContext(context.Background(), trace.SpanContextFromContext(outer))
	fromHeader, done := Request(remote, log)
	defer done()
	if ID(fromHeader) == ID(outer) {
		t.Fatal("a request continued a remote trace")
	}
}

// The method of a request is what the caller sent.
func TestMethod(t *testing.T) {
	for in, want := range map[string]string{"GET": "GET", "POST": "POST", "DELETE": "DELETE", "get": "other", private: "other", "": "other"} {
		if got := Method(in); got != want {
			t.Errorf("Method(%q) = %q, want %q", in, got, want)
		}
	}
}
