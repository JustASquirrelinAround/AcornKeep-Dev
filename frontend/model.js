export const filled = (s) => Boolean(s?.trim());
let sequence = 0;
export const item = (fields = {}) => ({ ...fields, _id: ++sequence });
export function draft(entry) {
  return {
    ...entry,
    Platforms: entry.Platforms ?? [],
    Files: (entry.Files ?? []).map(item),
    Steps: entry.Steps.map((group) => (group ?? []).map(item)),
  };
}
export const hasText = (row) =>
  Object.entries(row).some(
    ([key, value]) => !key.startsWith("_") && filled(value),
  );
export const content = (e) =>
  [e.Command, e.Purpose, e.Notes, e.CommandDescription].some(filled) ||
  e.Files.some(hasText) ||
  e.Steps.some((group) => group.some(hasText));
export function initialStep(e, duplicate, phone = false) {
  if (phone && e.ID && !duplicate) return 3;
  if (duplicate) return 2;
  if (!e.ID || e.Command || e.CommandDescription || e.Steps?.[0]?.length)
    return 1;
  return 0;
}

export const display = (s) => s.replace(/\r\n?/g, "\n");
// Preserve the separators on corresponding lines, including the unchanged suffix.
export function restore(raw, value, warn) {
  if (display(raw) === value) return raw;
  if (!raw.includes("\r")) return value;
  const separators = raw.match(/\r\n?|\n/g);
  if (new Set(separators).size === 1)
    return value.replaceAll("\n", separators[0]);
  const before = display(raw).split("\n"),
    after = value.split("\n");
  const shift = before.length - after.length;
  let start = 0,
    end = after.length;
  while (start < Math.min(before.length, end) && before[start] === after[start])
    start++;
  while (
    end > start &&
    end + shift > start &&
    before[end - 1 + shift] === after[end - 1]
  )
    end--;
  if (shift && end - start > 1 && end + shift - start > 1 && !warn())
    return raw;
  return after
    .map((line, i) =>
      i === after.length - 1
        ? line
        : line + (separators[i >= end ? i + shift : i] ?? separators[0]),
    )
    .join("");
}
export function swap(e) {
  return { ...e, Command: e.Notes, Notes: e.Command };
}
export function enterAction(name, text) {
  if (name === "Purpose") return "focus";
  if (name === "Command" && !/[\r\n]|\\$/.test(text)) return "next";
  if (name === "Text") return "insert";
  if (name === "Title") return "save";
}
export const singleLine = (text) => text.replace(/\r\n?|\n/g, " ");
export function suggest(purpose, files = []) {
  const text = singleLine(purpose || "").trim();
  if (!text)
    return singleLine(files.find((f) => filled(f.Name))?.Name ?? "").trim();
  return text.charAt(0).toUpperCase() + text.slice(1);
}

export const groups = ["setup", "check", "undo"];
export function details(e, note) {
  const active = [];
  if (e.Server || e.Platforms.length) active.push("where");
  if (!note && e.Notes) active.push("notes");
  groups.forEach((key, i) => {
    if (e.Steps[i].length) active.push(key);
  });
  if (e.Type !== "General") active.push("type");
  return active;
}
export function payload(e) {
  const filtered = (rows) =>
    rows
      .filter(hasText)
      .map((row) =>
        Object.fromEntries(
          Object.entries(row).filter(([key]) => !key.startsWith("_")),
        ),
      );
  return { ...e, Files: filtered(e.Files), Steps: e.Steps.map(filtered) };
}
export function fileError(text) {
  if (text.includes("\0"))
    return "Contains a null character. Choose a text file.";
  if (new TextEncoder().encode(text).length > 1048576)
    return "Choose a file up to 1 MiB.";
}
export async function readFiles(files) {
  const accepted = [],
    errors = [];
  for (const file of files) {
    try {
      if (file.size > 1048576) throw Error("Choose a file up to 1 MiB.");
      const Contents = new TextDecoder("utf-8", {
        fatal: true,
        ignoreBOM: true,
      }).decode(await file.arrayBuffer());
      const message = fileError(Contents);
      if (message) throw Error(message);
      accepted.push(item({ Name: file.name, Contents }));
    } catch (error) {
      errors.push(
        file.name +
          ": " +
          (error instanceof TypeError
            ? "Choose a UTF-8 text file."
            : error.message),
      );
    }
  }
  return { accepted, errors };
}

// Merge an undo into the current draft instead of rolling unrelated edits back.
export function reinsert(rows, index, removed) {
  return rows.toSpliced(index, 0, removed);
}
export function restoreGroup(before, current) {
  const added = current.filter(hasText);
  return [...before, ...added];
}
export function validate(e) {
  if (!content(e))
    return {
      step: 1,
      id: "Purpose-entry",
      message: "Fill in a blank or add a file.",
    };
  for (const file of e.Files.filter(hasText)) {
    const error = fileError(file.Contents ?? "");
    if (!filled(file.Name) || error) {
      const missing = !filled(file.Name);
      return {
        step: 3,
        detail: file._id,
        id: (missing ? "Name-" : "Contents-") + file._id,
        message: missing ? "Enter a file name." : error,
      };
    }
  }
  if (!filled(e.Title))
    return { step: 2, id: "Title-entry", message: "Enter a name." };
}
