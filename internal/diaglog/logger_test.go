package diaglog

import (
	"fmt"
	"testing"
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
