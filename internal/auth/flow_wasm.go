//go:build js && wasm

package auth

import (
	"fyne.io/fyne/v2"
)

// LaunchOAuthFlow initiates browser PKCE redirect on WebAssembly targets.
func LaunchOAuthFlow(_ fyne.App, cfg Config, _ func(*Session, error)) (manualAuthURL string, expectedState string, verifier string, redirectURI string, err error) {
	err = BeginWebPKCERedirect(cfg)
	return "", "", "", WebRedirectURI(), err
}
