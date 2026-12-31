$env:COURTSIDE_PLAYBACK_TEST='1'
$ps=@{}
foreach($clip in @('https://v.qq.com/x/page/n41032zqc7p.html','https://china.nba.cn/article/2612311318217401','https://china.nba.cn/article/2612301637378901','https://china.nba.cn/article/2612311312259901')){
 $ps[$clip]=Start-Process .\app\Courtside.exe -ArgumentList '-clip',$clip -PassThru
 Start-Sleep 1
}
for($i=0;$i -lt 12;$i++){
 Start-Sleep 4
 foreach($key in $ps.Keys){$p=$ps[$key];$p.Refresh();Write-Host "$($key.Substring(20)) $($p.MainWindowTitle)"}
}
foreach($p in $ps.Values){if(!$p.HasExited){Stop-Process -Id $p.Id}}
