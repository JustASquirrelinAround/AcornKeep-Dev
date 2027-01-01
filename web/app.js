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
  document.body.append(box);
  box.focus();
  box.select();
  try {
    return document.execCommand("copy");
  } finally {
    box.remove();
  }
}
for (const button of all(".copy")) {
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
    button.focus({ preventScroll: true });
    const label = one("span", button);
    label.textContent = ok
      ? "Copied"
      : "Copy failed. Select the text and copy it.";
    setTimeout(() => (label.textContent = "Copy"), 2500);
  };
}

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
function highlight(query) {
  const words = query
    .trim()
    .split(/\s+/)
    .map((word) => word.replace(/[.*+?^${}()|[\]\\]/g, "\\$&"));
  const phrase = new RegExp(words.join("\\s+"), "iu");
  const anyWord = new RegExp(words.join("|"), "iu");
  const fields = all(
    "main h1, .meta, .plain, pre code, .code strong, .file-meta span, .result small, .result strong",
  );
  const exact = fields.some((el) => phrase.test(el.textContent));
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
  if (!above && firstFile) {
    const toggle = one(".expand", firstFile.file);
    if (!toggle.hidden) toggle.click();
    firstFile.mark.scrollIntoView({ block: "center" });
  }
}
const query = new URLSearchParams(location.search).get("q");
if (query?.trim() && !editor && !one(".access")) highlight(query);
