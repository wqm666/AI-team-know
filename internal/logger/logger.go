package logger

import (
	"fmt"
	"io"
	"log"
	"os"
	"runtime"
	"strings"
	"sync"
	"time"
)

type Level int

const (
	DEBUG Level = iota
	INFO
	WARN
	ERROR
)

var levelNames = map[Level]string{
	DEBUG: "DEBUG",
	INFO:  "INFO",
	WARN:  "WARN",
	ERROR: "ERROR",
}

type Logger struct {
	mu     sync.Mutex
	level  Level
	output io.Writer
	logger *log.Logger
}

var std = New(INFO, os.Stdout)

func New(level Level, w io.Writer) *Logger {
	return &Logger{
		level:  level,
		output: w,
		logger: log.New(w, "", 0),
	}
}

func SetLevel(l Level) { std.level = l }
func SetOutput(w io.Writer) {
	std.mu.Lock()
	defer std.mu.Unlock()
	std.output = w
	std.logger = log.New(w, "", 0)
}

func (l *Logger) log(level Level, module, msg string, fields ...any) {
	if level < l.level {
		return
	}
	now := time.Now().Format("2006-01-02 15:04:05.000")
	levelStr := levelNames[level]

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("%s [%s]", now, levelStr))
	if module != "" {
		sb.WriteString(fmt.Sprintf(" [%s]", module))
	}
	sb.WriteString(" " + msg)

	for i := 0; i+1 < len(fields); i += 2 {
		sb.WriteString(fmt.Sprintf(" %v=%v", fields[i], fields[i+1]))
	}

	l.mu.Lock()
	l.logger.Output(3, sb.String())
	l.mu.Unlock()
}

func Debug(module, msg string, fields ...any) { std.log(DEBUG, module, msg, fields...) }
func Info(module, msg string, fields ...any)  { std.log(INFO, module, msg, fields...) }
func Warn(module, msg string, fields ...any)  { std.log(WARN, module, msg, fields...) }
func Error(module, msg string, fields ...any) { std.log(ERROR, module, msg, fields...) }

func Fatalf(module, format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	std.log(ERROR, module, msg)
	os.Exit(1)
}

func WithCaller(module, msg string, err error) {
	_, file, line, ok := runtime.Caller(1)
	caller := "?"
	if ok {
		parts := strings.Split(file, "/")
		if len(parts) > 2 {
			caller = strings.Join(parts[len(parts)-2:], "/") + fmt.Sprintf(":%d", line)
		} else {
			caller = fmt.Sprintf("%s:%d", file, line)
		}
	}
	std.log(ERROR, module, msg, "err", err, "caller", caller)
}

func ParseLevel(s string) Level {
	switch strings.ToLower(s) {
	case "debug":
		return DEBUG
	case "warn":
		return WARN
	case "error":
		return ERROR
	default:
		return INFO
	}
}
