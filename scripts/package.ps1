. "$PSScriptRoot/env.ps1"
. "$PSScriptRoot/source-info.ps1"
$Info = Get-SourceInfo
$Validation = Get-Content -LiteralPath 'reports/validation.json' -Raw | ConvertFrom-Json
if ($Validation.source_sha256 -ne $Info.source_sha256 -or $Validation.tests -ne 'pass') { throw 'Current sources must pass scripts/test.ps1 before packaging' }
$Built = Get-Content -LiteralPath 'build/Release/BUILD_INFO.json' -Raw | ConvertFrom-Json
if ($Built.source_sha256 -ne $Info.source_sha256) { throw 'Release build does not match sources' }
$Stage = Join-Path $ProjectRoot ('dist/stage-' + [Guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Path $Stage | Out-Null
foreach ($Name in @('Client.exe','Client.exe.manifest','Server.exe','Server.exe.manifest','BUILD_INFO.json')) { Copy-Item -LiteralPath (Join-Path $ProjectRoot "build/Release/$Name") -Destination $Stage }
Copy-Item -LiteralPath 'README.md' -Destination $Stage
Copy-Item -LiteralPath 'docs' -Destination $Stage -Recurse
New-Item -ItemType Directory -Path (Join-Path $Stage 'LICENSES') | Out-Null
Copy-Item -LiteralPath (Join-Path (& go env GOROOT) 'LICENSE') -Destination (Join-Path $Stage 'LICENSES/Go.txt')
foreach ($Dependency in @('github.com/lxn/walk@v0.0.0-20210112085537-c389da54e794','github.com/lxn/win@v0.0.0-20210218163916-a377121e959e','golang.org/x/sys@v0.30.0','gopkg.in/!knetic/govaluate.v3@v3.0.0')) {
 $DependencyPath = Join-Path $env:GOMODCACHE $Dependency
 $License = Get-ChildItem -LiteralPath $DependencyPath -File | Where-Object Name -Match '^LICEN[SC]E' | Select-Object -First 1
 if (!$License) { throw "Dependency license missing: $Dependency" }
 $LicenseName = $Dependency.Replace('/','_').Replace('@','_') + '.txt'
 Copy-Item -LiteralPath $License.FullName -Destination (Join-Path $Stage "LICENSES/$LicenseName")
}
$env:COMPLEX_BIN_DIR = $Stage
try { & go test -json -count=1 -timeout=90s -run TestSeparateProcesses ./tests/integration | Tee-Object -FilePath 'reports/relocated.jsonl'; if ($LASTEXITCODE -ne 0) { throw 'Relocated Release integration failed' } } finally { Remove-Item Env:COMPLEX_BIN_DIR -ErrorAction SilentlyContinue }
Copy-Item -LiteralPath 'reports/relocated.jsonl' -Destination (Join-Path $Stage 'docs/evidence/relocated.jsonl')
$Checksums = foreach ($File in (Get-ChildItem -LiteralPath $Stage -Recurse -File | Sort-Object FullName)) { $Relative = [IO.Path]::GetRelativePath($Stage,$File.FullName); "$((Get-FileHash -LiteralPath $File.FullName -Algorithm SHA256).Hash.ToLowerInvariant())  $Relative" }
$Checksums | Set-Content -LiteralPath (Join-Path $Stage 'SHA256SUMS.txt') -Encoding utf8
$Archive = Join-Path (Split-Path $ProjectRoot -Parent) 'ftsr.inc-Release.zip'
Compress-Archive -Path (Join-Path $Stage '*') -DestinationPath $Archive -Force
Write-Output "Verified relocated Release package: $Archive"
