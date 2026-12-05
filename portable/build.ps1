param([string]$OutputPath = (Join-Path $PWD 'CRM.exe'))

$ErrorActionPreference = 'Stop'
Set-StrictMode -Version Latest
Add-Type -AssemblyName System.IO.Compression.FileSystem

$repo = Split-Path -Parent $PSScriptRoot
$destination = $ExecutionContext.SessionState.Path.GetUnresolvedProviderPathFromPSPath($OutputPath)
$cache = Join-Path $env:TEMP 'CRM-portable-source'
New-Item -ItemType Directory -Force $cache | Out-Null

function Get-Archive($Name, $Url, $ExpectedHash) {
    $path = Join-Path $cache $Name
    if (-not (Test-Path -LiteralPath $path) -or (Get-FileHash -LiteralPath $path).Hash -ne $ExpectedHash) {
        $download = "$path.download"
        & curl.exe --fail --silent --show-error --location --output $download $Url
        if ($LASTEXITCODE -ne 0) { throw "Download failed: $Url" }
        if ((Get-FileHash -LiteralPath $download).Hash -ne $ExpectedHash) { throw "SHA-256 mismatch: $Url" }
        [IO.File]::Copy($download, $path, $true)
        Remove-Item -LiteralPath $download
    }
    $path
}

function Expand-Components($Archive, $Destination, [scriptblock]$SelectPath) {
    $zip = [IO.Compression.ZipFile]::OpenRead($Archive)
    try {
        foreach ($entry in $zip.Entries) {
            if (-not $entry.Name) { continue }
            $relative = & $SelectPath $entry.FullName
            if (-not $relative) { continue }
            $path = Join-Path $Destination $relative
            [IO.Directory]::CreateDirectory((Split-Path -Parent $path)) | Out-Null
            [IO.Compression.ZipFileExtensions]::ExtractToFile($entry, $path, $false)
        }
    } finally {
        $zip.Dispose()
    }
}

$pg = Get-Archive 'pg.zip' 'https://get.enterprisedb.com/postgresql/postgresql-17.12-1-windows-x64-binaries.zip' 'a2cd8a774389347b70be7748ac4a37ef43cb6ee539c5fc3e85ae264b15e4a04c'
$node = Get-Archive 'node.zip' 'https://nodejs.org/dist/v24.22.3/node-v24.22.3-win-x64.zip' 'e612af99f626ab415ea225af6bce5c971feb448cb5cae250bb1c3fa50c5f7d9f'
$stage = Join-Path $env:TEMP ('CRM-build-' + [guid]::NewGuid())
$payload = Join-Path $stage 'payload'
[IO.Directory]::CreateDirectory($payload) | Out-Null

Push-Location $repo
try {
    if ((& go env GOOS GOARCH) -join '/' -ne 'windows/amd64' -or $LASTEXITCODE -ne 0) {
        throw 'This build requires Go targeting Windows x64.'
    }
    & go build -trimpath -ldflags '-s -w' -o (Join-Path $stage 'CRM.exe') ./portable
    if ($LASTEXITCODE -ne 0) { throw 'Launcher compilation failed.' }

    Expand-Components $pg $payload {
        param($name)
        if ($name -match '^pgsql/(share/|lib/[^/]+\.dll$|bin/(?:initdb|postgres|pg_ctl)\.exe$|bin/(?!wx)[^/]+\.dll$|(?:server_license|commandlinetools_3rd_party_licenses)\.txt$)') { $name }
    }
    Expand-Components $node $payload {
        param($name)
        if ($name -match '^node-v24\.22\.3-win-x64/(node\.exe|LICENSE)$') { $Matches[1] }
    }
    $frontend = Join-Path $payload 'frontend'
    $migrations = Join-Path $payload 'migrations'
    [IO.Directory]::CreateDirectory($frontend) | Out-Null
    [IO.Directory]::CreateDirectory($migrations) | Out-Null
    Copy-Item -LiteralPath @('frontend/index.html', 'frontend/login.html', 'frontend/server.mjs', 'frontend/src') -Destination $frontend -Recurse
    Copy-Item -Path 'internal/migrations/*.up.sql' -Destination $migrations

    $bundle = Join-Path $stage 'payload.zip'
    [IO.Compression.ZipFile]::CreateFromDirectory($payload, $bundle)
    $artifact = Join-Path $stage 'CRM.exe'
    $exe = [IO.File]::Open($artifact, [IO.FileMode]::Append)
    try {
        $archive = [IO.File]::OpenRead($bundle)
        try { $archive.CopyTo($exe) } finally { $archive.Dispose() }
    } finally {
        $exe.Dispose()
    }
    [IO.File]::Copy($artifact, $destination, $true)
    Get-Item -LiteralPath $destination | Select-Object FullName, Length
} finally {
    Pop-Location
    $resolvedStage = (Resolve-Path -LiteralPath $stage).ProviderPath
    $resolvedTemp = (Resolve-Path -LiteralPath $env:TEMP).ProviderPath
    if ((Split-Path -Parent $resolvedStage) -eq $resolvedTemp -and (Split-Path -Leaf $resolvedStage) -match '^CRM-build-[a-f0-9-]{36}$') {
        Remove-Item -LiteralPath $resolvedStage -Recurse -Force
    }
}
