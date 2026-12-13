import { readFile, writeFile, cp } from "node:fs/promises";
import { fileURLToPath } from "node:url";
import sharp from "sharp";
import { build } from "vite";

const out = new URL("../calendar-dist/", import.meta.url);
const src = new URL("../src/", import.meta.url);
const page = (await readFile(new URL("calendar.html", src), "utf8"))
  .replace(
    "<title>",
    '<link rel="manifest" href="/app/manifest.webmanifest"><link rel="apple-touch-icon" href="/app/192.png"><meta name="theme-color" content="#6142b8"><title>',
  )
  .replaceAll('"/calendar.', '"/app/calendar.');
await writeFile(new URL("index.html", out), page);
const styles = await Promise.all(
  ["calendar.css", "owner-board.css"].map((name) =>
    readFile(new URL(name, src), "utf8"),
  ),
);
await writeFile(
  new URL("calendar.css", out),
  "@scope (:root:not(:has(.project-board))) {\n" +
    styles[0].replaceAll(":root", ":scope") +
    "\n}\n" +
    styles[1],
);
await cp(new URL("app.webmanifest", src), new URL("manifest.webmanifest", out));
const logo = await readFile(
  new URL("../../../assets/witchup-hub.svg", import.meta.url),
  "utf8",
);
for (const size of [192, 512]) {
  const scale = size / 128;
  await sharp(Buffer.from(logo), { density: Math.ceil(72 * scale) })
    .extract({
      left: 0,
      top: 0,
      width: Math.round(96 * scale),
      height: Math.round(96 * scale),
    })
    .extend({
      top: size / 8,
      bottom: size / 8,
      left: size / 8,
      right: size / 8,
      background: "#fff",
    })
    .flatten({ background: "#fff" })
    .png()
    .toFile(fileURLToPath(new URL(size + ".png", out)));
}
await build({
  configFile: false,
  publicDir: false,
  define: { "process.env.NODE_ENV": '"production"' },
  build: {
    outDir: fileURLToPath(out),
    emptyOutDir: false,
    lib: {
      entry: fileURLToPath(new URL("app-sw.js", src)),
      name: "WitchupWorker",
      formats: ["iife"],
      fileName: () => "sw.js",
    },
  },
});
