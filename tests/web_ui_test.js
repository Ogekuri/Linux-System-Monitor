"use strict";

// @brief Verify embedded web assets, interactive history histogram, responsive/theme CSS, PWA metadata, Service Worker, reverse-proxy auth banner, and Web Push UI behavior.
// @satisfies TST-052 TST-062 TST-069 TST-079 TST-081 TST-084 TST-101 TST-104 PRJ-018 PRJ-019 PRJ-024 CTN-016 CTN-020 DES-114 DES-126 DES-132 DES-141 DES-142 DES-148 DES-168 REQ-068 REQ-071 REQ-088 REQ-095 REQ-096 REQ-097 REQ-098 REQ-114 REQ-115 REQ-116 REQ-117 REQ-122 REQ-132 REQ-157 REQ-162 REQ-163 REQ-164
const fs = require("node:fs");
const path = require("node:path");
const vm = require("node:vm");
const assert = require("node:assert/strict");
const { URL } = require("node:url");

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

// Legacy DOM identifiers + PWA/iOS metadata + theme/push controls + mobile bottom tabs + dashboard hero + enhanced chart controls.
assert.ok(indexHtml.includes("app-listen-addr"), "index.html must display unified listen endpoint");
assert.ok(indexHtml.includes("monitoring-body"), "index.html must include monitoring card");
assert.ok(indexHtml.includes("alert-events-body"), "index.html must include alerting card");
assert.ok(indexHtml.includes("viewport-fit=cover"), "index.html must include viewport-fit=cover for iOS safe areas");
assert.ok(indexHtml.includes('rel="manifest" href="./manifest.webmanifest" crossorigin="use-credentials"'), "index.html must link relative ./manifest.webmanifest with use-credentials");
assert.ok(indexHtml.includes('rel="icon" href="./favicon.ico" sizes="any"'), "index.html must link relative ./favicon.ico");
assert.ok(indexHtml.includes('rel="icon" type="image/png" sizes="32x32" href="./icons/icon-32x32.png"'), "index.html must link relative 32x32 icon");
assert.ok(indexHtml.includes('rel="icon" type="image/png" sizes="16x16" href="./icons/icon-16x16.png"'), "index.html must link relative 16x16 icon");
assert.ok(!indexHtml.includes('sizes="192x192"'), "index.html must omit transparent 192x192 <link rel=icon> from <head>");
assert.ok(!indexHtml.includes("?v=2"), "index.html must not contain ?v=2 query strings");
assert.ok(indexHtml.includes('name="apple-mobile-web-app-capable"'), "index.html must include iOS standalone meta");
assert.ok(indexHtml.includes('rel="apple-touch-icon" href="./icons/apple-touch-icon-180x180.png"'), "index.html must include default un-sized relative apple-touch-icon link");
assert.ok(indexHtml.includes('rel="apple-touch-icon-precomposed" sizes="180x180" href="./icons/apple-touch-icon-180x180.png"'), "index.html must include 180x180 apple-touch-icon-precomposed link");
assert.ok(
  indexHtml.includes('rel="apple-touch-icon" sizes="180x180" href="./icons/apple-touch-icon-180x180.png"') &&
  indexHtml.includes('rel="apple-touch-icon" sizes="167x167" href="./icons/apple-touch-icon-167x167.png"') &&
  indexHtml.includes('rel="apple-touch-icon" sizes="152x152" href="./icons/apple-touch-icon-152x152.png"') &&
  indexHtml.includes('rel="apple-touch-icon" sizes="120x120" href="./icons/apple-touch-icon-120x120.png"'),
  "index.html must include clean relative sized iOS apple-touch-icon links"
);
assert.ok(indexHtml.includes('src="./icons/icon-72x72.png"'), "index.html brand icon must use relative ./icons/icon-72x72.png");
assert.ok(indexHtml.includes('<script src="./app.js" defer></script>'), "index.html must load relative ./app.js");
const headMatch = indexHtml.match(/<head>([\s\S]*?)<\/head>/i);
assert.ok(headMatch, "index.html must contain a <head> block");
const headHtml = headMatch[1];
const manifestIdx = headHtml.indexOf('<link rel="manifest"');
const touchIconIdx = headHtml.indexOf('<link rel="apple-touch-icon"');
const precomposedIdx = headHtml.indexOf('<link rel="apple-touch-icon-precomposed"');
const lastTouchIconIdx = headHtml.lastIndexOf('<link rel="apple-touch-icon"');
const inlineScriptIdx = headHtml.indexOf("<script>");
const stylesheetIdx = headHtml.indexOf('<link rel="stylesheet" href="./style.css">');
assert.ok(manifestIdx >= 0 && touchIconIdx >= 0 && precomposedIdx >= 0 && inlineScriptIdx >= 0 && stylesheetIdx >= 0, "index.html <head> must contain manifest, apple-touch-icon, apple-touch-icon-precomposed, pre-paint script, and relative stylesheet");
assert.ok(manifestIdx < inlineScriptIdx, '<link rel="manifest"> must appear before inline <script> inside <head>');
assert.ok(lastTouchIconIdx < inlineScriptIdx && precomposedIdx < inlineScriptIdx, 'all <link rel="apple-touch-icon*"> tags must appear before inline <script> inside <head>');
assert.ok(inlineScriptIdx < stylesheetIdx, 'inline pre-paint <script> must appear before <link rel="stylesheet"> inside <head>');
assert.ok(!/rel="apple-touch-icon[^"]*"[^>]*href="data:/i.test(headHtml), "apple-touch-icon links must not use data: URIs");
assert.ok(indexHtml.includes("systemmonitor-theme-mode") && indexHtml.includes("systemmonitor_theme_mode"), "index.html must include pre-paint dual-storage theme initialization");
assert.ok(indexHtml.includes("theme-auto") && indexHtml.includes("theme-light") && indexHtml.includes("theme-dark"), "index.html must include theme controls");
assert.ok(indexHtml.includes("push-toggle-btn") && indexHtml.includes("push-ios-guide"), "index.html must include Web Push controls");
assert.ok(indexHtml.includes("dashboard-hero") && indexHtml.includes("hero-cpu-val") && indexHtml.includes("hero-mem-val") && indexHtml.includes("hero-swap-val") && indexHtml.includes("hero-swap-meta") && indexHtml.includes("hero-swap-status") && indexHtml.includes("hero-swap-chip"), "index.html must include dashboard hero overview cards including dedicated Swap hero card and preserved legacy DOM IDs");
assert.ok(indexHtml.includes("swap-summary") && indexHtml.includes("swap-bar") && indexHtml.includes("swap-breakdown"), "index.html must preserve legacy swap meter DOM IDs");
assert.ok(indexHtml.includes("mobile-tabbar") && indexHtml.includes("tab-btn-dashboard") && indexHtml.includes("tab-btn-history") && indexHtml.includes("tab-btn-alert") && indexHtml.includes("tab-btn-system") && indexHtml.includes("tab-alert-badge"), "index.html must include mobile bottom navigation tabs");
assert.ok(indexHtml.includes("tab-panel-dashboard") && indexHtml.includes("tab-panel-history") && indexHtml.includes("tab-panel-alert") && indexHtml.includes("tab-panel-system"), "index.html must organize cards into 4 semantic tab panels");
assert.ok(indexHtml.includes("history-card") && indexHtml.includes("history-chart") && indexHtml.includes("history-swap-kpi") && indexHtml.includes("legend-swap"), "index.html must include CPU, Memory & Swap History card, legend, KPI, and SVG");
assert.ok(indexHtml.includes("history-tooltip") && indexHtml.includes("history-empty") && indexHtml.includes("history-brush-preview"), "index.html must include history tooltip, brush preview, and empty state");
for (const win of ["1h", "2h", "6h", "24h", "3d", "7d"]) {
  assert.ok(indexHtml.includes(`history-win-${win}`), `index.html must include ${win} window button`);
}
assert.ok(
  indexHtml.includes("history-pan-left") &&
  indexHtml.includes("history-pan-right") &&
  indexHtml.includes("history-zoom-in") &&
  indexHtml.includes("history-zoom-out") &&
  indexHtml.includes("history-zoom-mode") &&
  indexHtml.includes("history-zoom-reset"),
  "index.html must include pan and zoom controls"
);
assert.ok(appJs.includes("app-listen-addr"), "app.js must populate unified listen endpoint");
assert.ok(appJs.includes("./config.json"), "app.js must load ./config.json");
assert.ok(appJs.includes("/api/v1/status"), "app.js must poll ./api/v1/status");
assert.ok(appJs.includes("/api/v1/monitoring/history"), "app.js must query ./api/v1/monitoring/history");

// Theme palette, responsive breakpoints, safe-area insets, mobile tab bar, and 75%-scaled 33px compact controls (DES-132, DES-142, REQ-095, REQ-096).
assert.ok(styleCss.includes("#03142a") && styleCss.includes("#7c9bb0") && styleCss.includes("#c6d8e4"), "style.css must align with icon palette");
assert.ok(styleCss.includes("prefers-color-scheme: dark"), "style.css must support prefers-color-scheme dark mode");
assert.ok(styleCss.includes("--chart-cpu") && styleCss.includes("--chart-mem") && styleCss.includes("--chart-swap") && styleCss.includes("--chart-grid") && styleCss.includes("--chart-selection") && styleCss.includes("--chart-tooltip-bg"), "style.css must define theme-aware chart custom properties including --chart-swap");
assert.ok(styleCss.includes(".hero-card-swap") && styleCss.includes(".legend-swap") && styleCss.includes(".history-bar-swap"), "style.css must style the Swap hero card, legend swatch, and histogram series");
assert.ok(styleCss.includes("safe-area-inset-top") && styleCss.includes("safe-area-inset-bottom"), "style.css must apply safe-area insets");
assert.ok(styleCss.includes("min-height: 33px") && styleCss.includes("min-width: 33px"), "style.css must enforce 75%-scaled 33px compact buttons and theme controls");
assert.ok(styleCss.includes(".mobile-tabbar") && styleCss.includes("max-width: 768px"), "style.css must style mobile bottom navigation bar at <= 768px");
assert.ok(styleCss.includes("max-width: 1024px") && styleCss.includes("max-width: 640px"), "style.css must include tablet and phone breakpoints");

