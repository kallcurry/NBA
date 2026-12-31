$env:COURTSIDE_PLAYBACK_TEST='1'
$ps=@{}
foreach($clip in @('https://www.nba.com/watch/video/game-recap-hawks-112-bulls-111-dec-29','https://www.nba.com/watch/video/top-10-plays-december-29-2026','https://www.nba.com/watch/video/highlights-from-aj-dybantsa-25-point-game-2')){
 $ps[$clip]=Start-Process .\app\Courtside.exe -ArgumentList '-clip',$clip -PassThru
 Start-Sleep 1
}
for($i=0;$i -lt 12;$i++){
 Start-Sleep 4
 foreach($key in $ps.Keys){$p=$ps[$key];$p.Refresh();Write-Host "$($key.Substring(20)) $($p.MainWindowTitle)"}
}
foreach($p in $ps.Values){if(!$p.HasExited){Stop-Process -Id $p.Id}}
