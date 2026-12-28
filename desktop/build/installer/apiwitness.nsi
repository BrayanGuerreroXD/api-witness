; Per-user installer of ApiWitness: no administrator rights. Built by
; go run ./internal/devtools/release -nsis <makensis>, which defines VERSION,
; VERSION_QUAD, STAGE and OUTFILE.

Unicode true
ManifestDPIAware true
RequestExecutionLevel user
SetCompressor /SOLID lzma

!include "MUI2.nsh"
!include "LogicLib.nsh"
!include "WinMessages.nsh"

!define APP "ApiWitness"
!define APP_KEY "Software\ApiWitness"
!define UNINSTALL_KEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\ApiWitness"
!define WEBVIEW2_CLIENT "Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}"
!define WEBVIEW2_PAGE "https://developer.microsoft.com/microsoft-edge/webview2/"
!define POWERSHELL "$SYSDIR\WindowsPowerShell\v1.0\powershell.exe"

Name "${APP} ${VERSION}"
OutFile "${OUTFILE}"
InstallDir "$LOCALAPPDATA\Programs\ApiWitness"
InstallDirRegKey HKCU "${APP_KEY}" "InstallDir"

!define MUI_ICON "..\icon.ico"
!define MUI_UNICON "..\icon.ico"
!define MUI_ABORTWARNING
!define MUI_FINISHPAGE_RUN "$INSTDIR\apiwitness-desktop.exe"

!insertmacro MUI_PAGE_LICENSE "${STAGE}\LICENSE"
!insertmacro MUI_PAGE_COMPONENTS
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "English"

VIProductVersion "${VERSION_QUAD}"
VIAddVersionKey /LANG=${LANG_ENGLISH} "ProductName" "${APP}"
VIAddVersionKey /LANG=${LANG_ENGLISH} "ProductVersion" "${VERSION}"
VIAddVersionKey /LANG=${LANG_ENGLISH} "FileVersion" "${VERSION}"
VIAddVersionKey /LANG=${LANG_ENGLISH} "FileDescription" "${APP} installer"
VIAddVersionKey /LANG=${LANG_ENGLISH} "LegalCopyright" "MIT License"

; A running program cannot be replaced or removed. Opening it for writing
; fails while it runs.
!macro ProgramsClosed un
Function ${un}CheckClosed
  StrCpy $1 "apiwitness-desktop.exe"
  Call ${un}CheckFile
  StrCpy $1 "apiwitness.exe"
  Call ${un}CheckFile
FunctionEnd

Function ${un}CheckFile
  ${IfNot} ${FileExists} "$INSTDIR\$1"
    Return
  ${EndIf}
  retry:
  ClearErrors
  FileOpen $0 "$INSTDIR\$1" a
  ${If} ${Errors}
    MessageBox MB_RETRYCANCEL|MB_ICONEXCLAMATION "$1 is running. Close it, then choose Retry. A coding agent may be running it as an MCP server." /SD IDCANCEL IDRETRY retry
    SetErrorLevel 2
    Abort "$1 is running."
  ${EndIf}
  FileClose $0
FunctionEnd
!macroend
!insertmacro ProgramsClosed ""
!insertmacro ProgramsClosed "un."

!macro BroadcastEnvironment
  SendMessage ${HWND_BROADCAST} ${WM_WININICHANGE} 0 "STR:Environment" /TIMEOUT=5000
!macroend

