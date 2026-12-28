# ApiWitness

ApiWitness reads the source code of an API project and turns it into API
scenarios backed by evidence: what each endpoint expects, where in the code that
comes from, and what is still unknown. It is planned as a command line tool, an
MCP server and a desktop app.

**Status: early development.** The command line and the MCP server work with the
frameworks below. The desktop app shows projects, operations and evidence.

## Supported frameworks

| Framework | Versions | Language | Known limits |
|---|---|---|---|
| Spring MVC and WebFlux | Spring Boot 2 to 4 | Java | No Kotlin, `RouterFunction` or generated interfaces; filters and interceptors are not read |
| FastAPI | below 1.0, with Pydantic 1 or 2 | Python | No routers built at run time; websockets and middleware are not read |
| NestJS | 7 to 11 | TypeScript | No GraphQL, microservice or WebSocket handlers; what guards and interceptors answer is not read |
| Express | 4 and 5 | JavaScript, TypeScript | Less certain than the others: no types, response shapes or default for invalid input |

A repository can hold several of them. Two applications that list the same
operation are never mixed: one is shown and a gap names the other, which can be
analysed on its own folder. The packs were tried on real projects without
running them, so their routes are compared with the source only.

## Build

Requires Go 1.27 or later. No C compiler is needed.

```sh
go build -o bin/apiwitness.exe ./cmd/apiwitness
go run ./internal/devtools/check
```

The second command runs formatting, vet, build and test checks. On Linux leave
`.exe` off the output name; the checks then need `GOFLAGS=-tags=purego`, or the
GTK 4 and WebKitGTK 6.0 development packages and `CGO_ENABLED=1`.

## Systems

Version 0.1.0 is for Windows and for Linux through WSL 2 with Ubuntu 24.04.
macOS is not supported yet and is untested.

| Part | Windows | Linux (WSL 2, Ubuntu 24.04) |
|---|---|---|
| Automated tests | Yes | Yes, run in a Debian container |
| Command line: analyse, show, run, Postman export, `doctor` | Yes | Tried with the released binary |
| MCP server over stdio | Yes | Tried with the released binary |
| Projects on a Windows drive (`/mnt/c`) | | Tried; reading is slower than on the Linux disk |
| Secrets as `env:NAME` | Yes | Yes |
| Secrets as `keyring:name` | Credential Manager | Needs a Secret Service; not tried with one |
| Desktop app | In the release | Not in the release: compiles, never opened |

Outside Windows, the desktop app opens files in the editor set in ApiWitness,
else in VS Code (`code -g`), else in `$VISUAL` or `$EDITOR` when they name a
graphical editor. This is tested with a fake machine only.

## Install on Linux

A release holds `apiwitness-<version>-linux-amd64.tar.gz`: the command line and
the MCP server.

```sh
sha256sum -c SHA256SUMS --ignore-missing
tar -xzf apiwitness-0.1.0-linux-amd64.tar.gz
install -D apiwitness-0.1.0-linux-amd64/apiwitness ~/.local/bin/apiwitness
```

WSL starts no keyring service, so `keyring:name` fails with a message and nothing
is stored; give secrets as `env:NAME`. To remove, delete the program; your files
stay in `~/ApiWitness`, `~/.config/apiwitness` and `~/.local/share/apiwitness`.

**Known limit:** if ApiWitness is killed with `kill -9` (or by the system) during
an investigation, the agent processes it started may keep running. Ctrl+C,
`kill` and closing the terminal end them. Look for leftovers with `ps` and end
them by hand.

## Install on Windows

There is no published release yet; build one as described below. A release is
`apiwitness-<version>-windows-amd64.zip`, an installer
(`...-windows-amd64-setup.exe`), the Linux archive and `SHA256SUMS`.

