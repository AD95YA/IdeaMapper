package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"fyne.io/fyne/v2"

	"idea_app/internal/apperr"
	"idea_app/internal/diaglog"
)

const (
	GoogleAuthEndpoint     = "https://accounts.google.com/o/oauth2/v2/auth"
	GoogleTokenEndpoint    = "https://oauth2.googleapis.com/token"
	GoogleUserInfoEndpoint = "https://www.googleapis.com/oauth2/v3/userinfo"
	AndroidRedirectURI     = "com.antigravity.ideamemoryapp:/oauth2redirect"

	PrefOAuthClientID     = "google_oauth_client_id"
	PrefOAuthClientSecret = "google_oauth_client_secret"
	PrefOAuthAccessToken  = "google_oauth_access_token"
	PrefOAuthRefreshToken = "google_oauth_refresh_token"
	PrefOAuthExpiryUTC    = "google_oauth_expiry_utc"
	PrefOAuthEmail        = "google_user_email"
	PrefOAuthName         = "google_user_name"
)

// Build-time overrides via -ldflags "-X idea_app/internal/auth.DefaultClientID=..."
var (
	DefaultClientID     = ""
	DefaultClientSecret = ""
)

// Scopes requested when the user optionally opts into Google Drive sync.
var DriveSyncScopes = []string{
	"https://www.googleapis.com/auth/drive.appdata",
	"https://www.googleapis.com/auth/userinfo.email",
	"https://www.googleapis.com/auth/userinfo.profile",
}

// Config configures OAuth endpoints and client credentials.
type Config struct {
	ClientID         string
	ClientSecret     string
	AuthEndpoint     string
	TokenEndpoint    string
	UserInfoEndpoint string
}

// Session represents an authenticated optional user session.
type Session struct {
	Email        string `json:"email"`
	Name         string `json:"name"`
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token,omitempty"`
	ClientID     string `json:"client_id,omitempty"`
	ExpiryUTC    int64  `json:"expiry_utc"`
}

// IsExpired reports whether the access token is missing or within 30s of expiring.
func (s *Session) IsExpired(now time.Time) bool {
	if s == nil || s.AccessToken == "" {
		return true
	}
	if s.ExpiryUTC == 0 {
		return false
	}
	return now.UTC().Unix() >= (s.ExpiryUTC - 30)
}

// ResolveConfig gathers OAuth client settings from Preferences, environment, or build flags.
func ResolveConfig(prefs fyne.Preferences) Config {
	clientID := DefaultClientID
	clientSecret := DefaultClientSecret

	if envID := strings.TrimSpace(os.Getenv("IDEAMAPPER_GOOGLE_CLIENT_ID")); envID != "" {
		clientID = envID
	}
	if envSecret := strings.TrimSpace(os.Getenv("IDEAMAPPER_GOOGLE_CLIENT_SECRET")); envSecret != "" {
		clientSecret = envSecret
	}
	if prefs != nil {
		if pID := strings.TrimSpace(prefs.String(PrefOAuthClientID)); pID != "" {
			clientID = pID
		}
		if pSecret := strings.TrimSpace(prefs.String(PrefOAuthClientSecret)); pSecret != "" {
			clientSecret = pSecret
		}
	}

	return Config{
		ClientID:         clientID,
		ClientSecret:     clientSecret,
		AuthEndpoint:     GoogleAuthEndpoint,
		TokenEndpoint:    GoogleTokenEndpoint,
		UserInfoEndpoint: GoogleUserInfoEndpoint,
	}
}

// SaveClientConfig persists user-supplied Google Cloud OAuth Client credentials.
func SaveClientConfig(prefs fyne.Preferences, clientID, clientSecret string) {
	if prefs == nil {
		return
	}
	prefs.SetString(PrefOAuthClientID, strings.TrimSpace(clientID))
	prefs.SetString(PrefOAuthClientSecret, strings.TrimSpace(clientSecret))
}

// GenerateCodeVerifier produces a high-entropy RFC 7636 PKCE verifier.
func GenerateCodeVerifier() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate pkce verifier: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

// ComputeS256Challenge derives the RFC 7636 S256 challenge from a verifier.
func ComputeS256Challenge(verifier string) string {
	sum := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

// GenerateState returns a cryptographically random CSRF protection state token.
func GenerateState() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate oauth state: %w", err)
	}
	return hex.EncodeToString(buf), nil
}

