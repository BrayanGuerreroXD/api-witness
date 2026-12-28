package main

import "strings"

const readmeText = `ApiWitness VERSION for Windows (64 bit)

apiwitness.exe          command line and MCP server
apiwitness-desktop.exe  desktop app (needs the Microsoft Edge WebView2 Runtime)

Install: unpack this folder anywhere you can write and run the programs from
it. To type "apiwitness" in any terminal, add the folder to your user PATH.

The programs are not signed. Windows SmartScreen may warn when you first start
them: compare the SHA-256 of the download with SHA256SUMS, then choose "More
info" and "Run anyway".

Remove: delete this folder. Your files stay where they are:
  %USERPROFILE%\ApiWitness       scenarios and exports (default folders)
  %APPDATA%\ApiWitness           settings
  %LOCALAPPDATA%\ApiWitness      analysis data and run history
  %APPDATA%\apiwitness-desktop.exe   browser data of the desktop app

Licence: LICENSE. Third-party software: THIRD_PARTY_NOTICES.
`

// readme is the README of the portable zip, with Windows line ends.
func readme(version string) string {
	text := strings.ReplaceAll(readmeText, "VERSION", version)
	return strings.ReplaceAll(text, "\n", "\r\n")
}
