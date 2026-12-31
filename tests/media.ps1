# The hosted Windows Server image omits the OS media stack.
if ($env:GITHUB_ACTIONS -eq "true" -and $env:RUNNER_ENVIRONMENT -eq "github-hosted" -and (Get-Command Get-WindowsFeature -ErrorAction SilentlyContinue)) {
  if (!(Get-WindowsFeature Server-Media-Foundation).Installed) {
    $media=Install-WindowsFeature Server-Media-Foundation
    Write-Host "Media Foundation status $($media.ExitCode) restart $($media.RestartNeeded)"
    if (!$media.Success) { throw "Media Foundation unavailable" }
  }
}
# Public providers can restrict playback by region. Do not count the poster or a preroll.
$env:COURTSIDE_PLAYBACK_TEST='1'
$clips=@{w410399hddi=227; n4103tj4pmd=57; j4103bttfv8=168}
$players=@{}
$first=@{}
$state=@{}
try {
  foreach ($id in $clips.Keys) {
    $players[$id]=Start-Process .\app\Courtside.exe -ArgumentList '-clip',"https://v.qq.com/x/page/$id.html" -PassThru
    Start-Sleep -Seconds 1
  }
  for ($i=0; $i -lt 110 -and $players.Count; $i++) {
    Start-Sleep -Seconds 1
    foreach ($id in @($players.Keys)) {
      $p=$players[$id]
      $p.Refresh()
      if ($p.MainWindowTitle -ne $state[$id] -and $i % 5 -eq 0) {
        $state[$id]=$p.MainWindowTitle
        Write-Host "$id sample $($state[$id])"
      }
      if ($p.MainWindowTitle -match '^frames:(\d+):(\d+):(\d+)$' -and [int]$Matches[1] -in (($clips[$id]-1)..($clips[$id]+1))) {
        $sec=[int]$Matches[2]
        $frames=[int]$Matches[3]
        if (!$first.ContainsKey($id)) { $first[$id]=@($sec,$frames) }
        if ($sec -ge ($first[$id][0]+4) -and $frames -gt ($first[$id][1]+30)) {
          Write-Host "$id verified $($p.MainWindowTitle) from $($first[$id])"
          [void]$p.CloseMainWindow()
          $players.Remove($id)
        }
      }
    }
  }
  if ($players.Count) { throw "No verified main video for $($players.Keys)" }
} finally {
  foreach ($p in $players.Values) { if (!$p.HasExited) { Stop-Process -Id $p.Id } }
}
