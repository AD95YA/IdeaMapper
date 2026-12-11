package ui

import (
	"strings"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"idea_app/internal/diaglog"
	"idea_app/models"
)

// NavEntry represents an entry in the navigation stack.
type NavEntry struct {
	View        fyne.CanvasObject
	OnBack      func()
	Breadcrumbs []string
	Title       string
}

// NavigationManager coordinates hierarchical view transitions, top bar breadcrumbs,
// desktop/web keyboard shortcuts, and header status badges.
type NavigationManager struct {
	mu               sync.Mutex
	window           fyne.Window
	rootView         fyne.CanvasObject
	contentContainer *fyne.Container
	headerContainer  *fyne.Container
	backBtn          *widget.Button
	homeBtn          *widget.Button
	syncBadge        *widget.Button
	accountBadge     *widget.Button
	breadcrumbBox    *fyne.Container
	breadcrumbScroll *container.Scroll
	stack            []NavEntry
	onTabSelected    func(int)
	onSaveOrSync     func()
	onQuit           func()
	activeRootCrumb  string
	shortcutsBound   bool
}

var (
	globalNavInstance *NavigationManager
	navOnce           sync.Once
)

// GetNavManager returns the active singleton NavigationManager.
func GetNavManager(w fyne.Window) *NavigationManager {
	navOnce.Do(func() {
		globalNavInstance = NewNavigationManager(w)
	})
	if w != nil && globalNavInstance.window == nil {
		globalNavInstance.window = w
		globalNavInstance.setupKeyInterception()
	}
	return globalNavInstance
}

// ResetNavManagerForTest allows unit tests to instantiate a fresh NavigationManager.
func ResetNavManagerForTest(w fyne.Window) *NavigationManager {
	globalNavInstance = NewNavigationManager(w)
	return globalNavInstance
}

// NewNavigationManager initializes a NavigationManager.
func NewNavigationManager(w fyne.Window) *NavigationManager {
	nm := &NavigationManager{
		window:          w,
		activeRootCrumb: "💡 Ideas",
	}

	nm.breadcrumbBox = container.NewHBox()
	nm.breadcrumbScroll = container.NewHScroll(nm.breadcrumbBox)

	nm.backBtn = widget.NewButtonWithIcon("", theme.NavigateBackIcon(), func() {
		SafeAction(nm.window, "nav.BackButton", func() {
			diaglog.Info("ui", "top header Back button clicked", "depth", nm.Depth())
			nm.Pop()
		})
	})
	nm.backBtn.Importance = widget.LowImportance

	nm.homeBtn = widget.NewButtonWithIcon("", theme.HomeIcon(), func() {
		SafeAction(nm.window, "nav.HomeButton", func() {
			diaglog.Info("ui", "top header Home button clicked", "depth", nm.Depth())
			nm.ResetToRoot()
		})
	})
	nm.homeBtn.Importance = widget.LowImportance

	nm.syncBadge = widget.NewButton("⚪ Local", func() {
		SafeAction(nm.window, "nav.SyncBadge", func() {
			diaglog.Info("ui", "header sync badge clicked")
			nm.TriggerSyncOrBackup()
		})
	})
	nm.syncBadge.Importance = widget.LowImportance

	nm.accountBadge = widget.NewButton("👤 Guest", func() {
		SafeAction(nm.window, "nav.AccountBadge", func() {
			diaglog.Info("ui", "header account badge clicked")
			nm.SwitchTab(3)
		})
	})
	nm.accountBadge.Importance = widget.LowImportance

	leftControls := container.NewHBox(nm.backBtn, nm.homeBtn, widget.NewSeparator())
	rightBadges := container.NewHBox(widget.NewSeparator(), nm.syncBadge, nm.accountBadge)

	nm.headerContainer = container.NewBorder(
		nil, nil,
		leftControls,
		rightBadges,
		nm.breadcrumbScroll,
	)

	nm.contentContainer = container.NewStack()
	nm.updateHeaderLocked()

	if w != nil {
		nm.setupKeyInterception()
	}

	return nm
}

