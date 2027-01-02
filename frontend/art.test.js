import test from "node:test";
import assert from "node:assert/strict";
import { shape, picture } from "./art.js";
test("machine guesses and overrides match the server", () => {
  for (const [Name, id] of Object.entries({
    nas: "nas",
    "garage-pi2": "board",
    "pi-hole": "router",
    "media-server": "tv",
    vps1: "cloud",
    "office-pc": "tower",
    "MacBook Air": "laptop",
    bob: "mini",
  }))
    assert.equal(shape({ Name }), id);
  assert.equal(shape({ Name: "bob", Platform: "Windows" }), "tower");
  assert.equal(shape({ Name: "nas", Drawing: "router" }), "router");
});
test("job pictures follow the entry until manually chosen", () => {
  const e = { Title: "Example", Command: "df -h", Files: [] };
  assert.equal(picture(e), "space");
  assert.equal(picture({ ...e, Type: "Scheduled job" }), "clock");
  assert.equal(picture({ ...e, Command: "" }), "note");
  assert.equal(picture({ ...e, Command: "", Files: [{}] }), "folder");
  assert.equal(picture({ ...e, Picture: "key" }), "key");
});
