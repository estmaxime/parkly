package interceptors

import (
	"context"

	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/logging"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"

	"github.com/estmaxime/parkly/services/shared/logger"
)

// LogCalls logs every finished call but health checks: the method, the code, the
// duration, the caller and, for a failed one, the cause. It never logs messages,
// because they carry emails and entry codes.
func LogCalls(l *zap.Logger, mapErr ErrorMapper) grpc.UnaryServerInterceptor {
	return exceptHealth(logging.UnaryServerInterceptor(
		InterceptorLogger(l),
		logging.WithLogOnEvents(logging.FinishCall),
		// Runs inside MapErrors, so it sees the cause and works out the code itself.
		logging.WithCodes(func(err error) codes.Code { return toStatus(err, mapErr).Code() }),
	))
}

// InterceptorLogger adapts zap to the logging interceptor. It writes to the call's
// logger, which is tagged with the request ID, or to l outside a call.
func InterceptorLogger(l *zap.Logger) logging.Logger {
	return logging.LoggerFunc(func(ctx context.Context, lvl logging.Level, msg string, fields ...any) {
		callLogger, ok := logger.FromCtx(ctx)
		if !ok {
			callLogger = l
		}

		callLogger.WithOptions(zap.WithCaller(false)).Log(zapLevel(lvl), msg, zapFields(fields)...)
	})
}

// zapLevel returns zap's name for a level of the logging interceptor.
func zapLevel(lvl logging.Level) zapcore.Level {
	switch {
	case lvl >= logging.LevelError:
		return zapcore.ErrorLevel
	case lvl >= logging.LevelWarn:
		return zapcore.WarnLevel
	case lvl >= logging.LevelInfo:
		return zapcore.InfoLevel
	default:
		return zapcore.DebugLevel
	}
}

// zapFields turns the interceptor's alternating keys and values into zap fields.
func zapFields(fields []any) []zap.Field {
	out := make([]zap.Field, 0, len(fields)/2)

	for i := 0; i+1 < len(fields); i += 2 {
		key, ok := fields[i].(string)
		if !ok {
			continue
		}

		out = append(out, zap.Any(key, fields[i+1]))
	}

	return out
}
