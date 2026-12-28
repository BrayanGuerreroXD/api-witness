package packs

import "testing"

func TestMatchVersion(t *testing.T) {
	tests := []struct {
		versionRange, version string
		want, fails           bool
	}{
		{"", "", true, false},
		{"", "1.0", true, false},
		{">=3.0 <4.0", "3.0", true, false},
		{">=3.0 <4.0", "3.4.1", true, false},
		{">=3.0 <4.0", "3.0.0-M1", true, false},
		{">=3.0 <4.0", "4", false, false},
		{">=3.0 <4.0", "2.7.18.RELEASE", false, false},
		{">3 <=3.2", "3.2.0", true, false},
		{"=1.2", "v1.2.0", true, false},
		{">=3.0", "", false, false},
		{">=3.0", "latest", false, true},
		{"~3.0", "3.0", false, true},
		{">=x", "3.0", false, true},
	}
	for _, tt := range tests {
		got, err := MatchVersion(tt.versionRange, tt.version)
		if got != tt.want || (err != nil) != tt.fails {
			t.Errorf("MatchVersion(%q, %q) = %v, %v", tt.versionRange, tt.version, got, err)
		}
	}
}
