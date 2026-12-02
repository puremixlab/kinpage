param([switch]$Force)
$ErrorActionPreference = 'Stop'
Import-Module (Join-Path $PSHOME 'Modules/Microsoft.PowerShell.Security/Microsoft.PowerShell.Security.psd1') -Force -ErrorAction Stop
$projectRoot = [System.IO.Directory]::GetParent($PSScriptRoot).FullName
$cache = [System.IO.Path]::Combine($projectRoot, '.mygo', 'kubo')
$version = '0.43.2'
$goVersion = 'go1.27.4'
$archiveName = "kubo-v$version-source.tar.gz"
$archive = [System.IO.Path]::Combine($cache, $archiveName)
$destination = [System.IO.Path]::Combine($projectRoot, 'resources', 'windows-amd64')
$sourceSHA512 = 'bfc6918ee74bd34345456a43ffe238f1abe194e656289bff3807042a1cedb6ac0ca36e3f815f444f015a886506bda4690cb127394810b338a7e771db5f02e9ff'
$binarySHA256 = '0a12a7ed5daa390aa863442d3d8b14f63698394eb8e6f9ced5f2fbfe5342df4b'
$licenseChecksums = [ordered]@{
    'LICENSE'        = '56335a02b2804431431ae9a268db48d16d959f7ccf927a03e0c8862dcccc46ef'
    'LICENSE-APACHE' = '30fdfde4dbde73c66123aba24487366771ffc54bba09566b313338199c3eb7dc'
    'LICENSE-MIT'    = '8f71659370c5268d9a1dc962a46232540e8fca63462586d8efaa95aab492a208'
}
[System.IO.Directory]::CreateDirectory($cache) | Out-Null
[System.IO.Directory]::CreateDirectory($destination) | Out-Null

function Test-CachedKubo {
    $expectedFiles = [ordered]@{ 'ipfs.exe' = $binarySHA256 }
    foreach ($name in $licenseChecksums.Keys) {
        $expectedFiles["kubo-$name.txt"] = $licenseChecksums[$name]
    }
    foreach ($fileName in $expectedFiles.Keys) {
        $path = Join-Path $destination $fileName
        if (-not [System.IO.File]::Exists($path)) { return $false }
        if ((Get-FileHash -LiteralPath $path -Algorithm SHA256).Hash -ine $expectedFiles[$fileName]) { return $false }
    }
    return $true
}

if (-not $Force -and (Test-CachedKubo)) {
    Write-Host "Using cached Kubo v$version (SHA-256 $binarySHA256)."
    return
}

function Assert-KuboSourceChecksum([string]$Path) {
    if ((Get-FileHash -LiteralPath $Path -Algorithm SHA512).Hash -ine $sourceSHA512) {
        throw "Kubo source archive SHA-512 mismatch: $Path"
    }
}

if (-not [System.IO.File]::Exists($archive)) {
    $pending = Join-Path $cache ($archiveName + '.' + [Guid]::NewGuid().ToString('N') + '.partial')
    try {
        & curl.exe -fsSL --retry 2 -o $pending "https://github.com/ipfs/kubo/releases/download/v$version/kubo-source.tar.gz"
        if ($LASTEXITCODE -ne 0) { throw 'Kubo source download failed.' }
        Assert-KuboSourceChecksum $pending
        try { [System.IO.File]::Move($pending, $archive) }
        catch [System.IO.IOException] { if (-not [System.IO.File]::Exists($archive)) { throw } }
    } finally { [System.IO.File]::Delete($pending) }
}
Assert-KuboSourceChecksum $archive

function Publish-KuboFile([string]$Source, [string]$Name, [string]$SHA256) {
    $target = Join-Path $destination $Name
    if ([System.IO.File]::Exists($target) -and (Get-FileHash -LiteralPath $target).Hash -ieq $SHA256) { return }
    try { [System.IO.File]::Move($Source, $target) }
    catch [System.IO.IOException] {
        if (-not [System.IO.File]::Exists($target)) { throw }
        [System.IO.File]::Replace($Source, $target, [NullString]::Value)
    }
}

$staging = [System.IO.Path]::GetFullPath((Join-Path $cache ('source-' + [Guid]::NewGuid().ToString('N'))))
if ([System.IO.Path]::GetDirectoryName($staging) -cne $cache) { throw 'Invalid Kubo staging path.' }
[System.IO.Directory]::CreateDirectory($staging) | Out-Null
try {
    & tar.exe -xzf $archive -C $staging
    if ($LASTEXITCODE -ne 0) { throw 'Kubo source extraction failed.' }
    $binary = Join-Path $staging 'ipfs.exe'
    # Keep the Kubo recipe independent of the app's GOFLAGS and workspace.
    $buildEnvironment = @{
        GOTOOLCHAIN = $goVersion; GOENV = 'off'; GOWORK = 'off'; GOFLAGS = [NullString]::Value; GOEXPERIMENT = [NullString]::Value
        GOOS = 'windows'; GOARCH = 'amd64'; GOAMD64 = 'v1'; CGO_ENABLED = '0'
        # Apply the module lock patch in the extracted tree, including when the
        # staging directory sits under a Git working tree.
        GIT_CEILING_DIRECTORIES = $cache; GIT_DIR = [NullString]::Value; GIT_WORK_TREE = [NullString]::Value
    }
    $previous = @{}
    foreach ($name in $buildEnvironment.Keys) {
        $value = [Environment]::GetEnvironmentVariable($name, 'Process')
        # A typed null removes the variable. Modern PowerShell can preserve an
        # empty string, which Git treats differently from an unset GIT_DIR.
        $previous[$name] = if ($null -eq $value) { [NullString]::Value } else { $value }
    }
    Push-Location -LiteralPath $staging
    try {
        foreach ($name in $buildEnvironment.Keys) { [Environment]::SetEnvironmentVariable($name, $buildEnvironment[$name], 'Process') }
        & git apply --no-index --whitespace=error -- (Join-Path $PSScriptRoot 'release-audit/kubo-dependencies.patch')
        if ($LASTEXITCODE -ne 0) { throw "Kubo v$version dependency patch did not apply to the pinned source." }
        & go build -mod=readonly -trimpath -buildvcs=false -ldflags="-s -w" -o $binary ./cmd/ipfs
        if ($LASTEXITCODE -ne 0) { throw "Kubo v$version build with $goVersion failed." }
    } finally {
        foreach ($name in $previous.Keys) { [Environment]::SetEnvironmentVariable($name, $previous[$name], 'Process') }
        Pop-Location
    }
    $actual = (Get-FileHash -LiteralPath $binary -Algorithm SHA256).Hash.ToLowerInvariant()
    if ($actual -cne $binarySHA256) { throw "Rebuilt Kubo SHA-256 differs from the reviewed binary: $actual" }

    foreach ($name in @('LICENSE', 'LICENSE-APACHE', 'LICENSE-MIT')) {
        $license = Join-Path $staging "cmd/ipfs/dist/$name"
        Publish-KuboFile $license "kubo-$name.txt" (Get-FileHash -LiteralPath $license).Hash
    }
    Publish-KuboFile $binary 'ipfs.exe' $binarySHA256
    Write-Host "Prepared Kubo v$version from source with $goVersion (SHA-256 $binarySHA256)."
} finally { [System.IO.Directory]::Delete($staging, $true) }
