"""Run from the repo root after building ./acornkeep. All data is disposable."""

import os
import secrets
import shutil
import subprocess
import tempfile
from pathlib import Path
from playwright.sync_api import sync_playwright

from import_review import review
from scan_page import scan_page
from shelf import shelf
from phone import phone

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
        link = p.get_by_text(text, exact=True).first
        href = link.get_attribute("href")
        link.click()
        if href and href.startswith("/") and not href.startswith("/download"):
            p.wait_for_url(base + href)

    def fill(key, text):
        p.locator('[name="' + key + '"]').first.fill(text)

    def shot(name):
        if "/new" in p.url or "/edit" in p.url:
            p.locator(".flow").wait_for()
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
    scan_page(p, base)

    def button(name, page=p):
        page.get_by_role("button", name=name, exact=True).first.click()

    def extras(page=p):
        button("Change: Add details (optional)", page)

    def notes_panel(page=p):
        extras(page)
        button("Notes", page)

    def upload(name, data):
        return {"name": name, "mimeType": "text/plain", "buffer": data}

    for i, (title, command, kind, platform) in enumerate(entries):
        click("New Entry")
        if i == 0:
            click("Next")
            p.get_by_role("alert").wait_for()
            assert p.evaluate("document.activeElement.name") == "Purpose"
        if i == 6:
            fill("Purpose", "sync photos every night")
        fill("Command", command)
        p.keyboard.press("Enter")
        if i == 6:
            assert p.locator("[name=Title]").input_value() == "Sync photos every night"
        fill("Title", title)
        if i == 0:
            p.keyboard.press("Enter")
            p.wait_for_url("**/entry?id=*")
            click("Entries")
            fill("q", "-h /ho")
            p.keyboard.press("Enter")
            p.wait_for_url("**/?**q=-h+%2Fho*")
            click(title)
            click("Copy")
            p.get_by_text("Copied", exact=True).wait_for()
            click("Entries")
            p.locator("[name=q]").focus()
            p.keyboard.press("Control+v")
            assert p.locator("[name=q]").input_value() == command
            print("Clipboard passed. Secure context", p.evaluate("isSecureContext"))
            click(title)
            click("Edit")
            button("Add: Add details (optional)")
        else:
            button("Add details")
        button("Type")
        p.locator("select").select_option(kind)
        button("Where it runs")
        p.get_by_label(platform, exact=True).check()
        if i in (1, 2, 6):
            if i == 1:
                click("Write a file")
                fill("Path", "/example")
                button("Save")
                p.get_by_text("Enter a file name.").wait_for()
                assert p.evaluate("document.activeElement.name") == "Name"
                button("Remove New file")
                button("Undo")
                button("Change: New file")
                assert p.locator("[name=Path]").input_value() == "/example"
                button("Remove New file")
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
            p.locator("[type=file]").set_input_files(
                [upload("bad.txt", b"\xff\xfe"), upload(name, data)]
            )
            p.get_by_text("bad.txt: Choose a UTF-8", exact=False).wait_for()
            fill("Path", path)
            if i == 6:
                assert not p.locator("[name=Owner]").is_visible()
                click("More file details")
                for k, v in [
                    ("Owner", "studio"),
                    ("Mode", "0644"),
                    ("Syntax", "INI"),
                    ("Note", "Keep the timer with its service."),
                ]:
                    fill(k, v)
                button("Change: Where it runs")
                button("Add a machine")
                fill("Server", "nas")
                button("Steps to do first")
                fill("Text", "Enable the timer after saving the unit file.")
                button("Add its command")
                fill("Command", "systemctl enable --now photos.timer")
                p.locator("[name=Text]").press("Enter")
                p.locator("[name=Text]").last.fill(
                    "Save the timer in the system folder."
                )
                button("Move step 2 up")
                assert p.evaluate("document.activeElement.name") == "Text"
                assert p.locator("[name=Text]").first.input_value().startswith("Save")
                click("Add step")
                button("Remove step 3")
                assert p.locator(".steps [name=Text]").count() == 2
                for label, cmd in [
                    ("How to check it works", "systemctl status photos.timer"),
                    ("How to undo it", "systemctl disable --now photos.timer"),
                ]:
                    button(label)
                    button("Add its command")
                    fill("Command", cmd)
        save()
        if i == 3:
            click("Edit")
            extras()
            p.locator("[type=file]").set_input_files(
                upload("mixed.txt", b"one\ntwo\r\nthree\n")
            )
            fill("Contents", "one\nchanged\nthree\n")
            save()
            with p.expect_download() as d:
                click("Download")
            assert d.value.path().read_bytes() == b"one\nchanged\r\nthree\n"
        if i in (1, 2, 6):
            click("Edit")
            if i == 6:
                extras()
                button("Change: photos.timer")
                assert p.locator("[name=Owner]").is_visible()
                assert p.locator("[name=Contents]").evaluate(
                    "el=>el.scrollHeight>el.clientHeight"
                )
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
                notes_panel()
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
    assert (
        p.locator(".views [data-view=command]").get_attribute("aria-pressed") == "true"
    )
    click("All entries")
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
    assert p.locator(".topbar").evaluate(
        """el=>el.offsetWidth===innerWidth &&
      [...el.querySelectorAll("button,a")].every(x=>x.getBoundingClientRect().bottom<=el.getBoundingClientRect().bottom)"""
    )
    active = p.locator(".bar nav [aria-current]")
    fill_color = active.evaluate("el=>getComputedStyle(el).backgroundColor")
    active.hover()
    assert active.evaluate("el=>getComputedStyle(el).boxShadow") == "none"
    assert active.evaluate("el=>getComputedStyle(el).backgroundColor") == fill_color
    shot("entries")
    click("Dark mode")
    shot("entries-dark")
    click("Light mode")
    fill("q", "photos.timer")
    p.keyboard.press("Enter")
    p.wait_for_url("**/?**q=photos.timer*")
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
    notes_panel(stale)
    notes_panel()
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
    p.get_by_text("Cancel", exact=True).click()
    assert "/edit" in p.url
    save()
    assert "q=photos.timer" in p.url and "page=0" in p.url
    assert p.locator(".notes p").inner_text() == "<script>alert(0)</script>"
    stale.get_by_text("Save", exact=True).click()
    stale.get_by_text("This entry changed", exact=False).wait_for()
    assert stale.locator("[name=Notes]").input_value() == "Keep these changes"
    stale.close()
    p.locator(".code.command .copy").first.click()
    p.get_by_text("Copied", exact=True).wait_for()
    click("Edit")
    extras()
    button("Change: Notes")
    p.locator("[name=Notes]").focus()
    p.keyboard.press("Control+a")
    p.keyboard.press("Control+v")
    assert p.locator("[name=Notes]").input_value() == entries[-1][1]
    fill("Notes", "")
    save()
    click("Duplicate")
    p.locator("[name=Title]").wait_for()
    button("Change: Finish the sentence")
    assert p.locator("#Command-entry").input_value() == entries[-1][1]
    assert (
        p.locator(".steps [name=Command]").first.input_value()
        == "systemctl enable --now photos.timer"
    )
    click("Next")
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
    assert p.locator(".topbar a, .topbar button").evaluate_all(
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
        p.wait_for_url("**/?**q=**")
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

    command = "tar -czf /mnt/nas/photos.tgz \\\n/home/sam/photos"
    fill("Command", command)
    click("Next")
    fill("Title", "Backup photos")
    button("Add details")
    button("Notes")
    notes = "Keep  both\n  lines"
    fill("Notes", notes)
    save()
    assert p.locator(".notes p").text_content() == notes
    assert p.locator(".command [data-line]").count() == 2
    assert p.locator(".command pre").text_content() == command
    for selector, expected in ((".notes", notes), (".code", command)):
        p.locator(selector + " .copy").click()
        p.locator(selector).get_by_text("Copied", exact=True).wait_for()
        click("Entries")
        p.locator("[name=q]").focus()
        p.keyboard.press("Control+v")
        assert p.locator("[name=q]").input_value() == " ".join(expected.split())
        p.keyboard.press("Enter")
        p.wait_for_url("**/?**q=**")
        p.locator(".result").first.click()
    # Start with a file, without filling in the sentence or opening details.
    click("New Entry")
    data = b"[network]\r\n" + b"; comment\r\n" * 40 + b"password=fictional\r\n"
    with p.expect_file_chooser() as chooser:
        button("Choose a file")
    chooser.value.set_files(upload("server.ini", data))
    p.locator("[name=Title]").wait_for()
    assert p.locator("[name=Title]").input_value() == "server.ini"
    warning = p.locator(".secret-warning")
    assert "Possible password on line 42" in warning.inner_text()
    assert "fictional" not in warning.inner_text()
    warning.locator("button").click()
    assert p.eval_on_selector(
        "[name=Contents]",
        'el=>document.activeElement===el && el.value.slice(el.selectionStart,el.selectionEnd)==="password=fictional" && el.scrollTop>0',
    )
    save()
    warning.locator("button").click()
    p.wait_for_selector('.preview.expanded [data-line="42"]:focus')
    assert "Possible password on line 42" in warning.inner_text()
    assert "fictional" not in warning.inner_text()
    with p.expect_download() as download:
        click("Download")
    assert download.value.path().read_bytes() == data

    click("New Entry")
    button("Write a file")
    fill("Contents", "setting=on\n" * 60)
    button("Save")
    p.get_by_text("Enter a file name.", exact=True).wait_for()
    fill("Name", "local.conf")
    click("More file details")
    for height in (440, 740):
        p.set_viewport_size({"width": 320, "height": height})
        for fraction in (0, 0.5, 1):
            p.evaluate(
                "f=>window.scrollTo(0,f*document.documentElement.scrollHeight)",
                fraction,
            )
            assert p.get_by_role("button", name="Save", exact=True).evaluate("""el=>{
                const r=el.getBoundingClientRect();
                return r.top>=0 && r.bottom<=innerHeight && r.height>=44 &&
                    document.elementFromPoint(r.x+r.width/2,r.y+r.height/2)===el;
            }""")
    save()
    assert p.locator("h1").inner_text() == "local.conf"

    click("New Entry")
    fill("Purpose", "check status")
    fill("Command", "first\nsecond\nlast")
    assert "Move the first 2 commands" in p.locator(".offer").inner_text()
    button("Split into steps")
    commands = p.locator(".steps [name=Command]")
    assert commands.evaluate_all("els=>els.map(e=>e.value)") == ["first", "second"]
    commands.first.clear()
    commands.first.fill("edited first")
    fill("Text", "Prepare")
    button("Move step 1 down")
    p.locator("#Command-entry").fill("edited last")
    shot("split-edited")
    save()
    assert p.locator("ol code").all_text_contents() == ["second", "edited first"]
    assert p.locator(".code code").inner_text() == "edited last"
    assert "Prepare" in p.locator("ol").inner_text()

    # A block saved before splitting must still be splittable on Edit.
    timer = """# Load the new timer
sudo systemctl daemon-reload
# Turn it on now and at every boot
sudo systemctl enable --now photos.timer
# Check the next run time
systemctl list-timers photos.timer"""
    click("New Entry")
    fill("Purpose", "configure the photo timer")
    fill("Command", timer)
    button("Keep together")
    save()
    click("Edit")
    button("Split into steps")
    button("Undo")
    assert p.locator("#Command-entry").input_value() == timer
    button("Split into steps")
    save()
    assert p.locator(".code code").inner_text() == "systemctl list-timers photos.timer"
    assert p.get_by_text("Check the next run time", exact=True).is_visible()
    click("Edit")
    steps = p.locator(".steps [name=Command]")
    assert steps.evaluate_all("els=>els.map(e=>e.value)") == timer.splitlines()[1:4:2]
    assert p.locator(".steps [name=Text]").evaluate_all("els=>els.map(e=>e.value)") == [
        "Load the new timer",
        "Turn it on now and at every boot",
    ]
    assert (
        p.locator("[name=CommandDescription]").input_value()
        == "Check the next run time"
    )
    assert p.locator("#Command-entry").input_value() == timer.splitlines()[-1]
    shot("timer-edit")
    steps.first.fill("changed first")
    steps.last.fill("changed second")
    fill("CommandDescription", "Check the schedule")
    p.locator("#Command-entry").fill("changed last")
    save()
    assert p.locator("ol code").all_text_contents() == [
        "changed first",
        "changed second",
    ]
    assert p.locator(".code code").inner_text() == "changed last"
    click("Entries")
    fill("q", "Check the schedule")
    p.locator("[name=q]").press("Enter")
    p.wait_for_url("**/?**q=Check+the+schedule*")
    p.locator(".result").first.wait_for()
    assert "Configure the photo timer" in p.locator(".result").first.inner_text()

    # Keyboard, undo, pasted commands, and an unsaved draft.
    click("New Entry")
    fill("Purpose", "inspect logs")
    p.locator("[name=Purpose]").press("Enter")
    assert p.evaluate("document.activeElement.name") == "Command"
    fill("Command", "$ first\n$ second")
    p.click('nav a[href="/scan"]')
    p.wait_for_selector("#newMachine")
    p.click(".bar .new")
    assert p.input_value("#Command-entry") == "$ first\n$ second"
    assert p.text_content('.line-map [data-line="2"]').strip() == "$ second"
    button("Remove the $")
    assert p.locator("[name=Command]").input_value() == "first\nsecond"
    button("Undo")
    assert p.locator("[name=Command]").input_value() == "$ first\n$ second"
    button("Remove the $")
    button("Split into steps")
    assert p.locator(".steps [name=Command]").input_value() == "first"
    assert p.locator("#Command-entry").input_value() == "second"
    button("Undo")
    button("Keep together")
    fill("Command", "echo hello")
    p.keyboard.press("Control+Enter")
    assert p.locator("[name=Title]").input_value() == "Inspect logs"
    fill("Title", "My log check")
    button("Change: Finish the sentence")
    fill("Purpose", "check logs")
    click("Next")
    assert p.locator("[name=Title]").input_value() == "My log check"
    button("Add details")
    button("Steps to do first")
    fill("Text", "first")
    p.keyboard.press("Enter")
    p.keyboard.type("second")
    button("Remove step 1")
    fill("Text", "updated second")
    button("Undo")
    assert p.locator("[name=Text]").evaluate_all("els=>els.map(x=>x.value)") == [
        "first",
        "updated second",
    ]
    p.keyboard.press("Control+Enter")
    p.wait_for_url("**/entry?**")
    assert "updated second" in p.locator("ol").inner_text()

    click("New Entry")
    fill("Purpose", "reach the router")
    click("No command, just a note")
    fill("Notes", "Use port 8443")
    p.keyboard.press("Enter")
    p.keyboard.type("on the home network")
    click("I have a command")
    assert (
        p.locator("[name=Command]").input_value()
        == "Use port 8443\non the home network"
    )
    click("No command, just a note")
    p.keyboard.press("Control+s")
    p.wait_for_url("**/entry?**")
    assert p.locator(".notes p").count() == 1 and not p.locator(".command").count()
    assert p.locator("h1").inner_text() == "Reach the router"

    click("New Entry")
    p.locator("[name=Purpose]").wait_for()
    p.evaluate("""() => {
      document.activeElement.blur();
      const clipboardData=new DataTransfer()
      clipboardData.setData("text/plain","echo test");
      document.body.dispatchEvent(new ClipboardEvent("paste",{clipboardData,bubbles:true}))
    }""")
    assert p.locator("[name=Command]").input_value() == "echo test"
    fill("Command", "")
    p.evaluate("""() => {
      const dataTransfer=new DataTransfer()
      dataTransfer.items.add(new File(["First\\nsecond"],"drop.txt"))
      document.body.dispatchEvent(new DragEvent("drop",{dataTransfer,bubbles:true}))
    }""")
    p.get_by_text("Added drop.txt.").wait_for()
    assert p.locator("[aria-current=step]").inner_text().startswith("1")
    click("Next")
    fill("Title", "Dropped file")
    save()
    assert p.locator(".preview").text_content() == "First\nsecond"

    # Prefer a full phrase above files, even with repeated hits in a script.
    csrf = p.locator("[name=csrf]").first.input_value()
    sample = dict(
        Title="Nightly photos sync",
        Type="General",
        Command="photos sync && photos sync",
        Files=[
            dict(Name="script", Contents="photos\n" * 65 + "<script>alert(1)</script>")
        ],
    )
    result = context.request.post(
        base + "/save", data=sample, headers={"X-CSRF-Token": csrf}
    )
    assert result.ok
    p.goto(base + "/entry?id=" + result.text() + "&q=photos+sync")
    assert p.locator(".command mark").count() == 2
    assert not p.locator(".preview mark").count()
    assert not p.locator(".preview.expanded").count()
    p.goto(base + "/entry?id=" + result.text() + "&q=photos")
    assert p.locator(".preview mark").count() == 65
    assert not p.locator(".preview.expanded").count()
    assert p.evaluate("scrollY") == 0
    assert not p.locator(".preview script").count()
    assert not p.locator("script[src='/editor.js']").count()
    for asset in ("next", "mono"):
        assert (
            context.request.get(base + "/" + asset + ".woff2").headers["content-type"]
            == "font/woff2"
        )

    # Reauthentication on ordinary form submissions must leave data intact.
    context.clear_cookies(name="session")
    with p.expect_response("**/archive?id=*") as response:
        button("Archive")
    assert response.value.status == 403
    p.get_by_text("Your session expired.", exact=False).wait_for()
    context.clear_cookies(name="visitor")
    fill("password", secret)
    with p.expect_response("**/login") as response:
        p.keyboard.press("Enter")
    assert response.value.status == 403
    fill("password", secret)
    p.keyboard.press("Enter")
    p.wait_for_url(base + "/")
    assert p.get_by_text("Nightly photos sync", exact=True).is_visible()
    # Several independent expansions must survive real navigation.
    csrf = p.locator("[name=csrf]").first.input_value()

    def seed(**entry):
        result = context.request.post(
            base + "/save",
            data={"Type": "General", **entry},
            headers={"X-CSRF-Token": csrf},
        )
        assert result.ok, result.text()
        return result.text()

    solo = seed(Title="One command", Command="date")
    note = seed(Title="A note", Notes="Only a note")
    file = seed(Title="A file", Files=[dict(Name="test.ini", Contents="abc")])
    for eid in (solo, note, file):
        p.goto(base + "/entry?id=" + eid)
        assert p.locator(".tick").count() == 0
        if eid == note:
            assert p.locator(".phase h2").inner_text() == "Remember"
    original = "echo  one\n  two"
    runbook = seed(
        Title="Run book",
        Purpose="prepare",
        CommandDescription="Run the command.",
        Command=original,
        Notes="read me",
        Files=[dict(Name="note.txt", Contents="sample")],
        Steps=[
            [dict(Text="First instruction"), dict(Command="true")],
            [dict(Text="Check the output")],
            [dict(Command="false")],
        ],
    )
    p.goto(base + "/entry?id=" + runbook)
    assert p.inner_text("#setup h2") == "Setup steps"
    assert not p.locator(".preview").is_visible()
    p.locator(".code summary").press("Enter")
    assert p.inner_text(".preview") == "sample"
    p.locator("#setup summary").press("Enter")
    p.locator("#setup .copy").click()
    p.wait_for_selector("#setup .tick[aria-pressed=true]")
    p.set_viewport_size({"width": 1024, "height": 800})
    p.wait_for_selector(".fold", state="detached")
    assert p.inner_text("#setup h2") == "First"
    assert p.locator(".preview").is_visible()
    p.set_viewport_size({"width": 320, "height": 568})
    p.wait_for_selector(".fold")
    assert p.locator("#setup .tick[aria-pressed=true]").count() == 1
    seed(Title="Run book draft", Steps=[[dict(Text="Prepare")], [], []], Command="echo")
    p.goto(base + "/?q=Run+book")
    assert (
        p.locator(".views [data-view=notebook]").get_attribute("aria-pressed") == "true"
    )
    assert (
        "2 setup steps"
        in p.locator(".reading").filter(has_text="2 setup steps").inner_text()
    )
    p.locator(".views [data-view=command]").click()
    assert p.get_by_role("link", name="1 setup step", exact=True).is_visible()
    p.get_by_role("link", name="2 setup steps", exact=True).click()
    p.wait_for_url("**#setup")
    assert p.locator("#setup h2").inner_text() == "First"
    assert p.locator(".phase h2").all_text_contents() == [
        "First",
        "Run",
        "Check",
        "Undo",
        "Notes",
        "Files",
    ]
    ticks = p.locator(".tick")
    assert ticks.count() == 4
    assert ticks.nth(2).evaluate(
        """el=>Math.abs(el.getBoundingClientRect().top + el.offsetHeight/2 -
        el.parentElement.querySelector('.plain').getBoundingClientRect().top - 14) < 3"""
    )
    ticks.first.press("Space")
    assert ticks.first.evaluate(
        "el=>el===document.activeElement && el.getAttribute('aria-pressed')==='true'"
    )
    assert p.locator(".progress span").inner_text() == "1 of 4 done"
    ticks.first.press("Enter")
    assert not p.locator(".progress").is_visible()
    copy = p.locator(".code.command .copy")
    for _ in range(2):
        copy.press("Enter")
        p.locator(".code.command").get_by_text("Copied").wait_for()
        assert ticks.nth(2).get_attribute("aria-pressed") == "true"
        p.evaluate(
            "()=>document.body.appendChild(document.createElement('textarea')).focus()"
        )
        p.keyboard.press("Control+v")
        assert p.locator("textarea").last.input_value() == original
    # A second write can finish after the user has moved to a paste target.
    p.evaluate("""() => {
        const clipboard = navigator.clipboard;
        Object.defineProperty(clipboard, 'writeText', { configurable:true,
            value: () => new Promise(resolve => {window.finishCopy = resolve}) });
    }""")
    copy.press("Enter")
    assert copy.get_attribute("aria-busy") == "true"
    assert copy.inner_text() == "Copy"
    p.locator("textarea").last.focus()
    p.evaluate("() => { delete navigator.clipboard.writeText; window.finishCopy() }")
    copy.get_by_text("Copied").wait_for()
    assert p.locator("textarea").last.evaluate("el=>el===document.activeElement")
    for action in p.locator(".divided .copy").all():
        action.press("Enter")
        action.get_by_text("Copied").wait_for()
    assert p.locator(".progress span").inner_text() == "1 of 4 done"
    button("Clear ticks")
    assert p.locator('.tick[aria-pressed="true"]').count() == 0
    ticks.last.click()
    p.reload()
    assert not p.locator(".progress").is_visible()
    p.evaluate(
        """()=>{Object.defineProperty(navigator,'clipboard',{value:undefined});document.execCommand=()=>false;}"""
    )
    copy.click()
    p.get_by_text("Copy failed.", exact=False).wait_for()
    assert ticks.nth(2).get_attribute("aria-pressed") == "false"

    tricky = 'a <b> " & / NAS'
    for server in [tricky, "b"]:
        for i in range(11):
            seed(Title=f"Group test {i}", Server=server, Command=f"echo {i}")
    for server in ["c", "d", "e", "f", "g", "h", "i"]:
        seed(Title="Group test", Server=server, Command="echo")
    p.set_viewport_size({"width": 390, "height": 750})
    p.goto(base + "/?q=Group+test")
    assert (
        p.locator(".search").evaluate(
            "el=>el.getBoundingClientRect().top-document.querySelector('.topbar').getBoundingClientRect().bottom"
        )
        == 9
    )
    assert p.locator(".pages a").first.evaluate(
        """el=>getComputedStyle(el).textDecorationLine==='none' &&
        getComputedStyle(el.querySelector('span')).textDecorationLine==='underline'"""
    )
    assert p.locator(".machine h2").first.inner_text() == tricky
    assert not p.locator(".machine h2 b").count()
    first = p.locator(".machine").first
    second = p.locator(".machine").nth(1)
    first.locator(".more").press("Enter")
    first.get_by_text("Show fewer").wait_for()
    assert first.locator(".result").nth(8).evaluate("el=>el===document.activeElement")
    assert (
        first.locator(".result")
        .nth(8)
        .evaluate(
            "el=>el.getBoundingClientRect().top>=0 && el.getBoundingClientRect().bottom<=innerHeight"
        )
    )
    second.locator(".more").click()
    second.get_by_text("Show fewer").wait_for()
    assert p.url.count("more=") == 2
    first.locator(".result").last.click()
    click("Edit")
    click("Cancel")
    p.locator(".back").click()
    first.locator(".result").nth(10).wait_for()
    assert first.locator(".result").count() == second.locator(".result").count() == 11
    first.locator(".result").last.click()
    p.wait_for_url("**/entry?**")
    p.go_back()
    first.locator(".result").nth(10).wait_for()
    assert first.locator(".result").count() == 11
    first.locator(".result").last.click()
    click("Edit")
    save()
    p.locator(".back").click()
    first.locator(".result").nth(10).wait_for()
    assert first.locator(".result").count() == second.locator(".result").count() == 11
    first.locator(".more").click()
    first.get_by_text("Show 3 more").wait_for()
    assert first.locator(".more").evaluate("el=>el===document.activeElement")
    assert second.locator(".result").count() == 11
    p.locator(".pages a").last.click()
    p.wait_for_selector('.machine h2:text-is("i")')
    assert p.locator(".machine h2").first.inner_text() == "i"
    p.locator(".pages a").first.click()
    p.locator(".machine").nth(7).wait_for()
    assert p.locator(".machine").count() == 8
    plain = context.new_page()
    plain.route("**/*.js", lambda r: r.abort())
    plain.goto(base + "/?q=Group+test")
    target = plain.locator(".more").first.get_attribute("href")
    plain.locator(".more").first.click()
    plain.wait_for_url(base + target)
    assert plain.locator(".machine").first.locator(".result").count() == 11
    plain.close()
    p.locator(".views [data-view=notebook]").click()
    shelf(p, base)
    phone(browser, base, context.storage_state(), shots)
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
        review(browser)
        print("Browser checks passed")
    finally:
        server.terminate()
        server.wait()
