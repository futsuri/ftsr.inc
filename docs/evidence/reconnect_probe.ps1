param(
 [Parameter(Mandatory)][string]$BinaryDirectory,
 [Parameter(Mandatory)][string]$ScratchRoot,
 [Parameter(Mandatory)][string]$Report
)
$ErrorActionPreference = 'Stop'
$BinaryDirectory = [IO.Path]::GetFullPath($BinaryDirectory)
$ScratchRoot = [IO.Path]::GetFullPath($ScratchRoot)
$runDirectory = Join-Path $ScratchRoot ('reconnect-' + [Guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Path $runDirectory | Out-Null
$ownedProcesses = [Collections.Generic.List[Diagnostics.Process]]::new()
function Start-Owned([string]$Name, [string[]]$Arguments) {
 $start = [Diagnostics.ProcessStartInfo]::new((Join-Path $BinaryDirectory $Name))
 $start.WorkingDirectory = $BinaryDirectory
 $start.UseShellExecute = $false
 $start.CreateNoWindow = $true
 $start.RedirectStandardOutput = $true
 $start.RedirectStandardError = $true
 foreach ($argument in $Arguments) { $start.ArgumentList.Add($argument) }
 $process = [Diagnostics.Process]::Start($start)
 $ownedProcesses.Add($process)
 return [pscustomobject]@{ Process=$process; Output=$process.StandardOutput.ReadToEndAsync(); Error=$process.StandardError.ReadToEndAsync() }
}
function Wait-Owned($Run) {
 if (!$Run.Process.WaitForExit(10000)) { throw 'Owned process exceeded deadline' }
 return [pscustomobject]@{ Code=$Run.Process.ExitCode; Output=$Run.Output.GetAwaiter().GetResult(); Error=$Run.Error.GetAwaiter().GetResult() }
}
try {
 $info = Get-Content -LiteralPath (Join-Path $BinaryDirectory 'BUILD_INFO.json') -Raw | ConvertFrom-Json
 foreach ($name in @('Client.exe','Server.exe')) {
  $version = Wait-Owned (Start-Owned $name @('--version'))
  if ($version.Code -ne 0 -or $version.Output.Trim() -ne $info.build_id) { throw 'Wrong executable version' }
 }
 $ready = Join-Path $runDirectory 'ready.json'
 $token = Join-Path $runDirectory 'token.txt'
 $address = '127.0.0.1:0'
 $successfulQueries = 0
 for ($cycle=0; $cycle -lt 2; $cycle++) {
  if (Test-Path -LiteralPath $ready) { Remove-Item -LiteralPath $ready }
  $server = Start-Owned 'Server.exe' @('--headless','--address',$address,'--data',$runDirectory,'--ready',$ready,'--token-file',$token,'--name','RECONNECT','--lifetime','4s')
  $deadline = [DateTime]::UtcNow.AddSeconds(3)
  while (!(Test-Path -LiteralPath $ready) -and [DateTime]::UtcNow -lt $deadline -and !$server.Process.HasExited) { Start-Sleep -Milliseconds 20 }
  if (!(Test-Path -LiteralPath $ready)) { throw 'Server not ready' }
  $node = Get-Content -LiteralPath $ready -Raw | ConvertFrom-Json
  if ($cycle -gt 0 -and $node.Address -ne $address) { throw 'Restart changed address' }
  $address = $node.Address
  if ($node.Name -ne 'RECONNECT') { throw 'Wrong profile' }
  foreach ($request in 1..2) {
   $client = Wait-Owned (Start-Owned 'Client.exe' @('--headless','--address',$address,'--token-file',$token,'--operation','N12'))
   if ($client.Code -ne 0) { throw 'Connected query failed' }
   $response = $client.Output | ConvertFrom-Json
   if (!$response.ok -or $null -eq $response.state) { throw 'Invalid successful response' }
   $successfulQueries++
  }
  $exit = Wait-Owned $server
  if ($exit.Code -ne 0) { throw 'Server shutdown failed' }
  $offline = Wait-Owned (Start-Owned 'Client.exe' @('--headless','--address',$address,'--token-file',$token,'--operation','N12'))
  if ($offline.Code -eq 0 -or !$offline.Error.Trim()) { throw 'Offline query did not fail visibly' }
 }
 [ordered]@{
  result='pass'; build_id=$info.build_id; source_sha256=$info.source_sha256
  binary_git_revision=$info.git_revision; cycles=2; successful_queries=$successfulQueries
  graceful_shutdowns=2; offline_failures=2; same_address_and_token=$true
  scope='Separate headless Client processes reconnect after graceful Server restart; no GUI registry or inter-machine claim'
 } | ConvertTo-Json | Set-Content -LiteralPath $Report -Encoding utf8
} finally {
 foreach ($process in $ownedProcesses) {
  if (!$process.HasExited) { $process.Kill(); $process.WaitForExit() }
  $process.Dispose()
 }
 # Удаляется только созданный этим запуском каталог внутри явно указанной scratch-области.
 $resolved = [IO.Path]::GetFullPath($runDirectory)
 $prefix = $ScratchRoot.TrimEnd([IO.Path]::DirectorySeparatorChar) + [IO.Path]::DirectorySeparatorChar
 if (!$resolved.StartsWith($prefix, [StringComparison]::OrdinalIgnoreCase)) { throw 'Unsafe cleanup path' }
 Remove-Item -LiteralPath $resolved -Recurse -Force
}
