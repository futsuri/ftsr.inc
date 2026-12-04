param(
    [Parameter(Mandatory)][ValidateSet(96,120,144,168,192)][int]$ExpectedDpi,
    [Parameter(Mandatory)][string]$ReportDirectory
)

. "$PSScriptRoot/env.ps1"
$out = (New-Item -ItemType Directory -Force -Path $ReportDirectory).FullName
$exe = Join-Path $out 'ftsr-ui.test.exe'
Invoke-Go test -c -o $exe ./internal/ui
Copy-Item -LiteralPath "$PSScriptRoot/app.manifest" -Destination "$exe.manifest"
$env:FTSR_GUI_TEST_DIR = $out
$env:FTSR_EXPECT_DPI = $ExpectedDpi
try {
    & $exe '-test.run=^TestServerWindowAcceptance$' '-test.v' '-test.timeout=25s' |
        Tee-Object -FilePath (Join-Path $out "server-$ExpectedDpi.txt")
    if ($LASTEXITCODE -ne 0) { throw 'Проверка окна Server завершилась ошибкой' }
} finally {
    Remove-Item Env:FTSR_GUI_TEST_DIR,Env:FTSR_EXPECT_DPI -ErrorAction SilentlyContinue
}

& "$ProjectRoot/docs/evidence/win10_window_probe.ps1" -BinaryDirectory "$ProjectRoot/build/Release" -ScratchRoot $out `
    -Report (Join-Path $out "release-$ExpectedDpi.json") -ExpectedDpi $ExpectedDpi
