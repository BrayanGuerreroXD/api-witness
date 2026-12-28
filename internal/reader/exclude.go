package reader

import (
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"
)

// excludedDirs hold build output, dependencies or tool state.
var excludedDirs = []string{
	".git", "node_modules", "target", "build", "dist", "out", "bin",
	".gradle", ".venv", "venv", "__pycache__", ".worktrees", ".idea",
}

var secretNames = []string{
	".npmrc", ".netrc", "_netrc", ".pypirc", ".htpasswd", ".git-credentials",
	".dockercfg", ".pgpass", "kubeconfig", "settings-security.xml",
}

var keyExtensions = []string{".pem", ".key", ".p12", ".pfx", ".jks", ".keystore", ".ppk", ".gpg", ".asc", ".kdbx", ".tfvars"}

// dataExtensions are those under which a "credentials" or "secrets" file holds
// values rather than code.
var dataExtensions = []string{"", ".json", ".yml", ".yaml", ".properties", ".ini", ".toml", ".xml", ".txt", ".csv", ".conf"}

// isSecret reports whether a file or folder name is that of an environment
// file, a private key or a credential file (SE-4).
func isSecret(name string) bool {
	name = strings.ToLower(name)
	ext := path.Ext(name)
	stem := strings.TrimSuffix(name, ext)
	switch {
	case strings.HasPrefix(name, ".env"), ext == ".env":
		return true
	case slices.Contains(secretNames, name), slices.Contains(keyExtensions, ext):
		return true
	case strings.HasPrefix(name, "id_rsa"), strings.HasPrefix(name, "id_dsa"),
		strings.HasPrefix(name, "id_ecdsa"), strings.HasPrefix(name, "id_ed25519"):
		return ext != ".pub"
	case !slices.Contains(dataExtensions, ext):
		return false
	}
	return stem == "credentials" || stem == ".credentials" || stem == "secrets" ||
		strings.Contains(stem, "service-account") || strings.Contains(stem, "serviceaccount")
}

// compileGlobs turns the configured exclusions into expressions. "*" and "?"
// stay inside one path segment and "**" crosses segments. A pattern without a
// slash matches a name at any depth; other patterns start at the root. A match
// on a folder excludes its content.
func compileGlobs(globs []string) ([]*regexp.Regexp, error) {
	var out []*regexp.Regexp
	for _, glob := range globs {
		pattern := strings.TrimSuffix(strings.TrimPrefix(strings.ReplaceAll(glob, `\`, "/"), "./"), "/")
		pattern = strings.TrimSuffix(pattern, "/**")
		if pattern == "" {
			continue
		}
		expr := "^"
		if !strings.Contains(pattern, "/") {
			expr = "(^|/)"
		}
		expr += strings.NewReplacer(`\*\*/`, "(.*/)?", `\*\*`, ".*", `\*`, "[^/]*", `\?`, "[^/]").
			Replace(regexp.QuoteMeta(strings.TrimPrefix(pattern, "/"))) + "$"
		re, err := regexp.Compile(expr)
		if err != nil {
			return nil, fmt.Errorf("exclusion %q: %w", glob, err)
		}
		out = append(out, re)
	}
	return out, nil
}
