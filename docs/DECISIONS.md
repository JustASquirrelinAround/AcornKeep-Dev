# AcornKeep decisions

The project follows the [plan](PLAN.md).

## Phone notes

Schema 6 adds phone_notes. Each row points to an entry and stores pending text and a request key. A single transaction appends to Notes, updates search and entry version, and records the reminder. A retry with the same key while pending leaves the original append intact. Mark reviewed checks the version and deletes only reminder rows. Editing prunes reminders whose text no longer appears, ignoring line ending differences. Identical text elsewhere in Notes can keep a reminder until manual review. Archiving hides reminders until restore. Deleting an entry removes them.

The phone layout uses a coarse pointer plus compact width or short landscape dimensions. A narrow mouse window retains the full controls. Compact touch devices get their own view preference. This is a layout choice. Authentication and write checks apply to every device.

## Mobile notebook

Both views share the same routes, search results and editor. Summaries use the first available purpose, command description or note that differs from the title. A filename or a short command can stand in when those fields are empty. No generated description is stored. The browser saves only a view name per layout. If JavaScript is disabled, Command stays available and the detail page shows all steps and files.

## Machine shelf

The shelf shows all matching machines so you can reach any machine directly. Only the grouped results below it use pages of up to eight machines. The selected machine key travels in links. A first-party preference cookie remembers its short key or the All entries view for a year. Search covers all machines and keeps the previous selection for Clear search. Acorn piles stop at 15. Exact counts remain available in text.

The server and editor share ordered rules in web/art.json. Suggestions stay out of the database. Schema version 5 stores explicit machine choices in systems and optional Picture in the entry JSON. Existing bodies stay unchanged during migration. The public SVG contains only bundled illustrations, including the sign-in squirrel.

## One binary

Go serves rendered HTML and embeds the CSS and JavaScript. The editor uses native text areas and sends JSON so the browser does not apply form line-ending conversions. The browser decodes uploaded bytes as strict UTF-8 and keeps the original strings for unchanged fields. Editing a CRLF file uses CRLF for new lines. Use Download when byte fidelity matters. Text is always escaped. Markdown rendering is optional in the plan and remains off.

## Storage

The pure-Go ncruces SQLite driver embeds SQLite through wazero. It needs no C library. A single database connection serializes local writes and keeps resource use predictable. Each entry is a JSON document with ordered steps and files. The row also holds a version, archive state, modification time and a lower-case copy of searchable text. Updates check the current version in SQL to prevent overwriting a newer edit. The version is a concurrency check, not revision history.

SQLite's literal substring search handles punctuation and backslashes without a query language. It scans the text and uses extra disk space for the search copy. Revisit this tradeoff if searches become slow on larger notebooks. Up to eight whole machines per results page keep one machine’s work together. The name key uses lower case and collapsed whitespace so casing and stray spaces do not create separate groups. Only matching IDs, server names, modification times and phrase ranks are read before fetching the visible rows. The archive has a separate search.

Schema versions use SQLite's user_version. Existing nonempty databases get a snapshot with VACUUM INTO before each migration. A newer schema stops startup. Keep the entire data directory private, including migration snapshots.

## Access

Setup requires a one-time code to prevent a visitor claiming a new installation. Bcrypt protects the owner password. Sessions use random tokens with only digests stored in SQLite. Request tokens and Go's origin checks prevent another site from submitting changes. The same-origin referrer policy keeps external sites from receiving notebook URLs while allowing origin checks over plain HTTP. The content policy blocks framing and unbundled scripts. Direct client addresses limit password attempts to eight failures per minute. Behind a proxy, clients share this limit.

The owner chose `0.0.0.0:8787` as the default so a headless server can be set up from another computer. The wildcard uses IPv4 explicitly to avoid publishing on IPv6 too. Restrict access to trusted devices at the firewall. For host-only access use `ACORNKEEP_LISTEN=127.0.0.1:8787` or publish the Docker port on host loopback. The unprivileged runtime image contains just the executable and data directories.

## Separate Command and Notes

The owner approved separate fields so Copy can take just the command. Version 2 keeps all previous text in Notes and leaves Command empty. Older builds refuse version 2 to prevent accidental loss of Command. The same migration rebuilds search text with normalized whitespace. It preserves the JSON documents, including their whitespace and file bytes.

## Deleted text

SQLite secure_delete clears replaced and deleted records in the live database on every connection. Version 2 compacts the old database after taking its snapshot to reclaim previously freed pages. Allow extra disk space for the snapshot and temporary copy. This does not erase snapshots, other copies or underlying storage media.

## Continuous integration

The owner moved basic CI from Milestone 5 into the Milestone 1 review. GitHub Actions checks main and pull requests to main using read-only repository permissions. It verifies dependencies, runs vet, Go tests and the race detector, builds the standalone executable and runs the Chromium suite. Release packaging and publication remain separate.

## Three-step editor

