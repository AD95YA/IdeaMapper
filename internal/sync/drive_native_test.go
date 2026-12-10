//go:build !(js && wasm)

package sync

import (
	"context"
	"encoding/json"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"fyne.io/fyne/v2/test"

	"idea_app/db"
	"idea_app/internal/auth"
	"idea_app/models"
)

func TestSyncManager_EndToEndMockDriveAndTokenFallback(t *testing.T) {
	app := test.NewApp()
	prefs := app.Preferences()
	auth.ClearSession(prefs)

	if err := db.Initialize(":memory:"); err != nil {
		t.Fatalf("db.Initialize failed: %v", err)
	}
	defer db.Close()

	// Seed local guest idea
	localIdea := &models.Idea{
		ID:           "local-idea-1",
		Title:        "Guest Offline Thought",
		UpdatedAtUTC: time.Now().UTC().Unix(),
	}
	if err := db.CreateIdea(localIdea); err != nil {
		t.Fatalf("CreateIdea failed: %v", err)
	}

	// Simulate existing cloud backup stored in Google Drive appDataFolder
	remoteState := &models.CloudSyncState{
		SchemaVersion: 3,
		Ideas: []*models.Idea{
			{ID: "cloud-idea-1", Title: "Desktop Remote Thought", UpdatedAtUTC: time.Now().UTC().Unix()},
		},
	}
	var uploadedPayload []byte
	var rejectNext int32

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if atomic.LoadInt32(&rejectNext) == 1 {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":{"code":401,"message":"Invalid Credentials"}}`))
			return
		}
		path := r.URL.Path
		switch {
		case r.Method == http.MethodGet && strings.HasSuffix(path, "/files"):
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"files": []map[string]string{
					{"id": "drive-file-99", "name": CloudStateFileName},
				},
			})
		case r.Method == http.MethodGet && strings.HasSuffix(path, "/files/drive-file-99"):
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(remoteState)
		case (r.Method == http.MethodPatch || r.Method == http.MethodPost) && strings.Contains(path, "/files/drive-file-99"):
			_, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
			if err == nil && params["boundary"] != "" {
				mr := multipart.NewReader(r.Body, params["boundary"])
				for {
					part, pErr := mr.NextPart()
					if pErr != nil {
						break
					}
					b, _ := io.ReadAll(part)
					if strings.Contains(string(b), `"ideas"`) {
						uploadedPayload = b
					}
				}
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]string{"id": "drive-file-99"})
		default:
			t.Logf("unhandled mock drive request: %s %s", r.Method, path)
			w.WriteHeader(http.StatusNotFound)
		}
	})

	srv := httptest.NewServer(mux)
	defer srv.Close()

	// 1. Offline guest call fails cleanly without touching local data
	transport := &NativeDriveTransport{Endpoint: srv.URL}
	sm := NewSyncManager(prefs, transport)
	if _, err := sm.SyncNow(context.Background()); err == nil {
		t.Fatalf("expected error when calling SyncNow while signed out")
	}

	// 2. Sign in and sync -> merges local-idea-1 and cloud-idea-1 and PATCHes Drive
	auth.SaveSession(prefs, &auth.Session{
		Email:       "tester@example.com",
		AccessToken: "valid-token",
		ExpiryUTC:   time.Now().UTC().Unix() + 3600,
	})
	merged, err := sm.SyncNow(context.Background())
	if err != nil {
		t.Fatalf("SyncNow failed: %v", err)
	}
	if len(merged.Ideas) != 2 {
		t.Fatalf("expected 2 merged ideas (local + cloud), got %d", len(merged.Ideas))
	}
	if len(uploadedPayload) == 0 {
		t.Fatalf("expected Drive upload multipart payload")
	}

	allLocal, _ := db.GetAllIdeas()
	if len(allLocal) != 2 {
		t.Fatalf("expected local SQLite DB updated with merged 2 ideas, got %d", len(allLocal))
	}

	// 3. Simulate expired/401 network failure -> keeps local SQLite data untouched
	atomic.StoreInt32(&rejectNext, 1)
	if _, err := sm.SyncNow(context.Background()); err == nil {
		t.Fatalf("expected error on 401 drive response")
	}
	stillHere, _ := db.GetAllIdeas()
	if len(stillHere) != 2 {
		t.Fatalf("expected zero data loss when cloud sync errors")
	}

	// 4. Test Guest-to-Account StrategyKeepCloud and StrategyKeepLocal
	atomic.StoreInt32(&rejectNext, 0)
	_ = db.CreateIdea(&models.Idea{ID: "local-only-2", Title: "Local Only", UpdatedAtUTC: time.Now().UTC().Unix()})

	// KeepCloud replaces local ideas with remoteState (1 idea: cloud-idea-1)
	if _, err := sm.ResolveAndSync(context.Background(), StrategyKeepCloud); err != nil {
		t.Fatalf("StrategyKeepCloud failed: %v", err)
	}
	afterKeepCloud, _ := db.GetAllIdeas()
	if len(afterKeepCloud) != 1 || afterKeepCloud[0].ID != "cloud-idea-1" {
		t.Fatalf("expected KeepCloud to replace local with cloud-idea-1, got %+v", afterKeepCloud)
	}

	// KeepLocal pushes local state directly
	_ = db.CreateIdea(&models.Idea{ID: "pushed-local-3", Title: "Keep Local Winner", UpdatedAtUTC: time.Now().UTC().Unix()})
	resLocal, err := sm.ResolveAndSync(context.Background(), StrategyKeepLocal)
	if err != nil || len(resLocal.Ideas) != 2 {
		t.Fatalf("expected StrategyKeepLocal to preserve & push 2 local ideas, got %+v (err=%v)", resLocal, err)
	}
}
