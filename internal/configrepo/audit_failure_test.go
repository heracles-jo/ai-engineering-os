package configrepo

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

// ADR-024 decision 35: auditFailure, which the log of a refusal that could
// not be audited carries, answers with one of a fixed set of words and
// nothing of the error's text; internal/telemetry's TestNoLogCallCarriesAnError
// lets it through on that ground.
func TestAuditFailureIsAWordOfAFixedSet(t *testing.T) {
	const secret = "private-fixture"
	words := regexp.MustCompile(`^(isolation|timeout|canceled|other|sqlstate_[0-9A-Z]{5})$`)
	for err, want := range map[error]string{
		fmt.Errorf("x %s: %w", secret, errUnverifiedIsolation):   "isolation",
		fmt.Errorf("x %s: %w", secret, context.DeadlineExceeded): "timeout",
		fmt.Errorf("x %s: %w", secret, context.Canceled):         "canceled",
		&pgconn.PgError{Code: "40001", Message: secret}:          "sqlstate_40001",
		&pgconn.PgError{Code: "4000" + secret, Message: secret}:  "other",
		&pgconn.PgError{Code: "4000a", Message: secret}:          "other",
		errors.New(secret): "other",
		fmt.Errorf("wrapped: %w", &pgconn.PgError{Code: "23505", Detail: secret}): "sqlstate_23505",
	} {
		got := auditFailure(err)
		if got != want || !words.MatchString(got) || strings.Contains(got, secret) {
			t.Errorf("auditFailure(%v) = %q, want %q", err, got, want)
		}
	}
}
