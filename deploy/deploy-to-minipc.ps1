# 100ACG 一键部署到小主机(Windows PowerShell)
#
# 前提:
#   - 本机已能免密 SSH 到小主机: ssh acg@192.168.137.2
#   - 本机已安装 Go(用于交叉编译 Linux 二进制)
#   - 小主机上 SakuraFrp 隧道已把 100acg.cc 转到 127.0.0.1:8080
#
# 用法(在仓库根目录):
#   powershell -ExecutionPolicy Bypass -File deploy\deploy-to-minipc.ps1
#
# 说明:会停止原来占用 8080 的临时静态页(python http.server),
#       然后用 systemd 服务 100acg 常驻运行。

$ErrorActionPreference = 'Stop'

$Root = Split-Path -Parent $PSScriptRoot
Set-Location $Root

$Target  = 'acg@192.168.137.2'
$AppDir  = '/opt/100acg'
$DataDir = '/data/100acg'

Write-Host '==> 交叉编译 Linux amd64 二进制' -ForegroundColor Cyan
$env:GOOS = 'linux'
$env:GOARCH = 'amd64'
$env:CGO_ENABLED = '0'
go build -o build/happyblog .
if ($LASTEXITCODE -ne 0) { throw 'go build 失败' }

Write-Host '==> 准备服务器目录' -ForegroundColor Cyan
ssh $Target "sudo mkdir -p $AppDir $DataDir && sudo chown -R acg:acg $DataDir"

Write-Host '==> 停止占用 8080 的临时静态页' -ForegroundColor Cyan
ssh $Target 'sudo pkill -f "http.server 8080" || true'

Write-Host '==> 上传二进制与服务单元' -ForegroundColor Cyan
scp build/happyblog "$Target:/tmp/happyblog"
scp deploy/100acg.service "$Target:/tmp/100acg.service"

Write-Host '==> 安装并启动服务' -ForegroundColor Cyan
ssh $Target 'sudo install -o acg -g acg -m 0755 /tmp/happyblog /opt/100acg/happyblog'
ssh $Target 'sudo install -m 0644 /tmp/100acg.service /etc/systemd/system/100acg.service'
ssh $Target 'sudo systemctl daemon-reload'
ssh $Target 'sudo systemctl enable --now 100acg'
ssh $Target 'sudo systemctl --no-pager --full status 100acg | head -n 20'

Write-Host ''
Write-Host '部署完成。后续:' -ForegroundColor Green
Write-Host '  1) 浏览器打开 https://100acg.cc 完成安装向导(数据库选 SQLite,数据落在 /data/100acg)'
Write-Host '  2) 安装后在后台「设置 → 系统配置」填写 七牛 与 SMTP'
Write-Host "  3) 查看日志: ssh $Target 'journalctl -u 100acg -n 50 --no-pager'"
Write-Host "  4) 重启服务: ssh $Target 'sudo systemctl restart 100acg'"
