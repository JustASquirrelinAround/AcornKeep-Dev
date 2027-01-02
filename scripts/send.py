import http.client

host = "@HOST@"
if ask("@WARNING@Send these files to @SCHEME@://" + host + "? [y/N]").lower() != "y":
    sys.exit("Nothing sent.")
connection = http.client.@CONNECTION@(host, timeout=30)
try:
    connection.request("POST", "/scan/receive", body=data, headers={
        "Content-Type": "application/json",
        "Authorization": "Bearer @KEY@"
    })
    if connection.getresponse().status != 201:
        sys.exit("Upload declined. Check the waiting page or generate a new script.")
except OSError:
    sys.exit("Could not connect. Check the server address or use offline mode.")
finally:
    connection.close()
print("Return to AcornKeep to review the files.")
