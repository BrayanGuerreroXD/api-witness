package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"
)

// The owner allows a subscription sign-in only: nothing here may start a run
// that could be billed by use. Everything that could is refused, not removed,
// so that a person sees it.

// billedPrefixes start the names of variables that change who is billed.
var billedPrefixes = []string{
	"ANTHROPIC_API_KEY", "ANTHROPIC_AUTH_TOKEN", "ANTHROPIC_CUSTOM_HEADERS", "ANTHROPIC_BEDROCK",
	"ANTHROPIC_VERTEX", "ANTHROPIC_FOUNDRY", "ANTHROPIC_AWS", "CLAUDE_CODE_USE_", "CLAUDE_CODE_OAUTH_TOKEN",
	"CLAUDE_CODE_API_KEY", "AWS_BEARER_TOKEN_BEDROCK",
}

const officialHost = "api.anthropic.com"

// billedVariables names the variables of an environment that are refused.
func billedVariables(environ []string) []string {
	var out []string
	for _, v := range environ {
		name, value, _ := strings.Cut(v, "=")
		upper := strings.ToUpper(name)
		if value == "" {
			continue
		}
		if upper == "ANTHROPIC_BASE_URL" {
			if u, err := url.Parse(value); err != nil || u.Scheme != "https" || u.Host != officialHost {
				out = append(out, name)
			}
			continue
		}
		if slices.ContainsFunc(billedPrefixes, func(p string) bool { return strings.HasPrefix(upper, p) }) {
			out = append(out, name)
		}
	}
	slices.Sort(out)
	return out
}

// settingsFiles are where Claude Code may be told how to sign in.
func settingsFiles(home string, repos []string) []string {
	var out []string
	dirs := []string{filepath.Join(home, ".claude")}
	if custom := os.Getenv("CLAUDE_CONFIG_DIR"); custom != "" {
		dirs = append(dirs, custom)
	}
	for _, repo := range repos {
		dirs = append(dirs, filepath.Join(repo, ".claude"))
	}
	for _, dir := range dirs {
		out = append(out, filepath.Join(dir, "settings.json"), filepath.Join(dir, "settings.local.json"))
	}
	if runtime.GOOS == "windows" {
		for _, base := range []string{os.Getenv("ProgramFiles"), os.Getenv("ProgramData")} {
			if base != "" {
				out = append(out, filepath.Join(base, "ClaudeCode", "managed-settings.json"))
			}
		}
		return out
	}
	return append(out, "/etc/claude-code/managed-settings.json",
		"/Library/Application Support/ClaudeCode/managed-settings.json")
}

// billedSettings reports the first settings file that names a key helper or a
// variable that is refused. A file that cannot be read as settings is refused.
func billedSettings(files []string) error {
	for _, file := range files {
		data, err := os.ReadFile(file)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return fmt.Errorf("read %s: %w", file, err)
		}
		var settings struct {
			Helper any            `json:"apiKeyHelper"`
			Env    map[string]any `json:"env"`
		}
		if err := json.Unmarshal(data, &settings); err != nil {
			return fmt.Errorf("%s cannot be read as settings: %w", file, err)
		}
		if settings.Helper != nil {
			return fmt.Errorf("%s sets apiKeyHelper", file)
		}
		var env []string
		for name, value := range settings.Env {
			env = append(env, name+"="+fmt.Sprint(value))
		}
		if found := billedVariables(env); len(found) > 0 {
			return fmt.Errorf("%s sets %s", file, strings.Join(found, ", "))
		}
	}
	return nil
}

// signIn is what "claude auth status" says. Nothing else of its answer, which
// holds personal data, is read or kept.
type signIn struct {
	LoggedIn     bool   `json:"loggedIn"`
	Method       string `json:"authMethod"`
	Provider     string `json:"apiProvider"`
	KeySource    string `json:"apiKeySource"`
	Subscription string `json:"subscriptionType"`
}

func (s signIn) check() error {
	switch {
	case !s.LoggedIn:
		return errors.New("claude is not signed in")
	case s.Method != "claude.ai":
		return fmt.Errorf("the sign-in method is %q, not claude.ai", s.Method)
	case s.Provider != "firstParty":
		return fmt.Errorf("the provider is %q, not firstParty", s.Provider)
	case s.KeySource != "" && s.KeySource != "none":
		return fmt.Errorf("an API key is in use (%s)", s.KeySource)
	case s.Subscription == "":
		return errors.New("no subscription is reported")
	}
	return nil
}

// gate refuses a real run unless everything says it uses a subscription. It is
// asked again before every run.
type gate struct {
	program string
	env     []string
	files   []string
	// status answers "claude auth status"; tests replace it.
	status func(ctx context.Context, program string, env []string) ([]byte, error)
}

func authStatus(ctx context.Context, program string, env []string) ([]byte, error) {
	timed, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	cmd := exec.CommandContext(timed, program, "auth", "status", "--json")
	cmd.Env = env
	return cmd.Output()
}

func (g gate) check(ctx context.Context) error {
	refuse := func(err error) error {
		return fmt.Errorf("refusing to start a real run, only a claude.ai subscription may be used: %w", err)
	}
	if found := billedVariables(g.env); len(found) > 0 {
		return refuse(fmt.Errorf("the environment sets %s; run from a terminal without it", strings.Join(found, ", ")))
	}
	if err := billedSettings(g.files); err != nil {
		return refuse(err)
	}
	data, err := g.status(ctx, g.program, g.env)
	if err != nil {
		return refuse(fmt.Errorf("claude auth status: %w", err))
	}
	var s signIn
	if err := json.Unmarshal(data, &s); err != nil {
		return refuse(errors.New("the answer of claude auth status cannot be read"))
	}
	if err := s.check(); err != nil {
		return refuse(err)
	}
	return nil
}
