package apperr

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strings"
)

// ErrorKind categorizes errors cleanly across UI, storage, OAuth, AI, and Cloud HTTP layers.
type ErrorKind uint8

const (
	ErrKindUnknown ErrorKind = iota
	ErrKindValidation
	ErrKindNotFound
	ErrKindUnauthorized // HTTP 401
	ErrKindForbidden    // HTTP 403
	ErrKindConflict     // HTTP 409 / 412
	ErrKindRateLimited  // HTTP 429
	ErrKindServer       // HTTP 5xx
	ErrKindBadRequest   // HTTP 400
	ErrKindNetwork
	ErrKindTimeout
	ErrKindStorage
	ErrKindPanic
)

// String returns a human-readable identifier for the error category.
func (k ErrorKind) String() string {
	switch k {
	case ErrKindValidation:
		return "ValidationError"
	case ErrKindNotFound:
		return "NotFoundError"
	case ErrKindUnauthorized:
		return "UnauthorizedError"
	case ErrKindForbidden:
		return "ForbiddenError"
	case ErrKindConflict:
		return "ConflictError"
	case ErrKindRateLimited:
		return "RateLimitedError"
	case ErrKindServer:
		return "ServerError"
	case ErrKindBadRequest:
		return "BadRequestError"
	case ErrKindNetwork:
		return "NetworkError"
	case ErrKindTimeout:
		return "TimeoutError"
	case ErrKindStorage:
		return "StorageError"
	case ErrKindPanic:
		return "PanicRecoveredError"
	default:
		return "UnknownError"
	}
}

// AppError wraps domain, HTTP, storage, and recovered panic errors with rich diagnostic context.
type AppError struct {
	Op         string
	Message    string
	Err        error
	StatusCode int
	Kind       ErrorKind
	Retryable  bool
}

// Error implements the standard error interface with structured context.
func (e *AppError) Error() string {
	if e == nil {
		return "<nil>"
	}
	var b strings.Builder
	b.WriteByte('[')
	b.WriteString(e.Kind.String())
	if e.StatusCode > 0 {
		fmt.Fprintf(&b, " HTTP %d", e.StatusCode)
	}
	b.WriteByte(']')
	if e.Op != "" {
		b.WriteByte(' ')
		b.WriteString(e.Op)
		b.WriteString(": ")
	} else {
		b.WriteByte(' ')
	}
	if e.Message != "" {
		b.WriteString(e.Message)
	}
	if e.Err != nil {
		if e.Message != "" {
			b.WriteString(" (cause: ")
			b.WriteString(e.Err.Error())
			b.WriteByte(')')
		} else {
			b.WriteString(e.Err.Error())
		}
	}
	return b.String()
}

