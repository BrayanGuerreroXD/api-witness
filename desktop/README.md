# Desktop app

A Wails v3 window over the Go core, and with the argument `mcp` the MCP server
of a project. `services/` holds the bindings,
`frontend/` the React and TypeScript interface.

Requires Go 1.27, Node 24, pnpm 12 and WebView2. No C compiler is needed.

## Develop

Install the frontend once:

```sh
cd desktop/frontend
pnpm install
```

In a browser, on the in-memory fake (no Go needed):

```sh
pnpm dev
```

Then open <http://127.0.0.1:9245>. Without a Wails runtime the fake is used;
`VITE_FAKE=1` forces it.

In the app window with hot reload, keep `pnpm dev` running and start the app
from the repository root:

```powershell
$env:FRONTEND_DEVSERVER_URL = "http://127.0.0.1:9245"
go run ./desktop
```

## Bindings

The files in `frontend/bindings/` are generated and committed; never edit them.
After changing a service, regenerate them from `desktop/frontend`:

```sh
pnpm bindings
```

The command runs the pinned `wails3` CLI with `go run`, so nothing needs to be
installed. The first run downloads it.

## Check

```sh
pnpm lint
pnpm typecheck
pnpm test
pnpm e2e
```

`pnpm e2e` drives the installed Microsoft Edge, so no browser is downloaded.

## Build

From the repository root. The frontend is embedded, so build it first;
otherwise the window has nothing to show.

```sh
pnpm --dir desktop/frontend build
go build -o bin/ApiWitness.exe -ldflags "-H windowsgui" ./desktop
```

## Package

From the repository root:

```sh
go run ./internal/devtools/release -version 0.1.0
```

It builds the frontend and writes to `dist/` what a release attaches: the app as
one `.exe`, the command line for Windows and Linux, the third-party notices,
`SHA256SUMS` and the text of the release page. A tree with uncommitted changes
is refused unless `--allow-dirty` is given.

The icon is drawn in `build/icon.svg`. After changing it, run
`go run ./internal/devtools/icon` and commit `build/icon.ico`.
