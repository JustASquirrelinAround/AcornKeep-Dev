"use strict";

// Keep only categories and line numbers. No matching text leaves this function.
globalThis.secretWarning = (() => {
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
  return function secretWarning(text) {
    if (!text) return "";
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
    return Array.from(
      found,
      ([kind, lines]) =>
        "Possible " +
        kind +
        " on " +
        (lines.length === 1 ? "line " : "lines ") +
        lines.slice(0, 5).join(", ") +
        (lines.length > 5 ? " and more." : "."),
    ).join(" ");
  };
})();
