# AcornKeep

Remember how you built it.

Keep a command, a script or a group of configuration files with the steps for setting them up, checking them and undoing the change. AcornKeep treats everything you save as text. It never runs commands, opens recorded paths or connects to the systems you describe.

**Milestone 1 is available for review.** Use fictional data while testing. This development build has no automatic backups, restore or secret detection. There is no published release. The proposed MIT license awaits owner approval.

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
docker run -d --name acornkeep -p 127.0.0.1:8787:8787 \
  -v acornkeep-data:/data -v acornkeep-backups:/backups acornkeep:dev
docker logs acornkeep
```

Use the same setup page and the code from the container log. Run `docker stop acornkeep` and `docker start acornkeep` to stop and restart. To reset the password, use `docker exec -it acornkeep /acornkeep reset-password`. The container runs as user 10001. Keep the data volume. The backups volume is reserved for a later milestone.

## Use another computer

By default only the host can reach the app. For a trusted local network, set `ACORNKEEP_LISTEN=0.0.0.0:8787` when starting the binary. In Docker, change the port mapping to `-p 8787:8787` instead. Limit access to the local network with your firewall. Open the host's address in a browser, for example `http://192.0.2.10:8787`.

Plain HTTP exposes passwords, session cookies and saved text to anyone who can intercept traffic. Use a VPN or an HTTPS reverse proxy for remote access. When terminating HTTPS at a proxy, preserve the original Host header, set `ACORNKEEP_HTTPS=1` on AcornKeep for Secure cookies and block direct HTTP access. Avoid logging search query strings at the proxy.

## Save your first command

1. Select **New Entry**, enter a title and paste the command into **Notes or command**.
2. Select **Save**. Select **Entries**, search for part of the command and open the result.
3. Select **Copy**. Paste into a text editor to check the result.

| Platform to document | Example command | Example file path |
| --- | --- | --- |
| Linux | `df -h /home` | `/etc/systemd/system/photos.timer` |
| Windows | `Get-Service` | `C:\Scripts\Backup.ps1` |
| macOS | `lpstat -p` | `~/Library/LaunchAgents/index.plist` |

Open **Files** to upload text or add a file by hand. Upload the original for exact bytes. Each file can contain up to 1 MiB of UTF-8 text. The entire save request, including JSON escaping, can be up to 8 MiB. Use **Download** for byte-exact copies. Clipboard line endings can change by platform. Save UTF-16 files as UTF-8 before uploading.

Add instructions under **Setup steps**, **Check it works** or **Undo**. Each step can include a command. Search matches literal text without regard to case. Search the **Archive** separately. To delete an entry, archive it, open it in the archive and confirm permanent deletion.

## Development

Read [AGENTS.md](AGENTS.md) and the [plan](docs/PLAN.md). See the [checklist](docs/CHECKLIST.md), [test notes](docs/TESTING.md), [decisions](docs/DECISIONS.md) and [changelog](CHANGELOG.md).
