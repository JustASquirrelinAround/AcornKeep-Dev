const one = (selector, parent = document) => parent.querySelector(selector);
const all = (selector, parent = document) => [
  ...parent.querySelectorAll(selector),
];
const root = document.documentElement;
function themeLabel() {
  one("#theme span").textContent =
    root.dataset.theme === "dark" ? "Light mode" : "Dark mode";
}
themeLabel();
one("#theme").onclick = () => {
  root.dataset.theme = root.dataset.theme === "dark" ? "light" : "dark";
  themeLabel();
  try {
    localStorage.theme = root.dataset.theme;
  } catch {}
};

function legacyCopy(text) {
  const box = document.createElement("textarea");
  box.className = "clipboard";
  box.value = text;
  (document.querySelector("dialog[open]") || document.body).append(box);
  box.focus();
  box.select();
  try {
    return document.execCommand("copy");
  } finally {
    box.remove();
  }
}
function bindCopy(parent) {
  for (const button of all(".copy", parent)) {
    const label = one("span", button);
    let reset;
    button.onclick = async () => {
      if (button.hasAttribute("aria-busy")) return;
      button.setAttribute("aria-busy", "true");
      clearTimeout(reset);
      label.textContent = "Copy";
      const text = JSON.parse(button.dataset.copy);
      let ok = false;
      try {
        await navigator.clipboard.writeText(text);
        ok = true;
      } catch {
        try {
          const previous = document.activeElement;
          try {
            ok = legacyCopy(text);
          } finally {
            previous?.focus({ preventScroll: true });
          }
        } catch {}
      }
      if (ok) {
        const tick = button.closest(".workstep")?.querySelector(".tick");
        if (tick && tick.isConnected) setTick(tick, true);
      }
      button.removeAttribute("aria-busy");
      label.textContent = ok
        ? "Copied"
        : "Copy failed. Select the text and copy it.";
      reset = setTimeout(() => (label.textContent = "Copy"), 2500);
    };
  }
}
// Use text nodes so even a match containing markup remains inert.
function highlight(query, parent = document) {
  const words = query
    .trim()
    .split(/\s+/)
    .map((word) => word.replace(/[.*+?^${}()|[\]\\]/g, "\\$&"));
  const phrase = new RegExp(words.join("\\s+"), "iu");
  const anyWord = new RegExp(words.join("|"), "iu");
  const fields = all(
    "main h1, .meta, .plain, pre code:not(:has([data-line])), pre code [data-line], .code strong, .file-meta span, .machine h2, .result small, .result strong",
    parent,
  );
  const exact =
    !one(".machine") && fields.some((el) => phrase.test(el.textContent));
  const pattern = new RegExp((exact ? phrase : anyWord).source, "giu");
  let firstFile,
    above = false;
  for (const el of fields) {
    const text = el.textContent;
    const fragment = document.createDocumentFragment();
    let offset = 0;
    for (const match of text.matchAll(pattern)) {
      const mark = document.createElement("mark");
      mark.textContent = match[0];
      fragment.append(text.slice(offset, match.index), mark);
      offset = match.index + match[0].length;
      const file = el.closest(".code:has(.preview)");
      if (!file) above = true;
      else firstFile ??= { file, mark };
    }
    if (offset) el.replaceChildren(fragment, text.slice(offset));
  }
  for (const extra of all(".overflow", parent)) {
    const preview = extra.previousElementSibling;
    const summary = one(".reading small", extra.parentElement);
    const measure = () => {
      const active = root.dataset.view === "notebook" ? summary : preview;
      const bottom = active?.getBoundingClientRect().bottom;
      const marks = active ? all("mark", active) : [];
      extra.hidden =
        marks.length > 0 &&
        marks.every(
          (mark) => mark.getBoundingClientRect().bottom <= bottom + 1,
        );
    };
    const observer = new ResizeObserver(measure);
    observer.observe(preview);
    if (summary) observer.observe(summary);
    measure();
  }
  if (!above && firstFile) {
    const toggle = one(".expand", firstFile.file);
    if (!toggle.hidden) toggle.click();
    firstFile.mark.scrollIntoView({ block: "center" });
  }
}
// Each disclosure is also an ordinary link. Keep the other groups' URLs
// in sync without replacing their controls or moving their focus.
let loading = false;
document.addEventListener("click", async (event) => {
  const link = event.target.closest("a.more");
  if (
    !link ||
    event.button ||
    event.metaKey ||
    event.ctrlKey ||
    event.shiftKey ||
    event.altKey
  )
    return;
  event.preventDefault();
  if (loading) return;
  loading = true;
  try {
    const group = link.closest(".machine");
    const count = all(".result", group).length;
    const response = await fetch(link.href);
    if (!response.ok || response.redirected) throw Error();
    const doc = new DOMParser().parseFromString(
      await response.text(),
      "text/html",
    );
    if (!group.isConnected) return;
    const replacement = doc.getElementById(group.id);
    if (!replacement) throw Error();
    for (const other of all(".machine")) {
      if (other === group) continue;
      const fresh = doc.getElementById(other.id);
      if (!fresh) throw Error();
      const links = all("a", other);
      const updated = all("a", fresh);
      if (links.length !== updated.length) throw Error();
      for (const [i, a] of links.entries()) {
        if (
          a.matches(".result") &&
          new URL(a.href).searchParams.get("id") !==
            new URL(updated[i].href).searchParams.get("id")
        )
          throw Error();
        a.href = updated[i].href;
      }
    }
    history.replaceState(null, "", link.href);
    current.url = link.href;
    group.replaceWith(replacement);
    syncView(replacement);
    bindCopy(replacement);
    wrapCommands(replacement);
    const query = new URL(link.href).searchParams.get("q");
    if (query?.trim()) highlight(query, replacement);
    const first = all(".result", replacement)[count];
    if (first) {
      first.focus({ preventScroll: true });
      first.scrollIntoView({ block: "nearest" });
    } else {
      one(".more", replacement)?.focus({ preventScroll: true });
      replacement.scrollIntoView({ block: "nearest" });
    }
  } catch {
    if (link.isConnected) location.assign(link.href);
  } finally {
    loading = false;
  }
});

