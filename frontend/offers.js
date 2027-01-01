// Recognize only simple command lists. Never interpret or execute their contents.
export function stripPrompts(text) {
  return text.replace(/^\$ /gm, "");
}
export function splitCommands(text) {
  if (!/[\r\n]/.test(text) || text.startsWith("#!") || text.includes("<<"))
    return;
  // Some Markdown exports escape both the comment marker and every line break.
  // Only unwrap the complete pattern, leaving shell continuations alone.
  if (
    text.startsWith("\\# ") &&
    /\\\r?\n\\# /.test(text) &&
    !/(?<!\\)\r?\n(?!$)/.test(text.replaceAll("\r\n", "\n"))
  ) {
    text = text.replace(/^\\# /gm, "# ").replace(/\\(?=\r?\n)/g, "");
  }
  const parts = [];
  let comment = "",
    command = "";
  for (const line of text.match(/[^\r\n]*(?:\r\n?|\n|$)/g)) {
    if (!line) break;
    const body = line.replace(/(?:\r\n?|\n)$/, "");
    const trimmed = body.trim();
    if (!trimmed) {
      if (command || comment) return;
      continue;
    }
    if (trimmed.startsWith("#")) {
      if (command || trimmed.startsWith("#!")) return;
      comment += line.replace(/^\s*# ?/, "");
      continue;
    }
    if (
      /(^|[;&|]\s*)(if|then|else|elif|fi|for|while|until|case|esac|select|do|done|function|switch|foreach|try|catch|end)\b/i.test(
        trimmed,
      ) ||
      (/[{}()`]|&&|\|\||[|&;]$|^\$ |^[-|]|\\\s+$/.test(body.trimStart()) &&
        !command)
    )
      return;
    let quote = "",
      escape = false;
    for (const c of body) {
      if (escape) {
        escape = false;
        continue;
      }
      if (c === "\\" && quote !== "'") {
        escape = true;
        continue;
      }
      if (quote) {
        if (c === quote) quote = "";
      } else if (c === '"' || c === "'") quote = c;
    }
    if (quote || /[{}`]|[|&;]$/.test(trimmed)) return;
    command += line;
    if (escape) continue;
    parts.push({
      Text: comment.replace(/(?:\r\n?|\n)$/, ""),
      Command: command.replace(/(?:\r\n?|\n)$/, ""),
    });
    if (parts.length > 12) return;
    comment = command = "";
  }
  if (command || comment || parts.length < 2) return;
  return {
    setup: parts.slice(0, -1),
    last: parts.at(-1).Command,
    description: parts.at(-1).Text,
  };
}
