//go:build !(js && wasm)

package auth

import (
	"context"
	"fmt"
	"net/url"
	"runtime"
	"time"

	"fyne.io/fyne/v2"
)

// LaunchOAuthFlow initiates platform-native PKCE Sign-In:
// - Desktop: ephemeral loopback server + browser launch
// - Android: custom URI scheme auth URL + browser launch
func LaunchOAuthFlow(a fyne.App, cfg Config, onResult func(*Session, error)) (manualAuthURL string, expectedState string, verifier string, redirectURI string, err error) {
	verifier, err = GenerateCodeVerifier()
	if err != nil {
		return "", "", "", "", err
	}
	state, err := GenerateState()
	if err != nil {
		return "", "", "", "", err
	}
	challenge := ComputeS256Challenge(verifier)

	if runtime.GOOS == "android" {
		redirectURI = AndroidRedirectURI
		authURL, err := BuildAuthURL(cfg, state, challenge, redirectURI)
		if err != nil {
			return "", "", "", "", err
		}
		if parsed, pErr := url.Parse(authURL); pErr == nil && a != nil {
			_ = a.OpenURL(parsed)
		}
		return authURL, state, verifier, redirectURI, nil
	}

	// Desktop: Ephemeral Loopback HTTP Server
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	redirectURI, resCh, stopFn, err := StartDesktopLoopbackServer(ctx, state)
	if err != nil {
		cancel()
		return "", "", "", "", err
	}

	authURL, err := BuildAuthURL(cfg, state, challenge, redirectURI)
	if err != nil {
		stopFn()
		cancel()
		return "", "", "", "", err
	}

	if parsed, pErr := url.Parse(authURL); pErr == nil && a != nil {
		_ = a.OpenURL(parsed)
	}

	go func() {
		defer cancel()
		defer stopFn()
		select {
		case res := <-resCh:
			if res.Err != nil {
				if onResult != nil {
					onResult(nil, res.Err)
				}
				return
			}
			sess, exErr := ExchangeCodeForToken(ctx, cfg, res.Code, verifier, redirectURI)
			if onResult != nil {
				onResult(sess, exErr)
			}
		case <-ctx.Done():
			if onResult != nil {
				onResult(nil, fmt.Errorf("sign-in timed out"))
			}
		}
	}()

	return authURL, state, verifier, redirectURI, nil
}
