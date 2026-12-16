package ui

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"idea_app/db"
)

func collectWidgetTexts(obj fyne.CanvasObject, out *[]string) {
	if obj == nil {
		return
	}
	switch v := obj.(type) {
	case *widget.Button:
		*out = append(*out, v.Text)
	case *widget.Label:
		*out = append(*out, v.Text)
	case *widget.Entry:
		*out = append(*out, v.PlaceHolder, v.Text)
	case *widget.Card:
		*out = append(*out, v.Title, v.Subtitle)
		collectWidgetTexts(v.Content, out)
	case *widget.Accordion:
		for _, item := range v.Items {
			*out = append(*out, item.Title)
			collectWidgetTexts(item.Detail, out)
		}
	case *container.Scroll:
		collectWidgetTexts(v.Content, out)
	case *fyne.Container:
		for _, child := range v.Objects {
			collectWidgetTexts(child, out)
		}
	}
}

func TestBuildSettings_OfflineOnlyLocalSQLiteAndJSON(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	w := test.NewWindow(nil)
	defer w.Close()

	if err := db.Initialize(t.TempDir()); err != nil {
		t.Fatalf("db.Initialize failed: %v", err)
	}
	defer db.Close()

	settingsView := BuildSettings(a, w)
	var texts []string
	collectWidgetTexts(settingsView, &texts)
	joined := strings.Join(texts, "\n")

	required := []string{
		"Settings & Local Backups",
		"Backup Now (JSON + SQLite)",
		"Export JSON Backup",
		"Import JSON Backup",
		"Future Enhancements (Currently Disabled)",
	}
	for _, want := range required {
		if !strings.Contains(joined, want) {
			t.Fatalf("expected Settings view to contain %q, got:\n%s", want, joined)
		}
	}

	forbidden := []string{
		"Enter your Google Gemini API Key",
		"Sign in to Sync Across Devices",
		"Sync to Google Drive Now",
		"Google Cloud OAuth 2.0 Client ID",
		"Save Key",
	}
	for _, bad := range forbidden {
		if strings.Contains(joined, bad) {
			t.Fatalf("expected disabled feature %q to be absent from Settings view", bad)
		}
	}
}