// BuildAuthURL constructs the Google OAuth 2.0 Authorization Code + PKCE URL.
func BuildAuthURL(cfg Config, state, codeChallenge, redirectURI string) (string, error) {
	if strings.TrimSpace(cfg.ClientID) == "" {
		return "", fmt.Errorf("google OAuth Client ID is not configured")
	}
	if strings.TrimSpace(redirectURI) == "" {
		return "", fmt.Errorf("redirect URI cannot be empty")
	}
	endpoint := cfg.AuthEndpoint
	if endpoint == "" {
		endpoint = GoogleAuthEndpoint
	}

	q := url.Values{}
	q.Set("client_id", cfg.ClientID)
	q.Set("redirect_uri", redirectURI)
	q.Set("response_type", "code")
	q.Set("scope", strings.Join(DriveSyncScopes, " "))
	q.Set("state", state)
	q.Set("code_challenge", codeChallenge)
	q.Set("code_challenge_method", "S256")
	q.Set("access_type", "offline")
	q.Set("prompt", "consent")

	return endpoint + "?" + q.Encode(), nil
}

type tokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
	TokenType    string `json:"token_type"`
	Error        string `json:"error"`
	ErrorDesc    string `json:"error_description"`
}

// ExchangeCodeForToken exchanges an OAuth authorization code + PKCE verifier for tokens.
func ExchangeCodeForToken(ctx context.Context, cfg Config, code, codeVerifier, redirectURI string) (*Session, error) {
	if strings.TrimSpace(code) == "" {
		return nil, fmt.Errorf("authorization code cannot be empty")
	}
	endpoint := cfg.TokenEndpoint
	if endpoint == "" {
		endpoint = GoogleTokenEndpoint
	}

	form := url.Values{}
	form.Set("client_id", cfg.ClientID)
	if cfg.ClientSecret != "" {
		form.Set("client_secret", cfg.ClientSecret)
	}
	form.Set("code", code)
	form.Set("code_verifier", codeVerifier)
	form.Set("redirect_uri", redirectURI)
	form.Set("grant_type", "authorization_code")

	tok, err := postTokenForm(ctx, endpoint, form)
	if err != nil {
		return nil, err
	}

	sess := &Session{
		AccessToken:  tok.AccessToken,
		RefreshToken: tok.RefreshToken,
		ClientID:     cfg.ClientID,
		ExpiryUTC:    time.Now().UTC().Unix() + tok.ExpiresIn,
	}

	// Best-effort profile lookup
	if name, email, err := FetchUserProfile(ctx, cfg.UserInfoEndpoint, tok.AccessToken); err == nil {
		sess.Name = name
		sess.Email = email
	}
	if sess.Email == "" {
		sess.Email = "google-synced-user"
		sess.Name = "Google User"
	}
	return sess, nil
}

// RefreshAccessToken obtains a fresh access token using an existing refresh token.
func RefreshAccessToken(ctx context.Context, cfg Config, current *Session) (*Session, error) {
	if current == nil || strings.TrimSpace(current.RefreshToken) == "" {
		return nil, fmt.Errorf("no refresh token available; please sign in again")
	}
	endpoint := cfg.TokenEndpoint
	if endpoint == "" {
		endpoint = GoogleTokenEndpoint
	}

	form := url.Values{}
	form.Set("client_id", cfg.ClientID)
	if cfg.ClientSecret != "" {
		form.Set("client_secret", cfg.ClientSecret)
	}
	form.Set("refresh_token", current.RefreshToken)
	form.Set("grant_type", "refresh_token")

	tok, err := postTokenForm(ctx, endpoint, form)
	if err != nil {
		return nil, err
	}

	updated := *current
	updated.AccessToken = tok.AccessToken
	if tok.RefreshToken != "" {
		updated.RefreshToken = tok.RefreshToken
	}
	updated.ExpiryUTC = time.Now().UTC().Unix() + tok.ExpiresIn
	return &updated, nil
}

func postTokenForm(ctx context.Context, endpoint string, form url.Values) (*tokenResponse, error) {
	grantType := form.Get("grant_type")
	diaglog.Info("auth", "posting OAuth token request", "grantType", grantType)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, apperr.Wrap(apperr.ErrKindBadRequest, "auth.BuildTokenRequest", "failed to build token request", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		ae := apperr.Classify("auth.TokenHTTP", err)
		diaglog.Error("auth", "OAuth token HTTP failed", "grantType", grantType, "err", ae.Error())
		return nil, ae
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, apperr.Wrap(apperr.ErrKindNetwork, "auth.ReadTokenBody", "failed reading token response", err)
	}

	var tr tokenResponse
	if err := json.Unmarshal(body, &tr); err != nil {
		if resp.StatusCode >= 400 {
			ae := apperr.FromHTTPResponse("auth.Token", resp.StatusCode, string(body))
			diaglog.Error("auth", "OAuth HTTP error", "status", resp.StatusCode, "err", ae.Error())
			return nil, ae
		}
		return nil, apperr.Wrap(apperr.ErrKindServer, "auth.DecodeToken", fmt.Sprintf("decode token response (%d)", resp.StatusCode), err)
	}
	if resp.StatusCode >= 400 || tr.Error != "" {
		status := resp.StatusCode
		if status < 400 {
			status = http.StatusBadRequest
		}
		ae := apperr.FromHTTPResponse("auth.Token", status, fmt.Sprintf("%s %s", tr.Error, tr.ErrorDesc))
		diaglog.Error("auth", "OAuth token rejected", "status", status, "oauthErr", tr.Error)
		return nil, ae
	}
	if tr.AccessToken == "" {
		return nil, apperr.New(apperr.ErrKindServer, "auth.Token", "empty access_token in OAuth response")
	}
	diaglog.Info("auth", "OAuth token exchange succeeded", "grantType", grantType)
	return &tr, nil
}

