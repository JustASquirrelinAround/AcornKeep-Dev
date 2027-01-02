# Milestone 1 test notes

## Repeat the checks

The GitHub Actions workflow in `.github/workflows/ci.yml` runs these checks on pushes and pull requests to main. Coverage, the search benchmark and the non-loopback browser run are additional local checks.

Use Linux with Go 1.27.5 or newer. Run in the development repository.

```sh
go mod verify
go vet ./...
go test -cover ./...
go test -race ./...
go test -run '^$' -bench BenchmarkSearch -count=3
CGO_ENABLED=0 go build -o acornkeep .
```

The race detector needs a C compiler. The application does not. The optional browser suite uses Python 3 with Playwright and Chromium. Install the Python package in a virtual environment. The suite prefers Playwright’s Chromium and falls back to chromium on PATH. Install the bundled browser with `python -m playwright install chromium`.

```sh
python -m venv /tmp/ak-browser
. /tmp/ak-browser/bin/activate
python -m pip install playwright
python tests/browser.py
```

The script starts a temporary server on 127.0.0.1:18787, creates fictional data, writes screenshots under `/tmp/acornkeep-review` and stops the server. Set `SCREENSHOTS` to change the output directory. For the HTTP clipboard fallback, set `TEST_ADDRESS` to a non-loopback address on the test machine with a free port on a trusted network. Check that the script reports `Secure context False`. It copies a saved command and pastes it into the search field.

## Review environment

Linux amd64, Go 1.27.5 on the host, Chromium with headless Playwright, 1280 × 820 desktop, 390 × 844 and 320 × 740 phone viewports. The workspace reported an AMD EPYC 9V74 with a four-CPU quota and a 16 GiB memory limit. The image uses Go 1.27.5 at build time. This workspace uses a managed certificate authority. The Docker build used `--secret id=ca,src=/etc/ssl/certs/ca-certificates.crt` to make the host trust bundle available only during module download.

## Coverage

Final runs of Go tests, the race detector, go vet and the browser suite passed. Go statement coverage reached 72.3% after the audit. The Docker test verified user 10001, health, setup, saving and persistence across a container restart.

- Storage tests cover foreign keys, migration snapshot recovery checks, refusal of newer schemas, validation, stale edits, literal matching and paging.
- Request tests cover signed-out access, setup, cookie settings, blocked changes without a request token, stored HTML, exact downloads, archive visibility, password reset and login throttling.
- Browser tests cover the first command, editing, keyboard interaction, uploads and rejection of invalid text, download after another save, step ordering, duplication, conflict recovery, archive, restore, confirmed deletion, sign out and login. The test fixtures include a Windows network path and a PowerShell file with a byte order mark, CRLF and trailing spaces, a macOS plist and a Linux timer.
- Restart and CLI checks used a disposable data directory. The original session and entry survived a restart. Resetting the password rejected the old session and allowed a new login.
- A benchmark searched for a unique match in the third file across 1,000 entries with three roughly 1 KiB files each. Three runs before the audit fixes measured 35.6, 34.7 and 38.4 ms per search. Afterward they measured 35.7, 28.7 and 33.6 ms. The median changed from 35.6 to 33.6 ms. These runs overlap and do not establish a speedup. This measures the storage query and excerpt, excluding HTTP and rendering.

## Audit regression checks

The five Part 1 reproductions failed on aaba70a. Tests now cover retrying a draft with a renewed session, rejection of stale edits and invalid tokens, ranked paging, whole-file copies from collapsed previews, separate Command and Notes, and inspection of live database bytes after an edit and permanent deletion. The upgrade check started with aaba70a and retained the password, session and entry. The version 2 migration test also checks the original Notes and the snapshot.

The timer regression test saves a commented command list intact, splits it in Edit, checks Undo, reopens the saved steps, edits all three commands and searches for the final description.

The browser suite checks file-only uploads and downloads, writing a file, saving from a short viewport, editing and reordering split commands, and undoing a split. The short viewport simulates reduced space without opening a device keyboard.

