import test from "node:test";
import assert from "node:assert/strict";
import * as model from "./model.js";
const empty = model.draft({ Steps: [null, null, null], Type: "General" });
test("initial step and minimum content", () => {
  assert.equal(model.initialStep({ ID: 1, Command: "date" }, false, true), 3);
  assert.deepEqual(
    [
      model.initialStep(empty),
      model.initialStep({ ID: 1 }),
      model.initialStep(empty, true),
      model.initialStep({ ID: 1, Command: "a" }),
      model.initialStep({ ID: 1, Steps: [[{ Text: "a" }]] }),
    ],
    [1, 0, 2, 1, 1],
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
test("mixed line endings, note transfers and keyboard behavior", () => {
  const raw = "\uFEFFone\ntwo\r\nthree  \n";
  assert.equal(model.restore(raw, model.display(raw)), raw);
  assert.equal(
    model.restore(raw, "one\nchanged\nthree  \n"),
    "one\nchanged\r\nthree  \n",
  );
  assert.equal(
    model.restore(raw, "a\nb", () => false),
    raw,
  );
  assert.equal(model.swap({ Notes: "", Command: raw }).Notes, raw);
  for (const text of ["abc\\", "one\ntwo"])
    assert.equal(model.enterAction("Command", text), undefined);
  assert.equal(model.enterAction("Notes", "a"), undefined);
  assert.equal(model.enterAction("Command", "a"), "next");
});
test("suggest a one-line name without changing the original", () => {
  assert.equal(model.suggest("  sync\r\nphotos "), "Sync photos");
  assert.equal(model.suggest(" "), "");
});
test("omit empty rows without changing whitespace or saving UI state", () => {
  const e = {
    ...empty,
    Notes: "hi",
    Files: [
      model.item({ Contents: " " }),
      model.item({ Name: "x", Contents: "  " }),
    ],
    Steps: [[{ Text: " ", Command: "", _show: true }], [], []],
  };
  assert.deepEqual(model.payload(e).Files, [{ Name: "x", Contents: "  " }]);
  assert.deepEqual(model.payload(e).Steps, [[], [], []]);
  assert.deepEqual(model.details(e, true), ["setup"]);
  assert.deepEqual(
    model.details({ ...e, Type: "Service", Server: "a" }, false),
    ["where", "notes", "setup", "type"],
  );
});
test("keep good files and name invalid UTF-8, null and large files", async () => {
  const raw = "\ufeffa\r\n";
  const { accepted, errors } = await model.readFiles([
    new File([raw], "ok"),
    new File([new Uint8Array([255])], "bad"),
    new File(["\0"], "binary"),
    new File(["a".repeat(1048577)], "big"),
  ]);
  assert.equal(accepted[0].Contents, raw);
  assert.deepEqual(
    errors.map((x) => x.split(":")[0]),
    ["bad", "binary", "big"],
  );
});
test("undo keeps subsequent edits", () => {
  const prior = model.item({ Text: "original\r\n" });
  const later = model.item({ Text: "new" });
  assert.deepEqual(model.reinsert([later], 0, prior), [prior, later]);
  assert.deepEqual(model.restoreGroup([prior], [later, model.item()]), [
    prior,
    later,
  ]);
});
test("validation targets the specific missing field", () => {
  assert.equal(model.validate(empty).step, 1);
  assert.equal(model.validate({ ...empty, Command: "x" }).step, 2);
  const file = model.item({ Path: "abc" });
  assert.equal(
    model.validate({ ...empty, Files: [file] }).id,
    "Name-" + file._id,
  );
});

test("suggest the first file name exactly, with purpose taking priority", () => {
  const files = [
    { Name: " " },
    { Name: "backup.NAS.conf" },
    { Name: "notes.txt" },
  ];
  assert.equal(model.suggest("", files), "backup.NAS.conf");
  assert.equal(model.suggest("copy photos", files), "Copy photos");
  assert.equal(
    model.suggest("", [{ Name: "line\nname.txt" }]),
    "line name.txt",
  );
  assert.equal(model.suggest("", []), "");
});
