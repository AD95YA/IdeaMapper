package ui

import (
	_ "idea_app/internal/locale"

	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"

	"idea_app/internal/apperr"
	"idea_app/internal/diaglog"
)

// ShowAppError logs an error using structured apperr classification and displays a clean user-facing dialog.
func ShowAppError(w fyne.Window, op string, err error) {
	if err == nil {
		return
	}
	ae := apperr.Classify(op, err)
	diaglog.Error("ui", "operation error",
		"op", ae.Op,
		"kind", ae.Kind.String(),
		"status", ae.StatusCode,
		"retryable", ae.Retryable,
		"err", ae.Error(),
	)
	if w != nil {
		dialog.ShowError(fmt.Errorf("%s", ae.UserMessage()), w)
	}
}

// SafeAction executes a UI action callback protected by panic recovery and error logging.
func SafeAction(w fyne.Window, op string, fn func()) {
	diaglog.RunSafely("ui", op, fn, func(pe *apperr.AppError) {
		if w != nil {
			dialog.ShowError(fmt.Errorf("%s", pe.UserMessage()), w)
		}
	})
}
