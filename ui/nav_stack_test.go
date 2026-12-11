package ui

import (
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"idea_app/models"
)

func TestNavigationManager_StackOperations(t *testing.T) {
	test.NewApp()
	nm := ResetNavManagerForTest(nil)

	if nm.CanPop() {
		t.Fatalf("expected CanPop() to be false on empty stack")
	}
	if nm.Depth() != 0 {
		t.Fatalf("expected Depth() 0, got %d", nm.Depth())
	}

	// Underflow protection: Pop on empty stack should return false
	if nm.Pop() {
		t.Fatalf("expected Pop() on empty stack to return false")
	}

	// Push level 1
	backCalled1 := false
	nm.Push(NavEntry{
		Title:       "Idea 1",
		Breadcrumbs: []string{"💡 Ideas", "Idea 1"},
		View:        widget.NewLabel("Idea 1 Content"),
		OnBack:      func() { backCalled1 = true },
	})

	if !nm.CanPop() {
		t.Fatalf("expected CanPop() to be true after Push")
	}
	if nm.Depth() != 1 {
		t.Fatalf("expected Depth() 1, got %d", nm.Depth())
	}

	// Push sub-level 2
	backCalled2 := false
	nm.Push(NavEntry{
		Title:       "Sub-Thought 1",
		Breadcrumbs: []string{"💡 Ideas", "Idea 1", "Sub-Thought 1"},
		View:        widget.NewLabel("Sub-Thought 1 Content"),
		OnBack:      func() { backCalled2 = true },
	})
	if nm.Depth() != 2 {
		t.Fatalf("expected Depth() 2, got %d", nm.Depth())
	}

	// Push sub-level 3 (deep hierarchy)
	backCalled3 := false
	nm.Push(NavEntry{
		Title:       "Sub-Thought 2",
		Breadcrumbs: []string{"💡 Ideas", "Idea 1", "Sub-Thought 1", "Sub-Thought 2"},
		View:        widget.NewLabel("Sub-Thought 2 Content"),
		OnBack:      func() { backCalled3 = true },
	})
	if nm.Depth() != 3 {
		t.Fatalf("expected Depth() 3, got %d", nm.Depth())
	}

	// Pop level 3
	if !nm.Pop() {
		t.Fatalf("expected Pop() to return true")
	}
	if !backCalled3 {
		t.Fatalf("expected OnBack for level 3 to be called")
	}
	if nm.Depth() != 2 {
		t.Fatalf("expected Depth() 2 after 1 pop, got %d", nm.Depth())
	}

	// ResetToRoot
	nm.ResetToRoot()
	if nm.Depth() != 0 {
		t.Fatalf("expected Depth() 0 after ResetToRoot, got %d", nm.Depth())
	}
	if !backCalled2 || !backCalled1 {
		t.Fatalf("expected OnBack for all remaining levels to be called during ResetToRoot")
	}
	if nm.CanPop() {
		t.Fatalf("expected CanPop() to be false after ResetToRoot")
	}
}

func TestNavigationManager_PopToLevel(t *testing.T) {
	nm := ResetNavManagerForTest(nil)

	// Push 4 levels
	for i := 1; i <= 4; i++ {
		nm.Push(NavEntry{
			Title:       "Level",
			Breadcrumbs: []string{"Root", "L1", "L2", "L3"},
			View:        widget.NewLabel("Content"),
		})
	}
	if nm.Depth() != 4 {
		t.Fatalf("expected depth 4, got %d", nm.Depth())
	}

	// PopToLevel 2
	nm.PopToLevel(2)
	if nm.Depth() != 2 {
		t.Fatalf("expected depth 2, got %d", nm.Depth())
	}

	// Out-of-bounds PopToLevel should be safe no-op
	nm.PopToLevel(10)
	if nm.Depth() != 2 {
		t.Fatalf("expected depth to remain 2, got %d", nm.Depth())
	}
}

