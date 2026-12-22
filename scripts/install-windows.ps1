$ErrorActionPreference = "Stop"

$Root = Split-Path -Parent $PSScriptRoot
$Bin = Join-Path $Root "dist\langame-windows-amd64.exe"
if (-not (Test-Path $Bin)) {
  $Bin = Join-Path $Root "langame.exe"
}
if (-not (Test-Path $Bin)) {
  throw "Binary not found. Build first: go build -o langame.exe ./cmd/langame"
}

$InstallDir = Join-Path $env:LOCALAPPDATA "LanGame"
$ModsDir = Join-Path $InstallDir "mods"
New-Item -ItemType Directory -Force -Path $InstallDir,$ModsDir | Out-Null
Copy-Item -Force $Bin (Join-Path $InstallDir "LanGame.exe")
if (Test-Path (Join-Path $Root "mods")) {
  Copy-Item -Recurse -Force (Join-Path $Root "mods\*") $ModsDir -ErrorAction SilentlyContinue
}

$StartMenu = Join-Path $env:APPDATA "Microsoft\Windows\Start Menu\Programs"
$ShortcutPath = Join-Path $StartMenu "LanGame.lnk"
$Wsh = New-Object -ComObject WScript.Shell
$Shortcut = $Wsh.CreateShortcut($ShortcutPath)
$Shortcut.TargetPath = Join-Path $InstallDir "LanGame.exe"
$Shortcut.WorkingDirectory = $InstallDir
$Shortcut.Description = "LanGame"
$Shortcut.Save()

Write-Host "Installed LanGame to $InstallDir"
Write-Host "Start Menu shortcut: $ShortcutPath"
