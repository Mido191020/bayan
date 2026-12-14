<#
.SYNOPSIS
    Zero-admin installer for bayan (Arabic, Persian & Urdu RTL/BiDi terminal companion).
.DESCRIPTION
    Downloads the latest (or specified) Windows release of bayan from GitHub Releases,
    verifies its SHA256 checksum against checksums.txt, installs bayan.exe to
    %LOCALAPPDATA%\Programs\bayan, updates the User PATH cleanly without admin rights,
    creates a zero-admin Windows Terminal JSON Fragment profile ("Bayan (Arabic / RTL)"),
    and runs `bayan.exe doctor`.
#>
[CmdletBinding()]
param(
    [string]$Tag = "",
    [string]$InstallDir = $(Join-Path $env:LOCALAPPDATA "Programs\bayan")
)

$ErrorActionPreference = "Stop"
$Repo = "Mido191020/bayan"

# Ensure TLS 1.2+ for Windows PowerShell 5.1
try {
    [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12
} catch {
}

# 1. Resolve release tag
if ([string]::IsNullOrWhiteSpace($Tag)) {
    Write-Host "Fetching latest release tag for $Repo..." -ForegroundColor Cyan
    $ReleaseInfo = Invoke-RestMethod -Uri "https://api.github.com/repos/$Repo/releases/latest" -Headers @{ "User-Agent" = "bayan-installer" }
    $Tag = $ReleaseInfo.tag_name
}
if (-not $Tag.StartsWith("v")) {
    $Tag = "v$Tag"
}

# 2. Detect architecture (amd64 / arm64)
$Arch = "amd64"
if ($env:PROCESSOR_ARCHITECTURE -eq "ARM64") {
    $Arch = "arm64"
} else {
    try {
        if ([System.Runtime.InteropServices.RuntimeInformation]::OSArchitecture -eq [System.Runtime.InteropServices.Architecture]::Arm64) {
            $Arch = "arm64"
        }
    } catch {
    }
}

$AssetBase = "bayan_${Tag}_windows_${Arch}"
$AssetName = "${AssetBase}.zip"
$BaseUrl = "https://github.com/$Repo/releases/download/$Tag"
$ZipUrl = "$BaseUrl/$AssetName"
$ChecksumsUrl = "$BaseUrl/checksums.txt"

$TmpDir = Join-Path ([System.IO.Path]::GetTempPath()) ("bayan-install-" + [System.Guid]::NewGuid().ToString("N"))
New-Item -ItemType Directory -Path $TmpDir -Force | Out-Null

try {
    $ZipPath = Join-Path $TmpDir $AssetName
    $ChecksumsPath = Join-Path $TmpDir "checksums.txt"

    Write-Host "Downloading $AssetName ($Tag)..." -ForegroundColor Cyan
    Invoke-WebRequest -Uri $ZipUrl -OutFile $ZipPath -UseBasicParsing
    Invoke-WebRequest -Uri $ChecksumsUrl -OutFile $ChecksumsPath -UseBasicParsing

    # 3. Verify SHA256 against checksums.txt (fail fast on mismatch)
    $ExpectedHash = $null
    foreach ($Line in (Get-Content -Path $ChecksumsPath)) {
        if ($Line -match "^\s*([0-9a-fA-F]{64})\s+\*?(.+?)\s*$") {
            if ($Matches[2] -eq $AssetName) {
                $ExpectedHash = $Matches[1].ToLowerInvariant()
                break
            }
        }
    }
    if (-not $ExpectedHash) {
        throw "Could not find SHA256 entry for '$AssetName' in checksums.txt."
    }

    $ActualHash = (Get-FileHash -Path $ZipPath -Algorithm SHA256).Hash.ToLowerInvariant()
    if ($ActualHash -ne $ExpectedHash) {
        throw "SHA256 mismatch for ${AssetName}! Expected: $ExpectedHash, Actual: $ActualHash"
    }
    Write-Host "SHA256 verified: $ActualHash" -ForegroundColor Green

    # 4. Extract archive and locate bayan.exe (subfolder or root fallback)
    $ExtractDir = Join-Path $TmpDir "extracted"
    Expand-Archive -Path $ZipPath -DestinationPath $ExtractDir -Force

    $ExtractedExe = Join-Path $ExtractDir "$AssetBase\bayan.exe"
    if (-not (Test-Path -LiteralPath $ExtractedExe)) {
        $ExtractedExe = Join-Path $ExtractDir "bayan.exe"
    }
    if (-not (Test-Path -LiteralPath $ExtractedExe)) {
        throw "bayan.exe not found inside $AssetName."
    }

    New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
    $TargetExe = Join-Path $InstallDir "bayan.exe"
    Copy-Item -LiteralPath $ExtractedExe -Destination $TargetExe -Force
    Write-Host "Installed bayan.exe to $TargetExe" -ForegroundColor Green

    # 5. Clean User PATH update (no admin, no stray ';')
    $UserPath = [Environment]::GetEnvironmentVariable("Path", "User")
    $PathParts = @()
    if (-not [string]::IsNullOrWhiteSpace($UserPath)) {
        $PathParts = @($UserPath -split ";" | ForEach-Object { $_.Trim() } | Where-Object { $_ -ne "" })
    }
    $AlreadyInPath = $false
    foreach ($P in $PathParts) {
        if ($P.TrimEnd("\") -ieq $InstallDir.TrimEnd("\")) {
            $AlreadyInPath = $true
            break
        }
    }
    if (-not $AlreadyInPath) {
        $NewUserPath = ($PathParts + $InstallDir) -join ";"
        [Environment]::SetEnvironmentVariable("Path", $NewUserPath, "User")
        Write-Host "Added $InstallDir to User PATH." -ForegroundColor Green
    } else {
        Write-Host "$InstallDir is already in User PATH." -ForegroundColor DarkGray
    }

    $SessionParts = @($env:PATH -split ";" | ForEach-Object { $_.Trim() } | Where-Object { $_ -ne "" })
    if (-not ($SessionParts | Where-Object { $_.TrimEnd("\") -ieq $InstallDir.TrimEnd("\") })) {
        $env:PATH = ($SessionParts + $InstallDir) -join ";"
    }

    # 6. Zero-Admin Windows Terminal JSON Fragment
    $PwshCmd = Get-Command "pwsh.exe" -ErrorAction SilentlyContinue
    $ShellExe = if ($PwshCmd) { "pwsh.exe" } else { "powershell.exe" }
    $FragmentDir = Join-Path $env:LOCALAPPDATA "Microsoft\Windows Terminal\Fragments\bayan"
    $FragmentPath = Join-Path $FragmentDir "bayan.json"
    New-Item -ItemType Directory -Path $FragmentDir -Force | Out-Null

    $FragmentObj = @{
        profiles = @(
            @{
                name        = "Bayan (Arabic / RTL)"
                commandline = "$ShellExe -NoExit -Command `"[Console]::InputEncoding = [Console]::OutputEncoding = `$OutputEncoding = [System.Text.UTF8Encoding]::new()`""
                font        = @{
                    face = "Cascadia Mono, Courier New"
                }
            }
        )
    }
    $FragmentJson = $FragmentObj | ConvertTo-Json -Depth 5
    $Utf8NoBom = New-Object System.Text.UTF8Encoding($false)
    [System.IO.File]::WriteAllText($FragmentPath, $FragmentJson + "`n", $Utf8NoBom)
    Write-Host "Wrote Windows Terminal JSON Fragment to $FragmentPath" -ForegroundColor Green

    # 7. Immediate verification via bayan.exe doctor
    Write-Host ""
    Write-Host "Running bayan doctor..." -ForegroundColor Cyan
    & $TargetExe doctor
} finally {
    if (Test-Path -LiteralPath $TmpDir) {
        Remove-Item -LiteralPath $TmpDir -Recurse -Force -ErrorAction SilentlyContinue
    }
}
