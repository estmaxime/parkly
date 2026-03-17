package logger

import (
	"context"
	"fmt"
	"log"
	"os"
	"sync"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

const (
	DevEnv  = "dev"
	ProdEnv = "prod"

	timeKey = "timestamp"
)

type Config struct {
	Env           string `json:"env" validate:"required,oneof=dev prod"`
	LogFilename   string `json:"log_filename" validate:"required,filepath"`
	MaxSize       int    `json:"max_size" validate:"required,gt=0"`
	MaxBackups    int    `json:"max_backups" validate:"required,gte=0"`
	MaxAge        int    `json:"max_age" validate:"required,gt=0"`
	ErrorFilename string `json:"error_filename" validate:"required,filepath,nefield=LogFilename"`
}

type ctxKey struct{}

var once = &sync.Once{}

func Init(cfg Config) *zap.Logger {
	var logger *zap.Logger
	once.Do(func() {
		appVersion := os.Getenv("VERSION")
		goVersion := os.Getenv("GO_VERSION")

		switch cfg.Env {
		case ProdEnv:
			logger = prodLogger(cfg, appVersion, goVersion)
			zap.ReplaceGlobals(logger)
		case DevEnv:
			logger = devLogger()
			zap.ReplaceGlobals(logger)
		default:
			log.Fatal("wrong environment specified in the config of program: ", cfg.Env)
		}
	})
	return logger
}

func Get() *zap.Logger {
	return zap.L()
}

func FromCtx(ctx context.Context) (*zap.Logger, error) {
	if l, ok := ctx.Value(ctxKey{}).(*zap.Logger); ok {
		return l, nil
	}

	return nil, fmt.Errorf("logger not found in ctx variable")
}

func WithCtx(ctx context.Context, l *zap.Logger) context.Context {
	if lp, ok := ctx.Value(ctxKey{}).(*zap.Logger); ok {
		if lp == l {
			return ctx
		}
	}

	return context.WithValue(ctx, ctxKey{}, l)
}

func WithRequestID(ctx context.Context, requestID uuid.UUID) (context.Context, error) {
	l, err := FromCtx(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to assign request ID: logger is empty")
	}

	lWithID := l.With(zap.String("Request ID", requestID.String()))
	return WithCtx(ctx, lWithID), nil
}
