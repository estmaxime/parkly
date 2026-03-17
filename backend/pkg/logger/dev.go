package logger

import (
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"os"
)

func devLogger() *zap.Logger {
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
