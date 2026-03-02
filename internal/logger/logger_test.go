package logger

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestNewLogger(t *testing.T) {
	logger := New("test-app", LevelInfo)

	if logger == nil {
		t.Fatal("Expected non-nil logger")
	}
}

func TestLoggerLevels(t *testing.T) {
	var buf bytes.Buffer
	logger := New("test", LevelDebug)
	logger.SetOutput(&buf)

	logger.logAttrs(LevelDebug, "debug msg", Fields{"key": "value"})
	logger.logAttrs(LevelInfo, "info msg", nil)
	logger.logAttrs(LevelWarn, "warn msg", Fields{"error": "test"})
	logger.logAttrs(LevelError, "error msg", nil)

	output := buf.String()

	if !strings.Contains(output, "DEBUG") {
		t.Error("Expected DEBUG level in output")
	}
	if !strings.Contains(output, "INFO") {
		t.Error("Expected INFO level in output")
	}
	if !strings.Contains(output, "WARN") {
		t.Error("Expected WARN level in output")
	}
	if !strings.Contains(output, "ERROR") {
		t.Error("Expected ERROR level in output")
	}
	if !strings.Contains(output, "key=value") {
		t.Error("Expected key=value in output")
	}
}

func TestLoggerLevelFiltering(t *testing.T) {
	var buf bytes.Buffer
	logger := New("test", LevelWarn)
	logger.SetOutput(&buf)

	logger.logAttrs(LevelDebug, "debug msg", nil)
	logger.logAttrs(LevelInfo, "info msg", nil)
	logger.logAttrs(LevelWarn, "warn msg", nil)
	logger.logAttrs(LevelError, "error msg", nil)

	output := buf.String()

	if strings.Contains(output, "DEBUG") {
		t.Errorf("Did not expect DEBUG level in output, got: %s", output)
	}
	if strings.Contains(output, "INFO") {
		t.Errorf("Did not expect INFO level in output, got: %s", output)
	}
	if !strings.Contains(output, "WARN") {
		t.Error("Expected WARN level in output")
	}
	if !strings.Contains(output, "ERROR") {
		t.Error("Expected ERROR level in output")
	}
}

func TestLoggerWithFields(t *testing.T) {
	logger := New("test", LevelInfo)
	loggerWithFields := logger.WithFields(Fields{"request_id": "123"})

	if loggerWithFields == nil {
		t.Fatal("Expected non-nil logger from WithFields")
	}
}

func TestLoggerJSON(t *testing.T) {
	var buf bytes.Buffer
	handler := NewJSON("test", LevelInfo)
	handler.SetOutput(&buf)

	handler.logAttrs(LevelInfo, "test msg", Fields{"key": "value"})

	output := buf.String()

	if !strings.Contains(output, "test msg") {
		t.Error("Expected test msg in JSON output")
	}
	if !strings.Contains(output, "key") {
		t.Error("Expected key in JSON output")
	}
}

func TestDefaultLogger(t *testing.T) {
	Info("test", nil)
	Warn("test", nil)
	Error("test", nil)

	SetLevel(LevelDebug)
	Debug("test", nil)

	logger := GetLogger()
	if logger == nil {
		t.Error("Expected non-nil default logger")
	}
}

func TestLoggerConcurrent(t *testing.T) {
	var buf bytes.Buffer
	logger := New("test", LevelInfo)
	logger.SetOutput(&buf)

	done := make(chan bool)

	for i := 0; i < 10; i++ {
		go func(id int) {
			logger.logAttrs(LevelInfo, "concurrent msg", Fields{"id": id})
			done <- true
		}(i)
	}

	for i := 0; i < 10; i++ {
		<-done
	}

	output := buf.String()

	count := strings.Count(output, "concurrent msg")
	if count != 10 {
		t.Errorf("Expected 10 log messages, got %d", count)
	}
}

func TestLoggerFieldTypes(t *testing.T) {
	var buf bytes.Buffer
	logger := New("test", LevelInfo)
	logger.SetOutput(&buf)

	logger.logAttrs(LevelInfo, "test msg", Fields{
		"string": "value",
		"int":    42,
		"float":  3.14,
		"bool":   true,
	})

	output := buf.String()

	if !strings.Contains(output, "string=value") {
		t.Error("Expected string field in output")
	}
	if !strings.Contains(output, "int=42") {
		t.Error("Expected int field in output")
	}
	if !strings.Contains(output, "bool=true") {
		t.Error("Expected bool field in output")
	}
}

func TestLoggerHandler(t *testing.T) {
	logger := New("test", LevelInfo)

	if logger.Logger == nil {
		t.Error("Expected non-nil slog.Logger")
	}

	_ = logger.Handler()
}

func TestLoggerContext(t *testing.T) {
	var buf bytes.Buffer
	logger := New("test", LevelDebug)
	logger.SetOutput(&buf)

	ctx := context.Background()
	logger.Logger.Log(ctx, LevelInfo, "context msg")

	output := buf.String()
	if !strings.Contains(output, "context msg") {
		t.Error("Expected context msg in output")
	}
}
