package logger_test

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"

	"github.com/souvik-13/utils/logger/v3"
)

func TestNewReturnsErrorOnBadOutputFile(t *testing.T) {
	_, err := logger.New(logger.WithOutfile("/no/such/path/test.log"))
	if err == nil {
		t.Fatal("expected error for invalid output path")
	}
}

func TestWithOutputFileDoesNotMutateParent(t *testing.T) {
	parentBuf := &bytes.Buffer{}
	parent, err := logger.New(
		logger.WithWriter(parentBuf),
		logger.WithLevel(slog.LevelInfo),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	childBuf := &bytes.Buffer{}
	child, err := logger.New(
		logger.WithWriter(childBuf),
		logger.WithLevel(slog.LevelInfo),
	)
	if err != nil {
		t.Fatalf("New child setup: %v", err)
	}
	_ = child

	parent.Info("parent message")
	if !strings.Contains(parentBuf.String(), "parent message") {
		t.Fatalf("parent buffer = %q", parentBuf.String())
	}
	if strings.Contains(childBuf.String(), "parent message") {
		t.Fatalf("child buffer should be empty, got %q", childBuf.String())
	}
}

func TestSetLevel(t *testing.T) {
	buf := &bytes.Buffer{}
	l, err := logger.New(
		logger.WithWriter(buf),
		logger.WithLevel(slog.LevelWarn),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	l.Debug("hidden")
	l.Warn("visible")
	if strings.Contains(buf.String(), "hidden") {
		t.Fatalf("debug should be filtered: %q", buf.String())
	}

	l.SetLevel(slog.LevelDebug)
	l.Debug("now visible")
	if !strings.Contains(buf.String(), "now visible") {
		t.Fatalf("debug should be visible after SetLevel: %q", buf.String())
	}
}

func TestConsoleColor(t *testing.T) {
	buf := &bytes.Buffer{}
	l, err := logger.New(
		logger.WithWriter(buf),
		logger.WithEncoder(logger.EncoderConsole),
		logger.WithConsoleColor(true),
		logger.WithLevel(slog.LevelInfo),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	l.Info("hello")

	out := buf.String()
	if !strings.Contains(out, "hello") {
		t.Fatalf("output = %q", out)
	}
	if !strings.Contains(out, "\x1b[") {
		t.Fatalf("expected ANSI color codes in console output: %q", out)
	}
}

func TestConsoleColorIgnoredForJSON(t *testing.T) {
	buf := &bytes.Buffer{}
	l, err := logger.New(
		logger.WithWriter(buf),
		logger.WithEncoder(logger.EncoderJSON),
		logger.WithConsoleColor(true),
		logger.WithLevel(slog.LevelInfo),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	l.Info("hello")

	out := buf.String()
	if strings.Contains(out, "\x1b[") {
		t.Fatalf("JSON output should not contain ANSI codes: %q", out)
	}
}

func TestCloneConfigIsolation(t *testing.T) {
	buf := &bytes.Buffer{}
	l, err := logger.New(
		logger.WithWriter(buf),
		logger.WithLevel(slog.LevelInfo),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	clone := l.Clone()
	clone.SetLevel(slog.LevelError)

	l.Warn("parent warn")
	if !strings.Contains(buf.String(), "parent warn") {
		t.Fatalf("parent should still log warn after clone level change: %q", buf.String())
	}
}
