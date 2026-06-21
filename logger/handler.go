package logger

import (
	"log/slog"

	"github.com/souvik-13/utils/logger/v3/zaphandler"
	"go.uber.org/zap/zapcore"
)

func (cfg *Config) zapEncoderConfig() zapcore.EncoderConfig {
	encCfg := zapcore.EncoderConfig{
		MessageKey:    "message",
		LevelKey:      "level",
		TimeKey:       "time",
		CallerKey:     "caller",
		StacktraceKey: "stacktrace",
		EncodeTime:    zapcore.ISO8601TimeEncoder,
		EncodeCaller:  zapcore.ShortCallerEncoder,
	}

	switch cfg.Encoder {
	case EncoderConsole:
		if cfg.ConsoleColor {
			encCfg.EncodeLevel = zapcore.CapitalColorLevelEncoder
		} else {
			encCfg.EncodeLevel = zapcore.CapitalLevelEncoder
		}
	default:
		encCfg.EncodeLevel = zapcore.LowercaseLevelEncoder
	}

	return encCfg
}

func (cfg *Config) zapEncoder() zapcore.Encoder {
	encCfg := cfg.zapEncoderConfig()
	switch cfg.Encoder {
	case EncoderConsole:
		return zapcore.NewConsoleEncoder(encCfg)
	default:
		return zapcore.NewJSONEncoder(encCfg)
	}
}

func newZapSlogHandler(cfg *Config, masqr func(groups []string, a slog.Attr) slog.Attr) slog.Handler {
	zapCore := zapcore.NewCore(
		cfg.zapEncoder(),
		zapcore.AddSync(cfg.output),
		&cfg.atomicLevel,
	)

	return zaphandler.New(
		zapCore,
		zaphandler.WithName(cfg.Name),
		zaphandler.WithAddCaller(cfg.AddSource),
		zaphandler.WithAddStackTraceAt(cfg.AddStackTraceAt),
		zaphandler.WithCallerSkipCount(cfg.CallerSkipCount),
		zaphandler.WithReplaceAttr(masqr),
	)
}
