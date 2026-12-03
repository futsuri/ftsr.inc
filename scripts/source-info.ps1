function Get-SourceInfo {
 $Paths = @('go.mod','go.sum')
 $Paths += @(Get-ChildItem cmd,internal,tests,scripts -Recurse -File | ForEach-Object { [IO.Path]::GetRelativePath($ProjectRoot,$_.FullName).Replace([char]92,[char]47) })
 $Hash = [Security.Cryptography.IncrementalHash]::CreateHash([Security.Cryptography.HashAlgorithmName]::SHA256)
 try { foreach ($Relative in ($Paths | Sort-Object -CaseSensitive)) { $Hash.AppendData([Text.Encoding]::UTF8.GetBytes($Relative + [char]0)); $Hash.AppendData([IO.File]::ReadAllBytes((Join-Path $ProjectRoot $Relative))) }; $SourceHash = [Convert]::ToHexString($Hash.GetHashAndReset()).ToLowerInvariant() } finally { $Hash.Dispose() }
 $Revision = & git rev-parse HEAD
 if ($LASTEXITCODE -ne 0) { throw 'Cannot determine Git revision' }
 $Dirty = [bool](& git status --porcelain)
 return [ordered]@{ source_sha256=$SourceHash; build_id=$SourceHash.Substring(0,16); git_revision=$Revision.Trim(); source_dirty=$Dirty; go_version=(& go env GOVERSION); target='windows/amd64'; gui='Walk'; interactive_ui_verified=$false }
}
