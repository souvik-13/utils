package main

import (
	"context"
	"log"

	"github.com/souvik-13/utils/logger/v3/example/logger"
)

var lgr = logger.MustInitLogger(logger.Config{})

func main() {
	lgr.Info("Logger initialized successfully")

	ctx := context.Background()
	logger.Logger(ctx).Info("This is an info message")
	logger.Logger(ctx).Info("This is an info message with a key-value pair")
	logger.Logger(ctx).DebugContext(ctx, "This is a debug message", "key", "value")

	foo()
}

func foo() {
	logFile, err := lgr.WithOutputFile("test.log")
	if err != nil {
		log.Fatalf("failed to create file logger: %v", err)
	}
	logFile.Info("This is an info message from foo")
	logFile.Debug("This is a debug message from foo")
}
