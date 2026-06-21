package logger

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"

	"github.com/m-mizutani/masq"
	"github.com/souvik-13/utils/logger/v3/constants"
	"github.com/souvik-13/utils/logger/v3/zaphandler"
	"go.uber.org/zap"
)

type contextKey struct{}

var LoggerCtxKey contextKey = contextKey{}

type Logger struct {
	*slog.Logger

	cfg *Config
}

type Option func(*Config)

type Config struct {
	Level           slog.Level
	AddSource       bool
	AddStackTraceAt slog.Level
	CallerSkipCount int
	MaskOptions     []masq.Option
	Output          string
	Encoder         Encoder
	ConsoleColor    bool
	Name            string

	output     io.Writer
	outputFile *os.File
	atomicLevel zap.AtomicLevel
}

func (cfg *Config) clone() *Config {
	nc := *cfg
	nc.MaskOptions = append([]masq.Option(nil), cfg.MaskOptions...)
	nc.atomicLevel = zap.NewAtomicLevelAt(cfg.atomicLevel.Level())
	nc.outputFile = nil
	return &nc
}

func defaultConfig() *Config {
	cfg := &Config{
		Level:           slog.LevelInfo,
		AddSource:       true,
		AddStackTraceAt: slog.LevelError,
		CallerSkipCount: 1,
		MaskOptions:     make([]masq.Option, 0, len(constants.PIIFieldKeys)),
		Encoder:         EncoderJSON,
		output:          os.Stdout,
	}
	cfg.atomicLevel = zap.NewAtomicLevelAt(zaphandler.SlogLevelToZap(cfg.Level))

	for _, key := range constants.PIIFieldKeys {
		cfg.MaskOptions = append(cfg.MaskOptions, masq.WithFieldPrefix(key))
	}

	return cfg
}

func New(opts ...Option) (*Logger, error) {
	cfg := defaultConfig()

	for _, opt := range opts {
		opt(cfg)
	}

	cfg.atomicLevel.SetLevel(zaphandler.SlogLevelToZap(cfg.Level))

	if err := cfg.resolveOutput(); err != nil {
		return nil, err
	}

	handler := buildHandler(cfg)
	slogger := slog.New(handler)

	return &Logger{
		Logger: slogger,
		cfg:    cfg,
	}, nil
}

// MustNew constructs a Logger and panics on error.
func MustNew(opts ...Option) *Logger {
	l, err := New(opts...)
	if err != nil {
		panic(err)
	}
	return l
}

func buildHandler(cfg *Config) slog.Handler {
	masqr := masq.New(cfg.MaskOptions...)
	return newZapSlogHandler(cfg, masqr)
}

func (cfg *Config) resolveOutput() error {
	if cfg.output != nil && cfg.output != os.Stdout && cfg.Output == "" {
		return nil
	}
	if cfg.Output == "" {
		if cfg.output == nil {
			cfg.output = os.Stdout
		}
		return nil
	}

	file, err := os.OpenFile(cfg.Output, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o666)
	if err != nil {
		return fmt.Errorf("open output file: %w", err)
	}
	cfg.output = file
	cfg.outputFile = file
	return nil
}

func WithLevel(level slog.Level) Option {
	return func(cfg *Config) {
		cfg.Level = level
	}
}

func WithAddSource(addSource bool) Option {
	return func(cfg *Config) {
		cfg.AddSource = addSource
	}
}

func WithAddStackTraceAt(level slog.Level) Option {
	return func(cfg *Config) {
		cfg.AddStackTraceAt = level
	}
}

func WithCallerSkipCount(skipCount int) Option {
	return func(cfg *Config) {
		cfg.CallerSkipCount = skipCount
	}
}

func WithSecureFields(fields ...string) Option {
	return func(cfg *Config) {
		for _, field := range fields {
			cfg.MaskOptions = append(cfg.MaskOptions, masq.WithFieldPrefix(field))
		}
	}
}

func WithMaskOptions(opts ...masq.Option) Option {
	return func(cfg *Config) {
		cfg.MaskOptions = append(cfg.MaskOptions, opts...)
	}
}

func WithOutfile(outfile string) Option {
	return func(cfg *Config) {
		cfg.Output = outfile
	}
}

func WithWriter(w io.Writer) Option {
	return func(cfg *Config) {
		cfg.output = w
		cfg.Output = ""
		cfg.outputFile = nil
	}
}

func WithEncoder(enc Encoder) Option {
	return func(cfg *Config) {
		cfg.Encoder = enc
	}
}

// WithConsoleColor enables ANSI color on log levels when using EncoderConsole.
// It has no effect on EncoderJSON.
func WithConsoleColor(enabled bool) Option {
	return func(cfg *Config) {
		cfg.ConsoleColor = enabled
	}
}

func WithName(name string) Option {
	return func(cfg *Config) {
		cfg.Name = name
	}
}

func ToContext(ctx context.Context, logger *Logger) context.Context {
	return context.WithValue(ctx, LoggerCtxKey, logger)
}

func FromContext(ctx context.Context) (*Logger, error) {
	logger, ok := ctx.Value(LoggerCtxKey).(*Logger)
	if !ok {
		return nil, fmt.Errorf("logger not found in context")
	}
	return logger, nil
}

func (l *Logger) With(args ...any) *Logger {
	if len(args) == 0 {
		return l
	}

	return &Logger{
		Logger: l.Logger.With(args...),
		cfg:    l.cfg,
	}
}

func (l *Logger) Clone() *Logger {
	clone := *l
	clone.cfg = l.cfg.clone()
	clone.Logger = slog.New(buildHandler(clone.cfg))
	return &clone
}

func (l *Logger) WithOutputFile(file string) (*Logger, error) {
	clone := l.Clone()
	newCfg := clone.cfg

	if file != "" {
		f, err := os.OpenFile(file, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o666)
		if err != nil {
			return nil, fmt.Errorf("open output file: %w", err)
		}
		newCfg.output = f
		newCfg.outputFile = f
		newCfg.Output = file
	}

	clone.Logger = slog.New(buildHandler(newCfg))
	return clone, nil
}

func (l *Logger) SetLevel(level slog.Level) {
	l.cfg.Level = level
	l.cfg.atomicLevel.SetLevel(zaphandler.SlogLevelToZap(level))
}

func (l *Logger) Level() slog.Level {
	return l.cfg.Level
}

func (l *Logger) Sync() error {
	if syncer, ok := l.cfg.output.(interface{ Sync() error }); ok {
		return syncer.Sync()
	}
	return nil
}

func (l *Logger) Close() error {
	if l.cfg.outputFile != nil {
		return l.cfg.outputFile.Close()
	}
	return nil
}
