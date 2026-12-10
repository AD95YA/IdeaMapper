//go:build !(js && wasm)

package api

import (
	"context"

	"idea_app/internal/auth"
)

// StartOAuthLoopbackListener binds an ephemeral loopback callback port on 127.0.0.1 for Desktop OAuth.
func StartOAuthLoopbackListener(onCodeReceived func(code string, err error)) error {
	ctx := context.Background()
	_, resCh, _, err := auth.StartDesktopLoopbackServer(ctx, "")
	if err != nil {
		return err
	}
	go func() {
		res := <-resCh
		if onCodeReceived != nil {
			onCodeReceived(res.Code, res.Err)
		}
	}()
	return nil
}