Section "ApiWitness (desktop app and command line)" SecMain
  SectionIn RO
  Call CheckClosed
  SetOutPath "$INSTDIR"
  File "${STAGE}\apiwitness.exe"
  File "${STAGE}\apiwitness-desktop.exe"
  File "${STAGE}\LICENSE"
  File "${STAGE}\THIRD_PARTY_NOTICES"
  File "path.ps1"
  WriteUninstaller "$INSTDIR\uninstall.exe"
  CreateShortcut "$SMPROGRAMS\ApiWitness.lnk" "$INSTDIR\apiwitness-desktop.exe"

  WriteRegStr HKCU "${APP_KEY}" "InstallDir" "$INSTDIR"
  WriteRegStr HKCU "${UNINSTALL_KEY}" "DisplayName" "${APP}"
  WriteRegStr HKCU "${UNINSTALL_KEY}" "DisplayVersion" "${VERSION}"
  WriteRegStr HKCU "${UNINSTALL_KEY}" "Publisher" "${APP}"
  WriteRegStr HKCU "${UNINSTALL_KEY}" "DisplayIcon" "$INSTDIR\apiwitness-desktop.exe"
  WriteRegStr HKCU "${UNINSTALL_KEY}" "InstallLocation" "$INSTDIR"
  WriteRegStr HKCU "${UNINSTALL_KEY}" "UninstallString" '"$INSTDIR\uninstall.exe"'
  WriteRegStr HKCU "${UNINSTALL_KEY}" "QuietUninstallString" '"$INSTDIR\uninstall.exe" /S'
  WriteRegDWORD HKCU "${UNINSTALL_KEY}" "NoModify" 1
  WriteRegDWORD HKCU "${UNINSTALL_KEY}" "NoRepair" 1
SectionEnd

Section /o "Add the apiwitness command to my PATH" SecPath
  nsExec::ExecToLog '"${POWERSHELL}" -NoProfile -NonInteractive -ExecutionPolicy Bypass -File "$INSTDIR\path.ps1" -Action add -Directory "$INSTDIR"'
  Pop $0
  ${If} $0 == 0
    ; Remembered so that uninstalling removes only what was added here.
    WriteRegDWORD HKCU "${APP_KEY}" "AddedToPath" 1
    !insertmacro BroadcastEnvironment
  ${ElseIf} $0 != 3
    MessageBox MB_OK|MB_ICONEXCLAMATION "PATH could not be changed. Add this folder by hand: $INSTDIR" /SD IDOK
  ${EndIf}
SectionEnd

!insertmacro MUI_FUNCTION_DESCRIPTION_BEGIN
  !insertmacro MUI_DESCRIPTION_TEXT ${SecMain} "Both programs, a Start menu entry and the uninstaller."
  !insertmacro MUI_DESCRIPTION_TEXT ${SecPath} "Lets you type apiwitness in any new terminal. Changes only your user PATH."
!insertmacro MUI_FUNCTION_DESCRIPTION_END

; The desktop app needs the WebView2 Runtime. The installer only explains how to
; get it; it never downloads anything.
Function .onInit
  SetRegView 32
  ReadRegStr $0 HKLM "SOFTWARE\${WEBVIEW2_CLIENT}" "pv"
  ${If} $0 == ""
  ${OrIf} $0 == "0.0.0.0"
    ReadRegStr $0 HKCU "Software\${WEBVIEW2_CLIENT}" "pv"
  ${EndIf}
  SetRegView lastused
  ${If} $0 == ""
  ${OrIf} $0 == "0.0.0.0"
    MessageBox MB_YESNO|MB_ICONINFORMATION "The Microsoft Edge WebView2 Runtime is not installed. The ApiWitness desktop app needs it; the command line works without it.$\r$\n$\r$\nOpen Microsoft's download page now? Installation continues either way.$\r$\n${WEBVIEW2_PAGE}" /SD IDNO IDNO done
    ExecShell "open" "${WEBVIEW2_PAGE}"
    done:
  ${EndIf}
FunctionEnd

