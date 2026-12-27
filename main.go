package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// Wails uses Go's `embed` package to embed the frontend files into the binary.
// Any files in the frontend/dist folder will be embedded into the binary and
// made available to the frontend.
// See https://pkg.go.dev/embed for more information.

//go:embed all:frontend/dist
var assets embed.FS

func init() {
	// Register custom events so the binding generator provides strongly typed
	// JS/TS APIs for them.
	application.RegisterEvent[string]("inference-token")
	application.RegisterEvent[string]("inference-done")
	application.RegisterEvent[string]("inference-error")
}

func main() {
	inferenceSvc := &InferenceService{}

	app := application.New(application.Options{
		Name:        "gpt4all-wails",
		Description: "GPT4All desktop chat app rewritten with Wails 3 (Go + Vue3)",
		Services: []application.Service{
			application.NewService(inferenceSvc),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	// The service emits streaming tokens through the app's event bus.
	inferenceSvc.app = app

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:             "GPT4All Wails",
		Width:             1000,
		Height:            618,
		BackgroundColour:  application.NewRGB(6, 7, 15),
		URL:               "/",
		Mac: application.MacWindow{
			InvisibleTitleBarHeight: 50,
			Backdrop:                application.MacBackdropTranslucent,
			TitleBar:                application.MacTitleBarHiddenInset,
		},
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
