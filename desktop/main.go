// Command desktop is the ApiWitness desktop app.
package main

import (
	"embed"
	"fmt"
	"os"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/brayanguerrero/apiwitness/desktop/services"
	"github.com/brayanguerrero/apiwitness/internal/app/core"
	"github.com/brayanguerrero/apiwitness/internal/config"
	"github.com/brayanguerrero/apiwitness/internal/redact"
)

// assets holds the built frontend. Only .gitkeep is there until it is built,
// which keeps a fresh clone compilable.
//
//go:embed all:frontend/dist
var assets embed.FS

// init registers the events, so that the binding generator types them.
func init() {
	application.RegisterEvent[services.AnalyzeProgress](services.AnalyzeProgressEvent)
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "apiwitness-desktop:", err)
		os.Exit(1)
	}
}

// run creates the application and its window and blocks until it exits.
func run() (err error) {
	paths, err := config.DefaultPaths()
	if err != nil {
		return fmt.Errorf("find the data folders: %w", err)
	}
	service, err := core.New(core.Options{Paths: paths, Mask: redact.New().String})
	if err != nil {
		return fmt.Errorf("start the core: %w", err)
	}
	defer func() {
		if closeErr := service.Close(); err == nil && closeErr != nil {
			err = fmt.Errorf("close the core: %w", closeErr)
		}
	}()

	var window *application.App
	emit := func(name string, data any) { window.Event.Emit(name, data) }
	pick := func() (string, error) { return chooseFolder(window) }
	window = application.New(application.Options{
		Name:        "ApiWitness",
		Description: "API scenarios backed by evidence from the source code",
		Services: []application.Service{
			application.NewService(&services.System{}),
			bind(services.NewProjects(service, emit, pick)),
			bind(services.NewKnowledge(service)),
			bind(services.NewWatcher(service)),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
	})

	window.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:     "ApiWitness",
		Width:     1280,
		Height:    800,
		MinWidth:  1024,
		MinHeight: 700,
		URL:       "/",
	})

	if err := window.Run(); err != nil {
		return fmt.Errorf("run application: %w", err)
	}
	return nil
}

// bind registers a service whose errors keep their code and hint.
func bind[T any](service *T) application.Service {
	return application.NewServiceWithOptions(service,
		application.ServiceOptions{MarshalError: services.MarshalError})
}

// chooseFolder shows the native folder picker; "" means it was dismissed.
func chooseFolder(window *application.App) (string, error) {
	folder, err := window.Dialog.OpenFile().
		SetTitle("Open a project folder").
		CanChooseDirectories(true).
		CanChooseFiles(false).
		PromptForSingleSelection()
	// Wails reports a dismissed dialog as an error of an internal package.
	if err != nil && strings.Contains(err.Error(), "cancelled by user") {
		return "", nil
	}
	return folder, err
}
