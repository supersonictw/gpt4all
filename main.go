package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/supersonictw/gpt4all-chat/models"
	"github.com/supersonictw/gpt4all-chat/store"
)

// Wails uses Go's `embed` package to embed the frontend files into the binary.
// Any files in the frontend/dist folder will be embedded into the binary and
// made available to the frontend.
// See https://pkg.go.dev/embed for more information.

//go:embed all:frontend/dist
var assets embed.FS

//go:embed build/appicon.png
var appIcon []byte

func init() {
	// Register custom events so the binding generator provides strongly typed
	// JS/TS APIs for them.
	application.RegisterEvent[string]("inference-token")
	application.RegisterEvent[string]("inference-done")
	application.RegisterEvent[string]("inference-error")
	application.RegisterEvent[models.DownloadProgress]("download-progress")
	application.RegisterEvent[string]("download-done")
	application.RegisterEvent[string]("download-error")
	application.RegisterEvent[IndexProgress]("index-progress")
	application.RegisterEvent[string]("index-done")
	application.RegisterEvent[string]("index-error")
	application.RegisterEvent[string]("rag-sources")
}

func main() {
	dataDir, err := store.DefaultDir()
	if err != nil {
		log.Fatalf("resolve data dir: %v", err)
	}
	st, err := store.Open(dataDir)
	if err != nil {
		log.Fatalf("open store: %v", err)
	}

	chatSvc := &ChatService{store: st}
	modelSvc := NewModelService(nil, dataDir)
	localDocsSvc := NewLocalDocsService(nil, st)
	chatSvc.docs = localDocsSvc
	serverSvc := NewServerService(chatSvc)
	settingsSvc := NewSettingsService(st)

	app := application.New(application.Options{
		Name:        "gpt4all-chat",
		Description: "GPT4All desktop chat app rewritten with Wails 3 (Go + Vue3)",
		Icon:        appIcon,
		Services: []application.Service{
			application.NewService(chatSvc),
			application.NewService(modelSvc),
			application.NewService(localDocsSvc),
			application.NewService(serverSvc),
			application.NewService(settingsSvc),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	// The services emit streaming tokens through the app's event bus.
	chatSvc.events = app.Event
	modelSvc.events = app.Event
	localDocsSvc.events = app.Event

	app.OnShutdown(func() {
		serverSvc.Stop()
		chatSvc.Close()
		localDocsSvc.Close()
		st.Close()
	})

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "GPT4All Chat",
		Width:            1120,
		Height:           700,
		BackgroundColour: application.NewRGB(6, 7, 15),
		URL:              "/",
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
