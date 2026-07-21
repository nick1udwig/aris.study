package arisstudy

import (
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"
)

type LogLevel int

const (
	LogDebug LogLevel = iota
	LogInfo
	LogWarn
	LogError
)

type Logger struct {
	Level LogLevel
	Out   io.Writer
	mu    *sync.Mutex
}

func NewLogger(level LogLevel, out io.Writer) Logger {
	if out == nil {
		out = os.Stderr
	}
	return Logger{Level: level, Out: out, mu: &sync.Mutex{}}
}

func ParseLogLevel(value string) (LogLevel, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "debug":
		return LogDebug, nil
	case "", "info":
		return LogInfo, nil
	case "warn", "warning":
		return LogWarn, nil
	case "error":
		return LogError, nil
	default:
		return LogInfo, fmt.Errorf("unknown log level %q", value)
	}
}

func (l Logger) Debugf(format string, args ...any) { l.logf(LogDebug, "DEBUG", format, args...) }
func (l Logger) Infof(format string, args ...any)  { l.logf(LogInfo, "INFO", format, args...) }
func (l Logger) Warnf(format string, args ...any)  { l.logf(LogWarn, "WARN", format, args...) }
func (l Logger) Errorf(format string, args ...any) { l.logf(LogError, "ERROR", format, args...) }

func (l Logger) logf(level LogLevel, label, format string, args ...any) {
	if l.Out == nil && l.mu == nil && l.Level == LogDebug {
		return
	}
	if l.Out == nil {
		l.Out = os.Stderr
	}
	if l.mu == nil {
		l.mu = &sync.Mutex{}
	}
	if level < l.Level {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	fmt.Fprintf(l.Out, "%s %-5s %s\n", time.Now().UTC().Format(time.RFC3339Nano), label, fmt.Sprintf(format, args...))
}
