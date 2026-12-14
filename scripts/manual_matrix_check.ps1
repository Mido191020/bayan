<#
.SYNOPSIS
    30-second visual and keyboard calibration check for bayan across terminals, fonts, and layouts.
.DESCRIPTION
    Prints host/terminal/font metadata and runs a compact calibration block covering:
    Arabic + Lam-Alef + Harakat, Persian ZWNJ, Urdu, Hebrew, Windows/UNC paths,
    SQL, git diff, box-drawn table, and a Ctrl+Y prompt check.
#>
[CmdletBinding()]
param(
    [string]$BayanExe = ""
)

$ErrorActionPreference = "Stop"
[Console]::InputEncoding  = [System.Text.UTF8Encoding]::new($false)
[Console]::OutputEncoding = [System.Text.UTF8Encoding]::new($false)
$OutputEncoding           = [System.Text.UTF8Encoding]::new($false)

$RepoRoot = Split-Path -Parent $PSScriptRoot
$TempExe = ""
$PrevCGO = $env:CGO_ENABLED

try {
    if ([string]::IsNullOrWhiteSpace($BayanExe)) {
        $cmd = Get-Command bayan -ErrorAction SilentlyContinue
        if ($cmd) {
            $BayanExe = $cmd.Source
        } elseif (Test-Path (Join-Path $RepoRoot "bayan.exe")) {
            $BayanExe = (Resolve-Path (Join-Path $RepoRoot "bayan.exe")).Path
        } else {
            Write-Host "Building temporary bayan binary..." -ForegroundColor Cyan
            $env:CGO_ENABLED = "0"
            $TempExe = Join-Path ([System.IO.Path]::GetTempPath()) ("bayan_matrix_check_" + [System.Guid]::NewGuid().ToString("N") + ".exe")
            $BayanExe = $TempExe
            Push-Location $RepoRoot
            try {
                go build -o $BayanExe .\cmd\bayan
                if ($LASTEXITCODE -ne 0) {
                    throw "go build failed with exit code $LASTEXITCODE"
                }
            } finally {
                Pop-Location
            }
        }
    }

    $wtSession   = if ($env:WT_SESSION) { $env:WT_SESSION } else { "<unset>" }
    $termProgram = if ($env:TERM_PROGRAM) { $env:TERM_PROGRAM } else { "<unset>" }
    $vteVersion  = if ($env:VTE_VERSION) { $env:VTE_VERSION } else { "<unset>" }

    Write-Host "=== BAYAN MANUAL MATRIX CALIBRATION ===" -ForegroundColor Cyan
    Write-Host ("OS:           {0}" -f [System.Environment]::OSVersion.VersionString)
    Write-Host ("WT_SESSION:   {0}" -f $wtSession)
    Write-Host ("TERM_PROGRAM: {0}" -f $termProgram)
    Write-Host ("VTE_VERSION:  {0}" -f $vteVersion)
    Write-Host ("Binary:       {0}" -f $BayanExe)
    Write-Host ""

    $calibration = @"
[1] Arabic + Lam-Alef + Harakat:
نفّذ هذا الأمر الآن: لا توجد أخطاء في الإعدادات.

[2] Persian ZWNJ & Urdu:
من می‌خواهم برنامه‌نویسی را یاد بگیرم — یہ ٹماٹر اور پکوڑے کی ترکیب ہے۔

[3] Hebrew (pure BiDi, no Arabic shaping):
שלום עולם! בדוק את הקובץ C:\dev\project\app.go עכשיו.

[4] Mixed Windows/UNC Paths & SQL:
راجع C:\dev\project\test.go و \\server\share\docs ثم نفّذ SELECT id, name FROM users WHERE id = 1 (100%).

[5] Git Diff & Box Table:
+  // تم تحديث المسار بنجاح
-  // المسار القديم معطل
│ Key        │ Value        │
│ الإعدادات  │ حالة لا      │
"@

    $calibration | & $BayanExe render -
    if ($LASTEXITCODE -ne 0) {
        throw "bayan render - exited with code $LASTEXITCODE"
    }

    Write-Host ""
    Write-Host "[6] Doctor & Ctrl+Y Check:" -ForegroundColor Yellow
    & $BayanExe doctor
    if ($LASTEXITCODE -ne 0) {
        throw "bayan doctor exited with code $LASTEXITCODE"
    }
    Write-Host "If running inside 'bayan agy', press Ctrl+Y (even on Arabic 101 layout) to verify logical clipboard copy." -ForegroundColor Green
    Write-Host "Record OS, terminal, font, and layout results in docs/VERIFICATION_MATRIX.md." -ForegroundColor Green
} finally {
    $env:CGO_ENABLED = $PrevCGO
    if ($TempExe -and (Test-Path -LiteralPath $TempExe)) {
        Remove-Item -LiteralPath $TempExe -Force -ErrorAction SilentlyContinue
    }
}