// Page-local progress only. A copy is never evidence that a command ran.
function setTick(button, pressed) {
  const steps = all(".guide .workstep");
  const progress = one(".progress");
  button.setAttribute("aria-pressed", String(pressed));
  const count = all('.tick[aria-pressed="true"]').length;
  progress.hidden = count === 0;
  one("span", progress).textContent = count + " of " + steps.length + " done";
}
function setupShelf(pane) {
  const stand = one(".stand", pane);
  if (!stand) return;
  const menu = one(".shelf-menu", pane);
  if (menu)
    menu.onclick = () =>
      menu.setAttribute(
        "aria-expanded",
        String(menu.getAttribute("aria-expanded") !== "true"),
      );
  const selected = one("[aria-current]", stand);
  const arrows = one(".arrows", pane);
  const [left, right] = all("button", arrows);
  const update = () => {
    const max = stand.scrollWidth - stand.clientWidth;
    arrows.hidden = max <= 1;
    left.disabled = stand.scrollLeft < 1;
    right.disabled = stand.scrollLeft >= max - 1;
  };
  function slide(direction) {
    const distance = Math.max(
      1,
      stand.clientWidth - stand.firstElementChild.offsetWidth,
    );
    stand.scrollBy({
      left: direction * distance,
      behavior: matchMedia("(prefers-reduced-motion: reduce)").matches
        ? "instant"
        : "smooth",
    });
  }
  left.onclick = () => slide(-1);
  right.onclick = () => slide(1);
  stand.addEventListener("scroll", update, { passive: true });
  new ResizeObserver(update).observe(stand);
  update();
  const directory = one("#machines", pane);
  const filter = one("input", directory);
  one("#chooseMachine", pane).onclick = () => {
    filter.value = "";
    filter.oninput();
    directory.showModal();
  };
  filter.oninput = () => {
    const query = filter.value.trim().toLowerCase();
    for (const link of all(".directory a", directory))
      link.hidden = !one("span", link)
        .textContent.toLowerCase()
        .includes(query);
    one("p", directory).hidden = !!one(".directory a:not([hidden])", directory);
  };
  filter.onkeydown = (e) => {
    if (e.key === "Enter") {
      e.preventDefault();
      one(".directory a:not([hidden])", directory)?.click();
    }
  };
  for (const a of all("#machines a,.slot", pane)) {
    a.onclick = (e) => {
      if (e.ctrlKey || e.metaKey || e.shiftKey) return;
      directory.close();
      const target = a.hash && document.getElementById(a.hash.slice(1));
      if (target) {
        e.preventDefault();
        const url = new URL(location.href);
        url.hash = a.hash;
        if (url.href !== location.href) {
          history.replaceState(
            { scroll: scrollY, shelf: stand.scrollLeft },
            "",
            location.href,
          );
          history.pushState(null, "", url);
          pane.url = url.href;
        }
        focusGroup(target);
      }
    };
  }
  const device = selected?.querySelector(".device");
  if (!device) return;
  function paint(form) {
    const choice = form.elements.drawing.value;
    const sample = one("input:checked + svg", form);
    for (const attr of ["width", "height"])
      device.setAttribute(attr, sample.getAttribute(attr));
    one("use", device).setAttribute("href", "/art.svg#machine-" + choice);
    for (const svg of [device, ...all("svg", form)])
      svg.setAttribute("class", "art device " + form.elements.color.value);
  }
  pane.addEventListener("click", (event) => {
    const btn = event.target.closest("button");
    if (!btn) return;
    const form = one(".drawing", pane);
    if (!form) return;
    const trigger = one(".change-drawing", pane);
    if (btn === trigger || btn.matches(".cancel")) {
      form.hidden = !form.hidden;
      trigger.setAttribute("aria-expanded", String(!form.hidden));
      if (form.hidden) {
        form.reset();
        paint(form);
        form.removeAttribute("data-auto");
        trigger.focus();
      } else one("input:checked", form).focus();
    }
    if (btn.matches(".auto")) {
      form.elements.drawing.value = btn.dataset.guess;
      form.elements.color.value = "brown";
      form.dataset.auto = "true";
      paint(form);
    }
  });
  pane.addEventListener("change", (e) => {
    const form = e.target.closest(".drawing");
    if (!form) return;
    if (e.target.name === "drawing") form.removeAttribute("data-auto");
    paint(form);
  });
  pane.addEventListener("submit", async (e) => {
    const form = e.target;
    if (!form.matches(".drawing")) return;
    e.preventDefault();
    const data = new FormData(form);
    if (form.dataset.auto) data.set("drawing", "");
    const submit = one(".primary", form);
    submit.disabled = true;
    try {
      const response = await fetch(form.action, {
        method: "POST",
        body: new URLSearchParams(data),
      });
      if (!response.ok || !response.url.includes("machine=")) throw Error();
      if (!pane.isConnected) {
        invalidateLists();
        return;
      }
      invalidateLists();
      await visit(new URL(location.href), false, true);
      one(".change-drawing")?.focus();
    } catch {
      one("[role=alert]", form).textContent =
        "Could not save the drawing. Try again.";
    } finally {
      submit.disabled = false;
    }
  });
}
function focusGroup(group) {
  one("h2", group).focus({ preventScroll: true });
  group.scrollIntoView();
}
function positionShelf() {
  const band = one(".band[data-selected]");
  if (!band) return;
  const selected =
    one(".slot[aria-current]", band) ||
    one('.slot[data-key="' + (one(".machine")?.id.slice(8) || "") + '"]', band);
  if (selected) {
    const stand = selected.parentElement;
    stand.scrollLeft =
      selected.offsetLeft - (stand.clientWidth - selected.offsetWidth) / 2;
  }
  if (
    current.dataset.archive === "false" &&
    band.dataset.selected &&
    !one("[name=q]", band).defaultValue
  ) {
    document.cookie =
      "akMachine=" +
      band.dataset.selected +
      "; Max-Age=31536000; Path=/; SameSite=Strict";
  }
}
function wrapCommands(parent) {
  for (const preview of all(".listing .mono", parent)) {
    const button = preview.closest(".listing").querySelector(".wrap-command");
    if (!button) continue;
    const fit = () => {
      button.hidden =
        !preview.classList.contains("unfolded") &&
        preview.scrollHeight <= preview.clientHeight + 1;
    };
    new ResizeObserver(fit).observe(preview);
    button.onclick = () => {
      const open = preview.classList.toggle("unfolded");
      button.textContent = open ? "Show less" : "Show full command";
      button.setAttribute("aria-expanded", String(open));
    };
    fit();
  }
}
// Keep separate preferences so using a phone-sized window does not change the desktop.
const phone = matchMedia("(max-width: 720px)");
const choices = {};
function viewKey() {
  return phone.matches ? "phone" : "desktop";
}
function syncView(pane) {
  const key = viewKey();
  let view = choices[key];
  if (!view)
    try {
      view = localStorage.getItem("ak-view-" + key);
    } catch {}
  if (view !== "notebook" && view !== "command")
    view = phone.matches ? "notebook" : "command";
  root.dataset.view = view;
  for (const button of all(".views button", pane)) {
    button.setAttribute("aria-pressed", String(button.dataset.view === view));
    button.onclick = () => {
      choices[viewKey()] = button.dataset.view;
      try {
        localStorage.setItem("ak-view-" + viewKey(), button.dataset.view);
      } catch {}
      syncView(current);
    };
  }
}
phone.addEventListener("change", () => {
  syncView(current);
  foldDetails(current);
});

