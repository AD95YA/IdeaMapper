//go:build !(js && wasm)

package storage

import (
	"database/sql"
	"path/filepath"
	"strings"
	"testing"
	"time"

	_ "modernc.org/sqlite"

	"idea_app/models"
)

func TestSQLite_V2ToV3MigrationPreservesDataAndAddsSyncColumns(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "app.db")

	// 1. Seed a genuine V1/V2 schema database WITHOUT updated_at_utc or deleted_at_utc
	raw, err := sql.Open("sqlite", "file:"+dbPath+"?_pragma=foreign_keys(1)&_pragma=recursive_triggers(1)")
	if err != nil {
		t.Fatalf("open seed sqlite db: %v", err)
	}
	v2Queries := []string{
		`CREATE TABLE ideas (
			id TEXT PRIMARY KEY,
			title TEXT NOT NULL,
			description TEXT,
			icon_path TEXT,
			is_important BOOLEAN DEFAULT 0,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		);`,
		`CREATE TABLE memories (
			id TEXT PRIMARY KEY,
			title TEXT NOT NULL,
			description TEXT,
			memory_date DATETIME,
			is_important BOOLEAN DEFAULT 0,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		);`,
		`CREATE TABLE interlinks (
			id TEXT PRIMARY KEY,
			source_id TEXT NOT NULL,
			source_type TEXT NOT NULL,
			target_id TEXT NOT NULL,
			target_type TEXT NOT NULL,
			name TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		);`,
		`CREATE TABLE metaData (
			id TEXT PRIMARY KEY,
			parent_id TEXT NOT NULL,
			parent_type TEXT NOT NULL,
			level INTEGER NOT NULL,
			title TEXT NOT NULL,
			description TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		);`,
		`CREATE TABLE attachments (
			id TEXT PRIMARY KEY,
			metadata_id TEXT NOT NULL,
			file_path TEXT NOT NULL,
			is_photo BOOLEAN DEFAULT 0,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY(metadata_id) REFERENCES metaData(id) ON DELETE CASCADE
		);`,
		`INSERT INTO ideas (id, title, description, is_important) VALUES ('v2-idea-1', 'Legacy V2 Idea', 'Must survive V3 upgrade', 1);`,
		`INSERT INTO metaData (id, parent_id, parent_type, level, title) VALUES ('v2-meta-1', 'v2-idea-1', 'Idea', 1, 'Legacy Child');`,
	}
	for _, q := range v2Queries {
		if _, err := raw.Exec(q); err != nil {
			t.Fatalf("seed v2 query failed: %v", err)
		}
	}
	_ = raw.Close()

	// 2. Open via V3 SQLiteProvider -> triggers automatic V2->V3 migration
	provider := NewSQLiteProvider()
	if err := provider.Initialize(tmpDir); err != nil {
		t.Fatalf("SQLiteProvider.Initialize migration failed: %v", err)
	}
	defer provider.Close()

	ideas, err := provider.GetAllIdeas()
	if err != nil || len(ideas) != 1 {
		t.Fatalf("expected 1 preserved V2 idea, got %d (err=%v)", len(ideas), err)
	}
	if ideas[0].Title != "Legacy V2 Idea" || ideas[0].UpdatedAtUTC == 0 {
		t.Fatalf("expected backfilled updated_at_utc on migrated idea, got %+v", ideas[0])
	}

	// Verify V2 nested metadata survived
	loaded, err := provider.GetIdeaByID("v2-idea-1")
	if err != nil || loaded == nil || len(loaded.MetaData) != 1 {
		t.Fatalf("expected preserved nested metadata after migration")
	}

	// Verify idempotent re-initialization
	_ = provider.Close()
	if err := provider.Initialize(tmpDir); err != nil {
		t.Fatalf("second Initialize (idempotency check) failed: %v", err)
	}

	// Verify deletion records tombstones + cascade deletes children
	if err := provider.DeleteIdea("v2-idea-1"); err != nil {
		t.Fatalf("DeleteIdea failed: %v", err)
	}
	tombstones, err := provider.GetTombstones()
	if err != nil || len(tombstones) < 2 {
		t.Fatalf("expected tombstones for deleted idea and child metadata, got %d", len(tombstones))
	}
}

func TestMemoryStore_WasmSerializationAndInvariants(t *testing.T) {
	var lastSaved []byte
	ms := NewMemoryStore(func(b []byte) error {
		lastSaved = append([]byte(nil), b...)
		return nil
	})
	_ = ms.Initialize("wasm://localStorage")

	hooksFired := 0
	ms.RegisterMutationHook(func() {
		hooksFired++
	})

	idea := &models.Idea{
		ID:          models.NewID(),
		Title:       "WASM Web Thought",
		Description: "Persists across browser reload",
		IsImportant: true,
	}
	if err := ms.CreateIdea(idea); err != nil {
		t.Fatalf("CreateIdea failed: %v", err)
	}
	if len(lastSaved) == 0 || hooksFired != 1 {
		t.Fatalf("expected persist callback and mutation hook on CreateIdea")
	}

	// Boundary check: reject Level 7 and invalid ParentType
	badLevel := &models.MetaData{
		ID:         models.NewID(),
		ParentID:   idea.ID,
		ParentType: "Idea",
		Level:      7,
		Title:      "Too Deep",
	}
	if err := ms.CreateMetaData(badLevel); err == nil || !strings.Contains(err.Error(), "level of 6") {
		t.Fatalf("expected Level 7 rejection, got: %v", err)
	}
	badParent := &models.MetaData{
		ID:         models.NewID(),
		ParentID:   idea.ID,
		ParentType: "Unknown",
		Level:      1,
		Title:      "Bad Parent",
	}
	if err := ms.CreateMetaData(badParent); err == nil {
		t.Fatalf("expected invalid parent_type rejection")
	}

	// Create valid L1 -> L2 chain + Attachment + Memory
	m1 := &models.MetaData{ID: models.NewID(), ParentID: idea.ID, ParentType: "Idea", Level: 1, Title: "Branch 1"}
	m2 := &models.MetaData{ID: models.NewID(), ParentID: m1.ID, ParentType: "MetaData", Level: 2, Title: "Leaf 2"}
	_ = ms.CreateMetaData(m1)
	_ = ms.CreateMetaData(m2)
	_ = ms.AddAttachment(m2.ID, "photo.jpg", true, models.NewID())

	mem := &models.Memory{ID: models.NewID(), Title: "Reload Checkpoint", Date: time.Now()}
	_ = ms.CreateMemory(mem)

	// Simulate fresh WASM boot restoring from localStorage JSON snapshot
	ms2 := NewMemoryStore(nil)
	if err := ms2.UnmarshalState(lastSaved); err != nil {
		t.Fatalf("UnmarshalState failed: %v", err)
	}
	restoredIdea, _ := ms2.GetIdeaByID(idea.ID)
	if restoredIdea == nil || len(restoredIdea.MetaData) != 1 || len(restoredIdea.MetaData[0].SubMetaData) != 1 {
		t.Fatalf("expected full recursive metadata hierarchy restored after browser reload simulation")
	}

	// Verify cascade deletion + tombstones
	_ = ms2.DeleteIdea(idea.ID)
	if gone, _ := ms2.GetMetaDataByID(m2.ID); gone != nil {
		t.Fatalf("expected cascade deletion to remove L2 metadata")
	}
	ts, _ := ms2.GetTombstones()
	if len(ts) < 3 {
		t.Fatalf("expected tombstones for idea + m1 + m2, got %d", len(ts))
	}
}
