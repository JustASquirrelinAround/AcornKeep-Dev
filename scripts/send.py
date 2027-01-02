import http.client

host = "@HOST@"
if ask("Send these files to https://" + host + "? [y/N]").lower() != "y":
    sys.exit("Nothing sent.")
connection = http.client.HTTPSConnection(host, timeout=30)
try:
    connection.request("POST", "/scan/receive", body=data, headers={
        "Content-Type": "application/json",
        "Authorization": "Bearer @KEY@"
    })
    if connection.getresponse().status != 201:
        sys.exit("Upload declined. Check the waiting page or generate a new script.")
except OSError:
    sys.exit("Could not connect securely. Check HTTPS or use offline mode.")
finally:
    connection.close()
print("Return to AcornKeep to review the files.")
