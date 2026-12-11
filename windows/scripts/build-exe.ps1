[CmdletBinding()]
param(
    [string]$OutDir = '',
    [switch]$DebugBuild
)
$ErrorActionPreference = 'Stop'
$projectRoot = [System.IO.Directory]::GetParent($PSScriptRoot).FullName
if (-not $OutDir) {
    $OutDir = Join-Path $projectRoot 'build/exe'
} elseif (-not [System.IO.Path]::IsPathRooted($OutDir)) {
    $OutDir = Join-Path (Get-Location).Path $OutDir
}
$OutDir = [System.IO.Path]::GetFullPath($OutDir)
$targetDir = Join-Path $OutDir 'windows-amd64'
$targetExe = Join-Path $targetDir 'Kinpage.exe'

$running = @(Get-Process -Name 'Kinpage' -ErrorAction SilentlyContinue | Where-Object {
    try { $_.Path -and [string]::Equals($_.Path, $targetExe, [StringComparison]::OrdinalIgnoreCase) } catch { $false }
})
if ($running.Count) {
    throw "Close Kinpage.exe running from $targetDir before rebuilding."
}

[System.IO.Directory]::CreateDirectory($OutDir) | Out-Null
$sw = [System.Diagnostics.Stopwatch]::StartNew()
Push-Location $projectRoot
try {
    $mygoArgs = @('mygo', 'build', '-platform', 'windows/amd64', '-skip-build-command', '-skip-installer', '-o', $OutDir)
    if ($DebugBuild) {
        $mygoArgs += '-debug'
    }
    & bunx @mygoArgs
    if ($LASTEXITCODE -ne 0) { throw 'MyGo build failed.' }
} finally {
    Pop-Location
}
if (-not (Test-Path -LiteralPath $targetExe -PathType Leaf)) {
    throw "Expected executable was not created: $targetExe"
}

$calendarSrc = Join-Path $projectRoot 'internal/nativeui/assets/calendar/images'
if (Test-Path -LiteralPath $calendarSrc -PathType Container) {
    $calendarDst = Join-Path $targetDir 'calendar/images'
    [System.IO.Directory]::CreateDirectory($calendarDst) | Out-Null
    & robocopy $calendarSrc $calendarDst '*.webp' '*.png' '*.jpg' '*.jpeg' /MIR /R:1 /W:1 /NFL /NDL /NJH /NJS /NP | Out-Null
    if ($LASTEXITCODE -ge 8) {
        throw "Failed to sync external calendar images (robocopy exit code $LASTEXITCODE)."
    }
}

Write-Host ("Built Kinpage.exe in {0:N2}s: {1}" -f $sw.Elapsed.TotalSeconds, $targetExe)
