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
    button.onclick = async () => {
      const text = JSON.parse(button.dataset.copy);
      let ok = false;
      try {
        await navigator.clipboard.writeText(text);
        ok = true;
      } catch {
        try {
          ok = legacyCopy(text);
        } catch {}
      }
      if (ok) {
        const tick = button.closest(".workstep")?.querySelector(".tick");
        if (tick) setTick(tick, true);
      }
      button.focus({ preventScroll: true });
      const label = one("span", button);
      label.textContent = ok
        ? "Copied"
        : "Copy failed. Select the text and copy it.";
      setTimeout(() => (label.textContent = "Copy"), 2500);
    };
  }
}
bindCopy(document);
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
const editor = one("#editor");
for (const toggle of all(".expand")) {
  const preview = document.getElementById(toggle.getAttribute("aria-controls"));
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

// Use text nodes so even a match containing markup remains inert.
function highlight(query, parent = document) {
  const words = query
    .trim()
    .split(/\s+/)
    .map((word) => word.replace(/[.*+?^${}()|[\]\\]/g, "\\$&"));
  const phrase = new RegExp(words.join("\\s+"), "iu");
  const anyWord = new RegExp(words.join("|"), "iu");
  const fields = all(
    "main h1, .meta, .plain, pre code, .code strong, .file-meta span, .machine h2, .result small, .result strong",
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
    const measure = () => {
      const bottom = preview.getBoundingClientRect().bottom;
      extra.hidden = all("mark", preview).every(
        (mark) => mark.getBoundingClientRect().bottom <= bottom + 1,
      );
    };
    new ResizeObserver(measure).observe(preview);
    measure();
  }
  if (!above && firstFile) {
    const toggle = one(".expand", firstFile.file);
    if (!toggle.hidden) toggle.click();
    firstFile.mark.scrollIntoView({ block: "center" });
  }
}
const query = new URLSearchParams(location.search).get("q");
if (query?.trim() && !editor && !one(".access")) highlight(query);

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
    group.replaceWith(replacement);
    bindCopy(replacement);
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
    location.assign(link.href);
  } finally {
    loading = false;
  }
});

// Page-local progress only. A copy is never evidence that a command ran.
const steps = all(".guide .workstep");
const progress = one(".progress");
function setTick(button, pressed) {
  button.setAttribute("aria-pressed", String(pressed));
  const count = all('.tick[aria-pressed="true"]').length;
  progress.hidden = count === 0;
  one("span", progress).textContent = count + " of " + steps.length + " done";
}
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
    for (const tick of all(".tick")) tick.setAttribute("aria-pressed", "false");
    progress.hidden = true;
    one(".tick").focus({ preventScroll: true });
  };
}

// Show the warning beside the original text, outside the copy and download data.
for (const field of all("main .command pre, main pre.preview, main .plain")) {
  const warning = secretWarning(field.textContent);
  if (!warning) continue;
  const note = document.createElement("p");
  note.className = "secret-warning";
  note.textContent =
    warning + " Check before sharing. Other secrets may be missed.";
  (field.closest(".command, .notes") || field).before(note);
}
