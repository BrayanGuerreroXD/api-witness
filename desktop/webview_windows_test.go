package main

import (
	"strings"
	"testing"

	"golang.org/x/sys/windows/registry"
)

func TestDK_17_TheWebViewRuntimeIsDetected(t *testing.T) {
	none := func(string) string { return "" }
	tests := []struct {
		name    string
		root    registry.Key
		version string
		env     func(string) string
		want    bool
	}{
		{"for the machine", registry.LOCAL_MACHINE, "139.0.1.2", none, true},
		{"for one user", registry.CURRENT_USER, "139.0.1.2", none, true},
		{"removed", registry.LOCAL_MACHINE, "0.0.0.0", none, false},
		{"absent", registry.LOCAL_MACHINE, "", none, false},
		{"a runtime of its own", registry.LOCAL_MACHINE, "", func(string) string { return `C:\wv` }, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			version := func(root registry.Key, _ string) string {
				if root == tt.root {
					return tt.version
				}
				return ""
			}
			if got := webviewInstalled(version, tt.env); got != tt.want {
				t.Errorf("got %v", got)
			}
		})
	}
	if !strings.HasPrefix(webviewAddress, "https://developer.microsoft.com/") {
		t.Error("the address is not Microsoft's")
	}
}
