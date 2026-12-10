//go:build js && wasm

package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"syscall/js"

	"fyne.io/fyne/v2"
)

const (
	wasmPendingPKCEKey = "ideamapper_v3_pkce_pending"
	wasmSessionKey     = "ideamapper_v3_auth_session"
)

type wasmPendingPKCE struct {
	State       string `json:"state"`
	Verifier    string `json:"verifier"`
	RedirectURI string `json:"redirect_uri"`
	ClientID    string `json:"client_id"`
}

// WebRedirectURI returns the current browser origin/path stripped of query params as the OAuth callback URL.
func WebRedirectURI() string {
	loc := js.Global().Get("location")
	if loc.IsUndefined() || loc.IsNull() {
		return ""
	}
	return loc.Get("origin").String() + loc.Get("pathname").String()
}

// BeginWebPKCERedirect stores PKCE verifier & CSRF state in sessionStorage and navigates to Google Auth.
func BeginWebPKCERedirect(cfg Config) error {
	verifier, err := GenerateCodeVerifier()
	if err != nil {
		return err
	}
	state, err := GenerateState()
	if err != nil {
		return err
	}
	redirectURI := WebRedirectURI()
	authURL, err := BuildAuthURL(cfg, state, ComputeS256Challenge(verifier), redirectURI)
	if err != nil {
		return err
	}

	pending := wasmPendingPKCE{
		State:       state,
		Verifier:    verifier,
		RedirectURI: redirectURI,
		ClientID:    cfg.ClientID,
	}
	blob, _ := json.Marshal(pending)
	ss := js.Global().Get("sessionStorage")
	if !ss.IsUndefined() && !ss.IsNull() {
		ss.Call("setItem", wasmPendingPKCEKey, string(blob))
	}

	js.Global().Get("location").Call("assign", authURL)
	return nil
}

// HandleWebCallbackOnBoot detects ?code=...&state=... on WASM page load, completes PKCE token exchange,
// persists the session across refreshes, and strips query parameters from the URL bar.
func HandleWebCallbackOnBoot(ctx context.Context, prefs fyne.Preferences, onSignedIn func(*Session)) {
	loc := js.Global().Get("location")
	if loc.IsUndefined() || loc.IsNull() {
		return
	}
	search := loc.Get("search").String()
	if !strings.Contains(search, "code=") {
		return
	}

	q, err := url.ParseQuery(strings.TrimPrefix(search, "?"))
	if err != nil {
		return
	}
	code := q.Get("code")
	state := q.Get("state")
	if code == "" {
		return
	}

	ss := js.Global().Get("sessionStorage")
	if ss.IsUndefined() || ss.IsNull() {
		return
	}
	rawPending := ss.Call("getItem", wasmPendingPKCEKey)
	if rawPending.IsNull() || rawPending.IsUndefined() {
		return
	}
	var pending wasmPendingPKCE
	if err := json.Unmarshal([]byte(rawPending.String()), &pending); err != nil {
		return
	}
	if pending.State != state {
		return
	}
	ss.Call("removeItem", wasmPendingPKCEKey)

	// Clean query string cleanly without triggering page reload
	hist := js.Global().Get("history")
	if !hist.IsUndefined() && !hist.IsNull() {
		cleanURL := loc.Get("origin").String() + loc.Get("pathname").String()
		hist.Call("replaceState", nil, "", cleanURL)
	}

	cfg := ResolveConfig(prefs)
	if cfg.ClientID == "" {
		cfg.ClientID = pending.ClientID
	}
	go func() {
		sess, err := ExchangeCodeForToken(ctx, cfg, code, pending.Verifier, pending.RedirectURI)
		if err != nil {
			return
		}
		SaveSession(prefs, sess)
		if onSignedIn != nil {
			onSignedIn(sess)
		}
	}()
}

// ParseCallbackInput is shared cleanly on WASM fallback forms.
func ParseCallbackInput(rawInput, _ string) (string, error) {
	trimmed := strings.TrimSpace(rawInput)
	if trimmed == "" {
		return "", fmt.Errorf("authorization code cannot be empty")
	}
	return trimmed, nil
}

func mirrorSessionStorage(sess *Session) {
	if sess == nil {
		return
	}
	blob, err := json.Marshal(sess)
	if err != nil {
		return
	}
	ls := js.Global().Get("localStorage")
	if !ls.IsUndefined() && !ls.IsNull() {
		ls.Call("setItem", wasmSessionKey, string(blob))
	}
	ss := js.Global().Get("sessionStorage")
	if !ss.IsUndefined() && !ss.IsNull() {
		ss.Call("setItem", wasmSessionKey, string(blob))
	}
}

func loadMirroredSessionStorage() (*Session, bool) {
	for _, storeName := range []string{"sessionStorage", "localStorage"} {
		st := js.Global().Get(storeName)
		if st.IsUndefined() || st.IsNull() {
			continue
		}
		raw := st.Call("getItem", wasmSessionKey)
		if raw.IsNull() || raw.IsUndefined() {
			continue
		}
		var sess Session
		if err := json.Unmarshal([]byte(raw.String()), &sess); err == nil && (sess.Email != "" || sess.AccessToken != "") {
			return &sess, true
		}
	}
	return nil, false
}

func clearMirroredSessionStorage() {
	for _, storeName := range []string{"sessionStorage", "localStorage"} {
		st := js.Global().Get(storeName)
		if !st.IsUndefined() && !st.IsNull() {
			st.Call("removeItem", wasmSessionKey)
		}
	}
}
