package telemetry

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

func TestTraceBoundary(t *testing.T) {
	var b bytes.Buffer
	log := slog.New(slog.NewJSONHandler(&b, &slog.HandlerOptions{Level: slog.LevelDebug}))
	request, end := Request(context.Background(), log)
	ref := Reference(request)
	trace.SpanFromContext(request).SetAttributes(attribute.String("header", "private-fixture"))
	trace.SpanFromContext(request).RecordError(errors.New("private-fixture"))
	end()
	stream, finish := Stream(context.Background(), log, ref)
	finish()
	if len(ref) != 49 || ID(request) != ID(stream) || Reference(stream) == ref || !strings.Contains(b.String(), `"parentSpanId":"`+ref[33:]+`"`) {
		t.Fatal("missing parent or trace")
	}
	fresh, finish := Stream(stream, log, "private-fixture")
	finish()
	if ID(fresh) == ID(stream) || CheckedID("private-fixture") != "" || strings.Contains(b.String(), "private-fixture") {
		t.Fatal("bad reference or unsafe attributes")
	}
}
