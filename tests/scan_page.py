"""Authenticated generation and offline review with fictional data."""

import json
import re
import subprocess
from pathlib import Path


def scan_page(p, base):
    p.goto(base + "/scan")
    assert p.is_checked("#offline") and p.is_hidden("#httpWarning")
    p.click("#newMachine")
    p.fill("#newName", "Studio ' & < >")
    p.press("#newName", "Enter")
    for os, ext in [("Windows", "ps1"), ("macOS", "zsh"), ("Linux", "sh")]:
        p.select_option("#os", os)
        assert p.locator("#distro").is_visible() == (os == "Linux")
        p.click("#guideView")
        assert p.is_hidden("#code") and p.is_hidden("#wrap")
        assert {
            "Linux": "Systemd services",
            "Windows": "Scheduled tasks",
            "macOS": "Launch agents",
        }[os] in p.inner_text("#guide")
        assert "Nothing is uploaded" in p.inner_text("#guide")
        p.click("#sourceView")
        assert p.is_checked("#wrap")
        p.uncheck("#wrap")
        assert (
            p.eval_on_selector("#code", "el=>getComputedStyle(el).whiteSpace") == "pre"
        )
        with p.expect_download() as link:
            p.click("#downloadScript")
        file = link.value
        assert file.suggested_filename.endswith("." + ext)
        script = file.path().read_text()
        assert script == p.text_content("#code")
        assert "Save scan.json here?" not in script
        assert "Show the exact JSON" not in script
        assert ("$manual = $false" if os == "Windows" else "manual = False") in script
        assert "Bearer" not in script and "/scan/receive" not in script
        if os != "Windows":
            subprocess.run(["sh", "-n"], input=script, text=True, check=True)
            code = script.split("<<'ACORNKEEP_PY'\n")[1].split("\nACORNKEEP_PY")[0]
            compile(code, "scan.py", "exec")
        p.check("#wrap")
        p.click("#guideView")
        p.check("#direct")
        assert base in p.inner_text("#guide") and "HTTP is unencrypted" in p.inner_text(
            "#guide"
        )
        p.click("#sourceView")
        assert p.is_visible("#httpWarning") and p.is_enabled("#next")
        generated = p.text_content("#code")
        assert "HTTP is unencrypted" in generated and "https://" not in generated
        assert (
            "http://" + base.split("://")[1] in generated
            if os == "Windows"
            else "http.client.HTTPConnection(" in generated
        )

        assert p.is_enabled("#next")
        p.check("#offline")
        assert p.is_hidden("#httpWarning")
    p.check("#direct")

    p.click("#next")
    p.wait_for_selector("#cancelLink")
    live = p.text_content("#code")
    p.click('nav a[href="/"]')
    p.fill("[name=q]", "retained")
    p.click('nav a[href*="archive"]')
    p.wait_for_selector('main[data-archive="true"]')
    p.click('nav a[href="/scan"]')
    assert p.text_content("#code") == live
    p.click("#cancelLink")
    p.click("#next")
    p.wait_for_selector("#cancelLink")
    key = re.search(r"Bearer ([a-f0-9]{48})", p.text_content("#code"))[1]
    p.click('nav a[href="/"]')
    p.focus("[name=q]")
    result = p.context.request.post(
        base + "/scan/receive",
        headers={"Authorization": "Bearer " + key},
        data=json.loads(Path("docs/import/example.json").read_text()),
    )
    assert result.status == 201
    p.wait_for_selector("#scanReady")
    assert p.input_value("[name=q]") == "retained"
    p.click("#scanReady")
    p.wait_for_selector("#results")
    assert p.is_hidden("#scanReady")
    p.click("#done")
    assert p.is_enabled("#next")
    p.check("#offline")
    p.click(".scan-options summary")
    p.check("#manual")
    assert "manual = True" in p.text_content("#code")
    p.click("#guideView")
    assert "choose files by number" in p.inner_text("#guide")
    p.uncheck("#manual")
    p.select_option("#distro", "Alpine Linux")
    assert 'package_tool = "apk"' in p.text_content("#code")
    p.uncheck("#cron")
    p.uncheck("#jobs")
    assert p.is_disabled("#linked")
    p.uncheck("#local")
    assert p.is_disabled("#next")
    p.check("#local")
    p.click("#expand")
    assert "Other local scripts" in p.inner_text("#full #guide")
    assert "OpenRC" not in p.inner_text("#guide")
    p.click("#sourceView")
    p.select_option("#jump", label="Results")
    p.click("#full button")
    p.click("#next")
    p.wait_for_selector("#waiting")

    def load(raw):
        p.set_input_files(
            "#reportFile",
            {"name": "scan.json", "mimeType": "application/json", "buffer": raw},
        )

    load(b"{}")
    p.wait_for_selector("#scanError:not(:empty)")
    doc = json.loads(Path("docs/import/example.json").read_text())
    doc["files"][0]["contents"] = "<script>error()</script>\r\n"
    group = doc["suggestions"][0]
    group["files"].append("missing")
    load(json.dumps(doc).encode())
    p.wait_for_selector("#scanError:not(:empty)")
    assert p.is_hidden("#results")
    group["files"].pop()
    doc["suggestions"][1]["files"].append("photos")
    load(json.dumps(doc).encode())
    p.wait_for_selector("#results")
    rows = p.locator("#items .suggestion")
    assert rows.count() == 5
    flagged = rows.nth(2)
    assert "Check for secrets" in flagged.inner_text()
    flagged.locator("button").click()
    assert "API_TOKEN" in p.text_content('#inspect [data-line="5"]')
    warning = p.inner_text("#inspect .secret-warning")
    assert "Possible token on line 5" in warning and "EXAMPLE_ONLY" not in warning
    assert p.is_disabled("#import")
    flagged.locator("input").check()
    p.click("#import")
    assert warning in p.inner_text("#selection")
    assert "EXAMPLE_ONLY" not in p.inner_text("#selection")
    p.click("#selection .warning-link")
    p.wait_for_selector('#inspect [data-line="5"]:focus')
    assert flagged.locator("input").is_checked()
    p.click("#inspect .warning-link")
    assert p.is_visible('#inspect details[open] [data-line="5"]:focus')
    flagged.locator("input").uncheck()
    rows.first.locator("button").click()
    assert p.is_disabled("#import")
    assert p.locator("#inspect pre").count() == 3
    assert "Shared by 2" in p.inner_text("#inspect")
    assert p.locator("#inspect pre").first.text_content() == doc["files"][0]["contents"]
    assert not p.locator("#results script").count()
    p.fill("#entryTitle", "My backup")
    p.fill("#purpose", "Photo archive")
    rows.nth(1).locator("button").click()
    assert p.locator("#inspect pre").last.text_content() == doc["files"][2]["contents"]
    assert p.is_disabled("#import")
    rows.first.locator("button").click()
    assert p.input_value("#purpose") == "Photo archive"
    rows.first.locator("input").check()
    p.click('nav a[href="/"]')
    assert p.input_value("[name=q]") == "retained"
    p.click('nav a[href="/scan"]')
    assert p.input_value("#purpose") == "Photo archive"
    assert rows.first.locator("input").is_checked()
    p.click("#import")
    assert "My backup" in p.inner_text("#selection")
    p.press("#saveBatch", "Escape")
    p.click("#import")
    # Keep the shared browser fixture empty. Transaction tests cover persistence.
    p.route("**/scan/import", lambda route: route.fulfill(status=200, body="[99]"))
    with p.expect_request("**/scan/import") as pending:
        p.click("#saveBatch")
    p.wait_for_selector("#success")
    p.unroute("**/scan/import")
    payload = pending.value.post_data_json
    assert payload["Purposes"] == ["Photo archive"]
    assert payload["Report"]["suggestions"] == [dict(group, title="My backup")]
    assert payload["Report"]["files"] == doc["files"][:3]
    p.goto(base + "/scan")
    p.route(
        "**/scan/review",
        lambda route: route.fulfill(
            json={
                "Ticket": "fixture",
                "Machines": [
                    {"ID": 1, "Name": "Desk", "Hostname": "nas-01"},
                    {"ID": 2, "Name": "Office", "Hostname": "nas-01"},
                ],
            }
        ),
    )
    doc["suggestions"] = []
    load(json.dumps(doc).encode())
    p.wait_for_selector("#results")
    assert rows.count() == len(doc["files"])
    p.check("#selectAll")
    assert p.is_disabled("#import")
    p.click("#destination")
    p.fill("#findMachine", "off")
    p.press("#findMachine", "Enter")
    assert p.is_hidden("#picker") and p.inner_text("#destination") == "Office"
    p.wait_for_selector("#import:enabled")
    p.unroute("**/scan/review")
    p.click("#createMachine")
    p.fill("#newName", "Kitchen")
    p.press("#newName", "Enter")
    p.wait_for_selector('#destination:text("Kitchen")')
    p.once("dialog", lambda d: d.accept())
    p.click("#done")
    p.wait_for_selector("#setup")
    p.goto(base + "/")
