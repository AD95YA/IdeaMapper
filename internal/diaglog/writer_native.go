//go:build !(js && wasm)

package diaglog

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

const logFileName = "ideamapper.log"

type rotatingFileSink struct {
	mu       sync.Mutex
	file     *os.File
	filePath string
	curSize  int64
	maxBytes int64
}

func newPlatformLogger(storageDir string) (*Logger, error) {
	if storageDir == "" || storageDir == ":memory:" {
		return NewMemoryLogger(), nil
	}
	logDir := filepath.Join(storageDir, "logs")
	if err := os.MkdirAll(logDir, 0755); err != nil {
		return nil, fmt.Errorf("create log dir: %w", err)
	}
	filePath := filepath.Join(logDir, logFileName)
	sink, err := openRotatingFileSink(filePath, MaxLogFileBytes)
	if err != nil {
		return nil, err
	}
	l := NewMemoryLogger()
	l.sink = sink
	return l, nil
}

// NewRotatingFileLogger creates a bounded rotating logger for a specific directory (<= 512 KB total).
func NewRotatingFileLogger(logDir string, maxPerFileBytes int64) (*Logger, error) {
	if maxPerFileBytes <= 0 {
		maxPerFileBytes = MaxLogFileBytes
	}
	if err := os.MkdirAll(logDir, 0755); err != nil {
		return nil, fmt.Errorf("create log dir: %w", err)
	}
	filePath := filepath.Join(logDir, logFileName)
	sink, err := openRotatingFileSink(filePath, maxPerFileBytes)
	if err != nil {
		return nil, err
	}
	l := NewMemoryLogger()
	l.sink = sink
	return l, nil
}

func openRotatingFileSink(filePath string, maxBytes int64) (*rotatingFileSink, error) {
	f, err := os.OpenFile(filePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return nil, fmt.Errorf("open log file: %w", err)
	}
	info, err := f.Stat()
	var size int64
	if err == nil {
		size = info.Size()
	}
	return &rotatingFileSink{
		file:     f,
		filePath: filePath,
		curSize:  size,
		maxBytes: maxBytes,
	}, nil
}

func (s *rotatingFileSink) WriteLine(line string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.file == nil {
		return nil
	}
	data := []byte(line + "\n")
	if s.curSize+int64(len(data)) > s.maxBytes {
		if err := s.rotateLocked(); err != nil {
			return err
		}
	}
	n, err := s.file.Write(data)
	s.curSize += int64(n)
	_, _ = os.Stderr.Write(data)
	return err
}

func (s *rotatingFileSink) rotateLocked() error {
	_ = s.file.Close()
	backupPath := fmt.Sprintf("%s.%d", s.filePath, MaxRotatedFiles)
	_ = os.Remove(backupPath)
	_ = os.Rename(s.filePath, backupPath)

	f, err := os.OpenFile(s.filePath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return fmt.Errorf("reopen rotated log file: %w", err)
	}
	s.file = f
	s.curSize = 0
	return nil
}

func (s *rotatingFileSink) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.file == nil {
		return nil
	}
	err := s.file.Close()
	s.file = nil
	return err
}
