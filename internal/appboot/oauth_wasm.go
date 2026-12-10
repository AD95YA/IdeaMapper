//go:build js && wasm

package appboot

import (
	"context"
	"time"

	"fyne.io/fyne/v2"

	"idea_app/internal/auth"
	"idea_app/ui"
)

func checkWebOAuthCallback(a fyne.App, w fyne.Window) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	auth.HandleWebCallbackOnBoot(ctx, a.Preferences(), func(sess *auth.Session) {
		defer cancel()
		if sess == nil {
			return
		}
		fyne.Do(func() {
			ui.GetNavManager(w).UpdateAccountBadge(sess.Email)
			if ui.OnPostSignInSync != nil {
				ui.OnPostSignInSync(a, w)
			}
		})
	})
}
