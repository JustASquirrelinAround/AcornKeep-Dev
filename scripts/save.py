if ask("Save scan.json in this folder? [y/N]").lower() != "y":
    sys.exit("Nothing saved.")
try:
    with os.fdopen(os.open("scan.json", os.O_WRONLY | os.O_CREAT | os.O_EXCL, 0o600), "wb") as output:
        output.write(data)
except OSError:
    sys.exit("Could not create scan.json. Use a private folder without an existing scan.json.")
print("Open scan.json on the Scan page in AcornKeep.")
