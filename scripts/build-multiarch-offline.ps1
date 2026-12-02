param(
    [string]$Tag = "latest"
)

$ErrorActionPreference = "Stop"
$env:PATH = "C:\Program Files\nodejs;C:\Program Files\Go\bin;" + $env:PATH

Write-Host "==> [1/4] Building Vue 3 frontend production bundle..." -ForegroundColor Cyan
npm.cmd --prefix web run build

New-Item -ItemType Directory -Force -Path dist | Out-Null

Write-Host "==> [2/4] Cross-compiling ServerAlive for linux/amd64 (x86_64)..." -ForegroundColor Cyan
$env:CGO_ENABLED = "0"
$env:GOOS = "linux"
$env:GOARCH = "amd64"
go build -trimpath -ldflags="-s -w" -o dist/serveralive-linux-amd64 ./cmd/server

Write-Host "==> [3/4] Cross-compiling ServerAlive for linux/arm64 (ARM64)..." -ForegroundColor Cyan
$env:GOOS = "linux"
$env:GOARCH = "arm64"
go build -trimpath -ldflags="-s -w" -o dist/serveralive-linux-arm64 ./cmd/server

# Restore host env for running packager tool
Remove-Item Env:GOOS -ErrorAction SilentlyContinue
Remove-Item Env:GOARCH -ErrorAction SilentlyContinue

Write-Host "==> [4/4] Packaging offline Docker loadable .tar images (amd64 & arm64)..." -ForegroundColor Cyan
go run scripts/pack_docker_tar.go `
    -bin dist/serveralive-linux-amd64 `
    -arch amd64 `
    -tag "serveralive/serveralive:$Tag" `
    -extra-tag "serveralive/serveralive:amd64" `
    -out "dist/serveralive-docker-linux-amd64.tar"

go run scripts/pack_docker_tar.go `
    -bin dist/serveralive-linux-arm64 `
    -arch arm64 `
    -tag "serveralive/serveralive:$Tag" `
    -extra-tag "serveralive/serveralive:arm64" `
    -out "dist/serveralive-docker-linux-arm64.tar"

Write-Host "==> All multi-arch Docker image archives are ready in ./dist!" -ForegroundColor Green
Get-ChildItem dist\*.tar | Select-Object Name, @{Name="Size(MB)";Expression={[math]::Round($_.Length / 1MB, 2)}}
