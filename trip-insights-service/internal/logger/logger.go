package logger

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"
	"time"
)

// LogLevel represents the severity of a log message
type LogLevel int

const (
	DEBUG LogLevel = iota
	INFO
	WARN
	ERROR
)

// String returns the string representation of the log level
func (l LogLevel) String() string {
	switch l {
	case DEBUG:
		return "DEBUG"
	case INFO:
		return "INFO"
	case WARN:
		return "WARN"
	case ERROR:
		return "ERROR"
	default:
		return "UNKNOWN"
	}
}

// ParseLogLevel converts a string to a LogLevel
func ParseLogLevel(level string) LogLevel {
	switch strings.ToLower(level) {
	case "debug":
		return DEBUG
	case "info":
		return INFO
	case "warn", "warning":
		return WARN
	case "error":
		return ERROR
	default:
		return INFO
	}
}

// Logger provides structured JSON logging
type Logger struct {
	level  LogLevel
	writer io.Writer
}

// NewLogger creates a new Logger instance
func NewLogger(level LogLevel, writer io.Writer) *Logger {
	if writer == nil {
		writer = os.Stdout
	}
	return &Logger{
		level:  level,
		writer: writer,
	}
}

// LogEntry represents a structured log entry
type LogEntry struct {
	Timestamp string                 `json:"timestamp"`
	Level     string                 `json:"level"`
	Message   string                 `json:"message"`
	Fields    map[string]interface{} `json:"fields,omitempty"`
	Error     string                 `json:"error,omitempty"`
	Stack     string                 `json:"stack,omitempty"`
}

// log writes a log entry at the specified level
func (l *Logger) log(level LogLevel, message string, fields map[string]interface{}, err error) {
	if level < l.level {
		return
	}

	entry := LogEntry{
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Level:     level.String(),
		Message:   message,
		Fields:    fields,
	}

	if err != nil {
		entry.Error = err.Error()

		// Add stack trace for ERROR level
		if level == ERROR {
			entry.Stack = getStackTrace()
		}
	}

	data, err := json.Marshal(entry)
	if err != nil {
		// Fallback to simple output if JSON marshaling fails
		fmt.Fprintf(l.writer, "ERROR: Failed to marshal log entry: %v\n", err)
		return
	}

	fmt.Fprintln(l.writer, string(data))
}

// Debug logs a debug message
func (l *Logger) Debug(message string, fields map[string]interface{}) {
	l.log(DEBUG, message, fields, nil)
}

// Info logs an info message
func (l *Logger) Info(message string, fields map[string]interface{}) {
	l.log(INFO, message, fields, nil)
}

// Warn logs a warning message
func (l *Logger) Warn(message string, fields map[string]interface{}) {
	l.log(WARN, message, fields, nil)
}

// Error logs an error message with full context and stack trace
func (l *Logger) Error(message string, err error, fields map[string]interface{}) {
	l.log(ERROR, message, fields, err)
}

// getStackTrace captures the current stack trace
func getStackTrace() string {
	buf := make([]byte, 4096)
	n := runtime.Stack(buf, false)
	return string(buf[:n])
}

// WithFields creates a new logger with default fields
type FieldLogger struct {
	logger *Logger
	fields map[string]interface{}
}

// WithFields returns a FieldLogger with the specified fields
func (l *Logger) WithFields(fields map[string]interface{}) *FieldLogger {
	return &FieldLogger{
		logger: l,
		fields: fields,
	}
}

// Debug logs a debug message with the field logger's fields
func (fl *FieldLogger) Debug(message string, additionalFields map[string]interface{}) {
	fields := mergeFields(fl.fields, additionalFields)
	fl.logger.Debug(message, fields)
}

// Info logs an info message with the field logger's fields
func (fl *FieldLogger) Info(message string, additionalFields map[string]interface{}) {
	fields := mergeFields(fl.fields, additionalFields)
	fl.logger.Info(message, fields)
}

// Warn logs a warning message with the field logger's fields
func (fl *FieldLogger) Warn(message string, additionalFields map[string]interface{}) {
	fields := mergeFields(fl.fields, additionalFields)
	fl.logger.Warn(message, fields)
}

// Error logs an error message with the field logger's fields
func (fl *FieldLogger) Error(message string, err error, additionalFields map[string]interface{}) {
	fields := mergeFields(fl.fields, additionalFields)
	fl.logger.Error(message, err, fields)
}

// mergeFields combines two field maps
func mergeFields(base, additional map[string]interface{}) map[string]interface{} {
	if base == nil && additional == nil {
		return nil
	}

	result := make(map[string]interface{})

	for k, v := range base {
		result[k] = v
	}

	for k, v := range additional {
		result[k] = v
	}

	return result
}
