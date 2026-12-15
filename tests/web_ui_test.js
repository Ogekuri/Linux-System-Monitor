"use strict";

// @brief Verify embedded web assets have no external CDN URLs and perform same-origin relative REST polling.
// @satisfies TST-052 CTN-016 DES-114 REQ-068 REQ-071
const fs = require("node:fs");
const path = require("node:path");
const vm = require("node:vm");
const assert = require("node:assert/strict");

const assetsDir = path.resolve(__dirname, "..", "src", "web", "assets");
const indexHtml = fs.readFileSync(path.join(assetsDir, "index.html"), "utf8");
const appJs = fs.readFileSync(path.join(assetsDir, "app.js"), "utf8");
const styleCss = fs.readFileSync(path.join(assetsDir, "style.css"), "utf8");

assert.ok(!/https?:\/\//i.test(indexHtml), "index.html must not reference external URLs");
assert.ok(!/https?:\/\//i.test(styleCss), "style.css must not reference external URLs");
assert.ok(indexHtml.includes("app-listen-addr"), "index.html must display unified listen endpoint");
assert.ok(appJs.includes("app-listen-addr"), "app.js must populate unified listen endpoint");
assert.ok(appJs.includes("/config.json"), "app.js must load /config.json");
assert.ok(appJs.includes("/api/v1/status"), "app.js must poll /api/v1/status");

function createFakeElement(tag) {
  const classes = new Set();
  return {
    tagName: tag || "div",
    textContent: "",
    className: "",
    style: {},
    children: [],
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
    appendChild(child) {
      this.children.push(child);
      return child;
    },
  };
}

async function runAppScenario(configPayload, statusResponder) {
  const elements = new Map();
  const byId = (id) => {
    if (!elements.has(id)) {
      elements.set(id, createFakeElement("span"));
    }
    return elements.get(id);
  };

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
    setInterval(fn, ms) {
      intervals.push({ fn, ms });
      return intervals.length;
    },
    document: {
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
  };

  vm.runInNewContext(appJs, sandbox, { filename: "app.js" });
  assert.equal(typeof domReadyHandler, "function", "app.js must register DOMContentLoaded listener");
  await domReadyHandler();
  return { elements, fetchCalls, intervals };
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
      { id: "data-capture", name: "Data-Capture", implemented: false, state: "standby", restarts: 0, detail: "stub" },
      { id: "alerting", name: "Alerting", implemented: false, state: "standby", restarts: 0, detail: "stub" },
    ],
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
}

main().catch((err) => {
  console.error(err);
  process.exit(1);
});
