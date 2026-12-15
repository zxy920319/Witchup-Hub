import test from "node:test";
import assert from "node:assert/strict";
import { groupSnapshot } from "../src/board-model.ts";

test("group confirmation includes nested work and preserves closed versions", () => {
  const cards = [
    { ID: "b", Parent: "a", Version: 2, State: "done" },
    { ID: "other", Parent: null, Version: 1, State: "todo" },
    { ID: "c", Parent: "b", Version: 3, State: "cancelled" },
  ];
  assert.deepEqual(groupSnapshot(cards, "a"), { versions: { b: 2, c: 3 }, pending: 0 });
  cards.push({ ID: "d", Parent: "b", Version: 1, State: "todo" });
  assert.equal(groupSnapshot(cards, "a").pending, 1);
});
