//go:build js && wasm

package appboot

import (
	"fyne.io/fyne/v2"

	"idea_app/internal/diaglog"
)

func checkWebOAuthCallback(_ fyne.App, _ fyne.Window) {
	// Google Sign-In and cloud sync are disabled in the current offline-first release.
	diaglog.Info("auth", "web OAuth callback skipped: Google sign-in disabled")
}
