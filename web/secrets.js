"use strict";

// Keep only categories and line numbers. No matching text leaves this function.
globalThis.warningParts = (() => {
  const rules = [
    ["private key", /-----BEGIN (?:[A-Z0-9-]+ )*PRIVATE KEY(?: BLOCK)?-----/i],
    [
      "password",
      /(?:^|[^a-z0-9])(?:(?:password|passwd|pwd|passphrase)["']?\s*[:=]\s*|-{1,2}(?:password|passwd|passphrase)\s+)["']?([^\s"'`,;#]+)/gi,
    ],
    [
      "token",
      /(?:^|[^a-z0-9])(?:token|(?:access|auth|refresh|api|bearer)[_-]?token|(?:api|access|private|secret)[_-]?key|(?:client[_-]?)?secret|secret[_-]?access[_-]?key)["']?\s*[:=]\s*["']?([^\s"'`,;#]+)/gi,
    ],
    [
      "token",
      /(?:--(?:token|api-key|access-token)|\bbearer|\bauthorization:\s*(?:basic|token))\s+["']?([^\s"'`,;#]+)/gi,
    ],
    [
      "token",
      /\b(?:gh[pousr]_[a-zA-Z0-9]{20,}|github_pat_[\w]{20,}|xox[baprs]-[\w-]{12,}|sk-(?:proj-)?[\w-]{20,}|AKIA[A-Z0-9]{16})\b/,
    ],
    ["password", /\b[a-z][\w+.-]{0,15}:\/\/[^\s/:@]+:([^\s/@]+)@/gi],
  ];
  function literal(value) {
    return !/^(?:\$|%[^%]+%|<|\{\{|\*+$|null$|none$|true$|false$|--)/i.test(
      value,
    );
  }
  function matches(line, pattern) {
    if (!pattern.global) return pattern.test(line);
    for (const match of line.matchAll(pattern))
      if (literal(match[1])) return true;
    return false;
  }
  return function warningParts(text) {
    if (!text) return [];
    const found = new Map();
    let number = 0;
    for (const line of text.split(/\r\n?|\n/)) {
      number++;
      if (line.length < 5) continue;
      for (const [kind, pattern] of rules) {
        if (!matches(line, pattern)) continue;
        if (!found.has(kind)) found.set(kind, []);
        const lines = found.get(kind);
        if (lines.length < 6 && lines.at(-1) !== number) lines.push(number);
      }
    }
    const parts = [];
    for (const [kind, lines] of found) {
      const prefix =
        "Possible " + kind + (lines.length === 1 ? " on line " : " on lines ");
      lines.slice(0, 5).forEach((line, i) => {
        if (i) parts.push({ text: ", " });
        parts.push({ text: (i ? "" : prefix) + line, line });
      });
      parts.push({ text: lines.length > 5 ? " and more. " : ". " });
    }
    return parts;
  };
})();

// Find a logical line without building a second array for a large file.
globalThis.lineOffsets = (text, line) => {
  const breaks = /\r\n?|\n/g;
  for (let n = 1; n < line; n++) breaks.exec(text);
  const start = breaks.lastIndex;
  return [start, breaks.exec(text)?.index ?? text.length];
};
