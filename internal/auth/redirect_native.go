//go:build !(js && wasm)

package auth

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// LoopbackResult carries the authorization code received by the Desktop ephemeral loopback server.
type LoopbackResult struct {
	Code  string
	State string
	Err   error
}

// StartDesktopLoopbackServer binds an ephemeral port on 127.0.0.1:0, serves a clean landing page,
// verifies CSRF state, and returns the redirect URI + channel for the authorization code.
func StartDesktopLoopbackServer(ctx context.Context, expectedState string) (redirectURI string, resCh <-chan LoopbackResult, shutdown func(), err error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", nil, nil, fmt.Errorf("bind ephemeral oauth loopback port: %w", err)
	}

	addr := ln.Addr().String()
	redirectURI = "http://" + addr + "/callback"
	ch := make(chan LoopbackResult, 1)

	mux := http.NewServeMux()
	mux.HandleFunc("/callback", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		errParam := q.Get("error")
		state := q.Get("state")
		code := q.Get("code")

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if errParam != "" {
			fmt.Fprintf(w, "<html><body><h3>Google Sign-In Cancelled or Failed (%s)</h3><p>You can close this window and continue using Mendu: IdeaMapper offline.</p></body></html>", errParam)
			ch <- LoopbackResult{Err: fmt.Errorf("oauth error: %s", errParam)}
			return
		}
		if expectedState != "" && state != expectedState {
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprintf(w, "<html><body><h3>OAuth State Mismatch</h3><p>Security check failed. Please retry Sign-In.</p></body></html>")
			ch <- LoopbackResult{Err: fmt.Errorf("oauth state mismatch")}
			return
		}
		fmt.Fprintf(w, "<html><body><h3>Google Sign-In Successful!</h3><p>You can close this browser tab and return to Mendu: IdeaMapper.</p></body></html>")
		ch <- LoopbackResult{Code: code, State: state}
	})

	srv := &http.Server{
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	go func() {
		_ = srv.Serve(ln)
	}()

	stopFn := func() {
		c, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = srv.Shutdown(c)
	}

	go func() {
		<-ctx.Done()
		stopFn()
	}()

	return redirectURI, ch, stopFn, nil
}

// ParseCallbackInput extracts the authorization code from either a pasted full redirect URL or raw code string.
func ParseCallbackInput(rawInput, expectedState string) (string, error) {
	trimmed := strings.TrimSpace(rawInput)
	if trimmed == "" {
		return "", fmt.Errorf("authorization code or URL cannot be empty")
	}
	if strings.Contains(trimmed, "://") || strings.Contains(trimmed, "code=") {
		u, err := url.Parse(trimmed)
		if err == nil {
			q := u.Query()
			if errStr := q.Get("error"); errStr != "" {
				return "", fmt.Errorf("oauth error: %s", errStr)
			}
			if expectedState != "" && q.Get("state") != "" && q.Get("state") != expectedState {
				return "", fmt.Errorf("oauth state mismatch")
			}
			if code := q.Get("code"); code != "" {
				return code, nil
			}
		}
	}
	return trimmed, nil
}

func mirrorSessionStorage(_ *Session) {}

func loadMirroredSessionStorage() (*Session, bool) {
	return nil, false
}

func clearMirroredSessionStorage() {}
