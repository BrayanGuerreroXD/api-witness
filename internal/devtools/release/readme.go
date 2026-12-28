package main

import "strings"

const appReadme = `ApiWitness VERSION for Windows (64 bit)

ApiWitness.exe  the desktop app, and the MCP server that coding agents start

Unpack this folder anywhere you can write and start ApiWitness.exe. Nothing is
installed and no administrator rights are needed. The app needs the Microsoft
Edge WebView2 Runtime, which current Windows has.

To connect a coding agent: open the project, then Settings, "Connect an agent to
this project". The path of ApiWitness.exe is stored there, so connect again if
you move it.

UNSIGNED

Remove: delete this folder. Your files stay where they are:
  %USERPROFILE%\ApiWitness       scenarios and exports (default folders)
  %APPDATA%\ApiWitness           settings
  %LOCALAPPDATA%\ApiWitness      analysis data and run history
  %APPDATA%\ApiWitness.exe       browser data of the window
Also .mcp.json or opencode.json of the projects you connected, and the secrets
named ApiWitness in Windows Credential Manager.

Licence: LICENSE. Third-party software: THIRD_PARTY_NOTICES.
`

const cliReadme = `ApiWitness VERSION command line for Windows (64 bit)

apiwitness.exe  the command line and MCP server, for people who want commands.
The desktop app is a separate download and uses the same data.

Unpack this folder anywhere you can write. To type "apiwitness" in any
terminal, add the folder to your user PATH.

UNSIGNED

Remove: delete this folder. Your files stay where they are:
  %USERPROFILE%\ApiWitness       scenarios and exports (default folders)
  %APPDATA%\ApiWitness           settings
  %LOCALAPPDATA%\ApiWitness      analysis data and run history
Also .mcp.json or opencode.json of the projects you connected, and the secrets
named ApiWitness in Windows Credential Manager.

Licence: LICENSE. Third-party software: THIRD_PARTY_NOTICES.
`

const unsigned = `The programs are not signed. Windows SmartScreen may warn when you first start
them: compare the SHA-256 of the download with SHA256SUMS, then choose "More
info" and "Run anyway".`

// readme is the README of a Windows zip, with Windows line ends.
func readme(text, version string) string {
	text = strings.NewReplacer("VERSION", version, "UNSIGNED", unsigned).Replace(text)
	return strings.ReplaceAll(text, "\n", "\r\n")
}