// Preserve the original controls and copy handlers. Search matches and
// sensitive lines must remain visible even when the reader prefers summaries.
function foldDetails(pane) {
  if (pane.dataset.mode !== "detail") return;
  const reading = root.dataset.view === "notebook";
  for (const title of all("h2[data-reading]", pane)) {
    title.original ??= title.textContent;
    title.textContent = reading ? title.dataset.reading : title.original;
  }
  const fold =
    reading && !new URL(pane.url || location.href).searchParams.get("q");
  if (pane.folded === fold) return;
  pane.folded = fold;
  for (const section of all(".fold", pane)) {
    const summary = one("summary", section);
    if (summary.dataset.generated) summary.remove();
    else summary.replaceWith(...summary.childNodes);
    section.replaceWith(...section.childNodes);
  }
  if (!fold) return;
  for (const item of all(
    "li.workstep > div,section.code:has(.preview)",
    pane,
  )) {
    if (one(".secret-warning", item)) continue;
    const file = item.matches("section");
    const title = one(file ? "header strong" : ".plain", item);
    if (!file && !one(".command", item)) continue;
    const box = document.createElement("details");
    box.className = "fold";
    const summary = document.createElement("summary");
    if (file || !title) {
      summary.textContent = title?.textContent || "Command";
      summary.dataset.generated = "true";
    } else summary.append(title);
    box.append(summary, ...item.children);
    item.append(box);
  }
}
function initialize(pane) {
  syncView(pane);
  setupShelf(pane);
  wrapCommands(pane);
  bindCopy(pane);
  one("#show-password")?.addEventListener("change", (event) => {
    one("[name=password]").type = event.target.checked ? "text" : "password";
  });
  // Search inputs can drop pasted line breaks and join adjacent words.
  one(".search input[name=q]")?.addEventListener("paste", (event) => {
    const text = event.clipboardData.getData("text/plain");
    if (/[\r\n]/.test(text)) {
      event.preventDefault();
      const input = event.target;
      input.setRangeText(
        text.replace(/\s+/g, " "),
        input.selectionStart,
        input.selectionEnd,
        "end",
      );
    }
  });

  for (const toggle of all(".expand")) {
    const preview = document.getElementById(
      toggle.getAttribute("aria-controls"),
    );
    const measure = () => {
      toggle.hidden =
        !preview.classList.contains("expanded") &&
        preview.scrollHeight <= preview.clientHeight;
    };
    toggle.onclick = () => {
      const open = preview.classList.toggle("expanded");
      toggle.setAttribute("aria-expanded", String(open));
      toggle.textContent = open ? "Show less" : "Show all";
      if (!open) preview.scrollIntoView({ block: "nearest" });
    };
    new ResizeObserver(measure).observe(preview);
    measure();
  }

  const steps = all(".guide .workstep");
  const progress = one(".progress");
  if (steps.length > 1) {
    for (const step of steps) {
      const tick = document.createElement("button");
      tick.type = "button";
      tick.className = "tick";
      tick.setAttribute("aria-pressed", "false");
      tick.setAttribute(
        "aria-label",
        "Done: " + (one(".plain", step) || one("code", step)).textContent,
      );
      tick.onclick = () =>
        setTick(tick, tick.getAttribute("aria-pressed") !== "true");
      step.prepend(tick);
    }
    one("button", progress).onclick = () => {
      for (const tick of all(".tick"))
        tick.setAttribute("aria-pressed", "false");
      progress.hidden = true;
      one(".tick").focus({ preventScroll: true });
    };
  }

  // Show the warning beside the original text, outside the copy and download data.
  for (const field of all("main .command pre, main pre.preview, main .plain")) {
    const warning = warningParts(field.textContent);
    if (!warning.length) continue;
    const note = document.createElement("p");
    note.className = "secret-warning";
    linkWarnings(note, warning, (line) => {
      const toggle = field.nextElementSibling;
      if (toggle?.matches('.expand[aria-expanded="false"]:not([hidden])'))
        toggle.click();
      jumpToLine(field, line);
    });
    note.append("Check before sharing. Other secrets may be missed.");
    (field.closest(".command, .notes") || field).before(note);
  }

  for (const pre of all("pre:not(#code)", pane)) numberLines(pre);
  const query = new URLSearchParams(location.search).get("q");
  if (query?.trim() && !one("#editor") && !one(".access")) highlight(query);
  foldDetails(pane);
}

