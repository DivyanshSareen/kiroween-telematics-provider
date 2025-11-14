package logger

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestLogLevelParsing(t *testing.T) {
	tests := []struct {
		input    string
		expected LogLevel
	}{
		{"debug", DEBUG},
		{"DEBUG", DEBUG},
		{"info", INFO},
		{"INFO", INFO},
		{"warn", WARN},
		{"warning", WARN},
		{"error", ERROR},
		{"ERROR", ERROR},
		{"invalid", INFO}, // Default to INFO
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := ParseLogLevel(tt.input)
			if result != tt.expected {
				t.Errorf("ParseLogLevel(%q) = %v, want %v", tt.input, result, tt.expected)
			}
		})
	}
}

func TestLoggerInfo(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLogger(INFO, &buf)

	logger.Info("test message", map[string]interface{}{
		"key1": "value1",
		"key2": 42,
	})

	output := buf.String()
	if !strings.Contains(output, "test message") {
		t.Errorf("Expected log output to contain 'test message', got: %s", output)
	}

	// Verify JSON structure
	var entry LogEntry
	if err := json.Unmarshal([]byte(output), &entry); err != nil {
		t.Fatalf("Failed to parse JSON log output: %v", err)
	}

	if entry.Level != "INFO" {
		t.Errorf("Expected level INFO, got %s", entry.Level)
	}

	if entry.Message != "test message" {
		t.Errorf("Expected message 'test message', got %s", entry.Message)
	}

	if entry.Fields["key1"] != "value1" {
		t.Errorf("Expected field key1='value1', got %v", entry.Fields["key1"])
	}
}

func TestLoggerError(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLogger(ERROR, &buf)

	testErr := errors.New("test error")
	logger.Error("error occurred", testErr, map[string]interface{}{
		"context": "test",
	})

	output := buf.String()
	if !strings.Contains(output, "error occurred") {
		t.Errorf("Expected log output to contain 'error occurred', got: %s", output)
	}

	// Verify JSON structure
	var entry LogEntry
	if err := json.Unmarshal([]byte(output), &entry); err != nil {
		t.Fatalf("Failed to parse JSON log output: %v", err)
	}

	if entry.Level != "ERROR" {
		t.Errorf("Expected level ERROR, got %s", entry.Level)
	}

	if entry.Error != "test error" {
		t.Errorf("Expected error 'test error', got %s", entry.Error)
	}

	if entry.Stack == "" {
		t.Error("Expected stack trace to be present for ERROR level")
	}
}

func TestLoggerLevelFiltering(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLogger(WARN, &buf)

	// These should not be logged
	logger.Debug("debug message", nil)
	logger.Info("info message", nil)

	// These should be logged
	logger.Warn("warn message", nil)
	logger.Error("error message", errors.New("test"), nil)

	output := buf.String()

	if strings.Contains(output, "debug message") {
		t.Error("DEBUG message should not be logged when level is WARN")
	}

	if strings.Contains(output, "info message") {
		t.Error("INFO message should not be logged when level is WARN")
	}

	if !strings.Contains(output, "warn message") {
		t.Error("WARN message should be logged when level is WARN")
	}

	if !strings.Contains(output, "error message") {
		t.Error("ERROR message should be logged when level is WARN")
	}
}

func TestFieldLogger(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLogger(INFO, &buf)

	fieldLogger := logger.WithFields(map[string]interface{}{
		"service": "test-service",
		"version": "1.0",
	})

	fieldLogger.Info("test message", map[string]interface{}{
		"request_id": "123",
	})

	output := buf.String()

	// Verify JSON structure
	var entry LogEntry
	if err := json.Unmarshal([]byte(output), &entry); err != nil {
		t.Fatalf("Failed to parse JSON log output: %v", err)
	}

	// Check that both base fields and additional fields are present
	if entry.Fields["service"] != "test-service" {
		t.Errorf("Expected field service='test-service', got %v", entry.Fields["service"])
	}

	if entry.Fields["version"] != "1.0" {
		t.Errorf("Expected field version='1.0', got %v", entry.Fields["version"])
	}

	if entry.Fields["request_id"] != "123" {
		t.Errorf("Expected field request_id='123', got %v", entry.Fields["request_id"])
	}
}
