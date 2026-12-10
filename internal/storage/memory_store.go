package storage

import (
	"encoding/json"
	"fmt"
	"sort"
	"sync"
	"time"

	"idea_app/models"
)

// MemoryStore is a thread-safe, pure-Go relational graph store supporting cascade deletes,
// tombstones, and deterministic JSON state snapshots. It powers the Web/WASM storage adapter
// and enables race-free cross-platform storage testing.
type MemoryStore struct {
	mu            sync.RWMutex
	storageDir    string
	ideas         map[string]*models.Idea
	memories      map[string]*models.Memory
	interlinks    map[string]*models.InterLink
	metaData      map[string]*models.MetaData
	tombstones    map[string]*models.Tombstone
	mutationHooks []func()
	onPersist     func([]byte) error
}

// NewMemoryStore initializes a clean in-memory graph store.
func NewMemoryStore(onPersist func([]byte) error) *MemoryStore {
	return &MemoryStore{
		ideas:      make(map[string]*models.Idea),
		memories:   make(map[string]*models.Memory),
		interlinks: make(map[string]*models.InterLink),
		metaData:   make(map[string]*models.MetaData),
		tombstones: make(map[string]*models.Tombstone),
		onPersist:  onPersist,
	}
}

func (ms *MemoryStore) Initialize(storageDir string) error {
	ms.mu.Lock()
	ms.storageDir = storageDir
	if ms.ideas == nil {
		ms.ideas = make(map[string]*models.Idea)
		ms.memories = make(map[string]*models.Memory)
		ms.interlinks = make(map[string]*models.InterLink)
		ms.metaData = make(map[string]*models.MetaData)
		ms.tombstones = make(map[string]*models.Tombstone)
	}
	ms.mu.Unlock()
	return nil
}

func (ms *MemoryStore) Close() error {
	return nil
}

func (ms *MemoryStore) StorageDir() string {
	ms.mu.RLock()
	defer ms.mu.RUnlock()
	return ms.storageDir
}

func (ms *MemoryStore) SupportsFileBackup() bool {
	return false
}

func (ms *MemoryStore) CloneDatabaseFile(_ string) error {
	return fmt.Errorf("file-based SQLite backup is not supported on this storage provider")
}

func (ms *MemoryStore) RegisterMutationHook(fn func()) {
	if fn == nil {
		return
	}
	ms.mu.Lock()
	ms.mutationHooks = append(ms.mutationHooks, fn)
	ms.mu.Unlock()
}

func (ms *MemoryStore) notifyMutated(hooks []func()) {
	if ms.onPersist != nil {
		if blob, err := ms.MarshalState(); err == nil {
			_ = ms.onPersist(blob)
		}
	}
	for _, fn := range hooks {
		fn()
	}
}

// MarshalState serializes the entire store into a CloudSyncState JSON document.
func (ms *MemoryStore) MarshalState() ([]byte, error) {
	state, err := ms.ExportSyncState()
	if err != nil {
		return nil, err
	}
	return json.Marshal(state)
}

// UnmarshalState restores the store from serialized CloudSyncState JSON bytes.
func (ms *MemoryStore) UnmarshalState(data []byte) error {
	if len(data) == 0 {
		return nil
	}
	var state models.CloudSyncState
	if err := json.Unmarshal(data, &state); err != nil {
		return fmt.Errorf("decode memory store state: %w", err)
	}
	return ms.applyStateInternal(&state, true, false)
}

func (ms *MemoryStore) CreateIdea(idea *models.Idea) error {
	if idea == nil || idea.ID == "" {
		return fmt.Errorf("idea and ID cannot be empty")
	}
	now := time.Now().UTC().Unix()
	if idea.UpdatedAtUTC == 0 {
		idea.UpdatedAtUTC = now
	}

	ms.mu.Lock()
	cp := *idea
	cp.MetaData = nil
	ms.ideas[idea.ID] = &cp
	delete(ms.tombstones, idea.ID)
	hooks := append([]func(){}, ms.mutationHooks...)
	ms.mu.Unlock()

	ms.notifyMutated(hooks)
	return nil
}

