# Adds a folder to the PATH of the current user, or removes it. The installer
# and the uninstaller run this because NSIS cuts long strings, which would
# damage a long PATH.
#
# Exit code 0: PATH was changed. 3: nothing to change. Anything else: failed.
# With -Current the new value is only printed and the registry is not touched.
param(
    [Parameter(Mandatory)][ValidateSet('add', 'remove')][string]$Action,
    [Parameter(Mandatory)][string]$Directory,
    [string]$Current
)
$ErrorActionPreference = 'Stop'

function Get-NewPath([string]$Old) {
    $wanted = $Directory.TrimEnd('\')
    $entries = @($Old -split ';' | Where-Object { $_ -ne '' })
    $others = @($entries | Where-Object { $_.TrimEnd('\') -ine $wanted })
    $present = $others.Count -ne $entries.Count
    if ($Action -eq 'add') {
        if ($present) { return $Old }
        return (@($entries) + $Directory) -join ';'
    }
    if (-not $present) { return $Old }
    return $others -join ';'
}

if ($PSBoundParameters.ContainsKey('Current')) {
    Write-Output (Get-NewPath $Current)
    exit 0
}

$key = [Microsoft.Win32.Registry]::CurrentUser.OpenSubKey('Environment', $true)
# Unexpanded, so that entries such as %USERPROFILE%\bin stay as written.
$old = [string]$key.GetValue('Path', '', [Microsoft.Win32.RegistryValueOptions]::DoNotExpandEnvironmentNames)
$new = Get-NewPath $old
if ($new -ceq $old) { exit 3 }
$kind = [Microsoft.Win32.RegistryValueKind]::ExpandString
if ($key.GetValueNames() -contains 'Path') { $kind = $key.GetValueKind('Path') }
$key.SetValue('Path', $new, $kind)
$key.Close()
exit 0
