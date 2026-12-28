# Security

ApiWitness reads source code it did not write, lets coding agents work with what
it found, and sends requests with your credentials. This file says what it
protects, what it does not, and how to report a problem.

## What is protected

- **Analysing a repository runs nothing from it.** Files are only parsed. No
  build tool, script or configuration of the project is executed, and reading
  never leaves the project folder, also through symlinks and junctions.
- **Secret files are not read.** Environment files, private keys and credential
  files are never indexed or returned.
- **Agents get limited tools.** The MCP server serves one project. An agent that
  ApiWitness starts gets only the read tools and `submit_trace`, in an empty
  folder, and only after you accept it for the project.
- **Agents cannot run requests by themselves through MCP.** They ask; you
  approve one run of one scenario in one environment, in the app or a terminal.
- **Requests go where you said.** Addresses are checked when connecting, only
  loopback is allowed unless you allow the environment's host, redirects are off
  by default, and credentials are not sent to another origin.
- **Secrets are references** (`env:` or `keyring:`), and they are masked before
  anything is stored or shown.
- **The window shows text.** Source, responses and agent text are never treated
  as markup, the built page allows only its own scripts, and bidirectional
  characters are shown in code and names.
- **No telemetry.** The only network connections are your configured targets;
  an agent you start connects to its own provider.

## What is not covered

- A connected agent starts the program named in `.mcp.json` or `opencode.json`
  of the project. Whoever can write that file, or replace `ApiWitness.exe` in its
  folder, runs code as you.

- An agent with its own shell or file access is outside ApiWitness's control.
  Approvals protect the MCP route only: such an agent can call your API or the
  command line by itself.
- A local address may forward to a remote system. ApiWitness sees only the
  local address.
- Masking is best effort and does not catch every secret. It misses a secret
  under a name that says nothing, a name and value on different lines, a value
  that was hashed, compressed, split or encoded twice, and a secret typed
  literally into a scenario file.
- A malicious program running as the same Windows user can read the same files.
  If you set `APIWITNESS_HOME` outside your user profile, its files get the
  permissions of that folder.
- Exported collections and scenario files are your files. Deleting a project
  keeps them unless you select the scenarios.

## What an accepted agent trace does not prove

An accepted trace means the cited code exists and the steps connect, never that
the reasoning is right. In particular it does not prove:

- that the path runs: dead code, conditions, profiles and configuration are not
  analysed, nor which implementation is wired in;
- that the caller sends what a deeper method or an error branch returns;
- that an exception reaches its handler when something outside the cited steps
  stops it;
- that no nearer handler exists in a file that was not read;
- that a NestJS exception filter is registered;
- that a `status` method belongs to a response;
- which of several operations that share a gap the steps serve.

## Reporting a problem

Send a private report to <contact to be set by the owner>. Say what you did, what
happened and what you expected, and leave real secrets out. Please do not open a
public issue for a vulnerability before it is fixed.
