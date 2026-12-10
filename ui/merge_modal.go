package ui

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// MergeResolutionChoice captures how the user resolves guest local nodes vs. existing cloud data.
type MergeResolutionChoice uint8

const (
	MergeChoiceMerge MergeResolutionChoice = iota
	MergeChoiceKeepCloud
	MergeChoiceKeepLocal
)

// ShowGuestMergeModal prompts a newly signed-in guest user when cloud data already exists in Google Drive.
func ShowGuestMergeModal(w fyne.Window, localCount, cloudCount int, onChoose func(MergeResolutionChoice)) {
	if w == nil {
		if onChoose != nil {
			onChoose(MergeChoiceMerge)
		}
		return
	}

	var d dialog.Dialog

	mergeBtn := widget.NewButtonWithIcon("Merge Local + Cloud Nodes", theme.ConfirmIcon(), func() {
		d.Hide()
		if onChoose != nil {
			onChoose(MergeChoiceMerge)
		}
	})
	mergeBtn.Importance = widget.HighImportance

	keepCloudBtn := widget.NewButtonWithIcon("Keep Cloud (Overwrite Local)", theme.DownloadIcon(), func() {
		d.Hide()
		if onChoose != nil {
			onChoose(MergeChoiceKeepCloud)
		}
	})

	keepLocalBtn := widget.NewButtonWithIcon("Keep Local (Push to Cloud)", theme.UploadIcon(), func() {
		d.Hide()
		if onChoose != nil {
			onChoose(MergeChoiceKeepLocal)
		}
	})

	summary := fmt.Sprintf(
		"Existing cloud backup detected (%d top-level topics) alongside your local guest workspace (%d topics).\n\n"+
			"Choose how to combine your knowledge graphs:",
		cloudCount, localCount,
	)

	content := container.NewVBox(
		widget.NewLabel(summary),
		widget.NewSeparator(),
		mergeBtn,
		keepCloudBtn,
		keepLocalBtn,
	)

	d = dialog.NewCustomWithoutButtons("Guest-to-Account Cloud Merge", content, w)
	d.Resize(fyne.NewSize(420, 260))
	d.Show()
}
