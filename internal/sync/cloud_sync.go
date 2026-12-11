package sync

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"fyne.io/fyne/v2"

	"idea_app/db"
	"idea_app/internal/auth"
	"idea_app/internal/diaglog"
	"idea_app/models"
)

const (
	CloudStateFileName  = "ideamapper_cloud_state.json"
	DefaultDebounceWait = 2 * time.Second
)

// MergeStrategy controls guest-to-account initial reconciliation.
type MergeStrategy uint8

const (
	StrategyMerge MergeStrategy = iota
	StrategyKeepCloud
	StrategyKeepLocal
)

// DriveTransport abstracts Google Drive AppData file storage across Native SDK and WASM REST.
type DriveTransport interface {
	DownloadState(ctx context.Context, accessToken string) (state *models.CloudSyncState, fileID string, err error)
	UploadState(ctx context.Context, accessToken, existingFileID string, state *models.CloudSyncState) (newFileID string, err error)
}

// SyncManager orchestrates bidirectional cloud sync, debounced mutation triggers, and offline fallback.
type SyncManager struct {
	mu            sync.Mutex
	prefs         fyne.Preferences
	transport     DriveTransport
	lastStatus    models.SyncStatus
	debounceTimer *time.Timer
	onStatus      func(models.SyncStatus, string)
	onDataChanged func()
	isSyncing     bool
	cachedFileID  string
}

// NewDefaultTransport returns the active platform's Google Drive appDataFolder transport.
func NewDefaultTransport() DriveTransport {
	return newPlatformDriveTransport()
}

// NewSyncManager constructs a bidirectional cloud synchronization manager.
func NewSyncManager(prefs fyne.Preferences, transport DriveTransport) *SyncManager {
	if transport == nil {
		transport = newPlatformDriveTransport()
	}
	return &SyncManager{
		prefs:      prefs,
		transport:  transport,
		lastStatus: models.SyncStatusOffline,
	}
}

// SetStatusCallback subscribes a UI listener for sync indicator updates.
func (sm *SyncManager) SetStatusCallback(fn func(models.SyncStatus, string)) {
	sm.mu.Lock()
	sm.onStatus = fn
	sm.mu.Unlock()
}

// SetOnDataChanged registers a callback fired when remote changes modify local storage.
func (sm *SyncManager) SetOnDataChanged(fn func()) {
	sm.mu.Lock()
	sm.onDataChanged = fn
	sm.mu.Unlock()
}

func (sm *SyncManager) notifyStatus(status models.SyncStatus, label string) {
	sm.mu.Lock()
	sm.lastStatus = status
	cb := sm.onStatus
	sm.mu.Unlock()
	if cb != nil {
		cb(status, label)
	}
}

// ScheduleDebouncedSync debounces local graph edits (2s) and triggers non-blocking cloud sync if signed in.
func (sm *SyncManager) ScheduleDebouncedSync() {
	if _, signedIn := auth.LoadSession(sm.prefs); !signedIn {
		sm.notifyStatus(models.SyncStatusOffline, "")
		return
	}

	sm.mu.Lock()
	if sm.debounceTimer != nil {
		sm.debounceTimer.Stop()
	}
	sm.debounceTimer = time.AfterFunc(DefaultDebounceWait, func() {
		defer diaglog.RecoverPanic("sync", "cloud_sync.DebouncedSync", nil)
		_, _ = sm.SyncNow(context.Background())
	})
	sm.mu.Unlock()
}

// CheckRemoteState downloads the remote cloud snapshot (if any) for pre-merge inspection.
func (sm *SyncManager) CheckRemoteState(ctx context.Context) (*models.CloudSyncState, string, error) {
	cfg := auth.ResolveConfig(sm.prefs)
	sess, err := auth.EnsureValidToken(ctx, sm.prefs, cfg)
	if err != nil {
		return nil, "", err
	}
	return sm.transport.DownloadState(ctx, sess.AccessToken)
}

// SyncNow runs an immediate bidirectional Last-Write-Wins merge & upload cycle.
func (sm *SyncManager) SyncNow(ctx context.Context) (*models.CloudSyncState, error) {
	return sm.ResolveAndSync(ctx, StrategyMerge)
}

// ResolveAndSync reconciles local and cloud snapshots according to the requested MergeStrategy.
func (sm *SyncManager) ResolveAndSync(ctx context.Context, strategy MergeStrategy) (*models.CloudSyncState, error) {
	sm.mu.Lock()
	if sm.isSyncing {
		sm.mu.Unlock()
		return nil, fmt.Errorf("sync already in progress")
	}
	sm.isSyncing = true
	fileID := sm.cachedFileID
	sm.mu.Unlock()

	defer func() {
		sm.mu.Lock()
		sm.isSyncing = false
		sm.mu.Unlock()
	}()

	cfg := auth.ResolveConfig(sm.prefs)
	sess, err := auth.EnsureValidToken(ctx, sm.prefs, cfg)
	if err != nil {
		diaglog.Warn("sync", "falling back to offline local mode", "reason", err)
		if _, hasSess := auth.LoadSession(sm.prefs); !hasSess {
			sm.notifyStatus(models.SyncStatusOffline, "⚪ Local")
		} else {
			sm.notifyStatus(models.SyncStatusError, "⚠ Auth Retry")
		}
		return nil, err
	}

	sm.notifyStatus(models.SyncStatusSyncing, "🔄 Syncing…")

	localState, err := db.ExportSyncState()
	if err != nil {
		sm.notifyStatus(models.SyncStatusError, "⚠ Retry")
		return nil, fmt.Errorf("export local state: %w", err)
	}

	remoteState, remoteFileID, err := sm.transport.DownloadState(ctx, sess.AccessToken)
	if err != nil {
		diaglog.Error("sync", "cloud download failed", "err", err)
		sm.notifyStatus(models.SyncStatusError, "⚠ Retry")
		return nil, err
	}
	if remoteFileID != "" {
		fileID = remoteFileID
	}

	var targetState *models.CloudSyncState
	switch strategy {
	case StrategyKeepCloud:
		if remoteState != nil {
			targetState = remoteState
		} else {
			targetState = localState
		}
	case StrategyKeepLocal:
		targetState = localState
	default:
		targetState = MergeCloudStates(localState, remoteState)
	}

	// Persist merged/cloud state locally before pushing back to Drive
	replaceLocal := (strategy == StrategyKeepCloud) || (remoteState != nil)
	if err := db.ApplySyncState(targetState, replaceLocal); err != nil {
		sm.notifyStatus(models.SyncStatusError, "⚠ Retry")
		return nil, fmt.Errorf("apply local merged state: %w", err)
	}

	newFileID, err := sm.transport.UploadState(ctx, sess.AccessToken, fileID, targetState)
	if err != nil {
		diaglog.Error("sync", "cloud upload failed", "err", err)
		sm.notifyStatus(models.SyncStatusError, "⚠ Retry")
		return nil, err
	}

	sm.mu.Lock()
	if newFileID != "" {
		sm.cachedFileID = newFileID
	}
	cb := sm.onDataChanged
	sm.mu.Unlock()

	sm.notifyStatus(models.SyncStatusSynced, "☁ Synced")
	if cb != nil && strategy != StrategyKeepLocal && remoteState != nil {
		cb()
	}
	return targetState, nil
}

// MarshalSyncState encodes CloudSyncState cleanly for storage or network transfer.
func MarshalSyncState(state *models.CloudSyncState) ([]byte, error) {
	return json.MarshalIndent(state, "", "  ")
}
