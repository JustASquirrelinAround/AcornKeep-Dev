# Milestone 2A • Scan format and import review

**Draft for owner review.** The [interactive mockup](review.html) runs from a local checkout in a browser. It uses a copy of [the fictional scan](example.json). Open a row to inspect it, check the entries to keep, then choose **Import selected**. Try Calendar sync to see a simulated warning. Only the theme switch and review controls are interactive. Refresh to reset.

The [Milestone 2C scanners](../SCAN.md) write grouped suggestions. The live Scan page supports bulk review and import in 2D. Each group can reference up to 100 distinct report files. Older reports with empty suggestions display one entry per file. The mockup simulates secret warnings. Live review currently flags skipped files and matching saved paths.

## Scan v1

The [JSON Schema](scan-v1.schema.json) describes one Linux, macOS or Windows machine per UTF-8 JSON document. Use the literal format name `acornkeep.scan` and integer version 1. A breaking change needs a new version. The review filename is independent of the format.

| Field | Meaning |
|---|---|
| scanned_at | Valid UTC time in whole seconds, for example `2026-06-18T09:42:00Z`. Treat the sender's clock as informational. |
| machine | Source hostname or chosen machine name, platform and optional OS description. No address, credentials, hardware identifiers or notebook IDs. |
| files | Each captured text file once. Include a scan-local ID, original path, exact contents and package status. Include owner and four octal mode digits if known. Use `unowned` for a confirmed custom file and `unknown` when package ownership is uncertain. |
| suggestions | Ordered groups of file IDs, a proposed title and an existing entry type. A timer, its service and their script can share one suggestion. A shared script may occur in different groups. |
| issues | A source path or source label and a reason for each omission or unresolved reference. The review supplies plain-language descriptions. Omit skipped contents and raw error output. |

Use the original absolute path where available. For a user crontab read through the scheduler, use the display label `crontab:<user>` and disclose that the original path is unknown. Map it to a file named `crontab` with a blank original path and a note naming the user. Preserve the whole source once when a crontab has several jobs. Never invent a source path. Remember the difference between the file owner and the package that supplied it.

### Skipped sources

An issue can include `files`, a nonempty array of unique IDs of captured files that refer to the omitted source. Every ID must resolve within this scan. Omit the array if there is no referring file. Count each issue once per affected suggestion, even when several of its files refer to the same path. Show the path and explanation on the entry and in confirmation. Keep packaged files in the report only.

| Reason | What happened |
|---|---|
| unreadable | Access was denied. Scanning with sudo may allow access. |
| unclear | The command did not identify a script with enough certainty. |
| too_large | The file exceeded 1 MiB. |
| limit | A scan limit prevented capture. Report the omission within the output budget. |
| link | The scanner encountered a symbolic link and did not follow it. |
| binary | The contents were not a supported text file. |
| packaged | The package manager identified an installed package as the source. No action is needed. |

Show issues needing attention first. With no suggestions, open the report if present and disable import.

### Validation beyond the schema

- Proposed initial limits are 8 MiB for the JSON document, 1 MiB per decoded file, 2,000 files, 1,000 suggestions, 100 files per suggestion and 5,000 issues. The first two follow the existing request and file limits. Reserve room for upload framing or use the JSON body directly. Bound the total expanded size of selected entries to 8 MiB as well, counting shared files each time. Verify these limits with fixtures before finalizing them.
- Reject malformed UTF-8, unpaired Unicode surrogates, NUL characters, duplicate object keys, trailing data, invalid dates, unsupported versions and unexpected fields. Parse integers and property names strictly. Preserve the original text, including a file's byte order mark, spaces and line endings. Test exact bytes after decoding.
- Require unique file IDs and source paths, nonempty titles and names, resolvable references and at least one reference to each file. Empty scans with a report are valid. Missing owner or mode stays unknown. Skip packaged files at the source. Make unknown package status visible in review.
- A linking error, size error or unsupported document must leave the notebook unchanged. On output overflow report the limit and avoid producing an apparently complete partial document. Write only the requested private output file with mode 0600. Warn that it may contain secrets.
- Treat every source field as untrusted text. Never execute, follow, fetch, or open submitted paths. Recompute possible-secret warnings locally from decoded contents. Show the file and one-based line number. Omit secret values from warnings and logs. Checks are advisory and can miss secrets.

## Machine association

Use the label **Machine** in the review. This is the system record from the plan. Keep the scan's source name visible when the destination changes.

