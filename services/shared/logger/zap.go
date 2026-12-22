package logger

import (
	"context"
	"os"
	"sync"

	"go.uber.org/zap/zapcore"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type (
	ctxKey       struct{}
	requestIDKey struct{}
)

var once = &sync.Once{}

func InitLogger() *zap.Logger {
	var logger *zap.Logger
	once.Do(func() {
		logger = buildLogger()
	})
	return logger
}

func FromCtx(ctx context.Context) (*zap.Logger, bool) {
	if l, ok := ctx.Value(ctxKey{}).(*zap.Logger); ok {
		return l, true
	}
	return nil, false
}

func WithCtx(ctx context.Context, l *zap.Logger) context.Context {
	if lp, ok := ctx.Value(ctxKey{}).(*zap.Logger); ok {
		if lp == l {
			return ctx
		}
	}

	return context.WithValue(ctx, ctxKey{}, l)
}

// WithRequestID returns a copy of ctx that carries the request's ID, and tags the
// logger in ctx with it.
func WithRequestID(ctx context.Context, requestID uuid.UUID) context.Context {
	ctx = context.WithValue(ctx, requestIDKey{}, requestID)

	l, ok := FromCtx(ctx)
	if !ok {
		return ctx
	}

	lWithID := l.With(zap.String("Request ID", requestID.String()))
	return WithCtx(ctx, lWithID)
}

// RequestIDFromCtx returns the ID WithRequestID stored, so a call to another
// service can carry it on.
func RequestIDFromCtx(ctx context.Context) (uuid.UUID, bool) {
	requestID, ok := ctx.Value(requestIDKey{}).(uuid.UUID)

	return requestID, ok
}

func buildLogger() *zap.Logger {
	stdout := zapcore.AddSync(os.Stdout)
	stderr := zapcore.AddSync(os.Stderr)

	stdoutCfg := zap.NewDevelopmentEncoderConfig()
	stdoutCfg.StacktraceKey = "stack"
	stdoutCfg.CallerKey = "caller"
	stdoutCfg.LevelKey = "lvl"
	stdoutCfg.MessageKey = "msg"
	stdoutCfg.EncodeCaller = zapcore.ShortCallerEncoder
	stdoutCfg.EncodeLevel = zapcore.CapitalColorLevelEncoder
	stdoutCfg.EncodeDuration = zapcore.MillisDurationEncoder
	stdoutCfg.EncodeTime = zapcore.ISO8601TimeEncoder

	consoleEncoder := zapcore.NewConsoleEncoder(stdoutCfg)

	debugLevel := zap.LevelEnablerFunc(func(l zapcore.Level) bool {
		return l < zapcore.ErrorLevel
	})

	errorLevel := zap.LevelEnablerFunc(func(l zapcore.Level) bool {
		return l >= zapcore.ErrorLevel
	})

	core := zapcore.NewTee(
		zapcore.NewCore(consoleEncoder, stdout, debugLevel),
		zapcore.NewCore(consoleEncoder, stderr, errorLevel),
	)

	return zap.New(core, zap.AddStacktrace(zapcore.ErrorLevel), zap.AddCaller()).With(zap.String("env", "development"))
}