func (ms *MemoryStore) GetAllIdeas() ([]*models.Idea, error) {
	ms.mu.RLock()
	out := make([]*models.Idea, 0, len(ms.ideas))
	for _, item := range ms.ideas {
		if item.DeletedAtUTC > 0 {
			continue
		}
		cp := *item
		out = append(out, &cp)
	}
	ms.mu.RUnlock()

	sort.Slice(out, func(i, j int) bool {
		if out[i].UpdatedAtUTC != out[j].UpdatedAtUTC {
			return out[i].UpdatedAtUTC > out[j].UpdatedAtUTC
		}
		return out[i].Title < out[j].Title
	})
	return out, nil
}

func (ms *MemoryStore) GetIdeaByID(id string) (*models.Idea, error) {
	ms.mu.RLock()
	item, ok := ms.ideas[id]
	if !ok || item.DeletedAtUTC > 0 {
		ms.mu.RUnlock()
		return nil, nil
	}
	cp := *item
	cp.MetaData = ms.buildMetaTreeLocked(cp.ID, "Idea", 1)
	ms.mu.RUnlock()
	return &cp, nil
}

func (ms *MemoryStore) UpdateIdea(idea *models.Idea) error {
	if idea == nil || idea.ID == "" {
		return fmt.Errorf("idea cannot be nil")
	}
	ms.mu.Lock()
	existing, ok := ms.ideas[idea.ID]
	if !ok {
		ms.mu.Unlock()
		return nil
	}
	idea.UpdatedAtUTC = time.Now().UTC().Unix()
	existing.Title = idea.Title
	existing.Description = idea.Description
	existing.IconPath = idea.IconPath
	existing.IsImportant = idea.IsImportant
	existing.UpdatedAtUTC = idea.UpdatedAtUTC
	hooks := append([]func(){}, ms.mutationHooks...)
	ms.mu.Unlock()

	ms.notifyMutated(hooks)
	return nil
}

func (ms *MemoryStore) DeleteIdea(id string) error {
	if id == "" {
		return nil
	}
	now := time.Now().UTC().Unix()
	ms.mu.Lock()
	if _, ok := ms.ideas[id]; !ok {
		ms.mu.Unlock()
		return nil
	}
	delete(ms.ideas, id)
	ms.tombstones[id] = &models.Tombstone{ID: id, EntityType: "Idea", DeletedAtUTC: now}
	ms.cascadeDeleteMetaForParentLocked(id, "Idea", now)
	hooks := append([]func(){}, ms.mutationHooks...)
	ms.mu.Unlock()

	ms.notifyMutated(hooks)
	return nil
}

func (ms *MemoryStore) CreateMemory(mem *models.Memory) error {
	if mem == nil || mem.ID == "" {
		return fmt.Errorf("memory and ID cannot be empty")
	}
	if mem.UpdatedAtUTC == 0 {
		mem.UpdatedAtUTC = time.Now().UTC().Unix()
	}

	ms.mu.Lock()
	cp := *mem
	cp.MetaData = nil
	ms.memories[mem.ID] = &cp
	delete(ms.tombstones, mem.ID)
	hooks := append([]func(){}, ms.mutationHooks...)
	ms.mu.Unlock()

	ms.notifyMutated(hooks)
	return nil
}

func (ms *MemoryStore) GetAllMemories() ([]*models.Memory, error) {
	ms.mu.RLock()
	out := make([]*models.Memory, 0, len(ms.memories))
	for _, m := range ms.memories {
		if m.DeletedAtUTC > 0 {
			continue
		}
		cp := *m
		out = append(out, &cp)
	}
	ms.mu.RUnlock()

	sort.Slice(out, func(i, j int) bool {
		return out[i].Date.After(out[j].Date)
	})
	return out, nil
}

func (ms *MemoryStore) GetMemoryByID(id string) (*models.Memory, error) {
	ms.mu.RLock()
	item, ok := ms.memories[id]
	if !ok || item.DeletedAtUTC > 0 {
		ms.mu.RUnlock()
		return nil, nil
	}
	cp := *item
	cp.MetaData = ms.buildMetaTreeLocked(cp.ID, "Memory", 1)
	ms.mu.RUnlock()
	return &cp, nil
}

func (ms *MemoryStore) UpdateMemory(mem *models.Memory) error {
	if mem == nil || mem.ID == "" {
		return fmt.Errorf("memory cannot be nil")
	}
	ms.mu.Lock()
	existing, ok := ms.memories[mem.ID]
	if !ok {
		ms.mu.Unlock()
		return nil
	}
	mem.UpdatedAtUTC = time.Now().UTC().Unix()
	existing.Title = mem.Title
	existing.Description = mem.Description
	existing.Date = mem.Date
	existing.IsImportant = mem.IsImportant
	existing.UpdatedAtUTC = mem.UpdatedAtUTC
	hooks := append([]func(){}, ms.mutationHooks...)
	ms.mu.Unlock()

	ms.notifyMutated(hooks)
	return nil
}

