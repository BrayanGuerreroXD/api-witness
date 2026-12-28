// Command desktop is ApiWitness for Windows: the window, and with the argument
// mcp the MCP server of a project.
package main

import (
	"embed"
	"fmt"
	"log/slog"
	"os"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"github.com/BrayanGuerreroXD/api-witness/desktop/services"
	"github.com/BrayanGuerreroXD/api-witness/internal/app/core"
	"github.com/BrayanGuerreroXD/api-witness/internal/config"
)

// assets holds the built frontend. Only .gitkeep is there until it is built,
// which keeps a fresh clone compilable.
//
//go:embed all:frontend/dist
var assets embed.FS

// init registers the events, so that the binding generator types them.
func init() {
	application.RegisterEvent[services.AnalyzeProgress](services.AnalyzeProgressEvent)
	application.RegisterEvent[services.RunProgress](services.RunProgressEvent)
	application.RegisterEvent[application.Void](services.CloseRequestedEvent)
	application.RegisterEvent[services.InvestigationProgress](services.InvestigationProgressEvent)
}

func main() {
	// An agent starts the program like this; nothing of the window may run.
	if len(os.Args) > 1 && os.Args[1] == mcpArgument {
		os.Exit(serveMCP(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
	}
	// Any other argument opens the window, so that nothing waits unseen.
	if missing := missingRuntime(); missing != "" {
		tell(missing)
		os.Exit(1)
	}
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "apiwitness:", err)
		tell("ApiWitness could not start: " + err.Error())
		os.Exit(1)
	}
}

// run creates the application and its window and blocks until it exits.
func run() (err error) {
	paths, err := config.DefaultPaths()
	if err != nil {
		return fmt.Errorf("find the folders: %w", err)
	}
	service, err := core.NewDefault("")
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
	pickContract := func() (string, error) { return chooseContract(window) }
	investigations := services.NewInvestigations(service, emit)
	// No agent outlives the window.
	defer investigations.StopAll()
	unsaved := services.NewWindow(func() {
		investigations.StopAll()
		window.Quit()
	})
	window = application.New(application.Options{
		// The log of a debug build would repeat every argument of a call,
		// secrets included.
		LogLevel:    slog.LevelInfo,
		Name:        "ApiWitness",
		Description: "API scenarios backed by evidence from the source code",
		Services: []application.Service{
			application.NewService(&services.System{}),
			bind(services.NewProjects(service, emit, pick)),
			bind(services.NewKnowledge(service)),
			bind(services.NewContracts(service, pickContract)),
			bind(services.NewWatcher(service)),
			bind(services.NewScenarios(service)),
			bind(services.NewRuns(service, emit)),
			bind(services.NewSettings(service)),
			bind(investigations),
			bind(unsaved),
		},
		Windows: application.WindowsOptions{
			AdditionalBrowserArgs: offlineArgs(),
			// Not named after the program: a new version keeps the window state.
			WebviewUserDataPath: paths.WindowDir,
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
	})

	frame := window.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:     "ApiWitness",
		Width:     1200,
		Height:    660,
		MinWidth:  800,
		MinHeight: 480,
		// Maximised fits any screen and scaling; a fixed size would not (DK-15).
		StartState: application.WindowStateMaximised,
		URL:        "/",
	})
	// The interface asks before unsaved changes are lost.
	frame.RegisterHook(events.Common.WindowClosing, func(event *application.WindowEvent) {
		if unsaved.HoldsClose() {
			event.Cancel()
			window.Event.Emit(services.CloseRequestedEvent)
		}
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

// chooseContract shows the native file picker; "" means it was dismissed.
func chooseContract(window *application.App) (string, error) {
	file, err := window.Dialog.OpenFile().
		SetTitle("Choose an OpenAPI file").
		CanChooseFiles(true).
		AddFilter("OpenAPI", "*.yaml;*.yml;*.json").
		PromptForSingleSelection()
	return dismissed(file, err)
}

// chooseFolder shows the native folder picker; "" means it was dismissed.
func chooseFolder(window *application.App) (string, error) {
	folder, err := window.Dialog.OpenFile().
		SetTitle("Open a project folder").
		CanChooseDirectories(true).
		CanChooseFiles(false).
		PromptForSingleSelection()
	return dismissed(folder, err)
}

// dismissed takes a closed dialog for no choice. Wails reports it as an error
// of an internal package.
func dismissed(path string, err error) (string, error) {
	if err != nil && strings.Contains(err.Error(), "cancelled by user") {
		return "", nil
	}
	return path, err
}
