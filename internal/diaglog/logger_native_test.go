//go:build !(js && wasm)

package diaglog

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRotatingLogger_Enforces512KBCap(t *testing.T) {
	tmpDir := t.TempDir()
	const maxPerFile = 1024
	l, err := NewRotatingFileLogger(tmpDir, maxPerFile)
	if err != nil {
		t.Fatalf("NewRotatingFileLogger failed: %v", err)
	}
	defer l.Close()

	payload := strings.Repeat("X", 120)
	for i := 0; i < 60; i++ {
		l.Log(LevelInfo, "test", payload, "iter", i)
	}

	entries, err := os.ReadDir(tmpDir)
	if err != nil {
		t.Fatalf("ReadDir failed: %v", err)
	}
	if len(entries) > 2 {
		t.Fatalf("expected at most 2 files (active + 1 rotated), got %d", len(entries))
	}

	var totalSize int64
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			t.Fatalf("Stat failed: %v", err)
		}
		if info.Size() > maxPerFile {
			t.Fatalf("file %s exceeded maxPerFile %d: got %d", entry.Name(), maxPerFile, info.Size())
		}
		totalSize += info.Size()
	}

	if totalSize > maxPerFile*2 {
		t.Fatalf("total rotated size exceeded 2x cap: got %d", totalSize)
	}
	if _, err := os.Stat(filepath.Join(tmpDir, "ideamapper.log.1")); err != nil {
		t.Fatalf("expected rotated backup file ideamapper.log.1 to exist: %v", err)
	}
}
