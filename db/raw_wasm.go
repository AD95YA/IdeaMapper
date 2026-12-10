//go:build js && wasm

package db

import "idea_app/internal/storage"

func syncNativeHandle(_ storage.Provider) {}

func clearNativeHandle() {}
