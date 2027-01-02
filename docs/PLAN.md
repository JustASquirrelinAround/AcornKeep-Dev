# AcornKeep project plan

- **Owner:** JustASquirrelinAround
- **Target:** v0.1.0
- **Tagline:** Remember how you built it.
- **License:** MIT proposed. Confirm before public release.

Save this file as `docs/PLAN.md`. Lasting rules for safety, design and writing are in `AGENTS.md`.

## 1. The problem

Someone adds a script, scheduled job or service to a server. It works, so they forget about it. Months later they need to reinstall or move the server, and they no longer know what they added, where the files were or why they needed it.

A notebook alone does not fix this, because people forget to write things down. AcornKeep does three things:

1. **Finds** the custom jobs, services and scripts on a Linux server.
2. **Records** what each one is for.
3. **Creates a reinstall guide** with the files, locations and steps.

## 2. Who it is for

People who run a home server, a few computers or a small office. They may not know Git, Markdown or systemd.

AcornKeep runs on Linux and opens in a browser on any computer. Entries can describe Linux, Windows, macOS or anything else. The original command is Linux-only. The owner expanded Milestone 2B to include generated scripts for Linux, macOS and Windows. See [the scan guide](SCAN.md).

## 3. What v0.1.0 includes

### 3.1 Entries

One entry covers one setup, such as a backup job with its timer, service and script.

| Field | Notes |
| --- | --- |
| Title | Required |
| What is this for? | Plain text |
| Command | Optional fixed-width text with Copy and a separate plain text description |
| Notes | Optional plain text with its own Copy |
| Files | Zero or more text files |
| Setup steps | Ordered text, each with an optional command |
| Check it works | Ordered text, each with an optional command |
| Undo | Ordered text, each with an optional command |
| Type | Defaults to General |
| Platform | Linux, Windows, macOS or Other. Optional, multiple allowed. |
| Server | Optional text. Milestone 2 should turn saved names into systems. |
| Systems, tags, favorite | Optional |

- New Entry starts with a sentence. “To” stores Purpose. “run” stores Command. Note mode uses Topic and Note. Either blank can stand alone. Offer file and setup shortcuts on the empty form.
- After a split, show all setup steps and the main command together for editing. Keep Save visible on phones.
- Name it suggests a title from the purpose or the first file name until the user changes the name. The entry can be saved here. Add details opens one optional section at a time. Edit opens commands and setup steps together. Other entries start with summaries. Duplicate opens at the name.
- Show purpose and metadata first, followed by First, Run, Check, Undo, Notes and Files as applicable. Show a standalone note under Remember. With at least two steps across First, Run and Check, allow manual ticks and tick a command after a successful copy. Clear progress on reload.
- Server is searchable text. Offer every known machine, a search field above eight machines, No machine and Add a machine. Drawing, color and entry picture are optional. Never connect to the named server.
- An entry needs a title and at least one piece of content.
- Users can edit, duplicate, archive, restore and permanently delete entries. Permanent deletion asks for confirmation.
- Warn before discarding unsaved changes. Keep the form contents when validation fails.
- If two tabs edit the same entry, reject the older save with a clear message and keep the user's text.

**Files** have a name, an optional original path, a syntax type, contents and an optional note. Owner and permission mode are recorded when a scan finds them, and can be edited.

- Accept UTF-8 text. Preserve a byte order mark, LF or CRLF line endings, and whitespace. Reject other encodings with a clear message.
- Paths are text. Windows, network, macOS and Linux paths must all be stored exactly as typed.
- Each file and command has Copy. Each file has Download.
- Copy must work over plain HTTP on a LAN. Browsers block the modern clipboard API there, so provide a tested fallback.

**Types:** General, Script, Scheduled job, Service and Config change. A type only changes labels and suggested sections. It never limits what can be added.

### 3.2 Scan a Linux server

`acornkeep scan --output scan.json` is a command in the same program. It runs on the server being documented, which may not be the server hosting AcornKeep.

**It looks for:**
- systemd services, timers and overrides in `/etc/systemd/system`, and user units in `~/.config/systemd/user`
- user crontabs, `/etc/crontab`, `/etc/cron.d` and the `/etc/cron.hourly`, `daily`, `weekly` and `monthly` folders
- text scripts called directly by those jobs
- other text scripts in `/usr/local/bin` and `/usr/local/sbin`

**It skips** files owned by an installed package, checked with `dpkg` or `rpm`. If it cannot tell who owns a file, it includes the file and says so.

**How it behaves:**
- It reads files and queries the package manager and systemd. It changes nothing except for writing the output file.
- It does not run discovered scripts or use the network.
- It groups related files. For example, `backup.timer`, `backup.service` and `/usr/local/bin/backup.sh` become one suggested entry.
- It works without root, then lists what it could not read. The docs explain why `sudo` finds more.
- It follows only script paths it can identify with confidence. It lists unclear commands for the user to check.
- It skips binary files and files over a documented size limit, and reports each one.
- It creates the output with access for the current user only. It warns that the file may contain passwords.

