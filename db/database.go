package db

import (
	"fmt"
	"sync"

	"idea_app/internal/storage"
	"idea_app/models"
)

var (
	providerMu     sync.RWMutex
	activeProvider storage.Provider
)

// Initialize opens the platform-appropriate StorageProvider (SQLite on Android/Desktop,
// localStorage/IndexedDB on WebAssembly) and sets up tables/migrations.
func Initialize(dbDir string) error {
	p := storage.DefaultProvider()
	if err := p.Initialize(dbDir); err != nil {
		return err
	}

	providerMu.Lock()
	if activeProvider != nil {
		_ = activeProvider.Close()
	}
	activeProvider = p
	providerMu.Unlock()

	syncNativeHandle(p)
	return nil
}

// SetProviderForTest allows tests to inject a custom StorageProvider (e.g., MemoryStore).
func SetProviderForTest(p storage.Provider) {
	providerMu.Lock()
	activeProvider = p
	providerMu.Unlock()
	syncNativeHandle(p)
}

func getProvider() (storage.Provider, error) {
	providerMu.RLock()
	p := activeProvider
	providerMu.RUnlock()
	if p == nil {
		return nil, fmt.Errorf("storage provider not initialized")
	}
	return p, nil
}

// Close cleanly shuts down the active storage provider.
func Close() {
	providerMu.Lock()
	p := activeProvider
	activeProvider = nil
	providerMu.Unlock()

	clearNativeHandle()
	if p != nil {
		_ = p.Close()
	}
}

// SupportsFileBackup returns true when the platform supports local filesystem SQLite snapshots.
func SupportsFileBackup() bool {
	p, err := getProvider()
	if err != nil {
		return false
	}
	return p.SupportsFileBackup()
}

// CloneDatabaseFile copies the active database file atomically when supported.
func CloneDatabaseFile(dstPath string) error {
	p, err := getProvider()
	if err != nil {
		return err
	}
	return p.CloneDatabaseFile(dstPath)
}

// ExportSyncState exports the entire local knowledge graph and tombstones for cloud sync.
func ExportSyncState() (*models.CloudSyncState, error) {
	p, err := getProvider()
	if err != nil {
		return nil, err
	}
	return p.ExportSyncState()
}

// ApplySyncState applies a merged or remote snapshot to local storage.
func ApplySyncState(state *models.CloudSyncState, replaceLocal bool) error {
	p, err := getProvider()
	if err != nil {
		return err
	}
	return p.ApplySyncState(state, replaceLocal)
}

// GetTombstones returns recorded deleted entity IDs for sync reconciliation.
func GetTombstones() ([]*models.Tombstone, error) {
	p, err := getProvider()
	if err != nil {
		return nil, err
	}
	return p.GetTombstones()
}

// RegisterMutationHook subscribes a callback invoked whenever local graph data mutates.
func RegisterMutationHook(fn func()) {
	p, err := getProvider()
	if err != nil {
		return
	}
	p.RegisterMutationHook(fn)
}
