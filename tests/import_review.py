"""Exercise the offline Milestone 2A mockup with fictional data only."""

import copy
import json
import os
import shutil
from pathlib import Path
from playwright.sync_api import sync_playwright

ROOT = Path(__file__).resolve().parents[1]
DOC = ROOT / "docs/import"
SCAN = json.loads((DOC / "example.json").read_text())
HTML = (DOC / "review.html").read_text()
OUT = os.getenv("IMPORT_SCREENSHOTS")


def review(browser):
    p = browser.new_page()
    p.set_default_timeout(5000)
    errors = []
    p.on("pageerror", lambda e: errors.append(str(e)))
    # Serve only this page and its locally bundled styles and fonts.
    assets = {
        "/web/" + f: ROOT / "web" / f for f in ("app.css", "next.woff2", "mono.woff2")
    }
    assets.update({"/" + f.name: f for f in list(assets.values())})

    def route(r):
        path = r.request.url.removeprefix("http://review.test")
        if path == "/docs/import/review.html":
            r.fulfill(body=html, content_type="text/html; charset=utf-8")
        elif path in assets:
            r.fulfill(path=assets[path])
        else:
            r.abort()

    p.route("**/*", route)

    def load(data=SCAN):
        nonlocal html
        a = HTML.index(">", HTML.index('<script id="fixture"')) + 1
        b = HTML.index("</script>", a)
        assert json.loads(HTML[a:b]) == SCAN
        html = HTML[:a] + json.dumps(data).replace("<", r"\u003c") + HTML[b:]
        p.goto("http://review.test/docs/import/review.html")
        p.evaluate("document.fonts.ready")
        assert not errors, errors

    def fit():
        assert p.evaluate("document.documentElement.scrollWidth<=innerWidth")
        assert "undefined" not in p.inner_text("body")
        assert not errors, errors

    def shot(name):
        fit()
        if OUT and w in (1280, 390):
            p.mouse.move(0, 0)
            p.screenshot(path=Path(OUT) / f"{w}-{theme}-{name}.png")

    def in_view(selector):
        assert p.locator(selector).evaluate("""e=>{
        const r=e.getBoundingClientRect();
        return r.top>=0 && r.bottom<=document.querySelector('footer').getBoundingClientRect().top
        }"""), selector

    html = HTML
    buttons = p.locator(".inspect")
    large = copy.deepcopy(SCAN)
    while len(large["suggestions"]) < 60:
        i = len(large["suggestions"]) + 1
        large["files"].append(
            dict(
                SCAN["files"][0], id=f"f{i}", path=f"/etc/systemd/system/job-{i}.timer"
            )
        )
        large["suggestions"].append(
            dict(title=f"Backup job {i}", type="Scheduled job", files=[f"f{i}"])
        )
    for w in [1280, 820, 390, 320]:
        p.set_viewport_size(dict(width=w, height=844))
        for theme in ["light", "dark"]:
            p.emulate_media(color_scheme=theme)
            load()
            assert p.is_disabled("#go")
            shot("start")
            before = p.locator(".grid").bounding_box()["y"]
            p.click("#machine")
            assert p.locator("#choices button").count() >= 12
            shot("picker")
            p.fill("#find", "office")
            p.press("#find", "Enter")
            assert "Scanned from nas-01." in p.inner_text("#machine-msg")
            assert "May already" in buttons.nth(1).inner_text()
            buttons.nth(1).click()
            assert "(archived)" in p.inner_text("#alerts")
            p.click("#new")
            p.fill("#name", " NAS-01 ")
            p.press("#name", "Enter")
            assert "already in use" in p.inner_text("#machine-error")
            p.fill("#name", "studio-nas")
            shot("new")
            p.press("#name", "Enter")
            assert "New machine." in p.inner_text("#machine-msg")
            assert "May already" not in p.inner_text("#rows")
            assert before == p.locator(".grid").bounding_box()["y"]
            load()
            buttons.nth(2).click()
            assert "/opt/calendar/sync was left out. Not a text file." in p.inner_text(
                "#alerts"
            )
            assert p.is_visible(".flag")
            shot("warning")
            p.click("#all")
            p.click("#go")
            assert "already has" in p.inner_text("#summary")
            assert "5 entries" in p.inner_text("#question")
            shot("confirmation")
            p.keyboard.press("Escape")
            p.click("#skips summary")
            p.locator("#skips").evaluate("e=>e.scrollIntoView({block:'start'})")
            assert "7 skipped, 6 need attention" in p.inner_text("#skips")
            assert p.locator("#skips p small").count() == 7
            shot("skipped")
            load(large)
            row = buttons.nth(57)
            row.press("Enter")
            in_view("#title")
            if w > 810:
                assert p.is_visible("#title:focus")
                p.keyboard.press("Tab")
                p.keyboard.press("Enter")
                assert row.evaluate("e=>e===document.activeElement")
            shot("long-list")
            p.click("#all")
            p.click("#go")
            assert p.locator("#summary").evaluate("e=>e.scrollHeight>e.clientHeight")
            assert p.locator("#confirm").evaluate(
                "e=>e.getBoundingClientRect().bottom<=innerHeight"
            )
            p.keyboard.press("Escape")
    load()
    assert "Matches a machine" in p.inner_text("#machine-msg")
    p.click("#cancel")
    assert not p.is_visible("dialog")
    buttons.nth(4).click()
    assert "Owner and permissions unknown" in p.inner_text("#files")
    buttons.first.click()
    assert p.locator("pre").first.text_content() == SCAN["files"][0]["contents"]
    p.get_by_text("Show all", exact=True).first.click()
    p.get_by_text("Show less", exact=True).first.click()
    p.fill("#edit-title", "Photos")
    p.fill("textarea", "A purpose")
    assert p.is_disabled("#go")
    p.locator(".row input").first.check()
    buttons.nth(1).click()
    p.fill("#edit-title", " ")
    p.click("#go")
    assert "Photos" in p.inner_text("#summary")
    p.click("#back")
    p.locator(".row input").nth(1).check()
    p.click("#go")
    assert (
        p.is_visible("#edit-title:focus")
        and p.inner_text("#title-error") == "Enter a title."
    )
    buttons.first.click()
    assert (
        p.input_value("#edit-title") == "Photos"
        and p.input_value("textarea") == "A purpose"
    )
    p.click("#cancel")
    p.click("#confirm")
    assert "Nightly photo backup" in buttons.first.inner_text()
    for host, msg in [("mirror", "More than one"), ("new-host", "New machine.")]:
        load(dict(SCAN, machine=dict(SCAN["machine"], hostname=host)))
        p.click("#all")
        assert msg in p.inner_text("#machine-msg")
        assert p.is_disabled("#go") == (host == "mirror")
    p.click("#new")
    long_name = "server-" + "x" * 200
    p.fill("#name", long_name)
    p.press("#name", "Enter")
    fit()
    p.click("#go")
    assert long_name in p.inner_text("#summary")
    fit()
    p.keyboard.press("Escape")
    load(dict(SCAN, files=[], suggestions=[]))
    assert p.is_visible("#empty") and p.is_disabled("#go") and p.is_visible("#skips p")
    assert not p.is_visible("#pane") and not p.is_visible("#all")
    strange = copy.deepcopy(SCAN)
    value = "<b>markup</b>" + "x" * 250
    strange["suggestions"][0]["title"] = value
    strange["files"][0]["path"] = "/" + value
    strange["issues"] = []
    for w in (320, 1280):
        p.set_viewport_size(dict(width=w, height=844))
        load(strange)
        if w == 320:
            buttons.first.click()
        assert not p.is_visible("#skips") and not p.locator("b").count()
        assert value in p.inner_text("#files")
        fit()
    p.close()
    print("Import review checks passed")


if __name__ == "__main__":
    with sync_playwright() as pw:
        browser = pw.chromium.launch(
            executable_path=(
                None
                if Path(pw.chromium.executable_path).is_file()
                else shutil.which("chromium")
            )
        )
        review(browser)
        browser.close()
