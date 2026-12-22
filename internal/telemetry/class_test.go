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

// tableCells returns the cells of a line of a table that is written as the
// runbook writes its table: the line begins and ends with "|".
func tableCells(line string) ([]string, bool) {
	line = strings.TrimSpace(line)
	if len(line) < 2 || !strings.HasPrefix(line, "|") || !strings.HasSuffix(line, "|") {
		return nil, false
	}
	cells := strings.Split(line[1:len(line)-1], "|")
	for i := range cells {
		cells[i] = strings.TrimSpace(cells[i])
	}
	return cells, true
}

// ruleCell is a cell of the rule under the head of a table.
var ruleCell = regexp.MustCompile(`^:?-+:?$`)

// tableRule reports whether line is the rule under the head of some table,
// however that table is written: bars and dashes and nothing else.
func tableRule(line string) bool {
	line = strings.TrimSpace(line)
	return strings.Contains(line, "|") && strings.Contains(line, "-") && strings.Trim(line, "|-: \t") == ""
}

// tableRows returns the first cell of every row of the one table in the
// section. The table is the line headed `errorClass`, the rule on the very
// next line, cell for cell, and every line from there to the first empty
// one. No line of it is passed over for the way it is written (the third
// review's L-11, the fourth's L-17): each begins and ends with "|", has as
// many cells as the head, and has for its first cell a class written as
// code and nothing else, or reading the table fails. So does it when the
// section holds anything else that is a table or a line of one: a second
// rule, or a line that begins with "|" outside the table.
func tableRows(section string) (map[string]bool, error) {
	lines := strings.Split(section, "\n")
	head, heads := 0, 0
	for i, line := range lines {
		if cells, ok := tableCells(line); ok && cells[0] == "`errorClass`" {
			head, heads = i, heads+1
		}
	}
	if heads != 1 {
		return nil, fmt.Errorf("the section on the classes has %d tables headed `errorClass`, want one", heads)
	}
	width, _ := tableCells(lines[head])
	rule := []string(nil)
	if head+1 < len(lines) {
		rule, _ = tableCells(lines[head+1])
	}
	if len(rule) != len(width) {
		return nil, fmt.Errorf("the head of the runbook's table is not followed by a rule of its %d cells", len(width))
	}
	for _, cell := range rule {
		if !ruleCell.MatchString(cell) {
			return nil, fmt.Errorf("the head of the runbook's table is not followed by its rule: %s", lines[head+1])
		}
	}
	rows, end := map[string]bool{}, head+2
	for ; end < len(lines) && strings.TrimSpace(lines[end]) != ""; end++ {
		line := lines[end]
		cells, ok := tableCells(line)
		if !ok || len(cells) != len(width) {
			return nil, fmt.Errorf("the runbook's table has a line that is not a row of %d cells between bars: %s", len(width), line)
		}
		first := cells[0]
		switch class := strings.Trim(first, "`"); {
		case first != "`"+class+"`" || class == "" || strings.ContainsAny(class, "` "):
			return nil, fmt.Errorf("the runbook's table has a row whose first cell is not one class written as code: %s", line)
		case rows[class]:
			return nil, fmt.Errorf("the runbook's table has two rows for `%s`", class)
		default:
			rows[class] = true
		}
	}
	for i, line := range lines {
		if (i < head || i >= end) && (strings.HasPrefix(strings.TrimSpace(line), "|") || tableRule(line)) {
			return nil, fmt.Errorf("the section on the classes has a line of a table outside its one table: %s", line)
		}
	}
	return rows, nil
}

