$ErrorActionPreference = 'Stop'
$ProjectRoot = Split-Path $PSScriptRoot -Parent
New-Item -ItemType Directory -Force -Path (Join-Path $ProjectRoot 'build') | Out-Null
Set-Content -LiteralPath (Join-Path $ProjectRoot 'build/go.mod') -Value 'module complex.build' -Encoding utf8
$env:GOPATH = Join-Path $ProjectRoot 'build/cache/gopath'
$env:GOMODCACHE = Join-Path $ProjectRoot 'build/cache/mod'
$env:GOCACHE = Join-Path $ProjectRoot 'build/cache/go'
$env:CGO_ENABLED = '0'
$env:GOOS = 'windows'
$env:GOARCH = 'amd64'
function Invoke-Go { & go @args; if ($LASTEXITCODE -ne 0) { throw "go failed: $args ($LASTEXITCODE)" } }
Set-Location -LiteralPath $ProjectRoot

$env:GOTOOLCHAIN = 'local'