// Unwrap returns the underlying wrapped error so errors.Is / errors.As traverse cleanly.
func (e *AppError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

// Is allows errors.Is comparisons against sentinel AppError values of the same ErrorKind.
func (e *AppError) Is(target error) bool {
	if t, ok := target.(*AppError); ok {
		return e.Kind == t.Kind
	}
	return false
}

// UserMessage returns a concise, actionable message safe to show in UI error dialogs.
func (e *AppError) UserMessage() string {
	if e == nil {
		return ""
	}
	switch e.Kind {
	case ErrKindUnauthorized:
		return "Authentication expired or invalid (HTTP 401). Please sign in again in Settings."
	case ErrKindForbidden:
		return "Permission denied (HTTP 403). Verify required Google Drive / Gemini scopes."
	case ErrKindRateLimited:
		return "Rate limit reached (HTTP 429). Please wait a moment and try again."
	case ErrKindServer:
		return fmt.Sprintf("Cloud service temporarily unavailable (HTTP %d). Your local data is safe; please retry.", e.StatusCode)
	case ErrKindNotFound:
		return "Requested item or cloud resource was not found (404)."
	case ErrKindBadRequest:
		return "Request was rejected (HTTP 400): " + e.Message
	case ErrKindNetwork, ErrKindTimeout:
		return "Network error or timeout. Continuing in safe offline mode — please check your connection."
	case ErrKindPanic:
		return "An unexpected internal error occurred and was safely recovered. Check Settings → Debug Logs for details."
	default:
		if e.Message != "" {
			return e.Message
		}
		if e.Err != nil {
			return e.Err.Error()
		}
		return "Operation failed: " + e.Op
	}
}

// Wrap builds an AppError around a cause.
func Wrap(kind ErrorKind, op, msg string, err error) *AppError {
	return &AppError{
		Kind:      kind,
		Op:        op,
		Message:   msg,
		Err:       err,
		Retryable: kind == ErrKindNetwork || kind == ErrKindTimeout || kind == ErrKindRateLimited || kind == ErrKindServer,
	}
}

// New constructs a standalone AppError without an underlying cause.
func New(kind ErrorKind, op, msg string) *AppError {
	return Wrap(kind, op, msg, nil)
}

// FromHTTPResponse translates an HTTP response status code and body excerpt into a typed AppError.
func FromHTTPResponse(op string, statusCode int, body string) *AppError {
	snippet := strings.TrimSpace(body)
	if len(snippet) > 200 {
		snippet = snippet[:197] + "..."
	}

	var kind ErrorKind
	switch {
	case statusCode == 400:
		kind = ErrKindBadRequest
	case statusCode == 401:
		kind = ErrKindUnauthorized
	case statusCode == 403:
		kind = ErrKindForbidden
	case statusCode == 404:
		kind = ErrKindNotFound
	case statusCode == 409 || statusCode == 412:
		kind = ErrKindConflict
	case statusCode == 429:
		kind = ErrKindRateLimited
	case statusCode >= 500 && statusCode <= 599:
		kind = ErrKindServer
	default:
		kind = ErrKindUnknown
	}

	msg := snippet
	if msg == "" {
		msg = fmt.Sprintf("unexpected HTTP status %d", statusCode)
	}

	return &AppError{
		Kind:       kind,
		Op:         op,
		StatusCode: statusCode,
		Message:    msg,
		Retryable:  kind == ErrKindRateLimited || kind == ErrKindServer || statusCode == 408,
	}
}

// Classify inspects an arbitrary error (e.g. context deadline, net.Error) and wraps it as an AppError.
func Classify(op string, err error) *AppError {
	if err == nil {
		return nil
	}
	var existing *AppError
	if errors.As(err, &existing) {
		return existing
	}
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return Wrap(ErrKindTimeout, op, "request timed out or cancelled", err)
	}
	var netErr net.Error
	if errors.As(err, &netErr) {
		if netErr.Timeout() {
			return Wrap(ErrKindTimeout, op, "network timeout", err)
		}
		return Wrap(ErrKindNetwork, op, "network connection error", err)
	}
	lower := strings.ToLower(err.Error())
	switch {
	case strings.Contains(lower, "401") || strings.Contains(lower, "unauthorized") || strings.Contains(lower, "invalid_grant"):
		ae := Wrap(ErrKindUnauthorized, op, err.Error(), err)
		ae.StatusCode = 401
		return ae
	case strings.Contains(lower, "403") || strings.Contains(lower, "forbidden"):
		ae := Wrap(ErrKindForbidden, op, err.Error(), err)
		ae.StatusCode = 403
		return ae
	case strings.Contains(lower, "429") || strings.Contains(lower, "quota") || strings.Contains(lower, "rate limit"):
		ae := Wrap(ErrKindRateLimited, op, err.Error(), err)
		ae.StatusCode = 429
		return ae
	case strings.Contains(lower, "404") || strings.Contains(lower, "not found"):
		ae := Wrap(ErrKindNotFound, op, err.Error(), err)
		ae.StatusCode = 404
		return ae
	case strings.Contains(lower, "timeout") || strings.Contains(lower, "deadline exceeded"):
		return Wrap(ErrKindTimeout, op, err.Error(), err)
	case strings.Contains(lower, "sqlite") || strings.Contains(lower, "database"):
		return Wrap(ErrKindStorage, op, err.Error(), err)
	default:
		return Wrap(ErrKindUnknown, op, err.Error(), err)
	}
}
