package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2/test"
)

func TestPKCE_AndBuildAuthURL(t *testing.T) {
	v, err := GenerateCodeVerifier()
	if err != nil || len(v) < 43 {
		t.Fatalf("expected valid RFC7636 verifier >=43 chars, got len=%d err=%v", len(v), err)
	}
	ch := ComputeS256Challenge(v)
	if ch == "" || ch == v || strings.Contains(ch, "=") {
		t.Fatalf("expected unpadded base64url S256 challenge, got %q", ch)
	}

	// Verify missing ClientID fails cleanly
	if _, err := BuildAuthURL(Config{}, "st", ch, "http://127.0.0.1:9999/callback"); err == nil {
		t.Fatalf("expected error when ClientID is missing")
	}

	uStr, err := BuildAuthURL(Config{ClientID: "test-client-123"}, "state-abc", ch, "http://127.0.0.1:9999/callback")
	if err != nil {
		t.Fatalf("BuildAuthURL failed: %v", err)
	}
	parsed, err := url.Parse(uStr)
	if err != nil {
		t.Fatalf("invalid generated URL: %v", err)
	}
	q := parsed.Query()
	if q.Get("code_challenge_method") != "S256" || q.Get("state") != "state-abc" {
		t.Fatalf("missing PKCE parameters in auth URL: %s", uStr)
	}
	if !strings.Contains(q.Get("scope"), "drive.appdata") || !strings.Contains(q.Get("scope"), "userinfo.email") {
		t.Fatalf("expected drive.appdata and userinfo.email scopes, got %q", q.Get("scope"))
	}
}

func TestTokenExchangeAndRefreshAndFallback(t *testing.T) {
	app := test.NewApp()
	prefs := app.Preferences()
	ClearSession(prefs)

	mux := http.NewServeMux()
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("grant_type") {
		case "authorization_code":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"access_token":  "acc-1",
				"refresh_token": "ref-1",
				"expires_in":    3600,
			})
		case "refresh_token":
			if r.Form.Get("refresh_token") == "fail-me" {
				w.WriteHeader(http.StatusBadRequest)
				_ = json.NewEncoder(w).Encode(map[string]string{"error": "invalid_grant"})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"access_token": "acc-refreshed",
				"expires_in":   3600,
			})
		}
	})
	mux.HandleFunc("/userinfo", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{
			"name":  "Aditya Tester",
			"email": "aditya@test.dev",
		})
	})

	srv := httptest.NewServer(mux)
	defer srv.Close()

	cfg := Config{
		ClientID:         "cid",
		TokenEndpoint:    srv.URL + "/token",
		UserInfoEndpoint: srv.URL + "/userinfo",
	}

	sess, err := ExchangeCodeForToken(context.Background(), cfg, "my-code", "my-verifier", "http://127.0.0.1/cb")
	if err != nil {
		t.Fatalf("ExchangeCodeForToken failed: %v", err)
	}
	if sess.AccessToken != "acc-1" || sess.Email != "aditya@test.dev" {
		t.Fatalf("unexpected exchanged session: %+v", sess)
	}

	// Save expired token and verify EnsureValidToken refreshes transparently
	sess.ExpiryUTC = time.Now().UTC().Unix() - 120
	SaveSession(prefs, sess)

	validSess, err := EnsureValidToken(context.Background(), prefs, cfg)
	if err != nil || validSess.AccessToken != "acc-refreshed" {
		t.Fatalf("expected transparent refresh to acc-refreshed, got %+v (err=%v)", validSess, err)
	}

	// Simulate unrecoverable refresh error -> gracefully returns error without wiping guest/offline session
	validSess.RefreshToken = "fail-me"
	validSess.ExpiryUTC = time.Now().UTC().Unix() - 120
	SaveSession(prefs, validSess)
	if _, err := EnsureValidToken(context.Background(), prefs, cfg); err == nil {
		t.Fatalf("expected error on invalid_grant refresh failure")
	}
}
