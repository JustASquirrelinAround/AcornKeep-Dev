$url = '@SCHEME@://@HOST@/scan/receive'
$answer = Read-Host "@WARNING@Send these files to $url ? [y/N/view]"
if ($answer -eq 'view') {
    Write-Host $json
    $answer = Read-Host "Send to $url ? [y/N]"
}
if ($answer -ne 'y') { return }
$headers = @{Authorization='Bearer @KEY@'}
try {
    $reply = Invoke-WebRequest -UseBasicParsing -Uri $url -Method Post -Headers $headers -ContentType 'application/json' -Body $data -MaximumRedirection 0 -TimeoutSec 30
    if ($reply.StatusCode -ne 201) { throw }
} catch {
    throw 'Upload failed. Check the server address and waiting page or use offline mode.'
}
Write-Host 'Return to AcornKeep to review the files.'