function linkWarnings(note, parts, go) {
  for (const { text, line } of parts) {
    if (!line) {
      note.append(text);
      continue;
    }
    const button = document.createElement("button");
    button.type = "button";
    button.className = "warning-link";
    button.textContent = text;
    button.title = "Go to line " + line;
    button.onclick = () => go(line);
    note.append(button);
  }
}

function jumpToLine(field, line) {
  const span = field.querySelector('[data-line="' + line + '"]');
  if (span) {
    span.tabIndex = -1;
    span.focus({ preventScroll: true });
    span.scrollIntoView({ block: "center", inline: "nearest" });
    return;
  }
  // Plain notes and virtual gutters can contain search highlights.
  const text = field.textContent;
  const [offset, end] = lineOffsets(text, line);
  const nodes = document.createTreeWalker(field, NodeFilter.SHOW_TEXT);
  const range = document.createRange();
  let pos = 0;
  while (nodes.nextNode()) {
    const node = nodes.currentNode;
    const next = pos + node.length;
    if (pos <= offset && offset < next) range.setStart(node, offset - pos);
    if (end <= next) {
      range.setEnd(node, end - pos);
      break;
    }
    pos = next;
  }
  field.tabIndex = -1;
  field.focus({ preventScroll: true });
  const sel = window.getSelection();
  sel.removeAllRanges();
  sel.addRange(range);
  const delta = () =>
    range.getBoundingClientRect().top - field.getBoundingClientRect().top;
  field.scrollTop += delta() - field.clientHeight / 2;
  field.scrollLeft = 0;
  window.scrollBy(0, range.getBoundingClientRect().top - innerHeight / 2);
}

