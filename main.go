package main

import (
	"process-sita/internal/gui"

	"fyne.io/fyne/v2/app"
)

func main() {
	a := app.NewWithID("zcx.monitor.demon")
	gui.NewWindow(a).ShowAndRun()
}
