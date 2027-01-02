# Install or update Shard on Windows 11, for this user only. Safe to run again.
#   powershell -ExecutionPolicy Bypass -File install.ps1
# It uses the programs beside it, as in the released zip, or else gets that zip.
$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'

$programs = 'shard.exe', 'ShardApp.exe'
$folder = Join-Path $env:LOCALAPPDATA 'Programs\Shard'
$from = $PSScriptRoot
$download = $null

if ($programs | Where-Object { -not (Test-Path (Join-Path $from $_)) }) {
    $download = Join-Path ([IO.Path]::GetTempPath()) ('shard-' + [guid]::NewGuid())
    New-Item -ItemType Directory $download | Out-Null
    $zip = Join-Path $download 'shard.zip'
    Invoke-WebRequest 'https://github.com/ayydany/shard/releases/latest/download/shard-windows-amd64.zip' -OutFile $zip -UseBasicParsing
    Expand-Archive $zip $download
    $from = $download
}

# A running program can't be replaced.
$app = Join-Path $folder 'ShardApp.exe'
Get-Process ShardApp -ErrorAction SilentlyContinue | Where-Object Path -eq $app | ForEach-Object {
    $_ | Stop-Process -Force
    $_.WaitForExit()
}

New-Item -ItemType Directory $folder -Force | Out-Null
foreach ($program in $programs) {
    # The helper might be busy for a moment, such as when it started this update.
    for ($try = 1; ; $try++) {
        try {
            Copy-Item (Join-Path $from $program) $folder -Force
            break
        } catch {
            if ($try -eq 40) {
                if (Test-Path $app) { Start-Process $app }
                throw
            }
            Start-Sleep -Milliseconds 250
        }
    }
    Unblock-File (Join-Path $folder $program)
}
if ($download) { Remove-Item $download -Recurse -Force }

$shell = New-Object -ComObject WScript.Shell
foreach ($place in 'Programs', 'Startup') {
    $shortcut = $shell.CreateShortcut((Join-Path ([Environment]::GetFolderPath($place)) 'Shard.lnk'))
    $shortcut.TargetPath = $app
    $shortcut.Arguments = if ($place -eq 'Startup') { '--hidden' } else { '' }
    $shortcut.Description = 'Tasks, reminders and journal from your vault'
    $shortcut.Save()
}

# So that `shard` works in a terminal.
$path = [Environment]::GetEnvironmentVariable('Path', 'User')
if (($path -split ';') -notcontains $folder) {
    [Environment]::SetEnvironmentVariable('Path', (@($path, $folder) -ne '' -join ';').TrimStart(';'), 'User')
}

Start-Process $app
Write-Host "Shard is in the tray, and starts when you sign in. Installed in $folder"
