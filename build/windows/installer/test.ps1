# Installs, checks and uninstalls SpaceMap silently. Meant for CI: needs administrator rights.
param([Parameter(Mandatory)][string]$Setup)
$ErrorActionPreference = 'Stop'

$dir    = "$env:ProgramFiles\SpaceMap"
$exe    = "$dir\SpaceMap.exe"
$menu   = "$([Environment]::GetFolderPath('CommonPrograms'))\VA3MW Tools"
$old    = "$env:ProgramFiles\WSS Utilities", "$([Environment]::GetFolderPath('CommonPrograms'))\WSS Utilities"
$links  = "$menu\SpaceMap.lnk", "$([Environment]::GetFolderPath('CommonDesktopDirectory'))\SpaceMap.lnk"
$key    = 'HKLM:\Software\Microsoft\Windows\CurrentVersion\Uninstall\va3mwSpaceMap'

function Assert-That($ok, $what) {
    if (-not $ok) { throw "FAILED: $what" }
    Write-Host "ok: $what"
}
function Invoke-Silent($file, $arguments) {
    $p = Start-Process $file -ArgumentList $arguments -Wait -PassThru
    Assert-That ($p.ExitCode -eq 0) "$(Split-Path $file -Leaf) exit code 0 (got $($p.ExitCode))"
}

$Setup = (Resolve-Path $Setup).Path
# What version 0.2.1 left behind, which the installer must tidy up
New-Item -ItemType Directory -Force "$($old[0])\SpaceMap", $old[1] | Out-Null
foreach ($f in "$($old[0])\SpaceMap\SpaceMap.exe", "$($old[0])\SpaceMap\uninstall.exe", "$($old[1])\SpaceMap.lnk") { Set-Content $f 'x' }
Invoke-Silent $Setup '/S'
foreach ($f in $old) { Assert-That (-not (Test-Path $f)) "removed $f" }
Invoke-Silent $Setup '/S'   # installing over an existing copy must work too

Assert-That (Test-Path $exe) "installed $exe"
$shell = New-Object -ComObject WScript.Shell
foreach ($l in $links) {
    Assert-That (Test-Path $l) "shortcut $l"
    Assert-That ($shell.CreateShortcut($l).TargetPath -eq $exe) 'shortcut opens the installed exe'
}
$reg = Get-ItemProperty $key
Assert-That ($reg.DisplayName -eq 'SpaceMap') "listed in Installed apps, version $($reg.DisplayVersion)"

$app = Start-Process $exe -PassThru
Start-Sleep 5
Assert-That (-not $app.HasExited) 'installed app starts and stays running'
Stop-Process -Id $app.Id
$app.WaitForExit()
Start-Sleep 2

# A stranger's file must survive the uninstall. _?= makes the uninstaller run in place so -Wait works.
$other = "$dir\keep.txt"
Set-Content $other 'x'
Invoke-Silent "$dir\uninstall.exe" "/S _?=$dir"
Assert-That (-not (Test-Path $exe)) 'exe removed'
foreach ($l in $links) { Assert-That (-not (Test-Path $l)) "removed $l" }
Assert-That (-not (Test-Path $menu)) 'empty Start menu folder removed'
Assert-That (-not (Test-Path $key)) 'uninstall entry removed'
Assert-That (Test-Path $other) 'unrelated file kept'
Remove-Item $other

# Uninstall the way Windows does: the uninstaller hands over to a temporary copy, so it can delete
# itself (it can't with _?=), and the first process exits early. Hence the wait.
Remove-Item "$dir\uninstall.exe" -ErrorAction SilentlyContinue
Invoke-Silent $Setup '/S'
Start-Process "$dir\uninstall.exe" -ArgumentList '/S' -Wait
for ($i = 0; $i -lt 30 -and (Test-Path $dir); $i++) { Start-Sleep 1 }
if (Test-Path $dir) { Get-ChildItem $dir -Recurse | Out-Host }
Assert-That (-not (Test-Path $dir)) 'empty SpaceMap folder removed'
