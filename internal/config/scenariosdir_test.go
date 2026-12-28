package config

import "testing"

func TestResolveScenariosDir(t *testing.T) {
	tests := []struct {
		flag, env, project, dir, source string
	}{
		{"f", "e", "p", "f", SourceFlag},
		{"", "e", "p", "e", SourceEnv},
		{"", "", "p", "p", SourceProject},
		{"", "", "", "d", SourceDefault},
	}
	for _, tt := range tests {
		dir, source := ResolveScenariosDir(tt.flag, tt.env, tt.project, "d")
		if dir != tt.dir || source != tt.source {
			t.Errorf("ResolveScenariosDir(%q, %q, %q) = %q, %q; want %q, %q",
				tt.flag, tt.env, tt.project, dir, source, tt.dir, tt.source)
		}
	}
}
