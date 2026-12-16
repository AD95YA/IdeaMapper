package ui

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"idea_app/api"
	"idea_app/db"
	"idea_app/internal/apperr"
	"idea_app/internal/diaglog"
	"idea_app/internal/storage"
	"idea_app/models"
)

// Cloud sync UI hooks kept for future enhancement releases.
var (
	OnPostSignInSync    func(a fyne.App, w fyne.Window)
	OnManualSyncPressed func(a fyne.App, w fyne.Window)
)

// BuildSettings renders the Settings and Local Backup management screen.
func BuildSettings(a fyne.App, w fyne.Window) fyne.CanvasObject {
	vbox := container.NewVBox()

	// Title
	vbox.Add(widget.NewLabelWithStyle("Settings & Local Backups", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}))
	vbox.Add(widget.NewSeparator())

	// 1. Automated Daily Local & SQLite Backup Card (or Web Session Notice)
	storageDir := a.Storage().RootURI().Path()
	if storageDir == "" && !storage.IsWebRuntime() {
		userHome, _ := os.UserHomeDir()
		storageDir = filepath.Join(userHome, ".idea_app")
	}

	if storage.IsWebRuntime() {
		webBackupCard := widget.NewCard(
			"Web Session Persistence Active",
			"Automatic localStorage + IndexedDB browser recovery",
			widget.NewLabel("Every idea, memory, sub-thought, and link is persisted immediately in your browser so tab reloads never lose data."),
		)
		vbox.Add(webBackupCard)
		vbox.Add(widget.NewSeparator())
	} else {
		lastBackupTime := a.Preferences().String(api.PrefLastDailyBackupUTC)
		if lastBackupTime == "" {
			lastBackupTime = "No automated backup performed yet"
		}
		dailyStatusLabel := widget.NewLabel("Last Daily Backup: " + lastBackupTime)

		backupNowBtn := widget.NewButtonWithIcon("Backup Now (JSON + SQLite)", theme.DocumentSaveIcon(), func() {
			dailyStatusLabel.SetText("Running atomic backup...")
			diaglog.Info("ui", "settings: triggered manual daily backup")
			diaglog.GoSafely("api", "settings.BackupNow", func() {
				res, err := api.RunDailyBackup(storageDir)
				fyne.Do(func() {
					if err != nil {
						ShowAppError(w, "backup.RunDaily", err)
						dailyStatusLabel.SetText("Backup failed: " + err.Error())
					} else {
						nowStr := time.Now().UTC().Format(time.RFC3339)
						a.Preferences().SetString(api.PrefLastDailyBackupUTC, nowStr)
						msg := fmt.Sprintf("Backup successful for %s!\nPruned %d older backups.", res.Date, res.Pruned)
						dailyStatusLabel.SetText("Last Daily Backup: " + nowStr)
						diaglog.Info("api", "manual daily backup succeeded", "date", res.Date, "pruned", res.Pruned)
						dialog.ShowInformation("Backup Complete", msg, w)
					}
				})
			}, func(pe *apperr.AppError) {
				fyne.Do(func() { ShowAppError(w, "backup.RunDaily", pe) })
			})
		})

		dailyBackupCard := widget.NewCard(
			"Automated Daily Local & SQLite Backups",
			"Rolling 7-day retention of JSON and raw SQLite .db copies",
			container.NewVBox(
				widget.NewLabel("Automatically captures snapshots on launch and retains the last 7 daily archives."),
				container.NewHBox(backupNowBtn),
				dailyStatusLabel,
			),
		)
		vbox.Add(dailyBackupCard)
		vbox.Add(widget.NewSeparator())
	}

	// 3. Local JSON Backup & Restore Card
	backupStatusLabel := widget.NewLabel("")

	exportBtn := widget.NewButtonWithIcon("Export JSON Backup", theme.DownloadIcon(), func() {
		blob, err := api.GenerateBackupBlob()
		if err != nil {
			dialog.ShowError(err, w)
			return
		}

		if storage.TriggerWebDownload("ideamapper_backup.json", "application/json", blob) {
			backupStatusLabel.SetText("Browser download started: ideamapper_backup.json")
			dialog.ShowInformation("Export Started", "Your browser is downloading ideamapper_backup.json.", w)
			return
		}

		userHome, _ := os.UserHomeDir()
		defaultPath := filepath.Join(userHome, "ideamapper_backup.json")

		fd := dialog.NewFileSave(func(writer fyne.URIWriteCloser, err error) {
			if err == nil && writer != nil {
				_, writeErr := writer.Write(blob)
				writer.Close()
				if writeErr != nil {
					dialog.ShowError(writeErr, w)
				} else {
					backupStatusLabel.SetText("Backup exported to: " + writer.URI().Path())
					dialog.ShowInformation("Backup Complete", "Successfully exported backup file.", w)
				}
			}
		}, w)
		fd.SetFileName("ideamapper_backup.json")
		fd.Show()

		// Fallback notice
		backupStatusLabel.SetText("Default target: " + defaultPath)
	})

	importBtn := widget.NewButtonWithIcon("Import JSON Backup", theme.UploadIcon(), func() {
		if storage.TriggerWebUpload(func(data []byte, uploadErr error) {
			if uploadErr != nil {
				dialog.ShowError(uploadErr, w)
				return
			}
			ideasCount, memsCount, importErr := api.ImportBackupBlob(data)
			if importErr != nil {
				dialog.ShowError(importErr, w)
				return
			}
			msg := fmt.Sprintf("Imported %d Ideas and %d Memories successfully!", ideasCount, memsCount)
			backupStatusLabel.SetText(msg)
			dialog.ShowInformation("Import Complete", msg, w)
		}) {
			return
		}

		fd := dialog.NewFileOpen(func(reader fyne.URIReadCloser, err error) {
			if err == nil && reader != nil {
				data, readErr := io.ReadAll(reader)
				reader.Close()
				if readErr != nil {
					dialog.ShowError(readErr, w)
					return
				}
				ideasCount, memsCount, importErr := api.ImportBackupBlob(data)
				if importErr != nil {
					dialog.ShowError(importErr, w)
					return
				}
				msg := fmt.Sprintf("Imported %d Ideas and %d Memories successfully!", ideasCount, memsCount)
				backupStatusLabel.SetText(msg)
				dialog.ShowInformation("Import Complete", msg, w)
			}
		}, w)
		fd.Show()
	})

	backupCard := widget.NewCard("Local JSON Backup & Restore", "Export or restore all important ideas and memories", container.NewVBox(
		container.NewHBox(exportBtn, importBtn),
		backupStatusLabel,
	))
	vbox.Add(backupCard)
	vbox.Add(widget.NewSeparator())

	// 3. Disabled Online Features & Future Enhancements Notice
	futureNotice := widget.NewLabel(
		"This release operates 100% offline using local SQLite storage and local JSON backups/exports only.\n\n" +
			"The following capabilities are disabled for now and scheduled for future enhancement releases:\n" +
			"• Google Sign-In & Cloud Backups (cross-device synchronization)\n" +
			"• AI Assistant & AI API Key integration\n" +
			"• Database & Backup Encryption at rest\n" +
			"• App Lock / Security enhancements & Account Deletion controls",
	)
	futureNotice.Wrapping = fyne.TextWrapWord

	futureCard := widget.NewCard(
		"Future Enhancements (Currently Disabled)",
		"Google Sign-In, Cloud Sync, AI API Keys, Encryption & Account Controls",
		futureNotice,
	)
	vbox.Add(futureCard)
	vbox.Add(widget.NewSeparator())

	// 5. System Statistics
	ideas, _ := db.GetAllIdeas()
	memories, _ := db.GetAllMemories()
	links, _ := db.GetAllInterLinks()

	statsLabel := widget.NewLabel(fmt.Sprintf("Version: %s (Test Audience Release)\nTotal Ideas: %d   |   Total Memories: %d   |   Total InterLinks: %d",
		models.AppVersion, len(ideas), len(memories), len(links)))
	vbox.Add(widget.NewCard("System Statistics", "", statsLabel))
	vbox.Add(widget.NewSeparator())

	// 6. Diagnostic Logs & Recovery Inspector (Native rotating files + WASM memory ring buffer)
	logPreview := widget.NewMultiLineEntry()
	logPreview.SetMinRowsVisible(8)
	logPreview.SetText(diaglog.Default().RecentFormatted(80))
	logPreview.Disable()

	refreshLogsBtn := widget.NewButtonWithIcon("Refresh Logs", theme.ViewRefreshIcon(), func() {
		logPreview.SetText(diaglog.Default().RecentFormatted(80))
	})
	copyLogsBtn := widget.NewButtonWithIcon("Copy Debug Logs", theme.ContentCopyIcon(), func() {
		if w != nil && w.Clipboard() != nil {
			w.Clipboard().SetContent(diaglog.Default().RecentFormatted(256))
			dialog.ShowInformation("Debug Logs Copied", "Copied up to 256 recent diagnostic log entries to clipboard.", w)
		}
	})
	logPathNote := "Runtime ring buffer + browser Console"
	if storageDir != "" && !storage.IsWebRuntime() {
		logPathNote = "File log (capped <=512 KB): " + filepath.Join(storageDir, "logs", "ideamapper.log")
	}

	debugCard := widget.NewCard(
		"Diagnostic Logs & Error Recovery",
		logPathNote,
		container.NewVBox(
			container.NewHBox(refreshLogsBtn, copyLogsBtn),
			logPreview,
		),
	)
	vbox.Add(debugCard)

	if !storage.IsWebRuntime() {
		vbox.Add(widget.NewSeparator())
		exitBtn := widget.NewButtonWithIcon("Exit Mendu: IdeaMapper (Ctrl+Q)", theme.LogoutIcon(), func() {
			diaglog.Info("ui", "Exit button pressed in Settings")
			if w != nil {
				w.Close()
			}
			if a != nil {
				a.Quit()
			}
		})
		exitBtn.Importance = widget.DangerImportance
		vbox.Add(exitBtn)
	}

	return container.NewVScroll(vbox)
}
