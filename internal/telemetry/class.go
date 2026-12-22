package telemetry

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"net"
	"os"
	"syscall"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Causes a part of the program names for the log (ADR-024). Each is a
// constant: none is made of an error's text, a path, a name or anything a
// request, a file or another process said. docs/runbooks/RECOVERY.md says
// what an operator does about each, and a test holds the two together.
const (
	// The scope's head revision names a commit its repository does not hold.
	CodeHeadMissing = "store.head_missing"
	// A revision of a rollback names a commit the repository does not hold.
	CodeCommitMissing = "store.commit_missing"
	// Whether the repository holds a commit could not be found out: git
	// failed, or the objects cannot be read. Nothing is known of the commit.
	CodeStoreUnreadable = "store.unreadable"
	// The secret scan did not end within its time.
	CodeScanTimeout = "scan.timeout"
	// The secret scan could not be done for another reason.
	CodeScanFailed = "scan.failed"
	// git ran and failed. What it wrote is not logged.
	CodeGitFailed = "git.failed"
)

// The classes Class tells apart by the kind of the error.
const (
	classCancelled    = "cancelled"
	classTimeout      = "timeout"
	classEOF          = "eof"
	classDB           = "db"  // "db." and the five characters of the SQLSTATE follow
	classRPC          = "rpc" // "rpc." and the name of the gRPC code follow
	classFSPermission = "fs.permission"
	classFSNotFound   = "fs.not_found"
	classFSNoSpace    = "fs.no_space"
	classFSReadOnly   = "fs.read_only"
	classFSOther      = "fs.other"
	classNet          = "net"
	classInternal     = "internal"
)

var named = map[string]bool{
	CodeHeadMissing: true, CodeCommitMissing: true, CodeStoreUnreadable: true, CodeScanTimeout: true, CodeScanFailed: true, CodeGitFailed: true,
}

type coded struct {
	error
	code string
}

func (c *coded) Unwrap() error   { return c.error }
func (c *coded) LogCode() string { return c.code }

// WithCode marks err with the cause the log says in place of its text. The
// error's own text and what it wraps stay as they are. code is one of the
// constants above: Class does not repeat anything else.
func WithCode(err error, code string) error {
	if err == nil {
		return nil
	}
	return &coded{err, code}
}

// Class is what a log says of an error: never its text, which may quote a
// request, a file, a path or what another program wrote. The outermost
// named cause comes first, then what the error's type says. An SQLSTATE and
// a gRPC code are taken only in their fixed form.
func Class(err error) string {
	var cause interface{ LogCode() string }
	if errors.As(err, &cause) {
		// Asked once: what was checked is what is returned.
		if code := cause.LogCode(); named[code] {
			return code
		}
	}
	var db interface{ SQLState() string }
	var rpc interface{ GRPCStatus() *status.Status }
	var path *fs.PathError
	var link *os.LinkError
	var call *os.SyscallError
	var op *net.OpError
	var dns *net.DNSError
	switch {
	case errors.Is(err, context.Canceled):
		return classCancelled
	case errors.Is(err, context.DeadlineExceeded):
		return classTimeout
	case errors.Is(err, io.EOF):
		return classEOF
	case errors.As(err, &db):
		if state := db.SQLState(); sqlState(state) {
			return classDB + "." + state
		}
		return classDB
	case errors.As(err, &rpc):
		if code := rpc.GRPCStatus().Code(); code <= codes.Unauthenticated {
			return classRPC + "." + code.String()
		}
		return classRPC
	case errors.As(err, &op), errors.As(err, &dns):
		return classNet
	case errors.Is(err, fs.ErrPermission):
		return classFSPermission
	case errors.Is(err, fs.ErrNotExist):
		return classFSNotFound
	case errors.Is(err, syscall.ENOSPC):
		return classFSNoSpace
	case errors.Is(err, syscall.EROFS):
		return classFSReadOnly
	case errors.As(err, &path), errors.As(err, &link), errors.As(err, &call):
		return classFSOther
	default:
		return classInternal
	}
}

func sqlState(s string) bool {
	if len(s) != 5 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if c := s[i]; (c < '0' || c > '9') && (c < 'A' || c > 'Z') {
			return false
		}
	}
	return true
}
