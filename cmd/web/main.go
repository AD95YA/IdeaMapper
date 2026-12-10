//go:build js && wasm

package main

import "idea_app/internal/appboot"

func main() {
	appboot.Run(appboot.TargetWeb)
}
