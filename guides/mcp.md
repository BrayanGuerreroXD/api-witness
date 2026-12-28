# Coding agents (MCP)

`apiwitness mcp --project <id or path>` serves one analysed project over the
Model Context Protocol on stdio. The server is bound to that project until it
ends; no tool can name another folder.

## Connect an agent

On Windows the app is enough: **Settings**, **Connect an agent to this project**.
The agent then starts that program with `mcp --project <id>`. With the command line:

```sh
apiwitness mcp install claude
apiwitness mcp install claude --write
apiwitness mcp install opencode --write
apiwitness mcp install codex
```

`claude` and `opencode` print the configuration, or with `--write` add it to
`.mcp.json` or `opencode.json` of the project after asking. Other entries are
kept and user-level configuration is never touched. The Codex configuration is
only printed, and **was not tried with Codex**.

## Tools

| Tool | Does |
|---|---|
| `get_project`, `list_operations`, `get_operation`, `list_gaps` | Read the facts |
| `search_symbols`, `get_source` | Find and read code, bounded and masked |
| `list_scenarios`, `get_scenario`, `validate_scenario` | Read and check scenarios |
| `compare_contract` | Compare an OpenAPI file with the code |
| `save_scenario_draft` | Writes a draft for you to review |
| `submit_trace` | Submits an explanation of a gap, which is checked |
| `request_run`, `get_run` | Asks you for a run and reads its result |
| `export_postman` | Exports an approved scenario to the export folder |

Source text is returned marked as untrusted data.

## Review what an agent wrote

```sh
apiwitness drafts list
apiwitness drafts show create-user
apiwitness drafts approve create-user
apiwitness drafts reject create-user
```

Editing an approved agent scenario removes its approval.

## Approve a run

```sh
apiwitness approvals list
apiwitness approvals show request-abc
apiwitness approvals approve request-abc
apiwitness approvals reject request-abc
```

A request sends nothing until you approve it, on an interactive terminal by
typing the code shown there, or in the desktop app. The code cannot be piped or
given as a flag. A request lasts 15 minutes, covers one run of one scenario in
one environment, and is void if either changes.

**Approvals protect the MCP route only.** An agent that has its own shell can
call your API, or run `apiwitness run` against an environment with
`--allow-unattended`, without asking. It can also edit files, including
scenarios and the ApiWitness data folder. The address policy still applies to
every run ApiWitness makes. Give such an agent only what you would let it do
without approvals.

## Investigations that ApiWitness starts

```sh
apiwitness agents
apiwitness investigate gap-280ae9ae --agent claude
apiwitness trace trace-abc
```

The agent starts in an empty folder of ApiWitness, with the read tools and
`submit_trace` only, for one gap. One runs at a time, for at most
`agent-timeout` (5 minutes). Ctrl+C ends it and every process it started. On
Linux, an ApiWitness killed with `kill -9` may leave them running.

- Claude Code (tried with 2.1.353): no built-in tools, no user, project or local
  settings, no other MCP server, everything else denied, a cost cap of 1 USD.
- OpenCode (checked with 1.14.25, **not tried with a model**): refused unless
  billing by API use is allowed.
- Codex is not started.

`agents.billing` is `subscription` by default. Claude Code is asked how it is
signed in (`claude auth status`); only the sign-in method, provider, key source
and subscription type are read. API key, cloud provider and other base URL
variables are not passed to it. `apiwitness config set agents.billing any`
allows billing by API use, and you are asked to accept again.

Settings and hooks managed by an organisation, the parts built into an agent and
future versions of it cannot be excluded. The agent runs as your user.

A gap that depends on the code of a library cannot be investigated. When the
agent submits nothing, you see that there was no answer and its last words, cut
at 500 characters; they are the agent's, not a fact.

## What an accepted trace proves

The cited code exists and the steps connect. Not that the path runs, which
implementation is wired in, or that a status reaches the caller unchanged.
[SECURITY.md](../SECURITY.md) lists the rest. A run is what confirms it.