// Keep the original text nodes and line endings available to search and copy.
// A separate gutter avoids creating an element per line in very large files.
function numberLines(pre) {
  pre.classList.remove("long-file");
  const code = one("code", pre) || pre;
  const text = code.textContent;
  const lines = text.match(/\r\n?|\n/g)?.length || 0;
  const count = lines + (/[\r\n]$/.test(text) ? 0 : 1);
  if (!count) return;
  pre.classList.add("numbered");
  pre.style.setProperty("--digits", String(Math.max(2, String(count).length)));
  if (count > 3000) {
    pre.classList.add("long-file");
    const paint = () => {
      const height = parseFloat(getComputedStyle(pre).lineHeight);
      const start = Math.floor(pre.scrollTop / height);
      const end = Math.min(
        count,
        start + Math.ceil(pre.clientHeight / height) + 2,
      );
      pre.dataset.numbers = Array.from(
        { length: end - start },
        (_, i) => i + start + 1,
      ).join("\n");
      pre.style.setProperty("--offset", start * height + "px");
    };
    pre.addEventListener("scroll", paint, { passive: true });
    const observer = new ResizeObserver(paint);
    observer.observe(pre);
    pre.cleanup = () => {
      observer.disconnect();
      pre.removeEventListener("scroll", paint);
    };
    return;
  }
  const fragment = document.createDocumentFragment();
  let index = 0;
  for (const line of text.matchAll(/[^\r\n]*(?:\r\n?|\n|$)/g)) {
    if (!line[0]) continue;
    const span = document.createElement("span");
    span.dataset.line = ++index;
    span.textContent = line[0];
    fragment.append(span);
  }
  code.replaceChildren(fragment);
}

