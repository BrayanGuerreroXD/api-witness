# ApiWitness

ApiWitness will read the source code of an API project and turn it into API
scenarios backed by evidence: what each endpoint expects, where in the code that
comes from, and what is still unknown. It is planned as a command line tool, an
MCP server and a desktop app.

**Status: early development, nothing usable yet.** The binary only reports its
version.

## Build

Requires Go 1.27 or later. No C compiler is needed.

```sh
go build -o bin/apiwitness.exe ./cmd/apiwitness
go run ./internal/devtools/check
```

The second command runs formatting, vet, build and test checks.

## Licence

[MIT](LICENSE)
