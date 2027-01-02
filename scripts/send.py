import http.client

host = "@HOST@"
answer = ask("@WARNING@Send these files to @SCHEME@://" + host + "? [y/N/view]").lower()
if answer == "view":
    print(json.dumps(report, ensure_ascii=True, indent=2))
    answer = ask("Send to @SCHEME@://" + host + "? [y/N]").lower()
if answer != "y":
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
