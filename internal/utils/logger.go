package utils

import (
	"fmt"
	"log"
	"os"
)

// Logger provides structured logging for reconix.
type Logger struct {
	info  *log.Logger
	warn  *log.Logger
	error *log.Logger
}

// NewLogger creates a new Logger instance.
func NewLogger() *Logger {
	return &Logger{
		info:  log.New(os.Stdout, "[INFO]  ", log.Ltime),
		warn:  log.New(os.Stdout, "[WARN]  ", log.Ltime),
		error: log.New(os.Stderr, "[ERROR] ", log.Ltime),
	}
}

// Infof logs an informational message.
func (l *Logger) Infof(format string, args ...interface{}) {
	l.info.Output(2, fmt.Sprintf(format, args...))
}

// Warnf logs a warning message.
func (l *Logger) Warnf(format string, args ...interface{}) {
	l.warn.Output(2, fmt.Sprintf(format, args...))
}

// Errorf logs an error message.
func (l *Logger) Errorf(format string, args ...interface{}) {
	l.error.Output(2, fmt.Sprintf(format, args...))
}