**From the zip:** unpack it to a folder you can write to, for example
`%LOCALAPPDATA%\Programs\ApiWitness`, and run `apiwitness.exe` or
`apiwitness-desktop.exe`. No development tools are needed. The desktop app needs
the [Microsoft Edge WebView2 Runtime](https://developer.microsoft.com/microsoft-edge/webview2/),
which current Windows already has. To type `apiwitness` in any terminal, add the
folder to your user PATH.

**With the installer:** it needs no administrator rights, installs into
`%LOCALAPPDATA%\Programs\ApiWitness`, adds a Start menu entry and, if you tick
it, adds the command to your user PATH. Run a newer installer to upgrade.

**Unsigned binaries:** the programs and the installer are not signed, so Windows
SmartScreen may say it protected your PC. Compare the hash of your download with
`SHA256SUMS` (`Get-FileHash <file>`), then choose **More info** and
**Run anyway**.

**Uninstall:** use *Installed apps* in Windows Settings, or delete the folder of
the zip. The uninstaller asks before deleting settings, analysis data and run
history. It never deletes scenarios or exports, and these stay in every case
unless you delete them yourself:

- `%USERPROFILE%\ApiWitness`, the default scenario and export folders;
- folders chosen with `scenarios-dir` or `exports-dir`;
- the folder named by `APIWITNESS_HOME`;
- secrets in Windows Credential Manager.

### Build a release

Needs Go, Node 24 and pnpm 12, and [NSIS](https://nsis.sourceforge.io/) for the
installer. The files are written to `dist/`.

```sh
go run ./internal/devtools/release -version 0.1.0
go run ./internal/devtools/release -version 0.1.0 -nsis "C:/Program Files (x86)/NSIS/makensis.exe"
go test -tags packaged ./internal/devtools/release  # starts the built binaries
```

## Use

Run the commands inside the project folder, or name it with `--project`.
ApiWitness never starts your API and never writes to the analysed project,
unless you put a scenario folder or an export there yourself.

```sh
apiwitness analyze .
apiwitness ops --filter users
apiwitness show "POST /api/users"
apiwitness gaps

apiwitness scenario new "Create user" --op "POST /api/users"
apiwitness scenario list
apiwitness scenario validate create-user

apiwitness env add local --url http://localhost:8080
apiwitness run create-user --env local
apiwitness export postman create-user --env local --out users.postman_collection.json

apiwitness config list
apiwitness doctor
```

| Command | Does |
|---|---|
| `analyze [path]` | Analyses and registers a project. An unchanged project is not parsed again; `--verbose` prints every file |
| `ops`, `show <operation>`, `gaps` | Lists operations; shows facts with their evidence; lists what could not be resolved |
| `scenario new\|list\|validate` | Writes a starting scenario from the facts; lists and checks scenario files |
| `run <scenario> --env <name>` | Shows the requests and, once you confirm, sends them |
| `export postman <scenario>` | Writes a collection and an environment file; `--overwrite` replaces files |
| `env add\|list\|remove` | Manages the APIs that scenarios run against |
| `config get\|set\|list` | `scenarios-dir`, `exports-dir`, `history-max-runs`, `history-max-days`, `agent-timeout`, `agents.billing`; `get` prints the value alone |
| `doctor` | Checks folders, configuration and database; exits with 1 when a check fails |

Every command that reads takes `--json`; the shapes are in `schemas/cli/`.
Results go to standard output, progress and errors to standard error.

| Exit code | Meaning |
|---|---|
| 0 | Success |
| 1 | An assertion failed, the run was cancelled or a check failed |
| 2 | Invalid input |
| 3 | Blocked by policy |
| 4 | The target could not be reached |
| 5 | Internal error |

### Environments and secrets

Secrets are never written to configuration or scenario files. Give them as
`env:NAME` (an environment variable) or `keyring:name` (the keyring of the
system, on Windows the Credential Manager; `--set-secret` asks for the value).

```sh
apiwitness env add ci --url http://localhost:8080 --token env:API_TOKEN --allow-unattended
apiwitness env add local --url http://localhost:8080 --var tenant=acme --var key=keyring:api --set-secret
```

`--var` sets what a scenario reads as `{{env.name}}`: a literal or a reference.
A scenario reaches nothing else, and a name that looks sensitive must be a
reference. Only this machine is reachable unless an environment has
`--allow-non-loopback`. `run` asks for confirmation; `--yes` works only with
`--allow-unattended`. Press Ctrl+C once to stop and still run the cleanup
steps, twice to stop those too.

### A scenario file without the sources

With the file and a matching API, but no sources:

```sh
apiwitness run --file create-user.scenario.yaml --url http://localhost:8080 \
  --token env:API_TOKEN --var tenant=acme
```

The structure of the file is validated. Its citations cannot be checked, so
every assertion is labelled "Needs review". Nothing is registered and no history
is kept. Only this machine is reachable, and a person must confirm the run on a
terminal.

### Where files are

Scenarios are YAML files (`schemas/scenario.v1.json`). The folder is, in this
order: `--scenarios-dir`, `APIWITNESS_SCENARIOS_DIR`, the project setting, and
the default `ApiWitness` folder under your user folder. Configuration and data
are here:

| System | Configuration | Data |
|---|---|---|
| Windows | `%APPDATA%\ApiWitness` | `%LOCALAPPDATA%\ApiWitness` |
| Linux | `$XDG_CONFIG_HOME/apiwitness` (`~/.config`) | `$XDG_DATA_HOME/apiwitness` (`~/.local/share`) |

`APIWITNESS_HOME` moves all of it under one folder on both systems.

## Coding agents (MCP)

`apiwitness mcp --project <id or path>` serves one analysed project over the
Model Context Protocol on stdio. In Claude Code:

```sh
claude mcp add apiwitness -- apiwitness mcp --project users
```

`apiwitness mcp install` prints this for Claude Code, OpenCode and Codex (below).

An agent can read operations, facts, gaps, scenarios and bounded, masked source
excerpts; validate a scenario and save it as a draft; ask for a run; read its
result; and export approved scenarios to Postman. It cannot approve anything,
and it cannot name another project.

```sh
apiwitness drafts list
apiwitness drafts approve create-user      # read it first, then confirm
apiwitness approvals list
apiwitness approvals approve request-abc   # shows the requests; type the code
apiwitness approvals reject request-abc
```

A run request sends nothing until a person approves it on an interactive
terminal by typing the code shown there; the code cannot be piped or passed as a
flag. A request lasts 15 minutes, covers one run of one scenario in one
environment, and is void if either changes. A scenario written by an agent needs
approval before a run can be requested, and again after any edit.

### What approvals protect, and what they do not

**Approvals protect the MCP route only.** An agent that has its own shell can
call your API, or run `apiwitness run` against an environment with
`--allow-unattended`, without asking. It can also edit files, including
scenarios and the ApiWitness data folder. The address policy still applies to
every run ApiWitness makes. Give an agent that has a shell only what you would
let it do without approvals.

### Connecting an agent

```sh
apiwitness mcp install claude            # print the configuration
apiwitness mcp install claude --write    # add it to .mcp.json of the project, after asking
apiwitness mcp install opencode --write  # the same for opencode.json
apiwitness mcp install codex             # print only; not tried with Codex
```

`--write` needs a terminal, changes only that project file, keeps its other
entries (keys may be reordered), and never touches user-level configuration.

## Investigations

Some things the reader cannot resolve, such as which implementation runs. These
are gaps. You can have your own coding agent follow one:

```sh
apiwitness gaps
apiwitness agents
apiwitness investigate gap-280ae9ae --agent claude   # or opencode
apiwitness trace trace-abc
```

The agent can also do this from your own session through `submit_trace`. An
accepted answer is labelled **Traced by agent** and is reused until a cited line
changes. A rejected one may be corrected twice. An agent does not always produce
a trace that passes; the gap then stays open. When it submits nothing, ApiWitness
says that the agent gave no answer and shows its last words, masked and cut at
500 characters, as the agent's and not as a fact. A gap that code of a library
decides says so, and no agent is started for it.

**What is sent.** The agent reads the code through ApiWitness and sends what it
reads to its model provider under your account: facts, symbol names and source
excerpts with common secret formats masked (best effort). Nothing starts until
you accept this on a terminal or in the desktop app, for each project and agent.
Cost is shown only as the agent reports it.

**Who pays.** By default an agent is started only on a subscription
(`agents.billing` is `subscription`), so that no investigation spends API money
by surprise:

- Claude Code is asked how it is signed in (`claude auth status`; only the
  sign-in method, provider, key source and subscription type are read). It is not
  launched when it is not signed in with a subscription or when that cannot be
  told. `ANTHROPIC_API_KEY`, `ANTHROPIC_AUTH_TOKEN`, the Bedrock, Vertex and
  Foundry switches, custom headers and another `ANTHROPIC_BASE_URL` are not
  passed to it. The cost it reports is then an estimate.
- OpenCode does not say how its provider charges, so it is not launched.

`apiwitness config set agents.billing any` allows the rest; those variables are
then passed on, and the notice and `apiwitness agents` say "billed by API use".
You are asked to accept again when this setting or who pays changes. This covers
investigations that ApiWitness starts, not an agent you start yourself and
connect over MCP.

**How the agent is restricted.** It starts in an empty folder of ApiWitness,
with the read tools of the project and `submit_trace` only, for the one gap you
chose. One investigation runs at a time, for at most `agent-timeout` (5
minutes); Ctrl+C ends it and every process it started.

- Claude Code (tried with 2.1.353): no built-in tools, no user, project or local
  settings, no other MCP server, anything not allowed is denied, a cost cap of
  1 USD. ApiWitness stops it if it reports another tool or server.
- OpenCode (checked with 1.14.25, not tried with a model): empty global
  configuration, no project configuration, every other tool denied, checked
  against what OpenCode resolves before each launch.
- Codex is not launched.

**What cannot be excluded.** Settings and hooks managed by an organisation, the
parts built into an agent, and anything a future version adds. The agent still
runs as your user.

**What the checker does not prove.** An accepted trace means the cited code
exists and the steps connect. It does not prove that the path runs, which
implementation is wired in, that a status reaches the caller unchanged, or that
no nearer handler exists in code that was not read. A run is what confirms it.

## Spring support

Spring Boot 2 to 4, Spring MVC and WebFlux, Java. The rules for the default 200
and the 400 of a failed validation need a version that can be read from the
build file; without one they are labelled "Needs review".

Read:

- annotated controllers and mappings, class prefixes and constants of the project;
- path, query, header and body parameters;
- classes, records, enums, nested and generic DTOs of the project;
- Bean Validation constraints, including nested `@Valid`;
- statuses from `ResponseEntity`, `@ResponseStatus`, `ResponseStatusException`
  and exception handlers;
- context and base paths from `application.properties` and `application.yml`.

Read in part:

- calls through injected components: followed while there is exactly one
  implementation, to depth 8;
- Spring Security: its presence is reported, not which rule applies to a route;
- custom validators: recorded by name only.

Not read, and reported as a gap:

- `RouterFunction` routes;
- mappings inherited from library or generated interfaces;
- custom argument resolvers and types from libraries;
- statuses computed at run time and values that depend on the active profile.

Filters and interceptors are not read, and no gap marks them. Kotlin is not read.

## FastAPI support

FastAPI and Pydantic 1 or 2, Python. The version is read from `pyproject.toml`,
`requirements*.txt` or `setup.cfg`: an exact pin or a lower bound. Framework
rules (the default 200, the 422 of rejected input, the 401 or 403 of a security
class without credentials) without a readable version are labelled "Needs
review".

Read:

- `FastAPI`, `APIRouter` and its subclasses, `include_router` with prefixes,
  mounted applications, decorators, `add_api_route` and class based views;
- path, query, header, cookie, form and body parameters;
- Pydantic models, dataclasses and SQLModel classes, enums, generics and aliases,
  including the alias generators of Pydantic and pyhumps;
- `Field` and parameter constraints;
- `response_model`, return annotations, `status_code`, `HTTPException` and
  exception handlers, including one that replaces the 422;
- `Depends` with functions and classes of the project, and the security classes.

Read in part:

- calls: followed while the class of the object is known, to depth 8;
- security helpers: the scheme is read, scopes are not;
- prefixes and statuses from settings: a literal default is used and a gap says
  the environment can change it;
- custom validators: recorded by name only.

Not read, and reported as a gap:

- routers registered in loops or built at run time;
- settings with no literal default and conditional paths;
- statuses computed at run time;
- dependencies and models from libraries;
- alias generators that are code of their own: the field names are then
  labelled "Needs review".

Websockets and middleware are not read, and no gap marks them. Test files are
not part of the API. A route added behind a condition is listed, with a gap.

## NestJS support

NestJS 7 to 11. The version is read from `package.json`.

Read: controllers and route decorators with a literal global prefix and URI
versions; parameters and built-in pipes; DTO classes with class-validator;
`@HttpCode`, HTTP exceptions and exception filters; constructor injection.

Read in part: modules chosen by a condition, guards and custom validators (by
name). The 400 of invalid input is stated only where a `ValidationPipe` is found.

Not read, and reported as a gap: dynamic modules, prefixes set at run time,
computed statuses and responses mapped by an interceptor.

## Express support

Express 4 and 5. **Express gives less certainty:** it declares little, so much
of what a request body holds is labelled "Needs review", and no response shape
is stated.

Read: applications and routers across files; loops over a list written in the
source; zod, joi and celebrate schemas; literal statuses; error middleware that
chooses a status by class or by a property of the error.

Not read, and reported as a gap: wildcard and optional paths, paths computed at
run time, other validation libraries, computed statuses, services handed out by
a container. An error handler that answers differently by request, such as HTML
or JSON, gives a gap and no status. Errors raised inside libraries are not
known, and no gap marks them.

## Limits

- A label says where a claim comes from, not that the running API behaves so.
  Only a run confirms or contradicts it.
- Masking of secrets is best effort: a secret that is hashed, split or encoded
  twice is not found.
- A local address may forward to a remote system. ApiWitness sees only the local
  address.
- An agent with its own shell or file access is outside ApiWitness's control.
- A program running as the same user can read the same files.
- The Postman collection cannot express everything a run does, such as `always`
  after a cancelled run or the time and size limits. The export lists what is
  left out. Mail addresses it generates are under `example.com`, as in a run. Set secret values in the Postman environment yourself.

## Checks done by hand

- AC-RN-6, **open**: export a fixture scenario with
  `apiwitness export postman create-and-fetch --env local --out c.postman_collection.json`,
  import both files into the Postman app, set `aw.token` if the API needs one,
  and run the collection against a running API.

The Newman comparison runs apart from the other tests: `npm ci` in
`internal/devtools/newman`, then `go test -tags newman ./internal/devtools/newman`.

## Licence

[MIT](LICENSE)
