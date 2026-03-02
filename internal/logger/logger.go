package logger

import (
	"context"
	"io"
	"log/slog"
	"os"
	"sync"
)

type Logger struct {
	*slog.Logger
	level Level
}

type Fields map[string]any

var (
	defaultLogger *Logger
	initOnce      sync.Once
)

func init() {
	initOnce.Do(func() {
		defaultLogger = New("whyflaky", LevelInfo)
	})
}

type Level = slog.Level

const (
	LevelDebug = slog.LevelDebug
	LevelInfo  = slog.LevelInfo
	LevelWarn  = slog.LevelWarn
	LevelError = slog.LevelError
)

func New(appName string, level Level) *Logger {
	handler := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: level,
		AddSource: true,
	})

	logger := slog.New(handler)
	logger = logger.With("app", appName)

	return &Logger{Logger: logger, level: level}
}

func NewJSON(appName string, level Level) *Logger {
	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: level,
		AddSource: true,
	})

	logger := slog.New(handler)
	logger = logger.With("app", appName)

	return &Logger{Logger: logger, level: level}
}

func (l *Logger) WithFields(fields Fields) *Logger {
	args := make([]any, 0, len(fields)*2)
	for k, v := range fields {
		args = append(args, k, v)
	}
	return &Logger{Logger: l.Logger.With(args...)}
}

func (l *Logger) SetOutput(out io.Writer) {
	handler := slog.NewTextHandler(out, &slog.HandlerOptions{
		Level: l.level,
		AddSource: true,
	})
	l.Logger = slog.New(handler)
}

func Default() *Logger {
	return defaultLogger
}

func SetDefault(l *Logger) {
	defaultLogger = l
}

func Debug(msg string, fields Fields) {
	defaultLogger.logAttrs(LevelDebug, msg, fields)
}

func Info(msg string, fields Fields) {
	defaultLogger.logAttrs(LevelInfo, msg, fields)
}

func Warn(msg string, fields Fields) {
	defaultLogger.logAttrs(LevelWarn, msg, fields)
}

func Error(msg string, fields Fields) {
	defaultLogger.logAttrs(LevelError, msg, fields)
}

func (l *Logger) logAttrs(level Level, msg string, fields Fields) {
	if len(fields) > 0 {
		args := make([]slog.Attr, 0, len(fields))
		for k, v := range fields {
			args = append(args, slog.Any(k, v))
		}
		l.Logger.LogAttrs(context.Background(), level, msg, args...)
	} else {
		l.Logger.Log(context.Background(), level, msg)
	}
}

func SetLevel(level Level) {
	defaultLogger = New("whyflaky", level)
}

func GetLogger() *Logger {
	return defaultLogger
}
