package logger

import (
	"context"
	"log/slog"
	"sync"

	"github.com/souvik-13/utils/logger/v3"
)

type Config struct{}

var (
	lgr     *logger.Logger
	initErr error
	once    sync.Once
)

func InitLogger(config Config) (*logger.Logger, error) {
	once.Do(func() {
		lgr, initErr = logger.New(
			logger.WithLevel(slog.LevelDebug),
			logger.WithAddSource(true),
			logger.WithAddStackTraceAt(slog.LevelDebug),
			logger.WithCallerSkipCount(0),
			logger.WithOutfile(""),
		)
	})

	return lgr, initErr
}

func MustInitLogger(config Config) *logger.Logger {
	l, err := InitLogger(config)
	if err != nil {
		panic(err)
	}
	return l
}

func Logger(ctx context.Context) *logger.Logger {
	l, err := logger.FromContext(ctx)
	if err == nil {
		return l
	}

	return lgr
}
