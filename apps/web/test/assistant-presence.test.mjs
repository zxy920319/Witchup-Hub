import test from "node:test";
import assert from "node:assert/strict";
import { presenceRows } from "../src/assistant-presence.ts";

const row = { project: "a", name: "A", device: "computer", online: false, model: "" };
test("an offline device without a loaded model is distinct from an empty list", () => {
  assert.deepEqual(presenceRows([row]), [row]);
  assert.deepEqual(presenceRows([]), []);
});
test("missing identity, malformed readiness or partial data stays unknown", () => {
  for (const bad of [null, {}, [null], [row, {...row, project: ""}], [{...row, online: 1}], [{...row, model: null}]]) {
    assert.equal(presenceRows(bad), null);
  }
});