func (nm *NavigationManager) setupKeyInterception() {
	if nm.window == nil || nm.window.Canvas() == nil {
		return
	}
	nm.mu.Lock()
	if nm.shortcutsBound {
		nm.mu.Unlock()
		return
	}
	nm.shortcutsBound = true
	nm.mu.Unlock()

	c := nm.window.Canvas()

	// Intercept Android hardware back / desktop Escape key
	c.SetOnTypedKey(func(k *fyne.KeyEvent) {
		if k != nil && k.Name == fyne.KeyEscape {
			SafeAction(nm.window, "nav.KeyEscape", func() {
				if nm.CanPop() {
					diaglog.Info("ui", "Escape / Hardware Back triggered Pop")
					nm.Pop()
				}
			})
		}
	})

	// Desktop & Web Keyboard Shortcuts
	c.AddShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyLeft, Modifier: fyne.KeyModifierAlt}, func(_ fyne.Shortcut) {
		SafeAction(nm.window, "nav.AltLeft", func() { nm.Pop() })
	})
	c.AddShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyHome, Modifier: fyne.KeyModifierAlt}, func(_ fyne.Shortcut) {
		SafeAction(nm.window, "nav.AltHome", func() { nm.ResetToRoot() })
	})
	c.AddShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyS, Modifier: fyne.KeyModifierControl}, func(_ fyne.Shortcut) {
		SafeAction(nm.window, "nav.CtrlS", func() { nm.TriggerSyncOrBackup() })
	})
	c.AddShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyQ, Modifier: fyne.KeyModifierControl}, func(_ fyne.Shortcut) {
		SafeAction(nm.window, "nav.CtrlQ", func() { nm.TriggerQuit() })
	})

	tabKeys := []fyne.KeyName{fyne.Key1, fyne.Key2, fyne.Key3, fyne.Key4}
	for idx, keyName := range tabKeys {
		tabIdx := idx
		c.AddShortcut(&desktop.CustomShortcut{KeyName: keyName, Modifier: fyne.KeyModifierControl}, func(_ fyne.Shortcut) {
			SafeAction(nm.window, "nav.CtrlTab", func() { nm.SwitchTab(tabIdx) })
		})
	}
	diaglog.Info("ui", "keyboard shortcuts bound successfully")
}

// HandleShortcut dispatches keyboard navigation/action commands deterministically.
func (nm *NavigationManager) HandleShortcut(ctrl, alt bool, key fyne.KeyName) bool {
	diaglog.Info("ui", "shortcut dispatched", "ctrl", ctrl, "alt", alt, "key", string(key))
	switch {
	case key == fyne.KeyEscape && !ctrl && !alt:
		return nm.Pop()
	case alt && key == fyne.KeyLeft:
		return nm.Pop()
	case alt && key == fyne.KeyHome:
		nm.ResetToRoot()
		return true
	case ctrl && key == fyne.Key1:
		nm.SwitchTab(0)
		return true
	case ctrl && key == fyne.Key2:
		nm.SwitchTab(1)
		return true
	case ctrl && key == fyne.Key3:
		nm.SwitchTab(2)
		return true
	case ctrl && key == fyne.Key4:
		nm.SwitchTab(3)
		return true
	case ctrl && key == fyne.KeyS:
		nm.TriggerSyncOrBackup()
		return true
	case ctrl && key == fyne.KeyQ:
		nm.TriggerQuit()
		return true
	default:
		return false
	}
}

// SwitchTab returns to root if drilled down and selects the requested root tab (0..3).
func (nm *NavigationManager) SwitchTab(tabIdx int) {
	if tabIdx < 0 || tabIdx > 3 {
		return
	}
	diaglog.Info("ui", "switching root tab", "tabIndex", tabIdx)
	if nm.CanPop() {
		nm.ResetToRoot()
	}
	nm.mu.Lock()
	cb := nm.onTabSelected
	nm.mu.Unlock()
	if cb != nil {
		cb(tabIdx)
	}
}

