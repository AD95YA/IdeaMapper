package diaglog

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"idea_app/internal/apperr"
)

func TestRotatingLogger_Default512KBConstants(t *testing.T) {
	totalCap := MaxLogFileBytes * (1 + MaxRotatedFiles)
	if totalCap != 512*1024 {
		t.Fatalf("expected total footprint cap of 512 KB, got %d bytes", totalCap)
	}
}

func TestLogger_WarnOnceAndRingBuffer(t *testing.T) {
	l := NewMemoryLogger()
	for i := 0; i < 10; i++ {
		l.LogOnce("canvas-oob", LevelWarn, "mindmap", "clamped coordinate", "attempt", i)
	}

	recent := l.Recent()
	if len(recent) != 1 {
		t.Fatalf("expected WarnOnce to log exactly 1 entry, got %d", len(recent))
	}

	// Overflow ring buffer capacity cleanly
	for i := 0; i < RingBufferCapacity+20; i++ {
		l.Log(LevelInfo, "ring", fmt.Sprintf("msg-%d", i))
	}
	recent = l.Recent()
	if len(recent) != RingBufferCapacity {
		t.Fatalf("expected ring buffer bounded to %d, got %d", RingBufferCapacity, len(recent))
	}
	if recent[0].Message != "msg-20" || recent[len(recent)-1].Message != fmt.Sprintf("msg-%d", RingBufferCapacity+19) {
		t.Fatalf("unexpected ring head/tail after rollover: first=%q last=%q", recent[0].Message, recent[len(recent)-1].Message)
	}
}

func TestPanicRecovery_RunSafelyAndGoSafely(t *testing.T) {
	var captured *apperr.AppError
	RunSafely("ui", "test.PanicAction", func() {
		panic("simulated nil widget dereference")
	}, func(pe *apperr.AppError) {
		captured = pe
	})

	if captured == nil || !errors.Is(captured, &apperr.AppError{Kind: apperr.ErrKindPanic}) {
		t.Fatalf("expected ErrKindPanic AppError from RunSafely, got %+v", captured)
	}

	formatted := Default().RecentFormatted(10)
	if !strings.Contains(formatted, "PANIC RECOVERED") || !strings.Contains(formatted, "simulated nil widget dereference") {
		t.Fatalf("expected recovered panic stack log in RecentFormatted, got:\n%s", formatted)
	}

	done := make(chan *apperr.AppError, 1)
	GoSafely("sync", "test.AsyncPanic", func() {
		panic("background boom")
	}, func(pe *apperr.AppError) {
		done <- pe
	})

	pe := <-done
	if pe == nil || pe.Kind != apperr.ErrKindPanic {
		t.Fatalf("expected ErrKindPanic from GoSafely, got %+v", pe)
	}
}
