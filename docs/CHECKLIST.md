# Development checklist

See [the plan](PLAN.md) for acceptance criteria and [test notes](TESTING.md) for coverage.

## Milestone 1

- [x] Refine active navigation, setup links, mobile search spacing, machine expansion, paging links and step alignment.

- [x] Group entries by machine, page whole groups and restore expanded results.
- [x] Show instructions in order and track copied or marked steps on the open page.
- [x] Apply the website palette and review desktop and phone widths in both themes.

- [x] Edit setup and main commands together. Split saved blocks and retain descriptions for every command.

- [x] Start with a file, edit split commands together and keep Save visible on phones.

- [x] Separate development and release repositories. Keep the supplied instructions and plan in source control.
- [x] Go server, embedded assets, SQLite, numbered migrations and pre-migration snapshots.
- [x] First-use code, owner login, sign out, session expiry and host password reset.
- [x] Create, read, edit, duplicate, archive, restore and confirm permanent deletion.
- [x] Retain invalid drafts, warn about unsaved changes and reject conflicting updates.
- [x] Optional purpose, platform, type, UTF-8 files and ordered steps with commands.
- [x] Literal search, excerpts, paging and a separate archive.
- [x] Copy with a plain HTTP fallback and download original file bytes.
- [x] Light and dark layouts for desktop and phone widths.
- [x] Document local startup and examples for Linux, Windows and macOS.
- [x] Recover drafts after login, keep result navigation and support archive Undo.
- [x] Separate Command and Notes, migrate existing entries and clear obsolete text from the live database.
- [x] Rank phrases, highlight file matches and check both themes at 1280, 390 and 320 px.
- [x] Add a read-only CI workflow for the Go and browser checks.
- [x] Three-step editor, machine selection, note mode, optional command cleanup and undo.
- [x] Local fonts, editor build verification and layout checks at 1280, 820, 390 and 320 px.
- [x] Owner authorized the Milestone 2A design.

## Milestone 2A

- [x] Draft the [scan format, fictional example and machine matching rules](import/README.md).
- [x] Check the interactive review mockup on desktop and phone widths in both themes.
- [x] Review long scans, search or name machines without moving the list, edit titles and show omitted files and possible duplicates in the mockup.
- [x] Owner approved the review design and starting 2B.

## Milestone 2B

- [x] Add a read-only local Linux scan command and private v1 output.
- [x] Test package exclusions, file limits, links, permissions and direct script references with fictional data.
- [x] Generate scripts for Linux, Windows and macOS. Review files offline or through an expiring HTTPS or confirmed local HTTP link.
- [ ] Verify scripts on native Windows and macOS and across Linux distributions.
- [x] Owner approved starting 2C.

## Milestone 2C

- [x] Group selected files by job, including systemd overrides, literal script references and shared scripts.
- [x] Validate file links and review one suggested entry at a time for direct and offline scans.
- [x] Preserve file text, names, paths and available ownership and permissions on save.
- [x] Owner approved starting 2D.

## Milestone 2D

- [x] Link manual and imported entries to machines. Migrate existing Server values after a snapshot.
- [x] Review grouped files, edit titles and purposes, select entries and confirm one atomic import.
- [x] Warn about matching paths on active and archived entries. Leave existing entries untouched.
- [x] Owner approved starting 2E.

## Milestone 2E

- [x] Check scan suggestions and selected entries at confirmation for possible passwords, tokens and private keys.
- [x] Show line numbers while editing and viewing entries. Keep matched values out of warnings.
- [x] Preserve file contents and allow saves without an extra prompt.
- [x] Simplify generated scans, retain work across notebook sections and number code lines.
- [x] Review the top bar and desktop and phone layouts across notebook pages.
- [x] Link secret warnings to the affected lines and announce background results in the open tab.
- [x] Explain selected scan sources and destinations and let readers switch line wrapping on or off.
- [x] Add the machine shelf, grouped search, All entries, artwork choices and schema 5 migration.
- [x] Keep the shelf continuous, compact phone rows, refine machine and squirrel drawings, and support keyboard navigation and search history.
- [x] Add Notebook and Command views, separate phone and desktop preferences, and expandable steps and files.
- [x] Simplify the touch layout, keep Edit and Add note visible and preserve phone drafts.
- [x] Append notes transactionally and support desktop review across machines with schema 6.
- [x] Clarify ticks, resolve the view before paint, restore list position, space headings and preserve automatic machine styles.
- [x] Test artwork selection, command wrapping, machine navigation and saved pictures.
- [ ] Owner review of the revised Milestone 2 build before Milestone 3.

## Known limits

- JavaScript is required for editing and copying. Browsers may normalize clipboard line endings. Upload and download files when bytes matter.
- Search scans a lower-case copy of the text. Storage and search time grow with total content.
- Data is readable by anyone with access to the database. Do not put sensitive data in this review build.
- Only Linux hosting is in scope. The test environment does not establish compatibility with every distribution, browser or physical device.

## Remaining work

- [ ] Milestone 3. Reinstall guide with optional redaction, backup and restore.
- [ ] Milestone 4. System and tag management, filters, favorites, revisions and repeat scans.
- [ ] Milestone 5. Release testing, CI, builds and documentation. Confirm the license and obtain release approval.
