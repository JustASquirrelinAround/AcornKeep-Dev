"""Exercise real touch breakpoints and the desktop review loop in a disposable notebook."""


def phone(browser, base, state, shots):
    errors = []
    mobile = browser.new_context(
        storage_state=state,
        is_mobile=True,
        has_touch=True,
        viewport=dict(width=390, height=844),
    )
    desktop = browser.new_context(
        storage_state=state, viewport=dict(width=1250, height=850)
    )
    p, pc = mobile.new_page(), desktop.new_page()
    for page in [p, pc]:
        page.set_default_timeout(10000)
        page.on("pageerror", lambda e: errors.append(str(e)))

    def shot(name, page=p):
        assert page.evaluate("document.documentElement.scrollWidth<=innerWidth"), name
        page.screenshot(path=shots / (name + ".png"))

    p.goto(base)
    token = p.locator(".account input[name=csrf]").input_value()

    def save(**fields):
        response = desktop.request.post(
            base + "/save",
            headers={"X-CSRF-Token": token},
            data={"Type": "General", **fields},
        )
        assert response.ok, response.text()
        return response.text()

    for i in range(6):
        save(Title="Check volume " + str(i), Command="df -h", Server="nas-7")
    router = save(Title="Check the router", Command="ip route", Server="router-7")
    record = dict(
        Title="Nightly photo sync",
        Server="nas-7",
        Purpose="Sync photos every night.",
        Command="systemctl list-timers photos.timer",
        Notes="Keep both drives.\r\nCheck the cables.",
        Files=[dict(Name="photos.timer", Contents="[Timer]\nOnCalendar=daily")],
        Steps=[
            [dict(Text="Reload the timer.", Command="sudo systemctl daemon-reload")],
            [],
            [],
        ],
    )
    eid = save(**record)
    p.evaluate('localStorage.setItem("ak-view-phone","command")')
    p.context.clear_cookies(name="akMachine")
    p.route("**/app.js", lambda r: r.abort(), times=1)
    p.goto(base)
    assert p.get_attribute("html", "data-view") == "notebook"
    p.reload()
    p.wait_for_selector(".reading")
    for w, h in [(320, 640), (844, 390), (390, 844)]:
        p.set_viewport_size(dict(width=w, height=h))
        assert (
            p.locator(
                ".bar nav:visible,.bar .new:visible,.views:visible,.change-drawing:visible"
            ).count()
            == 0
        )
        assert p.get_attribute("html", "data-view") == "notebook"
        shot("phone-list-" + str(w))
    p.click("#theme")
    shot("phone-list-other-theme")
    p.click("#theme")
    p.set_viewport_size(dict(width=320, height=480))
    p.evaluate("scrollTo(0,document.body.scrollHeight)")
    y = p.evaluate("scrollY")
    assert y > 0
    p.locator(".result").last.click()
    p.click(".back")
    p.wait_for_function("y=>scrollY===y", arg=y)
    p.set_viewport_size(dict(width=390, height=844))
    p.click(".shelf-menu")
    p.click("#switch-view")
    p.wait_for_selector(".listing .copy")
    p.click(".shelf-menu")
    p.click("#switch-view")
    p.locator(".result").first.click()
    p.wait_for_selector("#add-note")
    assert not p.locator(".end").is_visible()
    p.click("#setup summary")
    p.click("#setup .copy")
    p.wait_for_selector("#setup .tick[aria-pressed=true]")
    p.set_viewport_size(dict(width=844, height=390))
    assert p.locator("#setup details[open]").count() == 1
    p.set_viewport_size(dict(width=390, height=844))
    p.click(".code summary")
    with p.expect_download() as download:
        p.get_by_text("Download", exact=True).click()
    assert download.value.path().read_text() == record["Files"][0]["Contents"]
    p.evaluate("scrollTo(0,0)")
    shot("phone-entry")
    p.click("#theme")
    shot("phone-entry-other-theme")
    p.click("#theme")
    p.click("#add-note")
    p.fill("#note-body", "Keep this draft")
    p.once("dialog", lambda d: d.dismiss())
    p.go_back()
    assert p.input_value("#note-body") == "Keep this draft"
    p.once("dialog", lambda d: d.accept())
    p.keyboard.press("Escape")
    p.wait_for_selector("#note-dialog", state="hidden")
    p.click("#add-note")
    text = "The new drive takes 40 minutes to sync."
    p.fill("#note-body", text)
    shot("phone-add-note")
    save(
        **{
            **record,
            "ID": int(eid),
            "Version": 1,
            "Command": "systemctl status photos.timer",
        }
    )
    p.route("**/note?*", lambda r: r.abort(), times=1)
    p.click("#note-dialog .primary")
    p.wait_for_selector("#note-dialog [role=alert]:not(:empty)")
    assert p.input_value("#note-body") == text
    p.locator("#note-dialog .primary").evaluate("b=>{b.click();b.click()}")
    p.get_by_text("Note added", exact=True).wait_for()
    assert p.locator(".notes p").inner_text().count(text) == 1
    assert (
        p.locator(".code.command pre").text_content() == "systemctl status photos.timer"
    )
    assert p.locator("#setup .tick[aria-pressed=true]").count() == 1
    assert p.locator("#setup details[open]").count() == 1
    assert not p.locator(".pending").is_visible()
    p.click(".phone-actions a")
    p.wait_for_selector("#extras")
    assert not p.locator("#Command-entry").is_visible()
    shot("phone-edit")
    p.locator("button[aria-label^='Change:']").first.click()
    p.fill("#Command-entry", "systemctl is-active photos.timer")
    p.click(".actionBar .primary")
    p.wait_for_selector("#add-note")
    p.goto(base)
    p.locator(".slot").filter(has_text="router-7").click()
    p.locator(".result").filter(has_text="Check the router").click()
    p.wait_for_selector("#add-note")
    stale = mobile.new_page()
    stale.goto(base + "/edit?id=" + router)
    stale.locator("button[aria-label^='Change:']").first.click()
    stale.fill("#Command-entry", "ip addr")
    p.click("#add-note")
    p.fill("#note-body", "Replace cable")
    p.evaluate('document.querySelector(".account input[name=csrf]").value="expired"')
    p.click("#note-dialog .primary")
    p.get_by_text("Note added", exact=True).wait_for()
    assert p.locator(".notes p").inner_text() == "Replace cable"
    stale.click(".actionBar .primary")
    stale.get_by_text("This entry changed in another tab.", exact=False).wait_for()
    assert stale.input_value("#Command-entry") == "ip addr"
    stale.close()
    p.goto(base + "/entry?id=" + eid)
    pc.goto(base)
    pc.wait_for_selector(".review-line")
    assert "2 entries" in pc.inner_text(".review-line")
    shot("review-list", pc)
    pc.click(".review-line a")
    pc.wait_for_selector(".new-note")
    assert pc.locator(".new-note").count() == 2
    pc.locator(".result").filter(has_text="Check the router").click()
    pc.click("#reviewed")
    pc.wait_for_selector(".pending", state="detached")
    pc.click(".back")
    pc.wait_for_selector(".new-note")
    assert pc.locator(".result").count() == 1
    pc.click(".result")
    pc.wait_for_selector("#reviewed")
    shot("review-detail", pc)
    pc.click("#theme")
    shot("review-other-theme", pc)
    p.click("#add-note")
    p.fill("#note-body", "<b>Keep this literal</b>")
    p.click("#note-dialog .primary")
    p.get_by_text("Note added", exact=True).wait_for()
    pc.click("#reviewed")
    pc.wait_for_selector(".pending [role=alert]:not(:empty)")
    pc.reload()
    assert pc.locator(".pending b").count() == 0
    assert pc.locator(".pending p").count() == 2
    pc.click("#reviewed")
    pc.wait_for_selector(".pending", state="detached")
    assert text in pc.locator(".notes p").inner_text()
    pc.click(".back")
    pc.get_by_text("No notes to review.", exact=False).wait_for()
    p.goto(base + "/?q=minutes")
    p.wait_for_selector(".result")
    assert p.locator(".machine-heading").first.evaluate(
        "e=>e.getBoundingClientRect().top-e.closest('.machine').previousElementSibling.getBoundingClientRect().bottom>=14"
    )
    shot("phone-search")
    for path in ["/new", "/scan", "/duplicate?id=" + eid]:
        p.goto(base + path)
        p.wait_for_selector(".computer-message")
        assert not p.locator("#scan:visible,#editor:visible").count()
        shot("computer-only" + path.split("?")[0][1:])
        p.click(".computer-message a")
        p.wait_for_selector("#add-note" if "duplicate" in path else ".result")
    p.click(".back")
    p.click(".shelf-menu")
    p.click(".phone-menu a")
    p.wait_for_url("**archive=1")
    shot("phone-archive")
    p.click(".shelf-menu")
    p.click(".phone-menu a")
    p.wait_for_url(base + "/")
    p.set_viewport_size(dict(width=1024, height=768))
    p.goto(base + "/new")
    p.fill("#Command-entry", "keep my draft")
    p.set_viewport_size(dict(width=390, height=844))
    assert p.locator("#Command-entry").is_visible()
    assert p.input_value("#Command-entry") == "keep my draft"
    assert not errors, errors
    mobile.close()
    desktop.close()
    print("Phone checks passed")
