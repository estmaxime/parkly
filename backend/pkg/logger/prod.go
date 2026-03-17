package logger

import (
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

func prodLogger(cfg Config, appVersion, goVersion string) *zap.Logger {
	logFile := zapcore.AddSync(&lumberjack.Logger{
		Filename:   cfg.LogFilename,
		MaxSize:    cfg.MaxSize, // megabytes
		MaxBackups: cfg.MaxBackups,
		MaxAge:     cfg.MaxAge, // days
		LocalTime:  true,
		Compress:   true,
	})

	errorFile := zapcore.AddSync(&lumberjack.Logger{
		Filename:   cfg.ErrorFilename,
		MaxSize:    cfg.MaxSize,
		MaxBackups: cfg.MaxBackups,
		LocalTime:  true,
		Compress:   true,
	})

	encConfig := zap.NewProductionEncoderConfig()
	encConfig.TimeKey = timeKey
	encConfig.StacktraceKey = "stack"
	encConfig.CallerKey = "caller"
	encConfig.LevelKey = "level"
	encConfig.MessageKey = "msg"
	encConfig.EncodeCaller = zapcore.FullCallerEncoder
	encConfig.EncodeLevel = lowerCaseLevelEncoder
	encConfig.EncodeDuration = zapcore.SecondsDurationEncoder
	encConfig.EncodeTime = zapcore.EpochTimeEncoder

	jsonEncoder := zapcore.NewJSONEncoder(encConfig)

	core := zapcore.NewTee(
		zapcore.NewCore(jsonEncoder, logFile, zapcore.InfoLevel),
		zapcore.NewCore(jsonEncoder, errorFile, zapcore.ErrorLevel),
	)

	return zap.New(core, zap.AddStacktrace(zapcore.ErrorLevel)).With(zap.String("version", appVersion), zap.String("Go version", goVersion))
}

// Since PanicLevel and DPanicLevel are not used, this func will retranslate this levels into error
func lowerCaseLevelEncoder(
	level zapcore.Level,
	enc zapcore.PrimitiveArrayEncoder,
) {
	if level == zap.PanicLevel || level == zap.DPanicLevel {
		enc.AppendString("error")
		return
	}

	zapcore.LowercaseLevelEncoder(level, enc)
}