// SetRootView sets the base 4-tab container.
func (nm *NavigationManager) SetRootView(root fyne.CanvasObject) {
	nm.mu.Lock()
	nm.rootView = root
	atRoot := len(nm.stack) == 0
	if atRoot {
		nm.contentContainer.Objects = []fyne.CanvasObject{root}
	}
	nm.updateHeaderLocked()
	nm.mu.Unlock()

	if atRoot {
		nm.contentContainer.Refresh()
	}
}

// SetActiveRootCrumb updates breadcrumbs when user changes root tabs.
func (nm *NavigationManager) SetActiveRootCrumb(title string) {
	diaglog.Info("ui", "active root tab changed", "tab", title)
	nm.mu.Lock()
	nm.activeRootCrumb = title
	if len(nm.stack) == 0 {
		nm.updateHeaderLocked()
	}
	nm.mu.Unlock()
}

// SetOnTabSelected registers a callback for switching root tabs.
func (nm *NavigationManager) SetOnTabSelected(fn func(int)) {
	nm.mu.Lock()
	nm.onTabSelected = fn
	nm.mu.Unlock()
}

// SetOnSaveOrSync registers the handler invoked by Ctrl+S or tapping the header Sync pill.
func (nm *NavigationManager) SetOnSaveOrSync(fn func()) {
	nm.mu.Lock()
	nm.onSaveOrSync = fn
	nm.mu.Unlock()
}

// SetOnQuit registers the handler invoked by Ctrl+Q to gracefully close the app window.
func (nm *NavigationManager) SetOnQuit(fn func()) {
	nm.mu.Lock()
	nm.onQuit = fn
	nm.mu.Unlock()
}

// TriggerQuit invokes the registered quit callback (or closes the window directly).
func (nm *NavigationManager) TriggerQuit() {
	diaglog.Info("ui", "graceful app exit triggered")
	nm.mu.Lock()
	fn := nm.onQuit
	win := nm.window
	nm.mu.Unlock()
	if fn != nil {
		fn()
		return
	}
	if win != nil {
		win.Close()
	}
}

// TriggerSyncOrBackup runs the registered save/sync callback, or falls back to Settings.
func (nm *NavigationManager) TriggerSyncOrBackup() {
	nm.mu.Lock()
	fn := nm.onSaveOrSync
	nm.mu.Unlock()
	if fn != nil {
		fn()
		return
	}
	nm.SwitchTab(3)
}

// UpdateSyncBadge updates the top header sync status indicator.
func (nm *NavigationManager) UpdateSyncBadge(status models.SyncStatus, customLabel string) {
	text := customLabel
	if text == "" {
		switch status {
		case models.SyncStatusOffline:
			text = "⚪ Local"
		case models.SyncStatusSyncing:
			text = "🔄 Syncing…"
		case models.SyncStatusSynced:
			text = "☁ Synced"
		case models.SyncStatusError:
			text = "⚠ Retry"
		}
	}
	diaglog.Info("ui", "sync badge updated", "label", text)
	nm.mu.Lock()
	badge := nm.syncBadge
	nm.mu.Unlock()
	if badge != nil {
		badge.SetText(text)
	}
}

// UpdateAccountBadge updates the top header user badge ("Guest" or shortened account email).
func (nm *NavigationManager) UpdateAccountBadge(email string) {
	label := "👤 Guest"
	trimmed := strings.TrimSpace(email)
	if trimmed != "" {
		if at := strings.IndexByte(trimmed, '@'); at > 0 {
			short := trimmed[:at]
			if len(short) > 10 {
				short = short[:10] + "…"
			}
			label = "👤 " + short
		} else {
			label = "👤 " + trimmed
		}
	}
	diaglog.Info("ui", "account badge updated", "label", label)
	nm.mu.Lock()
	badge := nm.accountBadge
	nm.mu.Unlock()
	if badge != nil {
		badge.SetText(label)
	}
}

// SyncBadgeText returns the current label on the sync header pill.
func (nm *NavigationManager) SyncBadgeText() string {
	nm.mu.Lock()
	defer nm.mu.Unlock()
	if nm.syncBadge == nil {
		return ""
	}
	return nm.syncBadge.Text
}

