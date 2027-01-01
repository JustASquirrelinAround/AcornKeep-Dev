"""Run from the repo root after building ./acornkeep. All data is disposable."""

import os
import secrets
import shutil
import subprocess
import tempfile
from pathlib import Path
from playwright.sync_api import sync_playwright

shots = Path(os.environ.get("SCREENSHOTS", "/tmp/acornkeep-review"))
shots.mkdir(exist_ok=True)
address = os.environ.get("TEST_ADDRESS", "127.0.0.1:18787")
base = "http://" + address
secret = secrets.token_urlsafe()
win = b'\xef\xbb\xbf# Copy documents  \r\nCopy-Item "$env:USERPROFILE\\Documents" "\\\\studio\\archive" -Recurse\r\n'
plist = b'<?xml version="1.0"?>\n<plist><dict><key>Label</key><string>local.studio.index</string></dict></plist>\n'
entries = [
    ("Check available disk space", "df -h /home", "General", "Linux"),
    ("Rebuild the media index", "launchctl list | grep studio", "Service", "macOS"),
    ("Back up project files", r"C:\Scripts\Backup.ps1", "Script", "Windows"),
    ("Inspect the DNS log", "journalctl -u pihole-FTL -n 50", "General", "Linux"),
    ("Check the print queue", "lpstat -p", "General", "macOS"),
    (
        "List running services",
        "Get-Service | Where-Object Status -eq Running",
        "Script",
        "Windows",
    ),
    (
        "Nightly photo sync",
        "systemctl list-timers photos.timer",
        "Scheduled job",
        "Linux",
    ),
]


