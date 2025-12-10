package utils

import (
	"fmt"
	"log"
	"os"
	"time"
)

// LogLevel represents logging severity
type LogLevel int

const (
	DEBUG LogLevel = iota
	INFO
	WARN
	ERROR
)

// Logger provides structured logging
type Logger struct {
	name     string
	level    LogLevel
	file     *os.File
	logger   *log.Logger
	useColor bool
}

// NewLogger creates a new console logger
func NewLogger(name string, level LogLevel) *Logger {
	return &Logger{
		name:     name,
		level:    level,
		logger:   log.New(os.Stdout, "", 0),
		useColor: true,
	}
}

// NewFileLogger creates a new file-based logger
func NewFileLogger(filepath, name string, level LogLevel) *Logger {
	file, err := os.OpenFile(filepath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		// Fallback to console
		return NewLogger(name, level)
	}

	return &Logger{
		name:     name,
		level:    level,
		file:     file,
		logger:   log.New(file, "", 0),
		useColor: false,
	}
}

// Close closes the logger's file handle if it exists
func (l *Logger) Close() error {
	if l.file != nil {
		return l.file.Close()
	}
	return nil
}

// Debug logs a debug message
func (l *Logger) Debug(format string, args ...interface{}) {
	if l.level <= DEBUG {
		l.log("DEBUG", format, args...)
	}
}

// Info logs an info message
func (l *Logger) Info(format string, args ...interface{}) {
	if l.level <= INFO {
		l.log("INFO", format, args...)
	}
}

// Warn logs a warning message
func (l *Logger) Warn(format string, args ...interface{}) {
	if l.level <= WARN {
		l.log("WARN", format, args...)
	}
}

// Error logs an error message
func (l *Logger) Error(format string, args ...interface{}) {
	if l.level <= ERROR {
		l.log("ERROR", format, args...)
	}
}

// log is the internal logging function
func (l *Logger) log(level, format string, args ...interface{}) {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	message := fmt.Sprintf(format, args...)

	var colorCode string
	if l.useColor {
		switch level {
		case "DEBUG":
			colorCode = "\033[36m" // Cyan
		case "INFO":
			colorCode = "\033[32m" // Green
		case "WARN":
			colorCode = "\033[33m" // Yellow
		case "ERROR":
			colorCode = "\033[31m" // Red
		}
	}

	var logLine string
	if l.useColor {
		logLine = fmt.Sprintf("%s [%s%s\033[0m] [%s] %s",
			timestamp, colorCode, level, l.name, message)
	} else {
		logLine = fmt.Sprintf("%s [%s] [%s] %s",
			timestamp, level, l.name, message)
	}

	l.logger.Println(logLine)
}

// SetLevel changes the logging level
func (l *Logger) SetLevel(level LogLevel) {
	l.level = level
}