func (ms *MemoryStore) DeleteMemory(id string) error {
	if id == "" {
		return nil
	}
	now := time.Now().UTC().Unix()
	ms.mu.Lock()
	if _, ok := ms.memories[id]; !ok {
		ms.mu.Unlock()
		return nil
	}
	delete(ms.memories, id)
	ms.tombstones[id] = &models.Tombstone{ID: id, EntityType: "Memory", DeletedAtUTC: now}
	ms.cascadeDeleteMetaForParentLocked(id, "Memory", now)
	hooks := append([]func(){}, ms.mutationHooks...)
	ms.mu.Unlock()

	ms.notifyMutated(hooks)
	return nil
}

func (ms *MemoryStore) CreateMetaData(m *models.MetaData) error {
	if err := ValidateMetaData(m); err != nil {
		return err
	}
	if m.UpdatedAtUTC == 0 {
		m.UpdatedAtUTC = time.Now().UTC().Unix()
	}

	ms.mu.Lock()
	cp := *m
	cp.FilePaths = append([]string(nil), m.FilePaths...)
	cp.PhotoPaths = append([]string(nil), m.PhotoPaths...)
	cp.SubMetaData = nil
	ms.metaData[m.ID] = &cp
	delete(ms.tombstones, m.ID)
	hooks := append([]func(){}, ms.mutationHooks...)
	ms.mu.Unlock()

	ms.notifyMutated(hooks)
	return nil
}

func (ms *MemoryStore) GetMetaDataForParent(parentID, parentType string) ([]*models.MetaData, error) {
	ms.mu.RLock()
	tree := ms.buildMetaTreeLocked(parentID, parentType, 1)
	ms.mu.RUnlock()
	return tree, nil
}

func (ms *MemoryStore) GetMetaDataByID(id string) (*models.MetaData, error) {
	ms.mu.RLock()
	item, ok := ms.metaData[id]
	if !ok || item.DeletedAtUTC > 0 {
		ms.mu.RUnlock()
		return nil, nil
	}
	cp := *item
	cp.FilePaths = append([]string(nil), item.FilePaths...)
	cp.PhotoPaths = append([]string(nil), item.PhotoPaths...)
	ms.mu.RUnlock()
	return &cp, nil
}

func (ms *MemoryStore) UpdateMetaData(m *models.MetaData) error {
	if m == nil || m.ID == "" {
		return fmt.Errorf("metadata cannot be nil")
	}
	ms.mu.Lock()
	existing, ok := ms.metaData[m.ID]
	if !ok {
		ms.mu.Unlock()
		return nil
	}
	m.UpdatedAtUTC = time.Now().UTC().Unix()
	existing.Title = m.Title
	existing.Description = m.Description
	existing.UpdatedAtUTC = m.UpdatedAtUTC
	hooks := append([]func(){}, ms.mutationHooks...)
	ms.mu.Unlock()

	ms.notifyMutated(hooks)
	return nil
}

func (ms *MemoryStore) DeleteMetaData(id string) error {
	if id == "" {
		return nil
	}
	now := time.Now().UTC().Unix()
	ms.mu.Lock()
	if _, ok := ms.metaData[id]; !ok {
		ms.mu.Unlock()
		return nil
	}
	delete(ms.metaData, id)
	ms.tombstones[id] = &models.Tombstone{ID: id, EntityType: "MetaData", DeletedAtUTC: now}
	ms.cascadeDeleteMetaForParentLocked(id, "MetaData", now)
	hooks := append([]func(){}, ms.mutationHooks...)
	ms.mu.Unlock()

	ms.notifyMutated(hooks)
	return nil
}

func (ms *MemoryStore) AddAttachment(metadataID, path string, isPhoto bool, _ string) error {
	ms.mu.Lock()
	m, ok := ms.metaData[metadataID]
	if !ok {
		ms.mu.Unlock()
		return fmt.Errorf("metadata %s not found", metadataID)
	}
	if isPhoto {
		m.PhotoPaths = append(m.PhotoPaths, path)
	} else {
		m.FilePaths = append(m.FilePaths, path)
	}
	m.UpdatedAtUTC = time.Now().UTC().Unix()
	hooks := append([]func(){}, ms.mutationHooks...)
	ms.mu.Unlock()

	ms.notifyMutated(hooks)
	return nil
}