**Import:**
1. The user uploads `scan.json`.
2. AcornKeep lists what was found, grouped into suggested entries.
3. The user chooses a machine, ticks what to keep, edits suggested titles and can answer "What is this for?" for each item. Show possible duplicates on that machine, including archived entries, before confirmation. Leave saved entries unchanged.
4. AcornKeep creates the entries and links them to a system.

Nothing is saved as an entry until the user confirms. Delete the uploaded scan after import, on cancel, or after 24 hours.

**Scanning again:** importing a newer scan for the same system shows what is new, changed or no longer found. Accepting a change creates a revision. Nothing is deleted automatically, and the user's notes stay as they are.

### 3.3 Search

- Search titles, purpose, server, notes, steps, commands, file names, paths, file contents, systems and tags.
- Match literal text such as `/etc/systemd/system`, `mount -a`, `C:\Scripts\Backup.ps1`, `%APPDATA%` and `pihole-FTL`.
- Ignore extra whitespace. Rank literal phrases first, then match all words in any order.
- Show a short, safe excerpt of the match.
- Filter by system, tag, type, platform and favorite. Hide archived entries unless the user includes them.
- Entries and Archive support Notebook and Command views. Default to Notebook at 720 CSS pixels or less and Command above that. Treat compact touch screens as phones in both orientations. Start phones in Notebook and offer Command in Machine options. Remember each layout separately in this browser. Keep search, selection, pagination and progress intact when changing views.
- On phones, keep Archive in Machine options. Allow reading, copying, downloading, editing and adding notes. Offer creation, scanning, duplication, artwork and archive management on computers.
- Append phone notes to the latest Notes. Keep pending reminders in SQLite. On a computer, show entries with new notes across machines. Mark reviewed clears the reminders and keeps the text.
- Notebook shows reading summaries and counts. Label First and Run as Setup steps and Main command in this view. Let users expand step commands and files. Leave search results and sections with possible secrets open.
- Entries and Archive show one continuous shelf with arrows when it overflows. Limit the grouped results below it to eight machines per page. Start with the last selection in this browser or the machine with the newest entry. Offer All entries and a searchable machine picker. Search groups results under matching machines. Selecting a machine during search jumps to its heading. Match Server names ignoring case and extra whitespace, and sort numbers by value. Display the latest spelling. Put unnamed machines last among equal matches and show No machine set even when all entries are unnamed.
- Rank machines and entries with a phrase match first. Within a machine show recent entries first among equals. Show eight rows, or nine to avoid leaving one. Expand by up to 20 at a time. Keep machine, page, query and expansions in links. Show one acorn per entry up to 15 and an exact count beside the heading.

### 3.4 Reinstall guide

Export one entry, one system or everything as a ZIP. It contains:

- `README.md` with each setup's purpose, files, original paths, owner and mode if known, setup steps, checks and undo steps
- the original files in safe folder names
- `manifest.json` with a format version and exact metadata

For scanned systemd and cron entries, suggest the usual steps for putting files back and turning them on. Label them as suggestions to review. Never include an installer script.

Never use original paths as ZIP paths. Prevent path traversal, links and name collisions.

### 3.5 Possible passwords

- Check scans, saved files and exports for likely passwords, tokens and private keys.
- Point to the line. Do not block saving or repeat the warning on every save.
- Before exporting a guide with flagged lines, offer "Hide flagged values" (the default) or "Include everything". Mark each hidden value in the file and list it in the guide, because that file will not work until the value is filled in.
- Say that the check can miss things. Full backups always include everything.

### 3.6 Backup and restore

One backup format is used for manual and automatic backups: a versioned, compressed JSON file with entries, files, revisions, systems and tags. It excludes the login password and sessions.

- Automatic backups run daily to a folder the user sets, such as a mounted NAS folder. Keep the newest 14 by default.
- Write to a temporary file, check that it can be read back, then rename it.
- Remove old backups only after a new one succeeds. Only remove files AcornKeep created.
- Show the last successful backup in Settings. Show a clear warning if backups are off or failing.
- Warn if the backup folder appears to be on the same disk as the data. This also catches a NAS that is not mounted.
- Restore into an empty AcornKeep after showing counts and asking for confirmation. Restore everything or nothing. Reject damaged or unsupported files without changing data.
- Explain once that the guide is for reading and the backup is for restoring.

### 3.7 Systems and tags

- Once systems exist, use their identifiers instead of grouping by typed names.
- A system has a name and optional hostname, platform, OS version and notes.
- An entry can belong to several systems. Deleting a system or tag never deletes entries.
- Users can add, rename, merge and delete tags.

