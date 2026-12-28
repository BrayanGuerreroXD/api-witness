# Desktop app (Windows)

The app is one program, `ApiWitness_<version>_windows_x64.exe`: nothing is
installed. It is
also the MCP server that coding agents start. It and the separate command line
use the same data, so what one analyses or
changes shows in the other. There is no desktop app for Linux or macOS in
version 0.1.0.

## Open a project

Start the app and choose **Open a folder**. The folder is analysed; nothing in
it is run or changed. Projects you analysed before are listed, and you can
cancel a running analysis.

## Screens

| Screen | For |
|---|---|
| Overview | Frameworks found, counts of operations and gaps |
| API | Operations and their facts. Select a fact to see the file and lines |
| Scenarios | Write, edit (form or YAML), run and export scenarios; approve drafts of agents |
| Runs | Past runs, with each request, response and assertion |
| Settings | Scenario folder, environments, secrets, editor, theme, history, agents and billing |
| Approvals | Run requests of agents: see what would be sent, type the code, approve or reject |

The **API description** view of the API screen compares an
[OpenAPI file](openapi.md) with the code.

## Connect a coding agent

**Settings**, **Connect an agent to this project**. For Claude Code and OpenCode
the app shows the entry and the file of the project it changes, and writes it
only after you confirm. For Codex it shows the text to copy. The path of
the program is stored: after moving it or changing to a new version, connect
again. The app
says when a stored program no longer exists.

## Gaps and investigations

A gap names something the reader could not settle. **Investigate** shows which
agents can be started, who pays and what is sent, and starts nothing before you
accept. A gap that depends on the code of a library offers no investigation.

![A gap and the labels of the outcomes](images/gap-and-labels.png)

## Run results

![A finished run with the evidence of an assertion](images/run-result.png)

## Notes

- The window does not look for changes while it is minimised.
- A new scenario gives each step its own `{{$randomEmail}}`. When a later step
  must use the same address, for example a login, make it one variable.
- To build the app see [desktop/README.md](../desktop/README.md).