// A line of the table is read however it is written (the third review's
// L-11, the fourth's L-17): one that names its class without the marks of
// code, names nothing, has no bar before it, or is a second rule, is not
// passed over.
func TestTheRunbooksTableIsReadWhole(t *testing.T) {
	const (
		title = "words\n\n| `errorClass` | 뜻 | 볼 곳 |\n"
		head  = title + "|---|---|---|\n"
	)
	for name, table := range map[string]string{
		"a table of two rows":                 head + "| `net` | a | b |\n| `fs.other` | c | d |\n\nmore words | with a bar\n",
		"a rule that says how to align":       title + "| :--- | :-: | --: |\n| `net` | a | b |\n| `fs.other` | c | d |\n",
		"lines that are set in":               title + "  |---|---|---|\n  | `net` | a | b |\n | `fs.other` | c | d |\n",
		"a table the section ends with":       head + "| `net` | a | b |\n| `fs.other` | c | d |",
		"words with a dash and a bar in them": head + "| `net` | a | b |\n| `fs.other` | c | d |\n\nnot a rule - but | words\n",
	} {
		if rows, err := tableRows(table); err != nil || len(rows) != 2 || !rows["net"] || !rows["fs.other"] {
			t.Errorf("%s: %v, %v", name, rows, err)
		}
	}
	for name, table := range map[string]string{
		"a class without the marks of code":     head + "| `net` | a | b |\n| fs.gone | c | d |\n",
		"a row that begins with a space":        head + "| `net` | a | b |\n |  fs.gone | c | d |\n",
		"a first cell with more in it":          head + "| `net` | a | b |\n| `fs.other` or `fs.gone` | c | d |\n",
		"an empty first cell":                   head + "| `net` | a | b |\n| | c | d |\n",
		"a row of one cell":                     head + "| `net` | a | b |\n| fs.gone\n",
		"the same class twice":                  head + "| `net` | a | b |\n| `net` | c | d |\n",
		"no table":                              "words\n",
		"two tables":                            head + "| `net` | a | b |\n\n" + head,
		"a row without a bar before it":         head + "| `net` | a | b |\nfs.gone | c | d |\n",
		"a class without a bar before it":       head + "| `net` | a | b |\n`fs.gone` | c | d |\n",
		"a row without a bar after it":          head + "| `net` | a | b |\n| `fs.gone` | c | d\n",
		"a row whose first cell is a dash":      head + "| `net` | a | b |\n| - | c | d |\n",
		"a row whose first cell is a colon":     head + "| `net` | a | b |\n| : | c | d |\n",
		"a second rule":                         head + "| `net` | a | b |\n|---|---|---|\n| `fs.other` | c | d |\n",
		"a row of fewer cells":                  head + "| `net` | a | b |\n| `fs.other` | c |\n",
		"a row of more cells":                   head + "| `net` | a | b |\n| `fs.other` | c | d | e |\n",
		"no rule":                               title + "| `net` | a | b |\n",
		"a rule of fewer cells":                 title + "|---|---|\n| `net` | a | b |\n",
		"a rule with a cell that is none":       title + "|---| x |---|\n| `net` | a | b |\n",
		"a rule with a cell of colons":          title + "|---| :: |---|\n| `net` | a | b |\n",
		"a rule that is not the next line":      title + "\n|---|---|---|\n| `net` | a | b |\n",
		"nothing under the head":                "words\n\n| `errorClass` | 뜻 | 볼 곳 |",
		"a row after an empty line":             head + "| `net` | a | b |\n\n| `fs.gone` | c | d |\n",
		"a row before the table":                "| `fs.gone` | c | d |\n\n" + head + "| `net` | a | b |\n",
		"another table, written without bars":   head + "| `net` | a | b |\n\nclass | 뜻\n--- | ---\nfs.gone | c\n",
		"another table, written with its bars":  head + "| `net` | a | b |\n\n| class | 뜻 |\n|---|---|\n| `fs.gone` | c |\n",
		"another table above, without its bars": "class | 뜻\n:-- | --:\nfs.gone | c\n\n" + head + "| `net` | a | b |\n",
	} {
		if rows, err := tableRows(table); err == nil {
			t.Errorf("%s: the table was read as %v", name, rows)
		}
	}
}

// docs/runbooks/RECOVERY.md tells the operator what each class means. A
// class the runbook does not name is one the operator cannot act on.
//
// The classes are read from class.go (every string constant of the file),
// not listed here again, and are held against the first column of the
// table under "log의 오류 분류": a class without a row fails, and so does a
// row without a class. The section holds that one table and every line of
// it is read (tableRows). What the rows say of each class is not checked.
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
	rows, err := tableRows(section)
	if err != nil {
		t.Fatal(err)
	}
	for class := range classes {
		if !rows[class] {
			t.Errorf("the runbook's table has no row for the class `%s`", class)
		}
	}
	for class := range rows {
		if !classes[class] {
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
