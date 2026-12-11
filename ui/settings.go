package ui

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"idea_app/ai"
	"idea_app/api"
	"idea_app/db"
	"idea_app/internal/apperr"
	"idea_app/internal/auth"
	"idea_app/internal/diaglog"
	"idea_app/internal/storage"
	"idea_app/models"
)

// Cloud sync UI hooks wired during app boot (Milestone 3).
var (
	OnPostSignInSync    func(a fyne.App, w fyne.Window)
	OnManualSyncPressed func(a fyne.App, w fyne.Window)
)

// BuildSettings renders the Settings and Backup management screen
func BuildSettings(a fyne.App, w fyne.Window) fyne.CanvasObject {
	vbox := container.NewVBox()

	// Title
	vbox.Add(widget.NewLabelWithStyle("Settings & Cloud Backup", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}))
	vbox.Add(widget.NewSeparator())

	// 1. Gemini AI Configuration Card
	currentKey := a.Preferences().StringWithFallback("gemini_api_key", os.Getenv("GEMINI_API_KEY"))
	apiKeyEntry := widget.NewPasswordEntry()
	apiKeyEntry.SetText(currentKey)
	apiKeyEntry.SetPlaceHolder("Enter your Google Gemini API Key")

	keyStatusLabel := widget.NewLabel("")

	saveKeyBtn := widget.NewButtonWithIcon("Save Key", theme.DocumentSaveIcon(), func() {
		newKey := strings.TrimSpace(apiKeyEntry.Text)
		a.Preferences().SetString("gemini_api_key", newKey)
		keyStatusLabel.SetText("API Key saved successfully!")
	})

	testKeyBtn := widget.NewButtonWithIcon("Test Connection", theme.HelpIcon(), func() {
		key := strings.TrimSpace(apiKeyEntry.Text)
		if key == "" {
			dialog.ShowError(fmt.Errorf("please enter an API key first"), w)
			return
		}
		keyStatusLabel.SetText("Testing Gemini API connection...")
		diaglog.Info("ui", "settings: testing Gemini API connection")
		diaglog.GoSafely("ai", "settings.TestGemini", func() {
			resp, err := ai.GenerateIdeasWithKey("Respond with exactly one word: Success", key)
			fyne.Do(func() {
				if err != nil {
					ae := apperr.Classify("gemini.test", err)
					diaglog.Error("ai", "Gemini API test failed", "err", ae.Error())
					keyStatusLabel.SetText("Connection failed: " + ae.UserMessage())
					dialog.ShowError(fmt.Errorf("%s", ae.UserMessage()), w)
				} else {
					diaglog.Info("ai", "Gemini API test succeeded")
					keyStatusLabel.SetText("Connected! Response: " + strings.TrimSpace(resp))
					dialog.ShowInformation("Gemini Connected", "Success! AI sub-thought generation is ready.", w)
				}
			})
		}, func(pe *apperr.AppError) {
			fyne.Do(func() { ShowAppError(w, "settings.TestGemini", pe) })
		})
	})

	// Expandable Setup Guide
	guideBox := container.NewVBox(
		widget.NewLabelWithStyle("3 Steps to get your free Gemini Key:", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		widget.NewLabel("1. Open Google AI Studio (https://aistudio.google.com/)"),
		widget.NewLabel("2. Click 'Create API Key' (free tier provides generous quota)"),
		widget.NewLabel("3. Copy & paste your key above and tap 'Save Key'"),
	)
	guideCard := widget.NewAccordion(
		widget.NewAccordionItem("ℹ How to get a free Gemini API Key", guideBox),
	)

	// Read-only prompt preview & copy button
	exactPrompt := "Generate creative sub-thoughts or ideas for: <idea title>"
	promptEntry := widget.NewEntry()
	promptEntry.SetText(exactPrompt)
	promptEntry.Disable() // Read-only

	copyPromptBtn := widget.NewButtonWithIcon("Copy Prompt", theme.ContentCopyIcon(), func() {
		w.Clipboard().SetContent(exactPrompt)
		dialog.ShowInformation("Clipboard", "Prompt copied to clipboard!", w)
	})

	promptRow := container.NewBorder(nil, nil, widget.NewLabelWithStyle("Prompt Template:", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), copyPromptBtn, promptEntry)

	aiCard := widget.NewCard("Gemini AI Configuration", "Powers sub-thought and creative idea expansion", container.NewVBox(
		apiKeyEntry,
		container.NewHBox(saveKeyBtn, testKeyBtn),
		keyStatusLabel,
		guideCard,
		promptRow,
	))
	vbox.Add(aiCard)
	vbox.Add(widget.NewSeparator())

	// 2. Automated Daily Local & SQLite Backup Card (or Web Session Notice)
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

	// 4. Optional Account & Cross-Device Google Drive Sync Card
	cloudBox := container.NewVBox()
	cfg := auth.ResolveConfig(a.Preferences())

	clientIDEntry := widget.NewEntry()
	clientIDEntry.SetText(cfg.ClientID)
	clientIDEntry.SetPlaceHolder("Google Cloud OAuth 2.0 Client ID")

	clientSecretEntry := widget.NewPasswordEntry()
	clientSecretEntry.SetText(cfg.ClientSecret)
	clientSecretEntry.SetPlaceHolder("Optional Client Secret (Desktop OAuth)")

	oauthConfigAccordion := widget.NewAccordion(
		widget.NewAccordionItem("⚙ OAuth Client ID Configuration (Optional)", container.NewVBox(
			widget.NewLabel("Set your Google Cloud OAuth 2.0 Client ID (or IDEAMAPPER_GOOGLE_CLIENT_ID env var):"),
			clientIDEntry,
			clientSecretEntry,
			widget.NewButtonWithIcon("Save OAuth Client Config", theme.DocumentSaveIcon(), func() {
				auth.SaveClientConfig(a.Preferences(), clientIDEntry.Text, clientSecretEntry.Text)
				dialog.ShowInformation("OAuth Config Saved", "Client configuration saved locally.", w)
			}),
		)),
	)

	var refreshCloudSection func()
	refreshCloudSection = func() {
		cloudBox.Objects = nil
		nav := GetNavManager(w)

		user, signedIn := api.GetSignedInUser(a.Preferences())
		if signedIn {
			nav.UpdateAccountBadge(user.Email)
			userLabel := widget.NewLabelWithStyle(fmt.Sprintf("✔ Signed in as: %s (%s)", user.Name, user.Email), fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
			signOutBtn := widget.NewButtonWithIcon("Sign Out (Keep Local Data)", theme.CancelIcon(), func() {
				api.SignOut(a.Preferences())
				nav.UpdateAccountBadge("")
				nav.UpdateSyncBadge(models.SyncStatusOffline, "")
				refreshCloudSection()
				dialog.ShowInformation("Signed Out", "Switched back to Offline Guest Mode. All your local notes remain intact.", w)
			})
			cloudBox.Add(container.NewHBox(userLabel, layoutSpacer(), signOutBtn))
		} else {
			nav.UpdateAccountBadge("")
			guestHint := widget.NewLabel("Guest / Offline Mode active — zero account required. Sign in optionally to sync across Android, Desktop, and Web.")
			guestHint.Wrapping = fyne.TextWrapWord
			cloudBox.Add(guestHint)

			signInBtn := widget.NewButtonWithIcon("Sign in to Sync Across Devices", theme.AccountIcon(), func() {
				activeCfg := auth.ResolveConfig(a.Preferences())
				if strings.TrimSpace(activeCfg.ClientID) == "" {
					dialog.ShowInformation("OAuth Client ID Required",
						"Expand 'OAuth Client ID Configuration' below and enter your Google Cloud OAuth Client ID (see documents/02_SETUP_AND_INSTALLATION.md), or continue using Mendu: IdeaMapper 100% offline in Guest Mode.", w)
					return
				}

				var manualDlg dialog.Dialog
				_, expectedState, verifier, redirectURI, err := auth.LaunchOAuthFlow(a, activeCfg, func(sess *auth.Session, flowErr error) {
					fyne.Do(func() {
						if manualDlg != nil {
							manualDlg.Hide()
						}
						if flowErr != nil {
							dialog.ShowError(fmt.Errorf("google sign-in failed: %w", flowErr), w)
							return
						}
						auth.SaveSession(a.Preferences(), sess)
						refreshCloudSection()
						if OnPostSignInSync != nil {
							OnPostSignInSync(a, w)
						} else {
							dialog.ShowInformation("Sign-In Successful", "Signed in as "+sess.Email, w)
						}
					})
				})
				if err != nil {
					dialog.ShowError(err, w)
					return
				}

				if !storage.IsWebRuntime() {
					codeEntry := widget.NewEntry()
					codeEntry.SetPlaceHolder("Optional: paste redirect URL or code if browser didn't auto-return")
					manualDlg = dialog.NewCustomConfirm("Waiting for Google Sign-In...", "Complete Sign-In", "Cancel", container.NewVBox(
						widget.NewLabel("Your browser opened Google Sign-In. Desktop completes automatically via loopback; on Android paste the redirect code below:"),
						codeEntry,
					), func(ok bool) {
						if !ok || strings.TrimSpace(codeEntry.Text) == "" {
							return
						}
						code, pErr := auth.ParseCallbackInput(codeEntry.Text, expectedState)
						if pErr != nil {
							dialog.ShowError(pErr, w)
							return
						}
						go func() {
							sess, exErr := auth.ExchangeCodeForToken(context.Background(), activeCfg, code, verifier, redirectURI)
							fyne.Do(func() {
								if exErr != nil {
									dialog.ShowError(exErr, w)
									return
								}
								auth.SaveSession(a.Preferences(), sess)
								refreshCloudSection()
								if OnPostSignInSync != nil {
									OnPostSignInSync(a, w)
								}
							})
						}()
					}, w)
					manualDlg.Resize(fyne.NewSize(420, 220))
					manualDlg.Show()
				}
			})
			signInBtn.Importance = widget.HighImportance
			cloudBox.Add(signInBtn)
		}

		driveSyncBtn := widget.NewButtonWithIcon("Sync to Google Drive Now", theme.StorageIcon(), func() {
			if OnManualSyncPressed != nil {
				OnManualSyncPressed(a, w)
				return
			}
			dialog.ShowInformation("Cloud Sync Ready", "Sign in above to synchronize your encrypted local graph with Google Drive AppData.", w)
		})
		cloudBox.Add(driveSyncBtn)
		cloudBox.Add(oauthConfigAccordion)
		cloudBox.Refresh()
	}

	refreshCloudSection()

	driveCard := widget.NewCard("Account & Cross-Device Cloud Sync (Optional)", "Private Google Drive AppData sync across Android, Desktop & Web", cloudBox)
	vbox.Add(driveCard)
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
