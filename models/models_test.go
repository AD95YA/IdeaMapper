package models

import (
	"regexp"
	"testing"
	"time"
	"unsafe"
)

func TestUUIDFormat(t *testing.T) {
	id := NewID()
	re := regexp.MustCompile(`^[0-9a-f]{32}$`)
	if !re.MatchString(id) {
		t.Fatalf("expected 32-char crypto-random hex ID, got %q", id)
	}
	if NewID() == id {
		t.Fatalf("expected unique ID across consecutive calls")
	}
}

func TestStructAlignmentAndSyncFields(t *testing.T) {
	now := time.Now().UTC().Unix()
	idea := &Idea{
		ID:           NewID(),
		Title:        "Aligned Idea",
		UpdatedAtUTC: now,
		IsImportant:  true,
	}
	if idea.UpdatedAtUTC != now || idea.DeletedAtUTC != 0 {
		t.Fatalf("unexpected sync timestamps: updated=%d deleted=%d", idea.UpdatedAtUTC, idea.DeletedAtUTC)
	}
	// Verify field ordering leaves compact alignment (IsImportant at end of Idea)
	if unsafe.Offsetof(idea.IsImportant) < unsafe.Offsetof(idea.DeletedAtUTC) {
		t.Fatalf("expected bool field IsImportant after int64 fields for compact alignment")
	}
	mem := &Memory{}
	if unsafe.Offsetof(mem.IsImportant) < unsafe.Offsetof(mem.DeletedAtUTC) {
		t.Fatalf("expected bool field IsImportant after int64 fields in Memory")
	}
}
