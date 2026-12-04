param(
    [Parameter(Mandatory)][string]$BinaryDirectory,
    [Parameter(Mandatory)][string]$ScratchRoot,
    [Parameter(Mandatory)][string]$Report,
    [int]$ExpectedDpi
)

$ErrorActionPreference = 'Stop'
if (-not ('FtsrWindowProbe' -as [type])) {
    Add-Type -TypeDefinition @'
using System;
using System.Runtime.InteropServices;
public static class FtsrWindowProbe {
    [DllImport("user32.dll")] public static extern uint GetDpiForWindow(IntPtr window);
}
'@
}
$BinaryDirectory = (Resolve-Path -LiteralPath $BinaryDirectory).Path
$ScratchRoot = (Resolve-Path -LiteralPath $ScratchRoot).Path
$run = (New-Item -ItemType Directory -Path (Join-Path $ScratchRoot ('windows-' + [Guid]::NewGuid().ToString('N')))).FullName
$owned = [Collections.Generic.List[Diagnostics.Process]]::new()
$checks = [Collections.Generic.List[object]]::new()
$normalExits = 0

function Start-Window([string]$Name, [string[]]$Arguments) {
    $start = [Diagnostics.ProcessStartInfo]::new((Join-Path $run "$Name.exe"))
    $start.WorkingDirectory = $run
    $start.UseShellExecute = $false
    $start.RedirectStandardError = $true
    foreach ($argument in $Arguments) { $start.ArgumentList.Add($argument) }
    $process = [Diagnostics.Process]::Start($start)
    $owned.Add($process)
    return $process
}

function Assert-MainWindow($Process, [string]$Title, [string]$Scenario) {
    $deadline = [DateTime]::UtcNow.AddSeconds(12)
    do {
        Start-Sleep -Milliseconds 100
        $Process.Refresh()
        if ($Process.HasExited) { throw "$Scenario завершился с кодом $($Process.ExitCode)" }
        if ($Process.MainWindowTitle -eq $Title) {
            $dpi = [FtsrWindowProbe]::GetDpiForWindow($Process.MainWindowHandle)
            if ($dpi -eq 0 -or ($ExpectedDpi -and $dpi -ne $ExpectedDpi)) {
                throw "$Scenario получил DPI $dpi, ожидалось $ExpectedDpi"
            }
            $checks.Add([ordered]@{
                scenario = $Scenario
                title = $Title
                session = $Process.SessionId
                dpi = $dpi
                result = 'pass'
            })
            return
        }
        if ($Process.MainWindowTitle -eq 'ftsr.inc · Ошибка запуска') {
            throw "$Scenario открыл окно ошибки запуска"
        }
    } while ([DateTime]::UtcNow -lt $deadline)
    throw "$Scenario не открыл главное окно за 12 секунд"
}

try {
    foreach ($file in @('Client.exe','Client.exe.manifest','Server.exe','Server.exe.manifest')) {
        Copy-Item -LiteralPath (Join-Path $BinaryDirectory $file) -Destination $run
    }
    $build = Get-Content -LiteralPath (Join-Path $BinaryDirectory 'BUILD_INFO.json') -Raw | ConvertFrom-Json
    $server = Start-Window Server @('--address','127.0.0.1:0','--data','server','--ready','ready.json','--name','Учебный узел')
    Assert-MainWindow $server 'ftsr.inc · Видимый учебный агент' 'server'
    $ready = Get-Content -LiteralPath (Join-Path $run 'ready.json') -Raw | ConvertFrom-Json
    $fresh = Start-Window Client @('--address',$ready.Address,'--token-file','server/token.txt','--data','client-fresh')
    Assert-MainWindow $fresh 'ftsr.inc · Лаборатория станций' 'client-fresh'
    $settings = (New-Item -ItemType Directory -Path (Join-Path $run 'client-saved')).FullName
    '{"Nodes":[{"Name":"Старый профиль","Address":"127.0.0.1:99999","TokenFile":"old.txt"}],"Sound":true,"IntervalMS":2375}' |
        Set-Content -LiteralPath (Join-Path $settings 'settings.json') -Encoding utf8
    $configured = Start-Window Client @('--data','client-saved')
    Assert-MainWindow $configured 'ftsr.inc · Лаборатория станций' 'client-saved-2375-legacy-port'

    foreach ($process in @($configured,$fresh,$server)) {
        if ($process.CloseMainWindow() -and $process.WaitForExit(3000)) {
            if ($process.ExitCode -ne 0 -or $process.StandardError.ReadToEnd()) {
                throw "Процесс $($process.Id) завершился с ошибкой"
            }
            $normalExits++
        }
    }

    $platform = Get-ItemProperty 'HKLM:/SOFTWARE/Microsoft/Windows NT/CurrentVersion'
    [ordered]@{
        result = 'pass'
        date = Get-Date -Format yyyy-MM-dd
        os = $platform.ProductName
        display_version = $platform.DisplayVersion
        os_build = $platform.CurrentBuild
        architecture = [string][Runtime.InteropServices.RuntimeInformation]::OSArchitecture
        build_id = $build.build_id
        source_sha256 = $build.source_sha256
        git_revision = $build.git_revision
        source_dirty = $build.source_dirty
        checks = $checks
        normal_exit_count = $normalExits
        scope = 'Native main windows with fresh settings and a legacy invalid port. No interactive or visual assertions.'
    } | ConvertTo-Json -Depth 6 | Set-Content -LiteralPath $Report -Encoding utf8
} finally {
    foreach ($process in $owned) {
        if (!$process.HasExited) {
            $process.Kill()
            $process.WaitForExit()
        }
        $process.Dispose()
    }
    # Удаляется только созданный этим запуском каталог с тестовыми данными.
    $resolvedRun = (Resolve-Path -LiteralPath $run).Path
    if ([IO.Path]::GetDirectoryName($resolvedRun) -eq $ScratchRoot) {
        Remove-Item -LiteralPath $resolvedRun -Recurse -Force
    }
}
