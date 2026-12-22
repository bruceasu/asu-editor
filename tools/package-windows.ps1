param(
    [string] $Destination,
    [string] $OpenCCArchive,
    [switch] $IncludeLocalTools,
    [ValidatePattern('^[A-Za-z0-9][A-Za-z0-9.+-]*$')]
    [string] $Version,
    [switch] $Minimal,
    [string] $MermaidToolsSource = $env:ASU_MERMAID_TOOLS_SOURCE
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

$asuPackageName = 'asu-editor-windows-amd64'
if (-not $Destination) {
    $Destination = Join-Path (Join-Path $asuRoot 'dist') "$asuPackageName.zip"
} elseif (-not $Destination.EndsWith('.zip', [StringComparison]::OrdinalIgnoreCase)) {
    $Destination += '.zip'
}
$asuDestination = $ExecutionContext.SessionState.Path.GetUnresolvedProviderPathFromPSPath($Destination)
[void][IO.Directory]::CreateDirectory((Split-Path -Parent $asuDestination))
$asuParent = (Resolve-Path -LiteralPath (Split-Path -Parent $asuDestination)).ProviderPath
$asuDestination = Join-Path $asuParent (Split-Path -Leaf $asuDestination)
if (Test-Path -LiteralPath $asuDestination) {
    throw "Destination already exists: $asuDestination. Use -Destination to create a separate package."
}

$asuWork = Join-Path $asuParent ('.asu-windows-package-' + [guid]::NewGuid().ToString('N'))
[void][IO.Directory]::CreateDirectory($asuWork)
$asuWork = (Resolve-Path -LiteralPath $asuWork).ProviderPath
$asuStage = Join-Path $asuWork $asuPackageName
$asuZip = Join-Path $asuWork "$asuPackageName.zip"
$asuGoEnv = @{}
foreach ($asuVariable in 'GOOS', 'GOARCH', 'CGO_ENABLED') {
    $asuGoEnv[$asuVariable] = [Environment]::GetEnvironmentVariable($asuVariable, 'Process')
}

try {
    Install-OpenCC
    $asuPluginIds = @('opencc')
    if (-not $Minimal -or $IncludeLocalTools) { $asuPluginIds += 'sort', 'diff', 'ctags' }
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
    foreach ($asuID in 'psql', 'mysql', 'sqlite3', 'redis-cli', 'mongosh', 'git') {
        $asuPluginOutput = Join-Path $asuPackagePlugins $asuID
        [void][IO.Directory]::CreateDirectory($asuPluginOutput)
        Copy-Item -LiteralPath (Join-Path $asuPlugins "$asuID/plugin.json") -Destination $asuPluginOutput
    }
    if (-not $MermaidToolsSource) {
        $MermaidToolsSource = Join-Path (Split-Path -Parent $asuRoot) 'mermaid-tools/go'
    }
    $asuExporter = Join-Path $asuPackagePlugins 'md2html'
    [void][IO.Directory]::CreateDirectory($asuExporter)
    Copy-Item -LiteralPath (Join-Path $asuPlugins 'md2html/plugin.json') -Destination $asuExporter
    if (Test-Path -LiteralPath (Join-Path $MermaidToolsSource 'go.mod') -PathType Leaf) {
        $asuExporterPlatform = Join-Path $asuExporter 'windows-amd64'
        [void][IO.Directory]::CreateDirectory($asuExporterPlatform)
        Push-Location -LiteralPath $MermaidToolsSource
        try {
            $env:GOOS = 'windows'
            $env:GOARCH = 'amd64'
            $env:CGO_ENABLED = '0'
            go build -trimpath -ldflags '-s -w' -o (Join-Path $asuExporterPlatform 'md2html.exe') ./cmd/md2html
            if ($LASTEXITCODE -ne 0) { throw "Markdown export plugin build failed with exit code $LASTEXITCODE" }
        } finally { Pop-Location }
    } else {
        Write-Warning 'mermaid-tools/go source is unavailable. This ZIP uses an installed md2html for export.'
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
        go run ./tools/pack-assets (Join-Path $asuStage 'languages')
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
        go build -trimpath -ldflags '-s -w' -o (Join-Path $asuPackagePlugins 'asu-plugin-tool.exe') ./cmd/asu-plugin-tool
        if ($LASTEXITCODE -ne 0) { throw "Plugin worker build failed with exit code $LASTEXITCODE" }
    } finally { Pop-Location }

    if ((Split-Path -Parent $asuWork) -ne $asuParent -or (Split-Path -Parent $asuDestination) -ne $asuParent) {
        throw 'Output paths are outside the package directory.'
    }
    Add-Type -AssemblyName System.IO.Compression.FileSystem
    [IO.Compression.ZipFile]::CreateFromDirectory($asuStage, $asuZip, [IO.Compression.CompressionLevel]::Optimal, $true)
    [IO.File]::Move($asuZip, $asuDestination)
    Write-Output $asuDestination
} finally {
    foreach ($asuVariable in 'GOOS', 'GOARCH', 'CGO_ENABLED') {
        [Environment]::SetEnvironmentVariable($asuVariable, $asuGoEnv[$asuVariable], 'Process')
    }
    if ((Split-Path -Parent $asuWork) -eq $asuParent -and
        (Split-Path -Leaf $asuWork) -match '^\.asu-windows-package-[a-f0-9]{32}$' -and
        (Test-Path -LiteralPath $asuWork -PathType Container)) {
        Remove-Item -LiteralPath $asuWork -Recurse -Force
    }
}
