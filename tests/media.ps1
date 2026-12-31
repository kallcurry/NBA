param([switch]$Inspect)
if ($Inspect) {
  Add-Type -AssemblyName UIAutomationClient
  Add-Type -AssemblyName UIAutomationTypes
  Add-Type -Name Player -Namespace Smoke -MemberDefinition @'
    [System.Runtime.InteropServices.DllImport("user32.dll")]
    public static extern bool PostMessage(IntPtr hWnd, uint Msg, int wParam, int lParam);
    [System.Runtime.InteropServices.DllImport("user32.dll")]
    public static extern IntPtr FindWindowEx(IntPtr hWnd, IntPtr after, string name, string caption);
'@
  Get-WindowsFeature Server-Media-Foundation | Format-Table Name,InstallState
}
function Read-Player([IntPtr]$handle) {
  $root=[System.Windows.Automation.AutomationElement]::FromHandle($handle)
  $items=$root.FindAll([System.Windows.Automation.TreeScope]::Descendants,[System.Windows.Automation.Condition]::TrueCondition)
  $labels=($items | ForEach-Object { $_.Current.Name } | Where-Object { $_ -and $_.Length -lt 120 } | Select-Object -Unique -First 18) -join ' '
  Write-Host "Player text $labels"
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
      if ($Inspect -and $i -in 10,22,55,98) {
        Read-Player $p.MainWindowHandle
        if ($i -eq 10 -and $p.MainWindowTitle -eq "frames:0:0:1") {
          $widget=$p.MainWindowHandle
          foreach($cls in 'Chrome_WidgetWin_0','Chrome_WidgetWin_1','Chrome_RenderWidgetHostHWND'){
            $next=[Smoke.Player]::FindWindowEx($widget,[IntPtr]::Zero,$cls,$null)
            if($next -ne [IntPtr]::Zero){$widget=$next}
          }
          if ($widget -ne $p.MainWindowHandle) {
            $xy=(295 -shl 16)+490
            [void][Smoke.Player]::PostMessage($widget,513,1,$xy)
            [void][Smoke.Player]::PostMessage($widget,514,0,$xy)
          }
        }
      }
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
