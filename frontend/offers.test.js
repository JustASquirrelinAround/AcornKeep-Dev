import { stripPrompts, splitCommands } from "./offers.js";
import test from "node:test";
import assert from "node:assert/strict";
test("only remove literal prompts at the left edge", () =>
  assert.equal(
    stripPrompts("$ one\r\n $ two\n$ three"),
    "one\r\n $ two\nthree",
  ));
test("retain comments, whitespace and continued lines", () => {
  const command = "tar \\\r\n  photos";
  assert.deepEqual(splitCommands("# save\r\n" + command + "\r\ncheck"), {
    setup: [{ Text: "save", Command: command }],
    last: "check",
  });
  assert.equal(splitCommands("abc\n".repeat(12)).setup.length, 11);
});
test("decline scripts, ambiguous input and long lists", () => {
  for (const text of [
    "abc",
    "# header\ncmd",
    "abc\n".repeat(13),
    "#!/bin/sh\nx\ny",
    "echo <<END\nx",
    "while true\ny",
    "if test\ny",
    "fn() {\nx\n}",
    "echo 'open\nx'",
    "a \x60\nb",
    "a |\nb",
    "a &&\nb",
    "a ||\nb",
    "cmd\n# leftover",
    "x\nlast\\",
    "function x\ny",
    "for i in list\ny",
    'one "two\nthree"',
  ])
    assert.equal(splitCommands(text), undefined, text);
});
