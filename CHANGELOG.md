# Changelog

## Unreleased

### Security

- Update golang.org/x/crypto to v0.62.0 and require Go 1.27.5 or newer. Rebuild existing binaries and Docker images to apply the fixes. See the [dependency review](docs/TESTING.md#milestone-1-dependency-review).

### Milestone 2 phone updates

- Open entries in a compact phone layout with Add note and Edit at the bottom. Find Archive and Command view in Machine options.
- Append notes from a phone and review them on a computer. Back up the data directory before upgrading to database version 6.
- Make ticks easier to recognize, apply the saved view before first paint, restore list position and separate headings from the shelf.
- Keep the automatic drawing when changing only the color, and vice versa.

### Milestone 2 notebook view

- Keep focus in the paste destination when a repeated clipboard write finishes. Clear the previous confirmation as soon as copying starts.
- Start in Notebook on phones and Command on larger screens. Switch views without losing a search or changing machines.
- Show a description, setup step count and file count in Notebook. Open a step or file to read it. Keep search results and possible secrets visible.
- Open Machine options beside Search on phones to find a machine, browse all entries or scroll the shelf with arrows.

### Milestone 2 machine shelf

- Scroll the full shelf with arrows or swipe. Use Find machine to jump by name. Only the results below the shelf use pages.
- Show search totals and group ranges. Use Back to return from a group jump.
- Fit more of the first entry on phones. Give commands the full row and keep Copy beside the title.
- Refine the drawings and show the current picture while choosing a new one.
- Add a skip link, visible keyboard focus for picture choices and entry names for screen reader users on Copy buttons.
- Browse machines by drawing or name. Search across machines, jump to a matching group and clear the search to return to your selection.
- Show exact entry counts and expand long commands on phones.
- Choose a machine drawing, color or job picture, or keep automatic suggestions.
- Upgrade to schema version 5 after taking a snapshot. Back up the data directory before upgrading. Older builds cannot open the new database.

### Milestone 2 usability fixes

- Open flagged lines from the editor, saved entries, scan review and import confirmation.
- Show a **Scan results ready** link when a report arrives in another notebook section.
- Switch between the script and an explanation of the selected sources and destination. Toggle line wrapping in either size of the script preview.
- Choose scan sources once. Save reports locally without prompts, or confirm once to send. Keep individual file selection under Scan options.
- Keep searches, scan links, review drafts and editor state in the open tab when switching notebook sections.
- Place Entries first, give Scan an icon and move New Entry away from the navigation links.
- Widen lists, entries, editing and scan review. Number code lines without changing the source text.

### Milestone 2E

- Flag likely passwords, tokens and private keys in scan suggestions and confirmation, entry editing and saved entries.
- Show line numbers without quoting the values. Saving and importing stay available. Copies and downloads keep the original text.

### Milestone 2D

- Select suggested entries from a local report or a direct scan. Review files, edit titles and add a purpose before confirming the import.
- Match machines by name or hostname and flag paths already saved on that machine, including archived entries.
- Link active and archived entries to machine records in schema version 4. Save each import in one transaction. Reject repeated confirmations.

### Milestone 2C

- Group timers, services, overrides and directly referenced scripts. Link cron jobs, launchd jobs and Windows scheduled tasks to selected scripts.
- Review the suggested type, title and file list before saving one entry. Call out shared scripts and preserve the original text and metadata.
- Reject duplicate or missing file references before review. Older reports without groups still open as individual files.

### Milestone 2B

- Add Scan to the top bar. Generate scripts for Linux, macOS and Windows, review files and save individual entries. Direct return works over HTTPS or, with a warning and explicit opt-in, HTTP on a trusted local network. Confirm the destination in the terminal. Offline saving remains the default.

- Add `acornkeep scan --output scan.json` for Linux. Capture readable systemd units, cron jobs and local text scripts. Report skipped paths and uncertain package ownership.
- Write a private version 1 report with one suggestion per captured file. Grouped import and sensitive value checks are still pending.

### Milestone 2A design

- Separate machine search from naming a new machine in the mockup. Keep details visible in long lists and show missing files, editable titles and possible duplicates before confirmation.

- Add a draft scan format, machine matching rules and an interactive import review mockup with fictional data. The application is unchanged.

### Milestone 1

- Link to setup steps from entry lists. Keep newly expanded results in view on phones. Simplify the active tab, machine links and step checkboxes.

- Move navigation to the top of every page. Keep all actions visible on narrow screens.

- Group entries, search results and archived entries by machine. Keep expanded machines when returning from an entry.
- Show setup, main command and checks in order. Mark steps by hand or by copying a command. Reload to start over.
- Use the AcornKeep website palette in both themes.

- Open setup steps and the main command together in Edit. Offer splitting for saved command lists, including lists with a comment above the final command. Keep descriptions out of copied commands.

- Start with a file directly in New Entry. Use its name as the suggested title when the purpose is blank.
- Edit setup steps and the main command together after splitting a paste. Group optional fields by purpose and show saved descriptions as written.
- Keep Save visible while scrolling on phones.

- Write a sentence, name the entry and add optional details. Copy, edit and duplicate entries with the same field values.
- Offer to remove terminal prompts and split simple command lists. Support undo, keyboard shortcuts and file drops.
- Save a searchable server name with schema version 3. Existing documents stay untouched.
- Keep the first relevant search result in view and highlight repeated matches. Show a fresh sign-in form on expired actions.
- Use red navigation, bundled Atkinson fonts and a reading order that puts prerequisites before the main command.

- Add Go and Chromium checks for pull requests and changes to main.
- Split Command and Notes. Copy commands from the list and keep existing text in Notes during the version 2 upgrade.
- Rebuild search to match extra spaces, multiline commands and words in any order. Prioritize phrases, highlight hits and keep the results page through edits.
- Put steps before collapsible files, group optional metadata and warn about ambiguous changes to mixed line endings.
- Keep drafts through sign-in, return to local pages, show field errors, offer Undo after archiving and improve phone navigation, contrast and page titles.
- Limit failed sign-ins, check database readiness on GET and HEAD, and clear replaced or deleted text from the live database. Snapshots can retain old text.
- Listen on every IPv4 interface by default. Set `ACORNKEEP_LISTEN=127.0.0.1:8787` for local access only.
- Provide standalone Linux development archives for amd64 and arm64 with SHA-256 checksums.
- Set up one owner account with a one-time code. Sign in for seven days or reset the password on the host.
- Save a command with a title. Add purpose, type, platforms, files and ordered setup, check and undo steps as needed.
- Edit or duplicate an entry. Archive it, restore it or confirm permanent deletion. Older tabs cannot overwrite a newer save.
- Find literal text in entries and files. Review an excerpt, open the entry and copy text or download a file.
- Use the new orange-red palette in light and dark themes. Both layouts support keyboard navigation and narrow screens.
- Run the Go binary locally or use the unprivileged Docker image built from source.
