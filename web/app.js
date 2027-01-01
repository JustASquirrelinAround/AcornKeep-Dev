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
if (editor) edit(editor);
function edit(form) {
  const entry = JSON.parse(form.dataset.entry);
  const error = one("[role=alert]", form);
  const groups = all(".steps");
  const files = one("#files");
  const upload = one("[type=file]");
  let dirty = false;
  function mark() {
    dirty = true;
  }
  form.oninput = mark;
  window.addEventListener("beforeunload", (event) => {
    if (dirty) {
      event.preventDefault();
      event.returnValue = true;
    }
  });
  // Native controls fold line endings. Reuse untouched text byte for byte.
  function load(field, text = "") {
    field.value = text;
    field.original = text;
    field.initial = field.value;
  }
  function read(field) {
    if (field.value === field.initial) return field.original;
    if (!field.original?.includes("\r")) return field.value;
    const endings = field.original.match(/\r\n?|\n/g);
    if (new Set(endings).size === 1)
      return field.value.replaceAll("\n", endings[0]);

    // Match unchanged lines on either side of an edit. For inline changes
    // retain the separator at each line number, including inside the edit.
    const before = field.initial.split("\n");
    const after = field.value.split("\n");
    const shift = before.length - after.length;
    let start = 0,
      end = after.length;
    while (
      start < Math.min(before.length, end) &&
      before[start] === after[start]
    )
      start++;
    while (
      end > start &&
      end + shift > start &&
      before[end - 1 + shift] === after[end - 1]
    )
      end--;
    if (shift && end - start > 1 && end - start + shift > 1) {
      if (
        !confirm(
          "This text mixes line endings. Edits across several lines may change some endings. Save anyway?",
        )
      )
        throw new DOMException("Save canceled.", "AbortError");
    }
    return after
      .map((line, i) => {
        if (i === after.length - 1) return line;
        const original = i >= end ? i + shift : i;
        return line + (endings[original] ?? endings[0]);
      })
      .join("");
  }
  const basic = ["Title", "Command", "Notes", "Purpose", "Type"];
  for (const key of basic) load(one(`[name="${key}"]`, form), entry[key]);
  function order(parent) {
    all("section", parent).forEach((row, i) => {
      if (!one(".up", row)) return;
      one("h3", row).textContent = "Step " + (i + 1);
      one(".up", row).disabled = !i;
      one(".down", row).disabled = !row.nextElementSibling;
    });
  }
  function add(parent, data = {}, focus = false) {
    const template = parent === files ? "#file" : "#step";
    const row = one(template).content.firstElementChild.cloneNode(true);
    for (const field of all("[name]", row)) load(field, data[field.name]);
    if (parent === files && (data.Syntax || data.Owner || data.Mode))
      one("details", row).open = true;
    parent.append(row);
    one(".remove", row).onclick = () => {
      if (
        all("[name]", row).some((f) => f.value) &&
        !confirm("Remove this item from the entry?")
      )
        return;
      row.remove();
      order(parent);
      mark();
    };
    if (parent !== files) {
      for (const direction of ["up", "down"])
        one("." + direction, row).onclick = () => {
          if (direction === "up") row.previousElementSibling.before(row);
          else row.nextElementSibling.after(row);
          order(parent);
          one("textarea", row).focus();
          mark();
        };
      order(parent);
    }
    if (focus) {
      mark();
      one("[name]", row).focus();
    }
  }
  for (const file of entry.Files || []) add(files, file);
  groups.forEach((group, i) =>
    (entry.Steps[i] || []).forEach((step) => add(group, step)),
  );
  for (const button of all("[data-add]")) {
    button.onclick = () =>
      add(button.closest("details").querySelector("div"), {}, true);
  }
  const submit = one(".save button");
  upload.onchange = async () => {
    error.textContent = "";
    submit.disabled = upload.disabled = true;
    try {
      for (const file of upload.files) {
        if (file.size > 1048576) throw Error("Choose files up to 1 MiB each.");
        const Contents = new TextDecoder("utf-8", {
          fatal: true,
          ignoreBOM: true,
        }).decode(await file.arrayBuffer());
        if (Contents.includes("\0")) throw new TypeError();
        add(files, { Name: file.name, Contents });
        mark();
      }
    } catch (e) {
      error.textContent =
        e instanceof TypeError
          ? "Choose a UTF-8 text file. Binary files and UTF-16 are unsupported."
          : e.message;
    } finally {
      upload.value = "";
      submit.disabled = upload.disabled = false;
    }
  };
  function items(parent) {
    return all("section", parent).map((row) =>
      Object.fromEntries(all("[name]", row).map((f) => [f.name, read(f)])),
    );
  }
  form.onsubmit = async (event) => {
    event.preventDefault();
    if (submit.disabled) return;
    try {
      for (const key of basic) entry[key] = read(one(`[name="${key}"]`, form));
      entry.Platforms = all("[name=platform]:checked").map((f) => f.value);
      entry.Files = items(files);
      entry.Steps = groups.map(items);
      const missing =
        all("[name=Name]", files).find((f) => !f.value.trim()) ||
        all(".steps section", form)
          .find((row) => all("[name]", row).every((f) => !f.value.trim()))
          ?.querySelector("textarea");
      submit.disabled = true;
      error.textContent = "";
      const send = () =>
        fetch("/save", {
          method: "POST",
          headers: {
            "Content-Type": "application/json",
            "X-CSRF-Token": form.elements.csrf.value,
          },
          body: JSON.stringify(entry),
        });
      let response = await send();
      if (response.status === 403) {
        // A different tab can renew the session while this form is still open.
        const current = await fetch("/csrf", {
          mode: "same-origin",
          redirect: "manual",
        });
        if (!current.ok) {
          error.textContent =
            "Sign in in another tab, then return here and select Save.";
          return;
        }
        form.elements.csrf.value = await current.text();
        response = await send();
      }
      const result = await response.text();
      if (!response.ok) {
        error.textContent = result;
        if (response.status === 422 && missing && entry.Title.trim()) {
          missing.closest("details").open = true;
          missing.focus();
        }
      } else if (/^\d+$/.test(result)) {
        dirty = false;
        const target = new URL("/entry", location.origin);
        target.searchParams.set("id", result);
        const previous = new URLSearchParams(location.search);
        for (const key of ["q", "page"]) {
          if (previous.has(key))
            target.searchParams.set(key, previous.get(key));
        }
        location.assign(target);
      } else error.textContent = "Sign in again before saving.";
    } catch (err) {
      if (err.name === "AbortError") return;
      error.textContent =
        "Could not save. Check your connection and try again.";
    } finally {
      submit.disabled = false;
    }
  };
}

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
