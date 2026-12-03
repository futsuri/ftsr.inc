param([ValidateSet('Debug','Release')][string]$Configuration='Release')
. "$PSScriptRoot/env.ps1"
Invoke-Go mod download
$Destination = Join-Path $ProjectRoot "build/$Configuration"
New-Item -ItemType Directory -Force -Path $Destination | Out-Null
foreach ($AppName in @('client','server')) {
 $TargetName = (Get-Culture).TextInfo.ToTitleCase($AppName)
 $Target = Join-Path $Destination "$TargetName.exe"
 if ($Configuration -eq 'Debug') { Invoke-Go build -trimpath '-gcflags=all=-N -l' -o $Target "./cmd/$AppName" }
 else { Invoke-Go build -trimpath '-ldflags=-s -w -H windowsgui' -o $Target "./cmd/$AppName" }
 Copy-Item -LiteralPath "$PSScriptRoot/app.manifest" -Destination "$Target.manifest"
}
Write-Output "Built $Configuration windows/amd64"
