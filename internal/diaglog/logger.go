package diaglog

import (
	"fmt"
	"os"
	"strings"
	"sync"
	"time"
)

const (
	// MaxLogFileBytes caps each rotated log file at 256 KB.
	MaxLogFileBytes = 256 * 1024
	// MaxRotatedFiles keeps at most 1 backup archive alongside active log (<= 512 KB total).
	MaxRotatedFiles = 1
	// RingBufferCapacity bounds in-memory diagnostic entries.
	RingBufferCapacity = 256
)

// Level represents severity for structured diagnostic logging.
type Level string

const (
	LevelInfo  Level = "INFO"
	LevelWarn  Level = "WARN"
	LevelError Level = "ERROR"
)

// Entry captures a single structured diagnostic record.
type Entry struct {
	TimestampUTC int64
	Level        Level
	Subsystem    string
	Message      string
}

type sinkWriter interface {
	WriteLine(line string) error
	Close() error
}

// Logger provides bounded, rate-limited structured logging across Native and WASM targets.
type Logger struct {
	mu       sync.Mutex
	sink     sinkWriter
	ring     [RingBufferCapacity]Entry
	warnOnce map[string]struct{}
	head     int
	count    int
}

var (
	globalMu     sync.RWMutex
	globalLogger = NewMemoryLogger()
)

// NewMemoryLogger constructs an in-memory ring-buffered logger (useful in tests and WASM).
func NewMemoryLogger() *Logger {
	return &Logger{
		warnOnce: make(map[string]struct{}),
	}
}

// Initialize configures the global logger for the active storage directory.
func Initialize(storageDir string) error {
	l, err := newPlatformLogger(storageDir)
	if err != nil {
		return err
	}
	globalMu.Lock()
	if globalLogger != nil {
		_ = globalLogger.Close()
	}
	globalLogger = l
	globalMu.Unlock()
	return nil
}

// Default returns the active global logger instance.
func Default() *Logger {
	globalMu.RLock()
	l := globalLogger
	globalMu.RUnlock()
	return l
}

// Info records an informational structured log entry.
func Info(subsystem, message string, kvs ...interface{}) {
	Default().Log(LevelInfo, subsystem, message, kvs...)
}

// Warn records a warning structured log entry.
func Warn(subsystem, message string, kvs ...interface{}) {
	Default().Log(LevelWarn, subsystem, message, kvs...)
}

// Error records an error structured log entry.
func Error(subsystem, message string, kvs ...interface{}) {
	Default().Log(LevelError, subsystem, message, kvs...)
}

// WarnOnce suppresses duplicate warnings sharing the same transition key (prevents per-frame storms).
func WarnOnce(key, subsystem, message string, kvs ...interface{}) {
	Default().LogOnce(key, LevelWarn, subsystem, message, kvs...)
}

// Log writes a structured entry into the bounded ring buffer and underlying platform sink.
func (l *Logger) Log(level Level, subsystem, message string, kvs ...interface{}) {
	if l == nil {
		return
	}
	formatted := formatMessage(message, kvs...)
	now := time.Now().UTC()
	line := fmt.Sprintf("%s [%s] [%s] %s", now.Format(time.RFC3339), level, subsystem, formatted)

	l.mu.Lock()
	l.ring[l.head] = Entry{
		TimestampUTC: now.Unix(),
		Level:        level,
		Subsystem:    subsystem,
		Message:      formatted,
	}
	l.head = (l.head + 1) % RingBufferCapacity
	if l.count < RingBufferCapacity {
		l.count++
	}
	sink := l.sink
	l.mu.Unlock()

	if sink != nil {
		_ = sink.WriteLine(line)
	} else if level == LevelWarn || level == LevelError {
		fmt.Fprintln(os.Stderr, line)
	}
}

// LogOnce emits a log entry only the first time a unique key is observed.
func (l *Logger) LogOnce(key string, level Level, subsystem, message string, kvs ...interface{}) {
	if l == nil {
		return
	}
	l.mu.Lock()
	if _, seen := l.warnOnce[key]; seen {
		l.mu.Unlock()
		return
	}
	if len(l.warnOnce) > 1024 {
		// Prevent unbounded map growth over long uptimes
		l.warnOnce = make(map[string]struct{})
	}
	l.warnOnce[key] = struct{}{}
	l.mu.Unlock()

	l.Log(level, subsystem, message, kvs...)
}

// Recent returns up to RingBufferCapacity recent log entries in chronological order.
func (l *Logger) Recent() []Entry {
	if l == nil {
		return nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()

	out := make([]Entry, 0, l.count)
	start := 0
	if l.count == RingBufferCapacity {
		start = l.head
	}
	for i := 0; i < l.count; i++ {
		idx := (start + i) % RingBufferCapacity
		out = append(out, l.ring[idx])
	}
	return out
}

// RecentFormatted renders up to maxEntries recent entries as readable timestamped text lines.
func (l *Logger) RecentFormatted(maxEntries int) string {
	entries := l.Recent()
	if len(entries) == 0 {
		return "(No diagnostic logs recorded yet)"
	}
	if maxEntries > 0 && len(entries) > maxEntries {
		entries = entries[len(entries)-maxEntries:]
	}
	var b strings.Builder
	for _, e := range entries {
		ts := time.Unix(e.TimestampUTC, 0).UTC().Format("15:04:05")
		fmt.Fprintf(&b, "%s [%s] [%s] %s\n", ts, e.Level, e.Subsystem, e.Message)
	}
	return b.String()
}

// Close releases underlying file handles if any.
func (l *Logger) Close() error {
	if l == nil {
		return nil
	}
	l.mu.Lock()
	sink := l.sink
	l.sink = nil
	l.mu.Unlock()
	if sink != nil {
		return sink.Close()
	}
	return nil
}

func formatMessage(message string, kvs ...interface{}) string {
	if len(kvs) == 0 {
		return message
	}
	var b strings.Builder
	b.WriteString(message)
	for i := 0; i+1 < len(kvs); i += 2 {
		b.WriteByte(' ')
		b.WriteString(fmt.Sprint(kvs[i]))
		b.WriteByte('=')
		b.WriteString(fmt.Sprint(kvs[i+1]))
	}
	if len(kvs)%2 == 1 {
		b.WriteString(" extra=")
		b.WriteString(fmt.Sprint(kvs[len(kvs)-1]))
	}
	return b.String()
}
