package main

import (
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
)

const dataPath = "data/data.json"

func main() {
	data, err := LoadData(dataPath)
	if err != nil {
		log.Fatalf("failed to load %s: %v", dataPath, err)
	}

	a := app.New()
	a.Settings().SetTheme(dragonTheme{})
	w := a.NewWindow("House of Draft")
	w.SetContent(BuildUI(data, dataPath, w))
	w.Resize(fyne.NewSize(900, 700))
	w.ShowAndRun()
}