### 3.8 Revisions

- Each content change saves a complete copy of the entry. Unchanged saves and favorites do not.
- Users can view and restore an older revision. Restoring creates a new one.
- Users can delete one older revision or all older revisions. This matters when a password was saved by mistake.
- Explain that deleting a revision does not remove it from backups already made.

### 3.9 Account and access

- One owner account with a password chosen during setup. No default password.
- Setup requires a one-time code shown in the container log, so nobody else on the network can claim a new install.
- Stay signed in for seven days. Changing or resetting the password signs out other browsers.
- Provide `acornkeep reset-password` for the host administrator.
- Listen on all IPv4 interfaces at `0.0.0.0:8787` by default. Document how to restrict access to localhost. Explain that plain HTTP is unencrypted, and recommend a VPN or HTTPS proxy beyond the LAN.

## 4. Technical choices

- Go, with the web app, scan and password reset in one program
- SQLite with a pure-Go driver, foreign keys enabled and numbered migrations
- Server-rendered HTML with bundled JavaScript. React handles only New Entry, Edit and Duplicate. Commit the production bundle so building with Go or Docker needs no Node installation.
- A plain text editor with a fixed-width font first. Add a code editor later only if testing shows a need.
- Linux amd64 and arm64
- Docker for the web app, running as an unprivileged user with `/data` and `/backups` volumes. No privileged mode, Docker socket or host system mounts.
- A standalone Linux binary for the scan, with checksums

Build a feature's tables when that feature is built. Do not create the whole data model in advance. Back up the database before each migration, and refuse to open a database from a newer version.

Explain significant changes to these choices in `docs/DECISIONS.md`.

## 5. Milestones

Each milestone ends with working software, passing tests and a visual check.

### Milestone 1: Save and find
Setup and login, create, edit and archive entries, add files and steps, copy, download, and search.

**Done when:** a new user can save a command, find it by part of its text and copy it without reading a guide.

### Milestone 2: Scan and import
The scan command, grouping, review screen, import, the system record it needs, and possible-password checks.

**Done when:** a test VM with a custom timer, service, script and cron job scans correctly, leaves out packaged files and imports as grouped entries.

### Milestone 3: Rebuild and back up
Reinstall guide, full backup, automatic backups and restore.

**Done when:** a tester can rebuild the Milestone 2 setup on a clean VM using only the exported guide, and can restore a backup into an empty AcornKeep.

**Stop here for owner testing.** The owner uses AcornKeep on real servers before more work begins. Adjust the remaining plan based on what they use.

### Milestone 4: Organize and track changes
Full systems and tags pages, filters, favorites, revisions and repeat scans.

**Done when:** importing a second scan shows correct changes and keeps the user's notes, and an older revision can be restored or deleted.

### Milestone 5: Prepare the release
Accessibility, writing review, upgrade tests, amd64 and arm64 builds, release CI, README, changelog and known limitations.

**Done when:** the full test list passes and the owner approves a release.

## 6. Test list

**Everyday use**
- Save an entry with only a title and a command.
- Save and search a PowerShell script with CRLF endings, a macOS plist and a network path. Downloads must match the original bytes.
- Copy over plain HTTP from another computer.
- Use every page with a keyboard, on a phone width, and in both themes.

**Scan**
- Test on Debian or Ubuntu and on a Fedora or RHEL-family system, in disposable VMs.
- Test with and without root, unreadable files, binary files, large files, links and unusual file names.
- Confirm that no discovered script runs and that no system file changes.

**Data**
- Restart, upgrade and restore without losing data.
- A damaged, oversized or unsupported scan or backup leaves existing data unchanged.
- A full disk or unavailable backup folder gives a clear warning and keeps the previous backups.

**Security**
- Signed-out requests cannot read entries, searches, downloads or exports.
- State changes without a valid CSRF token fail.
- Stored HTML and scripts display as text.
- Hostile file names cannot escape the ZIP folder.

**Scale**
- Measure search with 1,000 fictional entries and several files each. Report the hardware and results.

## 7. Later

Not part of v0.1.0. Each needs owner approval.

- Scanning Windows services
- Finding edited package configuration files and Docker Compose projects
- Side-by-side comparison of revisions
- More entry types and custom templates
- UTF-16 files, registry fields and binary attachments
- Native installer for the web app, and Windows or macOS hosting
- Encrypted backups
- Git sync
- Team accounts

## 8. First request for Codex

1. Inspect the repository and its instructions. Initialize the project if it is empty.
2. Add `AGENTS.md` and save this file as `docs/PLAN.md`.
3. Build Milestone 1 only.
4. Run the tests and check the rendered pages.
5. Report what works, what was not tested and any plan changes you recommend.
6. Stop for review before Milestone 2.
