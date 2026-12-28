package main

import (
	"slices"
	"testing"
)

func TestDK_19_TheWindowTurnsOffBackgroundNetworking(t *testing.T) {
	for _, flag := range []string{"--disable-background-networking", "--disable-component-update"} {
		if !slices.Contains(offlineArgs(), flag) {
			t.Errorf("%s is missing", flag)
		}
	}
}
