import test from "node:test";
import assert from "node:assert/strict";
import { childIndex, groupSnapshot } from "../src/board-model.ts";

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

test("parent lookup visits each card once and preserves order", () => {
  for (const n of [1000,10000]) {
    let reads = 0;
    const cards = Array.from({length:n}, (_,i) => ({
      ID:String(i),get Parent(){reads++;return i ? "0":null;}
    }));
    const index = childIndex(cards);
    for(const c of cards) index.get(c.ID);
    assert.equal(reads,n);
    assert.deepEqual(index.get("0"),cards.slice(1));
  }
});

test("reparenting a mixed subtree updates both parents without changing children", () => {
  const branch = { ID: "phase", Parent: "old", Version: 3, State: "done" };
  const cards = [branch,
    { ID: "running", Parent: "phase", Version: 4, State: "in_progress" },
    { ID: "blocked", Parent: "phase", Version: 8, State: "blocked" },
    { ID: "cancelled", Parent: "phase", Version: 1, State: "cancelled" },
  ];
  const before = groupSnapshot(cards, "old");
  assert.equal(before.pending, 2);
  branch.Parent = "new";
  assert.deepEqual(groupSnapshot(cards, "old"), { versions: {}, pending: 0 });
  assert.deepEqual(groupSnapshot(cards, "new"), before);
});
