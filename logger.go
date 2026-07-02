// Package logger provides a simple leveled logger.
package logger

import (
	"fmt"
	"log"
	"os"
	"time"
)

// Level represents the severity of a log message.
type Level int

const (
	DebugLevel Level = iota
	InfoLevel
	WarnLevel
	ErrorLevel
)

var levelNames = map[Level]string{
	DebugLevel: "DEBUG",
	InfoLevel:  "INFO",
	WarnLevel:  "WARN",
	ErrorLevel: "ERROR",
}

// Logger wraps the standard log.Logger with a level.
type Logger struct {
	*log.Logger
	minLevel Level
}

// NewLogger creates a logger that writes to stdout with a minimum level.
func NewLogger(minLevel Level) *Logger {
	return &Logger{
		Logger:   log.New(os.Stdout, "", 0), // we format manually
		minLevel: minLevel,
	}
}

// logf writes a formatted message if the level is enabled.
func (l *Logger) logf(level Level, format string, v ...interface{}) {
	if level < l.minLevel {
		return
	}
	timestamp := time.Now().UTC().Format(time.RFC3339)
	msg := fmt.Sprintf(format, v...)
	// Example: 2026-07-03T10:15:00Z INFO some message
	_ = l.Logger.Output(2, fmt.Sprintf("%s %s %s", timestamp, levelNames[level], msg))
}

// Debug logs a debug message.
func (l *Logger) Debug(format string, v ...interface{}) {
	l.logf(DebugLevel, format, v...)
}

// Info logs an info message.
func (l *Logger) Info(format string, v ...interface{}) {
	l.logf(InfoLevel, format, v...)
}

// Warn logs a warning message.
func (l *Logger) Warn(format string, v ...interface{}) {
	l.logf(WarnLevel, format, v...)
}

// Error logs an error message.
func (l *Logger) Error(format string, v ...interface{}) {
	l.logf(ErrorLevel, format, v...)
}