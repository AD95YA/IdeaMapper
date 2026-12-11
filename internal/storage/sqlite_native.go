//go:build !(js && wasm)

package storage

import (
	"database/sql"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"

	_ "modernc.org/sqlite"

	"idea_app/internal/diaglog"
	"idea_app/models"
)

// SQLiteProvider implements StorageProvider for Desktop and Android using pure-Go modernc.org/sqlite.
type SQLiteProvider struct {
	mu            sync.RWMutex
	db            *sql.DB
	storageDir    string
	mutationHooks []func()
}

func newPlatformProvider() Provider {
	return &SQLiteProvider{}
}

// NewSQLiteProvider constructs an uninitialized SQLite storage provider.
func NewSQLiteProvider() *SQLiteProvider {
	return &SQLiteProvider{}
}

// RawDB exposes the underlying *sql.DB handle for native diagnostic queries and legacy tests.
func (s *SQLiteProvider) RawDB() *sql.DB {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.db
}

func (s *SQLiteProvider) Initialize(dbDir string) error {
	var dsn string
	if dbDir == ":memory:" {
		dsn = "file:memdb1?mode=memory&cache=shared&_pragma=foreign_keys(1)&_pragma=recursive_triggers(1)"
	} else {
		if err := os.MkdirAll(dbDir, 0755); err != nil {
			return fmt.Errorf("create storage directory: %w", err)
		}
		dbPath := filepath.Join(dbDir, "app.db")
		dsn = fmt.Sprintf("file:%s?_pragma=foreign_keys(1)&_pragma=recursive_triggers(1)", dbPath)
	}

	conn, err := sql.Open("sqlite", dsn)
	if err != nil {
		return fmt.Errorf("could not open database: %w", err)
	}
	// Single connection prevents SQLite BUSY contention in shared cache / mobile environments
	conn.SetMaxOpenConns(1)

	s.mu.Lock()
	s.db = conn
	s.storageDir = dbDir
	s.mu.Unlock()

	if err := s.createTables(); err != nil {
		return err
	}
	return s.migrateV2ToV3()
}

func (s *SQLiteProvider) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.db != nil {
		err := s.db.Close()
		s.db = nil
		return err
	}
	return nil
}

func (s *SQLiteProvider) StorageDir() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.storageDir
}

func (s *SQLiteProvider) SupportsFileBackup() bool {
	return s.storageDir != "" && s.storageDir != ":memory:"
}

func (s *SQLiteProvider) CloneDatabaseFile(dstPath string) error {
	srcDB := filepath.Join(s.StorageDir(), "app.db")
	in, err := os.Open(srcDB)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dstPath)
	if err != nil {
		return err
	}
	defer out.Close()

	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return out.Sync()
}

func (s *SQLiteProvider) RegisterMutationHook(fn func()) {
	if fn == nil {
		return
	}
	s.mu.Lock()
	s.mutationHooks = append(s.mutationHooks, fn)
	s.mu.Unlock()
}

func (s *SQLiteProvider) emitMutation() {
	s.mu.RLock()
	hooks := append([]func(){}, s.mutationHooks...)
	s.mu.RUnlock()
	for _, fn := range hooks {
		fn()
	}
}

