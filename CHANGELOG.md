# Changelog

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and
versions follow [Semantic Versioning](https://semver.org/). Until 1.0 the
scenario format and the MCP tools may change.

## [0.1.0] - 2026-12-28

### Added

- Analysis of Spring MVC and WebFlux, FastAPI, NestJS and Express projects into
  facts with evidence and gaps.
- Scenario files, a runner with address policy and masked history, and Postman
  export.
- Command line, MCP server with drafts and run approvals, and a Windows desktop
  app.
- Investigations of gaps by Claude Code or OpenCode, checked before anything is
  stored, on a subscription only unless you allow more.
- Comparison of an OpenAPI file with the code.
- Linux (WSL 2, Ubuntu 24.04) build of the command line and MCP server.

- Packages: `ApiWitness.exe` (app and MCP server), and the command line for
  Windows and Linux as separate downloads.

### Known limits

- macOS is not supported. There is no Linux desktop app.
- The release files are not signed. There is no installer: the Windows app is one
  program in a zip.
- Routes were compared with source code, not with running applications.
- A comparison of an agent with and without ApiWitness found no difference in
  accuracy, on a small sample.
- No agent answer has been accepted for a gap of a real repository yet.
- Codex is not started by ApiWitness; OpenCode was not tried with a model.
- No exported collection was imported into the Postman app by hand.
