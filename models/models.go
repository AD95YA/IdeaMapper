package models

import "time"

const (
	// AppVersion identifies the unified release version across Android, Desktop, and Web.
	AppVersion = "v0.6"
	// AppSemVer provides the semantic version passed to mobile/desktop packagers.
	AppSemVer = "0.6.0"
)

// Idea captures a creative concept or topic. Fields are ordered from largest alignment
// (pointers/slices/strings/int64) down to bool to minimize struct padding overhead.
type Idea struct {
	MetaData     []*MetaData `json:"MetaData,omitempty"`
	ID           string      `json:"ID"`
	Title        string      `json:"Title"`
	Description  string      `json:"Description"`
	IconPath     string      `json:"IconPath"`
	UpdatedAtUTC int64       `json:"UpdatedAtUTC,omitempty"`
	DeletedAtUTC int64       `json:"DeletedAtUTC,omitempty"`
	IsImportant  bool        `json:"IsImportant"`
}

// Memory captures a time-anchored chronological journal entry.
type Memory struct {
	Date         time.Time   `json:"Date"`
	MetaData     []*MetaData `json:"MetaData,omitempty"`
	ID           string      `json:"ID"`
	Title        string      `json:"Title"`
	Description  string      `json:"Description"`
	UpdatedAtUTC int64       `json:"UpdatedAtUTC,omitempty"`
	DeletedAtUTC int64       `json:"DeletedAtUTC,omitempty"`
	IsImportant  bool        `json:"IsImportant"`
}

// InterLink connects heterogeneous knowledge graph nodes with a labeled relationship.
type InterLink struct {
	LinkMetaData *MetaData `json:"LinkMetaData,omitempty"`
	ID           string    `json:"ID"`
	SourceID     string    `json:"SourceID"`
	SourceType   string    `json:"SourceType"` // "Idea" or "Memory"
	TargetID     string    `json:"TargetID"`
	TargetType   string    `json:"TargetType"` // "Idea" or "Memory"
	Name         string    `json:"Name"`
	UpdatedAtUTC int64     `json:"UpdatedAtUTC,omitempty"`
	DeletedAtUTC int64     `json:"DeletedAtUTC,omitempty"`
}

// MetaData represents up to 6 recursive levels of polymorphic sub-thoughts and attachments.
type MetaData struct {
	FilePaths    []string    `json:"FilePaths,omitempty"`
	PhotoPaths   []string    `json:"PhotoPaths,omitempty"`
	SubMetaData  []*MetaData `json:"SubMetaData,omitempty"`
	ID           string      `json:"ID"`
	ParentID     string      `json:"ParentID"`
	ParentType   string      `json:"ParentType"` // "Idea", "Memory", "InterLink", "MetaData"
	Title        string      `json:"Title"`
	Description  string      `json:"Description"`
	UpdatedAtUTC int64       `json:"UpdatedAtUTC,omitempty"`
	DeletedAtUTC int64       `json:"DeletedAtUTC,omitempty"`
	Level        int         `json:"Level"`
}

// MindNode provides a unified sync/projection record across Idea, Memory, MetaData, and InterLink entities.
type MindNode struct {
	ID           string `json:"id"`
	Kind         string `json:"kind"`
	ParentID     string `json:"parent_id,omitempty"`
	ParentType   string `json:"parent_type,omitempty"`
	Title        string `json:"title"`
	Description  string `json:"description,omitempty"`
	UpdatedAtUTC int64  `json:"updated_at_utc"`
	DeletedAtUTC int64  `json:"deleted_at_utc,omitempty"`
	Level        int    `json:"level,omitempty"`
	IsImportant  bool   `json:"is_important,omitempty"`
}

// Tombstone records deleted entity IDs so deletions propagate cleanly during cross-device sync.
type Tombstone struct {
	ID           string `json:"id"`
	EntityType   string `json:"entity_type"`
	DeletedAtUTC int64  `json:"deleted_at_utc"`
}

// CloudSyncState serializes the full graph + tombstones for cross-device Drive synchronization.
type CloudSyncState struct {
	Ideas         []*Idea      `json:"ideas"`
	Memories      []*Memory    `json:"memories"`
	InterLinks    []*InterLink `json:"interlinks"`
	Tombstones    []*Tombstone `json:"tombstones,omitempty"`
	SchemaVersion int          `json:"schema_version"`
	LastSyncUTC   int64        `json:"last_sync_utc"`
}

// SyncStatus describes the UI header badge synchronization state.
type SyncStatus uint8

const (
	SyncStatusOffline SyncStatus = iota
	SyncStatusSyncing
	SyncStatusSynced
	SyncStatusError
)
