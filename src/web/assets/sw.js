/**
 * @brief Service Worker handling background Web Push alerts and notification clicks.
 * @details Activates immediately, parses encrypted Web Push JSON payloads, displays system notifications, and focuses or opens the dashboard on click.
 * @satisfies PRJ-013 CTN-016 DES-114 DES-130 REQ-098
 */
"use strict";

self.addEventListener("install", function () {
  self.skipWaiting();
});

self.addEventListener("activate", function (event) {
  event.waitUntil(self.clients.claim());
});

self.addEventListener("push", function (event) {
  let payload = {
    title: "Linux System Monitor",
    body: "System alert received.",
    tag: "systemmonitor-alert",
    url: "/",
  };

  if (event.data) {
    try {
      const parsed = event.data.json();
      if (parsed && typeof parsed === "object") {
        payload = {
          title: typeof parsed.title === "string" && parsed.title ? parsed.title : payload.title,
          body: typeof parsed.body === "string" && parsed.body ? parsed.body : payload.body,
          tag: typeof parsed.tag === "string" && parsed.tag ? parsed.tag : payload.tag,
          url: typeof parsed.url === "string" && parsed.url ? parsed.url : payload.url,
        };
      }
    } catch {
      const rawText = typeof event.data.text === "function" ? event.data.text() : "";
      if (rawText) {
        payload.body = rawText;
      }
    }
  }

  event.waitUntil(
    self.registration.showNotification(payload.title, {
      body: payload.body,
      tag: payload.tag,
      icon: "/icons/icon-192x192.png",
      badge: "/icons/icon-72x72.png",
      renotify: true,
      data: { url: payload.url || "/" },
    })
  );
});

self.addEventListener("notificationclick", function (event) {
  event.notification.close();
  const targetPath =
    event.notification &&
    event.notification.data &&
    typeof event.notification.data.url === "string" &&
    event.notification.data.url
      ? event.notification.data.url
      : "/";

  event.waitUntil(
    self.clients.matchAll({ type: "window", includeUncontrolled: true }).then(function (clientList) {
      for (const client of clientList) {
        if (typeof client.focus === "function") {
          return client.focus();
        }
      }
      if (typeof self.clients.openWindow === "function") {
        return self.clients.openWindow(targetPath);
      }
      return undefined;
    })
  );
});
