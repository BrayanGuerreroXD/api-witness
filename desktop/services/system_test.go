package services

import (
	"runtime"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/version"
)

func TestSystemInfo(t *testing.T) {
	info := (&System{}).Info()

	tests := []struct {
		name, got, want string
	}{
		{"version", info.Version, version.Version},
		{"commit", info.Commit, version.Commit},
		{"os", info.OS, runtime.GOOS},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Errorf("got %q, want %q", tt.got, tt.want)
			}
		})
	}
}
