"""Shelf interactions on an authenticated, disposable notebook."""


def shelf(p, base):
    p.goto(base + "/?machine=all")
    p.goto(base)
    assert p.locator(".shelf-tools a[aria-current]").inner_text() == "All entries"
    p.click(".shelf-menu")
    p.click("#chooseMachine")
    p.fill("#machines input", "nas")
    p.locator(".directory a").filter(has=p.locator("span:text-is('nas')")).click()
    p.wait_for_selector(".slot[aria-current] .device")
    key = p.get_attribute(".slot[aria-current]", "data-key")
    p.goto(base)
    assert p.get_attribute(".slot[aria-current]", "data-key") == key
    p.press(".change-drawing", "Enter")
    start = p.get_attribute(".slot[aria-current] use", "href")
    p.press(".drawing input[name=drawing]:checked", "ArrowRight")
    assert p.get_attribute(".slot[aria-current] use", "href") != start
    p.press(".drawing .cancel", "Enter")
    assert p.get_attribute(".slot[aria-current] use", "href") == start
    p.press(".change-drawing", "Enter")
    p.press(".drawing [value=cream]", "Space")
    p.press(".drawing .primary", "Enter")
    p.wait_for_selector(".change-drawing:focus")
    assert p.get_attribute(".drawing", "data-drawing") == ""
    assert p.get_attribute(".drawing", "data-color") == "cream"
    p.press(".change-drawing", "Enter")
    p.press(".drawing .auto", "Enter")
    p.press(".drawing [value=cloud]", "Space")
    p.press(".drawing .primary", "Enter")
    p.wait_for_selector(".change-drawing:focus")
    assert p.get_attribute(".drawing", "data-color") == ""
    assert p.get_attribute(".drawing", "data-drawing") == "cloud"
    p.press(".change-drawing", "Enter")
    p.press(".drawing [value=cloud]", "Space")
    p.press(".drawing [value=cream]", "Space")
    p.press(".drawing .primary", "Enter")
    p.wait_for_selector(".change-drawing:focus")
    p.reload()
    assert (
        p.get_attribute(".slot[aria-current] .cream use", "href")
        == "/art.svg#machine-cloud"
    )
    p.fill("[name=q]", "group test")
    p.press("[name=q]", "Enter")
    p.wait_for_selector(".results-title")
    assert not p.locator(".slot[aria-current]").count()
    assert p.locator(".slot").count() == 9
    assert "Showing machines 1–8" in p.inner_text(".results-title")
    p.press(".arrows button:last-child", "Enter")
    p.wait_for_selector(".arrows button:first-child:enabled")
    p.press(".arrows button:first-child", "Enter")
    p.wait_for_selector(".arrows button:first-child:disabled")
    p.press(".skip", "Enter")
    assert p.locator(".machine h2").first.evaluate("e=>e===document.activeElement")
    p.locator(".slot").nth(1).click()
    assert p.locator(".machine h2").nth(1).evaluate("e=>e===document.activeElement")
    jumped = p.url
    p.go_back()
    assert "#" not in p.url
    p.go_forward()
    assert p.url == jumped
    p.locator(".slot").last.click()
    p.wait_for_selector(".machine h2:focus")
    assert "Showing machine 9" in p.inner_text(".results-title")
    p.get_by_text("Clear search", exact=True).click()
    p.wait_for_selector(".slot[aria-current]")
    assert p.get_attribute(".slot[aria-current]", "data-key") == key
    p.click(".new")
    p.fill("#Command-entry", "rsync " + "folder/ " * 22)
    p.press("#Command-entry", "Enter")
    p.fill("[name=Title]", "Shelf backup")
    p.get_by_text("Change picture", exact=True).click()
    assert "Automatic" in p.inner_text(".picture-preview")
    p.locator("label:has([value=shield])").click()
    assert "Selected" in p.inner_text(".picture-preview")
    p.get_by_text("Add details", exact=True).click()
    p.get_by_text("Where it runs", exact=True).click()
    p.fill("#Server-entry input[type=search]", "nas")
    p.locator('.machines label:text-is("nas")').click()
    p.locator(".actionBar .primary").click()
    p.wait_for_selector(".entry-heading [data-picture=shield]")
    p.click(".bar nav a[href='/']")
    p.wait_for_selector(".listing [data-picture=shield]")
    first = p.locator(".listing").first
    p.set_viewport_size({"width": 320, "height": 568})
    assert p.locator(".new").bounding_box()["y"] >= p.locator(".account").evaluate(
        "e=>e.getBoundingClientRect().bottom"
    )
    assert first.bounding_box()["y"] <= 390
    assert first.locator(".reading").is_visible()
    assert not first.locator(".copy").is_visible()
    p.locator(".views [data-view=command]").click()
    p.reload()
    assert first.locator(".copy").is_visible()
    assert not first.locator(".reading").is_visible()
    assert "Shelf backup" in first.locator(".copy").get_attribute("aria-label")
    first.locator(".wrap-command").click()
    assert first.locator(".mono").inner_text().count("folder/") == 22
    first.locator(".result").click()
    p.click(".entry-heading a")
    p.get_by_role("button", name="Change: Name it").click()
    p.get_by_text("Change picture", exact=True).click()
    p.get_by_text("Use automatic picture", exact=True).click()
    p.locator(".actionBar .primary").click()
    p.wait_for_selector(".entry-heading [data-picture=backup]")
    p.locator(".back").click()
    p.wait_for_selector(".listing [data-picture=backup]")
