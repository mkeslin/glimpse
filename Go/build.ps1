#Requires -Version 5.1
$ErrorActionPreference = "Stop"
Set-StrictMode -Version Latest

$Root = Split-Path -Parent $MyInvocation.MyCommand.Path
Set-Location $Root

if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
    throw "Go is not on PATH. Install Go 1.27.4 or newer, then reopen the shell."
}

$Dist = Join-Path $Root "dist"
if (Test-Path $Dist) {
    Remove-Item $Dist -Recurse -Force
}
New-Item -ItemType Directory -Path $Dist | Out-Null

$env:CGO_ENABLED = "0"

$Targets = @(
    @{ OS = "windows"; Arch = "amd64"; Name = "Glimpse-Windows-x64.exe" },
    @{ OS = "windows"; Arch = "arm64"; Name = "Glimpse-Windows-arm64.exe" },
    @{ OS = "darwin"; Arch = "arm64"; Name = "Glimpse-Mac-AppleSilicon" },
    @{ OS = "darwin"; Arch = "amd64"; Name = "Glimpse-Mac-Intel" },
    @{ OS = "linux"; Arch = "amd64"; Name = "Glimpse-Linux-x64" }
)

foreach ($Target in $Targets) {
    $env:GOOS = $Target.OS
    $env:GOARCH = $Target.Arch
    $Output = Join-Path $Dist $Target.Name
    Write-Host "Building $($Target.Name)"
    & go build -trimpath -buildvcs=false -ldflags="-s -w" -o $Output .
    if ($LASTEXITCODE -ne 0) {
        throw "Build failed for $($Target.Name)"
    }
}

Remove-Item Env:GOOS -ErrorAction SilentlyContinue
Remove-Item Env:GOARCH -ErrorAction SilentlyContinue

Write-Host "Archiving"
& go run -trimpath ./cmd/archive $Dist
if ($LASTEXITCODE -ne 0) {
    throw "Archive step failed"
}

Write-Host ""
Get-ChildItem $Dist | Sort-Object Name | ForEach-Object {
    "{0,12:N0}  {1}" -f $_.Length, $_.Name
}
