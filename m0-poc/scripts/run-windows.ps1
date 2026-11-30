$ErrorActionPreference = 'Stop'

$root = Split-Path -Parent $PSScriptRoot
$bundle = Join-Path $root 'bundle'
$reportDir = Join-Path $root 'reports'
$runDir = Join-Path $reportDir ('windows-' + [guid]::NewGuid().ToString('N'))
$null = New-Item -ItemType Directory -Path $runDir -Force
$terraform = Join-Path $bundle 'bin/windows_amd64/terraform.exe'
$mirror = Join-Path $bundle 'provider-mirror'
$config = Join-Path $runDir 'terraform.rc'
$provider = 'registry.terraform.io/huaweicloud/hcs'
$utf8 = New-Object System.Text.UTF8Encoding($false)
$steps = New-Object 'System.Collections.Generic.List[object]'

function Invoke-Terraform {
    param([string]$Name, [string]$Directory, [string[]]$Arguments)

    $info = New-Object System.Diagnostics.ProcessStartInfo
    $info.FileName = $terraform
    $info.Arguments = $Arguments -join ' '
    $info.WorkingDirectory = $Directory
    $info.UseShellExecute = $false
    $info.RedirectStandardOutput = $true
    $info.RedirectStandardError = $true
    $info.CreateNoWindow = $true
    foreach ($key in @($info.EnvironmentVariables.Keys)) {
        if ($key -match '^(TF_|HCS_|HW_|HCLOUD_|HUAWEICLOUD_|OS_|(HTTP|HTTPS|ALL|NO)_PROXY$)') {
            $info.EnvironmentVariables.Remove($key)
        }
    }
    $info.EnvironmentVariables['TF_CLI_CONFIG_FILE'] = $config
    $info.EnvironmentVariables['TF_IN_AUTOMATION'] = '1'
    $info.EnvironmentVariables['CHECKPOINT_DISABLE'] = '1'

    $process = [System.Diagnostics.Process]::Start($info)
    try {
        $stdout = $process.StandardOutput.ReadToEndAsync()
        $stderr = $process.StandardError.ReadToEndAsync()
        $process.WaitForExit()
        [IO.File]::WriteAllText((Join-Path $runDir "$Name.out"), $stdout.Result, $utf8)
        [IO.File]::WriteAllText((Join-Path $runDir "$Name.err"), $stderr.Result, $utf8)
        $steps.Add(@{ name = $Name; exit_code = $process.ExitCode })
        if ($process.ExitCode -ne 0) {
            throw "$Name exited with $($process.ExitCode). See $runDir."
        }
    } finally {
        $process.Dispose()
    }
}

$status = 'failed'
$failure = $null
try {
    $expectedFiles = @(
        'bin/windows_amd64/terraform.exe',
        'provider-mirror/registry.terraform.io/huaweicloud/hcs/terraform-provider-hcs_2.4.29_windows_amd64.zip'
    )
    $expectedHashes = @{}
    foreach ($line in Get-Content -LiteralPath (Join-Path $root 'manifests/runtime.sha256')) {
        $hash, $path = $line -split '\s+', 2
        $expectedHashes[$path] = $hash
    }
    foreach ($path in $expectedFiles) {
        $actual = (Get-FileHash -LiteralPath (Join-Path $bundle $path) -Algorithm SHA256).Hash
        if ($actual -ne $expectedHashes[$path]) {
            throw "SHA256 mismatch for $path"
        }
    }
    $steps.Add(@{ name = 'runtime_sha256'; exit_code = 0 })

    $mirrorHcl = $mirror.Replace('\', '/').Replace('"', '\"').Replace('${', '$${').Replace('%{', '%%{')
    $cliConfig = @"
disable_checkpoint = true
provider_installation {
  filesystem_mirror {
    path    = "$mirrorHcl"
    include = ["$provider"]
  }
}
"@
    [IO.File]::WriteAllText($config, $cliConfig, $utf8)

    Invoke-Terraform 'version' $runDir @('version', '-json')
    $version = Get-Content -LiteralPath (Join-Path $runDir 'version.out') -Raw | ConvertFrom-Json
    if ($version.terraform_version -ne '1.17.1' -or $version.platform -ne 'windows_amd64') {
        throw 'Unexpected Terraform version or platform.'
    }
    foreach ($fixture in @('vpc', 'subnet')) {
        $fixtureDir = Join-Path $runDir $fixture
        Copy-Item -LiteralPath (Join-Path $root "fixtures/$fixture") -Destination $fixtureDir -Recurse
        Invoke-Terraform "$fixture-init" $fixtureDir @('init', '-backend=false', '-input=false', '-no-color')
        if ($fixture -eq 'vpc') {
            Invoke-Terraform 'hcs-schema' $fixtureDir @('providers', 'schema', '-json')
            $schema = Get-Content -LiteralPath (Join-Path $runDir 'hcs-schema.out') -Raw | ConvertFrom-Json
            $resources = $schema.provider_schemas.$provider.resource_schemas
            if (-not $resources.hcs_vpc -or -not $resources.hcs_vpc_subnet) {
                throw 'The Provider schema must contain both HCS networking resources.'
            }
        }
        Invoke-Terraform "$fixture-fmt" $fixtureDir @('fmt', '-check', '-diff', '-no-color')
        Invoke-Terraform "$fixture-validate" $fixtureDir @('validate', '-json', '-no-color')
        Invoke-Terraform "$fixture-test" $fixtureDir @('test', '-json', '-no-color', '-filter=mock.tftest.hcl')
        $events = Get-Content -LiteralPath (Join-Path $runDir "$fixture-test.out") | ForEach-Object { ConvertFrom-Json $_ }
        $summary = $events | Where-Object type -eq 'test_summary'
        if ($summary.test_summary.passed -ne 1) {
            throw "Expected one passing mock plan for $fixture."
        }
    }
    $status = 'passed'
} catch {
    $failure = $_.Exception.Message
    throw
} finally {
    $report = @{
        status = $status
        failure = $failure
        platform = 'windows_amd64'
        os_version = [Environment]::OSVersion.Version.ToString()
        terraform_version = '1.17.1'
        hcs_provider_version = '2.4.29'
        evidence_directory = Split-Path -Leaf $runDir
        steps = @($steps.ToArray())
    }
    [IO.File]::WriteAllText((Join-Path $reportDir 'windows-test-report.json'), ($report | ConvertTo-Json -Depth 5), $utf8)
}
Write-Output "M0 passed. Evidence: $runDir"
