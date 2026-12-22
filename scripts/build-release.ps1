$ErrorActionPreference = "Stop"
$Root = Split-Path -Parent $PSScriptRoot
Set-Location $Root
New-Item -ItemType Directory -Force -Path dist | Out-Null

$targets = @(
  @{ GOOS = "windows"; GOARCH = "amd64"; Out = "dist/langame-windows-amd64.exe" },
  @{ GOOS = "linux";   GOARCH = "amd64"; Out = "dist/langame-linux-amd64" },
  @{ GOOS = "linux";   GOARCH = "arm64"; Out = "dist/langame-linux-arm64" },
  @{ GOOS = "darwin";  GOARCH = "amd64"; Out = "dist/langame-darwin-amd64" },
  @{ GOOS = "darwin";  GOARCH = "arm64"; Out = "dist/langame-darwin-arm64" }
)

foreach ($t in $targets) {
  $env:GOOS = $t.GOOS
  $env:GOARCH = $t.GOARCH
  $env:CGO_ENABLED = "0"
  Write-Host "Building $($t.Out)"
  go build -o $t.Out ./cmd/langame
}

Remove-Item Env:GOOS -ErrorAction SilentlyContinue
Remove-Item Env:GOARCH -ErrorAction SilentlyContinue
Remove-Item Env:CGO_ENABLED -ErrorAction SilentlyContinue
Write-Host "Done."
