package logger

import (
	"log/slog"
	"os"
)

// Logger provides structured logging functionality
type Logger struct {
	*slog.Logger
}

// New creates a new logger instance with specified level and format
func New(level, format string) *Logger {
	var handler slog.Handler
	
	// 设置日志级别
	logLevel := slog.LevelInfo
	switch level {
	case "debug":
		logLevel = slog.LevelDebug
	case "warn":
		logLevel = slog.LevelWarn
	case "error":
		logLevel = slog.LevelError
	}

	opts := &slog.HandlerOptions{
		Level: logLevel,
	}

	// 根据格式选择处理器
	if format == "json" {
		handler = slog.NewJSONHandler(os.Stdout, opts)
	} else {
		handler = slog.NewTextHandler(os.Stdout, opts)
	}

	logger := slog.New(handler)
	
	return &Logger{Logger: logger}
}

// WithFields creates a new logger instance with additional fields
func (l *Logger) WithFields(fields map[string]interface{}) *Logger {
	args := make([]interface{}, 0, len(fields)*2)
	for k, v := range fields {
		args = append(args, k, v)
	}
	return &Logger{Logger: l.Logger.With(args...)}
}