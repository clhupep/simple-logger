package logger

import (
	"fmt"
	"io"
	"sync"
	"sync/atomic"
	"time"
)

type Level int32

const (
	LevelDebug Level = -4
	LevelInfo  Level = 0
	LevelWarn  Level = 4
	LevelError Level = 8
)

func (l Level) LevelToString() string {
	switch l {
	case LevelDebug:
		return "[DEBUG]"
	case LevelInfo:
		return "[INFO]"
	case LevelWarn:
		return "[WARN]"
	case LevelError:
		return "[ERROR]"
	default:
		return fmt.Sprintf("LEVEL %d", l)
	}
}

type Logger struct {
	mutex  sync.Mutex
	output io.Writer
	level  atomic.Int32
}

func NewLogger(out io.Writer, lvl Level) *Logger {
	l := &Logger{output: out}
	l.level.Store(int32(lvl))
	return l
}

func (l *Logger) SetMinLevel(lvl Level) {
	l.level.Store(int32(lvl))
}

func (l *Logger) Enable(lvl Level) bool {
	return l.level.Load() <= int32(lvl)
}

func (l *Logger) log(lvl Level, msg string, args ...any) {
	if !l.Enable(lvl) {
		return
	}
	line := fmt.Sprintln(time.Now().Format(time.RFC3339), lvl.LevelToString(), msg, args)
	l.mutex.Lock()
	defer l.mutex.Unlock()
	_, _ = l.output.Write([]byte(line))
}

func (l *Logger) Debug(msg string, args ...any) {
	l.log(LevelDebug, msg, args...)
}

func (l *Logger) Info(lvl Level, msg string, args ...any) {
	l.log(LevelInfo, msg, args...)
}

func (l *Logger) Warn(lvl Level, msg string, args ...any) {
	l.log(LevelWarn, msg, args...)
}

func (l *Logger) Error(lvl Level, msg string, args ...any) {
	l.log(LevelError, msg, args...)
}
