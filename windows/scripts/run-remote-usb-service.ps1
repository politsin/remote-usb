Set-StrictMode -Version Latest
$ErrorActionPreference = "Stop"

$root = Split-Path -Parent $PSScriptRoot
$exe = Join-Path $root "remote-usb-windows.exe"
$envFile = Join-Path $root ".env"
$logDir = Join-Path $root "logs"

New-Item -ItemType Directory -Force -Path $logDir | Out-Null

$existing = Get-CimInstance Win32_Process -Filter "name = 'remote-usb-windows.exe'" |
    Where-Object { $_.ExecutablePath -eq $exe }

if ($existing) {
    exit 0
}

$outLog = Join-Path $logDir "service.out.log"
$errLog = Join-Path $logDir "service.err.log"

Set-Location $root

Start-Process -FilePath $exe `
    -ArgumentList "-env", $envFile, "serve" `
    -WorkingDirectory $root `
    -RedirectStandardOutput $outLog `
    -RedirectStandardError $errLog `
    -WindowStyle Hidden
