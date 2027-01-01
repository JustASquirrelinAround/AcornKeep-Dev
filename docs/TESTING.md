# Milestone 1 test notes

## Repeat the checks

Use Linux with Go 1.25 or newer. Run in the development repository.

```sh
go vet ./...
go test -cover ./...
go test -race ./...
go test -run '^$' -bench BenchmarkSearch
CGO_ENABLED=0 go build -o acornkeep .
```

The race detector needs a C compiler. The application does not. The optional browser suite uses Python 3 with Playwright and Chromium. Install the Python package in a virtual environment. If Chromium is already on PATH the suite uses it. Otherwise install it with `python -m playwright install chromium`.

```sh
python -m venv /tmp/ak-browser
. /tmp/ak-browser/bin/activate
python -m pip install playwright
python tests/browser.py
```

The script starts a temporary server on 127.0.0.1:18787, creates fictional data, writes screenshots under `/tmp/acornkeep-review` and stops the server. Set `SCREENSHOTS` to change the output directory. For the HTTP clipboard fallback, set `TEST_ADDRESS` to a non-loopback address on the test machine with a free port on a trusted network. Check that the script reports `Secure context False`. It copies a saved command and pastes it into the search field.

## Review environment

Linux amd64, Go 1.27.4 on the host, Chromium with headless Playwright, 1280 × 820 desktop, 390 × 844 and 320 × 740 phone viewports. The workspace reported an AMD EPYC 9V74 with a four-CPU quota and a 16 GiB memory limit. The image uses Go 1.25 at build time. This workspace uses a managed certificate authority. The Docker build used `--secret id=ca,src=/etc/ssl/certs/ca-certificates.crt` to make the host trust bundle available only during module download.

## Coverage

Final runs of Go tests, the race detector, go vet and the browser suite passed. Go statement coverage was 67.2%. The Docker test verified user 10001, health, setup, saving and persistence across a container restart.

- Storage tests cover foreign keys, migration snapshot recovery checks, refusal of newer schemas, validation, stale edits, literal matching and paging.
- Request tests cover signed-out access, setup, cookie settings, blocked changes without a request token, stored HTML, exact downloads, archive visibility, password reset and login throttling.
- Browser tests cover the first command, editing, keyboard interaction, uploads and rejection of invalid text, download after another save, step ordering, duplication, conflict recovery, archive, restore, confirmed deletion, sign out and login. The test fixtures include a Windows network path and a PowerShell file with a byte order mark, CRLF and trailing spaces, a macOS plist and a Linux timer.
- Restart and CLI checks used a disposable data directory. The original session and entry survived a restart. Resetting the password rejected the old session and allowed a new login.
- A benchmark searched for a unique match in the third file across 1,000 entries with three roughly 1 KiB files each. One run averaged 72.7 ms over 14 searches while other builds were running. This measures the storage query and excerpt, excluding HTTP and rendering.

## Limits

Phone checks used browser viewports. Clipboard fallback ran on the host's network address from the same machine. Physical phones, a second computer, other browser engines, HTTPS proxy deployment, ARM hardware and distribution compatibility remain unverified. The tests do not establish full keyboard or screen reader accessibility. The scanner, import, export and backup tests belong to later milestones.
