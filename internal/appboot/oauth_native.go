//go:build !(js && wasm)

package appboot

import "fyne.io/fyne/v2"

func checkWebOAuthCallback(_ fyne.App, _ fyne.Window) {}
