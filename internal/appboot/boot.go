package appboot

import (
	"log"
	"os"
	"path/filepath"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/dialog"

	"idea_app/api"
	"idea_app/db"
	"idea_app/internal/diaglog"
	"idea_app/internal/storage"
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

	nav.SetOnSaveOrSync(func() {
		if storage.IsWebRuntime() {
			dialog.ShowInformation("Saved Locally", "Browser session storage (localStorage + IndexedDB) is up to date.", w)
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
				dialog.ShowInformation("Backup Complete", "Snapshot saved for "+res.Date, w)
			})
		}()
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
