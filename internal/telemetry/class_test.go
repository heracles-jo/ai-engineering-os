package telemetry

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"regexp"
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

// docs/runbooks/RECOVERY.md tells the operator what each class means. A
// class the runbook does not name is one the operator cannot act on.
func TestTheRunbookNamesEveryClass(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "docs", "runbooks", "RECOVERY.md"))
	if err != nil {
		t.Fatal(err)
	}
	runbook := string(raw)
	classes := []string{
		classCancelled, classTimeout, classEOF, classDB + ".<SQLSTATE>", classRPC + ".<code>", classFSPermission,
		classFSNotFound, classFSNoSpace, classFSReadOnly, classFSOther, classNet, classInternal,
	}
	for code := range named {
		classes = append(classes, code)
	}
	for _, class := range classes {
		if !strings.Contains(runbook, "`"+class+"`") {
			t.Errorf("the runbook does not name the class `%s`", class)
		}
	}
	if !strings.Contains(runbook, "errorClass") {
		t.Error("the runbook does not say where a class is found")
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