// AccountBadgeText returns the current label on the account header pill.
func (nm *NavigationManager) AccountBadgeText() string {
	nm.mu.Lock()
	defer nm.mu.Unlock()
	if nm.accountBadge == nil {
		return ""
	}
	return nm.accountBadge.Text
}

// BuildMasterLayout wraps header and content container into a unified canvas.
func (nm *NavigationManager) BuildMasterLayout() fyne.CanvasObject {
	return container.NewBorder(nm.headerContainer, nil, nil, nil, nm.contentContainer)
}

// Push navigates forward to a new child/detail view.
func (nm *NavigationManager) Push(entry NavEntry) {
	diaglog.Info("ui", "nav.Push", "title", entry.Title, "breadcrumbs", strings.Join(entry.Breadcrumbs, " > "))
	nm.mu.Lock()
	nm.stack = append(nm.stack, entry)
	nm.contentContainer.Objects = []fyne.CanvasObject{entry.View}
	nm.updateHeaderLocked()
	nm.mu.Unlock()

	nm.contentContainer.Refresh()
}

// Pop steps back one level in the hierarchy. Releases nm.mu BEFORE invoking popped.OnBack
// so re-entrant callbacks into NavigationManager never deadlock.
func (nm *NavigationManager) Pop() bool {
	nm.mu.Lock()
	if len(nm.stack) == 0 {
		nm.mu.Unlock()
		diaglog.Info("ui", "nav.Pop noop: stack empty")
		return false
	}

	lastIdx := len(nm.stack) - 1
	popped := nm.stack[lastIdx]
	nm.stack = nm.stack[:lastIdx]

	if len(nm.stack) > 0 {
		current := nm.stack[len(nm.stack)-1]
		nm.contentContainer.Objects = []fyne.CanvasObject{current.View}
	} else if nm.rootView != nil {
		nm.contentContainer.Objects = []fyne.CanvasObject{nm.rootView}
	}
	nm.updateHeaderLocked()
	remaining := len(nm.stack)
	nm.mu.Unlock()

	nm.contentContainer.Refresh()
	diaglog.Info("ui", "nav.Pop completed", "poppedTitle", popped.Title, "remainingDepth", remaining)

	if popped.OnBack != nil {
		SafeAction(nm.window, "nav.Pop.OnBack", popped.OnBack)
	}
	return true
}

// PopToLevel pops the stack back to a specific breadcrumb index cleanly without holding locks across callbacks.
func (nm *NavigationManager) PopToLevel(depth int) {
	nm.mu.Lock()
	if depth < 0 {
		depth = 0
	}
	if depth >= len(nm.stack) {
		nm.mu.Unlock()
		return
	}

	var callbacks []func()
	for i := len(nm.stack) - 1; i >= depth; i-- {
		if nm.stack[i].OnBack != nil {
			callbacks = append(callbacks, nm.stack[i].OnBack)
		}
	}
	nm.stack = nm.stack[:depth]

	if len(nm.stack) > 0 {
		current := nm.stack[len(nm.stack)-1]
		nm.contentContainer.Objects = []fyne.CanvasObject{current.View}
	} else if nm.rootView != nil {
		nm.contentContainer.Objects = []fyne.CanvasObject{nm.rootView}
	}
	nm.updateHeaderLocked()
	nm.mu.Unlock()

	nm.contentContainer.Refresh()
	diaglog.Info("ui", "nav.PopToLevel completed", "targetDepth", depth)

	for _, cb := range callbacks {
		SafeAction(nm.window, "nav.PopToLevel.OnBack", cb)
	}
}

// UpdateCurrentView updates the view of the current top stack entry in-place.
func (nm *NavigationManager) UpdateCurrentView(view fyne.CanvasObject) {
	nm.mu.Lock()
	updated := len(nm.stack) > 0
	if updated {
		nm.stack[len(nm.stack)-1].View = view
		nm.contentContainer.Objects = []fyne.CanvasObject{view}
	}
	nm.mu.Unlock()

	if updated {
		nm.contentContainer.Refresh()
	}
}