1. On the version 4 migration, snapshot the database first. Create a system for each distinct nonblank Server name across active and archived entries. Reuse the existing Go normalization function (lowercase, collapse whitespace). Use the most recent spelling, breaking equal modification times by highest entry ID. Preserve original Server text. Leave unnamed entries unlinked.
2. Store local integer system IDs, a unique normalized display name, display name, optional hostname, platform and OS description. Link entries through a table keyed by entry ID and system ID with foreign keys. Removing a link must never delete an entry. Group by ID after migration. Retain one machine choice in this phase. Full system management belongs to Milestone 4.
3. Suggest an existing destination only if the normalized incoming hostname matches exactly one system by hostname or display name. Never use a partial name, IP lookup or network probe. With no match, propose a new machine named after the hostname. With several matches, require a choice. Allow a distinct display name for two machines sharing a hostname. A conflicting new name prompts selection of the existing machine or a different name.
4. Confirmation shows the destination, selected titles and warnings. Recheck the destination ID and name before saving. If they changed, ask again. Keep existing machine metadata and notes. Create a new machine only when saving its first selected entry. For manual edits keep the Server field and link consistent in the same transaction. Clearing the field unlinks the entry. Retain the source association on duplication unless the owner changes it.

### Choosing a destination

The machine button opens a searchable list. **New machine** opens a separate naming dialog, so choosing a new name never moves the review. Escape or Cancel keeps the current choice. Use name stages a new destination without saving anything. Only confirmation can create it.

| Condition | Message |
|---|---|
| Unique match | Matches a machine you already have. |
| No match or new name | New machine. It will be added when you import. |
| Ambiguous | More than one machine matches. Choose one. |
| Another destination | Scanned from nas-01. |

The last message uses the actual source hostname. Multiple matches start without a destination and block confirmation until the owner chooses. The mockup includes 20 fictional machines, saved entries and a simulated token warning outside the scan. No real notebook is queried.

## Review and save

Start with nothing checked. Inspecting an item, entering a purpose or opening a file never opts it in. Keep drafts while switching rows. The preview illustrates a unique match, choosing another machine and creating one. Warnings never block import. Only ask about discarding when the current review differs from its starting state.

Edit a proposed title in the details. Keep the suggested title visible in the list while the field is empty. A selected entry needs a nonblank title. On confirmation, open the first invalid selection and focus its title. Cancel restores all original titles.

Compare each nonblank original path exactly against active and archived entries on the chosen machine. Ignore crontab labels. Refresh advisory warnings when the machine changes and show them again under the edited titles at confirmation. A new machine has no duplicates. The app links to the saved entry. Nothing is merged, modified or deleted.

For the importer, require a signed-in owner and CSRF protection. Keep pending data private and outside the web root. Reject expired or previously submitted reviews. Revalidate the original scan and the selected IDs. Save one entry per selected group with the chosen machine, source platform, title, type, optional purpose and ordered file copies. Leave commands and instructions blank unless supplied by the user. Validate each entry against existing requirements. Commit the new machine, links and entries together or roll back all changes. Clear pending data on success, cancellation or after 24 hours, including after a restart. Never silently overwrite an earlier entry. Repeat-scan comparison belongs to Milestone 4.

| Case | Expected outcome |
|---|---|
| Saved name “NAS-01”, incoming “nas-01” | Suggest the existing machine. Confirm before linking. |
| Two systems named differently share a hostname | Require a destination. |
| No suggestions, two unreadable sources | Show the report and disable import. |
| Select one of two groups sharing a script | Save only the chosen group with its copy. |
| Missing file ID, duplicate keys or oversized payload | Reject before saving anything. |
| Cancel after typing a purpose and new name | Discard both. Create no system. |

The next checkpoint is owner review of 2D before 2E. Automated secret checks are pending. The live scanner and review limit reports to 1,000 files. The draft schema allows up to 2,000.

## Review checks

In Chromium, check 320, 390, 820, 1024 and 1280 px in both themes. Verify there is no horizontal page scroll. Open Nightly photo backup, type a purpose, select it, inspect Calendar sync and return. The purpose and selection should still be there. Open the skipped report. Select all, choose New machine, enter an unused name and choose Use name and open confirmation. Escape should return to review. Preview the selection and return, then cancel and discard. The count should return to zero.

When changing the fixture, keep the embedded JSON in review.html identical to example.json. Validate it against the draft schema. Check that an unsupported version, malformed timestamp, unexpected field, missing file attributes and repeated file reference within a suggestion are rejected.
