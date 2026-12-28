# Contributing

## Set up

Go 1.27, and for the desktop app Node 24 and pnpm 12. No C compiler is needed.

```sh
git clone https://github.com/BrayanGuerreroXD/api-witness
cd api-witness
go run ./internal/devtools/check
```

The check runs formatting, vet, build and tests, and the frontend lint, type
check and tests once `desktop/frontend/node_modules` exists (`pnpm install` in
that folder). On Linux set `GOFLAGS=-tags=purego`. CI also runs:

```sh
go tool "-modfile=tools/go.mod" golangci-lint run ./...
go tool "-modfile=tools/go.mod" govulncheck ./...
go run ./internal/devtools/licenses
```

[AGENTS.md](AGENTS.md) has the layout, the import boundaries and the coding
rules. Read it before a larger change.

## Changes

- Tests with the code. Name a test after the criterion it proves, such as
  `TestAC_KM_1_...`, and add it to [TRACEABILITY.md](TRACEABILITY.md); a test
  fails otherwise.
- Tests use no network, no coding agent and no provider account.
- Conventional Commits in English, one logical change, at most five files.
- Do not weaken a check to make a build pass.
- New dependencies need an allowed licence (MIT, BSD, ISC, Apache-2.0) and an
  exact version.

## Add a framework pack

A pack reads one framework and lives in `internal/packs/<name>/`.

1. Write fixtures first in `testdata/<name>/`: a small project and its
   `expected.json` with the facts and gaps, citing lines. Cover what you support
   and what you do not.
2. Implement `packs.Pack` from [internal/packs/pack.go](internal/packs/pack.go):
   `Name`, `Capabilities`, `Rules`, `Detect` and `Extract`. State each
   capability as supported, partial or unsupported.
3. Put framework behaviour, such as default statuses, in `rules.yaml` with the
   version range and the documentation link.
4. Parse only. Never execute anything of the project.
5. Where something cannot be resolved, emit a gap with a reason. A skipped
   pattern without a gap is a bug.
6. Register the pack and keep framework names out of the neutral model
   (`internal/knowledge`).
7. Compare the result with real public repositories, pinned to a commit, and
   record recall and the cause of each miss in the pack's `README.md`.

A framework is advertised only once its fixtures pass.

## Report a problem

Open an issue at <https://github.com/BrayanGuerreroXD/api-witness/issues>. For a
vulnerability follow [SECURITY.md](SECURITY.md). Everyone taking part follows
the [code of conduct](CODE_OF_CONDUCT.md).
