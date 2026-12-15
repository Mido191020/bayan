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
    [string]$InstallDir = $(if ($env:LOCALAPPDATA) { Join-Path $env:LOCALAPPDATA "Programs\bayan" } else { "" })
)

$ErrorActionPreference = "Stop"
$Repo = "Mido191020/bayan"

if ([string]::IsNullOrWhiteSpace($env:LOCALAPPDATA)) {
    throw "LOCALAPPDATA is not set; install.ps1 requires Windows."
}
if ([string]::IsNullOrWhiteSpace($InstallDir)) {
    $InstallDir = Join-Path $env:LOCALAPPDATA "Programs\bayan"
}

# Ensure TLS 1.2+ for Windows PowerShell 5.1
try {
    [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12
} catch {
}

# 1. Resolve release tag
if ([string]::IsNullOrWhiteSpace($Tag)) {
    Write-Host "Fetching latest release tag for $Repo..." -ForegroundColor Cyan
    $ReleaseInfo = Invoke-RestMethod -Uri "https://api.github.com/repos/$Repo/releases/latest" -Headers @{ "User-Agent" = "bayan-installer" }
    $Tag = [string]$ReleaseInfo.tag_name
}
if (-not $Tag.StartsWith("v")) {
    $Tag = "v$Tag"
}
if ($Tag -notmatch "^v\d+\.\d+\.\d+(-[0-9A-Za-z.-]+)?$") {
    throw "Invalid release tag format '$Tag'. Expected semver like 'v1.0.0'."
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
    try {
        Copy-Item -LiteralPath $ExtractedExe -Destination $TargetExe -Force
    } catch {
        throw "Failed to overwrite '$TargetExe' (is bayan.exe currently running?). Close active bayan sessions and retry. Details: $($_.Exception.Message)"
    }
    Write-Host "Installed bayan.exe to $TargetExe" -ForegroundColor Green

    # 5. Clean User PATH update (preserve REG_EXPAND_SZ, no admin, no stray ';')
    $EnvKey = [Microsoft.Win32.Registry]::CurrentUser.OpenSubKey("Environment", $true)
    try {
        $UserPath = if ($EnvKey) { [string]$EnvKey.GetValue("Path", "", [Microsoft.Win32.RegistryValueOptions]::DoNotExpandEnvironmentNames) } else { [Environment]::GetEnvironmentVariable("Path", "User") }
        $PathParts = @()
        if (-not [string]::IsNullOrWhiteSpace($UserPath)) {
            $PathParts = @($UserPath -split ";" | ForEach-Object { $_.Trim() } | Where-Object { $_ -ne "" })
        }
        $AlreadyInPath = $false
        $NormInstallDir = $InstallDir.Trim('"').TrimEnd("\")
        foreach ($P in $PathParts) {
            $ExpandedP = [Environment]::ExpandEnvironmentVariables($P.Trim('"')).TrimEnd("\")
            if ($ExpandedP -ieq $NormInstallDir) {
                $AlreadyInPath = $true
                break
            }
        }
        if (-not $AlreadyInPath) {
            $NewUserPath = ($PathParts + $InstallDir) -join ";"
            if ($EnvKey) {
                $PathKind = [Microsoft.Win32.RegistryValueKind]::ExpandString
                if ($EnvKey.GetValueNames() -contains "Path") {
                    $PathKind = $EnvKey.GetValueKind("Path")
                }
                $EnvKey.SetValue("Path", $NewUserPath, $PathKind)
            } else {
                [Environment]::SetEnvironmentVariable("Path", $NewUserPath, "User")
            }
            # Broadcast WM_SETTINGCHANGE ("Environment") so new shells/apps see the updated PATH
            if (-not ("Win32.NativeMethods" -as [type])) {
                Add-Type -Namespace Win32 -Name NativeMethods -MemberDefinition @'
[System.Runtime.InteropServices.DllImport("user32.dll", SetLastError = true, CharSet = System.Runtime.InteropServices.CharSet.Auto)]
public static extern System.IntPtr SendMessageTimeout(System.IntPtr hWnd, uint Msg, System.UIntPtr wParam, string lParam, uint fuFlags, uint uTimeout, out System.UIntPtr lpdwResult);
'@
            }
            $Res = [System.UIntPtr]::Zero
            [void][Win32.NativeMethods]::SendMessageTimeout([System.IntPtr]0xffff, 0x001A, [System.UIntPtr]::Zero, "Environment", 2, 5000, [ref]$Res)
            Write-Host "Added $InstallDir to User PATH." -ForegroundColor Green
        } else {
            Write-Host "$InstallDir is already in User PATH." -ForegroundColor DarkGray
        }
    } finally {
        if ($EnvKey) { $EnvKey.Dispose() }
    }

    $SessionParts = @($env:PATH -split ";" | ForEach-Object { $_.Trim() } | Where-Object { $_ -ne "" })
    if (-not ($SessionParts | Where-Object { $_.TrimEnd("\") -ieq $InstallDir.TrimEnd("\") })) {
        $env:PATH = ($SessionParts + $InstallDir) -join ";"
    }

    # 6. Zero-Admin Windows Terminal JSON Fragment
    $PwshCmd = Get-Command "pwsh.exe" -ErrorAction SilentlyContinue
    $ShellExe = if ($PwshCmd) { $PwshCmd.Source } else { "powershell.exe" }
    $FragmentDir = Join-Path $env:LOCALAPPDATA "Microsoft\Windows Terminal\Fragments\bayan"
    $FragmentPath = Join-Path $FragmentDir "bayan.json"
    New-Item -ItemType Directory -Path $FragmentDir -Force | Out-Null

    $FragmentObj = @{
        profiles = @(
            @{
                name        = "Bayan (Arabic / RTL)"
                commandline = "`"$ShellExe`" -NoExit -Command `"[Console]::InputEncoding = [Console]::OutputEncoding = `$OutputEncoding = [System.Text.UTF8Encoding]::new()`""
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
    if ($LASTEXITCODE -ne 0) {
        throw "bayan doctor exited with code $LASTEXITCODE."
    }
} finally {
    if (Test-Path -LiteralPath $TmpDir) {
        Remove-Item -LiteralPath $TmpDir -Recurse -Force -ErrorAction SilentlyContinue
    }
}
