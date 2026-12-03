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
$env:GOOS = 'windows'
$env:GOARCH = 'amd64'
$previousTestPackage = $env:HCS_TF_TEST_PACKAGE
try {
    $env:HCS_TF_TEST_PACKAGE = (Resolve-Path -LiteralPath (Join-Path $workspace 'm0-poc')).Path
    & $go -C $workspace test -count=1 -run '^TestReleaseGate' -v ./cmd/hcs-tf
    if ($LASTEXITCODE -ne 0) {
        throw 'Release blocked: a required acceptance test failed'
    }
} finally {
    $env:HCS_TF_TEST_PACKAGE = $previousTestPackage
}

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
Add-Type -AssemblyName System.IO.Compression
foreach ($entry in @(
    @{ Source = (Join-Path $assets 'bundle/catalog'); Target = 'bundle/catalog' }
    @{ Source = (Join-Path $assets 'bundle/licenses'); Target = 'bundle/licenses' }
    @{ Source = (Join-Path $assets 'bundle/provider-mirror'); Target = 'bundle/provider-mirror' }
    @{ Source = (Join-Path $assets 'bundle/provider-source'); Target = 'bundle/provider-source' }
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

    # Keep each platform's Terraform within a practical Git file size.
    $terraform = if ($platform -eq 'windows_amd64') { 'terraform.exe' } else { 'terraform' }
    $runtime = Join-Path $skillRoot "bundle/bin/$platform"
    $null = New-Item -ItemType Directory -Force -Path $runtime
    $zipPath = Join-Path $workspace "dist/$platform/$terraform.zip"
    $stream = [IO.File]::Create($zipPath)
    try {
        $archive = [IO.Compression.ZipArchive]::new($stream, [IO.Compression.ZipArchiveMode]::Create, $true)
        try {
            $entry = $archive.CreateEntry($terraform, [IO.Compression.CompressionLevel]::Optimal)
            $entry.LastWriteTime = [DateTimeOffset]::new(1980, 1, 1, 0, 0, 0, [TimeSpan]::Zero)
            $inputFile = [IO.File]::OpenRead((Join-Path $assets "bundle/bin/$platform/$terraform"))
            try {
                $entryStream = $entry.Open()
                try { $inputFile.CopyTo($entryStream) }
                finally { $entryStream.Dispose() }
            }
            finally { $inputFile.Dispose() }
        }
        finally { $archive.Dispose() }
    }
    finally { $stream.Dispose() }
    Copy-Item -LiteralPath $zipPath -Destination $runtime -Force
}
foreach ($name in @('LICENSE', 'THIRD_PARTY.md')) {
    Copy-Item -LiteralPath (Join-Path $workspace $name) -Destination $skillRoot -Force
}
$reports = Join-Path $skillRoot 'reports'
$null = New-Item -ItemType Directory -Force -Path $reports
foreach ($name in @('license-report.md', 'compatibility-report.md', 'upstream-signatures.md')) {
    Copy-Item -LiteralPath (Join-Path $assets "reports/$name") -Destination $reports -Force
}
