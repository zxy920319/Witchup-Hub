import { fileURLToPath } from "node:url";
import { build } from "vite";

const source = new URL("../src/", import.meta.url);
const preview = new URL("../calendar-dist/", import.meta.url);
await build({
  configFile: false,
  publicDir: false,
  define: { "process.env.NODE_ENV": '"production"' },
  build: {
    outDir: fileURLToPath(preview),
    emptyOutDir: true,
    rolldownOptions: { output: { chunkFileNames: chunk => chunk.isDynamicEntry ? "assets/g6.js" : "assets/runtime.js" } },
    lib: {
      entry: fileURLToPath(new URL("calendar.tsx", source)),
      formats: ["es"],
      fileName: () => "assets/calendar.js",
      cssFileName: "calendar",
    },
  },
});
await import("./pwa.mjs");
console.log("Built Witchup Hub PWA.");
