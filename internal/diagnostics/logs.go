package diagnostics

import (
	"fmt"
	"io"
	"log"
	"os"
	"sync"
)

// LoggerManager управляет логированием с уровнями
type LoggerManager struct {
	mu       sync.Mutex
	level    LogLevel
	file     *os.File
	logger   *log.Logger
}

// LogLevel представляет уровень логирования
type LogLevel int

const (
	LogDebug LogLevel = iota
	LogInfo
	LogWarn
	LogError
	LogFatal
)

func (ll LogLevel) String() string {
	switch ll {
	case LogDebug:
		return "DEBUG"
	case LogInfo:
		return "INFO"
	case LogWarn:
		return "WARN"
	case LogError:
		return "ERROR"
	case LogFatal:
		return "FATAL"
	default:
		return "UNKNOWN"
	}
}

// NewLoggerManager создает менеджер логирования
func NewLoggerManager(level LogLevel, logFile string) (*LoggerManager, error) {
	var file *os.File
	var err error

	if logFile != "" {
		file, err = os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
		if err != nil {
			return nil, fmt.Errorf("open log file: %w", err)
		}
	}

	logger := log.New(io.MultiWriter(os.Stdout, file), "", log.LstdFlags|log.Lmicroseconds)

	return &LoggerManager{
		level:  level,
		file:   file,
		logger: logger,
	}, nil
}

// SetLevel устанавливает уровень логирования
func (lm *LoggerManager) SetLevel(level LogLevel) {
	lm.mu.Lock()
	defer lm.mu.Unlock()
	lm.level = level
}

// GetLevel возвращает текущий уровень
func (lm *LoggerManager) GetLevel() LogLevel {
	lm.mu.Lock()
	defer lm.mu.Unlock()
	return lm.level
}

// Debug логирует debug сообщение
func (lm *LoggerManager) Debug(format string, args ...interface{}) {
	lm.log(LogDebug, format, args...)
}

// Info логирует info сообщение
func (lm *LoggerManager) Info(format string, args ...interface{}) {
	lm.log(LogInfo, format, args...)
}

// Warn логирует warn сообщение
func (lm *LoggerManager) Warn(format string, args ...interface{}) {
	lm.log(LogWarn, format, args...)
}

// Error логирует error сообщение
func (lm *LoggerManager) Error(format string, args ...interface{}) {
	lm.log(LogError, format, args...)
}

// Fatal логирует fatal сообщение и退出
func (lm *LoggerManager) Fatal(format string, args ...interface{}) {
	lm.log(LogFatal, format, args...)
	os.Exit(1)
}

// Fatalf — алиас для Fatal с форматированием
func (lm *LoggerManager) Fatalf(format string, args ...interface{}) {
	lm.Fatal(format, args...)
}

// Errorf — алиас для Error с форматированием
func (lm *LoggerManager) Errorf(format string, args ...interface{}) {
	lm.Error(format, args...)
}

// Warnf — алиас для Warn с форматированием
func (lm *LoggerManager) Warnf(format string, args ...interface{}) {
	lm.Warn(format, args...)
}

// log — внутренний метод логирования
func (lm *LoggerManager) log(level LogLevel, format string, args ...interface{}) {
	lm.mu.Lock()
	defer lm.mu.Unlock()

	if level < lm.level {
		return
	}

	msg := fmt.Sprintf(format, args...)
	lm.logger.Printf("[%s] %s", level.String(), msg)
}

// Close закрывает лог-файл
func (lm *LoggerManager) Close() error {
	lm.mu.Lock()
	defer lm.mu.Unlock()

	if lm.file != nil {
		return lm.file.Close()
	}
	return nil
}
