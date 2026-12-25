/**
 * @brief Service Worker handling app-shell precaching, fetch caching strategies, background Web Push alerts, and notification clicks.
 * @details Precaches relative app-shell and iOS touch-icon assets with no-cache same-origin credentialed fetches, prunes obsolete caches on activate, bypasses API and config.json requests, applies network-first for HTML/CSS/JS/manifest and cache-first with background refresh for immutable icons, and resolves notification click targets against self.registration.scope for subpath reverse-proxy compatibility.
 * @satisfies PRJ-013 CTN-016 DES-114 DES-130 REQ-097 REQ-098 REQ-164
 */
"use strict";

const CACHE_NAME = "systemmonitor-shell-v1";
const SHELL_ASSETS = [
  "./",
  "./index.html",
  "./style.css",
  "./app.js",
  "./manifest.webmanifest",
  "./apple-touch-icon.png",
  "./icons/apple-touch-icon-180x180.png",
  "./icons/icon-192x192.png",
  "./icons/icon-72x72.png",
];

/**
 * @brief Determine whether a request pathname targets a dynamic API or runtime config endpoint that must bypass SW caching.
 * @param {string} pathname Request URL pathname.
 * @return {boolean} True when the request must go directly to the network.
 * @satisfies DES-130 REQ-098
 */
function isBypassPath(pathname) {
  return (
    pathname.includes("/api/") ||
    pathname.endsWith("/api") ||
    pathname.endsWith("/config.json")
  );
}

/**
 * @brief Determine whether a request pathname targets an immutable icon or favicon asset.
 * @param {string} pathname Request URL pathname.
 * @return {boolean} True for /icons/*, favicon.ico, and apple-touch-icon*.png paths.
 * @satisfies DES-130 REQ-097 REQ-098
 */
function isImmutableIconPath(pathname) {
  return (
    pathname.includes("/icons/") ||
    pathname.endsWith("/favicon.ico") ||
    /\/apple-touch-icon[^/]*\.png$/.test(pathname)
  );
}

/**
 * @brief Determine whether a request pathname targets a network-first app-shell asset.
 * @param {string} pathname Request URL pathname.
 * @return {boolean} True for root HTML, CSS, JS, or manifest assets.
 * @satisfies DES-130 REQ-098
 */
function isShellAssetPath(pathname) {
  return (
    pathname.endsWith("/") ||
    pathname.endsWith("/index.html") ||
    pathname.endsWith("/style.css") ||
    pathname.endsWith("/app.js") ||
    pathname.endsWith("/manifest.webmanifest")
  );
}

/**
 * @brief Resolve a notification target URL relative to the Service Worker registration scope.
 * @param {string} rawPath Relative or root target path from a notification payload.
 * @return {string} Scope-resolved absolute URL or normalized relative path.
 * @satisfies REQ-097 REQ-098
 */
function resolveScopeUrl(rawPath) {
  const normalized = !rawPath || rawPath === "/" ? "./" : rawPath;
  const scope =
    self.registration && typeof self.registration.scope === "string" && self.registration.scope
      ? self.registration.scope
      : self.location && typeof self.location.href === "string"
        ? self.location.href
        : "";
  if (scope && typeof self.URL === "function") {
    try {
      return new self.URL(normalized, scope).href;
    } catch {
      return normalized;
    }
  }
  return normalized;
}

self.addEventListener("install", function (event) {
  if (
    event &&
    typeof event.waitUntil === "function" &&
    self.caches &&
    typeof self.caches.open === "function" &&
    typeof self.fetch === "function"
  ) {
    event.waitUntil(
      self.caches
        .open(CACHE_NAME)
        .then(function (cache) {
          return Promise.all(
            SHELL_ASSETS.map(function (asset) {
              return self
                .fetch(asset, { cache: "no-cache", credentials: "same-origin" })
                .then(function (response) {
                  if (response && response.ok) {
                    return cache.put(asset, response.clone());
                  }
                  return undefined;
                })
                .catch(function () {
                  return undefined;
                });
            })
          );
        })
        .then(function () {
          return self.skipWaiting();
        })
    );
    return;
  }
  self.skipWaiting();
});

self.addEventListener("activate", function (event) {
  const cleanup =
    self.caches && typeof self.caches.keys === "function"
      ? self.caches.keys().then(function (keys) {
          return Promise.all(
            keys
              .filter(function (key) {
                return key !== CACHE_NAME;
              })
              .map(function (key) {
                return self.caches.delete(key);
              })
          );
        })
      : Promise.resolve();

  event.waitUntil(
    cleanup.then(function () {
      return self.clients.claim();
    })
  );
});

self.addEventListener("fetch", function (event) {
  if (!event || !event.request || event.request.method !== "GET") {
    return;
  }
  if (!self.caches || typeof self.caches.open !== "function" || typeof self.fetch !== "function") {
    return;
  }

  const req = event.request;
  let reqUrl = null;
  if (typeof self.URL === "function") {
    try {
      const base = self.location && self.location.href ? self.location.href : undefined;
      reqUrl = new self.URL(req.url, base);
    } catch {
      return;
    }
  } else {
    return;
  }

  if (self.location && self.location.origin && reqUrl.origin !== self.location.origin) {
    return;
  }
  if (isBypassPath(reqUrl.pathname)) {
    return;
  }

  if (isImmutableIconPath(reqUrl.pathname)) {
    event.respondWith(
      self.caches.open(CACHE_NAME).then(function (cache) {
        return cache.match(req).then(function (cached) {
          const refreshPromise = self
            .fetch(req)
            .then(function (networkResp) {
              if (networkResp && networkResp.ok) {
                cache.put(req, networkResp.clone());
              }
              return networkResp;
            })
            .catch(function () {
              return cached;
            });
          if (cached) {
            if (typeof event.waitUntil === "function") {
              event.waitUntil(refreshPromise);
            }
            return cached;
          }
          return refreshPromise;
        });
      })
    );
    return;
  }

  if (req.mode === "navigate" || isShellAssetPath(reqUrl.pathname)) {
    event.respondWith(
      self.caches.open(CACHE_NAME).then(function (cache) {
        return self
          .fetch(req)
          .then(function (networkResp) {
            if (networkResp && networkResp.ok) {
              cache.put(req, networkResp.clone());
            }
            return networkResp;
          })
          .catch(function () {
            return cache.match(req).then(function (cached) {
              if (cached) {
                return cached;
              }
              if (req.mode === "navigate") {
                return cache.match("./index.html").then(function (indexCached) {
                  return indexCached || cache.match("./");
                });
              }
              return undefined;
            });
          });
      })
    );
  }
});

self.addEventListener("push", function (event) {
  let payload = {
    title: "Linux System Monitor",
    body: "System alert received.",
    tag: "systemmonitor-alert",
    url: "./",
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
      icon: "./icons/icon-192x192.png",
      badge: "./icons/icon-72x72.png",
      renotify: true,
      data: { url: payload.url || "./" },
    })
  );
});

self.addEventListener("notificationclick", function (event) {
  event.notification.close();
  const rawTarget =
    event.notification &&
    event.notification.data &&
    typeof event.notification.data.url === "string" &&
    event.notification.data.url
      ? event.notification.data.url
      : "./";
  const targetUrl = resolveScopeUrl(rawTarget);

  event.waitUntil(
    self.clients.matchAll({ type: "window", includeUncontrolled: true }).then(function (clientList) {
      for (const client of clientList) {
        if (typeof client.focus === "function") {
          return client.focus();
        }
      }
      if (typeof self.clients.openWindow === "function") {
        return self.clients.openWindow(targetUrl);
      }
      return undefined;
    })
  );
});
