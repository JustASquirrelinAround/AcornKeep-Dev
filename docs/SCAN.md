# Scan a machine

Sign in and open **Scan**. Choose an existing machine or select **New machine** and enter a name. Set the operating system and, for Linux, the distribution. Review the source in **Full screen**. The selected sources appear near the top. Run scripts only on computers you administer, as your usual user.

## Choose where to send the report

- **Save on the machine** works without a network connection to AcornKeep. Choose a private folder. The script refuses to overwrite scan.json. On Windows the new file inherits folder permissions. On Linux and macOS only its owner can read it. Transfer it securely and choose **Open scan.json** on the Scan page.
- **Send to AcornKeep** uses the same address you opened in your browser. For another machine, use the server’s LAN address, such as `http://192.168.1.20:8787`. On the other machine, localhost points back to itself.
- **HTTP on a trusted LAN** needs no proxy or setting. Select Send to AcornKeep and confirm the warning for this scan. HTTP exposes the script, session, upload key and report to interception and changes. Use HTTPS for sensitive data. The server checks that the immediate connection comes from a private, loopback or link-local address. A proxy or container bridge can hide the original client, so keep port 8787 behind your firewall.
- **HTTPS** works as before. With an [HTTPS proxy](../README.md#use-another-computer), set ACORNKEEP_HTTPS=1 on the server and block direct access to its HTTP port. HTTPS links never fall back to HTTP.

For either direct method, choose **Create link** before copying or downloading. Keep the tab open. A script contains a private key for one upload within 30 minutes. Cancel the link to change settings. Sign-out and server restart invalidate pending uploads. Closing or refreshing the tab loses the review. Unclaimed uploads expire automatically.

## Run the generated script

Download it or paste it into a plain text file. Use a private folder and open a terminal in that folder. No Go installation is needed.

| Machine | Command | Sources |
| --- | --- | --- |
| Linux | Run bash acornkeep-scan.sh or use sh for Alpine or Other | Local systemd units and overrides, OpenRC on Alpine, cron and local script folders. Choose the matching distribution for package checks. |
| macOS | Run zsh acornkeep-scan.zsh | Text launchd property lists in user and local Library folders, cron, ~/bin and /usr/local/bin. Binary property lists are skipped. |
| Windows | Run .\acornkeep-scan.ps1 in PowerShell | Scheduled task definitions outside the Microsoft tree, PowerShell and batch files in Startup and Documents\Scripts. Shortcuts and Windows services are excluded. |

Linux and macOS require Python 3.8 or newer on the machine. Windows needs PowerShell 5.1 or later with permission to run scripts. Follow your computer's policy. On Linux or macOS you can use nano to paste the text, Ctrl+O and Enter to save, then Ctrl+X to exit. On Windows use Notepad and save as a .ps1 file with **All files** selected.

Enter file numbers separated by spaces. Press Enter to skip a list. Selected jobs can offer another list of directly referenced scripts. Check the paths and inspect the JSON privately before confirming. **Full text may contain passwords, tokens or keys.** Verify the destination. Decline if anything looks wrong. No automatic redaction is available. Delete local reports and scripts containing keys after use.

Each file must be UTF-8 text up to 1 MiB. Reports support up to 1,000 files and 8 MiB of JSON. Choose fewer items if needed. Detection is best effort. Linked commands with wrappers, variables or indirect paths may be missed. Package checks depend on installed tools. Use trusted local folders. Avoid network drives and folders writable by other people.

Open each file in the review, adjust its title and choose **Save as new entry**. The chosen machine name becomes the Server field. Every save creates a separate entry. Closing the review discards unsaved items. Grouping, duplicate detection and password warnings are pending. Native Windows, macOS and distribution coverage still need owner testing.

## Original offline Linux command

Use the Linux build on the machine you want to document. You can keep the notebook on another computer. Scanning inside the notebook container would only see that container's files.

### First scan

1. [Download and verify the archive](https://github.com/JustASquirrelinAround/AcornKeep-Dev/tree/dev-builds) for the machine. Extract it in a private local directory outside the folders listed below.
2. Open a terminal in the extracted folder. Run this command as your usual user.

```sh
./acornkeep scan --output scan.json
```

3. Read the summary and open the report locally in a text editor. To see the command syntax, run `./acornkeep scan --help`. To repeat the scan, use a new filename.

**Keep the report private.** It can contain passwords, keys and other sensitive text. No sensitive values are hidden or detected in this build. Never post the scan in a public issue. If reporting a problem, describe the issue using made-up file names and contents.

The command creates one new file with mode `0600` (owner read and write, subject to your umask). It refuses to overwrite an existing file or output link. Use a directory you control. The command exits without opening the notebook database, starting a web server or contacting another machine. It does not execute discovered scripts, install packages or change jobs.

For a second test, an administrator can run `sudo ./acornkeep scan --output scan-root.json` from a trusted directory with a verified binary. This may read other users' private jobs and files. The new report belongs to root. You do not need sudo for the first scan.

### What it reads

- System services, timers, their drop-in configuration files and activation directories under `/etc/systemd/system`. User units under `~/.config/systemd/user` for the calling user and accessible local homes. The scanner reads unit files on disk without depending on a running service manager.
- `/etc/crontab`, `/etc/cron.d` and the hourly, daily, weekly and monthly cron folders. It looks for user tables in `/var/spool/cron` and `/var/spool/cron/crontabs`. If spool access is denied, it can ask the installed `crontab -l` for the current non-root user's jobs.
- Scripts named directly in service commands or crontab lines. It recognizes simple absolute paths, including quoted paths, and direct script arguments to common interpreters. It does not resolve PATH, expand variables, parse shell programs, interpret wrappers or trace commands inside scripts.
- Text scripts directly in `/usr/local/bin` and `/usr/local/sbin`. A script needs a recognized filename extension, an interpreter line or executable permissions. Hidden files and unrelated subdirectories are outside the scan.
- Local package records using `dpkg-query` or `rpm` when available. An installed package's files are skipped. If ownership cannot be checked reliably, the file stays in the report with package status `unknown`. The owner field is a local account name or numeric user ID.

Use local storage. The scanner avoids known network mounts and automounters listed in Linux mount information and skips symbolic links. It cannot identify every custom filesystem. A link in a systemd activation folder can be reported separately from a captured unit.

### Reading the report

The [version 1 format](import/README.md) records the hostname and UTC scan time. The `files` array holds the original text, including line endings, and available owner and permission information. A job omitted because a file is unreadable may become visible with appropriate access. A package exclusion is normally expected.

Look in `issues` for unreadable paths, unclear commands, binary or unsupported text, links, size limits and package exclusions. When present, an issue's `files` array identifies the source files that referenced the skipped path. An unclear command is reported against its source without repeating command text in the issue.

This build makes one suggestion per captured file. It does not combine a timer, service and script, compare scans or import into the notebook. No existing entries change.

### Limits

- Each file must be UTF-8 text without NUL bytes, at most 1 MiB. Larger files are reported.
- Up to 1,000 suggestions. Further candidates are reported as omitted. The overall report must fit in 8 MiB including JSON escaping.
- Scans with more than 5,000 issues, over 10,000 names in one scanned directory or unrepresentable captured paths fail without writing a report. A failed scan returns a nonzero exit status. An incomplete scan with reported skips can still succeed.
