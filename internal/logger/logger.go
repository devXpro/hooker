package logger

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"time"
)

// Logger handles application logging
type Logger struct {
	infoLogger  *log.Logger
	errorLogger *log.Logger
	file        *os.File
}

// New creates a new logger instance
func New(logFilePath string) (*Logger, error) {
	// Create log directory if it doesn't exist
	logDir := filepath.Dir(logFilePath)
	if err := os.MkdirAll(logDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create log directory: %w", err)
	}

	// Open log file
	file, err := os.OpenFile(logFilePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return nil, fmt.Errorf("failed to open log file: %w", err)
	}

	// Create multi-writer for both file and stdout
	multiWriter := io.MultiWriter(file, os.Stdout)

	logger := &Logger{
		infoLogger:  log.New(multiWriter, "[INFO] ", log.LstdFlags),
		errorLogger: log.New(multiWriter, "[ERROR] ", log.LstdFlags),
		file:        file,
	}

	return logger, nil
}

// Info logs an info message
func (l *Logger) Info(format string, v ...interface{}) {
	l.infoLogger.Printf(format, v...)
}

// Error logs an error message
func (l *Logger) Error(format string, v ...interface{}) {
	l.errorLogger.Printf(format, v...)
}

// LogWebhookRequest logs webhook request details
func (l *Logger) LogWebhookRequest(token string, params map[string]string) {
	l.Info("Webhook request received - Token: %s, Params: %v", token, params)
}

// LogCommandExecution logs command execution
func (l *Logger) LogCommandExecution(command string, success bool, output string, err error) {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	
	if success {
		l.Info("Command executed successfully at %s\nCommand: %s\nOutput:\n%s", timestamp, command, output)
	} else {
		l.Error("Command execution failed at %s\nCommand: %s\nError: %v\nOutput:\n%s", timestamp, command, err, output)
	}
}

// Close closes the log file
func (l *Logger) Close() error {
	if l.file != nil {
		return l.file.Close()
	}
	return nil
}

