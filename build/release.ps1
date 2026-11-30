param(
    [Parameter(Mandatory = $true)]
    [ValidatePattern('^[0-9A-Za-z][0-9A-Za-z._-]*$')]
    [string]$Version,

    [string]$OutputDirectory = 'dist/releases'
)

$ErrorActionPreference = 'Stop'
$workspace = (Resolve-Path (Join-Path $PSScriptRoot '..')).Path
$outputRoot = if ([IO.Path]::IsPathRooted($OutputDirectory)) {
    $OutputDirectory
} else {
    Join-Path $workspace $OutputDirectory
}
$go = Join-Path $workspace '.dev/go/bin/go.exe'
if (-not (Test-Path -LiteralPath $go -PathType Leaf)) {
    $command = Get-Command go.exe -ErrorAction Stop
    $go = $command.Source
}

$env:GOCACHE = Join-Path $workspace '.dev/gocache'
$env:GOMODCACHE = Join-Path $workspace '.dev/modules'
$null = New-Item -ItemType Directory -Force -Path $env:GOCACHE, $env:GOMODCACHE
$env:GOTOOLCHAIN = 'local'
foreach ($platform in @('windows_amd64', 'linux_amd64')) {
    $os, $architecture = $platform.Split('_')
    $env:GOOS = $os
    $env:GOARCH = $architecture
    $name = if ($os -eq 'windows') { 'hcs-tf.exe' } else { 'hcs-tf' }
    $destination = Join-Path $workspace "dist/$platform/$name"
    & $go -C $workspace build -ldflags "-X main.Version=$Version" -o $destination ./cmd/hcs-tf
    if ($LASTEXITCODE -ne 0) {
        throw "Failed to build hcs-tf for $platform"
    }
}

$releaseToolDirectory = Join-Path $workspace '.dev/tools'
$null = New-Item -ItemType Directory -Force -Path $releaseToolDirectory
$env:GOOS = 'windows'
$env:GOARCH = 'amd64'
$releaseTool = Join-Path $releaseToolDirectory 'hcs-release.exe'
& $go -C $workspace build -o $releaseTool ./cmd/hcs-release
if ($LASTEXITCODE -ne 0) {
    throw 'Failed to build hcs-release'
}

foreach ($platform in @('windows_amd64', 'linux_amd64')) {
    & $releaseTool --workspace $workspace --out $outputRoot --platform $platform --version $Version --json
    if ($LASTEXITCODE -ne 0) {
        throw "Failed to package $platform"
    }
}
