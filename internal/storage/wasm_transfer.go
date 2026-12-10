//go:build js && wasm

package storage

import (
	"fmt"
	"syscall/js"
)

// IsWebRuntime reports whether the binary is running inside a browser WebAssembly context.
func IsWebRuntime() bool {
	return true
}

// TriggerWebDownload triggers an instant browser file download using a JS Blob & anchor tag.
func TriggerWebDownload(filename, mimeType string, data []byte) bool {
	doc := js.Global().Get("document")
	if doc.IsUndefined() || doc.IsNull() {
		return false
	}

	uint8Arr := js.Global().Get("Uint8Array").New(len(data))
	js.CopyBytesToJS(uint8Arr, data)

	blobOpts := map[string]interface{}{"type": mimeType}
	blob := js.Global().Get("Blob").New([]interface{}{uint8Arr}, blobOpts)
	url := js.Global().Get("URL").Call("createObjectURL", blob)

	a := doc.Call("createElement", "a")
	a.Set("href", url)
	a.Set("download", filename)
	doc.Get("body").Call("appendChild", a)
	a.Call("click")
	doc.Get("body").Call("removeChild", a)
	js.Global().Get("URL").Call("revokeObjectURL", url)
	return true
}

// TriggerWebUpload opens a browser file picker (<input type="file">) and returns raw bytes.
func TriggerWebUpload(onLoaded func(data []byte, err error)) bool {
	doc := js.Global().Get("document")
	if doc.IsUndefined() || doc.IsNull() {
		return false
	}

	input := doc.Call("createElement", "input")
	input.Set("type", "file")
	input.Set("accept", ".json,application/json")

	var changeCb js.Func
	changeCb = js.FuncOf(func(_ js.Value, args []js.Value) interface{} {
		defer changeCb.Release()
		files := input.Get("files")
		if files.Get("length").Int() == 0 {
			if onLoaded != nil {
				onLoaded(nil, fmt.Errorf("no file selected"))
			}
			return nil
		}
		file := files.Index(0)
		reader := js.Global().Get("FileReader").New()
		var loadCb js.Func
		loadCb = js.FuncOf(func(_ js.Value, _ []js.Value) interface{} {
			defer loadCb.Release()
			arrBuf := reader.Get("result")
			uint8View := js.Global().Get("Uint8Array").New(arrBuf)
			buf := make([]byte, uint8View.Get("length").Int())
			js.CopyBytesToGo(buf, uint8View)
			if onLoaded != nil {
				onLoaded(buf, nil)
			}
			return nil
		})
		reader.Set("onload", loadCb)
		reader.Call("readAsArrayBuffer", file)
		return nil
	})
	input.Set("onchange", changeCb)
	input.Call("click")
	return true
}