func (s *SQLiteProvider) createTables() error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS ideas (
			id TEXT PRIMARY KEY,
			title TEXT NOT NULL,
			description TEXT,
			icon_path TEXT,
			is_important BOOLEAN DEFAULT 0,
			updated_at_utc INTEGER DEFAULT 0,
			deleted_at_utc INTEGER DEFAULT 0,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		);`,
		`CREATE TABLE IF NOT EXISTS memories (
			id TEXT PRIMARY KEY,
			title TEXT NOT NULL,
			description TEXT,
			memory_date DATETIME,
			is_important BOOLEAN DEFAULT 0,
			updated_at_utc INTEGER DEFAULT 0,
			deleted_at_utc INTEGER DEFAULT 0,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		);`,
		`CREATE TABLE IF NOT EXISTS interlinks (
			id TEXT PRIMARY KEY,
			source_id TEXT NOT NULL,
			source_type TEXT NOT NULL,
			target_id TEXT NOT NULL,
			target_type TEXT NOT NULL,
			name TEXT,
			updated_at_utc INTEGER DEFAULT 0,
			deleted_at_utc INTEGER DEFAULT 0,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		);`,
		`CREATE TABLE IF NOT EXISTS metaData (
			id TEXT PRIMARY KEY,
			parent_id TEXT NOT NULL,
			parent_type TEXT NOT NULL,
			level INTEGER NOT NULL,
			title TEXT NOT NULL,
			description TEXT,
			updated_at_utc INTEGER DEFAULT 0,
			deleted_at_utc INTEGER DEFAULT 0,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		);`,
		`CREATE TABLE IF NOT EXISTS attachments (
			id TEXT PRIMARY KEY,
			metadata_id TEXT NOT NULL,
			file_path TEXT NOT NULL,
			is_photo BOOLEAN DEFAULT 0,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY(metadata_id) REFERENCES metaData(id) ON DELETE CASCADE
		);`,
		`CREATE TABLE IF NOT EXISTS tombstones (
			id TEXT PRIMARY KEY,
			entity_type TEXT NOT NULL,
			deleted_at_utc INTEGER NOT NULL
		);`,
		`CREATE INDEX IF NOT EXISTS idx_metaData_parent ON metaData(parent_id);`,
		`CREATE INDEX IF NOT EXISTS idx_interlinks_source ON interlinks(source_id);`,
		`CREATE INDEX IF NOT EXISTS idx_interlinks_target ON interlinks(target_id);`,

		// Polymorphic Cascading Delete Triggers (V1/V2 invariant)
		`CREATE TRIGGER IF NOT EXISTS cascade_idea_delete
		AFTER DELETE ON ideas
		BEGIN
			DELETE FROM metaData WHERE parent_id = old.id AND parent_type = 'Idea';
			DELETE FROM interlinks WHERE (source_id = old.id AND source_type = 'Idea') OR (target_id = old.id AND target_type = 'Idea');
		END;`,
		`CREATE TRIGGER IF NOT EXISTS cascade_memory_delete
		AFTER DELETE ON memories
		BEGIN
			DELETE FROM metaData WHERE parent_id = old.id AND parent_type = 'Memory';
			DELETE FROM interlinks WHERE (source_id = old.id AND source_type = 'Memory') OR (target_id = old.id AND target_type = 'Memory');
		END;`,
		`CREATE TRIGGER IF NOT EXISTS cascade_interlink_delete
		AFTER DELETE ON interlinks
		BEGIN
			DELETE FROM metaData WHERE parent_id = old.id AND parent_type = 'InterLink';
		END;`,
		`CREATE TRIGGER IF NOT EXISTS cascade_metadata_delete
		AFTER DELETE ON metaData
		BEGIN
			DELETE FROM metaData WHERE parent_id = old.id AND parent_type = 'MetaData';
		END;`,

		// V3 Tombstone Triggers for Cross-Device Sync Deletion Propagation
		`CREATE TRIGGER IF NOT EXISTS tombstone_idea_delete
		AFTER DELETE ON ideas
		BEGIN
			INSERT OR REPLACE INTO tombstones (id, entity_type, deleted_at_utc) VALUES (old.id, 'Idea', unixepoch());
		END;`,
		`CREATE TRIGGER IF NOT EXISTS tombstone_memory_delete
		AFTER DELETE ON memories
		BEGIN
			INSERT OR REPLACE INTO tombstones (id, entity_type, deleted_at_utc) VALUES (old.id, 'Memory', unixepoch());
		END;`,
		`CREATE TRIGGER IF NOT EXISTS tombstone_interlink_delete
		AFTER DELETE ON interlinks
		BEGIN
			INSERT OR REPLACE INTO tombstones (id, entity_type, deleted_at_utc) VALUES (old.id, 'InterLink', unixepoch());
		END;`,
		`CREATE TRIGGER IF NOT EXISTS tombstone_metadata_delete
		AFTER DELETE ON metaData
		BEGIN
			INSERT OR REPLACE INTO tombstones (id, entity_type, deleted_at_utc) VALUES (old.id, 'MetaData', unixepoch());
		END;`,
	}

	for _, query := range queries {
		if _, err := s.db.Exec(query); err != nil {
			return fmt.Errorf("error initializing SQLite schema: %w executing %s", err, query)
		}
	}
	return nil
}

// migrateV2ToV3 upgrades pre-V3 databases idempotently without losing existing user data.
func (s *SQLiteProvider) migrateV2ToV3() error {
	tables := []string{"ideas", "memories", "interlinks", "metaData"}
	for _, tbl := range tables {
		cols, err := s.getTableColumns(tbl)
		if err != nil {
			return fmt.Errorf("inspect columns for %s: %w", tbl, err)
		}
		if !cols["updated_at_utc"] {
			diaglog.Info("storage", "migrating SQLite V2->V3 column updated_at_utc", "table", tbl)
			if _, err := s.db.Exec(fmt.Sprintf("ALTER TABLE %s ADD COLUMN updated_at_utc INTEGER DEFAULT 0;", tbl)); err != nil {
				return fmt.Errorf("add updated_at_utc to %s: %w", tbl, err)
			}
			// Backfill timestamp from V1/V2 created_at
			_, _ = s.db.Exec(fmt.Sprintf("UPDATE %s SET updated_at_utc = COALESCE(strftime('%%s', created_at), unixepoch()) WHERE updated_at_utc = 0 OR updated_at_utc IS NULL;", tbl))
		}
		if !cols["deleted_at_utc"] {
			diaglog.Info("storage", "migrating SQLite V2->V3 column deleted_at_utc", "table", tbl)
			if _, err := s.db.Exec(fmt.Sprintf("ALTER TABLE %s ADD COLUMN deleted_at_utc INTEGER DEFAULT 0;", tbl)); err != nil {
				return fmt.Errorf("add deleted_at_utc to %s: %w", tbl, err)
			}
		}
	}
	return nil
}

func (s *SQLiteProvider) getTableColumns(tableName string) (map[string]bool, error) {
	rows, err := s.db.Query(fmt.Sprintf("PRAGMA table_info(%s);", tableName))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	cols := make(map[string]bool)
	for rows.Next() {
		var cid int
		var name, ctype string
		var notNull int
		var dflt sql.NullString
		var pk int
		if err := rows.Scan(&cid, &name, &ctype, &notNull, &dflt, &pk); err != nil {
			return nil, err
		}
		cols[name] = true
	}
	return cols, rows.Err()
}

func (s *SQLiteProvider) CreateIdea(idea *models.Idea) error {
	if idea == nil || idea.ID == "" {
		return fmt.Errorf("idea and ID cannot be empty")
	}
	now := time.Now().UTC().Unix()
	if idea.UpdatedAtUTC == 0 {
		idea.UpdatedAtUTC = now
	}
	_, err := s.db.Exec(
		"INSERT INTO ideas (id, title, description, icon_path, is_important, updated_at_utc, deleted_at_utc) VALUES (?, ?, ?, ?, ?, ?, ?)",
		idea.ID, idea.Title, idea.Description, idea.IconPath, idea.IsImportant, idea.UpdatedAtUTC, idea.DeletedAtUTC,
	)
	if err != nil {
		return fmt.Errorf("create idea: %w", err)
	}
	_, _ = s.db.Exec("DELETE FROM tombstones WHERE id = ?", idea.ID)
	s.emitMutation()
	return nil
}

func (s *SQLiteProvider) GetAllIdeas() ([]*models.Idea, error) {
	rows, err := s.db.Query("SELECT id, title, description, icon_path, is_important, COALESCE(updated_at_utc, 0), COALESCE(deleted_at_utc, 0) FROM ideas WHERE COALESCE(deleted_at_utc, 0) = 0 ORDER BY created_at DESC, updated_at_utc DESC")
	if err != nil {
		return nil, fmt.Errorf("query ideas: %w", err)
	}
	defer rows.Close()

	var ideas []*models.Idea
	for rows.Next() {
		i := &models.Idea{}
		var desc, icon sql.NullString
		if err := rows.Scan(&i.ID, &i.Title, &desc, &icon, &i.IsImportant, &i.UpdatedAtUTC, &i.DeletedAtUTC); err != nil {
			return nil, fmt.Errorf("scan idea: %w", err)
		}
		i.Description = desc.String
		i.IconPath = icon.String
		ideas = append(ideas, i)
	}
	return ideas, rows.Err()
}

func (s *SQLiteProvider) GetIdeaByID(id string) (*models.Idea, error) {
	row := s.db.QueryRow("SELECT id, title, description, icon_path, is_important, COALESCE(updated_at_utc, 0), COALESCE(deleted_at_utc, 0) FROM ideas WHERE id = ? AND COALESCE(deleted_at_utc, 0) = 0", id)
	i := &models.Idea{}
	var desc, icon sql.NullString
	if err := row.Scan(&i.ID, &i.Title, &desc, &icon, &i.IsImportant, &i.UpdatedAtUTC, &i.DeletedAtUTC); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("get idea %s: %w", id, err)
	}
	i.Description = desc.String
	i.IconPath = icon.String
	metaData, _ := s.GetMetaDataForParent(i.ID, "Idea")
	i.MetaData = metaData
	return i, nil
}

func (s *SQLiteProvider) UpdateIdea(idea *models.Idea) error {
	if idea == nil || idea.ID == "" {
		return fmt.Errorf("idea cannot be nil")
	}
	idea.UpdatedAtUTC = time.Now().UTC().Unix()
	_, err := s.db.Exec(
		"UPDATE ideas SET title=?, description=?, icon_path=?, is_important=?, updated_at_utc=? WHERE id=?",
		idea.Title, idea.Description, idea.IconPath, idea.IsImportant, idea.UpdatedAtUTC, idea.ID,
	)
	if err != nil {
		return fmt.Errorf("update idea: %w", err)
	}
	s.emitMutation()
	return nil
}

func (s *SQLiteProvider) DeleteIdea(id string) error {
	if id == "" {
		return nil
	}
	res, err := s.db.Exec("DELETE FROM ideas WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("delete idea: %w", err)
	}
	if affected, _ := res.RowsAffected(); affected > 0 {
		s.emitMutation()
	}
	return nil
}

func (s *SQLiteProvider) CreateMemory(m *models.Memory) error {
	if m == nil || m.ID == "" {
		return fmt.Errorf("memory and ID cannot be empty")
	}
	if m.UpdatedAtUTC == 0 {
		m.UpdatedAtUTC = time.Now().UTC().Unix()
	}
	_, err := s.db.Exec(
		"INSERT INTO memories (id, title, description, memory_date, is_important, updated_at_utc, deleted_at_utc) VALUES (?, ?, ?, ?, ?, ?, ?)",
		m.ID, m.Title, m.Description, m.Date, m.IsImportant, m.UpdatedAtUTC, m.DeletedAtUTC,
	)
	if err != nil {
		return fmt.Errorf("create memory: %w", err)
	}
	_, _ = s.db.Exec("DELETE FROM tombstones WHERE id = ?", m.ID)
	s.emitMutation()
	return nil
}

func (s *SQLiteProvider) GetAllMemories() ([]*models.Memory, error) {
	rows, err := s.db.Query("SELECT id, title, description, memory_date, is_important, COALESCE(updated_at_utc, 0), COALESCE(deleted_at_utc, 0) FROM memories WHERE COALESCE(deleted_at_utc, 0) = 0 ORDER BY strftime('%Y', memory_date) DESC, strftime('%m', memory_date) DESC")
	if err != nil {
		return nil, fmt.Errorf("query memories: %w", err)
	}
	defer rows.Close()

	var memories []*models.Memory
	for rows.Next() {
		m := &models.Memory{}
		var desc sql.NullString
		var d sql.NullTime
		if err := rows.Scan(&m.ID, &m.Title, &desc, &d, &m.IsImportant, &m.UpdatedAtUTC, &m.DeletedAtUTC); err != nil {
			return nil, fmt.Errorf("scan memory: %w", err)
		}
		m.Description = desc.String
		if d.Valid {
			m.Date = d.Time
		}
		memories = append(memories, m)
	}
	return memories, rows.Err()
}

func (s *SQLiteProvider) GetMemoryByID(id string) (*models.Memory, error) {
	row := s.db.QueryRow("SELECT id, title, description, memory_date, is_important, COALESCE(updated_at_utc, 0), COALESCE(deleted_at_utc, 0) FROM memories WHERE id = ? AND COALESCE(deleted_at_utc, 0) = 0", id)
	m := &models.Memory{}
	var desc sql.NullString
	var d sql.NullTime
	if err := row.Scan(&m.ID, &m.Title, &desc, &d, &m.IsImportant, &m.UpdatedAtUTC, &m.DeletedAtUTC); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("get memory %s: %w", id, err)
	}
	m.Description = desc.String
	if d.Valid {
		m.Date = d.Time
	}
	metaData, _ := s.GetMetaDataForParent(m.ID, "Memory")
	m.MetaData = metaData
	return m, nil
}

func (s *SQLiteProvider) UpdateMemory(m *models.Memory) error {
	if m == nil || m.ID == "" {
		return fmt.Errorf("memory cannot be nil")
	}
	m.UpdatedAtUTC = time.Now().UTC().Unix()
	_, err := s.db.Exec(
		"UPDATE memories SET title=?, description=?, memory_date=?, is_important=?, updated_at_utc=? WHERE id=?",
		m.Title, m.Description, m.Date, m.IsImportant, m.UpdatedAtUTC, m.ID,
	)
	if err != nil {
		return fmt.Errorf("update memory: %w", err)
	}
	s.emitMutation()
	return nil
}

func (s *SQLiteProvider) DeleteMemory(id string) error {
	if id == "" {
		return nil
	}
	res, err := s.db.Exec("DELETE FROM memories WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("delete memory: %w", err)
	}
	if affected, _ := res.RowsAffected(); affected > 0 {
		s.emitMutation()
	}
	return nil
}

func (s *SQLiteProvider) CreateMetaData(m *models.MetaData) error {
	if err := ValidateMetaData(m); err != nil {
		return err
	}
	if m.UpdatedAtUTC == 0 {
		m.UpdatedAtUTC = time.Now().UTC().Unix()
	}
	_, err := s.db.Exec(
		"INSERT INTO metaData (id, parent_id, parent_type, level, title, description, updated_at_utc, deleted_at_utc) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
		m.ID, m.ParentID, m.ParentType, m.Level, m.Title, m.Description, m.UpdatedAtUTC, m.DeletedAtUTC,
	)
	if err != nil {
		return fmt.Errorf("create metadata: %w", err)
	}
	_, _ = s.db.Exec("DELETE FROM tombstones WHERE id = ?", m.ID)
	s.emitMutation()
	return nil
}

func (s *SQLiteProvider) GetMetaDataForParent(parentID, parentType string) ([]*models.MetaData, error) {
	rows, err := s.db.Query(
		"SELECT id, parent_id, parent_type, level, title, description, COALESCE(updated_at_utc, 0), COALESCE(deleted_at_utc, 0) FROM metaData WHERE parent_id = ? AND parent_type = ? AND COALESCE(deleted_at_utc, 0) = 0 ORDER BY created_at ASC",
		parentID, parentType,
	)
	if err != nil {
		return nil, fmt.Errorf("query metadata: %w", err)
	}

	var metaDataList []*models.MetaData
	for rows.Next() {
		m := &models.MetaData{}
		var desc sql.NullString
		if err := rows.Scan(&m.ID, &m.ParentID, &m.ParentType, &m.Level, &m.Title, &desc, &m.UpdatedAtUTC, &m.DeletedAtUTC); err != nil {
			rows.Close()
			return nil, fmt.Errorf("scan metadata: %w", err)
		}
		m.Description = desc.String
		metaDataList = append(metaDataList, m)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()

	// Execute nested queries only AFTER primary rows cursor is closed (single-writer deadlock guard)
	for _, m := range metaDataList {
		attRows, err := s.db.Query("SELECT file_path, is_photo FROM attachments WHERE metadata_id = ?", m.ID)
		if err == nil {
			for attRows.Next() {
				var path string
				var isPhoto bool
				if err := attRows.Scan(&path, &isPhoto); err == nil {
					if isPhoto {
						m.PhotoPaths = append(m.PhotoPaths, path)
					} else {
						m.FilePaths = append(m.FilePaths, path)
					}
				}
			}
			attRows.Close()
		}

		if m.Level < 6 {
			subMetaData, err := s.GetMetaDataForParent(m.ID, "MetaData")
			if err != nil {
				return nil, err
			}
			m.SubMetaData = subMetaData
		}
	}
	return metaDataList, nil
}

func (s *SQLiteProvider) GetMetaDataByID(id string) (*models.MetaData, error) {
	row := s.db.QueryRow("SELECT id, parent_id, parent_type, level, title, description, COALESCE(updated_at_utc, 0), COALESCE(deleted_at_utc, 0) FROM metaData WHERE id = ? AND COALESCE(deleted_at_utc, 0) = 0", id)
	m := &models.MetaData{}
	var desc sql.NullString
	if err := row.Scan(&m.ID, &m.ParentID, &m.ParentType, &m.Level, &m.Title, &desc, &m.UpdatedAtUTC, &m.DeletedAtUTC); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("get metadata %s: %w", id, err)
	}
	m.Description = desc.String
	return m, nil
}

func (s *SQLiteProvider) UpdateMetaData(m *models.MetaData) error {
	if m == nil || m.ID == "" {
		return fmt.Errorf("metadata cannot be nil")
	}
	m.UpdatedAtUTC = time.Now().UTC().Unix()
	_, err := s.db.Exec(
		"UPDATE metaData SET title = ?, description = ?, updated_at_utc = ? WHERE id = ?",
		m.Title, m.Description, m.UpdatedAtUTC, m.ID,
	)
	if err != nil {
		return fmt.Errorf("update metadata: %w", err)
	}
	s.emitMutation()
	return nil
}

func (s *SQLiteProvider) DeleteMetaData(id string) error {
	if id == "" {
		return nil
	}
	res, err := s.db.Exec("DELETE FROM metaData WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("delete metadata: %w", err)
	}
	if affected, _ := res.RowsAffected(); affected > 0 {
		s.emitMutation()
	}
	return nil
}

func (s *SQLiteProvider) AddAttachment(metadataID, path string, isPhoto bool, attachID string) error {
	_, err := s.db.Exec("INSERT INTO attachments (id, metadata_id, file_path, is_photo) VALUES (?, ?, ?, ?)",
		attachID, metadataID, path, isPhoto)
	if err != nil {
		return fmt.Errorf("add attachment: %w", err)
	}
	_, _ = s.db.Exec("UPDATE metaData SET updated_at_utc = ? WHERE id = ?", time.Now().UTC().Unix(), metadataID)
	s.emitMutation()
	return nil
}

func (s *SQLiteProvider) CreateInterLink(link *models.InterLink) error {
	if link == nil || link.ID == "" {
		return fmt.Errorf("interlink and ID cannot be empty")
	}
	if link.UpdatedAtUTC == 0 {
		link.UpdatedAtUTC = time.Now().UTC().Unix()
	}
	_, err := s.db.Exec(
		"INSERT INTO interlinks (id, source_id, source_type, target_id, target_type, name, updated_at_utc, deleted_at_utc) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
		link.ID, link.SourceID, link.SourceType, link.TargetID, link.TargetType, link.Name, link.UpdatedAtUTC, link.DeletedAtUTC,
	)
	if err != nil {
		return fmt.Errorf("create interlink: %w", err)
	}
	_, _ = s.db.Exec("DELETE FROM tombstones WHERE id = ?", link.ID)
	s.emitMutation()
	return nil
}

func (s *SQLiteProvider) GetInterLinksForSource(sourceID string) ([]*models.InterLink, error) {
	rows, err := s.db.Query(
		"SELECT id, source_id, source_type, target_id, target_type, name, COALESCE(updated_at_utc, 0), COALESCE(deleted_at_utc, 0) FROM interlinks WHERE (source_id = ? OR target_id = ?) AND COALESCE(deleted_at_utc, 0) = 0",
		sourceID, sourceID,
	)
	if err != nil {
		return nil, fmt.Errorf("query interlinks for source: %w", err)
	}

	var links []*models.InterLink
	for rows.Next() {
		l := &models.InterLink{}
		var name sql.NullString
		if err := rows.Scan(&l.ID, &l.SourceID, &l.SourceType, &l.TargetID, &l.TargetType, &name, &l.UpdatedAtUTC, &l.DeletedAtUTC); err != nil {
			rows.Close()
			return nil, fmt.Errorf("scan interlink: %w", err)
		}
		l.Name = name.String
		links = append(links, l)
	}
	rows.Close()

	for _, l := range links {
		metaData, _ := s.GetMetaDataForParent(l.ID, "InterLink")
		if len(metaData) > 0 {
			l.LinkMetaData = metaData[0]
		}
	}
	return links, nil
}

func (s *SQLiteProvider) GetAllInterLinks() ([]*models.InterLink, error) {
	rows, err := s.db.Query("SELECT id, source_id, source_type, target_id, target_type, name, COALESCE(updated_at_utc, 0), COALESCE(deleted_at_utc, 0) FROM interlinks WHERE COALESCE(deleted_at_utc, 0) = 0 ORDER BY created_at DESC")
	if err != nil {
		return nil, fmt.Errorf("query all interlinks: %w", err)
	}

	var links []*models.InterLink
	for rows.Next() {
		l := &models.InterLink{}
		var name sql.NullString
		if err := rows.Scan(&l.ID, &l.SourceID, &l.SourceType, &l.TargetID, &l.TargetType, &name, &l.UpdatedAtUTC, &l.DeletedAtUTC); err != nil {
			rows.Close()
			return nil, fmt.Errorf("scan interlink: %w", err)
		}
		l.Name = name.String
		links = append(links, l)
	}
	rows.Close()

	for _, l := range links {
		metaData, _ := s.GetMetaDataForParent(l.ID, "InterLink")
		if len(metaData) > 0 {
			l.LinkMetaData = metaData[0]
		}
	}
	return links, nil
}

func (s *SQLiteProvider) DeleteInterLink(id string) error {
	if id == "" {
		return nil
	}
	res, err := s.db.Exec("DELETE FROM interlinks WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("delete interlink: %w", err)
	}
	if affected, _ := res.RowsAffected(); affected > 0 {
		s.emitMutation()
	}
	return nil
}

func (s *SQLiteProvider) ExportSyncState() (*models.CloudSyncState, error) {
	ideas, err := s.GetAllIdeas()
	if err != nil {
		return nil, err
	}
	for _, i := range ideas {
		metaData, _ := s.GetMetaDataForParent(i.ID, "Idea")
		i.MetaData = metaData
	}

	memories, err := s.GetAllMemories()
	if err != nil {
		return nil, err
	}
	for _, m := range memories {
		metaData, _ := s.GetMetaDataForParent(m.ID, "Memory")
		m.MetaData = metaData
	}

	links, err := s.GetAllInterLinks()
	if err != nil {
		return nil, err
	}

	tombstones, err := s.GetTombstones()
	if err != nil {
		return nil, err
	}

	return &models.CloudSyncState{
		SchemaVersion: 3,
		LastSyncUTC:   time.Now().UTC().Unix(),
		Ideas:         ideas,
		Memories:      memories,
		InterLinks:    links,
		Tombstones:    tombstones,
	}, nil
}

func (s *SQLiteProvider) GetTombstones() ([]*models.Tombstone, error) {
	rows, err := s.db.Query("SELECT id, entity_type, deleted_at_utc FROM tombstones")
	if err != nil {
		return nil, fmt.Errorf("query tombstones: %w", err)
	}
	defer rows.Close()

	var list []*models.Tombstone
	for rows.Next() {
		ts := &models.Tombstone{}
		if err := rows.Scan(&ts.ID, &ts.EntityType, &ts.DeletedAtUTC); err != nil {
			return nil, fmt.Errorf("scan tombstone: %w", err)
		}
		list = append(list, ts)
	}
	return list, rows.Err()
}

func (s *SQLiteProvider) ApplySyncState(state *models.CloudSyncState, replaceLocal bool) error {
	if state == nil {
		return nil
	}
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin sync state tx: %w", err)
	}

	if replaceLocal {
		for _, stmt := range []string{
			"DELETE FROM attachments",
			"DELETE FROM metaData",
			"DELETE FROM interlinks",
			"DELETE FROM ideas",
			"DELETE FROM memories",
			"DELETE FROM tombstones",
		} {
			if _, err := tx.Exec(stmt); err != nil {
				_ = tx.Rollback()
				return fmt.Errorf("clear table during replace: %w", err)
			}
		}
	}

	for _, idea := range state.Ideas {
		if idea == nil || idea.ID == "" {
			continue
		}
		if _, err := tx.Exec(
			`INSERT INTO ideas (id, title, description, icon_path, is_important, updated_at_utc, deleted_at_utc)
			 VALUES (?, ?, ?, ?, ?, ?, ?)
			 ON CONFLICT(id) DO UPDATE SET
			   title=excluded.title, description=excluded.description, icon_path=excluded.icon_path,
			   is_important=excluded.is_important, updated_at_utc=excluded.updated_at_utc, deleted_at_utc=excluded.deleted_at_utc`,
			idea.ID, idea.Title, idea.Description, idea.IconPath, idea.IsImportant, idea.UpdatedAtUTC, idea.DeletedAtUTC,
		); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("upsert synced idea: %w", err)
		}
		if err := upsertMetaTreeTx(tx, idea.MetaData, idea.ID, "Idea"); err != nil {
			_ = tx.Rollback()
			return err
		}
	}

	for _, mem := range state.Memories {
		if mem == nil || mem.ID == "" {
			continue
		}
		if _, err := tx.Exec(
			`INSERT INTO memories (id, title, description, memory_date, is_important, updated_at_utc, deleted_at_utc)
			 VALUES (?, ?, ?, ?, ?, ?, ?)
			 ON CONFLICT(id) DO UPDATE SET
			   title=excluded.title, description=excluded.description, memory_date=excluded.memory_date,
			   is_important=excluded.is_important, updated_at_utc=excluded.updated_at_utc, deleted_at_utc=excluded.deleted_at_utc`,
			mem.ID, mem.Title, mem.Description, mem.Date, mem.IsImportant, mem.UpdatedAtUTC, mem.DeletedAtUTC,
		); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("upsert synced memory: %w", err)
		}
		if err := upsertMetaTreeTx(tx, mem.MetaData, mem.ID, "Memory"); err != nil {
			_ = tx.Rollback()
			return err
		}
	}

	for _, link := range state.InterLinks {
		if link == nil || link.ID == "" {
			continue
		}
		if _, err := tx.Exec(
			`INSERT INTO interlinks (id, source_id, source_type, target_id, target_type, name, updated_at_utc, deleted_at_utc)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?)
			 ON CONFLICT(id) DO UPDATE SET
			   source_id=excluded.source_id, source_type=excluded.source_type,
			   target_id=excluded.target_id, target_type=excluded.target_type,
			   name=excluded.name, updated_at_utc=excluded.updated_at_utc, deleted_at_utc=excluded.deleted_at_utc`,
			link.ID, link.SourceID, link.SourceType, link.TargetID, link.TargetType, link.Name, link.UpdatedAtUTC, link.DeletedAtUTC,
		); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("upsert synced interlink: %w", err)
		}
		if link.LinkMetaData != nil {
			if err := upsertMetaTreeTx(tx, []*models.MetaData{link.LinkMetaData}, link.ID, "InterLink"); err != nil {
				_ = tx.Rollback()
				return err
			}
		}
	}

	// Enforce tombstones
	for _, ts := range state.Tombstones {
		if ts == nil || ts.ID == "" {
			continue
		}
		switch ts.EntityType {
		case "Idea":
			_, _ = tx.Exec("DELETE FROM ideas WHERE id = ?", ts.ID)
		case "Memory":
			_, _ = tx.Exec("DELETE FROM memories WHERE id = ?", ts.ID)
		case "InterLink":
			_, _ = tx.Exec("DELETE FROM interlinks WHERE id = ?", ts.ID)
		case "MetaData":
			_, _ = tx.Exec("DELETE FROM metaData WHERE id = ?", ts.ID)
		}
		if _, err := tx.Exec(
			"INSERT OR REPLACE INTO tombstones (id, entity_type, deleted_at_utc) VALUES (?, ?, ?)",
			ts.ID, ts.EntityType, ts.DeletedAtUTC,
		); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("persist synced tombstone: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit sync state tx: %w", err)
	}
	return nil
}

func upsertMetaTreeTx(tx *sql.Tx, list []*models.MetaData, parentID, parentType string) error {
	for _, m := range list {
		if m == nil || m.ID == "" || m.Level < 1 || m.Level > 6 {
			continue
		}
		m.ParentID = parentID
		m.ParentType = parentType
		if _, err := tx.Exec(
			`INSERT INTO metaData (id, parent_id, parent_type, level, title, description, updated_at_utc, deleted_at_utc)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?)
			 ON CONFLICT(id) DO UPDATE SET
			   parent_id=excluded.parent_id, parent_type=excluded.parent_type, level=excluded.level,
			   title=excluded.title, description=excluded.description, updated_at_utc=excluded.updated_at_utc, deleted_at_utc=excluded.deleted_at_utc`,
			m.ID, m.ParentID, m.ParentType, m.Level, m.Title, m.Description, m.UpdatedAtUTC, m.DeletedAtUTC,
		); err != nil {
			return fmt.Errorf("upsert synced metadata: %w", err)
		}

		_, _ = tx.Exec("DELETE FROM attachments WHERE metadata_id = ?", m.ID)
		for _, p := range m.PhotoPaths {
			_, _ = tx.Exec("INSERT INTO attachments (id, metadata_id, file_path, is_photo) VALUES (?, ?, ?, ?)",
				models.NewID(), m.ID, p, true)
		}
		for _, f := range m.FilePaths {
			_, _ = tx.Exec("INSERT INTO attachments (id, metadata_id, file_path, is_photo) VALUES (?, ?, ?, ?)",
				models.NewID(), m.ID, f, false)
		}

		if len(m.SubMetaData) > 0 && m.Level < 6 {
			if err := upsertMetaTreeTx(tx, m.SubMetaData, m.ID, "MetaData"); err != nil {
				return err
			}
		}
	}
	return nil
}
