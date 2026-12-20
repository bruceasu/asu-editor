param(
    [string] $Destination,
    [string] $OpenCCArchive,
    [switch] $IncludeLocalTools,
    [ValidatePattern('^[A-Za-z0-9][A-Za-z0-9.+-]*$')]
    [string] $Version
)

$ErrorActionPreference = 'Stop'
$asuRoot = (Resolve-Path -LiteralPath (Join-Path $PSScriptRoot '..')).ProviderPath
$asuVersion = '1.4.2'
$asuDigest = 'dab0142ff6401219a5e556cee215323753eeac38752dde4cfddf8035746605f1'
$asuPlugins = Join-Path $asuRoot 'plugins'

function Install-OpenCC {
    $asuOpenCC = (Resolve-Path -LiteralPath (Join-Path $asuPlugins 'opencc')).ProviderPath
    $asuPlatform = Join-Path $asuOpenCC 'windows-amd64'
    if (Test-Path -LiteralPath $asuPlatform) { return }

    $asuInstallStage = Join-Path $asuOpenCC ('.install-' + [guid]::NewGuid().ToString('N'))
    [void][IO.Directory]::CreateDirectory($asuInstallStage)
    try {
        if ($OpenCCArchive) {
            $asuArchive = (Resolve-Path -LiteralPath $OpenCCArchive).ProviderPath
        } else {
            $asuArchive = Join-Path $asuInstallStage 'opencc.zip'
            $asuRelease = "https://github.com/BYVoid/OpenCC/releases/download/ver.$asuVersion"
            Invoke-WebRequest -UseBasicParsing -Uri "$asuRelease/OpenCC-$asuVersion-windows-x64-portable.zip" -OutFile $asuArchive
        }
        if ((Get-FileHash -LiteralPath $asuArchive -Algorithm SHA256).Hash -ne $asuDigest) {
            throw 'The OpenCC archive does not match the pinned release checksum.'
        }

        $asuExtracted = Join-Path $asuInstallStage 'windows-amd64'
        Expand-Archive -LiteralPath $asuArchive -DestinationPath $asuExtracted
        try {
            [IO.Directory]::Move($asuExtracted, $asuPlatform)
        } catch [IO.IOException] {
            if (-not (Test-Path -LiteralPath $asuPlatform -PathType Container)) { throw }
        }
    } finally {
        if ((Split-Path -Parent $asuInstallStage) -eq $asuOpenCC -and
            (Split-Path -Leaf $asuInstallStage) -match '^\.install-[a-f0-9]{32}$' -and
            (Test-Path -LiteralPath $asuInstallStage -PathType Container)) {
            Remove-Item -LiteralPath $asuInstallStage -Recurse -Force
        }
    }
}

if (-not $Destination) {
    $asuPackageName = if ($IncludeLocalTools) { 'asu-editor-windows-amd64-tools' } else { 'asu-editor-windows-amd64-opencc' }
    $Destination = Join-Path (Join-Path $asuRoot 'dist') $asuPackageName
}
$asuDestination = $ExecutionContext.SessionState.Path.GetUnresolvedProviderPathFromPSPath($Destination)
[void][IO.Directory]::CreateDirectory((Split-Path -Parent $asuDestination))
$asuParent = (Resolve-Path -LiteralPath (Split-Path -Parent $asuDestination)).ProviderPath
$asuDestination = Join-Path $asuParent (Split-Path -Leaf $asuDestination)
if (Test-Path -LiteralPath $asuDestination) {
    throw "Destination already exists: $asuDestination. Use -Destination to create a separate package."
}

$asuStage = Join-Path $asuParent ('.asu-opencc-package-' + [guid]::NewGuid().ToString('N'))
[void][IO.Directory]::CreateDirectory($asuStage)
$asuStage = (Resolve-Path -LiteralPath $asuStage).ProviderPath
$asuGoEnv = @{}
foreach ($asuVariable in 'GOOS', 'GOARCH', 'CGO_ENABLED') {
    $asuGoEnv[$asuVariable] = [Environment]::GetEnvironmentVariable($asuVariable, 'Process')
}

