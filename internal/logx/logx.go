package logx

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

type Level int

const (
	LevelOff Level = iota
	LevelError
	LevelWarn
	LevelInfo
	LevelDebug
)

var (
	mu       sync.RWMutex
	level    = LevelOff
	logger   = log.New(io.Discard, "", log.LstdFlags|log.Lmicroseconds)
	fileSink *os.File
)

func Configure(levelName, filePath string) error {
	mu.Lock()
	defer mu.Unlock()

	if fileSink != nil {
		_ = fileSink.Close()
		fileSink = nil
	}

	level = parseLevel(levelName)
	writer := io.Writer(io.Discard)
	switch {
	case level == LevelOff:
		writer = io.Discard
	case strings.TrimSpace(filePath) == "":
		writer = os.Stderr
	default:
		if err := os.MkdirAll(filepath.Dir(filePath), 0o755); err != nil {
			return fmt.Errorf("create log directory: %w", err)
		}
		file, err := os.OpenFile(filePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
		if err != nil {
			return fmt.Errorf("open log file: %w", err)
		}
		fileSink = file
		writer = io.MultiWriter(os.Stderr, file)
	}

	logger.SetOutput(writer)
	return nil
}

func Close() error {
	mu.Lock()
	defer mu.Unlock()

	logger.SetOutput(io.Discard)
	if fileSink == nil {
		return nil
	}
	err := fileSink.Close()
	fileSink = nil
	return err
}

func Debugf(format string, args ...any) {
	logf(LevelDebug, "DEBUG", format, args...)
}

func Infof(format string, args ...any) {
	logf(LevelInfo, "INFO", format, args...)
}

func Warnf(format string, args ...any) {
	logf(LevelWarn, "WARN", format, args...)
}

func Errorf(format string, args ...any) {
	logf(LevelError, "ERROR", format, args...)
}

func logf(target Level, prefix, format string, args ...any) {
	mu.RLock()
	defer mu.RUnlock()

	if level < target || level == LevelOff {
		return
	}
	logger.Printf("%s %s", prefix, fmt.Sprintf(format, args...))
}

func parseLevel(value string) Level {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "debug":
		return LevelDebug
	case "info":
		return LevelInfo
	case "warn", "warning":
		return LevelWarn
	case "error":
		return LevelError
	default:
		return LevelOff
	}
}
