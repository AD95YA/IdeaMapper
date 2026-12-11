package api

import (
	_ "idea_app/internal/locale"

	"fyne.io/fyne/v2"

	"idea_app/internal/auth"
)

const (
	PrefGoogleUserName  = auth.PrefOAuthName
	PrefGoogleUserEmail = auth.PrefOAuthEmail
	PrefGoogleAuthToken = auth.PrefOAuthAccessToken
)

// GoogleUser stores the authenticated user's profile information.
type GoogleUser struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

// GetSignedInUser returns the currently stored Google user profile, if any.
func GetSignedInUser(prefs fyne.Preferences) (*GoogleUser, bool) {
	sess, ok := auth.LoadSession(prefs)
	if !ok || sess.Email == "" {
		return nil, false
	}
	return &GoogleUser{
		Name:  sess.Name,
		Email: sess.Email,
	}, true
}

// SaveSignedInUser stores user profile information in preferences.
func SaveSignedInUser(prefs fyne.Preferences, name, email, token string) {
	auth.SaveSession(prefs, &auth.Session{
		Name:        name,
		Email:       email,
		AccessToken: token,
	})
}

// SignOut clears Google authentication credentials and restores local Guest mode cleanly.
func SignOut(prefs fyne.Preferences) {
	auth.ClearSession(prefs)
}
