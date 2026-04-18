param(
    [Parameter(Mandatory = $true)][string]$ServerHost,
    [Parameter(Mandatory = $true)][string]$Port,
    [Parameter(Mandatory = $true)][string]$BusID,
    [string]$UsbipExe = $env:USBIP_EXE
)

Set-StrictMode -Version Latest
$ErrorActionPreference = "Stop"

function Resolve-UsbipExe {
    param([string]$Candidate)

    $names = @()
    if ($Candidate) {
        $names += $Candidate
    }
    $names += @(
        "C:\Program Files\USBip\usbip.exe",
        "C:\Program Files\usbip\usbip.exe"
    )
    $names += @("usbip.exe", "usbip")

    foreach ($name in $names) {
        if (Test-Path -LiteralPath $name) {
            return (Resolve-Path -LiteralPath $name).Path
        }
        $command = Get-Command $name -ErrorAction SilentlyContinue
        if ($command) {
            return $command.Source
        }
    }

    throw "usbip client for Windows was not found in PATH. Install a Windows USB/IP client such as usbip-win2 and optionally set USBIP_EXE."
}

$usbip = Resolve-UsbipExe -Candidate $UsbipExe

if ($Port -ne "3240") {
    Write-Warning "usbip client usually connects to TCP 3240; requested port is $Port"
}

& $usbip "attach" "-r" $ServerHost "-b" $BusID
if ($LASTEXITCODE -ne 0) {
    throw "usbip attach failed with exit code $LASTEXITCODE"
}
