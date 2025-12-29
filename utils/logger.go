package utils

import (
	"fmt"
	"io"
	"log"
	"os"
	"sync"
	"time"
)

type Level string

const (
	InfoLevel  Level = "INFO"
	WarnLevel  Level = "WARN"
	ErrorLevel Level = "ERROR"
)

type Field struct {
	Key   string
	Value any
}

type Logger struct {
	mu sync.Mutex
	l  *log.Logger
}

var (
	once   sync.Once
	global *Logger
)

// InitLogger initializes the global logger once.
// Safe to call multiple times from different goroutines.
func InitLogger() *Logger {
	once.Do(func() {
		global = NewLogger(os.Stdout)
	})
	return global
}

func NewLogger(w io.Writer) *Logger {
	return &Logger{l: log.New(w, "", 0)}
}

// L returns the global logger (always initialized via sync.Once).
func GetLogger() *Logger {
	return InitLogger()
}

func (lg *Logger) Info(msg string, fields ...Field)  { lg.log(InfoLevel, msg, fields...) }
func (lg *Logger) Warn(msg string, fields ...Field)  { lg.log(WarnLevel, msg, fields...) }
func (lg *Logger) Error(msg string, fields ...Field) { lg.log(ErrorLevel, msg, fields...) }

func (lg *Logger) log(level Level, msg string, fields ...Field) {
	lg.mu.Lock()
	defer lg.mu.Unlock()

	ts := time.Now().Format(time.RFC3339Nano)

	line := fmt.Sprintf("%s %s %s", ts, level, msg)
	for _, f := range fields {
		line += fmt.Sprintf(" %s=%v", f.Key, f.Value)
	}

	lg.l.Println(line)
}

// ---- Backward-compatible helpers ----

func LogUserAction(action string, userID int) {
	GetLogger().Info(
		"user_action",
		Field{Key: "action", Value: action},
		Field{Key: "user_id", Value: userID},
	)
}

func HandleError(err error, context string) {
	GetLogger().Error(
		"error",
		Field{Key: "context", Value: context},
		Field{Key: "err", Value: err},
	)
}

func SendNotification(userID int, message string) {
	GetLogger().Info(
		"notification",
		Field{Key: "user_id", Value: userID},
		Field{Key: "message", Value: message},
	)
}
