$env:COURTSIDE_PLAYBACK_TEST='1'
$ps=@{}
$first=@{}
$passed=@{}
foreach($clip in @('https://www.nba.com/watch/video/game-recap-hawks-112-bulls-111-dec-29','https://www.nba.com/watch/video/top-10-plays-december-29-2026','https://www.nba.com/watch/video/highlights-from-aj-dybantsa-25-point-game-2')){
 $ps[$clip]=Start-Process .\app\Courtside.exe -ArgumentList '-clip',$clip -PassThru
 Start-Sleep 1
}
for($i=0;$i -lt 12;$i++){
 Start-Sleep 4
 foreach($key in $ps.Keys){$p=$ps[$key];$p.Refresh();Write-Host "$($key.Substring(20)) $($p.MainWindowTitle)"
 if ($p.MainWindowTitle -match "^frames:(\d+):(\d+):(\d+)$") {
 if (!$first.ContainsKey($key)) { $first[$key]=@([int]$Matches[1],[int]$Matches[2],[int]$Matches[3]) }
 if ([int]$Matches[1] -eq $first[$key][0] -and [int]$Matches[2] -ge ($first[$key][1]+5) -and [int]$Matches[3] -gt ($first[$key][2]+60)) { $passed[$key]=$true }
 }
 }
}
foreach($p in $ps.Values){if(!$p.HasExited){Stop-Process -Id $p.Id}}
if($ps.Count -ne 3){throw 'Missing samples'}

if($passed.Count -ne 3){throw "Only $($passed.Count) videos advanced"}
