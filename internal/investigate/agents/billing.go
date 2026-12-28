package agents

import (
	"context"
	"encoding/json"
	"net/url"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
)

// Bill says who pays for the runs of an agent.
type Bill struct {
	// Subscription is true only when it is known that a run uses a subscription.
	Subscription bool
	// Reason says why it is not, or why it cannot be told. It holds no value of
	// a variable and nothing personal.
	Reason string
}

// billedNames are the variables that make Claude Code bill by use, or sign in
// with a key. Their values are never read.
var billedNames = []string{
	"ANTHROPIC_API_KEY", "ANTHROPIC_AUTH_TOKEN", "ANTHROPIC_CUSTOM_HEADERS", "CLAUDE_CODE_USE_BEDROCK",
	"CLAUDE_CODE_USE_VERTEX", "CLAUDE_CODE_USE_FOUNDRY", "CLAUDE_CODE_USE_ANTHROPIC_AWS", "CLAUDE_CODE_USE_MANTLE",
}

const (
	baseURLName  = "ANTHROPIC_BASE_URL"
	officialHost = "api.anthropic.com"
)

// billedVariables names the variables of this process that would change who is
// billed. Another address than Anthropic's counts.
func billedVariables() []string {
	var out []string
	for _, v := range os.Environ() {
		name, value, _ := strings.Cut(v, "=")
		billed := slices.ContainsFunc(billedNames, func(n string) bool { return strings.EqualFold(n, name) })
		if strings.EqualFold(name, baseURLName) {
			u, err := url.Parse(value)
			billed = err != nil || u.Scheme != "https" || u.Host != officialHost
		}
		if billed && value != "" {
			out = append(out, name)
		}
	}
	slices.Sort(out)
	return out
}

// claudeEnvironment is the environment Claude Code starts in. Without allowAPI
// the variables that bill by use are not passed.
func claudeEnvironment(allowAPI bool) []string {
	drop := slices.Clone(claudeSession)
	if !allowAPI {
		drop = append(drop, billedVariables()...)
	}
	return environment(drop, "CLAUDE_CODE_DISABLE_CLAUDE_MDS=1", "CLAUDE_CODE_DISABLE_AUTO_MEMORY=1")
}

func authStatus(ctx context.Context, path string, env []string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, path, "auth", "status", "--json")
	// A neutral folder: settings of a project must not change the answer.
	cmd.Dir, cmd.Env = os.TempDir(), env
	return cmd.Output()
}

// Billing asks Claude Code how it is signed in, in the environment a run would
// have.
func (c Claude) Billing(ctx context.Context, status Status, allowAPI bool) Bill {
	if found := billedVariables(); allowAPI && len(found) > 0 {
		return Bill{Reason: "the environment sets " + strings.Join(found, ", ")}
	}
	ask := c.AuthStatus
	if ask == nil {
		ask = authStatus
	}
	timed, cancel := context.WithTimeout(ctx, versionTimeout)
	defer cancel()
	// The answer also names the account: only these fields are read, and the
	// answer is kept nowhere.
	var in struct {
		LoggedIn     bool   `json:"loggedIn"`
		Method       string `json:"authMethod"`
		Provider     string `json:"apiProvider"`
		KeySource    string `json:"apiKeySource"`
		Subscription string `json:"subscriptionType"`
	}
	data, err := ask(timed, status.Path, claudeEnvironment(allowAPI))
	if err != nil || json.Unmarshal(data, &in) != nil {
		return Bill{Reason: "claude auth status did not answer, so it cannot be told how Claude Code is billed"}
	}
	switch {
	case !in.LoggedIn:
		return Bill{Reason: "Claude Code is not signed in"}
	case in.Method != "claude.ai":
		return Bill{Reason: "Claude Code is not signed in with a Claude subscription (sign-in method " +
			strconv.Quote(bounded(in.Method)) + ")"}
	case in.Provider != "firstParty":
		return Bill{Reason: "Claude Code uses the provider " + strconv.Quote(bounded(in.Provider))}
	case in.KeySource != "" && in.KeySource != "none":
		return Bill{Reason: "Claude Code is set up to use an API key"}
	case in.Subscription == "":
		return Bill{Reason: "Claude Code reports no subscription"}
	}
	return Bill{Subscription: true}
}

// Billing cannot be told for OpenCode: it chooses among many providers and
// does not say how the chosen one charges.
func (OpenCode) Billing(context.Context, Status, bool) Bill {
	return Bill{Reason: "OpenCode does not say how its model provider charges, so it cannot be told"}
}

// Billing is never asked of Codex, which is not launched.
func (Codex) Billing(context.Context, Status, bool) Bill { return Bill{Reason: codexReason} }
