package appboot

import (
	"context"
	"log"
	"os"
	"path/filepath"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/dialog"

	"idea_app/api"
	"idea_app/db"
	"idea_app/internal/auth"
	"idea_app/internal/diaglog"
	"idea_app/internal/storage"
	synceng "idea_app/internal/sync"
	"idea_app/models"
	"idea_app/ui"
)

// Target represents the active launch target for responsive defaults.
type Target string

const (
	TargetMobile  Target = "mobile"
	TargetDesktop Target = "desktop"
	TargetWeb     Target = "web"
)

// Run bootstraps Mendu: IdeaMapper identically across Android, Desktop, and WebAssembly.
func Run(target Target) {
	a := app.NewWithID("com.antigravity.ideamemoryapp")
	w := a.NewWindow("Mendu: IdeaMapper")

	storageDir := resolveStorageDir(a, target)
	_ = diaglog.Initialize(storageDir)
	defer diaglog.Default().Close()

	diaglog.Info("boot", "starting IdeaMapper V3", "target", string(target))

	if err := db.Initialize(storageDir); err != nil {
		diaglog.Error("boot", "database init failed", "err", err)
		dialog.ShowError(err, w)
		log.Fatalf("Database Init Error: %v", err)
	}
	defer db.Close()

	// Start daily rolling JSON + SQLite backup scheduler on native platforms
	api.StartDailyBackupScheduler(a, storageDir)

	nav := ui.GetNavManager(w)
	if user, signedIn := api.GetSignedInUser(a.Preferences()); signedIn {
		nav.UpdateAccountBadge(user.Email)
	}

	// Wire bidirectional cloud sync + debounced session persistence
	syncMgr := synceng.NewSyncManager(a.Preferences(), nil)
	syncMgr.SetStatusCallback(func(status models.SyncStatus, label string) {
		fyne.Do(func() {
			nav.UpdateSyncBadge(status, label)
		})
	})
	syncMgr.SetOnDataChanged(func() {
		fyne.Do(func() {
			w.SetContent(ui.BuildMainTabs(a, w))
		})
	})
	db.RegisterMutationHook(syncMgr.ScheduleDebouncedSync)

	ui.OnPostSignInSync = func(appRef fyne.App, win fyne.Window) {
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			remoteState, _, err := syncMgr.CheckRemoteState(ctx)
			if err != nil {
				diaglog.Warn("sync", "initial cloud check failed after sign-in", "err", err)
				return
			}
			localState, _ := db.ExportSyncState()
			localCount := synceng.CountTopics(localState)
			remoteCount := synceng.CountTopics(remoteState)

			if remoteState != nil && remoteCount > 0 && localCount > 0 {
				fyne.Do(func() {
					ui.ShowGuestMergeModal(win, localCount, remoteCount, func(choice ui.MergeResolutionChoice) {
						strategy := synceng.StrategyMerge
						if choice == ui.MergeChoiceKeepCloud {
							strategy = synceng.StrategyKeepCloud
						} else if choice == ui.MergeChoiceKeepLocal {
							strategy = synceng.StrategyKeepLocal
						}
						go func() {
							syncCtx, syncCancel := context.WithTimeout(context.Background(), 25*time.Second)
							defer syncCancel()
							_, _ = syncMgr.ResolveAndSync(syncCtx, strategy)
						}()
					})
				})
				return
			}

			_, _ = syncMgr.ResolveAndSync(ctx, synceng.StrategyMerge)
		}()
	}

	runManualSync := func() {
		if _, signedIn := auth.LoadSession(a.Preferences()); !signedIn {
			if storage.IsWebRuntime() {
				dialog.ShowInformation("Saved Locally", "Browser session storage (localStorage + IndexedDB) is active. Sign in under Settings to enable cloud sync.", w)
				return
			}
			go func() {
				res, err := api.RunDailyBackup(storageDir)
				if err != nil {
					diaglog.Error("backup", "manual backup failed", "err", err)
					fyne.Do(func() { dialog.ShowError(err, w) })
					return
				}
				nowStr := time.Now().UTC().Format(time.RFC3339)
				a.Preferences().SetString(api.PrefLastDailyBackupUTC, nowStr)
				fyne.Do(func() {
					dialog.ShowInformation("Backup Complete", "Local JSON & SQLite snapshot saved for "+res.Date, w)
				})
			}()
			return
		}

		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
			defer cancel()
			_, err := syncMgr.SyncNow(ctx)
			if err != nil {
				fyne.Do(func() { dialog.ShowError(err, w) })
			}
		}()
	}

	ui.OnManualSyncPressed = func(_ fyne.App, _ fyne.Window) {
		runManualSync()
	}
	nav.SetOnSaveOrSync(runManualSync)

	w.SetContent(ui.BuildMainTabs(a, w))

	switch target {
	case TargetDesktop, TargetWeb:
		w.Resize(fyne.NewSize(960, 720))
	default:
		w.Resize(fyne.NewSize(400, 700))
	}

	ui.CheckAndShowFirstLaunch(a, w, func() {
		w.SetContent(ui.BuildMainTabs(a, w))
	})

	checkWebOAuthCallback(a, w)

	// Background cloud sync on launch if user previously opted in
	if _, signedIn := auth.LoadSession(a.Preferences()); signedIn {
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
			defer cancel()
			_, _ = syncMgr.SyncNow(ctx)
		}()
	}

	w.ShowAndRun()
}

func resolveStorageDir(a fyne.App, target Target) string {
	if target == TargetWeb || storage.IsWebRuntime() {
		return "wasm://localStorage"
	}
	storageDir := a.Storage().RootURI().Path()
	if storageDir == "" {
		userDir, _ := os.UserHomeDir()
		storageDir = filepath.Join(userDir, ".idea_app")
		_ = os.MkdirAll(storageDir, 0755)
	}
	return storageDir
}
