// Command desktop is the ApiWitness desktop app.
package main

import (
	"embed"
	"fmt"
	"os"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/brayanguerrero/apiwitness/desktop/services"
)

// assets holds the built frontend. Only .gitkeep is there until it is built,
// which keeps a fresh clone compilable.
//
//go:embed all:frontend/dist
var assets embed.FS

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "apiwitness-desktop:", err)
		os.Exit(1)
	}
}

// run creates the application and its window and blocks until it exits.
func run() error {
	app := application.New(application.Options{
		Name:        "ApiWitness",
		Description: "API scenarios backed by evidence from the source code",
		Services: []application.Service{
			application.NewService(&services.System{}),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
	})

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:     "ApiWitness",
		Width:     1280,
		Height:    800,
		MinWidth:  1024,
		MinHeight: 700,
		URL:       "/",
	})

	if err := app.Run(); err != nil {
		return fmt.Errorf("run application: %w", err)
	}
	return nil
}
