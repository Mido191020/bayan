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

if ([string]::IsNullOrWhiteSpace($BayanExe)) {
    $cmd = Get-Command bayan -ErrorAction SilentlyContinue
    if ($cmd) {
        $BayanExe = $cmd.Source
    } elseif (Test-Path ".\bayan.exe") {
        $BayanExe = (Resolve-Path ".\bayan.exe").Path
    } else {
        Write-Host "Building temporary bayan binary..." -ForegroundColor Cyan
        $env:CGO_ENABLED = "0"
        $BayanExe = Join-Path $env:TEMP "bayan_matrix_check.exe"
        go build -o $BayanExe .\cmd\bayan
    }
}

Write-Host "=== BAYAN MANUAL MATRIX CALIBRATION ===" -ForegroundColor Cyan
Write-Host ("OS:           {0}" -f [System.Environment]::OSVersion.VersionString)
Write-Host ("WT_SESSION:   {0}" -f ($env:WT_SESSION ?? "<unset>"))
Write-Host ("TERM_PROGRAM: {0}" -f ($env:TERM_PROGRAM ?? "<unset>"))
Write-Host ("VTE_VERSION:  {0}" -f ($env:VTE_VERSION ?? "<unset>"))
Write-Host ("Binary:       {0}" -f $BayanExe)
Write-Host ""

$calibration = @"
[1] Arabic + Lam-Alef + Harakat:
نفّذ هذا الأمر الآن: لا توجد أخطاء في الإعدادات.

[2] Persian ZWNJ & Urdu:
من می‌خواهم برنامه‌نویسی را یاد بگیرم — یہ ٹماٹر اور پکوڑے کی ترکیب ہے۔

[3] Hebrew (pure BiDi, no Arabic shaping):
שלום עולם! בדוק את הקובץ C:\Users\Mido\app.go עכשיו.

[4] Mixed Windows/UNC Paths & SQL:
راجع C:\Users\Mido\test.go و \\server\share\docs ثم نفّذ SELECT id, name FROM users WHERE id = 1 (100%).

[5] Git Diff & Box Table:
+  // تم تحديث المسار بنجاح
-  // المسار القديم معطل
│ Key        │ Value        │
│ الإعدادات  │ حالة لا      │
"@

$calibration | & $BayanExe render -

Write-Host ""
Write-Host "[6] Doctor & Ctrl+Y Check:" -ForegroundColor Yellow
& $BayanExe doctor
Write-Host "If running inside 'bayan agy', press Ctrl+Y (even on Arabic 101 layout) to verify logical clipboard copy." -ForegroundColor Green
Write-Host "Record OS, terminal, font, and layout results in docs/VERIFICATION_MATRIX.md." -ForegroundColor Green