try {
    Install-OpenCC
    $asuPluginIds = @('opencc')
    if ($IncludeLocalTools) { $asuPluginIds += 'sort', 'diff', 'ctags' }
    $asuPackagePlugins = Join-Path $asuStage 'plugins'
    [void][IO.Directory]::CreateDirectory($asuPackagePlugins)
    foreach ($asuID in $asuPluginIds) {
        $asuPlugin = Join-Path $asuPlugins $asuID
        $asuManifest = Join-Path $asuPlugin 'plugin.json'
        $asuSpec = Get-Content -LiteralPath $asuManifest -Raw -Encoding UTF8 | ConvertFrom-Json
        $asuWindows = $asuSpec.platforms.'windows-amd64'
        if (-not $asuWindows.executable -or
            -not (Test-Path -LiteralPath (Join-Path $asuPlugin $asuWindows.executable) -PathType Leaf)) {
            throw "Missing Windows executable for plugin '$asuID' in $asuPlugin"
        }
        if ($asuWindows.configDir -and
            -not (Test-Path -LiteralPath (Join-Path $asuPlugin $asuWindows.configDir) -PathType Container)) {
            throw "Missing Windows configuration for plugin '$asuID' in $asuPlugin"
        }
        $asuPluginOutput = Join-Path $asuPackagePlugins $asuID
        [void][IO.Directory]::CreateDirectory($asuPluginOutput)
        Copy-Item -LiteralPath $asuManifest -Destination $asuPluginOutput
        Copy-Item -LiteralPath (Join-Path $asuPlugin 'windows-amd64') -Destination $asuPluginOutput -Recurse
    }
    foreach ($asuFile in 'config.example.toml', 'COPYRIGHT.md', 'README.md') {
        Copy-Item -LiteralPath (Join-Path $asuRoot $asuFile) -Destination $asuStage
    }
    foreach ($asuDirectory in 'docs', 'licenses') {
        Copy-Item -LiteralPath (Join-Path $asuRoot $asuDirectory) -Destination $asuStage -Recurse
    }

    Push-Location -LiteralPath $asuRoot
    try {
        $env:GOOS = ''
        $env:GOARCH = ''
        $env:CGO_ENABLED = ''
        go run ./tools/pack-assets
        if ($LASTEXITCODE -ne 0) { throw "Asset packing failed with exit code $LASTEXITCODE" }
    } finally { Pop-Location }

    $env:GOOS = 'windows'
    $env:GOARCH = 'amd64'
    $env:CGO_ENABLED = '0'
    $asuLinkFlags = '-s -w -H=windowsgui'
    if ($Version) { $asuLinkFlags += " -X asu-editor/internal/web.releaseVersion=$Version" }
    Push-Location -LiteralPath $asuRoot
    try {
        go build -tags compressed -trimpath -ldflags $asuLinkFlags -o (Join-Path $asuStage 'asu-editor.exe') ./cmd/asu-editor
        if ($LASTEXITCODE -ne 0) { throw "Go build failed with exit code $LASTEXITCODE" }
    } finally { Pop-Location }

    if ((Split-Path -Parent $asuStage) -ne $asuParent -or (Split-Path -Parent $asuDestination) -ne $asuParent) {
        throw 'Output paths are outside the package directory.'
    }
    [IO.Directory]::Move($asuStage, $asuDestination)
    Write-Output $asuDestination
} finally {
    foreach ($asuVariable in 'GOOS', 'GOARCH', 'CGO_ENABLED') {
        [Environment]::SetEnvironmentVariable($asuVariable, $asuGoEnv[$asuVariable], 'Process')
    }
    if ((Split-Path -Parent $asuStage) -eq $asuParent -and
        (Split-Path -Leaf $asuStage) -match '^\.asu-opencc-package-[a-f0-9]{32}$' -and
        (Test-Path -LiteralPath $asuStage -PathType Container)) {
        Remove-Item -LiteralPath $asuStage -Recurse -Force
    }
}
