package log

import (
	"context"
	"log"

	"auth-svc/config"

	"github.com/thep200/adaplogger/attr"
	"github.com/thep200/adaplogger/export/signoz"
	"github.com/thep200/adaplogger/log/zap"
)

type Logger interface {
	Info(ctx context.Context, msg string, args ...interface{})
	Debug(ctx context.Context, msg string, args ...interface{})
	Warn(ctx context.Context, msg string, args ...interface{})
	Error(ctx context.Context, msg string, args ...interface{})
	Fatal(ctx context.Context, msg string, args ...interface{})
	Panic(ctx context.Context, msg string, args ...interface{})
	Close(ctx context.Context) error
}

func Load(ctx context.Context, servicename string, cfg *config.Config, isUseMock bool) Logger {
	if isUseMock {
		return &MockLogger{}
	}

	signozExpt := signoz.NewExporter(servicename, cfg.App.OtlpLoggerAddr, signoz.WithEnableGRPC())
	zaplogger, err := zap.NewLogger(ctx, attr.Develop, servicename, signozExpt)
	if err != nil {
		log.Fatalf("Failed to init zap logger: %v", err)
	}

	return zaplogger
}