The browser suite checks both themes at all three widths, including a long timer file and multiple steps. It checks input contrast, touch targets, hidden matches, error focus, clipboard contents, archive Undo and mixed line endings. Request tests cover local login destinations, status pages, concurrent login reservations and database failure on GET and HEAD health checks.

## Limits

Phone checks used browser viewports. Clipboard fallback ran on the host's network address from the same machine. Physical phones, a second computer, other browser engines, HTTPS proxy deployment, ARM hardware and distribution compatibility remain unverified. The tests do not establish full keyboard or screen reader accessibility. The scanner, import, export and backup tests belong to later milestones.

## Milestone 1 dependency review

GitHub reported seven critical, two high and four moderate alerts. The REST alert endpoint returned HTTP 403 for the integration. After the update, GitHub GraphQL reported zero open alerts but returned no alert history for individual verification. The public GitHub Advisory Database matched these 13 advisories to the original `golang.org/x/crypto` v0.45.0. All have a first patched version of v0.52.0. They affect SSH, known hosts or the SSH agent. AcornKeep uses bcrypt and its Blowfish dependency. Its compiled dependency list contains no SSH packages.

| Advisory | Severity | Affected behavior |
| --- | --- | --- |
| [CVE-2026-39830](https://github.com/advisories/GHSA-vgwf-h737-ff37) | Critical | Unexpected channel responses |
| [CVE-2026-39831](https://github.com/advisories/GHSA-89gr-r52h-f8rx) | Critical | Security key presence checks |
| [CVE-2026-39832](https://github.com/advisories/GHSA-f5wc-c3c7-36mc) | Critical | Agent constraints on forwarded keys |
| [CVE-2026-39833](https://github.com/advisories/GHSA-jppx-rxg9-jmrx) | Critical | Agent key constraints |
| [CVE-2026-39834](https://github.com/advisories/GHSA-rm3j-f69w-wqmq) | Critical | Large channel writes |
| [CVE-2026-42508](https://github.com/advisories/GHSA-5cgq-3rg8-m6cv) | Critical | Revoked host keys |
| [CVE-2026-46595](https://github.com/advisories/GHSA-x527-x647-q7gg) | Critical | Permissions from public key verification |
| [CVE-2026-39829](https://github.com/advisories/GHSA-w879-237q-wc7r) | High | Resource use during key validation |
| [CVE-2026-46597](https://github.com/advisories/GHSA-q4h4-gmj2-qvw2) | High | Arithmetic panic during SSH processing |
| [CVE-2026-39827](https://github.com/advisories/GHSA-qpw4-5x99-6vjp) | Moderate | Memory retained by rejected channels |
| [CVE-2026-39828](https://github.com/advisories/GHSA-45gg-vh54-h5m9) | Moderate | Certificate restrictions |
| [CVE-2026-39835](https://github.com/advisories/GHSA-78mq-xcr3-xm33) | Moderate | Host key and authentication callback panics |
| [CVE-2026-46598](https://github.com/advisories/GHSA-9m57-25v3-79x9) | Moderate | Agent client panic |

The update uses `golang.org/x/crypto` v0.62.0. This also covers newer Go advisories beyond the original 13. Go 1.27.5 addresses standard library findings in the HTTP and JSON paths. Rebuild the binary or image to pick up these fixes. No database migration or password change is needed.

To check the module graph, the application's call paths and the built binary, install the Go team's scanner and run the following commands after building.

```sh
go mod verify
govulncheck -scan module
govulncheck ./...
govulncheck -mode binary ./acornkeep
```

The review used govulncheck v1.11.0 with the [Go team's advisory snapshot](https://github.com/golang/vulndb/tree/f764e30d5e27e614a783fcc8692f29c18c7a55e5/data/osv) via `-db` because the live Go vulnerability service was unavailable in the build environment. Findings can change as new advisories are published.

The updated graph returned zero matches across 15 module versions checked against GitHub's public advisories. The Go module, source and binary scans also reported zero findings. An upgrade check used a disposable database created by commit `e3648c0`. The saved entry, active session and original password worked after the upgrade. The reset command then invalidated the old session and allowed login with the new password.

Regression checks for commit `61ca578` passed with Go 1.27.5. These included the Go suite (67.2% statement coverage), the race detector, go vet, both Chromium clipboard paths, and container setup, save and restart as user 10001. The binary built from the clean commit passed a separate vulnerability scan.

## Standalone development archives

The original Linux amd64 and arm64 archives were built from f43cc55 with Go 1.27.5, CGO_ENABLED=0, -trimpath and stripped symbols. Both binaries passed the snapshot vulnerability scan. Setup, saving and restart were tested in unprivileged containers without Go. The amd64 test ran natively. The arm64 test used QEMU 10.0.13. Downloads from GitHub matched both local SHA-256 checksums.

## Network listener

With ACORNKEEP_LISTEN unset, the standalone binary answered the health check on loopback and both non-loopback IPv4 addresses on the test host. With ACORNKEEP_LISTEN=127.0.0.1:8787, only loopback answered. These checks used the same host and did not test a separate computer or the site's firewall.

## Three-step editor

Use Node 24 for editor development. Run the following from the repository root before the Go and browser checks. The last command checks for an out-of-date bundle.

```sh
cd frontend
npm ci --ignore-scripts
npm test
npm run build
git diff --exit-code -- ../web/editor.js
cd ..
```

Go tests cover version 3 snapshots, unchanged JSON, server search and suggestions, and expired sessions. Go statement coverage for this change was 72.0%. Module tests cover name suggestions, restoring original line endings, validation, filtering empty rows, file rejection, undo and conservative paste suggestions. The browser suite exercises command and note entry, keyboard shortcuts, step order, undo after further edits, mixed uploads and file drops. It retains checks for stale edits, recovery, downloads and plain HTTP copying. The old inline error for an entirely empty step was replaced by a check that empty rows are omitted.

The visual review used Chromium at 1280, 820, 390 and 320 px in both themes. Check each stage, each expanded detail, the edit summary, a complete scheduled job and a note. Verify there is no horizontal page overflow and phone controls have at least 44 px of height. Check that Copy stays alongside short commands and the file preview ends on a whole line. Sampled text and control colors met the 4.5:1 and 3:1 targets respectively.

The source Docker build used the trust bundle described above. The image ran setup, save and restart as user 10001. The Go and Docker builds used the checked-in editor bundle. Neither requires Node.

## Machine grouping and entry steps

The final comparison alternated the baseline and updated binaries three times, with 60 searches per run and no browser or ARM tests running. Both fixtures had 1,000 entries across 30 machines with one unique match in the third file. The baseline used d37bf5b with only the fixture’s Server names added. The updated binary used a30dfee. Run `go test -run '^$' -bench '^BenchmarkSearch$' -benchmem -benchtime=60x` on each version.

| Version | Milliseconds per search | Median | Allocations per search |
| --- | --- | --- | --- |
| Previous list | 84.56, 38.28, 30.87 | 38.28 ms | 74 |
| Machine groups | 60.19, 37.09, 26.60 | 37.09 ms | 144 |

The times overlap and both sets fell over the course of the test. They do not establish a speedup. This measures one selective storage query and the result text, excluding HTTP and rendering. A separate run of the updated version while the browser tests and archive build were active had a median of 65.20 ms.

The review used the top navigation bar at all four widths. Entries, Archive, New Entry, theme and sign out remain available without opening a menu. The previous sidebar assertion now checks the top bar. Tests for the old 20-entry page boundary now check that machines stay together, that the last page is reachable and that rows expand without duplicates. The mobile tests use Chromium viewports.

Check expansion with and without JavaScript, keyboard focus, special characters, Back, Cancel and Save. Check manual ticks, exact copies, failed copies, reload and clearing. Review the two machine pages, expanded rows, file matches, short and full entries and the editor at 1280, 820, 390 and 320 pixels in both themes.

### Milestone 1 layout refinements

The Chromium suite checks the active navigation fill on hover, links for one and two setup steps, the Run checkbox position, mobile search spacing, focus after expanding a machine and the underline on machine paging links.

For a short-screen check, use a 320 × 750 or 390 × 750 viewport. Put at least 14 entries under one machine with other machines following it. Scroll to Show 9 more and activate it. The first added result should receive focus and remain fully visible. Tab should reach Copy on that row. Check that a setup link opens First and that returning to the list preserves the search and expanded machines.

### Milestone 2A import review

Run `python tests/import_review.py` with the same Playwright environment as the notebook suite. The existing CI browser run also invokes these checks. Set `IMPORT_SCREENSHOTS` to an output directory to capture the 1280 and 390 px views.

The test supplies local styles, fonts and fictional scan data through Playwright. It generates 60 suggestions in memory. It checks both themes at 1280, 820, 390 and 320 px, including keyboard navigation, machine search and creation, warning details, title validation, cancellation, missing metadata, long text and narrow screens. These checks exercise the mockup only. They do not establish scanner behavior, real secret detection, screen reader compatibility or physical device support.

## Milestone 2B scanner

The Go tests use temporary directories containing fictional services, timer units, overrides, user units, cron jobs, scripts and package lookup results. They cover private output, refusing existing files, LF and CRLF text, a byte order mark, non-UTF-8 input, a pipe, links, uncertain ownership, shared omissions, ambiguous commands and size limits.

To exercise the command with actual local package managers, build the Linux executable and run the disposable container checks from the repository root.

```sh
CGO_ENABLED=0 go build -o acornkeep .
python tests/scan_containers.py
```

Docker needs the Debian 12 slim and Fedora 43 minimal images. Pulling them can require internet access. Each test container runs with networking disabled, a read-only root, read-only fictional sources and a writable temporary output directory. Tests run as root and UID 10001. They verify file captures, skipped packages, permissions, no notebook database, refusal to overwrite and that the scripts never create their marker. Set `SCANNER` to test an extracted build. For an arm64 executable on an amd64 host, set `ARM_EMULATOR` to a static qemu-aarch64 executable.

The 2B checks used containers with Debian and Fedora user space on the same Linux kernel. ARM64 was emulated. Separate virtual machines, native ARM hardware and a running cron or systemd installation were not tested. The test suite does not scan the host.

## Generated scan checks

Run the commands above. The browser suite includes tests/scan_page.py. It checks the local HTTP notice, optional terminal selection, tab state, downloads for all three platforms, shell syntax, changes to the selected sources, full-screen controls and review of untrusted text. TestScanInbox covers public address rejection, protocol changes, session isolation, CSRF, single use, cancellation, expired sessions and links, and report limits.

For Milestone 2C, check the timer, explicit service, override and shared-script fixtures in the Go suite and the grouped saves in the browser suite. The disposable container checks also verify that each expected timer or cron job includes its script. For generated scripts, use fictional jobs with absolute paths. Enable individual selection, select the job and its script, review the suggestion and confirm that one save preserves both files. Repeat with the script omitted. Confirm the missing file is never added automatically.

For HTTPS, run behind a local test proxy with a trusted test certificate, the HTTPS setting enabled and a disposable database. Use a fictional systemd unit in a disposable Linux environment. Use individual selection for that unit, check the destination, decline once, then rerun and confirm. Verify that it opens for review, preserves CRLF and displays HTML as text. Save one entry and confirm its machine and text. Repeat using a local report. Never scan a live server as part of these checks.

Development checks used Chromium, Linux, a local TLS proxy and synthetic sources. Shell and PowerShell fixture tests on Linux do not establish native macOS or Windows compatibility. Check launchd, Task Scheduler, local permissions and certificate handling on those systems before a release.

## Milestone 2D

Run the Go and browser suites above. The transaction tests force a failure after the first insert, check rollback, retry and replay, and exercise archived matches, shared files, expired tickets, CSRF, destination changes and migration from version 3. Browser tests verify that opening and editing a row leaves it unchecked and that unselected files stay out of the request.

For a live check, open docs/import/example.json. Edit a title and purpose. Select two suggestions and import them. Reopen the report and verify that matching paths link to both entries. Archive one and repeat. Change the destination and verify that the warnings refresh. Use a different name for the same source, import, then reopen the report. Both destinations should be available and neither should be selected automatically.

## Milestone 2E

Run the frontend tests for common credentials, variable references, line endings and repeated matches. The browser suite checks Calendar sync in the sample report, selection and confirmation, then saves a fictional password in a CRLF file and verifies the downloaded bytes. Check a two-line command with a fictional password on line 2. Replace the password with a shell variable and verify the warning clears. Inspect both themes at desktop and phone widths.

## Notebook navigation and scans

Run the browser suite. Switch to Archive during a scan and back to Scan. Verify the same script and link remain. Keep a search and a multiline New Entry draft open while reviewing a report. Return to each section and check the query, command, checked items and purpose. Test browser Back and Forward. Compare downloaded and copied text with the original, including blank lines.

With fictional sources, run fresh scripts using the default options. Expect no questions for local output. For direct return, decline once and verify nothing arrives. Run again and confirm. Test the optional view command, individual selection and protection against overwriting an existing local report. Use a disposable machine or isolated fixture.

Change the OS, sources, file selection and destination with **What it does** open. Compare the summary with the generated script. Check **Wrap lines** in full screen and compare downloads with the preview. Send a fictional report while using Entries. Check that the results link opens review without clearing the search. Follow a warning from import confirmation and verify the selection remains checked. Check the editor selection and saved preview with a flagged line below the fold in a CRLF file.

The layout review covers setup, sign-in, empty and populated lists, search, archive, entry details, creation, editing, scan generation, waiting, review, import success and missing entries. Check all pages at desktop and phone widths in both themes. Include intermediate widths around the header breakpoint. Verify that navigation, account actions and the current page fit inside the viewport.

## Milestone 2 shelf

Run the Go, frontend and browser suites above. The browser suite includes tests/shelf.py. Check both themes at 1280, 390 and 320 pixels. Use a mix of named and unnamed entries and at least nine machines. Check the keyboard controls for the drawing picker, the saved choice after reload, a search across groups, clearing search, a wrapped command and a manual picture override. Compare a version 4 entry body before and after opening the database. Use a disposable copy.

Verify that all nine machines are on one shelf while the first page lists eight groups. Try both arrows, the skip link, a group on each page and browser Back and Forward. Reload All entries. At 320 by 568 pixels, check that the first command is visible and the account controls clear New Entry. Use the arrow keys to move through pictures and verify the focused choice stays between the preview and Save.

## Milestone 2 notebook view

Check Entries and Archive on both sides of the 720 pixel breakpoint. Switch views in a search, reload and open the same entry. Confirm that phone and desktop choices are independent. In Notebook, expand a setup command, copy it and check the tick. Resize and confirm the tick survives. Expand a file and verify the contents. Check that possible secrets and search matches are visible without opening a disclosure. On phones, open Machine options and try Find machine.

## Milestone 2 phone updates

Run the Go tests for the schema 5 upgrade, request retries, stale edits, stale review, pruning, archive and deletion. The browser suite calls tests/phone.py using Chromium touch emulation in portrait and landscape. It checks the initial view with app.js blocked, scroll restoration, switching views, copy and ticks, file downloads, note cancellation, interrupted saves, repeat taps, desktop review, compact navigation and draft retention. The shelf tests check independent drawing and color choices.

On a physical phone, check the keyboard and safe area with a long note. Rotate while typing, close the keyboard, save, and check that the entry returns to the same place. Repeat in both themes.
