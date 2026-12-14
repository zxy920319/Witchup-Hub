import test from "node:test";
import assert from "node:assert/strict";
import {
  draftKey,
  creations,
  readSession,
  clearBoardDrafts,
} from "../src/board-drafts.ts";
import { suggestProject } from "../src/project-setup.ts";
test("separate projects, edits and pending creates survive refresh and clear on logout", () => {
  const storage = {
    getItem(k) {
      return this[k];
    },
    removeItem(k) {
      delete this[k];
    },
    other: "saved",
  };
  Object.defineProperty(globalThis, "sessionStorage", {
    configurable: true,
    value: storage,
  });
  try {
    for (const id of ["a", "b"])
      for (const kind of ["edit", "create"])
        for (const project of ["p", "other"])
          storage[draftKey("s", project, kind, id)] = JSON.stringify({
            sessionID: "s",
            project,
            id,
            pending: "original-" + id,
          });
    assert.deepEqual(
      creations("s", "p").map((x) => x.id),
      ["a", "b"],
    );
    assert.equal(
      readSession(draftKey("s", "p", "edit", "b"), "s").pending,
      "original-b",
    );
    assert.equal(readSession(draftKey("s", "p", "edit", "b"), "x"), null);
    clearBoardDrafts();
    assert.equal(creations("s", "p").length, 0);
    assert.equal(storage.other, "saved");
  } finally {
    delete globalThis.sessionStorage;
  }
});
test("suggestions skip used project keys", () => {
  assert.deepEqual(suggestProject("整理照片。剩余细节", ["PR", "PR2"]), {
    name: "整理照片",
    key: "PR3",
  });
  assert.equal(suggestProject("Witchup Hub", []).key, "WH");
});

import { boardRoute } from "../src/board-route.ts";
test("deep links keep the selected change and encode filters independently", () => {
  const route = boardRoute("demo", {
    change: "id",
    history: true,
    tag: "A & B",
    ticket: undefined,
  });
  const q = new URLSearchParams(route.split("?")[1]);
  assert.equal(q.get("change"), "id");
  assert.equal(q.get("tag"), "A & B");
  assert.equal(q.get("history"), "1");
  assert.equal(q.has("ticket"), false);
});
