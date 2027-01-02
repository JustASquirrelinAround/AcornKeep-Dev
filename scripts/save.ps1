if ((Read-Host 'Save scan.json here? Use a private folder. [y/N]') -ne 'y') { return }
$output = Join-Path $PWD 'scan.json'
$stream = [IO.File]::Open($output, [IO.FileMode]::CreateNew)
try { $stream.Write($data, 0, $data.Length) } finally { $stream.Dispose() }
Write-Host 'Open scan.json on the Scan page in AcornKeep.'
