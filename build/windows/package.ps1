# 由仓库根目录的 package-windows.cmd 调用，生成 bin\md-notes-amd64.msi。
# Windows PowerShell 5.1 需要 UTF-8 BOM 来正确读取中文。
$ErrorActionPreference = 'Stop'
$lock = $null
$resourceFile = $null

function Invoke-Step([string]$Title, [scriptblock]$Command) {
    Write-Host ""
    Write-Host $Title -ForegroundColor Cyan
    & $Command
    if ($LASTEXITCODE -ne 0) { throw "上一步命令失败，退出码 $LASTEXITCODE。" }
}

function Get-Sha256([string]$Path) {
    $stream = [IO.File]::OpenRead($Path)
    $sha = [Security.Cryptography.SHA256]::Create()
    try {
        return [BitConverter]::ToString($sha.ComputeHash($stream)).Replace('-', '')
    } finally {
        $sha.Dispose()
        $stream.Dispose()
    }
}

function Get-WixDirectory([string]$Cache) {
    $wix = Join-Path $Cache 'wix314'
    $required = @('candle.exe', 'light.exe', 'WixUIExtension.dll')
    if (@($required | Where-Object { -not (Test-Path -LiteralPath (Join-Path $wix $_) -PathType Leaf) }).Count -eq 0) {
        return $wix
    }

    $archive = Join-Path $Cache 'wix314-binaries.zip'
    $sha256 = '6AC824E1642D6F7277D0ED7EA09411A508F6116BA6FAE0AA5F2C7DAA2FF43D31'
    if (!(Test-Path -LiteralPath $archive) -or (Get-Sha256 $archive) -ne $sha256) {
        $url = 'https://github.com/wixtoolset/wix3/releases/download/wix3141rtm/wix314-binaries.zip'
        $download = "$archive.download"
        Write-Host '首次打包，正在下载便携版 WiX Toolset 3.14.1…'
        & curl.exe --fail --location --retry 2 --connect-timeout 20 --max-time 600 --output $download $url
        if ($LASTEXITCODE -ne 0) { throw "WiX 下载失败，退出码 $LASTEXITCODE。" }
        if ((Get-Sha256 $download) -ne $sha256) { throw 'WiX 安装工具的 SHA-256 校验失败。' }
        Move-Item -LiteralPath $download -Destination $archive -Force
    }

    New-Item -ItemType Directory -Force -Path $wix | Out-Null
    & tar.exe -xf $archive -C $wix
    if ($LASTEXITCODE -ne 0) { throw "WiX 解压失败，退出码 $LASTEXITCODE。" }
    foreach ($name in $required) {
        if (!(Test-Path -LiteralPath (Join-Path $wix $name) -PathType Leaf)) { throw "WiX 缓存缺少 $name。" }
    }
    return $wix
}

try {
    $root = Split-Path (Split-Path $PSScriptRoot -Parent) -Parent
    Set-Location -LiteralPath $root

    # 从尚未刷新的资源管理器窗口启动时，也能找到刚安装的工具。
    $env:PATH += ';' + [Environment]::GetEnvironmentVariable('Path', 'Machine')
    $env:PATH += ';' + [Environment]::GetEnvironmentVariable('Path', 'User')
    foreach ($tool in @('go.exe', 'node.exe', 'npm.cmd')) {
        if (!(Get-Command $tool -CommandType Application -ErrorAction SilentlyContinue)) {
            throw "找不到 $tool。请先安装 Go 1.26 和带 npm 的 Node.js 24。"
        }
    }

    $cache = (New-Item -ItemType Directory -Force -Path '.task\windows-package').FullName
    try {
        $lock = [IO.File]::Open((Join-Path $root '.task\package-windows.lock'), 'OpenOrCreate', 'ReadWrite', 'None')
    } catch {
        throw '无法取得打包锁，请检查是否已有打包任务在运行。'
    }

    $wix = Get-WixDirectory $cache
    $version = (Get-Content -Raw -Encoding UTF8 'build\windows\info.json' | ConvertFrom-Json).fixed.file_version
    $stage = (New-Item -ItemType Directory -Force -Path (Join-Path $cache 'stage')).FullName
    $exe = Join-Path $stage 'md-notes.exe'
    $msi = Join-Path $stage 'md-notes-amd64.msi'
    Write-Host "打包 MD Notes $version（Windows x64）"

    Invoke-Step '1/4  同步依赖并测试前端' {
        & npm.cmd --prefix frontend ci --prefer-offline --no-audit --no-fund
        if ($LASTEXITCODE -eq 0) { & npm.cmd --prefix frontend test }
    }
    Invoke-Step '2/4  构建前端' { & npm.cmd --prefix frontend run build }

    $env:GOOS = 'windows'
    $env:GOARCH = 'amd64'
    $env:CGO_ENABLED = '0'
    $resourceFile = Join-Path $root 'mdnotes_package_windows_amd64.syso'
    Invoke-Step '3/4  生成 Windows 资源并构建程序' {
        Push-Location -LiteralPath (Join-Path $PSScriptRoot 'resources')
        try {
            & go.exe run -mod=readonly . $PSScriptRoot $resourceFile
        } finally {
            Pop-Location
        }
        if ($LASTEXITCODE -eq 0) { & go.exe test ./... }
        if ($LASTEXITCODE -eq 0) {
            & go.exe build -mod=readonly -tags production -trimpath -buildvcs=false -ldflags '-w -s -H windowsgui' -o $exe .
        }
    }

    # 使用项目所依赖的 Wails 版本提供的 WebView2 引导程序。
    $wailsDir = & go.exe list -mod=readonly -m -f '{{.Dir}}' github.com/wailsapp/wails/v3
    if ($LASTEXITCODE -ne 0 -or !$wailsDir) { throw '找不到 Go 缓存中的 Wails 模块。' }
    $bootstrapper = Join-Path $wailsDir 'internal\commands\webview2\MicrosoftEdgeWebview2Setup.exe'
    Copy-Item -LiteralPath $bootstrapper -Destination 'build\windows\nsis\MicrosoftEdgeWebview2Setup.exe' -Force

    Invoke-Step '4/4  生成带安装向导的 MSI' {
        & (Join-Path $wix 'candle.exe') -nologo -arch x64 '-dNativeWix=1' "-dProductVersion=$version" "-dAppBinary=$exe" -out "$stage/" build/windows/msi/product.wxs build/windows/msi/ui.wxs
        if ($LASTEXITCODE -eq 0) {
            & (Join-Path $wix 'light.exe') -nologo -sval -ext WixUIExtension -out $msi (Join-Path $stage 'product.wixobj') (Join-Path $stage 'ui.wixobj')
        }
    }

    $bin = (New-Item -ItemType Directory -Force -Path 'bin').FullName
    Copy-Item -LiteralPath $exe,$msi -Destination $bin -Force
    Write-Host ""
    Write-Host "打包完成：$(Join-Path $bin 'md-notes-amd64.msi')" -ForegroundColor Green
    Write-Host '安装前请先完全退出正在运行的 MD Notes。'
    exit 0
} catch {
    Write-Host ""
    Write-Host "打包中止，$($_.Exception.Message)" -ForegroundColor Red
    exit 1
} finally {
    try {
        if ($resourceFile -and (Test-Path -LiteralPath $resourceFile)) { Remove-Item -LiteralPath $resourceFile -ErrorAction Continue }
    } finally {
        if ($lock) { $lock.Dispose() }
    }
}
