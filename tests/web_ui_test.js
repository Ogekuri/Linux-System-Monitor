"use strict";

// @brief Verify embedded web assets, responsive/theme CSS, PWA metadata, Service Worker, and Web Push UI behavior.
// @satisfies TST-052 TST-062 TST-069 CTN-016 CTN-020 DES-114 DES-126 DES-132 REQ-068 REQ-071 REQ-088 REQ-095 REQ-096 REQ-097 REQ-098
const fs = require("node:fs");
const path = require("node:path");
const vm = require("node:vm");
const assert = require("node:assert/strict");

const assetsDir = path.resolve(__dirname, "..", "src", "web", "assets");
const indexHtml = fs.readFileSync(path.join(assetsDir, "index.html"), "utf8");
const appJs = fs.readFileSync(path.join(assetsDir, "app.js"), "utf8");
const styleCss = fs.readFileSync(path.join(assetsDir, "style.css"), "utf8");
const swJs = fs.readFileSync(path.join(assetsDir, "sw.js"), "utf8");
const manifestJson = fs.readFileSync(path.join(assetsDir, "manifest.webmanifest"), "utf8");

// Static asset constraints: zero external URLs (CTN-016) and zero credential strings (CTN-020).
for (const [name, content] of [
  ["index.html", indexHtml],
  ["style.css", styleCss],
  ["app.js", appJs],
  ["sw.js", swJs],
  ["manifest.webmanifest", manifestJson],
]) {
  assert.ok(!/https?:\/\//i.test(content), `${name} must not reference external URLs`);
}
assert.ok(
  !/pushover-token|pushover-user|pushover_token|pushover_user|vapid_private_key/i.test(indexHtml + appJs + swJs),
  "embedded web assets must never expose pushover or VAPID private credentials"
);

// Legacy DOM identifiers + PWA/iOS metadata + theme/push controls.
assert.ok(indexHtml.includes("app-listen-addr"), "index.html must display unified listen endpoint");
assert.ok(indexHtml.includes("monitoring-body"), "index.html must include monitoring card");
assert.ok(indexHtml.includes("alert-events-body"), "index.html must include alerting card");
assert.ok(indexHtml.includes("viewport-fit=cover"), "index.html must include viewport-fit=cover for iOS safe areas");
assert.ok(indexHtml.includes('rel="manifest" href="/manifest.webmanifest"'), "index.html must link manifest.webmanifest");
assert.ok(indexHtml.includes('name="apple-mobile-web-app-capable"'), "index.html must include iOS standalone meta");
assert.ok(indexHtml.includes("apple-touch-icon-180x180.png"), "index.html must include opaque 180x180 apple-touch-icon");
assert.ok(indexHtml.includes("theme-auto") && indexHtml.includes("theme-light") && indexHtml.includes("theme-dark"), "index.html must include theme controls");
assert.ok(indexHtml.includes("push-toggle-btn") && indexHtml.includes("push-ios-guide"), "index.html must include Web Push controls");
assert.ok(appJs.includes("app-listen-addr"), "app.js must populate unified listen endpoint");
assert.ok(appJs.includes("/config.json"), "app.js must load /config.json");
assert.ok(appJs.includes("/api/v1/status"), "app.js must poll /api/v1/status");

// Theme palette, responsive breakpoints, safe-area insets, and 44px tap targets (DES-132, REQ-095, REQ-096).
assert.ok(styleCss.includes("#03142a") && styleCss.includes("#7c9bb0") && styleCss.includes("#c6d8e4"), "style.css must align with icon palette");
assert.ok(styleCss.includes("prefers-color-scheme: dark"), "style.css must support prefers-color-scheme dark mode");
assert.ok(styleCss.includes("safe-area-inset-top") && styleCss.includes("safe-area-inset-bottom"), "style.css must apply safe-area insets");
assert.ok(styleCss.includes("min-height: 44px"), "style.css must enforce >= 44px touch targets");
assert.ok(styleCss.includes("max-width: 1024px") && styleCss.includes("max-width: 640px"), "style.css must include tablet and phone breakpoints");

const parsedManifest = JSON.parse(manifestJson);
assert.equal(parsedManifest.display, "standalone");
assert.ok(Array.isArray(parsedManifest.icons) && parsedManifest.icons.some((i) => i.purpose === "maskable"));

function createFakeElement(tag) {
  const classes = new Set();
  const attrs = new Map();
  const listeners = new Map();
  return {
    tagName: tag || "div",
    textContent: "",
    className: "",
    disabled: false,
    style: {},
    children: [],
    attrs,
    classList: {
      add(cls) {
        classes.add(cls);
      },
      remove(cls) {
        classes.delete(cls);
      },
      contains(cls) {
        return classes.has(cls);
      },
    },
    setAttribute(name, value) {
      attrs.set(name, String(value));
    },
    getAttribute(name) {
      return attrs.get(name);
    },
    addEventListener(event, handler) {
      listeners.set(event, handler);
    },
    async click() {
      const fn = listeners.get("click");
      if (fn) {
        return fn();
      }
      return undefined;
    },
    appendChild(child) {
      this.children.push(child);
      return child;
    },
  };
}

async function runAppScenario(configPayload, statusResponder, extraEnv) {
  const env = extraEnv || {};
  const elements = new Map();
  const byId = (id) => {
    if (!elements.has(id)) {
      elements.set(id, createFakeElement("span"));
    }
    return elements.get(id);
  };

  const docEl = createFakeElement("html");
  let domReadyHandler = null;
  const fetchCalls = [];
  const intervals = [];

  const sandbox = {
    Date,
    Number,
    Math,
    Array,
    String,
    Error,
    Set,
    Uint8Array,
    atob: (str) => Buffer.from(str, "base64").toString("binary"),
    setInterval(fn, ms) {
      intervals.push({ fn, ms });
      return intervals.length;
    },
    document: {
      documentElement: docEl,
      getElementById: byId,
      createElement: (tag) => createFakeElement(tag),
      addEventListener(event, handler) {
        if (event === "DOMContentLoaded") {
          domReadyHandler = handler;
        }
      },
    },
    fetch: async (url, opts) => {
      fetchCalls.push({ url, opts });
      if (url === "/config.json") {
        return {
          ok: true,
          status: 200,
          json: async () => configPayload,
        };
      }
      return statusResponder(url, opts);
    },
    ...env,
  };

  vm.runInNewContext(appJs, sandbox, { filename: "app.js" });
  assert.equal(typeof domReadyHandler, "function", "app.js must register DOMContentLoaded listener");
  await domReadyHandler();
  return { elements, docEl, fetchCalls, intervals };
}

async function main() {
  const sampleStatus = {
    timestamp: "2026-12-15T12:00:00Z",
    application: {
      program: "systemmonitor",
      version: "0.2.0",
      pid: 4242,
      pid_file: "/tmp/systemmonitor.pid",
      uptime_seconds: 125,
      reload_count: 1,
      soft_restart_count: 0,
      listen_address: "0.0.0.0:8080",
    },
    threads: [
      { id: "http-server", name: "HTTP Server", implemented: true, state: "running", restarts: 0, detail: "ok" },
      { id: "rest-server", name: "REST API Server", implemented: true, state: "running", restarts: 0, detail: "ok" },
      { id: "monitoring", name: "Monitoring", implemented: true, state: "running", restarts: 0, detail: "polling every 15s (systemctl: enabled)" },
      { id: "alerting", name: "Alerting", implemented: true, state: "running", restarts: 0, detail: "alerting enabled (pushover: configured, web-push: enabled)" },
    ],
    monitoring: {
      poll_interval_sec: 15,
      active_modules: 1,
      dropped_samples: 0,
      updated_at: "2026-12-15T12:00:00Z",
      modules: [
        {
          name: "systemctl",
          enabled: true,
          check_count: 5,
          error_count: 0,
          last_sample: {
            module: "systemctl",
            key: "systemctl:system",
            healthy: false,
            state: "degraded",
            detail: "systemd state: degraded (failed units: nginx.service)",
            failed_units: ["nginx.service"],
            checked_at: "2026-12-15T12:00:00Z",
            duration_ms: 9,
          },
        },
      ],
    },
    alerting: {
      enabled: true,
      pushover_configured: true,
      pushover_priority: 1,
      web_push_enabled: true,
      web_push_subscribers: 2,
      fail_threshold: 3,
      recovery_threshold: 2,
      cooldown_sec: 300,
      repeat_interval_sec: 3600,
      max_notifications_per_hour: 20,
      notifications_last_hour: 1,
      active_alerts: 1,
      last_delivery_status: "sent",
      last_delivery_at: "2026-12-15T12:00:00Z",
      alerts: [
        {
          key: "systemctl:system",
          module: "systemctl",
          state: "firing",
          last_sample_state: "degraded",
          consecutive_failures: 3,
          consecutive_recoveries: 0,
          notified_firing: true,
          last_transition_at: "2026-12-15T12:00:00Z",
        },
      ],
      recent_events: [
        {
          timestamp: "2026-12-15T12:00:00Z",
          key: "systemctl:system",
          module: "systemctl",
          type: "firing",
          sample_state: "degraded",
          delivery_status: "sent",
          channels: "pushover,webpush",
          detail: "systemd state: degraded (failed units: nginx.service)",
        },
      ],
    },
    system: {
      hostname: "linux-host",
      uptime_seconds: 3600,
      load: { load1: 0.25, load5: 0.2, load15: 0.15 },
      cpu: { cores: 4, usage_percent: 12.5, user_percent: 10.0, system_percent: 2.5, idle_percent: 87.5 },
      memory: {
        total_bytes: 8 * 1024 * 1024 * 1024,
        available_bytes: 4 * 1024 * 1024 * 1024,
        used_bytes: 4 * 1024 * 1024 * 1024,
        used_percent: 50.0,
        swap_total_bytes: 0,
        swap_used_bytes: 0,
        swap_used_percent: 0,
      },
    },
  };

  // Scenario 1: empty restBaseUrl polls relative same-origin "/api/v1/status".
  const okRun = await runAppScenario(
    { restBaseUrl: "", refreshIntervalMs: 2000 },
    async () => ({ ok: true, status: 200, json: async () => sampleStatus })
  );
  assert.equal(okRun.fetchCalls.length, 2, "must fetch /config.json then /api/v1/status");
  assert.equal(okRun.fetchCalls[0].url, "/config.json");
  assert.equal(okRun.fetchCalls[1].url, "/api/v1/status");
  assert.equal(okRun.elements.get("connection-status").textContent, "Connected");
  assert.ok(okRun.elements.get("error-banner").classList.contains("hidden"));
  assert.equal(okRun.elements.get("app-listen-addr").textContent, "0.0.0.0:8080");
  assert.equal(okRun.elements.get("threads-body").children.length, 4);
  assert.equal(okRun.elements.get("monitoring-poll-interval").textContent, "15s");
  assert.equal(okRun.elements.get("monitoring-active-modules").textContent, "1");
  assert.equal(okRun.elements.get("monitoring-body").children.length, 1);
  assert.equal(okRun.elements.get("monitoring-body").children[0].children[0].textContent, "systemctl");
  assert.equal(okRun.elements.get("alerting-enabled").textContent, "enabled");
  assert.equal(okRun.elements.get("alerting-pushover-status").textContent, "configured");
  assert.equal(okRun.elements.get("alerting-webpush-status").textContent, "enabled (2 subscribed)");
  assert.equal(okRun.elements.get("alerting-active-count").textContent, "1");
  assert.equal(okRun.elements.get("alerting-rate-usage").textContent, "1 / 20 per hour");
  assert.equal(okRun.elements.get("alerts-body").children.length, 1);
  assert.equal(okRun.elements.get("alert-events-body").children.length, 1);

  // Scenario 2: trailing slash restBaseUrl ("/") normalizes cleanly to "/api/v1/status".
  const slashRun = await runAppScenario(
    { restBaseUrl: "/", refreshIntervalMs: 1500 },
    async () => ({ ok: true, status: 200, json: async () => sampleStatus })
  );
  assert.equal(slashRun.fetchCalls[1].url, "/api/v1/status");

  // Scenario 3: HTTP 503 failure surfaces clear same-origin path in error banner.
  const errRun = await runAppScenario(
    { restBaseUrl: "", refreshIntervalMs: 2000 },
    async () => ({ ok: false, status: 503, json: async () => ({ error: "worker rest-server unavailable" }) })
  );
  assert.equal(errRun.fetchCalls[1].url, "/api/v1/status");
  assert.equal(errRun.elements.get("connection-status").textContent, "Disconnected");
  assert.ok(!errRun.elements.get("error-banner").classList.contains("hidden"));
  assert.equal(
    errRun.elements.get("error-banner").textContent,
    "REST API unreachable (/api/v1/status): HTTP 503"
  );

  // Scenario 4: Theme auto-detection, live prefers-color-scheme updates, and manual localStorage override (REQ-095).
  const storageMap = new Map();
  let mqChangeHandler = null;
  const darkMQ = {
    matches: false,
    addEventListener(ev, fn) {
      if (ev === "change") mqChangeHandler = fn;
    },
  };
  const themeRun = await runAppScenario(
    { restBaseUrl: "", refreshIntervalMs: 2000 },
    async () => ({ ok: true, status: 200, json: async () => sampleStatus }),
    {
      localStorage: {
        getItem: (k) => (storageMap.has(k) ? storageMap.get(k) : null),
        setItem: (k, v) => storageMap.set(k, String(v)),
      },
      window: {
        isSecureContext: true,
        matchMedia: (q) => (q.includes("prefers-color-scheme: dark") ? darkMQ : { matches: false }),
      },
    }
  );
  assert.equal(themeRun.docEl.getAttribute("data-theme"), "light");
  assert.equal(themeRun.elements.get("meta-theme-color").getAttribute("content"), "#f2f6fa");

  // OS switches to dark while in auto mode -> UI follows immediately.
  darkMQ.matches = true;
  mqChangeHandler();
  assert.equal(themeRun.docEl.getAttribute("data-theme"), "dark");
  assert.equal(themeRun.elements.get("meta-theme-color").getAttribute("content"), "#03142a");

  // Manual override to light persists to localStorage and ignores further OS theme flips.
  await themeRun.elements.get("theme-light").click();
  assert.equal(storageMap.get("systemmonitor-theme-mode"), "light");
  assert.equal(themeRun.docEl.getAttribute("data-theme"), "light");
  assert.equal(themeRun.elements.get("theme-light").getAttribute("aria-pressed"), "true");
  darkMQ.matches = true;
  mqChangeHandler();
  assert.equal(themeRun.docEl.getAttribute("data-theme"), "light");

  // Scenario 5: Web Push registration, subscribe/unsubscribe flow, and iOS non-standalone guide (REQ-097, REQ-098).
  let currentSub = null;
  const fakeSub = {
    endpoint: "https://push.example.test/sub-ui",
    toJSON: () => ({
      endpoint: "https://push.example.test/sub-ui",
      keys: { p256dh: "BFakeKey", auth: "FakeAuth" },
    }),
    unsubscribe: async () => {
      currentSub = null;
      return true;
    },
  };
  let swRegisteredPath = "";
  const pushRun = await runAppScenario(
    { restBaseUrl: "", refreshIntervalMs: 2000 },
    async (url, opts) => {
      if (url === "/api/v1/status") {
        return { ok: true, status: 200, json: async () => sampleStatus };
      }
      if (url === "/api/v1/push/config") {
        return {
          ok: true,
          status: 200,
          json: async () => ({ enabled: true, publicKey: "BEl62iUYgUivxIkv69yViEuiBIa-Ib9-SkvMeAtA3LFgDzkrxZJjSgSnfckjBJuBkr3qBUYIHBQFLXYp5Nksh8U", subject: "mailto:systemmonitor@localhost", subscriberCount: 0 }),
        };
      }
      if (url === "/api/v1/push/subscribe" && opts && opts.method === "POST") {
        return { ok: true, status: 200, json: async () => ({ status: "subscribed", subscriberCount: 1 }) };
      }
      if (url === "/api/v1/push/unsubscribe" && opts && opts.method === "POST") {
        return { ok: true, status: 200, json: async () => ({ status: "unsubscribed", removed: true, subscriberCount: 0 }) };
      }
      return { ok: false, status: 404, json: async () => ({}) };
    },
    {
      window: {
        isSecureContext: true,
        matchMedia: () => ({ matches: false }),
      },
      navigator: {
        userAgent: "Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X)",
        standalone: false,
        serviceWorker: {
          register: async (scriptPath) => {
            swRegisteredPath = scriptPath;
            return {
              pushManager: {
                getSubscription: async () => currentSub,
                subscribe: async (opts) => {
                  assert.equal(opts.userVisibleOnly, true);
                  assert.ok(opts.applicationServerKey instanceof Uint8Array);
                  currentSub = fakeSub;
                  return fakeSub;
                },
              },
            };
          },
        },
      },
      Notification: {
        permission: "granted",
        requestPermission: async () => "granted",
      },
    }
  );
  assert.equal(swRegisteredPath, "/sw.js");
  assert.ok(!pushRun.elements.get("push-ios-guide").classList.contains("hidden"), "iOS non-standalone must show Add-to-Home-Screen guide");
  assert.equal(pushRun.elements.get("push-toggle-btn").textContent, "Enable Web Push");

  await pushRun.elements.get("push-toggle-btn").click();
  assert.equal(pushRun.elements.get("push-toggle-btn").textContent, "Disable Web Push");
  assert.ok(pushRun.fetchCalls.some((c) => c.url === "/api/v1/push/subscribe"));

  await pushRun.elements.get("push-toggle-btn").click();
  assert.equal(pushRun.elements.get("push-toggle-btn").textContent, "Enable Web Push");
  assert.ok(pushRun.fetchCalls.some((c) => c.url === "/api/v1/push/unsubscribe"));

  // Scenario 6: Foreground fallback notifications deduplicate initial + repeated events (REQ-098).
  const emittedNotifs = [];
  function FakeNotification(title, opts) {
    emittedNotifs.push({ title, opts });
  }
  FakeNotification.permission = "granted";
  let pollTurn = 0;
  const fgRun = await runAppScenario(
    { restBaseUrl: "", refreshIntervalMs: 2000 },
    async () => {
      pollTurn += 1;
      const clone = JSON.parse(JSON.stringify(sampleStatus));
      if (pollTurn >= 2) {
        clone.alerting.recent_events.unshift({
          timestamp: "2026-12-15T12:05:00Z",
          key: "systemctl:system",
          module: "systemctl",
          type: "resolved",
          sample_state: "running",
          delivery_status: "sent",
          detail: "systemd state: running",
        });
      }
      return { ok: true, status: 200, json: async () => clone };
    },
    {
      Notification: FakeNotification,
    }
  );
  // Initial poll seeded existing event => 0 notifications.
  assert.equal(emittedNotifs.length, 0);
  // Second poll introduces a new event => 1 foreground notification.
  const pollIntervalFn = fgRun.intervals[1].fn;
  await pollIntervalFn();
  assert.equal(emittedNotifs.length, 1);
  assert.ok(emittedNotifs[0].title.includes("RESOLVED"));
  // Third poll with identical event => deduplicated (still 1).
  await pollIntervalFn();
  assert.equal(emittedNotifs.length, 1);

  // Scenario 7: Execute sw.js in isolated VM verifying install, activate, push, and notificationclick (REQ-098).
  const swListeners = new Map();
  const shownNotifications = [];
  let focused = false;
  let openedUrl = "";
  let skipWaitingCalled = false;
  let claimCalled = false;
  const swSelf = {
    addEventListener(type, fn) {
      swListeners.set(type, fn);
    },
    skipWaiting() {
      skipWaitingCalled = true;
    },
    registration: {
      showNotification: async (title, opts) => {
        shownNotifications.push({ title, opts });
      },
    },
    clients: {
      claim: async () => {
        claimCalled = true;
      },
      matchAll: async () => [],
      openWindow: async (url) => {
        openedUrl = url;
      },
    },
  };
  vm.runInNewContext(swJs, { self: swSelf, console }, { filename: "sw.js" });

  swListeners.get("install")();
  assert.equal(skipWaitingCalled, true);

  let waitPromise = null;
  swListeners.get("activate")({ waitUntil: (p) => { waitPromise = p; } });
  await waitPromise;
  assert.equal(claimCalled, true);

  swListeners.get("push")({
    data: {
      json: () => ({ title: "[ALERT] node-1", body: "systemd degraded", tag: "sysmon:1", url: "/" }),
    },
    waitUntil: (p) => { waitPromise = p; },
  });
  await waitPromise;
  assert.equal(shownNotifications.length, 1);
  assert.equal(shownNotifications[0].title, "[ALERT] node-1");
  assert.equal(shownNotifications[0].opts.icon, "/icons/icon-192x192.png");

  let closed = false;
  swListeners.get("notificationclick")({
    notification: {
      close: () => { closed = true; },
      data: { url: "/" },
    },
    waitUntil: (p) => { waitPromise = p; },
  });
  await waitPromise;
  assert.equal(closed, true);
  assert.equal(openedUrl, "/");

  // Also test focusing an existing window client on notificationclick.
  swSelf.clients.matchAll = async () => [{ focus: async () => { focused = true; } }];
  swListeners.get("notificationclick")({
    notification: { close: () => {}, data: { url: "/" } },
    waitUntil: (p) => { waitPromise = p; },
  });
  await waitPromise;
  assert.equal(focused, true);
}

main().catch((err) => {
  console.error(err);
  process.exit(1);
});
