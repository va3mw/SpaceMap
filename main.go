package main

import (
	"embed"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"

	"SpaceMap/internal/report"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	// Create an instance of the app structure
	app := NewApp()

	// Keep the details of a crash for the next problem report.
	if when, err := report.WatchCrashes(dataDir()); err != nil {
		app.NoteError("crash details will not be saved: " + err.Error())
	} else if !when.IsZero() {
		app.NoteError("SpaceMap crashed on " + when.Format("2006-01-02 15:04:05"))
	}

	// Create application with options
	err := wails.Run(&options.App{
		Title:  "SpaceMap",
		Width:     1400,
		Height:    900,
		MinWidth:  800,
		MinHeight: 500,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 24, G: 26, B: 31, A: 1},
		OnStartup:        app.startup,
		Bind: []interface{}{
			app,
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}
