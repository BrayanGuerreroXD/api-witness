//go:build !windows

package core

// textProgram uses the editor of the environment. There is no safe default
// outside Windows: the desktop openers choose by file type and may run a script
// instead of showing it.
func textProgram(h editorHost, getenv func(string) string) ([]string, error) {
	return environmentEditor(h, getenv)
}
