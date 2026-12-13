import { registerRoute } from "workbox-routing";
import { NetworkFirst } from "workbox-strategies";

// Only public, build-time assets. Session, feed and calendar requests never match.
const shell = [
  "/app/",
  "/app/calendar.js",
  "/app/calendar.css",
  "/app/192.png",
  "/app/512.png",
  "/app/manifest.webmanifest",
];
const cacheName = "witchup-shell-v1";
self.addEventListener("install", (event) => {
  event.waitUntil(caches.open(cacheName).then((cache) => cache.addAll(shell)));
});
self.addEventListener("activate", (event) =>
  event.waitUntil(self.clients.claim()),
);
registerRoute(
  ({ url, sameOrigin }) =>
    sameOrigin && !url.search && shell.includes(url.pathname),
  new NetworkFirst({ cacheName }),
);