Section "Uninstall"
  Call un.CheckClosed

  ReadRegDWORD $0 HKCU "${APP_KEY}" "AddedToPath"
  ${If} $0 == 1
    nsExec::ExecToLog '"${POWERSHELL}" -NoProfile -NonInteractive -ExecutionPolicy Bypass -File "$INSTDIR\path.ps1" -Action remove -Directory "$INSTDIR"'
    Pop $0
    !insertmacro BroadcastEnvironment
  ${EndIf}

  ; Named files only, never a recursive delete of the install folder.
  Delete "$INSTDIR\apiwitness.exe"
  Delete "$INSTDIR\apiwitness-desktop.exe"
  Delete "$INSTDIR\LICENSE"
  Delete "$INSTDIR\THIRD_PARTY_NOTICES"
  Delete "$INSTDIR\path.ps1"
  Delete "$INSTDIR\uninstall.exe"
  RMDir "$INSTDIR"
  Delete "$SMPROGRAMS\ApiWitness.lnk"
  DeleteRegKey HKCU "${UNINSTALL_KEY}"
  DeleteRegKey HKCU "${APP_KEY}"

  MessageBox MB_YESNO|MB_ICONQUESTION|MB_DEFBUTTON2 "Also delete the ApiWitness settings, analysis data and run history?$\r$\n$\r$\nScenarios and exports are kept in every case:$\r$\n- $PROFILE\ApiWitness$\r$\n- any folder you chose with scenarios-dir or exports-dir$\r$\n- the folder named by APIWITNESS_HOME, if you use it$\r$\nSecrets in Windows Credential Manager are kept too." /SD IDNO IDNO keep
  Call un.DeleteData
  keep:
SectionEnd

; Deletes the files ApiWitness writes, by name, and folders only once empty, so
; that a scenario folder placed among them survives.
Function un.DeleteData
  Delete "$APPDATA\ApiWitness\config.yaml"
  Delete "$APPDATA\ApiWitness\config.yaml.lock"
  Delete "$APPDATA\ApiWitness\config.yaml.lock.gate"
  Delete "$APPDATA\ApiWitness\config.yaml.*.tmp"
  RMDir "$APPDATA\ApiWitness"

  FindFirst $0 $1 "$LOCALAPPDATA\ApiWitness\projects\*"
  ${DoWhile} $1 != ""
    ${If} $1 != "."
    ${AndIf} $1 != ".."
      Delete "$LOCALAPPDATA\ApiWitness\projects\$1\apiwitness.db"
      Delete "$LOCALAPPDATA\ApiWitness\projects\$1\apiwitness.db-wal"
      Delete "$LOCALAPPDATA\ApiWitness\projects\$1\apiwitness.db-shm"
      Delete "$LOCALAPPDATA\ApiWitness\projects\$1\apiwitness.db-journal"
      Delete "$LOCALAPPDATA\ApiWitness\projects\$1\apiwitness.db.v*.bak"
      Delete "$LOCALAPPDATA\ApiWitness\projects\$1\apiwitness.db.v*.bak-journal"
      RMDir "$LOCALAPPDATA\ApiWitness\projects\$1"
    ${EndIf}
    FindNext $0 $1
  ${Loop}
  FindClose $0
  RMDir "$LOCALAPPDATA\ApiWitness\projects"

  ; What an investigation that was killed leaves behind. The three folders
  ; removed with their content are made by ApiWitness for one run and hold
  ; only what the agent program wrote.
  FindFirst $0 $1 "$LOCALAPPDATA\ApiWitness\investigations\run-*"
  ${DoWhile} $1 != ""
    Delete "$LOCALAPPDATA\ApiWitness\investigations\$1\control\investigation.json"
    Delete "$LOCALAPPDATA\ApiWitness\investigations\$1\control\model"
    Delete "$LOCALAPPDATA\ApiWitness\investigations\$1\control\results.jsonl"
    Delete "$LOCALAPPDATA\ApiWitness\investigations\$1\control\mcp.json"
    RMDir /r "$LOCALAPPDATA\ApiWitness\investigations\$1\control\config"
    RMDir /r "$LOCALAPPDATA\ApiWitness\investigations\$1\control\home"
    RMDir "$LOCALAPPDATA\ApiWitness\investigations\$1\control"
    RMDir /r "$LOCALAPPDATA\ApiWitness\investigations\$1\work"
    RMDir "$LOCALAPPDATA\ApiWitness\investigations\$1"
    FindNext $0 $1
  ${Loop}
  FindClose $0
  RMDir "$LOCALAPPDATA\ApiWitness\investigations"
  Delete "$LOCALAPPDATA\ApiWitness\investigation.lock"
  Delete "$LOCALAPPDATA\ApiWitness\doctor-*.tmp"
  RMDir "$LOCALAPPDATA\ApiWitness"

  ; The browser profile of the desktop window.
  RMDir /r "$APPDATA\apiwitness-desktop.exe"
FunctionEnd
