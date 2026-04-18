param(
    [Parameter(Mandatory = $true)][string]$BusID,
    [string]$ServerHost,
    [string]$Port,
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
$portsOutput = & $usbip "port" 2>&1
if ($LASTEXITCODE -ne 0) {
    throw "usbip port failed with exit code ${LASTEXITCODE}: $($portsOutput | Out-String)"
}

$currentPort = $null
$vhciPort = $null

foreach ($line in $portsOutput) {
    if ($line -match '^Port\s+(\d+):') {
        $currentPort = $Matches[1]
        continue
    }

    if ($currentPort -and $line -match [regex]::Escape("/$BusID")) {
        if ($ServerHost -and $line -notmatch [regex]::Escape("usbip://$ServerHost")) {
            continue
        }
        $vhciPort = $currentPort
        break
    }
}

if (-not $vhciPort) {
    throw "No imported usbip port found for BusID=$BusID"
}

& $usbip "detach" "-p" $vhciPort
if ($LASTEXITCODE -ne 0) {
    throw "usbip detach failed with exit code $LASTEXITCODE"
}
