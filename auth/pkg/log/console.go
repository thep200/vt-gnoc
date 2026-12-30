package log

import (
	"context"
	"log"
	"os"
)

type MockLogger struct{}

var _ Logger = (*MockLogger)(nil)

func (cl *MockLogger) Info(ctx context.Context, msg string, args ...interface{}) {
	log.Printf("[INFO] "+msg+"\n", args...)
}

func (cl *MockLogger) Debug(ctx context.Context, msg string, args ...interface{}) {
	log.Printf("[DEBUG] "+msg+"\n", args...)
}

func (cl *MockLogger) Warn(ctx context.Context, msg string, args ...interface{}) {
	log.Printf("[WARN] "+msg+"\n", args...)
}

func (cl *MockLogger) Error(ctx context.Context, msg string, args ...interface{}) {
	log.Printf("[ERROR] "+msg+"\n", args...)
}

func (cl *MockLogger) Fatal(ctx context.Context, msg string, args ...interface{}) {
	log.Printf("[FATAL] "+msg+"\n", args...)
	os.Exit(1)
}

func (cl *MockLogger) Panic(ctx context.Context, msg string, args ...interface{}) {
	log.Printf("[PANIC] "+msg+"\n", args...)
	panic(msg)
}

func (cl *MockLogger) Close(ctx context.Context) error {
	return nil
}
