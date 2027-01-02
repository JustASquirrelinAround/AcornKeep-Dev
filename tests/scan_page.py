"""Authenticated generation and offline review with fictional data."""

import json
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
        with p.expect_download() as link:
            p.click("#downloadScript")
        file = link.value
        assert file.suggested_filename.endswith("." + ext)
        script = file.path().read_text()
        assert script == p.text_content("#code")
        assert "Bearer" not in script and "/scan/receive" not in script
        if os != "Windows":
            subprocess.run(["sh", "-n"], input=script, text=True, check=True)
            code = script.split("<<'ACORNKEEP_PY'\n")[1].split("\nACORNKEEP_PY")[0]
            compile(code, "scan.py", "exec")
        p.check("#direct")
        assert p.is_visible("#httpWarning") and p.is_disabled("#next")
        generated = p.text_content("#code")
        assert "HTTP is unencrypted" in generated and "https://" not in generated
        assert (
            "http://" + base.split("://")[1] in generated
            if os == "Windows"
            else "http.client.HTTPConnection(" in generated
        )
        p.check("#allowHTTP")
        assert p.is_enabled("#next")
        p.check("#offline")
        assert not p.is_checked("#allowHTTP")
    p.check("#direct")
    p.check("#allowHTTP")
    p.click("#next")
    p.click("#cancelLink")
    assert not p.is_checked("#allowHTTP") and p.is_disabled("#next")
    p.check("#offline")
    p.select_option("#distro", "Alpine Linux")
    assert 'package_tool = "apk"' in p.text_content("#code")
    p.uncheck("#cron")
    p.uncheck("#jobs")
    assert p.is_disabled("#linked")
    p.uncheck("#local")
    assert p.is_disabled("#next")
    p.check("#local")
    p.click("#expand")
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
    load(json.dumps(doc).encode())
    p.wait_for_selector("#results")
    assert p.locator("#items pre").first.text_content() == doc["files"][0]["contents"]
    assert not p.locator("#items script").count()
    p.click("#done")
    p.goto(base + "/")
