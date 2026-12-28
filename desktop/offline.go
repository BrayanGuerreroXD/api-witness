package main

// offlineArgs stops the WebView2 runtime from calling its vendor on its own:
// the configuration and error report requests, and the component updates. The
// app must not use the network by itself (DK-19). The runtime itself is still
// updated by Windows.
func offlineArgs() []string {
	return []string{"--disable-background-networking", "--disable-component-update"}
}
