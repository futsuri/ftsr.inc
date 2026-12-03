. "$PSScriptRoot/env.ps1"
. "$PSScriptRoot/source-info.ps1"
$Report = Join-Path $ProjectRoot 'reports'
New-Item -ItemType Directory -Force -Path $Report | Out-Null
$Info = Get-SourceInfo
$GoFiles = @(Get-ChildItem cmd,internal,tests -Filter *.go -Recurse -File)
$Unformatted = & gofmt -l @($GoFiles.FullName)
if ($LASTEXITCODE -ne 0 -or $Unformatted) { throw "gofmt: $Unformatted" }
[IO.File]::WriteAllText((Join-Path $Report 'vet.txt'),'')
& go vet ./... 2>&1 | Tee-Object -FilePath (Join-Path $Report 'vet.txt')
if ($LASTEXITCODE -ne 0) { throw 'go vet failed' }
& go test -json -count=1 -timeout=90s ./... | Tee-Object -FilePath (Join-Path $Report 'tests.jsonl')
if ($LASTEXITCODE -ne 0) { throw 'go test failed' }
$Info.gofmt = 'pass'
$Info.vet = 'pass'
$Info.tests = 'pass'
$Info.race = 'not_available: CGO=0; C compiler absent'
$Info | ConvertTo-Json | Set-Content -LiteralPath (Join-Path $Report 'validation.json') -Encoding utf8
