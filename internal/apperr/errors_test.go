package apperr

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strings"
	"testing"
)

func TestFromHTTPResponse_ClassificationAndRetryable(t *testing.T) {
	cases := []struct {
		code      int
		wantKind  ErrorKind
		retryable bool
	}{
		{400, ErrKindBadRequest, false},
		{401, ErrKindUnauthorized, false},
		{403, ErrKindForbidden, false},
		{404, ErrKindNotFound, false},
		{409, ErrKindConflict, false},
		{429, ErrKindRateLimited, true},
		{503, ErrKindServer, true},
	}

	for _, tc := range cases {
		err := FromHTTPResponse("drive.upload", tc.code, "error body details")
		if err.Kind != tc.wantKind {
			t.Fatalf("HTTP %d: expected %s, got %s", tc.code, tc.wantKind, err.Kind)
		}
		if err.Retryable != tc.retryable {
			t.Fatalf("HTTP %d: expected retryable=%v, got %v", tc.code, tc.retryable, err.Retryable)
		}
		if err.StatusCode != tc.code {
			t.Fatalf("expected StatusCode %d, got %d", tc.code, err.StatusCode)
		}
		if !errors.Is(err, &AppError{Kind: tc.wantKind}) {
			t.Fatalf("errors.Is failed for kind %s", tc.wantKind)
		}
		if err.UserMessage() == "" {
			t.Fatalf("expected non-empty UserMessage for HTTP %d", tc.code)
		}
	}
}

func TestClassifyError(t *testing.T) {
	timeoutErr := Classify("gemini.generate", context.DeadlineExceeded)
	if timeoutErr.Kind != ErrKindTimeout || !timeoutErr.Retryable {
		t.Fatalf("expected retryable TimeoutError, got %+v", timeoutErr)
	}

	dnsErr := Classify("drive.list", &net.DNSError{Err: "no such host", IsTimeout: false})
	if dnsErr.Kind != ErrKindNetwork || !dnsErr.Retryable {
		t.Fatalf("expected retryable NetworkError, got %+v", dnsErr)
	}

	sqliteErr := Classify("db.insert", fmt.Errorf("sqlite busy"))
	if sqliteErr.Kind != ErrKindStorage || !strings.Contains(sqliteErr.Error(), "db.insert") {
		t.Fatalf("expected StorageError, got %+v", sqliteErr)
	}
}
