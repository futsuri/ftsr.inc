param([ValidateSet('Debug','Release')][string]$Configuration='Release')
. "$PSScriptRoot/env.ps1"
. "$PSScriptRoot/source-info.ps1"
Invoke-Go mod download
$Info = Get-SourceInfo
$Destination = Join-Path $ProjectRoot "build/$Configuration"
New-Item -ItemType Directory -Force -Path $Destination | Out-Null
foreach ($AppName in @('client','server')) {
 $TargetName = (Get-Culture).TextInfo.ToTitleCase($AppName)
 $Target = Join-Path $Destination "$TargetName.exe"
 $Temporary = Join-Path $Destination ("$TargetName-" + [Guid]::NewGuid().ToString("N") + ".exe")
 if ($Configuration -eq 'Debug') { Invoke-Go build -trimpath '-gcflags=all=-N -l' "-ldflags=-X complex/internal/app.Version=$($Info.build_id)" -o $Temporary "./cmd/$AppName" }
 else { Invoke-Go build -trimpath "-ldflags=-s -w -H windowsgui -X complex/internal/app.Version=$($Info.build_id)" -o $Temporary "./cmd/$AppName" }
 Move-Item -LiteralPath $Temporary -Destination $Target -Force
 Copy-Item -LiteralPath "$PSScriptRoot/app.manifest" -Destination "$Target.manifest"
}
$Info.configuration = $Configuration
$Info | ConvertTo-Json | Set-Content -LiteralPath (Join-Path $Destination 'BUILD_INFO.json') -Encoding utf8
Write-Output "Built $Configuration windows/amd64 [$($Info.build_id)]"
