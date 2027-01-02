# Scan a Linux machine

Use the Linux build on the machine you want to document. You can keep the notebook on another computer. Scanning inside the notebook container would only see that container's files.

## First scan

1. [Download and verify the archive](https://github.com/JustASquirrelinAround/AcornKeep-Dev/tree/dev-builds) for the machine. Extract it in a private local directory outside the folders listed below.
2. Open a terminal in the extracted folder. Run this command as your usual user.

```sh
./acornkeep scan --output scan.json
```

3. Read the summary and open the report locally in a text editor. To see the command syntax, run `./acornkeep scan --help`. To repeat the scan, use a new filename.

**Keep the report private.** It can contain passwords, keys and other sensitive text. No sensitive values are hidden or detected in this build. Never post the scan in a public issue. If reporting a problem, describe the issue using made-up file names and contents.

The command creates one new file with mode `0600` (owner read and write, subject to your umask). It refuses to overwrite an existing file or output link. Use a directory you control. The command exits without opening the notebook database, starting a web server or contacting another machine. It does not execute discovered scripts, install packages or change jobs.

For a second test, an administrator can run `sudo ./acornkeep scan --output scan-root.json` from a trusted directory with a verified binary. This may read other users' private jobs and files. The new report belongs to root. You do not need sudo for the first scan.

## What it reads

- System services, timers, their drop-in configuration files and activation directories under `/etc/systemd/system`. User units under `~/.config/systemd/user` for the calling user and accessible local homes. The scanner reads unit files on disk without depending on a running service manager.
- `/etc/crontab`, `/etc/cron.d` and the hourly, daily, weekly and monthly cron folders. It looks for user tables in `/var/spool/cron` and `/var/spool/cron/crontabs`. If spool access is denied, it can ask the installed `crontab -l` for the current non-root user's jobs.
- Scripts named directly in service commands or crontab lines. It recognizes simple absolute paths, including quoted paths, and direct script arguments to common interpreters. It does not resolve PATH, expand variables, parse shell programs, interpret wrappers or trace commands inside scripts.
- Text scripts directly in `/usr/local/bin` and `/usr/local/sbin`. A script needs a recognized filename extension, an interpreter line or executable permissions. Hidden files and unrelated subdirectories are outside the scan.
- Local package records using `dpkg-query` or `rpm` when available. An installed package's files are skipped. If ownership cannot be checked reliably, the file stays in the report with package status `unknown`. The owner field is a local account name or numeric user ID.

Use local storage. The scanner avoids known network mounts and automounters listed in Linux mount information and skips symbolic links. It cannot identify every custom filesystem. A link in a systemd activation folder can be reported separately from a captured unit.

## Reading the report

The [version 1 format](import/README.md) records the hostname and UTC scan time. The `files` array holds the original text, including line endings, and available owner and permission information. A job omitted because a file is unreadable may become visible with appropriate access. A package exclusion is normally expected.

Look in `issues` for unreadable paths, unclear commands, binary or unsupported text, links, size limits and package exclusions. When present, an issue's `files` array identifies the source files that referenced the skipped path. An unclear command is reported against its source without repeating command text in the issue.

This build makes one suggestion per captured file. It does not combine a timer, service and script, compare scans or import into the notebook. No existing entries change.

## Limits

- Each file must be UTF-8 text without NUL bytes, at most 1 MiB. Larger files are reported.
- Up to 1,000 suggestions. Further candidates are reported as omitted. The overall report must fit in 8 MiB including JSON escaping.
- Scans with more than 5,000 issues, over 10,000 names in one scanned directory or unrepresentable captured paths fail without writing a report. A failed scan returns a nonzero exit status. An incomplete scan with reported skips can still succeed.
