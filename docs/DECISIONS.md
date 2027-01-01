# Milestone 1 decisions

The project follows the [plan](PLAN.md). No architecture changes were needed.

## One binary

Go serves rendered HTML and embeds the CSS and JavaScript. The editor uses native text areas and sends JSON so the browser does not apply form line-ending conversions. The browser decodes uploaded bytes as strict UTF-8 and keeps the original strings for unchanged fields. Editing a CRLF file uses CRLF for new lines. Use Download when byte fidelity matters. Text is always escaped. Markdown rendering is optional in the plan and remains off.

## Storage

The pure-Go ncruces SQLite driver embeds SQLite through wazero. It needs no C library. A single database connection serializes local writes and keeps resource use predictable. Each entry is a JSON document with ordered steps and files. The row also holds a version, archive state, modification time and a lower-case copy of searchable text. Updates check the current version in SQL to prevent overwriting a newer edit. The version is a concurrency check, not revision history.

SQLite's literal substring search handles punctuation and backslashes without a query language. It scans the text and uses extra disk space for the search copy. Revisit this tradeoff if searches become slow on larger notebooks. Each page shows up to 20 entries. The archive has a separate search.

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
