//go:build !(js && wasm)

package db

import (
	"database/sql"

	"idea_app/internal/storage"
)

// DB exposes the raw *sql.DB on native Android/Desktop builds for diagnostics & existing test assertions.
var DB *sql.DB

func syncNativeHandle(p storage.Provider) {
	if sp, ok := p.(*storage.SQLiteProvider); ok {
		DB = sp.RawDB()
	} else {
		DB = nil
	}
}

func clearNativeHandle() {
	DB = nil
}
