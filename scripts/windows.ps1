# AcornKeep | Windows
# Run in PowerShell. Use the sources chosen in AcornKeep.
$ErrorActionPreference = 'Stop'
$sources = @(@SOURCES@)
$machine = [Text.Encoding]::UTF8.GetString([byte[]]@(@NAME@))
$manual = @MANUAL@
if ($env:OS -ne 'Windows_NT' -or (($manual -or @DIRECT@) -and [Console]::IsInputRedirected)) {
    throw 'Open an interactive Windows PowerShell terminal.'
}

# File checks
$utf8 = [Text.UTF8Encoding]::new($false, $true)
function Read-TextFile($item) {
    if ($item.PSIsContainer -or $item.Length -gt 1MB -or
        ($item.Attributes -band [IO.FileAttributes]::ReparsePoint)) {
        throw 'Choose a regular file up to 1 MiB.'
    }
    $body = $utf8.GetString([IO.File]::ReadAllBytes($item.FullName))
    if ($body.Contains([char]0)) { throw 'Choose UTF-8 text.' }
    return $body
}

function Script-Path($action) {
    $candidate = $action.Execute
    if ($action.Arguments -match '(?i)-File\s+"?([A-Z]:\\[^"]+?\.ps1)(?:"|\s|$)') {
        $candidate = $Matches[1]
    }
    return $candidate
}
# Scan sources
$items = [Collections.Generic.List[object]]::new()
function Add-Script($item) {
    if ($item -and $item.Extension -in '.ps1', '.cmd', '.bat' -and $items.Count -lt 1000) {
        $items.Add(@{path=$item.FullName; file=$item})
    }
}
function Add-Folder($folder) {
    if ($folder -and $folder -match '^[A-Za-z]:\\' -and (Test-Path -LiteralPath $folder)) {
        Get-ChildItem -LiteralPath $folder -File | ForEach-Object { Add-Script $_ }
    }
}
if ($sources -contains 'jobs') {
    Get-ScheduledTask | Where-Object { $_.TaskPath -notlike '\Microsoft\*' } | ForEach-Object {
        if ($items.Count -lt 1000) {
            $items.Add(@{path=$_.TaskPath + $_.TaskName; task=$_})
        }
    }
}
if ($sources -contains 'cron') {
    Add-Folder ([Environment]::GetFolderPath('Startup'))
    Add-Folder ([Environment]::GetFolderPath('CommonStartup'))
}
if ($sources -contains 'local') {
    $docs = [Environment]::GetFolderPath('MyDocuments')
    if ($docs) { Add-Folder (Join-Path $docs 'Scripts') }
}

$files = @()
$start = 0
$bytes = 0
while ($start -lt $items.Count) {
    $end = $items.Count
    if ($manual) {
        for ($i=$start; $i -lt $end; $i++) {
            Write-Host ($i+1) ($items[$i].path -replace '\p{C}', '?')
        }
        $choice = (Read-Host 'Enter file numbers separated by spaces. Enter alone skips these files') -split '\s+'
    }
    for ($i=$start; $i -lt $end; $i++) {
        if ($manual -and $choice -notcontains [string]($i+1)) { continue }
        $item = $items[$i]
        try {
            if ($item.task) {
                $body = Export-ScheduledTask -TaskName ([System.Management.Automation.WildcardPattern]::Escape($item.task.TaskName)) -TaskPath ([System.Management.Automation.WildcardPattern]::Escape($item.task.TaskPath))
                if ($sources -contains 'linked') {
                    foreach ($action in $item.task.Actions) {
                        $candidate = Script-Path $action
                        if ($candidate -match '^[A-Za-z]:\\.+\.(ps1|cmd|bat)$' -and $candidate -notin $items.path) {
                            Add-Script (Get-Item -LiteralPath $candidate -ErrorAction SilentlyContinue)
                        }
                    }
                }
            } else {
                $body = Read-TextFile $item.file
            }
            $size = $utf8.GetByteCount($body)
            if ($size -gt 1MB) { throw 'File too large.' }
        } catch {
            Write-Warning "Skipped item $($i+1). Check access, size and text encoding."
            continue
        }
        $bytes += $size
        if ($bytes -gt 8MB) { throw 'Choose fewer files.' }
        $files += @{id=[string]$i; path=$item.path; contents=$body; package='unknown'}
    }
    $start = $end
}

# Results
if (!$files.Count) { throw 'No files selected or readable. Nothing saved or sent.' }
$files | ForEach-Object { Write-Host 'Included' ($_.path -replace '\p{C}', '?') }
# Group only selected scripts. A script can belong to more than one task.
$byPath = @{}
foreach ($file in $files) { $byPath[$file.path] = $file.id }
$used = @{}
$suggestions = @()
foreach ($file in $files) {
    $task = $items[[int]$file.id].task
    if (!$task) { continue }
    $members = @($file.id)
    foreach ($action in $task.Actions) {
        $scriptPath = Script-Path $action
        if ($scriptPath -and $byPath.ContainsKey($scriptPath) -and $members.Count -lt 100) {
            $id = $byPath[$scriptPath]
            if ($id -notin $members) { $members += $id }
        }
    }
    foreach ($id in $members) { $used[$id] = $true }
    $suggestions += @{title=$task.TaskName; type='Scheduled job'; files=$members}
}
foreach ($file in $files) {
    if (!$used.ContainsKey($file.id)) {
        $suggestions += @{title=[IO.Path]::GetFileName($file.path); type='Script'; files=@($file.id)}
    }
}
$report = @{
    format='acornkeep.scan'; version=1; files=$files; suggestions=$suggestions; issues=@()
    scanned_at=[DateTime]::UtcNow.ToString("yyyy-MM-dd'T'HH:mm:ss'Z'")
    machine=@{hostname=$machine; platform='Windows'}
}
$json = ConvertTo-Json -InputObject $report -Depth 6 -Compress
$data = $utf8.GetBytes($json)
if ($data.Length -gt 8MB) { throw 'Choose fewer files. The report must fit in 8 MiB.' }
Write-Warning 'The report contains full file text and may include passwords.'
