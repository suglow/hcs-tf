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

$skillRoot = Join-Path $workspace 'skill'
$assets = Join-Path $workspace 'm0-poc'
foreach ($entry in @(
    @{ Source = (Join-Path $assets 'bundle'); Target = 'bundle' }
    @{ Source = (Join-Path $assets 'manifests'); Target = 'manifests' }
    @{ Source = (Join-Path $workspace 'examples'); Target = 'examples' }
)) {
    $target = Join-Path $skillRoot $entry.Target
    $null = New-Item -ItemType Directory -Force -Path $target
    Get-ChildItem -LiteralPath $entry.Source -Force |
        Copy-Item -Destination $target -Recurse -Force
}
foreach ($platform in @('windows_amd64', 'linux_amd64')) {
    $target = Join-Path $skillRoot "bin/$platform"
    $null = New-Item -ItemType Directory -Force -Path $target
    $name = if ($platform -eq 'windows_amd64') { 'hcs-tf.exe' } else { 'hcs-tf' }
    Copy-Item -LiteralPath (Join-Path $workspace "dist/$platform/$name") -Destination $target -Force
}
foreach ($name in @('LICENSE', 'THIRD_PARTY.md')) {
    Copy-Item -LiteralPath (Join-Path $workspace $name) -Destination $skillRoot -Force
}
$reports = Join-Path $skillRoot 'reports'
$null = New-Item -ItemType Directory -Force -Path $reports
foreach ($name in @('license-report.md', 'compatibility-report.md', 'upstream-signatures.md')) {
    Copy-Item -LiteralPath (Join-Path $assets "reports/$name") -Destination $reports -Force
}