func (ms *MemoryStore) CreateInterLink(link *models.InterLink) error {
	if link == nil || link.ID == "" {
		return fmt.Errorf("interlink and ID cannot be empty")
	}
	if link.UpdatedAtUTC == 0 {
		link.UpdatedAtUTC = time.Now().UTC().Unix()
	}

	ms.mu.Lock()
	cp := *link
	cp.LinkMetaData = nil
	ms.interlinks[link.ID] = &cp
	delete(ms.tombstones, link.ID)
	hooks := append([]func(){}, ms.mutationHooks...)
	ms.mu.Unlock()

	ms.notifyMutated(hooks)
	return nil
}

func (ms *MemoryStore) GetInterLinksForSource(sourceID string) ([]*models.InterLink, error) {
	ms.mu.RLock()
	var links []*models.InterLink
	for _, l := range ms.interlinks {
		if l.DeletedAtUTC > 0 {
			continue
		}
		if l.SourceID == sourceID || l.TargetID == sourceID {
			cp := *l
			children := ms.buildMetaTreeLocked(cp.ID, "InterLink", 1)
			if len(children) > 0 {
				cp.LinkMetaData = children[0]
			}
			links = append(links, &cp)
		}
	}
	ms.mu.RUnlock()
	return links, nil
}

func (ms *MemoryStore) GetAllInterLinks() ([]*models.InterLink, error) {
	ms.mu.RLock()
	var links []*models.InterLink
	for _, l := range ms.interlinks {
		if l.DeletedAtUTC > 0 {
			continue
		}
		cp := *l
		children := ms.buildMetaTreeLocked(cp.ID, "InterLink", 1)
		if len(children) > 0 {
			cp.LinkMetaData = children[0]
		}
		links = append(links, &cp)
	}
	ms.mu.RUnlock()

	sort.Slice(links, func(i, j int) bool {
		return links[i].UpdatedAtUTC > links[j].UpdatedAtUTC
	})
	return links, nil
}

func (ms *MemoryStore) DeleteInterLink(id string) error {
	if id == "" {
		return nil
	}
	now := time.Now().UTC().Unix()
	ms.mu.Lock()
	if _, ok := ms.interlinks[id]; !ok {
		ms.mu.Unlock()
		return nil
	}
	delete(ms.interlinks, id)
	ms.tombstones[id] = &models.Tombstone{ID: id, EntityType: "InterLink", DeletedAtUTC: now}
	ms.cascadeDeleteMetaForParentLocked(id, "InterLink", now)
	hooks := append([]func(){}, ms.mutationHooks...)
	ms.mu.Unlock()

	ms.notifyMutated(hooks)
	return nil
}

func (ms *MemoryStore) ExportSyncState() (*models.CloudSyncState, error) {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	state := &models.CloudSyncState{
		SchemaVersion: 3,
		LastSyncUTC:   time.Now().UTC().Unix(),
	}
	for _, item := range ms.ideas {
		cp := *item
		cp.MetaData = ms.buildMetaTreeLocked(cp.ID, "Idea", 1)
		state.Ideas = append(state.Ideas, &cp)
	}
	for _, m := range ms.memories {
		cp := *m
		cp.MetaData = ms.buildMetaTreeLocked(cp.ID, "Memory", 1)
		state.Memories = append(state.Memories, &cp)
	}
	for _, l := range ms.interlinks {
		cp := *l
		children := ms.buildMetaTreeLocked(cp.ID, "InterLink", 1)
		if len(children) > 0 {
			cp.LinkMetaData = children[0]
		}
		state.InterLinks = append(state.InterLinks, &cp)
	}
	for _, ts := range ms.tombstones {
		cp := *ts
		state.Tombstones = append(state.Tombstones, &cp)
	}
	return state, nil
}

func (ms *MemoryStore) ApplySyncState(state *models.CloudSyncState, replaceLocal bool) error {
	return ms.applyStateInternal(state, replaceLocal, true)
}

