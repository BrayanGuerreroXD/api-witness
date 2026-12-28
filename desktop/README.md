# Desktop app

A Wails v3 window over the Go core. `services/` holds the bindings,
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
go build -o bin/apiwitness-desktop.exe -ldflags "-H windowsgui" ./desktop
```

## Package

There is no installer yet. For a release executable, build the frontend, then:

```sh
go build -tags production -trimpath -ldflags "-s -w -H windowsgui" \
  -o bin/apiwitness-desktop.exe ./desktop
```

Set the version by adding
`-X github.com/brayanguerrero/apiwitness/internal/version.Version=<version>`
to the linker flags.
