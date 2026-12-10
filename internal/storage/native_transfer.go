//go:build !(js && wasm)

package storage

// IsWebRuntime reports whether the binary is running inside a browser WebAssembly context.
func IsWebRuntime() bool {
	return false
}

// TriggerWebDownload is a no-op on native builds (Fyne file save dialog is used directly).
func TriggerWebDownload(_, _ string, _ []byte) bool {
	return false
}

// TriggerWebUpload is a no-op on native builds.
func TriggerWebUpload(_ func(data []byte, err error)) bool {
	return false
}
