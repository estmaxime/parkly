package logger_test

import (
	"testing"

	"github.com/google/uuid"
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"

	"github.com/estmaxime/parkly/services/shared/logger"
)

func TestNew(t *testing.T) {
	t.Parallel()

	for _, format := range []string{logger.FormatJSON, logger.FormatConsole} {
		l, err := logger.New(logger.Config{Level: "warn", Format: format}, "user", "test")
		if err != nil {
			t.Fatalf("New(%s) = %v", format, err)
		}

		if l.Core().Enabled(zapcore.InfoLevel) || !l.Core().Enabled(zapcore.WarnLevel) || !l.Core().Enabled(zapcore.ErrorLevel) {
			t.Errorf("a %s logger at level warn doesn't write warn and up", format)
		}
	}

	if _, err := logger.New(logger.Config{Level: "loud", Format: logger.FormatJSON}, "user", "test"); err == nil {
		t.Error("New accepts an unknown level")
	}
}

func TestFromCtx(t *testing.T) {
	t.Parallel()

	if _, ok := logger.FromCtx(t.Context()); ok {
		t.Error("FromCtx found a logger in an empty context")
	}

	core, logs := observer.New(zapcore.InfoLevel)
	requestID := uuid.New()
	span := trace.NewSpanContext(trace.SpanContextConfig{TraceID: trace.TraceID{1}, SpanID: trace.SpanID{2}})

	ctx := logger.WithRequestID(logger.WithCtx(t.Context(), zap.New(core)), requestID)

	outside, _ := logger.FromCtx(ctx)
	outside.Info("outside a trace")

	inside, _ := logger.FromCtx(trace.ContextWithSpanContext(ctx, span))
	inside.Info("inside a trace")

	lines := logs.All()

	fields := lines[0].ContextMap()
	if len(fields) != 1 || fields["request_id"] != requestID.String() {
		t.Errorf("outside a trace the fields are %v", fields)
	}

	fields = lines[1].ContextMap()
	if len(lines[1].Context) != 3 || fields["request_id"] != requestID.String() ||
		fields["trace_id"] != span.TraceID().String() || fields["span_id"] != span.SpanID().String() {
		t.Errorf("inside a trace the fields are %v", fields)
	}

	if got, ok := logger.RequestIDFromCtx(ctx); !ok || got != requestID {
		t.Errorf("RequestIDFromCtx() = %v, %t", got, ok)
	}
}
