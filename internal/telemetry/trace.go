// Package telemetry creates server-owned OpenTelemetry spans. The only sink
// in P1 is structured local logging. Neither environment resource attributes
// nor client trace headers, SQL, RPC data or error messages are exported.
package telemetry

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"time"

	"go.opentelemetry.io/otel/sdk/resource"
	sdk "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
)

var tracer = sdk.NewTracerProvider(sdk.WithResource(resource.Empty()), sdk.WithSampler(sdk.AlwaysSample())).Tracer("aeos")

func ID(ctx context.Context) string {
	sc := trace.SpanContextFromContext(ctx)
	if !sc.IsValid() {
		return ""
	}
	return sc.TraceID().String()
}

func Reference(ctx context.Context) string {
	sc := trace.SpanContextFromContext(ctx)
	if !sc.IsValid() {
		return ""
	}
	return sc.TraceID().String() + "/" + sc.SpanID().String()
}

func Request(ctx context.Context, log *slog.Logger) (context.Context, func()) {
	return begin(ctx, log, "api.request", trace.WithNewRoot())
}

// Stream continues the server's enrollment span from the authenticated
// registry row. Pre-migration Workers start a new trace.
func Stream(ctx context.Context, log *slog.Logger, reference string) (context.Context, func()) {
	t, s, _ := strings.Cut(reference, "/")
	id, e1 := trace.TraceIDFromHex(t)
	parent, e2 := trace.SpanIDFromHex(s)
	if e1 != nil || e2 != nil {
		return begin(ctx, log, "worker.connect", trace.WithNewRoot())
	}
	ctx = trace.ContextWithRemoteSpanContext(ctx, trace.NewSpanContext(trace.SpanContextConfig{
		TraceID: id, SpanID: parent, TraceFlags: trace.FlagsSampled,
	}))
	return begin(ctx, log, "worker.connect")
}

func begin(ctx context.Context, log *slog.Logger, name string, options ...trace.SpanStartOption) (context.Context, func()) {
	start := time.Now()
	child, span := tracer.Start(ctx, name, options...)
	parent := ""
	if ro, ok := span.(sdk.ReadOnlySpan); ok && ro.Parent().IsValid() {
		parent = ro.Parent().SpanID().String()
	}
	return child, func() {
		span.End()
		log.Debug("span", "name", name, "traceId", ID(child), "spanId", span.SpanContext().SpanID().String(), "parentSpanId", parent, "durationUs", time.Since(start).Microseconds())
	}
}

// An HTTP method is caller input.
func Method(method string) string {
	switch method {
	case "GET", "HEAD", "POST", "PUT", "PATCH", "DELETE", "OPTIONS":
		return method
	}
	return "other"
}

func CheckedID(value string) string {
	id, err := trace.TraceIDFromHex(value)
	if err != nil {
		return ""
	}
	return id.String()
}

func Class(err error) string {
	switch {
	case errors.Is(err, context.Canceled):
		return "cancelled"
	case errors.Is(err, context.DeadlineExceeded):
		return "timeout"
	case errors.Is(err, io.EOF):
		return "eof"
	default:
		return "internal"
	}
}
