package zaphandler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/souvik-13/utils/logger/v3/zaphandler"
	"go.uber.org/zap/zapcore"
)

func newTestHandler(t *testing.T, minLevel zapcore.Level, opts ...zaphandler.HandlerOption) (*zaphandler.Handler, *bytes.Buffer) {
	t.Helper()

	buf := &bytes.Buffer{}
	core := zapcore.NewCore(
		zapcore.NewJSONEncoder(zapcore.EncoderConfig{
			MessageKey:    "message",
			LevelKey:      "level",
			TimeKey:       "time",
			CallerKey:     "caller",
			StacktraceKey: "stacktrace",
			EncodeLevel:   zapcore.LowercaseLevelEncoder,
			EncodeTime:    zapcore.RFC3339TimeEncoder,
			EncodeCaller:  zapcore.ShortCallerEncoder,
		}),
		zapcore.AddSync(buf),
		minLevel,
	)

	return zaphandler.New(core, opts...), buf
}

func logRecordWithPC(t *testing.T, h slog.Handler, level slog.Level, msg string, attrs ...slog.Attr) {
	t.Helper()

	var pcs [1]uintptr
	runtime.Callers(2, pcs[:])

	record := slog.NewRecord(time.Now(), level, msg, pcs[0])
	record.AddAttrs(attrs...)
	if err := h.Handle(context.Background(), record); err != nil {
		t.Fatalf("Handle: %v", err)
	}
}

func TestHandlerAttrs(t *testing.T) {
	h, buf := newTestHandler(t, zapcore.DebugLevel)

	logRecordWithPC(t, h,
		slog.LevelInfo,
		"hello",
		slog.String("name", "alice"),
		slog.Int("count", 3),
		slog.Bool("ready", true),
	)

	var out map[string]any
	if err := json.Unmarshal(buf.Bytes(), &out); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if out["message"] != "hello" {
		t.Fatalf("message = %v, want hello", out["message"])
	}
	if out["name"] != "alice" {
		t.Fatalf("name = %v, want alice", out["name"])
	}
	if out["count"] != float64(3) {
		t.Fatalf("count = %v, want 3", out["count"])
	}
	if out["ready"] != true {
		t.Fatalf("ready = %v, want true", out["ready"])
	}
}

func TestHandlerGroups(t *testing.T) {
	h, buf := newTestHandler(t, zapcore.DebugLevel)

	grouped := h.WithGroup("request").WithAttrs([]slog.Attr{
		slog.String("id", "req-1"),
	})

	logRecordWithPC(t, grouped, slog.LevelInfo, "handled")

	var out map[string]any
	if err := json.Unmarshal(buf.Bytes(), &out); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	request, ok := out["request"].(map[string]any)
	if !ok {
		t.Fatalf("request group missing: %#v", out)
	}
	if request["id"] != "req-1" {
		t.Fatalf("request.id = %v, want req-1", request["id"])
	}
}

func TestHandlerMasking(t *testing.T) {
	redact := func(_ []string, a slog.Attr) slog.Attr {
		if a.Key == "password" {
			return slog.String(a.Key, "***")
		}
		return a
	}

	h, buf := newTestHandler(t, zapcore.DebugLevel, zaphandler.WithReplaceAttr(redact))

	logRecordWithPC(t, h,
		slog.LevelInfo,
		"login",
		slog.String("user", "alice"),
		slog.String("password", "secret"),
	)

	var out map[string]any
	if err := json.Unmarshal(buf.Bytes(), &out); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if out["user"] != "alice" {
		t.Fatalf("user = %v, want alice", out["user"])
	}
	if out["password"] != "***" {
		t.Fatalf("password = %v, want ***", out["password"])
	}
}

func TestHandlerLevels(t *testing.T) {
	h, buf := newTestHandler(t, zapcore.WarnLevel)

	logRecordWithPC(t, h, slog.LevelDebug, "debug")
	logRecordWithPC(t, h, slog.LevelInfo, "info")
	logRecordWithPC(t, h, slog.LevelWarn, "warn")
	logRecordWithPC(t, h, slog.LevelError, "error")

	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("got %d log lines, want 2: %q", len(lines), buf.String())
	}

	for _, line := range lines {
		var out map[string]any
		if err := json.Unmarshal([]byte(line), &out); err != nil {
			t.Fatalf("unmarshal %q: %v", line, err)
		}
		level, _ := out["level"].(string)
		if level != "warn" && level != "error" {
			t.Fatalf("unexpected level %q in %q", level, line)
		}
	}
}

func TestHandlerEnabled(t *testing.T) {
	h, _ := newTestHandler(t, zapcore.InfoLevel)

	if h.Enabled(context.Background(), slog.LevelDebug) {
		t.Fatal("debug should be disabled at info threshold")
	}
	if !h.Enabled(context.Background(), slog.LevelInfo) {
		t.Fatal("info should be enabled at info threshold")
	}
}

func TestHandlerCaller(t *testing.T) {
	h, buf := newTestHandler(t, zapcore.DebugLevel, zaphandler.WithAddCaller(true))

	logRecordWithPC(t, h, slog.LevelInfo, "with caller")

	var out map[string]any
	if err := json.Unmarshal(buf.Bytes(), &out); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	caller, ok := out["caller"].(string)
	if !ok || caller == "" {
		t.Fatalf("caller missing: %#v", out)
	}
	if !strings.Contains(caller, "handler_test.go") {
		t.Fatalf("caller = %q, want test file reference", caller)
	}
}

func TestHandlerStackTrace(t *testing.T) {
	h, buf := newTestHandler(t, zapcore.DebugLevel, zaphandler.WithAddStackTraceAt(slog.LevelError))

	logRecordWithPC(t, h, slog.LevelInfo, "no stack")
	infoOut := buf.String()
	buf.Reset()

	logRecordWithPC(t, h, slog.LevelError, "with stack")
	errorOut := buf.String()

	if strings.Contains(infoOut, "stacktrace") {
		t.Fatalf("info log should not include stacktrace: %q", infoOut)
	}
	if !strings.Contains(errorOut, "stacktrace") {
		t.Fatalf("error log should include stacktrace: %q", errorOut)
	}
}

func TestSlogLevelToZap(t *testing.T) {
	t.Parallel()

	cases := []struct {
		in   slog.Level
		want zapcore.Level
	}{
		{slog.LevelDebug, zapcore.DebugLevel},
		{slog.LevelInfo, zapcore.InfoLevel},
		{slog.LevelWarn, zapcore.WarnLevel},
		{slog.LevelError, zapcore.ErrorLevel},
		{slog.LevelError + 2, zapcore.ErrorLevel + 2},
	}

	for _, tc := range cases {
		if got := zaphandler.SlogLevelToZap(tc.in); got != tc.want {
			t.Fatalf("SlogLevelToZap(%v) = %v, want %v", tc.in, got, tc.want)
		}
	}
}
