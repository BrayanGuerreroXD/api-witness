# Command line

The command line is a separate, optional download (`apiwitness-cli-...`). On
Windows the desktop app does the same work without it.

`apiwitness` works on one analysed project. Run it inside the project folder, or
name the project with `--project`. ApiWitness never starts your API and writes
nothing into the project unless you put a scenario folder or an export there.
Every command explains itself with `--help`.

## Commands

| Command | Does |
|---|---|
| `analyze [path]` | Analyses and registers a project. An unchanged project is not parsed again; `--verbose` prints every file |
| `ops` | Lists operations; `--filter` matches method and path |
| `show <operation>` | Facts, evidence and gaps of one operation |
| `gaps` | What could not be resolved; `--operation`, `--reason` |
| `scenario new`, `list`, `validate` | Writes a starting scenario; lists and checks scenario files |
| `run <scenario> --env <name>` | Shows the requests and, once you confirm, sends them |
| `export postman <scenario>` | Writes a collection and an environment file; `--overwrite` replaces files |
| `env add`, `list`, `remove` | The APIs that scenarios run against |
| `config get`, `set`, `list` | `scenarios-dir`, `exports-dir`, `history-max-runs`, `history-max-days`, `agent-timeout`, `agents.billing` |
| `contract compare`, `remove` | [OpenAPI comparison](openapi.md) |
| `mcp`, `mcp install`, `drafts`, `approvals` | [Coding agents](mcp.md) |
| `agents`, `investigate`, `trace` | Investigations of gaps |
| `doctor` | Checks folders, configuration and database; exits with 1 when a check fails |

```sh
apiwitness analyze .
apiwitness ops --filter users
apiwitness show "POST /api/users"
apiwitness gaps
apiwitness config list
apiwitness doctor
```

Commands that read take `--json`; the shapes are in [schemas/cli](../schemas/cli).
Results go to standard output, progress and errors to standard error.

| Exit code | Meaning |
|---|---|
| 0 | Success |
| 1 | An assertion failed, the run was cancelled or a check failed |
| 2 | Invalid input |
| 3 | Blocked by policy |
| 4 | The target could not be reached |
| 5 | Internal error |

## Environments and secrets

Secrets are never written to configuration or scenario files. Give them as
`env:NAME` (an environment variable) or `keyring:name` (the keyring of the
system; `--set-secret` asks for the value and stores it).

```sh
apiwitness env add ci --url http://localhost:8080 --token env:API_TOKEN --allow-unattended
apiwitness env add local --url http://localhost:8080 --var tenant=acme --var key=keyring:api --set-secret
apiwitness env list
```

A scenario reads `--var` values as `{{env.name}}`. Only this machine is
reachable unless the environment has `--allow-non-loopback`. Redirects are off
unless it has `--follow-redirects`.

WSL starts no keyring service, so `keyring:name` fails there with a message and
nothing is stored. Use `env:NAME`.

## Running

`run` asks for confirmation; `--yes` works only with an environment that has
`--allow-unattended`. Press Ctrl+C once to stop and still run the cleanup steps,
twice to stop those too.

With a scenario file and a matching API, but no sources:

```sh
apiwitness run --file create-user.scenario.yaml --url http://localhost:8080 --token env:API_TOKEN --var tenant=acme
```

The structure of the file is checked. Its citations cannot be, so every
assertion says "Needs review". Nothing is registered or kept, only this machine
is reachable and a person must confirm on a terminal.

## Where files are

| System | Configuration | Data |
|---|---|---|
| Windows | `%APPDATA%\ApiWitness` | `%LOCALAPPDATA%\ApiWitness` |
| Linux | `$XDG_CONFIG_HOME/apiwitness` (`~/.config`) | `$XDG_DATA_HOME/apiwitness` (`~/.local/share`) |

Scenarios and exports are under `ApiWitness` in your user folder unless you
choose other folders. `APIWITNESS_HOME` moves everything under one folder.

On WSL, a project on a Windows drive (`/mnt/c`) works; reading it is slower than
on the Linux disk.

## What is read

A framework rule, such as a default status, needs a version that can be read
from the build file. Without one it is labelled "Needs review".

### Spring

Spring Boot 2 to 4, MVC and WebFlux, Java.

- Read: annotated controllers and mappings; path, query, header and body
  parameters; classes, records, enums and generic DTOs of the project; Bean
  Validation; statuses from `ResponseEntity`, `@ResponseStatus`,
  `ResponseStatusException` and exception handlers; context paths from
  `application.properties` and `application.yml`.
- In part: calls through injected components (while there is one
  implementation, to depth 8); Spring Security (its presence only); custom
  validators (name only).
- A gap: `RouterFunction` routes, inherited mappings of libraries or generated
  interfaces, custom argument resolvers, statuses computed at run time.
- Not read, with no gap: filters, interceptors, Kotlin.

### FastAPI

FastAPI and Pydantic 1 or 2, Python. The version comes from `pyproject.toml`,
`requirements*.txt` or `setup.cfg`.

- Read: applications, routers, prefixes and mounts; decorators, `add_api_route`
  and class based views; parameters and bodies; Pydantic models, dataclasses
  and SQLModel; `Field` constraints; `response_model`, `status_code`,
  `HTTPException` and exception handlers; `Depends` and the security classes.
- In part: calls (to depth 8), security helpers (no scopes), settings (a literal
  default, with a gap), custom validators (name only).
- A gap: routers built at run time, settings without a default, computed
  statuses, dependencies and models of libraries.
- Not read, with no gap: websockets and middleware.

### NestJS

NestJS 7 to 11. The version comes from `package.json`.

- Read: controllers and route decorators with a literal global prefix and URI
  versions; parameters and built-in pipes; DTOs with class-validator;
  `@HttpCode`, HTTP exceptions and exception filters; constructor injection.
- In part: modules chosen by a condition, guards and custom validators (by
  name). The 400 of invalid input is stated only where a `ValidationPipe` is.
- A gap: dynamic modules, prefixes set at run time, computed statuses,
  responses mapped by an interceptor.

### Express

Express 4 and 5. It declares little, so much of a request body is labelled
"Needs review", and no response shape is stated.

- Read: applications and routers across files; loops over a literal list; zod,
  joi and celebrate schemas; literal statuses; error middleware.
- A gap: wildcard and optional paths, computed paths and statuses, other
  validation libraries, services handed out by a container.
- Not known, with no gap: errors raised inside libraries.

## Postman export

The collection cannot say everything a run does, such as `always` after a
cancelled run or the time and size limits. The export lists what is left out.
Set secret values in the Postman environment yourself.
