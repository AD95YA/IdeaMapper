//go:build js && wasm

package diaglog

import "syscall/js"

type wasmConsoleSink struct{}

func newPlatformLogger(_ string) (*Logger, error) {
	l := NewMemoryLogger()
	l.sink = &wasmConsoleSink{}
	return l, nil
}

func (s *wasmConsoleSink) WriteLine(line string) error {
	console := js.Global().Get("console")
	if !console.IsUndefined() && !console.IsNull() {
		console.Call("log", line)
	}
	return nil
}

func (s *wasmConsoleSink) Close() error {
	return nil
}
