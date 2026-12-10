package storage

import (
	"fmt"
	"idea_app/models"
)

// Provider abstracts persistent storage across Android/Desktop (SQLite) and Web/WASM (localStorage/IndexedDB).
type Provider interface {
	Initialize(storageDir string) error
	Close() error
	StorageDir() string
	SupportsFileBackup() bool
	CloneDatabaseFile(dstPath string) error

	// Ideas
	CreateIdea(idea *models.Idea) error
	GetAllIdeas() ([]*models.Idea, error)
	GetIdeaByID(id string) (*models.Idea, error)
	UpdateIdea(idea *models.Idea) error
	DeleteIdea(id string) error

	// Memories
	CreateMemory(mem *models.Memory) error
	GetAllMemories() ([]*models.Memory, error)
	GetMemoryByID(id string) (*models.Memory, error)
	UpdateMemory(mem *models.Memory) error
	DeleteMemory(id string) error

	// MetaData & Attachments
	CreateMetaData(meta *models.MetaData) error
	GetMetaDataForParent(parentID, parentType string) ([]*models.MetaData, error)
	GetMetaDataByID(id string) (*models.MetaData, error)
	UpdateMetaData(meta *models.MetaData) error
	DeleteMetaData(id string) error
	AddAttachment(metadataID, path string, isPhoto bool, attachID string) error

	// InterLinks
	CreateInterLink(link *models.InterLink) error
	GetInterLinksForSource(sourceID string) ([]*models.InterLink, error)
	GetAllInterLinks() ([]*models.InterLink, error)
	DeleteInterLink(id string) error

	// Sync & Tombstones
	ExportSyncState() (*models.CloudSyncState, error)
	ApplySyncState(state *models.CloudSyncState, replaceLocal bool) error
	GetTombstones() ([]*models.Tombstone, error)
	RegisterMutationHook(fn func())
}

// ValidateMetaData enforces V1/V2/V3 polymorphic invariants prior to persistence.
func ValidateMetaData(m *models.MetaData) error {
	if m == nil {
		return fmt.Errorf("metadata cannot be nil")
	}
	if m.Level > 6 {
		return fmt.Errorf("maximum metadata nesting level of 6 exceeded")
	}
	if m.Level < 1 {
		return fmt.Errorf("metadata level must be between 1 and 6, got %d", m.Level)
	}
	switch m.ParentType {
	case "Idea", "Memory", "InterLink", "MetaData":
	default:
		return fmt.Errorf("invalid metadata parent_type %q", m.ParentType)
	}
	if m.ID == "" {
		return fmt.Errorf("metadata ID cannot be empty")
	}
	if m.ParentID == "" {
		return fmt.Errorf("metadata ParentID cannot be empty")
	}
	return nil
}

// DefaultProvider instantiates the platform-appropriate StorageProvider.
func DefaultProvider() Provider {
	return newPlatformProvider()
}