const parsedManifest = JSON.parse(manifestJson);
assert.equal(parsedManifest.id, "./");
assert.equal(parsedManifest.start_url, "./");
assert.equal(parsedManifest.scope, "./");
assert.equal(parsedManifest.display, "standalone");
assert.ok(Array.isArray(parsedManifest.icons) && parsedManifest.icons.some((i) => i.purpose === "maskable"));
assert.ok(parsedManifest.icons.every((i) => i.src.startsWith("./icons/") && !i.src.includes("?v=2")), "manifest.webmanifest icon src entries must be clean relative ./icons/... paths");
assert.ok(parsedManifest.icons.some((i) => i.sizes === "180x180" && i.src === "./icons/apple-touch-icon-180x180.png"), "manifest.webmanifest must include clean relative 180x180 apple-touch-icon entry");

function createFakeElement(tag, namespaceURI) {
  const classes = new Set();
  const attrs = new Map();
  const listeners = new Map();
  return {
    tagName: tag || "div",
    namespaceURI: namespaceURI || "",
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
    getBoundingClientRect() {
      return { left: 0, top: 0, width: 800, height: 280 };
    },
    addEventListener(event, handler) {
      if (!listeners.has(event)) {
        listeners.set(event, []);
      }
      listeners.get(event).push(handler);
    },
    async dispatchEvent(event, evtObj) {
      const fns = listeners.get(event) || [];
      let last;
      for (const fn of fns) {
        last = await fn(evtObj);
      }
      return last;
    },
    async click(evtObj) {
      return this.dispatchEvent("click", evtObj);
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
      const isSvg = id === "history-chart";
      elements.set(id, createFakeElement(isSvg ? "svg" : "span", isSvg ? "svg-ns" : ""));
    }
    return elements.get(id);
  };

  const docEl = createFakeElement("html");
  const docListeners = new Map();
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
    encodeURIComponent,
    decodeURIComponent,
    atob: (str) => Buffer.from(str, "base64").toString("binary"),
    setInterval(fn, ms) {
      intervals.push({ fn, ms });
      return intervals.length;
    },
    document: {
      cookie: env.initialCookie || "",
      documentElement: docEl,
      getElementById: byId,
      createElement: (tag) => createFakeElement(tag),
      createElementNS: (ns, tag) => createFakeElement(tag, ns),
      addEventListener(event, handler) {
        if (event === "DOMContentLoaded") {
          domReadyHandler = handler;
          return;
        }
        if (!docListeners.has(event)) {
          docListeners.set(event, []);
        }
        docListeners.get(event).push(handler);
      },
      async dispatchEvent(event, evtObj) {
        const fns = docListeners.get(event) || [];
        for (const fn of fns) {
          await fn(evtObj);
        }
      },
    },
    fetch: async (url, opts) => {
      fetchCalls.push({ url, opts });
      if (url === "./config.json") {
        if (env.configResponse) {
          return env.configResponse;
        }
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
  return { elements, docEl, fetchCalls, intervals, document: sandbox.document };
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

  const sampleHistory = {
    timestamp: "2026-12-15T12:00:00Z",
    window: "1h",
    from: "2026-12-15T11:00:00Z",
    to: "2026-12-15T12:00:00Z",
    from_unix: 1797332400,
    to_unix: 1797336000,
    bucket_width_sec: 900,
    buckets: [
      {
        start: "2026-12-15T11:00:00Z",
        end: "2026-12-15T11:15:00Z",
        start_unix: 1797332400,
        end_unix: 1797333300,
        cpu: { avg: 22.5, min: 15.0, max: 30.0, count: 3 },
        memory: { avg: 48.0, min: 45.0, max: 51.0, count: 3 },
        swap: { avg: 10.0, min: 5.0, max: 15.0, count: 3 },
      },
      {
        start: "2026-12-15T11:15:00Z",
        end: "2026-12-15T11:30:00Z",
        start_unix: 1797333300,
        end_unix: 1797334200,
        cpu: null,
        memory: null,
        swap: null,
      },
      {
        start: "2026-12-15T11:30:00Z",
        end: "2026-12-15T11:45:00Z",
        start_unix: 1797334200,
        end_unix: 1797335100,
        cpu: { avg: 64.0, min: 60.0, max: 68.0, count: 2 },
        memory: { avg: 62.5, min: 61.0, max: 64.0, count: 2 },
        swap: { avg: 25.0, min: 20.0, max: 30.0, count: 2 },
      },
      {
        start: "2026-12-15T11:45:00Z",
        end: "2026-12-15T12:00:00Z",
        start_unix: 1797335100,
        end_unix: 1797336000,
        cpu: { avg: 35.0, min: 35.0, max: 35.0, count: 1 },
        memory: { avg: 55.0, min: 55.0, max: 55.0, count: 1 },
        swap: { avg: 0.0, min: 0.0, max: 0.0, count: 1 },
      },
    ],
    summary: {
      cpu: { avg: 38.4, min: 15.0, max: 68.0, latest: 35.0, samples: 6 },
      memory: { avg: 54.0, min: 45.0, max: 64.0, latest: 55.0, samples: 6 },
      swap: { avg: 13.3, min: 0.0, max: 30.0, latest: 0.0, samples: 6 },
    },
    raw_counts: { cpu: 6, memory: 6, swap: 6 },
  };

  // Scenario 1: empty restBaseUrl polls relative same-origin "./api/v1/status" and "./api/v1/monitoring/history" with same-origin credentials.
  const okRun = await runAppScenario(
    { restBaseUrl: "", refreshIntervalMs: 2000 },
    async (url) => {
      if (url.startsWith("./api/v1/monitoring/history")) {
        return { ok: true, status: 200, json: async () => sampleHistory };
      }
      return { ok: true, status: 200, json: async () => sampleStatus };
    }
  );
  assert.equal(okRun.fetchCalls.length, 3, "must fetch ./config.json, ./api/v1/status, then ./api/v1/monitoring/history");
  assert.equal(okRun.fetchCalls[0].url, "./config.json");
  assert.equal(okRun.fetchCalls[0].opts.credentials, "same-origin");
  assert.equal(okRun.fetchCalls[0].opts.cache, "no-store");
  assert.equal(okRun.fetchCalls[1].url, "./api/v1/status");
  assert.equal(okRun.fetchCalls[1].opts.credentials, "same-origin");
  assert.equal(okRun.fetchCalls[1].opts.cache, "no-store");
  assert.equal(okRun.fetchCalls[2].url, "./api/v1/monitoring/history?window=1h&buckets=72");
  assert.equal(okRun.fetchCalls[2].opts.credentials, "same-origin");
  assert.equal(okRun.fetchCalls[2].opts.cache, "no-store");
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

  // Scenario 2: trailing slash restBaseUrl ("/") normalizes cleanly to "./api/v1/status", and subpath prefix ("/sysmon/") normalizes to "/sysmon/api/v1/status".
  const slashRun = await runAppScenario(
    { restBaseUrl: "/", refreshIntervalMs: 1500 },
    async () => ({ ok: true, status: 200, json: async () => sampleStatus })
  );
  assert.equal(slashRun.fetchCalls[1].url, "./api/v1/status");

  const subpathRun = await runAppScenario(
    { restBaseUrl: "/sysmon/", refreshIntervalMs: 1500 },
    async () => ({ ok: true, status: 200, json: async () => sampleStatus })
  );
  assert.equal(subpathRun.fetchCalls[1].url, "/sysmon/api/v1/status");

  // Scenario 3: HTTP 503 failure surfaces clear same-origin relative path in error banner.
  const errRun = await runAppScenario(
    { restBaseUrl: "", refreshIntervalMs: 2000 },
    async () => ({ ok: false, status: 503, json: async () => ({ error: "worker rest-server unavailable" }) })
  );
  assert.equal(errRun.fetchCalls[1].url, "./api/v1/status");
  assert.equal(errRun.elements.get("connection-status").textContent, "Disconnected");
  assert.ok(!errRun.elements.get("error-banner").classList.contains("hidden"));
  assert.equal(
    errRun.elements.get("error-banner").textContent,
    "REST API unreachable (./api/v1/status): HTTP 503"
  );

  // Scenario 4: Theme auto-detection, live prefers-color-scheme updates, dual-storage (localStorage + cookie) persistence, cookie fallback, and cross-tab sync (REQ-095).
  const storageMap = new Map();
  let mqChangeHandler = null;
  let storageEventHandler = null;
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
        addEventListener(ev, fn) {
          if (ev === "storage") storageEventHandler = fn;
        },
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

  // Manual override to light persists to BOTH localStorage and first-party cookie and ignores further OS theme flips.
  await themeRun.elements.get("theme-light").click();
  assert.equal(storageMap.get("systemmonitor-theme-mode"), "light");
  assert.ok(themeRun.document.cookie.includes("systemmonitor_theme_mode=light"), "theme mode must persist to first-party cookie");
  assert.equal(themeRun.docEl.getAttribute("data-theme"), "light");
  assert.equal(themeRun.elements.get("theme-light").getAttribute("aria-pressed"), "true");
  darkMQ.matches = true;
  mqChangeHandler();
  assert.equal(themeRun.docEl.getAttribute("data-theme"), "light");

  // Cross-tab storage event updates theme immediately.
  assert.equal(typeof storageEventHandler, "function", "app.js must listen for cross-tab storage events");
  storageEventHandler({ key: "systemmonitor-theme-mode", newValue: "dark" });
  assert.equal(themeRun.docEl.getAttribute("data-theme"), "dark");
  assert.equal(themeRun.elements.get("theme-dark").getAttribute("aria-pressed"), "true");

  // Cookie fallback: when localStorage throws, saved theme loads cleanly from document.cookie.
  const cookieFallbackRun = await runAppScenario(
    { restBaseUrl: "", refreshIntervalMs: 2000 },
    async () => ({ ok: true, status: 200, json: async () => sampleStatus }),
    {
      initialCookie: "systemmonitor_theme_mode=dark; systemmonitor_active_tab=alert",
      localStorage: {
        getItem() {
          throw new Error("storage blocked");
        },
        setItem() {
          throw new Error("storage blocked");
        },
      },
      window: {
        isSecureContext: true,
        matchMedia: () => ({ matches: false }),
      },
    }
  );
  assert.equal(cookieFallbackRun.docEl.getAttribute("data-theme"), "dark", "theme must restore from cookie when localStorage fails");
  assert.ok(cookieFallbackRun.elements.get("tab-panel-alert").classList.contains("tab-active"), "active mobile tab must restore from cookie fallback");
  assert.equal(cookieFallbackRun.elements.get("tab-btn-alert").getAttribute("aria-selected"), "true");

  // Scenario 4b: Mobile bottom navigation tabs, live alert count badge, dashboard hero KPIs (including Swap with 0 and non-zero totals), and threshold-colored bars (REQ-071, REQ-096, DES-132).
  assert.equal(okRun.elements.get("hero-cpu-val").textContent, "12.5%");
  assert.equal(okRun.elements.get("hero-mem-val").textContent, "50.0%");
  assert.equal(okRun.elements.get("hero-swap-val").textContent, "0.0%");
  assert.equal(okRun.elements.get("hero-swap-status").textContent, "disabled");
  assert.equal(okRun.elements.get("hero-swap-meta").textContent, "No swap configured");
  assert.equal(okRun.elements.get("hero-swap-chip").textContent, "Swap off");
  assert.ok(!okRun.elements.get("hero-swap-val").textContent.includes("NaN"), "zero-total swap must never render NaN");
  assert.equal(okRun.elements.get("hero-health-val").textContent, "degraded");
  assert.equal(okRun.elements.get("hero-alerts-val").textContent, "1");
  assert.equal(okRun.elements.get("tab-alert-badge").textContent, "1");
  assert.ok(!okRun.elements.get("tab-alert-badge").classList.contains("hidden"), "alert tab badge must show when active alerts > 0");
  assert.ok(okRun.elements.get("cpu-bar").classList.contains("bar-level-ok"), "low CPU utilization must use ok threshold class");

  // Non-zero Swap hero card and legacy swap meter rendering.
  const swapStatus = JSON.parse(JSON.stringify(sampleStatus));
  swapStatus.system.memory.swap_total_bytes = 2 * 1024 * 1024 * 1024;
  swapStatus.system.memory.swap_used_bytes = 512 * 1024 * 1024;
  swapStatus.system.memory.swap_used_percent = 25.0;
  const swapRun = await runAppScenario(
    { restBaseUrl: "", refreshIntervalMs: 2000 },
    async (url) => {
      if (url.startsWith("./api/v1/monitoring/history")) {
        return { ok: true, status: 200, json: async () => sampleHistory };
      }
      return { ok: true, status: 200, json: async () => swapStatus };
    }
  );
  assert.equal(swapRun.elements.get("hero-swap-val").textContent, "25.0%");
  assert.equal(swapRun.elements.get("hero-swap-status").textContent, "2.00 GiB");
  assert.equal(swapRun.elements.get("hero-swap-meta").textContent, "512.00 MiB / 2.00 GiB");
  assert.equal(swapRun.elements.get("hero-swap-chip").textContent, "Swap 25%");
  assert.equal(swapRun.elements.get("swap-summary").textContent, "25.0%");
  assert.equal(swapRun.elements.get("swap-breakdown").textContent, "512.00 MiB / 2.00 GiB");

  await themeRun.elements.get("tab-btn-history").click();
  assert.ok(themeRun.elements.get("tab-panel-history").classList.contains("tab-active"));
  assert.ok(!themeRun.elements.get("tab-panel-dashboard").classList.contains("tab-active"));
  assert.equal(themeRun.elements.get("tab-btn-history").getAttribute("aria-selected"), "true");
  assert.equal(storageMap.get("systemmonitor-active-tab"), "history");

  await themeRun.elements.get("tab-btn-system").click();
  assert.ok(themeRun.elements.get("tab-panel-system").classList.contains("tab-active"));
  assert.equal(themeRun.elements.get("tab-btn-system").getAttribute("aria-selected"), "true");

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
  let swRegisteredOpts = null;
  let acceptTest;
  const acceptedTest = new Promise((resolve) => {
    acceptTest = resolve;
  });
  let testRequestCount = 0;
  const pushRun = await runAppScenario(
    { restBaseUrl: "", refreshIntervalMs: 2000 },
    async (url, opts) => {
      if (url === "./api/v1/status") {
        return { ok: true, status: 200, json: async () => sampleStatus };
      }
      if (url.startsWith("./api/v1/monitoring/history")) {
        return { ok: true, status: 200, json: async () => sampleHistory };
      }
      if (url === "./api/v1/push/config") {
        return {
          ok: true,
          status: 200,
          json: async () => ({ enabled: true, publicKey: "BEl62iUYgUivxIkv69yViEuiBIa-Ib9-SkvMeAtA3LFgDzkrxZJjSgSnfckjBJuBkr3qBUYIHBQFLXYp5Nksh8U", subject: "mailto:systemmonitor@localhost", subscriberCount: 0 }),
        };
      }
      if (url === "./api/v1/push/subscribe" && opts && opts.method === "POST") {
        return { ok: true, status: 200, json: async () => ({ status: "subscribed", subscriberCount: 1 }) };
      }
      if (url === "./api/v1/push/unsubscribe" && opts && opts.method === "POST") {
        return { ok: true, status: 200, json: async () => ({ status: "unsubscribed", removed: true, subscriberCount: 0 }) };
      }
      if (url === "./api/v1/push/test") {
        testRequestCount += 1;
        if (testRequestCount === 1) {
          return acceptedTest;
        }
        if (testRequestCount === 2) {
          return { ok: true, status: 200, json: async () => ({ status: "partial", channels: ["webpush"], web_push_delivered: 1, web_push_failed: 1, errors: ["pushover: Pushover provider returned HTTP 500"] }) };
        }
        return { ok: false, status: 502, json: async () => ({ error: "Test notification failed on every channel: pushover: Pushover provider returned HTTP 500; webpush: 1 of 1 subscribers failed (Web Push provider returned HTTP 403 (BadJwtToken))" }) };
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
          register: async (scriptPath, regOpts) => {
            swRegisteredPath = scriptPath;
            swRegisteredOpts = regOpts;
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
  assert.equal(swRegisteredPath, "./sw.js");
  assert.equal(swRegisteredOpts && swRegisteredOpts.scope, "./");
  assert.equal(swRegisteredOpts && swRegisteredOpts.updateViaCache, "none");
  assert.ok(!pushRun.elements.get("push-ios-guide").classList.contains("hidden"), "iOS non-standalone must show Add-to-Home-Screen guide");
  assert.equal(pushRun.elements.get("push-toggle-btn").textContent, "Enable Web Push");

  // @satisfies REQ-160 TST-103
  const pushTestButton = pushRun.elements.get("push-test-btn");
  const pushStatus = pushRun.elements.get("push-client-status");
  assert.match(indexHtml, /id="push-toggle-btn"[^>]*>[^<]+<\/button>\s*<button[^>]+id="push-test-btn"/);
  assert.match(indexHtml, /id="push-client-status"[^>]+role="status"/);
  assert.equal(pushTestButton.disabled, true);
  await pushTestButton.click();
  assert.equal(testRequestCount, 0);

  await pushRun.elements.get("push-toggle-btn").click();
  assert.equal(pushRun.elements.get("push-toggle-btn").textContent, "Disable Web Push");
  const subCall = pushRun.fetchCalls.find((c) => c.url === "./api/v1/push/subscribe");
  assert.ok(subCall && subCall.opts.credentials === "same-origin", "subscribe POST must use relative path and same-origin credentials");

  assert.equal(pushTestButton.disabled, false);
  const pendingTest = pushTestButton.click();
  assert.equal(pushTestButton.disabled, true);
  assert.match(pushStatus.textContent, /Sending test notification/);
  await pushTestButton.click();
  assert.equal(testRequestCount, 1);
  const testCall = pushRun.fetchCalls.find((c) => c.url === "./api/v1/push/test");
  assert.equal(testCall.opts.method, "POST");
  assert.equal(testCall.opts.credentials, "same-origin");
  assert.equal(testCall.opts.headers["Content-Type"], "application/json");
  assert.deepEqual(JSON.parse(testCall.opts.body), { endpoint: fakeSub.endpoint });
  acceptTest({ ok: true, status: 200, json: async () => ({ status: "accepted", channels: ["pushover", "webpush"], web_push_delivered: 2 }) });
  await pendingTest;
  assert.equal(pushTestButton.disabled, false);
  assert.match(pushStatus.textContent, /Test notification sent via pushover and webpush \(2 subscribers\)/);
  await pushTestButton.click();
  assert.match(pushStatus.textContent, /Test notification partially sent via webpush.*Pushover provider returned HTTP 500/);
  assert.equal(pushTestButton.disabled, false);
  await pushTestButton.click();
  assert.match(pushStatus.textContent, /Test notification failed: .*BadJwtToken/);
  assert.equal(pushTestButton.disabled, false);

  await pushRun.elements.get("push-toggle-btn").click();
  assert.equal(pushRun.elements.get("push-toggle-btn").textContent, "Enable Web Push");
  assert.equal(pushTestButton.disabled, true);
  const unsubCall = pushRun.fetchCalls.find((c) => c.url === "./api/v1/push/unsubscribe");
  assert.ok(unsubCall && unsubCall.opts.credentials === "same-origin", "unsubscribe POST must use relative path and same-origin credentials");

  // Scenario 6: Foreground fallback notifications deduplicate initial + repeated alert and lifecycle events (REQ-098, REQ-122, REQ-132, TST-081, TST-084).
  const emittedNotifs = [];
  function FakeNotification(title, opts) {
    emittedNotifs.push({ title, opts });
  }
  FakeNotification.permission = "granted";
  let pollTurn = 0;
  const fgRun = await runAppScenario(
    { restBaseUrl: "", refreshIntervalMs: 2000 },
    async (url) => {
      if (url.startsWith("./api/v1/monitoring/history")) {
        return { ok: true, status: 200, json: async () => sampleHistory };
      }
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
      if (pollTurn >= 4) {
        clone.alerting.recent_events.unshift(
          {
            timestamp: "2026-12-15T12:06:00Z",
            key: "service:lifecycle",
            module: "service",
            type: "startup",
            sample_state: "startup",
            delivery_status: "sent",
            detail: "Service started (program=systemmonitor, version=0.2.0, pid=1234, listen=http://127.0.0.1:8080)",
          },
          {
            timestamp: "2026-12-15T12:07:00Z",
            key: "service:lifecycle",
            module: "service",
            type: "reload",
            sample_state: "reload",
            delivery_status: "sent",
            detail: "Service configuration reloaded",
          },
          {
            timestamp: "2026-12-15T12:08:00Z",
            key: "service:lifecycle",
            module: "service",
            type: "shutdown",
            sample_state: "shutdown",
            delivery_status: "sent",
            detail: "Service shutting down",
          },
          {
            timestamp: "2026-12-15T12:09:00Z",
            key: "service:lifecycle",
            module: "service",
            type: "update",
            sample_state: "update",
            delivery_status: "sent",
            detail: "Service updated from 0.3.0 to 0.3.1 and restarting (program=systemmonitor, previous_version=0.3.0, new_version=0.3.1, pid=1234, exit_code=75)",
          }
        );
      }
      return { ok: true, status: 200, json: async () => clone };
    },
    {
      Notification: FakeNotification,
    }
  );
  // Initial poll seeded existing event => 0 notifications.
  assert.equal(emittedNotifs.length, 0);
  // Second poll introduces a new resolved event => 1 foreground notification with relative icon path.
  const pollIntervalFn = fgRun.intervals[1].fn;
  await pollIntervalFn();
  assert.equal(emittedNotifs.length, 1);
  assert.ok(emittedNotifs[0].title.includes("RESOLVED"));
  assert.equal(emittedNotifs[0].opts.icon, "./icons/icon-192x192.png");
  // Third poll with identical event => deduplicated (still 1).
  await pollIntervalFn();
  assert.equal(emittedNotifs.length, 1);
  // Fourth poll introduces startup, reload, shutdown, and update lifecycle events => 4 new foreground notifications with distinct tags.
  await pollIntervalFn();
  assert.equal(emittedNotifs.length, 5);
  assert.ok(emittedNotifs[1].title.includes("STARTUP"));
  assert.equal(emittedNotifs[1].opts.tag, "systemmonitor:service:lifecycle:startup");
  assert.ok(emittedNotifs[2].title.includes("RELOAD"));
  assert.equal(emittedNotifs[2].opts.tag, "systemmonitor:service:lifecycle:reload");
  assert.ok(emittedNotifs[3].title.includes("SHUTDOWN"));
  assert.equal(emittedNotifs[3].opts.tag, "systemmonitor:service:lifecycle:shutdown");
  assert.ok(emittedNotifs[4].title.includes("UPDATE"));
  assert.equal(emittedNotifs[4].opts.tag, "systemmonitor:service:lifecycle:update");
  // Fifth poll with identical lifecycle events => deduplicated (still 5).
  await pollIntervalFn();
  assert.equal(emittedNotifs.length, 5);

  // Scenario 7: Execute sw.js in isolated VM verifying install precaching, activate cache pruning, fetch strategies, push, and scope-resolved notificationclick (REQ-097, REQ-098, TST-069).
  const swListeners = new Map();
  const shownNotifications = [];
  let focused = false;
  let openedUrl = "";
  let skipWaitingCalled = false;
  let claimCalled = false;
  const swCachesMap = new Map();
  swCachesMap.set("systemmonitor-shell-v0-old", new Map());
  const deletedCaches = [];
  const swFetchCalls = [];
  let swNetworkShouldFail = false;
  const makeResp = (tag) => ({
    ok: true,
    status: 200,
    tag,
    clone() {
      return makeResp(tag);
    },
  });
  const wrapCache = (store) => ({
    put: async (req, resp) => {
      const key = typeof req === "string" ? req : req.url;
      store.set(key, resp);
    },
    match: async (req) => {
      const key = typeof req === "string" ? req : req.url;
      return store.get(key);
    },
  });
  const swSelf = {
    URL,
    location: {
      origin: "https://proxy.example",
      href: "https://proxy.example/sysmon/sw.js",
    },
    caches: {
      open: async (name) => {
        if (!swCachesMap.has(name)) {
          swCachesMap.set(name, new Map());
        }
        return wrapCache(swCachesMap.get(name));
      },
      keys: async () => Array.from(swCachesMap.keys()),
      delete: async (name) => {
        deletedCaches.push(name);
        return swCachesMap.delete(name);
      },
    },
    fetch: async (input, opts) => {
      const urlStr = typeof input === "string" ? input : input.url;
      swFetchCalls.push({ url: urlStr, opts });
      if (swNetworkShouldFail) {
        throw new Error("offline");
      }
      return makeResp("net:" + urlStr);
    },
    addEventListener(type, fn) {
      swListeners.set(type, fn);
    },
    skipWaiting() {
      skipWaitingCalled = true;
    },
    registration: {
      scope: "https://proxy.example/sysmon/",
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
  vm.runInNewContext(swJs, { self: swSelf, console, Promise }, { filename: "sw.js" });

  let waitPromise = null;
  swListeners.get("install")({ waitUntil: (p) => { waitPromise = p; } });
  await waitPromise;
  assert.equal(skipWaitingCalled, true);
  assert.ok(swCachesMap.has("systemmonitor-shell-v1"), "install must open versioned shell cache");
  const precachedStore = swCachesMap.get("systemmonitor-shell-v1");
  for (const expectedAsset of [
    "./",
    "./index.html",
    "./style.css",
    "./app.js",
    "./manifest.webmanifest",
    "./apple-touch-icon.png",
    "./icons/apple-touch-icon-180x180.png",
    "./icons/icon-192x192.png",
    "./icons/icon-72x72.png",
  ]) {
    assert.ok(precachedStore.has(expectedAsset), `install must precache ${expectedAsset}`);
    assert.ok(
      swFetchCalls.some(
        (c) =>
          c.url === expectedAsset &&
          c.opts &&
          c.opts.cache === "no-cache" &&
          c.opts.credentials === "same-origin"
      ),
      `install must fetch ${expectedAsset} with cache: no-cache and credentials: same-origin`
    );
  }

  swListeners.get("activate")({ waitUntil: (p) => { waitPromise = p; } });
  await waitPromise;
  assert.equal(claimCalled, true);
  assert.deepEqual(deletedCaches, ["systemmonitor-shell-v0-old"], "activate must prune obsolete caches");

  // Fetch handler: bypass non-GET, cross-origin, /api/, and /config.json.
  for (const bypassReq of [
    { method: "POST", url: "https://proxy.example/sysmon/index.html" },
    { method: "GET", url: "https://other.example/sysmon/app.js" },
    { method: "GET", url: "https://proxy.example/sysmon/api/v1/status" },
    { method: "GET", url: "https://proxy.example/sysmon/config.json" },
  ]) {
    let responded = false;
    swListeners.get("fetch")({
      request: bypassReq,
      respondWith: () => { responded = true; },
    });
    assert.equal(responded, false, `SW fetch must bypass ${bypassReq.method} ${bypassReq.url}`);
  }

  // Fetch handler: network-first for app-shell/manifest with offline cache fallback.
  let shellRespPromise = null;
  const shellReq = { method: "GET", mode: "cors", url: "https://proxy.example/sysmon/app.js" };
  swListeners.get("fetch")({
    request: shellReq,
    respondWith: (p) => { shellRespPromise = p; },
  });
  const onlineShellResp = await shellRespPromise;
  assert.equal(onlineShellResp.tag, "net:https://proxy.example/sysmon/app.js");

  swNetworkShouldFail = true;
  swListeners.get("fetch")({
    request: shellReq,
    respondWith: (p) => { shellRespPromise = p; },
  });
  const offlineShellResp = await shellRespPromise;
  assert.equal(offlineShellResp.tag, "net:https://proxy.example/sysmon/app.js", "network-first must fall back to cached shell asset when offline");

  // Fetch handler: cache-first with background refresh for immutable icons.
  swNetworkShouldFail = false;
  const iconReq = { method: "GET", mode: "no-cors", url: "https://proxy.example/sysmon/icons/apple-touch-icon-180x180.png" };
  precachedStore.set(iconReq.url, makeResp("cached:icon-180"));
  let iconRespPromise = null;
  let bgRefreshPromise = null;
  swListeners.get("fetch")({
    request: iconReq,
    respondWith: (p) => { iconRespPromise = p; },
    waitUntil: (p) => { bgRefreshPromise = p; },
  });
  const iconResp = await iconRespPromise;
  assert.equal(iconResp.tag, "cached:icon-180", "immutable icon must serve cached response immediately (cache-first)");
  assert.ok(bgRefreshPromise, "cache-first icon hit must schedule background refresh via waitUntil");
  await bgRefreshPromise;
  assert.equal(precachedStore.get(iconReq.url).tag, "net:https://proxy.example/sysmon/icons/apple-touch-icon-180x180.png", "background refresh must update cached icon");

  swListeners.get("push")({
    data: {
      json: () => ({ title: "[ALERT] node-1", body: "systemd degraded", tag: "sysmon:1", url: "./" }),
    },
    waitUntil: (p) => { waitPromise = p; },
  });
  await waitPromise;
  assert.equal(shownNotifications.length, 1);
  assert.equal(shownNotifications[0].title, "[ALERT] node-1");
  assert.equal(shownNotifications[0].opts.icon, "./icons/icon-192x192.png");
  assert.equal(shownNotifications[0].opts.badge, "./icons/icon-72x72.png");
  assert.equal(shownNotifications[0].opts.data.url, "./");

  let closed = false;
  swListeners.get("notificationclick")({
    notification: {
      close: () => { closed = true; },
      data: { url: "./" },
    },
    waitUntil: (p) => { waitPromise = p; },
  });
  await waitPromise;
  assert.equal(closed, true);
  assert.equal(openedUrl, "https://proxy.example/sysmon/", "notificationclick must resolve target URL against self.registration.scope");

  // Also test focusing an existing window client on notificationclick.
  swSelf.clients.matchAll = async () => [{ focus: async () => { focused = true; } }];
  swListeners.get("notificationclick")({
    notification: { close: () => {}, data: { url: "/" } },
    waitUntil: (p) => { waitPromise = p; },
  });
  await waitPromise;
  assert.equal(focused, true);

  // Scenario 8: Interactive CPU & Memory History SVG histogram, empty state, window selector, hover tooltip, zoom/reset, and zoom-safe polling (TST-079, REQ-114..117).
  let nextHistoryPayload = sampleHistory;
  const historyRequests = [];
  const histRun = await runAppScenario(
    { restBaseUrl: "", refreshIntervalMs: 2000 },
    async (url) => {
      if (url.startsWith("./api/v1/monitoring/history")) {
        historyRequests.push(url);
        return { ok: true, status: 200, json: async () => nextHistoryPayload };
      }
      return { ok: true, status: 200, json: async () => sampleStatus };
    }
  );

  // 8a) Initial SVG histogram rendering & KPIs for CPU, Memory, and Swap (REQ-114, DES-141).
  const svg = histRun.elements.get("history-chart");
  const cpuBars = svg.children.filter((el) => el.getAttribute("data-series") === "cpu");
  const memBars = svg.children.filter((el) => el.getAttribute("data-series") === "memory");
  const swapBars = svg.children.filter((el) => el.getAttribute("data-series") === "swap");
  const gridLines = svg.children.filter((el) => el.getAttribute("class") === "history-grid-line");
  assert.equal(cpuBars.length, 3, "must render CPU bars only for non-null buckets");
  assert.equal(memBars.length, 3, "must render Memory bars only for non-null buckets");
  assert.equal(swapBars.length, 3, "must render Swap bars only for non-null buckets");
  assert.ok(cpuBars.every((el) => Number(el.getAttribute("rx")) > 0), "CPU histogram bars must have rounded top corners (rx)");
  assert.ok(memBars.every((el) => Number(el.getAttribute("rx")) > 0), "Memory histogram bars must have rounded top corners (rx)");
  assert.ok(swapBars.every((el) => Number(el.getAttribute("rx")) > 0), "Swap histogram bars must have rounded top corners (rx)");
  assert.equal(gridLines.length, 5, "must render 0%-100% horizontal gridlines");
  assert.ok(cpuBars.every((el) => el.namespaceURI === "svg-ns"), "SVG children must use parent SVG namespaceURI");
  assert.ok(swapBars.every((el) => el.namespaceURI === "svg-ns"), "Swap SVG bars must use parent SVG namespaceURI");
  assert.ok(histRun.elements.get("history-empty").classList.contains("hidden"), "empty state hidden when samples exist");
  assert.equal(histRun.elements.get("history-cpu-kpi").textContent, "38.4% / 68.0%");
  assert.equal(histRun.elements.get("history-mem-kpi").textContent, "54.0% / 64.0%");
  assert.equal(histRun.elements.get("history-swap-kpi").textContent, "13.3% / 30.0%");
  assert.equal(histRun.elements.get("history-samples-kpi").textContent, "6 / 6 / 6");
  assert.equal(histRun.elements.get("history-bucket-kpi").textContent, "15m 0s");
  assert.equal(histRun.elements.get("history-zoom-reset").disabled, true);
  assert.equal(histRun.elements.get("history-pan-left").disabled, true);
  assert.equal(histRun.elements.get("history-pan-right").disabled, true);

  // 8b) Mouse-hover and tap inspection on populated and empty buckets (REQ-116).
  // Bucket 0 center: plot starts at x=46, plot width=738, 4 buckets => bucket 0 is [46, 230.5]
  await svg.dispatchEvent("mousemove", { clientX: 120 });
  const tooltip = histRun.elements.get("history-tooltip");
  const crosshair = svg.children.find((el) => el.getAttribute("id") === "history-crosshair");
  assert.ok(!tooltip.classList.contains("hidden"), "hover must reveal tooltip");
  assert.ok(!crosshair.classList.contains("hidden"), "hover must reveal vertical crosshair");
  assert.equal(tooltip.getAttribute("data-bucket-index"), "0");
  assert.equal(tooltip.children.length, 4);
  assert.ok(tooltip.children[0].textContent.includes("11:00:00"), "tooltip must include bucket timestamp range");
  assert.ok(tooltip.children[1].textContent.includes("22.5%") && tooltip.children[1].textContent.includes("15.0%") && tooltip.children[1].textContent.includes("30.0%") && tooltip.children[1].textContent.includes("n=3"), "tooltip must show CPU avg, min-max, and count");
  assert.ok(tooltip.children[2].textContent.includes("48.0%") && tooltip.children[2].textContent.includes("n=3"), "tooltip must show Memory avg and count");
  assert.ok(tooltip.children[3].textContent.includes("Swap") && tooltip.children[3].textContent.includes("10.0%") && tooltip.children[3].textContent.includes("5.0%") && tooltip.children[3].textContent.includes("15.0%") && tooltip.children[3].textContent.includes("n=3"), "tooltip must show Swap avg, min-max, and count");

  // Hover empty bucket 1 ([230.5, 415]) => explicit "no data" labels for all three series.
  await svg.dispatchEvent("mousemove", { clientX: 300 });
  assert.equal(tooltip.getAttribute("data-bucket-index"), "1");
  assert.ok(tooltip.children[1].textContent.includes("no data"), "empty CPU bucket must show no data");
  assert.ok(tooltip.children[2].textContent.includes("no data"), "empty Memory bucket must show no data");
  assert.ok(tooltip.children[3].textContent.includes("no data"), "empty Swap bucket must show no data");

  // Mouseleave hides tooltip & crosshair; touchstart reveals tooltip again.
  await svg.dispatchEvent("mouseleave", {});
  assert.ok(tooltip.classList.contains("hidden"), "mouseleave must hide tooltip");
  assert.ok(crosshair.classList.contains("hidden"), "mouseleave must hide crosshair");
  await svg.dispatchEvent("touchstart", { touches: [{ clientX: 500 }] });
  assert.ok(!tooltip.classList.contains("hidden"), "tap/touchstart must show tooltip");
  assert.equal(tooltip.getAttribute("data-bucket-index"), "2");

  // 8c) Selectable 1h / 2h / 6h / 24h / 3d / 7d time-window controls (REQ-115).
  for (const win of ["2h", "6h", "24h", "3d", "7d", "1h"]) {
    await histRun.elements.get("history-win-" + win).click();
    assert.equal(histRun.elements.get("history-win-" + win).getAttribute("aria-pressed"), "true", `${win} button must set aria-pressed=true`);
    assert.equal(historyRequests[historyRequests.length - 1], `./api/v1/monitoring/history?window=${win}&buckets=72`);
    for (const other of ["1h", "2h", "6h", "24h", "3d", "7d"]) {
      if (other !== win) {
        assert.equal(histRun.elements.get("history-win-" + other).getAttribute("aria-pressed"), "false");
      }
    }
  }

  // 8d) Drag-to-zoom brush selection with live preview, zoom-safe polling, pan buttons, bucket-anchored +/- zoom, touch pinch, touch swipe-pan, touch select mode, wheel zoom, and Reset Zoom / dblclick (REQ-117, TST-079).
  const countBeforeDrag = historyRequests.length;
  await svg.dispatchEvent("mousedown", { button: 0, clientX: 200 });
  await svg.dispatchEvent("mousemove", { clientX: 500 });
  const brush = svg.children.find((el) => el.getAttribute("id") === "history-brush");
  const brushPreview = histRun.elements.get("history-brush-preview");
  assert.ok(!brush.classList.contains("hidden"), "dragging must display selection brush");
  assert.ok(!brushPreview.classList.contains("hidden") && brushPreview.textContent.includes("UTC"), "dragging must show live time-range preview");
  await svg.dispatchEvent("mouseup", { clientX: 500 });
  assert.ok(brushPreview.classList.contains("hidden"), "brush preview must hide after release");
  assert.equal(historyRequests.length, countBeforeDrag + 1, "drag release must re-query history");
  const dragUrl = historyRequests[historyRequests.length - 1];
  assert.ok(dragUrl.includes("from=") && dragUrl.includes("to=") && dragUrl.includes("buckets=72"), `drag zoom must query custom from/to: ${dragUrl}`);
  assert.equal(histRun.elements.get("history-zoom-reset").disabled, false, "Reset Zoom must enable while zoomed");
  assert.equal(histRun.elements.get("history-pan-left").disabled, false, "Pan left must enable while zoomed");
  assert.equal(histRun.elements.get("history-pan-right").disabled, false, "Pan right must enable while zoomed");
  assert.ok(histRun.elements.get("history-range-label").textContent.startsWith("Zoomed:"), "range label must indicate zoomed state");

  // Pan left and pan right shift the zoomed window earlier/later while keeping span.
  const parseRange = (u) => {
    const mFrom = u.match(/from=(\d+)/);
    const mTo = u.match(/to=(\d+)/);
    return { from: Number(mFrom[1]), to: Number(mTo[1]) };
  };
  const beforePan = parseRange(dragUrl);
  await histRun.elements.get("history-pan-left").click();
  const afterPanLeft = parseRange(historyRequests[historyRequests.length - 1]);
  assert.ok(afterPanLeft.from < beforePan.from, "pan left must move start timestamp earlier");
  assert.equal(afterPanLeft.to - afterPanLeft.from, beforePan.to - beforePan.from, "pan left must preserve zoom span");

  await histRun.elements.get("history-pan-right").click();
  const afterPanRight = parseRange(historyRequests[historyRequests.length - 1]);
  assert.ok(afterPanRight.from > afterPanLeft.from, "pan right must move start timestamp later");

  // 1-finger touch swipe-pan when zoomed shifts range.
  const beforeTouchPan = parseRange(historyRequests[historyRequests.length - 1]);
  await svg.dispatchEvent("touchstart", { touches: [{ clientX: 400, clientY: 120 }] });
  await svg.dispatchEvent("touchmove", { touches: [{ clientX: 280, clientY: 122 }], preventDefault() {} });
  await svg.dispatchEvent("touchend", { changedTouches: [{ clientX: 280, clientY: 122 }] });
  const afterTouchPan = parseRange(historyRequests[historyRequests.length - 1]);
  assert.ok(afterTouchPan.from > beforeTouchPan.from, "1-finger swipe left while zoomed must pan forward in time");

  // Background poll() while zoomed MUST NOT overwrite zoomed range (REQ-117).
  const histCountWhileZoomed = historyRequests.length;
  await histRun.intervals[1].fn();
  assert.equal(historyRequests.length, histCountWhileZoomed, "background poll must not overwrite active zoomed history range");

  // Mouse-wheel zoom in around pointer re-queries narrower range.
  await svg.dispatchEvent("wheel", { clientX: 400, deltaY: -120, preventDefault() {} });
  assert.equal(historyRequests.length, histCountWhileZoomed + 1, "wheel zoom must re-query history");
  assert.ok(historyRequests[historyRequests.length - 1].includes("from="));

  // Reset then test selected-bucket-anchored + zoom (hover bucket 0 => anchors left instead of center).
  await histRun.elements.get("history-zoom-reset").click();
  await svg.dispatchEvent("mousemove", { clientX: 100 });
  await histRun.elements.get("history-zoom-in").click();
  const anchoredZoom = parseRange(historyRequests[historyRequests.length - 1]);
  const fullMid = (sampleHistory.from_unix + sampleHistory.to_unix) / 2;
  const zoomedMid = (anchoredZoom.from + anchoredZoom.to) / 2;
  assert.ok(zoomedMid < fullMid, "zoom in while hovering left bucket 0 must anchor toward earlier timestamps");

  // Zoom - button expands range.
  const countBeforeOut = historyRequests.length;
  await histRun.elements.get("history-zoom-out").click();
  assert.equal(historyRequests.length, countBeforeOut + 1, "- button must re-query history");

  // 2-finger touch pinch-to-zoom (spreading fingers apart zooms in).
  await histRun.elements.get("history-zoom-reset").click();
  const countBeforePinch = historyRequests.length;
  await svg.dispatchEvent("touchstart", { touches: [{ clientX: 350, clientY: 120 }, { clientX: 450, clientY: 120 }], preventDefault() {} });
  await svg.dispatchEvent("touchmove", { touches: [{ clientX: 250, clientY: 120 }, { clientX: 550, clientY: 120 }], preventDefault() {} });
  await svg.dispatchEvent("touchend", { touches: [] });
  assert.equal(historyRequests.length, countBeforePinch + 1, "2-finger pinch must re-query zoomed range");
  const pinchRange = parseRange(historyRequests[historyRequests.length - 1]);
  assert.ok(pinchRange.to - pinchRange.from < sampleHistory.to_unix - sampleHistory.from_unix, "pinch-out gesture must zoom in");

  // Touch drag-select mode toggle enables 1-finger region zoom on touch and resets mode after selection.
  await histRun.elements.get("history-zoom-reset").click();
  await histRun.elements.get("history-zoom-mode").click();
  assert.equal(histRun.elements.get("history-zoom-mode").getAttribute("aria-pressed"), "true");
  const countBeforeTouchSelect = historyRequests.length;
  await svg.dispatchEvent("touchstart", { touches: [{ clientX: 220, clientY: 120 }], preventDefault() {} });
  await svg.dispatchEvent("touchmove", { touches: [{ clientX: 460, clientY: 120 }], preventDefault() {} });
  await svg.dispatchEvent("touchend", { changedTouches: [{ clientX: 460, clientY: 120 }] });
  assert.equal(historyRequests.length, countBeforeTouchSelect + 1, "touch drag-select mode must zoom selected region");
  assert.equal(histRun.elements.get("history-zoom-mode").getAttribute("aria-pressed"), "false", "touch drag-select mode must reset after drag");

  // Reset Zoom button restores selected preset window and disables reset/pan buttons.
  await histRun.elements.get("history-zoom-reset").click();
  assert.equal(histRun.elements.get("history-zoom-reset").disabled, true);
  assert.equal(histRun.elements.get("history-pan-left").disabled, true);
  assert.equal(histRun.elements.get("history-pan-right").disabled, true);
  assert.equal(historyRequests[historyRequests.length - 1], "./api/v1/monitoring/history?window=1h&buckets=72");

  // Double-click also resets active zoom.
  await histRun.elements.get("history-zoom-in").click();
  assert.equal(histRun.elements.get("history-zoom-reset").disabled, false);
  await svg.dispatchEvent("dblclick", {});
  assert.equal(histRun.elements.get("history-zoom-reset").disabled, true);
  assert.equal(historyRequests[historyRequests.length - 1], "./api/v1/monitoring/history?window=1h&buckets=72");

  // 8e) Legacy payload without swap series renders gracefully with "--" Swap KPI and 0 swap count.
  nextHistoryPayload = {
    timestamp: "2026-12-15T12:00:00Z",
    window: "2h",
    from: "2026-12-15T10:00:00Z",
    to: "2026-12-15T12:00:00Z",
    from_unix: 1797328800,
    to_unix: 1797336000,
    bucket_width_sec: 1800,
    buckets: [
      {
        start: "2026-12-15T10:00:00Z",
        end: "2026-12-15T10:30:00Z",
        start_unix: 1797328800,
        end_unix: 1797330600,
        cpu: { avg: 20.0, min: 20.0, max: 20.0, count: 1 },
        memory: { avg: 50.0, min: 50.0, max: 50.0, count: 1 },
        swap: null,
      },
    ],
    summary: {
      cpu: { avg: 20.0, min: 20.0, max: 20.0, latest: 20.0, samples: 1 },
      memory: { avg: 50.0, min: 50.0, max: 50.0, latest: 50.0, samples: 1 },
      swap: { avg: null, min: null, max: null, latest: null, samples: 0 },
    },
    raw_counts: { cpu: 1, memory: 1, swap: 0 },
  };
  await histRun.elements.get("history-win-2h").click();
  assert.ok(histRun.elements.get("history-empty").classList.contains("hidden"), "legacy payload with CPU/Memory samples must not show empty overlay");
  assert.equal(histRun.elements.get("history-swap-kpi").textContent, "--");
  assert.equal(histRun.elements.get("history-samples-kpi").textContent, "1 / 1 / 0");
  assert.equal(svg.children.filter((el) => el.getAttribute("data-series") === "swap").length, 0, "legacy payload with null swap buckets must render 0 swap bars");

  // 8f) Empty-data state renders explicit empty message and "--" KPIs (REQ-114).
  nextHistoryPayload = {
    timestamp: "2026-12-15T12:00:00Z",
    window: "6h",
    from: "2026-12-15T06:00:00Z",
    to: "2026-12-15T12:00:00Z",
    from_unix: 1797314400,
    to_unix: 1797336000,
    bucket_width_sec: 300,
    buckets: [],
    summary: {
      cpu: { avg: null, min: null, max: null, latest: null, samples: 0 },
      memory: { avg: null, min: null, max: null, latest: null, samples: 0 },
      swap: { avg: null, min: null, max: null, latest: null, samples: 0 },
    },
    raw_counts: { cpu: 0, memory: 0, swap: 0 },
  };
  await histRun.elements.get("history-win-6h").click();
  assert.ok(!histRun.elements.get("history-empty").classList.contains("hidden"), "empty state must be visible when no samples exist");
  assert.equal(histRun.elements.get("history-cpu-kpi").textContent, "--");
  assert.equal(histRun.elements.get("history-mem-kpi").textContent, "--");
  assert.equal(histRun.elements.get("history-swap-kpi").textContent, "--");
  assert.equal(histRun.elements.get("history-samples-kpi").textContent, "0 / 0 / 0");

  // @satisfies DES-155 REQ-141 TST-090
  // Scenario 9: Multi-target monitoring modules render additive per-check sub-rows (DES-155, REQ-141, TST-090).
  const multiStatus = JSON.parse(JSON.stringify(sampleStatus));
  multiStatus.monitoring.active_modules = 3;
  multiStatus.monitoring.modules.push({
    name: "systemd_units",
    enabled: true,
    interval_sec: 15,
    check_count: 5,
    error_count: 1,
    last_sample: {
      module: "systemd_units",
      key: "systemd_units",
      healthy: false,
      state: "degraded",
      detail: "1/2 checks healthy (failed: cloudflared.service)",
      checked_at: "2026-12-19T10:00:00Z",
    },
    checks: [
      {
        module: "systemd_units",
        key: "systemd_units:nginx.service",
        healthy: true,
        state: "running",
        detail: "unit nginx.service: active",
        checked_at: "2026-12-19T10:00:00Z",
        duration_ms: 4,
      },
      {
        module: "systemd_units",
        key: "systemd_units:cloudflared.service",
        healthy: false,
        state: "degraded",
        detail: "unit cloudflared.service: inactive (expected active)",
        checked_at: "2026-12-19T10:00:00Z",
        duration_ms: 6,
      },
    ],
  });
  const multiRun = await runAppScenario(
    { restBaseUrl: "", refreshIntervalMs: 2000 },
    async (url) => {
      if (url.startsWith("./api/v1/monitoring/history")) {
        return { ok: true, status: 200, json: async () => sampleHistory };
      }
      return { ok: true, status: 200, json: async () => multiStatus };
    }
  );
  const monBody = multiRun.elements.get("monitoring-body");
  const subRows = monBody.children.filter((tr) => tr.classList && tr.classList.contains("monitoring-subrow"));
  assert.equal(subRows.length, 2, "expected 2 sub-check rows for systemd_units checks");
  assert.ok(subRows[0].children[0].textContent.includes("systemd_units:nginx.service"));
  assert.ok(subRows[1].children[0].textContent.includes("systemd_units:cloudflared.service"));
  assert.ok(subRows[1].children[4].textContent.includes("inactive"));

  // @satisfies DES-168 REQ-157 TST-101 CTN-016 CTN-020
  // Scenario 10: Conditional #certificates-card visibility, status pills (.pill-warn), UTC expiry, and remaining days.
  assert.ok(styleCss.includes(".pill-warn"), "style.css must define .pill-warn");
  assert.ok(indexHtml.includes('id="certificates-card"'), "index.html must include #certificates-card");
  assert.ok(
    indexHtml.includes('<section id="certificates-card" class="card hidden"'),
    "#certificates-card must start with class hidden in index.html"
  );
  assert.ok(
    multiRun.elements.get("certificates-card").classList.contains("hidden"),
    "#certificates-card must stay hidden when certificates module is absent"
  );

  // Disabled or empty checks keeps #certificates-card hidden.
  const emptyCertStatus = JSON.parse(JSON.stringify(sampleStatus));
  emptyCertStatus.monitoring.modules.push({
    name: "certificates",
    enabled: true,
    interval_sec: 300,
    check_count: 1,
    error_count: 0,
    checks: [],
  });
  const emptyCertRun = await runAppScenario(
    { restBaseUrl: "", refreshIntervalMs: 2000 },
    async (url) => {
      if (url.startsWith("./api/v1/monitoring/history")) {
        return { ok: true, status: 200, json: async () => sampleHistory };
      }
      return { ok: true, status: 200, json: async () => emptyCertStatus };
    }
  );
  assert.ok(
    emptyCertRun.elements.get("certificates-card").classList.contains("hidden"),
    "#certificates-card must stay hidden when certificates checks array is empty"
  );

  const disabledCertStatus = JSON.parse(JSON.stringify(sampleStatus));
  disabledCertStatus.monitoring.modules.push({
    name: "certificates",
    enabled: false,
    interval_sec: 300,
    checks: [
      {
        module: "certificates",
        key: "certificates:edge",
        healthy: true,
        state: "running",
        certificate: {
          name: "edge",
          source: "tls",
          target: "127.0.0.1:443",
          status: "valid",
          not_after: "2027-02-01T00:00:00Z",
          days_remaining: 40,
          warn_days: 7,
        },
      },
    ],
  });
  const disabledCertRun = await runAppScenario(
    { restBaseUrl: "", refreshIntervalMs: 2000 },
    async (url) => {
      if (url.startsWith("./api/v1/monitoring/history")) {
        return { ok: true, status: 200, json: async () => sampleHistory };
      }
      return { ok: true, status: 200, json: async () => disabledCertStatus };
    }
  );
  assert.ok(
    disabledCertRun.elements.get("certificates-card").classList.contains("hidden"),
    "#certificates-card must stay hidden when certificates module is disabled"
  );

  // Enabled certificates module with checks displays #certificates-card with valid/expiring/expired/error pills.
  const activeCertStatus = JSON.parse(JSON.stringify(sampleStatus));
  activeCertStatus.monitoring.active_modules = 2;
  activeCertStatus.monitoring.modules.push({
    name: "certificates",
    enabled: true,
    interval_sec: 300,
    check_count: 2,
    error_count: 1,
    last_sample: {
      module: "certificates",
      key: "certificates",
      healthy: false,
      state: "degraded",
      detail: "1/4 checks healthy",
      checked_at: "2026-12-20T12:00:00Z",
    },
    checks: [
      {
        module: "certificates",
        key: "certificates:edge-ok",
        healthy: true,
        state: "running",
        checked_at: "2026-12-20T12:00:00Z",
        certificate: {
          name: "edge-ok",
          source: "tls",
          target: "127.0.0.1:443",
          status: "valid",
          not_after: "2027-01-20T00:00:00Z",
          days_remaining: 31.0,
          warn_days: 7,
        },
      },
      {
        module: "certificates",
        key: "certificates:api-soon",
        healthy: false,
        state: "expiring",
        checked_at: "2026-12-20T12:00:00Z",
        certificate: {
          name: "api-soon",
          source: "tls",
          target: "127.0.0.1:8443",
          status: "expiring",
          not_after: "2026-12-23T12:00:00Z",
          days_remaining: 3.0,
          warn_days: 7,
        },
      },
      {
        module: "certificates",
        key: "certificates:old-pem",
        healthy: false,
        state: "expired",
        checked_at: "2026-12-20T12:00:00Z",
        certificate: {
          name: "old-pem",
          source: "pem_file",
          target: "/etc/ssl/old.pem",
          status: "expired",
          not_after: "2026-12-18T00:00:00Z",
          days_remaining: -2.5,
          warn_days: 7,
        },
      },
      {
        module: "certificates",
        key: "certificates:missing-pem",
        healthy: false,
        state: "error",
        error: "cannot stat PEM file",
        checked_at: "2026-12-20T12:00:00Z",
        certificate: {
          name: "missing-pem",
          source: "pem_file",
          target: "/etc/ssl/missing.pem",
          status: "error",
          warn_days: 7,
        },
      },
    ],
  });
  const activeCertRun = await runAppScenario(
    { restBaseUrl: "", refreshIntervalMs: 2000 },
    async (url) => {
      if (url.startsWith("./api/v1/monitoring/history")) {
        return { ok: true, status: 200, json: async () => sampleHistory };
      }
      return { ok: true, status: 200, json: async () => activeCertStatus };
    }
  );
  const certCard = activeCertRun.elements.get("certificates-card");
  assert.ok(!certCard.classList.contains("hidden"), "#certificates-card must be visible when enabled with checks");
  const certSummary = activeCertRun.elements.get("certificates-summary").textContent;
  assert.ok(certSummary.includes("1/4 valid") && certSummary.includes("1 expiring") && certSummary.includes("1 expired") && certSummary.includes("1 error"), "unexpected summary: " + certSummary);
  const certBody = activeCertRun.elements.get("certificates-body");
  assert.equal(certBody.children.length, 4, "expected 4 certificate rows");
  assert.equal(certBody.children[0].children[0].textContent, "edge-ok");
  assert.equal(certBody.children[0].children[2].children[0].className, "pill pill-ok");
  assert.equal(certBody.children[0].children[3].textContent, "2027-01-20 00:00:00 UTC");
  assert.equal(certBody.children[0].children[4].textContent, "31.0d");
  assert.equal(certBody.children[1].children[2].children[0].className, "pill pill-warn");
  assert.equal(certBody.children[1].children[2].children[0].textContent, "expiring");
  assert.equal(certBody.children[2].children[2].children[0].className, "pill pill-error");
  assert.equal(certBody.children[2].children[4].textContent, "-2.5d");
  assert.equal(certBody.children[3].children[2].children[0].className, "pill pill-error");
  assert.ok(certBody.children[3].children[4].textContent.includes("cannot stat PEM file"));

  // @satisfies REQ-162 REQ-163 REQ-164 TST-104
  // Scenario 11: Reverse-proxy HTTP 401/403 re-authentication and mTLS client-certificate banner across all fetches, reload trigger, and recovery.
  assert.ok(indexHtml.includes('id="error-banner"'), "index.html must preserve #error-banner");
  assert.ok(
    indexHtml.includes('<div id="auth-banner" class="banner banner-auth hidden" role="alert">') &&
      indexHtml.includes('id="auth-banner-text"') &&
      indexHtml.includes('id="auth-reload-btn"'),
    "index.html must include #auth-banner (initially hidden), #auth-banner-text, and #auth-reload-btn"
  );
  assert.ok(
    styleCss.includes(".banner-auth") &&
      styleCss.indexOf(".banner-auth") < styleCss.indexOf(".hidden {"),
    "style.css must define .banner-auth before .hidden so hidden suppresses flex display"
  );

  const makeAuthWindow = (onReload) => ({
    isSecureContext: true,
    matchMedia: () => ({ matches: false }),
    location: { reload: onReload },
  });

  // 11a: ./config.json HTTP 401 and 403 show #auth-banner without generic Config Error.
  for (const code of [401, 403]) {
    let reloaded = 0;
    const cfgAuthRun = await runAppScenario(
      { restBaseUrl: "", refreshIntervalMs: 2000 },
      async () => ({ ok: true, status: 200, json: async () => sampleStatus }),
      {
        configResponse: { ok: false, status: code, json: async () => ({ error: "proxy auth" }) },
        window: makeAuthWindow(() => {
          reloaded += 1;
        }),
      }
    );
    const authBanner = cfgAuthRun.elements.get("auth-banner");
    const errBanner = cfgAuthRun.elements.get("error-banner");
    assert.ok(!authBanner.classList.contains("hidden"), `config ${code} must show #auth-banner`);
    assert.ok(
      cfgAuthRun.elements.get("auth-banner-text").textContent.includes(String(code)) &&
        cfgAuthRun.elements.get("auth-banner-text").textContent.includes("mTLS"),
      `config ${code} auth banner text must mention HTTP ${code} and mTLS`
    );
    assert.notEqual(cfgAuthRun.elements.get("connection-status").textContent, "Config Error");
    assert.equal(cfgAuthRun.elements.get("connection-status").textContent, "Auth required");
    assert.equal(cfgAuthRun.elements.get("connection-status").className, "pill pill-warn");
    assert.ok(
      !errBanner.textContent.includes("Failed to load UI runtime config"),
      `config ${code} must not populate generic Config Error banner`
    );
    await cfgAuthRun.elements.get("auth-reload-btn").click();
    assert.equal(reloaded, 1, `config ${code} reload button must call window.location.reload`);
  }

  // 11b: ./api/v1/status HTTP 401 and 403 show #auth-banner (no REST API unreachable) and auto-hide on next 200 poll.
  for (const code of [401, 403]) {
    let statusCode = code;
    let reloaded = 0;
    const statusAuthRun = await runAppScenario(
      { restBaseUrl: "", refreshIntervalMs: 2000 },
      async (url) => {
        if (url === "./api/v1/status") {
          if (statusCode !== 200) {
            return { ok: false, status: statusCode, json: async () => ({ error: "denied" }) };
          }
          return { ok: true, status: 200, json: async () => sampleStatus };
        }
        if (url.startsWith("./api/v1/monitoring/history")) {
          return { ok: true, status: 200, json: async () => sampleHistory };
        }
        return { ok: false, status: 404, json: async () => ({}) };
      },
      {
        window: makeAuthWindow(() => {
          reloaded += 1;
        }),
      }
    );
    const authBanner = statusAuthRun.elements.get("auth-banner");
    const errBanner = statusAuthRun.elements.get("error-banner");
    assert.ok(!authBanner.classList.contains("hidden"), `status ${code} must show #auth-banner`);
    assert.ok(errBanner.classList.contains("hidden"), `status ${code} must keep #error-banner hidden`);
    assert.ok(
      !errBanner.textContent.includes("REST API unreachable"),
      `status ${code} must not emit generic REST API unreachable message`
    );
    assert.equal(statusAuthRun.elements.get("connection-status").textContent, "Auth required");
    await statusAuthRun.elements.get("auth-reload-btn").click();
    assert.equal(reloaded, 1, `status ${code} reload button must call window.location.reload`);

    statusCode = 200;
    const pollInterval = statusAuthRun.intervals.find((i) => i.ms === 2000);
    assert.ok(pollInterval, "status polling interval must be registered");
    await pollInterval.fn();
    assert.ok(authBanner.classList.contains("hidden"), `status ${code} recovery must hide #auth-banner`);
    assert.equal(statusAuthRun.elements.get("connection-status").textContent, "Connected");
  }

  // 11c: ./api/v1/monitoring/history HTTP 401 and 403 show #auth-banner without generic history error, and recover on status 200.
  for (const code of [401, 403]) {
    const histAuthRun = await runAppScenario(
      { restBaseUrl: "", refreshIntervalMs: 2000 },
      async (url) => {
        if (url === "./api/v1/status") {
          return { ok: true, status: 200, json: async () => sampleStatus };
        }
        if (url.startsWith("./api/v1/monitoring/history")) {
          return { ok: false, status: code, json: async () => ({ error: "denied" }) };
        }
        return { ok: false, status: 404, json: async () => ({}) };
      },
      {
        window: makeAuthWindow(() => {}),
      }
    );
    assert.ok(
      !histAuthRun.elements.get("auth-banner").classList.contains("hidden"),
      `history ${code} must show #auth-banner`
    );
    const histStatus = histAuthRun.elements.get("history-status");
    assert.ok(
      !histStatus || !histStatus.textContent.includes("History unavailable"),
      `history ${code} must not emit generic History unavailable error`
    );
    const pollInterval = histAuthRun.intervals.find((i) => i.ms === 2000);
    await pollInterval.fn();
    assert.ok(
      histAuthRun.elements.get("auth-banner").classList.contains("hidden"),
      `history ${code} must hide #auth-banner once subsequent status succeeds`
    );
  }

  // 11d: ./api/v1/push/config HTTP 401 and 403 show #auth-banner cleanly.
  for (const code of [401, 403]) {
    const pushCfgAuthRun = await runAppScenario(
      { restBaseUrl: "", refreshIntervalMs: 2000 },
      async (url) => {
        if (url === "./api/v1/status") {
          return { ok: true, status: 200, json: async () => sampleStatus };
        }
        if (url.startsWith("./api/v1/monitoring/history")) {
          return { ok: true, status: 200, json: async () => sampleHistory };
        }
        if (url === "./api/v1/push/config") {
          return { ok: false, status: code, json: async () => ({ error: "denied" }) };
        }
        return { ok: false, status: 404, json: async () => ({}) };
      },
      {
        window: makeAuthWindow(() => {}),
        navigator: {
          userAgent: "Mozilla/5.0",
          serviceWorker: { register: async () => ({}) },
        },
      }
    );
    assert.ok(
      !pushCfgAuthRun.elements.get("auth-banner").classList.contains("hidden"),
      `push/config ${code} must show #auth-banner`
    );
    assert.equal(pushCfgAuthRun.elements.get("push-client-status").textContent, "Authentication required");
  }

  // 11e: ./api/v1/push/{subscribe,test,unsubscribe} HTTP 401 and 403 show #auth-banner cleanly and allow recovery.
  for (const code of [401, 403]) {
    for (const targetEndpoint of ["subscribe", "test", "unsubscribe"]) {
      let activeSub =
        targetEndpoint === "subscribe"
          ? null
          : {
              endpoint: "https://push.example.test/auth-" + targetEndpoint + "-" + code,
              toJSON: () => ({ endpoint: "https://push.example.test/auth", keys: { p256dh: "BFakeKey", auth: "FakeAuth" } }),
              unsubscribe: async () => {
                activeSub = null;
                return true;
              },
            };
      const pushActionAuthRun = await runAppScenario(
        { restBaseUrl: "", refreshIntervalMs: 2000 },
        async (url) => {
          if (url === "./api/v1/status") {
            return { ok: true, status: 200, json: async () => sampleStatus };
          }
          if (url.startsWith("./api/v1/monitoring/history")) {
            return { ok: true, status: 200, json: async () => sampleHistory };
          }
          if (url === "./api/v1/push/config") {
            return {
              ok: true,
              status: 200,
              json: async () => ({
                enabled: true,
                publicKey: "BEl62iUYgUivxIkv69yViEuiBIa-Ib9-SkvMeAtA3LFgDzkrxZJjSgSnfckjBJuBkr3qBUYIHBQFLXYp5Nksh8U",
                subject: "mailto:systemmonitor@localhost",
                subscriberCount: 1,
              }),
            };
          }
          if (url === "./api/v1/push/" + targetEndpoint) {
            return { ok: false, status: code, json: async () => ({ error: "denied" }) };
          }
          return { ok: false, status: 404, json: async () => ({}) };
        },
        {
          window: makeAuthWindow(() => {}),
          navigator: {
            userAgent: "Mozilla/5.0",
            serviceWorker: {
              register: async () => ({
                pushManager: {
                  getSubscription: async () => activeSub,
                  subscribe: async () => {
                    activeSub = {
                      endpoint: "https://push.example.test/new",
                      toJSON: () => ({ endpoint: "https://push.example.test/new", keys: { p256dh: "BFakeKey", auth: "FakeAuth" } }),
                    };
                    return activeSub;
                  },
                },
              }),
            },
          },
          Notification: {
            permission: "granted",
            requestPermission: async () => "granted",
          },
        }
      );

      if (targetEndpoint === "test") {
        await pushActionAuthRun.elements.get("push-test-btn").click();
      } else {
        await pushActionAuthRun.elements.get("push-toggle-btn").click();
      }
      assert.ok(
        !pushActionAuthRun.elements.get("auth-banner").classList.contains("hidden"),
        `push/${targetEndpoint} ${code} must show #auth-banner`
      );
      assert.equal(pushActionAuthRun.elements.get("push-client-status").textContent, "Authentication required");
      assert.equal(pushActionAuthRun.elements.get("push-toggle-btn").disabled, false, `push/${targetEndpoint} ${code} must clear busy state`);

      const pollInterval = pushActionAuthRun.intervals.find((i) => i.ms === 2000);
      await pollInterval.fn();
      assert.ok(
        pushActionAuthRun.elements.get("auth-banner").classList.contains("hidden"),
        `push/${targetEndpoint} ${code} must hide #auth-banner on next successful status poll`
      );
    }
  }
}

main().catch((err) => {
  console.error(err);
  process.exit(1);
});
