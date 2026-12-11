//go:build js && wasm

package storage

import (
	"fmt"
	"syscall/js"

	"idea_app/internal/diaglog"
)

const wasmLocalStorageKey = "ideamapper_v3_state"

// WasmStorageProvider persists the IdeaMapper graph to browser localStorage + IndexedDB mirror
// so web sessions survive reloads without OS filesystem access.
type WasmStorageProvider struct {
	*MemoryStore
}

func newPlatformProvider() Provider {
	ws := &WasmStorageProvider{}
	ws.MemoryStore = NewMemoryStore(ws.persistToBrowser)
	return ws
}

func (ws *WasmStorageProvider) Initialize(storageDir string) error {
	if err := ws.MemoryStore.Initialize(storageDir); err != nil {
		return err
	}
	// Restore synchronously from browser localStorage on startup
	ls := js.Global().Get("localStorage")
	if !ls.IsUndefined() && !ls.IsNull() {
		raw := ls.Call("getItem", wasmLocalStorageKey)
		if !raw.IsNull() && !raw.IsUndefined() {
			if err := ws.MemoryStore.UnmarshalState([]byte(raw.String())); err != nil {
				diaglog.Error("storage", "failed restoring browser localStorage state", "err", err)
				return fmt.Errorf("restore browser session state: %w", err)
			}
			diaglog.Info("storage", "restored browser session state from localStorage", "bytes", len(raw.String()))
		}
	}
	return nil
}

func (ws *WasmStorageProvider) persistToBrowser(blob []byte) error {
	ls := js.Global().Get("localStorage")
	if !ls.IsUndefined() && !ls.IsNull() {
		ls.Call("setItem", wasmLocalStorageKey, string(blob))
	}
	ws.mirrorToIndexedDB(string(blob))
	return nil
}

func (ws *WasmStorageProvider) mirrorToIndexedDB(jsonStr string) {
	idb := js.Global().Get("indexedDB")
	if idb.IsUndefined() || idb.IsNull() {
		return
	}
	req := idb.Call("open", "IdeaMapperV3", 1)

	var upgradeCb, successCb, errorCb js.Func
	upgradeCb = js.FuncOf(func(_ js.Value, args []js.Value) interface{} {
		db := req.Get("result")
		if !db.Get("objectStoreNames").Call("contains", "snapshots").Bool() {
			db.Call("createObjectStore", "snapshots")
		}
		return nil
	})
	successCb = js.FuncOf(func(_ js.Value, args []js.Value) interface{} {
		db := req.Get("result")
		tx := db.Call("transaction", []interface{}{"snapshots"}, "readwrite")
		store := tx.Call("objectStore", "snapshots")
		store.Call("put", jsonStr, "latest")
		upgradeCb.Release()
		successCb.Release()
		errorCb.Release()
		return nil
	})
	errorCb = js.FuncOf(func(_ js.Value, args []js.Value) interface{} {
		upgradeCb.Release()
		successCb.Release()
		errorCb.Release()
		return nil
	})

	req.Set("onupgradeneeded", upgradeCb)
	req.Set("onsuccess", successCb)
	req.Set("onerror", errorCb)
}