// CurrentEntry returns the active top NavEntry if stack is not empty.
func (nm *NavigationManager) CurrentEntry() (NavEntry, bool) {
	nm.mu.Lock()
	defer nm.mu.Unlock()
	if len(nm.stack) == 0 {
		return NavEntry{}, false
	}
	return nm.stack[len(nm.stack)-1], true
}

// ResetToRoot jumps all the way back to the root tab dashboard cleanly without holding locks across callbacks.
func (nm *NavigationManager) ResetToRoot() {
	nm.mu.Lock()
	var callbacks []func()
	for i := len(nm.stack) - 1; i >= 0; i-- {
		if nm.stack[i].OnBack != nil {
			callbacks = append(callbacks, nm.stack[i].OnBack)
		}
	}
	nm.stack = nil

	if nm.rootView != nil {
		nm.contentContainer.Objects = []fyne.CanvasObject{nm.rootView}
	}
	nm.updateHeaderLocked()
	nm.mu.Unlock()

	nm.contentContainer.Refresh()
	diaglog.Info("ui", "nav.ResetToRoot completed")

	for _, cb := range callbacks {
		SafeAction(nm.window, "nav.ResetToRoot.OnBack", cb)
	}
}

// CanPop returns true if there are sub-levels to navigate back from.
func (nm *NavigationManager) CanPop() bool {
	nm.mu.Lock()
	defer nm.mu.Unlock()
	return len(nm.stack) > 0
}

// Depth returns the current stack depth.
func (nm *NavigationManager) Depth() int {
	nm.mu.Lock()
	defer nm.mu.Unlock()
	return len(nm.stack)
}

// Must only be called with nm.mu held.
func (nm *NavigationManager) updateHeaderLocked() {
	nm.breadcrumbBox.Objects = nil

	if len(nm.stack) == 0 {
		nm.backBtn.Disable()
		rootLabel := widget.NewLabelWithStyle("Mendu: "+nm.activeRootCrumb, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
		nm.breadcrumbBox.Add(rootLabel)
	} else {
		nm.backBtn.Enable()
		nm.homeBtn.Enable()

		homeCrumb := widget.NewButtonWithIcon(nm.activeRootCrumb, theme.HomeIcon(), func() {
			SafeAction(nm.window, "nav.BreadcrumbHome", func() { nm.ResetToRoot() })
		})
		homeCrumb.Importance = widget.LowImportance
		nm.breadcrumbBox.Add(homeCrumb)

		currentEntry := nm.stack[len(nm.stack)-1]
		crumbs := currentEntry.Breadcrumbs
		if len(crumbs) == 0 && currentEntry.Title != "" {
			crumbs = []string{currentEntry.Title}
		}
		// Deduplicate leading crumb when it matches activeRootCrumb (e.g., "💡 Ideas")
		if len(crumbs) > 1 && crumbs[0] == nm.activeRootCrumb {
			crumbs = crumbs[1:]
		}

		for idx, crumb := range crumbs {
			crumbIdx := idx
			nm.breadcrumbBox.Add(widget.NewLabel("›"))
			truncated := crumb
			if len(truncated) > 20 {
				truncated = strings.TrimSpace(truncated[:18]) + "…"
			}

			if idx == len(crumbs)-1 {
				leafLabel := widget.NewLabelWithStyle(truncated, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
				nm.breadcrumbBox.Add(leafLabel)
			} else {
				crumbBtn := widget.NewButton(truncated, func() {
					SafeAction(nm.window, "nav.BreadcrumbJump", func() {
						targetDepth := crumbIdx + 1
						nm.PopToLevel(targetDepth)
					})
				})
				crumbBtn.Importance = widget.LowImportance
				nm.breadcrumbBox.Add(crumbBtn)
			}
		}
	}

	nm.breadcrumbBox.Refresh()
	nm.breadcrumbScroll.Refresh()
}
