param(
    [Parameter(Mandatory = $true)]
    [string]$Downloads
)

$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
$manifest = Get-Content -LiteralPath (Join-Path $root 'manifests/sources.json') -Raw | ConvertFrom-Json
$bundle = Join-Path $root 'bundle'
$licenses = Join-Path $bundle 'licenses'
$mirror = Join-Path $bundle 'provider-mirror/registry.terraform.io/huaweicloud/hcs'
$source = Join-Path $bundle 'provider-source'
$sourceRoot = "terraform-provider-hcs-$($manifest.hcs_provider_version)"
$sourceFile = "v$($manifest.hcs_provider_version).tar.gz"
$downloadsPath = (Resolve-Path -LiteralPath $Downloads).Path

foreach ($asset in $manifest.assets) {
    $path = Join-Path $downloadsPath $asset.file
    $actual = (Get-FileHash -LiteralPath $path -Algorithm SHA256).Hash
    if ($actual -ne $asset.sha256) {
        throw "SHA256 mismatch for $($asset.file)"
    }
}

$null = New-Item -ItemType Directory -Force -Path $mirror, $licenses, $source
Add-Type -AssemblyName System.IO.Compression.FileSystem

function Export-ZipEntry {
    param([string]$ZipName, [string]$EntryName, [string]$Target)
    $zip = [IO.Compression.ZipFile]::OpenRead((Join-Path $downloadsPath $ZipName))
    try {
        $entry = $zip.GetEntry($EntryName)
        if ($null -eq $entry) { throw "$ZipName is missing $EntryName" }
        [IO.Compression.ZipFileExtensions]::ExtractToFile($entry, $Target, $true)
    } finally {
        $zip.Dispose()
    }
}

$runtime = foreach ($platform in @('linux_amd64', 'windows_amd64')) {
    $directory = Join-Path $bundle "bin/$platform"
    $null = New-Item -ItemType Directory -Force -Path $directory
    $executable = if ($platform -eq 'windows_amd64') { 'terraform.exe' } else { 'terraform' }
    $zip = "terraform_$($manifest.terraform_version)_$platform.zip"
    Export-ZipEntry $zip $executable (Join-Path $directory $executable)
    Export-ZipEntry $zip 'LICENSE.txt' (Join-Path $licenses "terraform-$platform-LICENSE.txt")

    $providerZip = "terraform-provider-hcs_$($manifest.hcs_provider_version)_$platform.zip"
    Copy-Item -LiteralPath (Join-Path $downloadsPath $providerZip) -Destination $mirror -Force
    "bin/$platform/$executable"
    "provider-mirror/registry.terraform.io/huaweicloud/hcs/$providerZip"
}

Export-ZipEntry "terraform-provider-hcs_$($manifest.hcs_provider_version)_windows_amd64.zip" `
    'LICENSE' (Join-Path $licenses 'hcs-LICENSE')
Copy-Item -LiteralPath (Join-Path $downloadsPath $sourceFile) -Destination (Join-Path $source "$sourceRoot.tar.gz") -Force
$sdkPath = "$sourceRoot/huaweicloudstack/sdk/huaweicloud/LICENSE"
$sdkLicense = & tar.exe -xOf (Join-Path $downloadsPath $sourceFile) $sdkPath
if ($LASTEXITCODE -ne 0) { throw "Source archive is missing $sdkPath" }
$sdkLicense | Set-Content -LiteralPath (Join-Path $licenses 'hcs-sdk-APACHE-LICENSE.txt') -Encoding Ascii

$entries = foreach ($path in $runtime) {
    $hash = (Get-FileHash -LiteralPath (Join-Path $bundle $path) -Algorithm SHA256).Hash.ToLowerInvariant()
    "$hash  $path"
}
[IO.File]::WriteAllText((Join-Path $root 'manifests/runtime.sha256'), (($entries -join "`n") + "`n"))
Write-Output "Prepared and verified $bundle"
