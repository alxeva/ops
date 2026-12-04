# 本地构建：生成可直接双击运行的 build 目录
# 用法：.\build-local.ps1
$ErrorActionPreference = 'Stop'
$root = $PSScriptRoot

# 1. 编译后端（版本号取自 server/internal/version/version.go；-C 指定模块目录，不依赖当前路径）
go build -C "$root\server" -trimpath -ldflags="-s -w" -o "$root\build\ops.exe" ./cmd/api
if ($LASTEXITCODE -ne 0) { throw "go build failed" }

# 2. 复制配置与迁移脚本（双击运行时按 exe 同级目录查找）
# 先清空迁移目录再复制，避免 Copy-Item -Recurse 在目标已存在时嵌套复制导致旧文件残留
New-Item -ItemType Directory -Force -Path "$root\build\configs" | Out-Null
if (Test-Path "$root\server\configs\config.yaml") {
    Copy-Item "$root\server\configs\config.yaml" "$root\build\configs\config.yaml" -Force
} else {
    Write-Warning "未找到 server\configs\config.yaml，请先从 config.example.yaml 复制并填写真实配置"
}
if (Test-Path "$root\build\migrations") { Remove-Item "$root\build\migrations" -Recurse -Force }
Copy-Item "$root\server\migrations" "$root\build\migrations" -Recurse

Write-Host ""
Write-Host "构建完成: build\ops.exe （双击即可运行，日志输出到 build\logs\）"
Write-Host "提示: 双击弹出的控制台窗口需保持开启，关闭窗口即停止服务"