def test(browser, code):
    context = browser.new_context(
        viewport={"width": 1280, "height": 820}, color_scheme="light"
    )
    p = context.new_page()
    errors = []
    p.on("pageerror", lambda e: (print(e), errors.append(str(e))))
    p.set_default_timeout(20000)

    def click(text):
        p.get_by_text(text, exact=True).first.click()

    def fill(key, text):
        p.locator('[name="' + key + '"]').first.fill(text)

    def shot(name):
        assert not errors, errors
        assert p.evaluate("document.documentElement.scrollWidth <= innerWidth"), name
        if p.locator(".search input[name=q]").count():
            assert p.locator(".search input[name=q]").evaluate("""input => {
                const style = getComputedStyle(input);
                function luminance(color) {
                    const values = color.match(/[0-9]+/g).map(n => n/255)
                        .map(v => v <= .04045 ? v/12.92 : ((v+.055)/1.055)**2.4);
                    return .2126*values[0]+.7152*values[1]+.0722*values[2]+.05;
                }
                const ratio = luminance(style.borderColor)/luminance(style.backgroundColor);
                return Math.max(ratio,1/ratio)>=3;
            }"""), name
        p.mouse.move(1, 1)
        p.screenshot(
            path=shots / (name + ".png"),
            full_page=name.startswith("narrow-detail")
            or name in ("detail", "dark", "phone", "phone-dark", "new-dark"),
        )

    def save():
        click("Save")
        p.wait_for_url("**/entry?id=*")

    p.goto(base)
    shot("setup")
    assert context.request.get(base + "/favicon.ico").ok
    click("Show password")
    assert p.locator("[name=password]").get_attribute("type") == "text"
    click("Show password")
    assert p.locator("[name=password]").get_attribute("type") == "password"
    fill("code", code)
    fill("password", secret)
    p.keyboard.press("Enter")
    p.wait_for_url(base + "/")
    assert p.title() == "Entries | AcornKeep"
    shot("empty")
    for i, (title, notes, kind, platform) in enumerate(entries):
        click("New Entry")
        fill("Title", title)
        if i == 0:
            click("Save")
            p.get_by_role("alert").wait_for()
            assert p.locator("[name=Title]").input_value() == title
        fill("Command", notes)
        if i == 0:
            save()
            click("Entries")
            fill("q", "-h /ho")
            p.keyboard.press("Enter")
            click(title)
            click("Copy")
            p.get_by_text("Copied", exact=True).wait_for()
            click("Entries")
            p.locator("[name=q]").focus()
            p.keyboard.press("Control+v")
            assert p.locator("[name=q]").input_value() == notes
            print("Clipboard passed. Secure context", p.evaluate("isSecureContext"))
            click(title)
            click("Edit")
        click("Purpose, type and platform")
        p.locator("select").select_option(kind)
        p.get_by_label(platform, exact=True).check()
        if i in (1, 2, 6):
            click("Files")
            if i == 1:
                click("Add file")
                click("Files")
                click("Save")
                p.get_by_text("Enter a name for file 1.").wait_for()
                assert p.evaluate("document.activeElement.name") == "Name"
                click("Remove file")
                click("Setup steps")
                click("Add step")
                click("Save")
                p.get_by_text("fill in or remove step 1.", exact=False).wait_for()
                assert p.evaluate("document.activeElement.name") == "Text"
                click("Remove step")
            picker = p.locator("[type=file]")
            picker.set_input_files(
                {"name": "bad.txt", "mimeType": "text/plain", "buffer": b"\xff\xfe\x01"}
            )
            p.get_by_text("Choose a UTF-8", exact=False).wait_for()
            name, path, data = {
                1: ("index.plist", "~/Library/LaunchAgents/index.plist", plist),
                2: ("Backup.ps1", r"\\studio\archive\Backup.ps1", win),
                6: (
                    "photos.timer",
                    "/etc/systemd/system/photos.timer",
                    b"[Unit]\nDescription=Sync photos overnight\n\n[Timer]\nOnCalendar=*-*-* 02:00:00\nPersistent=true\n\n[Install]\nWantedBy=timers.target\n"
                    + b"# Example timer line\n" * 62
                    + b"# End of timer\n",
                ),
            }[i]
            picker.set_input_files(
                {"name": name, "mimeType": "text/plain", "buffer": data}
            )
            fill("Path", path)
            if i == 6:
                fill(
                    "Purpose",
                    "Copy new photos to the studio archive every night at 2 am.",
                )
                assert not p.locator("[name=Owner]").is_visible()
                click("More details")
                fill("Owner", "studio")
                fill("Mode", "0644")
                fill("Syntax", "INI")
                fill("Note", "Keep the timer with its service.")
                click("Setup steps")
                click("Add step")
                fill("Text", "Enable the timer after saving the unit file.")
                p.locator(".steps [name=Command]").first.fill(
                    "systemctl enable --now photos.timer"
                )
                click("Add step")
                p.locator("[name=Text]").last.fill(
                    "Save the timer in the system folder."
                )
                p.get_by_text("Move up", exact=True).last.click()
                assert p.locator(".steps h3").all_inner_texts() == ["Step 1", "Step 2"]
                click("Add step")
                p.get_by_text("Remove step", exact=True).last.click()
                assert p.locator(".steps h3").all_inner_texts() == ["Step 1", "Step 2"]
                for label, command in (
                    ("Check it works", "systemctl status photos.timer"),
                    ("Undo", "systemctl disable --now photos.timer"),
                ):
                    section = p.locator("details").filter(has_text=label)
                    section.locator("summary").press("Enter")
                    section.get_by_text("Add step", exact=True).press("Enter")
                    section.locator("[name=Command]").fill(command)
        save()
        if i == 3:
            click("Edit")
            click("Files")
            p.locator("[type=file]").set_input_files(
                {
                    "name": "mixed.txt",
                    "mimeType": "text/plain",
                    "buffer": b"one\ntwo\r\nthree\n",
                }
            )
            p.fill("[name=Contents]", "one\nchanged\nthree\n")
            save()
            with p.expect_download() as d:
                click("Download")
            assert d.value.path().read_bytes() == b"one\nchanged\r\nthree\n"
        if i in (1, 2, 6):
            click("Edit")
            if i == 6:
                assert p.locator("[name=Owner]").is_visible()
                assert p.locator("[name=Contents]").get_attribute("rows") == "10"
            save()
            with p.expect_download() as d:
                click("Download")
            assert d.value.path().read_bytes() == data
            if i == 6:
                assert (
                    p.locator("ol").first.bounding_box()["y"]
                    < p.locator(".preview").bounding_box()["y"]
                )
                assert p.locator(".expand").get_attribute("aria-expanded") == "false"
                assert p.locator(".file-meta").count() == 1
                assert p.locator(".file-note + .preview").count() == 1
                p.locator(".code .copy").last.click()
                p.get_by_text("Copied", exact=True).wait_for()
                click("Edit")
                p.locator("[name=Notes]").focus()
                p.keyboard.press("Control+v")
                assert p.locator("[name=Notes]").input_value() == data.decode()
                p.once("dialog", lambda d: d.accept())
                click("Cancel")
                p.get_by_text("Show all", exact=True).press("Enter")
                assert p.locator(".preview").text_content().endswith("# End of timer\n")
                p.get_by_text("Show less", exact=True).press("Space")
            else:
                assert not p.locator(".expand").is_visible()
            assert p.get_by_text(path, exact=True).is_visible()
        click("Entries")
    assert p.locator(".listing > .copy").count() == 7
    assert p.locator(".result .copy").count() == 0
    assert p.locator(".mono").count() > 0
    p.locator(".listing > .copy").first.press("Enter")
    p.get_by_text("Copied", exact=True).wait_for()
    p.locator("[name=q]").focus()
    p.keyboard.press("Control+v")
    assert p.locator("[name=q]").input_value() == entries[-1][1]
    fill("q", "")
    p.reload()
    shot("entries")
    click("Dark mode")
    shot("entries-dark")
    click("Light mode")
    fill("q", "photos.timer")
    p.keyboard.press("Enter")
    p.wait_for_url("**/?q=photos.timer")
    assert p.locator(".result mark").first.inner_text() == "photos.timer"
    shot("search")
    click(entries[-1][0])
    assert p.locator("li").first.inner_text().startswith("Save the timer")
    assert p.locator(".copy").count() == 5
    assert p.locator("pre mark").first.inner_text() == "photos.timer"
    assert not p.locator(".preview.expanded").count()
    assert p.evaluate("scrollY") == 0
    shot("detail")
    click("Dark mode")
    shot("dark")
    p.set_viewport_size({"width": 390, "height": 844})
    shot("phone-dark")
    click("Light mode")
    shot("phone")
    p.set_viewport_size({"width": 320, "height": 740})
    shot("narrow-detail")
    click("Dark mode")
    shot("narrow-detail-dark")
    click("Light mode")
    p.set_viewport_size({"width": 390, "height": 844})
    click("Edit")
    shot("editor")
    assert "q=photos.timer" in p.url and "page=0" in p.url
    click("Cancel")
    assert "q=photos.timer" in p.url
    click("Edit")
    stale = context.new_page()
    stale.goto(p.url)
    stale.locator("[name=Notes]").fill("Keep these changes")
    fill("Notes", "<script>alert(0)</script>")
    context.clear_cookies(name="session")
    click("Save")
    p.get_by_text("then return here", exact=False).wait_for()
    assert p.locator("[name=Notes]").input_value() == "<script>alert(0)</script>"
    login = context.new_page()
    login.goto(p.url)
    login.fill("[name=password]", secret)
    login.click(".access .primary")
    login.wait_for_url("**/edit?**")
    login.close()
    p.once("dialog", lambda d: d.dismiss())
    click("Cancel")
    assert "/edit" in p.url
    save()
    assert "q=photos.timer" in p.url and "page=0" in p.url
    assert p.locator(".notes p").inner_text() == "<script>alert(0)</script>"
    stale.get_by_text("Save", exact=True).click()
    stale.get_by_text("This entry changed", exact=False).wait_for()
    assert stale.locator("[name=Notes]").input_value() == "Keep these changes"
    stale.close()
    p.locator(".code .copy").first.click()
    p.get_by_text("Copied", exact=True).wait_for()
    click("Edit")
    p.locator("[name=Notes]").focus()
    p.keyboard.press("Control+a")
    p.keyboard.press("Control+v")
    assert p.locator("[name=Notes]").input_value() == entries[-1][1]
    fill("Notes", "")
    save()
    click("Duplicate")
    assert p.locator("[name=Command]").first.input_value() == entries[-1][1]
    save()
    p.get_by_role("button", name="Archive", exact=True).click()
    click("Archive")
    click("Copy of Nightly photo sync")
    click("Restore")
    click("Copy of Nightly photo sync")
    p.get_by_role("button", name="Archive", exact=True).click()
    assert p.get_by_role("status").inner_text() == "Entry archived."
    click("Undo")
    click("Copy of Nightly photo sync")
    p.get_by_role("button", name="Archive", exact=True).click()
    click("Archive")
    click("Copy of Nightly photo sync")
    click("Delete permanently")
    click("Confirm deletion")
    assert p.title() == "Archive | AcornKeep"
    shot("archive")
    click("Entries")
    shot("mobile-list")
    click("Dark mode")
    shot("mobile-list-dark")
    click("Light mode")
    p.set_viewport_size({"width": 320, "height": 740})
    shot("narrow")
    assert p.locator("aside a, aside button").evaluate_all(
        "els => els.every(el=>el.offsetHeight>=44)"
    )
    click("Dark mode")
    shot("narrow-dark")
    click("New Entry")
    assert p.title() == "New Entry | AcornKeep"
    shot("new-dark")
    click("Sign out")
    shot("login-dark")
    fill("password", secret)
    p.keyboard.press("Enter")
    p.wait_for_url(base + "/")
    for text in (
        r"\\studio\archive",
        r"C:\Scripts\Backup.ps1",
        "local.studio.index",
        "systemctl disable",
        "End of timer",
    ):
        fill("q", text)
        p.get_by_role("button", name="Search", exact=True).press("Enter")
        p.locator(".result").first.wait_for()
        assert p.locator(".result").count() == 1
        p.locator(".result").first.press("Enter")
        p.wait_for_url("**/entry?**")
        if text == "End of timer":
            p.locator(".preview.expanded mark").wait_for()
            assert p.locator(".preview mark").bounding_box()["y"] < 740
        p.get_by_text("Entries", exact=True).press("Enter")
        p.wait_for_url(base + "/")
    click("New Entry")
    assert not p.locator("details[open]").count()
    fill("Title", "Backup photos")
    command = "tar -czf /mnt/nas/photos.tgz \\\n/home/sam/photos"
    fill("Command", command)
    notes = "Keep  both\n  lines"
    fill("Notes", notes)
    save()
    assert p.locator(".notes p").text_content() == notes
    for selector, expected in ((".notes", notes), (".code", command)):
        p.locator(selector + " .copy").click()
        p.locator(selector).get_by_text("Copied", exact=True).wait_for()
        click("Entries")
        p.locator("[name=q]").focus()
        p.keyboard.press("Control+v")
        assert p.locator("[name=q]").input_value() == " ".join(expected.split())
        p.keyboard.press("Enter")
        p.locator(".result").first.click()
    assert not errors, errors
    context.close()


with tempfile.TemporaryDirectory() as folder, sync_playwright() as pw:
    server = subprocess.Popen(
        ["./acornkeep"],
        env=dict(os.environ, ACORNKEEP_DATA=folder, ACORNKEEP_LISTEN=address),
        stdout=subprocess.PIPE,
        text=True,
    )
    try:
        code = server.stdout.readline().strip().split()[-1]
        browser = pw.chromium.launch(
            executable_path=(
                None
                if Path(pw.chromium.executable_path).is_file()
                else shutil.which("chromium")
            ),
            args=["--no-proxy-server"],
        )
        test(browser, code)
        print("Browser checks passed")
    finally:
        server.terminate()
        server.wait()
