# Contributing

## Set up

Go 1.27, and for the desktop app Node 24 and pnpm 12. No C compiler is needed.

```sh
git clone https://github.com/BrayanGuerreroXD/api-witness
cd api-witness
go run ./internal/devtools/check
```

Nothing checks your change on another machine: before you hand it over, run these
in order.

```sh
pnpm --dir desktop/frontend install --frozen-lockfile
go run ./internal/devtools/check
go tool "-modfile=tools/go.mod" golangci-lint run ./...
go tool "-modfile=tools/go.mod" govulncheck ./...
go run ./internal/devtools/licenses
pnpm --dir desktop/frontend run e2e
npm --prefix internal/devtools/newman ci
go test -C internal/devtools/newman -tags newman .
```

The check runs formatting, vet, build, tests, and the lint, type check and tests
of the window. On Linux set `GOFLAGS=-tags=purego`.

## Making a release

1. Run the checks above on a clean tree; date the version in `CHANGELOG.md`.
2. `go run ./internal/devtools/release -version 0.1.0`
3. `go test -tags packaged ./internal/devtools/release` (starts the programs).
4. `git tag v0.1.0` and `git push origin v0.1.0`.
5. Open the address in `dist/release-link.txt`; without that file, open a new
   release on GitHub and paste `dist/RELEASE_NOTES.md`.
6. Attach from `dist/`: the `.exe`, the `.zip`, the `.tar.gz`,
   `THIRD_PARTY_NOTICES.txt` and `SHA256SUMS`.
7. Publish.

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
