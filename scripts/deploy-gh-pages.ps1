$ErrorActionPreference = "Stop"
$env:PATH = "C:\Program Files\nodejs;C:\Program Files\Go\bin;" + $env:PATH

Write-Host "==> [1/3] Building GitHub Pages interactive Demo (ephemeral in-memory mode)..." -ForegroundColor Cyan
$env:VITE_DEMO_MODE = "true"
npm.cmd --prefix web run build:demo
Remove-Item Env:VITE_DEMO_MODE -ErrorAction SilentlyContinue

New-Item -ItemType Directory -Force -Path dist\gh-pages\builtin-assets | Out-Null
Copy-Item -Force image\logo.png dist\gh-pages\builtin-assets\logo.png
Copy-Item -Force image\Background.jpg dist\gh-pages\builtin-assets\Background.jpg
Copy-Item -Force dist\gh-pages\index.html dist\gh-pages\404.html
New-Item -ItemType File -Force -Path dist\gh-pages\.nojekyll | Out-Null

Write-Host "==> [2/3] Committing static bundle to gh-pages branch..." -ForegroundColor Cyan
$remoteUrl = git remote get-url origin
Push-Location dist\gh-pages
if (Test-Path .git) { Remove-Item -Recurse -Force .git }
git init -b gh-pages
git config user.name "biner6-coder"
git config user.email "biner6-coder@users.noreply.github.com"
git add -A
git commit -m "deploy: ServerAlive interactive live demo (ephemeral memory mode)"

Write-Host "==> [3/3] Pushing gh-pages branch to GitHub..." -ForegroundColor Cyan
git push -f $remoteUrl gh-pages:gh-pages
Pop-Location

Write-Host "==> Live Demo published to https://biner6-coder.github.io/ServerAlive/" -ForegroundColor Green