// Keep open notebook sections in this tab only. A full load or sign-out drops
// the detached DOM, including scan keys, file contents and unsaved edits.
const sections = new Map();
let current = one("main");
let navigation = 0;
const pathKey = (url) =>
  url.pathname === "/"
    ? url.searchParams.get("archive") === "1"
      ? "archive"
      : "entries"
    : url.pathname + (url.searchParams.get("id") || "");
function invalidateLists() {
  for (const [key, pane] of sections) {
    if (["list", "detail"].includes(pane.dataset.mode)) sections.delete(key);
  }
}
function savedEntry(root, target) {
  const pane = root.closest("main");
  one(".account [name=csrf]").value = root.dataset.csrf;
  invalidateLists();
  sections.delete(pane.key);
  pane.dispose?.();
  if (current === pane) visit(target, false, true);
}
function prepare(pane) {
  pane.key = pathKey(new URL(location.href));
  pane.url = location.href;
  pane.title = document.title;
  sections.set(pane.key, pane);
  initialize(pane);
  const mode = pane.dataset.mode;
  if (mode === "editor" || mode === "scan") {
    const mount = () => {
      if (sections.get(pane.key) !== pane) return;
      if (mode === "editor") mountEditor(pane);
      else mountScan(pane);
    };
    if (mode === "editor" ? window.mountEditor : window.mountScan) mount();
    else {
      const asset = document.createElement("script");
      asset.src = "/" + mode + ".js";
      asset.onload = mount;
      asset.onerror = () => {
        pane.textContent = "Could not load this page. Reload to try again.";
      };
      document.head.append(asset);
    }
  }
}
function markSection() {
  syncView(current);
  foldDetails(current);
  positionShelf();
  if (current.key === "/scan") one("#scanReady").textContent = "";
  for (const a of all(".bar nav a, .bar .new")) {
    const key =
      current.dataset.mode === "detail" ||
      (current.dataset.mode === "editor" && current.key !== "/new")
        ? current.dataset.archive === "true"
          ? "archive"
          : "entries"
        : current.key;
    if (pathKey(new URL(a.href)) === key)
      a.setAttribute("aria-current", "page");
    else a.removeAttribute("aria-current");
  }
}
async function visit(url, tab = false, replace = false, back = false) {
  const request = ++navigation;
  let next = sections.get(pathKey(url));
  if (
    next &&
    !tab &&
    next.url !== url.href &&
    ["list", "detail"].includes(next.dataset.mode)
  )
    next = null;
  if (next === current && tab) return;
  if (next && tab) url = new URL(next.url);
  let fresh = false;
  try {
    if (!next) {
      const response = await fetch(url);
      if (response.redirected || !response.ok) throw Error();
      const doc = new DOMParser().parseFromString(
        await response.text(),
        "text/html",
      );
      next = one("main", doc);
      if (!next || !one(".signed", doc)) throw Error();
      next.title = doc.title;
      fresh = true;
    }
  } catch {
    if (request === navigation) location.assign(url);
    return;
  }
  if (request !== navigation) return;
  current.savedScroll = scrollY;
  if (!back) history[replace ? "replaceState" : "pushState"](null, "", url);
  document.title = next.title;
  current.replaceWith(next);
  current = next;
  if (fresh) {
    // Retain only the most recent detail view and its local progress.
    if (next.dataset.mode === "detail") {
      for (const [key, view] of sections)
        if (view.dataset.mode === "detail") sections.delete(key);
    }
    prepare(next);
  }
  markSection();
  if (!next.contains(document.activeElement))
    next.focus({ preventScroll: true });
  if (url.hash.startsWith("#machine-")) {
    const group = document.getElementById(url.hash.slice(1));
    if (group) focusGroup(group);
  } else if (url.hash === "#setup") one("#setup", next)?.scrollIntoView();
  else if (
    !fresh ||
    !url.searchParams.get("q") ||
    next.dataset.mode !== "detail"
  )
    scrollTo(0, next.savedScroll || 0);
}
prepare(current);
if (one(".signed")) {
  markSection();
  history.scrollRestoration = "manual";
  window.addEventListener("popstate", (event) => {
    const prior = new URL(current.url);
    const url = new URL(location.href);
    if (
      current.dataset.mode === "list" &&
      prior.pathname === url.pathname &&
      prior.search === url.search &&
      prior.hash !== url.hash
    ) {
      navigation++;
      current.url = url.href;
      const group = document.getElementById(url.hash.slice(1));
      if (group?.matches(".machine")) focusGroup(group);
      else {
        const stand = one(".stand");
        if (stand) stand.scrollLeft = event.state?.shelf || 0;
        current.focus({ preventScroll: true });
        scrollTo(0, event.state?.scroll || 0);
      }
      return;
    }
    visit(url, false, false, true);
  });
  document.addEventListener("click", (event) => {
    const a = event.target.closest("a[href]");
    if (
      !a ||
      event.defaultPrevented ||
      event.button ||
      event.ctrlKey ||
      event.metaKey ||
      event.shiftKey ||
      event.altKey ||
      a.target ||
      a.hasAttribute("download") ||
      a.matches(".more")
    )
      return;
    const url = new URL(a.href);
    if (
      url.origin !== location.origin ||
      !["/", "/new", "/scan", "/entry", "/edit", "/duplicate"].includes(
        url.pathname,
      )
    )
      return;

    if (a.matches(".skip")) {
      event.preventDefault();
      const target = one(".machine h2") || current;
      target.focus({ preventScroll: true });
      target.scrollIntoView();
      return;
    }
    if (a.closest("#success") && url.pathname === "/scan")
      sections.delete("/scan");
    event.preventDefault();
    if (
      a.closest(".actionBar") ||
      (a.matches(".back") && current.dataset.mode === "editor")
    ) {
      if (current.hasDraft?.() && !confirm("Discard your changes?")) return;
      sections.delete(current.key);
      current.dispose?.();
    }
    const tab = !!a.closest(".bar nav, .bar .new");
    const fromDetail =
      current.dataset.mode === "detail" && a.hasAttribute("aria-current");
    visit(url, tab && !fromDetail);
  });
  document.addEventListener("submit", (event) => {
    if (!event.target.matches(".search")) return;
    event.preventDefault();
    const url = new URL("/", location.origin);
    url.search = new URLSearchParams(new FormData(event.target));
    sections.delete(current.key);
    visit(url);
  });
}
