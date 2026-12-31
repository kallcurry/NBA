# The hosted Windows Server image omits the OS media stack.
if ($env:GITHUB_ACTIONS -eq "true" -and $env:RUNNER_ENVIRONMENT -eq "github-hosted" -and (Get-Command Get-WindowsFeature -ErrorAction SilentlyContinue)) {
  if (!(Get-WindowsFeature Server-Media-Foundation).Installed) {
    $media=Install-WindowsFeature Server-Media-Foundation
    Write-Host "Media Foundation status $($media.ExitCode) restart $($media.RestartNeeded)"
    if (!$media.Success) { throw "Media Foundation unavailable" }
  }
}
# Verify the declared edition length and actual rendered frames. A poster or preroll must fail.
$ErrorActionPreference='Stop'
$env:COURTSIDE_PLAYBACK_TEST='1'
$checks = @(
  @{ category='recap'; china='2612311318217401'; seconds=245; global='game-recap-hawks-112-bulls-111-dec-29'; globalSeconds=148 },
  @{ category='top10'; china='2612301637378901'; seconds=149; global='top-10-plays-december-29-2026'; globalSeconds=149 },
  @{ category='player'; china='2612311312259901'; seconds=192; global='cooper-flagg-dazzles-with-39-11-10-triple-double'; globalSeconds=333 }
)
function Test-CourtsideClip([string]$url,[int]$expected){
  $p=Start-Process .\app\Courtside.exe -ArgumentList '-clip',$url -PassThru
  $first=$null
  try {
    for($i=0;$i -lt 38;$i++){
      Start-Sleep 1
      $p.Refresh()
      if($p.HasExited){break}
      if($p.MainWindowTitle -notmatch '^frames:(\d+):(\d+):(\d+)$'){continue}
      if([Math]::Abs([int]$Matches[1]-$expected) -gt 2){continue}
      $sec=[int]$Matches[2]
      $count=[int]$Matches[3]
      if(!$first){$first=@($sec,$count)}
      if($sec-$first[0] -ge 5 -and $count-$first[1] -gt 60){
        Write-Host "Verified $url from $first to $sec seconds, $count frames"
        return $true
      }
    }
    Write-Host "No frame progression for $url"
    return $false
  } finally {
    if(!$p.HasExited){[void]$p.CloseMainWindow();if(!$p.WaitForExit(3500)){Stop-Process -Id $p.Id}}
  }
}
$failed=@()
foreach($check in $checks){
  if(Test-CourtsideClip "https://china.nba.cn/article/$($check.china)" $check.seconds){continue}
  if(Test-CourtsideClip "https://www.nba.com/watch/video/$($check.global)" $check.globalSeconds){continue}
  $failed+=$check.category
}
if($failed.Count){throw "Playback not verified for $failed"}
