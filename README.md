# AcornKeep

Remember how you built it.

Keep a command, a script or a group of configuration files with the steps for setting them up, checking them and undoing the change. AcornKeep treats everything you save as text. It never runs commands, opens recorded paths or connects to the systems you describe.

**Milestone 2E is available for review.** Use fictional data while testing. This development build has no automatic backups or restore. There is no published release. The proposed MIT license awaits owner approval.

**Network access:** AcornKeep listens on all IPv4 interfaces on port 8787 by default. Before starting, restrict that port to trusted devices with your firewall. For local access only, run `ACORNKEEP_LISTEN=127.0.0.1:8787 ./acornkeep`. See [network settings](#use-another-computer) for Docker and HTTPS.

Open **Scan** to generate a script for Linux, macOS or Windows. Choose sources on the page. Select **What it does** to see what the script reads and why. Switch back to **Script** to inspect the code or turn off **Wrap lines**. Individual file selection is available under **Scan options**. Save a local report or confirm a single upload over HTTPS or trusted local HTTP. Choose a machine, review the files and check the entries to import. You can edit titles and add a purpose before confirming. Shared scripts are copied into each saved entry. The [scan guide](docs/SCAN.md) explains requirements and limits. The original Linux command stays offline.

AcornKeep checks for likely passwords, tokens and private keys in your browser during scan review, editing and viewing saved entries. Click a warning to open the file or field at the flagged line. Warnings omit the values. Checks can miss secrets. Files, copies and downloads keep their original values. Review the text before sharing it.

Switch between **Entries**, **Archive**, **Scan** and **New Entry** in the same tab to keep your place. A full reload, closing the tab or signing out ends that workspace. Save changes before leaving. Code line numbers stay out of copied text and downloads.

## Upgrade an earlier development build

Stop AcornKeep and copy the entire data directory to a safe place. Replace only the executable. AcornKeep takes a snapshot before upgrading to schema version 6, which adds a table for pending phone notes. Older builds cannot open the upgraded database. Use test data during development. All entries use the same sentence layout. Permanent deletion clears the live record. Older snapshots and backups can still contain it.

## Start on Linux without Go

Download the [prebuilt development archive and checksums](https://github.com/JustASquirrelinAround/AcornKeep-Dev/tree/dev-builds). Run `uname -m` to check which file you need.

| Linux architecture | Download |
| --- | --- |
| x86_64 (Intel or AMD) | [acornkeep-dev-linux-amd64.tar](https://raw.githubusercontent.com/JustASquirrelinAround/AcornKeep-Dev/dev-builds/acornkeep-dev-linux-amd64.tar) |
| aarch64 or arm64 | [acornkeep-dev-linux-arm64.tar](https://raw.githubusercontent.com/JustASquirrelinAround/AcornKeep-Dev/dev-builds/acornkeep-dev-linux-arm64.tar) |

From the download folder, run these commands. For ARM, replace `amd64` with `arm64`.

```sh
tar -xf acornkeep-dev-linux-amd64.tar
cd acornkeep-dev
./acornkeep
```

Open [http://127.0.0.1:8787](http://127.0.0.1:8787) on the same computer. Enter the setup code from the terminal and choose your password. Stop with Ctrl+C and restart from the same directory. Your notebook is in `./data`.

## Scan a Linux machine

Extract the archive on the machine you want to document. From the extracted folder, choose a new filename in a private local directory.

```sh
./acornkeep scan --output scan.json
```

Start as your normal user. Open the file locally to review the results. **Keep it private.** It contains original scripts and configuration text, which may include passwords or tokens. Do not post it in a public issue. The scanner does not require the web app or Go. See [what the scanner reads and skips](docs/SCAN.md) before using sudo.

## Build from source on Linux

Use Go 1.27.5 or newer and Git. The first build downloads Go modules. The resulting binary contains SQLite and the web assets. No Node.js, database service or internet connection is needed at runtime.

```sh
git clone https://github.com/JustASquirrelinAround/AcornKeep-Dev.git
cd AcornKeep-Dev
CGO_ENABLED=0 go build -o acornkeep .
./acornkeep
```

Open [http://127.0.0.1:8787](http://127.0.0.1:8787). Enter the one-time code printed in the terminal and choose a password. Restarting before setup generates a new code. Keep access to the terminal and logs private.

The database lives in `./data` relative to the working directory. Use the same directory on each start, or set `ACORNKEEP_DATA` to an absolute path. Stop with Ctrl+C. To reset the password, run `./acornkeep reset-password` from the same directory and enter the new password twice. All browsers must sign in again. Sessions expire after seven days.

## Start with Docker on Linux

Build from the project directory. Docker needs access to the Go base image and module registry.

```sh
docker build -t acornkeep:dev .
docker run -d --name acornkeep -p 0.0.0.0:8787:8787 \
  -v acornkeep-data:/data -v acornkeep-backups:/backups acornkeep:dev
docker logs acornkeep
```

Use the same setup page and the code from the container log. Run `docker stop acornkeep` and `docker start acornkeep` to stop and restart. To reset the password, use `docker exec -it acornkeep /acornkeep reset-password`. The container runs as user 10001. Keep the data volume. The backups volume is reserved for a later milestone.

## Use another computer

Open the server's address in a browser, for example `http://192.0.2.10:8787`. Replace the example IP with your server's LAN address. The default `0.0.0.0:8787` includes every IPv4 interface, including any public interfaces. Keep the firewall rule limited to trusted devices.

For access only from the host, start the standalone binary with:

```sh
ACORNKEEP_LISTEN=127.0.0.1:8787 ./acornkeep
```

Set this variable each time you start the app or in your service configuration. To listen on a single interface, substitute its IPv4 address. In Docker, leave the internal listener unchanged and replace the port mapping with `-p 127.0.0.1:8787:8787` when creating the container. Existing containers keep their original port mappings.

Plain HTTP exposes passwords, session cookies and saved text to anyone who can intercept traffic. Use a VPN or an HTTPS reverse proxy for remote access. When terminating HTTPS at a proxy, preserve the original Host header, set `ACORNKEEP_HTTPS=1` on AcornKeep for Secure cookies and block direct HTTP access. Avoid logging search query strings at the proxy.

## Find an entry

**Notebook** shows a short description and the number of setup steps and files. Open an entry to see its main command. Select a step or filename to reveal the details. Steps and files with possible secrets stay open, as do entries opened from a search.

**Command** shows commands and Copy in the list. Phones start in Notebook and wider screens start in Command. This browser remembers your choice separately for each layout. The switch also works in Archive.

On phones, open **Machine options** beside Search for the shelf controls. Select a machine on the shelf to see its entries. Each acorn represents an entry, up to 15. The heading shows the exact count. Use **Find machine** to find a machine by name, or **All entries** to browse groups of eight machines at a time. Entries without a machine appear under **No machine set**. This browser remembers your selection.

On a phone, open an entry and tap **Add note**. Save appends the text to Notes. Tap **Edit** to review the whole entry and choose what to change. Open **Machine options** beside Search to reach Archive or switch views.

On a computer, choose **Review notes** in Entries to see updates across all machines. Open an entry and choose **Mark reviewed** to clear its reminder. The text stays in Notes. Use a computer to create, duplicate, archive or restore entries, change drawings and run scans.

On a computer, select the pencil beside the machine name to choose a drawing and color. In the editor, use **Change picture** under the title to choose a job picture. You can return either choice to automatic. Drawings are labels. AcornKeep never checks whether a machine is online.

Swipe along the shelf or use the arrows. In Command view, choose **Show full command** to read a long command. **Copy** always copies the full command.

Search looks inside commands, instructions and files. In Command view, **First** lists setup steps and **Run** shows the main command. Both views include checks, undo instructions, notes and files when available. Use **Remember** for a note without a command.

A tick means “copied or marked by you”. AcornKeep does not run the command or know whether it worked. Reloading the page clears the ticks.

## Save your first command

1. Select **New Entry**. Type `check disk space` after **To**. Press Enter and type `df -h` after **run**.
2. Press Enter again. Keep the suggested name or change it, then choose **Save**. For a note, choose **No command, just a note** in the first step.
3. Open **Entries**, search for `df -h` and choose **Copy**. Paste into a text editor to check the result.

To save a file on its own, select **Choose a file** or **Write a file** in **New Entry**. AcornKeep suggests the first file name if you leave the purpose blank. Change the name if needed, then save. On phones, **Save** stays at the bottom as you scroll.

When you paste several simple commands, choose **Split into steps** to edit them together. The earlier commands become setup steps, and the last becomes the main command. A line starting with `#` above a command becomes its description. Copy includes only the command. Choose **Keep together** to save the original block.

**Edit** opens the setup steps and main command together. Change any of them and choose **Save**. If you saved a block earlier, you can still choose **Split into steps** without pasting it again.

You can also **Start with setup steps**. Use **Add details** for notes, files, instructions, type, platform or a server name. Server names are labels. AcornKeep never connects to them.

Ctrl+Enter continues from the first step of a new entry. It saves while editing or on the other steps. Ctrl+S saves from anywhere. On macOS use Command instead of Ctrl. Shift+Enter inserts a line in an instruction or purpose. If a pasted command includes prompts or several simple commands, review any suggestions before applying them. Undo is available until the next removal or transformation, or until you save.

| Platform to document | Example command | Example file path |
| --- | --- | --- |
| Linux | `df -h /home` | `/etc/systemd/system/photos.timer` |
| Windows | `Get-Service` | `C:\Scripts\Backup.ps1` |
| macOS | `lpstat -p` | `~/Library/LaunchAgents/index.plist` |

Select **Choose a file**, drop files onto the page or select **Write a file**. Upload the original for exact bytes. Each file can contain up to 1 MiB of UTF-8 text. The entire save request, including JSON escaping, can be up to 8 MiB. Use **Download** for byte-exact copies. Clipboard line endings can change by platform. Save UTF-16 files as UTF-8 before uploading.

If your session expires while editing, leave the editor open. Sign in from a second tab and select **Save** again in the first. A newer edit in another tab will block the save and leave your draft intact.

Add instructions under **Steps to do first**, **How to check it works** or **How to undo it**. Each step can include a command. Search ignores case and extra spaces. Exact phrases appear first, followed by entries containing all the words in any order. Search the **Archive** separately. To delete an entry, archive it, open it in the archive and confirm permanent deletion.

## Development

Read [AGENTS.md](AGENTS.md) and the [plan](docs/PLAN.md). See the [checklist](docs/CHECKLIST.md), [test notes](docs/TESTING.md), [decisions](docs/DECISIONS.md) and [changelog](CHANGELOG.md).

To change the editor, use Node.js 24 and run the following in the project directory. Commit the rebuilt `web/editor.js` with the source. Rebuild the Go binary to embed changes.

```sh
cd frontend
npm ci --ignore-scripts
npm test
npm run build
cd ..
CGO_ENABLED=0 go build -o acornkeep .
```