New Entry, Edit and Duplicate share one React editor. Local state keeps drafts, file uploads, undo and keyboard focus together as sections open and close. Other pages still use Go templates and a small script. Committing the minified bundle keeps Node out of the Go and Docker builds. CI installs pinned dependencies from the lock file, runs the module tests and checks that a rebuild matches the committed bundle.

To and Topic share Purpose. The run field stores Command and the Note field stores Notes. Suggest a title from the purpose or first file name until edited. The sentence and optional details share one ordered list of setup steps. Splitting shows that list above the main command so edits in either view stay in sync. A split attaches each preceding comment to its command. The optional CommandDescription field in the entry JSON keeps the last description searchable and separate from the copied text. Entries without it need no conversion. Optional transformations require an explicit choice. A file or setup step can start an entry without filling either blank. The owner chose a single layout during development, so there is no legacy rendering mode or Sentence flag.

Schema version 3 protects Server from earlier writers that would drop the field on save. It takes the normal snapshot and changes only the version. Existing documents need no rewrite or reindexing. Server is a label, never a network destination.

The two Latin variable fonts come from Fontsource's Atkinson Hyperlegible Next and Mono packages at 6.0.1. Font and bundled JavaScript license texts are in `licenses/`. The Docker build mounts the filtered source read-only while compiling so it needs fewer intermediate layers on hosts using the vfs storage driver.

## Copy and progress

Ticks describe what the reader copied or marked during this visit. Saving them could imply that a command succeeded or that its work still applies on a later visit. They live only in the rendered page. Only successful copies under First, Run and Check set a tick.

## Milestone 2B scan boundary

Dispatch the Linux scan before notebook startup. The scanner reads local systemd files directly so it also works without a running systemd daemon. It does not request runtime service state. The package manager and the current user's crontab can be queried through fixed local programs. Commands taken from a job are only parsed as text. Open files relative to checked directory descriptors without following links. This prevents a job or symlink from redirecting a scan into a different directory during traversal.

Keep the version 1 file and issue references. For the 2B review, emit one suggestion per captured file and cap capture at the draft's 1,000 suggestions. Multi-file grouping and possible-secret checks belong to 2C. No database migration is needed.

## Generated scripts and return links

The owner expanded the 2B scope to Windows, macOS and optional direct return. HTTPS links stay bound to HTTPS. For networks without TLS, the owner requested an HTTP option. Choosing direct return and creating the link opts into the displayed destination. Check the socket peer on every request. Never trust forwarded address headers. These checks cannot prevent interception on a compromised LAN. The existing Linux command remains offline. The browser assembles a readable script from bundled source. Shell launchers use isolated Python 3 for JSON, file handling and TLS. Windows uses PowerShell. These requirements apply only to the machine running a generated script. No agent or remote execution is involved.

A signed-in user can issue a key for one upload. The script uses the chosen source categories, lists included paths and asks once before sending full text to the current browser origin. Individual file selection is optional. The key travels in an authorization header to keep it out of URL logs. A separate session check protects retrieval. An in-memory limit of six pending reports of up to 8 MiB each bounds retention. Restart, sign-out, cancellation or a 30-minute timeout ends access. The browser releases its pending report on review. Saving uses the existing authenticated entry form endpoint. There is no schema migration.

## Milestone 2C grouping

Build suggestions where the scan runs, using the file IDs already captured. A typed group records membership and order without copying file text in the report. Shared scripts can belong to several groups. On save, each entry receives an independent copy. Keep one crontab intact so that it can be restored with comments, variables and line endings in place.

The browser validates the links before showing any entries and expands only the selected suggestion. Offline review stays local until the owner saves. The original v1 format and database still work. Run a fresh scan for grouping because older reports do not carry those associations.

## Milestone 2D import

Schema version 4 links each named entry to one machine. Migrate active and archived entries oldest first so the latest spelling wins. Preserve entry JSON. Machine records survive unlinking. Display names are unique after normalization. Hostnames can be shared.

Offline review checks a local report in the browser. Fetch saved paths for the chosen machine without submitting scanned paths or file contents. On confirmation, send only the selected groups, referenced files and edits. Revalidate that subset on the server. A temporary SQLite ticket ties confirmation to its session for up to 24 hours. Consuming it, checking the destination, creating any new machine and saving all entries share one transaction. No raw report is written to the notebook.

## Milestone 2E warnings

Use the same local JavaScript checks for the scan page, editor and saved entry. Keep only the warning type and line numbers in the result. Recheck on display so older entries benefit without a database migration. Scan each distinct file once during review, including when several suggestions reference it. Offline review sends no contents for these checks. There is no persisted warning state or confirmation prompt on save.

## Switching sections

Use ordinary links with a small in-memory page cache for the current tab. Keep the active scan and draft forms in their original DOM nodes. Detached editors ignore keyboard and paste events. Users can still open a link in a separate tab. Use the browser history for Back and Forward. Saving invalidates lists and the last detail view. Do not put reports, upload keys or drafts in local storage.

Number lines in the display layer. Preserve logical line numbers when a line wraps. For large files, display only the visible numbers in a separate gutter. Copy and download continue to use the original unnumbered data.
