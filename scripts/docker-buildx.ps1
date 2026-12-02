param(
    [string]$Image = "serveralive/serveralive",
    [string]$Tag = "latest",
    [switch]$Push
)

$ErrorActionPreference = "Stop"

Write-Host "==> Ensuring Docker Buildx multi-arch builder..." -ForegroundColor Cyan
$builderExists = docker buildx ls | Select-String "sa-multiarch"
if (-not $builderExists) {
    docker buildx create --name sa-multiarch --driver docker-container --use | Out-Null
} else {
    docker buildx use sa-multiarch | Out-Null
}

if ($Push) {
    Write-Host "==> Building and pushing multi-arch image ($Image`:$Tag) for linux/amd64,linux/arm64..." -ForegroundColor Green
    docker buildx build --platform linux/amd64,linux/arm64 -t "$Image`:$Tag" --push .
} else {
    Write-Host "==> Building local multi-arch OCI archive and per-arch Docker tarballs in ./dist..." -ForegroundColor Green
    New-Item -ItemType Directory -Force -Path dist | Out-Null
    docker buildx build --platform linux/amd64 -t "$Image`:$Tag-amd64" --output type=docker,dest=dist/serveralive-linux-amd64.tar .
    docker buildx build --platform linux/arm64 -t "$Image`:$Tag-arm64" --output type=docker,dest=dist/serveralive-linux-arm64.tar .
    Write-Host "==> Done! Exported dist/serveralive-linux-amd64.tar and dist/serveralive-linux-arm64.tar" -ForegroundColor Green
}
