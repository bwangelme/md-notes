# 由仓库根目录的 package-windows.cmd 调用，生成 bin\md-notes-amd64.msi。
# 本文件需保留 UTF-8 BOM，否则 Windows PowerShell 5.1 会读错中文。
$ErrorActionPreference = 'Stop'
$lock = $null

# PowerShell 5.1 不会因外部命令返回非零而停止，需要逐个检查。
function Invoke-Step([string]$Title, [scriptblock]$Command) {
    Write-Host ''
    Write-Host $Title -ForegroundColor Cyan
    & $Command
    if ($LASTEXITCODE -ne 0) { throw "上一步命令失败，退出码 $LASTEXITCODE。" }
}

function Test-Tool([string]$Name) {
    return [bool](Get-Command $Name -CommandType Application -ErrorAction SilentlyContinue)
}

try {
    $root = Split-Path (Split-Path $PSScriptRoot -Parent) -Parent
    Set-Location -LiteralPath $root

    # go install 的目录和 WiX 的安装目录默认都可能不在 PATH 中。
    if (Test-Tool 'go') {
        $goBin = & go env GOBIN
        if (-not $goBin) { $goBin = Join-Path ((& go env GOPATH) -split ';')[0] 'bin' }
        $env:PATH += ";$goBin"
    }
    if (-not (Test-Tool 'candle')) {
        $candidates = @()
        if ($env:WIX) { $candidates += Join-Path $env:WIX 'bin' }
        if (${env:ProgramFiles(x86)}) { $candidates += Join-Path ${env:ProgramFiles(x86)} 'WiX Toolset v3.14\bin' }
        foreach ($dir in $candidates) {
            if (Test-Path -LiteralPath (Join-Path $dir 'candle.exe')) {
                $env:PATH += ";$dir"
                break
            }
        }
    }

    $hints = [ordered]@{
        node   = '安装 Node.js 24：https://nodejs.org/'
        npm    = '随 Node.js 一起安装：https://nodejs.org/'
        go     = '安装 Go 1.26：https://go.dev/dl/'
        wails3 = '运行 go install github.com/wailsapp/wails/v3/cmd/wails3@v3.0.0'
        candle = '安装 WiX Toolset 3.14：https://github.com/wixtoolset/wix3/releases'
        light  = '安装 WiX Toolset 3.14：https://github.com/wixtoolset/wix3/releases'
    }
    $missing = @($hints.Keys | Where-Object { -not (Test-Tool $_) })
    if ($missing.Count) {
        $lines = $missing | ForEach-Object { "  $_  $($hints[$_])" }
        throw "缺少以下工具，安装后请重新打开窗口再试：`n$($lines -join "`n")"
    }

    # 防止重复双击导致两个构建同时改写 node_modules 和 bin。
    New-Item -ItemType Directory -Force -Path '.task' | Out-Null
    try {
        $lock = [IO.File]::Open((Join-Path $root '.task\package-windows.lock'), 'OpenOrCreate', 'ReadWrite', 'None')
    } catch {
        throw '已有打包任务在运行。'
    }

    $version = (Get-Content -Raw -Encoding UTF8 'build\windows\info.json' | ConvertFrom-Json).fixed.file_version
    $msi = Join-Path $root 'bin\md-notes-amd64.msi'
    Write-Host "打包 MD Notes $version（Windows x64）"

    Invoke-Step '1/3  按锁文件同步前端依赖' { npm.cmd --prefix frontend ci --prefer-offline --no-audit --no-fund }
    Invoke-Step '2/3  运行测试' { npm.cmd --prefix frontend test }
    # wails3 会先构建前端和 md-notes.exe，再用 WiX 生成安装包。
    Invoke-Step '3/3  构建应用和安装包' { wails3 task windows:package FORMAT=msi ARCH=amd64 FRONTEND_DEPS_INSTALLED=true }
    if (-not (Test-Path -LiteralPath $msi)) { throw "没有找到生成的安装包：$msi" }

    Write-Host ''
    Write-Host "打包完成：$msi" -ForegroundColor Green
    Write-Host '安装前请先完全退出正在运行的 MD Notes。'
    exit 0
} catch {
    Write-Host ''
    Write-Host "打包中止，$($_.Exception.Message)" -ForegroundColor Red
    exit 1
} finally {
    if ($lock) { $lock.Dispose() }
}
