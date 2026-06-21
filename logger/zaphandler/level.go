package zaphandler

import (
	"log/slog"

	"go.uber.org/zap/zapcore"
)

var SlogToZapLevel = map[slog.Level]zapcore.Level{
	slog.LevelDebug: zapcore.DebugLevel,
	slog.LevelInfo:  zapcore.InfoLevel,
	slog.LevelWarn:  zapcore.WarnLevel,
	slog.LevelError: zapcore.ErrorLevel,
}

// SlogLevelToZap maps a slog level to the closest zap level, including custom slog levels.
func SlogLevelToZap(level slog.Level) zapcore.Level {
	if mapped, ok := SlogToZapLevel[level]; ok {
		return mapped
	}
	if level < slog.LevelDebug {
		return zapcore.DebugLevel - zapcore.Level(slog.LevelDebug-level)
	}
	return zapcore.ErrorLevel + zapcore.Level(level-slog.LevelError)
}
