// Package logger builds a service's logger and carries it, tagged with the request it
// works for, in the context.
//
// Never log a message body, an event's payload, a query string or a token: they hold
// emails, entry codes and credentials.
package logger

import (
	"context"
	"fmt"
	"os"

	"github.com/google/uuid"
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// The names of the fields every line can have.
const (
	fieldService     = "service"
	fieldEnvironment = "env"
	fieldRequestID   = "request_id"
	fieldTraceID     = "trace_id"
	fieldSpanID      = "span_id"
)

type (
	ctxKey       struct{}
	requestIDKey struct{}
)

// New returns the logger of a service. Every line names the service and the environment.
// Errors go to stderr with a stack trace, everything else to stdout.
func New(cfg Config, service, environment string) (*zap.Logger, error) {
	level, err := zapcore.ParseLevel(cfg.Level)
	if err != nil {
		return nil, fmt.Errorf("log level: %w", err)
	}

	encoder := newEncoder(cfg.Format)

	core := zapcore.NewTee(
		zapcore.NewCore(encoder, zapcore.Lock(os.Stdout), zap.LevelEnablerFunc(func(l zapcore.Level) bool {
			return l >= level && l < zapcore.ErrorLevel
		})),
		zapcore.NewCore(encoder, zapcore.Lock(os.Stderr), zapcore.ErrorLevel),
	)

	return zap.New(core, zap.AddStacktrace(zapcore.ErrorLevel), zap.AddCaller()).
		With(zap.String(fieldService, service), zap.String(fieldEnvironment, environment)), nil
}

// FromCtx returns the logger in ctx, tagged with the trace and the span ctx is in, so a
// line can be looked up from a trace and the other way round.
func FromCtx(ctx context.Context) (*zap.Logger, bool) {
	l, ok := ctx.Value(ctxKey{}).(*zap.Logger)
	if !ok {
		return nil, false
	}

	return l.With(TraceFields(ctx)...), true
}

// WithCtx returns a copy of ctx that carries l. Don't give it a logger that came from
// FromCtx: its lines would name two traces.
func WithCtx(ctx context.Context, l *zap.Logger) context.Context {
	return context.WithValue(ctx, ctxKey{}, l)
}

// TraceFields returns the trace and the span ctx is in, or nothing outside a trace. A
// logger from FromCtx has them already.
func TraceFields(ctx context.Context) []zap.Field {
	span := trace.SpanContextFromContext(ctx)
	if !span.IsValid() {
		return nil
	}

	return []zap.Field{
		zap.Stringer(fieldTraceID, span.TraceID()),
		zap.Stringer(fieldSpanID, span.SpanID()),
	}
}

// WithRequestID returns a copy of ctx that carries the request's ID, and tags the
// logger in ctx with it.
func WithRequestID(ctx context.Context, requestID uuid.UUID) context.Context {
	ctx = context.WithValue(ctx, requestIDKey{}, requestID)

	l, ok := ctx.Value(ctxKey{}).(*zap.Logger)
	if !ok {
		return ctx
	}

	return WithCtx(ctx, l.With(zap.Stringer(fieldRequestID, requestID)))
}

// RequestIDFromCtx returns the ID WithRequestID stored, so a call to another
// service can carry it on.
func RequestIDFromCtx(ctx context.Context) (uuid.UUID, bool) {
	requestID, ok := ctx.Value(requestIDKey{}).(uuid.UUID)

	return requestID, ok
}

func newEncoder(format string) zapcore.Encoder {
	cfg := zap.NewProductionEncoderConfig()
	cfg.TimeKey = "time"
	cfg.StacktraceKey = "stack"
	cfg.EncodeTime = zapcore.RFC3339NanoTimeEncoder
	cfg.EncodeDuration = zapcore.StringDurationEncoder

	if format == FormatConsole {
		cfg.EncodeTime = zapcore.ISO8601TimeEncoder
		cfg.EncodeLevel = zapcore.CapitalColorLevelEncoder

		return zapcore.NewConsoleEncoder(cfg)
	}

	return zapcore.NewJSONEncoder(cfg)
}
