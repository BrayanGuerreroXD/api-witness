package main

import (
	"os"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// webviewAddress is where Microsoft offers the runtime the window is drawn with.
const webviewAddress = "https://developer.microsoft.com/microsoft-edge/webview2/"

// webviewClient is the key under which the WebView2 runtime states its version,
// for one user or for the machine.
const webviewClient = `Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}`

// webviewInstalled applies the test Microsoft documents: a version under one of
// the keys, or a folder that names a runtime of its own.
func webviewInstalled(version func(registry.Key, string) string, getenv func(string) string) bool {
	if getenv("WEBVIEW2_BROWSER_EXECUTABLE_FOLDER") != "" {
		return true
	}
	places := []struct {
		root registry.Key
		path string
	}{
		{registry.LOCAL_MACHINE, `SOFTWARE\WOW6432Node\` + webviewClient},
		{registry.LOCAL_MACHINE, `SOFTWARE\` + webviewClient},
		{registry.CURRENT_USER, `Software\` + webviewClient},
	}
	for _, p := range places {
		if v := version(p.root, p.path); v != "" && v != "0.0.0.0" {
			return true
		}
	}
	return false
}

func registryVersion(root registry.Key, path string) string {
	key, err := registry.OpenKey(root, path, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer func() { _ = key.Close() }() // read only
	value, _, err := key.GetStringValue("pv")
	if err != nil {
		return ""
	}
	return value
}

// missingRuntime returns what to tell a person whose Windows cannot draw the
// window, or "".
func missingRuntime() string {
	if webviewInstalled(registryVersion, os.Getenv) {
		return ""
	}
	return "ApiWitness needs the Microsoft Edge WebView2 Runtime, which is not installed.\n\n" +
		"Get it from Microsoft and start ApiWitness again:\n" + webviewAddress
}

// tell shows a message to a person: a program without a console has no other way.
func tell(text string) {
	body, bodyErr := windows.UTF16PtrFromString(text)
	title, titleErr := windows.UTF16PtrFromString("ApiWitness")
	if bodyErr != nil || titleErr != nil {
		return
	}
	_, _ = windows.MessageBox(0, body, title, windows.MB_OK|windows.MB_ICONERROR)
}
