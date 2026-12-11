package main

import (
	_ "idea_app/internal/locale"

	"idea_app/internal/appboot"
)

func main() {
	appboot.Run(appboot.TargetDesktop)
}
