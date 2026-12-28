package reader

import (
	"context"
	"slices"
	"testing"
)

func TestDiscoverSkipsBuildOutputOnly(t *testing.T) {
	kept := []string{
		"app/bin/tool.py",
		"src/main/java/com/acme/build/BuildController.java",
		"src/main/java/com/acme/out/pom.xml",
		"src/main/java/com/acme/out/target/A.java",
		"mod/src/test/java/dist/B.java",
		"mod/src/main/kotlin/bin/C.java",
		"module-a/build.gradle",
		"web/package.json",
		"kts/settings.gradle.kts",
	}
	skipped := []string{"target", "module-a/build", "web/dist", "kts/out"}
	files := map[string]string{}
	for _, name := range kept {
		files[name] = "x"
	}
	for _, dir := range skipped {
		files[dir+"/generated.txt"] = "x"
	}
	got, left, err := Discover(context.Background(), openRoot(t, writeProject(t, files)), Options{})
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(kept)
	if !slices.Equal(got, kept) {
		t.Errorf("files = %v, want %v", got, kept)
	}
	slices.Sort(skipped)
	var excluded []string
	for _, s := range left {
		if s.Reason == SkipExcluded {
			excluded = append(excluded, s.Path)
		}
	}
	if !slices.Equal(excluded, skipped) {
		t.Errorf("excluded = %v, want %v", excluded, skipped)
	}
}
