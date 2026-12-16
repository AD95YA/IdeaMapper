package ui

import (
	"fmt"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"idea_app/db"
	"idea_app/internal/diaglog"
	"idea_app/models"
)

// ShowIdeaDetail renders the complete detail view for an Idea
func ShowIdeaDetail(a fyne.App, w fyne.Window, ideaID string, onBack func()) {
	nav := GetNavManager(w)
	isFirstRender := true

	var renderView func()

	renderView = func() {
		diaglog.Info("ui", "rendering ShowIdeaDetail", "ideaID", ideaID, "firstRender", isFirstRender)
		idea, err := db.GetIdeaByID(ideaID)
		if err != nil || idea == nil {
			ShowAppError(w, "idea_detail.Load", fmt.Errorf("idea %s not found: %w", ideaID, err))
			if !isFirstRender {
				nav.Pop()
			} else if onBack != nil {
				onBack()
			}
			return
		}

		// Top Bar (uses persistent NavigationManager header for Back/Home)
		var starIcon fyne.Resource
		starText := "Regular"
		if idea.IsImportant {
			starIcon = theme.ConfirmIcon()
			starText = "★ Important"
		} else {
			starIcon = theme.CancelIcon()
			starText = "☆ Normal"
		}

		importantBtn := widget.NewButtonWithIcon(starText, starIcon, func() {
			SafeAction(w, "idea_detail.ToggleImportant", func() {
				idea.IsImportant = !idea.IsImportant
				if err := db.UpdateIdea(idea); err != nil {
					ShowAppError(w, "idea_detail.UpdateIdea", err)
					return
				}
				renderView()
			})
		})

		editBtn := widget.NewButtonWithIcon("Edit", theme.DocumentCreateIcon(), func() {
			SafeAction(w, "idea_detail.EditModal", func() {
				showEditIdeaModal(w, idea, renderView)
			})
		})

		deleteBtn := widget.NewButtonWithIcon("Delete", theme.DeleteIcon(), func() {
			dialog.ShowConfirm("Delete Idea", "Are you sure you want to delete '"+idea.Title+"'? All sub-thoughts will also be deleted.", func(ok bool) {
				if ok {
					SafeAction(w, "idea_detail.Delete", func() {
						if err := db.DeleteIdea(idea.ID); err != nil {
							ShowAppError(w, "idea_detail.Delete", err)
							return
						}
						diaglog.Info("ui", "deleted idea from detail view", "ideaID", idea.ID)
						nav.Pop()
					})
				}
			}, w)
		})

		actionsBox := container.NewHBox(importantBtn, editBtn, deleteBtn)
		topBar := container.NewBorder(nil, nil, nil, actionsBox, widget.NewLabelWithStyle(idea.Title, fyne.TextAlignLeading, fyne.TextStyle{Bold: true}))

		// Body Content
		body := container.NewVBox()

		// Title & Description card
		descText := idea.Description
		if descText == "" {
			descText = "(No description provided)"
		}
		descCard := widget.NewCard("Description", "", widget.NewLabel(descText))
		body.Add(descCard)
		body.Add(widget.NewSeparator())

		// InterLinks Section
		linksSection := BuildInterLinksSection(a, w, idea.ID, "Idea", renderView, func(targetType string, targetID string) {
			if targetType == "Idea" {
				ShowIdeaDetail(a, w, targetID, renderView)
			} else {
				ShowMemoryDetail(a, w, targetID, renderView)
			}
		})
		body.Add(linksSection)
		body.Add(widget.NewSeparator())

		// MetaData Hierarchical Tree
		metaDataSection := BuildMetaDataTree(w, idea.ID, "Idea", renderView)
		body.Add(metaDataSection)

		scroll := container.NewVScroll(body)
		mainLayout := container.NewBorder(topBar, nil, nil, nil, scroll)

		if isFirstRender {
			isFirstRender = false
			nav.Push(NavEntry{
				Title:       idea.Title,
				Breadcrumbs: []string{idea.Title},
				View:        mainLayout,
				OnBack:      onBack,
			})
		} else {
			nav.UpdateCurrentView(mainLayout)
		}
	}

	renderView()
}

func showEditIdeaModal(w fyne.Window, idea *models.Idea, onSaved func()) {
	titleEntry := widget.NewEntry()
	titleEntry.SetText(idea.Title)

	descEntry := widget.NewMultiLineEntry()
	descEntry.SetText(idea.Description)

	iconEntry := widget.NewEntry()
	iconEntry.SetText(idea.IconPath)
	iconEntry.SetPlaceHolder("Optional icon identifier or path")

	form := widget.NewForm(
		widget.NewFormItem("Title", titleEntry),
		widget.NewFormItem("Description", descEntry),
		widget.NewFormItem("Icon Path", iconEntry),
	)

	d := dialog.NewCustomConfirm("Edit Idea", "Save", "Cancel", form, func(save bool) {
		if save && strings.TrimSpace(titleEntry.Text) != "" {
			idea.Title = strings.TrimSpace(titleEntry.Text)
			idea.Description = strings.TrimSpace(descEntry.Text)
			idea.IconPath = strings.TrimSpace(iconEntry.Text)
			if err := db.UpdateIdea(idea); err != nil {
				dialog.ShowError(err, w)
				return
			}
			onSaved()
		}
	}, w)
	d.Resize(fyne.NewSize(380, 280))
	d.Show()
}