func TestNavigationManager_DesktopWebShortcutsAndHeaderBadges(t *testing.T) {
	test.NewApp()
	nm := ResetNavManagerForTest(nil)

	selectedTab := -1
	nm.SetOnTabSelected(func(idx int) {
		selectedTab = idx
	})
	syncTriggered := 0
	nm.SetOnSaveOrSync(func() {
		syncTriggered++
	})

	// Push 2 nested entries and verify Esc, Alt+Left & Alt+Home
	nm.Push(NavEntry{Title: "L1", View: widget.NewLabel("L1")})
	nm.Push(NavEntry{Title: "L2", View: widget.NewLabel("L2")})
	nm.Push(NavEntry{Title: "L3", View: widget.NewLabel("L3")})
	if !nm.HandleShortcut(false, false, fyne.KeyEscape) || nm.Depth() != 2 {
		t.Fatalf("expected Esc to pop to depth 2, got %d", nm.Depth())
	}
	if !nm.HandleShortcut(false, true, fyne.KeyLeft) || nm.Depth() != 1 {
		t.Fatalf("expected Alt+Left to pop to depth 1, got %d", nm.Depth())
	}
	if !nm.HandleShortcut(false, true, fyne.KeyHome) || nm.Depth() != 0 {
		t.Fatalf("expected Alt+Home to reset to root depth 0, got %d", nm.Depth())
	}

	// Verify Ctrl+1..4 tab selection shortcuts
	if !nm.HandleShortcut(true, false, fyne.Key3) || selectedTab != 2 {
		t.Fatalf("expected Ctrl+3 to select tab 2 (Mind Map), got %d", selectedTab)
	}
	if !nm.HandleShortcut(true, false, fyne.Key4) || selectedTab != 3 {
		t.Fatalf("expected Ctrl+4 to select tab 3 (Settings), got %d", selectedTab)
	}

	// Verify Ctrl+S triggers registered sync/save callback
	if !nm.HandleShortcut(true, false, fyne.KeyS) || syncTriggered != 1 {
		t.Fatalf("expected Ctrl+S to invoke OnSaveOrSync once, got %d", syncTriggered)
	}

	// Verify Ctrl+Q triggers registered quit callback
	quitTriggered := 0
	nm.SetOnQuit(func() {
		quitTriggered++
	})
	if !nm.HandleShortcut(true, false, fyne.KeyQ) || quitTriggered != 1 {
		t.Fatalf("expected Ctrl+Q to invoke OnQuit once, got %d", quitTriggered)
	}

	// Verify header badge updates
	nm.UpdateSyncBadge(models.SyncStatusSynced, "")
	if nm.SyncBadgeText() != "☁ Synced" {
		t.Fatalf("unexpected sync badge text: %q", nm.SyncBadgeText())
	}
	nm.UpdateAccountBadge("aditya@example.com")
	if nm.AccountBadgeText() != "👤 aditya" {
		t.Fatalf("unexpected account badge text: %q", nm.AccountBadgeText())
	}
	nm.UpdateAccountBadge("")
	if nm.AccountBadgeText() != "👤 Guest" {
		t.Fatalf("expected Guest badge when signed out, got %q", nm.AccountBadgeText())
	}
}

func TestNavigationManager_NoDeadlockOnReentrantOnBack(t *testing.T) {
	test.NewApp()
	nm := ResetNavManagerForTest(nil)

	reentrantCalls := 0
	nm.SetRootView(widget.NewLabel("Root Tabs"))

	// Push an entry whose OnBack callback re-enters NavigationManager
	// (the exact pattern triggered by ShowIdeaDetail + BuildMainTabs on Back/Home).
	nm.Push(NavEntry{
		Title:       "Welcome",
		Breadcrumbs: []string{"💡 Ideas", "Welcome"},
		View:        widget.NewLabel("Detail"),
		OnBack: func() {
			reentrantCalls++
			nm.SetOnTabSelected(func(int) {})
			nm.SetRootView(widget.NewLabel("Refreshed Root Tabs"))
		},
	})

	done := make(chan bool, 1)
	go func() {
		nm.Pop()
		done <- true
	}()

	select {
	case <-done:
	case <-time.After(1 * time.Second):
		t.Fatalf("DEADLOCK: Pop() hung when OnBack called back into NavigationManager")
	}

	if reentrantCalls != 1 || nm.Depth() != 0 {
		t.Fatalf("expected 1 re-entrant callback and depth 0, got calls=%d depth=%d", reentrantCalls, nm.Depth())
	}

	// Verify ResetToRoot also avoids deadlock with multi-level re-entrant callbacks
	nm.Push(NavEntry{
		Title: "Level 1",
		View:  widget.NewLabel("L1"),
		OnBack: func() {
			nm.SetRootView(widget.NewLabel("Root Again"))
		},
	})
	nm.Push(NavEntry{
		Title: "Level 2",
		View:  widget.NewLabel("L2"),
		OnBack: func() {
			_ = nm.Depth()
		},
	})

	resetDone := make(chan bool, 1)
	go func() {
		nm.ResetToRoot()
		resetDone <- true
	}()

	select {
	case <-resetDone:
	case <-time.After(1 * time.Second):
		t.Fatalf("DEADLOCK: ResetToRoot() hung on re-entrant OnBack callbacks")
	}
	if nm.Depth() != 0 {
		t.Fatalf("expected depth 0 after ResetToRoot, got %d", nm.Depth())
	}
}
