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
    description: "",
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
test("associate each timer comment with the following command", () => {
  const text = [
    "# Load the new timer",
    "sudo systemctl daemon-reload",
    "# Turn it on now and at every boot",
    "sudo systemctl enable --now photos.timer",
    "# Check the next run time",
    "systemctl list-timers photos.timer",
  ];
  const expected = {
    setup: [
      { Text: text[0].slice(2), Command: text[1] },
      { Text: text[2].slice(2), Command: text[3] },
    ],
    description: text[4].slice(2),
    last: text[5],
  };
  for (const newline of ["\n", "\r\n"]) {
    assert.deepEqual(splitCommands(text.join(newline)), expected);
    assert.deepEqual(
      splitCommands(text.join("\\" + newline).replace(/^#/gm, "\\#")),
      expected,
    );
  }
  assert.deepEqual(splitCommands("one\r\n# first\r\n# second\r\ntwo"), {
    setup: [{ Text: "", Command: "one" }],
    description: "first\r\nsecond",
    last: "two",
  });
});
