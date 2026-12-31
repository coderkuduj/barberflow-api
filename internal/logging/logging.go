// Package logging provides structured application logging for BarberFlow.
//
// Logs are emitted as JSON. The handler redacts values of sensitive
// attribute keys (passwords, secrets, tokens, credentials) so they never
// appear in log output.
package logging

import (
	"io"
	"log/slog"
	"os"
	"strings"
)

// sensitiveKeys are attribute keys whose values are redacted in log output.
// Matching is case-insensitive on the attribute key.
var sensitiveKeys = map[string]bool{
	"password":       true,
	"passwd":         true,
	"pwd":            true,
	"secret":         true,
	"token":          true,
	"apikey":         true,
	"api_key":        true,
	"credential":     true,
	"jwt":            true,
	"refresh_token":  true,
	"access_token":   true,
	"db_password":    true,
	"redis_password": true,
	"smtp_password":  true,
	"authorization":  true,
	"cookie":         true,
}

// redacted is the placeholder written for sensitive attribute values.
const redacted = "[REDACTED]"

// Options configure the logger.
type Options struct {
	// Level is the minimum log level: debug, info, warn, or error.
	Level string
	// Output is the destination for log output. Defaults to os.Stdout.
	Output io.Writer
	// AddSource adds source file/line to each record when true.
	AddSource bool
}

// Logger wraps a structured slog logger with redaction.
type Logger struct {
	slog *slog.Logger
}

// New creates a structured JSON logger. Unknown levels fall back to info.
// Missing Output defaults to os.Stdout.
func New(opts Options) (*Logger, error) {
	out := opts.Output
	if out == nil {
		out = os.Stdout
	}
	level := parseLevel(opts.Level)
	handler := slog.NewJSONHandler(out, &slog.HandlerOptions{
		Level:       level,
		AddSource:   opts.AddSource,
		ReplaceAttr: redactAttr,
	})
	return &Logger{slog: slog.New(handler)}, nil
}

// Info logs an informational message with optional attributes.
func (l *Logger) Info(msg string, attrs ...any) {
	l.slog.Info(msg, attrs...)
}

// Warn logs a warning message with optional attributes.
func (l *Logger) Warn(msg string, attrs ...any) {
	l.slog.Warn(msg, attrs...)
}

// Error logs an error message with optional attributes.
func (l *Logger) Error(msg string, attrs ...any) {
	l.slog.Error(msg, attrs...)
}

// Debug logs a debug message with optional attributes.
func (l *Logger) Debug(msg string, attrs ...any) {
	l.slog.Debug(msg, attrs...)
}

// With returns a logger with the given attributes prepended to every record.
func (l *Logger) With(attrs ...any) *Logger {
	return &Logger{slog: l.slog.With(attrs...)}
}

// redactAttr is a slog ReplaceAttr function that scrubs sensitive attribute
// values so secrets never appear in log output.
func redactAttr(groups []string, a slog.Attr) slog.Attr {
	if isSensitive(a.Key) {
		a.Value = slog.StringValue(redacted)
	}
	return a
}

func isSensitive(key string) bool {
	return sensitiveKeys[strings.ToLower(key)]
}

func parseLevel(name string) slog.Level {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	case "info", "":
		return slog.LevelInfo
	default:
		return slog.LevelInfo
	}
}

// Ensure *Logger implements the slog-compatible methods used by callers.
var _ interface{ Info(string, ...any) } = (*Logger)(nil)
