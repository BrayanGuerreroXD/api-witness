# ApiWitness

ApiWitness reads the source code of a backend and lists what the code proves
about its API: operations, fields, rules and status codes, each with the file
and lines that show it, and a gap where the code does not say. From those facts
you write scenarios, run them against your API and export them to Postman. It is
one Windows program, the desktop app, which is also the MCP server for coding
agents. A command line is a separate download.

![A finished run in the desktop app: the requests, the response and the line of code behind the assertion](guides/images/run-result.png)

**What it does not do.** It never builds, starts or changes your project. It is
not a general HTTP client, load tester or mock server. It reads Java, Python,
TypeScript and JavaScript for the [frameworks below](#supported-frameworks), and
nothing else. A fact says where it comes from, not that the running API behaves
that way: only a run confirms or contradicts it.

**What stays on your machine.** Everything, unless you start a coding agent.
There is no account, no hosted service and no telemetry. See [Privacy](#privacy).

## Install

Version 0.1.0 is for Windows, and for Linux through WSL 2 with Ubuntu 24.04.
macOS is not supported. There is **no published release yet**; releases will
appear at <https://github.com/BrayanGuerreroXD/api-witness/releases>. Until
then, [build from source](#from-source).

### Windows: one program

Download `ApiWitness_0.1.0_windows_x64.exe` and run it, from any folder. Nothing
is installed and no administrator rights are needed. It is the desktop app and,
when an agent starts it, the MCP server.

It needs the
[Microsoft Edge WebView2 Runtime](https://developer.microsoft.com/microsoft-edge/webview2/),
which current Windows has. Without it the program says so and gives that address.

**The files are not signed.** Windows SmartScreen may say it protected your PC.
First compare the checksum of your download with its line in `SHA256SUMS`:

```powershell
Get-FileHash .\ApiWitness_0.1.0_windows_x64.exe
```

If they are equal, choose **More info**, then **Run anyway**. If not, delete the
file. A new version is a new file: connect your agent again in Settings after
changing to it.

### Optional: the command line

For people who want commands, or a terminal in a script:

| File | What it is |
|---|---|
| `apiwitness-cli_0.1.0_windows_x64.zip` | `apiwitness.exe`: unpack it and, if you like, add its folder to your user PATH |
| `apiwitness-cli_0.1.0_linux_x64.tar.gz` | The same for Linux (WSL 2). There is no desktop app for Linux |

It uses the same data as the app. On Linux:

```sh
sha256sum -c SHA256SUMS --ignore-missing
tar -xzf apiwitness-cli_0.1.0_linux_x64.tar.gz
install -D apiwitness-cli_0.1.0_linux_x64/apiwitness ~/.local/bin/apiwitness
```

### From source

Requires Go 1.27 or later. No C compiler is needed.

```sh
git clone https://github.com/BrayanGuerreroXD/api-witness
cd api-witness
go build -o bin/apiwitness.exe ./cmd/apiwitness
```

That is the command line; on Linux, leave out `.exe`. For the desktop app see
[desktop/README.md](desktop/README.md).

## The first five minutes

**In the app:** choose **Open a folder**, select an operation and then a fact to
see the lines behind it. Under **Scenarios** write one and run it, after adding
your API under **Settings**.

**With the command line** the same steps look like this. The transcript uses
`testdata/spring/users-mvc` of this repository; use your own project and run the
commands inside its folder.

**1. Analyse.**

```sh
apiwitness analyze .
apiwitness ops
```

```text
Framework: spring-mvc 3.3.4
5 operations, 0 gaps, 74 facts, 0 stale facts

METHOD  PATH             HANDLER                FACTS  GAPS  STALE
GET     /api/users       UserController.list    5      0     0
POST    /api/users       UserController.create  6      0     0
DELETE  /api/users/{id}  UserController.delete  4      0     0
GET     /api/users/{id}  UserController.get     5      0     0
PUT     /api/users/{id}  UserController.update  8      0     0
```

**2. Look at the evidence.** Every line says where it comes from.

```sh
apiwitness show "POST /api/users"
apiwitness gaps
```

```text
Outcomes
  [Derived] condition=exception:DuplicateEmailException status=409
      evidence: src/main/java/com/example/users/service/UserService.java:32
      evidence: src/main/java/com/example/users/web/ApiExceptionHandler.java:12
  [Framework rule] condition=invalid_input status=400
      evidence: rule spring.valid-body.400
  [Declared] condition=success status=201
      evidence: src/main/java/com/example/users/web/UserController.java:49
```

| Label | Means |
|---|---|
| Declared | The code says it, on the line shown |
| Derived | Follows from several lines |
| Framework rule | The framework documents this behaviour, and the code triggers it |
| Traced by agent | Your coding agent explained it, and a checker found the cited code |
| Needs review | Not proven. Check it yourself |

**3. Write a scenario.** It is a YAML file you can read and version.

```sh
apiwitness scenario new "Create user" --op "POST /api/users"
apiwitness scenario validate create-user
```

```text
Valid
  [Declared] step post-api-users assertion 1
```

**4. Run it.** Start your API yourself, then tell ApiWitness where it is.

```sh
apiwitness env add local --url http://localhost:8080
apiwitness run create-user --env local
```

```text
Requests:    1
  1. POST http://localhost:8080/api/users
Unproven assertions: 0
step 1/1: post-api-users passed
```

`run` shows every request and asks before it sends. Without a terminal it needs
`--yes` and an environment added with `--allow-unattended`.

**5. Export.**

```sh
apiwitness export postman create-user --env local --out users.postman_collection.json
```

It writes the collection and an environment file, and lists what Postman cannot
express.

More: [command line](guides/cli.md), [desktop app](guides/desktop.md),
[scenarios](guides/scenarios.md), [OpenAPI comparison](guides/openapi.md).

## Use with Claude Code (MCP)

Open the project in the app, then **Settings**, **Connect an agent to this
project**. It shows the exact entry and the file it changes (`.mcp.json` of the
project), and writes it after you confirm. The agent then starts
`ApiWitness.exe` itself; the window need not be open. The path of the program is
stored, so connect again if you move it.

With the command line, analyse the project first and then:

```sh
apiwitness mcp install claude
apiwitness mcp install claude --write
```

The first prints the configuration; the second adds it to `.mcp.json` of the
project after asking. The agent can read operations, facts, gaps and masked
source excerpts, save a scenario as a draft, and ask for a run. It cannot
approve anything: you do, in the app or on a terminal.

**Approvals protect this route only.** An agent with its own shell can call your
API or the command line by itself. Details, and OpenCode and Codex:
[guides/mcp.md](guides/mcp.md).

## Investigations and who pays

Some things the reader cannot settle, such as which of two implementations runs.
Each is a gap. You can ask your own coding agent to follow one:

```sh
apiwitness gaps
apiwitness agents
apiwitness investigate gap-280ae9ae --agent claude
```

![A gap, and outcomes with their labels](guides/images/gap-and-labels.png)

The agent can also do this from your own session through `submit_trace`. An
accepted answer is labelled **Traced by agent** and is reused until a cited line
changes. A rejected one may be corrected twice. When the agent submits nothing,
you see that there was no answer, with its last words, masked and marked as the
agent's and not as a fact. A gap that depends on the code of a library cannot be
investigated, and no agent is started for it.

A checker accepts the answer only when the cited code exists and the steps
connect. An agent does not always pass it; the gap then stays open. **On the two
real repositories tried, no answer was accepted yet.** The gaps of 14 cloned
projects were then listed and none was one a trace could settle, so no accepted
trace on a real repository exists. An accepted answer from a real agent exists
only for a small example in `testdata/`: [the record](evidence/m3-claude-investigation.txt).
A [scenario drafted by Claude Code](evidence/m2-claude-code-draft.scenario.yaml)
over MCP is kept beside it.

**Who pays.** By default an agent is started only on a subscription
(`agents.billing` is `subscription`), so that nothing spends API money by
surprise. Claude Code is asked how it is signed in; it is not started when that
is not a subscription or cannot be told, and API key variables are not passed to
it. OpenCode cannot say how it charges, so it is not started. To allow billing
by API use:

```sh
apiwitness config set agents.billing any
```

The first time on a project, you are shown what is sent and who pays, and asked
to accept. The agent gets only the ApiWitness read tools and `submit_trace`, in
an empty folder.

## Supported frameworks

| Framework | Versions | Language | Known limits |
|---|---|---|---|
| Spring MVC and WebFlux | Spring Boot 2 to 4 | Java | No Kotlin, `RouterFunction` or generated interfaces; filters and interceptors are not read, and no gap says so |
| FastAPI | below 1.0, with Pydantic 1 or 2 | Python | No routers built at run time; websockets and middleware are not read, and no gap says so |
| NestJS | 7 to 11 | TypeScript | No GraphQL, microservice or WebSocket handlers; what guards and interceptors answer is not read |
| Express | 4 and 5 | JavaScript, TypeScript | Less certain than the others: no types, response shapes or default for invalid input |

A repository may hold several. What each pack reads in detail is in
[guides/cli.md](guides/cli.md#what-is-read).

**Known limits, plainly.**

- The listed routes were compared with the source code, not with the running
  applications. No third-party application was run.
- A [comparison](comparison/README.md) of an agent with and without ApiWitness
  found **no difference in accuracy**, on a small sample of easy endpoints.
- Masking of secrets is best effort. A secret that is hashed, split or encoded
  twice is not found.
- A local address may forward to a remote system; ApiWitness sees only the
  local address.
- A program running as your user can read the same files.

What is proven and what is not, criterion by criterion:
[TRACEABILITY.md](TRACEABILITY.md).

## Privacy

- Analysis only parses files. Nothing of your project is executed.
- Environment files, private keys and credential files are never read into the
  index.
- The only network connections are the API targets you configure. An agent you
  start sends what it reads to its model provider, under your account.
- Secrets are written as references, `env:NAME` or `keyring:name`, never as
  values, and are masked before anything is stored.
- Data lives under `%APPDATA%` and `%LOCALAPPDATA%` on Windows, and under
  `~/.config` and `~/.local/share` on Linux. `APIWITNESS_HOME` moves it all.

See [SECURITY.md](SECURITY.md).

## Remove it

There is nothing to uninstall: delete the `.exe`, and the folder of the
command line if you downloaded it. Your files stay. Delete what you do not want:

| Folder | Holds |
|---|---|
| `%USERPROFILE%\ApiWitness` (Linux: `~/ApiWitness`) | Scenarios and exports |
| `%APPDATA%\ApiWitness` (Linux: `~/.config/apiwitness`) | Settings |
| `%LOCALAPPDATA%\ApiWitness` (Linux: `~/.local/share/apiwitness`) | Analysis data and run history |
| `%LOCALAPPDATA%\ApiWitness\window` | What the window remembers (inside the data folder) |

Also:

- folders you chose with `scenarios-dir` or `exports-dir`;
- the folder named by `APIWITNESS_HOME`, which replaces the first three;
- the `apiwitness` entry of `.mcp.json` or `opencode.json` in projects you
  connected;
- secrets named `ApiWitness` in Windows Credential Manager.

## Project

[Contributing](CONTRIBUTING.md) · [Code of conduct](CODE_OF_CONDUCT.md) ·
[Changelog](CHANGELOG.md) · [Security](SECURITY.md) · [MIT licence](LICENSE)
