// Package logger provides structured logging capabilities for the application
package logger

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/go-chi/chi/v5/middleware"
)

// Logger provides structured logging capabilities
type Logger struct {
	*log.Logger
}

// New creates a new logger instance
func New() *Logger {
	return &Logger{
		Logger: log.New(os.Stdout, "", log.LstdFlags),
	}
}

// Info logs an informational message
func (l *Logger) Info(ctx context.Context, message string, fields map[string]any) {
	l.logWithContext(ctx, "INFO", message, fields)
}

// Error logs an error message
func (l *Logger) Error(ctx context.Context, message string, err error, fields map[string]any) {
	if fields == nil {
		fields = make(map[string]any)
	}
	if err != nil {
		fields["error"] = err.Error()
	}
	l.logWithContext(ctx, "ERROR", message, fields)
}

// Warn logs a warning message
func (l *Logger) Warn(ctx context.Context, message string, fields map[string]any) {
	l.logWithContext(ctx, "WARN", message, fields)
}

// Debug logs a debug message
func (l *Logger) Debug(ctx context.Context, message string, fields map[string]any) {
	l.logWithContext(ctx, "DEBUG", message, fields)
}

// logWithContext logs a message with context information
func (l *Logger) logWithContext(ctx context.Context, level, message string, fields map[string]any) {
	requestID := middleware.GetReqID(ctx)

	var logMsg strings.Builder
	logMsg.WriteString("[" + level + "]")
	if requestID != "" {
		logMsg.WriteString(" [request_id=" + requestID + "]")
	}
	logMsg.WriteString(" " + message)

	if len(fields) > 0 {
		logMsg.WriteString(" |")
		for k, v := range fields {
			logMsg.WriteString(" " + k + "=" + formatValue(v))
		}
	}

	l.Println(logMsg.String())
}

// formatValue formats a value for logging
func formatValue(v any) string {
	switch val := v.(type) {
	case string:
		return val
	case int:
		return fmt.Sprint(val)
	case int32:
		return fmt.Sprint(val)
	case int64:
		return fmt.Sprint(val)
	case float32:
		return fmt.Sprint(val)
	case float64:
		return fmt.Sprint(val)
	case bool:
		return fmt.Sprint(val)
	default:
		return fmt.Sprint(val)
	}
}

// Global logger instance
var defaultLogger = New()

// Info logs an informational message using the default logger
func Info(ctx context.Context, message string, fields map[string]any) {
	defaultLogger.Info(ctx, message, fields)
}

// Error logs an error message using the default logger
func Error(ctx context.Context, message string, err error, fields map[string]any) {
	defaultLogger.Error(ctx, message, err, fields)
}

// Warn logs a warning message using the default logger
func Warn(ctx context.Context, message string, fields map[string]any) {
	defaultLogger.Warn(ctx, message, fields)
}

// Debug logs a debug message using the default logger
func Debug(ctx context.Context, message string, fields map[string]any) {
	defaultLogger.Debug(ctx, message, fields)
}
