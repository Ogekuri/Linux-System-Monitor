"use strict";

// @brief Verify embedded web assets have no external CDN URLs and reference expected endpoints.
// @satisfies TST-052 CTN-016 DES-114 REQ-068 REQ-071
const fs = require("node:fs");
const path = require("node:path");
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
