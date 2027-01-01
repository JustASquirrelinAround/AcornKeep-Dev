import test from "node:test";
import assert from "node:assert/strict";
import * as model from "./model.js";
const empty = model.draft({ Steps: [null, null, null], Type: "General" });
test("initial step and minimum content", () => {
  assert.deepEqual(
    [
      model.initialStep(empty),
      model.initialStep({ ID: 1 }),
      model.initialStep(empty, true),
    ],
    [1, 0, 2],
  );
  assert.equal(
    model.content({ ...empty, Server: "nas", Title: "Title" }),
    false,
  );
  for (const value of [
    { Command: "a" },
    { Notes: "b" },
    { Purpose: "c" },
    { Files: [{ Name: "x" }] },
    { Steps: [[{ Text: "hi" }]] },
  ])
    assert.ok(model.content({ ...empty, ...value }));
});
