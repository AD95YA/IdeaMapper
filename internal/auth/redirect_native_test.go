//go:build !(js && wasm)

package auth

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestLoopbackServer_CapturesCodeAndRejectsCSRF(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	redirectURI, resCh, stopFn, err := StartDesktopLoopbackServer(ctx, "expected-state-xyz")
	if err != nil {
		t.Fatalf("StartDesktopLoopbackServer failed: %v", err)
	}
	defer stopFn()

	// 1. CSRF state mismatch test
	respBad, err := http.Get(redirectURI + "?code=evil&state=wrong-state")
	if err != nil {
		t.Fatalf("http get bad state: %v", err)
	}
	respBad.Body.Close()
	if respBad.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected HTTP 400 on CSRF mismatch, got %d", respBad.StatusCode)
	}
	res1 := <-resCh
	if res1.Err == nil || !strings.Contains(res1.Err.Error(), "state mismatch") {
		t.Fatalf("expected state mismatch error, got %+v", res1)
	}

	// 2. Valid callback code capture
	respOK, err := http.Get(redirectURI + "?code=auth-code-777&state=expected-state-xyz")
	if err != nil {
		t.Fatalf("http get valid callback: %v", err)
	}
	respOK.Body.Close()
	res2 := <-resCh
	if res2.Err != nil || res2.Code != "auth-code-777" {
		t.Fatalf("expected captured auth code, got %+v", res2)
	}
}
