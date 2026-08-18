// Package logger 提供结构化 JSON 日志输出能力。
package logger

import (
	"encoding/json"
	"io"
	"os"
	"sync"
	"time"
)

// Level 日志级别。
type Level int

const (
	// DebugLevel 调试级别
	DebugLevel Level = iota
	// InfoLevel 信息级别
	InfoLevel
	// WarnLevel 警告级别
	WarnLevel
	// ErrorLevel 错误级别
	ErrorLevel
)

// levelName 返回级别对应的字符串。
func levelName(l Level) string {
	switch l {
	case DebugLevel:
		return "DEBUG"
	case InfoLevel:
		return "INFO"
	case WarnLevel:
		return "WARN"
	case ErrorLevel:
		return "ERROR"
	default:
		return "INFO"
	}
}

// Logger 结构化日志器，输出为每行一条 JSON。
type Logger struct {
	mu    sync.Mutex
	out   io.Writer
	level Level
}

// New 创建日志器。
func New(out io.Writer, level Level) *Logger {
	if out == nil {
		out = os.Stdout
	}
	return &Logger{out: out, level: level}
}

// Debug 输出调试日志。
func (l *Logger) Debug(msg string, fields ...interface{}) {
	l.log(DebugLevel, msg, fields...)
}

// Info 输出信息日志。
func (l *Logger) Info(msg string, fields ...interface{}) {
	l.log(InfoLevel, msg, fields...)
}

// Warn 输出警告日志。
func (l *Logger) Warn(msg string, fields ...interface{}) {
	l.log(WarnLevel, msg, fields...)
}

// Error 输出错误日志。
func (l *Logger) Error(msg string, fields ...interface{}) {
	l.log(ErrorLevel, msg, fields...)
}

// log 记录一条日志。fields 为成对的 key/value。
func (l *Logger) log(level Level, msg string, fields ...interface{}) {
	if level < l.level {
		return
	}
	entry := map[string]interface{}{
		"time":  time.Now().Format(time.RFC3339Nano),
		"level": levelName(level),
		"msg":   msg,
	}
	for i := 0; i+1 < len(fields); i += 2 {
		key, ok := fields[i].(string)
		if !ok {
			continue
		}
		entry[key] = fields[i+1]
	}
	data, err := json.Marshal(entry)
	if err != nil {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	_, _ = l.out.Write(append(data, '\n'))
}
