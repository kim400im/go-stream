package utils

import (
	"fmt"
	"os"
	"sync"
	"time"
)

// LogLevel represents logging level
type LogLevel int

const (
	DEBUG LogLevel = iota
	INFO
	WARN
	ERROR
	FATAL
)

var levelNames = map[LogLevel]string{
	DEBUG: "DEBUG",
	INFO:  "INFO",
	WARN:  "WARN",
	ERROR: "ERROR",
	FATAL: "FATAL",
}

// Logger is a simple structured logger
type Logger struct {
	mu       sync.Mutex
	level    LogLevel
	file     *os.File
	prefix   string
	useColor bool
}

var (
	defaultLogger *Logger
	once          sync.Once
)

// GetLogger returns the default logger instance
func GetLogger() *Logger {
	once.Do(func() {
		defaultLogger = NewLogger("", INFO, true)
	})
	return defaultLogger
}

// NewLogger creates a new logger
func NewLogger(prefix string, level LogLevel, useColor bool) *Logger {
	return &Logger{
		level:    level,
		prefix:   prefix,
		useColor: useColor,
	}
}

// SetLevel sets the logging level
func (l *Logger) SetLevel(level LogLevel) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.level = level
}

// SetOutput sets the output file
func (l *Logger) SetOutput(filename string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	
	if l.file != nil {
		l.file.Close()
	}
	
	file, err := os.OpenFile(filename, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		return err
	}
	
	l.file = file
	return nil
}

// Close closes the log file
func (l *Logger) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	
	if l.file != nil {
		return l.file.Close()
	}
	return nil
}

// log writes a log message
func (l *Logger) log(level LogLevel, format string, args ...interface{}) {
	if level < l.level {
		return
	}
	
	l.mu.Lock()
	defer l.mu.Unlock()
	
	timestamp := time.Now().Format("2006-01-02 15:04:05.000")
	levelName := levelNames[level]
	message := fmt.Sprintf(format, args...)
	
	var output string
	if l.useColor {
		output = fmt.Sprintf("%s %s %s%s\033[0m %s",
			timestamp,
			colorize(level, levelName),
			l.prefix,
			"",
			message)
	} else {
		output = fmt.Sprintf("%s [%s] %s %s",
			timestamp,
			levelName,
			l.prefix,
			message)
	}
	
	if l.file != nil {
		fmt.Fprintln(l.file, output)
	} else {
		fmt.Println(output)
	}
	
	if level == FATAL {
		os.Exit(1)
	}
}

// Debug logs a debug message
func (l *Logger) Debug(format string, args ...interface{}) {
	l.log(DEBUG, format, args...)
}

// Info logs an info message
func (l *Logger) Info(format string, args ...interface{}) {
	l.log(INFO, format, args...)
}

// Warn logs a warning message
func (l *Logger) Warn(format string, args ...interface{}) {
	l.log(WARN, format, args...)
}

// Error logs an error message
func (l *Logger) Error(format string, args ...interface{}) {
	l.log(ERROR, format, args...)
}

// Fatal logs a fatal message and exits
func (l *Logger) Fatal(format string, args ...interface{}) {
	l.log(FATAL, format, args...)
}

// colorize adds ANSI color codes
func colorize(level LogLevel, text string) string {
	colors := map[LogLevel]string{
		DEBUG: "\033[36m", // Cyan
		INFO:  "\033[32m", // Green
		WARN:  "\033[33m", // Yellow
		ERROR: "\033[31m", // Red
		FATAL: "\033[35m", // Magenta
	}
	
	if color, ok := colors[level]; ok {
		return color + text
	}
	return text
}

// Package-level logging functions
func Debug(format string, args ...interface{}) {
	GetLogger().Debug(format, args...)
}

func Info(format string, args ...interface{}) {
	GetLogger().Info(format, args...)
}

func Warn(format string, args ...interface{}) {
	GetLogger().Warn(format, args...)
}

func Error(format string, args ...interface{}) {
	GetLogger().Error(format, args...)
}

func Fatal(format string, args ...interface{}) {
	GetLogger().Fatal(format, args...)
}

// SetLogLevel sets the global log level
func SetLogLevel(level LogLevel) {
	GetLogger().SetLevel(level)
}

// SetLogOutput sets the global log output file
func SetLogOutput(filename string) error {
	return GetLogger().SetOutput(filename)
}
