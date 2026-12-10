//go:build js && wasm

package api

import "fmt"

// StartOAuthLoopbackListener is not applicable in browser WASM (redirect PKCE flow is used instead).
func StartOAuthLoopbackListener(_ func(code string, err error)) error {
	return fmt.Errorf("loopback HTTP listener is unavailable inside WebAssembly")
}
