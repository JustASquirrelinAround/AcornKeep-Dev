$url = '@SCHEME@://@HOST@/scan/receive'
if ((Read-Host "@WARNING@Send these files to $url ? [y/N]") -ne 'y') { return }
$headers = @{Authorization='Bearer @KEY@'}
try {
    $reply = Invoke-WebRequest -UseBasicParsing -Uri $url -Method Post -Headers $headers -ContentType 'application/json' -Body $data -MaximumRedirection 0 -TimeoutSec 30
    if ($reply.StatusCode -ne 201) { throw }
} catch {
    throw 'Upload failed. Check the server address and waiting page or use offline mode.'
}
Write-Host 'Return to AcornKeep to review the files.'
