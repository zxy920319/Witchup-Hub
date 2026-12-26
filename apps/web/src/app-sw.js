import { registerRoute } from "workbox-routing";
import { NetworkFirst } from "workbox-strategies";

// Only public, build-time assets. Session, feed and calendar requests never match.
const shell = [
  "/app/",
  "/app/classic/",
  "/app/calendar.js",
  "/app/runtime.js",
  "/app/calendar.css",
  "/app/192.png",
  "/app/512.png",
  "/app/manifest.webmanifest",
];
// Only a count is delivered. Never put ticket content on the lock screen.
self.addEventListener("push", event => {
  const count = Number(event.data?.json()?.count) || 1;
  event.waitUntil(self.registration.showNotification("WuMode Hub", {
    body: self.navigator.language.startsWith("zh") ? "有 "+count+" 条新通知" : count+" new notification"+(count===1?"":"s"),
    tag:"witchup-inbox",icon:"/app/192.png"
  }));
});
self.addEventListener("notificationclick", event => {
  event.notification.close();
  event.waitUntil((async()=>{
    const tabs=await self.clients.matchAll({type:"window"});
    const tab=tabs.find(c=>new URL(c.url).pathname==="/app/");
    if(tab){await tab.focus();tab.postMessage("witchup-inbox");return}
    await self.clients.openWindow("/app/#notifications");
  })());
});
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
