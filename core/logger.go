package core

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"
)

// LogLevel represents logging levels
type LogLevel string

const (
	LogLevelDebug LogLevel = "debug"
	LogLevelInfo  LogLevel = "info"
	LogLevelWarn  LogLevel = "warn"
	LogLevelError LogLevel = "error"
)

// Logger handles structured and unstructured logging
type Logger struct {
	structured bool
	level      LogLevel
}

var globalLogger = &Logger{
	structured: false, // Default to unstructured (backward compatible)
	level:      LogLevelInfo,
}

// SetStructuredLogging enables/disables structured logging
func SetStructuredLogging(enabled bool) {
	globalLogger.structured = enabled
}

// SetLogLevel sets the minimum log level
func SetLogLevel(level LogLevel) {
	globalLogger.level = level
}

// LogEntry represents a structured log entry
type LogEntry struct {
	Timestamp string                 `json:"timestamp"`
	Level     string                 `json:"level"`
	Message   string                 `json:"message"`
	Fields    map[string]interface{} `json:"fields,omitempty"`
}

// Debug logs a debug message
func Debug(message string, fields ...map[string]interface{}) {
	globalLogger.log(LogLevelDebug, message, fields...)
}

// Info logs an info message
func Info(message string, fields ...map[string]interface{}) {
	globalLogger.log(LogLevelInfo, message, fields...)
}

// Warn logs a warning message
func Warn(message string, fields ...map[string]interface{}) {
	globalLogger.log(LogLevelWarn, message, fields...)
}

// Error logs an error message
func Error(message string, fields ...map[string]interface{}) {
	globalLogger.log(LogLevelError, message, fields...)
}

// log writes a log entry in the appropriate format
func (l *Logger) log(level LogLevel, message string, fields ...map[string]interface{}) {
	// Check if level should be logged
	if !shouldLog(level) {
		return
	}

	if l.structured {
		l.logStructured(level, message, fields...)
	} else {
		l.logUnstructured(level, message, fields...)
	}
}

// logStructured writes a structured JSON log entry
func (l *Logger) logStructured(level LogLevel, message string, fields ...map[string]interface{}) {
	entry := LogEntry{
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Level:     string(level),
		Message:   message,
	}

	// Merge all fields
	if len(fields) > 0 {
		entry.Fields = make(map[string]interface{})
		for _, f := range fields {
			for k, v := range f {
				entry.Fields[k] = v
			}
		}
	}

	jsonBytes, err := json.Marshal(entry)
	if err != nil {
		// Fallback to unstructured if JSON marshaling fails
		log.Printf("[%s] %s", level, message)
		return
	}

	fmt.Fprintln(os.Stdout, string(jsonBytes))
}

// logUnstructured writes a traditional log entry
func (l *Logger) logUnstructured(level LogLevel, message string, fields ...map[string]interface{}) {
	prefix := fmt.Sprintf("[%s]", level)
	
	if len(fields) > 0 {
		// Include fields in unstructured format
		fieldStr := ""
		for _, f := range fields {
			for k, v := range f {
				if fieldStr != "" {
					fieldStr += " "
				}
				fieldStr += fmt.Sprintf("%s=%v", k, v)
			}
		}
		if fieldStr != "" {
			log.Printf("%s %s %s", prefix, message, fieldStr)
		} else {
			log.Printf("%s %s", prefix, message)
		}
	} else {
		log.Printf("%s %s", prefix, message)
	}
}

// shouldLog checks if a log level should be logged
func shouldLog(level LogLevel) bool {
	levels := map[LogLevel]int{
		LogLevelDebug: 0,
		LogLevelInfo:  1,
		LogLevelWarn:  2,
		LogLevelError: 3,
	}

	return levels[level] >= levels[globalLogger.level]
}

// WithFields creates a logger with predefined fields
func WithFields(fields map[string]interface{}) func(string, ...map[string]interface{}) {
	return func(message string, additionalFields ...map[string]interface{}) {
		allFields := []map[string]interface{}{fields}
		allFields = append(allFields, additionalFields...)
		Info(message, allFields...)
	}
}