// FetchUserProfile retrieves the signed-in user's name and email from Google UserInfo.
func FetchUserProfile(ctx context.Context, userInfoEndpoint, accessToken string) (string, string, error) {
	if userInfoEndpoint == "" {
		userInfoEndpoint = GoogleUserInfoEndpoint
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, userInfoEndpoint, nil)
	if err != nil {
		return "", "", apperr.Classify("auth.UserInfoReq", err)
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", "", apperr.Classify("auth.UserInfoHTTP", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		ae := apperr.FromHTTPResponse("auth.UserInfo", resp.StatusCode, string(b))
		diaglog.Warn("auth", "userinfo HTTP error", "status", resp.StatusCode, "err", ae.Error())
		return "", "", ae
	}
	var payload struct {
		Name  string `json:"name"`
		Email string `json:"email"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 64*1024)).Decode(&payload); err != nil {
		return "", "", apperr.Wrap(apperr.ErrKindServer, "auth.DecodeUserInfo", "decode userinfo response", err)
	}
	if payload.Name == "" {
		payload.Name = "Google User"
	}
	diaglog.Info("auth", "fetched Google user profile", "email", payload.Email)
	return payload.Name, payload.Email, nil
}

// SaveSession stores OAuth credentials in Fyne preferences and platform session mirrors.
func SaveSession(prefs fyne.Preferences, sess *Session) {
	if sess == nil {
		return
	}
	if prefs != nil {
		prefs.SetString(PrefOAuthEmail, sess.Email)
		prefs.SetString(PrefOAuthName, sess.Name)
		prefs.SetString(PrefOAuthAccessToken, sess.AccessToken)
		prefs.SetString(PrefOAuthRefreshToken, sess.RefreshToken)
		prefs.SetString(PrefOAuthExpiryUTC, fmt.Sprintf("%d", sess.ExpiryUTC))
	}
	mirrorSessionStorage(sess)
}

// LoadSession retrieves the active authenticated session, restoring from browser storage on WASM if needed.
func LoadSession(prefs fyne.Preferences) (*Session, bool) {
	if prefs != nil {
		email := strings.TrimSpace(prefs.String(PrefOAuthEmail))
		token := strings.TrimSpace(prefs.String(PrefOAuthAccessToken))
		if email != "" || token != "" {
			var exp int64
			_, _ = fmt.Sscanf(prefs.String(PrefOAuthExpiryUTC), "%d", &exp)
			return &Session{
				Email:        email,
				Name:         prefs.StringWithFallback(PrefOAuthName, "Google User"),
				AccessToken:  token,
				RefreshToken: prefs.String(PrefOAuthRefreshToken),
				ExpiryUTC:    exp,
			}, true
		}
	}
	return loadMirroredSessionStorage()
}

// ClearSession signs out cleanly without modifying any local mind map records.
func ClearSession(prefs fyne.Preferences) {
	if prefs != nil {
		prefs.SetString(PrefOAuthEmail, "")
		prefs.SetString(PrefOAuthName, "")
		prefs.SetString(PrefOAuthAccessToken, "")
		prefs.SetString(PrefOAuthRefreshToken, "")
		prefs.SetString(PrefOAuthExpiryUTC, "")
	}
	clearMirroredSessionStorage()
}

// EnsureValidToken returns a usable access token, refreshing transparently when expired.
func EnsureValidToken(ctx context.Context, prefs fyne.Preferences, cfg Config) (*Session, error) {
	sess, ok := LoadSession(prefs)
	if !ok {
		return nil, fmt.Errorf("not signed in (guest offline mode)")
	}
	if !sess.IsExpired(time.Now().UTC()) {
		return sess, nil
	}
	refreshed, err := RefreshAccessToken(ctx, cfg, sess)
	if err != nil {
		return nil, err
	}
	SaveSession(prefs, refreshed)
	return refreshed, nil
}