func (ms *MemoryStore) applyStateInternal(state *models.CloudSyncState, replaceLocal bool, emitHooks bool) error {
	if state == nil {
		return nil
	}
	ms.mu.Lock()
	if replaceLocal {
		ms.ideas = make(map[string]*models.Idea)
		ms.memories = make(map[string]*models.Memory)
		ms.interlinks = make(map[string]*models.InterLink)
		ms.metaData = make(map[string]*models.MetaData)
		ms.tombstones = make(map[string]*models.Tombstone)
	}

	for _, idea := range state.Ideas {
		if idea == nil || idea.ID == "" {
			continue
		}
		cp := *idea
		subs := cp.MetaData
		cp.MetaData = nil
		ms.ideas[cp.ID] = &cp
		ms.insertMetaTreeLocked(subs, cp.ID, "Idea")
	}
	for _, mem := range state.Memories {
		if mem == nil || mem.ID == "" {
			continue
		}
		cp := *mem
		subs := cp.MetaData
		cp.MetaData = nil
		ms.memories[cp.ID] = &cp
		ms.insertMetaTreeLocked(subs, cp.ID, "Memory")
	}
	for _, link := range state.InterLinks {
		if link == nil || link.ID == "" {
			continue
		}
		cp := *link
		meta := cp.LinkMetaData
		cp.LinkMetaData = nil
		ms.interlinks[cp.ID] = &cp
		if meta != nil {
			ms.insertMetaTreeLocked([]*models.MetaData{meta}, cp.ID, "InterLink")
		}
	}
	for _, ts := range state.Tombstones {
		if ts == nil || ts.ID == "" {
			continue
		}
		cp := *ts
		ms.tombstones[cp.ID] = &cp
	}
	hooks := append([]func(){}, ms.mutationHooks...)
	ms.mu.Unlock()

	if emitHooks {
		ms.notifyMutated(hooks)
	}
	return nil
}

func (ms *MemoryStore) GetTombstones() ([]*models.Tombstone, error) {
	ms.mu.RLock()
	defer ms.mu.RUnlock()
	out := make([]*models.Tombstone, 0, len(ms.tombstones))
	for _, ts := range ms.tombstones {
		cp := *ts
		out = append(out, &cp)
	}
	return out, nil
}

func (ms *MemoryStore) insertMetaTreeLocked(list []*models.MetaData, parentID, parentType string) {
	for _, m := range list {
		if m == nil || m.ID == "" || m.Level < 1 || m.Level > 6 {
			continue
		}
		cp := *m
		cp.ParentID = parentID
		cp.ParentType = parentType
		subs := cp.SubMetaData
		cp.SubMetaData = nil
		cp.FilePaths = append([]string(nil), m.FilePaths...)
		cp.PhotoPaths = append([]string(nil), m.PhotoPaths...)
		ms.metaData[cp.ID] = &cp
		if len(subs) > 0 && cp.Level < 6 {
			ms.insertMetaTreeLocked(subs, cp.ID, "MetaData")
		}
	}
}

func (ms *MemoryStore) buildMetaTreeLocked(parentID, parentType string, depth int) []*models.MetaData {
	if depth > 6 {
		return nil
	}
	var result []*models.MetaData
	for _, m := range ms.metaData {
		if m.DeletedAtUTC > 0 {
			continue
		}
		if m.ParentID == parentID && m.ParentType == parentType {
			cp := *m
			cp.FilePaths = append([]string(nil), m.FilePaths...)
			cp.PhotoPaths = append([]string(nil), m.PhotoPaths...)
			if cp.Level < 6 {
				cp.SubMetaData = ms.buildMetaTreeLocked(cp.ID, "MetaData", cp.Level+1)
			}
			result = append(result, &cp)
		}
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].UpdatedAtUTC != result[j].UpdatedAtUTC {
			return result[i].UpdatedAtUTC < result[j].UpdatedAtUTC
		}
		return result[i].Title < result[j].Title
	})
	return result
}

func (ms *MemoryStore) cascadeDeleteMetaForParentLocked(parentID, parentType string, now int64) {
	var toDelete []string
	for id, m := range ms.metaData {
		if m.ParentID == parentID && m.ParentType == parentType {
			toDelete = append(toDelete, id)
		}
	}
	for _, childID := range toDelete {
		delete(ms.metaData, childID)
		ms.tombstones[childID] = &models.Tombstone{ID: childID, EntityType: "MetaData", DeletedAtUTC: now}
		ms.cascadeDeleteMetaForParentLocked(childID, "MetaData", now)
	}
}
