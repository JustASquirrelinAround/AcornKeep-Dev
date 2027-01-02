# AcornKeep development downloads

These standalone Linux builds come from [Milestone 2E source 5609178](https://github.com/JustASquirrelinAround/AcornKeep-Dev/tree/560917869ea3d7753112ffe6c38e44454ecd3104). They include SQLite and the web interface. No Go installation or Docker is required. Use test data. Automatic backups are not available yet.

Run `uname -m` on your Linux computer to choose a download.

| Result | Download |
| --- | --- |
| `x86_64` | [Intel or AMD, 64-bit](https://raw.githubusercontent.com/JustASquirrelinAround/AcornKeep-Dev/dev-builds/acornkeep-dev-linux-amd64.tar) |
| `aarch64` or `arm64` | [ARM, 64-bit](https://raw.githubusercontent.com/JustASquirrelinAround/AcornKeep-Dev/dev-builds/acornkeep-dev-linux-arm64.tar) |

Download [SHA256SUMS](https://raw.githubusercontent.com/JustASquirrelinAround/AcornKeep-Dev/dev-builds/SHA256SUMS) into the same folder as the archive. Run `sha256sum --check --ignore-missing SHA256SUMS` and check that your archive reports `OK`.

## Test the read-only Linux scanner

Use a private directory on the machine you want to document. For ARM, replace `amd64` with `arm64`.

```sh
tar -xf acornkeep-dev-linux-amd64.tar
cd acornkeep-dev
./acornkeep scan --output scan.json
```

This command runs once, without starting the web server or opening the database. Use a new filename each time. Start as your normal user. **Keep the JSON file private.** It contains the original file contents and may contain passwords or keys.

Read the [scan guide](https://github.com/JustASquirrelinAround/AcornKeep-Dev/blob/560917869ea3d7753112ffe6c38e44454ecd3104/docs/SCAN.md) for coverage and limits. Open scan.json on the Scan page. Choose a machine, check the suggestions you want to keep and select **Import selected**. Review any matching paths and confirm. Review warnings for possible passwords, tokens and private keys. The checks can miss secrets. Files and downloads retain the original text.

## Start the notebook

AcornKeep listens on all IPv4 addresses by default. HTTP is unencrypted. Limit port 8787 to trusted devices with your firewall. To restrict it to the server itself, use `ACORNKEEP_LISTEN=127.0.0.1:8787 ./acornkeep` instead of the last command below.

For Intel or AMD, run the commands below. For ARM, change `amd64` to `arm64`.

```sh
tar -xf acornkeep-dev-linux-amd64.tar
cd acornkeep-dev
./acornkeep
```

Open [http://127.0.0.1:8787](http://127.0.0.1:8787) on that computer or use the server’s LAN address from another computer. Then enter the code from the terminal. Stop with Ctrl+C. Restart from the same folder to keep using your notebook. See [the project README](https://github.com/JustASquirrelinAround/AcornKeep-Dev#use-another-computer) for local network access.

## Upgrading

Stop AcornKeep and back up your entire data directory. Replace only the executable. Keep the original working directory and data path. Allow room for a snapshot and a temporary database copy.

Version 6 adds a table for pending phone notes. All entries use the same three-step editor. Use test data during development. Earlier versions cannot open the upgraded database. Keep snapshots private because they can contain text you later delete.

## Try the machine shelf

Phones start in **Notebook**. Tap an entry, then a step or file to read it. Switch to **Command** to copy commands from the list. Larger screens start in Command. Your browser remembers each layout separately.

On a phone, open an entry and tap **Add note**. Save appends the text to Notes. Tap **Edit** to review the whole entry and choose what to change. Open **Machine options** beside Search to reach Archive or switch views.

On a computer, choose **Review notes** in Entries to see updates across all machines. Open an entry and choose **Mark reviewed** to clear its reminder. The text stays in Notes. Use a computer to create, duplicate, archive or restore entries, change drawings and run scans.

Select a machine or use **Find machine** to find it by name. Select **All entries** to browse every group. On a computer, use the pencil beside a machine name or **Change picture** beneath the entry title in the editor. On phones, swipe along the shelf and expand long commands with **Show full command**.

## Try the Scan page

Start the Linux notebook and sign in. Open **Scan** and choose a machine, operating system and sources. Choose a distribution for Linux. Switch to **What it does** for an explanation. Use **Wrap lines** to change how the script fits the screen. For **Send to AcornKeep**, use the server’s LAN address. For HTTP, check that the network is trusted. HTTP exposes the script, key and report to interception or changes. Use HTTPS for sensitive files. You can also choose **Save on the machine**, then **Open scan.json**. Keep the browser tab open. You can switch notebook sections while you wait. A link accepts one report in 30 minutes.

Generated scripts need Python 3.8 or later on Linux or macOS, or PowerShell 5.1 or later on Windows. Choose source categories on the page. Leave the tab open and use **Scan results ready** to return from another section. Select a warning to inspect the flagged line. Local output needs no prompts. For direct return, check the file list and destination and type y to send. Type view to inspect the JSON first. Individual selection is available under Scan options. Scripts with active links and scan reports are private. Use fictional data. Native Windows and macOS checks are still pending. The prebuilt notebook runs on Linux.
