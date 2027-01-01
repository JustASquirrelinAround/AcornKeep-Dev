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

Run `go test -run '^$' -bench '^BenchmarkSearch$' -benchmem -count=3`. The same 1,000 entries across 30 machines had one match in the third file. On d37bf5b with the machine names added to the fixture the three runs took 24.26, 34.39 and 50.25 ms per search. Grouped search took 31.98, 35.19 and 32.48 ms. Median times were 34.39 and 32.48 ms respectively. The ranges overlap. Allocations rose from 75 to about 158 per search. This measures one selective query, excluding HTTP and rendering.

Check expansion with and without JavaScript, keyboard focus, special characters, Back, Cancel and Save. Check manual ticks, exact copies, failed copies, reload and clearing. Review the two machine pages, expanded rows, file matches, short and full entries and the editor at 1280, 820, 390 and 320 pixels in both themes.
