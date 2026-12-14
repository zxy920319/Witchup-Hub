// Synthetic rows from the pre-retirement exportFixture. Never use a live DB.
// Rebuild via the frozen schema so every checksum and foreign key is exercised.
import { readFileSync, writeFileSync } from "node:fs";
import { backup, DatabaseSync } from "node:sqlite";
import {
  migrations,
  migrate,
} from "../../internal/adapters/legacy/sqlite/store.ts";
import { withRestoreActivitySuppressed } from "../../internal/adapters/legacy/sqlite/mutation-audit.ts";

const path = process.argv[2];
const db = new DatabaseSync(":memory:");
const tables = JSON.parse(
  readFileSync(new URL("./testdata/rows.json", import.meta.url), "utf8"),
  (_, value) => (value?.bytes ? Buffer.from(value.bytes, "base64") : value),
);
try {
  migrate(db, migrations);
  db.exec("PRAGMA foreign_keys=OFF");
  withRestoreActivitySuppressed(db, () => {
    for (const [name, rows] of Object.entries(tables)) {
      if (!/^[a-z_]+$/.test(name)) throw Error("table");
      const insert = db.prepare(
        "INSERT INTO " +
          name +
          " VALUES (" +
          rows[0].map(() => "?").join(",") +
          ")",
      );
      for (const row of rows) insert.run(...row);
    }
  });
  db.exec("PRAGMA foreign_keys=ON");
  if (db.prepare("PRAGMA foreign_key_check").get())
    throw Error("fixture has dangling references");
  await backup(db, path);
  const bytes = readFileSync(path);
  const offset = bytes.indexOf(
    db.prepare("SELECT content FROM attachments").get().content,
  );
  if (offset < 0) throw Error("fixture image not found");
  bytes[offset] ^= 1;
  writeFileSync(path + ".blob", bytes, { flag: "wx", mode: 0o600 });
  db.prepare("UPDATE projects SET description=?").run("acb_" + "a".repeat(64));
  await backup(db, path + ".credential");
  db.exec(
    "UPDATE projects SET description=''; UPDATE tickets SET record=json_set(record,'$.parent_ticket_id','missing') WHERE json_extract(record,'$.parent_ticket_id') IS NOT NULL",
  );
  await backup(db, path + ".parent");
} finally {
  db.close();
}
