package appboot

import (
	_ "idea_app/internal/locale"

	"log"
	"os"
	"path/filepath"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/dialog"

	"idea_app/api"
	"idea_app/db"
	"idea_app/internal/apperr"
	"idea_app/internal/diaglog"
	"idea_app/internal/storage"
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
	defer diaglog.RecoverPanic("boot", "appboot.Run", nil)

	a := app.NewWithID("com.antigravity.ideamemoryapp")
	w := a.NewWindow("Mendu: IdeaMapper")
	w.SetMaster()

	w.SetCloseIntercept(func() {
		diaglog.Info("boot", "window close requested -> closing window and quitting")
		w.Close()
		a.Quit()
	})
	w.SetOnClosed(func() {
		diaglog.Info("boot", "main window closed cleanly")
	})

	storageDir := resolveStorageDir(a, target)
	_ = diaglog.Initialize(storageDir)
	defer diaglog.Default().Close()

	diaglog.Info("boot", "starting Mendu: IdeaMapper", "version", models.AppVersion, "target", string(target), "storageDir", storageDir)

	if err := db.Initialize(storageDir); err != nil {
		diaglog.Error("boot", "database init failed", "err", err)
		dialog.ShowError(err, w)
		log.Fatalf("Database Init Error: %v", err)
	}
	defer db.Close()
	diaglog.Info("boot", "storage initialized successfully")

	// Start daily rolling JSON + SQLite backup scheduler on native platforms
	api.StartDailyBackupScheduler(a, storageDir)

	nav := ui.GetNavManager(w)
	// Offline-first local mode: Google Sign-In, cloud backups/sync, and AI features are disabled.
	nav.UpdateAccountBadge("")
	nav.UpdateSyncBadge(models.SyncStatusOffline, "⚪ Local")
	diaglog.Info("boot", "starting in 100% offline local mode (Google sign-in, cloud backups & AI disabled)")

	runManualBackup := func() {
		if storage.IsWebRuntime() {
			dialog.ShowInformation("Saved Locally", "Browser session storage (localStorage + IndexedDB) is active. Use Settings -> Export JSON Backup to download a snapshot.", w)
			return
		}
		diaglog.GoSafely("backup", "boot.ManualBackup", func() {
			res, err := api.RunDailyBackup(storageDir)
			if err != nil {
				diaglog.Error("backup", "manual backup failed", "err", err)
				fyne.Do(func() { ui.ShowAppError(w, "backup.Manual", err) })
				return
			}
			nowStr := time.Now().UTC().Format(time.RFC3339)
			a.Preferences().SetString(api.PrefLastDailyBackupUTC, nowStr)
			diaglog.Info("backup", "manual snapshot saved", "date", res.Date)
			fyne.Do(func() {
				dialog.ShowInformation("Backup Complete", "Local JSON & SQLite snapshot saved for "+res.Date, w)
			})
		}, func(pe *apperr.AppError) {
			fyne.Do(func() { ui.ShowAppError(w, "backup.Manual", pe) })
		})
	}

	ui.OnManualSyncPressed = func(_ fyne.App, _ fyne.Window) {
		runManualBackup()
	}
	nav.SetOnSaveOrSync(runManualBackup)
	nav.SetOnQuit(func() {
		diaglog.Info("boot", "Ctrl+Q / Exit invoked -> closing window and quitting")
		w.Close()
		a.Quit()
	})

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

	diaglog.Info("boot", "entering Fyne ShowAndRun loop")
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
