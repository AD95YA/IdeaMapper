package diaglog

import (
	"fmt"
	"runtime/debug"

	"idea_app/internal/apperr"
)

// RecoverPanic catches panics inside callbacks or goroutines, logs the stack trace into
// bounded diaglog storage, and optionally invokes onPanic with a typed ErrKindPanic AppError.
// Usage: defer diaglog.RecoverPanic("ui", "ShowIdeaDetail.Back", onErr)
func RecoverPanic(subsystem, op string, onPanic func(*apperr.AppError)) {
	r := recover()
	if r == nil {
		return
	}
	stackStr := string(debug.Stack())
	if len(stackStr) > 1500 {
		stackStr = stackStr[:1500] + "...(truncated)"
	}

	err := apperr.Wrap(
		apperr.ErrKindPanic,
		op,
		fmt.Sprintf("recovered panic: %v", r),
		fmt.Errorf("%v", r),
	)
	Error(subsystem, "PANIC RECOVERED", "op", op, "panic", fmt.Sprintf("%v", r), "stack", stackStr)

	if onPanic != nil {
		onPanic(err)
	}
}

// RunSafely executes fn synchronously with panic recovery.
func RunSafely(subsystem, op string, fn func(), onPanic func(*apperr.AppError)) {
	if fn == nil {
		return
	}
	defer RecoverPanic(subsystem, op, onPanic)
	fn()
}

// GoSafely launches fn in a background goroutine protected by panic recovery.
func GoSafely(subsystem, op string, fn func(), onPanic func(*apperr.AppError)) {
	if fn == nil {
		return
	}
	go func() {
		defer RecoverPanic(subsystem, op, onPanic)
		fn()
	}()
}
